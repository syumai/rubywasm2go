package p103

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p93"
	"unsafe"
)

func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ci, cj, ck, cl, cm, u, cn, co, cp, cq, cr, cs, ct, cu, W int32
	var I, d, bA, bB, aN, aO, z, cv, cw, cx, cy, cz, cA, cB, g, cC int32
	var cD, aP, c, X, cE, bC, bD, bE, cF, cG, aQ, cH, cI, Y, aR, cJ int32
	var bF, Z, A, aS, e, cK, aT, cL, cM, aU, cN, bG, cO, bH, cP, aa int32
	var aV, h, cQ, cR, cS, r, cT, J, cU, cV, bI, bJ, aW, ab, s, cW int32
	var ac, aX, aY, cX, cY, cZ, bK, c0, bL, bM, c1, C, c2, f, ad, c3 int32
	var c4, c5, ae, c6, c7, bN, aZ, bO, c8, c9, da, af, ag, db, bP, dc int32
	var dd, de, df, dg, a0, dh, di, dj, ah, ai, bQ, dk, dl, dm, dn, do int32
	var dp, dq, bR, dr, ds, bS, K, dt, bT, du, dv, a1, dw, dx, dy, dz int32
	var bU, dA, dB, bV, a2, dC, dD, dE, dF, dG, dH, a3, dI, dJ, dK, bW int32
	var dL, aj, dM, ak, dN, dO, bX, a4, bY, dP, dQ, dR, al, L, dS, a5 int32
	var dT, dU, dV, dW, dX, N, dY, dZ, d0, d1, d2, t, O, v, bZ, D int32
	var d3, d4, d5, d6, d7, d8, d9, P, ea, Q, eb, ec, a6, a7, ed, b0 int32
	var ee, ef, E, eg, b1, eh, w, R, ei, ej, ek, b2, el, em, b3, en int32
	var a8, eo, ep, am, eq, er, es, b4, b5, et, S, an, ao, eu, ev, ew int32
	var ap, aq, ar, as, ex, ey, ez, eA, eB, eC, T, eD, eE, eF, at, eG int32
	var a9, eH, au, ba, eI, bb, eJ, eK, eL, eM, eN, bc, eO, eP, eQ, av int32
	var b6, b7, eR, eS, eT, eU, eV, eW, eX, aw, eY, eZ, bd, x, ax, e0 int32
	var b8, e1, e2, F, e3, e4, ay, e5, e6, az, aA, e7, b9, e8, e9, U int32
	var G, fa, fb, aB, fc, fd, fe, be, bf, ff, bg, bh, bi, bj, fg, fh int32
	var fi, fj, fk, fl, bk, fm, fn, fo, ca, fp, cb, cc, V, H, fq, aC int32
	var fr, cd, aD, ce, cf, fs, ft, bl, cg, aE, aF, aG, fu, fv, fw, bm int32
	var fx, bn, bo, bp, bq, br, fy, fz, fA, ch, bs, aH, aI, aJ, aK, fB int32
	var aL, fC, fD, fE, bt, fF, aM, bu, bv, bw, bx, by, bz, fG, fH, fI int32
	var i, j, k, l, n, o, p, q, fJ, fK, fL, fM, fN, fO, y, fP int32
	var fQ, fR int32
	var fS int64
	_ = ej
	B = 0
	ci = m.G1
	if ci == 2 {
		goto l
	}
	W = l0
	I = l1
	d = l2
	bA = B
	bB = B
	aN = B
	aO = B
	z = B
m:
	cv = m.G1
	if cv == 2 {
		goto n
	}
	g = B
o:
	cC = m.G1
	if cC == 0 {
		goto p
	}
	c = bA
	X = bB
q:
	cE = m.G1
	bC = 0
	if base.B2i32(cE == bC)|base.B2i32(g == bC) != 0 {
		goto r
	}
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	Z = W
	A = X
	aS = aN
	e = aO
u:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
w:
	cM = m.G1
	if cM == 0 {
		goto x
	}
	aa = Z
	aV = I
	h = aS
y:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	r = aa
A:
	cT = m.G1
	if cT != 0 {
		goto B
	}
	J = r & 3
C:
	cU = m.G1
	if cU == 0 {
		goto D
	}
	aW = J
	ab = A
	s = z
E:
	cW = m.G1
	if cW == 0 {
		goto F
	}
	aY = aW
G:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
I:
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	bK = aY
K:
	c0 = m.G1
	if c0 == 0 {
		goto L
	}
	f = bK
	ad = ab
M:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
O:
	c5 = m.G1
	if c5 != 0 {
		goto P
	}
	ae = base.B2i32(d == 0)
Q:
	c6 = m.G1
	if c6 == 0 {
		goto R
	}
	af = ae
	ag = ad
S:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 5) != 0 {
		goto T
	}
	aj = af
U:
	dM = m.G1
	if dM != 0 {
		goto V
	}
	ak = base.B2i32(aj != 2)
W:
	dN = m.G1
	if dN == 0 {
		goto X
	}
	al = aj
	L = ak
Y:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
	a9 = al
aa:
	eH = m.G1
	if eH == 0 {
		cc = a9
		V = L
		H = 3
		goto ab
	}
	au = a9
	ba = L
ac:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 7) != 0 {
		goto ad
	}
	cb = h
ae:
	cc = au
	V = ba
	H = cb
ab:
	fq = m.G1
	if fq == 0 {
		goto af
	}
	aE = cc
	aF = d
	aG = e
ag:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(g == 8) != 0 {
		goto ah
	}
	bm = aE
ai:
	fx = m.G1
	if fx == 0 {
		bs = bm
		aH = aF
		aI = V
		aJ = H
		aK = aG
		goto f
	}
	bn = bm
	bo = aF
	bp = V
	bq = H
	br = aG
aj:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(g == 9) != 0 {
		goto ak
	}
	ch = bn
al:
	bs = ch
	aH = bo
	aI = bp
	aJ = bq
	aK = br
f:
	fB = m.G1
	if fB == 0 {
		goto am
	}
	aL = bs
an:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(g == 10) != 0 {
		goto ao
	}
	bt = aL
ap:
	fF = m.G1
	if fF == 0 {
		goto aq
	}
	aM = bt
	bu = f
	bv = aH
	bw = aI
	bx = aJ
	by = aK
	bz = s
g:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(g == 11) != 0 {
		goto ar
	}
as:
	fI = m.G1
	if fI == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 32
	cm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	co = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	W = cn
	I = cu
	d = co
	bA = cp
	bB = cq
	aN = cr
	aO = cs
	z = ct
	goto m
a:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = q
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = p
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 32
	m.StepsLeft = b
	return 0
n:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	g = cB
	goto o
p:
	cD = m.G0
	aP = cD - 48
	m.G0 = aP
	c = aP
	X = aP + 40
	goto q
r:
	bD = 0
	bE = 1
	m.StepsLeft = b - 1
	Fn555(m, X, W, bD, bE)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == bE {
		i = W
		j = I
		k = d
		l = X
		n = aN
		o = aO
		p = z
		q = bD
		goto a
	}
	goto s
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aQ
	cH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cH
	if d == 0 {
		goto au
	}
	Y = d
av:
	aR = 32
	cJ = base.B2i32(uint32(aR) < uint32(Y))
	if uint32(aR) < uint32(Y) {
		goto aw
	}
	bF = aR
ax:
	Z = bF
	A = c + 40
	aS = cJ
	e = aQ
	goto u
au:
	cI = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	Y = cI * 9
	goto av
aw:
	bF = Y
	goto ax
v:
	aT = 1
	m.StepsLeft = b - 1
	Fn555(m, A, I, Z, aT)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == aT {
		i = Z
		j = I
		k = d
		l = A
		n = aS
		o = e
		p = z
		q = aT
		goto a
	}
	goto w
x:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aU
	cN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cN
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	bH = 9
	cP = base.I32_div_u_s((bG+cO)*bH+8, bH)
	aa = cP
	aV = bG
	h = aU
	goto y
z:
	m.StepsLeft = b - 1
	cR = Fn556(m, aa)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		i = aa
		j = aV
		k = d
		l = A
		n = h
		o = e
		p = z
		q = 2
		goto a
	}
	r = cR
	goto A
B:
	J = aV
	goto C
D:
	if J != 0 {
		aM = r
		bu = J
		bv = d
		bw = A
		bx = h
		by = e
		bz = z
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(r)))
	if cV&31 != 12 {
		aM = r
		bu = J
		bv = d
		bw = A
		bx = h
		by = e
		bz = z
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bJ = bI & -2
	aW = bJ
	ab = bJ
	s = bI
	goto E
F:
	ac = aW
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 17222656 {
		bK = ac
		goto K
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	if aX != 0 {
		ac = aX
		goto ay
	}
	aY = aX
	goto G
H:
	m.StepsLeft = b - 1
	Fn4999(m, ab, 17222656)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		i = r
		j = aY
		k = d
		l = ab
		n = h
		o = e
		p = s
		q = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bL = r + 20
	bM = s & 1
	if bM == 0 {
		goto az
	}
	C = bL
aA:
	c2 = 1
	*(*uint16)(unsafe.Add(a, uint32(C)+12)) = uint16(c2)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	f = C
	ad = bM
	goto M
az:
	c1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	C = c1
	goto aA
N:
	m.StepsLeft = b - 1
	Fn574(m, f, e, h)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		i = r
		j = f
		k = d
		l = ad
		n = h
		o = e
		p = s
		q = 4
		goto a
	}
	goto O
P:
	ae = r
	goto Q
R:
	if ae != 0 {
		bn = ae
		bo = d
		bp = ad
		bq = h
		br = e
		goto aj
	}
	c7 = m.G0
	bN = 16
	aZ = c7 - bN
	m.G0 = aZ
	m.StepsLeft = b - 1
	bO = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = bO
	c8 = *(*int32)(unsafe.Add(a, uint32(bO+28)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+8)))
	m.G0 = aZ + bN
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	af = c9
	ag = da
	goto S
T:
	bP = 0
	dc = m.G1
	if dc == 2 {
		goto aB
	}
	ah = af
	ai = ag
	bQ = bP
aC:
	dk = m.G1
	if dk == 2 {
		goto aD
	}
	bR = bP
aE:
	dr = m.G1
	if dr == 0 {
		goto aF
	}
	K = bQ
aG:
	dt = m.G1
	bT = 0
	if base.B2i32(dt == bT)|base.B2i32(bR == bT) != 0 {
		goto aH
	}
	a1 = ah
aI:
	dw = m.G1
	if dw == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dL = m.G1
	if dL == 1 {
		i = af
		j = f
		k = d
		l = ag
		n = h
		o = e
		p = s
		q = 5
		goto a
	}
	aj = bW
	goto U
aB:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(a0)))
	di = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	ah = dh
	ai = di
	bQ = dj
	goto aC
aK:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ah
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = K
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	bW = 0
	goto h
aD:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bR = dq
	goto aE
aF:
	ds = m.G0
	bS = ds - 16
	m.G0 = bS
	K = bS
	goto aG
aH:
	m.StepsLeft = b - 1
	du = Fn5004(m, ah, 19480624)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aK
	}
	a1 = du
	goto aI
aJ:
	if ai == 3249 {
		goto aL
	}
	dz = *(*int32)(unsafe.Add(a, uint32(a1+24)))
	bU = *(*int32)(unsafe.Add(a, uint32(dz+48)))
	if bU == 0 {
		a2 = 2
		goto i
	}
	m.StepsLeft = b - 1
	dA = Fn9902(m, bU, ai, K+12)
	a = m.M
	b = m.StepsLeft
	dB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if dA != 0 {
		goto aM
	}
	bV = 2
aN:
	a2 = bV
i:
	m.G0 = K + 16
	bW = a2
	goto h
aL:
	dx = *(*int32)(unsafe.Add(a, uint32(a1+24)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+52)))
	a2 = dy
	goto i
aM:
	bV = dB
	goto aN
V:
	ak = ag
	goto W
X:
	if ak != 0 {
		au = aj
		ba = ak
		goto ac
	}
	dO = m.G0
	bX = 16
	a4 = dO - bX
	m.G0 = a4
	m.StepsLeft = b - 1
	bY = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = bY
	dP = *(*int32)(unsafe.Add(a, uint32(bY+28)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+8)))
	m.G0 = a4 + bX
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	al = dQ
	L = dR
	goto Y
Z:
	a5 = 0
	dT = m.G1
	if dT == 2 {
		goto aO
	}
	t = al
	O = L
	v = 7
	bZ = a5
	D = a5
aP:
	d3 = m.G1
	if d3 == 2 {
		goto aQ
	}
	P = a5
aR:
	ea = m.G1
	if ea != 0 {
		goto aS
	}
	Q = base.B2i32(t == 0)
aT:
	eb = m.G1
	if eb == 0 {
		goto aU
	}
	a7 = Q
aV:
	ed = m.G1
	b0 = 0
	if base.B2i32(ed == b0)|base.B2i32(P == b0) != 0 {
		goto aW
	}
	E = a7
aX:
	eg = m.G1
	if eg == 0 {
		goto aY
	}
	w = t
	R = D
aZ:
	ei = m.G1
	if ei|R == 0 {
		goto a0
	}
	ek = m.G1
	if w != 0 {
		goto a1
	}
	b2 = 1
a2:
	if b2 != 0 {
		goto a3
	}
	am = w
a4:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(P == 2) != 0 {
		goto a5
	}
	b4 = am
a6:
	b5 = b4
a7:
	et = m.G1
	if et == 0 {
		goto a8
	}
	S = b5
	an = E
	ao = R
d:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(P == 3) != 0 {
		goto a9
	}
ba:
	ew = m.G1
	if ew == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eG = m.G1
	if eG == 1 {
		i = al
		j = f
		k = d
		l = L
		n = h
		o = e
		p = s
		q = 6
		goto a
	}
	a9 = at
	goto aa
aO:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 20
	dX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(N)))
	dZ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	t = dY
	O = d2
	v = dZ
	bZ = d0
	D = d1
	goto aP
c:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = as
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ap
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = ar
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 20
	at = 0
	goto b
aQ:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	P = d9
	goto aR
aS:
	Q = bZ
	goto aT
aU:
	if Q != 0 {
		S = t
		an = Q
		ao = D
		goto d
	}
	if t&3 != 0 {
		S = t
		an = Q
		ao = D
		goto d
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	a6 = ec & 8
	if a6 != 0 {
		S = t
		an = a6
		ao = D
		goto d
	}
	a7 = a6
	goto aV
aW:
	m.StepsLeft = b - 1
	ee = Fn5004(m, t, 19480624)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		ap = t
		aq = a7
		ar = D
		as = 0
		goto c
	}
	E = ee
	goto aX
aY:
	b1 = *(*int32)(unsafe.Add(a, uint32(E+24)))
	if O != 3249 {
		eh = *(*int32)(unsafe.Add(a, uint32(b1+48)))
		w = eh
		R = base.B2i32(v != 2)
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b1+52))) = v
	at = v
	goto b
a0:
	if w == 0 {
		b5 = w
		goto a7
	}
	m.StepsLeft = b - 1
	ej = Fn9905(m, w, O)
	a = m.M
	b = m.StepsLeft
	at = v
	goto b
a1:
	b2 = ek
	goto a2
a3:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(P == 1) != 0 {
		goto bc
	}
	a8 = w
bd:
	eo = m.G1
	if eo == 0 {
		goto be
	}
bf:
	am = a8
	goto a4
bc:
	m.StepsLeft = b - 1
	em = Fn9897(m, 0)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	en = m.G1
	if en == b3 {
		ap = w
		aq = E
		ar = R
		as = b3
		goto c
	}
	a8 = em
	goto bd
be:
	ep = *(*int32)(unsafe.Add(a, uint32(E+24)))
	*(*int32)(unsafe.Add(a, uint32(ep+48))) = a8
	goto bf
a5:
	m.StepsLeft = b - 1
	er = Fn9903(m, am, O, v)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		ap = am
		aq = E
		ar = R
		as = 2
		goto c
	}
	b4 = er
	goto a6
a8:
	at = v
	goto b
a9:
	m.StepsLeft = b - 1
	Fn5099(m, S, 16807536, 0)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		ap = S
		aq = an
		ar = ao
		as = 3
		goto c
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	bb = 0
	eJ = m.G1
	if eJ == 2 {
		goto bg
	}
	av = au
	b6 = bb
	b7 = bb
bh:
	eR = m.G1
	if eR == 2 {
		goto bi
	}
	aw = bb
bj:
	eY = m.G1
	if eY == 0 {
		goto bk
	}
	x = b6
	ax = b7
bl:
	e0 = m.G1
	b8 = 0
	if base.B2i32(e0 == b8)|base.B2i32(aw == b8) != 0 {
		goto bm
	}
	F = av
bn:
	e3 = m.G1
	if e3 == 0 {
		goto bo
	}
	ay = ax
bp:
	e5 = m.G1
	if e5 == 0 {
		goto bq
	}
	az = F
	aA = x
br:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(aw == 1) != 0 {
		goto bs
	}
bt:
	e9 = m.G1
	if e9 == 0 {
		goto bu
	}
	U = az
	G = aA
bv:
	fa = m.G1
	if fa == 0 {
		goto bw
	}
	aB = U
bx:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aw == 2) != 0 {
		goto by
	}
bz:
	fe = m.G1
	if fe == 0 {
		goto bA
	}
	be = aB
	bf = G
j:
	ff = m.G1
	if ff == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fp = m.G1
	if fp == 1 {
		i = au
		j = f
		k = d
		l = ba
		n = h
		o = e
		p = s
		q = 7
		goto a
	}
	cb = ca
	goto ae
bg:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 12
	eN = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(bc)))
	eP = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	av = eO
	b6 = eQ
	b7 = eP
	goto bh
e:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = bj
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bg
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bi
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 12
	ca = 0
	goto k
bi:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aw = eX
	goto bj
bk:
	eZ = m.G0
	bd = eZ - 32
	m.G0 = bd
	x = bd
	ax = bd + 28
	goto bl
bm:
	m.StepsLeft = b - 1
	e1 = Fn7348(m, av, ax)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		bg = av
		bh = x
		bi = ax
		bj = 0
		goto e
	}
	F = e1
	goto bn
bo:
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ay = base.B2i32(e4 == 0)
	goto bp
bq:
	if ay != 0 {
		U = F
		G = x
		goto bv
	}
	if 4294934527 < uint32(F) {
		be = F
		bf = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = F
	e6 = *(*int32)(unsafe.Add(a, _consts[1]))
	az = e6
	aA = x + 16
	goto br
bs:
	m.StepsLeft = b - 1
	Fn4959(m, az, 16977963, aA)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	e8 = m.G1
	if e8 == b9 {
		bg = az
		bh = aA
		bi = ay
		bj = b9
		goto e
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	if uint32(U) < 65536 {
		be = U
		bf = G
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U
	fb = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = fb
	goto bx
by:
	m.StepsLeft = b - 1
	Fn4959(m, aB, 16978016, G)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		bg = aB
		bh = G
		bi = ay
		bj = 2
		goto e
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	m.G0 = bf + 32
	ca = be & 65535
	goto k
af:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aC == 0 {
		bs = aC
		aH = d
		aI = V
		aJ = H
		aK = e
		goto f
	}
	fr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cd = fr*-9 + d
	if 10 <= uint32(aC) {
		goto bC
	}
	bl = cd
	cg = e
bD:
	aE = bl + 8
	aF = bl
	aG = cg
	goto ag
bC:
	aD = aC
	ce = cd
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = ce - 1
	fs = base.B2i32(99 < uint32(aD))
	ft = base.I32_div_u_s(aD, int32(10))
	if 99 < uint32(aD) {
		aD = ft
		ce = cf
		goto bE
	}
	bl = cf
	cg = fs
	goto bD
ah:
	m.StepsLeft = b - 1
	fv = Fn654(m, f, H, aE)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		i = aE
		j = f
		k = aF
		l = V
		n = H
		o = aG
		p = s
		q = 8
		goto a
	}
	bm = fv
	goto ai
ak:
	m.StepsLeft = b - 1
	fz = Fn672(m, f, 0)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		i = bn
		j = f
		k = bo
		l = bp
		n = bq
		o = br
		p = s
		q = 9
		goto a
	}
	ch = fz
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	fS = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fS
	aL = c + 8
	goto an
ao:
	m.StepsLeft = b - 1
	fD = Fn646(m, aL)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		i = aL
		j = f
		k = aH
		l = aI
		n = aJ
		o = aK
		p = s
		q = 10
		goto a
	}
	bt = fD
	goto ap
aq:
	m.G0 = c + 48
	m.StepsLeft = b
	return bt
ar:
	m.StepsLeft = b - 1
	Fn5000(m, aM, 16852811)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		i = aM
		j = bu
		k = bv
		l = bw
		n = bx
		o = by
		p = bz
		q = 11
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1355(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bg, b, A, ap, bh, B, aq, ar, bi, g, s, h, C, S, D, t int32
	var bj, T, as, U, bk, bl, i, bm, bn, bo, bp, bq, br, bs, bt, j int32
	var E, V, W, at, bu, bv, bw, au, av, aw, bx, ax, by, ay, az, aA int32
	var bz, X, bA, bB, aB, aC, aD, aE, bC, bD, bE, aF, u, bF, bG, bH int32
	var bI, bJ, aG, bK, aH, bL, F, bM, aI, aJ, aK, bN, aL, aM, bO, G int32
	var aN, Y, aO, bP, Z, aP, aa, aQ, ab, bQ, bR, z, bS, bT, aR, bU int32
	var bV, ac, bW, bX, ad, aS, bY, aT, bZ, k, v, l, H, ae, I, w int32
	var b0, af, aU, ag, b1, b2, n, b3, b4, b5, b6, b7, b8, b9, ca, o int32
	var J, ah, ai, aV, cb, cc, cd, aW, aX, aY, ce, aZ, cf, d, cg, ch int32
	var K, ci, L, a0, cj, a1, a2, N, a3, O, ck, cl, e, a4, cm, p int32
	var x, P, aj, Q, y, cn, ak, a5, al, co, cp, q, cq, cr, cs, ct int32
	var cu, cv, cw, cx, r, R, am, an, a6, cy, cz, cA, a7, a8, a9, cB int32
	var ba, cC, f, cD, ao int32
	var bb, bc, cE, cF, cG, cH, cI, bd, cJ, be, cK, cL, cM, cN, cO, cP int64
	var bf, cQ, cR, cS, cT, cU, cV int64
	bg = m.G0
	b = bg - 80
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	ap = A - 24
	bh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bh != 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if bL != 0 {
		K = 0
		goto b
	}
	F = l0 + 112
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if bM == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bN
	cJ = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aK <= aL {
		K = 1
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if aM == bO {
		goto l
	}
	ad = aM
	aS = aL
m:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = ad + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = aK
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bY
	cK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = cK
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aT == bZ {
		goto n
	}
	d = aT
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = d + 40
	*(*int32)(unsafe.Add(a, uint32(d))) = 8
	cg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cg
	cL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = cO
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	K = base.B2i32(ch == 0)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = K
	cP = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = ci + L
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = a0 + L
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cj - L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = l0 + 112
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if 0 <= base.I32_extend8_s(N) {
		O = L
		goto c
	}
	if N&224 == 192 {
		O = 2
		goto c
	}
	if N&240 == 224 {
		O = 3
		goto c
	}
	if N&248 == 240 {
		goto p
	}
	a3 = 0
q:
	O = a3
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = O + a2
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	ck = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ck
	cQ = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	cl = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cl
	cR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = cR
	e = l0 + 148
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if a4 == cm {
		goto r
	}
	f = a4
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 40
	*(*int32)(unsafe.Add(a, uint32(f))) = 17
	cS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = cV
	cD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cD
	ao = 1
d:
	m.G0 = b + 80
	m.StepsLeft = c
	return ao
a:
	ao = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
j:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	B = A - 12
	bc = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bc
	aq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ar == bi {
		goto u
	}
	ay = ar
v:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aA = 40
	bz = base.I32_div_s(ay-az, aA)
	X = A - 16
	bA = *(*int32)(unsafe.Add(a, uint32(X)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aB = bA - bB
	aC = (bz - aB) * aA
	if aC != 0 {
		goto w
	}
x:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aF = 40
	u = bC + (bD-bE)*aF
	cE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = cH
	bF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = bF
	*(*int32)(unsafe.Add(a, uint32(u))) = 16
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bG + aF
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	bI = *(*int32)(unsafe.Add(a, uint32(A-4)))
	cI = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cI
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	aG = 8
	m.StepsLeft = c - 1
	bK = Fn1364(m, l0, bI, bH, aG, b+aG)
	a = m.M
	c = m.StepsLeft
	if bK == 0 {
		goto a
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = aH
	K = aH
	goto b
u:
	g = l0 + 136
	s = l0 + 144
	h = l0 + 148
	C = l0 + 140
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != bj {
		j = S
		E = t
		V = D
		goto f
	}
	if S != D {
		j = S
		E = t
		V = D
		goto f
	}
	T = 1
	as = (D - t) << (uint(T) % 32)
	if uint32(as) <= uint32(T) {
		goto y
	}
	U = as
z:
	if t != 0 {
		goto A
	}
	m.StepsLeft = c - 1
	bl = Fn12589(m, U)
	a = m.M
	c = m.StepsLeft
	i = bl
B:
	if i == 0 {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i + (bm - bn)
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + (bo - bp)
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i + (bq-br)<<1
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	j = bs
	E = i
	V = bt
f:
	if j == V {
		goto D
	}
E:
	ax = 1
F:
	if ax == 0 {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = by
	goto v
y:
	U = T
	goto z
A:
	m.StepsLeft = c - 1
	bk = Fn12595(m, t, U)
	a = m.M
	c = m.StepsLeft
	i = bk
	goto B
C:
	ax = 0
	goto F
D:
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if j == W {
		goto G
	}
	at = j - W
	if at != 0 {
		goto H
	}
I:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	au = bv
	av = bu
	aw = bw
J:
	*(*int32)(unsafe.Add(a, uint32(h))) = aw - au + av
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	goto E
G:
	au = j
	av = E
	aw = j
	goto J
H:
	base.MemoryCopy(m, E, W, at)
	goto I
w:
	aD = 40
	aE = az + aB*aD
	base.MemoryCopy(m, aE+aD, aE, aC)
	goto x
k:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16785212
	bd = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bd
	aJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aJ
	ao = aI
	goto d
l:
	G = l0 + 160
	aN = l0 + 168
	Y = l0 + 164
	aO = 0
	bP = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	aP = bP - Z
	if 1073741822 < aP {
		ac = aO
		goto g
	}
	aa = 1
	aQ = aP << (uint(aa) % 32)
	if uint32(aQ) <= uint32(aa) {
		goto K
	}
	ab = aQ
L:
	if Z != 0 {
		goto M
	}
	m.StepsLeft = c - 1
	bR = Fn12589(m, ab)
	a = m.M
	c = m.StepsLeft
	z = bR
N:
	if z == 0 {
		ac = aO
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aN)))
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = z + (bS - bT)
	aR = 1
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = z + (bU-bV)<<(uint(aR)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = z
	ac = aR
g:
	if ac == 0 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	ad = bX
	aS = bW
	goto m
K:
	ab = aa
	goto L
M:
	m.StepsLeft = c - 1
	bQ = Fn12595(m, Z, ab)
	a = m.M
	c = m.StepsLeft
	z = bQ
	goto N
n:
	k = l0 + 136
	v = l0 + 144
	l = l0 + 148
	H = l0 + 140
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != b0 {
		o = ae
		J = w
		ah = I
		goto h
	}
	if ae != I {
		o = ae
		J = w
		ah = I
		goto h
	}
	af = 1
	aU = (I - w) << (uint(af) % 32)
	if uint32(aU) <= uint32(af) {
		goto O
	}
	ag = aU
P:
	if w != 0 {
		goto Q
	}
	m.StepsLeft = c - 1
	b2 = Fn12589(m, ag)
	a = m.M
	c = m.StepsLeft
	n = b2
R:
	if n == 0 {
		goto S
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n + (b3 - b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + (b5 - b6)
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(H))) = n + (b7-b8)<<1
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	o = b9
	J = n
	ah = ca
h:
	if o == ah {
		goto T
	}
U:
	aZ = 1
V:
	if aZ == 0 {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	d = cf
	goto o
O:
	ag = af
	goto P
Q:
	m.StepsLeft = c - 1
	b1 = Fn12595(m, w, ag)
	a = m.M
	c = m.StepsLeft
	n = b1
	goto R
S:
	aZ = 0
	goto V
T:
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if o == ai {
		goto W
	}
	aV = o - ai
	if aV != 0 {
		goto X
	}
Y:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	aW = cc
	aX = cb
	aY = cd
Z:
	*(*int32)(unsafe.Add(a, uint32(l))) = aY - aW + aX
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ce
	goto U
W:
	aW = o
	aX = J
	aY = o
	goto Z
X:
	base.MemoryCopy(m, J, ai, aV)
	goto Y
p:
	a3 = 4
	goto q
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
r:
	p = l0 + 136
	x = l0 + 144
	P = l0 + 140
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != cn {
		r = aj
		R = y
		am = Q
		goto i
	}
	if aj != Q {
		r = aj
		R = y
		am = Q
		goto i
	}
	ak = 1
	a5 = (Q - y) << (uint(ak) % 32)
	if uint32(a5) <= uint32(ak) {
		goto ab
	}
	al = a5
ac:
	if y != 0 {
		goto ad
	}
	m.StepsLeft = c - 1
	cp = Fn12589(m, al)
	a = m.M
	c = m.StepsLeft
	q = cp
ae:
	if q == 0 {
		goto af
	}
	cq = *(*int32)(unsafe.Add(a, uint32(x)))
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(x))) = q + (cq - cr)
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + (cs - ct)
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(P))) = q + (cu-cv)<<1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	cw = *(*int32)(unsafe.Add(a, uint32(P)))
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	r = cw
	R = q
	am = cx
i:
	if r == am {
		goto ag
	}
ah:
	ba = 1
ai:
	if ba == 0 {
		goto aa
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	f = cC
	goto s
ab:
	al = ak
	goto ac
ad:
	m.StepsLeft = c - 1
	co = Fn12595(m, y, al)
	a = m.M
	c = m.StepsLeft
	q = co
	goto ae
af:
	ba = 0
	goto ai
ag:
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if r == an {
		goto aj
	}
	a6 = r - an
	if a6 != 0 {
		goto ak
	}
al:
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	cz = *(*int32)(unsafe.Add(a, uint32(x)))
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = cz
	a8 = cy
	a9 = cA
am:
	*(*int32)(unsafe.Add(a, uint32(e))) = a9 - a7 + a8
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cB
	goto ah
aj:
	a7 = r
	a8 = R
	a9 = r
	goto am
ak:
	base.MemoryCopy(m, R, an, a6)
	goto al
}
func Fn1673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var V, aO, aP, aQ, aR, aS, g, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, c, A, W, i, l, B, C, X, am, an, a3, a4, a5, a6, a7 int32
	var a8, a9, n, ba, x, Y, bb, bc, j, ao, ap, aq, ar, bd, as, at int32
	var au, D, av, Z, aa, be, k, E, y, F, G, H, ab, bf, aw, ax int32
	var bg, bh, b, bi, ay, ac, ad, ae, bj, bk, bl, I, J, o, bm, bn int32
	var az, bo, af, bp, bq, br, bs, K, L, N, bt, aA, bu, bv, ag, bw int32
	var bx, by, bz, O, P, z, bA, bB, bC, ah, bD, aB, bE, bF, Q, R int32
	var S, bG, aC, bH, bI, p, bJ, aD, bK, ai, T, bL, bM, bN, aE, aj int32
	var bO, bP, bQ, aF, bR, ak, aG, bS, bT, aH, aI, e, bU, aJ, bV, al int32
	var aK, bW, aL, bX, U, bY, bZ, b0, b1, aM, f, b2, q, r, s, t int32
	var u, v, w, b3, b4, b5, b6, b7, b8, h, b9, ca, cb int32
	var aN int64
	V = 0
	aO = m.G1
	if aO == 2 {
		goto d
	}
	c = l0
	A = l1
	W = l2
	i = l3
	l = l4
	B = l5
	C = l6
	X = l7
	am = V
	an = V
e:
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	n = V
g:
	ba = m.G1
	if ba == 0 {
		goto h
	}
	x = am
	Y = an
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	k = A
	E = W
	y = i
	F = C
	G = X
	H = x
	ab = Y
k:
	bf = m.G1
	aw = 0
	if base.B2i32(bf == aw)|base.B2i32(n == aw) != 0 {
		goto l
	}
	b = F
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	I = E
	J = y
	o = H
o:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	af = I
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	K = af
	L = J
	N = G
s:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(n == 2) != 0 {
		goto t
	}
	ag = K
u:
	bw = m.G1
	if bw == 0 {
		goto v
	}
	O = ag
	P = L
	z = N
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(n == 3) != 0 {
		goto x
	}
	ah = o
y:
	bD = m.G1
	if bD == 0 {
		goto z
	}
	Q = O
	R = P
	S = ah
A:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(n == 4) != 0 {
		goto B
	}
	p = S
C:
	bJ = m.G1
	if bJ == 0 {
		goto D
	}
	ai = Q
	T = R
E:
	bL = m.G1
	if bL == 0 {
		goto F
	}
	aj = k
G:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(n == 5) != 0 {
		goto H
	}
	aF = c
I:
	bR = m.G1
	if bR == 0 {
		goto J
	}
	ak = aF
	aG = aj
K:
	bS = m.G1
	if bS == 0 {
		goto L
	}
	aM = p
M:
	f = aM
a:
	b2 = m.G1
	if b2 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 40
	aS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aT
	A = a2
	W = aU
	i = aV
	l = aW
	B = aX
	C = aY
	X = aZ
	am = a0
	an = a1
	goto e
b:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = w
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ab
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 40
	m.StepsLeft = d
	return 0
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	n = a9
	goto g
h:
	x = -6
	Y = base.B2i32(C == 0)
	goto i
j:
	if Y != 0 {
		f = x
		goto a
	}
	if X != 56 {
		f = x
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bc != 49 {
		f = x
		goto a
	}
	j = -2
	if c == 0 {
		f = j
		goto a
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ap == ao {
		goto O
	}
	ar = ap
P:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bd == 0 {
		goto Q
	}
R:
	if i < 0 {
		goto S
	}
	if uint32(i) < 16 {
		goto T
	}
	at = 2
	au = i - 16
U:
	D = au
	av = at
	Z = 1
V:
	if 4 < uint32(B) {
		f = j
		goto a
	}
	if A == -1 {
		goto W
	}
	aa = A
X:
	if 9 < uint32(aa) {
		f = j
		goto a
	}
	if W != 8 {
		f = j
		goto a
	}
	if uint32(l-10) < 4294967287 {
		f = j
		goto a
	}
	if uint32(D-16) < 4294967288 {
		f = j
		goto a
	}
	if Z&base.B2i32(D == 8) != 0 {
		f = j
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+40))
	k = aa
	E = be
	y = D
	F = ar
	G = Z
	H = -4
	ab = av
	goto k
O:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	aq = 1029
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aq
	ar = aq
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1030
	goto R
S:
	if uint32(i) < 4294967281 {
		f = j
		goto a
	}
	as = 0
	at = as
	au = as - i
	goto U
T:
	D = i
	av = 1
	Z = 0
	goto V
W:
	aa = 6
	goto X
l:
	ax = 1
	m.StepsLeft = d - 1
	bg = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, E, ax, 5828)
	a = m.M
	d = m.StepsLeft
	bh = m.G1
	if bh == ax {
		q = k
		r = E
		s = y
		t = F
		u = G
		v = H
		w = 0
		goto b
	}
	b = bg
	goto m
n:
	if b == 0 {
		f = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l + 7
	ay = int32(128) << (uint(l) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	if y == 8 {
		goto Y
	}
	ac = y
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay - ad
	ae = ad << (uint(ac) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	bj = base.I32_div_u_s((l+9)&255, int32(3))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae - ad
	bk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	I = bl
	J = bk
	o = ae
	goto o
Y:
	ac = 9
	goto Z
p:
	m.StepsLeft = d - 1
	bn = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, I, o, 2)
	a = m.M
	d = m.StepsLeft
	az = 1
	bo = m.G1
	if bo == az {
		q = k
		r = I
		s = J
		t = b
		u = G
		v = o
		w = az
		goto b
	}
	af = bn
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	br = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	K = bs
	L = bq
	N = br
	goto s
t:
	aA = 2
	m.StepsLeft = d - 1
	bu = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, L, aA)
	a = m.M
	d = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		q = k
		r = K
		s = L
		t = b
		u = N
		v = o
		w = aA
		goto b
	}
	ag = bu
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	bx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	O = bz
	P = bx
	z = by
	goto w
x:
	m.StepsLeft = d - 1
	bB = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, O, P, 2)
	a = m.M
	d = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		q = k
		r = O
		s = P
		t = b
		u = z
		v = o
		w = 3
		goto b
	}
	ah = bB
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	aB = int32(64) << (uint(l) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aB
	bE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Q = bF
	R = bE
	S = aB
	goto A
B:
	aC = 4
	m.StepsLeft = d - 1
	bH = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, Q, S, aC)
	a = m.M
	d = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		q = k
		r = Q
		s = R
		t = b
		u = z
		v = S
		w = aC
		goto b
	}
	p = bH
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	aD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD << 2
	bK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai = base.B2i32(bK == 0)
	T = aD
	goto E
F:
	if ai != 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM == 0 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bN == 0 {
		goto c
	}
	if p != 0 {
		ak = c
		aG = k
		goto K
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 666
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aE
	aj = aE
	goto G
H:
	m.StepsLeft = d - 1
	bP = Fn1674(m, c)
	a = m.M
	d = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		q = aj
		r = ai
		s = T
		t = b
		u = z
		v = p
		w = 5
		goto b
	}
	aF = bP
	goto I
J:
	m.StepsLeft = d
	return -4
L:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	bT = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = T + p
	aH = 3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = T*aH - aH
	m.StepsLeft = d - 1
	aI = Fn1676(m, ak)
	a = m.M
	d = m.StepsLeft
	if aI == 0 {
		goto aa
	}
ab:
	aM = aI
	goto M
aa:
	e = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bU << (uint(aJ) % 32)
	bV = *(*int32)(unsafe.Add(a, uint32(e)+76))
	al = bV<<(uint(aJ)%32) - 2
	aK = *(*int32)(unsafe.Add(a, uint32(e)+68))
	bW = 0
	*(*uint16)(unsafe.Add(a, uint32(al+aK))) = uint16(bW)
	if al != 0 {
		goto ac
	}
ad:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))) = aL
	aN = 8589934592
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = aN
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = aL
	bX = *(*int32)(unsafe.Add(a, uint32(e)+132))
	U = bX * 12
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[8]))))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = bY
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[9]))))
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = bZ
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[10]))))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = b0
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[11]))))
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = b1
	goto ab
ac:
	base.MemoryFill(m, aK, int32(0), al)
	goto ad
N:
	m.StepsLeft = d
	return f
}
func Fn1785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cd, ce, cf, cg, ch, t, ci, cj, ck, cl, cm, cn, co, cp, f int32
	var g, r, C, D, bd, be, E, cq, cr, cs, ct, cu, cv, cw, e, cx int32
	var cy, bf, w, s, cz, cA, bg, bh, aB, F, G, cB, H, bi, aC, aD int32
	var aE, cC, bj, cD, cE, bk, aF, cF, bl, cG, aG, cH, cI, bm, aH, bn int32
	var cJ, cK, c, V, I, h, cL, bo, cM, aI, cN, cO, cP, cQ, cR, bp int32
	var cS, cT, x, bq, cU, cV, cW, cX, cY, cZ, c0, aJ, c1, br, W, bs int32
	var c2, X, c3, bt, c4, c5, aK, c6, J, bu, c7, c8, aL, c9, da, bv int32
	var db, bw, dc, bx, by, bz, dd, de, df, dg, dh, di, bA, dj, dk, dl int32
	var aM, bB, dm, Y, dn, bC, y, d, do, bD, dp, q, Z, z, dq, dr int32
	var ds, aa, dt, du, bE, aN, dv, dw, dx, ab, dy, ac, ad, dz, dA, dB int32
	var bF, bG, ae, dC, dD, af, dE, ag, dF, dG, dH, dI, dJ, dK, bH, dL int32
	var dM, ah, aO, dN, dO, dP, dQ, dR, dS, dT, dU, bI, bJ, dV, dW, bK int32
	var dX, dY, dZ, d0, d1, d2, d3, bL, d4, d5, d6, bM, d7, K, d8, d9 int32
	var ea, eb, ec, ed, ai, aj, ak, ee, ef, eg, aP, eh, bN, bO, bP, al int32
	var am, an, ei, ej, L, ek, aQ, el, em, en, eo, ep, ao, eq, er, es int32
	var et, aR, ap, bQ, bR, eu, ev, ew, ex, ey, ez, eA, bS, eB, eC, aS int32
	var bT, aT, aU, eD, bU, bV, eE, eF, bW, eG, eH, eI, eJ, eK, eL, eM int32
	var aq, eN, eO, eP, bX, eQ, aV, eR, ar, eS, bY, aW, eT, aX, bZ, eU int32
	var eV, eW, eX, eY, A, eZ, e0, e1, e2, e3, e4, aY, aZ, a0, a1, N int32
	var b0, e5, e6, e7, e8, e9, fa, fb, b1, fc, fd, a2, a3, fe, b2, ff int32
	var fg, b3, fh, fi, fj, fk, fl, fm, fn, B, fo, fp, fq, b4, fr, b5 int32
	var b6, fs, O, P, Q, R, S, T, ft, fu, fv, b7, as, at, a4, a5 int32
	var a6, fw, fx, au, fy, fz, fA, U, av, aw, ax, ay, az, fB, b8, fC int32
	var fD, fE, fF, fG, a7, fH, fI, fJ, aA, a8, a9, fK, fL, fM, fN, fO int32
	var fP, fQ, ba, fR, b9, fS, fT, bb, fU, ca, fV, fW, cb, cc, fX, fY int32
	var fZ, f0, f1, f2, bc, f3, f4, f5, f6, f7, i, j, k, l, n, o int32
	var p, f8, f9, ga, gb, gc, gd, u, ge, gf, gg int32
	v = 0
	cd = m.G1
	if cd == 2 {
		goto k
	}
	f = l0
	g = l1
	r = l2
	C = v
	D = v
	bd = v
	be = v
	E = v
l:
	cq = m.G1
	if cq == 2 {
		goto m
	}
	e = v
n:
	cx = m.G1
	if cx == 0 {
		goto o
	}
	w = bd
	s = be
p:
	cz = m.G1
	if cz == 0 {
		goto q
	}
	aB = C
	F = D
	G = w
r:
	cB = m.G1
	if cB == 0 {
		goto s
	}
	aD = aB
	aE = E
t:
	cC = m.G1
	bj = 0
	if base.B2i32(cC == bj)|base.B2i32(e == bj) != 0 {
		goto u
	}
v:
	cE = m.G1
	if cE == 0 {
		goto w
	}
	bk = aD
	aF = aE
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	c = bk
	V = F
	I = G
	h = aF
z:
	cL = m.G1
	if h != 0 {
		goto A
	}
	bo = 1
B:
	if bo == 0 {
		y = f
		d = V
		goto e
	}
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	Y = V
D:
	dn = m.G1
	if dn == 0 {
		goto E
	}
	y = f
	d = Y
e:
	do = m.G1
	if do == 0 {
		goto F
	}
	q = y
	Z = g
	z = I
G:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	aa = Z
I:
	dt = m.G1
	if dt == 0 {
		goto J
	}
	aN = aa
K:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
M:
	dx = m.G1
	if dx == 0 {
		goto N
	}
	ab = aN
O:
	dy = m.G1
	if dy == 0 {
		goto P
	}
	ac = ab
	ad = z
Q:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 4) != 0 {
		goto R
	}
	bF = ac
S:
	bG = bF
	ae = ad
T:
	dC = m.G1
	if dC == 0 {
		goto U
	}
	af = bG
V:
	dE = m.G1
	if dE == 0 {
		goto W
	}
	ag = af
X:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
	K = d
Z:
	d8 = m.G1
	if d8 == 0 {
		goto aa
	}
	ai = ag
	aj = ae
	ak = h
ab:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 6) != 0 {
		goto ac
	}
	aP = ai
ad:
	eh = m.G1
	if eh == 0 {
		goto ae
	}
	bO = aP
af:
	bP = bO
	al = K
	am = aj
	an = ak
ag:
	ei = m.G1
	if ei == 0 {
		goto ah
	}
	L = bP
ai:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
	aV = q
ak:
	eR = m.G1
	if eR != 0 {
		goto al
	}
	ar = base.B2i32(aV == 0)
am:
	eS = m.G1
	if eS == 0 {
		goto an
	}
	aW = ar
ao:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 8) != 0 {
		goto ap
	}
	b5 = aW
aq:
	b6 = b5
ar:
	fs = m.G1
	if fs == 0 {
		goto as
	}
	O = b6
	P = L
	Q = c
	R = al
	S = am
	T = an
b:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(e == 9) != 0 {
		goto at
	}
au:
	fv = m.G1
	if fv == 0 {
		goto av
	}
	b7 = O
	as = P
	at = Q
	a4 = R
	a5 = S
	a6 = T
aw:
	fw = m.G1
	if fw == 0 {
		goto ax
	}
	au = b7
ay:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(e == 10) != 0 {
		goto az
	}
aA:
	fA = m.G1
	if fA == 0 {
		goto aB
	}
	U = au
	av = as
	aw = at
	ax = a4
	ay = a5
	az = a6
c:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(e == 11) != 0 {
		goto aC
	}
aD:
	f7 = m.G1
	if f7 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 32
	ch = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(t)+24))
	co = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = ci
	g = cp
	r = cj
	C = ck
	D = cm
	bd = cl
	be = cn
	E = co
	goto l
a:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = p
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = o
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 32
	m.StepsLeft = b
	return 0
m:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	e = cw
	goto n
o:
	cy = m.G0
	bf = cy - 16
	m.G0 = bf
	w = base.B2i32(r == 0)
	s = bf
	goto p
q:
	if w != 0 {
		O = f
		P = g
		Q = C
		R = D
		S = w
		T = E
		goto b
	}
	if r&3 != 0 {
		O = f
		P = g
		Q = C
		R = D
		S = w
		T = E
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(r)))
	if cA&31 != 12 {
		O = f
		P = g
		Q = C
		R = D
		S = w
		T = E
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bh = bg & -2
	aB = bh
	F = bg
	G = bh
	goto r
s:
	H = aB
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = base.B2i32(H == 19315888)
	if H == 19315888 {
		bk = H
		aF = bi
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if aC != 0 {
		H = aC
		goto aF
	}
	aD = aC
	aE = bi
	goto t
u:
	m.StepsLeft = b - 1
	Fn4999(m, G, 19315888)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		i = f
		j = g
		k = aD
		l = F
		n = G
		o = aE
		p = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bl = r + 20
	if F&1 == 0 {
		goto aG
	}
	aG = bl
aH:
	if f <= 0 {
		U = f
		av = g
		aw = aG
		ax = F
		ay = G
		az = aF
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f<<2+g-4)))
	cI = m.G0
	bm = 16
	aH = cI - bm
	m.G0 = aH
	m.StepsLeft = b - 1
	bn = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bn
	cJ = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	m.StepsLeft = b - 1
	cK = Fn10683(m, cJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + bm
	c = aG
	V = 2
	I = cH
	h = base.B2i32(cK == 0)
	goto z
aG:
	cG = *(*int32)(unsafe.Add(a, uint32(bl)))
	aG = cG
	goto aH
A:
	bo = cL
	goto B
C:
	aI = 0
	cN = m.G1
	if cN == 2 {
		goto aI
	}
	x = I
	bq = aI
aJ:
	cU = m.G1
	if cU == 2 {
		goto aK
	}
	aJ = aI
aL:
	c1 = m.G1
	if c1 == 0 {
		goto aM
	}
	W = bq
	bs = aI
aN:
	c2 = m.G1
	if c2 == 0 {
		goto aO
	}
	X = W
aP:
	c3 = m.G1
	bt = 0
	if base.B2i32(c3 == bt)|base.B2i32(aJ == bt) != 0 {
		goto aQ
	}
	aK = x
aR:
	c6 = m.G1
	if c6 == 0 {
		goto aS
	}
	J = aK
	bu = X
aT:
	c7 = m.G1
	if c7 == 0 {
		goto aU
	}
	aL = bu
aV:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(aJ == 1) != 0 {
		goto aW
	}
	bw = J
aX:
	dc = m.G1
	if dc == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bB = 1
	dm = m.G1
	if dm == bB {
		i = f
		j = g
		k = c
		l = V
		n = I
		o = h
		p = bB
		goto a
	}
	Y = aM
	goto D
aI:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bp)))
	cT = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	x = cS
	bq = cT
	goto aJ
f:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bz
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bx
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = by
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	aM = 0
	goto d
aK:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aJ = c0
	goto aL
aM:
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	W = br
	bs = br & 32768
	goto aN
aO:
	if bs != 0 {
		J = x
		bu = W
		goto aT
	}
	X = int32(uint32(W)>>16) & 15
	goto aP
aQ:
	m.StepsLeft = b - 1
	c4 = Fn5876(m, x, X)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bx = x
		by = X
		bz = 0
		goto f
	}
	aK = c4
	goto aR
aS:
	aM = aK
	goto d
aU:
	c8 = *(*int32)(unsafe.Add(a, uint32(J+28)))
	aL = c8
	goto aV
aW:
	m.StepsLeft = b - 1
	da = Fn5876(m, J, aL)
	a = m.M
	b = m.StepsLeft
	bv = 1
	db = m.G1
	if db == bv {
		bx = J
		by = aL
		bz = bv
		goto f
	}
	bw = da
	goto aX
aY:
	aM = bw
	goto d
E:
	bC = f - 1
	if bC != 0 {
		y = bC
		d = Y
		goto e
	}
	U = 0
	av = g
	aw = c
	ax = Y
	ay = I
	az = h
	goto c
F:
	bD = base.B2i32(y != 1)
	if y != 1 {
		U = y
		av = g
		aw = c
		ax = d
		ay = bD
		az = h
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	q = dp
	Z = c + 20
	z = bD
	goto G
H:
	m.StepsLeft = b - 1
	dr = Fn1693(m, Z, -15, 16950614, 56)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		i = q
		j = Z
		k = c
		l = d
		n = z
		o = h
		p = 2
		goto a
	}
	aa = dr
	goto I
J:
	if aa != 0 {
		b7 = q
		as = aa
		at = c
		a4 = d
		a5 = z
		a6 = h
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = q
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = du | 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	aN = bE
	goto K
L:
	m.StepsLeft = b - 1
	Fn1833(m, c)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		i = q
		j = aN
		k = c
		l = d
		n = z
		o = h
		p = 3
		goto a
	}
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = d
	ab = base.B2i32(d == 2)
	goto O
P:
	if ab != 0 {
		bG = ab
		ae = z
		goto T
	}
	ac = c + 136
	ad = c + 132
	goto Q
R:
	m.StepsLeft = b - 1
	dA = Fn6235(m, d, ad, ac, 0)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		i = q
		j = ac
		k = c
		l = d
		n = ad
		o = h
		p = 4
		goto a
	}
	bF = dA
	goto S
U:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+136))
	af = base.B2i32(dD == 0)
	goto V
W:
	if af != 0 {
		bP = af
		al = d
		am = ae
		an = h
		goto ag
	}
	ag = s + 12
	goto X
Y:
	dG = m.G1
	if dG == 2 {
		goto aZ
	}
	ah = d
	aO = ag
a0:
	dN = m.G1
	dO = m.G1
	if dO == 2 {
		goto a1
	}
	bI = 0
a2:
	if base.B2i32(dN == 0)|base.B2i32(bI == 0) != 0 {
		goto a3
	}
	bK = ah
a4:
	dX = m.G1
	if dX == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d7 = m.G1
	if d7 == 1 {
		i = q
		j = ag
		k = c
		l = d
		n = ae
		o = h
		p = 5
		goto a
	}
	K = bM
	goto Z
aZ:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 8
	dK = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(bH)))
	dM = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	ah = dL
	aO = dM
	goto a0
a6:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bJ
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ah
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aO
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 8
	bM = 0
	goto g
a1:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bI = dU
	goto a2
a3:
	bJ = 0
	m.StepsLeft = b - 1
	dV = Fn10381(m, ah, aO, bJ)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto a6
	}
	bK = dV
	goto a4
a5:
	bM = bK
	goto g
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = K
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ai = ed
	aj = ec
	ak = ea
	goto ab
ac:
	m.StepsLeft = b - 1
	ef = Fn10383(m, ak, aj, K, ai)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		i = q
		j = ai
		k = c
		l = K
		n = aj
		o = ak
		p = 6
		goto a
	}
	aP = ef
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aP
	bN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bN
	bO = bN
	goto af
ah:
	ej = *(*int32)(unsafe.Add(a, _consts[12]))
	L = ej
	goto ai
aj:
	aQ = 0
	el = m.G1
	if el == 2 {
		goto a7
	}
	aR = q
	ap = L
	bQ = aQ
	bR = aQ
a8:
	eu = m.G1
	if eu == 2 {
		goto a9
	}
	bS = aQ
ba:
	eB = m.G1
	if eB == 0 {
		goto bb
	}
	aT = bQ
	aU = bR
bc:
	eD = m.G1
	bU = 0
	if base.B2i32(eD == bU)|base.B2i32(bS == bU) != 0 {
		goto bd
	}
	bW = ap
be:
	eG = m.G1
	if eG == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eQ = m.G1
	if eQ == 1 {
		i = q
		j = L
		k = c
		l = al
		n = am
		o = an
		p = 7
		goto a
	}
	aV = bX
	goto ak
a7:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 16
	ep = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(ao)))
	er = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	et = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aR = eq
	ap = er
	bQ = et
	bR = es
	goto a8
bg:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bV
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aR
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = aT
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	bX = 0
	goto h
a9:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bS = eA
	goto ba
bb:
	eC = m.G0
	aS = eC - 16
	m.G0 = aS
	bT = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bT
	aT = bT
	aU = aS
	goto bc
bd:
	bV = 0
	m.StepsLeft = b - 1
	eE = Fn10750(m, aT, aR, ap, bV)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto bg
	}
	bW = eE
	goto be
bf:
	m.G0 = aU + 16
	bX = bW
	goto h
al:
	ar = aV
	goto am
an:
	if ar != 0 {
		b6 = ar
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	bY = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	aW = bY
	goto ao
ap:
	aX = 0
	bZ = 2
	eU = m.G1
	if eU == bZ {
		goto bh
	}
	aY = 1134
	aZ = r
	a0 = aX
	a1 = bZ
	N = s
	b0 = aX
bi:
	e5 = m.G1
	if e5 == 2 {
		goto bj
	}
	b1 = aX
bk:
	fc = m.G1
	if fc == 0 {
		goto bl
	}
	a3 = b0
bm:
	fe = m.G1
	b2 = 0
	if base.B2i32(fe == b2)|base.B2i32(b1 == b2) != 0 {
		goto bn
	}
	b3 = N
bo:
	fh = m.G1
	if fh == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fr = m.G1
	if fr == 1 {
		i = aW
		j = L
		k = c
		l = al
		n = am
		o = an
		p = 8
		goto a
	}
	b5 = b4
	goto aq
bh:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 24
	eY = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(A)))
	e0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	aY = eZ
	aZ = e0
	a0 = e1
	a1 = e2
	N = e3
	b0 = e4
	goto bi
bq:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = a3
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	b4 = 0
	goto i
bj:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	b1 = fb
	goto bk
bl:
	fd = m.G0
	a2 = fd - 16
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = N
	a3 = a2
	goto bm
bn:
	m.StepsLeft = b - 1
	ff = Fn5170(m, aY, aZ, a0, a1, N)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto bq
	}
	b3 = ff
	goto bo
bp:
	m.G0 = a3 + 16
	b4 = b3
	goto i
as:
	m.G0 = s + 16
	m.StepsLeft = b
	return r
at:
	m.StepsLeft = b - 1
	Fn5000(m, r, 16879990)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		i = O
		j = P
		k = Q
		l = R
		n = S
		o = T
		p = 9
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	fx = *(*int32)(unsafe.Add(a, uint32(at)+44))
	au = fx
	goto ay
az:
	m.StepsLeft = b - 1
	Fn1806(m, as, au)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		i = au
		j = as
		k = at
		l = a4
		n = a5
		o = a6
		p = 10
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	b8 = 1
	fC = m.G1
	if fC == 2 {
		goto br
	}
	aA = U
	a8 = b8
	a9 = b8
bs:
	fK = m.G1
	if fK == 2 {
		goto bt
	}
	ba = 0
bu:
	fR = m.G1
	b9 = 0
	if base.B2i32(fR == b9)|base.B2i32(ba == b9) != 0 {
		goto bv
	}
	bb = aA
bw:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(ba == 1) != 0 {
		goto bx
	}
by:
	fW = m.G1
	if fW == 0 {
		goto bz
	}
bA:
	f6 = m.G1
	if f6 == 1 {
		i = U
		j = av
		k = aw
		l = ax
		n = ay
		o = az
		p = 11
		goto a
	}
	goto aD
br:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 12
	fG = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(a7)))
	fI = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	aA = fH
	a8 = fI
	a9 = fJ
	goto bs
j:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = cc
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = cb
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = a9
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 12
	goto bA
bt:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	ba = fQ
	goto bu
bv:
	m.StepsLeft = b - 1
	fS = Fn10703(m, aA, a8, a9)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		cb = aA
		cc = 0
		goto j
	}
	bb = fS
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn5130(m, bb)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fV = m.G1
	if fV == ca {
		cb = bb
		cc = ca
		goto j
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, bU, bV, bW, bX, bY, s, bZ, b0, b1, b2, b3, b4, b5, g, d int32
	var aS, aT, H, ah, A, b6, b7, b8, b9, ca, cb, cc, h, cd, ce, aU int32
	var ai, b, cf, aV, cg, I, J, ch, aW, aX, ci, cj, ck, cl, cm, cn int32
	var co, r, cp, cq, cr, cs, ct, cu, cv, aY, cw, aZ, cx, cy, cz, a0 int32
	var cA, cB, a1, a2, cC, cD, cE, cF, cG, cH, a3, cI, cJ, cK, cL, cM int32
	var a4, cN, B, cO, aj, cP, cQ, cR, K, C, D, cS, cT, a5, cU, ak int32
	var cV, L, a6, a7, a8, a9, ba, bb, bc, bd, al, e, f, i, t, cW int32
	var cX, N, cY, am, cZ, c0, c1, c2, c3, be, c4, c5, O, bf, c6, c7 int32
	var c8, c9, da, db, dc, bg, dd, bh, u, bi, de, df, dg, bj, dh, di int32
	var an, dj, bk, dk, dl, dm, dn, do, dp, dq, bl, dr, ds, dt, bm, du int32
	var ao, dv, dw, ap, dx, dy, dz, dA, dB, bn, dC, dD, bo, aq, dE, dF int32
	var dG, dH, dI, dJ, dK, bp, dL, dM, ar, dN, bq, dO, dP, P, dQ, br int32
	var dR, dS, as, at, dT, dU, dV, dW, dX, dY, bs, dZ, d0, d1, bt, d2 int32
	var au, d3, bu, av, d4, aw, d5, d6, d7, d8, d9, bv, ea, eb, bw, bx int32
	var ec, ed, ee, ef, eg, eh, ei, by, ej, ek, Q, el, ax, bz, em, en int32
	var ay, az, R, eo, bA, ep, eq, aA, er, bB, es, et, bC, S, eu, ev int32
	var ew, ex, ey, ez, eA, bD, eB, eC, eD, aB, eE, aC, eF, aD, bE, T int32
	var E, v, eG, bF, eH, eI, U, eJ, eK, eL, bG, V, W, eM, aE, eN int32
	var eO, eP, eQ, eR, x, eS, eT, eU, eV, eW, eX, aF, aG, aH, X, bH int32
	var bI, eY, eZ, e0, e1, e2, e3, e4, bJ, e5, e6, aI, bK, aJ, aK, e7 int32
	var bL, e8, e9, bM, fa, fb, fc, fd, fe, ff, fg, y, fh, fi, fj, bN int32
	var fk, aL, fl, F, bO, fm, Y, fn, fo, fp, fq, Z, fr, fs, ft, aa int32
	var ab, G, ac, ad, ae, fu, bP, fv, fw, fx, fy, fz, aM, fA, fB, fC int32
	var af, aN, aO, fD, fE, fF, fG, fH, fI, fJ, aP, fK, bQ, fL, fM, aQ int32
	var fN, bR, fO, fP, bS, bT, fQ, fR, fS, fT, fU, fV, aR, fW, fX, fY int32
	var fZ, f0, j, k, l, n, o, p, q, f1, f2, f3, f4, f5, f6, w int32
	var f7, f8, f9 int32
	var ag int64
	z = 0
	bU = m.G1
	if bU == 2 {
		goto l
	}
	g = l0
	d = l1
	aS = l2
	aT = z
	H = z
	ah = z
	A = z
m:
	b6 = m.G1
	if b6 == 2 {
		goto n
	}
	h = z
o:
	cd = m.G1
	if cd == 0 {
		goto p
	}
	ai = aS
	b = aT
q:
	cf = m.G1
	if cf == 0 {
		goto r
	}
	I = ai
	J = ah
s:
	ch = m.G1
	aW = 0
	if base.B2i32(ch == aW)|base.B2i32(h == aW) != 0 {
		goto t
	}
	B = H
u:
	cO = m.G1
	if cO != 0 {
		goto v
	}
	aj = base.B2i32(B != 2)
w:
	cP = m.G1
	if cP == 0 {
		goto x
	}
	K = aj
	C = J
	D = A
y:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	ak = B
A:
	cV = m.G1
	if cV != 0 {
		goto B
	}
	L = g - 1
	if L == 0 {
		aa = L
		ab = d
		G = K
		ac = ak
		ad = C
		ae = D
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a6 == 10 {
		goto C
	}
	a7 = a6
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a8 == 10 {
		goto E
	}
	a9 = a8
F:
	ba = L
	bb = a9
	bc = a7
	bd = L
G:
	al = ba
	e = bb
	f = bc
	i = D
	t = bd
H:
	cW = m.G1
	if cW == 0 {
		goto I
	}
	N = al
J:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
	ao = N
L:
	dv = m.G1
	if dv == 0 {
		goto M
	}
N:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	au = ao
P:
	d3 = m.G1
	if d3 == 0 {
		goto Q
	}
	av = au
R:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
	aC = av
T:
	eF = m.G1
	if eF == 0 {
		goto U
	}
	T = aC
	E = d
	v = t
V:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
	U = T
X:
	eJ = m.G1
	if eJ == 0 {
		goto Y
	}
	V = U
	W = E
Z:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
	aL = V
ab:
	fl = m.G1
	if fl == 0 {
		goto ac
	}
	F = aL
	bO = W
ad:
	fm = m.G1
	if fm != 0 {
		goto ae
	}
	Y = b + 24
af:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(h == 7) != 0 {
		goto ag
	}
ah:
	fp = m.G1
	if fp == 0 {
		goto ai
	}
	Z = Y
aj:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(h == 8) != 0 {
		goto ak
	}
al:
	ft = m.G1
	if ft == 0 {
		goto am
	}
	aa = F
	ab = Z
	G = v
	ac = e
	ad = f
	ae = i
b:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(h == 9) != 0 {
		goto an
	}
ao:
	f0 = m.G1
	if f0 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 28
	bY = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = bZ
	d = b5
	aS = b0
	aT = b1
	H = b2
	ah = b3
	A = b4
	goto m
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = q
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 28
	m.StepsLeft = c
	return 0
n:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	h = cc
	goto o
p:
	ce = m.G0
	aU = ce - 176
	m.G0 = aU
	ai = base.B2i32(0 < g)
	b = aU
	goto q
r:
	if ai != 0 {
		aV = 2
		cg = *(*int32)(unsafe.Add(a, uint32(g<<(uint(aV)%32)+d-4)))
		I = cg
		J = aV
		goto s
	}
	aa = g
	ab = d
	G = g
	ac = H
	ad = ah
	ae = A
	goto b
t:
	aX = 0
	ci = m.G1
	if ci == 2 {
		goto aq
	}
	r = I
ar:
	cp = m.G1
	if cp == 2 {
		goto as
	}
	aY = aX
at:
	cw = m.G1
	if cw != 0 {
		goto au
	}
	aZ = base.B2i32(r == 0)
av:
	cx = m.G1
	if cx == 0 {
		goto aw
	}
ax:
	cz = m.G1
	a0 = 0
	if base.B2i32(cz == a0)|base.B2i32(aY == a0) != 0 {
		goto ay
	}
	a1 = r
az:
	a2 = a1
aA:
	cC = m.G1
	if cC == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cN = m.G1
	if cN == 1 {
		j = g
		k = d
		l = I
		n = H
		o = J
		p = A
		q = 0
		goto a
	}
	B = a4
	goto u
aq:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	r = co
	goto ar
aC:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + a3
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = r
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + a3
	a4 = 0
	goto e
as:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aY = cv
	goto at
au:
	aZ = aX
	goto av
aw:
	if aZ != 0 {
		goto f
	}
	if r&3 != 0 {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	if cy&31 == 8 {
		a2 = r
		goto aA
	}
f:
	goto ax
ay:
	m.StepsLeft = c - 1
	cA = Fn7540(m, r, 8, 16858344, 3409)
	a = m.M
	c = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aC
	}
	a1 = cA
	goto az
aB:
	a4 = a2
	goto e
v:
	aj = I
	goto w
x:
	if aj != 0 {
		cQ = *(*int32)(unsafe.Add(a, _consts[15]))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = cQ
		cR = *(*int32)(unsafe.Add(a, _consts[16]))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR
		K = 0
		C = b + 24
		D = b + 12
		goto y
	}
	al = g
	e = 2
	f = J
	i = A
	t = g
	goto H
z:
	m.StepsLeft = c - 1
	cT = Fn4375(m, B, C, 0, 2, D)
	a = m.M
	c = m.StepsLeft
	a5 = 1
	cU = m.G1
	if cU == a5 {
		j = g
		k = d
		l = K
		n = B
		o = C
		p = D
		q = a5
		goto a
	}
	ak = cT
	goto A
B:
	ba = g
	bb = ak
	bc = C
	bd = K
	goto G
C:
	a7 = 2
	goto D
E:
	a9 = 2
	goto F
I:
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cX
	if t != 1 {
		aa = al
		ab = d
		G = t
		ac = e
		ad = f
		ae = i
		goto b
	}
	N = b + 20
	goto J
K:
	am = 0
	cZ = m.G1
	if cZ == 2 {
		goto aD
	}
	O = N
	bf = am
aE:
	c6 = m.G1
	if c6 == 2 {
		goto aF
	}
	bg = am
aG:
	dd = m.G1
	if dd == 0 {
		goto aH
	}
	u = bf
	bi = am
aI:
	de = m.G1
	if de == 0 {
		goto aJ
	}
aK:
	dg = m.G1
	bj = 0
	if base.B2i32(dg == bj)|base.B2i32(bg == bj) != 0 {
		goto aL
	}
	an = u
aM:
	dj = m.G1
	if dj == 0 {
		goto aN
	}
aO:
	bk = an
aP:
	dk = m.G1
	if dk == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	du = m.G1
	if du == 1 {
		j = N
		k = d
		l = t
		n = e
		o = f
		p = i
		q = 2
		goto a
	}
	ao = bm
	goto L
aD:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(be)))
	c5 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	O = c4
	bf = c5
	goto aE
aR:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = O
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = u
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	bm = 0
	goto g
aF:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bg = dc
	goto aG
aH:
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	u = bh
	bi = base.B2i32(bh == 0)
	goto aI
aJ:
	if bi != 0 {
		goto h
	}
	if u&3 != 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(u)))
	if df&31 == 5 {
		bk = u
		goto aP
	}
h:
	goto aK
aL:
	m.StepsLeft = c - 1
	dh = Fn7537(m, u, 5, 16861417, 3377)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aR
	}
	an = dh
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(O))) = an
	goto aO
aQ:
	bm = bk
	goto g
M:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 2
	goto N
O:
	ap = 0
	dx = m.G1
	if dx == 2 {
		goto aS
	}
	bo = ap
	aq = ap
aT:
	dE = m.G1
	if dE == 2 {
		goto aU
	}
	bp = ap
aV:
	dL = m.G1
	if dL == 0 {
		goto aW
	}
	ar = bo
aX:
	dN = m.G1
	bq = 0
	if base.B2i32(dN == bq)|base.B2i32(bp == bq) != 0 {
		goto aY
	}
	P = aq
aZ:
	dQ = m.G1
	if dQ == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d2 = m.G1
	if d2 == 1 {
		j = ao
		k = d
		l = t
		n = e
		o = f
		p = i
		q = 3
		goto a
	}
	au = bt
	goto P
aS:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 8
	dB = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(bn)))
	dD = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = dC
	aq = dD
	goto aT
a1:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ar
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = aq
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 8
	bt = 0
	goto i
aU:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bp = dK
	goto aV
aW:
	dM = *(*int32)(unsafe.Add(a, _consts[17]))
	ar = dM
	goto aX
aY:
	m.StepsLeft = c - 1
	dO = Fn5532(m, ar, 24, 19475808)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto a1
	}
	P = dO
	goto aZ
a0:
	br = P + 20
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if dR&1 == 0 {
		goto a2
	}
	as = br
a3:
	at = as + 16
	*(*int32)(unsafe.Add(a, uint32(as+20))) = at
	*(*int32)(unsafe.Add(a, uint32(at))) = at
	bt = P
	goto i
a2:
	dS = *(*int32)(unsafe.Add(a, uint32(br)))
	as = dS
	goto a3
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1125
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1126
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 19315864
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1136
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	av = bu
	goto R
S:
	aw = 0
	d5 = m.G1
	if d5 == 2 {
		goto a4
	}
	bw = aw
	bx = aw
a5:
	ec = m.G1
	if ec == 2 {
		goto a6
	}
	by = aw
a7:
	ej = m.G1
	if ej == 0 {
		goto a8
	}
	Q = bx
a9:
	el = m.G1
	if el == 0 {
		goto ba
	}
	az = bw
	R = Q
bb:
	eo = m.G1
	bA = 0
	if base.B2i32(eo == bA)|base.B2i32(by == bA) != 0 {
		goto bc
	}
	aA = az
bd:
	er = m.G1
	if er == 0 {
		goto be
	}
	bC = R
bf:
	S = bC
c:
	eu = m.G1
	if eu == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eE = m.G1
	if eE == 1 {
		j = av
		k = d
		l = t
		n = e
		o = f
		p = i
		q = 4
		goto a
	}
	aC = aB
	goto T
a4:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(bv)))
	eb = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bw = eb
	bx = ea
	goto a5
bh:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = R
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = az
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 8
	aB = 0
	goto d
a6:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	by = ei
	goto a7
a8:
	ek = *(*int32)(unsafe.Add(a, _consts[18]))
	Q = ek
	goto a9
ba:
	if Q != 0 {
		S = Q
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[19]))
	if !(0 <= ax) {
		az = ax
		R = 0
		goto bb
	}
	bz = ax & 16777215
	em = *(*int32)(unsafe.Add(a, _consts[20]))
	if bz < em {
		goto bi
	}
	ay = 0
bj:
	*(*int32)(unsafe.Add(a, _consts[18])) = ay
	aB = ay
	goto d
bi:
	en = *(*int32)(unsafe.Add(a, uint32(bz<<4)+uint32(_consts[21])))
	ay = en
	goto bj
bc:
	m.StepsLeft = c - 1
	ep = Fn4538(m)
	a = m.M
	c = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto bh
	}
	aA = ep
	goto bd
be:
	if aA < 0 {
		S = R
		goto c
	}
	bB = aA & 16777215
	es = *(*int32)(unsafe.Add(a, _consts[20]))
	if es <= bB {
		S = 0
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(bB<<4)+uint32(_consts[21])))
	bC = et
	goto bf
bg:
	aB = S
	goto d
U:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if e == 2 {
		goto bk
	}
	aD = e >> 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	if f != 2 {
		goto bm
	}
	bE = 0
bn:
	T = aD
	E = b + 44
	v = bE
	goto V
bk:
	aD = -1
	goto bl
bm:
	bE = f >> 1
	goto bn
W:
	bF = 8
	m.StepsLeft = c - 1
	eH = Fn1673(m, E, T, bF, -15, bF, v, 16950614, 56)
	a = m.M
	c = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		j = T
		k = E
		l = v
		n = e
		o = f
		p = i
		q = 5
		goto a
	}
	U = eH
	goto X
Y:
	if U != 0 {
		F = U
		bO = E
		goto ad
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eL | 1
	bG = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	V = b + 12
	W = bG
	goto Z
aa:
	aE = 0
	eN = m.G1
	if eN == 2 {
		goto bo
	}
	aF = 1137
	aG = V
	aH = 1138
	X = W
	bH = aE
	bI = aE
bp:
	eY = m.G1
	if eY == 2 {
		goto bq
	}
	bJ = aE
br:
	e5 = m.G1
	if e5 == 0 {
		goto bs
	}
	aJ = bH
	aK = bI
bt:
	e7 = m.G1
	bL = 0
	if base.B2i32(e7 == bL)|base.B2i32(bJ == bL) != 0 {
		goto bu
	}
	bM = X
bv:
	fa = m.G1
	if fa == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fk = m.G1
	if fk == 1 {
		j = V
		k = W
		l = v
		n = e
		o = f
		p = i
		q = 6
		goto a
	}
	aL = bN
	goto ab
bo:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 24
	eR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(x)))
	eT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aF = eS
	aG = eT
	aH = eU
	X = eV
	bH = eX
	bI = eW
	goto bp
bx:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = 0
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aJ
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 24
	bN = 0
	goto j
bq:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bJ = e4
	goto br
bs:
	e6 = m.G0
	aI = e6 - 16
	m.G0 = aI
	m.StepsLeft = c - 1
	bK = Fn10996(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bK
	aJ = bK
	aK = aI
	goto bt
bu:
	m.StepsLeft = c - 1
	e8 = Fn5173(m, aJ, aF, aG, aH, X)
	a = m.M
	c = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		goto bx
	}
	bM = e8
	goto bv
bw:
	m.G0 = aK + 16
	bN = bM
	goto j
ac:
	m.G0 = b + 176
	m.StepsLeft = c
	return aL
ae:
	Y = bO
	goto af
ag:
	m.StepsLeft = c - 1
	Fn1841(m, Y)
	a = m.M
	c = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		j = F
		k = Y
		l = v
		n = e
		o = f
		p = i
		q = 7
		goto a
	}
	goto ah
ai:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Z = fq
	goto aj
ak:
	m.StepsLeft = c - 1
	Fn1806(m, F, Z)
	a = m.M
	c = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		j = F
		k = Z
		l = v
		n = e
		o = f
		p = i
		q = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bP = 1
	fv = m.G1
	if fv == 2 {
		goto by
	}
	af = G
	aN = bP
	aO = bP
bz:
	fD = m.G1
	if fD == 2 {
		goto bA
	}
	aP = 0
bB:
	fK = m.G1
	bQ = 0
	if base.B2i32(fK == bQ)|base.B2i32(aP == bQ) != 0 {
		goto bC
	}
	aQ = af
bD:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(aP == 1) != 0 {
		goto bE
	}
bF:
	fP = m.G1
	if fP == 0 {
		goto bG
	}
bH:
	fZ = m.G1
	if fZ == 1 {
		j = aa
		k = ab
		l = G
		n = ac
		o = ad
		p = ae
		q = 9
		goto a
	}
	goto ao
by:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(aM)))
	fB = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	af = fA
	aN = fB
	aO = fC
	goto bz
k:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = bT
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bS
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aO
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	goto bH
bA:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	aP = fJ
	goto bB
bC:
	m.StepsLeft = c - 1
	fL = Fn10703(m, af, aN, aO)
	a = m.M
	c = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		bS = af
		bT = 0
		goto k
	}
	aQ = fL
	goto bD
bE:
	m.StepsLeft = c - 1
	Fn5130(m, aQ)
	a = m.M
	c = m.StepsLeft
	bR = 1
	fO = m.G1
	if fO == bR {
		bS = aQ
		bT = bR
		goto k
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2125(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cv, cw, cx, cy, cz, av, cA, cB, cC, bq, aw, o, cD, cE, cF int32
	var cG, cH, cI, cJ, c, cK, cL, p, cM, br, cN, cO, q, cP, cQ, bs int32
	var cR, k, cS, cT, cU, cV, i, cW, cX, h, cY, cZ, c0, c1, c2, c3 int32
	var ax, c4, c5, c6, ay, az, C, c7, c8, c9, da, db, dc, dd, aA, de int32
	var bt, df, dg, D, dh, bu, di, dj, bv, bw, dk, dl, dm, dn, do, dp int32
	var aB, dq, dr, ds, bx, dt, E, du, dv, aC, dw, dx, dy, dz, dA, dB int32
	var dC, by, dD, dE, dF, dG, dH, dI, dJ, bz, dK, dL, dM, aD, bA, bB int32
	var aE, dN, bC, dO, dP, bD, dQ, dR, dS, dT, dU, dV, bE, dW, dX, dY int32
	var dZ, d0, bF, d1, j, d2, bG, d3, d4, d5, d6, d7, d8, d9, bH, ea int32
	var eb, ec, ed, ee, ef, eg, aF, eh, ei, r, ej, bI, ek, bJ, el, em int32
	var aG, en, aH, eo, ep, s, eq, bK, er, es, bL, et, aI, eu, bM, ev int32
	var bN, bO, ew, ex, ey, ez, eA, bP, eB, eC, eD, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, F, eR, bQ, eS, eT, eU, eV, eW int32
	var G, eX, eY, eZ, e0, H, t, aJ, aK, e1, e2, e3, e4, e5, e6, e7 int32
	var I, e8, bR, bS, e9, fa, J, fb, fc, bT, fd, aL, fe, bU, ff, aM int32
	var aN, aO, fg, fh, fi, fj, fk, fl, K, fm, fn, fo, fp, fq, fr, L int32
	var fs, bV, ft, fu, fv, fw, fx, N, fy, fz, fA, fB, O, u, aP, aQ int32
	var fC, fD, fE, fF, fG, fH, fI, P, fJ, bW, bX, fK, fL, Q, fM, fN int32
	var bY, fO, aR, fP, bZ, fQ, aS, aT, aU, fR, fS, fT, fU, fV, fW, R int32
	var fX, fY, fZ, f0, f1, f2, S, f3, b0, f4, f5, f6, f7, f8, T, f9 int32
	var ga, gb, gc, U, v, aV, aW, gd, ge, gf, gg, gh, gi, gj, V, gk int32
	var b1, b2, gl, gm, W, gn, gp, b3, gq, aX, gr, b4, gs, aY, aZ, a0 int32
	var gt, gu, gv, gw, gx, gy, X, gz, gA, gB, gC, gD, gE, Y, gF, b5 int32
	var gG, gH, gI, gJ, gK, Z, gL, gM, gN, gO, aa, w, a1, a2, gP, gQ int32
	var gR, gS, gT, gU, gV, ab, gW, b6, b7, gX, gY, ac, gZ, g0, b8, g1 int32
	var a3, g2, b9, g3, a4, a5, a6, g4, g5, g6, g7, g8, g9, ad, ha, hb int32
	var hc, hd, he, hf, ae, hg, hh, hi, hj, hk, hl, af, hm, hn, ho, hp int32
	var ag, x, a7, a8, hq, hr, hs, ht, hu, hv, hw, ah, hx, ca, cb, hy int32
	var hz, ai, hA, hB, cc, hC, a9, hD, cd, hE, ba, bb, bc, hF, hG, hH int32
	var hI, hJ, hK, aj, hL, hM, hN, hO, hP, hQ, l, hR, ce, hS, hT, hU int32
	var hV, hW, bd, hX, hY, hZ, ak, be, cf, h0, h1, h2, h3, h4, h5, h6 int32
	var cg, h7, h8, bf, h9, ch, ci, ia, ib, cj, ic, id, ie, ig, ih, ii int32
	var ij, bg, ik, il, im, ck, in, al, io, ip, iq, y, ir, is, it, iu int32
	var am, iv, iw, ix, iy, n, an, iz, ao, iA, iB, iC, iD, iE, ap, iF int32
	var iG, iH, iI, aq, bh, bi, bj, iJ, iK, iL, iM, iN, iO, iP, bk, iQ int32
	var iR, ar, iS, cl, cm, iT, iU, z, iV, iW, iX, iY, bl, bm, bn, iZ int32
	var i0, cn, i1, co, i2, cp, cq, cr, cs, ct, i3, i4, i5, i6, i7, i8 int32
	var as, i9, ja, jb, cu, jc, at, jd, je, jf, A, jg, jh, ji, jj, au int32
	var jk, jl, jm, jn, bo, jo, jp, d, e, f, g, jq, jr, js, jt, ju int32
	var jv, bp, jw, jx, jy int32
	B = 0
	cv = m.G1
	if cv == 2 {
		goto u
	}
	bq = B
	aw = B
	o = B
v:
	cD = m.G1
	if cD == 2 {
		goto w
	}
	c = B
x:
	cK = m.G1
	if cK == 0 {
		goto y
	}
	p = bq
z:
	cM = m.G1
	br = 0
	if base.B2i32(cM == br)|base.B2i32(c == br) != 0 {
		goto A
	}
	q = aw
B:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(c == 1) != 0 {
		goto C
	}
	k = p
D:
	cS = m.G1
	if cS == 0 {
		goto E
	}
F:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(c == 2) != 0 {
		goto G
	}
	i = q
H:
	cW = m.G1
	if cW == 0 {
		goto I
	}
	h = o
J:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(c == 3) != 0 {
		goto K
	}
	E = k
L:
	du = m.G1
	if du == 0 {
		goto M
	}
N:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(c == 4) != 0 {
		goto O
	}
	j = E
P:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(c == 5) != 0 {
		goto Q
	}
R:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(c == 6) != 0 {
		goto S
	}
T:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(c == 7) != 0 {
		goto U
	}
V:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(c == 8) != 0 {
		goto W
	}
X:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(c == 9) != 0 {
		goto Y
	}
Z:
	eP = m.G1
	if eP == 0 {
		goto aa
	}
	F = j
ab:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(c == 10) != 0 {
		goto ac
	}
ad:
	fq = m.G1
	if fq == 0 {
		goto ae
	}
	L = F
af:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(c == 11) != 0 {
		goto ag
	}
ah:
	f1 = m.G1
	if f1 == 0 {
		goto ai
	}
	S = L
aj:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(c == 12) != 0 {
		goto ak
	}
al:
	gD = m.G1
	if gD == 0 {
		goto am
	}
	Y = S
an:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(c == 13) != 0 {
		goto ao
	}
ap:
	he = m.G1
	if he == 0 {
		goto aq
	}
	ae = Y
ar:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(c == 14) != 0 {
		goto as
	}
at:
	hP = m.G1
	if hP == 0 {
		goto au
	}
	l = ae
av:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(c == 15) != 0 {
		goto aw
	}
	al = i
ax:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(c == 16) != 0 {
		goto ay
	}
	y = al
az:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(c == 17) != 0 {
		goto aA
	}
aB:
	it = m.G1
	if it == 0 {
		goto aC
	}
	am = l
aD:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(c == 18) != 0 {
		goto aE
	}
aF:
	ix = m.G1
	if ix == 0 {
		goto aG
	}
	n = am
	an = y
aH:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(c == 19) != 0 {
		goto aI
	}
	at = an
aJ:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(c == 20) != 0 {
		goto aK
	}
	A = at
aL:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(c == 21) != 0 {
		goto aM
	}
aN:
	ji = m.G1
	if ji == 0 {
		goto aO
	}
	au = n
aP:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(c == 22) != 0 {
		goto aQ
	}
aR:
	jm = m.G1
	if jm == 0 {
		goto aS
	}
	bo = au
aT:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(c == 23) != 0 {
		goto aU
	}
g:
	m.StepsLeft = b
	return
u:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(av)))
	cB = *(*int32)(unsafe.Add(a, uint32(av)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bq = cA
	aw = cC
	o = cB
	goto v
a:
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = g
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 4
	jv = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = d
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = f
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 12
	m.StepsLeft = b
	return
w:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	c = cJ
	goto x
y:
	cL = *(*int32)(unsafe.Add(a, _consts[22]))
	p = cL
	goto z
A:
	m.StepsLeft = b - 1
	cN = Fn9860(m, 16948928, 7)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		d = p
		e = aw
		f = o
		g = 0
		goto a
	}
	q = cN
	goto B
C:
	m.StepsLeft = b - 1
	cQ = Fn4319(m, p, q)
	a = m.M
	b = m.StepsLeft
	bs = 1
	cR = m.G1
	if cR == bs {
		d = p
		e = q
		f = o
		g = bs
		goto a
	}
	k = cQ
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[23])) = k
	goto F
G:
	m.StepsLeft = b - 1
	cU = Fn9860(m, 16910444, 4)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		d = k
		e = q
		f = o
		g = 2
		goto a
	}
	i = cU
	goto H
I:
	cX = *(*int32)(unsafe.Add(a, _consts[24]))
	h = cX
	goto J
K:
	cZ = m.G1
	if cZ == 2 {
		goto aV
	}
	ay = k
	az = i
	C = h
aW:
	c7 = m.G1
	if c7 == 2 {
		goto aX
	}
	aA = 0
aY:
	de = m.G1
	bt = 0
	if base.B2i32(de == bt)|base.B2i32(aA == bt) != 0 {
		goto aZ
	}
	D = C
a0:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(aA == 1) != 0 {
		goto a1
	}
a2:
	dj = m.G1
	if dj == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dt = m.G1
	if dt == 1 {
		d = k
		e = i
		f = h
		g = 3
		goto a
	}
	E = bx
	goto L
aV:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 12
	c3 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ay = c4
	az = c5
	C = c6
	goto aW
i:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bw
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bv
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	bx = 0
	goto h
aX:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aA = dd
	goto aY
aZ:
	m.StepsLeft = b - 1
	df = Fn4314(m, ay, az, C)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		bv = C
		bw = 0
		goto i
	}
	D = df
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn10974(m, D)
	a = m.M
	b = m.StepsLeft
	bu = 1
	di = m.G1
	if di == bu {
		bv = D
		bw = bu
		goto i
	}
	goto a2
a3:
	bx = D
	goto h
M:
	*(*int32)(unsafe.Add(a, _consts[25])) = E
	goto N
O:
	aC = 0
	dw = m.G1
	if dw == 2 {
		goto a4
	}
	by = aC
a5:
	dD = m.G1
	if dD == 2 {
		goto a6
	}
	bz = aC
a7:
	dK = m.G1
	dL = m.G1
	if dL != 0 {
		goto a8
	}
	dM = *(*int32)(unsafe.Add(a, _consts[26]))
	aD = 0
	bA = dM
a9:
	if bA != 0 {
		goto ba
	}
	bB = 1
bb:
	aE = 0
	dN = m.G1
	if base.B2i32(dN == aE)|base.B2i32(bz == aE) != 0 {
		goto bc
	}
	bC = aE
bd:
	if bC != 0 {
		goto be
	}
	bD = aD
bf:
	dQ = m.G1
	if dQ == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d1 = m.G1
	if d1 == 1 {
		d = E
		e = i
		f = h
		g = 4
		goto a
	}
	j = bF
	goto P
a4:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	by = dC
	goto a5
bh:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + bE
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = aD
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + bE
	bF = 0
	goto j
a6:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bz = dJ
	goto a7
a8:
	aD = by
	bA = aC
	goto a9
ba:
	bB = dK
	goto bb
bc:
	bC = bB
	goto bd
be:
	m.StepsLeft = b - 1
	dO = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto bh
	}
	bD = dO
	goto bf
bg:
	bF = bD
	goto j
Q:
	bG = 0
	d3 = m.G1
	if d3 == 2 {
		goto bi
	}
	bH = bG
bj:
	ea = m.G1
	if ea == 2 {
		goto bk
	}
	aF = bG
bl:
	eh = m.G1
	if eh == 0 {
		goto bm
	}
	r = bH
bn:
	ej = m.G1
	if r != 0 {
		goto bo
	}
	bI = 1
bp:
	if bI != 0 {
		goto bq
	}
	aH = r
br:
	eo = m.G1
	if eo == 0 {
		goto bs
	}
	s = aH
bt:
	eq = m.G1
	if s != 0 {
		goto bu
	}
	bK = 1
bv:
	if bK != 0 {
		goto bw
	}
	bM = s
bx:
	ev = m.G1
	if ev == 0 {
		goto by
	}
k:
	eG = m.G1
	if eG == 1 {
		d = j
		e = i
		f = h
		g = 5
		goto a
	}
	goto R
bi:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bH = d9
	goto bj
l:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = bO
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bP = 4
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + bP
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bN
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + bP
	goto k
bk:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aF = eg
	goto bl
bm:
	ei = *(*int32)(unsafe.Add(a, _consts[27]))
	r = ei
	goto bn
bo:
	bI = ej
	goto bp
bq:
	ek = m.G1
	bJ = 0
	if base.B2i32(ek == bJ)|base.B2i32(aF == bJ) != 0 {
		goto bz
	}
	aG = r
bA:
	en = m.G1
	if en == 0 {
		goto bB
	}
bC:
	aH = aG
	goto br
bz:
	m.StepsLeft = b - 1
	el = Fn9860(m, 16913254, 27)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		bN = r
		bO = 0
		goto l
	}
	aG = el
	goto bA
bB:
	*(*int32)(unsafe.Add(a, _consts[27])) = aG
	goto bC
bs:
	*(*int32)(unsafe.Add(a, _consts[28])) = aH
	ep = *(*int32)(unsafe.Add(a, _consts[29]))
	s = ep
	goto bt
bu:
	bK = eq
	goto bv
bw:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(aF == 1) != 0 {
		goto bD
	}
	aI = s
bE:
	eu = m.G1
	if eu == 0 {
		goto bF
	}
bG:
	bM = aI
	goto bx
bD:
	m.StepsLeft = b - 1
	es = Fn9860(m, 16913339, 32)
	a = m.M
	b = m.StepsLeft
	bL = 1
	et = m.G1
	if et == bL {
		bN = s
		bO = bL
		goto l
	}
	aI = es
	goto bE
bF:
	*(*int32)(unsafe.Add(a, _consts[29])) = aI
	goto bG
by:
	*(*int32)(unsafe.Add(a, _consts[30])) = bM
	goto k
S:
	m.StepsLeft = b - 1
	Fn2123(m)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		d = j
		e = i
		f = h
		g = 6
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn2075(m)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		d = j
		e = i
		f = h
		g = 7
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn2130(m)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		d = j
		e = i
		f = h
		g = 8
		goto a
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2059(m)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		d = j
		e = i
		f = h
		g = 9
		goto a
	}
	goto Z
aa:
	eQ = *(*int32)(unsafe.Add(a, _consts[23]))
	F = eQ
	goto ab
ac:
	bQ = 0
	eS = m.G1
	if eS == 2 {
		goto bH
	}
	H = F
	t = 16939578
	aJ = 1323
	aK = bQ
bI:
	e1 = m.G1
	if e1 == 2 {
		goto bJ
	}
	I = bQ
bK:
	e8 = m.G1
	bR = 0
	if base.B2i32(e8 == bR)|base.B2i32(I == bR) != 0 {
		goto bL
	}
	J = H
bM:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(I == 1) != 0 {
		goto bN
	}
	aL = t
bO:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(I == 2) != 0 {
		goto bP
	}
m:
	fp = m.G1
	if fp == 1 {
		d = F
		e = i
		f = h
		g = 10
		goto a
	}
	goto ad
bH:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 16
	eW = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(G)))
	eY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = eX
	t = eY
	aJ = eZ
	aK = e0
	goto bI
b:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = aO
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aM
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aK
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 16
	goto m
bJ:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	I = e7
	goto bK
bL:
	bS = 0
	m.StepsLeft = b - 1
	e9 = Fn4325(m, H, bS, 10)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		aM = H
		aN = t
		aO = bS
		goto b
	}
	J = e9
	goto bM
bN:
	m.StepsLeft = b - 1
	fc = Fn9861(m, t)
	a = m.M
	b = m.StepsLeft
	bT = 1
	fd = m.G1
	if fd == bT {
		aM = J
		aN = t
		aO = bT
		goto b
	}
	aL = fc
	goto bO
bP:
	bU = 1
	m.StepsLeft = b - 1
	Fn10817(m, J, aL, aJ, aK, bU)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == bU {
		aM = J
		aN = aL
		aO = 2
		goto b
	}
	goto m
ae:
	fr = *(*int32)(unsafe.Add(a, _consts[23]))
	L = fr
	goto af
ag:
	bV = 0
	ft = m.G1
	if ft == 2 {
		goto bQ
	}
	O = L
	u = 16844308
	aP = 1324
	aQ = bV
bR:
	fC = m.G1
	if fC == 2 {
		goto bS
	}
	P = bV
bT:
	fJ = m.G1
	bW = 0
	if base.B2i32(fJ == bW)|base.B2i32(P == bW) != 0 {
		goto bU
	}
	Q = O
bV:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(P == 1) != 0 {
		goto bW
	}
	aR = u
bX:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(P == 2) != 0 {
		goto bY
	}
n:
	f0 = m.G1
	if f0 == 1 {
		d = L
		e = i
		f = h
		g = 11
		goto a
	}
	goto ah
bQ:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 16
	fx = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(N)))
	fz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = fy
	u = fz
	aP = fA
	aQ = fB
	goto bR
c:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = aU
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aS
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aQ
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 16
	goto n
bS:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	P = fI
	goto bT
bU:
	bX = 0
	m.StepsLeft = b - 1
	fK = Fn4325(m, O, bX, 10)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		aS = O
		aT = u
		aU = bX
		goto c
	}
	Q = fK
	goto bV
bW:
	m.StepsLeft = b - 1
	fN = Fn9861(m, u)
	a = m.M
	b = m.StepsLeft
	bY = 1
	fO = m.G1
	if fO == bY {
		aS = Q
		aT = u
		aU = bY
		goto c
	}
	aR = fN
	goto bX
bY:
	bZ = 1
	m.StepsLeft = b - 1
	Fn10817(m, Q, aR, aP, aQ, bZ)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == bZ {
		aS = Q
		aT = aR
		aU = 2
		goto c
	}
	goto n
ai:
	f2 = *(*int32)(unsafe.Add(a, _consts[23]))
	S = f2
	goto aj
ak:
	b0 = 0
	f4 = m.G1
	if f4 == 2 {
		goto bZ
	}
	U = S
	v = 16885607
	aV = 1325
	aW = b0
b0:
	gd = m.G1
	if gd == 2 {
		goto b1
	}
	V = b0
b2:
	gk = m.G1
	b1 = 0
	if base.B2i32(gk == b1)|base.B2i32(V == b1) != 0 {
		goto b3
	}
	W = U
b4:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(V == 1) != 0 {
		goto b5
	}
	aX = v
b6:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(V == 2) != 0 {
		goto b7
	}
o:
	gC = m.G1
	if gC == 1 {
		d = S
		e = i
		f = h
		g = 12
		goto a
	}
	goto al
bZ:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 16
	f8 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(T)))
	ga = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = f9
	v = ga
	aV = gb
	aW = gc
	goto b0
d:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = a0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aY
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aW
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 16
	goto o
b1:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	V = gj
	goto b2
b3:
	b2 = 0
	m.StepsLeft = b - 1
	gl = Fn4325(m, U, b2, 10)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		aY = U
		aZ = v
		a0 = b2
		goto d
	}
	W = gl
	goto b4
b5:
	m.StepsLeft = b - 1
	gp = Fn9861(m, v)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	gq = m.G1
	if gq == b3 {
		aY = W
		aZ = v
		a0 = b3
		goto d
	}
	aX = gp
	goto b6
b7:
	b4 = 1
	m.StepsLeft = b - 1
	Fn10817(m, W, aX, aV, aW, b4)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == b4 {
		aY = W
		aZ = aX
		a0 = 2
		goto d
	}
	goto o
am:
	gE = *(*int32)(unsafe.Add(a, _consts[23]))
	Y = gE
	goto an
ao:
	b5 = 0
	gG = m.G1
	if gG == 2 {
		goto b8
	}
	aa = Y
	w = 16940664
	a1 = 1326
	a2 = b5
b9:
	gP = m.G1
	if gP == 2 {
		goto ca
	}
	ab = b5
cb:
	gW = m.G1
	b6 = 0
	if base.B2i32(gW == b6)|base.B2i32(ab == b6) != 0 {
		goto cc
	}
	ac = aa
cd:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(ab == 1) != 0 {
		goto ce
	}
	a3 = w
cf:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(ab == 2) != 0 {
		goto cg
	}
p:
	hd = m.G1
	if hd == 1 {
		d = Y
		e = i
		f = h
		g = 13
		goto a
	}
	goto ap
b8:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 16
	gK = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(Z)))
	gM = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = gL
	w = gM
	a1 = gN
	a2 = gO
	goto b9
e:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = a6
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = a4
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = a2
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 16
	goto p
ca:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	ab = gV
	goto cb
cc:
	b7 = 0
	m.StepsLeft = b - 1
	gX = Fn4325(m, aa, b7, 10)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		a4 = aa
		a5 = w
		a6 = b7
		goto e
	}
	ac = gX
	goto cd
ce:
	m.StepsLeft = b - 1
	g0 = Fn9861(m, w)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	g1 = m.G1
	if g1 == b8 {
		a4 = ac
		a5 = w
		a6 = b8
		goto e
	}
	a3 = g0
	goto cf
cg:
	b9 = 1
	m.StepsLeft = b - 1
	Fn10817(m, ac, a3, a1, a2, b9)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == b9 {
		a4 = ac
		a5 = a3
		a6 = 2
		goto e
	}
	goto p
aq:
	hf = *(*int32)(unsafe.Add(a, _consts[23]))
	ae = hf
	goto ar
as:
	hh = m.G1
	if hh == 2 {
		goto ch
	}
	ag = ae
	x = 16800002
	a7 = 1327
	a8 = -1
ci:
	hq = m.G1
	if hq == 2 {
		goto cj
	}
	ah = 0
ck:
	hx = m.G1
	ca = 0
	if base.B2i32(hx == ca)|base.B2i32(ah == ca) != 0 {
		goto cl
	}
	ai = ag
cm:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(ah == 1) != 0 {
		goto cn
	}
	a9 = x
co:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(ah == 2) != 0 {
		goto cp
	}
q:
	hO = m.G1
	if hO == 1 {
		d = ae
		e = i
		f = h
		g = 14
		goto a
	}
	goto at
ch:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 16
	hl = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(af)))
	hn = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = hm
	x = hn
	a7 = ho
	a8 = hp
	goto ci
f:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = bc
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ba
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = a8
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 16
	goto q
cj:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	ah = hw
	goto ck
cl:
	cb = 0
	m.StepsLeft = b - 1
	hy = Fn4325(m, ag, cb, 10)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		ba = ag
		bb = x
		bc = cb
		goto f
	}
	ai = hy
	goto cm
cn:
	m.StepsLeft = b - 1
	hB = Fn9861(m, x)
	a = m.M
	b = m.StepsLeft
	cc = 1
	hC = m.G1
	if hC == cc {
		ba = ai
		bb = x
		bc = cc
		goto f
	}
	a9 = hB
	goto co
cp:
	cd = 1
	m.StepsLeft = b - 1
	Fn10817(m, ai, a9, a7, a8, cd)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == cd {
		ba = ai
		bb = a9
		bc = 2
		goto f
	}
	goto q
au:
	hQ = *(*int32)(unsafe.Add(a, _consts[23]))
	l = hQ
	goto av
aw:
	ce = 0
	hS = m.G1
	if hS == 2 {
		goto cq
	}
	ak = 16952222
	be = 6
	cf = ce
cr:
	h0 = m.G1
	if h0 == 2 {
		goto cs
	}
	cg = ce
ct:
	h7 = m.G1
	if h7 == 0 {
		goto cu
	}
	bf = cf
cv:
	h9 = m.G1
	ch = 0
	if base.B2i32(h9 == ch)|base.B2i32(cg == ch) != 0 {
		goto cw
	}
	cj = ak
cx:
	ic = m.G1
	if ic == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	in = m.G1
	if in == 1 {
		d = l
		e = i
		f = h
		g = 15
		goto a
	}
	al = ck
	goto ax
cq:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 12
	hW = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(bd)))
	hY = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	ak = hX
	be = hY
	cf = hZ
	goto cr
cz:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ci
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ak
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bf
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 12
	ck = 0
	goto r
cs:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	cg = h6
	goto ct
cu:
	h8 = *(*int32)(unsafe.Add(a, _consts[24]))
	bf = h8
	goto cv
cw:
	ci = 0
	m.StepsLeft = b - 1
	ia = Fn9419(m, bf, ak, be, ci)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		goto cz
	}
	cj = ia
	goto cx
cy:
	ck = cj
	goto r
ay:
	m.StepsLeft = b - 1
	ip = Fn7517(m, al)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		d = l
		e = al
		f = h
		g = 16
		goto a
	}
	y = ip
	goto az
aA:
	m.StepsLeft = b - 1
	Fn10639(m, l, 16924861, y)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		d = l
		e = y
		f = h
		g = 17
		goto a
	}
	goto aB
aC:
	iu = *(*int32)(unsafe.Add(a, _consts[23]))
	am = iu
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn10639(m, am, 16922352, 6110001)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		d = am
		e = y
		f = h
		g = 18
		goto a
	}
	goto aF
aG:
	iy = *(*int32)(unsafe.Add(a, _consts[23]))
	n = iy
	an = 19316600
	goto aH
aI:
	ao = 0
	iA = m.G1
	if iA == 2 {
		goto cA
	}
	aq = an
	bh = ao
	bi = ao
	bj = ao
cB:
	iJ = m.G1
	if iJ == 2 {
		goto cC
	}
	bk = ao
cD:
	iQ = m.G1
	if iQ == 0 {
		goto cE
	}
	ar = aq
cF:
	iS = m.G1
	cl = 0
	if base.B2i32(iS == cl)|base.B2i32(bk == cl) != 0 {
		goto cG
	}
cH:
	iU = m.G1
	if iU == 0 {
		goto cI
	}
	z = ar
cJ:
	iV = m.G1
	if iV == 0 {
		goto cK
	}
	bl = bh
	bm = bi
	bn = bj
cL:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(bk == 1) != 0 {
		goto cM
	}
	co = z
cN:
	i2 = m.G1
	if i2 == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jc = m.G1
	if jc == 1 {
		d = n
		e = an
		f = h
		g = 19
		goto a
	}
	at = cu
	goto aJ
cA:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 16
	iE = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(ap)))
	iG = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = iF
	bh = iI
	bi = iG
	bj = iH
	goto cB
t:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = ct
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 4
	i8 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cp
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = cq
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 16
	cu = 0
	goto s
cC:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	bk = iP
	goto cD
cE:
	if aq != 0 {
		z = aq
		goto cJ
	}
	iR = *(*int32)(unsafe.Add(a, _consts[31]))
	ar = iR
	goto cF
cG:
	cm = 0
	m.StepsLeft = b - 1
	Fn4959(m, ar, 16846072, cm)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		cp = ar
		cq = bh
		cr = bi
		cs = bj
		ct = cm
		goto t
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	iW = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	iX = Fn12576(m, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iY = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	bl = iX
	bm = iY
	bn = iW
	goto cL
cM:
	m.StepsLeft = b - 1
	i0 = Fn9388(m, bn, z, bl, bm)
	a = m.M
	b = m.StepsLeft
	cn = 1
	i1 = m.G1
	if i1 == cn {
		cp = z
		cq = bl
		cr = bm
		cs = bn
		ct = cn
		goto t
	}
	co = i0
	goto cN
cO:
	cu = co
	goto s
aK:
	m.StepsLeft = b - 1
	je = Fn7517(m, at)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		d = n
		e = at
		f = h
		g = 20
		goto a
	}
	A = je
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn10639(m, n, 16924912, A)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		d = n
		e = A
		f = h
		g = 21
		goto a
	}
	goto aN
aO:
	jj = *(*int32)(unsafe.Add(a, _consts[23]))
	au = jj
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn10639(m, au, 16920423, 0)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		d = au
		e = A
		f = h
		g = 22
		goto a
	}
	goto aR
aS:
	jn = *(*int32)(unsafe.Add(a, _consts[23]))
	bo = jn
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn10639(m, bo, 16920394, 0)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		d = bo
		e = A
		f = h
		g = 23
		goto a
	}
	goto g
	goto g
}
func Fn2164(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aJ, aK, aL, aM, aN, k, aO, aP, aQ, aR, aS, c, s, X, Y int32
	var Z, aT, aU, aV, aW, aX, aY, aZ, f, a0, a1, aa, l, ab, ac, ad int32
	var a2, a3, ae, t, u, v, d, a4, af, Q, a5, ag, a6, a7, ah, w int32
	var x, a8, ai, a9, aj, ba, bb, ak, y, n, bc, al, bd, am, be, bf int32
	var bg, z, bh, bi, bj, an, A, o, bk, ao, bl, bm, bn, bo, B, bp int32
	var bq, br, ap, e, C, bs, D, bt, bu, bv, aq, bw, ar, as, at, E int32
	var bx, by, bz, R, bA, bB, F, bC, bD, G, bE, bF, bG, S, bH, bI int32
	var bJ, bK, bL, au, av, aw, bM, bN, H, bO, bP, T, bQ, ax, ay, I int32
	var j, bR, bS, bT, az, bU, aA, aB, aC, J, bV, bW, bX, U, p, bY int32
	var bZ, K, b0, b1, L, b2, b3, b4, V, b5, b6, aD, b7, b8, aE, aF int32
	var aG, aH, W, b9, ca, N, cb, cc, O, P, cd, aI, g, h, i, ce int32
	var cf, cg, ch, ci, cj, q, ck, cl, cm int32
	_, _, _, _ = bI, bK, b6, b7
	r = 0
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	c = l0
	s = l1
	X = r
	Y = r
	Z = r
g:
	aT = m.G1
	if aT == 2 {
		goto h
	}
	f = r
i:
	a0 = m.G1
	if a0 == 0 {
		goto j
	}
	aa = Z
k:
	l = s
	ab = X
	ac = Y
	ad = aa
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	t = l
	u = ab
	v = ac
	d = ad
n:
	a4 = m.G1
	if v != 0 {
		goto o
	}
	af = 1
p:
	Q = 0
	a5 = m.G1
	if base.B2i32(a5 == Q)|base.B2i32(f == Q) != 0 {
		goto q
	}
	ag = Q
r:
	if ag != 0 {
		goto s
	}
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	w = u
	x = v
v:
	a8 = m.G1
	if x != 0 {
		goto w
	}
	ai = 1
x:
	if ai != 0 {
		goto y
	}
z:
	bb = m.G1
	if bb == 0 {
		goto A
	}
	y = w
	n = x
B:
	bc = m.G1
	if n != 0 {
		goto C
	}
	al = 1
D:
	if al != 0 {
		goto E
	}
F:
	bf = m.G1
	if bf == 0 {
		goto G
	}
	z = y
H:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
J:
	bj = m.G1
	if bj == 0 {
		goto K
	}
	A = z
	o = n
L:
	bk = m.G1
	if o != 0 {
		goto M
	}
	ao = 1
N:
	if ao != 0 {
		goto O
	}
P:
	bn = m.G1
	if bn == 0 {
		goto Q
	}
	B = A
R:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
T:
	br = m.G1
	if br == 0 {
		goto U
	}
	e = B
	C = o
V:
	bs = m.G1
	if bs == 0 {
		goto W
	}
	D = C
X:
	bt = m.G1
	if bt == 0 {
		goto Y
	}
	E = D
Z:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
ab:
	bz = m.G1
	if bz == 0 {
		I = e
		j = E
		goto b
	}
	R = E
d:
	bA = m.G1
	if bA == 0 {
		goto ac
	}
	F = R
ad:
	bC = m.G1
	if bC == 0 {
		goto ae
	}
	G = F
af:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
	S = G
ah:
	bH = m.G1
	if bH == 0 {
		goto ai
	}
	av = S
aj:
	aw = av
ak:
	bM = m.G1
	if bM == 0 {
		goto al
	}
	H = aw
am:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 8) != 0 {
		goto an
	}
ao:
	T = H
ap:
	bQ = m.G1
	if bQ == 0 {
		goto aq
	}
	ay = e
ar:
	I = ay
	j = T
b:
	bR = m.G1
	if bR == 0 {
		goto as
	}
	J = I
at:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
av:
	bX = m.G1
	if bX == 0 {
		O = J
		P = j
		goto c
	}
	U = J
	p = j
e:
	bY = m.G1
	if bY == 0 {
		goto aw
	}
	K = U
ax:
	b0 = m.G1
	if b0 == 0 {
		goto ay
	}
	L = K
az:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 10) != 0 {
		goto aA
	}
	V = L
aB:
	b5 = m.G1
	if b5 == 0 {
		goto aC
	}
	aF = V
	aG = p
aD:
	aH = aF
	W = aG
aE:
	b9 = m.G1
	if b9 == 0 {
		goto aF
	}
	N = aH
aG:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 11) != 0 {
		goto aH
	}
aI:
	O = N
	P = W
c:
	cd = m.G1
	if t != 0 {
		goto aJ
	}
	aI = 1
aK:
	if aI == 0 {
		l = t
		ab = O
		ac = P
		ad = d
		goto l
	}
aL:
	m.StepsLeft = b
	return
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aO
	s = aS
	X = aP
	Y = aQ
	Z = aR
	goto g
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = i
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	m.StepsLeft = b
	return
h:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	f = aZ
	goto i
j:
	a1 = base.B2i32(s == 0)
	if s == 0 {
		goto aL
	}
	aa = a1
	goto k
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+16))
	t = a3
	u = ae
	v = base.B2i32(ae == 0)
	d = l
	goto n
o:
	af = a4
	goto p
q:
	ag = af
	goto r
s:
	m.StepsLeft = b - 1
	Fn2166(m, c, u)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		g = u
		h = v
		i = 0
		goto a
	}
	goto t
u:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = ah
	x = base.B2i32(ah == 0)
	goto v
w:
	ai = a8
	goto x
y:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(f == 1) != 0 {
		goto aM
	}
aN:
	goto z
aM:
	m.StepsLeft = b - 1
	Fn2411(m, c, w)
	a = m.M
	b = m.StepsLeft
	aj = 1
	ba = m.G1
	if ba == aj {
		g = w
		h = x
		i = aj
		goto a
	}
	goto aN
A:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = ak
	n = base.B2i32(ak == 0)
	goto B
C:
	al = bc
	goto D
E:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 2) != 0 {
		goto aO
	}
aP:
	goto F
aO:
	am = 1
	m.StepsLeft = b - 1
	Fn2755(m, c, y, am)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == am {
		g = y
		h = n
		i = 2
		goto a
	}
	goto aP
G:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	z = bg
	goto H
I:
	m.StepsLeft = b - 1
	Fn2167(m, c, z)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = z
		h = n
		i = 3
		goto a
	}
	goto J
K:
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	A = an
	o = base.B2i32(an == 0)
	goto L
M:
	ao = bk
	goto N
O:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(f == 4) != 0 {
		goto aQ
	}
aR:
	goto P
aQ:
	m.StepsLeft = b - 1
	Fn2868(m, c, A)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		g = A
		h = o
		i = 4
		goto a
	}
	goto aR
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = bo
	goto R
S:
	m.StepsLeft = b - 1
	Fn2754(m, c, B)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		g = B
		h = o
		i = 5
		goto a
	}
	goto T
U:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+32))
	e = ap
	C = base.B2i32(ap == 0)
	goto V
W:
	if C != 0 {
		T = C
		goto ap
	}
	D = base.B2i32(c == 0)
	goto X
Y:
	if D != 0 {
		R = D
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bu) <= uint32(e) {
		goto aS
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bv) <= uint32(e) {
		goto aT
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(e) < uint32(bw)) {
		ar = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = ar
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = e
		I = e
		j = ar
		goto b
	}
aS:
	as = *(*int32)(unsafe.Add(a, uint32(c)+552))
	at = base.B2i32(as == 0)
	if as == 0 {
		R = at
		goto d
	}
	E = at
	goto Z
aT:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	I = e
	j = aq
	goto b
aa:
	m.StepsLeft = b - 1
	Fn2165(m, c, e)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		g = e
		h = E
		i = 6
		goto a
	}
	goto ab
ac:
	bB = *(*int32)(unsafe.Add(a, _consts[32]))
	F = base.B2i32(bB == 0)
	goto ad
ae:
	if F != 0 {
		aw = F
		goto ak
	}
	bD = *(*int32)(unsafe.Add(a, _consts[33]))
	G = bD
	goto af
ag:
	m.StepsLeft = b - 1
	bF = m.T0[G].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		g = e
		h = G
		i = 7
		goto a
	}
	S = bF
	goto ah
ai:
	bI = 20090600
	bJ = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = bJ - S
	bK = 20090636
	bL = *(*int32)(unsafe.Add(a, _consts[35]))
	au = bL - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = au
	av = au
	goto aj
al:
	bN = *(*int32)(unsafe.Add(a, _consts[36]))
	H = bN
	goto am
an:
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		g = e
		h = H
		i = 8
		goto a
	}
	goto ao
aq:
	ax = base.B2i32(c == 0)
	if c == 0 {
		U = ax
		p = T
		goto e
	}
	ay = ax
	goto ar
as:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bS) <= uint32(d) {
		goto aU
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bT) <= uint32(d) {
		goto aV
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(bU)) {
		aA = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aA
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		O = aA
		P = j
		goto c
	}
aU:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+552))
	aC = base.B2i32(aB == 0)
	if aB == 0 {
		U = aC
		p = j
		goto e
	}
	J = aC
	goto at
aV:
	az = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	O = az
	P = j
	goto c
au:
	m.StepsLeft = b - 1
	Fn2165(m, c, d)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		g = J
		h = j
		i = 9
		goto a
	}
	goto av
aw:
	bZ = *(*int32)(unsafe.Add(a, _consts[32]))
	K = base.B2i32(bZ == 0)
	goto ax
ay:
	if K != 0 {
		aH = K
		W = p
		goto aE
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[33]))
	L = b1
	goto az
aA:
	m.StepsLeft = b - 1
	b3 = m.T0[L].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		g = L
		h = p
		i = 10
		goto a
	}
	V = b3
	goto aB
aC:
	b6 = 20090600
	aD = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = aD - V
	b7 = 20090636
	b8 = *(*int32)(unsafe.Add(a, _consts[35]))
	aE = b8 - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = aE
	aF = aE
	aG = aD
	goto aD
aF:
	ca = *(*int32)(unsafe.Add(a, _consts[36]))
	N = ca
	goto aG
aH:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		g = N
		h = W
		i = 11
		goto a
	}
	goto aI
aJ:
	aI = cd
	goto aK
}
func Fn2275(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aQ, aR, aS, aT, aU, j, aV, aW, aX, aY, aZ, a0, a1, b, Q int32
	var ad, R, S, ae, T, a2, a3, a4, a5, a6, a7, a8, k, a9, af, ba int32
	var D, U, bb, ag, ah, ai, l, aj, ak, n, g, bc, al, am, bd, E int32
	var V, e, be, an, d, F, bf, bg, bh, ao, bi, ap, bj, z, bk, aq int32
	var bl, ar, bm, bn, bo, bp, G, bq, br, H, bs, bt, as, bu, W, bv int32
	var bw, bx, by, bz, at, au, av, bA, bB, I, bC, bD, X, bE, aw, Y int32
	var bF, ax, Z, ay, az, aA, A, q, h, bG, aB, J, aC, aD, aE, aF int32
	var aG, bH, bI, aH, aI, aJ, K, B, aK, L, bJ, o, r, bK, aa, f int32
	var C, bL, bM, bN, bO, bP, bQ, N, bR, aL, bS, bT, bU, bV, bW, O int32
	var bX, bY, P, bZ, b0, b1, ab, b2, b3, b4, b5, b6, aM, aN, aO, aP int32
	var b7, b8, ac, b9, ca, cb, s, t, u, v, w, x, y, cc, cd, ce int32
	var cf, cg, ch, p, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq int64
	_, _, _, _ = bw, by, b3, b5
	i = 0
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	b = l0
	Q = i
	ad = i
	R = i
	S = i
	ae = i
	T = i
f:
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	k = i
h:
	a9 = m.G1
	if a9 == 0 {
		goto i
	}
	D = ad
	U = ae
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	ag = D
	ah = T
l:
	ai = Q
	l = ag
	aj = R
	ak = S
	n = U
	g = ah
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bc = m.G1
	if bc == 0 {
		goto n
	}
	E = ai
	V = aj
	e = ak
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	d = E
	F = V
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	z = F
s:
	bk = m.G1
	if z != 0 {
		goto t
	}
	aq = 1
u:
	if aq != 0 {
		goto v
	}
w:
	bo = m.G1
	if bo == 0 {
		goto x
	}
	G = z
y:
	bq = m.G1
	if bq == 0 {
		goto z
	}
	H = G
A:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(k == 1) != 0 {
		goto B
	}
	W = H
C:
	bv = m.G1
	if bv == 0 {
		goto D
	}
	au = W
E:
	av = au
F:
	bA = m.G1
	if bA == 0 {
		goto G
	}
	I = av
H:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(k == 2) != 0 {
		goto I
	}
J:
	X = I
K:
	bE = m.G1
	if bE == 0 {
		goto L
	}
	aw = d
	Y = X
M:
	bF = m.G1
	if bF == 0 {
		goto N
	}
	az = aw
	aA = g
O:
	A = az
	q = Y
	h = aA
b:
	bG = m.G1
	if bG == 0 {
		goto P
	}
	aE = A
	aF = l
	aG = n
Q:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	aH = aF
S:
	aI = aE
	aJ = aH
	K = q
	B = e
	aK = aG
	L = h
T:
	bJ = m.G1
	if bJ == 0 {
		goto U
	}
	aa = aI
	f = aJ
	C = aK
V:
	bL = m.G1
	if bL == 0 {
		goto W
	}
	N = aa
X:
	bR = m.G1
	if N != 0 {
		goto Y
	}
	aL = 1
Z:
	if aL != 0 {
		goto aa
	}
ab:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	O = N
ad:
	bX = m.G1
	if bX == 0 {
		goto ae
	}
	P = O
af:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(k == 4) != 0 {
		goto ag
	}
	ab = B
ah:
	b2 = m.G1
	if b2 == 0 {
		goto ai
	}
	aN = P
aj:
	aO = aN
	aP = ab
ak:
	b7 = m.G1
	if b7 == 0 {
		goto al
	}
	ac = aO
am:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(k == 5) != 0 {
		goto an
	}
c:
	cb = m.G1
	if cb == 0 {
		goto ao
	}
d:
	m.StepsLeft = c
	return
e:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = aV
	Q = a1
	ad = aW
	R = a0
	S = aY
	ae = aX
	T = aZ
	goto f
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = y
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = x
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 28
	m.StepsLeft = c
	return
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	k = a8
	goto h
i:
	af = 2
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = base.B2i32(af < ba)
	U = af
	goto j
k:
	if D != 0 {
		ag = 36
		ah = 2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	aI = Q
	aJ = D
	K = R
	B = S
	aK = U
	L = T
	goto T
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = l + al
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	E = bd
	V = al
	e = am - 4
	goto o
p:
	if E != 0 {
		aw = E
		Y = V
		goto M
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	d = an
	F = base.B2i32(an == 0)
	goto q
r:
	if F != 0 {
		X = F
		goto K
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(bg) <= uint32(d) {
		goto ap
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bh) <= uint32(d) {
		goto aq
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(bi)) {
		ap = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = ap
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		A = d
		q = ap
		h = g
		goto b
	}
ap:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+552))
	z = base.B2i32(bj == 0)
	goto s
aq:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	A = d
	q = ao
	h = g
	goto b
t:
	aq = bk
	goto u
v:
	bl = m.G1
	ar = 0
	if base.B2i32(bl == ar)|base.B2i32(k == ar) != 0 {
		goto ar
	}
as:
	bn = m.G1
	if bn == 0 {
		goto at
	}
	goto w
ar:
	m.StepsLeft = c - 1
	Fn2165(m, b, d)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		s = d
		t = l
		u = z
		v = e
		w = n
		x = g
		y = 0
		goto a
	}
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	A = d
	q = z
	h = g
	goto b
x:
	bp = *(*int32)(unsafe.Add(a, _consts[32]))
	G = base.B2i32(bp == 0)
	goto y
z:
	if G != 0 {
		av = G
		goto F
	}
	br = *(*int32)(unsafe.Add(a, _consts[33]))
	H = br
	goto A
B:
	m.StepsLeft = c - 1
	bt = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	as = 1
	bu = m.G1
	if bu == as {
		s = d
		t = l
		u = H
		v = e
		w = n
		x = g
		y = as
		goto a
	}
	W = bt
	goto C
D:
	bw = 20090600
	bx = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = bx - W
	by = 20090636
	bz = *(*int32)(unsafe.Add(a, _consts[35]))
	at = bz - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = at
	au = at
	goto E
G:
	bB = *(*int32)(unsafe.Add(a, _consts[36]))
	I = bB
	goto H
I:
	m.StepsLeft = c - 1
	m.T0[I].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		s = d
		t = l
		u = I
		v = e
		w = n
		x = g
		y = 2
		goto a
	}
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	A = d
	q = X
	h = g
	goto b
N:
	ax = base.B2i32(n <= g)
	if ax == 0 {
		goto au
	}
	ay = ax
av:
	az = ay
	aA = g + 1
	goto O
au:
	Z = Y + g<<4
	cl = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = cm
	ay = Z
	goto av
P:
	aB = l + 16
	J = n + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = base.B2i32(J < aC)
	if J < aC {
		ai = aD
		l = aB
		aj = q
		ak = e
		n = J
		g = h
		goto m
	}
	aE = aD
	aF = aB
	aG = J
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	bI = base.B2i32(2 < h)
	if 2 < h {
		goto d
	}
	aH = bI
	goto S
U:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = b + 484
	if o == r {
		goto d
	}
	cn = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(r))) = cq
	bK = *(*int32)(unsafe.Add(a, uint32(b)+380))
	aa = base.B2i32(uint32(bK) <= uint32(o))
	f = o
	C = r
	goto V
W:
	if aa != 0 {
		goto aw
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bM) <= uint32(f) {
		goto ax
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(f) < uint32(bO)) {
		bP = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = bP
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
		goto c
	}
aw:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+552))
	N = base.B2i32(bQ == 0)
	goto X
ax:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f
	goto c
Y:
	aL = bR
	goto Z
aa:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(k == 3) != 0 {
		goto ay
	}
az:
	bU = m.G1
	if bU == 0 {
		goto c
	}
	goto ab
ay:
	m.StepsLeft = c - 1
	Fn2165(m, b, f)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		s = N
		t = f
		u = K
		v = B
		w = C
		x = L
		y = 3
		goto a
	}
	goto az
ac:
	bW = *(*int32)(unsafe.Add(a, _consts[32]))
	O = base.B2i32(bW == 0)
	goto ad
ae:
	if O != 0 {
		aO = O
		aP = B
		goto ak
	}
	bY = *(*int32)(unsafe.Add(a, _consts[33]))
	P = bY
	goto af
ag:
	m.StepsLeft = c - 1
	b0 = m.T0[P].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		s = P
		t = f
		u = K
		v = B
		w = C
		x = L
		y = 4
		goto a
	}
	ab = b0
	goto ah
ai:
	b3 = 20090600
	b4 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = b4 - ab
	b5 = 20090636
	b6 = *(*int32)(unsafe.Add(a, _consts[35]))
	aM = b6 - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = aM
	aN = aM
	goto aj
al:
	b8 = *(*int32)(unsafe.Add(a, _consts[36]))
	ac = b8
	goto am
an:
	m.StepsLeft = c - 1
	m.T0[ac].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		s = ac
		t = f
		u = K
		v = aP
		w = C
		x = L
		y = 5
		goto a
	}
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	goto d
}
func Fn2368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, r, s, f, aI int32
	var aJ, bu, bv, bw, bx, by, bz, bA, e, bB, aK, bC, w, p, bD, bE int32
	var aL, bF, bG, al, bH, J, bI, aM, aN, K, S, bJ, bK, aO, bL, L int32
	var bM, bN, aP, bO, x, T, bP, aQ, bQ, bR, bS, bT, bU, bV, bW, c int32
	var U, N, am, bX, V, bY, bZ, y, D, b0, b1, b2, W, b3, b4, aR int32
	var b5, q, an, b6, aS, aT, ao, b7, b8, aU, b9, aV, aW, ca, cb, cc int32
	var cd, ce, ap, O, aX, aq, cf, cg, P, E, ch, ci, cj, X, ck, aY int32
	var cl, ar, F, z, cm, cn, co, t, cp, as, cq, Q, cr, cs, ct, cu int32
	var Y, cv, at, cw, cx, cy, cz, cA, aZ, cB, cC, d, Z, cD, cE, cF int32
	var cG, cH, cI, cJ, a0, cK, cL, aa, a1, cM, cN, a2, ab, cO, a3, cP int32
	var au, av, aw, cQ, a4, cR, cS, a5, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var a6, c1, c2, c3, ax, c4, ay, c5, ac, ad, R, a7, a8, c6, c7, az int32
	var a9, ba, ae, af, aA, c8, c9, da, aB, db, aC, aD, aE, bb, bc, dc int32
	var aF, dd, de, df, bd, G, dg, g, h, i, j, k, l, dh, di, dj int32
	var dk, dl, dm, A, dn, do, dp int32
	var dq, H, dr, ag, aG, be, bf, ah, ai, ds, B, bg, dt, aj, bh, n int64
	var du, I, dv, bi, C, u, aH, bj, o float64
	ak = 0
	bk = m.G1
	if bk == 2 {
		goto f
	}
	r = l0
	s = l1
	f = l2
	aI = ak
	aJ = ak
	H = 0
	I = float64(0)
g:
	bu = m.G1
	if bu == 2 {
		goto h
	}
	e = ak
i:
	bB = m.G1
	if bB == 0 {
		goto j
	}
	w = aI
	p = aJ
k:
	bD = m.G1
	if bD == 0 {
		goto l
	}
	ag = H
m:
	bE = m.G1
	aL = 0
	if base.B2i32(bE == aL)|base.B2i32(e == aL) != 0 {
		goto n
	}
	al = r
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	J = al
	aG = ag
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	K = s
	S = w
	ah = aG
	C = I
s:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	L = f
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	x = J
	T = K
w:
	bP = m.G1
	if T != 0 {
		goto x
	}
	aQ = 1
y:
	if aQ != 0 {
		goto z
	}
A:
	bT = m.G1
	if bT == 0 {
		goto B
	}
d:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	c = x
	U = T
	N = L
	am = S
	ai = ah
	u = C
D:
	bX = m.G1
	if bX != 0 {
		goto E
	}
	V = base.B2i32(am&1024 == 0)
F:
	bY = m.G1
	if bY == 0 {
		goto G
	}
	y = U
	D = V
H:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	W = N
J:
	b3 = m.G1
	if b3 == 0 {
		goto K
	}
	q = W
	an = p
L:
	b6 = m.G1
	if b6|an == 0 {
		goto M
	}
	ao = an
N:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	aU = ao
Q:
	b9 = m.G1
	if b9 == 0 {
		goto R
	}
	ap = y
	O = q
	aX = D
	aq = aU
S:
	cf = m.G1
	if cf == 0 {
		goto T
	}
	P = ap
	E = aX
	B = ai
U:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
	X = O
W:
	ck = m.G1
	if ck == 0 {
		goto X
	}
	ar = P
	F = X
	z = aq
Y:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
	t = ar
aa:
	cp = m.G1
	if cp == 0 {
		goto ab
	}
	Q = E
ac:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
ae:
	ct = m.G1
	if ct == 0 {
		goto af
	}
	Y = c
ag:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
	ay = Y
ai:
	c5 = m.G1
	if c5 == 0 {
		goto aj
	}
	ac = ay
	ad = t
	R = F
	a7 = Q
	a8 = z
	bg = B
	aH = u
ak:
	c6 = m.G1
	if c6 == 0 {
		goto al
	}
	ae = R
	af = a7
	aA = a8
	aj = bg
am:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 9) != 0 {
		goto an
	}
	aB = ac
ao:
	db = m.G1
	if db == 0 {
		goto ap
	}
	aC = aB
	aD = ad
	aE = ae
	bb = af
	bc = aA
	bh = aj
	bj = aH
aq:
	dc = m.G1
	if dc != 0 {
		goto ar
	}
	aF = aD - 1
as:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(e == 10) != 0 {
		goto at
	}
	bd = aE
au:
	G = bd
b:
	dg = m.G1
	if dg == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 36
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dq = *(*int64)(unsafe.Add(a, uint32(v)+20))
	du = *(*float64)(unsafe.Add(a, uint32(v)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	r = bp
	s = bt
	f = bq
	aI = br
	aJ = bs
	H = dq
	I = du
	goto g
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = l
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(A)+20)) = n
	*(*float64)(unsafe.Add(a, uint32(A)+28)) = o
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 36
	m.StepsLeft = b
	return 0
h:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	e = bA
	goto i
j:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aK&63)+uint32(_consts[37]))))
	w = aK
	p = bC - 1
	goto k
l:
	switch p {
	case 0:
	case 1:
		J = r
		aG = H
		goto q
	case 2:
		ac = r
		ad = s
		R = f
		a7 = w
		a8 = p
		bg = H
		aH = I
		goto ak
	case 3:
		c = r
		U = s
		N = f
		am = w
		ai = H
		u = I
		goto D
	default:
		aC = r
		aD = s
		aE = f
		bb = w
		bc = p
		bh = H
		bj = I
		goto aq
	}
	dr = *(*int64)(unsafe.Add(a, uint32(f)))
	ag = dr
	goto m
n:
	m.StepsLeft = b - 1
	bF = Fn2364(m, r, s, ag)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		g = r
		h = s
		i = f
		j = w
		k = p
		n = ag
		o = I
		l = 0
		goto a
	}
	al = bF
	goto o
p:
	m.StepsLeft = b
	return al
r:
	aM = 0
	aN = base.B2i32(w&8 == aM)
	if aN == aM {
		goto aw
	}
	be = *(*int64)(unsafe.Add(a, uint32(f)))
	bf = be
	bi = base.F64_convert_i64_s(be)
ax:
	K = s - 1
	S = aN
	ah = bf
	C = bi
	goto s
aw:
	dv = *(*float64)(unsafe.Add(a, uint32(f)))
	bf = aG
	bi = dv
	goto ax
t:
	m.StepsLeft = b - 1
	bK = Fn2361(m, J, K)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bL = m.G1
	if bL == aO {
		g = J
		h = K
		i = f
		j = S
		k = p
		n = ah
		o = C
		l = aO
		goto a
	}
	L = bK
	goto u
v:
	if L != 0 {
		G = L
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(J)+100))
	aP = bN + K*40
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+17)))
	x = aP
	T = base.B2i32(bO&144 == 0)
	goto w
x:
	aQ = bP
	goto y
z:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 2) != 0 {
		goto ay
	}
az:
	bS = m.G1
	if bS == 0 {
		goto d
	}
	goto A
ay:
	m.StepsLeft = b - 1
	Fn2239(m, x)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = x
		h = T
		i = L
		j = S
		k = p
		n = ah
		o = C
		l = 2
		goto a
	}
	goto az
B:
	bU = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(bU)
	goto d
C:
	if base.F64_ne(C, C) != 0 {
		G = 0
		goto b
	}
	bW = 8
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(bW)
	*(*float64)(unsafe.Add(a, uint32(x))) = C
	m.StepsLeft = b
	return 0
E:
	V = am
	goto F
G:
	if V != 0 {
		ap = U
		O = N
		aX = V
		aq = p
		goto S
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	y = U - 1
	D = bZ
	goto H
I:
	m.StepsLeft = b - 1
	b1 = Fn2361(m, c, y)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		g = c
		h = y
		i = N
		j = D
		k = p
		n = ai
		o = u
		l = 3
		goto a
	}
	W = b1
	goto J
K:
	if W != 0 {
		G = W
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aR = b4 + y*40
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+17)))
	q = aR
	an = b5 & 144
	goto L
M:
	aS = *(*int32)(unsafe.Add(a, uint32(q)+24))
	aT = base.B2i32(aS == 0)
	if aS == 0 {
		aU = aT
		goto Q
	}
	ao = aT
	goto N
O:
	m.StepsLeft = b - 1
	Fn2307(m, q)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		g = c
		h = y
		i = q
		j = D
		k = ao
		n = ai
		o = u
		l = 4
		goto a
	}
	goto P
R:
	aV = 0
	if aV < D {
		goto aA
	}
	aW = aV
aB:
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+18)) = uint8(ca)
	cb = 1040
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+80)))
	*(*uint8)(unsafe.Add(a, uint32(cc+y*40)+18)) = uint8(ce)
	m.StepsLeft = b
	return 0
aA:
	aW = D
	goto aB
T:
	ds = int64(*(*int32)(unsafe.Add(a, uint32(O)+12)))
	cg = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = ap - 1
	E = cg
	B = ds
	goto U
V:
	m.StepsLeft = b - 1
	ci = Fn2361(m, c, P)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		g = c
		h = P
		i = O
		j = E
		k = aq
		n = B
		o = u
		l = 5
		goto a
	}
	X = ci
	goto W
X:
	if X != 0 {
		G = X
		goto b
	}
	if E != 0 {
		aY = P * 40
		cl = *(*int32)(unsafe.Add(a, uint32(c)+100))
		ar = aY
		F = 0
		z = aY + cl
		goto Y
	}
	m.StepsLeft = b
	return 0
Z:
	m.StepsLeft = b - 1
	cn = Fn2238(m, z, E, B, 0, -1)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		g = c
		h = ar
		i = F
		j = E
		k = z
		n = B
		o = u
		l = 6
		goto a
	}
	t = cn
	goto aa
ab:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(as)+80)))
	*(*uint8)(unsafe.Add(a, uint32(z)+18)) = uint8(cq)
	if t == 0 {
		G = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = t
	Q = as
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2242(m, Q, t)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		g = c
		h = t
		i = F
		j = Q
		k = z
		n = B
		o = u
		l = 7
		goto a
	}
	goto ae
af:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = cu
	goto ag
ah:
	at = 0
	cw = m.G1
	if cw == 2 {
		goto aC
	}
	d = Y
	Z = t
aD:
	cD = m.G1
	if cD == 2 {
		goto aE
	}
	a0 = at
aF:
	cK = m.G1
	if cK == 0 {
		goto aG
	}
	aa = at
	a1 = at
aH:
	cM = m.G1
	if cM == 0 {
		goto aI
	}
	aw = Z
aJ:
	cQ = m.G1
	a4 = 0
	if base.B2i32(cQ == a4)|base.B2i32(a0 == a4) != 0 {
		goto aK
	}
aL:
	cS = m.G1
	if cS == 0 {
		goto aM
	}
	a5 = aw
aN:
	cT = m.G1
	if cT == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c4 = m.G1
	if c4 == 1 {
		g = Y
		h = t
		i = F
		j = Q
		k = z
		n = B
		o = u
		l = 8
		goto a
	}
	ay = ax
	goto ai
aC:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	d = cB
	Z = cC
	goto aD
aP:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = d
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = aw
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	ax = 0
	goto c
aE:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	a0 = cJ
	goto aF
aG:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	aa = cL
	a1 = base.B2i32(Z == 3082)
	goto aH
aI:
	if a1|aa&255 == 0 {
		a5 = Z
		goto aN
	}
	cN = base.B2i32(aa&255 == 0)
	if aa&255 == 0 {
		av = cN
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if a2 != 0 {
		av = a2
		goto e
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = ab
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(ab)
	cO = *(*int32)(unsafe.Add(a, uint32(d)+328))
	a3 = cO - 1
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = a3
	if a3 == ab {
		goto aQ
	}
	au = ab
aR:
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(au)
	av = au
e:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 7
	aw = av
	goto aJ
aQ:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+334)))
	au = cP
	goto aR
aK:
	m.StepsLeft = b - 1
	Fn2242(m, d, 7)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aP
	}
	goto aL
aM:
	ax = 7
	goto c
aO:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ax = a5 & cU
	goto c
aj:
	m.StepsLeft = b
	return ay
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dt = int64(*(*int32)(unsafe.Add(a, uint32(R)+12)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(R)+18)))
	a9 = az | 128
	if uint32(az) < 2 {
		goto aS
	}
	ba = a9
aT:
	ae = ba
	af = c7
	aA = a9
	aj = dt
	goto am
aS:
	ba = az
	goto aT
an:
	m.StepsLeft = b - 1
	c9 = Fn2362(m, ac, ad, af, aj, -1, ae)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		g = ac
		h = ad
		i = ae
		j = af
		k = aA
		n = aj
		o = aH
		l = 9
		goto a
	}
	aB = c9
	goto ao
ap:
	m.StepsLeft = b
	return aB
ar:
	aF = aD
	goto as
at:
	m.StepsLeft = b - 1
	de = Fn2361(m, aC, aF)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		g = aC
		h = aF
		i = aE
		j = bb
		k = bc
		n = bh
		o = bj
		l = 10
		goto a
	}
	bd = de
	goto au
av:
	m.StepsLeft = b
	return G
}
func Fn2463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aV, aW, aX, aY, aZ, d, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, g, c, h, ah, K, k, p, l, B int32
	var C, n, as, at, S, D, E, bg, bh, bi, bj, bk, bl, bm, o, bn int32
	var bo, au, T, q, bp, av, aw, ai, U, bq, br, ax, V, ay, bs, W int32
	var bt, X, bu, az, Y, bv, aj, F, aA, aB, aC, aD, ak, aE, aF, aG int32
	var al, aH, aI, bw, L, am, aJ, G, H, Z, an, ao, bx, aK, by, bz int32
	var aa, aL, aM, bA, aN, I, N, i, bB, ab, bC, bD, aO, bE, ac, bF int32
	var ad, bG, bH, bI, O, bJ, aP, bK, aQ, ae, j, bL, J, bM, bN, bO int32
	var r, bP, P, bQ, bR, bS, bT, af, bU, ag, bV, bW, bX, aR, bY, ap int32
	var aq, bZ, ar, Q, b0, R, b1, aS, b2, b3, f, b4, b5, b6, b7, b8 int32
	var aT, b9, aU, s, ca, t, u, v, w, x, y, z, cb, cc, cd, ce int32
	var cf, cg, e, ch, ci, cj int32
	A = 0
	aV = m.G1
	if aV == 2 {
		goto i
	}
	g = l0
	c = l1
	h = l2
	ah = l3
	K = l4
	k = l5
	p = l6
	l = l7
	B = l8
	C = l9
	n = l10
	as = A
	at = A
	S = A
	D = A
	E = A
j:
	bg = m.G1
	if bg == 2 {
		goto k
	}
	o = A
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	T = as
	q = at
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	Z = ah
	an = T
	ao = S
p:
	bx = m.G1
	aK = 0
	if base.B2i32(bx == aK)|base.B2i32(o == aK) != 0 {
		goto q
	}
r:
	bz = m.G1
	if bz == 0 {
		s = Z
		goto b
	}
	aa = Z
	aL = an
	aM = ao
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
	I = aa
	N = aL
	i = aM
u:
	bB = m.G1
	if bB == 0 {
		goto v
	}
	ab = I
w:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	ac = ab
y:
	bF = m.G1
	if bF == 0 {
		goto z
	}
	ad = ac
A:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
	O = ad
C:
	bJ = m.G1
	if bJ == 0 {
		goto D
	}
	aP = O
E:
	bK = m.G1
	if bK != 0 {
		goto F
	}
	aQ = 1
G:
	ae = aP
	j = aQ
f:
	bL = m.G1
	if bL != 0 {
		goto H
	}
	J = 0
I:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
	r = D
K:
	bP = m.G1
	if bP != 0 {
		goto L
	}
	P = base.B2i32(r == 0)
M:
	bQ = m.G1
	if bQ == 0 {
		goto N
	}
	af = J
O:
	bU = m.G1
	if bU == 0 {
		goto P
	}
	ag = af
Q:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(o == 4) != 0 {
		goto R
	}
S:
	bX = m.G1
	if bX == 0 {
		s = ag
		goto b
	}
	aR = ag
T:
	bY = m.G1
	if bY == 0 {
		goto U
	}
	Q = aR
g:
	b0 = m.G1
	if b0|(k|l) == 0 {
		s = Q
		goto b
	}
	R = Q
h:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(o == 5) != 0 {
		goto V
	}
	f = c
W:
	b4 = m.G1
	if b4|f == 0 {
		goto X
	}
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(o == 6) != 0 {
		goto Y
	}
Z:
	b7 = m.G1
	if b7 == 0 {
		goto aa
	}
	aU = R
ab:
	s = aU
b:
	ca = m.G1
	if ca == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + -64
	aZ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+56))
	be = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = a0
	c = bf
	h = a1
	ah = a2
	K = a3
	k = a4
	p = a5
	l = a6
	B = a7
	C = a8
	n = a9
	as = ba
	at = bb
	S = bc
	D = bd
	E = be
	goto j
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = z
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = y
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - -64
	m.StepsLeft = b
	return 0
k:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	o = bm
	goto l
m:
	bo = m.G0
	au = bo - 16
	m.G0 = au
	T = base.B2i32(c == 0)
	q = au
	goto n
o:
	if T != 0 {
		G = T
		H = S
		goto c
	}
	av = base.B2i32(k == 0)
	if l != 0 {
		goto ad
	}
	aw = 1
ae:
	if aw == 0 {
		G = av
		H = S
		goto c
	}
	ai = 0
	U = base.B2i32(l == ai)
	bq = base.B2i32(U == base.B2i32(p != ai))
	if U == base.B2i32(p != ai) {
		G = bq
		H = U
		goto c
	}
	br = base.B2i32(uint32(h-1001) < 4294966294)
	if uint32(h-1001) < 4294966294 {
		G = br
		H = U
		goto c
	}
	ax = 0
	V = base.B2i32(C == ax)
	ay = V ^ base.B2i32(B == ax)
	if ay != 0 {
		G = ay
		H = V
		goto c
	}
	if c&3 == 0 {
		F = c
		goto d
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bs == 0 {
		goto af
	}
	W = c + 1
	if W&3 == 0 {
		F = W
		goto d
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bt == 0 {
		L = W
		goto e
	}
	X = c + 2
	if X&3 == 0 {
		F = X
		goto d
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bu == 0 {
		L = X
		goto e
	}
	az = 3
	Y = c + az
	if Y&az == 0 {
		F = Y
		goto d
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bv == 0 {
		L = Y
		goto e
	}
	aj = c + 4
	if aj&3 != 0 {
		L = aj
		goto e
	}
	F = aj
d:
	aA = F - 5
	aB = F - 4
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 4
	aD = aA + aC
	ak = aB + aC
	aE = *(*int32)(unsafe.Add(a, uint32(ak)))
	aF = -2139062144
	if (16843008-aE|aE)&aF == aF {
		aA = aD
		aB = ak
		goto ag
	}
	aG = aD
	al = ak
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 1
	aI = aG + aH
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bw != 0 {
		aG = aI
		al = al + aH
		goto ah
	}
	L = aI
e:
	am = L - c
ai:
	aJ = base.B2i32(am&1073741568 == 0)
	if am&1073741568 == 0 {
		aa = ah
		aL = aJ
		aM = V
		goto s
	}
	G = aJ
	H = V
c:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 194604
	*(*int32)(unsafe.Add(a, uint32(q))) = 16872197
	Z = 21
	an = G
	ao = H
	goto p
ad:
	aw = av
	goto ae
af:
	am = 0
	goto ai
q:
	m.StepsLeft = b - 1
	Fn2159(m, 21, 16913728, q)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		t = c
		u = Z
		v = an
		w = ao
		x = D
		y = E
		z = 0
		goto a
	}
	goto r
t:
	aN = aa & 7
	I = aN - 1
	N = aN
	i = aa & 54003712
	goto u
v:
	switch I {
	case 0, 1, 2:
		ae = I
		j = N
		goto f
	case 3:
		goto aj
	case 4:
	default:
		aP = I
		goto E
	}
	ab = i | 1
	goto w
aj:
	ae = I
	j = 2
	goto f
x:
	m.StepsLeft = b - 1
	bD = Fn2463(m, g, c, h, ab, K, k, p, l, B, C, n)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bE = m.G1
	if bE == aO {
		t = c
		u = ab
		v = N
		w = i
		x = D
		y = E
		z = aO
		goto a
	}
	ac = bD
	goto y
z:
	if ac != 0 {
		s = ac
		goto b
	}
	ad = i | 2
	goto A
B:
	m.StepsLeft = b - 1
	bH = Fn2463(m, g, c, h, ad, K, k, p, l, B, C, n)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		t = c
		u = ad
		v = N
		w = i
		x = D
		y = E
		z = 2
		goto a
	}
	O = bH
	goto C
D:
	if O != 0 {
		s = O
		goto b
	}
	ae = O
	j = 3
	goto f
F:
	aQ = N
	goto G
H:
	J = ae
	goto I
J:
	m.StepsLeft = b - 1
	bN = Fn2465(m, g, c, h, j, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		t = c
		u = J
		v = j
		w = i
		x = D
		y = E
		z = 3
		goto a
	}
	r = bN
	goto K
L:
	P = E
	goto M
N:
	if P != 0 {
		Q = J
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bR&3 != j {
		Q = J
		goto g
	}
	bS = int32(*(*int16)(unsafe.Add(a, uint32(r))))
	if bS != h {
		Q = J
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)+208))
	af = base.B2i32(bT == 0)
	goto O
P:
	if af != 0 {
		aR = af
		goto T
	}
	ag = 5
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2249(m, g, 5, 16801122, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		t = c
		u = ag
		v = j
		w = i
		x = r
		y = P
		z = 4
		goto a
	}
	goto S
U:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ap == 0 {
		R = ap
		goto h
	}
	aq = ap
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(aq)+152)) = uint8(bZ)
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if ar != 0 {
		aq = ar
		goto ak
	}
	R = ar
	goto h
V:
	aS = 1
	m.StepsLeft = b - 1
	b2 = Fn2465(m, g, c, h, j, aS)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == aS {
		t = c
		u = R
		v = j
		w = i
		x = r
		y = P
		z = 5
		goto a
	}
	f = b2
	goto W
X:
	s = 7
	goto b
Y:
	m.StepsLeft = b - 1
	Fn2300(m, g, f)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		t = f
		u = R
		v = j
		w = i
		x = r
		y = P
		z = 6
		goto a
	}
	goto Z
aa:
	if n != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(h)
	if k != 0 {
		goto an
	}
	aT = p
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aT
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i | b9&3 ^ 2097152
	aU = 0
	goto ab
al:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b8 + 1
	goto am
an:
	aT = k
	goto ao
ac:
	m.G0 = q + 16
	m.StepsLeft = b
	return s
}
func Fn2566(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, a6, a7, a8, a9, ba, f, bb, bc, bd, be, bf, bg, bh, b, af int32
	var u, ag, aq, ar, as, bi, bj, bk, bl, bm, bn, bo, i, bp, bq, at int32
	var y, d, z, br, au, bs, bt, av, bu, bv, A, B, C, bw, aw, bx int32
	var by, D, bz, ax, bA, ay, az, aA, aB, aC, bB, aD, bC, bD, E, F int32
	var j, bE, bF, aE, bG, G, bH, aF, aG, aH, bI, bJ, H, I, J, bK int32
	var bL, bM, K, bN, aI, aJ, aK, bO, bP, L, N, O, bQ, bR, bS, P int32
	var bT, ah, aL, aM, ai, aj, ak, bU, bV, bW, Q, bX, bY, bZ, v, b0 int32
	var b1, R, S, b2, b3, b4, T, b5, aN, aO, U, w, V, W, al, am int32
	var b6, b7, b8, aP, b9, aQ, aR, ca, e, cb, k, l, n, o, p, cc int32
	var cd, ce, cf, cg, ch, g, ci, cj, ck int32
	var aS, cl, cm, cn, X, aT, aU, aV, aW, co, aX, an, cp, Y, aY, aZ int64
	var h, s, Z, a0, ao, ap, a1, a2, aa, ab, ac, a3, t, ad, ae, cq int64
	var a4, a5, q, r int64
	x = 0
	aS = 0
	a6 = m.G1
	if a6 == 2 {
		goto c
	}
	b = l0
	af = l1
	X = l2
	u = l3
	ag = l4
	aq = x
	ar = x
	aT = aS
	aU = aS
	as = x
d:
	bi = m.G1
	if bi == 2 {
		goto e
	}
	i = x
f:
	bp = m.G1
	if bp == 0 {
		goto g
	}
	y = aq
	d = ar
	h = aT
	s = aU
	z = as
h:
	br = m.G1
	if z != 0 {
		goto i
	}
	au = 1
j:
	if au == 0 {
		e = y
		goto a
	}
	bs = m.G1
	if bs == 0 {
		goto k
	}
	A = af
	ao = X
	B = y
	C = z
l:
	bw = m.G1
	aw = 0
	if base.B2i32(bw == aw)|base.B2i32(i == aw) != 0 {
		goto m
	}
	D = B
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	ay = A
	a1 = ao
	az = D
p:
	aA = ay
	a2 = a1
	aB = az
	aC = C
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	E = aA
	aa = a2
	F = aB
	j = aC
s:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	G = F
u:
	bH = m.G1
	if bH == 0 {
		goto v
	}
	H = E
	ab = aa
	I = u
	J = G
w:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	K = J
y:
	bN = m.G1
	if bN == 0 {
		goto z
	}
	L = H
	ac = ab
	N = I
	O = K
A:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	P = O
C:
	bT = m.G1
	if bT == 0 {
		goto D
	}
	ai = L
	aj = N
	ak = P
	t = s
E:
	bU = m.G1
	if bU == 0 {
		goto F
	}
	Q = ai
	ad = ac
G:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	v = ak
I:
	b0 = m.G1
	if b0 == 0 {
		goto J
	}
	R = Q
	ae = ad
	S = aj
K:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(i == 5) != 0 {
		goto L
	}
	T = v
M:
	b5 = m.G1
	if b5 == 0 {
		goto N
	}
	W = R
	al = S
	am = T
O:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 6) != 0 {
		goto P
	}
	aP = am
Q:
	b9 = m.G1
	if b9 == 0 {
		goto R
	}
	a4 = t
S:
	aQ = W
	aR = aP
	a5 = a4
T:
	ca = m.G1
	if ca == 0 {
		goto U
	}
V:
	e = aR
a:
	cb = m.G1
	if cb == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 52
	ba = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	cl = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	be = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cm = *(*int64)(unsafe.Add(a, uint32(f)+32))
	cn = *(*int64)(unsafe.Add(a, uint32(f)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bb
	af = bh
	X = cl
	u = bc
	ag = bd
	aq = be
	ar = bf
	aT = cm
	aU = cn
	as = bg
	goto d
b:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = p
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = o
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 52
	m.StepsLeft = c
	return 0
e:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	i = bo
	goto f
g:
	bq = m.G0
	at = bq - 16
	m.G0 = at
	aV = 0
	aW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if aW == aV {
		goto X
	}
	aX = 1
	an = int64(*(*uint32)(unsafe.Add(a, uint32(b)+156)))
	cp = base.I64_div_s(aW-aX, an)
	Y = (cp + aX) * an
	aY = an
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	aZ = Y + aY
	y = 101
	d = at
	h = Y
	s = aZ
	z = base.B2i32(X < aZ)
	goto h
X:
	co = int64(*(*uint32)(unsafe.Add(a, uint32(b)+156)))
	Y = aV
	aY = co
	goto Y
i:
	au = br
	goto j
k:
	if af == 0 {
		goto Z
	}
	a0 = X
aa:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(av)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	A = d + 4
	ao = a0
	B = av
	C = bv
	goto l
Z:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bt = base.B2i32(h == Z)
	if h == Z {
		aA = bt
		a2 = Z
		aB = y
		aC = z
		goto q
	}
	a0 = Z
	goto aa
m:
	m.StepsLeft = c - 1
	bx = m.T0[C].(func(*base.Module, int32, int32, int32, int64) int32)(m, B, A, 8, h)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		k = A
		q = ao
		l = u
		n = B
		r = s
		o = C
		p = 0
		goto b
	}
	D = bx
	goto n
o:
	if D != 0 {
		e = D
		goto a
	}
	ax = 101
	ap = *(*int64)(unsafe.Add(a, uint32(d)+4))
	bA = base.B2i32(ap != -2926318169871755815)
	if ap != -2926318169871755815 {
		e = ax
		goto a
	}
	ay = bA
	a1 = ap
	az = ax
	goto p
r:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bC = *(*int32)(unsafe.Add(a, uint32(aD)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	E = d + 12
	aa = h + 8
	F = aD
	j = bD
	goto s
t:
	m.StepsLeft = c - 1
	bF = m.T0[j].(func(*base.Module, int32, int32, int32, int64) int32)(m, F, E, 4, aa)
	a = m.M
	c = m.StepsLeft
	aE = 1
	bG = m.G1
	if bG == aE {
		k = E
		q = aa
		l = u
		n = F
		r = s
		o = j
		p = aE
		goto b
	}
	G = bF
	goto u
v:
	if G != 0 {
		e = G
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = 16711935
	*(*int32)(unsafe.Add(a, uint32(u))) = base.I32_rotr(aF&aG, int32(8)) | base.I32_rotr(aF, int32(24))&aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bI = *(*int32)(unsafe.Add(a, uint32(aH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	H = d + 12
	ab = h + 12
	I = bJ
	J = aH
	goto w
x:
	m.StepsLeft = c - 1
	bL = m.T0[I].(func(*base.Module, int32, int32, int32, int64) int32)(m, J, H, 4, ab)
	a = m.M
	c = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		k = H
		q = ab
		l = I
		n = J
		r = s
		o = j
		p = 2
		goto b
	}
	K = bL
	goto y
z:
	if K != 0 {
		e = K
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = 16711935
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = base.I32_rotr(aI&aJ, int32(8)) | base.I32_rotr(aI, int32(24))&aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bO = *(*int32)(unsafe.Add(a, uint32(aK)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	L = d + 12
	ac = h + 16
	N = bP
	O = aK
	goto A
B:
	m.StepsLeft = c - 1
	bR = m.T0[N].(func(*base.Module, int32, int32, int32, int64) int32)(m, O, L, 4, ac)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		k = L
		q = ac
		l = N
		n = O
		r = s
		o = j
		p = 3
		goto b
	}
	P = bR
	goto C
D:
	if P != 0 {
		e = P
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = 16711935
	aM = base.I32_rotr(ah, int32(24)) & aL
	*(*int32)(unsafe.Add(a, uint32(ag))) = base.I32_rotr(ah&aL, int32(8)) | aM
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ai = base.B2i32(a3 == 0)
	aj = aM
	ak = ah
	t = a3
	goto E
F:
	if ai != 0 {
		bW = *(*int32)(unsafe.Add(a, uint32(b)+68))
		Q = bW
		ad = h + 20
		goto G
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aQ = bV
	aR = 0
	a5 = t
	goto T
H:
	m.StepsLeft = c - 1
	bY = Fn2569(m, Q, ad, d)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		k = Q
		q = ad
		l = aj
		n = ak
		r = t
		o = j
		p = 4
		goto b
	}
	v = bY
	goto I
J:
	if v != 0 {
		e = v
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = b1
	ae = h + 24
	S = d + 12
	goto K
L:
	m.StepsLeft = c - 1
	b3 = Fn2569(m, R, ae, S)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		k = R
		q = ae
		l = S
		n = v
		r = t
		o = j
		p = 5
		goto b
	}
	T = b3
	goto M
N:
	if T != 0 {
		e = T
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aN == 0 {
		goto ab
	}
	U = aN
ac:
	w = 101
	if uint32(U-65537) < 4294902271 {
		e = w
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(V-65537) < 4294901791 {
		e = w
		goto a
	}
	if (U+131071)&U != 0 {
		e = w
		goto a
	}
	if (V+131071)&V != 0 {
		e = w
		goto a
	}
	W = V
	al = d + 12
	am = w
	goto O
ab:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aO
	U = aO
	goto ac
P:
	m.StepsLeft = c - 1
	b7 = Fn2494(m, b, al, -1)
	a = m.M
	c = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		k = W
		q = ae
		l = al
		n = am
		r = t
		o = j
		p = 6
		goto b
	}
	aP = b7
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	cq = *(*int64)(unsafe.Add(a, uint32(b)+80))
	a4 = cq
	goto S
U:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5 + base.I64_extend_i32_u(aQ)
	goto V
W:
	m.G0 = d + 16
	m.StepsLeft = c
	return e
}
func Fn2697(m *base.Module, l0 int32, l1 int32) int32 {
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
	bY = bX
	bZ = bX
	p = e
	q = e
	r = e
	s = e
	t = e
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
	bY = dt
	bZ = ds
	p = ci
	q = cj
	r = ck
	s = cl
	t = cm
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
	cF = Fn2697(m, h, H)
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
		aB = C
		aC = az
		at = p
		au = q
		av = r
		aw = s
		ax = t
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
	cK = Fn2773(m, l, y)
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
		aB = C
		aC = aA
		at = p
		au = q
		av = r
		aw = s
		ax = t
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
	cQ = Fn2775(m, j)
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
		aB = D
		aC = a1
		at = p
		au = q
		av = r
		aw = s
		ax = t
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
		aB = a2
		aC = a3
		at = ac
		au = ad
		av = ae
		aw = af
		ax = ag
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
func Fn2860(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, bT, bU, bV, bW, bX, y, bY, bZ, b0, b1, b2, c, s, f, aM int32
	var X, b3, b4, b5, b6, b7, b8, b9, e, ca, K, cb, aN, cc, aO, am int32
	var cd, ce, cf, cg, ch, an, ci, cj, ck, z, ao, ap, cl, cm, cn, co int32
	var cp, cq, cr, cs, aP, aQ, ct, cu, aR, cv, cw, cx, cy, cz, cA, cB int32
	var cC, aq, cD, cE, cF, cG, cH, cI, aS, cJ, aT, cK, aU, aV, aW, ar int32
	var cL, cM, Y, cN, aX, cO, cP, q, L, cQ, aY, cR, aZ, cS, cT, cU int32
	var cV, N, cW, cX, O, cY, a0, cZ, c0, d, c1, r, c2, c3, c4, c5 int32
	var a1, as, Z, c6, c7, c8, aa, c9, a2, da, a3, a4, ab, t, db, a5 int32
	var at, P, ac, dc, a6, dd, de, ad, Q, ae, df, a7, dg, dh, di, dj int32
	var dk, a8, dl, dm, A, au, dn, do, dp, dq, dr, ds, dt, av, du, dv int32
	var a9, dw, R, ba, bb, dx, bc, dy, dz, dA, dB, dC, aw, dD, bd, dE int32
	var g, ax, dF, dG, dH, dI, be, dJ, bf, ay, dK, bg, dL, dM, bh, bi int32
	var S, dN, bj, bk, bl, bm, dO, dP, dQ, dR, dS, dT, bn, dU, dV, dW int32
	var dX, dY, dZ, d0, bo, B, u, C, d1, af, d2, d3, T, d4, bp, d5 int32
	var d6, d7, d8, d9, bq, ea, eb, D, az, ec, ed, ee, ef, eg, eh, ei int32
	var aA, ej, ek, br, el, U, bs, bt, em, bu, en, eo, ep, eq, er, aB int32
	var es, bv, et, h, aC, eu, ev, ew, ex, bw, ey, bx, aD, ez, by, eA int32
	var eB, bz, bA, V, eC, bB, bC, bD, bE, eD, eE, eF, eG, eH, eI, bF int32
	var eJ, eK, eL, eM, eN, bG, eO, bH, aE, eP, ag, aF, eQ, bI, eR, eS int32
	var bJ, E, v, F, w, eT, eU, aG, eV, eW, aH, eX, ah, W, eY, eZ int32
	var ai, e0, e1, e2, aI, e3, e4, e5, e6, e7, bK, bL, bM, e8, e9, aJ int32
	var fa, fb, fc, fd, i, j, k, l, n, fe, ff, fg, fh, fi, fj, G int32
	var fk, fl, fm int32
	var fn, bN, bO, fo, H, bP, fp, bQ, o, fq, bR, aj, fr, bS, x, fs int64
	var ak, I, J, aK, aL, p int64
	_, _ = e4, e6
	al = 0
	bT = m.G1
	if bT == 2 {
		goto j
	}
	c = l0
	s = l1
	f = l2
	aM = al
	bN = 0
	X = al
k:
	b3 = m.G1
	if b3 == 2 {
		goto l
	}
	e = al
m:
	ca = m.G1
	if ca == 0 {
		goto n
	}
	K = aM
	H = bN
o:
	cb = m.G1
	if K != 0 {
		goto p
	}
	aN = 1
q:
	if aN != 0 {
		goto r
	}
s:
	cI = m.G1
	if cI == 0 {
		goto t
	}
	aU = K
	aV = X
u:
	aW = aU
	ar = aV
v:
	cL = m.G1
	if cL == 0 {
		goto w
	}
	Y = aW
x:
	cN = m.G1
	if cN == 0 {
		goto y
	}
	q = Y
	o = H
	L = ar
z:
	cQ = m.G1
	if L != 0 {
		goto A
	}
	aY = 1
B:
	if aY != 0 {
		goto C
	}
D:
	cU = m.G1
	if cU == 0 {
		goto E
	}
	N = L
F:
	cW = m.G1
	if cW == 0 {
		goto G
	}
	O = s
H:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
J:
	c0 = m.G1
	if c0 == 0 {
		E = O
		v = f
		F = q
		J = o
		w = N
		goto d
	}
	d = O
K:
	c1 = m.G1
	if c1 != 0 {
		goto L
	}
	r = base.B2i32(d == 0)
M:
	c2 = m.G1
	if c2 == 0 {
		goto N
	}
	Z = q
	aj = o
O:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 3) != 0 {
		goto P
	}
	aa = d
Q:
	c9 = m.G1
	if c9 == 0 {
		goto R
	}
	a3 = aa
	a4 = Z
	bS = aj
S:
	ab = a3
	t = a4
	x = bS
e:
	db = m.G1
	if db == 0 {
		goto T
	}
	P = ab
	ac = f
U:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
W:
	de = m.G1
	if de == 0 {
		E = P
		v = ac
		F = t
		J = x
		w = r
		goto d
	}
	ad = P
	Q = ac
	ae = t
	ak = x
X:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
ab:
	d0 = m.G1
	if d0 == 0 {
		goto ac
	}
	bo = ad
	B = Q
	u = ae
	I = ak
	C = r
ad:
	d1 = m.G1
	if d1 != 0 {
		goto ae
	}
	af = base.B2i32(u&1 == 0)
af:
	d2 = m.G1
	if d2 == 0 {
		goto ag
	}
	T = af
ah:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(e == 7) != 0 {
		goto ai
	}
aj:
	eN = m.G1
	if eN == 0 {
		E = T
		v = B
		F = u
		J = I
		w = C
		goto d
	}
	bG = T
ak:
	eO = m.G1
	if eO == 0 {
		goto al
	}
	ag = bG
	aF = u
am:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
	bJ = ag
ao:
	E = bJ
	v = B
	F = aF
	J = I
	w = C
d:
	eT = m.G1
	if eT == 0 {
		goto ap
	}
	aG = E
aq:
	eV = m.G1
	if eV == 0 {
		goto ar
	}
	ah = aG
	W = F
	aL = J
as:
	eY = m.G1
	if eY == 0 {
		goto at
	}
	ai = ah
au:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
	aI = ai
aw:
	e3 = m.G1
	if e3 == 0 {
		goto ax
	}
	bL = aI
ay:
	bM = bL
az:
	e8 = m.G1
	if e8 == 0 {
		goto aA
	}
	aJ = bM
aB:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(e == 10) != 0 {
		goto aC
	}
f:
	fc = m.G1
	if fc == 0 {
		goto aD
	}
aE:
	m.StepsLeft = b
	return
j:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 28
	bX = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fn = *(*int64)(unsafe.Add(a, uint32(y)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = bY
	s = b2
	f = bZ
	aM = b0
	bN = fn
	X = b1
	goto k
a:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = n
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = l
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 28
	m.StepsLeft = b
	return
l:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	e = b9
	goto m
n:
	bO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	fo = *(*int64)(unsafe.Add(a, uint32(c)+8))
	K = base.B2i32(uint64(bO) < uint64(fo))
	H = bO
	goto o
p:
	aN = cb
	goto q
r:
	cc = m.G1
	aO = 0
	if base.B2i32(cc == aO)|base.B2i32(e == aO) != 0 {
		goto aF
	}
aG:
	cH = m.G1
	if cH == 0 {
		aW = K
		ar = X
		goto v
	}
	goto s
aF:
	am = 0
	cd = m.G1
	if cd == 2 {
		goto aH
	}
	z = c
	ao = am
	ap = am
aI:
	cl = m.G1
	cm = m.G1
	if cm == 2 {
		goto aJ
	}
	aP = am
aK:
	if base.B2i32(cl == 0)|base.B2i32(aP == 0) != 0 {
		goto aL
	}
	aR = ap
aM:
	cv = m.G1
	if cv|aR == 0 {
		goto aN
	}
g:
	cG = m.G1
	if cG == 1 {
		i = s
		j = f
		k = K
		p = H
		l = X
		n = 0
		goto a
	}
	goto aG
aH:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(an)))
	cj = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(an)+8))
	z = ci
	ao = cj
	ap = ck
	goto aI
aO:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = z
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	goto g
aJ:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aP = cs
	goto aK
aL:
	aQ = 1
	m.StepsLeft = b - 1
	ct = Fn2854(m, z, aQ)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aQ {
		goto aO
	}
	aR = ct
	goto aM
aN:
	bP = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = bP + 1
	cw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*uint8)(unsafe.Add(a, uint32(cw+base.I32_wrap_i64(bP)))) = uint8(ao)
	goto g
t:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H + 1
	aS = base.I32_wrap_i64(H)
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = aS + cJ
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cK)
	aU = aT
	aV = aS
	goto u
w:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	Y = cM
	goto x
y:
	if Y != 0 {
		bo = s
		B = f
		u = Y
		I = H
		C = ar
		goto ad
	}
	fp = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bQ = fp - 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bQ
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	cO = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+8)))
	q = aX
	o = bQ
	L = base.B2i32(cP&16 == 0)
	goto z
A:
	aY = cQ
	goto B
C:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(e == 1) != 0 {
		goto aP
	}
aQ:
	cT = m.G1
	if cT == 0 {
		E = s
		v = f
		F = q
		J = o
		w = L
		goto d
	}
	goto D
aP:
	m.StepsLeft = b - 1
	Fn2864(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cS = m.G1
	if cS == aZ {
		i = s
		j = f
		k = q
		p = o
		l = L
		n = aZ
		goto a
	}
	goto aQ
E:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	N = base.B2i32(cV == 0)
	goto F
G:
	if N != 0 {
		d = s
		goto K
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = cX
	goto H
I:
	a0 = 1
	m.StepsLeft = b - 1
	Fn2332(m, q, O, o, -1, a0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == a0 {
		i = O
		j = f
		k = q
		p = o
		l = N
		n = 2
		goto a
	}
	goto J
L:
	r = N
	goto M
N:
	if r != 0 {
		ab = d
		t = q
		x = o
		goto e
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if c3 != 0 {
		ab = d
		t = q
		x = o
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c4 == 0 {
		ab = d
		t = q
		x = o
		goto e
	}
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(c5)
	*(*uint32)(unsafe.Add(a, uint32(d)+20)) = uint32(o)
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a1
	as = a1 - 8
	fq = *(*int64)(unsafe.Add(a, uint32(as)))
	bR = fq + 1
	*(*int64)(unsafe.Add(a, uint32(as))) = bR
	Z = as
	aj = bR
	goto O
P:
	m.StepsLeft = b - 1
	c7 = Fn2865(m, f, d)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = d
		j = f
		k = Z
		p = aj
		l = r
		n = 3
		goto a
	}
	aa = c7
	goto Q
R:
	a2 = base.B2i32(aa == 7)
	if aa == 7 {
		ad = a2
		Q = f
		ae = Z
		ak = aj
		goto X
	}
	fr = *(*int64)(unsafe.Add(a, uint32(c)+16))
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = a2
	a4 = da
	bS = fr
	goto S
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = a5 - 8
	fs = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(at))) = fs + 1
	P = a5
	ac = at
	goto U
V:
	a6 = 1
	m.StepsLeft = b - 1
	Fn2332(m, t, P, x, 1354, a6)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == a6 {
		i = P
		j = ac
		k = t
		p = x
		l = r
		n = 4
		goto a
	}
	goto W
Y:
	a7 = 0
	dg = m.G1
	if dg == 2 {
		goto aR
	}
	A = Q
	au = a7
aS:
	dn = m.G1
	if dn == 2 {
		goto aT
	}
	av = a7
aU:
	du = m.G1
	dv = m.G1
	if dv != 0 {
		goto aV
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+17)))
	R = a9
	ba = base.B2i32(dw&144 == 0)
aW:
	if ba != 0 {
		goto aX
	}
	bb = 1
aY:
	if bb != 0 {
		goto aZ
	}
a0:
	dB = m.G1
	if dB == 0 {
		goto a1
	}
a2:
	aw = R
a3:
	dD = m.G1
	if dD == 0 {
		goto a4
	}
	g = A
	ax = aw
a5:
	dF = m.G1
	if dF == 0 {
		goto a6
	}
	ay = ax
a7:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(av == 1) != 0 {
		goto a8
	}
a9:
	dM = m.G1
	if dM == 0 {
		goto ba
	}
b:
	dX = m.G1
	if dX == 1 {
		i = ad
		j = Q
		k = ae
		p = ak
		l = r
		n = 5
		goto a
	}
	goto Z
aR:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(a8)))
	dm = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	A = dl
	au = dm
	goto aS
h:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = bm
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bk
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bl
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 8
	goto b
aT:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	av = dt
	goto aU
aV:
	R = au
	ba = au
	goto aW
aX:
	bb = du
	goto aY
aZ:
	dx = m.G1
	bc = 0
	if base.B2i32(dx == bc)|base.B2i32(av == bc) != 0 {
		goto bb
	}
bc:
	dz = m.G1
	if dz == 0 {
		goto bd
	}
	goto a0
bb:
	m.StepsLeft = b - 1
	Fn2239(m, R)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		bk = A
		bl = R
		bm = 0
		goto h
	}
	goto bc
bd:
	dA = *(*int32)(unsafe.Add(a, uint32(A)))
	aw = dA
	goto a3
a1:
	dC = 1
	*(*uint16)(unsafe.Add(a, uint32(R)+16)) = uint16(dC)
	goto a2
a4:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = 7
	bd = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+83)))
	g = bd
	ax = dE
	goto a5
a6:
	if ax != 0 {
		goto b
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+84)))
	if dG != 0 {
		goto b
	}
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(dH)
	dI = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if 0 < dI {
		goto be
	}
bf:
	be = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(be)
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+328))
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = dJ + 1
	bf = *(*int32)(unsafe.Add(a, uint32(g)+288))
	if bf == be {
		goto b
	}
	ay = bf
	goto a7
be:
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = 1
	goto bf
a8:
	m.StepsLeft = b - 1
	Fn2234(m, ay, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dL = m.G1
	if dL == bg {
		bk = g
		bl = ay
		bm = bg
		goto h
	}
	goto a9
ba:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+288))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = 7
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+164))
	if bi == 0 {
		goto b
	}
	S = bi
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 7
	dN = *(*int32)(unsafe.Add(a, uint32(S)+40))
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = dN + 1
	bj = *(*int32)(unsafe.Add(a, uint32(S)+164))
	if bj != 0 {
		S = bj
		goto bg
	}
	goto b
aa:
	m.StepsLeft = b - 1
	Fn2835(m, c)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		i = ad
		j = Q
		k = ae
		p = ak
		l = r
		n = 6
		goto a
	}
	goto ab
ac:
	m.StepsLeft = b
	return
ae:
	af = bo
	goto af
ag:
	if af != 0 {
		bG = af
		goto ak
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	T = d3
	goto ah
ai:
	bp = 0
	d5 = m.G1
	if d5 == 2 {
		goto bh
	}
	D = T
	az = bp
bi:
	ec = m.G1
	if ec == 2 {
		goto bj
	}
	aA = bp
bk:
	ej = m.G1
	ek = m.G1
	if ek != 0 {
		goto bl
	}
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(br)+17)))
	U = br
	bs = base.B2i32(el&144 == 0)
bm:
	if bs != 0 {
		goto bn
	}
	bt = 1
bo:
	if bt != 0 {
		goto bp
	}
bq:
	eq = m.G1
	if eq == 0 {
		goto br
	}
bs:
	aB = U
bt:
	es = m.G1
	if es == 0 {
		goto bu
	}
	h = D
	aC = aB
bv:
	eu = m.G1
	if eu == 0 {
		goto bw
	}
	aD = aC
bx:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(aA == 1) != 0 {
		goto by
	}
bz:
	eB = m.G1
	if eB == 0 {
		goto bA
	}
c:
	eM = m.G1
	if eM == 1 {
		i = T
		j = B
		k = u
		p = I
		l = C
		n = 7
		goto a
	}
	goto aj
bh:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(bq)))
	eb = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	D = ea
	az = eb
	goto bi
i:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = bE
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bC
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bD
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 8
	goto c
bj:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aA = ei
	goto bk
bl:
	U = az
	bs = az
	goto bm
bn:
	bt = ej
	goto bo
bp:
	em = m.G1
	bu = 0
	if base.B2i32(em == bu)|base.B2i32(aA == bu) != 0 {
		goto bB
	}
bC:
	eo = m.G1
	if eo == 0 {
		goto bD
	}
	goto bq
bB:
	m.StepsLeft = b - 1
	Fn2239(m, U)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bC = D
		bD = U
		bE = 0
		goto i
	}
	goto bC
bD:
	ep = *(*int32)(unsafe.Add(a, uint32(D)))
	aB = ep
	goto bt
br:
	er = 1
	*(*uint16)(unsafe.Add(a, uint32(U)+16)) = uint16(er)
	goto bs
bu:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 7
	bv = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+83)))
	h = bv
	aC = et
	goto bv
bw:
	if aC != 0 {
		goto c
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(h)+84)))
	if ev != 0 {
		goto c
	}
	ew = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+83)) = uint8(ew)
	ex = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if 0 < ex {
		goto bE
	}
bF:
	bw = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+332)) = uint16(bw)
	ey = *(*int32)(unsafe.Add(a, uint32(h)+328))
	*(*int32)(unsafe.Add(a, uint32(h)+328)) = ey + 1
	bx = *(*int32)(unsafe.Add(a, uint32(h)+288))
	if bx == bw {
		goto c
	}
	aD = bx
	goto bx
bE:
	*(*int32)(unsafe.Add(a, uint32(h)+320)) = 1
	goto bF
by:
	m.StepsLeft = b - 1
	Fn2234(m, aD, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	by = 1
	eA = m.G1
	if eA == by {
		bC = h
		bD = aD
		bE = by
		goto i
	}
	goto bz
bA:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+288))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = 7
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+164))
	if bA == 0 {
		goto c
	}
	V = bA
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 7
	eC = *(*int32)(unsafe.Add(a, uint32(V)+40))
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = eC + 1
	bB = *(*int32)(unsafe.Add(a, uint32(V)+164))
	if bB != 0 {
		V = bB
		goto bG
	}
	goto c
al:
	bH = u & 12
	if bH != 0 {
		E = bH
		v = B
		F = u
		J = I
		w = C
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = 1
	eP = *(*int32)(unsafe.Add(a, uint32(aE)))
	ag = eP
	aF = aE
	goto am
an:
	bI = 1
	m.StepsLeft = b - 1
	eR = Fn2238(m, ag, 16924587, -1, bI, -1)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == bI {
		i = ag
		j = B
		k = aF
		p = I
		l = C
		n = 8
		goto a
	}
	bJ = eR
	goto ao
ap:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aG = eU
	goto aq
ar:
	if aG != 0 {
		goto f
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = eW - 8
	aK = *(*int64)(unsafe.Add(a, uint32(aH)))
	if !(2 <= uint64(aK)) {
		eX = *(*int32)(unsafe.Add(a, _consts[32]))
		ah = base.B2i32(eX == 0)
		W = aH
		aL = aK
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(aH))) = aK - 1
	goto f
at:
	if ah != 0 {
		bM = ah
		goto az
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[33]))
	ai = eZ
	goto au
av:
	m.StepsLeft = b - 1
	e1 = m.T0[ai].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		i = ai
		j = v
		k = W
		p = aL
		l = w
		n = 9
		goto a
	}
	aI = e1
	goto aw
ax:
	e4 = 20090600
	e5 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = e5 - aI
	e6 = 20090636
	e7 = *(*int32)(unsafe.Add(a, _consts[35]))
	bK = e7 - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = bK
	bL = bK
	goto ay
aA:
	e9 = *(*int32)(unsafe.Add(a, _consts[36]))
	aJ = e9
	goto aB
aC:
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		i = aJ
		j = v
		k = W
		p = aL
		l = w
		n = 10
		goto a
	}
	goto f
aD:
	fd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(fd)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 26
	goto aE
}
func Fn2888(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bx, by, bz, bA, bB, h, bC, bD, bE, bF, bG, bH, bI, bJ, e int32
	var B, aB, aC, aD, ae, aE, aF, bK, bL, bM, bN, bO, bP, bQ, j, bR int32
	var af, bS, ag, bT, bU, aG, bV, w, ah, L, d, C, n, bW, aH, bX int32
	var bY, c, bZ, aI, ai, b0, N, O, P, aJ, aK, b1, aL, aM, aN, b2 int32
	var aj, b3, b4, Q, f, o, b5, b6, aO, b7, k, b8, b9, ca, cb, cc int32
	var aP, D, cd, aQ, aR, aS, ak, ce, aT, aU, cf, R, E, F, cg, ch int32
	var ci, S, cj, T, aV, ck, cl, aW, cm, aX, aY, g, cn, U, co, V int32
	var cp, aZ, W, cq, al, x, a0, a1, a2, a3, am, a4, a5, a6, an, a7 int32
	var a8, cr, G, ao, y, X, cs, Y, ct, Z, cu, aa, cv, ap, z, a9 int32
	var ba, bb, bc, aq, bd, be, bf, ar, bg, bh, cw, H, bi, bj, as, bk int32
	var bl, at, au, bm, bn, bo, av, A, I, J, K, cx, ab, cy, cz, cA int32
	var cB, cC, cD, bp, bq, aw, cE, cF, cG, ax, cH, cI, ac, cJ, cK, ad int32
	var cL, cM, cN, ay, cO, cP, cQ, cR, cS, br, bs, bt, bu, cT, cU, az int32
	var cV, cW, p, q, r, s, t, u, v, cX, cY, cZ, c0, c1, c2, i int32
	var c3, c4, c5, bv int32
	var c6, bw, aA int64
	_, _ = cP, cR
	l = 0
	bx = m.G1
	if bx == 2 {
		goto i
	}
	e = l0
	B = l1
	aB = l
	aC = l
	aD = l
	ae = l
	aE = l
	aF = l
	bw = 0
j:
	bK = m.G1
	if bK == 2 {
		goto k
	}
	j = l
l:
	bR = m.G1
	if bR == 0 {
		goto m
	}
	w = B
	ah = aB
	L = aC
	d = aD
	C = aE
	n = aF
	aA = bw
n:
	bW = m.G1
	aH = 0
	if base.B2i32(bW == aH)|base.B2i32(j == aH) != 0 {
		goto o
	}
	c = ah
p:
	bZ = m.G1
	if bZ == 0 {
		goto q
	}
	Q = w
	f = L
	o = ae
r:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	k = Q
t:
	b8 = m.G1
	if b8 == 0 {
		goto u
	}
v:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	aP = k
x:
	D = aP
y:
	cd = m.G1
	if cd == 0 {
		goto z
	}
	aR = e
A:
	aS = aR
	ak = D
B:
	ce = m.G1
	if ce == 0 {
		goto C
	}
	R = aS
	E = o
	F = n
D:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	ci = m.G1
	if ci == 0 {
		goto G
	}
	bm = R
	bn = ak
	bo = f
H:
	av = bm
	A = bn
	I = bo
	J = E
	K = F
g:
	cx = m.G1
	if cx != 0 {
		goto I
	}
	ab = base.B2i32(d == 0)
J:
	cy = m.G1
	if cy == 0 {
		goto K
	}
	aw = ab
L:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
N:
	cG = m.G1
	if cG == 0 {
		goto O
	}
	ax = aw
h:
	cH = m.G1
	if cH == 0 {
		goto P
	}
	ac = ax
Q:
	cJ = m.G1
	if cJ == 0 {
		goto R
	}
	ad = ac
S:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 5) != 0 {
		goto T
	}
	ay = A
U:
	cO = m.G1
	if cO == 0 {
		goto V
	}
	bs = ad
W:
	bt = bs
	bu = ay
X:
	cT = m.G1
	if cT == 0 {
		goto Y
	}
	az = bt
Z:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(j == 6) != 0 {
		goto aa
	}
a:
	m.StepsLeft = b
	return
i:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 40
	bB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c6 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = bC
	B = bJ
	aB = bD
	aC = bE
	aD = bF
	ae = bG
	aE = bH
	aF = bI
	bw = c6
	goto j
b:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = v
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aA
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 40
	m.StepsLeft = b
	return
k:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	j = bQ
	goto l
m:
	af = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if af == 0 {
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+242)))
	if 1 < uint32(bS) {
		goto a
	}
	if B == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	bT = base.B2i32(ag == 0)
	if ag == 0 {
		goto a
	}
	bU = int32(*(*int16)(unsafe.Add(a, uint32(af)+34)))
	aG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	w = aG
	ah = bT
	L = ag
	d = bV
	C = af
	n = bU
	aA = base.I64_extend_i32_u(aG) + 1
	goto n
o:
	m.StepsLeft = b - 1
	bX = Fn2190(m, d, aA)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		p = e
		q = w
		r = ah
		s = L
		t = ae
		u = n
		v = 0
		goto b
	}
	c = bX
	goto p
q:
	if c == 0 {
		goto a
	}
	if w != 0 {
		goto ab
	}
ac:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(w+c))) = uint8(aI)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(ai)+uint32(_consts[38]))))
	if b0 < aI {
		goto ad
	}
ae:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+80)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+201)))
	Q = aj
	f = b4
	o = b3
	goto r
ab:
	base.MemoryCopy(m, c, L, w)
	goto ac
ad:
	if ai == 91 {
		goto af
	}
	N = ai
ag:
	O = 1
	P = c
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(O+c))))
	if N == aJ {
		goto ai
	}
	aL = O
	aM = aJ
aj:
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aM)
	aN = 1
	O = aL + aN
	P = P + aN
	goto ah
af:
	N = 93
	goto ag
ak:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(b2)
	goto ae
ai:
	aK = O + 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aK))))
	if b1 != N {
		goto ak
	}
	aL = aK
	aM = N
	goto aj
s:
	m.StepsLeft = b - 1
	b6 = Fn2487(m, Q, o, c, f)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b7 = m.G1
	if b7 == aO {
		p = e
		q = Q
		r = c
		s = f
		t = o
		u = n
		v = aO
		goto b
	}
	k = b6
	goto t
u:
	if f != 0 {
		D = k
		goto y
	}
	if k != 0 {
		goto al
	}
am:
	goto v
al:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if b9 != 0 {
		aS = e
		ak = k
		goto B
	}
	goto am
w:
	m.StepsLeft = b - 1
	cb = Fn2869(m, e, o, k, c)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		p = e
		q = k
		r = c
		s = f
		t = o
		u = n
		v = 2
		goto b
	}
	aP = cb
	goto x
z:
	aQ = base.B2i32(D == 0)
	if D == 0 {
		av = aQ
		A = D
		I = f
		J = o
		K = n
		goto g
	}
	aR = aQ
	goto A
C:
	aT = n - 1
	aU = aT * 12
	cf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	R = aU + cf
	E = aT
	F = aU
	goto D
E:
	m.StepsLeft = b - 1
	Fn3011(m, d, R, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		p = R
		q = ak
		r = c
		s = f
		t = E
		u = F
		v = 3
		goto b
	}
	goto F
G:
	S = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cj = base.B2i32(S == 0)
	if S == 0 {
		av = cj
		A = S
		I = f
		J = E
		K = F
		goto g
	}
	T = S
	aV = f
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cl = int32(*(*int16)(unsafe.Add(a, uint32(ck))))
	aW = base.B2i32(E != cl)
	if aW == 0 {
		goto ao
	}
	bl = aW
	at = aV
ap:
	au = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if au != 0 {
		T = au
		aV = at
		goto an
	}
	bm = bl
	bn = au
	bo = at
	goto H
ao:
	cm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aX = F + cm
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+10)))
	if aY&512 != 0 {
		goto aq
	}
	as = 0
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(T)+32))
	*(*int32)(unsafe.Add(a, uint32(bk))) = as
	bl = bk
	at = as
	goto ap
aq:
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	if g&3 == 0 {
		x = g
		goto c
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cn == 0 {
		goto as
	}
	U = g + 1
	if U&3 == 0 {
		x = U
		goto c
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if co == 0 {
		G = U
		goto d
	}
	V = g + 2
	if V&3 == 0 {
		x = V
		goto c
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cp == 0 {
		G = V
		goto d
	}
	aZ = 3
	W = g + aZ
	if W&aZ == 0 {
		x = W
		goto c
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cq == 0 {
		G = W
		goto d
	}
	al = g + 4
	if al&3 != 0 {
		G = al
		goto d
	}
	x = al
c:
	a0 = x - 5
	a1 = x - 4
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 4
	a3 = a0 + a2
	am = a1 + a2
	a4 = *(*int32)(unsafe.Add(a, uint32(am)))
	a5 = -2139062144
	if (16843008-a4|a4)&a5 == a5 {
		a0 = a3
		a1 = am
		goto at
	}
	a6 = a3
	an = am
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 1
	a8 = a6 + a7
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cr != 0 {
		a6 = a8
		an = an + a7
		goto au
	}
	G = a8
d:
	ao = G - g
av:
	y = g + ao
	if aY&4 != 0 {
		goto aw
	}
	bj = y
ax:
	as = bj + 1
	goto ar
as:
	ao = 0
	goto av
aw:
	X = y + 1
	if X&3 == 0 {
		z = X
		goto e
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cs == 0 {
		goto ay
	}
	Y = y + 2
	if Y&3 == 0 {
		z = Y
		goto e
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if ct == 0 {
		H = Y
		goto f
	}
	bv = 3
	Z = y + bv
	if Z&bv == 0 {
		z = Z
		goto e
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cu == 0 {
		H = Z
		goto f
	}
	aa = y + 4
	if aa&3 == 0 {
		z = aa
		goto e
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cv == 0 {
		H = aa
		goto f
	}
	ap = y + 5
	if ap&3 != 0 {
		H = ap
		goto f
	}
	z = ap
e:
	a9 = z - 5
	ba = z - 4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = 4
	bc = a9 + bb
	aq = ba + bb
	bd = *(*int32)(unsafe.Add(a, uint32(aq)))
	be = -2139062144
	if (16843008-bd|bd)&be == be {
		a9 = bc
		ba = aq
		goto az
	}
	bf = bc
	ar = aq
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = 1
	bh = bf + bg
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cw != 0 {
		bf = bh
		ar = ar + bg
		goto aA
	}
	H = bh
f:
	bi = H - X
aB:
	bj = ao + (bi + g) + 1
	goto ax
ay:
	bi = 0
	goto aB
I:
	ab = av
	goto J
K:
	if ab != 0 {
		ax = ab
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(cz) <= uint32(c) {
		goto aC
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(cA) <= uint32(c) {
		goto aD
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(cC)) {
		cD = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = cD
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return
	}
aC:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+552))
	bq = base.B2i32(bp == 0)
	if bp == 0 {
		ax = bq
		goto h
	}
	aw = bq
	goto L
aD:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return
M:
	m.StepsLeft = b - 1
	Fn2165(m, d, c)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		p = aw
		q = A
		r = c
		s = I
		t = J
		u = K
		v = 4
		goto b
	}
	goto N
O:
	m.StepsLeft = b
	return
P:
	cI = *(*int32)(unsafe.Add(a, _consts[32]))
	ac = base.B2i32(cI == 0)
	goto Q
R:
	if ac != 0 {
		bt = ac
		bu = A
		goto X
	}
	cK = *(*int32)(unsafe.Add(a, _consts[33]))
	ad = cK
	goto S
T:
	m.StepsLeft = b - 1
	cM = m.T0[ad].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		p = ad
		q = A
		r = c
		s = I
		t = J
		u = K
		v = 5
		goto b
	}
	ay = cM
	goto U
V:
	cP = 20090600
	cQ = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = cQ - ay
	cR = 20090636
	cS = *(*int32)(unsafe.Add(a, _consts[35]))
	br = cS - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = br
	bs = br
	goto W
Y:
	cU = *(*int32)(unsafe.Add(a, _consts[36]))
	az = cU
	goto Z
aa:
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		p = az
		q = bu
		r = c
		s = I
		t = J
		u = K
		v = 6
		goto b
	}
	goto a
	goto a
}
func Fn2914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bY, bZ, b0, b1, b2, g, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, c, j, t, d, a9, Y, N, Z, ba, bb, bc, ce, cf, cg int32
	var ch, ci, cj, ck, q, cl, cm, bd, cn, be, co, aa, f, ab, aH, cp int32
	var cq, cr, bf, ac, k, O, cs, ct, bg, ad, cu, bh, cv, cw, H, bi int32
	var ae, af, ag, cx, bj, cy, cz, aI, ah, ai, cA, aj, cB, bk, bl, I int32
	var r, ak, aJ, u, cC, cD, bm, cE, i, cF, cG, J, bn, cH, cI, al int32
	var cJ, bo, cK, cL, cM, cN, cO, aK, cP, cQ, cR, am, P, aL, cS, cT int32
	var cU, cV, cW, cX, cY, aM, cZ, bp, c0, c1, l, c2, c3, bq, c4, c5 int32
	var c6, c7, br, bs, c8, c9, da, db, dc, dd, aN, de, df, dg, aO, dh int32
	var aP, di, v, dj, bt, dk, dl, an, dm, aQ, dn, do, dp, dq, dr, Q int32
	var ds, dt, du, dv, n, e, R, bu, dw, dx, dy, dz, dA, dB, dC, ao int32
	var dD, bv, dE, s, bw, dF, dG, dH, dI, dJ, bx, dK, dL, K, dM, by int32
	var dN, bz, dO, dP, dQ, ap, bA, dR, dS, dT, aR, aS, dU, bB, S, dV int32
	var bC, aT, aU, aV, aW, dW, dX, dY, dZ, d0, d1, T, d2, d3, d4, aX int32
	var d5, bD, aq, ar, d6, as, at, d7, au, bE, av, bF, d8, bG, d9, bH int32
	var bI, aw, aY, aZ, ea, bJ, ax, ay, bK, bL, bM, bN, bO, o, bP, w int32
	var L, U, eb, bQ, bR, ec, bS, a0, az, a1, aA, aB, aC, ed, bT, bU int32
	var x, V, y, z, W, ee, bV, aD, X, ef, eg, aE, eh, ei, ej, ek int32
	var a2, el, em, aF, en, eo, a3, aG, a4, a5, a6, a7, ep, eq, er, A int32
	var B, C, D, E, F, G, es, et, eu, ev, ew, ex, h, ey, ez, eA int32
	var eB, bW, a8, bX int64
	_ = ei
	p = 0
	bY = m.G1
	if bY == 2 {
		goto n
	}
	c = l0
	j = l1
	t = l2
	d = l3
	a9 = p
	Y = p
	N = p
	Z = p
	ba = p
	bb = p
	bc = p
o:
	ce = m.G1
	if ce == 2 {
		goto p
	}
	q = p
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	aa = a9
	f = ba
	ab = bb
	aH = bc
s:
	cp = m.G1
	if cp == 0 {
		goto t
	}
	ac = aa
	k = Y
	O = Z
u:
	cs = m.G1
	if cs == 0 {
		goto v
	}
	ae = ac
	af = N
	ag = O
w:
	cx = m.G1
	bj = 0
	if base.B2i32(cx == bj)|base.B2i32(q == bj) != 0 {
		goto x
	}
y:
	cz = m.G1
	if cz == 0 {
		x = j
		V = ae
		y = k
		z = af
		W = ag
		goto b
	}
	aI = ae
	ah = af
	ai = ag
g:
	cA = m.G1
	if cA != 0 {
		goto z
	}
	aj = base.B2i32(k <= 0)
A:
	cB = m.G1
	if cB == 0 {
		goto B
	}
	bk = aj
	bl = ai
C:
	I = j
	r = bk
	ak = k
	aJ = ah
	u = bl
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(q == 1) != 0 {
		goto E
	}
	i = ak
F:
	cF = m.G1
	cG = m.G1
	if cG != 0 {
		goto G
	}
	J = base.B2i32(i == 0)
H:
	if J != 0 {
		goto I
	}
	bn = 1
J:
	if bn == 0 {
		aw = I
		aY = i
		aZ = J
		goto h
	}
	cH = m.G1
	if cH == 0 {
		goto K
	}
	al = I
L:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(q == 2) != 0 {
		goto M
	}
	aP = al
N:
	di = m.G1
	if di == 0 {
		aq = aP
		ar = J
		goto O
	}
	v = aP
P:
	dj = m.G1
	if dj == 0 {
		goto Q
	}
	an = J
R:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(q == 3) != 0 {
		goto S
	}
	bD = v
T:
	aq = bD
	ar = an
O:
	d6 = m.G1
	if d6 == 0 {
		goto U
	}
	as = aq
	at = ar
V:
	d7 = m.G1
	if d7 == 0 {
		goto W
	}
	bE = at
X:
	av = as
	bF = bE
Y:
	d8 = m.G1
	if d8 == 0 {
		goto Z
	}
	bI = i
aa:
	aw = av
	aY = bI
	aZ = bF
h:
	ea = m.G1
	if ea == 0 {
		goto ab
	}
	bL = r
	bM = aY
	bN = aZ
	bO = u
ac:
	o = aw
	bP = bL
	w = bM
	L = bN
	U = bO
ad:
	eb = m.G1
	if eb == 0 {
		goto ae
	}
	az = o
	a1 = bP
	aA = w
	aB = L
	aC = U
i:
	ed = m.G1
	if ed == 0 {
		goto af
	}
	bU = a1
ag:
	x = az
	V = bU
	y = aA
	z = aB
	W = aC
b:
	ee = m.G1
	if ee == 0 {
		goto ah
	}
	aD = V
	X = W
ai:
	ef = m.G1
	if ef == 0 {
		goto aj
	}
	aE = aD
ak:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(q == 4) != 0 {
		goto al
	}
am:
	ek = m.G1
	if ek == 0 {
		goto an
	}
ao:
	a2 = aE
ap:
	el = m.G1
	if el == 0 {
		goto aq
	}
	aF = c
ar:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(q == 5) != 0 {
		goto as
	}
at:
	a3 = aF
	aG = x
	a4 = a2
	a5 = y
	a6 = z
	a7 = X
j:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(q == 6) != 0 {
		goto au
	}
av:
	er = m.G1
	if er == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 44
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
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = b3
	j = cd
	t = b4
	d = b5
	a9 = b6
	Y = b7
	N = b8
	Z = b9
	ba = ca
	bb = cb
	bc = cc
	goto o
a:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = G
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = aH
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 44
	m.StepsLeft = b
	return 0
p:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	q = ck
	goto q
r:
	cm = m.G0
	bd = cm - 48
	m.G0 = bd
	if j != 0 {
		goto ax
	}
	be = 0
ay:
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = base.B2i32(t == 0)
	f = bd
	ab = co
	aH = be
	goto s
ax:
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	be = cn
	goto ay
t:
	if aa != 0 {
		az = j
		a1 = aa
		aA = Y
		aB = N
		aC = Z
		goto i
	}
	cq = base.B2i32(d == 0)
	if d == 0 {
		az = j
		a1 = cq
		aA = Y
		aB = N
		aC = Z
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ac = base.B2i32(bf == 139)
	k = cr
	O = bf
	goto u
v:
	if ac != 0 {
		aI = ac
		ah = N
		ai = O
		goto g
	}
	if O == 176 {
		goto az
	}
	bg = O
aA:
	ad = bg & 255
	if ad != 177 {
		goto aB
	}
	bh = d
aC:
	cv = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	H = cw
aD:
	bi = base.B2i32(k == H)
	if k == H {
		aI = bi
		ah = ad
		ai = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	ae = bi
	af = ad
	ag = H
	goto w
az:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bg = ct
	goto aA
aB:
	if ad != 139 {
		H = 1
		goto aD
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bh = cu
	goto aC
x:
	m.StepsLeft = b - 1
	Fn2234(m, c, 16808551, f)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		A = c
		B = j
		C = ae
		D = k
		E = af
		F = ag
		G = 0
		goto a
	}
	goto y
z:
	aj = aI
	goto A
B:
	if aj != 0 {
		o = j
		bP = aj
		w = k
		L = ah
		U = ai
		goto ad
	}
	bk = t + 4
	bl = 0
	goto C
E:
	m.StepsLeft = b - 1
	cD = Fn3131(m, c, d, u, ak)
	a = m.M
	b = m.StepsLeft
	bm = 1
	cE = m.G1
	if cE == bm {
		A = c
		B = I
		C = r
		D = ak
		E = aJ
		F = u
		G = bm
		goto a
	}
	i = cD
	goto F
G:
	J = aJ
	goto H
I:
	bn = cF
	goto J
K:
	if I != 0 {
		v = I
		goto P
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	al = cI
	goto L
M:
	bo = 0
	cK = m.G1
	if cK == 2 {
		goto aE
	}
	am = al
	P = i
	aL = bo
aF:
	cS = m.G1
	if cS == 2 {
		goto aG
	}
	aM = bo
aH:
	cZ = m.G1
	bp = 0
	if base.B2i32(cZ == bp)|base.B2i32(aM == bp) != 0 {
		goto aI
	}
	l = aL
aJ:
	c2 = m.G1
	if c2 == 0 {
		goto aK
	}
aL:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(aM == 1) != 0 {
		goto aM
	}
aN:
	c5 = m.G1
	if c5 == 0 {
		goto aO
	}
aP:
	c6 = m.G1
	if c6 == 0 {
		goto aQ
	}
k:
	c7 = m.G1
	if c7 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dh = m.G1
	if dh == 1 {
		A = c
		B = al
		C = r
		D = i
		E = J
		F = u
		G = 2
		goto a
	}
	aP = aO
	goto N
aE:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(aK)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	am = cP
	P = cR
	aL = cQ
	goto aF
l:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bs
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = am
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = br
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 12
	aO = 0
	goto c
aG:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aM = cY
	goto aH
aI:
	m.StepsLeft = b - 1
	c0 = Fn2190(m, am, 72)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		br = aL
		bs = 0
		goto l
	}
	l = c0
	goto aJ
aK:
	if l != 0 {
		goto aP
	}
	if P == 0 {
		goto k
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn2166(m, am, P)
	a = m.M
	b = m.StepsLeft
	bq = 1
	c4 = m.G1
	if c4 == bq {
		br = l
		bs = bq
		goto l
	}
	goto aN
aO:
	aO = l
	goto c
aQ:
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	goto k
aR:
	aO = l
	goto c
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	dk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bt < dk {
		as = v
		at = bt
		goto V
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	an = dl
	goto R
S:
	aQ = 0
	dn = m.G1
	if dn == 2 {
		goto aS
	}
	n = an
	e = v
	R = i
	bu = aQ
	bW = 0
aT:
	dw = m.G1
	if dw == 2 {
		goto aU
	}
	ao = aQ
aV:
	dD = m.G1
	if dD == 0 {
		goto aW
	}
	s = bu
	bw = aQ
aX:
	dF = m.G1
	if dF == 0 {
		goto aY
	}
	a8 = bW
aZ:
	dJ = m.G1
	bx = 0
	if base.B2i32(dJ == bx)|base.B2i32(ao == bx) != 0 {
		goto a0
	}
	K = s
a1:
	dM = m.G1
	if K != 0 {
		goto a2
	}
	by = 1
a3:
	if by == 0 {
		S = K
		goto a4
	}
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(ao == 1) != 0 {
		goto a5
	}
a6:
	dP = m.G1
	dQ = m.G1
	if dQ != 0 {
		goto a7
	}
	ap = base.B2i32(R == 0)
a8:
	if ap != 0 {
		goto a9
	}
	bA = 1
ba:
	if bA != 0 {
		goto bb
	}
bc:
	dT = m.G1
	if dT == 0 {
		goto bd
	}
	aR = ap
	aS = K
m:
	dU = m.G1
	if dU != 0 {
		goto be
	}
	bB = aR
bf:
	S = bB
a4:
	dV = m.G1
	if dV == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d5 = m.G1
	if d5 == 1 {
		A = c
		B = v
		C = r
		D = i
		E = an
		F = u
		G = 3
		goto a
	}
	bD = aX
	goto T
aS:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 24
	dr = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(Q)))
	dt = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	du = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	eB = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	n = ds
	e = dv
	R = dt
	bu = du
	bW = eB
	goto aT
e:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = aW
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(T))) = n
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aV
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = a8
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 24
	aX = 0
	goto d
aU:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	ao = dC
	goto aV
aW:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bv << 1
	dE = *(*int32)(unsafe.Add(a, uint32(n)+380))
	s = bv<<5 | 8
	bw = base.B2i32(uint32(dE) <= uint32(e))
	goto aX
aY:
	if bw != 0 {
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(n)+372))
	if uint32(dG) <= uint32(e) {
		goto bh
	}
	dH = *(*int32)(unsafe.Add(a, uint32(n)+376))
	if uint32(e) < uint32(dH) {
		goto f
	}
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(n)+334)))
	if uint32(s) <= uint32(dI) {
		aR = e
		aS = s
		goto m
	}
f:
	a8 = base.I64_extend_i32_u(s)
	goto aZ
bh:
	if 129 <= uint32(s) {
		goto f
	}
	aR = e
	aS = s
	goto m
a0:
	m.StepsLeft = b - 1
	dK = Fn2191(m, n, e, a8)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		aU = e
		aV = s
		aW = 0
		goto e
	}
	K = dK
	goto a1
a2:
	by = dM
	goto a3
a5:
	m.StepsLeft = b - 1
	Fn2411(m, n, e)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dO = m.G1
	if dO == bz {
		aU = e
		aV = K
		aW = bz
		goto e
	}
	goto a6
a7:
	ap = e
	goto a8
a9:
	bA = dP
	goto ba
bb:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(ao == 2) != 0 {
		goto bi
	}
bj:
	goto bc
bi:
	m.StepsLeft = b - 1
	Fn2166(m, n, R)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		aU = ap
		aV = K
		aW = 2
		goto e
	}
	goto bj
bd:
	aX = 0
	goto d
be:
	bB = aS
	goto bf
bg:
	bC = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bC + 1
	aT = S + bC<<4
	*(*int32)(unsafe.Add(a, uint32(aT+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(aT+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aT+8))) = R
	aX = S
	goto d
U:
	if aq != 0 {
		av = aq
		bF = ar
		goto Y
	}
	aw = 0
	aY = i
	aZ = ar
	goto h
W:
	*(*int32)(unsafe.Add(a, uint32(as))) = at + 1
	au = at<<4 + as
	*(*int32)(unsafe.Add(a, uint32(au+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(au+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(au+8))) = i
	bE = au
	goto X
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(av)))
	bH = 4
	*(*int32)(unsafe.Add(a, uint32(d9<<(uint(bH)%32)+av-bH))) = bG
	bI = bG
	goto aa
ab:
	bJ = r + 4
	ax = u + 1
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	bK = base.B2i32(ax < ay)
	if ax < ay {
		I = aw
		r = bJ
		ak = ay
		aJ = bK
		u = ax
		goto D
	}
	bL = bJ
	bM = ay
	bN = bK
	bO = ax
	goto ac
ae:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+83)))
	if bQ != 0 {
		x = o
		V = bQ
		y = w
		z = L
		W = U
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ec = base.B2i32(bR != 139)
	if bR != 139 {
		x = o
		V = ec
		y = w
		z = L
		W = U
		goto b
	}
	bS = base.B2i32(o == 0)
	if o == 0 {
		x = o
		V = bS
		y = w
		z = L
		W = U
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o+aH<<4+8)))
	*(*int32)(unsafe.Add(a, uint32(a0)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = d
	a3 = c
	aG = o
	a4 = bS
	a5 = w
	a6 = L
	a7 = a0
	goto j
af:
	bT = base.B2i32(d == 0)
	if d == 0 {
		a3 = c
		aG = az
		a4 = bT
		a5 = aA
		a6 = aB
		a7 = aC
		goto j
	}
	bU = bT
	goto ag
ah:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	aD = base.B2i32(uint32(bV) < 2)
	X = bV
	goto ai
aj:
	if aD != 0 {
		a2 = aD
		goto ap
	}
	eg = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+242)) = uint8(eg)
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bX
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bX
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 1394
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1395
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	aE = f + 20
	goto ak
al:
	m.StepsLeft = b - 1
	ei = Fn2389(m, aE, d)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		A = c
		B = x
		C = aE
		D = y
		E = z
		F = X
		G = 4
		goto a
	}
	goto am
an:
	*(*uint8)(unsafe.Add(a, uint32(c)+242)) = uint8(X)
	goto ao
aq:
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = em
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2166(m, aF, d)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		A = aF
		B = x
		C = a2
		D = y
		E = z
		F = X
		G = 5
		goto a
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn2167(m, ab, t)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		A = a3
		B = aG
		C = a4
		D = a5
		E = a6
		F = a7
		G = 6
		goto a
	}
	goto av
aw:
	m.G0 = f + 48
	m.StepsLeft = b
	return aG
}
func Fn2965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, aB, aC, aD, aE, aF, o, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var c, d, u, v, w, x, e, ak, G, aP, aQ, aR, aS, aT, aU, aV int32
	var g, aW, y, aX, al, z, q, aY, am, aZ, an, a0, a1, Y, a2, ao int32
	var a3, a4, H, a5, a6, I, a7, a8, ap, a9, t, ba, bb, bc, A, bd int32
	var be, bf, r, bg, bh, J, bi, bj, bk, Z, bl, bm, bn, aa, bo, bp int32
	var bq, B, br, aq, ab, bs, bt, K, bu, bv, bw, ar, L, ac, bx, f int32
	var ad, by, as, at, ae, bz, bA, au, av, af, ag, N, O, bB, bC, bD int32
	var P, bE, bF, bG, bH, ah, bI, C, Q, R, S, T, bJ, bK, s, U int32
	var D, E, F, bL, V, bM, bN, W, bO, bP, aw, bQ, ai, bR, bS, aj int32
	var bT, bU, bV, h, i, j, k, l, n, bW, bX, bY, bZ, b0, b1, p int32
	var b2, b3, b4 int32
	var ax, ay, az, aA int64
	_, _ = bm, bp
	X = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	c = l0
	d = l1
	u = l2
	v = l3
	w = l4
	x = l5
	e = l6
	ak = X
	G = X
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	g = X
j:
	aW = m.G1
	if aW != 0 {
		goto k
	}
	y = base.B2i32(u != 86)
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	z = y
	q = G
n:
	aY = m.G1
	if q != 0 {
		goto o
	}
	am = 1
p:
	if am != 0 {
		goto q
	}
	ao = z
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	H = ao
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
	}
	I = H
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	t = I
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	A = q
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	r = t
B:
	bg = m.G1
	if bg == 0 {
		goto C
	}
	J = A
D:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	Z = J
F:
	bl = m.G1
	if bl == 0 {
		goto G
	}
	aq = r
	ab = Z
H:
	bs = m.G1
	if bs == 0 {
		goto I
	}
	K = aq
J:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	ar = K
L:
	L = ar
	ac = ab
M:
	bx = m.G1
	if bx|L == 0 {
		s = c
		U = d
		D = e
		E = L
		F = ac
		goto b
	}
	f = L
	ad = ac
d:
	by = m.G1
	if by == 0 {
		goto N
	}
	ag = d
	N = e
	O = ad
O:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
	P = ag
Q:
	bE = m.G1
	if bE == 0 {
		goto R
	}
S:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 6) != 0 {
		goto T
	}
	ah = c
U:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	C = ah
	Q = P
	R = N
	S = f
	T = O
e:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 7) != 0 {
		goto W
	}
X:
	s = C
	U = Q
	D = R
	E = S
	F = T
b:
	bL = m.G1
	if bL != 0 {
		goto Y
	}
	V = base.B2i32(x == 0)
Z:
	bM = m.G1
	if bM == 0 {
		goto aa
	}
	W = V
ab:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 8) != 0 {
		goto ac
	}
ad:
	aw = W
ae:
	bQ = m.G1
	if bQ != 0 {
		goto af
	}
	ai = base.B2i32(v == 0)
ag:
	bR = m.G1
	if bR == 0 {
		goto ah
	}
	aj = s
ai:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 9) != 0 {
		goto aj
	}
f:
	bV = m.G1
	if bV == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 36
	aF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aG
	d = aO
	u = aH
	v = aI
	w = aJ
	x = aK
	e = aL
	ak = aM
	G = aN
	goto h
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = n
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = l
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 36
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
	g = aV
	goto j
k:
	y = ak
	goto l
m:
	if base.B2i32(y == 0)&base.B2i32(w == 89) != 0 {
		C = c
		Q = d
		R = e
		S = y
		T = G
		goto e
	}
	if u != 87 {
		goto al
	}
	switch w - 86 {
	case 0, 3:
		C = c
		Q = d
		R = e
		S = y
		T = G
		goto e
	default:
	}
al:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	z = al
	q = base.B2i32(al == 0)
	goto n
o:
	am = aY
	goto p
q:
	aZ = m.G1
	an = 0
	if base.B2i32(aZ == an)|base.B2i32(g == an) != 0 {
		goto am
	}
	Y = z
an:
	a2 = m.G1
	if a2 == 0 {
		L = Y
		ac = q
		goto M
	}
	ao = Y
	goto r
am:
	m.StepsLeft = b - 1
	a0 = Fn2190(m, z, 100)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		h = c
		i = d
		j = e
		k = z
		l = q
		n = 0
		goto a
	}
	Y = a0
	goto an
s:
	a4 = *(*int32)(unsafe.Add(a, _consts[32]))
	H = base.B2i32(a4 == 0)
	goto t
u:
	if H != 0 {
		aq = H
		ab = q
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[39]))
	I = a6
	goto v
w:
	m.StepsLeft = b - 1
	a8 = m.T0[I].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	ap = 1
	a9 = m.G1
	if a9 == ap {
		h = c
		i = d
		j = e
		k = I
		l = q
		n = ap
		goto a
	}
	t = a8
	goto x
y:
	bb = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(bb) <= 99 {
		goto ao
	}
ap:
	ax = *(*int64)(unsafe.Add(a, _consts[41]))
	if ax <= 0 {
		goto c
	}
	ay = base.I64_extend_i32_s(t)
	az = int64(*(*uint32)(unsafe.Add(a, _consts[34])))
	if ax-ay <= az {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
c:
	bc = *(*int32)(unsafe.Add(a, _consts[43]))
	A = bc
	goto z
ao:
	*(*int32)(unsafe.Add(a, _consts[40])) = 100
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[42])) = 1
	aA = *(*int64)(unsafe.Add(a, _consts[44]))
	if aA == 0 {
		goto c
	}
	if az < aA-ay {
		goto c
	}
	s = c
	U = d
	D = e
	E = t
	F = q
	goto b
A:
	m.StepsLeft = b - 1
	be = m.T0[A].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		h = c
		i = d
		j = e
		k = t
		l = A
		n = 2
		goto a
	}
	r = be
	goto B
C:
	if r == 0 {
		s = c
		U = d
		D = e
		E = r
		F = A
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, _consts[33]))
	J = bh
	goto D
E:
	m.StepsLeft = b - 1
	bj = m.T0[J].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		h = c
		i = d
		j = e
		k = r
		l = J
		n = 3
		goto a
	}
	Z = bj
	goto F
G:
	bm = 20090600
	bn = *(*int32)(unsafe.Add(a, _consts[34]))
	aa = bn + Z
	*(*int32)(unsafe.Add(a, _consts[34])) = aa
	bo = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(bo) < uint32(aa) {
		goto ar
	}
as:
	bp = 20090636
	bq = *(*int32)(unsafe.Add(a, _consts[35]))
	B = bq + 1
	*(*int32)(unsafe.Add(a, _consts[35])) = B
	br = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(B) <= uint32(br) {
		f = r
		ad = B
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = B
	f = r
	ad = B
	goto d
ar:
	*(*int32)(unsafe.Add(a, _consts[45])) = aa
	goto as
I:
	bt = *(*int32)(unsafe.Add(a, _consts[43]))
	K = bt
	goto J
K:
	m.StepsLeft = b - 1
	bv = m.T0[K].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		h = c
		i = d
		j = e
		k = K
		l = ab
		n = 4
		goto a
	}
	ar = bv
	goto L
N:
	as = 0
	at = base.B2i32(d == as)
	base.MemoryFill(m, f, as, int32(100))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(u)
	if d != 0 {
		goto at
	}
	ae = 90
au:
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ae)
	if e == 0 {
		goto av
	}
	av = ae
	af = e
aw:
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(af)
	ag = av
	N = af
	O = at
	goto O
at:
	ae = d
	goto au
av:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+120)))
	au = bA << 30 >> 31
	av = au
	af = au & 67
	goto aw
P:
	m.StepsLeft = b - 1
	bC = Fn3183(m, c, x)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		h = c
		i = ag
		j = N
		k = f
		l = O
		n = 5
		goto a
	}
	P = bC
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = P
	goto S
T:
	m.StepsLeft = b - 1
	bG = Fn3183(m, c, v)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		h = c
		i = P
		j = N
		k = f
		l = O
		n = 6
		goto a
	}
	ah = bG
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ah
	m.StepsLeft = b
	return f
W:
	m.StepsLeft = b - 1
	Fn2234(m, C, 16843165, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		h = C
		i = Q
		j = R
		k = S
		l = T
		n = 7
		goto a
	}
	goto X
Y:
	V = U
	goto Z
aa:
	if V != 0 {
		aw = V
		goto ae
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	W = bN
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2166(m, W, x)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		h = s
		i = W
		j = D
		k = E
		l = F
		n = 8
		goto a
	}
	goto ad
af:
	ai = aw
	goto ag
ah:
	if ai != 0 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = bS
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2166(m, aj, v)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		h = aj
		i = ai
		j = D
		k = E
		l = F
		n = 9
		goto a
	}
	goto f
ak:
	m.StepsLeft = b
	return 0
}
func Fn2973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aU, aV, aW, aX, aY, f, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var A, c, q, k, l, av, K, aw, ax, a8, a9, ba, bb, bc, bd, be int32
	var L, bf, bg, ay, az, S, d, T, D, bh, U, bi, bj, bk, aA, g int32
	var bl, B, C, E, F, G, aB, bm, bn, aC, bo, V, bp, h, W, X int32
	var Y, Z, aa, ab, aD, ac, r, s, bq, i, n, br, ad, aE, bs, bt int32
	var bu, aF, aG, aH, bv, aI, ae, af, bw, aJ, bx, by, ag, bz, N, O int32
	var bA, bB, aK, bC, bD, ah, o, P, Q, p, bE, ai, H, I, R, J int32
	var aj, aL, ak, al, am, aM, bF, bG, aN, aO, aP, an, bH, bI, aQ, t int32
	var u, v, w, x, y, bJ, bK, bL, aR, e, bM, ao, ap, aq, ar, as int32
	var at, au, bN, bO, bP, bQ, bR, bS, j, bT, bU, bV int32
	var aS, aT int64
	z = 0
	aU = m.G1
	if aU == 2 {
		goto k
	}
	A = l0
	c = l1
	q = l2
	k = l3
	l = l4
	av = z
	K = z
	aw = z
	ax = z
l:
	a8 = m.G1
	if a8 == 2 {
		goto m
	}
	L = z
n:
	bf = m.G1
	if bf == 0 {
		goto o
	}
	S = z
	d = av
	T = aw
	D = ax
	aT = 0
p:
	bh = m.G1
	if bh == 0 {
		goto q
	}
	aA = S
	g = T
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	V = q
t:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	ae = V
	af = k
v:
	bw = m.G1
	aJ = 0
	if base.B2i32(bw == aJ)|base.B2i32(L == aJ) != 0 {
		goto w
	}
	ag = ae
x:
	bz = m.G1
	if bz|ag == 0 {
		e = g
		goto a
	}
	N = ag
	O = af
g:
	bA = m.G1
	if bA == 0 {
		goto y
	}
z:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(L == 1) != 0 {
		goto A
	}
B:
	bD = m.G1
	if bD == 0 {
		goto h
	}
	ah = N
	o = O
	P = l
	Q = d
	p = K
i:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	t = c
	u = ah
	v = o
	w = P
	x = Q
	y = p
c:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(L == 2) != 0 {
		goto D
	}
h:
	bL = m.G1
	if bL != 0 {
		goto E
	}
	aR = 1
F:
	e = aR
a:
	bM = m.G1
	if bM == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 36
	aY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	A = aZ
	c = a0
	q = a1
	k = a2
	l = a3
	av = a4
	K = a7
	aw = a5
	ax = a6
	goto l
e:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = au
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = at
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 36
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
	L = be
	goto n
o:
	bg = m.G0
	ay = bg - 16
	m.G0 = ay
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	aS = *(*int64)(unsafe.Add(a, uint32(az)+32))
	S = base.B2i32(aS&268435457 == 1)
	d = az
	T = 0
	D = ay
	aT = aS
	goto p
q:
	if S != 0 {
		e = T
		goto a
	}
	U = 0
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+202)))
	if bi&6 != 0 {
		e = U
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if bj == 0 {
		e = U
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
	aA = base.B2i32(bk == 0)
	g = U
	goto r
s:
	if aA != 0 {
		bo = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
		V = bo
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+204))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if q == 0 {
		goto H
	}
	if C == 0 {
		t = c
		u = q
		v = k
		w = l
		x = C
		y = B
		goto c
	}
	E = q
	F = C
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if G == aB {
		goto J
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[48]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[48]))))
	if bm != bn {
		t = c
		u = E
		v = k
		w = G
		x = F
		y = B
		goto c
	}
K:
	aC = 1
	E = E + aC
	F = F + aC
	goto I
H:
	if C == 0 {
		ah = q
		o = k
		P = l
		Q = C
		p = B
		goto i
	}
	t = c
	u = q
	v = k
	w = l
	x = C
	y = B
	goto c
J:
	if G != 0 {
		goto K
	}
	ah = E
	o = k
	P = G
	Q = F
	p = B
	goto i
u:
	if V == 0 {
		goto L
	}
	aE = k
M:
	if aT&268435456 == 0 {
		e = g
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+428))
	if bs != 0 {
		e = g
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if bt != 0 {
		e = g
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+408))
	aF = 0
	aG = base.B2i32(bu <= aF)
	if aG == aF {
		goto N
	}
	aI = aG
O:
	ae = aI
	af = aE
	goto v
L:
	h = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if W == h {
		goto P
	}
	if W&223 != 83 {
		goto Q
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if X == 0 {
		goto R
	}
	if X&223 != 81 {
		goto S
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if Y == 0 {
		goto T
	}
	if Y&223 != 76 {
		goto U
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if Z == 0 {
		goto V
	}
	if Z&223 != 73 {
		goto W
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa == 0 {
		goto X
	}
	if aa&223 != 84 {
		goto Y
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if ab == 0 {
		goto Z
	}
	aD = base.B2i32(ab&223 == 69)
	if aD == 0 {
		goto aa
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ac == 0 {
		goto ab
	}
	if ac == 95 {
		N = h
		O = aD
		goto g
	}
	r = ac + 19316848
	s = 16913102
d:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	i = bq
	n = s
b:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[48]))))
	if ad == i {
		N = i
		O = ad
		goto g
	}
	aE = ad
	goto M
P:
	i = h
	n = 16913096
	goto b
Q:
	r = W + 19316848
	s = 16913096
	goto d
R:
	i = h
	n = 16913097
	goto b
S:
	r = X + 19316848
	s = 16913097
	goto d
T:
	i = h
	n = 16913098
	goto b
U:
	r = Y + 19316848
	s = 16913098
	goto d
V:
	i = h
	n = 16913099
	goto b
W:
	r = Z + 19316848
	s = 16913099
	goto d
X:
	i = h
	n = 16913100
	goto b
Y:
	r = aa + 19316848
	s = 16913100
	goto d
Z:
	i = h
	n = 16913101
	goto b
aa:
	r = ab + 19316848
	s = 16913101
	goto d
ab:
	i = h
	n = 16913102
	goto b
N:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+432))
	bv = base.B2i32(aH == 0)
	if aH == 0 {
		e = g
		goto a
	}
	aI = bv
	goto O
w:
	m.StepsLeft = b - 1
	bx = Fn2980(m, d, c, l)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		ao = c
		ap = ae
		aq = af
		ar = l
		as = d
		at = K
		au = 0
		goto e
	}
	ag = bx
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	goto z
A:
	m.StepsLeft = b - 1
	Fn2234(m, A, 16817254, D)
	a = m.M
	b = m.StepsLeft
	aK = 1
	bC = m.G1
	if bC == aK {
		ao = c
		ap = N
		aq = O
		ar = l
		as = d
		at = K
		au = aK
		goto e
	}
	goto B
C:
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ai == 0 {
		t = c
		u = ai
		v = o
		w = P
		x = Q
		y = p
		goto c
	}
	H = c
	I = ai
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if R == J {
		goto ad
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[48]))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[48]))))
	if bH != bI {
		t = H
		u = I
		v = o
		w = R
		x = J
		y = p
		goto c
	}
ae:
	aQ = 1
	H = H + aQ
	I = I + aQ
	goto ac
ad:
	if J != 0 {
		goto ae
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if o == 0 {
		goto af
	}
	if aj == 0 {
		goto ag
	}
	ak = o
	al = aj
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if am == aM {
		goto ai
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[48]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[48]))))
	aN = bF - bG
	if aN != 0 {
		aP = aN
		goto j
	}
aj:
	aO = 1
	ak = ak + aO
	al = al + aO
	goto ah
f:
	if an != 0 {
		t = H
		u = I
		v = o
		w = R
		x = J
		y = p
		goto c
	}
	e = g
	goto a
j:
	an = aP
	goto f
af:
	if aj != 0 {
		goto ak
	}
	aL = 0
al:
	aP = aL
	goto j
ak:
	aL = -1
	goto al
ag:
	an = 1
	goto f
ai:
	if am != 0 {
		goto aj
	}
	an = 0
	goto f
D:
	m.StepsLeft = b - 1
	Fn2234(m, A, 17014558, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		ao = t
		ap = u
		aq = v
		ar = w
		as = x
		at = y
		au = 2
		goto e
	}
	goto h
E:
	aR = g
	goto F
G:
	m.G0 = D + 16
	m.StepsLeft = b
	return e
}
func Fn3125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bC, bD, bE, bF, bG, d, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, c, H, I, x, J, K, L, y, ad, aK int32
	var aL, aM, aN, aO, aP, bW, bX, bY, bZ, b0, b1, b2, z, b3, b4, aQ int32
	var ae, f, aR, aS, l, n, o, b5, aT, af, q, b6, aU, aV, b7, aW int32
	var b8, t, N, b9, aX, ag, aY, aZ, a0, a1, ah, ai, ca, aj, A, ak int32
	var O, al, a2, cb, a3, a4, am, an, ao, ap, aq, cc, ar, as, at, au int32
	var cd, u, av, aw, B, s, ce, cf, cg, C, D, ch, ci, a5, a6, ax int32
	var cj, a7, ck, cl, a8, cm, cn, a9, ba, P, p, co, bb, bc, ay, az int32
	var cp, v, bd, cq, be, cr, cs, aA, bf, ct, bg, bh, Q, cu, bi, bj int32
	var aB, aC, bk, aD, aE, aF, cv, cw, bl, cx, bm, cy, bn, bo, bp, E int32
	var aG, aH, cz, bq, br, bs, R, bt, bu, cA, cB, cC, cD, bv, cE, bw int32
	var cF, S, F, w, cG, cH, cI, bx, cJ, G, cK, by, cL, bz, bA, T int32
	var U, V, W, cM, aI, aJ, cN, cO, g, h, i, j, k, cP, bB, X int32
	var Y, Z, aa, ab, ac, cQ, cR, cS, cT, cU, cV, e, cW, cX, cY int32
	r = 0
	bC = m.G1
	if bC == 2 {
		goto f
	}
	c = l0
	H = l1
	I = l2
	x = l3
	J = l4
	K = l5
	L = l6
	y = l7
	ad = l8
	aK = r
	aL = r
	aM = r
	aN = r
	aO = r
	aP = r
g:
	bW = m.G1
	if bW == 2 {
		goto h
	}
	z = r
i:
	b3 = m.G1
	if b3 == 0 {
		goto j
	}
	aQ = aK
	ae = aP
k:
	f = H
	aR = aQ
	aS = aL
	l = aM
	n = aN
	o = aO
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = m.G1
	if b5 == 0 {
		goto m
	}
	af = aR
	q = aS
n:
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	u = af
	av = q
	aw = l
	B = n
	s = o
p:
	ce = m.G1
	if ce == 0 {
		goto q
	}
	C = av
	D = aw
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	ax = u
t:
	cj = m.G1
	a7 = 0
	if base.B2i32(cj == a7)|base.B2i32(z == a7) != 0 {
		goto u
	}
	a8 = D
v:
	cm = m.G1
	if cm == 0 {
		goto w
	}
	a9 = C
x:
	ba = ax
	P = a9
	p = a8
y:
	co = m.G1
	if co == 0 {
		goto z
	}
	ay = ba
	az = P
A:
	cp = m.G1
	if cp|ay == 0 {
		goto B
	}
	aE = ay
	aF = az
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(z == 1) != 0 {
		goto D
	}
	bm = aF
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	bo = aE
G:
	bp = bo
	E = bm
	aG = B
	aH = s
H:
	cz = m.G1
	if cz == 0 {
		goto I
	}
	br = bp
J:
	bs = br
	R = E
	bt = aG
	bu = aH
K:
	cA = m.G1
	if cA == 0 {
		goto L
	}
	S = bs
	F = bt
	w = bu
M:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(z == 2) != 0 {
		goto N
	}
	bx = S
O:
	cJ = m.G1
	if cJ == 0 {
		goto P
	}
	bA = bx
	T = R
	U = p
	V = F
	W = w
Q:
	cM = m.G1
	if cM == 0 {
		goto R
	}
	aJ = bA
S:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(z == 3) != 0 {
		goto T
	}
U:
	g = aJ
	h = T
	i = U
	j = V
	k = W
a:
	cP = m.G1
	if cP == 0 {
		goto V
	}
c:
	m.StepsLeft = b
	return
f:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 60
	bG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = bH
	H = bV
	I = bI
	x = bJ
	J = bK
	K = bL
	L = bM
	y = bN
	ad = bO
	aK = bP
	aL = bQ
	aM = bS
	aN = bR
	aO = bT
	aP = bU
	goto g
b:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = ac
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ae
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 60
	m.StepsLeft = b
	return
h:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	z = b2
	goto i
j:
	b4 = base.B2i32(H == 0)
	if H == 0 {
		goto c
	}
	aQ = b4
	ae = base.B2i32(I != 130)
	goto k
m:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	af = base.B2i32(aT == I)
	q = aT
	goto n
o:
	if af == 0 {
		goto W
	}
X:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	b8 = base.B2i32(aW != J)
	if aW != J {
		g = b8
		h = q
		i = l
		j = n
		k = o
		goto a
	}
	if x == 0 {
		ar = q
		as = l
		at = n
		au = o
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if t == 0 {
		ar = t
		as = l
		at = n
		au = o
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	b9 = base.B2i32(N <= 0)
	if N <= 0 {
		g = b9
		h = t
		i = l
		j = n
		k = o
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	ag = 0
	aY = t
	aZ = l
	a0 = n
	a1 = o
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < aX {
		goto Z
	}
	am = aY
	an = aZ
	ao = a0
	ap = a1
aa:
	aq = ag + 1
	cc = base.B2i32(N != aq)
	if N != aq {
		ag = aq
		aY = am
		aZ = an
		a0 = ao
		a1 = ap
		goto Y
	}
	g = cc
	h = am
	i = an
	j = ao
	k = ap
	goto a
W:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	aV = base.B2i32(aU == 0)
	if aU == 0 {
		g = aV
		h = q
		i = l
		j = n
		k = o
		goto a
	}
	if ae != 0 {
		g = aV
		h = q
		i = l
		j = n
		k = o
		goto a
	}
	b7 = base.B2i32(q != 128)
	if q != 128 {
		g = b7
		h = q
		i = l
		j = n
		k = o
		goto a
	}
	goto X
d:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	u = cd
	av = ar
	aw = as
	B = at
	s = au
	goto p
Z:
	ah = *(*int32)(unsafe.Add(a, uint32(ag<<4+x)+12))
	ai = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t+4+ai<<2)))
	aj = ah
	A = ca
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ak == O {
		goto ad
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[48]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[48]))))
	cb = base.B2i32(al != a2)
	if al != a2 {
		goto ae
	}
af:
	a3 = 1
	aj = aj + a3
	A = A + a3
	goto ac
ag:
	am = A
	an = al
	ao = ah
	ap = cb
	goto aa
ae:
	a4 = ai + 1
	if aX != a4 {
		ai = a4
		goto ab
	}
	goto ag
ad:
	if O != 0 {
		goto af
	}
	ar = A
	as = O
	at = ah
	au = ak
	goto d
q:
	if u != 0 {
		bA = u
		T = av
		U = aw
		V = B
		W = s
		goto Q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+112))
	C = cg
	D = cf
	goto r
s:
	if D != 0 {
		ba = u
		P = C
		p = D
		goto y
	}
	if C == 0 {
		goto ah
	}
	a6 = u
ai:
	ax = a6
	goto t
ah:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	a5 = ci | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(a5)
	a6 = a5
	goto ai
u:
	m.StepsLeft = b - 1
	ck = Fn2390(m, c)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		X = ax
		Y = C
		Z = D
		aa = B
		ab = s
		ac = 0
		goto b
	}
	a8 = ck
	goto v
w:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+112))
	a9 = cn
	goto x
z:
	if P != 0 {
		goto aj
	}
	bb = c
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+120))
	ay = base.B2i32(bc == 0)
	az = bc
	goto A
aj:
	bb = P
	goto ak
B:
	v = az
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	cq = base.B2i32(bd != f)
	if bd != f {
		bk = cq
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cr = base.B2i32(be != y)
	if be != y {
		bk = cr
		goto e
	}
	cs = base.B2i32(c == 0)
	if c == 0 {
		bs = c
		R = v
		bt = cs
		bu = s
		goto K
	}
	aA = c
	bf = s
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aA)+128))
	bg = base.B2i32(ct != f)
	if bg == 0 {
		goto an
	}
	bj = bg
	aB = bf
ao:
	aC = *(*int32)(unsafe.Add(a, uint32(aA)+164))
	if aC != 0 {
		aA = aC
		bf = aB
		goto am
	}
	bp = aC
	E = v
	aG = bj
	aH = aB
	goto H
ap:
	aE = bk
	aF = aD
	goto C
e:
	aD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aD != 0 {
		v = aD
		goto al
	}
	goto ap
an:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bh != 0 {
		goto aq
	}
	Q = c
ar:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+27)))
	bi = cu | 2
	*(*uint16)(unsafe.Add(a, uint32(Q)+27)) = uint16(bi)
	bj = bi
	aB = Q
	goto ao
aq:
	Q = bh
	goto ar
D:
	m.StepsLeft = b - 1
	cw = Fn3364(m, c, f, K, y)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cx = m.G1
	if cx == bl {
		X = aE
		Y = aF
		Z = p
		aa = B
		ab = s
		ac = bl
		goto b
	}
	bm = cw
	goto E
F:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bn)+68)) = -1
	bo = bn
	goto G
I:
	bq = base.B2i32(E == 0)
	if E == 0 {
		g = bq
		h = E
		i = p
		j = aG
		k = aH
		goto a
	}
	br = bq
	goto J
L:
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if cB != 0 {
		goto as
	}
	bv = 1
at:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bw = cE + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bw
	cF = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = bw
	F = cF
	w = base.B2i32(bv == 0)
	goto M
as:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+33)))
	bv = cD & 32
	goto at
N:
	m.StepsLeft = b - 1
	cH = Fn2968(m, p, 49, L, ad, S, F, -4)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		X = S
		Y = R
		Z = p
		aa = F
		ab = w
		ac = 2
		goto b
	}
	bx = cH
	goto O
P:
	G = *(*int32)(unsafe.Add(a, uint32(p)+108))
	cK = base.B2i32(G <= 0)
	if G <= 0 {
		g = cK
		h = G
		i = p
		j = F
		k = w
		goto a
	}
	by = G * 20
	cL = *(*int32)(unsafe.Add(a, uint32(p)+104))
	bz = by + cL - 18
	*(*uint16)(unsafe.Add(a, uint32(bz))) = uint16(w)
	g = bz
	h = G
	i = p
	j = by
	k = w
	goto a
R:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aI != 0 {
		g = aI
		h = T
		i = U
		j = V
		k = W
		goto a
	}
	aJ = aI
	goto S
T:
	m.StepsLeft = b - 1
	Fn3366(m, c, f, K, L)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		X = aJ
		Y = T
		Z = U
		aa = V
		ab = W
		ac = 3
		goto b
	}
	goto U
V:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bB != 0 {
		f = bB
		aR = g
		aS = h
		l = i
		n = j
		o = k
		goto l
	}
	goto c
	goto c
}
func Fn3350(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, ax, ay, az, aA, aB, q, aC, aD, aE, aF, aG, u, e, aa, ab int32
	var K, aH, aI, aJ, aK, aL, aM, aN, g, aO, L, v, w, aP, x, ac int32
	var ad, y, p, r, z, aQ, aR, A, aS, aT, B, aU, ae, aV, aW, N int32
	var aX, aY, af, aZ, a0, ag, ah, ai, aj, O, a1, a2, C, a3, ak, a4 int32
	var a5, a6, al, am, P, a7, a8, b, D, Q, R, a9, S, an, T, d int32
	var h, ba, E, bb, bc, bd, be, bf, bg, bh, bi, ao, ap, U, bj, bk int32
	var bl, bm, V, bn, bo, F, bp, bq, G, br, bs, bt, W, bu, bv, bw int32
	var bx, by, aq, ar, as, bz, bA, H, bB, bC, bD, bE, at, X, bF, f int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, o, bQ, bR, I, bS, bT int32
	var J, bU, bV, bW, Y, bX, bY, bZ, b0, b1, au, av, aw, b2, b3, Z int32
	var b4, b5, b6, i, j, k, l, n, b7, b8, b9, ca, cb, cc, s, cd int32
	var ce, cf int32
	_, _, _, _, _, _ = aY, aZ, bv, bx, bY, b0
	t = 0
	ax = m.G1
	if ax == 2 {
		goto h
	}
	u = l0
	e = l1
	aa = t
	ab = t
	K = t
i:
	aH = m.G1
	if aH == 2 {
		goto j
	}
	g = t
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	v = aa
	w = ab
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	y = u
	p = v
	r = w
	z = K
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	A = y
q:
	aS = m.G1
	if aS == 0 {
		goto r
	}
	B = A
s:
	aU = m.G1
	ae = 0
	if base.B2i32(aU == ae)|base.B2i32(g == ae) != 0 {
		goto t
	}
	N = B
u:
	aX = m.G1
	if aX == 0 {
		goto v
	}
	ah = N
	ai = r
w:
	aj = ah
	O = ai
x:
	a1 = m.G1
	if a1 == 0 {
		goto y
	}
	C = aj
z:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
B:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	al = O
D:
	am = C
	P = al
E:
	a7 = m.G1
	if a7 == 0 {
		goto F
	}
	b = am
	D = p
	Q = P
	R = z
e:
	a9 = m.G1
	if a9 == 0 {
		goto G
	}
	T = D
	d = Q
	h = R
H:
	ba = m.G1
	if ba == 0 {
		goto I
	}
	E = T
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	U = E
L:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
N:
	bl = m.G1
	if bl == 0 {
		goto O
	}
	V = U
f:
	bn = m.G1
	if bn == 0 {
		goto P
	}
	F = V
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	G = F
S:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 3) != 0 {
		goto T
	}
	W = G
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
	ar = W
W:
	as = ar
X:
	bz = m.G1
	if bz == 0 {
		goto Y
	}
	H = as
Z:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 4) != 0 {
		goto aa
	}
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
	at = H
ad:
	X = at
ae:
	bF = m.G1
	if bF|b == 0 {
		o = X
		goto g
	}
	f = X
d:
	bG = m.G1
	if bG == 0 {
		goto af
	}
ag:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 5) != 0 {
		goto ah
	}
ai:
	bP = m.G1
	if bP == 0 {
		goto b
	}
	o = f
g:
	bQ = m.G1
	if bQ == 0 {
		goto aj
	}
	I = b
ak:
	bS = m.G1
	if bS == 0 {
		goto al
	}
	J = I
am:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 6) != 0 {
		goto an
	}
	Y = J
ao:
	bX = m.G1
	if bX == 0 {
		goto ap
	}
	av = Y
aq:
	aw = av
ar:
	b2 = m.G1
	if b2 == 0 {
		goto as
	}
	Z = aw
at:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 7) != 0 {
		goto au
	}
b:
	b6 = m.G1
	if b6 == 0 {
		goto av
	}
c:
	m.StepsLeft = c
	return
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	u = aC
	e = aG
	aa = aD
	ab = aE
	K = aF
	goto i
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = n
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = l
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	m.StepsLeft = c
	return
j:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	g = aN
	goto k
l:
	L = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if L&17408 == 0 {
		goto c
	}
	v = L
	w = base.B2i32(L&1024 == 0)
	goto m
n:
	if w != 0 {
		b = u
		D = v
		Q = w
		R = K
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	ac = base.B2i32(x&1 == 0)
	if x&1 == 0 {
		b = u
		D = v
		Q = x
		R = ac
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+32))
	y = base.B2i32(ad == 0)
	p = ad
	r = x
	z = ac
	goto o
p:
	if y != 0 {
		am = y
		P = r
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, _consts[32]))
	A = base.B2i32(aR == 0)
	goto q
r:
	if A != 0 {
		aj = A
		O = r
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, _consts[33]))
	B = aT
	goto s
t:
	m.StepsLeft = c - 1
	aV = m.T0[B].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		i = B
		j = p
		k = r
		l = z
		n = 0
		goto a
	}
	N = aV
	goto u
v:
	aY = 20090600
	af = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = af - N
	aZ = 20090636
	a0 = *(*int32)(unsafe.Add(a, _consts[35]))
	ag = a0 - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = ag
	ah = ag
	ai = af
	goto w
y:
	a2 = *(*int32)(unsafe.Add(a, _consts[36]))
	C = a2
	goto z
A:
	m.StepsLeft = c - 1
	m.T0[C].(func(*base.Module, int32))(m, p)
	a = m.M
	c = m.StepsLeft
	ak = 1
	a4 = m.G1
	if a4 == ak {
		i = C
		j = p
		k = O
		l = z
		n = ak
		goto a
	}
	goto B
C:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	al = a6
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	a8 = P & 254
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(a8)
	m.StepsLeft = c
	return
G:
	if D&16384 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if S == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(S)+16))
	T = S
	d = an
	h = base.B2i32(an == 0)
	goto H
I:
	if h != 0 {
		X = T
		goto ae
	}
	E = base.B2i32(b == 0)
	goto J
K:
	if E != 0 {
		V = E
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(bc) <= uint32(d) {
		goto aw
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bd) <= uint32(d) {
		goto ax
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(bg)) {
		bh = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = bh
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		bi = *(*int32)(unsafe.Add(a, uint32(e)+32))
		f = bi
		goto d
	}
aw:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+552))
	ap = base.B2i32(ao == 0)
	if ao == 0 {
		V = ap
		goto f
	}
	U = ap
	goto L
ax:
	be = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	bf = *(*int32)(unsafe.Add(a, uint32(e)+32))
	f = bf
	goto d
M:
	m.StepsLeft = c - 1
	Fn2165(m, b, d)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		i = b
		j = U
		k = d
		l = h
		n = 2
		goto a
	}
	goto N
O:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+32))
	f = bm
	goto d
P:
	bo = *(*int32)(unsafe.Add(a, _consts[32]))
	F = base.B2i32(bo == 0)
	goto Q
R:
	if F != 0 {
		as = F
		goto X
	}
	bq = *(*int32)(unsafe.Add(a, _consts[33]))
	G = bq
	goto S
T:
	m.StepsLeft = c - 1
	bs = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		i = b
		j = G
		k = d
		l = h
		n = 3
		goto a
	}
	W = bs
	goto U
V:
	bv = 20090600
	bw = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = bw - W
	bx = 20090636
	by = *(*int32)(unsafe.Add(a, _consts[35]))
	aq = by - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = aq
	ar = aq
	goto W
Y:
	bA = *(*int32)(unsafe.Add(a, _consts[36]))
	H = bA
	goto Z
aa:
	m.StepsLeft = c - 1
	m.T0[H].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		i = b
		j = H
		k = d
		l = h
		n = 4
		goto a
	}
	goto ab
ac:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+32))
	at = bE
	goto ad
af:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(bH) <= uint32(f) {
		goto ay
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bI) <= uint32(f) {
		goto az
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(f) < uint32(bK)) {
		bL = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = bL
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
		goto b
	}
ay:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if bM == 0 {
		o = f
		goto g
	}
	goto ag
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f
	goto b
ah:
	m.StepsLeft = c - 1
	Fn2165(m, b, f)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		i = b
		j = f
		k = d
		l = h
		n = 5
		goto a
	}
	goto ai
aj:
	if o == 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, _consts[32]))
	I = base.B2i32(bR == 0)
	goto ak
al:
	if I != 0 {
		aw = I
		goto ar
	}
	bT = *(*int32)(unsafe.Add(a, _consts[33]))
	J = bT
	goto am
an:
	m.StepsLeft = c - 1
	bV = m.T0[J].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		i = J
		j = o
		k = d
		l = h
		n = 6
		goto a
	}
	Y = bV
	goto ao
ap:
	bY = 20090600
	bZ = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = bZ - Y
	b0 = 20090636
	b1 = *(*int32)(unsafe.Add(a, _consts[35]))
	au = b1 - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = au
	av = au
	goto aq
as:
	b3 = *(*int32)(unsafe.Add(a, _consts[36]))
	Z = b3
	goto at
au:
	m.StepsLeft = c - 1
	m.T0[Z].(func(*base.Module, int32))(m, o)
	a = m.M
	c = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		i = Z
		j = o
		k = d
		l = h
		n = 7
		goto a
	}
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	goto c
}
func Fn3647(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var v, aM, aN, aO, aP, aQ, p, aR, aS, aT, aU, aV, aW, R, q, aa int32
	var ab, ac, C, aX, aY, aZ, a0, a1, a2, a3, i, a4, a5, ad, S, ae int32
	var a6, a7, e, w, b, f, a8, af, a9, ag, ba, bb, D, bc, ah, T int32
	var bd, ai, aj, ak, al, be, am, bf, E, c, bg, bh, an, bi, ao, bj int32
	var bk, bl, x, bm, bn, bo, bp, bq, U, br, ap, aq, ar, F, bs, as int32
	var bt, V, at, au, av, bu, bv, aw, G, y, bw, bx, by, H, bz, bA int32
	var ax, I, z, bB, bC, bD, J, bE, bF, ay, K, L, bG, bH, bI, A int32
	var bJ, az, aA, bK, aB, N, O, bL, bM, bN, aC, g, r, s, bO, bP int32
	var W, bQ, bR, bS, aD, X, bT, bU, bV, aE, Y, bW, j, k, l, n int32
	var bX, bY, bZ, b0, b1, b2, t, b3, b4, b5 int32
	var b6, aF, b7, h, aG, P, aH, Q, aI, B, aJ, Z, u, aK, aL, o int64
	v = 0
	aM = m.G1
	if aM == 2 {
		goto d
	}
	R = l0
	q = l1
	aa = v
	ab = v
	ac = v
	aF = 0
	C = v
e:
	aX = m.G1
	if aX == 2 {
		goto f
	}
	i = v
g:
	a4 = m.G1
	if a4 == 0 {
		goto h
	}
	e = R
	w = aa
	b = ab
	f = ac
	h = aF
i:
	a8 = m.G1
	if w != 0 {
		goto j
	}
	af = 1
k:
	if af != 0 {
		goto l
	}
	ak = w
	al = C
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	E = ak
	c = al
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
q:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
s:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	x = E
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
w:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	U = x
y:
	br = m.G1
	if br != 0 {
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ap != 0 {
		goto A
	}
	aq = U
B:
	ar = aq
C:
	F = ar
D:
	bs = m.G1
	if bs == 0 {
		goto E
	}
	at = f
F:
	au = F
	av = at
G:
	bu = m.G1
	if bu == 0 {
		goto H
	}
	G = au
	y = av
	P = h
I:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	H = G
K:
	bz = m.G1
	if bz == 0 {
		goto L
	}
	I = H
	z = y
	Q = P
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
	J = I
O:
	bE = m.G1
	if bE == 0 {
		goto P
	}
	K = J
	L = z
	B = Q
Q:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
	A = K
S:
	bJ = m.G1
	if bJ == 0 {
		goto T
	}
	N = A
	O = L
	Z = B
U:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(i == 6) != 0 {
		goto V
	}
	aC = N
W:
	g = aC
	r = O
	u = Z
	s = c
b:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	W = r
Y:
	bQ = m.G1
	if bQ == 0 {
		goto Z
	}
	X = W
	aL = u
aa:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 7) != 0 {
		goto ab
	}
	aE = g
ac:
	Y = aE
c:
	bW = m.G1
	if bW == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 32
	aQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b6 = *(*int64)(unsafe.Add(a, uint32(p)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = aR
	q = aW
	aa = aS
	ab = aT
	ac = aU
	aF = b6
	C = aV
	goto e
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = n
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = l
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 32
	m.StepsLeft = d
	return 0
f:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	i = a3
	goto g
h:
	a5 = m.G0
	ad = a5 - 160
	m.G0 = ad
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(S)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	b7 = *(*int64)(unsafe.Add(a, uint32(a6)+40))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	e = ae
	w = base.B2i32(a7 == 0)
	b = ad
	f = S
	h = b7
	goto i
j:
	af = a8
	goto k
l:
	a9 = m.G1
	ag = 0
	if base.B2i32(a9 == ag)|base.B2i32(i == ag) != 0 {
		goto ae
	}
	D = w
af:
	bc = m.G1
	if bc == 0 {
		goto ag
	}
	aj = C
ah:
	ak = D
	al = aj
	goto m
ae:
	m.StepsLeft = d - 1
	ba = Fn3631(m, f)
	a = m.M
	d = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		j = w
		k = f
		o = h
		l = C
		n = 0
		goto a
	}
	D = ba
	goto af
ag:
	ah = 0
	T = base.B2i32(D == ah)
	if T != ah {
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
		aj = T
		goto ah
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(ai)+40)) = h
	g = D
	r = ai
	u = h
	s = T
	goto b
n:
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(am)+52))
	E = base.B2i32(bf == 0)
	c = am
	goto o
p:
	if E != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(an)+40)) = h
	au = an
	av = f
	goto G
r:
	m.StepsLeft = d - 1
	Fn3619(m, c)
	a = m.M
	d = m.StepsLeft
	ao = 1
	bj = m.G1
	if bj == ao {
		j = E
		k = f
		o = h
		l = c
		n = ao
		goto a
	}
	goto s
t:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	x = bl
	goto u
v:
	if x != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
		goto w
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	F = bn
	goto D
x:
	m.StepsLeft = d - 1
	bp = Fn2412(m, x)
	a = m.M
	d = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		j = x
		k = f
		o = h
		l = c
		n = 2
		goto a
	}
	U = bp
	goto y
z:
	ar = U
	goto C
A:
	aq = ap
	goto B
E:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = as
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(V)+40)) = h
	if F != 0 {
		g = F
		r = V
		u = h
		s = c
		goto b
	}
	at = V
	goto F
H:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aw = 16910720
	*(*int32)(unsafe.Add(a, uint32(b+144))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	G = b + 128
	y = bv
	P = aG
	goto I
J:
	m.StepsLeft = d - 1
	bx = Fn3587(m, y, 0, 16943875, G)
	a = m.M
	d = m.StepsLeft
	by = m.G1
	if by == 1 {
		j = G
		k = y
		o = P
		l = c
		n = 3
		goto a
	}
	H = bx
	goto K
L:
	if H != 0 {
		g = H
		r = y
		u = P
		s = c
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ax = 16782821
	*(*int32)(unsafe.Add(a, uint32(b+112))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	I = b + 96
	z = bA
	Q = aH
	goto M
N:
	m.StepsLeft = d - 1
	bC = Fn3587(m, z, 0, 16943875, I)
	a = m.M
	d = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		j = I
		k = z
		o = Q
		l = c
		n = 4
		goto a
	}
	J = bC
	goto O
P:
	if J != 0 {
		g = J
		r = z
		u = Q
		s = c
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ay = 16863053
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	K = b - -64
	L = bF
	B = aI
	goto Q
R:
	m.StepsLeft = d - 1
	bH = Fn3587(m, L, 0, 16943875, K)
	a = m.M
	d = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		j = K
		k = L
		o = B
		l = c
		n = 5
		goto a
	}
	A = bH
	goto S
T:
	az = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aA = base.B2i32(az == 0)
	if az == 0 {
		g = A
		r = aA
		u = B
		s = c
		goto b
	}
	if A != 0 {
		g = A
		r = aA
		u = B
		s = c
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aB = 16864636
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	N = b + 32
	O = bK
	Z = aJ
	goto U
V:
	m.StepsLeft = d - 1
	bM = Fn3587(m, O, 0, 16943875, N)
	a = m.M
	d = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		j = N
		k = O
		o = Z
		l = c
		n = 6
		goto a
	}
	aC = bM
	goto W
X:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	W = base.B2i32(bP == 0)
	goto Y
Z:
	if W == 0 {
		goto ai
	}
aj:
	if g != 0 {
		Y = g
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aD = 16790003
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	X = bS
	aL = aK
	goto aa
ai:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if bR == 0 {
		Y = g
		goto c
	}
	goto aj
ab:
	m.StepsLeft = d - 1
	bU = Fn3587(m, X, 0, 16943875, b)
	a = m.M
	d = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		j = g
		k = X
		o = aL
		l = s
		n = 7
		goto a
	}
	aE = bU
	goto ac
ad:
	m.G0 = b + 160
	m.StepsLeft = d
	return Y
}
func Fn3654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aq, ar, as, at, au, h, av, aw, ax, ay, az, aA, aB, aC, d int32
	var f, e, i, aa, y, j, u, aD, aE, aF, aG, aH, aI, aJ, g, aK int32
	var aL, z, aM, ab, aN, ac, aO, aP, E, aQ, aR, U, aS, aT, F, aU int32
	var aV, G, aW, aX, ad, aY, A, aZ, a0, a1, H, a2, a3, a4, v, a5 int32
	var a6, I, a7, a8, a9, V, ba, bb, bc, W, bd, be, bf, w, ae, af int32
	var ag, J, bg, bh, K, bi, bj, bk, L, bl, c, N, O, bm, bn, X int32
	var bo, ah, bp, P, Q, B, C, bq, br, bs, D, bt, bu, R, bv, bw int32
	var S, bx, by, bz, Y, bA, bB, bC, bD, bE, ai, aj, ak, al, bF, bG int32
	var Z, bH, bI, bJ, k, l, n, o, p, q, r, s, bK, bL, bM, bN int32
	var bO, bP, t, bQ, bR, bS int32
	var am, an, ao, ap, T, bT, bU, bV int64
	_, _, _, _ = bb, be, bB, bD
	x = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	d = l0
	f = l1
	e = l2
	i = l3
	aa = x
	y = x
	j = x
	u = x
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	g = x
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	z = aa
j:
	aM = m.G1
	if z != 0 {
		goto k
	}
	ab = 1
l:
	if ab == 0 {
		U = z
		goto d
	}
	aN = m.G1
	ac = 0
	if base.B2i32(aN == ac)|base.B2i32(g == ac) != 0 {
		goto m
	}
	E = z
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	U = E
d:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	F = U
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	G = F
s:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	A = G
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	H = y
w:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	v = A
y:
	a5 = m.G1
	if a5 == 0 {
		goto z
	}
	I = H
A:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
	V = I
C:
	ba = m.G1
	if ba == 0 {
		goto D
	}
	ag = v
	J = V
E:
	bg = m.G1
	if bg == 0 {
		goto F
	}
	K = ag
G:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
	L = K
I:
	bl = m.G1
	if bl == 0 {
		goto J
	}
	c = L
	N = J
	O = j
b:
	bm = m.G1
	if bm == 0 {
		goto K
	}
	P = d
	Q = N
	B = O
	C = u
L:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
	D = P
N:
	bt = m.G1
	if bt == 0 {
		goto O
	}
	R = f
P:
	bv = m.G1
	if bv == 0 {
		goto Q
	}
	S = R
R:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 6) != 0 {
		goto S
	}
	Y = e
T:
	bA = m.G1
	if bA == 0 {
		goto U
	}
	aj = S
V:
	ak = aj
	al = Y
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	Z = ak
Y:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 7) != 0 {
		goto Z
	}
aa:
	bJ = m.G1
	if bJ == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 32
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	az = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = av
	f = aC
	e = aw
	i = ax
	aa = ay
	y = az
	j = aA
	u = aB
	goto f
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = s
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = r
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 32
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
	g = aJ
	goto h
i:
	aL = *(*int32)(unsafe.Add(a, _consts[26]))
	z = aL
	goto j
k:
	ab = aM
	goto l
m:
	m.StepsLeft = b - 1
	aO = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		k = d
		l = f
		n = e
		o = z
		p = y
		q = j
		r = u
		s = 0
		goto a
	}
	E = aO
	goto n
o:
	aR = base.B2i32(E == 0)
	if E == 0 {
		U = aR
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b
	return 7
p:
	aT = *(*int32)(unsafe.Add(a, _consts[32]))
	F = base.B2i32(aT == 0)
	goto q
r:
	if F != 0 {
		ag = F
		J = y
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, _consts[39]))
	G = aV
	goto s
t:
	m.StepsLeft = b - 1
	aX = m.T0[G].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aY = m.G1
	if aY == ad {
		k = d
		l = f
		n = e
		o = G
		p = y
		q = j
		r = u
		s = ad
		goto a
	}
	A = aX
	goto u
v:
	a0 = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(a0) <= 35 {
		goto ac
	}
ad:
	am = *(*int64)(unsafe.Add(a, _consts[41]))
	if am <= 0 {
		goto c
	}
	an = base.I64_extend_i32_s(A)
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[34])))
	if am-an <= ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
c:
	a1 = *(*int32)(unsafe.Add(a, _consts[43]))
	H = a1
	goto w
ac:
	*(*int32)(unsafe.Add(a, _consts[40])) = 36
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[42])) = 1
	ap = *(*int64)(unsafe.Add(a, _consts[44]))
	if ap == 0 {
		goto c
	}
	if ao < ap-an {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b
	return 7
x:
	m.StepsLeft = b - 1
	a3 = m.T0[H].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		k = d
		l = f
		n = e
		o = A
		p = H
		q = j
		r = u
		s = 2
		goto a
	}
	v = a3
	goto y
z:
	if v != 0 {
		a6 = *(*int32)(unsafe.Add(a, _consts[33]))
		I = a6
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b
	return 7
B:
	m.StepsLeft = b - 1
	a8 = m.T0[I].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		k = d
		l = f
		n = e
		o = v
		p = I
		q = j
		r = u
		s = 3
		goto a
	}
	V = a8
	goto C
D:
	bb = 20090600
	bc = *(*int32)(unsafe.Add(a, _consts[34]))
	W = bc + V
	*(*int32)(unsafe.Add(a, _consts[34])) = W
	bd = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(bd) < uint32(W) {
		goto af
	}
ag:
	be = 20090636
	bf = *(*int32)(unsafe.Add(a, _consts[35]))
	w = bf + 1
	*(*int32)(unsafe.Add(a, _consts[35])) = w
	ae = *(*int32)(unsafe.Add(a, _consts[46]))
	af = base.B2i32(uint32(w) <= uint32(ae))
	if uint32(w) <= uint32(ae) {
		c = v
		N = w
		O = af
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = w
	c = v
	N = w
	O = af
	goto b
af:
	*(*int32)(unsafe.Add(a, _consts[45])) = W
	goto ag
F:
	bh = *(*int32)(unsafe.Add(a, _consts[43]))
	K = bh
	goto G
H:
	m.StepsLeft = b - 1
	bj = m.T0[K].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		k = d
		l = f
		n = e
		o = K
		p = J
		q = j
		r = u
		s = 4
		goto a
	}
	L = bj
	goto I
J:
	if L != 0 {
		c = L
		N = J
		O = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b
	return 7
K:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	bn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bn
	bT = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bV
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X != 0 {
		goto ah
	}
	ah = 12
ai:
	bp = *(*int32)(unsafe.Add(a, uint32(ah+d)))
	P = bp
	Q = X
	B = bo
	C = c + 32
	goto L
ah:
	ah = 28
	goto ai
M:
	m.StepsLeft = b - 1
	br = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, B, f, e, C)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		k = P
		l = f
		n = e
		o = c
		p = Q
		q = B
		r = C
		s = 5
		goto a
	}
	D = br
	goto N
O:
	if D != 0 {
		bu = *(*int32)(unsafe.Add(a, _consts[32]))
		R = base.B2i32(bu == 0)
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	m.StepsLeft = b
	return 0
Q:
	if R != 0 {
		ak = R
		al = e
		goto W
	}
	bw = *(*int32)(unsafe.Add(a, _consts[33]))
	S = bw
	goto R
S:
	m.StepsLeft = b - 1
	by = m.T0[S].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		k = D
		l = S
		n = e
		o = c
		p = Q
		q = B
		r = C
		s = 6
		goto a
	}
	Y = by
	goto T
U:
	bB = 20090600
	bC = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = bC - Y
	bD = 20090636
	bE = *(*int32)(unsafe.Add(a, _consts[35]))
	ai = bE - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = ai
	aj = ai
	goto V
X:
	bG = *(*int32)(unsafe.Add(a, _consts[36]))
	Z = bG
	goto Y
Z:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		k = D
		l = Z
		n = al
		o = c
		p = Q
		q = B
		r = C
		s = 7
		goto a
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b
	return D
}
func Fn3700(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, a9, ba, bb, bc, bd, f, be, bf, bg, bh, bi, bj, bk, bl, j int32
	var b, al, am, an, C, ao, H, bm, bn, bo, bp, bq, br, bs, n, bt int32
	var bu, ap, bv, aq, q, I, o, k, bw, bx, J, by, bz, K, bA, ar int32
	var bB, bC, W, bD, bE, as, bF, bG, at, au, av, aw, X, bH, bI, L int32
	var bJ, ax, bK, ay, az, bL, aA, aB, aC, D, r, E, s, bM, bN, aD int32
	var bO, Y, bP, bQ, bR, d, bS, Z, bT, N, bU, aE, bV, aF, bW, aG int32
	var aa, aH, aI, aJ, ab, F, t, O, bX, bY, bZ, b0, P, b1, b2, Q int32
	var b3, b4, b5, ac, b6, b7, b8, b9, ca, aK, aL, aM, aN, cb, cc, ad int32
	var cd, ce, aO, cf, aP, cg, ae, af, ch, R, ci, e, aQ, ag, aR, aS int32
	var aT, g, ah, aU, aV, aW, ai, aX, G, aY, S, aZ, aj, a0, a1, ak int32
	var T, a2, a3, a4, a5, a6, a7, cj, a8, h, ck, U, cl, cm, u, v int32
	var w, x, y, z, A, cn, co, cp, cq, cr, cs, i, ct, cu, cv int32
	var cw, V, cx, p, B int64
	_, _, _, _ = bE, bF, b7, b9
	l = 0
	a9 = m.G1
	if a9 == 2 {
		goto e
	}
	j = l0
	b = l1
	al = l
	am = l
	an = l
	C = l
	ao = l
	V = 0
	H = l
f:
	bm = m.G1
	if bm == 2 {
		goto g
	}
	n = l
h:
	bt = m.G1
	if bt == 0 {
		goto i
	}
	q = al
	I = am
	o = an
	k = ao
j:
	bw = m.G1
	if bw == 0 {
		goto k
	}
	J = I
l:
	by = m.G1
	if by == 0 {
		goto m
	}
	K = J
n:
	bA = m.G1
	ar = 0
	if base.B2i32(bA == ar)|base.B2i32(n == ar) != 0 {
		goto o
	}
	W = K
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	au = W
	av = C
r:
	aw = au
	X = av
s:
	bH = m.G1
	if bH == 0 {
		goto t
	}
	L = aw
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
w:
	ay = L
	az = X
x:
	bL = m.G1
	if bL == 0 {
		goto y
	}
	D = q
	r = ay
	E = az
	s = H
z:
	bM = m.G1
	if bM == 0 {
		goto A
	}
	Y = D
	p = V
B:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
	d = Y
D:
	bS = m.G1
	if bS != 0 {
		goto E
	}
	Z = base.B2i32(d == 0)
F:
	bT = m.G1
	if bT == 0 {
		goto G
	}
	ab = j
	F = r
	t = Z
	O = E
H:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(n == 3) != 0 {
		goto I
	}
J:
	bZ = m.G1
	if bZ == 0 {
		goto K
	}
	P = ab
L:
	b1 = m.G1
	if b1 == 0 {
		goto M
	}
	Q = P
N:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(n == 4) != 0 {
		goto O
	}
	ac = t
P:
	b6 = m.G1
	if b6 == 0 {
		goto Q
	}
	aL = Q
R:
	aM = aL
	aN = ac
S:
	cb = m.G1
	if cb == 0 {
		goto T
	}
	ad = aM
U:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(n == 5) != 0 {
		goto V
	}
W:
	aO = F
X:
	cf = m.G1
	if cf == 0 {
		goto Y
	}
	aP = aO
Z:
	cg = m.G1
	if cg == 0 {
		goto aa
	}
ab:
	ae = d
	af = aP
ac:
	ch = m.G1
	if ch == 0 {
		goto ad
	}
ae:
	cl = m.G1
	if cl == 0 {
		goto af
	}
c:
	cm = m.G1
	if cm == 0 {
		goto ag
	}
ah:
	m.StepsLeft = c
	return
e:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 40
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cw = *(*int64)(unsafe.Add(a, uint32(f)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = be
	b = bl
	al = bf
	am = bg
	an = bh
	C = bi
	ao = bj
	V = cw
	H = bk
	goto f
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = A
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = z
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 40
	m.StepsLeft = c
	return
g:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	n = bs
	goto h
i:
	bu = m.G0
	ap = bu - 32
	m.G0 = ap
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = aq
	I = base.B2i32(aq == 0)
	o = bv
	k = ap
	goto j
k:
	if I != 0 {
		ay = I
		az = C
		goto x
	}
	bx = *(*int32)(unsafe.Add(a, _consts[32]))
	J = base.B2i32(bx == 0)
	goto l
m:
	if J != 0 {
		aw = J
		X = C
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, _consts[33]))
	K = bz
	goto n
o:
	m.StepsLeft = c - 1
	bB = m.T0[K].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		u = j
		v = q
		w = K
		x = o
		y = C
		B = V
		z = H
		A = 0
		goto b
	}
	W = bB
	goto p
q:
	bE = 20090600
	as = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = as - W
	bF = 20090636
	bG = *(*int32)(unsafe.Add(a, _consts[35]))
	at = bG - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = at
	au = at
	av = as
	goto r
t:
	bI = *(*int32)(unsafe.Add(a, _consts[36]))
	L = bI
	goto u
v:
	m.StepsLeft = c - 1
	m.T0[L].(func(*base.Module, int32))(m, q)
	a = m.M
	c = m.StepsLeft
	ax = 1
	bK = m.G1
	if bK == ax {
		u = j
		v = q
		w = L
		x = o
		y = X
		B = V
		z = H
		A = ax
		goto b
	}
	goto w
y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = aA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = aC
	r = aA
	E = aB
	s = base.B2i32(aC == 0)
	goto z
A:
	if s == 0 {
		goto ai
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bO = base.B2i32(aD <= r)
	if aD <= r {
		goto ae
	}
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	Y = bO
	p = base.I64_extend_i32_s(E) + cx<<37
	goto B
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	bN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ae = D
	af = bN
	goto ac
C:
	m.StepsLeft = c - 1
	bQ = Fn3709(m, j, p)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		u = j
		v = Y
		w = r
		x = o
		y = E
		B = p
		z = s
		A = 2
		goto b
	}
	d = bQ
	goto D
E:
	Z = o
	goto F
G:
	if Z != 0 {
		aO = r
		goto X
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N <= 3 {
		goto aj
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	aF = bV << 8
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+3)))
	aG = aF | bW
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aG
	aa = aG
	aH = aF
ak:
	if base.B2i32(4 <= aa)&base.B2i32(aa <= N) != 0 {
		aP = N
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 267
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(k))) = p
	ab = aJ
	F = N
	t = aI
	O = aH
	goto H
aj:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = bU
	aH = E
	goto ak
I:
	m.StepsLeft = c - 1
	Fn3637(m, t, 16982746, k)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		u = ab
		v = d
		w = F
		x = t
		y = O
		B = p
		z = s
		A = 3
		goto b
	}
	goto J
K:
	b0 = *(*int32)(unsafe.Add(a, _consts[32]))
	P = base.B2i32(b0 == 0)
	goto L
M:
	if P != 0 {
		aM = P
		aN = t
		goto S
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[33]))
	Q = b2
	goto N
O:
	m.StepsLeft = c - 1
	b4 = m.T0[Q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		u = Q
		v = d
		w = F
		x = t
		y = O
		B = p
		z = s
		A = 4
		goto b
	}
	ac = b4
	goto P
Q:
	b7 = 20090600
	b8 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = b8 - ac
	b9 = 20090636
	ca = *(*int32)(unsafe.Add(a, _consts[35]))
	aK = ca - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = aK
	aL = aK
	goto R
T:
	cc = *(*int32)(unsafe.Add(a, _consts[36]))
	ad = cc
	goto U
V:
	m.StepsLeft = c - 1
	m.T0[ad].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		u = ad
		v = d
		w = F
		x = aN
		y = O
		B = p
		z = s
		A = 5
		goto b
	}
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto c
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	goto ab
ad:
	R = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	if af <= R {
		goto al
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	e = R + ci
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ag = aQ & 255
	if 0 <= aQ {
		goto am
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	aS = aR & 255
	if 0 <= aR {
		goto an
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= aT {
		goto ao
	}
	g = k + 24
	ah = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= ah {
		goto ap
	}
	aU = 255
	aV = ah & aU
	aW = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	ai = aW & aU
	if 0 <= aW {
		goto aq
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	G = (aX&127 | aV<<14) & 2080895
	if 0 <= aX {
		goto ar
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	S = (ai<<14 | aY&127) & 2080895
	if 0 <= aY {
		goto as
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aj = aZ | G<<14
	a0 = base.I32_extend8_s(aZ)
	if 0 <= a0 {
		goto at
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	ak = a1&255 | S<<14
	T = S | G<<7
	if 0 <= a1 {
		goto au
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	a3 = a2&255 | aj<<14
	if 0 <= a2 {
		goto av
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	a6 = a5&255 | ak<<14
	a7 = a3 & 2080895
	if 0 <= a5 {
		goto aw
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	a8 = 15
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(a6<<8&532709120|(cj|a7<<(uint(a8)%32))) | base.I64_extend_i32_u(int32(uint32(a0)>>3)&a8|T<<4)<<32
	h = 9
a:
	ck = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck & 2147483647
	U = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + R
	goto c
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af + 1
	goto c
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	U = 1
	goto d
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS | ag<<7&16256
	U = 2
	goto d
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT | (aS<<7&16256 | ag<<14&2080768)
	U = 3
	goto d
ap:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ah) & 255
	h = 1
	goto a
aq:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aV<<7&16256 | ai)
	h = 2
	goto a
ar:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(G | ai<<7&16256)
	h = 3
	goto a
as:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(S | G<<7)
	h = 4
	goto a
at:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aj|S<<7) | base.I64_extend_i32_u(int32(uint32(G)>>18))<<32
	h = 5
	goto a
au:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ak|aj<<7&266354560) | base.I64_extend_i32_u(int32(uint32(T)>>18))<<32
	h = 6
	goto a
av:
	a4 = 7
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(a3&-266354561|ak<<(uint(a4)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(T)>>11))<<32
	h = a4
	goto a
aw:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(a6&-266354561|a7<<7) | base.I64_extend_i32_u(int32(uint32(T)>>4))<<32
	h = 8
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto c
ag:
	m.G0 = k + 32
	goto ah
}
func Fn3749(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, br, bs, bt, bu, bv, e, bw, bx, by, bz, bA, bB, bC, bD, c int32
	var n, ar, as, at, D, au, av, bE, bF, bG, bH, bI, bJ, bK, E, bL int32
	var bM, aw, bN, ax, ay, F, G, w, o, x, bO, az, bP, bQ, bR, p int32
	var H, y, bS, aA, aB, I, J, aC, bT, bU, aD, bV, bW, z, r, bX int32
	var aE, bY, aF, bZ, b0, K, b1, aG, S, b2, b3, aH, b4, s, b5, aI int32
	var aJ, aK, T, b6, aL, aM, aN, aO, aP, b7, U, V, aQ, t, k, q int32
	var u, W, v, aR, L, aS, aT, A, b8, aU, N, d, X, b9, Y, ca int32
	var cb, cc, aV, aW, Z, f, aX, aY, aZ, h, aa, a0, a1, a2, ab, a3 int32
	var B, a4, O, a5, ac, a6, a7, ad, P, a8, a9, ba, bb, bc, bd, cd int32
	var be, i, ce, bf, cf, Q, ae, af, cg, ag, bg, bh, bi, ch, ci, ah int32
	var ai, cj, ck, cl, cm, aj, ak, al, am, an, cn, co, cp, cq, cr, cs int32
	var g, ct, cu, cv int32
	var bj, cw, cx, bk, bl, cy, bm, bn, cz, C, ao, R, l, bo, bp, cA int64
	var cB, ap, bq, cC, aq int64
	j = 0
	bj = 0
	br = m.G1
	if br == 2 {
		goto g
	}
	c = l0
	n = l1
	ar = j
	as = j
	at = j
	D = j
	au = j
	bk = bj
	av = j
	bl = bj
h:
	bE = m.G1
	if bE == 2 {
		goto i
	}
	E = j
j:
	bL = m.G1
	if bL == 0 {
		goto k
	}
	F = ar
	G = as
	w = at
	o = au
	C = bk
	x = av
	ao = bl
l:
	bO = m.G1
	if bO == 0 {
		goto m
	}
	p = n
	H = F
	y = G
n:
	bS = m.G1
	if bS == 0 {
		goto o
	}
	I = H
	J = D
	aC = j
p:
	bT = m.G1
	if bT == 0 {
		goto q
	}
	z = I
	r = J
	l = C
r:
	bX = m.G1
	if z != 0 {
		goto s
	}
	aE = 1
t:
	if aE != 0 {
		goto u
	}
	S = z
v:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(E == 1) != 0 {
		goto w
	}
	s = r
x:
	b5 = m.G1
	if b5 == 0 {
		goto y
	}
	aJ = S
z:
	aK = aJ
	T = s
	bo = l
A:
	b6 = m.G1
	if b6 == 0 {
		goto B
	}
	aM = p
C:
	aN = aM
	aO = aK
	aP = T
	bp = bo
D:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	Q = aN
	ae = aO
	af = aP
	ap = bp
e:
	cg = m.G1
	if cg == 0 {
		goto F
	}
	ag = Q
	bg = ae
	bh = y
	bi = af
	bq = ap
G:
	ch = m.G1
	if ch == 0 {
		goto H
	}
	ah = bg
	ai = bh
I:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(E == 2) != 0 {
		goto J
	}
K:
	cl = m.G1
	if cl == 0 {
		goto L
	}
b:
	cm = m.G1
	if cm == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
g:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 48
	bv = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cw = *(*int64)(unsafe.Add(a, uint32(e)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cx = *(*int64)(unsafe.Add(a, uint32(e)+40))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bw
	n = bD
	ar = bx
	as = by
	at = bz
	D = bA
	au = bB
	bk = cw
	av = bC
	bl = cx
	goto h
d:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = an
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = x
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ao
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 48
	m.StepsLeft = b
	return
i:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	E = bK
	goto j
k:
	bM = m.G0
	aw = bM - 16
	m.G0 = aw
	cy = *(*int64)(unsafe.Add(a, uint32(n)+88))
	*(*int64)(unsafe.Add(a, uint32(c))) = cy
	bN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bm = *(*int64)(unsafe.Add(a, uint32(n)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+96))
	bn = bm + base.I64_extend_i32_s(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cz = int64(*(*int32)(unsafe.Add(a, uint32(ay)+8)))
	F = base.B2i32(cz < bn)
	G = ay
	w = ax
	o = bN
	C = bn
	x = aw
	ao = bm
	goto l
m:
	if F != 0 {
		ag = n
		bg = F
		bh = G
		bi = D
		bq = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(az)+44))
	if bP != 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	p = az
	H = base.B2i32(bR < 2)
	y = bQ
	goto n
o:
	if H != 0 {
		aN = p
		aO = H
		aP = D
		bp = C
		goto D
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aB = w + 8
	I = base.B2i32(uint32(aA) < uint32(aB))
	J = aA
	aC = aB
	goto p
q:
	if I == 0 {
		goto O
	}
	if J != 0 {
		goto P
	}
	aD = 64
Q:
	R = base.I64_extend_i32_s(aD)
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(R) < uint64(base.I64_extend_i32_u(aC)) {
		R = R << 1
		goto R
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bW = *(*int32)(unsafe.Add(a, _consts[26]))
	z = bW
	r = bV
	l = R
	goto r
O:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = I
	T = bU
	bo = C
	goto A
P:
	aD = J
	goto Q
s:
	aE = bX
	goto t
u:
	bY = m.G1
	aF = 0
	if base.B2i32(bY == aF)|base.B2i32(E == aF) != 0 {
		goto S
	}
	K = z
T:
	b1 = m.G1
	if K != 0 {
		goto U
	}
	aG = 1
V:
	if aG == 0 {
		Q = p
		ae = K
		af = r
		ap = l
		goto e
	}
	S = K
	goto v
S:
	m.StepsLeft = b - 1
	bZ = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		aj = p
		ak = z
		al = y
		am = r
		aq = l
		an = 0
		goto d
	}
	K = bZ
	goto T
U:
	aG = b1
	goto V
w:
	m.StepsLeft = b - 1
	b3 = Fn2177(m, r, l)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b4 = m.G1
	if b4 == aH {
		aj = p
		ak = S
		al = y
		am = r
		aq = l
		an = aH
		goto d
	}
	s = b3
	goto x
y:
	aI = base.B2i32(s == 0)
	if s == 0 {
		Q = p
		ae = aI
		af = s
		ap = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	*(*uint32)(unsafe.Add(a, uint32(c)+40)) = uint32(l)
	aJ = aI
	goto z
B:
	aL = w + T
	*(*int64)(unsafe.Add(a, uint32(aL))) = 0
	aM = aL
	goto C
E:
	U = y + base.I32_wrap_i64(ao)
	V = w + U
	aQ = 0
	t = aQ
	k = U
	q = U
	u = aQ
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = o + 4 + u<<2
	v = u
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if t <= aR {
		goto X
	}
	bf = v + 1
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf != cf {
		W = W + 4
		v = bf
		goto W
	}
	cB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cB
	goto b
X:
	if uint32(V) <= uint32(q) {
		d = q
		X = 0
		goto f
	}
	L = q
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aT = base.B2i32(aS == 1)
	if aS == 1 {
		d = L
		X = aT
		goto f
	}
	A = L
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(V) <= uint32(A) {
		goto aa
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	aU = A + 1
	if b8 < 0 {
		A = aU
		goto Z
	}
	N = aU
ab:
	if uint32(N) < uint32(V) {
		L = N
		goto Y
	}
	d = N
	X = aT
f:
	if t == aR {
		goto ac
	}
ad:
	if X == 0 {
		goto ae
	}
	aV = d + 2
	aW = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	Z = aW & 255
	if 0 <= aW {
		t = Z
		k = d
		q = aV
		u = v
		goto c
	}
	f = d + 1
	aX = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	aY = aX & 255
	if 0 <= aX {
		goto af
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if 0 <= aZ {
		goto ag
	}
	h = x + 8
	aa = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= aa {
		goto ah
	}
	a0 = 255
	a1 = aa & a0
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	ab = a2 & a0
	if 0 <= a2 {
		goto ai
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	B = (a3&127 | a1<<14) & 2080895
	if 0 <= a3 {
		goto aj
	}
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	O = (ab<<14 | a4&127) & 2080895
	if 0 <= a4 {
		goto ak
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ac = a5 | B<<14
	a6 = base.I32_extend8_s(a5)
	if 0 <= a6 {
		goto al
	}
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	ad = a7&255 | O<<14
	P = O | B<<7
	if 0 <= a7 {
		goto am
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	a9 = a8&255 | ac<<14
	if 0 <= a8 {
		goto an
	}
	bb = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	bc = bb&255 | ad<<14
	bd = a9 & 2080895
	if 0 <= bb {
		goto ao
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	be = 15
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(bc<<8&532709120|(cd|bd<<(uint(be)%32))) | base.I64_extend_i32_u(int32(uint32(a6)>>3)&be|P<<4)<<32
	i = 9
a:
	ce = *(*int32)(unsafe.Add(a, uint32(x)+8))
	t = ce & 2147483647
	k = d
	q = f + i
	u = v
	goto c
aa:
	N = A
	goto ab
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b9 == 1 {
		goto ap
	}
	Y = d - k
	if Y != 0 {
		goto aq
	}
ar:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cc + Y
	goto ad
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d - k
	goto b
aq:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	base.MemoryCopy(m, ca+cb, k, Y)
	goto ar
ae:
	cA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cA
	goto b
af:
	t = aY | Z<<7&16256
	k = d
	q = d + 3
	u = v
	goto c
ag:
	t = aZ | (aY<<7&16256 | Z<<14&2080768)
	k = d
	q = d + 4
	u = v
	goto c
ah:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aa) & 255
	i = 1
	goto a
ai:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(a1<<7&16256 | ab)
	i = 2
	goto a
aj:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(B | ab<<7&16256)
	i = 3
	goto a
ak:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(O | B<<7)
	i = 4
	goto a
al:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(ac|O<<7) | base.I64_extend_i32_u(int32(uint32(B)>>18))<<32
	i = 5
	goto a
am:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(ad|ac<<7&266354560) | base.I64_extend_i32_u(int32(uint32(P)>>18))<<32
	i = 6
	goto a
an:
	ba = 7
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(a9&-266354561|ad<<(uint(ba)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(P)>>11))<<32
	i = ba
	goto a
ao:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(bc&-266354561|bd<<7) | base.I64_extend_i32_u(int32(uint32(P)>>4))<<32
	i = 8
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = 7
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ah = c + 32
	ai = ci
	goto I
J:
	m.StepsLeft = b - 1
	Fn3763(m, ai, ag, o, ah)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		aj = ag
		ak = ah
		al = ai
		am = bi
		aq = bq
		an = 2
		goto d
	}
	goto K
L:
	cC = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cC
	goto b
M:
	m.G0 = x + 16
	goto N
}
func Fn3837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, cV, cW, cX, cY, cZ, h, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c, v, bA, aM, w, bB, aN, bC, bD, c9, da, db, dc, dd, de, df int32
	var i, dg, dh, aO, bE, di, bF, aP, ap, C, aQ, dj, bG, dk, dl, bH int32
	var bI, bJ, aq, aR, bK, bL, aS, bM, aT, dm, bN, bO, bP, bQ, ar, aU int32
	var D, E, k, d, dn, as, at, do, ae, dp, dq, dr, ds, dt, F, du int32
	var dv, dw, dx, dy, dz, e, G, bR, bS, bT, aV, dA, dB, dC, dD, dE int32
	var dF, dG, aW, dH, aX, bU, bV, H, aY, au, dI, dJ, dK, bW, aZ, a0 int32
	var a1, dL, bX, bY, dM, dN, bZ, dO, dP, b0, I, J, a2, dQ, dR, dS int32
	var a3, av, dT, b1, dU, dV, a4, dW, dX, b2, a5, dY, b3, b4, b5, b6 int32
	var dZ, d0, d1, d2, d3, d4, K, d5, d6, d7, af, b7, d8, a6, d9, a7 int32
	var a8, ea, b8, aw, eb, ag, ec, ed, ee, ef, eg, L, eh, ei, ej, ek int32
	var el, em, f, N, b9, ca, cb, a9, en, eo, ep, eq, er, es, et, ba int32
	var eu, bb, cc, cd, O, bc, ax, ev, ew, ex, ce, bd, be, bf, ey, cf int32
	var cg, ez, eA, ch, eB, eC, ci, P, Q, bg, eD, eE, eF, bh, ay, eG int32
	var cj, eH, eI, bi, eJ, eK, ck, bj, eL, cl, cm, cn, co, eM, eN, eO int32
	var eP, eQ, eR, R, eS, eT, eU, ah, eV, cp, cq, x, eW, cr, cs, S int32
	var bk, y, eX, ai, eY, eZ, e0, e1, e2, T, e3, e4, e5, e6, e7, e8 int32
	var g, U, ct, cu, cv, bl, e9, fa, fb, fc, fd, fe, ff, bm, fg, bn int32
	var cw, cx, V, bo, az, fh, fi, fj, cy, bp, bq, br, fk, cz, cA, fl int32
	var fm, cB, fn, fo, cC, W, X, bs, fp, fq, fr, bt, aA, fs, cD, ft int32
	var fu, bu, fv, fw, cE, bv, fx, cF, cG, cH, cI, fy, fz, fA, fB, fC int32
	var fD, Y, fE, fF, fG, aj, fH, z, fI, fJ, ak, fK, cJ, fL, fM, fN int32
	var aB, fO, fP, aC, fQ, fR, fS, fT, Z, fU, fV, aD, bw, cK, cL, aa int32
	var A, aE, aF, aG, fW, fX, fY, fZ, ab, al, am, f0, f1, f2, aH, f3 int32
	var bx, f4, an, f5, cM, f6, f7, f8, aI, f9, by, ga, gb, gc, gd, cN int32
	var ge, cO, gf, aJ, gg, gh, gi, cP, u, gj, l, n, o, p, q, r int32
	var s, gk, gl, gm, gn, gp, gq, j, gr, gs, gt int32
	var gu, aK, gv, cQ, cR, gw, cS, cT, gx, bz, cU, B, gy, aL, ao, ac int64
	var t int64
	ad = 0
	cV = m.G1
	if cV == 2 {
		goto r
	}
	c = l0
	v = l1
	bA = l2
	aM = l3
	w = l4
	bB = ad
	aK = 0
	aN = ad
	bC = ad
	bD = ad
s:
	c9 = m.G1
	if c9 == 2 {
		goto t
	}
	i = ad
u:
	dg = m.G1
	if dg == 0 {
		goto v
	}
	aP = bA
	ap = bB
	C = bC
	aQ = bD
w:
	dj = m.G1
	bG = 0
	if base.B2i32(dj == bG)|base.B2i32(i == bG) != 0 {
		goto x
	}
y:
	dl = m.G1
	if dl == 0 {
		goto z
	}
	ar = v
	aU = aP
	D = aM
	E = w
	k = ap
	B = aK
	d = aN
A:
	dn = m.G1
	if dn == 0 {
		goto B
	}
	as = ar
	at = aU
C:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	a6 = at
E:
	d9 = m.G1
	if d9 == 0 {
		aa = as
		A = a6
		aE = D
		aF = E
		aG = k
		ac = B
		goto f
	}
	a7 = as
	a8 = a6
F:
	ea = m.G1
	if ea == 0 {
		goto G
	}
	aw = a7
H:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
	cp = a8
J:
	cq = aw
	x = cp
K:
	eW = m.G1
	if eW == 0 {
		goto L
	}
	S = cq
	bk = D
	y = E
M:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	z = k
O:
	fI = m.G1
	if fI == 0 {
		goto P
	}
	ak = bk
	aL = B
Q:
	fK = m.G1
	if ak != 0 {
		goto R
	}
	cJ = 1
S:
	if cJ == 0 {
		aC = ak
		goto g
	}
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(i == 4) != 0 {
		goto T
	}
	aB = ak
U:
	fO = m.G1
	if fO == 0 {
		goto V
	}
	aC = aB
g:
	fQ = m.G1
	if fQ != 0 {
		goto W
	}
	ao = aL + 1
X:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(i == 5) != 0 {
		goto Y
	}
	Z = aC
Z:
	fU = m.G1
	if fU == 0 {
		goto aa
	}
	cK = y
	cL = z
ab:
	aa = S
	A = x
	aE = Z
	aF = cK
	aG = cL
	ac = ao
f:
	fW = m.G1
	if fW == 0 {
		goto ac
	}
	ab = aE
	al = aF
	am = aG
ad:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(i == 6) != 0 {
		goto ae
	}
	aH = aa
af:
	f3 = m.G1
	if f3 == 0 {
		goto ag
	}
	an = aH
ah:
	f5 = m.G1
	if an != 0 {
		goto ai
	}
	cM = 1
aj:
	if cM != 0 {
		goto ak
	}
	cN = an
al:
	ge = m.G1
	if ge == 0 {
		goto am
	}
	aJ = cN
h:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(i == 8) != 0 {
		goto an
	}
	cP = aJ
ao:
	u = cP
b:
	gj = m.G1
	if gj == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 44
	cZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gu = *(*int64)(unsafe.Add(a, uint32(h)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = c0
	v = c8
	bA = c1
	aM = c2
	w = c3
	bB = c4
	aK = gu
	aN = c5
	bC = c6
	bD = c7
	goto s
a:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = s
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = aQ
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 44
	m.StepsLeft = b
	return 0
t:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	i = df
	goto u
v:
	dh = m.G0
	aO = dh - 16
	m.G0 = aO
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	di = *(*int32)(unsafe.Add(a, uint32(bE)+28))
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bF
	aP = bE
	ap = bF
	C = aO
	aQ = di
	goto w
x:
	m.StepsLeft = b - 1
	Fn3836(m, c)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		l = v
		n = aP
		o = aM
		p = w
		q = ap
		t = aK
		r = aN
		s = 0
		goto a
	}
	goto y
z:
	bH = 0
	if v&256 != 0 {
		goto aq
	}
	aq = bH
	aR = bH
	cR = aK
ar:
	if v&512 != 0 {
		goto as
	}
	aS = aq
	bM = ap
	cT = cR
at:
	if v&1024 != 0 {
		goto au
	}
	bO = aS
	bP = w
	cU = cT
	bQ = 0
av:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v & 255
	ar = base.B2i32(aR == 0)
	aU = bO
	D = aR
	E = bP
	k = bM
	B = cU
	d = bQ
	goto A
aq:
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	gv = int64(*(*uint16)(unsafe.Add(a, uint32(bI)+16)))
	cQ = int64(1) << (uint(gv) % 64) & 1125899907104772
	if cQ == 0 {
		goto aw
	}
	bJ = bI
ax:
	aq = 1
	aR = bJ
	cR = cQ
	goto ar
aw:
	bJ = 0
	goto ax
as:
	bK = *(*int32)(unsafe.Add(a, uint32(aq<<2+w)))
	gw = int64(*(*uint16)(unsafe.Add(a, uint32(bK)+16)))
	cS = int64(1) << (uint(gw) % 64) & 1125899907104772
	if cS == 0 {
		goto ay
	}
	bL = bK
az:
	aS = aq + 1
	bM = bL
	cT = cS
	goto at
ay:
	bL = 0
	goto az
au:
	aT = *(*int32)(unsafe.Add(a, uint32(w+aS<<2)))
	gx = int64(*(*uint16)(unsafe.Add(a, uint32(aT)+16)))
	bz = int64(1) << (uint(gx) % 64) & 1125899907104772
	dm = base.B2i32(bz == 0)
	if bz == 0 {
		goto aA
	}
	bN = aT
aB:
	bO = aT
	bP = dm
	cU = bz
	bQ = bN
	goto av
aA:
	bN = 0
	goto aB
B:
	if ar != 0 {
		a7 = ar
		a8 = aU
		goto F
	}
	as = 128
	at = C + 12
	goto C
D:
	ae = 0
	dp = m.G1
	if dp == 2 {
		goto aC
	}
	e = D
	G = at
	bR = ae
	bS = ae
	bT = ae
	aV = ae
aD:
	dA = m.G1
	if dA == 2 {
		goto aE
	}
	aW = ae
aF:
	dH = m.G1
	if dH == 0 {
		goto aG
	}
	H = bR
	aY = bS
	au = bT
aH:
	dI = m.G1
	if dI == 0 {
		goto aI
	}
	a0 = aY
	a1 = aV
aJ:
	dL = m.G1
	bX = 0
	if base.B2i32(dL == bX)|base.B2i32(aW == bX) != 0 {
		goto aK
	}
	bZ = a0
aL:
	dO = m.G1
	if dO == 0 {
		goto aM
	}
	b0 = H
aN:
	I = b0
	J = bZ
	a2 = a1
i:
	dQ = m.G1
	if dQ == 0 {
		goto aO
	}
	a3 = I
	av = a2
aP:
	dT = m.G1
	if dT == 0 {
		goto aQ
	}
aR:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aW == 1) != 0 {
		goto aS
	}
	b2 = au
aT:
	a5 = b2
j:
	dY = m.G1
	if dY == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b7 = 1
	d8 = m.G1
	if d8 == b7 {
		l = as
		n = at
		o = D
		p = E
		q = k
		t = B
		r = d
		s = b7
		goto a
	}
	a6 = af
	goto E
aC:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 24
	dt = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	dv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(F)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e = du
	G = dz
	bR = dv
	bS = dw
	bT = dx
	aV = dy
	goto aD
k:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = b6
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = b5
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 24
	af = 0
	goto c
aE:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aW = dG
	goto aF
aG:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(aX))%64)&1125899907104772 != 0 {
		bV = 514
		H = aX
		aY = base.B2i32(aX&bV != bV)
		au = 0
		goto aH
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	af = bU
	goto c
aI:
	if aY != 0 {
		goto aV
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if dJ == 1 {
		dK = *(*int32)(unsafe.Add(a, uint32(e)+8))
		I = H
		J = dK
		a2 = aV
		goto i
	}
aV:
	bW = 0
	aZ = H & 1
	if aZ != 0 {
		I = H
		J = bW
		a2 = aZ
		goto i
	}
	a0 = bW
	a1 = aZ
	goto aJ
aK:
	bY = 1
	m.StepsLeft = b - 1
	dM = Fn2183(m, e, bY)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == bY {
		b3 = H
		b4 = a0
		b5 = a1
		b6 = 0
		goto k
	}
	bZ = dM
	goto aL
aM:
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	b0 = dP
	goto aN
aO:
	if I&2 == 0 {
		goto aW
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if dR == 1 {
		dS = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(G))) = dS
		af = J
		goto c
	}
aW:
	a3 = base.B2i32(I&16 == 0)
	av = I
	goto aP
aQ:
	if a3 == 0 {
		goto aX
	}
	if av&1 != 0 {
		a5 = au
		goto j
	}
	goto aR
aX:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if av&1024 == 0 {
		a5 = b1
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(G))) = b1 + dU
	af = J
	goto c
aS:
	a4 = 1
	m.StepsLeft = b - 1
	dW = Fn2312(m, e, a4)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == a4 {
		b3 = a3
		b4 = J
		b5 = av
		b6 = a4
		goto k
	}
	b2 = dW
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	af = J
	goto c
G:
	b8 = 0
	if k == b8 {
		cq = a7
		x = b8
		goto K
	}
	aw = C + 12
	goto H
I:
	ag = 0
	ec = m.G1
	if ec == 2 {
		goto aY
	}
	f = k
	N = aw
	b9 = ag
	ca = ag
	cb = ag
	a9 = ag
aZ:
	en = m.G1
	if en == 2 {
		goto a0
	}
	ba = ag
a1:
	eu = m.G1
	if eu == 0 {
		goto a2
	}
	O = b9
	bc = ca
	ax = cb
a3:
	ev = m.G1
	if ev == 0 {
		goto a4
	}
	be = bc
	bf = a9
a5:
	ey = m.G1
	cf = 0
	if base.B2i32(ey == cf)|base.B2i32(ba == cf) != 0 {
		goto a6
	}
	ch = be
a7:
	eB = m.G1
	if eB == 0 {
		goto a8
	}
	ci = O
a9:
	P = ci
	Q = ch
	bg = bf
l:
	eD = m.G1
	if eD == 0 {
		goto ba
	}
	bh = P
	ay = bg
bb:
	eG = m.G1
	if eG == 0 {
		goto bc
	}
bd:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(ba == 1) != 0 {
		goto be
	}
	ck = ax
bf:
	bj = ck
m:
	eL = m.G1
	if eL == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eV = m.G1
	if eV == 1 {
		l = aw
		n = a8
		o = D
		p = E
		q = k
		t = B
		r = d
		s = 2
		goto a
	}
	cp = ah
	goto J
aY:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 24
	eg = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(L)))
	ei = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(L)+16))
	el = *(*int32)(unsafe.Add(a, uint32(L)+20))
	em = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f = eh
	N = em
	b9 = ei
	ca = ej
	cb = ek
	a9 = el
	goto aZ
n:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = co
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(R))) = f
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = cn
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 24
	ah = 0
	goto d
a0:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	ba = et
	goto a1
a2:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(bb))%64)&1125899907104772 != 0 {
		cd = 514
		O = bb
		bc = base.B2i32(bb&cd != cd)
		ax = 0
		goto a3
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = cc
	ah = cc
	goto d
a4:
	if bc != 0 {
		goto bh
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if ew == 1 {
		ex = *(*int32)(unsafe.Add(a, uint32(f)+8))
		P = O
		Q = ex
		bg = a9
		goto l
	}
bh:
	ce = 0
	bd = O & 1
	if bd != 0 {
		P = O
		Q = ce
		bg = bd
		goto l
	}
	be = ce
	bf = bd
	goto a5
a6:
	cg = 1
	m.StepsLeft = b - 1
	ez = Fn2183(m, f, cg)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == cg {
		cl = O
		cm = be
		cn = bf
		co = 0
		goto n
	}
	ch = ez
	goto a7
a8:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	ci = eC
	goto a9
ba:
	if P&2 == 0 {
		goto bi
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if eE == 1 {
		eF = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(N))) = eF
		ah = Q
		goto d
	}
bi:
	bh = base.B2i32(P&16 == 0)
	ay = P
	goto bb
bc:
	if bh == 0 {
		goto bj
	}
	if ay&1 != 0 {
		bj = ax
		goto m
	}
	goto bd
bj:
	cj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ay&1024 == 0 {
		bj = cj
		goto m
	}
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(N))) = cj + eH
	ah = Q
	goto d
be:
	bi = 1
	m.StepsLeft = b - 1
	eJ = Fn2312(m, f, bi)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bi {
		cl = bh
		cm = Q
		cn = ay
		co = bi
		goto n
	}
	ck = eJ
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	ah = Q
	goto d
L:
	cr = 8
	cs = base.B2i32(d == 0)
	if d == 0 {
		aa = cr
		A = x
		aE = cs
		aF = E
		aG = k
		ac = B
		goto f
	}
	S = cr
	bk = cs
	y = c + 24
	goto M
N:
	ai = 0
	eY = m.G1
	if eY == 2 {
		goto bk
	}
	g = d
	U = y
	ct = ai
	cu = ai
	cv = ai
	bl = ai
bl:
	e9 = m.G1
	if e9 == 2 {
		goto bm
	}
	bm = ai
bn:
	fg = m.G1
	if fg == 0 {
		goto bo
	}
	V = ct
	bo = cu
	az = cv
bp:
	fh = m.G1
	if fh == 0 {
		goto bq
	}
	bq = bo
	br = bl
br:
	fk = m.G1
	cz = 0
	if base.B2i32(fk == cz)|base.B2i32(bm == cz) != 0 {
		goto bs
	}
	cB = bq
bt:
	fn = m.G1
	if fn == 0 {
		goto bu
	}
	cC = V
bv:
	W = cC
	X = cB
	bs = br
o:
	fp = m.G1
	if fp == 0 {
		goto bw
	}
	bt = W
	aA = bs
bx:
	fs = m.G1
	if fs == 0 {
		goto by
	}
bz:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(bm == 1) != 0 {
		goto bA
	}
	cE = az
bB:
	bv = cE
p:
	fx = m.G1
	if fx == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fH = m.G1
	if fH == 1 {
		l = S
		n = x
		o = bk
		p = y
		q = k
		t = B
		r = d
		s = 3
		goto a
	}
	z = aj
	goto O
bk:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 24
	e2 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(T)))
	e4 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	g = e3
	U = e8
	ct = e4
	cu = e5
	cv = e6
	bl = e7
	goto bl
q:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = cI
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = g
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = cH
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 24
	aj = 0
	goto e
bm:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bm = ff
	goto bn
bo:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(bn))%64)&1125899907104772 != 0 {
		cx = 514
		V = bn
		bo = base.B2i32(bn&cx != cx)
		az = 0
		goto bp
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = cw
	aj = cw
	goto e
bq:
	if bo != 0 {
		goto bD
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if fi == 1 {
		fj = *(*int32)(unsafe.Add(a, uint32(g)+8))
		W = V
		X = fj
		bs = bl
		goto o
	}
bD:
	cy = 0
	bp = V & 1
	if bp != 0 {
		W = V
		X = cy
		bs = bp
		goto o
	}
	bq = cy
	br = bp
	goto br
bs:
	cA = 1
	m.StepsLeft = b - 1
	fl = Fn2183(m, g, cA)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == cA {
		cF = V
		cG = bq
		cH = br
		cI = 0
		goto q
	}
	cB = fl
	goto bt
bu:
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	cC = fo
	goto bv
bw:
	if W&2 == 0 {
		goto bE
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if fq == 1 {
		fr = *(*int32)(unsafe.Add(a, uint32(g)+12))
		*(*int32)(unsafe.Add(a, uint32(U))) = fr
		aj = X
		goto e
	}
bE:
	bt = base.B2i32(W&16 == 0)
	aA = W
	goto bx
by:
	if bt == 0 {
		goto bF
	}
	if aA&1 != 0 {
		bv = az
		goto p
	}
	goto bz
bF:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aA&1024 == 0 {
		bv = cD
		goto p
	}
	ft = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cD + ft
	aj = X
	goto e
bA:
	bu = 1
	m.StepsLeft = b - 1
	fv = Fn2312(m, g, bu)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == bu {
		cF = bt
		cG = X
		cH = aA
		cI = bu
		goto q
	}
	cE = fv
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	aj = X
	goto e
P:
	gy = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	fJ = *(*int32)(unsafe.Add(a, _consts[26]))
	ak = fJ
	aL = gy
	goto Q
R:
	cJ = fK
	goto S
T:
	m.StepsLeft = b - 1
	fM = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		l = S
		n = x
		o = ak
		p = y
		q = z
		t = aL
		r = d
		s = 4
		goto a
	}
	aB = fM
	goto U
V:
	fP = base.B2i32(aB == 0)
	if aB == 0 {
		aC = fP
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	u = 7
	goto b
W:
	ao = aL
	goto X
Y:
	m.StepsLeft = b - 1
	fS = Fn2174(m, ao)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		l = S
		n = x
		o = aC
		p = y
		q = z
		t = ao
		r = d
		s = 5
		goto a
	}
	Z = fS
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	if Z == 0 {
		goto bG
	}
	fV = *(*int32)(unsafe.Add(a, uint32(y)))
	aD = fV + 1
	if aD == 0 {
		aa = S
		A = x
		aE = Z
		aF = aD
		aG = z
		ac = ao
		goto f
	}
	if z != 0 {
		goto bH
	}
	bw = 17014558
bI:
	base.MemoryCopy(m, Z, bw, aD)
	cK = aD
	cL = bw
	goto ab
bG:
	u = 7
	goto b
bH:
	bw = z
	goto bI
ac:
	fX = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+16))
	ab = fZ
	al = fX
	am = c + 16
	goto ad
ae:
	m.StepsLeft = b - 1
	f1 = Fn3717(m, ab, A, al, aa, 0, am)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		l = aa
		n = A
		o = ab
		p = al
		q = am
		t = ac
		r = d
		s = 6
		goto a
	}
	aH = f1
	goto af
ag:
	if aH != 0 {
		u = aH
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bx
	f4 = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = f4 + 1
	an = base.B2i32(aQ != 2)
	goto ah
ai:
	cM = f5
	goto aj
ak:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(i == 7) != 0 {
		goto bJ
	}
	aI = an
bK:
	f9 = m.G1
	if f9 == 0 {
		goto bL
	}
	cN = aI
	goto al
bJ:
	m.StepsLeft = b - 1
	f7 = Fn3839(m, c)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		l = an
		n = A
		o = ab
		p = al
		q = am
		t = ac
		r = d
		s = 7
		goto a
	}
	aI = f7
	goto bK
bL:
	if aI != 0 {
		u = aI
		goto b
	}
	by = 0
	ga = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ga != 0 {
		u = by
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+68))
	if gd == 1 {
		u = by
		goto b
	}
	aJ = by
	goto h
am:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gf = base.B2i32(cO == 0)
	if cO == 0 {
		aJ = gf
		goto h
	}
	u = 0
	goto b
an:
	m.StepsLeft = b - 1
	gh = Fn3840(m, c)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		l = aJ
		n = A
		o = ab
		p = al
		q = am
		t = ac
		r = d
		s = 8
		goto a
	}
	cP = gh
	goto ao
ap:
	m.G0 = C + 16
	m.StepsLeft = b
	return u
}
func Fn4023(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, dS, dT, dU, dV, dW, f, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d, aA, b6, br, bs, C, t, y, b7, u, d7, d8, d9, ea, eb int32
	var ec, ed, e, ee, b8, b9, bt, aB, ef, ca, eg, eh, c, ei, cb, ej int32
	var cc, cd, ek, bu, ce, bv, aC, H, el, em, ab, ac, en, cf, eo, aD int32
	var ep, eq, er, es, et, I, eu, ev, ew, ex, ey, ez, J, aE, aF, cg int32
	var ch, ci, eA, eB, eC, eD, eE, eF, eG, bw, eH, eI, aG, cj, ck, eJ int32
	var eK, eL, aH, ad, bx, eM, cl, cm, eN, eO, z, eP, eQ, cn, K, by int32
	var aI, bz, eR, co, cp, cq, cr, eS, cs, ct, cu, cv, cw, eT, cx, eU int32
	var eV, cy, cz, cA, cB, cC, eW, eX, eY, eZ, e0, e1, L, e2, e3, e4 int32
	var cD, cE, e5, bA, e6, aJ, e7, cF, ae, e8, bB, e9, fa, fb, fc, fd int32
	var N, fe, ff, fg, fh, fi, fj, bC, aK, aL, aM, cG, cH, fk, fl, fm int32
	var fn, fo, fp, fq, bD, fr, fs, bE, cI, ft, fu, fv, aN, aO, bF, fw int32
	var cJ, cK, fx, fy, A, fz, fA, cL, aP, aQ, bG, fB, cM, cN, cO, fC int32
	var cP, cQ, cR, cS, fD, cT, fE, fF, cU, cV, cW, cX, fG, fH, fI, fJ int32
	var fK, fL, O, fM, fN, fO, cY, fP, af, fQ, cZ, c0, aR, aS, fR, fS int32
	var fT, bH, fU, D, aT, aU, aV, fV, fW, fX, fY, fZ, aW, bI, c1, bJ int32
	var f0, bK, bL, f1, bM, f2, f3, f4, f5, f6, bN, f7, f8, f9, bO, c2 int32
	var bP, ga, gb, gc, gd, ge, gf, gg, bQ, gh, gi, aX, gj, c3, gk, gl int32
	var ag, gm, c4, gn, gp, c5, bR, gq, gr, c6, gs, gt, c7, c8, c9, gu int32
	var gv, gw, gx, gy, gz, bS, gA, gB, gC, da, gD, P, gE, db, E, ah int32
	var ai, B, dc, aY, dd, F, gF, de, bT, Q, gG, df, gH, gI, dg, dh int32
	var di, dj, G, dk, dl, dm, dn, aj, v, do, R, dp, gJ, dq, bU, S int32
	var gK, dr, gL, gM, ds, dt, du, bV, bW, gN, gO, gP, gQ, gR, gS, gT int32
	var gU, aZ, gV, gW, gX, gY, gZ, g0, g1, g2, dv, g3, g4, dw, g5, g6 int32
	var g7, g8, g9, ha, dx, hb, hc, hd, he, hf, dy, hg, bX, hh, ak, a0 int32
	var al, hi, hj, a1, hk, a2, hl, hm, hn, ho, hp, am, hq, hr, hs, ht int32
	var hu, w, T, an, dz, ao, hv, hw, hx, hy, hz, hA, hB, ap, hC, U int32
	var hD, hE, dA, dB, bY, V, W, hF, a3, bZ, b0, hG, dC, hH, hI, dD int32
	var hJ, dE, hK, dF, a4, hL, hM, dG, hN, aq, hO, hP, hQ, hR, a5, a6 int32
	var a7, hS, hT, hU, a8, a9, ba, bb, hV, hW, hX, hY, hZ, h0, ar, h1 int32
	var h2, h3, dH, h4, b1, h5, bc, as, bd, at, be, bf, h6, h7, bg, h8 int32
	var bh, h9, ia, ib, ic, id, au, ie, ig, ih, ii, ij, x, X, av, dI int32
	var aw, ik, il, im, in, io, ip, iq, ax, ir, Y, is, it, dJ, dK, b2 int32
	var Z, aa, iu, bi, b3, b4, iv, dL, iw, ix, dM, iy, dN, iz, dO, bj int32
	var iA, iB, dP, iC, ay, iD, iE, iF, iG, bk, bl, bm, iH, iI, iJ, bn int32
	var bo, bp, bq, iK, iL, iM, iN, iO, iP, az, iQ, iR, iS, dQ, iT, dR int32
	var iU, b5, iV, g, h, i, j, k, l, n, o, p, q, iW, iX, iY int32
	var iZ, i0, i1, r, i2, i3, i4 int32
	_ = gr
	s = 0
	dS = m.G1
	if dS == 2 {
		goto w
	}
	d = l0
	aA = l1
	b6 = s
	br = s
	bs = s
	C = s
	t = s
	y = s
	b7 = s
	u = s
x:
	d7 = m.G1
	if d7 == 2 {
		goto y
	}
	e = s
z:
	ee = m.G1
	if ee == 0 {
		goto A
	}
	bt = b6
	aB = b7
B:
	ef = m.G1
	ca = 0
	if base.B2i32(ef == ca)|base.B2i32(e == ca) != 0 {
		goto C
	}
	c = bs
D:
	ei = m.G1
	if ei == 0 {
		goto E
	}
	bv = aA
	aC = bt
	H = br
F:
	el = m.G1
	if el == 0 {
		goto G
	}
	ab = bv
	ac = aC
H:
	en = m.G1
	if ac != 0 {
		goto I
	}
	cf = 1
J:
	if cf != 0 {
		goto K
	}
	aJ = ab
L:
	e7 = m.G1
	if e7 == 0 {
		goto M
	}
	ae = ac
N:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 2) != 0 {
		goto O
	}
	af = aJ
P:
	fQ = m.G1
	if fQ == 0 {
		goto Q
	}
	aR = H
	aS = C
R:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
	bH = ae
T:
	fU = m.G1
	if fU == 0 {
		goto U
	}
V:
	D = af
	aT = bH
	aU = aR
	aV = aS
W:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
Y:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
aa:
	fZ = m.G1
	if fZ == 0 {
		b5 = D
		goto j
	}
	aW = D
	bI = aT
	c1 = aU
	bJ = aV
ab:
	f0 = m.G1
	if f0 == 0 {
		goto ac
	}
	bK = c1
	bL = y
ad:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
	P = aW
af:
	gE = m.G1
	if gE == 0 {
		goto ag
	}
	db = P
	E = bJ
	ah = u
ah:
	ai = d
	B = db
	dc = bI
	aY = bK
	dd = t
	F = bL
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = m.G1
	if gF == 0 {
		goto aj
	}
	bT = dc
	Q = dd
ak:
	gG = m.G1
	if gG == 0 {
		goto al
	}
	G = ai
	dk = B
	dl = bT
	dm = aY
	dn = Q
	aj = F
am:
	v = dk
	do = dl
	R = dm
	dp = dn
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = m.G1
	if gJ == 0 {
		goto ao
	}
	bU = do
	S = dp
ap:
	gK = m.G1
	if gK == 0 {
		goto aq
	}
	bV = bU
	bW = S
ar:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(e == 7) != 0 {
		goto as
	}
	bX = v
at:
	hh = m.G1
	if hh == 0 {
		b5 = bX
		goto j
	}
	ak = bX
	a0 = bV
	al = bW
k:
	hi = m.G1
	if hi == 0 {
		goto au
	}
	a1 = a0
av:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(e == 8) != 0 {
		goto aw
	}
	b1 = a1
ax:
	h5 = m.G1
	if h5 == 0 {
		goto ay
	}
	bc = G
	as = ak
	bd = b1
	at = R
	be = al
	bf = aj
l:
	h6 = m.G1
	if h6 == 0 {
		goto az
	}
	bg = bd
aA:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 9) != 0 {
		goto aB
	}
	dR = bg
aC:
	iU = m.G1
	if iU == 0 {
		goto aD
	}
	b5 = as
j:
	iV = m.G1
	if iV == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 40
	dW = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(f)))
	dY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = dX
	aA = d6
	b6 = dY
	br = dZ
	bs = d0
	C = d1
	t = d3
	y = d2
	b7 = d4
	u = d5
	goto x
a:
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = q
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 4
	i1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = p
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 40
	m.StepsLeft = b
	return 0
y:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	e = ed
	goto z
A:
	b8 = m.G0
	b9 = b8 - 16
	m.G0 = b9
	bt = b8
	aB = b9
	goto B
C:
	m.StepsLeft = b - 1
	eg = Fn7537(m, aA, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		g = d
		h = aA
		i = bt
		j = br
		k = bs
		l = C
		n = t
		o = y
		p = u
		q = 0
		goto a
	}
	c = eg
	goto D
E:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if cb&8192 != 0 {
		goto aF
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cc = ej
aG:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if cd&8192 != 0 {
		goto aH
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bu = ek
aI:
	ce = cc + bu
	bv = ce
	aC = base.B2i32(16 < ce)
	H = bu
	goto F
aF:
	cc = int32(uint32(cb)>>15) & 127
	goto aG
aH:
	bu = int32(uint32(cd)>>15) & 127
	goto aI
G:
	if aC != 0 {
		aW = bv
		bI = aC
		c1 = H
		bJ = C
		goto ab
	}
	em = *(*int32)(unsafe.Add(a, _consts[49]))
	ab = em
	ac = 0
	goto H
I:
	cf = en
	goto J
K:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 1) != 0 {
		goto aJ
	}
	bA = ab
aK:
	e6 = m.G1
	if e6 == 0 {
		D = bA
		aT = ac
		aU = H
		aV = C
		goto W
	}
	aJ = bA
	goto L
aJ:
	aD = 0
	ep = m.G1
	if ep == 2 {
		goto aL
	}
	J = ab
	aE = 8199
	aF = 24
	cg = aD
	ch = aD
	ci = aD
aM:
	eA = m.G1
	if eA == 2 {
		goto aN
	}
	bw = aD
aO:
	eH = m.G1
	if eH == 0 {
		goto aP
	}
	aH = cg
	ad = ch
	bx = ci
aQ:
	eM = m.G1
	cl = 0
	if base.B2i32(eM == cl)|base.B2i32(bw == cl) != 0 {
		goto aR
	}
	z = aF
aS:
	eP = m.G1
	eQ = m.G1
	if eQ != 0 {
		goto aT
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if z&3 != 0 {
		by = J
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if K&31 != 26 {
		by = K
		goto f
	}
	if K&127002 == 53274 {
		by = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K & -131078
	cp = K
	cq = cn
	cr = ad
aU:
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	cs = cp
	ct = cq
	cu = cr
	cv = base.B2i32(eS&64 == 0)
aV:
	if cv != 0 {
		goto aW
	}
	cw = 1
aX:
	if cw != 0 {
		goto aY
	}
aZ:
	eV = m.G1
	if eV == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cE = 1
	e5 = m.G1
	if e5 == cE {
		g = d
		h = ab
		i = ac
		j = H
		k = c
		l = C
		n = t
		o = y
		p = u
		q = cE
		goto a
	}
	bA = cD
	goto aK
aL:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 24
	et = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(I)))
	ev = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(I)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = eu
	aE = ez
	aF = ev
	cg = ew
	ch = ex
	ci = ey
	goto aM
n:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = cC
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(L))) = cy
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bx
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 24
	cD = 0
	goto m
aN:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bw = eG
	goto aO
aP:
	eI = m.G0
	aG = eI - 16
	m.G0 = aG
	m.StepsLeft = b - 1
	cj = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cj
	ck = 12
	eJ = *(*int32)(unsafe.Add(a, uint32(cj+28)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+ck)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+328)))
	aH = aG
	ad = eL
	bx = aG + ck
	goto aQ
aR:
	cm = 1
	m.StepsLeft = b - 1
	eN = Fn5519(m, ad, J, aE, cm, aF, bx)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == cm {
		cy = J
		cz = aE
		cA = aF
		cB = ad
		cC = 0
		goto n
	}
	z = eN
	goto aS
aT:
	cs = J
	ct = aE
	cu = ad
	cv = J
	goto aV
f:
	aI = int32(uint32(cn-12) >> 2)
	bz = 127
	eR = base.B2i32(uint32(aI) < uint32(bz))
	if uint32(aI) < uint32(bz) {
		goto a1
	}
	co = bz
a2:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = co<<19 | 1610612736
	cp = by
	cq = aI
	cr = eR
	goto aU
a1:
	co = aI
	goto a2
aW:
	cw = eP
	goto aX
aY:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(bw == 1) != 0 {
		goto a3
	}
a4:
	goto aZ
a3:
	m.StepsLeft = b - 1
	Fn5520(m, z)
	a = m.M
	b = m.StepsLeft
	cx = 1
	eU = m.G1
	if eU == cx {
		cy = cs
		cz = ct
		cA = z
		cB = cu
		cC = cx
		goto n
	}
	goto a4
a0:
	m.G0 = aH + 16
	cD = z
	goto m
M:
	cF = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cF
	ae = cF
	goto N
O:
	bB = 0
	e9 = m.G1
	if e9 == 2 {
		goto a5
	}
	bC = ae
	aK = aJ
	aL = 7
	aM = 24
	cG = bB
	cH = bB
a6:
	fk = m.G1
	if fk == 2 {
		goto a7
	}
	bD = bB
a8:
	fr = m.G1
	if fr == 0 {
		goto a9
	}
	aN = bC
	aO = cG
	bF = cH
ba:
	fw = m.G1
	cJ = 0
	if base.B2i32(fw == cJ)|base.B2i32(bD == cJ) != 0 {
		goto bb
	}
	A = aN
bc:
	fz = m.G1
	fA = m.G1
	if fA != 0 {
		goto bd
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if A&3 != 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if aP&31 != 26 {
		goto g
	}
	if aP&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aP & -131078
	cN = aP
	cO = cL
be:
	fC = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	cP = cN
	cQ = cO
	cR = base.B2i32(fC&64 == 0)
bf:
	if cR != 0 {
		goto bg
	}
	cS = 1
bh:
	if cS != 0 {
		goto bi
	}
bj:
	fF = m.G1
	if fF == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fP = m.G1
	if fP == 1 {
		g = d
		h = aJ
		i = ae
		j = H
		k = c
		l = C
		n = t
		o = y
		p = u
		q = 2
		goto a
	}
	af = cY
	goto P
a5:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 24
	fd = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(N)))
	ff = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(N)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bC = fe
	aK = fj
	aL = ff
	aM = fg
	cG = fh
	cH = fi
	goto a6
p:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = cX
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cU
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bF
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 24
	cY = 0
	goto o
a7:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bD = fq
	goto a8
a9:
	fs = m.G0
	bE = fs - 16
	m.G0 = bE
	cI = 12
	ft = *(*int32)(unsafe.Add(a, uint32(bC+28)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft+cI)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+328)))
	aN = fv
	aO = bE
	bF = bE + cI
	goto ba
bb:
	cK = 1
	m.StepsLeft = b - 1
	fx = Fn5519(m, aN, aK, aL, cK, aM, bF)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == cK {
		cU = aN
		cV = aL
		cW = aM
		cX = 0
		goto p
	}
	A = fx
	goto bc
bd:
	cP = aL
	cQ = aM
	cR = aK
	goto bf
g:
	aQ = int32(uint32(cL-12) >> 2)
	bG = 127
	fB = base.B2i32(uint32(aQ) < uint32(bG))
	if uint32(aQ) < uint32(bG) {
		goto bl
	}
	cM = bG
bm:
	*(*int32)(unsafe.Add(a, uint32(A+8))) = cM<<19 | 1610612736
	cN = fB
	cO = aQ
	goto be
bl:
	cM = aQ
	goto bm
bg:
	cS = fz
	goto bh
bi:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(bD == 1) != 0 {
		goto bn
	}
bo:
	goto bj
bn:
	m.StepsLeft = b - 1
	Fn5520(m, A)
	a = m.M
	b = m.StepsLeft
	cT = 1
	fE = m.G1
	if fE == cT {
		cU = A
		cV = cP
		cW = cQ
		cX = cT
		goto p
	}
	goto bo
bk:
	m.G0 = aO + 16
	cY = A
	goto o
Q:
	cZ = af + 20
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = af + 12
	*(*int64)(unsafe.Add(a, uint32(c0))) = 0
	aR = cZ
	aS = c0
	goto R
S:
	m.StepsLeft = b - 1
	fS = Fn5619(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		g = d
		h = af
		i = ae
		j = aR
		k = c
		l = aS
		n = t
		o = y
		p = u
		q = 3
		goto a
	}
	bH = fS
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = bH
	goto V
X:
	m.StepsLeft = b - 1
	Fn4055(m, D, d)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		g = d
		h = D
		i = aT
		j = aU
		k = c
		l = aV
		n = t
		o = y
		p = u
		q = 4
		goto a
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4055(m, D, c)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		g = d
		h = D
		i = aT
		j = aU
		k = c
		l = aV
		n = t
		o = y
		p = u
		q = 5
		goto a
	}
	goto aa
ac:
	bK = 0
	bL = d + 12
	goto ad
ae:
	bM = 0
	f2 = m.G1
	if f2 == 2 {
		goto bp
	}
	bO = aW
	c2 = bM
	bP = bM
bq:
	ga = m.G1
	if ga == 2 {
		goto br
	}
	bQ = bM
bs:
	gh = m.G1
	if gh == 0 {
		goto bt
	}
	aX = c2
bu:
	gj = m.G1
	c3 = 0
	if base.B2i32(gj == c3)|base.B2i32(bQ == c3) != 0 {
		goto bv
	}
	ag = aX
bw:
	gm = m.G1
	if gm == 0 {
		goto bx
	}
	bR = bP
by:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(bQ == 1) != 0 {
		goto bz
	}
bA:
	gt = m.G1
	if gt == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gD = m.G1
	if gD == 1 {
		g = d
		h = aW
		i = bI
		j = bK
		k = c
		l = bJ
		n = t
		o = bL
		p = u
		q = 6
		goto a
	}
	P = da
	goto af
bp:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 12
	f6 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(bN)))
	f8 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = f7
	c2 = f9
	bP = f8
	goto bq
r:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = c9
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bO
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = c8
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 12
	da = 0
	goto q
br:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	bQ = gg
	goto bs
bt:
	gi = *(*int32)(unsafe.Add(a, _consts[51]))
	aX = gi
	goto bu
bv:
	m.StepsLeft = b - 1
	gk = Fn5532(m, aX, 24, 19472476)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		c7 = aX
		c8 = bP
		c9 = 0
		goto r
	}
	ag = gk
	goto bw
bx:
	c4 = ag + 20
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(ag+16))))
	if gn&1 != 0 {
		goto bC
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = gp
bD:
	bR = c5
	goto by
bC:
	c5 = c4
	goto bD
bz:
	m.StepsLeft = b - 1
	gr = Fn9337(m, bR, 19472548, bO)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	gs = m.G1
	if gs == c6 {
		c7 = ag
		c8 = bR
		c9 = c6
		goto r
	}
	goto bA
bB:
	da = ag
	goto q
ag:
	if P == 0 {
		goto s
	}
	if P&3 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(P+4))) = 0
s:
	db = 0
	E = P
	ah = d + 20
	goto ah
aj:
	de = *(*int32)(unsafe.Add(a, uint32(ai)))
	bT = de & 8192
	Q = de
	goto ak
al:
	if bT == 0 {
		goto bE
	}
	dg = base.B2i32(uint32(B) < uint32(int32(uint32(Q)>>15)&127))
	if uint32(B) < uint32(int32(uint32(Q)>>15)&127) {
		bc = ai
		as = B
		bd = F
		at = aY
		be = dg
		bf = F
		goto l
	}
	dh = F
	di = dg
bF:
	dj = 0
	G = c + 12
	dk = dj
	dl = dh
	dm = dj
	dn = di
	aj = c + 20
	goto am
bE:
	df = *(*int32)(unsafe.Add(a, uint32(F)))
	gH = base.B2i32(df <= B)
	if df <= B {
		dh = gH
		di = Q
		goto bF
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ah)))
	bc = ai
	as = B
	bd = gI
	at = aY
	be = Q
	bf = F
	goto l
ao:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	bU = dq & 8192
	S = dq
	goto ap
aq:
	if bU == 0 {
		goto bG
	}
	ds = base.B2i32(uint32(v) < uint32(int32(uint32(S)>>15)&127))
	if uint32(v) < uint32(int32(uint32(S)>>15)&127) {
		ak = v
		a0 = G
		al = ds
		goto k
	}
	dt = G
	du = ds
bH:
	bV = dt
	bW = du
	goto ar
bG:
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	gL = base.B2i32(dr <= v)
	if dr <= v {
		dt = gL
		du = S
		goto bH
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = v
	a0 = gM
	al = S
	goto k
as:
	gO = m.G1
	if gO == 2 {
		goto bI
	}
	aZ = E
bJ:
	gV = m.G1
	gW = m.G1
	if gW == 2 {
		goto bK
	}
	dv = 0
bL:
	if base.B2i32(gV == 0)|base.B2i32(dv == 0) != 0 {
		goto bM
	}
	dw = aZ
bN:
	g5 = m.G1
	if g5 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hg = m.G1
	if hg == 1 {
		g = G
		h = v
		i = bV
		j = R
		k = c
		l = E
		n = bW
		o = aj
		p = ah
		q = 7
		goto a
	}
	bX = dy
	goto at
bI:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	aZ = gU
	goto bJ
bP:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	dx = 4
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + dx
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = aZ
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + dx
	dy = 0
	goto t
bK:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	dv = g2
	goto bL
bM:
	m.StepsLeft = b - 1
	g3 = Fn9102(m, aZ)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto bP
	}
	dw = g3
	goto bN
bO:
	dy = dw
	goto t
au:
	hj = *(*int32)(unsafe.Add(a, uint32(a0+R)))
	a1 = hj
	goto av
aw:
	a2 = 0
	hl = m.G1
	if hl == 2 {
		goto bQ
	}
	w = E
	T = a1
	an = a2
	dz = a2
	ao = a2
bR:
	hv = m.G1
	if hv == 2 {
		goto bS
	}
	ap = a2
bT:
	hC = m.G1
	if hC != 0 {
		goto bU
	}
	U = base.B2i32(w == 0)
bV:
	hD = m.G1
	if hD == 0 {
		goto bW
	}
	bY = an
	V = U
	W = ao
bX:
	hF = m.G1
	if hF == 0 {
		goto bY
	}
	b0 = bY
bZ:
	hG = m.G1
	dC = 0
	if base.B2i32(hG == dC)|base.B2i32(ap == dC) != 0 {
		goto b0
	}
b1:
	hI = m.G1
	if hI == 0 {
		goto b2
	}
	dD = b0
b3:
	hJ = m.G1
	if hJ == 0 {
		goto b4
	}
	a4 = dD
b5:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(ap == 1) != 0 {
		goto b6
	}
	aq = a4
b7:
	hO = m.G1
	if hO == 0 {
		goto b8
	}
b9:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(ap == 2) != 0 {
		goto ca
	}
b:
	hR = m.G1
	if hR == 0 {
		goto cb
	}
	a5 = aq
	a6 = V
	a7 = W
h:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(ap == 3) != 0 {
		goto cc
	}
cd:
	hU = m.G1
	if hU == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h4 = m.G1
	if h4 == 1 {
		g = G
		h = ak
		i = a1
		j = R
		k = c
		l = E
		n = al
		o = aj
		p = ah
		q = 8
		goto a
	}
	b1 = dH
	goto ax
bQ:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 20
	hp = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(am)))
	hr = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(am)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(am)+4))
	w = hq
	T = hu
	an = hr
	dz = hs
	ao = ht
	goto bR
c:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = bb
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = w
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = ba
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 20
	dH = 0
	goto u
bS:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	ap = hB
	goto bT
bU:
	U = dz
	goto bV
bW:
	if U != 0 {
		a5 = an
		a6 = U
		a7 = ao
		goto h
	}
	if w&3 != 0 {
		a5 = an
		a6 = U
		a7 = ao
		goto h
	}
	hE = *(*int32)(unsafe.Add(a, uint32(w)))
	if hE&31 != 12 {
		a5 = an
		a6 = U
		a7 = ao
		goto h
	}
	dA = *(*int32)(unsafe.Add(a, uint32(w+16)))
	dB = dA & -2
	bY = dB
	V = dB
	W = dA
	goto bX
bY:
	a3 = bY
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 == 19472476 {
		dD = a3
		goto b3
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(a3+52)))
	if bZ != 0 {
		a3 = bZ
		goto cf
	}
	b0 = bZ
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn4999(m, V, 19472476)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		a8 = b0
		a9 = V
		ba = W
		bb = 0
		goto c
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	dE = w + 20
	if W&1 != 0 {
		goto cg
	}
	hK = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = hK
ch:
	a4 = dF
	goto b5
cg:
	dF = dE
	goto ch
b6:
	m.StepsLeft = b - 1
	hM = Fn9347(m, a4, T)
	a = m.M
	b = m.StepsLeft
	dG = 1
	hN = m.G1
	if hN == dG {
		a8 = a4
		a9 = V
		ba = W
		bb = dG
		goto c
	}
	aq = hM
	goto b7
b8:
	if aq != 0 {
		goto b
	}
	if T == 0 {
		goto b
	}
	if T&3 != 0 {
		goto b
	}
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn5526(m, w, T)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		a8 = aq
		a9 = V
		ba = W
		bb = 2
		goto c
	}
	goto b
cb:
	dH = base.B2i32(aq == 0)
	goto u
cc:
	m.StepsLeft = b - 1
	Fn5000(m, w, 16796398)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		a8 = a5
		a9 = a6
		ba = a7
		bb = 3
		goto c
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	v = ak + 1
	do = b1
	R = R + 4
	dp = al
	goto an
az:
	h7 = *(*int32)(unsafe.Add(a, uint32(bd+at)))
	bg = h7
	goto aA
aB:
	bh = 0
	h9 = m.G1
	if h9 == 2 {
		goto ci
	}
	x = E
	X = bg
	av = bh
	dI = bh
	aw = bh
cj:
	ik = m.G1
	if ik == 2 {
		goto ck
	}
	ax = bh
cl:
	ir = m.G1
	if ir != 0 {
		goto cm
	}
	Y = base.B2i32(x == 0)
cn:
	is = m.G1
	if is == 0 {
		goto co
	}
	b2 = av
	Z = Y
	aa = aw
cp:
	iu = m.G1
	if iu == 0 {
		goto cq
	}
	b4 = b2
cr:
	iv = m.G1
	dL = 0
	if base.B2i32(iv == dL)|base.B2i32(ax == dL) != 0 {
		goto cs
	}
ct:
	ix = m.G1
	if ix == 0 {
		goto cu
	}
	dM = b4
cv:
	iy = m.G1
	if iy == 0 {
		goto cw
	}
	bj = dM
cx:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(ax == 1) != 0 {
		goto cy
	}
	ay = bj
cz:
	iD = m.G1
	if iD == 0 {
		goto cA
	}
cB:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(ax == 2) != 0 {
		goto cC
	}
d:
	iG = m.G1
	if iG == 0 {
		goto cD
	}
	bk = ay
	bl = Z
	bm = aa
i:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(ax == 3) != 0 {
		goto cE
	}
cF:
	iJ = m.G1
	if iJ == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iT = m.G1
	if iT == 1 {
		g = bc
		h = as
		i = bg
		j = at
		k = c
		l = E
		n = be
		o = bf
		p = ah
		q = 9
		goto a
	}
	dR = dQ
	goto aC
ci:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 20
	id = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(au)))
	ig = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(au)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(au)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(au)+4))
	x = ie
	X = ij
	av = ig
	dI = ih
	aw = ii
	goto cj
e:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = bq
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(az))) = x
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = bp
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 20
	dQ = 0
	goto v
ck:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ax = iq
	goto cl
cm:
	Y = dI
	goto cn
co:
	if Y != 0 {
		bk = av
		bl = Y
		bm = aw
		goto i
	}
	if x&3 != 0 {
		bk = av
		bl = Y
		bm = aw
		goto i
	}
	it = *(*int32)(unsafe.Add(a, uint32(x)))
	if it&31 != 12 {
		bk = av
		bl = Y
		bm = aw
		goto i
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(x+16)))
	dK = dJ & -2
	b2 = dK
	Z = dK
	aa = dJ
	goto cp
cq:
	bi = b2
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi == 19472476 {
		dM = bi
		goto cv
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(bi+52)))
	if b3 != 0 {
		bi = b3
		goto cH
	}
	b4 = b3
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn4999(m, Z, 19472476)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		bn = b4
		bo = Z
		bp = aa
		bq = 0
		goto e
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	dN = x + 20
	if aa&1 != 0 {
		goto cI
	}
	iz = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = iz
cJ:
	bj = dO
	goto cx
cI:
	dO = dN
	goto cJ
cy:
	m.StepsLeft = b - 1
	iB = Fn9347(m, bj, X)
	a = m.M
	b = m.StepsLeft
	dP = 1
	iC = m.G1
	if iC == dP {
		bn = bj
		bo = Z
		bp = aa
		bq = dP
		goto e
	}
	ay = iB
	goto cz
cA:
	if ay != 0 {
		goto d
	}
	if X == 0 {
		goto d
	}
	if X&3 != 0 {
		goto d
	}
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn5526(m, x, X)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		bn = ay
		bo = Z
		bp = aa
		bq = 2
		goto e
	}
	goto d
cD:
	dQ = base.B2i32(ay == 0)
	goto v
cE:
	m.StepsLeft = b - 1
	Fn5000(m, x, 16796398)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		bn = bk
		bo = bl
		bp = bm
		bq = 3
		goto e
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	ai = bc
	B = as + 1
	dc = dR
	aY = at + 4
	dd = be
	F = bf
	goto ai
aE:
	m.G0 = aB + 16
	m.StepsLeft = b
	return b5
}
func Fn4031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bu, bv, bw, bx, by, x, bz, bA, bB, bC, bD, bE, bF, F, A int32
	var c, aY, aZ, d, e, bG, bH, bI, bJ, bK, bL, bM, i, bN, a0, S int32
	var f, bO, bP, G, bQ, a1, aw, ax, T, ay, u, bR, a2, az, bS, a3 int32
	var bT, bU, aA, U, bV, V, bW, bX, bY, a4, bZ, a5, W, b0, g, b1 int32
	var a6, aB, B, b2, a7, b3, b4, b5, a8, j, b6, a9, ba, b7, H, bb int32
	var b8, b9, bc, X, Y, I, Z, ca, cb, cc, aC, cd, s, v, y, t int32
	var ce, aa, cf, cg, ch, J, ci, cj, ab, aD, aE, aF, ck, bd, cl, cm int32
	var cn, co, cp, aG, cq, cr, cs, ac, aH, aI, ct, cu, cv, cw, cx, cy int32
	var cz, aJ, cA, be, cB, cC, aK, cD, bf, cE, cF, bg, bh, cG, cH, cI int32
	var cJ, cK, cL, aL, cM, cN, cO, cP, cQ, K, L, N, O, cR, cS, cT int32
	var C, aM, D, ad, cU, bi, bj, aN, aO, ae, aP, cV, cW, cX, aQ, cY int32
	var h, bk, bl, af, cZ, bm, ag, w, c0, P, c1, aR, ah, aS, c2, aT int32
	var aU, aV, bn, c3, ai, Q, aj, ak, al, c4, c5, c6, aW, c7, am, an int32
	var ao, ap, aq, c8, c9, da, ar, as, at, au, av, db, dc, dd, aX, de int32
	var R, bo, bp, bq, br, bs, df, dg, dh, bt, di, dj, k, l, n, o int32
	var p, q, r, dk, dl, dm, dn, do, dp, z, dq, dr, ds int32
	_ = c9
	E = 0
	bu = m.G1
	if bu == 2 {
		goto i
	}
	F = l0
	A = l1
	c = l2
	aY = E
	aZ = E
	d = E
	e = E
j:
	bG = m.G1
	if bG == 2 {
		goto k
	}
	i = E
l:
	bN = m.G1
	if bN == 0 {
		goto m
	}
	S = aY
	f = aZ
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	T = F
	ay = A
	u = S
p:
	bR = m.G1
	if T != 0 {
		goto q
	}
	a2 = 1
r:
	az = 0
	bS = m.G1
	if base.B2i32(bS == az)|base.B2i32(i == az) != 0 {
		goto s
	}
	a3 = az
t:
	if a3 != 0 {
		goto u
	}
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	aA = T
	U = ay
x:
	bV = m.G1
	if bV == 0 {
		goto y
	}
	V = aA
z:
	bW = m.G1
	if bW|V != 0 {
		goto A
	}
	W = u >> 1
B:
	b0 = m.G1
	if b0 == 0 {
		goto C
	}
	g = W
d:
	b1 = m.G1
	if b1 == 0 {
		goto D
	}
	aB = U
	B = u
E:
	b2 = m.G1
	if b2 == 0 {
		goto F
	}
	X = g
	Y = aB
	I = B
	Z = f
G:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
	aC = X
I:
	cd = m.G1
	if cd == 0 {
		C = aC
		aM = Y
		D = I
		ad = Z
		goto e
	}
	s = aC
	v = Y
	y = I
	t = Z
b:
	ce = m.G1
	if ce != 0 {
		goto J
	}
	aa = 0
K:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(i == 3) != 0 {
		goto L
	}
	J = s
M:
	ci = m.G1
	if ci == 0 {
		goto N
	}
	ab = J
	aD = v
	aE = aa
	aF = t
O:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
Q:
	cQ = m.G1
	if cQ == 0 {
		goto R
	}
	K = ab
	L = aD
	N = aE
	O = aF
c:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 5) != 0 {
		goto S
	}
T:
	cT = m.G1
	if cT == 0 {
		goto U
	}
	C = K
	aM = L
	D = N
	ad = O
e:
	cU = m.G1
	if cU == 0 {
		goto V
	}
	bj = aM
W:
	aN = C
	aO = bj
	ae = D
	aP = ad
X:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(i == 6) != 0 {
		goto Y
	}
	aQ = aN
Z:
	cY = m.G1
	if cY == 0 {
		goto aa
	}
	h = aQ
	bk = aO
	bl = ae
	af = aP
ab:
	cZ = m.G1
	if cZ == 0 {
		goto ac
	}
	ag = bk
	w = bl
ad:
	c0 = m.G1
	if c0 == 0 {
		goto ae
	}
	P = ag
af:
	c1 = m.G1
	if c1 == 0 {
		goto ag
	}
	ah = P
	aS = af
ah:
	c2 = m.G1
	if c2 == 0 {
		goto ai
	}
	ai = ah
	Q = w
	aj = aS
	ak = d
	al = e
aj:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(i == 7) != 0 {
		goto ak
	}
	aW = aj
al:
	c7 = m.G1
	if c7 == 0 {
		goto am
	}
an:
	am = ai
	an = Q
	ao = aW
	ap = ak
	aq = al
f:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(i == 8) != 0 {
		goto ao
	}
ap:
	ar = am
	as = an
	at = ao
	au = ap
	av = aq
g:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(i == 9) != 0 {
		goto aq
	}
	aX = h
ar:
	de = m.G1
	if de == 0 {
		goto as
	}
	R = aX
	bo = ar
	bp = as
	bq = at
	br = au
	bs = av
at:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(i == 10) != 0 {
		goto au
	}
	bt = c
av:
	di = m.G1
	if di == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	bA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	F = bz
	A = bF
	c = bA
	aY = bB
	aZ = bC
	d = bD
	e = bE
	goto j
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = r
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = q
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 28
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
	i = bM
	goto l
m:
	a0 = 2
	S = a0
	f = base.B2i32(uint32(a0) <= uint32(F))
	goto n
o:
	if f != 0 {
		ab = F
		aD = A
		aE = S
		aF = f
		goto O
	}
	if F != 0 {
		goto ax
	}
	G = S
ay:
	bQ = base.B2i32(c == 0)
	if c == 0 {
		K = bQ
		L = A
		N = G
		O = f
		goto c
	}
	a1 = c & 3
	if a1 != 0 {
		K = a1
		L = A
		N = G
		O = f
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = aw & 2048
	if ax != 0 {
		K = aw
		L = ax
		N = G
		O = f
		goto c
	}
	T = base.B2i32(aw&16415 != 16389)
	ay = ax
	u = G
	goto p
ax:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	G = bP
	goto ay
q:
	a2 = bR
	goto r
s:
	a3 = a2
	goto t
u:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		k = T
		l = ay
		n = u
		o = f
		p = d
		q = e
		r = 0
		goto a
	}
	goto v
w:
	aA = -1
	U = base.B2i32(u == 2)
	goto x
y:
	if U != 0 {
		g = aA
		goto d
	}
	V = base.B2i32(u&1 == 0)
	goto z
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(i == 1) != 0 {
		goto az
	}
	a5 = V
aA:
	W = a5
	goto B
az:
	m.StepsLeft = b - 1
	bY = Fn7322(m, u)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	bZ = m.G1
	if bZ == a4 {
		k = V
		l = U
		n = u
		o = f
		p = d
		q = e
		r = a4
		goto a
	}
	a5 = bY
	goto aA
C:
	if W != 0 {
		g = W
		goto d
	}
	m.StepsLeft = b
	return 2
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = a6 & 8192
	B = a6
	goto E
F:
	if aB == 0 {
		goto aB
	}
	b5 = base.B2i32(B&4161536 != 32768)
	if B&4161536 != 32768 {
		s = g
		v = b5
		y = B
		t = f
		goto b
	}
	a8 = c + 12
aC:
	j = *(*int32)(unsafe.Add(a, uint32(a8)))
	b6 = base.B2i32(j == 0)
	if j == 0 {
		s = g
		v = b6
		y = j
		t = f
		goto b
	}
	a9 = j & 3
	if a9 != 0 {
		s = g
		v = a9
		y = j
		t = f
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	b7 = base.B2i32(ba&31 != 7)
	if ba&31 != 7 {
		s = g
		v = b7
		y = j
		t = f
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[49]))
	bb = *(*int32)(unsafe.Add(a, uint32(j+4)))
	b8 = base.B2i32(H != bb)
	if H != bb {
		s = g
		v = b8
		y = j
		t = H
		goto b
	}
	b9 = base.B2i32(g == 1)
	if g == 1 {
		aN = g
		aO = b9
		ae = j
		aP = H
		goto X
	}
	bc = base.B2i32(1 < g)
	X = g - bc
	Y = bc
	I = j
	Z = H
	goto G
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b3 = base.B2i32(a7 != 1)
	if a7 != 1 {
		s = g
		v = b3
		y = B
		t = f
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a8 = b4
	goto aC
H:
	m.StepsLeft = b - 1
	cb = Fn4069(m, I, X)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		k = X
		l = Y
		n = I
		o = Z
		p = d
		q = e
		r = 2
		goto a
	}
	aC = cb
	goto I
J:
	aa = y
	goto K
L:
	m.StepsLeft = b - 1
	cg = Fn4069(m, c, s)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		k = s
		l = v
		n = aa
		o = t
		p = d
		q = e
		r = 3
		goto a
	}
	J = cg
	goto M
N:
	cj = base.B2i32(J != c)
	if J != c {
		C = J
		aM = cj
		D = aa
		ad = t
		goto e
	}
	m.StepsLeft = b
	return 2
P:
	bd = 0
	cl = m.G1
	if cl == 2 {
		goto aD
	}
	ac = ab
	aH = bd
	aI = 1
aE:
	ct = m.G1
	if ct == 2 {
		goto aF
	}
	aJ = bd
aG:
	cA = m.G1
	be = 0
	if base.B2i32(cA == be)|base.B2i32(aJ == be) != 0 {
		goto aH
	}
	aK = ac
aI:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(aJ == 1) != 0 {
		goto aJ
	}
aK:
	cF = m.G1
	if cF == 0 {
		goto aL
	}
aM:
	cP = m.G1
	if cP == 1 {
		k = ab
		l = aD
		n = aE
		o = aF
		p = d
		q = e
		r = 4
		goto a
	}
	goto Q
aD:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 12
	cp = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(aG)))
	cr = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ac = cq
	aH = cr
	aI = cs
	goto aE
h:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = bh
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bg
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aI
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	goto aM
aF:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aJ = cz
	goto aG
aH:
	m.StepsLeft = b - 1
	cB = Fn10703(m, ac, aH, aI)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		bg = ac
		bh = 0
		goto h
	}
	aK = cB
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5130(m, aK)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cE = m.G1
	if cE == bf {
		bg = aK
		bh = bf
		goto h
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn5100(m, c)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		k = K
		l = L
		n = N
		o = O
		p = d
		q = e
		r = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bi = base.B2i32(C != D)
	if C != D {
		h = C
		bk = bi
		bl = D
		af = ad
		goto ab
	}
	bj = bi
	goto W
Y:
	m.StepsLeft = b - 1
	cW = Fn3956(m, c, ae)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		k = aN
		l = aO
		n = ae
		o = aP
		p = d
		q = e
		r = 6
		goto a
	}
	aQ = cW
	goto Z
aa:
	m.StepsLeft = b
	return aQ
ac:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = bm & 8192
	w = bm
	goto ad
ae:
	if ag != 0 {
		R = h
		bo = ag
		bp = w
		bq = af
		br = d
		bs = e
		goto at
	}
	P = base.B2i32(h == 0)
	goto af
ag:
	if P != 0 {
		ar = P
		as = w
		at = af
		au = d
		av = e
		goto g
	}
	aR = h & 3
	if aR|w&2048 != 0 {
		ar = P
		as = w
		at = aR
		au = d
		av = e
		goto g
	}
	ah = w & 16781312
	aS = aR
	goto ah
ai:
	if ah != 0 {
		am = ah
		an = w
		ao = aS
		ap = d
		aq = e
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aU = h + 16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV <= aT {
		am = aU
		an = aT
		ao = aV
		ap = d
		aq = e
		goto f
	}
	bn = h + 20
	c3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	ai = aU
	Q = aT
	aj = aV
	ak = c3
	al = bn
	goto aj
ak:
	m.StepsLeft = b - 1
	c5 = Fn5718(m, ak, Q, 4, aj)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		k = h
		l = ai
		n = Q
		o = aj
		p = ak
		q = al
		r = 7
		goto a
	}
	aW = c5
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(ai))) = Q
	*(*int32)(unsafe.Add(a, uint32(al))) = aW
	goto an
ao:
	m.StepsLeft = b - 1
	c9 = Fn7517(m, h)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		k = h
		l = am
		n = an
		o = ao
		p = ap
		q = aq
		r = 8
		goto a
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	dc = Fn3956(m, c, h)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		k = h
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = 9
		goto a
	}
	aX = dc
	goto ar
as:
	m.StepsLeft = b
	return aX
au:
	m.StepsLeft = b - 1
	dg = Fn3956(m, c, R)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		k = R
		l = bo
		n = bp
		o = bq
		p = br
		q = bs
		r = 10
		goto a
	}
	bt = dg
	goto av
aw:
	dj = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = dj & -4161537
	m.StepsLeft = b
	return bt
}
func Fn4124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, ap, aq, ar, as, at, q, au, av, aw, ax, ay, az, n, c, u int32
	var o, G, X, aA, aB, aC, aD, aE, aF, aG, e, aH, aI, Y, v, d int32
	var aJ, t, aK, Z, aL, w, H, aM, aa, ab, aN, aO, ac, I, aP, aQ int32
	var x, aR, ad, aS, aT, r, f, aU, aV, ae, g, af, ag, aW, aX, y int32
	var aY, aZ, a0, ah, a1, a2, z, a3, a4, a5, p, a6, ai, J, K, a7 int32
	var a8, A, a9, ba, bb, aj, L, N, bc, bd, B, be, bf, bg, ak, O int32
	var P, bh, bi, C, D, bj, bk, bl, al, am, Q, R, bm, bn, E, F int32
	var bo, bp, bq, S, T, an, ao, br, bs, U, V, bt, bu, bv, h, i int32
	var j, k, l, bw, bx, by, bz, bA, bB, s, bC, bD, bE int32
	W = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	n = l0
	c = l1
	u = l2
	o = l3
	G = l4
	X = W
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	e = W
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	v = G
	d = X
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	t = v
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	w = n
	H = t
m:
	aM = m.G1
	aa = 0
	if base.B2i32(aM == aa)|base.B2i32(e == aa) != 0 {
		goto n
	}
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	ac = w
	I = H
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	x = ac
s:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	r = x
	f = I
b:
	aU = m.G1
	aV = m.G1
	if aV != 0 {
		goto w
	}
	ae = int32(uint32(o)>>4) & 7
	g = ae
	af = base.B2i32(uint32(ae-1) < 2)
x:
	if af != 0 {
		goto y
	}
	ag = 1
z:
	if ag == 0 {
		p = r
		goto c
	}
	aW = m.G1
	if aW == 0 {
		goto A
	}
	y = r
B:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	ah = y
F:
	a1 = m.G1
	if a1 == 0 {
		goto G
	}
	z = ah
H:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
J:
	a5 = m.G1
	if a5 == 0 {
		goto K
	}
	p = z
c:
	a6 = m.G1
	if a6 == 0 {
		goto L
	}
	ai = p
	J = g
	K = f
M:
	a7 = m.G1
	if a7 == 0 {
		goto N
	}
	A = ai
O:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	bb = m.G1
	if bb == 0 {
		goto R
	}
	aj = A
	L = J
	N = K
S:
	bc = m.G1
	if bc == 0 {
		goto T
	}
	B = aj
U:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
W:
	bg = m.G1
	if bg == 0 {
		goto X
	}
	ak = B
	O = L
	P = N
Y:
	bh = m.G1
	if bh == 0 {
		goto Z
	}
	C = ak
	D = c
aa:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bl = m.G1
	if bl == 0 {
		goto ad
	}
	al = C
	am = D
	Q = O
	R = P
ae:
	bm = m.G1
	if bm == 0 {
		goto af
	}
	E = al
	F = am
ag:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 7) != 0 {
		goto ah
	}
ai:
	bq = m.G1
	if bq == 0 {
		goto aj
	}
	S = E
	T = F
	an = Q
	ao = R
ak:
	br = m.G1
	if br == 0 {
		goto al
	}
	U = S
	V = T
am:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
ao:
	bv = m.G1
	if bv == 0 {
		goto ap
	}
	m.StepsLeft = b
	return
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+16))
	az = *(*int32)(unsafe.Add(a, uint32(q)+20))
	n = au
	c = av
	u = aw
	o = ax
	G = ay
	X = az
	goto e
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = l
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = d
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 24
	m.StepsLeft = b
	return
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = aG
	goto g
h:
	aI = m.G0
	Y = aI + -64
	m.G0 = Y
	v = (G ^ -1) & o
	d = Y
	goto i
j:
	if v != 0 {
		ai = n
		J = o
		K = v
		goto M
	}
	t = o & 3
	goto k
l:
	switch t {
	case 0:
	default:
		r = n
		f = t
		goto b
	case 3:
		ac = n
		I = t
		goto q
	}
	Z = base.B2i32(uint32(n) < 2)
	if uint32(n) < 2 {
		r = n
		f = Z
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, _consts[31]))
	w = aL
	H = Z
	goto m
n:
	ab = 0
	m.StepsLeft = b - 1
	Fn4959(m, w, 16902581, ab)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		h = w
		i = c
		j = o
		k = H
		l = ab
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aQ = *(*int32)(unsafe.Add(a, _consts[31]))
	x = aQ
	goto s
t:
	m.StepsLeft = b - 1
	Fn4959(m, x, 16830050, 0)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aS = m.G1
	if aS == ad {
		h = x
		i = c
		j = o
		k = I
		l = ad
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	g = o
	af = f
	goto x
y:
	ag = aU
	goto z
A:
	switch g {
	case 0:
	default:
		ah = r
		goto F
	case 4:
		p = r
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, _consts[31]))
	y = aX
	goto B
C:
	m.StepsLeft = b - 1
	Fn4959(m, y, 16902556, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		h = y
		i = c
		j = g
		k = f
		l = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	a2 = *(*int32)(unsafe.Add(a, _consts[31]))
	z = a2
	goto H
I:
	m.StepsLeft = b - 1
	Fn4959(m, z, 16830028, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		h = z
		i = c
		j = g
		k = f
		l = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if c == 0 {
		aj = p
		L = g
		N = f
		goto S
	}
	if c < 0 {
		ak = p
		O = g
		P = f
		goto Y
	}
	if uint32(c) <= uint32(int32(uint32(u)>>3)) {
		al = p
		am = c
		Q = g
		R = f
		goto ae
	}
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(c)*base.I64_extend_i32_u(p))>>32)) != 0 {
		S = p
		T = c
		an = g
		ao = f
		goto ak
	}
	m.G0 = d - -64
	m.StepsLeft = b
	return
N:
	a8 = *(*int32)(unsafe.Add(a, _consts[31]))
	A = a8
	goto O
P:
	m.StepsLeft = b - 1
	Fn4959(m, A, 16902710, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		h = A
		i = c
		j = J
		k = K
		l = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	bd = *(*int32)(unsafe.Add(a, _consts[31]))
	B = bd
	goto U
V:
	m.StepsLeft = b - 1
	Fn4959(m, B, 16784247, d)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		h = B
		i = c
		j = L
		k = N
		l = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	bi = *(*int32)(unsafe.Add(a, _consts[31]))
	C = bi
	D = d + 16
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4959(m, C, 16784225, D)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		h = C
		i = D
		j = O
		k = P
		l = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = u
	bn = *(*int32)(unsafe.Add(a, _consts[31]))
	E = bn
	F = d + 48
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4959(m, E, 16784206, F)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		h = E
		i = F
		j = Q
		k = R
		l = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T
	bs = *(*int32)(unsafe.Add(a, _consts[31]))
	U = bs
	V = d + 32
	goto am
an:
	m.StepsLeft = b - 1
	Fn4959(m, U, 16784269, V)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		h = U
		i = V
		j = an
		k = ao
		l = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4484(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bk, bl, bm, bn, bo, G, bp, bq, br, bs, d, aC, aD, aE, bt int32
	var bu, bv, bw, bx, by, bz, f, bA, X, bB, x, bC, Y, bD, bE, aF int32
	var H, bF, Z, aG, bG, bH, aa, aH, bI, bJ, ab, aI, bK, bL, aJ, I int32
	var bM, ac, ad, ae, aK, p, y, z, g, bN, aL, aM, bO, A, B, bP int32
	var aN, bQ, aO, bR, bS, af, bT, J, bU, bV, bW, bX, bY, bZ, aP, b0 int32
	var b1, K, ag, b2, b3, b4, b5, b6, b7, b8, b9, aQ, ca, cb, aR, cc int32
	var cd, ce, cf, cg, ch, ci, aS, cj, ck, cl, aT, aU, cm, n, cn, co int32
	var aV, aW, ah, ai, cp, cq, cr, aj, cs, o, aX, e, ct, cu, C, cv int32
	var aY, cw, cx, cy, ak, cz, L, cA, al, cB, cC, cD, cE, cF, N, cG int32
	var cH, cI, cJ, O, am, an, ao, cK, cL, cM, cN, cO, cP, cQ, cR, aZ int32
	var a0, cS, cT, a1, cU, cV, cW, cX, cY, cZ, c0, P, c1, c2, c3, a2 int32
	var c4, Q, c5, D, c6, c7, E, c8, a3, c9, da, db, ap, dc, R, dd int32
	var aq, de, df, dg, dh, di, S, dj, dk, dl, dm, T, ar, as, at, dn int32
	var do, dp, dq, dr, ds, dt, du, a4, a5, dv, dw, a6, dx, dy, dz, dA int32
	var dB, dC, dD, U, dE, dF, dG, a7, dH, a8, q, dI, dJ, a9, ba, dK int32
	var r, au, dL, s, dM, dN, bb, dO, dP, V, av, aw, ax, dQ, dR, dS int32
	var ay, dT, t, bc, u, bd, dU, be, bf, dV, v, az, dW, w, dX, dY int32
	var bg, dZ, d0, aA, bh, aB, bi, d1, d2, d3, bj, c, d4, h, i, j int32
	var k, l, d5, d6, d7, d8, d9, ea, W, eb, ec, ed int32
	F = 0
	bk = m.G1
	if bk == 2 {
		goto j
	}
	d = l0
	aC = F
	aD = F
	aE = F
k:
	bt = m.G1
	if bt == 2 {
		goto l
	}
	f = F
m:
	bA = m.G1
	if bA != 0 {
		goto n
	}
	X = base.B2i32(d == 0)
o:
	bB = m.G1
	if bB == 0 {
		goto p
	}
	p = d
	y = aC
	z = X
	g = aE
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	A = y
	B = z
s:
	bP = m.G1
	if A != 0 {
		goto t
	}
	aN = 1
u:
	if aN != 0 {
		goto v
	}
	J = A
w:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	n = p
y:
	cn = m.G1
	if cn == 0 {
		goto z
	}
	ah = J
	ai = B
A:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	aj = n
C:
	cs = m.G1
	if cs == 0 {
		goto D
	}
	o = aj
	aX = ah
	e = ai
E:
	ct = m.G1
	if ct == 0 {
		goto F
	}
	C = aX
G:
	cv = m.G1
	if C != 0 {
		goto H
	}
	aY = 1
I:
	if aY != 0 {
		goto J
	}
	L = C
K:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	Q = L
M:
	c5 = m.G1
	if c5 != 0 {
		goto N
	}
	D = base.B2i32(Q != 2)
O:
	c6 = m.G1
	if c6 == 0 {
		goto P
	}
	E = Q
Q:
	c8 = m.G1
	if E != 0 {
		goto R
	}
	a3 = 1
S:
	if a3 != 0 {
		goto T
	}
	R = E
U:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
	a8 = R
W:
	q = a8
X:
	dI = m.G1
	if dI == 0 {
		goto Y
	}
	V = o
	av = q
	aw = e
	ax = D
Z:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
	ay = V
ab:
	dT = m.G1
	if dT == 0 {
		goto ac
	}
	t = ay
	bc = av
	u = aw
	bd = ax
ad:
	dU = m.G1
	if dU == 0 {
		goto ae
	}
	aA = t
	bh = bc
	aB = u
	bi = bd
af:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
	bj = aB
ah:
	c = bj
a:
	d4 = m.G1
	if d4 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	br = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = bp
	aC = bs
	aD = bq
	aE = br
	goto k
b:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = l
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(W))) = h
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = k
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	m.StepsLeft = b
	return 0
l:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	f = bz
	goto m
n:
	X = aD
	goto o
p:
	if X|d&3 != 0 {
		goto aj
	}
	ae = d
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	p = ae
	y = aK
	z = -1
	g = aK&31 - 5
	goto q
aj:
	if d&255 != 14 {
		c = -1
		goto a
	}
	x = 0
	bC = m.G0
	Y = bC - 16
	if d == x {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD&31 != 20 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ad = bE
d:
	ae = ad
	goto ak
c:
	if 44799 < uint32(d) {
		goto al
	}
	aF = 8
am:
	H = int32(uint32(d) >> (uint(aF) % 32))
	if H == 0 {
		ac = x
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(bF) <= uint32(H) {
		ac = x
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = Z
	aG = Z + 20
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if bG&1 == 0 {
		goto an
	}
	aa = aG
ao:
	aH = int32(uint32(H) >> 9)
	bI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(bI) <= uint32(aH) {
		I = x
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(bJ+aH<<2)))
	if ab == 0 {
		I = x
		goto f
	}
	aI = ab + 20
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ab+16))))
	if bK&1 == 0 {
		goto ap
	}
	aJ = aI
aq:
	I = aJ + H&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = Y + 12
	if I == 0 {
		goto ar
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I+4)))
	ac = bM
e:
	ad = ac
	goto d
al:
	aF = 12
	goto am
an:
	bH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aa = bH
	goto ao
ap:
	bL = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bL
	goto aq
ar:
	ad = 0
	goto d
r:
	switch g {
	case 0, 1, 15:
	default:
		c = z
		goto a
	case 6:
		o = p
		aX = y
		e = z
		goto E
	case 7:
		t = p
		bc = y
		u = z
		bd = g
		goto ad
	}
	aL = 127
	aM = int32(uint32(y)>>22) & aL
	if aM != aL {
		c = aM
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[54]))
	A = bO
	B = 0
	goto s
t:
	aN = bP
	goto u
v:
	bQ = m.G1
	aO = 0
	if base.B2i32(bQ == aO)|base.B2i32(f == aO) != 0 {
		goto as
	}
	af = A
at:
	bT = m.G1
	if bT == 0 {
		goto au
	}
av:
	J = af
	goto w
as:
	m.StepsLeft = b - 1
	bR = Fn9860(m, 16862812, 8)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		h = p
		i = A
		j = B
		k = g
		l = 0
		goto b
	}
	af = bR
	goto at
au:
	*(*int32)(unsafe.Add(a, _consts[54])) = af
	goto av
x:
	bV = m.G1
	if bV == 2 {
		goto aw
	}
	K = p
	ag = J
ax:
	b2 = m.G1
	b3 = m.G1
	if b3 == 2 {
		goto ay
	}
	aQ = 0
az:
	if base.B2i32(b2 == 0)|base.B2i32(aQ == 0) != 0 {
		goto aA
	}
	aR = K
aB:
	cc = m.G1
	if cc == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aU = 1
	cm = m.G1
	if cm == aU {
		h = p
		i = J
		j = B
		k = g
		l = aU
		goto b
	}
	n = aT
	goto y
aw:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	K = b0
	ag = b1
	goto ax
aD:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = K
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ag
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	aT = 0
	goto g
ay:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aQ = b9
	goto az
aA:
	m.StepsLeft = b - 1
	ca = Fn10545(m, K, ag, 2)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto aD
	}
	aR = ca
	goto aB
aC:
	aT = aR
	goto g
z:
	co = base.B2i32(n == 2)
	if n == 2 {
		c = B
		goto a
	}
	aV = 0
	aW = base.B2i32(n&1 == aV)
	if aW != aV {
		ah = co
		ai = aW
		goto A
	}
	m.StepsLeft = b
	return n >> 1
B:
	m.StepsLeft = b - 1
	cq = Fn7322(m, n)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		h = n
		i = ah
		j = ai
		k = g
		l = 2
		goto b
	}
	aj = cq
	goto C
D:
	m.StepsLeft = b
	return aj
F:
	cu = *(*int32)(unsafe.Add(a, _consts[55]))
	C = cu
	goto G
H:
	aY = cv
	goto I
J:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 3) != 0 {
		goto aE
	}
	ak = C
aF:
	cz = m.G1
	if cz == 0 {
		goto aG
	}
aH:
	L = ak
	goto K
aE:
	m.StepsLeft = b - 1
	cx = Fn9860(m, 16862143, 17)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		h = o
		i = C
		j = e
		k = g
		l = 3
		goto b
	}
	ak = cx
	goto aF
aG:
	*(*int32)(unsafe.Add(a, _consts[55])) = ak
	goto aH
L:
	al = 0
	cB = m.G1
	if cB == 2 {
		goto aI
	}
	O = o
	am = L
	an = al
	ao = al
aJ:
	cK = m.G1
	cL = m.G1
	if cL == 2 {
		goto aK
	}
	aZ = al
aL:
	if base.B2i32(cK == 0)|base.B2i32(aZ == 0) != 0 {
		goto aM
	}
	a1 = O
aN:
	cU = m.G1
	if cU == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c4 = m.G1
	if c4 == 1 {
		h = o
		i = L
		j = e
		k = g
		l = 4
		goto b
	}
	Q = a2
	goto M
aI:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	cH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cG
	am = cH
	an = cI
	ao = cJ
	goto aJ
aP:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ao
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	a2 = 0
	goto h
aK:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aZ = cR
	goto aL
aM:
	a0 = 1
	m.StepsLeft = b - 1
	cS = Fn10770(m, O, am, an, ao, a0)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == a0 {
		goto aP
	}
	a1 = cS
	goto aN
aO:
	a2 = a1
	goto h
N:
	D = g
	goto O
P:
	if D != 0 {
		q = Q
		goto X
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[56]))
	E = c7
	goto Q
R:
	a3 = c8
	goto S
T:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 5) != 0 {
		goto aQ
	}
	ap = E
aR:
	dc = m.G1
	if dc == 0 {
		goto aS
	}
aT:
	R = ap
	goto U
aQ:
	m.StepsLeft = b - 1
	da = Fn9860(m, 16862125, 17)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		h = o
		i = E
		j = e
		k = D
		l = 5
		goto b
	}
	ap = da
	goto aR
aS:
	*(*int32)(unsafe.Add(a, _consts[56])) = ap
	goto aT
V:
	aq = 0
	de = m.G1
	if de == 2 {
		goto aU
	}
	T = o
	ar = R
	as = aq
	at = aq
aV:
	dn = m.G1
	do = m.G1
	if do == 2 {
		goto aW
	}
	a4 = aq
aX:
	if base.B2i32(dn == 0)|base.B2i32(a4 == 0) != 0 {
		goto aY
	}
	a6 = T
aZ:
	dx = m.G1
	if dx == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dH = m.G1
	if dH == 1 {
		h = o
		i = R
		j = e
		k = D
		l = 6
		goto b
	}
	a8 = a7
	goto W
aU:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(S)))
	dk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = dj
	ar = dk
	as = dl
	at = dm
	goto aV
a1:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = at
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	a7 = 0
	goto i
aW:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	a4 = du
	goto aX
aY:
	a5 = 1
	m.StepsLeft = b - 1
	dv = Fn10770(m, T, ar, as, at, a5)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == a5 {
		goto a1
	}
	a6 = dv
	goto aZ
a0:
	a7 = a6
	goto i
Y:
	if q == 0 {
		c = e
		goto a
	}
	if q&3 != 0 {
		c = e
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if dJ&31 != 12 {
		c = e
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if a9&-2 != 19357168 {
		c = e
		goto a
	}
	ba = q + 20
	if a9&1 == 0 {
		goto a2
	}
	r = ba
a3:
	au = 0
	if r != 0 {
		goto a4
	}
	s = au
a5:
	dM = *(*int32)(unsafe.Add(a, _consts[20]))
	if s < dM {
		goto a6
	}
	bb = au
a7:
	if bb != r {
		c = e
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(r+68)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO&16777215<<4)+uint32(_consts[57])))
	if dP != 0 {
		c = s
		goto a
	}
	V = r
	av = s
	aw = s
	ax = au
	goto Z
a2:
	dK = *(*int32)(unsafe.Add(a, uint32(ba)))
	r = dK
	goto a3
a4:
	dL = *(*int32)(unsafe.Add(a, uint32(r+68)))
	s = dL & 16777215
	goto a5
a6:
	dN = *(*int32)(unsafe.Add(a, uint32(s<<4)+uint32(_consts[21])))
	bb = dN
	goto a7
aa:
	m.StepsLeft = b - 1
	dR = Fn4483(m, V)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		h = V
		i = av
		j = aw
		k = ax
		l = 7
		goto b
	}
	ay = dR
	goto ab
ac:
	m.StepsLeft = b
	return ay
ae:
	be = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if be&-2 != 19357168 {
		c = u
		goto a
	}
	if t == 0 {
		c = u
		goto a
	}
	if t&3 != 0 {
		c = u
		goto a
	}
	bf = t + 20
	if be&1 == 0 {
		goto a8
	}
	v = bf
a9:
	az = 0
	if v != 0 {
		goto ba
	}
	w = az
bb:
	dX = *(*int32)(unsafe.Add(a, _consts[20]))
	if w < dX {
		goto bc
	}
	bg = az
bd:
	if bg != v {
		c = u
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(v+68)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ&16777215<<4)+uint32(_consts[57])))
	if d0 != 0 {
		c = w
		goto a
	}
	aA = v
	bh = w
	aB = w
	bi = az
	goto af
a8:
	dV = *(*int32)(unsafe.Add(a, uint32(bf)))
	v = dV
	goto a9
ba:
	dW = *(*int32)(unsafe.Add(a, uint32(v+68)))
	w = dW & 16777215
	goto bb
bc:
	dY = *(*int32)(unsafe.Add(a, uint32(w<<4)+uint32(_consts[21])))
	bg = dY
	goto bd
ag:
	m.StepsLeft = b - 1
	d2 = Fn4483(m, aA)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		h = aA
		i = bh
		j = aB
		k = bi
		l = 8
		goto b
	}
	bj = d2
	goto ah
ai:
	m.StepsLeft = b
	return c
}
func Fn4493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, cI, cJ, cK, cL, cM, t, cN, cO, cP, cQ, cR, cS, cT, cU, B int32
	var u, K, f, bg, bh, bi, bj, cV, cW, cX, cY, cZ, c0, c1, e, c2 int32
	var c3, bk, bl, bm, bn, ap, n, L, C, c4, bo, aq, c5, c6, c7, c8 int32
	var c9, ar, da, db, dc, R, as, bp, dd, de, df, dg, dh, di, dj, bq int32
	var dk, dl, D, dm, br, dn, do, at, dp, dq, dr, ds, dt, du, dv, au int32
	var dw, dx, dy, bs, dz, v, dA, dB, av, dC, dD, g, dE, bt, dF, S int32
	var w, dG, dH, dI, T, dJ, bu, A, U, dK, bv, bw, aw, dL, ax, dM int32
	var dN, dO, dP, dQ, ay, dR, dS, dT, x, bx, by, dU, dV, dW, dX, dY int32
	var dZ, d0, az, d1, bz, d2, bA, d3, V, E, d4, bB, d5, d6, r, d7 int32
	var d8, d9, bC, aA, ea, bD, eb, ec, bE, bF, bG, bH, ed, ee, ef, eg int32
	var eh, ei, aB, ej, ek, el, aC, em, d, en, eo, W, ep, X, eq, er int32
	var es, et, eu, N, ev, ew, ex, ey, ez, aD, aE, O, bI, bJ, eA, eB int32
	var eC, eD, eE, eF, eG, aF, eH, eI, aG, bK, eJ, aH, bL, Y, eK, eL int32
	var Z, eM, bM, bN, eN, eO, aI, eP, eQ, eR, eS, aJ, eT, eU, bO, eV int32
	var bP, eW, bQ, bR, bS, eX, eY, eZ, e0, e1, e2, P, e3, e4, e5, bT int32
	var e6, c, e7, e8, e9, aa, o, fa, aK, fb, fc, fd, fe, ff, aL, fg int32
	var fh, fi, ab, bU, bV, fj, fk, fl, fm, fn, fo, fp, aM, fq, fr, p int32
	var aN, fs, ft, ac, F, aO, fu, bW, fv, fw, aP, fx, ad, aQ, fy, fz int32
	var bX, fA, bY, fB, bZ, b0, b1, fC, fD, fE, fF, fG, fH, aR, fI, fJ int32
	var fK, b2, fL, ae, fM, fN, fO, fP, fQ, fR, aS, fS, fT, fU, af, aT int32
	var ag, fV, fW, fX, fY, fZ, f0, f1, aU, f2, b3, f3, f4, f5, b4, f6 int32
	var f7, b5, f8, f9, ga, gb, gc, gd, aV, ge, gf, gg, b6, gh, b7, gi int32
	var y, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, aW, gw, gx int32
	var gy, gz, gA, gB, gC, gD, b8, gE, gF, gG, gH, gI, gJ, gK, b9, gL int32
	var gM, gN, gO, gP, gQ, gR, gS, gT, G, gU, gV, gW, gX, gY, H, gZ int32
	var g0, g1, g2, g3, g4, s, ca, cb, ah, aX, ai, g5, g6, g7, g8, g9 int32
	var ha, hb, aY, hc, aZ, hd, cc, cd, aj, a0, he, a1, a2, a3, ce, hf int32
	var Q, ak, al, am, an, hg, cf, hh, hi, a4, hj, a5, a6, a7, a8, a9 int32
	var hk, hl, cg, hm, hn, ch, ci, cj, ck, cl, cm, ho, hp, hq, hr, hs int32
	var ht, I, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, ba, hG int32
	var hH, hI, hJ, hK, hL, hM, hN, cn, hO, hP, hQ, hR, hS, hT, hU, co int32
	var hV, hW, hX, hY, hZ, h0, h1, bb, bc, bd, be, h2, h3, h4, cp, q int32
	var h5, h6, cq, h7, h8, cr, cs, ct, cu, h9, cv, ia, ib, ic, id, ie int32
	var cw, ig, ih, bf, ao, ii, ij, ik, il, im, in, io, cx, ip, iq, cy int32
	var ir, cz, is, it, iu, iv, iw, ix, iy, iz, cA, iA, iB, iC, iD, iE int32
	var h, i, j, k, l, iF, iG, iH, iI, iJ, iK, z, iL, iM, iN int32
	var cB, cC, cD, cE, cF, cG, cH int64
	_, _ = f5, hl
	J = 0
	cI = m.G1
	if cI == 2 {
		goto u
	}
	B = l0
	u = l1
	K = l2
	f = l3
	bg = J
	bh = J
	bi = J
	bj = J
v:
	cV = m.G1
	if cV == 2 {
		goto w
	}
	e = J
x:
	c2 = m.G1
	if c2 == 0 {
		goto y
	}
	ap = bg
	n = bh
	L = bi
	C = bj
z:
	c4 = m.G1
	bo = 0
	if base.B2i32(c4 == bo)|base.B2i32(e == bo) != 0 {
		goto A
	}
	v = ap
B:
	dA = m.G1
	if dA == 0 {
		goto C
	}
D:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
	g = K
F:
	dE = m.G1
	if dE == 0 {
		goto G
	}
	S = B
	w = L
H:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	T = S
J:
	dJ = m.G1
	if dJ == 0 {
		goto K
	}
	A = T
	U = v
L:
	dK = m.G1
	if dK == 0 {
		goto M
	}
	aw = U
N:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
	d = aw
P:
	en = m.G1
	if en == 0 {
		goto Q
	}
	W = A
R:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	c = W
T:
	e7 = m.G1
	if e7 == 0 {
		goto U
	}
	aa = g
	o = w
V:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
	ae = aa
X:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
	b7 = ae
Z:
	gi = m.G1
	if gi != 0 {
		goto aa
	}
	y = base.B2i32(c == 0)
ab:
	gj = m.G1
	if gj == 0 {
		goto ac
	}
ad:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
b:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 8) != 0 {
		goto af
	}
ag:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(e == 9) != 0 {
		goto ah
	}
ai:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(e == 10) != 0 {
		goto aj
	}
ak:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(e == 11) != 0 {
		goto al
	}
am:
	h1 = m.G1
	if h1 == 0 {
		goto an
	}
ao:
	bb = c
	bc = y
	bd = d
	be = o
e:
	h2 = m.G1
	if h2 == 0 {
		goto ap
	}
	cr = bb
	cs = bc
	ct = bd
	cu = be
aq:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(e == 12) != 0 {
		goto ar
	}
as:
	iE = m.G1
	if iE == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 32
	cM = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	cO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	B = cN
	u = cU
	K = cO
	f = cP
	bg = cQ
	bh = cR
	bi = cS
	bj = cT
	goto v
a:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = l
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = C
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 32
	m.StepsLeft = b
	return 0
w:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	e = c1
	goto x
y:
	c3 = m.G0
	bk = c3 + -64
	m.G0 = bk
	bl = 4
	bm = u << (uint(bl) % 32)
	bn = bm + B
	ap = bm
	n = bk
	L = bn + bl
	C = bn
	goto z
A:
	aq = 0
	c5 = m.G1
	if c5 == 2 {
		goto au
	}
	R = K
	as = aq
	bp = aq
av:
	dd = m.G1
	if dd == 2 {
		goto aw
	}
	bq = aq
ax:
	dk = m.G1
	if dk == 0 {
		goto ay
	}
	D = bp
az:
	dm = m.G1
	br = 0
	if base.B2i32(dm == br)|base.B2i32(bq == br) != 0 {
		goto aA
	}
	at = as
aB:
	dp = m.G1
	if dp == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dz = m.G1
	if dz == 1 {
		h = B
		i = K
		j = ap
		k = L
		l = 0
		goto a
	}
	v = bs
	goto B
au:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(ar)))
	db = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	R = da
	as = dc
	bp = db
	goto av
aD:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(au))) = R
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = as
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	bs = 0
	goto f
aw:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bq = dj
	goto ax
ay:
	m.StepsLeft = b - 1
	dl = Fn12576(m, R)
	a = m.M
	b = m.StepsLeft
	D = dl + 1
	goto az
aA:
	m.StepsLeft = b - 1
	dn = Fn5695(m, D)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aD
	}
	at = dn
	goto aB
aC:
	if D == 0 {
		goto g
	}
	if D == 0 {
		goto g
	}
	base.MemoryCopy(m, at, R, D)
g:
	bs = at
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(L))) = v
	goto D
E:
	av = 1
	m.StepsLeft = b - 1
	dC = Fn5534(m, av, 76)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == av {
		h = B
		i = K
		j = v
		k = L
		l = av
		goto a
	}
	g = dC
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	bt = C + 8
	*(*int32)(unsafe.Add(a, uint32(bt))) = g
	dF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[58])))
	S = dF
	w = bt
	goto H
I:
	m.StepsLeft = b - 1
	dH = Fn9301(m, S, v, u)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		h = S
		i = g
		j = v
		k = w
		l = 2
		goto a
	}
	T = dH
	goto J
K:
	if T != 0 {
		cr = T
		cs = g
		ct = v
		cu = w
		goto aq
	}
	bu = *(*int32)(unsafe.Add(a, _consts[59]))
	A = bu
	U = base.B2i32(bu == 0)
	goto L
M:
	if U != 0 {
		bb = A
		bc = g
		bd = U
		be = w
		goto e
	}
	m.StepsLeft = b - 1
	bv = Fn3917(m, A, u)
	a = m.M
	b = m.StepsLeft
	bw = base.B2i32(bv != 2)
	if bv != 2 {
		bb = A
		bc = g
		bd = bw
		be = w
		goto e
	}
	aw = bw
	goto N
O:
	ax = 0
	dM = m.G1
	if dM == 2 {
		goto aE
	}
	x = A
	bx = ax
	by = ax
aF:
	dU = m.G1
	if dU == 2 {
		goto aG
	}
	az = ax
aH:
	d1 = m.G1
	if d1 == 0 {
		goto aI
	}
	V = bx
	E = by
aJ:
	d4 = m.G1
	bB = 0
	if base.B2i32(d4 == bB)|base.B2i32(az == bB) != 0 {
		goto aK
	}
	r = V
aL:
	d7 = m.G1
	if d7 == 0 {
		goto aM
	}
	aA = x
aN:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(az == 1) != 0 {
		goto aO
	}
aP:
	ec = m.G1
	if ec == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	em = m.G1
	if em == 1 {
		h = A
		i = g
		j = aw
		k = w
		l = 3
		goto a
	}
	d = aC
	goto P
aE:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 12
	dQ = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(ay)))
	dS = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	x = dR
	bx = dT
	by = dS
	goto aF
h:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bH
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bF
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = E
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	aC = 0
	goto d
aG:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	az = d0
	goto aH
aI:
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if bz&8192 != 0 {
		goto aR
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(x+12)))
	bA = d2
aS:
	d3 = *(*int32)(unsafe.Add(a, _consts[49]))
	V = d3
	E = bA
	goto aJ
aR:
	bA = int32(uint32(bz)>>15) & 127
	goto aS
aK:
	m.StepsLeft = b - 1
	d5 = Fn3887(m, V, E)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bF = x
		bG = V
		bH = 0
		goto h
	}
	r = d5
	goto aL
aM:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if d8&32 != 0 {
		goto aT
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bC = d9
aU:
	aA = bC
	goto aN
aT:
	bC = x + 12
	goto aU
aO:
	m.StepsLeft = b - 1
	Fn3891(m, r, 0, E, aA, r)
	a = m.M
	b = m.StepsLeft
	bD = 1
	eb = m.G1
	if eb == bD {
		bF = aA
		bG = r
		bH = bD
		goto h
	}
	goto aP
aQ:
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if bE&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(r+12))) = E
		aC = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bE&-4161537 | E<<15
	aC = r
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
	eo = *(*int32)(unsafe.Add(a, _consts[60]))
	W = eo
	goto R
S:
	X = 0
	eq = m.G1
	if eq == 2 {
		goto aV
	}
	aD = W
	aE = g
	O = 19357168
	bI = X
	bJ = X
aW:
	eA = m.G1
	if eA == 2 {
		goto aX
	}
	aF = X
aY:
	eH = m.G1
	if eH == 0 {
		goto aZ
	}
	aH = bI
	bL = X
	Y = bJ
a0:
	eK = m.G1
	if eK == 0 {
		goto a1
	}
	Z = aD
a2:
	eM = m.G1
	bM = 0
	if base.B2i32(eM == bM)|base.B2i32(aF == bM) != 0 {
		goto a3
	}
a4:
	eO = m.G1
	if eO == 0 {
		goto a5
	}
	aI = Z
a6:
	eP = m.G1
	if eP == 0 {
		goto a7
	}
	aJ = Y
a8:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(aF == 1) != 0 {
		goto a9
	}
	bP = O
ba:
	eW = m.G1
	if eW == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e6 = m.G1
	if e6 == 1 {
		h = W
		i = g
		j = d
		k = w
		l = 4
		goto a
	}
	c = bT
	goto T
aV:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 20
	eu = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(N)))
	ew = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(N)+16))
	aD = ev
	aE = ew
	O = ex
	bI = ez
	bJ = ey
	goto aW
j:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bS
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aH
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 20
	bT = 0
	goto i
aX:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	aF = eG
	goto aY
aZ:
	eI = m.G0
	aG = eI - 16
	m.G0 = aG
	m.StepsLeft = b - 1
	bK = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bK
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(O+60))))
	aH = aG
	bL = base.B2i32(eJ&2 == 0)
	Y = bK
	goto a0
a1:
	if bL != 0 {
		aI = aD
		goto a6
	}
	eL = *(*int32)(unsafe.Add(a, _consts[61]))
	Z = eL
	goto a2
a3:
	bN = 0
	m.StepsLeft = b - 1
	Fn4959(m, Z, 16910768, bN)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		bQ = Z
		bR = Y
		bS = bN
		goto j
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	eQ = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ+12)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR+328)))
	aJ = eS
	goto a8
a9:
	m.StepsLeft = b - 1
	eU = Fn5530(m, aJ, aI, 0, aE, O, 24)
	a = m.M
	b = m.StepsLeft
	bO = 1
	eV = m.G1
	if eV == bO {
		bQ = aI
		bR = aJ
		bS = bO
		goto j
	}
	bP = eU
	goto ba
bb:
	m.G0 = aH + 16
	bT = bP
	goto i
U:
	e8 = *(*int32)(unsafe.Add(a, _consts[62]))
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aa = e9
	o = e8
	goto V
W:
	aK = 0
	fb = m.G1
	if fb == 2 {
		goto bc
	}
	ab = aa
	bU = aK
	bV = aK
bd:
	fj = m.G1
	if fj == 2 {
		goto be
	}
	aM = aK
bf:
	fq = m.G1
	if fq == 0 {
		goto bg
	}
	ac = ab
	F = bU
	aO = bV
bh:
	fu = m.G1
	bW = 0
	if base.B2i32(fu == bW)|base.B2i32(aM == bW) != 0 {
		goto bi
	}
	aP = ac
bj:
	fx = m.G1
	if fx == 0 {
		goto bk
	}
	ad = aP
	aQ = aO
bl:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(aM == 1) != 0 {
		goto bm
	}
	bY = ad
bn:
	fB = m.G1
	if fB == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fL = m.G1
	if fL == 1 {
		h = c
		i = aa
		j = d
		k = o
		l = 5
		goto a
	}
	ae = b2
	goto X
bc:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 12
	ff = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(aL)))
	fh = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ab = fg
	bU = fi
	bV = fh
	goto bd
l:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = b1
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = b0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 12
	b2 = 0
	goto k
be:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	aM = fp
	goto bf
bg:
	fr = m.G0
	p = fr - 32
	m.G0 = p
	m.StepsLeft = b - 1
	aN = Fn12576(m, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aN
	fs = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = fs
	ft = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+30)) = uint16(ft)
	ac = p + 4
	F = p
	aO = aN
	goto bh
bi:
	m.StepsLeft = b - 1
	fv = Fn9392(m, ac)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		bZ = ac
		b0 = aO
		b1 = 0
		goto l
	}
	aP = fv
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = aP
	ad = F + 4
	aQ = F + 30
	goto bl
bm:
	m.StepsLeft = b - 1
	fz = Fn9366(m, 20117808, ad, aQ)
	a = m.M
	b = m.StepsLeft
	bX = 1
	fA = m.G1
	if fA == bX {
		bZ = ad
		b0 = aQ
		b1 = bX
		goto l
	}
	bY = fz
	goto bn
bo:
	m.G0 = F + 32
	b2 = bY
	goto k
Y:
	fN = m.G1
	if fN == 2 {
		goto bp
	}
	af = c
	aT = o
	ag = ae
bq:
	fV = m.G1
	if fV == 2 {
		goto br
	}
	aU = 0
bs:
	f2 = m.G1
	b3 = 0
	if base.B2i32(f2 == b3)|base.B2i32(aU == b3) != 0 {
		goto bt
	}
bu:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(aU == 1) != 0 {
		goto bv
	}
bw:
	f7 = m.G1
	if f7 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gh = m.G1
	if gh == 1 {
		h = c
		i = ae
		j = d
		k = o
		l = 6
		goto a
	}
	b7 = b6
	goto Z
bp:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 12
	fR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(aS)))
	fT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	af = fS
	aT = fT
	ag = fU
	goto bq
n:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = b5
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = af
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = ag
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 12
	b6 = 0
	goto m
br:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	aU = f1
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn10561(m, af)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		b5 = 0
		goto n
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	f5 = Fn10565(m, af, aT, ag)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	f6 = m.G1
	if f6 == b4 {
		b5 = b4
		goto n
	}
	goto bw
bx:
	b6 = ag
	goto m
aa:
	y = b7
	goto ab
ac:
	if y != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if gk&8 != 0 {
		goto b
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn10463(m, c)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		h = c
		i = y
		j = d
		k = o
		l = 7
		goto a
	}
	goto b
af:
	gp = m.G1
	if gp == 2 {
		goto by
	}
	aW = c
bz:
	gw = m.G1
	gx = m.G1
	if gx == 2 {
		goto bA
	}
	b8 = 0
bB:
	if base.B2i32(gw == 0)|base.B2i32(b8 == 0) != 0 {
		goto bC
	}
bD:
	gF = m.G1
	if gF == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gQ = m.G1
	if gQ == 1 {
		h = c
		i = y
		j = d
		k = o
		l = 8
		goto a
	}
	goto ag
by:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	aW = gv
	goto bz
bE:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	b9 = 4
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + b9
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = aW
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + b9
	goto o
bA:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	b8 = gD
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn8231(m, aW)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto bE
	}
	goto bD
ah:
	m.StepsLeft = b - 1
	Fn3904(m, d, u, c)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		h = c
		i = y
		j = d
		k = o
		l = 9
		goto a
	}
	goto ai
aj:
	G = 0
	gU = m.G1
	if gU == 2 {
		goto bF
	}
	s = d
	ca = G
	cb = G
	ah = G
	aX = G
	ai = G
bG:
	g5 = m.G1
	if g5 == 2 {
		goto bH
	}
	aY = G
bI:
	hc = m.G1
	if hc != 0 {
		goto bJ
	}
	aZ = base.B2i32(s == 0)
bK:
	hd = m.G1
	if hd == 0 {
		goto bL
	}
	aj = aZ
	a0 = cb
bM:
	he = m.G1
	if he == 0 {
		goto bN
	}
	Q = aj
	ak = a0
	al = ah
	am = aX
	an = ai
bO:
	hg = m.G1
	cf = 0
	if base.B2i32(hg == cf)|base.B2i32(aY == cf) != 0 {
		goto bP
	}
	a4 = ak
bQ:
	hj = m.G1
	if hj == 0 {
		goto bR
	}
bS:
	a5 = Q
	a6 = a4
	a7 = al
	a8 = am
	a9 = an
p:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(aY == 1) != 0 {
		goto bT
	}
c:
	hn = m.G1
	if hn == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hx = m.G1
	if hx == 1 {
		h = c
		i = y
		j = d
		k = o
		l = 10
		goto a
	}
	goto ak
bF:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 24
	gY = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(H)))
	g0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	g2 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	g3 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	s = gZ
	ca = g4
	cb = g3
	ah = g0
	aX = g1
	ai = g2
	goto bG
r:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = cm
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cl
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 24
	goto q
bH:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	aY = hb
	goto bI
bJ:
	aZ = ca
	goto bK
bL:
	if aZ != 0 {
		goto c
	}
	if s&3 != 0 {
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	cd = cc & 2048
	if cd != 0 {
		goto c
	}
	aj = cc & 16789504
	a0 = cd
	goto bM
bN:
	if aj != 0 {
		a5 = aj
		a6 = a0
		a7 = ah
		a8 = aX
		a9 = ai
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	a2 = s + 16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 <= a1 {
		a5 = a1
		a6 = a3
		a7 = ah
		a8 = a2
		a9 = ai
		goto p
	}
	ce = s + 20
	hf = *(*int32)(unsafe.Add(a, uint32(ce)))
	Q = a1
	ak = a3
	al = hf
	am = a2
	an = ce
	goto bO
bP:
	m.StepsLeft = b - 1
	hh = Fn5718(m, al, Q, 4, ak)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		ch = Q
		ci = ak
		cj = al
		ck = am
		cl = an
		cm = 0
		goto r
	}
	a4 = hh
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(am))) = Q
	*(*int32)(unsafe.Add(a, uint32(an))) = a4
	goto bS
bT:
	m.StepsLeft = b - 1
	hl = Fn7517(m, s)
	a = m.M
	b = m.StepsLeft
	cg = 1
	hm = m.G1
	if hm == cg {
		ch = a5
		ci = a6
		cj = a7
		ck = a8
		cl = a9
		cm = cg
		goto r
	}
	goto c
al:
	hz = m.G1
	if hz == 2 {
		goto bU
	}
	ba = d
bV:
	hG = m.G1
	hH = m.G1
	if hH == 2 {
		goto bW
	}
	cn = 0
bX:
	if base.B2i32(hG == 0)|base.B2i32(cn == 0) != 0 {
		goto bY
	}
bZ:
	hP = m.G1
	if hP == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	h0 = m.G1
	if h0 == 1 {
		h = c
		i = y
		j = d
		k = o
		l = 11
		goto a
	}
	goto am
bU:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	ba = hF
	goto bV
b0:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = 0
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	co = 4
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + co
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = ba
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + co
	goto s
bW:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	cn = hN
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn8231(m, ba)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		goto b0
	}
	goto bZ
an:
	*(*int32)(unsafe.Add(a, _consts[59])) = d
	goto ao
ap:
	if f == 0 {
		goto t
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if h3 != 0 {
		goto t
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	cB = *(*int64)(unsafe.Add(a, uint32(f)+8))
	cC = *(*int64)(unsafe.Add(a, uint32(f)+16))
	cD = *(*int64)(unsafe.Add(a, uint32(f)+24))
	cE = *(*int64)(unsafe.Add(a, uint32(f)+32))
	cF = *(*int64)(unsafe.Add(a, uint32(f)+40))
	cG = *(*int64)(unsafe.Add(a, uint32(f)+48))
	cH = *(*int64)(unsafe.Add(a, uint32(f)+56))
	cp = 8
	q = *(*int32)(unsafe.Add(a, uint32(C+cp)))
	h5 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(q+56))) = cH
	*(*int64)(unsafe.Add(a, uint32(q+48))) = cG
	*(*int64)(unsafe.Add(a, uint32(q+40))) = cF
	*(*int64)(unsafe.Add(a, uint32(q+32))) = cE
	*(*int64)(unsafe.Add(a, uint32(q+24))) = cD
	*(*int64)(unsafe.Add(a, uint32(q+16))) = cC
	cq = q + cp
	*(*int64)(unsafe.Add(a, uint32(cq))) = cB
	*(*int64)(unsafe.Add(a, uint32(n))) = cB
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cC
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cD
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cE
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = cF
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = cG
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = cH
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = h4
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	*(*int32)(unsafe.Add(a, uint32(q - -64))) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h8
t:
	m.G0 = n - -64
	m.StepsLeft = b
	return u
ar:
	cv = 0
	ia = m.G1
	if ia == 2 {
		goto b1
	}
	bf = 16890879
	ao = cv
b2:
	ii = m.G1
	if ii == 2 {
		goto b3
	}
	cx = cv
b4:
	ip = m.G1
	if ip == 0 {
		goto b5
	}
b6:
	ir = m.G1
	cz = 0
	if base.B2i32(ir == cz)|base.B2i32(cx == cz) != 0 {
		goto b7
	}
b8:
	it = m.G1
	if it == 0 {
		goto b9
	}
ca:
	iD = m.G1
	if iD == 1 {
		h = cr
		i = cs
		j = ct
		k = cu
		l = 12
		goto a
	}
	goto as
b1:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 8
	ie = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(cw)))
	ih = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	bf = ig
	ao = ih
	goto b2
cb:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = 0
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = bf
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = ao
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 8
	goto ca
b3:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	cx = io
	goto b4
b5:
	iq = m.G0
	cy = iq - 16
	m.G0 = cy
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = ao
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn4987(m, bf, ao)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		goto cb
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, c1, c2, c3, c4, c5, s, c6, c7, c8, c9, da, db, dc, bx, d int32
	var e, h, by, bz, bA, dd, de, df, dg, dh, di, dj, g, dk, dl, bB int32
	var bC, dm, F, i, G, S, dn, do, bD, az, dp, dq, dr, ds, dt, T int32
	var du, dv, dw, dx, t, U, bE, aA, dy, dz, dA, dB, dC, dD, dE, aB int32
	var dF, dG, V, dH, bF, dI, dJ, j, dK, aC, dL, dM, bG, dN, dO, bH int32
	var dP, bI, bJ, bK, dQ, dR, dS, dT, dU, dV, W, dW, dX, dY, aD, dZ int32
	var x, d0, bL, X, d1, y, d2, d3, d4, d5, d6, Y, d7, d8, d9, ea int32
	var aE, bM, bN, bO, eb, ec, ed, ee, ef, eg, eh, aF, ei, ej, bP, Z int32
	var aG, ek, bQ, bR, bS, z, A, bT, aH, aa, bU, el, bV, em, aI, bW int32
	var ab, H, aJ, aK, I, J, aL, aM, en, bX, bY, eo, ep, ac, bZ, eq int32
	var aN, er, ad, ae, es, et, b0, eu, b1, b2, b3, ev, ew, ex, ey, ez int32
	var eA, af, eB, eC, eD, b4, b5, eE, aO, eF, ag, aP, b6, eG, eH, K int32
	var eI, eJ, eK, aQ, eL, ah, ai, aj, eM, k, eN, eO, eP, eQ, eR, L int32
	var eS, eT, eU, eV, eW, aR, aS, b7, b8, b9, eX, eY, eZ, e0, e1, e2 int32
	var e3, aT, e4, e5, ca, aU, aV, e6, cb, cc, cd, ce, B, aW, aX, aY int32
	var cf, e7, cg, e8, aZ, ch, ak, a0, a1, N, a2, e9, ci, cj, fa, fb int32
	var al, fc, O, fd, ck, fe, cl, ff, cm, cn, fg, fh, fi, fj, fk, fl int32
	var P, fm, fn, fo, co, fp, cp, a3, c, f, fq, fr, am, fs, u, cq int32
	var cr, ft, a4, fu, cs, ct, a5, cu, fv, cv, an, a6, fw, cw, a7, fx int32
	var fy, fz, cx, ao, ap, fA, a8, a9, fB, fC, ba, fD, cy, cz, Q, fE int32
	var fF, cA, aq, ar, as, fG, bb, bc, fH, fI, bd, fJ, cB, be, fK, bf int32
	var at, au, bg, fL, fM, av, fN, R, fO, fP, fQ, fR, fS, C, fT, fU int32
	var fV, fW, fX, fY, v, aw, cC, cD, bh, bi, fZ, f0, f1, f2, f3, f4 int32
	var f5, bj, f6, cE, cF, bk, D, f7, cG, f8, f9, l, ga, bl, cH, gb int32
	var cI, bm, bn, bo, gc, cJ, gd, cK, ge, gf, cL, cM, bp, bq, br, bs int32
	var gg, cN, gh, gi, gj, cO, cP, cQ, cR, cS, gk, gl, gm, gn, gp, gq int32
	var E, gr, gs, gt, cT, gu, cU, gv, gw, cV, gx, cW, bt, bu, bv, gy int32
	var gz, ax, gA, gB, gC, cX, cY, cZ, c0, gD, gE, bw, gF, gG, gH, n int32
	var o, p, q, r, gI, gJ, gK, gL, gM, gN, w, gO, gP, gQ int32
	ay = 0
	c1 = m.G1
	if c1 == 2 {
		goto t
	}
	bx = l0
	d = l1
	e = l2
	h = l3
	by = l4
	bz = ay
	bA = ay
u:
	dd = m.G1
	if dd == 2 {
		goto v
	}
	g = ay
w:
	dk = m.G1
	if dk == 0 {
		goto x
	}
	F = bx
	i = by
	G = bz
	S = bA
y:
	dn = m.G1
	if dn == 0 {
		goto z
	}
A:
	do = m.G1
	bD = 0
	if base.B2i32(do == bD)|base.B2i32(g == bD) != 0 {
		goto B
	}
	x = G
C:
	d0 = m.G1
	if d0 == 0 {
		goto D
	}
	X = F
E:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	aO = e
G:
	eF = m.G1
	if eF == 0 {
		a3 = X
		c = aO
		f = x
		goto g
	}
	ag = X
	aP = aO
	b6 = x
H:
	eG = m.G1
	if eG == 0 {
		goto I
	}
	K = b6
J:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	aQ = aP
L:
	eL = m.G1
	if eL == 0 {
		a3 = ag
		c = aQ
		f = K
		goto g
	}
	ah = ag
	ai = aQ
	aj = K
h:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
	cp = ai
N:
	a3 = ah
	c = cp
	f = aj
g:
	fq = m.G1
	if fq == 0 {
		goto O
	}
	am = a3
P:
	fs = m.G1
	if fs == 0 {
		goto Q
	}
	ao = am
	ap = h
R:
	fA = m.G1
	if fA == 0 {
		goto S
	}
	a9 = ao
T:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
V:
	ba = a9
i:
	fD = m.G1
	if fD == 0 {
		goto W
	}
	aq = ba
	ar = c
	as = ap
X:
	fG = m.G1
	if fG == 0 {
		goto Y
	}
	bc = aq
Z:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
ab:
	bd = bc
j:
	fJ = m.G1
	if fJ == 0 {
		goto ac
	}
	at = bd
	au = ar
	bg = f
ad:
	fL = m.G1
	if fL == 0 {
		goto ae
	}
	av = at
af:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	cU = av
ah:
	gv = m.G1
	if gv == 0 {
		goto ai
	}
aj:
	cV = cU
ak:
	gx = m.G1
	if gx == 0 {
		goto al
	}
	cW = cV
	bt = au
	bu = as
	bv = bg
am:
	gy = m.G1
	if gy == 0 {
		goto an
	}
	ax = cW
ao:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(g == 7) != 0 {
		goto ap
	}
aq:
	gC = m.G1
	if gC == 0 {
		goto ar
	}
	cX = ax
	cY = bt
	cZ = bu
	c0 = bv
as:
	gD = m.G1
	if gD == 0 {
		goto at
	}
	bw = cX
au:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(g == 8) != 0 {
		goto av
	}
aw:
	gH = m.G1
	if gH == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 28
	c5 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(s)))
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	da = *(*int32)(unsafe.Add(a, uint32(s)+20))
	db = *(*int32)(unsafe.Add(a, uint32(s)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bx = c6
	d = dc
	e = c7
	h = c8
	by = c9
	bz = da
	bA = db
	goto u
a:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = r
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = S
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 28
	m.StepsLeft = b
	return 0
v:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	g = dj
	goto w
x:
	dl = m.G0
	bB = dl - 16
	m.G0 = bB
	bC = d + 4
	dm = *(*int32)(unsafe.Add(a, uint32(bC)))
	F = bC
	i = bB
	G = 2
	S = dm
	goto y
z:
	switch e {
	case 0:
		ah = F
		ai = e
		aj = G
		goto h
	case 1:
		ag = F
		aP = e
		b6 = G
		goto H
	default:
	}
	goto A
B:
	az = 0
	dp = m.G1
	if dp == 2 {
		goto ay
	}
	t = e
	U = h
	bE = az
	aA = az
az:
	dy = m.G1
	if dy == 2 {
		goto aA
	}
	aB = az
aB:
	dF = m.G1
	if dF == 0 {
		goto aC
	}
	V = bE
aD:
	dH = m.G1
	bF = 0
	if base.B2i32(dH == bF)|base.B2i32(aB == bF) != 0 {
		goto aE
	}
	j = V
aF:
	dK = m.G1
	if dK != 0 {
		goto aG
	}
	aC = base.B2i32(t <= 0)
aH:
	dL = m.G1
	if dL == 0 {
		goto aI
	}
aJ:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(aB == 1) != 0 {
		goto aK
	}
aL:
	dO = m.G1
	if dO == 0 {
		goto aM
	}
d:
	dP = m.G1
	if dP == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dZ = m.G1
	if dZ == 1 {
		n = F
		o = e
		p = h
		q = G
		r = 0
		goto a
	}
	x = aD
	goto C
ay:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(T)))
	dv = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(T)+4))
	t = du
	U = dx
	bE = dv
	aA = dw
	goto az
k:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bK
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(W))) = t
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bJ
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 16
	aD = 0
	goto e
aA:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aB = dE
	goto aB
aC:
	dG = *(*int32)(unsafe.Add(a, _consts[49]))
	V = dG
	goto aD
aE:
	m.StepsLeft = b - 1
	dI = Fn3887(m, V, t)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bI = V
		bJ = aA
		bK = 0
		goto k
	}
	j = dI
	goto aF
aG:
	aC = aA
	goto aH
aI:
	if aC != 0 {
		goto d
	}
	if U == 0 {
		goto d
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3891(m, j, 0, t, U, j)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dN = m.G1
	if dN == bG {
		bI = j
		bJ = aC
		bK = bG
		goto k
	}
	goto aL
aM:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if bH&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(j+12))) = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bH&-4161537 | t<<15
	aD = j
	goto e
aN:
	aD = j
	goto e
D:
	bL = base.B2i32(e < 2)
	if e < 2 {
		ah = bL
		ai = e
		aj = x
		goto h
	}
	X = bL
	goto E
F:
	y = 0
	d2 = m.G1
	if d2 == 2 {
		goto aO
	}
	aE = x
	bM = y
	bN = y
	bO = y
aP:
	eb = m.G1
	if eb == 2 {
		goto aQ
	}
	aF = y
aR:
	ei = m.G1
	if ei == 0 {
		goto aS
	}
	z = aE
	A = bM
	bT = y
	aH = bN
	aa = bO
	bU = y
aT:
	el = m.G1
	if el == 0 {
		goto aU
	}
	aL = z
	aM = A
aV:
	en = m.G1
	bX = 0
	if base.B2i32(en == bX)|base.B2i32(aF == bX) != 0 {
		goto aW
	}
aX:
	ep = m.G1
	if ep == 0 {
		goto aY
	}
	ac = aL
	bZ = aM
aZ:
	eq = m.G1
	if eq != 0 {
		goto a0
	}
	aN = aa + 12
a1:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(aF == 1) != 0 {
		goto a2
	}
	b0 = ac
a3:
	eu = m.G1
	if eu == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b5 = 1
	eE = m.G1
	if eE == b5 {
		n = X
		o = e
		p = h
		q = x
		r = b5
		goto a
	}
	aO = b4
	goto G
aO:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 16
	d6 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	d8 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aE = d7
	bM = d8
	bN = ea
	bO = d9
	goto aP
m:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = b3
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(af))) = b1
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aH
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	b4 = 0
	goto l
aQ:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	aF = eh
	goto aR
aS:
	ej = m.G0
	bP = 16
	Z = ej - bP
	m.G0 = Z
	aG = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aE
	ek = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ek+bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = bR & 2147418113
	z = bQ
	A = bS
	bT = base.B2i32(bS == 858980353)
	aH = aG
	aa = Z
	bU = bR
	goto aT
aU:
	if bT != 0 {
		I = z
		J = A
		goto b
	}
	if A == 1145307137 {
		I = z
		J = A
		goto b
	}
	if bU&2 == 0 {
		goto a5
	}
	ab = z
	H = A
a6:
	if H == 858980353 {
		I = ab
		J = H
		goto b
	}
	aJ = base.B2i32(H == 1145307137)
	if H == 1145307137 {
		I = ab
		J = aJ
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ab-4)))
	if aK != 0 {
		ac = aK
		bZ = aJ
		goto aZ
	}
	I = aK
	J = aJ
b:
	aL = I
	aM = J
	goto aV
a5:
	bV = z
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(bV-4)))
	aI = em & -4
	bW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bW&2 == 0 {
		bV = aI
		goto a7
	}
	ab = aI
	H = bW & 2147418113
	goto a6
aW:
	bY = 0
	m.StepsLeft = b - 1
	Fn10724(m, 16846149, 2, bY)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		b1 = aL
		b2 = aM
		b3 = bY
		goto m
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	aN = bZ
	goto a1
a2:
	ad = 1
	ae = 0
	m.StepsLeft = b - 1
	es = Fn10935(m, aH, ac, ad, aN, ae, ae, ae, ae, ad)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == ad {
		b1 = ac
		b2 = aN
		b3 = ad
		goto m
	}
	b0 = es
	goto a3
a4:
	m.G0 = aa + 16
	b4 = b0
	goto l
I:
	eH = *(*int32)(unsafe.Add(a, uint32(h)))
	K = eH
	goto J
K:
	m.StepsLeft = b - 1
	eJ = Fn10936(m, K)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		n = ag
		o = aP
		p = h
		q = K
		r = 2
		goto a
	}
	aQ = eJ
	goto L
M:
	k = 0
	eN = m.G1
	if eN == 2 {
		goto a8
	}
	aR = k
	aS = k
	b7 = k
	b8 = k
	b9 = k
a9:
	eX = m.G1
	if eX == 2 {
		goto ba
	}
	aT = k
bb:
	e4 = m.G1
	if e4 == 0 {
		goto bc
	}
	ce = k
	B = b7
	aW = b8
	aX = k
	aY = b9
	cf = k
bd:
	e7 = m.G1
	if e7 == 0 {
		goto be
	}
	a2 = B
bf:
	e9 = m.G1
	ci = 0
	if base.B2i32(e9 == ci)|base.B2i32(aT == ci) != 0 {
		goto bg
	}
bh:
	fb = m.G1
	if fb == 0 {
		goto bi
	}
	al = a2
bj:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aT == 1) != 0 {
		goto bk
	}
	cl = al
bl:
	ff = m.G1
	if ff == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fp = m.G1
	if fp == 1 {
		n = ah
		o = ai
		p = h
		q = aj
		r = 3
		goto a
	}
	cp = co
	goto N
a8:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 20
	eR = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(L)))
	eT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(L)+16))
	aR = eS
	aS = eT
	b7 = eU
	b8 = eW
	b9 = eV
	goto a9
o:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = cn
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aR
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aW
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 20
	co = 0
	goto n
ba:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	aT = e3
	goto bb
bc:
	e5 = m.G0
	ca = 16
	aU = e5 - ca
	m.G0 = aU
	aV = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aV
	e6 = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	cb = *(*int32)(unsafe.Add(a, uint32(e6+ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = cc & 2147418113
	ce = base.B2i32(cd == 858980353)
	B = cb
	aW = aV
	aX = cd
	aY = aU
	cf = cc
	goto bd
be:
	if ce != 0 {
		N = B
		goto c
	}
	if aX == 1145307137 {
		N = B
		goto c
	}
	if cf&2 == 0 {
		goto bn
	}
	ak = B
	a0 = aX
bo:
	if a0 == 858980353 {
		N = ak
		goto c
	}
	if a0 == 1145307137 {
		N = ak
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ak-4)))
	if a1 != 0 {
		al = a1
		goto bj
	}
	N = a1
c:
	a2 = N
	goto bf
bn:
	cg = B
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(cg-4)))
	aZ = e8 & -4
	ch = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if ch&2 == 0 {
		cg = aZ
		goto bp
	}
	ak = aZ
	a0 = ch & 2147418113
	goto bo
bg:
	cj = 0
	m.StepsLeft = b - 1
	Fn10724(m, 16846149, 2, cj)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		cm = a2
		cn = cj
		goto o
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	O = 0
	m.StepsLeft = b - 1
	fd = Fn10935(m, aW, al, aR, aS, O, O, O, O, O)
	a = m.M
	b = m.StepsLeft
	ck = 1
	fe = m.G1
	if fe == ck {
		cm = al
		cn = ck
		goto o
	}
	cl = fd
	goto bl
bm:
	m.G0 = aY + 16
	co = cl
	goto n
O:
	fr = *(*int32)(unsafe.Add(a, uint32(S+4)))
	am = fr
	goto P
Q:
	if am != 0 {
		cW = am
		bt = c
		bu = h
		bv = f
		goto am
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	cr = cq & 8192
	if cr != 0 {
		goto bq
	}
	ft = *(*int32)(unsafe.Add(a, uint32(u+12)))
	a4 = ft
br:
	fu = base.B2i32(a4 != 32)
	if a4 != 32 {
		cX = fu
		cY = c
		cZ = u
		c0 = f
		goto as
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	if cs != 0 {
		goto bs
	}
bt:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	if cr != 0 {
		goto bu
	}
	fz = *(*int32)(unsafe.Add(a, uint32(u+20)))
	cx = fz
bv:
	*(*int32)(unsafe.Add(a, uint32(cx+fy<<3))) = c
	ao = base.B2i32(c == 0)
	ap = u
	goto R
bq:
	a4 = int32(uint32(cq)>>15) & 127
	goto br
bs:
	ct = c & 1
	if ct != 0 {
		an = 4
		goto f
	}
	a5 = 0
	if c == a5 {
		an = a5
		goto f
	}
	if c&2 != 0 {
		an = a5
		goto f
	}
	cu = 4
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	if fv&31 == cu {
		goto bw
	}
	cv = 0
bx:
	an = cv
f:
	a6 = 0
	if c == a6 {
		a7 = a6
		goto p
	}
	if c&3 != 0 {
		a7 = a6
		goto p
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)))
	if fw&31 == 4 {
		goto by
	}
	cw = 0
bz:
	a7 = cw
p:
	fx = cs & (a7 | (an | ct))
	*(*uint8)(unsafe.Add(a, uint32(d+13))) = uint8(fx)
	goto bt
bw:
	cv = cu
	goto bx
by:
	cw = 2
	goto bz
bu:
	cx = u + 12
	goto bv
S:
	if ao != 0 {
		ba = ao
		goto i
	}
	a8 = c & 3
	if a8 != 0 {
		ba = a8
		goto i
	}
	a9 = a8
	goto T
U:
	m.StepsLeft = b - 1
	Fn5526(m, ap, c)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		n = a9
		o = c
		p = ap
		q = f
		r = 4
		goto a
	}
	goto V
W:
	cy = 12
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + cy
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(d+cy))))
	Q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if fE&32 != 0 {
		goto bA
	}
	fF = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	cA = fF
bB:
	*(*int32)(unsafe.Add(a, uint32(cA+cz<<3+4))) = f
	aq = base.B2i32(f == 0)
	ar = Q
	as = cz
	goto X
bA:
	cA = Q + 12
	goto bB
Y:
	if aq != 0 {
		bd = aq
		goto j
	}
	bb = f & 3
	if bb != 0 {
		bd = bb
		goto j
	}
	bc = bb
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5526(m, ar, f)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		n = bc
		o = ar
		p = as
		q = f
		r = 5
		goto a
	}
	goto ab
ac:
	cB = 12
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + cB
	be = d + cB
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	bf = fK + 1
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(bf)
	at = base.B2i32(bf&255 != 16)
	au = be
	bg = bf
	goto ad
ae:
	if at != 0 {
		cV = at
		goto ak
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	av = fM
	goto af
ag:
	R = 0
	fO = m.G1
	if fO == 2 {
		goto bC
	}
	v = S
	aw = av
	cC = R
	cD = R
	bh = R
	bi = R
bD:
	fZ = m.G1
	if fZ == 2 {
		goto bE
	}
	bj = R
bF:
	f6 = m.G1
	if f6 == 0 {
		goto bG
	}
	bk = cC
	D = cD
bH:
	f7 = m.G1
	cG = 0
	if base.B2i32(f7 == cG)|base.B2i32(bj == cG) != 0 {
		goto bI
	}
	l = aw
bJ:
	ga = m.G1
	if ga == 0 {
		goto bK
	}
	bm = bk
	bn = bh
	bo = bi
bL:
	gc = m.G1
	if gc == 0 {
		goto bM
	}
	bp = l
	bq = bm
	br = bn
	bs = bo
bN:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(bj == 1) != 0 {
		goto bO
	}
bP:
	gi = m.G1
	if gi == 0 {
		goto bQ
	}
q:
	gj = m.G1
	if gj == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gu = m.G1
	if gu == 1 {
		n = av
		o = au
		p = as
		q = bg
		r = 6
		goto a
	}
	cU = cT
	goto ah
bC:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 24
	fS = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(C)))
	fU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	v = fT
	aw = fY
	cC = fU
	cD = fV
	bh = fW
	bi = fX
	goto bD
s:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = cS
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = v
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = cR
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 24
	cT = 0
	goto r
bE:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	bj = f5
	goto bF
bG:
	cE = m.G0
	cF = cE - 16
	m.G0 = cF
	bk = cE
	D = cF
	goto bH
bI:
	m.StepsLeft = b - 1
	f8 = Fn7537(m, aw, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		cO = aw
		cP = bk
		cQ = bh
		cR = bi
		cS = 0
		goto s
	}
	l = f8
	goto bJ
bK:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	cH = bl & 8192
	if cH != 0 {
		goto bS
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l+12)))
	cI = gb
bT:
	bm = base.B2i32(cI <= 0)
	bn = bl
	bo = cH
	goto bL
bS:
	cI = int32(uint32(bl)>>15) & 127
	goto bT
bM:
	if bm != 0 {
		goto q
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if cJ&8192 != 0 {
		goto bU
	}
	gd = *(*int32)(unsafe.Add(a, uint32(v+12)))
	cK = gd
bV:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	if bo != 0 {
		goto bW
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l+20)))
	gf = *(*int32)(unsafe.Add(a, uint32(l+12)))
	cL = ge
	cM = gf
bX:
	bp = base.B2i32(v == l)
	bq = cK
	br = cM
	bs = cL
	goto bN
bU:
	cK = int32(uint32(cJ)>>15) & 127
	goto bV
bW:
	cL = l + 12
	cM = int32(uint32(bn)>>15) & 127
	goto bX
bO:
	m.StepsLeft = b - 1
	Fn3960(m, v, bq, 0, bs, br, bp)
	a = m.M
	b = m.StepsLeft
	cN = 1
	gh = m.G1
	if gh == cN {
		cO = bp
		cP = bq
		cQ = br
		cR = bs
		cS = cN
		goto s
	}
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = D + 12
	goto q
bR:
	m.G0 = D + 16
	cT = v
	goto r
ai:
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(gw)
	goto aj
al:
	m.G0 = i + 16
	m.StepsLeft = b
	return 2
an:
	gz = *(*int32)(unsafe.Add(a, _consts[63]))
	ax = gz
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4959(m, ax, 16900469, 0)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		n = ax
		o = bt
		p = bu
		q = bv
		r = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	gE = *(*int32)(unsafe.Add(a, _consts[63]))
	bw = gE
	goto au
av:
	m.StepsLeft = b - 1
	Fn4959(m, bw, 16900469, 0)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		n = bw
		o = cY
		p = cZ
		q = c0
		r = 8
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, dd, de, df, dg, dh, y, di, dj, dk, dl, dm, dn, do, dp, bQ int32
	var h, l, z, i, bR, bS, bT, dq, dr, ds, dt, du, dv, dw, n, dx int32
	var dy, bU, bV, aO, dz, aP, bW, aQ, bX, dA, ac, dB, aR, dC, dD, bY int32
	var dE, aS, dF, bZ, dG, b0, b1, O, P, A, G, dH, dI, b2, aT, dJ int32
	var dK, dL, dM, dN, ad, dO, dP, dQ, dR, E, ae, b3, aU, dS, dT, dU int32
	var dV, dW, dX, dY, aV, dZ, d0, af, d1, b4, d2, d3, o, d4, aW, d5 int32
	var d6, b5, d7, d8, b6, d9, b7, b8, b9, ea, eb, ec, ed, ee, ef, ag int32
	var eg, eh, ei, aX, ej, H, ek, ca, ah, el, I, em, en, eo, ep, eq int32
	var ai, er, es, et, eu, aY, cb, cc, cd, ev, ew, ex, ey, ez, eA, eB int32
	var aZ, eC, eD, ce, aj, a0, eE, cf, cg, ch, J, K, ci, a1, ak, cj int32
	var eF, ck, eG, a2, cl, al, Q, a3, a4, R, S, a5, a6, eH, cm, cn int32
	var eI, eJ, am, co, eK, a7, eL, an, ao, eM, eN, cp, eO, cq, cr, cs int32
	var eP, eQ, eR, eS, eT, eU, ap, eV, eW, eX, ct, cu, eY, a8, eZ, aq int32
	var a9, cv, e0, e1, T, e2, e3, e4, ba, e5, ar, as, at, e6, p, e7 int32
	var e8, e9, fa, fb, U, fc, fd, fe, ff, fg, bb, bc, cw, cx, cy, fh int32
	var fi, fj, fk, fl, fm, fn, bd, fo, fp, cz, be, bf, fq, cA, cB, cC int32
	var cD, L, bg, bh, bi, cE, fr, cF, fs, bj, cG, au, bk, bl, V, bm int32
	var ft, cH, cI, fu, fv, av, fw, W, fx, cJ, fy, cK, fz, cL, cM, fA int32
	var fB, fC, fD, fE, fF, X, fG, fH, fI, cN, fJ, cO, bn, c, k, fK int32
	var cP, cQ, bo, d, aw, fL, fM, bp, q, fN, fO, fP, fQ, cR, ax, fR int32
	var cS, fS, Y, fT, B, cT, fU, fV, cU, cV, fW, Z, fX, fY, bq, ay int32
	var az, fZ, f0, f1, br, f2, cW, j, C, f3, f4, cX, cY, f5, f6, bs int32
	var aA, f7, bt, f8, f9, ga, gb, gc, aB, gd, ge, gf, gg, aa, aC, bu int32
	var bv, gh, gi, gj, gk, gl, gm, gn, aD, gp, cZ, gq, gr, F, gs, aE int32
	var gt, c0, c1, bw, gu, gv, c2, gw, bx, gx, by, gy, gz, gA, bz, bA int32
	var bB, bC, gB, gC, gD, gE, gF, gG, aF, gH, gI, gJ, bD, gK, bE, gL int32
	var g, f, e, gM, aG, gN, gO, gP, gQ, gR, gS, aH, gT, gU, gV, gW int32
	var aI, bF, bG, bH, gX, gY, gZ, g0, g1, g2, g3, g4, c3, c4, g5, g6 int32
	var c5, g7, g8, g9, ha, hb, hc, hd, aJ, he, hf, hg, c6, hh, aK, hi int32
	var hj, aL, hk, hl, hm, c7, aM, N, aN, hn, bI, c8, c9, bJ, bK, bL int32
	var ho, da, db, dc, bM, bN, bO, bP, hp, hq, hr, r, s, t, u, v int32
	var w, x, hs, ht, hu, hv, hw, hx, D, hy, hz, hA int32
	ab = 0
	dd = m.G1
	if dd == 2 {
		goto w
	}
	bQ = l0
	h = l1
	l = l2
	z = l3
	i = l4
	bR = ab
	bS = ab
	bT = ab
x:
	dq = m.G1
	if dq == 2 {
		goto y
	}
	n = ab
z:
	dx = m.G1
	if dx == 0 {
		goto A
	}
	O = bQ
	P = bR
	A = bS
	G = bT
B:
	dH = m.G1
	if dH == 0 {
		goto C
	}
D:
	dI = m.G1
	b2 = 0
	if base.B2i32(dI == b2)|base.B2i32(n == b2) != 0 {
		goto E
	}
	H = P
F:
	ek = m.G1
	if ek == 0 {
		goto G
	}
	ah = O
H:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(n == 1) != 0 {
		goto I
	}
	a8 = h
J:
	eZ = m.G1
	if eZ == 0 {
		bn = ah
		c = a8
		k = H
		goto k
	}
	aq = ah
	a9 = a8
	cv = H
K:
	e0 = m.G1
	if e0 == 0 {
		goto L
	}
	T = cv
M:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(n == 2) != 0 {
		goto N
	}
	ba = a9
O:
	e5 = m.G1
	if e5 == 0 {
		bn = aq
		c = ba
		k = T
		goto k
	}
	ar = aq
	as = ba
	at = T
l:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(n == 3) != 0 {
		goto P
	}
	cO = as
Q:
	bn = ar
	c = cO
	k = at
k:
	fK = m.G1
	if fK == 0 {
		goto R
	}
	bo = bn
	d = l
	aw = z
S:
	fL = m.G1
	if fL == 0 {
		goto T
	}
	bp = bo
	q = aw
U:
	fN = m.G1
	if fN == 0 {
		goto V
	}
	ax = bp
W:
	fR = m.G1
	if fR == 0 {
		goto X
	}
	Y = ax
Y:
	fT = m.G1
	if fT == 0 {
		goto Z
	}
	ay = Y
	az = i
aa:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(n == 4) != 0 {
		goto ab
	}
	br = c
ac:
	f2 = m.G1
	if f2 == 0 {
		aM = ay
		N = br
		aN = az
		goto e
	}
	cW = ay
	j = br
	C = az
ad:
	f3 = m.G1
	if f3 == 0 {
		goto ae
	}
	aA = cW
af:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(n == 5) != 0 {
		goto ag
	}
	bE = j
ah:
	gL = m.G1
	if gL == 0 {
		aM = aA
		N = bE
		aN = C
		goto e
	}
	g = aA
	f = bE
	e = C
a:
	gM = m.G1
	if gM != 0 {
		goto ai
	}
	aG = A + 12
aj:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(n == 6) != 0 {
		goto ak
	}
	aK = aG
al:
	hi = m.G1
	if hi == 0 {
		goto am
	}
	aL = f
an:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(n == 7) != 0 {
		goto ao
	}
	c7 = aL
ap:
	aM = aK
	N = c7
	aN = e
e:
	hn = m.G1
	if hn == 0 {
		goto aq
	}
	bJ = aM
	bK = N
	bL = aN
m:
	ho = m.G1
	if ho == 0 {
		goto ar
	}
	da = bJ
	db = q
	dc = bL
as:
	bM = da
	bN = bK
	bO = db
	bP = dc
at:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(n == 8) != 0 {
		goto au
	}
n:
	hr = m.G1
	if hr == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 32
	dh = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(y)))
	dj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(y)+24))
	do = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bQ = di
	h = dp
	l = dj
	z = dk
	i = dl
	bR = dm
	bS = dn
	bT = do
	goto x
b:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = x
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 4
	hx = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = G
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 32
	m.StepsLeft = b
	return 0
y:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	n = dw
	goto z
A:
	dy = m.G0
	bU = dy - 16
	m.G0 = bU
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if bV&2048 != 0 {
		goto aw
	}
	aO = 0
	dz = m.G0
	aP = dz - 16
	m.G0 = aP
	bW = *(*int32)(unsafe.Add(a, _consts[64]))
	if bW == aO {
		goto ax
	}
	ac = bW
ay:
	if ac != 0 {
		goto az
	}
aA:
	aR = ac
o:
	m.StepsLeft = b - 1
	dC = Fn5502(m, aR)
	a = m.M
	b = m.StepsLeft
	bY = dC
aB:
	m.StepsLeft = b - 1
	Fn5627(m, bY, h)
	a = m.M
	b = m.StepsLeft
	m.G0 = aP + 16
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = dE
aC:
	dF = base.B2i32(aS&8192 == 0)
	if aS&8192 == 0 {
		goto aD
	}
	b0 = dF
	b1 = h + 12
aE:
	O = b0
	P = 2
	A = bU
	G = b1
	goto B
aw:
	aS = bV
	goto aC
aF:
	dD = *(*int32)(unsafe.Add(a, uint32(ac+328)))
	bY = dD
	goto aB
ax:
	m.StepsLeft = b - 1
	aQ = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aQ
	if aQ == 0 {
		aR = aO
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	if bX == 0 {
		aR = aO
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	ac = dA
	goto ay
az:
	dB = *(*int32)(unsafe.Add(a, _consts[65]))
	if dB == 0 {
		goto aF
	}
	goto aA
aD:
	bZ = h + 20
	dG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = bZ
	b1 = dG
	goto aE
C:
	switch l {
	case 0:
		ar = O
		as = h
		at = P
		goto l
	case 1:
		aq = O
		a9 = h
		cv = P
		goto K
	default:
	}
	goto D
E:
	aT = 0
	dJ = m.G1
	if dJ == 2 {
		goto aG
	}
	E = l
	ae = z
	b3 = aT
	aU = aT
aH:
	dS = m.G1
	if dS == 2 {
		goto aI
	}
	aV = aT
aJ:
	dZ = m.G1
	if dZ == 0 {
		goto aK
	}
	af = b3
aL:
	d1 = m.G1
	b4 = 0
	if base.B2i32(d1 == b4)|base.B2i32(aV == b4) != 0 {
		goto aM
	}
	o = af
aN:
	d4 = m.G1
	if d4 != 0 {
		goto aO
	}
	aW = base.B2i32(E <= 0)
aP:
	d5 = m.G1
	if d5 == 0 {
		goto aQ
	}
aR:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aV == 1) != 0 {
		goto aS
	}
aT:
	d8 = m.G1
	if d8 == 0 {
		goto aU
	}
f:
	d9 = m.G1
	if d9 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ej = m.G1
	if ej == 1 {
		r = O
		s = h
		t = l
		u = z
		v = i
		w = P
		x = 0
		goto b
	}
	H = aX
	goto F
aG:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 16
	dN = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(ad)))
	dP = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	E = dO
	ae = dR
	b3 = dP
	aU = dQ
	goto aH
p:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = b9
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = E
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = b8
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 16
	aX = 0
	goto g
aI:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aV = dY
	goto aJ
aK:
	d0 = *(*int32)(unsafe.Add(a, _consts[49]))
	af = d0
	goto aL
aM:
	m.StepsLeft = b - 1
	d2 = Fn3887(m, af, E)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		b7 = af
		b8 = aU
		b9 = 0
		goto p
	}
	o = d2
	goto aN
aO:
	aW = aU
	goto aP
aQ:
	if aW != 0 {
		goto f
	}
	if ae == 0 {
		goto f
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn3891(m, o, 0, E, ae, o)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	d7 = m.G1
	if d7 == b5 {
		b7 = o
		b8 = aW
		b9 = b5
		goto p
	}
	goto aT
aU:
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b6&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(o+12))) = E
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b6&-4161537 | E<<15
	aX = o
	goto g
aV:
	aX = o
	goto g
G:
	ca = base.B2i32(l < 2)
	if l < 2 {
		ar = ca
		as = h
		at = H
		goto l
	}
	ah = ca
	goto H
I:
	I = 0
	em = m.G1
	if em == 2 {
		goto aW
	}
	aY = H
	cb = I
	cc = I
	cd = I
aX:
	ev = m.G1
	if ev == 2 {
		goto aY
	}
	aZ = I
aZ:
	eC = m.G1
	if eC == 0 {
		goto a0
	}
	J = aY
	K = cb
	ci = I
	a1 = cc
	ak = cd
	cj = I
a1:
	eF = m.G1
	if eF == 0 {
		goto a2
	}
	a5 = J
	a6 = K
a3:
	eH = m.G1
	cm = 0
	if base.B2i32(eH == cm)|base.B2i32(aZ == cm) != 0 {
		goto a4
	}
a5:
	eJ = m.G1
	if eJ == 0 {
		goto a6
	}
	am = a5
	co = a6
a7:
	eK = m.G1
	if eK != 0 {
		goto a8
	}
	a7 = ak + 12
a9:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(aZ == 1) != 0 {
		goto ba
	}
	cp = am
bb:
	eO = m.G1
	if eO == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cu = 1
	eY = m.G1
	if eY == cu {
		r = ah
		s = h
		t = l
		u = z
		v = i
		w = H
		x = cu
		goto b
	}
	a8 = ct
	goto J
aW:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 16
	eq = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(ai)))
	es = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	et = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aY = er
	cb = es
	cc = eu
	cd = et
	goto aX
r:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = cs
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cq
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a1
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 16
	ct = 0
	goto q
aY:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aZ = eB
	goto aZ
a0:
	eD = m.G0
	ce = 16
	aj = eD - ce
	m.G0 = aj
	a0 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aY
	eE = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(eE+ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = cg & 2147418113
	J = cf
	K = ch
	ci = base.B2i32(ch == 858980353)
	a1 = a0
	ak = aj
	cj = cg
	goto a1
a2:
	if ci != 0 {
		R = J
		S = K
		goto c
	}
	if K == 1145307137 {
		R = J
		S = K
		goto c
	}
	if cj&2 == 0 {
		goto bd
	}
	al = J
	Q = K
be:
	if Q == 858980353 {
		R = al
		S = Q
		goto c
	}
	a3 = base.B2i32(Q == 1145307137)
	if Q == 1145307137 {
		R = al
		S = a3
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(al-4)))
	if a4 != 0 {
		am = a4
		co = a3
		goto a7
	}
	R = a4
	S = a3
c:
	a5 = R
	a6 = S
	goto a3
bd:
	ck = J
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ck-4)))
	a2 = eG & -4
	cl = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cl&2 == 0 {
		ck = a2
		goto bf
	}
	al = a2
	Q = cl & 2147418113
	goto be
a4:
	cn = 0
	m.StepsLeft = b - 1
	Fn10724(m, 16846149, 2, cn)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		cq = a5
		cr = a6
		cs = cn
		goto r
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	a7 = co
	goto a9
ba:
	an = 1
	ao = 0
	m.StepsLeft = b - 1
	eM = Fn10935(m, a1, am, an, a7, ao, ao, ao, ao, an)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == an {
		cq = am
		cr = a7
		cs = an
		goto r
	}
	cp = eM
	goto bb
bc:
	m.G0 = ak + 16
	ct = cp
	goto q
L:
	e1 = *(*int32)(unsafe.Add(a, uint32(z)))
	T = e1
	goto M
N:
	m.StepsLeft = b - 1
	e3 = Fn10936(m, T)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		r = aq
		s = a9
		t = l
		u = z
		v = i
		w = T
		x = 2
		goto b
	}
	ba = e3
	goto O
P:
	p = 0
	e7 = m.G1
	if e7 == 2 {
		goto bg
	}
	bb = p
	bc = p
	cw = p
	cx = p
	cy = p
bh:
	fh = m.G1
	if fh == 2 {
		goto bi
	}
	bd = p
bj:
	fo = m.G1
	if fo == 0 {
		goto bk
	}
	cD = p
	L = cw
	bg = cx
	bh = p
	bi = cy
	cE = p
bl:
	fr = m.G1
	if fr == 0 {
		goto bm
	}
	bm = L
bn:
	ft = m.G1
	cH = 0
	if base.B2i32(ft == cH)|base.B2i32(bd == cH) != 0 {
		goto bo
	}
bp:
	fv = m.G1
	if fv == 0 {
		goto bq
	}
	av = bm
br:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(bd == 1) != 0 {
		goto bs
	}
	cK = av
bt:
	fz = m.G1
	if fz == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fJ = m.G1
	if fJ == 1 {
		r = ar
		s = as
		t = l
		u = z
		v = i
		w = at
		x = 3
		goto b
	}
	cO = cN
	goto Q
bg:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 20
	fb = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(U)))
	fd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(U)+16))
	bb = fc
	bc = fd
	cw = fe
	cx = fg
	cy = ff
	goto bh
t:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = cM
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bb
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bg
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 20
	cN = 0
	goto s
bi:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bd = fn
	goto bj
bk:
	fp = m.G0
	cz = 16
	be = fp - cz
	m.G0 = be
	bf = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = bf
	fq = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	cA = *(*int32)(unsafe.Add(a, uint32(fq+cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = cB & 2147418113
	cD = base.B2i32(cC == 858980353)
	L = cA
	bg = bf
	bh = cC
	bi = be
	cE = cB
	goto bl
bm:
	if cD != 0 {
		V = L
		goto d
	}
	if bh == 1145307137 {
		V = L
		goto d
	}
	if cE&2 == 0 {
		goto bv
	}
	au = L
	bk = bh
bw:
	if bk == 858980353 {
		V = au
		goto d
	}
	if bk == 1145307137 {
		V = au
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(au-4)))
	if bl != 0 {
		av = bl
		goto br
	}
	V = bl
d:
	bm = V
	goto bn
bv:
	cF = L
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cF-4)))
	bj = fs & -4
	cG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cG&2 == 0 {
		cF = bj
		goto bx
	}
	au = bj
	bk = cG & 2147418113
	goto bw
bo:
	cI = 0
	m.StepsLeft = b - 1
	Fn10724(m, 16846149, 2, cI)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		cL = bm
		cM = cI
		goto t
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	W = 0
	m.StepsLeft = b - 1
	fx = Fn10935(m, bg, av, bb, bc, W, W, W, W, W)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	fy = m.G1
	if fy == cJ {
		cL = av
		cM = cJ
		goto t
	}
	cK = fx
	goto bt
bu:
	m.G0 = bi + 16
	cN = cK
	goto s
R:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	cP = G + 16
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	bo = base.B2i32(cQ != 10)
	d = cQ
	aw = cP
	goto S
T:
	if bo != 0 {
		*(*int32)(unsafe.Add(a, uint32(aw))) = 10
		fM = *(*int32)(unsafe.Add(a, uint32(G+20)))
		bp = base.B2i32(d&1 == 0)
		q = fM
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G+20))) = k
	*(*int32)(unsafe.Add(a, uint32(aw))) = c
	goto n
V:
	if bp != 0 {
		goto h
	}
	if c&1 == 0 {
		goto h
	}
	fO = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if fO&1 != 0 {
		goto h
	}
	fP = base.B2i32(c < d)
	if c < d {
		bJ = fP
		bK = c
		bL = i
		goto m
	}
	fQ = base.B2i32(d < c)
	if d < c {
		goto by
	}
	cR = 0
bz:
	aM = fQ
	N = cR
	aN = i
	goto e
h:
	ax = base.B2i32(d == 0)
	goto W
by:
	cR = -1
	goto bz
X:
	if ax != 0 {
		g = ax
		f = c
		e = i
		goto a
	}
	cS = d & 3
	if cS != 0 {
		g = cS
		f = c
		e = i
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = fS&31 - 4
	goto Y
Z:
	switch Y {
	case 0:
		cW = Y
		j = c
		C = i
		goto ad
	case 1:
	default:
		g = Y
		f = c
		e = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cT = *(*int32)(unsafe.Add(a, _consts[24]))
	fU = base.B2i32(B != cT)
	if B != cT {
		g = B
		f = c
		e = fU
		goto a
	}
	fV = base.B2i32(c == 0)
	if c == 0 {
		g = B
		f = c
		e = fV
		goto a
	}
	cU = c & 3
	if cU != 0 {
		g = B
		f = c
		e = cU
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	fW = base.B2i32(cV&31 != 5)
	if cV&31 != 5 {
		g = B
		f = c
		e = fW
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fX = base.B2i32(Z != B)
	if Z != B {
		g = fX
		f = c
		e = Z
		goto a
	}
	fY = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	bq = fY & 4
	if bq != 0 {
		g = bq
		f = c
		e = Z
		goto a
	}
	ay = bq
	az = Z
	goto aa
ab:
	m.StepsLeft = b - 1
	f0 = Fn9531(m, d, c)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		r = ay
		s = c
		t = d
		u = q
		v = az
		w = k
		x = 4
		goto b
	}
	br = f0
	goto ac
ae:
	f4 = base.B2i32(j == 0)
	if j == 0 {
		g = f4
		f = j
		e = C
		goto a
	}
	cX = j & 3
	if cX != 0 {
		g = cX
		f = j
		e = C
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	f5 = base.B2i32(cY&31 != 4)
	if cY&31 != 4 {
		g = f5
		f = j
		e = C
		goto a
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	bs = f6 & 2
	if bs != 0 {
		g = bs
		f = j
		e = C
		goto a
	}
	aA = bs
	goto af
ag:
	bt = 0
	f8 = m.G1
	if f8 == 2 {
		goto bA
	}
	aa = d
	aC = j
	bu = bt
	bv = bt
bB:
	gh = m.G1
	if gh == 2 {
		goto bC
	}
	aD = bt
bD:
	gp = m.G1
	cZ = 0
	if base.B2i32(gp == cZ)|base.B2i32(aD == cZ) != 0 {
		goto bE
	}
	F = bu
bF:
	gs = m.G1
	if gs != 0 {
		goto bG
	}
	aE = base.B2i32(F == 2)
bH:
	gt = m.G1
	if gt == 0 {
		goto bI
	}
	bw = aa
bJ:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(aD == 1) != 0 {
		goto bK
	}
	bx = bw
bL:
	gx = m.G1
	if gx == 0 {
		goto bM
	}
	by = bx
bN:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(aD == 2) != 0 {
		goto bO
	}
bP:
	gA = m.G1
	if gA == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gK = m.G1
	if gK == 1 {
		r = aA
		s = j
		t = d
		u = q
		v = C
		w = k
		x = 5
		goto b
	}
	bE = bD
	goto ah
bA:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 16
	gc = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(aB)))
	ge = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aa = gd
	aC = gg
	bu = ge
	bv = gf
	goto bB
j:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = bC
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bz
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bB
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 16
	bD = 0
	goto i
bC:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	aD = gn
	goto bD
bE:
	m.StepsLeft = b - 1
	gq = Fn7321(m, aa, aC)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		bz = aa
		bA = bu
		bB = bv
		bC = 0
		goto j
	}
	F = gq
	goto bF
bG:
	aE = bv
	goto bH
bI:
	if aE != 0 {
		by = aa
		goto bN
	}
	c0 = 0
	c1 = base.B2i32(F&1 == c0)
	if c1 != c0 {
		bw = c1
		goto bJ
	}
	bD = F >> 1
	goto i
bK:
	m.StepsLeft = b - 1
	gv = Fn7322(m, F)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	gw = m.G1
	if gw == c2 {
		bz = bw
		bA = F
		bB = aE
		bC = c2
		goto j
	}
	bx = gv
	goto bL
bM:
	bD = bx
	goto i
bO:
	m.StepsLeft = b - 1
	Fn4379(m, by, aC, 16850887)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		bz = by
		bA = F
		bB = aE
		bC = 2
		goto j
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aG = g
	goto aj
ak:
	gO = m.G1
	if gO == 2 {
		goto bR
	}
	aI = d
	bF = 135
	bG = 1
	bH = aG
bS:
	gX = m.G1
	gY = m.G1
	if gY == 2 {
		goto bT
	}
	c3 = 0
bU:
	if base.B2i32(gX == 0)|base.B2i32(c3 == 0) != 0 {
		goto bV
	}
	c5 = aI
bW:
	g7 = m.G1
	if g7 == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hh = m.G1
	if hh == 1 {
		r = aG
		s = f
		t = d
		u = q
		v = e
		w = k
		x = 6
		goto b
	}
	aK = c6
	goto al
bR:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 16
	gS = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(aH)))
	gU = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = gT
	bF = gU
	bG = gV
	bH = gW
	goto bS
bY:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = 0
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bH
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 16
	c6 = 0
	goto u
bT:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	c3 = g4
	goto bU
bV:
	c4 = 1
	m.StepsLeft = b - 1
	g5 = Fn10770(m, aI, bF, bG, bH, c4)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == c4 {
		goto bY
	}
	c5 = g5
	goto bW
bX:
	c6 = c5
	goto u
am:
	hj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aL = hj
	goto an
ao:
	m.StepsLeft = b - 1
	hl = Fn4112(m, aK, d, aL)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		r = aK
		s = aL
		t = d
		u = q
		v = e
		w = k
		x = 7
		goto b
	}
	c7 = hl
	goto ap
aq:
	if N == 0 {
		c8 = d
		c9 = q
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if N < 0 {
		c8 = bI
		c9 = k
		goto v
	}
	bJ = bI
	bK = bI
	bL = k
	goto m
v:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = d
	bM = c8
	bN = d
	bO = q
	bP = c9
	goto at
ar:
	da = d
	db = k
	dc = q
	goto as
au:
	m.StepsLeft = b - 1
	Fn4682(m, bN, bM, bO, bP, G)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		r = bM
		s = bN
		t = d
		u = bO
		v = bP
		w = k
		x = 8
		goto b
	}
	goto n
av:
	m.G0 = A + 16
	m.StepsLeft = b
	return 2
}
func Fn5123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ds, dt, du, dv, dw, c, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, aE, k, J, ah, K, bP, bQ, bR int32
	var aF, bS, bT, bU, bV, bW, bX, bY, bZ, dO, dP, dQ, dR, dS, dT, dU int32
	var h, dV, dW, b0, g, aG, dX, b1, dY, f, dZ, aH, b2, d0, b3, b4 int32
	var aI, aJ, b5, b6, b7, b8, aK, d1, b9, ca, cb, aL, aM, aN, cc, cd int32
	var ce, y, cf, L, aO, ai, aP, aQ, aR, aS, cg, N, O, P, Q, d2 int32
	var aj, d3, z, d4, ch, ak, d5, d6, d7, d8, d9, R, ea, eb, ec, ed int32
	var ee, aT, al, ci, aU, cj, ef, eg, eh, ei, ej, ek, el, aV, em, ck int32
	var aW, aX, aY, en, cl, eo, ep, D, eq, cm, er, es, cn, aZ, et, co int32
	var eu, ev, cp, cq, cr, ew, ex, ey, ez, eA, eB, S, eC, eD, eE, cs int32
	var eF, E, eG, ct, eH, T, eI, eJ, eK, eL, eM, U, eN, eO, eP, eQ int32
	var eR, l, a0, cu, a1, a2, eS, eT, eU, eV, eW, eX, eY, am, eZ, e0 int32
	var a3, A, e1, cv, e2, e3, an, e4, cw, a4, ao, e5, e6, cx, e7, cy int32
	var e8, e9, fa, cz, fb, ap, aq, V, fc, a5, fd, fe, a6, ff, a7, a8 int32
	var cA, fg, fh, a9, ba, fi, cB, fj, fk, fl, bb, bc, bd, be, bf, fm int32
	var fn, fo, fp, fq, fr, W, fs, ft, fu, cC, fv, fw, fx, fy, fz, cD int32
	var cE, fA, fB, cF, cG, cH, i, fC, cI, cJ, fD, cK, fE, cL, cM, n int32
	var ar, o, F, fF, cN, cO, cP, bg, fG, cQ, fH, fI, fJ, fK, fL, bh int32
	var fM, fN, fO, as, bi, cR, fP, fQ, fR, fS, fT, fU, fV, cS, fW, fX int32
	var bj, fY, cT, cU, fZ, f0, cV, f1, f2, f3, f4, f5, f6, f7, bk, f8 int32
	var f9, ga, cW, gb, j, gc, p, gd, at, ge, cX, gf, gg, gh, gi, gj int32
	var au, gk, gl, gm, gn, bl, bm, X, cY, gp, gq, gr, gs, gt, gu, gv int32
	var cZ, gw, gx, bn, bo, gy, c0, gz, gA, c1, gB, gC, gD, gE, gF, gG int32
	var gH, av, gI, gJ, gK, c2, gL, c3, G, gM, gN, c4, gO, gP, gQ, gR int32
	var gS, aw, gT, gU, gV, gW, bp, bq, Y, c5, gX, gY, gZ, g0, g1, g2 int32
	var g3, c6, g4, g5, br, bs, g6, c7, g7, g8, c8, g9, ha, hb, hc, hd int32
	var he, hf, ax, hg, hh, hi, c9, hj, Z, hk, da, hl, aa, hm, hn, ho int32
	var hp, hq, ab, hr, hs, ht, hu, hv, q, bt, db, bu, bv, hw, hx, hy int32
	var hz, hA, hB, hC, ay, hD, hE, bw, B, hF, dc, hG, hH, az, hI, dd int32
	var bx, aA, hJ, hK, de, hL, df, hM, hN, hO, dg, hP, aB, aC, ac, hQ int32
	var by, hR, hS, bz, hT, bA, bB, dh, hU, hV, bC, bD, hW, di, hX, hY int32
	var hZ, bE, bF, bG, bH, bI, h0, h1, h2, h3, h4, h5, ad, h6, h7, h8 int32
	var h9, ia, ib, ic, id, ae, af, ag, ie, bJ, ig, ih, r, s, t, u int32
	var v, w, ii, ij, ik, il, im, in, d, io, ip, iq int32
	var x, dj, dk, H, bK, bL, dl, dm, dn, bM, bN, I, do, dp, aD float64
	var C, dq, dr, bO int64
	_, _, _ = fj, hX, ic
	e = 0
	ds = m.G1
	if ds == 2 {
		goto r
	}
	aE = l0
	k = l1
	J = l2
	ah = l3
	K = l4
	bP = e
	bQ = e
	bR = e
	aF = e
	bS = e
	bT = e
	bU = e
	bV = e
	bW = e
	bX = e
	bY = e
	bZ = e
s:
	dO = m.G1
	if dO == 2 {
		goto t
	}
	h = e
u:
	dV = m.G1
	if dV == 0 {
		goto v
	}
	g = bR
	aG = bS
w:
	dX = m.G1
	if dX == 0 {
		goto x
	}
	cc = aE
	cd = K
	ce = bP
	y = bQ
	cf = aF
	L = aG
	aO = bT
	ai = bV
	aP = bW
	aQ = bX
	aR = bY
	aS = bZ
y:
	cg = cc
	N = cd
	O = ce
	P = cf
	Q = bU
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 != 0 {
		goto A
	}
	aj = base.B2i32(N != aP)
B:
	d3 = m.G1
	if d3 == 0 {
		goto C
	}
	z = aj
D:
	d4 = m.G1
	ch = 0
	if base.B2i32(d4 == ch)|base.B2i32(h == ch) != 0 {
		goto E
	}
	E = N
F:
	eG = m.G1
	ct = 0
	if ai&base.B2i32(eG == ct) == ct {
		goto G
	}
H:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
	cD = z
J:
	cE = cD
K:
	fA = m.G1
	if fA == 0 {
		goto L
	}
	cF = cE
	cG = E
M:
	cH = cF
	i = cG
N:
	fC = m.G1
	if fC == 0 {
		goto O
	}
	n = cH
	ar = O
	o = P
	F = Q
P:
	fF = m.G1
	if fF == 0 {
		goto Q
	}
	bg = ar
R:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
	j = bg
T:
	gc = m.G1
	if gc != 0 {
		goto U
	}
	p = base.B2i32(ah == 0)
V:
	gd = m.G1
	if gd == 0 {
		goto W
	}
	at = o
X:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(h == 4) != 0 {
		goto Y
	}
	c3 = at
Z:
	G = c3
aa:
	gM = m.G1
	if gM == 0 {
		goto ab
	}
ac:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(h == 5) != 0 {
		goto ad
	}
	Z = n
ae:
	hk = m.G1
	da = 0
	if ai&base.B2i32(hk == da) == da {
		goto af
	}
ag:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(h == 7) != 0 {
		goto ah
	}
ai:
	ae = j
	af = G
	ag = p
b:
	ie = m.G1
	if ie == 0 {
		goto aj
	}
c:
	ih = m.G1
	if ih == 0 {
		goto ak
	}
al:
	m.StepsLeft = b
	return
r:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 68
	dw = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = dx
	k = dN
	J = dy
	ah = dz
	K = dA
	bP = dB
	bQ = dC
	bR = dD
	aF = dE
	bS = dF
	bT = dG
	bU = dH
	bV = dI
	bW = dJ
	bX = dK
	bY = dL
	bZ = dM
	goto s
a:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = w
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aS
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 68
	m.StepsLeft = b
	return
t:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	h = dU
	goto u
v:
	dW = m.G0
	b0 = dW - 48
	m.G0 = b0
	g = b0
	aG = base.B2i32(k == 2)
	goto w
x:
	if aG != 0 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b1&8192 != 0 {
		goto am
	}
	dY = *(*int32)(unsafe.Add(a, uint32(k+12)))
	f = dY
an:
	dZ = base.B2i32(f < 2)
	if dZ == 0 {
		goto ao
	}
	b7 = aF
	b8 = -2147483648
ap:
	if f < 2 {
		goto c
	}
	aK = K + 1
	d1 = *(*int32)(unsafe.Add(a, _consts[67]))
	b9 = base.B2i32(d1 == aE) & base.B2i32(18 < f)
	if b9 != 0 {
		goto aq
	}
	ca = -1
ar:
	cb = base.B2i32(K+2 < f) & base.B2i32(0 <= K)
	if cb != 0 {
		goto as
	}
	aL = ca
at:
	if b9 != 0 {
		goto au
	}
	aM = 0
av:
	if cb != 0 {
		goto aw
	}
	aN = aM
ax:
	cc = aM
	cd = 1
	ce = aK
	y = f
	cf = b7
	L = aL + aN
	aO = b8
	ai = base.B2i32(J != 2)
	aP = aL
	aQ = aN
	aR = k + 12
	aS = k + 20
	goto y
am:
	f = int32(uint32(b1)>>15) & 127
	goto an
ao:
	aH = f - 1
	b2 = 1000000000
	d0 = base.I32_div_u_s(aH, b2)
	if uint32(b2) < uint32(f) {
		goto ay
	}
	b3 = aH
az:
	x = base.F64_convert_i32_u(b3)
	C = base.I64_reinterpret_f64(x)
	if C <= 4503599627370495 {
		goto aA
	}
	if 9218868437227405311 < uint64(C) {
		dp = x
		goto j
	}
	b4 = -1023
	dq = int64(uint64(C) >> 32)
	if dq != 1072693248 {
		goto aB
	}
	if base.I32_wrap_i64(C) != 0 {
		bO = C
		aI = b4
		aJ = 1072693248
		goto d
	}
	aD = float64(0)
e:
	if uint32(f) < 1000000000 {
		goto aC
	}
	b6 = 10
aD:
	b7 = aH
	b8 = base.I32_trunc_sat_f64_s(aD) + b6
	goto ap
ay:
	b3 = d0
	goto az
j:
	aD = dp
	goto e
d:
	b5 = aJ + 614242
	dj = base.F64_convert_i32_s(int32(uint32(b5)>>20) + aI)
	dk = base.F64_mul(dj, float64(0.30102999566361177))
	H = base.F64_add(base.F64_reinterpret_i64(bO&4294967295|base.I64_extend_i32_u(b5&1048575+1072079006)<<32), float64(-1))
	bK = base.F64_mul(H, base.F64_mul(H, float64(0.5)))
	bL = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(H, bK)) & -4294967296)
	dl = float64(0.4342944818781689)
	dm = base.F64_mul(bL, dl)
	dn = base.F64_add(dk, dm)
	bM = base.F64_div(H, base.F64_add(H, float64(2)))
	bN = base.F64_mul(bM, bM)
	I = base.F64_mul(bN, bN)
	do = base.F64_add(base.F64_mul(bM, base.F64_add(bK, base.F64_add(base.F64_mul(I, base.F64_add(base.F64_mul(I, base.F64_add(base.F64_mul(I, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(bN, base.F64_add(base.F64_mul(I, base.F64_add(base.F64_mul(I, base.F64_add(base.F64_mul(I, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(H, bL), bK))
	dp = base.F64_add(dn, base.F64_add(base.F64_add(dm, base.F64_sub(dk, dn)), base.F64_add(base.F64_mul(do, dl), base.F64_add(base.F64_mul(dj, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(do, bL), float64(2.5082946711645275e-11))))))
	goto j
aE:
	dr = base.I64_reinterpret_f64(base.F64_mul(x, float64(1.8014398509481984e+16)))
	bO = dr
	aI = -1077
	aJ = base.I32_wrap_i64(int64(uint64(dr) >> 32))
	goto d
aA:
	if base.F64_eq(x, float64(0)) != 0 {
		goto aF
	}
	if 0 <= C {
		goto aE
	}
	aD = base.F64_div(base.F64_sub(x, x), float64(0))
	goto e
aF:
	aD = base.F64_div(float64(-1), base.F64_mul(x, x))
	goto e
aB:
	bO = C
	aI = b4
	aJ = base.I32_wrap_i64(dq)
	goto d
aC:
	b6 = 1
	goto aD
aq:
	ca = 9
	goto ar
as:
	aL = aK
	goto at
au:
	aM = f - 13
	goto av
aw:
	aN = f - aK
	goto ax
A:
	aj = cg
	goto B
C:
	if aj != 0 {
		cH = aj
		i = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aQ
	z = g + 32
	goto D
E:
	ak = 0
	d5 = m.G1
	if d5 == 2 {
		goto aG
	}
	aT = 17010513
	al = z
	ci = ak
	aU = ak
	cj = ak
aH:
	ef = m.G1
	if ef == 2 {
		goto aI
	}
	aV = ak
aJ:
	em = m.G1
	if em == 0 {
		goto aK
	}
	aX = ci
	aY = cj
aL:
	en = m.G1
	cl = 0
	if base.B2i32(en == cl)|base.B2i32(aV == cl) != 0 {
		goto aM
	}
	D = aX
aN:
	eq = m.G1
	if eq == 0 {
		goto aO
	}
	aZ = aU
aP:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(aV == 1) != 0 {
		goto aQ
	}
aR:
	ev = m.G1
	if ev == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eF = m.G1
	if eF == 1 {
		r = z
		s = N
		t = O
		u = P
		v = Q
		w = 0
		goto a
	}
	E = cs
	goto F
aG:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 20
	d9 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(R)))
	eb = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aT = ea
	al = ee
	ci = eb
	aU = ec
	cj = ed
	goto aH
l:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = cr
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aT
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aY
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 20
	cs = 0
	goto k
aI:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	aV = el
	goto aJ
aK:
	ck = m.G0
	aW = ck - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = al
	aX = ck
	aY = aW
	goto aL
aM:
	m.StepsLeft = b - 1
	eo = Fn9426(m, 120)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		cp = aX
		cq = aU
		cr = 0
		goto l
	}
	D = eo
	goto aN
aO:
	cm = D + 16
	er = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if er&32 != 0 {
		goto aT
	}
	cn = cm
aU:
	aZ = cn
	goto aP
aT:
	es = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = es
	goto aU
aQ:
	m.StepsLeft = b - 1
	Fn9277(m, D, aZ, aT, al)
	a = m.M
	b = m.StepsLeft
	co = 1
	eu = m.G1
	if eu == co {
		cp = D
		cq = aZ
		cr = co
		goto l
	}
	goto aR
aS:
	m.G0 = aY + 16
	cs = D
	goto k
G:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(h == 1) != 0 {
		goto aV
	}
aW:
	fw = m.G1
	if fw == 0 {
		cE = z
		goto K
	}
	goto H
aV:
	T = 0
	eI = m.G1
	if eI == 2 {
		goto aX
	}
	l = E
	a0 = T
	cu = T
	a1 = T
	a2 = T
aY:
	eS = m.G1
	if eS == 2 {
		goto aZ
	}
	am = T
a0:
	eZ = m.G1
	if eZ == 0 {
		goto a1
	}
	A = cu
a2:
	e1 = m.G1
	cv = 0
	if base.B2i32(e1 == cv)|base.B2i32(am == cv) != 0 {
		goto a3
	}
	an = a0
a4:
	e4 = m.G1
	if e4 == 0 {
		goto a5
	}
	a4 = a1
	ao = a2
a6:
	e5 = m.G1
	if e5 == 0 {
		goto a7
	}
	ap = l
	aq = an
	V = a4
a8:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(am == 1) != 0 {
		goto a9
	}
	a6 = ap
ba:
	ff = m.G1
	if ff == 0 {
		goto bb
	}
	a7 = a6
	a8 = aq
	cA = V
bc:
	fg = m.G1
	if fg == 0 {
		goto bd
	}
	a9 = a7
	ba = cA
be:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(am == 2) != 0 {
		goto bf
	}
f:
	fl = m.G1
	if fl == 0 {
		goto bg
	}
m:
	cC = 1
	fv = m.G1
	if fv == cC {
		r = z
		s = E
		t = O
		u = P
		v = Q
		w = cC
		goto a
	}
	goto aW
aX:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 20
	eM = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(U)))
	eO = *(*int32)(unsafe.Add(a, uint32(U)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(U)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(U)+4))
	l = eN
	a0 = eQ
	cu = eR
	a1 = eO
	a2 = eP
	goto aY
g:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = bf
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bb
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = be
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 20
	goto m
aZ:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	am = eY
	goto a0
a1:
	e0 = m.G0
	a3 = e0 - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = l
	A = a3
	goto a2
a3:
	m.StepsLeft = b - 1
	e2 = Fn8261(m)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		bb = l
		bc = a0
		bd = a1
		be = a2
		bf = 0
		goto g
	}
	an = e2
	goto a4
a5:
	cw = *(*int32)(unsafe.Add(a, _consts[68]))
	a4 = cw
	ao = base.B2i32(an == cw)
	goto a6
a7:
	if ao == 0 {
		goto bh
	}
bi:
	cy = l + 16
	e8 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if e9&32 != 0 {
		goto bj
	}
	cz = cy
bk:
	fb = *(*int32)(unsafe.Add(a, _consts[69]))
	ap = fb
	aq = cz
	V = e8
	goto a8
bh:
	e6 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	cx = *(*int32)(unsafe.Add(a, uint32(e6+8)))
	e7 = base.B2i32(0 <= cx)
	if 0 <= cx {
		a7 = l
		a8 = an
		cA = e7
		goto bc
	}
	goto bi
bj:
	fa = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = fa
	goto bk
a9:
	a5 = 1
	m.StepsLeft = b - 1
	fd = Fn12537(m, aq, a5, V, ap)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == a5 {
		bb = ap
		bc = aq
		bd = V
		be = ao
		bf = a5
		goto g
	}
	a6 = fd
	goto ba
bb:
	if uint32(V) <= uint32(a6) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = A + 8
	goto f
bd:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a7
	fh = *(*int32)(unsafe.Add(a, _consts[70]))
	a9 = fh
	ba = A + 12
	goto be
bf:
	cB = 1
	m.StepsLeft = b - 1
	fj = Fn10856(m, a8, a9, cB, ba)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == cB {
		bb = a9
		bc = a8
		bd = ba
		be = ao
		bf = 2
		goto g
	}
	goto f
bg:
	m.G0 = A + 16
	goto m
I:
	m.StepsLeft = b - 1
	fy = Fn9526(m, J, E)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		r = z
		s = E
		t = O
		u = P
		v = Q
		w = 2
		goto a
	}
	cD = fy
	goto J
L:
	fB = base.B2i32(y <= L)
	if y <= L {
		goto c
	}
	cF = fB
	cG = L
	goto M
O:
	cI = y - i
	if ah != 0 {
		goto bl
	}
	cJ = i
bm:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	cK = fD & 32
	if cK != 0 {
		goto bn
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aS)))
	cL = fE
bo:
	cM = *(*int32)(unsafe.Add(a, uint32(cL+cJ<<2)))
	n = cM
	ar = base.B2i32(cM == 0)
	o = cI
	F = cK
	goto P
bl:
	cJ = cI
	goto bm
bn:
	cL = aR
	goto bo
Q:
	if ar != 0 {
		ae = ar
		af = o
		ag = F
		goto b
	}
	cN = n & 3
	if cN != 0 {
		ae = cN
		af = o
		ag = F
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(n)))
	cP = base.B2i32(cO&31 != 5)
	if cO&31 != 5 {
		ae = cP
		af = o
		ag = F
		goto b
	}
	bg = cP
	goto R
S:
	cQ = 0
	fH = m.G1
	if fH == 2 {
		goto bp
	}
	as = 17014557
	bi = 1
	cR = cQ
bq:
	fP = m.G1
	if fP == 2 {
		goto br
	}
	cS = cQ
bs:
	fW = m.G1
	if fW == 0 {
		goto bt
	}
	bj = cR
bu:
	fY = m.G1
	cT = 0
	if base.B2i32(fY == cT)|base.B2i32(cS == cT) != 0 {
		goto bv
	}
	cV = as
bw:
	f1 = m.G1
	if f1 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gb = m.G1
	if gb == 1 {
		r = n
		s = i
		t = bg
		u = o
		v = F
		w = 3
		goto a
	}
	j = cW
	goto T
bp:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 12
	fL = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(bh)))
	fN = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	as = fM
	bi = fN
	cR = fO
	goto bq
by:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = cU
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = as
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bj
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 12
	cW = 0
	goto n
br:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	cS = fV
	goto bs
bt:
	fX = *(*int32)(unsafe.Add(a, _consts[24]))
	bj = fX
	goto bu
bv:
	cU = 0
	m.StepsLeft = b - 1
	fZ = Fn9419(m, bj, as, bi, cU)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto by
	}
	cV = fZ
	goto bw
bx:
	cW = cV
	goto n
U:
	p = F
	goto V
W:
	if p != 0 {
		G = o
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aO
	at = g + 16
	goto X
Y:
	cX = 0
	gf = m.G1
	if gf == 2 {
		goto bz
	}
	bl = j
	bm = 16994528
	X = at
	cY = cX
bA:
	gp = m.G1
	if gp == 2 {
		goto bB
	}
	cZ = cX
bC:
	gw = m.G1
	if gw == 0 {
		goto bD
	}
	bo = cY
bE:
	gy = m.G1
	c0 = 0
	if base.B2i32(gy == c0)|base.B2i32(cZ == c0) != 0 {
		goto bF
	}
	c1 = X
bG:
	gB = m.G1
	if gB == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gL = m.G1
	if gL == 1 {
		r = n
		s = i
		t = j
		u = at
		v = p
		w = 4
		goto a
	}
	c3 = c2
	goto Z
bz:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 16
	gj = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(au)))
	gl = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bl = gk
	bm = gl
	X = gm
	cY = gn
	goto bA
bI:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = 0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bl
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bo
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 16
	c2 = 0
	goto o
bB:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	cZ = gv
	goto bC
bD:
	gx = m.G0
	bn = gx - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = X
	bo = bn
	goto bE
bF:
	m.StepsLeft = b - 1
	gz = Fn9272(m, bl, bm, X)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto bI
	}
	c1 = gz
	goto bG
bH:
	m.G0 = bo + 16
	c2 = c1
	goto o
ab:
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	goto ac
ad:
	c4 = 0
	gO = m.G1
	if gO == 2 {
		goto bJ
	}
	bp = j
	bq = 17014100
	Y = g
	c5 = c4
bK:
	gX = m.G1
	if gX == 2 {
		goto bL
	}
	c6 = c4
bM:
	g4 = m.G1
	if g4 == 0 {
		goto bN
	}
	bs = c5
bO:
	g6 = m.G1
	c7 = 0
	if base.B2i32(g6 == c7)|base.B2i32(c6 == c7) != 0 {
		goto bP
	}
	c8 = Y
bQ:
	g9 = m.G1
	if g9 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hj = m.G1
	if hj == 1 {
		r = n
		s = i
		t = j
		u = G
		v = p
		w = 5
		goto a
	}
	Z = c9
	goto ae
bJ:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 16
	gS = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(aw)))
	gU = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bp = gT
	bq = gU
	Y = gV
	c5 = gW
	goto bK
bS:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = 0
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bp
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bs
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 16
	c9 = 0
	goto p
bL:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	c6 = g3
	goto bM
bN:
	g5 = m.G0
	br = g5 - 16
	m.G0 = br
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = Y
	bs = br
	goto bO
bP:
	m.StepsLeft = b - 1
	g7 = Fn9272(m, bp, bq, Y)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		goto bS
	}
	c8 = g7
	goto bQ
bR:
	m.G0 = bs + 16
	c9 = c8
	goto p
af:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(h == 6) != 0 {
		goto bT
	}
bU:
	ia = m.G1
	if ia == 0 {
		ae = j
		af = G
		ag = p
		goto b
	}
	goto ag
bT:
	aa = 0
	hm = m.G1
	if hm == 2 {
		goto bV
	}
	q = Z
	bt = aa
	db = aa
	bu = aa
	bv = aa
bW:
	hw = m.G1
	if hw == 2 {
		goto bX
	}
	ay = aa
bY:
	hD = m.G1
	if hD == 0 {
		goto bZ
	}
	B = db
b0:
	hF = m.G1
	dc = 0
	if base.B2i32(hF == dc)|base.B2i32(ay == dc) != 0 {
		goto b1
	}
	az = bt
b2:
	hI = m.G1
	if hI == 0 {
		goto b3
	}
	bx = bu
	aA = bv
b4:
	hJ = m.G1
	if hJ == 0 {
		goto b5
	}
	aB = q
	aC = az
	ac = bx
b6:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(ay == 1) != 0 {
		goto b7
	}
	bz = aB
b8:
	hT = m.G1
	if hT == 0 {
		goto b9
	}
	bA = bz
	bB = aC
	dh = ac
ca:
	hU = m.G1
	if hU == 0 {
		goto cb
	}
	bC = bA
	bD = dh
cc:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(ay == 2) != 0 {
		goto cd
	}
h:
	hZ = m.G1
	if hZ == 0 {
		goto ce
	}
q:
	h9 = m.G1
	if h9 == 1 {
		r = Z
		s = i
		t = j
		u = G
		v = p
		w = 6
		goto a
	}
	goto bU
bV:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 20
	hq = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(ab)))
	hs = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	q = hr
	bt = hu
	db = hv
	bu = hs
	bv = ht
	goto bW
i:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = bI
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bE
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bH
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 20
	goto q
bX:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	ay = hC
	goto bY
bZ:
	hE = m.G0
	bw = hE - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = q
	B = bw
	goto b0
b1:
	m.StepsLeft = b - 1
	hG = Fn8261(m)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		bE = q
		bF = bt
		bG = bu
		bH = bv
		bI = 0
		goto i
	}
	az = hG
	goto b2
b3:
	dd = *(*int32)(unsafe.Add(a, _consts[68]))
	bx = dd
	aA = base.B2i32(az == dd)
	goto b4
b5:
	if aA == 0 {
		goto cf
	}
cg:
	df = q + 16
	hM = *(*int32)(unsafe.Add(a, uint32(q+12)))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if hN&32 != 0 {
		goto ch
	}
	dg = df
ci:
	hP = *(*int32)(unsafe.Add(a, _consts[69]))
	aB = hP
	aC = dg
	ac = hM
	goto b6
cf:
	hK = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	de = *(*int32)(unsafe.Add(a, uint32(hK+8)))
	hL = base.B2i32(0 <= de)
	if 0 <= de {
		bA = q
		bB = az
		dh = hL
		goto ca
	}
	goto cg
ch:
	hO = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = hO
	goto ci
b7:
	by = 1
	m.StepsLeft = b - 1
	hR = Fn12537(m, aC, by, ac, aB)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == by {
		bE = aB
		bF = aC
		bG = ac
		bH = aA
		bI = by
		goto i
	}
	bz = hR
	goto b8
b9:
	if uint32(ac) <= uint32(bz) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = B + 8
	goto h
cb:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bA
	hV = *(*int32)(unsafe.Add(a, _consts[70]))
	bC = hV
	bD = B + 12
	goto cc
cd:
	di = 1
	m.StepsLeft = b - 1
	hX = Fn10856(m, bB, bC, di, bD)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == di {
		bE = bC
		bF = bB
		bG = bD
		bH = aA
		bI = 2
		goto i
	}
	goto h
ce:
	m.G0 = B + 16
	goto q
ah:
	m.StepsLeft = b - 1
	ic = Fn9526(m, J, Z)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		r = Z
		s = i
		t = j
		u = G
		v = p
		w = 7
		goto a
	}
	goto ai
aj:
	bJ = i + 1
	ig = base.B2i32(bJ < y)
	if bJ < y {
		cg = ig
		N = bJ
		O = ae
		P = af
		Q = ag
		goto z
	}
	goto c
ak:
	m.G0 = g + 48
	goto al
}
func Fn5714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc, c, d, ah int32
	var f, k, ai, bd, be, bf, bg, bh, bi, bj, l, bk, bl, aj, bm, ak int32
	var g, bn, al, K, u, am, an, L, ao, N, v, ap, aq, w, O, ar int32
	var bo, n, as, bp, at, au, P, x, av, aw, Q, ax, R, y, ay, az int32
	var z, aA, A, B, S, aB, aC, bq, T, br, aD, bs, U, C, aE, aF int32
	var V, aG, W, D, aH, aI, E, X, aJ, bt, o, p, q, r, aK, aL int32
	var aM, aN, h, bu, aO, aP, aQ, bv, aR, Y, Z, aa, aS, bw, bx, by int32
	var bz, bA, ab, aT, bB, ac, F, bC, aU, aV, ad, bD, aW, bE, bF, aX int32
	var aY, bG, ae, bH, bI, bJ, bK, bL, af, aZ, bM, ag, s, bN, G, bO int32
	var bP, a0, bQ, a1, bR, t, bS, bT, bU, bV, bW, H, I, J, bX, bY int32
	var bZ, b0, b1, b2, i, b3, b4, b5 int32
	_ = bm
	j = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	c = l0
	d = l1
	ah = j
	f = j
	k = j
	ai = j
i:
	bd = m.G1
	if bd == 2 {
		goto j
	}
	l = j
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	aK = d
	aL = ah
	aM = f
	aN = k
	h = ai
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	aR = aK
	Y = aL
	Z = aM
	aa = aN
o:
	aS = aR
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto q
	}
	F = aS
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	ad = F
t:
	bD = m.G1
	aW = 0
	if base.B2i32(bD == aW)|base.B2i32(l == aW) != 0 {
		goto u
	}
v:
	bF = m.G1
	if bF == 0 {
		goto w
	}
	ae = ad
d:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	s = ae
y:
	bN = m.G1
	if bN == 0 {
		goto z
	}
	G = c
A:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
	a1 = G
C:
	bR = m.G1
	if bR == 0 {
		goto a
	}
	t = a1
D:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
F:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
a:
	bW = m.G1
	if bW == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = a7
	d = bc
	ah = a8
	f = a9
	k = ba
	ai = bb
	goto i
b:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = J
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = h
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 24
	m.StepsLeft = b
	return
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	l = bj
	goto k
l:
	bl = m.G0
	aj = bl - 16
	m.G0 = aj
	if uint32(d|l2) <= 8191 {
		goto J
	}
	n = *(*int32)(unsafe.Add(a, _consts[71]))
	if n == 0 {
		A = f
		B = k
		goto e
	}
	as = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = as
	if as < n {
		goto K
	}
	P = 0 - n
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	av = x - P
	if uint32(x) < uint32(av) {
		goto M
	}
	aw = av
N:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if x == Q {
		goto O
	}
	ax = Q
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if x != Q {
		goto L
	}
	R = c + 4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(R)))
	ay = y - P
	if uint32(ay) <= uint32(y) {
		goto R
	}
	az = 0
S:
	z = *(*int32)(unsafe.Add(a, uint32(R)))
	if y == z {
		goto T
	}
	aA = z
U:
	*(*int32)(unsafe.Add(a, uint32(R))) = aA
	if y != z {
		goto Q
	}
	A = z
	B = P
e:
	if uint32(d) <= uint32(l2) {
		goto V
	}
	S = d - l2
	aB = A
	aC = B
W:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = S + bq
	T = c + 4
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	aD = S + br
	*(*int32)(unsafe.Add(a, uint32(T))) = aD
	o = aD
	p = T
	q = aB
	r = aC
c:
	aK = o
	aL = p
	aM = q
	aN = r
	h = aj
	goto m
V:
	bs = base.B2i32(d == l2)
	if d == l2 {
		o = d
		p = bs
		q = A
		r = B
		goto c
	}
	U = l2 - d
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = C - U
	if uint32(C) < uint32(aE) {
		goto Y
	}
	aF = aE
Z:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == V {
		goto aa
	}
	aG = V
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if C != V {
		goto X
	}
	W = c + 4
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(W)))
	aH = D - U
	if uint32(aH) <= uint32(D) {
		goto ad
	}
	aI = 0
ae:
	E = *(*int32)(unsafe.Add(a, uint32(W)))
	X = base.B2i32(E == D)
	if E == D {
		goto af
	}
	aJ = E
ag:
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ
	bt = base.B2i32(X == 0)
	if X == 0 {
		goto ac
	}
	o = bt
	p = X
	q = U
	r = E
	goto c
J:
	bm = 20112452
	ak = *(*int32)(unsafe.Add(a, _consts[71]))
	g = ak + (d - l2)
	*(*int32)(unsafe.Add(a, _consts[71])) = g
	bn = base.B2i32(4294950912 < uint32(g+-8192))
	if 4294950912 < uint32(g+-8192) {
		o = bn
		p = ak
		q = f
		r = k
		goto c
	}
	al = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = al
	if al < g {
		S = g
		aB = f
		aC = k
		goto W
	}
	K = 0 - g
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	am = u - K
	if uint32(u) < uint32(am) {
		goto ai
	}
	an = am
aj:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if u == L {
		goto ak
	}
	ao = L
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if u != L {
		goto ah
	}
	N = c + 4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(N)))
	ap = v - K
	if uint32(ap) <= uint32(v) {
		goto an
	}
	aq = 0
ao:
	w = *(*int32)(unsafe.Add(a, uint32(N)))
	O = base.B2i32(w == v)
	if w == v {
		goto ap
	}
	ar = w
aq:
	*(*int32)(unsafe.Add(a, uint32(N))) = ar
	bo = base.B2i32(O == 0)
	if O == 0 {
		goto am
	}
	o = bo
	p = O
	q = K
	r = w
	goto c
ai:
	an = 0
	goto aj
ak:
	ao = an
	goto al
an:
	aq = ap
	goto ao
ap:
	ar = aq
	goto aq
K:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n + bp
	at = c + 4
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + n
	A = f
	B = au
	goto e
M:
	aw = 0
	goto N
O:
	ax = aw
	goto P
R:
	az = ay
	goto S
T:
	aA = az
	goto U
Y:
	aF = 0
	goto Z
aa:
	aG = aF
	goto ab
ad:
	aI = aH
	goto ae
af:
	aJ = aI
	goto ag
n:
	if l3 != 0 {
		goto a
	}
	if l4 == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = c + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	bv = base.B2i32(uint32(aO) <= uint32(aQ))
	if uint32(aO) <= uint32(aQ) {
		goto a
	}
	aR = bv
	Y = aP
	Z = c + 16
	aa = c + 1340
	goto o
q:
	bx = *(*int32)(unsafe.Add(a, _consts[72]))
	if base.B2i32(bx != 0) == 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if by&8 != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[73]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+608)))
	if bA != 0 {
		goto a
	}
	ab = 0
	aT = *(*int32)(unsafe.Add(a, _consts[72]))
	if aT == ab {
		ac = ab
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aT+168)))
	if bB != 0 {
		ac = ab
		goto f
	}
	ac = 1
f:
	F = base.B2i32(ac == 0)
	goto r
s:
	if F != 0 {
		ae = F
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	aV = base.B2i32(aU == 0)
	if aU == 0 {
		ae = aV
		goto d
	}
	ad = aV
	goto t
u:
	m.StepsLeft = b - 1
	Fn5568(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		H = c
		I = ad
		J = 0
		goto b
	}
	goto v
w:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(Y)))
	bG = base.B2i32(uint32(aY) < uint32(aX))
	if uint32(aY) < uint32(aX) {
		aS = bG
		goto p
	}
	goto a
x:
	bI = *(*int32)(unsafe.Add(a, _consts[73]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+608)))
	if bJ != 0 {
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bK&8 != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, _consts[72]))
	if base.B2i32(bL != 0) == 0 {
		goto a
	}
	af = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[72]))
	if aZ == af {
		ag = af
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aZ+168)))
	if bM != 0 {
		ag = af
		goto g
	}
	ag = 1
g:
	s = ag
	goto y
z:
	if s != 0 {
		t = c
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 512
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	G = h + 8
	goto A
B:
	m.StepsLeft = b - 1
	bP = Fn10079(m, 2765, G)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bQ = m.G1
	if bQ == a0 {
		H = G
		I = s
		J = a0
		goto b
	}
	a1 = bP
	goto C
E:
	m.StepsLeft = b - 1
	Fn5568(m, t)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		H = t
		I = s
		J = 2
		goto b
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn5647(m, t, 512)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		H = t
		I = s
		J = 3
		goto b
	}
	goto a
H:
	m.G0 = h + 16
	goto I
}
func Fn5877(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, bK, bL, bM, bN, bO, g, bP, bQ, bR, bS, bT, bU, bV, bW, b int32
	var d, aR, aS, aT, aU, aj, C, bX, bY, bZ, b0, b1, b2, b3, h, b4 int32
	var b5, aV, b6, ak, b7, b8, b9, ca, al, aW, cb, am, aX, cc, cd, aY int32
	var aZ, a0, a1, an, ce, a2, cf, cg, ao, ch, a3, x, N, y, D, ci int32
	var ap, a4, a5, O, E, a6, aq, a7, a8, P, ar, as, F, Q, at, au int32
	var cj, ck, G, a9, cl, cm, av, aw, ax, ay, ba, cn, bb, co, cp, bc int32
	var bd, be, cq, R, az, cr, aA, cs, bf, S, T, i, ct, bg, cu, cv int32
	var bh, cw, cx, bi, bj, bk, bl, n, e, bm, aB, z, aC, cy, cz, U int32
	var cA, cB, bn, cC, V, W, j, cD, bo, cE, cF, bp, H, X, cG, aD int32
	var aE, cH, cI, aF, cJ, A, cK, aG, Y, aH, cL, cM, I, J, K, cN int32
	var bq, br, bs, aI, bt, bu, bv, cO, Z, aJ, aa, ab, L, ac, ad, cP int32
	var ae, cQ, cR, cS, bw, cT, aK, cU, bx, af, ag, cV, aL, cW, cX, cY int32
	var cZ, c0, ah, c1, c2, c3, c4, f, o, by, bz, c5, c6, c7, c8, c9 int32
	var da, db, bA, dc, aM, dd, aN, aO, B, de, bB, df, dg, aP, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, ai, dq, dr, ds, dt, bC, bD, bE, bF int32
	var bG, bH, bI, du, dv, dw, p, q, r, s, t, u, v, w, dx, dy int32
	var dz, dA, dB, dC, k, dD, dE, dF, bJ int32
	var dG, dH, dI, aQ, dJ, dK int64
	l = 0
	bK = m.G1
	if bK == 2 {
		goto j
	}
	b = l0
	d = l1
	aR = l
	aS = l
	aT = l
	aU = l
	aj = l
	C = l
k:
	bX = m.G1
	if bX == 2 {
		goto l
	}
	h = l
m:
	b4 = m.G1
	if b4 == 0 {
		goto n
	}
	x = aR
	N = aS
	y = aT
	D = aU
o:
	ci = m.G1
	if ci == 0 {
		goto p
	}
	S = x
	T = N
	i = aj
q:
	ct = m.G1
	bg = 0
	if base.B2i32(ct == bg)|base.B2i32(h == bg) != 0 {
		goto r
	}
	bh = S
s:
	cw = m.G1
	if cw == 0 {
		goto t
	}
	bj = d
	bk = bh
	bl = D
u:
	n = bj
	e = bk
	bm = T
	aB = y
	z = bl
	aC = C
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cy = m.G1
	if cy == 0 {
		goto w
	}
	U = bm
x:
	cA = m.G1
	if cA == 0 {
		goto y
	}
	V = U
	W = aB
	j = aC
z:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
B:
	cF = m.G1
	if cF == 0 {
		goto C
	}
	H = V
	X = W
D:
	cG = m.G1
	if cG == 0 {
		goto E
	}
	aE = X
F:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
H:
	aF = aE
f:
	cJ = m.G1
	if cJ == 0 {
		goto I
	}
	Y = H
	aH = aF
J:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
L:
	I = Y
	J = aH
	K = j
c:
	cN = m.G1
	if cN == 0 {
		goto M
	}
	bt = n
	bu = e
	bv = z
N:
	cO = m.G1
	if cO == 0 {
		goto d
	}
	Z = bt
	aJ = bu
	aa = I
	ab = J
	L = bv
	ac = i
	ad = K
O:
	cP = m.G1
	if cP == 0 {
		goto P
	}
	ae = Z
Q:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
	bw = ae
S:
	cT = m.G1
	if cT == 0 {
		goto T
	}
	aK = bw
U:
	cU = m.G1
	if cU == 0 {
		goto V
	}
	af = aK
	ag = aJ
W:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
Y:
	bC = af
	bD = ag
	bE = aa
	bF = ab
	bG = L
	bH = ac
	bI = ad
Z:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
d:
	dw = m.G1
	if dw == 0 {
		goto ab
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
	g = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = bP
	d = bW
	aR = bQ
	aS = bR
	aT = bS
	aU = bT
	aj = bU
	C = bV
	goto k
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = w
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = v
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 32
	m.StepsLeft = c
	return 0
l:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	h = b3
	goto m
n:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = b5 & 16777216
	if aV != 0 {
		goto ac
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ca & -16777217
ad:
	if b == 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if al&31 != 26 {
		goto b
	}
	if al&127002 == 53274 {
		goto b
	}
	if al&131072 != 0 {
		goto ae
	}
	aW = 1610612736
af:
	am = aW
ag:
	aX = 66584576
	if am&aX != aX {
		goto ah
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(cc+16))))
	aY = cd
ai:
	aZ = aY - 20
	a0 = 39
	if uint32(aZ) < uint32(a0) {
		goto aj
	}
	a1 = a0
ak:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an&32768 == 0 {
		goto al
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d+28)))
	a2 = ce
am:
	if uint32(int32(uint32(a1)>>3)) < uint32(a2) {
		goto an
	}
	ao = an
ao:
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = 32768
	x = ao
	N = ao & a3
	y = aV
	D = ch & a3
	goto o
ac:
	b6 = m.G0
	ak = b6 - 16
	m.G0 = ak
	b7 = *(*int32)(unsafe.Add(a, _consts[64]))
	if b7 == 0 {
		goto ap
	}
aq:
	m.G0 = ak + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b9 | 16777216
	goto ad
ap:
	m.StepsLeft = c - 1
	b8 = Fn10996(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = b8
	goto aq
b:
	cb = *(*int32)(unsafe.Add(a, uint32(b+8)))
	am = cb
	goto ag
ae:
	aW = 1879048193
	goto af
ah:
	aY = int32(uint32(am)>>17)&508 + 12
	goto ai
aj:
	a1 = aZ
	goto ak
al:
	a2 = int32(uint32(an)>>16) & 15
	goto am
an:
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cf | 32768
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = cg
	goto ao
p:
	if N != 0 {
		Z = d
		aJ = x
		aa = N
		ab = y
		L = D
		ac = aj
		ad = C
		goto O
	}
	ap = b + 16
	if D == 0 {
		goto ar
	}
	if y != 0 {
		goto as
	}
	bf = 19360000
at:
	S = int32(uint32(x)>>16) & 15
	T = bf
	i = ap
	goto q
ar:
	a4 = 15
	a5 = int32(uint32(x)>>20) & a4
	O = int32(uint32(x)>>16) & a4
	if a5 != O {
		goto au
	}
	be = d + 16
	cq = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cq
	if O == 0 {
		az = a5
		goto g
	}
	R = O << 3
	if R == 0 {
		az = R
		goto g
	}
	bJ = 20
	base.MemoryCopy(m, b+bJ, d+bJ, R)
	az = R
g:
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = cr&-15728641 | O<<20
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cs&983040 | aA&-983041
	bC = d
	bD = aA
	bE = az
	bF = y
	bG = be
	bH = ap
	bI = C
	goto Z
au:
	E = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = int32(uint32(a6) >> 20)
	a7 = aq & 15
	if a7 == E {
		goto e
	}
	a8 = 16
	P = d + a8
	ar = b + 20
	as = b + a8
	if a7 != 1 {
		goto av
	}
	ax = E
	ay = E
aw:
	ba = ay + P
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cn == 0 {
		goto e
	}
	bb = 3
	dI = *(*int64)(unsafe.Add(a, uint32(d+20+ay<<(uint(bb)%32))))
	*(*int64)(unsafe.Add(a, uint32(ar+ax<<(uint(bb)%32)))) = dI
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	*(*uint8)(unsafe.Add(a, uint32(ax+as))) = uint8(co)
e:
	cp = *(*int32)(unsafe.Add(a, uint32(b)))
	bc = 16
	bd = int32(uint32(a6)>>(uint(bc)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(b))) = cp&-16711681 | bd<<20 | bd<<(uint(bc)%32)
	m.StepsLeft = c
	return b
av:
	F = E
	Q = 0
	at = E
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = at + P
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cj != 0 {
		goto ay
	}
	G = F
az:
	a9 = au + 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if cl != 0 {
		goto aA
	}
	av = G
aB:
	aw = at + 2
	if aq&14 != aw {
		F = av
		Q = Q + 16
		at = aw
		goto ax
	}
	if aq&1 == 0 {
		goto e
	}
	ax = av
	ay = aw
	goto aw
ay:
	dG = *(*int64)(unsafe.Add(a, uint32(Q+P+4)))
	*(*int64)(unsafe.Add(a, uint32(ar+F<<3))) = dG
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(F+as))) = uint8(ck)
	G = F + 1
	goto az
aA:
	dH = *(*int64)(unsafe.Add(a, uint32(Q+P+12)))
	*(*int64)(unsafe.Add(a, uint32(ar+G<<3))) = dH
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	*(*uint8)(unsafe.Add(a, uint32(G+as))) = uint8(cm)
	av = G + 1
	goto aB
as:
	bf = 19359888
	goto at
r:
	m.StepsLeft = c - 1
	cu = Fn9282(m, i, T, S)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		p = d
		q = S
		r = T
		s = y
		t = D
		u = i
		v = C
		w = 0
		goto a
	}
	bh = cu
	goto s
t:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = int32(uint32(cx)>>20) & 15
	if bi == 0 {
		goto d
	}
	bj = d + 16
	bk = d + 24
	bl = bi
	goto u
w:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	U = base.B2i32(cz == 0)
	goto x
y:
	if U != 0 {
		I = U
		J = aB
		K = aC
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = e - 4
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	V = bn
	W = cC
	j = cB
	goto z
A:
	m.StepsLeft = c - 1
	Fn9307(m, i, W, j)
	a = m.M
	c = m.StepsLeft
	bo = 1
	cE = m.G1
	if cE == bo {
		p = n
		q = e
		r = V
		s = W
		t = z
		u = i
		v = j
		w = bo
		goto a
	}
	goto B
C:
	bp = *(*int32)(unsafe.Add(a, uint32(V)))
	H = bp
	X = base.B2i32(bp == 0)
	goto D
E:
	if X != 0 {
		aF = X
		goto f
	}
	aD = H & 3
	if aD != 0 {
		aF = aD
		goto f
	}
	aE = aD
	goto F
G:
	m.StepsLeft = c - 1
	Fn5526(m, b, H)
	a = m.M
	c = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		p = n
		q = e
		r = H
		s = aE
		t = z
		u = i
		v = j
		w = 2
		goto a
	}
	goto H
I:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	cK = base.B2i32(A == 0)
	if A == 0 {
		I = A
		J = cK
		K = j
		goto c
	}
	aG = A & 3
	if aG != 0 {
		I = A
		J = aG
		K = j
		goto c
	}
	Y = A
	aH = aG
	goto J
K:
	m.StepsLeft = c - 1
	Fn5526(m, b, Y)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		p = n
		q = e
		r = Y
		s = aH
		t = z
		u = i
		v = j
		w = 3
		goto a
	}
	goto L
M:
	bq = 1
	br = n + bq
	bs = e + 8
	aI = z - bq
	if aI != 0 {
		n = br
		e = bs
		bm = I
		aB = J
		z = aI
		aC = K
		goto v
	}
	bt = br
	bu = bs
	bv = aI
	goto N
P:
	if L != 0 {
		aK = Z
		goto U
	}
	ae = Z + 16
	goto Q
R:
	m.StepsLeft = c - 1
	cR = Fn9316(m, ae, 2826, b)
	a = m.M
	c = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		p = ae
		q = aJ
		r = aa
		s = ab
		t = L
		u = ac
		v = ad
		w = 4
		goto a
	}
	bw = cR
	goto S
T:
	m.StepsLeft = c
	return b
V:
	bx = 16
	af = aK + bx
	ag = b + bx
	goto W
X:
	aL = 0
	cW = m.G1
	if cW == 2 {
		goto aC
	}
	f = ag
	o = af
	by = aL
	bz = aL
aD:
	c5 = m.G1
	if c5 == 2 {
		goto aE
	}
	bA = aL
aF:
	dc = m.G1
	if dc == 0 {
		goto aG
	}
	aO = by
	B = bz
aH:
	de = m.G1
	bB = 0
	if base.B2i32(de == bB)|base.B2i32(bA == bB) != 0 {
		goto aI
	}
	aP = aO
aJ:
	dh = m.G1
	if dh == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dt = m.G1
	if dt == 1 {
		p = af
		q = ag
		r = aa
		s = ab
		t = L
		u = ac
		v = ad
		w = 5
		goto a
	}
	goto Y
aC:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 16
	c0 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	f = c1
	o = c2
	by = c4
	bz = c3
	goto aD
aL:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = f
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aO
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	goto h
aE:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bA = db
	goto aF
aG:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 5 <= uint32(aM) {
		goto aM
	}
	aN = 0
aN:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(f))) = aQ
	aO = aN
	B = int32(int64(aN) + int64(int32(12)<<(uint(aM)%32)))
	goto aH
aM:
	dd = *(*int32)(unsafe.Add(a, uint32(aM<<3)+uint32(_consts[74])))
	aN = dd << 2
	goto aN
aI:
	m.StepsLeft = c - 1
	df = Fn5695(m, B)
	a = m.M
	c = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aL
	}
	aP = df
	goto aJ
aK:
	di = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = di
	dJ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(f))) = dK
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aP
	if B == 0 {
		goto i
	}
	if B == 0 {
		goto i
	}
	dj = *(*int32)(unsafe.Add(a, uint32(o+20)))
	base.MemoryCopy(m, aP, dj, B)
i:
	goto h
aa:
	m.StepsLeft = c - 1
	Fn5628(m, b)
	a = m.M
	c = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		p = bC
		q = bD
		r = bE
		s = bF
		t = bG
		u = bH
		v = bI
		w = 6
		goto a
	}
	goto d
ab:
	m.StepsLeft = c
	return b
}
func Fn6246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, cb, cc, cd, ce, cf, s, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var d, u, c, G, bb, H, bc, az, B, cp, cq, cr, cs, ct, cu, cv int32
	var e, cw, cx, bd, V, f, cy, W, X, cz, be, bf, cA, cB, aA, cC int32
	var aB, Y, cD, Z, cE, cF, cG, cH, cI, aC, cJ, cK, cL, v, I, bg int32
	var cM, cN, cO, cP, cQ, cR, cS, aD, cT, C, cU, cV, bh, bi, bj, aa int32
	var ab, cW, aE, bk, cX, bl, cY, cZ, c0, bm, c1, bn, ac, ad, c2, bo int32
	var c3, c4, bp, bq, br, c5, c6, c7, c8, c9, da, aF, db, dc, dd, bs int32
	var bt, de, g, df, ae, dg, J, bu, af, ag, ah, dh, ai, di, dj, dk int32
	var dl, dm, aG, dn, do, dp, K, bv, bw, dq, dr, ds, dt, du, dv, dw int32
	var L, dx, dy, bx, by, w, bz, N, dz, dA, dB, bA, dC, dD, aH, dE int32
	var aj, dF, O, dG, dH, bB, dI, ak, dJ, bC, dK, al, dL, dM, dN, aI int32
	var dO, aJ, dP, dQ, dR, am, an, ao, dS, dT, dU, dV, dW, dX, aK, dY int32
	var dZ, d0, bD, d1, bE, d2, bF, bG, bH, d3, bI, bJ, aL, aM, P, d4 int32
	var Q, R, d5, d6, d7, ap, d8, aN, d9, ea, eb, ec, ed, aO, ee, ef int32
	var eg, D, bK, bL, eh, ei, ej, ek, el, em, en, aq, eo, ep, aP, ar int32
	var S, eq, bM, er, es, as, et, eu, ev, bN, bO, ew, bP, ex, ey, ez int32
	var aQ, eA, eB, eC, eD, aR, aS, aT, eE, eF, eG, eH, eI, eJ, aU, eK int32
	var eL, eM, eN, eO, at, eP, bQ, eQ, eR, bR, x, bS, E, y, eS, eT int32
	var T, h, eU, bT, eV, eW, eX, eY, eZ, e0, e1, e2, aV, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, bU, fb, fc, fd, fe, ff, fg, fh, bV, fi, fj int32
	var fk, fl, fm, fn, fo, au, fp, aW, fq, fr, bW, bX, fs, av, ft, bY int32
	var bZ, fu, b0, aw, ax, F, fv, fw, fx, z, fy, b1, aX, fz, fA, fB int32
	var i, fC, aY, fD, b2, aZ, a0, a1, a2, fE, fF, fG, U, fH, fI, fJ int32
	var b3, a3, b4, b5, b6, fK, fL, a4, fM, fN, fO, fP, fQ, fR, a5, fS int32
	var fT, fU, ay, a6, a7, fV, fW, fX, fY, fZ, f0, f1, a8, f2, b7, f3 int32
	var f4, a9, f5, b8, f6, f7, b9, ca, f8, f9, ga, gb, gc, gd, ba, ge int32
	var gf, gg, gh, gi, j, k, l, n, o, p, q, r, gj, gk, gl, gm int32
	var gn, gp, t, gq, gr, gs int32
	var gt, gu int64
	_, _ = fb, fI
	A = 0
	cb = m.G1
	if cb == 2 {
		goto n
	}
	d = l0
	u = l1
	c = l2
	G = l3
	bb = A
	H = A
	bc = A
	az = A
	B = A
o:
	cp = m.G1
	if cp == 2 {
		goto p
	}
	e = A
q:
	cw = m.G1
	if cw == 0 {
		goto r
	}
	V = bb
	f = bc
s:
	cy = m.G1
	if cy == 0 {
		goto t
	}
	W = V
	X = az
u:
	cz = m.G1
	be = 0
	if base.B2i32(cz == be)|base.B2i32(e == be) != 0 {
		goto v
	}
	aA = W
w:
	cC = m.G1
	if cC == 0 {
		x = aA
		bS = H
		E = X
		y = B
		goto x
	}
	aB = aA
	Y = X
y:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	g = H
A:
	df = m.G1
	if df != 0 {
		goto B
	}
	ae = base.B2i32(g == 0)
C:
	dg = m.G1
	if dg == 0 {
		goto D
	}
	af = ae
	ag = Y
	ah = B
E:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	bE = af
G:
	d2 = m.G1
	if d2 == 0 {
		aL = ag
		aM = ah
		P = g
		goto e
	}
	bF = bE
	bG = ag
	bH = ah
H:
	d3 = m.G1
	if d3 != 0 {
		goto I
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = bI
	bJ = bI
J:
	aL = bG
	aM = bH
	P = bJ
e:
	d4 = m.G1
	if d4 == 0 {
		goto K
	}
	Q = aL
	R = aM
L:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	ap = P
N:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	eO = m.G1
	if eO != 0 {
		goto Q
	}
	at = f + 8
R:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	bR = g
T:
	x = ap
	bS = bR
	E = Q
	y = at
x:
	eS = m.G1
	if eS == 0 {
		goto U
	}
	T = u
	h = bS
V:
	eU = m.G1
	if E != 0 {
		goto W
	}
	bT = 1
X:
	if bT != 0 {
		goto Y
	}
	bX = d
Z:
	fs = m.G1
	if fs != 0 {
		goto aa
	}
	av = base.B2i32(h == 0)
ab:
	ft = m.G1
	if ft == 0 {
		goto ac
	}
	aw = av
	ax = T
	F = E
ad:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(e == 8) != 0 {
		goto ae
	}
	z = ax
af:
	fy = m.G1
	if fy == 0 {
		goto ag
	}
	aX = aw
ah:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 9) != 0 {
		goto ai
	}
	i = aX
aj:
	fC = m.G1
	if fC == 0 {
		goto ak
	}
	a1 = c
	a2 = h
al:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 10) != 0 {
		goto am
	}
	U = a2
an:
	fH = m.G1
	if fH == 0 {
		goto ao
	}
	b3 = i
	a3 = z
	b4 = a1
	b5 = U
	b6 = F
ap:
	fK = m.G1
	if fK == 0 {
		goto aq
	}
	a4 = b3
ar:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 11) != 0 {
		goto as
	}
at:
	gi = m.G1
	if gi == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 36
	cf = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(s)+32))
	co = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = cg
	u = co
	c = ch
	G = ci
	bb = cj
	H = ck
	bc = cl
	az = cm
	B = cn
	goto o
a:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = r
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = q
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 36
	m.StepsLeft = b
	return 0
p:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	e = cv
	goto q
r:
	cx = m.G0
	bd = cx - 112
	m.G0 = bd
	V = base.B2i32(d != 2)
	f = bd
	goto s
t:
	if V != 0 {
		aB = V
		Y = az
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 0
	W = f + 104
	X = 1
	goto u
v:
	bf = 0
	m.StepsLeft = b - 1
	cA = Fn8144(m, bf, W)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		j = d
		k = u
		l = c
		n = W
		o = H
		p = X
		q = B
		r = bf
		goto a
	}
	aA = cA
	goto w
z:
	Z = 0
	cE = m.G1
	if cE == 2 {
		goto av
	}
	v = d
	I = Z
	bg = Z
aw:
	cM = m.G1
	if cM == 2 {
		goto ax
	}
	aD = Z
ay:
	cT = m.G1
	if cT != 0 {
		goto az
	}
	C = base.B2i32(v == 0)
aA:
	cU = m.G1
	if cU == 0 {
		goto aB
	}
	bj = Z
	aa = I
	ab = C
aC:
	cW = m.G1
	if cW == 0 {
		goto aD
	}
aE:
	cX = m.G1
	bl = 0
	if base.B2i32(cX == bl)|base.B2i32(aD == bl) != 0 {
		goto aF
	}
aG:
	cZ = m.G1
	if cZ == 0 {
		goto aH
	}
aI:
	c0 = m.G1
	if c0 == 0 {
		goto aJ
	}
	ac = aa
	ad = ab
c:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(aD == 1) != 0 {
		goto aK
	}
aL:
	c4 = m.G1
	if c4 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bt = 1
	de = m.G1
	if de == bt {
		j = d
		k = u
		l = c
		n = aB
		o = H
		p = Y
		q = B
		r = bt
		goto a
	}
	g = bs
	goto A
av:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 12
	cI = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	cK = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	v = cJ
	I = cL
	bg = cK
	goto aw
g:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = br
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = v
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bp
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	bs = 0
	goto f
ax:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aD = cS
	goto ay
az:
	C = bg
	goto aA
aB:
	if C != 0 {
		ac = I
		ad = C
		goto c
	}
	if v&3 != 0 {
		ac = I
		ad = C
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	if cV&31 != 12 {
		ac = I
		ad = C
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bi = bh & -2
	bj = bi
	aa = bh
	ab = bi
	goto aC
aD:
	aE = bj
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == 19466188 {
		goto aI
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aE+52)))
	if bk != 0 {
		aE = bk
		goto aN
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4999(m, ab, 19466188)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		bp = aa
		bq = ab
		br = 0
		goto g
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	bm = v + 20
	if aa&1 != 0 {
		goto aO
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = c1
aP:
	bs = bn
	goto f
aO:
	bn = bm
	goto aP
aK:
	m.StepsLeft = b - 1
	Fn5000(m, v, 16859363)
	a = m.M
	b = m.StepsLeft
	bo = 1
	c3 = m.G1
	if c3 == bo {
		bp = ac
		bq = ad
		br = bo
		goto g
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ae = aB
	goto C
D:
	if ae != 0 {
		bF = ae
		bG = Y
		bH = B
		goto H
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = J
	bu = base.B2i32(J == 0)
	if J == 0 {
		aL = J
		aM = bu
		P = g
		goto e
	}
	af = f + 104
	ag = J
	ah = bu
	goto E
F:
	ai = 0
	di = m.G1
	if di == 2 {
		goto aQ
	}
	K = af
	bv = ai
	bw = ai
aR:
	dq = m.G1
	if dq == 2 {
		goto aS
	}
	L = ai
aT:
	dx = m.G1
	if dx == 0 {
		goto aU
	}
	w = bv
	bz = ai
	N = bw
aV:
	dz = m.G1
	if dz == 0 {
		goto aW
	}
aX:
	dB = m.G1
	bA = 0
	if base.B2i32(dB == bA)|base.B2i32(L == bA) != 0 {
		goto aY
	}
	aH = w
aZ:
	dE = m.G1
	if dE == 0 {
		goto a0
	}
a1:
	aj = aH
a2:
	dF = m.G1
	if dF != 0 {
		goto a3
	}
	O = N + 12
a4:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(L == 1) != 0 {
		goto a5
	}
	ak = aj
a6:
	dJ = m.G1
	if dJ == 0 {
		goto a7
	}
	al = ak
a8:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(L == 2) != 0 {
		goto a9
	}
ba:
	dN = m.G1
	if dN == 0 {
		goto bb
	}
	aI = al
bc:
	dO = m.G1
	if dO == 0 {
		goto bd
	}
	aJ = aI
be:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(L == 3) != 0 {
		goto bf
	}
bg:
	dR = m.G1
	if dR == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d1 = m.G1
	if d1 == 1 {
		j = d
		k = u
		l = c
		n = af
		o = g
		p = ag
		q = ah
		r = 2
		goto a
	}
	bE = bD
	goto G
aQ:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(aG)))
	do = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	K = dn
	bv = do
	bw = dp
	goto aR
b:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = ao
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = am
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = N
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 12
	bD = 0
	goto h
aS:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	L = dw
	goto aT
aU:
	dy = m.G0
	bx = dy - 16
	m.G0 = bx
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	w = by
	bz = base.B2i32(by == 0)
	N = bx
	goto aV
aW:
	if bz != 0 {
		goto i
	}
	if w&3 != 0 {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if dA&31 == 5 {
		aj = w
		goto a2
	}
i:
	goto aX
aY:
	m.StepsLeft = b - 1
	dC = Fn7537(m, w, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		am = K
		an = w
		ao = 0
		goto b
	}
	aH = dC
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(K))) = aH
	goto a1
a3:
	O = K
	goto a4
a5:
	m.StepsLeft = b - 1
	dH = Fn9492(m, aj, O)
	a = m.M
	b = m.StepsLeft
	bB = 1
	dI = m.G1
	if dI == bB {
		am = O
		an = aj
		ao = bB
		goto b
	}
	ak = dH
	goto a6
a7:
	if ak != 0 {
		aI = ak
		goto bc
	}
	bC = *(*int32)(unsafe.Add(a, _consts[31]))
	dK = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if dK != 0 {
		aJ = bC
		goto be
	}
	al = bC
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn4959(m, al, 16868703, 0)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		am = O
		an = al
		ao = 2
		goto b
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	m.G0 = N + 16
	bD = aI
	goto h
bf:
	m.StepsLeft = b - 1
	Fn4959(m, aJ, 16831989, 0)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		am = O
		an = aJ
		ao = 3
		goto b
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bJ = bF
	goto J
K:
	Q = base.B2i32(g == 0)
	R = f + 104
	goto L
M:
	m.StepsLeft = b - 1
	d6 = Fn8144(m, P, R)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		j = d
		k = u
		l = c
		n = P
		o = g
		p = Q
		q = R
		r = 3
		goto a
	}
	ap = d6
	goto N
O:
	aN = 0
	d9 = m.G1
	if d9 == 2 {
		goto bi
	}
	D = d
	bK = aN
	bL = aN
bj:
	eh = m.G1
	if eh == 2 {
		goto bk
	}
	aq = aN
bl:
	eo = m.G1
	if eo == 0 {
		goto bm
	}
	ar = bK
	S = bL
bn:
	eq = m.G1
	bM = 0
	if base.B2i32(eq == bM)|base.B2i32(aq == bM) != 0 {
		goto bo
	}
	as = ar
bp:
	et = m.G1
	eu = m.G1
	if eu != 0 {
		goto bq
	}
	ev = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bN = base.B2i32(ev == 0)
br:
	if bN != 0 {
		goto bs
	}
	bO = 1
bt:
	if bO != 0 {
		goto bu
	}
bv:
	eD = m.G1
	if eD == 0 {
		goto bw
	}
j:
	eN = m.G1
	if eN == 1 {
		j = d
		k = u
		l = c
		n = ap
		o = g
		p = Q
		q = R
		r = 4
		goto a
	}
	goto P
bi:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 12
	ed = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(aO)))
	ef = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	D = ee
	bK = eg
	bL = ef
	goto bj
d:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = aT
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aR
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aS
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 12
	goto j
bk:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	aq = en
	goto bl
bm:
	ep = m.G0
	aP = ep - 16
	m.G0 = aP
	ar = aP + 12
	S = aP
	goto bn
bo:
	m.StepsLeft = b - 1
	er = Fn5172(m, 3842, D, ar)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		aR = D
		aS = ar
		aT = 0
		goto d
	}
	as = er
	goto bp
bq:
	bN = as
	goto br
bs:
	bO = et
	goto bt
bu:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(aq == 1) != 0 {
		goto bx
	}
by:
	ey = m.G1
	if ey == 0 {
		goto bz
	}
	aQ = D
bA:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aq == 2) != 0 {
		goto bB
	}
bC:
	eC = m.G1
	if eC == 0 {
		goto bD
	}
	goto bv
bx:
	m.StepsLeft = b - 1
	Fn8127(m, D)
	a = m.M
	b = m.StepsLeft
	bP = 1
	ex = m.G1
	if ex == bP {
		aR = D
		aS = as
		aT = bP
		goto d
	}
	goto by
bz:
	ez = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aQ = ez
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn5164(m, aQ)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		aR = aQ
		aS = as
		aT = 2
		goto d
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	m.G0 = S + 16
	goto j
Q:
	at = R
	goto R
S:
	bQ = 0
	m.StepsLeft = b - 1
	eQ = Fn8135(m, g, at, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		j = d
		k = u
		l = c
		n = ap
		o = g
		p = Q
		q = at
		r = 5
		goto a
	}
	bR = eQ
	goto T
U:
	*(*int32)(unsafe.Add(a, _consts[75])) = 58
	eT = *(*int32)(unsafe.Add(a, _consts[75]))
	T = eT
	h = 0
	goto V
W:
	bT = eU
	goto X
Y:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 6) != 0 {
		goto bE
	}
bF:
	fo = m.G1
	if fo != 0 {
		goto bG
	}
	au = f + 8
bH:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(e == 7) != 0 {
		goto bI
	}
	bW = au
bJ:
	bX = bW
	goto Z
bE:
	eW = m.G1
	if eW == 2 {
		goto bK
	}
	aV = d
bL:
	e3 = m.G1
	e4 = m.G1
	if e4 == 2 {
		goto bM
	}
	bU = 0
bN:
	if base.B2i32(e3 == 0)|base.B2i32(bU == 0) != 0 {
		goto bO
	}
k:
	fn = m.G1
	if fn == 1 {
		j = d
		k = T
		l = c
		n = x
		o = h
		p = E
		q = y
		r = 6
		goto a
	}
	goto bF
bK:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	aV = e2
	goto bL
bP:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = 0
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	bV = 4
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + bV
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aV
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + bV
	goto k
bM:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	bU = fa
	goto bN
bO:
	m.StepsLeft = b - 1
	fb = Fn8131(m, aV)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		goto bP
	}
	goto k
bG:
	au = d
	goto bH
bI:
	aW = 0
	m.StepsLeft = b - 1
	fq = Fn8135(m, au, aW, aW, aW)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		j = au
		k = T
		l = c
		n = x
		o = h
		p = E
		q = y
		r = 7
		goto a
	}
	bW = fq
	goto bJ
aa:
	av = bX
	goto ab
ac:
	if av != 0 {
		b3 = av
		a3 = T
		b4 = c
		b5 = h
		b6 = E
		goto ap
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if bY < 0 {
		goto bQ
	}
	bZ = bY
bR:
	fu = *(*int32)(unsafe.Add(a, _consts[76]))
	b0 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = b0
	aw = fu
	ax = b0
	F = bZ
	goto ad
bQ:
	*(*int32)(unsafe.Add(a, _consts[75])) = 8
	bZ = -1
	goto bR
ae:
	m.StepsLeft = b - 1
	fw = Fn5518(m, ax, aw, 11, 1610612736, 0, 16)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		j = aw
		k = ax
		l = c
		n = x
		o = h
		p = F
		q = y
		r = 8
		goto a
	}
	z = fw
	goto af
ag:
	b1 = z + 12
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	aX = b1
	goto ah
ai:
	m.StepsLeft = b - 1
	fA = Fn6247(m, z)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		j = aX
		k = z
		l = c
		n = x
		o = h
		p = F
		q = y
		r = 9
		goto a
	}
	i = fA
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = c | 40
	*(*int32)(unsafe.Add(a, uint32(i+4))) = h
	*(*int32)(unsafe.Add(a, uint32(i+8))) = F
	if G != 0 {
		goto bS
	}
	if c&4096 == 0 {
		aZ = c
		a0 = h
		goto l
	}
	aY = i + 76
	fD = *(*int32)(unsafe.Add(a, uint32(aY)))
	b2 = fD | 256
	*(*int32)(unsafe.Add(a, uint32(aY))) = b2
	aZ = b2
	a0 = aY
l:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = 3034
	*(*int32)(unsafe.Add(a, uint32(i+16))) = 0
	a1 = aZ
	a2 = a0
	goto al
bS:
	gt = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(i+76))) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(i+68))) = gu
	aZ = c
	a0 = h
	goto l
am:
	m.StepsLeft = b - 1
	fF = Fn5695(m, 8)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		j = i
		k = z
		l = a1
		n = x
		o = a2
		p = F
		q = y
		r = 10
		goto a
	}
	U = fF
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(U))) = i
	fI = 20113008
	fJ = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = U
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = fJ
	m.G0 = f + 112
	m.StepsLeft = b
	return z
aq:
	fL = *(*int32)(unsafe.Add(a, uint32(f)+104))
	a4 = fL
	goto ar
as:
	fN = m.G1
	if fN == 2 {
		goto bT
	}
	ay = 16847150
	a6 = a3
	a7 = a4
bU:
	fV = m.G1
	if fV == 2 {
		goto bV
	}
	a8 = 0
bW:
	f2 = m.G1
	b7 = 0
	if base.B2i32(f2 == b7)|base.B2i32(a8 == b7) != 0 {
		goto bX
	}
	a9 = ay
bY:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(a8 == 1) != 0 {
		goto bZ
	}
b0:
	f7 = m.G1
	if f7 == 0 {
		goto b1
	}
b2:
	gh = m.G1
	if gh == 1 {
		j = a4
		k = a3
		l = b4
		n = x
		o = b5
		p = b6
		q = y
		r = 11
		goto a
	}
	goto at
bT:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 12
	fR = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(a5)))
	fT = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	ay = fS
	a6 = fT
	a7 = fU
	goto bU
m:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = ca
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = b9
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a7
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 12
	goto b2
bV:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	a8 = f1
	goto bW
bX:
	m.StepsLeft = b - 1
	f3 = Fn5093(m, ay, a6, a7)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		b9 = ay
		ca = 0
		goto m
	}
	a9 = f3
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn5130(m, a9)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	f6 = m.G1
	if f6 == b8 {
		b9 = a9
		ca = b8
		goto m
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6321(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cH, cI, cJ, cK, cL, z, cM, cN, cO, cP, cQ, cR, A, p, bw int32
	var bx, av, k, cS, cT, cU, cV, cW, cX, cY, d, cZ, c0, aw, W, l int32
	var c1, by, bz, bA, ax, ay, c2, bB, az, c3, c4, c5, c6, c7, aA, c8 int32
	var c9, da, q, bC, aB, db, dc, dd, de, df, dg, dh, aC, di, dj, bD int32
	var bE, dk, aD, aE, dl, bF, aF, dm, dn, w, do, aG, dp, dq, dr, ds int32
	var bG, dt, bH, bI, du, bJ, bK, bL, dv, dw, dx, dy, dz, dA, aH, dB int32
	var dC, dD, aI, dE, aJ, dF, c, bM, dG, bN, X, B, dH, Y, s, aK int32
	var aL, H, I, x, dI, bO, dJ, bP, dK, dL, J, bQ, bR, n, aM, dM int32
	var bS, dN, dO, dP, dQ, dR, dS, dT, o, dU, dV, dW, dX, dY, dZ, d0 int32
	var C, d1, aN, d2, d3, d4, d5, d6, bT, bU, aO, d7, bV, bW, d8, d9 int32
	var ea, eb, Z, ec, bX, ed, ee, aP, ef, eg, eh, ei, aa, ej, ek, el int32
	var bY, em, en, aQ, eo, ep, eq, K, L, er, es, et, eu, ev, bZ, ew int32
	var ex, ey, ez, eA, eB, eC, eD, ab, eE, b0, eF, N, eG, eH, eI, eJ int32
	var eK, O, eL, eM, eN, eO, eP, P, D, b1, b2, aR, eQ, eR, eS, eT int32
	var eU, eV, eW, ac, eX, eY, b3, eZ, e0, aS, t, e1, ad, e2, b4, e3 int32
	var e4, ae, e5, e6, af, e7, e8, b5, e9, aT, fa, fb, fc, aU, aV, aW int32
	var fd, b6, fe, ff, fg, aX, aY, aZ, a0, a1, fh, fi, fj, fk, fl, fm int32
	var Q, fn, fo, fp, fq, fr, ag, ah, u, fs, ft, fu, ai, fv, fw, v int32
	var fx, fy, fz, r, fA, fB, b7, aj, b8, b9, fC, fD, fE, fF, fG, fH int32
	var ca, fI, fJ, a2, a3, fK, fL, fM, fN, fO, fP, fQ, fR, cb, fS, fT int32
	var fU, fV, fW, fX, fY, cc, fZ, f0, f1, f2, f3, ak, f4, cd, ce, f5 int32
	var a4, f6, f7, f8, f9, ga, a5, gb, gc, gd, R, cf, cg, ge, gf, gg int32
	var gh, gi, gj, gk, ch, gl, ci, gm, al, am, gn, cj, a6, gp, gq, y int32
	var gr, a7, ck, gs, cl, cm, gt, gu, gv, gw, gx, gy, a8, gz, gA, gB int32
	var cn, gC, co, cp, a9, gD, cq, ba, bb, bc, bd, gE, gF, an, gG, gH int32
	var gI, E, S, T, U, V, gJ, gK, gL, cr, be, bf, bg, bh, gM, gN int32
	var ao, gO, gP, gQ, bi, ap, aq, ar, as, gR, bj, gS, gT, gU, gV, gW int32
	var cs, gX, gY, ct, cu, gZ, g0, g1, g2, g3, g4, g5, cv, g6, g7, bk int32
	var cw, bl, bm, g8, cx, g9, ha, hb, hc, hd, he, hf, hg, cy, hh, hi int32
	var hj, hk, hl, hm, at, hn, ho, hp, bn, cz, cA, cB, cC, hq, hr, hs int32
	var bo, bp, ht, hu, hv, hw, hx, hy, bq, hz, hA, hB, au, br, bs, hC int32
	var hD, hE, hF, hG, hH, hI, bt, hJ, cD, hK, hL, bu, hM, cE, hN, hO int32
	var cF, cG, hP, hQ, hR, hS, hT, hU, bv, hV, hW, hX, hY, hZ, e, f int32
	var g, h, i, j, h0, h1, h2, h3, h4, h5, F, h6, h7, h8 int32
	_ = fe
	G = 0
	cH = m.G1
	if cH == 2 {
		goto q
	}
	A = l0
	p = l1
	bw = G
	bx = G
	av = G
	k = G
r:
	cS = m.G1
	if cS == 2 {
		goto s
	}
	d = G
t:
	cZ = m.G1
	if cZ == 0 {
		goto u
	}
	W = bw
	l = bx
v:
	c1 = m.G1
	if c1 == 0 {
		goto w
	}
	ay = W
x:
	c2 = m.G1
	bB = 0
	if base.B2i32(c2 == bB)|base.B2i32(d == bB) != 0 {
		goto y
	}
	aJ = p
z:
	dF = m.G1
	if dF == 0 {
		goto A
	}
B:
	c = aJ
	bM = ay
C:
	dG = m.G1
	if dG == 0 {
		goto D
	}
	X = bM
	B = av
E:
	dH = m.G1
	if dH == 0 {
		goto F
	}
	H = A
	I = X
	x = B
G:
	dI = m.G1
	if I != 0 {
		goto H
	}
	bO = 1
I:
	if bO != 0 {
		goto J
	}
K:
	dL = m.G1
	if dL == 0 {
		goto L
	}
	n = H
	aM = I
M:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(d == 2) != 0 {
		goto N
	}
O:
	eC = m.G1
	if eC == 0 {
		goto P
	}
	ab = aM
Q:
	eE = m.G1
	if ab != 0 {
		goto R
	}
	b0 = 1
S:
	if b0 != 0 {
		goto T
	}
U:
	fr = m.G1
	if fr == 0 {
		goto V
	}
	ag = ab
	ah = x
	u = k
W:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 4) != 0 {
		goto X
	}
	ai = ag
Y:
	fv = m.G1
	if fv == 0 {
		goto Z
	}
	v = ah
aa:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(d == 5) != 0 {
		goto ab
	}
	r = ai
ac:
	fA = m.G1
	fB = m.G1
	if fB != 0 {
		goto ad
	}
	if r < 0 {
		bn = n
		cz = c
		cA = r
		cB = v
		cC = u
		goto ae
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+280))
	aj = b7
	b8 = base.B2i32(b7 == 0)
af:
	if b8 != 0 {
		goto ag
	}
	b9 = 1
ah:
	if b9 != 0 {
		goto ai
	}
aj:
	f3 = m.G1
	if f3 == 0 {
		goto ak
	}
	ak = aj
al:
	f4 = m.G1
	if f4|ak == 0 {
		goto am
	}
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 7) != 0 {
		goto an
	}
	co = c
ao:
	cp = ak
	a9 = co
ap:
	gD = m.G1
	if gD == 0 {
		goto aq
	}
	cq = cp
	ba = a9
	bb = r
	bc = v
	bd = u
ar:
	gE = m.G1
	if gE == 0 {
		goto as
	}
	an = cq
at:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(d == 8) != 0 {
		goto au
	}
av:
	gI = m.G1
	if gI == 0 {
		goto aw
	}
	E = an
	S = ba
	T = bb
	U = bc
	V = bd
c:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(d == 9) != 0 {
		goto ax
	}
ay:
	gL = m.G1
	if gL == 0 {
		goto az
	}
	cr = E
	be = S
	bf = T
	bg = U
	bh = V
aA:
	gM = m.G1
	if gM == 0 {
		goto aB
	}
	ao = cr
aC:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(d == 10) != 0 {
		goto aD
	}
aE:
	gQ = m.G1
	if gQ == 0 {
		goto aF
	}
	bi = ao
	ap = be
	aq = bf
	ar = bg
	as = bh
aG:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(d == 11) != 0 {
		goto aH
	}
aI:
	hl = m.G1
	if hl == 0 {
		goto aJ
	}
	at = bi
aK:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(d == 12) != 0 {
		goto aL
	}
aM:
	hp = m.G1
	if hp == 0 {
		goto aN
	}
	bn = at
	cz = ap
	cA = aq
	cB = ar
	cC = as
ae:
	hq = m.G1
	if hq == 0 {
		goto aO
	}
	bo = bn
	bp = cz
aP:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(d == 13) != 0 {
		goto aQ
	}
aR:
	hZ = m.G1
	if hZ == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 24
	cL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(z)))
	cN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = cM
	p = cR
	bw = cN
	bx = cO
	av = cP
	k = cQ
	goto r
a:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = j
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = i
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 24
	m.StepsLeft = b
	return 0
s:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	d = cY
	goto t
u:
	c0 = m.G0
	aw = c0 - 288
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+284)) = p
	W = base.B2i32(p == 0)
	l = aw
	goto v
w:
	if W != 0 {
		ax = W
		goto g
	}
	by = p & 3
	if by != 0 {
		ax = by
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	bA = base.B2i32(bz&31 == 5)
	if bz&31 == 5 {
		c = p
		bM = bA
		goto C
	}
	ax = bA
g:
	ay = ax
	goto x
y:
	az = 0
	c3 = m.G1
	if c3 == 2 {
		goto aT
	}
	q = p
	bC = az
	aB = az
aU:
	db = m.G1
	if db == 2 {
		goto aV
	}
	aC = az
aW:
	di = m.G1
	if di == 0 {
		goto aX
	}
	aE = bC
aY:
	dl = m.G1
	bF = 0
	if base.B2i32(dl == bF)|base.B2i32(aC == bF) != 0 {
		goto aZ
	}
	w = aE
a0:
	do = m.G1
	if do != 0 {
		goto a1
	}
	aG = base.B2i32(w == 0)
a2:
	dp = m.G1
	if dp == 0 {
		goto a3
	}
a4:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(aC == 1) != 0 {
		goto a5
	}
	bH = w
a6:
	bI = bH
a7:
	du = m.G1
	if du == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dE = m.G1
	if dE == 1 {
		e = A
		f = p
		g = ay
		h = av
		i = k
		j = 0
		goto a
	}
	aJ = aI
	goto z
aT:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 12
	c7 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	da = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	q = c8
	bC = da
	aB = c9
	goto aU
h:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bL
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = q
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bK
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	aI = 0
	goto d
aV:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aC = dh
	goto aW
aX:
	dj = base.B2i32(q == 0)
	if q == 0 {
		aD = dj
		goto e
	}
	bD = q & 3
	if bD != 0 {
		aD = bD
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	dk = base.B2i32(bE&31 != 5)
	if bE&31 != 5 {
		aD = dk
		goto e
	}
	aI = q
	goto d
e:
	aE = aD
	goto aY
aZ:
	aF = 0
	m.StepsLeft = b - 1
	dm = Fn10737(m, q, 3473, aF, aF)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		bJ = aE
		bK = aB
		bL = aF
		goto h
	}
	w = dm
	goto a0
a1:
	aG = aB
	goto a2
a3:
	if aG != 0 {
		goto i
	}
	if w&3 != 0 {
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, uint32(w)))
	if dq&31 == 5 {
		bI = w
		goto a7
	}
i:
	goto a4
a5:
	m.StepsLeft = b - 1
	ds = Fn7510(m, q)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dt = m.G1
	if dt == bG {
		bJ = w
		bK = aG
		bL = bG
		goto h
	}
	bH = ds
	goto a6
a8:
	aI = bI
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(l)+284)) = aJ
	goto B
D:
	bN = *(*int32)(unsafe.Add(a, uint32(A+12)))
	X = bN
	B = base.B2i32(bN == 0)
	goto E
F:
	if B != 0 {
		cq = A
		ba = c
		bb = X
		bc = B
		bd = k
		goto ar
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X - -64)))
	if Y != 0 {
		goto a9
	}
	s = A
ba:
	if s == 0 {
		E = s
		S = c
		T = Y
		U = B
		V = k
		goto c
	}
	if s&3 != 0 {
		E = s
		S = c
		T = Y
		U = B
		V = k
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	aL = aK & 2048
	if aL != 0 {
		E = s
		S = c
		T = aK
		U = aL
		V = k
		goto c
	}
	H = s
	I = base.B2i32(aK&16415 != 16389)
	x = aL
	goto G
a9:
	s = Y
	goto ba
H:
	bO = dI
	goto I
J:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 1) != 0 {
		goto bb
	}
bc:
	goto K
bb:
	m.StepsLeft = b - 1
	Fn9432(m, H)
	a = m.M
	b = m.StepsLeft
	bP = 1
	dK = m.G1
	if dK == bP {
		e = H
		f = c
		g = I
		h = x
		i = k
		j = bP
		goto a
	}
	goto bc
L:
	J = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if J == 0 {
		cr = J
		be = c
		bf = I
		bg = x
		bh = k
		goto aA
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J+8)))
	bR = base.B2i32(bQ < 0)
	if bQ < 0 {
		bi = J
		ap = c
		aq = bR
		ar = x
		as = k
		goto aG
	}
	n = J
	aM = bR
	goto M
N:
	bS = 0
	dN = m.G1
	if dN == 2 {
		goto bd
	}
	o = n
be:
	dU = m.G1
	if dU == 2 {
		goto bf
	}
	C = bS
bg:
	d1 = m.G1
	if d1 != 0 {
		goto bh
	}
	aN = base.B2i32(o == 0)
bi:
	d2 = m.G1
	d3 = m.G1
	if d3 != 0 {
		goto bj
	}
	if aN != 0 {
		goto bk
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if d4 < 0 {
		aP = o
		goto bl
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(o+12))))
	if d5&2 == 0 {
		bY = o
		goto bm
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(o+56)))
	bT = base.B2i32(d6 == 0)
bn:
	if bT != 0 {
		goto bo
	}
	bU = 1
bp:
	aO = 0
	d7 = m.G1
	if base.B2i32(d7 == aO)|base.B2i32(C == aO) != 0 {
		goto bq
	}
	bV = aO
br:
	if bV != 0 {
		goto bs
	}
bt:
	d9 = m.G1
	if d9 == 0 {
		goto j
	}
bk:
	ea = m.G1
	if ea == 0 {
		goto bu
	}
	Z = o
bv:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(C == 1) != 0 {
		goto bw
	}
bx:
	ee = m.G1
	if ee == 0 {
		goto by
	}
	aP = Z
bl:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(C == 2) != 0 {
		goto bz
	}
bA:
	eh = m.G1
	if eh == 0 {
		goto bB
	}
	aa = aP
bC:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(C == 3) != 0 {
		goto bD
	}
bE:
	el = m.G1
	if el == 0 {
		goto bF
	}
	bY = aa
bm:
	em = m.G1
	if em == 0 {
		goto bG
	}
	aQ = bY
bH:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(C == 4) != 0 {
		goto bI
	}
bJ:
	eq = m.G1
	if eq == 0 {
		goto bK
	}
j:
	eB = m.G1
	if eB == 1 {
		e = n
		f = c
		g = aM
		h = x
		i = k
		j = 2
		goto a
	}
	goto O
bd:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	o = dT
	goto be
b:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = L
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + bZ
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = K
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + bZ
	goto j
bf:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	C = d0
	goto bg
bh:
	aN = bS
	goto bi
bj:
	bT = aN
	goto bn
bo:
	bU = d2
	goto bp
bq:
	bV = bU
	goto br
bs:
	bW = 1
	m.StepsLeft = b - 1
	Fn6187(m, o, bW)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == bW {
		K = o
		L = 0
		goto b
	}
	goto bt
bu:
	eb = *(*int32)(unsafe.Add(a, _consts[14]))
	Z = eb
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn4959(m, Z, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	bX = 1
	ed = m.G1
	if ed == bX {
		K = Z
		L = bX
		goto b
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	m.StepsLeft = b - 1
	Fn10060(m)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		K = aP
		L = 2
		goto b
	}
	goto bA
bB:
	ei = *(*int32)(unsafe.Add(a, _consts[14]))
	aa = ei
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn4959(m, aa, 19360624, 0)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		K = aa
		L = 3
		goto b
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	en = *(*int32)(unsafe.Add(a, _consts[14]))
	aQ = en
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn4959(m, aQ, 16859857, 0)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		K = aQ
		L = 4
		goto b
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	eD = *(*int32)(unsafe.Add(a, uint32(n+40)))
	ab = base.B2i32(eD == 0)
	goto Q
R:
	b0 = eE
	goto S
T:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(d == 3) != 0 {
		goto bL
	}
bM:
	goto U
bL:
	N = 0
	eG = m.G1
	if eG == 2 {
		goto bN
	}
	P = 16924046
	D = N
	b1 = N
	b2 = N
	aR = N
bO:
	eQ = m.G1
	if eQ == 2 {
		goto bP
	}
	ac = N
bQ:
	eX = m.G1
	if eX == 0 {
		goto bR
	}
	aS = b1
	t = b2
bS:
	e1 = m.G1
	if e1 == 0 {
		goto bT
	}
	ad = aS
bU:
	e2 = m.G1
	b4 = 0
	if base.B2i32(e2 == b4)|base.B2i32(ac == b4) != 0 {
		goto bV
	}
	ae = ad
bW:
	e5 = m.G1
	if e5 == 0 {
		goto bX
	}
	af = aR
bY:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(ac == 1) != 0 {
		goto bZ
	}
	aT = D
b0:
	fa = m.G1
	if fa == 0 {
		goto b1
	}
	aU = P
	aV = aT
	aW = ae
b2:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(ac == 2) != 0 {
		goto b3
	}
k:
	fg = m.G1
	if fg == 0 {
		goto b4
	}
l:
	fq = m.G1
	if fq == 1 {
		e = n
		f = c
		g = ab
		h = x
		i = k
		j = 3
		goto a
	}
	goto bM
bN:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 20
	eK = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(O)))
	eM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(O)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = eL
	D = eP
	b1 = eM
	b2 = eN
	aR = eO
	goto bO
f:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = a1
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = a0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 20
	goto l
bP:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	ac = eW
	goto bQ
bR:
	eY = m.G0
	b3 = eY - 16
	m.G0 = b3
	m.StepsLeft = b - 1
	eZ = Fn10879(m)
	a = m.M
	b = m.StepsLeft
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aS = base.B2i32(e0 == 2)
	t = b3
	goto bS
bT:
	if aS != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = D
	ad = t + 8
	goto bU
bV:
	m.StepsLeft = b - 1
	e3 = Fn11001(m, ad)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		aX = P
		aY = D
		aZ = ad
		a0 = aR
		a1 = 0
		goto f
	}
	ae = e3
	goto bW
bX:
	e6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	af = e6
	goto bY
bZ:
	m.StepsLeft = b - 1
	e8 = Fn4967(m, 0, ae, af, P, D)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	e9 = m.G1
	if e9 == b5 {
		aX = P
		aY = D
		aZ = ae
		a0 = af
		a1 = b5
		goto f
	}
	aT = e8
	goto b0
b1:
	fb = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aT
	fc = *(*int32)(unsafe.Add(a, _consts[79]))
	aU = fb
	aV = fc
	aW = t + 12
	goto b2
b3:
	b6 = 1
	m.StepsLeft = b - 1
	fe = Fn10856(m, aU, aV, b6, aW)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == b6 {
		aX = aU
		aY = aV
		aZ = aW
		a0 = af
		a1 = 2
		goto f
	}
	goto k
b4:
	m.G0 = t + 16
	goto l
V:
	ag = l + 16
	ah = l + 276
	u = l + 280
	goto W
X:
	m.StepsLeft = b - 1
	ft = Fn9448(m, c, ag, 256, ah, u)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		e = n
		f = c
		g = ag
		h = ah
		i = u
		j = 4
		goto a
	}
	ai = ft
	goto Y
Z:
	fw = *(*int32)(unsafe.Add(a, uint32(l)+276))
	v = fw
	goto aa
ab:
	m.StepsLeft = b - 1
	fy = Fn6443(m, n, ai, v)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		e = n
		f = c
		g = ai
		h = v
		i = u
		j = 5
		goto a
	}
	r = fy
	goto ac
ad:
	aj = n
	b8 = v
	goto af
ag:
	b9 = fA
	goto ah
ai:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(d == 6) != 0 {
		goto b5
	}
b6:
	goto aj
b5:
	fD = m.G1
	if fD == 2 {
		goto b7
	}
	a2 = c
	a3 = aj
b8:
	fK = m.G1
	fL = m.G1
	if fL == 2 {
		goto b9
	}
	cb = 0
ca:
	if base.B2i32(fK == 0)|base.B2i32(cb == 0) != 0 {
		goto cb
	}
m:
	f2 = m.G1
	if f2 == 1 {
		e = aj
		f = c
		g = r
		h = v
		i = u
		j = 6
		goto a
	}
	goto b6
b7:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 8
	fH = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(ca)))
	fJ = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	a2 = fI
	a3 = fJ
	goto b8
cc:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = a2
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = a3
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 8
	goto m
b9:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	cb = fR
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn9447(m, a2, a3)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto cc
	}
	goto m
ak:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l + 284
	ak = base.B2i32(1073741823 < uint32(r))
	goto al
am:
	cd = 1
	ce = r << (uint(cd) % 32)
	cp = ce
	a9 = ce | cd
	goto ap
an:
	a4 = 0
	f6 = m.G1
	if f6 == 2 {
		goto cd
	}
	R = r
	cf = a4
	cg = a4
ce:
	ge = m.G1
	if ge == 2 {
		goto cf
	}
	ch = a4
cg:
	gl = m.G1
	if gl == 0 {
		goto ch
	}
	al = cf
	am = cg
ci:
	gn = m.G1
	cj = 0
	if base.B2i32(gn == cj)|base.B2i32(ch == cj) != 0 {
		goto cj
	}
	y = al
ck:
	gr = m.G1
	if gr == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gC = m.G1
	if gC == 1 {
		e = ak
		f = c
		g = r
		h = v
		i = u
		j = 7
		goto a
	}
	co = cn
	goto ao
cd:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 12
	ga = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(a5)))
	gc = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	R = gb
	cf = gc
	cg = gd
	goto ce
cm:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = R
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = am
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 12
	cn = 0
	goto n
cf:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	ch = gk
	goto cg
ch:
	ci = R >> 31
	gm = *(*int32)(unsafe.Add(a, _consts[80]))
	al = gm
	am = ci ^ R - ci
	goto ci
cj:
	a6 = 1
	m.StepsLeft = b - 1
	gp = Fn4097(m, al, a6, a6)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == a6 {
		goto cm
	}
	y = gp
	goto ck
cl:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a7&16384 != 0 {
		goto cn
	}
	gs = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = am
	cl = a7
	cm = 1
co:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = cm
	if R < 0 {
		goto cp
	}
cq:
	cn = y
	goto n
cn:
	ck = a7&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(y))) = ck
	cl = ck
	cm = am
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(y))) = cl & -8193
	goto cq
aq:
	m.G0 = l + 288
	m.StepsLeft = b
	return a9
as:
	gF = *(*int32)(unsafe.Add(a, _consts[14]))
	an = gF
	goto at
au:
	m.StepsLeft = b - 1
	Fn4959(m, an, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		e = an
		f = ba
		g = bb
		h = bc
		i = bd
		j = 8
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn5100(m, E)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		e = E
		f = S
		g = T
		h = U
		i = V
		j = 9
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	gN = *(*int32)(unsafe.Add(a, _consts[14]))
	ao = gN
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4959(m, ao, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		e = ao
		f = be
		g = bf
		h = bg
		i = bh
		j = 10
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	bj = 0
	gS = m.G1
	if gS == 2 {
		goto cr
	}
	ct = bj
	cu = bj
cs:
	gZ = m.G1
	if gZ == 2 {
		goto ct
	}
	cv = bj
cu:
	g6 = m.G1
	if g6 == 0 {
		goto cv
	}
	bl = ct
	bm = cu
cw:
	g8 = m.G1
	cx = 0
	if base.B2i32(g8 == cx)|base.B2i32(cv == cx) != 0 {
		goto cx
	}
cy:
	ha = m.G1
	if ha == 0 {
		goto cz
	}
o:
	hk = m.G1
	if hk == 1 {
		e = bi
		f = ap
		g = aq
		h = ar
		i = as
		j = 11
		goto a
	}
	goto aI
cr:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 8
	gW = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = *(*int32)(unsafe.Add(a, uint32(cs)))
	gY = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = gY
	cu = gX
	goto cs
cA:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = 0
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = bm
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = bl
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 8
	goto o
ct:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	cv = g5
	goto cu
cv:
	g7 = m.G0
	bk = g7 - 16
	m.G0 = bk
	m.StepsLeft = b - 1
	cw = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = cw
	bl = cw
	bm = bk
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn10059(m, bl)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto cA
	}
	goto cy
cz:
	m.G0 = bm + 16
	goto o
aJ:
	hm = *(*int32)(unsafe.Add(a, _consts[14]))
	at = hm
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4959(m, at, 19360624, 0)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		e = at
		f = ap
		g = aq
		h = ar
		i = as
		j = 12
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	hr = *(*int32)(unsafe.Add(a, _consts[75]))
	hs = *(*int32)(unsafe.Add(a, uint32(bn+24)))
	bo = hs
	bp = hr
	goto aP
aQ:
	hu = m.G1
	if hu == 2 {
		goto cB
	}
	au = 16868892
	br = bp
	bs = bo
cC:
	hC = m.G1
	if hC == 2 {
		goto cD
	}
	bt = 0
cE:
	hJ = m.G1
	cD = 0
	if base.B2i32(hJ == cD)|base.B2i32(bt == cD) != 0 {
		goto cF
	}
	bu = au
cG:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(bt == 1) != 0 {
		goto cH
	}
cI:
	hO = m.G1
	if hO == 0 {
		goto cJ
	}
cK:
	hY = m.G1
	if hY == 1 {
		e = bo
		f = bp
		g = cA
		h = cB
		i = cC
		j = 13
		goto a
	}
	goto aR
cB:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 12
	hy = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(bq)))
	hA = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	au = hz
	br = hA
	bs = hB
	goto cC
p:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = cG
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = cF
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bs
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 12
	goto cK
cD:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	bt = hI
	goto cE
cF:
	m.StepsLeft = b - 1
	hK = Fn5093(m, au, br, bs)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		cF = au
		cG = 0
		goto p
	}
	bu = hK
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn5130(m, bu)
	a = m.M
	b = m.StepsLeft
	cE = 1
	hN = m.G1
	if hN == cE {
		cF = bu
		cG = cE
		goto p
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6345(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bP, bQ, bR, bS, bT, z, bU, bV, bW, bX, c, a0, a1, n, bY int32
	var bZ, b0, b1, b2, b3, b4, d, b5, a2, A, B, b6, a3, j, C, b7 int32
	var b8, a4, ai, aj, D, E, b9, a5, ak, ca, a6, cb, cc, o, cd, F int32
	var ce, s, G, H, cf, al, cg, ch, l, ci, a7, a8, am, t, k, cj int32
	var ck, a9, an, ao, I, J, cl, ba, cm, cn, co, p, cp, K, bb, L int32
	var N, ap, cq, bc, cr, cs, q, ct, bd, be, bf, bg, bh, bi, aq, bj int32
	var bk, cu, bl, ar, as, at, cv, cw, O, cx, cy, cz, P, u, Q, R int32
	var cA, cB, cC, bm, au, av, aw, cD, cE, S, cF, cG, cH, ax, T, U int32
	var V, cI, ay, cJ, cK, cL, cM, cN, bn, cO, cP, bo, bp, cQ, cR, cS int32
	var cT, cU, cV, cW, bq, cX, cY, az, br, aA, aB, cZ, bs, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, bt, c8, c9, da, db, dc, dd, W, de, df, dg int32
	var bu, bv, X, aC, dh, di, dj, Y, Z, dk, dl, dm, dn, do, dp, aD int32
	var dq, dr, ds, aa, aE, aF, dt, du, dv, dw, dx, dy, dz, aG, dA, bw int32
	var dB, dC, aH, dD, bx, dE, dF, by, bz, dG, dH, dI, dJ, dK, dL, aI int32
	var dM, dN, dO, dP, dQ, r, v, w, x, dR, dS, dT, bA, aJ, aK, aL int32
	var dU, dV, ab, dW, dX, dY, aM, ac, ad, ae, dZ, aN, d0, d1, d2, d3 int32
	var d4, bB, d5, d6, bC, bD, d7, d8, d9, ea, eb, ec, ed, bE, ee, ef int32
	var aO, bF, aP, aQ, eg, bG, eh, ei, ej, ek, el, em, en, eo, bH, ep int32
	var eq, er, es, et, eu, af, ev, ew, ex, aR, bI, bJ, bK, ey, ez, eA int32
	var aS, aT, eB, eC, eD, eE, eF, eG, aU, eH, eI, eJ, ag, aV, aW, eK int32
	var eL, eM, eN, eO, eP, eQ, aX, eR, bL, eS, eT, aY, eU, bM, eV, eW int32
	var bN, bO, eX, eY, eZ, e0, e1, e2, aZ, e3, e4, e5, e6, e7, e, f int32
	var g, h, i, e8, e9, fa, fb, fc, fd, ah, fe, ff, fg int32
	y = 0
	bP = m.G1
	if bP == 2 {
		goto i
	}
	c = l0
	a0 = y
	a1 = y
	n = y
j:
	bY = m.G1
	if bY == 2 {
		goto k
	}
	d = y
l:
	b5 = m.G1
	if b5 == 0 {
		goto m
	}
	A = a0
	B = a1
n:
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	j = A
	C = B
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	D = C
	E = n
r:
	b9 = m.G1
	if D != 0 {
		goto s
	}
	a5 = 1
t:
	ak = 0
	ca = m.G1
	if base.B2i32(ca == ak)|base.B2i32(d == ak) != 0 {
		goto u
	}
	a6 = ak
v:
	if a6 != 0 {
		goto w
	}
x:
	cc = m.G1
	if cc == 0 {
		goto y
	}
	s = j
	G = D
	H = E
z:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
	l = H
B:
	ci = m.G1
	if ci == 0 {
		goto C
	}
	a8 = G
D:
	am = s
	t = a8
	k = l
c:
	cj = m.G1
	if cj == 0 {
		goto E
	}
	I = am
	J = t
F:
	cl = m.G1
	if I != 0 {
		goto G
	}
	ba = 1
H:
	if ba != 0 {
		goto I
	}
J:
	co = m.G1
	if co == 0 {
		goto K
	}
	L = c
	N = I
	ap = J
L:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
	q = N
N:
	ct = m.G1
	if ct == 0 {
		goto O
	}
	bf = L
	bg = q
	bh = ap
P:
	bi = bf
	aq = bg
	bj = bh
	bk = k
Q:
	cu = m.G1
	if cu == 0 {
		goto R
	}
	bl = bi
	ar = aq
	as = bj
	at = bk
S:
	cv = m.G1
	if cv == 0 {
		goto T
	}
	O = bl
U:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
W:
	cz = m.G1
	if cz == 0 {
		goto X
	}
	P = O
	u = ar
	Q = as
	R = at
d:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
Z:
	cC = m.G1
	if cC == 0 {
		goto aa
	}
	bm = P
	au = u
	av = Q
	aw = R
ab:
	cD = m.G1
	if cD == 0 {
		goto ac
	}
	S = bm
ad:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
af:
	cH = m.G1
	if cH == 0 {
		goto ag
	}
	ax = S
	T = au
	U = av
	V = aw
ah:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
aj:
	dc = m.G1
	if dc == 0 {
		goto ak
	}
	W = ax
al:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(d == 8) != 0 {
		goto am
	}
an:
	dg = m.G1
	if dg == 0 {
		goto ao
	}
	bu = W
	bv = T
	X = U
	aC = V
ap:
	dh = m.G1
	if dh == 0 {
		goto aq
	}
	Y = bu
	Z = bv
ar:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 9) != 0 {
		goto as
	}
at:
	dQ = m.G1
	if dQ == 0 {
		goto au
	}
	r = Y
	v = Z
	w = X
	x = aC
b:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 10) != 0 {
		goto av
	}
aw:
	dT = m.G1
	if dT == 0 {
		goto ax
	}
	bA = r
	aJ = v
	aK = w
	aL = x
ay:
	dU = m.G1
	if dU == 0 {
		goto az
	}
	ab = bA
aA:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 11) != 0 {
		goto aB
	}
aC:
	dY = m.G1
	if dY == 0 {
		goto aD
	}
	aM = ab
	ac = aJ
	ad = aK
	ae = aL
aE:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 12) != 0 {
		goto aF
	}
aG:
	et = m.G1
	if et == 0 {
		goto aH
	}
	af = aM
aI:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(d == 13) != 0 {
		goto aJ
	}
aK:
	ex = m.G1
	if ex == 0 {
		goto aL
	}
	aR = af
	bI = ac
	bJ = ad
	bK = ae
aM:
	ey = m.G1
	if ey == 0 {
		goto aN
	}
	aS = aR
	aT = bI
aO:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(d == 14) != 0 {
		goto aP
	}
aQ:
	e7 = m.G1
	if e7 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 16
	bT = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	bV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = bU
	a0 = bX
	a1 = bV
	n = bW
	goto j
a:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = i
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = e
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = h
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 16
	m.StepsLeft = b
	return 0
k:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	d = b4
	goto l
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	A = a2
	B = base.B2i32(a2 == 0)
	goto n
o:
	if B != 0 {
		bl = c
		ar = A
		as = B
		at = n
		goto S
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A - -64)))
	j = a3
	C = base.B2i32(a3 == 0)
	goto p
q:
	if C != 0 {
		am = j
		t = C
		k = n
		goto c
	}
	b8 = base.B2i32(c == j)
	if c == j {
		am = j
		t = b8
		k = n
		goto c
	}
	a4 = j & 3
	if a4 != 0 {
		P = c
		u = j
		Q = a4
		R = n
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = ai & 2048
	if aj != 0 {
		P = c
		u = j
		Q = ai
		R = aj
		goto d
	}
	D = base.B2i32(ai&16415 != 16389)
	E = aj
	goto r
s:
	a5 = b9
	goto t
u:
	a6 = a5
	goto v
w:
	m.StepsLeft = b - 1
	Fn9432(m, j)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		e = c
		f = j
		g = D
		h = E
		i = 0
		goto a
	}
	goto x
y:
	o = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cd = base.B2i32(o == 0)
	if o == 0 {
		bm = c
		au = cd
		av = o
		aw = E
		goto ab
	}
	F = *(*int32)(unsafe.Add(a, uint32(o+8)))
	ce = base.B2i32(F < 0)
	if F < 0 {
		ax = c
		T = ce
		U = o
		V = F
		goto ah
	}
	s = 0
	G = o
	H = F
	goto z
A:
	al = 1
	m.StepsLeft = b - 1
	cg = Fn12318(m, H, al, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == al {
		e = c
		f = s
		g = G
		h = H
		i = al
		goto a
	}
	l = cg
	goto B
C:
	if l == -1 {
		bu = c
		bv = s
		X = G
		aC = l
		goto ap
	}
	a7 = base.B2i32(l&1 == 0)
	if l&1 == 0 {
		bi = c
		aq = s
		bj = a7
		bk = l
		goto Q
	}
	a8 = a7
	goto D
E:
	ck = base.B2i32(c == 0)
	if c == 0 {
		r = c
		v = ck
		w = t
		x = k
		goto b
	}
	a9 = c & 3
	if a9 != 0 {
		r = c
		v = a9
		w = t
		x = k
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = an & 2048
	if ao != 0 {
		r = c
		v = an
		w = ao
		x = k
		goto b
	}
	I = base.B2i32(an&16415 != 16389)
	J = ao
	goto F
G:
	ba = cl
	goto H
I:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(d == 2) != 0 {
		goto aS
	}
aT:
	goto J
aS:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		e = c
		f = I
		g = J
		h = k
		i = 2
		goto a
	}
	goto aT
K:
	p = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cp = base.B2i32(p == 0)
	if p == 0 {
		bA = p
		aJ = cp
		aK = J
		aL = k
		goto ay
	}
	K = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bb = base.B2i32(K < 0)
	if K < 0 {
		aM = p
		ac = K
		ad = bb
		ae = k
		goto aE
	}
	L = p
	N = K
	ap = bb
	goto L
M:
	bc = 1
	m.StepsLeft = b - 1
	cr = Fn12318(m, N, bc, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == bc {
		e = L
		f = N
		g = ap
		h = k
		i = 3
		goto a
	}
	q = cr
	goto N
O:
	bd = base.B2i32(q == -1)
	if q == -1 {
		aR = L
		bI = q
		bJ = bd
		bK = k
		goto aM
	}
	be = 0 - q&1
	bf = be
	bg = be & 6
	bh = bd
	goto P
R:
	m.StepsLeft = b
	return aq
T:
	cw = *(*int32)(unsafe.Add(a, _consts[14]))
	O = cw
	goto U
V:
	m.StepsLeft = b - 1
	Fn4959(m, O, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		e = O
		f = ar
		g = as
		h = at
		i = 4
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn5100(m, u)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		e = P
		f = u
		g = Q
		h = R
		i = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cE = *(*int32)(unsafe.Add(a, _consts[14]))
	S = cE
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4959(m, S, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		e = S
		f = au
		g = av
		h = aw
		i = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	ay = 0
	cJ = m.G1
	if cJ == 2 {
		goto aU
	}
	bo = ay
	bp = ay
aV:
	cQ = m.G1
	if cQ == 2 {
		goto aW
	}
	bq = ay
aX:
	cX = m.G1
	if cX == 0 {
		goto aY
	}
	aA = bo
	aB = bp
aZ:
	cZ = m.G1
	bs = 0
	if base.B2i32(cZ == bs)|base.B2i32(bq == bs) != 0 {
		goto a0
	}
a1:
	c1 = m.G1
	if c1 == 0 {
		goto a2
	}
e:
	db = m.G1
	if db == 1 {
		e = ax
		f = T
		g = U
		h = V
		i = 7
		goto a
	}
	goto aj
aU:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(bn)))
	cP = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = cP
	bp = cO
	goto aV
a3:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aB
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aA
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 8
	goto e
aW:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bq = cW
	goto aX
aY:
	cY = m.G0
	az = cY - 16
	m.G0 = az
	m.StepsLeft = b - 1
	br = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = br
	aA = br
	aB = az
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn10059(m, aA)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto a3
	}
	goto a1
a2:
	m.G0 = aB + 16
	goto e
ak:
	dd = *(*int32)(unsafe.Add(a, _consts[14]))
	W = dd
	goto al
am:
	m.StepsLeft = b - 1
	Fn4959(m, W, 19360624, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		e = W
		f = T
		g = U
		h = V
		i = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	di = *(*int32)(unsafe.Add(a, _consts[75]))
	dj = *(*int32)(unsafe.Add(a, uint32(X+24)))
	Y = di
	Z = dj
	goto ar
as:
	dl = m.G1
	if dl == 2 {
		goto a4
	}
	aa = 16834782
	aE = Y
	aF = Z
a5:
	dt = m.G1
	if dt == 2 {
		goto a6
	}
	aG = 0
a7:
	dA = m.G1
	bw = 0
	if base.B2i32(dA == bw)|base.B2i32(aG == bw) != 0 {
		goto a8
	}
	aH = aa
a9:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(aG == 1) != 0 {
		goto ba
	}
bb:
	dF = m.G1
	if dF == 0 {
		goto bc
	}
bd:
	dP = m.G1
	if dP == 1 {
		e = Y
		f = Z
		g = X
		h = aC
		i = 9
		goto a
	}
	goto at
a4:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(aD)))
	dr = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aa = dq
	aE = dr
	aF = ds
	goto a5
f:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bz
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = by
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aF
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	goto bd
a6:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aG = dz
	goto a7
a8:
	m.StepsLeft = b - 1
	dB = Fn5093(m, aa, aE, aF)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		by = aa
		bz = 0
		goto f
	}
	aH = dB
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5130(m, aH)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dE = m.G1
	if dE == bx {
		by = aH
		bz = bx
		goto f
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	Fn5100(m, r)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		e = r
		f = v
		g = w
		h = x
		i = 10
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dV = *(*int32)(unsafe.Add(a, _consts[14]))
	ab = dV
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4959(m, ab, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		e = ab
		f = aJ
		g = aK
		h = aL
		i = 11
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	aN = 0
	d0 = m.G1
	if d0 == 2 {
		goto be
	}
	bC = aN
	bD = aN
bf:
	d7 = m.G1
	if d7 == 2 {
		goto bg
	}
	bE = aN
bh:
	ee = m.G1
	if ee == 0 {
		goto bi
	}
	aP = bC
	aQ = bD
bj:
	eg = m.G1
	bG = 0
	if base.B2i32(eg == bG)|base.B2i32(bE == bG) != 0 {
		goto bk
	}
bl:
	ei = m.G1
	if ei == 0 {
		goto bm
	}
g:
	es = m.G1
	if es == 1 {
		e = aM
		f = ac
		g = ad
		h = ae
		i = 12
		goto a
	}
	goto aG
be:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bB)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = d6
	bD = d5
	goto bf
bn:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aP
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 8
	goto g
bg:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bE = ed
	goto bh
bi:
	ef = m.G0
	aO = ef - 16
	m.G0 = aO
	m.StepsLeft = b - 1
	bF = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bF
	aP = bF
	aQ = aO
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn10059(m, aP)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto bn
	}
	goto bl
bm:
	m.G0 = aQ + 16
	goto g
aH:
	eu = *(*int32)(unsafe.Add(a, _consts[14]))
	af = eu
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4959(m, af, 19360624, 0)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		e = af
		f = ac
		g = ad
		h = ae
		i = 13
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	ez = *(*int32)(unsafe.Add(a, _consts[75]))
	eA = *(*int32)(unsafe.Add(a, uint32(aR+24)))
	aS = eA
	aT = ez
	goto aO
aP:
	eC = m.G1
	if eC == 2 {
		goto bo
	}
	ag = 16834782
	aV = aT
	aW = aS
bp:
	eK = m.G1
	if eK == 2 {
		goto bq
	}
	aX = 0
br:
	eR = m.G1
	bL = 0
	if base.B2i32(eR == bL)|base.B2i32(aX == bL) != 0 {
		goto bs
	}
	aY = ag
bt:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aX == 1) != 0 {
		goto bu
	}
bv:
	eW = m.G1
	if eW == 0 {
		goto bw
	}
bx:
	e6 = m.G1
	if e6 == 1 {
		e = aS
		f = aT
		g = bJ
		h = bK
		i = 14
		goto a
	}
	goto aQ
bo:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 12
	eG = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(aU)))
	eI = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ag = eH
	aV = eI
	aW = eJ
	goto bp
h:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bO
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bN
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aW
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 12
	goto bx
bq:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	aX = eQ
	goto br
bs:
	m.StepsLeft = b - 1
	eS = Fn5093(m, ag, aV, aW)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		bN = ag
		bO = 0
		goto h
	}
	aY = eS
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5130(m, aY)
	a = m.M
	b = m.StepsLeft
	bM = 1
	eV = m.G1
	if eV == bM {
		bN = aY
		bO = bM
		goto h
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, cv, cw, cx, cy, cz, E, cA, cB, cC, cD, v, w, d, bo, cE int32
	var cF, cG, cH, cI, cJ, cK, e, cL, U, cM, cN, o, bp, cO, bq, p int32
	var cP, cQ, cR, br, bs, bt, aA, V, cS, bu, cT, cU, bv, y, c, cV int32
	var W, cW, bw, cX, bx, cY, by, cZ, c0, bz, X, bA, Y, F, c1, bB int32
	var c2, c3, c4, n, c5, bC, c6, G, bD, bE, Z, r, z, c7, bF, bG int32
	var aB, c8, H, c9, da, db, dc, dd, I, de, df, dg, dh, di, J, A int32
	var bH, bI, aC, dj, dk, dl, dm, dn, do, dp, aa, dq, dr, bJ, ds, dt int32
	var aD, s, du, ab, dv, bK, dw, dx, ac, dy, dz, ad, dA, dB, bL, dC int32
	var aE, dD, dE, dF, aF, aG, aH, dG, bM, dH, dI, dJ, aI, aJ, aK, aL int32
	var aM, dK, dL, dM, dN, dO, dP, K, dQ, dR, dS, dT, aN, dU, dV, B int32
	var dW, aO, dX, dY, dZ, d0, d1, L, d2, d3, d4, d5, aP, aQ, bN, bO int32
	var d6, d7, d8, d9, ea, eb, ec, bP, ed, ee, aR, ae, aS, af, ef, bQ int32
	var eg, eh, ag, ei, bR, ej, ek, el, em, en, eo, N, ep, eq, er, es int32
	var et, bS, bT, bU, aT, eu, bV, ev, ew, ex, ey, ez, aU, eA, bW, eB int32
	var eC, eD, eE, eF, eG, eH, bX, eI, bY, eJ, ah, eK, bZ, b0, eL, eM int32
	var q, eN, b1, b2, b3, eO, b4, eP, eQ, eR, eS, eT, eU, eV, aV, eW int32
	var eX, eY, aW, eZ, aX, e0, O, ai, aj, ak, e1, b5, e2, e3, e4, e5 int32
	var e6, aY, e7, e8, e9, al, aZ, a0, fa, fb, fc, fd, fe, ff, fg, a1 int32
	var fh, b6, fi, fj, a2, fk, b7, fl, fm, b8, b9, fn, fo, fp, fq, fr int32
	var fs, a3, ft, fu, fv, fw, fx, P, Q, C, R, fy, fz, fA, ca, a4 int32
	var a5, a6, fB, fC, am, fD, fE, fF, a7, an, ao, ap, fG, a8, fH, fI int32
	var fJ, fK, fL, cb, fM, fN, cc, cd, fO, fP, fQ, fR, fS, fT, fU, ce int32
	var fV, fW, a9, cf, ba, bb, fX, cg, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var ch, f6, f7, f8, f9, ga, gb, aq, gc, gd, ge, bc, ar, as, at, gf int32
	var gg, au, gh, gi, gj, ci, cj, bd, ck, gk, gl, gm, be, bf, gn, gp int32
	var gq, gr, gs, gt, bg, gu, gv, gw, av, bh, bi, gx, gy, gz, gA, gB int32
	var gC, gD, bj, gE, cl, gF, gG, bk, gH, cm, gI, gJ, cn, co, gK, gL int32
	var gM, gN, gO, gP, bl, gQ, gR, gS, gT, gU, f, g, h, i, j, gV int32
	var gW, gX, gY, gZ, g0, S, g1, g2, g3 int32
	var g4, D, g5, cp, k, g6, bm, g7, cq, cr, t, g8, g9, x, cs, ct int64
	var u, aw, T, bn, ax, ay, cu, l int64
	_ = dH
	az = 0
	cv = m.G1
	if cv == 2 {
		goto o
	}
	v = l0
	w = l1
	d = l2
	bo = az
	D = 0
p:
	cE = m.G1
	if cE == 2 {
		goto q
	}
	e = az
r:
	cL = m.G1
	if cL != 0 {
		goto s
	}
	U = base.B2i32(v <= 0)
t:
	cM = m.G1
	if cM == 0 {
		goto u
	}
	o = U
	bp = az
v:
	cO = m.G1
	if cO == 0 {
		goto w
	}
	aA = v
	V = w
x:
	cS = m.G1
	bu = 0
	if base.B2i32(cS == bu)|base.B2i32(e == bu) != 0 {
		goto y
	}
	bv = aA
z:
	y = V
	c = bv
b:
	cV = m.G1
	if cV != 0 {
		goto A
	}
	W = base.B2i32(o&1 == 0)
B:
	cW = m.G1
	if W|cW == 0 {
		goto C
	}
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	cp = D
E:
	by = W
	k = cp
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	Y = by
	F = o
H:
	c1 = m.G1
	if Y != 0 {
		goto I
	}
	bB = 1
J:
	if bB != 0 {
		goto K
	}
L:
	c4 = m.G1
	if c4 == 0 {
		goto M
	}
	Z = Y
	r = d
	z = F
N:
	c7 = m.G1
	if c7 == 0 {
		goto O
	}
	aB = Z
P:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 3) != 0 {
		goto Q
	}
R:
	aN = aB
f:
	dU = m.G1
	if dU == 0 {
		goto S
	}
	B = aN
T:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(e == 4) != 0 {
		goto U
	}
	t = k
V:
	et = m.G1
	if et == 0 {
		goto W
	}
	aT = c
X:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
	aX = aT
Z:
	e0 = m.G1
	if e0 == 0 {
		goto aa
	}
	O = aX
	ai = B
	aj = r
	ak = z
	aw = t
g:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	fx = m.G1
	if fx == 0 {
		goto ad
	}
	P = O
	Q = ai
	C = aj
	R = ak
	T = aw
c:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	fA = m.G1
	if fA == 0 {
		goto ag
	}
	ca = P
	a4 = Q
	a5 = C
	a6 = R
	bn = T
ah:
	fB = m.G1
	if fB == 0 {
		goto ai
	}
	am = ca
aj:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(e == 8) != 0 {
		goto ak
	}
al:
	fF = m.G1
	if fF == 0 {
		goto am
	}
	a7 = am
	an = a4
	ao = a5
	ap = a6
	ax = bn
an:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(e == 9) != 0 {
		goto ao
	}
ap:
	ga = m.G1
	if ga == 0 {
		goto aq
	}
	aq = a7
ar:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(e == 10) != 0 {
		goto as
	}
at:
	ge = m.G1
	if ge == 0 {
		goto au
	}
	bc = aq
	ar = an
	as = ao
	at = ap
	ay = ax
h:
	gf = m.G1
	if gf == 0 {
		goto av
	}
	au = bc
aw:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(e == 11) != 0 {
		goto ax
	}
ay:
	gj = m.G1
	if gj == 0 {
		goto az
	}
	ci = au
	cj = ar
	bd = as
	ck = at
	cu = ay
aA:
	gk = m.G1
	if gk == 0 {
		goto aB
	}
	be = ci
	bf = cj
aC:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 12) != 0 {
		goto aD
	}
aE:
	gU = m.G1
	if gU == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 24
	cz = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	cB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(E)+12))
	g4 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	v = cA
	w = cD
	d = cB
	bo = cC
	D = g4
	goto p
a:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = j
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = l
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 24
	m.StepsLeft = b
	return 0
q:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	e = cK
	goto r
s:
	U = bo
	goto t
u:
	if U != 0 {
		O = v
		ai = w
		aj = d
		ak = U
		aw = D
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(w)))
	o = cN
	bp = base.B2i32(v != 1)
	goto v
w:
	bq = 0
	if bp == bq {
		y = w
		c = bq
		goto b
	}
	if v != 2 {
		O = v
		ai = w
		aj = d
		ak = o
		aw = D
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(w+4)))
	cP = *(*int32)(unsafe.Add(a, _consts[81]))
	if p == cP {
		y = p
		c = 0
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[82]))
	if cQ == p {
		y = p
		c = 1
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, _consts[83]))
	if cR == p {
		y = p
		c = 2
		goto b
	}
	br = 1
	bs = 0
	bt = base.B2i32(p&br == bs)
	if bt == bs {
		y = p
		c = p >> (uint(br) % 32)
		goto b
	}
	aA = bt
	V = p
	goto x
y:
	m.StepsLeft = b - 1
	cT = Fn7322(m, V)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		f = aA
		g = V
		h = d
		i = o
		l = D
		j = 0
		goto a
	}
	bv = cT
	goto z
A:
	W = y
	goto B
C:
	bw = o >> 1
	by = bw
	k = base.I64_extend_i32_s(bw)
	goto F
D:
	m.StepsLeft = b - 1
	g5 = Fn7350(m, o)
	a = m.M
	b = m.StepsLeft
	bx = 1
	cY = m.G1
	if cY == bx {
		f = c
		g = W
		h = d
		i = o
		l = D
		j = bx
		goto a
	}
	cp = g5
	goto E
G:
	c0 = base.B2i32(d == 0)
	if d == 0 {
		P = c
		Q = c0
		C = d
		R = o
		T = k
		goto c
	}
	bz = d & 3
	if bz != 0 {
		P = c
		Q = bz
		C = d
		R = o
		T = k
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = X & 2048
	if bA != 0 {
		P = c
		Q = bA
		C = d
		R = X
		T = k
		goto c
	}
	Y = base.B2i32(X&16415 != 16389)
	F = X
	goto H
I:
	bB = c1
	goto J
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 2) != 0 {
		goto aG
	}
aH:
	goto L
aG:
	m.StepsLeft = b - 1
	Fn9432(m, d)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		f = c
		g = Y
		h = d
		i = F
		l = k
		j = 2
		goto a
	}
	goto aH
M:
	n = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c5 = base.B2i32(n == 0)
	if n == 0 {
		ca = c
		a4 = c5
		a5 = n
		a6 = F
		bn = k
		goto ah
	}
	bC = *(*int32)(unsafe.Add(a, uint32(n+8)))
	c6 = base.B2i32(bC < 0)
	if bC < 0 {
		a7 = c
		an = c6
		ao = n
		ap = F
		ax = k
		goto an
	}
	G = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if G&1 != 0 {
		goto aI
	}
aJ:
	Z = base.B2i32(G&2 == 0)
	r = n
	z = G
	goto N
aI:
	bD = *(*int32)(unsafe.Add(a, uint32(n+56)))
	if bD != 0 {
		bc = c
		ar = bD
		as = n
		at = G
		ay = k
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n+96)))
	if bE != 0 {
		bc = c
		ar = bE
		as = n
		at = G
		ay = k
		goto h
	}
	goto aJ
O:
	if Z != 0 {
		aN = Z
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r+40)))
	bG = base.B2i32(bF == 0)
	if bF == 0 {
		aN = bG
		goto f
	}
	aB = bG
	goto P
Q:
	H = 0
	c9 = m.G1
	if c9 == 2 {
		goto aK
	}
	J = 16924022
	A = H
	bH = H
	bI = H
	aC = H
aL:
	dj = m.G1
	if dj == 2 {
		goto aM
	}
	aa = H
aN:
	dq = m.G1
	if dq == 0 {
		goto aO
	}
	aD = bH
	s = bI
aP:
	du = m.G1
	if du == 0 {
		goto aQ
	}
	ab = aD
aR:
	dv = m.G1
	bK = 0
	if base.B2i32(dv == bK)|base.B2i32(aa == bK) != 0 {
		goto aS
	}
	ac = ab
aT:
	dy = m.G1
	if dy == 0 {
		goto aU
	}
	ad = aC
aV:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(aa == 1) != 0 {
		goto aW
	}
	aE = A
aX:
	dD = m.G1
	if dD == 0 {
		goto aY
	}
	aF = J
	aG = aE
	aH = ac
aZ:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(aa == 2) != 0 {
		goto a0
	}
i:
	dJ = m.G1
	if dJ == 0 {
		goto a1
	}
j:
	dT = m.G1
	if dT == 1 {
		f = c
		g = aB
		h = r
		i = z
		l = k
		j = 3
		goto a
	}
	goto R
aK:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 20
	dd = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(I)))
	df = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(I)+16))
	di = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = de
	A = di
	bH = df
	bI = dg
	aC = dh
	goto aL
d:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aL
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 20
	goto j
aM:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	aa = dp
	goto aN
aO:
	dr = m.G0
	bJ = dr - 16
	m.G0 = bJ
	m.StepsLeft = b - 1
	ds = Fn10879(m)
	a = m.M
	b = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aD = base.B2i32(dt == 2)
	s = bJ
	goto aP
aQ:
	if aD != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	ab = s + 8
	goto aR
aS:
	m.StepsLeft = b - 1
	dw = Fn11001(m, ab)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		aI = J
		aJ = A
		aK = ab
		aL = aC
		aM = 0
		goto d
	}
	ac = dw
	goto aT
aU:
	dz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ad = dz
	goto aV
aW:
	m.StepsLeft = b - 1
	dB = Fn4967(m, 0, ac, ad, J, A)
	a = m.M
	b = m.StepsLeft
	bL = 1
	dC = m.G1
	if dC == bL {
		aI = J
		aJ = A
		aK = ac
		aL = ad
		aM = bL
		goto d
	}
	aE = dB
	goto aX
aY:
	dE = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aE
	dF = *(*int32)(unsafe.Add(a, _consts[79]))
	aF = dE
	aG = dF
	aH = s + 12
	goto aZ
a0:
	bM = 1
	m.StepsLeft = b - 1
	dH = Fn10856(m, aF, aG, bM, aH)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == bM {
		aI = aF
		aJ = aG
		aK = aH
		aL = ad
		aM = 2
		goto d
	}
	goto i
a1:
	m.G0 = s + 16
	goto j
S:
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(r+8)))
	B = dV
	goto T
U:
	aO = 0
	dX = m.G1
	if dX == 2 {
		goto a2
	}
	aP = B
	bm = k
	aQ = c
	bN = aO
	bO = aO
a3:
	d6 = m.G1
	if d6 == 2 {
		goto a4
	}
	bP = aO
a5:
	ed = m.G1
	if ed == 0 {
		goto a6
	}
	ae = aQ
	aS = bN
	af = bO
a7:
	ef = m.G1
	bQ = 0
	if base.B2i32(ef == bQ)|base.B2i32(bP == bQ) != 0 {
		goto a8
	}
	ag = ae
a9:
	ei = m.G1
	if ei == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	es = m.G1
	if es == 1 {
		f = c
		g = B
		h = r
		i = z
		l = k
		j = 4
		goto a
	}
	t = cr
	goto V
a2:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 24
	d1 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(L)))
	g6 = *(*int64)(unsafe.Add(a, uint32(L)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	aP = d2
	bm = g6
	aQ = d3
	bN = d5
	bO = d4
	goto a3
bb:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aP
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aS
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 24
	cr = 0
	goto k
a4:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bP = ec
	goto a5
a6:
	ee = m.G0
	aR = ee - 16
	m.G0 = aR
	ae = aQ & 255
	aS = aR + 8
	af = aR
	goto a7
a8:
	m.StepsLeft = b - 1
	eg = Fn12366(m, aP, bm, ae, aS)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto bb
	}
	ag = eg
	goto a9
ba:
	if ag != 0 {
		goto bc
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	cq = g7
bd:
	m.G0 = af + 16
	cr = cq
	goto k
bc:
	if ag == 76 {
		goto be
	}
	bR = ag
bf:
	*(*int32)(unsafe.Add(a, _consts[75])) = bR
	cq = -1
	goto bd
be:
	bR = 70
	goto bf
W:
	if t < 0 {
		goto bg
	}
bh:
	bT = base.B2i32(2147483647 < uint64(t+1073741824))
	if bT == 0 {
		goto bi
	}
	aT = bT
	goto X
bg:
	bS = *(*int32)(unsafe.Add(a, _consts[75]))
	if bS != 0 {
		ci = bS
		cj = B
		bd = r
		ck = z
		cu = t
		goto aA
	}
	goto bh
bi:
	bU = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(t)<<(uint(bU)%32) | bU
Y:
	bV = 0
	ev = m.G1
	if ev == 2 {
		goto bj
	}
	x = t
	bW = bV
	cs = 0
bk:
	eB = m.G1
	if eB == 2 {
		goto bl
	}
	bX = bV
bm:
	eI = m.G1
	if eI == 0 {
		goto bn
	}
	ah = bW
	u = cs
bo:
	eK = m.G1
	bZ = 0
	if base.B2i32(eK == bZ)|base.B2i32(bX == bZ) != 0 {
		goto bp
	}
	q = ah
bq:
	eN = m.G1
	if eN == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eZ = m.G1
	if eZ == 1 {
		f = aT
		g = B
		h = r
		i = z
		l = t
		j = 5
		goto a
	}
	aX = aW
	goto Z
bj:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 20
	ez = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ez)))
	g8 = *(*int64)(unsafe.Add(a, uint32(aU)))
	g9 = *(*int64)(unsafe.Add(a, uint32(aU)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	x = g8
	bW = eA
	cs = g9
	goto bk
bs:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = x
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(aV)+12)) = u
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 20
	aW = 0
	goto e
bl:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	bX = eH
	goto bm
bn:
	if !(uint64(x+1073741824) <= 2147483647) {
		ct = x >> 63
		eJ = *(*int32)(unsafe.Add(a, _consts[80]))
		ah = eJ
		u = ct ^ x - ct
		goto bo
	}
	bY = 1
	aW = base.I32_wrap_i64(x)<<(uint(bY)%32) | bY
	goto e
bp:
	b0 = 1
	m.StepsLeft = b - 1
	eL = Fn4097(m, ah, 2, b0)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == b0 {
		goto bs
	}
	q = eL
	goto bq
br:
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b1&16384 != 0 {
		goto bt
	}
	eO = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int64)(unsafe.Add(a, uint32(eO))) = u
	if 4294967296 <= uint64(u) {
		goto bu
	}
	b4 = base.B2i32(base.I32_wrap_i64(u) != 0)
bv:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = b4
bw:
	if x < 0 {
		goto bx
	}
by:
	aW = q
	goto e
bt:
	*(*int64)(unsafe.Add(a, uint32(q+12))) = u
	if base.I32_wrap_i64(u) != 0 {
		goto bz
	}
	b2 = 0
bA:
	if 4294967296 <= uint64(u) {
		goto bB
	}
	b3 = b2
bC:
	*(*int32)(unsafe.Add(a, uint32(q))) = b1&-16744449 | b3
	goto bw
bz:
	b2 = 32768
	goto bA
bB:
	b3 = 65536
	goto bC
bu:
	b4 = 2
	goto bv
bx:
	eP = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = eP & -8193
	goto by
aa:
	m.StepsLeft = b
	return aX
ab:
	b5 = 2
	e2 = m.G1
	if e2 == b5 {
		goto bD
	}
	al = O
	aZ = 1
	a0 = b5
bE:
	fa = m.G1
	if fa == 2 {
		goto bF
	}
	a1 = 0
bG:
	fh = m.G1
	b6 = 0
	if base.B2i32(fh == b6)|base.B2i32(a1 == b6) != 0 {
		goto bH
	}
	a2 = al
bI:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(a1 == 1) != 0 {
		goto bJ
	}
bK:
	fm = m.G1
	if fm == 0 {
		goto bL
	}
bM:
	fw = m.G1
	if fw == 1 {
		f = O
		g = ai
		h = aj
		i = ak
		l = aw
		j = 6
		goto a
	}
	goto ac
bD:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 12
	e6 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	e8 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	al = e7
	aZ = e8
	a0 = e9
	goto bE
l:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = b9
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = b8
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 12
	goto bM
bF:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	a1 = fg
	goto bG
bH:
	m.StepsLeft = b - 1
	fi = Fn10703(m, al, aZ, a0)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		b8 = al
		b9 = 0
		goto l
	}
	a2 = fi
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn5130(m, a2)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	fl = m.G1
	if fl == b7 {
		b8 = a2
		b9 = b7
		goto l
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn5100(m, C)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		f = P
		g = Q
		h = C
		i = R
		l = T
		j = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fC = *(*int32)(unsafe.Add(a, _consts[14]))
	am = fC
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4959(m, am, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		f = am
		g = a4
		h = a5
		i = a6
		l = bn
		j = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	a8 = 0
	fH = m.G1
	if fH == 2 {
		goto bN
	}
	cc = a8
	cd = a8
bO:
	fO = m.G1
	if fO == 2 {
		goto bP
	}
	ce = a8
bQ:
	fV = m.G1
	if fV == 0 {
		goto bR
	}
	ba = cc
	bb = cd
bS:
	fX = m.G1
	cg = 0
	if base.B2i32(fX == cg)|base.B2i32(ce == cg) != 0 {
		goto bT
	}
bU:
	fZ = m.G1
	if fZ == 0 {
		goto bV
	}
m:
	f9 = m.G1
	if f9 == 1 {
		f = a7
		g = an
		h = ao
		i = ap
		l = ax
		j = 9
		goto a
	}
	goto ap
bN:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 8
	fL = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(cb)))
	fN = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	cc = fN
	cd = fM
	goto bO
bW:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = 0
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = bb
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = ba
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 8
	goto m
bP:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ce = fU
	goto bQ
bR:
	fW = m.G0
	a9 = fW - 16
	m.G0 = a9
	m.StepsLeft = b - 1
	cf = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cf
	ba = cf
	bb = a9
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn10059(m, ba)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		goto bW
	}
	goto bU
bV:
	m.G0 = bb + 16
	goto m
aq:
	gb = *(*int32)(unsafe.Add(a, _consts[14]))
	aq = gb
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4959(m, aq, 19360624, 0)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		f = aq
		g = an
		h = ao
		i = ap
		l = ax
		j = 10
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	gg = *(*int32)(unsafe.Add(a, _consts[14]))
	au = gg
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4959(m, au, 16924022, 0)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		f = au
		g = ar
		h = as
		i = at
		l = ay
		j = 11
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	gl = *(*int32)(unsafe.Add(a, _consts[75]))
	gm = *(*int32)(unsafe.Add(a, uint32(bd+24)))
	be = gl
	bf = gm
	goto aC
aD:
	gp = m.G1
	if gp == 2 {
		goto bX
	}
	av = 16853494
	bh = be
	bi = bf
bY:
	gx = m.G1
	if gx == 2 {
		goto bZ
	}
	bj = 0
b0:
	gE = m.G1
	cl = 0
	if base.B2i32(gE == cl)|base.B2i32(bj == cl) != 0 {
		goto b1
	}
	bk = av
b2:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(bj == 1) != 0 {
		goto b3
	}
b4:
	gJ = m.G1
	if gJ == 0 {
		goto b5
	}
b6:
	gT = m.G1
	if gT == 1 {
		f = be
		g = bf
		h = bd
		i = ck
		l = cu
		j = 12
		goto a
	}
	goto aE
bX:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 12
	gt = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(bg)))
	gv = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	av = gu
	bh = gv
	bi = gw
	goto bY
n:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = co
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cn
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bi
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 12
	goto b6
bZ:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	bj = gD
	goto b0
b1:
	m.StepsLeft = b - 1
	gF = Fn5093(m, av, bh, bi)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		cn = av
		co = 0
		goto n
	}
	bk = gF
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn5130(m, bk)
	a = m.M
	b = m.StepsLeft
	cm = 1
	gI = m.G1
	if gI == cm {
		cn = bk
		co = cm
		goto n
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bU, bV, bW, bX, bY, o, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var y, u, U, d, aX, C, aY, D, r, b8, b9, ca, cb, cc, cd, ce int32
	var e, cf, cg, aZ, V, t, ch, a0, at, ci, a1, au, cj, ck, cl, cm int32
	var cn, E, co, cp, cq, cr, cs, av, aw, W, a2, a3, ct, cu, cv, cw int32
	var cx, cy, cz, a4, cA, cB, ax, a5, cC, cD, cE, ay, az, cF, a6, cG int32
	var cH, a7, cI, cJ, cK, cL, cM, cN, cO, F, cP, cQ, cR, a8, cS, c int32
	var cT, aA, cU, cV, X, a9, ba, z, s, A, cW, cX, bb, cY, p, cZ int32
	var c0, bc, bd, aB, G, Y, c1, Z, aC, aD, c2, c3, c4, be, c5, c6 int32
	var aa, aE, ab, aF, bf, bg, bh, bi, bj, H, ac, v, ad, ae, c7, c8 int32
	var c9, I, da, bk, db, bl, aG, af, ag, ah, ai, aj, dc, dd, J, de int32
	var bm, df, dg, dh, di, dj, bn, dk, bo, dl, dm, dn, do, dp, dq, dr int32
	var bp, ds, bq, br, aH, dt, bs, du, dv, bt, dw, dx, dy, dz, dA, dB int32
	var dC, bu, dD, dE, dF, aI, dG, ak, dH, dI, dJ, dK, bv, aJ, al, am int32
	var an, ao, ap, dL, dM, K, dN, bw, dO, dP, dQ, dR, dS, bx, dT, by int32
	var dU, dV, dW, dX, dY, dZ, d0, bz, d1, bA, bB, aK, d2, bC, d3, d4 int32
	var bD, d5, d6, d7, d8, d9, ea, eb, bE, ec, ed, ee, aL, ef, aM, eg int32
	var eh, aq, ei, ej, ek, B, L, N, O, P, Q, R, el, em, en, bF int32
	var aN, aO, aP, aQ, aR, aS, eo, ep, ar, eq, er, es, bG, bH, bI, bJ int32
	var bK, bL, bM, et, eu, aT, ev, ew, ex, ey, ez, eA, bN, eB, eC, as int32
	var aU, eD, eE, eF, eG, eH, eI, eJ, aV, eK, bO, eL, eM, aW, eN, bP int32
	var eO, eP, bQ, bR, eQ, eR, eS, eT, eU, eV, bS, eW, eX, eY, eZ, e0 int32
	var f, g, h, i, j, k, l, n, e1, e2, e3, e4, e5, e6, q, e7 int32
	var e8, e9 int32
	var fa, w, fb, bT, fc, S, fd, T int64
	x = 0
	bU = m.G1
	if bU == 2 {
		goto g
	}
	y = l0
	u = l1
	U = l2
	w = l3
	d = l4
	aX = x
	C = x
	aY = x
	D = x
	r = x
h:
	b8 = m.G1
	if b8 == 2 {
		goto i
	}
	e = x
j:
	cf = m.G1
	if cf == 0 {
		goto k
	}
	V = aX
	t = aY
l:
	ch = m.G1
	if ch == 0 {
		goto m
	}
	at = V
n:
	ci = m.G1
	a1 = 0
	if base.B2i32(ci == a1)|base.B2i32(e == a1) != 0 {
		goto o
	}
	c = y
p:
	cT = m.G1
	if cT == 0 {
		goto q
	}
	z = at
	s = C
	A = D
r:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	p = u
t:
	cZ = m.G1
	if cZ == 0 {
		goto u
	}
	aB = z
	G = A
	Y = r
v:
	c1 = m.G1
	if c1 == 0 {
		goto w
	}
	aD = aB
x:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	c4 = m.G1
	if c4 == 0 {
		goto A
	}
	be = aD
B:
	c5 = m.G1
	if c5 == 0 {
		goto C
	}
	H = d
	ac = be
	v = s
	ad = G
	ae = Y
D:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	I = ac
F:
	da = m.G1
	if da == 0 {
		goto G
	}
	bl = c
	aG = p
	af = H
	ag = I
	ah = v
	ai = ad
	aj = ae
H:
	dc = m.G1
	if dc == 0 {
		goto I
	}
	J = bl
J:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	ak = aG
L:
	dH = m.G1
	if dH == 0 {
		goto M
	}
N:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	dK = m.G1
	if dK == 0 {
		goto Q
	}
	bv = J
	aJ = ak
	al = af
	am = ag
	an = ah
	ao = ai
	ap = aj
R:
	dL = m.G1
	if dL == 0 {
		goto S
	}
	K = bv
T:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
	aM = aJ
V:
	eg = m.G1
	if eg == 0 {
		goto W
	}
	aq = aM
X:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
Z:
	ek = m.G1
	if ek == 0 {
		goto aa
	}
	B = K
	L = aq
	N = al
	O = am
	P = an
	Q = ao
	R = ap
b:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
ac:
	en = m.G1
	if en == 0 {
		goto ad
	}
	bF = B
	aN = L
	aO = N
	aP = O
	aQ = P
	aR = Q
	aS = R
ae:
	eo = m.G1
	if eo == 0 {
		goto af
	}
	ar = bF
ag:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 9) != 0 {
		goto ah
	}
ai:
	es = m.G1
	if es == 0 {
		goto aj
	}
	bG = ar
	bH = aN
	bI = aO
	bJ = aP
	bK = aQ
	bL = aR
	bM = aS
ak:
	et = m.G1
	if et == 0 {
		goto al
	}
	aT = bG
am:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 10) != 0 {
		goto an
	}
ao:
	e0 = m.G1
	if e0 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 44
	bY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fa = *(*int64)(unsafe.Add(a, uint32(o)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+32))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+36))
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+40))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	y = bZ
	u = b7
	U = b0
	w = fa
	d = b1
	aX = b2
	C = b3
	aY = b4
	D = b5
	r = b6
	goto h
a:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = n
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = l
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 44
	m.StepsLeft = b
	return 0
i:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	e = ce
	goto j
k:
	cg = m.G0
	aZ = cg - 32
	m.G0 = aZ
	V = base.B2i32(w < 0)
	t = aZ
	goto l
m:
	if V != 0 {
		bl = y
		aG = u
		af = d
		ag = V
		ah = C
		ai = D
		aj = r
		goto H
	}
	fb = int64(*(*uint32)(unsafe.Add(a, _consts[84])))
	bT = base.I64_rem_u_s(w, fb)
	a0 = base.B2i32(bT != 0)
	if bT != 0 {
		bv = y
		aJ = u
		al = d
		am = a0
		an = C
		ao = D
		ap = r
		goto R
	}
	at = a0
	goto n
o:
	au = 0
	cj = m.G1
	if cj == 2 {
		goto aq
	}
	av = y
	aw = 20
	W = 19360848
	a2 = au
	a3 = au
ar:
	ct = m.G1
	if ct == 2 {
		goto as
	}
	a4 = au
at:
	cA = m.G1
	if cA == 0 {
		goto au
	}
	ay = a2
	az = a3
av:
	cF = m.G1
	a6 = 0
	if base.B2i32(cF == a6)|base.B2i32(a4 == a6) != 0 {
		goto aw
	}
	a7 = W
ax:
	cI = m.G1
	if cI == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cS = m.G1
	if cS == 1 {
		f = y
		g = u
		h = d
		i = at
		j = C
		k = D
		l = r
		n = 0
		goto a
	}
	c = a8
	goto p
aq:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 20
	cn = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	cp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(E)+16))
	av = co
	aw = cp
	W = cq
	a2 = cs
	a3 = cr
	goto ar
az:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = av
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ay
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
	a8 = 0
	goto e
as:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	a4 = cz
	goto at
au:
	cB = m.G0
	ax = cB - 16
	m.G0 = ax
	m.StepsLeft = b - 1
	a5 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = a5
	cC = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+12)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+328)))
	ay = cE
	az = ax
	goto av
aw:
	m.StepsLeft = b - 1
	cG = Fn5533(m, ay, av, aw, W)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto az
	}
	a7 = cG
	goto ax
ay:
	m.G0 = az + 16
	a8 = a7
	goto e
q:
	aA = c + 20
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if cU&1 == 0 {
		goto aA
	}
	X = aA
aB:
	*(*int64)(unsafe.Add(a, uint32(X))) = 0
	a9 = X + 16
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = X + 8
	*(*int64)(unsafe.Add(a, uint32(ba))) = 8589934592
	z = ba
	s = aA
	A = a9
	goto r
aA:
	cV = *(*int32)(unsafe.Add(a, uint32(aA)))
	X = cV
	goto aB
s:
	m.StepsLeft = b - 1
	cX = Fn6204(m, u)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cY = m.G1
	if cY == bb {
		f = c
		g = u
		h = d
		i = z
		j = s
		k = A
		l = r
		n = bb
		goto a
	}
	p = cX
	goto t
u:
	if c == 0 {
		B = c
		L = p
		N = d
		O = z
		P = s
		Q = A
		R = r
		goto b
	}
	if c&3 != 0 {
		B = c
		L = p
		N = d
		O = z
		P = s
		Q = A
		R = r
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c0&31 != 12 {
		B = c
		L = p
		N = d
		O = z
		P = s
		Q = A
		R = r
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bd = bc & -2
	aB = bd
	G = bd
	Y = bc
	goto v
w:
	Z = aB
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 19360848 {
		be = Z
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if aC != 0 {
		Z = aC
		goto aC
	}
	aD = aC
	goto x
y:
	m.StepsLeft = b - 1
	Fn4999(m, G, 19360848)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		f = c
		g = p
		h = d
		i = aD
		j = s
		k = G
		l = Y
		n = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if Y&1 == 0 {
		goto aD
	}
	aa = s
aE:
	aE = aa + 8
	ab = *(*int32)(unsafe.Add(a, uint32(aE)))
	if ab&512 != 0 {
		bF = c
		aN = p
		aO = d
		aP = aE
		aQ = aa
		aR = G
		aS = ab
		goto ae
	}
	aF = d & 128
	bf = 64
	bg = d & bf
	if bg != 0 {
		goto aF
	}
	bh = 9
aG:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF | bh | ab
	if aF != 0 {
		goto aH
	}
	bi = 3
aI:
	if bg != 0 {
		goto aJ
	}
	bj = 1
aK:
	H = bj
	ac = bi
	v = aa
	ad = aF
	ae = ab
	goto D
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)))
	aa = c6
	goto aE
aF:
	bh = bf
	goto aG
aH:
	bi = 1
	goto aI
aJ:
	bj = 2
	goto aK
E:
	m.StepsLeft = b - 1
	c8 = Fn12281(m, 0, U, ac, H, p, w)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		f = c
		g = p
		h = H
		i = ac
		j = v
		k = ad
		l = ae
		n = 3
		goto a
	}
	I = c8
	goto F
G:
	if I == -1 {
		bG = c
		bH = p
		bI = H
		bJ = I
		bK = v
		bL = ad
		bM = ae
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v+4))) = U
	bk = v + 8
	db = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = db | 260
	m.G0 = t + 32
	m.StepsLeft = b
	return c
I:
	dd = *(*int32)(unsafe.Add(a, _consts[31]))
	J = dd
	goto J
K:
	bm = 0
	df = m.G1
	if df == 2 {
		goto aL
	}
	S = w
	bo = bm
aM:
	dl = m.G1
	if dl == 2 {
		goto aN
	}
	bp = bm
aO:
	ds = m.G1
	if ds == 0 {
		goto aP
	}
	aH = bo
aQ:
	dt = m.G1
	bs = 0
	if base.B2i32(dt == bs)|base.B2i32(bp == bs) != 0 {
		goto aR
	}
	bt = aH
aS:
	dw = m.G1
	if dw == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dG = m.G1
	if dG == 1 {
		f = J
		g = aG
		h = af
		i = ag
		j = ah
		k = ai
		l = aj
		n = 4
		goto a
	}
	ak = aI
	goto L
aL:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 12
	dj = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dj)))
	fc = *(*int64)(unsafe.Add(a, uint32(bn)))
	dk = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	S = fc
	bo = dk
	goto aM
aU:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = S
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = aH
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	aI = 0
	goto c
aN:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bp = dr
	goto aO
aP:
	bq = base.B2i32(2147483647 < uint64(S+1073741824))
	if bq != 0 {
		aH = bq
		goto aQ
	}
	br = 1
	aI = base.I32_wrap_i64(S)<<(uint(br)%32) | br
	goto c
aR:
	m.StepsLeft = b - 1
	du = Fn4141(m, S)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aU
	}
	bt = du
	goto aS
aT:
	aI = bt
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	goto N
O:
	m.StepsLeft = b - 1
	Fn4959(m, J, 16986693, t)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		f = J
		g = ak
		h = af
		i = ag
		j = ah
		k = ai
		l = aj
		n = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	dM = *(*int32)(unsafe.Add(a, _consts[31]))
	K = dM
	goto T
U:
	bw = 0
	dO = m.G1
	if dO == 2 {
		goto aV
	}
	T = w
	by = bw
aW:
	dU = m.G1
	if dU == 2 {
		goto aX
	}
	bz = bw
aY:
	d1 = m.G1
	if d1 == 0 {
		goto aZ
	}
	aK = by
a0:
	d2 = m.G1
	bC = 0
	if base.B2i32(d2 == bC)|base.B2i32(bz == bC) != 0 {
		goto a1
	}
	bD = aK
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ef = m.G1
	if ef == 1 {
		f = K
		g = aJ
		h = al
		i = am
		j = an
		k = ao
		l = ap
		n = 6
		goto a
	}
	aM = aL
	goto V
aV:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 12
	dS = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dS)))
	fd = *(*int64)(unsafe.Add(a, uint32(bx)))
	dT = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	T = fd
	by = dT
	goto aW
a4:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int64)(unsafe.Add(a, uint32(bE))) = T
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = aK
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 12
	aL = 0
	goto d
aX:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bz = d0
	goto aY
aZ:
	bA = base.B2i32(2147483647 < uint64(T+1073741824))
	if bA != 0 {
		aK = bA
		goto a0
	}
	bB = 1
	aL = base.I32_wrap_i64(T)<<(uint(bB)%32) | bB
	goto d
a1:
	m.StepsLeft = b - 1
	d3 = Fn4141(m, T)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto a4
	}
	bD = d3
	goto a2
a3:
	aL = bD
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aM
	eh = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = eh
	aq = t + 16
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4959(m, K, 16987596, aq)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		f = K
		g = aq
		h = al
		i = am
		j = an
		k = ao
		l = ap
		n = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn5000(m, B, 16829921)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		f = B
		g = L
		h = N
		i = O
		j = P
		k = Q
		l = R
		n = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ep = *(*int32)(unsafe.Add(a, _consts[85]))
	ar = ep
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4959(m, ar, 16986049, 0)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		f = ar
		g = aN
		h = aO
		i = aP
		j = aQ
		k = aR
		l = aS
		n = 9
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	eu = *(*int32)(unsafe.Add(a, _consts[75]))
	aT = eu
	goto am
an:
	ew = m.G1
	if ew == 2 {
		goto a5
	}
	as = aT
	aU = 16834340
a6:
	eD = m.G1
	if eD == 2 {
		goto a7
	}
	aV = 0
a8:
	eK = m.G1
	bO = 0
	if base.B2i32(eK == bO)|base.B2i32(aV == bO) != 0 {
		goto a9
	}
	aW = as
ba:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(aV == 1) != 0 {
		goto bb
	}
bc:
	eP = m.G1
	if eP == 0 {
		goto bd
	}
be:
	eZ = m.G1
	if eZ == 1 {
		f = aT
		g = bH
		h = bI
		i = bJ
		j = bK
		k = bL
		l = bM
		n = 10
		goto a
	}
	goto ao
a5:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 8
	eA = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(bN)))
	eC = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	as = eB
	aU = eC
	goto a6
f:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bR
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aU
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 8
	goto be
a7:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	aV = eJ
	goto a8
a9:
	m.StepsLeft = b - 1
	eL = Fn5085(m, as, aU)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		bQ = as
		bR = 0
		goto f
	}
	aW = eL
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5130(m, aW)
	a = m.M
	b = m.StepsLeft
	bP = 1
	eO = m.G1
	if eO == bP {
		bQ = aW
		bR = bP
		goto f
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cG, cH, cI, cJ, cK, u, cL, cM, cN, cO, cP, cQ, c, e, p int32
	var aE, bA, S, cR, cS, cT, cU, cV, cW, cX, g, cY, cZ, bB, d, c0 int32
	var bC, T, c1, c2, c3, c4, c5, U, c6, c7, c8, c9, aF, bD, bE, bF int32
	var da, db, dc, dd, de, df, dg, aG, dh, di, aH, aI, dj, bG, aJ, bH int32
	var bI, bJ, dk, bK, A, aK, B, V, aL, W, dl, dm, bL, dn, do, dp int32
	var bM, bN, aM, X, aN, dq, Y, aO, aP, dr, bO, ds, dt, bP, du, bQ int32
	var aQ, dv, aR, bR, dw, bS, Z, dx, bT, bU, bV, bW, dy, dz, dA, dB int32
	var dC, dD, aa, dE, dF, dG, C, dH, ab, dI, ac, D, dJ, dK, bX, dL int32
	var ad, dM, dN, ae, af, dO, dP, dQ, bY, dR, ag, E, bZ, F, q, dS int32
	var b0, dT, dU, dV, dW, dX, aS, dY, dZ, f, b1, d0, d1, d2, d3, d4 int32
	var d5, d6, x, d7, aT, d8, d9, b2, b3, aU, ea, b4, eb, ec, b5, ed int32
	var ee, y, ef, eg, b6, eh, ei, ej, ek, el, em, en, eo, ep, b7, eq int32
	var er, b8, es, G, H, et, eu, ev, ew, ex, ey, aV, ez, eA, eB, eC int32
	var eD, ah, eE, eF, eG, eH, eI, ai, eJ, eK, eL, eM, aW, b9, ca, cb int32
	var eN, eO, eP, eQ, eR, eS, eT, aX, eU, eV, aY, aZ, eW, cc, a0, cd int32
	var ce, cf, eX, cg, I, a1, J, aj, a2, ak, eY, eZ, ch, e0, e1, e2 int32
	var ci, cj, a3, al, a4, e3, am, a5, a6, e4, ck, e5, e6, cl, e7, cm int32
	var a7, e8, a8, cn, e9, co, an, fa, cp, cq, cr, cs, fb, fc, fd, fe int32
	var ff, fg, ao, fh, fi, fj, K, fk, ap, fl, aq, L, fm, fn, fo, ar int32
	var fp, fq, as, at, fr, fs, ft, ct, fu, a9, N, au, fv, fw, cu, ba int32
	var bb, bc, fx, fy, av, fz, fA, fB, cv, bd, be, bf, fC, fD, aw, fE int32
	var fF, fG, bg, ax, O, P, fH, fI, ay, fJ, fK, fL, cw, bh, bi, bj int32
	var fM, fN, az, fO, fP, fQ, cx, bk, bl, bm, fR, fS, aA, fT, fU, fV int32
	var aB, aC, bn, bo, fW, fX, bp, bq, fY, fZ, f0, h, i, j, k, l int32
	var n, f1, f2, f3, f4, f5, f6, v, f7, f8, f9 int32
	var ga, r, gb, w, gc, gd, br, bs, ge, bt, bu, cy, gf, Q, z, s float64
	var bv, bw, aD, bx, by, bz, o float64
	var t, cz, cA, cB, cC, cD, cE, cF int64
	R = 0
	cG = m.G1
	if cG == 2 {
		goto l
	}
	c = l0
	e = l1
	p = l2
	aE = R
	bA = R
	S = R
	r = float64(0)
m:
	cR = m.G1
	if cR == 2 {
		goto n
	}
	g = R
o:
	cY = m.G1
	if cY == 0 {
		goto p
	}
	d = bA
q:
	c0 = m.G1
	bC = 0
	if base.B2i32(c0 == bC)|base.B2i32(g == bC) != 0 {
		goto r
	}
	ab = aE
s:
	dI = m.G1
	if dI == 0 {
		goto t
	}
	ac = ab
	D = S
u:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	ad = ac
w:
	dM = m.G1
	if dM == 0 {
		goto x
	}
	ae = ad
	af = D
y:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	bY = ae
A:
	dR = m.G1
	if dR == 0 {
		goto B
	}
	F = bY
	q = af
C:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	s = r
E:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	ap = p
G:
	fl = m.G1
	if fl == 0 {
		goto H
	}
	aq = ap
	L = F
I:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
	ar = aq
K:
	fp = m.G1
	if fp == 0 {
		goto L
	}
	as = ar
	at = L
M:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(g == 6) != 0 {
		goto N
	}
	ct = c
O:
	fu = m.G1
	if fu == 0 {
		goto P
	}
	cu = ct
	ba = as
	bb = at
	bc = q
	bv = s
Q:
	fx = m.G1
	if fx == 0 {
		goto R
	}
	av = cu
S:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(g == 7) != 0 {
		goto T
	}
U:
	fB = m.G1
	if fB == 0 {
		goto V
	}
	cv = av
	bd = ba
	be = bb
	bf = bc
	bw = bv
W:
	fC = m.G1
	if fC == 0 {
		goto X
	}
	aw = cv
Y:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 8) != 0 {
		goto Z
	}
aa:
	fG = m.G1
	if fG == 0 {
		goto ab
	}
	bg = aw
	ax = bd
	O = be
	P = bf
	aD = bw
h:
	fH = m.G1
	if fH == 0 {
		goto ac
	}
	ay = bg
ad:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(g == 9) != 0 {
		goto ae
	}
af:
	fL = m.G1
	if fL == 0 {
		goto ag
	}
	cw = ay
	bh = ax
	bi = O
	bj = P
	bx = aD
ah:
	fM = m.G1
	if fM == 0 {
		goto ai
	}
	az = cw
aj:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 10) != 0 {
		goto ak
	}
al:
	fQ = m.G1
	if fQ == 0 {
		goto am
	}
	cx = az
	bk = bh
	bl = bi
	bm = bj
	by = bx
an:
	fR = m.G1
	if fR == 0 {
		goto ao
	}
	aA = cx
ap:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(g == 11) != 0 {
		goto aq
	}
ar:
	fV = m.G1
	if fV == 0 {
		goto as
	}
	aB = aA
	aC = bk
	bn = bl
	bo = bm
	bz = by
i:
	fW = m.G1
	if fW == 0 {
		goto at
	}
	bp = aB
	bq = e
au:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(g == 12) != 0 {
		goto av
	}
aw:
	f0 = m.G1
	if f0 == 0 {
		goto ax
	}
	m.StepsLeft = b
	return
l:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 32
	cK = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	cM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ga = *(*float64)(unsafe.Add(a, uint32(u)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = cL
	e = cQ
	p = cM
	aE = cN
	bA = cO
	S = cP
	r = ga
	goto m
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = n
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = o
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 32
	m.StepsLeft = b
	return
n:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	g = cX
	goto o
p:
	cZ = m.G0
	bB = cZ - 48
	m.G0 = bB
	d = bB
	goto q
r:
	T = 0
	c1 = m.G1
	if c1 == 2 {
		goto ay
	}
	aF = c
	bD = T
	bE = T
	bF = T
az:
	da = m.G1
	if da == 2 {
		goto aA
	}
	aG = T
aB:
	dh = m.G1
	if dh == 0 {
		goto aC
	}
	aH = bD
	aI = bF
aD:
	dj = m.G1
	if aI != 0 {
		goto aE
	}
	bG = 1
aF:
	if bG == 0 {
		Z = aH
		goto f
	}
	aJ = aF
	bH = aH
	bI = bE
	bJ = aI
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = m.G1
	if dk == 0 {
		goto aH
	}
	B = aJ
	V = bH
	aL = bI
	W = bJ
aI:
	dl = m.G1
	if dl == 0 {
		goto aJ
	}
aK:
	dm = m.G1
	bL = 0
	if base.B2i32(dm == bL)|base.B2i32(aG == bL) != 0 {
		goto aL
	}
aM:
	do = m.G1
	if do == 0 {
		goto aN
	}
aO:
	dp = m.G1
	if dp == 0 {
		goto aP
	}
	aM = V
	X = aL
	aN = W
aQ:
	dq = m.G1
	if dq == 0 {
		goto aR
	}
	aP = aM
aS:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(aG == 1) != 0 {
		goto aT
	}
aU:
	dt = m.G1
	if dt == 0 {
		goto aV
	}
	bP = aP
aW:
	du = m.G1
	if du == 0 {
		goto aX
	}
	bS = bP
aY:
	Z = bS
f:
	dx = m.G1
	if dx == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dH = m.G1
	if dH == 1 {
		h = c
		i = e
		j = p
		k = aE
		l = S
		o = r
		n = 0
		goto a
	}
	ab = C
	goto s
ay:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 16
	c5 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(U)))
	c7 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aF = c6
	bD = c7
	bE = c9
	bF = c8
	goto az
j:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = bW
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = B
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bU
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	C = 0
	goto c
aA:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aG = dg
	goto aB
aC:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aF+8))))
	aH = 1
	aI = di & 128
	goto aD
aE:
	bG = dj
	goto aF
aH:
	bK = 0
	A = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	if A == 2 {
		Z = bK
		goto f
	}
	if A == 0 {
		goto a0
	}
	if A&3 != 0 {
		goto a1
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if aK&2048 != 0 {
		goto a2
	}
	B = A
	V = bK
	aL = aK
	W = aK&31 - 5
	goto aI
a0:
	C = 1
	goto c
a1:
	C = 1
	goto c
a2:
	C = 1
	goto c
aJ:
	switch W {
	case 0:
		Z = V
		goto f
	default:
	case 7:
		goto aO
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5000(m, B, 16829921)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		bT = V
		bU = aL
		bV = W
		bW = 0
		goto j
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bM = *(*int32)(unsafe.Add(a, uint32(B+16)))
	bN = bM & -2
	aM = bN
	X = bM
	aN = bN
	goto aQ
aR:
	Y = aM
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 19360848 {
		bP = Y
		goto aW
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Y+52)))
	if aO != 0 {
		Y = aO
		goto a3
	}
	aP = aO
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4999(m, aN, 19360848)
	a = m.M
	b = m.StepsLeft
	bO = 1
	ds = m.G1
	if ds == bO {
		bT = aP
		bU = X
		bV = aN
		bW = bO
		goto j
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bQ = B + 20
	aQ = 1
	if X&aQ == 0 {
		goto a4
	}
	aR = bQ
a5:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aR+8))))
	dw = base.B2i32(bR&128 == 0)
	if bR&128 == 0 {
		aJ = aR
		bH = aQ
		bI = X
		bJ = dw
		goto aG
	}
	bS = aQ
	goto aY
a4:
	dv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aR = dv
	goto a5
aZ:
	C = Z
	goto c
t:
	if ab != 0 {
		cu = c
		ba = p
		bb = ab
		bc = S
		bv = r
		goto Q
	}
	ac = d + 44
	D = d + 40
	goto u
v:
	m.StepsLeft = b - 1
	dK = Fn6516(m, c, ac, D)
	a = m.M
	b = m.StepsLeft
	bX = 1
	dL = m.G1
	if dL == bX {
		h = c
		i = e
		j = p
		k = ac
		l = D
		o = r
		n = bX
		goto a
	}
	ad = dK
	goto w
x:
	dN = base.B2i32(ad == 0)
	if ad == 0 {
		cv = c
		bd = p
		be = dN
		bf = D
		bw = r
		goto W
	}
	ae = d + 36
	af = d + 32
	goto y
z:
	m.StepsLeft = b - 1
	dP = Fn6516(m, c, ae, af)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		h = c
		i = e
		j = p
		k = ae
		l = af
		o = r
		n = 2
		goto a
	}
	bY = dP
	goto A
B:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+32))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = E + 8
	if uint32(bZ) < uint32(E) {
		bg = c
		ax = p
		O = E
		P = ag
		aD = r
		goto h
	}
	if uint32(ag) < uint32(bZ) {
		bg = c
		ax = p
		O = E
		P = ag
		aD = r
		goto h
	}
	F = E
	q = ag
	goto C
D:
	b0 = 0
	dT = m.G1
	if dT == 2 {
		goto a6
	}
	f = p
	b1 = b0
	w = float64(0)
a7:
	d0 = m.G1
	if d0 == 2 {
		goto a8
	}
	x = b0
a9:
	d7 = m.G1
	if d7 != 0 {
		goto ba
	}
	aT = base.B2i32(f == 0)
bb:
	d8 = m.G1
	if d8 == 0 {
		goto bc
	}
	aU = aT
bd:
	ea = m.G1
	b4 = 0
	if base.B2i32(ea == b4)|base.B2i32(x == b4) != 0 {
		goto be
	}
bf:
	ec = m.G1
	if ec == 0 {
		goto bg
	}
	b5 = aU
bh:
	ed = m.G1
	if ed == 0 {
		goto bi
	}
	y = b5
bj:
	ef = m.G1
	if ef == 0 {
		goto bk
	}
bl:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(x == 1) != 0 {
		goto bm
	}
	br = w
bn:
	ei = m.G1
	if ei == 0 {
		goto bo
	}
	bs = br
bp:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(x == 2) != 0 {
		goto bq
	}
	bt = bs
br:
	el = m.G1
	if el == 0 {
		goto bs
	}
	bu = bt
bt:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(x == 3) != 0 {
		goto bu
	}
bv:
	eo = m.G1
	if eo == 0 {
		goto bw
	}
	cy = bu
bx:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(x == 4) != 0 {
		goto by
	}
	b8 = f
bz:
	es = m.G1
	if es == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eC = m.G1
	if eC == 1 {
		h = c
		i = e
		j = p
		k = F
		l = q
		o = r
		n = 3
		goto a
	}
	s = z
	goto E
a6:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 16
	dX = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(aS)))
	gb = *(*float64)(unsafe.Add(a, uint32(aS)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	f = dY
	b1 = dZ
	w = gb
	goto a7
d:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = H
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = f
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = G
	*(*float64)(unsafe.Add(a, uint32(aV)+8)) = Q
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 16
	z = float64(0)
	goto b
a8:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	x = d6
	goto a9
ba:
	aT = b1
	goto bb
bc:
	if aT == 0 {
		goto bB
	}
bC:
	b2 = 0
	b3 = base.B2i32(f&1 == b2)
	if b3 == b2 {
		goto bD
	}
	aU = b3
	goto bd
bB:
	d9 = base.B2i32(f&3 == 0)
	if f&3 == 0 {
		b5 = d9
		goto bh
	}
	goto bC
bD:
	z = base.F64_convert_i32_s(f >> 1)
	goto b
be:
	m.StepsLeft = b - 1
	Fn5021(m, f, 16798889)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		G = aU
		Q = w
		H = 0
		goto d
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	y = ee&31 - 4
	goto bj
bk:
	switch y {
	case 0:
		goto bE
	case 1:
		bu = w
		goto bt
	default:
		cy = w
		goto bx
	case 6:
	case 11:
		bs = w
		goto bp
	}
	goto bl
bE:
	gc = *(*float64)(unsafe.Add(a, uint32(f+12)))
	z = gc
	goto b
bm:
	m.StepsLeft = b - 1
	gd = Fn4156(m, f)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	eh = m.G1
	if eh == b6 {
		G = y
		Q = w
		H = b6
		goto d
	}
	br = gd
	goto bn
bo:
	z = br
	goto b
bq:
	m.StepsLeft = b - 1
	ge = Fn7560(m, f)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		G = y
		Q = bs
		H = 2
		goto d
	}
	bt = ge
	goto br
bs:
	z = bt
	goto b
bu:
	m.StepsLeft = b - 1
	Fn5021(m, f, 16798889)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		G = y
		Q = bu
		H = 3
		goto d
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	b7 = 4
	m.StepsLeft = b - 1
	eq = Fn7537(m, f, b7, 16798889, 3505)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		G = y
		Q = cy
		H = b7
		goto d
	}
	b8 = eq
	goto bz
bA:
	gf = *(*float64)(unsafe.Add(a, uint32(b8+12)))
	z = gf
	goto b
F:
	ah = 0
	eE = m.G1
	if eE == 2 {
		goto bF
	}
	aW = c
	b9 = ah
	ca = ah
	cb = ah
bG:
	eN = m.G1
	if eN == 2 {
		goto bH
	}
	aX = ah
bI:
	eU = m.G1
	if eU == 0 {
		goto bJ
	}
	aY = b9
	aZ = cb
bK:
	eW = m.G1
	if aZ != 0 {
		goto bL
	}
	cc = 1
bM:
	if cc == 0 {
		an = aY
		goto g
	}
	a0 = aW
	cd = aY
	ce = ca
	cf = aZ
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = m.G1
	if eX == 0 {
		goto bO
	}
	J = a0
	aj = cd
	a2 = ce
	ak = cf
bP:
	eY = m.G1
	if eY == 0 {
		goto bQ
	}
bR:
	eZ = m.G1
	ch = 0
	if base.B2i32(eZ == ch)|base.B2i32(aX == ch) != 0 {
		goto bS
	}
bT:
	e1 = m.G1
	if e1 == 0 {
		goto bU
	}
bV:
	e2 = m.G1
	if e2 == 0 {
		goto bW
	}
	a3 = aj
	al = a2
	a4 = ak
bX:
	e3 = m.G1
	if e3 == 0 {
		goto bY
	}
	a6 = a3
bZ:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(aX == 1) != 0 {
		goto b0
	}
b1:
	e6 = m.G1
	if e6 == 0 {
		goto b2
	}
	cl = a6
b3:
	e7 = m.G1
	if e7 == 0 {
		goto b4
	}
	co = cl
b5:
	an = co
g:
	fa = m.G1
	if fa == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fk = m.G1
	if fk == 1 {
		h = c
		i = e
		j = p
		k = F
		l = q
		o = s
		n = 4
		goto a
	}
	ap = K
	goto G
bF:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 16
	eI = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	eK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aW = eJ
	b9 = eK
	ca = eM
	cb = eL
	goto bG
k:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = cs
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = J
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = cq
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 16
	K = 0
	goto e
bH:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	aX = eT
	goto bI
bJ:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aW+8))))
	aY = 1
	aZ = eV & 128
	goto bK
bL:
	cc = eW
	goto bM
bO:
	cg = 0
	I = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	if I == 2 {
		an = cg
		goto g
	}
	if I == 0 {
		goto b7
	}
	if I&3 != 0 {
		goto b8
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a1&2048 != 0 {
		goto b9
	}
	J = I
	aj = cg
	a2 = a1
	ak = a1&31 - 5
	goto bP
b7:
	K = 1
	goto e
b8:
	K = 1
	goto e
b9:
	K = 1
	goto e
bQ:
	switch ak {
	case 0:
		an = aj
		goto g
	default:
	case 7:
		goto bV
	}
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn5000(m, J, 16829921)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		cp = aj
		cq = a2
		cr = ak
		cs = 0
		goto k
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	ci = *(*int32)(unsafe.Add(a, uint32(J+16)))
	cj = ci & -2
	a3 = cj
	al = ci
	a4 = cj
	goto bX
bY:
	am = a3
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am == 19360848 {
		cl = am
		goto b3
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(am+52)))
	if a5 != 0 {
		am = a5
		goto ca
	}
	a6 = a5
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn4999(m, a4, 19360848)
	a = m.M
	b = m.StepsLeft
	ck = 1
	e5 = m.G1
	if e5 == ck {
		cp = a6
		cq = al
		cr = a4
		cs = ck
		goto k
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	cm = J + 20
	a7 = 1
	if al&a7 == 0 {
		goto cb
	}
	a8 = cm
cc:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a8+8))))
	e9 = base.B2i32(cn&128 == 0)
	if cn&128 == 0 {
		a0 = a8
		cd = a7
		ce = al
		cf = e9
		goto bN
	}
	co = a7
	goto b5
cb:
	e8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	a8 = e8
	goto cc
b6:
	K = an
	goto e
H:
	if ap != 0 {
		cw = c
		bh = ap
		bi = F
		bj = q
		bx = s
		goto ah
	}
	aq = d + 44
	L = d + 40
	goto I
J:
	m.StepsLeft = b - 1
	fn = Fn6516(m, c, aq, L)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		h = c
		i = e
		j = aq
		k = L
		l = q
		o = s
		n = 5
		goto a
	}
	ar = fn
	goto K
L:
	fq = base.B2i32(ar == 0)
	if ar == 0 {
		cx = c
		bk = fq
		bl = L
		bm = q
		by = s
		goto an
	}
	as = d + 36
	at = d + 32
	goto M
N:
	m.StepsLeft = b - 1
	fs = Fn6516(m, c, as, at)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		h = c
		i = e
		j = as
		k = at
		l = q
		o = s
		n = 6
		goto a
	}
	ct = fs
	goto O
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	au = N + 8
	if uint32(au) < uint32(N) {
		aB = N
		aC = a9
		bn = au
		bo = q
		bz = s
		goto i
	}
	if uint32(a9) < uint32(au) {
		aB = N
		aC = a9
		bn = au
		bo = q
		bz = s
		goto i
	}
	t = base.I64_reinterpret_f64(s)
	cz = 56
	fv = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cA = 40
	cB = 65280
	cC = 8
	cD = 4278190080
	cE = 24
	cF = 16711680
	*(*int64)(unsafe.Add(a, uint32(fv+N))) = int64(uint64(t)>>(uint(cA)%64))&cB | int64(uint64(t)>>(uint(cz)%64)) | (int64(uint64(t)>>(uint(cC)%64))&cD | int64(uint64(t)>>(uint(cE)%64))&cF) | (t&cF<<(uint(cE)%64) | t&cD<<(uint(cC)%64) | (t<<(uint(cz)%64) | t&cB<<(uint(cA)%64)))
	fw = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fw + 8
	m.G0 = d + 48
	m.StepsLeft = b
	return
R:
	fy = *(*int32)(unsafe.Add(a, _consts[85]))
	av = fy
	goto S
T:
	m.StepsLeft = b - 1
	Fn4959(m, av, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		h = av
		i = e
		j = ba
		k = bb
		l = bc
		o = bv
		n = 7
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	fD = *(*int32)(unsafe.Add(a, _consts[86]))
	aw = fD
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4959(m, aw, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		h = aw
		i = e
		j = bd
		k = be
		l = bf
		o = bw
		n = 8
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	fI = *(*int32)(unsafe.Add(a, _consts[31]))
	ay = fI
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4959(m, ay, 16968778, d)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		h = ay
		i = e
		j = ax
		k = O
		l = P
		o = aD
		n = 9
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fN = *(*int32)(unsafe.Add(a, _consts[85]))
	az = fN
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4959(m, az, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		h = az
		i = e
		j = bh
		k = bi
		l = bj
		o = bx
		n = 10
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	fS = *(*int32)(unsafe.Add(a, _consts[86]))
	aA = fS
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4959(m, aA, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		h = aA
		i = e
		j = bk
		k = bl
		l = bm
		o = by
		n = 11
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aC
	fX = *(*int32)(unsafe.Add(a, _consts[31]))
	bp = fX
	bq = d + 16
	goto au
av:
	m.StepsLeft = b - 1
	Fn4959(m, bp, 16968778, bq)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		h = bp
		i = bq
		j = aC
		k = bn
		l = bo
		o = bz
		n = 12
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aN, aO, aP, aQ, aR, f, aS, aT, aU, aV, aW, aX, aY, aZ, g int32
	var o, X, p, h, aq, ar, as, a0, a1, a2, a3, a4, a5, a6, j, a7 int32
	var a8, H, k, c, I, Y, e, at, a9, Z, J, ba, au, z, aa, q int32
	var ab, av, ac, ad, bb, aw, ae, af, K, bc, L, ax, bd, ag, N, be int32
	var ay, O, ah, P, Q, bf, R, ai, az, bg, aA, aB, A, B, C, bh int32
	var l, aC, aj, r, d, bi, ak, bj, bk, al, bl, D, bm, aD, bn, bo int32
	var am, bp, S, bq, an, br, bs, ao, bt, T, bu, aE, bv, bw, E, bx int32
	var aF, aG, s, U, by, aH, bz, bA, t, bB, ap, aI, V, n, bC, aJ int32
	var bD, bE, F, bF, aK, bG, aL, bH, bI, W, bJ, aM, bK, u, v, w int32
	var x, y, bL, bM, bN, bO, bP, bQ, i, bR, bS, bT int32
	_ = bf
	G = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	g = l0
	o = l1
	X = l2
	p = l3
	h = l4
	aq = G
	ar = G
	as = G
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	j = G
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	l = X
	aC = l5
	aj = aq
	r = ar
	d = as
k:
	bi = m.G1
	if bi == 0 {
		goto l
	}
	D = aj
m:
	bm = m.G1
	aD = 0
	if base.B2i32(bm == aD)|base.B2i32(j == aD) != 0 {
		goto n
	}
	am = o
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	S = am
q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	ao = S
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	T = ao
u:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	E = D
w:
	bx = m.G1
	if bx == 0 {
		goto x
	}
	s = T
	U = E
d:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
	t = r
z:
	bB = m.G1
	if bB == 0 {
		goto A
	}
	V = h
	n = U
B:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(j == 4) != 0 {
		goto C
	}
	F = t
D:
	bF = m.G1
	if bF == 0 {
		goto E
	}
F:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 5) != 0 {
		goto G
	}
	W = l
H:
	bJ = m.G1
	if bJ == 0 {
		goto I
	}
e:
	bK = m.G1
	if bK == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g = aS
	o = aT
	X = aU
	p = aV
	h = aW
	aq = aX
	ar = aY
	as = aZ
	goto g
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = y
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = d
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 32
	m.StepsLeft = b
	return
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	j = a6
	goto i
j:
	a8 = m.G0
	H = a8 - 48
	m.G0 = H
	k = *(*int32)(unsafe.Add(a, uint32(l5 - -64)))
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	I = *(*int32)(unsafe.Add(a, uint32(l5+60)))
	Y = *(*int32)(unsafe.Add(a, uint32(I+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l5+112)))
	at = Y + e<<2
	a9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(a9) <= uint32(c) {
		goto L
	}
	aw = e - 8
	if uint32(e) < uint32(aw) {
		goto M
	}
	ae = aw
N:
	af = at - 4
	K = e
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = base.B2i32(uint32(K) <= uint32(ae))
	if uint32(K) <= uint32(ae) {
		ag = bc
		goto c
	}
	L = K - 1
	ax = *(*int32)(unsafe.Add(a, uint32(af)))
	bd = base.B2i32(uint32(c) < uint32(ax))
	if uint32(c) < uint32(ax) {
		af = af - 4
		K = L
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l5+112))) = L
	A = L + k
	B = L
	C = bd
b:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	l = A
	aC = base.B2i32(bh&16 == 0)
	aj = B
	r = C
	d = H
	goto k
c:
	N = H + 40
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	ay = *(*int32)(unsafe.Add(a, uint32(I+8)))
	O = 0
	ah = be - 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(uint32(ah-O)>>1) + O
	Q = *(*int32)(unsafe.Add(a, uint32(ay+P<<2)))
	if c == Q {
		goto Q
	}
	bf = base.B2i32(uint32(Q) < uint32(c))
	if uint32(Q) < uint32(c) {
		goto R
	}
	R = O
S:
	if uint32(Q) < uint32(c) {
		goto T
	}
	ai = P - 1
U:
	if uint32(R) <= uint32(ai) {
		O = R
		ah = ai
		goto P
	}
	az = R - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = az + k
	bg = *(*int32)(unsafe.Add(a, uint32(ay+az<<2)))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = c - bg
V:
	aA = *(*int32)(unsafe.Add(a, uint32(H)+40))
	aB = aA - k
	*(*int32)(unsafe.Add(a, uint32(l5+112))) = aB
	A = aA
	B = aB
	C = ag
	goto b
L:
	Z = e + 1
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(Z) < uint32(J) {
		goto W
	}
X:
	A = e + k
	B = e
	C = J
	goto b
Y:
	au = e + 9
	if uint32(au) < uint32(J) {
		goto Z
	}
	z = J
aa:
	if uint32(z) <= uint32(Z) {
		ag = z
		goto c
	}
	aa = Y + e<<2 + 4
	q = e
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(c) < uint32(ab) {
		goto ac
	}
	av = base.B2i32(ab != c)
	if av == 0 {
		goto ad
	}
	ad = q + 1
	bb = base.B2i32(z-1 != ad)
	if z-1 != ad {
		aa = aa + 4
		q = ad
		goto ab
	}
	ag = bb
	goto c
W:
	ba = *(*int32)(unsafe.Add(a, uint32(Y+Z<<2)))
	if uint32(ba) <= uint32(c) {
		goto Y
	}
	goto X
Z:
	z = au
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(l5+112))) = q
	A = q + k
	B = q
	C = ab
	goto b
ad:
	ac = q + 1
	*(*int32)(unsafe.Add(a, uint32(l5+112))) = ac
	A = ac + k
	B = ac
	C = av
	goto b
M:
	ae = 0
	goto N
Q:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = k + P
	goto V
R:
	R = P + 1
	goto S
T:
	ai = ah
	goto U
l:
	if aC != 0 {
		s = o
		U = aj
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(ak+100)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if bk&1 == 0 {
		s = o
		U = ak
		goto d
	}
	al = ak + 84
	bl = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bl + 1
	D = al
	goto m
n:
	m.StepsLeft = b - 1
	bn = Fn9850(m, o)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		u = o
		v = h
		w = D
		x = r
		y = 0
		goto a
	}
	am = bn
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = am
	S = d + 40
	goto q
r:
	an = 1
	m.StepsLeft = b - 1
	br = Fn5112(m, 0, S, an)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == an {
		u = S
		v = h
		w = D
		x = r
		y = an
		goto a
	}
	ao = br
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ao
	T = d + 32
	goto u
v:
	aE = 1
	m.StepsLeft = b - 1
	bv = Fn6655(m, g, l, p, 11, aE, T)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == aE {
		u = T
		v = h
		w = D
		x = r
		y = 2
		goto a
	}
	E = bv
	goto w
x:
	aF = h + 12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = aG
	*(*int32)(unsafe.Add(a, uint32(aF))) = E
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = E
	goto e
y:
	aH = 0
	m.StepsLeft = b - 1
	bz = Fn6652(m, g, l, p, 14, aH, aH)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		u = s
		v = h
		w = U
		x = r
		y = 3
		goto a
	}
	t = bz
	goto z
A:
	ap = h + 12
	aI = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(t+8))) = aI
	*(*int32)(unsafe.Add(a, uint32(ap))) = t
	*(*int32)(unsafe.Add(a, uint32(aI+4))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6
	V = d + 16
	n = ap
	goto B
C:
	aJ = 1
	m.StepsLeft = b - 1
	bD = Fn6655(m, g, l, p, 7, aJ, V)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == aJ {
		u = s
		v = V
		w = n
		x = t
		y = 4
		goto a
	}
	F = bD
	goto D
E:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = aK
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	*(*int32)(unsafe.Add(a, uint32(aK+4))) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	goto F
G:
	aL = 1
	m.StepsLeft = b - 1
	bH = Fn6655(m, g, l, p, 37, aL, d)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == aL {
		u = s
		v = V
		w = n
		x = F
		y = 5
		goto a
	}
	W = bH
	goto H
I:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(W+8))) = aM
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = W
	goto e
J:
	m.G0 = d + 48
	goto K
}
func Fn6845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a2, a3, a4, a5, a6, f, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, e, i, l, H, I, J, ar, as, z, K, bh, bi, bj, bk, bl int32
	var bm, bn, j, bo, bp, at, bq, A, c, br, au, bs, av, L, bt, bu int32
	var bv, bw, bx, ab, by, bz, bA, B, aw, ax, bB, bC, bD, bE, bF, bG int32
	var bH, ac, bI, bJ, ay, az, aA, ad, C, bK, bL, aB, bM, bN, bO, N int32
	var bP, bQ, aC, bR, aD, bS, aE, aF, bT, bU, bV, bW, bX, bY, ae, bZ int32
	var b0, b1, aG, b2, O, b3, aH, b4, b5, P, af, Q, b6, ag, b7, b8 int32
	var D, b9, aI, aJ, d, E, F, aK, ca, cb, cc, cd, ah, ai, R, k int32
	var ce, cf, cg, g, ch, ci, aL, aM, aN, cj, ck, aO, cl, S, y, cm int32
	var cn, co, cp, aj, cq, cr, aP, cs, ct, T, U, V, cu, aQ, cv, cw int32
	var n, cx, aR, aS, ak, cy, aT, cz, cA, W, X, al, cB, aU, cC, cD int32
	var o, cE, Y, aV, Z, cF, cG, aa, am, an, cH, aW, cI, cJ, G, cK int32
	var aX, aY, aZ, ao, a0, ap, cL, aq, cM, p, q, r, s, t, u, v int32
	var w, cN, cO, cP, cQ, cR, cS, h, cT, cU, cV int32
	var a1 int64
	x = 0
	a2 = m.G1
	if a2 == 2 {
		goto e
	}
	e = l0
	i = l1
	l = l2
	H = l3
	I = l4
	J = x
	ar = x
	as = x
	z = x
	K = x
f:
	bh = m.G1
	if bh == 2 {
		goto g
	}
	j = x
h:
	bo = m.G1
	if bo == 0 {
		goto i
	}
	A = ar
	c = as
j:
	br = m.G1
	if A != 0 {
		goto k
	}
	au = 1
l:
	if au != 0 {
		goto m
	}
	d = l
	E = H
	F = I
	aK = J
n:
	ca = m.G1
	if ca == 0 {
		goto o
	}
	ai = aK
	R = A
	k = K
p:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 2) != 0 {
		goto q
	}
	g = ai
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	S = R
	y = z
t:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 3) != 0 {
		goto u
	}
v:
	co = m.G1
	if co == 0 {
		goto w
	}
	aj = E
x:
	cq = m.G1
	if cq == 0 {
		goto y
	}
	T = aj
	U = F
	V = S
z:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(j == 4) != 0 {
		goto A
	}
	n = g
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	W = T
	X = U
	al = V
D:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 5) != 0 {
		goto E
	}
	o = n
F:
	cE = m.G1
	if cE == 0 {
		goto G
	}
	aa = d
	am = W
	an = X
H:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 6) != 0 {
		goto I
	}
	G = e
J:
	cK = m.G1
	if cK == 0 {
		goto K
	}
	a0 = aa
L:
	ap = a0
M:
	cL = m.G1
	if cL == 0 {
		goto N
	}
b:
	cM = m.G1
	if cM == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
e:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 40
	a6 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+28))
	be = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = a7
	i = bg
	l = a8
	H = a9
	I = ba
	J = bb
	ar = bc
	as = bd
	z = be
	K = bf
	goto f
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = w
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = v
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 40
	m.StepsLeft = b
	return
g:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	j = bn
	goto h
i:
	bp = m.G0
	at = bp - 16
	m.G0 = at
	bq = *(*int32)(unsafe.Add(a, uint32(l+24)))
	A = bq
	c = at
	goto j
k:
	au = br
	goto l
m:
	bs = m.G1
	av = 0
	if base.B2i32(bs == av)|base.B2i32(j == av) != 0 {
		goto Q
	}
	O = J
R:
	b3 = m.G1
	if b3 == 0 {
		goto S
	}
	P = l
	af = H
	Q = I
T:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(j == 1) != 0 {
		goto U
	}
	D = P
V:
	b9 = m.G1
	if b9 == 0 {
		goto W
	}
	d = D
	E = af
	F = Q
	aK = O
	goto n
Q:
	L = 0
	bt = m.G1
	if bt == 2 {
		goto X
	}
	B = 1
	aw = L
	ax = L
Y:
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	ac = L
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	aA = L
	ad = aw
	C = ax
ac:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
ae:
	bL = m.G1
	aB = 0
	if base.B2i32(bL == aB)|base.B2i32(ac == aB) != 0 {
		goto af
	}
ag:
	bN = m.G1
	if bN == 0 {
		goto ah
	}
ai:
	bO = m.G1
	if bO == 0 {
		goto aj
	}
	N = B
ak:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(ac == 1) != 0 {
		goto al
	}
	aD = N
am:
	bS = m.G1
	if bS == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b2 = m.G1
	if b2 == 1 {
		p = l
		q = H
		r = I
		s = J
		t = A
		u = z
		v = K
		w = 0
		goto a
	}
	O = aG
	goto R
X:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 12
	bx = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	bz = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	B = by
	aw = bA
	ax = bz
	goto Y
d:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aF
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ad
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	aG = 0
	goto c
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ac = bH
	goto aa
ab:
	bJ = m.G0
	ay = bJ - 16
	m.G0 = ay
	az = B - 1
	aA = base.B2i32(uint32(az) < 14)
	ad = az
	C = ay
	goto ac
ad:
	if aA != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4989(m, 16906370, C)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aE = B
		aF = 0
		goto d
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	N = ad*18 + 19366800
	goto ak
al:
	m.StepsLeft = b - 1
	bQ = Fn9404(m, N)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bR = m.G1
	if bR == aC {
		aE = N
		aF = aC
		goto d
	}
	aD = bQ
	goto am
an:
	m.G0 = C + 16
	aG = aD
	goto c
S:
	aH = l + 20
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	P = b5 >> 15
	af = aH
	Q = b4
	goto T
U:
	ag = 1
	m.StepsLeft = b - 1
	b7 = Fn6655(m, e, P, Q, 7, ag, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == ag {
		p = P
		q = af
		r = Q
		s = O
		t = A
		u = z
		v = K
		w = ag
		goto a
	}
	D = b7
	goto V
W:
	aI = i + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aI))) = D
	*(*int32)(unsafe.Add(a, uint32(aJ+4))) = D
	goto b
o:
	cb = *(*int32)(unsafe.Add(a, uint32(i+12)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cc&16 != 0 {
		goto ao
	}
	ah = 0
ap:
	ai = ah
	R = ah + 44
	k = cb
	goto p
ao:
	cd = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ah = cd
	goto ap
q:
	m.StepsLeft = b - 1
	cf = Fn6656(m, R, 36)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		p = d
		q = E
		r = F
		s = ai
		t = R
		u = z
		v = k
		w = 2
		goto a
	}
	g = cf
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	ci = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aL = ci + 68
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM + 1
	aN = g + 32
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	ck = cj & 192
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(ck)
	aO = 24
	a1 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(g+aO))) = a1
	*(*int64)(unsafe.Add(a, uint32(g+16))) = a1
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(d+aO)))
	S = cl
	y = c + 4
	goto t
u:
	m.StepsLeft = b - 1
	Fn6863(m, e, i, S, y, E, F)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		p = d
		q = E
		r = F
		s = g
		t = S
		u = y
		v = k
		w = 3
		goto a
	}
	goto v
w:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = cp
	goto x
y:
	if aj != 0 {
		aP = d + 20
		cs = *(*int32)(unsafe.Add(a, uint32(aP)))
		ct = *(*int32)(unsafe.Add(a, uint32(d)))
		T = ct >> 15
		U = aP
		V = cs
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i+12)))
	ap = cr
	goto M
A:
	aQ = 0
	m.StepsLeft = b - 1
	cv = Fn6652(m, e, T, V, 14, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		p = d
		q = T
		r = U
		s = g
		t = V
		u = y
		v = k
		w = 4
		goto a
	}
	n = cv
	goto B
C:
	aR = 4
	aS = n + aR
	ak = k + aR
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cy
	*(*int32)(unsafe.Add(a, uint32(ak))) = n
	*(*int32)(unsafe.Add(a, uint32(n+8))) = k
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT != 0 {
		goto aq
	}
ar:
	cz = *(*int32)(unsafe.Add(a, uint32(U)))
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	W = cA >> 15
	X = cz
	al = ak
	goto D
aq:
	*(*int32)(unsafe.Add(a, uint32(aT+8))) = n
	goto ar
E:
	aU = 0
	m.StepsLeft = b - 1
	cC = Fn6652(m, e, W, X, 57, aU, aU)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		p = d
		q = W
		r = X
		s = n
		t = al
		u = y
		v = k
		w = 5
		goto a
	}
	o = cC
	goto F
G:
	Y = i + 12
	aV = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = aV
	*(*int32)(unsafe.Add(a, uint32(Y))) = o
	*(*int32)(unsafe.Add(a, uint32(aV+4))) = o
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z != 0 {
		goto as
	}
at:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	cG = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aa = cG
	am = cF >> 15
	an = Y
	goto H
as:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = Z
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = o
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	goto at
I:
	aW = 0
	m.StepsLeft = b - 1
	cI = Fn6652(m, e, am, aa, 9, aW, aW)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		p = aa
		q = am
		r = an
		s = o
		t = al
		u = y
		v = k
		w = 6
		goto a
	}
	G = cI
	goto J
K:
	aX = 8
	aY = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(G+aX))) = aY
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(aY+aZ))) = G
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ao+aX))) = G
	*(*int32)(unsafe.Add(a, uint32(G+aZ))) = ao
	a0 = ao
	goto L
N:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = ap
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = aq
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aq
	goto b
O:
	m.G0 = c + 16
	goto P
}
func Fn7008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bP, bQ, bR, bS, bT, c, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, L, an, ao, ap, aq, r, ar, as int32
	var s, n, at, aX, au, aY, av, aw, R, cb, cc, cd, ce, cf, cg, ch int32
	var o, ci, cj, ax, S, i, ck, aZ, T, cl, cm, cn, co, cp, U, cq int32
	var cr, cs, ct, g, a0, F, a1, cu, cv, cw, cx, cy, cz, cA, ay, cB int32
	var G, D, cC, cD, a2, a3, az, N, O, cE, V, aA, aB, cF, a4, cG int32
	var cH, a5, cI, a6, aC, cJ, a7, a8, aD, W, aE, aF, cK, P, X, Y int32
	var Z, cL, a9, cM, cN, ba, bb, bc, bd, be, cO, cP, cQ, cR, cS, cT int32
	var aa, cU, cV, cW, bf, cX, f, cY, aG, bg, aH, bh, bi, cZ, bj, aI int32
	var ab, e, aJ, j, c0, bk, c1, c2, c3, c4, c5, aK, c6, c7, c8, aL int32
	var aM, aN, c9, da, db, dc, dd, de, df, bl, dg, ac, dh, bm, di, dj int32
	var bn, dk, dl, dm, dn, do, dp, dq, aO, dr, ds, dt, bo, bp, du, h int32
	var dv, bq, br, ad, p, dw, bs, dx, dy, E, dz, aP, dA, aQ, dB, bt int32
	var dC, bu, ae, af, dD, dE, bv, bw, bx, dF, ag, dG, aR, aS, ah, ai int32
	var aj, ak, dH, dI, dJ, aT, dK, by, Q, aU, aV, dL, bz, bA, bB, bC int32
	var al, aW, dM, bD, dN, dO, am, bE, bF, dP, bG, bH, bI, H, k, l int32
	var I, dQ, bJ, dR, bK, bL, dS, bM, J, K, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, bN, d7, t, u, v, w, x, y int32
	var z, A, B, C, d8, d9, ea, eb, ec, ed, d, ee, ef, eg int32
	var bO, eh int64
	_ = dZ
	q = 0
	bP = m.G1
	if bP == 2 {
		goto i
	}
	L = l0
	an = l1
	ao = l2
	ap = l3
	aq = l4
	r = l5
	ar = l6
	as = l7
	s = l8
	n = l9
	at = q
	aX = q
	au = q
	aY = q
	av = q
	aw = q
	R = q
j:
	cb = m.G1
	if cb == 2 {
		goto k
	}
	o = q
l:
	ci = m.G1
	if ci == 0 {
		goto m
	}
	S = aX
	i = aY
n:
	ck = m.G1
	aZ = 0
	if base.B2i32(ck == aZ)|base.B2i32(o == aZ) != 0 {
		goto o
	}
	f = av
p:
	cY = m.G1
	if cY == 0 {
		goto q
	}
	aI = L
	ab = at
	e = S
	aJ = au
	j = aw
r:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	h = aI
t:
	dv = m.G1
	if dv == 0 {
		goto u
	}
	ad = aJ
	p = R
v:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(o == 2) != 0 {
		goto w
	}
	E = ab
x:
	dz = m.G1
	if dz == 0 {
		goto y
	}
	ae = E
	af = ad
z:
	dD = m.G1
	if dD == 0 {
		goto A
	}
	ah = s
	ai = n
	aj = ae
	ak = af
B:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(o == 3) != 0 {
		goto C
	}
	aT = ai
D:
	dK = m.G1
	if dK == 0 {
		H = ah
		k = aT
		l = aj
		I = ak
		goto b
	}
	by = ah
	Q = aT
	aU = aj
	aV = ak
E:
	dL = m.G1
	if dL == 0 {
		goto F
	}
	bA = by
G:
	bB = bA
	bC = Q
	al = aU
	aW = aV
H:
	dM = m.G1
	if dM == 0 {
		goto I
	}
	bG = bB
	bH = bC
	bI = aW
J:
	H = bG
	k = bH
	l = al
	I = bI
b:
	dQ = m.G1
	if dQ == 0 {
		goto K
	}
	J = H
	K = I
L:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
N:
	dV = m.G1
	if dV == 0 {
		goto O
	}
P:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(o == 5) != 0 {
		goto Q
	}
R:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(o == 6) != 0 {
		goto S
	}
T:
	d3 = m.G1
	if d3 == 0 {
		goto U
	}
V:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(o == 7) != 0 {
		goto W
	}
	bN = e
X:
	d7 = m.G1
	if d7 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 68
	bT = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = bU
	an = ca
	ao = bV
	ap = bW
	aq = bX
	r = bY
	ar = bZ
	as = b0
	s = b1
	n = b2
	at = b3
	aX = b4
	au = b5
	aY = b6
	av = b7
	aw = b8
	R = b9
	goto j
a:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = C
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = B
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 68
	m.StepsLeft = b
	return 0
k:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	o = ch
	goto l
m:
	cj = m.G0
	ax = cj - 32
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+28)) = L
	S = 0
	i = ax
	goto n
o:
	T = 0
	cl = m.G1
	if cl == 2 {
		goto Z
	}
	g = L
	a0 = T
	F = T
	a1 = T
aa:
	cu = m.G1
	if cu == 2 {
		goto ab
	}
	ay = T
ac:
	cB = m.G1
	if cB == 0 {
		goto ad
	}
	G = a0
	D = a1
ae:
	cC = m.G1
	if cC == 0 {
		goto af
	}
	az = G
	N = F
	O = D
ag:
	cE = m.G1
	if cE == 0 {
		goto ah
	}
	aB = az
ai:
	cF = m.G1
	a4 = 0
	if base.B2i32(cF == a4)|base.B2i32(ay == a4) != 0 {
		goto aj
	}
ak:
	cH = m.G1
	if cH == 0 {
		goto al
	}
	a5 = aB
am:
	cI = m.G1
	if cI == 0 {
		goto an
	}
	a7 = g
	a8 = a5
ao:
	aD = a7
	W = a8
	aE = N
	aF = O
d:
	cK = m.G1
	if cK == 0 {
		goto ap
	}
	P = aD
	X = W
	Y = aE
	Z = aF
c:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ay == 1) != 0 {
		goto aq
	}
ar:
	cN = m.G1
	if cN == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cX = m.G1
	if cX == 1 {
		t = L
		u = s
		v = n
		w = at
		x = S
		y = au
		z = av
		A = aw
		B = R
		C = 0
		goto a
	}
	f = bf
	goto p
Z:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	cr = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(U)+12))
	g = cq
	a0 = cr
	F = ct
	a1 = cs
	goto aa
f:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = be
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bc
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	bf = 0
	goto e
ab:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	ay = cA
	goto ac
ad:
	G = 0
	D = base.B2i32(g == 2)
	goto ae
af:
	if D != 0 {
		aD = g
		W = G
		aE = F
		aF = D
		goto d
	}
	if g == 0 {
		P = g
		X = G
		Y = F
		Z = D
		goto c
	}
	if g&3 != 0 {
		P = g
		X = G
		Y = F
		Z = D
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if cD&31 != 12 {
		P = g
		X = G
		Y = F
		Z = D
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	a3 = a2 & -2
	az = a3
	N = a2
	O = a3
	goto ag
ah:
	V = az
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 19472284 {
		a5 = V
		goto am
	}
	aA = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if aA != 0 {
		V = aA
		goto at
	}
	aB = aA
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4999(m, O, 19472284)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		ba = g
		bb = aB
		bc = N
		bd = O
		be = 0
		goto f
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	a6 = g + 20
	aC = N & 1
	if aC != 0 {
		aD = aC
		W = a6
		aE = N
		aF = O
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = aC
	a8 = cJ
	goto ao
ap:
	bf = W
	goto e
aq:
	m.StepsLeft = b - 1
	Fn5000(m, P, 16916935)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cM = m.G1
	if cM == a9 {
		ba = P
		bb = X
		bc = Y
		bd = Z
		be = a9
		goto f
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aG = 0
	bg = base.B2i32(f == aG)
	aH = f + 8
	bh = base.B2i32(aH == aG)
	bi = bg | bh
	if bi == aG {
		goto au
	}
	bj = S
av:
	aI = aH
	ab = bh
	e = bj
	aJ = bg
	j = bi
	goto r
au:
	cZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	bj = cZ
	goto av
s:
	bk = 0
	c1 = m.G1
	if c1 == 2 {
		goto aw
	}
	aL = 7
	aM = bk
	aN = 16
ax:
	c9 = m.G1
	if c9 == 2 {
		goto ay
	}
	bl = bk
az:
	dg = m.G1
	if dg == 0 {
		goto aA
	}
	ac = aL
aB:
	dh = m.G1
	bm = 0
	if base.B2i32(dh == bm)|base.B2i32(bl == bm) != 0 {
		goto aC
	}
	bn = ac
aD:
	dk = m.G1
	if dk == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bp = 1
	du = m.G1
	if du == bp {
		t = aI
		u = s
		v = n
		w = ab
		x = e
		y = aJ
		z = f
		A = j
		B = R
		C = bp
		goto a
	}
	h = bo
	goto t
aw:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aL = c6
	aM = c7
	aN = c8
	goto ax
aF:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ac
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aN
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 12
	bo = 0
	goto g
ay:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bl = df
	goto az
aA:
	ac = aL<<12 | 256 | 26
	goto aB
aC:
	m.StepsLeft = b - 1
	di = Fn5522(m, aM, ac, aN)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aF
	}
	bn = di
	goto aD
aE:
	bo = bn
	goto g
u:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = 0
	bq = h + 4
	*(*int64)(unsafe.Add(a, uint32(bq))) = 0
	if r != 0 {
		goto aG
	}
	br = 104
aH:
	ad = br
	p = bq
	goto v
aG:
	br = 112
	goto aH
w:
	bs = 1
	m.StepsLeft = b - 1
	dx = Fn5534(m, bs, ad)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == bs {
		t = h
		u = s
		v = n
		w = ab
		x = e
		y = ad
		z = f
		A = j
		B = p
		C = 2
		goto a
	}
	E = dx
	goto x
y:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(E+17))) = aP
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(E+16))) = uint8(dA)
	*(*int32)(unsafe.Add(a, uint32(E+20))) = aP
	aQ = E + 86
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if r != 0 {
		goto aI
	}
	bt = aP
aJ:
	dC = dB&65503 | bt
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(dC)
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	if s != 0 {
		goto aK
	}
	bu = 20082592
aL:
	ae = bu
	af = aQ
	goto z
aI:
	bt = 32
	goto aJ
aK:
	bu = s
	goto aL
A:
	if j != 0 {
		by = s
		Q = n
		aU = ae
		aV = af
		goto E
	}
	bO = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bO
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(f+20))))
	bv = 30
	bw = dE << (uint(bv) % 32) >> (uint(bv) % 32)
	if 0 <= bw {
		goto aM
	}
	ag = af
aN:
	dG = base.B2i32(n != 2)
	if n != 2 {
		H = dG
		k = n
		l = i + 16
		I = ag
		goto b
	}
	aR = f + 12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == 0 {
		goto aO
	}
	ah = aR
	ai = aS
	aj = i + 16
	ak = ag
	goto B
aM:
	bx = bw << 6
	dF = bx | base.I32_wrap_i64(bO)&65343
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(dF)
	ag = bx
	goto aN
aO:
	bB = aR
	bC = aS
	al = i + 16
	aW = ag
	goto H
C:
	m.StepsLeft = b - 1
	dI = Fn9021(m, ai)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		t = h
		u = ah
		v = ai
		w = aj
		x = e
		y = ak
		z = f
		A = j
		B = p
		C = 3
		goto a
	}
	aT = dI
	goto D
F:
	bz = base.B2i32(Q != 2)
	if Q != 2 {
		H = bz
		k = Q
		l = aU
		I = aV
		goto b
	}
	bA = bz
	goto G
I:
	bD = 2
	dN = base.B2i32(r == 0)
	if r == 0 {
		H = dN
		k = bD
		l = al
		I = aW
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(r+4)))
	am = *(*int32)(unsafe.Add(a, uint32(dO+80)))
	bE = base.B2i32(am == 0)
	if am == 0 {
		H = am
		k = bD
		l = al
		I = bE
		goto b
	}
	bF = am + 4
	dP = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = bF
	bH = dP
	bI = bE
	goto J
K:
	if e != 0 {
		goto aP
	}
	bJ = 0
aQ:
	if e != 0 {
		goto aR
	}
	bM = -1
aS:
	J = bJ
	K = bM
	goto L
aP:
	bJ = e + 4
	goto aQ
aR:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dR&127 == 0 {
		goto aT
	}
aU:
	bL = e
aV:
	dS = *(*int32)(unsafe.Add(a, uint32(bL+20)))
	bM = dS
	goto aS
aT:
	bK = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if bK != 0 {
		bL = bK
		goto aV
	}
	goto aU
M:
	m.StepsLeft = b - 1
	Fn7009(m, h, an, ao, ap, aq, J, K, r, ar, as, k, l)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		t = h
		u = J
		v = k
		w = l
		x = e
		y = K
		z = f
		A = j
		B = p
		C = 4
		goto a
	}
	goto N
O:
	if j != 0 {
		goto h
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(f+20))))
	if dW&16 == 0 {
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(p)))
	eh = *(*int64)(unsafe.Add(a, uint32(f+24)))
	*(*int64)(unsafe.Add(a, uint32(dX+96))) = eh
h:
	goto P
Q:
	m.StepsLeft = b - 1
	dZ = Fn6659(m, h, e)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		t = h
		u = J
		v = k
		w = l
		x = e
		y = K
		z = f
		A = j
		B = p
		C = 5
		goto a
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn7010(m, h)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		t = h
		u = J
		v = k
		w = l
		x = e
		y = K
		z = f
		A = j
		B = p
		C = 6
		goto a
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = i + 28
	goto V
W:
	m.StepsLeft = b - 1
	d5 = Fn7011(m, h)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		t = h
		u = J
		v = k
		w = l
		x = e
		y = K
		z = f
		A = j
		B = p
		C = 7
		goto a
	}
	bN = d5
	goto X
Y:
	m.G0 = i + 32
	m.StepsLeft = b
	return bN
}
func Fn8213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, cn, co, cp, cq, cr, l, cs, ct, cu, cv, cw, cx, cy, n, d int32
	var f, o, aO, aP, aa, cz, cA, cB, cC, cD, cE, cF, g, cG, cH, aQ int32
	var as, c, cI, cJ, cK, aR, aS, aT, aU, aV, aW, aX, at, au, cL, aY int32
	var aZ, cM, cN, cO, cP, cQ, av, cR, a0, cS, cT, cU, cV, cW, cX, cY int32
	var a1, cZ, a2, c0, ab, c1, a3, a4, c2, c3, h, c4, a5, a6, a7, c5 int32
	var a8, c6, c7, c8, c9, da, db, dc, aw, dd, de, df, ax, dg, ay, dh int32
	var R, az, di, dj, a9, ac, ad, dk, ba, dl, dm, dn, do, dp, aA, dq int32
	var bb, dr, ds, dt, du, dv, dw, dx, bc, dy, bd, dz, ae, dA, be, bf int32
	var dB, dC, i, dD, bg, bh, bi, dE, bj, dF, dG, dH, dI, dJ, dK, dL int32
	var aB, dM, dN, dO, aC, bk, dP, bl, af, ag, dQ, p, dR, bm, dS, dT int32
	var D, dU, dV, bn, ah, dW, bo, dX, dY, E, dZ, J, d0, d1, ai, d2 int32
	var bp, bq, d3, br, d4, d5, d6, d7, d8, aD, d9, bs, ea, eb, ec, ed int32
	var ee, ef, eg, bt, eh, bu, ei, aj, ej, bv, bw, ek, el, j, em, bx int32
	var by, bz, en, bA, eo, ep, eq, er, es, et, eu, aE, ev, ew, ex, aF int32
	var ey, bB, bC, ak, ez, al, eA, bD, eB, eC, bE, K, S, am, eD, bF int32
	var eE, bG, eF, bH, eG, eH, eI, eJ, eK, aG, eL, bI, eM, eN, eO, eP int32
	var eQ, eR, eS, bJ, eT, bK, eU, an, eV, bL, bM, eW, eX, k, eY, bN int32
	var bO, bP, eZ, bQ, e0, e1, e2, e3, e4, e5, e6, aH, e7, e8, e9, aI int32
	var fa, bR, aJ, fb, fc, bS, fd, fe, bT, aK, ff, q, r, s, t, u int32
	var v, fg, fh, fi, fj, fk, fl, w, fm, fn, fo int32
	var fp, bU, L, T, bV, bW, N, aL, bX, aM, bY, fq, fr, fs, bZ, e int64
	var b0, b1, ft, b2, O, U, b3, P, b4, b5, ao, b6, b7, b8, b9, ca int64
	var cb, cc, ap, cd, fu, fv, fw, fx, aq, ar, fy, fz, F, ce, cf, x int64
	var y, V, fA, fB, G, cg, ch, z, W, X, Q, fC, fD, H, ci, cj int64
	var A, aN, ck, Y, fE, fF, I, cl, cm, B, C int64
	Z = 0
	cn = m.G1
	if cn == 2 {
		goto k
	}
	n = l0
	d = l1
	f = l2
	o = l3
	bU = 0
	aO = Z
	aP = Z
	aa = Z
l:
	cz = m.G1
	if cz == 2 {
		goto m
	}
	g = Z
n:
	cG = m.G1
	if cG == 0 {
		goto o
	}
	e = bU
	as = aO
	c = aP
p:
	cI = m.G1
	if cI == 0 {
		goto q
	}
	at = n
	ar = e
	au = as
r:
	cL = m.G1
	aY = 0
	if base.B2i32(cL == aY)|base.B2i32(g == aY) != 0 {
		goto s
	}
	ay = at
t:
	dh = m.G1
	if dh == 0 {
		aK = ay
		goto g
	}
	R = ay
	y = ar
	az = au
h:
	di = m.G1
	if di == 0 {
		goto u
	}
	ac = R
	V = y
	ad = az
i:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	bl = ad
w:
	af = ac
	W = V
	ag = bl
x:
	dQ = m.G1
	if dQ == 0 {
		goto y
	}
	p = aa
z:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	D = ag
B:
	dU = m.G1
	if dU == 0 {
		goto C
	}
	ah = af
D:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	E = ah
F:
	dZ = m.G1
	if dZ != 0 {
		goto G
	}
	J = base.B2i32(f == 0)
H:
	d0 = m.G1
	if d0 == 0 {
		goto I
	}
	ai = d
	Q = W
J:
	d2 = m.G1
	if d2|ai == 0 {
		goto K
	}
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	bB = J
M:
	bC = ai
	ak = bB
N:
	ez = m.G1
	if ez == 0 {
		goto O
	}
	al = bC
P:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
	bE = E
R:
	K = bE
	S = al
	am = ak
	aN = Q
j:
	eD = m.G1
	if eD != 0 {
		goto S
	}
	ck = *(*int64)(unsafe.Add(a, uint32(o)))
	Y = ck
	bF = base.B2i32(2147483647 < uint64(ck+1073741824))
T:
	eE = m.G1
	if bF|eE == 0 {
		goto U
	}
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
	bR = am
W:
	aJ = bR
X:
	fb = m.G1
	if fb == 0 {
		goto Y
	}
Z:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
	bT = K
ab:
	aK = bT
g:
	ff = m.G1
	if ff == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 36
	cr = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fp = *(*int64)(unsafe.Add(a, uint32(l)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(l)+32))
	cy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = cs
	d = cy
	f = ct
	o = cu
	bU = fp
	aO = cw
	aP = cv
	aa = cx
	goto l
a:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = v
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = u
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 36
	m.StepsLeft = b
	return 0
m:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	g = cF
	goto n
o:
	cH = m.G0
	aQ = cH - 80
	m.G0 = aQ
	if f == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	if L == 1 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(o)))
	if T == 1 {
		goto b
	}
	if L < T {
		goto ad
	}
	bV = T
ae:
	if T < L {
		goto af
	}
	bW = T
ag:
	aL = bV
	aM = bW
	N = aL
	bX = aM
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = base.I64_rem_s(bX, N)
	if bY != 0 {
		aL = bY
		aM = N
		N = aL
		bX = aM
		goto ah
	}
	if N == 1 {
		goto b
	}
	fq = base.I64_div_s(L, N)
	*(*int64)(unsafe.Add(a, uint32(d))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(o)))
	fs = base.I64_div_s(fr, N)
	*(*int64)(unsafe.Add(a, uint32(o))) = fs
b:
	bZ = *(*int64)(unsafe.Add(a, uint32(n)))
	e = bZ
	as = base.B2i32(bZ <= 0)
	c = aQ
	goto p
ad:
	bV = L
	goto ae
af:
	bW = L
	goto ag
q:
	if as == 0 {
		goto ai
	}
	cK = base.B2i32(e < -9223372036)
	if e < -9223372036 {
		ac = n
		V = e
		ad = cK
		goto i
	}
	ft = int64(*(*int32)(unsafe.Add(a, uint32(n+8))))
	b2 = ft
aj:
	O = e*1000000000 + b2
	aR = 0
	aS = base.B2i32(f == aR)
	if aS == aR {
		goto ak
	}
	ap = O
	aV = aS
al:
	if ap < 0 {
		goto am
	}
	fw = *(*int64)(unsafe.Add(a, uint32(o)))
	fx = base.I64_div_s(ap, fw)
	aq = fx
an:
	aW = base.B2i32(2147483647 < uint64(aq+1073741824))
	if aW == 0 {
		goto ao
	}
	at = aW
	ar = aq
	au = aV
	goto r
ai:
	b0 = int64(*(*int32)(unsafe.Add(a, uint32(n+8))))
	b1 = base.I64_div_s(b0^9223372036854775807, int64(1000000000))
	cJ = base.B2i32(e <= b1)
	if e <= b1 {
		b2 = b0
		goto aj
	}
	R = n
	y = e
	az = cJ
	goto h
ak:
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	b3 = 63
	aT = c - -64
	P = 32
	b4 = int64(uint64(O) >> (uint(P) % 64))
	b5 = int64(uint64(U) >> (uint(P) % 64))
	ao = 4294967295
	b6 = O & ao
	b7 = U & ao
	b8 = b6 * b7
	b9 = int64(uint64(b8)>>(uint(P)%64)) + b6*b5
	ca = b7*b4 + b9&ao
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = U*(O>>(uint(b3)%64)) + U>>(uint(b3)%64)*O + b4*b5 + int64(uint64(b9)>>(uint(P)%64)) + int64(uint64(ca)>>(uint(P)%64))
	*(*int64)(unsafe.Add(a, uint32(aT))) = b8&ao | ca<<(uint(P)%64)
	cb = *(*int64)(unsafe.Add(a, uint32(c)+72))
	cc = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aU = base.B2i32(cb != cc>>63)
	if cb != cc>>63 {
		R = n
		y = e
		az = aU
		goto h
	}
	ap = O * U
	aV = aU
	goto al
am:
	cd = -1
	fu = *(*int64)(unsafe.Add(a, uint32(o)))
	fv = base.I64_div_s(ap^cd, fu)
	aq = fv ^ cd
	goto an
ao:
	aX = 1
	aK = base.I32_wrap_i64(aq)<<(uint(aX)%32) | aX
	goto g
s:
	aZ = 0
	cM = m.G1
	if cM == 2 {
		goto ap
	}
	F = ar
	a0 = aZ
	ce = 0
aq:
	cS = m.G1
	if cS == 2 {
		goto ar
	}
	a1 = aZ
as:
	cZ = m.G1
	if cZ == 0 {
		goto at
	}
	ab = a0
	x = ce
au:
	c1 = m.G1
	a3 = 0
	if base.B2i32(c1 == a3)|base.B2i32(a1 == a3) != 0 {
		goto av
	}
	h = ab
aw:
	c4 = m.G1
	if c4 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dg = m.G1
	if dg == 1 {
		q = at
		r = d
		s = f
		C = ar
		t = au
		u = aa
		v = 0
		goto a
	}
	ay = ax
	goto t
ap:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cQ)))
	fy = *(*int64)(unsafe.Add(a, uint32(av)))
	fz = *(*int64)(unsafe.Add(a, uint32(av)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(av)+8))
	F = fy
	a0 = cR
	ce = fz
	goto aq
ay:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = F
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(aw)+12)) = x
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 20
	ax = 0
	goto c
ar:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	a1 = cY
	goto as
at:
	if !(uint64(F+1073741824) <= 2147483647) {
		cf = F >> 63
		c0 = *(*int32)(unsafe.Add(a, _consts[80]))
		ab = c0
		x = cf ^ F - cf
		goto au
	}
	a2 = 1
	ax = base.I32_wrap_i64(F)<<(uint(a2)%32) | a2
	goto c
av:
	a4 = 1
	m.StepsLeft = b - 1
	c2 = Fn4097(m, ab, 2, a4)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == a4 {
		goto ay
	}
	h = c2
	goto aw
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a5&16384 != 0 {
		goto az
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(c5))) = x
	if 4294967296 <= uint64(x) {
		goto aA
	}
	a8 = base.B2i32(base.I32_wrap_i64(x) != 0)
aB:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = a8
aC:
	if F < 0 {
		goto aD
	}
aE:
	ax = h
	goto c
az:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = x
	if base.I32_wrap_i64(x) != 0 {
		goto aF
	}
	a6 = 0
aG:
	if 4294967296 <= uint64(x) {
		goto aH
	}
	a7 = a6
aI:
	*(*int32)(unsafe.Add(a, uint32(h))) = a5&-16744449 | a7
	goto aC
aF:
	a6 = 32768
	goto aG
aH:
	a7 = 65536
	goto aI
aA:
	a8 = 2
	goto aB
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c6 & -8193
	goto aE
u:
	dj = base.B2i32(2147483647 < uint64(y+1073741824))
	if 2147483647 < uint64(y+1073741824) {
		ac = R
		V = y
		ad = dj
		goto i
	}
	a9 = 1
	af = R
	W = y
	ag = base.I32_wrap_i64(y)<<(uint(a9)%32) | a9
	goto x
v:
	ba = 0
	dl = m.G1
	if dl == 2 {
		goto aJ
	}
	G = V
	bb = ba
	cg = 0
aK:
	dr = m.G1
	if dr == 2 {
		goto aL
	}
	bc = ba
aM:
	dy = m.G1
	if dy == 0 {
		goto aN
	}
	ae = bb
	z = cg
aO:
	dA = m.G1
	be = 0
	if base.B2i32(dA == be)|base.B2i32(bc == be) != 0 {
		goto aP
	}
	i = ae
aQ:
	dD = m.G1
	if dD == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bk = 1
	dP = m.G1
	if dP == bk {
		q = ac
		r = d
		s = f
		C = V
		t = ad
		u = aa
		v = bk
		goto a
	}
	bl = aC
	goto w
aJ:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 20
	dp = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dp)))
	fA = *(*int64)(unsafe.Add(a, uint32(aA)))
	fB = *(*int64)(unsafe.Add(a, uint32(aA)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	G = fA
	bb = dq
	cg = fB
	goto aK
aS:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = G
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(aB)+12)) = z
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 20
	aC = 0
	goto d
aL:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bc = dx
	goto aM
aN:
	if !(uint64(G+1073741824) <= 2147483647) {
		ch = G >> 63
		dz = *(*int32)(unsafe.Add(a, _consts[80]))
		ae = dz
		z = ch ^ G - ch
		goto aO
	}
	bd = 1
	aC = base.I32_wrap_i64(G)<<(uint(bd)%32) | bd
	goto d
aP:
	bf = 1
	m.StepsLeft = b - 1
	dB = Fn4097(m, ae, 2, bf)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bf {
		goto aS
	}
	i = dB
	goto aQ
aR:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if bg&16384 != 0 {
		goto aT
	}
	dE = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int64)(unsafe.Add(a, uint32(dE))) = z
	if 4294967296 <= uint64(z) {
		goto aU
	}
	bj = base.B2i32(base.I32_wrap_i64(z) != 0)
aV:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bj
aW:
	if G < 0 {
		goto aX
	}
aY:
	aC = i
	goto d
aT:
	*(*int64)(unsafe.Add(a, uint32(i+12))) = z
	if base.I32_wrap_i64(z) != 0 {
		goto aZ
	}
	bh = 0
a0:
	if 4294967296 <= uint64(z) {
		goto a1
	}
	bi = bh
a2:
	*(*int32)(unsafe.Add(a, uint32(i))) = bg&-16744449 | bi
	goto aW
aZ:
	bh = 32768
	goto a0
a1:
	bi = 65536
	goto a2
aU:
	bj = 2
	goto aV
aX:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dF & -8193
	goto aY
y:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2000000001
	p = c + 48
	goto z
A:
	bm = 1
	m.StepsLeft = b - 1
	dS = Fn10737(m, ag, 42, bm, p)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == bm {
		q = af
		r = d
		s = f
		C = W
		t = ag
		u = p
		v = 2
		goto a
	}
	D = dS
	goto B
C:
	dV = *(*int32)(unsafe.Add(a, uint32(af+8)))
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dV<<(uint(bn)%32) | bn
	ah = c + 32
	goto D
E:
	bo = 1
	m.StepsLeft = b - 1
	dX = Fn10737(m, D, 43, bo, ah)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == bo {
		q = ah
		r = d
		s = f
		C = W
		t = D
		u = p
		v = 3
		goto a
	}
	E = dX
	goto F
G:
	J = f
	goto H
I:
	if J != 0 {
		K = E
		S = d
		am = J
		aN = W
		goto j
	}
	X = *(*int64)(unsafe.Add(a, uint32(d)))
	d1 = base.B2i32(X == 1)
	if X == 1 {
		K = E
		S = d1
		am = J
		aN = X
		goto j
	}
	ai = base.B2i32(2147483647 < uint64(X+1073741824))
	Q = X
	goto J
K:
	bp = 1
	bq = base.I32_wrap_i64(Q) << (uint(bp) % 32)
	bC = bq
	ak = bq | bp
	goto N
L:
	br = 0
	d4 = m.G1
	if d4 == 2 {
		goto a3
	}
	H = Q
	bs = br
	ci = 0
a4:
	ea = m.G1
	if ea == 2 {
		goto a5
	}
	bt = br
a6:
	eh = m.G1
	if eh == 0 {
		goto a7
	}
	aj = bs
	A = ci
a8:
	ej = m.G1
	bv = 0
	if base.B2i32(ej == bv)|base.B2i32(bt == bv) != 0 {
		goto a9
	}
	j = aj
ba:
	em = m.G1
	if em == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ey = m.G1
	if ey == 1 {
		q = E
		r = ai
		s = J
		C = Q
		t = D
		u = p
		v = 4
		goto a
	}
	bB = aF
	goto M
a3:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 20
	d8 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(d8)))
	fC = *(*int64)(unsafe.Add(a, uint32(aD)))
	fD = *(*int64)(unsafe.Add(a, uint32(aD)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	H = fC
	bs = d9
	ci = fD
	goto a4
bc:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = H
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(aE)+12)) = A
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
	aF = 0
	goto e
a5:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bt = eg
	goto a6
a7:
	if !(uint64(H+1073741824) <= 2147483647) {
		cj = H >> 63
		ei = *(*int32)(unsafe.Add(a, _consts[80]))
		aj = ei
		A = cj ^ H - cj
		goto a8
	}
	bu = 1
	aF = base.I32_wrap_i64(H)<<(uint(bu)%32) | bu
	goto e
a9:
	bw = 1
	m.StepsLeft = b - 1
	ek = Fn4097(m, aj, 2, bw)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == bw {
		goto bc
	}
	j = ek
	goto ba
bb:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if bx&16384 != 0 {
		goto bd
	}
	en = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(en))) = A
	if 4294967296 <= uint64(A) {
		goto be
	}
	bA = base.B2i32(base.I32_wrap_i64(A) != 0)
bf:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = bA
bg:
	if H < 0 {
		goto bh
	}
bi:
	aF = j
	goto e
bd:
	*(*int64)(unsafe.Add(a, uint32(j+12))) = A
	if base.I32_wrap_i64(A) != 0 {
		goto bj
	}
	by = 0
bk:
	if 4294967296 <= uint64(A) {
		goto bl
	}
	bz = by
bm:
	*(*int32)(unsafe.Add(a, uint32(j))) = bx&-16744449 | bz
	goto bg
bj:
	by = 32768
	goto bk
bl:
	bz = 65536
	goto bm
be:
	bA = 2
	goto bf
bh:
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = eo & -8193
	goto bi
O:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	al = c + 16
	goto P
Q:
	bD = 1
	m.StepsLeft = b - 1
	eB = Fn10737(m, E, 42, bD, al)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bD {
		q = E
		r = al
		s = ak
		C = Q
		t = D
		u = p
		v = 5
		goto a
	}
	bE = eB
	goto R
S:
	Y = aN
	bF = S
	goto T
U:
	bG = 1
	aJ = base.I32_wrap_i64(Y)<<(uint(bG)%32) | bG
	goto X
V:
	bH = 0
	eG = m.G1
	if eG == 2 {
		goto bn
	}
	I = Y
	bI = bH
	cl = 0
bo:
	eM = m.G1
	if eM == 2 {
		goto bp
	}
	bJ = bH
bq:
	eT = m.G1
	if eT == 0 {
		goto br
	}
	an = bI
	B = cl
bs:
	eV = m.G1
	bL = 0
	if base.B2i32(eV == bL)|base.B2i32(bJ == bL) != 0 {
		goto bt
	}
	k = an
bu:
	eY = m.G1
	if eY == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fa = m.G1
	if fa == 1 {
		q = K
		r = S
		s = am
		C = Y
		t = D
		u = p
		v = 6
		goto a
	}
	bR = aI
	goto W
bn:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 20
	eK = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eK)))
	fE = *(*int64)(unsafe.Add(a, uint32(aG)))
	fF = *(*int64)(unsafe.Add(a, uint32(aG)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	I = fE
	bI = eL
	cl = fF
	goto bo
bw:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = I
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(aH)+12)) = B
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 20
	aI = 0
	goto f
bp:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bJ = eS
	goto bq
br:
	if !(uint64(I+1073741824) <= 2147483647) {
		cm = I >> 63
		eU = *(*int32)(unsafe.Add(a, _consts[80]))
		an = eU
		B = cm ^ I - cm
		goto bs
	}
	bK = 1
	aI = base.I32_wrap_i64(I)<<(uint(bK)%32) | bK
	goto f
bt:
	bM = 1
	m.StepsLeft = b - 1
	eW = Fn4097(m, an, 2, bM)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == bM {
		goto bw
	}
	k = eW
	goto bu
bv:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if bN&16384 != 0 {
		goto bx
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int64)(unsafe.Add(a, uint32(eZ))) = B
	if 4294967296 <= uint64(B) {
		goto by
	}
	bQ = base.B2i32(base.I32_wrap_i64(B) != 0)
bz:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bQ
bA:
	if I < 0 {
		goto bB
	}
bC:
	aI = k
	goto f
bx:
	*(*int64)(unsafe.Add(a, uint32(k+12))) = B
	if base.I32_wrap_i64(B) != 0 {
		goto bD
	}
	bO = 0
bE:
	if 4294967296 <= uint64(B) {
		goto bF
	}
	bP = bO
bG:
	*(*int32)(unsafe.Add(a, uint32(k))) = bN&-16744449 | bP
	goto bA
bD:
	bO = 32768
	goto bE
bF:
	bP = 65536
	goto bG
by:
	bQ = 2
	goto bz
bB:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e0 & -8193
	goto bC
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	goto Z
aa:
	bS = 1
	m.StepsLeft = b - 1
	fd = Fn10737(m, K, 47, bS, c)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == bS {
		q = K
		r = S
		s = aJ
		C = Y
		t = D
		u = p
		v = 7
		goto a
	}
	bT = fd
	goto ab
ac:
	m.G0 = c + 80
	m.StepsLeft = b
	return aK
}
func Fn8519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aS, aT, aU, aV, aW, t, aX, aY, aZ, a0, a1, a2, a3, a4, K int32
	var w, u, x, am, L, an, N, a5, a6, a7, a8, a9, ba, bb, f, bc int32
	var ao, ap, c, D, bd, aq, be, bf, y, bg, bh, ar, bi, E, bj, bk int32
	var F, bl, as, bm, bn, bo, ac, bp, r, bq, O, br, at, bs, bt, au int32
	var av, ad, bu, P, ae, bv, aw, bw, bx, ax, h, ay, af, z, s, e int32
	var by, Q, bz, az, bA, bB, R, bC, S, bD, aA, bE, bF, d, bG, T int32
	var bH, aB, bI, bJ, U, bK, bL, bM, V, bN, bO, ag, bP, bQ, bR, g int32
	var bS, ah, bT, bU, aC, aD, aE, bV, W, bW, bX, bY, X, bZ, Y, b0 int32
	var aF, b1, b2, Z, b3, aG, b4, b5, G, b6, b7, aH, aI, H, I, A int32
	var b8, aJ, aK, B, aL, ai, b9, ca, aM, J, aa, cb, aN, aj, cc, aO int32
	var aP, ab, cd, ce, cf, ak, al, cg, aQ, aR, ch, i, j, k, l, n int32
	var o, p, q, ci, cj, ck, cl, cm, cn, v, co, cp, cq int32
	C = 0
	aS = m.G1
	if aS == 2 {
		goto f
	}
	K = l0
	w = l1
	u = l2
	x = C
	am = C
	L = C
	an = C
	N = C
g:
	a5 = m.G1
	if a5 == 2 {
		goto h
	}
	f = C
i:
	bc = m.G1
	if bc == 0 {
		goto j
	}
	c = am
	D = an
k:
	bd = m.G1
	aq = 0
	if base.B2i32(bd == aq)|base.B2i32(f == aq) != 0 {
		goto l
	}
	y = K
m:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	E = L
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	F = N
q:
	bl = m.G1
	if F != 0 {
		goto r
	}
	as = 1
s:
	if as != 0 {
		goto t
	}
	r = F
u:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	O = w
w:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
	au = E
y:
	av = O
	ad = au
z:
	bu = m.G1
	if bu == 0 {
		goto A
	}
	P = av
	ae = D
B:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 4) != 0 {
		goto C
	}
	ax = y
D:
	h = ax
	ay = P
	af = u
	z = x
	s = ad
	e = ae
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = m.G1
	if by == 0 {
		goto F
	}
	Q = ay
G:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	R = Q
I:
	bC = m.G1
	if bC == 0 {
		goto J
	}
	S = af
K:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 6) != 0 {
		goto L
	}
	d = R
M:
	bG = m.G1
	if bG == 0 {
		goto N
	}
	T = S
O:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(f == 7) != 0 {
		goto P
	}
	U = T
Q:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(f == 8) != 0 {
		goto R
	}
	V = U
S:
	bN = m.G1
	if bN == 0 {
		goto T
	}
	ag = V
U:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(f == 9) != 0 {
		goto V
	}
	g = ag
W:
	bS = m.G1
	if bS != 0 {
		goto X
	}
	ah = base.B2i32(g&1 == 0)
Y:
	bT = m.G1
	if bT == 0 {
		goto Z
	}
	W = ah
aa:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(f == 10) != 0 {
		goto ab
	}
	X = W
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	Y = X
ae:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 11) != 0 {
		goto af
	}
	Z = Y
ag:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 12) != 0 {
		goto ah
	}
	G = g
ai:
	b6 = m.G1
	if b6 != 0 {
		goto aj
	}
	b7 = base.B2i32(G == 0)
	if G == 0 {
		ak = d
		al = e
		goto d
	}
	aH = b7
	aI = int32(uint32(G) >> 31)
ak:
	H = aH
	I = e
	A = aI
c:
	b8 = m.G1
	if b8 == 0 {
		goto al
	}
	B = A
	aL = H
	ai = I
am:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
	ab = d
ao:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 13) != 0 {
		goto ap
	}
aq:
	cf = m.G1
	if cf == 0 {
		goto ar
	}
	ak = ab
	al = ai
d:
	cg = m.G1
	if cg != 0 {
		goto as
	}
	aQ = ak
at:
	aR = aQ
au:
	ch = m.G1
	if ch == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 32
	aW = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	K = aX
	w = a4
	u = aY
	x = aZ
	am = a0
	L = a2
	an = a1
	N = a3
	goto g
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = q
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = p
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 32
	m.StepsLeft = b
	return 0
h:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	f = bb
	goto i
j:
	ao = m.G0
	ap = ao - 112
	m.G0 = ap
	c = ap
	D = ao
	goto k
l:
	m.StepsLeft = b - 1
	be = Fn7542(m, K)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		i = K
		j = w
		k = u
		l = x
		n = L
		o = D
		p = N
		q = 0
		goto a
	}
	y = be
	goto m
n:
	m.StepsLeft = b - 1
	bh = Fn7542(m, w)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bi = m.G1
	if bi == ar {
		i = y
		j = w
		k = u
		l = x
		n = L
		o = D
		p = N
		q = ar
		goto a
	}
	E = bh
	goto o
p:
	bk = *(*int32)(unsafe.Add(a, _consts[87]))
	F = bk
	goto q
r:
	as = bl
	goto s
t:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 2) != 0 {
		goto aw
	}
	ac = F
ax:
	bp = m.G1
	if bp == 0 {
		goto ay
	}
az:
	r = ac
	goto u
aw:
	m.StepsLeft = b - 1
	bn = Fn9860(m, 16783926, 3)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		i = y
		j = w
		k = u
		l = x
		n = E
		o = D
		p = F
		q = 2
		goto a
	}
	ac = bn
	goto ax
ay:
	*(*int32)(unsafe.Add(a, _consts[87])) = ac
	goto az
v:
	if u != 0 {
		av = w
		ad = E
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 3
	O = c + 96
	goto w
x:
	at = 1
	m.StepsLeft = b - 1
	bs = Fn10737(m, E, 43, at, O)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == at {
		i = y
		j = O
		k = u
		l = x
		n = E
		o = D
		p = r
		q = 3
		goto a
	}
	au = bs
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 3
	P = c + 80
	ae = 2
	goto B
C:
	aw = 1
	m.StepsLeft = b - 1
	bw = Fn10737(m, y, 45, aw, P)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == aw {
		i = y
		j = P
		k = u
		l = x
		n = ad
		o = ae
		p = r
		q = 4
		goto a
	}
	ax = bw
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	Q = c - -64
	goto G
H:
	az = 1
	m.StepsLeft = b - 1
	bA = Fn10737(m, s, 43, az, Q)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == az {
		i = h
		j = Q
		k = af
		l = z
		n = s
		o = e
		p = r
		q = 5
		goto a
	}
	R = bA
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 5
	S = c + 48
	goto K
L:
	aA = 1
	m.StepsLeft = b - 1
	bE = Fn10737(m, R, r, aA, S)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == aA {
		i = h
		j = R
		k = S
		l = z
		n = s
		o = e
		p = r
		q = 6
		goto a
	}
	d = bE
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	T = c + 32
	goto O
P:
	aB = 1
	m.StepsLeft = b - 1
	bI = Fn10737(m, h, 135, aB, T)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == aB {
		i = h
		j = d
		k = T
		l = z
		n = s
		o = e
		p = r
		q = 7
		goto a
	}
	U = bI
	goto Q
R:
	m.StepsLeft = b - 1
	bL = Fn4112(m, U, h, d)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		i = h
		j = d
		k = U
		l = z
		n = s
		o = e
		p = r
		q = 8
		goto a
	}
	V = bL
	goto S
T:
	bO = base.B2i32(0 <= V)
	if 0 <= V {
		aR = e
		goto au
	}
	ag = bO
	goto U
V:
	m.StepsLeft = b - 1
	bQ = Fn10936(m, d)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		i = h
		j = d
		k = ag
		l = z
		n = s
		o = e
		p = r
		q = 9
		goto a
	}
	g = bQ
	goto W
X:
	ah = z
	goto Y
Z:
	if ah == 0 {
		goto aA
	}
	aC = base.B2i32(g != 6)
	if aC == 0 {
		goto aB
	}
	aD = 0
	aE = base.B2i32(4 <= uint32(g))
	if aE == aD {
		H = aE
		I = e
		A = aD
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, _consts[88]))
	W = bV
	goto aa
aA:
	bU = base.B2i32(g == 1)
	if g == 1 {
		ak = d
		al = e
		goto d
	}
	H = bU
	I = e
	A = int32(uint32(g) >> 31)
	goto c
aB:
	H = aC
	I = d
	A = 1
	goto c
ab:
	m.StepsLeft = b - 1
	bX = Fn7513(m, g, W)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		i = h
		j = d
		k = g
		l = W
		n = s
		o = e
		p = r
		q = 10
		goto a
	}
	X = bX
	goto ac
ad:
	if X == 0 {
		B = g
		aL = X
		ai = e
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	Y = c + 16
	goto ae
af:
	aF = 1
	m.StepsLeft = b - 1
	b1 = Fn10737(m, g, 135, aF, Y)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == aF {
		i = h
		j = d
		k = g
		l = Y
		n = s
		o = e
		p = r
		q = 11
		goto a
	}
	Z = b1
	goto ag
ah:
	aG = 1
	m.StepsLeft = b - 1
	b4 = Fn4112(m, Z, g, aG)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == aG {
		i = h
		j = d
		k = g
		l = Z
		n = s
		o = e
		p = r
		q = 12
		goto a
	}
	G = b4
	goto ai
aj:
	aH = Z
	aI = G
	goto ak
al:
	if A != 0 {
		goto aC
	}
	aJ = d
aD:
	if A != 0 {
		goto aE
	}
	aK = s
aF:
	h = aJ
	ay = d
	af = A
	z = H
	s = aK
	e = I
	goto E
aC:
	aJ = h
	goto aD
aE:
	aK = d
	goto aF
an:
	ca = *(*int32)(unsafe.Add(a, _consts[61]))
	if B == 0 {
		goto e
	}
	if B&3 != 0 {
		goto e
	}
	J = B + 4
b:
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if aa == 0 {
		goto aG
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if cb&8220 != 0 {
		goto aH
	}
	aO = aa
aI:
	aP = aO
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	ab = ca
	goto ao
e:
	switch B {
	case 0:
		J = 20116356
		goto b
	default:
	case 2:
		goto aK
	case 6:
		goto aL
	}
	if B&1 != 0 {
		goto aM
	}
	aM = 20117852
aN:
	J = aM
	goto b
aL:
	J = 20116352
	goto b
aK:
	J = 20116348
	goto b
aM:
	aM = 20116284
	goto aN
aG:
	aP = 0
	goto aJ
aH:
	aN = aa
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(aN+20)))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if cc&8220 != 0 {
		aN = aj
		goto aO
	}
	aO = aj
	goto aI
ap:
	m.StepsLeft = b - 1
	Fn4959(m, ab, 16966212, c)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		i = h
		j = ab
		k = B
		l = aL
		n = s
		o = ai
		p = r
		q = 13
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	aQ = al
	goto at
av:
	m.G0 = c + 112
	m.StepsLeft = b
	return aR
}
func Fn8612(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, b1, b2, b3, b4, b5, u, b6, b7, b8, b9, ca, e, s, aq, aQ int32
	var o, cb, cc, cd, ce, cf, cg, ch, f, ci, cj, G, ck, aR, cl, cm int32
	var cn, co, cp, aS, cq, cr, H, ar, cs, ct, cu, cv, cw, cx, cy, cz int32
	var aT, cA, cB, aU, cC, cD, cE, cF, cG, cH, cI, aV, cJ, cK, cL, aW int32
	var cM, d, cN, cO, I, cP, cQ, cR, cS, cT, cU, aX, cV, cW, J, as int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, aY, c5, c6, aZ, c7, c8, c9, da int32
	var db, dc, dd, a0, de, df, dg, a1, a2, dh, c, di, K, dj, dk, a3 int32
	var a4, dl, dm, L, dn, do, dp, N, dq, dr, a5, a6, a7, at, ds, O int32
	var dt, du, a8, a9, au, q, dv, dw, P, dx, dy, dz, Q, dA, dB, av int32
	var ba, aw, dC, ax, bb, v, dD, dE, bc, bd, R, dF, ay, az, be, dG int32
	var aA, bf, bg, dH, bh, bi, bj, aB, aC, bk, dI, bl, w, t, S, T int32
	var dJ, dK, U, dL, dM, dN, bm, aD, V, W, dO, dP, X, dQ, dR, dS int32
	var aE, Y, Z, dT, dU, aa, dV, dW, dX, bn, aF, ab, ac, dY, dZ, ad int32
	var d0, d1, d2, ae, af, ag, d3, bo, d4, d5, d6, d7, d8, d9, ea, bp int32
	var eb, ec, ed, ee, ef, eg, eh, bq, ei, ej, aG, ek, br, bs, el, em int32
	var en, eo, ep, eq, er, bt, es, et, eu, ev, ew, ex, ey, x, y, z int32
	var ez, bu, eA, eB, eC, eD, eE, bv, eF, eG, A, bw, eH, eI, eJ, eK int32
	var eL, eM, eN, aH, eO, ah, eP, bx, by, bz, bA, bB, aI, ai, eQ, bC int32
	var eR, eS, aJ, eT, aj, bD, eU, eV, bE, eW, bF, eX, bG, bH, bI, eY int32
	var eZ, e0, e1, e2, e3, bJ, e4, e5, e6, ak, e7, aK, e8, bK, e9, fa int32
	var fb, fc, fd, bL, fe, ff, B, bM, fg, fh, fi, fj, fk, fl, fm, aL int32
	var fn, al, fo, bN, bO, bP, bQ, bR, aM, am, fp, bS, fq, fr, aN, fs int32
	var an, bT, ft, fu, bU, fv, bV, fw, bW, bX, bY, fx, fy, fz, fA, fB int32
	var fC, bZ, fD, fE, fF, ao, fG, b0, g, p, aO, r, C, fH, D, fI int32
	var fJ, fK, fL, ap, fM, fN, fO, fP, aP, fQ, fR, fS, fT, fU, h, i int32
	var j, k, l, n, fV, fW, fX, fY, fZ, f0, E, f1, f2, f3 int32
	F = 0
	b1 = m.G1
	if b1 == 2 {
		goto w
	}
	e = l0
	s = l1
	aq = F
	aQ = F
	o = F
x:
	cb = m.G1
	if cb == 2 {
		goto y
	}
	f = F
z:
	ci = m.G1
	if ci == 0 {
		goto A
	}
	G = aQ
B:
	ck = m.G1
	aR = 0
	if base.B2i32(ck == aR)|base.B2i32(f == aR) != 0 {
		goto C
	}
	d = G
D:
	cN = m.G1
	if cN == 0 {
		goto E
	}
	I = aq
F:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
	c = s
H:
	di = m.G1
	if di != 0 {
		goto I
	}
	K = d & 1
J:
	dj = m.G1
	if dj == 0 {
		goto K
	}
	L = K
L:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
	N = L
N:
	dq = m.G1
	if dq == 0 {
		goto O
	}
	a7 = N
P:
	at = a7
i:
	ds = m.G1
	if ds != 0 {
		goto Q
	}
	O = c & 1
R:
	dt = m.G1
	if dt == 0 {
		goto S
	}
	au = O
	q = o
T:
	dv = m.G1
	if dv == 0 {
		goto U
	}
	P = au
V:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 3) != 0 {
		goto W
	}
	Q = P
X:
	dA = m.G1
	if dA == 0 {
		goto Y
	}
	ba = Q
Z:
	aw = ba
aa:
	dC = m.G1
	if dC == 0 {
		goto ab
	}
	bb = aw
	v = q
ac:
	dD = m.G1
	if dD == 0 {
		goto ad
	}
	bd = bb
	R = v
ae:
	dF = m.G1
	if dF == 0 {
		goto af
	}
	S = bd
	T = R
j:
	dJ = m.G1
	if dJ == 0 {
		goto ag
	}
	U = e
ah:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 4) != 0 {
		goto ai
	}
	bm = U
aj:
	aD = bm
	V = S
	W = T
k:
	dO = m.G1
	if dO == 0 {
		goto ak
	}
	X = aD
al:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 5) != 0 {
		goto am
	}
an:
	dS = m.G1
	if dS == 0 {
		goto ao
	}
	aE = X
	Y = V
	Z = W
l:
	dT = m.G1
	if dT == 0 {
		goto ap
	}
	aa = aE
aq:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 6) != 0 {
		goto ar
	}
	bn = aa
as:
	aF = bn
	ab = Y
	ac = Z
m:
	dY = m.G1
	if dY == 0 {
		goto at
	}
	ad = aF
au:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 7) != 0 {
		goto av
	}
aw:
	d2 = m.G1
	if d2 == 0 {
		goto ax
	}
	ae = ad
	af = ab
	ag = ac
n:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 8) != 0 {
		goto ay
	}
az:
	ey = m.G1
	if ey == 0 {
		goto aA
	}
	x = ae
	y = af
	z = ag
o:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 9) != 0 {
		goto aB
	}
	aK = d
aC:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(f == 10) != 0 {
		goto aD
	}
	b0 = c
aE:
	g = x
	p = b0
	aO = y
	r = aK
	C = z
p:
	fH = m.G1
	if fH == 0 {
		goto aF
	}
	D = aO
aG:
	fI = m.G1
	if fI == 0 {
		goto aH
	}
aI:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 11) != 0 {
		goto aJ
	}
f:
	fL = m.G1
	if fL == 0 {
		goto aK
	}
	ap = r
aL:
	fM = m.G1
	if fM == 0 {
		goto aM
	}
aN:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 12) != 0 {
		goto aO
	}
g:
	fP = m.G1
	if fP != 0 {
		goto aP
	}
	aP = base.B2i32(g == 0)
aQ:
	fQ = m.G1
	if fQ == 0 {
		goto aR
	}
aS:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 13) != 0 {
		goto aT
	}
c:
	fU = m.G1
	if fU == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 20
	b5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = b6
	s = ca
	aq = b7
	aQ = b8
	o = b9
	goto x
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = n
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 20
	m.StepsLeft = b
	return 0
y:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	f = ch
	goto z
A:
	cj = *(*int32)(unsafe.Add(a, _consts[89]))
	G = cj
	goto B
C:
	cl = m.G1
	if cl == 2 {
		goto aV
	}
	H = s
	ar = G
aW:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto aX
	}
	aT = 0
aY:
	if base.B2i32(cs == 0)|base.B2i32(aT == 0) != 0 {
		goto aZ
	}
	aU = H
a0:
	cC = m.G1
	if cC == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cM = m.G1
	if cM == 1 {
		h = e
		i = s
		j = aq
		k = G
		l = o
		n = 0
		goto a
	}
	d = aW
	goto D
aV:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(aS)))
	cr = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	H = cq
	ar = cr
	goto aW
a2:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = H
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ar
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	aW = 0
	goto q
aX:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aT = cz
	goto aY
aZ:
	m.StepsLeft = b - 1
	cA = Fn10545(m, H, ar, 2)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto a2
	}
	aU = cA
	goto a0
a1:
	aW = aU
	goto q
E:
	cO = *(*int32)(unsafe.Add(a, _consts[90]))
	I = cO
	goto F
G:
	cQ = m.G1
	if cQ == 2 {
		goto a3
	}
	J = s
	as = I
a4:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto a5
	}
	aY = 0
a6:
	if base.B2i32(cX == 0)|base.B2i32(aY == 0) != 0 {
		goto a7
	}
	aZ = J
a8:
	c7 = m.G1
	if c7 == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a2 = 1
	dh = m.G1
	if dh == a2 {
		h = e
		i = s
		j = I
		k = d
		l = o
		n = a2
		goto a
	}
	c = a1
	goto H
a3:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aX)))
	cW = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	J = cV
	as = cW
	goto a4
ba:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = J
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = as
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	a1 = 0
	goto r
a5:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aY = c4
	goto a6
a7:
	m.StepsLeft = b - 1
	c5 = Fn10545(m, J, as, 2)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto ba
	}
	aZ = c5
	goto a8
a9:
	a1 = aZ
	goto r
I:
	K = I
	goto J
K:
	if K != 0 {
		at = K
		goto i
	}
	dk = base.B2i32(d == 0)
	if d == 0 {
		S = dk
		T = o
		goto j
	}
	a3 = d & 2
	if a3 != 0 {
		S = a3
		T = o
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	dl = base.B2i32(a4&31 == 10)
	if a4&31 == 10 {
		at = dl
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, _consts[88]))
	L = dm
	goto L
M:
	m.StepsLeft = b - 1
	do = Fn7513(m, d, L)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		h = e
		i = c
		j = L
		k = d
		l = o
		n = 2
		goto a
	}
	N = do
	goto N
O:
	dr = base.B2i32(N == 0)
	if N == 0 {
		aD = e
		V = dr
		W = o
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = base.B2i32(a5&31 != 10)
	if a5&31 != 10 {
		aD = e
		V = a6
		W = o
		goto k
	}
	a7 = a6
	goto P
Q:
	O = at
	goto R
S:
	if O != 0 {
		bb = O
		v = o
		goto ac
	}
	du = base.B2i32(c == 0)
	if c == 0 {
		aE = e
		Y = du
		Z = o
		goto l
	}
	a8 = c & 2
	if a8 != 0 {
		aE = e
		Y = a8
		Z = o
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	au = a9
	q = base.B2i32(a9&31 == 10)
	goto T
U:
	if q != 0 {
		aw = au
		goto aa
	}
	dw = *(*int32)(unsafe.Add(a, _consts[88]))
	P = dw
	goto V
W:
	m.StepsLeft = b - 1
	dy = Fn7513(m, c, P)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = e
		i = c
		j = P
		k = d
		l = q
		n = 3
		goto a
	}
	Q = dy
	goto X
Y:
	dB = base.B2i32(Q == 0)
	if Q == 0 {
		aF = e
		ab = dB
		ac = q
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av&31 != 10 {
		aF = e
		ab = av
		ac = q
		goto m
	}
	ba = av
	goto Z
ab:
	ax = aw & 8192
	if ax != 0 {
		bd = ax
		R = q
		goto ae
	}
	x = e
	y = ax
	z = q
	goto o
ad:
	dE = base.B2i32(c < 0)
	if c < 0 {
		x = e
		y = dE
		z = v
		goto o
	}
	bc = base.B2i32(c != 1)
	if c != 1 {
		g = e
		p = c
		aO = bc
		r = d
		C = v
		goto p
	}
	ae = e
	af = bc
	ag = v
	goto n
af:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&16384 == 0 {
		goto bb
	}
	aA = 1
	bf = ay & 16744448
	if bf == 0 {
		w = aA
		goto b
	}
	bg = c + 12
	dH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dH == 0 {
		goto bc
	}
	t = 0
h:
	if t != 0 {
		ae = e
		af = t
		ag = R
		goto n
	}
	g = e
	p = c
	aO = t
	r = d
	C = R
	goto p
b:
	t = w
	goto h
s:
	w = 1
	goto b
t:
	aC = aB<<2 + bj - 4
	bk = aB
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dI != 0 {
		goto be
	}
	bl = bk - 1
	if bl != 0 {
		aC = aC - 4
		bk = bl
		goto bd
	}
	goto s
bc:
	if bf == 32768 {
		w = aA
		goto b
	}
	bi = int32(uint32(ay)>>15) & 511
	if bi == 0 {
		w = aA
		goto b
	}
	bj = bg
	aB = bi
	goto t
bf:
	bh = 1
	if az != bh {
		bj = be
		aB = az
		goto t
	}
	w = bh
	goto b
bb:
	az = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if az == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dG = *(*int32)(unsafe.Add(a, uint32(be)))
	if dG == 0 {
		goto bf
	}
	t = 0
	goto h
be:
	t = 0
	goto h
ag:
	dK = *(*int32)(unsafe.Add(a, _consts[88]))
	U = dK
	goto ah
ai:
	m.StepsLeft = b - 1
	dM = Fn7513(m, d, U)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		h = U
		i = c
		j = S
		k = d
		l = T
		n = 4
		goto a
	}
	bm = dM
	goto aj
ak:
	dP = *(*int32)(unsafe.Add(a, _consts[61]))
	X = dP
	goto al
am:
	m.StepsLeft = b - 1
	Fn4959(m, X, 16829352, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		h = X
		i = c
		j = V
		k = d
		l = W
		n = 5
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dU = *(*int32)(unsafe.Add(a, _consts[88]))
	aa = dU
	goto aq
ar:
	m.StepsLeft = b - 1
	dW = Fn7513(m, c, aa)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		h = aa
		i = c
		j = Y
		k = d
		l = Z
		n = 6
		goto a
	}
	bn = dW
	goto as
at:
	dZ = *(*int32)(unsafe.Add(a, _consts[61]))
	ad = dZ
	goto au
av:
	m.StepsLeft = b - 1
	Fn4959(m, ad, 16829352, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		h = ad
		i = c
		j = ab
		k = d
		l = ac
		n = 7
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bo = 0
	d4 = m.G1
	if d4 == 2 {
		goto bg
	}
	bp = bo
bh:
	eb = m.G1
	if eb == 2 {
		goto bi
	}
	bq = bo
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	aG = bp
bl:
	ek = m.G1
	br = 0
	if base.B2i32(ek == br)|base.B2i32(bq == br) != 0 {
		goto bm
	}
bn:
	em = m.G1
	if em == 0 {
		goto bo
	}
bp:
	ex = m.G1
	if ex == 1 {
		h = ae
		i = c
		j = af
		k = d
		l = ag
		n = 8
		goto a
	}
	goto az
bg:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bp = ea
	goto bh
bq:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bs
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + bt
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = aG
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + bt
	goto bp
bi:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bq = eh
	goto bj
bk:
	ej = *(*int32)(unsafe.Add(a, _consts[91]))
	aG = ej
	goto bl
bm:
	bs = 0
	m.StepsLeft = b - 1
	Fn4959(m, aG, 16952362, bs)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto bq
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bu = 0
	eA = m.G1
	if eA == 2 {
		goto br
	}
	A = d
	bw = bu
bs:
	eH = m.G1
	if eH == 2 {
		goto bt
	}
	aH = bu
bu:
	eO = m.G1
	if eO != 0 {
		goto bv
	}
	ah = base.B2i32(A&1 == 0)
bw:
	eP = m.G1
	if eP == 0 {
		goto bx
	}
	aI = A
	ai = ah
by:
	eQ = m.G1
	bC = 0
	if base.B2i32(eQ == bC)|base.B2i32(aH == bC) != 0 {
		goto bz
	}
	aJ = aI
bA:
	eT = m.G1
	if eT == 0 {
		goto bB
	}
	aj = aJ
	bD = ai
bC:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aH == 1) != 0 {
		goto bD
	}
	bF = aj
bE:
	eX = m.G1
	if eX == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e7 = m.G1
	if e7 == 1 {
		h = x
		i = c
		j = y
		k = d
		l = z
		n = 9
		goto a
	}
	aK = ak
	goto aC
br:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 8
	eE = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(bv)))
	eG = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	A = eF
	bw = eG
	goto bs
u:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bI
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bG
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bH
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 8
	ak = 0
	goto d
bt:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	aH = eN
	goto bu
bv:
	ah = bw
	goto bw
bx:
	if ah != 0 {
		aj = A
		bD = ah
		goto bC
	}
	bx = 0
	by = A >> 1
	bz = bx - by
	bA = base.B2i32(by == -1073741824)
	if bA != bx {
		aI = bA
		ai = bz
		goto by
	}
	bB = 1
	ak = bz<<(uint(bB)%32) | bB
	goto d
bz:
	m.StepsLeft = b - 1
	eR = Fn4118(m, ai)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		bG = aI
		bH = ai
		bI = 0
		goto u
	}
	aJ = eR
	goto bA
bB:
	ak = aJ
	goto d
bD:
	m.StepsLeft = b - 1
	eV = Fn4169(m, aj)
	a = m.M
	b = m.StepsLeft
	bE = 1
	eW = m.G1
	if eW == bE {
		bG = aj
		bH = bD
		bI = bE
		goto u
	}
	bF = eV
	goto bE
bF:
	ak = bF
	goto d
aD:
	bK = 0
	e9 = m.G1
	if e9 == 2 {
		goto bG
	}
	B = c
	bM = bK
bH:
	fg = m.G1
	if fg == 2 {
		goto bI
	}
	aL = bK
bJ:
	fn = m.G1
	if fn != 0 {
		goto bK
	}
	al = base.B2i32(B&1 == 0)
bL:
	fo = m.G1
	if fo == 0 {
		goto bM
	}
	aM = B
	am = al
bN:
	fp = m.G1
	bS = 0
	if base.B2i32(fp == bS)|base.B2i32(aL == bS) != 0 {
		goto bO
	}
	aN = aM
bP:
	fs = m.G1
	if fs == 0 {
		goto bQ
	}
	an = aN
	bT = am
bR:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(aL == 1) != 0 {
		goto bS
	}
	bV = an
bT:
	fw = m.G1
	if fw == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fG = m.G1
	if fG == 1 {
		h = x
		i = c
		j = y
		k = aK
		l = z
		n = 10
		goto a
	}
	b0 = ao
	goto aE
bG:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 8
	fd = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(bL)))
	ff = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	B = fe
	bM = ff
	goto bH
v:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bY
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bW
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 8
	ao = 0
	goto e
bI:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aL = fm
	goto bJ
bK:
	al = bM
	goto bL
bM:
	if al != 0 {
		an = B
		bT = al
		goto bR
	}
	bN = 0
	bO = B >> 1
	bP = bN - bO
	bQ = base.B2i32(bO == -1073741824)
	if bQ != bN {
		aM = bQ
		am = bP
		goto bN
	}
	bR = 1
	ao = bP<<(uint(bR)%32) | bR
	goto e
bO:
	m.StepsLeft = b - 1
	fq = Fn4118(m, am)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		bW = aM
		bX = am
		bY = 0
		goto v
	}
	aN = fq
	goto bP
bQ:
	ao = aN
	goto e
bS:
	m.StepsLeft = b - 1
	fu = Fn4169(m, an)
	a = m.M
	b = m.StepsLeft
	bU = 1
	fv = m.G1
	if fv == bU {
		bW = an
		bX = bT
		bY = bU
		goto v
	}
	bV = fu
	goto bT
bU:
	ao = bV
	goto e
aF:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = r
	D = base.B2i32(r == 0)
	goto aG
aH:
	if D != 0 {
		goto f
	}
	if r&3 != 0 {
		goto f
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5526(m, g, r)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		h = g
		i = p
		j = D
		k = r
		l = C
		n = 11
		goto a
	}
	goto f
aK:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = p
	ap = base.B2i32(p == 0)
	goto aL
aM:
	if ap != 0 {
		goto g
	}
	if p&3 != 0 {
		goto g
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5526(m, g, p)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		h = g
		i = p
		j = D
		k = ap
		l = C
		n = 12
		goto a
	}
	goto g
aP:
	aP = p
	goto aQ
aR:
	if aP != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if fR&8 != 0 {
		goto c
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn10463(m, g)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		h = g
		i = aP
		j = D
		k = ap
		l = C
		n = 13
		goto a
	}
	goto c
aU:
	m.StepsLeft = b
	return g
}
func Fn9672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, dg, dh, di, dj, dk, e, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, K, R, c, a0, bO, bP, ah, ai, S, T, U, V, dx int32
	var dy, dz, dA, dB, dC, dD, j, dE, bQ, bR, a1, d, dF, bS, W, dG int32
	var dH, dI, dJ, dK, X, dL, dM, dN, dO, dP, f, bT, bU, a2, a3, dQ int32
	var dR, dS, dT, dU, dV, dW, aj, dX, bV, ak, al, dY, bW, dZ, bX, d0 int32
	var d1, y, d2, am, a4, an, ao, d3, bY, bZ, ap, aq, d4, b0, d5, d6 int32
	var b1, d7, b2, a5, d8, d9, b3, ea, b4, b5, a6, a7, eb, ec, ed, ee int32
	var b6, D, ef, b7, a8, a9, ba, bb, bc, eg, eh, ei, ej, ek, el, Y int32
	var em, en, eo, ep, eq, er, b8, b9, ar, as, es, ca, et, eu, cb, ev int32
	var cc, at, ew, cd, ce, ex, ey, bd, be, ez, eA, cf, bf, k, au, bg int32
	var eB, bh, cg, E, ch, ci, F, bi, bj, bk, bl, eC, bm, G, av, eD int32
	var cj, ck, cl, bn, bo, eE, eF, eG, bp, eH, L, bq, eI, z, A, l int32
	var n, eJ, eK, eL, H, eM, eN, eO, cm, aw, cn, br, bs, ax, eP, Z int32
	var eQ, eR, eS, eT, eU, aa, eV, eW, eX, eY, eZ, g, co, cp, bt, bu int32
	var e0, e1, e2, e3, e4, e5, e6, ay, e7, cq, az, aA, e8, cr, e9, cs int32
	var fa, fb, B, fc, aB, bv, aC, aD, fd, ct, cu, aE, aF, fe, cv, ff int32
	var fg, cw, fh, cx, bw, fi, fj, cy, fk, cz, cA, bx, by, fl, fm, fn int32
	var fo, cB, I, fp, cC, bz, bA, bB, bC, bD, fq, fr, fs, ft, fu, fv int32
	var ab, fw, fx, fy, fz, fA, fB, cD, cE, aG, aH, fC, cF, fD, fE, fF int32
	var cG, aI, fG, cH, cI, fH, fI, bE, fJ, fK, bF, cJ, fL, fM, aJ, ac int32
	var aK, aL, ad, aM, aN, fN, fO, fP, bG, fQ, cK, ae, cL, cM, aO, cN int32
	var cO, cP, cQ, fR, cR, aP, bH, fS, aQ, fT, fU, fV, fW, fX, N, fY int32
	var fZ, f0, f1, f2, f3, aR, J, C, bI, cS, cT, f4, f5, f6, f7, f8 int32
	var f9, ga, bJ, gb, gc, cU, cV, O, cW, af, gd, ge, cX, gf, gg, bK int32
	var gh, cY, cZ, P, gi, aS, gj, gk, c0, gl, aT, gm, gn, aU, gp, bL int32
	var gq, c1, gr, aV, c2, gs, c3, c4, ag, gt, c5, bM, gu, c6, c7, c8 int32
	var gv, gw, gx, gy, gz, gA, Q, gB, gC, gD, c9, gE, da, aW, aX, db int32
	var dc, gF, aY, dd, bN, de, gG, df, aZ, o, p, q, r, s, t, u int32
	var v, w, x, gH, gI, gJ, gK, gL, gM, h, gN, gO, gP int32
	i = 0
	dg = m.G1
	if dg == 2 {
		goto r
	}
	K = l0
	R = l1
	c = l2
	a0 = i
	bO = i
	bP = i
	ah = i
	ai = i
	S = i
	T = i
	U = i
	V = i
s:
	dx = m.G1
	if dx == 2 {
		goto t
	}
	j = i
u:
	dE = m.G1
	if dE == 0 {
		goto v
	}
	a1 = bO
	d = bP
w:
	dF = m.G1
	bS = 0
	if base.B2i32(dF == bS)|base.B2i32(j == bS) != 0 {
		goto x
	}
y:
	eq = m.G1
	if eq == 0 {
		goto z
	}
	ar = a0
	as = a1
A:
	es = m.G1
	if as != 0 {
		goto B
	}
	ca = 1
C:
	if ca != 0 {
		goto D
	}
	at = ar
E:
	ew = m.G1
	if ew == 0 {
		goto F
	}
	bf = at
	k = as
	au = ah
	bg = ai
G:
	eB = m.G1
	if eB == 0 {
		goto H
	}
	cg = bg
I:
	E = R
	ch = bf
	ci = au
	F = cg
	bi = S
	bj = T
	bk = U
	bl = V
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = m.G1
	if eC == 0 {
		goto K
	}
	G = ch
	av = ci
L:
	eD = m.G1
	if eD == 0 {
		goto M
	}
	bo = av
N:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(j == 2) != 0 {
		goto O
	}
	bp = G
P:
	eH = m.G1
	if eH == 0 {
		goto Q
	}
R:
	L = bp
	bq = bo
S:
	eI = m.G1
	if eI == 0 {
		goto T
	}
	z = bi
	A = bj
	l = bk
	n = bl
U:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(j == 3) != 0 {
		goto V
	}
	H = bq
W:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(j == 4) != 0 {
		goto X
	}
Y:
	eO = m.G1
	if eO == 0 {
		goto Z
	}
	br = E
	bs = L
	ax = F
aa:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(j == 5) != 0 {
		goto ab
	}
ac:
	fA = m.G1
	if fA == 0 {
		goto ad
	}
	aG = br
	aH = bs
ae:
	fC = m.G1
	if aG != 0 {
		goto af
	}
	cF = 1
ag:
	if cF != 0 {
		goto ah
	}
	aI = aH
ai:
	fG = m.G1
	if fG == 0 {
		goto aj
	}
	aJ = aG
	ac = aI
	aK = k
	aL = H
	ad = ax
	aM = z
	aN = A
ak:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(j == 7) != 0 {
		goto al
	}
	bG = aJ
am:
	fQ = m.G1
	if fQ == 0 {
		aW = bG
		aX = ac
		db = aK
		dc = ad
		goto an
	}
	cK = bG
	ae = ac
	cL = aK
	cM = aL
	aO = ad
	cN = aM
	cO = aN
	cP = l
	cQ = n
ao:
	fR = m.G1
	if fR == 0 {
		goto ap
	}
	aP = cK
	bH = cL
aq:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(j == 8) != 0 {
		goto ar
	}
	da = aP
as:
	aW = da
	aX = ae
	db = bH
	dc = aO
an:
	gF = m.G1
	if gF == 0 {
		goto at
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
	e = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	do = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(e)+36))
	du = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = dl
	R = dw
	c = dm
	a0 = dn
	bO = do
	bP = dp
	ah = dq
	ai = dr
	S = ds
	T = dt
	U = du
	V = dv
	goto s
a:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = x
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = w
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 48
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
	j = dD
	goto u
v:
	bQ = m.G0
	bR = bQ - 288
	m.G0 = bR
	a1 = bQ
	d = bR
	goto w
x:
	W = 0
	dG = m.G1
	if dG == 2 {
		goto au
	}
	f = c
	bT = W
	bU = W
	a2 = W
	a3 = W
av:
	dQ = m.G1
	if dQ == 2 {
		goto aw
	}
	aj = W
ax:
	dX = m.G1
	if dX == 0 {
		goto ay
	}
	ak = bT
	al = bU
az:
	dY = m.G1
	if al != 0 {
		goto aA
	}
	bW = 1
aB:
	if bW == 0 {
		D = ak
		goto b
	}
	dZ = m.G1
	bX = 0
	if base.B2i32(dZ == bX)|base.B2i32(aj == bX) != 0 {
		goto aC
	}
aD:
	d1 = m.G1
	if d1 == 0 {
		goto aE
	}
	am = ak
	a4 = al
	an = a2
	ao = a3
aF:
	d3 = m.G1
	if d3 == 0 {
		goto aG
	}
	ap = am
	aq = a4
aH:
	d4 = m.G1
	if aq != 0 {
		goto aI
	}
	b0 = 1
aJ:
	if b0 != 0 {
		goto aK
	}
	a5 = ap
aL:
	d8 = m.G1
	if d8 == 0 {
		goto aM
	}
	b4 = a5
	b5 = aq
aN:
	a6 = b4
	a7 = b5
aO:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aj == 2) != 0 {
		goto aP
	}
aQ:
	ed = m.G1
	if ed == 0 {
		goto aR
	}
	b6 = a6
aS:
	D = b6
b:
	ef = m.G1
	b7 = 3145728
	if base.B2i32(ef == 0)&base.B2i32(D&b7 == b7) != 0 {
		goto aT
	}
h:
	ep = m.G1
	if ep == 1 {
		o = R
		p = a0
		q = a1
		r = ah
		s = ai
		t = S
		u = T
		v = U
		w = V
		x = 0
		goto a
	}
	goto y
au:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 20
	dK = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(X)))
	dM = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(X)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(X)+4))
	f = dL
	bT = dP
	bU = dM
	a2 = dN
	a3 = dO
	goto av
d:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bc
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = f
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bb
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 20
	goto h
aw:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	aj = dW
	goto ax
ay:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = bV
	al = base.B2i32(bV&1074288640 == 0)
	goto az
aA:
	bW = dY
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn9394(m, f)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		a8 = ak
		a9 = al
		ba = a2
		bb = a3
		bc = 0
		goto d
	}
	goto aD
aE:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y&8192 == 0 {
		D = y
		goto b
	}
	if f == 0 {
		D = y
		goto b
	}
	if f&3 != 0 {
		D = y
		goto b
	}
	if y&1073745920 == 0 {
		D = y
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	am = y
	a4 = 1
	an = d2
	ao = base.B2i32(uint32(y&532676608) < 12582912)
	goto aF
aG:
	if ao != 0 {
		a6 = am
		a7 = a4
		goto aO
	}
	bY = 127
	bZ = int32(uint32(am)>>22) & bY
	ap = bZ
	aq = base.B2i32(bZ != bY)
	goto aH
aI:
	b0 = d4
	goto aJ
aK:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(aj == 1) != 0 {
		goto aU
	}
	b2 = ap
aV:
	a5 = b2
	goto aL
aU:
	m.StepsLeft = b - 1
	d6 = Fn4484(m, f)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	d7 = m.G1
	if d7 == b1 {
		a8 = ap
		a9 = aq
		ba = an
		bb = ao
		bc = b1
		goto d
	}
	b2 = d6
	goto aV
aM:
	m.StepsLeft = b - 1
	d9 = Fn4491(m, a5)
	a = m.M
	b = m.StepsLeft
	b3 = d9 + 12
	ea = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = b3
	b5 = ea
	goto aN
aP:
	m.StepsLeft = b - 1
	Fn9378(m, f, an, 0, a7)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		a8 = a6
		a9 = a7
		ba = an
		bb = ao
		bc = 2
		goto d
	}
	goto aQ
aR:
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	b6 = ee
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(f))) = D & -3145729
	goto h
z:
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = 127
	b9 = int32(uint32(er)>>22) & b8
	ar = b9
	as = base.B2i32(b9 != b8)
	goto A
B:
	ca = es
	goto C
D:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(j == 1) != 0 {
		goto aW
	}
	cc = ar
aX:
	at = cc
	goto E
aW:
	m.StepsLeft = b - 1
	eu = Fn4484(m, c)
	a = m.M
	b = m.StepsLeft
	cb = 1
	ev = m.G1
	if ev == cb {
		o = R
		p = ar
		q = as
		r = ah
		s = ai
		t = S
		u = T
		v = U
		w = V
		x = cb
		goto a
	}
	cc = eu
	goto aX
F:
	cd = 0
	if at < cd {
		bd = cd
		goto i
	}
	ce = at & 16777215
	ex = *(*int32)(unsafe.Add(a, _consts[20]))
	if ex <= ce {
		bd = 0
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ce<<4)+uint32(_consts[21])))
	bd = ey
i:
	be = c + 16
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ez&32 != 0 {
		goto aY
	}
	cf = be
aZ:
	bf = cf
	k = be
	au = base.B2i32(K <= 0)
	bg = bd
	goto G
aY:
	eA = *(*int32)(unsafe.Add(a, uint32(be)))
	cf = eA
	goto aZ
H:
	if au != 0 {
		cK = R
		ae = bf
		cL = k
		cM = au
		aO = bg
		cN = S
		cO = T
		cP = U
		cQ = V
		goto ao
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bh
	cg = bh
	goto I
K:
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = bm
	G = bm
	av = base.B2i32(bm == 0)
	goto L
M:
	if av != 0 {
		bn = av
		goto j
	}
	cj = G & 3
	if cj != 0 {
		bn = cj
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	cl = base.B2i32(ck&31 == 5)
	if ck&31 == 5 {
		L = G
		bq = cl
		goto S
	}
	bn = cl
j:
	bo = bn
	goto N
O:
	m.StepsLeft = b - 1
	eF = Fn7537(m, G, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		o = E
		p = G
		q = k
		r = bo
		s = F
		t = bi
		u = bj
		v = bk
		w = bl
		x = 2
		goto a
	}
	bp = eF
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = bp
	goto R
T:
	z = d + 12
	A = d + 8
	l = base.B2i32(F == 0)
	n = d + 16
	goto U
V:
	m.StepsLeft = b - 1
	eK = Fn4521(m, c, L)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		o = E
		p = L
		q = k
		r = bq
		s = F
		t = z
		u = A
		v = l
		w = n
		x = 3
		goto a
	}
	H = eK
	goto W
X:
	m.StepsLeft = b - 1
	Fn9745(m, L, n, l, z, A, H)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		o = E
		p = L
		q = k
		r = H
		s = F
		t = z
		u = A
		v = l
		w = n
		x = 4
		goto a
	}
	goto Y
Z:
	cm = E + 4
	aw = F + 1
	cn = base.B2i32(aw != K)
	if aw != K {
		E = cm
		ch = cn
		ci = H
		F = aw
		bi = z
		bj = A
		bk = l
		bl = n
		goto J
	}
	br = cm
	bs = cn
	ax = aw
	goto aa
ab:
	Z = 0
	eQ = m.G1
	if eQ == 2 {
		goto a0
	}
	g = c
	co = Z
	cp = Z
	bt = Z
	bu = Z
a1:
	e0 = m.G1
	if e0 == 2 {
		goto a2
	}
	ay = Z
a3:
	e7 = m.G1
	if e7 == 0 {
		goto a4
	}
	az = co
	aA = cp
a5:
	e8 = m.G1
	if aA != 0 {
		goto a6
	}
	cr = 1
a7:
	if cr == 0 {
		I = az
		goto c
	}
	e9 = m.G1
	cs = 0
	if base.B2i32(e9 == cs)|base.B2i32(ay == cs) != 0 {
		goto a8
	}
a9:
	fb = m.G1
	if fb == 0 {
		goto ba
	}
	aB = az
	bv = aA
	aC = bt
	aD = bu
bb:
	fd = m.G1
	if fd == 0 {
		goto bc
	}
	aE = aB
	aF = bv
bd:
	fe = m.G1
	if aF != 0 {
		goto be
	}
	cv = 1
bf:
	if cv != 0 {
		goto bg
	}
	bw = aE
bh:
	fi = m.G1
	if fi == 0 {
		goto bi
	}
	cz = bw
	cA = aF
bj:
	bx = cz
	by = cA
bk:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(ay == 2) != 0 {
		goto bl
	}
bm:
	fn = m.G1
	if fn == 0 {
		goto bn
	}
	cB = bx
bo:
	I = cB
c:
	fp = m.G1
	cC = 3145728
	if base.B2i32(fp == 0)&base.B2i32(I&cC == cC) != 0 {
		goto bp
	}
k:
	fz = m.G1
	if fz == 1 {
		o = br
		p = bs
		q = k
		r = H
		s = ax
		t = z
		u = A
		v = l
		w = n
		x = 5
		goto a
	}
	goto ac
a0:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 20
	eU = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(aa)))
	eW = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	g = eV
	co = eZ
	cp = eW
	bt = eX
	bu = eY
	goto a1
e:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = bD
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = g
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bC
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 20
	goto k
a2:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	ay = e6
	goto a3
a4:
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	az = cq
	aA = base.B2i32(cq&1074288640 == 0)
	goto a5
a6:
	cr = e8
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn9394(m, g)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		bz = az
		bA = aA
		bB = bt
		bC = bu
		bD = 0
		goto e
	}
	goto a9
ba:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B&8192 == 0 {
		I = B
		goto c
	}
	if g == 0 {
		I = B
		goto c
	}
	if g&3 != 0 {
		I = B
		goto c
	}
	if B&1073745920 == 0 {
		I = B
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aB = B
	bv = 1
	aC = fc
	aD = base.B2i32(uint32(B&532676608) < 12582912)
	goto bb
bc:
	if aD != 0 {
		bx = aB
		by = bv
		goto bk
	}
	ct = 127
	cu = int32(uint32(aB)>>22) & ct
	aE = cu
	aF = base.B2i32(cu != ct)
	goto bd
be:
	cv = fe
	goto bf
bg:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(ay == 1) != 0 {
		goto bq
	}
	cx = aE
br:
	bw = cx
	goto bh
bq:
	m.StepsLeft = b - 1
	fg = Fn4484(m, g)
	a = m.M
	b = m.StepsLeft
	cw = 1
	fh = m.G1
	if fh == cw {
		bz = aE
		bA = aF
		bB = aC
		bC = aD
		bD = cw
		goto e
	}
	cx = fg
	goto br
bi:
	m.StepsLeft = b - 1
	fj = Fn4491(m, bw)
	a = m.M
	b = m.StepsLeft
	cy = fj + 12
	fk = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = cy
	cA = fk
	goto bj
bl:
	m.StepsLeft = b - 1
	Fn9378(m, g, aC, 0, by)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		bz = bx
		bA = by
		bB = aC
		bC = aD
		bD = 2
		goto e
	}
	goto bm
bn:
	fo = *(*int32)(unsafe.Add(a, uint32(g)))
	cB = fo
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(g))) = I & -3145729
	goto k
ad:
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = 127
	cE = int32(uint32(fB)>>22) & cD
	aG = base.B2i32(cE != cD)
	aH = cE
	goto ae
af:
	cF = fC
	goto ag
ah:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(j == 6) != 0 {
		goto bs
	}
	cG = aH
bt:
	aI = cG
	goto ai
bs:
	m.StepsLeft = b - 1
	fE = Fn4484(m, c)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		o = aG
		p = aH
		q = k
		r = H
		s = ax
		t = z
		u = A
		v = l
		w = n
		x = 6
		goto a
	}
	cG = fE
	goto bt
aj:
	cH = 0
	if aI < cH {
		bE = cH
		goto l
	}
	cI = aI & 16777215
	fH = *(*int32)(unsafe.Add(a, _consts[20]))
	if fH <= cI {
		bE = 0
		goto l
	}
	fI = *(*int32)(unsafe.Add(a, uint32(cI<<4)+uint32(_consts[21])))
	bE = fI
l:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fJ&32 != 0 {
		goto bu
	}
	bF = k
bv:
	cJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = fM
	ac = bF
	aK = cJ
	aL = fL
	ad = bE
	aM = bF + cJ
	aN = d + 16
	goto ak
bu:
	fK = *(*int32)(unsafe.Add(a, uint32(k)))
	bF = fK
	goto bv
al:
	m.StepsLeft = b - 1
	fO = Fn9746(m, ac, aM, ad, aN, aL, aJ)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		o = aJ
		p = ac
		q = aK
		r = aL
		s = ad
		t = aM
		u = aN
		v = l
		w = n
		x = 7
		goto a
	}
	bG = fO
	goto am
ap:
	cR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aP = cR + ae
	bH = cR
	goto aq
ar:
	aQ = 0
	fT = m.G1
	if fT == 2 {
		goto bw
	}
	aR = c
	J = ae
	C = aP
	bI = aO
	cS = aQ
	cT = aQ
bx:
	f4 = m.G1
	if f4 == 2 {
		goto by
	}
	bJ = aQ
bz:
	gb = m.G1
	if gb == 0 {
		goto bA
	}
	O = cS
	cW = aQ
	af = cT
bB:
	gd = m.G1
	if gd == 0 {
		goto bC
	}
bD:
	ge = m.G1
	cX = 0
	if base.B2i32(ge == cX)|base.B2i32(bJ == cX) != 0 {
		goto bE
	}
	bK = aR
bF:
	gh = m.G1
	if gh == 0 {
		goto bG
	}
	cY = O
bH:
	cZ = bK
	P = cY
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = m.G1
	if gi != 0 {
		goto bJ
	}
	aS = af + 12
bK:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(bJ == 1) != 0 {
		goto bL
	}
	aT = aS
bM:
	gm = m.G1
	if gm == 0 {
		goto bN
	}
	bL = P
bO:
	gq = m.G1
	if gq == 0 {
		ag = bL
		goto f
	}
	c1 = bL
bP:
	gr = m.G1
	if gr == 0 {
		goto bQ
	}
	c4 = c1
bR:
	ag = c4
f:
	gt = m.G1
	if gt != 0 {
		goto bS
	}
	c5 = ag - J
bT:
	bM = c5
m:
	gu = m.G1
	if gu == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gE = m.G1
	if gE == 1 {
		o = aP
		p = ae
		q = bH
		r = cM
		s = aO
		t = cN
		u = cO
		v = cP
		w = cQ
		x = 8
		goto a
	}
	da = c9
	goto as
bw:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 24
	fX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(N)))
	fZ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	aR = fY
	J = fZ
	C = f0
	bI = f1
	cS = f2
	cT = f3
	goto bx
o:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = c8
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c6
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = c7
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = af
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 24
	c9 = 0
	goto n
by:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	bJ = ga
	goto bz
bA:
	gc = m.G0
	cU = gc - 16
	m.G0 = cU
	cV = 0
	O = cV
	cW = base.B2i32(J == cV)
	af = cU
	goto bB
bC:
	if cW != 0 {
		bM = O
		goto m
	}
	if uint32(C) <= uint32(J) {
		bM = O
		goto m
	}
	goto bD
bE:
	m.StepsLeft = b - 1
	gf = Fn9478(m, aR)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		c6 = aR
		c7 = O
		c8 = 0
		goto o
	}
	bK = gf
	goto bF
bG:
	if bK != 0 {
		c1 = O
		goto bP
	}
	cY = J
	goto bH
bJ:
	aS = cZ
	goto bK
bL:
	m.StepsLeft = b - 1
	gk = Fn4530(m, P, C, aS, bI)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gl = m.G1
	if gl == c0 {
		c6 = aS
		c7 = P
		c8 = c0
		goto o
	}
	aT = gk
	goto bM
bN:
	if uint32(aT-9) < 5 {
		goto p
	}
	if aT == 0 {
		goto p
	}
	if aT != 32 {
		ag = P
		goto f
	}
p:
	gn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aU = P + gn
	gp = base.B2i32(uint32(aU) < uint32(C))
	if uint32(aU) < uint32(C) {
		cZ = gp
		P = aU
		goto bI
	}
	bL = aU
	goto bO
bQ:
	aV = J
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if c2 != 0 {
		goto bW
	}
bX:
	c3 = aV + 1
	if c3 != C {
		aV = c3
		goto bV
	}
	c4 = C
	goto bR
bW:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[92]))))
	if gs == 0 {
		ag = aV
		goto f
	}
	goto bX
bS:
	c5 = ag
	goto bT
bU:
	m.G0 = af + 16
	c9 = bM
	goto n
at:
	if aW <= 0 {
		goto bY
	}
	aY = db - aW
	if aY != 0 {
		goto bZ
	}
b0:
	dd = 12
	*(*int32)(unsafe.Add(a, uint32(c+dd))) = aY
	bN = *(*int32)(unsafe.Add(a, uint32(dc+dd)))
	de = aX + aY
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(gG)
	if bN < 2 {
		goto q
	}
	if bN == 0 {
		goto q
	}
	base.MemoryFill(m, de, int32(0), bN)
q:
	if K <= 0 {
		aZ = c
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if df&3145728 == 1048576 {
		aZ = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = df & -3145729
	aZ = c
g:
	m.G0 = d + 288
	m.StepsLeft = b
	return aZ
bY:
	aZ = 2
	goto g
bZ:
	base.MemoryCopy(m, aX, aW+aX, aY)
	goto b0
}
func Fn9673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, cF, cG, cH, cI, cJ, e, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, I, K, c, aJ, bt, Z, bu, aa, L, N, O, P, cW int32
	var cX, cY, cZ, c0, c1, c2, j, c3, bv, bw, d, aK, c4, bx, Q, c5 int32
	var c6, c7, c8, c9, R, da, db, dc, dd, de, f, by, bz, aL, aM, df int32
	var dg, dh, di, dj, dk, dl, ab, dm, bA, ac, ad, dn, bB, do, bC, dp int32
	var dq, y, dr, ae, aN, af, ag, ds, bD, bE, ah, ai, dt, bF, du, dv int32
	var bG, dw, bH, aO, dx, dy, bI, dz, bJ, bK, aP, aQ, dA, dB, dC, dD int32
	var bL, C, dE, bM, aR, aS, aT, aU, aV, dF, dG, dH, dI, dJ, dK, S int32
	var dL, dM, dN, dO, dP, dQ, bN, bO, aj, ak, dR, bP, dS, dT, bQ, dU int32
	var bR, al, dV, bS, bT, dW, dX, aW, aX, dY, dZ, bU, aY, am, k, aZ int32
	var d0, a0, bV, D, bW, bX, E, a1, a2, a3, a4, d1, a5, F, an, d2 int32
	var bY, bZ, b0, a6, a7, d3, d4, d5, a8, d6, J, a9, d7, z, A, l int32
	var n, d8, d9, ea, G, eb, ec, ed, b1, ao, b2, ba, bb, ap, ee, T int32
	var ef, eg, eh, ei, ej, U, ek, el, em, en, eo, g, b3, b4, bc, bd int32
	var ep, eq, er, es, et, eu, ev, aq, ew, b5, ar, as, ex, b6, ey, b7 int32
	var ez, eA, B, eB, at, be, au, av, eC, b8, b9, aw, ax, eD, ca, eE int32
	var eF, cb, eG, cc, bf, eH, eI, cd, eJ, ce, cf, bg, bh, eK, eL, eM int32
	var eN, cg, H, eO, ch, bi, bj, bk, bl, bm, eP, eQ, eR, eS, eT, eU int32
	var V, eV, eW, eX, eY, eZ, e0, ci, cj, ay, az, e1, ck, e2, e3, e4 int32
	var cl, aA, e5, cm, cn, e6, e7, bn, e8, e9, bo, co, fa, fb, aB, W int32
	var aC, aD, X, aE, aF, fc, fd, fe, bp, ff, cp, Y, cq, cr, aG, cs int32
	var ct, cu, cv, fg, cw, aH, bq, fh, fi, fj, cx, br, cy, cz, cA, fk int32
	var cB, cC, bs, cD, fl, cE, aI, o, p, q, r, s, t, u, v, w int32
	var x, fm, fn, fo, fp, fq, fr, h, fs, ft, fu int32
	i = 0
	cF = m.G1
	if cF == 2 {
		goto m
	}
	I = l0
	K = l1
	c = l2
	aJ = i
	bt = i
	Z = i
	bu = i
	aa = i
	L = i
	N = i
	O = i
	P = i
n:
	cW = m.G1
	if cW == 2 {
		goto o
	}
	j = i
p:
	c3 = m.G1
	if c3 == 0 {
		goto q
	}
	d = bt
	aK = bu
r:
	c4 = m.G1
	bx = 0
	if base.B2i32(c4 == bx)|base.B2i32(j == bx) != 0 {
		goto s
	}
t:
	dP = m.G1
	if dP == 0 {
		goto u
	}
	aj = aJ
	ak = aK
v:
	dR = m.G1
	if ak != 0 {
		goto w
	}
	bP = 1
x:
	if bP != 0 {
		goto y
	}
	al = aj
z:
	dV = m.G1
	if dV == 0 {
		goto A
	}
	aY = al
	am = Z
	k = ak
	aZ = aa
B:
	d0 = m.G1
	if d0 == 0 {
		goto C
	}
	bV = aZ
D:
	D = K
	bW = aY
	bX = am
	E = bV
	a1 = L
	a2 = N
	a3 = O
	a4 = P
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = m.G1
	if d1 == 0 {
		goto F
	}
	F = bW
	an = bX
G:
	d2 = m.G1
	if d2 == 0 {
		goto H
	}
	a7 = an
I:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(j == 2) != 0 {
		goto J
	}
	a8 = F
K:
	d6 = m.G1
	if d6 == 0 {
		goto L
	}
M:
	J = a8
	a9 = a7
N:
	d7 = m.G1
	if d7 == 0 {
		goto O
	}
	z = a1
	A = a2
	l = a3
	n = a4
P:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(j == 3) != 0 {
		goto Q
	}
	G = a9
R:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(j == 4) != 0 {
		goto S
	}
T:
	ed = m.G1
	if ed == 0 {
		goto U
	}
	ba = D
	bb = J
	ap = E
V:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
X:
	eZ = m.G1
	if eZ == 0 {
		goto Y
	}
	ay = ba
	az = bb
Z:
	e1 = m.G1
	if ay != 0 {
		goto aa
	}
	ck = 1
ab:
	if ck != 0 {
		goto ac
	}
	aA = az
ad:
	e5 = m.G1
	if e5 == 0 {
		goto ae
	}
	aB = ay
	W = aA
	aC = G
	aD = k
	X = ap
	aE = z
	aF = A
af:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(j == 7) != 0 {
		goto ag
	}
	bp = aB
ah:
	ff = m.G1
	if ff == 0 {
		br = bp
		cy = W
		cz = aD
		cA = X
		goto ai
	}
	cp = bp
	Y = W
	cq = aC
	cr = aD
	aG = X
	cs = aE
	ct = aF
	cu = l
	cv = n
aj:
	fg = m.G1
	if fg == 0 {
		goto ak
	}
	aH = cp
	bq = cr
al:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(j == 8) != 0 {
		goto am
	}
	cx = aH
an:
	br = cx
	cy = Y
	cz = bq
	cA = aG
ai:
	fk = m.G1
	if fk == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 48
	cJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = cK
	K = cV
	c = cL
	aJ = cM
	bt = cN
	Z = cP
	bu = cO
	aa = cQ
	L = cR
	N = cS
	O = cT
	P = cU
	goto n
a:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = x
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = w
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 48
	m.StepsLeft = b
	return 0
o:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	j = c2
	goto p
q:
	bv = m.G0
	bw = bv - 288
	m.G0 = bw
	d = bw
	aK = bv
	goto r
s:
	Q = 0
	c5 = m.G1
	if c5 == 2 {
		goto ap
	}
	f = c
	by = Q
	bz = Q
	aL = Q
	aM = Q
aq:
	df = m.G1
	if df == 2 {
		goto ar
	}
	ab = Q
as:
	dm = m.G1
	if dm == 0 {
		goto at
	}
	ac = by
	ad = bz
au:
	dn = m.G1
	if ad != 0 {
		goto av
	}
	bB = 1
aw:
	if bB == 0 {
		C = ac
		goto b
	}
	do = m.G1
	bC = 0
	if base.B2i32(do == bC)|base.B2i32(ab == bC) != 0 {
		goto ax
	}
ay:
	dq = m.G1
	if dq == 0 {
		goto az
	}
	ae = ac
	aN = ad
	af = aL
	ag = aM
aA:
	ds = m.G1
	if ds == 0 {
		goto aB
	}
	ah = ae
	ai = aN
aC:
	dt = m.G1
	if ai != 0 {
		goto aD
	}
	bF = 1
aE:
	if bF != 0 {
		goto aF
	}
	aO = ah
aG:
	dx = m.G1
	if dx == 0 {
		goto aH
	}
	bJ = aO
	bK = ai
aI:
	aP = bJ
	aQ = bK
aJ:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(ab == 2) != 0 {
		goto aK
	}
aL:
	dC = m.G1
	if dC == 0 {
		goto aM
	}
	bL = aP
aN:
	C = bL
b:
	dE = m.G1
	bM = 3145728
	if base.B2i32(dE == 0)&base.B2i32(C&bM == bM) != 0 {
		goto aO
	}
g:
	dO = m.G1
	if dO == 1 {
		o = K
		p = aJ
		q = Z
		r = aK
		s = aa
		t = L
		u = N
		v = O
		w = P
		x = 0
		goto a
	}
	goto t
ap:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 20
	c9 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	db = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(R)+16))
	de = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = da
	by = de
	bz = db
	aL = dc
	aM = dd
	goto aq
d:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aV
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aU
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 20
	goto g
ar:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ab = dl
	goto as
at:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = bA
	ad = base.B2i32(bA&1074288640 == 0)
	goto au
av:
	bB = dn
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn9394(m, f)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		aR = ac
		aS = ad
		aT = aL
		aU = aM
		aV = 0
		goto d
	}
	goto ay
az:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y&8192 == 0 {
		C = y
		goto b
	}
	if f == 0 {
		C = y
		goto b
	}
	if f&3 != 0 {
		C = y
		goto b
	}
	if y&1073745920 == 0 {
		C = y
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ae = y
	aN = 1
	af = dr
	ag = base.B2i32(uint32(y&532676608) < 12582912)
	goto aA
aB:
	if ag != 0 {
		aP = ae
		aQ = aN
		goto aJ
	}
	bD = 127
	bE = int32(uint32(ae)>>22) & bD
	ah = bE
	ai = base.B2i32(bE != bD)
	goto aC
aD:
	bF = dt
	goto aE
aF:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(ab == 1) != 0 {
		goto aP
	}
	bH = ah
aQ:
	aO = bH
	goto aG
aP:
	m.StepsLeft = b - 1
	dv = Fn4484(m, f)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dw = m.G1
	if dw == bG {
		aR = ah
		aS = ai
		aT = af
		aU = ag
		aV = bG
		goto d
	}
	bH = dv
	goto aQ
aH:
	m.StepsLeft = b - 1
	dy = Fn4491(m, aO)
	a = m.M
	b = m.StepsLeft
	bI = dy + 12
	dz = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = bI
	bK = dz
	goto aI
aK:
	m.StepsLeft = b - 1
	Fn9378(m, f, af, 0, aQ)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		aR = aP
		aS = aQ
		aT = af
		aU = ag
		aV = 2
		goto d
	}
	goto aL
aM:
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = dD
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(f))) = C & -3145729
	goto g
u:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = 127
	bO = int32(uint32(dQ)>>22) & bN
	aj = bO
	ak = base.B2i32(bO != bN)
	goto v
w:
	bP = dR
	goto x
y:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(j == 1) != 0 {
		goto aR
	}
	bR = aj
aS:
	al = bR
	goto z
aR:
	m.StepsLeft = b - 1
	dT = Fn4484(m, c)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	dU = m.G1
	if dU == bQ {
		o = K
		p = aj
		q = Z
		r = ak
		s = aa
		t = L
		u = N
		v = O
		w = P
		x = bQ
		goto a
	}
	bR = dT
	goto aS
A:
	bS = 0
	if al < bS {
		aW = bS
		goto h
	}
	bT = al & 16777215
	dW = *(*int32)(unsafe.Add(a, _consts[20]))
	if dW <= bT {
		aW = 0
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bT<<4)+uint32(_consts[21])))
	aW = dX
h:
	aX = c + 16
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dY&32 != 0 {
		goto aT
	}
	bU = aX
aU:
	aY = bU
	am = base.B2i32(I <= 0)
	k = aX
	aZ = aW
	goto B
aT:
	dZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	bU = dZ
	goto aU
C:
	if am != 0 {
		cp = K
		Y = aY
		cq = am
		cr = k
		aG = aZ
		cs = L
		ct = N
		cu = O
		cv = P
		goto aj
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a0
	bV = a0
	goto D
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = a5
	F = a5
	an = base.B2i32(a5 == 0)
	goto G
H:
	if an != 0 {
		a6 = an
		goto i
	}
	bY = F & 3
	if bY != 0 {
		a6 = bY
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(F)))
	b0 = base.B2i32(bZ&31 == 5)
	if bZ&31 == 5 {
		J = F
		a9 = b0
		goto N
	}
	a6 = b0
i:
	a7 = a6
	goto I
J:
	m.StepsLeft = b - 1
	d4 = Fn7537(m, F, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		o = D
		p = F
		q = a7
		r = k
		s = E
		t = a1
		u = a2
		v = a3
		w = a4
		x = 2
		goto a
	}
	a8 = d4
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = a8
	goto M
O:
	z = d + 12
	A = d + 8
	l = base.B2i32(E == 0)
	n = d + 16
	goto P
Q:
	m.StepsLeft = b - 1
	d9 = Fn4521(m, c, J)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		o = D
		p = J
		q = a9
		r = k
		s = E
		t = z
		u = A
		v = l
		w = n
		x = 3
		goto a
	}
	G = d9
	goto R
S:
	m.StepsLeft = b - 1
	Fn9745(m, J, n, l, z, A, G)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		o = D
		p = J
		q = G
		r = k
		s = E
		t = z
		u = A
		v = l
		w = n
		x = 4
		goto a
	}
	goto T
U:
	b1 = D + 4
	ao = E + 1
	b2 = base.B2i32(ao != I)
	if ao != I {
		D = b1
		bW = b2
		bX = G
		E = ao
		a1 = z
		a2 = A
		a3 = l
		a4 = n
		goto E
	}
	ba = b1
	bb = b2
	ap = ao
	goto V
W:
	T = 0
	ef = m.G1
	if ef == 2 {
		goto aV
	}
	g = c
	b3 = T
	b4 = T
	bc = T
	bd = T
aW:
	ep = m.G1
	if ep == 2 {
		goto aX
	}
	aq = T
aY:
	ew = m.G1
	if ew == 0 {
		goto aZ
	}
	ar = b3
	as = b4
a0:
	ex = m.G1
	if as != 0 {
		goto a1
	}
	b6 = 1
a2:
	if b6 == 0 {
		H = ar
		goto c
	}
	ey = m.G1
	b7 = 0
	if base.B2i32(ey == b7)|base.B2i32(aq == b7) != 0 {
		goto a3
	}
a4:
	eA = m.G1
	if eA == 0 {
		goto a5
	}
	at = ar
	be = as
	au = bc
	av = bd
a6:
	eC = m.G1
	if eC == 0 {
		goto a7
	}
	aw = at
	ax = be
a8:
	eD = m.G1
	if ax != 0 {
		goto a9
	}
	ca = 1
ba:
	if ca != 0 {
		goto bb
	}
	bf = aw
bc:
	eH = m.G1
	if eH == 0 {
		goto bd
	}
	ce = bf
	cf = ax
be:
	bg = ce
	bh = cf
bf:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aq == 2) != 0 {
		goto bg
	}
bh:
	eM = m.G1
	if eM == 0 {
		goto bi
	}
	cg = bg
bj:
	H = cg
c:
	eO = m.G1
	ch = 3145728
	if base.B2i32(eO == 0)&base.B2i32(H&ch == ch) != 0 {
		goto bk
	}
j:
	eY = m.G1
	if eY == 1 {
		o = ba
		p = bb
		q = G
		r = k
		s = ap
		t = z
		u = A
		v = l
		w = n
		x = 5
		goto a
	}
	goto X
aV:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 20
	ej = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	el = *(*int32)(unsafe.Add(a, uint32(U)+8))
	em = *(*int32)(unsafe.Add(a, uint32(U)+12))
	en = *(*int32)(unsafe.Add(a, uint32(U)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g = ek
	b3 = eo
	b4 = el
	bc = em
	bd = en
	goto aW
e:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bm
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(V))) = g
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bl
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 20
	goto j
aX:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	aq = ev
	goto aY
aZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = b5
	as = base.B2i32(b5&1074288640 == 0)
	goto a0
a1:
	b6 = ex
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn9394(m, g)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		bi = ar
		bj = as
		bk = bc
		bl = bd
		bm = 0
		goto e
	}
	goto a4
a5:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B&8192 == 0 {
		H = B
		goto c
	}
	if g == 0 {
		H = B
		goto c
	}
	if g&3 != 0 {
		H = B
		goto c
	}
	if B&1073745920 == 0 {
		H = B
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g+12)))
	at = B
	be = 1
	au = eB
	av = base.B2i32(uint32(B&532676608) < 12582912)
	goto a6
a7:
	if av != 0 {
		bg = at
		bh = be
		goto bf
	}
	b8 = 127
	b9 = int32(uint32(at)>>22) & b8
	aw = b9
	ax = base.B2i32(b9 != b8)
	goto a8
a9:
	ca = eD
	goto ba
bb:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(aq == 1) != 0 {
		goto bl
	}
	cc = aw
bm:
	bf = cc
	goto bc
bl:
	m.StepsLeft = b - 1
	eF = Fn4484(m, g)
	a = m.M
	b = m.StepsLeft
	cb = 1
	eG = m.G1
	if eG == cb {
		bi = aw
		bj = ax
		bk = au
		bl = av
		bm = cb
		goto e
	}
	cc = eF
	goto bm
bd:
	m.StepsLeft = b - 1
	eI = Fn4491(m, bf)
	a = m.M
	b = m.StepsLeft
	cd = eI + 12
	eJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = cd
	cf = eJ
	goto be
bg:
	m.StepsLeft = b - 1
	Fn9378(m, g, au, 0, bh)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		bi = bg
		bj = bh
		bk = au
		bl = av
		bm = 2
		goto e
	}
	goto bh
bi:
	eN = *(*int32)(unsafe.Add(a, uint32(g)))
	cg = eN
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(g))) = H & -3145729
	goto j
Y:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = 127
	cj = int32(uint32(e0)>>22) & ci
	ay = base.B2i32(cj != ci)
	az = cj
	goto Z
aa:
	ck = e1
	goto ab
ac:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(j == 6) != 0 {
		goto bn
	}
	cl = az
bo:
	aA = cl
	goto ad
bn:
	m.StepsLeft = b - 1
	e3 = Fn4484(m, c)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		o = ay
		p = az
		q = G
		r = k
		s = ap
		t = z
		u = A
		v = l
		w = n
		x = 6
		goto a
	}
	cl = e3
	goto bo
ae:
	cm = 0
	if aA < cm {
		bn = cm
		goto k
	}
	cn = aA & 16777215
	e6 = *(*int32)(unsafe.Add(a, _consts[20]))
	if e6 <= cn {
		bn = 0
		goto k
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cn<<4)+uint32(_consts[21])))
	bn = e7
k:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if e8&32 != 0 {
		goto bp
	}
	bo = k
bq:
	co = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = fb
	W = bo
	aC = fa
	aD = co
	X = bn
	aE = bo + co
	aF = d + 16
	goto af
bp:
	e9 = *(*int32)(unsafe.Add(a, uint32(k)))
	bo = e9
	goto bq
ag:
	m.StepsLeft = b - 1
	fd = Fn9747(m, c, W, aE, X, aF, aC, aB)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		o = aB
		p = W
		q = aC
		r = aD
		s = X
		t = aE
		u = aF
		v = l
		w = n
		x = 7
		goto a
	}
	bp = fd
	goto ah
ak:
	cw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aH = cw + Y
	bq = cw
	goto al
am:
	m.StepsLeft = b - 1
	fi = Fn9749(m, c, Y, aH, aG)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		o = aH
		p = Y
		q = cq
		r = bq
		s = aG
		t = cs
		u = ct
		v = cu
		w = cv
		x = 8
		goto a
	}
	cx = fi
	goto an
ao:
	if br <= 0 {
		goto br
	}
	cB = 12
	cC = cz - br
	*(*int32)(unsafe.Add(a, uint32(c+cB))) = cC
	bs = *(*int32)(unsafe.Add(a, uint32(cA+cB)))
	cD = cy + cC
	fl = 0
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(fl)
	if bs < 2 {
		goto l
	}
	if bs == 0 {
		goto l
	}
	base.MemoryFill(m, cD, int32(0), bs)
l:
	if I <= 0 {
		aI = c
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if cE&3145728 == 1048576 {
		aI = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cE & -3145729
	aI = c
f:
	m.G0 = d + 288
	m.StepsLeft = b
	return aI
br:
	aI = 2
	goto f
}
func Fn10410(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cu, cv, cw, cx, cy, z, cz, cA, cB, cC, cD, cE, p, F, a7 int32
	var G, H, e, cF, cG, cH, cI, cJ, cK, cL, f, cM, A, cN, cO, a8 int32
	var a9, B, ay, C, cP, I, ba, az, aA, aB, cQ, bb, cR, cS, bc, q int32
	var cT, bd, cU, J, be, d, aC, cV, bf, cW, cX, cY, cZ, c0, bg, c1 int32
	var c2, Z, bh, c3, c4, c5, c6, c7, c8, c9, bi, da, db, aD, dc, bj int32
	var dd, de, bk, df, dg, dh, di, dj, dk, dl, bl, dm, dn, do, bm, bn int32
	var dp, c, dq, bo, dr, s, t, ds, dt, du, dv, dw, dx, dy, dz, bp int32
	var bq, br, bs, aE, dA, aF, dB, dC, dD, dE, dF, aG, dG, dH, dI, K int32
	var bt, bu, dJ, dK, dL, dM, dN, dO, dP, bv, dQ, bw, dR, aa, ab, dS int32
	var bx, aH, dT, dU, u, dV, aI, by, dW, bz, bA, dX, dY, dZ, d0, d1 int32
	var d2, aJ, d3, d4, d5, bB, d6, bC, r, o, d7, d8, d9, bD, ea, eb int32
	var bE, L, N, ec, bF, ed, ac, ee, ef, eg, eh, ei, ad, ej, ek, el int32
	var em, ae, aK, aL, aM, en, eo, ep, eq, er, es, et, aN, eu, ev, af int32
	var ew, bG, bH, ex, ey, O, ez, eA, eB, eC, aO, aP, aQ, eD, eE, bI int32
	var eF, bJ, eG, bK, bL, bM, bN, bO, eH, eI, eJ, eK, eL, eM, ag, eN int32
	var eO, eP, bP, eQ, ah, eR, bQ, eS, bR, eT, bS, P, Q, eU, bT, eV int32
	var ai, eW, eX, eY, eZ, e0, aj, e1, e2, e3, e4, ak, aR, aS, aT, e5 int32
	var e6, e7, e8, e9, fa, fb, aU, fc, fd, al, fe, bU, bV, ff, fg, R int32
	var fh, fi, fj, fk, aV, aW, aX, fl, fm, bW, fn, bX, fo, bY, bZ, b0 int32
	var b1, b2, fp, fq, fr, fs, ft, fu, am, fv, fw, fx, b3, fy, an, fz int32
	var fA, b4, fB, b5, b6, S, v, ao, fC, b7, fD, w, x, fE, aY, fF int32
	var fG, fH, fI, fJ, ap, fK, fL, fM, fN, aq, aZ, b8, b9, fO, fP, fQ int32
	var fR, fS, fT, fU, ca, fV, fW, fX, a0, a1, fY, cb, fZ, f0, cc, f1 int32
	var f2, f3, f4, f5, f6, f7, ar, f8, f9, ga, cd, gb, as, gc, gd, ge int32
	var gf, gg, gh, at, T, gi, a2, gj, gk, gl, gm, gn, au, gp, gq, gr int32
	var gs, av, a3, ce, cf, gt, gu, gv, gw, gx, gy, gz, cg, gA, gB, gC int32
	var a4, a5, gD, ch, gE, gF, ci, gG, gH, gI, gJ, gK, gL, gM, aw, gN int32
	var gO, gP, cj, gQ, ax, gR, gS, ck, cl, cm, cn, gT, D, U, V, W int32
	var X, Y, gU, gV, gW, co, cp, cq, cr, cs, ct, gX, gY, a6, gZ, g0 int32
	var g1, g, h, i, j, k, l, n, g2, g3, g4, g5, g6, g7, E, g8 int32
	var g9, ha int32
	y = 0
	cu = m.G1
	if cu == 2 {
		goto l
	}
	p = l0
	F = y
	a7 = y
	G = y
	H = y
	e = y
m:
	cF = m.G1
	if cF == 2 {
		goto n
	}
	f = y
o:
	cM = m.G1
	if cM != 0 {
		goto p
	}
	A = base.B2i32(p == 0)
q:
	cN = m.G1
	if cN == 0 {
		goto r
	}
	B = F
	ay = A
	C = G
s:
	cP = m.G1
	if cP == 0 {
		goto t
	}
	aA = ay
	aB = H
u:
	cQ = m.G1
	bb = 0
	if base.B2i32(cQ == bb)|base.B2i32(f == bb) != 0 {
		goto v
	}
w:
	cS = m.G1
	if cS == 0 {
		goto x
	}
	bc = aA
	q = aB
y:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	d = p
	aC = bc
A:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	c = aC
C:
	dq = m.G1
	if dq == 0 {
		goto D
	}
	s = B
	t = C
E:
	ds = m.G1
	if ds == 0 {
		goto F
	}
	aE = s
G:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	bC = t
I:
	r = aE
	o = bC
b:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	eb = m.G1
	if eb == 0 {
		goto N
	}
	L = r
	N = o
O:
	ec = m.G1
	if L != 0 {
		goto P
	}
	bF = 1
Q:
	if bF != 0 {
		goto R
	}
	bR = L
S:
	eT = m.G1
	if eT == 0 {
		goto T
	}
	P = bR
	Q = N
U:
	eU = m.G1
	if P != 0 {
		goto V
	}
	bT = 1
W:
	if bT != 0 {
		goto X
	}
	b4 = P
Y:
	fB = m.G1
	if fB == 0 {
		goto Z
	}
	S = b4
	v = Q
	ao = q
aa:
	fC = m.G1
	if fC == 0 {
		goto ab
	}
	w = ao
	x = e
ac:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 9) != 0 {
		goto ad
	}
	as = S
ae:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(f == 10) != 0 {
		goto af
	}
ag:
	ge = m.G1
	if ge == 0 {
		goto ah
	}
	at = d
	T = as
ai:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(f == 11) != 0 {
		goto aj
	}
	ax = at
ak:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(f == 12) != 0 {
		goto al
	}
am:
	ck = ax
	cl = T
	cm = w
	cn = x
an:
	gT = m.G1
	if gT == 0 {
		goto ao
	}
	D = ck
	U = cl
	V = c
	W = v
	X = cm
	Y = cn
c:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(f == 13) != 0 {
		goto ap
	}
aq:
	gW = m.G1
	if gW == 0 {
		goto ar
	}
	co = D
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
as:
	gX = m.G1
	if gX == 0 {
		goto at
	}
	a6 = co
au:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(f == 14) != 0 {
		goto av
	}
aw:
	g1 = m.G1
	if g1 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 24
	cy = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(z)))
	cA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	p = cz
	F = cE
	a7 = cB
	G = cA
	H = cC
	e = cD
	goto m
a:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = n
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 24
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
	f = cL
	goto o
p:
	A = a7
	goto q
r:
	if A != 0 {
		D = p
		U = F
		V = A
		W = G
		X = H
		Y = e
		goto c
	}
	if p&3 != 0 {
		D = p
		U = F
		V = A
		W = G
		X = H
		Y = e
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if cO&31 != 12 {
		D = p
		U = F
		V = A
		W = G
		X = H
		Y = e
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	a9 = a8 & -2
	B = a9
	ay = a9
	C = a8
	goto s
t:
	I = ay
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = base.B2i32(I == 19479248)
	if I == 19479248 {
		bc = I
		q = ba
		goto y
	}
	az = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if az != 0 {
		I = az
		goto ay
	}
	aA = az
	aB = ba
	goto u
v:
	m.StepsLeft = b - 1
	Fn4999(m, B, 19479248)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = p
		h = B
		i = aA
		j = C
		k = aB
		l = e
		n = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bd = p + 20
	if C&1 == 0 {
		goto az
	}
	J = bd
aA:
	be = base.B2i32(J == 0)
	if J == 0 {
		co = J
		cp = B
		cq = be
		cr = C
		cs = q
		ct = e
		goto as
	}
	d = J
	aC = be
	goto A
az:
	cU = *(*int32)(unsafe.Add(a, uint32(bd)))
	J = cU
	goto aA
B:
	bf = 0
	cW = m.G1
	if cW == 2 {
		goto aB
	}
	Z = 5
	bh = bf
aC:
	c3 = m.G1
	if c3 == 2 {
		goto aD
	}
	bi = bf
aE:
	da = m.G1
	if da == 0 {
		goto aF
	}
	aD = bh
aG:
	dc = m.G1
	bj = 0
	if base.B2i32(dc == bj)|base.B2i32(bi == bj) != 0 {
		goto aH
	}
	bk = Z
aI:
	df = m.G1
	if df == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bn = 1
	dp = m.G1
	if dp == bn {
		g = d
		h = B
		i = aC
		j = C
		k = q
		l = e
		n = bn
		goto a
	}
	c = bm
	goto C
aB:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 8
	c0 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Z = c1
	bh = c2
	goto aC
aK:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = Z
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aD
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 8
	bm = 0
	goto d
aD:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bi = c9
	goto aE
aF:
	db = *(*int32)(unsafe.Add(a, _consts[49]))
	aD = db
	goto aG
aH:
	m.StepsLeft = b - 1
	dd = Fn3887(m, aD, Z)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aK
	}
	bk = dd
	goto aI
aJ:
	bm = bk
	goto d
D:
	bo = d + 72
	dr = *(*int32)(unsafe.Add(a, uint32(bo)))
	s = bo
	t = dr
	goto E
F:
	switch t {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aO
	case 4:
		goto aP
	case 5:
		goto aQ
	case 6:
		goto aR
	default:
	}
	bp = 0
	bq = base.B2i32(t+1073741824 < bp)
	if bq == bp {
		goto aS
	}
	aE = bq
	goto G
aQ:
	dz = *(*int32)(unsafe.Add(a, _consts[93]))
	r = s
	o = dz
	goto b
aP:
	dy = *(*int32)(unsafe.Add(a, _consts[94]))
	r = s
	o = dy
	goto b
aO:
	dx = *(*int32)(unsafe.Add(a, _consts[95]))
	r = s
	o = dx
	goto b
aN:
	dw = *(*int32)(unsafe.Add(a, _consts[96]))
	r = s
	o = dw
	goto b
aM:
	dv = *(*int32)(unsafe.Add(a, _consts[97]))
	r = s
	o = dv
	goto b
aR:
	du = *(*int32)(unsafe.Add(a, _consts[98]))
	r = s
	o = du
	goto b
aL:
	dt = *(*int32)(unsafe.Add(a, _consts[99]))
	r = s
	o = dt
	goto b
aS:
	br = 1
	bs = t << (uint(br) % 32)
	r = bs
	o = bs | br
	goto b
H:
	aF = 0
	dB = m.G1
	if dB == 2 {
		goto aT
	}
	K = t
	bt = aF
	bu = aF
aU:
	dJ = m.G1
	if dJ == 2 {
		goto aV
	}
	bv = aF
aW:
	dQ = m.G1
	if dQ == 0 {
		goto aX
	}
	aa = bt
	ab = bu
aY:
	dS = m.G1
	bx = 0
	if base.B2i32(dS == bx)|base.B2i32(bv == bx) != 0 {
		goto aZ
	}
	u = aa
a0:
	dV = m.G1
	if dV == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d6 = m.G1
	if d6 == 1 {
		g = d
		h = aE
		i = c
		j = t
		k = q
		l = e
		n = 2
		goto a
	}
	bC = bB
	goto I
aT:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 12
	dF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(aG)))
	dH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	K = dG
	bt = dH
	bu = dI
	goto aU
a2:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = K
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = ab
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	bB = 0
	goto e
aV:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bv = dP
	goto aW
aX:
	bw = K >> 31
	dR = *(*int32)(unsafe.Add(a, _consts[80]))
	aa = dR
	ab = bw ^ K - bw
	goto aY
aZ:
	aH = 1
	m.StepsLeft = b - 1
	dT = Fn4097(m, aa, aH, aH)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == aH {
		goto a2
	}
	u = dT
	goto a0
a1:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if aI&16384 != 0 {
		goto a3
	}
	dW = *(*int32)(unsafe.Add(a, uint32(u+16)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = ab
	bz = aI
	bA = 1
a4:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = bA
	if K < 0 {
		goto a5
	}
a6:
	bB = u
	goto e
a3:
	by = aI&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	bz = by
	bA = ab
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(u))) = bz & -8193
	goto a6
J:
	m.StepsLeft = b - 1
	Fn3904(m, c, 0, o)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		g = d
		h = r
		i = c
		j = o
		k = q
		l = e
		n = 3
		goto a
	}
	goto K
L:
	bD = 4
	m.StepsLeft = b - 1
	Fn3904(m, c, bD, 2)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		g = d
		h = r
		i = c
		j = o
		k = q
		l = e
		n = bD
		goto a
	}
	goto M
N:
	bE = *(*int32)(unsafe.Add(a, uint32(d+80)))
	L = base.B2i32(bE == 0)
	N = bE
	goto O
P:
	bF = ec
	goto Q
R:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 5) != 0 {
		goto a7
	}
	ah = L
a8:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(f == 6) != 0 {
		goto a9
	}
ba:
	bR = ah
	goto S
a7:
	ac = 0
	ee = m.G1
	if ee == 2 {
		goto bb
	}
	ae = N
	aK = ac
	aL = ac
	aM = ac
bc:
	en = m.G1
	if en == 2 {
		goto bd
	}
	aN = ac
be:
	eu = m.G1
	if eu == 0 {
		goto bf
	}
	af = ae
bg:
	ew = m.G1
	bG = 0
	if base.B2i32(ew == bG)|base.B2i32(aN == bG) != 0 {
		goto bh
	}
bi:
	ey = m.G1
	if ey == 0 {
		goto bj
	}
	O = af
bk:
	ez = m.G1
	if ez == 0 {
		goto bl
	}
	aO = aK
	aP = aL
	aQ = aM
bm:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(aN == 1) != 0 {
		goto bn
	}
	bJ = O
bo:
	eG = m.G1
	if eG == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eQ = m.G1
	if eQ == 1 {
		g = d
		h = L
		i = c
		j = N
		k = q
		l = e
		n = 5
		goto a
	}
	ah = bP
	goto a8
bb:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(ad)))
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	em = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = ej
	aK = em
	aL = ek
	aM = el
	goto bc
g:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bO
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bK
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bL
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	bP = 0
	goto f
bd:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aN = et
	goto be
bf:
	if ae != 0 {
		O = ae
		goto bk
	}
	ev = *(*int32)(unsafe.Add(a, _consts[31]))
	af = ev
	goto bg
bh:
	bH = 0
	m.StepsLeft = b - 1
	Fn4959(m, af, 16846072, bH)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bK = af
		bL = aK
		bM = aL
		bN = aM
		bO = bH
		goto g
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	eA = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	eB = Fn12576(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eC = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	aO = eB
	aP = eC
	aQ = eA
	goto bm
bn:
	m.StepsLeft = b - 1
	eE = Fn9388(m, aQ, O, aO, aP)
	a = m.M
	b = m.StepsLeft
	bI = 1
	eF = m.G1
	if eF == bI {
		bK = O
		bL = aO
		bM = aP
		bN = aQ
		bO = bI
		goto g
	}
	bJ = eE
	goto bo
bp:
	bP = bJ
	goto f
a9:
	bQ = 1
	m.StepsLeft = b - 1
	Fn3904(m, c, bQ, ah)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == bQ {
		g = d
		h = ah
		i = c
		j = N
		k = q
		l = e
		n = 6
		goto a
	}
	goto ba
T:
	bS = *(*int32)(unsafe.Add(a, uint32(d+84)))
	P = base.B2i32(bS == 0)
	Q = bS
	goto U
V:
	bT = eU
	goto W
X:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 7) != 0 {
		goto bq
	}
	an = P
br:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(f == 8) != 0 {
		goto bs
	}
bt:
	b4 = an
	goto Y
bq:
	ai = 0
	eW = m.G1
	if eW == 2 {
		goto bu
	}
	ak = Q
	aR = ai
	aS = ai
	aT = ai
bv:
	e5 = m.G1
	if e5 == 2 {
		goto bw
	}
	aU = ai
bx:
	fc = m.G1
	if fc == 0 {
		goto by
	}
	al = ak
bz:
	fe = m.G1
	bU = 0
	if base.B2i32(fe == bU)|base.B2i32(aU == bU) != 0 {
		goto bA
	}
bB:
	fg = m.G1
	if fg == 0 {
		goto bC
	}
	R = al
bD:
	fh = m.G1
	if fh == 0 {
		goto bE
	}
	aV = aR
	aW = aS
	aX = aT
bF:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(aU == 1) != 0 {
		goto bG
	}
	bX = R
bH:
	fo = m.G1
	if fo == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fy = m.G1
	if fy == 1 {
		g = d
		h = P
		i = c
		j = Q
		k = q
		l = e
		n = 7
		goto a
	}
	an = b3
	goto br
bu:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 16
	e0 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = e1
	aR = e4
	aS = e2
	aT = e3
	goto bv
i:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = b2
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bY
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bZ
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 16
	b3 = 0
	goto h
bw:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	aU = fb
	goto bx
by:
	if ak != 0 {
		R = ak
		goto bD
	}
	fd = *(*int32)(unsafe.Add(a, _consts[31]))
	al = fd
	goto bz
bA:
	bV = 0
	m.StepsLeft = b - 1
	Fn4959(m, al, 16846072, bV)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		bY = al
		bZ = aR
		b0 = aS
		b1 = aT
		b2 = bV
		goto i
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	fi = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	fj = Fn12576(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fk = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	aV = fj
	aW = fk
	aX = fi
	goto bF
bG:
	m.StepsLeft = b - 1
	fm = Fn9388(m, aX, R, aV, aW)
	a = m.M
	b = m.StepsLeft
	bW = 1
	fn = m.G1
	if fn == bW {
		bY = R
		bZ = aV
		b0 = aW
		b1 = aX
		b2 = bW
		goto i
	}
	bX = fm
	goto bH
bI:
	b3 = bX
	goto h
bs:
	m.StepsLeft = b - 1
	Fn3904(m, c, 2, an)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		g = d
		h = an
		i = c
		j = Q
		k = q
		l = e
		n = 8
		goto a
	}
	goto bt
Z:
	b5 = d + 88
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	S = b6
	v = b5
	ao = base.B2i32(b6 == 0)
	goto aa
ab:
	if ao != 0 {
		ck = d
		cl = S
		cm = ao
		cn = e
		goto an
	}
	b7 = d + 92
	fD = *(*int32)(unsafe.Add(a, uint32(b7)))
	w = b7
	x = fD
	goto ac
ad:
	aY = 0
	fF = m.G1
	if fF == 2 {
		goto bJ
	}
	aq = S
	aZ = x
	b8 = aY
	b9 = aY
bK:
	fO = m.G1
	if fO == 2 {
		goto bL
	}
	ca = aY
bM:
	fV = m.G1
	if fV == 0 {
		goto bN
	}
	a0 = b8
	a1 = b9
bO:
	fY = m.G1
	cb = 0
	if base.B2i32(fY == cb)|base.B2i32(ca == cb) != 0 {
		goto bP
	}
	cc = aq
bQ:
	f1 = m.G1
	if f1 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gb = m.G1
	if gb == 1 {
		g = d
		h = S
		i = c
		j = v
		k = w
		l = x
		n = 9
		goto a
	}
	as = cd
	goto ae
bJ:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 16
	fJ = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(ap)))
	fL = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = fK
	aZ = fL
	b8 = fN
	b9 = fM
	goto bK
bS:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = 0
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 16
	cd = 0
	goto j
bL:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ca = fU
	goto bM
bN:
	fW = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	fX = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	a0 = fW
	a1 = fX
	goto bO
bP:
	m.StepsLeft = b - 1
	fZ = Fn9388(m, a0, aq, aZ, a1)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto bS
	}
	cc = fZ
	goto bQ
bR:
	cd = cc
	goto j
af:
	m.StepsLeft = b - 1
	Fn3904(m, c, 3, as)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		g = d
		h = as
		i = c
		j = v
		k = w
		l = x
		n = 10
		goto a
	}
	goto ag
ah:
	gf = *(*int32)(unsafe.Add(a, uint32(v)))
	gg = *(*int32)(unsafe.Add(a, uint32(w)))
	gh = *(*int32)(unsafe.Add(a, uint32(d+96)))
	at = gh
	T = gf + gg
	goto ai
aj:
	a2 = 0
	gj = m.G1
	if gj == 2 {
		goto bT
	}
	av = T
	a3 = at
	ce = a2
	cf = a2
bU:
	gt = m.G1
	if gt == 2 {
		goto bV
	}
	cg = a2
bW:
	gA = m.G1
	if gA == 0 {
		goto bX
	}
	a4 = ce
	a5 = cf
bY:
	gD = m.G1
	ch = 0
	if base.B2i32(gD == ch)|base.B2i32(cg == ch) != 0 {
		goto bZ
	}
	ci = av
b0:
	gG = m.G1
	if gG == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gQ = m.G1
	if gQ == 1 {
		g = at
		h = T
		i = c
		j = v
		k = w
		l = x
		n = 11
		goto a
	}
	ax = cj
	goto ak
bT:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 16
	gn = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(au)))
	gq = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = gp
	a3 = gq
	ce = gs
	cf = gr
	goto bU
b2:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a4
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 16
	cj = 0
	goto k
bV:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	cg = gz
	goto bW
bX:
	gB = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	gC = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	a4 = gB
	a5 = gC
	goto bY
bZ:
	m.StepsLeft = b - 1
	gE = Fn9388(m, a4, av, a3, a5)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto b2
	}
	ci = gE
	goto b0
b1:
	cj = ci
	goto k
al:
	m.StepsLeft = b - 1
	Fn3904(m, c, 4, ax)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		g = ax
		h = T
		i = c
		j = v
		k = w
		l = x
		n = 12
		goto a
	}
	goto am
ao:
	m.StepsLeft = b
	return c
ap:
	m.StepsLeft = b - 1
	Fn5000(m, D, 16783904)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		g = D
		h = U
		i = V
		j = W
		k = X
		l = Y
		n = 13
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	gY = *(*int32)(unsafe.Add(a, _consts[61]))
	a6 = gY
	goto au
av:
	m.StepsLeft = b - 1
	Fn4959(m, a6, 16826297, 0)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		g = a6
		h = cp
		i = cq
		j = cr
		k = cs
		l = ct
		n = 14
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cQ, cR, cS, cT, cU, g, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, e, c, z, ae, af, bK, L, bL, N, O, c5, c6, c7, c8, c9 int32
	var da, db, i, dc, dd, ag, ah, A, de, bM, df, dg, aY, dh, aZ, a0 int32
	var a1, a2, ai, di, dj, bN, dk, aj, dl, dm, ak, bO, d, bP, al, P int32
	var am, F, dn, an, do, dp, dq, a3, dr, ds, a4, dt, ao, Q, du, a5 int32
	var a6, bQ, bR, a7, G, dv, a8, dw, dx, dy, dz, dA, bS, dB, dC, bT int32
	var bU, dD, dE, dF, dG, dH, dI, dJ, bV, dK, dL, bW, dM, ap, aq, dN int32
	var dO, bX, ar, dP, bY, dQ, dR, bZ, a9, dS, dT, dU, dV, dW, dX, dY int32
	var b0, dZ, d0, d1, b1, d2, l, d3, d4, b2, d5, b3, H, as, d6, at int32
	var d7, d8, R, au, S, d9, ea, eb, av, ec, b4, ed, b5, b6, I, aw int32
	var ax, ay, b7, ee, b8, az, aA, aB, aC, aD, ef, ba, b9, ca, bb, f int32
	var T, U, V, eg, W, eh, ei, ej, aE, B, ek, aF, el, em, en, eo int32
	var ep, X, eq, er, es, et, eu, j, k, cb, cc, cd, ev, ew, ex, ey int32
	var ez, eA, eB, aG, eC, eD, ce, C, bc, eE, eF, eG, bd, eH, eI, be int32
	var eJ, eK, eL, aH, bf, bg, eM, cf, eN, eO, aI, eP, eQ, aJ, eR, eS int32
	var cg, eT, bh, eU, eV, eW, eX, eY, bi, bj, bk, eZ, e0, e1, e2, e3 int32
	var e4, Y, e5, e6, e7, e8, e9, fa, fb, D, fc, ch, fd, bl, bm, ci int32
	var cj, ck, fe, cl, cm, aK, bn, ff, fg, cn, aL, fh, fi, fj, fk, fl int32
	var fm, bo, fn, fo, fp, aM, bp, bq, fq, fr, fs, ft, fu, fv, fw, br int32
	var fx, co, fy, fz, bs, fA, cp, fB, fC, cq, cr, fD, fE, fF, fG, fH int32
	var fI, bt, fJ, fK, fL, fM, fN, cs, bu, bv, bw, fO, fP, bx, ct, cu int32
	var fQ, fR, cv, cw, cx, by, aN, aO, aP, fS, bz, fT, fU, fV, fW, fX int32
	var Z, fY, fZ, f0, f1, f2, aQ, aR, aS, cy, cz, f3, f4, f5, f6, f7 int32
	var f8, f9, bA, ga, gb, aT, E, aU, gc, cA, gd, ge, bB, gf, gg, gh int32
	var cB, cC, bC, bD, gi, cD, gj, gk, gl, cE, cF, cG, cH, gm, gn, gp int32
	var gq, gr, gs, aa, gt, gu, gv, gw, aV, ab, aW, ac, gx, cI, bE, J int32
	var gy, gz, gA, gB, bF, bG, cJ, cK, gC, gD, gE, gF, bH, cL, cM, gG int32
	var gH, cN, gI, gJ, gK, gL, n, o, p, q, r, s, t, u, v, gM int32
	var gN, gO, gP, gQ, gR, h, gS, gT, gU int32
	var gV, w, K, ad, cO, bI, aX, bJ, gW, cP, x int64
	_ = gJ
	y = 0
	cQ = m.G1
	if cQ == 2 {
		goto u
	}
	e = l0
	c = l1
	z = l2
	ae = y
	af = y
	bK = y
	L = y
	bL = y
	N = y
	O = y
	w = 0
v:
	c5 = m.G1
	if c5 == 2 {
		goto w
	}
	i = y
x:
	dc = m.G1
	if dc == 0 {
		goto y
	}
	ah = bK
	A = bL
z:
	de = m.G1
	bM = 0
	if base.B2i32(de == bM)|base.B2i32(i == bM) != 0 {
		goto A
	}
	aY = ah
B:
	dh = m.G1
	if dh == 0 {
		goto C
	}
	a2 = ae
	ai = aY
D:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
	aj = a2
F:
	dl = m.G1
	dm = m.G1
	if dm != 0 {
		goto G
	}
	ak = base.B2i32(aj == 0)
H:
	if ak != 0 {
		goto I
	}
	bO = 1
J:
	if bO != 0 {
		goto K
	}
	ca = aj
	bb = ak
	f = ai
	T = L
	U = N
	V = O
L:
	eg = m.G1
	if eg != 0 {
		goto M
	}
	W = base.B2i32(f == 0)
N:
	eh = m.G1
	if eh == 0 {
		goto O
	}
	aE = e
	B = bb
P:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(i == 5) != 0 {
		goto Q
	}
R:
	e9 = m.G1
	if e9 == 0 {
		goto S
	}
	aK = aE
	bn = B
T:
	ff = m.G1
	if ff == 0 {
		goto U
	}
	aL = c
V:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(i == 6) != 0 {
		goto W
	}
X:
	fN = m.G1
	if fN == 0 {
		goto Y
	}
	cs = aK
	bu = aL
	bv = W
	bw = bn
	ad = w
Z:
	fO = m.G1
	if fO == 0 {
		goto aa
	}
	cx = cs
ab:
	by = cx
	aN = bu
	aO = bv
	aP = bw
	bI = ad
ac:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(i == 7) != 0 {
		goto ad
	}
ae:
	aV = by
	ab = aN
	aW = aO
	ac = aP
	aX = bI
c:
	gx = m.G1
	if gx == 0 {
		goto af
	}
	bE = aV
	J = aW
ag:
	gy = m.G1
	if gy == 0 {
		goto ah
	}
	cP = aX
ai:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(i == 8) != 0 {
		goto aj
	}
b:
	gL = m.G1
	if gL == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 48
	cU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	gV = *(*int64)(unsafe.Add(a, uint32(g)+40))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = cV
	c = c4
	z = cW
	ae = cX
	af = cY
	bK = cZ
	L = c1
	bL = c0
	N = c2
	O = c3
	w = gV
	goto v
a:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = v
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = x
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 48
	m.StepsLeft = b
	return 0
w:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	i = db
	goto x
y:
	dd = m.G0
	ag = dd - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 10
	ah = ag + 8
	A = ag
	goto z
A:
	m.StepsLeft = b - 1
	df = Fn10647(m, e, c, ah)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		n = e
		o = c
		p = ae
		q = af
		r = ah
		s = L
		t = N
		u = O
		x = w
		v = 0
		goto a
	}
	aY = df
	goto B
C:
	if aY == 0 {
		goto al
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aZ != 0 {
		a0 = aZ
		a1 = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	a0 = aZ
	a1 = e
g:
	a2 = a0
	ai = a1
	goto D
al:
	a0 = ae
	a1 = 0
	goto g
E:
	m.StepsLeft = b - 1
	dj = Fn10648(m, e)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dk = m.G1
	if dk == bN {
		n = e
		o = c
		p = a2
		q = af
		r = ai
		s = L
		t = N
		u = O
		x = w
		v = bN
		goto a
	}
	aj = dj
	goto F
G:
	ak = af
	goto H
I:
	bO = dl
	goto J
K:
	d = aj
	bP = ak
	al = ai
	P = L
	am = N
	F = O
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = m.G1
	if dn != 0 {
		goto an
	}
	an = A + 8
ao:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 2) != 0 {
		goto ap
	}
	a3 = an
aq:
	dr = m.G1
	if dr == 0 {
		goto ar
	}
	ao = a3
	Q = al
as:
	du = m.G1
	if du == 0 {
		goto at
	}
	a7 = ao
	G = am
au:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 3) != 0 {
		goto av
	}
	l = P
aw:
	d3 = m.G1
	if d3 == 0 {
		goto ax
	}
	H = a7
	as = F
ay:
	d6 = m.G1
	if d6 == 0 {
		goto az
	}
	R = l
	au = G
	S = as
aA:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(i == 4) != 0 {
		goto aB
	}
	av = au
aC:
	ec = m.G1
	if ec == 0 {
		goto aD
	}
	b5 = H
	b6 = av
aE:
	I = b5
	aw = R
	ax = b6
	ay = S
d:
	if I != 0 {
		goto aF
	}
	b7 = d + 16
aG:
	ee = m.G1
	if ee != 0 {
		goto aH
	}
	b8 = b7
aI:
	az = I
	aA = aw
	aB = ax
	aC = ay
	aD = b8
h:
	ef = m.G1
	if ef == 0 {
		goto aJ
	}
	b9 = aD
aK:
	ca = b9
	bb = az
	f = Q
	T = aA
	U = aB
	V = aC
	goto L
an:
	an = bP
	goto ao
ap:
	m.StepsLeft = b - 1
	dp = Fn10647(m, d, c, an)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		n = e
		o = c
		p = d
		q = an
		r = al
		s = P
		t = am
		u = F
		x = w
		v = 2
		goto a
	}
	a3 = dp
	goto aq
ar:
	if a3 == 0 {
		a4 = al
		goto i
	}
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	if ds != 0 {
		a4 = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	a4 = d
i:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ao = base.B2i32(dt&1 == 0)
	Q = a4
	goto as
at:
	if ao == 0 {
		goto aL
	}
	bQ = ao
	bR = am
aM:
	az = bQ
	aA = P
	aB = bR
	aC = F
	aD = d + 16
	goto h
aN:
	a7 = a6
	G = a5
	goto au
aL:
	a5 = d + 96
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 != 0 {
		goto aN
	}
	bQ = a6
	bR = a5
	goto aM
av:
	a8 = 0
	dw = m.G1
	if dw == 2 {
		goto aO
	}
	bT = a8
	bU = a8
aP:
	dD = m.G1
	if dD == 2 {
		goto aQ
	}
	bV = a8
aR:
	dK = m.G1
	if dK == 0 {
		goto aS
	}
	ap = bT
	aq = bU
aT:
	dN = m.G1
	if dN == 0 {
		goto aU
	}
	ar = ap
aV:
	dP = m.G1
	bY = 0
	if base.B2i32(dP == bY)|base.B2i32(bV == bY) != 0 {
		goto aW
	}
	bZ = ar
aX:
	a9 = bZ
j:
	dS = m.G1
	if dS == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d2 = m.G1
	if d2 == 1 {
		n = e
		o = c
		p = d
		q = a7
		r = Q
		s = P
		t = G
		u = F
		x = w
		v = 3
		goto a
	}
	l = b1
	goto aw
aO:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bS)))
	dC = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bT = dB
	bU = dC
	goto aP
aZ:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ar
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = aq
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 8
	b1 = 0
	goto k
aQ:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bV = dJ
	goto aR
aS:
	dL = m.G0
	bW = dL - 16
	m.G0 = bW
	dM = *(*int32)(unsafe.Add(a, _consts[100]))
	ap = dM
	aq = bW
	goto aT
aU:
	if ap == 0 {
		goto a0
	}
	dO = *(*int32)(unsafe.Add(a, _consts[101]))
	if dO == 0 {
		a9 = ap
		goto j
	}
	m.StepsLeft = b - 1
	bX = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bX
	ar = bX
	goto aV
a0:
	a9 = 20100480
	goto j
aW:
	m.StepsLeft = b - 1
	dQ = Fn11049(m, ar)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto aZ
	}
	bZ = dQ
	goto aX
aY:
	m.G0 = aq + 16
	b1 = a9
	goto k
ax:
	if l == 0 {
		goto l
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l+72))))
	if d4 != 0 {
		goto l
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l+73))))
	if b2 == 0 {
		az = b2
		aA = l
		aB = G
		aC = F
		aD = d + 16
		goto h
	}
l:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	b3 = 0
	H = b3
	as = base.B2i32(d5&1 == b3)
	goto ay
az:
	if as != 0 {
		I = H
		aw = l
		ax = G
		ay = as
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	d7 = base.B2i32(at == 0)
	if at == 0 {
		I = H
		aw = l
		ax = at
		ay = d7
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l)))
	R = d8
	au = at
	S = A + 12
	goto aA
aB:
	m.StepsLeft = b - 1
	ea = Fn9298(m, au, R, S)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		n = e
		o = c
		p = d
		q = H
		r = Q
		s = R
		t = au
		u = S
		x = w
		v = 4
		goto a
	}
	av = ea
	goto aC
aD:
	b4 = base.B2i32(av == 0)
	if av == 0 {
		I = H
		aw = R
		ax = b4
		ay = S
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b5 = ed
	b6 = b4
	goto aE
aF:
	b7 = I
	goto aG
aH:
	b8 = d
	goto aI
aJ:
	ba = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	if ba != 0 {
		d = ba
		bP = az
		al = Q
		P = aA
		am = aB
		F = aC
		goto am
	}
	b9 = ba
	goto aK
M:
	W = ca
	goto N
O:
	if W != 0 {
		aK = e
		bn = bb
		goto T
	}
	ei = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(z)))
	aE = ej
	B = ei
	goto P
Q:
	aF = 0
	el = m.G1
	if el == 2 {
		goto a1
	}
	j = aE
	k = f
	cb = aF
	cc = aF
	cd = aF
a2:
	ev = m.G1
	if ev == 2 {
		goto a3
	}
	aG = aF
a4:
	eC = m.G1
	if eC == 0 {
		goto a5
	}
	C = cc
	bc = cd
a6:
	eE = m.G1
	if eE == 0 {
		goto a7
	}
	aH = j
	bf = cb
	bg = bc
a8:
	eM = m.G1
	cf = 0
	if base.B2i32(eM == cf)|base.B2i32(aG == cf) != 0 {
		goto a9
	}
	aI = aH
ba:
	eP = m.G1
	if eP == 0 {
		goto bb
	}
	aJ = k
bc:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(aG == 1) != 0 {
		goto bd
	}
	bh = aJ
be:
	eU = m.G1
	if eU == 0 {
		goto bf
	}
bg:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(aG == 2) != 0 {
		goto bh
	}
bi:
	eX = m.G1
	if eX == 0 {
		goto bj
	}
e:
	eY = m.G1
	if eY == 0 {
		goto bk
	}
m:
	e8 = m.G1
	if e8 == 1 {
		n = aE
		o = c
		p = W
		q = B
		r = f
		s = T
		t = U
		u = V
		x = w
		v = 5
		goto a
	}
	goto R
a1:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 20
	ep = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(X)))
	er = *(*int32)(unsafe.Add(a, uint32(X)+4))
	es = *(*int32)(unsafe.Add(a, uint32(X)+8))
	et = *(*int32)(unsafe.Add(a, uint32(X)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(X)+16))
	j = eq
	k = er
	cb = eu
	cc = es
	cd = et
	goto a2
f:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = bk
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bi
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bf
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 20
	goto m
a3:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aG = eB
	goto a4
a5:
	eD = m.G0
	ce = eD - 16
	m.G0 = ce
	C = ce
	bc = base.B2i32(j == 0)
	goto a6
a7:
	if bc != 0 {
		goto e
	}
	if j == k {
		goto e
	}
	if j&3 != 0 {
		bd = j
		goto n
	}
	eF = *(*int32)(unsafe.Add(a, uint32(j)))
	if eF&31 != 28 {
		bd = j
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bd = eG
n:
	if k&3 != 0 {
		be = k
		goto o
	}
	eH = *(*int32)(unsafe.Add(a, uint32(k)))
	if eH&31 != 28 {
		be = k
		goto o
	}
	eI = *(*int32)(unsafe.Add(a, uint32(k+4)))
	be = eI
o:
	if bd == be {
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	eK = Fn10512(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eL = Fn10650(m, j)
	a = m.M
	b = m.StepsLeft
	aH = eL
	bf = eK
	bg = eJ
	goto a8
a9:
	m.StepsLeft = b - 1
	eN = Fn10473(m, aH)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		bi = aH
		bj = k
		bk = 0
		goto f
	}
	aI = eN
	goto ba
bb:
	m.StepsLeft = b - 1
	eQ = Fn10650(m, k)
	a = m.M
	b = m.StepsLeft
	aJ = eQ
	goto bc
bd:
	m.StepsLeft = b - 1
	eS = Fn10473(m, aJ)
	a = m.M
	b = m.StepsLeft
	cg = 1
	eT = m.G1
	if eT == cg {
		bi = aI
		bj = aJ
		bk = cg
		goto f
	}
	bh = eS
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn4959(m, bg, 16995710, C)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		bi = aI
		bj = bh
		bk = 2
		goto f
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.G0 = C + 16
	goto m
S:
	if f&3 != 0 {
		D = f
		goto p
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	if fa&31 != 28 {
		D = f
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(f+4)))
	D = fb
p:
	K = *(*int64)(unsafe.Add(a, uint32(D+80)))
	fc = base.B2i32(K != 0)
	if K != 0 {
		cs = fc
		bu = c
		bv = D
		bw = B
		ad = K
		goto Z
	}
	ch = *(*int32)(unsafe.Add(a, _consts[64]))
	if ch != 0 {
		aV = ch
		ab = c
		aW = D
		ac = B
		aX = K
		goto c
	}
	fd = m.G0
	bl = 16
	bm = fd - bl
	m.G0 = bm
	m.StepsLeft = b - 1
	ci = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(ci+28)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+12)))
	fe = *(*int32)(unsafe.Add(a, uint32(cj+bl)))
	cl = *(*int32)(unsafe.Add(a, uint32(fe+32)))
	m.G0 = bm + bl
	cm = base.B2i32(cl == ck)
	if cl == ck {
		aV = cm
		ab = c
		aW = D
		ac = B
		aX = K
		goto c
	}
	by = cm
	aN = c
	aO = D
	aP = B
	bI = K
	goto ac
U:
	if c&1 != 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	fg = Fn9868(m, c)
	a = m.M
	b = m.StepsLeft
	cn = fg
bm:
	aL = cn
	goto V
bl:
	cn = c<<8 | 14
	goto bm
W:
	fi = m.G1
	if fi == 2 {
		goto bn
	}
	aM = 16820156
	bp = aK
	bq = aL
bo:
	fq = m.G1
	if fq == 2 {
		goto bp
	}
	br = 0
bq:
	fx = m.G1
	co = 0
	if base.B2i32(fx == co)|base.B2i32(br == co) != 0 {
		goto br
	}
	bs = aM
bs:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(br == 1) != 0 {
		goto bt
	}
bu:
	fC = m.G1
	if fC == 0 {
		goto bv
	}
bw:
	fM = m.G1
	if fM == 1 {
		n = aK
		o = aL
		p = W
		q = bn
		r = f
		s = T
		t = U
		u = V
		x = w
		v = 6
		goto a
	}
	goto X
bn:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 12
	fm = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(bo)))
	fo = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	aM = fn
	bp = fo
	bq = fp
	goto bo
q:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = cr
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cq
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = bq
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 12
	goto bw
bp:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	br = fw
	goto bq
br:
	m.StepsLeft = b - 1
	fy = Fn9404(m, aM)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		cq = aM
		cr = 0
		goto q
	}
	bs = fy
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn10591(m, bs, bp, bq)
	a = m.M
	b = m.StepsLeft
	cp = 1
	fB = m.G1
	if fB == cp {
		cq = bs
		cr = cp
		goto q
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	fP = m.G0
	bx = fP - 16
	m.G0 = bx
	ct = *(*int32)(unsafe.Add(a, _consts[64]))
	if ct == 0 {
		goto bx
	}
	cv = ct
by:
	cO = *(*int64)(unsafe.Add(a, uint32(cv+8)))
	m.G0 = bx + 16
	cw = base.B2i32(ad == cO)
	if ad == cO {
		aV = cw
		ab = bu
		aW = bv
		ac = bw
		aX = ad
		goto c
	}
	cx = cw
	goto ab
bx:
	m.StepsLeft = b - 1
	cu = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = cu
	fQ = *(*int32)(unsafe.Add(a, uint32(cu+28)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ+12)))
	cv = fR
	goto by
ad:
	bz = 0
	fT = m.G1
	if fT == 2 {
		goto bz
	}
	aQ = aO
	aR = aN
	aS = aP
	cy = bz
	cz = bz
bA:
	f3 = m.G1
	if f3 == 2 {
		goto bB
	}
	bA = bz
bC:
	ga = m.G1
	if ga == 0 {
		goto bD
	}
	E = cy
	aU = cz
bE:
	gc = m.G1
	cA = 0
	if base.B2i32(gc == cA)|base.B2i32(bA == cA) != 0 {
		goto bF
	}
	bB = aS
bG:
	gf = m.G1
	if gf == 0 {
		goto bH
	}
	cC = aR
	bC = bB
	bD = aU
bI:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(bA == 1) != 0 {
		goto bJ
	}
bK:
	gk = m.G1
	if gk == 0 {
		goto bL
	}
bM:
	gl = m.G1
	if gl == 0 {
		goto bN
	}
r:
	gw = m.G1
	if gw == 1 {
		n = by
		o = aN
		p = aO
		q = aP
		r = f
		s = T
		t = U
		u = V
		x = bI
		v = 7
		goto a
	}
	goto ae
bz:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 20
	fX = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(Z)))
	fZ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aQ = fY
	aR = f2
	aS = fZ
	cy = f0
	cz = f1
	goto bA
s:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = cH
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = cG
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 20
	goto r
bB:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	bA = f9
	goto bC
bD:
	gb = m.G0
	aT = gb - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = 2
	E = aT
	aU = aT + 12
	goto bE
bF:
	m.StepsLeft = b - 1
	gd = Fn8332(m, aQ, aS, aU)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		cE = aR
		cF = aS
		cG = aU
		cH = 0
		goto s
	}
	bB = gd
	goto bG
bH:
	if bB != 0 {
		goto bM
	}
	gg = *(*int32)(unsafe.Add(a, _consts[102]))
	gh = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.StepsLeft = b - 1
	cB = Fn9847(m, aR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(E))) = cB
	cC = cB
	bC = gg
	bD = gh
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn8297(m, bC, bD, 16821122, E)
	a = m.M
	b = m.StepsLeft
	cD = 1
	gj = m.G1
	if gj == cD {
		cE = cC
		cF = bC
		cG = bD
		cH = cD
		goto s
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	m.G0 = E + 16
	goto r
af:
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	bE = base.B2i32(cI == 0)
	J = cI
	goto ag
ah:
	if bE != 0 {
		goto b
	}
	if J == f {
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(J)))
	if gz&31 != 2 {
		goto b
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(J+80)))
	if bJ == 0 {
		goto bO
	}
	gF = m.G0
	bH = gF - 16
	m.G0 = bH
	cL = *(*int32)(unsafe.Add(a, _consts[64]))
	if cL == 0 {
		goto bP
	}
	cN = cL
bQ:
	gW = *(*int64)(unsafe.Add(a, uint32(cN+8)))
	m.G0 = bH + 16
	if base.B2i32(bJ == gW) == 0 {
		goto b
	}
t:
	cP = bJ
	goto ai
bO:
	gA = *(*int32)(unsafe.Add(a, _consts[64]))
	if gA != 0 {
		goto t
	}
	gB = m.G0
	bF = 16
	bG = gB - bF
	m.G0 = bG
	m.StepsLeft = b - 1
	cJ = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+28)))
	gC = *(*int32)(unsafe.Add(a, uint32(cK+12)))
	gD = *(*int32)(unsafe.Add(a, uint32(cK+bF)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD+32)))
	m.G0 = bG + bF
	if base.B2i32(gE == gC) == 0 {
		goto b
	}
	goto t
bP:
	m.StepsLeft = b - 1
	cM = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = cM
	gG = *(*int32)(unsafe.Add(a, uint32(cM+28)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG+12)))
	cN = gH
	goto bQ
aj:
	m.StepsLeft = b - 1
	gJ = Fn10551(m, J, ab, 10)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		n = bE
		o = ab
		p = J
		q = ac
		r = f
		s = T
		t = U
		u = V
		x = cP
		v = 8
		goto a
	}
	goto b
ak:
	m.G0 = A + 16
	m.StepsLeft = b
	return ac
}
func Fn10919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, br, bs, bt, bu, bv, e, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, c, d, x, y, G, H, h, aH, aI, aJ, aK, aL int32
	var af, bJ, bK, bL, bM, bN, bO, bP, k, bQ, bR, ag, ah, aM, aN, I int32
	var bS, ai, i, C, J, l, aj, bT, aO, aP, bU, bV, j, bW, aQ, bX int32
	var aR, bY, bZ, b0, aS, K, R, aT, S, ak, b1, b2, b3, f, b4, T int32
	var b5, al, b6, U, am, b7, aU, an, b8, b9, ca, cb, cc, V, cd, ce int32
	var cf, cg, W, D, aV, aW, ch, ci, cj, ck, cl, cm, cn, ao, co, cp int32
	var X, cq, Y, Z, cr, aX, cs, ct, z, cu, cv, cw, cx, ap, aq, cy int32
	var cz, aY, cA, aZ, ar, cB, a0, a1, a2, a3, cC, cD, cE, cF, cG, cH int32
	var aa, cI, cJ, cK, a4, cL, L, cM, N, cN, a5, v, cO, cP, cQ, O int32
	var cR, P, cS, cT, cU, A, as, E, cV, cW, a6, a7, at, au, a8, a9 int32
	var ba, Q, bb, ab, cX, bc, cY, cZ, c0, c1, bd, av, ac, aw, ax, c2 int32
	var ay, az, aA, aB, c3, c4, c5, be, bf, bg, bh, c6, aC, c7, bi, bj int32
	var bk, c8, aD, c9, da, db, dc, dd, bl, de, df, B, F, dg, dh, di int32
	var dj, dk, dl, dm, ad, dn, do, bm, dp, ae, dq, bn, dr, ds, aE, dt int32
	var bo, du, dv, bp, dw, dx, dy, dz, dA, dB, dC, dD, aF, aG, dE, dF int32
	var dG, dH, dI, dJ, bq, dK, dL, dM, dN, dO, n, o, p, q, r, s int32
	var t, u, dP, dQ, dR, dS, dT, dU, g, dV, dW, dX int32
	w = 0
	br = m.G1
	if br == 2 {
		goto l
	}
	c = l0
	d = l1
	x = l2
	y = l3
	G = l4
	H = l5
	h = l6
	aH = w
	aI = w
	aJ = w
	aK = w
	aL = w
	af = w
m:
	bJ = m.G1
	if bJ == 2 {
		goto n
	}
	k = w
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	i = aH
	C = aI
	J = aJ
	l = aK
	aj = aL
q:
	bT = m.G1
	aO = 0
	if base.B2i32(bT == aO)|base.B2i32(k == aO) != 0 {
		goto r
	}
	j = af
s:
	bW = m.G1
	if j != 0 {
		goto t
	}
	aQ = 1
u:
	if aQ != 0 {
		goto v
	}
w:
	b0 = m.G1
	if b0 == 0 {
		goto x
	}
	S = C
	ak = J
y:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	f = S
A:
	b4 = m.G1
	if b4 != 0 {
		goto B
	}
	T = base.B2i32(f == 0)
C:
	b5 = m.G1
	if b5 == 0 {
		goto D
	}
	am = T
E:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	L = am
G:
	cM = m.G1
	if cM == 0 {
		goto H
	}
	a5 = L
I:
	v = a5
b:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(k == 4) != 0 {
		goto J
	}
	O = i
K:
	cR = m.G1
	if cR != 0 {
		goto L
	}
	P = base.B2i32(O != 10)
M:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(k == 5) != 0 {
		goto N
	}
O:
	cU = m.G1
	if cU == 0 {
		av = P
		ac = O
		aw = f
		ax = v
		goto f
	}
	A = P
	as = O
	E = v
g:
	cV = m.G1
	if cV == 0 {
		goto P
	}
	ab = as
Q:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(k == 6) != 0 {
		goto R
	}
S:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(k == 7) != 0 {
		goto T
	}
	bd = ab
U:
	av = A
	ac = bd
	aw = f
	ax = E
f:
	c2 = m.G1
	if c2 == 0 {
		goto V
	}
	ay = av
	az = ac
	aA = aw
	aB = ax
W:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(k == 8) != 0 {
		goto X
	}
Y:
	c5 = m.G1
	if c5 == 0 {
		goto Z
	}
	be = ay
	bf = az
	bg = aA
	bh = aB
aa:
	c6 = m.G1
	if c6 == 0 {
		goto ab
	}
	bj = c
	bk = d
ac:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(k == 9) != 0 {
		goto ad
	}
ae:
	dO = m.G1
	if dO == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 52
	bv = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bw
	d = bI
	x = bx
	y = by
	G = bz
	H = bA
	h = bB
	aH = bC
	aI = bD
	aJ = bE
	aK = bF
	aL = bG
	af = bH
	goto m
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = u
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = t
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 52
	m.StepsLeft = b
	return 0
n:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	k = bP
	goto o
p:
	bR = m.G0
	ag = bR - 16
	m.G0 = ag
	ah = 0
	aM = base.B2i32(c == ah) | base.B2i32(c&3 != ah)
	if aM == ah {
		goto ag
	}
	switch c {
	case 0:
		I = 20116356
		goto c
	default:
	case 2:
		goto ah
	case 6:
		goto ai
	}
	if c&1 != 0 {
		goto aj
	}
	aN = 20117852
ak:
	I = aN
c:
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	ai = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ai
	i = bS
	C = aM
	J = ai
	l = ai
	aj = ag
	goto q
ag:
	I = c + 4
	goto c
ai:
	I = 20116352
	goto c
ah:
	I = 20116348
	goto c
aj:
	aN = 20116284
	goto ak
r:
	aP = 1
	m.StepsLeft = b - 1
	bU = Fn10883(m, l, i, c, d, aP)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == aP {
		n = c
		o = d
		p = h
		q = i
		r = C
		s = J
		t = af
		u = 0
		goto a
	}
	j = bU
	goto s
t:
	aQ = bW
	goto u
v:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(k == 1) != 0 {
		goto al
	}
am:
	bZ = m.G1
	if bZ == 0 {
		goto an
	}
	goto w
al:
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, c, d, x, y, H)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bY = m.G1
	if bY == aR {
		n = c
		o = d
		p = h
		q = i
		r = C
		s = J
		t = j
		u = aR
		goto a
	}
	goto am
an:
	av = h
	ac = 10
	aw = C
	ax = J
	goto f
x:
	if C == 0 {
		goto ao
	}
	switch c {
	case 0:
		K = 20116356
		goto d
	default:
	case 2:
		goto ap
	case 6:
		goto aq
	}
	if c&1 != 0 {
		goto ar
	}
	aS = 20117852
as:
	K = aS
d:
	R = *(*int32)(unsafe.Add(a, uint32(K)))
	aT = base.B2i32(R == 0)
	if R == 0 {
		ay = h
		az = i
		aA = R
		aB = aT
		goto W
	}
	S = R
	ak = aT
	goto y
ao:
	K = c + 4
	goto d
aq:
	K = 20116352
	goto d
ap:
	K = 20116348
	goto d
ar:
	aS = 20116284
	goto as
z:
	m.StepsLeft = b - 1
	b2 = Fn10728(m, S, d, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		n = c
		o = d
		p = h
		q = i
		r = S
		s = ak
		t = j
		u = 2
		goto a
	}
	f = b2
	goto A
B:
	T = ak
	goto C
D:
	if T != 0 {
		v = T
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if al == 0 {
		v = al
		goto b
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	U = b6&15 - 7
	switch U {
	case 0:
		v = U
		goto b
	default:
		A = h
		as = i
		E = U
		goto g
	case 4:
	}
	am = U
	goto E
F:
	aU = 2
	an = 0
	b8 = m.G1
	if b8 == aU {
		goto at
	}
	W = aU
	D = f
	aV = an
	aW = an
au:
	ch = m.G1
	if ch == 2 {
		goto av
	}
	ao = an
aw:
	co = m.G1
	if co == 0 {
		goto ax
	}
	Y = aV
	Z = aW
ay:
	cr = m.G1
	aX = 0
	if base.B2i32(cr == aX)|base.B2i32(ao == aX) != 0 {
		goto az
	}
	z = W
aA:
	cu = m.G1
	if cu == 0 {
		goto aB
	}
	ap = D
	aq = Z
aC:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(ao == 1) != 0 {
		goto aD
	}
	aZ = z
aE:
	ar = aZ
h:
	cB = m.G1
	if cB == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cL = m.G1
	if cL == 1 {
		n = c
		o = d
		p = h
		q = i
		r = f
		s = am
		t = j
		u = 3
		goto a
	}
	L = a4
	goto G
at:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	ce = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = cd
	D = cg
	aV = ce
	aW = cf
	goto au
j:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = a3
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = a0
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = a2
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	a4 = 0
	goto i
av:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	ao = cn
	goto aw
ax:
	cp = m.G0
	X = cp - 16
	m.G0 = X
	cq = *(*int32)(unsafe.Add(a, uint32(D+4)))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cq
	Y = X
	Z = X + 12
	goto ay
az:
	m.StepsLeft = b - 1
	cs = Fn10861(m, W, D, Z)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		a0 = W
		a1 = D
		a2 = Z
		a3 = 0
		goto j
	}
	z = cs
	goto aA
aB:
	if z == 0 {
		goto aG
	}
	cv = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cv != 0 {
		ar = z
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(D+12)))
	ap = cx
	aq = cw
	goto aC
aG:
	ar = 0
	goto h
aD:
	m.StepsLeft = b - 1
	cz = Fn10741(m, z, ap, aq)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cA = m.G1
	if cA == aY {
		a0 = z
		a1 = ap
		a2 = aq
		a3 = aY
		goto j
	}
	aZ = cz
	goto aE
aF:
	m.G0 = Y + 16
	a4 = ar
	goto i
H:
	if L == 0 {
		v = L
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if N == 0 {
		v = N
		goto b
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cN&15 != 7 {
		A = h
		as = i
		E = N
		goto g
	}
	a5 = N
	goto I
J:
	m.StepsLeft = b - 1
	cP = Fn10915(m, l, i, c, d, x, y, j, 10, h)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		n = c
		o = d
		p = h
		q = i
		r = f
		s = v
		t = j
		u = 4
		goto a
	}
	O = cP
	goto K
L:
	P = h
	goto M
N:
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, P, c, d, x, y, H)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		n = c
		o = d
		p = P
		q = O
		r = f
		s = v
		t = j
		u = 5
		goto a
	}
	goto O
P:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l+84))))
	a6 = cW & 2
	if a6 == 0 {
		goto aH
	}
	bb = a6
aI:
	ab = bb
	goto Q
aH:
	a7 = l + 104
	m.StepsLeft = b - 1
	Fn10064(m, a7)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(a7)))
	au = *(*int32)(unsafe.Add(a, uint32(l+100)))
	if uint32(at) < uint32(au) {
		goto aJ
	}
	a8 = (at-au)>>2 + 1
aK:
	a9 = *(*int32)(unsafe.Add(a, uint32(l+108)))
	ba = int32(uint32(a9) >> 2)
	if ba == 0 {
		goto aL
	}
	if uint32(a9) < 8196 {
		goto aM
	}
	Q = base.B2i32(uint32(ba-2048) < uint32(a8))
k:
	if Q != 0 {
		be = A
		bf = Q
		bg = f
		bh = E
		goto aa
	}
	bb = Q
	goto aI
aJ:
	a8 = (au - at) >> 2
	goto aK
aL:
	Q = 0
	goto k
aM:
	Q = 1
	goto k
R:
	bc = 1
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, bc, c, d, x, y, H)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == bc {
		n = c
		o = d
		p = A
		q = ab
		r = f
		s = E
		t = j
		u = 6
		goto a
	}
	goto S
T:
	m.StepsLeft = b - 1
	c0 = Fn10761(m, l, c, d, x, y, f, A)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		n = c
		o = d
		p = A
		q = ab
		r = f
		s = E
		t = j
		u = 7
		goto a
	}
	bd = c0
	goto U
V:
	m.G0 = aj + 16
	m.StepsLeft = b
	return ac
X:
	m.StepsLeft = b - 1
	Fn10916(m, c, d)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		n = c
		o = d
		p = ay
		q = az
		r = aA
		s = aB
		t = j
		u = 8
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aC = l + 84
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bi = c7 | 2
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bi)
	bj = aC
	bk = bi
	goto ac
ad:
	aD = 0
	c9 = m.G1
	if c9 == 2 {
		goto aN
	}
	B = l
	F = aD
aO:
	dg = m.G1
	if dg == 2 {
		goto aP
	}
	ad = aD
aQ:
	dn = m.G1
	if dn == 0 {
		goto aR
	}
	bm = aD
aS:
	dp = m.G1
	if dp == 0 {
		goto aT
	}
	ae = F
aU:
	dq = m.G1
	bn = 0
	if base.B2i32(dq == bn)|base.B2i32(ad == bn) != 0 {
		goto aV
	}
aW:
	ds = m.G1
	if ds == 0 {
		goto aX
	}
	aE = ae
aY:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(ad == 1) != 0 {
		goto aZ
	}
a0:
	dv = m.G1
	if dv == 0 {
		goto a1
	}
	bp = aE
a2:
	dw = m.G1
	if dw == 0 {
		goto a3
	}
a4:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(ad == 2) != 0 {
		goto a5
	}
a6:
	dD = m.G1
	if dD == 0 {
		goto a7
	}
a8:
	dN = m.G1
	if dN == 1 {
		n = bj
		o = bk
		p = be
		q = bf
		r = bg
		s = bh
		t = j
		u = 9
		goto a
	}
	goto ae
aN:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(bl)))
	df = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	B = de
	F = df
	goto aO
e:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aG
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = B
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = aF
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 8
	goto a8
aP:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	ad = dm
	goto aQ
aR:
	m.StepsLeft = b - 1
	do = Fn5505(m)
	a = m.M
	b = m.StepsLeft
	bm = do
	goto aS
aT:
	if bm != 0 {
		aE = F
		goto aY
	}
	if 2 <= uint32(F) {
		bp = F
		goto a2
	}
	ae = F ^ 1
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn10695(m, B, ae)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		aF = ae
		aG = 0
		goto e
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	m.StepsLeft = b - 1
	Fn4989(m, 16939706, 0)
	a = m.M
	b = m.StepsLeft
	bo = 1
	du = m.G1
	if du == bo {
		aF = aE
		aG = bo
		goto e
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	dx = 2
	*(*uint8)(unsafe.Add(a, uint32(B+84))) = uint8(dx)
	dy = *(*int32)(unsafe.Add(a, uint32(B+28)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+16)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+216)))
	*(*int32)(unsafe.Add(a, uint32(B+76))) = dA
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn10696(m, B, 6)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		aF = bp
		aG = 2
		goto e
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aW, aX, aY, aZ, a0, d, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, i, c, g, A, h, n, R, S, T, U, V, W int32
	var X, be, bf, bg, bh, bi, bj, bk, B, bl, C, bm, Y, bn, bo, bp int32
	var bq, o, Z, aa, br, bs, D, bt, ab, bu, ac, ad, bv, ae, bw, bx int32
	var p, q, r, s, E, F, G, by, bz, t, bA, af, ag, bB, bC, ah int32
	var bD, H, ai, u, aj, v, ak, w, x, bE, I, bF, al, bG, am, bH int32
	var an, J, ao, ap, aq, ar, K, L, as, bI, at, au, av, aw, bJ, y int32
	var ax, k, ay, l, bK, bL, bM, az, aA, j, aB, aC, N, aD, O, aE int32
	var aF, aG, P, aH, aI, aJ, aK, bN, aL, bO, bP, bQ, bR, bS, bT, bU int32
	var aM, bV, bW, bX, bY, bZ, b0, b1, aN, b2, b3, aO, aP, Q, b4, aQ int32
	var aR, b5, b6, b7, b8, b9, ca, cb, aS, cc, cd, ce, cf, cg, aT, ch int32
	var ci, aU, aV, cj, ck, cl, cm, cn, co, e, cp, cq, cr int32
	var z int64
	_ = bB
	f = 0
	aW = m.G1
	if aW == 2 {
		goto c
	}
	i = l0
	c = l1
	g = l2
	A = l3
	h = l4
	n = l5
	R = f
	S = f
	T = f
	U = f
	V = f
	W = f
	X = f
d:
	be = m.G1
	if be == 2 {
		goto e
	}
	B = f
f:
	bl = m.G1
	if bl == 0 {
		goto g
	}
	p = R
	q = S
	r = T
	s = U
	E = V
	F = W
	G = X
h:
	by = m.G1
	if by == 0 {
		goto i
	}
	t = p
j:
	bA = m.G1
	af = 0
	if base.B2i32(bA == af)|base.B2i32(B == af) != 0 {
		goto k
	}
l:
	ah = t
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	aK = ah
o:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(B == 1) != 0 {
		goto p
	}
q:
	ci = m.G1
	if ci == 0 {
		goto r
	}
	m.StepsLeft = b
	return
c:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 52
	a0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = a1
	c = bd
	g = a2
	A = a3
	h = a4
	n = a5
	R = a6
	S = a7
	T = a8
	U = a9
	V = ba
	W = bb
	X = bc
	goto d
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aV
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = G
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 52
	m.StepsLeft = b
	return
e:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	B = bk
	goto f
g:
	C = 16
	bm = *(*int32)(unsafe.Add(a, uint32(g+C)))
	Y = 4
	bn = *(*int32)(unsafe.Add(a, uint32(c+Y)))
	bo = *(*int32)(unsafe.Add(a, uint32(c+C)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(g+Y)))
	o = 8
	Z = *(*int32)(unsafe.Add(a, uint32(bq+o)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+o)))
	br = *(*int32)(unsafe.Add(a, uint32(aa+C)))
	bs = *(*int32)(unsafe.Add(a, uint32(aa+o)))
	D = g + o
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	ab = bt & -4
	if ab == c+12 {
		goto s
	}
t:
	bw = *(*int32)(unsafe.Add(a, uint32(i+16)))
	bx = *(*int32)(unsafe.Add(a, uint32(i+20)))
	p = base.B2i32(bw&(bx^-1) == 0)
	q = bm
	r = bn
	s = br
	E = bp
	F = Z
	G = bs
	goto h
s:
	bu = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	*(*int32)(unsafe.Add(a, uint32(c+48))) = bu
	ac = 1
	ad = 3
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if bv&ad == ac {
		goto u
	}
	ae = ad
v:
	*(*int32)(unsafe.Add(a, uint32(D))) = c + 40 | ae
	goto t
u:
	ae = ac
	goto v
i:
	if p != 0 {
		ah = p
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i+28)))
	t = bz
	goto j
k:
	ag = 0
	m.StepsLeft = b - 1
	bB = Fn9944(m, t, ag)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		aU = t
		aV = ag
		goto a
	}
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = c + 28
	H = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ai = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ai
	u = H + 4
	if h != 0 {
		goto w
	}
	y = u
	ax = ai
x:
	k = n - h
	ay = 2
	l = y + k<<(uint(ay)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if uint32(l+bK<<(uint(ay)%32)+28) < uint32(c) {
		goto y
	}
	aK = k
	goto o
w:
	aj = h & 3
	if 4 <= uint32(h) {
		goto z
	}
	ap = u
	aq = f
A:
	ar = 2
	K = ap
	L = r + (aq<<(uint(ar)%32) - q<<(uint(ar)%32))
	as = aj
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	at = 4
	au = K + at
	av = as - 1
	if av != 0 {
		K = au
		L = L + at
		as = av
		goto B
	}
	aw = au
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	y = aw
	ax = bJ
	goto x
z:
	v = 0
	ak = f
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = u + v
	x = v + (r - q<<2)
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	I = 4
	bF = *(*int32)(unsafe.Add(a, uint32(x+I)))
	*(*int32)(unsafe.Add(a, uint32(w+I))) = bF
	al = 8
	bG = *(*int32)(unsafe.Add(a, uint32(x+al)))
	*(*int32)(unsafe.Add(a, uint32(w+al))) = bG
	am = 12
	bH = *(*int32)(unsafe.Add(a, uint32(x+am)))
	*(*int32)(unsafe.Add(a, uint32(w+am))) = bH
	an = v + 16
	J = ak + I
	if h&-4 != J {
		v = an
		ak = J
		goto D
	}
	ao = u + an
	if aj == 0 {
		aw = ao
		goto C
	}
	ap = ao
	aq = J
	goto A
y:
	bL = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if k <= 0 {
		goto b
	}
	az = k & 7
	aA = 0
	if uint32(h-n) <= 4294967288 {
		goto E
	}
	aD = aA
F:
	O = y + aD<<2
	aE = az
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 2
	aF = aE - 1
	if aF != 0 {
		O = O + 4
		aE = aF
		goto G
	}
b:
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(l+aG))) = bL
	P = 8
	aH = l + P
	aI = 32
	*(*int32)(unsafe.Add(a, uint32(aH))) = E&aI | 286326787
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aH
	*(*int32)(unsafe.Add(a, uint32(c+P))) = G
	aJ = 12
	*(*int32)(unsafe.Add(a, uint32(c+aG))) = l + aJ
	*(*int32)(unsafe.Add(a, uint32(c+aI))) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = A<<2 + bM
	*(*int32)(unsafe.Add(a, uint32(i+P))) = c
	*(*int32)(unsafe.Add(a, uint32(c+aJ))) = ax
	m.StepsLeft = b
	return
E:
	j = y
	aB = aA
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 8589934594
	*(*int64)(unsafe.Add(a, uint32(j))) = z
	*(*int64)(unsafe.Add(a, uint32(j+24))) = z
	*(*int64)(unsafe.Add(a, uint32(j+16))) = z
	aC = 8
	*(*int64)(unsafe.Add(a, uint32(j+aC))) = z
	N = aB + aC
	if k&2147483640 != N {
		j = j + 32
		aB = N
		goto H
	}
	if az == 0 {
		goto b
	}
	aD = N
	goto F
p:
	aL = 0
	bO = m.G1
	if bO == 2 {
		goto I
	}
	aM = aL
J:
	bV = m.G1
	if bV == 2 {
		goto K
	}
	aN = aL
L:
	b2 = m.G1
	if b2 == 0 {
		goto M
	}
	Q = aM
N:
	b4 = m.G1
	aQ = 0
	if base.B2i32(b4 == aQ)|base.B2i32(aN == aQ) != 0 {
		goto O
	}
P:
	b6 = m.G1
	if b6 == 0 {
		goto Q
	}
R:
	aT = 1
	ch = m.G1
	if ch == aT {
		aU = aK
		aV = aT
		goto a
	}
	goto q
I:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aM = bU
	goto J
S:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + aS
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = Q
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + aS
	goto R
K:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aN = b1
	goto L
M:
	b3 = m.G0
	aO = b3 - 16
	m.G0 = aO
	aP = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aP
	Q = aP
	goto N
O:
	aR = 1
	m.StepsLeft = b - 1
	Fn10695(m, Q, aR)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == aR {
		goto S
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11796(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bi, bj, bk, bl, bm, s, bn, bo, bp, A, V, i, bq, br, bs int32
	var bt, bu, bv, bw, B, bx, W, c, X, by, t, d, u, Y, C, Z int32
	var e, aa, ab, ac, ad, ae, af, v, D, E, j, k, ag, w, l, ah int32
	var ai, aj, F, ak, al, am, an, ao, x, G, ap, aq, ar, H, as, at int32
	var au, bz, av, I, bA, aw, ax, bB, bC, bD, bE, bF, bG, bH, ay, bI int32
	var bJ, bK, bL, bM, bN, bO, az, bP, bQ, f, J, bR, aA, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, aB, b0, b1, b2, b3, b4, b5, b6, n, b7, aC int32
	var b8, b9, ca, cb, cc, cd, ce, aD, cf, cg, ch, ci, cj, ck, cl, aE int32
	var cm, cn, g, K, co, aF, cp, cq, cr, cs, ct, cu, cv, cw, aG, cx int32
	var cy, cz, cA, cB, aH, cC, cD, L, cE, aI, N, cF, aJ, cG, aK, aL int32
	var cH, cI, cJ, cK, cL, cM, y, cN, cO, cP int32
	var cQ, o, cR, O, z, cS, cT, aM, aN, P, p, cU, aO, aP, h, aQ int64
	var aR, aS, aT, cV, cW, aU, aV, aW, cX, aX, cY, aY, aZ, a0, Q, R int64
	var a1, a2, cZ, c0, a3, a4, a5, a6, c1, a7, a8, c2, c3, a9, c4, ba int64
	var c5, bb, S, bc, c6, c7, bd, be, bf, bg, T, q, U, bh int64
	_, _ = bS, cp
	r = 0
	bi = m.G1
	if bi == 2 {
		goto e
	}
	A = l2
	V = r
	i = r
	o = 0
f:
	bq = m.G1
	if bq == 2 {
		goto g
	}
	B = r
h:
	bx = m.G1
	if bx == 0 {
		goto i
	}
	c = V
	X = r
j:
	by = m.G1
	if by == 0 {
		goto k
	}
	I = i
	T = o
l:
	bA = m.G1
	aw = 0
	if base.B2i32(bA == aw)|base.B2i32(B == aw) != 0 {
		goto m
	}
n:
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	n = I
	q = T
a:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(B == 1) != 0 {
		goto p
	}
q:
	cD = m.G1
	if cD == 0 {
		goto r
	}
	L = n
	U = q
b:
	cE = m.G1
	if cE == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cQ = *(*int64)(unsafe.Add(a, uint32(s)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	A = bn
	V = bp
	i = bo
	o = cQ
	goto f
c:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aL
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = bh
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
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
	B = bw
	goto h
i:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = W
	X = base.B2i32(uint32(W) < 2)
	goto j
k:
	if X != 0 {
		n = i
		q = o
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(t) < uint32(c) {
		n = i
		q = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = c - 1
	Y = *(*int32)(unsafe.Add(a, uint32(d+u<<2)))
	if 0 <= Y {
		n = i
		q = o
		goto a
	}
	C = 2
	Z = c - C
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(d+Z<<(uint(C)%32)))))
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(e+t<<(uint(C)%32)))) = aa
	ab = t - c + 1
	if ab == aa {
		goto t
	}
	O = base.I64_extend_i32_u(Y)
	ac = 2
	ad = c << (uint(ac) % 32)
	ae = c & 1
	af = 0 - c&-2
	z = 0
	v = e + (t<<(uint(ac)%32) - ad)
	D = ab
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 2
	j = e + D<<(uint(E)%32) - 4
	k = ad + j
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(j+u<<(uint(E)%32)))))
	aM = cS<<32 | cT
	aN = base.I64_div_u_s(aM, O)
	P = aM - O*aN
	p = aN
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(p) <= 4294967295 {
		goto w
	}
x:
	aO = p - 1
	aP = P + O
	if uint64(aP) < 4294967296 {
		P = aP
		p = aO
		goto v
	}
	h = aO
y:
	if u == 0 {
		goto z
	}
	aR = 0
	ag = 0
	w = d
	aS = aR
	l = v
	aT = aR
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	aU = aT + h*cW
	aV = 4294967295
	aW = aS + cV - aU&aV
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(aW)
	ah = 4
	ai = l + ah
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	aX = 63
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(w+ah))))
	aY = 32
	aZ = h*cY + int64(uint64(aU)>>(uint(aY)%64))
	a0 = cX + aW>>(uint(aX)%64) - aZ&aV
	*(*uint32)(unsafe.Add(a, uint32(ai))) = uint32(a0)
	Q = a0 >> (uint(aX) % 64)
	R = int64(uint64(aZ) >> (uint(aY) % 64))
	aj = 8
	F = ag - 2
	if af != F {
		ag = F
		w = w + aj
		aS = Q
		l = l + aj
		aT = R
		goto A
	}
	if ae == 0 {
		a5 = Q
		a6 = R
		goto B
	}
	a1 = Q
	a2 = R
	ak = 0 - F
C:
	al = ak << 2
	am = j + al
	cZ = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	c0 = int64(*(*uint32)(unsafe.Add(a, uint32(al+d))))
	a3 = a2 + h*c0
	a4 = cZ + a1 - a3&4294967295
	*(*uint32)(unsafe.Add(a, uint32(am))) = uint32(a4)
	a5 = a4 >> 63
	a6 = int64(uint64(a3) >> 32)
B:
	c1 = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	a7 = c1 + (a5 - a6)
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(a7)
	if a7 < 0 {
		goto D
	}
	bf = h
E:
	if uint64(z) < 4294967296 {
		goto F
	}
	I = e
	T = z
	goto l
t:
	L = e
	U = 0
	goto b
w:
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(j+Z<<(uint(E)%32)))))
	if uint64(p*cR) <= uint64(cU|P<<32) {
		h = p
		goto y
	}
	goto x
z:
	aQ = 0
	a1 = aQ
	a2 = aQ
	ak = 0
	goto C
D:
	if u == 0 {
		goto G
	}
	an = 0
	ao = an
	a8 = 0
	x = an
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = x + v
	c2 = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	ap = x + d
	c3 = int64(*(*uint32)(unsafe.Add(a, uint32(ap))))
	a9 = a8 + c2 + c3
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(a9)
	aq = 4
	ar = G + aq
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(ar))))
	ba = 32
	c5 = int64(*(*uint32)(unsafe.Add(a, uint32(ap+aq))))
	bb = c4 + int64(uint64(a9)>>(uint(ba)%64)) + c5
	*(*uint32)(unsafe.Add(a, uint32(ar))) = uint32(bb)
	S = int64(uint64(bb) >> (uint(ba) % 64))
	H = ao - 2
	if af != H {
		ao = H
		a8 = S
		x = x + 8
		goto H
	}
	if ae == 0 {
		be = S
		goto I
	}
	bc = S
	as = 0 - H
J:
	at = as << 2
	au = j + at
	c6 = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	c7 = int64(*(*uint32)(unsafe.Add(a, uint32(at+d))))
	bd = c6 + bc + c7
	*(*uint32)(unsafe.Add(a, uint32(au))) = uint32(bd)
	be = int64(uint64(bd) >> 32)
I:
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bz + base.I32_wrap_i64(be)
	bf = h - 1
	goto E
G:
	bc = 0
	as = 0
	goto J
F:
	bg = bf | z<<32
	av = D - 1
	if av == 0 {
		L = e
		U = bg
		goto b
	}
	z = bg
	v = v - 4
	D = av
	goto u
m:
	ax = 0
	bB = m.G1
	if bB == 2 {
		goto K
	}
	ay = ax
L:
	bI = m.G1
	if bI == 2 {
		goto M
	}
	az = ax
N:
	bP = m.G1
	if bP == 0 {
		goto O
	}
	J = ay
P:
	bR = m.G1
	aA = 0
	if base.B2i32(bR == aA)|base.B2i32(az == aA) != 0 {
		goto Q
	}
R:
	bU = m.G1
	if bU == 0 {
		goto S
	}
T:
	b5 = m.G1
	if b5 == 1 {
		aK = I
		bh = T
		aL = 0
		goto c
	}
	goto n
K:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ay = bH
	goto L
U:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + aB
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = J
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + aB
	goto T
M:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	az = bO
	goto N
O:
	bQ = m.G0
	f = bQ - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 162
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16889324
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16909603
	*(*int32)(unsafe.Add(a, uint32(f))) = 16953185
	J = f
	goto P
Q:
	m.StepsLeft = b - 1
	bS = Fn12531(m, 20085344, 17012581, J)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto U
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn12384(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aC = 0
	b8 = m.G1
	if b8 == 2 {
		goto V
	}
	aD = aC
W:
	cf = m.G1
	if cf == 2 {
		goto X
	}
	aE = aC
Y:
	cm = m.G1
	if cm == 0 {
		goto Z
	}
	K = aD
aa:
	co = m.G1
	aF = 0
	if base.B2i32(co == aF)|base.B2i32(aE == aF) != 0 {
		goto ab
	}
ac:
	cr = m.G1
	if cr == 0 {
		goto ad
	}
ae:
	aH = 1
	cC = m.G1
	if cC == aH {
		aK = n
		bh = q
		aL = aH
		goto c
	}
	goto q
V:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aD = ce
	goto W
af:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + aG
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = K
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + aG
	goto ae
X:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aE = cl
	goto Y
Z:
	cn = m.G0
	g = cn - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 114
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16889324
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16909603
	*(*int32)(unsafe.Add(a, uint32(g))) = 16950934
	K = g
	goto aa
ab:
	m.StepsLeft = b - 1
	cp = Fn12531(m, 20085344, 17012581, K)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto af
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn12384(m)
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
	aI = c
	N = L
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(N)))
	if cF == 0 {
		goto ah
	}
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cG)
d:
	m.StepsLeft = b
	return U
ah:
	aJ = aI - 1
	if aJ != 0 {
		aI = aJ
		N = N + 4
		goto ag
	}
	goto d
	goto d
}
func Fn11838(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, aT, aU, aV, aW, aX, k, aY, aZ, a0, a1, a2, a3, a4, o, i int32
	var I, J, K, L, x, a5, a6, a7, a8, a9, ba, bb, y, bc, bd, N int32
	var O, be, g, h, j, e, bf, bg, bh, bi, t, u, bj, P, Q, bk int32
	var bl, bm, bn, bo, R, bp, bq, v, r, br, bs, bt, bu, bv, bw, bx int32
	var S, by, bz, T, bA, bB, U, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, V, bM, bN, bO, W, bP, p, bQ, bR, X, bS, Y, q, bT, Z int32
	var bU, z, bV, aa, bW, ab, ac, bX, bY, ad, ae, bZ, af, A, b0, ag int32
	var ah, b1, ai, aj, b2, ak, al, b3, am, an, b4, ao, ap, b5, b6, aq int32
	var ar, as, at, au, b7, av, aw, b8, B, ax, b9, ay, ca, az, aA, aB int32
	var aC, cb, aD, b, d, f, cc, cd, ce, aE, w, s, aF, C, aG, cf int32
	var aH, D, aI, E, F, G, H, cg, aJ, ch, ci, aK, aL, aM, aN, aO int32
	var aP, aQ, cj, ck, cl, cm, cn, co, l, cp, cq, cr int32
	var cs, aR, aS, ct int64
	n = 0
	aT = m.G1
	if aT == 2 {
		goto e
	}
	o = l0
	i = l1
	I = n
	J = n
	K = n
	L = n
	x = n
f:
	a5 = m.G1
	if a5 == 2 {
		goto g
	}
	y = n
h:
	bc = m.G1
	if bc == 0 {
		goto i
	}
	g = I
	h = J
	j = K
	e = L
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	t = g
	u = h
l:
	bj = m.G1
	P = 0
	if base.B2i32(bj == P)|base.B2i32(y == P) != 0 {
		goto m
	}
	p = t
n:
	bQ = m.G1
	if bQ == 0 {
		goto o
	}
	ad = p
	ae = u
p:
	bZ = m.G1
	if bZ == 0 {
		goto q
	}
	af = ad
	A = ae
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	ag = af
	ah = A
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	ai = ag
	aj = ah
v:
	b2 = m.G1
	if b2 == 0 {
		goto w
	}
	ak = ai
	al = aj
x:
	b3 = m.G1
	if b3 == 0 {
		goto y
	}
	am = ak
	an = al
z:
	b4 = m.G1
	if b4 == 0 {
		goto A
	}
	ao = am
	ap = an
B:
	b5 = m.G1
	if b5 == 0 {
		goto C
	}
	at = ao
	au = ap
D:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	av = at
	aw = au
F:
	b8 = m.G1
	if b8 == 0 {
		goto G
	}
	B = av
	ax = aw
H:
	b9 = m.G1
	if b9 == 0 {
		goto I
	}
	az = ax
J:
	aA = B
	aB = az
	aC = e
K:
	cb = m.G1
	if cb != 0 {
		goto L
	}
	aD = 2
M:
	b = aA
	d = aD
	f = aC
a:
	cc = m.G1
	if cc == 0 {
		goto N
	}
	E = o
	F = i
	G = f
	H = x
O:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(y == 1) != 0 {
		goto P
	}
b:
	ci = m.G1
	if ci == 0 {
		goto Q
	}
R:
	m.StepsLeft = c
	return
e:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 28
	aX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	o = aY
	i = a4
	I = aZ
	J = a0
	K = a1
	L = a2
	x = a3
	goto f
c:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aQ
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aP
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 28
	m.StepsLeft = c
	return
g:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	y = bb
	goto h
i:
	bd = m.G0
	N = bd - 16
	m.G0 = N
	O = 10
	be = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	g = 16882974
	h = O
	j = N
	e = be - O
	goto j
k:
	switch e {
	case 0, 20, 53, 70, 79, 87, 102:
		b = g
		d = h
		f = e
		goto a
	default:
		goto b
	case 9:
	case 27:
		ad = g
		ae = h
		goto p
	case 32:
		af = g
		A = h
		goto r
	case 36:
		ag = g
		ah = h
		goto t
	case 42:
		ai = g
		aj = h
		goto v
	case 45, 59, 73, 75, 76, 114, 116, 127, 128, 129, 132, 134:
		ak = g
		al = h
		goto x
	case 98:
		am = g
		an = h
		goto z
	case 113:
		ao = g
		ap = h
		goto B
	case 124:
		at = g
		au = h
		goto D
	case 135:
		av = g
		aw = h
		goto F
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if bg != 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i+36)))
	if bh == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i+28)))
	t = o + 364
	u = bi
	goto l
m:
	Q = 0
	bk = m.G1
	if bk == 2 {
		goto S
	}
	v = t
	r = u
T:
	br = m.G1
	if br == 2 {
		goto U
	}
	S = Q
V:
	by = m.G1
	bz = m.G1
	if bz != 0 {
		goto W
	}
	T = base.B2i32(r == 0)
X:
	if by|T == 0 {
		goto Y
	}
Z:
	bB = m.G1
	U = 0
	if base.B2i32(bB == U)|base.B2i32(S == U) != 0 {
		goto aa
	}
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
ad:
	bE = m.G1
	if bE == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bP = m.G1
	if bP == 1 {
		aK = o
		aL = i
		aM = t
		aN = u
		aO = e
		aP = x
		aQ = 0
		goto c
	}
	p = W
	goto n
S:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	bq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	v = bp
	r = bq
	goto T
af:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = r
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	W = 0
	goto d
U:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	S = bx
	goto V
W:
	T = Q
	goto X
Y:
	bA = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if uint32(r) <= uint32(bA) {
		goto ad
	}
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn12441(m, 16864953, 16909519, 310, 16793404)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto af
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bF = *(*int32)(unsafe.Add(a, uint32(v+4)))
	W = bF + r<<3 - 8
	goto d
o:
	bR = *(*int32)(unsafe.Add(a, uint32(p+4)))
	switch bR - 1 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
	default:
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if bX != 15676 {
		goto b
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(ac+1))))
	if bY != 15933 {
		goto b
	}
	b = 16942274
	d = 3
	f = e
	goto a
ah:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	Z = bT - 42
	switch Z {
	case 0:
		B = q
		ax = Z
		goto H
	default:
		goto b
	case 19:
		goto ai
	case 22:
		goto aj
	}
ag:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Y = bS - 37
	switch Y {
	case 0, 1, 5, 6, 8, 10, 23, 25, 57, 87:
		b = X
		d = 1
		f = Y
		goto a
	default:
		goto b
	}
aj:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ab = bW - 43
	switch ab {
	case 0, 2:
		b = q
		d = 2
		f = ab
		goto a
	default:
		goto b
	}
ai:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	z = bU - 33
	bV = base.B2i32(29 < uint32(z))
	if 29 < uint32(z) {
		goto b
	}
	aa = int32(1) << (uint(z) % 32) & 939524097
	if aa != 0 {
		aA = q
		aB = aa
		aC = bV
		goto K
	}
	goto b
q:
	b = 16946089
	d = 2
	f = e
	goto a
s:
	b = 16793729
	d = A
	f = e
	goto a
u:
	b = 16941098
	d = 8
	f = e
	goto a
w:
	b = 16873544
	d = 5
	f = e
	goto a
y:
	b = 16852193
	d = 9
	f = e
	goto a
A:
	b = 16850907
	d = 3
	f = e
	goto a
C:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	aq = b6 & 4
	if aq != 0 {
		goto ak
	}
	ar = 16958421
al:
	if aq != 0 {
		goto am
	}
	as = 2
an:
	b = ar
	d = as
	f = e
	goto a
ak:
	ar = 16958420
	goto al
am:
	as = 3
	goto an
E:
	b = 16864109
	d = 4
	f = e
	goto a
G:
	b = 16867352
	d = 4
	f = e
	goto a
I:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ca = base.B2i32(ay != 42)
	if ay != 42 {
		goto b
	}
	az = ca
	goto J
L:
	aD = aB
	goto M
N:
	cd = *(*int32)(unsafe.Add(a, uint32(i+12)))
	ce = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aE = 0
	w = b
	s = d
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(s) < 8 {
		goto ap
	}
	aF = 8
	cs = *(*int64)(unsafe.Add(a, uint32(w)))
	aR = cs ^ base.I64_extend_i32_u(aE)*72340172838076673
	aS = -9187201950435737472
	if (72340172838076672-aR|aR)&aS == aS {
		w = w + aF
		s = s - aF
		goto ao
	}
aq:
	C = 0
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aG = C + w
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if cf == aE {
		D = aG
		goto as
	}
	aH = C + 1
	if s != aH {
		C = aH
		goto ar
	}
at:
	D = 0
as:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	if D != 0 {
		goto au
	}
	aI = d
av:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aI
	ct = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = ct
	E = o + 264
	F = o + 4
	G = cd
	H = ce
	goto O
ap:
	if s == 0 {
		goto at
	}
	goto aq
au:
	aI = D - b
	goto av
P:
	m.StepsLeft = c - 1
	Fn11537(m, F, E, H, G, 330, j)
	a = m.M
	c = m.StepsLeft
	aJ = 1
	ch = m.G1
	if ch == aJ {
		aK = E
		aL = F
		aM = b
		aN = d
		aO = G
		aP = H
		aQ = aJ
		goto c
	}
	goto b
Q:
	m.G0 = j + 16
	goto R
}
func Fn12050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bi, bj, bk, bl, bm, g, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, e, c, G, H, ab, I, aO, aP, aQ, C, bx, by, bz, bA, bB int32
	var bC, bD, h, bE, bF, aR, aS, bG, d, J, K, bH, aT, bI, aU, bJ int32
	var bK, bL, bM, bN, f, ac, i, bO, ad, aV, aW, aX, L, aY, bP, aZ int32
	var aw, a0, bQ, ax, bR, N, O, ae, P, Q, bS, a1, bT, bU, R, ay int32
	var az, a2, S, bV, T, af, D, bW, bX, bY, bZ, E, b0, a3, b1, b2 int32
	var y, b3, b4, b5, b6, ag, ah, ai, aj, b7, b8, ak, al, k, U, V int32
	var b9, a4, ca, a5, cb, aA, cc, a6, cd, ce, aB, a7, am, an, ao, aC int32
	var cf, ap, cg, ch, ci, cj, ck, z, cl, cm, cn, co, cp, cq, cr, aq int32
	var aD, aE, aF, aG, aH, a8, cs, ct, cu, cv, cw, cx, cy, a9, cz, ba int32
	var A, bb, cA, cB, aI, bc, bd, ar, cC, be, cD, cE, bf, w, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, B, cN, cO, cP, bg, cQ, aJ, cR, x, W int32
	var X, Y, Z, as, at, au, cS, cT, cU, cV, av, cW, bh, cX, cY, aa int32
	var cZ, c0, c1, aK, aL, aM, aN, c2, c3, c4, l, n, o, p, q, r int32
	var s, t, u, v, c5, c6, c7, c8, c9, da, j, db, dc, dd int32
	var de, df, dg, dh int64
	F = 0
	bi = m.G1
	if bi == 2 {
		goto g
	}
	e = l0
	c = l1
	G = l2
	H = l3
	ab = l4
	I = l5
	aO = F
	aP = F
	aQ = F
	C = F
h:
	bx = m.G1
	if bx == 2 {
		goto i
	}
	h = F
j:
	bE = m.G1
	if bE == 0 {
		goto k
	}
	d = aO
	J = aP
	K = aQ
l:
	bH = m.G1
	if K != 0 {
		goto m
	}
	aT = 1
n:
	if aT != 0 {
		goto o
	}
	x = c
	W = G
	X = H
	Y = ab
	Z = I
	as = J
	at = K
	au = C
p:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 6) != 0 {
		goto q
	}
r:
	cU = m.G1
	if cU == 0 {
		goto s
	}
	av = e
t:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 7) != 0 {
		goto u
	}
	aa = Z
v:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	aK = av
	aL = x
	aM = W
	aN = X
x:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(h == 8) != 0 {
		goto y
	}
b:
	c4 = m.G1
	if c4 == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
g:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 40
	bm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	br = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = bn
	c = bw
	G = bo
	H = bp
	ab = bq
	I = br
	aO = bs
	aP = bt
	aQ = bu
	C = bv
	goto h
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = v
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = u
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 40
	m.StepsLeft = b
	return
i:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	h = bD
	goto j
k:
	bF = m.G0
	aR = bF - 32
	m.G0 = aR
	aS = c + 196
	bG = *(*int32)(unsafe.Add(a, uint32(aS)))
	d = aR
	J = aS
	K = base.B2i32(bG != 165)
	goto l
m:
	aT = bH
	goto n
o:
	bI = m.G1
	aU = 0
	if base.B2i32(bI == aU)|base.B2i32(h == aU) != 0 {
		goto B
	}
C:
	bK = m.G1
	if bK == 0 {
		goto D
	}
	f = ab
	ac = J
	i = K
E:
	bO = m.G1
	if bO == 0 {
		goto F
	}
	N = G
	O = H
	ae = I
	P = ac
	Q = C
G:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
I:
	bU = m.G1
	if bU == 0 {
		goto J
	}
	R = N
	ay = O
	az = ae
	a2 = P
	S = Q
K:
	bV = m.G1
	if bV == 0 {
		goto L
	}
	T = ay
	af = az
	D = a2
M:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(h == 2) != 0 {
		goto N
	}
O:
	bY = m.G1
	if bY == 0 {
		goto P
	}
	E = af
Q:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
	y = T
S:
	b3 = m.G1
	if b3 == 0 {
		goto T
	}
	ag = R
	ah = y
	ai = D
	aj = S
U:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(h == 4) != 0 {
		goto V
	}
W:
	ak = ag
	al = ah
	k = E
	U = ai
	V = aj
c:
	b9 = m.G1
	if b9 == 0 {
		goto X
	}
	am = c
	an = ak
	ao = al
	aC = f
Y:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
	aJ = k
aa:
	cR = m.G1
	if cR == 0 {
		goto ab
	}
	x = am
	W = an
	X = ao
	Y = aC
	Z = aJ
	as = U
	at = i
	au = V
	goto p
B:
	m.StepsLeft = b - 1
	Fn11836(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		l = e
		n = c
		o = G
		p = H
		q = ab
		r = I
		s = J
		t = K
		u = C
		v = 0
		goto a
	}
	goto C
D:
	bL = *(*int32)(unsafe.Add(a, uint32(c+192)))
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	bN = *(*int32)(unsafe.Add(a, uint32(c+188)))
	f = bN
	ac = base.B2i32(bM != 3)
	i = bL
	goto E
F:
	if ac != 0 {
		R = G
		ay = H
		az = I
		a2 = ac
		S = C
		goto K
	}
	ad = 0
	aV = c + 288
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = aV
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 19
	L = *(*int32)(unsafe.Add(a, uint32(aW)))
	if L == 0 {
		ax = aX
		goto d
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(L+30))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(L+28))))
	if bP&1 == 0 {
		goto ae
	}
	aZ = 1
	if aY&aZ == 0 {
		ad = aZ
		aV = L
		goto ac
	}
	aw = 0
	a0 = 8
	bQ = base.B2i32(ad&1 == aw)
	if ad&1 == aw {
		ak = a0
		al = bQ
		k = aw
		U = ad
		V = C
		goto c
	}
	ax = a0
d:
	bR = *(*int32)(unsafe.Add(a, uint32(c+172)))
	N = ax
	O = c + 4
	ae = c + 276
	P = f - bR
	Q = i - f
	goto G
ae:
	if aY&1 == 0 {
		aW = L
		goto ad
	}
	ax = aX
	goto d
H:
	m.StepsLeft = b - 1
	Fn11531(m, O, ae, P, Q, N)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	bT = m.G1
	if bT == a1 {
		l = e
		n = c
		o = N
		p = O
		q = f
		r = ae
		s = P
		t = i
		u = Q
		v = a1
		goto a
	}
	goto I
J:
	ak = N
	al = O
	k = 0
	U = P
	V = Q
	goto c
L:
	T = ay & 4
	af = (az + 1) & 65535
	D = d + 24
	goto M
N:
	m.StepsLeft = b - 1
	Fn11876(m, D, c, R, T, 101, af)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		l = e
		n = c
		o = R
		p = T
		q = f
		r = af
		s = D
		t = i
		u = S
		v = 2
		goto a
	}
	goto O
P:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	E = bZ
	goto Q
R:
	a3 = 1
	m.StepsLeft = b - 1
	b1 = Fn11978(m, c, E, a3)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == a3 {
		l = e
		n = c
		o = R
		p = T
		q = f
		r = E
		s = D
		t = i
		u = S
		v = 3
		goto a
	}
	y = b1
	goto S
T:
	b4 = base.B2i32(y == 0)
	if y == 0 {
		ak = b4
		al = y
		k = E
		U = D
		V = S
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	b6 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	ag = c + 4
	ah = b6
	ai = c + 276
	aj = b5
	goto U
V:
	m.StepsLeft = b - 1
	Fn11531(m, ag, ai, aj, ah, 295)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		l = e
		n = c
		o = ag
		p = ah
		q = f
		r = E
		s = ai
		t = i
		u = aj
		v = 4
		goto a
	}
	goto W
X:
	a4 = c + 28
	ca = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = ca + 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	cb = *(*int32)(unsafe.Add(a, uint32(c+172)))
	aA = f - cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto af
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ce = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aB = i - f
	a7 = cd + (ce - aA)
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
	de = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = df
	am = cc
	an = a5
	ao = d + 8
	aC = aB
	goto Y
af:
	a6 = i - f
	aB = a6
	a7 = a6
	goto ag
Z:
	ap = 0
	cg = m.G1
	if cg == 2 {
		goto ah
	}
	aq = am
	aD = an
	aE = ap
	aF = ao
	aG = d
	aH = k
	a8 = ap
ai:
	cs = m.G1
	if cs == 2 {
		goto aj
	}
	a9 = ap
ak:
	cz = m.G1
	if cz == 0 {
		goto al
	}
	A = a8
	bb = ap
am:
	cA = m.G1
	if cA == 0 {
		goto an
	}
ao:
	cC = m.G1
	be = 0
	if base.B2i32(cC == be)|base.B2i32(a9 == be) != 0 {
		goto ap
	}
	bf = A
aq:
	w = bf
ar:
	cF = m.G1
	if cF == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cQ = m.G1
	if cQ == 1 {
		l = e
		n = am
		o = an
		p = ao
		q = aC
		r = k
		s = U
		t = i
		u = V
		v = 5
		goto a
	}
	aJ = bg
	goto aa
ah:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 28
	ck = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(z)))
	cm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(z)+12))
	co = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(z)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aq = cl
	aD = cr
	aE = cm
	aF = cn
	aG = co
	aH = cp
	a8 = cq
	goto ai
at:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aq
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = A
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 28
	bg = 0
	goto e
aj:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	a9 = cy
	goto ak
al:
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	A = ba
	bb = base.B2i32(ba == 0)
	goto am
an:
	if bb != 0 {
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(A+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(A+8)))
	bc = cB - aI
	bd = A + aI
	ar = (-12 - bd) & 3
	if uint32(bc) < uint32(ar) {
		goto f
	}
	if !(uint32(bc-ar) < 28) {
		*(*int32)(unsafe.Add(a, uint32(A+8))) = ar + aI + 28
		w = ar + (bd + 12)
		goto ar
	}
f:
	goto ao
ap:
	m.StepsLeft = b - 1
	cD = Fn11465(m, aq, 28, 4)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto at
	}
	bf = cD
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aD
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(aE)
	cG = 140
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(cG)
	dg = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dh
	bg = w
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	goto b
q:
	m.StepsLeft = b - 1
	Fn11876(m, e, x, W, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		l = e
		n = x
		o = W
		p = X
		q = Y
		r = Z
		s = as
		t = at
		u = au
		v = 6
		goto a
	}
	goto r
s:
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	av = cV
	goto t
u:
	bh = 1
	m.StepsLeft = b - 1
	cX = Fn11978(m, x, av, bh)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == bh {
		l = av
		n = x
		o = W
		p = X
		q = Y
		r = Z
		s = as
		t = at
		u = au
		v = 7
		goto a
	}
	aa = cX
	goto v
w:
	if aa == 0 {
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	aK = x + 4
	aL = x + 276
	aM = c0
	aN = c1
	goto x
y:
	m.StepsLeft = b - 1
	Fn11531(m, aK, aL, aM, aN, 295)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		l = aK
		n = aL
		o = aM
		p = aN
		q = Y
		r = aa
		s = as
		t = at
		u = au
		v = 8
		goto a
	}
	goto b
z:
	m.G0 = d + 32
	goto A
}
func Fn12269(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ev, ew, ex, ey, ez, y, eA, eB, eC, eD, eE, eF, eG, T, s int32
	var cx, cy, cz, U, ap, eH, eI, eJ, eK, eL, eM, eN, c, eO, eP, V int32
	var aq, d, ar, eQ, cA, eR, eS, w, eT, W, eU, eV, eW, as, e, eX int32
	var eY, eZ, t, at, au, e0, G, e1, e2, e3, e4, e5, H, e6, e7, e8 int32
	var e9, fa, fb, I, bl, cB, cC, av, aw, fc, fd, fe, ff, fg, fh, fi int32
	var ax, fj, fk, cD, cE, ay, X, fl, cF, fm, fn, az, fo, Y, fp, fq int32
	var cG, fr, aA, fs, cH, bm, bn, ft, fu, fv, fw, fx, cI, cJ, fy, fz int32
	var fA, bo, bp, bq, br, bs, fB, fC, fD, fE, fF, fG, J, fH, fI, fJ int32
	var cK, fK, fL, cL, Z, x, fM, fN, fO, aB, fP, cM, aC, z, aa, fQ int32
	var cN, K, fR, fS, fT, fU, fV, bt, fW, fX, fY, bu, aD, cO, fZ, f0 int32
	var f1, f2, f3, f4, f5, cP, f6, f7, p, bv, aE, f8, cQ, f9, ga, gb int32
	var gc, gd, cR, ge, gf, gg, gh, gi, gj, bw, gk, gl, gm, cS, gn, ab int32
	var gp, aF, gq, bx, gr, gs, gt, gu, gv, by, gw, gx, gy, f, cT, cU int32
	var gz, gA, gB, gC, gD, gE, gF, bz, gG, gH, gI, gJ, gK, gL, gM, cV int32
	var gN, cW, gO, cX, aG, aH, gP, gQ, aI, gR, cY, gS, cZ, gT, c0, bA int32
	var bB, gU, gV, bC, gW, c1, gX, c2, c3, c4, c5, gY, gZ, g0, g1, g2 int32
	var g3, bD, g4, g5, g6, g7, g8, aJ, c6, bE, aK, g9, bF, ha, hb, hc int32
	var hd, he, c7, hf, hg, ac, c8, hh, hi, hj, hk, hl, hm, hn, bG, ho int32
	var hp, c9, ad, da, hq, hr, db, hs, ht, hu, hv, bH, hw, dc, hx, hy int32
	var dd, de, hz, hA, hB, hC, hD, hE, df, hF, hG, hH, hI, hJ, dg, u int32
	var dh, ae, bI, hK, hL, hM, A, L, hN, bJ, hO, hP, hQ, hR, hS, di int32
	var hT, hU, bK, bL, hV, hW, hX, hY, hZ, h0, h1, bM, h2, dj, h3, h4 int32
	var bN, h5, h6, dk, h7, aL, h8, dl, h9, ia, dm, dn, do, ib, ic, id int32
	var ie, ig, ih, dp, ii, ij, ik, dq, il, af, im, in, io, v, ip, aM int32
	var iq, ir, is, it, iu, aN, iv, iw, ix, iy, q, dr, N, ds, iz, iA int32
	var iB, iC, iD, iE, iF, bO, iG, O, B, iH, iI, dt, du, bP, ag, ah int32
	var iJ, aO, bQ, bR, iK, dv, iL, iM, dw, iN, dx, bS, iO, dy, dz, bT int32
	var aP, bU, bV, iP, ai, aQ, aR, aS, iQ, dA, iR, iS, dB, dC, dD, dE int32
	var dF, iT, iU, iV, iW, iX, iY, aT, iZ, i0, i1, dG, i2, C, i3, P int32
	var i4, i5, i6, dH, bW, dI, i7, aU, i8, i9, ja, jb, jc, jd, je, jf int32
	var bX, jg, jh, ji, jj, jk, jl, jm, jn, dJ, jo, jp, jq, jr, js, jt int32
	var ju, dK, jv, jw, jx, jy, jz, jA, jB, Q, jC, aV, jD, jE, jF, jG int32
	var jH, aW, jI, jJ, jK, jL, r, dL, R, dM, jM, jN, jO, jP, jQ, jR int32
	var jS, bY, jT, S, D, jU, jV, dN, dO, bZ, aj, ak, jW, aX, b0, b1 int32
	var jX, dP, jY, jZ, dQ, j0, dR, b2, j1, dS, dT, b3, aY, b4, b5, j2 int32
	var al, aZ, a0, a1, j3, dU, j4, j5, dV, dW, dX, dY, dZ, j6, j7, j8 int32
	var j9, ka, kb, a2, kc, kd, ke, d0, kf, a3, kg, d1, a4, kh, d2, a5 int32
	var ki, kj, d3, kk, a6, d4, b6, b7, b8, b9, kl, d5, d6, a7, km, kn int32
	var ko, d7, kp, a8, ca, cb, cc, cd, ce, kq, kr, cf, ks, kt, ku, kv int32
	var kw, cg, kx, ky, kz, a9, ch, d8, kA, kB, kC, kD, kE, kF, kG, am int32
	var kH, kI, d9, kJ, ea, ci, kK, kL, an, kM, eb, ec, kN, kO, ed, kP int32
	var ba, ao, kQ, kR, kS, ee, kT, bb, kU, kV, bc, kW, kX, kY, cj, kZ int32
	var k0, k1, bd, be, bf, k2, k3, k4, k5, k6, k7, ck, k8, k9, la, lb int32
	var lc, ef, cl, cm, bg, cn, co, ld, bh, le, cp, lf, lg, lh, li, lj int32
	var cq, lk, ll, lm, g, eg, eh, ln, lo, lp, lq, lr, ls, lt, cr, lu int32
	var lv, lw, lx, ly, lz, lA, ei, lB, ej, lC, ek, bi, bj, lD, lE, bk int32
	var lF, el, lG, em, lH, en, cs, ct, lI, lJ, cu, lK, eo, lL, ep, eq int32
	var er, es, lM, lN, lO, lP, lQ, lR, cv, lS, lT, lU, lV, lW, lX, lY int32
	var lZ, l2, l3, l4, l5, cw, l6, l7, l8, l9, ma, mb, mc, md, et, me int32
	var mf, mg, mh, mi, mj, mk, eu, ml, mm, mn, mo, mp, mq, mr, h, i int32
	var j, k, l, n, o, ms, mt, mu, mv, mw, mx, E, my, mz, mA int32
	_ = f9
	F = 0
	ev = m.G1
	if ev == 2 {
		goto x
	}
	T = l0
	s = l1
	cx = F
	cy = F
	cz = F
	U = F
	ap = F
y:
	eH = m.G1
	if eH == 2 {
		goto z
	}
	c = F
A:
	eO = m.G1
	if eO == 0 {
		goto B
	}
	aq = cx
	d = cy
	ar = cz
C:
	eQ = m.G1
	cA = 0
	if base.B2i32(eQ == cA)|base.B2i32(c == cA) != 0 {
		goto D
	}
	w = ar
E:
	eT = m.G1
	if eT != 0 {
		goto F
	}
	W = base.B2i32(w == 2)
G:
	eU = m.G1
	if eU == 0 {
		goto H
	}
	as = T
	e = ap
I:
	eX = m.G1
	if eX == 0 {
		goto J
	}
	t = as
	at = W
	au = U
K:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(c == 1) != 0 {
		goto L
	}
M:
	fL = m.G1
	if fL == 0 {
		goto N
	}
	Z = at
	x = au
O:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(c == 2) != 0 {
		goto P
	}
	aB = w
Q:
	fP = m.G1
	if fP == 0 {
		goto R
	}
	aC = s
	z = Z
	aa = aB
S:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(c == 3) != 0 {
		goto T
	}
	ab = t
U:
	gp = m.G1
	if gp == 0 {
		goto V
	}
	aF = aC
W:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(c == 4) != 0 {
		goto X
	}
Y:
	g8 = m.G1
	if g8 == 0 {
		goto Z
	}
	bE = aF
	aK = aa
aa:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(c == 5) != 0 {
		goto ab
	}
ac:
	hJ = m.G1
	if hJ == 0 {
		goto ad
	}
	dg = ab
	u = bE
	dh = z
	ae = aK
	bI = x
ae:
	hK = m.G1
	if hK == 0 {
		goto af
	}
	A = dg
	L = dh
ag:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(c == 6) != 0 {
		goto ah
	}
	af = bI
ai:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(c == 7) != 0 {
		goto aj
	}
	v = ae
ak:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(c == 8) != 0 {
		goto al
	}
	C = L
am:
	i3 = m.G1
	if i3 != 0 {
		goto an
	}
	P = base.B2i32(C == 0)
ao:
	i4 = m.G1
	if i4 == 0 {
		goto ap
	}
	aU = A
aq:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(c == 9) != 0 {
		goto ar
	}
as:
	jB = m.G1
	if jB == 0 {
		goto at
	}
	Q = aU
au:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(c == 10) != 0 {
		goto av
	}
	a3 = C
aw:
	kg = m.G1
	if kg == 0 {
		goto ax
	}
	a4 = e
ay:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(c == 11) != 0 {
		goto az
	}
	d3 = Q
aA:
	kk = m.G1
	if kk == 0 {
		goto aB
	}
aC:
	a6 = d3
	d4 = u
	b6 = a3
	b7 = v
	b8 = P
	b9 = a4
aD:
	kl = m.G1
	if kl == 0 {
		goto aE
	}
	a7 = d4
aF:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(c == 12) != 0 {
		goto aG
	}
	d7 = a6
aH:
	kp = m.G1
	if kp == 0 {
		goto aI
	}
	a8 = d7
	ca = a7
	cb = b6
	cc = b7
	cd = b8
	ce = b9
aJ:
	kq = m.G1
	if kq == 0 {
		goto aK
	}
aL:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(c == 13) != 0 {
		goto aM
	}
aN:
	lc = m.G1
	if lc == 0 {
		goto aO
	}
	ef = a8
	cl = ca
	cm = cb
	bg = cc
	cn = cd
	co = ce
aP:
	ld = m.G1
	if ld != 0 {
		goto aQ
	}
	bh = d + 8
aR:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(c == 14) != 0 {
		goto aS
	}
aT:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(c == 15) != 0 {
		goto aU
	}
aV:
	mr = m.G1
	if mr == 0 {
		goto aW
	}
	m.StepsLeft = b
	return
x:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 28
	ez = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(y)))
	eB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(y)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(y)+24))
	eG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	T = eA
	s = eG
	cx = eB
	cy = eC
	cz = eD
	U = eE
	ap = eF
	goto y
a:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = o
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 4
	mx = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = n
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 28
	m.StepsLeft = b
	return
z:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	c = eN
	goto A
B:
	eP = m.G0
	V = eP - 176
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+172)) = 0
	aq = V + 168
	d = V
	ar = V + 172
	goto C
D:
	m.StepsLeft = b - 1
	eR = Fn12268(m, T, ar, aq)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		h = T
		i = s
		j = aq
		k = ar
		l = U
		n = ap
		o = 0
		goto a
	}
	w = eR
	goto E
F:
	W = aq
	goto G
H:
	if W != 0 {
		a8 = T
		ca = s
		cb = W
		cc = w
		cd = U
		ce = ap
		goto aJ
	}
	eV = *(*int32)(unsafe.Add(a, _consts[73]))
	eW = *(*int32)(unsafe.Add(a, _consts[103]))
	as = base.B2i32(eW != 1)
	e = eV
	goto I
J:
	if as != 0 {
		dg = as
		u = s
		dh = W
		ae = w
		bI = U
		goto ae
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)+168))
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+172))
	t = eZ
	at = eY
	au = d + 8
	goto K
L:
	G = 0
	e1 = m.G1
	if e1 == 2 {
		goto aX
	}
	I = au
	bl = G
	cB = G
	cC = G
	av = G
	aw = G
aY:
	fc = m.G1
	if fc == 2 {
		goto aZ
	}
	ax = G
a0:
	fj = m.G1
	if fj == 0 {
		goto a1
	}
	ay = cB
	X = cC
a2:
	fl = m.G1
	cF = 0
	if base.B2i32(fl == cF)|base.B2i32(ax == cF) != 0 {
		goto a3
	}
	az = bl
a4:
	fo = m.G1
	if fo == 0 {
		goto a5
	}
	Y = I
a6:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(ax == 1) != 0 {
		goto a7
	}
	aA = az
a8:
	fs = m.G1
	if fs == 0 {
		goto a9
	}
	bm = av
	bn = aw
ba:
	ft = m.G1
	if ft == 0 {
		goto bb
	}
bc:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(ax == 2) != 0 {
		goto bd
	}
be:
	fw = m.G1
	if fw == 0 {
		goto bf
	}
bg:
	fx = m.G1
	if fx != 0 {
		goto bh
	}
	cI = 1
bi:
	cJ = cI
bj:
	fy = m.G1
	if fy == 0 {
		goto bk
	}
h:
	fz = m.G1
	if fz == 0 {
		goto bl
	}
i:
	cK = 1
	fK = m.G1
	if fK == cK {
		h = t
		i = s
		j = at
		k = w
		l = au
		n = e
		o = cK
		goto a
	}
	goto M
aX:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 24
	e5 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(H)))
	e7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(H)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = e6
	bl = fb
	cB = e7
	cC = e8
	av = e9
	aw = fa
	goto aY
c:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = bs
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = br
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 24
	goto i
aZ:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	ax = fi
	goto a0
a1:
	fk = m.G0
	cD = fk - 16
	m.G0 = cD
	cE = 0
	base.MemoryFill(m, I, cE, int32(160))
	ay = cE
	X = cD
	goto a2
a3:
	m.StepsLeft = b - 1
	fm = Fn11466(m)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		bo = I
		bp = bl
		bq = av
		br = aw
		bs = 0
		goto c
	}
	az = fm
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(I))) = az
	Y = I + 8
	goto a6
a7:
	m.StepsLeft = b - 1
	fq = Fn11723(m)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fr = m.G1
	if fr == cG {
		bo = Y
		bp = az
		bq = av
		br = aw
		bs = cG
		goto c
	}
	aA = fq
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA
	m.StepsLeft = b - 1
	cH = Fn7006(m)
	a = m.M
	b = m.StepsLeft
	bm = cH + 1
	bn = cH
	goto ba
bb:
	switch bm {
	case 0:
		goto h
	case 1:
		cJ = ay
		goto bj
	case 2:
		goto bg
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bn
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn4989(m, 16905096, X)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		bo = Y
		bp = aA
		bq = bm
		br = bn
		bs = 2
		goto c
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	cI = ay
	goto bi
bk:
	m.StepsLeft = b - 1
	Fn11731(m, aA, cJ)
	a = m.M
	b = m.StepsLeft
	goto h
bl:
	fA = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = b - 1
	Fn11730(m, fA, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + 16
	goto i
N:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(cL+16))) = at
	Z = d + 8
	x = cL
	goto O
P:
	m.StepsLeft = b - 1
	fN = Fn6774(m, Z, w, t, 0)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		h = t
		i = s
		j = Z
		k = w
		l = x
		n = e
		o = 2
		goto a
	}
	aB = fN
	goto Q
R:
	if aB != 2 {
		ef = t
		cl = s
		cm = Z
		bg = aB
		cn = x
		co = e
		goto aP
	}
	cM = e + 624
	*(*int32)(unsafe.Add(a, uint32(cM))) = s
	aC = d + 40
	z = d + 4
	aa = cM
	goto S
T:
	cN = 2
	K = 0
	fR = m.G1
	if fR == cN {
		goto bm
	}
	bu = aC
	aD = z
	cO = K
bn:
	fZ = m.G1
	if fZ == 2 {
		goto bo
	}
	cP = K
bp:
	f6 = m.G1
	if f6 == 0 {
		goto bq
	}
	bv = bu
	aE = cO
br:
	f8 = m.G1
	cQ = 0
	if base.B2i32(f8 == cQ)|base.B2i32(cP == cQ) != 0 {
		goto bs
	}
bt:
	gb = m.G1
	if gb == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gn = m.G1
	if gn == 1 {
		h = t
		i = aC
		j = z
		k = aa
		l = x
		n = e
		o = 3
		goto a
	}
	ab = cS
	goto U
bm:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 12
	fV = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(bt)))
	fX = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	bu = fW
	aD = fX
	cO = fY
	goto bn
bv:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = 0
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = aE
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 12
	cS = 0
	goto j
bo:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	cP = f5
	goto bp
bq:
	f7 = m.G0
	p = f7 - 48
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = 20054376
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cN
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	bv = p + 8
	aE = p
	goto br
bs:
	m.StepsLeft = b - 1
	f9 = Fn5172(m, 3371, bv, aD)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		goto bv
	}
	goto bt
bu:
	gc = *(*int32)(unsafe.Add(a, uint32(aD)))
	gd = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	m.G0 = aE + 48
	if gc != 0 {
		goto bw
	}
	cR = gd
bx:
	cS = cR
	goto j
bw:
	cR = 0
	goto bx
V:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	aF = d + 8
	goto W
X:
	bx = 0
	gr = m.G1
	if gr == 2 {
		goto by
	}
	f = aF
	cT = bx
	cU = bx
bz:
	gz = m.G1
	if gz == 2 {
		goto bA
	}
	bz = bx
bB:
	gG = m.G1
	if gG == 0 {
		goto bC
	}
	aG = cT
	aH = cU
bD:
	gP = m.G1
	if gP == 0 {
		goto bE
	}
	aI = aH
bF:
	gR = m.G1
	cY = 0
	if base.B2i32(gR == cY)|base.B2i32(bz == cY) != 0 {
		goto bG
	}
bH:
	cZ = aI
bI:
	gT = m.G1
	if gT == 0 {
		goto bJ
	}
	bA = aG
	bB = cZ
bK:
	gU = m.G1
	if gU == 0 {
		goto bL
	}
	bC = f
bM:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(bz == 1) != 0 {
		goto bN
	}
d:
	g7 = m.G1
	if g7 == 1 {
		h = ab
		i = aF
		j = z
		k = aa
		l = x
		n = e
		o = 4
		goto a
	}
	goto Y
by:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 12
	gv = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(by)))
	gx = *(*int32)(unsafe.Add(a, uint32(by)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(by)+8))
	f = gw
	cT = gy
	cU = gx
	goto bz
k:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = c5
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = c2
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = c3
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 12
	goto d
bA:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	bz = gF
	goto bB
bC:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(f+152))))
	if gH != 1 {
		goto l
	}
	gI = *(*int32)(unsafe.Add(a, uint32(f+116)))
	gJ = *(*int32)(unsafe.Add(a, uint32(f+72)))
	m.StepsLeft = b - 1
	gK = Fn11792(m, gJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5720(m, gI, gK<<2)
	a = m.M
	b = m.StepsLeft
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(f+128))))
	if gL != 1 {
		goto l
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f+120)))
	m.StepsLeft = b - 1
	Fn5623(m, gM)
	a = m.M
	b = m.StepsLeft
l:
	cV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if cV != 0 {
		goto bO
	}
bP:
	gN = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn11468(m, gN)
	a = m.M
	b = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if cW != 0 {
		goto bQ
	}
bR:
	gO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn11724(m, gO)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aG = cX
	aH = base.B2i32(cX == 0)
	goto bD
bO:
	m.StepsLeft = b - 1
	Fn11834(m, cV)
	a = m.M
	b = m.StepsLeft
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn12126(m, cW)
	a = m.M
	b = m.StepsLeft
	goto bR
bE:
	if aH != 0 {
		cZ = aH
		goto bI
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(f+24)))
	aI = gQ
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn9447(m, aI, aG)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		c2 = f
		c3 = aG
		c4 = aI
		c5 = 0
		goto k
	}
	goto bH
bJ:
	c0 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bA = c0
	bB = base.B2i32(c0 == 0)
	goto bK
bL:
	if bB != 0 {
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bC = gV
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn9447(m, bC, bA)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	gX = m.G1
	if gX == c1 {
		c2 = bC
		c3 = bA
		c4 = bB
		c5 = c1
		goto k
	}
	goto d
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = base.B2i32(aJ == 0)
	if aJ == 0 {
		a6 = ab
		d4 = c6
		b6 = z
		b7 = aJ
		b8 = x
		b9 = e
		goto aD
	}
	bE = c6
	aK = aJ
	goto aa
ab:
	bF = 0
	ha = m.G1
	if ha == 2 {
		goto bS
	}
	ac = aK
	c8 = bF
bT:
	hh = m.G1
	if hh == 2 {
		goto bU
	}
	bG = bF
bV:
	ho = m.G1
	if ho == 0 {
		goto bW
	}
	ad = c8
	da = bF
bX:
	hq = m.G1
	if hq == 0 {
		goto bY
	}
bZ:
	hr = m.G1
	db = 0
	if base.B2i32(hr == db)|base.B2i32(bG == db) != 0 {
		goto b0
	}
b1:
	ht = m.G1
	if ht == 0 {
		goto b2
	}
b3:
	hu = m.G1
	if hu == 0 {
		goto b4
	}
	bH = ad
b5:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(bG == 1) != 0 {
		goto b6
	}
b7:
	hy = m.G1
	if hy == 0 {
		goto b8
	}
b9:
	hI = m.G1
	if hI == 1 {
		h = ab
		i = bE
		j = z
		k = aK
		l = x
		n = e
		o = 5
		goto a
	}
	goto ac
bS:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 8
	he = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(c7)))
	hg = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	ac = hf
	c8 = hg
	goto bT
m:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = de
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(df))) = ac
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = dd
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 8
	goto b9
bU:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 4
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	bG = hn
	goto bV
bW:
	hp = m.G0
	c9 = hp - 16
	m.G0 = c9
	ad = c9
	da = base.B2i32(4294967287 < uint32(ac-9))
	goto bX
bY:
	if da != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn4989(m, 16906043, ad)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		dd = ad
		de = 0
		goto m
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	m.StepsLeft = b - 1
	hv = Fn5140(m)
	a = m.M
	b = m.StepsLeft
	bH = hv
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn5165(m, bH, ac)
	a = m.M
	b = m.StepsLeft
	dc = 1
	hx = m.G1
	if hx == dc {
		dd = bH
		de = dc
		goto m
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	hL = *(*int32)(unsafe.Add(a, uint32(d)+168))
	hM = *(*int32)(unsafe.Add(a, uint32(d)+172))
	A = hM
	L = hL
	goto ag
ah:
	bJ = 0
	hO = m.G1
	if hO == 2 {
		goto ca
	}
	bK = bJ
	bL = bJ
cb:
	hV = m.G1
	if hV == 2 {
		goto cc
	}
	bM = bJ
cd:
	h2 = m.G1
	dj = 0
	if base.B2i32(h2 == dj)|base.B2i32(bM == dj) != 0 {
		goto ce
	}
	bN = bL
cf:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(bM == 1) != 0 {
		goto cg
	}
	aL = bK
ch:
	h8 = m.G1
	if h8 == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	il = m.G1
	if il == 1 {
		h = A
		i = u
		j = L
		k = ae
		l = bI
		n = e
		o = 6
		goto a
	}
	af = dq
	goto ai
ca:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 8
	hS = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(di)))
	hU = *(*int32)(unsafe.Add(a, uint32(di)+4))
	bK = hT
	bL = hU
	goto cb
o:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = do
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = bK
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = dn
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 8
	dq = 0
	goto n
cc:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	bM = h1
	goto cd
ce:
	m.StepsLeft = b - 1
	h3 = Fn7890(m)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		dn = bL
		do = 0
		goto o
	}
	bN = h3
	goto cf
cg:
	m.StepsLeft = b - 1
	h6 = Fn5532(m, 0, 16, 19472220)
	a = m.M
	b = m.StepsLeft
	dk = 1
	h7 = m.G1
	if h7 == dk {
		dn = bN
		do = dk
		goto o
	}
	aL = h6
	goto ch
ci:
	dl = aL + 20
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(aL+16))))
	if h9&1 != 0 {
		goto cj
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = ia
ck:
	*(*int32)(unsafe.Add(a, uint32(dm))) = bN
	dq = aL
	goto n
cj:
	dm = dl
	goto ck
aj:
	m.StepsLeft = b - 1
	in = Fn9016(m, af, A, ae, L)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		h = A
		i = u
		j = L
		k = ae
		l = af
		n = e
		o = 7
		goto a
	}
	v = in
	goto ak
al:
	aM = 0
	iq = m.G1
	if iq == 2 {
		goto cl
	}
	q = v
	dr = aM
	N = aM
	ds = aM
cm:
	iz = m.G1
	if iz == 2 {
		goto cn
	}
	bO = aM
co:
	iG = m.G1
	if iG == 0 {
		goto cp
	}
	O = dr
	B = ds
cq:
	iH = m.G1
	if iH == 0 {
		goto cr
	}
	bP = O
	ag = N
	ah = B
cs:
	iJ = m.G1
	if iJ == 0 {
		goto ct
	}
	bR = bP
cu:
	iK = m.G1
	dv = 0
	if base.B2i32(iK == dv)|base.B2i32(bO == dv) != 0 {
		goto cv
	}
cw:
	iM = m.G1
	if iM == 0 {
		goto cx
	}
	dw = bR
cy:
	iN = m.G1
	if iN == 0 {
		goto cz
	}
	dy = q
	dz = dw
cA:
	bT = dy
	aP = dz
	bU = ag
	bV = ah
p:
	iP = m.G1
	if iP == 0 {
		goto cB
	}
	ai = bT
	aQ = aP
	aR = bU
	aS = bV
e:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(bO == 1) != 0 {
		goto cC
	}
cD:
	iS = m.G1
	if iS == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	i2 = m.G1
	if i2 == 1 {
		h = A
		i = u
		j = L
		k = v
		l = af
		n = e
		o = 8
		goto a
	}
	C = dG
	goto am
cl:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 16
	iu = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(aN)))
	iw = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	q = iv
	dr = iw
	N = iy
	ds = ix
	goto cm
r:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = dF
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = dB
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = dD
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 16
	dG = 0
	goto q
cn:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 4
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	bO = iF
	goto co
cp:
	O = 0
	B = base.B2i32(q == 2)
	goto cq
cr:
	if B != 0 {
		bT = q
		aP = O
		bU = N
		bV = B
		goto p
	}
	if q == 0 {
		ai = q
		aQ = O
		aR = N
		aS = B
		goto e
	}
	if q&3 != 0 {
		ai = q
		aQ = O
		aR = N
		aS = B
		goto e
	}
	iI = *(*int32)(unsafe.Add(a, uint32(q)))
	if iI&31 != 12 {
		ai = q
		aQ = O
		aR = N
		aS = B
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(q+16)))
	du = dt & -2
	bP = du
	ag = dt
	ah = du
	goto cs
ct:
	aO = bP
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 19472284 {
		dw = aO
		goto cy
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aO+52)))
	if bQ != 0 {
		aO = bQ
		goto cF
	}
	bR = bQ
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn4999(m, ah, 19472284)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		dB = q
		dC = bR
		dD = ag
		dE = ah
		dF = 0
		goto r
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	dx = q + 20
	bS = ag & 1
	if bS != 0 {
		bT = bS
		aP = dx
		bU = ag
		bV = ah
		goto p
	}
	iO = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = bS
	dz = iO
	goto cA
cB:
	dG = aP
	goto q
cC:
	m.StepsLeft = b - 1
	Fn5000(m, ai, 16916935)
	a = m.M
	b = m.StepsLeft
	dA = 1
	iR = m.G1
	if iR == dA {
		dB = ai
		dC = aQ
		dD = aR
		dE = aS
		dF = dA
		goto r
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	P = af
	goto ao
ap:
	if P == 0 {
		goto cG
	}
cH:
	i6 = m.G0
	dH = 16
	bW = i6 - dH
	m.G0 = bW
	m.StepsLeft = b - 1
	dI = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = dI
	i7 = *(*int32)(unsafe.Add(a, uint32(dI+76)))
	m.G0 = bW + dH
	aU = i7
	goto aq
cG:
	i5 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if i5 != 0 {
		Q = A
		goto au
	}
	m.StepsLeft = b - 1
	Fn7287(m, C)
	a = m.M
	b = m.StepsLeft
	goto cH
ar:
	i9 = m.G1
	if i9 == 2 {
		goto cI
	}
	bX = aU
cJ:
	jg = m.G1
	jh = m.G1
	if jh == 2 {
		goto cK
	}
	dJ = 0
cL:
	if base.B2i32(jg == 0)|base.B2i32(dJ == 0) != 0 {
		goto cM
	}
cN:
	jp = m.G1
	if jp == 0 {
		goto cO
	}
cP:
	jA = m.G1
	if jA == 1 {
		h = aU
		i = u
		j = C
		k = v
		l = P
		n = e
		o = 9
		goto a
	}
	goto as
cI:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	bX = jf
	goto cJ
cQ:
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = 0
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	dK = 4
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + dK
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = bX
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + dK
	goto cP
cK:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	dJ = jn
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn5154(m, bX, 6, 10)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		goto cQ
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	aV = 0
	jD = m.G1
	if jD == 2 {
		goto cR
	}
	r = v
	dL = aV
	R = aV
	dM = aV
cS:
	jM = m.G1
	if jM == 2 {
		goto cT
	}
	bY = aV
cU:
	jT = m.G1
	if jT == 0 {
		goto cV
	}
	S = dL
	D = dM
cW:
	jU = m.G1
	if jU == 0 {
		goto cX
	}
	bZ = S
	aj = R
	ak = D
cY:
	jW = m.G1
	if jW == 0 {
		goto cZ
	}
	b1 = bZ
c0:
	jX = m.G1
	dP = 0
	if base.B2i32(jX == dP)|base.B2i32(bY == dP) != 0 {
		goto c1
	}
c2:
	jZ = m.G1
	if jZ == 0 {
		goto c3
	}
	dQ = b1
c4:
	j0 = m.G1
	if j0 == 0 {
		goto c5
	}
	dS = r
	dT = dQ
c6:
	b3 = dS
	aY = dT
	b4 = aj
	b5 = ak
s:
	j2 = m.G1
	if j2 == 0 {
		goto c7
	}
	al = b3
	aZ = aY
	a0 = b4
	a1 = b5
f:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(bY == 1) != 0 {
		goto c8
	}
c9:
	j5 = m.G1
	if j5 == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kf = m.G1
	if kf == 1 {
		h = Q
		i = u
		j = C
		k = v
		l = P
		n = e
		o = 10
		goto a
	}
	a3 = d0
	goto aw
cR:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 16
	jH = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(jH)))
	jI = *(*int32)(unsafe.Add(a, uint32(aW)))
	jJ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	jL = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	r = jI
	dL = jJ
	R = jL
	dM = jK
	goto cS
u:
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = dZ
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 4
	kb = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = dV
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = dW
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = dX
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 16
	d0 = 0
	goto t
cT:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	bY = jS
	goto cU
cV:
	S = 0
	D = base.B2i32(r == 2)
	goto cW
cX:
	if D != 0 {
		b3 = r
		aY = S
		b4 = R
		b5 = D
		goto s
	}
	if r == 0 {
		al = r
		aZ = S
		a0 = R
		a1 = D
		goto f
	}
	if r&3 != 0 {
		al = r
		aZ = S
		a0 = R
		a1 = D
		goto f
	}
	jV = *(*int32)(unsafe.Add(a, uint32(r)))
	if jV&31 != 12 {
		al = r
		aZ = S
		a0 = R
		a1 = D
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(r+16)))
	dO = dN & -2
	bZ = dO
	aj = dN
	ak = dO
	goto cY
cZ:
	aX = bZ
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX == 19472284 {
		dQ = aX
		goto c4
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aX+52)))
	if b0 != 0 {
		aX = b0
		goto db
	}
	b1 = b0
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn4999(m, ak, 19472284)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		dV = r
		dW = b1
		dX = aj
		dY = ak
		dZ = 0
		goto u
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	dR = r + 20
	b2 = aj & 1
	if b2 != 0 {
		b3 = b2
		aY = dR
		b4 = aj
		b5 = ak
		goto s
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = b2
	dT = j1
	goto c6
c7:
	d0 = aY
	goto t
c8:
	m.StepsLeft = b - 1
	Fn5000(m, al, 16916935)
	a = m.M
	b = m.StepsLeft
	dU = 1
	j4 = m.G1
	if j4 == dU {
		dV = al
		dW = aZ
		dX = a0
		dY = a1
		dZ = dU
		goto u
	}
	goto c9
da:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	d1 = e + 624
	*(*int32)(unsafe.Add(a, uint32(d1))) = u
	a4 = d1
	goto ay
az:
	d2 = 2
	a5 = 0
	m.StepsLeft = b - 1
	ki = Fn7008(m, v, Q, Q, d2, a5, a5, a5, a5, 20054376, d2)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		h = Q
		i = u
		j = a3
		k = v
		l = P
		n = a4
		o = 11
		goto a
	}
	d3 = ki
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	m.StepsLeft = b - 1
	Fn7287(m, a3)
	a = m.M
	b = m.StepsLeft
	goto aC
aE:
	d5 = *(*int32)(unsafe.Add(a, _consts[100]))
	if d5 != 0 {
		goto dc
	}
	d6 = 20100480
dd:
	a7 = d6
	goto aF
dc:
	d6 = d5
	goto dd
aG:
	m.StepsLeft = b - 1
	kn = Fn11044(m, a6, a7)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		h = a6
		i = a7
		j = b6
		k = b7
		l = b8
		n = b9
		o = 12
		goto a
	}
	d7 = kn
	goto aH
aI:
	m.G0 = d + 176
	m.StepsLeft = b
	return
aK:
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	goto aL
aM:
	cf = 0
	ks = m.G1
	if ks == 2 {
		goto de
	}
	a9 = 16871787
	ch = d
	d8 = cf
df:
	kA = m.G1
	if kA == 2 {
		goto dg
	}
	am = cf
dh:
	kH = m.G1
	if kH == 0 {
		goto di
	}
	ea = cf
	ci = d8
dj:
	kK = m.G1
	if kK == 0 {
		goto dk
	}
	an = ch
dl:
	kM = m.G1
	eb = 0
	if base.B2i32(kM == eb)|base.B2i32(am == eb) != 0 {
		goto dm
	}
	ed = a9
dn:
	kP = m.G1
	if kP == 0 {
		goto do
	}
	ba = ed
	ao = an
dp:
	kQ = m.G1
	if kQ == 0 {
		goto dq
	}
dr:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(am == 1) != 0 {
		goto ds
	}
	bb = ao
dt:
	kU = m.G1
	if kU == 0 {
		goto du
	}
	bc = ba
dv:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(am == 2) != 0 {
		goto dw
	}
	cj = bc
dx:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(am == 3) != 0 {
		goto dy
	}
dz:
	k1 = m.G1
	if k1 == 0 {
		goto dA
	}
dB:
	lb = m.G1
	if lb == 1 {
		h = a8
		i = ca
		j = cb
		k = cc
		l = cd
		n = ce
		o = 13
		goto a
	}
	goto aN
de:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 12
	kw = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = *(*int32)(unsafe.Add(a, uint32(cg)))
	ky = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	a9 = kx
	ch = ky
	d8 = kz
	goto df
b:
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = bf
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 4
	k7 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = bd
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = ci
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 12
	goto dB
dg:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 4
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	am = kG
	goto dh
di:
	kI = m.G0
	d9 = kI - 16
	m.G0 = d9
	m.StepsLeft = b - 1
	kJ = Fn10080(m)
	a = m.M
	b = m.StepsLeft
	ea = kJ
	ci = d9
	goto dj
dk:
	if ea != 0 {
		ba = a9
		ao = ch
		goto dp
	}
	kL = *(*int32)(unsafe.Add(a, _consts[69]))
	an = kL
	goto dl
dm:
	ec = 1
	m.StepsLeft = b - 1
	kN = Fn12537(m, 17009052, 34, ec, an)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == ec {
		bd = a9
		be = an
		bf = 0
		goto b
	}
	ed = kN
	goto dn
do:
	m.StepsLeft = b - 1
	Fn11334(m, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = ao
	goto dr
ds:
	m.StepsLeft = b - 1
	kS = Fn9280(m, ba, ao)
	a = m.M
	b = m.StepsLeft
	ee = 1
	kT = m.G1
	if kT == ee {
		bd = ba
		be = ao
		bf = ee
		goto b
	}
	bb = kS
	goto dt
du:
	kV = *(*int32)(unsafe.Add(a, _consts[104]))
	bc = kV
	goto dv
dw:
	m.StepsLeft = b - 1
	kX = Fn4963(m, bc, bb)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		bd = bc
		be = bb
		bf = 2
		goto b
	}
	cj = kX
	goto dx
dy:
	m.StepsLeft = b - 1
	Fn5156(m, cj)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		bd = cj
		be = bb
		bf = 3
		goto b
	}
	goto dz
dA:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	bh = ef
	goto aR
aS:
	cp = 0
	lf = m.G1
	if lf == 2 {
		goto dC
	}
	g = bh
	eg = cp
	eh = cp
dD:
	ln = m.G1
	if ln == 2 {
		goto dE
	}
	cr = cp
dF:
	lu = m.G1
	if lu == 0 {
		goto dG
	}
	bi = eg
	bj = eh
dH:
	lD = m.G1
	if lD == 0 {
		goto dI
	}
	bk = bj
dJ:
	lF = m.G1
	el = 0
	if base.B2i32(lF == el)|base.B2i32(cr == el) != 0 {
		goto dK
	}
dL:
	em = bk
dM:
	lH = m.G1
	if lH == 0 {
		goto dN
	}
	cs = bi
	ct = em
dO:
	lI = m.G1
	if lI == 0 {
		goto dP
	}
	cu = g
dQ:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(cr == 1) != 0 {
		goto dR
	}
g:
	lV = m.G1
	if lV == 1 {
		h = bh
		i = cl
		j = cm
		k = bg
		l = cn
		n = co
		o = 14
		goto a
	}
	goto aT
dC:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 12
	lj = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(lj)))
	lk = *(*int32)(unsafe.Add(a, uint32(cq)))
	ll = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	g = lk
	eg = lm
	eh = ll
	goto dD
v:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = es
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ep
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = eq
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 12
	goto g
dE:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 4
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	cr = lt
	goto dF
dG:
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(g+152))))
	if lv != 1 {
		goto w
	}
	lw = *(*int32)(unsafe.Add(a, uint32(g+116)))
	lx = *(*int32)(unsafe.Add(a, uint32(g+72)))
	m.StepsLeft = b - 1
	ly = Fn11792(m, lx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5720(m, lw, ly<<2)
	a = m.M
	b = m.StepsLeft
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(g+128))))
	if lz != 1 {
		goto w
	}
	lA = *(*int32)(unsafe.Add(a, uint32(g+120)))
	m.StepsLeft = b - 1
	Fn5623(m, lA)
	a = m.M
	b = m.StepsLeft
w:
	ei = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ei != 0 {
		goto dS
	}
dT:
	lB = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn11468(m, lB)
	a = m.M
	b = m.StepsLeft
	ej = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ej != 0 {
		goto dU
	}
dV:
	lC = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn11724(m, lC)
	a = m.M
	b = m.StepsLeft
	ek = *(*int32)(unsafe.Add(a, uint32(g+28)))
	bi = ek
	bj = base.B2i32(ek == 0)
	goto dH
dS:
	m.StepsLeft = b - 1
	Fn11834(m, ei)
	a = m.M
	b = m.StepsLeft
	goto dT
dU:
	m.StepsLeft = b - 1
	Fn12126(m, ej)
	a = m.M
	b = m.StepsLeft
	goto dV
dI:
	if bj != 0 {
		em = bj
		goto dM
	}
	lE = *(*int32)(unsafe.Add(a, uint32(g+24)))
	bk = lE
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn9447(m, bk, bi)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		ep = g
		eq = bi
		er = bk
		es = 0
		goto v
	}
	goto dL
dN:
	en = *(*int32)(unsafe.Add(a, uint32(g+20)))
	cs = en
	ct = base.B2i32(en == 0)
	goto dO
dP:
	if ct != 0 {
		goto g
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cu = lJ
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn9447(m, cu, cs)
	a = m.M
	b = m.StepsLeft
	eo = 1
	lL = m.G1
	if lL == eo {
		ep = cu
		eq = cs
		er = ct
		es = eo
		goto v
	}
	goto g
aU:
	lX = m.G1
	if lX == 2 {
		goto dW
	}
	cw = bg
dX:
	l6 = m.G1
	l7 = m.G1
	if l7 == 2 {
		goto dY
	}
	et = 0
dZ:
	if base.B2i32(l6 == 0)|base.B2i32(et == 0) != 0 {
		goto d0
	}
d1:
	mf = m.G1
	if mf == 0 {
		goto d2
	}
d3:
	mq = m.G1
	if mq == 1 {
		h = bh
		i = cl
		j = cm
		k = bg
		l = cn
		n = co
		o = 15
		goto a
	}
	goto aV
dW:
	lY = m.G2
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l2 - 4
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	cw = l5
	goto dX
d4:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = 0
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	eu = 4
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + eu
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = cw
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + eu
	goto d3
dY:
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma - 4
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	et = md
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn5154(m, cw, 6, 10)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		goto d4
	}
	goto d1
d2:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	base.Wasm_trap_unreachable()
	for {
	}
}
