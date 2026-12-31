package p74

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p64"
	"math"
	"unsafe"
)

func Fn537(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bS, bT, bU, bV, bW, A, bX, bY, bZ, b0, b1, b2, b3, b4, v int32
	var a6, ab, H, a7, l, r, p, b5, b6, b7, b8, b9, ca, cb, c, cc int32
	var cd, a8, ce, I, k, cf, a9, cg, ba, ch, ci, aE, cj, aF, ck, cl int32
	var ac, cm, aG, cn, co, cp, cq, cr, ad, cs, ct, cu, cv, aH, aI, bb int32
	var bc, cw, cx, cy, cz, cA, cB, cC, bd, cD, cE, J, ae, af, aJ, cF int32
	var be, cG, cH, bf, cI, cJ, aK, bg, cK, cL, cM, cN, cO, cP, ag, cQ int32
	var cR, cS, bh, bi, cT, n, cU, aL, cV, cW, K, cX, bj, cY, cZ, c0 int32
	var aM, c1, aN, c2, c3, ah, c4, c5, c6, y, c7, ai, c8, aj, c9, da int32
	var bk, bl, db, ak, dc, bm, dd, de, al, df, dg, bn, dh, di, aO, dj int32
	var bo, L, dk, am, dl, bp, dm, dn, bq, x, N, C, do, dp, O, dq int32
	var br, dr, bs, ds, dt, aP, du, aQ, dv, dw, an, dx, dy, dz, P, dA int32
	var Q, dB, ao, dC, bt, dD, dE, bu, D, bv, dF, dG, R, dH, bw, dI int32
	var dJ, dK, aR, dL, ap, dM, aq, dN, bx, dO, dP, s, dQ, ar, dR, by int32
	var dS, dT, E, dU, dV, S, dW, bz, dX, dY, dZ, aS, d0, as, d1, at int32
	var d2, bA, d3, d4, o, d5, au, d6, bB, d7, d8, F, d9, ea, T, eb int32
	var bC, ec, ed, ee, aT, ef, av, eg, aw, eh, bD, ei, ej, q, ek, ax int32
	var el, bE, em, en, G, eo, ep, U, eq, bF, er, es, et, aU, eu, ay int32
	var ev, az, ew, bG, ex, ey, t, ez, aA, eA, bH, eB, eC, u, eD, eE int32
	var V, eF, bI, eG, eH, eI, aV, eJ, aW, eK, eL, W, eM, bJ, eN, eO int32
	var w, eP, eQ, eR, bK, eS, eT, X, eU, bL, eV, eW, eX, aX, eY, aY int32
	var eZ, e0, aB, e1, e2, e3, bM, e4, e5, Y, e6, bN, e7, e8, e9, aZ int32
	var fa, a0, fb, fc, aC, fd, fe, ff, bO, fg, fh, Z, fi, bP, fj, fk int32
	var fl, a1, fm, a2, fn, fo, aD, fp, fq, fr, bQ, fs, ft, aa, fu, bR int32
	var fv, fw, fx, a3, fy, a4, fz, fA, a5, fB, fC, fD, fE, d, e, f int32
	var g, h, i, j, fF, fG, fH, fI, fJ, fK, B, fL, fM, fN int32
	_ = fC
	z = 0
	bS = m.G1
	if bS == 2 {
		goto g
	}
	v = l0
	a6 = z
	ab = z
	H = z
	a7 = z
	l = z
	r = z
	p = z
h:
	b5 = m.G1
	if b5 == 2 {
		goto i
	}
	c = z
j:
	cc = m.G1
	if cc == 0 {
		goto k
	}
	I = a6
	k = a7
l:
	cf = m.G1
	if I != 0 {
		goto m
	}
	a9 = 1
n:
	if a9 != 0 {
		goto o
	}
	aF = I
p:
	ck = m.G1
	if ck == 0 {
		goto q
	}
	ac = aF
r:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(c == 1) != 0 {
		goto s
	}
	n = ac
t:
	cU = m.G1
	if cU != 0 {
		goto u
	}
	aL = base.B2i32(n == 2)
v:
	cV = m.G1
	if cV == 0 {
		goto w
	}
	K = aL
x:
	cX = m.G1
	if K != 0 {
		goto y
	}
	bj = 1
z:
	if bj != 0 {
		goto A
	}
	aN = K
B:
	c2 = m.G1
	if c2 == 0 {
		goto C
	}
	ah = aN
D:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(c == 3) != 0 {
		goto E
	}
	y = ah
F:
	c7 = m.G1
	if c7 != 0 {
		goto G
	}
	ai = base.B2i32(y == 2)
H:
	c8 = m.G1
	if c8 == 0 {
		goto I
	}
	aj = ai
J:
	c9 = m.G1
	if c9 == 0 {
		goto K
	}
	ak = aj
L:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(c == 4) != 0 {
		goto M
	}
	al = ak
N:
	df = m.G1
	if df == 0 {
		goto O
	}
	bn = al
P:
	dh = m.G1
	if dh == 0 {
		goto Q
	}
	aO = bn
c:
	dj = m.G1
	if dj != 0 {
		goto R
	}
	bo = 43
S:
	L = bo
d:
	dk = m.G1
	if dk == 0 {
		goto T
	}
	am = y
U:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(c == 5) != 0 {
		goto V
	}
	bq = n
W:
	x = bq
	N = am
	C = L
b:
	do = m.G1
	if do == 0 {
		goto X
	}
	O = N
Y:
	dq = m.G1
	if O != 0 {
		goto Z
	}
	br = 1
aa:
	if br != 0 {
		goto ab
	}
	aQ = O
ac:
	dv = m.G1
	if dv == 0 {
		goto ad
	}
	an = aQ
ae:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(c == 7) != 0 {
		goto af
	}
	P = an
ag:
	dA = m.G1
	if dA != 0 {
		goto ah
	}
	Q = base.B2i32(P == 2)
ai:
	dB = m.G1
	if dB == 0 {
		goto aj
	}
	ao = P
ak:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(c == 8) != 0 {
		goto al
	}
	bu = x
am:
	D = bu
	bv = ao
an:
	dF = m.G1
	if dF == 0 {
		goto ao
	}
	R = bv
ap:
	dH = m.G1
	if R != 0 {
		goto aq
	}
	bw = 1
ar:
	if bw != 0 {
		goto as
	}
	ap = R
at:
	dM = m.G1
	if dM == 0 {
		goto au
	}
	aq = Q
av:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(c == 10) != 0 {
		goto aw
	}
	s = aq
ax:
	dQ = m.G1
	if dQ == 0 {
		goto ay
	}
	ar = ap
az:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(c == 11) != 0 {
		goto aA
	}
	E = D
aB:
	dU = m.G1
	if dU == 0 {
		goto aC
	}
	S = ar
aD:
	dW = m.G1
	if S != 0 {
		goto aE
	}
	bz = 1
aF:
	if bz != 0 {
		goto aG
	}
	as = S
aH:
	d1 = m.G1
	if d1 == 0 {
		goto aI
	}
	at = r
aJ:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(c == 13) != 0 {
		goto aK
	}
	o = at
aL:
	d5 = m.G1
	if d5 == 0 {
		goto aM
	}
	au = as
aN:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(c == 14) != 0 {
		goto aO
	}
	F = E
aP:
	d9 = m.G1
	if d9 == 0 {
		goto aQ
	}
	T = au
aR:
	eb = m.G1
	if T != 0 {
		goto aS
	}
	bC = 1
aT:
	if bC != 0 {
		goto aU
	}
	av = T
aV:
	eg = m.G1
	if eg == 0 {
		goto aW
	}
	aw = p
aX:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(c == 16) != 0 {
		goto aY
	}
	q = aw
aZ:
	ek = m.G1
	if ek == 0 {
		goto a0
	}
	ax = av
a1:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(c == 17) != 0 {
		goto a2
	}
	G = F
a3:
	eo = m.G1
	if eo == 0 {
		goto a4
	}
	U = ax
a5:
	eq = m.G1
	if U != 0 {
		goto a6
	}
	bF = 1
a7:
	if bF != 0 {
		goto a8
	}
	ay = U
a9:
	ev = m.G1
	if ev == 0 {
		goto ba
	}
	az = l
bb:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(c == 19) != 0 {
		goto bc
	}
	t = ay
bd:
	ez = m.G1
	if ez == 0 {
		goto be
	}
	aA = az
bf:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(c == 20) != 0 {
		goto bg
	}
	u = aA
bh:
	eD = m.G1
	if eD == 0 {
		goto bi
	}
	V = G
bj:
	eF = m.G1
	if V != 0 {
		goto bk
	}
	bI = 1
bl:
	if bI != 0 {
		goto bm
	}
	aW = V
bn:
	eK = m.G1
	if eK == 0 {
		goto bo
	}
	W = aW
bp:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(c == 22) != 0 {
		goto bq
	}
	w = s
br:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(c == 23) != 0 {
		goto bs
	}
	bK = W
bt:
	eS = m.G1
	if eS == 0 {
		goto bu
	}
	X = bK
bv:
	eU = m.G1
	if X != 0 {
		goto bw
	}
	bL = 1
bx:
	if bL != 0 {
		goto by
	}
	aY = X
bz:
	eZ = m.G1
	if eZ == 0 {
		goto bA
	}
	aB = aY
bB:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(c == 25) != 0 {
		goto bC
	}
	bM = aB
bD:
	e4 = m.G1
	if e4 == 0 {
		goto bE
	}
	Y = bM
bF:
	e6 = m.G1
	if Y != 0 {
		goto bG
	}
	bN = 1
bH:
	if bN != 0 {
		goto bI
	}
	a0 = Y
bJ:
	fb = m.G1
	if fb == 0 {
		goto bK
	}
	aC = a0
bL:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(c == 27) != 0 {
		goto bM
	}
	bO = aC
bN:
	fg = m.G1
	if fg == 0 {
		goto bO
	}
	Z = bO
bP:
	fi = m.G1
	if Z != 0 {
		goto bQ
	}
	bP = 1
bR:
	if bP != 0 {
		goto bS
	}
	a2 = Z
bT:
	fn = m.G1
	if fn == 0 {
		goto bU
	}
	aD = a2
bV:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(c == 29) != 0 {
		goto bW
	}
	bQ = aD
bX:
	fs = m.G1
	if fs == 0 {
		goto bY
	}
	aa = bQ
bZ:
	fu = m.G1
	if aa != 0 {
		goto b0
	}
	bR = 1
b1:
	if bR != 0 {
		goto b2
	}
	a4 = aa
b3:
	fz = m.G1
	if fz == 0 {
		goto b4
	}
	a5 = a4
b5:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(c == 31) != 0 {
		goto b6
	}
e:
	fE = m.G1
	if fE == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 32
	bW = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	bY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	v = bX
	a6 = b4
	ab = bY
	H = bZ
	a7 = b0
	l = b1
	r = b2
	p = b3
	goto h
a:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = j
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(B))) = v
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = i
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 32
	m.StepsLeft = b
	return 0
i:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	c = cb
	goto j
k:
	cd = m.G0
	a8 = cd - 192
	m.G0 = a8
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	I = ce
	k = a8
	goto l
m:
	a9 = cf
	goto n
o:
	cg = m.G1
	ba = 0
	if base.B2i32(cg == ba)|base.B2i32(c == ba) != 0 {
		goto b8
	}
	aE = I
b9:
	cj = m.G1
	if cj == 0 {
		goto ca
	}
cb:
	aF = aE
	goto p
b8:
	m.StepsLeft = b - 1
	ch = Fn9994(m, 25200007, 7)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		d = I
		e = ab
		f = H
		g = l
		h = r
		i = p
		j = 0
		goto a
	}
	aE = ch
	goto b9
ca:
	*(*int32)(unsafe.Add(a, _consts[0])) = aE
	goto cb
q:
	m.StepsLeft = b - 1
	cl = Fn10002(m, aF)
	a = m.M
	b = m.StepsLeft
	ac = cl
	goto r
s:
	aG = 0
	cn = m.G1
	if cn == 2 {
		goto cc
	}
	aH = v
	aI = ac
	bb = aG
	bc = aG
cd:
	cw = m.G1
	if cw == 2 {
		goto ce
	}
	bd = aG
cf:
	cD = m.G1
	if cD == 0 {
		goto cg
	}
	ae = aI
	af = bb
	aJ = bc
ch:
	cF = m.G1
	be = 0
	if base.B2i32(cF == be)|base.B2i32(bd == be) != 0 {
		goto ci
	}
	bf = ae
cj:
	cI = m.G1
	if cI == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = 1
	cT = m.G1
	if cT == bi {
		d = ac
		e = ab
		f = H
		g = l
		h = r
		i = p
		j = bi
		goto a
	}
	n = bh
	goto t
cc:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(ad)))
	ct = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aH = cs
	aI = ct
	bb = cu
	bc = cv
	goto cd
cl:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aJ
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	bh = 0
	goto f
ce:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	bd = cC
	goto cf
cg:
	cE = m.G0
	J = cE - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aI
	ae = J + 12
	af = J
	aJ = J + 8
	goto ch
ci:
	m.StepsLeft = b - 1
	cG = Fn6027(m, aH, ae, aJ)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto cl
	}
	bf = cG
	goto cj
ck:
	cJ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	m.G0 = af + 16
	if bf != 0 {
		goto cm
	}
	aK = 10
cn:
	if aK == 10 {
		goto co
	}
	bg = aK
cp:
	bh = bg
	goto f
cm:
	aK = cJ
	goto cn
co:
	bg = 2
	goto cp
u:
	aL = ab
	goto v
w:
	if aL != 0 {
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, _consts[1]))
	K = cW
	goto x
y:
	bj = cX
	goto z
A:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(c == 2) != 0 {
		goto cq
	}
	aM = K
cr:
	c1 = m.G1
	if c1 == 0 {
		goto cs
	}
ct:
	aN = aM
	goto B
cq:
	m.StepsLeft = b - 1
	cZ = Fn9994(m, 25230862, 12)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		d = n
		e = K
		f = H
		g = l
		h = r
		i = p
		j = 2
		goto a
	}
	aM = cZ
	goto cr
cs:
	*(*int32)(unsafe.Add(a, _consts[1])) = aM
	goto ct
C:
	m.StepsLeft = b - 1
	c3 = Fn10002(m, aN)
	a = m.M
	b = m.StepsLeft
	ah = c3
	goto D
E:
	m.StepsLeft = b - 1
	c5 = Fn6020(m, v, ah)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		d = n
		e = ah
		f = H
		g = l
		h = r
		i = p
		j = 3
		goto a
	}
	y = c5
	goto F
G:
	ai = H
	goto H
I:
	if ai != 0 {
		x = n
		N = y
		C = ai
		goto b
	}
	aj = n & 1
	goto J
K:
	if aj != 0 {
		bn = aj
		goto P
	}
	da = base.B2i32(n == 0)
	if n == 0 {
		x = n
		N = y
		C = da
		goto b
	}
	bk = n & 2
	if bk != 0 {
		x = n
		N = y
		C = bk
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	db = base.B2i32(bl&31 != 10)
	if bl&31 != 10 {
		x = n
		N = y
		C = db
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+176)) = 1
	ak = k + 176
	goto L
M:
	bm = 1
	m.StepsLeft = b - 1
	dd = Fn10882(m, n, 60, bm, ak)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == bm {
		d = n
		e = y
		f = ak
		g = l
		h = r
		i = p
		j = 4
		goto a
	}
	al = dd
	goto N
O:
	dg = base.B2i32(al == 0)
	if al == 0 {
		aO = dg
		goto c
	}
	L = 45
	goto d
Q:
	di = base.B2i32(0 <= n)
	if 0 <= n {
		aO = di
		goto c
	}
	L = 45
	goto d
R:
	bo = aO
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = y
	am = k + 160
	goto U
V:
	bp = 1
	m.StepsLeft = b - 1
	dm = Fn10882(m, n, L, bp, am)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == bp {
		d = n
		e = am
		f = L
		g = l
		h = r
		i = p
		j = 5
		goto a
	}
	bq = dm
	goto W
X:
	dp = *(*int32)(unsafe.Add(a, _consts[2]))
	O = dp
	goto Y
Z:
	br = dq
	goto aa
ab:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(c == 6) != 0 {
		goto cu
	}
	aP = O
cv:
	du = m.G1
	if du == 0 {
		goto cw
	}
cx:
	aQ = aP
	goto ac
cu:
	bs = 6
	m.StepsLeft = b - 1
	ds = Fn9994(m, 25184559, bs)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		d = x
		e = O
		f = C
		g = l
		h = r
		i = p
		j = bs
		goto a
	}
	aP = ds
	goto cv
cw:
	*(*int32)(unsafe.Add(a, _consts[2])) = aP
	goto cx
ad:
	m.StepsLeft = b - 1
	dw = Fn10002(m, aQ)
	a = m.M
	b = m.StepsLeft
	an = dw
	goto ae
af:
	m.StepsLeft = b - 1
	dy = Fn6020(m, v, an)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		d = x
		e = an
		f = C
		g = l
		h = r
		i = p
		j = 7
		goto a
	}
	P = dy
	goto ag
ah:
	Q = C
	goto ai
aj:
	if Q != 0 {
		D = x
		bv = P
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(k)+144)) = P
	ao = k + 144
	goto ak
al:
	bt = 1
	m.StepsLeft = b - 1
	dD = Fn10882(m, x, 43, bt, ao)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == bt {
		d = x
		e = ao
		f = Q
		g = l
		h = r
		i = p
		j = 8
		goto a
	}
	bu = dD
	goto am
ao:
	dG = *(*int32)(unsafe.Add(a, _consts[3]))
	R = dG
	goto ap
aq:
	bw = dH
	goto ar
as:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(c == 9) != 0 {
		goto cy
	}
	aR = R
cz:
	dL = m.G1
	if dL == 0 {
		goto cA
	}
cB:
	ap = aR
	goto at
cy:
	m.StepsLeft = b - 1
	dJ = Fn9994(m, 25172624, 3)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		d = D
		e = R
		f = Q
		g = l
		h = r
		i = p
		j = 9
		goto a
	}
	aR = dJ
	goto cz
cA:
	*(*int32)(unsafe.Add(a, _consts[3])) = aR
	goto cB
au:
	*(*int32)(unsafe.Add(a, uint32(k)+128)) = 172801
	aq = k + 128
	goto av
aw:
	bx = 1
	m.StepsLeft = b - 1
	dO = Fn10882(m, D, ap, bx, aq)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bx {
		d = D
		e = ap
		f = aq
		g = l
		h = r
		i = p
		j = 10
		goto a
	}
	s = dO
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = 172801
	ar = k + 112
	goto az
aA:
	by = 1
	m.StepsLeft = b - 1
	dS = Fn10882(m, D, 37, by, ar)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == by {
		d = D
		e = ar
		f = s
		g = l
		h = r
		i = p
		j = 11
		goto a
	}
	E = dS
	goto aB
aC:
	dV = *(*int32)(unsafe.Add(a, _consts[4]))
	S = dV
	goto aD
aE:
	bz = dW
	goto aF
aG:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(c == 12) != 0 {
		goto cC
	}
	aS = S
cD:
	d0 = m.G1
	if d0 == 0 {
		goto cE
	}
cF:
	as = aS
	goto aH
cC:
	m.StepsLeft = b - 1
	dY = Fn9994(m, 25172624, 3)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		d = E
		e = S
		f = s
		g = l
		h = r
		i = p
		j = 12
		goto a
	}
	aS = dY
	goto cD
cE:
	*(*int32)(unsafe.Add(a, _consts[4])) = aS
	goto cF
aI:
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = 7201
	at = k + 96
	goto aJ
aK:
	bA = 1
	m.StepsLeft = b - 1
	d3 = Fn10882(m, E, as, bA, at)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == bA {
		d = E
		e = as
		f = s
		g = l
		h = at
		i = p
		j = 13
		goto a
	}
	o = d3
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = 7201
	au = k + 80
	goto aN
aO:
	bB = 1
	m.StepsLeft = b - 1
	d7 = Fn10882(m, E, 37, bB, au)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == bB {
		d = E
		e = au
		f = s
		g = l
		h = o
		i = p
		j = 14
		goto a
	}
	F = d7
	goto aP
aQ:
	ea = *(*int32)(unsafe.Add(a, _consts[5]))
	T = ea
	goto aR
aS:
	bC = eb
	goto aT
aU:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(c == 15) != 0 {
		goto cG
	}
	aT = T
cH:
	ef = m.G1
	if ef == 0 {
		goto cI
	}
cJ:
	av = aT
	goto aV
cG:
	m.StepsLeft = b - 1
	ed = Fn9994(m, 25172624, 3)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		d = F
		e = T
		f = s
		g = l
		h = o
		i = p
		j = 15
		goto a
	}
	aT = ed
	goto cH
cI:
	*(*int32)(unsafe.Add(a, _consts[5])) = aT
	goto cJ
aW:
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = 121
	aw = k - -64
	goto aX
aY:
	bD = 1
	m.StepsLeft = b - 1
	ei = Fn10882(m, F, av, bD, aw)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == bD {
		d = F
		e = av
		f = s
		g = l
		h = o
		i = aw
		j = 16
		goto a
	}
	q = ei
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = 121
	ax = k + 48
	goto a1
a2:
	bE = 1
	m.StepsLeft = b - 1
	em = Fn10882(m, F, 37, bE, ax)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == bE {
		d = F
		e = ax
		f = s
		g = l
		h = o
		i = q
		j = 17
		goto a
	}
	G = em
	goto a3
a4:
	ep = *(*int32)(unsafe.Add(a, _consts[6]))
	U = ep
	goto a5
a6:
	bF = eq
	goto a7
a8:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(c == 18) != 0 {
		goto cK
	}
	aU = U
cL:
	eu = m.G1
	if eu == 0 {
		goto cM
	}
cN:
	ay = aU
	goto a9
cK:
	m.StepsLeft = b - 1
	es = Fn9994(m, 25172624, 3)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		d = G
		e = U
		f = s
		g = l
		h = o
		i = q
		j = 18
		goto a
	}
	aU = es
	goto cL
cM:
	*(*int32)(unsafe.Add(a, _consts[6])) = aU
	goto cN
ba:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 3
	az = k + 32
	goto bb
bc:
	bG = 1
	m.StepsLeft = b - 1
	ex = Fn10882(m, G, ay, bG, az)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == bG {
		d = G
		e = ay
		f = s
		g = az
		h = o
		i = q
		j = 19
		goto a
	}
	t = ex
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 3
	aA = k + 16
	goto bf
bg:
	bH = 1
	m.StepsLeft = b - 1
	eB = Fn10882(m, G, 37, bH, aA)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bH {
		d = G
		e = t
		f = s
		g = aA
		h = o
		i = q
		j = 20
		goto a
	}
	u = eB
	goto bh
bi:
	eE = *(*int32)(unsafe.Add(a, _consts[7]))
	V = eE
	goto bj
bk:
	bI = eF
	goto bl
bm:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(c == 21) != 0 {
		goto cO
	}
	aV = V
cP:
	eJ = m.G1
	if eJ == 0 {
		goto cQ
	}
cR:
	aW = aV
	goto bn
cO:
	m.StepsLeft = b - 1
	eH = Fn9994(m, 25285005, 2)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		d = V
		e = t
		f = s
		g = u
		h = o
		i = q
		j = 21
		goto a
	}
	aV = eH
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, _consts[7])) = aV
	goto cR
bo:
	m.StepsLeft = b - 1
	eL = Fn10002(m, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	W = eL
	goto bp
bq:
	bJ = 1
	m.StepsLeft = b - 1
	eN = Fn10882(m, 4881177, 43, bJ, k)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == bJ {
		d = W
		e = t
		f = s
		g = u
		h = o
		i = q
		j = 22
		goto a
	}
	w = eN
	goto br
bs:
	m.StepsLeft = b - 1
	eQ = Fn6036(m, v, W, w)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		d = W
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 23
		goto a
	}
	bK = eQ
	goto bt
bu:
	eT = *(*int32)(unsafe.Add(a, _consts[8]))
	X = eT
	goto bv
bw:
	bL = eU
	goto bx
by:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(c == 24) != 0 {
		goto cS
	}
	aX = X
cT:
	eY = m.G1
	if eY == 0 {
		goto cU
	}
cV:
	aY = aX
	goto bz
cS:
	m.StepsLeft = b - 1
	eW = Fn9994(m, 25209438, 4)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		d = X
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 24
		goto a
	}
	aX = eW
	goto cT
cU:
	*(*int32)(unsafe.Add(a, _consts[8])) = aX
	goto cV
bA:
	m.StepsLeft = b - 1
	e0 = Fn10002(m, aY)
	a = m.M
	b = m.StepsLeft
	aB = e0
	goto bB
bC:
	m.StepsLeft = b - 1
	e2 = Fn6036(m, v, aB, o)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		d = aB
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 25
		goto a
	}
	bM = e2
	goto bD
bE:
	e5 = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = e5
	goto bF
bG:
	bN = e6
	goto bH
bI:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(c == 26) != 0 {
		goto cW
	}
	aZ = Y
cX:
	fa = m.G1
	if fa == 0 {
		goto cY
	}
cZ:
	a0 = aZ
	goto bJ
cW:
	m.StepsLeft = b - 1
	e8 = Fn9994(m, 25234575, 3)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		d = Y
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 26
		goto a
	}
	aZ = e8
	goto cX
cY:
	*(*int32)(unsafe.Add(a, _consts[9])) = aZ
	goto cZ
bK:
	m.StepsLeft = b - 1
	fc = Fn10002(m, a0)
	a = m.M
	b = m.StepsLeft
	aC = fc
	goto bL
bM:
	m.StepsLeft = b - 1
	fe = Fn6036(m, v, aC, q)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		d = aC
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 27
		goto a
	}
	bO = fe
	goto bN
bO:
	fh = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = fh
	goto bP
bQ:
	bP = fi
	goto bR
bS:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(c == 28) != 0 {
		goto c0
	}
	a1 = Z
c1:
	fm = m.G1
	if fm == 0 {
		goto c2
	}
c3:
	a2 = a1
	goto bT
c0:
	m.StepsLeft = b - 1
	fk = Fn9994(m, 25298752, 3)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		d = Z
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 28
		goto a
	}
	a1 = fk
	goto c1
c2:
	*(*int32)(unsafe.Add(a, _consts[10])) = a1
	goto c3
bU:
	m.StepsLeft = b - 1
	fo = Fn10002(m, a2)
	a = m.M
	b = m.StepsLeft
	aD = fo
	goto bV
bW:
	m.StepsLeft = b - 1
	fq = Fn6036(m, v, aD, t)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		d = aD
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 29
		goto a
	}
	bQ = fq
	goto bX
bY:
	ft = *(*int32)(unsafe.Add(a, _consts[11]))
	aa = ft
	goto bZ
b0:
	bR = fu
	goto b1
b2:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(c == 30) != 0 {
		goto c4
	}
	a3 = aa
c5:
	fy = m.G1
	if fy == 0 {
		goto c6
	}
c7:
	a4 = a3
	goto b3
c4:
	m.StepsLeft = b - 1
	fw = Fn9994(m, 25230862, 12)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		d = aa
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 30
		goto a
	}
	a3 = fw
	goto c5
c6:
	*(*int32)(unsafe.Add(a, _consts[11])) = a3
	goto c7
b4:
	m.StepsLeft = b - 1
	fA = Fn10002(m, a4)
	a = m.M
	b = m.StepsLeft
	a5 = fA
	goto b5
b6:
	m.StepsLeft = b - 1
	fC = Fn6036(m, v, a5, u)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		d = a5
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 31
		goto a
	}
	goto e
b7:
	m.G0 = k + 192
	m.StepsLeft = b
	return v
}
func Fn1468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, dA, dB, dC, dD, dE, e, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, b, X, Y, i, u, ax, bQ, bR, bS, Z int32
	var ay, bT, aa, bU, bV, dU, dV, dW, dX, dY, dZ, d0, ab, d1, d2, ac int32
	var d3, ad, d4, ae, d5, bW, af, d6, az, v, bX, bY, bZ, b0, aA, b1 int32
	var b2, b3, aB, b4, b5, d7, L, b6, b7, aC, w, d, aD, x, d8, N int32
	var aE, d9, aF, ag, aG, ea, aH, b8, aI, eb, ec, y, ed, b9, aJ, ee int32
	var ef, eg, ca, cb, cc, ah, cd, ce, eh, cf, cg, ei, O, aK, aL, aM int32
	var g, q, ej, ch, ek, ci, cj, el, em, ai, en, eo, ck, cl, ep, j int32
	var aN, aO, aP, n, o, z, eq, cm, cn, h, p, aj, er, es, ak, et int32
	var eu, al, co, cp, ev, am, aQ, ew, aR, cq, aS, ex, ey, A, ez, cr int32
	var aT, eA, eB, eC, cs, aU, ct, eD, cu, cv, cw, cx, an, aV, aW, P int32
	var eE, eF, Q, cy, eG, eH, cz, eI, ao, eJ, eK, cA, cB, eL, aX, aY int32
	var eM, R, B, cC, cD, cE, cF, cG, cH, cI, ap, aZ, S, C, cJ, a0 int32
	var a1, a2, cK, cL, a3, cM, aq, a4, a5, cN, a6, cO, ar, a7, a8, a9 int32
	var cP, cQ, cR, ba, cS, bb, cT, T, D, bc, bd, be, bf, bg, bh, bi int32
	var eN, U, bj, cU, bk, bl, eO, cV, cW, bm, bn, bo, bp, bq, eP, eQ int32
	var eR, as, br, eS, bs, cX, bt, eT, eU, E, eV, cY, bu, eW, eX, eY int32
	var cZ, c0, c1, eZ, e0, e1, r, s, F, G, H, e2, bv, e3, at, bw int32
	var e4, bx, c2, by, e5, e6, I, e7, c3, bz, e8, e9, fa, c4, c5, c6 int32
	var fb, bA, J, bB, c7, c8, fc, c9, fd, bC, da, fe, db, ff, bD, dc int32
	var fg, dd, fh, bE, de, fi, df, dg, dh, fj, bF, fk, di, dj, dk, dl int32
	var dm, dn, au, V, av, W, aw, fl, do, bG, fm, dp, fn, fo, bH, fp int32
	var dq, fq, dr, fr, ds, dt, fs, K, t, ft, du, fu, fv, k, fw, dv int32
	var dw, dx, dy, fx, bI, bJ, bK, bL, bM, bN, bO, bP, fy, fz, fA, fB int32
	var fC, fD, f, fE, fF, fG int32
	var dz, fH, fI, fJ, fK int64
	l = 0
	dA = m.G1
	if dA == 2 {
		goto n
	}
	b = l0
	X = l1
	Y = l2
	i = l3
	u = l4
	ax = l5
	bQ = l
	bR = l
	bS = l
	Z = l
	ay = l
	bT = l
	aa = l
	bU = l
	bV = l
o:
	dU = m.G1
	if dU == 2 {
		goto p
	}
	ab = l
q:
	d1 = m.G1
	if d1 == 0 {
		goto r
	}
	w = bQ
	d = bR
	aD = bS
	x = bT
s:
	d8 = m.G1
	if d8 == 0 {
		goto t
	}
	O = i
	aK = w
	aL = aD
	aM = ay
	g = bU
	q = bV
u:
	ej = m.G1
	if O != 0 {
		goto v
	}
	ch = 1
w:
	if ch != 0 {
		goto x
	}
	cl = O
y:
	ep = m.G1
	if ep != 0 {
		goto z
	}
	j = b + 112
A:
	aN = cl
	aO = aK
	aP = aL
	n = Z
	o = aM
	z = x
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eq = m.G1
	if eq == 0 {
		goto B
	}
	h = aN
	p = aO
	aj = aP
C:
	er = m.G1
	if er == 0 {
		goto D
	}
	ak = aj
E:
	et = m.G1
	if et == 0 {
		goto F
	}
	cu = h
	cv = p
	cw = o
G:
	cx = cu
	an = cv
	aV = ak
	aW = n
	P = cw
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eE = m.G1
	eF = m.G1
	if eF != 0 {
		goto I
	}
	Q = base.B2i32(2 < uint32(an))
J:
	if Q != 0 {
		goto K
	}
	cy = 1
L:
	if cy != 0 {
		goto M
	}
	cB = Q
N:
	eL = m.G1
	if eL == 0 {
		goto O
	}
	be = cB
	bf = an
	bg = aV
	bh = aW
	bi = P
P:
	eN = m.G1
	if eN == 0 {
		au = be
		V = bf
		av = bg
		W = bh
		aw = bi
		goto Q
	}
	U = be
	bj = bf
	cU = bg
	bk = bh
	bl = bi
R:
	eO = m.G1
	if eO == 0 {
		goto S
	}
	cW = cU
T:
	bm = U
	bn = bj
	bo = cW
	bp = bk
	bq = bl
l:
	eP = m.G1
	if eP == 0 {
		goto U
	}
	r = bm
	s = bn
	F = bo
	G = bp
	H = bq
b:
	e2 = m.G1
	if e2 == 0 {
		goto V
	}
	dk = r
	dl = s
	dm = F
	dn = G
W:
	au = dk
	V = dl
	av = dm
	W = dn
	aw = H
Q:
	fl = m.G1
	if fl == 0 {
		goto X
	}
	bG = z
Y:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(ab == 2) != 0 {
		goto Z
	}
	bH = au
aa:
	fp = m.G1
	if bH != 0 {
		goto ab
	}
	dq = 1
ac:
	if dq == 0 {
		aN = bH
		aO = V
		aP = av
		n = W
		o = aw
		z = bG
		goto k
	}
	fq = m.G1
	if fq == 0 {
		k = d
		goto a
	}
	dr = W
ad:
	fr = m.G1
	if fr == 0 {
		goto ae
	}
	ds = dr
	dt = j
af:
	fs = m.G1
	if fs == 0 {
		goto ag
	}
	K = ds
	t = dt
c:
	ft = m.G1
	if ft == 0 {
		goto ah
	}
ai:
	k = d
a:
	fw = m.G1
	if fw != 0 {
		goto aj
	}
	dv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if dv != 0 {
		goto ak
	}
al:
	dw = 0
am:
	dx = k
	dy = dw
an:
	fx = m.G1
	if fx == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 60
	dE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dR = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dS = *(*int32)(unsafe.Add(a, uint32(e)+56))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = dF
	X = dT
	Y = dG
	i = dH
	u = dI
	ax = dJ
	bQ = dK
	bR = dL
	bS = dM
	Z = dN
	ay = dO
	bT = dP
	aa = dQ
	bU = dR
	bV = dS
	goto o
g:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = bP
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bJ
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bK
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bL
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bM
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bN
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bO
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = q
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 60
	m.StepsLeft = c
	return 0
p:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	ab = d0
	goto q
r:
	d2 = m.G0
	ac = d2 - 16
	m.G0 = ac
	if i != 0 {
		goto ap
	}
	b7 = 0
aq:
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 0
	m.StepsLeft = c - 1
	aC = Fn12738(m, 16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aC
	w = aC
	d = ac
	aD = base.B2i32(aC == 0)
	x = b7
	goto s
ap:
	if i&3 == 0 {
		v = i
		goto e
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d3 == 0 {
		goto ar
	}
	ad = i + 1
	if ad&3 == 0 {
		v = ad
		goto e
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if d4 == 0 {
		L = ad
		goto f
	}
	ae = i + 2
	if ae&3 == 0 {
		v = ae
		goto e
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if d5 == 0 {
		L = ae
		goto f
	}
	bW = 3
	af = i + bW
	if af&bW == 0 {
		v = af
		goto e
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if d6 == 0 {
		L = af
		goto f
	}
	az = i + 4
	if az&3 != 0 {
		L = az
		goto f
	}
	v = az
e:
	bX = v - 5
	bY = v - 4
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bZ = 4
	b0 = bX + bZ
	aA = bY + bZ
	b1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	b2 = -2139062144
	if (16843008-b1|b1)&b2 == b2 {
		bX = b0
		bY = aA
		goto as
	}
	b3 = b0
	aB = aA
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b4 = 1
	b5 = b3 + b4
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if d7 != 0 {
		b3 = b5
		aB = aB + b4
		goto at
	}
	L = b5
f:
	b6 = L - i
au:
	b7 = b6
	goto aq
ar:
	b6 = 0
	goto au
t:
	if aD != 0 {
		ds = Z
		dt = aa
		goto af
	}
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w + 16
	*(*int64)(unsafe.Add(a, uint32(w))) = dz
	N = d + 8
	aE = d + 12
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(x) < uint32(d9-aF) {
		goto aw
	}
	ag = d + 4
	aG = 1
	ea = *(*int32)(unsafe.Add(a, uint32(N)))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	b8 = (ea - aH) << (uint(aG) % 32)
	if uint32(b8) <= uint32(aG) {
		goto ax
	}
	aI = b8
ay:
	if aH != 0 {
		goto az
	}
	m.StepsLeft = c - 1
	ec = Fn12738(m, aI)
	a = m.M
	c = m.StepsLeft
	y = ec
aA:
	if y == 0 {
		goto aB
	}
	ed = *(*int32)(unsafe.Add(a, uint32(N)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aJ = ed - b9
	if aJ != 0 {
		goto aC
	}
aD:
	ee = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = y + (ee - b9)
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	eg = *(*int32)(unsafe.Add(a, uint32(ag)))
	ca = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = y + (ef-eg)<<(uint(ca)%32)
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	cb = ca
aE:
	if cb != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	k = d
	goto a
aw:
	cc = base.B2i32(uint32(x) < 2)
	if cc == 0 {
		goto aF
	}
	cf = cc
	cg = ay
aG:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O = ei
	aK = aF
	aL = cf
	aM = cg
	g = N
	q = aE
	goto u
ax:
	aI = aG
	goto ay
az:
	m.StepsLeft = c - 1
	eb = Fn12744(m, aH, aI)
	a = m.M
	c = m.StepsLeft
	y = eb
	goto aA
aB:
	cb = 0
	goto aE
aC:
	base.MemoryFill(m, y+aJ, int32(0), aJ)
	goto aD
aF:
	ah = x - 1
	cd = 0
	ce = base.B2i32(ah == cd)
	if ce == cd {
		goto aH
	}
aI:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah + eh
	cf = ce
	cg = ah
	goto aG
aH:
	base.MemoryCopy(m, aF, i+1, ah)
	goto aI
v:
	ch = ej
	goto w
x:
	ek = m.G1
	ci = 0
	if base.B2i32(ek == ci)|base.B2i32(ab == ci) != 0 {
		goto aJ
	}
	ai = O
aK:
	en = m.G1
	if en == 0 {
		goto aL
	}
	ck = ai
aM:
	cl = ck
	goto y
aJ:
	cj = 1
	m.StepsLeft = c - 1
	el = Fn1147(m, b, cj)
	a = m.M
	c = m.StepsLeft
	em = m.G1
	if em == cj {
		bI = O
		bJ = aK
		bK = aL
		bL = Z
		bM = aM
		bN = x
		bO = aa
		bP = 0
		goto g
	}
	ai = el
	goto aK
aL:
	eo = base.B2i32(ai == 0)
	if ai == 0 {
		k = d
		goto a
	}
	ck = eo
	goto aM
z:
	j = aa
	goto A
B:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	h = cn
	p = cm
	aj = base.B2i32(uint32((cn-48)&255) < 10)
	goto C
D:
	if aj != 0 {
		r = h
		s = p
		F = aj
		G = n
		H = o
		goto b
	}
	es = base.B2i32(uint32((h&223-65)&255) < 26)
	if uint32((h&223-65)&255) < 26 {
		r = h
		s = p
		F = es
		G = n
		H = o
		goto b
	}
	ak = h - 33
	goto E
F:
	switch ak {
	case 0, 3, 5, 6, 7, 8, 9, 10, 12, 13, 14, 25, 26, 28, 30, 31, 62, 93:
		r = h
		s = p
		F = ak
		G = n
		H = o
		goto b
	default:
	case 4:
		goto aN
	}
	eu = base.B2i32(X == 0)
	if X == 0 {
		bm = h
		bn = p
		bo = eu
		bp = n
		bq = o
		goto l
	}
	al = h - 91
	switch al {
	case 0, 2:
		r = h
		s = p
		F = al
		G = n
		H = o
		goto b
	case 1:
		bm = h
		bn = p
		bo = al
		bp = n
		bq = o
		goto l
	default:
		U = h
		bj = p
		cU = al
		bk = n
		bl = o
		goto R
	}
aN:
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ev = base.B2i32(uint32(cp+5) < uint32(co))
	if uint32(cp+5) < uint32(co) {
		ct = ev
		goto m
	}
	am = d + 4
	aQ = 1
	ew = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	cq = (ew - aR) << (uint(aQ) % 32)
	if uint32(cq) <= uint32(aQ) {
		goto aO
	}
	aS = cq
aP:
	if aR != 0 {
		goto aQ
	}
	m.StepsLeft = c - 1
	ey = Fn12738(m, aS)
	a = m.M
	c = m.StepsLeft
	A = ey
aR:
	if A == 0 {
		goto aS
	}
	ez = *(*int32)(unsafe.Add(a, uint32(g)))
	cr = *(*int32)(unsafe.Add(a, uint32(am)))
	aT = ez - cr
	if aT != 0 {
		goto aT
	}
aU:
	eA = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A + (eA - cr)
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	eC = *(*int32)(unsafe.Add(a, uint32(am)))
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = A + (eB-eC)<<(uint(cs)%32)
	*(*int32)(unsafe.Add(a, uint32(am))) = A
	aU = cs
aV:
	if aU != 0 {
		ct = aU
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	k = d
	goto a
m:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cu = ct
	cv = eD
	cw = 0
	goto G
aO:
	aS = aQ
	goto aP
aQ:
	m.StepsLeft = c - 1
	ex = Fn12744(m, aR, aS)
	a = m.M
	c = m.StepsLeft
	A = ex
	goto aR
aS:
	aU = 0
	goto aV
aT:
	base.MemoryFill(m, A+aT, int32(0), aT)
	goto aU
I:
	Q = cx
	goto J
K:
	cy = eE
	goto L
M:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(ab == 1) != 0 {
		goto aW
	}
	ao = Q
aX:
	eJ = m.G1
	if eJ == 0 {
		goto aY
	}
	cA = ao
aZ:
	cB = cA
	goto N
aW:
	m.StepsLeft = c - 1
	eH = Fn1147(m, b, 3)
	a = m.M
	c = m.StepsLeft
	cz = 1
	eI = m.G1
	if eI == cz {
		bI = Q
		bJ = an
		bK = aV
		bL = aW
		bM = P
		bN = z
		bO = j
		bP = cz
		goto g
	}
	ao = eH
	goto aX
aY:
	eK = base.B2i32(ao == 0)
	if ao == 0 {
		k = d
		goto a
	}
	cA = eK
	goto aZ
O:
	aX = 25184111
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if eM != 37 {
		K = aX
		t = j
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+1)))
	if uint32((R-48)&255) < 10 {
		goto a0
	}
	switch R&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		K = aX
		t = j
		goto c
	}
a0:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+2)))
	cC = B - 48
	if uint32(cC&255) < 10 {
		goto a1
	}
	switch B&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		K = aX
		t = j
		goto c
	}
a1:
	if 96 < uint32(B&255) {
		goto a2
	}
	cD = cC
a3:
	if uint32((B-65)&255) < 6 {
		goto a4
	}
	cE = cD
a5:
	cF = R << 4
	cG = cF - 112
	if 96 < uint32(R&255) {
		goto a6
	}
	cH = cF
a7:
	if uint32((R-65)&255) < 6 {
		goto a8
	}
	cI = cH
a9:
	ap = base.I32_extend8_s(cE + cI)
	if P == 0 {
		goto ba
	}
	if ap <= -65 {
		S = P
		goto d
	}
	K = 25184142
	t = j
	goto c
a2:
	cD = B - 87
	goto a3
a4:
	cE = B - 55
	goto a5
a6:
	cH = cG
	goto a7
a8:
	cI = cG
	goto a9
d:
	C = 1
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cJ + C
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(ap)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0 + C
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1 + C
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2 - C
	cK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cL = int32(*(*int8)(unsafe.Add(a, uint32(cK))))
	if 0 <= cL {
		aq = C
		goto h
	}
	a3 = cL & 255
	if a3&224 == 192 {
		aq = 2
		goto h
	}
	if a3&240 == 224 {
		aq = 3
		goto h
	}
	if a3&248 == 240 {
		goto bb
	}
	cM = 0
bc:
	aq = cM
h:
	a4 = 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1 + a4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0 + a4
	a5 = aq + cK
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2 - a4
	cN = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	if 0 <= cN {
		ar = C
		goto i
	}
	a6 = cN & 255
	if a6&224 == 192 {
		goto bd
	}
	if a6&240 == 224 {
		goto be
	}
	if a6&248 == 240 {
		goto bf
	}
	cO = 0
bg:
	ar = cO
i:
	a7 = 3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1 + a7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0 + a7
	a8 = ar + a5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	a9 = a2 - a7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	cP = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	cQ = 0
	cR = base.B2i32(cP < cQ)
	if cR == cQ {
		T = cR
		D = 1
		goto j
	}
	ba = cP & 255
	cS = base.B2i32(ba&224 != 192)
	if cS == 0 {
		T = cS
		D = 2
		goto j
	}
	bb = base.B2i32(ba&240 != 224)
	if bb == 0 {
		T = bb
		D = 3
		goto j
	}
	if ba&248 == 240 {
		goto bh
	}
	cT = 0
bi:
	T = bb
	D = cT
j:
	bc = D + a8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	bd = S - 1
	if bd != 0 {
		cx = bc
		an = a9
		aV = D
		aW = T
		P = bd
		goto H
	}
	be = bc
	bf = a9
	bg = D
	bh = T
	bi = bd
	goto P
bj:
	S = 4
	goto d
ba:
	if 0 <= ap {
		goto bk
	}
	aZ = ap & 255
	if aZ&224 == 192 {
		goto bl
	}
	if aZ&240 == 224 {
		goto bm
	}
	if aZ&248 == 240 {
		goto bj
	}
	K = 25184211
	t = j
	goto c
bk:
	S = 1
	goto d
bl:
	S = 2
	goto d
bm:
	S = 3
	goto d
bb:
	cM = 4
	goto bc
bd:
	ar = 2
	goto i
be:
	ar = 3
	goto i
bf:
	cO = 4
	goto bg
bh:
	cT = 4
	goto bi
S:
	cV = base.B2i32(U == 44)
	if U == 44 {
		r = U
		s = bj
		F = cV
		G = bk
		H = bl
		goto b
	}
	cW = cV
	goto T
U:
	if z != 0 {
		e1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(ax))) = e1
		dx = d
		dy = 1
		goto an
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(eR+5) < uint32(eQ) {
		goto bn
	}
	as = d + 4
	br = 1
	eS = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(as)))
	cX = (eS - bs) << (uint(br) % 32)
	if uint32(cX) <= uint32(br) {
		goto bo
	}
	bt = cX
bp:
	if bs != 0 {
		goto bq
	}
	m.StepsLeft = c - 1
	eU = Fn12738(m, bt)
	a = m.M
	c = m.StepsLeft
	E = eU
br:
	if E == 0 {
		goto bs
	}
	eV = *(*int32)(unsafe.Add(a, uint32(g)))
	cY = *(*int32)(unsafe.Add(a, uint32(as)))
	bu = eV - cY
	if bu != 0 {
		goto bt
	}
bu:
	eW = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E + (eW - cY)
	eX = *(*int32)(unsafe.Add(a, uint32(g)))
	eY = *(*int32)(unsafe.Add(a, uint32(as)))
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = E + (eX-eY)<<(uint(cZ)%32)
	*(*int32)(unsafe.Add(a, uint32(as))) = E
	c0 = cZ
bv:
	if c0 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		k = d
		goto a
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25317750
	if Y != 0 {
		goto bw
	}
	c1 = 25253046
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c1
	fH = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fH
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eZ
	fI = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fI
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e0
	k = d
	goto a
bo:
	bt = br
	goto bp
bq:
	m.StepsLeft = c - 1
	eT = Fn12744(m, bs, bt)
	a = m.M
	c = m.StepsLeft
	E = eT
	goto br
bs:
	c0 = 0
	goto bv
bt:
	base.MemoryFill(m, E+bu, int32(0), bu)
	goto bu
bw:
	c1 = 25255791
	goto bx
V:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bv) <= uint32(e3+5) {
		goto by
	}
	bA = r
	J = s
bz:
	if base.I32_extend8_s(bA) < 0 {
		goto bA
	}
	bE = J
bB:
	de = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE + de
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	df = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dg = df + de
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dg
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(fi)
	dh = dg
bC:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fj + bF
	fk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fk + bF
	di = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dj = di - bF
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dj
	dk = di
	dl = dj
	dm = dh
	dn = bv
	goto W
by:
	at = d + 4
	bw = 1
	e4 = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, uint32(at)))
	c2 = (e4 - bx) << (uint(bw) % 32)
	if uint32(c2) <= uint32(bw) {
		goto bD
	}
	by = c2
bE:
	if bx != 0 {
		goto bF
	}
	m.StepsLeft = c - 1
	e6 = Fn12738(m, by)
	a = m.M
	c = m.StepsLeft
	I = e6
bG:
	if I == 0 {
		goto bH
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(g)))
	c3 = *(*int32)(unsafe.Add(a, uint32(at)))
	bz = e7 - c3
	if bz != 0 {
		goto bI
	}
bJ:
	e8 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = I + (e8 - c3)
	e9 = *(*int32)(unsafe.Add(a, uint32(g)))
	fa = *(*int32)(unsafe.Add(a, uint32(at)))
	c4 = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = I + (e9-fa)<<(uint(c4)%32)
	*(*int32)(unsafe.Add(a, uint32(at))) = I
	c5 = c4
bK:
	if c5 == 0 {
		dr = bv
		goto ad
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	bA = fb
	J = c6
	goto bz
bD:
	by = bw
	goto bE
bF:
	m.StepsLeft = c - 1
	e5 = Fn12744(m, bx, by)
	a = m.M
	c = m.StepsLeft
	I = e5
	goto bG
bH:
	c5 = 0
	goto bK
bI:
	base.MemoryFill(m, I+bz, int32(0), bz)
	goto bJ
bA:
	bB = bA & 255
	if bB&224 != 192 {
		goto bL
	}
	bD = J
bM:
	dc = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD + dc
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dd + dc
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(fg)
	fh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bE = fh
	goto bB
bL:
	c7 = base.B2i32(bB&240 == 224)
	if c7 == 0 {
		goto bN
	}
	bC = J
bO:
	da = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bC + da
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	db = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = db + da
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(fe)
	ff = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bD = ff
	goto bM
bN:
	if bB&248 != 240 {
		dh = c7
		goto bC
	}
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J + c8
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c9 + c8
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(fc)
	fd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bC = fd
	goto bO
X:
	do = z + 1
	if V != 0 {
		aN = au
		aO = V
		aP = av
		n = W
		o = aw
		z = do
		goto k
	}
	bG = do
	goto Y
Z:
	dp = 1
	m.StepsLeft = c - 1
	fn = Fn1147(m, b, dp)
	a = m.M
	c = m.StepsLeft
	fo = m.G1
	if fo == dp {
		bI = au
		bJ = V
		bK = av
		bL = W
		bM = aw
		bN = bG
		bO = j
		bP = 2
		goto g
	}
	bH = fn
	goto aa
ab:
	dq = fp
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	k = d
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	k = d
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	if Y != 0 {
		goto bP
	}
	du = 25253046
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = du
	fJ = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fJ
	fu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fu
	fK = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fK
	fv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fv
	goto ai
bP:
	du = 25255791
	goto bQ
aj:
	dw = b
	goto am
ak:
	m.StepsLeft = c - 1
	Fn12741(m, dv)
	a = m.M
	c = m.StepsLeft
	goto al
ao:
	m.G0 = dx + 16
	m.StepsLeft = c
	return dy
}
func Fn1623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, fL, fM, fN, fO, fP, z, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, f1, K, x, L, b0, P, c6, b1, b2, c7, c8, f, e, f2 int32
	var f3, f4, f5, f6, f7, f8, g, f9, c9, b3, b4, d, aa, ga, da, a0 int32
	var gb, gc, gd, ge, gf, a1, gg, gh, gi, gj, ab, an, aA, db, gk, gl int32
	var gm, gn, gp, gq, gr, b5, gs, ao, gt, gu, dc, dd, de, a2, a3, gv int32
	var b6, df, gw, dg, gx, gy, gz, dh, gA, di, a4, a5, gB, gC, b7, gD int32
	var dj, gE, gF, dk, dl, dm, dn, gG, gH, gI, gJ, gK, gL, a6, gM, gN int32
	var gO, do, gP, h, gQ, dp, a7, a8, gR, gS, dq, gT, a9, ac, gU, ba int32
	var gV, dr, ds, dt, b8, gW, du, gX, gY, gZ, dv, g0, bb, ap, aq, ar int32
	var g1, g2, g3, bc, g4, dw, bd, aB, N, aC, g5, be, g6, b9, g7, g8 int32
	var g9, ha, hb, dx, hc, hd, bf, dy, he, hf, hg, hh, hi, hj, hk, dz int32
	var hl, dA, ai, dB, hm, hn, ho, dC, hp, hq, ca, hr, dD, hs, ht, hu int32
	var hv, hw, hx, hy, dE, hz, hA, hB, dF, hC, dG, hD, dH, dI, dJ, hE int32
	var hF, Q, w, aD, T, hG, hH, dK, dL, bg, bh, hI, dM, hJ, hK, hL int32
	var dN, ad, hM, hN, dO, dP, bi, bj, hO, dQ, hP, hQ, hR, dR, aj, hS int32
	var dS, bk, hT, hU, hV, cb, hW, R, v, cc, c, hX, bl, hY, hZ, dT int32
	var dU, bm, bn, h0, dV, h1, h2, h3, dW, aE, h4, h5, dX, dY, bo, aF int32
	var h6, dZ, h7, h8, h9, d0, cd, ia, ib, bp, d1, ic, id, ie, d2, d3 int32
	var ig, ce, d4, d5, d6, ih, d7, U, as, at, bq, br, ii, d8, d9, bs int32
	var bt, ij, ea, ik, il, im, eb, in, io, ec, ae, bu, ip, cf, iq, ed int32
	var ir, is, it, ee, bv, af, au, iu, ef, iv, iw, ix, iy, iz, eg, iA int32
	var iB, bw, eh, iC, cg, iD, iE, iF, iG, iH, iI, iJ, iK, ei, iL, iM int32
	var ch, iN, ej, iO, iP, ci, iQ, iR, iS, iT, iU, iV, ek, iW, iX, iY int32
	var el, iZ, aG, i0, aH, i1, i2, i3, bx, i4, em, i5, en, eo, cj, aI int32
	var ck, cl, aJ, i6, ep, i7, i8, eq, cm, by, i9, er, es, ja, et, av int32
	var cn, co, eu, jb, jc, ev, cp, ew, bz, aK, ex, jd, je, jf, jg, jh int32
	var ji, ey, jj, bA, bB, cq, cr, cs, jk, jl, jm, S, jn, ct, ez, eA int32
	var jo, cu, eB, ag, V, bC, aL, bD, jp, eC, eD, bE, aM, jq, eE, jr int32
	var js, jt, eF, bF, ju, cv, jv, bG, eG, jw, jx, jy, eH, bH, bI, aw int32
	var jz, eI, jA, jB, jC, jD, jE, eJ, jF, jG, bJ, eK, jH, cw, jI, jJ int32
	var jK, jL, jM, jN, jO, jP, eL, jQ, jR, cx, jS, eM, jT, jU, cy, jV int32
	var jW, jX, jY, jZ, j0, eN, j1, j2, j3, eO, j4, aN, j5, aO, j6, j7 int32
	var j8, bK, j9, eP, eQ, cz, cA, cB, cC, ka, eR, eS, ah, ak, eT, cD int32
	var eU, kb, cE, cF, kc, kd, eV, ke, kf, kg, kh, aP, ki, cG, cH, kj int32
	var kk, eW, kl, aQ, bL, bM, aR, km, kn, ko, ax, kp, eX, eY, eZ, kq int32
	var aS, kr, cI, e0, ks, kt, ku, kv, kw, kx, e1, ky, e2, e3, cJ, cK int32
	var bN, bO, cL, u, W, X, Y, kz, bP, kA, e4, kB, cM, e5, kC, e6 int32
	var cN, e7, kD, e8, al, O, aT, cO, cP, kE, aU, cQ, cR, kF, e9, fa int32
	var kG, kH, fb, bQ, aV, ay, aW, kI, cS, kJ, kK, kL, kM, kN, bR, kO int32
	var kP, kQ, kR, bS, cT, fc, fd, kS, kT, kU, kV, kW, kX, kY, fe, kZ int32
	var k0, k1, cU, cV, k2, ff, k3, k4, fg, k5, k6, k7, k8, k9, la, lb int32
	var bT, lc, ld, le, fh, lf, aX, lg, lh, aY, li, lj, lk, ll, lm, ln int32
	var fi, lo, lp, cW, bU, lq, lr, ls, lt, lu, lv, lw, cX, lx, fj, ly int32
	var lz, cY, lA, lB, fk, lC, fl, fm, lD, lE, lF, lG, lH, lI, fn, lJ int32
	var lK, lL, lM, lN, az, bV, bW, bX, cZ, lO, fo, fp, fq, lP, c0, lQ int32
	var lR, lS, lT, lU, c1, lV, lW, lX, aZ, fr, fs, lY, lZ, l5, l6, l7 int32
	var l8, l9, ft, ma, fu, mb, bY, bZ, mc, fv, c2, md, me, am, mf, c3 int32
	var fw, mg, fx, fy, mh, mi, mj, mk, ml, mm, c4, mn, mo, mp, fz, mq int32
	var fA, A, B, C, D, E, F, G, y, H, I, mr, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, ms, mt, c5, mu, mv, mw, i, j, k, l int32
	var n, o, p, q, r, s, t, mx, my, mz, mA, mB, mC, J, mD, mE int32
	var mF int32
	_ = lB
	Z = 0
	fL = m.G1
	if fL == 2 {
		goto t
	}
	K = l0
	x = l1
	L = l2
	b0 = l3
	P = l4
	c6 = Z
	b1 = Z
	b2 = Z
	c7 = Z
	c8 = Z
	f = Z
	e = Z
u:
	f2 = m.G1
	if f2 == 2 {
		goto v
	}
	g = Z
w:
	f9 = m.G1
	if f9 == 0 {
		goto x
	}
	b4 = c6
	d = c7
	aa = c8
y:
	ga = m.G1
	da = 0
	if base.B2i32(ga == da)|base.B2i32(g == da) != 0 {
		goto z
	}
	h = b1
A:
	gQ = m.G1
	if gQ == 0 {
		goto B
	}
	a7 = b4
	a8 = b2
C:
	gR = m.G1
	if gR == 0 {
		goto D
	}
	a9 = a7
	ac = a8
E:
	gU = m.G1
	if gU == 0 {
		goto F
	}
	ba = a9
G:
	gV = m.G1
	if gV == 0 {
		goto H
	}
	b8 = ba
I:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(g == 1) != 0 {
		goto J
	}
K:
	gY = m.G1
	if gY == 0 {
		goto L
	}
	bb = K
	ap = x
	aq = P
	ar = b8
M:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
	bc = bb
O:
	g4 = m.G1
	if g4 == 0 {
		goto P
	}
	bd = bc
	aB = ap
	N = aq
	aC = ar
c:
	g5 = m.G1
	if g5 != 0 {
		goto Q
	}
	be = aa + 12
R:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	dG = be
T:
	hD = m.G1
	if hD == 0 {
		goto U
	}
	Q = dG
	w = aB
	aD = aC
	T = ac
V:
	hG = m.G1
	if hG == 0 {
		goto W
	}
	bg = L
	bh = h
X:
	hI = m.G1
	if bg != 0 {
		goto Y
	}
	dM = 1
Z:
	if dM != 0 {
		goto aa
	}
	ad = bh
ab:
	hM = m.G1
	if hM == 0 {
		goto ac
	}
	bi = bg
	bj = aD
ad:
	hO = m.G1
	if bi != 0 {
		goto ae
	}
	dQ = 1
af:
	if dQ != 0 {
		goto ag
	}
	aj = bj
ah:
	hS = m.G1
	if hS == 0 {
		goto ai
	}
	bk = bi
aj:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(g == 6) != 0 {
		goto ak
	}
	cb = Q
al:
	hW = m.G1
	if hW == 0 {
		A = cb
		B = w
		C = bk
		D = N
		E = aj
		F = ad
		G = T
		y = d
		H = f
		I = e
		goto b
	}
	R = cb
	v = bk
	cc = aj
	c = ad
am:
	hX = m.G1
	if hX != 0 {
		goto an
	}
	bl = base.B2i32(N == 0)
ao:
	hY = m.G1
	if hY == 0 {
		goto ap
	}
	bm = bl
	bn = cc
aq:
	h0 = m.G1
	if bm != 0 {
		goto ar
	}
	dV = 1
as:
	if dV != 0 {
		goto at
	}
	aE = bn
au:
	h4 = m.G1
	if h4 == 0 {
		goto av
	}
	bo = bm
	aF = T
aw:
	h6 = m.G1
	if aF != 0 {
		goto ax
	}
	dZ = 1
ay:
	if dZ != 0 {
		goto az
	}
	cd = bo
aA:
	ia = m.G1
	ib = m.G1
	if ib != 0 {
		goto aB
	}
	bp = base.B2i32(cd == aE)
aC:
	if bp != 0 {
		goto aD
	}
	d1 = 1
aE:
	if d1 != 0 {
		goto aF
	}
	d3 = R
aG:
	ig = m.G1
	if ig == 0 {
		goto aH
	}
	U = d3
	as = w
	at = bp
	bq = aE
	br = aF
aI:
	ii = m.G1
	if ii == 0 {
		goto aJ
	}
	bs = bq
	bt = br
aK:
	ij = m.G1
	if bt != 0 {
		goto aL
	}
	ea = 1
aM:
	if ea != 0 {
		goto aN
	}
	ae = as
	bu = bs
aO:
	ip = m.G1
	if ip == 0 {
		goto aP
	}
	bv = at
	af = bu
	au = bt
aQ:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(g == 11) != 0 {
		goto aR
	}
	aG = ae
aS:
	i0 = m.G1
	if i0 != 0 {
		goto aT
	}
	aH = bv + au
aU:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(g == 12) != 0 {
		goto aV
	}
	bx = U
aW:
	i4 = m.G1
	if i4 == 0 {
		goto aX
	}
	en = bx
	eo = aG
aY:
	cj = en
	aI = eo
	ck = aH
	cl = af
	aJ = au
e:
	i6 = m.G1
	if i6 == 0 {
		goto aZ
	}
	bA = cj
	bB = aI
	cq = ck
	cr = cl
	cs = aJ
a0:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(g == 13) != 0 {
		goto a1
	}
	S = f
a2:
	jn = m.G1
	if jn == 0 {
		goto a3
	}
	ag = bA
	V = bB
	bC = cq
	aL = cr
	bD = cs
a4:
	jp = m.G1
	if jp == 0 {
		goto a5
	}
	bE = bC
	aM = bD
a6:
	jq = m.G1
	if aM != 0 {
		goto a7
	}
	eE = 1
a8:
	if eE != 0 {
		goto a9
	}
	bF = bE
ba:
	ju = m.G1
	if ju == 0 {
		goto bb
	}
	bH = bF
	bI = aL
	aw = aM
bc:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(g == 15) != 0 {
		goto bd
	}
	aN = bI
be:
	j5 = m.G1
	if j5 != 0 {
		goto bf
	}
	aO = bH + aw
bg:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(g == 16) != 0 {
		goto bh
	}
	bK = ag
bi:
	j9 = m.G1
	if j9 == 0 {
		goto bj
	}
	eQ = bK
bk:
	cz = eQ
	cA = aO
	cB = aN
	cC = aw
f:
	ka = m.G1
	if ka != 0 {
		goto bl
	}
	eR = 0
bm:
	eS = cz
	ah = V
	ak = eR
	eT = cB
	cD = cC
	eU = e
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = m.G1
	if kb == 0 {
		goto bo
	}
	aQ = eS
	bL = eT
	bM = cD
	aR = eU
bp:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(g == 17) != 0 {
		goto bq
	}
	ax = bL
br:
	kp = m.G1
	if kp == 0 {
		goto bs
	}
	eZ = aQ
bt:
	kq = m.G1
	if kq == 0 {
		goto bu
	}
	e2 = eZ
	e3 = ah
bv:
	cJ = e2
	cK = e3
	bN = v
	bO = ak
	cL = ax
	u = c
	W = bM
	X = S
	Y = aR
g:
	kz = m.G1
	if kz == 0 {
		goto bw
	}
	al = cJ
	O = cK
	aT = bN
	cO = bO
	cP = cL
bx:
	kE = m.G1
	if kE == 0 {
		goto by
	}
	bQ = al
	aV = aT
	ay = cO
	aW = cP
bz:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(g == 18) != 0 {
		goto bA
	}
	aX = d
bB:
	lg = m.G1
	if lg == 0 {
		goto bC
	}
	aY = bQ
bD:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(g == 19) != 0 {
		goto bE
	}
bF:
	lN = m.G1
	if lN == 0 {
		A = aY
		B = O
		C = aV
		D = ay
		E = aW
		F = u
		G = W
		y = aX
		H = X
		I = Y
		goto b
	}
	az = aY
	bV = aV
	bW = ay
	bX = aW
	cZ = aX
bG:
	lO = m.G1
	fo = 0
	if base.B2i32(lO == fo)&base.B2i32(fo <= az+1073741824) != 0 {
		goto bH
	}
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(g == 20) != 0 {
		goto bI
	}
	fA = cZ
bJ:
	A = az
	B = O
	C = bV
	D = bW
	E = bX
	F = u
	G = W
	y = fA
	H = X
	I = Y
b:
	mr = m.G1
	if mr == 0 {
		goto bK
	}
	fB = A
	fC = B
	fD = C
	fE = D
	fF = E
	fG = F
	fH = G
	fI = y
	fJ = H
	fK = I
bL:
	ms = m.G1
	if ms == 0 {
		goto bM
	}
	c5 = fB
bN:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(g == 21) != 0 {
		goto bO
	}
bP:
	mw = m.G1
	if mw == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 48
	fP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(z)))
	fR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fU = *(*int32)(unsafe.Add(a, uint32(z)+20))
	fV = *(*int32)(unsafe.Add(a, uint32(z)+24))
	fW = *(*int32)(unsafe.Add(a, uint32(z)+28))
	fX = *(*int32)(unsafe.Add(a, uint32(z)+32))
	fY = *(*int32)(unsafe.Add(a, uint32(z)+36))
	fZ = *(*int32)(unsafe.Add(a, uint32(z)+40))
	f0 = *(*int32)(unsafe.Add(a, uint32(z)+44))
	f1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	K = fQ
	x = f1
	L = fR
	b0 = fS
	P = fT
	c6 = fU
	b1 = fV
	b2 = fW
	c7 = fY
	c8 = fX
	f = fZ
	e = f0
	goto u
a:
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = t
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 4
	mC = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = s
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 48
	m.StepsLeft = b
	return 0
v:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	g = f8
	goto w
x:
	c9 = m.G0
	b3 = c9 - 16
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = x
	b4 = c9
	d = 2
	aa = b3
	goto y
z:
	a0 = 0
	gb = m.G1
	if gb == 2 {
		goto bR
	}
	ab = K
	an = 25746204
	aA = a0
	db = a0
bS:
	gk = m.G1
	if gk == 2 {
		goto bT
	}
	b5 = a0
bU:
	gs = m.G1
	if gs != 0 {
		goto bV
	}
	ao = base.B2i32(ab == 0)
bW:
	gt = m.G1
	if gt == 0 {
		goto bX
	}
	de = a0
	a2 = aA
	a3 = ao
bY:
	gv = m.G1
	if gv == 0 {
		goto bZ
	}
b0:
	gw = m.G1
	dg = 0
	if base.B2i32(gw == dg)|base.B2i32(b5 == dg) != 0 {
		goto b1
	}
b2:
	gy = m.G1
	if gy == 0 {
		goto b3
	}
b4:
	gz = m.G1
	if gz == 0 {
		goto b5
	}
	a4 = a2
	a5 = a3
d:
	gB = m.G1
	if gB == 0 {
		goto b6
	}
	b7 = an
b7:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(b5 == 1) != 0 {
		goto b8
	}
b9:
	gF = m.G1
	if gF == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gP = m.G1
	if gP == 1 {
		i = K
		j = x
		k = L
		l = P
		n = b4
		o = b1
		p = b2
		q = d
		r = f
		s = e
		t = 0
		goto a
	}
	h = do
	goto A
bR:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 16
	gf = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(a1)))
	gh = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ab = gg
	an = gh
	aA = gj
	db = gi
	goto bS
i:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = dn
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ab
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = dl
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 16
	do = 0
	goto h
bT:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	b5 = gr
	goto bU
bV:
	ao = db
	goto bW
bX:
	if ao != 0 {
		a4 = aA
		a5 = ao
		goto d
	}
	if ab&3 != 0 {
		a4 = aA
		a5 = ao
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gu&31 != 12 {
		a4 = aA
		a5 = ao
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	dd = dc & -2
	de = dd
	a2 = dc
	a3 = dd
	goto bY
bZ:
	b6 = de
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == b6 {
		goto b4
	}
	df = *(*int32)(unsafe.Add(a, uint32(b6+52)))
	if df != 0 {
		b6 = df
		goto cb
	}
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn5122(m, a3, an)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		dk = an
		dl = a2
		dm = a3
		dn = 0
		goto i
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	dh = ab + 20
	if a2&1 != 0 {
		goto cc
	}
	gA = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = gA
cd:
	do = di
	goto h
cc:
	di = dh
	goto cd
b6:
	gC = *(*int32)(unsafe.Add(a, uint32(an)))
	b7 = gC
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn5123(m, ab, b7)
	a = m.M
	b = m.StepsLeft
	dj = 1
	gE = m.G1
	if gE == dj {
		dk = b7
		dl = a4
		dm = a5
		dn = dj
		goto i
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = dp
	a8 = base.B2i32(dp == 2)
	goto C
D:
	if a8 != 0 {
		fB = K
		fC = x
		fD = L
		fE = P
		fF = a7
		fG = h
		fH = a8
		fI = d
		fJ = f
		fK = e
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 2
	gS = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = gS & -2
	dq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a9 = base.B2i32(gT < dq)
	ac = dq
	goto E
F:
	if a9 != 0 {
		A = K
		B = x
		C = L
		D = P
		E = a9
		F = h
		G = ac
		y = d
		H = f
		I = e
		goto b
	}
	ba = base.B2i32(x == 0)
	goto G
H:
	if ba != 0 {
		bd = K
		aB = x
		N = P
		aC = ba
		goto c
	}
	dr = x & 3
	if dr != 0 {
		bd = K
		aB = x
		N = P
		aC = dr
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	dt = base.B2i32(ds&31 != 6)
	if ds&31 != 6 {
		bd = K
		aB = x
		N = P
		aC = dt
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = x
	b8 = dt
	goto I
J:
	m.StepsLeft = b - 1
	Fn5652(m, K, x)
	a = m.M
	b = m.StepsLeft
	du = 1
	gX = m.G1
	if gX == du {
		i = K
		j = x
		k = L
		l = P
		n = b8
		o = h
		p = ac
		q = d
		r = f
		s = e
		t = du
		goto a
	}
	goto K
L:
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if P != 0 {
		goto ce
	}
	dv = 999
cf:
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bb = g0
	ap = gZ
	aq = dv
	ar = h + 16
	goto M
ce:
	dv = 998
	goto cf
N:
	m.StepsLeft = b - 1
	g2 = Fn8783(m, bb, ap, aq, h, ar)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		i = bb
		j = ap
		k = L
		l = aq
		n = ar
		o = h
		p = ac
		q = d
		r = f
		s = e
		t = 2
		goto a
	}
	bc = g2
	goto O
P:
	dw = base.B2i32(bc != -1)
	if bc != -1 {
		cJ = dw
		cK = ap
		bN = L
		bO = aq
		cL = ar
		u = h
		W = ac
		X = f
		Y = e
		goto g
	}
	A = dw
	B = ap
	C = L
	D = aq
	E = ar
	F = h
	G = ac
	y = d
	H = f
	I = e
	goto b
Q:
	be = bd
	goto R
S:
	b9 = 0
	g7 = m.G1
	if g7 == 2 {
		goto cg
	}
	bf = be
	dy = b9
ch:
	he = m.G1
	if he == 2 {
		goto ci
	}
	dz = b9
cj:
	hl = m.G1
	if hl == 0 {
		goto ck
	}
	ai = dy
	dB = b9
cl:
	hm = m.G1
	if hm == 0 {
		goto cm
	}
cn:
	ho = m.G1
	dC = 0
	if base.B2i32(ho == dC)|base.B2i32(dz == dC) != 0 {
		goto co
	}
	ca = ai
cp:
	hr = m.G1
	if hr == 0 {
		goto cq
	}
cr:
	dD = ca
cs:
	hs = m.G1
	if hs == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hC = m.G1
	if hC == 1 {
		i = be
		j = aB
		k = L
		l = N
		n = aC
		o = h
		p = ac
		q = d
		r = f
		s = e
		t = 3
		goto a
	}
	dG = dF
	goto T
cg:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 8
	hb = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(dx)))
	hd = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	bf = hc
	dy = hd
	goto ch
cu:
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = 0
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 4
	hy = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bf
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = ai
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 8
	dF = 0
	goto j
ci:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	dz = hk
	goto cj
ck:
	dA = *(*int32)(unsafe.Add(a, uint32(bf)))
	ai = dA
	dB = base.B2i32(dA == 0)
	goto cl
cm:
	if dB != 0 {
		goto k
	}
	if ai&3 != 0 {
		goto k
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if hn&31 == 5 {
		dD = ai
		goto cs
	}
k:
	goto cn
co:
	m.StepsLeft = b - 1
	hp = Fn7668(m, ai, 5, 25250751, 3377)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		goto cu
	}
	ca = hp
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(bf))) = ca
	goto cr
ct:
	dF = dD
	goto j
U:
	dH = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = dH
	w = dJ
	aD = base.B2i32(dI <= hE-hF)
	T = dI
	goto V
W:
	if aD != 0 {
		R = Q
		v = L
		cc = aD
		c = h
		goto am
	}
	hH = *(*int32)(unsafe.Add(a, uint32(w)))
	dK = 127
	dL = int32(uint32(hH)>>22) & dK
	bg = base.B2i32(dL != dK)
	bh = dL
	goto X
Y:
	dM = hI
	goto Z
aa:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(g == 4) != 0 {
		goto cv
	}
	dN = bh
cw:
	ad = dN
	goto ab
cv:
	m.StepsLeft = b - 1
	hK = Fn4607(m, w)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		i = Q
		j = w
		k = bg
		l = N
		n = aD
		o = bh
		p = T
		q = d
		r = f
		s = e
		t = 4
		goto a
	}
	dN = hK
	goto cw
ac:
	hN = *(*int32)(unsafe.Add(a, uint32(Q)))
	dO = 127
	dP = int32(uint32(hN)>>22) & dO
	bi = base.B2i32(dP != dO)
	bj = dP
	goto ad
ae:
	dQ = hO
	goto af
ag:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(g == 5) != 0 {
		goto cx
	}
	dR = bj
cy:
	aj = dR
	goto ah
cx:
	m.StepsLeft = b - 1
	hQ = Fn4607(m, Q)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		i = Q
		j = w
		k = bi
		l = N
		n = bj
		o = ad
		p = T
		q = d
		r = f
		s = e
		t = 5
		goto a
	}
	dR = hQ
	goto cy
ai:
	dS = base.B2i32(aj == ad)
	if aj == ad {
		A = Q
		B = w
		C = dS
		D = N
		E = aj
		F = ad
		G = T
		y = d
		H = f
		I = e
		goto b
	}
	bk = dS
	goto aj
ak:
	m.StepsLeft = b - 1
	hU = Fn4644(m, w, Q)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		i = Q
		j = w
		k = bk
		l = N
		n = aj
		o = ad
		p = T
		q = d
		r = f
		s = e
		t = 6
		goto a
	}
	cb = hU
	goto al
an:
	bl = N
	goto ao
ap:
	if bl != 0 {
		bA = R
		bB = w
		cq = bl
		cr = cc
		cs = T
		goto a0
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(w)))
	dT = 127
	dU = int32(uint32(hZ)>>22) & dT
	bm = base.B2i32(dU != dT)
	bn = dU
	goto aq
ar:
	dV = h0
	goto as
at:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(g == 7) != 0 {
		goto cz
	}
	dW = bn
cA:
	aE = dW
	goto au
cz:
	m.StepsLeft = b - 1
	h2 = Fn4607(m, w)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		i = R
		j = w
		k = v
		l = bm
		n = bn
		o = c
		p = T
		q = d
		r = f
		s = e
		t = 7
		goto a
	}
	dW = h2
	goto cA
av:
	h5 = *(*int32)(unsafe.Add(a, uint32(R)))
	dX = 127
	dY = int32(uint32(h5)>>22) & dX
	bo = dY
	aF = base.B2i32(dY != dX)
	goto aw
ax:
	dZ = h6
	goto ay
az:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(g == 8) != 0 {
		goto cB
	}
	d0 = bo
cC:
	cd = d0
	goto aA
cB:
	m.StepsLeft = b - 1
	h8 = Fn4607(m, R)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		i = R
		j = w
		k = v
		l = bo
		n = aE
		o = c
		p = aF
		q = d
		r = f
		s = e
		t = 8
		goto a
	}
	d0 = h8
	goto cC
aB:
	bp = cd
	goto aC
aD:
	d1 = ia
	goto aE
aF:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(g == 9) != 0 {
		goto cD
	}
	d2 = R
cE:
	d3 = d2
	goto aG
cD:
	m.StepsLeft = b - 1
	id = Fn4644(m, w, R)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		i = R
		j = w
		k = v
		l = bp
		n = aE
		o = c
		p = aF
		q = d
		r = f
		s = e
		t = 9
		goto a
	}
	d2 = id
	goto cE
aH:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = ce + 16
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if d6&8192 != 0 {
		goto cF
	}
	d7 = d4
cG:
	U = d7
	as = ce
	at = d5
	bq = d6
	br = base.B2i32(d5 == 0)
	goto aI
cF:
	ih = *(*int32)(unsafe.Add(a, uint32(d4)))
	d7 = ih
	goto cG
aJ:
	if br != 0 {
		cj = U
		aI = as
		ck = at
		cl = bq
		aJ = br
		goto e
	}
	d8 = 127
	d9 = int32(uint32(bq)>>22) & d8
	bs = d9
	bt = base.B2i32(d9 != d8)
	goto aK
aL:
	ea = ij
	goto aM
aN:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(g == 10) != 0 {
		goto cH
	}
	eb = bs
cI:
	in = m.G1
	if in != 0 {
		goto cJ
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = io
cK:
	ae = ec
	bu = eb
	goto aO
cH:
	m.StepsLeft = b - 1
	il = Fn4607(m, as)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		i = U
		j = as
		k = v
		l = at
		n = bs
		o = c
		p = bt
		q = d
		r = f
		s = e
		t = 10
		goto a
	}
	eb = il
	goto cI
cJ:
	ec = as
	goto cK
aP:
	cf = *(*int32)(unsafe.Add(a, _consts[12]))
	iq = base.B2i32(cf == bu)
	if cf == bu {
		cj = U
		aI = ae
		ck = at
		cl = iq
		aJ = cf
		goto e
	}
	ed = ae + 16
	ir = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if is&32 != 0 {
		goto cL
	}
	ee = ed
cM:
	bv = ee
	af = U + at
	au = ir
	goto aQ
cL:
	it = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = it
	goto cM
aR:
	ef = 0
	iv = m.G1
	if iv == 2 {
		goto cN
	}
	bw = ae
	eh = ef
cO:
	iC = m.G1
	if iC != 0 {
		goto cP
	}
	cg = 0
cQ:
	iD = m.G1
	iE = m.G1
	if iE == 2 {
		goto cR
	}
	ei = ef
cS:
	if base.B2i32(iD == 0)|base.B2i32(ei == 0) != 0 {
		goto cT
	}
	ch = bw
cU:
	iN = m.G1
	if iN == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iZ = m.G1
	if iZ == 1 {
		i = U
		j = ae
		k = v
		l = bv
		n = af
		o = c
		p = au
		q = d
		r = f
		s = e
		t = 11
		goto a
	}
	aG = el
	goto aS
cW:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = 0
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bw
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = cg
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 8
	el = 0
	goto l
cN:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 8
	iz = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(eg)))
	iB = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	bw = iA
	eh = iB
	goto cO
cP:
	cg = eh
	goto cQ
cR:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 4
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	ei = iK
	goto cS
cT:
	m.StepsLeft = b - 1
	iL = Fn4607(m, bw)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		goto cW
	}
	ch = iL
	goto cU
cV:
	if ch < 0 {
		ci = cg
		goto m
	}
	ej = ch & 16777215
	iO = *(*int32)(unsafe.Add(a, _consts[13]))
	if iO <= ej {
		ci = 0
		goto m
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ej<<4)+uint32(_consts[14])))
	ci = iP
m:
	el = ci
	goto l
aT:
	aH = bv
	goto aU
aV:
	m.StepsLeft = b - 1
	i2 = Fn8964(m, aG, U, af, aH)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		i = U
		j = aG
		k = v
		l = aH
		n = af
		o = c
		p = au
		q = d
		r = f
		s = e
		t = 12
		goto a
	}
	bx = i2
	goto aW
aX:
	em = base.B2i32(bx != af)
	if bx != af {
		A = em
		B = aG
		C = v
		D = aH
		E = af
		F = c
		G = au
		y = d
		H = f
		I = e
		goto b
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = em
	eo = i5
	goto aY
aZ:
	ep = aI + 16
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	if i7&32 != 0 {
		goto cX
	}
	eq = ep
cY:
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	by = cm + 16
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+1)))
	es = base.B2i32(er&32 == 0)
	if er&32 == 0 {
		goto cZ
	}
	ja = *(*int32)(unsafe.Add(a, uint32(by)))
	et = ja
c0:
	av = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	if av != 0 {
		goto c1
	}
c2:
	bz = 0
c3:
	if bz != 0 {
		A = bz
		B = av
		C = v
		D = es
		E = by
		F = c
		G = aJ
		y = d
		H = f
		I = e
		goto b
	}
	aK = 0
	ex = c + 16
	m.StepsLeft = b - 1
	Fn8998(m, ex)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jd = Fn8999(m, ex, 1)
	a = m.M
	b = m.StepsLeft
	if jd == aK {
		goto c4
	}
c5:
	cJ = bz
	cK = av
	bN = v
	bO = es
	cL = by
	u = c
	W = aJ
	X = f
	Y = e
	goto g
cX:
	i8 = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = i8
	goto cY
cZ:
	et = by
	goto c0
c1:
	cn = i9 + eq
	co = et
	eu = av
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	ev = jb - jc
	if ev != 0 {
		bz = ev
		goto c3
	}
	cp = 1
	ew = eu - cp
	if ew != 0 {
		cn = cn + cp
		co = co + cp
		eu = ew
		goto c6
	}
	goto c2
c4:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if je == 1 {
		goto c7
	}
	ji = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ji))) = aK
	ey = aK + av
c8:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(jj))) = ey
	goto c5
c7:
	jf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jg + aK
	jh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ey = jh + (aK + av)
	goto c8
a1:
	m.StepsLeft = b - 1
	jl = Fn4644(m, bB, bA)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		i = bA
		j = bB
		k = v
		l = cq
		n = cr
		o = c
		p = cs
		q = d
		r = f
		s = e
		t = 13
		goto a
	}
	S = jl
	goto a2
a3:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = ct + 16
	eA = *(*int32)(unsafe.Add(a, uint32(ct)))
	if eA&8192 != 0 {
		goto c9
	}
	cu = ez
da:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = cu
	V = eB + cu
	bC = base.B2i32(eB == 0)
	aL = ct
	bD = eA
	goto a4
c9:
	jo = *(*int32)(unsafe.Add(a, uint32(ez)))
	cu = jo
	goto da
a5:
	if bC != 0 {
		cz = ag
		cA = bC
		cB = aL
		cC = bD
		goto f
	}
	eC = 127
	eD = int32(uint32(bD)>>22) & eC
	bE = eD
	aM = base.B2i32(eD != eC)
	goto a6
a7:
	eE = jq
	goto a8
a9:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(g == 14) != 0 {
		goto db
	}
	eF = bE
dc:
	bF = eF
	goto ba
db:
	m.StepsLeft = b - 1
	js = Fn4607(m, aL)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		i = ag
		j = V
		k = v
		l = bE
		n = aL
		o = c
		p = aM
		q = d
		r = S
		s = e
		t = 14
		goto a
	}
	eF = js
	goto dc
bb:
	cv = *(*int32)(unsafe.Add(a, _consts[12]))
	jv = base.B2i32(cv == bF)
	if cv == bF {
		cz = ag
		cA = jv
		cB = cv
		cC = aM
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = bG + 16
	jw = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	if jx&32 != 0 {
		goto dd
	}
	eH = eG
de:
	bH = eH
	bI = bG
	aw = jw
	goto bc
dd:
	jy = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = jy
	goto de
bd:
	eI = 0
	jA = m.G1
	if jA == 2 {
		goto df
	}
	bJ = bI
	eK = eI
dg:
	jH = m.G1
	if jH != 0 {
		goto dh
	}
	cw = 0
di:
	jI = m.G1
	jJ = m.G1
	if jJ == 2 {
		goto dj
	}
	eL = eI
dk:
	if base.B2i32(jI == 0)|base.B2i32(eL == 0) != 0 {
		goto dl
	}
	cx = bJ
dm:
	jS = m.G1
	if jS == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j4 = m.G1
	if j4 == 1 {
		i = ag
		j = V
		k = v
		l = bH
		n = bI
		o = c
		p = aw
		q = d
		r = S
		s = e
		t = 15
		goto a
	}
	aN = eO
	goto be
do:
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = 0
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 4
	j0 = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = bJ
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = cw
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 + 8
	eO = 0
	goto n
df:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 8
	jE = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(jE)))
	jF = *(*int32)(unsafe.Add(a, uint32(eJ)))
	jG = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	bJ = jF
	eK = jG
	goto dg
dh:
	cw = eK
	goto di
dj:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	eL = jP
	goto dk
dl:
	m.StepsLeft = b - 1
	jQ = Fn4607(m, bJ)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		goto do
	}
	cx = jQ
	goto dm
dn:
	if cx < 0 {
		cy = cw
		goto o
	}
	eM = cx & 16777215
	jT = *(*int32)(unsafe.Add(a, _consts[13]))
	if jT <= eM {
		cy = 0
		goto o
	}
	jU = *(*int32)(unsafe.Add(a, uint32(eM<<4)+uint32(_consts[14])))
	cy = jU
o:
	eO = cy
	goto n
bf:
	aO = bH
	goto bg
bh:
	m.StepsLeft = b - 1
	j7 = Fn8964(m, aN, ag, V, aO)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		i = ag
		j = V
		k = v
		l = aO
		n = aN
		o = c
		p = aw
		q = d
		r = S
		s = e
		t = 16
		goto a
	}
	bK = j7
	goto bi
bj:
	eP = base.B2i32(bK != V)
	if bK != V {
		A = eP
		B = V
		C = v
		D = aO
		E = aN
		F = c
		G = aw
		y = d
		H = S
		I = e
		goto b
	}
	eQ = eP
	goto bk
bl:
	eR = cA
	goto bm
bo:
	cE = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cF = cE + 16
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+1)))
	if kc&32 != 0 {
		goto dp
	}
	eV = cF
dq:
	ke = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aP = Fn8754(m, eV, ke, ah, kg-(kh+ak), S)
	a = m.M
	b = m.StepsLeft
	ki = base.B2i32(aP == -1)
	if aP == -1 {
		A = ki
		B = ah
		C = v
		D = ak
		E = cF
		F = c
		G = cD
		y = d
		H = S
		I = aP
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = cG + 16
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+1)))
	if kj&32 != 0 {
		goto dr
	}
	eW = cH
ds:
	kl = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	aQ = ah + aP
	bL = eW + kl
	bM = cH
	aR = aP
	goto bp
dp:
	kd = *(*int32)(unsafe.Add(a, uint32(cF)))
	eV = kd
	goto dq
dr:
	kk = *(*int32)(unsafe.Add(a, uint32(cH)))
	eW = kk
	goto ds
bq:
	m.StepsLeft = b - 1
	kn = Fn8957(m, S, ah, aQ, bL)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		i = aQ
		j = ah
		k = v
		l = ak
		n = bL
		o = c
		p = bM
		q = d
		r = S
		s = aR
		t = 17
		goto a
	}
	ax = kn
	goto br
bs:
	eX = base.B2i32(aQ == ax)
	if eX != 0 {
		eZ = eX
		goto bt
	}
	eY = ak - ah
	eS = eY
	ah = ax
	ak = ax + eY
	eT = ax
	cD = bM
	eU = aR
	goto bn
bu:
	aS = ak + aR
	kr = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(kr)+12))
	e0 = c + 16
	m.StepsLeft = b - 1
	Fn8998(m, e0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ks = Fn8999(m, e0, 1)
	a = m.M
	b = m.StepsLeft
	if ks == 0 {
		goto dt
	}
du:
	e2 = aS
	e3 = cI
	goto bv
dt:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if kt == 1 {
		goto dv
	}
	kx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(kx))) = aS
	e1 = aS + cI
dw:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ky))) = e1
	goto du
dv:
	ku = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kv + aS
	kw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e1 = kw + (aS + cI)
	goto dw
bw:
	bP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bP
	kA = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = kA | 1
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+36)))
	if bN == 0 {
		goto dx
	}
	if e4&1 != 0 {
		goto dy
	}
	cM = bP
dz:
	e5 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	kC = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cM + kC
	e6 = cM
	cN = e5
dA:
	e7 = 0
	kD = *(*int32)(unsafe.Add(a, uint32(cN)))
	if e4&1 != 0 {
		goto dB
	}
	e8 = e7
dC:
	al = kD - e8
	O = bP
	aT = base.B2i32(b0 == e7)
	cO = e6
	cP = cN
	goto bx
dx:
	kB = *(*int32)(unsafe.Add(a, uint32(u)+28))
	e6 = bO
	cN = kB
	goto dA
dy:
	cM = 0
	goto dz
dB:
	e8 = bP
	goto dC
by:
	if aT != 0 {
		az = al
		bV = aT
		bW = cO
		bX = cP
		cZ = d
		goto bG
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if cQ < O {
		A = al
		B = O
		C = aT
		D = cQ
		E = aU
		F = u
		G = W
		y = d
		H = X
		I = Y
		goto b
	}
	cR = cQ - O
	kF = base.B2i32(al < cR)
	if al < cR {
		goto dD
	}
	e9 = cR
dE:
	fa = aU + 16
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+1)))
	if kG&32 != 0 {
		goto dF
	}
	fb = fa
dG:
	bQ = fb + O
	aV = kF
	ay = e9
	aW = aU
	goto bz
dD:
	e9 = al
	goto dE
dF:
	kH = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = kH
	goto dG
bA:
	cS = 0
	kJ = m.G1
	if kJ == 2 {
		goto dH
	}
	bS = bQ
	cT = ay
	fc = cS
	fd = cS
dI:
	kS = m.G1
	if kS == 2 {
		goto dJ
	}
	fe = cS
dK:
	kZ = m.G1
	if kZ == 0 {
		goto dL
	}
	cU = fc
	cV = fd
dM:
	k2 = m.G1
	ff = 0
	if base.B2i32(k2 == ff)|base.B2i32(fe == ff) != 0 {
		goto dN
	}
	fg = bS
dO:
	k5 = m.G1
	if k5 == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	lf = m.G1
	if lf == 1 {
		i = bQ
		j = O
		k = aV
		l = ay
		n = aW
		o = u
		p = W
		q = d
		r = X
		s = Y
		t = 18
		goto a
	}
	aX = fh
	goto bB
dH:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 16
	kN = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(kN)))
	kO = *(*int32)(unsafe.Add(a, uint32(bR)))
	kP = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	bS = kO
	cT = kP
	fc = kR
	fd = kQ
	goto dI
dQ:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = 0
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = cU
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 16
	fh = 0
	goto p
dJ:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 4
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	fe = kY
	goto dK
dL:
	k0 = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	k1 = Fn4625(m)
	a = m.M
	b = m.StepsLeft
	cU = k0
	cV = k1
	goto dM
dN:
	m.StepsLeft = b - 1
	k3 = Fn9521(m, cU, bS, cT, cV)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		goto dQ
	}
	fg = k3
	goto dO
dP:
	fh = fg
	goto p
bC:
	lh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aY = lh
	goto bD
bE:
	lj = m.G1
	if lj == 2 {
		goto dR
	}
	cW = aX
	bU = aY
dS:
	lq = m.G1
	if lq == 2 {
		goto dT
	}
	cX = 0
dU:
	lx = m.G1
	fj = 0
	if base.B2i32(lx == fj)|base.B2i32(cX == fj) != 0 {
		goto dV
	}
	cY = bU
dW:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(cX == 1) != 0 {
		goto dX
	}
q:
	lM = m.G1
	if lM == 1 {
		i = aY
		j = O
		k = aV
		l = ay
		n = aW
		o = u
		p = W
		q = aX
		r = X
		s = Y
		t = 19
		goto a
	}
	goto bF
dR:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 8
	ln = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(ln)))
	lo = *(*int32)(unsafe.Add(a, uint32(fi)))
	lp = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	cW = lo
	bU = lp
	goto dS
r:
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = fm
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 4
	lI = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = cW
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = fl
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 8
	goto q
dT:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	cX = lw
	goto dU
dV:
	m.StepsLeft = b - 1
	ly = Fn4607(m, bU)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		fl = bU
		fm = 0
		goto r
	}
	cY = ly
	goto dW
dX:
	m.StepsLeft = b - 1
	lB = Fn4639(m, cW, cY)
	a = m.M
	b = m.StepsLeft
	fk = 1
	lC = m.G1
	if lC == fk {
		fl = cY
		fm = fk
		goto r
	}
	goto q
bH:
	fp = 1
	fq = az << (uint(fp) % 32)
	A = fq
	B = O
	C = bV
	D = bW
	E = bX
	F = u
	G = W
	y = fq | fp
	H = X
	I = Y
	goto b
bI:
	c0 = 0
	lQ = m.G1
	if lQ == 2 {
		goto dY
	}
	aZ = az
	fr = c0
	fs = c0
dZ:
	lY = m.G1
	if lY == 2 {
		goto d0
	}
	ft = c0
d1:
	ma = m.G1
	if ma == 0 {
		goto d2
	}
	bY = fr
	bZ = fs
d3:
	mc = m.G1
	fv = 0
	if base.B2i32(mc == fv)|base.B2i32(ft == fv) != 0 {
		goto d4
	}
	am = bY
d5:
	mf = m.G1
	if mf == 0 {
		goto d6
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	mq = m.G1
	if mq == 1 {
		i = az
		j = O
		k = bV
		l = bW
		n = bX
		o = u
		p = W
		q = cZ
		r = X
		s = Y
		t = 20
		goto a
	}
	fA = fz
	goto bJ
dY:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 12
	lU = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(lU)))
	lV = *(*int32)(unsafe.Add(a, uint32(c1)))
	lW = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	aZ = lV
	fr = lW
	fs = lX
	goto dZ
d7:
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = 0
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 4
	mm = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aZ
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = bZ
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 12
	fz = 0
	goto s
d0:
	lZ = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ft = l9
	goto d1
d2:
	fu = aZ >> 31
	mb = *(*int32)(unsafe.Add(a, _consts[16]))
	bY = mb
	bZ = fu ^ aZ - fu
	goto d3
d4:
	c2 = 1
	m.StepsLeft = b - 1
	md = Fn4220(m, bY, c2, c2)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == c2 {
		goto d7
	}
	am = md
	goto d5
d6:
	c3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if c3&16384 != 0 {
		goto d8
	}
	mg = *(*int32)(unsafe.Add(a, uint32(am+16)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = bZ
	fx = c3
	fy = 1
d9:
	*(*int32)(unsafe.Add(a, uint32(am+12))) = fy
	if aZ < 0 {
		goto ea
	}
eb:
	fz = am
	goto s
d8:
	fw = c3&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(am))) = fw
	fx = fw
	fy = bZ
	goto d9
ea:
	*(*int32)(unsafe.Add(a, uint32(am))) = fx & -8193
	goto eb
bK:
	m.G0 = aa + 16
	m.StepsLeft = b
	return y
bM:
	mt = *(*int32)(unsafe.Add(a, _consts[17]))
	c5 = mt
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn5082(m, c5, 25186709, 0)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		i = c5
		j = fC
		k = fD
		l = fE
		n = fF
		o = fG
		p = fH
		q = fI
		r = fJ
		s = fK
		t = 21
		goto a
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var a0, a1, l, dj, H, I, J, a2, dk, dl, a3, a4, n, K, a5, dm int32
	var dn, do, L, h, i, a6, a7, N, a8, a9, O, P, ba, dp, dq, bb int32
	var bc, bd, be, bf, bg, bh, o, dr, ds, Q, R, S, bi, dt, du, bj int32
	var bk, T, bl, j, bm, bn, U, bo, bp, V, W, bq, dv, dw, br, bs int32
	var bt, bu, bv, bw, bx, p, dx, dy, X, Y, Z, by, dz, dA, bz, bA int32
	var aa, bB, bC, ab, q, bD, bE, bF, ac, bG, bH, ad, bI, dB, dC, bJ int32
	var bK, bL, bM, bN, bO, bP, r, dD, dE, ae, af, ag, bQ, dF, dG, bR int32
	var bS, ah, bT, bU, ai, aj, s, bV, bW, bX, dH, dI, t, bY, bZ, dJ int32
	var dK, ak, u, al, b0, dL, dM, v, am, b1, dN, an, b2, b3, ao, b4 int32
	var b5, b6, ap, b7, dO, dP, b8, b9, ca, cb, cc, cd, w, dQ, dR, aq int32
	var ar, as, ce, dS, dT, dU, cf, cg, dV, ch, dW, dX, dY, at, ci, cj int32
	var au, ck, cl, cm, av, cn, dZ, d0, co, cp, cq, cr, cs, ct, x, d1 int32
	var d2, aw, ax, ay, cu, d3, d4, d5, cv, cw, d6, cx, az, aA, k, cy int32
	var cz, aB, cA, cB, cC, aC, aD, cD, d7, d8, cE, cF, cG, cH, cI, cJ int32
	var cK, y, d9, ea, aE, aF, aG, cL, eb, ec, cM, cN, aH, cO, cP, aI int32
	var aJ, aK, aL, aM, aN, aO, f, g, ed, c, d, ee, ef, z, aP, cQ int32
	var eg, eh, ei, aQ, cR, cS, aR, cT, cU, cV, aS, cW, ej, ek, cX, cY int32
	var cZ, c0, c1, c2, A, el, em, aT, aU, aV, c3, en, eo, ep, c4, c5 int32
	var eq, c6, e, B, aW, c7, er, es, C, aX, c8, et, eu, D, aY, c9 int32
	var ev, ew, E, da, ex, ey, db, dc, dd, de, df, dg, F, ez, eA, G int32
	var aZ, dh, eB, eC, eD, di, eE int32
	if l2 != 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(L)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i == 0 {
		goto A
	}
	a6 = 0
	a7 = i
	N = l1 + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = (a6 + a7&223) * -1640531535
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if a9 != 0 {
		a6 = a8
		a7 = a9
		N = N + 1
		goto B
	}
	O = a8
C:
	P = h + 8
	ba = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ba != 0 {
		goto D
	}
	bc = h + 12
	bd = h + 16
E:
	be = 28485124
	bf = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bf == 0 {
		T = be
		goto d
	}
	bg = bd
	bh = bf
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(bg)))
	dr = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if O != dr {
		goto i
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Q = l1
	R = ds
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if S == bi {
		goto H
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[18]))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[18]))))
	if dt != du {
		goto i
	}
I:
	bj = 1
	Q = Q + bj
	R = R + bj
	goto G
J:
	B = 7
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+B))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[19]))))
	if aW == c7 {
		goto L
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[18]))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[18]))))
	if er == es {
		goto j
	}
	C = 7
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+C))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[20]))))
	if aX == c8 {
		goto N
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[18]))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[18]))))
	if et == eu {
		goto k
	}
	D = 7
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+D))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[21]))))
	if aY == c9 {
		goto P
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[18]))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[18]))))
	if ev == ew {
		goto l
	}
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return e
m:
	k = *(*int32)(unsafe.Add(a, uint32(aA+az<<4)+12))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cy == 0 {
		goto Q
	}
	cz = 0
	aB = l1 + 1
	cA = cy
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = (cz + cA&223) * -1640531535
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if cC != 0 {
		cz = cB
		aB = aB + 1
		cA = cC
		goto R
	}
	aC = cB
S:
	aD = k + 8
	cD = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cD != 0 {
		goto T
	}
	cF = k + 12
	cG = k + 16
U:
	cH = 28485124
	cI = *(*int32)(unsafe.Add(a, uint32(cF)))
	if cI == 0 {
		aH = cH
		goto e
	}
	cJ = cI
	cK = cG
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(cK)))
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if aC != d9 {
		goto n
	}
	ea = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aE = l1
	aF = ea
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aG == cL {
		goto X
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[18]))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[18]))))
	if eb != ec {
		goto n
	}
Y:
	cM = 1
	aE = aE + cM
	aF = aF + cM
	goto W
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < a0 {
		goto Z
	}
aa:
	n = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[22]))))
	if K == a5 {
		goto ac
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[18]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[18]))))
	if dm == dn {
		goto o
	}
	m.StepsLeft = b
	return 0
Z:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a1+l<<4)))
	H = l2
	I = dj
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J == a2 {
		goto af
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[18]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[18]))))
	if dk != dl {
		goto ag
	}
ah:
	a3 = 1
	H = H + a3
	I = I + a3
	goto ae
ag:
	a4 = l + 1
	if a4 != a0 {
		l = a4
		goto ad
	}
	goto aa
af:
	if J != 0 {
		goto ah
	}
	az = l
	aA = a1
	goto m
o:
	n = n + 1
	goto ab
ai:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = 0
	aA = do
	goto m
ac:
	if K == 0 {
		goto ai
	}
	goto o
A:
	O = 0
	goto C
D:
	dp = *(*int32)(unsafe.Add(a, uint32(P)))
	dq = base.I32_rem_u_s(O, dp)
	bb = ba + dq<<3
	bc = bb
	bd = bb + 4
	goto E
d:
	bl = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if bl != 0 {
		e = bl
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if i == 0 {
		goto aj
	}
	bm = 0
	bn = i
	U = l1 + 1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = (bm + bn&223) * -1640531535
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bp != 0 {
		bm = bo
		bn = bp
		U = U + 1
		goto ak
	}
	V = bo
al:
	W = j + 8
	bq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bq != 0 {
		goto am
	}
	bs = j + 12
	bt = j + 16
an:
	bu = 28485124
	bv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bv == 0 {
		aa = bu
		goto f
	}
	bw = bt
	bx = bv
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(bw)))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if V != dx {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p)+12))
	X = l1
	Y = dy
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Z == by {
		goto aq
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[18]))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[18]))))
	if dz != dA {
		goto p
	}
ar:
	bz = 1
	X = X + bz
	Y = Y + bz
	goto ap
as:
	T = be
	goto d
i:
	bk = bh - 1
	if bk != 0 {
		bg = o
		bh = bk
		goto F
	}
	goto as
H:
	if S != 0 {
		goto I
	}
	T = o
	goto d
aj:
	V = 0
	goto al
am:
	dv = *(*int32)(unsafe.Add(a, uint32(W)))
	dw = base.I32_rem_u_s(V, dv)
	br = bq + dw<<3
	bs = br
	bt = br + 4
	goto an
f:
	bB = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bB != 0 {
		e = bB
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 3 <= bC {
		goto at
	}
au:
	ai = 0
	if l1 == ai {
		goto av
	}
	aj = l1
	s = 25302826
	bV = 8
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bW == 0 {
		goto ax
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[18]))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[18]))))
	if bX != dI {
		bZ = bX
		goto q
	}
	t = 1
	bY = bV - t
	if uint32(t) < uint32(bY) {
		aj = aj + t
		s = s + t
		bV = bY
		goto aw
	}
	ak = 0
r:
	if ak != 0 {
		e = ai
		goto a
	}
	u = 7
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[20]))))
	if al == b0 {
		goto az
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[18]))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[18]))))
	if dL == dM {
		goto s
	}
	v = 7
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1+v))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[19]))))
	if am == b1 {
		goto aB
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[18]))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[18]))))
	if dW != dX {
		e = ai
		goto a
	}
aC:
	v = v + 1
	goto aA
aD:
	aa = bu
	goto f
p:
	bA = bx - 1
	if bA != 0 {
		bw = p
		bx = bA
		goto ao
	}
	goto aD
aq:
	if Z != 0 {
		goto ar
	}
	aa = p
	goto f
at:
	ab = 2
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(L+ab<<4)+12))
	bD = 0
	if i != 0 {
		goto aF
	}
	ad = bD
aG:
	bI = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bI != 0 {
		goto aH
	}
	bK = q + 12
	bL = q + 16
aI:
	bM = 28485124
	bN = *(*int32)(unsafe.Add(a, uint32(bK)))
	if bN == 0 {
		ah = bM
		goto g
	}
	bO = bL
	bP = bN
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(bO)))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if ad != dD {
		goto t
	}
	dE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ae = l1
	af = dE
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if ag == bQ {
		goto aL
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[18]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[18]))))
	if dF != dG {
		goto t
	}
aM:
	bR = 1
	ae = ae + bR
	af = af + bR
	goto aK
aF:
	bE = bD
	bF = i
	ac = l1 + 1
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = (bE + bF&223) * -1640531535
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bH != 0 {
		bE = bG
		bF = bH
		ac = ac + 1
		goto aN
	}
	ad = bG
	goto aG
aH:
	dB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dC = base.I32_rem_u_s(ad, dB)
	bJ = bI + dC<<3
	bK = bJ
	bL = bJ + 4
	goto aI
g:
	bT = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if bT != 0 {
		e = bT
		goto a
	}
	bU = ab + 1
	if bU != bC {
		ab = bU
		goto aE
	}
	goto au
aO:
	ah = bM
	goto g
t:
	bS = bP - 1
	if bS != 0 {
		bO = r
		bP = bS
		goto aJ
	}
	goto aO
aL:
	if ag != 0 {
		goto aM
	}
	ah = r
	goto g
av:
	ak = -1
	goto r
q:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[18]))))
	ak = bZ - dK
	goto r
ax:
	bZ = 0
	goto q
s:
	u = u + 1
	goto ay
aP:
	dY = 25215337
	at = 0
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if ci == at {
		goto aQ
	}
	cj = ci
	au = 25215338
	ck = at
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = (ck + cj&223) * -1640531535
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cm != 0 {
		cj = cm
		au = au + 1
		ck = cl
		goto aR
	}
	av = cl
aS:
	cn = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if cn != 0 {
		goto aT
	}
	cp = j + 12
	cq = j + 16
aU:
	cr = *(*int32)(unsafe.Add(a, uint32(cp)))
	if cr != 0 {
		goto aV
	}
aW:
	d6 = *(*int32)(unsafe.Add(a, _consts[23]))
	cx = d6
aX:
	m.StepsLeft = b
	return cx
az:
	if al == 0 {
		goto aP
	}
	goto s
aB:
	if am != 0 {
		goto aC
	}
	dN = 25215318
	an = 0
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if b2 == an {
		goto aY
	}
	b3 = b2
	ao = 25215319
	b4 = an
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = (b4 + b3&223) * -1640531535
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if b6 != 0 {
		b3 = b6
		ao = ao + 1
		b4 = b5
		goto aZ
	}
	ap = b5
a0:
	b7 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if b7 != 0 {
		goto a1
	}
	b9 = h + 12
	ca = h + 16
a2:
	cb = *(*int32)(unsafe.Add(a, uint32(b9)))
	if cb != 0 {
		goto a3
	}
a4:
	dV = *(*int32)(unsafe.Add(a, _consts[23]))
	ch = dV
a5:
	m.StepsLeft = b
	return ch
aY:
	ap = an
	goto a0
a1:
	dO = *(*int32)(unsafe.Add(a, uint32(P)))
	dP = base.I32_rem_u_s(ap, dO)
	b8 = b7 + dP<<3
	b9 = b8
	ca = b8 + 4
	goto a2
a3:
	cc = ca
	cd = cb
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(cc)))
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if ap != dQ {
		goto u
	}
	dR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aq = dR
	ar = dN
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as == ce {
		goto a8
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[18]))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[18]))))
	if dT != dU {
		goto u
	}
a9:
	cf = 1
	aq = aq + cf
	ar = ar + cf
	goto a7
u:
	cg = cd - 1
	if cg != 0 {
		cc = w
		cd = cg
		goto a6
	}
	goto a4
a8:
	if as != 0 {
		goto a9
	}
	dS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ch = dS
	goto a5
aQ:
	av = at
	goto aS
aT:
	dZ = *(*int32)(unsafe.Add(a, uint32(W)))
	d0 = base.I32_rem_u_s(av, dZ)
	co = cn + d0<<3
	cp = co
	cq = co + 4
	goto aU
aV:
	cs = cq
	ct = cr
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(cs)))
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if av != d1 {
		goto v
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aw = d2
	ax = dY
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ay == cu {
		goto bc
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[18]))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[18]))))
	if d4 != d5 {
		goto v
	}
bd:
	cv = 1
	aw = aw + cv
	ax = ax + cv
	goto bb
v:
	cw = ct - 1
	if cw != 0 {
		cs = x
		ct = cw
		goto ba
	}
	goto aW
bc:
	if ay != 0 {
		goto bd
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cx = d3
	goto aX
Q:
	aC = 0
	goto S
T:
	d7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	d8 = base.I32_rem_u_s(aC, d7)
	cE = cD + d8<<3
	cF = cE
	cG = cE + 4
	goto U
e:
	cO = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if cO != 0 {
		e = cO
		goto a
	}
	cP = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aI == cP {
		goto be
	}
	if aI&223 != 83 {
		goto bf
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if aJ == 0 {
		goto bg
	}
	if aJ&223 != 81 {
		goto bh
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aK == 0 {
		goto bi
	}
	if aK&223 != 76 {
		goto bj
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if aL == 0 {
		goto bk
	}
	if aL&223 != 73 {
		goto bl
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aM == 0 {
		goto bm
	}
	if aM&223 != 84 {
		goto bn
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if aN == 0 {
		goto bo
	}
	if aN&223 != 69 {
		goto bp
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if aO == 0 {
		goto bq
	}
	if aO == 95 {
		goto br
	}
	f = aO + 27710768
	g = 25302832
c:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c = g
	d = ed
b:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[18]))))
	if d != ef {
		e = cP
		goto a
	}
br:
	if az == 1 {
		goto J
	}
	z = 7
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+z))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[20]))))
	if aP == cQ {
		goto bt
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[18]))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[18]))))
	if eg == eh {
		goto w
	}
	m.StepsLeft = b
	return 0
bu:
	aH = cH
	goto e
n:
	cN = cJ - 1
	if cN != 0 {
		cJ = cN
		cK = y
		goto V
	}
	goto bu
X:
	if aG != 0 {
		goto Y
	}
	aH = y
	goto e
be:
	c = 25302826
	d = 0
	goto b
bf:
	f = aI + 27710768
	g = 25302826
	goto c
bg:
	c = 25302827
	d = 0
	goto b
bh:
	f = aJ + 27710768
	g = 25302827
	goto c
bi:
	c = 25302828
	d = 0
	goto b
bj:
	f = aK + 27710768
	g = 25302828
	goto c
bk:
	c = 25302829
	d = 0
	goto b
bl:
	f = aL + 27710768
	g = 25302829
	goto c
bm:
	c = 25302830
	d = 0
	goto b
bn:
	f = aM + 27710768
	g = 25302830
	goto c
bo:
	c = 25302831
	d = 0
	goto b
bp:
	f = aN + 27710768
	g = 25302831
	goto c
bq:
	c = 25302832
	d = 0
	goto b
w:
	z = z + 1
	goto bs
bv:
	ei = 25215337
	aQ = 0
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if cR == aQ {
		goto bw
	}
	cS = cR
	aR = 25215338
	cT = aQ
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = (cT + cS&223) * -1640531535
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if cV != 0 {
		cS = cV
		aR = aR + 1
		cT = cU
		goto bx
	}
	aS = cU
by:
	cW = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if cW != 0 {
		goto bz
	}
	cY = k + 12
	cZ = k + 16
bA:
	c0 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if c0 != 0 {
		goto bB
	}
bC:
	eq = *(*int32)(unsafe.Add(a, _consts[23]))
	c6 = eq
bD:
	e = c6
	goto a
bt:
	if aP == 0 {
		goto bv
	}
	goto w
bw:
	aS = aQ
	goto by
bz:
	ej = *(*int32)(unsafe.Add(a, uint32(aD)))
	ek = base.I32_rem_u_s(aS, ej)
	cX = cW + ek<<3
	cY = cX
	cZ = cX + 4
	goto bA
bB:
	c1 = cZ
	c2 = c0
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(c1)))
	el = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if aS != el {
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aT = em
	aU = ei
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if aV == c3 {
		goto bG
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[18]))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[18]))))
	if eo != ep {
		goto x
	}
bH:
	c4 = 1
	aT = aT + c4
	aU = aU + c4
	goto bF
x:
	c5 = c2 - 1
	if c5 != 0 {
		c1 = A
		c2 = c5
		goto bE
	}
	goto bC
bG:
	if aV != 0 {
		goto bH
	}
	en = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c6 = en
	goto bD
j:
	B = B + 1
	goto K
h:
	E = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	da = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if da != 0 {
		goto bI
	}
	dc = E + 12
	dd = E + 16
bJ:
	de = *(*int32)(unsafe.Add(a, uint32(dc)))
	if de != 0 {
		goto bK
	}
bL:
	eE = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b
	return eE
L:
	if aW == 0 {
		goto h
	}
	goto j
k:
	C = C + 1
	goto M
N:
	if aX == 0 {
		goto h
	}
	goto k
l:
	D = D + 1
	goto O
P:
	if aY == 0 {
		goto h
	}
	goto l
bI:
	ex = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ey = base.I32_rem_u_s(int32(1927239730), ex)
	db = da + ey<<3
	dc = db
	dd = db + 4
	goto bJ
bK:
	df = de
	dg = dd
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(dg)))
	ez = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if ez != 1927239730 {
		goto y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = 0
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(G+eA))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[24]))))
	if aZ == dh {
		goto bO
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[18]))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[18]))))
	if eC != eD {
		goto y
	}
bP:
	G = G + 1
	goto bN
y:
	di = df - 1
	if di != 0 {
		df = di
		dg = F
		goto bM
	}
	goto bL
bO:
	if aZ != 0 {
		goto bP
	}
	eB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.StepsLeft = b
	return eB
}
func Fn3065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, eL, eM, eN, eO, eP, C, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, c, aj, ak, aW, cL, cM, cN, cO, aX, bQ, bR int32
	var aY, ac, ad, e4, e5, e6, e7, e8, e9, fa, i, fb, fc, cP, cQ, cR int32
	var fd, cS, aZ, bS, cT, cU, bT, fe, cV, bU, cW, cX, cY, cZ, c0, c1 int32
	var ff, fg, al, a0, h, j, N, ae, bV, O, fh, c2, c3, fi, fj, e int32
	var fk, fl, aJ, c4, fm, fn, c5, fo, a1, fp, c6, c7, bW, aK, aL, fq int32
	var fr, aM, fs, ft, fu, A, fv, bX, bY, bZ, c8, c9, b0, fw, da, b1 int32
	var db, fx, dc, fy, ax, a2, af, g, ay, P, f, fz, dd, fA, a3, fB int32
	var fC, fD, az, fE, b2, a4, b3, fF, de, df, b4, dg, fG, a5, dh, di int32
	var am, a6, aA, fH, fI, fJ, d, fK, dj, a7, fL, a8, a9, aN, dk, b5 int32
	var fM, dl, dm, dn, fN, do, dp, ba, dq, dr, ds, b6, fO, dt, du, bb int32
	var fP, dv, dw, dx, dy, fQ, fR, b7, b8, b9, dz, fS, fT, dA, dB, dC int32
	var dD, bc, dE, fU, fV, ca, cb, cc, dF, fW, fX, dG, dH, bd, cd, an int32
	var be, y, fY, fZ, f0, f1, f2, H, B, f3, bf, f4, f5, f6, f7, f8 int32
	var ao, f9, ga, gb, gc, gd, ge, gf, aB, aO, bg, bh, bi, dI, dJ, gg int32
	var gh, gi, gj, gk, gl, gm, ce, gn, gp, ag, gq, dK, gr, ap, cf, gs int32
	var dL, gt, gu, gv, dM, gw, gx, dN, gy, gz, gA, gB, gC, gD, aq, gE int32
	var gF, gG, gH, gI, dO, gJ, gK, gL, gM, gN, cg, gO, gP, gQ, bj, ch int32
	var dP, gR, gS, gT, gU, gV, gW, gX, ci, gY, gZ, bk, bl, g0, dQ, g1 int32
	var g2, dR, g3, dS, g4, g5, dT, g6, g7, g8, g9, ha, hb, cj, hc, hd int32
	var he, hf, hg, dU, bm, hh, dV, ck, cl, hi, bn, hj, hk, hl, hm, hn int32
	var aC, ho, hp, hq, hr, hs, cm, aP, dW, dX, dY, ht, hu, hv, hw, hx int32
	var hy, hz, dZ, hA, d0, cn, aD, hB, co, hC, d1, aQ, cp, cq, hD, d2 int32
	var hE, hF, Q, hG, d3, cr, hH, bo, bp, bq, d4, d5, hI, d6, d7, d8 int32
	var hJ, d9, br, hK, hL, hM, hN, hO, hP, hQ, aE, hR, hS, hT, ea, hU int32
	var D, hV, eb, cs, hW, hX, hY, aR, hZ, ec, h0, h1, h2, bs, h3, h4 int32
	var h5, ed, h6, ee, bt, ar, h7, h8, h9, bu, ia, ef, bv, ct, ib, ic int32
	var bw, bx, id, aS, ie, ig, ih, ii, ij, aF, ik, il, im, in, io, ip int32
	var ah, as, by, eg, eh, ei, iq, ir, is, it, iu, iv, iw, bz, ix, bA int32
	var iy, iz, iA, iB, ej, iC, aT, bB, bC, ek, iD, el, iE, em, en, iF int32
	var iG, cu, iH, bD, iI, eo, iJ, aG, ep, eq, iK, iL, bE, iM, er, iN int32
	var iO, iP, cv, iQ, es, iR, cw, cx, cy, iS, iT, iU, iV, iW, iX, aH int32
	var iY, iZ, i0, i1, i2, cz, i3, i4, i5, i6, i7, at, i8, i9, ja, jb int32
	var jc, jd, je, aI, aU, bF, bG, bH, et, eu, jf, jg, jh, ji, jj, jk int32
	var jl, cA, jm, jn, ai, jo, ev, jp, au, cB, jq, ew, jr, js, jt, ex int32
	var ju, jv, ey, jw, jx, jy, jz, jA, jB, av, jC, jD, jE, jF, cC, cD int32
	var cE, jG, ez, I, z, J, K, L, jH, jI, jJ, jK, cF, jL, jM, eA int32
	var jN, eB, jO, aV, jP, eC, jQ, jR, jS, jT, jU, bI, jV, jW, bJ, jX int32
	var jY, jZ, cG, j0, j1, j2, j3, j4, eD, eE, eF, cH, j5, j6, bK, j7 int32
	var j8, bL, aw, j9, ka, kb, kc, kd, ke, kf, bM, kg, eG, kh, ki, kj int32
	var kk, kl, bN, km, kn, bO, ko, kp, kq, cI, kr, ks, kt, ku, kv, eH int32
	var eI, eJ, cJ, kw, kx, bP, ky, kz, kA, R, S, T, U, V, W, X int32
	var Y, Z, aa, kB, kC, kD, k, l, n, o, p, q, r, s, t, u int32
	var v, kE, kF, kG, kH, kI, kJ, E, kK, kL, kM int32
	var kN, F, x, kO, eK, cK, ab, w int64
	_, _, _, _ = j1, j3, ks, ku
	G = 0
	eL = m.G1
	if eL == 2 {
		goto x
	}
	c = l0
	aj = l1
	ak = l2
	aW = l3
	cL = G
	cM = G
	cN = G
	cO = G
	aX = G
	bQ = G
	bR = G
	aY = G
	ac = G
	ad = G
	F = 0
y:
	e4 = m.G1
	if e4 == 2 {
		goto z
	}
	i = G
A:
	fb = m.G1
	if fb == 0 {
		goto B
	}
	al = cL
	a0 = cM
	h = cN
	j = cO
	N = aX
	ae = bQ
	bV = bR
	O = aY
C:
	fh = m.G1
	c2 = 0
	if base.B2i32(fh == c2)|base.B2i32(i == c2) != 0 {
		goto D
	}
	e = bV
E:
	fk = m.G1
	fl = m.G1
	if fl != 0 {
		goto F
	}
	aJ = base.B2i32(e == 0)
G:
	if aJ != 0 {
		goto H
	}
	c4 = 1
I:
	if c4 == 0 {
		R = c
		S = ak
		T = al
		U = aJ
		V = N
		W = ae
		X = e
		Y = O
		Z = ac
		aa = ad
		ab = F
		goto b
	}
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
	a1 = aJ
K:
	fp = m.G1
	if fp == 0 {
		goto L
	}
	aK = al
	aL = a1
M:
	fq = m.G1
	if fq == 0 {
		goto N
	}
	aM = ak
O:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(i == 2) != 0 {
		goto P
	}
Q:
	fu = m.G1
	if fu == 0 {
		R = c
		S = aM
		T = aK
		U = aL
		V = N
		W = ae
		X = e
		Y = O
		Z = ac
		aa = ad
		ab = F
		goto b
	}
	A = aM
R:
	fv = m.G1
	if fv == 0 {
		goto S
	}
	ax = aK
	a2 = aL
	af = N
	g = ae
	ay = O
	P = ac
	f = ad
T:
	fz = m.G1
	if fz == 0 {
		goto U
	}
	a3 = a2
V:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(i == 3) != 0 {
		goto W
	}
	az = ax
X:
	fE = m.G1
	if fE == 0 {
		goto Y
	}
	a4 = az
	b3 = a3
i:
	fF = m.G1
	if fF == 0 {
		goto Z
	}
	df = b3
aa:
	b4 = a4
	dg = df
ab:
	fG = m.G1
	if fG == 0 {
		goto ac
	}
	am = b4
	a6 = dg
	aA = ay
	x = F
ad:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(i == 4) != 0 {
		goto ae
	}
	d = af
af:
	fK = m.G1
	if fK == 0 {
		goto ag
	}
	cd = am
	an = a6
	be = aA
	y = P
ah:
	fY = m.G1
	if fY == 0 {
		goto ai
	}
aj:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(i == 5) != 0 {
		goto ak
	}
al:
	f1 = m.G1
	if f1 == 0 {
		goto am
	}
an:
	f2 = m.G1
	if f2 == 0 {
		goto ao
	}
	H = cd
	B = be
ap:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(i == 6) != 0 {
		goto aq
	}
ar:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(i == 7) != 0 {
		goto as
	}
at:
	hg = m.G1
	if hg == 0 {
		goto au
	}
	ck = A
	cl = an
av:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(i == 8) != 0 {
		goto aw
	}
	D = cl
ax:
	hV = m.G1
	if hV == 0 {
		goto ay
	}
	cs = ck
az:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(i == 9) != 0 {
		goto aA
	}
	aR = cs
aB:
	hZ = m.G1
	if aR != 0 {
		goto aC
	}
	ec = 1
aD:
	if ec == 0 {
		cC = aR
		cD = H
		cE = e
		goto j
	}
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(i == 10) != 0 {
		goto aE
	}
	bs = aR
aF:
	h3 = m.G1
	if h3 == 0 {
		goto aG
	}
	bt = bs
	ar = H
aH:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(i == 11) != 0 {
		goto aI
	}
aJ:
	h9 = m.G1
	if h9 != 0 {
		goto aK
	}
	bu = base.B2i32(g == 1)
aL:
	ia = m.G1
	if ia == 0 {
		goto aM
	}
	bv = bu
	ct = e
aN:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(i == 12) != 0 {
		goto aO
	}
aP:
	bw = bv
	bx = ct
aQ:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(i == 13) != 0 {
		goto aR
	}
aS:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(i == 14) != 0 {
		goto aT
	}
aU:
	cC = bw
	cD = ar
	cE = bx
j:
	jG = m.G1
	if jG != 0 {
		goto aV
	}
	ez = D
aW:
	I = cC
	z = ez
	J = D
	K = cE
	L = B
k:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(i == 15) != 0 {
		goto aX
	}
aY:
	jJ = m.G1
	if jJ == 0 {
		goto aZ
	}
	cF = c
a0:
	jL = m.G1
	if jL == 0 {
		goto a1
	}
	aV = cF
a2:
	jP = m.G1
	if aV != 0 {
		goto a3
	}
	eC = 1
a4:
	if eC != 0 {
		goto a5
	}
a6:
	jT = m.G1
	if jT == 0 {
		goto a7
	}
	bI = aV
a8:
	jV = m.G1
	if jV == 0 {
		goto a9
	}
	bJ = bI
ba:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(i == 17) != 0 {
		goto bb
	}
	cG = g
bc:
	j0 = m.G1
	if j0 == 0 {
		goto bd
	}
	eE = bJ
be:
	eF = eE
	cH = cG
bf:
	j5 = m.G1
	if j5 == 0 {
		goto bg
	}
	bK = eF
bh:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(i == 18) != 0 {
		goto bi
	}
bj:
	bL = bK
	aw = cH
e:
	j9 = m.G1
	if j9 == 0 {
		goto bk
	}
	bM = bL
bl:
	kg = m.G1
	if bM != 0 {
		goto bm
	}
	eG = 1
bn:
	if eG != 0 {
		goto bo
	}
bp:
	kk = m.G1
	if kk == 0 {
		goto bq
	}
	bN = bM
br:
	km = m.G1
	if km == 0 {
		goto bs
	}
	bO = bN
bt:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(i == 20) != 0 {
		goto bu
	}
	cI = aw
bv:
	kr = m.G1
	if kr == 0 {
		goto bw
	}
	eI = bO
bx:
	eJ = eI
	cJ = cI
by:
	kw = m.G1
	if kw == 0 {
		goto bz
	}
	bP = eJ
bA:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(i == 21) != 0 {
		goto bB
	}
bC:
	kA = m.G1
	if kA == 0 {
		goto c
	}
	R = bP
	S = I
	T = z
	U = J
	V = d
	W = cJ
	X = K
	Y = L
	Z = y
	aa = f
	ab = x
b:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(i == 22) != 0 {
		goto bD
	}
c:
	kD = m.G1
	if kD == 0 {
		goto bE
	}
bF:
	m.StepsLeft = b
	return
x:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + -64
	eP = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(C)))
	eR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(C)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(C)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(C)+24))
	eW = *(*int32)(unsafe.Add(a, uint32(C)+28))
	eX = *(*int32)(unsafe.Add(a, uint32(C)+32))
	eY = *(*int32)(unsafe.Add(a, uint32(C)+36))
	eZ = *(*int32)(unsafe.Add(a, uint32(C)+40))
	e0 = *(*int32)(unsafe.Add(a, uint32(C)+44))
	e1 = *(*int32)(unsafe.Add(a, uint32(C)+48))
	e2 = *(*int32)(unsafe.Add(a, uint32(C)+52))
	kN = *(*int64)(unsafe.Add(a, uint32(C)+56))
	e3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = eQ
	aj = e3
	ak = eR
	aW = eS
	cL = eT
	cM = eU
	cN = eV
	cO = eW
	aX = eX
	bQ = eY
	bR = eZ
	aY = e0
	ac = e1
	ad = e2
	F = kN
	goto y
a:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = v
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = u
	*(*int64)(unsafe.Add(a, uint32(E)+56)) = w
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - -64
	m.StepsLeft = b
	return
z:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	i = fa
	goto A
B:
	fc = m.G0
	cP = fc - 96
	m.G0 = cP
	cQ = aj + 52
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+23)))
	if fd&1 != 0 {
		goto bG
	}
	cX = aX
	cY = bQ
	cZ = bR
	c0 = aY
	c1 = cQ
bH:
	ff = *(*int32)(unsafe.Add(a, uint32(c1)))
	fg = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	al = ff
	a0 = fg
	h = cR
	j = cP
	N = cX
	ae = cY
	bV = cZ
	O = c0
	goto C
bG:
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if aZ == 0 {
		goto bI
	}
	bS = cS + 12
	cT = -1
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = cT + 1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	fe = base.B2i32(aZ != bT)
	if aZ != bT {
		bS = bS + 16
		cT = cU
		goto bJ
	}
	cV = fe
	bU = cU
	cW = bT
bK:
	cX = cV
	cY = bU
	cZ = aZ
	c0 = cW
	c1 = bU<<4 + cS
	goto bH
bI:
	cV = aX
	bU = -32768
	cW = aY
	goto bK
D:
	c3 = 0
	m.StepsLeft = b - 1
	fi = Fn2497(m, c, c3, a0, al)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		k = c
		l = ak
		n = al
		o = a0
		p = N
		q = ae
		r = bV
		s = O
		t = ac
		u = ad
		w = F
		v = c3
		goto a
	}
	e = fi
	goto E
F:
	aJ = a0
	goto G
H:
	c4 = fk
	goto I
J:
	m.StepsLeft = b - 1
	fn = Fn3284(m, c, e)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	fo = m.G1
	if fo == c5 {
		k = c
		l = ak
		n = al
		o = aJ
		p = N
		q = ae
		r = e
		s = O
		t = ac
		u = ad
		w = F
		v = c5
		goto a
	}
	a1 = fn
	goto K
L:
	if a1 != 0 {
		R = c
		S = ak
		T = al
		U = a1
		V = N
		W = ae
		X = e
		Y = O
		Z = ac
		aa = ad
		ab = F
		goto b
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if c6 == 2 {
		goto bL
	}
	c7 = 0
bM:
	if c6 == 1 {
		goto bN
	}
	bW = c7
bO:
	aK = bW
	aL = base.B2i32(bW == 0)
	goto M
bL:
	c7 = 25172589
	goto bM
bN:
	bW = 25270961
	goto bO
N:
	if aL != 0 {
		A = ak
		goto R
	}
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = fr
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = aK
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = 25253317
	aM = j + 80
	goto O
P:
	m.StepsLeft = b - 1
	Fn2346(m, c, 25372277, aM)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		k = c
		l = aM
		n = aK
		o = aL
		p = N
		q = ae
		r = e
		s = O
		t = ac
		u = ad
		w = F
		v = 2
		goto a
	}
	goto Q
S:
	bX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if bY == 0 {
		goto bP
	}
	bZ = bX + 12
	c8 = -1
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = c8 + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	fw = base.B2i32(bY != b0)
	if bY != b0 {
		bZ = bZ + 16
		c8 = c9
		goto bQ
	}
	da = fw
	b1 = c9
	db = b0
bR:
	fx = *(*int32)(unsafe.Add(a, uint32(bX+b1<<4)))
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	fy = *(*int32)(unsafe.Add(a, uint32(dc)+388))
	ax = dc
	a2 = base.B2i32(fy == 0)
	af = da
	g = b1
	ay = db
	P = bX
	f = fx
	goto T
bP:
	da = N
	b1 = -32768
	db = O
	goto bR
U:
	if a2 != 0 {
		a4 = ax
		b3 = a2
		goto i
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+201)))
	if dd != 0 {
		a4 = ax
		b3 = dd
		goto i
	}
	fA = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = fA
	goto V
W:
	m.StepsLeft = b - 1
	fC = Fn3083(m, c, 26, f, a3, 0)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		k = c
		l = A
		n = ax
		o = a3
		p = af
		q = g
		r = e
		s = ay
		t = P
		u = f
		w = F
		v = 3
		goto a
	}
	az = fC
	goto X
Y:
	b2 = base.B2i32(A == 0)
	if A == 0 {
		R = c
		S = A
		T = az
		U = b2
		V = af
		W = g
		X = e
		Y = ay
		Z = P
		aa = f
		ab = F
		goto b
	}
	if az != 0 {
		R = c
		S = A
		T = az
		U = b2
		V = af
		W = g
		X = e
		Y = ay
		Z = P
		aa = f
		ab = F
		goto b
	}
	b4 = az
	dg = b2
	goto ab
Z:
	de = base.B2i32(A == 0)
	if A == 0 {
		R = c
		S = A
		T = a4
		U = de
		V = af
		W = g
		X = e
		Y = ay
		Z = P
		aa = f
		ab = F
		goto b
	}
	df = de
	goto aa
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	dh = base.B2i32(a5 == 0)
	if a5 == 0 {
		R = c
		S = A
		T = b4
		U = dh
		V = af
		W = g
		X = e
		Y = a5
		Z = P
		aa = f
		ab = F
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(A)+4))
	am = di
	a6 = dh
	aA = a5
	x = base.I64_extend_i32_u(di) + 1
	goto ad
ae:
	m.StepsLeft = b - 1
	fI = Fn2302(m, h, x)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		k = c
		l = A
		n = am
		o = a6
		p = af
		q = g
		r = e
		s = aA
		t = P
		u = f
		w = x
		v = 4
		goto a
	}
	d = fI
	goto af
ag:
	if d == 0 {
		R = c
		S = A
		T = am
		U = a6
		V = d
		W = g
		X = e
		Y = aA
		Z = P
		aa = f
		ab = x
		goto b
	}
	if am != 0 {
		goto bS
	}
bT:
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(am+d))) = uint8(dj)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	fL = int32(*(*int8)(unsafe.Add(a, uint32(a7)+uint32(_consts[25]))))
	if fL < dj {
		goto bU
	}
	do = a7
	dp = aA
bV:
	ba = 0
	if d == ba {
		bb = ba
		goto l
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dq == 0 {
		bb = ba
		goto l
	}
	dr = dq
	ds = ba
	b6 = d + 1
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(dr&255)+uint32(_consts[18]))))
	dt = fO + ds
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if du != 0 {
		dr = du
		ds = dt
		b6 = b6 + 1
		goto bW
	}
	bb = dt
l:
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+34)))
	dv = bb & 255
	dw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(e+bb&15)+64)))
	dy = dw + dx*12
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+7)))
	if dv != fQ {
		goto m
	}
	fR = *(*int32)(unsafe.Add(a, uint32(dy)))
	b7 = fR
	b8 = d
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if b9 == dz {
		goto bY
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[18]))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[18]))))
	if fS != fT {
		goto m
	}
bZ:
	dA = 1
	b7 = b7 + dA
	b8 = b8 + dA
	goto bX
bS:
	base.MemoryCopy(m, d, aA, am)
	goto bT
bU:
	if a7 == 91 {
		goto b0
	}
	a8 = a7
b1:
	a9 = 1
	aN = d
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(a9+d))))
	if dk == a8 {
		goto b3
	}
	dl = a9
	dm = dk
b4:
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(dm)
	dn = 1
	a9 = dl + dn
	aN = aN + dn
	goto b2
b0:
	a8 = 93
	goto b1
b5:
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(fN)
	do = b5
	dp = aN
	goto bV
b3:
	b5 = a9 + 1
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(d+b5))))
	if a8 != fM {
		goto b5
	}
	dl = b5
	dm = a8
	goto b4
b6:
	cd = do
	an = base.B2i32(0 <= bd)
	be = dp
	y = bd
	goto ah
f:
	goto b6
m:
	dB = 1
	dC = base.I32_extend16_s(fP)
	if dC <= dB {
		goto b7
	}
	dD = dC
b8:
	bc = 0
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = dw + bc*12
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+7)))
	if fU != dv {
		goto n
	}
	fV = *(*int32)(unsafe.Add(a, uint32(dE)))
	ca = fV
	cb = d
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if cc == dF {
		goto cb
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[18]))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+uint32(_consts[18]))))
	if fW != fX {
		goto n
	}
cc:
	dG = 1
	ca = ca + dG
	cb = cb + dG
	goto ca
bY:
	if b9 != 0 {
		goto bZ
	}
	bd = dx
	goto f
b7:
	dD = dB
	goto b8
cd:
	bd = -1
	goto f
n:
	dH = bc + 1
	if dH != dD {
		bc = dH
		goto b9
	}
	goto cd
cb:
	if cc != 0 {
		goto cc
	}
	bd = bc
	goto f
ai:
	if an != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2346(m, c, 25373996, j)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		k = c
		l = A
		n = cd
		o = an
		p = d
		q = g
		r = e
		s = be
		t = y
		u = f
		w = x
		v = 5
		goto a
	}
	goto al
am:
	I = A
	z = 0
	J = an
	K = e
	L = be
	goto k
ao:
	H = 0
	B = base.B2i32(g == 1)
	goto ap
aq:
	bf = 0
	f4 = m.G1
	if f4 == 2 {
		goto ce
	}
	aB = c
	aO = f
	bg = B
	bh = 25404565
	bi = bf
	dI = bf
	dJ = bf
cf:
	gg = m.G1
	if gg == 2 {
		goto cg
	}
	ce = bf
ch:
	gn = m.G1
	if gn == 0 {
		goto ci
	}
	ap = dI
	cf = dJ
cj:
	gs = m.G1
	dL = 0
	if base.B2i32(gs == dL)|base.B2i32(ce == dL) != 0 {
		goto ck
	}
cl:
	gu = m.G1
	if gu == 0 {
		goto cm
	}
cn:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(ce == 1) != 0 {
		goto co
	}
o:
	gx = m.G1
	if gx == 0 {
		goto cp
	}
p:
	gH = m.G1
	if gH == 1 {
		k = c
		l = A
		n = H
		o = an
		p = d
		q = g
		r = e
		s = B
		t = y
		u = f
		w = x
		v = 6
		goto a
	}
	goto ar
ce:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 28
	f8 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ga = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	ge = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	gf = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	aB = f9
	aO = ga
	bg = gb
	bh = gc
	bi = gd
	dI = ge
	dJ = gf
	goto cf
q:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = dN
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aB
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = cf
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 28
	goto p
cg:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	ce = gm
	goto ch
ci:
	gp = m.G0
	ag = gp - 48
	m.G0 = ag
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+27)))
	dK = 32
	gr = gq | dK
	*(*uint16)(unsafe.Add(a, uint32(aB)+27)) = uint16(gr)
	*(*int32)(unsafe.Add(a, uint32(ag+dK))) = bi
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = bg
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = aO
	ap = ag
	cf = ag + 16
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn3102(m, aB, 25378916, cf)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		dN = 0
		goto q
	}
	goto cl
cm:
	if bg != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(ap))) = aO
	goto cn
co:
	m.StepsLeft = b - 1
	Fn3102(m, aB, 25379091, ap)
	a = m.M
	b = m.StepsLeft
	dM = 1
	gw = m.G1
	if gw == dM {
		dN = dM
		goto q
	}
	goto o
cp:
	m.G0 = ap + 48
	goto p
as:
	dO = 0
	gJ = m.G1
	if gJ == 2 {
		goto cq
	}
	bj = c
	ch = B
	dP = dO
cr:
	gR = m.G1
	if gR == 2 {
		goto cs
	}
	ci = dO
ct:
	gY = m.G1
	if gY == 0 {
		goto cu
	}
	bl = dP
cv:
	g0 = m.G1
	dQ = 0
	if base.B2i32(g0 == dQ)|base.B2i32(ci == dQ) != 0 {
		goto cw
	}
cx:
	g2 = m.G1
	if ch != 0 {
		goto cy
	}
	dR = 1
cz:
	if dR != 0 {
		goto cA
	}
cB:
	g5 = m.G1
	if g5 == 0 {
		goto cC
	}
r:
	hf = m.G1
	if hf == 1 {
		k = c
		l = A
		n = H
		o = an
		p = d
		q = g
		r = e
		s = B
		t = y
		u = f
		w = x
		v = 7
		goto a
	}
	goto at
cq:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 12
	gN = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(cg)))
	gP = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	bj = gO
	ch = gP
	dP = gQ
	goto cr
s:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = dT
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = bj
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = bl
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 12
	goto r
cs:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	ci = gX
	goto ct
cu:
	gZ = m.G0
	bk = gZ - 16
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(bk))) = f
	bl = bk
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn3102(m, bj, 25370619, bl)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		dT = 0
		goto s
	}
	goto cx
cy:
	dR = g2
	goto cz
cA:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(ci == 1) != 0 {
		goto cD
	}
cE:
	goto cB
cD:
	m.StepsLeft = b - 1
	Fn3102(m, bj, 25370766, 0)
	a = m.M
	b = m.StepsLeft
	dS = 1
	g4 = m.G1
	if g4 == dS {
		dT = dS
		goto s
	}
	goto cE
cC:
	m.G0 = bl + 16
	goto r
au:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if dU != 0 {
		goto cF
	}
	bm = c
cG:
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+27)))
	dV = hh | 2
	*(*uint16)(unsafe.Add(a, uint32(bm)+27)) = uint16(dV)
	ck = dV
	cl = bm
	goto av
cF:
	bm = dU
	goto cG
aw:
	bn = 0
	hj = m.G1
	if hj == 2 {
		goto cH
	}
	cm = h
	aP = aW
	dW = bn
	dX = bn
	dY = bn
	eK = 0
cI:
	ht = m.G1
	if ht == 2 {
		goto cJ
	}
	dZ = bn
cK:
	hA = m.G1
	if hA == 0 {
		goto cL
	}
	cn = dW
	aD = dX
cM:
	hB = m.G1
	if hB == 0 {
		goto cN
	}
	aQ = aP
	cp = cn
	cq = dY
	cK = eK
cO:
	hD = m.G1
	d2 = 0
	if base.B2i32(hD == d2)|base.B2i32(dZ == d2) != 0 {
		goto cP
	}
	Q = cp
cQ:
	hG = m.G1
	if hG == 0 {
		goto cR
	}
	d9 = aD
cS:
	br = d9
g:
	hK = m.G1
	if hK == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hU = m.G1
	if hU == 1 {
		k = c
		l = ck
		n = H
		o = cl
		p = d
		q = g
		r = e
		s = B
		t = y
		u = f
		w = x
		v = 8
		goto a
	}
	D = ea
	goto ax
cH:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 28
	hn = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(aC)))
	hp = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	kO = *(*int64)(unsafe.Add(a, uint32(aC)+20))
	hs = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cm = ho
	aP = hs
	dW = hp
	dX = hq
	dY = hr
	eK = kO
	goto cI
cU:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = 0
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cm
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = cq
	*(*int64)(unsafe.Add(a, uint32(aE)+20)) = cK
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 28
	ea = 0
	goto t
cJ:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	dZ = hz
	goto cK
cL:
	d0 = 0
	cn = base.B2i32(aP == d0)
	aD = d0
	goto cM
cN:
	if cn != 0 {
		br = aD
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(aP)))
	hC = base.B2i32(co == 0)
	if co == 0 {
		br = aD
		goto g
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aQ = d1
	cp = hC
	cq = co
	cK = base.I64_extend_i32_u(d1) + 1
	goto cO
cP:
	m.StepsLeft = b - 1
	hE = Fn2302(m, cm, cK)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		goto cU
	}
	Q = hE
	goto cQ
cR:
	if Q == 0 {
		br = aD
		goto g
	}
	if aQ != 0 {
		goto cV
	}
cW:
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ+Q))) = uint8(d3)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	hH = int32(*(*int8)(unsafe.Add(a, uint32(cr)+uint32(_consts[25]))))
	if hH < d3 {
		goto cX
	}
cY:
	d9 = Q
	goto cS
cV:
	base.MemoryCopy(m, Q, cq, aQ)
	goto cW
cX:
	if cr == 91 {
		goto cZ
	}
	bo = cr
c0:
	bp = 1
	bq = Q
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+Q))))
	if d4 == bo {
		goto c2
	}
	d6 = d4
	d7 = bp
c3:
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(d6)
	d8 = 1
	bp = d7 + d8
	bq = bq + d8
	goto c1
cZ:
	bo = 93
	goto c0
c4:
	hJ = 0
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(hJ)
	goto cY
c2:
	d5 = bp + 1
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(Q+d5))))
	if bo != hI {
		goto c4
	}
	d6 = bo
	d7 = d5
	goto c3
cT:
	ea = br
	goto t
ay:
	eb = base.B2i32(D == 0)
	if D == 0 {
		I = eb
		z = H
		J = D
		K = e
		L = B
		goto k
	}
	cs = eb
	goto az
aA:
	m.StepsLeft = b - 1
	hX = Fn3288(m, c, e, d, 25237884)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		k = c
		l = cs
		n = H
		o = D
		p = d
		q = g
		r = e
		s = B
		t = y
		u = f
		w = x
		v = 9
		goto a
	}
	aR = hX
	goto aB
aC:
	ec = hZ
	goto aD
aE:
	m.StepsLeft = b - 1
	h1 = Fn3288(m, c, e, D, 25224646)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		k = c
		l = aR
		n = H
		o = D
		p = d
		q = g
		r = e
		s = B
		t = y
		u = f
		w = x
		v = 10
		goto a
	}
	bs = h1
	goto aF
aG:
	if bs != 0 {
		cC = bs
		cD = H
		cE = e
		goto j
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(j+76))) = ed
	*(*int32)(unsafe.Add(a, uint32(j+72))) = B
	*(*int32)(unsafe.Add(a, uint32(j - -64))) = D
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(h5)+uint32(_consts[25]))))
	ee = h6 & 128
	*(*int32)(unsafe.Add(a, uint32(j+68))) = ee
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = ed
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = f
	bt = j + 48
	ar = ee
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn3102(m, c, 25361251, bt)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		k = c
		l = bt
		n = ar
		o = D
		p = d
		q = g
		r = e
		s = B
		t = y
		u = f
		w = x
		v = 11
		goto a
	}
	goto aJ
aK:
	bu = bt
	goto aL
aM:
	if bu != 0 {
		bw = bu
		bx = e
		goto aQ
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(j+32))) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ef
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = f
	bv = j + 16
	ct = ef
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3102(m, c, 25365977, bv)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		k = c
		l = bv
		n = ar
		o = D
		p = d
		q = g
		r = ct
		s = B
		t = y
		u = f
		w = x
		v = 12
		goto a
	}
	goto aP
aR:
	aS = 0
	ie = m.G1
	if ie == 2 {
		goto c5
	}
	ah = c
	as = g
	by = 1
	eg = aS
	eh = aS
	ei = aS
c6:
	iq = m.G1
	if iq == 2 {
		goto c7
	}
	bz = aS
c8:
	ix = m.G1
	if ix != 0 {
		goto c9
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if bA == 0 {
		goto d
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ah)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+16))
	iA = *(*int32)(unsafe.Add(a, uint32(iz+as<<4)+12))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	ej = *(*int32)(unsafe.Add(a, uint32(bA)+108))
	iC = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	aT = bA
	bB = ej
	bC = iB + 1
	ek = base.B2i32(ej < iC)
da:
	iD = m.G1
	el = 0
	if ek&base.B2i32(iD == el) == el {
		goto db
	}
	bD = aT
dc:
	iI = m.G1
	if iI == 0 {
		goto dd
	}
	ep = bD
de:
	eq = ep
df:
	iK = m.G1
	if iK == 0 {
		goto dg
	}
	bE = eq
dh:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(bz == 1) != 0 {
		goto di
	}
dj:
	iO = m.G1
	if iO == 0 {
		goto dk
	}
	cv = ah
dl:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(bz == 2) != 0 {
		goto dm
	}
d:
	i1 = m.G1
	if i1 == 1 {
		k = c
		l = bw
		n = ar
		o = D
		p = d
		q = g
		r = bx
		s = B
		t = y
		u = f
		w = x
		v = 13
		goto a
	}
	goto aS
c5:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 24
	ij = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = *(*int32)(unsafe.Add(a, uint32(aF)))
	il = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	im = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	in = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	io = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	ah = ik
	as = il
	by = im
	eg = in
	eh = ip
	ei = io
	goto c6
h:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = cy
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = cw
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = bB
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 24
	goto d
c7:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	bz = iw
	goto c8
c9:
	aT = eg
	bB = eh
	bC = ei
	ek = aS
	goto da
db:
	iE = m.G1
	em = 0
	if base.B2i32(iE == em)|base.B2i32(bz == em) != 0 {
		goto dn
	}
	cu = aT
do:
	iH = m.G1
	if iH == 0 {
		eq = cu
		goto df
	}
	bD = cu
	goto dc
dn:
	en = 1
	m.StepsLeft = b - 1
	iF = Fn2517(m, aT, 101, as, en, bC)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == en {
		cw = ah
		cx = aT
		cy = 0
		goto h
	}
	cu = iF
	goto do
dd:
	eo = 1
	*(*int32)(unsafe.Add(a, uint32(bD)+108)) = bB + eo
	iJ = *(*int32)(unsafe.Add(a, uint32(bD)+104))
	aG = iJ + bB*20
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(aG))) = 101
	ep = aG
	goto de
dg:
	iL = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	bE = iL
	goto dh
di:
	m.StepsLeft = b - 1
	Fn3104(m, bE, as, 0, by)
	a = m.M
	b = m.StepsLeft
	er = 1
	iN = m.G1
	if iN == er {
		cw = ah
		cx = bE
		cy = er
		goto h
	}
	goto dj
dk:
	if as == 1 {
		goto d
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cv = iP
	goto dl
dm:
	es = 1
	m.StepsLeft = b - 1
	Fn3104(m, cv, es, 0, by)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == es {
		cw = cv
		cx = bE
		cy = 2
		goto h
	}
	goto d
aT:
	cz = 0
	i3 = m.G1
	if i3 == 2 {
		goto dp
	}
	aI = c
	aU = f
	bF = B
	bG = 25267494
	bH = 1
	et = cz
	eu = cz
dq:
	jf = m.G1
	if jf == 2 {
		goto dr
	}
	cA = cz
ds:
	jm = m.G1
	if jm == 0 {
		goto dt
	}
	au = et
	cB = eu
du:
	jq = m.G1
	ew = 0
	if base.B2i32(jq == ew)|base.B2i32(cA == ew) != 0 {
		goto dv
	}
dw:
	js = m.G1
	if js == 0 {
		goto dx
	}
dy:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(cA == 1) != 0 {
		goto dz
	}
u:
	jv = m.G1
	if jv == 0 {
		goto dA
	}
v:
	jF = m.G1
	if jF == 1 {
		k = c
		l = bw
		n = ar
		o = D
		p = d
		q = g
		r = bx
		s = B
		t = y
		u = f
		w = x
		v = 14
		goto a
	}
	goto aU
dp:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 28
	i7 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(at)))
	i9 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(at)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(at)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(at)+16))
	jd = *(*int32)(unsafe.Add(a, uint32(at)+20))
	je = *(*int32)(unsafe.Add(a, uint32(at)+24))
	aI = i8
	aU = i9
	bF = ja
	bG = jb
	bH = jc
	et = jd
	eu = je
	goto dq
w:
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = ey
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 4
	jB = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aI
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = cB
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 28
	goto v
dr:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 4
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	cA = jl
	goto ds
dt:
	jn = m.G0
	ai = jn - 48
	m.G0 = ai
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+27)))
	ev = 32
	jp = jo | ev
	*(*uint16)(unsafe.Add(a, uint32(aI)+27)) = uint16(jp)
	*(*int32)(unsafe.Add(a, uint32(ai+ev))) = bH
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = bG
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = bF
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = aU
	au = ai
	cB = ai + 16
	goto du
dv:
	m.StepsLeft = b - 1
	Fn3102(m, aI, 25378916, cB)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		ey = 0
		goto w
	}
	goto dw
dx:
	if bF != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(au))) = aU
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn3102(m, aI, 25379091, au)
	a = m.M
	b = m.StepsLeft
	ex = 1
	ju = m.G1
	if ju == ex {
		ey = ex
		goto w
	}
	goto u
dA:
	m.G0 = au + 48
	goto v
aV:
	ez = cD
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn2866(m, h, aj)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		k = c
		l = I
		n = z
		o = J
		p = d
		q = g
		r = K
		s = L
		t = y
		u = f
		w = x
		v = 15
		goto a
	}
	goto aY
aZ:
	jK = *(*int32)(unsafe.Add(a, uint32(h)+380))
	cF = base.B2i32(uint32(jK) <= uint32(d))
	goto a0
a1:
	if cF != 0 {
		goto dB
	}
	jM = *(*int32)(unsafe.Add(a, uint32(h)+372))
	if uint32(jM) <= uint32(d) {
		goto dC
	}
	jN = *(*int32)(unsafe.Add(a, uint32(h)+376))
	if !(uint32(d) < uint32(jN)) {
		eB = *(*int32)(unsafe.Add(a, uint32(h)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = eB
		*(*int32)(unsafe.Add(a, uint32(h)+360)) = d
		bL = eB
		aw = g
		goto e
	}
dB:
	jO = *(*int32)(unsafe.Add(a, uint32(h)+552))
	aV = base.B2i32(jO == 0)
	goto a2
dC:
	eA = *(*int32)(unsafe.Add(a, uint32(h)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = eA
	*(*int32)(unsafe.Add(a, uint32(h)+368)) = d
	bL = eA
	aw = g
	goto e
a3:
	eC = jP
	goto a4
a5:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(i == 16) != 0 {
		goto dD
	}
dE:
	jS = m.G1
	if jS == 0 {
		bL = aV
		aw = g
		goto e
	}
	goto a6
dD:
	m.StepsLeft = b - 1
	Fn2274(m, h, d)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		k = aV
		l = I
		n = z
		o = J
		p = d
		q = g
		r = K
		s = L
		t = y
		u = f
		w = x
		v = 16
		goto a
	}
	goto dE
a7:
	jU = *(*int32)(unsafe.Add(a, _consts[26]))
	bI = base.B2i32(jU == 0)
	goto a8
a9:
	if bI != 0 {
		eF = bI
		cH = g
		goto bf
	}
	jW = *(*int32)(unsafe.Add(a, _consts[27]))
	bJ = jW
	goto ba
bb:
	m.StepsLeft = b - 1
	jY = m.T0[bJ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		k = bJ
		l = I
		n = z
		o = J
		p = d
		q = g
		r = K
		s = L
		t = y
		u = f
		w = x
		v = 17
		goto a
	}
	cG = jY
	goto bc
bd:
	j1 = 28484728
	j2 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = j2 - cG
	j3 = 28484764
	j4 = *(*int32)(unsafe.Add(a, _consts[29]))
	eD = j4 - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = eD
	eE = eD
	goto be
bg:
	j6 = *(*int32)(unsafe.Add(a, _consts[30]))
	bK = j6
	goto bh
bi:
	m.StepsLeft = b - 1
	m.T0[bK].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		k = bK
		l = I
		n = z
		o = J
		p = d
		q = cH
		r = K
		s = L
		t = y
		u = f
		w = x
		v = 18
		goto a
	}
	goto bj
bk:
	if z == 0 {
		goto c
	}
	ka = *(*int32)(unsafe.Add(a, uint32(h)+380))
	if uint32(ka) <= uint32(z) {
		goto dF
	}
	kb = *(*int32)(unsafe.Add(a, uint32(h)+372))
	if uint32(kb) <= uint32(z) {
		goto dG
	}
	kd = *(*int32)(unsafe.Add(a, uint32(h)+376))
	if !(uint32(z) < uint32(kd)) {
		ke = *(*int32)(unsafe.Add(a, uint32(h)+360))
		*(*int32)(unsafe.Add(a, uint32(z))) = ke
		*(*int32)(unsafe.Add(a, uint32(h)+360)) = z
		goto c
	}
dF:
	kf = *(*int32)(unsafe.Add(a, uint32(h)+552))
	bM = base.B2i32(kf == 0)
	goto bl
dG:
	kc = *(*int32)(unsafe.Add(a, uint32(h)+368))
	*(*int32)(unsafe.Add(a, uint32(z))) = kc
	*(*int32)(unsafe.Add(a, uint32(h)+368)) = z
	goto c
bm:
	eG = kg
	goto bn
bo:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(i == 19) != 0 {
		goto dH
	}
dI:
	kj = m.G1
	if kj == 0 {
		goto c
	}
	goto bp
dH:
	m.StepsLeft = b - 1
	Fn2274(m, h, z)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		k = bM
		l = I
		n = z
		o = J
		p = d
		q = aw
		r = K
		s = L
		t = y
		u = f
		w = x
		v = 19
		goto a
	}
	goto dI
bq:
	kl = *(*int32)(unsafe.Add(a, _consts[26]))
	bN = base.B2i32(kl == 0)
	goto br
bs:
	if bN != 0 {
		eJ = bN
		cJ = aw
		goto by
	}
	kn = *(*int32)(unsafe.Add(a, _consts[27]))
	bO = kn
	goto bt
bu:
	m.StepsLeft = b - 1
	kp = m.T0[bO].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		k = bO
		l = I
		n = z
		o = J
		p = d
		q = aw
		r = K
		s = L
		t = y
		u = f
		w = x
		v = 20
		goto a
	}
	cI = kp
	goto bv
bw:
	ks = 28484728
	kt = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = kt - cI
	ku = 28484764
	kv = *(*int32)(unsafe.Add(a, _consts[29]))
	eH = kv - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = eH
	eI = eH
	goto bx
bz:
	kx = *(*int32)(unsafe.Add(a, _consts[30]))
	bP = kx
	goto bA
bB:
	m.StepsLeft = b - 1
	m.T0[bP].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		k = bP
		l = I
		n = z
		o = J
		p = d
		q = cJ
		r = K
		s = L
		t = y
		u = f
		w = x
		v = 21
		goto a
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn2866(m, h, aj)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		k = R
		l = S
		n = T
		o = U
		p = V
		q = W
		r = X
		s = Y
		t = Z
		u = aa
		w = ab
		v = 22
		goto a
	}
	goto c
bE:
	m.G0 = j + 96
	goto bF
}
func Fn3233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, fG, fH, fI, fJ, fK, y, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, c, f, S, ag, aE, aa, du, ah, ai int32
	var dv, aj, dw, cg, dx, dy, ak, f1, f2, f3, f4, f5, f6, f7, g, f8 int32
	var dz, dA, f9, ga, al, B, e, am, aF, gb, dB, dC, gc, gd, d, ge int32
	var gf, bh, dD, gg, dE, gh, dF, gi, dG, j, gj, dH, gk, dI, dJ, bi int32
	var bj, gl, gm, ch, gn, ci, dK, dL, dM, an, dN, dO, T, cj, ab, bk int32
	var gp, gq, gr, gs, bl, ao, gt, gu, gv, h, gw, bm, gx, dP, gy, gz int32
	var gA, dQ, bn, bo, gB, bp, gC, gD, dR, gE, dS, dT, bq, br, aG, gF int32
	var gG, bs, gH, dU, gI, gJ, gK, gL, gM, ck, gN, gO, gP, bt, aH, cl int32
	var gQ, gR, gS, gT, gU, gV, gW, cm, gX, dV, gY, gZ, I, g0, g1, dW int32
	var g2, g3, g4, g5, dX, dY, g6, g7, g8, g9, ha, hb, cn, hc, hd, he int32
	var co, hf, cp, hg, ac, hh, dZ, hi, cq, aI, hj, hk, aJ, hl, cr, hm int32
	var hn, ho, hp, hq, aK, hr, hs, ht, hu, J, C, aL, d0, hv, hw, hx int32
	var hy, hz, hA, hB, bu, hC, d1, hD, U, d2, hE, hF, hG, hH, hI, d3 int32
	var hJ, hK, ap, hL, d4, hM, d5, hN, hO, hP, bv, d6, hQ, hR, hS, cs int32
	var ct, hT, d7, aM, hU, d8, cu, cv, cw, cx, hV, hW, hX, hY, hZ, h0 int32
	var aN, h1, h2, h3, cy, h4, cz, h5, bw, bx, h6, cA, d9, ea, eb, ec int32
	var by, bz, bA, h7, ed, bB, ee, ef, eg, eh, ei, cB, ej, cC, cD, ek int32
	var cE, cF, h8, el, h9, em, en, eo, bC, bD, V, bE, G, ia, ep, cG int32
	var aO, ib, ic, eq, er, es, aq, et, cH, W, bF, id, ie, bG, ig, ih int32
	var ii, i, ij, bH, ik, eu, il, im, in, ev, bI, bJ, io, ip, iq, ir int32
	var ew, ex, bK, bL, is, it, bM, iu, ey, iv, iw, ix, iy, iz, cI, iA int32
	var iB, iC, bN, aP, cJ, iD, iE, iF, iG, iH, iI, iJ, cK, iK, ez, iL int32
	var iM, K, iN, iO, eA, iP, iQ, iR, iS, eB, eC, iT, iU, iV, iW, iX int32
	var iY, cL, iZ, i0, i1, cM, i2, cN, i3, ad, i4, eD, i5, bO, ar, i6 int32
	var i7, aQ, i8, cO, i9, ja, jb, jc, jd, aR, je, jf, jg, jh, L, D int32
	var aS, eE, ji, jj, jk, jl, jm, jn, jo, bP, jp, eF, jq, X, eG, jr int32
	var js, jt, ju, jv, eH, jw, jx, as, jy, eI, jz, eJ, jA, jB, jC, bQ int32
	var eK, jD, jE, jF, cP, cQ, jG, eL, aT, jH, eM, cR, cS, cT, cU, jI int32
	var jJ, jK, jL, jM, jN, aU, jO, jP, jQ, cV, jR, cW, jS, bR, eN, jT int32
	var bS, eO, eP, eQ, aV, aW, aX, jU, bT, eR, eS, cX, cY, jV, cZ, eT int32
	var c0, bU, aY, jW, jX, bV, aZ, jY, jZ, j0, z, j1, bW, j2, c1, j3 int32
	var j4, j5, a0, j6, bX, c2, j7, j8, bY, bZ, j9, eU, ka, b0, c3, kb int32
	var eV, kc, kd, ke, kf, kg, c4, kh, ki, kj, b1, a1, c5, kk, kl, km int32
	var kn, ko, kp, kq, c6, kr, eW, ks, kt, N, ku, kv, eX, kw, kx, ky int32
	var kz, eY, eZ, kA, kB, kC, kD, kE, kF, c7, kG, kH, kI, c8, kJ, e0 int32
	var at, b2, au, av, H, aw, O, kK, a2, kL, kM, e1, e2, a3, ae, e3 int32
	var e4, ax, e5, kN, e6, e7, ay, b3, az, kO, e8, kP, e9, kQ, kR, fa int32
	var Y, kS, kT, b4, kU, fb, kV, kW, kX, kY, kZ, c9, k0, k1, k2, b5 int32
	var a4, da, k3, k4, k5, k6, k7, k8, k9, db, la, fc, lb, lc, P, ld int32
	var le, fd, lf, lg, lh, li, fe, ff, lj, lk, ll, lm, ln, lo, dc, lp int32
	var lq, lr, dd, ls, de, lt, af, lu, fg, lv, df, a5, lw, lx, a6, ly int32
	var dg, lz, lA, lB, lC, lD, a7, lE, lF, lG, lH, Q, E, a8, fh, lI int32
	var lJ, lK, lL, lM, lN, lO, b6, lP, fi, lQ, Z, fj, lR, lS, lT, lU int32
	var lV, fk, lW, lX, aA, lY, fl, lZ, fm, l6, l7, l8, b7, fn, l9, ma int32
	var mb, dh, di, mc, fo, a9, md, fp, dj, dk, dl, dm, me, mf, mg, mh int32
	var mi, mj, ba, mk, ml, mm, dn, mn, do, mo, b8, b9, mp, ca, fq, fr int32
	var fs, cb, dp, cc, mq, ft, cd, fu, fv, fw, fx, fy, bb, bc, bd, be int32
	var bf, bg, mr, ce, ms, mt, R, mu, mv, mw, fz, cf, mx, my, mz, dq int32
	var mA, mB, fA, fB, mC, fC, mD, mE, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, mF, mG, mH, mI, mJ, mK, A, mL, mM, mN int32
	var aB, mO, fD, dr, aC, mP, fE, ds, aD, mQ, fF, dt int64
	F = 0
	fG = m.G1
	if fG == 2 {
		goto G
	}
	c = l0
	f = l1
	S = l2
	ag = l3
	aE = l4
	aa = l5
	du = F
	ah = F
	ai = F
	dv = F
	aj = F
	dw = F
	cg = F
	dx = F
	dy = F
	ak = F
H:
	f1 = m.G1
	if f1 == 2 {
		goto I
	}
	g = F
J:
	f8 = m.G1
	if f8 == 0 {
		goto K
	}
	al = du
	B = dv
	e = dw
	am = dx
	aF = dy
L:
	gb = m.G1
	dB = 0
	if base.B2i32(gb == dB)|base.B2i32(g == dB) != 0 {
		goto M
	}
	d = cg
N:
	ge = m.G1
	gf = m.G1
	if gf != 0 {
		goto O
	}
	bh = base.B2i32(aa == 0)
P:
	if bh != 0 {
		goto Q
	}
	dD = 1
R:
	if dD != 0 {
		goto S
	}
	j = aF
T:
	gj = m.G1
	if gj == 0 {
		goto U
	}
	bi = bh
	bj = aa
V:
	gl = m.G1
	if gl == 0 {
		goto W
	}
	ch = bi
X:
	gn = m.G1
	if gn == 0 {
		goto Y
	}
	dK = ch
	dL = ah
	dM = aj
Z:
	an = dK
	dN = bj
	dO = al
	T = dL
	cj = ai
	ab = dM
	bk = ak
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = m.G1
	if gp == 0 {
		goto ab
	}
	bl = dN
	ao = dO
ac:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(g == 2) != 0 {
		goto ad
	}
	h = bl
ae:
	gw = m.G1
	if gw != 0 {
		goto af
	}
	bm = base.B2i32(h == 0)
ag:
	gx = m.G1
	if gx == 0 {
		goto ah
	}
	bn = bm
	bo = bk
ai:
	gB = m.G1
	if gB == 0 {
		goto aj
	}
	bp = bn
ak:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(g == 3) != 0 {
		goto al
	}
am:
	dR = bp
an:
	gE = m.G1
	if gE == 0 {
		goto ao
	}
	dT = ao
ap:
	bq = dT
	br = dR
	aG = bo
aq:
	gF = m.G1
	if gF == 0 {
		goto ar
	}
	bs = an
as:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(g == 4) != 0 {
		goto at
	}
	cp = bs
au:
	hg = m.G1
	if hg == 0 {
		by = cp
		bz = bq
		bA = br
		goto p
	}
	ac = cp
av:
	hh = m.G1
	if hh == 0 {
		goto aw
	}
	cq = bq
	aI = br
ax:
	hj = m.G1
	if hj == 0 {
		goto ay
	}
	aJ = cq
az:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(g == 5) != 0 {
		goto aA
	}
	cz = ac
aB:
	h5 = m.G1
	if h5 == 0 {
		by = cz
		bz = aJ
		bA = aI
		goto p
	}
	bw = cz
	bx = aJ
aC:
	h6 = m.G1
	if h6 == 0 {
		goto aD
	}
	eb = bx
	ec = aI
aE:
	by = bw
	bz = eb
	bA = ec
p:
	h7 = m.G1
	if h7 == 0 {
		goto aF
	}
	eg = h
	eh = T
	ei = ab
aG:
	cB = by
	ej = eg
	cC = bz
	cD = eh
	ek = bA
	cE = ei
	cF = aG
aH:
	h8 = m.G1
	if h8 == 0 {
		goto aI
	}
	en = cB
	eo = ej
	bC = cC
	bD = cD
	V = ek
	bE = cE
	G = cF
aJ:
	ia = m.G1
	if ia == 0 {
		goto aK
	}
	cG = en
	aO = eo
aL:
	ib = m.G1
	if ib == 0 {
		goto aM
	}
	er = cG
	es = bD
aN:
	aq = er
	et = aO
	cH = bC
	W = es
	bF = bE
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = m.G1
	if id == 0 {
		goto aP
	}
	bG = et
aQ:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(g == 6) != 0 {
		goto aR
	}
	i = bG
aS:
	ij = m.G1
	if ij != 0 {
		goto aT
	}
	bH = base.B2i32(i == 0)
aU:
	ik = m.G1
	if ik == 0 {
		goto aV
	}
	bI = bH
	bJ = bF
aW:
	io = m.G1
	if io == 0 {
		goto aX
	}
aY:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(g == 7) != 0 {
		goto aZ
	}
q:
	ir = m.G1
	if ir == 0 {
		goto a0
	}
	ex = bI
a1:
	bK = ex
	bL = bJ
a2:
	is = m.G1
	if is == 0 {
		goto a3
	}
	bM = aq
a4:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(g == 8) != 0 {
		goto a5
	}
	cN = bM
a6:
	i3 = m.G1
	if i3 == 0 {
		aV = cN
		aW = bK
		aX = bL
		goto r
	}
	ad = cN
a7:
	i4 = m.G1
	if i4 == 0 {
		goto a8
	}
	bO = bK
	ar = bL
a9:
	i6 = m.G1
	if i6 == 0 {
		goto ba
	}
	aQ = bO
bb:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(g == 9) != 0 {
		goto bc
	}
	cW = ad
bd:
	jS = m.G1
	if jS == 0 {
		aV = cW
		aW = aQ
		aX = ar
		goto r
	}
	bR = cW
	eN = aQ
be:
	jT = m.G1
	if jT == 0 {
		goto bf
	}
	eP = eN
	eQ = ar
bg:
	aV = bR
	aW = eP
	aX = eQ
r:
	jU = m.G1
	if jU == 0 {
		goto bh
	}
	cX = i
	cY = W
bi:
	jV = m.G1
	if jV == 0 {
		goto bj
	}
	cZ = aV
	eT = cX
	c0 = aW
	bU = cY
	aY = aX
bk:
	jW = m.G1
	if jW == 0 {
		goto bl
	}
	bV = cZ
	aZ = eT
bm:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(g == 10) != 0 {
		goto bn
	}
	z = bV
bo:
	j1 = m.G1
	if j1 != 0 {
		goto bp
	}
	bW = base.B2i32(z == 0)
bq:
	j2 = m.G1
	if j2 == 0 {
		goto br
	}
	bX = bW
	c2 = bU
bs:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(g == 11) != 0 {
		goto bt
	}
bu:
	bY = bX
	bZ = c2
s:
	j9 = m.G1
	if j9 == 0 {
		goto bv
	}
	b0 = aZ
	c3 = V
bw:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(g == 12) != 0 {
		goto bx
	}
	e0 = z
by:
	at = e0
	b2 = b0
	au = bY
	av = bZ
	H = c3
	aw = aY
	O = G
b:
	kK = m.G1
	if kK != 0 {
		goto bz
	}
	a2 = base.B2i32(ag == 0)
bA:
	kL = m.G1
	if kL == 0 {
		goto bB
	}
	e1 = a2
	e2 = aw
bC:
	a3 = at
	ae = e1
	e3 = au
	e4 = av
	ax = e2
	e5 = e
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = m.G1
	if kN == 0 {
		goto bE
	}
	ay = e3
	b3 = e4
	az = e5
bF:
	kO = m.G1
	if az != 0 {
		goto bG
	}
	e8 = 1
bH:
	if e8 != 0 {
		goto bI
	}
	Y = b3
bJ:
	kS = m.G1
	if kS == 0 {
		goto bK
	}
	b4 = a3
bL:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(g == 14) != 0 {
		goto bM
	}
	de = b4
bN:
	lt = m.G1
	if lt == 0 {
		cb = de
		dp = ay
		cc = az
		goto t
	}
	af = de
bO:
	lu = m.G1
	if lu == 0 {
		goto bP
	}
	df = ay
	a5 = az
bQ:
	lw = m.G1
	if lw == 0 {
		goto bR
	}
	a6 = df
bS:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(g == 15) != 0 {
		goto bT
	}
	do = af
bU:
	mo = m.G1
	if mo == 0 {
		cb = do
		dp = a6
		cc = a5
		goto t
	}
	b8 = do
	b9 = a6
bV:
	mp = m.G1
	if mp == 0 {
		goto bW
	}
	fr = b9
	fs = a5
bX:
	cb = b8
	dp = fr
	cc = fs
t:
	mq = m.G1
	if mq == 0 {
		goto bY
	}
	fw = ae
	fx = dp
	fy = ax
bZ:
	bb = cb
	bc = fw
	bd = fx
	be = Y
	bf = fy
	bg = cc
u:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(g == 16) != 0 {
		goto b0
	}
	R = bb
b1:
	mu = m.G1
	if mu == 0 {
		goto b2
	}
	cf = f
b3:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(g == 17) != 0 {
		goto b4
	}
	dq = c
b5:
	mA = m.G1
	mB = m.G1
	if mB != 0 {
		goto b6
	}
	fA = base.B2i32(R == 0)
b7:
	if fA != 0 {
		goto b8
	}
	fB = 1
b9:
	if fB != 0 {
		goto ca
	}
cb:
	mE = m.G1
	if mE == 0 {
		goto cc
	}
cd:
	m.StepsLeft = b
	return
G:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + -64
	fK = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(y)))
	fM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fQ = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fR = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fS = *(*int32)(unsafe.Add(a, uint32(y)+32))
	fT = *(*int32)(unsafe.Add(a, uint32(y)+36))
	fU = *(*int32)(unsafe.Add(a, uint32(y)+40))
	fV = *(*int32)(unsafe.Add(a, uint32(y)+44))
	fW = *(*int32)(unsafe.Add(a, uint32(y)+48))
	fX = *(*int32)(unsafe.Add(a, uint32(y)+52))
	fY = *(*int32)(unsafe.Add(a, uint32(y)+56))
	fZ = *(*int32)(unsafe.Add(a, uint32(y)+60))
	f0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = fL
	f = f0
	S = fM
	ag = fN
	aE = fO
	aa = fP
	du = fQ
	ah = fS
	ai = fR
	dv = fT
	aj = fU
	dw = fV
	cg = fW
	dx = fX
	dy = fY
	ak = fZ
	goto H
a:
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = x
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 4
	mK = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = am
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+60)) = w
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - -64
	m.StepsLeft = b
	return
I:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	g = f7
	goto J
K:
	dz = m.G0
	dA = dz + -64
	m.G0 = dA
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ga = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	al = dz
	B = dA
	e = ga
	am = f9
	aF = 0
	goto L
M:
	dC = 0
	m.StepsLeft = b - 1
	gc = Fn3278(m, am, aE, dC)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		k = c
		l = f
		n = aE
		o = aa
		p = al
		q = ah
		r = ai
		s = aj
		t = e
		u = cg
		v = aF
		w = ak
		x = dC
		goto a
	}
	d = gc
	goto N
O:
	bh = aE
	goto P
Q:
	dD = ge
	goto R
S:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(g == 1) != 0 {
		goto ce
	}
	dG = aF
cf:
	j = dG
	goto T
ce:
	dE = 0
	m.StepsLeft = b - 1
	gh = Fn3105(m, am, aa, dE, dE)
	a = m.M
	b = m.StepsLeft
	dF = 1
	gi = m.G1
	if gi == dF {
		k = c
		l = f
		n = bh
		o = aa
		p = al
		q = ah
		r = ai
		s = aj
		t = e
		u = d
		v = aF
		w = ak
		x = dF
		goto a
	}
	dG = gh
	goto cf
U:
	if d != 0 {
		goto cg
	}
	dJ = aa
ch:
	bi = base.B2i32(S == 0)
	bj = dJ
	goto V
cg:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	dH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(dH)+24))
	dI = gk - 1
	*(*int32)(unsafe.Add(a, uint32(dH)+24)) = dI
	dJ = dI
	goto ch
W:
	if bi != 0 {
		en = bi
		eo = bj
		bC = al
		bD = ah
		V = ai
		bE = aj
		G = ak
		goto aJ
	}
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(S)+50)))
	ch = gm
	goto X
Y:
	if ch != 0 {
		ci = 0
		dK = ci
		dL = ci
		dM = ci
		goto Z
	}
	cB = 0
	ej = bj
	cC = al
	cD = ah
	ek = ai
	cE = aj
	cF = ak
	goto aH
ab:
	gq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(T+gq))))
	gs = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = gs
	ao = gr
	goto ac
ad:
	m.StepsLeft = b - 1
	gu = Fn2302(m, bl, 52)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		k = c
		l = f
		n = an
		o = bl
		p = ao
		q = T
		r = cj
		s = ab
		t = e
		u = d
		v = j
		w = bk
		x = 2
		goto a
	}
	h = gu
	goto ae
af:
	bm = cj
	goto ag
ah:
	if bm != 0 {
		bq = ao
		br = bm
		aG = bk
		goto aq
	}
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(h))) = aB
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = dP
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aB
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	gy = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+34)) = uint16(gy)
	gz = 76
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(gz)
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	dQ = *(*int32)(unsafe.Add(a, uint32(gA)+140))
	bn = dQ
	bo = base.B2i32(dP < dQ)
	goto ai
aj:
	if bo != 0 {
		dR = bn
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = bn
	bp = B + 32
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2346(m, c, 25360698, bp)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		k = c
		l = f
		n = an
		o = h
		p = ao
		q = T
		r = bp
		s = ab
		t = e
		u = d
		v = j
		w = bo
		x = 3
		goto a
	}
	goto am
ao:
	dS = ao + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+32)) = uint16(dS)
	dT = dS
	goto ap
ar:
	if an != 0 {
		ac = an
		goto av
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = gG
	goto as
at:
	dU = 0
	gI = m.G1
	if gI == 2 {
		goto ci
	}
	bt = bs
	aH = h
	cl = dU
cj:
	gQ = m.G1
	if gQ == 2 {
		goto ck
	}
	cm = dU
cl:
	gX = m.G1
	dV = 0
	if base.B2i32(gX == dV)|base.B2i32(cm == dV) != 0 {
		goto cm
	}
	I = cl
cn:
	g0 = m.G1
	if g0 == 0 {
		goto co
	}
cp:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(cm == 1) != 0 {
		goto cq
	}
cr:
	g3 = m.G1
	if g3 == 0 {
		goto cs
	}
ct:
	g4 = m.G1
	if g4 == 0 {
		goto cu
	}
v:
	g5 = m.G1
	if g5 == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	hf = m.G1
	if hf == 1 {
		k = c
		l = f
		n = bs
		o = h
		p = bq
		q = T
		r = br
		s = ab
		t = e
		u = d
		v = j
		w = aG
		x = 4
		goto a
	}
	cp = co
	goto au
ci:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 12
	gM = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(ck)))
	gO = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	bt = gN
	aH = gP
	cl = gO
	goto cj
w:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = dY
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = bt
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = dX
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 12
	co = 0
	goto c
ck:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	cm = gW
	goto cl
cm:
	m.StepsLeft = b - 1
	gY = Fn2302(m, bt, 72)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		dX = cl
		dY = 0
		goto w
	}
	I = gY
	goto cn
co:
	if I != 0 {
		goto ct
	}
	if aH == 0 {
		goto v
	}
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn2275(m, bt, aH)
	a = m.M
	b = m.StepsLeft
	dW = 1
	g2 = m.G1
	if g2 == dW {
		dX = I
		dY = dW
		goto w
	}
	goto cr
cs:
	co = I
	goto c
cu:
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aH
	goto v
cv:
	co = I
	goto c
aw:
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	hi = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cq = dZ
	aI = base.B2i32(dZ < hi)
	goto ax
ay:
	if aI != 0 {
		bw = ac
		bx = cq
		goto aC
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = hk
	goto az
aA:
	cr = 0
	hm = m.G1
	if hm == 2 {
		goto cw
	}
	J = aJ
	C = ac
	aL = h
	d0 = cr
	fD = 0
cx:
	hv = m.G1
	if hv == 2 {
		goto cy
	}
	bu = cr
cz:
	hC = m.G1
	if hC == 0 {
		goto cA
	}
	U = d0
	d2 = cr
cB:
	hE = m.G1
	if hE == 0 {
		goto cC
	}
	dr = fD
cD:
	hI = m.G1
	d3 = 0
	if base.B2i32(hI == d3)|base.B2i32(bu == d3) != 0 {
		goto cE
	}
	ap = U
cF:
	hL = m.G1
	if ap != 0 {
		goto cG
	}
	d4 = 1
cH:
	if d4 == 0 {
		aM = ap
		goto cI
	}
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(bu == 1) != 0 {
		goto cJ
	}
cK:
	hO = m.G1
	hP = m.G1
	if hP != 0 {
		goto cL
	}
	bv = base.B2i32(aL == 0)
cM:
	if bv != 0 {
		goto cN
	}
	d6 = 1
cO:
	if d6 != 0 {
		goto cP
	}
cQ:
	hS = m.G1
	if hS == 0 {
		goto cR
	}
	cs = bv
	ct = ap
x:
	hT = m.G1
	if hT != 0 {
		goto cS
	}
	d7 = cs
cT:
	aM = d7
cI:
	hU = m.G1
	if hU == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h4 = m.G1
	if h4 == 1 {
		k = c
		l = f
		n = ac
		o = h
		p = aJ
		q = T
		r = aI
		s = ab
		t = e
		u = d
		v = j
		w = aG
		x = 5
		goto a
	}
	cz = cy
	goto aB
cw:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 24
	hq = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(aK)))
	hs = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	mO = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	J = hr
	C = hu
	aL = hs
	d0 = ht
	fD = mO
	goto cx
e:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = cx
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = J
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = cw
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = dr
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 24
	cy = 0
	goto d
cy:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	bu = hB
	goto cz
cA:
	d1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d1 << 1
	hD = *(*int32)(unsafe.Add(a, uint32(J)+380))
	U = d1<<5 | 8
	d2 = base.B2i32(uint32(hD) <= uint32(C))
	goto cB
cC:
	if d2 != 0 {
		goto f
	}
	hF = *(*int32)(unsafe.Add(a, uint32(J)+372))
	if uint32(hF) <= uint32(C) {
		goto cV
	}
	hG = *(*int32)(unsafe.Add(a, uint32(J)+376))
	if uint32(C) < uint32(hG) {
		goto f
	}
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(J)+334)))
	if uint32(U) <= uint32(hH) {
		cs = C
		ct = U
		goto x
	}
f:
	dr = base.I64_extend_i32_u(U)
	goto cD
cV:
	if 129 <= uint32(U) {
		goto f
	}
	cs = C
	ct = U
	goto x
cE:
	m.StepsLeft = b - 1
	hJ = Fn2303(m, J, C, dr)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		cv = C
		cw = U
		cx = 0
		goto e
	}
	ap = hJ
	goto cF
cG:
	d4 = hL
	goto cH
cJ:
	m.StepsLeft = b - 1
	Fn2523(m, J, C)
	a = m.M
	b = m.StepsLeft
	d5 = 1
	hN = m.G1
	if hN == d5 {
		cv = C
		cw = ap
		cx = d5
		goto e
	}
	goto cK
cL:
	bv = C
	goto cM
cN:
	d6 = hO
	goto cO
cP:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(bu == 2) != 0 {
		goto cW
	}
cX:
	goto cQ
cW:
	m.StepsLeft = b - 1
	Fn2275(m, J, aL)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		cv = bv
		cw = ap
		cx = 2
		goto e
	}
	goto cX
cR:
	cy = 0
	goto d
cS:
	d7 = ct
	goto cT
cU:
	d8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8 + 1
	cu = aM + d8<<4
	*(*int32)(unsafe.Add(a, uint32(cu+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(cu+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(cu+8))) = aL
	cy = aM
	goto d
aD:
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx + 1
	cA = bx<<4 + bw
	*(*int32)(unsafe.Add(a, uint32(cA+20))) = 0
	d9 = cA + 12
	*(*int64)(unsafe.Add(a, uint32(d9))) = 0
	ea = cA + 8
	*(*int32)(unsafe.Add(a, uint32(ea))) = h
	eb = ea
	ec = d9
	goto aE
aF:
	ed = T + 2
	bB = ab + 1
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(S)+50)))
	ef = base.B2i32(uint32(bB) < uint32(ee))
	if uint32(bB) < uint32(ee) {
		an = by
		dN = ef
		dO = bz
		T = ed
		cj = bA
		ab = bB
		bk = aG
		goto aa
	}
	eg = ef
	eh = ed
	ei = bB
	goto aG
aI:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	h9 = base.B2i32(el == 1)
	if el == 1 {
		goto cY
	}
	em = 13
cZ:
	at = cB
	b2 = h9
	au = cC
	av = cD
	H = em
	aw = cE
	O = cF
	goto b
cY:
	em = 12
	goto cZ
aK:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	cG = ep
	aO = base.B2i32(ep != 2)
	goto aL
aM:
	if aO != 0 {
		cZ = cG
		eT = aO
		c0 = bC
		bU = bD
		aY = bE
		goto bk
	}
	ic = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	if !(ic <= 0) {
		eq = 0
		er = eq
		es = eq
		goto aN
	}
	at = 0
	b2 = aO
	au = bC
	av = bD
	H = 12
	aw = bE
	O = G
	goto b
aP:
	ie = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = ie
	goto aQ
aR:
	m.StepsLeft = b - 1
	ih = Fn2302(m, bG, 52)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		k = c
		l = f
		n = aq
		o = bG
		p = cH
		q = W
		r = V
		s = bF
		t = e
		u = d
		v = j
		w = G
		x = 6
		goto a
	}
	i = ih
	goto aS
aT:
	bH = cH
	goto aU
aV:
	if bH != 0 {
		bK = bH
		bL = bF
		goto a2
	}
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aC
	*(*int64)(unsafe.Add(a, uint32(i))) = aC
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = eu
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = aC
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 1
	il = 65535
	*(*uint16)(unsafe.Add(a, uint32(i)+34)) = uint16(il)
	im = 76
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(im)
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	ev = *(*int32)(unsafe.Add(a, uint32(in)+140))
	bI = base.B2i32(eu < ev)
	bJ = ev
	goto aW
aX:
	if bI != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2346(m, c, 25360698, B)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		k = c
		l = f
		n = aq
		o = i
		p = bI
		q = W
		r = V
		s = bJ
		t = e
		u = d
		v = j
		w = G
		x = 7
		goto a
	}
	goto q
a0:
	ew = W + 1
	*(*uint16)(unsafe.Add(a, uint32(i)+32)) = uint16(ew)
	ex = ew
	goto a1
a3:
	if aq != 0 {
		ad = aq
		goto a7
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = it
	goto a4
a5:
	ey = 0
	iv = m.G1
	if iv == 2 {
		goto c0
	}
	bN = bM
	aP = i
	cJ = ey
c1:
	iD = m.G1
	if iD == 2 {
		goto c2
	}
	cK = ey
c3:
	iK = m.G1
	ez = 0
	if base.B2i32(iK == ez)|base.B2i32(cK == ez) != 0 {
		goto c4
	}
	K = cJ
c5:
	iN = m.G1
	if iN == 0 {
		goto c6
	}
c7:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(cK == 1) != 0 {
		goto c8
	}
c9:
	iQ = m.G1
	if iQ == 0 {
		goto da
	}
db:
	iR = m.G1
	if iR == 0 {
		goto dc
	}
y:
	iS = m.G1
	if iS == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i2 = m.G1
	if i2 == 1 {
		k = c
		l = f
		n = bM
		o = i
		p = bK
		q = W
		r = V
		s = bL
		t = e
		u = d
		v = j
		w = G
		x = 8
		goto a
	}
	cN = cM
	goto a6
c0:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 12
	iz = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(cI)))
	iB = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	bN = iA
	aP = iC
	cJ = iB
	goto c1
z:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = eC
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = bN
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = eB
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 12
	cM = 0
	goto g
c2:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 4
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	cK = iJ
	goto c3
c4:
	m.StepsLeft = b - 1
	iL = Fn2302(m, bN, 72)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		eB = cJ
		eC = 0
		goto z
	}
	K = iL
	goto c5
c6:
	if K != 0 {
		goto db
	}
	if aP == 0 {
		goto y
	}
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn2275(m, bN, aP)
	a = m.M
	b = m.StepsLeft
	eA = 1
	iP = m.G1
	if iP == eA {
		eB = K
		eC = eA
		goto z
	}
	goto c9
da:
	cM = K
	goto g
dc:
	*(*int64)(unsafe.Add(a, uint32(K)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aP
	goto y
dd:
	cM = K
	goto g
a8:
	eD = *(*int32)(unsafe.Add(a, uint32(ad)))
	i5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bO = base.B2i32(eD < i5)
	ar = eD
	goto a9
ba:
	if bO != 0 {
		bR = ad
		eN = bO
		goto be
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = i7
	goto bb
bc:
	cO = 0
	i9 = m.G1
	if i9 == 2 {
		goto de
	}
	L = aQ
	D = ad
	aS = i
	eE = cO
	fE = 0
df:
	ji = m.G1
	if ji == 2 {
		goto dg
	}
	bP = cO
dh:
	jp = m.G1
	if jp == 0 {
		goto di
	}
	X = eE
	eG = cO
dj:
	jr = m.G1
	if jr == 0 {
		goto dk
	}
	ds = fE
dl:
	jv = m.G1
	eH = 0
	if base.B2i32(jv == eH)|base.B2i32(bP == eH) != 0 {
		goto dm
	}
	as = X
dn:
	jy = m.G1
	if as != 0 {
		goto do
	}
	eI = 1
dp:
	if eI == 0 {
		aT = as
		goto dq
	}
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(bP == 1) != 0 {
		goto dr
	}
ds:
	jB = m.G1
	jC = m.G1
	if jC != 0 {
		goto dt
	}
	bQ = base.B2i32(aS == 0)
du:
	if bQ != 0 {
		goto dv
	}
	eK = 1
dw:
	if eK != 0 {
		goto dx
	}
dy:
	jF = m.G1
	if jF == 0 {
		goto dz
	}
	cP = bQ
	cQ = as
A:
	jG = m.G1
	if jG != 0 {
		goto dA
	}
	eL = cP
dB:
	aT = eL
dq:
	jH = m.G1
	if jH == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	jR = m.G1
	if jR == 1 {
		k = c
		l = f
		n = ad
		o = i
		p = aQ
		q = W
		r = V
		s = ar
		t = e
		u = d
		v = j
		w = G
		x = 9
		goto a
	}
	cW = cV
	goto bd
de:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 24
	jd = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = *(*int32)(unsafe.Add(a, uint32(aR)))
	jf = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	mP = *(*int64)(unsafe.Add(a, uint32(aR)+16))
	jh = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	L = je
	D = jh
	aS = jf
	eE = jg
	fE = mP
	goto df
i:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = cU
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = L
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = cT
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = ds
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 24
	cV = 0
	goto h
dg:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	bP = jo
	goto dh
di:
	eF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = eF << 1
	jq = *(*int32)(unsafe.Add(a, uint32(L)+380))
	X = eF<<5 | 8
	eG = base.B2i32(uint32(jq) <= uint32(D))
	goto dj
dk:
	if eG != 0 {
		goto j
	}
	js = *(*int32)(unsafe.Add(a, uint32(L)+372))
	if uint32(js) <= uint32(D) {
		goto dD
	}
	jt = *(*int32)(unsafe.Add(a, uint32(L)+376))
	if uint32(D) < uint32(jt) {
		goto j
	}
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(L)+334)))
	if uint32(X) <= uint32(ju) {
		cP = D
		cQ = X
		goto A
	}
j:
	ds = base.I64_extend_i32_u(X)
	goto dl
dD:
	if 129 <= uint32(X) {
		goto j
	}
	cP = D
	cQ = X
	goto A
dm:
	m.StepsLeft = b - 1
	jw = Fn2303(m, L, D, ds)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		cS = D
		cT = X
		cU = 0
		goto i
	}
	as = jw
	goto dn
do:
	eI = jy
	goto dp
dr:
	m.StepsLeft = b - 1
	Fn2523(m, L, D)
	a = m.M
	b = m.StepsLeft
	eJ = 1
	jA = m.G1
	if jA == eJ {
		cS = D
		cT = as
		cU = eJ
		goto i
	}
	goto ds
dt:
	bQ = D
	goto du
dv:
	eK = jB
	goto dw
dx:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(bP == 2) != 0 {
		goto dE
	}
dF:
	goto dy
dE:
	m.StepsLeft = b - 1
	Fn2275(m, L, aS)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		cS = bQ
		cT = as
		cU = 2
		goto i
	}
	goto dF
dz:
	cV = 0
	goto h
dA:
	eL = cQ
	goto dB
dC:
	eM = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = eM + 1
	cR = aT + eM<<4
	*(*int32)(unsafe.Add(a, uint32(cR+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(cR+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(cR+8))) = aS
	cV = aT
	goto h
bf:
	*(*int32)(unsafe.Add(a, uint32(bR))) = ar + 1
	bS = ar<<4 + bR
	*(*int32)(unsafe.Add(a, uint32(bS+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(bS+12))) = 0
	eO = bS + 8
	*(*int32)(unsafe.Add(a, uint32(eO))) = i
	eP = eO
	eQ = bS
	goto bg
bh:
	bT = W + 1
	eR = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	eS = base.B2i32(bT < eR)
	if bT < eR {
		aq = aV
		et = eS
		cH = aW
		W = bT
		bF = aX
		goto aO
	}
	cX = eS
	cY = bT
	goto bi
bj:
	at = aV
	b2 = cX
	au = aW
	av = cY
	H = 12
	aw = aX
	O = G
	goto b
bl:
	jX = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = jX
	aZ = base.B2i32(cZ == 1)
	goto bm
bn:
	m.StepsLeft = b - 1
	jZ = Fn2302(m, bV, 52)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		k = c
		l = f
		n = bV
		o = aZ
		p = c0
		q = bU
		r = V
		s = aY
		t = e
		u = d
		v = j
		w = G
		x = 10
		goto a
	}
	z = jZ
	goto bo
bp:
	bW = c0
	goto bq
br:
	if bW != 0 {
		bY = bW
		bZ = bU
		goto s
	}
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = aD
	*(*int64)(unsafe.Add(a, uint32(z))) = aD
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = c1
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = aD
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 1
	j3 = 65535
	*(*uint16)(unsafe.Add(a, uint32(z)+34)) = uint16(j3)
	j4 = 76
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(j4)
	j5 = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j5)+140))
	j6 = base.B2i32(c1 < a0)
	if c1 < a0 {
		bY = j6
		bZ = a0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = a0
	bX = B + 16
	c2 = a0
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn2346(m, c, 25360698, bX)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		k = c
		l = f
		n = z
		o = aZ
		p = bX
		q = c2
		r = V
		s = aY
		t = e
		u = d
		v = j
		w = G
		x = 11
		goto a
	}
	goto bu
bv:
	if aZ != 0 {
		goto dG
	}
	eU = 13
dH:
	ka = *(*int32)(unsafe.Add(a, uint32(c)))
	b0 = ka
	c3 = eU
	goto bw
dG:
	eU = 12
	goto dH
bx:
	eV = 0
	kc = m.G1
	if kc == 2 {
		goto dI
	}
	b1 = b0
	a1 = z
	c5 = eV
dJ:
	kk = m.G1
	if kk == 2 {
		goto dK
	}
	c6 = eV
dL:
	kr = m.G1
	eW = 0
	if base.B2i32(kr == eW)|base.B2i32(c6 == eW) != 0 {
		goto dM
	}
	N = c5
dN:
	ku = m.G1
	if ku == 0 {
		goto dO
	}
dP:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(c6 == 1) != 0 {
		goto dQ
	}
dR:
	kx = m.G1
	if kx == 0 {
		goto dS
	}
dT:
	ky = m.G1
	if ky == 0 {
		goto dU
	}
B:
	kz = m.G1
	if kz == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kJ = m.G1
	if kJ == 1 {
		k = c
		l = f
		n = z
		o = b0
		p = bY
		q = bZ
		r = c3
		s = aY
		t = e
		u = d
		v = j
		w = G
		x = 12
		goto a
	}
	e0 = c8
	goto by
dI:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 12
	kg = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(c4)))
	ki = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	b1 = kh
	a1 = kj
	c5 = ki
	goto dJ
C:
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = eZ
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 4
	kF = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = b1
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = eY
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 12
	c8 = 0
	goto k
dK:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	c6 = kq
	goto dL
dM:
	m.StepsLeft = b - 1
	ks = Fn2302(m, b1, 72)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		eY = c5
		eZ = 0
		goto C
	}
	N = ks
	goto dN
dO:
	if N != 0 {
		goto dT
	}
	if a1 == 0 {
		goto B
	}
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn2275(m, b1, a1)
	a = m.M
	b = m.StepsLeft
	eX = 1
	kw = m.G1
	if kw == eX {
		eY = N
		eZ = eX
		goto C
	}
	goto dR
dS:
	c8 = N
	goto k
dU:
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(N))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a1
	goto B
dV:
	c8 = N
	goto k
bz:
	a2 = b2
	goto bA
bB:
	if a2 != 0 {
		bb = at
		bc = a2
		bd = au
		be = av
		bf = aw
		bg = e
		goto u
	}
	kM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if kM <= 0 {
		bb = at
		bc = a2
		bd = au
		be = av
		bf = aw
		bg = e
		goto u
	}
	e1 = ag + 8
	e2 = 0
	goto bC
bE:
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	e7 = 0
	ay = e6
	b3 = e7
	az = base.B2i32(e6 == e7)
	goto bF
bG:
	e8 = kO
	goto bH
bI:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(g == 13) != 0 {
		goto dW
	}
	fa = b3
dX:
	Y = fa
	goto bJ
dW:
	e9 = 0
	m.StepsLeft = b - 1
	kQ = Fn3105(m, am, ay, e9, e9)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		k = c
		l = f
		n = a3
		o = ae
		p = ay
		q = b3
		r = H
		s = ax
		t = az
		u = d
		v = j
		w = O
		x = 13
		goto a
	}
	fa = kQ
	goto dX
bK:
	if a3 != 0 {
		af = a3
		goto bO
	}
	kT = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = kT
	goto bL
bM:
	fb = 0
	kV = m.G1
	if kV == 2 {
		goto dY
	}
	b5 = b4
	a4 = Y
	da = fb
dZ:
	k3 = m.G1
	if k3 == 2 {
		goto d0
	}
	db = fb
d1:
	la = m.G1
	fc = 0
	if base.B2i32(la == fc)|base.B2i32(db == fc) != 0 {
		goto d2
	}
	P = da
d3:
	ld = m.G1
	if ld == 0 {
		goto d4
	}
d5:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(db == 1) != 0 {
		goto d6
	}
d7:
	lg = m.G1
	if lg == 0 {
		goto d8
	}
d9:
	lh = m.G1
	if lh == 0 {
		goto ea
	}
D:
	li = m.G1
	if li == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ls = m.G1
	if ls == 1 {
		k = c
		l = f
		n = b4
		o = ae
		p = ay
		q = Y
		r = H
		s = ax
		t = az
		u = d
		v = j
		w = O
		x = 14
		goto a
	}
	de = dd
	goto bN
dY:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 12
	kZ = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k0 = *(*int32)(unsafe.Add(a, uint32(c9)))
	k1 = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	k2 = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	b5 = k0
	a4 = k2
	da = k1
	goto dZ
E:
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = ff
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 4
	lo = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = b5
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = fe
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + 12
	dd = 0
	goto l
d0:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	db = k9
	goto d1
d2:
	m.StepsLeft = b - 1
	lb = Fn2302(m, b5, 72)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		fe = da
		ff = 0
		goto E
	}
	P = lb
	goto d3
d4:
	if P != 0 {
		goto d9
	}
	if a4 == 0 {
		goto D
	}
	goto d5
d6:
	m.StepsLeft = b - 1
	Fn2275(m, b5, a4)
	a = m.M
	b = m.StepsLeft
	fd = 1
	lf = m.G1
	if lf == fd {
		fe = P
		ff = fd
		goto E
	}
	goto d7
d8:
	dd = P
	goto l
ea:
	*(*int64)(unsafe.Add(a, uint32(P)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = a4
	goto D
eb:
	dd = P
	goto l
bP:
	fg = *(*int32)(unsafe.Add(a, uint32(af)))
	lv = *(*int32)(unsafe.Add(a, uint32(af)+4))
	df = fg
	a5 = base.B2i32(fg < lv)
	goto bQ
bR:
	if a5 != 0 {
		b8 = af
		b9 = df
		goto bV
	}
	lx = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = lx
	goto bS
bT:
	dg = 0
	lz = m.G1
	if lz == 2 {
		goto ec
	}
	Q = a6
	E = af
	a8 = Y
	fh = dg
	fF = 0
ed:
	lI = m.G1
	if lI == 2 {
		goto ee
	}
	b6 = dg
ef:
	lP = m.G1
	if lP == 0 {
		goto eg
	}
	Z = fh
	fj = dg
eh:
	lR = m.G1
	if lR == 0 {
		goto ei
	}
	dt = fF
ej:
	lV = m.G1
	fk = 0
	if base.B2i32(lV == fk)|base.B2i32(b6 == fk) != 0 {
		goto ek
	}
	aA = Z
el:
	lY = m.G1
	if aA != 0 {
		goto em
	}
	fl = 1
en:
	if fl == 0 {
		a9 = aA
		goto eo
	}
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(b6 == 1) != 0 {
		goto ep
	}
eq:
	l7 = m.G1
	l8 = m.G1
	if l8 != 0 {
		goto er
	}
	b7 = base.B2i32(a8 == 0)
es:
	if b7 != 0 {
		goto et
	}
	fn = 1
eu:
	if fn != 0 {
		goto ev
	}
ew:
	mb = m.G1
	if mb == 0 {
		goto ex
	}
	dh = b7
	di = aA
F:
	mc = m.G1
	if mc != 0 {
		goto ey
	}
	fo = dh
ez:
	a9 = fo
eo:
	md = m.G1
	if md == 0 {
		goto eA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	mn = m.G1
	if mn == 1 {
		k = c
		l = f
		n = af
		o = ae
		p = a6
		q = Y
		r = H
		s = ax
		t = a5
		u = d
		v = j
		w = O
		x = 15
		goto a
	}
	do = dn
	goto bU
ec:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 24
	lD = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(lD)))
	lE = *(*int32)(unsafe.Add(a, uint32(a7)))
	lF = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	lG = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	mQ = *(*int64)(unsafe.Add(a, uint32(a7)+16))
	lH = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Q = lE
	E = lH
	a8 = lF
	fh = lG
	fF = mQ
	goto ed
n:
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = dm
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 4
	mj = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Q
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = dl
	*(*int64)(unsafe.Add(a, uint32(ba)+16)) = dt
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 24
	dn = 0
	goto m
ee:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 4
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	b6 = lO
	goto ef
eg:
	fi = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = fi << 1
	lQ = *(*int32)(unsafe.Add(a, uint32(Q)+380))
	Z = fi<<5 | 8
	fj = base.B2i32(uint32(lQ) <= uint32(E))
	goto eh
ei:
	if fj != 0 {
		goto o
	}
	lS = *(*int32)(unsafe.Add(a, uint32(Q)+372))
	if uint32(lS) <= uint32(E) {
		goto eB
	}
	lT = *(*int32)(unsafe.Add(a, uint32(Q)+376))
	if uint32(E) < uint32(lT) {
		goto o
	}
	lU = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+334)))
	if uint32(Z) <= uint32(lU) {
		dh = E
		di = Z
		goto F
	}
o:
	dt = base.I64_extend_i32_u(Z)
	goto ej
eB:
	if 129 <= uint32(Z) {
		goto o
	}
	dh = E
	di = Z
	goto F
ek:
	m.StepsLeft = b - 1
	lW = Fn2303(m, Q, E, dt)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		dk = E
		dl = Z
		dm = 0
		goto n
	}
	aA = lW
	goto el
em:
	fl = lY
	goto en
ep:
	m.StepsLeft = b - 1
	Fn2523(m, Q, E)
	a = m.M
	b = m.StepsLeft
	fm = 1
	l6 = m.G1
	if l6 == fm {
		dk = E
		dl = aA
		dm = fm
		goto n
	}
	goto eq
er:
	b7 = E
	goto es
et:
	fn = l7
	goto eu
ev:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(b6 == 2) != 0 {
		goto eC
	}
eD:
	goto ew
eC:
	m.StepsLeft = b - 1
	Fn2275(m, Q, a8)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		dk = b7
		dl = aA
		dm = 2
		goto n
	}
	goto eD
ex:
	dn = 0
	goto m
ey:
	fo = di
	goto ez
eA:
	fp = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = fp + 1
	dj = a9 + fp<<4
	*(*int32)(unsafe.Add(a, uint32(dj+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(dj+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(dj+8))) = a8
	dn = a9
	goto m
bW:
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9 + 1
	ca = b9<<4 + b8
	*(*int32)(unsafe.Add(a, uint32(ca+20))) = 0
	fq = ca + 12
	*(*int64)(unsafe.Add(a, uint32(fq))) = 0
	*(*int32)(unsafe.Add(a, uint32(ca+8))) = Y
	fr = ca
	fs = fq
	goto bX
bY:
	ft = ae + 16
	cd = ax + 1
	fu = *(*int32)(unsafe.Add(a, uint32(ag)))
	fv = base.B2i32(cd < fu)
	if cd < fu {
		a3 = cb
		ae = ft
		e3 = fv
		e4 = Y
		ax = cd
		e5 = cc
		goto bD
	}
	fw = ft
	fx = fv
	fy = cd
	goto bZ
b0:
	ce = 0
	m.StepsLeft = b - 1
	ms = Fn3008(m, c, bb, d, j, ce, ce, ce, 276955136, ce)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		k = c
		l = f
		n = bb
		o = bc
		p = bd
		q = be
		r = H
		s = bf
		t = bg
		u = d
		v = j
		w = O
		x = 16
		goto a
	}
	R = ms
	goto b1
b2:
	if R != 0 {
		goto eE
	}
eF:
	*(*int64)(unsafe.Add(a, uint32(B)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = f
	*(*uint8)(unsafe.Add(a, uint32(B)+36)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = 0
	if S != 0 {
		goto eG
	}
	fz = -1
eH:
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = fz
	cf = B + 36
	goto b3
eE:
	mv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = mv | 134217728
	goto eF
eG:
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(S)+50)))
	fz = mw
	goto eH
b4:
	m.StepsLeft = b - 1
	my = Fn3004(m, c, R, cf)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		k = c
		l = cf
		n = R
		o = bc
		p = bd
		q = be
		r = H
		s = bf
		t = bg
		u = d
		v = j
		w = O
		x = 17
		goto a
	}
	dq = my
	goto b5
b6:
	fA = dq
	goto b7
b8:
	fB = mA
	goto b9
ca:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(g == 18) != 0 {
		goto eI
	}
eJ:
	goto cb
eI:
	fC = 1
	m.StepsLeft = b - 1
	Fn2867(m, am, R, fC)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == fC {
		k = dq
		l = cf
		n = R
		o = bc
		p = bd
		q = be
		r = H
		s = bf
		t = bg
		u = d
		v = j
		w = O
		x = 18
		goto a
	}
	goto eJ
cc:
	m.G0 = B - -64
	goto cd
}
func Fn3393(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, fw, fx, fy, fz, fA, c, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, aA, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, fY, fZ, f0, f1, f2, f3, f4, dI, f5, f6, z int32
	var f7, cI, f8, f9, ga, dJ, gb, dK, gc, aV, aW, t, aX, cJ, cK, cL int32
	var dL, gd, dM, ge, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, A, d0, cM, n, d1, X, Y, U, Z, B, aB, aa, ab, ac, ad int32
	var P, ae, af, ag, ah, ai, aj, ak, al, gf, gg, cN, gh, cO, d2, d3 int32
	var gi, d4, gj, d5, gk, aY, aZ, a0, gl, d6, d7, d8, d9, ea, C, eb int32
	var D, d, aC, Q, E, F, am, G, h, g, o, R, H, p, I, q int32
	var r, J, u, K, v, L, gm, gn, cP, gp, gq, ec, gr, ed, gs, gt int32
	var ee, gu, gv, gw, a1, gx, aD, gy, ef, gz, gA, cQ, gB, eg, cR, gC int32
	var a2, gD, gE, eh, gF, ei, cS, aE, gG, a3, gH, gI, gJ, ej, cT, aF int32
	var gK, aG, cU, a4, ek, aH, el, em, cV, cW, w, cX, x, cY, y, gL int32
	var gM, S, j, k, cZ, gN, c0, gO, an, N, aI, ao, aJ, c1, c2, en int32
	var gP, c3, eo, ep, eq, er, O, c4, c5, gQ, gR, a5, c6, es, c7, gS int32
	var c8, et, c9, da, db, gT, dc, eu, ev, ew, gU, a6, ex, ey, ez, a7 int32
	var a8, eA, eB, eC, gV, dd, eD, de, a9, eE, eF, gW, eG, eH, eI, eJ int32
	var aK, eK, eL, aL, T, aM, eM, df, gX, eN, eO, dg, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, fc, fd, ba, dh, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, ap, gY, bw, fe int32
	var ff, fg, aN, di, aO, bx, aq, aP, by, i, ar, aQ, bz, bA, bB, bC int32
	var bD, bE, as, bF, bG, bH, bI, aR, bJ, bK, gZ, fh, g0, fi, fj, g1 int32
	var dj, fk, fl, aS, at, au, dk, fm, g2, g3, g4, fn, aT, g5, g6, g7 int32
	var aU, g8, fo, fp, bL, bM, bN, bO, g9, fq, bP, bQ, av, V, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, aw, b5, b6, b7 int32
	var b8, ha, dl, hb, b9, ca, hc, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, hd int32
	var he, hf, hg, hh, hi, e, hj, hk, hl int32
	var hm, hn, fr, fs, W, ax, ay, ho, hp, hq, hr, hs, l, s, ht, hu int64
	var az, hv, cz, ft, fu, cA, cB, cC, cD, fv, hw, cE, cF, cG, cH int64
	_, _ = gS, gT
	f = 0
	fw = m.G1
	if fw == 2 {
		goto l
	}
	aA = l0
	fr = l1
	fs = l2
	dm = f
	dn = f
	do = f
	dp = f
	dq = f
	dr = f
	ds = f
	dt = f
	du = f
	dv = f
	dw = f
	dx = f
	dy = f
	dz = f
	dA = f
	dB = f
	dC = f
	dD = f
	dE = f
	dF = f
	dG = f
	dH = f
m:
	fY = m.G1
	if fY == 2 {
		goto n
	}
	dI = f
o:
	f5 = m.G1
	if f5 == 0 {
		goto p
	}
	aV = dm
	aW = dn
	t = do
	aX = dp
	cJ = dq
	cK = ds
	cL = du
	dL = dx
q:
	gd = m.G1
	if gd == 0 {
		goto r
	}
	dO = aV
	dP = cJ
	dQ = dt
	dR = dw
	dS = dz
	dT = dA
	dU = dB
	dV = dC
	dW = dD
	dX = dE
	dY = dF
	dZ = dG
s:
	A = aA
	ax = fr
	ay = fs
	d0 = dO
	cM = aW
	n = t
	d1 = aX
	X = dP
	Y = dr
	U = cK
	Z = dQ
	B = cL
	aB = dv
	aa = dR
	ab = dL
	ac = dy
	ad = dI
	P = dS
	ae = dT
	af = dU
	ag = dV
	ah = dW
	ai = dX
	aj = dY
	ak = dZ
	al = dH
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = m.G1
	if gf == 0 {
		goto u
	}
	cN = d0
v:
	gh = m.G1
	if gh == 0 {
		goto w
	}
	aY = cN
	aZ = cM
	a0 = aB
x:
	gl = m.G1
	if gl == 0 {
		goto y
	}
	d7 = aY
	d8 = d1
	d9 = ac
	ea = al
z:
	C = A
	l = ax
	s = ay
	eb = d7
	D = aZ
	d = n
	aC = d8
	Q = X
	E = Y
	F = U
	am = Z
	G = B
	h = a0
	g = aa
	o = ab
	R = d9
	H = ad
	p = P
	I = ae
	q = af
	r = ag
	J = ah
	u = ai
	K = aj
	v = ak
	L = ea
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = m.G1
	if gm == 0 {
		goto B
	}
	cP = eb
C:
	gp = m.G1
	if gp == 0 {
		goto D
	}
	a1 = cP
E:
	gx = m.G1
	if gx == 0 {
		goto F
	}
	aD = a1
G:
	gy = m.G1
	ef = 0
	if base.B2i32(gy == ef)|base.B2i32(H == ef) != 0 {
		goto H
	}
	cQ = aC
I:
	gB = m.G1
	if gB == 0 {
		cS = aD
		aE = cQ
		goto J
	}
	eg = aD
	cR = cQ
K:
	gC = m.G1
	if gC != 0 {
		goto L
	}
	a2 = d + 168
M:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(H == 1) != 0 {
		goto N
	}
	ei = cR
O:
	cS = a2
	aE = ei
J:
	gG = m.G1
	if gG == 0 {
		goto P
	}
	a3 = cS
Q:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(H == 2) != 0 {
		goto R
	}
	ej = aE
S:
	cT = a3
	aF = ej
T:
	gK = m.G1
	if gK == 0 {
		goto U
	}
	eQ = C
	ft = l
	fu = s
	eR = cT
	eS = D
	eT = d
	eU = aF
	eV = Q
	eW = E
	eX = F
	eY = am
	eZ = G
	e0 = h
	e1 = g
	e2 = o
	e3 = R
	e4 = H
	e5 = p
	e6 = I
	e7 = q
	e8 = r
	e9 = J
	fa = u
	fb = K
	fc = v
	fd = L
V:
	ba = eQ
	cA = ft
	cB = fu
	dh = eR
	bb = eS
	bc = eT
	bd = eU
	be = eV
	bf = eW
	bg = eX
	bh = eY
	bi = eZ
	bj = e0
	bk = e1
	bl = e2
	bm = e3
	bn = e4
	bo = e5
	bp = e6
	bq = e7
	br = e8
	bs = e9
	bt = fa
	bu = fb
	bv = fc
	ap = fd
h:
	gY = m.G1
	if gY == 0 {
		goto W
	}
	ff = dh
	fg = bj
X:
	aN = ba
	cC = cA
	cD = cB
	di = ff
	aO = bb
	bx = bc
	aq = bd
	aP = be
	by = bf
	i = bg
	ar = bh
	aQ = bi
	bz = fg
	bA = bk
	bB = bl
	bC = bm
	bD = bn
	bE = bo
	as = bp
	bF = bq
	bG = br
	bH = bs
	bI = bt
	aR = bu
	bJ = bv
	bK = ap
i:
	gZ = m.G1
	if gZ == 0 {
		goto Y
	}
	fj = di
Z:
	g1 = m.G1
	if g1 == 0 {
		goto aa
	}
	fk = fj
	fl = aO
	aS = by
ab:
	at = fk
	au = fl
	dk = aq
	fm = aP
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = m.G1
	if g2 == 0 {
		goto ad
	}
	aT = fm
ae:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(bD == 3) != 0 {
		goto af
	}
	aU = dk
ag:
	g8 = m.G1
	if g8 == 0 {
		goto ah
	}
	fp = au
ai:
	bL = fp
	bM = aU
	bN = aT
	bO = aS
e:
	g9 = m.G1
	if g9 != 0 {
		goto aj
	}
	fq = ar
ak:
	bP = aN
	cE = cC
	cF = cD
	bQ = bL
	av = bx
	V = bM
	bR = fq
	bS = bO
	bT = i
	bU = ar
	bV = aQ
	bW = bz
	bX = bA
	bY = bB
	bZ = bC
	b0 = bD
	b1 = bE
	b2 = as
	b3 = bF
	b4 = bG
	aw = bH
	b5 = bI
	b6 = aR
	b7 = bJ
	b8 = bK
f:
	ha = m.G1
	if ha == 0 {
		goto al
	}
am:
	b9 = av
	ca = V
g:
	hc = m.G1
	if hc == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 108
	fA = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	hm = *(*int64)(unsafe.Add(a, uint32(c)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+72))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+96))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+100))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hn = *(*int64)(unsafe.Add(a, uint32(c)+4))
	aA = fB
	fr = hn
	fs = hm
	dm = fC
	dn = fD
	do = fE
	dp = fG
	dq = fF
	dr = fH
	ds = fI
	dt = fJ
	du = fK
	dv = fL
	dw = fM
	dx = fN
	dy = fO
	dz = fP
	dA = fQ
	dB = fR
	dC = fS
	dD = fT
	dE = fU
	dF = fV
	dG = fW
	dH = fX
	goto m
c:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = cy
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = cG
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cc
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cd
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ce
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cg
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cf
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ch
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ci
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cj
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ck
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = cl
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = cm
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cn
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = co
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = cp
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = cq
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = cr
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cs
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = ct
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = cu
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = cv
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = cw
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = cx
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 108
	m.StepsLeft = b
	return 0
n:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	dI = f4
	goto o
p:
	f6 = m.G0
	z = f6 - 608
	m.G0 = z
	f7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	cI = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(cI)+24))
	f9 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	W = 0
	*(*int64)(unsafe.Add(a, uint32(z)+160)) = W
	*(*int64)(unsafe.Add(a, uint32(z)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(z)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(z)+136)) = W
	*(*int64)(unsafe.Add(a, uint32(z)+128)) = W
	*(*int64)(unsafe.Add(a, uint32(z)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(z)+120)) = W
	ga = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+16)))
	dK = ga + gb*48
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+20)))
	aV = f9
	aW = dK
	t = z
	aX = 0
	cJ = gc & 16
	cK = dJ
	cL = f8
	dL = cI
	goto q
r:
	if cJ != 0 {
		b9 = t
		ca = aX
		goto g
	}
	if aV <= 0 {
		b9 = t
		ca = aX
		goto g
	}
	dM = 8
	ge = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	dN = 0
	dO = t + 56
	dP = dN
	dQ = dN
	dR = t + 120
	dS = ge
	dT = cK + 24
	dU = t + dM
	dV = t + 64
	dW = cL + aV*48
	dX = aW + dM
	dY = t + 130
	dZ = t + 128
	goto s
u:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(B)+13)))
	cN = gg & 2
	goto v
w:
	if cN == 0 {
		goto ao
	}
	cO = *(*int32)(unsafe.Add(a, uint32(B)+24))
	ho = *(*int64)(unsafe.Add(a, uint32(cO)+416))
	hp = *(*int64)(unsafe.Add(a, uint32(U)+8))
	d2 = base.B2i32(ho&hp != 0)
	if d2 == 0 {
		goto ap
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(B)))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+4)))
	if gi&1 == 0 {
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+36))
	gj = base.B2i32(P == d4)
	if P == d4 {
		goto j
	}
	bP = A
	cE = ax
	cF = ay
	bQ = gj
	av = n
	V = 0
	bR = X
	bS = Y
	bT = U
	bU = Z
	bV = B
	bW = aB
	bX = aa
	bY = ab
	bZ = ac
	b0 = ad
	b1 = P
	b2 = ae
	b3 = af
	b4 = ag
	aw = ah
	b5 = ai
	b6 = aj
	b7 = ak
	b8 = al
	goto f
ao:
	bP = A
	cE = ax
	cF = ay
	bQ = cM
	av = n
	V = 0
	bR = X
	bS = Y
	bT = U
	bU = Z
	bV = B
	bW = aB
	bX = aa
	bY = ab
	bZ = ac
	b0 = ad
	b1 = P
	b2 = ae
	b3 = af
	b4 = ag
	aw = ah
	b5 = ai
	b6 = aj
	b7 = ak
	b8 = al
	goto f
ap:
	bP = A
	cE = ax
	cF = ay
	bQ = d2
	av = n
	V = 0
	bR = X
	bS = Y
	bT = U
	bU = Z
	bV = B
	bW = aB
	bX = aa
	bY = ab
	bZ = ac
	b0 = ad
	b1 = P
	b2 = ae
	b3 = af
	b4 = ag
	aw = ah
	b5 = ai
	b6 = aj
	b7 = ak
	b8 = al
	goto f
j:
	d5 = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	hq = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+176)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(n)+168)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+184)) = hs
	gk = *(*int32)(unsafe.Add(a, uint32(cO)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = n + 56
	aY = base.B2i32(0 < d5)
	aZ = d5
	a0 = gk
	goto x
y:
	if aY != 0 {
		d6 = aZ * 48
		d7 = d6
		d8 = 0
		d9 = 1
		ea = a0 + d6
		goto z
	}
	aN = A
	cC = ax
	cD = ay
	di = aY
	aO = aZ
	bx = n
	aq = 0
	aP = X
	by = Y
	i = U
	ar = Z
	aQ = B
	bz = a0
	bA = aa
	bB = ab
	bC = ac
	bD = ad
	bE = P
	as = ae
	bF = af
	bG = ag
	bH = ah
	bI = ai
	aR = aj
	bJ = ak
	bK = al
	goto i
B:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	cP = base.B2i32(gn&4 == 0)
	goto C
D:
	if cP == 0 {
		goto aq
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gr = base.B2i32(p != ec)
	if p != ec {
		ba = C
		cA = l
		cB = s
		dh = gr
		bb = D
		bc = d
		bd = aC
		be = Q
		bf = E
		bg = F
		bh = am
		bi = G
		bj = h
		bk = g
		bl = o
		bm = R
		bn = H
		bo = p
		bp = I
		bq = q
		br = r
		bs = J
		bt = u
		bu = K
		bv = v
		ap = L
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = h
	ed = 1
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = ed
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = ed
	gs = 44
	*(*uint8)(unsafe.Add(a, uint32(d)+200)) = uint8(gs)
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = o
	gt = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = gt
	ee = d + 192
ar:
	gu = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(gu)
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = ee
	gv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+43)))
	a1 = base.B2i32(gw != 1)
	goto E
aq:
	gq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ee = gq
	goto ar
F:
	if a1 != 0 {
		eg = a1
		cR = aC
		goto K
	}
	aD = d + 168
	goto G
H:
	m.StepsLeft = b - 1
	gz = Fn3391(m, aD, l, s)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		cb = C
		cG = l
		cH = s
		cc = aD
		cd = D
		ce = d
		cf = aC
		cg = Q
		ch = E
		ci = F
		cj = am
		ck = G
		cl = h
		cm = g
		cn = o
		co = R
		cp = p
		cq = I
		cr = q
		cs = r
		ct = J
		cu = u
		cv = K
		cw = v
		cx = L
		cy = 0
		goto c
	}
	cQ = gz
	goto I
L:
	a2 = eg
	goto M
N:
	m.StepsLeft = b - 1
	gE = Fn3392(m, a2, l)
	a = m.M
	b = m.StepsLeft
	eh = 1
	gF = m.G1
	if gF == eh {
		cb = C
		cG = l
		cH = s
		cc = a2
		cd = D
		ce = d
		cf = cR
		cg = Q
		ch = E
		ci = F
		cj = am
		ck = G
		cl = h
		cm = g
		cn = o
		co = R
		cp = p
		cq = I
		cr = q
		cs = r
		ct = J
		cu = u
		cv = K
		cw = v
		cx = L
		cy = eh
		goto c
	}
	ei = gE
	goto O
P:
	if aE != 0 {
		cT = cS
		aF = aE
		goto T
	}
	a3 = d + 168
	goto Q
R:
	m.StepsLeft = b - 1
	gI = Fn3393(m, a3, l, s)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		cb = C
		cG = l
		cH = s
		cc = a3
		cd = D
		ce = d
		cf = aE
		cg = Q
		ch = E
		ci = F
		cj = am
		ck = G
		cl = h
		cm = g
		cn = o
		co = R
		cp = p
		cq = I
		cr = q
		cs = r
		ct = J
		cu = u
		cv = K
		cw = v
		cx = L
		cy = 2
		goto c
	}
	ej = gI
	goto S
U:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	if aG == 0 {
		goto as
	}
	if R != 0 {
		goto at
	}
	a4 = Q & 65535
	ek = a4 << 4
	if ek != 0 {
		goto au
	}
av:
	aH = 0
	el = base.B2i32(a4 == aH)
	if el == aH {
		goto aw
	}
	eN = el
	eO = D
	dg = aH
	eP = E
ax:
	eQ = C
	ft = l
	fu = s
	eR = eN
	eS = eO
	eT = d
	eU = aF
	eV = dg
	eW = eP
	eX = F
	eY = dg
	eZ = G
	e0 = h
	e1 = g
	e2 = o
	e3 = aH
	e4 = H
	e5 = p
	e6 = I
	e7 = q
	e8 = r
	e9 = J
	fa = u
	fb = K
	fc = v
	fd = L
	goto V
as:
	aN = C
	cC = l
	cD = s
	di = cT
	aO = D
	bx = d
	aq = aF
	aP = Q
	by = E
	i = F
	ar = 0
	aQ = G
	bz = h
	bA = g
	bB = o
	bC = R
	bD = H
	bE = p
	as = I
	bF = q
	bG = r
	bH = J
	bI = u
	aR = K
	bJ = v
	bK = L
	goto i
at:
	cU = aG << 4
	if cU != 0 {
		goto ay
	}
az:
	ba = C
	cA = l
	cB = s
	dh = cU
	bb = D
	bc = d
	bd = aF
	be = aG
	bf = E
	bg = F
	bh = aG
	bi = G
	bj = h
	bk = g
	bl = o
	bm = 0
	bn = H
	bo = p
	bp = I
	bq = q
	br = r
	bs = J
	bt = u
	bu = K
	bv = v
	ap = L
	goto h
ay:
	base.MemoryCopy(m, g, r, cU)
	goto az
au:
	base.MemoryCopy(m, q, g, ek)
	goto av
aw:
	em = aH
	cV = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = q + cV<<4
	w = em
	cX = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*int16)(unsafe.Add(a, uint32(cW)+8)))
	cY = r + cX<<4
	y = int32(*(*int16)(unsafe.Add(a, uint32(cY)+8)))
	if y <= x {
		goto aC
	}
	if x+49 < y {
		S = y
		goto a
	}
	if x+31 < y {
		S = y + 1
		goto a
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(y-x)+uint32(_consts[31]))))
	S = y + gM
a:
	ht = *(*int64)(unsafe.Add(a, uint32(cY)))
	j = int32(*(*int16)(unsafe.Add(a, uint32(cW)+10)))
	k = int32(*(*int16)(unsafe.Add(a, uint32(cY)+10)))
	if k <= j {
		goto aD
	}
	c0 = base.B2i32(j+49 < k)
	if j+49 < k {
		an = c0
		N = k
		goto b
	}
	if j+31 < k {
		an = c0
		N = k + 1
		goto b
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(k-j)+uint32(_consts[31]))))
	an = c0
	N = k + gO
b:
	hu = *(*int64)(unsafe.Add(a, uint32(cW)))
	az = ht | hu
	aI = w & 65535
	if aI == 0 {
		eJ = an
		goto k
	}
	ao = v
	aJ = w
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = ao - 8
	c2 = base.I32_extend16_s(S)
	en = int32(*(*int16)(unsafe.Add(a, uint32(ao))))
	if c2 <= en {
		goto aF
	}
aG:
	if en <= c2 {
		goto aH
	}
aI:
	c3 = aJ - 1
	if c3&65535 != 0 {
		ao = ao + 16
		aJ = c3
		goto aE
	}
	if uint32(aI) < 3 {
		eJ = c3
		goto k
	}
	eo = 1
	ep = aI - eo
	eq = 3
	er = ep & eq
	if uint32(eq) <= uint32((w-2)&65535) {
		goto aJ
	}
	ey = g
	ez = eo
aK:
	a7 = g + ez<<4
	a8 = ey
	eA = er
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = int32(*(*int16)(unsafe.Add(a, uint32(a7+8))))
	eC = int32(*(*int16)(unsafe.Add(a, uint32(a8)+8)))
	gV = base.B2i32(eC < eB)
	if eC < eB {
		goto aM
	}
	dd = a8
aN:
	eD = eA - 1
	if eD != 0 {
		a7 = a7 + 16
		a8 = dd
		eA = eD
		goto aL
	}
	de = dd
	a9 = a8
	eE = gV
aO:
	if eE != 0 {
		goto aP
	}
	eF = a9 + 8
aQ:
	gW = int32(*(*int16)(unsafe.Add(a, uint32(eF))))
	if gW <= c2 {
		aL = de
		T = w
		aM = a9
		goto d
	}
	aK = de
	eK = w
	eL = a9
aR:
	*(*uint16)(unsafe.Add(a, uint32(aK)+8)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(aK))) = az
	*(*uint16)(unsafe.Add(a, uint32(aK)+10)) = uint16(N)
	aL = aK
	T = eK
	aM = eL
d:
	eM = cX + 1
	if eM != aG {
		w = T
		cX = eM
		goto aB
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+112)) = uint16(T)
	df = cV + 1
	gX = base.B2i32(a4 != df)
	if a4 != df {
		em = T
		cV = df
		goto aA
	}
	eN = gX
	eO = aL
	dg = T
	eP = aM
	goto ax
aC:
	if y+49 < x {
		S = x
		goto a
	}
	if y+31 < x {
		S = x + 1
		goto a
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(x-y)+uint32(_consts[31]))))
	S = gL + x
	goto a
aD:
	cZ = base.B2i32(k+49 < j)
	if k+49 < j {
		an = cZ
		N = j
		goto b
	}
	if k+31 < j {
		an = cZ
		N = j + 1
		goto b
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(j-k)+uint32(_consts[31]))))
	an = cZ
	N = gN + j
	goto b
k:
	aK = g + aI<<4
	eK = w + 1
	eL = eJ
	goto aR
aS:
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(c1))) = az
	eG = ao + 2
	eH = int32(*(*int16)(unsafe.Add(a, uint32(eG))))
	eI = base.B2i32(eH <= base.I32_extend16_s(N))
	if eH <= base.I32_extend16_s(N) {
		aL = eI
		T = w
		aM = aJ
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(eG))) = uint16(N)
	aL = eI
	T = w
	aM = aJ
	goto d
aF:
	hv = *(*int64)(unsafe.Add(a, uint32(c1)))
	if az == az&hv {
		goto aS
	}
	goto aG
aH:
	cz = *(*int64)(unsafe.Add(a, uint32(c1)))
	gP = base.B2i32(cz&az == cz)
	if cz&az == cz {
		aL = gP
		T = w
		aM = aJ
		goto d
	}
	goto aI
aJ:
	O = d + 112
	c4 = g
	c5 = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = int32(*(*int16)(unsafe.Add(a, uint32(O+32))))
	gR = int32(*(*int16)(unsafe.Add(a, uint32(c4)+8)))
	if gR < gQ {
		goto aU
	}
	a5 = c4
aV:
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(a5)+8)))
	es = O + 48
	c7 = int32(*(*int16)(unsafe.Add(a, uint32(es))))
	gS = base.B2i32(c6 < c7)
	if c6 < c7 {
		goto aW
	}
	c8 = a5
aX:
	if c6 < c7 {
		goto aY
	}
	et = a5 + 8
aZ:
	c9 = int32(*(*int16)(unsafe.Add(a, uint32(et))))
	da = O - -64
	db = int32(*(*int16)(unsafe.Add(a, uint32(da))))
	gT = base.B2i32(c9 < db)
	if c9 < db {
		goto a0
	}
	dc = c8
a1:
	eu = int32(*(*int16)(unsafe.Add(a, uint32(O+80))))
	if c9 < db {
		goto a2
	}
	ev = c8 + 8
a3:
	ew = int32(*(*int16)(unsafe.Add(a, uint32(ev))))
	gU = base.B2i32(ew < eu)
	if ew < eu {
		goto a4
	}
	a6 = dc
a5:
	ex = c5 + 4
	if ep&-4 != ex {
		O = da
		c4 = a6
		c5 = ex
		goto aT
	}
	if er == 0 {
		de = a6
		a9 = dc
		eE = gU
		goto aO
	}
	ey = a6
	ez = c5 + 5
	goto aK
aU:
	a5 = O + 24
	goto aV
aW:
	c8 = O + 40
	goto aX
aY:
	et = es
	goto aZ
a0:
	dc = O + 56
	goto a1
a2:
	ev = da
	goto a3
a4:
	a6 = O + 72
	goto a5
aM:
	dd = a7
	goto aN
aP:
	eF = d + 112 + aI<<4
	goto aQ
W:
	bw = bj + 48
	fe = base.B2i32(uint32(bw) < uint32(ap))
	if uint32(bw) < uint32(ap) {
		C = ba
		l = cA
		s = cB
		eb = fe
		D = bb
		d = bc
		aC = bd
		Q = be
		E = bf
		F = bg
		am = bh
		G = bi
		h = bw
		g = bk
		o = bl
		R = bm
		H = bn
		p = bo
		I = bp
		q = bq
		r = br
		J = bs
		u = bt
		K = bu
		v = bv
		L = ap
		goto A
	}
	ff = fe
	fg = bw
	goto X
Y:
	fh = *(*int32)(unsafe.Add(a, uint32(i)+52))
	*(*int32)(unsafe.Add(a, uint32(fh))) = aQ
	g0 = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+44)) = uint16(g0)
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 8192
	fi = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(fi)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(fi)
	fv = 0
	*(*int64)(unsafe.Add(a, uint32(as))) = fv
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = fv
	fj = fh
	goto Z
aa:
	if aq != 0 {
		bL = aO
		bM = aq
		bN = aP
		bO = by
		goto e
	}
	dj = ar & 65535
	if dj == 0 {
		bL = aO
		bM = aq
		bN = aP
		bO = dj
		goto e
	}
	fk = aR
	fl = 1
	aS = dj
	goto ab
ad:
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	*(*uint16)(unsafe.Add(a, uint32(i)+22)) = uint16(g3)
	hw = *(*int64)(unsafe.Add(a, uint32(at-10)))
	*(*int64)(unsafe.Add(a, uint32(i))) = hw
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(at-2))))
	fn = g4 + 1
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(fn)
	aT = fn
	goto ae
af:
	m.StepsLeft = b - 1
	g6 = Fn3457(m, aN, i)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		cb = aN
		cG = cC
		cH = cD
		cc = at
		cd = au
		ce = bx
		cf = dk
		cg = aT
		ch = aS
		ci = i
		cj = ar
		ck = aQ
		cl = bz
		cm = bA
		cn = bB
		co = bC
		cp = bE
		cq = as
		cr = bF
		cs = bG
		ct = bH
		cu = bI
		cv = aR
		cw = bJ
		cx = bK
		cy = 3
		goto c
	}
	aU = g6
	goto ag
ah:
	if aU != 0 {
		bL = au
		bM = aU
		bN = aT
		bO = aS
		goto e
	}
	fo = au + 1
	if uint32(au) < uint32(aS) {
		at = at + 16
		au = fo
		dk = aU
		fm = aT
		goto ac
	}
	fp = fo
	goto ai
aj:
	fq = bN
	goto ak
al:
	if V != 0 {
		b9 = av
		ca = V
		goto g
	}
	dl = bV + 48
	hb = base.B2i32(uint32(dl) < uint32(aw))
	if uint32(dl) < uint32(aw) {
		A = bP
		ax = cE
		ay = cF
		d0 = hb
		cM = bQ
		n = av
		d1 = V
		X = bR
		Y = bS
		U = bT
		Z = bU
		B = dl
		aB = bW
		aa = bX
		ab = bY
		ac = bZ
		ad = b0
		P = b1
		ae = b2
		af = b3
		ag = b4
		ah = aw
		ai = b5
		aj = b6
		ak = b7
		al = b8
		goto t
	}
	goto am
an:
	m.G0 = b9 + 608
	m.StepsLeft = b
	return ca
}
func Fn3674(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, c6, c7, c8, c9, da, C, db, dc, dd, de, df, dg, dh, k, O int32
	var bM, bN, z, n, o, di, dj, dk, dl, dm, dn, do, d, dp, dq, bO int32
	var dr, P, l, ds, bP, dt, bQ, du, dv, ae, dw, dx, a7, dy, dz, af int32
	var dA, dB, ag, dC, dD, bR, dE, Q, dF, dG, dH, ah, dI, dJ, dK, D int32
	var dL, dM, ai, dN, dO, dP, a8, dQ, dR, dS, a9, dT, dU, dV, G, bS int32
	var bT, aj, bU, dW, dX, ak, dY, dZ, d0, al, d1, am, b, A, d2, an int32
	var d3, d4, d5, d6, d7, d8, d9, bV, ba, ea, eb, ec, bW, ed, ee, R int32
	var ef, bX, eg, ao, eh, ei, ej, ek, el, bY, em, en, r, ap, eo, ep int32
	var eq, er, es, et, eu, bZ, ev, ew, aq, b0, ex, ey, b1, ar, ez, b2 int32
	var eA, bb, bc, bd, eB, b3, eC, eD, b4, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, b5, eM, eN, eO, be, eP, E, eQ, b6, bf, eR, eS, eT, bg, bh int32
	var eU, eV, as, at, eW, b7, eX, eY, au, eZ, e0, av, aw, e1, b8, e2 int32
	var e3, ax, e4, e5, ay, S, e6, b9, e7, e8, az, e9, fa, aA, fb, ca int32
	var fc, fd, bi, fe, cb, T, U, ff, fg, aB, aC, V, W, fh, fi, fj int32
	var aD, fk, fl, fm, aE, aF, X, H, fn, fo, fp, aG, fq, fr, fs, aH int32
	var aI, aJ, ft, fu, fv, bj, fw, cc, aK, p, s, t, fx, fy, aL, fz int32
	var fA, fB, Y, fC, cd, fD, fE, fF, ce, fG, fH, Z, fI, cf, fJ, aM int32
	var fK, fL, fM, fN, fO, cg, fP, fQ, u, aN, fR, fS, fT, fU, fV, fW int32
	var fX, ch, fY, fZ, aO, ci, f0, f1, cj, aP, f2, ck, f3, bk, bl, bm int32
	var f4, cl, f5, f6, cm, f7, f8, f9, ga, gb, gc, gd, ge, cn, gf, gg int32
	var gh, bn, gi, aQ, gj, co, bo, gk, bp, aa, gl, gm, I, gn, gp, gq int32
	var bq, gr, gs, gt, gu, gv, cp, gw, gx, v, aR, gy, gz, gA, gB, gC int32
	var gD, gE, cq, gF, gG, aS, cr, gH, gI, cs, aT, gJ, ct, gK, br, bs int32
	var bt, gL, cu, gM, gN, cv, gO, gP, gQ, gR, gS, gT, gU, gV, cw, gW int32
	var gX, gY, bu, gZ, aU, g0, cx, bv, g1, J, g2, g3, K, g4, g5, g6 int32
	var bw, g7, g8, g9, ha, hb, cy, hc, hd, w, aV, he, hf, hg, hh, hi int32
	var hj, hk, cz, hl, hm, aW, cA, hn, ho, cB, aX, hp, cC, hq, bx, by int32
	var bz, hr, cD, hs, ht, cE, hu, hv, hw, hx, hy, hz, hA, hB, cF, hC int32
	var hD, hE, bA, hF, aY, hG, cG, bB, hH, ab, hI, hJ, L, hK, hL, hM int32
	var bC, hN, hO, hP, hQ, hR, cH, hS, hT, x, aZ, hU, hV, hW, hX, hY int32
	var hZ, h0, cI, h1, h2, a0, cJ, h3, h4, cK, a1, h5, cL, h6, bD, bE int32
	var bF, h7, cM, h8, h9, cN, ia, ib, ic, id, ie, ig, ih, ii, cO, ij int32
	var ik, il, bG, im, a2, in, cP, cQ, io, ac, ip, cR, ad, iq, ir, a3 int32
	var is, it, iu, bH, iv, iw, ix, iy, iz, cS, iA, iB, y, a4, iC, iD int32
	var iE, iF, iG, iH, iI, cT, iJ, iK, a5, cU, iL, iM, cV, a6, iN, cW int32
	var iO, bI, bJ, bK, iP, cX, iQ, iR, cY, iS, iT, iU, iV, iW, iX, iY int32
	var iZ, cZ, i0, i1, i2, bL, i3, c0, q, i4, e, f, g, h, i, j int32
	var i5, i6, i7, i8, i9, ja, F, jb, jc, jd int32
	var c1, c2, c3, c4, N, je, jf, jg, jh, ji, c5, jj, jk int64
	_, _ = dR, dU
	B = 0
	c6 = m.G1
	if c6 == 2 {
		goto u
	}
	k = l0
	O = B
	bM = B
	bN = B
	z = B
	n = B
	o = B
v:
	di = m.G1
	if di == 2 {
		goto w
	}
	d = B
x:
	dp = m.G1
	if dp == 0 {
		goto y
	}
	P = bM
	l = bN
z:
	ds = m.G1
	if P != 0 {
		goto A
	}
	bP = 1
B:
	if bP == 0 {
		a7 = P
		goto l
	}
	dt = m.G1
	bQ = 0
	if base.B2i32(dt == bQ)|base.B2i32(d == bQ) != 0 {
		goto C
	}
	ae = P
D:
	dw = m.G1
	if dw == 0 {
		goto E
	}
	a7 = ae
l:
	dy = m.G1
	if dy == 0 {
		goto F
	}
	af = a7
G:
	dA = m.G1
	if dA == 0 {
		goto H
	}
	ag = af
I:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(d == 1) != 0 {
		goto J
	}
	Q = ag
K:
	dF = m.G1
	if dF == 0 {
		goto L
	}
	ah = O
M:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(d == 2) != 0 {
		goto N
	}
	D = Q
O:
	dL = m.G1
	if dL == 0 {
		goto P
	}
	ai = ah
Q:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 3) != 0 {
		goto R
	}
	a8 = ai
S:
	dQ = m.G1
	if dQ == 0 {
		goto T
	}
	aj = a8
	bU = D
U:
	dW = m.G1
	if dW == 0 {
		goto V
	}
	ak = bU
W:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 4) != 0 {
		goto X
	}
	al = ak
Y:
	d1 = m.G1
	if d1 == 0 {
		goto Z
	}
	am = aj
	b = al
	A = z
c:
	d2 = m.G1
	if d2 == 0 {
		goto aa
	}
	an = am
ab:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 5) != 0 {
		goto ac
	}
ad:
	d5 = m.G1
	if d5 == 0 {
		goto ae
	}
	ba = an
af:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 6) != 0 {
		goto ag
	}
	bW = ba
ah:
	ed = m.G1
	if ed == 0 {
		goto ai
	}
	R = bW
aj:
	ef = m.G1
	if R != 0 {
		goto ak
	}
	bX = 1
al:
	if bX == 0 {
		bg = R
		bh = A
		goto m
	}
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(d == 7) != 0 {
		goto am
	}
	E = R
an:
	eQ = m.G1
	if eQ == 0 {
		goto ao
	}
	bf = A
ap:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 8) != 0 {
		goto aq
	}
ar:
	eT = m.G1
	if eT == 0 {
		q = E
		goto b
	}
	bg = E
	bh = bf
m:
	eU = m.G1
	if eU == 0 {
		goto as
	}
	as = bg
	at = bh
at:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(d == 9) != 0 {
		goto au
	}
	au = as
av:
	eZ = m.G1
	if eZ == 0 {
		goto aw
	}
	av = au
	aw = at
ax:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(d == 10) != 0 {
		goto ay
	}
	ax = av
az:
	e4 = m.G1
	if e4 == 0 {
		goto aA
	}
	ay = ax
	S = aw
aB:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(d == 11) != 0 {
		goto aC
	}
	az = ay
aD:
	e9 = m.G1
	if e9 == 0 {
		goto aE
	}
	aA = az
aF:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 12) != 0 {
		goto aG
	}
	bi = aA
aH:
	fe = m.G1
	if fe != 0 {
		goto aI
	}
	cb = base.B2i32(bi == 0)
aJ:
	T = bi
	U = cb
d:
	ff = m.G1
	if ff == 0 {
		goto aK
	}
	aB = T
	aC = U
	V = n
	W = o
aL:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 13) != 0 {
		goto aM
	}
	aD = aB
aN:
	fk = m.G1
	if fk == 0 {
		goto aO
	}
	aE = aD
	aF = aC
	X = V
	H = W
aP:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 14) != 0 {
		goto aQ
	}
	aG = aE
aR:
	fq = m.G1
	if fq == 0 {
		goto aS
	}
	aH = aG
	aI = aF
	aJ = X
aT:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(d == 15) != 0 {
		goto aU
	}
	bj = aH
aV:
	fw = m.G1
	if fw != 0 {
		goto aW
	}
	cc = base.B2i32(bj == 0)
aX:
	aK = bj
	p = cc
	s = aJ
	t = H
n:
	fx = m.G1
	if fx == 0 {
		goto aY
	}
	aL = aK
aZ:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 16) != 0 {
		goto a0
	}
	Y = aL
a1:
	fC = m.G1
	if Y != 0 {
		goto a2
	}
	cd = 1
a3:
	if cd == 0 {
		q = Y
		goto b
	}
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 17) != 0 {
		goto a4
	}
	ce = Y
a5:
	fG = m.G1
	if fG == 0 {
		goto a6
	}
	Z = ce
a7:
	fI = m.G1
	if Z != 0 {
		goto a8
	}
	cf = 1
a9:
	if cf != 0 {
		goto ba
	}
	bo = Z
bb:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(d == 19) != 0 {
		goto bc
	}
	I = bo
bd:
	gn = m.G1
	if gn|I == 0 {
		goto be
	}
bf:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(d == 20) != 0 {
		goto bg
	}
	aU = I
bh:
	g0 = m.G1
	if aU != 0 {
		goto bi
	}
	cx = 1
bj:
	if cx == 0 {
		q = aU
		goto b
	}
	bv = aU
bk:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(d == 21) != 0 {
		goto bl
	}
	K = bv
bm:
	g4 = m.G1
	if g4|K == 0 {
		goto bn
	}
bo:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(d == 22) != 0 {
		goto bp
	}
	aY = K
bq:
	hG = m.G1
	if aY != 0 {
		goto br
	}
	cG = 1
bs:
	if cG == 0 {
		q = aY
		goto b
	}
	bB = aY
bt:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(d == 23) != 0 {
		goto bu
	}
	L = bB
bv:
	hK = m.G1
	if hK|L == 0 {
		goto bw
	}
bx:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(d == 24) != 0 {
		goto by
	}
	a2 = L
bz:
	in = m.G1
	if a2 != 0 {
		goto bA
	}
	cP = 1
bB:
	if cP == 0 {
		q = a2
		goto b
	}
	cQ = a2
bC:
	io = m.G1
	if io != 0 {
		goto bD
	}
	ac = 0
bE:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(d == 25) != 0 {
		goto bF
	}
	a3 = b
bG:
	is = m.G1
	if is|a3 == 0 {
		goto bH
	}
bI:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(d == 26) != 0 {
		goto bJ
	}
	c0 = ac
bK:
	q = c0
b:
	i4 = m.G1
	if i4 == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 28
	da = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(C)))
	dc = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(C)+12))
	de = *(*int32)(unsafe.Add(a, uint32(C)+16))
	df = *(*int32)(unsafe.Add(a, uint32(C)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(C)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k = db
	O = dh
	bM = dc
	bN = dd
	z = de
	n = df
	o = dg
	goto v
a:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = j
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = i
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 28
	m.StepsLeft = c
	return 0
w:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	d = do
	goto x
y:
	dq = m.G0
	bO = dq + -64
	m.G0 = bO
	dr = *(*int32)(unsafe.Add(a, _consts[32]))
	P = dr
	l = bO
	goto z
A:
	bP = ds
	goto B
C:
	m.StepsLeft = c - 1
	du = Fn2280(m)
	a = m.M
	c = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		e = O
		f = P
		g = z
		h = n
		i = o
		j = 0
		goto a
	}
	ae = du
	goto D
E:
	dx = base.B2i32(ae == 0)
	if ae == 0 {
		a7 = dx
		goto l
	}
	q = 7
	goto b
F:
	dz = *(*int32)(unsafe.Add(a, _consts[26]))
	af = base.B2i32(dz == 0)
	goto G
H:
	if af != 0 {
		aj = O
		bU = af
		goto U
	}
	dB = *(*int32)(unsafe.Add(a, _consts[34]))
	ag = dB
	goto I
J:
	m.StepsLeft = c - 1
	dD = m.T0[ag].(func(*base.Module, int32) int32)(m, 72)
	a = m.M
	c = m.StepsLeft
	bR = 1
	dE = m.G1
	if dE == bR {
		e = O
		f = ag
		g = z
		h = n
		i = o
		j = bR
		goto a
	}
	Q = dD
	goto K
L:
	dG = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(dG) <= 71 {
		goto bM
	}
bN:
	c1 = *(*int64)(unsafe.Add(a, _consts[36]))
	if c1 <= 0 {
		goto e
	}
	c2 = base.I64_extend_i32_s(Q)
	c3 = int64(*(*uint32)(unsafe.Add(a, _consts[28])))
	if c1-c2 <= c3 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 0
e:
	dH = *(*int32)(unsafe.Add(a, _consts[33]))
	ah = dH
	goto M
bM:
	*(*int32)(unsafe.Add(a, _consts[35])) = 72
	goto bN
bO:
	*(*int32)(unsafe.Add(a, _consts[37])) = 1
	c4 = *(*int64)(unsafe.Add(a, _consts[38]))
	if c4 == 0 {
		goto e
	}
	if c3 < c4-c2 {
		goto e
	}
	q = 7
	goto b
N:
	m.StepsLeft = c - 1
	dJ = m.T0[ah].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	c = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		e = ah
		f = Q
		g = z
		h = n
		i = o
		j = 2
		goto a
	}
	D = dJ
	goto O
P:
	if D != 0 {
		dM = *(*int32)(unsafe.Add(a, _consts[27]))
		ai = dM
		goto Q
	}
	q = 7
	goto b
R:
	m.StepsLeft = c - 1
	dO = m.T0[ai].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		e = ai
		f = D
		g = z
		h = n
		i = o
		j = 3
		goto a
	}
	a8 = dO
	goto S
T:
	dR = 28484728
	dS = *(*int32)(unsafe.Add(a, _consts[28]))
	a9 = dS + a8
	*(*int32)(unsafe.Add(a, _consts[28])) = a9
	dT = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(dT) < uint32(a9) {
		goto bP
	}
bQ:
	dU = 28484764
	dV = *(*int32)(unsafe.Add(a, _consts[29]))
	G = dV + 1
	*(*int32)(unsafe.Add(a, _consts[29])) = G
	bS = *(*int32)(unsafe.Add(a, _consts[40]))
	bT = base.B2i32(uint32(G) <= uint32(bS))
	if uint32(G) <= uint32(bS) {
		am = G
		b = D
		A = bT
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = G
	am = G
	b = D
	A = bT
	goto c
bP:
	*(*int32)(unsafe.Add(a, _consts[39])) = a9
	goto bQ
V:
	dX = *(*int32)(unsafe.Add(a, _consts[33]))
	ak = dX
	goto W
X:
	m.StepsLeft = c - 1
	dZ = m.T0[ak].(func(*base.Module, int32) int32)(m, 72)
	a = m.M
	c = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		e = aj
		f = ak
		g = z
		h = n
		i = o
		j = 4
		goto a
	}
	al = dZ
	goto Y
Z:
	if al != 0 {
		am = aj
		b = al
		A = z
		goto c
	}
	q = 7
	goto b
aa:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1551
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1552
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1553
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1554
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1555
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	an = b + 56
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn2309(m, 16, an)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		e = an
		f = b
		g = A
		h = n
		i = o
		j = 5
		goto a
	}
	goto ad
ae:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d6 ^ -115042451
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d7 ^ 374959635
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d8 ^ 2088812202
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bV = d9 ^ -1694259585
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	ba = bV
	goto af
ag:
	m.StepsLeft = c - 1
	eb = Fn2539(m, k, 25337822, 27735236, b, 1556)
	a = m.M
	c = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		e = ba
		f = b
		g = A
		h = n
		i = o
		j = 6
		goto a
	}
	bW = eb
	goto ah
ai:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	R = base.B2i32(ee == 0)
	goto aj
ak:
	bX = ef
	goto al
am:
	ao = 0
	eh = m.G1
	if eh == 2 {
		goto bR
	}
	r = k
	ap = ao
bS:
	eo = m.G1
	if eo == 2 {
		goto bT
	}
	bZ = ao
bU:
	ev = m.G1
	if ev == 0 {
		goto bV
	}
	aq = ao
	b0 = ao
bW:
	ex = m.G1
	if ex == 0 {
		goto bX
	}
	bd = ap
bY:
	eB = m.G1
	b3 = 0
	if base.B2i32(eB == b3)|base.B2i32(bZ == b3) != 0 {
		goto bZ
	}
b0:
	eD = m.G1
	if eD == 0 {
		goto b1
	}
	b4 = bd
b2:
	eE = m.G1
	if eE == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eP = m.G1
	if eP == 1 {
		e = R
		f = b
		g = A
		h = n
		i = o
		j = 7
		goto a
	}
	E = be
	goto an
bR:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 8
	el = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(bY)))
	en = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	r = em
	ap = en
	goto bS
b4:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = r
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = bd
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	be = 0
	goto f
bT:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bZ = eu
	goto bU
bV:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	aq = ew
	b0 = base.B2i32(ap == 3082)
	goto bW
bX:
	if b0|aq&255 == 0 {
		b4 = ap
		goto b2
	}
	ey = base.B2i32(aq&255 == 0)
	if aq&255 == 0 {
		bc = ey
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+220))
	if b1 != 0 {
		bc = b1
		goto o
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(r)+320)) = ar
	*(*uint8)(unsafe.Add(a, uint32(r)+83)) = uint8(ar)
	ez = *(*int32)(unsafe.Add(a, uint32(r)+328))
	b2 = ez - 1
	*(*int32)(unsafe.Add(a, uint32(r)+328)) = b2
	if b2 == ar {
		goto b5
	}
	bb = ar
b6:
	*(*uint16)(unsafe.Add(a, uint32(r)+332)) = uint16(bb)
	bc = bb
o:
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = 7
	bd = bc
	goto bY
b5:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(r)+334)))
	bb = eA
	goto b6
bZ:
	m.StepsLeft = c - 1
	Fn2354(m, r, 7)
	a = m.M
	c = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto b4
	}
	goto b0
b1:
	be = 7
	goto f
b3:
	eF = *(*int32)(unsafe.Add(a, uint32(r)+72))
	be = b4 & eF
	goto f
ao:
	b6 = base.B2i32(E == 0)
	if E == 0 {
		bg = E
		bh = b6
		goto m
	}
	bf = b6
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn3680(m, b)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		e = E
		f = b
		g = bf
		h = n
		i = o
		j = 8
		goto a
	}
	goto ar
as:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = eV
	at = 0
	goto at
au:
	b7 = 0
	m.StepsLeft = c - 1
	eX = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 25185335, b7, 1557, b7)
	a = m.M
	c = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		e = as
		f = b
		g = at
		h = n
		i = o
		j = 9
		goto a
	}
	au = eX
	goto av
aw:
	if au != 0 {
		T = au
		U = at
		goto d
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	av = e0
	aw = 0
	goto ax
ay:
	b8 = 0
	m.StepsLeft = c - 1
	e2 = m.T0[av].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 25183864, b8, 1558, b8)
	a = m.M
	c = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		e = av
		f = b
		g = aw
		h = n
		i = o
		j = 10
		goto a
	}
	ax = e2
	goto az
aA:
	if ax != 0 {
		T = ax
		U = aw
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = e5
	S = 0
	goto aB
aC:
	b9 = 0
	m.StepsLeft = c - 1
	e7 = m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 25338147, b9, 1559, b9)
	a = m.M
	c = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		e = ay
		f = b
		g = S
		h = n
		i = o
		j = 11
		goto a
	}
	az = e7
	goto aD
aE:
	if az != 0 {
		T = az
		U = S
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = fa
	goto aF
aG:
	ca = 0
	m.StepsLeft = c - 1
	fc = m.T0[aA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 25273162, ca, 1560, ca)
	a = m.M
	c = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		e = aA
		f = b
		g = S
		h = n
		i = o
		j = 12
		goto a
	}
	bi = fc
	goto aH
aI:
	cb = S
	goto aJ
aK:
	if U == 0 {
		q = T
		goto b
	}
	je = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = je
	jf = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = jf
	jg = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = jg
	jh = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = jh
	ji = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ji
	c5 = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = c5
	fg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = base.I32_wrap_i64(c5)
	aC = 0
	V = l + 16 | 4
	W = fg
	goto aL
aM:
	m.StepsLeft = c - 1
	fi = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, aB, b, V, 0)
	a = m.M
	c = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		e = aB
		f = b
		g = aC
		h = V
		i = W
		j = 13
		goto a
	}
	aD = fi
	goto aN
aO:
	if aD != 0 {
		aK = aD
		p = aC
		s = V
		t = W
		goto n
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aE = fm
	aF = 0
	X = l + 36
	H = fl
	goto aP
aQ:
	m.StepsLeft = c - 1
	fo = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, aE, b, X, 0)
	a = m.M
	c = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		e = aE
		f = b
		g = aF
		h = X
		i = H
		j = 14
		goto a
	}
	aG = fo
	goto aR
aS:
	if aG != 0 {
		aK = aG
		p = aF
		s = X
		t = H
		goto n
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(l)+48))
	aH = fs
	aI = l + 52
	aJ = fr
	goto aT
aU:
	m.StepsLeft = c - 1
	fu = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, aH, b, aI, 0)
	a = m.M
	c = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		e = aH
		f = b
		g = aI
		h = aJ
		i = H
		j = 15
		goto a
	}
	bj = fu
	goto aV
aW:
	cc = aI
	goto aX
aY:
	if p == 0 {
		q = aK
		goto b
	}
	jj = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = jj
	jk = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(l))) = jk
	fy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aL = fy
	goto aZ
a0:
	m.StepsLeft = c - 1
	fA = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 25215377, b, l, 0)
	a = m.M
	c = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		e = aL
		f = b
		g = p
		h = s
		i = t
		j = 16
		goto a
	}
	Y = fA
	goto a1
a2:
	cd = fC
	goto a3
a4:
	m.StepsLeft = c - 1
	fE = Fn2539(m, k, 25300238, 27744656, b, 0)
	a = m.M
	c = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		e = Y
		f = b
		g = p
		h = s
		i = t
		j = 17
		goto a
	}
	ce = fE
	goto a5
a6:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	Z = base.B2i32(fH == 0)
	goto a7
a8:
	cf = fI
	goto a9
ba:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 18) != 0 {
		goto b7
	}
	aQ = Z
b8:
	gj = m.G1
	if aQ != 0 {
		goto b9
	}
	co = 1
ca:
	if co == 0 {
		q = aQ
		goto b
	}
	bo = aQ
	goto bb
b7:
	aM = 0
	fK = m.G1
	if fK == 2 {
		goto cb
	}
	u = k
	aN = aM
cc:
	fR = m.G1
	if fR == 2 {
		goto cd
	}
	ch = aM
ce:
	fY = m.G1
	if fY == 0 {
		goto cf
	}
	aO = aM
	ci = aM
cg:
	f0 = m.G1
	if f0 == 0 {
		goto ch
	}
	bm = aN
ci:
	f4 = m.G1
	cl = 0
	if base.B2i32(f4 == cl)|base.B2i32(ch == cl) != 0 {
		goto cj
	}
ck:
	f6 = m.G1
	if f6 == 0 {
		goto cl
	}
	cm = bm
cm:
	f7 = m.G1
	if f7 == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gi = m.G1
	if gi == 1 {
		e = Z
		f = b
		g = p
		h = s
		i = t
		j = 18
		goto a
	}
	aQ = bn
	goto b8
cb:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 8
	fO = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(cg)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	u = fP
	aN = fQ
	goto cc
co:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = u
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = bm
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 8
	bn = 0
	goto g
cd:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	ch = fX
	goto ce
cf:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+83)))
	aO = fZ
	ci = base.B2i32(aN == 3082)
	goto cg
ch:
	if ci|aO&255 == 0 {
		cm = aN
		goto cm
	}
	f1 = base.B2i32(aO&255 == 0)
	if aO&255 == 0 {
		bl = f1
		goto p
	}
	cj = *(*int32)(unsafe.Add(a, uint32(u)+220))
	if cj != 0 {
		bl = cj
		goto p
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(u)+320)) = aP
	*(*uint8)(unsafe.Add(a, uint32(u)+83)) = uint8(aP)
	f2 = *(*int32)(unsafe.Add(a, uint32(u)+328))
	ck = f2 - 1
	*(*int32)(unsafe.Add(a, uint32(u)+328)) = ck
	if ck == aP {
		goto cp
	}
	bk = aP
cq:
	*(*uint16)(unsafe.Add(a, uint32(u)+332)) = uint16(bk)
	bl = bk
p:
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = 7
	bm = bl
	goto ci
cp:
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+334)))
	bk = f3
	goto cq
cj:
	m.StepsLeft = c - 1
	Fn2354(m, u, 7)
	a = m.M
	c = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		goto co
	}
	goto ck
cl:
	bn = 7
	goto g
cn:
	f8 = *(*int32)(unsafe.Add(a, uint32(u)+72))
	bn = cm & f8
	goto g
b9:
	co = gj
	goto ca
bc:
	bp = 1
	aa = 0
	m.StepsLeft = c - 1
	gl = Fn2575(m, k, 25337822, bp, bp, b, 1561, aa, aa, aa, aa, aa)
	a = m.M
	c = m.StepsLeft
	gm = m.G1
	if gm == bp {
		e = bo
		f = b
		g = p
		h = s
		i = t
		j = 19
		goto a
	}
	I = gl
	goto bd
be:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if gp == 0 {
		bv = I
		goto bk
	}
	goto bf
bg:
	bq = 0
	gr = m.G1
	if gr == 2 {
		goto cr
	}
	v = k
	aR = I
cs:
	gy = m.G1
	if gy == 2 {
		goto ct
	}
	cq = bq
cu:
	gF = m.G1
	if gF == 0 {
		goto cv
	}
	aS = bq
	cr = bq
cw:
	gH = m.G1
	if gH == 0 {
		goto cx
	}
	bt = aR
cy:
	gL = m.G1
	cu = 0
	if base.B2i32(gL == cu)|base.B2i32(cq == cu) != 0 {
		goto cz
	}
cA:
	gN = m.G1
	if gN == 0 {
		goto cB
	}
	cv = bt
cC:
	gO = m.G1
	if gO == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gZ = m.G1
	if gZ == 1 {
		e = I
		f = b
		g = p
		h = s
		i = t
		j = 20
		goto a
	}
	aU = bu
	goto bh
cr:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 8
	gv = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(cp)))
	gx = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	v = gw
	aR = gx
	goto cs
cE:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = 0
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = v
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = bt
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 8
	bu = 0
	goto h
ct:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cq = gE
	goto cu
cv:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+83)))
	aS = gG
	cr = base.B2i32(aR == 3082)
	goto cw
cx:
	if cr|aS&255 == 0 {
		cv = aR
		goto cC
	}
	gI = base.B2i32(aS&255 == 0)
	if aS&255 == 0 {
		bs = gI
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(v)+220))
	if cs != 0 {
		bs = cs
		goto q
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(v)+320)) = aT
	*(*uint8)(unsafe.Add(a, uint32(v)+83)) = uint8(aT)
	gJ = *(*int32)(unsafe.Add(a, uint32(v)+328))
	ct = gJ - 1
	*(*int32)(unsafe.Add(a, uint32(v)+328)) = ct
	if ct == aT {
		goto cF
	}
	br = aT
cG:
	*(*uint16)(unsafe.Add(a, uint32(v)+332)) = uint16(br)
	bs = br
q:
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = 7
	bt = bs
	goto cy
cF:
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(v)+334)))
	br = gK
	goto cG
cz:
	m.StepsLeft = c - 1
	Fn2354(m, v, 7)
	a = m.M
	c = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		goto cE
	}
	goto cA
cB:
	bu = 7
	goto h
cD:
	gP = *(*int32)(unsafe.Add(a, uint32(v)+72))
	bu = cv & gP
	goto h
bi:
	cx = g0
	goto bj
bl:
	J = 0
	m.StepsLeft = c - 1
	g2 = Fn2575(m, k, 25285771, J, 2099201, b, 1562, J, J, J, J, J)
	a = m.M
	c = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		e = bv
		f = b
		g = p
		h = s
		i = t
		j = 21
		goto a
	}
	K = g2
	goto bm
bn:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if g5 == 0 {
		bB = K
		goto bt
	}
	goto bo
bp:
	bw = 0
	g7 = m.G1
	if g7 == 2 {
		goto cH
	}
	w = k
	aV = K
cI:
	he = m.G1
	if he == 2 {
		goto cJ
	}
	cz = bw
cK:
	hl = m.G1
	if hl == 0 {
		goto cL
	}
	aW = bw
	cA = bw
cM:
	hn = m.G1
	if hn == 0 {
		goto cN
	}
	bz = aV
cO:
	hr = m.G1
	cD = 0
	if base.B2i32(hr == cD)|base.B2i32(cz == cD) != 0 {
		goto cP
	}
cQ:
	ht = m.G1
	if ht == 0 {
		goto cR
	}
	cE = bz
cS:
	hu = m.G1
	if hu == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hF = m.G1
	if hF == 1 {
		e = K
		f = b
		g = p
		h = s
		i = t
		j = 22
		goto a
	}
	aY = bA
	goto bq
cH:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 8
	hb = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(cy)))
	hd = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	w = hc
	aV = hd
	goto cI
cU:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = w
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = bz
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 8
	bA = 0
	goto i
cJ:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	cz = hk
	goto cK
cL:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+83)))
	aW = hm
	cA = base.B2i32(aV == 3082)
	goto cM
cN:
	if cA|aW&255 == 0 {
		cE = aV
		goto cS
	}
	ho = base.B2i32(aW&255 == 0)
	if aW&255 == 0 {
		by = ho
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(w)+220))
	if cB != 0 {
		by = cB
		goto r
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(w)+320)) = aX
	*(*uint8)(unsafe.Add(a, uint32(w)+83)) = uint8(aX)
	hp = *(*int32)(unsafe.Add(a, uint32(w)+328))
	cC = hp - 1
	*(*int32)(unsafe.Add(a, uint32(w)+328)) = cC
	if cC == aX {
		goto cV
	}
	bx = aX
cW:
	*(*uint16)(unsafe.Add(a, uint32(w)+332)) = uint16(bx)
	by = bx
r:
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = 7
	bz = by
	goto cO
cV:
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(w)+334)))
	bx = hq
	goto cW
cP:
	m.StepsLeft = c - 1
	Fn2354(m, w, 7)
	a = m.M
	c = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		goto cU
	}
	goto cQ
cR:
	bA = 7
	goto i
cT:
	hv = *(*int32)(unsafe.Add(a, uint32(w)+72))
	bA = cE & hv
	goto i
br:
	cG = hG
	goto bs
bu:
	ab = 0
	m.StepsLeft = c - 1
	hI = Fn2575(m, k, 25273178, 2, 19922945, b, 1563, ab, ab, ab, ab, ab)
	a = m.M
	c = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		e = bB
		f = b
		g = p
		h = s
		i = t
		j = 23
		goto a
	}
	L = hI
	goto bv
bw:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if hL == 0 {
		cQ = L
		goto bC
	}
	goto bx
by:
	bC = 0
	hN = m.G1
	if hN == 2 {
		goto cX
	}
	x = k
	aZ = L
cY:
	hU = m.G1
	if hU == 2 {
		goto cZ
	}
	cI = bC
c0:
	h1 = m.G1
	if h1 == 0 {
		goto c1
	}
	a0 = bC
	cJ = bC
c2:
	h3 = m.G1
	if h3 == 0 {
		goto c3
	}
	bF = aZ
c4:
	h7 = m.G1
	cM = 0
	if base.B2i32(h7 == cM)|base.B2i32(cI == cM) != 0 {
		goto c5
	}
c6:
	h9 = m.G1
	if h9 == 0 {
		goto c7
	}
	cN = bF
c8:
	ia = m.G1
	if ia == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	im = m.G1
	if im == 1 {
		e = L
		f = b
		g = p
		h = s
		i = t
		j = 24
		goto a
	}
	a2 = bG
	goto bz
cX:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 8
	hR = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(cH)))
	hT = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	x = hS
	aZ = hT
	goto cY
da:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = 0
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = x
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = bF
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 8
	bG = 0
	goto j
cZ:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	cI = h0
	goto c0
c1:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+83)))
	a0 = h2
	cJ = base.B2i32(aZ == 3082)
	goto c2
c3:
	if cJ|a0&255 == 0 {
		cN = aZ
		goto c8
	}
	h4 = base.B2i32(a0&255 == 0)
	if a0&255 == 0 {
		bE = h4
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)+220))
	if cK != 0 {
		bE = cK
		goto s
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(x)+320)) = a1
	*(*uint8)(unsafe.Add(a, uint32(x)+83)) = uint8(a1)
	h5 = *(*int32)(unsafe.Add(a, uint32(x)+328))
	cL = h5 - 1
	*(*int32)(unsafe.Add(a, uint32(x)+328)) = cL
	if cL == a1 {
		goto db
	}
	bD = a1
dc:
	*(*uint16)(unsafe.Add(a, uint32(x)+332)) = uint16(bD)
	bE = bD
s:
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = 7
	bF = bE
	goto c4
db:
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+334)))
	bD = h6
	goto dc
c5:
	m.StepsLeft = c - 1
	Fn2354(m, x, 7)
	a = m.M
	c = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		goto da
	}
	goto c6
c7:
	bG = 7
	goto j
c9:
	ib = *(*int32)(unsafe.Add(a, uint32(x)+72))
	bG = cN & ib
	goto j
bA:
	cP = in
	goto bB
bD:
	ac = cQ
	goto bE
bF:
	cR = 1
	ad = 0
	m.StepsLeft = c - 1
	iq = Fn2575(m, k, 25236506, cR, 18874369, b, 1564, ad, ad, ad, ad, ad)
	a = m.M
	c = m.StepsLeft
	ir = m.G1
	if ir == cR {
		e = ac
		f = b
		g = p
		h = s
		i = t
		j = 25
		goto a
	}
	a3 = iq
	goto bG
bH:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if it == 0 {
		q = ac
		goto b
	}
	goto bI
bJ:
	bH = 0
	iv = m.G1
	if iv == 2 {
		goto dd
	}
	y = k
	a4 = a3
de:
	iC = m.G1
	if iC == 2 {
		goto df
	}
	cT = bH
dg:
	iJ = m.G1
	if iJ == 0 {
		goto dh
	}
	a5 = bH
	cU = bH
di:
	iL = m.G1
	if iL == 0 {
		goto dj
	}
	bK = a4
dk:
	iP = m.G1
	cX = 0
	if base.B2i32(iP == cX)|base.B2i32(cT == cX) != 0 {
		goto dl
	}
dm:
	iR = m.G1
	if iR == 0 {
		goto dn
	}
	cY = bK
do:
	iS = m.G1
	if iS == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i3 = m.G1
	if i3 == 1 {
		e = ac
		f = a3
		g = p
		h = s
		i = t
		j = 26
		goto a
	}
	c0 = bL
	goto bK
dd:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 8
	iz = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(cS)))
	iB = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	y = iA
	a4 = iB
	goto de
dq:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = 0
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = y
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = bK
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 8
	bL = 0
	goto k
df:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	cT = iI
	goto dg
dh:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(y)+83)))
	a5 = iK
	cU = base.B2i32(a4 == 3082)
	goto di
dj:
	if cU|a5&255 == 0 {
		cY = a4
		goto do
	}
	iM = base.B2i32(a5&255 == 0)
	if a5&255 == 0 {
		bJ = iM
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)+220))
	if cV != 0 {
		bJ = cV
		goto t
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+320)) = a6
	*(*uint8)(unsafe.Add(a, uint32(y)+83)) = uint8(a6)
	iN = *(*int32)(unsafe.Add(a, uint32(y)+328))
	cW = iN - 1
	*(*int32)(unsafe.Add(a, uint32(y)+328)) = cW
	if cW == a6 {
		goto dr
	}
	bI = a6
ds:
	*(*uint16)(unsafe.Add(a, uint32(y)+332)) = uint16(bI)
	bJ = bI
t:
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = 7
	bK = bJ
	goto dk
dr:
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(y)+334)))
	bI = iO
	goto ds
dl:
	m.StepsLeft = c - 1
	Fn2354(m, y, 7)
	a = m.M
	c = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		goto dq
	}
	goto dm
dn:
	bL = 7
	goto k
dp:
	iT = *(*int32)(unsafe.Add(a, uint32(y)+72))
	bL = cY & iT
	goto k
bL:
	m.G0 = l - -64
	m.StepsLeft = c
	return q
}
func Fn3693(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, fn, fo, fp, fq, fr, e, fs, ft, fu, fv, fw, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, au, bl, av, cD, aw, ax, ay int32
	var az, aA, bT, aB, cE, aC, cF, aD, aE, aF, aG, fK, fL, fM, fN, fO int32
	var fP, fQ, am, fR, fS, cG, cH, fT, an, I, i, fU, cI, fV, cJ, cK int32
	var fW, fX, bU, fY, c, fZ, f0, f1, aH, o, f2, cL, f3, f4, cM, f5 int32
	var bm, f6, f7, bn, f8, f9, ga, gb, aI, gc, cN, gd, bo, Z, ge, bp int32
	var ao, cO, cP, cQ, cR, cS, cT, bq, cU, cV, w, cW, k, d, aa, j int32
	var n, cX, x, cY, gf, cZ, bV, gg, c0, p, J, q, br, aJ, gh, ab int32
	var gi, gj, gk, gl, gm, c1, c2, c3, bW, O, ac, y, bs, z, c4, c5 int32
	var bt, gn, gp, gq, gr, c6, c7, c8, c9, bX, bY, da, db, bu, dc, bZ int32
	var dd, de, gs, b0, df, gt, dg, dh, di, dj, dk, dl, dm, dn, b1, do int32
	var bv, b2, aK, b3, bw, bx, by, gu, b4, gv, gw, gx, gy, gz, aL, gA int32
	var gB, gC, gD, gE, bz, aM, b5, bA, dp, gF, gG, gH, gI, gJ, gK, gL int32
	var dq, gM, gN, dr, r, ds, gO, dt, b6, gP, du, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, gY, gZ, g0, aN, g1, g2, g3, dv, g4, A, g5, g6, bB int32
	var g7, bC, g8, dw, bD, g9, b7, ap, dx, dy, dz, dA, b8, dB, dC, dD int32
	var b9, dE, dF, ha, aO, ca, dG, hb, dH, dI, dJ, s, aP, t, K, l int32
	var ad, ae, hc, dK, hd, he, aQ, hf, dL, dM, dN, hg, dO, hh, dP, bE int32
	var bF, bG, hi, cb, hj, hk, hl, hm, hn, aR, ho, hp, hq, hr, hs, bH int32
	var aS, cc, bI, dQ, ht, hu, hv, hw, hx, hy, hz, dR, hA, hB, dS, u int32
	var dT, hC, dU, cd, hD, dV, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, aT, hP, hQ, hR, dW, hS, B, hT, hU, bJ, hV, bK, hW, dX, bL int32
	var hX, ce, aq, dY, dZ, d0, d1, cf, d2, d3, d4, cg, d5, d6, hY, aU int32
	var ch, d7, d8, d9, ea, eb, ec, ed, ee, ef, hZ, eg, h0, ci, eh, ei int32
	var ej, ek, el, af, ag, P, Q, C, D, R, E, S, ah, ai, h1, bM int32
	var bN, em, aV, en, eo, h2, cj, ep, eq, bO, er, es, et, eu, ev, ew int32
	var ex, ey, ez, ck, cl, eA, eB, h3, bP, cm, cn, eC, L, T, U, V int32
	var h4, co, h5, h6, cp, eD, eE, eF, eG, eH, h7, eI, eJ, W, X, Y int32
	var aj, eK, eL, h8, eM, eN, eO, eP, eQ, aW, F, G, ar, as, v, H int32
	var h9, ia, ib, cq, eR, ic, id, ie, eS, cr, cs, ct, cu, cv, cw, cx int32
	var ig, ih, eT, cy, eU, eV, eW, eX, eY, ii, ij, eZ, e0, g, ak, aX int32
	var al, N, aY, aZ, ik, il, e1, e2, e3, e4, e5, e6, e7, e8, e9, a0 int32
	var a1, im, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, in, io, ip, iq, ir, is, f, it, iu, iv int32
	var iw, cz, ix, bQ, bj, cA, fa, cB, fb, fc, fd, fe, at, ff, fg, bk int64
	var fh, bR, fi, bS, cC, fj, fk, fl, fm float64
	h = 0
	fn = m.G1
	if fn == 2 {
		goto z
	}
	au = l0
	bl = l1
	av = h
	cD = h
	aw = h
	ax = h
	cz = 0
	ay = h
	az = h
	aA = h
	bT = h
	aB = h
	cE = h
	aC = h
	cF = h
	aD = h
	aE = h
	aF = h
	aG = h
A:
	fK = m.G1
	if fK == 2 {
		goto B
	}
	am = h
C:
	fR = m.G1
	if fR == 0 {
		goto D
	}
	an = cD
	I = cE
	i = cF
E:
	fU = m.G1
	if an != 0 {
		goto F
	}
	cI = 1
G:
	if cI != 0 {
		goto H
	}
	c = bl
I:
	fZ = m.G1
	if fZ == 0 {
		goto J
	}
	aH = au
	bQ = cz
	o = bT
K:
	f2 = m.G1
	if aH != 0 {
		goto L
	}
	cL = 1
M:
	if cL == 0 {
		bn = aH
		goto o
	}
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(am == 1) != 0 {
		goto N
	}
	bm = aH
O:
	f6 = m.G1
	if f6 == 0 {
		goto P
	}
	bn = bm
o:
	f8 = m.G1
	if f8 != 0 {
		goto Q
	}
	bj = bQ<<3 | 1
R:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(am == 2) != 0 {
		goto S
	}
	aI = ay
T:
	gc = m.G1
	if gc == 0 {
		goto U
	}
	bo = bn
	Z = aD
V:
	ge = m.G1
	if ge == 0 {
		goto W
	}
	cO = an
	cP = ax
	cQ = az
	cR = aA
	cS = aB
	cT = aE
	bq = aG
X:
	cU = bo
	cV = av
	w = cO
	cW = aw
	k = cP
	d = aI
	aa = cQ
	j = cR
	n = cS
	cX = aC
	x = cT
	cY = aF
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = m.G1
	if gf == 0 {
		goto Z
	}
	p = cU
	J = cV
	q = cW
	br = cX
	aJ = cY
aa:
	gh = m.G1
	if gh == 0 {
		goto ab
	}
	bv = p
	b2 = J
	aK = w
	b3 = q
	bw = k
	bx = aa
	by = br
ac:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(am == 3) != 0 {
		goto ad
	}
	A = bv
ae:
	g5 = m.G1
	if g5 == 0 {
		goto af
	}
	s = A
	aP = b2
	t = aK
	K = b3
	l = bw
	ad = bx
	ae = by
f:
	hc = m.G1
	if hc == 0 {
		goto ag
	}
	aQ = aP
ah:
	hf = m.G1
	if hf == 0 {
		goto ai
	}
	bE = s
	bF = aQ
	bG = K
aj:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(am == 4) != 0 {
		goto ak
	}
	B = bF
al:
	hT = m.G1
	if hT != 0 {
		goto am
	}
	if B&3 == 0 {
		aq = B
		goto g
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if hU == 0 {
		goto an
	}
	bJ = B + 1
	if bJ&3 == 0 {
		aq = bJ
		goto g
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if hV == 0 {
		aU = bJ
		goto h
	}
	bK = B + 2
	if bK&3 == 0 {
		aq = bK
		goto g
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if hW == 0 {
		aU = bK
		goto h
	}
	dX = 3
	bL = B + dX
	if bL&dX == 0 {
		aq = bL
		goto g
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if hX == 0 {
		aU = bL
		goto h
	}
	ce = B + 4
	if ce&3 != 0 {
		aU = ce
		goto h
	}
	aq = ce
g:
	dY = aq - 5
	dZ = aq - 4
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = 4
	d1 = dY + d0
	cf = dZ + d0
	d2 = *(*int32)(unsafe.Add(a, uint32(cf)))
	d3 = -2139062144
	if (16843008-d2|d2)&d3 == d3 {
		dY = d1
		dZ = cf
		goto ao
	}
	d4 = d1
	cg = cf
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = 1
	d6 = d4 + d5
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if hY != 0 {
		d4 = d6
		cg = cg + d5
		goto ap
	}
	aU = d6
h:
	ch = aU - B
aq:
	d7 = ch
	d8 = j + 1
	d9 = ch + bE
ar:
	ea = bE
	eb = d7
	ec = bG
	ed = d8
	ee = x
	ef = d9
as:
	hZ = m.G1
	if hZ == 0 {
		goto at
	}
	ej = ea
	ek = eb
	el = n
au:
	af = ej
	ag = ek
	P = t
	Q = ec
	C = ef
	D = d
	R = ad
	E = ed
	S = el
	ah = ae
	ai = ee
a:
	h1 = m.G1
	if h1 == 0 {
		goto av
	}
	aV = af
	en = ag
	eo = P
aw:
	h2 = m.G1
	if h2 == 0 {
		goto ax
	}
	es = aV
	et = en
	eu = eo
	ev = Q
ay:
	ew = es
	ex = et
	ey = eu
	ez = ev
	ck = C
	cl = D
	eA = E
	eB = S
az:
	h3 = m.G1
	if h3 != 0 {
		goto aA
	}
	bP = 0
	cm = 4
	cn = bP
	eC = bP
	L = ck
	T = bP
	U = bP
	V = eB
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = h4 + cm
	h5 = *(*int32)(unsafe.Add(a, uint32(co-4)))
	if 0 <= h5 {
		W = L
		X = T
		Y = U
		aj = V
		goto b
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(co+1))))
	if h6 == 0 {
		W = L
		X = T
		Y = U
		aj = V
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	eD = cp - 1
	eE = 255
	if uint32((cp^eD)&eE) <= uint32(eD&eE) {
		W = L
		X = T
		Y = U
		aj = V
		goto b
	}
	switch base.I32_ctz(cp) - 2 {
	case 0, 3:
		goto aC
	case 1, 2:
		goto aD
	default:
		W = L
		X = T
		Y = U
		aj = V
	}
b:
	eK = cm + 12
	eL = eC + 1
	h8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if eL < h8 {
		cm = eK
		cn = cn + 8
		eC = eL
		L = W
		T = X
		U = Y
		V = aj
		goto aB
	}
	eM = eK
	eN = 1
	eO = X
	eP = W
	eQ = base.B2i32(Y != 0)
aE:
	aW = eM
	F = eN
	G = eO
	ar = eP
	as = cl
	v = eA
	H = eQ
i:
	h9 = m.G1
	if h9 == 0 {
		goto aF
	}
	cr = aW
	cs = H
	ct = F
	cu = G
	cv = ar
	cw = as
	cx = v
p:
	ig = m.G1
	if ig == 0 {
		goto aG
	}
	eT = cr
	cy = c
	eU = cs
	eV = ct
	eW = cu
	eX = cx
	eY = i
aH:
	ii = m.G1
	if ii == 0 {
		goto aI
	}
	e0 = Z
aJ:
	g = cy
	ak = eU
	aX = eV
	al = eW
	N = eX
	aY = eY
	aZ = e0
j:
	ik = m.G1
	if ik != 0 {
		goto aK
	}
	if aX == 0 {
		goto aL
	}
	e1 = ak & al
	if N != 0 {
		goto aM
	}
	if e1 != 0 {
		goto aN
	}
	if (ak|al)&1 != 0 {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4703696862291427328
	at = 750000
k:
	ff = 1
	if at <= ff {
		goto aP
	}
	fg = at
aQ:
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = fg
aR:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aZ
	e9 = 0
aS:
	a0 = aY
	a1 = e9
l:
	im = m.G1
	if im == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 80
	fr = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(e)))
	ft = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	iw = *(*int64)(unsafe.Add(a, uint32(e)+24))
	fx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	fy = *(*int32)(unsafe.Add(a, uint32(e)+36))
	fz = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fA = *(*int32)(unsafe.Add(a, uint32(e)+44))
	fB = *(*int32)(unsafe.Add(a, uint32(e)+48))
	fC = *(*int32)(unsafe.Add(a, uint32(e)+52))
	fD = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fE = *(*int32)(unsafe.Add(a, uint32(e)+60))
	fF = *(*int32)(unsafe.Add(a, uint32(e)+64))
	fG = *(*int32)(unsafe.Add(a, uint32(e)+68))
	fH = *(*int32)(unsafe.Add(a, uint32(e)+72))
	fI = *(*int32)(unsafe.Add(a, uint32(e)+76))
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = fs
	bl = fJ
	av = ft
	cD = fu
	aw = fv
	ax = fw
	cz = iw
	ay = fx
	az = fy
	aA = fz
	bT = fA
	aB = fB
	cE = fC
	aC = fD
	cF = fE
	aD = fF
	aE = fG
	aF = fH
	aG = fI
	goto A
c:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = bi
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a7
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = a9
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bb
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bd
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = be
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bf
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = bg
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = bh
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 80
	m.StepsLeft = b
	return 0
B:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	am = fQ
	goto C
D:
	fS = m.G0
	cG = fS - 32
	m.G0 = cG
	cH = *(*int32)(unsafe.Add(a, uint32(au)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(cH)+108))
	an = base.B2i32(fT == 0)
	I = cH
	i = cG
	goto E
F:
	cI = fU
	goto G
H:
	fV = m.G1
	cJ = 0
	if base.B2i32(fV == cJ)|base.B2i32(am == cJ) != 0 {
		goto aU
	}
	bU = bl
aV:
	fY = m.G1
	if fY == 0 {
		goto aW
	}
	c = bU
	goto I
aU:
	cK = 0
	m.StepsLeft = b - 1
	fW = Fn2307(m, 25270731, cK)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		a2 = au
		a3 = bl
		a4 = av
		a5 = an
		a6 = aw
		a7 = ax
		bk = cz
		a8 = ay
		a9 = az
		ba = aA
		bb = bT
		bc = aB
		bd = aC
		be = aD
		bf = aE
		bg = aF
		bh = aG
		bi = cK
		goto c
	}
	bU = fW
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bU
	a0 = i
	a1 = 1
	goto l
J:
	f0 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ix = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	f1 = *(*int32)(unsafe.Add(a, _consts[32]))
	aH = f1
	bQ = ix
	o = f0
	goto K
L:
	cL = f2
	goto M
N:
	m.StepsLeft = b - 1
	f4 = Fn2280(m)
	a = m.M
	b = m.StepsLeft
	cM = 1
	f5 = m.G1
	if f5 == cM {
		a2 = aH
		a3 = c
		a4 = av
		a5 = an
		a6 = aw
		a7 = ax
		bk = bQ
		a8 = ay
		a9 = az
		ba = aA
		bb = o
		bc = aB
		bd = aC
		be = aD
		bf = aE
		bg = aF
		bh = aG
		bi = cM
		goto c
	}
	bm = f4
	goto O
P:
	f7 = base.B2i32(bm == 0)
	if bm == 0 {
		bn = f7
		goto o
	}
	a0 = i
	a1 = 7
	goto l
Q:
	bj = bQ
	goto R
S:
	m.StepsLeft = b - 1
	ga = Fn2286(m, bj)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		a2 = bn
		a3 = c
		a4 = av
		a5 = an
		a6 = aw
		a7 = ax
		bk = bj
		a8 = ay
		a9 = az
		ba = aA
		bb = o
		bc = aB
		bd = aC
		be = aD
		bf = aE
		bg = aF
		bh = aG
		bi = 2
		goto c
	}
	aI = ga
	goto T
U:
	if aI == 0 {
		a0 = i
		a1 = 7
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aI
	cN = 0
	gd = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = base.B2i32(cN < gd)
	Z = cN
	goto V
W:
	if bo != 0 {
		ao = 0
		cO = ao
		cP = ao
		cQ = ao
		cR = ao
		cS = ao
		cT = ao
		bq = o + 1
		goto X
	}
	bp = 0
	aW = bo
	F = 1
	G = bp
	ar = bp
	as = aI
	v = bp
	H = bp
	goto i
Z:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = cZ + w*12
	gg = *(*int32)(unsafe.Add(a, uint32(bV)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+4)))
	p = gg
	J = bV
	q = c0
	br = base.B2i32(c0 == 64)
	aJ = cZ
	goto aa
ab:
	if br != 0 {
		s = p
		aP = J
		t = w
		K = q
		l = k
		ad = aa
		ae = br
		goto f
	}
	ab = base.B2i32(q != 2)
	if base.B2i32(ab == 0)&base.B2i32(o <= p) != 0 {
		s = p
		aP = J
		t = w
		K = q
		l = k
		ad = aa
		ae = ab
		goto f
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(J)+5)))
	if gi == 0 {
		af = p
		ag = J
		P = w
		Q = q
		C = k
		D = d
		R = aa
		E = j
		S = n
		ah = ab
		ai = x
		goto a
	}
	gj = base.B2i32(p < 0)
	if p < 0 {
		goto d
	}
	if o <= p {
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(I)+96))
	switch gk - 65 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
d:
	c1 = 0
	c2 = base.B2i32(aa == c1)
	if c2 == c1 {
		goto aZ
	}
	if gj&base.B2i32(ab == 0) != 0 {
		bZ = w
		dd = q
		de = ab
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = w + 1
	if bW < c3 {
		goto a0
	}
	bY = c3
	da = J
	db = bW
a1:
	bu = 0
	dc = base.B2i32(bu < bY)
	if bu < bY {
		ew = dc
		ex = da
		ey = db
		ez = bu
		ck = k
		cl = d
		eA = j
		eB = n
		goto az
	}
	aW = dc
	F = 1
	G = bu
	ar = k
	as = d
	v = j
	H = 0
	goto i
r:
	dn = k + d
	if dk == 65 {
		goto a2
	}
	b1 = 71
a3:
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	do = k + 1
	bv = d + do
	b2 = dn
	aK = dj
	b3 = b1
	bw = do
	bx = dl
	by = dm
	goto ac
s:
	gl = *(*int32)(unsafe.Add(a, uint32(I)+24))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gl+p))))
	if gm == 0 {
		di = p
		dj = w
		dk = q
		dl = aa
		dm = ab
		goto r
	}
	goto d
aX:
	if 2 <= uint32((q-65)&255) {
		goto d
	}
	goto s
aY:
	if q != 66 {
		goto d
	}
	goto s
aZ:
	af = c2
	ag = J
	P = w
	Q = q
	C = k
	D = d
	R = 1
	E = j
	S = n
	ah = ab
	ai = x
	goto a
q:
	gs = 61
	*(*uint8)(unsafe.Add(a, uint32(k+d))) = uint8(gs)
	b0 = 1
	df = bZ << 3
	gt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dg = df + gt
	dh = n + b0
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	af = dg
	ag = df
	P = bZ
	Q = dd
	C = k + b0
	D = d
	R = b0
	E = j
	S = dh
	ah = de
	ai = x
	goto a
a0:
	O = J + 17
	ac = bW
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(O-5)))
	bs = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(O-1))))
	if z != 2 {
		goto a5
	}
	c5 = base.B2i32(o <= y)
	if o <= y {
		s = y
		aP = O
		t = ac
		K = z
		l = k
		ad = bs
		ae = c5
		goto f
	}
	bt = c5
a6:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if gn == 0 {
		goto a7
	}
	if y < 0 {
		goto e
	}
	if o <= y {
		goto e
	}
	gp = *(*int32)(unsafe.Add(a, uint32(I)+96))
	switch gp - 65 {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	}
e:
	c6 = base.B2i32(z != 2)
	c7 = 0
	if base.B2i32(c6 == c7)&base.B2i32(y < c7) != 0 {
		bZ = ac
		dd = c6
		de = bt
		goto q
	}
	c8 = O + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = ac + 1
	if bX < c9 {
		O = c8
		ac = bX
		goto a4
	}
	bY = c9
	da = c8
	db = bX
	goto a1
a5:
	c4 = base.B2i32(z == 64)
	if z == 64 {
		s = y
		aP = O
		t = ac
		K = z
		l = k
		ad = bs
		ae = c4
		goto f
	}
	bt = c4
	goto a6
a7:
	af = y
	ag = O
	P = ac
	Q = z
	C = k
	D = d
	R = bs
	E = j
	S = n
	ah = bt
	ai = x
	goto a
t:
	gq = *(*int32)(unsafe.Add(a, uint32(I)+24))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq+y))))
	if gr != 0 {
		goto e
	}
	di = y
	dj = ac
	dk = z
	dl = bs
	dm = bt
	goto r
a9:
	if z != 66 {
		goto e
	}
	goto t
a8:
	if 1 < uint32((z-65)&255) {
		goto e
	}
	goto t
a2:
	b1 = 76
	goto a3
ad:
	b4 = 0
	gv = m.G1
	if gv == 2 {
		goto ba
	}
	bz = 6
	aM = bv
	b5 = 25297494
	bA = i
	dp = b4
bb:
	gF = m.G1
	if gF == 2 {
		goto bc
	}
	dq = b4
bd:
	gM = m.G1
	if gM == 0 {
		goto be
	}
	r = dp
	ds = b4
bf:
	gO = m.G1
	if gO == 0 {
		goto bg
	}
	b6 = bz
bh:
	gP = m.G1
	du = 0
	if base.B2i32(gP == du)|base.B2i32(dq == du) != 0 {
		goto bi
	}
bj:
	gR = m.G1
	if gR == 0 {
		goto bk
	}
u:
	gU = m.G1
	if gU == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	g4 = m.G1
	if g4 == 1 {
		a2 = bv
		a3 = c
		a4 = b2
		a5 = aK
		a6 = b3
		a7 = bw
		bk = bj
		a8 = d
		a9 = bx
		ba = j
		bb = o
		bc = n
		bd = by
		be = Z
		bf = x
		bg = aJ
		bh = bq
		bi = 3
		goto c
	}
	A = dv
	goto ae
ba:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 20
	gz = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(aL)))
	gB = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	bz = gA
	aM = gB
	b5 = gC
	bA = gD
	dp = gE
	goto bb
bm:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = b6
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = r
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 20
	dv = 0
	goto v
bc:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	dq = gL
	goto bd
be:
	gN = m.G0
	dr = gN - 32
	m.G0 = dr
	r = dr
	ds = base.B2i32(bz <= 0)
	goto bf
bg:
	if ds != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bz
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dt
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(dt)
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aM
	b6 = r + 8
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn2291(m, b6, b5, bA)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		goto bm
	}
	goto bj
bk:
	gS = *(*int32)(unsafe.Add(a, uint32(r)+24))
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+gS))) = uint8(gT)
	goto u
bl:
	m.G0 = r + 32
	dv = aM
	goto v
af:
	if A&3 == 0 {
		ap = A
		goto m
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if g6 == 0 {
		goto bn
	}
	bB = A + 1
	if bB&3 == 0 {
		ap = bB
		goto m
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if g7 == 0 {
		aO = bB
		goto n
	}
	bC = A + 2
	if bC&3 == 0 {
		ap = bC
		goto m
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if g8 == 0 {
		aO = bC
		goto n
	}
	dw = 3
	bD = A + dw
	if bD&dw == 0 {
		ap = bD
		goto m
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if g9 == 0 {
		aO = bD
		goto n
	}
	b7 = A + 4
	if b7&3 != 0 {
		aO = b7
		goto n
	}
	ap = b7
m:
	dx = ap - 5
	dy = ap - 4
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = 4
	dA = dx + dz
	b8 = dy + dz
	dB = *(*int32)(unsafe.Add(a, uint32(b8)))
	dC = -2139062144
	if (16843008-dB|dB)&dC == dC {
		dx = dA
		dy = b8
		goto bo
	}
	dD = dA
	b9 = b8
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = 1
	dF = dD + dE
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if ha != 0 {
		dD = dF
		b9 = b9 + dE
		goto bp
	}
	aO = dF
n:
	ca = aO - A
bq:
	dG = aK << 3
	hb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dH = dG + hb
	dI = 1
	dJ = n + dI
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ
	af = ca
	ag = dH
	P = aK
	Q = dG
	C = bw
	D = ca + d
	R = bx
	E = j + dI
	S = dJ
	ah = by
	ai = x
	goto a
bn:
	ca = 0
	goto bq
ag:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+t*12)+5)))
	hd = base.B2i32(dK == 0)
	if dK == 0 {
		cr = s
		cs = hd
		ct = t
		cu = K
		cv = l
		cw = d
		cx = j
		goto p
	}
	he = base.B2i32(s < 0)
	if s < 0 {
		cr = s
		cs = he
		ct = t
		cu = K
		cv = l
		cw = d
		cx = j
		goto p
	}
	aQ = base.B2i32(s != bq)
	goto ah
ai:
	if aQ != 0 {
		hh = 77
		*(*uint8)(unsafe.Add(a, uint32(l+d))) = uint8(hh)
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
		dP = l + 1
		bE = dP
		bF = d + dP
		bG = i + 16
		goto aj
	}
	dL = 0
	dM = base.B2i32(x == dL)
	if dM != dL {
		dN = l + d
		hg = 114
		*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(hg)
		dO = 1
		ea = dN
		eb = aQ
		ec = K
		ed = j
		ee = dO
		ef = l + dO
		goto as
	}
	af = dM
	ag = aQ
	P = t
	Q = K
	C = l
	D = d
	R = ad
	E = j
	S = n
	ah = ae
	ai = 1
	goto a
ak:
	cb = 0
	hj = m.G1
	if hj == 2 {
		goto br
	}
	bH = 6
	aS = bF
	cc = 25297494
	bI = bG
	dQ = cb
bs:
	ht = m.G1
	if ht == 2 {
		goto bt
	}
	dR = cb
bu:
	hA = m.G1
	if hA == 0 {
		goto bv
	}
	u = dQ
	dT = cb
bw:
	hC = m.G1
	if hC == 0 {
		goto bx
	}
	cd = bH
by:
	hD = m.G1
	dV = 0
	if base.B2i32(hD == dV)|base.B2i32(dR == dV) != 0 {
		goto bz
	}
bA:
	hF = m.G1
	if hF == 0 {
		goto bB
	}
w:
	hI = m.G1
	if hI == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hS = m.G1
	if hS == 1 {
		a2 = bE
		a3 = c
		a4 = bF
		a5 = t
		a6 = bG
		a7 = l
		bk = bj
		a8 = d
		a9 = ad
		ba = j
		bb = o
		bc = n
		bd = ae
		be = Z
		bf = x
		bg = aJ
		bh = bq
		bi = 4
		goto c
	}
	B = dW
	goto al
br:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 20
	hn = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(aR)))
	hp = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	bH = ho
	aS = hp
	cc = hq
	bI = hr
	dQ = hs
	goto bs
bD:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cd
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = u
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 20
	dW = 0
	goto x
bt:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	dR = hz
	goto bu
bv:
	hB = m.G0
	dS = hB - 32
	m.G0 = dS
	u = dS
	dT = base.B2i32(bH <= 0)
	goto bw
bx:
	if dT != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bH
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = dU
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(dU)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aS
	cd = u + 8
	goto by
bz:
	m.StepsLeft = b - 1
	Fn2291(m, cd, cc, bI)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		goto bD
	}
	goto bA
bB:
	hG = *(*int32)(unsafe.Add(a, uint32(u)+24))
	hH = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+hG))) = uint8(hH)
	goto w
bC:
	m.G0 = u + 32
	dW = aS
	goto x
am:
	d7 = B
	d8 = j
	d9 = l
	goto ar
an:
	ch = 0
	goto aq
at:
	eg = t << 3
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ci = eg + h0
	eh = 1
	*(*uint8)(unsafe.Add(a, uint32(ci)+4)) = uint8(eh)
	ei = n + eh
	*(*int32)(unsafe.Add(a, uint32(ci))) = ei
	ej = ci
	ek = eg
	el = ei
	goto au
av:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = P + 1
	em = base.B2i32(bN < bM)
	if bN < bM {
		cU = bM
		cV = em
		w = bN
		cW = Q
		k = C
		d = D
		aa = R
		j = E
		n = S
		cX = ah
		x = ai
		cY = aJ
		goto Y
	}
	aV = bM
	en = em
	eo = bN
	goto aw
ax:
	cj = 0
	if R != 0 {
		goto bE
	}
	eq = 1
	bO = 0
	er = base.B2i32(aV <= bO)
	if aV <= bO {
		aW = er
		F = eq
		G = cj
		ar = C
		as = D
		v = E
		H = bO
		goto i
	}
	es = er
	et = bO
	eu = eq
	ev = cj
	goto ay
bE:
	ep = 0
	aW = aV
	F = ep
	G = cj
	ar = C
	as = D
	v = E
	H = ep
	goto i
aA:
	eM = ew
	eN = ey
	eO = ez
	eP = ck
	eQ = ex
	goto aE
y:
	*(*uint8)(unsafe.Add(a, uint32(L+cl))) = uint8(eH)
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eI = 1
	eJ = V + eI
	*(*int32)(unsafe.Add(a, uint32(cn+h7))) = eJ
	W = L + eI
	X = eF
	Y = eG
	aj = eJ
	goto b
aC:
	if T != 0 {
		goto bF
	}
	eF = 1
	eG = U
	eH = 62
	goto y
aD:
	if U == 0 {
		eF = T
		eG = 1
		eH = 60
		goto y
	}
	W = L
	X = T
	Y = 1
	aj = V
	goto b
bF:
	W = L
	X = 1
	Y = U
	aj = V
	goto b
aF:
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(ar+as))) = uint8(ia)
	ib = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ib != 1 {
		g = c
		ak = H
		aX = F
		al = G
		N = v
		aY = i
		aZ = Z
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(cq)))
	ic = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if base.B2i32(eR == ic+1)&base.B2i32(0 < v) != 0 {
		eT = cq
		cy = c
		eU = H
		eV = F
		eW = G
		eX = v
		eY = i
		goto aH
	}
	if eR != -1 {
		g = c
		ak = H
		aX = F
		al = G
		N = v
		aY = i
		aZ = Z
		goto j
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+4)))
	if id != 0 {
		goto bG
	}
	eS = 64
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	g = c
	ak = H
	aX = F
	al = G
	N = v
	aY = i
	aZ = eS
	goto j
bG:
	ie = *(*int32)(unsafe.Add(a, uint32(I)+60))
	if ie != 0 {
		g = c
		ak = H
		aX = F
		al = G
		N = v
		aY = i
		aZ = Z
		goto j
	}
	eS = 192
	goto bH
aG:
	ih = 0
	*(*uint8)(unsafe.Add(a, uint32(cv+cw))) = uint8(ih)
	a0 = i
	a1 = 19
	goto l
aI:
	*(*int32)(unsafe.Add(a, uint32(cy)+32)) = 1
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+4)))
	if ij != 0 {
		goto bI
	}
	eZ = 32
bJ:
	e0 = eZ
	goto aJ
bI:
	eZ = 160
	goto bJ
aK:
	e9 = g
	goto aS
aL:
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 1
	if N != 0 {
		goto bK
	}
	fh = float64(25)
bL:
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = fh
	il = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = il | 1
	goto aR
bK:
	fh = float64(25000)
	goto bL
aM:
	if e1 != 0 {
		goto bM
	}
	if (ak|al)&1 != 0 {
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4677104761256804352
bO:
	bR = float64(50000)
bP:
	cA = base.I64_trunc_sat_f64_s(base.F64_div(bR, float64(40)))
	if N < 2 {
		at = cA
		goto k
	}
	e2 = N - 1
	e3 = 3
	e4 = e2 & e3
	if uint32(e3) <= uint32(N-2) {
		goto bQ
	}
	fb = cA
	fj = bR
bR:
	e7 = e4
	fc = fb
	fk = fj
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = base.I64_div_s(fc, int64(2))
	fl = base.F64_mul(fk, float64(2.5))
	e8 = e7 - 1
	if e8 != 0 {
		e7 = e8
		fc = fd
		fk = fl
		goto bS
	}
	fe = fd
	fm = fl
bT:
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = fm
	at = fe
	goto k
bM:
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4677104761256804352
	goto bO
bN:
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4675386774338404352
	bR = float64(37500)
	goto bP
bQ:
	e5 = e2 & -4
	fa = cA
	fi = bR
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = base.I64_div_s(fa, int64(16))
	bS = float64(2.5)
	cC = base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(fi, bS), bS), bS), bS)
	e6 = e5 - 4
	if e6 != 0 {
		e5 = e6
		fa = cB
		fi = cC
		goto bU
	}
	if e4 == 0 {
		fe = cB
		fm = cC
		goto bT
	}
	fb = cB
	fj = cC
	goto bR
aN:
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4694689663036686336
	at = 187500
	goto k
aO:
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4702086249555427328
	at = 562500
	goto k
aP:
	fg = ff
	goto aQ
aT:
	m.G0 = a0 + 32
	m.StepsLeft = b
	return a1
}
func Fn3785(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, dp, dq, dr, ds, dt, v, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, w, bP, a6, a7, a8, a9, ba, bb, bc, bd, dE, dF, dG, dH, dI int32
	var dJ, dK, d, dL, dM, ah, dN, bQ, q, bR, bS, bT, x, O, bU, t int32
	var e, dO, be, bV, B, C, ai, c, dP, dQ, aj, dR, dS, ak, dT, bW int32
	var dU, dV, bf, dW, dX, dY, dZ, d0, bX, bY, bZ, bg, d1, d2, al, d3 int32
	var b0, d4, P, z, d5, b1, b2, D, am, d6, d7, an, d8, d9, ao, ea int32
	var eb, ec, bh, ed, ee, b3, ef, eg, b4, b5, b6, b7, bi, eh, ei, ap int32
	var ej, ek, b8, Q, el, b9, E, aq, em, en, ar, eo, ep, as, eq, er int32
	var es, bj, et, eu, ca, ev, ew, cb, cc, cd, ce, bk, ex, ey, at, ez int32
	var eA, bl, cf, eB, cg, au, s, eC, bm, bn, bo, eD, ch, av, bp, bq int32
	var eE, ci, cj, F, R, br, ck, cl, eF, cm, G, H, eG, eH, aw, eI int32
	var eJ, ax, eK, eL, eM, bs, eN, eO, cn, eP, eQ, co, cp, cq, cr, bt int32
	var eR, eS, ay, eT, eU, eV, eW, cs, S, bu, eX, ct, az, cu, cv, cw int32
	var cx, cy, aA, aB, aC, aD, eY, eZ, aE, e0, e1, aF, e2, e3, e4, bv int32
	var e5, e6, cz, e7, e8, cA, cB, cC, cD, bw, e9, fa, aG, fb, fc, bx int32
	var T, aH, U, V, fd, cE, aI, r, fe, cF, aJ, by, ff, cG, cH, I int32
	var W, bz, cI, cJ, fg, cK, J, K, fh, fi, aK, fj, fk, aL, fl, fm int32
	var fn, bA, fo, fp, cL, fq, fr, cM, cN, cO, cP, bB, fs, ft, aM, fu int32
	var fv, fw, fx, cQ, X, bC, fy, cR, aN, cS, cT, cU, cV, cW, aO, aP int32
	var aQ, aR, fz, fA, aS, fB, fC, aT, fD, fE, fF, bD, fG, fH, cX, fI int32
	var fJ, cY, cZ, c0, c1, bE, fK, fL, aU, fM, fN, c2, c3, Y, Z, aa int32
	var fO, c4, L, aV, fP, fQ, aW, fR, fS, aX, fT, fU, fV, bF, fW, fX int32
	var c5, fY, fZ, c6, c7, c8, c9, bG, f0, f1, aY, f2, f3, bH, bI, f4 int32
	var aZ, da, db, dc, dd, de, df, dg, ab, ac, ad, ae, af, ag, f5, dh int32
	var N, A, a0, f6, f7, a1, f8, f9, a2, ga, gb, gc, bJ, gd, ge, gf int32
	var gg, gh, di, dj, dk, bK, gi, gj, a3, gk, gl, bL, bM, gm, dl, gn int32
	var a4, gp, gq, a5, gr, gs, gt, bN, gu, gv, gw, gx, gy, dm, dn, do int32
	var gz, gA, bO, gB, gC, f, g, h, i, j, k, l, n, o, p, gD int32
	var gE, gF, gG, gH, gI, y, gJ, gK, gL int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dX, dZ, ee, ef, eu, ev, eO, eP, e6, e7, fp, fq, fH, fI, fX, fY
	_, _, _, _ = ge, gg, gv, gx
	u = 0
	dp = m.G1
	if dp == 2 {
		goto d
	}
	w = l0
	bP = u
	a6 = u
	a7 = u
	a8 = u
	a9 = u
	ba = u
	bb = u
	bc = u
	bd = u
e:
	dE = m.G1
	if dE == 2 {
		goto f
	}
	d = u
g:
	dL = m.G1
	if dL == 0 {
		goto h
	}
	ah = bP
i:
	dN = m.G1
	if dN == 0 {
		goto j
	}
	bQ = bc
	q = bd
k:
	bR = ah
	bS = a6
	bT = a7
	x = a8
	O = a9
	bU = ba
	t = bb
	e = bQ
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = m.G1
	if dO == 0 {
		goto m
	}
	B = bR
	C = bS
	ai = bT
	c = bU
n:
	dP = m.G1
	if dP == 0 {
		goto o
	}
	aj = ai
p:
	dR = m.G1
	if dR == 0 {
		goto q
	}
	ak = aj
r:
	dT = m.G1
	bW = 0
	if base.B2i32(dT == bW)|base.B2i32(d == bW) != 0 {
		goto s
	}
	bf = O
t:
	dW = m.G1
	if dW == 0 {
		goto u
	}
	bY = ak
v:
	bZ = bY
	bg = bf
w:
	d1 = m.G1
	if d1 == 0 {
		goto x
	}
	al = bZ
y:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
A:
	P = al
	z = bg
B:
	d5 = m.G1
	if d5 == 0 {
		goto C
	}
	D = B
	am = C
D:
	d6 = m.G1
	if d6 == 0 {
		goto E
	}
	an = am
F:
	d8 = m.G1
	if d8 == 0 {
		goto G
	}
	ao = an
H:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 2) != 0 {
		goto I
	}
	bh = ao
J:
	ed = m.G1
	if ed == 0 {
		goto K
	}
	b5 = bh
	b6 = P
L:
	b7 = b5
	bi = b6
M:
	eh = m.G1
	if eh == 0 {
		goto N
	}
	ap = b7
O:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 3) != 0 {
		goto P
	}
Q:
	b8 = ap
	Q = bi
R:
	el = m.G1
	if el == 0 {
		goto S
	}
	E = D
	aq = b8
T:
	em = m.G1
	if em == 0 {
		goto U
	}
	ar = aq
V:
	eo = m.G1
	if eo == 0 {
		goto W
	}
	as = ar
X:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 4) != 0 {
		goto Y
	}
	bj = as
Z:
	et = m.G1
	if et == 0 {
		goto aa
	}
	cc = bj
	cd = Q
ab:
	ce = cc
	bk = cd
ac:
	ex = m.G1
	if ex == 0 {
		goto ad
	}
	at = ce
ae:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(d == 5) != 0 {
		goto af
	}
ag:
	bl = at
	cf = bk
ah:
	eB = m.G1
	if eB == 0 {
		goto ai
	}
	au = E
	s = cf
aj:
	eC = m.G1
	if eC == 0 {
		goto ak
	}
	av = au
	bp = bl
	bq = x
al:
	eE = m.G1
	if eE == 0 {
		goto am
	}
	ci = av
	cj = bp
an:
	F = ci
	R = cj
	br = bq
	ck = z
	cl = t
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = m.G1
	if eF == 0 {
		goto ap
	}
	G = ck
	H = cl
aq:
	eG = m.G1
	if eG == 0 {
		goto ar
	}
	aw = br
as:
	eI = m.G1
	if eI == 0 {
		goto at
	}
	ax = aw
au:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(d == 6) != 0 {
		goto av
	}
	bs = ax
aw:
	eN = m.G1
	if eN == 0 {
		goto ax
	}
	cp = bs
	cq = H
ay:
	cr = cp
	bt = cq
az:
	eR = m.G1
	if eR == 0 {
		goto aA
	}
	ay = cr
aB:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 7) != 0 {
		goto aC
	}
aD:
	eV = m.G1
	if eV == 0 {
		goto aE
	}
	cs = ay
aF:
	S = cs
	bu = bt
aG:
	eX = m.G1
	if eX == 0 {
		goto aH
	}
	cv = F
	cw = R
	cx = G
aI:
	cy = cv
	aA = cw
	aB = S
	aC = cx
	aD = bu
aJ:
	eY = m.G1
	if eY == 0 {
		goto aK
	}
	aE = cy
aL:
	e0 = m.G1
	if e0 == 0 {
		goto aM
	}
	aF = aE
aN:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(d == 8) != 0 {
		goto aO
	}
	bv = aF
aP:
	e5 = m.G1
	if e5 == 0 {
		goto aQ
	}
	cB = bv
	cC = aA
aR:
	cD = cB
	bw = cC
aS:
	e9 = m.G1
	if e9 == 0 {
		goto aT
	}
	aG = cD
aU:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 9) != 0 {
		goto aV
	}
aW:
	bx = aG
	T = bw
	aH = aB
	U = aC
	V = aD
c:
	fd = m.G1
	if fd == 0 {
		goto aX
	}
	aI = bx
	r = s
aY:
	fe = m.G1
	if fe == 0 {
		goto aZ
	}
	aJ = aI
	by = aH
a0:
	ff = m.G1
	if ff == 0 {
		goto a1
	}
	cG = aJ
	cH = T
a2:
	I = cG
	W = cH
	bz = by
	cI = U
	cJ = V
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = m.G1
	if fg == 0 {
		goto a4
	}
	J = cI
	K = cJ
a5:
	fh = m.G1
	if fh == 0 {
		goto a6
	}
	aK = bz
a7:
	fj = m.G1
	if fj == 0 {
		goto a8
	}
	aL = aK
a9:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 10) != 0 {
		goto ba
	}
	bA = aL
bb:
	fo = m.G1
	if fo == 0 {
		goto bc
	}
	cN = bA
	cO = K
bd:
	cP = cN
	bB = cO
be:
	fs = m.G1
	if fs == 0 {
		goto bf
	}
	aM = cP
bg:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(d == 11) != 0 {
		goto bh
	}
bi:
	fw = m.G1
	if fw == 0 {
		goto bj
	}
	cQ = aM
bk:
	X = cQ
	bC = bB
bl:
	fy = m.G1
	if fy == 0 {
		goto bm
	}
	cT = I
	cU = W
	cV = J
bn:
	cW = cT
	aO = cU
	aP = X
	aQ = cV
	aR = bC
bo:
	fz = m.G1
	if fz == 0 {
		goto bp
	}
	aS = cW
bq:
	fB = m.G1
	if fB == 0 {
		goto br
	}
	aT = aS
bs:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 12) != 0 {
		goto bt
	}
	bD = aT
bu:
	fG = m.G1
	if fG == 0 {
		goto bv
	}
	cZ = bD
	c0 = aO
bw:
	c1 = cZ
	bE = c0
bx:
	fK = m.G1
	if fK == 0 {
		goto by
	}
	aU = c1
bz:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 13) != 0 {
		goto bA
	}
bB:
	c2 = aU
	c3 = bE
	Y = aP
	Z = aQ
	aa = aR
bC:
	fO = m.G1
	if fO == 0 {
		goto bD
	}
	L = c2
	aV = c3
bE:
	fP = m.G1
	if fP == 0 {
		goto bF
	}
	aW = aV
bG:
	fR = m.G1
	if fR == 0 {
		goto bH
	}
	aX = aW
bI:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(d == 14) != 0 {
		goto bJ
	}
	bF = aX
bK:
	fW = m.G1
	if fW == 0 {
		goto bL
	}
	c7 = bF
	c8 = r
bM:
	c9 = c7
	bG = c8
bN:
	f0 = m.G1
	if f0 == 0 {
		goto bO
	}
	aY = c9
bP:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 15) != 0 {
		goto bQ
	}
bR:
	bH = aY
	bI = bG
bS:
	f4 = m.G1
	if f4 == 0 {
		goto bT
	}
	dc = L
	dd = e
bU:
	de = dc
	df = bH
	dg = bI
	ab = Y
	ac = Z
	ad = c
	ae = aa
	af = dd
	ag = q
bV:
	f5 = m.G1
	if f5 == 0 {
		goto bW
	}
	N = de
	A = df
	a0 = dg
bX:
	f6 = m.G1
	if f6 == 0 {
		goto bY
	}
	a1 = a0
bZ:
	f8 = m.G1
	if f8 == 0 {
		goto b0
	}
	a2 = a1
b1:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(d == 16) != 0 {
		goto b2
	}
	bJ = ac
b3:
	gd = m.G1
	if gd == 0 {
		goto b4
	}
	dj = a2
b5:
	dk = dj
	bK = bJ
b6:
	gi = m.G1
	if gi == 0 {
		goto b7
	}
	a3 = dk
b8:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(d == 17) != 0 {
		goto b9
	}
ca:
	bL = a3
	bM = bK
cb:
	gm = m.G1
	if gm == 0 {
		goto cc
	}
	a4 = N
cd:
	gp = m.G1
	if gp == 0 {
		goto ce
	}
	a5 = a4
cf:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(d == 18) != 0 {
		goto cg
	}
	bN = a5
ch:
	gu = m.G1
	if gu == 0 {
		goto ci
	}
	dn = bN
cj:
	do = dn
ck:
	gz = m.G1
	if gz == 0 {
		goto cl
	}
	bO = do
cm:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(d == 19) != 0 {
		goto cn
	}
b:
	m.StepsLeft = b
	return
d:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 40
	dt = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(v)))
	dv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dA = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dB = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dC = *(*int32)(unsafe.Add(a, uint32(v)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = du
	bP = dD
	a6 = dv
	a7 = dw
	a8 = dx
	a9 = dy
	ba = dz
	bb = dA
	bc = dB
	bd = dC
	goto e
a:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = p
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = o
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 40
	m.StepsLeft = b
	return
f:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	d = dK
	goto g
h:
	if w == 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(w)+52))
	ah = base.B2i32(dM <= 0)
	goto i
j:
	if ah != 0 {
		de = ah
		df = a6
		dg = a7
		ab = a8
		ac = a9
		ad = ba
		ae = bb
		af = bc
		ag = bd
		goto bV
	}
	bQ = 0
	q = w + 80
	goto k
m:
	be = q + e*104
	bV = *(*int32)(unsafe.Add(a, uint32(be)+72))
	B = be + 72
	C = bV
	ai = base.B2i32(bV == 0)
	c = be
	goto n
o:
	if ai != 0 {
		P = ai
		z = O
		goto B
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[26]))
	aj = base.B2i32(dQ == 0)
	goto p
q:
	if aj != 0 {
		bZ = aj
		bg = O
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, _consts[27]))
	ak = dS
	goto r
s:
	m.StepsLeft = b - 1
	dU = m.T0[ak].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		f = B
		g = C
		h = ak
		i = x
		j = O
		k = c
		l = t
		n = e
		o = q
		p = 0
		goto a
	}
	bf = dU
	goto t
u:
	dX = 28484728
	dY = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = dY - bf
	dZ = 28484764
	d0 = *(*int32)(unsafe.Add(a, _consts[29]))
	bX = d0 - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = bX
	bY = bX
	goto v
x:
	d2 = *(*int32)(unsafe.Add(a, _consts[30]))
	al = d2
	goto y
z:
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	d4 = m.G1
	if d4 == b0 {
		f = B
		g = C
		h = al
		i = x
		j = bg
		k = c
		l = t
		n = e
		o = q
		p = b0
		goto a
	}
	goto A
C:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b1
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = b2
	am = base.B2i32(b2 == b1)
	goto D
E:
	if am != 0 {
		b8 = am
		Q = P
		goto R
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[26]))
	an = base.B2i32(d7 == 0)
	goto F
G:
	if an != 0 {
		b7 = an
		bi = P
		goto M
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[27]))
	ao = d9
	goto H
I:
	m.StepsLeft = b - 1
	eb = m.T0[ao].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		f = D
		g = ao
		h = P
		i = x
		j = z
		k = c
		l = t
		n = e
		o = q
		p = 2
		goto a
	}
	bh = eb
	goto J
K:
	ee = 28484728
	b3 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b3 - bh
	ef = 28484764
	eg = *(*int32)(unsafe.Add(a, _consts[29]))
	b4 = eg - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = b4
	b5 = b4
	b6 = b3
	goto L
N:
	ei = *(*int32)(unsafe.Add(a, _consts[30]))
	ap = ei
	goto O
P:
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		f = D
		g = ap
		h = bi
		i = x
		j = z
		k = c
		l = t
		n = e
		o = q
		p = 3
		goto a
	}
	goto Q
S:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = b9
	aq = base.B2i32(b9 == 0)
	goto T
U:
	if aq != 0 {
		bl = aq
		cf = Q
		goto ah
	}
	en = *(*int32)(unsafe.Add(a, _consts[26]))
	ar = base.B2i32(en == 0)
	goto V
W:
	if ar != 0 {
		ce = ar
		bk = Q
		goto ac
	}
	ep = *(*int32)(unsafe.Add(a, _consts[27]))
	as = ep
	goto X
Y:
	m.StepsLeft = b - 1
	er = m.T0[as].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		f = E
		g = as
		h = Q
		i = x
		j = z
		k = c
		l = t
		n = e
		o = q
		p = 4
		goto a
	}
	bj = er
	goto Z
aa:
	eu = 28484728
	ca = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = ca - bj
	ev = 28484764
	ew = *(*int32)(unsafe.Add(a, _consts[29]))
	cb = ew - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = cb
	cc = cb
	cd = ca
	goto ab
ad:
	ey = *(*int32)(unsafe.Add(a, _consts[30]))
	at = ey
	goto ae
af:
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		f = E
		g = at
		h = bk
		i = x
		j = z
		k = c
		l = t
		n = e
		o = q
		p = 5
		goto a
	}
	goto ag
ai:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	au = base.B2i32(cg == 0)
	s = cg
	goto aj
ak:
	if au != 0 {
		bx = au
		T = bl
		aH = x
		U = z
		V = t
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = 1
	bo = bm - bn
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	eD = base.B2i32(bn < bm)
	if bn < bm {
		bx = eD
		T = bo
		aH = x
		U = z
		V = t
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(s)+4))
	av = base.B2i32(ch <= 0)
	bp = bo
	bq = ch
	goto al
am:
	if av != 0 {
		cy = av
		aA = bp
		aB = bq
		aC = z
		aD = t
		goto aJ
	}
	ci = s + 8
	cj = 0
	goto an
ap:
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	G = cm
	H = base.B2i32(cm == 0)
	goto aq
ar:
	if H != 0 {
		S = br
		bu = H
		goto aG
	}
	eH = *(*int32)(unsafe.Add(a, _consts[26]))
	aw = base.B2i32(eH == 0)
	goto as
at:
	if aw != 0 {
		cr = aw
		bt = H
		goto az
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[27]))
	ax = eJ
	goto au
av:
	m.StepsLeft = b - 1
	eL = m.T0[ax].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		f = F
		g = R
		h = s
		i = ax
		j = G
		k = c
		l = H
		n = e
		o = q
		p = 6
		goto a
	}
	bs = eL
	goto aw
ax:
	eO = 28484728
	cn = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = cn - bs
	eP = 28484764
	eQ = *(*int32)(unsafe.Add(a, _consts[29]))
	co = eQ - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = co
	cp = co
	cq = cn
	goto ay
aA:
	eS = *(*int32)(unsafe.Add(a, _consts[30]))
	ay = eS
	goto aB
aC:
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		f = F
		g = R
		h = s
		i = ay
		j = G
		k = c
		l = bt
		n = e
		o = q
		p = 7
		goto a
	}
	goto aD
aE:
	eW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cs = eW
	goto aF
aH:
	ct = F + 4
	az = R + 1
	cu = base.B2i32(az < S)
	if az < S {
		F = ct
		R = az
		br = S
		ck = cu
		cl = bu
		goto ao
	}
	cv = ct
	cw = az
	cx = cu
	goto aI
aK:
	eZ = *(*int32)(unsafe.Add(a, _consts[26]))
	aE = base.B2i32(eZ == 0)
	goto aL
aM:
	if aE != 0 {
		cD = aE
		bw = aA
		goto aS
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[27]))
	aF = e1
	goto aN
aO:
	m.StepsLeft = b - 1
	e3 = m.T0[aF].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		f = aF
		g = aA
		h = s
		i = aB
		j = aC
		k = c
		l = aD
		n = e
		o = q
		p = 8
		goto a
	}
	bv = e3
	goto aP
aQ:
	e6 = 28484728
	cz = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = cz - bv
	e7 = 28484764
	e8 = *(*int32)(unsafe.Add(a, _consts[29]))
	cA = e8 - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = cA
	cB = cA
	cC = cz
	goto aR
aT:
	fa = *(*int32)(unsafe.Add(a, _consts[30]))
	aG = fa
	goto aU
aV:
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		f = aG
		g = bw
		h = s
		i = aB
		j = aC
		k = c
		l = aD
		n = e
		o = q
		p = 9
		goto a
	}
	goto aW
aX:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aI = base.B2i32(cE == 0)
	r = cE
	goto aY
aZ:
	if aI != 0 {
		c2 = aI
		c3 = T
		Y = aH
		Z = U
		aa = V
		goto bC
	}
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = base.B2i32(cF <= 0)
	by = cF
	goto a0
a1:
	if aJ != 0 {
		cW = aJ
		aO = T
		aP = by
		aQ = U
		aR = V
		goto bo
	}
	cG = r + 8
	cH = 0
	goto a2
a4:
	cK = *(*int32)(unsafe.Add(a, uint32(I)))
	J = cK
	K = base.B2i32(cK == 0)
	goto a5
a6:
	if K != 0 {
		X = bz
		bC = K
		goto bl
	}
	fi = *(*int32)(unsafe.Add(a, _consts[26]))
	aK = base.B2i32(fi == 0)
	goto a7
a8:
	if aK != 0 {
		cP = aK
		bB = K
		goto be
	}
	fk = *(*int32)(unsafe.Add(a, _consts[27]))
	aL = fk
	goto a9
ba:
	m.StepsLeft = b - 1
	fm = m.T0[aL].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		f = I
		g = W
		h = r
		i = aL
		j = J
		k = c
		l = K
		n = e
		o = q
		p = 10
		goto a
	}
	bA = fm
	goto bb
bc:
	fp = 28484728
	cL = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = cL - bA
	fq = 28484764
	fr = *(*int32)(unsafe.Add(a, _consts[29]))
	cM = fr - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = cM
	cN = cM
	cO = cL
	goto bd
bf:
	ft = *(*int32)(unsafe.Add(a, _consts[30]))
	aM = ft
	goto bg
bh:
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		f = I
		g = W
		h = r
		i = aM
		j = J
		k = c
		l = bB
		n = e
		o = q
		p = 11
		goto a
	}
	goto bi
bj:
	fx = *(*int32)(unsafe.Add(a, uint32(r)))
	cQ = fx
	goto bk
bm:
	cR = I + 32
	aN = W + 1
	cS = base.B2i32(aN < X)
	if aN < X {
		I = cR
		W = aN
		bz = X
		cI = cS
		cJ = bC
		goto a3
	}
	cT = cR
	cU = aN
	cV = cS
	goto bn
bp:
	fA = *(*int32)(unsafe.Add(a, _consts[26]))
	aS = base.B2i32(fA == 0)
	goto bq
br:
	if aS != 0 {
		c1 = aS
		bE = aO
		goto bx
	}
	fC = *(*int32)(unsafe.Add(a, _consts[27]))
	aT = fC
	goto bs
bt:
	m.StepsLeft = b - 1
	fE = m.T0[aT].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		f = aT
		g = aO
		h = r
		i = aP
		j = aQ
		k = c
		l = aR
		n = e
		o = q
		p = 12
		goto a
	}
	bD = fE
	goto bu
bv:
	fH = 28484728
	cX = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = cX - bD
	fI = 28484764
	fJ = *(*int32)(unsafe.Add(a, _consts[29]))
	cY = fJ - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = cY
	cZ = cY
	c0 = cX
	goto bw
by:
	fL = *(*int32)(unsafe.Add(a, _consts[30]))
	aU = fL
	goto bz
bA:
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		f = aU
		g = bE
		h = r
		i = aP
		j = aQ
		k = c
		l = aR
		n = e
		o = q
		p = 13
		goto a
	}
	goto bB
bD:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	L = c4
	aV = base.B2i32(c4 == 0)
	goto bE
bF:
	if aV != 0 {
		bH = aV
		bI = r
		goto bS
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[26]))
	aW = base.B2i32(fQ == 0)
	goto bG
bH:
	if aW != 0 {
		c9 = aW
		bG = r
		goto bN
	}
	fS = *(*int32)(unsafe.Add(a, _consts[27]))
	aX = fS
	goto bI
bJ:
	m.StepsLeft = b - 1
	fU = m.T0[aX].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		f = L
		g = aX
		h = r
		i = Y
		j = Z
		k = c
		l = aa
		n = e
		o = q
		p = 14
		goto a
	}
	bF = fU
	goto bK
bL:
	fX = 28484728
	c5 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = c5 - bF
	fY = 28484764
	fZ = *(*int32)(unsafe.Add(a, _consts[29]))
	c6 = fZ - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = c6
	c7 = c6
	c8 = c5
	goto bM
bO:
	f1 = *(*int32)(unsafe.Add(a, _consts[30]))
	aY = f1
	goto bP
bQ:
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		f = L
		g = aY
		h = bG
		i = Y
		j = Z
		k = c
		l = aa
		n = e
		o = q
		p = 15
		goto a
	}
	goto bR
bT:
	base.MemoryFill(m, c, int32(0), int32(104))
	aZ = e + 1
	da = *(*int32)(unsafe.Add(a, uint32(w)+52))
	db = base.B2i32(aZ < da)
	if aZ < da {
		bR = db
		bS = bH
		bT = bI
		x = Y
		O = Z
		bU = c
		t = aa
		e = aZ
		goto l
	}
	dc = db
	dd = aZ
	goto bU
bW:
	dh = *(*int32)(unsafe.Add(a, uint32(w)+32))
	N = w + 32
	A = dh
	a0 = base.B2i32(dh == 0)
	goto bX
bY:
	if a0 != 0 {
		bL = a0
		bM = ac
		goto cb
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[26]))
	a1 = base.B2i32(f7 == 0)
	goto bZ
b0:
	if a1 != 0 {
		dk = a1
		bK = ac
		goto b6
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[27]))
	a2 = f9
	goto b1
b2:
	m.StepsLeft = b - 1
	gb = m.T0[a2].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		f = N
		g = A
		h = a2
		i = ab
		j = ac
		k = ad
		l = ae
		n = af
		o = ag
		p = 16
		goto a
	}
	bJ = gb
	goto b3
b4:
	ge = 28484728
	gf = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = gf - bJ
	gg = 28484764
	gh = *(*int32)(unsafe.Add(a, _consts[29]))
	di = gh - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = di
	dj = di
	goto b5
b7:
	gj = *(*int32)(unsafe.Add(a, _consts[30]))
	a3 = gj
	goto b8
b9:
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		f = N
		g = A
		h = a3
		i = ab
		j = bK
		k = ad
		l = ae
		n = af
		o = ag
		p = 17
		goto a
	}
	goto ca
cc:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dl
	*(*int64)(unsafe.Add(a, uint32(N))) = 0
	gn = *(*int32)(unsafe.Add(a, _consts[26]))
	a4 = base.B2i32(gn == dl)
	goto cd
ce:
	if a4 != 0 {
		do = a4
		goto ck
	}
	gq = *(*int32)(unsafe.Add(a, _consts[27]))
	a5 = gq
	goto cf
cg:
	m.StepsLeft = b - 1
	gs = m.T0[a5].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		f = a5
		g = A
		h = bL
		i = ab
		j = bM
		k = ad
		l = ae
		n = af
		o = ag
		p = 18
		goto a
	}
	bN = gs
	goto ch
ci:
	gv = 28484728
	gw = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = gw - bN
	gx = 28484764
	gy = *(*int32)(unsafe.Add(a, _consts[29]))
	dm = gy - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = dm
	dn = dm
	goto cj
cl:
	gA = *(*int32)(unsafe.Add(a, _consts[30]))
	bO = gA
	goto cm
cn:
	m.StepsLeft = b - 1
	m.T0[bO].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		f = bO
		g = A
		h = bL
		i = ab
		j = bM
		k = ad
		l = ae
		n = af
		o = ag
		p = 19
		goto a
	}
	goto b
	goto b
}
func Fn3805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, fG, fH, fI, fJ, fK, C, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, cb, cc, cd, c6, c7, c8, c9, da, db, dc, dd, fW, fX, fY int32
	var fZ, f0, f1, f2, de, f3, f4, df, f5, ce, cf, f6, dg, dh, d, h int32
	var di, dj, a9, ap, n, aq, g, dk, ba, i, f7, f8, dl, c, bb, j int32
	var f9, bc, ga, dm, cg, D, f, gb, gc, gd, X, bd, be, ge, dn, do int32
	var ch, dp, gf, gg, af, gh, dq, dr, gi, gj, ds, dt, du, ci, gk, dv int32
	var ag, ar, B, gl, dw, dx, gm, gn, bf, Y, gp, dy, dz, bg, as, gq int32
	var dA, gr, gs, dB, dC, gt, dD, bh, ah, gu, gv, bi, gw, gx, bj, gy int32
	var gz, gA, cj, gB, gC, dE, gD, gE, dF, dG, dH, dI, ck, gF, gG, bk int32
	var gH, gI, dJ, dK, gJ, dL, dM, dN, bl, at, au, gK, cl, cm, gL, gM int32
	var gN, av, gO, dO, dP, dQ, dR, Z, aw, bm, H, gP, bn, gQ, dS, dT int32
	var dU, dV, gR, ax, ay, bo, gS, gT, gU, bp, dW, dX, gV, P, I, cn int32
	var dY, dZ, d0, co, d1, az, d2, bq, d3, cp, d4, d5, cq, br, d6, d7 int32
	var d8, d9, ea, eb, gW, ec, J, ed, gX, bs, gY, Q, gZ, g0, g1, ee int32
	var ef, eg, cr, eh, g2, ei, cs, g3, g4, g5, bt, ej, ct, ek, el, em int32
	var g6, g7, cu, cv, cw, en, eo, g8, aA, ep, K, eq, g9, bu, er, es int32
	var et, bv, ha, hb, bw, hc, hd, bx, he, hf, hg, cx, hh, hi, eu, hj int32
	var hk, ev, ew, ex, ey, by, hl, hm, aB, hn, ho, hp, ez, aa, eA, ai int32
	var eB, eC, hq, cy, eD, eE, cz, cA, hr, hs, ht, bz, eF, eG, eH, bA int32
	var cB, hu, aC, eI, eJ, eK, bB, bC, bD, hv, hw, hx, aD, aE, aF, aG int32
	var hy, hz, bE, hA, hB, R, L, k, l, hC, eL, hD, hE, hF, eM, cC int32
	var eN, ab, eO, hG, hH, bF, hI, hJ, hK, eP, hL, hM, hN, eQ, eR, cD int32
	var hO, cE, bG, cF, bH, bI, hP, hQ, bJ, bK, hR, hS, hT, eS, eT, eU int32
	var W, N, S, T, U, hU, eV, eW, eX, aH, bL, aI, aJ, aK, hV, eY int32
	var aL, E, aM, eZ, cG, cH, aN, cI, aO, aP, cJ, ac, hW, hX, cK, e0 int32
	var hY, bM, bN, hZ, cL, aj, aQ, e1, e2, aR, bO, h0, cM, e3, aS, e4 int32
	var h1, h2, ak, F, cN, bP, aT, bQ, bR, bS, aU, bT, bU, al, h3, h4 int32
	var bV, e5, e6, cO, bW, h5, e7, aV, e8, e9, bX, h6, fa, fb, fc, fd int32
	var h7, h8, aW, bY, h9, fe, am, ia, ad, ib, cP, cQ, cR, ic, id, ff int32
	var fg, ie, ig, fh, cS, fi, fj, ih, ii, ij, ik, il, bZ, aX, b0, cT int32
	var im, fk, in, b1, b2, io, ip, iq, fl, fm, fn, cU, aY, ir, fo, fp int32
	var cV, cW, cX, is, it, iu, cY, cZ, fq, fr, fs, ft, an, V, ao, c0 int32
	var b3, aZ, a0, a1, ae, a2, a3, a4, iv, iw, c1, ix, fu, fv, c2, iy int32
	var iz, iA, a5, iB, iC, b4, iD, iE, iF, b5, c3, iG, fw, iH, b6, iI int32
	var o, p, q, r, s, t, u, v, w, x, y, z, iJ, iK, iL, iM int32
	var iN, iO, G, iP, iQ, iR int32
	var iS, fx, e, fy, fz, fA, b7, b8, a6, fB, fC, c4, b9, a7, fD, c5 int64
	var ca, fE, fF, iT, a8, A int64
	_, _, _, _ = gC, gD, hi, hj
	O = 0
	fG = m.G1
	if fG == 2 {
		goto u
	}
	cb = l0
	cc = l1
	cd = l2
	fx = l3
	c6 = O
	c7 = O
	c8 = O
	c9 = O
	da = O
	db = O
	dc = O
	dd = O
v:
	fW = m.G1
	if fW == 2 {
		goto w
	}
	de = O
x:
	f3 = m.G1
	if f3 == 0 {
		goto y
	}
	ce = c6
	cf = da
z:
	f6 = m.G1
	if f6 == 0 {
		goto A
	}
	dg = c7
	dh = dd
B:
	d = cb
	h = cc
	di = cd
	e = fx
	dj = ce
	a9 = dg
	ap = c8
	n = de
	aq = c9
	g = cf
	dk = db
	ba = dc
	i = dh
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = m.G1
	if f7 == 0 {
		goto D
	}
	c = di
	bb = dj
	j = dk
E:
	f9 = m.G1
	if f9 == 0 {
		goto F
	}
	cg = bb
	D = a9
	f = ba
G:
	gb = m.G1
	if gb == 0 {
		goto H
	}
	X = cg
	bd = ap
	be = aq
I:
	ge = m.G1
	if ge == 0 {
		goto J
	}
	do = bd
K:
	ch = do
	dp = be
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = m.G1
	if gf == 0 {
		goto M
	}
	af = dp
N:
	gh = m.G1
	dq = 0
	if base.B2i32(gh == dq)|base.B2i32(n == dq) != 0 {
		goto O
	}
P:
	gj = m.G1
	if gj == 0 {
		goto Q
	}
	ci = ch
R:
	gk = m.G1
	if gk != 0 {
		goto S
	}
	dv = ci
T:
	ag = dv
	ar = ci
	B = af
e:
	gl = m.G1
	if gl == 0 {
		goto U
	}
	bf = ag
	Y = ar
V:
	gp = m.G1
	if gp == 0 {
		goto W
	}
	bg = bf
	as = D
X:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(n == 1) != 0 {
		goto Y
	}
Z:
	gs = m.G1
	if gs == 0 {
		R = bg
		L = as
		k = Y
		l = B
		goto b
	}
	dB = bg
	dC = as
aa:
	gt = m.G1
	if gt == 0 {
		goto ab
	}
	bh = dB
	ah = dC
ac:
	gu = m.G1
	if gu == 0 {
		goto ad
	}
	bi = bh
ae:
	gw = m.G1
	if gw == 0 {
		goto af
	}
	bj = bi
ag:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(n == 2) != 0 {
		goto ah
	}
	cj = bj
ai:
	gB = m.G1
	if gB == 0 {
		goto aj
	}
	dG = cj
	dH = Y
ak:
	dI = dG
	ck = dH
al:
	gF = m.G1
	if gF == 0 {
		goto am
	}
	bk = dI
an:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(n == 3) != 0 {
		goto ao
	}
ap:
	dJ = bk
	dK = ck
aq:
	gJ = m.G1
	if gJ == 0 {
		goto ar
	}
	dM = dJ
as:
	dN = dM
	bl = ah
	at = dK
	au = B
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = m.G1
	if gK == 0 {
		goto au
	}
	cm = dN
av:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(n == 4) != 0 {
		goto aw
	}
ax:
	gN = m.G1
	if gN == 0 {
		goto ay
	}
	Z = cm
	aw = bl
	bm = at
	H = au
az:
	gP = m.G1
	if gP == 0 {
		goto aA
	}
	bn = bm
aB:
	gQ = m.G1
	if gQ == 0 {
		goto aC
	}
	ax = Z
	ay = aw
	bo = bn
aD:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(n == 5) != 0 {
		goto aE
	}
aF:
	gU = m.G1
	if gU == 0 {
		R = ax
		L = ay
		k = bo
		l = H
		goto b
	}
	bp = ax
	dW = ay
	dX = bo
aG:
	gV = m.G1
	if gV == 0 {
		goto aH
	}
	ep = bp
	K = dW
	eq = dX
aI:
	g9 = m.G1
	if g9 == 0 {
		goto aJ
	}
	et = ep
	bv = eq
aK:
	ha = m.G1
	if ha == 0 {
		goto aL
	}
	bw = et
aM:
	hc = m.G1
	if hc == 0 {
		goto aN
	}
	bx = bw
aO:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(n == 6) != 0 {
		goto aP
	}
	cx = bx
aQ:
	hh = m.G1
	if hh == 0 {
		goto aR
	}
	ew = cx
	ex = bv
aS:
	ey = ew
	by = ex
aT:
	hl = m.G1
	if hl == 0 {
		goto aU
	}
	aB = ey
aV:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(n == 7) != 0 {
		goto aW
	}
aX:
	hp = m.G1
	if hp == 0 {
		goto aY
	}
	ez = aB
	aa = K
	eA = by
	ai = H
aZ:
	eB = ez
	eC = eA
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = m.G1
	if hq == 0 {
		goto a1
	}
	cz = eB
	cA = eC
a2:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(n == 8) != 0 {
		goto a3
	}
a4:
	ht = m.G1
	if ht == 0 {
		goto a5
	}
	eG = cz
	eH = cA
a6:
	bA = eG
	cB = eH
i:
	hu = m.G1
	if hu == 0 {
		goto a7
	}
	bB = bA
	bC = aa
	bD = cB
a8:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(n == 9) != 0 {
		goto a9
	}
ba:
	hx = m.G1
	if hx == 0 {
		R = bB
		L = bC
		k = bD
		l = ai
		goto b
	}
	aD = bB
	aE = bC
	aF = bD
	aG = ai
j:
	hy = m.G1
	if hy == 0 {
		goto bb
	}
	bE = aD
bc:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(n == 10) != 0 {
		goto bd
	}
be:
	R = bE
	L = aE
	k = aF
	l = aG
b:
	hC = m.G1
	if hC == 0 {
		goto bf
	}
	eN = R
	ab = L
bg:
	eO = eN
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hG = m.G1
	if hG == 0 {
		goto bi
	}
	bF = eO
bj:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(n == 11) != 0 {
		goto bk
	}
bl:
	hK = m.G1
	if hK == 0 {
		goto bm
	}
	cD = bF
bn:
	hO = m.G1
	if hO == 0 {
		W = cD
		N = ab
		S = k
		T = l
		U = f
		goto d
	}
	cE = cD
	bG = ab
	cF = k
	bH = l
	bI = f
k:
	hP = m.G1
	if hP == 0 {
		goto bo
	}
	bJ = cE
	bK = cF
bp:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(n == 12) != 0 {
		goto bq
	}
br:
	hT = m.G1
	if hT == 0 {
		goto bs
	}
	eT = bJ
	eU = bG
bt:
	W = eT
	N = eU
	S = bK
	T = bH
	U = bI
d:
	hU = m.G1
	if hU == 0 {
		goto bu
	}
	eX = W
bv:
	aH = eX
	bL = N
	aI = S
	aJ = T
	aK = U
g:
	hV = m.G1
	if hV == 0 {
		goto bw
	}
	aL = d
	E = h
	aM = c
	a6 = e
	eZ = aH
	cG = bL
	cH = aI
	aN = n
	cI = aJ
	aO = g
	aP = j
	cJ = aK
	ac = i
bx:
	hW = m.G1
	if hW == 0 {
		goto by
	}
	ak = aL
	F = E
	cN = aM
	ca = a6
	bP = eZ
	aT = cG
	bQ = cH
	bR = aN
	bS = cI
	aU = aO
	bT = aP
	bU = cJ
	al = ac
l:
	h3 = m.G1
	h4 = m.G1
	if h4 != 0 {
		goto bz
	}
	bV = base.B2i32(aT < 2)
bA:
	if bV != 0 {
		goto bB
	}
	e5 = 1
bC:
	if e5 == 0 {
		cV = bV
		cW = bP
		cX = aT
		goto m
	}
	e6 = bV
	cO = bP
	bW = aT
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = m.G1
	if h5 == 0 {
		goto bE
	}
	aX = e6
	b0 = cO
	cT = bW
bF:
	im = m.G1
	if im == 0 {
		goto bG
	}
	b1 = b0
	b2 = cT
bH:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(bR == 13) != 0 {
		goto bI
	}
bJ:
	iq = m.G1
	if iq == 0 {
		goto bK
	}
	fm = b1
	fn = b2
bL:
	cU = fm
	aY = fn
bM:
	ir = m.G1
	if ir == 0 {
		goto bN
	}
	fp = aX
bO:
	cV = fp
	cW = cU
	cX = aY
m:
	is = m.G1
	if is == 0 {
		goto bP
	}
	fr = cV
	fs = cW
	ft = cX
bQ:
	an = ak
	V = F
	ao = fr
	a8 = ca
	c0 = fs
	b3 = ft
	aZ = bQ
	a0 = bR
	a1 = bS
	ae = aU
	a2 = bT
	a3 = bU
	a4 = al
n:
	iv = m.G1
	if iv == 0 {
		goto bR
	}
	c1 = c0
bS:
	ix = m.G1
	if ix|c1 == 0 {
		goto bT
	}
	c2 = c1
bU:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(a0 == 14) != 0 {
		goto bV
	}
	a5 = c2
bW:
	iB = m.G1
	if iB == 0 {
		goto bX
	}
	b4 = an
bY:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(a0 == 15) != 0 {
		goto bZ
	}
b0:
	iF = m.G1
	if iF == 0 {
		b6 = ae
		goto h
	}
	b5 = b4
	c3 = a5
o:
	iG = m.G1
	if iG == 0 {
		goto b1
	}
b2:
	b6 = ae
h:
	iI = m.G1
	if iI == 0 {
		goto b3
	}
b4:
	m.StepsLeft = b
	return
u:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 52
	fK = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(C)))
	fM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	iS = *(*int64)(unsafe.Add(a, uint32(C)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fO = *(*int32)(unsafe.Add(a, uint32(C)+24))
	fP = *(*int32)(unsafe.Add(a, uint32(C)+28))
	fQ = *(*int32)(unsafe.Add(a, uint32(C)+32))
	fR = *(*int32)(unsafe.Add(a, uint32(C)+36))
	fS = *(*int32)(unsafe.Add(a, uint32(C)+40))
	fT = *(*int32)(unsafe.Add(a, uint32(C)+44))
	fU = *(*int32)(unsafe.Add(a, uint32(C)+48))
	fV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cb = fL
	cc = fV
	cd = fM
	fx = iS
	c6 = fN
	c7 = fO
	c8 = fP
	c9 = fQ
	da = fR
	db = fS
	dc = fT
	dd = fU
	goto v
a:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = z
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = y
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 52
	m.StepsLeft = b
	return
w:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	de = f2
	goto x
y:
	f4 = m.G0
	df = f4 - 32
	m.G0 = df
	f5 = *(*int32)(unsafe.Add(a, uint32(cb)+44))
	ce = f5
	cf = df
	goto z
A:
	if ce != 0 {
		b6 = cf
		goto h
	}
	dg = base.B2i32(cd == 0)
	dh = cc + 80
	goto B
D:
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+72))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(f8)+4)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	c = i + dl*104
	bb = a9 & 1
	j = dl
	goto E
F:
	if bb != 0 {
		cE = bb
		bG = a9
		cF = ap
		bH = aq
		bI = ba
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ga = base.B2i32(bc == 0)
	if bc == 0 {
		cE = ga
		bG = bc
		cF = ap
		bH = aq
		bI = ba
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = dm
	D = bc
	f = dm & 2
	goto G
H:
	if f != 0 {
		ez = cg
		aa = D
		eA = ap
		ai = aq
		goto aZ
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(D)+16))
	X = 0
	bd = gd
	be = gc
	goto I
J:
	if bd != 0 {
		ag = X
		ar = bd
		B = be
		goto e
	}
	fy = *(*int64)(unsafe.Add(a, uint32(D)+32))
	dn = base.B2i32(e <= fy)
	if e <= fy {
		ag = X
		ar = dn
		B = be
		goto e
	}
	do = dn
	goto K
M:
	gg = *(*int32)(unsafe.Add(a, uint32(D)+24))
	af = gg
	goto N
O:
	dr = 0
	m.StepsLeft = b - 1
	Fn3811(m, d, D, dr)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		o = d
		p = h
		q = c
		A = e
		r = X
		s = D
		t = ch
		u = af
		v = g
		w = j
		x = f
		y = i
		z = dr
		goto a
	}
	goto P
Q:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ds != 0 {
		ci = ds
		goto R
	}
	dt = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if dt != 0 {
		ag = X
		ar = dt
		B = af
		goto e
	}
	fz = *(*int64)(unsafe.Add(a, uint32(D)+32))
	du = base.B2i32(e <= fz)
	if e <= fz {
		ag = X
		ar = du
		B = af
		goto e
	}
	ch = du
	dp = af
	goto L
S:
	dv = X
	goto T
U:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dx = base.B2i32(B <= dw)
	if B <= dw {
		aD = ag
		aE = D
		aF = dx
		aG = B
		goto j
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	bf = base.B2i32(B <= gn)
	Y = dx
	goto V
W:
	if bf != 0 {
		dB = bf
		dC = D
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 267
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = dz
	bg = dz
	as = dy
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3749(m, as, 25372677, g)
	a = m.M
	b = m.StepsLeft
	dA = 1
	gr = m.G1
	if gr == dA {
		o = d
		p = h
		q = c
		A = e
		r = bg
		s = as
		t = Y
		u = B
		v = g
		w = j
		x = f
		y = i
		z = dA
		goto a
	}
	goto Z
ab:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = base.B2i32(dD == 0)
	ah = dD
	goto ac
ad:
	if bh != 0 {
		dJ = bh
		dK = Y
		goto aq
	}
	gv = *(*int32)(unsafe.Add(a, _consts[26]))
	bi = base.B2i32(gv == 0)
	goto ae
af:
	if bi != 0 {
		dI = bi
		ck = Y
		goto al
	}
	gx = *(*int32)(unsafe.Add(a, _consts[27]))
	bj = gx
	goto ag
ah:
	m.StepsLeft = b - 1
	gz = m.T0[bj].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bj
		s = ah
		t = Y
		u = B
		v = g
		w = j
		x = f
		y = i
		z = 2
		goto a
	}
	cj = gz
	goto ai
aj:
	gC = 28484728
	dE = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = dE - cj
	gD = 28484764
	gE = *(*int32)(unsafe.Add(a, _consts[29]))
	dF = gE - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = dF
	dG = dF
	dH = dE
	goto ak
am:
	gG = *(*int32)(unsafe.Add(a, _consts[30]))
	bk = gG
	goto an
ao:
	m.StepsLeft = b - 1
	m.T0[bk].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bk
		s = ah
		t = ck
		u = B
		v = g
		w = j
		x = f
		y = i
		z = 3
		goto a
	}
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	dL = B - 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dL
	dM = dL
	goto as
au:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cl != 0 {
		R = cl
		L = bl
		k = at
		l = au
		goto b
	}
	cm = cl
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3812(m, d, c)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		o = d
		p = h
		q = c
		A = e
		r = cm
		s = bl
		t = at
		u = au
		v = g
		w = j
		x = f
		y = i
		z = 4
		goto a
	}
	goto ax
ay:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gO = base.B2i32(av == 0)
	if av == 0 {
		R = gO
		L = av
		k = at
		l = au
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(av)))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(dO))))
	dQ = 8
	dR = (dP<<(uint(dQ)%32) | int32(uint32(dP)>>(uint(dQ)%32))) & 65535
	Z = dR
	aw = av
	bm = base.B2i32(dR == 0)
	H = dO
	goto az
aA:
	if bm != 0 {
		ep = Z
		K = aw
		eq = bm
		goto aI
	}
	bn = base.B2i32(uint32(Z) < 4)
	goto aB
aC:
	if bn == 0 {
		goto b5
	}
	dU = bn
b6:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 267
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	gR = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gR
	ax = g + 16
	ay = dV
	bo = dU
	goto aD
b5:
	dS = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dT = base.B2i32(Z < dS)
	if Z < dS {
		bp = Z
		dW = aw
		dX = dT
		goto aG
	}
	dU = dT
	goto b6
aE:
	m.StepsLeft = b - 1
	Fn3749(m, ay, 25372677, ax)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		o = d
		p = h
		q = c
		A = e
		r = ax
		s = ay
		t = bo
		u = H
		v = g
		w = j
		x = f
		y = i
		z = 5
		goto a
	}
	goto aF
aH:
	P = bp + H
	I = c + 88
	cn = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if 0 <= cn {
		goto b7
	}
	dY = 255
	dZ = cn & dY
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(P)+1)))
	co = d0 & dY
	if 0 <= d0 {
		goto b8
	}
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(P)+2)))
	az = (d1&127 | dZ<<14) & 2080895
	if 0 <= d1 {
		goto b9
	}
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(P)+3)))
	bq = (co<<14 | d2&127) & 2080895
	if 0 <= d2 {
		goto ca
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	cp = d3 | az<<14
	d4 = base.I32_extend8_s(d3)
	if 0 <= d4 {
		goto cb
	}
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(P)+5)))
	cq = d5&255 | bq<<14
	br = bq | az<<7
	if 0 <= d5 {
		goto cc
	}
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(P)+6)))
	d7 = d6&255 | cp<<14
	if 0 <= d6 {
		goto cd
	}
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(P)+7)))
	ea = d9&255 | cq<<14
	eb = d7 & 2080895
	if 0 <= d9 {
		goto ce
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	ec = 15
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(ea<<8&532709120|(gW|eb<<(uint(ec)%32))) | base.I64_extend_i32_u(int32(uint32(d4)>>3)&ec|br<<4)<<32
	J = 9
c:
	ed = J + bp
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(ed)
	gX = m.G0
	bs = gX - 16
	m.G0 = bs
	gY = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if gY == 0 {
		goto cf
	}
cg:
	m.G0 = bs + 16
	R = ed
	L = I
	k = J
	l = H
	goto b
b7:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(cn) & 255
	J = 1
	goto c
b8:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(dZ<<7&16256 | co)
	J = 2
	goto c
b9:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(az | co<<7&16256)
	J = 3
	goto c
ca:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(bq | az<<7)
	J = 4
	goto c
cb:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(cp|bq<<7) | base.I64_extend_i32_u(int32(uint32(az)>>18))<<32
	J = 5
	goto c
cc:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(cq|cp<<7&266354560) | base.I64_extend_i32_u(int32(uint32(br)>>18))<<32
	J = 6
	goto c
cd:
	d8 = 7
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(d7&-266354561|cq<<(uint(d8)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(br)>>11))<<32
	J = d8
	goto c
ce:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(ea&-266354561|eb<<7) | base.I64_extend_i32_u(int32(uint32(br)>>4))<<32
	J = 8
	goto c
cf:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+68))
	if g0 == 1 {
		goto ch
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	bt = g5 + Q
	ej = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	ct = ej & 255
	if 0 <= ej {
		goto ci
	}
	ek = int32(*(*int8)(unsafe.Add(a, uint32(bt)+1)))
	el = ek & 255
	if 0 <= ek {
		goto cj
	}
	em = int32(*(*int8)(unsafe.Add(a, uint32(bt)+2)))
	if 0 <= em {
		goto ck
	}
	m.StepsLeft = b - 1
	g6 = Fn3813(m, bt, bs+8)
	a = m.M
	b = m.StepsLeft
	g7 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	cu = g6
	cv = g7 & 2147483647
p:
	cw = cv
	en = cu + Q
cl:
	eo = 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = int32(uint32(cw) >> (uint(eo) % 32))
	g8 = cw & eo
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(g8)
	aA = en
f:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_s(aA)
	goto cg
ch:
	g1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(g1)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 1
	ee = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	if ee < eg {
		goto cm
	}
	cr = eg
cn:
	if cr <= Q {
		goto co
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ef)))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(eh+Q))))
	if g2 != 0 {
		goto cp
	}
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(ei)
	cs = Q + ei
	if cr <= cs {
		goto q
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(cs+eh))))
	if g3 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 1
	aA = Q + 2
	goto f
cm:
	cr = ee
	goto cn
co:
	aA = Q
	goto f
cp:
	aA = Q
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	aA = cs
	goto f
ci:
	cw = ct
	en = Q + 1
	goto cl
cj:
	cu = 2
	cv = ct<<7&16256 | el
	goto p
ck:
	cu = 3
	cv = el<<7&16256 | ct<<14&2080768 | em
	goto p
aJ:
	bu = *(*int32)(unsafe.Add(a, uint32(K)+4))
	er = *(*int32)(unsafe.Add(a, uint32(K)+8))
	es = base.B2i32(bu <= er)
	if bu <= er {
		dN = es
		bl = K
		at = bu
		au = H
		goto at
	}
	et = es
	bv = bu
	goto aK
aL:
	hb = *(*int32)(unsafe.Add(a, _consts[26]))
	bw = base.B2i32(hb == 0)
	goto aM
aN:
	if bw != 0 {
		ey = bw
		by = bv
		goto aT
	}
	hd = *(*int32)(unsafe.Add(a, _consts[27]))
	bx = hd
	goto aO
aP:
	m.StepsLeft = b - 1
	hf = m.T0[bx].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bx
		s = K
		t = bv
		u = H
		v = g
		w = j
		x = f
		y = i
		z = 6
		goto a
	}
	cx = hf
	goto aQ
aR:
	hi = 28484728
	eu = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = eu - cx
	hj = 28484764
	hk = *(*int32)(unsafe.Add(a, _consts[29]))
	ev = hk - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = ev
	ew = ev
	ex = eu
	goto aS
aU:
	hm = *(*int32)(unsafe.Add(a, _consts[30]))
	aB = hm
	goto aV
aW:
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		o = d
		p = h
		q = c
		A = e
		r = aB
		s = K
		t = by
		u = H
		v = g
		w = j
		x = f
		y = i
		z = 7
		goto a
	}
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	R = aB
	L = K
	k = by
	l = H
	goto b
a1:
	cy = 0
	eD = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if eD != 0 {
		bA = cy
		cB = eD
		goto i
	}
	fA = *(*int64)(unsafe.Add(a, uint32(aa)+32))
	eE = base.B2i32(fA <= e)
	if fA <= e {
		bA = cy
		cB = eE
		goto i
	}
	cz = cy
	cA = eE
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn3815(m, d, aa, 0)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		o = d
		p = h
		q = c
		A = e
		r = cz
		s = aa
		t = cA
		u = ai
		v = g
		w = j
		x = f
		y = i
		z = 8
		goto a
	}
	goto a4
a5:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eF = base.B2i32(bz == 0)
	if bz == 0 {
		eB = bz
		eC = eF
		goto a0
	}
	eG = bz
	eH = eF
	goto a6
a7:
	aC = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eJ = base.B2i32(eI <= aC)
	if eI <= aC {
		aD = bA
		aE = aC
		aF = eJ
		aG = ai
		goto j
	}
	eK = aC + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eK
	bB = eK
	bC = aC
	bD = eJ
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn3816(m, d, c)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bB
		s = bC
		t = bD
		u = ai
		v = g
		w = j
		x = f
		y = i
		z = 9
		goto a
	}
	goto ba
bb:
	if aD != 0 {
		R = aD
		L = aE
		k = aF
		l = aG
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bE = hz
	goto bc
bd:
	m.StepsLeft = b - 1
	m.T0[bE].(func(*base.Module, int32, int32, int32))(m, d, c, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bE
		s = aE
		t = aF
		u = aG
		v = g
		w = j
		x = f
		y = i
		z = 10
		goto a
	}
	goto be
bf:
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hD = base.B2i32(eL == 0)
	if eL == 0 {
		aH = hD
		bL = L
		aI = k
		aJ = l
		aK = f
		goto g
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	if f != 0 {
		goto cq
	}
	hF = base.B2i32(b7 < e)
	if !(b7 < e) {
		W = hF
		N = 0
		S = k
		T = l
		U = f
		goto d
	}
cr:
	eM = 0
	cC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cC != 0 {
		W = cC
		N = eM
		S = k
		T = l
		U = f
		goto d
	}
	eN = cC
	ab = eM
	goto bg
cq:
	hE = base.B2i32(e < b7)
	if e < b7 {
		goto cr
	}
	W = hE
	N = 0
	S = k
	T = l
	U = f
	goto d
bi:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bF = hH
	goto bj
bk:
	m.StepsLeft = b - 1
	m.T0[bF].(func(*base.Module, int32, int32, int32))(m, d, c, 0)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bF
		s = ab
		t = k
		u = l
		v = g
		w = j
		x = f
		y = i
		z = 11
		goto a
	}
	goto bl
bm:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hL = base.B2i32(eP == 0)
	if eP == 0 {
		aH = hL
		bL = ab
		aI = k
		aJ = l
		aK = f
		goto g
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	if f == 0 {
		goto cs
	}
	hN = base.B2i32(b8 <= e)
	if b8 <= e {
		W = hN
		N = ab
		S = k
		T = l
		U = f
		goto d
	}
ct:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eR = base.B2i32(eQ == 0)
	if eQ == 0 {
		eO = eR
		goto bh
	}
	cD = eR
	goto bn
cs:
	hM = base.B2i32(b8 < e)
	if b8 < e {
		goto ct
	}
	W = hM
	N = ab
	S = k
	T = l
	U = f
	goto d
bo:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bJ = g + 28
	bK = hQ
	goto bp
bq:
	m.StepsLeft = b - 1
	m.T0[bK].(func(*base.Module, int32, int32, int32))(m, d, c, bJ)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bJ
		s = bG
		t = bK
		u = bH
		v = g
		w = j
		x = bI
		y = i
		z = 12
		goto a
	}
	goto br
bs:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eT = eS
	eU = base.B2i32(eS == 0)
	goto bt
bu:
	if N != 0 {
		aH = W
		bL = N
		aI = S
		aJ = T
		aK = U
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eW = base.B2i32(eV == 0)
	if eV == 0 {
		aL = d
		E = h
		aM = c
		a6 = e
		eZ = eW
		cG = N
		cH = S
		aN = n
		cI = T
		aO = g
		aP = j
		cJ = U
		ac = i
		goto bx
	}
	eX = eW
	goto bv
bw:
	eY = *(*int32)(unsafe.Add(a, uint32(h)+52))
	ak = d
	F = h
	cN = eY
	ca = e
	bP = aH
	aT = j + eY
	bQ = aI
	bR = n
	bS = aJ
	aU = g
	bT = j
	bU = aK
	al = i
	goto l
by:
	fB = *(*int64)(unsafe.Add(a, uint32(aM)+88))
	fC = *(*int64)(unsafe.Add(a, uint32(E)+64))
	if fB == fC {
		goto cu
	}
	cK = base.B2i32(fB < fC)
	e0 = *(*int32)(unsafe.Add(a, uint32(E)+56))
	hY = base.B2i32(cK != e0)
	if cK != e0 {
		an = aL
		V = E
		ao = aM
		a8 = a6
		c0 = hY
		b3 = cG
		aZ = cH
		a0 = aN
		a1 = cI
		ae = aO
		a2 = aP
		a3 = cJ
		a4 = ac
		goto n
	}
	bM = cK
cv:
	if bM != 0 {
		goto cw
	}
	c4 = 9223372036854775807
cx:
	*(*int64)(unsafe.Add(a, uint32(E)+64)) = c4
	bN = *(*int32)(unsafe.Add(a, uint32(E)+72))
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+52))
	cL = aP + hZ
	aj = aM
	aQ = cL
	e1 = aP ^ 1
	b9 = c4
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = 2
	aR = base.I32_div_s(aQ, e2)
	bO = bN + aR<<(uint(e2)%32)
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+2)))
	if h0 == 0 {
		aS = aj
		c5 = b9
		goto r
	}
	cM = ac + e1*104
	a7 = *(*int64)(unsafe.Add(a, uint32(cM)+88))
	fD = *(*int64)(unsafe.Add(a, uint32(aj)+88))
	if a7 == fD {
		ak = aL
		F = E
		cN = aj
		ca = a6
		bP = aQ
		aT = cL
		bQ = cM
		bR = aN
		bS = bO
		aU = aO
		bT = aR
		bU = bN
		al = ac
		goto l
	}
	if base.B2i32(fD < a7) != bM {
		goto cz
	}
	e3 = cM
cA:
	*(*int64)(unsafe.Add(a, uint32(E)+64)) = a7
	aS = e3
	c5 = a7
r:
	e4 = base.I32_div_s(aS-ac, int32(104))
	*(*uint16)(unsafe.Add(a, uint32(bO))) = uint16(e4)
	h1 = base.B2i32(aQ&-2 == 2)
	if aQ&-2 == 2 {
		an = aL
		V = E
		ao = aS
		a8 = a6
		c0 = h1
		b3 = cL
		aZ = e4
		a0 = aN
		a1 = bO
		ae = aO
		a2 = aR
		a3 = bN
		a4 = ac
		goto n
	}
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(bN+(aR^1)<<2))))
	aj = aS
	aQ = aR
	e1 = h2
	b9 = c5
	goto cy
cu:
	hX = *(*int32)(unsafe.Add(a, uint32(E)+56))
	bM = hX
	goto cv
cw:
	c4 = int64(-9223372036854775807 - 1)
	goto cx
cz:
	if bM != base.B2i32(b9 < a7) {
		aS = aj
		c5 = b9
		goto r
	}
	e3 = aj
	goto cA
bz:
	bV = cN
	goto bA
bB:
	e5 = h3
	goto bC
bE:
	e7 = *(*int32)(unsafe.Add(a, uint32(ak)+44))
	if e7 != 0 {
		cV = e7
		cW = cO
		cX = bW
		goto m
	}
	aV = int32(uint32(bW) >> 1)
	e8 = *(*int32)(unsafe.Add(a, uint32(F)+72))
	e9 = 2
	bX = e8 + aV<<(uint(e9)%32)
	h6 = *(*int32)(unsafe.Add(a, uint32(F)+52))
	fa = base.I32_div_s(h6, e9)
	if fa <= aV {
		goto cB
	}
	fd = e8 + aV<<3
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(fd)+4)))
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(fd))))
	aW = h7
	bY = h8
cC:
	h9 = 0
	*(*uint8)(unsafe.Add(a, uint32(bX)+2)) = uint8(h9)
	fe = F + 80
	am = fe + bY*104
	ia = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if ia != 0 {
		goto cD
	}
	fj = aW
cE:
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(fj)
	bZ = 0
s:
	aX = bZ
	b0 = base.B2i32(bZ == 0)
	cT = aV
	goto bF
cB:
	fb = 1
	fc = (aV - fa) << (uint(fb) % 32)
	aW = fc | fb
	bY = fc
	goto cC
cF:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(am)+101)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+101)))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+100)))
	ik = ih | (ii | ij)
	*(*uint8)(unsafe.Add(a, uint32(am)+101)) = uint8(ik)
	il = 0
	*(*uint8)(unsafe.Add(a, uint32(ad)+101)) = uint8(il)
	bZ = aW
	goto s
cD:
	ad = fe + aW*104
	ib = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if ib == 0 {
		goto cG
	}
	cP = *(*int32)(unsafe.Add(a, uint32(am)+76))
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)+76))
	if cP < cQ {
		goto cH
	}
	cR = cQ
cI:
	if 0 < cR {
		goto cJ
	}
cK:
	fg = cP - cQ
	if fg != 0 {
		cS = fg
		goto t
	}
	ie = 1
	*(*uint8)(unsafe.Add(a, uint32(bX)+2)) = uint8(ie)
	fE = *(*int64)(unsafe.Add(a, uint32(am)+88))
	fF = *(*int64)(unsafe.Add(a, uint32(ad)+88))
	if fE == fF {
		goto cF
	}
	ig = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if ig == base.B2i32(fF < fE) {
		goto cL
	}
	fh = 1
cM:
	cS = fh
t:
	if cS < 0 {
		goto cN
	}
	fi = aW
cO:
	fj = fi
	goto cE
cG:
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(bY)
	bZ = 0
	goto s
cH:
	cR = cP
	goto cI
cJ:
	ic = *(*int32)(unsafe.Add(a, uint32(am)+72))
	id = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	m.StepsLeft = b - 1
	ff = Fn12374(m, ic, id, cR)
	a = m.M
	b = m.StepsLeft
	if ff != 0 {
		cS = ff
		goto t
	}
	goto cK
cL:
	fh = -1
	goto cM
cN:
	fi = bY
	goto cO
bG:
	if b0 != 0 {
		cU = b0
		aY = cT
		goto bM
	}
	fk = al + aX*104
	in = *(*int32)(unsafe.Add(a, uint32(fk)+36))
	b1 = in
	b2 = fk
	goto bH
bI:
	m.StepsLeft = b - 1
	m.T0[b1].(func(*base.Module, int32, int32, int32))(m, ak, b2, 0)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		o = ak
		p = F
		q = aX
		A = ca
		r = b1
		s = b2
		t = bQ
		u = bS
		v = aU
		w = bT
		x = bU
		y = al
		z = 13
		goto a
	}
	goto bJ
bK:
	fl = *(*int32)(unsafe.Add(a, uint32(F)+52))
	fm = fl
	fn = fl + aX
	goto bL
bN:
	fo = base.B2i32(1 < aY)
	if 1 < aY {
		e6 = fo
		cO = cU
		bW = aY
		goto bD
	}
	fp = fo
	goto bO
bP:
	it = *(*int32)(unsafe.Add(a, uint32(F)+72))
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(it)+4)))
	cY = al + iu*104
	iT = *(*int64)(unsafe.Add(a, uint32(cY)+88))
	*(*int64)(unsafe.Add(a, uint32(F)+64)) = iT
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	fq = base.B2i32(cZ == 0)
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(fq)
	if cZ == 0 {
		b6 = aU
		goto h
	}
	fr = cY
	fs = fq
	ft = cZ
	goto bQ
bR:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(V)+60)))
	c1 = base.B2i32(iw == 0)
	goto bS
bT:
	fu = *(*int32)(unsafe.Add(a, uint32(ao)+96))
	fv = base.B2i32(fu == 0)
	if fu == 0 {
		b5 = an
		c3 = fv
		goto o
	}
	c2 = fv
	goto bU
bV:
	m.StepsLeft = b - 1
	iz = Fn3818(m, V)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		o = an
		p = V
		q = ao
		A = a8
		r = c2
		s = b3
		t = aZ
		u = a1
		v = ae
		w = a2
		x = a3
		y = a4
		z = 14
		goto a
	}
	a5 = iz
	goto bW
bX:
	if a5 != 0 {
		b5 = an
		c3 = a5
		goto o
	}
	iC = *(*int32)(unsafe.Add(a, uint32(V)+48))
	b4 = iC
	goto bY
bZ:
	m.StepsLeft = b - 1
	m.T0[b4].(func(*base.Module, int32, int32))(m, V, ao)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		o = b4
		p = V
		q = ao
		A = a8
		r = a5
		s = b3
		t = aZ
		u = a1
		v = ae
		w = a2
		x = a3
		y = a4
		z = 15
		goto a
	}
	goto b0
b1:
	fw = *(*int32)(unsafe.Add(a, uint32(b5)+44))
	iH = base.B2i32(fw == 0)
	if fw == 0 {
		d = b5
		h = V
		di = iH
		e = a8
		dj = c3
		a9 = 1
		ap = aZ
		n = a0
		aq = a1
		g = ae
		dk = a2
		ba = a3
		i = a4
		goto C
	}
	goto b2
b3:
	m.G0 = b6 + 32
	goto b4
}
func Fn3941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, ey, ez, eA, eB, eC, e, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, aw, F, ax, V, bL, Q, cH, bM, bN, cI int32
	var cJ, ay, az, bO, bP, eS, eT, eU, eV, eW, eX, eY, j, eZ, e0, cK int32
	var cL, e1, H, e2, aS, e3, aT, e4, cM, aU, e5, bQ, ag, cN, cO, cP int32
	var cQ, bR, cR, cS, cT, bS, cU, cV, e6, aA, bT, cW, e7, bU, bV, bW int32
	var aV, aB, bX, bY, W, e8, aW, e9, cX, cY, fa, fb, bZ, fc, f, ah int32
	var fd, cZ, N, fe, aX, ff, aY, fg, c0, aZ, fh, b0, ai, c1, c2, c3 int32
	var c4, b1, c5, c6, c7, b2, c8, c9, fi, aC, da, db, O, fj, a0, fk int32
	var a1, fl, dc, a2, fm, b3, aj, dd, de, df, dg, b4, dh, di, dj, b5 int32
	var dk, dl, fn, aD, dm, dn, P, fo, a3, fp, a4, fq, do, a5, fr, b6 int32
	var ak, dp, dq, dr, ds, b7, dt, du, dv, b8, dw, dx, fs, aE, dy, ft int32
	var aF, R, al, aG, X, Y, k, l, fu, dz, fv, fw, dA, fx, a6, fy int32
	var fz, a7, fA, fB, fC, fD, c, fE, dB, dC, dD, dE, Z, dF, dG, a8 int32
	var b9, fF, am, ca, a9, ba, dH, fG, dI, bb, dJ, dK, cb, bc, cc, dL int32
	var fH, cd, ce, cf, cg, dM, dN, dO, aH, dP, n, o, dQ, aa, dR, dS int32
	var fI, dT, dU, aI, an, aJ, fJ, bd, dV, dW, dX, dY, dZ, d0, ab, d1 int32
	var d2, fK, d3, d4, aK, aL, aM, fL, d5, be, d6, fM, ao, ch, ci, cj int32
	var bf, d7, fN, d8, ck, bg, bh, bi, fO, fP, fQ, cl, fR, bj, bk, bl int32
	var bm, fS, bn, bo, bp, bq, fT, cm, cn, co, cp, fU, d9, h, cq, I int32
	var i, fV, ea, fW, br, ac, fX, fY, bs, fZ, f0, f1, cr, f2, f3, f4 int32
	var f5, f6, eb, ec, ed, ad, f7, f8, ae, f9, ga, gb, gc, bt, gd, ge int32
	var gf, bu, gg, gh, aN, ap, gi, ee, gj, gk, gl, bv, gm, gn, cs, gp int32
	var bw, gq, gr, gs, d, gt, ct, aq, ar, cu, gu, ef, gv, gw, S, gx int32
	var gy, af, gz, eg, gA, gB, gC, as, gD, bx, gE, gF, gG, aO, gH, aP int32
	var by, bz, gI, gJ, eh, ei, ej, bA, at, bB, aQ, bC, gK, gL, gM, gN int32
	var cv, ek, au, bD, cw, el, bE, cx, bF, cy, em, gO, en, cz, eo, ep int32
	var cA, gP, cB, av, bG, cC, eq, bH, cD, cE, bI, er, gQ, es, cF, et int32
	var eu, cG, gR, ev, ew, K, L, gS, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, gT, gU, gV, gW, gX, gY, g, gZ, g0, g1 int32
	var ex, g2, g3, bJ, aR, bK, T, G, U, D, E int64
	_, _, _ = f3, f5, gL
	J = 0
	ex = 0
	ey = m.G1
	if ey == 2 {
		goto C
	}
	aw = l0
	F = l1
	ax = l2
	V = l3
	bL = l4
	Q = l5
	cH = J
	bM = J
	bN = J
	cI = J
	bJ = ex
	cJ = J
	ay = J
	az = J
	bO = J
	bP = J
	aR = ex
D:
	eS = m.G1
	if eS == 2 {
		goto E
	}
	j = J
F:
	eZ = m.G1
	if eZ == 0 {
		goto G
	}
	aV = ax
	aB = cH
	bX = bM
	bY = cI
	W = cJ
H:
	e8 = m.G1
	if e8 == 0 {
		goto I
	}
	aW = aB
J:
	e9 = m.G1
	cX = 0
	if base.B2i32(e9 == cX)|base.B2i32(j == cX) != 0 {
		goto K
	}
	bZ = aw
L:
	fc = m.G1
	if fc == 0 {
		goto M
	}
	f = bZ
	ah = aW
l:
	fd = m.G1
	if fd == 0 {
		goto N
	}
	aF = aV
	R = V
	al = ah
	aG = bX
	X = bN
	Y = bY
	k = bO
	l = bP
O:
	fu = m.G1
	if aF != 0 {
		goto P
	}
	dz = 1
Q:
	if dz == 0 {
		a7 = aF
		goto m
	}
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(j == 1) != 0 {
		goto R
	}
	a6 = aF
S:
	fy = m.G1
	if fy == 0 {
		goto T
	}
	a7 = a6
m:
	fA = m.G1
	if fA != 0 {
		goto U
	}
	bK = base.I64_extend_i32_s(R) + 1
V:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(j == 2) != 0 {
		goto W
	}
	c = a7
X:
	fE = m.G1
	if fE == 0 {
		goto Y
	}
	dM = R
	dN = al
	dO = aG
	aH = X
	dP = Y
	T = bK
	n = ay
	o = az
	G = aR
Z:
	dQ = dM
	aa = dN
	dR = dO
	dS = dP
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = m.G1
	if fI == 0 {
		goto ab
	}
	aI = dQ
	an = dR
	aJ = dS
ac:
	fJ = m.G1
	if fJ == 0 {
		goto ad
	}
	dX = aI
	dY = aa
	dZ = aJ
ae:
	d0 = dX
	ab = dY
	d1 = an
	d2 = dZ
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = m.G1
	if fK == 0 {
		goto ag
	}
	aK = d0
	aL = d1
	aM = d2
ah:
	fL = m.G1
	if fL == 0 {
		goto ai
	}
	ck = aK
	bg = ab
	bh = aL
	bi = aM
aj:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(j == 3) != 0 {
		goto ak
	}
	cl = ck
al:
	fR = m.G1
	if fR == 0 {
		goto am
	}
	bj = cl
	bk = bg
	bl = bh
	bm = bi
n:
	fS = m.G1
	if fS == 0 {
		goto an
	}
	bn = bj
	bo = bk
	bp = bl
	bq = bm
o:
	fT = m.G1
	if fT == 0 {
		goto ao
	}
	cm = bn
	cn = bo
	co = bp
	cp = bq
p:
	fU = m.G1
	if fU != 0 {
		goto ap
	}
	d9 = 0
aq:
	h = cm
	cq = cn
	I = cp
	i = d9
q:
	fV = m.G1
	if fV == 0 {
		goto ar
	}
	br = Q
	ac = cq
as:
	fX = m.G1
	if fX == 0 {
		goto at
	}
	bs = br
au:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(j == 4) != 0 {
		goto av
	}
	cr = aH
aw:
	f2 = m.G1
	if f2 == 0 {
		goto ax
	}
	ec = bs
ay:
	ed = ec
	ad = cr
az:
	f7 = m.G1
	if f7 == 0 {
		goto aA
	}
	ae = ed
aB:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(j == 5) != 0 {
		goto aC
	}
aD:
	gb = m.G1
	if gb == 0 {
		goto aE
	}
	bt = c
aF:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(j == 6) != 0 {
		goto aG
	}
	bu = bt
aH:
	gg = m.G1
	if gg == 0 {
		goto aI
	}
	aN = bu
	ap = ac
aJ:
	gi = m.G1
	if aN != 0 {
		goto aK
	}
	ee = 1
aL:
	if ee == 0 {
		cs = aN
		goto r
	}
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(j == 7) != 0 {
		goto aM
	}
	bv = aN
aN:
	gm = m.G1
	if gm == 0 {
		goto aO
	}
	cs = bv
r:
	gp = m.G1
	if gp == 0 {
		goto aP
	}
	bw = cs
	U = T
aQ:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(j == 8) != 0 {
		goto aR
	}
	d = ae
aS:
	gt = m.G1
	if gt == 0 {
		goto aT
	}
	aq = F
	ar = bw
	cu = ap
aU:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(j == 9) != 0 {
		goto aV
	}
	S = cu
aW:
	gx = m.G1
	if gx == 0 {
		goto aX
	}
	af = ad
aY:
	gz = m.G1
	if S != 0 {
		goto aZ
	}
	eg = 1
a0:
	if eg == 0 {
		bA = f
		at = ar
		bB = h
		aQ = S
		bC = i
		goto k
	}
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(j == 10) != 0 {
		goto a1
	}
	as = f
a2:
	gD = m.G1
	if gD == 0 {
		goto a3
	}
	bx = ar
a4:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(j == 11) != 0 {
		goto a5
	}
	aO = i
a6:
	gH = m.G1
	if gH == 0 {
		goto a7
	}
	eh = bx
	ei = h
	ej = S
a8:
	bA = as
	at = eh
	bB = ei
	aQ = ej
	bC = aO
k:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(j == 12) != 0 {
		goto a9
	}
ba:
	gN = m.G1
	if gN == 0 {
		goto bb
	}
	ev = at
	ew = aQ
bc:
	K = ev
	L = ew
b:
	gS = m.G1
	if gS == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 76
	eC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(e)))
	eE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eK = *(*int32)(unsafe.Add(a, uint32(e)+32))
	eL = *(*int32)(unsafe.Add(a, uint32(e)+36))
	g2 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	eM = *(*int32)(unsafe.Add(a, uint32(e)+48))
	eN = *(*int32)(unsafe.Add(a, uint32(e)+52))
	eO = *(*int32)(unsafe.Add(a, uint32(e)+56))
	eP = *(*int32)(unsafe.Add(a, uint32(e)+60))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+64))
	g3 = *(*int64)(unsafe.Add(a, uint32(e)+68))
	eR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = eD
	F = eR
	ax = eE
	V = eF
	bL = eG
	Q = eH
	cH = eI
	bM = eJ
	bN = eL
	cI = eK
	bJ = g2
	cJ = eM
	ay = eN
	az = eO
	bO = eP
	bP = eQ
	aR = g3
	goto D
a:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = C
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+68)) = E
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 76
	m.StepsLeft = b
	return 0
E:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	j = eY
	goto F
G:
	e0 = m.G0
	cK = e0 - 16
	m.G0 = cK
	cL = 0
	e1 = base.B2i32(ax != 6)
	if ax != 6 {
		bU = cL
		bV = bM
		bW = e1
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if H&3 == 0 {
		ag = H
		goto c
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if e2 == 0 {
		goto be
	}
	aS = H + 1
	if aS&3 == 0 {
		ag = aS
		goto c
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if e3 == 0 {
		aA = aS
		goto d
	}
	aT = H + 2
	if aT&3 == 0 {
		ag = aT
		goto c
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if e4 == 0 {
		aA = aT
		goto d
	}
	cM = 3
	aU = H + cM
	if aU&cM == 0 {
		ag = aU
		goto c
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if e5 == 0 {
		aA = aU
		goto d
	}
	bQ = H + 4
	if bQ&3 != 0 {
		aA = bQ
		goto d
	}
	ag = bQ
c:
	cN = ag - 5
	cO = ag - 4
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = 4
	cQ = cN + cP
	bR = cO + cP
	cR = *(*int32)(unsafe.Add(a, uint32(bR)))
	cS = -2139062144
	if (16843008-cR|cR)&cS == cS {
		cN = cQ
		cO = bR
		goto bf
	}
	cT = cQ
	bS = bR
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = 1
	cV = cT + cU
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if e6 != 0 {
		cT = cV
		bS = bS + cU
		goto bg
	}
	aA = cV
d:
	bT = aA - H
bh:
	cW = base.B2i32(bT != 4)
	if bT != 4 {
		bU = cL
		bV = H
		bW = cW
		goto s
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(H)))
	bU = base.B2i32(e7 == 1886217588)
	bV = H
	bW = cW
s:
	aV = base.B2i32(ax == 5)
	aB = bU
	bX = bV
	bY = bW
	W = cK
	goto H
be:
	bT = 0
	goto bh
I:
	if aV != 0 {
		f = aw
		ah = aB
		goto l
	}
	if aB != 0 {
		f = aw
		ah = aB
		goto l
	}
	aW = 0
	goto J
K:
	cY = 0
	m.StepsLeft = b - 1
	fa = Fn2307(m, 25189883, cY)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		p = aw
		q = F
		r = aV
		s = V
		t = Q
		u = aW
		v = bX
		w = bN
		x = bY
		D = bJ
		y = ay
		z = az
		A = bO
		B = bP
		E = aR
		C = cY
		goto a
	}
	bZ = fa
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ
	K = 1
	L = aW
	goto b
N:
	if ah != 0 {
		goto bi
	}
	cZ = 4
bj:
	N = *(*int32)(unsafe.Add(a, uint32(V+cZ)))
	if N&3 == 0 {
		ai = N
		goto e
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if fe == 0 {
		goto bk
	}
	aX = N + 1
	if aX&3 == 0 {
		ai = aX
		goto e
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if ff == 0 {
		aC = aX
		goto f
	}
	aY = N + 2
	if aY&3 == 0 {
		ai = aY
		goto e
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if fg == 0 {
		aC = aY
		goto f
	}
	c0 = 3
	aZ = N + c0
	if aZ&c0 == 0 {
		ai = aZ
		goto e
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if fh == 0 {
		aC = aZ
		goto f
	}
	b0 = N + 4
	if b0&3 != 0 {
		aC = b0
		goto f
	}
	ai = b0
e:
	c1 = ai - 5
	c2 = ai - 4
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = 4
	c4 = c1 + c3
	b1 = c2 + c3
	c5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	c6 = -2139062144
	if (16843008-c5|c5)&c6 == c6 {
		c1 = c4
		c2 = b1
		goto bl
	}
	c7 = c4
	b2 = b1
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = 1
	c9 = c7 + c8
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if fi != 0 {
		c7 = c9
		b2 = b2 + c8
		goto bm
	}
	aC = c9
f:
	da = aC - N
bn:
	if ah != 0 {
		goto bo
	}
	db = 12
bp:
	O = *(*int32)(unsafe.Add(a, uint32(V+db)))
	if O&3 == 0 {
		aj = O
		goto g
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if fj == 0 {
		goto bq
	}
	a0 = O + 1
	if a0&3 == 0 {
		aj = a0
		goto g
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if fk == 0 {
		aD = a0
		goto h
	}
	a1 = O + 2
	if a1&3 == 0 {
		aj = a1
		goto g
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if fl == 0 {
		aD = a1
		goto h
	}
	dc = 3
	a2 = O + dc
	if a2&dc == 0 {
		aj = a2
		goto g
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if fm == 0 {
		aD = a2
		goto h
	}
	b3 = O + 4
	if b3&3 != 0 {
		aD = b3
		goto h
	}
	aj = b3
g:
	dd = aj - 5
	de = aj - 4
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = 4
	dg = dd + df
	b4 = de + df
	dh = *(*int32)(unsafe.Add(a, uint32(b4)))
	di = -2139062144
	if (16843008-dh|dh)&di == di {
		dd = dg
		de = b4
		goto br
	}
	dj = dg
	b5 = b4
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = 1
	dl = dj + dk
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if fn != 0 {
		dj = dl
		b5 = b5 + dk
		goto bs
	}
	aD = dl
h:
	dm = aD - O
bt:
	if ah != 0 {
		goto bu
	}
	dn = 16
bv:
	P = *(*int32)(unsafe.Add(a, uint32(V+dn)))
	if P&3 == 0 {
		ak = P
		goto i
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if fo == 0 {
		goto bw
	}
	a3 = P + 1
	if a3&3 == 0 {
		ak = a3
		goto i
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if fp == 0 {
		aE = a3
		goto j
	}
	a4 = P + 2
	if a4&3 == 0 {
		ak = a4
		goto i
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if fq == 0 {
		aE = a4
		goto j
	}
	do = 3
	a5 = P + do
	if a5&do == 0 {
		ak = a5
		goto i
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if fr == 0 {
		aE = a5
		goto j
	}
	b6 = P + 4
	if b6&3 != 0 {
		aE = b6
		goto j
	}
	ak = b6
i:
	dp = ak - 5
	dq = ak - 4
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = 4
	ds = dp + dr
	b7 = dq + dr
	dt = *(*int32)(unsafe.Add(a, uint32(b7)))
	du = -2139062144
	if (16843008-dt|dt)&du == du {
		dp = ds
		dq = b7
		goto bx
	}
	dv = ds
	b8 = b7
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = 1
	dx = dv + dw
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if fs != 0 {
		dv = dx
		b8 = b8 + dw
		goto by
	}
	aE = dx
j:
	dy = aE - P
bz:
	ft = *(*int32)(unsafe.Add(a, _consts[32]))
	aF = ft
	R = dy
	al = 0
	aG = da
	X = dm
	Y = P
	k = N
	l = O
	goto O
bi:
	cZ = 12
	goto bj
bk:
	da = 0
	goto bn
bo:
	db = 16
	goto bp
bq:
	dm = 0
	goto bt
bu:
	dn = 20
	goto bv
bw:
	dy = 0
	goto bz
P:
	dz = fu
	goto Q
R:
	m.StepsLeft = b - 1
	fw = Fn2280(m)
	a = m.M
	b = m.StepsLeft
	dA = 1
	fx = m.G1
	if fx == dA {
		p = f
		q = F
		r = aF
		s = R
		t = Q
		u = al
		v = aG
		w = X
		x = Y
		D = bJ
		y = ay
		z = az
		A = k
		B = l
		E = aR
		C = dA
		goto a
	}
	a6 = fw
	goto S
T:
	fz = base.B2i32(a6 == 0)
	if a6 == 0 {
		a7 = fz
		goto m
	}
	K = 7
	L = al
	goto b
U:
	bK = bJ
	goto V
W:
	m.StepsLeft = b - 1
	fC = Fn2286(m, bK)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		p = f
		q = F
		r = a7
		s = R
		t = Q
		u = al
		v = aG
		w = X
		x = Y
		D = bK
		y = ay
		z = az
		A = k
		B = l
		E = aR
		C = 2
		goto a
	}
	c = fC
	goto X
Y:
	if c == 0 {
		goto bA
	}
	if R != 0 {
		goto bB
	}
bC:
	dB = 1
	dC = aG + dB
	dD = X + dB
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(c+R))) = uint8(dE)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dF = Z - 34
	switch dF {
	case 0, 5:
		goto t
	case 1, 2, 3, 4:
		cd = dF
		ce = Z
		cf = X
		cg = Y
		goto u
	default:
	}
	dG = Z - 91
	switch dG {
	case 0, 5:
		goto t
	default:
		cd = dG
		ce = Z
		cf = X
		cg = Y
	}
u:
	dM = cd
	dN = dE
	dO = ce
	aH = cf
	dP = cg
	T = base.I64_extend_i32_u(dC)
	n = dD
	o = dC
	G = base.I64_extend_i32_u(dD)
	goto Z
bA:
	K = 7
	L = al
	goto b
bB:
	base.MemoryCopy(m, c, Y, R)
	goto bC
t:
	a8 = 0
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	fF = base.B2i32(b9 == a8)
	if b9 == a8 {
		cb = Z
		bc = a8
		cc = fF
		goto v
	}
	if Z == 91 {
		goto bD
	}
	am = Z
bE:
	ca = b9
	a9 = 1
	ba = a8
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = a9 + 1
	if am != ca&255 {
		goto bG
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(c+dH))))
	if am != fG {
		cb = a9
		bc = ba
		cc = am
		goto v
	}
	dI = am
	bb = a9 + 2
bH:
	*(*uint8)(unsafe.Add(a, uint32(c+ba))) = uint8(dI)
	dJ = ba + 1
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(c+bb))))
	if dK != 0 {
		ca = dK
		a9 = bb
		ba = dJ
		goto bF
	}
	cb = bb
	bc = dJ
	cc = am
v:
	dL = c + bc
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(fH)
	cd = dL
	ce = cb
	cf = bc
	cg = cc
	goto u
bD:
	am = 93
	goto bE
bG:
	dI = ca
	bb = dH
	goto bH
ab:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c+aa))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[49]))))
	aI = dT
	an = dU
	aJ = base.B2i32(dT != dU)
	goto ac
ad:
	if aJ == 0 {
		goto bI
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[18]))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[18]))))
	dW = base.B2i32(bd == dV)
	if bd == dV {
		bn = dW
		bo = aa
		bp = an
		bq = bd
		goto o
	}
	dX = dW
	dY = 0
	dZ = bd
	goto ae
bI:
	if aI != 0 {
		bn = aI
		bo = aa
		bp = an
		bq = aJ
		goto o
	}
	cm = 1
	cn = aa
	co = an
	cp = aJ
	goto p
ag:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ab))))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[50]))))
	aK = d3
	aL = d4
	aM = base.B2i32(d3 != d4)
	goto ah
ai:
	if aM == 0 {
		goto bJ
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[18]))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[18]))))
	fM = base.B2i32(be == d6)
	if be == d6 {
		bj = fM
		bk = ab
		bl = aL
		bm = be
		goto n
	}
	ao = 0
	ch = be
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c+ao))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[51]))))
	if ci == cj {
		goto bL
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[18]))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[18]))))
	fN = base.B2i32(bf != d7)
	if bf != d7 {
		goto bM
	}
	d8 = bf
bN:
	ao = ao + 1
	ch = d8
	goto bK
bJ:
	if aK != 0 {
		bj = aK
		bk = ab
		bl = aL
		bm = aM
		goto n
	}
	d5 = 1
	h = d5
	cq = ab
	I = aM
	i = d5
	goto q
bM:
	*(*int32)(unsafe.Add(a, uint32(W))) = c
	ck = fN
	bg = ao
	bh = cj
	bi = bf
	goto aj
bL:
	if ci != 0 {
		d8 = ch
		goto bN
	}
	h = 1
	cq = ao
	I = ch
	i = 2
	goto q
ak:
	m.StepsLeft = b - 1
	fP = Fn2307(m, 25312949, W)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		p = f
		q = F
		r = c
		s = ck
		t = Q
		u = bg
		v = bh
		w = aH
		x = bi
		D = T
		y = n
		z = o
		A = k
		B = l
		E = G
		C = 3
		goto a
	}
	cl = fP
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	cm = 0
	cn = bg
	co = bh
	cp = bi
	goto p
an:
	d0 = bj
	ab = bk + 1
	d1 = bl
	d2 = bm
	goto af
ao:
	dQ = bn
	aa = bo + 1
	dR = bp
	dS = bq
	goto aa
ap:
	d9 = co
	goto aq
ar:
	ea = 0
	fW = *(*int32)(unsafe.Add(a, _consts[26]))
	br = base.B2i32(fW == ea)
	ac = ea
	goto as
at:
	if br != 0 {
		ed = br
		ad = aH
		goto az
	}
	fY = *(*int32)(unsafe.Add(a, _consts[27]))
	bs = fY
	goto au
av:
	m.StepsLeft = b - 1
	f0 = m.T0[bs].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		p = f
		q = F
		r = c
		s = h
		t = bs
		u = ac
		v = i
		w = aH
		x = I
		D = T
		y = n
		z = o
		A = k
		B = l
		E = G
		C = 4
		goto a
	}
	cr = f0
	goto aw
ax:
	f3 = 28484728
	f4 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = f4 - cr
	f5 = 28484764
	f6 = *(*int32)(unsafe.Add(a, _consts[29]))
	eb = f6 - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = eb
	ec = eb
	goto ay
aA:
	f8 = *(*int32)(unsafe.Add(a, _consts[30]))
	ae = f8
	goto aB
aC:
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		p = f
		q = F
		r = c
		s = h
		t = ae
		u = ac
		v = i
		w = ad
		x = I
		D = T
		y = n
		z = o
		A = k
		B = l
		E = G
		C = 5
		goto a
	}
	goto aD
aE:
	if h != 0 {
		gc = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[52])))
		bt = gc
		goto aF
	}
	K = 1
	L = ac
	goto b
aG:
	m.StepsLeft = b - 1
	ge = Fn2540(m, f, bt)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		p = f
		q = F
		r = bt
		s = h
		t = ae
		u = ac
		v = i
		w = ad
		x = I
		D = T
		y = n
		z = o
		A = k
		B = l
		E = G
		C = 6
		goto a
	}
	bu = ge
	goto aH
aI:
	if bu != 0 {
		K = bu
		L = ac
		goto b
	}
	gh = *(*int32)(unsafe.Add(a, _consts[32]))
	aN = gh
	ap = 0
	goto aJ
aK:
	ee = gi
	goto aL
aM:
	m.StepsLeft = b - 1
	gk = Fn2280(m)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		p = f
		q = F
		r = aN
		s = h
		t = ae
		u = ap
		v = i
		w = ad
		x = I
		D = T
		y = n
		z = o
		A = k
		B = l
		E = G
		C = 7
		goto a
	}
	bv = gk
	goto aN
aO:
	gn = base.B2i32(bv == 0)
	if bv == 0 {
		cs = gn
		goto r
	}
	K = 7
	L = ap
	goto b
aP:
	bw = 7
	U = T + G + 40
	goto aQ
aR:
	m.StepsLeft = b - 1
	gr = Fn2286(m, U)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		p = f
		q = F
		r = bw
		s = h
		t = ae
		u = ap
		v = i
		w = ad
		x = I
		D = U
		y = n
		z = o
		A = k
		B = l
		E = G
		C = 8
		goto a
	}
	d = gr
	goto aS
aT:
	if d == 0 {
		K = bw
		L = ap
		goto b
	}
	ct = base.I32_wrap_i64(U)
	if ct != 0 {
		goto bO
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	aq = W + 12
	ar = 0
	cu = ct
	goto aU
bO:
	base.MemoryFill(m, d, int32(0), ct)
	goto bP
aV:
	ef = 0
	m.StepsLeft = b - 1
	gv = Fn2333(m, f, 25252215, -1, 128, ef, aq, ef)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		p = f
		q = aq
		r = ar
		s = h
		t = d
		u = cu
		v = i
		w = ad
		x = I
		D = U
		y = n
		z = o
		A = k
		B = l
		E = G
		C = 9
		goto a
	}
	S = gv
	goto aW
aX:
	gy = *(*int32)(unsafe.Add(a, uint32(W)+12))
	af = gy
	goto aY
aZ:
	eg = gz
	goto a0
a1:
	m.StepsLeft = b - 1
	gB = Fn2334(m, af)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		p = f
		q = aq
		r = ar
		s = h
		t = d
		u = S
		v = i
		w = af
		x = I
		D = U
		y = n
		z = o
		A = k
		B = l
		E = G
		C = 10
		goto a
	}
	as = gB
	goto a2
a3:
	if as != 100 {
		bA = as
		at = ar
		bB = h
		aQ = S
		bC = i
		goto k
	}
	bx = 0
	goto a4
a5:
	m.StepsLeft = b - 1
	gF = Fn2356(m, af, 0)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		p = as
		q = aq
		r = bx
		s = h
		t = d
		u = S
		v = i
		w = af
		x = I
		D = U
		y = n
		z = o
		A = k
		B = l
		E = G
		C = 11
		goto a
	}
	aO = gF
	goto a6
a7:
	if aO == 0 {
		bA = as
		at = bx
		bB = h
		aQ = S
		bC = aO
		goto k
	}
	aP = 0
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aP+aO))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[53]))))
	if by == bz {
		goto bR
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[18]))))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[18]))))
	if gI != gJ {
		goto w
	}
bS:
	aP = aP + 1
	goto bQ
bT:
	eh = base.B2i32(by == bz)
	ei = bz
	ej = aP
	goto a8
w:
	goto bT
bR:
	if by != 0 {
		goto bS
	}
	goto w
a9:
	m.StepsLeft = b - 1
	gL = Fn2340(m, af)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		p = bA
		q = aq
		r = at
		s = bB
		t = d
		u = aQ
		v = bC
		w = af
		x = I
		D = U
		y = n
		z = o
		A = k
		B = l
		E = G
		C = 12
		goto a
	}
	goto ba
bb:
	cv = d + 40
	ek = n + cv
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ek
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = at
	if n != 0 {
		goto bU
	}
bV:
	if o != 0 {
		goto bW
	}
bX:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	switch bD - 34 {
	case 0, 5:
		goto x
	case 1, 2, 3, 4:
		goto y
	default:
	}
	switch bD - 91 {
	case 0, 5:
		goto x
	default:
	}
y:
	cB = 0
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	switch bG - 34 {
	case 0, 5:
		goto z
	case 1, 2, 3, 4:
		K = cB
		L = d
		goto b
	default:
	}
	switch bG - 91 {
	case 0, 5:
		goto z
	default:
		K = cB
		L = d
		goto b
	}
bU:
	base.MemoryCopy(m, cv, l, n)
	goto bV
bW:
	base.MemoryCopy(m, ek, k, o)
	goto bX
x:
	cw = 0
	el = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	if el == cw {
		cA = cw
		goto A
	}
	if bD == 91 {
		goto bY
	}
	bE = bD
bZ:
	cx = 1
	bF = cw
	cy = el
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = cx + 1
	if cy&255 != bE {
		goto b1
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(au+em))))
	if bE != gO {
		cA = bF
		goto A
	}
	en = bE
	cz = cx + 2
b2:
	*(*uint8)(unsafe.Add(a, uint32(bF+au))) = uint8(en)
	eo = bF + 1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(cz+au))))
	if ep != 0 {
		cx = cz
		bF = eo
		cy = ep
		goto b0
	}
	cA = eo
A:
	gP = 0
	*(*uint8)(unsafe.Add(a, uint32(cA+au))) = uint8(gP)
	goto y
bY:
	bE = 93
	goto bZ
b1:
	en = cy
	cz = em
	goto b2
z:
	cC = 0
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if eq == cC {
		cG = cC
		goto B
	}
	if bG == 91 {
		goto b3
	}
	bH = bG
b4:
	cD = 1
	cE = eq
	bI = cC
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = cD + 1
	if cE&255 != bH {
		goto b6
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(er+av))))
	if bH != gQ {
		cG = bI
		goto B
	}
	es = bH
	cF = cD + 2
b7:
	*(*uint8)(unsafe.Add(a, uint32(bI+av))) = uint8(es)
	et = bI + 1
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(cF+av))))
	if eu != 0 {
		cD = cF
		cE = eu
		bI = et
		goto b5
	}
	cG = et
B:
	gR = 0
	*(*uint8)(unsafe.Add(a, uint32(cG+av))) = uint8(gR)
	ev = cB
	ew = d
	goto bc
b3:
	bH = 93
	goto b4
b6:
	es = cE
	cF = er
	goto b7
bd:
	*(*int32)(unsafe.Add(a, uint32(bL))) = L
	m.G0 = W + 16
	m.StepsLeft = b
	return K
}
func Fn4140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, hG, hH, hI, hJ, hK, w, hL, hM, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, c, as, A, et, eu, cF, ev int32
	var cG, ew, cH, cI, ex, P, F, G, H, I, d, h3, h4, h5, h6, h7 int32
	var h8, h9, e, ia, ib, cJ, ey, ez, eA, ic, eB, bl, cK, J, B, E int32
	var id, eC, eD, K, eE, eF, bm, U, Q, ie, eG, bn, z, ig, eH, eI int32
	var eJ, cL, cM, cN, cO, ih, eK, cP, ii, ij, ik, il, im, at, in, io int32
	var ip, iq, ir, is, bo, bp, cQ, bq, cR, eL, it, aD, iu, iv, iw, ix int32
	var iy, iz, iA, cS, iB, eM, cT, iC, iD, L, iE, iF, eN, aE, iG, cU int32
	var cV, eO, iH, cW, eP, iI, eQ, iJ, iK, eR, eS, eT, eU, iL, iM, iN int32
	var iO, iP, iQ, au, iR, iS, iT, eV, iU, eW, aa, eX, iV, br, iW, V int32
	var iX, eY, iY, iZ, eZ, i0, cX, i1, e0, i2, i3, bs, i4, i5, i6, av int32
	var i7, e1, e2, i8, i9, ja, jb, jc, bt, jd, je, jf, jg, cY, cZ, c0 int32
	var c1, jh, ji, jj, jk, jl, jm, jn, jo, e3, e4, jp, jq, aF, jr, js int32
	var jt, ju, jv, jw, jx, bu, jy, jz, jA, e5, jB, aw, jC, jD, bv, jE int32
	var jF, jG, jH, jI, ax, jJ, jK, jL, jM, jN, jO, c2, bw, c3, aG, c4 int32
	var e6, jP, jQ, jR, jS, jT, jU, jV, c5, jW, jX, ab, c6, bx, c7, aH int32
	var jY, e7, c8, jZ, e8, e9, j0, j1, c9, j2, fa, da, db, j3, j4, fb int32
	var j5, fc, j6, fd, fe, ff, fg, j7, j8, j9, ka, kb, kc, ay, kd, ke int32
	var kf, fh, kg, by, kh, fi, fj, ki, fk, fl, aI, bz, bA, bB, kj, fm int32
	var dc, fn, fo, fp, aJ, aK, aL, aM, aN, kk, kl, fq, dd, fr, km, kn int32
	var aO, ko, R, kp, kq, kr, bC, ks, fs, ft, fu, fv, S, ac, ad, fw int32
	var fx, de, C, aP, bD, aQ, aR, df, kt, fy, fz, fA, ku, fB, kv, bE int32
	var dg, kw, kx, ky, aS, kz, kA, fC, kB, fD, fE, kC, aT, bF, ae, kD int32
	var kE, kF, af, kG, fF, fG, aU, bG, fH, fI, fJ, fK, kH, aV, fL, fM int32
	var ag, kI, fN, kJ, fO, ah, kK, fP, fQ, fR, fS, kL, aW, aX, aY, bH int32
	var bI, bJ, bK, kM, kN, kO, dh, kP, fT, di, fU, fV, dj, bL, bM, bN int32
	var bO, bP, kQ, kR, kS, dk, kT, fW, dl, dm, dn, do, bQ, dp, dq, fX int32
	var dr, fY, ds, dt, kU, kV, bR, T, W, kW, kX, kY, X, kZ, fZ, ai int32
	var f0, f1, du, D, aZ, bS, a0, a1, dv, k0, f2, f3, f4, k1, f5, k2 int32
	var bT, dw, k3, k4, k5, a2, k6, k7, f6, k8, f7, f8, k9, bU, bV, aj int32
	var la, lb, lc, ak, ld, bW, le, f9, ga, a3, bX, gb, gc, gd, ge, lf int32
	var a4, gf, gg, al, lg, gh, lh, gi, am, li, gj, gk, gl, gm, lj, a5 int32
	var a6, a7, bY, bZ, b0, b1, lk, ll, lm, dx, ln, gn, dy, gp, gq, dz int32
	var b2, b3, b4, b5, b6, lo, lp, lq, dA, lr, gr, dB, Y, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, ls, lt, gs, a8, b7, lu, gt, dM, lv int32
	var gu, dN, dO, b8, lw, lx, ly, az, gv, b9, ca, a9, cb, cc, cd, ce int32
	var N, cf, cg, ch, ci, lz, ba, lA, gw, cj, ck, lB, bb, lC, lD, lE int32
	var lF, lG, an, lH, lI, lJ, lK, lL, lM, lN, dP, bc, dQ, gx, gy, cl int32
	var cm, lO, lP, lQ, lR, lS, lT, lU, cn, lV, lW, gz, co, cp, lX, lY int32
	var cq, lZ, gA, gB, l3, l4, bd, l5, gC, cr, l6, gD, l7, gE, l8, ao int32
	var l9, gF, ma, gG, dR, dS, mb, mc, md, dT, me, dU, dV, dW, dX, dY int32
	var mf, mg, mh, mi, mj, mk, ap, ml, mm, mn, gH, mo, gI, gJ, gK, Z int32
	var mp, gL, gM, cs, be, ct, cu, gN, dZ, gO, O, d0, d1, d2, gP, mq int32
	var d3, mr, ms, mt, d4, mu, d5, gQ, mv, gR, mw, d6, d7, mx, d8, d9 int32
	var gS, bf, gT, ea, aA, my, gU, bg, gV, gW, mz, aq, aB, gX, gY, gZ int32
	var eb, g0, g1, g2, g3, g4, g5, cv, cw, cx, cy, cz, cA, cB, mA, ar int32
	var mB, mC, mD, mE, mF, bh, mG, mH, mI, mJ, mK, ec, ed, g6, g7, g8 int32
	var mL, mM, mN, mO, mP, mQ, mR, ee, mS, mT, g9, ef, eg, mU, ha, hb int32
	var hc, hd, aC, eh, ei, ej, he, mV, hf, mW, ek, hg, cC, el, em, bi int32
	var en, mX, hh, hi, mY, mZ, eo, m0, bj, m1, hj, m2, m3, hk, hl, m4 int32
	var m5, m6, m7, m8, m9, bk, na, nb, nc, nd, ne, hm, hn, ho, hp, ep int32
	var hq, hr, hs, ht, hu, hv, hw, hx, nf, hy, ng, nh, ni, nj, nk, hz int32
	var nl, nm, eq, hA, nn, no, np, nq, nr, ns, nt, hB, nu, nv, cD, nw int32
	var er, es, nx, hC, ny, nz, nA, nB, nC, nD, nE, nF, hD, nG, nH, nI int32
	var nJ, nK, cE, nL, hE, hF, nM, f, g, h, i, j, k, l, n, o int32
	var p, q, r, s, t, u, v, nN, nO, nP, nQ, nR, nS, x, nT, nU int32
	var nV int32
	_ = m1
	y = 0
	hG = m.G1
	if hG == 2 {
		goto x
	}
	c = l0
	as = l1
	A = l2
	et = y
	eu = y
	cF = y
	ev = y
	cG = y
	ew = y
	cH = y
	cI = y
	ex = y
	P = y
	F = y
	G = y
	H = y
	I = y
	d = y
y:
	h3 = m.G1
	if h3 == 2 {
		goto z
	}
	e = y
A:
	ia = m.G1
	if ia == 0 {
		goto B
	}
	bl = et
	cK = eu
	J = ev
	B = ew
	E = ex
C:
	id = m.G1
	if id == 0 {
		goto D
	}
	eC = bl
	eD = cI
E:
	K = eC
	eE = cK
	eF = cF
	bm = cG
	U = cH
	Q = eD
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = m.G1
	if ie == 0 {
		goto G
	}
	bn = eE
	z = eF
H:
	ig = m.G1
	if ig == 0 {
		goto I
	}
	cN = bn
	cO = bm
J:
	ih = m.G1
	eK = 0
	if base.B2i32(ih == eK)|base.B2i32(e == eK) != 0 {
		goto K
	}
	eW = cN
L:
	aa = eW
	eX = cO
M:
	iV = m.G1
	if iV != 0 {
		goto N
	}
	br = base.B2i32(B == 0)
O:
	iW = m.G1
	if iW == 0 {
		goto P
	}
	V = br
Q:
	iX = m.G1
	if V != 0 {
		goto R
	}
	eY = 1
S:
	if eY != 0 {
		goto T
	}
	e0 = aa
U:
	i2 = m.G1
	if i2 == 0 {
		goto V
	}
	bs = e0
W:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(e == 2) != 0 {
		goto X
	}
	av = bs
Y:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(e == 3) != 0 {
		goto Z
	}
	aw = U
aa:
	jC = m.G1
	if jC == 0 {
		goto ab
	}
ac:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
	by = V
ae:
	kh = m.G1
	if kh == 0 {
		goto af
	}
	fk = z
	fl = by
ag:
	aI = av
	bz = fk
	bA = fl
	bB = aw
i:
	kj = m.G1
	if kj == 0 {
		goto ah
	}
	fn = K
	fo = Q
ai:
	fp = fn
	aJ = aI
	aK = bz
	aL = bA
	aM = bB
	aN = fo
aj:
	kk = m.G1
	if kk == 0 {
		goto ak
	}
	aO = fp
al:
	ko = m.G1
	if ko == 0 {
		goto am
	}
	R = P
an:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(e == 5) != 0 {
		goto ao
	}
	bC = aO
ap:
	ks = m.G1
	if ks == 0 {
		goto aq
	}
	fu = bC
	fv = J
	S = aL
	ac = G
	ad = H
ar:
	fw = fu
	fx = aJ
	de = aK
	C = fv
	aP = B
	bD = aM
	aQ = aN
	aR = F
	df = I
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kt = m.G1
	if kt == 0 {
		goto at
	}
	bE = fw
	dg = fx
au:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(e == 6) != 0 {
		goto av
	}
	aS = de
aw:
	kz = m.G1
	if kz == 0 {
		goto ax
	}
	aT = bE
	bF = dg
	ae = df
ay:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(e == 7) != 0 {
		goto az
	}
	af = bD
aA:
	kG = m.G1
	if kG == 0 {
		goto aB
	}
	fF = aT
	fG = bF
aC:
	aU = fF
	bG = fG
	fH = aS
	fI = aP
	fJ = aQ
	fK = aR
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kH = m.G1
	if kH == 0 {
		goto aE
	}
	bH = fH
	bI = fI
	bJ = fJ
	bK = fK
aF:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(e == 8) != 0 {
		goto aG
	}
	dh = bH
aH:
	kP = m.G1
	if kP == 0 {
		goto aI
	}
	fU = aU
	fV = bG
aJ:
	dj = fU
	bL = fV
	bM = dh
	bN = bI
	bO = bJ
	bP = bK
aK:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(e == 9) != 0 {
		goto aL
	}
	dk = dj
aM:
	kT = m.G1
	if kT == 0 {
		goto aN
	}
	fW = dk
	dl = bL
	dm = bM
	dn = C
	do = S
	bQ = bN
	dp = af
	dq = bO
	fX = R
	dr = bP
	fY = ac
	ds = ad
	dt = ae
aO:
	kU = m.G1
	if kU == 0 {
		goto aP
	}
	bR = fW
	T = fX
	W = fY
aQ:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(e == 10) != 0 {
		goto aR
	}
	X = do
aS:
	kZ = m.G1
	if kZ == 0 {
		goto aT
	}
	fZ = dn
	ai = ds
aU:
	f0 = bR
	f1 = dl
	du = dm
	D = fZ
	aZ = bQ
	bS = dp
	a0 = dq
	a1 = dr
	dv = dt
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k0 = m.G1
	if k0 == 0 {
		goto aW
	}
	bT = f0
	dw = f1
aX:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(e == 11) != 0 {
		goto aY
	}
	a2 = du
aZ:
	k6 = m.G1
	if k6 == 0 {
		goto a0
	}
	bU = bT
	bV = dw
	aj = dv
a1:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(e == 12) != 0 {
		goto a2
	}
	ak = bS
a3:
	ld = m.G1
	if ld != 0 {
		goto a4
	}
	bW = base.B2i32(c <= 0)
a5:
	le = m.G1
	if le == 0 {
		goto a6
	}
	f9 = bW
	ga = bV
a7:
	a3 = f9
	bX = ga
	gb = a2
	gc = aZ
	gd = a0
	ge = a1
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = m.G1
	if lf == 0 {
		goto a9
	}
	bY = gb
	bZ = gc
	b0 = gd
	b1 = ge
ba:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(e == 13) != 0 {
		goto bb
	}
	dx = bY
bc:
	ln = m.G1
	if ln == 0 {
		goto bd
	}
	gp = a3
	gq = bX
be:
	dz = gp
	b2 = gq
	b3 = dx
	b4 = bZ
	b5 = b0
	b6 = b1
bf:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(e == 14) != 0 {
		goto bg
	}
	dA = dz
bh:
	lr = m.G1
	if lr == 0 {
		goto bi
	}
	gr = dA
	dB = b2
	Y = b3
	dC = D
	dD = X
	dE = b4
	dF = ak
	dG = b5
	dH = T
	dI = b6
	dJ = W
	dK = ai
	dL = aj
bj:
	ls = m.G1
	if ls == 0 {
		goto bk
	}
	dO = c
	b8 = gr
bl:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(e == 15) != 0 {
		goto bm
	}
bn:
	ly = m.G1
	if ly == 0 {
		goto bo
	}
	az = dO
	gv = b8
	b9 = dB
	ca = Y
	a9 = dC
	cb = dD
	cc = dE
	cd = dF
	ce = dG
	N = dH
	cf = dI
	cg = dJ
	ch = dK
	ci = dL
bp:
	lz = m.G1
	if lz != 0 {
		goto bq
	}
	ba = base.B2i32(255 < uint32(N))
br:
	lA = m.G1
	if lA == 0 {
		goto bs
	}
	cj = ba
	ck = b9
bt:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(e == 16) != 0 {
		goto bu
	}
	gI = cb
bv:
	gJ = cj
	gK = ck
	Z = gI
bw:
	mp = m.G1
	if mp == 0 {
		goto bx
	}
	gM = a9
	cs = cf
	be = cg
	ct = ch
	cu = d
by:
	gN = gJ
	dZ = gK
	gO = ca
	O = gM
	d0 = cc
	d1 = cd
	d2 = ce
	gP = ci
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = m.G1
	if mq == 0 {
		goto bA
	}
	cv = gN
	cw = dZ
	cx = gO
	cy = d0
	cz = d1
	cA = d2
	cB = gP
bB:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(e == 17) != 0 {
		goto bC
	}
bD:
	ne = m.G1
	if ne == 0 {
		goto bE
	}
	hm = cv
	hn = cw
	ho = cx
	hp = O
	ep = Z
	hq = cy
	hr = cz
	hs = cA
	ht = cs
	hu = be
	hv = ct
	hw = cB
	hx = cu
bF:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(e == 18) != 0 {
		goto bG
	}
bH:
	nK = m.G1
	if nK == 0 {
		goto bI
	}
	cE = ep
g:
	nL = m.G1
	if nL != 0 {
		goto bJ
	}
	hE = 2
bK:
	hF = hE
bL:
	nM = m.G1
	if nM == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 72
	hK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(w)))
	hM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	hP = *(*int32)(unsafe.Add(a, uint32(w)+20))
	hQ = *(*int32)(unsafe.Add(a, uint32(w)+24))
	hR = *(*int32)(unsafe.Add(a, uint32(w)+28))
	hS = *(*int32)(unsafe.Add(a, uint32(w)+32))
	hT = *(*int32)(unsafe.Add(a, uint32(w)+36))
	hU = *(*int32)(unsafe.Add(a, uint32(w)+40))
	hV = *(*int32)(unsafe.Add(a, uint32(w)+44))
	hW = *(*int32)(unsafe.Add(a, uint32(w)+48))
	hX = *(*int32)(unsafe.Add(a, uint32(w)+52))
	hY = *(*int32)(unsafe.Add(a, uint32(w)+56))
	hZ = *(*int32)(unsafe.Add(a, uint32(w)+60))
	h0 = *(*int32)(unsafe.Add(a, uint32(w)+64))
	h1 = *(*int32)(unsafe.Add(a, uint32(w)+68))
	h2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = hL
	as = h2
	A = hM
	et = hN
	eu = hO
	cF = hP
	ev = hQ
	cG = hR
	ew = hS
	cH = hT
	cI = hU
	ex = hV
	P = hW
	F = hX
	G = hY
	H = hZ
	I = h0
	d = h1
	goto y
a:
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = v
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR + 4
	nS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = u
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV + 72
	m.StepsLeft = b
	return 0
z:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	e = h9
	goto A
B:
	ib = m.G0
	cJ = ib - 16
	m.G0 = cJ
	ey = *(*int32)(unsafe.Add(a, uint32(A)))
	ez = 0
	eA = base.B2i32(ey&8192 == ez)
	if eA == ez {
		goto bN
	}
	ic = *(*int32)(unsafe.Add(a, uint32(A+12)))
	eB = ic
bO:
	bl = base.B2i32(c <= 0)
	cK = eA
	J = cJ
	B = eB
	E = cJ
	goto C
bN:
	eB = int32(uint32(ey)>>15) & 127
	goto bO
D:
	if bl != 0 {
		fp = bl
		aJ = cK
		aK = cF
		aL = cG
		aM = cH
		aN = cI
		goto aj
	}
	eC = as
	eD = c
	goto E
G:
	eG = *(*int32)(unsafe.Add(a, uint32(K)))
	bn = base.B2i32(eG == 0)
	z = eG
	goto H
I:
	if bn != 0 {
		cL = bn
		cM = bm
		goto j
	}
	eH = z & 3
	if eH != 0 {
		cL = eH
		cM = bm
		goto j
	}
	eI = *(*int32)(unsafe.Add(a, uint32(z)))
	eJ = base.B2i32(eI&31 == 7)
	if eI&31 == 7 {
		aa = z
		eX = eJ
		goto M
	}
	cL = z
	cM = eJ
j:
	cN = cL
	cO = cM
	goto J
K:
	cP = 0
	ii = m.G1
	if ii == 2 {
		goto bP
	}
	bo = z
	bp = 7
	cQ = 25170098
	bq = 3361
	cR = cP
	eL = cP
bQ:
	it = m.G1
	if it != 0 {
		goto bR
	}
	aD = 2
bS:
	iu = m.G1
	if iu == 2 {
		goto bT
	}
	cS = cP
bU:
	iB = m.G1
	eM = 0
	if base.B2i32(iB == eM)|base.B2i32(cS == eM) != 0 {
		goto bV
	}
	L = cR
bW:
	iE = m.G1
	if iE == 0 {
		goto bX
	}
	cW = bp
	eP = aD
bY:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(cS == 1) != 0 {
		goto bZ
	}
b0:
	iK = m.G1
	if iK == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	iU = m.G1
	if iU == 1 {
		f = c
		g = K
		h = cN
		i = z
		j = J
		k = cO
		l = B
		n = U
		o = Q
		p = P
		q = F
		r = G
		s = H
		t = I
		u = d
		v = 0
		goto a
	}
	eW = eV
	goto L
l:
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = eU
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 4
	iQ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bo
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = eR
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = eT
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = eS
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 24
	eV = 0
	goto k
bP:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 24
	im = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(at)))
	io = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(at)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(at)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(at)+16))
	is = *(*int32)(unsafe.Add(a, uint32(at)+20))
	bo = in
	bp = io
	cQ = ip
	bq = iq
	cR = ir
	eL = is
	goto bQ
bR:
	aD = eL
	goto bS
bT:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	cS = iA
	goto bU
bV:
	cT = 0
	m.StepsLeft = b - 1
	iC = Fn11062(m, bo, bq, cT, cT)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		eR = bp
		eS = aD
		eT = cR
		eU = cT
		goto l
	}
	L = iC
	goto bW
bX:
	switch L - 2 {
	case 0, 8:
		eO = aD
		goto b2
	default:
	}
	if L == 0 {
		goto m
	}
	if L&3 != 0 {
		goto m
	}
	iF = *(*int32)(unsafe.Add(a, uint32(L)))
	cU = aD
	cV = iF & 31
n:
	if cV != bp {
		goto b3
	}
	eO = L
b2:
	eV = eO
	goto k
b3:
	m.StepsLeft = b - 1
	iH = Fn10004(m, bq)
	a = m.M
	b = m.StepsLeft
	cW = iH
	eP = cU
	goto bY
m:
	eN = 1
	aE = base.I32_rotl(L, int32(31))
	if base.B2i32(uint32(aE) <= 5)&(int32(base.Ui32(int32(43))>>(uint(aE)%32))&eN) == 0 {
		cU = aE
		cV = L&eN | 20
		goto n
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[54])))
	cU = aE
	cV = iG
	goto n
bZ:
	m.StepsLeft = b - 1
	Fn5148(m, bo, cQ, cW, L)
	a = m.M
	b = m.StepsLeft
	eQ = 1
	iJ = m.G1
	if iJ == eQ {
		eR = cW
		eS = eP
		eT = L
		eU = eQ
		goto l
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	br = eX
	goto O
P:
	if br != 0 {
		aI = aa
		bz = z
		bA = br
		bB = U
		goto i
	}
	V = base.B2i32(aa == 2)
	goto Q
R:
	eY = iX
	goto S
T:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(e == 1) != 0 {
		goto b4
	}
	cX = aa
b5:
	i1 = m.G1
	if i1 == 0 {
		aI = cX
		bz = z
		bA = V
		bB = U
		goto i
	}
	e0 = cX
	goto U
b4:
	m.StepsLeft = b - 1
	iZ = Fn4041(m, aa, 0, B)
	a = m.M
	b = m.StepsLeft
	eZ = 1
	i0 = m.G1
	if i0 == eZ {
		f = c
		g = K
		h = aa
		i = z
		j = J
		k = V
		l = B
		n = U
		o = Q
		p = P
		q = F
		r = G
		s = H
		t = I
		u = d
		v = eZ
		goto a
	}
	cX = iZ
	goto b5
V:
	i3 = *(*int32)(unsafe.Add(a, _consts[55]))
	bs = i3
	goto W
X:
	m.StepsLeft = b - 1
	i5 = Fn4010(m, bs, B)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		f = c
		g = K
		h = bs
		i = z
		j = J
		k = V
		l = B
		n = U
		o = Q
		p = P
		q = F
		r = G
		s = H
		t = I
		u = d
		v = 2
		goto a
	}
	av = i5
	goto Y
Z:
	e1 = 2
	e2 = 0
	i8 = m.G1
	if i8 == e1 {
		goto b6
	}
	cY = av
	cZ = e1
	c0 = B
	c1 = e2
b7:
	jh = m.G1
	ji = m.G1
	if ji == 2 {
		goto b8
	}
	e3 = e2
b9:
	if base.B2i32(jh == 0)|base.B2i32(e3 == 0) != 0 {
		goto ca
	}
	aF = c1
cb:
	jr = m.G1
	if jr == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jB = m.G1
	if jB == 1 {
		f = c
		g = K
		h = av
		i = z
		j = J
		k = V
		l = B
		n = U
		o = Q
		p = P
		q = F
		r = G
		s = H
		t = I
		u = d
		v = 3
		goto a
	}
	aw = e5
	goto aa
b6:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 16
	jc = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(jc)))
	jd = *(*int32)(unsafe.Add(a, uint32(bt)))
	je = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	cY = jd
	cZ = je
	c0 = jf
	c1 = jg
	goto b7
cd:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = e4
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cY
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = c1
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 16
	e5 = 0
	goto o
b8:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	e3 = jo
	goto b9
ca:
	e4 = 0
	m.StepsLeft = b - 1
	jp = Fn5648(m, e4, 20506, 16)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		goto cd
	}
	aF = jp
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(aF+12))) = c0
	*(*int32)(unsafe.Add(a, uint32(aF+8))) = cZ
	*(*int32)(unsafe.Add(a, uint32(aF+4))) = cY
	e5 = aF
	goto o
ab:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aw
	goto ac
ad:
	bv = 0
	jE = m.G1
	if jE == 2 {
		goto ce
	}
	c2 = z
	bw = 3169
	c3 = bv
	aG = 2055
	c4 = aw
	e6 = bv
cf:
	jP = m.G1
	if jP == 2 {
		goto cg
	}
	c5 = bv
ch:
	jW = m.G1
	if jW == 0 {
		goto ci
	}
	bx = c2
	c7 = c3
	aH = e6
cj:
	jY = m.G1
	if bx != 0 {
		goto ck
	}
	e7 = 1
cl:
	c8 = 0
	jZ = m.G1
	if base.B2i32(jZ == c8)|base.B2i32(c5 == c8) != 0 {
		goto cm
	}
	e8 = c8
cn:
	if e8 != 0 {
		goto co
	}
	c9 = c7
cp:
	j2 = m.G1
	if j2 == 0 {
		goto cq
	}
	da = bx
	db = bw
cr:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(c5 == 1) != 0 {
		goto cs
	}
	fc = aG
ct:
	j6 = m.G1
	if j6 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kg = m.G1
	if kg == 1 {
		f = c
		g = K
		h = av
		i = z
		j = J
		k = V
		l = B
		n = aw
		o = Q
		p = P
		q = F
		r = G
		s = H
		t = I
		u = d
		v = 4
		goto a
	}
	by = fh
	goto ae
ce:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 24
	jI = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	jK = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	jN = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	jO = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	c2 = jJ
	bw = jK
	c3 = jL
	aG = jM
	c4 = jN
	e6 = jO
	goto cf
q:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = fg
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = fd
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ff
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = c4
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = aH
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 24
	fh = 0
	goto p
cg:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 4
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	c5 = jV
	goto ch
ci:
	jX = m.G0
	ab = jX - 32
	m.G0 = ab
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = c6
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = c3
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = c2
	bx = base.B2i32(aG == c6)
	c7 = c6
	aH = ab
	goto cj
ck:
	e7 = jY
	goto cl
cm:
	e8 = e7
	goto cn
co:
	e9 = 0
	m.StepsLeft = b - 1
	j0 = Fn8096(m, aG, c4, e9, -1)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		fd = bx
		fe = bw
		ff = c7
		fg = e9
		goto q
	}
	c9 = j0
	goto cp
cq:
	fa = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(aH)+28)) = fa
	da = aH + 8
	db = fa
	goto cr
cs:
	m.StepsLeft = b - 1
	j4 = Fn11089(m, 5055, da, c9, db)
	a = m.M
	b = m.StepsLeft
	fb = 1
	j5 = m.G1
	if j5 == fb {
		fd = da
		fe = db
		ff = c9
		fg = fb
		goto q
	}
	fc = j4
	goto ct
cu:
	m.G0 = aH + 32
	fh = fc
	goto p
af:
	fi = base.B2i32(by == 10)
	if by == 10 {
		gr = K
		dB = av
		Y = z
		dC = J
		dD = fi
		dE = B
		dF = aw
		dG = Q
		dH = P
		dI = F
		dJ = G
		dK = H
		dL = I
		goto bj
	}
	fj = E + 12
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = fj
	ki = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = ki
	fl = fi
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	fm = K + 4
	dc = Q - 1
	if dc != 0 {
		K = fm
		eE = aI
		eF = bz
		bm = bA
		U = bB
		Q = dc
		goto F
	}
	fn = fm
	fo = dc
	goto ai
ak:
	kl = m.G0
	fq = 16
	dd = kl - fq
	m.G0 = dd
	m.StepsLeft = b - 1
	fr = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = fr
	km = *(*int32)(unsafe.Add(a, uint32(fr+8)))
	m.StepsLeft = b - 1
	kn = Fn10829(m, km)
	a = m.M
	b = m.StepsLeft
	m.G0 = dd + fq
	aO = base.B2i32(base.B2i32(kn != 0) == 0)
	goto al
am:
	if aO != 0 {
		fW = aO
		dl = aJ
		dm = aK
		dn = J
		do = aL
		bQ = B
		dp = aM
		dq = aN
		fX = P
		dr = F
		fY = G
		ds = H
		dt = I
		goto aO
	}
	R = c + 1
	goto an
ao:
	m.StepsLeft = b - 1
	kq = Fn8111(m)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		f = c
		g = aO
		h = aJ
		i = aK
		j = J
		k = aL
		l = B
		n = aM
		o = aN
		p = R
		q = F
		r = G
		s = H
		t = I
		u = d
		v = 5
		goto a
	}
	bC = kq
	goto ap
aq:
	fs = base.B2i32(1 < bC)
	if 1 < bC {
		az = c
		gv = fs
		b9 = aJ
		ca = aK
		a9 = J
		cb = aL
		cc = B
		cd = aM
		ce = aN
		N = R
		cf = F
		cg = G
		ch = H
		ci = I
		goto bp
	}
	ft = 0
	fu = fs
	fv = ft
	S = A + 12
	ac = base.B2i32(c <= ft)
	ad = A + 20
	goto ar
at:
	fy = *(*int32)(unsafe.Add(a, uint32(A)))
	fz = 0
	fA = base.B2i32(fy&8192 == fz)
	if fA == fz {
		goto cv
	}
	ku = *(*int32)(unsafe.Add(a, uint32(S)))
	fB = ku
cw:
	if fB <= C {
		cE = S
		goto g
	}
	kv = *(*int32)(unsafe.Add(a, _consts[55]))
	bE = kv
	dg = fA
	goto au
cv:
	fB = int32(uint32(fy)>>15) & 127
	goto cw
av:
	m.StepsLeft = b - 1
	kx = Fn4010(m, bE, R)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		f = c
		g = bE
		h = dg
		i = de
		j = C
		k = S
		l = aP
		n = bD
		o = aQ
		p = R
		q = aR
		r = ac
		s = ad
		t = df
		u = d
		v = 6
		goto a
	}
	aS = kx
	goto aw
ax:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	fC = kA & 32
	if fC != 0 {
		goto cx
	}
	kB = *(*int32)(unsafe.Add(a, uint32(ad)))
	fD = kB
cy:
	fE = C << 2
	kC = *(*int32)(unsafe.Add(a, uint32(fD+fE)))
	aT = kC
	bF = fC
	ae = fE
	goto ay
cx:
	fD = S
	goto cy
az:
	m.StepsLeft = b - 1
	kE = Fn4030(m, aS, aT)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		f = c
		g = aT
		h = bF
		i = aS
		j = C
		k = S
		l = aP
		n = bD
		o = aQ
		p = R
		q = aR
		r = ac
		s = ad
		t = ae
		u = d
		v = 7
		goto a
	}
	af = kE
	goto aA
aB:
	if ac != 0 {
		dj = aT
		bL = bF
		bM = aS
		bN = aP
		bO = aQ
		bP = aR
		goto aK
	}
	fF = as
	fG = c
	goto aC
aE:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	fL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if fL&8192 == 0 {
		goto cz
	}
	fO = 2
	ah = int32(uint32(fL)>>15) & 127
	kK = base.B2i32(ah == 0)
	if ah == 0 {
		aW = fO
		aX = ah
		aY = kK
		goto c
	}
	fP = base.B2i32(ah <= C)
	if ah <= C {
		aW = fO
		aX = ah
		aY = fP
		goto c
	}
	fQ = ah
	fR = fP
	fS = aV + 12
cA:
	kL = *(*int32)(unsafe.Add(a, uint32(fS+ae)))
	aW = kL
	aX = fQ
	aY = fR
c:
	bH = aW
	bI = aX
	bJ = aV
	bK = aY
	goto aF
cz:
	fM = 2
	ag = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	kI = base.B2i32(ag == 0)
	if ag == 0 {
		aW = fM
		aX = ag
		aY = kI
		goto c
	}
	fN = base.B2i32(ag <= C)
	if ag <= C {
		aW = fM
		aX = ag
		aY = fN
		goto c
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	fQ = ag
	fR = fN
	fS = kJ
	goto cA
aG:
	m.StepsLeft = b - 1
	kN = Fn4030(m, af, bH)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		f = c
		g = aU
		h = bG
		i = bH
		j = C
		k = S
		l = bI
		n = af
		o = bJ
		p = R
		q = bK
		r = ac
		s = ad
		t = ae
		u = d
		v = 8
		goto a
	}
	dh = kN
	goto aH
aI:
	fT = aU + 4
	di = bG - 1
	if di != 0 {
		aU = fT
		bG = di
		fH = dh
		fI = bI
		fJ = bJ
		fK = bK
		goto aD
	}
	fU = fT
	fV = di
	goto aJ
aL:
	m.StepsLeft = b - 1
	kR = Fn11081(m, af)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		f = c
		g = dj
		h = bL
		i = bM
		j = C
		k = S
		l = bN
		n = af
		o = bO
		p = R
		q = bP
		r = ac
		s = ad
		t = ae
		u = d
		v = 9
		goto a
	}
	dk = kR
	goto aM
aN:
	fw = dk
	fx = bL
	de = bM
	C = C + 1
	aP = bN
	bD = af
	aQ = bO
	aR = bP
	df = ae
	goto as
aP:
	kV = *(*int32)(unsafe.Add(a, _consts[55]))
	bR = kV
	T = A + 12
	W = c + 1
	goto aQ
aR:
	m.StepsLeft = b - 1
	kX = Fn4010(m, bR, bQ)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		f = c
		g = bR
		h = dl
		i = dm
		j = dn
		k = do
		l = bQ
		n = dp
		o = dq
		p = T
		q = dr
		r = W
		s = ds
		t = dt
		u = d
		v = 10
		goto a
	}
	X = kX
	goto aS
aT:
	fZ = 0
	ai = A + 20
	goto aU
aW:
	f2 = *(*int32)(unsafe.Add(a, uint32(A)))
	f3 = 0
	f4 = base.B2i32(f2&8192 == f3)
	if f4 == f3 {
		goto cB
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(T)))
	f5 = k1
cC:
	if f5 <= D {
		hF = X
		goto bL
	}
	k2 = *(*int32)(unsafe.Add(a, _consts[55]))
	bT = k2
	dw = f4
	goto aX
cB:
	f5 = int32(uint32(f2)>>15) & 127
	goto cC
aY:
	m.StepsLeft = b - 1
	k4 = Fn4010(m, bT, W)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		f = c
		g = bT
		h = dw
		i = du
		j = D
		k = X
		l = aZ
		n = bS
		o = a0
		p = T
		q = a1
		r = W
		s = ai
		t = dv
		u = d
		v = 11
		goto a
	}
	a2 = k4
	goto aZ
a0:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	f6 = k7 & 32
	if f6 != 0 {
		goto cD
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	f7 = k8
cE:
	f8 = D << 2
	k9 = *(*int32)(unsafe.Add(a, uint32(f7+f8)))
	bU = k9
	bV = f6
	aj = f8
	goto a1
cD:
	f7 = T
	goto cE
a2:
	m.StepsLeft = b - 1
	lb = Fn4030(m, a2, bU)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		f = c
		g = bU
		h = bV
		i = a2
		j = D
		k = X
		l = aZ
		n = bS
		o = a0
		p = T
		q = a1
		r = W
		s = ai
		t = aj
		u = d
		v = 12
		goto a
	}
	ak = lb
	goto a3
a4:
	bW = bU
	goto a5
a6:
	if bW != 0 {
		dz = bW
		b2 = bV
		b3 = a2
		b4 = aZ
		b5 = a0
		b6 = a1
		goto bf
	}
	f9 = as
	ga = c
	goto a7
a9:
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	gf = *(*int32)(unsafe.Add(a, uint32(a4)))
	if gf&8192 == 0 {
		goto cF
	}
	gi = 2
	am = int32(uint32(gf)>>15) & 127
	li = base.B2i32(am == 0)
	if am == 0 {
		a5 = gi
		a6 = am
		a7 = li
		goto d
	}
	gj = base.B2i32(am <= D)
	if am <= D {
		a5 = gi
		a6 = am
		a7 = gj
		goto d
	}
	gk = am
	gl = gj
	gm = a4 + 12
cG:
	lj = *(*int32)(unsafe.Add(a, uint32(gm+aj)))
	a5 = lj
	a6 = gk
	a7 = gl
d:
	bY = a5
	bZ = a6
	b0 = a4
	b1 = a7
	goto ba
cF:
	gg = 2
	al = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	lg = base.B2i32(al == 0)
	if al == 0 {
		a5 = gg
		a6 = al
		a7 = lg
		goto d
	}
	gh = base.B2i32(al <= D)
	if al <= D {
		a5 = gg
		a6 = al
		a7 = gh
		goto d
	}
	lh = *(*int32)(unsafe.Add(a, uint32(a4+20)))
	gk = al
	gl = gh
	gm = lh
	goto cG
bb:
	m.StepsLeft = b - 1
	ll = Fn4030(m, ak, bY)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		f = c
		g = a3
		h = bX
		i = bY
		j = D
		k = X
		l = bZ
		n = ak
		o = b0
		p = T
		q = b1
		r = W
		s = ai
		t = aj
		u = d
		v = 13
		goto a
	}
	dx = ll
	goto bc
bd:
	gn = a3 + 4
	dy = bX - 1
	if dy != 0 {
		a3 = gn
		bX = dy
		gb = dx
		gc = bZ
		gd = b0
		ge = b1
		goto a8
	}
	gp = gn
	gq = dy
	goto be
bg:
	m.StepsLeft = b - 1
	lp = Fn4030(m, X, ak)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		f = c
		g = dz
		h = b2
		i = b3
		j = D
		k = X
		l = b4
		n = ak
		o = b5
		p = T
		q = b6
		r = W
		s = ai
		t = aj
		u = d
		v = 14
		goto a
	}
	dA = lp
	goto bh
bi:
	f0 = dA
	f1 = b2
	du = b3
	D = D + 1
	aZ = b4
	bS = ak
	a0 = b5
	a1 = b6
	dv = aj
	goto aV
bk:
	lt = *(*int32)(unsafe.Add(a, _consts[57]))
	if Y == 0 {
		goto r
	}
	if Y&3 != 0 {
		goto r
	}
	a8 = Y + 4
e:
	b7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if b7 == 0 {
		goto cH
	}
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	if lu&8220 != 0 {
		goto cI
	}
	gu = b7
cJ:
	dN = gu
cK:
	*(*int32)(unsafe.Add(a, uint32(E))) = dN
	dO = dN
	b8 = lt
	goto bl
r:
	switch Y {
	case 0:
		a8 = 28510580
		goto e
	default:
	case 2:
		goto cL
	case 6:
		goto cM
	}
	if Y&1 != 0 {
		goto cN
	}
	gs = 28512092
cO:
	a8 = gs
	goto e
cM:
	a8 = 28510576
	goto e
cL:
	a8 = 28510572
	goto e
cN:
	gs = 28510508
	goto cO
cH:
	dN = 0
	goto cK
cI:
	gt = b7
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(gt+20)))
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(dM))))
	if lv&8220 != 0 {
		gt = dM
		goto cP
	}
	gu = dM
	goto cJ
bm:
	m.StepsLeft = b - 1
	Fn5082(m, b8, 25356664, E)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		f = dO
		g = b8
		h = dB
		i = Y
		j = dC
		k = dD
		l = dE
		n = dF
		o = dG
		p = dH
		q = dI
		r = dJ
		s = dK
		t = dL
		u = d
		v = 15
		goto a
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	ba = gv
	goto br
bs:
	if ba == 0 {
		goto cQ
	}
	if 1073741824 <= uint32(N) {
		hm = ba
		hn = b9
		ho = ca
		hp = a9
		ep = cb
		hq = cc
		hr = cd
		hs = ce
		ht = cf
		hu = cg
		hv = ch
		hw = ci
		hx = d
		goto bF
	}
	cj = E + 12
	ck = N << 2
	goto bt
cQ:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	gw = a9 - (N<<2+15)&-16
	m.G0 = gw
	gJ = ba
	gK = b9
	Z = gw
	goto bw
bu:
	bb = 0
	lC = m.G1
	if lC == 2 {
		goto cR
	}
	dP = cj
	bc = ck
	dQ = 1
	gx = bb
	gy = bb
	cl = bb
	cm = bb
cS:
	lO = m.G1
	if lO == 2 {
		goto cT
	}
	cn = bb
cU:
	lV = m.G1
	if lV == 0 {
		goto cV
	}
	co = gx
	cp = gy
cW:
	lX = m.G1
	if lX == 0 {
		goto cX
	}
	cq = dP
cY:
	lZ = m.G1
	gA = 0
	if base.B2i32(lZ == gA)|base.B2i32(cn == gA) != 0 {
		goto cZ
	}
c0:
	l4 = m.G1
	if l4 == 0 {
		goto c1
	}
	bd = cq
c2:
	l5 = m.G1
	if l5 == 0 {
		goto c3
	}
	cr = co
c4:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(cn == 1) != 0 {
		goto c5
	}
	ao = cr
c6:
	l9 = m.G1
	if l9 == 0 {
		goto c7
	}
	dR = cl
	dS = cm
c8:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(cn == 2) != 0 {
		goto c9
	}
	dT = bd
da:
	me = m.G1
	if me == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	mo = m.G1
	if mo == 1 {
		f = az
		g = cj
		h = ck
		i = ca
		j = a9
		k = cb
		l = cc
		n = cd
		o = ce
		p = N
		q = cf
		r = cg
		s = ch
		t = ci
		u = d
		v = 16
		goto a
	}
	gI = gH
	goto bv
cR:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 28
	lG = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(lG)))
	lH = *(*int32)(unsafe.Add(a, uint32(an)))
	lI = *(*int32)(unsafe.Add(a, uint32(an)+8))
	lJ = *(*int32)(unsafe.Add(a, uint32(an)+12))
	lK = *(*int32)(unsafe.Add(a, uint32(an)+16))
	lL = *(*int32)(unsafe.Add(a, uint32(an)+20))
	lM = *(*int32)(unsafe.Add(a, uint32(an)+24))
	lN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dP = lH
	bc = lN
	dQ = lI
	gx = lJ
	gy = lK
	cl = lL
	cm = lM
	goto cS
h:
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = dY
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	mk = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = dU
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = dW
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = dX
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 28
	gH = 0
	goto s
cT:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 4
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	cn = lU
	goto cU
cV:
	lW = m.G0
	gz = lW - 16
	m.G0 = gz
	co = base.B2i32(0 <= bc)
	cp = gz
	goto cW
cX:
	if co != 0 {
		bd = dP
		goto c2
	}
	lY = *(*int32)(unsafe.Add(a, _consts[17]))
	cq = lY
	goto cY
cZ:
	gB = 0
	m.StepsLeft = b - 1
	Fn5082(m, cq, 25357164, gB)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == 1 {
		dU = cq
		dV = co
		dW = cl
		dX = cm
		dY = gB
		goto h
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	m.StepsLeft = b - 1
	gC = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = gC
	cr = gC
	goto c4
c5:
	gD = 0
	m.StepsLeft = b - 1
	l7 = Fn5644(m, cr, gD, 32794, 1610612736, gD, 16)
	a = m.M
	b = m.StepsLeft
	gE = 1
	l8 = m.G1
	if l8 == gE {
		dU = bd
		dV = cr
		dW = cl
		dX = cm
		dY = gE
		goto h
	}
	ao = l7
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn5654(m, ao)
	a = m.M
	b = m.StepsLeft
	gF = ao + 12
	ma = 0
	*(*uint8)(unsafe.Add(a, uint32(gF))) = uint8(ma)
	gG = ao + 4
	*(*int64)(unsafe.Add(a, uint32(gG))) = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = ao
	dR = gF
	dS = gG
	goto c8
c9:
	m.StepsLeft = b - 1
	mc = Fn5821(m, bc)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		dU = bd
		dV = ao
		dW = dR
		dX = dS
		dY = 2
		goto h
	}
	dT = mc
	goto da
db:
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = bc
	*(*int32)(unsafe.Add(a, uint32(dS))) = dT
	*(*uint8)(unsafe.Add(a, uint32(dR))) = uint8(dQ)
	m.G0 = cp + 16
	gH = dT
	goto s
bx:
	gL = 0
	gM = gL
	cs = Z + 4
	be = A + 12
	ct = base.B2i32(az <= gL)
	cu = A + 20
	goto by
bA:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if d3&8192 == 0 {
		goto dc
	}
	if O < int32(uint32(d3)>>15)&127 {
		d6 = be
		goto t
	}
dd:
	mt = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if mt == 0 {
		cE = Z
		goto g
	}
	d4 = E + 12
	mu = *(*int32)(unsafe.Add(a, uint32(d4)))
	if mu == 0 {
		goto u
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(d4))) = gQ
	if d5 == gQ {
		goto u
	}
	mv = *(*int32)(unsafe.Add(a, uint32(d5+8)))
	gR = d5 + 4
	mw = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int64)(unsafe.Add(a, uint32(gR))) = 0
	m.StepsLeft = b - 1
	Fn5846(m, mw, mv)
	a = m.M
	b = m.StepsLeft
u:
	cE = Z
	goto g
t:
	d7 = O << 2
	mx = *(*int32)(unsafe.Add(a, uint32(d7+d6)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = mx
	if ct == 0 {
		goto de
	}
	g0 = d6
	g1 = dZ
	g2 = d3
	g3 = d0
	g4 = d1
	g5 = d2
df:
	cv = g0
	cw = g1
	cx = g2
	cy = g3
	cz = g4
	cA = g5
	cB = d7
	goto bB
dc:
	mr = *(*int32)(unsafe.Add(a, uint32(be)))
	if mr <= O {
		goto dd
	}
	ms = *(*int32)(unsafe.Add(a, uint32(cu)))
	d6 = ms
	goto t
de:
	d8 = as
	d9 = cs
	gS = az
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d8)))
	gT = *(*int32)(unsafe.Add(a, uint32(bf)))
	if gT&8192 == 0 {
		goto dh
	}
	gU = 2
	bg = int32(uint32(gT)>>15) & 127
	if bg == 0 {
		aq = gU
		aB = bg
		goto b
	}
	if uint32(bg) <= uint32(O) {
		aq = gU
		aB = bg
		goto b
	}
	gV = bg
	gW = bf + 12
di:
	mz = *(*int32)(unsafe.Add(a, uint32(gW+d7)))
	aq = mz
	aB = gV
b:
	*(*int32)(unsafe.Add(a, uint32(d9))) = aq
	gX = 4
	gY = d8 + gX
	gZ = d9 + gX
	eb = gS - 1
	if eb != 0 {
		d8 = gY
		d9 = gZ
		gS = eb
		goto dg
	}
	g0 = gY
	g1 = aq
	g2 = gZ
	g3 = bf
	g4 = aB
	g5 = eb
	goto df
dh:
	ea = 2
	aA = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	if aA == 0 {
		aq = ea
		aB = aA
		goto b
	}
	if O < 0 {
		aq = ea
		aB = aA
		goto b
	}
	if aA <= O {
		aq = ea
		aB = aA
		goto b
	}
	my = *(*int32)(unsafe.Add(a, uint32(bf+20)))
	gV = aA
	gW = my
	goto di
bC:
	ar = 0
	mB = m.G1
	if mB == 2 {
		goto dj
	}
	ec = N
	ed = Z
	g6 = ar
	g7 = ar
	g8 = ar
dk:
	mL = m.G1
	if mL == 2 {
		goto dl
	}
	ee = ar
dm:
	mS = m.G1
	if mS == 0 {
		goto dn
	}
	hd = ar
	aC = g6
	eh = g7
	ei = ar
	ej = g8
	he = ar
do:
	mV = m.G1
	if mV == 0 {
		goto dp
	}
	en = aC
dq:
	mX = m.G1
	hh = 0
	if base.B2i32(mX == hh)|base.B2i32(ee == hh) != 0 {
		goto dr
	}
ds:
	mZ = m.G1
	if mZ == 0 {
		goto dt
	}
	eo = en
du:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(ee == 1) != 0 {
		goto dv
	}
dw:
	m3 = m.G1
	if m3 == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	nd = m.G1
	if nd == 1 {
		f = az
		g = cv
		h = cw
		i = cx
		j = O
		k = Z
		l = cy
		n = cz
		o = cA
		p = N
		q = cs
		r = be
		s = ct
		t = cB
		u = cu
		v = 17
		goto a
	}
	goto bD
dj:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 20
	mF = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(mF)))
	mG = *(*int32)(unsafe.Add(a, uint32(bh)))
	mH = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	mK = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	ec = mG
	ed = mH
	g6 = mI
	g7 = mK
	g8 = mJ
	goto dk
w:
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = hl
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 4
	m9 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ec
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = hk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = ej
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = eh
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + 20
	goto v
dl:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 4
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	ee = mR
	goto dm
dn:
	mT = m.G0
	g9 = 16
	ef = mT - g9
	m.G0 = ef
	eg = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(ef)+12)) = eg
	mU = *(*int32)(unsafe.Add(a, uint32(eg+8)))
	ha = *(*int32)(unsafe.Add(a, uint32(mU+g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = hb & 2147418113
	hd = base.B2i32(hc == 858980353)
	aC = ha
	eh = eg
	ei = hc
	ej = ef
	he = hb
	goto do
dp:
	if hd != 0 {
		bi = aC
		goto f
	}
	if ei == 1145307137 {
		bi = aC
		goto f
	}
	if he&2 == 0 {
		goto dy
	}
	cC = aC
	el = ei
dz:
	if el == 858980353 {
		bi = cC
		goto f
	}
	if el == 1145307137 {
		bi = cC
		goto f
	}
	em = *(*int32)(unsafe.Add(a, uint32(cC-4)))
	if em != 0 {
		eo = em
		goto du
	}
	bi = em
f:
	en = bi
	goto dq
dy:
	hf = aC
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mW = *(*int32)(unsafe.Add(a, uint32(hf-4)))
	ek = mW & -4
	hg = *(*int32)(unsafe.Add(a, uint32(ek)))
	if hg&2 == 0 {
		hf = ek
		goto dA
	}
	cC = ek
	el = hg & 2147418113
	goto dz
dr:
	hi = 0
	m.StepsLeft = b - 1
	Fn10869(m, 25235422, 2, hi)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		hk = en
		hl = hi
		goto w
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	bj = 0
	m.StepsLeft = b - 1
	m1 = Fn11080(m, eh, eo, ec, ed, bj, bj, bj, bj, bj)
	a = m.M
	b = m.StepsLeft
	hj = 1
	m2 = m.G1
	if m2 == hj {
		hk = eo
		hl = hj
		goto w
	}
	goto dw
dx:
	m.G0 = ej + 16
	goto v
bE:
	gN = cv
	dZ = cw
	gO = cx
	O = O + 1
	d0 = cy
	d1 = cz
	d2 = cA
	gP = cB
	goto bz
bG:
	hy = 0
	ng = m.G1
	if ng == 2 {
		goto dB
	}
	eq = N
	hA = hy
dC:
	nn = m.G1
	if nn == 2 {
		goto dD
	}
	hB = hy
dE:
	nu = m.G1
	if nu == 0 {
		goto dF
	}
	er = eq
	es = hA
dG:
	nx = m.G1
	hC = 0
	if base.B2i32(nx == hC)|base.B2i32(hB == hC) != 0 {
		goto dH
	}
dI:
	nz = m.G1
	if nz == 0 {
		goto dJ
	}
dK:
	nJ = m.G1
	if nJ == 1 {
		f = az
		g = hm
		h = hn
		i = ho
		j = hp
		k = ep
		l = hq
		n = hr
		o = hs
		p = N
		q = ht
		r = hu
		s = hv
		t = hw
		u = hx
		v = 18
		goto a
	}
	goto bH
dB:
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj - 8
	nk = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(nk)))
	nl = *(*int32)(unsafe.Add(a, uint32(hz)))
	nm = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	eq = nl
	hA = nm
	goto dC
dL:
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = 0
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 4
	nF = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = er
	*(*int32)(unsafe.Add(a, uint32(hD)+4)) = es
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 8
	goto dK
dD:
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq - 4
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	hB = nt
	goto dE
dF:
	nv = m.G0
	cD = nv - 16
	m.G0 = cD
	*(*int32)(unsafe.Add(a, uint32(cD))) = eq
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = 4
	nw = *(*int32)(unsafe.Add(a, _consts[17]))
	er = nw
	es = cD
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn5082(m, er, 25350337, es)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		goto dL
	}
	goto dI
dJ:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	hE = cE
	goto bK
bM:
	m.G0 = E + 16
	m.StepsLeft = b
	return hF
}
func Fn5351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, h7, h8, h9, ia, ib, z, ic, id, ie, ig, ih, ii, ij, ik, d int32
	var f, cc, e, et, cd, aX, ah, il, im, in, io, ip, iq, ir, g, is int32
	var it, aY, aZ, c, iu, eu, Q, iv, iw, ix, iy, iz, ai, iA, iB, iC int32
	var iD, iE, R, ev, ew, ex, ey, iF, iG, iH, iI, iJ, iK, iL, ez, iM int32
	var iN, ce, a0, iO, iP, eA, eB, cf, cg, aj, ch, eC, iQ, a1, iR, iS int32
	var eD, eE, a2, a3, iT, eF, iU, eG, iV, iW, eH, iX, iY, iZ, ci, eI int32
	var i0, i1, eJ, ak, i2, i3, i4, i5, i6, i7, i8, al, i9, ja, jb, eK int32
	var jc, am, jd, cj, je, eL, jf, jg, jh, a4, eM, ji, eN, ck, eO, jj int32
	var eP, jk, cl, cm, S, u, r, jl, jm, eQ, jn, T, jo, jp, eR, jq int32
	var jr, js, jt, ju, eS, jv, jw, a5, eT, jx, jy, cn, jz, jA, jB, jC int32
	var jD, jE, jF, jG, eU, jH, jI, eV, jJ, jK, jL, jM, jN, jO, jP, eW int32
	var jQ, jR, jS, eX, jT, co, jU, a6, jV, jW, a7, jX, an, jY, jZ, j0 int32
	var j1, j2, a8, j3, j4, j5, j6, ao, eY, eZ, e0, j7, j8, j9, ka, kb int32
	var kc, kd, e1, ke, kf, e2, e3, e4, e5, kg, e6, e7, e8, kh, ki, kj int32
	var cp, e9, cq, cr, cs, fa, fb, ct, kk, fc, kl, km, kn, ko, kp, kq int32
	var kr, ks, a9, kt, ku, kv, fd, kw, fe, kx, ky, ff, kz, fg, fh, fi int32
	var kA, ap, kB, ba, cu, kC, kD, kE, v, kF, cv, kG, kH, fj, bb, bc int32
	var kI, bd, fk, kJ, cw, kK, be, cx, kL, kM, kN, cy, kO, fl, cz, kP int32
	var fm, fn, fo, cA, kQ, fp, kR, aq, kS, kT, kU, bf, I, kV, kW, kX int32
	var kY, kZ, k0, cB, k1, k2, k3, bg, cC, bh, k4, k5, k6, k7, k8, k9 int32
	var la, cD, lb, fq, lc, ld, le, fr, lf, lg, fs, lh, li, lj, lk, ll int32
	var lm, cE, ln, lo, lp, ft, lq, fu, lr, ls, bi, lt, cF, lu, lv, lw int32
	var lx, ly, cG, lz, lA, lB, A, cH, fv, lC, lD, lE, lF, lG, lH, lI int32
	var cI, lJ, fw, cJ, U, lK, lL, lM, fx, fy, lN, fz, lO, lP, cK, lQ int32
	var cL, lR, lS, fA, lT, fB, bj, lU, fC, fD, lV, lW, lX, lY, lZ, l4 int32
	var cM, l5, l6, l7, fE, l8, bk, l9, ma, bl, mb, fF, mc, md, me, mf int32
	var mg, cN, mh, mi, mj, bm, cO, bn, mk, ml, mm, mn, mo, mp, mq, cP int32
	var mr, fG, ms, mt, mu, fH, mv, mw, fI, mx, my, mz, mA, mB, mC, cQ int32
	var mD, mE, mF, fJ, mG, fK, B, w, x, mH, mI, ar, fL, mJ, mK, mL int32
	var mM, mN, mO, mP, mQ, bo, mR, mS, mT, mU, mV, mW, mX, mY, fM, as int32
	var mZ, m0, fN, m1, m2, m3, m4, m5, m6, fO, m7, m8, m9, na, nb, fP int32
	var nc, V, nd, ne, bp, nf, ng, nh, ni, nj, nk, cR, nl, nm, nn, bq int32
	var cS, br, no, np, nq, nr, ns, nt, nu, cT, nv, fQ, nw, nx, ny, fR int32
	var nz, nA, fS, nB, nC, nD, nE, nF, nG, cU, nH, nI, nJ, fT, nK, fU int32
	var nL, nM, bs, nN, nO, fV, fW, nP, fX, fY, nQ, fZ, cV, bt, bu, bv int32
	var nR, nS, bw, nT, cW, nU, f0, cX, cY, f1, nV, at, nW, nX, bx, nY int32
	var f2, cZ, f3, f4, q, c0, by, au, J, nZ, n0, f5, f6, n1, f7, f8 int32
	var f9, ga, n2, c1, n3, bz, bA, n4, c2, n5, W, av, bB, n6, n7, n8 int32
	var bC, n9, gb, gc, gd, ge, c3, oa, ob, gf, gg, oc, gh, c4, c5, bD int32
	var aw, X, od, oe, of, K, og, oh, gi, oi, oj, ok, ol, om, gj, on int32
	var oo, bE, gk, op, oq, c6, or, os, ot, ou, ov, ow, ox, oy, gl, oz int32
	var oA, gm, oB, oC, oD, oE, oF, oG, oH, gn, oI, oJ, oK, gp, oL, bF int32
	var oM, gq, gr, oN, bG, bH, c7, oO, c8, oP, oQ, oR, oS, oT, c9, oU int32
	var oV, oW, y, gs, da, oX, oY, oZ, o0, o1, o2, o3, db, o4, o5, gt int32
	var gu, o6, dc, dd, o7, gv, de, o8, o9, L, pa, df, pb, pc, pd, pe int32
	var gw, pf, gx, gy, pg, gz, gA, gB, ph, pi, pj, pk, pl, pm, dg, pn int32
	var po, pp, dh, pq, s, pr, ps, pt, gC, ax, gD, ay, bI, pu, gE, di int32
	var pv, gF, gG, t, az, C, pw, gH, gI, dj, bJ, px, bK, py, pz, pA int32
	var pB, pC, aA, pD, pE, pF, pG, pH, dk, bL, gJ, dl, gK, pI, pJ, pK int32
	var pL, pM, pN, pO, dm, pP, gL, dn, do, dp, pQ, gM, pR, pS, Y, pT int32
	var gN, pU, pV, gO, dq, pW, gP, pX, pY, gQ, gR, gS, pZ, p0, p1, p2 int32
	var p3, p4, aB, p5, p6, p7, gT, p8, dr, p9, Z, ds, qa, aa, qb, bM int32
	var qc, bN, qd, qe, qf, qg, qh, aC, qi, qj, qk, ql, qm, dt, bO, gU int32
	var du, gV, qn, qo, qp, qq, qr, qs, qt, dv, qu, gW, dw, dx, dy, qv int32
	var gX, qw, qx, ab, qy, gY, qz, qA, gZ, dz, qB, g0, qC, qD, g1, g2 int32
	var g3, qE, qF, qG, qH, qI, qJ, aD, qK, qL, qM, g4, qN, dA, qO, g5 int32
	var qP, bP, qQ, bQ, qR, qS, qT, qU, qV, aE, qW, qX, qY, qZ, q0, dB int32
	var bR, g6, dC, g7, q1, q2, q3, q4, q5, q6, q7, dD, q8, g8, dE, dF int32
	var dG, q9, g9, ra, rb, ac, rc, ha, rd, re, hb, dH, rf, hc, rg, rh int32
	var hd, he, hf, ri, rj, rk, rl, rm, rn, aF, ro, rp, rq, hg, rr, hh int32
	var aG, aH, rs, aI, rt, ru, rv, rw, rx, aJ, ry, rz, rA, rB, rC, D int32
	var dI, hi, dJ, dK, rD, rE, rF, rG, rH, rI, rJ, bS, rK, rL, dL, N int32
	var rM, hj, rN, rO, bT, rP, hk, dM, bU, rQ, rR, hl, rS, hm, rT, rU int32
	var rV, hn, rW, bV, bW, aK, rX, dN, rY, rZ, dO, r0, dP, dQ, ho, r1 int32
	var r2, dR, dS, r3, hp, r4, r5, r6, dT, dU, dV, dW, dX, r7, r8, r9 int32
	var sa, sb, sc, aL, sd, se, sf, sg, sh, si, aM, sj, dY, sk, hq, dZ int32
	var d0, hr, sl, aN, sm, sn, bX, so, hs, E, aO, aP, ad, sp, sq, bY int32
	var sr, aQ, ss, st, su, sv, sw, bZ, sx, sy, sz, sA, aR, ht, hu, hv int32
	var sB, sC, sD, sE, sF, sG, sH, hw, sI, sJ, hx, hy, hz, hA, sK, hB int32
	var hC, hD, sL, sM, sN, d1, hE, d2, d3, d4, hF, hG, d5, sO, hH, sP int32
	var sQ, sR, sS, sT, sU, sV, sW, b0, sX, sY, sZ, hI, s0, aS, s1, s2 int32
	var s3, d6, s4, hJ, d7, d8, hK, s5, aT, s6, s7, b1, s8, b2, s9, ta int32
	var tb, hL, hM, hN, aU, F, G, O, P, tc, hO, hP, hQ, td, b3, aV int32
	var d9, te, tf, b4, tg, ea, th, hR, hS, b5, b6, eb, ec, ed, ti, tj int32
	var ee, ef, eg, eh, ei, tk, ae, b7, aW, b8, b9, ca, cb, tl, hT, hU int32
	var tm, tn, to, tp, tq, tr, ts, tt, tu, ej, tv, tw, tx, ty, tz, tA int32
	var tB, hV, tC, hW, tD, ek, tE, hX, hY, tF, tG, tH, tI, tJ, tK, tL int32
	var hZ, tM, tN, tO, tP, tQ, tR, tS, af, el, em, en, eo, ep, eq, tT int32
	var tU, tV, h0, h1, tW, tX, tY, tZ, t0, t1, t2, t3, t4, er, t5, t6 int32
	var t7, t8, t9, ua, ub, h2, uc, h3, ud, es, ue, h4, h5, uf, ug, uh int32
	var ui, uj, uk, ul, h6, um, un, uo, up, uq, ur, us, h, i, j, k int32
	var l, n, o, p, ut, uu, uv, uw, ux, uy, H, uz, uA, uB int32
	_, _, _, _ = le, mu, ny, r4
	ag = 0
	h7 = m.G1
	if h7 == 2 {
		goto Z
	}
	d = l0
	f = l1
	cc = l2
	e = l3
	et = ag
	cd = ag
	aX = ag
	ah = ag
aa:
	il = m.G1
	if il == 2 {
		goto ab
	}
	g = ag
ac:
	is = m.G1
	if is == 0 {
		goto ad
	}
	aZ = cc
	c = et
ae:
	iu = m.G1
	eu = 0
	if base.B2i32(iu == eu)|base.B2i32(g == eu) != 0 {
		goto af
	}
	am = aZ
ag:
	jd = m.G1
	if jd == 0 {
		goto ah
	}
	cj = cd
ai:
	je = m.G1
	if je == 0 {
		goto aj
	}
	cm = am
	S = cj
	u = aX
	r = ah
ak:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(g == 1) != 0 {
		goto al
	}
	T = cm
am:
	jo = m.G1
	if jo == 0 {
		goto an
	}
ao:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(g == 2) != 0 {
		goto ap
	}
	co = T
aq:
	jU = m.G1
	if jU != 0 {
		goto ar
	}
	a6 = base.B2i32(co == 0)
as:
	jV = m.G1
	if jV == 0 {
		goto at
	}
	a7 = a6
au:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(g == 3) != 0 {
		goto av
	}
	fe = a7
aw:
	kx = m.G1
	if kx == 0 {
		goto ax
	}
	ff = fe
ay:
	kz = m.G1
	if kz == 0 {
		goto az
	}
	ba = ff
	cu = S
aA:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(g == 4) != 0 {
		goto aB
	}
	v = ba
aC:
	kF = m.G1
	if kF != 0 {
		goto aD
	}
	cv = base.B2i32(e == 10)
aE:
	kG = m.G1
	if kG == 0 {
		goto aF
	}
	bb = cv
	bc = u
aG:
	kI = m.G1
	if kI == 0 {
		goto aH
	}
	be = bb
	cx = bc
aI:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(g == 5) != 0 {
		goto aJ
	}
	cy = be
aK:
	kO = m.G1
	if kO == 0 {
		goto aL
	}
aM:
	fl = cy
	cz = cx
aN:
	kP = m.G1
	if kP == 0 {
		goto aO
	}
	fn = fl
aP:
	fo = fn
	cA = cz
aQ:
	kQ = m.G1
	if kQ == 0 {
		goto aR
	}
	bf = fo
	I = cA
aS:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(g == 6) != 0 {
		goto aT
	}
	fu = bf
aU:
	lr = m.G1
	if lr == 0 {
		goto aV
	}
	bi = fu
aW:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(g == 7) != 0 {
		goto aX
	}
	bk = bi
aY:
	l9 = m.G1
	if l9 == 0 {
		goto aZ
	}
	bl = bk
a0:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(g == 8) != 0 {
		goto a1
	}
	fK = e
a2:
	B = fK
	w = bl
	x = I
b:
	mH = m.G1
	mI = m.G1
	if mI != 0 {
		goto a3
	}
	ar = base.B2i32(v != 2)
a4:
	if ar != 0 {
		goto a5
	}
	fL = 1
a6:
	if fL != 0 {
		goto a7
	}
	fV = ar
	fW = B
a8:
	nP = m.G1
	if nP != 0 {
		goto a9
	}
	fX = d + 84
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	if fY&1 != 0 {
		goto ba
	}
bb:
	fZ = d
bc:
	cV = fW
	bt = w
	bu = x
	bv = fZ
q:
	nR = m.G1
	if nR == 0 {
		goto bd
	}
	f3 = bv
	f4 = cV
be:
	q = f3
	c0 = f4
	by = bt
	au = bu
	J = r
r:
	nZ = m.G1
	if nZ == 0 {
		goto bf
	}
	bz = c0
	bA = by
bg:
	n4 = m.G1
	if n4 == 0 {
		goto bh
	}
	W = bz
	av = bA
	bB = au
bi:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(g == 12) != 0 {
		goto bj
	}
	bC = bB
bk:
	n9 = m.G1
	if n9 == 0 {
		goto bl
	}
	c5 = W
	bD = av
	aw = bC
	X = J
bm:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(g == 13) != 0 {
		goto bn
	}
	K = c5
bo:
	og = m.G1
	if og == 0 {
		goto bp
	}
bq:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(g == 14) != 0 {
		goto br
	}
	bF = bD
bs:
	oM = m.G1
	if oM == 0 {
		goto bt
	}
	bG = K
	bH = bF
	c7 = aw
bu:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(g == 15) != 0 {
		goto bv
	}
	s = bH
bw:
	pr = m.G1
	if pr == 0 {
		goto bx
	}
	t = bG
	az = c7
	C = X
by:
	pw = m.G1
	if pw == 0 {
		goto bz
	}
	dj = q
	bJ = az
bA:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(g == 16) != 0 {
		goto bB
	}
	dr = dj
bC:
	p9 = m.G1
	if p9 == 0 {
		aG = dr
		aH = bJ
		goto s
	}
	Z = dr
	ds = bJ
t:
	qa = m.G1
	if qa != 0 {
		goto bD
	}
	aa = base.B2i32(Z == 0)
bE:
	qb = m.G1
	if qb == 0 {
		goto bF
	}
	bM = Z
bG:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(g == 17) != 0 {
		goto bH
	}
	dA = bM
bI:
	qO = m.G1
	if qO == 0 {
		aG = dA
		aH = aa
		goto s
	}
	g5 = dA
bJ:
	qP = m.G1
	if qP == 0 {
		goto bK
	}
	bP = g5
bL:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(g == 18) != 0 {
		goto bM
	}
	hh = bP
bN:
	aG = hh
	aH = aa
s:
	rs = m.G1
	if base.B2i32(rs == 0)|base.B2i32(g == 19) != 0 {
		goto bO
	}
bP:
	sh = m.G1
	if sh == 0 {
		goto bQ
	}
	hs = aG
	E = t
	aO = s
	aP = aH
	ad = C
bR:
	sp = m.G1
	if sp == 0 {
		goto bS
	}
	bY = hs
bT:
	sr = m.G1
	if base.B2i32(sr == 0)|base.B2i32(g == 20) != 0 {
		goto bU
	}
	aS = bY
bV:
	s1 = m.G1
	if s1 == 0 {
		goto bW
	}
	hM = aS
	hN = E
bX:
	aU = hM
	F = hN
	G = aO
	O = aP
	P = ad
c:
	tc = m.G1
	if tc == 0 {
		goto bY
	}
	aV = f
	d9 = aU
bZ:
	te = m.G1
	if te == 0 {
		goto b0
	}
	b5 = d
	b6 = aV
	eb = d9
	ec = F
	ed = G
b1:
	ti = m.G1
	if base.B2i32(ti == 0)|base.B2i32(g == 21) != 0 {
		goto b2
	}
b3:
	ee = b5
	ef = b6
	eg = eb
	eh = ec
	ei = ed
u:
	tk = m.G1
	if tk == 0 {
		goto b4
	}
	ae = ee
	b7 = ef
	aW = eg
	b8 = eh
	b9 = ei
	ca = O
	cb = P
v:
	tl = m.G1
	if tl == 0 {
		goto b5
	}
b6:
	tn = m.G1
	if base.B2i32(tn == 0)|base.B2i32(g == 22) != 0 {
		goto b7
	}
b8:
	tS = m.G1
	if tS == 0 {
		goto b9
	}
	af = ae
	el = b7
	em = aW
	en = b8
	eo = b9
	ep = ca
	eq = cb
w:
	tT = m.G1
	if tT == 0 {
		goto ca
	}
cb:
	tX = m.G1
	if base.B2i32(tX == 0)|base.B2i32(g == 23) != 0 {
		goto cc
	}
cd:
	us = m.G1
	if us == 0 {
		goto ce
	}
	m.StepsLeft = b
	return
Z:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 32
	ib = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(z)))
	id = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ie = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ig = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ih = *(*int32)(unsafe.Add(a, uint32(z)+20))
	ii = *(*int32)(unsafe.Add(a, uint32(z)+24))
	ij = *(*int32)(unsafe.Add(a, uint32(z)+28))
	ik = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = ic
	f = ik
	cc = id
	e = ie
	et = ig
	cd = ih
	aX = ii
	ah = ij
	goto aa
a:
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(uu))) = p
	uv = m.G2
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = ux + 4
	uy = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(uy)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = o
	uz = m.G2
	uA = m.G2
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	*(*int32)(unsafe.Add(a, uint32(uz))) = uB + 32
	m.StepsLeft = b
	return
ab:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	g = ir
	goto ac
ad:
	it = m.G0
	aY = it - 112
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+64)) = cc
	aZ = aY + 60
	c = aY
	goto ae
af:
	Q = 0
	iv = m.G1
	if iv == 2 {
		goto cf
	}
	R = aZ
	ev = Q
	ew = Q
	ex = Q
	ey = Q
cg:
	iF = m.G1
	if iF == 2 {
		goto ch
	}
	ez = Q
ci:
	iM = m.G1
	if iM == 0 {
		goto cj
	}
	cf = ev
	cg = ew
	aj = ex
	ch = ey
	eC = Q
ck:
	iQ = m.G1
	if iQ == 0 {
		goto cl
	}
	a2 = cf
	a3 = cg
cm:
	iT = m.G1
	if a3 != 0 {
		goto cn
	}
	eF = 1
co:
	if eF != 0 {
		goto cp
	}
cq:
	iY = m.G1
	if iY == 0 {
		goto cr
	}
	eJ = aj
cs:
	ak = eJ
d:
	i2 = m.G1
	if i2 == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jc = m.G1
	if jc == 1 {
		h = d
		i = f
		j = aZ
		k = e
		l = cd
		n = aX
		o = ah
		p = 0
		goto a
	}
	am = eK
	goto ag
cf:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 20
	iz = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(ai)))
	iB = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	iC = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	iD = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	R = iA
	ev = iE
	ew = iD
	ex = iB
	ey = iC
	goto cg
cu:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = 0
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 4
	i8 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(al))) = R
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = ch
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 20
	eK = 0
	goto x
ch:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	ez = iL
	goto ci
cj:
	iN = m.G0
	ce = iN - 16
	m.G0 = ce
	a0 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = a0
	iO = *(*int32)(unsafe.Add(a, uint32(a0)))
	iP = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	eA = iO + iP<<2
	eB = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	cf = eB
	cg = eA
	aj = 0
	ch = ce
	eC = base.B2i32(uint32(eA) <= uint32(eB))
	goto ck
cl:
	if eC == 0 {
		goto cv
	}
cw:
	if R == 0 {
		ak = aj
		goto d
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = eE
	ak = eE
	goto d
cx:
	a2 = a1
	a3 = base.B2i32(R == 0)
	goto cm
cv:
	a1 = cf
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = *(*int32)(unsafe.Add(a, uint32(a1+16)))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	if iS&128 == 0 {
		goto cx
	}
	eD = a1 + 28
	if uint32(eD) < uint32(cg) {
		a1 = eD
		goto cy
	}
	goto cw
cn:
	eF = iT
	goto co
cp:
	iU = m.G1
	eG = 0
	if base.B2i32(iU == eG)|base.B2i32(ez == eG) != 0 {
		goto cz
	}
	eH = a3
cA:
	iX = m.G1
	if iX == 0 {
		goto cB
	}
cC:
	goto cq
cz:
	m.StepsLeft = b - 1
	iV = Fn11424(m, a2)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		goto cu
	}
	eH = iV
	goto cA
cB:
	*(*int32)(unsafe.Add(a, uint32(R))) = eH
	goto cC
cr:
	iZ = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	m.StepsLeft = b - 1
	ci = Fn7155(m, iZ)
	a = m.M
	b = m.StepsLeft
	if ci == 2 {
		ak = aj
		goto d
	}
	eI = ci + 16
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+1)))
	if i0&32 == 0 {
		ak = eI
		goto d
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = i1
	goto cs
ct:
	m.G0 = ch + 16
	eK = ak
	goto x
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = am
	cj = base.B2i32(am == 0)
	goto ai
aj:
	if cj == 0 {
		goto cD
	}
	jh = base.B2i32(e == 10)
	if e == 10 {
		q = 0
		c0 = e
		by = jh
		au = aX
		J = ah
		goto r
	}
y:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a4
	eM = 12
	ji = *(*int32)(unsafe.Add(a, uint32(d+eM)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ji
	eN = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ck = *(*int32)(unsafe.Add(a, uint32(eN+16)))
	eO = *(*int32)(unsafe.Add(a, uint32(ck+44)))
	jj = *(*int32)(unsafe.Add(a, uint32(eN+eM)))
	eP = base.B2i32(eO != jj)
	if eP == a4 {
		goto cE
	}
	cl = a4
cF:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cl
	cm = cl
	S = eP
	u = ck
	r = eO
	goto ak
cD:
	eL = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jf = base.B2i32(e != 10)
	if e != 10 {
		goto y
	}
	jg = base.B2i32(eL != 2)
	if eL != 2 {
		goto y
	}
	q = am
	c0 = e
	by = jg
	au = jf
	J = ah
	goto r
cE:
	jk = *(*int32)(unsafe.Add(a, uint32(ck+48)))
	cl = jk
	goto cF
al:
	m.StepsLeft = b - 1
	jm = Fn5821(m, 98328)
	a = m.M
	b = m.StepsLeft
	eQ = 1
	jn = m.G1
	if jn == eQ {
		h = d
		i = f
		j = cm
		k = e
		l = S
		n = u
		o = r
		p = eQ
		goto a
	}
	T = jm
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[58]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = T
	goto ao
ap:
	eR = 0
	jq = m.G1
	if jq == 2 {
		goto cG
	}
	a5 = T
	eT = eR
cH:
	jx = m.G0
	jy = m.G1
	if jy != 0 {
		goto cI
	}
	cn = jx
cJ:
	jz = m.G1
	jA = m.G1
	if jA == 2 {
		goto cK
	}
	eU = eR
cL:
	if base.B2i32(jz == 0)|base.B2i32(eU == 0) != 0 {
		goto cM
	}
	eV = a5
cN:
	jJ = m.G1
	if jJ == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	jT = m.G1
	if jT == 1 {
		h = d
		i = f
		j = T
		k = e
		l = S
		n = u
		o = r
		p = 2
		goto a
	}
	co = eX
	goto aq
cP:
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = 0
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 4
	jP = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = a5
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = cn
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 8
	eX = 0
	goto z
cG:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 8
	ju = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(ju)))
	jv = *(*int32)(unsafe.Add(a, uint32(eS)))
	jw = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	a5 = jv
	eT = jw
	goto cH
cI:
	cn = eT
	goto cJ
cK:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 4
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	eU = jG
	goto cL
cM:
	m.StepsLeft = b - 1
	jH = Fn12406(m, a5)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		goto cP
	}
	eV = jH
	goto cN
cO:
	m.G0 = cn
	eX = eV
	goto z
ar:
	a6 = co
	goto as
at:
	if a6 != 0 {
		ff = a6
		goto ay
	}
	jW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a7 = jW
	goto au
av:
	an = 0
	jY = m.G1
	if jY == 2 {
		goto cQ
	}
	ao = a7
	eY = an
	eZ = an
	e0 = an
cR:
	j7 = m.G1
	if j7 == 2 {
		goto cS
	}
	e1 = an
cT:
	ke = m.G1
	kf = m.G1
	if kf != 0 {
		goto cU
	}
	e2 = 12
	e3 = *(*int32)(unsafe.Add(a, uint32(ao+e2)))
	e4 = 16
	e5 = e3 + e4
	kg = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(e5))) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7+e4)))
	kh = *(*int32)(unsafe.Add(a, uint32(e8+44)))
	ki = *(*int32)(unsafe.Add(a, uint32(e7+e2)))
	if kh == ki {
		goto cV
	}
	cp = e6
cW:
	e9 = *(*int32)(unsafe.Add(a, uint32(e3+20)))
	cq = kg
	cr = e9
	cs = cp
	fa = base.B2i32(cp == e9)
cX:
	if fa != 0 {
		goto cY
	}
	fb = 1
cZ:
	ct = 0
	kk = m.G1
	if base.B2i32(kk == ct)|base.B2i32(e1 == ct) != 0 {
		goto c0
	}
	fc = ct
c1:
	if fc != 0 {
		goto c2
	}
c3:
	km = m.G1
	if km == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	kw = m.G1
	if kw == 1 {
		h = d
		i = f
		j = a7
		k = e
		l = S
		n = u
		o = r
		p = 3
		goto a
	}
	fe = fd
	goto aw
cQ:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 16
	j2 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	j4 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	j6 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ao = j3
	eY = j6
	eZ = j4
	e0 = j5
	goto cR
c5:
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = 0
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 4
	ks = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ao
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cq
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv + 16
	fd = 0
	goto A
cS:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 4
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	e1 = kd
	goto cT
cU:
	cq = eY
	cr = eZ
	cs = e0
	fa = an
	goto cX
cV:
	kj = *(*int32)(unsafe.Add(a, uint32(e8+48)))
	cp = kj
	goto cW
cY:
	fb = ke
	goto cZ
c0:
	fc = fb
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn11492(m, ao, cr, cs)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		goto c5
	}
	goto c3
c4:
	fd = cq
	goto A
ax:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cV = e
	bt = S
	bu = u
	bv = ky
	goto q
az:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c + 68
	fg = 1
	fh = d + 84
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if fi&fg == 0 {
		goto c6
	}
	ap = fg
c7:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ap
	if ap != 0 {
		cV = e
		bt = ap
		bu = u
		bv = d
		goto q
	}
	kB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ba = kB
	cu = ap
	goto aA
c6:
	kA = fi | 1
	*(*uint8)(unsafe.Add(a, uint32(fh))) = uint8(kA)
	ap = 0
	goto c7
aB:
	m.StepsLeft = b - 1
	kD = Fn5133(m, ba)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		h = d
		i = f
		j = ba
		k = e
		l = cu
		n = u
		o = r
		p = 4
		goto a
	}
	v = kD
	goto aC
aD:
	cv = cu
	goto aE
aF:
	if cv == 0 {
		goto c8
	}
c9:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bb = fj
	bc = base.B2i32(fj == 0)
	goto aG
c8:
	kH = base.B2i32(v == 2)
	if v == 2 {
		fo = kH
		cA = u
		goto aQ
	}
	goto c9
aH:
	if bc != 0 {
		cw = bc
		goto B
	}
	bd = bb & 3
	if bd != 0 {
		cw = bd
		goto B
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1)))
	kJ = base.B2i32(fk&8 == 0)
	if fk&8 == 0 {
		fl = kJ
		cz = bd
		goto aN
	}
	cw = bd
B:
	kK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	be = kK
	cx = cw
	goto aI
aJ:
	m.StepsLeft = b - 1
	kM = Fn7636(m, be)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		h = d
		i = f
		j = v
		k = e
		l = be
		n = cx
		o = r
		p = 5
		goto a
	}
	cy = kM
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cy
	goto aM
aO:
	fm = base.B2i32(e == 10)
	if e == 10 {
		B = e
		w = fm
		x = cz
		goto b
	}
	fn = fm
	goto aP
aR:
	if e == 0 {
		goto C
	}
	if e&3 != 0 {
		goto C
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)))
	kR = base.B2i32(fp&31 == 26)
	if fp&31 == 26 {
		B = e
		w = kR
		x = cA
		goto b
	}
C:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kS = base.B2i32(e == 2)
	if e == 2 {
		B = e
		w = aq
		x = kS
		goto b
	}
	kT = base.B2i32(e == aq)
	if e == aq {
		B = e
		w = aq
		x = kT
		goto b
	}
	kU = *(*int32)(unsafe.Add(a, _consts[59]))
	bf = aq
	I = kU
	goto aS
aT:
	kW = m.G1
	if kW == 2 {
		goto da
	}
	bg = bf
	cC = I
	bh = e
db:
	k4 = m.G1
	if k4 == 2 {
		goto dc
	}
	cD = 0
dd:
	lb = m.G1
	fq = 0
	if base.B2i32(lb == fq)|base.B2i32(cD == fq) != 0 {
		goto de
	}
df:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(cD == 1) != 0 {
		goto dg
	}
dh:
	lg = m.G1
	if lg == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	lq = m.G1
	if lq == 1 {
		h = d
		i = f
		j = v
		k = e
		l = bf
		n = I
		o = r
		p = 6
		goto a
	}
	fu = ft
	goto aU
da:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 12
	k0 = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(cB)))
	k2 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	bg = k1
	cC = k2
	bh = k3
	goto db
E:
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(li))) = fs
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 4
	lm = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = bg
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = bh
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 12
	ft = 0
	goto D
dc:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 4
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	cD = la
	goto dd
de:
	m.StepsLeft = b - 1
	Fn10706(m, bg)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		fs = 0
		goto E
	}
	goto df
dg:
	m.StepsLeft = b - 1
	le = Fn10710(m, bg, cC, bh)
	a = m.M
	b = m.StepsLeft
	fr = 1
	lf = m.G1
	if lf == fr {
		fs = fr
		goto E
	}
	goto dh
di:
	ft = bh
	goto D
aV:
	ls = *(*int32)(unsafe.Add(a, _consts[59]))
	bi = ls
	goto aW
aX:
	cF = 0
	lu = m.G1
	if lu == 2 {
		goto dj
	}
	A = e
	cH = bi
	fv = cF
dk:
	lC = m.G1
	if lC == 2 {
		goto dl
	}
	cI = cF
dm:
	lJ = m.G1
	if lJ == 0 {
		goto dn
	}
	cJ = cF
	U = fv
do:
	lK = m.G1
	lL = m.G1
	if lL != 0 {
		goto dp
	}
	if cJ != 0 {
		bj = U
		goto i
	}
	if A&3 != 0 {
		bj = U
		goto i
	}
	lM = *(*int32)(unsafe.Add(a, uint32(A)))
	fx = base.B2i32(lM&30 != 2)
dq:
	if fx != 0 {
		goto dr
	}
	fy = 1
ds:
	if fy != 0 {
		goto dt
	}
	cL = A
du:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(cI == 1) != 0 {
		goto dv
	}
	fB = U
dw:
	bj = fB
i:
	lU = m.G1
	if lU == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	l8 = m.G1
	if l8 == 1 {
		h = d
		i = f
		j = v
		k = e
		l = bi
		n = I
		o = r
		p = 7
		goto a
	}
	bk = fE
	goto aY
dj:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 12
	ly = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(ly)))
	lz = *(*int32)(unsafe.Add(a, uint32(cG)))
	lA = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	A = lz
	cH = lA
	fv = lB
	goto dk
G:
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = fD
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 4
	l4 = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = fC
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = U
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 + 12
	fE = 0
	goto F
dl:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	cI = lI
	goto dm
dn:
	fw = 0
	cJ = base.B2i32(A == fw)
	U = fw
	goto do
dp:
	fx = cJ
	goto dq
dr:
	fy = lK
	goto ds
dt:
	lN = m.G1
	fz = 0
	if base.B2i32(lN == fz)|base.B2i32(cI == fz) != 0 {
		goto dy
	}
	cK = A
dz:
	lQ = m.G1
	if lQ|cK == 0 {
		bj = U
		goto i
	}
	cL = cK
	goto du
dy:
	m.StepsLeft = b - 1
	lO = Fn10677(m, A)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		fC = A
		fD = 0
		goto G
	}
	cK = lO
	goto dz
dv:
	m.StepsLeft = b - 1
	lS = Fn10722(m, cL, cH)
	a = m.M
	b = m.StepsLeft
	fA = 1
	lT = m.G1
	if lT == fA {
		fC = cL
		fD = fA
		goto G
	}
	fB = lS
	goto dw
dx:
	fE = bj
	goto F
aZ:
	if bk != 0 {
		B = e
		w = bk
		x = I
		goto b
	}
	ma = *(*int32)(unsafe.Add(a, _consts[59]))
	bl = ma
	goto a0
a1:
	fF = 2
	mc = m.G1
	if mc == fF {
		goto dA
	}
	bm = e
	cO = bl
	bn = fF
dB:
	mk = m.G1
	if mk == 2 {
		goto dC
	}
	cP = 0
dD:
	mr = m.G1
	fG = 0
	if base.B2i32(mr == fG)|base.B2i32(cP == fG) != 0 {
		goto dE
	}
dF:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(cP == 1) != 0 {
		goto dG
	}
dH:
	mw = m.G1
	if mw == 0 {
		goto dI
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	mG = m.G1
	if mG == 1 {
		h = d
		i = f
		j = v
		k = e
		l = bl
		n = I
		o = r
		p = 8
		goto a
	}
	fK = fJ
	goto a2
dA:
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf - 12
	mg = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(mg)))
	mh = *(*int32)(unsafe.Add(a, uint32(cN)))
	mi = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	bm = mh
	cO = mi
	bn = mj
	goto dB
I:
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = fI
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 4
	mC = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bm
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = bn
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 12
	fJ = 0
	goto H
dC:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	cP = mq
	goto dD
dE:
	m.StepsLeft = b - 1
	Fn10706(m, bm)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		fI = 0
		goto I
	}
	goto dF
dG:
	m.StepsLeft = b - 1
	mu = Fn10710(m, bm, cO, bn)
	a = m.M
	b = m.StepsLeft
	fH = 1
	mv = m.G1
	if mv == fH {
		fI = fH
		goto I
	}
	goto dH
dI:
	fJ = bn
	goto H
a3:
	ar = v
	goto a4
a5:
	fL = mH
	goto a6
a7:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(g == 9) != 0 {
		goto dJ
	}
	V = ar
dK:
	nd = m.G1
	if nd == 0 {
		goto dL
	}
	bp = B
dM:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(g == 10) != 0 {
		goto dN
	}
	fU = bp
dO:
	nL = m.G1
	if nL == 0 {
		goto dP
	}
	bs = fU
dQ:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(g == 11) != 0 {
		goto dR
	}
dS:
	fV = V
	fW = bs
	goto a8
dJ:
	mK = m.G1
	if mK == 2 {
		goto dT
	}
	bo = d
dU:
	mR = m.G1
	mS = m.G1
	if mS == 2 {
		goto dV
	}
	fM = 0
dW:
	if base.B2i32(mR == 0)|base.B2i32(fM == 0) != 0 {
		goto dX
	}
	fN = bo
dY:
	m1 = m.G1
	if m1 == 0 {
		goto dZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	nc = m.G1
	if nc == 1 {
		h = d
		i = f
		j = ar
		k = B
		l = w
		n = x
		o = r
		p = 9
		goto a
	}
	V = fP
	goto dK
dT:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 4
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	bo = mQ
	goto dU
d0:
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = as
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	fO = 4
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + fO
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = bo
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + fO
	fP = 0
	goto J
dV:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 4
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	fM = mY
	goto dW
dX:
	as = 0
	m.StepsLeft = b - 1
	mZ = Fn11435(m, bo, as, -1, as, as, as)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		goto d0
	}
	fN = mZ
	goto dY
dZ:
	fP = fN
	goto J
dL:
	ne = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bp = ne
	goto dM
dN:
	ng = m.G1
	if ng == 2 {
		goto d1
	}
	bq = bp
	cS = 3553
	br = V
d2:
	no = m.G1
	if no == 2 {
		goto d3
	}
	cT = 0
d4:
	nv = m.G1
	fQ = 0
	if base.B2i32(nv == fQ)|base.B2i32(cT == fQ) != 0 {
		goto d5
	}
d6:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(cT == 1) != 0 {
		goto d7
	}
d8:
	nA = m.G1
	if nA == 0 {
		goto d9
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	nK = m.G1
	if nK == 1 {
		h = d
		i = f
		j = V
		k = bp
		l = w
		n = x
		o = r
		p = 10
		goto a
	}
	fU = fT
	goto dO
d1:
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj - 12
	nk = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(nk)))
	nl = *(*int32)(unsafe.Add(a, uint32(cR)))
	nm = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	bq = nl
	cS = nm
	br = nn
	goto d2
L:
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = fS
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF + 4
	nG = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = bq
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = br
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ + 12
	fT = 0
	goto K
d3:
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr - 4
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	cT = nu
	goto d4
d5:
	m.StepsLeft = b - 1
	Fn10706(m, bq)
	a = m.M
	b = m.StepsLeft
	nw = m.G1
	if nw == 1 {
		fS = 0
		goto L
	}
	goto d6
d7:
	m.StepsLeft = b - 1
	ny = Fn10710(m, bq, cS, br)
	a = m.M
	b = m.StepsLeft
	fR = 1
	nz = m.G1
	if nz == fR {
		fS = fR
		goto L
	}
	goto d8
d9:
	fT = br
	goto K
dP:
	nM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bs = nM
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn5286(m, bs, V)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		h = d
		i = f
		j = V
		k = bs
		l = w
		n = x
		o = r
		p = 11
		goto a
	}
	goto dS
a9:
	fZ = fV
	goto bc
ba:
	nQ = fY & 254
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(nQ)
	goto bb
bd:
	nS = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(bv+12))) = nS
	bw = *(*int32)(unsafe.Add(a, uint32(c)+76))
	nT = m.G0
	cW = nT - 16
	m.G0 = cW
	if bw == 0 {
		goto j
	}
	nU = *(*int32)(unsafe.Add(a, _consts[60]))
	if nU != 0 {
		goto ea
	}
	m.StepsLeft = b - 1
	Fn12741(m, bw)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = cW + 16
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cZ != 0 {
		af = d
		el = f
		em = f2
		en = cZ
		eo = bt
		ep = bu
		eq = r
		goto w
	}
	f3 = f2
	f4 = cZ
	goto be
ea:
	f0 = *(*int32)(unsafe.Add(a, _consts[61]))
	if f0 == 0 {
		goto eb
	}
	at = f0
ec:
	if at == 0 {
		bx = at
		goto e
	}
	nW = *(*int32)(unsafe.Add(a, _consts[62]))
	if nW != 0 {
		bx = at
		goto e
	}
	nX = *(*int32)(unsafe.Add(a, uint32(at+328)))
	m.StepsLeft = b - 1
	Fn5746(m, nX, bw)
	a = m.M
	b = m.StepsLeft
	goto j
e:
	m.StepsLeft = b - 1
	nY = Fn5628(m, bx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5746(m, nY, bw)
	a = m.M
	b = m.StepsLeft
	goto j
eb:
	m.StepsLeft = b - 1
	cX = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = cX
	cY = 0
	if cX == cY {
		bx = cY
		goto e
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cX+28)))
	if f1 == 0 {
		bx = cY
		goto e
	}
	nV = *(*int32)(unsafe.Add(a, uint32(f1+12)))
	at = nV
	goto ec
bf:
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if n0 != 2 {
		goto ed
	}
	f6 = by
ee:
	n1 = m.G0
	f7 = *(*int32)(unsafe.Add(a, _consts[61]))
	if f7 != 0 {
		c1 = f7
		goto M
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(n1-16)+12)) = f8
	f9 = 0
	ga = *(*int32)(unsafe.Add(a, uint32(f8+28)))
	if ga == f9 {
		c1 = f9
		goto M
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(ga+12)))
	c1 = n2
M:
	n3 = *(*int32)(unsafe.Add(a, uint32(c1+316)))
	bz = base.B2i32(n3&-3 == 0)
	bA = f6
	goto bg
ed:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d+76))) = f5
	f6 = f5
	goto ee
bh:
	if bz != 0 {
		aU = q
		F = bz
		G = bA
		O = au
		P = J
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if c2 == 2 {
		aU = q
		F = c2
		G = bA
		O = au
		P = J
		goto c
	}
	n5 = *(*int32)(unsafe.Add(a, _consts[63]))
	W = c2
	av = 0
	bB = n5
	goto bi
bj:
	m.StepsLeft = b - 1
	n7 = Fn7644(m, W, bB)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == 1 {
		h = d
		i = f
		j = q
		k = W
		l = av
		n = bB
		o = J
		p = 12
		goto a
	}
	bC = n7
	goto bk
bl:
	if bC != 0 {
		aU = q
		F = W
		G = av
		O = bC
		P = J
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 10
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = gb
	gc = 12
	gd = *(*int32)(unsafe.Add(a, uint32(d+gc)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(d+28)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ge+16)))
	oa = *(*int32)(unsafe.Add(a, uint32(c3+44)))
	ob = *(*int32)(unsafe.Add(a, uint32(ge+gc)))
	gf = base.B2i32(oa != ob)
	if gf == gb {
		goto ef
	}
	gh = gf
	c4 = av
eg:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c4
	c5 = gh
	bD = c4
	aw = c3
	X = gd
	goto bm
ef:
	gg = c3 + 48
	oc = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = gg
	c4 = oc
	goto eg
bn:
	m.StepsLeft = b - 1
	oe = Fn5821(m, 98328)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == 1 {
		h = d
		i = f
		j = q
		k = c5
		l = bD
		n = aw
		o = X
		p = 13
		goto a
	}
	K = oe
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[58]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = K
	goto bq
br:
	gi = 0
	oi = m.G1
	if oi == 2 {
		goto eh
	}
	bE = K
	gk = gi
ei:
	op = m.G0
	oq = m.G1
	if oq != 0 {
		goto ej
	}
	c6 = op
ek:
	or = m.G1
	os = m.G1
	if os == 2 {
		goto el
	}
	gl = gi
em:
	if base.B2i32(or == 0)|base.B2i32(gl == 0) != 0 {
		goto en
	}
	gm = bE
eo:
	oB = m.G1
	if oB == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	oL = m.G1
	if oL == 1 {
		h = d
		i = f
		j = q
		k = K
		l = bD
		n = aw
		o = X
		p = 14
		goto a
	}
	bF = gp
	goto bs
eq:
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = 0
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 4
	oH = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = bE
	*(*int32)(unsafe.Add(a, uint32(gn)+4)) = c6
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + 8
	gp = 0
	goto N
eh:
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol - 8
	om = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(om)))
	on = *(*int32)(unsafe.Add(a, uint32(gj)))
	oo = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	bE = on
	gk = oo
	goto ei
ej:
	c6 = gk
	goto ek
el:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 4
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	gl = oy
	goto em
en:
	m.StepsLeft = b - 1
	oz = Fn12406(m, bE)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		goto eq
	}
	gm = oz
	goto eo
ep:
	m.G0 = c6
	gp = gm
	goto N
bt:
	if bF != 0 {
		hs = q
		E = K
		aO = bF
		aP = aw
		ad = X
		goto bR
	}
	gq = d + 76
	*(*int32)(unsafe.Add(a, uint32(gq))) = 2
	gr = c + 68
	*(*int32)(unsafe.Add(a, uint32(d+12))) = gr
	oN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bG = gq
	bH = oN
	c7 = gr
	goto bu
bv:
	c8 = 0
	oP = m.G1
	if oP == 2 {
		goto er
	}
	y = bH
	gs = c8
	da = c8
es:
	oX = m.G1
	if oX == 2 {
		goto et
	}
	db = c8
eu:
	o4 = m.G1
	if o4 == 0 {
		goto ev
	}
	dd = gs
ew:
	o7 = m.G1
	gv = 0
	if base.B2i32(o7 == gv)|base.B2i32(db == gv) != 0 {
		goto ex
	}
	L = dd
ey:
	pa = m.G1
	if pa != 0 {
		goto ez
	}
	df = base.B2i32(L == 0)
eA:
	pb = m.G1
	if pb == 0 {
		goto eB
	}
eC:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(db == 1) != 0 {
		goto eD
	}
	gx = L
eE:
	gy = gx
eF:
	pg = m.G1
	if pg == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	pq = m.G1
	if pq == 1 {
		h = d
		i = f
		j = q
		k = bG
		l = bH
		n = c7
		o = X
		p = 15
		goto a
	}
	s = dh
	goto bw
er:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 12
	oT = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(oT)))
	oU = *(*int32)(unsafe.Add(a, uint32(c9)))
	oV = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	oW = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	y = oU
	gs = oW
	da = oV
	goto es
O:
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = gB
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 4
	pm = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = y
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = gz
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = gA
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 12
	dh = 0
	goto k
et:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 4
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	db = o3
	goto eu
ev:
	o5 = base.B2i32(y == 0)
	if y == 0 {
		dc = o5
		goto l
	}
	gt = y & 3
	if gt != 0 {
		dc = gt
		goto l
	}
	gu = *(*int32)(unsafe.Add(a, uint32(y)))
	o6 = base.B2i32(gu&31 != 5)
	if gu&31 != 5 {
		dc = o6
		goto l
	}
	dh = y
	goto k
l:
	dd = dc
	goto ew
ex:
	de = 0
	m.StepsLeft = b - 1
	o8 = Fn10882(m, y, 3473, de, de)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		gz = dd
		gA = da
		gB = de
		goto O
	}
	L = o8
	goto ey
ez:
	df = da
	goto eA
eB:
	if df != 0 {
		goto P
	}
	if L&3 != 0 {
		goto P
	}
	pc = *(*int32)(unsafe.Add(a, uint32(L)))
	if pc&31 == 5 {
		gy = L
		goto eF
	}
P:
	goto eC
eD:
	m.StepsLeft = b - 1
	pe = Fn7641(m, y)
	a = m.M
	b = m.StepsLeft
	gw = 1
	pf = m.G1
	if pf == gw {
		gz = L
		gA = df
		gB = gw
		goto O
	}
	gx = pe
	goto eE
eG:
	dh = gy
	goto k
bx:
	ps = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ps
	pt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gC = 0
	ax = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ax == gC {
		goto Q
	}
	if ax&3 != 0 {
		goto Q
	}
	ay = ax + 4
f:
	bI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bI == 0 {
		goto eH
	}
	pu = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if pu&8220 != 0 {
		goto eI
	}
	gF = bI
eJ:
	gG = gF
eK:
	t = gG
	az = pt
	C = base.B2i32(q == gC)
	goto by
Q:
	switch ax {
	case 0:
		ay = 28510580
		goto f
	default:
	case 2:
		goto eL
	case 6:
		goto eM
	}
	if ax&1 != 0 {
		goto eN
	}
	gD = 28512092
eO:
	ay = gD
	goto f
eM:
	ay = 28510576
	goto f
eL:
	ay = 28510572
	goto f
eN:
	gD = 28510508
	goto eO
eH:
	gG = 0
	goto eK
eI:
	gE = bI
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(gE+20)))
	pv = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	if pv&8220 != 0 {
		gE = di
		goto eP
	}
	gF = di
	goto eJ
bz:
	if C != 0 {
		Z = q
		ds = az
		goto t
	}
	gH = base.B2i32(az == 0)
	if az == 0 {
		Z = q
		ds = gH
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	gI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gI
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	dj = gI
	bJ = gH
	goto bA
bB:
	bK = 0
	py = m.G1
	if py == 2 {
		goto eQ
	}
	dk = 25404149
	bL = c
	gJ = bK
	dl = bK
	gK = bK
eR:
	pI = m.G1
	if pI == 2 {
		goto eS
	}
	dm = bK
eT:
	pP = m.G1
	if pP == 0 {
		goto eU
	}
	do = gJ
	dp = gK
eV:
	pQ = m.G1
	gM = 0
	if base.B2i32(pQ == gM)|base.B2i32(dm == gM) != 0 {
		goto eW
	}
	Y = do
eX:
	pT = m.G1
	if pT == 0 {
		goto eY
	}
	dq = dl
eZ:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(dm == 1) != 0 {
		goto e0
	}
e1:
	pY = m.G1
	if pY == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	p8 = m.G1
	if p8 == 1 {
		h = d
		i = f
		j = dj
		k = t
		l = s
		n = bJ
		o = C
		p = 16
		goto a
	}
	dr = gT
	goto bC
eQ:
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB - 20
	pC = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(pC)))
	pD = *(*int32)(unsafe.Add(a, uint32(aA)))
	pE = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	pF = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	pG = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	pH = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dk = pD
	bL = pH
	gJ = pE
	dl = pF
	gK = pG
	goto eR
S:
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = gS
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + 4
	p4 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = dk
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = gQ
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = gR
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = dp
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 20
	gT = 0
	goto R
eS:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 4
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	dm = pO
	goto eT
eU:
	gL = m.G0
	dn = gL - 16
	m.G0 = dn
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = bL
	do = gL
	dp = dn
	goto eV
eW:
	m.StepsLeft = b - 1
	pR = Fn9559(m, 120)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		gQ = do
		gR = dl
		gS = 0
		goto S
	}
	Y = pR
	goto eX
eY:
	gN = Y + 16
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if pU&32 != 0 {
		goto e3
	}
	gO = gN
e4:
	dq = gO
	goto eZ
e3:
	pV = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = pV
	goto e4
e0:
	m.StepsLeft = b - 1
	Fn9410(m, Y, dq, dk, bL)
	a = m.M
	b = m.StepsLeft
	gP = 1
	pX = m.G1
	if pX == gP {
		gQ = Y
		gR = dq
		gS = gP
		goto S
	}
	goto e1
e2:
	m.G0 = dp + 16
	gT = Y
	goto R
bD:
	aa = ds
	goto bE
bF:
	if aa != 0 {
		g5 = Z
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	bM = c + 16
	goto bG
bH:
	bN = 0
	qd = m.G1
	if qd == 2 {
		goto e5
	}
	dt = 25404118
	bO = bM
	gU = bN
	du = bN
	gV = bN
e6:
	qn = m.G1
	if qn == 2 {
		goto e7
	}
	dv = bN
e8:
	qu = m.G1
	if qu == 0 {
		goto e9
	}
	dx = gU
	dy = gV
fa:
	qv = m.G1
	gX = 0
	if base.B2i32(qv == gX)|base.B2i32(dv == gX) != 0 {
		goto fb
	}
	ab = dx
fc:
	qy = m.G1
	if qy == 0 {
		goto fd
	}
	dz = du
fe:
	qB = m.G1
	if base.B2i32(qB == 0)|base.B2i32(dv == 1) != 0 {
		goto ff
	}
fg:
	qD = m.G1
	if qD == 0 {
		goto fh
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	qN = m.G1
	if qN == 1 {
		h = d
		i = f
		j = bM
		k = t
		l = s
		n = aa
		o = C
		p = 17
		goto a
	}
	dA = g4
	goto bI
e5:
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg - 20
	qh = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(qh)))
	qi = *(*int32)(unsafe.Add(a, uint32(aC)))
	qj = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	qk = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	ql = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	qm = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dt = qi
	bO = qm
	gU = qj
	du = qk
	gV = ql
	goto e6
U:
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = g3
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI + 4
	qJ = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = dt
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = g1
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = g2
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = dy
	qK = m.G2
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = qM + 20
	g4 = 0
	goto T
e7:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 4
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	dv = qt
	goto e8
e9:
	gW = m.G0
	dw = gW - 16
	m.G0 = dw
	*(*int32)(unsafe.Add(a, uint32(dw)+12)) = bO
	dx = gW
	dy = dw
	goto fa
fb:
	m.StepsLeft = b - 1
	qw = Fn9559(m, 120)
	a = m.M
	b = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		g1 = dx
		g2 = du
		g3 = 0
		goto U
	}
	ab = qw
	goto fc
fd:
	gY = ab + 16
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if qz&32 != 0 {
		goto fi
	}
	gZ = gY
fj:
	dz = gZ
	goto fe
fi:
	qA = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = qA
	goto fj
ff:
	m.StepsLeft = b - 1
	Fn9410(m, ab, dz, dt, bO)
	a = m.M
	b = m.StepsLeft
	g0 = 1
	qC = m.G1
	if qC == g0 {
		g1 = ab
		g2 = dz
		g3 = g0
		goto U
	}
	goto fg
fh:
	m.G0 = dy + 16
	g4 = ab
	goto T
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	bP = c + 32
	goto bL
bM:
	bQ = 0
	qR = m.G1
	if qR == 2 {
		goto fk
	}
	dB = 25404183
	bR = bP
	g6 = bQ
	dC = bQ
	g7 = bQ
fl:
	q1 = m.G1
	if q1 == 2 {
		goto fm
	}
	dD = bQ
fn:
	q8 = m.G1
	if q8 == 0 {
		goto fo
	}
	dF = g6
	dG = g7
fp:
	q9 = m.G1
	g9 = 0
	if base.B2i32(q9 == g9)|base.B2i32(dD == g9) != 0 {
		goto fq
	}
	ac = dF
fr:
	rc = m.G1
	if rc == 0 {
		goto fs
	}
	dH = dC
ft:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(dD == 1) != 0 {
		goto fu
	}
fv:
	rh = m.G1
	if rh == 0 {
		goto fw
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	rr = m.G1
	if rr == 1 {
		h = d
		i = f
		j = bP
		k = t
		l = s
		n = aa
		o = C
		p = 18
		goto a
	}
	hh = hg
	goto bN
fk:
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU - 20
	qV = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(qV)))
	qW = *(*int32)(unsafe.Add(a, uint32(aE)))
	qX = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	qY = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	qZ = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	q0 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dB = qW
	bR = q0
	g6 = qX
	dC = qY
	g7 = qZ
	goto fl
W:
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = hf
	rk = m.G2
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = rm + 4
	rn = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = dB
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = hd
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = he
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = dG
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq + 20
	hg = 0
	goto V
fm:
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 - 4
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	dD = q7
	goto fn
fo:
	g8 = m.G0
	dE = g8 - 16
	m.G0 = dE
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = bR
	dF = g8
	dG = dE
	goto fp
fq:
	m.StepsLeft = b - 1
	ra = Fn9559(m, 120)
	a = m.M
	b = m.StepsLeft
	rb = m.G1
	if rb == 1 {
		hd = dF
		he = dC
		hf = 0
		goto W
	}
	ac = ra
	goto fr
fs:
	ha = ac + 16
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if rd&32 != 0 {
		goto fx
	}
	hb = ha
fy:
	dH = hb
	goto ft
fx:
	re = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = re
	goto fy
fu:
	m.StepsLeft = b - 1
	Fn9410(m, ac, dH, dB, bR)
	a = m.M
	b = m.StepsLeft
	hc = 1
	rg = m.G1
	if rg == hc {
		hd = ac
		he = dH
		hf = hc
		goto W
	}
	goto fv
fw:
	m.G0 = dG + 16
	hg = ac
	goto V
bO:
	aI = 0
	rt = m.G1
	if rt == 2 {
		goto fz
	}
	D = aG
	dI = aI
	hi = aI
	dJ = aI
	dK = aI
fA:
	rD = m.G1
	if rD == 2 {
		goto fB
	}
	bS = aI
fC:
	rK = m.G1
	if rK == 0 {
		goto fD
	}
	N = hi
fE:
	rM = m.G1
	hj = 0
	if base.B2i32(rM == hj)|base.B2i32(bS == hj) != 0 {
		goto fF
	}
	bT = dI
fG:
	rP = m.G1
	if rP == 0 {
		goto fH
	}
	dM = dJ
	bU = dK
fI:
	rQ = m.G1
	if rQ == 0 {
		goto fJ
	}
	bV = D
	bW = bT
	aK = dM
fK:
	rX = m.G1
	if base.B2i32(rX == 0)|base.B2i32(bS == 1) != 0 {
		goto fL
	}
	dO = bV
fM:
	r0 = m.G1
	if r0 == 0 {
		goto fN
	}
	dP = dO
	dQ = bW
	ho = aK
fO:
	r1 = m.G1
	if r1 == 0 {
		goto fP
	}
	dR = dP
	dS = ho
fQ:
	r3 = m.G1
	if base.B2i32(r3 == 0)|base.B2i32(bS == 2) != 0 {
		goto fR
	}
m:
	r6 = m.G1
	if r6 == 0 {
		goto fS
	}
X:
	sg = m.G1
	if sg == 1 {
		h = d
		i = f
		j = aG
		k = t
		l = s
		n = aH
		o = C
		p = 19
		goto a
	}
	goto bP
fz:
	ru = m.G2
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(ru))) = rw - 20
	rx = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(rx)))
	ry = *(*int32)(unsafe.Add(a, uint32(aJ)))
	rz = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	rA = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	rB = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	rC = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	D = ry
	dI = rB
	hi = rC
	dJ = rz
	dK = rA
	goto fA
n:
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = dX
	r9 = m.G2
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = sb + 4
	sc = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = dT
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = dW
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf + 20
	goto X
fB:
	rE = m.G2
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = rG - 4
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	bS = rJ
	goto fC
fD:
	rL = m.G0
	dL = rL - 16
	m.G0 = dL
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = D
	N = dL
	goto fE
fF:
	m.StepsLeft = b - 1
	rN = Fn8394(m)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		dT = D
		dU = dI
		dV = dJ
		dW = dK
		dX = 0
		goto n
	}
	bT = rN
	goto fG
fH:
	hk = *(*int32)(unsafe.Add(a, _consts[64]))
	dM = hk
	bU = base.B2i32(bT == hk)
	goto fI
fJ:
	if bU == 0 {
		goto fT
	}
fU:
	hm = D + 16
	rT = *(*int32)(unsafe.Add(a, uint32(D+12)))
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if rU&32 != 0 {
		goto fV
	}
	hn = hm
fW:
	rW = *(*int32)(unsafe.Add(a, _consts[65]))
	bV = rW
	bW = hn
	aK = rT
	goto fK
fT:
	rR = *(*int32)(unsafe.Add(a, uint32(dM+12)))
	hl = *(*int32)(unsafe.Add(a, uint32(rR+8)))
	rS = base.B2i32(0 <= hl)
	if 0 <= hl {
		dP = D
		dQ = bT
		ho = rS
		goto fO
	}
	goto fU
fV:
	rV = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = rV
	goto fW
fL:
	dN = 1
	m.StepsLeft = b - 1
	rY = Fn12683(m, bW, dN, aK, bV)
	a = m.M
	b = m.StepsLeft
	rZ = m.G1
	if rZ == dN {
		dT = bV
		dU = bW
		dV = aK
		dW = bU
		dX = dN
		goto n
	}
	dO = rY
	goto fM
fN:
	if uint32(aK) <= uint32(dO) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = N + 8
	goto m
fP:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = dP
	r2 = *(*int32)(unsafe.Add(a, _consts[66]))
	dR = r2
	dS = N + 12
	goto fQ
fR:
	hp = 1
	m.StepsLeft = b - 1
	r4 = Fn11001(m, dQ, dR, hp, dS)
	a = m.M
	b = m.StepsLeft
	r5 = m.G1
	if r5 == hp {
		dT = dR
		dU = dQ
		dV = dS
		dW = bU
		dX = 2
		goto n
	}
	goto m
fS:
	m.G0 = N + 16
	goto X
bQ:
	si = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = si
	aM = *(*int32)(unsafe.Add(a, uint32(c)+76))
	sj = m.G0
	dY = sj - 16
	m.G0 = dY
	if aM == 0 {
		goto o
	}
	sk = *(*int32)(unsafe.Add(a, _consts[60]))
	if sk != 0 {
		goto fX
	}
	m.StepsLeft = b - 1
	Fn12741(m, aM)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = dY + 16
	aU = aM
	F = t
	G = s
	O = aH
	P = C
	goto c
fX:
	hq = *(*int32)(unsafe.Add(a, _consts[61]))
	if hq == 0 {
		goto fY
	}
	aN = hq
fZ:
	if aN == 0 {
		bX = aN
		goto g
	}
	sm = *(*int32)(unsafe.Add(a, _consts[62]))
	if sm != 0 {
		bX = aN
		goto g
	}
	sn = *(*int32)(unsafe.Add(a, uint32(aN+328)))
	m.StepsLeft = b - 1
	Fn5746(m, sn, aM)
	a = m.M
	b = m.StepsLeft
	goto o
g:
	m.StepsLeft = b - 1
	so = Fn5628(m, bX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5746(m, so, aM)
	a = m.M
	b = m.StepsLeft
	goto o
fY:
	m.StepsLeft = b - 1
	dZ = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = dZ
	d0 = 0
	if dZ == d0 {
		bX = d0
		goto g
	}
	hr = *(*int32)(unsafe.Add(a, uint32(dZ+28)))
	if hr == 0 {
		bX = d0
		goto g
	}
	sl = *(*int32)(unsafe.Add(a, uint32(hr+12)))
	aN = sl
	goto fZ
bS:
	sq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bY = sq
	goto bT
bU:
	aQ = 0
	ss = m.G1
	if ss == 2 {
		goto f0
	}
	aR = bY
	ht = aQ
	hu = aQ
	hv = aQ
f1:
	sB = m.G1
	if sB == 2 {
		goto f2
	}
	hw = aQ
f3:
	sI = m.G1
	sJ = m.G1
	if sJ != 0 {
		goto f4
	}
	hx = 12
	hy = *(*int32)(unsafe.Add(a, uint32(aR+hx)))
	hz = 16
	hA = hy + hz
	sK = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(hA))) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(aR+28)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC+hz)))
	sL = *(*int32)(unsafe.Add(a, uint32(hD+44)))
	sM = *(*int32)(unsafe.Add(a, uint32(hC+hx)))
	if sL == sM {
		goto f5
	}
	d1 = hB
f6:
	hE = *(*int32)(unsafe.Add(a, uint32(hy+20)))
	d2 = sK
	d3 = hE
	d4 = d1
	hF = base.B2i32(d1 == hE)
f7:
	if hF != 0 {
		goto f8
	}
	hG = 1
f9:
	d5 = 0
	sO = m.G1
	if base.B2i32(sO == d5)|base.B2i32(hw == d5) != 0 {
		goto ga
	}
	hH = d5
gb:
	if hH != 0 {
		goto gc
	}
gd:
	sQ = m.G1
	if sQ == 0 {
		goto ge
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	s0 = m.G1
	if s0 == 1 {
		h = d
		i = f
		j = bY
		k = E
		l = aO
		n = aP
		o = ad
		p = 20
		goto a
	}
	aS = hI
	goto bV
f0:
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv - 16
	sw = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(sw)))
	sx = *(*int32)(unsafe.Add(a, uint32(bZ)))
	sy = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	sz = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	sA = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aR = sx
	ht = sA
	hu = sy
	hv = sz
	goto f1
gf:
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = 0
	sT = m.G2
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = sV + 4
	sW = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aR
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = d4
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = d2
	sX = m.G2
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = sZ + 16
	hI = 0
	goto Y
f2:
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE - 4
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	hw = sH
	goto f3
f4:
	d2 = ht
	d3 = hu
	d4 = hv
	hF = aQ
	goto f7
f5:
	sN = *(*int32)(unsafe.Add(a, uint32(hD+48)))
	d1 = sN
	goto f6
f8:
	hG = sI
	goto f9
ga:
	hH = hG
	goto gb
gc:
	m.StepsLeft = b - 1
	Fn11492(m, aR, d3, d4)
	a = m.M
	b = m.StepsLeft
	sP = m.G1
	if sP == 1 {
		goto gf
	}
	goto gd
ge:
	hI = d2
	goto Y
bW:
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(s2+12))) = ad
	s3 = m.G0
	d6 = s3 - 16
	m.G0 = d6
	if E == 0 {
		goto p
	}
	s4 = *(*int32)(unsafe.Add(a, _consts[60]))
	if s4 != 0 {
		goto gg
	}
	m.StepsLeft = b - 1
	Fn12741(m, E)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = d6 + 16
	if aS != 8 {
		ae = d
		b7 = f
		aW = aS
		b8 = E
		b9 = aO
		ca = aP
		cb = ad
		goto v
	}
	b2 = d + 76
	s9 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ta = *(*int32)(unsafe.Add(a, _consts[60]))
	tb = *(*int32)(unsafe.Add(a, uint32(ta+204)))
	if s9 != tb {
		ae = d
		b7 = f
		aW = aS
		b8 = b2
		b9 = aO
		ca = aP
		cb = ad
		goto v
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b2))) = hL
	hM = hL
	hN = b2
	goto bX
gg:
	hJ = *(*int32)(unsafe.Add(a, _consts[61]))
	if hJ == 0 {
		goto gh
	}
	aT = hJ
gi:
	if aT == 0 {
		b1 = aT
		goto h
	}
	s6 = *(*int32)(unsafe.Add(a, _consts[62]))
	if s6 != 0 {
		b1 = aT
		goto h
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(aT+328)))
	m.StepsLeft = b - 1
	Fn5746(m, s7, E)
	a = m.M
	b = m.StepsLeft
	goto p
h:
	m.StepsLeft = b - 1
	s8 = Fn5628(m, b1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5746(m, s8, E)
	a = m.M
	b = m.StepsLeft
	goto p
gh:
	m.StepsLeft = b - 1
	d7 = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d6)+12)) = d7
	d8 = 0
	if d7 == d8 {
		b1 = d8
		goto h
	}
	hK = *(*int32)(unsafe.Add(a, uint32(d7+28)))
	if hK == 0 {
		b1 = d8
		goto h
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(hK+12)))
	aT = s5
	goto gi
bY:
	hO = 1
	hP = d + 84
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(hP))))
	if hQ&hO == 0 {
		goto gj
	}
	b3 = hO
gk:
	if b3 != 0 {
		af = d
		el = f
		em = b3
		en = F
		eo = G
		ep = O
		eq = P
		goto w
	}
	aV = base.B2i32(f == 8)
	d9 = b3
	goto bZ
gj:
	td = hQ | 1
	*(*uint8)(unsafe.Add(a, uint32(hP))) = uint8(td)
	b3 = 0
	goto gk
b0:
	if aV != 0 {
		ee = d
		ef = aV
		eg = d9
		eh = F
		ei = G
		goto u
	}
	tf = *(*int32)(unsafe.Add(a, uint32(d+28)))
	b4 = *(*int32)(unsafe.Add(a, uint32(tf+12)))
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(b4+22))))
	if tg&1 == 0 {
		ee = d
		ef = aV
		eg = b4
		eh = F
		ei = G
		goto u
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d+8)))
	th = *(*int32)(unsafe.Add(a, uint32(ea+12)))
	hR = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hR
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hS
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = th
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ea
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 65536
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = hS
	b5 = c + 68
	b6 = b4 + 16
	eb = b4
	ec = ea
	ed = hR
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn11506(m, b5, b6, 0)
	a = m.M
	b = m.StepsLeft
	tj = m.G1
	if tj == 1 {
		h = b5
		i = b6
		j = eb
		k = ec
		l = ed
		n = O
		o = P
		p = 21
		goto a
	}
	goto b3
b4:
	m.G0 = c + 112
	m.StepsLeft = b
	return
b5:
	hT = ae + 84
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(hT))))
	if hU&1 != 0 {
		goto gl
	}
gm:
	goto b6
gl:
	tm = hU & 254
	*(*uint8)(unsafe.Add(a, uint32(hT))) = uint8(tm)
	goto gm
b7:
	to = m.G1
	if to == 2 {
		goto gn
	}
	ej = ae
gp:
	tv = m.G1
	if tv == 2 {
		goto gq
	}
	hV = 0
gr:
	tC = m.G1
	if tC == 0 {
		goto gs
	}
	ek = ej
gt:
	tE = m.G1
	hX = 0
	if base.B2i32(tE == hX)|base.B2i32(hV == hX) != 0 {
		goto gu
	}
gv:
	tG = m.G1
	if tG == 0 {
		goto gw
	}
gx:
	tR = m.G1
	if tR == 1 {
		h = ae
		i = b7
		j = aW
		k = b8
		l = b9
		n = ca
		o = cb
		p = 22
		goto a
	}
	goto b8
gn:
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr - 4
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	ej = tu
	goto gp
gy:
	tH = m.G2
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(tI))) = 0
	tJ = m.G2
	tK = m.G2
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	hZ = 4
	*(*int32)(unsafe.Add(a, uint32(tJ))) = tL + hZ
	tM = m.G2
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = ek
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ + hZ
	goto gx
gq:
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty - 4
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	hV = tB
	goto gr
gs:
	hW = *(*int32)(unsafe.Add(a, uint32(ej+12)))
	*(*int32)(unsafe.Add(a, uint32(hW+16))) = aW
	tD = *(*int32)(unsafe.Add(a, uint32(hW+8)))
	ek = tD
	goto gt
gu:
	hY = 1
	m.StepsLeft = b - 1
	Fn12407(m, ek, hY)
	a = m.M
	b = m.StepsLeft
	tF = m.G1
	if tF == hY {
		goto gy
	}
	goto gv
gw:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	tU = *(*int32)(unsafe.Add(a, _consts[60]))
	tV = *(*int32)(unsafe.Add(a, uint32(tU+204)))
	*(*int32)(unsafe.Add(a, uint32(af+76))) = tV
	h0 = af + 84
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(h0))))
	if h1&1 != 0 {
		goto gz
	}
gA:
	goto cb
gz:
	tW = h1 & 254
	*(*uint8)(unsafe.Add(a, uint32(h0))) = uint8(tW)
	goto gA
cc:
	tY = m.G1
	if tY == 2 {
		goto gB
	}
	er = af
gC:
	t5 = m.G1
	if t5 == 2 {
		goto gD
	}
	h2 = 0
gE:
	uc = m.G1
	if uc == 0 {
		goto gF
	}
	es = er
gG:
	ue = m.G1
	h4 = 0
	if base.B2i32(ue == h4)|base.B2i32(h2 == h4) != 0 {
		goto gH
	}
gI:
	ug = m.G1
	if ug == 0 {
		goto gJ
	}
gK:
	ur = m.G1
	if ur == 1 {
		h = af
		i = el
		j = em
		k = en
		l = eo
		n = ep
		o = eq
		p = 23
		goto a
	}
	goto cd
gB:
	tZ = m.G2
	t0 = m.G2
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(tZ))) = t1 - 4
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	er = t4
	goto gC
gL:
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = 0
	uj = m.G2
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	h6 = 4
	*(*int32)(unsafe.Add(a, uint32(uj))) = ul + h6
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(un))) = es
	uo = m.G2
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = uq + h6
	goto gK
gD:
	t6 = m.G2
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = t8 - 4
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	h2 = ub
	goto gE
gF:
	h3 = *(*int32)(unsafe.Add(a, uint32(er+12)))
	*(*int32)(unsafe.Add(a, uint32(h3+16))) = 8
	ud = *(*int32)(unsafe.Add(a, uint32(h3+8)))
	es = ud
	goto gG
gH:
	h5 = 1
	m.StepsLeft = b - 1
	Fn12407(m, es, h5)
	a = m.M
	b = m.StepsLeft
	uf = m.G1
	if uf == h5 {
		goto gL
	}
	goto gI
gJ:
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5831(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, eD, eE, eF, eG, eH, q, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, d, c, cj, ck, cl, cm, bf, cn, co, E, cp, B int32
	var C, eV, eW, eX, eY, eZ, e0, e1, e, e2, e3, D, bg, cq, aw, cr int32
	var e4, bh, cs, e5, ad, bi, ct, e6, ax, bj, bk, e7, e8, cu, e9, fa int32
	var fb, fc, cv, fd, cw, fe, bl, cx, cy, bm, ff, cz, bn, fg, cA, ay int32
	var bo, az, fh, ae, aA, fi, fj, af, aB, fk, fl, cB, fm, fn, fo, fp int32
	var cC, fq, cD, cE, bp, fr, fs, cF, bq, br, ft, cG, fu, cH, bs, aC int32
	var aD, p, bt, r, ag, aE, fv, bu, cI, bv, J, aF, fw, cJ, K, cK int32
	var bw, fx, F, fy, cL, fz, fA, ah, fB, fC, bx, fD, fE, fF, cM, fG int32
	var fH, aG, cN, cO, cP, by, V, W, fI, fJ, aH, fK, aI, cQ, L, bz int32
	var fL, fM, fN, aJ, fO, fP, ai, fQ, cR, fR, fS, cS, fT, fU, aK, fV int32
	var cT, fW, aj, aL, fX, bA, cU, fY, cV, cW, N, O, P, X, cX, cY int32
	var bB, fZ, f0, cZ, y, aM, f1, f2, f3, aN, Q, f4, f5, f6, Y, f7 int32
	var f8, c0, f9, ga, gb, c1, gc, bC, ak, gd, c2, aO, c3, c4, bD, bE int32
	var bF, ge, aP, bG, aQ, aR, aS, aT, aU, gf, c5, gg, c6, c7, Z, bH int32
	var gh, gi, gj, c8, c9, bI, gk, da, gl, G, bJ, H, s, z, t, u int32
	var gm, aV, gn, al, gp, gq, gr, db, gs, aW, gt, gu, aX, gv, bK, gw int32
	var gx, gy, gz, gA, bL, gB, gC, gD, am, dc, dd, gE, gF, gG, gH, gI int32
	var gJ, gK, aY, gL, gM, de, bM, df, gN, dg, dh, aa, gO, gP, aZ, gQ int32
	var di, gR, gS, gT, a0, gU, dj, gV, gW, gX, bN, gY, gZ, g0, bO, g1 int32
	var g2, bP, bQ, g3, g4, g5, g6, g7, g8, bR, g9, ha, hb, hc, hd, he int32
	var hf, v, hg, hh, bS, hi, hj, hk, hl, hm, dk, hn, ho, dl, dm, hp int32
	var hq, hr, hs, ht, hu, hv, bT, hw, dn, bU, a1, hx, do, an, dp, hy int32
	var hz, ao, hA, dq, hB, hC, bV, dr, ds, dt, hD, du, dv, bW, hE, dw int32
	var a2, dx, hF, hG, a3, hH, dy, hI, hJ, dz, dA, dB, dC, hK, hL, hM int32
	var hN, hO, hP, dD, hQ, hR, hS, hT, hU, hV, bX, hW, hX, hY, hZ, h0 int32
	var dE, h1, h2, dF, dG, h3, h4, h5, h6, h7, h8, h9, bY, ia, dH, bZ int32
	var a4, ib, dI, ap, dJ, ic, id, aq, ie, dK, ig, ih, b0, dL, dM, dN int32
	var ii, dO, dP, b1, ij, dQ, a5, dR, ik, il, a6, im, dS, in, io, dT int32
	var dU, dV, dW, ip, iq, ir, is, it, iu, dX, iv, iw, ix, iy, iz, dY int32
	var iA, dZ, iB, a7, a8, d0, d1, d2, d3, iC, b2, iD, d4, d5, d6, d7 int32
	var iE, b3, d8, iF, d9, iG, ea, ab, A, iH, iI, iJ, eb, iK, ec, iL int32
	var iM, iN, iO, iP, iQ, iR, ed, iS, iT, iU, iV, iW, iX, iY, ee, iZ int32
	var ef, b4, i0, eg, eh, i1, i2, i3, i4, i5, i6, ei, i7, i8, i9, ja int32
	var jb, jc, jd, je, I, jf, ej, jg, jh, b5, ji, ek, jj, R, jk, jl int32
	var jm, jn, jo, ar, jp, b6, b7, jq, jr, js, jt, ju, jv, jw, jx, b8 int32
	var jy, el, jz, jA, em, jB, en, jC, jD, jE, jF, jG, jH, S, T, U int32
	var jI, jJ, b9, jK, eo, jL, as, ac, jM, ca, cb, a9, ba, bb, cc, at int32
	var jN, ep, eq, er, es, au, bc, jO, jP, av, jQ, jR, jS, et, cd, eu int32
	var ev, ce, cf, cg, jT, jU, jV, ch, ew, ex, ey, ez, eA, eB, bd, ci int32
	var jW, jX, be, jY, jZ, j0, eC, j1, f, g, h, i, j, k, l, n int32
	var o, j2, j3, j4, j5, j6, j7, w, j8, j9, ka int32
	x = 0
	eD = m.G1
	if eD == 2 {
		goto y
	}
	d = l0
	c = l1
	cj = x
	ck = x
	cl = x
	cm = x
	bf = x
	cn = x
	co = x
	E = x
	cp = x
	B = x
	C = x
z:
	eV = m.G1
	if eV == 2 {
		goto A
	}
	e = x
B:
	e2 = m.G1
	if e2 == 0 {
		goto C
	}
	bs = cj
	aC = ck
	aD = cl
	p = cm
	bt = bf
	r = cn
	ag = co
	aE = cp
D:
	fv = m.G1
	if fv == 0 {
		goto E
	}
	bv = bs
	J = aC
	aF = bt
F:
	fw = m.G1
	if aF != 0 {
		goto G
	}
	cJ = 1
H:
	if cJ != 0 {
		goto I
	}
	by = bv
	V = aD
	W = aF
J:
	fI = m.G1
	if fI == 0 {
		goto K
	}
	aH = J
L:
	fK = m.G1
	if fK == 0 {
		goto M
	}
	L = by
	bz = aH
N:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
P:
	fN = m.G1
	if fN != 0 {
		goto Q
	}
	aJ = base.B2i32(c == 0)
R:
	fO = m.G1
	if fO == 0 {
		goto S
	}
	ai = aJ
T:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(e == 4) != 0 {
		goto U
	}
V:
	fS = m.G1
	if fS == 0 {
		goto W
	}
	cS = ai
X:
	fT = m.G1
	if fT == 0 {
		goto Y
	}
	aK = cS
Z:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
ab:
	aj = L
	aL = aK
d:
	fX = m.G1
	if fX == 0 {
		goto ac
	}
	cV = aj
	cW = aL
	N = E
	O = C
ad:
	P = cV
	X = cW
	cX = V
	cY = W
	bB = B
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = m.G1
	if fZ == 0 {
		goto af
	}
	y = cX
	aM = cY
ag:
	f1 = m.G1
	if f1 == 0 {
		goto ah
	}
	aN = aM
	Q = bB
ai:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 6) != 0 {
		goto aj
	}
ak:
	f6 = m.G1
	if f6 != 0 {
		goto al
	}
	Y = base.B2i32(c == 0)
am:
	f7 = m.G1
	if f7 == 0 {
		goto an
	}
ao:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(e == 7) != 0 {
		goto ap
	}
aq:
	ga = m.G1
	if ga == 0 {
		goto ar
	}
as:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(e == 8) != 0 {
		goto at
	}
au:
	bC = Y
	ak = Q
h:
	gd = m.G1
	if gd == 0 {
		goto av
	}
	bD = P
	bE = X
	bF = bC
aw:
	ge = m.G1
	if ge == 0 {
		G = bD
		bJ = bE
		H = y
		s = bF
		z = N
		t = ak
		u = O
		goto i
	}
	aP = bD
	bG = bE
	aQ = y
	aR = bF
	aS = N
	aT = ak
	aU = O
ax:
	gf = m.G1
	if gf == 0 {
		goto ay
	}
	Z = aP
	bH = bG
az:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(e == 9) != 0 {
		goto aA
	}
aB:
	gj = m.G1
	if gj == 0 {
		goto aC
	}
	bI = bH
aD:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 10) != 0 {
		goto aE
	}
aF:
	G = Z
	bJ = bI
	H = aQ
	s = aR
	z = aS
	t = aT
	u = aU
i:
	gm = m.G1
	if gm != 0 {
		goto aG
	}
	aV = base.B2i32(c == 0)
aH:
	gn = m.G1
	if gn == 0 {
		goto aI
	}
	al = aV
aJ:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(e == 11) != 0 {
		goto aK
	}
aL:
	gr = m.G1
	if gr == 0 {
		goto aM
	}
	db = al
aN:
	gs = m.G1
	if gs != 0 {
		goto aO
	}
	aW = r + 260
aP:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(e == 12) != 0 {
		goto aQ
	}
aR:
	aX = aW
aS:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(e == 13) != 0 {
		goto aT
	}
aU:
	hd = m.G1
	if hd == 0 {
		goto aV
	}
	v = aX
aW:
	hg = m.G1
	if hg == 0 {
		goto aX
	}
aY:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(e == 14) != 0 {
		goto aZ
	}
a0:
	hU = m.G1
	if hU == 0 {
		goto a1
	}
a2:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(e == 15) != 0 {
		goto a3
	}
j:
	iz = m.G1
	if iz == 0 {
		goto a4
	}
	ab = G
	A = H
a5:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(e == 16) != 0 {
		goto a6
	}
a7:
	iJ = m.G1
	if c != 0 {
		goto a8
	}
	eb = 1
a9:
	if eb == 0 {
		goto ba
	}
bb:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(e == 17) != 0 {
		goto bc
	}
bd:
	jd = m.G1
	if jd == 0 {
		goto be
	}
	b7 = ab
bf:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(e == 18) != 0 {
		goto bg
	}
bh:
	S = b7
	T = v
	U = A
b:
	jI = m.G1
	if jI == 0 {
		goto bi
	}
	b9 = d
bj:
	jK = m.G1
	if jK == 0 {
		goto bk
	}
	a9 = b9
	ba = S
	bb = T
	cc = U
	at = z
bl:
	jN = m.G1
	if jN == 0 {
		goto bm
	}
	eq = a9
	er = cc
bn:
	es = eq
	au = ba
	bc = er
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jO = m.G1
	if jO == 0 {
		goto bp
	}
	av = es
bq:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(e == 19) != 0 {
		goto br
	}
bs:
	jS = m.G1
	if jS == 0 {
		goto bt
	}
	eu = au
	ev = bc
bu:
	ce = av
	cf = eu
	cg = ev
bv:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(e == 20) != 0 {
		goto bw
	}
bx:
	jV = m.G1
	if jV == 0 {
		goto by
	}
	ey = ce
	ez = cf
	eA = cg
bz:
	eB = ey
	bd = ez
	ci = eA
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = m.G1
	if jW == 0 {
		goto bB
	}
	be = eB
bC:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(e == 21) != 0 {
		goto bD
	}
bE:
	j0 = m.G1
	if j0 == 0 {
		goto bF
	}
e:
	j1 = m.G1
	if j1 == 0 {
		goto bG
	}
bH:
	m.StepsLeft = b
	return
y:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 52
	eH = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(q)))
	eJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(q)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(q)+24))
	eO = *(*int32)(unsafe.Add(a, uint32(q)+28))
	eP = *(*int32)(unsafe.Add(a, uint32(q)+32))
	eQ = *(*int32)(unsafe.Add(a, uint32(q)+36))
	eR = *(*int32)(unsafe.Add(a, uint32(q)+40))
	eS = *(*int32)(unsafe.Add(a, uint32(q)+44))
	eT = *(*int32)(unsafe.Add(a, uint32(q)+48))
	eU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = eI
	c = eU
	cj = eJ
	ck = eK
	cl = eL
	cm = eM
	bf = eN
	cn = eO
	co = eP
	E = eQ
	cp = eR
	B = eS
	C = eT
	goto z
a:
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = o
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 4
	j7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = aE
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = n
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 52
	m.StepsLeft = b
	return
A:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e = e1
	goto B
C:
	e3 = m.G0
	D = e3 - 16
	m.G0 = D
	bg = 0
	cq = *(*int32)(unsafe.Add(a, _consts[61]))
	if cq == bg {
		goto bI
	}
	ad = cq
	bi = bf
bJ:
	ct = ad + 156
	if ad != 0 {
		goto bK
	}
bL:
	ax = ad
	bj = ct
	bk = bi
k:
	e7 = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if e7 == 1 {
		goto bM
	}
bN:
	if ax == 0 {
		goto bO
	}
	cv = ax + 328
bP:
	fd = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = fd
bQ:
	bl = bj
	cx = bk
	cy = cw
bR:
	*(*int32)(unsafe.Add(a, uint32(D))) = cy
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bm != 0 {
		goto bS
	}
	cz = 0
bT:
	bn = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+9)) = uint16(bn)
	*(*uint8)(unsafe.Add(a, uint32(D)+11)) = uint8(bn)
	fg = cz & 1
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(fg)
	cA = *(*int32)(unsafe.Add(a, _consts[61]))
	if cA == bn {
		goto bU
	}
	ae = cA
	aA = bm
bV:
	if ae == 0 {
		af = ae
		aB = aA
		goto c
	}
	fi = *(*int32)(unsafe.Add(a, _consts[62]))
	if fi != 0 {
		af = ae
		aB = aA
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ae+328)))
	cE = aA
	bp = fj
bW:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bp+16))))
	if fr&64 != 0 {
		goto bX
	}
	cF = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cF
	bq = cF
bY:
	br = *(*int32)(unsafe.Add(a, uint32(bq+28)))
	if br != 0 {
		goto bZ
	}
	cG = 0
b0:
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(d+16))))
	cH = fu & 128
	if c != 0 {
		goto b1
	}
b2:
	bs = br
	aC = base.B2i32(cH == 0)
	aD = cE
	p = D
	bt = cx
	r = cG
	ag = cH
	aE = bq
	goto D
b3:
	fe = *(*int32)(unsafe.Add(a, uint32(ad+328)))
	bl = ct
	cx = bi
	cy = fe
	goto bR
bI:
	aw = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(D))) = aw
	cr = 156
	e4 = base.B2i32(aw == 0)
	if aw == 0 {
		ax = bg
		bj = cr
		bk = e4
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	cs = base.B2i32(bh == 0)
	if bh == 0 {
		ax = bg
		bj = cr
		bk = cs
		goto k
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	ad = e5
	bi = cs
	goto bJ
bK:
	e6 = *(*int32)(unsafe.Add(a, _consts[62]))
	if e6 == 0 {
		goto b3
	}
	goto bL
bM:
	e8 = *(*int32)(unsafe.Add(a, _consts[60]))
	cu = e8 + 616
	e9 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if e9 != 0 {
		cv = cu
		goto bP
	}
	goto bN
bO:
	fa = *(*int32)(unsafe.Add(a, _consts[60]))
	fb = *(*int32)(unsafe.Add(a, uint32(fa+32)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb+328)))
	cw = fc
	goto bQ
bS:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bm+8))))
	cz = ff
	goto bT
c:
	fk = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if fk == 1 {
		goto b4
	}
b5:
	if af == 0 {
		goto b6
	}
	cC = af + 328
b7:
	fq = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = fq
b8:
	cE = aB
	bp = cD
	goto bW
bU:
	ay = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ay
	bo = 0
	if ay == bo {
		af = bo
		aB = ay
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if az == 0 {
		af = bo
		aB = az
		goto c
	}
	fh = *(*int32)(unsafe.Add(a, uint32(az+12)))
	ae = fh
	aA = az
	goto bV
b4:
	fl = *(*int32)(unsafe.Add(a, _consts[60]))
	cB = fl + 616
	fm = *(*int32)(unsafe.Add(a, uint32(cB)))
	if fm != 0 {
		cC = cB
		goto b7
	}
	goto b5
b6:
	fn = *(*int32)(unsafe.Add(a, _consts[60]))
	fo = *(*int32)(unsafe.Add(a, uint32(fn+32)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+328)))
	cD = fp
	goto b8
bX:
	fs = *(*int32)(unsafe.Add(a, uint32(bp+1348)))
	bq = fs
	goto bY
bZ:
	ft = *(*int32)(unsafe.Add(a, uint32(br+16)))
	cG = ft
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25209940
	goto b2
E:
	if aC != 0 {
		aP = bs
		bG = aC
		aQ = aD
		aR = bt
		aS = E
		aT = B
		aU = C
		goto ax
	}
	bu = r + 8
	cI = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = cI
	J = bu
	aF = base.B2i32(cI == bu)
	goto F
G:
	cJ = fw
	goto H
I:
	K = bv
	cK = aD
	bw = aF
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = m.G1
	if fx != 0 {
		goto ca
	}
	F = K - 268
cb:
	fy = m.G1
	cL = 0
	if base.B2i32(fy == cL)|base.B2i32(e == cL) != 0 {
		goto cc
	}
cd:
	fA = m.G1
	if fA != 0 {
		goto ce
	}
	ah = base.B2i32(c == 0)
cf:
	fB = m.G1
	if fB == 0 {
		goto cg
	}
ch:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(e == 1) != 0 {
		goto ci
	}
cj:
	fE = m.G1
	if fE == 0 {
		goto ck
	}
cl:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(e == 2) != 0 {
		goto cm
	}
l:
	fH = m.G1
	if fH == 0 {
		goto cn
	}
	cO = K
	cP = ah
co:
	by = cO
	V = F
	W = cP
	goto J
ca:
	F = cK
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn8348(m, p, F)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		f = d
		g = K
		h = J
		i = F
		j = bw
		k = E
		l = B
		n = C
		o = 0
		goto a
	}
	goto cd
ce:
	ah = bw
	goto cf
cg:
	if ah != 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 25194449
	goto ch
ci:
	bx = 1
	m.StepsLeft = b - 1
	Fn5744(m, F, bx)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == bx {
		f = d
		g = K
		h = J
		i = F
		j = ah
		k = E
		l = B
		n = C
		o = bx
		goto a
	}
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25209940
	goto l
cm:
	cM = 1
	m.StepsLeft = b - 1
	Fn5744(m, F, cM)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == cM {
		f = d
		g = K
		h = J
		i = F
		j = ah
		k = E
		l = B
		n = C
		o = 2
		goto a
	}
	goto l
cn:
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	cN = base.B2i32(aG != J)
	if aG != J {
		K = aG
		cK = F
		bw = cN
		goto b9
	}
	cO = aG
	cP = cN
	goto co
K:
	fJ = *(*int32)(unsafe.Add(a, uint32(r+24)))
	aH = fJ
	goto L
M:
	if aH != 0 {
		aj = by
		aL = aH
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r+32)))
	cQ = base.B2i32(aI == 0)
	if aI == 0 {
		aj = aI
		aL = cQ
		goto d
	}
	L = aI
	bz = cQ
	goto N
O:
	m.StepsLeft = b - 1
	Fn8348(m, p, L)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		f = d
		g = L
		h = bz
		i = V
		j = W
		k = E
		l = B
		n = C
		o = 3
		goto a
	}
	goto P
Q:
	aJ = bz
	goto R
S:
	if aJ != 0 {
		cS = aJ
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 25194449
	fP = *(*int32)(unsafe.Add(a, uint32(r+32)))
	ai = fP
	goto T
U:
	cR = 1
	m.StepsLeft = b - 1
	Fn5744(m, ai, cR)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == cR {
		f = d
		g = L
		h = ai
		i = V
		j = W
		k = E
		l = B
		n = C
		o = 4
		goto a
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25209940
	aj = L
	aL = ai
	goto d
Y:
	fU = *(*int32)(unsafe.Add(a, uint32(r+32)))
	aK = fU
	goto Z
aa:
	cT = 1
	m.StepsLeft = b - 1
	Fn5744(m, aK, cT)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == cT {
		f = d
		g = L
		h = aK
		i = V
		j = W
		k = E
		l = B
		n = C
		o = 5
		goto a
	}
	goto ab
ac:
	bA = r + 584
	cU = *(*int32)(unsafe.Add(a, uint32(bA)))
	fY = base.B2i32(cU == 0)
	if cU == 0 {
		G = aj
		bJ = fY
		H = V
		s = W
		z = bA
		t = B
		u = C
		goto i
	}
	cV = 8
	cW = 0
	N = bA
	O = r + 580
	goto ad
af:
	f0 = *(*int32)(unsafe.Add(a, uint32(O)))
	cZ = *(*int32)(unsafe.Add(a, uint32(f0+P)))
	y = cZ
	aM = base.B2i32(cZ == 0)
	goto ag
ah:
	if aM != 0 {
		bC = aM
		ak = bB
		goto h
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(y+132)))
	f3 = *(*int32)(unsafe.Add(a, uint32(y+128)))
	aN = f3
	Q = f2
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5727(m, Q, aN)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		f = d
		g = P
		h = X
		i = y
		j = aN
		k = N
		l = Q
		n = O
		o = 6
		goto a
	}
	goto ak
al:
	Y = aN
	goto am
an:
	if Y != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 25194449
	goto ao
ap:
	c0 = 1
	m.StepsLeft = b - 1
	Fn5744(m, y, c0)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == c0 {
		f = d
		g = P
		h = X
		i = y
		j = Y
		k = N
		l = Q
		n = O
		o = 7
		goto a
	}
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25209940
	bC = Y
	ak = Q
	goto h
at:
	c1 = 1
	m.StepsLeft = b - 1
	Fn5744(m, y, c1)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == c1 {
		f = d
		g = P
		h = X
		i = y
		j = Y
		k = N
		l = Q
		n = O
		o = 8
		goto a
	}
	goto au
av:
	c2 = P + 12
	aO = X + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(N)))
	c4 = base.B2i32(uint32(aO) < uint32(c3))
	if uint32(aO) < uint32(c3) {
		P = c2
		X = aO
		cX = y
		cY = c4
		bB = ak
		goto ae
	}
	bD = c2
	bE = aO
	bF = c4
	goto aw
ay:
	if aP != 0 {
		goto cp
	}
	c6 = bG
	c7 = 0
cq:
	Z = c7
	bH = c6
	goto az
cp:
	c5 = aP + 12
	gg = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = c5
	c7 = gg
	goto cq
aA:
	m.StepsLeft = b - 1
	Fn8348(m, p, Z)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		f = d
		g = Z
		h = bH
		i = aQ
		j = aR
		k = aS
		l = aT
		n = aU
		o = 9
		goto a
	}
	goto aB
aC:
	c8 = 0
	c9 = base.B2i32(c == c8)
	if c9 == c8 {
		goto cr
	}
cs:
	bI = c9
	goto aD
cr:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25194449
	goto cs
aE:
	da = 1
	m.StepsLeft = b - 1
	Fn5744(m, Z, da)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == da {
		f = d
		g = Z
		h = bI
		i = aQ
		j = aR
		k = aS
		l = aT
		n = aU
		o = 10
		goto a
	}
	goto aF
aG:
	aV = bJ
	goto aH
aI:
	if aV != 0 {
		db = aV
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 25175179
	al = r + 260
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5726(m, 65, al)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		f = d
		g = G
		h = al
		i = H
		j = s
		k = z
		l = t
		n = u
		o = 11
		goto a
	}
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25223830
	aX = al
	goto aS
aO:
	aW = db
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5726(m, 65, aW)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		f = d
		g = G
		h = aW
		i = H
		j = s
		k = z
		l = t
		n = u
		o = 12
		goto a
	}
	goto aR
aT:
	bK = 0
	gw = m.G1
	if gw == 2 {
		goto ct
	}
	am = p
	dc = bK
	dd = bK
cu:
	gE = m.G1
	if gE == 2 {
		goto cv
	}
	aY = bK
cw:
	gL = m.G1
	if gL == 0 {
		goto cx
	}
	bM = dc
	df = dd
cy:
	gN = m.G1
	if bM != 0 {
		goto cz
	}
	dg = 1
cA:
	if dg != 0 {
		goto cB
	}
cC:
	g2 = m.G1
	if g2 == 0 {
		goto cD
	}
m:
	hc = m.G1
	if hc == 1 {
		f = d
		g = G
		h = aX
		i = H
		j = s
		k = z
		l = t
		n = u
		o = 13
		goto a
	}
	goto aU
ct:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 12
	gA = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(bL)))
	gC = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	am = gB
	dc = gC
	dd = gD
	goto cu
f:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = bQ
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = am
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = aa
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 12
	goto m
cv:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	aY = gK
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn10081(m, 28511208)
	a = m.M
	b = m.StepsLeft
	gM = 28476544
	de = *(*int32)(unsafe.Add(a, _consts[68]))
	bM = base.B2i32(de == gM)
	df = de
	goto cy
cz:
	dg = gN
	goto cA
cB:
	dh = bM
	aa = df
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = m.G1
	if gO == 0 {
		goto cF
	}
	aZ = dh
cG:
	gQ = m.G1
	di = 0
	if base.B2i32(gQ == di)|base.B2i32(aY == di) != 0 {
		goto cH
	}
cI:
	gS = m.G1
	if gS == 0 {
		goto cJ
	}
	a0 = aZ
cK:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(aY == 1) != 0 {
		goto cL
	}
cM:
	gW = m.G1
	if gW == 0 {
		goto cN
	}
	bN = a0
cO:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(aY == 2) != 0 {
		goto cP
	}
cQ:
	g0 = m.G1
	if g0 == 0 {
		goto cR
	}
cS:
	goto cC
cF:
	gP = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	aZ = gP
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn5717(m, am, aZ)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		bP = aZ
		bQ = 0
		goto f
	}
	goto cI
cJ:
	gT = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	a0 = gT
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn5717(m, am, a0)
	a = m.M
	b = m.StepsLeft
	dj = 1
	gV = m.G1
	if gV == dj {
		bP = a0
		bQ = dj
		goto f
	}
	goto cM
cN:
	gX = *(*int32)(unsafe.Add(a, uint32(aa+32)))
	bN = gX
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn5717(m, am, bN)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		bP = bN
		bQ = 2
		goto f
	}
	goto cQ
cR:
	bO = *(*int32)(unsafe.Add(a, uint32(aa)))
	g1 = base.B2i32(bO != 28476544)
	if bO != 28476544 {
		dh = g1
		aa = bO
		goto cE
	}
	goto cS
cD:
	m.StepsLeft = b - 1
	Fn10082(m, 28511208)
	a = m.M
	b = m.StepsLeft
	goto m
aV:
	if ag == 0 {
		goto cT
	}
cU:
	v = base.B2i32(c == 0)
	goto aW
cT:
	he = *(*int32)(unsafe.Add(a, uint32(r+32)))
	hf = *(*int32)(unsafe.Add(a, uint32(he+328)))
	if hf != d {
		S = G
		T = aX
		U = H
		goto b
	}
	goto cU
aX:
	if v != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 25297664
	goto aY
aZ:
	bS = 0
	hi = m.G1
	if hi == 2 {
		goto cV
	}
	dl = bS
	dm = bS
cW:
	hp = m.G1
	if hp == 2 {
		goto cX
	}
	bT = bS
cY:
	hw = m.G1
	if hw == 0 {
		goto cZ
	}
	bU = dl
	a1 = dm
c0:
	hx = m.G1
	if a1 != 0 {
		goto c1
	}
	do = 1
c2:
	if do != 0 {
		goto c3
	}
	ds = bU
	dt = a1
c4:
	hD = m.G1
	if hD == 0 {
		goto c5
	}
	dv = ds
	bW = dt
c6:
	hE = m.G1
	if bW != 0 {
		goto c7
	}
	dw = 1
c8:
	if dw != 0 {
		goto c9
	}
n:
	hT = m.G1
	if hT == 1 {
		f = d
		g = G
		h = v
		i = H
		j = s
		k = z
		l = t
		n = u
		o = 14
		goto a
	}
	goto a0
cV:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 8
	hm = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(dk)))
	ho = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	dl = ho
	dm = hn
	goto cW
o:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = dC
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dB
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = dA
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 8
	goto n
cX:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	bT = hv
	goto cY
cZ:
	dn = *(*int32)(unsafe.Add(a, _consts[69]))
	bU = dn
	a1 = base.B2i32(dn == 0)
	goto c0
c1:
	do = hx
	goto c2
c3:
	an = bU
	dp = a1
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = m.G1
	if hy == 0 {
		goto db
	}
	ao = dp
dc:
	hA = m.G1
	dq = 0
	if base.B2i32(hA == dq)|base.B2i32(bT == dq) != 0 {
		goto dd
	}
de:
	hC = m.G1
	if hC == 0 {
		goto df
	}
	dr = an
dg:
	ds = dr
	dt = ao
	goto c4
db:
	hz = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = hz
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn5715(m, ao)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		dA = an
		dB = ao
		dC = 0
		goto o
	}
	goto de
df:
	bV = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if bV != 0 {
		an = bV
		dp = ao
		goto da
	}
	dr = bV
	goto dg
c5:
	du = *(*int32)(unsafe.Add(a, _consts[70]))
	dv = du
	bW = base.B2i32(du == 0)
	goto c6
c7:
	dw = hE
	goto c8
c9:
	a2 = dv
	dx = bW
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = m.G1
	if hF == 0 {
		goto di
	}
	a3 = dx
dj:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(bT == 1) != 0 {
		goto dk
	}
dl:
	hJ = m.G1
	if hJ == 0 {
		goto dm
	}
dn:
	goto n
di:
	hG = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	a3 = hG
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn5715(m, a3)
	a = m.M
	b = m.StepsLeft
	dy = 1
	hI = m.G1
	if hI == dy {
		dA = a2
		dB = a3
		dC = dy
		goto o
	}
	goto dl
dm:
	dz = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	if dz != 0 {
		a2 = dz
		dx = a3
		goto dh
	}
	goto dn
a1:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25237046
	goto j
a3:
	bX = 0
	hW = m.G1
	if hW == 2 {
		goto do
	}
	dF = bX
	dG = bX
dp:
	h3 = m.G1
	if h3 == 2 {
		goto dq
	}
	bY = bX
dr:
	ia = m.G1
	if ia == 0 {
		goto ds
	}
	bZ = dF
	a4 = dG
dt:
	ib = m.G1
	if a4 != 0 {
		goto du
	}
	dI = 1
dv:
	if dI != 0 {
		goto dw
	}
	dM = bZ
	dN = a4
dx:
	ii = m.G1
	if ii == 0 {
		goto dy
	}
	dP = dM
	b1 = dN
dz:
	ij = m.G1
	if b1 != 0 {
		goto dA
	}
	dQ = 1
dB:
	if dQ != 0 {
		goto dC
	}
p:
	iy = m.G1
	if iy == 1 {
		f = d
		g = G
		h = v
		i = H
		j = s
		k = z
		l = t
		n = u
		o = 15
		goto a
	}
	goto j
do:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 8
	h0 = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(dE)))
	h2 = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	dF = h2
	dG = h1
	goto dp
q:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = dW
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dV
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = dU
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 8
	goto p
dq:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	bY = h9
	goto dr
ds:
	dH = *(*int32)(unsafe.Add(a, _consts[69]))
	bZ = dH
	a4 = base.B2i32(dH == 0)
	goto dt
du:
	dI = ib
	goto dv
dw:
	ap = bZ
	dJ = a4
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = m.G1
	if ic == 0 {
		goto dE
	}
	aq = dJ
dF:
	ie = m.G1
	dK = 0
	if base.B2i32(ie == dK)|base.B2i32(bY == dK) != 0 {
		goto dG
	}
dH:
	ih = m.G1
	if ih == 0 {
		goto dI
	}
	dL = ap
dJ:
	dM = dL
	dN = aq
	goto dx
dE:
	id = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = id
	goto dF
dG:
	m.StepsLeft = b - 1
	Fn5715(m, aq)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		dU = ap
		dV = aq
		dW = 0
		goto q
	}
	goto dH
dI:
	b0 = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	if b0 != 0 {
		ap = b0
		dJ = aq
		goto dD
	}
	dL = b0
	goto dJ
dy:
	dO = *(*int32)(unsafe.Add(a, _consts[70]))
	dP = dO
	b1 = base.B2i32(dO == 0)
	goto dz
dA:
	dQ = ij
	goto dB
dC:
	a5 = dP
	dR = b1
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = m.G1
	if ik == 0 {
		goto dL
	}
	a6 = dR
dM:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(bY == 1) != 0 {
		goto dN
	}
dO:
	io = m.G1
	if io == 0 {
		goto dP
	}
dQ:
	goto p
dL:
	il = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	a6 = il
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn5715(m, a6)
	a = m.M
	b = m.StepsLeft
	dS = 1
	in = m.G1
	if in == dS {
		dU = a5
		dV = a6
		dW = dS
		goto q
	}
	goto dO
dP:
	dT = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	if dT != 0 {
		a5 = dT
		dR = a6
		goto dK
	}
	goto dQ
a4:
	dY = 0
	iA = *(*int32)(unsafe.Add(a, _consts[61]))
	dZ = ag | iA
	if dZ == dY {
		goto dR
	}
	ea = dY
dS:
	ab = ea
	A = base.B2i32(dZ == 0)
	goto a5
dR:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	iB = m.G0
	a7 = iB - 16
	m.G0 = a7
	a8 = *(*int32)(unsafe.Add(a, _consts[60]))
	d0 = *(*int32)(unsafe.Add(a, _consts[61]))
	if d0 != 0 {
		b2 = d0
		goto r
	}
	m.StepsLeft = b - 1
	d1 = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = d1
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(d1+28)))
	if d3 == d2 {
		b2 = d2
		goto r
	}
	iC = *(*int32)(unsafe.Add(a, uint32(d3+12)))
	b2 = iC
r:
	iD = *(*int32)(unsafe.Add(a, uint32(a8+44)))
	if b2 != iD {
		goto dT
	}
dU:
	d8 = a8 + 48
	iF = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = iF + 1
	*(*int32)(unsafe.Add(a, uint32(d8))) = d9
	*(*int32)(unsafe.Add(a, uint32(p+12))) = d9
	m.G0 = a7 + 16
	iG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ea = iG
	goto dS
dT:
	d4 = *(*int32)(unsafe.Add(a, _consts[61]))
	if d4 != 0 {
		b3 = d4
		goto s
	}
	m.StepsLeft = b - 1
	d5 = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = d5
	d6 = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(d5+28)))
	if d7 == d6 {
		b3 = d6
		goto s
	}
	iE = *(*int32)(unsafe.Add(a, uint32(d7+12)))
	b3 = iE
s:
	m.StepsLeft = b - 1
	Fn10081(m, a8+40)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8+44))) = b3
	goto dU
a6:
	m.StepsLeft = b - 1
	Fn11199(m, r)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		f = d
		g = ab
		h = v
		i = A
		j = s
		k = z
		l = t
		n = u
		o = 16
		goto a
	}
	goto a7
a8:
	eb = iJ
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25240721
	goto bb
bc:
	ec = 0
	iL = m.G1
	if iL == 2 {
		goto dV
	}
	ed = ec
dW:
	iS = m.G1
	if iS == 2 {
		goto dX
	}
	ee = ec
dY:
	iZ = m.G1
	if iZ == 0 {
		goto dZ
	}
	b4 = ed
d0:
	i0 = m.G1
	eg = 0
	if base.B2i32(i0 == eg)|base.B2i32(ee == eg) != 0 {
		goto d1
	}
g:
	jc = m.G1
	if jc == 1 {
		f = d
		g = ab
		h = v
		i = A
		j = s
		k = z
		l = t
		n = u
		o = 17
		goto a
	}
	goto bd
dV:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 4
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	ed = iR
	goto dW
d2:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = eh
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	ei = 4
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + ei
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = b4
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + ei
	goto g
dX:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	ee = iY
	goto dY
dZ:
	ef = *(*int32)(unsafe.Add(a, _consts[71]))
	if ef == 0 {
		goto g
	}
	b4 = ef
	goto d0
d1:
	eh = 0
	m.StepsLeft = b - 1
	Fn10041(m, b4, 4966, eh)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		goto d2
	}
	goto g
be:
	if A != 0 {
		goto d3
	}
	if ag != 0 {
		b6 = ab
		goto t
	}
u:
	R = *(*int32)(unsafe.Add(a, _consts[60]))
	jk = *(*int32)(unsafe.Add(a, _consts[61]))
	if jk == 0 {
		goto d4
	}
d5:
	jm = *(*int32)(unsafe.Add(a, uint32(R+584)))
	if jm != 0 {
		S = R
		T = v
		U = A
		goto b
	}
	jn = *(*int32)(unsafe.Add(a, _consts[72]))
	if jn != 0 {
		S = R
		T = v
		U = A
		goto b
	}
	jo = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if jo&1 != 0 {
		S = R
		T = v
		U = A
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(R+32)))
	if ar == 0 {
		b6 = ar
		goto t
	}
	jp = *(*int32)(unsafe.Add(a, uint32(ar+332)))
	if jp != 0 {
		S = ar
		T = v
		U = A
		goto b
	}
	b6 = ar
t:
	if c != 0 {
		goto d6
	}
d7:
	b7 = b6
	goto bf
d3:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ab
	je = *(*int32)(unsafe.Add(a, _consts[61]))
	if je != 0 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, _consts[60]))
	jf = *(*int32)(unsafe.Add(a, uint32(I+184)))
	ej = *(*int32)(unsafe.Add(a, uint32(I+44)))
	if jf != ej {
		goto v
	}
	jg = *(*int32)(unsafe.Add(a, uint32(I+188)))
	jh = *(*int32)(unsafe.Add(a, uint32(I+48)))
	if jg != jh {
		goto v
	}
	m.StepsLeft = b - 1
	Fn10100(m, I, ej)
	a = m.M
	b = m.StepsLeft
v:
	b5 = I + 48
	ji = *(*int32)(unsafe.Add(a, uint32(b5)))
	ek = ji - 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ek
	*(*int32)(unsafe.Add(a, uint32(p+12))) = ek
	jj = *(*int32)(unsafe.Add(a, uint32(b5)))
	if jj == 0 {
		goto d8
	}
d9:
	goto u
d8:
	*(*int32)(unsafe.Add(a, uint32(I+44))) = 0
	m.StepsLeft = b - 1
	Fn10082(m, I+40)
	a = m.M
	b = m.StepsLeft
	goto d9
d4:
	jl = *(*int32)(unsafe.Add(a, uint32(R+24)))
	if jl != 1 {
		S = R
		T = v
		U = A
		goto b
	}
	goto d5
d6:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25196357
	goto d7
bg:
	jr = m.G1
	if jr == 2 {
		goto ea
	}
	b8 = 0
eb:
	jy = m.G1
	el = 0
	if base.B2i32(jy == el)|base.B2i32(b8 == el) != 0 {
		goto ec
	}
ed:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(b8 == 1) != 0 {
		goto ee
	}
w:
	jH = m.G1
	if jH == 1 {
		f = d
		g = b7
		h = v
		i = A
		j = s
		k = z
		l = t
		n = u
		o = 18
		goto a
	}
	goto bh
x:
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = en
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 4
	goto w
ea:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 4
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	b8 = jx
	goto eb
ec:
	m.StepsLeft = b - 1
	Fn5722(m, 28476920)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		en = 0
		goto x
	}
	goto ed
ee:
	m.StepsLeft = b - 1
	Fn5722(m, 28476924)
	a = m.M
	b = m.StepsLeft
	em = 1
	jB = m.G1
	if jB == em {
		en = em
		goto x
	}
	goto w
bi:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	b9 = jJ & 16
	goto bj
bk:
	if b9 != 0 {
		goto e
	}
	if c != 0 {
		goto ef
	}
eg:
	eo = aE + 104
	jL = m.G0
	*(*int32)(unsafe.Add(a, uint32(eo))) = jL - 4
	as = *(*int32)(unsafe.Add(a, uint32(aE+100)))
	ac = *(*int32)(unsafe.Add(a, uint32(eo)))
	jM = base.B2i32(uint32(ac) < uint32(as))
	if uint32(ac) < uint32(as) {
		goto eh
	}
	ca = ac + 4
ei:
	if uint32(ac) < uint32(as) {
		goto ej
	}
	cb = as
ek:
	a9 = base.B2i32(uint32(ca) <= uint32(cb))
	ba = cb
	bb = jM
	cc = ac
	at = ca
	goto bl
ef:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25173709
	goto eg
eh:
	ca = as
	goto ei
ej:
	cb = ac
	goto ek
bm:
	if a9 != 0 {
		ce = a9
		cf = ba
		cg = cc
		goto bv
	}
	ep = at - ba
	eq = ep
	er = ep >> 2
	goto bn
bp:
	jP = *(*int32)(unsafe.Add(a, uint32(au)))
	av = jP
	goto bq
br:
	m.StepsLeft = b - 1
	Fn5719(m, p, av)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		f = av
		g = au
		h = bb
		i = bc
		j = s
		k = at
		l = t
		n = u
		o = 19
		goto a
	}
	goto bs
bt:
	et = au + 4
	cd = bc - 1
	if cd != 0 {
		es = av
		au = et
		bc = cd
		goto bo
	}
	eu = et
	ev = cd
	goto bu
bw:
	m.StepsLeft = b - 1
	Fn12402(m, 2864)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		f = ce
		g = cf
		h = bb
		i = cg
		j = s
		k = at
		l = t
		n = u
		o = 20
		goto a
	}
	goto bx
by:
	ch = *(*int32)(unsafe.Add(a, _consts[74]))
	ew = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(ew) <= uint32(ch) {
		goto e
	}
	ex = ew - ch
	ey = ex
	ez = ch
	eA = ex >> 2
	goto bz
bB:
	jX = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = jX
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn5719(m, p, be)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		f = be
		g = bd
		h = bb
		i = ci
		j = s
		k = at
		l = t
		n = u
		o = 21
		goto a
	}
	goto bE
bF:
	eC = ci - 1
	if eC != 0 {
		eB = be
		bd = bd + 4
		ci = eC
		goto bA
	}
	goto e
bG:
	if c != 0 {
		goto el
	}
em:
	m.G0 = p + 16
	goto bH
el:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25246994
	goto em
}
func Fn6491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, d2, d3, d4, d5, d6, E, d7, d8, d9, ea, eb, ec, ed, ee, ef int32
	var A, F, d, P, cA, cB, aR, cC, V, eg, eh, ei, ej, ek, el, em int32
	var f, en, eo, cD, cE, W, bg, e, ep, w, eq, cF, er, G, es, et int32
	var cG, cH, cI, cJ, eu, bh, aS, aT, ai, aj, ev, ew, cK, ex, ey, cL int32
	var ak, ez, bi, eA, eB, aU, bj, eC, cM, eD, eE, X, Y, Z, aa, ab int32
	var eF, cN, cO, s, r, cP, al, cQ, t, u, eG, cR, aV, c, eH, eI int32
	var cS, cT, cU, cV, eJ, bk, am, eK, cW, eL, cX, eM, eN, bl, eO, an int32
	var eP, eQ, cY, aW, Q, eR, eS, ao, eT, cZ, eU, eV, eW, bm, eX, ap int32
	var eY, eZ, bn, e0, e1, aq, e2, c0, e3, e4, e5, bo, e6, ar, e7, e8 int32
	var bp, c1, e9, bq, as, fa, c2, fb, c3, fc, fd, br, fe, at, ff, fg int32
	var bs, c4, fh, fi, au, ac, fj, c5, fk, fl, fm, bt, fn, av, fo, fp int32
	var bu, fq, fr, aw, fs, c6, ft, fu, fv, bv, fw, ax, fx, fy, bw, c7 int32
	var fz, bx, ay, fA, c8, fB, fC, fD, by, fE, az, fF, fG, bz, c9, fH int32
	var fI, aA, ad, fJ, da, fK, fL, fM, bA, fN, aB, fO, fP, bB, fQ, fR int32
	var aC, fS, db, fT, fU, fV, bC, fW, aD, fX, fY, bD, dc, dd, B, x int32
	var fZ, ae, af, f0, aX, f1, de, f2, f3, f4, f5, f6, bE, f7, f8, f9 int32
	var aY, bF, df, ga, gb, gc, gd, ge, gf, gg, dg, gh, gi, dh, ag, gj int32
	var di, dj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, bG, gv, gw, gx int32
	var gy, gz, dk, bH, bI, aE, aF, gA, dl, bJ, dm, dn, gB, do, bK, dp int32
	var dq, dr, ds, dt, du, bL, bM, aG, bN, bO, bP, gC, dv, dw, C, aZ int32
	var v, y, H, a0, z, gD, bQ, bR, a1, ah, gE, dx, gF, gG, gH, R int32
	var gI, dy, gJ, aH, dz, dA, bS, dB, K, bT, S, L, D, N, T, gK int32
	var a2, gL, gM, bU, gN, gO, gP, gQ, gR, bV, gS, gT, gU, aI, dC, dD int32
	var gV, gW, gX, gY, gZ, g0, g1, dE, g2, dF, g3, a3, a4, g4, dG, bW int32
	var g5, g6, U, g7, bX, dH, g8, dI, dJ, g9, ha, hb, hc, hd, he, bY int32
	var hf, hg, hh, dK, hi, dL, dM, a5, hj, hk, hl, I, hm, dN, hn, ho int32
	var hp, hq, dO, bZ, hr, b0, dP, dQ, dR, a6, a7, a8, a9, ba, bb, aJ int32
	var hs, dS, b1, b2, b3, bc, b4, b5, ht, hu, bd, hv, hw, hx, dT, b6 int32
	var b7, b8, b9, ca, cb, hy, hz, be, hA, hB, hC, aK, aL, aM, aN, aO int32
	var aP, aQ, hD, hE, hF, dU, cc, cd, ce, cf, cg, ch, ci, cj, ck, hG int32
	var hH, bf, hI, hJ, hK, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, hL int32
	var cv, hM, hN, hO, hP, hQ, dV, hR, hS, dW, dX, hT, hU, hV, hW, hX int32
	var hY, hZ, dY, h0, h1, cw, dZ, cx, cy, h2, d0, h3, h4, h5, h6, h7 int32
	var h8, h9, ia, d1, ib, ic, id, ie, ig, ih, cz, ii, ij, ik, g, h int32
	var i, j, k, l, n, o, p, q, il, im, in, io, ip, iq, J, ir int32
	var is, it int32
	var iu int64
	O = 0
	d2 = m.G1
	if d2 == 2 {
		goto m
	}
	A = l0
	F = l1
	d = l2
	P = O
	cA = O
	cB = O
	aR = O
	cC = O
	V = O
n:
	eg = m.G1
	if eg == 2 {
		goto o
	}
	f = O
p:
	en = m.G1
	if en == 0 {
		goto q
	}
	W = cA
	bg = cB
	e = cC
r:
	ep = m.G1
	if ep == 0 {
		goto s
	}
	aS = A
	aT = W
	ai = bg
	aj = aR
t:
	ev = m.G1
	if ev|aS == 0 {
		ak = ai >> 1
		goto u
	}
	ew = m.G1
	cK = 0
	if base.B2i32(ew == cK)|base.B2i32(f == cK) != 0 {
		goto v
	}
	cL = ai
w:
	ak = cL
u:
	ez = m.G1
	if ez == 0 {
		goto x
	}
	aU = aS
	bj = P
y:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
A:
	eE = m.G1
	if eE == 0 {
		goto B
	}
	X = aU
	Y = bj
	Z = aT
	aa = ak
	ab = aj
c:
	eF = m.G1
	if eF == 0 {
		goto C
	}
	cN = ab
	cO = V
D:
	s = X
	r = F
	cP = Y
	al = Z
	cQ = aa
	t = cN
	u = cO
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = m.G1
	if eG == 0 {
		goto F
	}
	aV = cP
	c = cQ
G:
	eH = m.G1
	if eH == 0 {
		goto H
	}
	bk = aV
	am = al
I:
	eK = m.G1
	if am != 0 {
		goto J
	}
	cW = 1
K:
	if cW != 0 {
		goto L
	}
	an = am
M:
	eP = m.G1
	if eP == 0 {
		goto N
	}
	aW = bk
	Q = an
O:
	eR = m.G1
	if eR == 0 {
		goto P
	}
	ao = aW
Q:
	eT = m.G1
	if ao != 0 {
		goto R
	}
	cZ = 1
S:
	if cZ != 0 {
		goto T
	}
	ap = ao
U:
	eY = m.G1
	if eY == 0 {
		goto V
	}
	aq = ap
W:
	e2 = m.G1
	if aq != 0 {
		goto X
	}
	c0 = 1
Y:
	if c0 != 0 {
		goto Z
	}
	ar = aq
aa:
	e7 = m.G1
	if e7 == 0 {
		goto ab
	}
	bq = ar
	as = Q
ac:
	fa = m.G1
	if as != 0 {
		goto ad
	}
	c2 = 1
ae:
	if c2 != 0 {
		goto af
	}
	at = as
ag:
	ff = m.G1
	if ff == 0 {
		goto ah
	}
	au = bq
	ac = at
ai:
	fj = m.G1
	if au != 0 {
		goto aj
	}
	c5 = 1
ak:
	if c5 != 0 {
		goto al
	}
	av = au
am:
	fo = m.G1
	if fo == 0 {
		goto an
	}
	aw = av
ao:
	fs = m.G1
	if aw != 0 {
		goto ap
	}
	c6 = 1
aq:
	if c6 != 0 {
		goto ar
	}
	ax = aw
as:
	fx = m.G1
	if fx == 0 {
		goto at
	}
	bx = ax
	ay = ac
au:
	fA = m.G1
	if ay != 0 {
		goto av
	}
	c8 = 1
aw:
	if c8 != 0 {
		goto ax
	}
	az = ay
ay:
	fF = m.G1
	if fF == 0 {
		goto az
	}
	aA = bx
	ad = az
aA:
	fJ = m.G1
	if aA != 0 {
		goto aB
	}
	da = 1
aC:
	if da != 0 {
		goto aD
	}
	aB = aA
aE:
	fO = m.G1
	if fO == 0 {
		goto aF
	}
	aC = aB
aG:
	fS = m.G1
	if aC != 0 {
		goto aH
	}
	db = 1
aI:
	if db != 0 {
		goto aJ
	}
	aD = aC
aK:
	fX = m.G1
	if fX == 0 {
		goto aL
	}
	dd = aD
aM:
	B = dd
	x = ad
b:
	fZ = m.G1
	if fZ == 0 {
		goto aN
	}
	ae = B
	af = x
d:
	f0 = m.G1
	if f0 == 0 {
		goto aO
	}
	aX = t
aP:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(f == 11) != 0 {
		goto aQ
	}
aR:
	gz = m.G1
	if gz != 0 {
		goto aS
	}
	dk = c
aT:
	bH = ae
	bI = af
	aE = dk
	aF = u
aU:
	gA = m.G1
	if gA == 0 {
		goto aV
	}
	dm = s
	dn = r
aW:
	gB = m.G1
	if gB != 0 {
		goto aX
	}
	if aE == 10 {
		goto aY
	}
	do = aE
aZ:
	bK = 1
	if uint32(aF) <= uint32(bK) {
		goto a0
	}
	dp = aF
a1:
	dq = bK
	dr = do
	ds = dp
	dt = 0
a2:
	du = dn
	bL = dq
	bM = dr
	aG = ds
	bN = aE
	bO = aF
	bP = dt
a3:
	gC = m.G1
	if gC == 0 {
		goto a4
	}
	dw = du
a5:
	C = bP
	aZ = dw
	v = bL
	y = bM
	H = aG
	a0 = bN
	z = bO
a6:
	gD = m.G1
	if gD == 0 {
		goto a7
	}
	a1 = aZ
	ah = a0
a8:
	gE = m.G1
	if a1 != 0 {
		goto a9
	}
	dx = 1
ba:
	if dx != 0 {
		goto bb
	}
bc:
	gH = m.G1
	if gH == 0 {
		goto bd
	}
	K = C
	bT = a1
	S = v
	L = y
	D = H
	N = ah
	T = z
h:
	gK = m.G1
	if gK != 0 {
		goto be
	}
	a2 = base.B2i32(1073741823 < uint32(D))
bf:
	gL = m.G1
	if a2|gL != 0 {
		goto bg
	}
	dM = 1
	a5 = D<<(uint(dM)%32) | dM
bh:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(f == 14) != 0 {
		goto bi
	}
	I = a5
bj:
	hm = m.G1
	if hm != 0 {
		goto bk
	}
	if I&-3 == 0 {
		a6 = K
		a7 = I
		a8 = S
		a9 = L
		ba = N
		bb = T
		aJ = 2
		goto e
	}
	dN = base.B2i32(I&1 == 0)
bl:
	hn = m.G1
	if dN|hn != 0 {
		goto bm
	}
	bZ = I >> 1
bn:
	hr = m.G1
	if hr != 0 {
		goto bo
	}
	if K != 0 {
		goto bp
	}
	b0 = d
bq:
	if bZ&D != 0 {
		goto br
	}
	dP = 0
bs:
	dQ = b0
	dR = dP
bt:
	a6 = dQ
	a7 = I
	a8 = S
	a9 = bZ
	ba = N
	bb = T
	aJ = dR
e:
	hs = m.G1
	if hs == 0 {
		goto bu
	}
	dS = a6
	b1 = a7
	b2 = a8
	b3 = a9
	bc = aJ
	b4 = ba
	b5 = bb
bv:
	ht = m.G1
	if ht == 0 {
		goto bw
	}
	bd = dS
bx:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(f == 16) != 0 {
		goto by
	}
bz:
	hx = m.G1
	if hx == 0 {
		goto bA
	}
	dT = bd
	b6 = b1
	b7 = b2
	b8 = b3
	b9 = bc
	ca = b4
	cb = b5
bB:
	hy = m.G1
	if hy == 0 {
		goto bC
	}
	be = dT
bD:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(f == 17) != 0 {
		goto bE
	}
bF:
	hC = m.G1
	if hC == 0 {
		goto bG
	}
	aK = be
	aL = b6
	aM = b7
	aN = b8
	aO = b9
	aP = ca
	aQ = cb
f:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(f == 18) != 0 {
		goto bH
	}
bI:
	hF = m.G1
	if hF == 0 {
		goto bJ
	}
	dU = aK
	cc = aL
	cd = d
	ce = aM
	cf = aN
	cg = aO
	ch = f
	ci = aP
	cj = e
	ck = aQ
bK:
	hG = m.G1
	if hG == 0 {
		goto bL
	}
	bf = dU
bM:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(ch == 19) != 0 {
		goto bN
	}
bO:
	hK = m.G1
	if hK == 0 {
		goto bP
	}
	cl = bf
	cm = cc
	cn = cd
	co = ce
	cp = cf
	cq = cg
	cr = ch
	cs = ci
	ct = cj
	cu = ck
bQ:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(cr == 20) != 0 {
		goto bR
	}
bS:
	ig = m.G1
	if ig == 0 {
		goto bT
	}
	cz = cl
bU:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(cr == 21) != 0 {
		goto bV
	}
bW:
	ik = m.G1
	if ik == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 36
	d6 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	d8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(E)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(E)+24))
	ed = *(*int32)(unsafe.Add(a, uint32(E)+28))
	ee = *(*int32)(unsafe.Add(a, uint32(E)+32))
	ef = *(*int32)(unsafe.Add(a, uint32(E)+4))
	A = d7
	F = ef
	d = d8
	P = d9
	cA = eb
	cB = ea
	aR = ec
	cC = ed
	V = ee
	goto n
a:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = q
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = p
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 36
	m.StepsLeft = b
	return 0
o:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	f = em
	goto p
q:
	eo = m.G0
	cD = eo - 32
	m.G0 = cD
	cE = 2
	W = cE
	bg = base.B2i32(A != cE)
	e = cD
	goto r
s:
	if bg == 0 {
		goto bY
	}
	cJ = 1
	eu = base.B2i32(0 < A)
	if 0 < A {
		X = A
		Y = cJ
		Z = W
		aa = eu
		ab = aR
		goto c
	}
	C = 0
	aZ = F
	v = cJ
	y = W
	H = 1
	a0 = aR
	z = V
	goto a6
g:
	aS = base.B2i32(w&1 == 0)
	aT = G
	ai = w
	aj = bh
	goto t
bY:
	w = *(*int32)(unsafe.Add(a, uint32(F)))
	eq = base.B2i32(w&255 == 14)
	if w&255 == 14 {
		X = A
		Y = P
		Z = W
		aa = w
		ab = eq
		goto c
	}
	if w == 0 {
		goto i
	}
	if w&3 != 0 {
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	er = base.B2i32(cF&31 == 20)
	if cF&31 == 20 {
		X = A
		Y = P
		Z = W
		aa = w
		ab = er
		goto c
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	es = base.B2i32(G&255 == 14)
	if G&255 == 14 {
		X = A
		Y = P
		Z = G
		aa = w
		ab = es
		goto c
	}
	et = base.B2i32(G == 0)
	if G == 0 {
		bh = et
		goto g
	}
	cG = G & 3
	if cG != 0 {
		bh = cG
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(G)))
	cI = base.B2i32(cH&31 != 20)
	if cH&31 != 20 {
		bh = cI
		goto g
	}
	X = A
	Y = P
	Z = G
	aa = w
	ab = cI
	goto c
v:
	m.StepsLeft = b - 1
	ex = Fn7453(m, ai)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		g = aS
		h = F
		i = d
		j = P
		k = aT
		l = ai
		n = aj
		o = e
		p = V
		q = 0
		goto a
	}
	cL = ex
	goto w
x:
	bi = 0
	if !(bi < ak) {
		eB = *(*int32)(unsafe.Add(a, _consts[17]))
		aU = eB
		bj = bi
		goto y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(F+4)))
	du = F
	bL = bi
	bM = eA
	aG = ak
	bN = aj
	bO = V
	bP = 1
	goto a3
z:
	m.StepsLeft = b - 1
	Fn5082(m, aU, 25375450, 0)
	a = m.M
	b = m.StepsLeft
	cM = 1
	eD = m.G1
	if eD == cM {
		g = aU
		h = F
		i = d
		j = bj
		k = aT
		l = ak
		n = aj
		o = e
		p = V
		q = cM
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cN = 10
	cO = 0
	goto D
F:
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = base.B2i32(cR&255 == 14)
	c = cR
	goto G
H:
	if aV == 0 {
		goto bZ
	}
	cV = aV
b0:
	eJ = *(*int32)(unsafe.Add(a, _consts[76]))
	bk = cV
	am = eJ
	goto I
bZ:
	eI = base.B2i32(c == 0)
	if c == 0 {
		ae = eI
		af = al
		goto d
	}
	cS = c & 3
	if cS != 0 {
		ae = cS
		af = al
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	cU = base.B2i32(cT&31 != 20)
	if cT&31 != 20 {
		ae = cU
		af = al
		goto d
	}
	cV = cU
	goto b0
J:
	cW = eK
	goto K
L:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 2) != 0 {
		goto b1
	}
	bl = am
b2:
	eO = m.G1
	if eO == 0 {
		goto b3
	}
b4:
	an = bl
	goto M
b1:
	cX = 1
	m.StepsLeft = b - 1
	eM = Fn9994(m, 25221232, cX)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == cX {
		g = s
		h = r
		i = d
		j = bk
		k = am
		l = c
		n = t
		o = e
		p = u
		q = 2
		goto a
	}
	bl = eM
	goto b2
b3:
	*(*int32)(unsafe.Add(a, _consts[76])) = bl
	goto b4
N:
	if an&1 != 0 {
		goto b5
	}
	m.StepsLeft = b - 1
	eQ = Fn10002(m, an)
	a = m.M
	b = m.StepsLeft
	cY = eQ
b6:
	aW = base.B2i32(cY == c)
	Q = 1
	goto O
b5:
	cY = an<<8 | 14
	goto b6
P:
	if aW != 0 {
		B = aW
		x = Q
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, _consts[77]))
	ao = eS
	goto Q
R:
	cZ = eT
	goto S
T:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(f == 3) != 0 {
		goto b7
	}
	bm = ao
b8:
	eX = m.G1
	if eX == 0 {
		goto b9
	}
ca:
	ap = bm
	goto U
b7:
	m.StepsLeft = b - 1
	eV = Fn9994(m, 25294349, 4)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		g = s
		h = r
		i = d
		j = ao
		k = Q
		l = c
		n = t
		o = e
		p = u
		q = 3
		goto a
	}
	bm = eV
	goto b8
b9:
	*(*int32)(unsafe.Add(a, _consts[77])) = bm
	goto ca
V:
	if ap&1 != 0 {
		goto cb
	}
	m.StepsLeft = b - 1
	eZ = Fn10002(m, ap)
	a = m.M
	b = m.StepsLeft
	bn = eZ
cc:
	e0 = base.B2i32(bn == c)
	if bn == c {
		B = e0
		x = Q
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[78]))
	aq = e1
	goto W
cb:
	bn = ap<<8 | 14
	goto cc
X:
	c0 = e2
	goto Y
Z:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(f == 4) != 0 {
		goto cd
	}
	bo = aq
ce:
	e6 = m.G1
	if e6 == 0 {
		goto cf
	}
cg:
	ar = bo
	goto aa
cd:
	m.StepsLeft = b - 1
	e4 = Fn9994(m, 25273054, 8)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		g = s
		h = r
		i = d
		j = aq
		k = Q
		l = c
		n = t
		o = e
		p = u
		q = 4
		goto a
	}
	bo = e4
	goto ce
cf:
	*(*int32)(unsafe.Add(a, _consts[78])) = bo
	goto cg
ab:
	if ar&1 != 0 {
		goto ch
	}
	m.StepsLeft = b - 1
	e8 = Fn10002(m, ar)
	a = m.M
	b = m.StepsLeft
	bp = e8
ci:
	c1 = base.B2i32(bp == c)
	if bp == c {
		B = c1
		x = Q
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[79]))
	bq = c1
	as = e9
	goto ac
ch:
	bp = ar<<8 | 14
	goto ci
ad:
	c2 = fa
	goto ae
af:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(f == 5) != 0 {
		goto cj
	}
	br = as
ck:
	fe = m.G1
	if fe == 0 {
		goto cl
	}
cm:
	at = br
	goto ag
cj:
	c3 = 1
	m.StepsLeft = b - 1
	fc = Fn9994(m, 25172596, c3)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == c3 {
		g = s
		h = r
		i = d
		j = bq
		k = as
		l = c
		n = t
		o = e
		p = u
		q = 5
		goto a
	}
	br = fc
	goto ck
cl:
	*(*int32)(unsafe.Add(a, _consts[79])) = br
	goto cm
ah:
	if at&1 != 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	fg = Fn10002(m, at)
	a = m.M
	b = m.StepsLeft
	bs = fg
co:
	c4 = 2
	fh = base.B2i32(bs == c)
	if bs == c {
		B = fh
		x = c4
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, _consts[80]))
	au = fi
	ac = c4
	goto ai
cn:
	bs = at<<8 | 14
	goto co
aj:
	c5 = fj
	goto ak
al:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 6) != 0 {
		goto cp
	}
	bt = au
cq:
	fn = m.G1
	if fn == 0 {
		goto cr
	}
cs:
	av = bt
	goto am
cp:
	m.StepsLeft = b - 1
	fl = Fn9994(m, 25258517, 5)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		g = s
		h = r
		i = d
		j = au
		k = ac
		l = c
		n = t
		o = e
		p = u
		q = 6
		goto a
	}
	bt = fl
	goto cq
cr:
	*(*int32)(unsafe.Add(a, _consts[80])) = bt
	goto cs
an:
	if av&1 != 0 {
		goto ct
	}
	m.StepsLeft = b - 1
	fp = Fn10002(m, av)
	a = m.M
	b = m.StepsLeft
	bu = fp
cu:
	fq = base.B2i32(bu == c)
	if bu == c {
		B = fq
		x = ac
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, _consts[81]))
	aw = fr
	goto ao
ct:
	bu = av<<8 | 14
	goto cu
ap:
	c6 = fs
	goto aq
ar:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(f == 7) != 0 {
		goto cv
	}
	bv = aw
cw:
	fw = m.G1
	if fw == 0 {
		goto cx
	}
cy:
	ax = bv
	goto as
cv:
	m.StepsLeft = b - 1
	fu = Fn9994(m, 25270480, 8)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		g = s
		h = r
		i = d
		j = aw
		k = ac
		l = c
		n = t
		o = e
		p = u
		q = 7
		goto a
	}
	bv = fu
	goto cw
cx:
	*(*int32)(unsafe.Add(a, _consts[81])) = bv
	goto cy
at:
	if ax&1 != 0 {
		goto cz
	}
	m.StepsLeft = b - 1
	fy = Fn10002(m, ax)
	a = m.M
	b = m.StepsLeft
	bw = fy
cA:
	c7 = base.B2i32(bw == c)
	if bw == c {
		B = c7
		x = ac
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, _consts[82]))
	bx = c7
	ay = fz
	goto au
cz:
	bw = ax<<8 | 14
	goto cA
av:
	c8 = fA
	goto aw
ax:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(f == 8) != 0 {
		goto cB
	}
	by = ay
cC:
	fE = m.G1
	if fE == 0 {
		goto cD
	}
cE:
	az = by
	goto ay
cB:
	m.StepsLeft = b - 1
	fC = Fn9994(m, 25171869, 2)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		g = s
		h = r
		i = d
		j = bx
		k = ay
		l = c
		n = t
		o = e
		p = u
		q = 8
		goto a
	}
	by = fC
	goto cC
cD:
	*(*int32)(unsafe.Add(a, _consts[82])) = by
	goto cE
az:
	if az&1 != 0 {
		goto cF
	}
	m.StepsLeft = b - 1
	fG = Fn10002(m, az)
	a = m.M
	b = m.StepsLeft
	bz = fG
cG:
	c9 = 3
	fH = base.B2i32(bz == c)
	if bz == c {
		B = fH
		x = c9
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, _consts[83]))
	aA = fI
	ad = c9
	goto aA
cF:
	bz = az<<8 | 14
	goto cG
aB:
	da = fJ
	goto aC
aD:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(f == 9) != 0 {
		goto cH
	}
	bA = aA
cI:
	fN = m.G1
	if fN == 0 {
		goto cJ
	}
cK:
	aB = bA
	goto aE
cH:
	m.StepsLeft = b - 1
	fL = Fn9994(m, 25258483, 10)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		g = s
		h = r
		i = d
		j = aA
		k = ad
		l = c
		n = t
		o = e
		p = u
		q = 9
		goto a
	}
	bA = fL
	goto cI
cJ:
	*(*int32)(unsafe.Add(a, _consts[83])) = bA
	goto cK
aF:
	if aB&1 != 0 {
		goto cL
	}
	m.StepsLeft = b - 1
	fP = Fn10002(m, aB)
	a = m.M
	b = m.StepsLeft
	bB = fP
cM:
	fQ = base.B2i32(bB == c)
	if bB == c {
		B = fQ
		x = ad
		goto b
	}
	fR = *(*int32)(unsafe.Add(a, _consts[84]))
	aC = fR
	goto aG
cL:
	bB = aB<<8 | 14
	goto cM
aH:
	db = fS
	goto aI
aJ:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(f == 10) != 0 {
		goto cN
	}
	bC = aC
cO:
	fW = m.G1
	if fW == 0 {
		goto cP
	}
cQ:
	aD = bC
	goto aK
cN:
	m.StepsLeft = b - 1
	fU = Fn9994(m, 25270454, 17)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		g = s
		h = r
		i = d
		j = aC
		k = ad
		l = c
		n = t
		o = e
		p = u
		q = 10
		goto a
	}
	bC = fU
	goto cO
cP:
	*(*int32)(unsafe.Add(a, _consts[84])) = bC
	goto cQ
aL:
	if aD&1 != 0 {
		goto cR
	}
	m.StepsLeft = b - 1
	fY = Fn10002(m, aD)
	a = m.M
	b = m.StepsLeft
	bD = fY
cS:
	dc = base.B2i32(bD != c)
	if bD != c {
		dS = s
		b1 = r
		b2 = dc
		b3 = ad
		bc = c
		b4 = t
		b5 = u
		goto bv
	}
	dd = dc
	goto aM
cR:
	bD = aD<<8 | 14
	goto cS
aN:
	bH = B
	bI = x
	aE = t
	aF = x | u
	goto aU
aO:
	if t != 10 {
		dT = s
		b6 = r
		b7 = ae
		b8 = af
		b9 = c
		ca = t
		cb = u
		goto bB
	}
	aX = e + 16
	goto aP
aQ:
	de = 0
	f2 = m.G1
	if f2 == 2 {
		goto cT
	}
	aY = aX
	bF = c
	df = de
cU:
	ga = m.G1
	if ga == 2 {
		goto cV
	}
	dg = de
cW:
	gh = m.G1
	if gh == 0 {
		goto cX
	}
	ag = df
cY:
	gj = m.G1
	di = 0
	if base.B2i32(gj == di)|base.B2i32(dg == di) != 0 {
		goto cZ
	}
c0:
	gl = m.G1
	if gl == 0 {
		goto c1
	}
j:
	gy = m.G1
	if gy == 1 {
		g = s
		h = r
		i = d
		j = ae
		k = af
		l = c
		n = aX
		o = e
		p = u
		q = 11
		goto a
	}
	goto aR
cT:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 12
	f6 = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	f8 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	aY = f7
	bF = f8
	df = f9
	goto cU
c2:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aY
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = ag
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 12
	goto j
cV:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	dg = gg
	goto cW
cX:
	gi = m.G0
	dh = gi - 16
	m.G0 = dh
	ag = dh
	goto cY
cZ:
	dj = 1
	m.StepsLeft = b - 1
	Fn10383(m, ag, bF, dj)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == dj {
		goto c2
	}
	goto c0
c1:
	gm = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	iu = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = iu
	gn = base.I32_div_s(gm, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = base.I64_extend_i32_s(gn)
	m.G0 = ag + 16
	goto j
aS:
	dk = aX
	goto aT
aV:
	dl = r + 4
	bJ = s - 1
	if bJ != 0 {
		s = bJ
		r = dl
		cP = bH
		al = bI
		cQ = c
		t = aE
		u = aF
		goto E
	}
	dm = bJ
	dn = dl
	goto aW
aX:
	dq = bH
	dr = bI
	ds = c
	dt = dm
	goto a2
aY:
	do = 2
	goto aZ
a0:
	dp = bK
	goto a1
a4:
	dv = base.B2i32(aG&1 == 0)
	if aG&1 == 0 {
		K = bP
		bT = dv
		S = bL
		L = bM
		D = aG
		N = bN
		T = bO
		goto h
	}
	dw = dv
	goto a5
a7:
	if d == 0 {
		aK = C
		aL = aZ
		aM = v
		aN = y
		aO = H
		aP = a0
		aQ = z
		goto f
	}
	if d&3 != 0 {
		aK = C
		aL = aZ
		aM = v
		aN = y
		aO = H
		aP = a0
		aQ = z
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = bQ & 2048
	if bR != 0 {
		aK = C
		aL = bQ
		aM = v
		aN = y
		aO = H
		aP = bR
		aQ = z
		goto f
	}
	a1 = base.B2i32(bQ&16415 != 16389)
	ah = bR
	goto a8
a9:
	dx = gE
	goto ba
bb:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(f == 12) != 0 {
		goto c3
	}
c4:
	goto bc
c3:
	m.StepsLeft = b - 1
	Fn9565(m, d)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		g = C
		h = a1
		i = d
		j = v
		k = y
		l = H
		n = ah
		o = e
		p = z
		q = 12
		goto a
	}
	goto c4
bd:
	R = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if R == 0 {
		dU = C
		cc = R
		cd = d
		ce = v
		cf = y
		cg = H
		ch = f
		ci = ah
		cj = e
		ck = z
		goto bK
	}
	gI = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if gI < 0 {
		cl = C
		cm = R
		cn = d
		co = v
		cp = y
		cq = H
		cr = f
		cs = ah
		ct = e
		cu = z
		goto bQ
	}
	if v != 0 {
		goto c5
	}
	dy = 3
c6:
	gJ = *(*int32)(unsafe.Add(a, uint32(R+96)))
	if gJ != 0 {
		a6 = C
		a7 = R
		a8 = v
		a9 = y
		ba = ah
		bb = z
		aJ = dy
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(R+56)))
	dz = base.B2i32(aH == 0)
	if aH == 0 {
		K = C
		bT = aH
		S = v
		L = y
		D = H
		N = dz
		T = z
		goto h
	}
	dA = 6
	if aH != 0 {
		goto c7
	}
	bS = dA
c8:
	if v != 0 {
		goto c9
	}
	dB = bS
da:
	a6 = bS
	a7 = aH
	a8 = v
	a9 = y
	ba = dz
	bb = z
	aJ = dB
	goto e
c5:
	dy = 6
	goto c6
c7:
	bS = 3
	goto c8
c9:
	dB = dA
	goto da
be:
	a2 = bT
	goto bf
bg:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(f == 13) != 0 {
		goto db
	}
	dL = a2
dc:
	a5 = dL
	goto bh
db:
	bU = 0
	gN = m.G1
	if gN == 2 {
		goto dd
	}
	aI = D
	dC = bU
	dD = bU
de:
	gV = m.G1
	if gV == 2 {
		goto df
	}
	dE = bU
dg:
	g2 = m.G1
	if g2 == 0 {
		goto dh
	}
	a3 = dC
	a4 = dD
di:
	g4 = m.G1
	dG = 0
	if base.B2i32(g4 == dG)|base.B2i32(dE == dG) != 0 {
		goto dj
	}
	U = a3
dk:
	g7 = m.G1
	if g7 == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hi = m.G1
	if hi == 1 {
		g = K
		h = a2
		i = d
		j = S
		k = L
		l = D
		n = N
		o = e
		p = T
		q = 13
		goto a
	}
	dL = dK
	goto dc
dd:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 12
	gR = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(bV)))
	gT = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	aI = gS
	dC = gT
	dD = gU
	goto de
dm:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aI
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = a4
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	dK = 0
	goto k
df:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	dE = g1
	goto dg
dh:
	dF = aI >> 31
	g3 = *(*int32)(unsafe.Add(a, _consts[16]))
	a3 = g3
	a4 = dF ^ aI - dF
	goto di
dj:
	bW = 1
	m.StepsLeft = b - 1
	g5 = Fn4220(m, a3, bW, bW)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == bW {
		goto dm
	}
	U = g5
	goto dk
dl:
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if bX&16384 != 0 {
		goto dn
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(U+16)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = a4
	dI = bX
	dJ = 1
do:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = dJ
	if aI < 0 {
		goto dp
	}
dq:
	dK = U
	goto k
dn:
	dH = bX&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(U))) = dH
	dI = dH
	dJ = a4
	goto do
dp:
	*(*int32)(unsafe.Add(a, uint32(U))) = dI & -8193
	goto dq
bi:
	m.StepsLeft = b - 1
	hk = Fn6314(m, d, a5, L)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		g = K
		h = a5
		i = d
		j = S
		k = L
		l = D
		n = N
		o = e
		p = T
		q = 14
		goto a
	}
	I = hk
	goto bj
bk:
	dN = N
	goto bl
bm:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(f == 15) != 0 {
		goto dr
	}
	dO = L
ds:
	bZ = dO
	goto bn
dr:
	m.StepsLeft = b - 1
	hp = Fn7453(m, I)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		g = K
		h = I
		i = d
		j = S
		k = L
		l = D
		n = N
		o = e
		p = T
		q = 15
		goto a
	}
	dO = hp
	goto ds
bo:
	dQ = K
	dR = D
	goto bt
bp:
	b0 = I
	goto bq
br:
	dP = b0
	goto bs
bu:
	m.G0 = e + 32
	m.StepsLeft = b
	return aJ
bw:
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	hu = *(*int32)(unsafe.Add(a, _consts[17]))
	bd = hu
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5082(m, bd, 25387936, e)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		g = bd
		h = b1
		i = d
		j = b2
		k = b3
		l = bc
		n = b4
		o = e
		p = b5
		q = 16
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	hz = *(*int32)(unsafe.Add(a, _consts[17]))
	be = hz
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5082(m, be, 25279221, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		g = be
		h = b6
		i = d
		j = b7
		k = b8
		l = b9
		n = ca
		o = e
		p = cb
		q = 17
		goto a
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	Fn5226(m, d)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		g = aK
		h = aL
		i = d
		j = aM
		k = aN
		l = aO
		n = aP
		o = e
		p = aQ
		q = 18
		goto a
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	hH = *(*int32)(unsafe.Add(a, _consts[85]))
	bf = hH
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn5082(m, bf, 25238427, 0)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		g = bf
		h = cc
		i = cd
		j = ce
		k = cf
		l = cg
		n = ci
		o = cj
		p = ck
		q = 19
		goto a
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	cv = 0
	hM = m.G1
	if hM == 2 {
		goto dt
	}
	dW = cv
	dX = cv
du:
	hT = m.G1
	if hT == 2 {
		goto dv
	}
	dY = cv
dw:
	h0 = m.G1
	if h0 == 0 {
		goto dx
	}
	cx = dW
	cy = dX
dy:
	h2 = m.G1
	d0 = 0
	if base.B2i32(h2 == d0)|base.B2i32(dY == d0) != 0 {
		goto dz
	}
dA:
	h4 = m.G1
	if h4 == 0 {
		goto dB
	}
l:
	ie = m.G1
	if ie == 1 {
		g = cl
		h = cm
		i = cn
		j = co
		k = cp
		l = cq
		n = cs
		o = ct
		p = cu
		q = 20
		goto a
	}
	goto bS
dt:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 8
	hQ = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(dV)))
	hS = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	dW = hS
	dX = hR
	goto du
dC:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = 0
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = cy
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = cx
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 8
	goto l
dv:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	dY = hZ
	goto dw
dx:
	h1 = m.G0
	cw = h1 - 16
	m.G0 = cw
	m.StepsLeft = b - 1
	dZ = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = dZ
	cx = dZ
	cy = cw
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn10193(m, cx)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		goto dC
	}
	goto dA
dB:
	m.G0 = cy + 16
	goto l
bT:
	ih = *(*int32)(unsafe.Add(a, _consts[85]))
	cz = ih
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn5082(m, cz, 27754544, 0)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		g = cz
		h = cm
		i = cn
		j = co
		k = cp
		l = cq
		n = cs
		o = ct
		p = cu
		q = 21
		goto a
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, iX, iY, iZ, i0, i1, E, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, jd, w, aX, F, eE, eF, eG, eH, eI, eJ, eK, ac, P, je int32
	var jf, jg, jh, ji, jj, jk, c, jl, jm, eL, eM, jn, eN, jo, jp, t int32
	var av, Q, L, aw, D, N, jq, eO, eP, jr, js, jt, ju, ax, jv, eQ int32
	var jw, jx, jy, jz, jA, eR, jB, jC, aY, eS, jD, cm, jE, jF, jG, jH int32
	var jI, jJ, jK, jL, eT, jM, jN, cn, jO, eU, eV, eW, jP, jQ, eX, jR int32
	var jS, jT, jU, jV, jW, eY, jX, jY, jZ, eZ, e0, j0, x, j1, V, j2 int32
	var aZ, j3, e1, j4, a0, R, j5, e2, j6, j7, j8, j9, ka, e3, kb, kc int32
	var a1, e4, kd, ke, kf, kg, kh, ki, kj, e5, kk, kl, co, km, e6, kn int32
	var ko, e7, kp, kq, kr, ks, kt, ku, kv, e8, kw, kx, ky, e9, kz, cp int32
	var kA, fa, a2, cq, kB, fb, fc, ay, ad, cr, fd, ae, fe, kC, kD, ff int32
	var cs, kE, kF, kG, fg, kH, kI, a3, az, af, kJ, fh, kK, kL, kM, kN int32
	var kO, a4, kP, kQ, kR, kS, a5, ct, cu, fi, kT, kU, kV, kW, kX, kY int32
	var kZ, fj, k0, k1, cv, k2, fk, k3, k4, fl, k5, k6, k7, k8, k9, la int32
	var lb, a6, lc, ld, le, fm, lf, a7, lg, lh, li, fn, lj, fo, a8, a9 int32
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, lk, fA, fB, fC, cw int32
	var cx, cy, fD, r, s, ll, lm, fE, cz, ba, q, ln, fF, S, fG, fH int32
	var fI, fJ, lo, bb, aA, fK, lp, fL, bc, cA, bd, be, lq, bf, cB, fM int32
	var lr, ls, fN, lt, fO, lu, bg, W, aB, X, lv, aC, lw, cC, lx, ly int32
	var lz, lA, lB, ag, lC, lD, lE, lF, lG, lH, bh, bi, cD, bj, aD, fP int32
	var lI, lJ, lK, lL, lM, lN, lO, cE, lP, lQ, fQ, lR, lS, ah, fR, lT int32
	var lU, fS, lV, lW, cF, lX, lY, lZ, cG, cH, cI, l3, cJ, l4, l5, l6 int32
	var fT, fU, fV, fW, fX, l7, l8, l9, ma, mb, mc, ai, md, me, mf, mg int32
	var mh, fY, mi, bk, mj, cK, mk, ml, mm, mn, mo, aj, mp, mq, mr, ms int32
	var mt, mu, bl, bm, cL, bn, aE, fZ, mv, mw, mx, my, mz, mA, mB, cM int32
	var mC, mD, f0, mE, mF, ak, f1, mG, mH, f2, mI, mJ, cN, mK, mL, mM int32
	var cO, cP, cQ, mN, cR, mO, mP, mQ, f3, f4, f5, f6, f7, mR, mS, mT int32
	var mU, mV, mW, al, mX, mY, mZ, m0, cS, m1, cT, f8, f9, am, J, u int32
	var v, m2, m3, bo, m4, ga, m5, cU, K, m6, cV, m7, m8, m9, na, nb int32
	var gb, nc, nd, cW, cX, ne, nf, ng, nh, ni, nj, nk, cY, nl, gc, nm int32
	var nn, aF, no, np, nq, gd, nr, ge, ns, gf, gg, nt, nu, nv, nw, nx int32
	var ny, gh, nz, nA, nB, gi, nC, aG, nD, nE, bp, nF, gj, nG, nH, nI int32
	var nJ, nK, bq, nL, nM, nN, nO, cZ, br, bs, gk, nP, nQ, nR, nS, nT int32
	var nU, nV, c0, nW, nX, gl, aH, nY, gm, nZ, n0, c1, n1, c2, n2, c3 int32
	var n3, n4, gn, n5, gp, gq, n6, n7, n8, n9, oa, ob, bt, oc, od, oe int32
	var gr, of, c4, og, z, A, oh, bu, oi, oj, ok, ol, om, c5, on, oo int32
	var op, gs, c6, c7, oq, bv, or, os, ot, ou, ov, ow, ox, c8, oy, gt int32
	var oz, oA, c9, oB, gu, da, db, oC, oD, oE, oF, oG, bw, oH, oI, gv int32
	var oJ, gw, gx, oK, gy, gz, gA, gB, oL, oM, oN, oO, oP, oQ, dc, oR int32
	var oS, oT, gC, oU, an, oV, oW, aI, oX, oY, oZ, o0, o1, o2, o3, Y int32
	var o4, o5, o6, o7, o8, o9, pa, pb, gD, pc, pd, gE, dd, pe, de, gF int32
	var df, dg, pf, gG, pg, gH, aJ, ph, pi, pj, pk, pl, gI, pm, pn, po int32
	var pp, pq, dh, pr, bx, ps, gJ, gK, gL, gM, by, aK, pt, pu, pv, G int32
	var pw, px, aL, gN, py, di, pz, pA, pB, pC, pD, gO, pE, pF, dj, gP int32
	var pG, dk, pH, pI, pJ, pK, pL, pM, pN, pO, gQ, pP, pQ, dl, pR, gR int32
	var pS, pT, dm, pU, pV, pW, pX, pY, pZ, gS, p0, p1, p2, gT, p3, dn int32
	var p4, bz, p5, p6, p7, bA, p8, gU, p9, qa, qb, qc, qd, gV, qe, qf int32
	var bB, gW, qg, do, qh, qi, qj, qk, ql, qm, qn, qo, gX, qp, qq, dp int32
	var qr, gY, gZ, g0, qs, qt, g1, qu, qv, qw, qx, qy, qz, g2, qA, qB int32
	var qC, g3, qD, g4, g5, bC, qE, qF, qG, O, B, qH, g6, qI, qJ, qK int32
	var qL, qM, bD, qN, qO, qP, qQ, bE, dq, dr, g7, qR, qS, qT, qU, qV int32
	var qW, qX, g8, qY, qZ, ds, q0, g9, q1, q2, ha, q3, q4, q5, q6, q7 int32
	var q8, q9, bF, ra, rb, rc, hb, rd, T, re, rf, rg, Z, rh, ri, bG int32
	var rj, hc, rk, rl, rm, rn, ro, dt, rp, rq, rr, du, dv, hd, rs, rt int32
	var ru, rv, rw, rx, ry, dw, rz, rA, aM, rB, bH, bI, rC, he, rD, rE int32
	var hf, rF, bJ, rG, dx, rH, rI, hg, rJ, hh, hi, rK, rL, rM, rN, rO int32
	var rP, dy, rQ, rR, rS, hj, rT, aa, rU, hk, hl, hm, rV, hn, rW, rX int32
	var aN, ao, dz, ap, rY, ho, rZ, r0, r1, r2, r3, bK, r4, r5, r6, r7 int32
	var bL, dA, dB, hp, r8, r9, sa, sb, sc, sd, se, hq, sf, sg, dC, sh int32
	var hr, si, sj, hs, sk, sl, sm, sn, so, sp, sq, bM, sr, ss, st, ht int32
	var su, aO, sv, sw, sx, bN, sy, sz, sA, sB, sC, sD, dD, sE, sF, sG int32
	var bO, dE, bP, sH, sI, sJ, sK, sL, sM, sN, dF, sO, hu, sP, sQ, sR int32
	var hv, sS, sT, hw, sU, sV, sW, sX, sY, sZ, dG, s0, s1, s2, hx, s3 int32
	var hy, s4, hz, dH, aP, aq, aQ, s5, s6, aR, s7, hA, s8, s9, ta, tb int32
	var tc, dI, td, te, tf, dJ, dK, hB, tg, th, ti, tj, tk, tl, tm, dL int32
	var tn, to, aS, tp, bQ, bR, tq, hC, tr, ts, hD, tt, bS, tu, dM, tv int32
	var tw, hE, tx, hF, hG, ty, tz, tA, tB, tC, tD, dN, tE, tF, tG, hH int32
	var tH, ar, tI, tJ, tK, bT, tL, hI, tM, tN, tO, tP, tQ, dO, tR, tS int32
	var tT, bU, dP, bV, tU, tV, tW, tX, tY, tZ, t0, dQ, t1, hJ, t2, t3 int32
	var t4, hK, t5, t6, hL, t7, t8, t9, ua, ub, uc, dR, ud, ue, uf, hM int32
	var ug, hN, uh, hO, dS, dT, bW, dU, ui, uj, bX, uk, hP, ul, um, un int32
	var uo, up, dV, uq, ur, us, dW, dX, hQ, ut, uu, uv, uw, ux, uy, uz int32
	var dY, uA, uB, aT, uC, bY, bZ, uD, hR, uE, uF, hS, uG, b0, uH, dZ int32
	var uI, uJ, hT, uK, hU, hV, uL, uM, uN, uO, uP, uQ, d0, uR, uS, uT int32
	var hW, uU, d1, uV, hX, d2, d3, b1, d4, uW, uX, b2, uY, hY, uZ, u0 int32
	var u1, u2, u3, d5, u4, u5, u6, d6, d7, hZ, u7, u8, u9, va, vb, vc int32
	var vd, d8, ve, vf, aU, vg, b3, b4, vh, h0, vi, vj, h1, vk, b5, vl int32
	var d9, vm, vn, h2, vo, h3, h4, vp, vq, vr, vs, vt, vu, ea, vv, vw int32
	var vx, h5, vy, eb, vz, y, h6, h7, C, as, h8, vA, vB, ec, b6, h9 int32
	var ia, ib, ic, vC, vD, ed, id, b7, b8, ab, vE, vF, vG, ee, vH, ie int32
	var at, ef, eg, au, vI, ig, vJ, vK, vL, vM, vN, ih, vO, vP, b9, ca int32
	var vQ, vR, vS, vT, vU, vV, vW, ii, vX, vY, vZ, ij, ik, v0, il, v1 int32
	var v2, v3, v4, v5, v6, v7, v8, v9, wa, im, wb, wc, wd, in, we, cb int32
	var wf, wg, wh, cc, aV, wi, wj, wk, wl, wm, wn, eh, wo, wp, wq, cd int32
	var ei, ej, wr, ws, wt, wu, wv, ww, wx, wy, io, ip, wz, wA, iq, wB int32
	var wC, wD, wE, wF, wG, wH, ek, wI, wJ, wK, ir, wL, el, wM, is, ce int32
	var it, em, iu, iv, wN, iw, en, eo, cf, ep, eq, er, es, wO, wP, cg int32
	var wQ, ix, wR, wS, wT, wU, wV, et, wW, wX, wY, eu, ev, iy, wZ, w0 int32
	var w1, w2, w3, w4, w5, ew, w6, w7, aW, w8, ch, ci, w9, iz, xa, xb int32
	var iA, xc, cj, xd, ex, xe, xf, iB, xg, iC, iD, xh, xi, xj, xk, xl int32
	var xm, ey, xn, xo, xp, iE, xq, ez, xr, eA, ck, iF, iG, iH, iI, iJ int32
	var iK, iL, iM, iN, xs, xt, xu, xv, xw, xx, xy, iO, xz, xA, eB, cl int32
	var xB, xC, xD, xE, xF, xG, xH, iP, xI, xJ, iQ, xK, iR, xL, xM, xN int32
	var xO, xP, xQ, xR, xS, iS, xT, xU, xV, xW, xX, eC, eD, xY, xZ, iT int32
	var U, x0, d, e, f, g, h, i, j, k, l, n, o, p, x1, x2 int32
	var x3, x4, x5, x6, H, x7, x8, x9 int32
	var ya, iU, iV, iW int64
	_, _, _, _, _ = lq, l4, mO, sR, t4
	I = 0
	iX = m.G1
	if iX == 2 {
		goto Q
	}
	w = l0
	aX = l1
	F = l2
	eE = I
	eF = I
	eG = I
	eH = I
	eI = I
	eJ = I
	eK = I
	ac = I
	P = I
R:
	je = m.G1
	if je == 2 {
		goto S
	}
	c = I
T:
	jl = m.G1
	if jl == 0 {
		goto U
	}
	t = eE
	av = eF
	Q = eG
	L = eH
	aw = eI
	D = eJ
	N = eK
V:
	jq = m.G1
	eO = 0
	if base.B2i32(jq == eO)|base.B2i32(c == eO) != 0 {
		goto W
	}
X:
	js = m.G1
	if js == 0 {
		goto Y
	}
	ax = aX
Z:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(c == 1) != 0 {
		goto aa
	}
	x = av
ab:
	j1 = m.G1
	if j1 != 0 {
		goto ac
	}
	V = base.B2i32(x == 0)
ad:
	j2 = m.G1
	if j2 == 0 {
		goto ae
	}
	aZ = ax
af:
	j3 = m.G1
	if j3 == 0 {
		goto ag
	}
	a0 = aZ
	R = ac
ah:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(c == 2) != 0 {
		goto ai
	}
	cp = a0
aj:
	kA = m.G1
	if kA == 0 {
		goto ak
	}
	a2 = cp
	cq = Q
al:
	kB = m.G1
	if kB == 0 {
		goto am
	}
	fb = a2
	fc = V
	ay = P
an:
	ad = fb
	cr = cq
	fd = L
	ae = fc
	fe = N
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = m.G1
	if kC == 0 {
		goto ap
	}
	a3 = cr
	az = fd
	af = fe
aq:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(c == 3) != 0 {
		goto ar
	}
	a7 = a3
as:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(c == 4) != 0 {
		goto at
	}
	fn = a7
au:
	lj = m.G1
	if lj == 0 {
		goto av
	}
	fq = ad
	fr = fn
	fs = az
	ft = ae
aw:
	fu = fq
	fv = fr
	fw = fs
	fx = ft
	fy = af
	fz = ay
ax:
	lk = m.G1
	if lk == 0 {
		goto ay
	}
	fB = fu
az:
	fC = fB
	cw = fv
	cx = fw
	cy = fx
	fD = fy
	r = R
	s = fz
aA:
	ll = m.G1
	if ll == 0 {
		goto aB
	}
	cz = fC
	ba = F
	q = fD
aC:
	ln = m.G1
	if ba != 0 {
		goto aD
	}
	fF = 1
aE:
	if fF != 0 {
		goto aF
	}
	f9 = cz
	am = ba
	J = cw
	u = cx
	v = cy
aG:
	m2 = m.G1
	if m2 == 0 {
		goto aH
	}
	bo = f9
aI:
	m4 = m.G1
	if m4 == 0 {
		goto aJ
	}
	cU = bo
	K = t
aK:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(c == 7) != 0 {
		goto aL
	}
	aG = cU
aM:
	nD = m.G1
	if nD == 0 {
		goto aN
	}
	bp = w
aO:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(c == 8) != 0 {
		goto aP
	}
	c4 = aG
aQ:
	og = m.G1
	if og == 0 {
		U = c4
		goto b
	}
	z = bp
	A = c4
aR:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(c == 9) != 0 {
		goto aS
	}
	an = am
aT:
	oV = m.G1
	if oV|an == 0 {
		by = an
		aK = 1
		goto e
	}
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(c == 10) != 0 {
		goto aU
	}
	bx = x
aV:
	ps = m.G1
	if ps != 0 {
		goto aW
	}
	if bx == 0 {
		by = an
		aK = 3
		goto e
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if gJ != 0 {
		goto aX
	}
	gK = 3
aY:
	gL = gJ
	gM = gK
aZ:
	by = gL
	aK = gM
e:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(c == 11) != 0 {
		goto a0
	}
	G = aK
a1:
	pw = m.G1
	px = m.G1
	if px != 0 {
		goto a2
	}
	aL = base.B2i32(G != 2)
a3:
	if aL != 0 {
		goto a4
	}
	gN = 1
a5:
	if gN != 0 {
		goto a6
	}
	bz = K
a7:
	p5 = m.G1
	if p5 == 0 {
		goto a8
	}
	bA = aL
a9:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(c == 13) != 0 {
		goto ba
	}
	g4 = bz
bb:
	g5 = bA
	bC = g4
bc:
	qE = m.G1
	if qE == 0 {
		goto bd
	}
	O = g5
	B = J
be:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(c == 14) != 0 {
		goto bf
	}
	T = bC
bg:
	re = m.G1
	if re == 0 {
		goto bh
	}
	Z = A
bi:
	rh = m.G1
	if rh == 0 {
		goto bj
	}
	bG = Z
bk:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(c == 15) != 0 {
		goto bl
	}
	aa = bG
bm:
	rU = m.G1
	if rU == 0 {
		goto bn
	}
	aN = z
	ao = O
	dz = T
	ap = G
bo:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(c == 16) != 0 {
		goto bp
	}
	aO = dz
bq:
	sv = m.G1
	if base.B2i32(sv == 0)|base.B2i32(c == 17) != 0 {
		goto br
	}
	bN = aN
bs:
	sy = m.G1
	if base.B2i32(sy == 0)|base.B2i32(c == 18) != 0 {
		goto bt
	}
	hy = bN
bu:
	s4 = m.G1
	if s4 == 0 {
		U = aa
		goto b
	}
	hz = hy
	dH = aa
	aP = ao
	aq = aO
	aQ = ap
bv:
	s5 = m.G1
	if s5 == 0 {
		goto bw
	}
	aR = hz
bx:
	s7 = m.G1
	if base.B2i32(s7 == 0)|base.B2i32(c == 19) != 0 {
		goto by
	}
	ar = dH
bz:
	tI = m.G1
	if base.B2i32(tI == 0)|base.B2i32(c == 20) != 0 {
		goto bA
	}
	bT = aR
bB:
	tL = m.G1
	if base.B2i32(tL == 0)|base.B2i32(c == 21) != 0 {
		goto bC
	}
	hN = bT
bD:
	uh = m.G1
	if uh == 0 {
		U = ar
		goto b
	}
	hO = hN
	dS = ar
	dT = aP
	bW = aq
	dU = aQ
bE:
	ui = m.G1
	if ui == 0 {
		goto bF
	}
	bX = hO
bG:
	uk = m.G1
	if base.B2i32(uk == 0)|base.B2i32(c == 22) != 0 {
		goto bH
	}
	d1 = dS
bI:
	uV = m.G1
	if uV == 0 {
		U = d1
		goto b
	}
	hX = bX
	d2 = d1
	d3 = dT
	b1 = bW
	d4 = dU
bJ:
	uW = m.G1
	if uW == 0 {
		goto bK
	}
	b2 = hX
bL:
	uY = m.G1
	if base.B2i32(uY == 0)|base.B2i32(c == 23) != 0 {
		goto bM
	}
	eb = d2
bN:
	vz = m.G1
	if vz == 0 {
		U = eb
		goto b
	}
	y = b2
	h6 = eb
	h7 = d3
	C = b1
	as = d4
	h8 = B
bO:
	vA = m.G1
	if vA == 0 {
		goto bP
	}
	b7 = h6
	b8 = h7
	ab = h8
bQ:
	vE = m.G1
	if base.B2i32(vE == 0)|base.B2i32(c == 24) != 0 {
		goto bR
	}
	ee = b7
bS:
	vH = m.G1
	if vH == 0 {
		goto bT
	}
	ie = v
bU:
	at = ee
	ef = b8
	eg = u
	au = ie
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vI = m.G1
	if base.B2i32(vI == 0)|base.B2i32(c == 25) != 0 {
		goto bW
	}
	cb = eg
bX:
	wf = m.G1
	if wf == 0 {
		goto bY
	}
	cc = ef
	aV = cb
bZ:
	wi = m.G1
	if base.B2i32(wi == 0)|base.B2i32(c == 26) != 0 {
		goto b0
	}
	el = cc
b1:
	wM = m.G1
	if wM == 0 {
		goto b2
	}
	em = at
	iu = el
	iv = au
b3:
	wN = m.G1
	if wN == 0 {
		eC = y
		eD = em
		goto f
	}
	iw = y
	en = em
	eo = iu
	cf = C
	ep = as
	eq = ab
	er = aV
	es = iv
b4:
	wO = m.G1
	if wO == 0 {
		goto b5
	}
	cg = iw
b6:
	wQ = m.G1
	if base.B2i32(wQ == 0)|base.B2i32(c == 27) != 0 {
		goto b7
	}
	ez = en
b8:
	xr = m.G1
	if xr == 0 {
		U = ez
		goto b
	}
	eA = cg
	ck = ez
	iF = eo
	iG = cf
	iH = ep
	iI = eq
	iJ = er
	iK = es
	iL = q
	iM = r
	iN = s
b9:
	xs = m.G1
	if xs == 0 {
		goto ca
	}
cb:
	xt = m.G1
	if base.B2i32(xt == 0)|base.B2i32(c == 28) != 0 {
		goto cc
	}
cd:
	xX = m.G1
	if xX == 0 {
		goto ce
	}
	eC = eA
	eD = ck
f:
	xY = m.G1
	if xY == 0 {
		goto cf
	}
	iT = eD
cg:
	U = iT
b:
	x0 = m.G1
	if x0 == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 48
	i1 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(E)))
	i3 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	i7 = *(*int32)(unsafe.Add(a, uint32(E)+24))
	i8 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	i9 = *(*int32)(unsafe.Add(a, uint32(E)+32))
	ja = *(*int32)(unsafe.Add(a, uint32(E)+36))
	jb = *(*int32)(unsafe.Add(a, uint32(E)+40))
	jc = *(*int32)(unsafe.Add(a, uint32(E)+44))
	jd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	w = i2
	aX = jd
	F = i3
	eE = i4
	eF = i5
	eG = i6
	eH = i7
	eI = i8
	eJ = i9
	eK = ja
	ac = jb
	P = jc
	goto R
a:
	x1 = m.G2
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = p
	x3 = m.G2
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x5 + 4
	x6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(x6)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = o
	x7 = m.G2
	x8 = m.G2
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)))
	*(*int32)(unsafe.Add(a, uint32(x7))) = x9 + 48
	m.StepsLeft = b
	return 0
S:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 4
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	c = jk
	goto T
U:
	jm = m.G0
	eL = jm + -64
	m.G0 = eL
	eM = w + 132
	jn = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = w + 108
	jo = *(*int32)(unsafe.Add(a, uint32(eN)))
	jp = *(*int32)(unsafe.Add(a, uint32(w+4)))
	t = jp
	av = eN
	Q = jn
	L = eM
	aw = jo
	D = eL
	N = w + 32
	goto V
W:
	eP = 0
	m.StepsLeft = b - 1
	Fn6824(m, aX, N, eP)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		d = w
		e = aX
		f = F
		g = t
		h = av
		i = Q
		j = L
		k = aw
		l = N
		n = ac
		o = P
		p = eP
		goto a
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	jt = *(*int32)(unsafe.Add(a, uint32(t+336)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	ax = ju
	goto Z
aa:
	eQ = 0
	jw = m.G1
	if jw == 2 {
		goto ci
	}
	aY = ax
	eS = eQ
cj:
	jD = m.G1
	if jD != 0 {
		goto ck
	}
	cm = 0
cl:
	jE = m.G1
	jF = m.G1
	if jF == 2 {
		goto cm
	}
	eT = eQ
cn:
	if base.B2i32(jE == 0)|base.B2i32(eT == 0) != 0 {
		goto co
	}
	cn = aY
cp:
	jO = m.G1
	if jO == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e0 = 1
	j0 = m.G1
	if j0 == e0 {
		d = w
		e = ax
		f = F
		g = t
		h = av
		i = Q
		j = L
		k = aw
		l = N
		n = ac
		o = P
		p = e0
		goto a
	}
	x = eZ
	goto ab
cr:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = 0
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = aY
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = cm
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 8
	eZ = 0
	goto g
ci:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 8
	jA = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(eR)))
	jC = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	aY = jB
	eS = jC
	goto cj
ck:
	cm = eS
	goto cl
cm:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 4
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	eT = jL
	goto cn
co:
	m.StepsLeft = b - 1
	jM = Fn4608(m, aY)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		goto cr
	}
	cn = jM
	goto cp
cq:
	eU = 0
	if eU < cn {
		goto cs
	}
	eV = eU
ct:
	eW = eV & 16777215
	jP = *(*int32)(unsafe.Add(a, _consts[13]))
	if eW < jP {
		goto cu
	}
	eX = cm
cv:
	eZ = eX
	goto g
cs:
	eV = cn
	goto ct
cu:
	jQ = *(*int32)(unsafe.Add(a, uint32(eW<<4)+uint32(_consts[14])))
	eX = jQ
	goto cv
ac:
	V = aw
	goto ad
ae:
	if V != 0 {
		eA = w
		ck = ax
		iF = F
		iG = t
		iH = x
		iI = Q
		iJ = L
		iK = V
		iL = N
		iM = ac
		iN = P
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Q
	*(*int32)(unsafe.Add(a, uint32(w+100))) = x
	aZ = base.B2i32(F == 0)
	goto af
ag:
	if aZ != 0 {
		fC = aZ
		cw = Q
		cx = L
		cy = V
		fD = N
		r = ac
		s = P
		goto aA
	}
	e1 = t + 380
	j4 = *(*int32)(unsafe.Add(a, uint32(e1)))
	a0 = j4
	R = e1
	goto ah
ai:
	e2 = 0
	j6 = m.G1
	if j6 == 2 {
		goto cw
	}
	a1 = a0
	e4 = e2
cx:
	kd = m.G1
	if kd == 2 {
		goto cy
	}
	e5 = e2
cz:
	kk = m.G1
	if kk == 0 {
		goto cA
	}
	co = e4
cB:
	km = m.G1
	e6 = 0
	if base.B2i32(km == e6)|base.B2i32(e5 == e6) != 0 {
		goto cC
	}
	e7 = a1
cD:
	kp = m.G1
	if kp == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	kz = m.G1
	if kz == 1 {
		d = w
		e = a0
		f = F
		g = t
		h = x
		i = Q
		j = L
		k = V
		l = N
		n = R
		o = P
		p = 2
		goto a
	}
	cp = e9
	goto aj
cw:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 8
	ka = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(e3)))
	kc = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	a1 = kb
	e4 = kc
	goto cx
cF:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = 0
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = a1
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = co
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 8
	e9 = 0
	goto h
cy:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 4
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	e5 = kj
	goto cz
cA:
	kl = *(*int32)(unsafe.Add(a, _consts[55]))
	co = kl
	goto cB
cC:
	m.StepsLeft = b - 1
	kn = Fn4010(m, co, a1)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		goto cF
	}
	e7 = kn
	goto cD
cE:
	e9 = e7
	goto h
ak:
	*(*int32)(unsafe.Add(a, uint32(F))) = cp
	fa = *(*int32)(unsafe.Add(a, uint32(R)))
	a2 = base.B2i32(fa == 0)
	cq = fa
	goto al
am:
	if a2 != 0 {
		fu = a2
		fv = cq
		fw = L
		fx = V
		fy = N
		fz = P
		goto ax
	}
	fb = 0
	fc = 4
	ay = R + 8
	goto an
ap:
	kD = *(*int32)(unsafe.Add(a, uint32(ay)))
	ff = ae + kD
	cs = *(*int32)(unsafe.Add(a, uint32(ff-4)))
	if ad == cr-1 {
		goto cG
	}
	kG = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = kG - cs
cH:
	kH = *(*int32)(unsafe.Add(a, uint32(F)))
	kI = *(*int32)(unsafe.Add(a, uint32(t+172)))
	a3 = fg
	az = kI + cs
	af = kH
	goto aq
cG:
	kE = *(*int32)(unsafe.Add(a, uint32(t+176)))
	kF = *(*int32)(unsafe.Add(a, uint32(t+172)))
	fg = kE - (kF + cs)
	goto cH
ar:
	fh = 0
	kK = m.G1
	if kK == 2 {
		goto cI
	}
	a5 = az
	ct = a3
	cu = x
	fi = fh
cJ:
	kT = m.G1
	if kT == 2 {
		goto cK
	}
	fj = fh
cL:
	k0 = m.G1
	if k0 == 0 {
		goto cM
	}
	cv = fi
cN:
	k2 = m.G1
	fk = 0
	if base.B2i32(k2 == fk)|base.B2i32(fj == fk) != 0 {
		goto cO
	}
	fl = a5
cP:
	k5 = m.G1
	if k5 == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	lf = m.G1
	if lf == 1 {
		d = w
		e = ad
		f = F
		g = t
		h = x
		i = a3
		j = az
		k = ae
		l = af
		n = R
		o = ay
		p = 3
		goto a
	}
	a7 = fm
	goto as
cI:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 16
	kO = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(kO)))
	kP = *(*int32)(unsafe.Add(a, uint32(a4)))
	kQ = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	kS = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = kP
	ct = kQ
	cu = kR
	fi = kS
	goto cJ
cR:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = 0
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = cv
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 16
	fm = 0
	goto i
cK:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 4
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	fj = kZ
	goto cL
cM:
	k1 = *(*int32)(unsafe.Add(a, _consts[15]))
	cv = k1
	goto cN
cO:
	m.StepsLeft = b - 1
	k3 = Fn9521(m, cv, a5, ct, cu)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		goto cR
	}
	fl = k3
	goto cP
cQ:
	fm = fl
	goto i
at:
	m.StepsLeft = b - 1
	lh = Fn4030(m, af, a7)
	a = m.M
	b = m.StepsLeft
	li = m.G1
	if li == 1 {
		d = w
		e = ad
		f = F
		g = t
		h = x
		i = a7
		j = az
		k = ae
		l = af
		n = R
		o = ay
		p = 4
		goto a
	}
	fn = lh
	goto au
av:
	fo = ae + 4
	a8 = ad + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	fp = base.B2i32(uint32(a8) < uint32(a9))
	if uint32(a8) < uint32(a9) {
		ad = a8
		cr = a9
		fd = fp
		ae = fo
		fe = af
		goto ao
	}
	fq = a8
	fr = a9
	fs = fp
	ft = fo
	goto aw
ay:
	fA = w + 104
	*(*int32)(unsafe.Add(a, uint32(fA))) = F
	fB = fA
	goto az
aB:
	lm = *(*int32)(unsafe.Add(a, uint32(t+356)))
	fE = *(*int32)(unsafe.Add(a, uint32(t+268)))
	cz = fE
	ba = base.B2i32(fE == 0)
	q = lm
	goto aC
aD:
	fF = ln
	goto aE
aF:
	S = cz
	fG = ba
	fH = cw
	fI = cx
	fJ = cy
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lo = m.G1
	if lo == 0 {
		goto cT
	}
	bg = fG
	W = fH
	aB = fI
	X = fJ
cU:
	lv = m.G1
	if lv == 0 {
		goto cV
	}
	aC = bg
cW:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(c == 5) != 0 {
		goto cX
	}
cY:
	mh = m.G1
	if mh == 0 {
		cS = aC
		goto cZ
	}
	fY = aC
c0:
	mi = m.G1
	if mi == 0 {
		goto c1
	}
	bk = fY
c2:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(c == 6) != 0 {
		goto c3
	}
c4:
	cS = bk
cZ:
	m1 = m.G1
	if m1 == 0 {
		goto c5
	}
	f8 = S
c6:
	f9 = f8
	am = cS
	J = W
	u = aB
	v = X
	goto aG
cT:
	ya = *(*int64)(unsafe.Add(a, uint32(S+4)))
	*(*int64)(unsafe.Add(a, uint32(D+48))) = ya
	bb = D + 56
	aA = *(*int32)(unsafe.Add(a, uint32(D)+48))
	fK = *(*int32)(unsafe.Add(a, uint32(t+452)))
	lp = *(*int32)(unsafe.Add(a, uint32(t+380)))
	fL = *(*int32)(unsafe.Add(a, uint32(t+388)))
	bc = 0
	cA = lp - 1
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(uint32(cA-bc)>>1) + bc
	be = *(*int32)(unsafe.Add(a, uint32(fL+bd<<2)))
	if aA == be {
		goto c8
	}
	lq = base.B2i32(uint32(be) < uint32(aA))
	if uint32(be) < uint32(aA) {
		goto c9
	}
	bf = bc
da:
	if uint32(be) < uint32(aA) {
		goto db
	}
	cB = bd - 1
dc:
	if uint32(bf) <= uint32(cB) {
		bc = bf
		cA = cB
		goto c7
	}
	fM = bf - 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fM + fK
	lr = *(*int32)(unsafe.Add(a, uint32(fL+fM<<2)))
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = aA - lr
dd:
	ls = *(*int32)(unsafe.Add(a, uint32(D)+56))
	fN = 12
	lt = *(*int32)(unsafe.Add(a, uint32(S+fN)))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(lt*fN)+uint32(_consts[86]))))
	lu = *(*int32)(unsafe.Add(a, uint32(S+16)))
	bg = base.B2i32(fO != 1)
	W = lu
	aB = fO
	X = ls
	goto cU
c8:
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bb))) = fK + bd
	goto dd
c9:
	bf = bd + 1
	goto da
db:
	cB = cA
	goto dc
cV:
	if bg != 0 {
		fY = bg
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = W
	aC = D + 16
	goto cW
cX:
	cC = 0
	lx = m.G1
	if lx == 2 {
		goto de
	}
	bh = x
	bi = q
	cD = X
	bj = 25208805
	aD = aC
	fP = cC
df:
	lI = m.G1
	if lI == 2 {
		goto dg
	}
	cE = cC
dh:
	lP = m.G1
	if lP == 0 {
		goto di
	}
	ah = fP
	fR = cC
dj:
	lT = m.G1
	if lT == 0 {
		goto dk
	}
dl:
	lU = m.G1
	fS = 0
	if base.B2i32(lU == fS)|base.B2i32(cE == fS) != 0 {
		goto dm
	}
	cF = aD
dn:
	lX = m.G1
	if lX == 0 {
		goto do
	}
	cG = bh
	cH = bi
	cI = bj
dp:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(cE == 1) != 0 {
		goto dq
	}
j:
	l6 = m.G1
	if l6 == 0 {
		goto dr
	}
k:
	mg = m.G1
	if mg == 1 {
		d = w
		e = S
		f = aC
		g = t
		h = x
		i = W
		j = aB
		k = X
		l = q
		n = r
		o = s
		p = 5
		goto a
	}
	goto cY
de:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 24
	lB = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(lB)))
	lC = *(*int32)(unsafe.Add(a, uint32(ag)))
	lD = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	lF = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	lG = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	lH = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	bh = lC
	bi = lD
	cD = lE
	bj = lF
	aD = lG
	fP = lH
	goto df
l:
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = fX
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + 4
	mc = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = fT
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = fU
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = fV
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = fW
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = ah
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 24
	goto k
dg:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 4
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	cE = lO
	goto dh
di:
	lQ = m.G0
	fQ = lQ - 16
	m.G0 = fQ
	m.StepsLeft = b - 1
	lR = Fn11024(m)
	a = m.M
	b = m.StepsLeft
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	ah = fQ
	fR = base.B2i32(lS&-3 == 0)
	goto dj
dk:
	if fR != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aD
	goto dl
dm:
	m.StepsLeft = b - 1
	lV = Fn5090(m, bh, bi, cD, bj, aD)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		fT = bh
		fU = bi
		fV = bj
		fW = aD
		fX = 0
		goto l
	}
	cF = lV
	goto dn
do:
	lY = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cF
	lZ = *(*int32)(unsafe.Add(a, _consts[88]))
	cG = lZ
	cH = ah + 12
	cI = lY
	goto dp
dq:
	cJ = 1
	m.StepsLeft = b - 1
	l4 = Fn11001(m, cI, cG, cJ, cH)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == cJ {
		fT = cG
		fU = cH
		fV = cI
		fW = cF
		fX = cJ
		goto l
	}
	goto j
dr:
	m.G0 = ah + 16
	goto k
c1:
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = W
	bk = D + 32
	goto c2
c3:
	cK = 0
	mk = m.G1
	if mk == 2 {
		goto ds
	}
	bl = x
	bm = q
	cL = X
	bn = 25208805
	aE = bk
	fZ = cK
dt:
	mv = m.G1
	if mv == 2 {
		goto du
	}
	cM = cK
dv:
	mC = m.G1
	if mC == 0 {
		goto dw
	}
	ak = fZ
	f1 = cK
dx:
	mG = m.G1
	if mG == 0 {
		goto dy
	}
dz:
	mH = m.G1
	f2 = 0
	if base.B2i32(mH == f2)|base.B2i32(cM == f2) != 0 {
		goto dA
	}
	cN = aE
dB:
	mK = m.G1
	if mK == 0 {
		goto dC
	}
	cO = bl
	cP = bm
	cQ = bn
dD:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(cM == 1) != 0 {
		goto dE
	}
m:
	mQ = m.G1
	if mQ == 0 {
		goto dF
	}
n:
	m0 = m.G1
	if m0 == 1 {
		d = w
		e = S
		f = bk
		g = t
		h = x
		i = W
		j = aB
		k = X
		l = q
		n = r
		o = s
		p = 6
		goto a
	}
	goto c4
ds:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 24
	mo = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(mo)))
	mp = *(*int32)(unsafe.Add(a, uint32(aj)))
	mq = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	mr = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	mu = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	bl = mp
	bm = mq
	cL = mr
	bn = ms
	aE = mt
	fZ = mu
	goto dt
o:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = f7
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	mW = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(al))) = f3
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = f4
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = f5
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = f6
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = ak
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 24
	goto n
du:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 4
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	cM = mB
	goto dv
dw:
	mD = m.G0
	f0 = mD - 16
	m.G0 = f0
	m.StepsLeft = b - 1
	mE = Fn11024(m)
	a = m.M
	b = m.StepsLeft
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	ak = f0
	f1 = base.B2i32(mF == 2)
	goto dx
dy:
	if f1 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aE
	goto dz
dA:
	m.StepsLeft = b - 1
	mI = Fn5090(m, bl, bm, cL, bn, aE)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		f3 = bl
		f4 = bm
		f5 = bn
		f6 = aE
		f7 = 0
		goto o
	}
	cN = mI
	goto dB
dC:
	mL = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cN
	mM = *(*int32)(unsafe.Add(a, _consts[88]))
	cO = mM
	cP = ak + 12
	cQ = mL
	goto dD
dE:
	cR = 1
	m.StepsLeft = b - 1
	mO = Fn11001(m, cQ, cO, cR, cP)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == cR {
		f3 = cO
		f4 = cP
		f5 = cQ
		f6 = cN
		f7 = cR
		goto o
	}
	goto m
dF:
	m.G0 = ak + 16
	goto n
c5:
	cT = *(*int32)(unsafe.Add(a, uint32(S)))
	if cT != 0 {
		S = cT
		fG = cS
		fH = W
		fI = aB
		fJ = X
		goto cS
	}
	f8 = cT
	goto c6
aH:
	m3 = *(*int32)(unsafe.Add(a, uint32(t+276)))
	bo = base.B2i32(m3 == 0)
	goto aI
aJ:
	if bo != 0 {
		y = w
		h6 = bo
		h7 = am
		C = t
		as = x
		h8 = J
		goto bO
	}
	ga = w + 4
	m5 = *(*int32)(unsafe.Add(a, uint32(ga)))
	cU = ga
	K = m5
	goto aK
aL:
	cV = 0
	m7 = m.G1
	if m7 == 2 {
		goto dG
	}
	cW = cV
	cX = cV
dH:
	ne = m.G1
	if ne == 2 {
		goto dI
	}
	cY = cV
dJ:
	nl = m.G1
	gc = 0
	if base.B2i32(nl == gc)|base.B2i32(cY == gc) != 0 {
		goto dK
	}
	aF = cW
dL:
	no = m.G1
	if no == 0 {
		goto dM
	}
dN:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(cY == 1) != 0 {
		goto dO
	}
	ge = cX
dP:
	ns = m.G1
	if ns == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	nC = m.G1
	if nC == 1 {
		d = w
		e = cU
		f = am
		g = K
		h = x
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 7
		goto a
	}
	aG = gi
	goto aM
dG:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 8
	nb = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(nb)))
	nc = *(*int32)(unsafe.Add(a, uint32(gb)))
	nd = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	cW = nc
	cX = nd
	goto dH
q:
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = gg
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx + 4
	ny = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gf
	*(*int32)(unsafe.Add(a, uint32(gh)+4)) = cX
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + 8
	gi = 0
	goto p
dI:
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh - 4
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	cY = nk
	goto dJ
dK:
	m.StepsLeft = b - 1
	nm = Fn5821(m, 12)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		gf = cW
		gg = 0
		goto q
	}
	aF = nm
	goto dL
dM:
	*(*int64)(unsafe.Add(a, uint32(aF))) = 4398046511104
	goto dN
dO:
	m.StepsLeft = b - 1
	nq = Fn5821(m, 1024)
	a = m.M
	b = m.StepsLeft
	gd = 1
	nr = m.G1
	if nr == gd {
		gf = aF
		gg = gd
		goto q
	}
	ge = nq
	goto dP
dQ:
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = ge
	gi = aF
	goto p
aN:
	if aG != 0 {
		z = w
		A = aG
		goto aR
	}
	nE = *(*int32)(unsafe.Add(a, _consts[89]))
	bp = nE
	goto aO
aP:
	gj = 0
	nG = m.G1
	if nG == 2 {
		goto dR
	}
	cZ = bp
	br = 25167778
	bs = 25
	gk = gj
dS:
	nP = m.G1
	if nP == 2 {
		goto dT
	}
	c0 = gj
dU:
	nW = m.G1
	if nW == 0 {
		goto dV
	}
	aH = gk
dW:
	nY = m.G1
	gm = 0
	if base.B2i32(nY == gm)|base.B2i32(c0 == gm) != 0 {
		goto dX
	}
	c1 = br
dY:
	n1 = m.G1
	if n1 == 0 {
		goto dZ
	}
	c2 = c1
d0:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(c0 == 1) != 0 {
		goto d1
	}
	gn = bs
d2:
	n5 = m.G1
	if n5 == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	of = m.G1
	if of == 1 {
		d = bp
		e = aG
		f = am
		g = K
		h = x
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 8
		goto a
	}
	c4 = gr
	goto aQ
dR:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 16
	nK = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(nK)))
	nL = *(*int32)(unsafe.Add(a, uint32(bq)))
	nM = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	nN = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	nO = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	cZ = nL
	br = nO
	bs = nM
	gk = nN
	goto dS
s:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = gq
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cZ
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = gp
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = aH
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 16
	gr = 0
	goto r
dT:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 4
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	c0 = nV
	goto dU
dV:
	nX = m.G0
	gl = nX - 16
	m.G0 = gl
	aH = gl
	goto dW
dX:
	m.StepsLeft = b - 1
	nZ = Fn9543(m, br, bs)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		gp = br
		gq = 0
		goto s
	}
	c1 = nZ
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = c1
	c2 = aH + 12
	goto d0
d1:
	c3 = 1
	m.StepsLeft = b - 1
	n3 = Fn7659(m, c3, c2, cZ)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == c3 {
		gp = c2
		gq = c3
		goto s
	}
	gn = n3
	goto d2
d3:
	m.G0 = aH + 16
	gr = gn
	goto r
aS:
	bu = 0
	oi = m.G1
	if oi == 2 {
		goto d4
	}
	gs = bu
	c6 = bu
	c7 = bu
d5:
	oq = m.G1
	if oq != 0 {
		goto d6
	}
	bv = 0
d7:
	or = m.G1
	if or == 2 {
		goto d8
	}
	c8 = bu
d9:
	oy = m.G1
	gt = 0
	if base.B2i32(oy == gt)|base.B2i32(c8 == gt) != 0 {
		goto ea
	}
	c9 = c6
eb:
	oB = m.G1
	if oB == 0 {
		goto ec
	}
	da = c9
	db = c7
ed:
	oC = m.G1
	if oC == 0 {
		goto ee
	}
	bw = bv
ef:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(c8 == 1) != 0 {
		goto eg
	}
	gw = bw
eh:
	gx = gw
ei:
	oK = m.G1
	if oK == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	oU = m.G1
	if oU == 1 {
		d = z
		e = A
		f = am
		g = K
		h = x
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 9
		goto a
	}
	an = gC
	goto aT
d4:
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol - 12
	om = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(om)))
	on = *(*int32)(unsafe.Add(a, uint32(c5)))
	oo = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	op = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	gs = on
	c6 = op
	c7 = oo
	goto d5
u:
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = gB
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP + 4
	oQ = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = gy
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = gz
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = gA
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT + 12
	gC = 0
	goto t
d6:
	bv = gs
	goto d7
d8:
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou - 4
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	c8 = ox
	goto d9
ea:
	m.StepsLeft = b - 1
	oz = Fn8394(m)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		gy = bv
		gz = c6
		gA = c7
		gB = 0
		goto u
	}
	c9 = oz
	goto eb
ec:
	gu = *(*int32)(unsafe.Add(a, _consts[64]))
	da = base.B2i32(c9 == gu)
	db = gu
	goto ed
ee:
	if da == 0 {
		goto ek
	}
el:
	oF = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	oG = Fn12674(m, oF)
	a = m.M
	b = m.StepsLeft
	bw = oG
	goto ef
ek:
	oD = *(*int32)(unsafe.Add(a, uint32(db+12)))
	oE = *(*int32)(unsafe.Add(a, uint32(oD+8)))
	if 0 <= oE {
		gx = bv
		goto ei
	}
	goto el
eg:
	m.StepsLeft = b - 1
	oI = Fn12556(m, bw)
	a = m.M
	b = m.StepsLeft
	gv = 1
	oJ = m.G1
	if oJ == gv {
		gy = bw
		gz = da
		gA = db
		gB = gv
		goto u
	}
	gw = oI
	goto eh
ej:
	gC = gx
	goto t
aU:
	aI = 0
	oX = m.G1
	if oX == 2 {
		goto em
	}
	Y = 25311507
en:
	o4 = m.G1
	o5 = m.G1
	if o5 == 2 {
		goto eo
	}
	gD = aI
ep:
	if base.B2i32(o4 == 0)|base.B2i32(gD == 0) != 0 {
		goto eq
	}
er:
	pd = m.G1
	if pd == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	pr = m.G1
	if pr == 1 {
		d = z
		e = A
		f = an
		g = K
		h = x
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 10
		goto a
	}
	bx = dh
	goto aV
em:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 4
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	Y = o3
	goto en
et:
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = 0
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	gI = 4
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + gI
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = Y
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + gI
	dh = 0
	goto d
eo:
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 - 4
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	gD = pb
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn12551(m)
	a = m.M
	b = m.StepsLeft
	pc = m.G1
	if pc == 1 {
		goto et
	}
	goto er
es:
	m.StepsLeft = b - 1
	gE = Fn12717(m, Y, 61)
	a = m.M
	b = m.StepsLeft
	if Y == gE {
		goto eu
	}
	dd = gE - Y
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(dd+Y))))
	if pe != 0 {
		aJ = aI
		goto c
	}
	de = *(*int32)(unsafe.Add(a, _consts[90]))
	if de == 0 {
		aJ = aI
		goto c
	}
	gF = *(*int32)(unsafe.Add(a, uint32(de)))
	if gF == 0 {
		aJ = aI
		goto c
	}
	df = gF
	dg = de + 4
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	pf = Fn12727(m, Y, df, dd)
	a = m.M
	b = m.StepsLeft
	if pf == 0 {
		goto ew
	}
ex:
	gH = *(*int32)(unsafe.Add(a, uint32(dg)))
	if gH != 0 {
		df = gH
		dg = dg + 4
		goto ev
	}
	aJ = aI
c:
	dh = aJ
	goto d
eu:
	dh = 0
	goto d
ey:
	aJ = gG + 1
	goto c
ew:
	gG = df + dd
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(gG))))
	if pg == 61 {
		goto ey
	}
	goto ex
aW:
	gL = an
	gM = bx
	goto aZ
aX:
	gK = 2
	goto aY
a0:
	m.StepsLeft = b - 1
	pu = Fn11700(m, K, A, aK)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == 1 {
		d = z
		e = A
		f = by
		g = K
		h = aK
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 11
		goto a
	}
	G = pu
	goto a1
a2:
	aL = by
	goto a3
a4:
	gN = pw
	goto a5
a6:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(c == 12) != 0 {
		goto ez
	}
	dn = K
eA:
	p4 = m.G1
	if p4 == 0 {
		g5 = aL
		bC = dn
		goto bc
	}
	bz = dn
	goto a7
ez:
	di = 0
	pz = m.G1
	if pz == 2 {
		goto eB
	}
	dj = di
	gP = di
eC:
	pG = m.G1
	if pG != 0 {
		goto eD
	}
	dk = 0
eE:
	pH = m.G1
	pI = m.G1
	if pI == 2 {
		goto eF
	}
	gQ = di
eG:
	if base.B2i32(pH == 0)|base.B2i32(gQ == 0) != 0 {
		goto eH
	}
	dl = dj
eI:
	pR = m.G1
	if pR == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	p3 = m.G1
	if p3 == 1 {
		d = z
		e = A
		f = aL
		g = K
		h = G
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 12
		goto a
	}
	dn = gT
	goto eA
eB:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 8
	pD = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(pD)))
	pE = *(*int32)(unsafe.Add(a, uint32(gO)))
	pF = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	dj = pF
	gP = pE
	goto eC
eK:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = 0
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + 4
	pZ = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = dk
	*(*int32)(unsafe.Add(a, uint32(gS)+4)) = dj
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 + 8
	gT = 0
	goto v
eD:
	dk = gP
	goto eE
eF:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 4
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	gQ = pO
	goto eG
eH:
	m.StepsLeft = b - 1
	pP = Fn4661(m)
	a = m.M
	b = m.StepsLeft
	pQ = m.G1
	if pQ == 1 {
		goto eK
	}
	dl = pP
	goto eI
eJ:
	if dl < 0 {
		dm = dk
		goto w
	}
	gR = dl & 16777215
	pS = *(*int32)(unsafe.Add(a, _consts[13]))
	if pS <= gR {
		dm = 0
		goto w
	}
	pT = *(*int32)(unsafe.Add(a, uint32(gR<<4)+uint32(_consts[14])))
	dm = pT
w:
	gT = dm
	goto v
a8:
	p6 = *(*int32)(unsafe.Add(a, uint32(bz+336)))
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	bA = p7
	goto a9
ba:
	gU = 0
	p9 = m.G1
	if p9 == 2 {
		goto eL
	}
	bB = bA
	gW = gU
eM:
	qg = m.G1
	if qg != 0 {
		goto eN
	}
	do = 0
eO:
	qh = m.G1
	qi = m.G1
	if qi == 2 {
		goto eP
	}
	gX = gU
eQ:
	if base.B2i32(qh == 0)|base.B2i32(gX == 0) != 0 {
		goto eR
	}
	dp = bB
eS:
	qr = m.G1
	if qr == 0 {
		goto eT
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	qD = m.G1
	if qD == 1 {
		d = z
		e = A
		f = bA
		g = bz
		h = G
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 13
		goto a
	}
	g4 = g3
	goto bb
eU:
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = 0
	qw = m.G2
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = qy + 4
	qz = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = bB
	*(*int32)(unsafe.Add(a, uint32(g2)+4)) = do
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC + 8
	g3 = 0
	goto x
eL:
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc - 8
	qd = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(qd)))
	qe = *(*int32)(unsafe.Add(a, uint32(gV)))
	qf = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	bB = qe
	gW = qf
	goto eM
eN:
	do = gW
	goto eO
eP:
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql - 4
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	gX = qo
	goto eQ
eR:
	m.StepsLeft = b - 1
	qp = Fn4608(m, bB)
	a = m.M
	b = m.StepsLeft
	qq = m.G1
	if qq == 1 {
		goto eU
	}
	dp = qp
	goto eS
eT:
	gY = 0
	if gY < dp {
		goto eV
	}
	gZ = gY
eW:
	g0 = gZ & 16777215
	qs = *(*int32)(unsafe.Add(a, _consts[13]))
	if g0 < qs {
		goto eX
	}
	g1 = do
eY:
	g3 = g1
	goto x
eV:
	gZ = dp
	goto eW
eX:
	qt = *(*int32)(unsafe.Add(a, uint32(g0<<4)+uint32(_consts[14])))
	g1 = qt
	goto eY
bd:
	qF = *(*int32)(unsafe.Add(a, uint32(A+8)))
	qG = *(*int32)(unsafe.Add(a, uint32(A)))
	O = qF
	B = qG
	goto be
bf:
	g6 = 0
	qI = m.G1
	if qI == 2 {
		goto eZ
	}
	bE = O
	dq = B
	dr = bC
	g7 = g6
e0:
	qR = m.G1
	if qR == 2 {
		goto e1
	}
	g8 = g6
e2:
	qY = m.G1
	if qY == 0 {
		goto e3
	}
	ds = g7
e4:
	q0 = m.G1
	g9 = 0
	if base.B2i32(q0 == g9)|base.B2i32(g8 == g9) != 0 {
		goto e5
	}
	ha = bE
e6:
	q3 = m.G1
	if q3 == 0 {
		goto e7
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	rd = m.G1
	if rd == 1 {
		d = z
		e = A
		f = O
		g = bC
		h = G
		i = B
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 14
		goto a
	}
	T = hb
	goto bg
eZ:
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL - 16
	qM = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(qM)))
	qN = *(*int32)(unsafe.Add(a, uint32(bD)))
	qO = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	qP = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	qQ = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bE = qN
	dq = qO
	dr = qP
	g7 = qQ
	goto e0
e8:
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = 0
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 + 4
	q9 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = ds
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc + 16
	hb = 0
	goto y
e1:
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU - 4
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	g8 = qX
	goto e2
e3:
	qZ = *(*int32)(unsafe.Add(a, _consts[15]))
	ds = qZ
	goto e4
e5:
	m.StepsLeft = b - 1
	q1 = Fn9521(m, ds, bE, dq, dr)
	a = m.M
	b = m.StepsLeft
	q2 = m.G1
	if q2 == 1 {
		goto e8
	}
	ha = q1
	goto e6
e7:
	hb = ha
	goto y
bh:
	rf = *(*int32)(unsafe.Add(a, uint32(A+8)))
	rg = *(*int32)(unsafe.Add(a, uint32(A+4)))
	m.StepsLeft = b - 1
	Fn5846(m, rf, rg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5846(m, A, 12)
	a = m.M
	b = m.StepsLeft
	Z = 2
	goto bi
bj:
	switch G {
	case 0:
	case 1:
		iw = z
		en = Z
		eo = O
		cf = T
		ep = G
		eq = B
		er = u
		es = v
		goto b4
	case 2:
		hz = z
		dH = Z
		aP = O
		aq = T
		aQ = G
		goto bv
	case 3:
		hO = z
		dS = Z
		dT = O
		bW = T
		dU = G
		goto bE
	case 4:
		hX = z
		d2 = Z
		d3 = O
		b1 = T
		d4 = G
		goto bJ
	default:
		U = Z
		goto b
	}
	ri = *(*int32)(unsafe.Add(a, _consts[91]))
	bG = ri
	goto bk
bl:
	hc = 0
	rk = m.G1
	if rk == 2 {
		goto e9
	}
	du = bG
	dv = T
	hd = hc
fa:
	rs = m.G1
	if rs == 2 {
		goto fb
	}
	dw = hc
fc:
	rz = m.G1
	if rz == 0 {
		goto fd
	}
	bH = dv
	bI = hd
fe:
	rC = m.G1
	he = 0
	if base.B2i32(rC == he)|base.B2i32(dw == he) != 0 {
		goto ff
	}
	hf = bH
fg:
	rF = m.G1
	if rF != 0 {
		goto fh
	}
	bJ = bI + 8
fi:
	rG = m.G1
	if base.B2i32(rG == 0)|base.B2i32(dw == 1) != 0 {
		goto fj
	}
	hg = bJ
fk:
	rJ = m.G1
	if rJ == 0 {
		goto fl
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	rT = m.G1
	if rT == 1 {
		d = z
		e = bG
		f = O
		g = T
		h = G
		i = B
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 15
		goto a
	}
	aa = hj
	goto bm
e9:
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn - 12
	ro = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ro)))
	rp = *(*int32)(unsafe.Add(a, uint32(dt)))
	rq = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	rr = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	du = rp
	dv = rr
	hd = rq
	goto fa
A:
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = hi
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO + 4
	rP = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = du
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = hh
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = bI
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 12
	hj = 0
	goto z
fb:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 4
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	dw = ry
	goto fc
fd:
	rA = m.G0
	aM = rA - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = dv
	m.StepsLeft = b - 1
	rB = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = rB
	bH = aM + 8
	bI = aM
	goto fe
ff:
	m.StepsLeft = b - 1
	rD = Fn9616(m, bH)
	a = m.M
	b = m.StepsLeft
	rE = m.G1
	if rE == 1 {
		hh = bH
		hi = 0
		goto A
	}
	hf = rD
	goto fg
fh:
	bJ = hf
	goto fi
fj:
	dx = 1
	m.StepsLeft = b - 1
	rH = Fn7659(m, dx, bJ, du)
	a = m.M
	b = m.StepsLeft
	rI = m.G1
	if rI == dx {
		hh = bJ
		hi = dx
		goto A
	}
	hg = rH
	goto fk
fl:
	m.G0 = bI + 16
	hj = hg
	goto z
bn:
	hk = *(*int32)(unsafe.Add(a, uint32(z+4)))
	hl = hk + 356
	hm = *(*int32)(unsafe.Add(a, uint32(z+108)))
	if hm == 0 {
		goto fm
	}
	hn = hm
fn:
	rW = *(*int32)(unsafe.Add(a, uint32(hl)))
	rX = *(*int32)(unsafe.Add(a, uint32(hk+360)))
	aN = rW
	ao = rX
	dz = hl
	ap = hn
	goto bo
fm:
	rV = *(*int32)(unsafe.Add(a, _consts[92]))
	hn = rV
	goto fn
bp:
	ho = 0
	rZ = m.G1
	if rZ == 2 {
		goto fo
	}
	bL = aN
	dA = ao
	dB = ap
	hp = ho
fp:
	r8 = m.G1
	if r8 == 2 {
		goto fq
	}
	hq = ho
fr:
	sf = m.G1
	if sf == 0 {
		goto fs
	}
	dC = hp
ft:
	sh = m.G1
	hr = 0
	if base.B2i32(sh == hr)|base.B2i32(hq == hr) != 0 {
		goto fu
	}
	hs = bL
fv:
	sk = m.G1
	if sk == 0 {
		goto fw
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	su = m.G1
	if su == 1 {
		d = aN
		e = aa
		f = ao
		g = dz
		h = ap
		i = B
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 16
		goto a
	}
	aO = ht
	goto bq
fo:
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 - 16
	r3 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(r3)))
	r4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	r5 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	r6 = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	r7 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = r4
	dA = r5
	dB = r6
	hp = r7
	goto fp
fx:
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = 0
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp + 4
	sq = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = dC
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st + 16
	ht = 0
	goto B
fq:
	r9 = m.G2
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = sb - 4
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	hq = se
	goto fr
fs:
	sg = *(*int32)(unsafe.Add(a, _consts[15]))
	dC = sg
	goto ft
fu:
	m.StepsLeft = b - 1
	si = Fn9521(m, dC, bL, dA, dB)
	a = m.M
	b = m.StepsLeft
	sj = m.G1
	if sj == 1 {
		goto fx
	}
	hs = si
	goto fv
fw:
	ht = hs
	goto B
br:
	m.StepsLeft = b - 1
	sw = Fn9994(m, 25246704, 5)
	a = m.M
	b = m.StepsLeft
	sx = m.G1
	if sx == 1 {
		d = aN
		e = aa
		f = ao
		g = aO
		h = ap
		i = B
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 17
		goto a
	}
	bN = sw
	goto bs
bt:
	sz = m.G1
	if sz == 2 {
		goto fy
	}
	bO = aa
	dE = bN
	bP = aO
fz:
	sH = m.G1
	if sH == 2 {
		goto fA
	}
	dF = 0
fB:
	sO = m.G1
	hu = 0
	if base.B2i32(sO == hu)|base.B2i32(dF == hu) != 0 {
		goto fC
	}
fD:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(dF == 1) != 0 {
		goto fE
	}
fF:
	sT = m.G1
	if sT == 0 {
		goto fG
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	s3 = m.G1
	if s3 == 1 {
		d = bN
		e = aa
		f = ao
		g = aO
		h = ap
		i = B
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 18
		goto a
	}
	hy = hx
	goto bu
fy:
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC - 12
	sD = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(sD)))
	sE = *(*int32)(unsafe.Add(a, uint32(dD)))
	sF = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	sG = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	bO = sE
	dE = sF
	bP = sG
	goto fz
D:
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = hw
	sW = m.G2
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(sW))) = sY + 4
	sZ = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = bO
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = bP
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 + 12
	hx = 0
	goto C
fA:
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK - 4
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	dF = sN
	goto fB
fC:
	m.StepsLeft = b - 1
	Fn10706(m, bO)
	a = m.M
	b = m.StepsLeft
	sP = m.G1
	if sP == 1 {
		hw = 0
		goto D
	}
	goto fD
fE:
	m.StepsLeft = b - 1
	sR = Fn10710(m, bO, dE, bP)
	a = m.M
	b = m.StepsLeft
	hv = 1
	sS = m.G1
	if sS == hv {
		hw = hv
		goto D
	}
	goto fF
fG:
	hx = bP
	goto C
bw:
	s6 = *(*int32)(unsafe.Add(a, _consts[93]))
	aR = s6
	goto bx
by:
	hA = 0
	s8 = m.G1
	if s8 == 2 {
		goto fH
	}
	dJ = aR
	dK = aq
	hB = hA
fI:
	tg = m.G1
	if tg == 2 {
		goto fJ
	}
	dL = hA
fK:
	tn = m.G1
	if tn == 0 {
		goto fL
	}
	bQ = dK
	bR = hB
fM:
	tq = m.G1
	hC = 0
	if base.B2i32(tq == hC)|base.B2i32(dL == hC) != 0 {
		goto fN
	}
	hD = bQ
fO:
	tt = m.G1
	if tt != 0 {
		goto fP
	}
	bS = bR + 8
fQ:
	tu = m.G1
	if base.B2i32(tu == 0)|base.B2i32(dL == 1) != 0 {
		goto fR
	}
	hE = bS
fS:
	tx = m.G1
	if tx == 0 {
		goto fT
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	tH = m.G1
	if tH == 1 {
		d = aR
		e = dH
		f = aP
		g = aq
		h = aQ
		i = B
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 19
		goto a
	}
	ar = hH
	goto bz
fH:
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb - 12
	tc = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(tc)))
	td = *(*int32)(unsafe.Add(a, uint32(dI)))
	te = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	tf = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	dJ = td
	dK = tf
	hB = te
	goto fI
F:
	ty = m.G2
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	*(*int32)(unsafe.Add(a, uint32(tz))) = hG
	tA = m.G2
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = tC + 4
	tD = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dJ
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = hF
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = bR
	tE = m.G2
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tG + 12
	hH = 0
	goto E
fJ:
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj - 4
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	dL = tm
	goto fK
fL:
	to = m.G0
	aS = to - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = dK
	m.StepsLeft = b - 1
	tp = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = tp
	bQ = aS + 8
	bR = aS
	goto fM
fN:
	m.StepsLeft = b - 1
	tr = Fn9616(m, bQ)
	a = m.M
	b = m.StepsLeft
	ts = m.G1
	if ts == 1 {
		hF = bQ
		hG = 0
		goto F
	}
	hD = tr
	goto fO
fP:
	bS = hD
	goto fQ
fR:
	dM = 1
	m.StepsLeft = b - 1
	tv = Fn7659(m, dM, bS, dJ)
	a = m.M
	b = m.StepsLeft
	tw = m.G1
	if tw == dM {
		hF = bS
		hG = dM
		goto F
	}
	hE = tv
	goto fS
fT:
	m.G0 = bR + 16
	hH = hE
	goto E
bA:
	m.StepsLeft = b - 1
	tJ = Fn9994(m, 25246704, 5)
	a = m.M
	b = m.StepsLeft
	tK = m.G1
	if tK == 1 {
		d = aR
		e = ar
		f = aP
		g = aq
		h = aQ
		i = B
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 20
		goto a
	}
	bT = tJ
	goto bB
bC:
	hI = 2
	tM = m.G1
	if tM == hI {
		goto fU
	}
	bU = ar
	dP = bT
	bV = hI
fV:
	tU = m.G1
	if tU == 2 {
		goto fW
	}
	dQ = 0
fX:
	t1 = m.G1
	hJ = 0
	if base.B2i32(t1 == hJ)|base.B2i32(dQ == hJ) != 0 {
		goto fY
	}
fZ:
	t3 = m.G1
	if base.B2i32(t3 == 0)|base.B2i32(dQ == 1) != 0 {
		goto f0
	}
f1:
	t6 = m.G1
	if t6 == 0 {
		goto f2
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ug = m.G1
	if ug == 1 {
		d = bT
		e = ar
		f = aP
		g = aq
		h = aQ
		i = B
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 21
		goto a
	}
	hN = hM
	goto bD
fU:
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP - 12
	tQ = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(tQ)))
	tR = *(*int32)(unsafe.Add(a, uint32(dO)))
	tS = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	tT = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	bU = tR
	dP = tS
	bV = tT
	goto fV
H:
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(t8))) = hL
	t9 = m.G2
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = ub + 4
	uc = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bU
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = bV
	ud = m.G2
	ue = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(ud))) = uf + 12
	hM = 0
	goto G
fW:
	tV = m.G2
	tW = m.G2
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(tV))) = tX - 4
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	dQ = t0
	goto fX
fY:
	m.StepsLeft = b - 1
	Fn10706(m, bU)
	a = m.M
	b = m.StepsLeft
	t2 = m.G1
	if t2 == 1 {
		hL = 0
		goto H
	}
	goto fZ
f0:
	m.StepsLeft = b - 1
	t4 = Fn10710(m, bU, dP, bV)
	a = m.M
	b = m.StepsLeft
	hK = 1
	t5 = m.G1
	if t5 == hK {
		hL = hK
		goto H
	}
	goto f1
f2:
	hM = bV
	goto G
bF:
	uj = *(*int32)(unsafe.Add(a, _consts[94]))
	bX = uj
	goto bG
bH:
	hP = 0
	ul = m.G1
	if ul == 2 {
		goto f3
	}
	dW = bX
	dX = bW
	hQ = hP
f4:
	ut = m.G1
	if ut == 2 {
		goto f5
	}
	dY = hP
f6:
	uA = m.G1
	if uA == 0 {
		goto f7
	}
	bY = dX
	bZ = hQ
f8:
	uD = m.G1
	hR = 0
	if base.B2i32(uD == hR)|base.B2i32(dY == hR) != 0 {
		goto f9
	}
	hS = bY
ga:
	uG = m.G1
	if uG != 0 {
		goto gb
	}
	b0 = bZ + 8
gc:
	uH = m.G1
	if base.B2i32(uH == 0)|base.B2i32(dY == 1) != 0 {
		goto gd
	}
	hT = b0
ge:
	uK = m.G1
	if uK == 0 {
		goto gf
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	uU = m.G1
	if uU == 1 {
		d = bX
		e = dS
		f = dT
		g = bW
		h = dU
		i = B
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 22
		goto a
	}
	d1 = hW
	goto bI
f3:
	um = m.G2
	un = m.G2
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(um))) = uo - 12
	up = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(up)))
	uq = *(*int32)(unsafe.Add(a, uint32(dV)))
	ur = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	us = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	dW = uq
	dX = us
	hQ = ur
	goto f4
J:
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	*(*int32)(unsafe.Add(a, uint32(uM))) = hV
	uN = m.G2
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = uP + 4
	uQ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = dW
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = hU
	*(*int32)(unsafe.Add(a, uint32(d0)+8)) = bZ
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT + 12
	hW = 0
	goto I
f5:
	uu = m.G2
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(uu))) = uw - 4
	ux = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	dY = uz
	goto f6
f7:
	uB = m.G0
	aT = uB - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = dX
	m.StepsLeft = b - 1
	uC = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = uC
	bY = aT + 8
	bZ = aT
	goto f8
f9:
	m.StepsLeft = b - 1
	uE = Fn9616(m, bY)
	a = m.M
	b = m.StepsLeft
	uF = m.G1
	if uF == 1 {
		hU = bY
		hV = 0
		goto J
	}
	hS = uE
	goto ga
gb:
	b0 = hS
	goto gc
gd:
	dZ = 1
	m.StepsLeft = b - 1
	uI = Fn7659(m, dZ, b0, dW)
	a = m.M
	b = m.StepsLeft
	uJ = m.G1
	if uJ == dZ {
		hU = b0
		hV = dZ
		goto J
	}
	hT = uI
	goto ge
gf:
	m.G0 = bZ + 16
	hW = hT
	goto I
bK:
	uX = *(*int32)(unsafe.Add(a, _consts[95]))
	b2 = uX
	goto bL
bM:
	hY = 0
	uZ = m.G1
	if uZ == 2 {
		goto gg
	}
	d6 = b2
	d7 = b1
	hZ = hY
gh:
	u7 = m.G1
	if u7 == 2 {
		goto gi
	}
	d8 = hY
gj:
	ve = m.G1
	if ve == 0 {
		goto gk
	}
	b3 = d7
	b4 = hZ
gl:
	vh = m.G1
	h0 = 0
	if base.B2i32(vh == h0)|base.B2i32(d8 == h0) != 0 {
		goto gm
	}
	h1 = b3
gn:
	vk = m.G1
	if vk != 0 {
		goto gp
	}
	b5 = b4 + 8
gq:
	vl = m.G1
	if base.B2i32(vl == 0)|base.B2i32(d8 == 1) != 0 {
		goto gr
	}
	h2 = b5
gs:
	vo = m.G1
	if vo == 0 {
		goto gt
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	vy = m.G1
	if vy == 1 {
		d = b2
		e = d2
		f = d3
		g = b1
		h = d4
		i = B
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 23
		goto a
	}
	eb = h5
	goto bN
gg:
	u0 = m.G2
	u1 = m.G2
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	*(*int32)(unsafe.Add(a, uint32(u0))) = u2 - 12
	u3 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(u3)))
	u4 = *(*int32)(unsafe.Add(a, uint32(d5)))
	u5 = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	u6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	d6 = u4
	d7 = u6
	hZ = u5
	goto gh
L:
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vq))) = h4
	vr = m.G2
	vs = m.G2
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = vt + 4
	vu = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = d6
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = h3
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = b4
	vv = m.G2
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = vx + 12
	h5 = 0
	goto K
gi:
	u8 = m.G2
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = va - 4
	vb = m.G2
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	d8 = vd
	goto gj
gk:
	vf = m.G0
	aU = vf - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = d7
	m.StepsLeft = b - 1
	vg = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = vg
	b3 = aU + 8
	b4 = aU
	goto gl
gm:
	m.StepsLeft = b - 1
	vi = Fn9616(m, b3)
	a = m.M
	b = m.StepsLeft
	vj = m.G1
	if vj == 1 {
		h3 = b3
		h4 = 0
		goto L
	}
	h1 = vi
	goto gn
gp:
	b5 = h1
	goto gq
gr:
	d9 = 1
	m.StepsLeft = b - 1
	vm = Fn7659(m, d9, b5, d6)
	a = m.M
	b = m.StepsLeft
	vn = m.G1
	if vn == d9 {
		h3 = b5
		h4 = d9
		goto L
	}
	h2 = vm
	goto gs
gt:
	m.G0 = b4 + 16
	h5 = h2
	goto K
bP:
	*(*int32)(unsafe.Add(a, uint32(y+72))) = C
	vB = int32(*(*int8)(unsafe.Add(a, uint32(C+477))))
	*(*uint8)(unsafe.Add(a, uint32(y+136))) = uint8(vB)
	ec = *(*int32)(unsafe.Add(a, uint32(C+180)))
	b6 = *(*int32)(unsafe.Add(a, uint32(C+176)))
	if ec != b6 {
		goto gu
	}
	ib = b6
gv:
	ic = *(*int32)(unsafe.Add(a, uint32(C+172)))
	m.StepsLeft = b - 1
	iU = Fn12294(m, ic, ib-ic)
	a = m.M
	b = m.StepsLeft
	vC = *(*int32)(unsafe.Add(a, uint32(y+8)))
	*(*int32)(unsafe.Add(a, uint32(y+88))) = vC
	iV = 1
	if uint64(iU) <= uint64(iV) {
		goto gw
	}
	iW = iU
gx:
	*(*int64)(unsafe.Add(a, uint32(y+80))) = iW
	*(*int32)(unsafe.Add(a, uint32(y+92))) = C + 380
	vD = *(*int32)(unsafe.Add(a, uint32(C+452)))
	*(*int32)(unsafe.Add(a, uint32(y+96))) = vD
	ed = *(*int32)(unsafe.Add(a, uint32(C+372)))
	if ed == 0 {
		goto gy
	}
	b7 = ed << 2
	b8 = y + 116
	ab = ed
	goto bQ
gu:
	m.StepsLeft = b - 1
	h9 = Fn11902(m, ec, 10, b6-ec)
	a = m.M
	b = m.StepsLeft
	if h9 != 0 {
		goto gz
	}
	ia = b6
gA:
	ib = ia
	goto gv
gz:
	ia = h9 + 1
	goto gA
gw:
	iW = iV
	goto gx
gy:
	id = y + 116
	*(*int32)(unsafe.Add(a, uint32(id))) = 0
	eC = y
	eD = id
	goto f
bR:
	m.StepsLeft = b - 1
	vF = Fn5821(m, b7)
	a = m.M
	b = m.StepsLeft
	vG = m.G1
	if vG == 1 {
		d = y
		e = b7
		f = b8
		g = C
		h = as
		i = ab
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 24
		goto a
	}
	ee = vF
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(b8))) = ee
	ie = 0
	goto bU
bW:
	ig = 0
	vJ = m.G1
	if vJ == 2 {
		goto gB
	}
	b9 = C
	ca = au
gC:
	vQ = m.G1
	if vQ == 2 {
		goto gD
	}
	ii = ig
gE:
	vX = m.G1
	vY = m.G1
	if vY != 0 {
		goto gF
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(b9+372)))
	ij = base.B2i32(uint32(ca) < uint32(vZ))
gG:
	if ij != 0 {
		goto gH
	}
	ik = 1
gI:
	if ik != 0 {
		goto gJ
	}
gK:
	v3 = m.G1
	if v3 == 0 {
		goto gL
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	we = m.G1
	if we == 1 {
		d = y
		e = at
		f = ef
		g = C
		h = as
		i = ab
		j = eg
		k = au
		l = q
		n = r
		o = s
		p = 25
		goto a
	}
	cb = in
	goto bX
gB:
	vK = m.G2
	vL = m.G2
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	*(*int32)(unsafe.Add(a, uint32(vK))) = vM - 8
	vN = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(vN)))
	vO = *(*int32)(unsafe.Add(a, uint32(ih)))
	vP = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	b9 = vO
	ca = vP
	goto gC
gM:
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = 0
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 + 4
	wa = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(im))) = b9
	*(*int32)(unsafe.Add(a, uint32(im)+4)) = ca
	wb = m.G2
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = wd + 8
	in = 0
	goto M
gD:
	vR = m.G2
	vS = m.G2
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	*(*int32)(unsafe.Add(a, uint32(vR))) = vT - 4
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	ii = vW
	goto gE
gF:
	ij = ig
	goto gG
gH:
	ik = vX
	goto gI
gJ:
	v0 = m.G1
	il = 0
	if base.B2i32(v0 == il)|base.B2i32(ii == il) != 0 {
		goto gN
	}
gO:
	v2 = m.G1
	if v2 == 0 {
		goto gP
	}
	goto gK
gN:
	m.StepsLeft = b - 1
	Fn12587(m, 25254448, 25299035, 375, 25188425)
	a = m.M
	b = m.StepsLeft
	v1 = m.G1
	if v1 == 1 {
		goto gM
	}
	goto gO
gP:
	base.Wasm_trap_unreachable()
	for {
	}
gL:
	v4 = *(*int32)(unsafe.Add(a, uint32(b9+368)))
	in = v4 + ca<<3
	goto M
bY:
	wg = *(*int32)(unsafe.Add(a, uint32(cb)))
	wh = *(*int32)(unsafe.Add(a, uint32(cb+4)))
	cc = wg
	aV = wh
	goto bZ
b0:
	wj = m.G1
	if wj == 2 {
		goto gQ
	}
	cd = cc
	ei = aV
	ej = as
gR:
	wr = m.G1
	ws = m.G1
	if ws == 2 {
		goto gS
	}
	io = 0
gT:
	if base.B2i32(wr == 0)|base.B2i32(io == 0) != 0 {
		goto gU
	}
	iq = cd
gV:
	wB = m.G1
	if wB == 0 {
		goto gW
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	wL = m.G1
	if wL == 1 {
		d = y
		e = at
		f = cc
		g = C
		h = as
		i = ab
		j = aV
		k = au
		l = q
		n = r
		o = s
		p = 26
		goto a
	}
	el = ir
	goto b1
gQ:
	wk = m.G2
	wl = m.G2
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	*(*int32)(unsafe.Add(a, uint32(wk))) = wm - 12
	wn = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(wn)))
	wo = *(*int32)(unsafe.Add(a, uint32(eh)))
	wp = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	wq = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	cd = wo
	ei = wp
	ej = wq
	goto gR
gX:
	wC = m.G2
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	*(*int32)(unsafe.Add(a, uint32(wD))) = ip
	wE = m.G2
	wF = m.G2
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	*(*int32)(unsafe.Add(a, uint32(wE))) = wG + 4
	wH = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(wH)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = cd
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(ek)+8)) = ej
	wI = m.G2
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = wK + 12
	ir = 0
	goto N
gS:
	wt = m.G2
	wu = m.G2
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = wv - 4
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	io = wy
	goto gT
gU:
	ip = 0
	m.StepsLeft = b - 1
	wz = Fn9993(m, cd, ei, ej, ip)
	a = m.M
	b = m.StepsLeft
	wA = m.G1
	if wA == 1 {
		goto gX
	}
	iq = wz
	goto gV
gW:
	ir = iq
	goto N
b2:
	*(*int32)(unsafe.Add(a, uint32(at))) = el
	is = at + 4
	ce = au + 1
	it = base.B2i32(ce != ab)
	if ce != ab {
		at = is
		ef = it
		eg = aV
		au = ce
		goto bV
	}
	em = is
	iu = it
	iv = ce
	goto b3
b5:
	wP = *(*int32)(unsafe.Add(a, _consts[17]))
	cg = wP
	goto b6
b7:
	ix = 0
	wR = m.G1
	if wR == 2 {
		goto gY
	}
	eu = cg
	ev = cf
	iy = ix
gZ:
	wZ = m.G1
	if wZ == 2 {
		goto g0
	}
	ew = ix
g1:
	w6 = m.G1
	if w6 == 0 {
		goto g2
	}
	ch = ev
	ci = iy
g3:
	w9 = m.G1
	iz = 0
	if base.B2i32(w9 == iz)|base.B2i32(ew == iz) != 0 {
		goto g4
	}
	iA = ch
g5:
	xc = m.G1
	if xc != 0 {
		goto g6
	}
	cj = ci + 8
g7:
	xd = m.G1
	if base.B2i32(xd == 0)|base.B2i32(ew == 1) != 0 {
		goto g8
	}
	iB = cj
g9:
	xg = m.G1
	if xg == 0 {
		goto ha
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	xq = m.G1
	if xq == 1 {
		d = cg
		e = en
		f = eo
		g = cf
		h = ep
		i = eq
		j = er
		k = es
		l = q
		n = r
		o = s
		p = 27
		goto a
	}
	ez = iE
	goto b8
gY:
	wS = m.G2
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wS))) = wU - 12
	wV = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(wV)))
	wW = *(*int32)(unsafe.Add(a, uint32(et)))
	wX = *(*int32)(unsafe.Add(a, uint32(et)+8))
	wY = *(*int32)(unsafe.Add(a, uint32(et)+4))
	eu = wW
	ev = wY
	iy = wX
	goto gZ
P:
	xh = m.G2
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	*(*int32)(unsafe.Add(a, uint32(xi))) = iD
	xj = m.G2
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = xl + 4
	xm = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eu
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = iC
	*(*int32)(unsafe.Add(a, uint32(ey)+8)) = ci
	xn = m.G2
	xo = m.G2
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(xn))) = xp + 12
	iE = 0
	goto O
g0:
	w0 = m.G2
	w1 = m.G2
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = w2 - 4
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	ew = w5
	goto g1
g2:
	w7 = m.G0
	aW = w7 - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = ev
	m.StepsLeft = b - 1
	w8 = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = w8
	ch = aW + 8
	ci = aW
	goto g3
g4:
	m.StepsLeft = b - 1
	xa = Fn9616(m, ch)
	a = m.M
	b = m.StepsLeft
	xb = m.G1
	if xb == 1 {
		iC = ch
		iD = 0
		goto P
	}
	iA = xa
	goto g5
g6:
	cj = iA
	goto g7
g8:
	ex = 1
	m.StepsLeft = b - 1
	xe = Fn7659(m, ex, cj, eu)
	a = m.M
	b = m.StepsLeft
	xf = m.G1
	if xf == ex {
		iC = cj
		iD = ex
		goto P
	}
	iB = xe
	goto g9
ha:
	m.G0 = ci + 16
	iE = iB
	goto O
ca:
	*(*int32)(unsafe.Add(a, uint32(D))) = ck
	goto cb
cc:
	xu = m.G1
	if xu == 2 {
		goto hb
	}
	eB = 25375381
	cl = D
hc:
	xB = m.G1
	if xB == 2 {
		goto hd
	}
	iP = 0
he:
	xI = m.G1
	if xI == 0 {
		goto hf
	}
hg:
	xK = m.G1
	iR = 0
	if base.B2i32(xK == iR)|base.B2i32(iP == iR) != 0 {
		goto hh
	}
hi:
	xM = m.G1
	if xM == 0 {
		goto hj
	}
hk:
	xW = m.G1
	if xW == 1 {
		d = eA
		e = ck
		f = iF
		g = iG
		h = iH
		i = iI
		j = iJ
		k = iK
		l = iL
		n = iM
		o = iN
		p = 28
		goto a
	}
	goto cd
hb:
	xv = m.G2
	xw = m.G2
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = xx - 8
	xy = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(xy)))
	xz = *(*int32)(unsafe.Add(a, uint32(iO)))
	xA = *(*int32)(unsafe.Add(a, uint32(iO)+4))
	eB = xz
	cl = xA
	goto hc
hl:
	xN = m.G2
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	*(*int32)(unsafe.Add(a, uint32(xO))) = 0
	xP = m.G2
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	*(*int32)(unsafe.Add(a, uint32(xP))) = xR + 4
	xS = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(xS)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = eB
	*(*int32)(unsafe.Add(a, uint32(iS)+4)) = cl
	xT = m.G2
	xU = m.G2
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	*(*int32)(unsafe.Add(a, uint32(xT))) = xV + 8
	goto hk
hd:
	xC = m.G2
	xD = m.G2
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	*(*int32)(unsafe.Add(a, uint32(xC))) = xE - 4
	xF = m.G2
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	iP = xH
	goto he
hf:
	xJ = m.G0
	iQ = xJ - 16
	m.G0 = iQ
	*(*int32)(unsafe.Add(a, uint32(iQ)+12)) = cl
	goto hg
hh:
	m.StepsLeft = b - 1
	Fn5110(m, eB, cl)
	a = m.M
	b = m.StepsLeft
	xL = m.G1
	if xL == 1 {
		goto hl
	}
	goto hi
hj:
	m.StepsLeft = b - 1
	Fn5113(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	xZ = 1
	*(*uint8)(unsafe.Add(a, uint32(eC+152))) = uint8(xZ)
	iT = 2
	goto cg
ch:
	m.G0 = D - -64
	m.StepsLeft = b
	return U
}
func Fn6925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, cS, cT, cU, cV, cW, k, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, g, C, e, i, h, bs, aJ, bt, bu, bv, bw int32
	var bx, aK, by, db, dc, dd, de, df, dg, dh, l, di, dj, F, dk, bz int32
	var dl, bA, dm, aL, dn, bB, do, aM, V, j, W, b, aN, aO, G, dp int32
	var bC, dq, dr, f, ds, aP, dt, bD, bE, bF, bG, bH, du, bI, dv, dw int32
	var aQ, X, aR, aS, Y, N, dx, dy, bJ, dz, d, dA, dB, bK, bL, bM int32
	var bN, dC, bO, bP, aT, dD, dE, bQ, Z, aa, ab, dF, dG, dH, aU, dI int32
	var aV, dJ, bR, bS, bT, aW, aX, bU, dK, dL, bV, bW, bX, dM, aY, ac int32
	var bY, O, dN, bZ, b0, dO, ad, aZ, dP, b1, dQ, ae, H, af, dR, dS int32
	var dT, ag, dU, b2, a0, a1, A, dV, b3, b4, a2, b5, ah, P, Q, dW int32
	var dX, b6, dY, dZ, b7, ai, d0, b8, d1, d2, I, d3, b9, ca, cb, cc int32
	var d4, aj, d5, d6, d7, ak, d8, d9, cd, a3, al, am, ea, eb, a4, ec int32
	var a5, ed, ce, an, R, ao, S, ee, ef, eg, cf, eh, ei, cg, ap, a6 int32
	var ej, ek, el, z, em, en, ch, ci, cj, eo, ck, ep, eq, aq, ar, a7 int32
	var er, cl, es, et, J, eu, cm, a8, ev, a9, ew, ex, as, at, ba, ey int32
	var cn, co, ez, eA, T, eB, bb, cp, au, av, bc, aw, eC, bd, be, bf int32
	var eD, eE, cq, cr, cs, ct, D, ax, ay, E, K, eF, eG, bg, eH, cu int32
	var bh, cv, az, U, eI, eJ, cw, cx, eK, cy, eL, cz, cA, bi, aA, eM int32
	var cB, eN, eO, L, eP, cC, cD, aB, aC, eQ, aD, eR, eS, eT, aE, eU int32
	var eV, cE, bj, bk, aF, eW, eX, bl, eY, aG, cF, eZ, bm, bn, bo, bp int32
	var e0, cG, e1, cH, e2, aH, cI, cJ, e3, e4, cK, bq, e5, cL, cM, cN int32
	var aI, e6, cO, br, e7, o, p, q, r, s, t, u, v, w, x, y int32
	var e8, e9, fa, fb, fc, fd, n, fe, ff, fg int32
	var cP, cQ, cR int64
	_ = dk
	B = 0
	cS = m.G1
	if cS == 2 {
		goto j
	}
	g = l0
	C = l1
	e = l2
	i = l3
	h = l4
	bs = B
	aJ = B
	bt = B
	bu = B
	bv = B
	bw = B
	bx = B
	aK = B
	by = B
k:
	db = m.G1
	if db == 2 {
		goto l
	}
	l = B
m:
	di = m.G1
	if di == 0 {
		goto n
	}
	V = bs
	j = bt
	W = bu
	b = bv
	aN = bw
	aO = bx
	G = by
o:
	dp = m.G1
	bC = 0
	if base.B2i32(dp == bC)|base.B2i32(l == bC) != 0 {
		goto p
	}
	f = aO
q:
	ds = m.G1
	if ds == 0 {
		goto r
	}
	X = V
	aR = aJ
	aS = W
	Y = aN
	N = aK
s:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	d = aS
u:
	dA = m.G1
	if dA == 0 {
		goto v
	}
	Z = X
	aa = aR
	ab = Y
w:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	aU = Z
y:
	dI = m.G1
	if dI != 0 {
		goto z
	}
	aV = base.B2i32(aU == 0)
A:
	dJ = m.G1
	if dJ == 0 {
		goto B
	}
	aY = aV
	ac = aa
	bY = ab
	O = N
C:
	dN = m.G1
	if dN == 0 {
		goto D
	}
	ad = aY
	aZ = bY
E:
	dP = m.G1
	if dP == 0 {
		goto F
	}
	ae = ad
	H = ac
	af = aZ
G:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
	ag = af
I:
	dU = m.G1
	if dU == 0 {
		goto J
	}
	a0 = ae
	a1 = H
	A = ag
d:
	dV = m.G1
	if dV == 0 {
		goto K
	}
	ah = a0
	P = a1
	Q = O
L:
	dW = m.G1
	if dW == 0 {
		goto M
	}
	ai = ah
N:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(l == 4) != 0 {
		goto O
	}
	I = ai
P:
	d3 = m.G1
	if d3 == 0 {
		goto Q
	}
	cc = I
R:
	d4 = m.G1
	if d4 != 0 {
		goto S
	}
	aj = b + 16
T:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(l == 5) != 0 {
		goto U
	}
	ak = aj
V:
	d8 = m.G1
	if d8 == 0 {
		goto W
	}
	cd = ak
X:
	a3 = cd
	al = P
	am = Q
e:
	ea = m.G1
	if ea == 0 {
		goto Y
	}
	a4 = a3
Z:
	ec = m.G1
	if ec == 0 {
		goto aa
	}
	an = a4
	R = al
	ao = j
	S = am
ab:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(l == 6) != 0 {
		goto ac
	}
ad:
	eg = m.G1
	if eg == 0 {
		goto ae
	}
	ap = an
	a6 = ao
af:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(l == 7) != 0 {
		goto ag
	}
	z = ap
ah:
	em = m.G1
	if em == 0 {
		goto ai
	}
	aq = R
	ar = a6
	a7 = S
aj:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(l == 8) != 0 {
		goto ak
	}
	J = ar
al:
	eu = m.G1
	if eu == 0 {
		goto am
	}
	as = aq
	at = J
	ba = a7
an:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(l == 9) != 0 {
		goto ao
	}
	T = at
ap:
	eB = m.G1
	if eB == 0 {
		goto aq
	}
	cp = as
ar:
	au = z
	av = cp
	bc = T
	aw = ba
f:
	eC = m.G1
	if eC == 0 {
		goto as
	}
	cr = av
	cs = bc
	ct = aw
at:
	D = au
	ax = cr
	ay = cs
	E = A
	K = ct
b:
	eF = m.G1
	if eF == 0 {
		goto au
	}
	bg = ay
av:
	eH = m.G1
	if eH == 0 {
		goto aw
	}
	az = ax
	U = bg
ax:
	eI = m.G1
	if eI == 0 {
		goto ay
	}
	bi = i
	aA = d
az:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(l == 10) != 0 {
		goto aA
	}
	L = aA
aB:
	eP = m.G1
	if eP == 0 {
		goto aC
	}
	aB = bi
	aC = L
aD:
	eQ = m.G1
	if eQ != 0 {
		goto aE
	}
	aD = b + 16
aF:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(l == 11) != 0 {
		goto aG
	}
	aE = aB
aH:
	eU = m.G1
	if eU == 0 {
		goto aI
	}
	cE = aE
aJ:
	bj = cE
	bk = aD
	aF = aC
g:
	eW = m.G1
	if eW == 0 {
		goto aK
	}
	bl = bj
aL:
	eY = m.G1
	if eY == 0 {
		goto aM
	}
	bm = e
	bn = bl
	bo = h
	bp = aF
aN:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(l == 12) != 0 {
		goto aO
	}
aP:
	cH = bp
aQ:
	e2 = m.G1
	if e2 == 0 {
		goto aR
	}
	cK = cH
aS:
	bq = cK
h:
	e5 = m.G1
	if e5 == 0 {
		goto aT
	}
	aI = bq
c:
	e6 = m.G1
	if e6 != 0 {
		goto aU
	}
	cO = 0
aV:
	br = cO
i:
	e7 = m.G1
	if e7 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 56
	cW = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	cY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+32))
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+48))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+52))
	da = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = cX
	C = da
	e = cY
	i = cZ
	h = c0
	bs = c1
	aJ = c2
	bt = c4
	bu = c5
	bv = c3
	bw = c6
	bx = c7
	aK = c8
	by = c9
	goto k
a:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = y
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = G
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 56
	m.StepsLeft = c
	return 0
l:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	l = dh
	goto m
n:
	dj = m.G0
	F = dj - 48
	m.G0 = F
	dk = base.B2i32(h == 2)
	if h == 2 {
		goto aX
	}
	bz = 28
aY:
	dl = *(*int32)(unsafe.Add(a, uint32(bz+e)))
	if h == 2 {
		goto aZ
	}
	bA = 32
a0:
	dm = *(*int32)(unsafe.Add(a, uint32(bA+e)))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = aL
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = 0
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bB = F + 32
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = bB
	if dn&16 != 0 {
		goto a1
	}
	aM = aL
a2:
	V = aM + 44
	j = dm
	W = aL
	b = F
	aN = bB
	aO = aM
	G = dl
	goto o
aX:
	bz = 32
	goto aY
aZ:
	bA = 28
	goto a0
a1:
	do = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aM = do
	goto a2
p:
	m.StepsLeft = c - 1
	dq = Fn6783(m, V, 36)
	a = m.M
	c = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		o = e
		p = i
		q = h
		r = V
		s = aJ
		t = j
		u = W
		v = aN
		w = aO
		x = aK
		y = 0
		goto a
	}
	f = dq
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	aP = g + 8
	dt = *(*int32)(unsafe.Add(a, uint32(aP)))
	bD = dt + 68
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = bE + 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF
	cP = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+24))) = cP
	bG = 16
	*(*int64)(unsafe.Add(a, uint32(f+bG))) = cP
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bE
	bH = f + 32
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	bI = du & 192
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(bI)
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if dv&bG != 0 {
		goto a3
	}
	aQ = W
a4:
	X = aP
	aR = bI
	aS = aQ
	Y = aQ + 44
	N = bF
	goto s
a3:
	dw = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = dw
	goto a4
t:
	m.StepsLeft = c - 1
	dy = Fn6783(m, Y, 36)
	a = m.M
	c = m.StepsLeft
	bJ = 1
	dz = m.G1
	if dz == bJ {
		o = e
		p = i
		q = h
		r = X
		s = aR
		t = j
		u = aS
		v = Y
		w = f
		x = N
		y = bJ
		goto a
	}
	d = dy
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	dB = *(*int32)(unsafe.Add(a, uint32(X)))
	bK = dB + 68
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL + 1
	bM = 32
	bN = d + bM
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	bO = dC & 192
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(bO)
	bP = 24
	cQ = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+bP))) = cQ
	*(*int64)(unsafe.Add(a, uint32(d+16))) = cQ
	*(*int32)(unsafe.Add(a, uint32(d+12))) = bL
	aT = *(*int32)(unsafe.Add(a, uint32(e+bP)))
	dD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if dD&32512 == 256 {
		goto a5
	}
	bQ = aT
a6:
	Z = bQ
	aa = bO
	ab = b + bM
	goto w
a5:
	dE = *(*int32)(unsafe.Add(a, uint32(aT+24)))
	bQ = dE
	goto a6
x:
	m.StepsLeft = c - 1
	dG = Fn6978(m, g, ab, Z, f, d)
	a = m.M
	c = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		o = e
		p = i
		q = h
		r = Z
		s = aa
		t = j
		u = d
		v = ab
		w = f
		x = N
		y = 2
		goto a
	}
	aU = dG
	goto y
z:
	aV = aU
	goto A
B:
	if aV != 0 {
		aI = d
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bS = 0
	bT = base.B2i32(bR == bS)
	if bT == bS {
		goto a7
	}
	bV = aa
	bW = bT
	bX = N
a8:
	dM = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aY = dM
	ac = bV
	bY = bW
	O = bX
	goto C
a7:
	aW = C + 12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	bU = aX + 4
	*(*int32)(unsafe.Add(a, uint32(bU))) = bR
	dK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aW))) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(dL+8))) = aX
	bV = aX
	bW = aW
	bX = bU
	goto a8
D:
	if aY != 0 {
		b0 = 0
		dO = *(*int32)(unsafe.Add(a, uint32(d+28)))
		ad = base.B2i32(dO == b0)
		aZ = b0
		goto E
	}
	bZ = 0
	D = bZ
	ax = ac
	ay = j
	E = bZ
	K = O
	goto b
F:
	if ad != 0 {
		a0 = ad
		a1 = ac
		A = aZ
		goto d
	}
	if h == 2 {
		goto a9
	}
	b1 = 25191811
ba:
	dQ = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ae = dQ
	H = b1
	af = e + 4
	goto G
a9:
	b1 = 25253625
	goto ba
H:
	m.StepsLeft = c - 1
	dS = Fn6979(m, g, ae, af, H)
	a = m.M
	c = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		o = e
		p = i
		q = h
		r = ae
		s = H
		t = j
		u = d
		v = af
		w = f
		x = O
		y = 3
		goto a
	}
	ag = dS
	goto I
J:
	b2 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if b2 != 0 {
		a0 = b2
		a1 = H
		A = ag
		goto d
	}
	D = 0
	ax = H
	ay = j
	E = ag
	K = O
	goto b
K:
	b3 = f + 8
	b4 = C + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = a2
	*(*int32)(unsafe.Add(a, uint32(b4))) = f
	*(*int32)(unsafe.Add(a, uint32(a2+4))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	b5 = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b5
	ah = b5
	P = a2
	Q = b3
	goto L
M:
	if j != 0 {
		cc = ah
		goto R
	}
	if i != 0 {
		a3 = ah
		al = P
		am = Q
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(g+8)))
	b6 = *(*int32)(unsafe.Add(a, uint32(dX - -64)))
	if b6 != 0 {
		goto bb
	}
	dY = *(*int32)(unsafe.Add(a, uint32(g+4)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+36)))
	b7 = dZ
bc:
	ai = b7
	goto N
bb:
	b7 = b6
	goto bc
O:
	b8 = 0
	m.StepsLeft = c - 1
	d1 = Fn6779(m, g, ai, -1, 14, b8, b8)
	a = m.M
	c = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		o = e
		p = i
		q = h
		r = ai
		s = P
		t = j
		u = d
		v = A
		w = f
		x = Q
		y = 4
		goto a
	}
	I = d1
	goto P
Q:
	b9 = I + 8
	ca = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	cb = ca + 4
	*(*int32)(unsafe.Add(a, uint32(cb))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	a3 = I
	al = cb
	am = b9
	goto e
S:
	aj = cc
	goto T
U:
	m.StepsLeft = c - 1
	d6 = Fn6789(m, g, aj, j, i)
	a = m.M
	c = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		o = e
		p = i
		q = h
		r = aj
		s = P
		t = j
		u = d
		v = A
		w = f
		x = Q
		y = 5
		goto a
	}
	ak = d6
	goto V
W:
	d9 = base.B2i32(ak == 0)
	if ak == 0 {
		aI = d
		goto c
	}
	cd = d9
	goto X
Y:
	eb = *(*int32)(unsafe.Add(a, uint32(d+28)))
	a4 = eb
	goto Z
aa:
	if a4 == 0 {
		goto bd
	}
	if j != 0 {
		goto be
	}
	a5 = e
bf:
	ed = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	if h == 2 {
		goto bg
	}
	ce = 25262792
bh:
	an = 0
	R = a5 + 4
	ao = ed
	S = ce
	goto ab
bd:
	au = 0
	av = al
	bc = j
	aw = am
	goto f
be:
	a5 = j
	goto bf
bg:
	ce = 25236837
	goto bh
ac:
	m.StepsLeft = c - 1
	Fn6980(m, g, C, R, ao, 0, S, A)
	a = m.M
	c = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		o = e
		p = i
		q = h
		r = an
		s = R
		t = ao
		u = d
		v = A
		w = f
		x = S
		y = 6
		goto a
	}
	goto ad
ae:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	eh = base.B2i32(cf&16 == 0)
	if cf&16 == 0 {
		goto bi
	}
	ei = *(*int32)(unsafe.Add(a, uint32(g+8)))
	cg = ei
bj:
	ap = cg + 44
	a6 = eh
	goto af
bi:
	cg = an
	goto bj
ag:
	m.StepsLeft = c - 1
	ek = Fn6783(m, ap, 36)
	a = m.M
	c = m.StepsLeft
	el = m.G1
	if el == 1 {
		o = e
		p = i
		q = h
		r = ap
		s = R
		t = a6
		u = d
		v = A
		w = f
		x = S
		y = 7
		goto a
	}
	z = ek
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(z))) = 1
	en = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ch = en + 68
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci + 1
	cj = z + 32
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	ck = eo & 192
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(ck)
	cR = 4294967295
	*(*int64)(unsafe.Add(a, uint32(z+24))) = cR
	*(*int64)(unsafe.Add(a, uint32(z+16))) = cR
	*(*int32)(unsafe.Add(a, uint32(z+12))) = ci
	ep = *(*int32)(unsafe.Add(a, uint32(e+20)))
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	aq = eq >> 15
	ar = ep
	a7 = ck
	goto aj
ak:
	cl = 1
	m.StepsLeft = c - 1
	es = Fn6782(m, g, aq, ar, 23, cl, b)
	a = m.M
	c = m.StepsLeft
	et = m.G1
	if et == cl {
		o = e
		p = i
		q = h
		r = z
		s = aq
		t = ar
		u = d
		v = A
		w = f
		x = a7
		y = 8
		goto a
	}
	J = es
	goto al
am:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = cm
	*(*int32)(unsafe.Add(a, uint32(cm+4))) = J
	a8 = z + 28
	ev = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = ev + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	if i != 0 {
		au = z
		av = a8
		bc = J
		aw = a9
		goto f
	}
	ew = *(*int32)(unsafe.Add(a, uint32(e)))
	ex = *(*int32)(unsafe.Add(a, uint32(e+20)))
	as = ex
	at = ew >> 15
	ba = a9
	goto an
ao:
	cn = 9
	co = 0
	m.StepsLeft = c - 1
	ez = Fn6779(m, g, at, as, cn, co, co)
	a = m.M
	c = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		o = e
		p = i
		q = h
		r = z
		s = as
		t = at
		u = d
		v = A
		w = f
		x = ba
		y = cn
		goto a
	}
	T = ez
	goto ap
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = bb
	*(*int32)(unsafe.Add(a, uint32(bb+4))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	cp = bb
	goto ar
as:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bd == 0 {
		D = au
		ax = av
		ay = bd
		E = A
		K = aw
		goto b
	}
	be = C + 12
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = bd
	eD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(be))) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cq = eE + 8
	*(*int32)(unsafe.Add(a, uint32(cq))) = bf
	cr = be
	cs = cq
	ct = bf
	goto at
au:
	eG = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bg = base.B2i32(eG == 0)
	goto av
aw:
	if bg != 0 {
		bq = d
		goto h
	}
	cu = C + 12
	bh = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bh
	*(*int32)(unsafe.Add(a, uint32(cu))) = d
	*(*int32)(unsafe.Add(a, uint32(bh+4))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	cv = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cv
	az = bh
	U = cv
	goto ax
ay:
	if G != 0 {
		aB = i
		aC = d
		goto aD
	}
	if i != 0 {
		bj = i
		bk = U
		aF = d
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	cw = eJ - -64
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if cx != 0 {
		goto bk
	}
	eK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cy = eK + 36
	eL = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = cy
	cA = eL
bl:
	bi = cz
	aA = cA
	goto az
bk:
	cz = cw
	cA = cx
	goto bl
aA:
	cB = 0
	m.StepsLeft = c - 1
	eN = Fn6779(m, g, aA, -1, 14, cB, cB)
	a = m.M
	c = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		o = e
		p = bi
		q = h
		r = D
		s = az
		t = U
		u = aA
		v = E
		w = f
		x = K
		y = 10
		goto a
	}
	L = eN
	goto aB
aC:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = cC
	cD = cC + 4
	*(*int32)(unsafe.Add(a, uint32(cD))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	bj = cD
	bk = U
	aF = L
	goto g
aE:
	aD = U
	goto aF
aG:
	m.StepsLeft = c - 1
	eS = Fn6789(m, g, aD, G, aB)
	a = m.M
	c = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		o = e
		p = aB
		q = h
		r = D
		s = az
		t = aD
		u = aC
		v = E
		w = f
		x = K
		y = 11
		goto a
	}
	aE = eS
	goto aH
aI:
	eV = base.B2i32(aE == 0)
	if aE == 0 {
		aI = aC
		goto c
	}
	cE = eV
	goto aJ
aK:
	eX = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bl = base.B2i32(eX == 0)
	goto aL
aM:
	if bl != 0 {
		cH = aF
		goto aQ
	}
	if G != 0 {
		goto bm
	}
	aG = e
bn:
	if h == 2 {
		goto bo
	}
	cF = 25236837
bp:
	eZ = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	bm = aG + 4
	bn = eZ
	bo = cF
	bp = aG
	goto aN
bm:
	aG = G
	goto bn
bo:
	cF = 25262792
	goto bp
aO:
	cG = 1
	m.StepsLeft = c - 1
	Fn6980(m, g, C, bm, bn, cG, bo, E)
	a = m.M
	c = m.StepsLeft
	e1 = m.G1
	if e1 == cG {
		o = bm
		p = bn
		q = bo
		r = D
		s = az
		t = bk
		u = bp
		v = E
		w = f
		x = K
		y = 12
		goto a
	}
	goto aP
aR:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aH == 0 {
		bq = aH
		goto h
	}
	cI = C + 12
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ+4))) = aH
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cI))) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(e4+8))) = cJ
	cK = aH
	goto aS
aT:
	cL = 1
	if D == 0 {
		br = cL
		goto i
	}
	cM = C + 12
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = cN
	*(*int32)(unsafe.Add(a, uint32(cM))) = D
	*(*int32)(unsafe.Add(a, uint32(cN+4))) = D
	br = cL
	goto i
aU:
	cO = aI
	goto aV
aW:
	m.G0 = b + 48
	m.StepsLeft = c
	return br
}
func Fn7067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, cK, cL, cM, cN, cO, v, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, bE, bF, at, bG, y, z, bH, bI, bJ, bK, cZ, c0, c1, c2, c3 int32
	var c4, c5, i, c6, c7, R, G, bL, w, au, aW, A, bM, c8, aX, aY int32
	var c9, bN, aZ, X, a0, bO, bP, bQ, bR, bS, a1, a2, a3, da, av, db int32
	var bT, aw, a4, ax, ay, dc, az, a5, bU, dd, bV, S, bW, bX, bY, bZ int32
	var f, b0, h, c, j, d, e, t, g, b1, de, df, u, dg, dh, Y int32
	var di, b2, b3, dj, dk, b4, dl, dm, Z, dn, b5, do, dp, aA, dq, aB int32
	var dr, b6, ds, dt, aa, du, a6, a7, a8, dv, b7, C, H, b8, dw, dx int32
	var D, dy, b9, dz, dA, dB, dC, ca, dD, dE, aC, dF, cb, dG, dH, ab int32
	var dI, a9, ba, bb, dJ, cc, aD, ac, ad, dK, cd, dL, dM, aE, dN, ce int32
	var dO, dP, ae, dQ, bc, bd, be, dR, cf, cg, aF, aG, dS, aH, dT, ch int32
	var dU, dV, af, dW, bf, bg, bh, dX, ci, ag, ah, aI, dY, dZ, d0, bi int32
	var bj, cj, d1, d2, ai, aj, d3, ck, d4, d5, d6, d7, aJ, B, cl, d8 int32
	var cm, aK, d9, ea, eb, ak, ec, bk, E, ed, bl, cn, al, ee, aL, co int32
	var ef, cp, eg, cq, bm, eh, aM, cr, cs, ei, ej, bn, am, an, aN, ek int32
	var ct, el, em, ao, en, bo, cu, bp, eo, cv, aO, aP, aQ, aR, ep, cw int32
	var cx, cy, eq, cz, cA, cB, aS, F, ap, T, U, V, er, aT, es, cC int32
	var et, eu, aq, ev, cD, bq, cE, br, ew, ex, ey, aU, aV, bs, ar, bt int32
	var ez, cF, eA, eB, as, eC, bu, bv, eD, cG, cH, cI, cJ, I, J, K int32
	var L, N, O, P, Q, eE, bw, bx, by, bz, bA, bB, bC, bD, eF, eG int32
	var k, l, n, o, p, q, r, s, eH, eI, eJ, eK, eL, eM, x, eN int32
	var eO, eP int32
	_ = dc
	W = 0
	cK = m.G1
	if cK == 2 {
		goto h
	}
	bE = l0
	bF = l1
	at = l2
	bG = l3
	y = l4
	z = l5
	bH = W
	bI = W
	bJ = W
	bK = W
i:
	cZ = m.G1
	if cZ == 2 {
		goto j
	}
	i = W
k:
	c6 = m.G1
	if c6 == 0 {
		goto l
	}
	bY = bH
	bZ = bI
	f = bJ
	b0 = bK
m:
	h = bE
	c = bF
	j = at
	d = bG
	e = z
	t = bY
	g = bZ
	b1 = b0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto o
	}
	u = b1
p:
	dg = m.G1
	if dg == 0 {
		goto q
	}
	Y = u
r:
	di = m.G1
	b2 = 0
	if base.B2i32(di == b2)|base.B2i32(i == b2) != 0 {
		goto s
	}
t:
	dk = m.G1
	if dk == 0 {
		bw = h
		bx = c
		by = j
		bz = d
		bA = e
		bB = t
		bC = g
		bD = Y
		goto g
	}
	b4 = Y
u:
	dl = m.G1
	if dl == 0 {
		goto v
	}
	Z = b4
w:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	dp = m.G1
	if dp == 0 {
		bw = h
		bx = c
		by = j
		bz = d
		bA = e
		bB = t
		bC = g
		bD = Z
		goto g
	}
	aA = Z
z:
	dq = m.G1
	if dq == 0 {
		goto A
	}
	aB = j
B:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	aa = t
D:
	du = m.G1
	if du == 0 {
		goto E
	}
	C = aB
	H = aa
	b8 = aA
F:
	dw = m.G1
	if dw == 0 {
		goto G
	}
	D = b8
H:
	dy = m.G1
	if D != 0 {
		goto I
	}
	b9 = 1
J:
	if b9 != 0 {
		goto K
	}
L:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	dE = m.G1
	if dE == 0 {
		goto O
	}
	aC = C
P:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(i == 5) != 0 {
		goto Q
	}
	ab = H
R:
	dI = m.G1
	if dI == 0 {
		goto S
	}
	aD = aC
	ac = ab
	ad = D
T:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
V:
	dM = m.G1
	if dM == 0 {
		goto W
	}
	aE = aD
X:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(i == 7) != 0 {
		goto Y
	}
	ae = ac
Z:
	dQ = m.G1
	if dQ == 0 {
		goto aa
	}
	cg = aE
	aF = ae
	aG = ad
ab:
	dS = m.G1
	if dS == 0 {
		goto ac
	}
	aH = cg
ad:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(i == 8) != 0 {
		goto ae
	}
	af = aF
af:
	dW = m.G1
	if dW == 0 {
		goto ag
	}
	ag = aH
	ah = af
	aI = aG
ah:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(i == 9) != 0 {
		goto ai
	}
aj:
	d0 = m.G1
	if d0 == 0 {
		I = h
		J = c
		K = ag
		L = d
		N = e
		O = ah
		P = g
		Q = aI
		goto b
	}
	bi = ag
	bj = ah
	cj = aI
ak:
	d1 = m.G1
	if d1 == 0 {
		goto al
	}
	ai = bi
	aj = cj
am:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(i == 10) != 0 {
		goto an
	}
ao:
	d5 = m.G1
	if d5 == 0 {
		goto ap
	}
	aJ = ai
	B = bj
	cl = aj
aq:
	d8 = m.G1
	if d8 == 0 {
		goto ar
	}
	aK = cl
as:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(i == 11) != 0 {
		goto at
	}
au:
	eb = m.G1
	if eb == 0 {
		goto av
	}
	bk = aJ
	E = aK
aw:
	ed = m.G1
	if ed == 0 {
		goto ax
	}
	am = bk
	an = d
	aN = e
ay:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(i == 12) != 0 {
		goto az
	}
	ao = B
aA:
	en = m.G1
	if en == 0 {
		goto aB
	}
	aO = am
	aP = an
	aQ = aN
	aR = ao
d:
	ep = m.G1
	if ep == 0 {
		goto aC
	}
	cA = aO
	cB = aQ
aD:
	aS = cA
	F = aP
	ap = cB
	T = aR
	U = g
	V = E
e:
	er = m.G1
	if er == 0 {
		goto aE
	}
	aT = aS
aF:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(i == 13) != 0 {
		goto aG
	}
	aq = U
aH:
	ev = m.G1
	if ev == 0 {
		goto aI
	}
	aU = c
	aV = aT
	bs = ap
	ar = T
	bt = aq
aJ:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(i == 14) != 0 {
		goto aK
	}
	as = bt
aL:
	eC = m.G1
	if eC == 0 {
		goto aM
	}
	cH = h
	cI = aV
	cJ = ar
aN:
	I = cH
	J = aU
	K = cI
	L = F
	N = bs
	O = cJ
	P = as
	Q = V
b:
	eE = m.G1
	if eE == 0 {
		goto aO
	}
	bw = I
	bx = J
	by = K
	bz = L
	bA = N
	bB = O
	bC = P
	bD = Q
g:
	eF = m.G1
	if eF == 0 {
		goto aP
	}
	m.StepsLeft = b
	return
h:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 40
	cO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(v)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+36))
	cY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bE = cP
	bF = cY
	at = cQ
	bG = cR
	y = cS
	z = cT
	bH = cU
	bI = cV
	bJ = cW
	bK = cX
	goto i
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = s
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = r
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 40
	m.StepsLeft = b
	return
j:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	i = c5
	goto k
l:
	c7 = m.G0
	R = c7 - 144
	m.G0 = R
	G = *(*int32)(unsafe.Add(a, uint32(z - -64)))
	bL = 8
	w = *(*int32)(unsafe.Add(a, uint32(at+bL)))
	au = *(*int32)(unsafe.Add(a, uint32(z+60)))
	aW = *(*int32)(unsafe.Add(a, uint32(au+bL)))
	A = *(*int32)(unsafe.Add(a, uint32(z+112)))
	bM = aW + A<<2
	c8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if uint32(c8) <= uint32(w) {
		goto aQ
	}
	bR = A - 8
	if uint32(A) < uint32(bR) {
		goto aR
	}
	bS = bR
aS:
	a1 = A
	a2 = bM - 4
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a1) <= uint32(bS) {
		goto f
	}
	a3 = a1 - 1
	da = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(w) < uint32(da) {
		a1 = a3
		a2 = a2 - 4
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(z+112))) = a3
	S = a3 + G
c:
	*(*int32)(unsafe.Add(a, uint32(R)+136)) = S
	bW = at + 4
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(R)+140)) = bX
	bY = S
	bZ = bX
	f = R
	b0 = bW
	goto m
f:
	av = R + 112
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	bT = *(*int32)(unsafe.Add(a, uint32(au+8)))
	aw = 0
	a4 = db - 1
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(uint32(a4-aw)>>1) + aw
	ay = *(*int32)(unsafe.Add(a, uint32(bT+ax<<2)))
	if w == ay {
		goto aV
	}
	dc = base.B2i32(uint32(ay) < uint32(w))
	if uint32(ay) < uint32(w) {
		goto aW
	}
	az = aw
aX:
	if uint32(ay) < uint32(w) {
		goto aY
	}
	a5 = ax - 1
aZ:
	if uint32(az) <= uint32(a5) {
		aw = az
		a4 = a5
		goto aU
	}
	bU = az - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = bU + G
	dd = *(*int32)(unsafe.Add(a, uint32(bT+bU<<2)))
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = w - dd
a0:
	bV = *(*int32)(unsafe.Add(a, uint32(R)+112))
	*(*int32)(unsafe.Add(a, uint32(z+112))) = bV - G
	S = bV
	goto c
aQ:
	aX = A + 1
	aY = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(aX) < uint32(aY) {
		goto a1
	}
a2:
	S = A + G
	goto c
a3:
	bN = A + 9
	if uint32(bN) < uint32(aY) {
		goto a4
	}
	aZ = aY
a5:
	if uint32(aZ) <= uint32(aX) {
		goto f
	}
	X = A
	a0 = aW + A<<2 + 4
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(w) < uint32(bO) {
		goto a7
	}
	if bO == w {
		goto a8
	}
	bQ = X + 1
	if aZ-1 != bQ {
		X = bQ
		a0 = a0 + 4
		goto a6
	}
	goto f
a1:
	c9 = *(*int32)(unsafe.Add(a, uint32(aX<<2+aW)))
	if uint32(c9) <= uint32(w) {
		goto a3
	}
	goto a2
a4:
	aZ = bN
	goto a5
a7:
	*(*int32)(unsafe.Add(a, uint32(z+112))) = X
	S = X + G
	goto c
a8:
	bP = X + 1
	*(*int32)(unsafe.Add(a, uint32(z+112))) = bP
	S = bP + G
	goto c
aR:
	bS = 0
	goto aS
aV:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = G + ax
	goto a0
aW:
	az = ax + 1
	goto aX
aY:
	a5 = a4
	goto aZ
o:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	u = df - 4
	goto p
q:
	switch u {
	case 0:
	default:
		aJ = j
		B = t
		cl = u
		goto aq
	case 2:
		C = j
		H = t
		b8 = u
		goto F
	case 42:
		bi = j
		bj = t
		cj = u
		goto ak
	case 48, 104:
		aA = u
		goto z
	case 50:
		ag = j
		ah = t
		aI = u
		goto ah
	case 51, 65, 79, 89, 120, 122, 138, 140, 141:
		cg = j
		aF = t
		aG = u
		goto ab
	case 82:
		aD = j
		ac = t
		ad = u
		goto T
	case 111:
		b4 = u
		goto u
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j+16)))
	Y = dh
	goto r
s:
	b3 = 0
	m.StepsLeft = b - 1
	Fn7092(m, h, c, Y, b3, y, e)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		k = c
		l = j
		n = d
		o = e
		p = t
		q = g
		r = Y
		s = b3
		goto a
	}
	goto t
v:
	dm = *(*int32)(unsafe.Add(a, uint32(j+16)))
	Z = dm
	goto w
x:
	m.StepsLeft = b - 1
	Fn7092(m, h, c, Z, d, 0, e)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	do = m.G1
	if do == b5 {
		k = c
		l = j
		n = d
		o = e
		p = t
		q = g
		r = Z
		s = b5
		goto a
	}
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = y
	aB = f + 48
	goto B
C:
	b6 = 1
	m.StepsLeft = b - 1
	ds = Fn6782(m, h, t, g, 23, b6, aB)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == b6 {
		k = c
		l = aB
		n = d
		o = e
		p = t
		q = g
		r = aA
		s = 2
		goto a
	}
	aa = ds
	goto D
E:
	a6 = c + 12
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = a7
	*(*int32)(unsafe.Add(a, uint32(a6))) = aa
	*(*int32)(unsafe.Add(a, uint32(a7+4))) = aa
	a8 = y + 28
	dv = *(*int32)(unsafe.Add(a, uint32(a8)))
	b7 = dv + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = b7
	I = b7
	J = c
	K = a7
	L = d
	N = e
	O = a8
	P = a6
	Q = aA
	goto b
G:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(C+2))))
	D = base.B2i32(dx&4 == 0)
	goto H
I:
	b9 = dy
	goto J
K:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 3) != 0 {
		goto a9
	}
ba:
	dB = m.G1
	if dB == 0 {
		aS = C
		F = d
		ap = e
		T = H
		U = g
		V = D
		goto e
	}
	goto L
a9:
	m.StepsLeft = b - 1
	Fn6827(m, h, C, c, 0, e)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		k = c
		l = C
		n = d
		o = e
		p = H
		q = g
		r = D
		s = 3
		goto a
	}
	goto ba
M:
	ca = 1
	m.StepsLeft = b - 1
	Fn6827(m, h, C, c, ca, e)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == ca {
		k = c
		l = C
		n = d
		o = e
		p = H
		q = g
		r = D
		s = 4
		goto a
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = d
	aC = f - -64
	goto P
Q:
	cb = 1
	m.StepsLeft = b - 1
	dG = Fn6782(m, h, H, g, 23, cb, aC)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == cb {
		k = c
		l = aC
		n = d
		o = e
		p = H
		q = g
		r = D
		s = 5
		goto a
	}
	ab = dG
	goto R
S:
	a9 = c + 12
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = ba
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab
	*(*int32)(unsafe.Add(a, uint32(ba+4))) = ab
	bb = d + 28
	dJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	cc = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cc
	I = cc
	J = c
	K = ba
	L = d
	N = e
	O = bb
	P = a9
	Q = D
	goto b
U:
	cd = 1
	m.StepsLeft = b - 1
	Fn6827(m, h, aD, c, cd, e)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == cd {
		k = c
		l = aD
		n = d
		o = e
		p = ac
		q = g
		r = ad
		s = 6
		goto a
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = d
	aE = f + 80
	goto X
Y:
	ce = 1
	m.StepsLeft = b - 1
	dO = Fn6782(m, h, ac, g, 23, ce, aE)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == ce {
		k = c
		l = aE
		n = d
		o = e
		p = ac
		q = g
		r = ad
		s = 7
		goto a
	}
	ae = dO
	goto Z
aa:
	bc = c + 12
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = bd
	*(*int32)(unsafe.Add(a, uint32(bc))) = ae
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = ae
	be = d + 28
	dR = *(*int32)(unsafe.Add(a, uint32(be)))
	cf = dR + 1
	*(*int32)(unsafe.Add(a, uint32(be))) = cf
	I = cf
	J = c
	K = bd
	L = d
	N = e
	O = be
	P = bc
	Q = ad
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = d
	aH = f + 96
	goto ad
ae:
	ch = 1
	m.StepsLeft = b - 1
	dU = Fn6782(m, h, aF, g, 23, ch, aH)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == ch {
		k = c
		l = aH
		n = d
		o = e
		p = aF
		q = g
		r = aG
		s = 8
		goto a
	}
	af = dU
	goto af
ag:
	bf = c + 12
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(af+8))) = bg
	*(*int32)(unsafe.Add(a, uint32(bf))) = af
	*(*int32)(unsafe.Add(a, uint32(bg+4))) = af
	bh = d + 28
	dX = *(*int32)(unsafe.Add(a, uint32(bh)))
	ci = dX + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ci
	I = ci
	J = c
	K = bg
	L = d
	N = e
	O = bh
	P = bf
	Q = aG
	goto b
ai:
	m.StepsLeft = b - 1
	Fn6859(m, ag, y, d, h, ah, c, 0, e)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		k = c
		l = ag
		n = d
		o = e
		p = ah
		q = g
		r = aI
		s = 9
		goto a
	}
	goto aj
al:
	d2 = *(*int32)(unsafe.Add(a, uint32(bi+24)))
	ai = d2
	aj = f + 136
	goto am
an:
	ck = 1
	m.StepsLeft = b - 1
	Fn6858(m, h, ai, aj, c, 0, e, ck)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == ck {
		k = c
		l = ai
		n = d
		o = e
		p = bj
		q = g
		r = aj
		s = 10
		goto a
	}
	goto ao
ap:
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+140))
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+136))
	aS = ai
	F = d
	ap = e
	T = d7
	U = d6
	V = aj
	goto e
ar:
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = 0
	cm = f + 112
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = cm
	aK = cm
	goto as
at:
	m.StepsLeft = b - 1
	Fn6827(m, h, aJ, aK, 0, e)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		k = c
		l = aJ
		n = d
		o = e
		p = B
		q = g
		r = aK
		s = 11
		goto a
	}
	goto au
av:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+116))
	ec = base.B2i32(ak == 0)
	if ak == 0 {
		aS = ec
		F = d
		ap = e
		T = B
		U = g
		V = ak
		goto e
	}
	bk = ak
	E = ak
	goto aw
ax:
	bl = bk
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(bl)))
	al = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	ee = base.B2i32(cn&-2 == 2)
	if cn&-2 == 2 {
		goto bc
	}
	if al != 0 {
		bl = al
		goto bb
	}
	aO = al
	aP = d
	aQ = ee
	aR = B
	goto d
bc:
	if al != 0 {
		goto bd
	}
be:
	eg = *(*int32)(unsafe.Add(a, uint32(E)))
	if eg&-2 != 2 {
		goto bf
	}
	aM = E
bg:
	cr = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	cs = base.B2i32(cr != 7)
	if cr != 7 {
		aO = aM
		aP = d
		aQ = cs
		aR = B
		goto d
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aM+24)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	if ej&-3 != 0 {
		goto bh
	}
	bn = y
bi:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bn
	am = bn
	an = f + 32
	aN = cs
	goto ay
bd:
	aL = al
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(aL)))
	ef = base.B2i32(co&-2 == 2)
	if co&-2 == 2 {
		aO = aL
		aP = d
		aQ = ef
		aR = B
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if cp != 0 {
		aL = cp
		goto bj
	}
	goto be
bf:
	cq = E
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(cq+4)))
	eh = *(*int32)(unsafe.Add(a, uint32(bm)))
	if eh&-2 != 2 {
		cq = bm
		goto bk
	}
	aM = bm
	goto bg
bh:
	bn = d
	goto bi
az:
	ct = 1
	m.StepsLeft = b - 1
	el = Fn6782(m, h, B, g, 23, ct, an)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == ct {
		k = c
		l = am
		n = an
		o = aN
		p = B
		q = g
		r = E
		s = 12
		goto a
	}
	ao = el
	goto aA
aB:
	bo = c + 12
	cu = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = cu
	*(*int32)(unsafe.Add(a, uint32(bo))) = ao
	*(*int32)(unsafe.Add(a, uint32(cu+4))) = ao
	bp = am + 28
	eo = *(*int32)(unsafe.Add(a, uint32(bp)))
	cv = eo + 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = cv
	I = cv
	J = c
	K = am
	L = an
	N = aN
	O = bp
	P = bo
	Q = E
	goto b
aC:
	cw = c + 12
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx+4))) = E
	cy = *(*int32)(unsafe.Add(a, uint32(f)+124))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy
	eq = *(*int32)(unsafe.Add(a, uint32(f)+116))
	cz = eq + 8
	*(*int32)(unsafe.Add(a, uint32(cz))) = cx
	cA = cz
	cB = cy
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	aT = f + 16
	goto aF
aG:
	cC = 1
	m.StepsLeft = b - 1
	et = Fn6782(m, h, T, U, 15, cC, aT)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == cC {
		k = c
		l = aT
		n = F
		o = ap
		p = T
		q = U
		r = V
		s = 13
		goto a
	}
	aq = et
	goto aH
aI:
	cD = aq + 8
	bq = c + 12
	cE = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	*(*int32)(unsafe.Add(a, uint32(bq))) = aq
	*(*int32)(unsafe.Add(a, uint32(cE+4))) = aq
	br = y + 28
	ew = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ew + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	ex = *(*int32)(unsafe.Add(a, uint32(f)+140))
	ey = *(*int32)(unsafe.Add(a, uint32(f)+136))
	aU = ey
	aV = ex
	bs = cD
	ar = bq
	bt = br
	goto aJ
aK:
	cF = 1
	m.StepsLeft = b - 1
	eA = Fn6782(m, h, aU, aV, 23, cF, f)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == cF {
		k = aU
		l = aV
		n = F
		o = bs
		p = ar
		q = bt
		r = V
		s = 14
		goto a
	}
	as = eA
	goto aL
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as+8))) = bu
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	*(*int32)(unsafe.Add(a, uint32(bu+4))) = as
	bv = F + 28
	eD = *(*int32)(unsafe.Add(a, uint32(bv)))
	cG = eD + 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = cG
	cH = cG
	cI = bu
	cJ = bv
	goto aN
aO:
	m.G0 = f + 144
	m.StepsLeft = b
	return
aP:
	eG = *(*int32)(unsafe.Add(a, uint32(by+20)))
	h = bw
	c = bx
	j = eG
	d = bz
	e = bA
	t = bB
	g = bC
	b1 = bD
	goto n
}
func Fn7333(m *base.Module, l0 float64, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, fO, fP, fQ, fR, fS, z, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var A, dj, aD, aq, dk, ar, o, p, q, f2, f3, f4, f5, f6, f7, f8 int32
	var d, f9, ga, dl, aE, c, gb, aF, gc, gd, ge, v, aG, gf, dm, dn int32
	var gg, gh, do, gi, dp, dq, ab, aH, J, gj, dr, ds, aI, gk, b2, gl int32
	var gm, gn, gp, gq, aJ, gr, gs, gt, gu, b3, b4, dt, du, gv, gw, gx int32
	var gy, gz, gA, gB, dv, gC, gD, aK, gE, aL, b5, b6, gF, dw, dx, gG int32
	var gH, dy, gI, gJ, gK, gL, gM, gN, gO, aM, gP, gQ, gR, dz, dA, gS int32
	var b7, gT, gU, gV, dB, aN, aO, ac, gW, gX, D, gY, gZ, g0, dC, g1 int32
	var dD, dE, g2, aP, aQ, g3, b8, g4, g5, g6, g7, g8, aR, g9, ha, hb int32
	var hc, b9, ca, dF, dG, hd, he, hf, hg, hh, hi, hj, dH, hk, hl, aS int32
	var hm, aT, cb, cc, hn, dI, dJ, ho, hp, dK, hq, hr, hs, ht, hu, hv int32
	var hw, aU, hx, hy, hz, dL, hA, cd, hB, hC, hD, dM, hE, K, dN, dO int32
	var ce, cf, hF, hG, hH, w, aV, hI, dP, hJ, hK, dQ, hL, dR, dS, ad int32
	var aW, L, hM, dT, dU, aX, hN, cg, hO, hP, hQ, hR, hS, aY, hT, hU int32
	var hV, hW, ch, ci, dV, dW, hX, hY, hZ, h0, h1, h2, h3, dX, h4, h5 int32
	var aZ, h6, a0, cj, ck, h7, dY, dZ, h8, h9, d0, ia, ib, ic, id, ie int32
	var ig, ih, a1, ii, ij, ik, d1, il, cl, im, in, io, d2, a2, a3, ae int32
	var ip, iq, E, ir, is, it, d3, iu, d4, d5, iv, a4, a5, iw, cm, ix int32
	var iy, iz, iA, iB, a6, iC, iD, iE, iF, cn, co, d6, d7, iG, iH, iI int32
	var iJ, iK, iL, iM, d8, iN, iO, a7, iP, a8, cp, cq, iQ, d9, ea, iR int32
	var iS, eb, iT, iU, iV, iW, iX, iY, iZ, a9, i0, i1, i2, ec, i3, cr int32
	var i4, i5, i6, ed, i7, t, ee, as, af, ag, i8, i9, ba, ef, ja, eg int32
	var jb, jc, jd, je, jf, bb, jg, jh, ji, jj, at, bc, T, cs, jk, jl int32
	var jm, jn, jo, jp, jq, au, jr, eh, js, jt, ju, N, jv, jw, ei, jx int32
	var ej, jy, ek, bd, be, jz, jA, jB, jC, jD, jE, jF, jG, bf, bg, bh int32
	var bi, jH, jI, jJ, jK, jL, jM, bj, jN, jO, jP, jQ, jR, jS, bk, jT int32
	var bl, jU, jV, jW, x, bm, jX, el, jY, jZ, em, j0, en, eo, ah, bn int32
	var O, j1, ep, eq, bo, j2, ct, j3, j4, j5, j6, j7, bp, j8, j9, ka int32
	var kb, cu, cv, er, es, kc, kd, ke, kf, kg, kh, ki, et, kj, kk, bq int32
	var kl, br, cw, cx, km, eu, ev, kn, ko, ew, kp, kq, kr, ks, kt, ku int32
	var kv, bs, kw, kx, ky, ex, kz, cy, kA, kB, kC, ey, bt, bu, ai, kD int32
	var kE, F, kF, kG, kH, ez, kI, eA, eB, kJ, bv, bw, kK, cz, kL, kM int32
	var kN, kO, kP, bx, kQ, kR, kS, kT, cA, cB, eC, eD, kU, kV, kW, kX int32
	var kY, kZ, k0, eE, k1, k2, by, k3, bz, cC, cD, k4, eF, eG, k5, k6 int32
	var eH, k7, k8, k9, la, lb, lc, ld, bA, le, lf, lg, eI, lh, cE, li int32
	var lj, lk, eJ, ll, P, eK, eL, cF, cG, lm, ln, lo, y, bB, lp, eM int32
	var lq, lr, eN, ls, eO, eP, aj, bC, Q, lt, eQ, eR, bD, lu, cH, lv int32
	var lw, lx, ly, lz, bE, lA, lB, lC, lD, cI, cJ, eS, eT, lE, lF, lG int32
	var lH, lI, lJ, lK, eU, lL, lM, bF, lN, bG, cK, cL, lO, eV, eW, lP int32
	var lQ, eX, lR, lS, lT, lU, lV, lW, lX, bH, lY, lZ, l2, eY, l3, cM int32
	var l4, l5, l6, eZ, bI, bJ, ak, l7, l8, G, l9, e0, ma, mb, e1, mc int32
	var e2, e3, md, bK, bL, me, cN, mf, mg, mh, mi, mj, bM, mk, ml, mm int32
	var mn, cO, cP, e4, e5, mo, mp, mq, mr, ms, mt, mu, e6, mv, mw, bN int32
	var mx, bO, cQ, cR, my, e7, e8, mz, mA, e9, mB, mC, mD, mE, mF, mG int32
	var mH, bP, mI, mJ, mK, fa, mL, cS, mM, mN, mO, fb, mP, R, fc, fd int32
	var fe, ff, mQ, cT, fg, mR, mS, fh, fi, fj, fk, fl, av, al, aw, u int32
	var cU, cV, U, mT, mU, fm, cW, ax, fn, cX, fo, mV, bQ, fp, fq, bR int32
	var cY, cZ, ay, bS, az, bT, bU, mW, c0, mX, mY, mZ, m0, m1, am, m2 int32
	var m3, m4, m5, m6, m7, V, bV, c1, bW, fr, fs, m8, m9, na, nb, nc int32
	var nd, ne, ft, nf, ng, fu, bX, r, nh, fv, fw, ni, fx, c2, c3, c4 int32
	var nj, fy, nk, nl, c5, nm, nn, no, c6, np, nq, nr, ns, nt, nu, nv int32
	var an, nw, nx, ny, fz, nz, c7, nA, s, aA, W, X, ao, nB, c8, ap int32
	var nC, fA, fB, fC, nD, nE, c9, da, db, fD, nF, nG, fE, dc, fF, fG int32
	var fH, aB, Y, Z, aa, H, nH, nI, nJ, nK, nL, S, aC, nM, nN, nO int32
	var nP, fI, nQ, bY, nR, dd, nS, nT, nU, nV, nW, bZ, nX, nY, nZ, n0 int32
	var de, df, fJ, fK, n1, n2, n3, n4, n5, n6, n7, fL, n8, n9, b0, oa int32
	var dg, dh, di, ob, fM, fN, oc, od, oe, of, og, oh, oi, oj, ok, b1 int32
	var ol, om, on, oo, op, oq, or, os, e, f, g, h, i, j, k, l int32
	var n, ot, ou, ov, ow, ox, oy, B, oz, oA, oB int32
	var oC, I float64
	_, _, _, _, _ = jC, jF, nN, oc, oq
	C = 0
	fO = m.G1
	if fO == 2 {
		goto w
	}
	I = l0
	A = l1
	dj = C
	aD = C
	aq = C
	dk = C
	ar = C
	o = C
	p = C
	q = C
x:
	f2 = m.G1
	if f2 == 2 {
		goto y
	}
	d = C
z:
	f9 = m.G1
	if f9 == 0 {
		goto A
	}
	aE = dj
	c = dk
B:
	gb = m.G1
	if gb == 0 {
		goto C
	}
	aF = aE
D:
	gc = m.G1
	if gc == 0 {
		goto E
	}
	v = aF
	aG = aD
F:
	gf = m.G1
	dm = 0
	if base.B2i32(gf == dm)|base.B2i32(d == dm) != 0 {
		goto G
	}
	do = aG
H:
	gi = m.G1
	if gi == 0 {
		goto I
	}
	ab = do
	aH = aq
	J = ar
J:
	gj = m.G1
	if gj == 0 {
		goto K
	}
	aI = aH
L:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(d == 1) != 0 {
		goto M
	}
	b7 = ab
N:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	dB = v
P:
	aN = dB
	aO = b7
	ac = aI
f:
	gW = m.G1
	if gW == 0 {
		goto Q
	}
	D = A
R:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(d == 3) != 0 {
		goto S
	}
	dC = aN
T:
	g1 = m.G1
	if g1 == 0 {
		goto U
	}
	aP = dC
	aQ = aO
V:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(d == 4) != 0 {
		goto W
	}
	cd = aP
X:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
	dM = D
Z:
	hE = m.G1
	if hE == 0 {
		goto b
	}
	K = dM
	dN = cd
	dO = aQ
	ce = ac
	cf = J
aa:
	hF = m.G1
	if hF == 0 {
		goto ab
	}
	w = dN
	aV = dO
ac:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(d == 6) != 0 {
		goto ad
	}
	dQ = aV
ae:
	hL = m.G1
	if hL == 0 {
		goto af
	}
	ad = dQ
	aW = ce
	L = cf
ag:
	hM = m.G1
	if hM == 0 {
		goto ah
	}
	aX = aW
ai:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
	cl = ad
ak:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(d == 8) != 0 {
		goto al
	}
	d2 = w
am:
	a2 = d2
	a3 = cl
	ae = aX
g:
	ip = m.G1
	if ip == 0 {
		goto an
	}
	E = K
ao:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(d == 9) != 0 {
		goto ap
	}
	d3 = a2
aq:
	iu = m.G1
	if iu == 0 {
		goto ar
	}
	a4 = d3
	a5 = a3
as:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(d == 10) != 0 {
		goto at
	}
	cr = a4
au:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(d == 11) != 0 {
		goto av
	}
	ed = E
aw:
	i7 = m.G1
	if i7 == 0 {
		goto b
	}
	t = ed
	ee = cr
	as = a5
	af = ae
	ag = L
ax:
	i8 = m.G1
	i9 = m.G1
	if i9 != 0 {
		goto ay
	}
	ba = base.F64_eq(I, I)
az:
	if ba != 0 {
		goto aA
	}
	ef = 1
aB:
	if ef != 0 {
		goto aC
	}
aD:
	jS = m.G1
	if jS != 0 {
		goto aE
	}
	bk = base.F64_ne(I, float64(0))
aF:
	jT = m.G1
	if jT == 0 {
		goto aG
	}
	bl = bk
aH:
	jU = m.G1
	if jU == 0 {
		goto aI
	}
	x = bl
	bm = as
aJ:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(d == 13) != 0 {
		goto aK
	}
	em = bm
aL:
	j0 = m.G1
	if j0 == 0 {
		goto aM
	}
	ah = em
	bn = af
	O = ag
aN:
	j1 = m.G1
	if j1 == 0 {
		goto aO
	}
	bo = bn
aP:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(d == 14) != 0 {
		goto aQ
	}
	cy = ah
aR:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(d == 15) != 0 {
		goto aS
	}
	ey = x
aT:
	bt = ey
	bu = cy
	ai = bo
h:
	kD = m.G1
	if kD == 0 {
		goto aU
	}
	F = t
aV:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(d == 16) != 0 {
		goto aW
	}
	ez = bt
aX:
	kI = m.G1
	if kI == 0 {
		goto aY
	}
	bv = ez
	bw = bu
aZ:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(d == 17) != 0 {
		goto a0
	}
	cE = bv
a1:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(d == 18) != 0 {
		goto a2
	}
	eJ = F
a3:
	ll = m.G1
	if ll == 0 {
		goto b
	}
	P = eJ
	eK = cE
	eL = bw
	cF = ai
	cG = O
a4:
	lm = m.G1
	if lm == 0 {
		goto a5
	}
	y = eK
	bB = eL
a6:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(d == 19) != 0 {
		goto a7
	}
	eN = bB
a8:
	ls = m.G1
	if ls == 0 {
		goto a9
	}
	aj = eN
	bC = cF
	Q = cG
ba:
	lt = m.G1
	if lt == 0 {
		goto bb
	}
	bD = bC
bc:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(d == 20) != 0 {
		goto bd
	}
	cM = aj
be:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(d == 21) != 0 {
		goto bf
	}
	eZ = y
bg:
	bI = eZ
	bJ = cM
	ak = bD
i:
	l7 = m.G1
	if l7 == 0 {
		goto bh
	}
	G = P
bi:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(d == 22) != 0 {
		goto bj
	}
	e1 = bI
bk:
	mc = m.G1
	if mc == 0 {
		goto bl
	}
	bK = e1
	bL = bJ
bm:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(d == 23) != 0 {
		goto bn
	}
	cS = bK
bo:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(d == 24) != 0 {
		goto bp
	}
	fb = G
bq:
	mP = m.G1
	if mP == 0 {
		goto b
	}
	R = fb
	fc = cS
	fd = bL
	fe = ak
	ff = Q
br:
	mQ = m.G1
	if mQ == 0 {
		goto bs
	}
	av = fc
	al = fd
	aw = fe
	u = ff
	cU = o
	cV = p
	U = q
bt:
	mT = m.G1
	if mT == 0 {
		goto bu
	}
	ay = av
	bS = al
	az = aw
	bT = cU
	bU = cV
bv:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(d == 25) != 0 {
		goto bw
	}
	c7 = bS
bx:
	nA = m.G1
	if nA == 0 {
		aB = ay
		Y = az
		Z = bT
		aa = bU
		H = ay + c7
		goto e
	}
	s = ay
	aA = c7
	W = az
	X = bT
	ao = bU
by:
	nB = m.G1
	if nB != 0 {
		goto bz
	}
	if 0 < s {
		goto bA
	}
	nD = 48
	*(*uint8)(unsafe.Add(a, uint32(c+16|aA))) = uint8(nD)
	nE = 46
	*(*uint8)(unsafe.Add(a, uint32(X+1))) = uint8(nE)
	c9 = aA | 2
	if s != 0 {
		goto bB
	}
	db = c9
	fD = X
bC:
	nF = base.B2i32(u == ao)
	if u == ao {
		dc = nF
		goto j
	}
	nG = base.B2i32(W == 0)
	if W == 0 {
		dc = nG
		goto j
	}
	fE = c + 16 + db
	base.MemoryCopy(m, fE, u, W)
	dc = fE
j:
	fF = dc
	fG = fD
	fH = db + W
bD:
	aB = fF
	Y = W
	Z = fG
	aa = ao
	H = fH
e:
	nH = m.G1
	if nH == 0 {
		goto bE
	}
bF:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(d == 26) != 0 {
		goto bG
	}
bH:
	nK = m.G1
	if nK == 0 {
		goto bI
	}
	S = aB
	aC = u
bJ:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(d == 27) != 0 {
		goto bK
	}
bL:
	nP = m.G1
	if nP == 0 {
		goto bM
	}
	bY = R
bN:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(d == 28) != 0 {
		goto bO
	}
bP:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(d == 29) != 0 {
		goto bQ
	}
b:
	os = m.G1
	if os == 0 {
		goto bR
	}
bS:
	m.StepsLeft = b
	return
w:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 44
	fS = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fS)))
	oC = *(*float64)(unsafe.Add(a, uint32(z)))
	fT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(z)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(z)+24))
	fX = *(*int32)(unsafe.Add(a, uint32(z)+28))
	fY = *(*int32)(unsafe.Add(a, uint32(z)+32))
	fZ = *(*int32)(unsafe.Add(a, uint32(z)+36))
	f0 = *(*int32)(unsafe.Add(a, uint32(z)+40))
	f1 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	I = oC
	A = f1
	dj = fT
	aD = fU
	aq = fV
	dk = fW
	ar = fX
	o = fY
	p = fZ
	q = f0
	goto x
a:
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = n
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox + 4
	oy = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*float64)(unsafe.Add(a, uint32(B))) = I
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = l
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB + 44
	m.StepsLeft = b
	return
y:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	d = f8
	goto z
A:
	ga = m.G0
	dl = ga + -64
	m.G0 = dl
	aE = base.F64_ne(base.F64_abs(I), math.Float64frombits(uint64(0x7ff0000000000000)))
	c = dl
	goto B
C:
	if aE != 0 {
		t = A
		ee = aE
		as = aD
		af = aq
		ag = ar
		goto ax
	}
	aF = base.B2i32(base.F64_lt(I, float64(0)) == 0)
	goto D
E:
	if aF != 0 {
		K = A
		dN = aF
		dO = aD
		ce = aq
		cf = ar
		goto aa
	}
	gd = 9
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(gd)
	ge = *(*int32)(unsafe.Add(a, uint32(A)))
	v = ge
	aG = c + 56
	goto F
G:
	dn = 1
	m.StepsLeft = b - 1
	gg = Fn9566(m, v, aG, dn)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == dn {
		e = A
		f = v
		g = aG
		h = aq
		i = ar
		j = o
		k = p
		l = q
		n = 0
		goto a
	}
	do = gg
	goto H
I:
	dp = A + 4
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	ab = dq
	aH = base.B2i32(dq == 0)
	J = dp
	goto J
K:
	if aH != 0 {
		aN = v
		aO = ab
		ac = aH
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(v+12)))
	ds = base.B2i32(dr < 1024)
	if dr < 1024 {
		aN = v
		aO = ab
		ac = ds
		goto f
	}
	aI = ds
	goto L
M:
	b2 = 0
	gl = m.G1
	if gl == 2 {
		goto bT
	}
	b3 = ab
	b4 = v
	dt = b2
	du = b2
bU:
	gv = m.G1
	if gv == 2 {
		goto bV
	}
	dv = b2
bW:
	gC = m.G1
	if gC == 0 {
		goto bX
	}
	aL = b4
	b5 = dt
	b6 = du
bY:
	gF = m.G1
	dw = 0
	if base.B2i32(gF == dw)|base.B2i32(dv == dw) != 0 {
		goto bZ
	}
	dy = aL
b0:
	gI = m.G1
	if gI == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dA = 1
	gS = m.G1
	if gS == dA {
		e = A
		f = v
		g = ab
		h = aI
		i = J
		j = o
		k = p
		l = q
		n = dA
		goto a
	}
	b7 = dz
	goto N
bT:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 16
	gq = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(aJ)))
	gs = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	b3 = gr
	b4 = gs
	dt = gu
	du = gt
	goto bU
b2:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = 0
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = b5
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 16
	dz = 0
	goto k
bV:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	dv = gB
	goto bW
bX:
	gD = m.G0
	aK = gD - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = b4
	gE = *(*int32)(unsafe.Add(a, _consts[66]))
	aL = gE
	b5 = aK + 12
	b6 = aK
	goto bY
bZ:
	dx = 1
	m.StepsLeft = b - 1
	gG = Fn11001(m, b3, aL, dx, b5)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == dx {
		goto b2
	}
	dy = gG
	goto b0
b1:
	m.G0 = b6 + 16
	dz = dy
	goto k
O:
	m.StepsLeft = b - 1
	gU = Fn9524(m, v, 0)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		e = A
		f = v
		g = b7
		h = aI
		i = J
		j = o
		k = p
		l = q
		n = 2
		goto a
	}
	dB = gU
	goto P
Q:
	gX = *(*int32)(unsafe.Add(a, uint32(A)))
	D = gX
	goto R
S:
	m.StepsLeft = b - 1
	gZ = Fn9566(m, D, 25253378, 4)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		e = D
		f = aN
		g = aO
		h = ac
		i = J
		j = o
		k = p
		l = q
		n = 3
		goto a
	}
	dC = gZ
	goto T
U:
	dD = *(*int32)(unsafe.Add(a, uint32(J)))
	if dD == 0 {
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(D+12)))
	g2 = base.B2i32(dE < 1024)
	if dE < 1024 {
		goto b
	}
	aP = dD
	aQ = g2
	goto V
W:
	b8 = 0
	g4 = m.G1
	if g4 == 2 {
		goto b3
	}
	b9 = aP
	ca = D
	dF = b8
	dG = b8
b4:
	hd = m.G1
	if hd == 2 {
		goto b5
	}
	dH = b8
b6:
	hk = m.G1
	if hk == 0 {
		goto b7
	}
	aT = ca
	cb = dF
	cc = dG
b8:
	hn = m.G1
	dI = 0
	if base.B2i32(hn == dI)|base.B2i32(dH == dI) != 0 {
		goto b9
	}
	dK = aT
ca:
	hq = m.G1
	if hq == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hA = m.G1
	if hA == 1 {
		e = D
		f = aP
		g = aQ
		h = ac
		i = J
		j = o
		k = p
		l = q
		n = 4
		goto a
	}
	cd = dL
	goto X
b3:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 16
	g8 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	ha = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	b9 = g9
	ca = ha
	dF = hc
	dG = hb
	goto b4
cc:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = 0
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = b9
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = cb
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 16
	dL = 0
	goto l
b5:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	dH = hj
	goto b6
b7:
	hl = m.G0
	aS = hl - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = ca
	hm = *(*int32)(unsafe.Add(a, _consts[66]))
	aT = hm
	cb = aS + 12
	cc = aS
	goto b8
b9:
	dJ = 1
	m.StepsLeft = b - 1
	ho = Fn11001(m, b9, aT, dJ, cb)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == dJ {
		goto cc
	}
	dK = ho
	goto ca
cb:
	m.G0 = cc + 16
	dL = dK
	goto l
Y:
	m.StepsLeft = b - 1
	hC = Fn9524(m, D, 0)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		e = D
		f = cd
		g = aQ
		h = ac
		i = J
		j = o
		k = p
		l = q
		n = 5
		goto a
	}
	dM = hC
	goto Z
ab:
	hG = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(hG)
	hH = *(*int32)(unsafe.Add(a, uint32(K)))
	w = hH
	aV = c + 56
	goto ac
ad:
	dP = 1
	m.StepsLeft = b - 1
	hJ = Fn9566(m, w, aV, dP)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == dP {
		e = K
		f = w
		g = aV
		h = ce
		i = cf
		j = o
		k = p
		l = q
		n = 6
		goto a
	}
	dQ = hJ
	goto ae
af:
	dR = K + 4
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	ad = dS
	aW = base.B2i32(dS == 0)
	L = dR
	goto ag
ah:
	if aW != 0 {
		a2 = w
		a3 = ad
		ae = aW
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(w+12)))
	dU = base.B2i32(dT < 1024)
	if dT < 1024 {
		a2 = w
		a3 = ad
		ae = dU
		goto g
	}
	aX = dU
	goto ai
aj:
	cg = 0
	hO = m.G1
	if hO == 2 {
		goto cd
	}
	ch = ad
	ci = w
	dV = cg
	dW = cg
ce:
	hX = m.G1
	if hX == 2 {
		goto cf
	}
	dX = cg
cg:
	h4 = m.G1
	if h4 == 0 {
		goto ch
	}
	a0 = ci
	cj = dV
	ck = dW
ci:
	h7 = m.G1
	dY = 0
	if base.B2i32(h7 == dY)|base.B2i32(dX == dY) != 0 {
		goto cj
	}
	d0 = a0
ck:
	ia = m.G1
	if ia == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	il = m.G1
	if il == 1 {
		e = K
		f = w
		g = ad
		h = aX
		i = L
		j = o
		k = p
		l = q
		n = 7
		goto a
	}
	cl = d1
	goto ak
cd:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 16
	hS = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(aY)))
	hU = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ch = hT
	ci = hU
	dV = hW
	dW = hV
	goto ce
cm:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = 0
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = ch
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = cj
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 16
	d1 = 0
	goto m
cf:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	dX = h3
	goto cg
ch:
	h5 = m.G0
	aZ = h5 - 16
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = ci
	h6 = *(*int32)(unsafe.Add(a, _consts[66]))
	a0 = h6
	cj = aZ + 12
	ck = aZ
	goto ci
cj:
	dZ = 1
	m.StepsLeft = b - 1
	h8 = Fn11001(m, ch, a0, dZ, cj)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == dZ {
		goto cm
	}
	d0 = h8
	goto ck
cl:
	m.G0 = ck + 16
	d1 = d0
	goto m
al:
	m.StepsLeft = b - 1
	in = Fn9524(m, w, 0)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		e = K
		f = w
		g = cl
		h = aX
		i = L
		j = o
		k = p
		l = q
		n = 8
		goto a
	}
	d2 = in
	goto am
an:
	iq = *(*int32)(unsafe.Add(a, uint32(K)))
	E = iq
	goto ao
ap:
	m.StepsLeft = b - 1
	is = Fn9566(m, E, 25253379, 3)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		e = E
		f = a2
		g = a3
		h = ae
		i = L
		j = o
		k = p
		l = q
		n = 9
		goto a
	}
	d3 = is
	goto aq
ar:
	d4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if d4 == 0 {
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	iv = base.B2i32(d5 < 1024)
	if d5 < 1024 {
		goto b
	}
	a4 = d4
	a5 = iv
	goto as
at:
	cm = 0
	ix = m.G1
	if ix == 2 {
		goto cn
	}
	cn = a4
	co = E
	d6 = cm
	d7 = cm
co:
	iG = m.G1
	if iG == 2 {
		goto cp
	}
	d8 = cm
cq:
	iN = m.G1
	if iN == 0 {
		goto cr
	}
	a8 = co
	cp = d6
	cq = d7
cs:
	iQ = m.G1
	d9 = 0
	if base.B2i32(iQ == d9)|base.B2i32(d8 == d9) != 0 {
		goto ct
	}
	eb = a8
cu:
	iT = m.G1
	if iT == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	i3 = m.G1
	if i3 == 1 {
		e = E
		f = a4
		g = a5
		h = ae
		i = L
		j = o
		k = p
		l = q
		n = 10
		goto a
	}
	cr = ec
	goto au
cn:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 16
	iB = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(a6)))
	iD = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	cn = iC
	co = iD
	d6 = iF
	d7 = iE
	goto co
cw:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = 0
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cn
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cp
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 16
	ec = 0
	goto n
cp:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 4
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	d8 = iM
	goto cq
cr:
	iO = m.G0
	a7 = iO - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = co
	iP = *(*int32)(unsafe.Add(a, _consts[66]))
	a8 = iP
	cp = a7 + 12
	cq = a7
	goto cs
ct:
	ea = 1
	m.StepsLeft = b - 1
	iR = Fn11001(m, cn, a8, ea, cp)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == ea {
		goto cw
	}
	eb = iR
	goto cu
cv:
	m.G0 = cq + 16
	ec = eb
	goto n
av:
	m.StepsLeft = b - 1
	i5 = Fn9524(m, E, 0)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		e = E
		f = cr
		g = a5
		h = ae
		i = L
		j = o
		k = p
		l = q
		n = 11
		goto a
	}
	ed = i5
	goto aw
ay:
	ba = ee
	goto az
aA:
	ef = i8
	goto aB
aC:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(d == 12) != 0 {
		goto cx
	}
cy:
	jR = m.G1
	if jR == 0 {
		goto b
	}
	goto aD
cx:
	eg = 0
	jb = m.G1
	if jb == 2 {
		goto cz
	}
	at = 25236899
	bc = 3
	T = t
	cs = eg
cA:
	jk = m.G1
	if jk == 2 {
		goto cB
	}
	au = eg
cC:
	jr = m.G1
	eh = 0
	if base.B2i32(jr == eh)|base.B2i32(au == eh) != 0 {
		goto cD
	}
cE:
	jt = m.G1
	if jt == 0 {
		goto cF
	}
	N = cs
cG:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(au == 1) != 0 {
		goto cH
	}
	ej = at
cI:
	jy = m.G1
	if jy == 0 {
		goto cJ
	}
	bd = ej
	be = T
cK:
	jz = m.G1
	if jz == 0 {
		goto cL
	}
cM:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(au == 2) != 0 {
		goto cN
	}
cO:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(au == 3) != 0 {
		goto cP
	}
c:
	jQ = m.G1
	if jQ == 1 {
		e = t
		f = ba
		g = as
		h = af
		i = ag
		j = o
		k = p
		l = q
		n = 12
		goto a
	}
	goto cy
cz:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 16
	jf = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(jf)))
	jg = *(*int32)(unsafe.Add(a, uint32(bb)))
	jh = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	at = jg
	bc = jj
	T = jh
	cs = ji
	goto cA
d:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = bi
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 4
	jM = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bf
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = bh
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 16
	goto c
cB:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	au = jq
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn7319(m, bc, T)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		bf = at
		bg = T
		bh = cs
		bi = 0
		goto d
	}
	goto cE
cF:
	ju = *(*int32)(unsafe.Add(a, uint32(T)))
	N = ju
	goto cG
cH:
	m.StepsLeft = b - 1
	jw = Fn9566(m, N, at, bc)
	a = m.M
	b = m.StepsLeft
	ei = 1
	jx = m.G1
	if jx == ei {
		bf = at
		bg = T
		bh = N
		bi = ei
		goto d
	}
	ej = jw
	goto cI
cJ:
	ek = *(*int32)(unsafe.Add(a, uint32(T+4)))
	bd = base.B2i32(ek == 0)
	be = ek
	goto cK
cL:
	if bd != 0 {
		goto c
	}
	jA = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if jA < 1024 {
		goto c
	}
	goto cM
cN:
	m.StepsLeft = b - 1
	jC = Fn6321(m, be, N)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		bf = bd
		bg = be
		bh = N
		bi = 2
		goto d
	}
	goto cO
cP:
	m.StepsLeft = b - 1
	jF = Fn9524(m, N, 0)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		bf = bd
		bg = be
		bh = N
		bi = 3
		goto d
	}
	goto c
aE:
	bk = ba
	goto aF
aG:
	if bk != 0 {
		R = t
		fc = bk
		fd = as
		fe = af
		ff = ag
		goto br
	}
	bl = base.B2i32(0 <= base.I64_reinterpret_f64(I))
	goto aH
aI:
	if bl != 0 {
		P = t
		eK = bl
		eL = as
		cF = af
		cG = ag
		goto a4
	}
	jV = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(jV)
	jW = *(*int32)(unsafe.Add(a, uint32(t)))
	x = jW
	bm = c + 56
	goto aJ
aK:
	el = 1
	m.StepsLeft = b - 1
	jY = Fn9566(m, x, bm, el)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == el {
		e = t
		f = x
		g = bm
		h = af
		i = ag
		j = o
		k = p
		l = q
		n = 13
		goto a
	}
	em = jY
	goto aL
aM:
	en = t + 4
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ah = eo
	bn = base.B2i32(eo == 0)
	O = en
	goto aN
aO:
	if bn != 0 {
		bt = x
		bu = ah
		ai = bn
		goto h
	}
	ep = *(*int32)(unsafe.Add(a, uint32(x+12)))
	eq = base.B2i32(ep < 1024)
	if ep < 1024 {
		bt = x
		bu = ah
		ai = eq
		goto h
	}
	bo = eq
	goto aP
aQ:
	ct = 0
	j3 = m.G1
	if j3 == 2 {
		goto cQ
	}
	cu = ah
	cv = x
	er = ct
	es = ct
cR:
	kc = m.G1
	if kc == 2 {
		goto cS
	}
	et = ct
cT:
	kj = m.G1
	if kj == 0 {
		goto cU
	}
	br = cv
	cw = er
	cx = es
cV:
	km = m.G1
	eu = 0
	if base.B2i32(km == eu)|base.B2i32(et == eu) != 0 {
		goto cW
	}
	ew = br
cX:
	kp = m.G1
	if kp == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	kz = m.G1
	if kz == 1 {
		e = t
		f = x
		g = ah
		h = bo
		i = O
		j = o
		k = p
		l = q
		n = 14
		goto a
	}
	cy = ex
	goto aR
cQ:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 16
	j7 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(j7)))
	j8 = *(*int32)(unsafe.Add(a, uint32(bp)))
	j9 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	kb = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	cu = j8
	cv = j9
	er = kb
	es = ka
	goto cR
cZ:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = 0
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = cu
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = cw
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 16
	ex = 0
	goto o
cS:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 4
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	et = ki
	goto cT
cU:
	kk = m.G0
	bq = kk - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = cv
	kl = *(*int32)(unsafe.Add(a, _consts[66]))
	br = kl
	cw = bq + 12
	cx = bq
	goto cV
cW:
	ev = 1
	m.StepsLeft = b - 1
	kn = Fn11001(m, cu, br, ev, cw)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == ev {
		goto cZ
	}
	ew = kn
	goto cX
cY:
	m.G0 = cx + 16
	ex = ew
	goto o
aS:
	m.StepsLeft = b - 1
	kB = Fn9524(m, x, 0)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		e = t
		f = x
		g = cy
		h = bo
		i = O
		j = o
		k = p
		l = q
		n = 15
		goto a
	}
	ey = kB
	goto aT
aU:
	kE = *(*int32)(unsafe.Add(a, uint32(t)))
	F = kE
	goto aV
aW:
	m.StepsLeft = b - 1
	kG = Fn9566(m, F, 25342257, 2)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		e = F
		f = bt
		g = bu
		h = ai
		i = O
		j = o
		k = p
		l = q
		n = 16
		goto a
	}
	ez = kG
	goto aX
aY:
	eA = *(*int32)(unsafe.Add(a, uint32(O)))
	if eA == 0 {
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(F+12)))
	kJ = base.B2i32(eB < 1024)
	if eB < 1024 {
		goto b
	}
	bv = eA
	bw = kJ
	goto aZ
a0:
	cz = 0
	kL = m.G1
	if kL == 2 {
		goto c0
	}
	cA = bv
	cB = F
	eC = cz
	eD = cz
c1:
	kU = m.G1
	if kU == 2 {
		goto c2
	}
	eE = cz
c3:
	k1 = m.G1
	if k1 == 0 {
		goto c4
	}
	bz = cB
	cC = eC
	cD = eD
c5:
	k4 = m.G1
	eF = 0
	if base.B2i32(k4 == eF)|base.B2i32(eE == eF) != 0 {
		goto c6
	}
	eH = bz
c7:
	k7 = m.G1
	if k7 == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	lh = m.G1
	if lh == 1 {
		e = F
		f = bv
		g = bw
		h = ai
		i = O
		j = o
		k = p
		l = q
		n = 17
		goto a
	}
	cE = eI
	goto a1
c0:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 16
	kP = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	kR = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	kT = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	cA = kQ
	cB = kR
	eC = kT
	eD = kS
	goto c1
c9:
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = 0
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 4
	ld = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = cA
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = cC
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg + 16
	eI = 0
	goto p
c2:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 4
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	eE = k0
	goto c3
c4:
	k2 = m.G0
	by = k2 - 16
	m.G0 = by
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = cB
	k3 = *(*int32)(unsafe.Add(a, _consts[66]))
	bz = k3
	cC = by + 12
	cD = by
	goto c5
c6:
	eG = 1
	m.StepsLeft = b - 1
	k5 = Fn11001(m, cA, bz, eG, cC)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == eG {
		goto c9
	}
	eH = k5
	goto c7
c8:
	m.G0 = cD + 16
	eI = eH
	goto p
a2:
	m.StepsLeft = b - 1
	lj = Fn9524(m, F, 0)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		e = F
		f = cE
		g = bw
		h = ai
		i = O
		j = o
		k = p
		l = q
		n = 18
		goto a
	}
	eJ = lj
	goto a3
a5:
	ln = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ln)
	lo = *(*int32)(unsafe.Add(a, uint32(P)))
	y = lo
	bB = c + 56
	goto a6
a7:
	eM = 1
	m.StepsLeft = b - 1
	lq = Fn9566(m, y, bB, eM)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == eM {
		e = P
		f = y
		g = bB
		h = cF
		i = cG
		j = o
		k = p
		l = q
		n = 19
		goto a
	}
	eN = lq
	goto a8
a9:
	eO = P + 4
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	aj = eP
	bC = base.B2i32(eP == 0)
	Q = eO
	goto ba
bb:
	if bC != 0 {
		bI = y
		bJ = aj
		ak = bC
		goto i
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(y+12)))
	eR = base.B2i32(eQ < 1024)
	if eQ < 1024 {
		bI = y
		bJ = aj
		ak = eR
		goto i
	}
	bD = eR
	goto bc
bd:
	cH = 0
	lv = m.G1
	if lv == 2 {
		goto da
	}
	cI = aj
	cJ = y
	eS = cH
	eT = cH
db:
	lE = m.G1
	if lE == 2 {
		goto dc
	}
	eU = cH
dd:
	lL = m.G1
	if lL == 0 {
		goto de
	}
	bG = cJ
	cK = eS
	cL = eT
df:
	lO = m.G1
	eV = 0
	if base.B2i32(lO == eV)|base.B2i32(eU == eV) != 0 {
		goto dg
	}
	eX = bG
dh:
	lR = m.G1
	if lR == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	l3 = m.G1
	if l3 == 1 {
		e = P
		f = y
		g = aj
		h = bD
		i = Q
		j = o
		k = p
		l = q
		n = 20
		goto a
	}
	cM = eY
	goto be
da:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 16
	lz = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(bE)))
	lB = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	cI = lA
	cJ = lB
	eS = lD
	eT = lC
	goto db
dj:
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = 0
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 4
	lX = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = cI
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = cK
	lY = m.G2
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l2 + 16
	eY = 0
	goto q
dc:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	eU = lK
	goto dd
de:
	lM = m.G0
	bF = lM - 16
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = cJ
	lN = *(*int32)(unsafe.Add(a, _consts[66]))
	bG = lN
	cK = bF + 12
	cL = bF
	goto df
dg:
	eW = 1
	m.StepsLeft = b - 1
	lP = Fn11001(m, cI, bG, eW, cK)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == eW {
		goto dj
	}
	eX = lP
	goto dh
di:
	m.G0 = cL + 16
	eY = eX
	goto q
bf:
	m.StepsLeft = b - 1
	l5 = Fn9524(m, y, 0)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		e = P
		f = y
		g = cM
		h = bD
		i = Q
		j = o
		k = p
		l = q
		n = 21
		goto a
	}
	eZ = l5
	goto bg
bh:
	l8 = *(*int32)(unsafe.Add(a, uint32(P)))
	G = l8
	goto bi
bj:
	e0 = 1
	m.StepsLeft = b - 1
	ma = Fn9566(m, G, 25343298, e0)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == e0 {
		e = G
		f = bI
		g = bJ
		h = ak
		i = Q
		j = o
		k = p
		l = q
		n = 22
		goto a
	}
	e1 = ma
	goto bk
bl:
	e2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if e2 == 0 {
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(G+12)))
	md = base.B2i32(e3 < 1024)
	if e3 < 1024 {
		goto b
	}
	bK = e2
	bL = md
	goto bm
bn:
	cN = 0
	mf = m.G1
	if mf == 2 {
		goto dk
	}
	cO = bK
	cP = G
	e4 = cN
	e5 = cN
dl:
	mo = m.G1
	if mo == 2 {
		goto dm
	}
	e6 = cN
dn:
	mv = m.G1
	if mv == 0 {
		goto do
	}
	bO = cP
	cQ = e4
	cR = e5
dp:
	my = m.G1
	e7 = 0
	if base.B2i32(my == e7)|base.B2i32(e6 == e7) != 0 {
		goto dq
	}
	e9 = bO
dr:
	mB = m.G1
	if mB == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	mL = m.G1
	if mL == 1 {
		e = G
		f = bK
		g = bL
		h = ak
		i = Q
		j = o
		k = p
		l = q
		n = 23
		goto a
	}
	cS = fa
	goto bo
dk:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 16
	mj = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(mj)))
	mk = *(*int32)(unsafe.Add(a, uint32(bM)))
	ml = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	mm = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	mn = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	cO = mk
	cP = ml
	e4 = mn
	e5 = mm
	goto dl
dt:
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = 0
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + 4
	mH = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = cO
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = cQ
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + 16
	fa = 0
	goto r
dm:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 4
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	e6 = mu
	goto dn
do:
	mw = m.G0
	bN = mw - 16
	m.G0 = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = cP
	mx = *(*int32)(unsafe.Add(a, _consts[66]))
	bO = mx
	cQ = bN + 12
	cR = bN
	goto dp
dq:
	e8 = 1
	m.StepsLeft = b - 1
	mz = Fn11001(m, cO, bO, e8, cQ)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == e8 {
		goto dt
	}
	e9 = mz
	goto dr
ds:
	m.G0 = cR + 16
	fa = e9
	goto r
bp:
	m.StepsLeft = b - 1
	mN = Fn9524(m, G, 0)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		e = G
		f = cS
		g = bL
		h = ak
		i = Q
		j = o
		k = p
		l = q
		n = 24
		goto a
	}
	fb = mN
	goto bq
bs:
	cT = 0
	m.StepsLeft = b - 1
	fg = Fn10594(m, I, cT, cT, c+56, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	mR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if mR != 0 {
		goto du
	}
	fi = cT
	fj = c + 16
dv:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = fk
	al = fi
	aw = fl - fg
	u = fg
	cU = fj
	cV = fl
	U = base.B2i32(fk < -3)
	goto bt
du:
	mS = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(mS)
	fh = 1
	fi = fh
	fj = c + 16 | fh
	goto dv
bu:
	if base.B2i32(U == 0)&base.B2i32(av <= aw) != 0 {
		s = av
		aA = al
		W = aw
		X = cU
		ao = cV
		goto by
	}
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(c+16|al))) = uint8(mU)
	fm = 1
	cW = al + fm
	ax = aw - fm
	fn = 0
	cX = base.B2i32(ax <= fn)
	if cX == fn {
		goto dw
	}
	if ax == 0 {
		bR = cW
		cY = cX
		goto s
	}
	bQ = cW
	fp = cX
dx:
	if ax == 0 {
		bR = bQ
		cY = fp
		goto s
	}
	fq = u + 1
	base.MemoryCopy(m, bQ|(c+16), fq, ax)
	bR = bQ
	cY = fq
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = av - 1
	cZ = ax + bR
	ay = cZ
	bS = cZ + (c + 16)
	az = 25 - cZ
	bT = bR
	bU = cY
	goto bv
dw:
	fo = c + 16
	mV = 46
	*(*uint8)(unsafe.Add(a, uint32(fo|cW))) = uint8(mV)
	bQ = al | 2
	fp = fo
	goto dx
bw:
	c0 = 0
	mX = m.G1
	if mX == 2 {
		goto dy
	}
	V = bS
	bV = az
	c1 = 25294614
	bW = c
	fr = c0
	fs = c0
dz:
	m8 = m.G1
	if m8 == 2 {
		goto dA
	}
	ft = c0
dB:
	nf = m.G1
	if nf == 0 {
		goto dC
	}
	bX = fr
	r = fs
dD:
	nh = m.G1
	if nh == 0 {
		goto dE
	}
	c3 = bV
	c4 = bX
dF:
	nj = m.G1
	fy = 0
	if base.B2i32(nj == fy)|base.B2i32(ft == fy) != 0 {
		goto dG
	}
	c5 = c4
dH:
	nm = m.G1
	if nm == 0 {
		goto dI
	}
dJ:
	c6 = c5
t:
	np = m.G1
	if np == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	nz = m.G1
	if nz == 1 {
		e = R
		f = ay
		g = bS
		h = az
		i = u
		j = bT
		k = bU
		l = U
		n = 25
		goto a
	}
	c7 = fz
	goto bx
dy:
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 - 24
	m1 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(m1)))
	m2 = *(*int32)(unsafe.Add(a, uint32(am)))
	m3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m4 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	m5 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	m6 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	m7 = *(*int32)(unsafe.Add(a, uint32(am)+20))
	V = m2
	bV = m3
	c1 = m4
	bW = m5
	fr = m7
	fs = m6
	goto dz
dL:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = 0
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 4
	nv = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(an))) = V
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = c4
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 24
	fz = 0
	goto u
dA:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 4
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	ft = ne
	goto dB
dC:
	ng = m.G0
	fu = ng - 32
	m.G0 = fu
	bX = base.B2i32(V == 0)
	r = fu
	goto dD
dE:
	if bX == 0 {
		goto dM
	}
	fw = bX
dN:
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = V
	ni = 520
	*(*uint16)(unsafe.Add(a, uint32(r)+12)) = uint16(ni)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 4462
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = fx
	if V != 0 {
		goto dO
	}
	c2 = fx
dP:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = c2
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c2
	c3 = r + 4
	c4 = fw
	goto dF
dM:
	fv = -1
	if bV <= 0 {
		c6 = fv
		goto t
	}
	fw = fv
	goto dN
dO:
	c2 = bV - 1
	goto dP
dG:
	m.StepsLeft = b - 1
	nk = Fn9408(m, c3, c1, bW)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		goto dL
	}
	c5 = nk
	goto dH
dI:
	if V == 0 {
		c6 = c5
		goto t
	}
	nn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	no = 0
	*(*uint8)(unsafe.Add(a, uint32(nn))) = uint8(no)
	goto dJ
dK:
	m.G0 = r + 32
	fz = c6
	goto u
bz:
	fF = s
	fG = X
	fH = aA
	goto bD
bA:
	if s != 0 {
		goto dQ
	}
dR:
	c8 = s + aA
	ap = W - s
	if ap <= 0 {
		aB = s
		Y = ap
		Z = X
		aa = ao
		H = c8
		goto e
	}
	nC = 46
	*(*uint8)(unsafe.Add(a, uint32(c+16+c8))) = uint8(nC)
	fA = c8 + 1
	if ap != 0 {
		goto dS
	}
	fC = s
dT:
	aB = fC
	Y = ap
	Z = X
	aa = ao
	H = fA + ap
	goto e
dQ:
	base.MemoryCopy(m, X, u, s)
	goto dR
dS:
	fB = s + u
	base.MemoryCopy(m, c+16+fA, fB, ap)
	fC = fB
	goto dT
bB:
	da = 0 - s
	if da != 0 {
		goto dU
	}
dV:
	db = c9 - s
	fD = da
	goto bC
dU:
	base.MemoryFill(m, c+16|c9, int32(48), da)
	goto dV
bE:
	m.StepsLeft = b - 1
	Fn12742(m, u)
	a = m.M
	b = m.StepsLeft
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn7319(m, H, R)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		e = R
		f = aB
		g = H
		h = Y
		i = u
		j = Z
		k = aa
		l = U
		n = 26
		goto a
	}
	goto bH
bI:
	nL = *(*int32)(unsafe.Add(a, uint32(R)))
	S = nL
	aC = c + 16
	goto bJ
bK:
	m.StepsLeft = b - 1
	nN = Fn9566(m, S, aC, H)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		e = R
		f = S
		g = H
		h = Y
		i = aC
		j = Z
		k = aa
		l = U
		n = 27
		goto a
	}
	goto bL
bM:
	fI = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if fI == 0 {
		goto b
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if nQ < 1024 {
		goto b
	}
	bY = fI
	goto bN
bO:
	dd = 0
	nS = m.G1
	if nS == 2 {
		goto dW
	}
	de = bY
	df = S
	fJ = dd
	fK = dd
dX:
	n1 = m.G1
	if n1 == 2 {
		goto dY
	}
	fL = dd
dZ:
	n8 = m.G1
	if n8 == 0 {
		goto d0
	}
	dg = df
	dh = fJ
	di = fK
d1:
	ob = m.G1
	fM = 0
	if base.B2i32(ob == fM)|base.B2i32(fL == fM) != 0 {
		goto d2
	}
d3:
	oe = m.G1
	if oe == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	oo = m.G1
	if oo == 1 {
		e = bY
		f = S
		g = H
		h = Y
		i = aC
		j = Z
		k = aa
		l = U
		n = 28
		goto a
	}
	goto bP
dW:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 16
	nW = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(nW)))
	nX = *(*int32)(unsafe.Add(a, uint32(bZ)))
	nY = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	nZ = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	n0 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	de = nX
	df = nY
	fJ = n0
	fK = nZ
	goto dX
d5:
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(og))) = 0
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 4
	ok = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = de
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = dh
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on + 16
	goto v
dY:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 4
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	fL = n7
	goto dZ
d0:
	n9 = m.G0
	b0 = n9 - 16
	m.G0 = b0
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = df
	oa = *(*int32)(unsafe.Add(a, _consts[66]))
	dg = oa
	dh = b0 + 12
	di = b0
	goto d1
d2:
	fN = 1
	m.StepsLeft = b - 1
	oc = Fn11001(m, de, dg, fN, dh)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == fN {
		goto d5
	}
	goto d3
d4:
	m.G0 = di + 16
	goto v
bQ:
	m.StepsLeft = b - 1
	oq = Fn9524(m, S, 0)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		e = bY
		f = S
		g = H
		h = Y
		i = aC
		j = Z
		k = aa
		l = U
		n = 29
		goto a
	}
	goto b
bR:
	m.G0 = c - -64
	goto bS
}
func Fn9744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, hE, hF, hG, hH, hI, J, hJ, hK, hL, hM, hN, hO, hP, hQ, hR int32
	var hS, hT, hU, aj, aa, d, eL, ah, eM, c1, at, V, by, ak, eN, hV int32
	var hW, hX, hY, hZ, h0, h1, h, h2, h3, c2, bz, c, e, h4, h5, h6 int32
	var eO, c3, eP, h7, h8, aC, aD, h9, c4, ia, eQ, c5, ib, ic, id, ie int32
	var ig, eR, ih, ii, au, eS, ij, ik, il, im, in, io, ip, c6, iq, eT int32
	var bA, eU, ir, bB, is, eV, it, iu, c7, iv, aE, eW, iw, ix, c8, iy int32
	var iz, eX, iA, eY, iB, eZ, e0, e1, iC, iD, iE, iF, iG, iH, e2, iI int32
	var iJ, iK, c9, iL, e3, f, ac, iM, e4, e5, iN, da, e6, iO, iP, iQ int32
	var j, aF, T, K, iR, e7, iS, iT, e8, iU, db, iV, e9, iW, bC, aG int32
	var iX, fa, iY, iZ, fb, i0, fc, aH, bD, i1, fd, i2, dc, i3, i4, i5 int32
	var i6, i7, bE, i8, i9, ja, jb, av, bF, fe, ff, jc, jd, je, jf, jg int32
	var jh, ji, dd, jj, jk, fg, aI, al, jl, jm, fh, jn, jo, fi, bG, jp int32
	var fj, jq, jr, de, df, js, fk, jt, ju, fl, fm, fn, fo, jv, jw, jx int32
	var jy, jz, jA, bH, jB, jC, jD, fp, jE, dg, jF, fq, fr, i, jG, jH int32
	var aJ, bI, jI, jJ, jK, g, jL, aK, jM, bJ, bK, aw, jN, jO, jP, fs int32
	var jQ, ft, bL, bM, jR, bN, jS, jT, jU, fu, jV, fv, aL, aM, jW, bO int32
	var jX, jY, jZ, j0, j1, fw, dh, di, j2, bP, fx, bQ, j3, bR, j4, j5 int32
	var j6, bS, j7, fy, j8, j9, ka, G, fz, I, kb, kc, fA, aN, bT, kd int32
	var ke, kf, D, kg, dj, dk, ad, bU, kh, fB, ki, kj, kk, P, kl, fC int32
	var fD, fE, dl, km, aO, kn, ko, kp, kq, kr, aP, ks, kt, ku, kv, kw int32
	var ae, fF, fG, fH, fI, kx, ky, kz, kA, kB, kC, kD, ax, kE, kF, aQ int32
	var bV, ay, dm, dn, kG, fJ, kH, kI, fK, kJ, kK, bW, kL, kM, fL, kN int32
	var do, kO, bX, kP, kQ, bY, kR, kS, kT, aR, kU, kV, bZ, kW, kX, kY int32
	var dp, dq, kZ, k0, dr, k1, k2, k3, aS, aT, aU, k4, k5, k6, k7, k8 int32
	var k9, aV, la, lb, lc, ld, le, b0, lf, lg, b1, fM, fN, fO, fP, fQ int32
	var b2, lh, b3, li, fR, ds, lj, b4, lk, ll, lm, ln, lo, b5, lp, lq int32
	var lr, aW, fS, fT, ls, lt, lu, lv, lw, lx, ly, dt, lz, lA, fU, lB int32
	var b6, am, fV, lC, b7, lD, fW, lE, lF, fX, lG, lH, fY, lI, lJ, fZ int32
	var f0, lK, lL, lM, lN, lO, lP, b8, lQ, lR, lS, lT, lU, f1, lV, f2 int32
	var X, b9, ca, lW, f3, f4, cb, lX, az, lY, lZ, l3, l4, l5, an, l6 int32
	var l7, l8, l9, ma, mb, mc, du, aX, dv, f5, f6, cc, cd, md, me, mf int32
	var mg, mh, mi, mj, ce, mk, ml, f7, cf, cg, mm, mn, ch, mo, f8, f9 int32
	var mp, mq, aY, mr, ga, ci, ms, gb, mt, gc, mu, ao, mv, gd, mw, ge int32
	var dw, dx, mx, my, mz, dy, mA, dz, dA, dB, dC, dD, mB, mC, mD, mE int32
	var mF, mG, ap, mH, mI, mJ, gf, mK, gg, cj, ab, mL, gh, mM, mN, ck int32
	var mO, cl, mP, dE, gi, dF, cm, mQ, mR, mS, gj, mT, mU, dG, dH, gk int32
	var dI, dJ, mV, gl, cn, gm, co, gn, dK, gp, mW, gq, gr, mX, gs, gt int32
	var gu, gv, gw, gx, gy, cp, mY, dL, gz, mZ, gA, m0, gB, gC, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, m1, aA, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, m2, gS, m3, m4, m5, m6, m7, dM int32
	var m8, m9, na, cq, dN, dO, nb, nc, nd, ne, nf, ng, nh, dP, ni, gT int32
	var nj, nk, dQ, nl, gU, nm, nn, gV, gW, no, np, nq, nr, ns, nt, dR int32
	var nu, nv, nw, nx, ny, gX, dS, dT, dU, dV, dW, dX, dY, dZ, d0, nz int32
	var nA, cr, nB, nC, nD, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, nE int32
	var nF, nG, d1, cs, ct, cu, cv, cw, cx, cy, cz, cA, nH, nI, cB, nJ int32
	var nK, nL, gY, gZ, d2, d3, d4, aB, d5, d6, d7, d8, d9, ea, eb, nM int32
	var nN, cC, cD, nO, nP, nQ, ec, ed, ee, ef, eg, eh, ei, cE, ej, ek int32
	var el, em, en, nR, cF, nS, nT, nU, nV, nW, cG, nX, nY, nZ, bi, g0 int32
	var g1, n0, n1, n2, n3, n4, n5, n6, eo, n7, n8, g2, n9, cH, aq, g3 int32
	var oa, cI, ob, g4, oc, od, g5, oe, of, g6, og, oh, g7, g8, oi, oj int32
	var ok, ol, om, on, cJ, oo, op, oq, or, os, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, ot, ou, ov, ow, ox, oy, L, oz, oA int32
	var oB int32
	var bj, oC, oD, oE, oF, oG, N, U, O, F, R, cK, oH, g9, ai, cL int64
	var ha, hb, cM, hc, hd, he, hf, hg, hh, ep, eq, er, es, cN, oI, cO int64
	var et, eu, oJ, hi, hj, hk, af, Q, ag, H, hl, hm, E, hn, cP, cQ int64
	var ho, hp, ev, ew, ar, Y, hq, S, W, cR, oK, cS, hr, as, bk, hs int64
	var bl, ex, bm, ey, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, bn int64
	var bo, bp, bq, br, ez, eA, eB, eC, eD, bs, bt, bu, bv, bw, cT, cU int64
	var bx, cV, cW, cX, eE, cY, eF, eG, cZ, eH, eI, eJ, eK, oL, c0, y int64
	var z, A, B, C int64
	Z = 0
	bj = 0
	hE = m.G1
	if hE == 2 {
		goto t
	}
	aj = l0
	aa = l1
	d = l2
	eL = Z
	ah = Z
	N = bj
	eM = Z
	c1 = Z
	U = bj
	O = bj
	at = Z
	F = bj
	V = Z
	R = bj
	by = Z
	ak = Z
	eN = Z
u:
	hV = m.G1
	if hV == 2 {
		goto v
	}
	h = Z
w:
	h2 = m.G1
	if h2 == 0 {
		goto x
	}
	bz = eL
	c = eM
	e = eN
y:
	h4 = m.G1
	if h4 == 0 {
		goto z
	}
	aC = bz
	aD = c1
A:
	h9 = m.G1
	if h9 == 0 {
		goto B
	}
	c4 = aj
C:
	ia = m.G1
	eQ = 0
	if base.B2i32(ia == eQ)|base.B2i32(h == eQ) != 0 {
		goto D
	}
	e3 = by
E:
	f = c4
	ac = e3
F:
	iM = m.G1
	if iM == 0 {
		goto G
	}
	j = aa
	aF = aC
	T = aD
	K = at
H:
	iR = m.G1
	if aF != 0 {
		goto I
	}
	e7 = 1
J:
	if e7 != 0 {
		goto K
	}
	e9 = aF
L:
	iW = m.G1
	if iW == 0 {
		goto M
	}
	bC = e9
	aG = ak
N:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(h == 2) != 0 {
		goto O
	}
	fb = bC
P:
	i0 = m.G1
	if i0 == 0 {
		goto Q
	}
	aH = fb
	bD = ah
R:
	i1 = m.G1
	if bD != 0 {
		goto S
	}
	fd = 1
T:
	if fd != 0 {
		goto U
	}
	fr = aH
	i = aG
V:
	jG = m.G1
	if jG == 0 {
		goto W
	}
	aJ = fr
	bI = bD
X:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(h == 4) != 0 {
		goto Y
	}
	g = ac
Z:
	jL = m.G1
	if jL != 0 {
		goto aa
	}
	aK = base.B2i32(g == 0)
ab:
	jM = m.G1
	if jM == 0 {
		goto ac
	}
	bJ = aJ
	bK = aK
	aw = V
ad:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(h == 5) != 0 {
		goto ae
	}
	fs = bJ
af:
	jQ = m.G1
	if jQ == 0 {
		goto ag
	}
	bL = fs
	bM = bK
	cK = U
ah:
	jR = m.G1
	if jR == 0 {
		goto ai
	}
	bN = bM
aj:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(h == 6) != 0 {
		goto ak
	}
al:
	jU = m.G1
	if jU == 0 {
		goto am
	}
	g9 = cK
an:
	fu = bN
	ai = g9
ao:
	jV = m.G1
	if jV == 0 {
		goto ap
	}
	aL = bL
	aM = fu
	cL = R
aq:
	jW = m.G1
	if jW == 0 {
		goto ar
	}
	bO = aw
as:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(h == 7) != 0 {
		goto at
	}
au:
	jZ = m.G1
	if jZ == 0 {
		goto av
	}
	fw = aM
	hd = N
	he = O
	hf = cL
aw:
	dh = fw
	hg = hd
	hh = he
	di = bO
	ep = hf
ax:
	j2 = m.G1
	if j2 == 0 {
		goto ay
	}
	bP = aL
	fx = dh
	eq = hg
	er = ai
	es = hh
	bQ = di
	cN = ep
az:
	j3 = m.G1
	if j3 != 0 {
		goto aA
	}
	bR = c + 32
aB:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(h == 8) != 0 {
		goto aC
	}
aD:
	j6 = m.G1
	if j6 == 0 {
		goto aE
	}
	bS = bR
	cO = eq
	et = er
	eu = es
aF:
	j7 = m.G1
	if bS != 0 {
		goto aG
	}
	fy = 1
aH:
	if fy != 0 {
		goto aI
	}
	hj = cO
aJ:
	ka = m.G1
	if ka != 0 {
		goto aK
	}
	hk = 0
aL:
	G = bP
	fz = bS
	af = hj
	Q = et
	ag = eu
	I = bQ
	H = hk
aM:
	kb = m.G1
	if kb == 0 {
		goto aN
	}
	aN = fz
	bT = T
aO:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(h == 10) != 0 {
		goto aP
	}
	D = bT
aQ:
	kg = m.G1
	if kg == 0 {
		goto aR
	}
	ad = aN
	bU = K
aS:
	kh = m.G1
	if bU != 0 {
		goto aT
	}
	fB = 1
aU:
	if fB != 0 {
		goto aV
	}
aW:
	kk = m.G1
	if kk == 0 {
		goto aX
	}
	P = bU
	E = F
aY:
	kl = m.G1
	if kl == 0 {
		goto aZ
	}
	dl = f
	ev = af
	ew = ag
a0:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(h == 12) != 0 {
		goto a1
	}
a2:
	le = m.G1
	if le == 0 {
		goto a3
	}
	b0 = dl
	ar = ev
	Y = ew
a4:
	lf = m.G1
	if lf == 0 {
		goto a5
	}
	fO = b0
	fP = j
	hq = Q
a6:
	fQ = fO
	b2 = fP
	S = ar
	W = hq
	cR = Y
a7:
	lh = m.G1
	if lh != 0 {
		goto a8
	}
	b3 = base.B2i32(S != 0)
a9:
	li = m.G1
	if li == 0 {
		goto ba
	}
	ds = b3
bb:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(h == 13) != 0 {
		goto bc
	}
bd:
	lU = m.G1
	if lU == 0 {
		goto be
	}
	f1 = ds
bf:
	lV = m.G1
	if lV == 0 {
		goto bg
	}
	X = f1
	b9 = b2
	ca = ad
	as = cR
bh:
	lW = m.G1
	if lW == 0 {
		goto bi
	}
	cb = b9
bj:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(h == 14) != 0 {
		goto bk
	}
	gg = ca
bl:
	cj = cb
	ab = gg
g:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(h == 15) != 0 {
		goto bm
	}
	ck = cj
bn:
	mO = m.G1
	if mO == 0 {
		goto bo
	}
	dF = X
	cm = ck
bp:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(h == 16) != 0 {
		goto bq
	}
br:
	mS = m.G1
	if mS == 0 {
		goto bs
	}
	gB = dF
	gC = cm
	gD = G
	hw = S
	gE = D
	hx = as
	gF = P
	hy = E
	gG = I
	hz = H
	gH = g
	gI = e
bt:
	gJ = gB
	gK = gC
	gL = gD
	gM = ab
	hA = hw
	gN = gE
	hB = hx
	gO = gF
	hC = hy
	gP = gG
	hD = hz
	gQ = gH
	gR = gI
bu:
	m1 = m.G1
	if m1 == 0 {
		goto bv
	}
	aA = gJ
	aZ = gK
	a0 = gL
	a1 = gM
	bn = hA
	a2 = gN
	bo = W
	bp = hB
	a3 = gO
	bq = hC
	a4 = gP
	br = hD
	a5 = gQ
	a6 = i
	a7 = gR
c:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(h == 17) != 0 {
		goto bw
	}
bx:
	ny = m.G1
	if ny == 0 {
		goto by
	}
	gX = aA
	dS = aZ
	dT = a0
	dU = a1
	ez = bn
	dV = a2
	eA = bo
	eB = bp
	dW = a3
	eC = bq
	dX = a4
	eD = br
	dY = a5
	dZ = a6
	d0 = a7
bz:
	nz = m.G1
	if nz == 0 {
		goto bA
	}
	cr = gX
bB:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(h == 18) != 0 {
		goto bC
	}
bD:
	nD = m.G1
	if nD == 0 {
		goto bE
	}
	a8 = cr
	a9 = dS
	ba = dT
	bb = dU
	bs = ez
	bc = dV
	bt = eA
	bu = eB
	bd = dW
	bv = eC
	be = dX
	bw = eD
	bf = dY
	bg = dZ
	bh = d0
d:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(h == 19) != 0 {
		goto bF
	}
bG:
	nG = m.G1
	if nG == 0 {
		goto bH
	}
	d1 = a8
	cs = a9
	ct = ba
	cu = bb
	cT = bs
	cv = bc
	cU = bt
	bx = bu
	cw = bd
	cV = bv
	cx = be
	cW = bw
	cy = bf
	cz = bg
	cA = bh
h:
	nH = m.G1
	if nH == 0 {
		goto bI
	}
	cB = d1
bJ:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(h == 20) != 0 {
		goto bK
	}
bL:
	nL = m.G1
	if nL == 0 {
		goto bM
	}
	gY = cB
	gZ = cs
	d2 = d
	d3 = ct
	d4 = cu
	cX = cT
	aB = c
	d5 = h
	d6 = cv
	eE = cU
	cY = bx
	d7 = cw
	eF = cV
	d8 = cx
	eG = cW
	d9 = cy
	ea = cz
	eb = cA
bN:
	nM = m.G1
	if nM == 0 {
		goto bO
	}
	cC = gY
	cD = gZ
bP:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(d5 == 21) != 0 {
		goto bQ
	}
bR:
	nQ = m.G1
	if nQ == 0 {
		goto bS
	}
	ec = cC
	ed = cD
	ee = d2
	ef = d3
	eg = d4
	cZ = cX
	eh = aB
	ei = d5
	cE = d6
	eH = eE
	eI = cY
	ej = d7
	eJ = eF
	ek = d8
	eK = eG
	el = d9
	em = ea
	en = eb
i:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(ei == 22) != 0 {
		goto bT
	}
bU:
	os = m.G1
	if os == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 88
	hI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(J)))
	hK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(J)+16))
	hN = *(*int32)(unsafe.Add(a, uint32(J)+20))
	oC = *(*int64)(unsafe.Add(a, uint32(J)+24))
	hO = *(*int32)(unsafe.Add(a, uint32(J)+32))
	oD = *(*int64)(unsafe.Add(a, uint32(J)+36))
	oE = *(*int64)(unsafe.Add(a, uint32(J)+44))
	hP = *(*int32)(unsafe.Add(a, uint32(J)+52))
	oF = *(*int64)(unsafe.Add(a, uint32(J)+56))
	hQ = *(*int32)(unsafe.Add(a, uint32(J)+64))
	oG = *(*int64)(unsafe.Add(a, uint32(J)+68))
	hR = *(*int32)(unsafe.Add(a, uint32(J)+76))
	hS = *(*int32)(unsafe.Add(a, uint32(J)+80))
	hT = *(*int32)(unsafe.Add(a, uint32(J)+84))
	hU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aj = hJ
	aa = hU
	d = hK
	eL = hL
	ah = hM
	N = oC
	eM = hN
	c1 = hO
	U = oD
	O = oE
	at = hP
	F = oF
	V = hQ
	R = oG
	by = hR
	ak = hS
	eN = hT
	goto u
a:
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = x
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox + 4
	oy = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(L)+36)) = z
	*(*int64)(unsafe.Add(a, uint32(L)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = s
	*(*int64)(unsafe.Add(a, uint32(L)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(L)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+80)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+84)) = w
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB + 88
	m.StepsLeft = b
	return 0
v:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h = h1
	goto w
x:
	h3 = m.G0
	c2 = h3 + -64
	m.G0 = c2
	bz = base.B2i32(aj <= 0)
	c = c2
	e = c2
	goto y
z:
	if bz != 0 {
		aA = aj
		aZ = aa
		a0 = bz
		a1 = ah
		bn = N
		a2 = c1
		bo = U
		bp = O
		a3 = at
		bq = F
		a4 = V
		br = R
		a5 = by
		a6 = ak
		a7 = e
		goto c
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aj<<2+aa-4)))
	h6 = m.G0
	eO = 16
	c3 = h6 - eO
	m.G0 = c3
	m.StepsLeft = b - 1
	eP = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = eP
	h7 = *(*int32)(unsafe.Add(a, uint32(eP+8)))
	m.StepsLeft = b - 1
	h8 = Fn10828(m, h7)
	a = m.M
	b = m.StepsLeft
	m.G0 = c3 + eO
	aC = h5
	aD = h8
	goto A
B:
	if aD == 0 {
		f = aj
		ac = 2
		goto F
	}
	c4 = aj - 1
	goto C
D:
	c5 = 0
	ib = m.G1
	if ib == 2 {
		goto bW
	}
	au = aC
	eS = c5
bX:
	ij = m.G1
	if ij == 2 {
		goto bY
	}
	c6 = c5
bZ:
	iq = m.G1
	if iq == 0 {
		goto b0
	}
	bA = eS
	eU = c5
b1:
	ir = m.G1
	if ir == 0 {
		goto b2
	}
	bB = bA
b3:
	is = m.G1
	eV = 0
	if base.B2i32(is == eV)|base.B2i32(c6 == eV) != 0 {
		goto b4
	}
	c7 = au
b5:
	iv = m.G1
	if iv == 0 {
		goto b6
	}
	aE = c7
	eW = bB
b7:
	iw = m.G1
	if iw == 0 {
		goto b8
	}
	c8 = eW
b9:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(c6 == 1) != 0 {
		goto ca
	}
	eY = aE
cb:
	iB = m.G1
	if iB == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	iL = m.G1
	if iL == 1 {
		k = c4
		l = aa
		n = d
		o = aC
		p = ah
		y = N
		q = c
		r = aD
		z = U
		A = O
		s = at
		B = F
		t = V
		C = R
		u = by
		v = ak
		w = e
		x = 0
		goto a
	}
	e3 = c9
	goto E
bW:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 8
	ig = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(eR)))
	ii = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	au = ih
	eS = ii
	goto bX
j:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = e1
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = eZ
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = e0
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 8
	c9 = 0
	goto e
bY:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	c6 = ip
	goto bZ
b0:
	eT = *(*int32)(unsafe.Add(a, uint32(au)))
	bA = eT
	eU = eT & 32768
	goto b1
b2:
	if eU != 0 {
		aE = au
		eW = bA
		goto b7
	}
	bB = int32(uint32(bA)>>16) & 15
	goto b3
b4:
	m.StepsLeft = b - 1
	it = Fn6002(m, au, bB)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		eZ = au
		e0 = bB
		e1 = 0
		goto j
	}
	c7 = it
	goto b5
b6:
	c9 = c7
	goto e
b8:
	ix = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	c8 = ix
	goto b9
ca:
	m.StepsLeft = b - 1
	iz = Fn6002(m, aE, c8)
	a = m.M
	b = m.StepsLeft
	eX = 1
	iA = m.G1
	if iA == eX {
		eZ = aE
		e0 = c8
		e1 = eX
		goto j
	}
	eY = iz
	goto cb
cc:
	c9 = eY
	goto e
G:
	if uint32(f) < 2 {
		aA = f
		aZ = aa
		a0 = aC
		a1 = ah
		bn = N
		a2 = aD
		bo = U
		bp = O
		a3 = at
		bq = F
		a4 = V
		br = R
		a5 = ac
		a6 = ak
		a7 = e
		goto c
	}
	e4 = 2
	e5 = 1
	if f != e4 {
		goto cd
	}
	da = e4
	e6 = e5
ce:
	if e6 == 0 {
		aA = f
		aZ = aa
		a0 = e5
		a1 = ah
		bn = N
		a2 = da
		bo = U
		bp = O
		a3 = at
		bq = F
		a4 = V
		br = R
		a5 = ac
		a6 = ak
		a7 = e
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	iP = *(*int32)(unsafe.Add(a, _consts[96]))
	iQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	j = iQ
	aF = iP
	T = da
	K = iO
	goto H
cd:
	iN = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	da = iN
	e6 = base.B2i32(f == 3)
	goto ce
I:
	e7 = iR
	goto J
K:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(h == 1) != 0 {
		goto cf
	}
	db = aF
cg:
	iV = m.G1
	if iV == 0 {
		goto ch
	}
ci:
	e9 = db
	goto L
cf:
	m.StepsLeft = b - 1
	iT = Fn9994(m, 25174788, 9)
	a = m.M
	b = m.StepsLeft
	e8 = 1
	iU = m.G1
	if iU == e8 {
		k = f
		l = j
		n = d
		o = aF
		p = ah
		y = N
		q = c
		r = T
		z = U
		A = O
		s = K
		B = F
		t = V
		C = R
		u = ac
		v = ak
		w = e
		x = e8
		goto a
	}
	db = iT
	goto cg
ch:
	*(*int32)(unsafe.Add(a, _consts[96])) = db
	goto ci
M:
	bC = c + 32
	aG = 1
	goto N
O:
	fa = 1
	m.StepsLeft = b - 1
	iY = Fn4498(m, ac, 28512100, 0, fa, bC)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == fa {
		k = f
		l = j
		n = d
		o = bC
		p = ah
		y = N
		q = c
		r = T
		z = U
		A = O
		s = K
		B = F
		t = V
		C = R
		u = ac
		v = aG
		w = e
		x = 2
		goto a
	}
	fb = iY
	goto P
Q:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aH = fc
	bD = base.B2i32(fc == 10)
	goto R
S:
	fd = i1
	goto T
U:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(h == 3) != 0 {
		goto cj
	}
	dg = aH
ck:
	jF = m.G1
	if jF != 0 {
		goto cl
	}
	fq = base.B2i32(dg != 0)
cm:
	fr = dg
	i = fq
	goto V
cj:
	dc = 0
	i3 = m.G1
	if i3 == 2 {
		goto cn
	}
	av = aH
	bF = 25174788
	fe = dc
	ff = dc
co:
	jc = m.G1
	if jc == 2 {
		goto cp
	}
	dd = dc
cq:
	jj = m.G1
	if jj == 0 {
		goto cr
	}
	aI = fe
	al = ff
cs:
	jl = m.G1
	if jl == 0 {
		goto ct
	}
	jm = m.G1
	fh = 0
	if base.B2i32(jm == fh)|base.B2i32(dd == fh) != 0 {
		goto cu
	}
cv:
	jo = m.G1
	if jo != 0 {
		goto cw
	}
	fi = base.B2i32(av != 2)
cx:
	bG = fi
k:
	jp = m.G1
	if jp == 0 {
		goto cy
	}
	fj = bG
cz:
	jq = m.G1
	if jq == 0 {
		goto cA
	}
	de = av
	df = bF
cB:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(dd == 1) != 0 {
		goto cC
	}
cD:
	ju = m.G1
	if ju == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	jE = m.G1
	if jE == 1 {
		k = f
		l = j
		n = d
		o = aH
		p = bD
		y = N
		q = c
		r = T
		z = U
		A = O
		s = K
		B = F
		t = V
		C = R
		u = ac
		v = aG
		w = e
		x = 3
		goto a
	}
	dg = fp
	goto ck
cn:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 16
	i7 = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(bE)))
	i9 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	av = i8
	bF = i9
	fe = jb
	ff = ja
	goto co
m:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = fo
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 4
	jA = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = fl
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = fm
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = fn
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 16
	fp = 0
	goto l
cp:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	dd = ji
	goto cq
cr:
	jk = m.G0
	fg = jk - 32
	m.G0 = fg
	aI = 1
	al = fg
	goto cs
ct:
	switch av {
	case 0:
		goto cF
	default:
	case 6:
		bG = aI
		goto k
	}
	fj = aI
	goto cz
cF:
	bG = 0
	goto k
cu:
	m.StepsLeft = b - 1
	Fn5100(m, 27762656, al)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		fl = av
		fm = bF
		fn = aI
		fo = 0
		goto m
	}
	goto cv
cw:
	fi = aI
	goto cx
cy:
	m.G0 = al + 32
	fp = bG
	goto l
cA:
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = av
	jr = *(*int32)(unsafe.Add(a, _consts[17]))
	de = jr
	df = al + 16
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn5082(m, de, 27762656, df)
	a = m.M
	b = m.StepsLeft
	fk = 1
	jt = m.G1
	if jt == fk {
		fl = de
		fm = df
		fn = fj
		fo = fk
		goto m
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	fq = aG
	goto cm
W:
	jH = *(*int32)(unsafe.Add(a, _consts[97]))
	aJ = 0
	bI = jH
	goto X
Y:
	m.StepsLeft = b - 1
	jJ = Fn7644(m, j, bI)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		k = f
		l = j
		n = d
		o = aJ
		p = bI
		y = N
		q = c
		r = T
		z = U
		A = O
		s = K
		B = F
		t = V
		C = R
		u = ac
		v = i
		w = e
		x = 4
		goto a
	}
	g = jJ
	goto Z
aa:
	aK = bI
	goto ab
ac:
	if aK != 0 {
		bP = aJ
		fx = aK
		eq = N
		er = U
		es = O
		bQ = V
		cN = R
		goto az
	}
	if f == 3 {
		gX = f
		dS = j
		dT = aJ
		dU = aK
		ez = N
		dV = T
		eA = U
		eB = O
		dW = K
		eC = F
		dX = V
		eD = R
		dY = g
		dZ = i
		d0 = e
		goto bz
	}
	bJ = c + 60
	bK = c + 56
	aw = c + 52
	goto ad
ae:
	m.StepsLeft = b - 1
	jO = Fn8602(m, j, bJ, bK, aw)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		k = f
		l = j
		n = d
		o = bJ
		p = bK
		y = N
		q = c
		r = T
		z = U
		A = O
		s = K
		B = F
		t = aw
		C = R
		u = g
		v = i
		w = e
		x = 5
		goto a
	}
	fs = jO
	goto af
ag:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bL = ft
	bM = base.B2i32(ft == 2)
	cK = 0
	goto ah
ai:
	if bM != 0 {
		fu = bM
		ai = cK
		goto ao
	}
	bN = c + 32
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn9858(m, bN, bL, j)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		k = f
		l = j
		n = d
		o = bL
		p = bN
		y = N
		q = c
		r = T
		z = cK
		A = O
		s = K
		B = F
		t = aw
		C = R
		u = g
		v = i
		w = e
		x = 6
		goto a
	}
	goto al
am:
	oH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	g9 = oH
	goto an
ap:
	fv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aL = base.B2i32(fv == 2)
	aM = fv
	cL = ai
	goto aq
ar:
	if aL != 0 {
		dh = aM
		hg = N
		hh = O
		di = aw
		ep = cL
		goto ax
	}
	bO = c + 32
	goto as
at:
	m.StepsLeft = b - 1
	Fn9858(m, bO, aM, j)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		k = f
		l = j
		n = d
		o = aL
		p = aM
		y = N
		q = c
		r = T
		z = ai
		A = O
		s = K
		B = F
		t = bO
		C = cL
		u = g
		v = i
		w = e
		x = 7
		goto a
	}
	goto au
av:
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ha = *(*int64)(unsafe.Add(a, uint32(c)+32))
	hb = base.I64_extend_i32_u(base.B2i32(j0 == 0) & base.B2i32(ha != -1))
	cM = ha + hb
	j1 = base.B2i32(uint64(ai) < uint64(cM))
	if uint64(ai) < uint64(cM) {
		goto cG
	}
	hc = ai
cH:
	fw = j1
	hd = cM
	he = hb
	hf = hc
	goto aw
cG:
	hc = cM
	goto cH
ay:
	G = aL
	fz = dh
	af = 1
	Q = ai
	ag = 0
	I = di
	H = ep
	goto aM
aA:
	bR = fx
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn9858(m, bR, j, 10)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		k = f
		l = j
		n = d
		o = bP
		p = bR
		y = eq
		q = c
		r = T
		z = er
		A = es
		s = K
		B = F
		t = bQ
		C = cN
		u = g
		v = i
		w = e
		x = 8
		goto a
	}
	goto aD
aE:
	oI = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bS = base.B2i32(f != 3)
	cO = 1
	et = 0
	eu = oI
	goto aF
aG:
	fy = j7
	goto aH
aI:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(h == 9) != 0 {
		goto cI
	}
	hi = cO
cJ:
	hj = hi
	goto aJ
cI:
	m.StepsLeft = b - 1
	oJ = Fn9859(m, K)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		k = f
		l = j
		n = d
		o = bP
		p = bS
		y = cO
		q = c
		r = T
		z = et
		A = eu
		s = K
		B = F
		t = bQ
		C = cN
		u = g
		v = i
		w = e
		x = 9
		goto a
	}
	hi = oJ
	goto cJ
aK:
	hk = cN
	goto aL
aN:
	kc = base.B2i32(f == 3)
	if f == 3 {
		goto cK
	}
	fA = K
cL:
	aN = kc
	bT = fA
	goto aO
cK:
	fA = T
	goto cL
aP:
	m.StepsLeft = b - 1
	ke = Fn7673(m, bT)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		k = f
		l = j
		n = d
		o = G
		p = aN
		y = af
		q = c
		r = bT
		z = Q
		A = ag
		s = K
		B = F
		t = I
		C = H
		u = g
		v = i
		w = e
		x = 10
		goto a
	}
	D = ke
	goto aQ
aR:
	if d == 0 {
		a8 = f
		a9 = j
		ba = G
		bb = aN
		bs = af
		bc = D
		bt = Q
		bu = ag
		bd = K
		bv = F
		be = I
		bw = H
		bf = g
		bg = i
		bh = e
		goto d
	}
	if d&3 != 0 {
		a8 = f
		a9 = j
		ba = G
		bb = aN
		bs = af
		bc = D
		bt = Q
		bu = ag
		bd = K
		bv = F
		be = I
		bw = H
		bf = g
		bg = i
		bh = e
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	dk = dj & 2048
	if dk != 0 {
		a8 = f
		a9 = j
		ba = G
		bb = dk
		bs = af
		bc = D
		bt = Q
		bu = ag
		bd = dj
		bv = F
		be = I
		bw = H
		bf = g
		bg = i
		bh = e
		goto d
	}
	ad = dk
	bU = base.B2i32(dj&16415 != 16389)
	goto aS
aT:
	fB = kh
	goto aU
aV:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(h == 11) != 0 {
		goto cM
	}
cN:
	goto aW
cM:
	m.StepsLeft = b - 1
	Fn9565(m, d)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		k = f
		l = j
		n = d
		o = G
		p = ad
		y = af
		q = c
		r = D
		z = Q
		A = ag
		s = bU
		B = F
		t = I
		C = H
		u = g
		v = i
		w = e
		x = 11
		goto a
	}
	goto cN
aX:
	hl = int64(*(*int32)(unsafe.Add(a, uint32(d+12))))
	if hl < 0 {
		goto cO
	}
	hm = hl << 3
cP:
	P = base.B2i32(g == 0)
	E = hm
	goto aY
cO:
	hm = -1
	goto cP
aZ:
	if P != 0 {
		b0 = f
		ar = af
		Y = ag
		goto a4
	}
	fC = base.B2i32(uint64(E) < uint64(Q))
	if fC == 0 {
		goto cQ
	}
	fE = fC
	ho = af
	hp = ag
cR:
	dl = fE
	ev = ho
	ew = hp
	goto a0
cQ:
	if G != 0 {
		goto cS
	}
	hn = H
cT:
	cP = hn - Q
	cQ = E - Q
	fD = base.B2i32(uint64(cP) <= uint64(cQ))
	if uint64(cP) <= uint64(cQ) {
		fQ = fD
		b2 = j
		S = cP
		W = Q
		cR = cQ
		goto a7
	}
	fE = fD
	ho = cP
	hp = cQ
	goto cR
cS:
	hn = E
	goto cT
a1:
	aO = 0
	kn = m.G1
	if kn == 2 {
		goto cU
	}
	ae = j
	fF = aO
	fG = aO
	fH = aO
	fI = aO
cV:
	kx = m.G1
	if kx == 2 {
		goto cW
	}
	ax = aO
cX:
	kE = m.G1
	if kE == 0 {
		goto cY
	}
	bV = fF
	ay = fG
	dm = fH
	dn = fI
cZ:
	kG = m.G1
	fJ = 0
	if base.B2i32(kG == fJ)|base.B2i32(ax == fJ) != 0 {
		goto c0
	}
	fK = bV
c1:
	kJ = m.G1
	if kJ == 0 {
		goto c2
	}
	bW = fK
c3:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(ax == 1) != 0 {
		goto c4
	}
	do = bW
c5:
	kO = m.G1
	if kO != 0 {
		goto c6
	}
	bX = base.B2i32(do == 0)
c7:
	kP = m.G1
	if kP == 0 {
		goto c8
	}
	bY = bX
c9:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(ax == 2) != 0 {
		goto da
	}
	aR = bY
db:
	kU = m.G1
	if kU == 0 {
		goto dc
	}
	bZ = ae
dd:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(ax == 3) != 0 {
		goto de
	}
df:
	kY = m.G1
	if kY == 0 {
		goto dg
	}
	dp = bZ
	dq = aR
n:
	kZ = m.G1
	if kZ == 0 {
		goto dh
	}
	dr = dp
di:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(ax == 4) != 0 {
		goto dj
	}
dk:
	k3 = m.G1
	if k3 == 0 {
		goto dl
	}
dm:
	ld = m.G1
	if ld == 1 {
		k = dl
		l = j
		n = d
		o = G
		p = ad
		y = ev
		q = c
		r = D
		z = Q
		A = ew
		s = P
		B = E
		t = I
		C = H
		u = g
		v = i
		w = e
		x = 12
		goto a
	}
	goto a2
cU:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 20
	kr = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(aP)))
	kt = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	kw = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ae = ks
	fF = kw
	fG = kt
	fH = ku
	fI = kv
	goto cV
b:
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = aU
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 4
	k9 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = dm
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = dn
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 20
	goto dm
cW:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 4
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	ax = kD
	goto cX
cY:
	kF = m.G0
	aQ = kF - 16
	m.G0 = aQ
	bV = aQ + 12
	ay = aQ
	dm = aQ + 8
	dn = aQ + 4
	goto cZ
c0:
	m.StepsLeft = b - 1
	kH = Fn8602(m, ae, bV, dm, dn)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		aS = ae
		aT = bV
		aU = 0
		goto b
	}
	fK = kH
	goto c1
c2:
	kK = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bW = kK
	goto c3
c4:
	m.StepsLeft = b - 1
	kM = Fn9898(m, bW)
	a = m.M
	b = m.StepsLeft
	fL = 1
	kN = m.G1
	if kN == fL {
		aS = ae
		aT = bW
		aU = fL
		goto b
	}
	do = kM
	goto c5
c6:
	bX = do
	goto c7
c8:
	if bX != 0 {
		dp = ae
		dq = bX
		goto n
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	bY = kQ
	goto c9
da:
	m.StepsLeft = b - 1
	kS = Fn9898(m, bY)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		aS = ae
		aT = bY
		aU = 2
		goto b
	}
	aR = kS
	goto db
dc:
	if aR == 0 {
		dp = ae
		dq = aR
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ae
	kV = *(*int32)(unsafe.Add(a, _consts[98]))
	bZ = kV
	goto dd
de:
	m.StepsLeft = b - 1
	Fn5082(m, bZ, 25250135, ay)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		aS = bZ
		aT = aR
		aU = 3
		goto b
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	k0 = *(*int32)(unsafe.Add(a, _consts[98]))
	dr = k0
	goto di
dj:
	m.StepsLeft = b - 1
	Fn5082(m, dr, 25250058, 0)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		aS = dr
		aT = dq
		aU = 4
		goto b
	}
	goto dk
dl:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	lg = base.B2i32(uint64(E) < uint64(Y))
	if uint64(E) < uint64(Y) {
		d1 = b0
		cs = lg
		ct = G
		cu = ad
		cT = ar
		cv = D
		cU = Q
		bx = Y
		cw = P
		cV = E
		cx = I
		cW = H
		cy = g
		cz = i
		cA = e
		goto h
	}
	b1 = base.B2i32(Y == E)
	fM = b1 & base.B2i32(b0 == 2)
	if fM != 0 {
		d1 = fM
		cs = b1
		ct = G
		cu = ad
		cT = ar
		cv = D
		cU = Q
		bx = Y
		cw = P
		cV = E
		cx = I
		cW = H
		cy = g
		cz = i
		cA = e
		goto h
	}
	fN = base.B2i32(uint64(E-Y) < uint64(ar))
	if uint64(E-Y) < uint64(ar) {
		gY = fN
		gZ = b1
		d2 = d
		d3 = G
		d4 = ad
		cX = ar
		aB = c
		d5 = h
		d6 = D
		eE = Q
		cY = Y
		d7 = P
		eF = E
		d8 = I
		eG = H
		d9 = g
		ea = i
		eb = e
		goto bN
	}
	fO = fN
	fP = b1
	hq = Y
	goto a6
a8:
	b3 = fQ
	goto a9
ba:
	if b3 != 0 {
		f1 = b3
		goto bf
	}
	fR = base.B2i32(D == 1)
	if D == 1 {
		gJ = fR
		gK = b2
		gL = G
		gM = ad
		hA = S
		gN = D
		hB = cR
		gO = P
		hC = E
		gP = I
		hD = H
		gQ = g
		gR = e
		goto bu
	}
	ds = fR
	goto bb
bc:
	b4 = 0
	lk = m.G1
	if lk == 2 {
		goto dn
	}
	aW = D
	cS = 0
	fS = b4
	fT = b4
do:
	ls = m.G1
	if ls == 2 {
		goto dp
	}
	dt = b4
dq:
	lz = m.G1
	if lz == 0 {
		goto dr
	}
	b6 = fS
	am = fT
	fV = b4
ds:
	lC = m.G1
	if lC == 0 {
		goto dt
	}
	b7 = aW
du:
	lD = m.G1
	fW = 0
	if base.B2i32(lD == fW)|base.B2i32(dt == fW) != 0 {
		goto dv
	}
dw:
	lF = m.G1
	if lF == 0 {
		goto dx
	}
	fX = b7
dy:
	lG = m.G1
	if lG == 0 {
		goto dz
	}
dA:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(dt == 1) != 0 {
		goto dB
	}
dC:
	lJ = m.G1
	if lJ == 0 {
		goto dD
	}
dE:
	lT = m.G1
	if lT == 1 {
		k = ds
		l = b2
		n = d
		o = G
		p = ad
		y = S
		q = c
		r = D
		z = W
		A = cR
		s = P
		B = E
		t = I
		C = H
		u = g
		v = i
		w = e
		x = 13
		goto a
	}
	goto bd
dn:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 20
	lo = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(lo)))
	lp = *(*int32)(unsafe.Add(a, uint32(b5)))
	oK = *(*int64)(unsafe.Add(a, uint32(b5)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	lr = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	aW = lp
	cS = oK
	fS = lr
	fT = lq
	goto do
o:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = f0
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = fZ
	*(*int64)(unsafe.Add(a, uint32(b8)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = b6
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 20
	goto dE
dp:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 4
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	dt = ly
	goto dq
dr:
	lA = m.G0
	fU = lA - 32
	m.G0 = fU
	lB = *(*int32)(unsafe.Add(a, _consts[99]))
	b6 = lB
	am = fU
	fV = base.B2i32(aW&1 == 0)
	goto ds
dt:
	if fV != 0 {
		fX = aW
		goto dy
	}
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = cS
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = aW >> 1
	b7 = am + 16
	goto du
dv:
	m.StepsLeft = b - 1
	Fn5082(m, b6, 25273705, b7)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		fZ = b7
		f0 = 0
		goto o
	}
	goto dw
dx:
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	*(*int64)(unsafe.Add(a, uint32(am))) = cS
	goto dA
dB:
	m.StepsLeft = b - 1
	Fn5082(m, b6, 25273676, am)
	a = m.M
	b = m.StepsLeft
	fY = 1
	lI = m.G1
	if lI == fY {
		fZ = fX
		f0 = fY
		goto o
	}
	goto dC
dD:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	hr = int64(uint64(S+7) >> 3)
	f2 = base.I32_wrap_i64(hr)
	X = f2
	b9 = base.B2i32(uint32(f2) < 9)
	ca = c + 32
	as = hr
	goto bh
bi:
	if b9 != 0 {
		cj = b9
		ab = ca
		goto g
	}
	if !(uint32(X) <= 1023) {
		cb = c + 60
		goto bj
	}
	f3 = (X + 15) & -16
	f4 = e - f3
	m.G0 = f4
	cj = f3
	ab = f4
	goto g
bk:
	az = 0
	lY = m.G1
	if lY == 2 {
		goto dF
	}
	du = cb
	aX = X
	dv = az
	f5 = az
	f6 = az
	cc = az
	cd = az
dG:
	md = m.G1
	if md == 2 {
		goto dH
	}
	ce = az
dI:
	mk = m.G1
	if mk == 0 {
		goto dJ
	}
	cf = f5
	cg = f6
dK:
	mm = m.G1
	if mm == 0 {
		goto dL
	}
	ch = du
dM:
	mo = m.G1
	f8 = 0
	if base.B2i32(mo == f8)|base.B2i32(ce == f8) != 0 {
		goto dN
	}
dO:
	mq = m.G1
	if mq == 0 {
		goto dP
	}
	aY = ch
dQ:
	mr = m.G1
	if mr == 0 {
		goto dR
	}
	ci = cf
dS:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(ce == 1) != 0 {
		goto dT
	}
	ao = ci
dU:
	mv = m.G1
	if mv == 0 {
		goto dV
	}
	dw = cc
	dx = cd
dW:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(ce == 2) != 0 {
		goto dX
	}
	dy = aY
dY:
	mA = m.G1
	if mA == 0 {
		goto dZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	mK = m.G1
	if mK == 1 {
		k = X
		l = cb
		n = d
		o = G
		p = ca
		y = S
		q = c
		r = D
		z = W
		A = as
		s = P
		B = E
		t = I
		C = H
		u = g
		v = i
		w = e
		x = 14
		goto a
	}
	gg = gf
	goto bl
dF:
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 - 28
	l5 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(l5)))
	l6 = *(*int32)(unsafe.Add(a, uint32(an)))
	l7 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	l8 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	l9 = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ma = *(*int32)(unsafe.Add(a, uint32(an)+20))
	mb = *(*int32)(unsafe.Add(a, uint32(an)+24))
	mc = *(*int32)(unsafe.Add(a, uint32(an)+4))
	du = l6
	aX = mc
	dv = l7
	f5 = l8
	f6 = l9
	cc = ma
	cd = mb
	goto dG
f:
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = dD
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 4
	mG = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = dz
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = cg
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = dB
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = dC
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 28
	gf = 0
	goto p
dH:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 4
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	ce = mj
	goto dI
dJ:
	ml = m.G0
	f7 = ml - 16
	m.G0 = f7
	cf = base.B2i32(0 <= aX)
	cg = f7
	goto dK
dL:
	if cf != 0 {
		aY = du
		goto dQ
	}
	mn = *(*int32)(unsafe.Add(a, _consts[17]))
	ch = mn
	goto dM
dN:
	f9 = 0
	m.StepsLeft = b - 1
	Fn5082(m, ch, 25357164, f9)
	a = m.M
	b = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		dz = ch
		dA = cf
		dB = cc
		dC = cd
		dD = f9
		goto f
	}
	goto dO
dP:
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	m.StepsLeft = b - 1
	ga = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = ga
	ci = ga
	goto dS
dT:
	gb = 0
	m.StepsLeft = b - 1
	mt = Fn5644(m, ci, gb, 32794, 1610612736, gb, 16)
	a = m.M
	b = m.StepsLeft
	gc = 1
	mu = m.G1
	if mu == gc {
		dz = aY
		dA = ci
		dB = cc
		dC = cd
		dD = gc
		goto f
	}
	ao = mt
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn5654(m, ao)
	a = m.M
	b = m.StepsLeft
	gd = ao + 12
	mw = 0
	*(*uint8)(unsafe.Add(a, uint32(gd))) = uint8(mw)
	ge = ao + 4
	*(*int64)(unsafe.Add(a, uint32(ge))) = 0
	*(*int32)(unsafe.Add(a, uint32(aY))) = ao
	dw = gd
	dx = ge
	goto dW
dX:
	m.StepsLeft = b - 1
	my = Fn5821(m, aX)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		dz = aY
		dA = ao
		dB = dw
		dC = dx
		dD = 2
		goto f
	}
	dy = my
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = aX
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	*(*uint8)(unsafe.Add(a, uint32(dw))) = uint8(dv)
	m.G0 = cg + 16
	gf = dy
	goto p
bm:
	gh = 1
	m.StepsLeft = b - 1
	mM = Fn4245(m, D, ab, X, gh, 0, 66)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == gh {
		k = X
		l = cj
		n = d
		o = G
		p = ab
		y = S
		q = c
		r = D
		z = W
		A = as
		s = P
		B = E
		t = I
		C = H
		u = g
		v = i
		w = e
		x = 15
		goto a
	}
	ck = mM
	goto bn
bo:
	if 1 < uint32(ck) {
		ec = X
		ed = ck
		ee = d
		ef = G
		eg = ab
		cZ = S
		eh = c
		ei = h
		cE = D
		eH = W
		eI = as
		ej = P
		eJ = E
		ek = I
		eK = H
		el = g
		em = i
		en = e
		goto i
	}
	cl = base.I32_wrap_i64(S) & 7
	if cl != 0 {
		goto d0
	}
	gi = X
d1:
	dF = gi
	cm = cl
	goto bp
d0:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(X+ab-1))))
	dE = int32(uint32(mP) >> (uint(cl) % 32))
	if dE != 0 {
		ec = dE
		ed = cl
		ee = d
		ef = G
		eg = ab
		cZ = S
		eh = c
		ei = h
		cE = D
		eH = W
		eI = as
		ej = P
		eJ = E
		ek = I
		eK = H
		el = g
		em = i
		en = e
		goto i
	}
	gi = dE
	goto d1
bq:
	m.StepsLeft = b - 1
	Fn9565(m, d)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		k = dF
		l = cm
		n = d
		o = G
		p = ab
		y = S
		q = c
		r = D
		z = W
		A = as
		s = P
		B = E
		t = I
		C = H
		u = g
		v = i
		w = e
		x = 16
		goto a
	}
	goto br
bs:
	gj = d + 16
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if mT&32 != 0 {
		goto d2
	}
	dG = gj
d3:
	bk = S + W
	if uint64(W) < uint64(bk) {
		goto d4
	}
	gt = cm
	gu = G
	ht = S
	gv = D
	gw = P
	hu = E
	hv = H
	gx = g
	gy = e
d5:
	cp = c + 60
	mY = *(*int32)(unsafe.Add(a, uint32(cp)))
	if mY == 0 {
		goto q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(cp)))
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(cp))) = gz
	if dL == gz {
		goto q
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(dL+8)))
	gA = dL + 4
	m0 = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int64)(unsafe.Add(a, uint32(gA))) = 0
	m.StepsLeft = b - 1
	Fn5846(m, m0, mZ)
	a = m.M
	b = m.StepsLeft
q:
	gB = cp
	gC = gt
	gD = gu
	hw = ht
	gE = gv
	hx = bk
	gF = gw
	hy = hu
	gG = dG
	hz = hv
	gH = gx
	gI = gy
	goto bt
d2:
	mU = *(*int32)(unsafe.Add(a, uint32(gj)))
	dG = mU
	goto d3
d4:
	hs = bk - 1
	bl = W
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = int64(uint64(bl) >> 3)
	if int64(uint64(hs)>>3) != base.I64_extend32_s(ex) {
		goto d7
	}
	dH = base.I32_wrap_i64(hs) & 7
d8:
	gk = base.I32_wrap_i64(bl) & 7
	dI = dH - gk + 1
	bm = base.I64_extend_i32_u(dI) + bl
	if i != 0 {
		goto d9
	}
	ey = bk - bm
ea:
	dJ = ab + base.I32_wrap_i64(int64(uint64(ey)>>3))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	gl = 7
	cn = base.I32_wrap_i64(ey) & gl
	gm = int32(uint32(mV) >> (uint(cn) % 32))
	if i != 0 {
		goto eb
	}
	co = dH ^ gl
ec:
	gn = -1
	dK = int32(int64(gn<<(uint(dI)%32)) ^ int64(gn))
	gp = base.I32_wrap_i64(ex)
	if 9 <= uint32(dI+cn) {
		goto ed
	}
	gq = gm
ee:
	gr = dG + gp
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	gs = int32(int64(gq&dK<<(uint(co)%32)) | int64(mX&int32(int64(dK<<(uint(co)%32))^int64(int32(-1)))))
	*(*uint8)(unsafe.Add(a, uint32(gr))) = uint8(gs)
	if uint64(bm) < uint64(bk) {
		bl = bm
		goto d6
	}
	gt = gs
	gu = co
	ht = bm
	gv = dK
	gw = cn
	hu = bm
	hv = ex
	gx = dJ
	gy = gp
	goto d5
d7:
	dH = 7
	goto d8
d9:
	ey = bl - W
	goto ea
eb:
	co = gk
	goto ec
ed:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(dJ+1))))
	gq = int32(int64(gm) | int64(mW<<(uint(8-cn)%32)))
	goto ee
bv:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
bw:
	gS = 2
	m3 = m.G1
	if m3 == gS {
		goto ef
	}
	cq = aA
	dN = gS
	dO = 3
eg:
	nb = m.G1
	if nb == 2 {
		goto eh
	}
	dP = 0
ei:
	ni = m.G1
	gT = 0
	if base.B2i32(ni == gT)|base.B2i32(dP == gT) != 0 {
		goto ej
	}
	dQ = cq
ek:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(dP == 1) != 0 {
		goto el
	}
em:
	nn = m.G1
	if nn == 0 {
		goto en
	}
eo:
	nx = m.G1
	if nx == 1 {
		k = aA
		l = aZ
		n = d
		o = a0
		p = a1
		y = bn
		q = c
		r = a2
		z = bo
		A = bp
		s = a3
		B = bq
		t = a4
		C = br
		u = a5
		v = a6
		w = a7
		x = 17
		goto a
	}
	goto bx
ef:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 12
	m7 = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(m7)))
	m8 = *(*int32)(unsafe.Add(a, uint32(dM)))
	m9 = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	na = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	cq = m8
	dN = m9
	dO = na
	goto eg
r:
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(np))) = gW
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 4
	nt = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = gV
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = dO
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 12
	goto eo
eh:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 4
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	dP = nh
	goto ei
ej:
	m.StepsLeft = b - 1
	nj = Fn10848(m, cq, dN, dO)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		gV = cq
		gW = 0
		goto r
	}
	dQ = nj
	goto ek
el:
	m.StepsLeft = b - 1
	Fn5256(m, dQ)
	a = m.M
	b = m.StepsLeft
	gU = 1
	nm = m.G1
	if nm == gU {
		gV = dQ
		gW = gU
		goto r
	}
	goto em
en:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	nA = *(*int32)(unsafe.Add(a, _consts[17]))
	cr = nA
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn5082(m, cr, 25274737, 0)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		k = cr
		l = dS
		n = d
		o = dT
		p = dU
		y = ez
		q = c
		r = dV
		z = eA
		A = eB
		s = dW
		B = eC
		t = dX
		C = eD
		u = dY
		v = dZ
		w = d0
		x = 18
		goto a
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	m.StepsLeft = b - 1
	Fn5226(m, d)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		k = a8
		l = a9
		n = d
		o = ba
		p = bb
		y = bs
		q = c
		r = bc
		z = bt
		A = bu
		s = bd
		B = bv
		t = be
		C = bw
		u = bf
		v = bg
		w = bh
		x = 19
		goto a
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	*(*int64)(unsafe.Add(a, uint32(c))) = bx
	nI = *(*int32)(unsafe.Add(a, _consts[98]))
	cB = nI
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn5082(m, cB, 25249960, c)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		k = cB
		l = cs
		n = d
		o = ct
		p = cu
		y = cT
		q = c
		r = cv
		z = cU
		A = bx
		s = cw
		B = cV
		t = cx
		C = cW
		u = cy
		v = cz
		w = cA
		x = 20
		goto a
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = cY
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = cX
	nN = *(*int32)(unsafe.Add(a, _consts[98]))
	cC = nN
	cD = aB + 16
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn5082(m, cC, 25249990, cD)
	a = m.M
	b = m.StepsLeft
	nP = m.G1
	if nP == 1 {
		k = cC
		l = cD
		n = d2
		o = d3
		p = d4
		y = cX
		q = aB
		r = d6
		z = eE
		A = cY
		s = d7
		B = eF
		t = d8
		C = eG
		u = d9
		v = ea
		w = eb
		x = 21
		goto a
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	cF = 0
	nS = m.G1
	if nS == 2 {
		goto ep
	}
	bi = cE
	c0 = cZ
	g0 = cF
	g1 = cF
eq:
	n0 = m.G1
	if n0 == 2 {
		goto er
	}
	eo = cF
es:
	n7 = m.G1
	if n7 == 0 {
		goto et
	}
	cH = g0
	aq = g1
	g3 = cF
eu:
	oa = m.G1
	if oa == 0 {
		goto ev
	}
	cI = bi
ew:
	ob = m.G1
	g4 = 0
	if base.B2i32(ob == g4)|base.B2i32(eo == g4) != 0 {
		goto ex
	}
ey:
	od = m.G1
	if od == 0 {
		goto ez
	}
	g5 = cI
eA:
	oe = m.G1
	if oe == 0 {
		goto eB
	}
eC:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(eo == 1) != 0 {
		goto eD
	}
eE:
	oh = m.G1
	if oh == 0 {
		goto eF
	}
eG:
	or = m.G1
	if or == 1 {
		k = ec
		l = ed
		n = ee
		o = ef
		p = eg
		y = cZ
		q = eh
		r = cE
		z = eH
		A = eI
		s = ej
		B = eJ
		t = ek
		C = eK
		u = el
		v = em
		w = en
		x = 22
		goto a
	}
	goto bU
ep:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 20
	nW = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(nW)))
	nX = *(*int32)(unsafe.Add(a, uint32(cG)))
	oL = *(*int64)(unsafe.Add(a, uint32(cG)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	nZ = *(*int32)(unsafe.Add(a, uint32(cG)+16))
	bi = nX
	c0 = oL
	g0 = nZ
	g1 = nY
	goto eq
s:
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = g8
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 4
	on = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = g7
	*(*int64)(unsafe.Add(a, uint32(cJ)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = cH
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq + 20
	goto eG
er:
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 - 4
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	eo = n6
	goto es
et:
	n8 = m.G0
	g2 = n8 - 32
	m.G0 = g2
	n9 = *(*int32)(unsafe.Add(a, _consts[99]))
	cH = n9
	aq = g2
	g3 = base.B2i32(bi&1 == 0)
	goto eu
ev:
	if g3 != 0 {
		g5 = bi
		goto eA
	}
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = c0
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = bi >> 1
	cI = aq + 16
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn5082(m, cH, 25273705, cI)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		g7 = cI
		g8 = 0
		goto s
	}
	goto ey
ez:
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	*(*int64)(unsafe.Add(a, uint32(aq))) = c0
	goto eC
eD:
	m.StepsLeft = b - 1
	Fn5082(m, cH, 25273676, aq)
	a = m.M
	b = m.StepsLeft
	g6 = 1
	og = m.G1
	if og == g6 {
		g7 = g5
		g8 = g6
		goto s
	}
	goto eE
eF:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10540(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, a4, a5, a6, a7, a8, a9, ba, Q, bb, bc, bd, be, bf, bg, bh int32
	var c, bi, aQ, R, bj, bk, bl, bm, bn, aR, bo, bp, S, T, bq, br int32
	var bs, bt, bu, bv, bw, U, bx, aS, by, bz, V, bA, bB, aT, bC, f int32
	var bD, aU, aV, bE, bF, bG, bH, bI, bJ, aW, bK, bL, bM, aX, bN, G int32
	var bO, bP, bQ, aY, bR, H, bS, bT, bU, bV, I, bW, bX, bY, bZ, J int32
	var b0, b1, b2, b3, K, b4, b5, b6, b7, L, b8, b9, ca, cb, N, cc int32
	var cd, ce, cf, O, cg, ch, ci, cj, P, ck, cl, cm, cn, g, co, cp int32
	var W, X, cq, cr, cs, h, ct, cu, Y, Z, cv, cw, cx, i, cy, cz int32
	var aa, ab, cA, cB, cC, j, cD, cE, ac, ad, cF, cG, cH, k, cI, cJ int32
	var ae, af, cK, cL, cM, l, cN, cO, ag, ah, cP, cQ, cR, n, cS, cT int32
	var ai, aj, cU, cV, cW, o, cX, cY, ak, al, cZ, c0, c1, p, c2, c3 int32
	var am, an, c4, c5, c6, q, c7, c8, ao, ap, c9, aZ, da, db, r, dc int32
	var dd, aq, ar, de, df, dg, s, dh, di, as, at, dj, dk, dl, t, dm int32
	var dn, au, av, do, dp, dq, u, dr, ds, aw, ax, dt, du, dv, v, dw int32
	var dx, ay, az, dy, dz, dA, w, dB, dC, aA, aB, dD, dE, dF, x, dG int32
	var dH, a0, dI, y, dJ, a1, dK, dL, dM, aC, dN, z, dO, dP, aD, aE int32
	var dQ, dR, dS, A, dT, dU, aF, aG, dV, dW, dX, B, dY, dZ, aH, aI int32
	var d0, d1, d2, C, d3, d4, aJ, aK, d5, d6, d7, D, d8, d9, aL, aM int32
	var ea, eb, ec, E, ed, ee, aN, aO, ef, eg, eh, F, ei, ej, a2, ek int32
	var el, d, e, em, en, eo, ep, eq, a3, er, es, et, eu, ev int32
	aP = 0
	a4 = m.G1
	if a4 == 2 {
		goto e
	}
	Q = aP
f:
	bb = m.G1
	if bb == 2 {
		goto g
	}
	c = aP
h:
	bi = m.G1
	aQ = 0
	if base.B2i32(bi == aQ)|base.B2i32(c == aQ) != 0 {
		goto i
	}
	G = Q
j:
	bO = m.G1
	if bO == 0 {
		goto k
	}
l:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(c == 1) != 0 {
		goto m
	}
	H = G
n:
	bS = m.G1
	if bS == 0 {
		goto o
	}
p:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(c == 2) != 0 {
		goto q
	}
	I = H
r:
	bW = m.G1
	if bW == 0 {
		goto s
	}
t:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(c == 3) != 0 {
		goto u
	}
	J = I
v:
	b0 = m.G1
	if b0 == 0 {
		goto w
	}
x:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(c == 4) != 0 {
		goto y
	}
	K = J
z:
	b4 = m.G1
	if b4 == 0 {
		goto A
	}
B:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(c == 5) != 0 {
		goto C
	}
	L = K
D:
	b8 = m.G1
	if b8 == 0 {
		goto E
	}
F:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(c == 6) != 0 {
		goto G
	}
	N = L
H:
	cc = m.G1
	if cc == 0 {
		goto I
	}
J:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(c == 7) != 0 {
		goto K
	}
	O = N
L:
	cg = m.G1
	if cg == 0 {
		goto M
	}
N:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(c == 8) != 0 {
		goto O
	}
	P = O
P:
	ck = m.G1
	if ck == 0 {
		goto Q
	}
R:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(c == 9) != 0 {
		goto S
	}
	g = P
T:
	co = m.G1
	if co == 0 {
		goto U
	}
	X = g
V:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(c == 10) != 0 {
		goto W
	}
	h = X
X:
	ct = m.G1
	if ct == 0 {
		goto Y
	}
	Z = h
Z:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(c == 11) != 0 {
		goto aa
	}
	i = Z
ab:
	cy = m.G1
	if cy == 0 {
		goto ac
	}
	ab = i
ad:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(c == 12) != 0 {
		goto ae
	}
	j = ab
af:
	cD = m.G1
	if cD == 0 {
		goto ag
	}
	ad = j
ah:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(c == 13) != 0 {
		goto ai
	}
	k = ad
aj:
	cI = m.G1
	if cI == 0 {
		goto ak
	}
	af = k
al:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(c == 14) != 0 {
		goto am
	}
	l = af
an:
	cN = m.G1
	if cN == 0 {
		goto ao
	}
	ah = l
ap:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(c == 15) != 0 {
		goto aq
	}
	n = ah
ar:
	cS = m.G1
	if cS == 0 {
		goto as
	}
	aj = n
at:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(c == 16) != 0 {
		goto au
	}
	o = aj
av:
	cX = m.G1
	if cX == 0 {
		goto aw
	}
	al = o
ax:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(c == 17) != 0 {
		goto ay
	}
	p = al
az:
	c2 = m.G1
	if c2 == 0 {
		goto aA
	}
	an = p
aB:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(c == 18) != 0 {
		goto aC
	}
	q = an
aD:
	c7 = m.G1
	if c7 == 0 {
		goto aE
	}
	ap = q
aF:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(c == 19) != 0 {
		goto aG
	}
	r = ap
aH:
	dc = m.G1
	if dc == 0 {
		goto aI
	}
	ar = r
aJ:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(c == 20) != 0 {
		goto aK
	}
	s = ar
aL:
	dh = m.G1
	if dh == 0 {
		goto aM
	}
	at = s
aN:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(c == 21) != 0 {
		goto aO
	}
	t = at
aP:
	dm = m.G1
	if dm == 0 {
		goto aQ
	}
	av = t
aR:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(c == 22) != 0 {
		goto aS
	}
	u = av
aT:
	dr = m.G1
	if dr == 0 {
		goto aU
	}
	ax = u
aV:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(c == 23) != 0 {
		goto aW
	}
	v = ax
aX:
	dw = m.G1
	if dw == 0 {
		goto aY
	}
	az = v
aZ:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(c == 24) != 0 {
		goto a0
	}
	w = az
a1:
	dB = m.G1
	if dB == 0 {
		goto a2
	}
	aB = w
a3:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(c == 25) != 0 {
		goto a4
	}
	x = aB
a5:
	dG = m.G1
	if dG == 0 {
		goto a6
	}
	y = x
a7:
	dJ = m.G1
	if y != 0 {
		goto a8
	}
	a1 = 1
a9:
	if a1 != 0 {
		goto ba
	}
	z = y
bb:
	dO = m.G1
	if dO == 0 {
		goto bc
	}
	aE = z
bd:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(c == 27) != 0 {
		goto be
	}
	A = aE
bf:
	dT = m.G1
	if dT == 0 {
		goto bg
	}
	aG = A
bh:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(c == 28) != 0 {
		goto bi
	}
	B = aG
bj:
	dY = m.G1
	if dY == 0 {
		goto bk
	}
	aI = B
bl:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(c == 29) != 0 {
		goto bm
	}
	C = aI
bn:
	d3 = m.G1
	if d3 == 0 {
		goto bo
	}
	aK = C
bp:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(c == 30) != 0 {
		goto bq
	}
	D = aK
br:
	d8 = m.G1
	if d8 == 0 {
		goto bs
	}
	aM = D
bt:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(c == 31) != 0 {
		goto bu
	}
	E = aM
bv:
	ed = m.G1
	if ed == 0 {
		goto bw
	}
	aO = E
bx:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(c == 32) != 0 {
		goto by
	}
	F = aO
bz:
	ei = m.G1
	if ei == 0 {
		goto bA
	}
bB:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(c == 33) != 0 {
		goto bC
	}
b:
	m.StepsLeft = b
	return
e:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	Q = ba
	goto f
a:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = e
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + a3
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = d
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + a3
	m.StepsLeft = b
	return
g:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	c = bh
	goto h
i:
	R = 0
	bj = m.G1
	if bj == 2 {
		goto bD
	}
	S = R
	T = R
bE:
	bq = m.G1
	if bq == 2 {
		goto bF
	}
	U = R
bG:
	bx = m.G1
	aS = 0
	if base.B2i32(bx == aS)|base.B2i32(U == aS) != 0 {
		goto bH
	}
	V = T
bI:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(U == 1) != 0 {
		goto bJ
	}
	f = S
bK:
	bD = m.G1
	if bD == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bN = m.G1
	if bN == 1 {
		d = Q
		e = 0
		goto a
	}
	G = aX
	goto j
bD:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 8
	bn = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(aR)))
	bp = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	S = bo
	T = bp
	goto bE
d:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aV
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = S
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 8
	aX = 0
	goto c
bF:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	U = bw
	goto bG
bH:
	m.StepsLeft = b - 1
	by = Fn5821(m, 48)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		aU = T
		aV = 0
		goto d
	}
	V = by
	goto bI
bJ:
	m.StepsLeft = b - 1
	bB = Fn5821(m, 24)
	a = m.M
	b = m.StepsLeft
	aT = 1
	bC = m.G1
	if bC == aT {
		aU = V
		aV = aT
		goto d
	}
	f = bB
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = V
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 27867968
	*(*int64)(unsafe.Add(a, uint32(f))) = 770
	aX = f
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[100])) = G
	goto l
m:
	m.StepsLeft = b - 1
	bQ = Fn9994(m, 25251454, 20)
	a = m.M
	b = m.StepsLeft
	aY = 1
	bR = m.G1
	if bR == aY {
		d = G
		e = aY
		goto a
	}
	H = bQ
	goto n
o:
	*(*int32)(unsafe.Add(a, _consts[101])) = H
	goto p
q:
	m.StepsLeft = b - 1
	bU = Fn9994(m, 25267617, 25)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		d = H
		e = 2
		goto a
	}
	I = bU
	goto r
s:
	*(*int32)(unsafe.Add(a, _consts[102])) = I
	goto t
u:
	m.StepsLeft = b - 1
	bY = Fn9994(m, 25197649, 11)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		d = I
		e = 3
		goto a
	}
	J = bY
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[103])) = J
	goto x
y:
	m.StepsLeft = b - 1
	b2 = Fn9994(m, 25221019, 10)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		d = J
		e = 4
		goto a
	}
	K = b2
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[104])) = K
	goto B
C:
	m.StepsLeft = b - 1
	b6 = Fn9994(m, 25174486, 16)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		d = K
		e = 5
		goto a
	}
	L = b6
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[105])) = L
	goto F
G:
	m.StepsLeft = b - 1
	ca = Fn9994(m, 25197661, 15)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		d = L
		e = 6
		goto a
	}
	N = ca
	goto H
I:
	*(*int32)(unsafe.Add(a, _consts[106])) = N
	goto J
K:
	m.StepsLeft = b - 1
	ce = Fn9994(m, 25251630, 15)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		d = N
		e = 7
		goto a
	}
	O = ce
	goto L
M:
	*(*int32)(unsafe.Add(a, _consts[107])) = O
	goto N
O:
	m.StepsLeft = b - 1
	ci = Fn9994(m, 25267643, 20)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		d = O
		e = 8
		goto a
	}
	P = ci
	goto P
Q:
	*(*int32)(unsafe.Add(a, _consts[108])) = P
	goto R
S:
	m.StepsLeft = b - 1
	cm = Fn9994(m, 25285412, 7)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		d = P
		e = 9
		goto a
	}
	g = cm
	goto T
U:
	if g&1 != 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	cp = Fn10002(m, g)
	a = m.M
	b = m.StepsLeft
	W = cp
bN:
	*(*int32)(unsafe.Add(a, _consts[109])) = W
	X = W
	goto V
bM:
	W = g<<8 | 14
	goto bN
W:
	m.StepsLeft = b - 1
	cr = Fn9994(m, 25253850, 5)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		d = X
		e = 10
		goto a
	}
	h = cr
	goto X
Y:
	if h&1 != 0 {
		goto bO
	}
	m.StepsLeft = b - 1
	cu = Fn10002(m, h)
	a = m.M
	b = m.StepsLeft
	Y = cu
bP:
	*(*int32)(unsafe.Add(a, _consts[110])) = Y
	Z = Y
	goto Z
bO:
	Y = h<<8 | 14
	goto bP
aa:
	m.StepsLeft = b - 1
	cw = Fn9994(m, 25281171, 7)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		d = Z
		e = 11
		goto a
	}
	i = cw
	goto ab
ac:
	if i&1 != 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	cz = Fn10002(m, i)
	a = m.M
	b = m.StepsLeft
	aa = cz
bR:
	*(*int32)(unsafe.Add(a, _consts[111])) = aa
	ab = aa
	goto ad
bQ:
	aa = i<<8 | 14
	goto bR
ae:
	m.StepsLeft = b - 1
	cB = Fn9994(m, 25245282, 8)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		d = ab
		e = 12
		goto a
	}
	j = cB
	goto af
ag:
	if j&1 != 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	cE = Fn10002(m, j)
	a = m.M
	b = m.StepsLeft
	ac = cE
bT:
	*(*int32)(unsafe.Add(a, _consts[112])) = ac
	ad = ac
	goto ah
bS:
	ac = j<<8 | 14
	goto bT
ai:
	m.StepsLeft = b - 1
	cG = Fn9994(m, 25239197, 3)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		d = ad
		e = 13
		goto a
	}
	k = cG
	goto aj
ak:
	if k&1 != 0 {
		goto bU
	}
	m.StepsLeft = b - 1
	cJ = Fn10002(m, k)
	a = m.M
	b = m.StepsLeft
	ae = cJ
bV:
	*(*int32)(unsafe.Add(a, _consts[113])) = ae
	af = ae
	goto al
bU:
	ae = k<<8 | 14
	goto bV
am:
	m.StepsLeft = b - 1
	cL = Fn9994(m, 25174232, 4)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		d = af
		e = 14
		goto a
	}
	l = cL
	goto an
ao:
	if l&1 != 0 {
		goto bW
	}
	m.StepsLeft = b - 1
	cO = Fn10002(m, l)
	a = m.M
	b = m.StepsLeft
	ag = cO
bX:
	*(*int32)(unsafe.Add(a, _consts[114])) = ag
	ah = ag
	goto ap
bW:
	ag = l<<8 | 14
	goto bX
aq:
	m.StepsLeft = b - 1
	cQ = Fn9994(m, 25209443, 4)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		d = ah
		e = 15
		goto a
	}
	n = cQ
	goto ar
as:
	if n&1 != 0 {
		goto bY
	}
	m.StepsLeft = b - 1
	cT = Fn10002(m, n)
	a = m.M
	b = m.StepsLeft
	ai = cT
bZ:
	*(*int32)(unsafe.Add(a, _consts[115])) = ai
	aj = ai
	goto at
bY:
	ai = n<<8 | 14
	goto bZ
au:
	m.StepsLeft = b - 1
	cV = Fn9994(m, 25279308, 21)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		d = aj
		e = 16
		goto a
	}
	o = cV
	goto av
aw:
	if o&1 != 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	cY = Fn10002(m, o)
	a = m.M
	b = m.StepsLeft
	ak = cY
b1:
	*(*int32)(unsafe.Add(a, _consts[116])) = ak
	al = ak
	goto ax
b0:
	ak = o<<8 | 14
	goto b1
ay:
	m.StepsLeft = b - 1
	c0 = Fn9994(m, 25233515, 20)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		d = al
		e = 17
		goto a
	}
	p = c0
	goto az
aA:
	if p&1 != 0 {
		goto b2
	}
	m.StepsLeft = b - 1
	c3 = Fn10002(m, p)
	a = m.M
	b = m.StepsLeft
	am = c3
b3:
	*(*int32)(unsafe.Add(a, _consts[117])) = am
	an = am
	goto aB
b2:
	am = p<<8 | 14
	goto b3
aC:
	m.StepsLeft = b - 1
	c5 = Fn9994(m, 25239234, 23)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		d = an
		e = 18
		goto a
	}
	q = c5
	goto aD
aE:
	if q&1 != 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	c8 = Fn10002(m, q)
	a = m.M
	b = m.StepsLeft
	ao = c8
b5:
	*(*int32)(unsafe.Add(a, _consts[118])) = ao
	ap = ao
	goto aF
b4:
	ao = q<<8 | 14
	goto b5
aG:
	aZ = 19
	m.StepsLeft = b - 1
	da = Fn9994(m, 25166168, aZ)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		d = ap
		e = aZ
		goto a
	}
	r = da
	goto aH
aI:
	if r&1 != 0 {
		goto b6
	}
	m.StepsLeft = b - 1
	dd = Fn10002(m, r)
	a = m.M
	b = m.StepsLeft
	aq = dd
b7:
	*(*int32)(unsafe.Add(a, _consts[119])) = aq
	ar = aq
	goto aJ
b6:
	aq = r<<8 | 14
	goto b7
aK:
	m.StepsLeft = b - 1
	df = Fn9994(m, 25292764, 8)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		d = ar
		e = 20
		goto a
	}
	s = df
	goto aL
aM:
	if s&1 != 0 {
		goto b8
	}
	m.StepsLeft = b - 1
	di = Fn10002(m, s)
	a = m.M
	b = m.StepsLeft
	as = di
b9:
	*(*int32)(unsafe.Add(a, _consts[120])) = as
	at = as
	goto aN
b8:
	as = s<<8 | 14
	goto b9
aO:
	m.StepsLeft = b - 1
	dk = Fn9994(m, 25174424, 12)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		d = at
		e = 21
		goto a
	}
	t = dk
	goto aP
aQ:
	if t&1 != 0 {
		goto ca
	}
	m.StepsLeft = b - 1
	dn = Fn10002(m, t)
	a = m.M
	b = m.StepsLeft
	au = dn
cb:
	*(*int32)(unsafe.Add(a, _consts[121])) = au
	av = au
	goto aR
ca:
	au = t<<8 | 14
	goto cb
aS:
	m.StepsLeft = b - 1
	dp = Fn9994(m, 25174486, 16)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		d = av
		e = 22
		goto a
	}
	u = dp
	goto aT
aU:
	if u&1 != 0 {
		goto cc
	}
	m.StepsLeft = b - 1
	ds = Fn10002(m, u)
	a = m.M
	b = m.StepsLeft
	aw = ds
cd:
	*(*int32)(unsafe.Add(a, _consts[122])) = aw
	ax = aw
	goto aV
cc:
	aw = u<<8 | 14
	goto cd
aW:
	m.StepsLeft = b - 1
	du = Fn9994(m, 25266436, 17)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		d = ax
		e = 23
		goto a
	}
	v = du
	goto aX
aY:
	if v&1 != 0 {
		goto ce
	}
	m.StepsLeft = b - 1
	dx = Fn10002(m, v)
	a = m.M
	b = m.StepsLeft
	ay = dx
cf:
	*(*int32)(unsafe.Add(a, _consts[123])) = ay
	az = ay
	goto aZ
ce:
	ay = v<<8 | 14
	goto cf
a0:
	m.StepsLeft = b - 1
	dz = Fn9994(m, 25266454, 12)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		d = az
		e = 24
		goto a
	}
	w = dz
	goto a1
a2:
	if w&1 != 0 {
		goto cg
	}
	m.StepsLeft = b - 1
	dC = Fn10002(m, w)
	a = m.M
	b = m.StepsLeft
	aA = dC
ch:
	*(*int32)(unsafe.Add(a, _consts[124])) = aA
	aB = aA
	goto a3
cg:
	aA = w<<8 | 14
	goto ch
a4:
	m.StepsLeft = b - 1
	dE = Fn9994(m, 25266425, 10)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		d = aB
		e = 25
		goto a
	}
	x = dE
	goto a5
a6:
	if x&1 != 0 {
		goto ci
	}
	m.StepsLeft = b - 1
	dH = Fn10002(m, x)
	a = m.M
	b = m.StepsLeft
	a0 = dH
cj:
	*(*int32)(unsafe.Add(a, _consts[125])) = a0
	dI = *(*int32)(unsafe.Add(a, _consts[126]))
	y = dI
	goto a7
ci:
	a0 = x<<8 | 14
	goto cj
a8:
	a1 = dJ
	goto a9
ba:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(c == 26) != 0 {
		goto ck
	}
	aC = y
cl:
	dN = m.G1
	if dN == 0 {
		goto cm
	}
cn:
	z = aC
	goto bb
ck:
	m.StepsLeft = b - 1
	dL = Fn9994(m, 25266456, 10)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		d = y
		e = 26
		goto a
	}
	aC = dL
	goto cl
cm:
	*(*int32)(unsafe.Add(a, _consts[126])) = aC
	goto cn
bc:
	if z&1 != 0 {
		goto co
	}
	m.StepsLeft = b - 1
	dP = Fn10002(m, z)
	a = m.M
	b = m.StepsLeft
	aD = dP
cp:
	*(*int32)(unsafe.Add(a, _consts[127])) = aD
	aE = aD
	goto bd
co:
	aD = z<<8 | 14
	goto cp
be:
	m.StepsLeft = b - 1
	dR = Fn9994(m, 25174472, 13)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		d = aE
		e = 27
		goto a
	}
	A = dR
	goto bf
bg:
	if A&1 != 0 {
		goto cq
	}
	m.StepsLeft = b - 1
	dU = Fn10002(m, A)
	a = m.M
	b = m.StepsLeft
	aF = dU
cr:
	*(*int32)(unsafe.Add(a, _consts[128])) = aF
	aG = aF
	goto bh
cq:
	aF = A<<8 | 14
	goto cr
bi:
	m.StepsLeft = b - 1
	dW = Fn9994(m, 25266459, 7)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		d = aG
		e = 28
		goto a
	}
	B = dW
	goto bj
bk:
	if B&1 != 0 {
		goto cs
	}
	m.StepsLeft = b - 1
	dZ = Fn10002(m, B)
	a = m.M
	b = m.StepsLeft
	aH = dZ
ct:
	*(*int32)(unsafe.Add(a, _consts[129])) = aH
	aI = aH
	goto bl
cs:
	aH = B<<8 | 14
	goto ct
bm:
	m.StepsLeft = b - 1
	d1 = Fn9994(m, 25240989, 9)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		d = aI
		e = 29
		goto a
	}
	C = d1
	goto bn
bo:
	if C&1 != 0 {
		goto cu
	}
	m.StepsLeft = b - 1
	d4 = Fn10002(m, C)
	a = m.M
	b = m.StepsLeft
	aJ = d4
cv:
	*(*int32)(unsafe.Add(a, _consts[130])) = aJ
	aK = aJ
	goto bp
cu:
	aJ = C<<8 | 14
	goto cv
bq:
	m.StepsLeft = b - 1
	d6 = Fn9994(m, 25253388, 4)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		d = aK
		e = 30
		goto a
	}
	D = d6
	goto br
bs:
	if D&1 != 0 {
		goto cw
	}
	m.StepsLeft = b - 1
	d9 = Fn10002(m, D)
	a = m.M
	b = m.StepsLeft
	aL = d9
cx:
	*(*int32)(unsafe.Add(a, _consts[131])) = aL
	aM = aL
	goto bt
cw:
	aL = D<<8 | 14
	goto cx
bu:
	m.StepsLeft = b - 1
	eb = Fn9994(m, 25220413, 2)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		d = aM
		e = 31
		goto a
	}
	E = eb
	goto bv
bw:
	if E&1 != 0 {
		goto cy
	}
	m.StepsLeft = b - 1
	ee = Fn10002(m, E)
	a = m.M
	b = m.StepsLeft
	aN = ee
cz:
	*(*int32)(unsafe.Add(a, _consts[132])) = aN
	aO = aN
	goto bx
cy:
	aN = E<<8 | 14
	goto cz
by:
	m.StepsLeft = b - 1
	eg = Fn9994(m, 25253531, 2)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		d = aO
		e = 32
		goto a
	}
	F = eg
	goto bz
bA:
	if F&1 != 0 {
		goto cA
	}
	m.StepsLeft = b - 1
	ej = Fn10002(m, F)
	a = m.M
	b = m.StepsLeft
	a2 = ej
cB:
	*(*int32)(unsafe.Add(a, _consts[133])) = a2
	goto bB
cA:
	a2 = F<<8 | 14
	goto cB
bC:
	m.StepsLeft = b - 1
	Fn10541(m)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		d = F
		e = 33
		goto a
	}
	goto b
	goto b
}
func Fn10784(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aM, aN, aO, aP, aQ, h, aR, aS, aT, aU, aV, aW, z, i, c int32
	var J, aj, K, aX, aY, aZ, a0, a1, a2, a3, j, a4, a5, ak, g, a6 int32
	var al, L, a7, a8, a9, ba, bb, N, bc, bd, be, p, am, an, bf, bg int32
	var bh, bi, bj, bk, bl, ao, bm, bn, bo, O, P, bp, ap, aq, bq, br int32
	var ar, bs, bt, bu, bv, bw, bx, by, Q, bz, bA, bB, as, bC, d, bD int32
	var k, bE, bF, A, bG, bH, bI, bJ, bK, q, bL, bM, bN, bO, bP, r int32
	var l, at, au, R, bQ, bR, bS, bT, bU, bV, bW, B, bX, bY, av, bZ int32
	var b0, S, e, b1, C, b2, aw, b3, b4, D, b5, b6, E, b7, b8, ax int32
	var b9, T, ca, cb, cc, U, V, W, cd, ay, ce, cf, cg, X, Y, Z int32
	var aa, ab, ch, ci, cj, ck, cl, cm, s, cn, co, cp, az, cq, cr, F int32
	var cs, ac, ad, ct, cu, cv, cw, cx, cy, cz, cA, aA, cB, cC, n, aB int32
	var cD, t, aC, G, aD, aE, aF, cE, cF, f, H, cG, cH, aG, cI, ae int32
	var af, cJ, ag, aH, cK, aI, aJ, cL, cM, cN, cO, cP, cQ, cR, cS, I int32
	var cT, cU, cV, cW, cX, ah, cY, cZ, aK, ai, c0, aL, c1, c2, c3, u int32
	var v, w, x, c4, c5, c6, c7, c8, c9, o, da, db, dc int32
	_, _ = ce, c1
	y = 0
	aM = m.G1
	if aM == 2 {
		goto l
	}
	z = l0
	i = l1
	c = l2
	J = y
	aj = y
	K = y
m:
	aX = m.G1
	if aX == 2 {
		goto n
	}
	j = y
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	g = aj
q:
	a6 = m.G1
	al = 0
	if base.B2i32(a6 == al)|base.B2i32(j == al) != 0 {
		goto r
	}
	d = J
s:
	bD = m.G1
	if bD == 0 {
		goto t
	}
	k = K
u:
	bE = m.G1
	if bE == 0 {
		goto v
	}
w:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
d:
	cr = m.G1
	if cr != 0 {
		goto y
	}
	F = base.B2i32(c == 0)
z:
	cs = m.G1
	if cs == 0 {
		goto A
	}
	ad = F
B:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
D:
	I = ad
e:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	cV = m.G1
	if cV == 0 {
		goto G
	}
	ah = I
H:
	cY = m.G1
	if cY == 0 {
		goto I
	}
	ai = ah
J:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(j == 4) != 0 {
		goto K
	}
f:
	c3 = m.G1
	if c3 == 0 {
		goto L
	}
M:
	m.StepsLeft = b
	return
l:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z = aR
	i = aW
	c = aS
	J = aU
	aj = aT
	K = aV
	goto m
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = x
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = w
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 24
	m.StepsLeft = b
	return
n:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	j = a3
	goto o
p:
	a5 = m.G0
	ak = a5 - 16
	m.G0 = ak
	g = ak
	goto q
r:
	L = 0
	a7 = m.G1
	if a7 == 2 {
		goto N
	}
	p = i
	am = L
	an = L
O:
	bf = m.G1
	if bf == 2 {
		goto P
	}
	ao = L
Q:
	bm = m.G1
	if bm == 0 {
		goto R
	}
	O = am
	P = an
S:
	bp = m.G1
	ap = 0
	if base.B2i32(bp == ap)|base.B2i32(ao == ap) != 0 {
		goto T
	}
	ar = p
U:
	bs = m.G1
	if bs == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bC = m.G1
	if bC == 1 {
		u = i
		v = J
		w = K
		x = 0
		goto a
	}
	d = as
	goto s
N:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	bd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	be = *(*int32)(unsafe.Add(a, uint32(N)+8))
	p = bc
	am = be
	an = bd
	goto O
W:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aq
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = O
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	as = 0
	goto g
P:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ao = bl
	goto Q
R:
	m.StepsLeft = b - 1
	bn = Fn12725(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bo = Fn4659(m)
	a = m.M
	b = m.StepsLeft
	O = bn
	P = bo
	goto S
T:
	aq = 0
	m.StepsLeft = b - 1
	bq = Fn9993(m, p, O, P, aq)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto W
	}
	ar = bq
	goto U
V:
	as = ar
	goto g
t:
	k = base.B2i32(d&14 == 10) & base.B2i32(174 < uint32(d))
	goto u
v:
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	goto w
x:
	A = 0
	bG = m.G1
	if bG == 2 {
		goto X
	}
	r = 25182415
	l = g
	at = A
	au = A
	R = A
Y:
	bQ = m.G1
	if bQ == 2 {
		goto Z
	}
	B = A
aa:
	bX = m.G1
	if bX == 0 {
		goto ab
	}
	S = at
	e = au
ac:
	b1 = m.G1
	if b1 == 0 {
		goto ad
	}
	C = S
ae:
	b2 = m.G1
	aw = 0
	if base.B2i32(b2 == aw)|base.B2i32(B == aw) != 0 {
		goto af
	}
	D = C
ag:
	b5 = m.G1
	if b5 == 0 {
		goto ah
	}
	E = R
ai:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(B == 1) != 0 {
		goto aj
	}
	T = l
ak:
	ca = m.G1
	if ca == 0 {
		goto al
	}
	U = r
	V = T
	W = D
am:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(B == 2) != 0 {
		goto an
	}
h:
	cg = m.G1
	if cg == 0 {
		goto ao
	}
i:
	az = 1
	cq = m.G1
	if cq == az {
		u = i
		v = d
		w = k
		x = az
		goto a
	}
	goto d
X:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	bM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = bL
	l = bP
	at = bM
	au = bN
	R = bO
	goto Y
b:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ab
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(s))) = X
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aa
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 20
	goto i
Z:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	B = bW
	goto aa
ab:
	bY = m.G0
	av = bY - 16
	m.G0 = av
	m.StepsLeft = b - 1
	bZ = Fn11024(m)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	S = base.B2i32(b0 == 2)
	e = av
	goto ac
ad:
	if S != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	C = e + 8
	goto ae
af:
	m.StepsLeft = b - 1
	b3 = Fn11146(m, C)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		X = r
		Y = l
		Z = C
		aa = R
		ab = 0
		goto b
	}
	D = b3
	goto ag
ah:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = b6
	goto ai
aj:
	m.StepsLeft = b - 1
	b8 = Fn5090(m, 0, D, E, r, l)
	a = m.M
	b = m.StepsLeft
	ax = 1
	b9 = m.G1
	if b9 == ax {
		X = r
		Y = l
		Z = D
		aa = E
		ab = ax
		goto b
	}
	T = b8
	goto ak
al:
	cb = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	cc = *(*int32)(unsafe.Add(a, _consts[88]))
	U = cb
	V = cc
	W = e + 12
	goto am
an:
	ay = 1
	m.StepsLeft = b - 1
	ce = Fn11001(m, U, V, ay, W)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == ay {
		X = U
		Y = V
		Z = W
		aa = E
		ab = 2
		goto b
	}
	goto h
ao:
	m.G0 = e + 16
	goto i
y:
	F = i
	goto z
A:
	if F != 0 {
		I = F
		goto e
	}
	ac = c & 3
	if ac != 0 {
		I = ac
		goto e
	}
	ad = ac
	goto B
C:
	cu = m.G1
	if cu == 2 {
		goto ap
	}
	aA = 0
aq:
	cB = m.G1
	if cB == 0 {
		goto ar
	}
as:
	cK = m.G1
	aI = 0
	if base.B2i32(cK == aI)|base.B2i32(aA == aI) != 0 {
		goto at
	}
au:
	cM = m.G1
	if cM == 0 {
		goto av
	}
j:
	cS = m.G1
	if cS == 1 {
		u = ad
		v = d
		w = k
		x = 2
		goto a
	}
	goto D
aw:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aJ
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	goto j
ap:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aA = cA
	goto aq
ar:
	cC = m.G0
	n = cC - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&30 != 2 {
		goto k
	}
	if aB&4096 != 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	t = cD
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = t | 4096
	if aC == t {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == G {
		goto ay
	}
	aD = G
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if t != G {
		t = G
		goto ax
	}
k:
	aE = *(*int32)(unsafe.Add(a, _consts[61]))
	if aE == 0 {
		goto aA
	}
	f = aE
aB:
	H = *(*int32)(unsafe.Add(a, uint32(f+132)))
	cG = *(*int32)(unsafe.Add(a, uint32(f+136)))
	if H != cG {
		goto aC
	}
	aG = f + 128
	cI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if H != 0 {
		goto aD
	}
	ae = 64
aE:
	m.StepsLeft = b - 1
	af = Fn12744(m, cI, ae<<2)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(f+136))) = ae
	*(*int32)(unsafe.Add(a, uint32(aG))) = af
	cJ = *(*int32)(unsafe.Add(a, uint32(f+132)))
	ag = cJ
	aH = af
aF:
	*(*int32)(unsafe.Add(a, uint32(f+132))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(aH+ag<<2))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 8
c:
	m.G0 = n + 16
	goto j
ay:
	aD = aC
	goto az
aA:
	aF = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aF
	cE = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+12)))
	f = cF
	goto aB
aC:
	cH = *(*int32)(unsafe.Add(a, uint32(f+128)))
	ag = H
	aH = cH
	goto aF
aD:
	ae = H << 1
	goto aE
at:
	aJ = 0
	m.StepsLeft = b - 1
	Fn5112(m, 25167408, aJ)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto aw
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	Fn10742(m, z, d, c)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		u = I
		v = d
		w = k
		x = 3
		goto a
	}
	goto F
G:
	cW = *(*int32)(unsafe.Add(a, _consts[60]))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW+200))))
	ah = base.B2i32(cX&1 == 0)
	goto H
I:
	if ah != 0 {
		goto f
	}
	if d&1 != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	cZ = Fn10002(m, d)
	a = m.M
	b = m.StepsLeft
	aK = cZ
aH:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aK
	ai = g + 12
	goto J
aG:
	aK = d<<8 | 14
	goto aH
K:
	aL = 1
	m.StepsLeft = b - 1
	c1 = Fn10966(m, z, 2929, aL, ai)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == aL {
		u = ai
		v = d
		w = k
		x = 4
		goto a
	}
	goto f
L:
	m.G0 = g + 16
	goto M
}
func Fn11478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, gs, gt, gu, gv, gw, w, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, gI, gJ, aR, F, ap, x, dS, dT, bZ, b0, b1, b2, R, b3 int32
	var b4, gK, gL, gM, gN, gO, gP, gQ, g, gR, dU, dV, b5, c, gS, dW int32
	var gT, dX, dY, gU, gV, dZ, gW, H, gX, d0, d1, d2, d3, aS, gY, d4 int32
	var X, d5, aq, d6, b6, b7, gZ, g0, b8, g1, d7, aT, aU, g2, b9, g3 int32
	var d8, J, d9, g4, aV, aW, S, e, aX, ea, g5, g6, eb, ca, g7, aY int32
	var g8, cb, g9, ec, ha, hb, aZ, y, z, A, a0, a1, cc, h, d, f int32
	var i, j, hc, ar, ed, G, cd, ce, hd, ee, cf, he, as, hf, cg, hg int32
	var hh, ef, a2, hi, ch, eg, hj, hk, ci, eh, hl, hm, cj, ei, hn, ho int32
	var ej, a3, hp, ck, at, ek, el, hq, hr, em, a4, au, cl, hs, cm, ht int32
	var hu, hv, hw, hx, ad, hy, hz, hA, hB, hC, hD, Y, a5, cn, a6, en int32
	var eo, hE, hF, hG, hH, hI, hJ, hK, ep, hL, hM, eq, a7, B, hN, er int32
	var es, hO, et, co, cp, cq, hP, eu, hQ, hR, cr, hS, hT, hU, cs, hV int32
	var hW, hX, hY, hZ, h0, h1, ae, h2, h3, h4, ev, ew, h5, ct, h6, cu int32
	var a8, ex, h7, ey, ez, eA, eB, T, eC, eD, h8, a9, cv, av, h9, ba int32
	var ia, ib, ic, id, aw, eE, bb, bc, cw, ie, bd, ig, ih, ii, ij, ik int32
	var cx, il, im, in, ax, eF, eG, io, ip, iq, ir, is, it, iu, cy, iv int32
	var iw, ix, be, cz, iy, bf, iz, iA, iB, af, ag, ay, eH, iC, iD, iE int32
	var eI, az, eJ, iF, bg, iG, eK, iH, iI, cA, iJ, eL, cB, iK, iL, eM int32
	var iM, eN, aA, iN, iO, eO, cC, iP, iQ, eP, bh, iR, eQ, eR, eS, iS int32
	var iT, iU, iV, iW, iX, cD, iY, iZ, i0, eT, i1, Z, i2, i3, ah, eU int32
	var i4, eV, i5, bi, eW, eX, i6, i7, eY, bj, aB, cE, i8, cF, i9, ja int32
	var jb, jc, jd, ai, je, jf, jg, jh, ji, jj, aa, bk, cG, bl, eZ, e0 int32
	var jk, jl, jm, jn, jo, jp, jq, e1, jr, js, e2, bm, C, jt, e3, e4 int32
	var ju, e5, cH, cI, cJ, jv, e6, jw, jx, cK, jy, jz, jA, cL, jB, jC int32
	var jD, jE, jF, jG, jH, aj, jI, jJ, jK, e7, jL, cM, jM, cN, K, cO int32
	var aC, jN, ak, al, jO, jP, jQ, cP, bn, jR, cQ, aD, jS, cR, e8, jT int32
	var jU, cS, e9, jV, jW, cT, fa, jX, jY, fb, bo, cU, cV, fc, jZ, j0 int32
	var am, bp, bq, j1, cW, j2, j3, j4, j5, j6, an, j7, j8, j9, ka, kb int32
	var kc, ab, br, cX, bs, fd, fe, kd, ke, kf, kg, kh, ki, kj, ff, kk int32
	var kl, fg, bt, D, km, fh, kn, fi, cY, cZ, fj, ko, fk, kp, kq, kr int32
	var ks, kt, ku, kv, kw, kx, ky, kz, kA, ao, kB, kC, kD, kE, kF, fl int32
	var aE, aF, aG, kG, L, N, O, P, kH, kI, kJ, kK, bu, kL, fm, kM int32
	var kN, kO, kP, kQ, bv, kR, kS, kT, kU, c0, c1, aH, fn, kV, kW, kX int32
	var kY, kZ, k0, k1, fo, k2, k3, c2, c3, k4, fp, k5, k6, fq, k7, k8 int32
	var k9, la, lb, lc, ld, bw, le, lf, lg, fr, lh, bx, li, lj, c4, c5 int32
	var c6, c7, c8, lk, c9, ll, lm, ln, lo, lp, by, lq, lr, ls, lt, da int32
	var db, aI, fs, lu, lv, lw, lx, ly, lz, lA, ft, lB, lC, dc, dd, lD int32
	var fu, lE, lF, fv, lG, lH, lI, lJ, lK, lL, lM, bz, lN, lO, lP, fw int32
	var lQ, bA, lR, lS, fx, fy, U, V, Q, W, lT, lU, bB, lV, fz, lW int32
	var lX, lY, lZ, l4, bC, l5, l6, l7, l8, de, df, aJ, fA, l9, ma, mb int32
	var mc, md, me, mf, fB, mg, mh, dg, dh, mi, fC, mj, mk, fD, ml, mm int32
	var mn, mo, mp, mq, mr, bD, ms, mt, mu, fE, mv, di, mw, mx, fF, bE int32
	var my, fG, mz, mA, mB, mC, mD, bF, mE, mF, mG, mH, dj, dk, aK, fH int32
	var mI, mJ, mK, mL, mM, mN, mO, fI, mP, mQ, dl, dm, mR, fJ, mS, mT int32
	var fK, mU, mV, mW, mX, mY, mZ, m0, bG, m1, m2, m3, fL, m4, dn, m5 int32
	var bH, m6, m7, m8, bI, m9, fM, na, nb, nc, nd, ne, bJ, nf, ng, nh int32
	var ni, do, dp, aL, fN, nj, nk, nl, nm, nn, no, np, fO, nq, nr, dq int32
	var dr, ns, fP, nt, nu, fQ, nv, nw, nx, ny, nz, nA, nB, bK, nC, nD int32
	var nE, fR, nF, bL, nG, nH, ds, nI, dt, nJ, nK, nL, nM, nN, bM, nO int32
	var nP, nQ, nR, du, dv, aM, fS, nS, nT, nU, nV, nW, nX, nY, fT, nZ int32
	var n0, dw, dx, n1, fU, n2, n3, fV, n4, n5, n6, n7, n8, n9, oa, bN int32
	var ob, oc, od, fW, oe, bO, of, og, fX, fY, oh, bP, oi, fZ, oj, ok int32
	var ol, om, on, bQ, oo, op, oq, or, dy, dz, aN, f0, os, ot, ou, ov int32
	var ow, ox, oy, f1, oz, oA, dA, dB, oB, f2, oC, oD, f3, oE, oF, oG int32
	var oH, oI, oJ, oK, bR, oL, oM, oN, f4, oO, bS, oP, oQ, dC, oR, f5 int32
	var dD, oS, f6, oT, oU, oV, oW, oX, bT, oY, oZ, o0, o1, dE, dF, aO int32
	var f7, o2, o3, o4, o5, o6, o7, o8, f8, o9, pa, dG, dH, pb, f9, pc int32
	var pd, ga, pe, pf, pg, ph, pi, pj, pk, bU, pl, pm, pn, gb, po, bV int32
	var pp, pq, gc, gd, pr, ps, aP, pt, ge, pu, dI, pv, pw, px, py, pz int32
	var bW, pA, pB, pC, pD, dJ, dK, aQ, gf, pE, pF, pG, pH, pI, pJ, pK int32
	var gg, pL, pM, dL, dM, pN, gh, pO, pP, gi, pQ, pR, pS, pT, pU, pV int32
	var pW, bX, pX, pY, pZ, gj, p0, dN, p1, gk, gl, p2, gm, p3, p4, p5 int32
	var p6, p7, dO, p8, p9, qa, bY, ac, gn, qb, qc, qd, qe, qf, qg, qh int32
	var gp, qi, gq, qj, dP, qk, dQ, ql, gr, qm, qn, qo, qp, qq, qr, qs int32
	var qt, qu, dR, qv, qw, qx, qy, qz, k, l, n, o, p, q, r, s int32
	var t, u, v, qA, qB, qC, qD, qE, qF, E, qG, qH, qI int32
	_, _ = kp, qm
	I = 0
	gs = m.G1
	if gs == 2 {
		goto M
	}
	aR = l0
	F = l1
	ap = l2
	x = l3
	dS = I
	dT = I
	bZ = I
	b0 = I
	b1 = I
	b2 = I
	R = I
	b3 = I
	b4 = I
N:
	gK = m.G1
	if gK == 2 {
		goto O
	}
	g = I
P:
	gR = m.G1
	if gR == 0 {
		goto Q
	}
	b5 = dS
	c = dT
R:
	gS = m.G1
	if F != 0 {
		goto S
	}
	dW = 1
T:
	if dW != 0 {
		goto U
	}
	H = aR
V:
	gX = m.G1
	if gX == 0 {
		goto W
	}
	a0 = ap
	a1 = b5
	cc = bZ
	h = b0
	d = b1
	f = b2
	i = b3
	j = b4
X:
	hc = m.G1
	if hc == 0 {
		goto Y
	}
	G = a0
	cd = a1
	ce = cc
Z:
	hd = m.G1
	if hd == 0 {
		goto aa
	}
	a4 = G
	au = cd
	cl = ce
ab:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(g == 1) != 0 {
		goto ac
	}
	ct = a4
ad:
	h6 = m.G1
	if h6 == 0 {
		goto ae
	}
	cu = ct
	a8 = au
	ex = cl
af:
	h7 = m.G1
	if h7 == 0 {
		goto ag
	}
	eA = a8
	eB = ex
ah:
	T = cu
	eC = eA
	eD = eB
ai:
	h8 = m.G1
	if h8 == 0 {
		goto aj
	}
	bb = eC
	bc = eD
	cw = R
ak:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(g == 2) != 0 {
		goto al
	}
	Z = cw
am:
	i2 = m.G1
	if i2 == 0 {
		goto an
	}
	bj = T
	aB = bb
	cE = bc
ao:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(g == 3) != 0 {
		goto ap
	}
	cM = bj
aq:
	jM = m.G1
	if jM == 0 {
		goto ar
	}
	cN = cM
	K = aB
	cO = cE
	aC = Z
n:
	jN = m.G1
	if jN == 0 {
		goto as
	}
	ak = cN
	al = cO
at:
	jO = m.G1
	if jO == 0 {
		goto au
	}
	bp = ak
	bq = K
av:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(g == 4) != 0 {
		goto aw
	}
ax:
	kF = m.G1
	if kF != 0 {
		goto ay
	}
	fl = 0
az:
	aE = bp
	aF = bq
	aG = fl
h:
	kG = m.G1
	if kG|d == 0 {
		c4 = H
		c5 = aE
		c6 = aF
		c7 = aG
		c8 = aC
		goto aA
	}
	L = aE
	N = aF
	O = aG
	P = aC
d:
	kH = m.G1
	if kH == 0 {
		goto aB
	}
	bu = H
aC:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(g == 5) != 0 {
		goto aD
	}
	bx = bu
aE:
	li = m.G1
	if li == 0 {
		goto aF
	}
	c4 = bx
	c5 = L
	c6 = N
	c7 = O
	c8 = P
aA:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(g == 6) != 0 {
		goto aG
	}
	bA = c4
aH:
	lR = m.G1
	if lR == 0 {
		goto aI
	}
	fx = bA
aJ:
	fy = fx
	U = c5
	V = c6
	Q = c7
	W = c8
aK:
	lT = m.G1
	if lT == 0 {
		goto aL
	}
	bB = fy
aM:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(g == 7) != 0 {
		goto aN
	}
	di = bB
aO:
	mw = m.G1
	if mw == 0 {
		goto aP
	}
	bE = di
aQ:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(g == 8) != 0 {
		goto aR
	}
	dn = bE
aS:
	m5 = m.G1
	if m5 == 0 {
		goto aT
	}
	bH = dn
aU:
	m6 = m.G1
	if m6 == 0 {
		goto aV
	}
	bI = bH
aW:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(g == 9) != 0 {
		goto aX
	}
	bL = bI
aY:
	nG = m.G1
	if nG == 0 {
		goto aZ
	}
	ds = bL
a0:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(g == 10) != 0 {
		goto a1
	}
	bO = ds
a2:
	of = m.G1
	if of == 0 {
		goto a3
	}
	fX = bO
a4:
	fY = fX
a5:
	oh = m.G1
	if oh == 0 {
		goto a6
	}
	bP = fY
a7:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(g == 11) != 0 {
		goto a8
	}
	bS = bP
a9:
	oP = m.G1
	if oP == 0 {
		goto ba
	}
	dC = bS
bb:
	oR = m.G1
	if oR == 0 {
		goto bc
	}
	dD = dC
bd:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(g == 12) != 0 {
		goto be
	}
	bV = dD
bf:
	pp = m.G1
	if pp == 0 {
		goto bg
	}
	gc = bV
bh:
	gd = gc
bi:
	pr = m.G1
	if pr == 0 {
		goto bj
	}
	aP = gd
bk:
	pt = m.G1
	if aP != 0 {
		goto bl
	}
	ge = 1
bm:
	if ge != 0 {
		goto bn
	}
	gl = aP
bo:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(g == 14) != 0 {
		goto bp
	}
c:
	qz = m.G1
	if qz == 0 {
		goto bq
	}
br:
	m.StepsLeft = b
	return
M:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 52
	gw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(w)))
	gy = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	gC = *(*int32)(unsafe.Add(a, uint32(w)+24))
	gD = *(*int32)(unsafe.Add(a, uint32(w)+28))
	gE = *(*int32)(unsafe.Add(a, uint32(w)+32))
	gF = *(*int32)(unsafe.Add(a, uint32(w)+36))
	gG = *(*int32)(unsafe.Add(a, uint32(w)+40))
	gH = *(*int32)(unsafe.Add(a, uint32(w)+44))
	gI = *(*int32)(unsafe.Add(a, uint32(w)+48))
	gJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aR = gx
	F = gJ
	ap = gy
	x = gz
	dS = gA
	dT = gB
	bZ = gC
	b0 = gD
	b1 = gE
	b2 = gF
	R = gG
	b3 = gH
	b4 = gI
	goto N
a:
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = v
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 4
	qF = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = u
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI + 52
	m.StepsLeft = b
	return
O:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	g = gQ
	goto P
Q:
	dU = m.G0
	dV = dU - 288
	m.G0 = dV
	b5 = dU
	c = dV
	goto R
S:
	dW = gS
	goto T
U:
	gT = m.G1
	dX = 0
	if base.B2i32(gT == dX)|base.B2i32(g == dX) != 0 {
		goto bs
	}
	dZ = aR
bt:
	gW = m.G1
	if gW == 0 {
		goto c
	}
	H = dZ
	goto V
bs:
	dY = 1
	m.StepsLeft = b - 1
	gU = Fn12683(m, 25402302, 34, dY, x)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == dY {
		k = aR
		l = ap
		n = b5
		o = bZ
		p = b0
		q = b1
		r = b2
		s = R
		t = b3
		u = b4
		v = 0
		goto a
	}
	dZ = gU
	goto bt
W:
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(H+4)))
	d3 = d2<<2 + d0
	if uint32(d3) <= uint32(ap) {
		X = d1
		goto o
	}
	aS = ap
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	if F == gY {
		goto bv
	}
	d4 = aS + 28
	if uint32(d4) < uint32(d3) {
		aS = d4
		goto bu
	}
	X = d1
o:
	d5 = 2
	aq = (F - d0) >> (uint(d5) % 32)
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if d6&d5 == 0 {
		goto bw
	}
	d7 = F
bx:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(d7-8)))
	if aU == aT {
		J = aT
		goto e
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	switch int32(uint32(g2)>>12)&31 - 2 {
	case 0:
		goto by
	default:
		J = aT
	case 4:
		goto bz
	}
e:
	if 0 <= aq {
		goto bA
	}
	if X != 0 {
		goto p
	}
	aV = aq
	aW = 25378701
i:
	S = 0
	e = d6 & 2147418113
	if uint32(e) <= 1431633920 {
		goto bB
	}
	if e <= 2004287488 {
		goto bC
	}
	g8 = base.B2i32(e == 2004287489)
	if e == 2004287489 {
		goto bD
	}
	cb = base.B2i32(e == 2022178817)
	if e == 2022178817 {
		goto bE
	}
	if e != 2040070145 {
		aZ = cb
		goto g
	}
	y = cb
	z = 25304276
	A = S
b:
	a0 = base.B2i32(X == 0)
	a1 = J
	cc = y
	h = z
	d = X
	f = A
	i = aV
	j = aW
	goto X
bv:
	X = aS
	goto o
bw:
	b6 = F
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6-8)))
	if b7 != 0 {
		goto bG
	}
bH:
	g0 = *(*int32)(unsafe.Add(a, uint32(b6-4)))
	b8 = g0 & -4
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if g1&2 == 0 {
		b6 = b8
		goto bF
	}
	d7 = b8
	goto bx
bG:
	gZ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if gZ&126976 == 24576 {
		J = b7
		goto e
	}
	goto bH
by:
	b9 = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if b9 == 0 {
		J = aT
		goto e
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if g3&126976 == 24576 {
		goto bI
	}
	d8 = 0
bJ:
	J = d8
	goto e
bz:
	J = aU
	goto e
bI:
	d8 = b9
	goto bJ
p:
	g4 = *(*int32)(unsafe.Add(a, uint32(X+16)))
	aV = g4
	aW = 25377722
	goto i
bA:
	d9 = 25378701
	if uint32(aq) <= uint32(d2) {
		aV = aq
		aW = d9
		goto i
	}
	if X == 0 {
		aV = aq
		aW = d9
		goto i
	}
	goto p
g:
	y = aZ
	z = 25357906
	A = S
	goto b
bK:
	y = aX
	z = 25349297
	A = S
	goto b
bE:
	y = cb
	z = 25319906
	A = S
	goto b
bD:
	y = g8
	z = 25316845
	A = S
	goto b
bL:
	ec = 25327845
	if J == 0 {
		y = aY
		z = ec
		A = S
		goto b
	}
	ha = *(*int32)(unsafe.Add(a, uint32(J+8)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha+44)))
	y = aY
	z = ec
	A = hb
	goto b
bM:
	g9 = *(*int32)(unsafe.Add(a, uint32(F-4)))
	y = ca
	z = 25308931
	A = g9 & -4
	goto b
bB:
	if e <= 572653568 {
		goto bN
	}
	eb = base.B2i32(e != 572653569)
	if eb == 0 {
		goto bO
	}
	ca = base.B2i32(e == 858980353)
	if e == 858980353 {
		goto bM
	}
	if e != 1145307137 {
		aZ = ca
		goto g
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(F-4)))
	y = ca
	z = 25313176
	A = g7 & -4
	goto b
bN:
	aX = base.B2i32(e == 0)
	if e == 0 {
		goto bK
	}
	if e != 286326785 {
		aZ = aX
		goto g
	}
	ea = 25325992
	if J == 0 {
		y = aX
		z = ea
		A = S
		goto b
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5+44)))
	y = aX
	z = ea
	A = g6
	goto b
bO:
	y = eb
	z = 25317584
	A = S
	goto b
bC:
	aY = base.B2i32(e == 1431633921)
	if e == 1431633921 {
		goto bL
	}
	if e != 1717960705 {
		aZ = aY
		goto g
	}
	y = aY
	z = 25327839
	A = S
	goto b
Y:
	if a0 != 0 {
		cN = a0
		K = a1
		cO = cc
		aC = R
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ed = base.B2i32(ar == 0)
	if ar == 0 {
		cN = ar
		K = a1
		cO = ed
		aC = R
		goto n
	}
	G = ar
	cd = base.B2i32(ar&255 == 14)
	ce = ed
	goto Z
aa:
	if cd == 0 {
		goto bP
	}
bQ:
	as = 0
	hf = m.G0
	cg = hf - 16
	if G == as {
		goto j
	}
	if G&3 != 0 {
		goto j
	}
	hg = *(*int32)(unsafe.Add(a, uint32(G)))
	if hg&31 != 20 {
		goto j
	}
	hh = *(*int32)(unsafe.Add(a, uint32(G+16)))
	at = hh
q:
	ek = at + 16
	el = *(*int32)(unsafe.Add(a, uint32(at+12)))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if hq&32 != 0 {
		goto bR
	}
	em = ek
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = em
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = el
	a4 = c + 144
	au = c + 112
	cl = el
	goto ab
bP:
	ee = G & 3
	if ee != 0 {
		T = G
		eC = ee
		eD = ce
		goto ai
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	he = base.B2i32(cf&31 != 20)
	if cf&31 != 20 {
		cu = G
		a8 = cf
		ex = he
		goto af
	}
	goto bQ
j:
	if 44799 < uint32(G) {
		goto bT
	}
	ef = 8
bU:
	a2 = int32(uint32(G) >> (uint(ef) % 32))
	if a2 == 0 {
		ck = as
		goto r
	}
	hi = *(*int32)(unsafe.Add(a, _consts[134]))
	if uint32(hi) <= uint32(a2) {
		ck = as
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = ch
	eg = ch + 20
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(ch+16))))
	if hj&1 == 0 {
		goto bV
	}
	ci = eg
bW:
	eh = int32(uint32(a2) >> 9)
	hl = *(*int32)(unsafe.Add(a, uint32(ci)))
	if uint32(hl) <= uint32(eh) {
		a3 = as
		goto s
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(hm+eh<<2)))
	if cj == 0 {
		a3 = as
		goto s
	}
	ei = cj + 20
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(cj+16))))
	if hn&1 == 0 {
		goto bX
	}
	ej = ei
bY:
	a3 = ej + a2&511<<3 + 8
s:
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = cg + 12
	if a3 == 0 {
		goto bZ
	}
	hp = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	ck = hp
r:
	at = ck
	goto q
bT:
	ef = 12
	goto bU
bV:
	hk = *(*int32)(unsafe.Add(a, uint32(eg)))
	ci = hk
	goto bW
bX:
	ho = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = ho
	goto bY
bZ:
	at = 0
	goto q
bR:
	hr = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = hr
	goto bS
ac:
	cm = 0
	ht = m.G1
	if ht == 2 {
		goto b0
	}
	Y = a4
	a5 = 128
	cn = 25200434
	a6 = au
	en = cm
	eo = cm
b1:
	hE = m.G1
	if hE == 2 {
		goto b2
	}
	ep = cm
b3:
	hL = m.G1
	if hL == 0 {
		goto b4
	}
	a7 = en
	B = eo
b5:
	hN = m.G1
	if hN == 0 {
		goto b6
	}
	cp = a5
	cq = a7
b7:
	hP = m.G1
	eu = 0
	if base.B2i32(hP == eu)|base.B2i32(ep == eu) != 0 {
		goto b8
	}
	cr = cq
b9:
	hS = m.G1
	if hS == 0 {
		goto ca
	}
cb:
	cs = cr
t:
	hV = m.G1
	if hV == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ew = 1
	h5 = m.G1
	if h5 == ew {
		k = H
		l = a4
		n = au
		o = cl
		p = h
		q = d
		r = f
		s = R
		t = i
		u = j
		v = ew
		goto a
	}
	ct = ev
	goto ad
b0:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 24
	hx = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(ad)))
	hz = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	Y = hy
	a5 = hz
	cn = hA
	a6 = hB
	en = hD
	eo = hC
	goto b1
cd:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = 0
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = Y
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = cq
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 24
	ev = 0
	goto u
b2:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	ep = hK
	goto b3
b4:
	hM = m.G0
	eq = hM - 32
	m.G0 = eq
	a7 = base.B2i32(Y == 0)
	B = eq
	goto b5
b6:
	if a7 == 0 {
		goto ce
	}
	es = a7
cf:
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Y
	hO = 520
	*(*uint16)(unsafe.Add(a, uint32(B)+12)) = uint16(hO)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 4462
	et = 0
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = et
	if Y != 0 {
		goto cg
	}
	co = et
ch:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = co
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = co
	cp = B + 4
	cq = es
	goto b7
ce:
	er = -1
	if a5 <= 0 {
		cs = er
		goto t
	}
	es = er
	goto cf
cg:
	co = a5 - 1
	goto ch
b8:
	m.StepsLeft = b - 1
	hQ = Fn9408(m, cp, cn, a6)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto cd
	}
	cr = hQ
	goto b9
ca:
	if Y == 0 {
		cs = cr
		goto t
	}
	hT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(hT))) = uint8(hU)
	goto cb
cc:
	m.G0 = B + 32
	ev = cs
	goto u
ae:
	L = ct
	N = au
	O = 0
	P = R
	goto d
ag:
	ey = 1
	ez = base.B2i32(a8&127007 == 16410)
	if a8&127007 == 16410 {
		L = cu
		N = ez
		O = ey
		P = R
		goto d
	}
	eA = ez
	eB = ey
	goto ah
aj:
	a9 = 1
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if cv == 0 {
		L = T
		N = cv
		O = a9
		P = R
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(T+4)))
	h9 = *(*int32)(unsafe.Add(a, uint32(av)))
	ba = (cv - h9) >> 2
	if ba < 0 {
		L = T
		N = ba
		O = a9
		P = av
		goto d
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(av+86))))
	if ia&128 == 0 {
		goto ci
	}
	ic = *(*int32)(unsafe.Add(a, uint32(av+80)))
	id = *(*int32)(unsafe.Add(a, uint32(ic+24)))
	aw = id
cj:
	eE = base.B2i32(uint32(aw) < uint32(ba))
	if uint32(aw) < uint32(ba) {
		L = T
		N = eE
		O = a9
		P = aw
		goto d
	}
	bb = eE
	bc = a9
	cw = aw
	goto ak
ci:
	ib = *(*int32)(unsafe.Add(a, uint32(av+88)))
	aw = ib & 8191
	goto cj
al:
	bd = 0
	ig = m.G1
	if ig == 2 {
		goto ck
	}
	ax = d
	eF = bd
	eG = bd
cl:
	io = m.G1
	if io == 2 {
		goto cm
	}
	cy = bd
cn:
	iv = m.G1
	if iv == 0 {
		goto co
	}
	be = eF
	cz = eG
cp:
	iy = m.G1
	if iy == 0 {
		goto cq
	}
	af = ax
	ag = be
	ay = cz
	eH = bd
cr:
	iC = m.G1
	if iC == 0 {
		goto cs
	}
	az = ag
	eJ = eH
ct:
	iF = m.G1
	if iF == 0 {
		goto cu
	}
	bg = af
cv:
	iG = m.G1
	eK = 0
	if base.B2i32(iG == eK)|base.B2i32(cy == eK) != 0 {
		goto cw
	}
	cA = az
cx:
	iJ = m.G1
	if iJ == 0 {
		aA = cA
		goto v
	}
	eL = bg
	cB = cA
cy:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(cy == 1) != 0 {
		goto cz
	}
	eN = cB
cA:
	aA = eN
v:
	iN = m.G1
	if iN == 0 {
		goto cB
	}
	eO = aA
cC:
	cC = eO
cD:
	iP = m.G1
	if iP == 0 {
		goto cE
	}
	eP = cC
cF:
	bh = eP
k:
	iR = m.G1
	if iR == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	i1 = m.G1
	if i1 == 1 {
		k = H
		l = T
		n = bb
		o = bc
		p = h
		q = d
		r = f
		s = cw
		t = i
		u = j
		v = 2
		goto a
	}
	Z = eT
	goto am
ck:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 12
	ik = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(cx)))
	im = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	in = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	ax = il
	eF = im
	eG = in
	goto cl
x:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = eS
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = eQ
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = eR
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = ay
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 12
	eT = 0
	goto w
cm:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	cy = iu
	goto cn
co:
	iw = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	be = 0
	cz = ix & 128
	goto cp
cq:
	if cz != 0 {
		bh = be
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	iz = base.B2i32(bf == 0)
	if bf == 0 {
		bh = be
		goto k
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	iB = *(*int32)(unsafe.Add(a, uint32(ax)))
	af = iB
	ag = iA
	ay = bf
	eH = iz
	goto cr
cs:
	if af != 0 {
		eI = *(*int32)(unsafe.Add(a, uint32(ag)))
		az = eI
		eJ = base.B2i32(eI == af)
		goto ct
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(ag+84))))
	if iD&31 == 0 {
		cC = ag
		goto cD
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ag+36)))
	aA = iE
	goto v
cu:
	if eJ != 0 {
		eL = af
		cB = az
		goto cy
	}
	bg = (af - az) >> 2
	goto cv
cw:
	m.StepsLeft = b - 1
	iH = Fn7170(m, ay, bg)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		eQ = bg
		eR = az
		eS = 0
		goto x
	}
	cA = iH
	goto cx
cz:
	m.StepsLeft = b - 1
	iL = Fn7168(m, ay, 0)
	a = m.M
	b = m.StepsLeft
	eM = 1
	iM = m.G1
	if iM == eM {
		eQ = eL
		eR = cB
		eS = eM
		goto x
	}
	eN = iL
	goto cA
cB:
	if aA != 0 {
		bh = aA
		goto k
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	eO = iO
	goto cC
cE:
	iQ = *(*int32)(unsafe.Add(a, uint32(cC+36)))
	eP = iQ
	goto cF
cG:
	eT = bh
	goto w
an:
	if Z == 0 {
		L = T
		N = bb
		O = bc
		P = Z
		goto d
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(i3+28)))
	eU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ah == 0 {
		goto y
	}
	if ah&3 != 0 {
		goto y
	}
	if eU&31 == 5 {
		bi = ah
		goto cH
	}
y:
	if eU&8192 != 0 {
		goto cI
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(ah+20)))
	eV = i4
cJ:
	i5 = *(*int32)(unsafe.Add(a, uint32(eV)))
	bi = i5
cH:
	eW = bi + 16
	eX = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+1)))
	if i6&32 != 0 {
		goto cK
	}
	eY = eW
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = eY
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = eX
	bj = c + 144
	aB = c + 128
	cE = eX
	goto ao
cI:
	eV = ah + 12
	goto cJ
cK:
	i7 = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = i7
	goto cL
ap:
	cF = 0
	i9 = m.G1
	if i9 == 2 {
		goto cM
	}
	aa = bj
	bk = 128
	cG = 25295018
	bl = aB
	eZ = cF
	e0 = cF
cN:
	jk = m.G1
	if jk == 2 {
		goto cO
	}
	e1 = cF
cP:
	jr = m.G1
	if jr == 0 {
		goto cQ
	}
	bm = eZ
	C = e0
cR:
	jt = m.G1
	if jt == 0 {
		goto cS
	}
	cI = bk
	cJ = bm
cT:
	jv = m.G1
	e6 = 0
	if base.B2i32(jv == e6)|base.B2i32(e1 == e6) != 0 {
		goto cU
	}
	cK = cJ
cV:
	jy = m.G1
	if jy == 0 {
		goto cW
	}
cX:
	cL = cK
z:
	jB = m.G1
	if jB == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	jL = m.G1
	if jL == 1 {
		k = H
		l = bj
		n = aB
		o = cE
		p = h
		q = d
		r = f
		s = Z
		t = i
		u = j
		v = 3
		goto a
	}
	cM = e7
	goto aq
cM:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 24
	jd = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = *(*int32)(unsafe.Add(a, uint32(ai)))
	jf = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	jh = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ji = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	aa = je
	bk = jf
	cG = jg
	bl = jh
	eZ = jj
	e0 = ji
	goto cN
cZ:
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = 0
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 4
	jH = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aa
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = cJ
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 24
	e7 = 0
	goto A
cO:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	e1 = jq
	goto cP
cQ:
	js = m.G0
	e2 = js - 32
	m.G0 = e2
	bm = base.B2i32(aa == 0)
	C = e2
	goto cR
cS:
	if bm == 0 {
		goto c0
	}
	e4 = bm
c1:
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aa
	ju = 520
	*(*uint16)(unsafe.Add(a, uint32(C)+12)) = uint16(ju)
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 4462
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = e5
	if aa != 0 {
		goto c2
	}
	cH = e5
c3:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = cH
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cH
	cI = C + 4
	cJ = e4
	goto cT
c0:
	e3 = -1
	if bk <= 0 {
		cL = e3
		goto z
	}
	e4 = e3
	goto c1
c2:
	cH = bk - 1
	goto c3
cU:
	m.StepsLeft = b - 1
	jw = Fn9408(m, cI, cG, bl)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		goto cZ
	}
	cK = jw
	goto cV
cW:
	if aa == 0 {
		cL = cK
		goto z
	}
	jz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	jA = 0
	*(*uint8)(unsafe.Add(a, uint32(jz))) = uint8(jA)
	goto cX
cY:
	m.G0 = C + 32
	e7 = cL
	goto A
ar:
	L = cM
	N = aB
	O = 0
	P = Z
	goto d
as:
	ak = base.B2i32(K == 0)
	al = 1
	goto at
au:
	if ak != 0 {
		aE = ak
		aF = K
		aG = al
		goto h
	}
	if K&3 != 0 {
		aE = ak
		aF = K
		aG = al
		goto h
	}
	jP = *(*int32)(unsafe.Add(a, uint32(K)))
	if jP&127007 != 24602 {
		aE = ak
		aF = K
		aG = al
		goto h
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(K+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(jQ+32)))
	bn = 0
	jR = m.G0
	cQ = jR - 16
	if 174 < uint32(cP) {
		goto c4
	}
	aD = cP
c5:
	if aD == 0 {
		am = bn
		goto f
	}
	jS = *(*int32)(unsafe.Add(a, _consts[134]))
	if uint32(jS) <= uint32(aD) {
		am = bn
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = cR
	e8 = cR + 20
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(cR+16))))
	if jT&1 == 0 {
		goto c6
	}
	cS = e8
c7:
	e9 = int32(uint32(aD) >> 9)
	jV = *(*int32)(unsafe.Add(a, uint32(cS)))
	if uint32(jV) <= uint32(e9) {
		bo = bn
		goto B
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cS+4)))
	cT = *(*int32)(unsafe.Add(a, uint32(jW+e9<<2)))
	if cT == 0 {
		bo = bn
		goto B
	}
	fa = cT + 20
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(cT+16))))
	if jX&1 == 0 {
		goto c8
	}
	fb = fa
c9:
	bo = fb + aD&511<<3 + 8
B:
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = cQ + 12
	cU = 0
	if bo == cU {
		am = cU
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	if cV == 0 {
		am = cU
		goto f
	}
	fc = cV + 16
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+1)))
	if jZ&32 == 0 {
		am = fc
		goto f
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(fc)))
	am = j0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = am
	bp = c + 144
	bq = c + 96
	goto av
c4:
	aD = int32(uint32(cP) >> 4)
	goto c5
c6:
	jU = *(*int32)(unsafe.Add(a, uint32(e8)))
	cS = jU
	goto c7
c8:
	jY = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = jY
	goto c9
aw:
	cW = 0
	j2 = m.G1
	if j2 == 2 {
		goto da
	}
	ab = bp
	br = 128
	cX = 25201080
	bs = bq
	fd = cW
	fe = cW
db:
	kd = m.G1
	if kd == 2 {
		goto dc
	}
	ff = cW
dd:
	kk = m.G1
	if kk == 0 {
		goto de
	}
	bt = fd
	D = fe
df:
	km = m.G1
	if km == 0 {
		goto dg
	}
	cZ = br
	fj = bt
dh:
	ko = m.G1
	fk = 0
	if base.B2i32(ko == fk)|base.B2i32(ff == fk) != 0 {
		goto di
	}
dj:
	kr = m.G1
	if kr == 0 {
		goto dk
	}
l:
	ku = m.G1
	if ku == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	kE = m.G1
	if kE == 1 {
		k = H
		l = bp
		n = bq
		o = al
		p = h
		q = d
		r = f
		s = aC
		t = i
		u = j
		v = 4
		goto a
	}
	goto ax
da:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 24
	j6 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(an)))
	j8 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(an)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(an)+16))
	kc = *(*int32)(unsafe.Add(a, uint32(an)+20))
	ab = j7
	br = j8
	cX = j9
	bs = ka
	fd = kc
	fe = kb
	goto db
dm:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = 0
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 4
	kA = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ab
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = fj
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 24
	goto C
dc:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 4
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	ff = kj
	goto dd
de:
	kl = m.G0
	fg = kl - 32
	m.G0 = fg
	bt = base.B2i32(ab == 0)
	D = fg
	goto df
dg:
	if bt == 0 {
		goto dn
	}
	fh = bt
do:
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ab
	kn = 520
	*(*uint16)(unsafe.Add(a, uint32(D)+12)) = uint16(kn)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 4462
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = fi
	if ab != 0 {
		goto dp
	}
	cY = fi
dq:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = cY
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cY
	cZ = D + 4
	fj = fh
	goto dh
dn:
	if br <= 0 {
		goto l
	}
	fh = -1
	goto do
dp:
	cY = br - 1
	goto dq
di:
	m.StepsLeft = b - 1
	kp = Fn9408(m, cZ, cX, bs)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		goto dm
	}
	goto dj
dk:
	if ab == 0 {
		goto l
	}
	ks = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kt = 0
	*(*uint8)(unsafe.Add(a, uint32(ks))) = uint8(kt)
	goto l
dl:
	m.G0 = D + 32
	goto C
ay:
	fl = al
	goto az
aB:
	kI = *(*int32)(unsafe.Add(a, uint32(H)))
	kJ = *(*int32)(unsafe.Add(a, uint32(H+4)))
	kK = base.I32_div_s(kI+kJ<<2-d, int32(28))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kK
	bu = c + 80
	goto aC
aD:
	fm = 0
	kM = m.G1
	if kM == 2 {
		goto dr
	}
	c0 = x
	c1 = 25378728
	aH = bu
	fn = fm
ds:
	kV = m.G1
	if kV == 2 {
		goto dt
	}
	fo = fm
du:
	k2 = m.G1
	if k2 == 0 {
		goto dv
	}
	c3 = fn
dw:
	k4 = m.G1
	fp = 0
	if base.B2i32(k4 == fp)|base.B2i32(fo == fp) != 0 {
		goto dx
	}
	fq = aH
dy:
	k7 = m.G1
	if k7 == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	lh = m.G1
	if lh == 1 {
		k = bu
		l = L
		n = N
		o = O
		p = h
		q = d
		r = f
		s = P
		t = i
		u = j
		v = 5
		goto a
	}
	bx = fr
	goto aE
dr:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 16
	kQ = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kR = *(*int32)(unsafe.Add(a, uint32(bv)))
	kS = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	kT = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	kU = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	c0 = kR
	c1 = kS
	aH = kT
	fn = kU
	goto ds
dA:
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = 0
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 4
	ld = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = c0
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = c3
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg + 16
	fr = 0
	goto D
dt:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	fo = k1
	goto du
dv:
	k3 = m.G0
	c2 = k3 - 16
	m.G0 = c2
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = aH
	c3 = c2
	goto dw
dx:
	m.StepsLeft = b - 1
	k5 = Fn12443(m, c0, c1, aH)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		goto dA
	}
	fq = k5
	goto dy
dz:
	m.G0 = c3 + 16
	fr = fq
	goto D
aF:
	lj = base.B2i32(0 <= bx)
	if 0 <= bx {
		fy = lj
		U = L
		V = N
		Q = O
		W = P
		goto aK
	}
	goto c
aG:
	c9 = 0
	ll = m.G1
	if ll == 2 {
		goto dB
	}
	da = x
	db = 25384658
	aI = c9
	fs = c9
dC:
	lu = m.G1
	if lu == 2 {
		goto dD
	}
	ft = c9
dE:
	lB = m.G1
	if lB == 0 {
		goto dF
	}
	dd = fs
dG:
	lD = m.G1
	fu = 0
	if base.B2i32(lD == fu)|base.B2i32(ft == fu) != 0 {
		goto dH
	}
	fv = aI
dI:
	lG = m.G1
	if lG == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lQ = m.G1
	if lQ == 1 {
		k = c4
		l = c5
		n = c6
		o = c7
		p = h
		q = d
		r = f
		s = c8
		t = i
		u = j
		v = 6
		goto a
	}
	bA = fw
	goto aH
dB:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 16
	lp = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(lp)))
	lq = *(*int32)(unsafe.Add(a, uint32(by)))
	lr = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(by)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(by)+12))
	da = lq
	db = lr
	aI = ls
	fs = lt
	goto dC
dK:
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = 0
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 4
	lM = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = da
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = dd
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 16
	fw = 0
	goto E
dD:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 4
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	ft = lA
	goto dE
dF:
	lC = m.G0
	dc = lC - 16
	m.G0 = dc
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = aI
	dd = dc
	goto dG
dH:
	m.StepsLeft = b - 1
	lE = Fn12443(m, da, db, aI)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		goto dK
	}
	fv = lE
	goto dI
dJ:
	m.G0 = dd + 16
	fw = fv
	goto E
aI:
	lS = base.B2i32(bA < 0)
	if bA < 0 {
		goto c
	}
	fx = lS
	goto aJ
aL:
	lU = base.I32_rem_s(i, int32(10000))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = lU
	bB = c - -64
	goto aM
aN:
	fz = 0
	lW = m.G1
	if lW == 2 {
		goto dL
	}
	de = x
	df = j
	aJ = bB
	fA = fz
dM:
	l9 = m.G1
	if l9 == 2 {
		goto dN
	}
	fB = fz
dO:
	mg = m.G1
	if mg == 0 {
		goto dP
	}
	dh = fA
dQ:
	mi = m.G1
	fC = 0
	if base.B2i32(mi == fC)|base.B2i32(fB == fC) != 0 {
		goto dR
	}
	fD = aJ
dS:
	ml = m.G1
	if ml == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	mv = m.G1
	if mv == 1 {
		k = bB
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 7
		goto a
	}
	di = fE
	goto aO
dL:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 16
	l4 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	l6 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	l8 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	de = l5
	df = l6
	aJ = l7
	fA = l8
	goto dM
dU:
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = 0
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 4
	mr = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = de
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = dh
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 16
	fE = 0
	goto F
dN:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 4
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	fB = mf
	goto dO
dP:
	mh = m.G0
	dg = mh - 16
	m.G0 = dg
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = aJ
	dh = dg
	goto dQ
dR:
	m.StepsLeft = b - 1
	mj = Fn12443(m, de, df, aJ)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		goto dU
	}
	fD = mj
	goto dS
dT:
	m.G0 = dh + 16
	fE = fD
	goto F
aP:
	if di < 0 {
		goto c
	}
	mx = *(*int32)(unsafe.Add(a, uint32(F)))
	if mx&2 != 0 {
		goto dV
	}
	fF = 25237019
dW:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fF
	bE = c + 48
	goto aQ
dV:
	fF = 25170396
	goto dW
aR:
	fG = 0
	mz = m.G1
	if mz == 2 {
		goto dX
	}
	dj = x
	dk = 25378149
	aK = bE
	fH = fG
dY:
	mI = m.G1
	if mI == 2 {
		goto dZ
	}
	fI = fG
d0:
	mP = m.G1
	if mP == 0 {
		goto d1
	}
	dm = fH
d2:
	mR = m.G1
	fJ = 0
	if base.B2i32(mR == fJ)|base.B2i32(fI == fJ) != 0 {
		goto d3
	}
	fK = aK
d4:
	mU = m.G1
	if mU == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m4 = m.G1
	if m4 == 1 {
		k = bE
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 8
		goto a
	}
	dn = fL
	goto aS
dX:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 16
	mD = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(mD)))
	mE = *(*int32)(unsafe.Add(a, uint32(bF)))
	mF = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	mG = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	mH = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	dj = mE
	dk = mF
	aK = mG
	fH = mH
	goto dY
d6:
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = 0
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 4
	m0 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = dj
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = dm
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 16
	fL = 0
	goto G
dZ:
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL - 4
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	fI = mO
	goto d0
d1:
	mQ = m.G0
	dl = mQ - 16
	m.G0 = dl
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = aK
	dm = dl
	goto d2
d3:
	m.StepsLeft = b - 1
	mS = Fn12443(m, dj, dk, aK)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		goto d6
	}
	fK = mS
	goto d4
d5:
	m.G0 = dm + 16
	fL = fK
	goto G
aT:
	if dn < 0 {
		goto c
	}
	bH = base.B2i32(f == 0)
	goto aU
aV:
	if bH != 0 {
		ds = bH
		goto a0
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	m8 = base.I32_rem_s(m7, int32(10000))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = m8
	bI = c + 32
	goto aW
aX:
	fM = 0
	na = m.G1
	if na == 2 {
		goto d7
	}
	do = x
	dp = 25378777
	aL = bI
	fN = fM
d8:
	nj = m.G1
	if nj == 2 {
		goto d9
	}
	fO = fM
ea:
	nq = m.G1
	if nq == 0 {
		goto eb
	}
	dr = fN
ec:
	ns = m.G1
	fP = 0
	if base.B2i32(ns == fP)|base.B2i32(fO == fP) != 0 {
		goto ed
	}
	fQ = aL
ee:
	nv = m.G1
	if nv == 0 {
		goto ef
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	nF = m.G1
	if nF == 1 {
		k = bI
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 9
		goto a
	}
	bL = fR
	goto aY
d7:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 16
	ne = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ng = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	nh = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	ni = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	do = nf
	dp = ng
	aL = nh
	fN = ni
	goto d8
eg:
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = 0
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 4
	nB = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = do
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = dr
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 16
	fR = 0
	goto H
d9:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 4
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	fO = np
	goto ea
eb:
	nr = m.G0
	dq = nr - 16
	m.G0 = dq
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = aL
	dr = dq
	goto ec
ed:
	m.StepsLeft = b - 1
	nt = Fn12443(m, do, dp, aL)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		goto eg
	}
	fQ = nt
	goto ee
ef:
	m.G0 = dr + 16
	fR = fQ
	goto H
aZ:
	nH = base.B2i32(0 <= bL)
	if 0 <= bL {
		fY = nH
		goto a5
	}
	goto c
a1:
	dt = 0
	nJ = m.G1
	if nJ == 2 {
		goto eh
	}
	du = x
	dv = 25384666
	aM = dt
	fS = dt
ei:
	nS = m.G1
	if nS == 2 {
		goto ej
	}
	fT = dt
ek:
	nZ = m.G1
	if nZ == 0 {
		goto el
	}
	dx = fS
em:
	n1 = m.G1
	fU = 0
	if base.B2i32(n1 == fU)|base.B2i32(fT == fU) != 0 {
		goto en
	}
	fV = aM
eo:
	n4 = m.G1
	if n4 == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	oe = m.G1
	if oe == 1 {
		k = ds
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 10
		goto a
	}
	bO = fW
	goto a2
eh:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 16
	nN = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = *(*int32)(unsafe.Add(a, uint32(bM)))
	nP = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	du = nO
	dv = nP
	aM = nQ
	fS = nR
	goto ei
eq:
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = 0
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 4
	oa = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = du
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dx
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 16
	fW = 0
	goto I
ej:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 4
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	fT = nY
	goto ek
el:
	n0 = m.G0
	dw = n0 - 16
	m.G0 = dw
	*(*int32)(unsafe.Add(a, uint32(dw)+12)) = aM
	dx = dw
	goto em
en:
	m.StepsLeft = b - 1
	n2 = Fn12443(m, du, dv, aM)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		goto eq
	}
	fV = n2
	goto eo
ep:
	m.G0 = dx + 16
	fW = fV
	goto I
a3:
	og = base.B2i32(bO < 0)
	if bO < 0 {
		goto c
	}
	fX = og
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	bP = c + 16
	goto a7
a8:
	fZ = 0
	oj = m.G1
	if oj == 2 {
		goto er
	}
	dy = x
	dz = 25200401
	aN = bP
	f0 = fZ
es:
	os = m.G1
	if os == 2 {
		goto et
	}
	f1 = fZ
eu:
	oz = m.G1
	if oz == 0 {
		goto ev
	}
	dB = f0
ew:
	oB = m.G1
	f2 = 0
	if base.B2i32(oB == f2)|base.B2i32(f1 == f2) != 0 {
		goto ex
	}
	f3 = aN
ey:
	oE = m.G1
	if oE == 0 {
		goto ez
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	oO = m.G1
	if oO == 1 {
		k = bP
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 11
		goto a
	}
	bS = f4
	goto a9
er:
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om - 16
	on = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(on)))
	oo = *(*int32)(unsafe.Add(a, uint32(bQ)))
	op = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	oq = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	or = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	dy = oo
	dz = op
	aN = oq
	f0 = or
	goto es
eA:
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = 0
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + 4
	oK = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = dy
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = dB
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 16
	f4 = 0
	goto J
et:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 4
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	f1 = oy
	goto eu
ev:
	oA = m.G0
	dA = oA - 16
	m.G0 = dA
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = aN
	dB = dA
	goto ew
ex:
	m.StepsLeft = b - 1
	oC = Fn12443(m, dy, dz, aN)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		goto eA
	}
	f3 = oC
	goto ey
ez:
	m.G0 = dB + 16
	f4 = f3
	goto J
ba:
	oQ = base.B2i32(bS < 0)
	if bS < 0 {
		goto c
	}
	dC = oQ
	goto bb
bc:
	if Q != 0 {
		gd = dC
		goto bi
	}
	f5 = c + 144
	*(*int32)(unsafe.Add(a, uint32(c))) = f5
	dD = f5
	goto bd
be:
	f6 = 0
	oT = m.G1
	if oT == 2 {
		goto eB
	}
	dE = x
	dF = 25208759
	aO = c
	f7 = f6
eC:
	o2 = m.G1
	if o2 == 2 {
		goto eD
	}
	f8 = f6
eE:
	o9 = m.G1
	if o9 == 0 {
		goto eF
	}
	dH = f7
eG:
	pb = m.G1
	f9 = 0
	if base.B2i32(pb == f9)|base.B2i32(f8 == f9) != 0 {
		goto eH
	}
	ga = aO
eI:
	pe = m.G1
	if pe == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	po = m.G1
	if po == 1 {
		k = dD
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 12
		goto a
	}
	bV = gb
	goto bf
eB:
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW - 16
	oX = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(oX)))
	oY = *(*int32)(unsafe.Add(a, uint32(bT)))
	oZ = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	o1 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	dE = oY
	dF = oZ
	aO = o0
	f7 = o1
	goto eC
eK:
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = 0
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 4
	pk = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dE
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = dH
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn + 16
	gb = 0
	goto K
eD:
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 - 4
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	f8 = o8
	goto eE
eF:
	pa = m.G0
	dG = pa - 16
	m.G0 = dG
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = aO
	dH = dG
	goto eG
eH:
	m.StepsLeft = b - 1
	pc = Fn12443(m, dE, dF, aO)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		goto eK
	}
	ga = pc
	goto eI
eJ:
	m.G0 = dH + 16
	gb = ga
	goto K
bg:
	pq = base.B2i32(bV < 0)
	if bV < 0 {
		goto c
	}
	gc = pq
	goto bh
bj:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aP = base.B2i32(ps&32 == 0)
	goto bk
bl:
	ge = pt
	goto bm
bn:
	pu = m.G1
	if base.B2i32(pu == 0)|base.B2i32(g == 13) != 0 {
		goto eL
	}
	dN = aP
eM:
	p1 = m.G1
	gk = 0
	if base.B2i32(p1 == gk)&base.B2i32(dN < gk) != 0 {
		goto c
	}
	gl = dN
	goto bo
eL:
	dI = 0
	pv = m.G1
	if pv == 2 {
		goto eN
	}
	dJ = x
	dK = 25303639
	aQ = dI
	gf = dI
eO:
	pE = m.G1
	if pE == 2 {
		goto eP
	}
	gg = dI
eQ:
	pL = m.G1
	if pL == 0 {
		goto eR
	}
	dM = gf
eS:
	pN = m.G1
	gh = 0
	if base.B2i32(pN == gh)|base.B2i32(gg == gh) != 0 {
		goto eT
	}
	gi = aQ
eU:
	pQ = m.G1
	if pQ == 0 {
		goto eV
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	p0 = m.G1
	if p0 == 1 {
		k = aP
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 13
		goto a
	}
	dN = gj
	goto eM
eN:
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py - 16
	pz = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(pz)))
	pA = *(*int32)(unsafe.Add(a, uint32(bW)))
	pB = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	pC = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	pD = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	dJ = pA
	dK = pB
	aQ = pC
	gf = pD
	goto eO
eW:
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = 0
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV + 4
	pW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = dJ
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = dM
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 16
	gj = 0
	goto L
eP:
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH - 4
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	gg = pK
	goto eQ
eR:
	pM = m.G0
	dL = pM - 16
	m.G0 = dL
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = aQ
	dM = dL
	goto eS
eT:
	m.StepsLeft = b - 1
	pO = Fn12443(m, dJ, dK, aQ)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		goto eW
	}
	gi = pO
	goto eU
eV:
	m.G0 = dM + 16
	gj = gi
	goto L
bp:
	gm = 0
	p3 = m.G1
	if p3 == 2 {
		goto eX
	}
	bY = 10
	ac = x
	gn = gm
eY:
	qb = m.G1
	if qb == 2 {
		goto eZ
	}
	gp = gm
e0:
	qi = m.G1
	if qi == 0 {
		goto e1
	}
	dQ = gn
e2:
	ql = m.G1
	gr = 0
	if base.B2i32(ql == gr)|base.B2i32(gp == gr) != 0 {
		goto e3
	}
e4:
	qo = m.G1
	if qo == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	qy = m.G1
	if qy == 1 {
		k = gl
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 14
		goto a
	}
	goto c
eX:
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 - 12
	p7 = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(p7)))
	p8 = *(*int32)(unsafe.Add(a, uint32(dO)))
	p9 = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	qa = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	bY = p8
	ac = qa
	gn = p9
	goto eY
e5:
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = 0
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt + 4
	qu = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bY
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = dQ
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx + 12
	goto m
eZ:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 4
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	gp = qh
	goto e0
e1:
	gq = bY & 255
	qj = *(*int32)(unsafe.Add(a, uint32(ac)+64))
	if gq == qj {
		goto e6
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	qk = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if dP != qk {
		*(*int32)(unsafe.Add(a, uint32(ac)+20)) = dP + 1
		*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(bY)
		goto m
	}
e6:
	dQ = gq
	goto e2
e3:
	m.StepsLeft = b - 1
	qm = Fn12678(m, ac, dQ)
	a = m.M
	b = m.StepsLeft
	qn = m.G1
	if qn == 1 {
		goto e5
	}
	goto e4
bq:
	m.G0 = c + 288
	goto br
}
func Fn11695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var X, be, bf, bg, bh, bi, t, bj, bk, bl, u, b, v, bm, bn, bo int32
	var bp, bq, br, bs, w, bt, bu, k, bv, bw, Y, bx, by, x, bz, bA int32
	var y, bB, bC, Z, bD, z, bE, bF, bG, bH, bI, aa, ab, l, bJ, ac int32
	var bK, bL, ad, bM, ae, bN, af, ag, bO, ah, bP, ai, bQ, A, n, o int32
	var bR, B, aj, bS, C, ak, al, D, bT, bU, E, am, g, bV, bW, bX int32
	var bY, bZ, an, b0, b1, b2, b3, ao, b4, b5, b6, b7, ap, h, F, aq int32
	var G, b8, b9, H, ar, as, at, p, ca, cb, cc, cd, ce, cf, cg, au int32
	var av, ch, aw, ci, ax, cj, ay, ck, az, cl, aA, cm, aB, I, cn, co int32
	var aC, cp, aD, q, aE, cq, cr, cs, aF, ct, aG, cu, aH, cv, aI, J int32
	var cw, cx, aJ, r, cy, cz, aK, cA, aL, cB, K, aM, f, cC, L, cD int32
	var aN, aO, aP, N, cE, aQ, O, aR, s, aS, aT, cF, cG, cH, P, aU int32
	var Q, cI, aV, aW, cJ, cK, cL, cM, cN, cO, cP, aX, cQ, cR, cS, cT int32
	var cU, cV, cW, aY, cX, cY, i, R, cZ, aZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, a0, c8, c9, da, db, dc, dd, de, S, df, a1, dg, dh, di int32
	var dj, dk, dl, dm, a2, dn, do, dp, dq, dr, ds, dt, a3, du, dv, j int32
	var T, dw, a4, dx, dy, dz, dA, dB, dC, dD, dE, a5, dF, dG, dH, dI int32
	var dJ, a6, dK, dL, U, V, dM, a7, a8, dN, a9, dO, ba, dP, c, dQ int32
	var bb, e, dR, bc, bd, dS, dT, dU, dV, dW, dX, W, dY, dZ, d0 int32
	_, _ = c0, dx
	X = 0
	be = m.G1
	if be == 2 {
		goto t
	}
	u = l0
	b = l1
	v = X
u:
	bm = m.G1
	if bm == 2 {
		goto v
	}
	w = X
w:
	bt = m.G1
	if bt == 0 {
		goto x
	}
	k = u
y:
	bv = m.G1
	if bv == 0 {
		goto z
	}
	Q = k
A:
	cI = m.G1
	aV = 0
	if base.B2i32(cI == aV)|base.B2i32(w == aV) != 0 {
		goto B
	}
C:
	de = m.G1
	if de == 0 {
		goto D
	}
	S = Q
E:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(w == 1) != 0 {
		goto F
	}
G:
	dL = m.G1
	if dL == 0 {
		goto H
	}
	U = S
	V = v
j:
	dM = m.G1
	if dM == 0 {
		goto I
	}
	c = U
a:
	dQ = m.G1
	if dQ != 0 {
		goto J
	}
	bb = 0
K:
	e = bb
b:
	dR = m.G1
	if dR == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 12
	bi = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = bj
	b = bk
	v = bl
	goto u
k:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bd
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bc
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = v
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 12
	m.StepsLeft = d
	return 0
v:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	w = bs
	goto w
x:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	k = bu
	goto y
z:
	switch k {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto S
	case 7:
		goto T
	case 8:
		goto U
	case 9:
		goto V
	case 10:
		goto W
	case 11:
		goto X
	case 12:
		goto Y
	default:
		S = k
		goto E
	}
Z:
	Q = bw
	goto A
Y:
	K = 1
	if l2 <= 0 {
		c = K
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = base.I32_extend8_s(aM)
	if 0 <= f {
		e = K
		goto b
	}
	if aM&127 == 0 {
		e = K
		goto b
	}
	cC = base.B2i32(l2 == 1)
	if l2 == 1 {
		c = cC
		goto a
	}
	L = f + 95
	if uint32(L&255) <= 8 {
		goto aa
	}
	if uint32((f+80)&255) <= 71 {
		goto ab
	}
	if uint32((f+127)&255) <= 31 {
		goto ac
	}
	N = f + 86
	if 84 < uint32(N&255) {
		s = N
		goto e
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	aQ = N
	O = cE
ad:
	aR = 2
	if base.I32_extend8_s(O) < -95 {
		e = aR
		goto b
	}
	if uint32((O+-64)&255) < 63 {
		e = aR
		goto b
	}
	s = aQ
e:
	if f&-2 == -88 {
		goto ae
	}
af:
	if 5 < uint32(s&255) {
		goto l
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if 94 <= uint32((cF+95)&255) {
		goto l
	}
	m.StepsLeft = d
	return 2
X:
	aI = 1
	if l2 <= 0 {
		c = aI
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= J {
		e = aI
		goto b
	}
	cw = base.B2i32(l2 == 1)
	if l2 == 1 {
		c = cw
		goto a
	}
	cx = base.B2i32(uint32((J+1)&255) < 130)
	if uint32((J+1)&255) < 130 {
		c = cx
		goto a
	}
	aJ = 2
	r = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if r < -1 {
		e = aJ
		goto b
	}
	if uint32((r+-64)&255) < 63 {
		e = aJ
		goto b
	}
	cy = base.B2i32(uint32(l2) < 4)
	if uint32(l2) < 4 {
		c = cy
		goto a
	}
	cz = base.B2i32(uint32((r-58)&255) < 246)
	if uint32((r-58)&255) < 246 {
		c = cz
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	cA = base.B2i32(125 < uint32((aK+127)&255))
	if 125 < uint32((aK+127)&255) {
		c = cA
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	cB = base.B2i32(10 <= uint32((aL-48)&255))
	if 10 <= uint32((aL-48)&255) {
		c = cB
		goto a
	}
	m.StepsLeft = d
	return 4
W:
	aD = 1
	if l2 <= 0 {
		c = aD
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= q {
		e = aD
		goto b
	}
	if l2 == 1 {
		goto m
	}
	if 93 < uint32((q+95)&255) {
		goto m
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	cq = base.B2i32(94 <= uint32((aE+95)&255))
	if 94 <= uint32((aE+95)&255) {
		c = cq
		goto a
	}
	m.StepsLeft = d
	return 2
V:
	aB = 1
	if l2 <= 0 {
		c = aB
		goto a
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= I {
		e = aB
		goto b
	}
	cn = base.B2i32(l2 == 1)
	if l2 == 1 {
		c = cn
		goto a
	}
	co = base.B2i32(93 < uint32((I+95)&255))
	if 93 < uint32((I+95)&255) {
		c = co
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	cp = base.B2i32(94 <= uint32((aC+95)&255))
	if 94 <= uint32((aC+95)&255) {
		c = cp
		goto a
	}
	m.StepsLeft = d
	return 2
U:
	as = 1
	if l2 <= 0 {
		c = as
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	p = base.I32_extend8_s(at)
	if 0 <= p {
		e = as
		goto b
	}
	if l2 == 1 {
		goto f
	}
	if 14 < uint32((p+127)&255) {
		goto f
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32(ca) <= 159 {
		goto f
	}
	m.StepsLeft = d
	return 2
T:
	F = 1
	if l2 <= 0 {
		c = F
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	G = base.I32_extend8_s(aq)
	if 0 <= G {
		e = F
		goto b
	}
	if aq&127 == 0 {
		e = F
		goto b
	}
	b8 = base.B2i32(l2 == 1)
	if l2 == 1 {
		c = b8
		goto a
	}
	b9 = base.B2i32(125 < uint32((G+127)&255))
	if 125 < uint32((G+127)&255) {
		c = b9
		goto a
	}
	H = 2
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32((ar+127)&255) < 126 {
		e = H
		goto b
	}
	if 26 <= uint32((ar&-33-65)&255) {
		c = H
		goto a
	}
	e = H
	goto b
S:
	if l2 <= 0 {
		goto c
	}
	g = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= g {
		ap = 1
		goto n
	}
	if l2 == 1 {
		goto g
	}
	if 29 < uint32((g+62)&255) {
		goto g
	}
	bV = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -64 <= bV {
		goto g
	}
	h = 2
d:
	m.StepsLeft = d
	return h
R:
	al = 1
	if l2 <= 0 {
		c = al
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= D {
		e = al
		goto b
	}
	bT = base.B2i32(l2 == 1)
	if l2 == 1 {
		c = bT
		goto a
	}
	bU = base.B2i32(uint32((D+1)&255) < 162)
	if uint32((D+1)&255) < 162 {
		c = bU
		goto a
	}
	E = 2
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32((am+-64)&255) < 63 {
		e = E
		goto b
	}
	if 94 <= uint32((am+95)&255) {
		c = E
		goto a
	}
	e = E
	goto b
Q:
	A = 1
	if l2 <= 0 {
		c = A
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	o = base.I32_extend8_s(n)
	if 0 <= o {
		e = A
		goto b
	}
	if uint32((n+95)&255) < 63 {
		e = A
		goto b
	}
	bR = base.B2i32(l2 == 1)
	if l2 == 1 {
		c = bR
		goto a
	}
	if uint32((o+127)&255) <= 30 {
		goto ag
	}
	bS = base.B2i32(28 < uint32((o+32)&255))
	if 28 < uint32((o+32)&255) {
		U = bS
		V = n
		goto j
	}
	C = 2
	ak = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if ak < -3 {
		e = C
		goto b
	}
	if 63 <= uint32((ak+-64)&255) {
		c = C
		goto a
	}
	e = C
	goto b
P:
	aa = 1
	if l2 <= 0 {
		c = aa
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = base.I32_extend8_s(ab)
	if 0 <= l {
		e = aa
		goto b
	}
	bJ = base.B2i32(l2 == 1)
	if l2 == 1 {
		goto o
	}
	if l != -114 {
		goto o
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bK = base.B2i32(94 <= uint32((ac+95)&255))
	if 94 <= uint32((ac+95)&255) {
		c = bK
		goto a
	}
	m.StepsLeft = d
	return 2
M:
	m.StepsLeft = d
	return base.B2i32(0 < l2)
N:
	bH = base.B2i32(l2 <= 0)
	if l2 <= 0 {
		c = bH
		goto a
	}
	bI = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	m.StepsLeft = d
	return base.B2i32(0 <= bI)
O:
	bw = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto Z
	}
	Y = 0
	if l2 == Y {
		e = Y
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[136]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[137]))))
	if x == 0 {
		goto ah
	}
	if l2 == 1 {
		c = x
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[136]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(bA+x<<4)+uint32(_consts[137]))))
	if y == 0 {
		goto ai
	}
	if l2 == 2 {
		c = y
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[136]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(bC+y<<4)+uint32(_consts[137]))))
	if Z == 0 {
		goto aj
	}
	bD = base.B2i32(l2 == 3)
	if l2 == 3 {
		c = bD
		goto a
	}
	z = 4
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[136]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+Z<<(uint(z)%32))+uint32(_consts[137]))))
	if bG != 0 {
		c = z
		goto a
	}
	e = z
	goto b
ah:
	m.StepsLeft = d
	return 1
ai:
	m.StepsLeft = d
	return 2
aj:
	m.StepsLeft = d
	return 3
o:
	if l2 == 1 {
		c = bJ
		goto a
	}
	if uint32((l+95)&255) <= 93 {
		goto ak
	}
	if uint32(l2) < 3 {
		goto h
	}
	if l != -113 {
		goto h
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bM = base.B2i32(93 < uint32((ad+95)&255))
	if 93 < uint32((ad+95)&255) {
		c = bM
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	bN = base.B2i32(94 <= uint32((ae+95)&255))
	if 94 <= uint32((ae+95)&255) {
		c = bN
		goto a
	}
	m.StepsLeft = d
	return 3
h:
	af = ab - 163
	switch af {
	case 0:
		goto al
	default:
		c = af
		goto a
	case 3:
		goto am
	case 4:
		goto an
	}
ak:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if 94 <= uint32((bL+95)&255) {
		goto h
	}
	m.StepsLeft = d
	return 2
an:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bQ = base.B2i32(33 <= uint32((ai+95)&255))
	if 33 <= uint32((ai+95)&255) {
		c = bQ
		goto a
	}
	m.StepsLeft = d
	return 2
am:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bP = base.B2i32(24 <= uint32((ah+95)&255))
	if 24 <= uint32((ah+95)&255) {
		c = bP
		goto a
	}
	m.StepsLeft = d
	return 2
al:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bO = base.B2i32(26 <= uint32((ag+63)&255))
	if 26 <= uint32((ag+63)&255) {
		c = bO
		goto a
	}
	m.StepsLeft = d
	return 2
ag:
	B = 2
	aj = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if aj < -3 {
		e = B
		goto b
	}
	if uint32((aj+-64)&255) < 63 {
		e = B
		goto b
	}
	U = B
	V = n
	goto j
n:
	h = ap
	goto d
c:
	ap = 0
	goto n
g:
	if uint32(l2) < 3 {
		goto c
	}
	if g == -32 {
		goto ao
	}
	if uint32((g+31)&255) <= 11 {
		goto ap
	}
	if g != -19 {
		goto i
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -97 < an {
		goto p
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= b0 {
		goto p
	}
	h = 3
	goto d
ao:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if bW&224 != 160 {
		goto c
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= bX {
		goto c
	}
	h = 3
	goto d
q:
	if ao&240 != 160 {
		goto c
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -65 < b4 {
		goto c
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if b5 != 237 {
		goto c
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if b6&240 != 176 {
		goto c
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	if -64 <= b7 {
		goto c
	}
	h = 6
	goto d
p:
	if uint32(l2) < 6 {
		goto c
	}
	ao = an
	goto q
i:
	if g&-2 == -18 {
		goto aq
	}
	if uint32(l2) < 6 {
		goto c
	}
	if g != -19 {
		goto c
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	ao = b3
	goto q
ap:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < bY {
		goto i
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= bZ {
		goto i
	}
	h = 3
	goto d
aq:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < b1 {
		goto c
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= b2 {
		goto c
	}
	h = 3
	goto d
f:
	cb = base.B2i32(uint32(l2) < 3)
	if uint32(l2) < 3 {
		c = cb
		goto a
	}
	if 9 < uint32((p+112)&255) {
		goto r
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32(cc) < 160 {
		goto r
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if !(uint32(cd) <= 159) {
		m.StepsLeft = d
		return 3
	}
r:
	if p&-2 != -102 {
		goto s
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if ce&240 != 224 {
		goto s
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if !(uint32(cf) <= 159) {
		m.StepsLeft = d
		return 3
	}
s:
	cg = base.B2i32(l2 == 3)
	if l2 == 3 {
		c = cg
		goto a
	}
	au = at - 156
	switch au {
	case 0:
		goto ar
	case 1:
	default:
		c = au
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	ck = base.B2i32(9 < uint32((ay+11)&255))
	if 9 < uint32((ay+11)&255) {
		c = ck
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	cl = base.B2i32(uint32(az) < 160)
	if uint32(az) < 160 {
		c = cl
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	cm = base.B2i32(uint32(aA) <= 159)
	if uint32(aA) <= 159 {
		c = cm
		goto a
	}
	m.StepsLeft = d
	return 4
ar:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	ch = base.B2i32(4 < uint32((av+16)&255))
	if 4 < uint32((av+16)&255) {
		c = ch
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	ci = base.B2i32(uint32(aw) < 160)
	if uint32(aw) < 160 {
		c = ci
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	cj = base.B2i32(uint32(ax) <= 159)
	if uint32(ax) <= 159 {
		c = cj
		goto a
	}
	m.StepsLeft = d
	return 4
m:
	cr = base.B2i32(uint32(l2) < 4)
	if uint32(l2) < 4 {
		c = cr
		goto a
	}
	cs = base.B2i32(q != -114)
	if q != -114 {
		c = cs
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	ct = base.B2i32(15 < uint32((aF+95)&255))
	if 15 < uint32((aF+95)&255) {
		c = ct
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	cu = base.B2i32(93 < uint32((aG+95)&255))
	if 93 < uint32((aG+95)&255) {
		c = cu
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	cv = base.B2i32(94 <= uint32((aH+95)&255))
	if 94 <= uint32((aH+95)&255) {
		c = cv
		goto a
	}
	m.StepsLeft = d
	return 4
aa:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if !(uint32((cD+95)&255) < 94) {
		s = f + 86
		goto e
	}
	m.StepsLeft = d
	return 2
ab:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if !(uint32((aN+95)&255) < 94) {
		aQ = f + 86
		O = aN
		goto ad
	}
	m.StepsLeft = d
	return 2
ac:
	aO = 2
	aP = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if aP < -1 {
		e = aO
		goto b
	}
	if uint32((aP+-64)&255) < 63 {
		e = aO
		goto b
	}
	s = f + 86
	goto e
ae:
	aS = 2
	aT = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if aT < -95 {
		e = aS
		goto b
	}
	if uint32((aT+-64)&255) < 63 {
		e = aS
		goto b
	}
	goto af
l:
	if 6 < uint32((f+8)&255) {
		goto as
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if !(94 <= uint32((cG+95)&255)) {
		m.StepsLeft = d
		return 2
	}
as:
	cH = base.B2i32(6 < uint32(L&255))
	if 6 < uint32(L&255) {
		c = cH
		goto a
	}
	P = 2
	aU = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if aU < -95 {
		e = P
		goto b
	}
	if uint32((aU+-64)&255) < 63 {
		e = P
		goto b
	}
	c = P
	goto a
B:
	aW = 0
	cJ = m.G1
	if cJ == 2 {
		goto at
	}
	aX = aW
au:
	cQ = m.G1
	if cQ == 2 {
		goto av
	}
	aY = aW
aw:
	cX = m.G1
	if cX == 0 {
		goto ax
	}
	R = aX
ay:
	cZ = m.G1
	aZ = 0
	if base.B2i32(cZ == aZ)|base.B2i32(aY == aZ) != 0 {
		goto az
	}
aA:
	c2 = m.G1
	if c2 == 0 {
		goto aB
	}
aC:
	dd = m.G1
	if dd == 1 {
		bc = Q
		bd = 0
		goto k
	}
	goto C
at:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aX = cP
	goto au
aD:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a0 = 4
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + a0
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = R
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + a0
	goto aC
av:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aY = cW
	goto aw
ax:
	cY = m.G0
	i = cY - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 365
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 25246383
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25299310
	*(*int32)(unsafe.Add(a, uint32(i))) = 25342578
	R = i
	goto ay
az:
	m.StepsLeft = d - 1
	c0 = Fn12677(m, 28479280, 25402588, R)
	a = m.M
	d = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aD
	}
	goto aA
aB:
	m.StepsLeft = d - 1
	Fn12530(m)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a1 = 0
	dg = m.G1
	if dg == 2 {
		goto aE
	}
	a2 = a1
aF:
	dn = m.G1
	if dn == 2 {
		goto aG
	}
	a3 = a1
aH:
	du = m.G1
	if du == 0 {
		goto aI
	}
	T = a2
aJ:
	dw = m.G1
	a4 = 0
	if base.B2i32(dw == a4)|base.B2i32(a3 == a4) != 0 {
		goto aK
	}
aL:
	dz = m.G1
	if dz == 0 {
		goto aM
	}
aN:
	a6 = 1
	dK = m.G1
	if dK == a6 {
		bc = S
		bd = a6
		goto k
	}
	goto G
aE:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	a2 = dm
	goto aF
aO:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + a5
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = T
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + a5
	goto aN
aG:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	a3 = dt
	goto aH
aI:
	dv = m.G0
	j = dv - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 955
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 25246360
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 25299310
	*(*int32)(unsafe.Add(a, uint32(j))) = 25373691
	T = j
	goto aJ
aK:
	m.StepsLeft = d - 1
	dx = Fn12677(m, 28479280, 25402588, T)
	a = m.M
	d = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aO
	}
	goto aL
aM:
	m.StepsLeft = d - 1
	Fn12530(m)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a7 = V - 130
	switch a7 {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
	default:
		c = a7
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	dP = base.B2i32(33 <= uint32((ba+-64)&255))
	if 33 <= uint32((ba+-64)&255) {
		c = dP
		goto a
	}
	m.StepsLeft = d
	return 2
aQ:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	dO = base.B2i32(24 <= uint32((a9+97)&255))
	if 24 <= uint32((a9+97)&255) {
		c = dO
		goto a
	}
	m.StepsLeft = d
	return 2
aP:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	dN = base.B2i32(26 <= uint32((a8-96)&255))
	if 26 <= uint32((a8-96)&255) {
		c = dN
		goto a
	}
	m.StepsLeft = d
	return 2
J:
	bb = c
	goto K
L:
	m.StepsLeft = d
	return e
}
func Fn12098(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, dH, dI, dJ, dK, dL, y, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, b, L, b5, b6, b7, ak, b8, b9, al, am, ca, v, dY int32
	var dZ, d0, d1, d2, d3, d4, e, d5, d6, an, d7, cb, cc, d8, d9, ea int32
	var eb, ao, cd, ec, ed, ap, bc, aq, ar, ee, as, bd, ce, cf, cg, ch int32
	var J, at, d, au, f, g, ef, ci, eg, cj, eh, av, aw, ax, ay, az int32
	var ei, ck, ej, ek, be, el, cl, cm, em, cn, co, cp, cq, bf, cr, bg int32
	var N, D, en, cs, bh, aA, bi, ct, cu, aa, G, aB, S, eo, bj, aC int32
	var bk, ep, cv, eq, er, es, cw, aD, aE, et, cx, bl, eu, ev, ew, cy int32
	var ab, T, x, ex, ey, ez, eA, h, eB, cz, eC, eD, U, eE, aF, eF int32
	var eG, eH, aG, aH, aI, aJ, eI, eJ, bm, cA, cB, O, eK, bn, cC, aK int32
	var ac, eL, aL, aM, eM, cD, eN, cE, cF, cG, ad, V, W, eO, cH, bo int32
	var eP, eQ, eR, cI, eS, eT, aN, eU, eV, eW, cJ, bp, eX, cK, eY, aO int32
	var aP, bq, aQ, aR, eZ, e0, e1, cL, cM, cN, cO, br, bs, w, aS, z int32
	var e2, e3, bt, aT, e4, cP, cQ, ae, P, H, Q, e5, aU, e6, e7, e8 int32
	var e9, cR, aV, fa, aW, fb, fc, fd, aX, fe, bu, ff, af, cS, fg, cT int32
	var cU, cV, ag, ah, fh, bv, bw, bx, by, fi, fj, I, bz, X, Y, K int32
	var fk, aY, fl, cW, fm, fn, fo, aZ, fp, cX, fq, fr, fs, cY, cZ, ft int32
	var bA, fu, fv, bB, a0, a1, a2, a3, fw, fx, fy, c0, c1, c2, c3, ai int32
	var bC, bD, bE, aj, fz, fA, fB, c4, fC, c5, bF, bG, c6, c7, c8, c9 int32
	var fD, a4, a5, a6, a7, a8, bH, fE, a9, fF, fG, fH, fI, fJ, E, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, ba, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, da, fU, fV, fW, fX, fY, fZ, f0, db, f1, dc, R, dd, f2 int32
	var f3, bQ, de, df, bb, f4, dg, f5, f6, dh, C, f7, f8, f9, ga, gb int32
	var gc, gd, ge, F, gf, gg, gh, di, gi, bR, gj, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, gk, dj, gl, gm, gn, gp, gq, gr, gs, dk int32
	var gt, gu, gv, gw, gx, gy, gz, dl, gA, gB, b3, gC, dm, dn, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, do, gL, gM, gN, gO, gP, gQ, gR, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, gS, dA, gT, gU, gV, gW, gX int32
	var gY, gZ, dB, g0, g1, g2, g3, g4, g5, g6, dC, g7, g8, Z, b4, g9 int32
	var dD, ha, hb, hc, hd, he, hf, hg, hh, dE, hi, hj, hk, hl, hm, hn int32
	var ho, i, j, k, l, n, o, p, q, r, s, t, u, hp, hq, hr int32
	var hs, ht, hu, A, hv, hw, hx int32
	var hy, hz, dF, hA, hB, dG, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL int64
	var hM, hN, hO, hP, hQ int64
	_, _, _ = ee, gD, ha
	B = 0
	dH = m.G1
	if dH == 2 {
		goto k
	}
	b = l0
	L = l1
	b5 = B
	b6 = B
	b7 = B
	ak = B
	b8 = B
	b9 = B
	al = B
	am = B
	ca = B
	v = B
l:
	dY = m.G1
	if dY == 2 {
		goto m
	}
	e = B
n:
	d5 = m.G1
	if d5 == 0 {
		goto o
	}
	J = b5
	at = b6
	d = b7
	au = b8
	f = b9
	g = ca
p:
	ef = m.G1
	if ef == 0 {
		goto q
	}
	av = at
	aw = ak
	ax = au
	ay = al
	az = am
r:
	ei = m.G1
	ck = 0
	if base.B2i32(ei == ck)|base.B2i32(e == ck) != 0 {
		goto s
	}
	be = ax
t:
	el = m.G1
	if el == 0 {
		goto u
	}
	cn = J
	co = av
	cp = aw
v:
	cq = cn
	bf = co
	cr = cp
	bg = be
	N = ay
	D = az
w:
	en = m.G1
	if en == 0 {
		goto x
	}
	aa = cq
	G = bf
	aB = cr
	S = bg
y:
	eo = m.G1
	if eo == 0 {
		goto z
	}
	aC = aa
	bk = aB
A:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	er = m.G1
	if er == 0 {
		goto D
	}
	cw = aC
E:
	aD = cw
	aE = bk
d:
	et = m.G1
	if et == 0 {
		goto F
	}
	bl = aD
G:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
I:
	ew = m.G1
	if ew == 0 {
		goto J
	}
	ab = L
	T = bl
	x = aE
K:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
M:
	ez = m.G1
	if ez == 0 {
		goto N
	}
	h = S
O:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	U = G
Q:
	eE = m.G1
	if eE != 0 {
		goto R
	}
	aF = base.B2i32(U == 0)
S:
	eF = m.G1
	if eF == 0 {
		goto T
	}
	aG = aF
	aH = T
	aI = U
	aJ = N
U:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
W:
	bm = aG
	cA = aH
	cB = aI
	O = aJ
X:
	eK = m.G1
	if eK == 0 {
		goto Y
	}
	ad = bm
	V = cA
	W = cB
Z:
	eO = m.G1
	if eO == 0 {
		goto aa
	}
	bo = ad
ab:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 6) != 0 {
		goto ac
	}
ad:
	eR = m.G1
	if eR == 0 {
		goto ae
	}
	aN = bo
af:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
ah:
	eW = m.G1
	if eW == 0 {
		goto ai
	}
	bp = aN
e:
	eX = m.G1
	if eX == 0 {
		goto aj
	}
	aO = bp
	aP = V
	bq = W
	aQ = O
	aR = D
ak:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(e == 8) != 0 {
		goto al
	}
am:
	e1 = m.G1
	if e1 != 0 {
		goto an
	}
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b+184))) = cL
	cM = b + 188
	*(*int32)(unsafe.Add(a, uint32(cM))) = aP
	cN = cM
	cO = cL
ao:
	br = cN
	bs = aP
	w = bq
	aS = aQ
	z = cO
f:
	e2 = m.G1
	if e2 == 0 {
		goto ap
	}
	bt = br
	aT = bs
aq:
	e4 = m.G1
	if e4 == 0 {
		goto ar
	}
	ae = bt
	P = aT
	H = aS
	Q = v
as:
	e5 = m.G1
	if e5 == 0 {
		goto at
	}
	aU = ae
au:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
aw:
	e8 = m.G1
	if e8 == 0 {
		goto ax
	}
	cR = aU
ay:
	aV = cR
g:
	fa = m.G1
	if fa == 0 {
		goto az
	}
	aW = aV
aA:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 10) != 0 {
		goto aB
	}
	aX = aW
aC:
	fe = m.G1
	if fe == 0 {
		goto aD
	}
	bw = P
	bx = x
	by = H
aE:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(e == 11) != 0 {
		goto aF
	}
aG:
	I = aX
	bz = bw
	X = bx
	Y = by
	K = Q
h:
	fk = m.G1
	if fk != 0 {
		goto aH
	}
	aY = d + 32
aI:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(e == 12) != 0 {
		goto aJ
	}
aK:
	fn = m.G1
	if fn == 0 {
		goto aL
	}
	aZ = aY
aM:
	fp = m.G1
	if aZ != 0 {
		goto aN
	}
	cX = 1
aO:
	if cX != 0 {
		goto aP
	}
aQ:
	ft = m.G1
	if ft == 0 {
		goto aR
	}
	bB = aZ
	a0 = X
	a1 = f
	a2 = Y
	a3 = g
aS:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(e == 14) != 0 {
		goto aT
	}
aU:
	fy = m.G1
	if fy == 0 {
		goto aV
	}
	c2 = a0
	c3 = a1
aW:
	ai = bB
	bC = c2
	bD = c3
	bE = a2
	aj = a3
aX:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 15) != 0 {
		goto aY
	}
aZ:
	fB = m.G1
	if fB == 0 {
		goto a0
	}
	a4 = b
	a5 = ai
	a6 = w
	a7 = bC
	a8 = bD
	bH = bE
a1:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 16) != 0 {
		goto a2
	}
	bR = a4
a3:
	gj = m.G1
	if gj == 0 {
		goto a4
	}
	bS = bR
	bT = I
	bU = a5
	bV = a6
	bW = a7
	bX = h
	bY = a8
	bZ = bH
	b0 = z
	b1 = aj
	b2 = K
a5:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 17) != 0 {
		goto a6
	}
a7:
	gR = m.G1
	if gR == 0 {
		goto a8
	}
	dp = bS
	dq = bT
	dr = bU
	ds = bV
	dt = bW
	du = bX
	dv = bY
	dw = bZ
	dx = b0
	dy = b1
	dz = b2
a9:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(e == 18) != 0 {
		goto ba
	}
bb:
	ho = m.G1
	if ho == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 48
	dL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	dN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dT = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dU = *(*int32)(unsafe.Add(a, uint32(y)+36))
	dV = *(*int32)(unsafe.Add(a, uint32(y)+40))
	dW = *(*int32)(unsafe.Add(a, uint32(y)+44))
	dX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b = dM
	L = dX
	b5 = dN
	b6 = dO
	b7 = dP
	ak = dQ
	b8 = dR
	b9 = dS
	al = dT
	am = dU
	ca = dV
	v = dW
	goto l
a:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = u
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = t
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 48
	m.StepsLeft = c
	return 0
m:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	e = d4
	goto n
o:
	d6 = m.G0
	an = d6 - 80
	m.G0 = an
	d7 = *(*int32)(unsafe.Add(a, uint32(b+204)))
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = d7
	cb = b + 196
	hy = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(an)+32)) = hy
	cc = b + 380
	d8 = *(*int32)(unsafe.Add(a, uint32(b+212)))
	if d8 == 0 {
		goto bd
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b+200)))
	eb = *(*int32)(unsafe.Add(a, uint32(b+172)))
	ao = ea - eb
	cd = 0
	ec = *(*int32)(unsafe.Add(a, uint32(cc)))
	ed = *(*int32)(unsafe.Add(a, uint32(b+388)))
	ap = cd
	bc = ec - 1
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aq = int32(uint32(bc-ap)>>1) + ap
	ar = *(*int32)(unsafe.Add(a, uint32(ed+aq<<2)))
	if ar == ao {
		ce = aq
		goto bf
	}
	ee = base.B2i32(uint32(ar) < uint32(ao))
	if uint32(ar) < uint32(ao) {
		goto bg
	}
	as = ap
bh:
	if uint32(ar) < uint32(ao) {
		goto bi
	}
	bd = aq - 1
bj:
	if uint32(as) <= uint32(bd) {
		ap = as
		bc = bd
		goto be
	}
	ce = as - 1
bf:
	cf = cd + ce
bk:
	cg = *(*int32)(unsafe.Add(a, uint32(b+320)))
	ch = *(*int32)(unsafe.Add(a, uint32(b+324)))
	J = ch
	at = cg
	d = an
	au = base.B2i32(cg == ch-1)
	f = cb
	g = cf
	goto p
bd:
	d9 = *(*int32)(unsafe.Add(a, uint32(cc)))
	cf = d9 - 1
	goto bk
bg:
	as = aq + 1
	goto bh
bi:
	bd = bc
	goto bj
q:
	if au == 0 {
		goto bl
	}
	if 268435456 <= uint32(J) {
		bS = b
		bT = L
		bU = J
		bV = at
		bW = ak
		bX = au
		bY = f
		bZ = al
		b0 = am
		b1 = g
		b2 = v
		goto a5
	}
	cj = b + 316
	eh = *(*int32)(unsafe.Add(a, uint32(cj)))
	av = cj
	aw = eh
	ax = b + 16
	ay = J << 4
	az = J << 3
	goto r
bl:
	ci = b + 316
	eg = *(*int32)(unsafe.Add(a, uint32(ci)))
	cq = ci
	bf = at
	cr = ak
	bg = eg
	N = al
	D = am
	goto w
s:
	m.StepsLeft = c - 1
	ej = Fn11993(m, ax, aw, ay, az, 4)
	a = m.M
	c = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		i = b
		j = L
		k = J
		l = av
		n = aw
		o = ax
		p = f
		q = ay
		r = az
		s = g
		t = v
		u = 0
		goto a
	}
	be = ej
	goto t
u:
	cl = b + 324
	*(*int32)(unsafe.Add(a, uint32(cl))) = J << 1
	*(*int32)(unsafe.Add(a, uint32(av))) = be
	cm = b + 320
	em = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = cm
	co = em
	cp = cl
	goto v
x:
	cs = bf + 1
	*(*int32)(unsafe.Add(a, uint32(b+320))) = cs
	bh = b + 328
	hz = *(*int64)(unsafe.Add(a, uint32(bh)))
	aA = bg + cs<<3
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(aA)+6)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(aA))) = 21
	*(*uint8)(unsafe.Add(a, uint32(aA)+5)) = uint8(bi)
	dF = 2097152
	*(*uint8)(unsafe.Add(a, uint32(aA)+4)) = uint8(base.B2i32(hz&dF == 0))
	hA = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = hA | dF
	ct = b + 72
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aa = cu
	G = b - -64
	aB = base.B2i32(cu == bi)
	S = ct
	goto y
z:
	if aB != 0 {
		aD = aa
		aE = aB
		goto d
	}
	bj = aa & 63
	if bj != 0 {
		aD = aa
		aE = bj
		goto d
	}
	aC = b + 16
	bk = bj
	goto A
B:
	m.StepsLeft = c - 1
	Fn11977(m, aC, G)
	a = m.M
	c = m.StepsLeft
	cv = 1
	eq = m.G1
	if eq == cv {
		i = b
		j = L
		k = aC
		l = G
		n = bk
		o = S
		p = f
		q = N
		r = D
		s = g
		t = v
		u = cv
		goto a
	}
	goto C
D:
	es = *(*int32)(unsafe.Add(a, uint32(b+72)))
	cw = es
	goto E
F:
	cx = aD + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = cx
	hB = *(*int64)(unsafe.Add(a, uint32(G)))
	dG = 1
	*(*int64)(unsafe.Add(a, uint32(G))) = hB<<(uint(dG)%64) | dG
	bl = cx
	goto G
H:
	m.StepsLeft = c - 1
	Fn11984(m, b)
	a = m.M
	c = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		i = b
		j = L
		k = bl
		l = G
		n = aE
		o = S
		p = f
		q = N
		r = D
		s = g
		t = v
		u = 2
		goto a
	}
	goto I
J:
	cy = L + 1
	ab = cy & 65535
	T = d + 72
	x = cy
	goto K
L:
	m.StepsLeft = c - 1
	Fn12024(m, T, b, 8, 5, 58, ab)
	a = m.M
	c = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		i = b
		j = ab
		k = T
		l = G
		n = x
		o = S
		p = f
		q = N
		r = D
		s = g
		t = v
		u = 3
		goto a
	}
	goto M
N:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+72))
	h = eA
	goto O
P:
	cz = 1
	m.StepsLeft = c - 1
	eC = Fn12126(m, b, h, cz)
	a = m.M
	c = m.StepsLeft
	eD = m.G1
	if eD == cz {
		i = b
		j = ab
		k = T
		l = G
		n = x
		o = h
		p = f
		q = N
		r = D
		s = g
		t = v
		u = 4
		goto a
	}
	U = eC
	goto Q
R:
	aF = ab
	goto S
T:
	if aF != 0 {
		bm = aF
		cA = T
		cB = U
		O = N
		goto X
	}
	eG = *(*int32)(unsafe.Add(a, uint32(U+8)))
	eH = *(*int32)(unsafe.Add(a, uint32(U+12)))
	aG = b + 4
	aH = b + 276
	aI = eH
	aJ = eG
	goto U
V:
	m.StepsLeft = c - 1
	Fn11679(m, aG, aH, aJ, aI, 295)
	a = m.M
	c = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		i = b
		j = aG
		k = aH
		l = aI
		n = x
		o = h
		p = f
		q = aJ
		r = D
		s = g
		t = v
		u = 5
		goto a
	}
	goto W
Y:
	bn = b + 72
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cC == 0 {
		aL = bn
		goto b
	}
	aK = cC - 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = aK
	ac = b - -64
	hC = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = int64(uint64(hC) >> 1)
	if aK == 0 {
		aL = ac
		goto b
	}
	if aK&63 != 0 {
		aL = ac
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b+80)))
	hD = *(*int64)(unsafe.Add(a, uint32(eL+int32(uint32(aK)>>3)-8)))
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = hD
	aL = ac
b:
	aM = *(*int32)(unsafe.Add(a, uint32(b+320)))
	if aM == 0 {
		dp = b
		dq = bm
		dr = aL
		ds = aM
		dt = x
		du = h
		dv = f
		dw = O
		dx = D
		dy = g
		dz = v
		goto a9
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b+316)))
	cD = eM + aM<<3
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cD+4))))
	if eN == 1 {
		goto bm
	}
bn:
	cF = aM - 1
	*(*int32)(unsafe.Add(a, uint32(b+320))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(b+196)))
	ad = cG - 15
	V = cF
	W = cG
	goto Z
bm:
	cE = b + 328
	hE = *(*int64)(unsafe.Add(a, uint32(cE)))
	hF = int64(*(*uint32)(unsafe.Add(a, uint32(cD))))
	*(*int64)(unsafe.Add(a, uint32(cE))) = hE & base.I64_rotl(int64(-2), hF)
	goto bn
aa:
	switch ad {
	case 0, 4:
		aN = ad
		goto af
	case 1, 2, 3:
		bp = ad
		goto e
	default:
	}
	cH = base.B2i32(W != 87)
	if W != 87 {
		bp = cH
		goto e
	}
	bo = cH
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn11984(m, b)
	a = m.M
	c = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		i = b
		j = bo
		k = V
		l = W
		n = x
		o = h
		p = f
		q = O
		r = D
		s = g
		t = v
		u = 6
		goto a
	}
	goto ad
ae:
	cI = b + 188
	eS = *(*int32)(unsafe.Add(a, uint32(cI)))
	eT = *(*int32)(unsafe.Add(a, uint32(b+192)))
	br = cI
	bs = V
	w = eS
	aS = O
	z = eT
	goto f
ag:
	m.StepsLeft = c - 1
	Fn11984(m, b)
	a = m.M
	c = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		i = b
		j = aN
		k = V
		l = W
		n = x
		o = h
		p = f
		q = O
		r = D
		s = g
		t = v
		u = 7
		goto a
	}
	goto ah
ai:
	cJ = 0
	br = aN
	bs = V
	w = cJ
	aS = O
	z = cJ
	goto f
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(b+192)))
	eY = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aO = b + 4
	aP = cK
	bq = 0
	aQ = b + 276
	aR = cK - eY
	goto ak
al:
	m.StepsLeft = c - 1
	Fn11679(m, aO, aQ, aR, 0, 58)
	a = m.M
	c = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		i = b
		j = aO
		k = aP
		l = bq
		n = x
		o = h
		p = f
		q = aQ
		r = aR
		s = g
		t = v
		u = 8
		goto a
	}
	goto am
an:
	cN = aO
	cO = aR
	goto ao
ap:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = 0
	aT = base.B2i32(e3 == 9)
	goto aq
ar:
	if aT != 0 {
		I = bt
		bz = aT
		X = x
		Y = aS
		K = v
		goto h
	}
	cP = b + 96
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ae = cQ
	P = b + 88
	H = cP
	Q = base.B2i32(cQ == 0)
	goto as
at:
	if Q != 0 {
		aV = ae
		goto g
	}
	if ae&63 != 0 {
		aV = ae
		goto g
	}
	aU = b + 16
	goto au
av:
	m.StepsLeft = c - 1
	Fn11977(m, aU, P)
	a = m.M
	c = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		i = b
		j = aU
		k = P
		l = w
		n = x
		o = h
		p = f
		q = H
		r = z
		s = g
		t = Q
		u = 9
		goto a
	}
	goto aw
ax:
	e9 = *(*int32)(unsafe.Add(a, uint32(b+96)))
	cR = e9
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(H))) = aV + 1
	hG = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(P))) = hG << 1
	aW = x & 65535
	goto aA
aB:
	m.StepsLeft = c - 1
	fc = Fn11985(m, b, 37, aW)
	a = m.M
	c = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		i = b
		j = aW
		k = P
		l = w
		n = x
		o = h
		p = f
		q = H
		r = z
		s = g
		t = Q
		u = 10
		goto a
	}
	aX = fc
	goto aC
aD:
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	ff = base.B2i32(bu == 0)
	if bu == 0 {
		ag = ff
		ah = H
		goto c
	}
	af = bu - 1
	*(*int32)(unsafe.Add(a, uint32(b+96))) = af
	cS = b + 88
	hH = *(*int64)(unsafe.Add(a, uint32(cS)))
	*(*int64)(unsafe.Add(a, uint32(cS))) = int64(uint64(hH) >> 1)
	fg = base.B2i32(af == 0)
	if af == 0 {
		ag = fg
		ah = H
		goto c
	}
	cT = af & 63
	if cT != 0 {
		ag = cT
		ah = H
		goto c
	}
	cU = b + 88
	cV = *(*int32)(unsafe.Add(a, uint32(b+104)))
	hI = *(*int64)(unsafe.Add(a, uint32(cV+int32(uint32(af)>>3)-8)))
	*(*int64)(unsafe.Add(a, uint32(cU))) = hI
	ag = cU
	ah = cV
c:
	fh = *(*int32)(unsafe.Add(a, uint32(f)))
	bv = fh - 15
	switch bv {
	case 0, 4:
	default:
		I = aX
		bz = bv
		X = ag
		Y = ah
		K = Q
		goto h
	}
	bw = bv
	bx = ag
	by = ah
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn11984(m, b)
	a = m.M
	c = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		i = b
		j = aX
		k = bw
		l = w
		n = bx
		o = h
		p = f
		q = by
		r = z
		s = g
		t = Q
		u = 11
		goto a
	}
	goto aG
aH:
	aY = bz
	goto aI
aJ:
	cW = 0
	m.StepsLeft = c - 1
	Fn12163(m, b, g, aY, cW, cW)
	a = m.M
	c = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		i = b
		j = I
		k = aY
		l = w
		n = X
		o = h
		p = f
		q = Y
		r = z
		s = g
		t = K
		u = 12
		goto a
	}
	goto aK
aL:
	fo = *(*int32)(unsafe.Add(a, uint32(b+196)))
	aZ = base.B2i32(fo != 9)
	goto aM
aN:
	cX = fp
	goto aO
aP:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 13) != 0 {
		goto bo
	}
bp:
	fs = m.G1
	if fs == 0 {
		goto bq
	}
	goto aQ
bo:
	m.StepsLeft = c - 1
	Fn11984(m, b)
	a = m.M
	c = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		i = b
		j = I
		k = aZ
		l = w
		n = X
		o = h
		p = f
		q = Y
		r = z
		s = g
		t = K
		u = 13
		goto a
	}
	goto bp
bq:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ai = cZ
	bC = X
	bD = cY
	bE = Y
	aj = cY - cZ
	goto aX
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	fu = *(*int32)(unsafe.Add(a, uint32(b+172)))
	fv = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bB = bA
	a0 = b + 276
	a1 = b + 4
	a2 = bA - fu
	a3 = fv - bA
	goto aS
aT:
	m.StepsLeft = c - 1
	Fn11679(m, a1, a0, a2, a3, 294)
	a = m.M
	c = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		i = b
		j = I
		k = bB
		l = w
		n = a0
		o = h
		p = a1
		q = a2
		r = z
		s = a3
		t = K
		u = 14
		goto a
	}
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	c0 = b + 188
	c1 = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	c2 = c1
	c3 = c0
	goto aW
aY:
	m.StepsLeft = c - 1
	Fn12147(m, b, h, 0)
	a = m.M
	c = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		i = b
		j = I
		k = ai
		l = w
		n = bC
		o = h
		p = bD
		q = bE
		r = z
		s = aj
		t = K
		u = 15
		goto a
	}
	goto aZ
a0:
	c4 = b + 28
	fC = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = fC + 1
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5
	bF = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bF - ai
	bG = *(*int32)(unsafe.Add(a, uint32(b+172)))
	c6 = ai - bG
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = c6
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(b+188)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bF - c7
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c7 - bG
	if w != 0 {
		goto br
	}
	c8 = 0
bs:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = c8
	if w != 0 {
		goto bt
	}
	c9 = 0
bu:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = c9
	fD = *(*int32)(unsafe.Add(a, uint32(b)))
	hJ = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d))) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = hM
	a4 = fD
	a5 = d + 24
	a6 = d + 16
	a7 = c5
	a8 = d + 8
	bH = bF
	goto a1
br:
	c8 = z - w
	goto bs
bt:
	c9 = w - bG
	goto bu
a2:
	a9 = 0
	fF = m.G1
	if fF == 2 {
		goto bv
	}
	ba = a4
	bI = a7
	bJ = a9
	bK = a5
	bL = a6
	bM = a8
	bN = d
	bO = h
	bP = I
	da = a9
bw:
	fU = m.G1
	if fU == 2 {
		goto bx
	}
	db = a9
by:
	f1 = m.G1
	if f1 == 0 {
		goto bz
	}
	R = da
	dd = a9
bA:
	f2 = m.G1
	if f2 == 0 {
		goto bB
	}
bC:
	f4 = m.G1
	dg = 0
	if base.B2i32(f4 == dg)|base.B2i32(db == dg) != 0 {
		goto bD
	}
	dh = R
bE:
	C = dh
bF:
	f7 = m.G1
	if f7 == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gi = m.G1
	if gi == 1 {
		i = a4
		j = I
		k = a5
		l = a6
		n = a7
		o = h
		p = a8
		q = bH
		r = z
		s = aj
		t = K
		u = 16
		goto a
	}
	bR = di
	goto a3
bv:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 40
	fJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(E)))
	fL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(E)+24))
	fQ = *(*int32)(unsafe.Add(a, uint32(E)+28))
	fR = *(*int32)(unsafe.Add(a, uint32(E)+32))
	fS = *(*int32)(unsafe.Add(a, uint32(E)+36))
	fT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ba = fK
	bI = fT
	bJ = fL
	bK = fM
	bL = fN
	bM = fO
	bN = fP
	bO = fQ
	bP = fR
	da = fS
	goto bw
bH:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bM
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = bN
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = bO
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = bP
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = R
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 40
	di = 0
	goto i
bx:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	db = f0
	goto by
bz:
	dc = *(*int32)(unsafe.Add(a, uint32(ba)))
	R = dc
	dd = base.B2i32(dc == 0)
	goto bA
bB:
	if dd != 0 {
		goto j
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(R+8)))
	de = f3 - bQ
	df = R + bQ
	bb = (-12 - df) & 3
	if uint32(de) < uint32(bb) {
		goto j
	}
	if !(uint32(de-bb) < 48) {
		*(*int32)(unsafe.Add(a, uint32(R+8))) = bb + bQ + 48
		C = bb + (df + 12)
		goto bF
	}
j:
	goto bC
bD:
	m.StepsLeft = c - 1
	f5 = Fn11613(m, ba, 48, 4)
	a = m.M
	c = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bH
	}
	dh = f5
	goto bE
bG:
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = bP
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = bO
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bI
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(bJ)
	f8 = 148
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(f8)
	hN = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(bL)))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = hQ
	di = C
	goto i
a4:
	m.G0 = d + 80
	m.StepsLeft = c
	return bR
a6:
	dj = 0
	gl = m.G1
	if gl == 2 {
		goto bI
	}
	dk = dj
bJ:
	gt = m.G1
	if gt == 2 {
		goto bK
	}
	dl = dj
bL:
	gA = m.G1
	if gA == 0 {
		goto bM
	}
	b3 = dk
bN:
	gC = m.G1
	dm = 0
	if base.B2i32(gC == dm)|base.B2i32(dl == dm) != 0 {
		goto bO
	}
bP:
	gF = m.G1
	if gF == 0 {
		goto bQ
	}
bR:
	gQ = m.G1
	if gQ == 1 {
		i = bS
		j = bT
		k = bU
		l = bV
		n = bW
		o = bX
		p = bY
		q = bZ
		r = b0
		s = b1
		t = b2
		u = 17
		goto a
	}
	goto a7
bI:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	dk = gs
	goto bJ
bS:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	do = 4
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + do
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = b3
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + do
	goto bR
bK:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	dl = gz
	goto bL
bM:
	gB = *(*int32)(unsafe.Add(a, _consts[65]))
	b3 = gB
	goto bN
bO:
	dn = 1
	m.StepsLeft = c - 1
	gD = Fn12683(m, 25393709, 33, dn, b3)
	a = m.M
	c = m.StepsLeft
	gE = m.G1
	if gE == dn {
		goto bS
	}
	goto bP
bQ:
	m.StepsLeft = c - 1
	Fn12530(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	dA = 0
	gT = m.G1
	if gT == 2 {
		goto bT
	}
	dB = dA
bU:
	g0 = m.G1
	if g0 == 2 {
		goto bV
	}
	dC = dA
bW:
	g7 = m.G1
	if g7 == 0 {
		goto bX
	}
	b4 = dB
bY:
	g9 = m.G1
	dD = 0
	if base.B2i32(g9 == dD)|base.B2i32(dC == dD) != 0 {
		goto bZ
	}
b0:
	hc = m.G1
	if hc == 0 {
		goto b1
	}
b2:
	hn = m.G1
	if hn == 1 {
		i = dp
		j = dq
		k = dr
		l = ds
		n = dt
		o = du
		p = dv
		q = dw
		r = dx
		s = dy
		t = dz
		u = 18
		goto a
	}
	goto bb
bT:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	dB = gZ
	goto bU
b3:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	dE = 4
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + dE
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = b4
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + dE
	goto b2
bV:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 4
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	dC = g6
	goto bW
bX:
	g8 = m.G0
	Z = g8 - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 8071
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 25222178
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 25299229
	*(*int32)(unsafe.Add(a, uint32(Z))) = 25342441
	b4 = Z
	goto bY
bZ:
	m.StepsLeft = c - 1
	ha = Fn12677(m, 28479280, 25402588, b4)
	a = m.M
	c = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		goto b3
	}
	goto b0
b1:
	m.StepsLeft = c - 1
	Fn12530(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12099(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, dH, dI, dJ, dK, dL, y, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, b, L, b5, b6, b7, ak, b8, b9, al, am, ca, v, dY int32
	var dZ, d0, d1, d2, d3, d4, e, d5, d6, an, d7, cb, cc, d8, d9, ea int32
	var eb, ao, cd, ec, ed, ap, bc, aq, ar, ee, as, bd, ce, cf, cg, ch int32
	var J, at, d, au, f, g, ef, ci, eg, cj, eh, av, aw, ax, ay, az int32
	var ei, ck, ej, ek, be, el, cl, cm, em, cn, co, cp, cq, bf, cr, bg int32
	var N, D, en, cs, bh, aA, bi, ct, cu, aa, G, aB, S, eo, bj, aC int32
	var bk, ep, cv, eq, er, es, cw, aD, aE, et, cx, bl, eu, ev, ew, cy int32
	var ab, T, x, ex, ey, ez, eA, h, eB, cz, eC, eD, U, eE, aF, eF int32
	var eG, eH, aG, aH, aI, aJ, eI, eJ, bm, cA, cB, O, eK, bn, cC, aK int32
	var ac, eL, aL, aM, eM, cD, eN, cE, cF, cG, ad, V, W, eO, cH, bo int32
	var eP, eQ, eR, cI, eS, eT, aN, eU, eV, eW, cJ, bp, eX, cK, eY, aO int32
	var aP, bq, aQ, aR, eZ, e0, e1, cL, cM, cN, cO, br, bs, w, aS, z int32
	var e2, e3, bt, aT, e4, cP, cQ, ae, P, H, Q, e5, aU, e6, e7, e8 int32
	var e9, cR, aV, fa, aW, fb, fc, fd, aX, fe, bu, ff, af, cS, fg, cT int32
	var cU, cV, ag, ah, fh, bv, bw, bx, by, fi, fj, I, bz, X, Y, K int32
	var fk, aY, fl, cW, fm, fn, fo, aZ, fp, cX, fq, fr, fs, cY, cZ, ft int32
	var bA, fu, fv, bB, a0, a1, a2, a3, fw, fx, fy, c0, c1, c2, c3, ai int32
	var bC, bD, bE, aj, fz, fA, fB, c4, fC, c5, bF, bG, c6, c7, c8, c9 int32
	var fD, a4, a5, a6, a7, a8, bH, fE, a9, fF, fG, fH, fI, fJ, E, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, ba, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, da, fU, fV, fW, fX, fY, fZ, f0, db, f1, dc, R, dd, f2 int32
	var f3, bQ, de, df, bb, f4, dg, f5, f6, dh, C, f7, f8, f9, ga, gb int32
	var gc, gd, ge, F, gf, gg, gh, di, gi, bR, gj, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, gk, dj, gl, gm, gn, gp, gq, gr, gs, dk int32
	var gt, gu, gv, gw, gx, gy, gz, dl, gA, gB, b3, gC, dm, dn, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, do, gL, gM, gN, gO, gP, gQ, gR, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, gS, dA, gT, gU, gV, gW, gX int32
	var gY, gZ, dB, g0, g1, g2, g3, g4, g5, g6, dC, g7, g8, Z, b4, g9 int32
	var dD, ha, hb, hc, hd, he, hf, hg, hh, dE, hi, hj, hk, hl, hm, hn int32
	var ho, i, j, k, l, n, o, p, q, r, s, t, u, hp, hq, hr int32
	var hs, ht, hu, A, hv, hw, hx int32
	var hy, hz, dF, hA, hB, dG, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL int64
	var hM, hN, hO, hP, hQ int64
	_, _, _ = ee, gD, ha
	B = 0
	dH = m.G1
	if dH == 2 {
		goto k
	}
	b = l0
	L = l1
	b5 = B
	b6 = B
	b7 = B
	ak = B
	b8 = B
	b9 = B
	al = B
	am = B
	ca = B
	v = B
l:
	dY = m.G1
	if dY == 2 {
		goto m
	}
	e = B
n:
	d5 = m.G1
	if d5 == 0 {
		goto o
	}
	J = b5
	at = b6
	d = b7
	au = b8
	f = b9
	g = ca
p:
	ef = m.G1
	if ef == 0 {
		goto q
	}
	av = at
	aw = ak
	ax = au
	ay = al
	az = am
r:
	ei = m.G1
	ck = 0
	if base.B2i32(ei == ck)|base.B2i32(e == ck) != 0 {
		goto s
	}
	be = ax
t:
	el = m.G1
	if el == 0 {
		goto u
	}
	cn = J
	co = av
	cp = aw
v:
	cq = cn
	bf = co
	cr = cp
	bg = be
	N = ay
	D = az
w:
	en = m.G1
	if en == 0 {
		goto x
	}
	aa = cq
	G = bf
	aB = cr
	S = bg
y:
	eo = m.G1
	if eo == 0 {
		goto z
	}
	aC = aa
	bk = aB
A:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	er = m.G1
	if er == 0 {
		goto D
	}
	cw = aC
E:
	aD = cw
	aE = bk
d:
	et = m.G1
	if et == 0 {
		goto F
	}
	bl = aD
G:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
I:
	ew = m.G1
	if ew == 0 {
		goto J
	}
	ab = L
	T = bl
	x = aE
K:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
M:
	ez = m.G1
	if ez == 0 {
		goto N
	}
	h = S
O:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	U = G
Q:
	eE = m.G1
	if eE != 0 {
		goto R
	}
	aF = base.B2i32(U == 0)
S:
	eF = m.G1
	if eF == 0 {
		goto T
	}
	aG = aF
	aH = T
	aI = U
	aJ = N
U:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
W:
	bm = aG
	cA = aH
	cB = aI
	O = aJ
X:
	eK = m.G1
	if eK == 0 {
		goto Y
	}
	ad = bm
	V = cA
	W = cB
Z:
	eO = m.G1
	if eO == 0 {
		goto aa
	}
	bo = ad
ab:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 6) != 0 {
		goto ac
	}
ad:
	eR = m.G1
	if eR == 0 {
		goto ae
	}
	aN = bo
af:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
ah:
	eW = m.G1
	if eW == 0 {
		goto ai
	}
	bp = aN
e:
	eX = m.G1
	if eX == 0 {
		goto aj
	}
	aO = bp
	aP = V
	bq = W
	aQ = O
	aR = D
ak:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(e == 8) != 0 {
		goto al
	}
am:
	e1 = m.G1
	if e1 != 0 {
		goto an
	}
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b+184))) = cL
	cM = b + 188
	*(*int32)(unsafe.Add(a, uint32(cM))) = aP
	cN = cM
	cO = cL
ao:
	br = cN
	bs = aP
	w = bq
	aS = aQ
	z = cO
f:
	e2 = m.G1
	if e2 == 0 {
		goto ap
	}
	bt = br
	aT = bs
aq:
	e4 = m.G1
	if e4 == 0 {
		goto ar
	}
	ae = bt
	P = aT
	H = aS
	Q = v
as:
	e5 = m.G1
	if e5 == 0 {
		goto at
	}
	aU = ae
au:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
aw:
	e8 = m.G1
	if e8 == 0 {
		goto ax
	}
	cR = aU
ay:
	aV = cR
g:
	fa = m.G1
	if fa == 0 {
		goto az
	}
	aW = aV
aA:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 10) != 0 {
		goto aB
	}
	aX = aW
aC:
	fe = m.G1
	if fe == 0 {
		goto aD
	}
	bw = P
	bx = x
	by = H
aE:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(e == 11) != 0 {
		goto aF
	}
aG:
	I = aX
	bz = bw
	X = bx
	Y = by
	K = Q
h:
	fk = m.G1
	if fk != 0 {
		goto aH
	}
	aY = d + 32
aI:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(e == 12) != 0 {
		goto aJ
	}
aK:
	fn = m.G1
	if fn == 0 {
		goto aL
	}
	aZ = aY
aM:
	fp = m.G1
	if aZ != 0 {
		goto aN
	}
	cX = 1
aO:
	if cX != 0 {
		goto aP
	}
aQ:
	ft = m.G1
	if ft == 0 {
		goto aR
	}
	bB = aZ
	a0 = X
	a1 = f
	a2 = Y
	a3 = g
aS:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(e == 14) != 0 {
		goto aT
	}
aU:
	fy = m.G1
	if fy == 0 {
		goto aV
	}
	c2 = a0
	c3 = a1
aW:
	ai = bB
	bC = c2
	bD = c3
	bE = a2
	aj = a3
aX:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 15) != 0 {
		goto aY
	}
aZ:
	fB = m.G1
	if fB == 0 {
		goto a0
	}
	a4 = b
	a5 = ai
	a6 = w
	a7 = bC
	a8 = bD
	bH = bE
a1:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 16) != 0 {
		goto a2
	}
	bR = a4
a3:
	gj = m.G1
	if gj == 0 {
		goto a4
	}
	bS = bR
	bT = I
	bU = a5
	bV = a6
	bW = a7
	bX = h
	bY = a8
	bZ = bH
	b0 = z
	b1 = aj
	b2 = K
a5:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 17) != 0 {
		goto a6
	}
a7:
	gR = m.G1
	if gR == 0 {
		goto a8
	}
	dp = bS
	dq = bT
	dr = bU
	ds = bV
	dt = bW
	du = bX
	dv = bY
	dw = bZ
	dx = b0
	dy = b1
	dz = b2
a9:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(e == 18) != 0 {
		goto ba
	}
bb:
	ho = m.G1
	if ho == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 48
	dL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	dN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dT = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dU = *(*int32)(unsafe.Add(a, uint32(y)+36))
	dV = *(*int32)(unsafe.Add(a, uint32(y)+40))
	dW = *(*int32)(unsafe.Add(a, uint32(y)+44))
	dX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b = dM
	L = dX
	b5 = dN
	b6 = dO
	b7 = dP
	ak = dQ
	b8 = dR
	b9 = dS
	al = dT
	am = dU
	ca = dV
	v = dW
	goto l
a:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = u
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = t
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 48
	m.StepsLeft = c
	return 0
m:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	e = d4
	goto n
o:
	d6 = m.G0
	an = d6 - 80
	m.G0 = an
	d7 = *(*int32)(unsafe.Add(a, uint32(b+204)))
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = d7
	cb = b + 196
	hy = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(an)+32)) = hy
	cc = b + 380
	d8 = *(*int32)(unsafe.Add(a, uint32(b+212)))
	if d8 == 0 {
		goto bd
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b+200)))
	eb = *(*int32)(unsafe.Add(a, uint32(b+172)))
	ao = ea - eb
	cd = 0
	ec = *(*int32)(unsafe.Add(a, uint32(cc)))
	ed = *(*int32)(unsafe.Add(a, uint32(b+388)))
	ap = cd
	bc = ec - 1
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aq = int32(uint32(bc-ap)>>1) + ap
	ar = *(*int32)(unsafe.Add(a, uint32(ed+aq<<2)))
	if ar == ao {
		ce = aq
		goto bf
	}
	ee = base.B2i32(uint32(ar) < uint32(ao))
	if uint32(ar) < uint32(ao) {
		goto bg
	}
	as = ap
bh:
	if uint32(ar) < uint32(ao) {
		goto bi
	}
	bd = aq - 1
bj:
	if uint32(as) <= uint32(bd) {
		ap = as
		bc = bd
		goto be
	}
	ce = as - 1
bf:
	cf = cd + ce
bk:
	cg = *(*int32)(unsafe.Add(a, uint32(b+320)))
	ch = *(*int32)(unsafe.Add(a, uint32(b+324)))
	J = ch
	at = cg
	d = an
	au = base.B2i32(cg == ch-1)
	f = cb
	g = cf
	goto p
bd:
	d9 = *(*int32)(unsafe.Add(a, uint32(cc)))
	cf = d9 - 1
	goto bk
bg:
	as = aq + 1
	goto bh
bi:
	bd = bc
	goto bj
q:
	if au == 0 {
		goto bl
	}
	if 268435456 <= uint32(J) {
		bS = b
		bT = L
		bU = J
		bV = at
		bW = ak
		bX = au
		bY = f
		bZ = al
		b0 = am
		b1 = g
		b2 = v
		goto a5
	}
	cj = b + 316
	eh = *(*int32)(unsafe.Add(a, uint32(cj)))
	av = cj
	aw = eh
	ax = b + 16
	ay = J << 4
	az = J << 3
	goto r
bl:
	ci = b + 316
	eg = *(*int32)(unsafe.Add(a, uint32(ci)))
	cq = ci
	bf = at
	cr = ak
	bg = eg
	N = al
	D = am
	goto w
s:
	m.StepsLeft = c - 1
	ej = Fn11993(m, ax, aw, ay, az, 4)
	a = m.M
	c = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		i = b
		j = L
		k = J
		l = av
		n = aw
		o = ax
		p = f
		q = ay
		r = az
		s = g
		t = v
		u = 0
		goto a
	}
	be = ej
	goto t
u:
	cl = b + 324
	*(*int32)(unsafe.Add(a, uint32(cl))) = J << 1
	*(*int32)(unsafe.Add(a, uint32(av))) = be
	cm = b + 320
	em = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = cm
	co = em
	cp = cl
	goto v
x:
	cs = bf + 1
	*(*int32)(unsafe.Add(a, uint32(b+320))) = cs
	bh = b + 328
	hz = *(*int64)(unsafe.Add(a, uint32(bh)))
	aA = bg + cs<<3
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(aA)+6)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(aA))) = 21
	*(*uint8)(unsafe.Add(a, uint32(aA)+5)) = uint8(bi)
	dF = 2097152
	*(*uint8)(unsafe.Add(a, uint32(aA)+4)) = uint8(base.B2i32(hz&dF == 0))
	hA = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = hA | dF
	ct = b + 72
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aa = cu
	G = b - -64
	aB = base.B2i32(cu == bi)
	S = ct
	goto y
z:
	if aB != 0 {
		aD = aa
		aE = aB
		goto d
	}
	bj = aa & 63
	if bj != 0 {
		aD = aa
		aE = bj
		goto d
	}
	aC = b + 16
	bk = bj
	goto A
B:
	m.StepsLeft = c - 1
	Fn11977(m, aC, G)
	a = m.M
	c = m.StepsLeft
	cv = 1
	eq = m.G1
	if eq == cv {
		i = b
		j = L
		k = aC
		l = G
		n = bk
		o = S
		p = f
		q = N
		r = D
		s = g
		t = v
		u = cv
		goto a
	}
	goto C
D:
	es = *(*int32)(unsafe.Add(a, uint32(b+72)))
	cw = es
	goto E
F:
	cx = aD + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = cx
	hB = *(*int64)(unsafe.Add(a, uint32(G)))
	dG = 1
	*(*int64)(unsafe.Add(a, uint32(G))) = hB<<(uint(dG)%64) | dG
	bl = cx
	goto G
H:
	m.StepsLeft = c - 1
	Fn11984(m, b)
	a = m.M
	c = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		i = b
		j = L
		k = bl
		l = G
		n = aE
		o = S
		p = f
		q = N
		r = D
		s = g
		t = v
		u = 2
		goto a
	}
	goto I
J:
	cy = L + 1
	ab = cy & 65535
	T = d + 72
	x = cy
	goto K
L:
	m.StepsLeft = c - 1
	Fn12024(m, T, b, 8, 5, 59, ab)
	a = m.M
	c = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		i = b
		j = ab
		k = T
		l = G
		n = x
		o = S
		p = f
		q = N
		r = D
		s = g
		t = v
		u = 3
		goto a
	}
	goto M
N:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+72))
	h = eA
	goto O
P:
	cz = 1
	m.StepsLeft = c - 1
	eC = Fn12126(m, b, h, cz)
	a = m.M
	c = m.StepsLeft
	eD = m.G1
	if eD == cz {
		i = b
		j = ab
		k = T
		l = G
		n = x
		o = h
		p = f
		q = N
		r = D
		s = g
		t = v
		u = 4
		goto a
	}
	U = eC
	goto Q
R:
	aF = ab
	goto S
T:
	if aF != 0 {
		bm = aF
		cA = T
		cB = U
		O = N
		goto X
	}
	eG = *(*int32)(unsafe.Add(a, uint32(U+8)))
	eH = *(*int32)(unsafe.Add(a, uint32(U+12)))
	aG = b + 4
	aH = b + 276
	aI = eH
	aJ = eG
	goto U
V:
	m.StepsLeft = c - 1
	Fn11679(m, aG, aH, aJ, aI, 295)
	a = m.M
	c = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		i = b
		j = aG
		k = aH
		l = aI
		n = x
		o = h
		p = f
		q = aJ
		r = D
		s = g
		t = v
		u = 5
		goto a
	}
	goto W
Y:
	bn = b + 72
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cC == 0 {
		aL = bn
		goto b
	}
	aK = cC - 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = aK
	ac = b - -64
	hC = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = int64(uint64(hC) >> 1)
	if aK == 0 {
		aL = ac
		goto b
	}
	if aK&63 != 0 {
		aL = ac
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b+80)))
	hD = *(*int64)(unsafe.Add(a, uint32(eL+int32(uint32(aK)>>3)-8)))
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = hD
	aL = ac
b:
	aM = *(*int32)(unsafe.Add(a, uint32(b+320)))
	if aM == 0 {
		dp = b
		dq = bm
		dr = aL
		ds = aM
		dt = x
		du = h
		dv = f
		dw = O
		dx = D
		dy = g
		dz = v
		goto a9
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b+316)))
	cD = eM + aM<<3
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cD+4))))
	if eN == 1 {
		goto bm
	}
bn:
	cF = aM - 1
	*(*int32)(unsafe.Add(a, uint32(b+320))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(b+196)))
	ad = cG - 15
	V = cF
	W = cG
	goto Z
bm:
	cE = b + 328
	hE = *(*int64)(unsafe.Add(a, uint32(cE)))
	hF = int64(*(*uint32)(unsafe.Add(a, uint32(cD))))
	*(*int64)(unsafe.Add(a, uint32(cE))) = hE & base.I64_rotl(int64(-2), hF)
	goto bn
aa:
	switch ad {
	case 0, 4:
		aN = ad
		goto af
	case 1, 2, 3:
		bp = ad
		goto e
	default:
	}
	cH = base.B2i32(W != 87)
	if W != 87 {
		bp = cH
		goto e
	}
	bo = cH
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn11984(m, b)
	a = m.M
	c = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		i = b
		j = bo
		k = V
		l = W
		n = x
		o = h
		p = f
		q = O
		r = D
		s = g
		t = v
		u = 6
		goto a
	}
	goto ad
ae:
	cI = b + 188
	eS = *(*int32)(unsafe.Add(a, uint32(cI)))
	eT = *(*int32)(unsafe.Add(a, uint32(b+192)))
	br = cI
	bs = V
	w = eS
	aS = O
	z = eT
	goto f
ag:
	m.StepsLeft = c - 1
	Fn11984(m, b)
	a = m.M
	c = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		i = b
		j = aN
		k = V
		l = W
		n = x
		o = h
		p = f
		q = O
		r = D
		s = g
		t = v
		u = 7
		goto a
	}
	goto ah
ai:
	cJ = 0
	br = aN
	bs = V
	w = cJ
	aS = O
	z = cJ
	goto f
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(b+192)))
	eY = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aO = b + 4
	aP = cK
	bq = 0
	aQ = b + 276
	aR = cK - eY
	goto ak
al:
	m.StepsLeft = c - 1
	Fn11679(m, aO, aQ, aR, 0, 59)
	a = m.M
	c = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		i = b
		j = aO
		k = aP
		l = bq
		n = x
		o = h
		p = f
		q = aQ
		r = aR
		s = g
		t = v
		u = 8
		goto a
	}
	goto am
an:
	cN = aO
	cO = aR
	goto ao
ap:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = 0
	aT = base.B2i32(e3 == 9)
	goto aq
ar:
	if aT != 0 {
		I = bt
		bz = aT
		X = x
		Y = aS
		K = v
		goto h
	}
	cP = b + 96
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ae = cQ
	P = b + 88
	H = cP
	Q = base.B2i32(cQ == 0)
	goto as
at:
	if Q != 0 {
		aV = ae
		goto g
	}
	if ae&63 != 0 {
		aV = ae
		goto g
	}
	aU = b + 16
	goto au
av:
	m.StepsLeft = c - 1
	Fn11977(m, aU, P)
	a = m.M
	c = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		i = b
		j = aU
		k = P
		l = w
		n = x
		o = h
		p = f
		q = H
		r = z
		s = g
		t = Q
		u = 9
		goto a
	}
	goto aw
ax:
	e9 = *(*int32)(unsafe.Add(a, uint32(b+96)))
	cR = e9
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(H))) = aV + 1
	hG = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(P))) = hG << 1
	aW = x & 65535
	goto aA
aB:
	m.StepsLeft = c - 1
	fc = Fn11985(m, b, 38, aW)
	a = m.M
	c = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		i = b
		j = aW
		k = P
		l = w
		n = x
		o = h
		p = f
		q = H
		r = z
		s = g
		t = Q
		u = 10
		goto a
	}
	aX = fc
	goto aC
aD:
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	ff = base.B2i32(bu == 0)
	if bu == 0 {
		ag = ff
		ah = H
		goto c
	}
	af = bu - 1
	*(*int32)(unsafe.Add(a, uint32(b+96))) = af
	cS = b + 88
	hH = *(*int64)(unsafe.Add(a, uint32(cS)))
	*(*int64)(unsafe.Add(a, uint32(cS))) = int64(uint64(hH) >> 1)
	fg = base.B2i32(af == 0)
	if af == 0 {
		ag = fg
		ah = H
		goto c
	}
	cT = af & 63
	if cT != 0 {
		ag = cT
		ah = H
		goto c
	}
	cU = b + 88
	cV = *(*int32)(unsafe.Add(a, uint32(b+104)))
	hI = *(*int64)(unsafe.Add(a, uint32(cV+int32(uint32(af)>>3)-8)))
	*(*int64)(unsafe.Add(a, uint32(cU))) = hI
	ag = cU
	ah = cV
c:
	fh = *(*int32)(unsafe.Add(a, uint32(f)))
	bv = fh - 15
	switch bv {
	case 0, 4:
	default:
		I = aX
		bz = bv
		X = ag
		Y = ah
		K = Q
		goto h
	}
	bw = bv
	bx = ag
	by = ah
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn11984(m, b)
	a = m.M
	c = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		i = b
		j = aX
		k = bw
		l = w
		n = bx
		o = h
		p = f
		q = by
		r = z
		s = g
		t = Q
		u = 11
		goto a
	}
	goto aG
aH:
	aY = bz
	goto aI
aJ:
	cW = 0
	m.StepsLeft = c - 1
	Fn12163(m, b, g, aY, cW, cW)
	a = m.M
	c = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		i = b
		j = I
		k = aY
		l = w
		n = X
		o = h
		p = f
		q = Y
		r = z
		s = g
		t = K
		u = 12
		goto a
	}
	goto aK
aL:
	fo = *(*int32)(unsafe.Add(a, uint32(b+196)))
	aZ = base.B2i32(fo != 9)
	goto aM
aN:
	cX = fp
	goto aO
aP:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 13) != 0 {
		goto bo
	}
bp:
	fs = m.G1
	if fs == 0 {
		goto bq
	}
	goto aQ
bo:
	m.StepsLeft = c - 1
	Fn11984(m, b)
	a = m.M
	c = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		i = b
		j = I
		k = aZ
		l = w
		n = X
		o = h
		p = f
		q = Y
		r = z
		s = g
		t = K
		u = 13
		goto a
	}
	goto bp
bq:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ai = cZ
	bC = X
	bD = cY
	bE = Y
	aj = cY - cZ
	goto aX
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	fu = *(*int32)(unsafe.Add(a, uint32(b+172)))
	fv = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bB = bA
	a0 = b + 276
	a1 = b + 4
	a2 = bA - fu
	a3 = fv - bA
	goto aS
aT:
	m.StepsLeft = c - 1
	Fn11679(m, a1, a0, a2, a3, 296)
	a = m.M
	c = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		i = b
		j = I
		k = bB
		l = w
		n = a0
		o = h
		p = a1
		q = a2
		r = z
		s = a3
		t = K
		u = 14
		goto a
	}
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	c0 = b + 188
	c1 = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	c2 = c1
	c3 = c0
	goto aW
aY:
	m.StepsLeft = c - 1
	Fn12147(m, b, h, 0)
	a = m.M
	c = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		i = b
		j = I
		k = ai
		l = w
		n = bC
		o = h
		p = bD
		q = bE
		r = z
		s = aj
		t = K
		u = 15
		goto a
	}
	goto aZ
a0:
	c4 = b + 28
	fC = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = fC + 1
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5
	bF = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bF - ai
	bG = *(*int32)(unsafe.Add(a, uint32(b+172)))
	c6 = ai - bG
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = c6
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(b+188)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bF - c7
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c7 - bG
	if w != 0 {
		goto br
	}
	c8 = 0
bs:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = c8
	if w != 0 {
		goto bt
	}
	c9 = 0
bu:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = c9
	fD = *(*int32)(unsafe.Add(a, uint32(b)))
	hJ = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d))) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = hM
	a4 = fD
	a5 = d + 24
	a6 = d + 16
	a7 = c5
	a8 = d + 8
	bH = bF
	goto a1
br:
	c8 = z - w
	goto bs
bt:
	c9 = w - bG
	goto bu
a2:
	a9 = 0
	fF = m.G1
	if fF == 2 {
		goto bv
	}
	ba = a4
	bI = a7
	bJ = a9
	bK = a5
	bL = a6
	bM = a8
	bN = d
	bO = h
	bP = I
	da = a9
bw:
	fU = m.G1
	if fU == 2 {
		goto bx
	}
	db = a9
by:
	f1 = m.G1
	if f1 == 0 {
		goto bz
	}
	R = da
	dd = a9
bA:
	f2 = m.G1
	if f2 == 0 {
		goto bB
	}
bC:
	f4 = m.G1
	dg = 0
	if base.B2i32(f4 == dg)|base.B2i32(db == dg) != 0 {
		goto bD
	}
	dh = R
bE:
	C = dh
bF:
	f7 = m.G1
	if f7 == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gi = m.G1
	if gi == 1 {
		i = a4
		j = I
		k = a5
		l = a6
		n = a7
		o = h
		p = a8
		q = bH
		r = z
		s = aj
		t = K
		u = 16
		goto a
	}
	bR = di
	goto a3
bv:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 40
	fJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(E)))
	fL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(E)+24))
	fQ = *(*int32)(unsafe.Add(a, uint32(E)+28))
	fR = *(*int32)(unsafe.Add(a, uint32(E)+32))
	fS = *(*int32)(unsafe.Add(a, uint32(E)+36))
	fT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ba = fK
	bI = fT
	bJ = fL
	bK = fM
	bL = fN
	bM = fO
	bN = fP
	bO = fQ
	bP = fR
	da = fS
	goto bw
bH:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bM
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = bN
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = bO
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = bP
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = R
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 40
	di = 0
	goto i
bx:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	db = f0
	goto by
bz:
	dc = *(*int32)(unsafe.Add(a, uint32(ba)))
	R = dc
	dd = base.B2i32(dc == 0)
	goto bA
bB:
	if dd != 0 {
		goto j
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(R+8)))
	de = f3 - bQ
	df = R + bQ
	bb = (-12 - df) & 3
	if uint32(de) < uint32(bb) {
		goto j
	}
	if !(uint32(de-bb) < 48) {
		*(*int32)(unsafe.Add(a, uint32(R+8))) = bb + bQ + 48
		C = bb + (df + 12)
		goto bF
	}
j:
	goto bC
bD:
	m.StepsLeft = c - 1
	f5 = Fn11613(m, ba, 48, 4)
	a = m.M
	c = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bH
	}
	dh = f5
	goto bE
bG:
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = bP
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = bO
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bI
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(bJ)
	f8 = 150
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(f8)
	hN = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(bL)))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = hQ
	di = C
	goto i
a4:
	m.G0 = d + 80
	m.StepsLeft = c
	return bR
a6:
	dj = 0
	gl = m.G1
	if gl == 2 {
		goto bI
	}
	dk = dj
bJ:
	gt = m.G1
	if gt == 2 {
		goto bK
	}
	dl = dj
bL:
	gA = m.G1
	if gA == 0 {
		goto bM
	}
	b3 = dk
bN:
	gC = m.G1
	dm = 0
	if base.B2i32(gC == dm)|base.B2i32(dl == dm) != 0 {
		goto bO
	}
bP:
	gF = m.G1
	if gF == 0 {
		goto bQ
	}
bR:
	gQ = m.G1
	if gQ == 1 {
		i = bS
		j = bT
		k = bU
		l = bV
		n = bW
		o = bX
		p = bY
		q = bZ
		r = b0
		s = b1
		t = b2
		u = 17
		goto a
	}
	goto a7
bI:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	dk = gs
	goto bJ
bS:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	do = 4
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + do
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = b3
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + do
	goto bR
bK:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	dl = gz
	goto bL
bM:
	gB = *(*int32)(unsafe.Add(a, _consts[65]))
	b3 = gB
	goto bN
bO:
	dn = 1
	m.StepsLeft = c - 1
	gD = Fn12683(m, 25393709, 33, dn, b3)
	a = m.M
	c = m.StepsLeft
	gE = m.G1
	if gE == dn {
		goto bS
	}
	goto bP
bQ:
	m.StepsLeft = c - 1
	Fn12530(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	dA = 0
	gT = m.G1
	if gT == 2 {
		goto bT
	}
	dB = dA
bU:
	g0 = m.G1
	if g0 == 2 {
		goto bV
	}
	dC = dA
bW:
	g7 = m.G1
	if g7 == 0 {
		goto bX
	}
	b4 = dB
bY:
	g9 = m.G1
	dD = 0
	if base.B2i32(g9 == dD)|base.B2i32(dC == dD) != 0 {
		goto bZ
	}
b0:
	hc = m.G1
	if hc == 0 {
		goto b1
	}
b2:
	hn = m.G1
	if hn == 1 {
		i = dp
		j = dq
		k = dr
		l = ds
		n = dt
		o = du
		p = dv
		q = dw
		r = dx
		s = dy
		t = dz
		u = 18
		goto a
	}
	goto bb
bT:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	dB = gZ
	goto bU
b3:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	dE = 4
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + dE
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = b4
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + dE
	goto b2
bV:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 4
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	dC = g6
	goto bW
bX:
	g8 = m.G0
	Z = g8 - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 8071
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 25222178
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 25299229
	*(*int32)(unsafe.Add(a, uint32(Z))) = 25342441
	b4 = Z
	goto bY
bZ:
	m.StepsLeft = c - 1
	ha = Fn12677(m, 28479280, 25402588, b4)
	a = m.M
	c = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		goto b3
	}
	goto b0
b1:
	m.StepsLeft = c - 1
	Fn12530(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	base.Wasm_trap_unreachable()
	for {
	}
}
