package p98

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p88"
	"unsafe"
)

func Fn217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, cs, ct, cu, cv, cw, t, cx, cy, cz, cA, cB, cC, c, d, D int32
	var aZ, a0, a1, cD, cE, cF, cG, cH, cI, cJ, f, cK, cL, ar, a2, cM int32
	var E, e, p, cN, cO, a3, a4, a5, cP, T, u, cQ, a6, a7, cR, cS int32
	var cT, cU, cV, U, cW, cX, cY, cZ, V, as, at, au, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, a8, a9, c8, c9, ba, da, db, dc, dd, de, df, dg int32
	var W, dh, di, dj, bb, dk, v, dl, dm, bc, dn, do, dp, dq, dr, bd int32
	var ds, dt, q, F, du, dv, dw, dx, dy, dz, dA, av, dB, dC, be, dD int32
	var G, dE, bf, dF, dG, dH, bg, dI, dJ, bh, dK, dL, dM, dN, dO, dP int32
	var bi, dQ, dR, dS, bj, dT, dU, bk, aw, dV, X, dW, Y, H, dX, bl int32
	var dY, dZ, d0, d1, d2, Z, d3, d4, d5, d6, aa, ax, ay, az, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, bm, bn, ef, eg, bo, eh, ei, ej, ek, el int32
	var em, en, ab, eo, ep, eq, bp, er, I, es, et, bq, eu, ev, ew, ex int32
	var ey, br, ez, eA, r, J, eB, eC, eD, eE, eF, eG, eH, aA, eI, eJ int32
	var bs, eK, K, eL, bt, eM, eN, eO, bu, eP, eQ, bv, eR, eS, eT, eU int32
	var eV, eW, bw, eX, eY, eZ, e0, aB, aC, e1, bx, e2, e3, L, ac, e4 int32
	var aD, ad, e5, e6, aE, ae, by, aF, aG, bz, bA, bB, bC, aH, e7, bD int32
	var bE, bF, e8, bG, e9, fa, w, af, n, fb, N, fc, bH, fd, fe, ff int32
	var fg, bI, aI, fh, fi, fj, fk, bJ, fl, bK, O, bL, fm, fn, ag, bM int32
	var fo, bN, fp, fq, fr, bO, aJ, fs, ft, fu, fv, bP, ah, ai, fw, fx int32
	var fy, fz, fA, bQ, fB, bR, P, x, bS, bT, fC, Q, fD, fE, fF, fG int32
	var fH, y, fI, fJ, fK, fL, fM, fN, o, z, aK, bU, bV, aL, fO, fP int32
	var fQ, fR, fS, fT, fU, aM, fV, fW, aN, fX, A, aj, fY, bW, fZ, bX int32
	var f0, f1, aO, f2, R, f3, bY, f4, f5, bZ, b0, s, aP, aQ, f6, f7 int32
	var f8, b1, ak, b2, b3, f9, b4, ga, gb, gc, b5, b6, gd, ge, gf, gg int32
	var b7, b8, b9, ca, gh, gi, gj, gk, gl, gm, B, gn, gp, gq, gr, gs int32
	var gt, al, cb, am, aR, gu, gv, aS, aT, gw, cc, gx, an, ao, gy, cd int32
	var gz, ce, gA, gB, gC, cf, aU, gD, cg, gE, gF, ch, ci, cj, ck, cl int32
	var gG, cm, aV, ap, aW, aX, gH, gI, aq, gJ, gK, gL, cn, co, cp, cq int32
	var cr, gM, gN, aY, gO, gP, gQ, g, h, i, j, k, l, gR, gS, gT int32
	var gU, gV, gW, C, gX, gY, gZ int32
	S = 0
	cs = m.G1
	if cs == 2 {
		goto t
	}
	c = l0
	d = l1
	D = l2
	aZ = S
	a0 = S
	a1 = S
u:
	cD = m.G1
	if cD == 2 {
		goto v
	}
	f = S
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	E = aZ
	e = a0
	p = a1
y:
	cN = m.G1
	if cN == 0 {
		goto z
	}
	T = D
	u = E
A:
	cQ = m.G1
	a6 = 0
	if base.B2i32(cQ == a6)|base.B2i32(f == a6) != 0 {
		goto B
	}
	v = T
C:
	dl = m.G1
	if dl == 0 {
		goto D
	}
E:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
G:
	dU = m.G1
	if dU == 0 {
		aB = v
		aC = u
		goto d
	}
	bk = v
	aw = u
H:
	dV = m.G1
	if dV == 0 {
		goto I
	}
	Y = bk
	H = aw
J:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 2) != 0 {
		goto K
	}
	I = Y
L:
	es = m.G1
	if es == 0 {
		goto M
	}
N:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
P:
	aB = I
	aC = H
d:
	e1 = m.G1
	if e1 == 0 {
		goto Q
	}
	L = aB
	ac = aC
R:
	e4 = m.G1
	if e4 == 0 {
		goto S
	}
	w = L
	af = ac
	n = p
T:
	fb = m.G1
	if fb == 0 {
		goto U
	}
	N = af
V:
	fc = m.G1
	if N != 0 {
		goto W
	}
	bH = 1
X:
	if bH != 0 {
		goto Y
	}
	aI = w
Z:
	fh = m.G1
	if fh == 0 {
		goto aa
	}
	O = aI
	bL = N
ab:
	fm = m.G1
	fn = m.G1
	if fn != 0 {
		goto ac
	}
	ag = base.B2i32(O != n)
ad:
	if ag != 0 {
		goto ae
	}
	bM = 1
af:
	if bM != 0 {
		goto ag
	}
	aJ = O
ah:
	fs = m.G1
	if fs == 0 {
		goto ai
	}
	ah = aJ
	ai = ag
aj:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(f == 6) != 0 {
		goto ak
	}
al:
	fy = m.G1
	fz = m.G1
	if fz != 0 {
		goto am
	}
	fA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bQ = fA - 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bQ
	fB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	P = bR
	x = bQ
	bS = base.B2i32(bR == 0)
an:
	if bS != 0 {
		goto ao
	}
	bT = 1
ap:
	if bT == 0 {
		aS = d
		aT = P
		goto e
	}
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(f == 7) != 0 {
		goto aq
	}
ar:
	gs = m.G1
	if gs == 0 {
		goto as
	}
	am = d
	aR = P
at:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 8) != 0 {
		goto au
	}
av:
	aS = am
	aT = aR
e:
	gw = m.G1
	if gw == 0 {
		goto aw
	}
	an = aS
	ao = aT
ax:
	gy = m.G1
	if ao != 0 {
		goto ay
	}
	cd = 1
az:
	if cd != 0 {
		goto aA
	}
	aU = an
aB:
	gD = m.G1
	if gD == 0 {
		goto aC
	}
	ch = ao
aD:
	ci = c
	cj = aU
	ck = ch
	cl = x
aE:
	gG = m.G1
	if gG == 0 {
		goto aF
	}
	cm = ci
	aV = cj
	ap = ck
	aW = cl
	aX = n
aG:
	gH = m.G1
	if gH == 0 {
		goto aH
	}
	aq = cm
aI:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(f == 10) != 0 {
		goto aJ
	}
aK:
	gL = m.G1
	if gL == 0 {
		goto aL
	}
	cn = aq
	co = aV
	cp = ap
	cq = aW
	cr = aX
aM:
	gM = m.G1
	if gM == 0 {
		goto aN
	}
	aY = cn
aO:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 11) != 0 {
		goto aP
	}
aQ:
	gQ = m.G1
	if gQ == 0 {
		goto aR
	}
	m.StepsLeft = b
	return
t:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 24
	cw = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = cx
	d = cC
	D = cy
	aZ = cz
	a0 = cA
	a1 = cB
	goto u
a:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = l
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = k
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 24
	m.StepsLeft = b
	return
v:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	f = cJ
	goto w
x:
	cL = m.G0
	ar = cL - 32
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = D
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+41)))
	E = a2
	e = ar
	p = base.B2i32(cM != 1)
	goto y
z:
	if p != 0 {
		bk = D
		aw = E
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(E)+40)))
	if cO != 0 {
		goto aS
	}
	a3 = 0
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if a4&-3 != 0 {
		goto aU
	}
	a5 = 2
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a5
	cP = *(*int32)(unsafe.Add(a, _consts[2]))
	T = cP
	u = e + 12
	goto A
aS:
	a3 = 6
	goto aT
aU:
	a5 = a4
	goto aV
B:
	a7 = 2
	cR = m.G1
	if cR == a7 {
		goto aW
	}
	V = T
	as = 3
	at = u
	au = a7
aX:
	c0 = m.G1
	c1 = m.G1
	if c1 == 2 {
		goto aY
	}
	a8 = 0
aZ:
	if base.B2i32(c0 == 0)|base.B2i32(a8 == 0) != 0 {
		goto a0
	}
	ba = V
a1:
	da = m.G1
	if da == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dk = m.G1
	if dk == 1 {
		g = c
		h = d
		i = T
		j = u
		k = p
		l = 0
		goto a
	}
	v = bb
	goto C
aW:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 16
	cV = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(U)))
	cX = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = cW
	as = cX
	at = cY
	au = cZ
	goto aX
a3:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a9
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = au
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 16
	bb = 0
	goto f
aY:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a8 = c7
	goto aZ
a0:
	a9 = 0
	m.StepsLeft = b - 1
	c8 = Fn7973(m, V, as, at, au, a9)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto a3
	}
	ba = c8
	goto a1
a2:
	bb = ba
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = v
	goto E
F:
	bc = 0
	dn = m.G1
	if dn == 2 {
		goto a4
	}
	q = v
	F = 8
a5:
	du = m.G1
	if du == 2 {
		goto a6
	}
	av = bc
a7:
	dB = m.G1
	dC = m.G1
	if dC != 0 {
		goto a8
	}
	be = base.B2i32(F == 12)
a9:
	if dB|be == 0 {
		goto ba
	}
	dE = m.G1
	bf = 0
	if base.B2i32(dE == bf)|base.B2i32(av == bf) != 0 {
		goto bb
	}
bc:
	dG = m.G1
	if dG == 0 {
		goto bd
	}
g:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(av == 1) != 0 {
		goto be
	}
bf:
	dJ = m.G1
	if dJ == 0 {
		goto bg
	}
h:
	bj = 1
	dT = m.G1
	if dT == bj {
		g = c
		h = d
		i = v
		j = u
		k = p
		l = bj
		goto a
	}
	goto G
a4:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(bd)))
	dt = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	q = ds
	F = dt
	goto a5
i:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bh
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = q
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = F
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	goto h
a6:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	av = dA
	goto a7
a8:
	be = bc
	goto a9
ba:
	if q == 0 {
		goto j
	}
	if q&3 != 0 {
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	G = dD & 31
b:
	if F != G {
		goto g
	}
	goto h
j:
	switch base.I32_rotl(q, int32(31)) {
	case 0:
		G = 19
		goto b
	case 1:
		goto bh
	default:
	case 3:
		goto bi
	case 5:
		goto g
	}
	G = q&1 | 20
	goto b
bi:
	G = 18
	goto b
bh:
	G = 17
	goto b
bb:
	m.StepsLeft = b - 1
	Fn4995(m, 16858939, 428, 16876102, 16938621)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		bh = 0
		goto i
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	Fn4962(m, q, F)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dI = m.G1
	if dI == bg {
		bh = bg
		goto i
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	X = *(*int32)(unsafe.Add(a, uint32(aw)+44))
	dW = base.B2i32(X == 0)
	if X == 0 {
		aB = X
		aC = dW
		goto d
	}
	Y = X
	H = e + 28
	goto J
K:
	bl = 2
	dY = m.G1
	if dY == bl {
		goto bj
	}
	aa = Y
	ax = 1
	ay = H
	az = bl
bk:
	d7 = m.G1
	d8 = m.G1
	if d8 == 2 {
		goto bl
	}
	bm = 0
bm:
	if base.B2i32(d7 == 0)|base.B2i32(bm == 0) != 0 {
		goto bn
	}
	bo = aa
bo:
	eh = m.G1
	if eh == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	er = m.G1
	if er == 1 {
		g = c
		h = d
		i = Y
		j = H
		k = p
		l = 2
		goto a
	}
	I = bp
	goto L
bj:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 16
	d2 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	d4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = d3
	ax = d4
	ay = d5
	az = d6
	goto bk
bq:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = bn
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = az
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 16
	bp = 0
	goto k
bl:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bm = ee
	goto bm
bn:
	bn = 0
	m.StepsLeft = b - 1
	ef = Fn7973(m, aa, ax, ay, az, bn)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto bq
	}
	bo = ef
	goto bo
bp:
	bp = bo
	goto k
M:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	goto N
O:
	bq = 0
	eu = m.G1
	if eu == 2 {
		goto br
	}
	r = I
	J = 8
bs:
	eB = m.G1
	if eB == 2 {
		goto bt
	}
	aA = bq
bu:
	eI = m.G1
	eJ = m.G1
	if eJ != 0 {
		goto bv
	}
	bs = base.B2i32(J == 12)
bw:
	if eI|bs == 0 {
		goto bx
	}
	eL = m.G1
	bt = 0
	if base.B2i32(eL == bt)|base.B2i32(aA == bt) != 0 {
		goto by
	}
bz:
	eN = m.G1
	if eN == 0 {
		goto bA
	}
l:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(aA == 1) != 0 {
		goto bB
	}
bC:
	eQ = m.G1
	if eQ == 0 {
		goto bD
	}
m:
	e0 = m.G1
	if e0 == 1 {
		g = c
		h = d
		i = I
		j = H
		k = p
		l = 3
		goto a
	}
	goto P
br:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 8
	ey = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(br)))
	eA = *(*int32)(unsafe.Add(a, uint32(br)+4))
	r = ez
	J = eA
	goto bs
n:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = bv
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = r
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = J
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 8
	goto m
bt:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aA = eH
	goto bu
bv:
	bs = bq
	goto bw
bx:
	if r == 0 {
		goto o
	}
	if r&3 != 0 {
		goto o
	}
	eK = *(*int32)(unsafe.Add(a, uint32(r)))
	K = eK & 31
c:
	if J != K {
		goto l
	}
	goto m
o:
	switch base.I32_rotl(r, int32(31)) {
	case 0:
		K = 19
		goto c
	case 1:
		goto bE
	default:
	case 3:
		goto bF
	case 5:
		goto l
	}
	K = r&1 | 20
	goto c
bF:
	K = 18
	goto c
bE:
	K = 17
	goto c
by:
	m.StepsLeft = b - 1
	Fn4995(m, 16858939, 428, 16876102, 16938621)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		bv = 0
		goto n
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	m.StepsLeft = b - 1
	Fn4962(m, r, J)
	a = m.M
	b = m.StepsLeft
	bu = 1
	eP = m.G1
	if eP == bu {
		bv = bu
		goto n
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+24))
	L = bx
	ac = base.B2i32(uint32(e3-1) < uint32(bx))
	goto R
S:
	if ac != 0 {
		cm = c
		aV = d
		ap = L
		aW = ac
		aX = p
		goto aG
	}
	aD = e + 12
	if uint32(d) < uint32(aD) {
		goto bG
	}
	ad = d - aD
bH:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(e5+4096) < uint32(ad) {
		goto bI
	}
	bD = L
bJ:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bD + 1
	bE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if bF&32768 == 0 {
		goto bK
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bE+28)))
	bG = e8
bL:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = fa
	af = bG
	n = e9
	goto T
bG:
	ad = aD - d
	goto bH
bI:
	e6 = m.G0
	aE = e6 - 16
	m.G0 = aE
	m.StepsLeft = b - 1
	ae = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = ae
	by = ae + 104
	m.StepsLeft = b - 1
	Fn10064(m, by)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(by)))
	aG = *(*int32)(unsafe.Add(a, uint32(ae+100)))
	if uint32(aF) < uint32(aG) {
		goto bM
	}
	bz = (aF-aG)>>2 + 1
bN:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, uint32(ae+108)))
	bC = int32(uint32(bB) >> 2)
	if bC == bA {
		aH = bA
		goto p
	}
	if uint32(bB) < 8196 {
		aH = 1
		goto p
	}
	aH = base.B2i32(uint32(bC-2048) < uint32(bz))
p:
	m.G0 = aE + 16
	if aH != 0 {
		cn = c
		co = d
		cp = L
		cq = ad
		cr = p
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ad
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bD = e7
	goto bJ
bM:
	bz = (aG - aF) >> 2
	goto bN
bK:
	bG = int32(uint32(bF)>>16) & 15
	goto bL
U:
	if af != 0 {
		O = w
		bL = af
		goto ab
	}
	N = base.B2i32(1 < uint32(n-w))
	goto V
W:
	bH = fc
	goto X
Y:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 4) != 0 {
		goto bO
	}
bP:
	ff = m.G1
	if ff != 0 {
		goto bQ
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bI = fg
bR:
	aI = bI
	goto Z
bO:
	m.StepsLeft = b - 1
	Fn214(m, c, 2)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		g = c
		h = d
		i = w
		j = N
		k = n
		l = 4
		goto a
	}
	goto bP
bQ:
	bI = w
	goto bR
aa:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fj = 32123
	*(*uint16)(unsafe.Add(a, uint32(fi+aI))) = uint16(fj)
	fk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = fk + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bJ
	fl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bK = fl - 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bK
	ci = bK
	cj = d
	ck = bJ
	cl = N
	goto aE
ac:
	ag = bL
	goto ad
ae:
	bM = fm
	goto af
ag:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(f == 5) != 0 {
		goto bS
	}
bT:
	fq = m.G1
	if fq != 0 {
		goto bU
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bO = fr
bV:
	aJ = bO
	goto ah
bS:
	bN = 1
	m.StepsLeft = b - 1
	Fn214(m, c, bN)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == bN {
		g = c
		h = d
		i = O
		j = ag
		k = n
		l = 5
		goto a
	}
	goto bT
bU:
	bO = O
	goto bV
ai:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fu = 123
	*(*uint8)(unsafe.Add(a, uint32(ft+aJ))) = uint8(fu)
	fv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fv + 1
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	bP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bP
	ah = bP
	ai = e + 12
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5864(m, ah, 180, ai)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		g = c
		h = d
		i = ah
		j = ai
		k = n
		l = 6
		goto a
	}
	goto al
am:
	P = ah
	x = ai
	bS = n
	goto an
ao:
	bT = fy
	goto ap
aq:
	Q = 0
	fD = m.G1
	if fD == 2 {
		goto bW
	}
	o = c
	z = P
	aK = Q
	bU = Q
	bV = Q
	aL = Q
bX:
	fO = m.G1
	if fO == 2 {
		goto bY
	}
	aM = Q
bZ:
	fV = m.G1
	if fV == 0 {
		goto b0
	}
	A = bU
	aj = bV
b1:
	fY = m.G1
	if aj != 0 {
		goto b2
	}
	bW = 1
b3:
	if bW != 0 {
		goto b4
	}
	R = z
b5:
	f3 = m.G1
	if f3 == 0 {
		goto b6
	}
	s = R
	aP = aK
	aQ = aj
b7:
	f6 = m.G1
	f7 = m.G1
	if f7 != 0 {
		goto b8
	}
	if aP != 0 {
		goto q
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ak = b1
	b2 = base.B2i32(uint32(s) <= uint32(f8-b1))
b9:
	if b2 != 0 {
		goto ca
	}
	b3 = 1
cb:
	if b3 != 0 {
		goto cc
	}
	b6 = ak
cd:
	gd = m.G1
	if gd == 0 {
		goto ce
	}
q:
	gg = m.G1
	if gg == 0 {
		goto cf
	}
r:
	gr = m.G1
	if gr == 1 {
		g = c
		h = d
		i = P
		j = x
		k = n
		l = 7
		goto a
	}
	goto ar
bW:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 24
	fH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(y)))
	fJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	o = fI
	z = fN
	aK = fJ
	bU = fK
	bV = fL
	aL = fM
	goto bX
s:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = ca
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aL
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 24
	goto r
bY:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	aM = fU
	goto bZ
b0:
	fW = m.G0
	aN = fW - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = z
	fX = *(*int32)(unsafe.Add(a, uint32(o)+20))
	A = aN
	aj = base.B2i32(fX == 0)
	goto b1
b2:
	bW = fY
	goto b3
b4:
	fZ = m.G1
	bX = 0
	if base.B2i32(fZ == bX)|base.B2i32(aM == bX) != 0 {
		goto cg
	}
	aO = z
ch:
	f2 = m.G1
	if f2 == 0 {
		goto ci
	}
cj:
	R = aO
	goto b5
cg:
	m.StepsLeft = b - 1
	f0 = Fn9441(m, z)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		b7 = z
		b8 = aK
		b9 = aj
		ca = 0
		goto s
	}
	aO = f0
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aO
	goto cj
b6:
	bY = R + 16
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if f4&32 != 0 {
		goto ck
	}
	bZ = bY
cl:
	b0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	s = b0
	aP = base.B2i32(b0 == 0)
	aQ = bZ
	goto b7
ck:
	f5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = f5
	goto cl
b8:
	ak = aP
	b2 = aL
	goto b9
ca:
	b3 = f6
	goto cb
cc:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(aM == 1) != 0 {
		goto cm
	}
cn:
	gb = m.G1
	if gb != 0 {
		goto co
	}
	gc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b5 = gc
cp:
	b6 = b5
	goto cd
cm:
	m.StepsLeft = b - 1
	Fn214(m, o, s)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	ga = m.G1
	if ga == b4 {
		b7 = s
		b8 = ak
		b9 = aQ
		ca = b4
		goto s
	}
	goto cn
co:
	b5 = ak
	goto cp
ce:
	if s != 0 {
		goto cq
	}
cr:
	gf = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = gf + s
	goto q
cq:
	ge = *(*int32)(unsafe.Add(a, uint32(o)+16))
	base.MemoryCopy(m, ge+b6, aQ, s)
	goto cr
cf:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = A + 12
	m.G0 = A + 16
	goto r
as:
	gt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(gt)))
	cb = base.B2i32(al == 0)
	if al == 0 {
		aS = al
		aT = cb
		goto e
	}
	am = al
	aR = cb
	goto at
au:
	m.StepsLeft = b - 1
	Fn232(m, c, am, x)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		g = c
		h = am
		i = aR
		j = x
		k = n
		l = 8
		goto a
	}
	goto av
aw:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = cc
	ao = base.B2i32(cc != gx)
	goto ax
ay:
	cd = gy
	goto az
aA:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(f == 9) != 0 {
		goto cs
	}
ct:
	gB = m.G1
	if gB != 0 {
		goto cu
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = gC
cv:
	aU = cf
	goto aB
cs:
	ce = 1
	m.StepsLeft = b - 1
	Fn214(m, c, ce)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == ce {
		g = c
		h = an
		i = ao
		j = x
		k = n
		l = 9
		goto a
	}
	goto ct
cu:
	cf = an
	goto cv
aC:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gE = 125
	*(*uint8)(unsafe.Add(a, uint32(cg+aU))) = uint8(gE)
	gF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gF + 1
	ch = cg
	goto aD
aF:
	m.G0 = e + 32
	m.StepsLeft = b
	return
aH:
	*(*int32)(unsafe.Add(a, uint32(e))) = ap + 1
	gI = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = gI
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4959(m, aq, 16939406, e)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		g = aq
		h = aV
		i = ap
		j = aW
		k = aX
		l = 10
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	gN = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = gN
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4959(m, aY, 16834088, 0)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		g = aY
		h = co
		i = cp
		j = cq
		k = cr
		l = 11
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bI, bJ, bK, bL, bM, g, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, c, q, n, x, ay, az, aA, P, Q, R, bX, bY, bZ, b0, b1 int32
	var b2, b3, S, b4, b5, aB, y, T, z, d, l, b6, b7, r, b8, aC int32
	var b9, aD, ca, cb, A, cc, aE, aF, aG, cd, B, ce, aH, aI, s, C int32
	var e, f, aJ, cf, aK, cg, aL, aM, aN, aO, U, ch, ci, aP, V, cj int32
	var W, X, aQ, ck, cl, cm, D, aR, aS, aT, cn, Y, aU, aV, aW, Z int32
	var co, cp, aX, aa, cq, ab, ac, aY, cr, cs, ct, E, aZ, a0, o, cu int32
	var ad, a1, ae, cv, cw, cx, cy, a2, t, cz, cA, cB, a3, a4, a5, a6 int32
	var af, cC, cD, a7, cE, ag, cF, ah, ai, a8, cG, cH, cI, F, aj, cJ int32
	var a9, cK, G, ba, cL, ak, bb, al, bc, am, cM, cN, u, cO, cP, bd int32
	var cQ, cR, H, cS, cT, an, be, cU, bf, bg, cV, bh, ao, p, ap, cW int32
	var cX, bi, cY, I, cZ, c0, aq, ar, as, c1, J, K, at, c2, L, bj int32
	var bk, c3, au, av, N, c4, bl, bm, bn, bo, c5, v, w, c6, bp, j int32
	var h, c7, bq, br, bs, aw, bt, bu, bv, bw, bx, by, bz, ax, O, c8 int32
	var bA, c9, bB, bC, bD, bE, bF, bG, da, db, dc, dd, de, df, i, dg int32
	var dh, di int32
	var dj, dk, dl, dm, dn, do, bH, dp, dq, dr int64
	k = 0
	bI = m.G1
	if bI == 2 {
		goto m
	}
	c = l0
	q = l1
	n = l2
	x = l3
	ay = k
	az = k
	aA = k
	P = k
	Q = k
	R = k
n:
	bX = m.G1
	if bX == 2 {
		goto o
	}
	S = k
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	z = ay
	d = az
	l = aA
r:
	b6 = m.G1
	if b6 == 0 {
		goto s
	}
	r = z
t:
	b8 = m.G1
	if r != 0 {
		goto u
	}
	aC = 1
v:
	if aC != 0 {
		goto w
	}
	aG = r
x:
	cd = m.G1
	if cd == 0 {
		goto y
	}
	aH = aG
	aI = l
	s = Q
	C = R
z:
	e = aH
	f = aI
	aJ = P
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = m.G1
	if cf == 0 {
		goto B
	}
	ae = aJ
C:
	cv = m.G1
	if cv == 0 {
		goto D
	}
	ao = e
	p = f
	ap = ae
E:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(S == 1) != 0 {
		goto F
	}
	I = ao
G:
	cZ = m.G1
	if cZ == 0 {
		goto H
	}
	ar = I
	as = p
I:
	c1 = m.G1
	if c1 == 0 {
		goto J
	}
	J = c
	K = ar
	at = as
K:
	c2 = m.G1
	if c2 == 0 {
		goto L
	}
	L = J
	bj = K
	bk = at
M:
	c3 = m.G1
	if c3 == 0 {
		goto N
	}
O:
	au = L
	av = bj
	N = bk
f:
	c4 = m.G1
	if c4 == 0 {
		goto P
	}
	bm = au
	bn = av
	bo = N
Q:
	c5 = m.G1
	if c5 == 0 {
		goto R
	}
S:
	v = bn
	w = bo
b:
	c6 = m.G1
	if c6 != 0 {
		goto T
	}
	bp = 0
U:
	j = v
	h = bp
a:
	c7 = m.G1
	if c7 == 0 {
		goto V
	}
	by = j
	bz = h
W:
	ax = by
	O = bz
g:
	c8 = m.G1
	if c8 == 0 {
		goto X
	}
Y:
	bA = ax
Z:
	c9 = m.G1
	if c9 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 40
	bM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bN
	q = bW
	n = bO
	x = bP
	ay = bQ
	az = bR
	aA = bS
	P = bT
	Q = bU
	R = bV
	goto n
h:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bG
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bC
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bD
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bE
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = bF
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 40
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
	S = b3
	goto p
q:
	b5 = m.G0
	aB = 128
	y = b5 - aB
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+88)) = 0
	m.StepsLeft = b - 1
	T = Fn12589(m, aB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+84)) = T
	z = base.B2i32(T == 0)
	d = y
	l = T
	goto r
s:
	if z != 0 {
		bm = c
		bn = z
		bo = l
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = l + 128
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	r = b7
	goto t
u:
	aC = b8
	goto v
w:
	b9 = m.G1
	aD = 0
	if base.B2i32(b9 == aD)|base.B2i32(S == aD) != 0 {
		goto ab
	}
	A = r
ac:
	cc = m.G1
	if cc == 0 {
		goto ad
	}
	aF = A
ae:
	aG = aF
	goto x
ab:
	m.StepsLeft = b - 1
	ca = Fn1348(m, c)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		bB = r
		bC = l
		bD = P
		bE = Q
		bF = R
		bG = 0
		goto h
	}
	A = ca
	goto ac
ad:
	aE = base.B2i32(A == 0)
	if A == 0 {
		v = aE
		w = l
		goto b
	}
	aF = aE
	goto ae
y:
	B = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ce = base.B2i32(B == 0)
	if B == 0 {
		v = B
		w = ce
		goto b
	}
	aH = B
	aI = 0
	s = d + 88
	C = d + 92
	goto z
B:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(2 <= uint32(aK-3)) {
		ae = base.B2i32(aK != 3)
		goto C
	}
	dj = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = dk
	cg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cg
	aL = d - -64
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+220))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if aN == aO {
		goto i
	}
	U = aN
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	ci = Fn12569(m, aM, ch)
	a = m.M
	b = m.StepsLeft
	if ci != 0 {
		goto ag
	}
	aR = 1
ah:
	aS = aR
ai:
	if aS == 0 {
		j = e
		h = f
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dl
	aT = e + 16
	dm = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dm
	cn = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cn
	Y = d + 40
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+220))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if aV == aW {
		goto j
	}
	Z = aV
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	cp = Fn12569(m, aU, co)
	a = m.M
	b = m.StepsLeft
	if cp != 0 {
		goto ak
	}
	aZ = 1
al:
	a0 = aZ
am:
	if a0 == 0 {
		j = Y
		h = f
		goto a
	}
	if q != 0 {
		goto an
	}
ao:
	o = *(*int32)(unsafe.Add(a, uint32(d)+84))
	cu = base.B2i32(n == 0)
	if n == 0 {
		L = o
		bj = cu
		bk = f
		goto M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if ad != o {
		J = o
		K = ad
		at = f
		goto K
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if o != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 0
	au = o
	av = ad
	N = f
	goto f
ar:
	aR = 0
	goto ah
i:
	m.StepsLeft = b - 1
	V = Fn243(m, aM)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.StepsLeft = b - 1
	W = Fn243(m, cj)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto c
	}
	if W == 0 {
		goto c
	}
	X = c + 228
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+228))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if aQ == ck {
		goto as
	}
	D = aQ
at:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(D))) = V
	*(*int32)(unsafe.Add(a, uint32(X))) = D + 8
	aS = 1
	goto ai
ag:
	aP = U + 8
	if aO != aP {
		U = aP
		goto af
	}
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	m.StepsLeft = b - 1
	Fn242(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn242(m, W)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	m.StepsLeft = b - 1
	cl = Fn246(m, c+220, X, c+224)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	D = cm
	goto at
au:
	aZ = 0
	goto al
j:
	m.StepsLeft = b - 1
	aa = Fn243(m, aU)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.StepsLeft = b - 1
	ab = Fn243(m, cq)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto d
	}
	if ab == 0 {
		goto d
	}
	ac = c + 228
	aY = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if aY == cr {
		goto av
	}
	E = aY
aw:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(E))) = aa
	*(*int32)(unsafe.Add(a, uint32(ac))) = E + 8
	a0 = 1
	goto am
ak:
	aX = Z + 8
	if aW != aX {
		Z = aX
		goto aj
	}
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	m.StepsLeft = b - 1
	Fn242(m, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn242(m, ab)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	m.StepsLeft = b - 1
	cs = Fn246(m, c+220, ac, c+224)
	a = m.M
	b = m.StepsLeft
	if cs == 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	E = ct
	goto aw
an:
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn12592(m, o)
	a = m.M
	b = m.StepsLeft
	goto aq
D:
	if ae == 0 {
		goto ax
	}
	bH = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bH
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = bH
	cB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cB
	dp = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = dp
	a3 = d + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if a5 == a6 {
		goto k
	}
	af = a5
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	cD = Fn12569(m, a4, cC)
	a = m.M
	b = m.StepsLeft
	if cD != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16866345
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	dq = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dq
	cE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cE
aA:
	aj = 0
aB:
	cJ = base.B2i32(aj == 0)
	if aj == 0 {
		j = cJ
		h = f
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if a9 == cK {
		goto aC
	}
	an = a9
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = an + 8
	dr = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(an))) = dr
	be = f
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cU + 1
	bf = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bg = bf + 40
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bg
	cV = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = base.B2i32(cV == 2)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bh
	ao = bh
	p = be
	ap = bg
	goto E
ax:
	if f != 0 {
		goto aF
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cx == 1 {
		goto aG
	}
aH:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	do = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16791211
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = do
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a2
	v = e
	w = a2
	goto b
aF:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dn = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16866251
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cw
	j = e
	h = f
	goto a
aI:
	m.StepsLeft = b - 1
	t = Fn12589(m, 8)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto aJ
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(t))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cA
	be = t
	goto aE
aG:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(cy-1) < 2 {
		goto aI
	}
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	v = e
	w = t
	goto b
k:
	m.StepsLeft = b - 1
	ag = Fn243(m, a4)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	m.StepsLeft = b - 1
	ah = Fn243(m, cF)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto e
	}
	if ah == 0 {
		goto e
	}
	ai = c + 228
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if a8 == cG {
		goto aK
	}
	F = a8
aL:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	*(*int32)(unsafe.Add(a, uint32(ai))) = F + 8
	aj = 1
	goto aB
az:
	a7 = af + 8
	if a6 != a7 {
		af = a7
		goto ay
	}
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	m.StepsLeft = b - 1
	Fn242(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn242(m, ah)
	a = m.M
	b = m.StepsLeft
	goto aA
aK:
	m.StepsLeft = b - 1
	cH = Fn246(m, c+220, ai, c+224)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	F = cI
	goto aL
aC:
	G = d + 84
	ba = 0
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	bb = cL - ak
	if 1073741822 < bb {
		H = ba
		goto l
	}
	al = 1
	bc = bb << (uint(al) % 32)
	if uint32(bc) <= uint32(al) {
		goto aM
	}
	am = bc
aN:
	if ak != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	cN = Fn12589(m, am)
	a = m.M
	b = m.StepsLeft
	u = cN
aP:
	if u == 0 {
		H = ba
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(C)))
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(C))) = u + (cO - cP)
	bd = 1
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u + (cQ-cR)<<(uint(bd)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	H = bd
l:
	cS = base.B2i32(H == 0)
	if H == 0 {
		ar = cS
		as = f
		goto I
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+92))
	an = cT
	goto aD
aM:
	am = al
	goto aN
aO:
	m.StepsLeft = b - 1
	cM = Fn12595(m, ak, am)
	a = m.M
	b = m.StepsLeft
	u = cM
	goto aP
F:
	m.StepsLeft = b - 1
	cX = Fn1348(m, c)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cY = m.G1
	if cY == bi {
		bB = ao
		bC = p
		bD = ap
		bE = s
		bF = C
		bG = bi
		goto h
	}
	I = cX
	goto G
H:
	c0 = base.B2i32(I == 0)
	if I == 0 {
		j = c0
		h = p
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if aq != 0 {
		e = aq
		f = p
		aJ = ap
		goto A
	}
	j = aq
	h = p
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	j = ar
	h = as
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	au = J
	av = K
	N = at
	goto f
N:
	if L != 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 0
	goto O
aQ:
	m.StepsLeft = b - 1
	Fn12592(m, L)
	a = m.M
	b = m.StepsLeft
	goto aR
P:
	bl = 1
	if q == 0 {
		ax = bl
		O = N
		goto g
	}
	bA = bl
	goto Z
R:
	*(*int32)(unsafe.Add(a, uint32(bm))) = 1
	goto S
T:
	bp = w
	goto U
V:
	if h != 0 {
		goto aS
	}
aT:
	bq = 0
	br = *(*int32)(unsafe.Add(a, uint32(d)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if br == bs {
		ax = bq
		O = bs
		goto g
	}
	aw = br
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aw-4)))
	bu = aw - 8
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv != 0 {
		goto aV
	}
aW:
	if bt != 0 {
		goto aX
	}
aY:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if bw != bx {
		aw = bw
		goto aU
	}
	by = bq
	bz = bx
	goto W
aS:
	m.StepsLeft = b - 1
	Fn12592(m, h)
	a = m.M
	b = m.StepsLeft
	goto aT
aV:
	m.StepsLeft = b - 1
	Fn12592(m, bv)
	a = m.M
	b = m.StepsLeft
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn12592(m, bt)
	a = m.M
	b = m.StepsLeft
	goto aY
X:
	if O != 0 {
		goto aZ
	}
a0:
	goto Y
aZ:
	m.StepsLeft = b - 1
	Fn12592(m, O)
	a = m.M
	b = m.StepsLeft
	goto a0
aa:
	m.G0 = d + 128
	m.StepsLeft = b
	return bA
}
func Fn1445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, dx, dy, dz, dA, dB, z, dC, dD, dE, dF, dG, dH, i, j, k int32
	var bV, bW, ab, dI, dJ, dK, dL, dM, dN, dO, c, dP, dQ, bX, L, q int32
	var dR, aX, aY, N, s, dS, bY, aZ, dT, bZ, dU, dV, ac, dW, dX, dY int32
	var dZ, d0, ad, d1, d2, d3, d4, t, A, O, b0, d5, d6, d7, d8, d9 int32
	var ea, eb, a0, ec, B, ed, ee, b1, b2, b3, ae, af, ef, a1, b4, eg int32
	var b5, eh, ei, ej, b6, ek, b7, ag, ah, el, em, a2, en, b8, eo, ep int32
	var b9, ca, cb, cc, eq, er, es, et, eu, ev, ai, ew, ex, ey, cd, ce int32
	var ez, w, eA, eB, eC, eD, eE, eF, cf, a3, cg, eG, eH, P, l, eI int32
	var ch, eJ, a4, eK, eL, eM, eN, eO, ci, eP, eQ, C, cj, eR, eS, eT int32
	var eU, eV, eW, eX, a5, eY, ck, aj, cl, eZ, ak, e0, cm, e1, e2, a6 int32
	var e3, Q, cn, e4, e5, a7, e6, e7, co, e8, cp, e9, cq, cr, cs, fa int32
	var fb, fc, fd, fe, ff, ct, fg, fh, fi, a8, fj, al, fk, cu, x, a9 int32
	var fl, cv, ba, cw, cx, o, R, u, fm, cy, fn, bb, fo, fp, fq, fr int32
	var fs, cz, ft, fu, cA, cB, fv, fw, fx, fy, fz, fA, fB, cC, fC, fD int32
	var am, fE, bc, cD, fF, fG, bd, be, an, fH, cE, fI, fJ, bf, fK, cF int32
	var fL, fM, cG, ao, fN, fO, fP, fQ, fR, fS, fT, cH, fU, fV, fW, bg int32
	var fX, bh, fY, bi, fZ, f0, f1, S, f2, cI, f3, cJ, cK, f4, f5, f6 int32
	var f7, f8, bj, f9, ga, gb, ap, bk, cL, gc, gd, ge, gf, gg, gh, gi int32
	var cM, gj, gk, bl, gl, cN, cO, gm, gn, cP, gp, gq, gr, gs, gt, gu int32
	var gv, bm, gw, gx, gy, cQ, gz, aq, gA, bn, gB, gC, gD, gE, gF, bo int32
	var gG, gH, gI, bp, r, cR, gJ, gK, gL, gM, gN, gO, gP, bq, gQ, gR int32
	var br, cS, ar, gS, gT, gU, cT, gV, gW, bs, gX, as, gY, gZ, cU, g0 int32
	var cV, g1, cW, cX, g2, g3, g4, g5, g6, g7, bt, g8, g9, ha, cY, hb int32
	var bu, hc, at, au, av, aw, hd, he, hf, hg, cZ, bv, n, bw, y, hh int32
	var bx, by, T, D, hi, c0, hj, hk, hl, ax, hm, hn, ho, hp, hq, ay int32
	var hr, hs, ht, hu, v, E, U, c1, hv, hw, hx, hy, hz, hA, hB, bz int32
	var hC, F, hD, hE, c2, c3, c4, az, aA, hF, bA, c5, hG, c6, hH, hI int32
	var hJ, c7, hK, c8, aB, aC, hL, hM, bB, hN, c9, hO, hP, da, db, dc int32
	var dd, hQ, hR, hS, hT, hU, hV, aD, hW, hX, hY, de, hZ, p, h0, aE int32
	var h1, bC, aF, aG, h2, V, h3, aH, h4, h5, h6, h7, h8, h9, df, ia int32
	var ib, W, X, ic, id, ie, ig, ih, ii, ij, bD, ik, dg, il, dh, di int32
	var im, in, bE, io, aI, ip, iq, bF, ir, is, dj, it, dk, iu, dl, dm int32
	var dn, iv, iw, ix, iy, iz, iA, do, iB, iC, iD, bG, iE, dp, Y, iF int32
	var G, H, I, J, iG, iH, iI, dq, bH, bI, bJ, iJ, iK, aJ, iL, iM int32
	var iN, bK, aK, aL, aM, iO, iP, aN, iQ, iR, iS, dr, bL, bM, bN, iT int32
	var iU, aO, iV, iW, iX, bO, aP, aQ, aR, iY, iZ, aS, i0, i1, i2, Z int32
	var aT, aU, aV, i3, ds, i4, i5, i6, i7, i8, bP, i9, ja, jb, aW, bQ int32
	var bR, jc, jd, je, jf, jg, jh, ji, bS, jj, dt, jk, jl, bT, jm, du int32
	var jn, jo, dv, dw, jp, jq, jr, js, jt, ju, bU, jv, jw, jx, jy, jz int32
	var d, e, f, g, h, jA, jB, jC, jD, jE, jF, K, jG, jH, jI int32
	aa = 0
	dx = m.G1
	if dx == 2 {
		goto z
	}
	i = l0
	j = l1
	k = l2
	bV = aa
	bW = aa
	ab = aa
A:
	dI = m.G1
	if dI == 2 {
		goto B
	}
	c = aa
C:
	dP = m.G1
	if dP == 0 {
		goto D
	}
	L = bV
	q = bW
E:
	dR = m.G1
	if dR == 0 {
		goto F
	}
	N = L
	s = ab
G:
	dS = m.G1
	if N != 0 {
		goto H
	}
	bY = 1
I:
	aZ = 0
	dT = m.G1
	if base.B2i32(dT == aZ)|base.B2i32(c == aZ) != 0 {
		goto J
	}
	bZ = aZ
K:
	if bZ != 0 {
		goto L
	}
M:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(c == 1) != 0 {
		goto N
	}
	w = N
O:
	eA = m.G1
	if eA == 0 {
		goto P
	}
	P = w
	l = s
Q:
	eI = m.G1
	if l != 0 {
		goto R
	}
	ch = 1
S:
	if ch == 0 {
		x = i
		a9 = P
		goto k
	}
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(c == 2) != 0 {
		goto T
	}
	al = P
U:
	fk = m.G1
	if fk == 0 {
		goto V
	}
	x = i
	a9 = al
k:
	fl = m.G1
	if fl == 0 {
		goto W
	}
	o = x
	R = j
	u = a9
X:
	fm = m.G1
	if R != 0 {
		goto Y
	}
	cy = 1
Z:
	if cy != 0 {
		goto aa
	}
	bi = R
ab:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(c == 4) != 0 {
		goto ac
	}
	S = bi
ad:
	f2 = m.G1
	if S != 0 {
		goto ae
	}
	cI = 1
af:
	if cI == 0 {
		bv = o
		n = S
		bw = u
		y = l
		goto l
	}
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(c == 5) != 0 {
		goto ag
	}
	aq = S
ah:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(c == 6) != 0 {
		goto ai
	}
	bu = o
aj:
	hc = m.G1
	if hc == 0 {
		goto ak
	}
	at = bu
	au = aq
	av = u
	aw = l
al:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(c == 7) != 0 {
		goto am
	}
an:
	hf = m.G1
	if hf == 0 {
		goto ao
	}
	cZ = au
ap:
	bv = at
	n = cZ
	bw = av
	y = aw
l:
	hh = m.G1
	if hh == 0 {
		goto aq
	}
	T = bv
	D = bw
ar:
	hi = m.G1
	if T != 0 {
		goto as
	}
	c0 = 1
at:
	if c0 != 0 {
		goto au
	}
av:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(c == 9) != 0 {
		goto aw
	}
	p = T
ax:
	h0 = m.G1
	if h0 == 0 {
		goto ay
	}
	aF = D
	aG = y
az:
	h2 = m.G1
	if h2 == 0 {
		goto aA
	}
	aH = p
aB:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(c == 10) != 0 {
		goto aC
	}
	dp = aH
aD:
	Y = dp
b:
	iF = m.G1
	if iF == 0 {
		goto aE
	}
	G = Y
	H = n
	I = aF
	J = aG
c:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(c == 11) != 0 {
		goto aF
	}
aG:
	iI = m.G1
	if iI == 0 {
		goto aH
	}
	dq = G
	bH = H
	bI = I
	bJ = J
aI:
	iJ = m.G1
	if iJ == 0 {
		goto aJ
	}
	aJ = dq
aK:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(c == 12) != 0 {
		goto aL
	}
aM:
	iN = m.G1
	if iN == 0 {
		goto aN
	}
	bK = aJ
	aK = bH
	aL = bI
	aM = bJ
m:
	iO = m.G1
	if iO == 0 {
		goto aO
	}
	aN = bK
aP:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(c == 13) != 0 {
		goto aQ
	}
aR:
	iS = m.G1
	if iS == 0 {
		goto aS
	}
	dr = aN
	bL = aK
	bM = aL
	bN = aM
aT:
	iT = m.G1
	if iT == 0 {
		goto aU
	}
	aO = dr
aV:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(c == 14) != 0 {
		goto aW
	}
aX:
	iX = m.G1
	if iX == 0 {
		goto aY
	}
	bO = aO
	aP = bL
	aQ = bM
	aR = bN
n:
	iY = m.G1
	if iY == 0 {
		goto aZ
	}
	aS = bO
a0:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(c == 15) != 0 {
		goto a1
	}
a2:
	i2 = m.G1
	if i2 == 0 {
		goto a3
	}
	Z = aS
	aT = aP
	aU = aQ
	aV = aR
d:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(c == 16) != 0 {
		goto a4
	}
a5:
	jz = m.G1
	if jz == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 24
	dB = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(z)))
	dD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i = dC
	j = dH
	k = dD
	bV = dE
	bW = dF
	ab = dG
	goto A
a:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = h
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = g
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 24
	m.StepsLeft = b
	return 0
B:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	c = dO
	goto C
D:
	dQ = m.G0
	bX = dQ - 32
	m.G0 = bX
	L = base.B2i32(k == 0)
	q = bX
	goto E
F:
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
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = aX & 2048
	if aY != 0 {
		G = i
		H = j
		I = aX
		J = aY
		goto c
	}
	N = base.B2i32(aX&16415 != 16389)
	s = aY
	goto G
H:
	bY = dS
	goto I
J:
	bZ = bY
	goto K
L:
	m.StepsLeft = b - 1
	Fn9432(m, k)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		d = i
		e = j
		f = N
		g = s
		h = 0
		goto a
	}
	goto M
N:
	ac = 0
	dW = m.G1
	if dW == 2 {
		goto a7
	}
	t = k
	A = 17353756
	O = ac
	b0 = ac
a8:
	d5 = m.G1
	if d5 == 2 {
		goto a9
	}
	a0 = ac
ba:
	ec = m.G1
	if ec != 0 {
		goto bb
	}
	B = base.B2i32(t == 0)
bc:
	ed = m.G1
	if ed == 0 {
		goto bd
	}
	b3 = ac
	ae = O
	af = B
be:
	ef = m.G1
	if ef == 0 {
		goto bf
	}
bg:
	eg = m.G1
	b5 = 0
	if base.B2i32(eg == b5)|base.B2i32(a0 == b5) != 0 {
		goto bh
	}
bi:
	ei = m.G1
	if ei == 0 {
		goto bj
	}
bk:
	ej = m.G1
	if ej == 0 {
		goto bl
	}
	ag = ae
	ah = af
e:
	el = m.G1
	if el == 0 {
		goto bm
	}
	a2 = A
bn:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(a0 == 1) != 0 {
		goto bo
	}
bp:
	ep = m.G1
	if ep == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ce = 1
	ez = m.G1
	if ez == ce {
		d = i
		e = j
		f = N
		g = s
		h = ce
		goto a
	}
	w = cd
	goto O
a7:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	t = d1
	A = d2
	O = d4
	b0 = d3
	goto a8
p:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = cc
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = t
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ca
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 16
	cd = 0
	goto o
a9:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	a0 = eb
	goto ba
bb:
	B = b0
	goto bc
bd:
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
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if ee&31 != 12 {
		ag = O
		ah = B
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t+16)))
	b2 = b1 & -2
	b3 = b2
	ae = b1
	af = b2
	goto be
bf:
	a1 = b3
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == a1 {
		goto bk
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(a1+52)))
	if b4 != 0 {
		a1 = b4
		goto br
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn4999(m, af, A)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		b9 = A
		ca = ae
		cb = af
		cc = 0
		goto p
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	b6 = t + 20
	if ae&1 != 0 {
		goto bs
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = ek
bt:
	cd = b7
	goto o
bs:
	b7 = b6
	goto bt
bm:
	em = *(*int32)(unsafe.Add(a, uint32(A)))
	a2 = em
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5000(m, t, a2)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	eo = m.G1
	if eo == b8 {
		b9 = a2
		ca = ag
		cb = ah
		cc = b8
		goto p
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if w == 0 {
		dq = i
		bH = j
		bI = w
		bJ = s
		goto aI
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if eB&3 == 0 {
		bK = i
		aK = j
		aL = w
		aM = s
		goto m
	}
	eC = *(*int32)(unsafe.Add(a, uint32(k)+20))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+16)))
	if eD&3 == 0 {
		bK = i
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
	eE = *(*int32)(unsafe.Add(a, uint32(i<<2+j-4)))
	eF = m.G0
	cf = 16
	a3 = eF - cf
	m.G0 = a3
	m.StepsLeft = b - 1
	cg = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = cg
	eG = *(*int32)(unsafe.Add(a, uint32(cg+8)))
	m.StepsLeft = b - 1
	eH = Fn10683(m, eG)
	a = m.M
	b = m.StepsLeft
	m.G0 = a3 + cf
	P = eE
	l = base.B2i32(eH == 0)
	goto Q
R:
	ch = eI
	goto S
T:
	a4 = 0
	eK = m.G1
	if eK == 2 {
		goto bu
	}
	C = P
	cj = a4
bv:
	eR = m.G1
	if eR == 2 {
		goto bw
	}
	a5 = a4
bx:
	eY = m.G1
	if eY == 0 {
		goto by
	}
	aj = cj
	cl = a4
bz:
	eZ = m.G1
	if eZ == 0 {
		goto bA
	}
	ak = aj
bB:
	e0 = m.G1
	cm = 0
	if base.B2i32(e0 == cm)|base.B2i32(a5 == cm) != 0 {
		goto bC
	}
	a6 = C
bD:
	e3 = m.G1
	if e3 == 0 {
		goto bE
	}
	Q = a6
	cn = ak
bF:
	e4 = m.G1
	if e4 == 0 {
		goto bG
	}
	a7 = cn
bH:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(a5 == 1) != 0 {
		goto bI
	}
	cp = Q
bJ:
	e9 = m.G1
	if e9 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fj = m.G1
	if fj == 1 {
		d = i
		e = j
		f = P
		g = l
		h = 2
		goto a
	}
	al = a8
	goto U
bu:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 8
	eO = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(ci)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	C = eP
	cj = eQ
	goto bv
q:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = cs
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cq
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = cr
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 8
	a8 = 0
	goto f
bw:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	a5 = eX
	goto bx
by:
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	aj = ck
	cl = ck & 32768
	goto bz
bA:
	if cl != 0 {
		Q = C
		cn = aj
		goto bF
	}
	ak = int32(uint32(aj)>>16) & 15
	goto bB
bC:
	m.StepsLeft = b - 1
	e1 = Fn5876(m, C, ak)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		cq = C
		cr = ak
		cs = 0
		goto q
	}
	a6 = e1
	goto bD
bE:
	a8 = a6
	goto f
bG:
	e5 = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	a7 = e5
	goto bH
bI:
	m.StepsLeft = b - 1
	e7 = Fn5876(m, Q, a7)
	a = m.M
	b = m.StepsLeft
	co = 1
	e8 = m.G1
	if e8 == co {
		cq = Q
		cr = a7
		cs = co
		goto q
	}
	cp = e7
	goto bJ
bK:
	a8 = cp
	goto f
V:
	cu = i - 1
	if cu != 0 {
		x = cu
		a9 = al
		goto k
	}
	Z = 0
	aT = j
	aU = al
	aV = l
	goto d
W:
	cv = 1
	if uint32(cv) < uint32(x) {
		goto bL
	}
	ba = cv
bM:
	cw = base.B2i32(ba != x)
	if ba != x {
		Z = x
		aT = j
		aU = cw
		aV = l
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	o = cx
	R = base.B2i32(cx != 2)
	u = cw
	goto X
bL:
	ba = 2
	goto bM
Y:
	cy = fm
	goto Z
aa:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(c == 3) != 0 {
		goto bN
	}
	bh = R
bO:
	fY = m.G1
	if fY == 0 {
		bv = o
		n = bh
		bw = u
		y = l
		goto l
	}
	bi = bh
	goto ab
bN:
	bb = 0
	fo = m.G1
	if fo == 2 {
		goto bP
	}
	cA = bb
	cB = bb
bQ:
	fv = m.G1
	if fv == 2 {
		goto bR
	}
	cC = bb
bS:
	fC = m.G1
	if fC == 0 {
		goto bT
	}
	am = cB
bU:
	fE = m.G1
	if fE == 0 {
		goto bV
	}
	be = cA
	an = am
bW:
	fH = m.G1
	cE = 0
	if base.B2i32(fH == cE)|base.B2i32(cC == cE) != 0 {
		goto bX
	}
	bf = be
bY:
	fK = m.G1
	if fK == 0 {
		goto bZ
	}
	cG = an
b0:
	ao = cG
g:
	fN = m.G1
	if fN == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fX = m.G1
	if fX == 1 {
		d = o
		e = R
		f = u
		g = l
		h = 3
		goto a
	}
	bh = bg
	goto bO
bP:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 8
	fs = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(cz)))
	fu = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	cA = fu
	cB = ft
	goto bQ
b2:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = 0
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = an
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = be
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 8
	bg = 0
	goto h
bR:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cC = fB
	goto bS
bT:
	fD = *(*int32)(unsafe.Add(a, _consts[5]))
	am = fD
	goto bU
bV:
	if am != 0 {
		ao = am
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, _consts[6]))
	if !(0 <= bc) {
		be = bc
		an = 0
		goto bW
	}
	cD = bc & 16777215
	fF = *(*int32)(unsafe.Add(a, _consts[7]))
	if cD < fF {
		goto b3
	}
	bd = 0
b4:
	*(*int32)(unsafe.Add(a, _consts[5])) = bd
	bg = bd
	goto h
b3:
	fG = *(*int32)(unsafe.Add(a, uint32(cD<<4)+uint32(_consts[8])))
	bd = fG
	goto b4
bX:
	m.StepsLeft = b - 1
	fI = Fn4538(m)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto b2
	}
	bf = fI
	goto bY
bZ:
	if bf < 0 {
		ao = an
		goto g
	}
	cF = bf & 16777215
	fL = *(*int32)(unsafe.Add(a, _consts[7]))
	if fL <= cF {
		ao = 0
		goto g
	}
	fM = *(*int32)(unsafe.Add(a, uint32(cF<<4)+uint32(_consts[8])))
	cG = fM
	goto b0
b1:
	bg = ao
	goto h
ac:
	m.StepsLeft = b - 1
	f0 = Fn4490(m, o)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		d = o
		e = bi
		f = u
		g = l
		h = 4
		goto a
	}
	S = f0
	goto ad
ae:
	cI = f2
	goto af
ag:
	cJ = 2
	cK = 0
	f4 = m.G1
	if f4 == cJ {
		goto b5
	}
	ap = 16945038
	bk = cJ
	cL = cK
b6:
	gc = m.G1
	if gc == 2 {
		goto b7
	}
	cM = cK
b8:
	gj = m.G1
	if gj == 0 {
		goto b9
	}
	bl = cL
ca:
	gl = m.G1
	cN = 0
	if base.B2i32(gl == cN)|base.B2i32(cM == cN) != 0 {
		goto cb
	}
	cP = ap
cc:
	gp = m.G1
	if gp == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gz = m.G1
	if gz == 1 {
		d = o
		e = S
		f = u
		g = l
		h = 5
		goto a
	}
	aq = cQ
	goto ah
b5:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 12
	f8 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	ga = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	ap = f9
	bk = ga
	cL = gb
	goto b6
ce:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = cO
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ap
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = bl
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 12
	cQ = 0
	goto r
b7:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	cM = gi
	goto b8
b9:
	gk = *(*int32)(unsafe.Add(a, _consts[9]))
	bl = gk
	goto ca
cb:
	cO = 0
	m.StepsLeft = b - 1
	gm = Fn9419(m, bl, ap, bk, cO)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		goto ce
	}
	cP = gm
	goto cc
cd:
	cQ = cP
	goto r
ai:
	bn = 0
	gB = m.G1
	if gB == 2 {
		goto cf
	}
	bp = aq
	r = o
	cR = bn
cg:
	gJ = m.G1
	if gJ == 2 {
		goto ch
	}
	bq = bn
ci:
	gQ = m.G1
	if gQ == 0 {
		goto cj
	}
	cS = bn
	ar = cR
ck:
	gS = m.G1
	if gS == 0 {
		goto cl
	}
cm:
	gU = m.G1
	cT = 0
	if base.B2i32(gU == cT)|base.B2i32(bq == cT) != 0 {
		goto cn
	}
	bs = r
co:
	gX = m.G1
	if gX == 0 {
		goto cp
	}
cq:
	as = bs
cr:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(bq == 1) != 0 {
		goto cs
	}
	cV = as
ct:
	g1 = m.G1
	if g1 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hb = m.G1
	if hb == 1 {
		d = o
		e = aq
		f = u
		g = l
		h = 6
		goto a
	}
	bu = cY
	goto aj
cf:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 12
	gF = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(bo)))
	gH = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bp = gG
	r = gH
	cR = gI
	goto cg
t:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = cX
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bp
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = ar
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 12
	cY = 0
	goto s
ch:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	bq = gP
	goto ci
cj:
	gR = m.G0
	br = gR - 16
	m.G0 = br
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = r
	cS = base.B2i32(r == 0)
	ar = br
	goto ck
cl:
	if cS != 0 {
		goto u
	}
	if r&3 != 0 {
		goto u
	}
	gT = *(*int32)(unsafe.Add(a, uint32(r)))
	if gT&31 == 5 {
		as = r
		goto cr
	}
u:
	goto cm
cn:
	m.StepsLeft = b - 1
	gV = Fn7537(m, r, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		cW = r
		cX = 0
		goto t
	}
	bs = gV
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bs
	goto cq
cs:
	m.StepsLeft = b - 1
	gZ = Fn9521(m, bp, as)
	a = m.M
	b = m.StepsLeft
	cU = 1
	g0 = m.G1
	if g0 == cU {
		cW = as
		cX = cU
		goto t
	}
	cV = gZ
	goto ct
cu:
	m.G0 = ar + 16
	cY = cV
	goto s
ak:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bu
	at = q + 4
	au = q + 12
	av = q + 8
	aw = q + 16
	goto al
am:
	m.StepsLeft = b - 1
	Fn6237(m, at, 0, 2, au, av, aw)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		d = at
		e = au
		f = av
		g = aw
		h = 7
		goto a
	}
	goto an
ao:
	hg = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cZ = hg
	goto ap
aq:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	by = bx & 2048
	if by != 0 {
		G = bx
		H = n
		I = by
		J = y
		goto c
	}
	T = base.B2i32(bx&16415 != 16389)
	D = by
	goto ar
as:
	c0 = hi
	goto at
au:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(c == 8) != 0 {
		goto cv
	}
cw:
	goto av
cv:
	m.StepsLeft = b - 1
	Fn9432(m, k)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		d = T
		e = n
		f = D
		g = y
		h = 8
		goto a
	}
	goto cw
aw:
	ax = 0
	hm = m.G1
	if hm == 2 {
		goto cx
	}
	v = k
	E = 17353756
	U = ax
	c1 = ax
cy:
	hv = m.G1
	if hv == 2 {
		goto cz
	}
	bz = ax
cA:
	hC = m.G1
	if hC != 0 {
		goto cB
	}
	F = base.B2i32(v == 0)
cC:
	hD = m.G1
	if hD == 0 {
		goto cD
	}
	c4 = ax
	az = U
	aA = F
cE:
	hF = m.G1
	if hF == 0 {
		goto cF
	}
cG:
	hG = m.G1
	c6 = 0
	if base.B2i32(hG == c6)|base.B2i32(bz == c6) != 0 {
		goto cH
	}
cI:
	hI = m.G1
	if hI == 0 {
		goto cJ
	}
cK:
	hJ = m.G1
	if hJ == 0 {
		goto cL
	}
	aB = az
	aC = aA
i:
	hL = m.G1
	if hL == 0 {
		goto cM
	}
	bB = E
cN:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(bz == 1) != 0 {
		goto cO
	}
cP:
	hP = m.G1
	if hP == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hZ = m.G1
	if hZ == 1 {
		d = T
		e = n
		f = D
		g = y
		h = 9
		goto a
	}
	p = de
	goto ax
cx:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 16
	hq = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(ay)))
	hs = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	v = hr
	E = hs
	U = hu
	c1 = ht
	goto cy
w:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = dd
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = v
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = db
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 16
	de = 0
	goto v
cz:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	bz = hB
	goto cA
cB:
	F = c1
	goto cC
cD:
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
	hE = *(*int32)(unsafe.Add(a, uint32(v)))
	if hE&31 != 12 {
		aB = U
		aC = F
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	c3 = c2 & -2
	c4 = c3
	az = c2
	aA = c3
	goto cE
cF:
	bA = c4
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == bA {
		goto cK
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bA+52)))
	if c5 != 0 {
		bA = c5
		goto cR
	}
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn4999(m, aA, E)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		da = E
		db = az
		dc = aA
		dd = 0
		goto w
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	c7 = v + 20
	if az&1 != 0 {
		goto cS
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = hK
cT:
	de = c8
	goto v
cS:
	c8 = c7
	goto cT
cM:
	hM = *(*int32)(unsafe.Add(a, uint32(E)))
	bB = hM
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn5000(m, v, bB)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	hO = m.G1
	if hO == c9 {
		da = bB
		db = aB
		dc = aC
		dd = c9
		goto w
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if p == 0 {
		dr = p
		bL = n
		bM = D
		bN = y
		goto aT
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if aE&196608 == 0 {
		bO = p
		aP = n
		aQ = D
		aR = aE
		goto n
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(h1)+16))
	if bC&3 == 0 {
		bO = p
		aP = n
		aQ = bC
		aR = aE
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	aF = base.B2i32(bC&2 == 0)
	aG = aE
	goto az
aA:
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
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if h3&64 != 0 {
		Y = V
		goto b
	}
	aH = V
	goto aB
aC:
	h5 = m.G1
	if h5 == 2 {
		goto cU
	}
	W = aH
	X = n
cV:
	ic = m.G1
	if ic == 2 {
		goto cW
	}
	bD = 0
cX:
	ik = m.G1
	if X != 0 {
		goto cY
	}
	dg = 1
cZ:
	if dg != 0 {
		goto c0
	}
	aI = W
c1:
	ip = m.G1
	if ip == 0 {
		goto c2
	}
	bF = X
c3:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(bD == 1) != 0 {
		goto c4
	}
	dk = aI
c5:
	iu = m.G1
	if iu == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	iE = m.G1
	if iE == 1 {
		d = aH
		e = n
		f = aF
		g = aG
		h = 10
		goto a
	}
	dp = bG
	goto aD
cU:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 8
	h9 = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(h9)))
	ia = *(*int32)(unsafe.Add(a, uint32(df)))
	ib = *(*int32)(unsafe.Add(a, uint32(df)+4))
	W = ia
	X = ib
	goto cV
x:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = dn
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dl
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = dm
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 8
	bG = 0
	goto j
cW:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	bD = ij
	goto cX
cY:
	dg = ik
	goto cZ
c0:
	il = m.G1
	dh = 0
	if base.B2i32(il == dh)|base.B2i32(bD == dh) != 0 {
		goto c7
	}
	bE = W
c8:
	io = m.G1
	if io == 0 {
		goto c9
	}
	aI = bE
	goto c1
c7:
	di = 0
	m.StepsLeft = b - 1
	im = Fn4516(m, W, di)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		dl = W
		dm = X
		dn = di
		goto x
	}
	bE = im
	goto c8
c9:
	bG = bE
	goto j
c2:
	iq = *(*int32)(unsafe.Add(a, uint32(X+68)))
	bF = iq & 16777215
	goto c3
c4:
	m.StepsLeft = b - 1
	is = Fn4516(m, aI, bF)
	a = m.M
	b = m.StepsLeft
	dj = 1
	it = m.G1
	if it == dj {
		dl = aI
		dm = bF
		dn = dj
		goto x
	}
	dk = is
	goto c5
c6:
	bG = dk
	goto j
aE:
	m.G0 = q + 32
	m.StepsLeft = b
	return k
aF:
	m.StepsLeft = b - 1
	Fn5100(m, k)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		d = G
		e = H
		f = I
		g = J
		h = 11
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	iK = *(*int32)(unsafe.Add(a, _consts[10]))
	aJ = iK
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4959(m, aJ, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		d = aJ
		e = bH
		f = bI
		g = bJ
		h = 12
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	iP = *(*int32)(unsafe.Add(a, _consts[10]))
	aN = iP
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn4959(m, aN, 16849171, 0)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		d = aN
		e = aK
		f = aL
		g = aM
		h = 13
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	iU = *(*int32)(unsafe.Add(a, _consts[10]))
	aO = iU
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4959(m, aO, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		d = aO
		e = bL
		f = bM
		g = bN
		h = 14
		goto a
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	iZ = *(*int32)(unsafe.Add(a, _consts[10]))
	aS = iZ
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4959(m, aS, 16849171, 0)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		d = aS
		e = aP
		f = aQ
		g = aR
		h = 15
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	ds = 2
	i4 = m.G1
	if i4 == ds {
		goto da
	}
	aW = Z
	bQ = 1
	bR = ds
db:
	jc = m.G1
	if jc == 2 {
		goto dc
	}
	bS = 0
dd:
	jj = m.G1
	dt = 0
	if base.B2i32(jj == dt)|base.B2i32(bS == dt) != 0 {
		goto de
	}
	bT = aW
df:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(bS == 1) != 0 {
		goto dg
	}
dh:
	jo = m.G1
	if jo == 0 {
		goto di
	}
dj:
	jy = m.G1
	if jy == 1 {
		d = Z
		e = aT
		f = aU
		g = aV
		h = 16
		goto a
	}
	goto a5
da:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 12
	i8 = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(bP)))
	ja = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	aW = i9
	bQ = ja
	bR = jb
	goto db
y:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = dw
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dv
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bR
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 12
	goto dj
dc:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	bS = ji
	goto dd
de:
	m.StepsLeft = b - 1
	jk = Fn10703(m, aW, bQ, bR)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		dv = aW
		dw = 0
		goto y
	}
	bT = jk
	goto df
dg:
	m.StepsLeft = b - 1
	Fn5130(m, bT)
	a = m.M
	b = m.StepsLeft
	du = 1
	jn = m.G1
	if jn == du {
		dv = bT
		dw = du
		goto y
	}
	goto dh
di:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, dh, di, dj, dk, dl, v, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var T, U, s, bO, bP, bQ, bR, A, B, dv, dw, dx, dy, dz, dA, dB int32
	var f, dC, bS, bT, C, V, W, au, dD, dE, bU, dF, bV, bW, bX, dG int32
	var t, av, d, e, dH, bY, dI, dJ, dK, dL, dM, bZ, dN, dO, aw, aZ int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, b0, dX, dY, b1, dZ, d0, d1, d2 int32
	var d3, d4, d5, b2, d6, d7, d8, b3, d9, a0, ea, X, eb, b4, b5, F int32
	var a1, g, h, ec, ax, a2, a3, ed, b6, ee, ef, a4, eg, b7, a5, b8 int32
	var b9, ay, c, Y, eh, ca, ei, cb, ej, ek, el, em, en, eo, ep, y int32
	var eq, er, es, et, eu, ev, ew, cc, ex, cd, ey, ez, eA, ce, eB, eC int32
	var cf, cg, eD, eE, eF, eG, eH, eI, ch, eJ, eK, eL, eM, eN, ci, eO int32
	var Z, eP, cj, ck, aa, cl, eQ, eR, w, cm, eS, eT, eU, a6, eV, G int32
	var eW, H, eX, cn, eY, I, eZ, e0, e1, e2, e3, ab, e4, e5, e6, e7 int32
	var e8, az, co, cp, cq, cr, e9, fa, fb, fc, fd, fe, ff, aA, fg, fh int32
	var cs, ct, cu, a7, fi, fj, ac, ad, ae, aB, fk, cv, aC, fl, cw, fm int32
	var fn, af, fo, cx, J, cy, fp, cz, aD, fq, fr, cA, fs, K, ft, a8 int32
	var fu, aE, fv, fw, a9, fx, fy, cB, fz, ba, bb, bc, bd, fA, fB, fC int32
	var fD, fE, fF, ag, fG, fH, fI, cC, fJ, be, fK, ah, fL, fM, fN, bf int32
	var fO, u, D, fP, fQ, fR, fS, aF, fT, bg, fU, fV, cD, cE, cF, cG int32
	var aG, fW, fX, cH, L, fY, cI, cJ, cK, cL, bh, aH, fZ, f0, f1, bi int32
	var f2, aI, cM, cN, cO, E, N, f3, f4, cP, cQ, f5, O, f6, f7, f8 int32
	var f9, ga, ai, gb, gc, gd, ge, gf, aJ, cR, cS, cT, cU, gg, gh, gi int32
	var gj, gk, gl, gm, aK, gn, gp, cV, cW, cX, bj, gq, gr, aj, ak, al int32
	var aL, gs, cY, aM, gt, cZ, gu, gv, am, gw, c0, P, c1, gx, c2, aN int32
	var gy, gz, c3, gA, Q, gB, bk, gC, aO, gD, gE, bl, gF, gG, c4, gH int32
	var bm, bn, bo, bp, gI, gJ, gK, gL, gM, gN, an, gO, gP, gQ, c5, gR int32
	var bq, gS, aP, gT, gU, gV, aQ, gW, gX, gY, c6, aR, ao, aS, aT, gZ int32
	var br, bs, bt, bu, bv, bw, bx, by, g0, g1, aU, g2, g3, g4, aV, R int32
	var S, ap, aq, ar, as, at, g5, g6, aW, g7, g8, g9, c7, bz, bA, bB int32
	var bC, bD, bE, bF, ha, hb, aX, hc, hd, he, c8, bG, bH, bI, bJ, bK int32
	var bL, bM, hf, hg, aY, hh, hi, hj, c9, da, db, dc, dd, de, df, dg int32
	var hk, hl, bN, hm, hn, ho, i, j, k, l, n, o, p, q, r, hp int32
	var hq, hr, hs, ht, hu, x, hv, hw, hx int32
	_ = gU
	z = 0
	dh = m.G1
	if dh == 2 {
		goto m
	}
	T = l0
	U = l1
	s = l2
	bO = z
	bP = z
	bQ = z
	bR = z
	A = z
	B = z
n:
	dv = m.G1
	if dv == 2 {
		goto o
	}
	f = z
p:
	dC = m.G1
	if dC == 0 {
		goto q
	}
	C = bO
	V = bP
	W = bQ
	au = bR
r:
	dD = m.G1
	if dD == 0 {
		goto s
	}
	t = T
	av = U
	d = V
	e = au
t:
	dH = m.G1
	bY = 0
	if base.B2i32(dH == bY)|base.B2i32(f == bY) != 0 {
		goto u
	}
	a0 = av
v:
	ea = m.G1
	if ea == 0 {
		goto w
	}
	F = a0
	a1 = C
	g = A
	h = B
x:
	ec = m.G1
	if ec == 0 {
		goto y
	}
	a3 = a1
z:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
B:
	ef = m.G1
	if ef == 0 {
		goto C
	}
	a4 = a3
D:
	eg = m.G1
	if eg == 0 {
		goto E
	}
	ay = F
	c = s
	Y = a4
F:
	eh = m.G1
	if Y != 0 {
		goto G
	}
	ca = 1
H:
	if ca != 0 {
		goto I
	}
	aa = ay
	cl = Y
J:
	eQ = m.G1
	eR = m.G1
	if eR != 0 {
		goto K
	}
	w = base.B2i32(e == 0)
L:
	if w != 0 {
		goto M
	}
	cm = 1
N:
	if cm != 0 {
		goto O
	}
	G = aa
P:
	eW = m.G1
	if eW == 0 {
		goto Q
	}
	H = t
R:
	eX = m.G1
	if H != 0 {
		goto S
	}
	cn = 1
T:
	if cn != 0 {
		goto U
	}
	ah = G
V:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
	bf = H
X:
	fO = m.G1
	if fO == 0 {
		aR = bf
		ao = ah
		aS = w
		aT = d
		goto b
	}
	u = bf
	D = ah
Y:
	fP = m.G1
	if fP == 0 {
		goto Z
	}
	aF = w
aa:
	fT = m.G1
	if fT == 0 {
		goto ab
	}
	cK = aF
	cL = d
ac:
	bh = cK
	aH = cL
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
	bi = bh
af:
	f2 = m.G1
	if f2 == 0 {
		goto ag
	}
	cN = bi
	cO = aH
ah:
	E = cN
	N = cO
f:
	f3 = m.G1
	f4 = m.G1
	if f4 != 0 {
		goto ai
	}
	cP = base.B2i32(D != 2)
aj:
	if cP != 0 {
		goto ak
	}
	cQ = 1
al:
	if cQ != 0 {
		goto am
	}
	aP = D
an:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(f == 8) != 0 {
		goto ao
	}
ap:
	aQ = aP
aq:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(f == 9) != 0 {
		goto ar
	}
	c6 = u
as:
	aR = c6
	ao = aQ
	aS = E
	aT = N
b:
	gZ = m.G1
	if gZ == 0 {
		goto at
	}
	br = aR
	bs = ao
	bt = c
	bu = aS
	bv = aT
	bw = e
	bx = g
	by = h
au:
	g0 = m.G1
	if g0 == 0 {
		goto av
	}
	aU = br
aw:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(f == 10) != 0 {
		goto ax
	}
ay:
	g4 = m.G1
	if g4 == 0 {
		goto az
	}
	aV = aU
	R = bs
	S = bt
	ap = bu
	aq = bv
	ar = bw
	as = bx
	at = by
c:
	g5 = m.G1
	if g5 == 0 {
		goto aA
	}
	aW = aV
aB:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 11) != 0 {
		goto aC
	}
aD:
	g9 = m.G1
	if g9 == 0 {
		goto aE
	}
	c7 = aW
	bz = R
	bA = S
	bB = ap
	bC = aq
	bD = ar
	bE = as
	bF = at
aF:
	ha = m.G1
	if ha == 0 {
		goto aG
	}
	aX = c7
aH:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(f == 12) != 0 {
		goto aI
	}
aJ:
	he = m.G1
	if he == 0 {
		goto aK
	}
	c8 = aX
	bG = bz
	bH = bA
	bI = bB
	bJ = bC
	bK = bD
	bL = bE
	bM = bF
aL:
	hf = m.G1
	if hf == 0 {
		goto aM
	}
	aY = c8
aN:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(f == 13) != 0 {
		goto aO
	}
aP:
	hj = m.G1
	if hj == 0 {
		goto aQ
	}
	c9 = aY
	da = bG
	db = bH
	dc = bI
	dd = bJ
	de = bK
	df = bL
	dg = bM
aR:
	hk = m.G1
	if hk == 0 {
		goto aS
	}
	bN = c9
aT:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(f == 14) != 0 {
		goto aU
	}
aV:
	ho = m.G1
	if ho == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 36
	dl = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(v)))
	dn = *(*int32)(unsafe.Add(a, uint32(v)+8))
	do = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(v)+24))
	ds = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dt = *(*int32)(unsafe.Add(a, uint32(v)+32))
	du = *(*int32)(unsafe.Add(a, uint32(v)+4))
	T = dm
	U = du
	s = dn
	bO = do
	bP = dp
	bQ = dq
	bR = dr
	A = ds
	B = dt
	goto n
a:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = r
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = q
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 36
	m.StepsLeft = b
	return 0
o:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	f = dB
	goto p
q:
	bS = m.G0
	bT = bS - 16
	m.G0 = bT
	C = bS
	V = 2
	W = bT
	au = 1
	goto r
s:
	switch T {
	case 0:
		bV = T
		bW = V
		bX = au
	case 1:
		bU = V
		goto g
	case 2:
		goto aX
	default:
		br = T
		bs = U
		bt = s
		bu = C
		bv = V
		bw = au
		bx = A
		by = B
		goto au
	}
aY:
	dG = *(*int32)(unsafe.Add(a, _consts[11]))
	t = bV
	av = dG
	d = bW
	e = bX
	goto t
g:
	dF = *(*int32)(unsafe.Add(a, uint32(U)))
	bV = dF >> 1
	bW = bU
	bX = 0
	goto aY
aX:
	dE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bU = dE
	goto g
u:
	dI = m.G1
	if dI == 2 {
		goto aZ
	}
	aw = s
	aZ = av
a0:
	dP = m.G1
	dQ = m.G1
	if dQ == 2 {
		goto a1
	}
	b0 = 0
a2:
	if base.B2i32(dP == 0)|base.B2i32(b0 == 0) != 0 {
		goto a3
	}
	b1 = aw
a4:
	dZ = m.G1
	if dZ == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d9 = m.G1
	if d9 == 1 {
		i = t
		j = av
		k = s
		l = C
		n = d
		o = e
		p = A
		q = B
		r = 0
		goto a
	}
	a0 = b3
	goto v
aZ:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 8
	dM = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(bZ)))
	dO = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	aw = dN
	aZ = dO
	goto a0
a6:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aw
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = aZ
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 8
	b3 = 0
	goto h
a1:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	b0 = dW
	goto a2
a3:
	m.StepsLeft = b - 1
	dX = Fn10545(m, aw, aZ, 2)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto a6
	}
	b1 = dX
	goto a4
a5:
	b3 = b1
	goto h
w:
	if a0&-3 != 0 {
		goto a7
	}
	X = 19316084
a8:
	if s == 0 {
		aV = t
		R = X
		S = s
		ap = C
		aq = d
		ar = e
		as = A
		at = B
		goto c
	}
	if s&3 != 0 {
		aV = t
		R = X
		S = s
		ap = C
		aq = d
		ar = e
		as = A
		at = B
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	if eb&31 != 12 {
		aV = t
		R = X
		S = s
		ap = C
		aq = d
		ar = e
		as = A
		at = B
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b5 = b4 & -2
	F = X
	a1 = b5
	g = b4
	h = b5
	goto x
a7:
	X = 19316020
	goto a8
y:
	ax = a1
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == ax {
		a4 = ax
		goto D
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)+52))
	if a2 != 0 {
		ax = a2
		goto a9
	}
	a3 = a2
	goto z
A:
	m.StepsLeft = b - 1
	Fn4999(m, h, F)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	ee = m.G1
	if ee == b6 {
		i = t
		j = F
		k = s
		l = a3
		n = d
		o = e
		p = g
		q = h
		r = b6
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	b7 = s + 20
	if g&1 == 0 {
		goto ba
	}
	b8 = b7
bb:
	b9 = 2
	ay = b9
	c = b8
	Y = base.B2i32(d == b9)
	goto F
ba:
	a5 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if a5 == 0 {
		c7 = t
		bz = F
		bA = a5
		bB = a4
		bC = d
		bD = e
		bE = g
		bF = h
		goto aF
	}
	b8 = a5
	goto bb
G:
	ca = eh
	goto H
I:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(f == 2) != 0 {
		goto bc
	}
	Z = ay
bd:
	eP = m.G1
	if eP == 0 {
		goto be
	}
	ck = Y
bf:
	aa = Z
	cl = ck
	goto J
bc:
	cb = 0
	ej = m.G1
	if ej == 2 {
		goto bg
	}
	y = d
bh:
	eq = m.G1
	if eq == 2 {
		goto bi
	}
	cc = cb
bj:
	ex = m.G1
	if ex != 0 {
		goto bk
	}
	cd = base.B2i32(y == 0)
bl:
	ey = m.G1
	if ey == 0 {
		goto bm
	}
bn:
	eA = m.G1
	ce = 0
	if base.B2i32(eA == ce)|base.B2i32(cc == ce) != 0 {
		goto bo
	}
	cf = y
bp:
	cg = cf
bq:
	eD = m.G1
	if eD == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eO = m.G1
	if eO == 1 {
		i = t
		j = ay
		k = c
		l = Y
		n = d
		o = e
		p = g
		q = h
		r = 2
		goto a
	}
	Z = ci
	goto bd
bg:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	y = ep
	goto bh
bs:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	ch = 4
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + ch
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = y
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + ch
	ci = 0
	goto i
bi:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	cc = ew
	goto bj
bk:
	cd = cb
	goto bl
bm:
	if cd != 0 {
		goto j
	}
	if y&3 != 0 {
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(y)))
	if ez&31 == 5 {
		cg = y
		goto bq
	}
j:
	goto bn
bo:
	m.StepsLeft = b - 1
	eB = Fn7540(m, y, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto bs
	}
	cf = eB
	goto bp
br:
	ci = cg
	goto i
be:
	cj = base.B2i32(Z == 2)
	if Z == 2 {
		c8 = t
		bG = Z
		bH = c
		bI = cj
		bJ = d
		bK = e
		bL = g
		bM = h
		goto aL
	}
	ck = cj
	goto bf
K:
	w = cl
	goto L
M:
	cm = eQ
	goto N
O:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 3) != 0 {
		goto bt
	}
	a6 = aa
bu:
	eV = m.G1
	if eV == 0 {
		aR = t
		ao = a6
		aS = w
		aT = d
		goto b
	}
	G = a6
	goto P
bt:
	m.StepsLeft = b - 1
	eT = Fn1913(m, c, aa)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		i = t
		j = aa
		k = c
		l = w
		n = d
		o = e
		p = g
		q = h
		r = 3
		goto a
	}
	a6 = eT
	goto bu
Q:
	if t != 0 {
		u = t
		D = G
		goto Y
	}
	H = base.B2i32(G != 2)
	goto R
S:
	cn = eX
	goto T
U:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 4) != 0 {
		goto bv
	}
	be = G
bw:
	fK = m.G1
	if fK == 0 {
		aR = H
		ao = be
		aS = w
		aT = d
		goto b
	}
	ah = be
	goto V
bv:
	I = 0
	eZ = m.G1
	if eZ == 2 {
		goto bx
	}
	az = I
	co = I
	cp = I
	cq = I
	cr = I
by:
	e9 = m.G1
	if e9 == 2 {
		goto bz
	}
	aA = I
bA:
	fg = m.G1
	if fg == 0 {
		goto bB
	}
	ac = co
	ad = cp
	ae = cq
	aB = cr
bC:
	fk = m.G1
	if fk == 0 {
		goto bD
	}
	aC = az
bE:
	fl = m.G1
	cw = 0
	if base.B2i32(fl == cw)|base.B2i32(aA == cw) != 0 {
		goto bF
	}
	af = ac
bG:
	fo = m.G1
	if fo == 0 {
		goto bH
	}
	J = aC
	cy = af
bI:
	fp = m.G1
	if fp == 0 {
		goto bJ
	}
	aD = cy
bK:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(aA == 1) != 0 {
		goto bL
	}
	K = aD
bM:
	ft = m.G1
	if ft == 0 {
		goto bN
	}
	a8 = ad
bO:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(aA == 2) != 0 {
		goto bP
	}
	a9 = J
bQ:
	fx = m.G1
	if fx == 0 {
		goto bR
	}
bS:
	cB = K
bT:
	fz = m.G1
	if fz == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fJ = m.G1
	if fJ == 1 {
		i = H
		j = G
		k = c
		l = w
		n = d
		o = e
		p = g
		q = h
		r = 4
		goto a
	}
	be = cC
	goto bw
bx:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 20
	e3 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	az = e4
	co = e8
	cp = e5
	cq = e6
	cr = e7
	goto by
d:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = bd
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ba
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = aB
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 20
	cC = 0
	goto k
bz:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	aA = ff
	goto bA
bB:
	fh = m.G0
	cs = fh - 16
	m.G0 = cs
	ct = az + 17
	cu = 24
	if uint32(cu) < uint32(ct) {
		goto bV
	}
	a7 = cu
bW:
	m.StepsLeft = b - 1
	fi = Fn5675(m, a7)
	a = m.M
	b = m.StepsLeft
	fj = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = base.B2i32(fi == 0)
	ad = a7
	ae = cs
	aB = fj
	goto bC
bV:
	a7 = ct
	goto bW
bD:
	if ac != 0 {
		J = az
		cy = ac
		goto bI
	}
	m.StepsLeft = b - 1
	cv = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cv
	aC = cv
	goto bE
bF:
	m.StepsLeft = b - 1
	fm = Fn5521(m, aC, aB, 5, ad)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		ba = aC
		bb = ac
		bc = ad
		bd = 0
		goto d
	}
	af = fm
	goto bG
bH:
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(af+16))) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(af+12))) = cx
	cB = af
	goto bT
bJ:
	m.StepsLeft = b - 1
	cz = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cz
	aD = cz
	goto bK
bL:
	m.StepsLeft = b - 1
	fr = Fn5521(m, aD, aB, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cA = 1
	fs = m.G1
	if fs == cA {
		ba = J
		bb = aD
		bc = ad
		bd = cA
		goto d
	}
	K = fr
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(K+20))) = J
	*(*int64)(unsafe.Add(a, uint32(K+12))) = 0
	a8 = K + 16
	goto bO
bP:
	aE = 1
	m.StepsLeft = b - 1
	fv = Fn5723(m, aE, J, aE, aE)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == aE {
		ba = J
		bb = K
		bc = a8
		bd = 2
		goto d
	}
	a9 = fv
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	fy = 0
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(fy)
	goto bS
bU:
	m.G0 = ae + 16
	cC = cB
	goto k
W:
	m.StepsLeft = b - 1
	fM = Fn9391(m, ah, 0)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		i = H
		j = ah
		k = c
		l = w
		n = d
		o = e
		p = g
		q = h
		r = 5
		goto a
	}
	bf = fM
	goto X
Z:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = base.B2i32(uint32(u) <= uint32(fR-fS))
	goto aa
ab:
	if aF != 0 {
		E = aF
		N = d
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fU = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = fU - fV
	cE = c + 8
	if cE != bg {
		goto bX
	}
	L = cD
bY:
	fY = base.B2i32(uint32(u) <= uint32(L))
	if uint32(u) <= uint32(L) {
		E = fY
		N = L
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cJ = base.B2i32(cI == 2)
	if cI == 2 {
		c9 = u
		da = D
		db = c
		dc = cJ
		dd = L
		de = e
		df = g
		dg = h
		goto aR
	}
	cK = cJ
	cL = L
	goto ac
bX:
	cF = bg
	cG = cD
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(aG)))
	cH = fW - fX + cG
	if cE != aG {
		cF = aG
		cG = cH
		goto bZ
	}
	L = cH
	goto bY
ae:
	m.StepsLeft = b - 1
	f0 = Fn1882(m, c)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		i = u
		j = D
		k = c
		l = bh
		n = aH
		o = e
		p = g
		q = h
		r = 6
		goto a
	}
	bi = f0
	goto af
ag:
	aI = bi + aH
	cM = base.B2i32(uint32(aI) < uint32(u))
	if uint32(aI) < uint32(u) {
		bh = cM
		aH = aI
		goto ad
	}
	cN = cM
	cO = aI
	goto ah
ai:
	cP = E
	goto aj
ak:
	cQ = f3
	goto al
am:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(f == 7) != 0 {
		goto b0
	}
	bq = D
b1:
	gS = m.G1
	if gS == 0 {
		aQ = bq
		goto aq
	}
	aP = bq
	goto an
b0:
	O = 0
	f6 = m.G1
	if f6 == 2 {
		goto b2
	}
	aJ = O
	cR = O
	cS = O
	cT = O
	cU = O
b3:
	gg = m.G1
	if gg == 2 {
		goto b4
	}
	aK = O
b5:
	gn = m.G1
	if gn == 0 {
		goto b6
	}
	aj = cR
	ak = cS
	al = cT
	aL = cU
b7:
	gs = m.G1
	if gs == 0 {
		goto b8
	}
	aM = aJ
b9:
	gt = m.G1
	cZ = 0
	if base.B2i32(gt == cZ)|base.B2i32(aK == cZ) != 0 {
		goto ca
	}
	am = aj
cb:
	gw = m.G1
	if gw == 0 {
		goto cc
	}
	P = aM
	c1 = am
cd:
	gx = m.G1
	if gx == 0 {
		goto ce
	}
	aN = c1
cf:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(aK == 1) != 0 {
		goto cg
	}
	Q = aN
ch:
	gB = m.G1
	if gB == 0 {
		goto ci
	}
	bk = ak
cj:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(aK == 2) != 0 {
		goto ck
	}
	bl = P
cl:
	gF = m.G1
	if gF == 0 {
		goto cm
	}
cn:
	c4 = Q
co:
	gH = m.G1
	if gH == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gR = m.G1
	if gR == 1 {
		i = u
		j = D
		k = c
		l = E
		n = N
		o = e
		p = g
		q = h
		r = 7
		goto a
	}
	bq = c5
	goto b1
b2:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 20
	ga = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(ai)))
	gc = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aJ = gb
	cR = gf
	cS = gc
	cT = gd
	cU = ge
	goto b3
e:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = bp
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bm
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = aL
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 20
	c5 = 0
	goto l
b4:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	aK = gm
	goto b5
b6:
	gp = m.G0
	cV = gp - 16
	m.G0 = cV
	cW = aJ + 17
	cX = 24
	if uint32(cX) < uint32(cW) {
		goto cq
	}
	bj = cX
cr:
	m.StepsLeft = b - 1
	gq = Fn5675(m, bj)
	a = m.M
	b = m.StepsLeft
	gr = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = base.B2i32(gq == 0)
	ak = bj
	al = cV
	aL = gr
	goto b7
cq:
	bj = cW
	goto cr
b8:
	if aj != 0 {
		P = aJ
		c1 = aj
		goto cd
	}
	m.StepsLeft = b - 1
	cY = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = cY
	aM = cY
	goto b9
ca:
	m.StepsLeft = b - 1
	gu = Fn5521(m, aM, aL, 5, ak)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		bm = aM
		bn = aj
		bo = ak
		bp = 0
		goto e
	}
	am = gu
	goto cb
cc:
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(am+16))) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(am+12))) = c0
	c4 = am
	goto co
ce:
	m.StepsLeft = b - 1
	c2 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = c2
	aN = c2
	goto cf
cg:
	m.StepsLeft = b - 1
	gz = Fn5521(m, aN, aL, 8197, 24)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	gA = m.G1
	if gA == c3 {
		bm = P
		bn = aN
		bo = ak
		bp = c3
		goto e
	}
	Q = gz
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(Q+20))) = P
	*(*int64)(unsafe.Add(a, uint32(Q+12))) = 0
	bk = Q + 16
	goto cj
ck:
	aO = 1
	m.StepsLeft = b - 1
	gD = Fn5723(m, aO, P, aO, aO)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == aO {
		bm = P
		bn = Q
		bo = bk
		bp = 2
		goto e
	}
	bl = gD
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(gG)
	goto cn
cp:
	m.G0 = al + 16
	c5 = c4
	goto l
ao:
	m.StepsLeft = b - 1
	gU = Fn9391(m, aP, 0)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		i = u
		j = aP
		k = c
		l = E
		n = N
		o = e
		p = g
		q = h
		r = 8
		goto a
	}
	goto ap
ar:
	m.StepsLeft = b - 1
	gX = Fn1878(m, c, aQ, u)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		i = u
		j = aQ
		k = c
		l = E
		n = N
		o = e
		p = g
		q = h
		r = 9
		goto a
	}
	c6 = gX
	goto as
at:
	m.G0 = W + 16
	m.StepsLeft = b
	return ao
av:
	*(*int32)(unsafe.Add(a, uint32(W))) = br
	g1 = *(*int32)(unsafe.Add(a, _consts[12]))
	aU = g1
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4959(m, aU, 16972573, W)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		i = aU
		j = bs
		k = bt
		l = bu
		n = bv
		o = bw
		p = bx
		q = by
		r = 10
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	g6 = *(*int32)(unsafe.Add(a, uint32(R)))
	aW = g6
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5000(m, S, aW)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		i = aW
		j = R
		k = S
		l = ap
		n = aq
		o = ar
		p = as
		q = at
		r = 11
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	hb = *(*int32)(unsafe.Add(a, _consts[12]))
	aX = hb
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4959(m, aX, 16797869, 0)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		i = aX
		j = bz
		k = bA
		l = bB
		n = bC
		o = bD
		p = bE
		q = bF
		r = 12
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	hg = *(*int32)(unsafe.Add(a, _consts[13]))
	aY = hg
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4959(m, aY, 16903543, 0)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		i = aY
		j = bG
		k = bH
		l = bI
		n = bJ
		o = bK
		p = bL
		q = bM
		r = 13
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	hl = *(*int32)(unsafe.Add(a, _consts[14]))
	bN = hl
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4959(m, bN, 16903230, 0)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		i = bN
		j = da
		k = db
		l = dc
		n = dd
		o = de
		p = df
		q = dg
		r = 14
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2565(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bm, bn, bo, bp, bq, e, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var c, N, aH, aI, aJ, O, C, G, D, bA, bB, bC, bD, bE, bF, bG int32
	var l, bH, bI, ao, bJ, bK, P, Q, d, bL, aK, bM, bN, F, bO, bP int32
	var bQ, R, bR, bS, aL, bT, S, bU, ap, aM, bV, bW, bX, aq, bY, bZ int32
	var T, f, p, b0, b1, b2, U, b3, b4, b5, b6, V, q, b7, b8, b9 int32
	var W, ca, aN, H, cb, cc, cd, g, ce, aO, aP, cf, cg, X, E, ch int32
	var ci, cj, I, ck, aQ, Y, aR, Z, aS, aT, ar, aU, aa, aV, aW, aX int32
	var aY, as, at, ab, au, av, aZ, a0, a1, a2, a3, aw, a4, a5, a6, a7 int32
	var a8, a9, ax, ba, J, ac, ad, j, cl, bb, k, bc, cm, cn, co, cp int32
	var cq, bd, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, be, cD int32
	var cE, h, bf, ae, af, ag, bg, cF, ah, ay, az, aA, ai, cG, cH, aj int32
	var cI, cJ, cK, aB, cL, cM, cN, cO, cP, bh, bi, bj, cQ, cR, aC, cS int32
	var cT, aD, aE, cU, n, cV, r, s, t, u, v, w, x, y, cW, cX int32
	var cY, cZ, c0, c1, i, c2, c3, c4 int32
	var c5, c6, K, aF, bk, ak, aG, bl, al, z, c7, am, an, c8, c9, L int64
	var da, A, B int64
	_, _ = cM, cO
	o = 0
	bm = m.G1
	if bm == 2 {
		goto f
	}
	c = l0
	K = l1
	N = l2
	aH = o
	aI = o
	aJ = o
	O = o
	C = o
	G = o
	aF = 0
	D = o
g:
	bA = m.G1
	if bA == 2 {
		goto h
	}
	l = o
i:
	bH = m.G1
	if bH == 0 {
		goto j
	}
	P = aH
	Q = aI
	d = aJ
k:
	bL = m.G1
	aK = 0
	if base.B2i32(bL == aK)|base.B2i32(l == aK) != 0 {
		goto l
	}
	F = P
m:
	bO = m.G1
	if bO == 0 {
		goto n
	}
	R = Q
	ak = aF
o:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	S = F
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
	al = K
	T = S
	f = R
	p = O
	z = ak
s:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(l == 2) != 0 {
		goto t
	}
	U = T
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	am = al
	V = U
	q = G
w:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(l == 3) != 0 {
		goto x
	}
	W = V
y:
	ca = m.G1
	if ca == 0 {
		goto z
	}
	an = am
	H = W
A:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(l == 4) != 0 {
		goto B
	}
	g = C
C:
	ce = m.G1
	if ce == 0 {
		goto D
	}
	L = an
	X = H
	E = D
E:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(l == 5) != 0 {
		goto F
	}
	I = X
G:
	ck = m.G1
	if ck == 0 {
		goto H
	}
	ah = c
	ay = f
	az = p
	aA = q
	ai = E
I:
	cG = m.G1
	if cG == 0 {
		goto J
	}
	aj = ah
K:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(l == 6) != 0 {
		goto L
	}
	aB = aj
M:
	cL = m.G1
	if cL == 0 {
		goto N
	}
	bi = aB
O:
	bj = bi
P:
	cQ = m.G1
	if cQ == 0 {
		goto Q
	}
	aC = bj
R:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(l == 7) != 0 {
		goto S
	}
T:
	aD = I
	aE = ai
e:
	cU = m.G1
	if cU == 0 {
		goto U
	}
V:
	n = aD
b:
	cV = m.G1
	if cV == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 52
	bq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	by = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c5 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+48))
	c6 = *(*int64)(unsafe.Add(a, uint32(e)+4))
	c = br
	K = c6
	N = bs
	aH = bt
	aI = bu
	aJ = bv
	O = bw
	C = by
	G = bx
	aF = c5
	D = bz
	goto g
c:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = y
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = v
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = x
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 52
	m.StepsLeft = b
	return 0
h:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	l = bG
	goto i
j:
	bI = m.G0
	ao = bI - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+24))
	P = bK
	Q = ao + 8
	d = ao
	goto k
l:
	m.StepsLeft = b - 1
	bM = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		r = c
		A = K
		s = P
		t = Q
		u = O
		v = C
		w = G
		B = aF
		x = D
		y = 0
		goto c
	}
	F = bM
	goto m
n:
	if F != 0 {
		n = F
		goto b
	}
	bk = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if bk < 16 {
		n = F
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	R = bQ
	ak = bk - 16
	goto o
p:
	m.StepsLeft = b - 1
	bS = m.T0[R].(func(*base.Module, int32, int32, int32, int64) int32)(m, c, d, 4, ak)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bT = m.G1
	if bT == aL {
		r = c
		A = K
		s = F
		t = R
		u = O
		v = C
		w = G
		B = ak
		x = D
		y = aL
		goto c
	}
	S = bS
	goto q
r:
	if S != 0 {
		n = S
		goto b
	}
	ap = 0
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aq = aM | (bV<<24 | bW<<16 | bX<<8)
	aG = base.I64_extend_i32_u(aq)
	if uint64(K) <= uint64(aG) {
		n = ap
		goto b
	}
	if aq == 0 {
		n = ap
		goto b
	}
	bl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if bl-16 < aG {
		n = ap
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	al = bl - 12
	T = bZ
	f = aq
	p = aM
	z = aG
	goto s
t:
	m.StepsLeft = b - 1
	b1 = m.T0[T].(func(*base.Module, int32, int32, int32, int64) int32)(m, c, d, 4, al)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		r = c
		A = al
		s = T
		t = f
		u = p
		v = C
		w = G
		B = z
		x = D
		y = 2
		goto c
	}
	U = b1
	goto u
v:
	if U != 0 {
		n = U
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	am = c7 - 8
	V = b6
	q = b4
	goto w
x:
	m.StepsLeft = b - 1
	b8 = m.T0[V].(func(*base.Module, int32, int32, int32, int64) int32)(m, c, d, 8, am)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		r = c
		A = am
		s = V
		t = f
		u = p
		v = C
		w = q
		B = z
		x = D
		y = 3
		goto c
	}
	W = b8
	goto y
z:
	if W != 0 {
		n = W
		goto b
	}
	aN = f + 6
	an = base.I64_extend_i32_u(aN)
	H = aN
	goto A
B:
	m.StepsLeft = b - 1
	cc = Fn2174(m, an)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		r = c
		A = an
		s = H
		t = f
		u = p
		v = C
		w = q
		B = z
		x = D
		y = 4
		goto c
	}
	g = cc
	goto C
D:
	if g == 0 {
		goto X
	}
	if H != 0 {
		goto Y
	}
Z:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	L = c9 - z - 16
	X = cg
	E = g + 4
	goto E
X:
	aO = 0
	c8 = *(*int64)(unsafe.Add(a, uint32(d)))
	if c8 == -2926318169871755815 {
		goto aa
	}
	aP = aO
ab:
	aD = aP
	aE = aO
	goto e
aa:
	aP = 7
	goto ab
Y:
	base.MemoryFill(m, g, int32(0), H)
	goto Z
F:
	m.StepsLeft = b - 1
	ci = m.T0[X].(func(*base.Module, int32, int32, int32, int64) int32)(m, c, E, f, L)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		r = c
		A = L
		s = X
		t = f
		u = p
		v = g
		w = q
		B = z
		x = E
		y = 5
		goto c
	}
	I = ci
	goto G
H:
	if I != 0 {
		ae = f
		af = p
		ag = q
		goto d
	}
	aQ = 16711935
	Y = base.I32_rotr(q, int32(24))&aQ | base.I32_rotr(q&aQ, int32(8))
	aR = 3
	Z = p & aR
	aS = 0
	if uint32(f-1) < uint32(aR) {
		goto ac
	}
	aT = Y
	ar = aS
	aU = Y
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = ar + g
	aV = 4
	aW = int32(*(*int8)(unsafe.Add(a, uint32(aa+aV))))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(aa+5))))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(aa+6))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(aa+7))))
	at = aT - (aW + aX + aY + as)
	ab = 255
	au = aU - (aW&ab + aX&ab + aY&ab + as&ab)
	av = ar + aV
	if f-Z != av {
		aT = at
		ar = av
		aU = au
		goto ad
	}
	if Z == 0 {
		ba = at
		J = au
		ac = as
		ad = Z
		goto ae
	}
	aZ = at
	a0 = av
	a1 = au
af:
	a2 = aZ
	a3 = a1
	aw = a0 + g + 4
	a4 = Z
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	a6 = a2 - a5
	a7 = a3 - a5&255
	a8 = 1
	a9 = aw + a8
	ax = a4 - a8
	if ax != 0 {
		a2 = a6
		a3 = a7
		aw = a9
		a4 = ax
		goto ag
	}
	ba = a6
	J = a7
	ac = a9
	ad = ax
ae:
	j = 0
	m.StepsLeft = b - 1
	cl = Fn12576(m, E)
	a = m.M
	b = m.StepsLeft
	bb = cl & 1073741823
	if uint32(bb) < 12 {
		h = j
		goto a
	}
	k = E + bb
	bc = k - 12
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bc+2))))
	if cm^27949|(cn^106) != 0 {
		h = j
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(k-3))))
	if co != 57 {
		h = j
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(k-9))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[15]))))
	if cq&8 == 0 {
		h = j
		goto a
	}
	bd = 8
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(k-bd))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[15]))))
	if cs&bd == 0 {
		h = j
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(k-7))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[15]))))
	if cu&8 == 0 {
		h = j
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(k-6))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[15]))))
	if cw&8 == 0 {
		h = j
		goto a
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(k-5))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[15]))))
	if cy&8 == 0 {
		h = j
		goto a
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(k-4))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[15]))))
	if cA&8 == 0 {
		h = j
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k-2))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[15]))))
	if cC&8 == 0 {
		h = j
		goto a
	}
	be = 1
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(k-be))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[15]))))
	h = int32(uint32(cE)>>3) & be
a:
	if h == 0 {
		ae = J
		af = ac
		ag = ad
		goto d
	}
	bf = 0
	if base.B2i32(ba != bf)&base.B2i32(J != bf) != 0 {
		ae = J
		af = ac
		ag = ad
		goto d
	}
	da = *(*int64)(unsafe.Add(a, uint32(d)))
	if da != -2926318169871755815 {
		ae = J
		af = ac
		ag = ad
		goto d
	}
	aD = 0
	aE = E
	goto e
d:
	bg = 0
	cF = *(*int32)(unsafe.Add(a, _consts[16]))
	ah = base.B2i32(cF == bg)
	ay = ae
	az = af
	aA = ag
	ai = bg
	goto I
ac:
	aZ = Y
	a0 = aS
	a1 = Y
	goto af
J:
	if ah != 0 {
		bj = ah
		goto P
	}
	cH = *(*int32)(unsafe.Add(a, _consts[17]))
	aj = cH
	goto K
L:
	m.StepsLeft = b - 1
	cJ = m.T0[aj].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		r = aj
		A = L
		s = I
		t = ay
		u = az
		v = g
		w = aA
		B = z
		x = ai
		y = 6
		goto c
	}
	aB = cJ
	goto M
N:
	cM = 20090600
	cN = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = cN - aB
	cO = 20090636
	cP = *(*int32)(unsafe.Add(a, _consts[19]))
	bh = cP - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = bh
	bi = bh
	goto O
Q:
	cR = *(*int32)(unsafe.Add(a, _consts[20]))
	aC = cR
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		r = aC
		A = L
		s = I
		t = ay
		u = az
		v = g
		w = aA
		B = z
		x = ai
		y = 7
		goto c
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(N))) = aE
	goto V
W:
	m.G0 = d + 16
	m.StepsLeft = b
	return n
}
func Fn3129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, cb, cc, cd, ce, cf, c, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, y, o, z int32
	var A, J, K, i, ar, L, a6, as, a7, at, au, av, a8, aw, ax, ay int32
	var az, aA, aB, cC, cD, cE, cF, cG, cH, cI, N, cJ, cK, cL, b, O int32
	var cM, aC, a9, ba, bb, bc, p, B, bd, g, be, j, C, q, D, P int32
	var Q, R, cN, bf, S, r, cO, cP, aD, cQ, cR, bg, cS, aE, cT, T int32
	var s, E, cU, bh, cV, bi, bj, cW, cX, aF, cY, U, cZ, bk, t, bl int32
	var bm, bn, V, W, X, c0, bo, c1, bp, bq, br, bs, c2, bt, c3, F int32
	var Y, G, u, v, w, H, c4, bu, c5, aG, c6, c7, c8, c9, da, k int32
	var db, dc, dd, de, df, dg, dh, h, Z, aa, ab, ac, aH, bv, di, dj int32
	var dk, dl, dm, dn, do, bw, dp, dq, bx, dr, ad, by, bz, ds, bA, dt int32
	var du, aI, dv, ae, dw, dx, l, aJ, aK, dy, dz, dA, dB, bB, dC, dD int32
	var dE, dF, dG, dH, dI, n, dJ, dK, dL, bC, bD, dM, aL, dN, af, dO int32
	var bE, x, bF, bG, bH, aM, dP, ag, dQ, bI, bJ, bK, bL, ah, ai, aj int32
	var ak, al, am, an, dR, bM, bN, aN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var aO, bW, bX, bY, bZ, b0, b1, dS, dT, ao, dU, dV, dW, dX, b2, dY int32
	var ap, aP, aq, b3, b4, dZ, d0, d1, b5, d2, b6, d3, d4, I, d5, d6 int32
	var d7, d8, d9, ea, b7, eb, b8, ec, b9, aQ, aR, ca, ed, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, ee, ef, eg, eh, ei int32
	var ej, d, ek, el, em int32
	f = 0
	cb = m.G1
	if cb == 2 {
		goto h
	}
	y = l0
	o = l1
	z = l2
	A = l3
	J = l4
	K = l5
	i = l6
	ar = l7
	L = l8
	a6 = f
	as = f
	a7 = f
	at = f
	au = f
	av = f
	a8 = f
	aw = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
i:
	cC = m.G1
	if cC == 2 {
		goto j
	}
	N = f
k:
	cJ = m.G1
	if cJ == 0 {
		goto l
	}
	b = a6
	O = a7
m:
	cM = m.G1
	if cM == 0 {
		goto n
	}
	ba = as
	bb = au
	bc = a8
	p = aA
	B = aB
o:
	bd = ba
	g = O
	be = at
	j = bb
	C = av
	q = bc
	D = aw
	P = ax
	Q = ay
	R = az
p:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cN = m.G1
	if cN == 0 {
		goto q
	}
	S = bd
	r = be
r:
	cO = m.G1
	if cO == 0 {
		goto s
	}
	aD = S
t:
	cQ = m.G1
	if cQ == 0 {
		goto u
	}
	T = aD
	s = C
	E = D
v:
	cU = m.G1
	if E != 0 {
		goto w
	}
	bh = 1
x:
	if bh != 0 {
		goto y
	}
	U = T
z:
	cZ = m.G1
	if cZ == 0 {
		goto A
	}
	bm = U
	bn = E
B:
	V = bm
	W = s
	X = bn
a:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	F = V
	Y = r
	G = W
	u = X
	v = P
	w = Q
	H = R
D:
	c4 = m.G1
	if H != 0 {
		goto E
	}
	bu = 1
F:
	if bu != 0 {
		goto G
	}
	af = Y
H:
	dO = m.G1
	if dO == 0 {
		goto I
	}
	bF = af
	bG = H
J:
	bH = bF
	aM = bG
K:
	dP = m.G1
	if dP == 0 {
		goto L
	}
	bK = bH
	bL = G
M:
	ah = F
	ai = bK
	aj = bL
	ak = u
	al = v
	am = w
	an = aM
d:
	dR = m.G1
	if dR == 0 {
		goto N
	}
	bO = g
	bP = j
	bQ = q
O:
	bR = ah
	bS = bO
	bT = ai
	bU = bP
	bV = aj
	aO = bQ
	bW = ak
	bX = al
	bY = am
	bZ = an
	b0 = p
	b1 = B
P:
	dS = m.G1
	if dS == 0 {
		goto Q
	}
	ao = A
R:
	dU = m.G1
	dV = m.G1
	if dV != 0 {
		goto S
	}
	if ao != 0 {
		goto b
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(y)+18)))
	dX = *(*int32)(unsafe.Add(a, uint32(K+aO<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ap = b2
	aP = dW
	aq = dX
	b3 = base.B2i32(b2 < dY)
T:
	if b3 != 0 {
		goto U
	}
	b4 = 1
V:
	if b4 != 0 {
		goto W
	}
	b6 = z
X:
	d3 = m.G1
	if d3 == 0 {
		goto Y
	}
e:
	d5 = m.G1
	if d5 == 0 {
		goto Z
	}
b:
	m.StepsLeft = e
	return
h:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 88
	cf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	co = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = cg
	o = cB
	z = ch
	A = ci
	J = cj
	K = ck
	i = cl
	ar = cm
	L = cn
	a6 = co
	as = cp
	a7 = cq
	at = cr
	au = cs
	av = ct
	a8 = cu
	aw = cv
	ax = cw
	ay = cx
	az = cy
	aA = cz
	aB = cA
	goto i
c:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = a5
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = a4
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 88
	m.StepsLeft = e
	return
j:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	N = cI
	goto k
l:
	cK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b = cL
	O = cK
	goto m
n:
	if O == 0 {
		goto aa
	}
	if L != 0 {
		goto ab
	}
	aC = 0
ac:
	a9 = aC | i&2
	ba = a9
	bb = K
	bc = 0
	p = aC
	B = a9 | 1
	goto o
aa:
	bR = as
	bS = O
	bT = at
	bU = au
	bV = av
	aO = 0
	bW = aw
	bX = ax
	bY = ay
	bZ = az
	b0 = aA
	b1 = aB
	goto P
ab:
	aC = 16
	goto ac
q:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	S = base.B2i32(bf == 0)
	r = bf
	goto r
s:
	if S != 0 {
		ah = S
		ai = r
		aj = C
		ak = D
		al = P
		am = Q
		an = R
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aD = cP
	goto t
u:
	if aD == 0 {
		goto ad
	}
ae:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	T = aE
	s = aE + 2
	E = base.B2i32(aE < cT)
	goto v
ad:
	cR = base.B2i32(i == 0)
	if i == 0 {
		V = cR
		W = C
		X = D
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	cS = base.B2i32(bg&8 == 0)
	if bg&8 == 0 {
		V = cS
		W = C
		X = D
		goto a
	}
	goto ae
w:
	bh = cU
	goto x
y:
	cV = m.G1
	bi = 0
	if base.B2i32(cV == bi)|base.B2i32(N == bi) != 0 {
		goto af
	}
	aF = T
ag:
	cY = m.G1
	if cY == 0 {
		V = aF
		W = s
		X = E
		goto a
	}
	U = aF
	goto z
af:
	bj = 0
	m.StepsLeft = e - 1
	cW = Fn2405(m, b, 51, r, s, bj)
	a = m.M
	e = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		aS = A
		aT = T
		aU = g
		aV = r
		aW = j
		aX = s
		aY = q
		aZ = E
		a0 = P
		a1 = Q
		a2 = R
		a3 = p
		a4 = B
		a5 = bj
		goto c
	}
	aF = cW
	goto ag
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 1
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = bk + U*20
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(t))) = 51
	bm = t
	bn = bk
	goto B
C:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(g)+55)))
	if bo&3 == 2 {
		goto ah
	}
	bq = p
ai:
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if bo&8 != 0 {
		goto aj
	}
	bs = 52
ak:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(g+bs))))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	F = bq
	Y = bt
	G = A + q
	u = br
	v = br + 1
	w = c2
	H = base.B2i32(bt < c3)
	goto D
ah:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	if c1&128 != 0 {
		goto al
	}
	bp = p
am:
	bq = bp
	goto ai
al:
	bp = B
	goto am
aj:
	bs = 50
	goto ak
E:
	bu = c4
	goto F
G:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(N == 1) != 0 {
		goto an
	}
	aL = Y
ao:
	dN = m.G1
	if dN == 0 {
		bH = aL
		aM = H
		goto K
	}
	af = aL
	goto H
an:
	aG = 0
	c6 = m.G1
	if c6 == 2 {
		goto ap
	}
	h = b
	Z = 140
	aa = G
	ab = u
	ac = v
	aH = w
	bv = aG
aq:
	di = m.G1
	if di == 2 {
		goto ar
	}
	bw = aG
as:
	dp = m.G1
	dq = m.G1
	if dq != 0 {
		goto at
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+108))
	dr = *(*int32)(unsafe.Add(a, uint32(h)+112))
	ad = bx
	by = base.B2i32(bx < dr)
au:
	if by != 0 {
		goto av
	}
	bz = 1
aw:
	if bz != 0 {
		goto ax
	}
	ae = ad
ay:
	dw = m.G1
	if dw == 0 {
		goto az
	}
aA:
	aK = ae
aB:
	dy = m.G1
	if dy == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bD = 1
	dM = m.G1
	if dM == bD {
		aS = A
		aT = F
		aU = g
		aV = Y
		aW = j
		aX = G
		aY = q
		aZ = u
		a0 = v
		a1 = w
		a2 = H
		a3 = p
		a4 = B
		a5 = bD
		goto c
	}
	aL = bC
	goto ao
ap:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 28
	da = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	de = *(*int32)(unsafe.Add(a, uint32(k)+12))
	df = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(k)+24))
	h = db
	Z = dc
	aa = dd
	ab = de
	ac = df
	aH = dg
	bv = dh
	goto aq
aD:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ad
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 28
	bC = 0
	goto f
ar:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bw = do
	goto as
at:
	ad = bv
	by = aG
	goto au
av:
	bz = dp
	goto aw
ax:
	ds = m.G1
	bA = 0
	if base.B2i32(ds == bA)|base.B2i32(bw == bA) != 0 {
		goto aE
	}
	aI = ad
aF:
	dv = m.G1
	if dv == 0 {
		aK = aI
		goto aB
	}
	ae = aI
	goto ay
aE:
	m.StepsLeft = e - 1
	dt = Fn2405(m, h, Z, aa, ab, ac)
	a = m.M
	e = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aD
	}
	aI = dt
	goto aF
az:
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = ae + 1
	dx = *(*int32)(unsafe.Add(a, uint32(h)+104))
	l = dx + ae*20
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aa
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(aJ)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(aJ)
	goto aA
aC:
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+83)))
	if dA == 0 {
		goto aG
	}
aH:
	bC = aK
	goto f
aG:
	dB = *(*int32)(unsafe.Add(a, uint32(h)+104))
	bB = dB + aK*20
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = aH
	dC = 253
	*(*uint8)(unsafe.Add(a, uint32(bB)+1)) = uint8(dC)
	goto aH
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af + 1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = bE + af*20
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(x))) = 64908
	bF = x
	bG = bE
	goto J
L:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dQ = base.B2i32(ag <= 0)
	if ag <= 0 {
		ah = F
		ai = ag
		aj = dQ
		ak = u
		al = v
		am = w
		an = aM
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bJ = bI + ag*20 - 18
	*(*uint16)(unsafe.Add(a, uint32(bJ))) = uint16(F)
	bK = bJ
	bL = bI
	goto M
N:
	bM = j + 4
	bN = q + 1
	aN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aN != 0 {
		bd = ah
		g = aN
		be = ai
		j = bM
		C = aj
		q = bN
		D = ak
		P = al
		Q = am
		R = an
		goto p
	}
	bO = aN
	bP = bM
	bQ = bN
	goto O
Q:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	ao = dT & 128
	goto R
S:
	ap = bS
	aP = bT
	aq = bU
	b3 = ao
	goto T
U:
	b4 = dU
	goto V
W:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(N == 2) != 0 {
		goto aI
	}
	b5 = z
aJ:
	d2 = m.G1
	if d2 == 0 {
		goto e
	}
	b6 = b5
	goto X
aI:
	m.StepsLeft = e - 1
	d0 = Fn2405(m, b, 129, z, aq, J)
	a = m.M
	e = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		aS = ao
		aT = bR
		aU = ap
		aV = aP
		aW = aq
		aX = bV
		aY = aO
		aZ = bW
		a0 = bX
		a1 = bY
		a2 = bZ
		a3 = b0
		a4 = b1
		a5 = 2
		goto c
	}
	b5 = d0
	goto aJ
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = d4 + ap*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(I))) = 129
	goto e
Z:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+18)))
	if d6 != 0 {
		goto g
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+83)))
	if d8 != 0 {
		goto g
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b7 = d9 + ea*20
	*(*int32)(unsafe.Add(a, uint32(b7-4))) = o
	eb = 251
	*(*uint8)(unsafe.Add(a, uint32(b7-19))) = uint8(eb)
g:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b8 <= 0 {
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if i != 0 {
		goto aK
	}
	b9 = 33
aL:
	if aP != 0 {
		goto aM
	}
	aQ = b9
aN:
	if ar != 0 {
		goto aO
	}
	aR = aQ
aP:
	if L != 0 {
		goto aQ
	}
	ca = aR
aR:
	ed = ca & 255
	*(*uint16)(unsafe.Add(a, uint32(ec+b8*20-18))) = uint16(ed)
	goto b
aK:
	b9 = i | 1
	goto aL
aM:
	aQ = 0
	goto aN
aO:
	aR = aQ | 8
	goto aP
aQ:
	ca = aR | 16
	goto aR
}
func Fn3130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, b8, b9, ca, cb, cc, e, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, ae, I, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, cp int32
	var cq, cr, cs, ct, cu, cv, a1, cw, cx, cy, k, J, a2, a3, af, a4 int32
	var a5, a6, K, a7, cz, cA, a8, L, a9, ba, bb, bc, bd, be, bf, N int32
	var cB, cC, u, ag, O, bg, bh, bi, cD, bj, ah, ai, bk, aj, ak, al int32
	var am, cE, bl, bm, bn, bo, bp, bq, c, l, br, bs, an, bt, v, bu int32
	var P, w, x, n, Q, cF, R, cG, S, cH, y, ao, ap, aq, bv, bw int32
	var ar, as, i, cI, cJ, at, T, cK, z, U, V, bx, by, bz, cL, bA int32
	var cM, bB, A, B, au, av, aw, ax, ay, cN, az, aA, aB, aC, aD, C int32
	var aE, aF, o, W, cO, bC, cP, cQ, d, cR, bD, cS, aG, D, cT, bE int32
	var cU, bF, bG, aH, cV, cW, bH, cX, bI, bJ, g, cY, bK, bL, bM, aI int32
	var aJ, cZ, E, bN, c0, bO, c1, aK, c2, bP, bQ, aL, c3, bR, bS, aM int32
	var bT, aN, aO, aP, c4, bU, c5, c6, bV, c7, bW, bX, j, bY, aQ, c8 int32
	var c9, da, db, dc, bZ, dd, b0, de, X, F, G, df, dg, dh, b1, di int32
	var H, dj, b2, b3, b4, b5, b6, p, q, r, s, t, dk, b7, Y, Z int32
	var aa, ab, ac, ad, dl, dm, dn, do, dp, dq, f, dr, ds, dt int32
	h = 0
	b8 = m.G1
	if b8 == 2 {
		goto i
	}
	ae = l0
	I = l1
	aR = l2
	aS = l3
	aT = l4
	aU = l5
	aV = h
	aW = h
	aX = h
	aY = h
	aZ = h
	a0 = h
j:
	cp = m.G1
	if cp == 2 {
		goto k
	}
	a1 = h
l:
	cw = m.G1
	if cw == 0 {
		goto m
	}
	bl = aV
	bm = aW
	bn = aX
	bo = aY
	bp = aZ
	bq = a0
n:
	c = ae
	l = I
	br = aR
	bs = aS
	an = aT
	bt = aU
	v = bl
	bu = bm
	P = bn
	w = bo
	x = bp
	n = bq
	Q = a1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if cF != 0 {
		goto p
	}
	R = base.B2i32(an == 0)
q:
	cG = m.G1
	if cG == 0 {
		goto r
	}
	C = v
	aE = R
	aF = P
	o = w
	W = x
s:
	cO = m.G1
	bC = 0
	if base.B2i32(cO == bC)|base.B2i32(Q == bC) != 0 {
		goto t
	}
	d = aE
u:
	cR = m.G1
	if cR == 0 {
		goto v
	}
	aG = aF
	D = W
w:
	cT = m.G1
	if cT == 0 {
		goto x
	}
	aH = aG
y:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(Q == 1) != 0 {
		goto z
	}
	bI = D
A:
	bJ = aH
	g = bI
B:
	cY = m.G1
	if cY == 0 {
		goto C
	}
	aI = C
	aJ = bJ
D:
	cZ = m.G1
	if cZ|aJ == 0 {
		goto E
	}
	aO = aI
	aP = aJ
F:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(Q == 2) != 0 {
		goto G
	}
	bV = aO
H:
	c7 = m.G1
	if c7 == 0 {
		goto I
	}
	bX = aP
J:
	j = bV
	bY = bX
	aQ = o
K:
	c8 = m.G1
	if c8 == 0 {
		goto L
	}
	X = d
	F = bY
	G = aQ
M:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(Q == 3) != 0 {
		goto N
	}
	b1 = X
O:
	di = m.G1
	if di == 0 {
		goto P
	}
	b4 = j
	b5 = b1
	b6 = F
Q:
	p = b4
	q = b5
	r = b6
	s = G
	t = g
a:
	dk = m.G1
	if dk == 0 {
		goto R
	}
b:
	m.StepsLeft = b
	return
i:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 48
	cc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+44))
	co = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = cd
	I = co
	aR = ce
	aS = cf
	aT = cg
	aU = ch
	aV = ci
	aW = cj
	aX = ck
	aY = cl
	aZ = cm
	a0 = cn
	goto j
c:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = ad
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = n
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 48
	m.StepsLeft = b
	return
k:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	a1 = cv
	goto l
m:
	cx = *(*int32)(unsafe.Add(a, uint32(ae)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+33)))
	if cy&64 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(I)+60))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if a2 == 0 {
		goto S
	}
	a3 = a2
	af = J + 1
	a4 = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = (a3&223 + a4) * -1640531535
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if a6 != 0 {
		a3 = a6
		af = af + 1
		a4 = a5
		goto T
	}
	K = a5
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if a7 != 0 {
		goto V
	}
	L = k + 60
	a9 = k - -64
W:
	ba = 20090996
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	if bb == 0 {
		aj = ba
		ak = L
		al = k
		goto d
	}
	bc = L
	bd = k
	be = a9
	bf = bb
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(be)))
	cB = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if K != cB {
		ah = bc
		ai = bd
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = cC
	ag = J
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if O == bg {
		goto Z
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[21]))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[21]))))
	cD = base.B2i32(bh != bi)
	if bh != bi {
		ah = u
		ai = cD
		goto g
	}
aa:
	bj = 1
	u = u + bj
	ag = ag + bj
	goto Y
S:
	K = 0
	goto U
V:
	cz = *(*int32)(unsafe.Add(a, uint32(k)+56))
	cA = base.I32_rem_u_s(K, cz)
	a8 = a7 + cA<<3
	L = a8
	a9 = a8 + 4
	goto W
d:
	am = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cE = base.B2i32(am == 0)
	if am == 0 {
		goto b
	}
	bl = ak
	bm = cE
	bn = J
	bo = al
	bp = K
	bq = am
	goto n
ab:
	aj = ba
	ak = ah
	al = ai
	goto d
g:
	bk = bf - 1
	if bk != 0 {
		bc = ah
		bd = ai
		be = N
		bf = bk
		goto X
	}
	goto ab
Z:
	if O != 0 {
		goto aa
	}
	aj = N
	ak = u
	al = O
	goto d
p:
	R = bu
	goto q
r:
	if R != 0 {
		az = v
		aA = R
		aB = P
		aC = w
		aD = x
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cH = base.B2i32(S <= 0)
	if S <= 0 {
		p = v
		q = cH
		r = P
		s = w
		t = x
		goto a
	}
	y = int32(*(*int16)(unsafe.Add(a, uint32(l)+34)))
	ao = 0
	ap = v
	aq = w
	bv = x
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < y {
		goto ad
	}
	av = ap
	aw = aq
	ax = bv
ae:
	ay = ao + 1
	cN = base.B2i32(S != ay)
	if S != ay {
		ao = ay
		ap = av
		aq = aw
		bv = ax
		goto ac
	}
	p = av
	q = cN
	r = y
	s = aw
	t = ax
	goto a
e:
	C = az
	aE = aA
	aF = aB
	o = aC
	W = aD
	goto s
ad:
	bw = *(*int32)(unsafe.Add(a, uint32(n+ao<<3)+40))
	ar = ap
	as = aq
	i = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(i<<2+an)))
	if cI < 0 {
		goto ag
	}
ah:
	at = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = at + i*12
	if bw != 0 {
		goto ai
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(T)+10)))
	bB = cM & 1
	if bB != 0 {
		az = T
		aA = bB
		aB = y
		aC = at
		aD = i
		goto e
	}
	A = T
	B = at
f:
	au = i + 1
	if au != y {
		ar = A
		as = B
		i = au
		goto af
	}
	av = A
	aw = B
	ax = au
	goto ae
ag:
	if bt == 0 {
		A = ar
		B = as
		goto f
	}
	cJ = int32(*(*int16)(unsafe.Add(a, uint32(l)+32)))
	if i != cJ {
		A = ar
		B = as
		goto f
	}
	goto ah
ai:
	cK = *(*int32)(unsafe.Add(a, uint32(T)))
	z = cK
	U = bw
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if V == bx {
		goto ak
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[21]))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[21]))))
	cL = base.B2i32(by != bz)
	if by != bz {
		A = z
		B = cL
		goto f
	}
al:
	bA = 1
	z = z + bA
	U = U + bA
	goto aj
ak:
	if V != 0 {
		goto al
	}
	az = z
	aA = U
	aB = y
	aC = V
	aD = i
	goto e
t:
	m.StepsLeft = b - 1
	cP = Fn3367(m, c, l, n, br)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		Y = C
		Z = aE
		aa = aF
		ab = o
		ac = W
		ad = 0
		goto c
	}
	d = cP
	goto u
v:
	bD = base.B2i32(d == 0)
	if d == 0 {
		p = C
		q = d
		r = bD
		s = o
		t = W
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = bD
	D = cS
	goto w
x:
	if D != 0 {
		bJ = aG
		g = D
		goto B
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bE == 0 {
		goto am
	}
	bG = bE
an:
	aH = bG
	goto y
am:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	bF = cU | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(bF)
	bG = bF
	goto an
z:
	m.StepsLeft = b - 1
	cW = Fn2390(m, c)
	a = m.M
	b = m.StepsLeft
	bH = 1
	cX = m.G1
	if cX == bH {
		Y = C
		Z = d
		aa = aH
		ab = o
		ac = D
		ad = bH
		goto c
	}
	bI = cW
	goto A
C:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bK != 0 {
		goto ao
	}
	bL = c
ap:
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+120))
	aI = bM
	aJ = base.B2i32(bM == 0)
	goto D
ao:
	bL = bK
	goto ap
E:
	E = aI
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	c0 = base.B2i32(bN != d)
	if bN != d {
		bT = c0
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	c1 = base.B2i32(bO != 2)
	if bO != 2 {
		bT = c1
		goto h
	}
	aK = c
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	bP = base.B2i32(c2 != d)
	if bP == 0 {
		goto as
	}
	bS = bP
at:
	aM = *(*int32)(unsafe.Add(a, uint32(aK)+164))
	if aM != 0 {
		aK = aM
		goto ar
	}
	j = E
	bY = bS
	aQ = aM
	goto K
au:
	aO = aN
	aP = bT
	goto F
h:
	aN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aN != 0 {
		E = aN
		goto aq
	}
	goto au
as:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bQ != 0 {
		goto av
	}
	aL = c
aw:
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+27)))
	bR = c3 | 2
	*(*uint16)(unsafe.Add(a, uint32(aL)+27)) = uint16(bR)
	bS = bR
	goto at
av:
	aL = bQ
	goto aw
G:
	bU = 2
	m.StepsLeft = b - 1
	c5 = Fn3364(m, c, d, l, bU)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		Y = aO
		Z = d
		aa = aP
		ab = o
		ac = g
		ad = bU
		goto c
	}
	bV = c5
	goto H
I:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bW)+68)) = -1
	bX = bW
	goto J
L:
	c9 = base.B2i32(j == 0)
	if j == 0 {
		p = j
		q = d
		r = c9
		s = aQ
		t = g
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if da != 0 {
		goto ax
	}
	bZ = 1
ay:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b0 = dd + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b0
	de = *(*int32)(unsafe.Add(a, uint32(j)+8))
	X = b0
	F = de
	G = base.B2i32(bZ == 0)
	goto M
ax:
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db)+33)))
	bZ = dc & 32
	goto ay
N:
	m.StepsLeft = b - 1
	dg = Fn2968(m, g, 49, bs, 0, X, F, -4)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		Y = j
		Z = X
		aa = F
		ab = G
		ac = g
		ad = 3
		goto c
	}
	b1 = dg
	goto O
P:
	H = *(*int32)(unsafe.Add(a, uint32(g)+108))
	dj = base.B2i32(H <= 0)
	if H <= 0 {
		p = H
		q = dj
		r = F
		s = G
		t = g
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	b3 = b2 + H*20 - 18
	*(*uint16)(unsafe.Add(a, uint32(b3))) = uint16(G)
	b4 = H
	b5 = b3
	b6 = b2
	goto Q
R:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if b7 != 0 {
		v = p
		bu = q
		P = r
		w = s
		x = t
		n = b7
		goto o
	}
	goto b
	goto b
}
func Fn3294(m *base.Module, l0 int32, l1 int32) {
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
	Fn3335(m, E)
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
	Fn3282(m, b, e)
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
	Fn2165(m, b, e)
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
	bp = *(*int32)(unsafe.Add(a, _consts[16]))
	G = base.B2i32(bp == 0)
	goto P
Q:
	if G != 0 {
		av = G
		Y = o
		goto W
	}
	br = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bw = 20090600
	ar = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = ar - X
	bx = 20090636
	by = *(*int32)(unsafe.Add(a, _consts[19]))
	as = by - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = as
	at = as
	au = ar
	goto V
X:
	bA = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn2165(m, b, f)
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
	bS = *(*int32)(unsafe.Add(a, _consts[16]))
	K = base.B2i32(bS == 0)
	goto ar
as:
	if K != 0 {
		aI = K
		ae = q
		goto ay
	}
	bU = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bZ = 20090600
	b0 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = b0 - ad
	b1 = 20090636
	b2 = *(*int32)(unsafe.Add(a, _consts[19]))
	aG = b2 - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = aG
	aH = aG
	goto ax
az:
	b4 = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn2165(m, b, d)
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
	ck = *(*int32)(unsafe.Add(a, _consts[16]))
	R = base.B2i32(ck == 0)
	goto aP
aQ:
	if R != 0 {
		aN = R
		goto aW
	}
	cm = *(*int32)(unsafe.Add(a, _consts[17]))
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
	cr = 20090600
	cs = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = cs - af
	ct = 20090636
	cu = *(*int32)(unsafe.Add(a, _consts[19]))
	aL = cu - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = aL
	aM = aL
	goto aV
aX:
	cw = *(*int32)(unsafe.Add(a, _consts[20]))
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
func Fn3403(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, co, cp, cq, cr, cs, q, ct, cu, cv, cw, cx, cy, r, aX, ar int32
	var aY, C, D, cz, cA, cB, cC, cD, cE, cF, e, cG, aZ, a0, cH, E int32
	var d, c, cI, as, cJ, cK, cL, a1, cM, a2, a3, at, au, av, cN, a4 int32
	var cO, cP, cQ, cR, cS, a5, cT, cU, aa, ab, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, a6, c3, c4, a7, c5, c6, c7, c8, c9, da, db, dc, a8, dd int32
	var de, df, aw, dg, a9, P, s, dh, ba, di, ac, F, dj, bb, dk, bc int32
	var dl, dm, dn, do, dp, bd, dq, G, dr, ds, dt, du, dv, dw, dx, be int32
	var dy, dz, dA, bf, bg, ax, dB, bh, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, bi, dL, dM, dN, bj, dO, dP, dQ, dR, t, bk, f, dS, bl, dT int32
	var dU, u, ay, Q, dV, dW, dX, bm, dY, bn, bo, az, aA, aB, dZ, d0 int32
	var d1, d2, d3, d4, bp, d5, d6, ad, ae, d7, d8, d9, ea, eb, ec, ed int32
	var ee, bq, ef, eg, br, eh, ei, ej, ek, el, em, en, eo, bs, ep, eq int32
	var er, aC, es, bt, et, eu, bu, R, g, H, v, ev, ew, af, ex, bv int32
	var ey, bw, ez, eA, eB, eC, eD, bx, eE, I, eF, eG, eH, eI, eJ, eK int32
	var eL, by, eM, eN, eO, bz, bA, aD, eP, bB, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, bC, eZ, e0, e1, e2, e3, e4, e5, S, bD, h, bE, bF int32
	var e6, bG, ag, w, x, e7, aE, e8, e9, bH, fa, bI, bJ, aF, aG, aH int32
	var fb, fc, fd, fe, ff, fg, bK, fh, fi, ah, ai, fj, fk, fl, fm, fn int32
	var fo, fp, fq, bL, fr, fs, bM, ft, fu, fv, fw, fx, fy, fz, fA, bN int32
	var fB, fC, fD, aI, fE, bO, T, y, fF, bP, fG, aj, J, fH, bQ, fI int32
	var bR, fJ, fK, fL, fM, fN, bS, fO, K, fP, fQ, fR, fS, fT, fU, fV int32
	var bT, fW, fX, fY, bU, bV, aJ, fZ, bW, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, bX, f9, ga, gb, gc, gd, ge, gf, ak, aK, z, gg, aL, gh int32
	var gi, bY, gj, bZ, b0, aM, aN, aO, gk, b1, gl, gm, gn, gp, gq, b2 int32
	var gr, gs, al, am, gt, gu, gv, gw, gx, gy, gz, gA, b3, gB, gC, b4 int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, b5, gL, gM, gN, aP, gO, b6, U int32
	var A, gP, b7, gQ, an, L, gR, b8, gS, b9, gT, gU, gV, gW, gX, ca int32
	var gY, N, gZ, g0, g1, g2, g3, g4, g5, cb, g6, g7, g8, cc, cd, aQ int32
	var g9, ce, ha, hb, hc, hd, he, hf, hg, hh, hi, cf, hj, hk, hl, hm int32
	var hn, ho, hp, ao, cg, ch, ci, cj, hq, hr, ck, hs, ap, cl, cm, ht int32
	var hu, hv, hw, hx, i, j, k, l, n, o, hy, hz, hA, hB, hC, hD int32
	var B, hE, hF, hG int32
	var hH, O, V, hI, aR, aS, W, hJ, aT, aq, X, hK, aU, aV, Y, hL int64
	var aW, cn, p int64
	Z = 0
	co = m.G1
	if co == 2 {
		goto n
	}
	r = l0
	aX = l1
	ar = l2
	aY = Z
	C = Z
	O = 0
	D = Z
o:
	cz = m.G1
	if cz == 2 {
		goto p
	}
	e = Z
q:
	cG = m.G1
	if cG == 0 {
		goto r
	}
	E = aX
	d = ar
	c = aY
s:
	cI = m.G1
	if cI == 0 {
		goto t
	}
	as = E
u:
	cJ = m.G1
	if cJ == 0 {
		goto v
	}
	au = as
	av = d
w:
	cN = m.G1
	a4 = 0
	if base.B2i32(cN == a4)|base.B2i32(e == a4) != 0 {
		goto x
	}
	a9 = au
y:
	P = av
	s = a9
b:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	ac = r
	F = P
	V = O
A:
	dj = m.G1
	if ac != 0 {
		goto B
	}
	bb = 1
C:
	if bb != 0 {
		goto D
	}
E:
	dQ = m.G1
	if dQ == 0 {
		goto F
	}
	t = ac
	bk = s
	f = F
	aS = V
G:
	dS = m.G1
	if dS == 0 {
		goto H
	}
	u = bk
	ay = C
	Q = D
I:
	dV = m.G1
	if dV == 0 {
		goto J
	}
	aA = f
	aB = ay
K:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(e == 2) != 0 {
		goto L
	}
	bt = aB
M:
	et = m.G1
	if et == 0 {
		goto N
	}
	bu = u
O:
	R = t
	g = bu
	H = aA
	v = bt
c:
	ev = m.G1
	if ev == 0 {
		goto P
	}
	af = R
	W = aS
Q:
	ex = m.G1
	if af != 0 {
		goto R
	}
	bv = 1
S:
	if bv != 0 {
		goto T
	}
U:
	e4 = m.G1
	if e4 == 0 {
		goto V
	}
	S = af
	bD = g
	h = H
	bE = v
	aq = W
	bF = Q
W:
	e6 = m.G1
	if e6 == 0 {
		goto X
	}
	ag = bD
	w = bE
	x = bF
Y:
	e7 = m.G1
	if e7 == 0 {
		goto Z
	}
	aE = ag
aa:
	e8 = m.G1
	if e8 == 0 {
		goto ab
	}
	aG = aE
	aH = h
ac:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
	bO = aG
ae:
	T = aH
	y = bO
d:
	fF = m.G1
	if fF == 0 {
		goto af
	}
	aj = S
	J = T
	X = aq
ag:
	fH = m.G1
	if aj != 0 {
		goto ah
	}
	bQ = 1
ai:
	if bQ != 0 {
		goto aj
	}
ak:
	ge = m.G1
	if ge == 0 {
		goto al
	}
	ak = aj
	aK = y
	z = J
	aV = X
am:
	gg = m.G1
	if gg != 0 {
		goto an
	}
	aL = base.B2i32(aK == 0)
ao:
	gh = m.G1
	if gh == 0 {
		goto ap
	}
	aN = aL
	aO = z
aq:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 6) != 0 {
		goto ar
	}
	b6 = aN
as:
	U = aO
	A = b6
e:
	gP = m.G1
	if gP == 0 {
		goto at
	}
	an = ak
	L = U
	Y = aV
au:
	gR = m.G1
	if an != 0 {
		goto av
	}
	b8 = 1
aw:
	if b8 != 0 {
		goto ax
	}
ay:
	ho = m.G1
	if ho == 0 {
		goto az
	}
	ao = an
	cg = A
	ch = L
	ci = w
	cn = Y
	cj = x
aA:
	hq = m.G1
	hr = m.G1
	if hr != 0 {
		goto aB
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ao)))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+17)))
	ap = ck
	cl = base.B2i32(hs&144 == 0)
aC:
	if cl != 0 {
		goto aD
	}
	cm = 1
aE:
	if cm != 0 {
		goto aF
	}
aG:
	hw = m.G1
	if hw == 0 {
		goto aH
	}
aI:
	m.StepsLeft = b
	return
n:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 32
	cs = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(q)))
	cu = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(q)+12))
	hH = *(*int64)(unsafe.Add(a, uint32(q)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(q)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(q)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = ct
	aX = cy
	ar = cu
	aY = cv
	C = cw
	O = hH
	D = cx
	goto o
a:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = o
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 32
	m.StepsLeft = b
	return
p:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	e = cF
	goto q
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+16)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(a0&63)+uint32(_consts[22]))))
	E = cH - 1
	d = a0
	c = aZ
	goto s
t:
	switch E {
	case 0, 1:
		t = r
		bk = E
		f = d
		aS = O
		goto G
	case 2:
		S = r
		bD = E
		h = d
		bE = C
		aq = O
		bF = D
		goto W
	case 3:
	default:
		ao = r
		cg = E
		ch = d
		ci = C
		cn = O
		cj = D
		goto aA
	}
	as = base.B2i32(d&2 == 0)
	goto u
v:
	if as != 0 {
		goto aJ
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if cK == 1 {
		cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
		P = d
		s = cL
		goto b
	}
aJ:
	if d&16 != 0 {
		goto aK
	}
	a3 = 0
	at = d & 1
	if at != 0 {
		P = at
		s = a3
		goto b
	}
	au = a3
	av = at
	goto w
aK:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cM = base.B2i32(d&1024 == 0)
	if d&1024 == 0 {
		P = cM
		s = a1
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	P = a2
	s = a2 + a1
	goto b
x:
	cO = m.G1
	if cO == 2 {
		goto aL
	}
	aa = c
	ab = 1
aM:
	cV = m.G1
	cW = m.G1
	if cW == 2 {
		goto aN
	}
	a6 = 0
aO:
	if base.B2i32(cV == 0)|base.B2i32(a6 == 0) != 0 {
		goto aP
	}
	a7 = ab
aQ:
	c5 = m.G1
	if c5 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dg = m.G1
	if dg == 1 {
		i = r
		j = au
		k = av
		l = C
		p = O
		n = D
		o = 0
		goto a
	}
	a9 = aw
	goto y
aL:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(a5)))
	cU = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	aa = cT
	ab = cU
	goto aM
aS:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = aa
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = ab
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	aw = 0
	goto f
aN:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a6 = c2
	goto aO
aP:
	m.StepsLeft = b - 1
	c3 = Fn2183(m, aa, ab)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto aS
	}
	a7 = c3
	goto aQ
aR:
	if a7 != 0 {
		c6 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
		aw = c6
		goto f
	}
	aw = 0
	goto f
z:
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+17)))
	ac = base.B2i32(di&144 == 0)
	F = ba
	V = base.I64_extend_i32_s(s)
	goto A
B:
	bb = dj
	goto C
D:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 1) != 0 {
		goto aT
	}
aU:
	dP = m.G1
	if dP == 0 {
		goto aV
	}
	goto E
aT:
	bc = 0
	dl = m.G1
	if dl == 2 {
		goto aW
	}
	G = F
	aR = V
aX:
	dr = m.G1
	if dr == 2 {
		goto aY
	}
	be = bc
aZ:
	dy = m.G1
	dz = m.G1
	if dz != 0 {
		goto a0
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(G)+17)))
	bf = base.B2i32(dA&144 == 0)
a1:
	if bf != 0 {
		goto a2
	}
	bg = 1
a3:
	ax = 0
	dB = m.G1
	if base.B2i32(dB == ax)|base.B2i32(be == ax) != 0 {
		goto a4
	}
	bh = ax
a5:
	if bh != 0 {
		goto a6
	}
a7:
	dD = m.G1
	if dD == 0 {
		goto a8
	}
j:
	bj = 1
	dO = m.G1
	if dO == bj {
		i = ac
		j = s
		k = F
		l = C
		p = V
		n = D
		o = bj
		goto a
	}
	goto aU
aW:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(bd)))
	hI = *(*int64)(unsafe.Add(a, uint32(bd)+4))
	G = dq
	aR = hI
	goto aX
a9:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = G
	*(*int64)(unsafe.Add(a, uint32(bi)+4)) = aR
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	goto j
aY:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	be = dx
	goto aZ
a0:
	bf = bc
	goto a1
a2:
	bg = dy
	goto a3
a4:
	bh = bg
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn2239(m, G)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto a9
	}
	goto a7
a8:
	dE = 4
	*(*uint16)(unsafe.Add(a, uint32(G)+16)) = uint16(dE)
	*(*int64)(unsafe.Add(a, uint32(G))) = aR
	goto j
aV:
	m.StepsLeft = b
	return
F:
	dR = 4
	*(*uint16)(unsafe.Add(a, uint32(F)+16)) = uint16(dR)
	*(*int64)(unsafe.Add(a, uint32(F))) = V
	m.StepsLeft = b
	return
H:
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	dT = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+80)))
	u = bl
	ay = base.B2i32(f&2 == 0)
	Q = dU
	goto I
J:
	if ay != 0 {
		goto ba
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if dW == 1 {
		dX = *(*int32)(unsafe.Add(a, uint32(c)+12))
		R = t
		g = u
		H = f
		v = dX
		goto c
	}
ba:
	if f&16 != 0 {
		goto bb
	}
	bo = 0
	az = f & 1
	if az != 0 {
		R = t
		g = u
		H = az
		v = bo
		goto c
	}
	aA = az
	aB = bo
	goto K
bb:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dY = base.B2i32(f&1024 == 0)
	if f&1024 == 0 {
		R = dY
		g = u
		H = f
		v = bm
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	R = bn
	g = u
	H = f
	v = bm + bn
	goto c
L:
	d0 = m.G1
	if d0 == 2 {
		goto bc
	}
	ad = c
	ae = 1
bd:
	d7 = m.G1
	d8 = m.G1
	if d8 == 2 {
		goto be
	}
	bq = 0
bf:
	if base.B2i32(d7 == 0)|base.B2i32(bq == 0) != 0 {
		goto bg
	}
	br = ae
bh:
	eh = m.G1
	if eh == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	es = m.G1
	if es == 1 {
		i = t
		j = u
		k = aA
		l = aB
		p = aS
		n = Q
		o = 2
		goto a
	}
	bt = aC
	goto M
bc:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	ad = d5
	ae = d6
	goto bd
bj:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ad
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = ae
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 8
	aC = 0
	goto g
be:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bq = ee
	goto bf
bg:
	m.StepsLeft = b - 1
	ef = Fn2183(m, ad, ae)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto bj
	}
	br = ef
	goto bh
bi:
	if br != 0 {
		ei = *(*int32)(unsafe.Add(a, uint32(ad)+12))
		aC = ei
		goto g
	}
	aC = 0
	goto g
N:
	eu = *(*int32)(unsafe.Add(a, uint32(t)))
	bu = eu
	goto O
P:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	af = base.B2i32(ew&144 == 0)
	W = base.I64_extend_i32_s(v) << (uint(base.I64_extend_i32_u(base.B2i32(1 < uint32(Q)))) % 64)
	goto Q
R:
	bv = ex
	goto S
T:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 3) != 0 {
		goto bk
	}
bl:
	e3 = m.G1
	if e3 == 0 {
		goto bm
	}
	goto U
bk:
	bw = 0
	ez = m.G1
	if ez == 2 {
		goto bn
	}
	I = g
	aT = W
bo:
	eF = m.G1
	if eF == 2 {
		goto bp
	}
	by = bw
bq:
	eM = m.G1
	eN = m.G1
	if eN != 0 {
		goto br
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	bz = base.B2i32(eO&144 == 0)
bs:
	if bz != 0 {
		goto bt
	}
	bA = 1
bu:
	aD = 0
	eP = m.G1
	if base.B2i32(eP == aD)|base.B2i32(by == aD) != 0 {
		goto bv
	}
	bB = aD
bw:
	if bB != 0 {
		goto bx
	}
by:
	eR = m.G1
	if eR == 0 {
		goto bz
	}
k:
	e2 = m.G1
	if e2 == 1 {
		i = af
		j = g
		k = H
		l = v
		p = W
		n = Q
		o = 3
		goto a
	}
	goto bl
bn:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 12
	eD = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(bx)))
	hJ = *(*int64)(unsafe.Add(a, uint32(bx)+4))
	I = eE
	aT = hJ
	goto bo
bA:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = I
	*(*int64)(unsafe.Add(a, uint32(bC)+4)) = aT
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 12
	goto k
bp:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	by = eL
	goto bq
br:
	bz = bw
	goto bs
bt:
	bA = eM
	goto bu
bv:
	bB = bA
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn2239(m, I)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		goto bA
	}
	goto by
bz:
	eS = 4
	*(*uint16)(unsafe.Add(a, uint32(I)+16)) = uint16(eS)
	*(*int64)(unsafe.Add(a, uint32(I))) = aT
	goto k
bm:
	m.StepsLeft = b
	return
V:
	e5 = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(e5)
	*(*int64)(unsafe.Add(a, uint32(g))) = W
	m.StepsLeft = b
	return
X:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ag = h & 2
	w = bG
	x = base.B2i32(1 < uint32(bG))
	goto Y
Z:
	if x != 0 {
		ak = S
		aK = ag
		z = h
		aV = aq
		goto am
	}
	aE = base.B2i32(ag == 0)
	goto aa
ab:
	if aE != 0 {
		goto bB
	}
	if w == 1 {
		e9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
		T = h
		y = e9
		goto d
	}
bB:
	if h&16 != 0 {
		goto bC
	}
	bJ = 0
	aF = h & 1
	if aF != 0 {
		T = aF
		y = bJ
		goto d
	}
	aG = bJ
	aH = aF
	goto ac
bC:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fa = base.B2i32(h&1024 == 0)
	if h&1024 == 0 {
		T = fa
		y = bH
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	T = bI
	y = bI + bH
	goto d
ad:
	fc = m.G1
	if fc == 2 {
		goto bD
	}
	ah = c
	ai = 1
bE:
	fj = m.G1
	fk = m.G1
	if fk == 2 {
		goto bF
	}
	bL = 0
bG:
	if base.B2i32(fj == 0)|base.B2i32(bL == 0) != 0 {
		goto bH
	}
	bM = ai
bI:
	ft = m.G1
	if ft == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fE = m.G1
	if fE == 1 {
		i = S
		j = aG
		k = aH
		l = w
		p = aq
		n = x
		o = 4
		goto a
	}
	bO = aI
	goto ae
bD:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 8
	fg = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(bK)))
	fi = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ah = fh
	ai = fi
	goto bE
bK:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ah
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = ai
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 8
	aI = 0
	goto h
bF:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bL = fq
	goto bG
bH:
	m.StepsLeft = b - 1
	fr = Fn2183(m, ah, ai)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto bK
	}
	bM = fr
	goto bI
bJ:
	if bM != 0 {
		fu = *(*int32)(unsafe.Add(a, uint32(ah)+12))
		aI = fu
		goto h
	}
	aI = 0
	goto h
af:
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+17)))
	aj = base.B2i32(fG&144 == 0)
	J = bP
	X = base.I64_extend_i32_s(y)
	goto ag
ah:
	bQ = fH
	goto ai
aj:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(e == 5) != 0 {
		goto bL
	}
bM:
	gd = m.G1
	if gd == 0 {
		goto bN
	}
	goto ak
bL:
	bR = 0
	fJ = m.G1
	if fJ == 2 {
		goto bO
	}
	K = J
	aU = X
bP:
	fP = m.G1
	if fP == 2 {
		goto bQ
	}
	bT = bR
bR:
	fW = m.G1
	fX = m.G1
	if fX != 0 {
		goto bS
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	bU = base.B2i32(fY&144 == 0)
bT:
	if bU != 0 {
		goto bU
	}
	bV = 1
bV:
	aJ = 0
	fZ = m.G1
	if base.B2i32(fZ == aJ)|base.B2i32(bT == aJ) != 0 {
		goto bW
	}
	bW = aJ
bX:
	if bW != 0 {
		goto bY
	}
bZ:
	f1 = m.G1
	if f1 == 0 {
		goto b0
	}
l:
	gc = m.G1
	if gc == 1 {
		i = aj
		j = y
		k = J
		l = w
		p = X
		n = x
		o = 5
		goto a
	}
	goto bM
bO:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 12
	fN = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(bS)))
	hK = *(*int64)(unsafe.Add(a, uint32(bS)+4))
	K = fO
	aU = hK
	goto bP
b1:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = K
	*(*int64)(unsafe.Add(a, uint32(bX)+4)) = aU
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 12
	goto l
bQ:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	bT = fV
	goto bR
bS:
	bU = bR
	goto bT
bU:
	bV = fW
	goto bV
bW:
	bW = bV
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn2239(m, K)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto b1
	}
	goto bZ
b0:
	f2 = 4
	*(*uint16)(unsafe.Add(a, uint32(K)+16)) = uint16(f2)
	*(*int64)(unsafe.Add(a, uint32(K))) = aU
	goto l
bN:
	m.StepsLeft = b
	return
al:
	gf = 4
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(gf)
	*(*int64)(unsafe.Add(a, uint32(J))) = X
	m.StepsLeft = b
	return
an:
	aL = aK
	goto ao
ap:
	if aL == 0 {
		goto b2
	}
	if z&16 != 0 {
		goto b3
	}
	b0 = 0
	aM = z & 1
	if aM != 0 {
		U = aM
		A = b0
		goto e
	}
	aN = b0
	aO = aM
	goto aq
b2:
	gi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = z
	A = gi
	goto e
b3:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gj = base.B2i32(z&1024 == 0)
	if z&1024 == 0 {
		U = gj
		A = bY
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	U = bZ
	A = bZ + bY
	goto e
ar:
	b1 = 2
	gl = m.G1
	if gl == b1 {
		goto b4
	}
	al = c
	am = b1
b5:
	gt = m.G1
	gu = m.G1
	if gu == 2 {
		goto b6
	}
	b3 = 0
b7:
	if base.B2i32(gt == 0)|base.B2i32(b3 == 0) != 0 {
		goto b8
	}
	b4 = am
b9:
	gD = m.G1
	if gD == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gO = m.G1
	if gO == 1 {
		i = ak
		j = aN
		k = aO
		l = w
		p = aV
		n = x
		o = 6
		goto a
	}
	b6 = aP
	goto as
b4:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 8
	gq = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(b2)))
	gs = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	al = gr
	am = gs
	goto b5
cb:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = 0
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = al
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = am
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 8
	aP = 0
	goto i
b6:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	b3 = gA
	goto b7
b8:
	m.StepsLeft = b - 1
	gB = Fn2183(m, al, am)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		goto cb
	}
	b4 = gB
	goto b9
ca:
	if b4 != 0 {
		gE = *(*int32)(unsafe.Add(a, uint32(al)+12))
		aP = gE
		goto i
	}
	aP = 0
	goto i
at:
	b7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+17)))
	an = base.B2i32(gQ&144 == 0)
	L = b7
	Y = base.I64_extend_i32_s(A)
	goto au
av:
	b8 = gR
	goto aw
ax:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(e == 7) != 0 {
		goto cc
	}
cd:
	hn = m.G1
	if hn == 0 {
		goto ce
	}
	goto ay
cc:
	b9 = 0
	gT = m.G1
	if gT == 2 {
		goto cf
	}
	N = L
	aW = Y
cg:
	gZ = m.G1
	if gZ == 2 {
		goto ch
	}
	cb = b9
ci:
	g6 = m.G1
	g7 = m.G1
	if g7 != 0 {
		goto cj
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+17)))
	cc = base.B2i32(g8&144 == 0)
ck:
	if cc != 0 {
		goto cl
	}
	cd = 1
cm:
	aQ = 0
	g9 = m.G1
	if base.B2i32(g9 == aQ)|base.B2i32(cb == aQ) != 0 {
		goto cn
	}
	ce = aQ
co:
	if ce != 0 {
		goto cp
	}
cq:
	hb = m.G1
	if hb == 0 {
		goto cr
	}
m:
	hm = m.G1
	if hm == 1 {
		i = an
		j = A
		k = L
		l = w
		p = Y
		n = x
		o = 7
		goto a
	}
	goto cd
cf:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 12
	gX = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(ca)))
	hL = *(*int64)(unsafe.Add(a, uint32(ca)+4))
	N = gY
	aW = hL
	goto cg
cs:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = N
	*(*int64)(unsafe.Add(a, uint32(cf)+4)) = aW
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 12
	goto m
ch:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	cb = g5
	goto ci
cj:
	cc = b9
	goto ck
cl:
	cd = g6
	goto cm
cn:
	ce = cd
	goto co
cp:
	m.StepsLeft = b - 1
	Fn2239(m, N)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		goto cs
	}
	goto cq
cr:
	hc = 4
	*(*uint16)(unsafe.Add(a, uint32(N)+16)) = uint16(hc)
	*(*int64)(unsafe.Add(a, uint32(N))) = aW
	goto m
ce:
	m.StepsLeft = b
	return
az:
	hp = 4
	*(*uint16)(unsafe.Add(a, uint32(L)+16)) = uint16(hp)
	*(*int64)(unsafe.Add(a, uint32(L))) = Y
	m.StepsLeft = b
	return
aB:
	ap = ch
	cl = ao
	goto aC
aD:
	cm = hq
	goto aE
aF:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(e == 8) != 0 {
		goto ct
	}
cu:
	hv = m.G1
	if hv == 0 {
		goto cv
	}
	goto aG
ct:
	m.StepsLeft = b - 1
	Fn2239(m, ap)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		i = ao
		j = cg
		k = ap
		l = ci
		p = cn
		n = cj
		o = 8
		goto a
	}
	goto cu
cv:
	m.StepsLeft = b
	return
aH:
	hx = 1
	*(*uint16)(unsafe.Add(a, uint32(ap)+16)) = uint16(hx)
	goto aI
}
func Fn3469(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bQ, bR, bS, bT, bU, e, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var f, aZ, u, a0, a1, aj, O, a2, P, b4, b5, b6, b7, b8, b9, ca int32
	var k, cb, cc, ak, al, a3, i, c, Q, v, cd, R, S, ce, a4, a5 int32
	var cf, am, an, ao, ap, cg, a6, a7, ch, ci, a8, T, w, d, cj, a9 int32
	var aq, j, ck, ba, bb, U, V, cl, bc, bd, cm, be, bf, ar, as, cn int32
	var at, co, cp, bg, bh, bi, l, cq, bj, n, W, cr, cs, ct, bk, bl int32
	var bm, bn, au, av, aw, ax, o, cu, bo, x, ay, az, X, bp, Y, y int32
	var Z, bq, aA, z, br, A, bs, aB, aa, aC, bt, bu, ab, cv, bv, bw int32
	var aD, aE, aF, ac, aG, ad, aH, ae, bx, aI, af, ag, aJ, ah, B, p int32
	var q, C, cw, cx, cy, aK, cz, aL, aM, cA, aN, by, cB, aO, ai, cC int32
	var bz, cD, cE, cF, cG, cH, bA, cI, r, cJ, cK, cL, cM, cN, cO, cP int32
	var bB, cQ, cR, cS, bC, bD, aP, cT, bE, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, bF, c3, c4, c5, c6, c7, D, aQ, aR, aS, aT, aU, c8, c9 int32
	var bG, da, s, bH, bI, db, bJ, dc, dd, de, df, dg, bK, dh, t, di int32
	var dj, dk, dl, dm, dn, do, bL, dp, dq, dr, bM, bN, aV, ds, bO, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, bP, dC, dD, dE, dF, dG, dH, dI int32
	var aW, dJ, dK, dL, E, F, G, H, I, J, K, L, N, dM, dN, dO int32
	var dP, dQ, dR, g, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, aX, d2, aY int64
	h = 0
	bQ = m.G1
	if bQ == 2 {
		goto n
	}
	f = l0
	aZ = l1
	u = l2
	a0 = h
	a1 = h
	aj = h
	O = h
	a2 = h
	P = h
o:
	b4 = m.G1
	if b4 == 2 {
		goto p
	}
	k = h
q:
	cb = m.G1
	if cb == 0 {
		goto r
	}
	i = aZ
	c = a0
	Q = a1
	v = a2
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	ao = Q
	ap = aj
u:
	cg = m.G1
	a6 = 0
	if base.B2i32(cg == a6)|base.B2i32(k == a6) != 0 {
		goto v
	}
	a8 = v
w:
	T = ao
	w = ap
	d = a8
c:
	cj = m.G1
	if cj == 0 {
		goto x
	}
	aq = i
	j = u
y:
	ck = m.G1
	if ck == 0 {
		goto z
	}
	U = aq
	V = T
A:
	cl = m.G1
	if cl == 0 {
		goto B
	}
	ar = U
	as = V
C:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(k == 1) != 0 {
		goto D
	}
	bg = P
E:
	bh = ar
	bi = as
	l = bg
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	bl = bh
	bm = j
	bn = O
H:
	au = bl
	av = bm
	aw = bi
	ax = w
	o = bn
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = m.G1
	if cu == 0 {
		goto I
	}
	ah = au
	B = av
	p = aw
	q = ax
	C = o
J:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(k == 2) != 0 {
		goto K
	}
	aK = ah
L:
	cz = m.G1
	if cz == 0 {
		goto M
	}
	aM = aK
N:
	cA = m.G1
	if cA == 0 {
		goto O
	}
	aO = f
	ai = B
P:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(k == 3) != 0 {
		goto Q
	}
R:
	c7 = m.G1
	if c7 == 0 {
		goto a
	}
	D = aO
	aQ = aM
	aR = ai
	aS = p
	aT = q
	aU = C
f:
	c8 = m.G1
	c9 = m.G1
	if c9 != 0 {
		goto S
	}
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+17)))
	s = bG
	bH = base.B2i32(da&144 == 0)
T:
	if bH != 0 {
		goto U
	}
	bI = 1
V:
	if bI != 0 {
		goto W
	}
X:
	dH = m.G1
	if dH == 0 {
		goto Y
	}
	aW = s
Z:
	dJ = m.G1
	if dJ == 0 {
		goto aa
	}
a:
	dL = m.G1
	if dL == 0 {
		goto ab
	}
ac:
	m.StepsLeft = b
	return
n:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 36
	bU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bV
	aZ = b3
	u = bW
	a0 = bX
	a1 = bY
	aj = bZ
	O = b0
	a2 = b1
	P = b2
	goto o
b:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = N
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = L
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 36
	m.StepsLeft = b
	return
p:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	k = ca
	goto q
r:
	cc = m.G0
	ak = cc - 16
	m.G0 = ak
	al = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = al
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	i = a3
	c = ak
	Q = base.B2i32(a3 == al)
	v = al
	goto s
t:
	if Q != 0 {
		T = Q
		w = aj
		d = v
		goto c
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	S = 514
	ce = base.B2i32(R&S != S)
	if R&S != S {
		am = ce
		goto g
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	a5 = base.B2i32(a4 != 1)
	if a4 != 1 {
		am = a5
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = R
	w = a5
	d = cf
	goto c
g:
	an = R & 1
	if an != 0 {
		T = an
		w = am
		d = v
		goto c
	}
	ao = an
	ap = am
	goto u
v:
	a7 = 1
	m.StepsLeft = b - 1
	ch = Fn2183(m, i, a7)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == a7 {
		E = f
		F = i
		G = u
		H = ao
		I = ap
		J = O
		K = v
		L = P
		N = 0
		goto b
	}
	a8 = ch
	goto w
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aq = base.B2i32(a9 == 0)
	j = a9
	goto y
z:
	if aq != 0 {
		goto a
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	bb = 514
	U = ba
	V = base.B2i32(ba&bb != bb)
	goto A
B:
	if V != 0 {
		be = V
		goto h
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	bd = base.B2i32(bc != 1)
	if bc != 1 {
		be = bd
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bh = U
	bi = bd
	l = cm
	goto F
h:
	bf = U & 1
	if bf != 0 {
		goto a
	}
	ar = bf
	as = be
	goto C
D:
	at = 1
	m.StepsLeft = b - 1
	co = Fn2183(m, j, at)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == at {
		E = f
		F = ar
		G = j
		H = as
		I = w
		J = O
		K = d
		L = P
		N = at
		goto b
	}
	bg = co
	goto E
G:
	if d == 0 {
		goto a
	}
	if l == 0 {
		goto a
	}
	bj = 0
	n = bj
	W = bj
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = base.B2i32(n == 186)
	if n == 186 {
		bk = cr
		goto i
	}
	cs = base.B2i32(n == 22)
	if n == 22 {
		bk = cs
		goto i
	}
	m.StepsLeft = b - 1
	dV = Fn2378(m, W+d, c+8)
	a = m.M
	b = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = ct
	W = W + base.I32_wrap_i64(dV)
	goto ad
ae:
	bl = bk
	bm = n
	bn = W
	goto H
i:
	goto ae
I:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bo
	x = o + d
	ay = bo
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dW = Fn2378(m, ay+x, c+12)
	a = m.M
	b = m.StepsLeft
	az = ay + base.I32_wrap_i64(dW)
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if X&-2 == 184 {
		ay = az
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	bp = base.B2i32(X != 22)
	if bp == 0 {
		goto ag
	}
	A = X
	bs = az
	aB = bp
ah:
	aa = bs + o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	aC = base.B2i32(A == 120)
	if aC == 0 {
		goto ai
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bu
	ab = bu
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	dY = Fn2378(m, aa+d+ab, c+12)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 4294967293 < uint32(cv-186) {
		ab = base.I32_wrap_i64(dY) + ab
		goto aj
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bv
	bw = ab + aa
	aD = d + bw
	aE = bv
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dZ = Fn2378(m, aE+aD, c+12)
	a = m.M
	b = m.StepsLeft
	aF = aE + base.I32_wrap_i64(dZ)
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ac&-2 == 184 {
		aE = aF
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	if ac != 22 {
		ag = ac
		aJ = aF
		goto j
	}
	aG = aF
	ad = 1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	d0 = Fn2378(m, aG+aD, c+12)
	a = m.M
	b = m.StepsLeft
	aH = aG + base.I32_wrap_i64(d0)
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch ae - 22 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
	if ae != 186 {
		aI = ae
		af = ad
		goto d
	}
	ag = ae
	aJ = aH
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	ah = ag
	B = aJ
	p = aD
	q = c + 4
	C = bw
	goto J
ag:
	Y = az
	y = 1
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dX = Fn2378(m, Y+x, c+12)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch Z - 22 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
	if Z == 186 {
		D = f
		aQ = Z
		aR = Y
		aS = x
		aT = y
		aU = o
		goto f
	}
	aA = Z
	z = y
k:
	br = base.I32_wrap_i64(dX) + Y
	if 0 < z {
		Y = br
		y = z
		goto ao
	}
	A = aA
	bs = br
	aB = z
	goto ah
aq:
	bq = 22
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bq
	aA = bq
	z = y - 1
	goto k
ap:
	aA = 22
	z = y + 1
	goto k
ai:
	bt = base.B2i32(A != 186)
	if A != 186 {
		au = bt
		av = aC
		aw = x
		ax = aB
		o = aa
		goto e
	}
	D = f
	aQ = bt
	aR = aC
	aS = x
	aT = aB
	aU = aa
	goto f
ar:
	ag = aI
	aJ = aH
	goto j
d:
	if 0 < af {
		aG = aH
		ad = af
		goto al
	}
	goto ar
an:
	bx = 22
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	aI = bx
	af = ad - 1
	goto d
am:
	aI = 22
	af = ad + 1
	goto d
K:
	m.StepsLeft = b - 1
	cx = Fn3463(m, f, ah, p, B, l, q)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		E = f
		F = ah
		G = B
		H = p
		I = q
		J = C
		K = d
		L = l
		N = 2
		goto b
	}
	aK = cx
	goto L
M:
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aL != 0 {
		au = aL
		av = B
		aw = p
		ax = q
		o = C
		goto e
	}
	aM = aL
	goto N
O:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+17)))
	cB = base.B2i32(by&144 == 0)
	if by&144 == 0 {
		aW = aN
		goto Z
	}
	aO = cB
	ai = aN
	goto P
Q:
	bz = 0
	cD = m.G1
	if cD == 2 {
		goto as
	}
	r = ai
	aX = 1
at:
	cJ = m.G1
	if cJ == 2 {
		goto au
	}
	bB = bz
av:
	cQ = m.G1
	cR = m.G1
	if cR != 0 {
		goto aw
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	bC = base.B2i32(cS&144 == 0)
ax:
	if bC != 0 {
		goto ay
	}
	bD = 1
az:
	aP = 0
	cT = m.G1
	if base.B2i32(cT == aP)|base.B2i32(bB == aP) != 0 {
		goto aA
	}
	bE = aP
aB:
	if bE != 0 {
		goto aC
	}
aD:
	cV = m.G1
	if cV == 0 {
		goto aE
	}
l:
	c6 = m.G1
	if c6 == 1 {
		E = aO
		F = aM
		G = ai
		H = p
		I = q
		J = C
		K = d
		L = l
		N = 3
		goto b
	}
	goto R
as:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 12
	cH = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(bA)))
	d1 = *(*int64)(unsafe.Add(a, uint32(bA)+4))
	r = cI
	aX = d1
	goto at
aF:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = r
	*(*int64)(unsafe.Add(a, uint32(bF)+4)) = aX
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	goto l
au:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	bB = cP
	goto av
aw:
	bC = bz
	goto ax
ay:
	bD = cQ
	goto az
aA:
	bE = bD
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2239(m, r)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aF
	}
	goto aD
aE:
	cW = 4
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(cW)
	*(*int64)(unsafe.Add(a, uint32(r))) = aX
	goto l
S:
	s = aR
	bH = D
	goto T
U:
	bI = c8
	goto V
W:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(k == 4) != 0 {
		goto aG
	}
aH:
	dG = m.G1
	if dG == 0 {
		goto a
	}
	goto X
aG:
	bJ = 0
	dc = m.G1
	if dc == 2 {
		goto aI
	}
	t = s
	aY = 0
aJ:
	di = m.G1
	if di == 2 {
		goto aK
	}
	bL = bJ
aL:
	dp = m.G1
	dq = m.G1
	if dq != 0 {
		goto aM
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	bM = base.B2i32(dr&144 == 0)
aN:
	if bM != 0 {
		goto aO
	}
	bN = 1
aP:
	aV = 0
	ds = m.G1
	if base.B2i32(ds == aV)|base.B2i32(bL == aV) != 0 {
		goto aQ
	}
	bO = aV
aR:
	if bO != 0 {
		goto aS
	}
aT:
	du = m.G1
	if du == 0 {
		goto aU
	}
m:
	dF = m.G1
	if dF == 1 {
		E = D
		F = aQ
		G = s
		H = aS
		I = aT
		J = aU
		K = d
		L = l
		N = 4
		goto b
	}
	goto aH
aI:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(bK)))
	d2 = *(*int64)(unsafe.Add(a, uint32(bK)+4))
	t = dh
	aY = d2
	goto aJ
aV:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = t
	*(*int64)(unsafe.Add(a, uint32(bP)+4)) = aY
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 12
	goto m
aK:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bL = do
	goto aL
aM:
	bM = bJ
	goto aN
aO:
	bN = dp
	goto aP
aQ:
	bO = bN
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn2239(m, t)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aV
	}
	goto aT
aU:
	dv = 4
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(dv)
	*(*int64)(unsafe.Add(a, uint32(t))) = aY
	goto m
Y:
	dI = 4
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(dI)
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	goto a
aa:
	dK = 4
	*(*uint16)(unsafe.Add(a, uint32(aW)+16)) = uint16(dK)
	*(*int64)(unsafe.Add(a, uint32(aW))) = 1
	goto a
ab:
	m.G0 = c + 16
	goto ac
}
func Fn3704(m *base.Module, l0 int32, l1 int32) {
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
	aq = 0
	Q = q
	R = q
	S = q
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
	a5 = aq
	F = Q
	i = R
	j = S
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
	ar = ca
	aR = bQ
	aS = bR
	aT = aO
f:
	dt = m.G1
	if dt == 0 {
		goto as
	}
at:
	aY = aP
	aZ = an
	a0 = aQ
	a6 = ar
	a1 = aR
	a2 = aS
	a3 = aT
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
	aq = dK
	Q = cl
	R = cm
	S = cn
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
	cz = *(*int32)(unsafe.Add(a, _consts[16]))
	U = base.B2i32(cz == 0)
	goto o
p:
	if U != 0 {
		bh = U
		at = D
		goto v
	}
	cB = *(*int32)(unsafe.Add(a, _consts[17]))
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
		y = aq
		u = Q
		v = R
		w = S
		x = 0
		goto a
	}
	as = cD
	goto s
t:
	cG = 20090600
	bd = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = bd - as
	cH = 20090636
	cI = *(*int32)(unsafe.Add(a, _consts[19]))
	be = cI - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = be
	bf = be
	bg = bd
	goto u
w:
	cK = *(*int32)(unsafe.Add(a, _consts[20]))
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
		y = aq
		u = Q
		v = R
		w = S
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
		a6 = a5
		a1 = F
		a2 = i
		a3 = j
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
	cT = Fn3709(m, g, e)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		r = ay
		s = az
		t = E
		y = e
		u = F
		v = i
		w = j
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
	Fn3637(m, Y, 16982746, h)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		r = Y
		s = d
		t = H
		y = e
		u = z
		v = i
		w = j
		x = 3
		goto a
	}
	goto R
S:
	aC = *(*int32)(unsafe.Add(a, _consts[16]))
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
	ar = b8
	aR = J
	aS = i
	aT = j
	goto f
Y:
	m.StepsLeft = b - 1
	Fn3637(m, ab, 16982932, aa)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		r = aa
		s = d
		t = aD
		y = e
		u = C
		v = ab
		w = aE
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
	bC = *(*int32)(unsafe.Add(a, _consts[16]))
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
	ar = dM
	aR = L
	aS = N
	aT = O
	goto f
ad:
	df = *(*int32)(unsafe.Add(a, _consts[17]))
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
		y = e
		u = aJ
		v = aK
		w = aL
		x = 5
		goto a
	}
	aM = dh
	goto ag
ah:
	dk = 20090600
	bH = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = bH - aM
	dl = 20090636
	dm = *(*int32)(unsafe.Add(a, _consts[19]))
	bI = dm - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = bI
	bJ = bI
	bK = bH
	goto ai
aj:
	do = *(*int32)(unsafe.Add(a, _consts[20]))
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
		y = e
		u = af
		v = ag
		w = ah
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
		a5 = e
		F = ak
		i = al
		j = am
		goto F
	}
	aY = bN
	aZ = d
	a0 = aj
	a6 = e
	a1 = ak
	a2 = al
	a3 = am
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
	Fn3710(m, g, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		r = aY
		s = b7
		t = a0
		y = a6
		u = a1
		v = a2
		w = a3
		x = 7
		goto a
	}
	goto c
ax:
	m.G0 = h + 32
	goto ay
}
func Fn3741(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, bD, bE, bF, bG, bH, f, bI, bJ, bK, bL, bM, bN, bO, bP, A int32
	var b, a1, a2, a3, J, K, e, bQ, bR, bS, bT, bU, bV, bW, i, bX int32
	var a4, a5, a6, a7, bY, bZ, ab, ac, ad, b0, a8, b1, ae, L, b2, a9 int32
	var ba, d, aM, af, j, k, b3, b4, bb, b5, b6, B, N, b7, bc, b8 int32
	var bd, b9, ca, ag, cb, be, aN, cc, cd, bf, ce, C, cf, cg, ch, bg int32
	var aO, ah, ci, cj, ck, bh, bi, bj, aP, aQ, aR, cl, O, cm, bk, bl int32
	var bm, cn, g, ai, aS, l, n, o, co, cp, bn, cq, cr, D, P, cs int32
	var bo, ct, cu, cv, aj, cw, bp, aT, cx, cy, cz, E, cA, cB, cC, bq int32
	var aU, ak, cD, br, bs, al, am, an, ao, ap, aq, cE, ar, as, at, au int32
	var av, aw, cF, Q, R, S, T, U, V, cG, cH, bt, bu, ax, ay, W int32
	var F, G, H, cI, cJ, cK, az, aA, cL, cM, cN, aV, bv, aB, aW, aC int32
	var cO, cP, bw, cQ, cR, X, Y, cS, bx, cT, cU, cV, aX, cW, by, aY int32
	var cX, cY, cZ, aD, c0, c1, bz, bA, bB, c2, c3, c4, c5, c6, c7, bC int32
	var c8, s, t, u, v, w, x, y, c9, da, db, dc, dd, de, h, df int32
	var dg, dh int32
	var di, I, aE, p, aZ, aF, aG, q, a0, aH, aI, Z, aJ, dj, dk, aK int64
	var aL, aa, z int64
	r = 0
	bD = m.G1
	if bD == 2 {
		goto h
	}
	A = l0
	b = l1
	a1 = r
	a2 = r
	a3 = r
	I = 0
	J = r
	K = r
	e = r
i:
	bQ = m.G1
	if bQ == 2 {
		goto j
	}
	i = r
k:
	bX = m.G1
	if bX == 0 {
		goto l
	}
	ab = a1
	ac = a2
	ad = a3
m:
	b0 = m.G1
	if b0 == 0 {
		goto n
	}
	d = ab
	aM = ac
	af = ad
	j = J
	k = K
o:
	b3 = m.G1
	if b3 == 0 {
		goto p
	}
	B = aM
	N = af
	p = I
q:
	b7 = m.G1
	if N != 0 {
		goto r
	}
	bc = 1
s:
	if bc != 0 {
		goto t
	}
	aN = N
u:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	C = aN
w:
	cf = m.G1
	if cf == 0 {
		goto x
	}
	bg = B
y:
	aO = bg
	ah = C
	aZ = p
z:
	ci = m.G1
	if ci == 0 {
		goto A
	}
	bi = d
	bj = aO
	aP = ah
	aF = aZ
	aQ = j
	aR = k
B:
	cl = m.G1
	if cl == 0 {
		goto C
	}
	g = bi
	ai = bj
	aS = aP
	l = aQ
	n = aR
	o = e
D:
	co = m.G1
	if co == 0 {
		goto E
	}
	D = ai
	P = aS
	q = aF
F:
	cs = m.G1
	if P != 0 {
		goto G
	}
	bo = 1
H:
	if bo != 0 {
		goto I
	}
	aT = P
J:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
	E = D
L:
	cA = m.G1
	if cA == 0 {
		goto M
	}
	bq = aT
N:
	aU = E
	ak = bq
	a0 = q
O:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	al = g
	am = aU
	an = ak
	aH = a0
	ao = l
	ap = n
	aq = o
d:
	cE = m.G1
	if cE == 0 {
		goto Q
	}
	ar = al
	as = am
	at = an
	aI = aH
	au = ao
	av = ap
	aw = aq
e:
	cF = m.G1
	if cF == 0 {
		goto R
	}
	Q = ar
	R = as
	S = at
	Z = aI
	T = au
	U = av
	V = aw
b:
	cG = m.G1
	if cG == 0 {
		goto S
	}
	bu = Q
T:
	ax = bu
	ay = R
	W = S
	aJ = Z
	F = T
	G = U
	H = V
c:
	cI = m.G1
	if cI == 0 {
		goto U
	}
	az = ax
	aA = ay
	aK = aJ
V:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(i == 4) != 0 {
		goto W
	}
X:
	cN = m.G1
	if cN == 0 {
		goto Y
	}
	aB = az
	aW = aA
	aC = W
Z:
	cO = m.G1
	if cO == 0 {
		goto aa
	}
	X = aB
	Y = aW
	aa = aK
ab:
	cS = m.G1
	if Y != 0 {
		goto ac
	}
	bx = 1
ad:
	if bx != 0 {
		goto ae
	}
	aY = Y
af:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
	aD = X
ah:
	c0 = m.G1
	if c0 == 0 {
		goto ai
	}
	bz = aY
aj:
	bA = aD
	bB = bz
ak:
	c2 = m.G1
	if c2 == 0 {
		goto al
	}
f:
	c4 = m.G1
	if c4 == 0 {
		goto am
	}
g:
	c5 = m.G1
	if c5 == 0 {
		goto an
	}
ao:
	m.StepsLeft = c
	return
h:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 40
	bH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	di = *(*int64)(unsafe.Add(a, uint32(f)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = bI
	b = bP
	a1 = bJ
	a2 = bK
	a3 = bL
	I = di
	J = bM
	K = bN
	e = bO
	goto i
a:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = y
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = x
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 40
	m.StepsLeft = c
	return
j:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	i = bW
	goto k
l:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	a5 = 8
	a6 = a4 << (uint(a5) % 32)
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bY = a6 | int32(uint32(a4)>>(uint(a5)%32))
	*(*uint16)(unsafe.Add(a, uint32(a7)+2)) = uint16(bY)
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	ab = base.B2i32(bZ == 0)
	ac = a7
	ad = a6
	goto m
n:
	if ab != 0 {
		bi = ab
		bj = ac
		aP = ad
		aF = I
		aQ = J
		aR = K
		goto B
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	b1 = base.B2i32(a8 == 0)
	if a8 == 0 {
		Q = b1
		R = ac
		S = ad
		Z = I
		T = J
		U = K
		V = e
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	b2 = base.B2i32(L <= 0)
	if L <= 0 {
		Q = ae
		R = L
		S = b2
		Z = I
		T = J
		U = K
		V = e
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	ba = L + 9
	d = ae
	aM = L
	af = a9
	j = base.B2i32(uint32(a9) < uint32(ba))
	k = ba
	goto o
p:
	if j == 0 {
		goto ap
	}
	if af != 0 {
		goto aq
	}
	bb = 64
ar:
	aE = base.I64_extend_i32_s(bb)
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aE) < uint64(base.I64_extend_i32_u(k)) {
		aE = aE << 1
		goto as
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[23]))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = b6
	N = b5
	p = aE
	goto q
ap:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = aM
	ah = b4
	aZ = I
	goto z
aq:
	bb = af
	goto ar
r:
	bc = b7
	goto s
t:
	b8 = m.G1
	bd = 0
	if base.B2i32(b8 == bd)|base.B2i32(i == bd) != 0 {
		goto at
	}
	ag = N
au:
	cb = m.G1
	if ag != 0 {
		goto av
	}
	be = 1
aw:
	if be == 0 {
		al = d
		am = B
		an = ag
		aH = p
		ao = j
		ap = k
		aq = e
		goto d
	}
	aN = ag
	goto u
at:
	m.StepsLeft = c - 1
	b9 = Fn2170(m)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		s = d
		t = B
		u = N
		z = p
		v = j
		w = k
		x = e
		y = 0
		goto a
	}
	ag = b9
	goto au
av:
	be = cb
	goto aw
v:
	m.StepsLeft = c - 1
	cd = Fn2177(m, B, p)
	a = m.M
	c = m.StepsLeft
	bf = 1
	ce = m.G1
	if ce == bf {
		s = d
		t = B
		u = aN
		z = p
		v = j
		w = k
		x = e
		y = bf
		goto a
	}
	C = cd
	goto w
x:
	cg = base.B2i32(C == 0)
	if C == 0 {
		al = d
		am = cg
		an = C
		aH = p
		ao = j
		ap = k
		aq = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	*(*uint32)(unsafe.Add(a, uint32(d)+24)) = uint32(p)
	ch = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bg = ch
	goto y
A:
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(aO+ah))) = uint8(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bh = ck + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bh
	Q = d
	R = bh
	S = ah
	Z = aZ
	T = j
	U = k
	V = e
	goto b
C:
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cm = base.B2i32(O == 0)
	if O == 0 {
		ax = O
		ay = cm
		W = aP
		aJ = aF
		F = aQ
		G = aR
		H = e
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bm = bl + O
	cn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = O
	ai = bk
	aS = bl
	l = cn
	n = bm
	o = base.B2i32(uint32(bk) < uint32(bm))
	goto D
E:
	if o == 0 {
		goto ax
	}
	if ai != 0 {
		goto ay
	}
	bn = 64
az:
	aG = base.I64_extend_i32_s(bn)
aA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aG) < uint64(base.I64_extend_i32_u(n)) {
		aG = aG << 1
		goto aA
	}
	cq = *(*int32)(unsafe.Add(a, _consts[23]))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = cr
	P = cq
	q = aG
	goto F
ax:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aU = cp
	ak = aS
	a0 = aF
	goto O
ay:
	bn = ai
	goto az
G:
	bo = cs
	goto H
I:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(i == 2) != 0 {
		goto aB
	}
	aj = P
aC:
	cw = m.G1
	if aj != 0 {
		goto aD
	}
	bp = 1
aE:
	if bp == 0 {
		ar = g
		as = D
		at = aj
		aI = q
		au = l
		av = n
		aw = o
		goto e
	}
	aT = aj
	goto J
aB:
	m.StepsLeft = c - 1
	cu = Fn2170(m)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		s = g
		t = D
		u = P
		z = q
		v = l
		w = n
		x = o
		y = 2
		goto a
	}
	aj = cu
	goto aC
aD:
	bp = cw
	goto aE
K:
	m.StepsLeft = c - 1
	cy = Fn2177(m, D, q)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		s = g
		t = D
		u = aT
		z = q
		v = l
		w = n
		x = o
		y = 3
		goto a
	}
	E = cy
	goto L
M:
	cB = base.B2i32(E == 0)
	if E == 0 {
		ar = g
		as = E
		at = cB
		aI = q
		au = l
		av = n
		aw = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(q)
	cC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = cC
	goto N
P:
	if g != 0 {
		goto aF
	}
aG:
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bs = br + g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bs
	ax = bs
	ay = br
	W = ak
	aJ = a0
	F = l
	G = n
	H = o
	goto c
aF:
	base.MemoryCopy(m, aU+ak, l, g)
	goto aG
Q:
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = 7
	Q = al
	R = am
	S = an
	Z = aH
	T = ao
	U = ap
	V = aq
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = 7
	ax = ar
	ay = as
	W = at
	aJ = aI
	F = au
	G = av
	H = aw
	goto c
S:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bt = cH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = bt
	goto T
U:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dj = int64(*(*int32)(unsafe.Add(a, uint32(b)+4)))
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = cK
	aA = cJ
	aK = dj + dk<<37
	goto V
W:
	m.StepsLeft = c - 1
	Fn3666(m, A, aK, az, aA)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		s = az
		t = aA
		u = W
		z = aK
		v = F
		w = G
		x = H
		y = 4
		goto a
	}
	goto X
Y:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	bv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = bv
	aW = aV
	aC = base.B2i32(uint32(bv) < 4)
	goto Z
aa:
	if aC == 0 {
		goto aH
	}
	if aB != 0 {
		goto aI
	}
	bw = 64
aJ:
	aL = base.I64_extend_i32_u(bw)
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aL) < 4 {
		aL = aL << 1
		goto aK
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[23]))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = cR
	Y = cQ
	aa = aL
	goto ab
aH:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bA = cP
	bB = aW
	goto ak
aI:
	bw = aB
	goto aJ
ac:
	bx = cS
	goto ad
ae:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(i == 5) != 0 {
		goto aL
	}
	aX = Y
aM:
	cW = m.G1
	if aX != 0 {
		goto aN
	}
	by = 1
aO:
	if by == 0 {
		goto f
	}
	aY = aX
	goto af
aL:
	m.StepsLeft = c - 1
	cU = Fn2170(m)
	a = m.M
	c = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		s = X
		t = Y
		u = aC
		z = aa
		v = F
		w = G
		x = H
		y = 5
		goto a
	}
	aX = cU
	goto aM
aN:
	by = cW
	goto aO
ag:
	m.StepsLeft = c - 1
	cY = Fn2177(m, X, aa)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		s = X
		t = aY
		u = aC
		z = aa
		v = F
		w = G
		x = H
		y = 6
		goto a
	}
	aD = cY
	goto ah
ai:
	if aD == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aa)
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bz = c1
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(bA+bB))) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c3 + 4
	goto g
am:
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = 7
	goto g
an:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	c6 = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+57)) = uint16(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7 + bC
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c8 + bC
	goto ao
}
func Fn3757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bh = ah
	aI = z
	aJ = z
	al = z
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
	aC = bh
	ao = aI
	g = aJ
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
	bm = aC
	aV = al
	h = aD
o:
	k = aR
	y = aT
	S = aU
	l = an
	i = bm
	C = ao
	D = aV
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
	O = i
	F = J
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
	aE = O
	ag = ay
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
	bh = cZ
	aI = bD
	aJ = bC
	al = bE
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
	aC = aB
	ao = aM
	g = aK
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
	Fn3637(m, R, 16982715, g)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		n = ap
		o = R
		p = Q
		q = an
		u = aC
		r = ao
		s = al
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
	bm = base.I64_extend_i32_s(aS)
	aV = ar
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
		u = i
		r = C
		s = D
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
	b0 = *(*int32)(unsafe.Add(a, _consts[16]))
	U = base.B2i32(b0 == 0)
	goto v
w:
	if U != 0 {
		a1 = U
		at = D
		goto C
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[17]))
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
		u = i
		r = C
		s = D
		v = G
		w = h
		x = H
		t = 2
		goto a
	}
	as = b4
	goto z
A:
	b7 = 20090600
	aX = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aX - as
	b8 = 20090636
	b9 = *(*int32)(unsafe.Add(a, _consts[19]))
	aY = b9 - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = aY
	aZ = aY
	a0 = aX
	goto B
D:
	cb = *(*int32)(unsafe.Add(a, _consts[20]))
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
		u = i
		r = C
		s = at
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
	Fn3637(m, ab, 16982715, aa)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		n = aa
		o = ab
		p = X
		q = l
		u = i
		r = J
		s = Y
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
	cn = Fn3709(m, A, B)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		n = A
		o = av
		p = X
		q = l
		u = i
		r = J
		s = Y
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
		aE = i
		ag = J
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
	O = bp
	F = a8
	P = bo
	goto W
X:
	m.StepsLeft = b - 1
	Fn3637(m, F, 16982746, ac)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		n = ac
		o = d
		p = K
		q = E
		u = O
		r = F
		s = L
		v = P
		w = h
		x = B
		t = 6
		goto a
	}
	goto Y
Z:
	cy = *(*int32)(unsafe.Add(a, _consts[16]))
	ad = base.B2i32(cy == 0)
	goto aa
ab:
	if ad != 0 {
		bb = ad
		ay = F
		goto ah
	}
	cA = *(*int32)(unsafe.Add(a, _consts[17]))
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
		u = O
		r = F
		s = L
		v = P
		w = h
		x = B
		t = 7
		goto a
	}
	ax = cC
	goto ae
af:
	cF = 20090600
	cG = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = cG - ax
	cH = 20090636
	cI = *(*int32)(unsafe.Add(a, _consts[19]))
	a9 = cI - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = a9
	ba = a9
	goto ag
ai:
	cK = *(*int32)(unsafe.Add(a, _consts[20]))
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
		u = O
		r = ay
		s = L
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
	i = aE + 1
	C = ag
	D = be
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
func Fn4161(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cs, ct, cu, cv, cw, i, cx, cy, cz, cA, cB, cC, cD, cE, ac int32
	var ad, bi, aC, aD, aE, aF, bj, cF, cG, cH, cI, cJ, cK, cL, u, cM int32
	var cN, bk, ae, C, cO, bl, g, c, bm, bn, bo, o, af, cP, ag, ah int32
	var bp, bq, ai, aj, ak, h, cQ, cR, br, aG, aH, cS, aI, al, aJ, bs int32
	var cT, bt, bu, bv, cU, aK, cV, aL, am, cW, cX, bw, bx, by, aM, aN int32
	var bz, cY, cZ, bA, aO, bB, bC, bD, aP, an, aQ, aR, aS, c0, bE, bF int32
	var c1, c2, c3, c4, c5, bG, c6, c7, aT, bH, c8, c9, da, db, dc, dd int32
	var de, bI, df, dg, ao, dh, aU, aV, di, bJ, dj, dk, dl, dm, dn, do int32
	var dp, dq, bK, dr, ds, dt, du, dv, D, aW, ap, E, F, G, dw, dx int32
	var dy, bL, dz, aq, dA, dB, dC, H, dD, bM, bN, j, aX, bO, bP, bQ int32
	var bR, bS, dE, aY, dF, dG, aZ, ar, a0, a1, dH, bT, as, bU, bV, q int32
	var bW, e, f, v, at, w, I, J, dI, dJ, au, dK, a2, bX, dL, x int32
	var k, r, dM, dN, bY, a3, bZ, dO, K, a4, dP, dQ, dR, a5, dS, b0 int32
	var dT, dU, a6, b1, dV, dW, a7, a8, a9, b2, dX, dY, b3, ba, b4, b5 int32
	var b6, bb, b7, dZ, d0, L, y, N, d1, av, d2, d3, d4, d5, d6, O int32
	var d7, d8, d9, ea, eb, z, aw, b8, b9, ca, ec, ed, ee, ef, eg, eh int32
	var ei, bc, ej, ek, s, cb, P, ax, ay, el, cc, em, en, Q, eo, bd int32
	var ep, be, az, eq, er, cd, aA, ce, es, bf, et, eu, bg, ev, cf, cg int32
	var ch, ew, ci, cj, ck, ex, ey, ez, eA, eB, eC, R, eD, eE, eF, cl int32
	var eG, cm, d, eH, S, T, U, V, W, X, Y, Z, eI, eJ, eK, eL int32
	var eM, eN, l, eO, eP, eQ int32
	var eR, bh, A, n, cn, aB, co, eS, B, cp, aa, ab float64
	var t, cq, cr int64
	p = 0
	cs = m.G1
	if cs == 2 {
		goto k
	}
	ac = l0
	ad = l1
	bi = p
	aC = p
	aD = p
	aE = p
	bh = float64(0)
	aF = p
	bj = p
l:
	cF = m.G1
	if cF == 2 {
		goto m
	}
	u = p
n:
	cM = m.G1
	if cM == 0 {
		goto o
	}
	ae = bi
	C = bj
p:
	cO = m.G1
	if cO == 0 {
		goto q
	}
	bl = aE
r:
	g = ac
	c = ad
	bm = ae
	bn = aC
	bo = aD
	o = bl
	A = bh
	af = aF
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto t
	}
	ai = bm
	aj = bn
	ak = bo
	h = af
u:
	cQ = m.G1
	if cQ == 0 {
		goto v
	}
	aP = g
	an = ai
	aQ = aj
	aR = ak
	aS = o
w:
	c0 = m.G1
	bE = 0
	if base.B2i32(c0 == bE)|base.B2i32(u == bE) != 0 {
		goto x
	}
y:
	dv = m.G1
	if dv == 0 {
		goto z
	}
	D = aP
	aW = c
	ap = an
	E = aQ
	F = aR
	G = aS
	co = A
A:
	dw = m.G1
	if dw == 0 {
		goto B
	}
	B = co
C:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(u == 1) != 0 {
		goto D
	}
	aq = aW
E:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(u == 2) != 0 {
		goto F
	}
	H = aq
G:
	dD = m.G1
	if dD == 0 {
		goto H
	}
	bN = ap
I:
	j = D
	aX = H
	bO = bN
	bP = E
	bQ = F
	bR = G
	cp = B
	bS = h
J:
	dE = m.G1
	if dE == 0 {
		goto K
	}
	e = j
	f = aX
	v = bO
	at = bP
	w = bQ
	I = bR
	aa = cp
	J = bS
f:
	dI = m.G1
	if dI == 0 {
		goto L
	}
	au = at
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	x = v
	k = au
	r = w
O:
	dM = m.G1
	if dM == 0 {
		goto P
	}
	K = x
	a4 = r
Q:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(u == 3) != 0 {
		goto R
	}
	a5 = a4
S:
	dS = m.G1
	if dS == 0 {
		goto T
	}
	bb = K
	b7 = a5
U:
	dZ = m.G1
	if dZ == 0 {
		goto V
	}
W:
	L = bb
	y = k
	N = b7
d:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(u == 4) != 0 {
		goto X
	}
	cm = y
Y:
	d = cm
a:
	eH = m.G1
	if eH == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 40
	cw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eR = *(*float64)(unsafe.Add(a, uint32(i)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = cx
	ad = cE
	bi = cy
	aC = cz
	aD = cA
	aE = cB
	bh = eR
	aF = cC
	bj = cD
	goto l
c:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = Z
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = X
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = C
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 40
	m.StepsLeft = b
	return 0
m:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	u = cL
	goto n
o:
	cN = m.G0
	bk = cN - 16
	m.G0 = bk
	ae = ad & 1
	C = bk
	goto p
q:
	if ae != 0 {
		j = ac
		aX = ad
		bO = ae
		bP = aC
		bQ = aD
		bR = aE
		cp = bh
		bS = aF
		goto J
	}
	bl = ac & 1
	goto r
t:
	ag = c & 2
	ah = base.B2i32(c == 0)
	if c == 0 {
		e = g
		f = c
		v = ag
		at = ah
		w = ah
		I = o
		aa = A
		J = af
		goto f
	}
	if ag != 0 {
		e = g
		f = c
		v = ag
		at = ah
		w = ah
		I = o
		aa = A
		J = af
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = bp & 31
	ai = ag
	aj = bq
	ak = base.B2i32(bq == 4)
	h = bp
	goto u
v:
	if ak == 0 {
		goto aa
	}
	aI = 0
	n = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(n)&9223372036854775807) {
		d = aI
		goto a
	}
	al = C + 8
	t = base.I64_reinterpret_f64(n)
	aJ = base.I32_wrap_i64(int64(uint64(t)>>52)) & 2047
	bs = aJ - 1023
	if 1075 <= uint32(aJ) {
		goto ab
	}
	if uint32(aJ) <= 1022 {
		goto ac
	}
	cq = base.I64_extend_i32_u(bs)
	if t<<(uint(cq)%64)&4503599627370495 == 0 {
		goto ad
	}
	cr = int64(-4503599627370496) >> (uint(cq) % 64) & t
	*(*int64)(unsafe.Add(a, uint32(al))) = cr
	cn = base.F64_sub(n, base.F64_reinterpret_i64(cr))
ae:
	aB = cn
g:
	if base.F64_ne(aB, float64(0)) != 0 {
		d = aI
		goto a
	}
	cT = base.B2i32(o == 0)
	if o == 0 {
		D = g
		aW = cT
		ap = ai
		E = aI
		F = ak
		G = o
		co = n
		goto A
	}
	if base.F64_eq(base.F64_convert_i32_s(g>>1), n) != 0 {
		goto af
	}
	bt = 0
ag:
	d = bt
	goto a
h:
	bv = h & 16384
	if bv == 0 {
		goto ah
	}
	aK = int32(uint32(h)>>15) & 511
ai:
	if bu != aK {
		d = br
		goto a
	}
	if aH != 0 {
		goto aj
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aL = cV
ak:
	if bv != 0 {
		goto al
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cW = base.B2i32(1073741824 <= uint32(am))
	if 1073741824 <= uint32(am) {
		goto am
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bw = am
	bx = cX
an:
	by = bw << 2
	if by != 0 {
		goto ao
	}
ap:
	bC = 0
aq:
	if bC != 0 {
		goto ar
	}
	bD = 6
as:
	d = bD
	goto a
at:
	bu = int32(uint32(aG)>>15) & 511
	goto h
aa:
	cR = base.B2i32(aj != 10)
	if aj != 10 {
		e = g
		f = c
		v = ai
		at = cR
		w = 0
		I = o
		aa = A
		J = h
		goto f
	}
	br = 0
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if (h^aG)&8192 != 0 {
		d = br
		goto a
	}
	aH = aG & 16384
	if aH != 0 {
		goto at
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bu = cS
	goto h
ab:
	*(*float64)(unsafe.Add(a, uint32(al))) = n
	if base.B2i32(bs == 1024)&base.B2i32(t&4503599627370495 != 0) != 0 {
		cn = n
		goto ae
	}
	aB = base.F64_reinterpret_i64(t & int64(-9223372036854775807-1))
	goto g
ac:
	*(*int64)(unsafe.Add(a, uint32(al))) = t & int64(-9223372036854775807-1)
	aB = n
	goto g
ad:
	*(*float64)(unsafe.Add(a, uint32(al))) = n
	aB = base.F64_reinterpret_i64(t & int64(-9223372036854775807-1))
	goto g
af:
	bt = 6
	goto ag
ah:
	cU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aK = cU
	goto ai
am:
	aP = cW
	an = am
	aQ = aL
	aR = aK
	aS = aH
	goto w
aj:
	aL = g + 12
	goto ak
al:
	bw = int32(uint32(h)>>15) & 511
	bx = c + 12
	goto an
ao:
	aM = aL
	aN = bx
	bz = by
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	bA = cY - cZ
	if bA != 0 {
		bC = bA
		goto aq
	}
	aO = 1
	bB = bz - aO
	if bB != 0 {
		aM = aM + aO
		aN = aN + aO
		bz = bB
		goto au
	}
	goto ap
ar:
	bD = 0
	goto as
x:
	bF = 0
	c1 = m.G1
	if c1 == 2 {
		goto av
	}
	aT = 4
	bH = bF
aw:
	c8 = m.G1
	if c8 == 2 {
		goto ax
	}
	bI = bF
ay:
	df = m.G1
	if df == 0 {
		goto az
	}
	aU = aT
	aV = bH
aA:
	di = m.G1
	bJ = 0
	if base.B2i32(di == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aB
	}
aC:
	dk = m.G1
	if dk == 0 {
		goto aD
	}
aE:
	du = m.G1
	if du == 1 {
		S = aP
		T = c
		U = an
		V = aQ
		W = aR
		X = aS
		ab = A
		Y = h
		Z = 0
		goto c
	}
	goto y
av:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 8
	c5 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bG)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	aT = c6
	bH = c7
	goto aw
aF:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aU
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = aV
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	goto aE
ax:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bI = de
	goto ay
az:
	dg = m.G0
	ao = dg - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao))) = aT
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = an
	dh = *(*int32)(unsafe.Add(a, _consts[12]))
	aU = dh
	aV = ao
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4959(m, aU, 16960390, aV)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aF
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	eS = *(*float64)(unsafe.Add(a, uint32(C)+8))
	B = eS
	goto C
D:
	m.StepsLeft = b - 1
	dy = Fn4155(m, B)
	a = m.M
	b = m.StepsLeft
	bL = 1
	dz = m.G1
	if dz == bL {
		S = D
		T = aW
		U = ap
		V = E
		W = F
		X = G
		ab = B
		Y = h
		Z = bL
		goto c
	}
	aq = dy
	goto E
F:
	m.StepsLeft = b - 1
	dB = Fn4116(m, aq)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		S = D
		T = aq
		U = ap
		V = E
		W = F
		X = G
		ab = B
		Y = h
		Z = 2
		goto c
	}
	H = dB
	goto G
H:
	bM = base.B2i32(H&1 == 0)
	if H&1 == 0 {
		g = D
		c = H
		bm = bM
		bn = E
		bo = F
		o = G
		A = B
		af = h
		goto s
	}
	bN = bM
	goto I
K:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if aY&16384 != 0 {
		goto aG
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j+16)))
	dG = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aZ = dF
	ar = dG
aH:
	if ar == 0 {
		goto aI
	}
	a0 = aZ + ar<<2 - 4
	a1 = ar
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if dH != 0 {
		goto aK
	}
	bT = a1 - 1
	if bT != 0 {
		a0 = a0 - 4
		a1 = bT
		goto aJ
	}
	q = 1
b:
	if q == aX {
		goto aL
	}
	bW = 0
aM:
	d = bW
	goto a
aG:
	aZ = j + 12
	ar = int32(uint32(aY)>>15) & 511
	goto aH
aI:
	q = 1
	goto b
aK:
	if a1 != 1 {
		q = j
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if aY&8192 != 0 {
		goto aN
	}
	if 1073741824 < uint32(as) {
		q = j
		goto b
	}
	bV = 1
	q = bV - as<<(uint(bV)%32)
	goto b
aN:
	if 1073741823 < uint32(as) {
		q = j
		goto b
	}
	bU = 1
	q = as<<(uint(bU)%32) | bU
	goto b
aL:
	bW = 6
	goto aM
L:
	if e == f {
		d = 6
		goto a
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	au = dJ & 32
	goto M
N:
	if au != 0 {
		L = v
		y = au
		N = w
		goto d
	}
	a2 = 0
	if w == base.B2i32(v == a2) {
		d = a2
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dL = *(*int32)(unsafe.Add(a, _consts[9]))
	x = bX
	k = a2
	r = base.B2i32(bX != dL)
	goto O
P:
	if r != 0 {
		bb = x
		b7 = r
		goto U
	}
	if e == 0 {
		L = x
		y = k
		N = r
		goto d
	}
	if e&3 != 0 {
		L = x
		y = k
		N = r
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if dN&31 != 5 {
		L = x
		y = k
		N = r
		goto d
	}
	bY = 12
	a3 = *(*int32)(unsafe.Add(a, uint32(f+bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(e+bY)))
	dO = base.B2i32(a3 != bZ)
	if a3 != bZ {
		d = k
		goto a
	}
	K = a3
	a4 = dO
	goto Q
R:
	m.StepsLeft = b - 1
	dQ = Fn9530(m, f, e)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		S = e
		T = f
		U = K
		V = k
		W = a4
		X = I
		ab = aa
		Y = J
		Z = 3
		goto c
	}
	a5 = dQ
	goto S
T:
	if a5 == 0 {
		d = k
		goto a
	}
	b0 = f + 16
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if dT&32 != 0 {
		goto aO
	}
	a6 = b0
aP:
	b1 = e + 16
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dV&32 != 0 {
		goto aQ
	}
	a7 = b1
aR:
	if a7 == a6 {
		d = 6
		goto a
	}
	if K != 0 {
		goto aS
	}
aT:
	b5 = 0
aU:
	if b5 != 0 {
		goto aV
	}
	b6 = 6
aW:
	d = b6
	goto a
aO:
	dU = *(*int32)(unsafe.Add(a, uint32(b0)))
	a6 = dU
	goto aP
aQ:
	dW = *(*int32)(unsafe.Add(a, uint32(b1)))
	a7 = dW
	goto aR
aS:
	a8 = a6
	a9 = a7
	b2 = K
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	b3 = dX - dY
	if b3 != 0 {
		b5 = b3
		goto aU
	}
	ba = 1
	b4 = b2 - ba
	if b4 != 0 {
		a8 = a8 + ba
		a9 = a9 + ba
		b2 = b4
		goto aX
	}
	goto aT
aV:
	b6 = 0
	goto aW
V:
	d0 = *(*int32)(unsafe.Add(a, _consts[25]))
	if d0 == bb {
		d = k
		goto a
	}
	goto W
X:
	av = 0
	d2 = m.G1
	if d2 == 2 {
		goto aY
	}
	z = f
	aw = e
	b8 = av
	b9 = av
	ca = av
aZ:
	ec = m.G1
	if ec == 2 {
		goto a0
	}
	bc = av
a1:
	ej = m.G1
	if ej == 0 {
		goto a2
	}
	P = b8
	ax = b9
	ay = ca
a3:
	el = m.G1
	cc = 0
	if base.B2i32(el == cc)|base.B2i32(bc == cc) != 0 {
		goto a4
	}
	Q = ax
a5:
	eo = m.G1
	if eo != 0 {
		goto a6
	}
	bd = base.B2i32(Q == 0)
a7:
	ep = m.G1
	if ep == 0 {
		goto a8
	}
	ce = Q
a9:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(bc == 1) != 0 {
		goto ba
	}
	bg = z
bb:
	ev = m.G1
	if ev != 0 {
		goto bc
	}
	if bg&-3 != 0 {
		goto bd
	}
	cf = 0
be:
	cg = cf
bf:
	ch = cg
bg:
	ew = m.G1
	if ew == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eG = m.G1
	if eG == 1 {
		S = e
		T = f
		U = L
		V = y
		W = N
		X = I
		ab = aa
		Y = J
		Z = 4
		goto c
	}
	cm = cl
	goto Y
aY:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 20
	d6 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(O)))
	d8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(O)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	z = d7
	aw = eb
	b8 = d8
	b9 = d9
	ca = ea
	goto aZ
j:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = ck
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(R))) = z
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cj
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 20
	cl = 0
	goto i
a0:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bc = ei
	goto a1
a2:
	ek = m.G0
	s = ek - 32
	m.G0 = s
	cb = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = cb
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 303130
	P = s
	ax = cb
	ay = s + 8
	goto a3
a4:
	m.StepsLeft = b - 1
	em = Fn10736(m, ax, z, 140, ay)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		ci = ax
		cj = ay
		ck = 0
		goto j
	}
	Q = em
	goto a5
a6:
	bd = ay
	goto a7
a8:
	if bd != 0 {
		aA = Q
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if be == 0 {
		aA = be
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(be+8)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if eq&15 != 1 {
		aA = az
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if er != 3612 {
		aA = az
		goto e
	}
	if z == aw {
		goto bi
	}
	cd = 0
bj:
	ch = cd
	goto bg
e:
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	ce = aA
	goto a9
bi:
	cd = 6
	goto bj
ba:
	bf = 1
	m.StepsLeft = b - 1
	et = Fn10737(m, z, 140, bf, P)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == bf {
		ci = ce
		cj = bd
		ck = bf
		goto j
	}
	bg = et
	goto bb
bc:
	cg = bg
	goto bf
bd:
	cf = 6
	goto be
bh:
	m.G0 = P + 32
	cl = ch
	goto i
Z:
	m.G0 = C + 16
	m.StepsLeft = b
	return d
}
func Fn4243(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, cs, ct, cu, cv, cw, u, cx, cy, cz, cA, cB, cC, cD, cE, c int32
	var bf, q, r, y, bg, bh, s, cF, cG, cH, cI, cJ, cK, cL, f, cM int32
	var bi, bj, cN, au, F, z, cO, bk, cP, bl, cQ, cR, av, cS, e, cT int32
	var cU, G, cV, bm, cW, cX, cY, cZ, c0, c1, bn, c2, c3, P, aw, c4 int32
	var c5, c6, c7, c8, c9, da, db, bo, dc, dd, bp, de, df, dg, dh, di int32
	var dj, dk, bq, dl, dm, dn, br, bs, do, Q, dp, dq, dr, A, ds, bt int32
	var dt, du, d, dv, dw, bu, bv, ax, B, C, dx, H, bw, ay, az, aA int32
	var dy, dz, dA, bx, by, dB, bz, dC, aB, dD, aC, p, dE, dF, dG, bA int32
	var R, dH, I, dI, dJ, dK, dL, dM, S, dN, dO, dP, dQ, T, bB, bC int32
	var bD, dR, dS, dT, dU, dV, dW, dX, bE, dY, dZ, aD, bF, bG, bH, bI int32
	var bJ, d0, U, d1, bK, V, bL, W, d2, bM, d3, bN, bO, bP, bQ, bR int32
	var d4, aE, aF, d5, bS, aG, d6, d7, d8, d9, ea, eb, ec, ed, X, ee int32
	var ef, eg, eh, ei, ej, ek, aH, bT, bU, v, el, bV, em, en, aI, eo int32
	var bW, ep, bX, bY, Y, aJ, eq, bZ, er, Z, aK, es, et, eu, ev, ew int32
	var ex, aa, ey, ez, eA, eB, ab, J, aL, aM, eC, eD, eE, eF, eG, eH int32
	var eI, ac, eJ, b0, b1, eK, eL, ad, eM, eN, b2, eO, aN, eP, b3, eQ int32
	var aO, aP, aQ, eR, eS, eT, eU, eV, eW, ae, eX, eY, eZ, e0, e1, e2 int32
	var D, aR, K, b4, e3, b5, e4, af, ag, E, e5, e6, e7, aS, e8, e9 int32
	var aT, fa, b6, aU, L, fb, fc, fd, fe, ff, fg, aV, fh, fi, fj, ah int32
	var aW, ai, fk, fl, fm, fn, fo, fp, fq, aX, fr, b7, fs, ft, fu, b8 int32
	var fv, fw, b9, fx, fy, fz, fA, fB, fC, aY, fD, fE, fF, ca, fG, cb int32
	var fH, fI, aj, fJ, cc, cd, aZ, fK, ce, fL, fM, fN, fO, fP, a0, fQ int32
	var fR, fS, ak, a1, cf, fT, fU, fV, fW, fX, fY, fZ, cg, f0, f1, a2 int32
	var f2, ch, ci, f3, f4, cj, f5, f6, f7, f8, f9, ga, gb, a3, gc, gd int32
	var ge, ck, gf, al, gg, cl, gh, gi, cm, gj, a4, gk, a5, a6, a7, a8 int32
	var a9, gl, gm, am, gn, gp, gq, w, cn, ba, bb, bc, bd, gr, gs, co int32
	var N, an, gt, cp, be, gu, cq, cr, ao, gv, gw, gx, ap, aq, ar, as int32
	var O, at, gy, gz, gA, g, h, i, j, k, l, n, o, gB, gC, gD int32
	var gE, gF, gG, x, gH, gI, gJ int32
	_, _, _ = dF, ej, fu
	t = 0
	cs = m.G1
	if cs == 2 {
		goto r
	}
	c = l0
	bf = t
	q = t
	r = t
	y = t
	bg = t
	bh = t
	s = t
s:
	cF = m.G1
	if cF == 2 {
		goto t
	}
	f = t
u:
	cM = m.G1
	if cM == 0 {
		goto v
	}
	au = bf
	F = bg
	z = bh
w:
	cO = m.G1
	if F != 0 {
		goto x
	}
	bk = 1
y:
	if bk != 0 {
		goto z
	}
	e = F
A:
	cT = m.G1
	if cT == 0 {
		goto B
	}
	G = au
C:
	cV = m.G1
	if G != 0 {
		goto D
	}
	bm = 1
E:
	if bm != 0 {
		goto F
	}
	a5 = G
	a6 = q
	a7 = r
	a8 = y
	a9 = s
G:
	gl = m.G1
	if gl == 0 {
		goto H
	}
	am = c
I:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(f == 10) != 0 {
		goto J
	}
K:
	gq = m.G1
	if gq == 0 {
		goto L
	}
	w = am
	cn = a5
	ba = a6
	bb = a7
	bc = a8
	bd = a9
M:
	gr = m.G1
	if gr == 0 {
		goto N
	}
	ao = cn
O:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(f == 11) != 0 {
		goto P
	}
Q:
	gx = m.G1
	if gx == 0 {
		goto R
	}
	ap = w
	aq = ao
	ar = ba
	as = bb
	O = bc
	at = bd
c:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(f == 12) != 0 {
		goto S
	}
T:
	gA = m.G1
	if gA == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 32
	cw = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = cx
	bf = cE
	q = cy
	r = cz
	y = cA
	bg = cC
	bh = cB
	s = cD
	goto s
a:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = o
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = n
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 32
	m.StepsLeft = b
	return 0
t:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	f = cL
	goto u
v:
	bi = m.G0
	bj = bi - 16
	m.G0 = bj
	cN = *(*int32)(unsafe.Add(a, _consts[27]))
	au = bi
	F = cN
	z = bj
	goto w
x:
	bk = cO
	goto y
z:
	cP = m.G1
	bl = 0
	if base.B2i32(cP == bl)|base.B2i32(f == bl) != 0 {
		goto V
	}
	av = F
W:
	cS = m.G1
	if cS == 0 {
		goto X
	}
Y:
	e = av
	goto A
V:
	m.StepsLeft = b - 1
	cQ = Fn9860(m, 16913112, 13)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = c
		h = au
		i = q
		j = r
		k = y
		l = F
		n = s
		o = 0
		goto a
	}
	av = cQ
	goto W
X:
	*(*int32)(unsafe.Add(a, _consts[27])) = av
	goto Y
B:
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	G = base.B2i32(cU == 0)
	goto C
D:
	bm = cV
	goto E
F:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 1) != 0 {
		goto Z
	}
	Q = G
aa:
	dp = m.G1
	if dp == 0 {
		goto ab
	}
	A = Q
ac:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 2) != 0 {
		goto ad
	}
	d = y
ae:
	dv = m.G1
	if dv == 0 {
		goto af
	}
	ax = A
	B = q
	C = s
ag:
	dx = m.G1
	if dx == 0 {
		goto ah
	}
	az = ax
	aA = r
ai:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 3) != 0 {
		goto aj
	}
ak:
	dA = m.G1
	if dA == 0 {
		goto al
	}
	bx = az
	by = aA
am:
	dB = m.G1
	if dB == 0 {
		goto an
	}
	aC = bx
	p = by
ao:
	dE = m.G1
	if dE == 0 {
		goto ap
	}
	R = aC
aq:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 4) != 0 {
		goto ar
	}
as:
	ei = m.G1
	if ei == 0 {
		goto at
	}
	bX = R
	bY = B
au:
	Y = bX
	aJ = bY
e:
	eq = m.G1
	if eq == 0 {
		goto av
	}
	Z = Y
	aK = aJ
aw:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 5) != 0 {
		goto ax
	}
ay:
	e1 = m.G1
	if e1 == 0 {
		goto az
	}
	af = Z
	ag = aK
	E = C
aA:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(f == 6) != 0 {
		goto aB
	}
	aS = ag
aC:
	e8 = m.G1
	if e8 == 0 {
		goto aD
	}
	aU = af
	L = aS
aE:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(f == 7) != 0 {
		goto aF
	}
	cb = aU
aG:
	fH = m.G1
	if fH == 0 {
		goto aH
	}
	aj = cb
aI:
	fJ = m.G1
	if fJ == 0 {
		goto aJ
	}
	aZ = aj
aK:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(f == 8) != 0 {
		goto aL
	}
	al = aZ
aM:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(f == 9) != 0 {
		goto aN
	}
	cm = al
aO:
	gj = m.G1
	if gj != 0 {
	}
	a4 = cm
f:
	gk = m.G1
	if gk == 0 {
		goto aP
	}
	a5 = a4
	a6 = L
	a7 = p
	a8 = d
	a9 = E
	goto G
Z:
	cX = m.G1
	if cX == 2 {
		goto aQ
	}
	P = c
	aw = e
aR:
	c4 = m.G1
	c5 = m.G1
	if c5 == 2 {
		goto aS
	}
	bo = 0
aT:
	if base.B2i32(c4 == 0)|base.B2i32(bo == 0) != 0 {
		goto aU
	}
	bp = P
aV:
	de = m.G1
	if de == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bs = 1
	do = m.G1
	if do == bs {
		g = c
		h = G
		i = q
		j = r
		k = y
		l = e
		n = s
		o = bs
		goto a
	}
	Q = br
	goto aa
aQ:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	P = c2
	aw = c3
	goto aR
aX:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = P
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = aw
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 8
	br = 0
	goto g
aS:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bo = db
	goto aT
aU:
	m.StepsLeft = b - 1
	dc = Fn10545(m, P, aw, 2)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto aX
	}
	bp = dc
	goto aV
aW:
	br = bp
	goto g
ab:
	dq = base.B2i32(Q != 2)
	if Q != 2 {
		w = c
		cn = dq
		ba = q
		bb = r
		bc = y
		bd = s
		goto M
	}
	dr = *(*int32)(unsafe.Add(a, _consts[29]))
	A = dr
	goto ac
ad:
	bt = 0
	m.StepsLeft = b - 1
	dt = Fn7526(m, bt, bt, A)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		g = c
		h = A
		i = q
		j = r
		k = y
		l = e
		n = s
		o = 2
		goto a
	}
	d = dt
	goto ae
af:
	if d == 0 {
		ap = c
		aq = A
		ar = q
		as = r
		O = d
		at = s
		goto c
	}
	if d&3 != 0 {
		ap = c
		aq = A
		ar = q
		as = r
		O = d
		at = s
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	if dw&31 != 12 {
		ap = c
		aq = A
		ar = q
		as = r
		O = d
		at = s
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bv = bu & -2
	ax = bv
	B = bu
	C = bv
	goto ag
ah:
	H = ax
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = base.B2i32(H == 19356892)
	if H == 19356892 {
		bx = H
		by = bw
		goto am
	}
	ay = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if ay != 0 {
		H = ay
		goto aY
	}
	az = ay
	aA = bw
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4999(m, C, 19356892)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		g = c
		h = az
		i = B
		j = aA
		k = d
		l = e
		n = C
		o = 3
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bz = d + 20
	if B&1 == 0 {
		goto aZ
	}
	aB = bz
a0:
	*(*int32)(unsafe.Add(a, uint32(aB))) = c
	dD = *(*int32)(unsafe.Add(a, _consts[30]))
	aC = base.B2i32(dD == 0)
	p = aB
	goto ao
aZ:
	dC = *(*int32)(unsafe.Add(a, uint32(bz)))
	aB = dC
	goto a0
ap:
	if aC != 0 {
		R = z + 12
		goto aq
	}
	dF = 20104704
	dG = *(*int32)(unsafe.Add(a, _consts[31]))
	bA = dG + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = bA
	Y = bA
	aJ = B
	goto e
ar:
	I = 0
	dI = m.G1
	if dI == 2 {
		goto a1
	}
	T = R
	bB = I
	bC = I
	bD = I
a2:
	dR = m.G1
	if dR == 2 {
		goto a3
	}
	bE = I
a4:
	dY = m.G1
	if dY == 0 {
		goto a5
	}
	bK = I
	V = bB
	bL = bC
	W = bD
a6:
	d2 = m.G1
	if d2 == 0 {
		goto a7
	}
	aF = bL
a8:
	d5 = m.G1
	bS = 0
	if base.B2i32(d5 == bS)|base.B2i32(bE == bS) != 0 {
		goto a9
	}
h:
	d7 = m.G1
	if d7 == 0 {
		goto ba
	}
i:
	eh = m.G1
	if eh == 1 {
		g = c
		h = R
		i = B
		j = p
		k = d
		l = e
		n = C
		o = 4
		goto a
	}
	goto as
a1:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 16
	dM = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(S)))
	dO = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = dN
	bB = dQ
	bC = dO
	bD = dP
	goto a2
bb:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = aG
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(X))) = T
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 16
	goto i
a3:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bE = dX
	goto a4
a5:
	dZ = m.G0
	aD = dZ - 16
	m.G0 = aD
	bF = *(*int32)(unsafe.Add(a, _consts[32]))
	bG = *(*int32)(unsafe.Add(a, _consts[30]))
	if bG != 0 {
		U = bG
		goto j
	}
	m.StepsLeft = b - 1
	bH = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bH
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	if bJ == bI {
		U = bI
		goto j
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	U = d0
j:
	d1 = *(*int32)(unsafe.Add(a, uint32(bF+44)))
	bK = base.B2i32(U != d1)
	V = aD
	bL = U
	W = bF
	goto a6
a7:
	if bK == 0 {
		goto bc
	}
	bO = *(*int32)(unsafe.Add(a, _consts[30]))
	if bO != 0 {
		aE = bO
		goto k
	}
	m.StepsLeft = b - 1
	bP = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bP
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(bP+28)))
	if bR == bQ {
		aE = bQ
		goto k
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	aE = d4
k:
	aF = aE
	goto a8
bc:
	bM = W + 48
	d3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	*(*int32)(unsafe.Add(a, uint32(T))) = bN
	goto h
a9:
	aG = 0
	m.StepsLeft = b - 1
	Fn11339(m, aF, W, aG, aG, T)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto bb
	}
	goto h
ba:
	m.G0 = V + 16
	goto i
at:
	ej = 20104704
	ek = *(*int32)(unsafe.Add(a, _consts[31]))
	aH = ek + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aH
	bT = *(*int32)(unsafe.Add(a, _consts[30]))
	if bT != 0 {
		Y = aH
		aJ = bT
		goto e
	}
	bU = z + 12
	v = *(*int32)(unsafe.Add(a, _consts[32]))
	el = *(*int32)(unsafe.Add(a, uint32(v+184)))
	bV = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if el != bV {
		goto l
	}
	em = *(*int32)(unsafe.Add(a, uint32(v+188)))
	en = *(*int32)(unsafe.Add(a, uint32(v+48)))
	if em != en {
		goto l
	}
	m.StepsLeft = b - 1
	Fn9966(m, v, bV)
	a = m.M
	b = m.StepsLeft
l:
	aI = v + 48
	eo = *(*int32)(unsafe.Add(a, uint32(aI)))
	bW = eo - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = bW
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW
	ep = *(*int32)(unsafe.Add(a, uint32(aI)))
	if ep == 0 {
		goto bd
	}
be:
	bX = aH
	bY = bU
	goto au
bd:
	*(*int32)(unsafe.Add(a, uint32(v+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, v+40)
	a = m.M
	b = m.StepsLeft
	goto be
av:
	bZ = p + 4
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Y
	er = *(*int32)(unsafe.Add(a, uint32(p+12)))
	Z = er
	aK = bZ
	goto aw
ax:
	et = m.G1
	if et == 2 {
		goto bf
	}
	ab = Z
	J = 16857316
	aL = 1995
	aM = 1
bg:
	eC = m.G1
	if eC == 2 {
		goto bh
	}
	ac = 0
bi:
	eJ = m.G1
	b0 = 0
	if base.B2i32(eJ == b0)|base.B2i32(ac == b0) != 0 {
		goto bj
	}
	ad = ab
bk:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(ac == 1) != 0 {
		goto bl
	}
	aN = J
bm:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(ac == 2) != 0 {
		goto bn
	}
m:
	e0 = m.G1
	if e0 == 1 {
		g = c
		h = Z
		i = aK
		j = p
		k = d
		l = e
		n = C
		o = 5
		goto a
	}
	goto ay
bf:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 16
	ex = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(aa)))
	ez = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = ey
	J = ez
	aL = eA
	aM = eB
	goto bg
d:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = aQ
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aO
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aM
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 16
	goto m
bh:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	ac = eI
	goto bi
bj:
	b1 = 0
	m.StepsLeft = b - 1
	eK = Fn4325(m, ab, b1, 10)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		aO = ab
		aP = J
		aQ = b1
		goto d
	}
	ad = eK
	goto bk
bl:
	m.StepsLeft = b - 1
	eN = Fn9861(m, J)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	eO = m.G1
	if eO == b2 {
		aO = ad
		aP = J
		aQ = b2
		goto d
	}
	aN = eN
	goto bm
bn:
	b3 = 1
	m.StepsLeft = b - 1
	Fn10817(m, ad, aN, aL, aM, b3)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == b3 {
		aO = ad
		aP = aN
		aQ = 2
		goto d
	}
	goto m
az:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	D = e2
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = D | 16384
	if D != aR {
		goto bp
	}
	b5 = aR
bq:
	e4 = *(*int32)(unsafe.Add(a, _consts[33]))
	af = c + 36
	ag = e4
	E = b5
	goto aA
bp:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if D == K {
		goto br
	}
	b4 = K
bs:
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	e3 = base.B2i32(D != K)
	if D != K {
		D = K
		goto bo
	}
	b5 = e3
	goto bq
br:
	b4 = aR
	goto bs
aB:
	m.StepsLeft = b - 1
	e6 = Fn4239(m, ag, p)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		g = c
		h = af
		i = ag
		j = p
		k = d
		l = e
		n = E
		o = 6
		goto a
	}
	aS = e6
	goto aC
aD:
	e9 = *(*int32)(unsafe.Add(a, uint32(aS+20)))
	*(*int32)(unsafe.Add(a, uint32(af))) = e9
	aT = c + 94
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	b6 = fa | 2
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(b6)
	aU = aT
	L = b6
	goto aE
aF:
	fc = m.G1
	if fc == 2 {
		goto bt
	}
	ah = c
	aW = e
	ai = d
bu:
	fk = m.G1
	if fk == 2 {
		goto bv
	}
	aX = 0
bw:
	fr = m.G1
	b7 = 0
	if base.B2i32(fr == b7)|base.B2i32(aX == b7) != 0 {
		goto bx
	}
by:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(aX == 1) != 0 {
		goto bz
	}
bA:
	fw = m.G1
	if fw == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fG = m.G1
	if fG == 1 {
		g = c
		h = aU
		i = L
		j = p
		k = d
		l = e
		n = E
		o = 7
		goto a
	}
	cb = ca
	goto aG
bt:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 12
	fg = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(aV)))
	fi = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	ah = fh
	aW = fi
	ai = fj
	goto bu
o:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = b9
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = ah
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = ai
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 12
	ca = 0
	goto n
bv:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	aX = fq
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn10561(m, ah)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		b9 = 0
		goto o
	}
	goto by
bz:
	m.StepsLeft = b - 1
	fu = Fn10565(m, ah, aW, ai)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	fv = m.G1
	if fv == b8 {
		b9 = b8
		goto o
	}
	goto bA
bB:
	ca = ai
	goto n
aH:
	fI = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	aj = base.B2i32(fI != 1)
	goto aI
aJ:
	if aj != 0 {
		a4 = aj
		goto f
	}
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	cd = base.B2i32(cc&1 == 0)
	if cc&1 == 0 {
		a4 = cd
		goto f
	}
	aZ = cd
	goto aK
aL:
	ce = 0
	fL = m.G1
	if fL == 2 {
		goto bC
	}
	ak = 16779683
	a1 = 25
	cf = ce
bD:
	fT = m.G1
	if fT == 2 {
		goto bE
	}
	cg = ce
bF:
	f0 = m.G1
	if f0 == 0 {
		goto bG
	}
	a2 = cf
bH:
	f2 = m.G1
	ch = 0
	if base.B2i32(f2 == ch)|base.B2i32(cg == ch) != 0 {
		goto bI
	}
	cj = ak
bJ:
	f5 = m.G1
	if f5 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gf = m.G1
	if gf == 1 {
		g = c
		h = aZ
		i = L
		j = p
		k = d
		l = e
		n = E
		o = 8
		goto a
	}
	al = ck
	goto aM
bC:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 12
	fP = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	fR = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	ak = fQ
	a1 = fR
	cf = fS
	goto bD
bL:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = ci
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ak
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a2
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 12
	ck = 0
	goto p
bE:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cg = fZ
	goto bF
bG:
	f1 = *(*int32)(unsafe.Add(a, _consts[9]))
	a2 = f1
	goto bH
bI:
	ci = 0
	m.StepsLeft = b - 1
	f3 = Fn9419(m, a2, ak, a1, ci)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bL
	}
	cj = f3
	goto bJ
bK:
	ck = cj
	goto p
aN:
	cl = 2
	m.StepsLeft = b - 1
	gh = Fn11047(m, cl, 2011, 20100475, cl, al, p)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		g = c
		h = al
		i = L
		j = p
		k = d
		l = e
		n = E
		o = 9
		goto a
	}
	cm = gh
	goto aO
aP:
	m.G0 = z + 16
	m.StepsLeft = b
	return c
H:
	gm = *(*int32)(unsafe.Add(a, _consts[36]))
	am = gm
	goto I
J:
	m.StepsLeft = b - 1
	Fn4959(m, am, 16954021, 0)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		g = am
		h = a5
		i = a6
		j = a7
		k = a8
		l = e
		n = a9
		o = 10
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	gs = *(*int32)(unsafe.Add(a, _consts[13]))
	if w == 0 {
		goto q
	}
	if w&3 != 0 {
		goto q
	}
	N = w + 4
b:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if an == 0 {
		goto bM
	}
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if gt&8220 != 0 {
		goto bN
	}
	cq = an
bO:
	cr = cq
bP:
	*(*int32)(unsafe.Add(a, uint32(z))) = cr
	ao = gs
	goto O
q:
	switch w {
	case 0:
		N = 20116356
		goto b
	default:
	case 2:
		goto bQ
	case 6:
		goto bR
	}
	if w&1 != 0 {
		goto bS
	}
	co = 20117852
bT:
	N = co
	goto b
bR:
	N = 20116352
	goto b
bQ:
	N = 20116348
	goto b
bS:
	co = 20116284
	goto bT
bM:
	cr = 0
	goto bP
bN:
	cp = an
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(cp+20)))
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if gu&8220 != 0 {
		cp = be
		goto bU
	}
	cq = be
	goto bO
P:
	m.StepsLeft = b - 1
	Fn4959(m, ao, 16996877, z)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		g = w
		h = ao
		i = ba
		j = bb
		k = bc
		l = e
		n = bd
		o = 11
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn5000(m, O, 16778438)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		g = ap
		h = aq
		i = ar
		j = as
		k = O
		l = e
		n = at
		o = 12
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4877(m *base.Module, l0 int32) int32 {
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
	aT = base.B2i32(J == 19357328)
	if J == 19357328 {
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
	Fn4999(m, W, 19357328)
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
	cn = *(*int32)(unsafe.Add(a, _consts[37]))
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
	a2 = base.B2i32(L == 19357328)
	if L == 19357328 {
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
	Fn4999(m, u, 19357328)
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
	cM = Fn5854(m, Z, 2818)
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
	c3 = Fn7322(m, v)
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
	if ab == 19357328 {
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
	Fn4999(m, aa, 19357328)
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
	du = Fn5854(m, ad, 2818)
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
	dL = Fn7322(m, B)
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
	if ae == 19357328 {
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
	Fn4999(m, C, 19357328)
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
	ec = Fn5854(m, ag, 2818)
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
	et = Fn7322(m, E)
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
	Fn5000(m, F, 16823659)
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
	Fn5000(m, ah, 16823659)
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
	Fn5000(m, ai, 16823659)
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
	Fn5000(m, aP, 16823659)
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
func Fn4932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cd, ce, cf, cg, ch, c, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, g, H, u, ak, ba, Q, D, R, S, y, bb, z, cu int32
	var cv, cw, cx, cy, cz, cA, d, cB, cC, bc, al, I, cD, bd, be, cE int32
	var bf, bg, am, aG, an, cF, T, cG, bh, aH, aI, aJ, cH, bi, cI, cJ int32
	var ao, aK, cK, bj, cL, aL, ap, cM, aq, bk, bl, bm, cN, bn, ar, aM int32
	var x, aN, v, cO, bo, cP, cQ, cR, cS, cT, bp, cU, cV, as, bq, cW int32
	var cX, cY, cZ, c0, c1, c2, br, c3, c4, aO, c5, bs, c6, c7, bt, c8 int32
	var c9, da, db, dc, dd, de, bu, df, dg, dh, bv, bw, di, A, dj, bx int32
	var by, bz, E, h, bA, B, bB, dk, bC, aP, J, dl, bD, dm, dn, bE int32
	var bF, bG, at, au, do, dp, dq, av, aQ, dr, ds, dt, aw, K, du, bH int32
	var dv, dw, ax, dx, dy, dz, aR, dA, L, U, V, W, X, Y, Z, aa int32
	var dB, dC, dD, aS, ab, ac, ay, e, ad, ae, af, dE, bI, bJ, bK, dF int32
	var bL, az, aA, dG, bM, dH, dI, dJ, dK, dL, bN, dM, dN, aB, bO, dO int32
	var dP, dQ, dR, dS, dT, dU, bP, dV, dW, aT, dX, bQ, dY, dZ, bR, d0 int32
	var d1, d2, d3, d4, d5, d6, bS, d7, d8, d9, bT, ea, i, eb, ec, aC int32
	var ed, ee, ef, bU, eg, bV, bW, bX, F, ag, C, bY, aU, N, bZ, eh int32
	var b0, aV, G, ei, b1, b2, ej, b3, b4, b5, aD, aW, aX, ek, aY, aZ int32
	var el, em, a0, en, ah, a1, aE, eo, ep, b6, a2, ai, eq, a3, er, es int32
	var et, eu, ev, O, ew, ex, ey, ez, eA, eB, a4, a5, a6, a7, aj, b7 int32
	var eC, eD, eE, eF, eG, eH, eI, b8, eJ, eK, a8, a9, eL, b9, eM, eN int32
	var ca, eO, eP, eQ, eR, eS, eT, eU, P, eV, eW, eX, cb, eY, aF, eZ int32
	var e0, e1, cc, e2, j, k, l, n, o, p, q, r, s, t, e3, e4 int32
	var e5, e6, e7, e8, f, e9, fa, fb int32
	w = 0
	cd = m.G1
	if cd == 2 {
		goto j
	}
	g = l0
	H = l1
	u = l2
	ak = l3
	ba = w
	Q = w
	D = w
	R = w
	S = w
	y = w
	bb = w
	z = w
k:
	cu = m.G1
	if cu == 2 {
		goto l
	}
	d = w
m:
	cB = m.G1
	if cB == 0 {
		goto n
	}
	al = ba
	I = bb
o:
	cD = m.G1
	if cD == 0 {
		goto p
	}
	am = al
	aG = Q
	an = R
q:
	cF = m.G1
	if cF == 0 {
		goto r
	}
	aI = aG
	aJ = S
s:
	cH = m.G1
	bi = 0
	if base.B2i32(cH == bi)|base.B2i32(d == bi) != 0 {
		goto t
	}
u:
	cJ = m.G1
	if cJ == 0 {
		goto v
	}
	ao = aI
	aK = aJ
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	ar = g
	aM = am
	x = D
	aN = an
	v = aK
y:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
	A = aN
A:
	dj = m.G1
	if dj == 0 {
		goto B
	}
	by = ar
	bz = ao
	E = z
C:
	h = by
	bA = aM
	B = bz
	bB = y
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = m.G1
	if dk == 0 {
		goto E
	}
	aP = bA
	J = bB
F:
	dl = m.G1
	if dl == 0 {
		goto G
	}
	at = aP
	au = J
H:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(d == 2) != 0 {
		goto I
	}
J:
	dq = m.G1
	if dq == 0 {
		aS = h
		ab = at
		ac = B
		ay = x
		e = A
		ad = v
		ae = au
		af = E
		goto c
	}
	av = at
	aQ = au
d:
	dr = m.G1
	if dr == 0 {
		goto K
	}
	aw = av
	K = aQ
L:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
	ax = aw
N:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(d == 4) != 0 {
		goto O
	}
	aR = ax
P:
	dA = m.G1
	if dA == 0 {
		goto Q
	}
	L = h
	U = aR
	V = B
	W = x
	X = A
	Y = v
	Z = K
	aa = E
b:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 5) != 0 {
		goto R
	}
S:
	dD = m.G1
	if dD == 0 {
		goto T
	}
	aS = L
	ab = U
	ac = V
	ay = W
	e = X
	ad = Y
	ae = Z
	af = aa
c:
	dE = m.G1
	if dE == 0 {
		goto U
	}
	az = aS
	aA = u
V:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(d == 6) != 0 {
		goto W
	}
	i = ay
X:
	eb = m.G1
	if eb == 0 {
		goto Y
	}
	aC = az
Z:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 7) != 0 {
		goto aa
	}
	bU = aC
ab:
	eg = m.G1
	if eg == 0 {
		goto ac
	}
	bW = bU
	bX = ac
	F = ad
	ag = af
ad:
	C = bW
	bY = aA
	aU = ab
	N = bX
	bZ = ae
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = m.G1
	if eh == 0 {
		goto af
	}
	aV = bY
	G = bZ
ag:
	ei = m.G1
	if ei == 0 {
		goto ah
	}
	aD = C
	aW = aV
	aX = aU
ai:
	ek = m.G1
	if ek == 0 {
		goto aj
	}
	aZ = aD
ak:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(d == 8) != 0 {
		goto al
	}
am:
	a0 = aZ
e:
	en = m.G1
	if en == 0 {
		goto an
	}
	ah = a0
	a1 = aW
	aE = aX
f:
	eo = m.G1
	if eo == 0 {
		goto ao
	}
	a2 = a1
	ai = aE
ap:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 9) != 0 {
		goto aq
	}
	aF = a2
ar:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(d == 10) != 0 {
		goto as
	}
	cc = aF
at:
	e2 = m.G1
	if e2 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 48
	ch = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	co = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = ci
	H = ct
	u = cj
	ak = ck
	ba = cl
	Q = cm
	D = cn
	R = co
	S = cp
	y = cq
	bb = cr
	z = cs
	goto k
a:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = t
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = s
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 48
	m.StepsLeft = b
	return 0
l:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	d = cA
	goto m
n:
	cC = m.G0
	bc = cC - 16
	m.G0 = bc
	al = base.B2i32(g == 0)
	I = bc
	goto o
p:
	if al != 0 {
		L = g
		U = al
		V = Q
		W = D
		X = R
		Y = S
		Z = y
		aa = z
		goto b
	}
	bd = g & 3
	if bd != 0 {
		L = g
		U = bd
		V = Q
		W = D
		X = R
		Y = S
		Z = y
		aa = z
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	cE = base.B2i32(be&31 != 12)
	if be&31 != 12 {
		L = g
		U = cE
		V = Q
		W = D
		X = R
		Y = S
		Z = y
		aa = z
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bg = bf & -2
	am = bf
	aG = bg
	an = bg
	goto q
r:
	T = aG
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = base.B2i32(T == 19357624)
	if T == 19357624 {
		ao = T
		aK = cG
		goto w
	}
	bh = T + 52
	aH = *(*int32)(unsafe.Add(a, uint32(bh)))
	if aH != 0 {
		T = aH
		goto av
	}
	aI = aH
	aJ = bh
	goto s
t:
	m.StepsLeft = b - 1
	Fn4999(m, an, 19357624)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		j = g
		k = u
		l = am
		n = aI
		o = D
		p = an
		q = aJ
		r = y
		s = z
		t = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bj = g + 20
	if am&1 == 0 {
		goto aw
	}
	aL = bj
ax:
	m.StepsLeft = b - 1
	ap = Fn3917(m, u, ak)
	a = m.M
	b = m.StepsLeft
	cM = base.B2i32(ap != 2)
	if ap != 2 {
		aS = aL
		ab = cM
		ac = ao
		ay = D
		e = ap
		ad = aK
		ae = y
		af = z
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(aq)))
	bl = 0
	bm = base.B2i32(bk&8192 == bl)
	if bm == bl {
		goto ay
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	bn = cN
az:
	ar = bn
	aM = bm
	x = aq
	aN = ap
	v = aq + 12
	goto y
aw:
	cL = *(*int32)(unsafe.Add(a, uint32(bj)))
	aL = cL
	goto ax
ay:
	bn = int32(uint32(bk)>>15) & 127
	goto az
z:
	bo = 0
	cP = m.G1
	if cP == 2 {
		goto aA
	}
	as = ar
	bq = bo
aB:
	cW = m.G1
	if cW == 2 {
		goto aC
	}
	br = bo
aD:
	c3 = m.G1
	if c3 == 0 {
		goto aE
	}
	aO = bq
aF:
	c5 = m.G1
	bs = 0
	if base.B2i32(c5 == bs)|base.B2i32(br == bs) != 0 {
		goto aG
	}
	bt = as
aH:
	c8 = m.G1
	if c8 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bw = 1
	di = m.G1
	if di == bw {
		j = ar
		k = u
		l = aM
		n = ao
		o = x
		p = aN
		q = v
		r = y
		s = z
		t = bw
		goto a
	}
	A = bv
	goto A
aA:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 8
	cT = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(bp)))
	cV = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	as = cU
	bq = cV
	goto aB
aJ:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = as
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aO
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 8
	bv = 0
	goto g
aC:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	br = c2
	goto aD
aE:
	c4 = *(*int32)(unsafe.Add(a, _consts[38]))
	aO = c4
	goto aF
aG:
	m.StepsLeft = b - 1
	c6 = Fn3887(m, aO, as)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aJ
	}
	bt = c6
	goto aH
aI:
	bv = bt
	goto g
B:
	bx = 0
	by = bx
	bz = bx
	E = x + 20
	goto C
E:
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	aP = bC & 8192
	J = bC
	goto F
G:
	if aP == 0 {
		goto aK
	}
	bE = base.B2i32(uint32(h) < uint32(int32(uint32(J)>>15)&127))
	if uint32(h) < uint32(int32(uint32(J)>>15)&127) {
		av = v
		aQ = bE
		goto d
	}
	bF = v
	bG = bE
aL:
	at = bF
	au = bG
	goto H
aK:
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	dm = base.B2i32(bD <= h)
	if bD <= h {
		bF = dm
		bG = J
		goto aL
	}
	dn = *(*int32)(unsafe.Add(a, uint32(E)))
	av = dn
	aQ = J
	goto d
I:
	m.StepsLeft = b - 1
	Fn3904(m, u, ak, A)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		j = h
		k = u
		l = at
		n = B
		o = x
		p = A
		q = v
		r = au
		s = E
		t = 2
		goto a
	}
	goto J
K:
	ds = *(*int32)(unsafe.Add(a, _consts[39]))
	dt = *(*int32)(unsafe.Add(a, uint32(av+B)))
	aw = dt
	K = ds
	goto L
M:
	bH = 0
	m.StepsLeft = b - 1
	dv = Fn10737(m, aw, K, bH, bH)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		j = h
		k = u
		l = aw
		n = B
		o = x
		p = A
		q = v
		r = K
		s = E
		t = 3
		goto a
	}
	ax = dv
	goto N
O:
	m.StepsLeft = b - 1
	dy = Fn3907(m, A, ax)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		j = h
		k = u
		l = ax
		n = B
		o = x
		p = A
		q = v
		r = K
		s = E
		t = 4
		goto a
	}
	aR = dy
	goto P
Q:
	h = h + 1
	bA = aR
	B = B + 4
	bB = K
	goto D
R:
	m.StepsLeft = b - 1
	Fn5000(m, L, 16778307)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		j = L
		k = u
		l = U
		n = V
		o = W
		p = X
		q = Y
		r = Z
		s = aa
		t = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = 0
	bK = base.B2i32(bI&8192 == bJ)
	if bK == bJ {
		goto aM
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bL = dF
aN:
	az = bL + 1
	aA = bK
	goto V
aM:
	bL = int32(uint32(bI)>>15) & 127
	goto aN
W:
	bM = 0
	dH = m.G1
	if dH == 2 {
		goto aO
	}
	aB = az
	bO = bM
aP:
	dO = m.G1
	if dO == 2 {
		goto aQ
	}
	bP = bM
aR:
	dV = m.G1
	if dV == 0 {
		goto aS
	}
	aT = bO
aT:
	dX = m.G1
	bQ = 0
	if base.B2i32(dX == bQ)|base.B2i32(bP == bQ) != 0 {
		goto aU
	}
	bR = aB
aV:
	d0 = m.G1
	if d0 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ea = m.G1
	if ea == 1 {
		j = az
		k = aA
		l = ab
		n = ac
		o = ay
		p = e
		q = ad
		r = ae
		s = af
		t = 6
		goto a
	}
	i = bT
	goto X
aO:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 8
	dL = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(bN)))
	dN = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	aB = dM
	bO = dN
	goto aP
aX:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aB
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aT
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	bT = 0
	goto h
aQ:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bP = dU
	goto aR
aS:
	dW = *(*int32)(unsafe.Add(a, _consts[38]))
	aT = dW
	goto aT
aU:
	m.StepsLeft = b - 1
	dY = Fn3887(m, aT, aB)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto aX
	}
	bR = dY
	goto aV
aW:
	bT = bR
	goto h
Y:
	ec = *(*int32)(unsafe.Add(a, uint32(H+8)))
	aC = ec
	goto Z
aa:
	m.StepsLeft = b - 1
	ee = Fn3907(m, i, aC)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		j = aC
		k = aA
		l = ab
		n = ac
		o = i
		p = e
		q = ad
		r = ae
		s = af
		t = 7
		goto a
	}
	bU = ee
	goto ab
ac:
	bV = 0
	bW = bV
	bX = bV
	F = e + 12
	ag = e + 20
	goto ad
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = b0 & 8192
	G = b0
	goto ag
ah:
	if aV == 0 {
		goto aY
	}
	b3 = base.B2i32(uint32(C) < uint32(int32(uint32(G)>>15)&127))
	if uint32(C) < uint32(int32(uint32(G)>>15)&127) {
		ah = C
		a1 = b3
		aE = F
		goto f
	}
	b4 = b3
	b5 = F
aZ:
	*(*int32)(unsafe.Add(a, uint32(H+8))) = i
	aD = base.B2i32(i == 0)
	aW = b4
	aX = b5
	goto ai
aY:
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	b2 = base.B2i32(b1 <= C)
	if b1 <= C {
		b4 = b2
		b5 = aU
		goto aZ
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = C
	a1 = b2
	aE = ej
	goto f
aj:
	if aD != 0 {
		a0 = aD
		goto e
	}
	aY = i & 3
	if aY != 0 {
		a0 = aY
		goto e
	}
	aZ = aY
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5526(m, H, i)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		j = aZ
		k = aW
		l = aX
		n = N
		o = i
		p = e
		q = F
		r = G
		s = ag
		t = 8
		goto a
	}
	goto am
an:
	m.G0 = I + 16
	m.StepsLeft = b
	return H
ao:
	ep = *(*int32)(unsafe.Add(a, uint32(aE+N)))
	b6 = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 0
	a2 = b6
	ai = ep
	goto ap
aq:
	a3 = 0
	er = m.G1
	if er == 2 {
		goto a0
	}
	a4 = 2397
	a5 = ai
	a6 = 2398
	a7 = a3
	aj = I
	b7 = a3
a1:
	eC = m.G1
	if eC == 2 {
		goto a2
	}
	b8 = a3
a3:
	eJ = m.G1
	if eJ == 0 {
		goto a4
	}
	a9 = b7
a5:
	eL = m.G1
	b9 = 0
	if base.B2i32(eL == b9)|base.B2i32(b8 == b9) != 0 {
		goto a6
	}
	ca = aj
a7:
	eO = m.G1
	if eO == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eY = m.G1
	if eY == 1 {
		j = ah
		k = a2
		l = ai
		n = N
		o = i
		p = e
		q = F
		r = G
		s = ag
		t = 9
		goto a
	}
	aF = cb
	goto ar
a0:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 24
	ev = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(O)))
	ex = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(O)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(O)+20))
	a4 = ew
	a5 = ex
	a6 = ey
	a7 = ez
	aj = eA
	b7 = eB
	goto a1
a9:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = 0
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(P))) = a4
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = a9
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 24
	cb = 0
	goto i
a2:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	b8 = eI
	goto a3
a4:
	eK = m.G0
	a8 = eK - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = aj
	a9 = a8
	goto a5
a6:
	m.StepsLeft = b - 1
	eM = Fn5170(m, a4, a5, a6, a7, aj)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		goto a9
	}
	ca = eM
	goto a7
a8:
	m.G0 = a9 + 16
	cb = ca
	goto i
as:
	m.StepsLeft = b - 1
	e0 = Fn3907(m, i, aF)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		j = ah
		k = aF
		l = ai
		n = N
		o = i
		p = e
		q = F
		r = G
		s = ag
		t = 10
		goto a
	}
	cc = e0
	goto at
au:
	C = ah + 1
	bY = cc
	aU = ai
	N = N + 4
	bZ = G
	goto ae
}
func Fn4988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bF = *(*int32)(unsafe.Add(a, _consts[41]))
	bG = 0
	c = bE
	ad = bF
	aq = bG
	ae = base.B2i32(bF == bG)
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
	G = 16916997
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
	Fn12405(m)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aK
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	bJ = Fn12568(m, G, 61)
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
	aX = *(*int32)(unsafe.Add(a, _consts[42]))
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
	dn = Fn12578(m, G, aY, aW)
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
	dG = Fn4993(m, at, I, H, J, a5)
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
	dM = Fn4993(m, aA, ai, aj, 256, 0)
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
	d8 = Fn12558(m, 16910534, d7, 4)
	a = m.M
	b = m.StepsLeft
	if d8 != 0 {
		m.StepsLeft = b - 1
		d9 = Fn12529(m, ak)
		a = m.M
		b = m.StepsLeft
		al = 0
		aF = d9
		goto a0
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 28
	be = 0
	goto e
a1:
	m.StepsLeft = b - 1
	eb = Fn12412(m, aD, aF)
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
	eg = Fn12515(m, X, ak)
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
	ek = Fn12347(m, X)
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
	bg = 16989525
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
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 4361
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
	eY = Fn9275(m, bi, bg, aI)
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
	bq = 16994554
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 4361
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
	fE = Fn9275(m, bs, bq, aN)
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
	fY = Fn12537(m, aQ, cv, g, d)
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
	f3 = Fn12526(m, d)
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
	f6 = *(*int32)(unsafe.Add(a, _consts[44]))
	aS = c + 32
	ao = f6
	goto ar
as:
	cy = 1
	m.StepsLeft = b - 1
	f8 = Fn12537(m, aS, cy, g, ao)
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
	gb = *(*int32)(unsafe.Add(a, _consts[45]))
	aT = c + 32
	ap = gb
	goto av
aw:
	cA = 1
	m.StepsLeft = b - 1
	gd = Fn12537(m, aT, cA, g, ap)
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
func Fn5112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ee, ef, eg, eh, ei, d, ej, ek, el, em, en, eo, ep, eq, er int32
	var es, et, eu, ev, ew, ex, aj, ak, W, b2, aX, aY, b3, aZ, a0, a1 int32
	var a2, b4, a3, a4, a5, ey, ez, eA, eB, eC, eD, eE, r, eF, eG, b5 int32
	var a6, s, eH, b6, X, b7, b8, b9, ca, cb, eI, al, am, eJ, an, eK int32
	var cc, Y, eL, eM, eN, eO, eP, ao, eQ, eR, eS, eT, ap, cd, ce, cf int32
	var eU, eV, eW, eX, eY, eZ, e0, cg, e1, e2, a7, ch, ci, cj, ck, cl int32
	var e3, aq, e4, cm, ar, cn, as, e5, co, e6, cp, cq, cr, cs, ct, e7 int32
	var a8, a9, e8, cu, ba, e9, fa, fb, fc, fd, fe, ff, fg, at, fh, fi int32
	var fj, fk, cv, fl, bb, fm, cw, n, t, cx, cy, au, cz, cA, cB, bc int32
	var z, cC, Z, cD, fn, A, cE, cF, cG, cH, cI, cJ, cK, k, av, bd int32
	var g, h, c, i, l, fo, cL, cM, cN, fp, be, bf, aw, cO, cP, cQ int32
	var cR, cS, bg, cT, cU, bh, cV, cW, bi, cX, cY, fq, bj, fr, cZ, c0 int32
	var ax, bk, aa, fs, c1, c2, bl, B, ft, ay, fu, fv, fw, fx, fy, az int32
	var fz, fA, fB, fC, aA, c3, bm, bn, fD, fE, fF, fG, fH, fI, fJ, ab int32
	var fK, fL, ac, fM, c4, fN, fO, C, fP, fQ, c5, fR, o, fS, fT, c6 int32
	var fU, fV, fW, fX, fY, fZ, f0, ad, f1, f2, aB, aC, aD, f3, f4, f5 int32
	var f6, f7, f8, aE, f9, ga, gb, c7, c8, gc, D, gd, c9, ge, gf, gg int32
	var gh, da, u, aF, ae, gi, db, dc, aG, gj, gk, gl, gm, gn, bo, gp int32
	var gq, gr, bp, dd, bq, gs, gt, gu, gv, gw, gx, gy, br, gz, gA, de int32
	var p, df, gB, dg, bs, bt, gC, bu, gD, dh, gE, gF, bv, gG, di, gH int32
	var dj, gI, gJ, dk, dl, gK, gL, gM, gN, gO, gP, bw, gQ, gR, gS, dm int32
	var gT, v, gU, gV, dn, bx, do, gW, dp, dq, dr, aH, j, ds, dt, E int32
	var F, gX, du, by, bz, bA, dv, dw, dx, dy, dz, aI, w, aJ, gY, dA int32
	var aK, G, gZ, bB, g0, g1, g2, g3, g4, bC, g5, g6, g7, x, bD, bE int32
	var g8, g9, ha, hb, hc, hd, he, bF, hf, dB, hg, hh, y, hi, bG, hj int32
	var bH, dC, dD, dE, dF, dG, dH, dI, dJ, aL, dK, hk, bI, hl, hm, dL int32
	var hn, ho, dM, dN, dO, dP, hp, hq, hr, hs, ht, hu, bJ, hv, hw, hx int32
	var dQ, hy, af, hz, bK, dR, aM, bL, bM, hA, hB, hC, hD, hE, hF, bN int32
	var hG, hH, hI, bO, ag, bP, hJ, hK, hL, hM, hN, hO, hP, dS, hQ, dT int32
	var bQ, hR, dU, hS, hT, hU, hV, hW, hX, hY, hZ, bR, h0, h1, h2, dV int32
	var h3, dW, h4, dX, dY, bS, bT, aN, bU, bV, h5, h6, h7, h8, h9, ia int32
	var bW, ib, ic, id, bX, ah, bY, ie, ig, ih, ii, ij, ik, il, dZ, im int32
	var d0, bZ, in, d1, io, ip, iq, ir, is, it, iu, iv, b0, iw, ix, iy int32
	var d2, iz, d3, aO, aP, ai, aQ, aR, aS, aT, aU, aV, iA, d4, iB, d5 int32
	var aW, iC, iD, q, iE, d6, iF, iG, b1, iH, d7, iI, d8, d9, ea, iJ int32
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, V, iK, iL int32
	var iM, iN, iO, iP, e, iQ, iR, iS int32
	var eb, ec, ed int64
	f = 0
	ee = m.G1
	if ee == 2 {
		goto t
	}
	aj = l0
	ak = l1
	W = l2
	b2 = f
	aX = f
	aY = f
	b3 = f
	aZ = f
	a0 = f
	a1 = f
	a2 = f
	b4 = f
	a3 = f
	a4 = f
	a5 = f
u:
	ey = m.G1
	if ey == 2 {
		goto v
	}
	r = f
w:
	eF = m.G1
	if eF == 0 {
		goto x
	}
	a6 = b2
	s = b4
y:
	eH = m.G1
	if eH == 0 {
		goto z
	}
	al = a6
	am = b3
A:
	eJ = m.G1
	if eJ == 0 {
		goto B
	}
	an = al
C:
	eK = m.G1
	cc = 0
	if base.B2i32(eK == cc)|base.B2i32(r == cc) != 0 {
		goto D
	}
E:
	cv = an
F:
	fl = m.G1
	if fl != 0 {
		goto G
	}
	bb = base.B2i32(W == 0)
H:
	fm = m.G1
	if fm == 0 {
		goto I
	}
	cw = aY
J:
	n = ak
	t = W
	cx = bb
	cy = aX
	au = cw
	cz = am
	cA = aZ
	cB = a0
	bc = a1
	z = a2
	cC = a3
	Z = a4
	cD = a5
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = m.G1
	if fn == 0 {
		goto L
	}
	k = cx
	av = cy
	bd = au
	g = cz
	h = cA
	c = cB
	i = cC
	l = cD
M:
	fo = m.G1
	if fo == 0 {
		goto N
	}
	ax = av
	bk = bd
	aa = bc
O:
	fs = m.G1
	if fs == 0 {
		goto P
	}
	bl = bk
	B = Z
Q:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(r == 1) != 0 {
		goto R
	}
	D = bl
S:
	gd = m.G1
	if gd == 0 {
		goto T
	}
	u = ax
	aF = aa
	ae = z
U:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(r == 2) != 0 {
		goto V
	}
	v = ae
W:
	gU = m.G1
	if gU == 0 {
		goto X
	}
	dp = D
	dq = h
	dr = aF
Y:
	aH = u
	j = dp
	ds = dq
	dt = dr
	E = v
	F = B
Z:
	gX = m.G1
	if gX == 0 {
		goto aa
	}
	aI = aH
	w = ds
	aJ = dt
ab:
	gY = m.G1
	if gY == 0 {
		goto ac
	}
	aK = k
	G = aI
ad:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(r == 3) != 0 {
		goto ae
	}
	af = c
af:
	hz = m.G1
	if hz == 0 {
		goto ag
	}
	aM = aK
	bL = aJ
	bM = i
ah:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(r == 4) != 0 {
		goto ai
	}
	dW = aM
aj:
	h4 = m.G1
	if h4 == 0 {
		goto ak
	}
	dY = dW
al:
	bS = dY
	bT = G
	aN = af
	bU = bL
	bV = bM
am:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(r == 5) != 0 {
		goto an
	}
	d3 = bS
ao:
	aO = d3
	aP = bT
	ai = j
	aQ = w
	aR = aN
	aS = bU
	aT = E
	aU = bV
	aV = F
c:
	iA = m.G1
	if iA == 0 {
		goto ap
	}
aq:
	iB = m.G1
	if iB != 0 {
		goto ar
	}
	d5 = ai << 2
as:
	aW = d5
at:
	iC = m.G1
	if iC != 0 {
		goto au
	}
	iD = *(*int32)(unsafe.Add(a, _consts[30]))
	if iD == 0 {
		goto av
	}
aw:
	if aj != 0 {
		goto ax
	}
	d8 = aW
ay:
	d9 = d8
az:
	ea = d9
aA:
	iJ = m.G1
	if iJ == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 60
	ei = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+8))
	el = *(*int32)(unsafe.Add(a, uint32(d)+12))
	em = *(*int32)(unsafe.Add(a, uint32(d)+16))
	en = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	er = *(*int32)(unsafe.Add(a, uint32(d)+36))
	es = *(*int32)(unsafe.Add(a, uint32(d)+40))
	et = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = ej
	ak = ex
	W = ek
	b2 = el
	aX = em
	aY = en
	b3 = eo
	aZ = ep
	a0 = eq
	a1 = er
	a2 = et
	b4 = es
	a3 = eu
	a4 = ev
	a5 = ew
	goto u
a:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = V
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = U
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 60
	m.StepsLeft = b
	return 0
v:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	r = eE
	goto w
x:
	eG = m.G0
	b5 = eG - 16
	m.G0 = b5
	a6 = base.B2i32(W != 1)
	s = b5
	goto y
z:
	if a6 != 0 {
		eI = *(*int32)(unsafe.Add(a, _consts[30]))
		al = eI
		am = 0
		goto A
	}
	b6 = 4
	X = *(*int32)(unsafe.Add(a, uint32(ak)))
	if X&1 != 0 {
		goto aC
	}
	b7 = 0
aD:
	if uint32(X) < 175 {
		goto aE
	}
	b8 = b7
aF:
	if 174 < uint32(X) {
		goto aG
	}
	b9 = X
aH:
	ca = 3
	if aj != 0 {
		goto aI
	}
	cb = 1
aJ:
	ea = b8 | b9<<(uint(ca)%32) | cb
	goto aA
aC:
	b7 = b6
	goto aD
aE:
	b8 = b6
	goto aF
aG:
	b9 = int32(uint32(X) >> 4)
	goto aH
aI:
	cb = ca
	goto aJ
B:
	if al != 0 {
		cv = al
		goto F
	}
	an = s + 8
	goto C
D:
	Y = 0
	eL = m.G1
	if eL == 2 {
		goto aK
	}
	ap = an
	cd = Y
	ce = Y
	cf = Y
aL:
	eU = m.G1
	if eU == 2 {
		goto aM
	}
	cg = Y
aN:
	e1 = m.G1
	if e1 == 0 {
		goto aO
	}
	cm = Y
	ar = cd
	cn = ce
	as = cf
aP:
	e5 = m.G1
	if e5 == 0 {
		goto aQ
	}
	a9 = cn
aR:
	e8 = m.G1
	cu = 0
	if base.B2i32(e8 == cu)|base.B2i32(cg == cu) != 0 {
		goto aS
	}
d:
	fa = m.G1
	if fa == 0 {
		goto aT
	}
e:
	fk = m.G1
	if fk == 1 {
		H = ak
		I = W
		J = an
		K = aX
		L = aY
		N = am
		O = aZ
		P = a0
		Q = a1
		R = a2
		S = a3
		T = a4
		U = a5
		V = 0
		goto a
	}
	goto E
aK:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 16
	eP = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	eR = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = eQ
	cd = eT
	ce = eR
	cf = eS
	goto aL
aU:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = ba
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 16
	goto e
aM:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cg = e0
	goto aN
aO:
	e2 = m.G0
	a7 = e2 - 16
	m.G0 = a7
	ch = *(*int32)(unsafe.Add(a, _consts[32]))
	ci = *(*int32)(unsafe.Add(a, _consts[30]))
	if ci != 0 {
		aq = ci
		goto f
	}
	m.StepsLeft = b - 1
	cj = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = cj
	ck = 0
	cl = *(*int32)(unsafe.Add(a, uint32(cj+28)))
	if cl == ck {
		aq = ck
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	aq = e3
f:
	e4 = *(*int32)(unsafe.Add(a, uint32(ch+44)))
	cm = base.B2i32(aq != e4)
	ar = a7
	cn = aq
	as = ch
	goto aP
aQ:
	if cm == 0 {
		goto aV
	}
	cq = *(*int32)(unsafe.Add(a, _consts[30]))
	if cq != 0 {
		a8 = cq
		goto g
	}
	m.StepsLeft = b - 1
	cr = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = cr
	cs = 0
	ct = *(*int32)(unsafe.Add(a, uint32(cr+28)))
	if ct == cs {
		a8 = cs
		goto g
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ct+12)))
	a8 = e7
g:
	a9 = a8
	goto aR
aV:
	co = as + 48
	e6 = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = e6 + 1
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	*(*int32)(unsafe.Add(a, uint32(ap))) = cp
	goto d
aS:
	ba = 0
	m.StepsLeft = b - 1
	Fn11339(m, a9, as, ba, ba, ap)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		goto aU
	}
	goto d
aT:
	m.G0 = ar + 16
	goto e
G:
	bb = cv
	goto H
I:
	if bb != 0 {
		aW = am
		goto at
	}
	cw = 0
	goto J
L:
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 174 < uint32(A) {
		goto aW
	}
	cE = A
aX:
	cF = 1
	cG = *(*int32)(unsafe.Add(a, _consts[46]))
	cH = 8
	cI = cG + cH
	cJ = au * 12
	cK = *(*int32)(unsafe.Add(a, uint32(cI+cJ+cH)))
	k = au
	av = cI
	bd = base.B2i32(cK == 0)
	g = A
	h = cG
	c = cK
	i = cE<<(uint(cF)%32) | (A|base.B2i32(uint32(A) < 175))&cF
	l = cJ
	goto M
aW:
	cE = int32(uint32(A) >> 4)
	goto aX
N:
	if bd != 0 {
		goto h
	}
	if c&1 != 0 {
		goto aY
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf <= be {
		bj = be
		goto i
	}
	if 174 < uint32(g) {
		goto aZ
	}
	aw = g
a0:
	cO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cP = 2
	cQ = cO + bf<<(uint(cP)%32)
	cR = 1
	cS = bf - cR
	bg = aw & cS
	cT = *(*int32)(unsafe.Add(a, uint32(cQ+bg<<(uint(cP)%32))))
	if aw != int32(uint32(cT)>>(uint(cR)%32)) {
		goto a1
	}
	cY = bg
a2:
	fq = *(*int32)(unsafe.Add(a, uint32(cO+cY<<2)))
	*(*int32)(unsafe.Add(a, uint32(s+12))) = fq
	bj = 1
i:
	if bj != 0 {
		fr = *(*int32)(unsafe.Add(a, uint32(s)+12))
		aO = k
		aP = av
		ai = fr
		aQ = h
		aR = c
		aS = bc
		aT = z
		aU = i
		aV = Z
		goto c
	}
h:
	cZ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = cZ
	bk = c0
	aa = base.B2i32(uint32(cZ) <= uint32(c0))
	goto O
aY:
	cL = int32(uint32(c) >> 1)
	cM = cL * 12
	cN = *(*int32)(unsafe.Add(a, uint32(cM+av+4)))
	fp = base.B2i32(i != cN)
	if i != cN {
		goto h
	}
	aO = k
	aP = fp
	ai = cL
	aQ = h
	aR = c
	aS = cM
	aT = z
	aU = i
	aV = Z
	goto c
aZ:
	aw = int32(uint32(g) >> 4)
	goto a0
a1:
	cU = bg
	bh = 1
	cV = cT
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cV&1 == 0 {
		bj = be
		goto i
	}
	cW = 1
	bi = (cU + bh) & cS
	cX = *(*int32)(unsafe.Add(a, uint32(cQ+bi<<2)))
	if aw != int32(uint32(cX)>>(uint(cW)%32)) {
		cU = bi
		bh = bh + cW
		cV = cX
		goto a3
	}
	cY = bi
	goto a2
P:
	if aa != 0 {
		c1 = 1
		c2 = ax << (uint(c1) % 32)
		bl = c2
		B = c2 | c1
		goto Q
	}
	aH = h
	j = bk
	ds = h
	dt = aa
	E = z
	F = Z
	goto Z
R:
	ay = 0
	fu = m.G1
	if fu == 2 {
		goto a4
	}
	aA = B
	c3 = ay
	bm = ay
	bn = ay
a5:
	fD = m.G1
	if fD == 2 {
		goto a6
	}
	ab = ay
a7:
	fK = m.G1
	if fK == 0 {
		goto a8
	}
	ac = c3
a9:
	fM = m.G1
	c4 = 0
	if base.B2i32(fM == c4)|base.B2i32(ab == c4) != 0 {
		goto ba
	}
	C = bm
bb:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(ab == 1) != 0 {
		goto bc
	}
	o = ac
bd:
	fS = m.G1
	fT = m.G1
	if fT != 0 {
		goto be
	}
	c6 = base.B2i32(o != -1)
bf:
	if base.B2i32(fS == 0)&c6 == 0 {
		goto bg
	}
bh:
	fX = m.G1
	if fX == 0 {
		goto bi
	}
bj:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(ab == 3) != 0 {
		goto bk
	}
	ad = o
bl:
	f1 = m.G1
	if f1 == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c8 = 1
	gc = m.G1
	if gc == c8 {
		H = n
		I = t
		J = k
		K = ax
		L = bl
		N = g
		O = h
		P = c
		Q = aa
		R = z
		S = i
		T = B
		U = l
		V = c8
		goto a
	}
	D = c7
	goto S
a4:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 16
	fy = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(az)))
	fA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(az)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = fz
	c3 = fC
	bm = fA
	bn = fB
	goto a5
b:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = aD
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bn
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 16
	c7 = 0
	goto j
a6:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	ab = fJ
	goto a7
a8:
	fL = *(*int32)(unsafe.Add(a, _consts[36]))
	ac = fL
	goto a9
ba:
	m.StepsLeft = b - 1
	fN = Fn5508(m, 12, aA, 8, ac)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		aB = ac
		aC = bm
		aD = 0
		goto b
	}
	C = fN
	goto bb
bc:
	m.StepsLeft = b - 1
	fQ = Fn12281(m, 0, C, 3, 34, -1, 0)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	fR = m.G1
	if fR == c5 {
		aB = ac
		aC = C
		aD = c5
		goto b
	}
	o = fQ
	goto bd
be:
	c6 = bn
	goto bf
bg:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(ab == 2) != 0 {
		goto bn
	}
bo:
	fW = m.G1
	if fW == 0 {
		goto bp
	}
	goto bh
bn:
	m.StepsLeft = b - 1
	Fn5507(m)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		aB = o
		aC = C
		aD = 2
		goto b
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	m.StepsLeft = b - 1
	Fn5773(m, o, C, 16885677)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o+4))) = aA
	goto bj
bk:
	m.StepsLeft = b - 1
	fZ = Fn5529(m, 0, o, 19358760)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		aB = o
		aC = C
		aD = 3
		goto b
	}
	ad = fZ
	goto bl
bm:
	f2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = f2 | 256
	m.StepsLeft = b - 1
	Fn5632(m, ad)
	a = m.M
	b = m.StepsLeft
	c7 = ad
	goto j
T:
	c9 = D + 20
	ge = *(*int32)(unsafe.Add(a, uint32(h)))
	gf = *(*int32)(unsafe.Add(a, _consts[36]))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if gg&1 != 0 {
		goto bq
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = gh
br:
	u = da
	aF = gf
	ae = ge
	goto U
bq:
	da = c9
	goto br
V:
	db = 12
	dc = 8
	aG = 0
	gj = m.G1
	if gj == 2 {
		goto bs
	}
	bp = aF
	dd = aG
	bq = aG
bt:
	gs = m.G1
	if gs == 2 {
		goto bu
	}
	br = aG
bv:
	gz = m.G1
	if gz == 0 {
		goto bw
	}
	p = dd
	df = aG
	ec = 0
bx:
	gB = m.G1
	if gB == 0 {
		goto by
	}
	bu = bq
bz:
	gD = m.G1
	dh = 0
	if base.B2i32(gD == dh)|base.B2i32(br == dh) != 0 {
		goto bA
	}
bB:
	gF = m.G1
	if gF == 0 {
		goto bC
	}
	bv = bu
bD:
	gG = m.G1
	if gG == 0 {
		goto bE
	}
	di = bv
bF:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(br == 1) != 0 {
		goto bG
	}
bH:
	gJ = m.G1
	if gJ == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gT = m.G1
	if gT == 1 {
		H = n
		I = t
		J = k
		K = u
		L = D
		N = g
		O = h
		P = c
		Q = aF
		R = ae
		S = i
		T = B
		U = l
		V = 2
		goto a
	}
	v = dm
	goto W
bs:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 12
	gn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bo)))
	gq = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bp = gp
	dd = gq
	bq = gr
	goto bt
l:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = dl
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bp
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = dk
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 12
	dm = 0
	goto k
bu:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	br = gy
	goto bv
bw:
	gA = m.G0
	de = gA - 16
	m.G0 = de
	eb = base.I64_extend_i32_u(db) * base.I64_extend_i32_u(ae)
	p = de
	df = base.I32_wrap_i64(int64(uint64(eb) >> 32))
	ec = eb
	goto bx
by:
	if df == 0 {
		goto bJ
	}
	bt = bq
bK:
	m.StepsLeft = b - 1
	gC = Fn5505(m)
	a = m.M
	b = m.StepsLeft
	if gC != 0 {
		di = bt
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(p))) = db
	bu = bt
	goto bz
bJ:
	dg = base.I32_wrap_i64(ec)
	bs = dg + dc
	if uint32(dg) <= uint32(bs) {
		bv = bs
		goto bD
	}
	bt = bs
	goto bK
bA:
	m.StepsLeft = b - 1
	Fn5506(m, bp, 16784132, p)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		dk = bu
		dl = 0
		goto l
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	m.G0 = p + 16
	dm = bv
	goto k
bG:
	m.StepsLeft = b - 1
	Fn5507(m)
	a = m.M
	b = m.StepsLeft
	dj = 1
	gI = m.G1
	if gI == dj {
		dk = di
		dl = dj
		goto l
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	gV = base.B2i32(v == 0)
	if v == 0 {
		bx = gV
		goto m
	}
	dn = base.B2i32(v == 0)
	if v == 0 {
		bx = dn
		goto m
	}
	base.MemoryCopy(m, u, h, v)
	bx = dn
m:
	do = u + 4
	*(*int32)(unsafe.Add(a, uint32(do))) = B
	*(*int32)(unsafe.Add(a, _consts[47])) = D
	*(*int32)(unsafe.Add(a, _consts[46])) = u
	gW = *(*int32)(unsafe.Add(a, uint32(u)))
	dp = gW
	dq = do
	dr = bx
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(aH))) = j + 1
	du = 8
	by = aH + du
	bz = by + j*12
	*(*int32)(unsafe.Add(a, uint32(bz))) = k
	bA = bz + du
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(bA))) = dv
	dw = bz + 4
	*(*int32)(unsafe.Add(a, uint32(dw))) = i
	if c != dv {
		aI = base.B2i32(c&1 == 0)
		w = by
		aJ = bA
		goto ab
	}
	dx = by + l + 8
	dy = 1
	dz = j<<(uint(dy)%32) | dy
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz
	aO = dz
	aP = dw
	ai = j
	aQ = dx
	aR = c
	aS = bA
	aT = E
	aU = i
	aV = F
	goto c
ac:
	if aI != 0 {
		bS = k
		bT = aI
		aN = c
		bU = aJ
		bV = i
		goto am
	}
	if k != 0 {
		goto bL
	}
	dA = 128
bM:
	aK = dA
	G = int32(uint32(c) >> 1)
	goto ad
bL:
	dA = 2
	goto bM
ae:
	bB = 0
	g0 = m.G1
	if g0 == 2 {
		goto bN
	}
	x = aK
	bD = bB
	bE = bB
bO:
	g8 = m.G1
	if g8 == 2 {
		goto bP
	}
	bF = bB
bQ:
	hf = m.G1
	dB = 0
	if base.B2i32(hf == dB)|base.B2i32(bF == dB) != 0 {
		goto bR
	}
	y = bE
bS:
	hi = m.G1
	if hi == 0 {
		goto bT
	}
	bG = bD
bU:
	hj = m.G1
	if hj == 0 {
		goto bV
	}
	aL = x
	dK = bG
bW:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(bF == 1) != 0 {
		goto bX
	}
	dL = aL
bY:
	hn = m.G1
	if hn == 0 {
		goto bZ
	}
n:
	ho = m.G1
	if ho == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hy = m.G1
	if hy == 1 {
		H = n
		I = t
		J = aK
		K = G
		L = j
		N = g
		O = w
		P = c
		Q = aJ
		R = E
		S = i
		T = F
		U = l
		V = 3
		goto a
	}
	af = dQ
	goto af
bN:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 12
	g4 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	g6 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	x = g5
	bD = g7
	bE = g6
	goto bO
p:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = dP
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dM
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = dO
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 12
	dQ = 0
	goto o
bP:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	bF = he
	goto bQ
bR:
	m.StepsLeft = b - 1
	hg = Fn5695(m, 16)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		dM = x
		dN = bD
		dO = bE
		dP = 0
		goto p
	}
	y = hg
	goto bS
bT:
	ed = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ed
	*(*int64)(unsafe.Add(a, uint32(y))) = ed
	bG = base.B2i32(x <= 0)
	goto bU
bV:
	if bG != 0 {
		goto n
	}
	bH = 2
	dC = 3
	dD = int32(uint32(x) >> (uint(dC) % 32))
	dE = dD | int32(uint32(int32(uint32(x)>>(uint(bH)%32))|x|dD)>>(uint(bH)%32))
	dF = 4
	dG = dE | int32(uint32(dE)>>(uint(dF)%32))
	dH = dG | int32(uint32(dG)>>8)
	dI = int32(uint32(dH) >> 16)
	dJ = (dH|dI)<<(uint(bH)%32) + dF
	*(*int32)(unsafe.Add(a, uint32(y))) = dJ
	aL = dJ << (uint(dC) % 32)
	dK = dI
	goto bW
bX:
	bI = 1
	m.StepsLeft = b - 1
	hl = Fn5534(m, bI, aL)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == bI {
		dM = aL
		dN = dK
		dO = y
		dP = bI
		goto p
	}
	dL = hl
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = dL
	goto n
b0:
	dQ = y
	goto o
ag:
	bK = *(*int32)(unsafe.Add(a, uint32(w+G*12+4)))
	dR = bK & 1
	aM = dR | bK<<3 | 10
	bL = dR
	bM = bK
	goto ah
ai:
	hB = m.G1
	if hB == 2 {
		goto b1
	}
	bO = af
	ag = aM
	bP = G
b2:
	hJ = m.G1
	if hJ == 2 {
		goto b3
	}
	dS = 0
b4:
	hQ = m.G1
	if hQ == 0 {
		goto b5
	}
	bQ = ag
b6:
	hR = m.G1
	dU = 0
	if base.B2i32(hR == dU)|base.B2i32(dS == dU) != 0 {
		goto b7
	}
b8:
	hT = m.G1
	if hT == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h3 = m.G1
	if h3 == 1 {
		H = n
		I = t
		J = aM
		K = G
		L = j
		N = g
		O = w
		P = af
		Q = bL
		R = E
		S = bM
		T = F
		U = l
		V = 4
		goto a
	}
	dW = dV
	goto aj
b1:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 12
	hF = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(bN)))
	hH = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	bO = hG
	ag = hH
	bP = hI
	goto b2
ca:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = 0
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bO
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = bP
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 12
	dV = 0
	goto q
b3:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	dS = hP
	goto b4
b5:
	if 174 < uint32(ag) {
		goto cb
	}
	dT = ag
cc:
	bQ = dT
	goto b6
cb:
	dT = int32(uint32(ag) >> 4)
	goto cc
b7:
	m.StepsLeft = b - 1
	Fn9904(m, bO, bQ, bP)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		goto ca
	}
	goto b8
b9:
	dV = 1
	goto q
ak:
	dX = w + l + 8
	*(*int32)(unsafe.Add(a, uint32(dX))) = af
	dY = dX
	goto al
an:
	h6 = m.G1
	if h6 == 2 {
		goto cd
	}
	bX = aN
	ah = g
	bY = j
ce:
	ie = m.G1
	if ie == 2 {
		goto cf
	}
	dZ = 0
cg:
	im = m.G1
	if im == 0 {
		goto ch
	}
	bZ = ah
ci:
	in = m.G1
	d1 = 0
	if base.B2i32(in == d1)|base.B2i32(dZ == d1) != 0 {
		goto cj
	}
ck:
	ip = m.G1
	if ip == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iz = m.G1
	if iz == 1 {
		H = n
		I = t
		J = bS
		K = bT
		L = j
		N = g
		O = w
		P = aN
		Q = bU
		R = E
		S = bV
		T = F
		U = l
		V = 5
		goto a
	}
	d3 = d2
	goto ao
cd:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 12
	ia = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(bW)))
	ic = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	id = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	bX = ib
	ah = ic
	bY = id
	goto ce
cm:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = 0
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = bX
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bY
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 12
	d2 = 0
	goto r
cf:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	dZ = il
	goto cg
ch:
	if 174 < uint32(ah) {
		goto cn
	}
	d0 = ah
co:
	bZ = d0
	goto ci
cn:
	d0 = int32(uint32(ah) >> 4)
	goto co
cj:
	m.StepsLeft = b - 1
	Fn9904(m, bX, bZ, bY)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		goto cm
	}
	goto ck
cl:
	d2 = 1
	goto r
ap:
	d4 = t - 1
	if d4 != 0 {
		n = n + 4
		t = d4
		cx = aO
		cy = aP
		au = ai
		cz = g
		cA = aQ
		cB = aR
		bc = aS
		z = aT
		cC = aU
		Z = aV
		cD = l
		goto K
	}
	goto aq
ar:
	d5 = g
	goto as
au:
	d9 = aW
	goto az
av:
	q = *(*int32)(unsafe.Add(a, _consts[32]))
	iE = *(*int32)(unsafe.Add(a, uint32(q+184)))
	d6 = *(*int32)(unsafe.Add(a, uint32(q+44)))
	if iE != d6 {
		goto s
	}
	iF = *(*int32)(unsafe.Add(a, uint32(q+188)))
	iG = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if iF != iG {
		goto s
	}
	m.StepsLeft = b - 1
	Fn9966(m, q, d6)
	a = m.M
	b = m.StepsLeft
s:
	b1 = q + 48
	iH = *(*int32)(unsafe.Add(a, uint32(b1)))
	d7 = iH - 1
	*(*int32)(unsafe.Add(a, uint32(b1))) = d7
	*(*int32)(unsafe.Add(a, uint32(s+8))) = d7
	iI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if iI == 0 {
		goto cp
	}
cq:
	goto aw
cp:
	*(*int32)(unsafe.Add(a, uint32(q+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, q+40)
	a = m.M
	b = m.StepsLeft
	goto cq
ax:
	d8 = aW | 2
	goto ay
aB:
	m.G0 = s + 16
	m.StepsLeft = b
	return ea
}
func Fn5412(m *base.Module, l0 int32, l1 int32) int32 {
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
	var bz, I, bA, bB, cV, cW, cX, ha, hb, hc, hd, he, hf, hg, cY, hh int32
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
	dX = *(*int32)(unsafe.Add(a, _consts[48]))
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
	d0 = Fn9860(m, 16857283, 7)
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
	*(*int32)(unsafe.Add(a, _consts[48])) = a9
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
	em = Fn10752(m, at, bb, bc, bd, be, b5)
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
	eT = Fn7537(m, D, 5, 16861417, 3377)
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
	fg = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	d = ff
	ck = fi
	cl = fh
	Y = fg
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
	fu = Fn4484(m, d)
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
	m.StepsLeft = b - 1
	aB = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	if aB == h {
		E = d
		O = aB
		P = h
		Q = Y
		goto d
	}
	m.StepsLeft = b - 1
	cq = Fn4546(m)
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
	fz = Fn9409(m, d)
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
	fC = Fn4491(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fD = Fn4491(m, Z)
	a = m.M
	b = m.StepsLeft
	aC = fD
	aD = fC
	goto br
bs:
	m.StepsLeft = b - 1
	fF = Fn9434(m, d, aD, aC)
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
	fI = Fn5318(m, E)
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
	fL = Fn9441(m, aE)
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
	f5 = Fn4484(m, i)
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
	gu = Fn4480(m, br)
	a = m.M
	b = m.StepsLeft
	bs = gu
	bt = gt
	goto bI
bJ:
	m.StepsLeft = b - 1
	gw = Fn9419(m, bt, aM, bq, bs)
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
	gN = Fn4484(m, i)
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
	bA = 1
	bB = G
	cV = aT
	cW = aT
	cX = aT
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
	bA = g4
	bB = g5
	cV = g6
	cW = g7
	cX = g8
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
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bB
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
		aW = base.B2i32(bA == 0)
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
	hp = Fn4527(m, B, I, bB)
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
	hN = Fn4527(m, g, F, G)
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
	ic = Fn9388(m, bW, a4, bU, bV)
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
func Fn5477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, dm, dn, do, dp, dq, p, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, L, q, d, aj, ak, bO, aR, bP, bQ, D, dB, dC, dD, dE, dF int32
	var dG, dH, e, dI, dJ, aS, dK, E, al, o, dL, bR, bS, bT, am, dM int32
	var dN, dO, dP, dQ, aT, dR, dS, dT, aU, bU, aV, dU, dV, dW, dX, dY int32
	var dZ, d0, aW, d1, d2, bV, v, bW, d3, bX, aX, aY, d4, aZ, d5, bY int32
	var d6, d7, a0, d8, bZ, d9, b0, ea, eb, b1, b2, ec, ed, ee, ef, eg int32
	var eh, a1, ei, ej, ek, b3, el, F, em, an, en, b4, b5, ao, eo, N int32
	var ep, eq, er, es, et, w, eu, ev, ew, ex, ey, ez, eA, a2, O, a3 int32
	var b6, b7, ap, aq, eB, eC, eD, eE, eF, eG, eH, ar, eI, eJ, b8, as int32
	var at, eK, eL, au, eM, b9, ca, eN, eO, P, eP, cb, av, eQ, cc, eR int32
	var cd, eS, x, eT, ce, eU, cf, a4, a5, eV, eW, eX, a6, eY, a7, a8 int32
	var a9, ba, bb, eZ, e0, e1, e2, e3, e4, y, e5, e6, e7, cg, ch, e8 int32
	var ci, cj, c, aw, e9, bc, ck, Q, ax, fa, cl, fb, fc, fd, bd, fe int32
	var cm, ff, cn, r, co, be, z, fg, cp, bf, s, fh, cq, fi, fj, R int32
	var fk, cr, fl, fm, fn, bg, fo, ay, fp, bh, fq, fr, fs, ft, fu, S int32
	var fv, fw, fx, fy, fz, az, bi, bj, bk, bl, fA, fB, fC, fD, fE, fF int32
	var fG, fH, cs, ct, fI, fJ, cu, fK, fL, fM, fN, fO, fP, fQ, T, fR int32
	var fS, fT, cv, fU, bm, fV, aA, fW, bn, fX, fY, fZ, f0, f1, cw, f2 int32
	var f3, aB, cx, f4, f5, f6, f7, f8, f9, ga, cy, gb, cz, A, cA, gc int32
	var gd, ge, cB, gf, gg, bo, gh, cC, gi, gj, gk, gl, gm, gn, gp, cD int32
	var gq, gr, gs, cE, gt, cF, gu, gv, cG, bp, aC, gw, aD, gx, gy, gz int32
	var gA, gB, aE, gC, gD, gE, gF, f, cH, cI, U, gG, gH, gI, gJ, gK int32
	var gL, gM, G, gN, gO, cJ, cK, aF, bq, gP, cL, br, gQ, cM, gR, gS int32
	var t, gT, aG, gU, aH, cN, cO, V, bs, gV, gW, cP, gX, W, gY, gZ int32
	var g0, aI, aJ, g1, g2, g3, cQ, B, H, I, J, g4, g5, g6, aK, g7 int32
	var g8, g9, cR, ha, X, Y, Z, aa, ab, hb, hc, hd, he, hf, hg, aL int32
	var hh, hi, hj, cS, hk, ac, hl, hm, cT, bt, hn, ho, hp, ad, hq, cU int32
	var aM, cV, hr, hs, cW, ae, cX, bu, cY, bv, ht, bw, hu, hv, hw, bx int32
	var hx, cZ, aN, c0, K, c1, hy, hz, hA, af, ag, hB, hC, hD, hE, hF int32
	var hG, c2, hH, hI, by, bz, hJ, hK, hL, hM, hN, hO, hP, hQ, c3, hR int32
	var hS, hT, hU, hV, hW, hX, c4, hY, hZ, h0, h1, h2, c5, bA, c6, c7 int32
	var c8, bB, c9, bC, aO, h3, bD, h4, h5, h6, h7, h8, bE, h9, bF, da int32
	var ia, db, ib, aP, ah, ai, ic, dc, id, ie, ig, ih, ii, ij, ik, il int32
	var bG, im, in, io, aQ, bH, bI, ip, iq, ir, is, it, iu, iv, bJ, iw int32
	var dd, ix, iy, bK, iz, de, iA, iB, df, dg, iC, iD, iE, iF, iG, iH int32
	var bL, iI, iJ, iK, iL, iM, iN, iO, bM, iP, bN, dh, iQ, di, iR, dj int32
	var g, h, i, j, k, l, n, iS, iT, iU, iV, iW, iX, u, iY, iZ int32
	var i0 int32
	var dk, dl int64
	C = 0
	dm = m.G1
	if dm == 2 {
		goto r
	}
	L = l0
	q = l1
	d = l2
	aj = l3
	ak = l4
	bO = C
	aR = C
	bP = C
	bQ = C
	D = C
s:
	dB = m.G1
	if dB == 2 {
		goto t
	}
	e = C
u:
	dI = m.G1
	if dI == 0 {
		goto v
	}
	E = bO
	al = bP
	o = bQ
w:
	dL = m.G1
	bR = 0
	if base.B2i32(dL == bR)|base.B2i32(e == bR) != 0 {
		goto x
	}
	F = aR
y:
	em = m.G1
	if em != 0 {
		goto z
	}
	an = base.B2i32(1023 < F)
A:
	en = m.G1
	if en == 0 {
		goto B
	}
	ao = E
C:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	ci = F
E:
	cj = ao
	c = ci
	aw = an
F:
	e9 = m.G1
	if e9 == 0 {
		goto G
	}
	Q = L
	ax = cj
H:
	fa = m.G1
	if Q != 0 {
		goto I
	}
	cl = 1
J:
	if cl != 0 {
		goto K
	}
	cm = D
L:
	ff = m.G1
	if ff == 0 {
		goto M
	}
	cn = ax
	r = cm
N:
	co = Q
	be = cn
	z = aw
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = m.G1
	if fg == 0 {
		goto P
	}
	bf = co
	s = be
Q:
	fh = m.G1
	if fh == 0 {
		goto R
	}
	R = bf
S:
	fk = m.G1
	if R != 0 {
		goto T
	}
	cr = 1
U:
	if cr != 0 {
		goto V
	}
	ay = R
W:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
	bm = ay
Y:
	fV = m.G1
	if fV == 0 {
		goto Z
	}
	aA = bm
aa:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	cF = aA
ac:
	gu = m.G1
	if gu == 0 {
		goto ad
	}
	cG = s
ae:
	bp = cF
	aC = cG
af:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
	ac = aC
ah:
	hl = m.G1
	if hl == 0 {
		goto ai
	}
	bt = bp
aj:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
	ad = ac
al:
	hq = m.G1
	if hq == 0 {
		goto am
	}
	bu = bt
	cY = ad
	bv = z
an:
	ht = m.G1
	if ht != 0 {
		goto ao
	}
	bw = c + 28
ap:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
	bx = r
ar:
	hx = m.G1
	if hx != 0 {
		goto as
	}
	cZ = q
at:
	aN = cZ
	c0 = d
	K = bw
	c1 = bv
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = m.G1
	if hy == 0 {
		goto av
	}
	af = c0
	ag = c1
aw:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(e == 9) != 0 {
		goto ax
	}
ay:
	h2 = m.G1
	if h2 == 0 {
		goto az
	}
	c6 = aN
	c7 = K
aA:
	c8 = c6
	bB = af
	c9 = c7
	bC = ag
	aO = bx
aB:
	h3 = m.G1
	if h3 != 0 {
		goto aC
	}
	bD = base.B2i32(0 <= aO)
aD:
	h4 = m.G1
	if h4 == 0 {
		goto aE
	}
	aP = bD
	ah = c9
	ai = c
aF:
	ic = m.G1
	if aP != 0 {
		goto aG
	}
	dc = 1
aH:
	if dc != 0 {
		goto aI
	}
aJ:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 11) != 0 {
		goto aK
	}
aL:
	iM = m.G1
	if iM == 0 {
		goto aM
	}
aN:
	iN = m.G1
	if iN == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 40
	dq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	ds = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(p)+12))
	du = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(p)+24))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+28))
	dy = *(*int32)(unsafe.Add(a, uint32(p)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(p)+36))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	L = dr
	q = dA
	d = ds
	aj = dt
	ak = du
	bO = dv
	aR = dw
	bP = dx
	bQ = dy
	D = dz
	goto s
a:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = n
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = l
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 40
	m.StepsLeft = b
	return 0
t:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	e = dH
	goto u
v:
	dJ = m.G0
	aS = dJ - 16
	m.G0 = aS
	dK = *(*int32)(unsafe.Add(a, _consts[12]))
	E = aS
	al = dK
	o = aS
	goto w
x:
	bS = 12
	bT = 20
	am = 0
	dM = m.G1
	if dM == 2 {
		goto aP
	}
	aU = al
	bU = am
	aV = am
aQ:
	dU = m.G1
	if dU == 2 {
		goto aR
	}
	aW = am
aS:
	d1 = m.G1
	if d1 == 0 {
		goto aT
	}
	v = bU
	bW = am
	dl = 0
aU:
	d3 = m.G1
	if d3 == 0 {
		goto aV
	}
	aZ = aV
aW:
	d5 = m.G1
	bY = 0
	if base.B2i32(d5 == bY)|base.B2i32(aW == bY) != 0 {
		goto aX
	}
aY:
	d7 = m.G1
	if d7 == 0 {
		goto aZ
	}
	a0 = aZ
a0:
	d8 = m.G1
	if d8 == 0 {
		goto a1
	}
	bZ = a0
a2:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aW == 1) != 0 {
		goto a3
	}
a4:
	eb = m.G1
	if eb == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	el = m.G1
	if el == 1 {
		g = L
		h = d
		i = E
		j = aR
		k = al
		l = D
		n = 0
		goto a
	}
	F = b3
	goto y
aP:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 12
	dQ = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(aT)))
	dS = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = dR
	bU = dS
	aV = dT
	goto aQ
f:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = b2
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aU
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = b1
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	b3 = 0
	goto e
aR:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aW = d0
	goto aS
aT:
	d2 = m.G0
	bV = d2 - 16
	m.G0 = bV
	dk = base.I64_extend_i32_u(q) * base.I64_extend_i32_u(bS)
	v = bV
	bW = base.I32_wrap_i64(int64(uint64(dk) >> 32))
	dl = dk
	goto aU
aV:
	if bW == 0 {
		goto a6
	}
	aY = aV
a7:
	m.StepsLeft = b - 1
	d4 = Fn5505(m)
	a = m.M
	b = m.StepsLeft
	if d4 != 0 {
		bZ = aY
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	aZ = aY
	goto aW
a6:
	bX = base.I32_wrap_i64(dl)
	aX = bX + bT
	if uint32(bX) <= uint32(aX) {
		a0 = aX
		goto a0
	}
	aY = aX
	goto a7
aX:
	m.StepsLeft = b - 1
	Fn5506(m, aU, 16784132, v)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		b1 = aZ
		b2 = 0
		goto f
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.G0 = v + 16
	b3 = a0
	goto e
a3:
	m.StepsLeft = b - 1
	Fn5507(m)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	ea = m.G1
	if ea == b0 {
		b1 = bZ
		b2 = b0
		goto f
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	an = al
	goto A
B:
	if an != 0 {
		ao = o + 8
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	b4 = (F + 15) & -16
	b5 = E - b4
	m.G0 = b5
	cj = E
	c = b5
	aw = b4
	goto F
D:
	N = 0
	ep = m.G1
	if ep == 2 {
		goto a8
	}
	a2 = ao
	O = F
	a3 = 1
	b6 = N
	b7 = N
	ap = N
	aq = N
a9:
	eB = m.G1
	if eB == 2 {
		goto ba
	}
	ar = N
bb:
	eI = m.G1
	if eI == 0 {
		goto bc
	}
	as = b6
	at = b7
bd:
	eK = m.G1
	if eK == 0 {
		goto be
	}
	au = a2
bf:
	eM = m.G1
	b9 = 0
	if base.B2i32(eM == b9)|base.B2i32(ar == b9) != 0 {
		goto bg
	}
bh:
	eO = m.G1
	if eO == 0 {
		goto bi
	}
	P = au
bj:
	eP = m.G1
	if eP == 0 {
		goto bk
	}
	av = as
bl:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(ar == 1) != 0 {
		goto bm
	}
	x = av
bn:
	eT = m.G1
	if eT == 0 {
		goto bo
	}
	a4 = ap
	a5 = aq
bp:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(ar == 2) != 0 {
		goto bq
	}
	a6 = P
br:
	eY = m.G1
	if eY == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ch = 1
	e8 = m.G1
	if e8 == ch {
		g = L
		h = d
		i = ao
		j = F
		k = an
		l = D
		n = ch
		goto a
	}
	ci = cg
	goto E
a8:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 28
	et = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(w)))
	ev = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(w)+24))
	eA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a2 = eu
	O = eA
	a3 = ev
	b6 = ew
	b7 = ex
	ap = ey
	aq = ez
	goto a9
d:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = bb
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = ba
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 28
	cg = 0
	goto g
ba:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	ar = eH
	goto bb
bc:
	eJ = m.G0
	b8 = eJ - 16
	m.G0 = b8
	as = base.B2i32(0 <= O)
	at = b8
	goto bd
be:
	if as != 0 {
		P = a2
		goto bj
	}
	eL = *(*int32)(unsafe.Add(a, _consts[12]))
	au = eL
	goto bf
bg:
	ca = 0
	m.StepsLeft = b - 1
	Fn4959(m, au, 16967202, ca)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		a7 = au
		a8 = as
		a9 = ap
		ba = aq
		bb = ca
		goto d
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.StepsLeft = b - 1
	cb = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cb
	av = cb
	goto bl
bm:
	cc = 0
	m.StepsLeft = b - 1
	eR = Fn5518(m, av, cc, 32794, 1610612736, cc, 16)
	a = m.M
	b = m.StepsLeft
	cd = 1
	eS = m.G1
	if eS == cd {
		a7 = P
		a8 = av
		a9 = ap
		ba = aq
		bb = cd
		goto d
	}
	x = eR
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5528(m, x)
	a = m.M
	b = m.StepsLeft
	ce = x + 12
	eU = 0
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(eU)
	cf = x + 4
	*(*int64)(unsafe.Add(a, uint32(cf))) = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = x
	a4 = ce
	a5 = cf
	goto bp
bq:
	m.StepsLeft = b - 1
	eW = Fn5695(m, O)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		a7 = P
		a8 = x
		a9 = a4
		ba = a5
		bb = 2
		goto d
	}
	a6 = eW
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(x+8))) = O
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(a3)
	m.G0 = at + 16
	cg = a6
	goto g
G:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aj
	*(*int32)(unsafe.Add(a, uint32(c+4))) = q
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bc
	ck = c + 12
	*(*int32)(unsafe.Add(a, uint32(ck))) = L
	Q = base.B2i32(bc < q)
	ax = ck
	goto H
I:
	cl = fa
	goto J
K:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 2) != 0 {
		goto bt
	}
	bd = D
bu:
	fe = m.G1
	if fe == 0 {
		c8 = Q
		bB = d
		c9 = ax
		bC = aw
		aO = bd
		goto aB
	}
	cm = bd
	goto L
bt:
	m.StepsLeft = b - 1
	fc = Fn10065(m, 2725, c, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		g = Q
		h = d
		i = ax
		j = c
		k = aw
		l = D
		n = 2
		goto a
	}
	bd = fc
	goto bu
M:
	cn = 0
	r = c + 20
	goto N
P:
	cp = *(*int32)(unsafe.Add(a, uint32(d+be<<2)))
	bf = base.B2i32(cp == 0)
	s = cp
	goto Q
R:
	if bf != 0 {
		goto h
	}
	if s&3 != 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	fi = base.B2i32(cq&31 == 5)
	if cq&31 == 5 {
		bp = fi
		aC = s
		goto af
	}
h:
	fj = *(*int32)(unsafe.Add(a, _consts[48]))
	R = fj
	goto S
T:
	cr = fk
	goto U
V:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(e == 3) != 0 {
		goto bv
	}
	bg = R
bw:
	fo = m.G1
	if fo == 0 {
		goto bx
	}
by:
	ay = bg
	goto W
bv:
	m.StepsLeft = b - 1
	fm = Fn9860(m, 16857283, 7)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		g = R
		h = d
		i = s
		j = c
		k = z
		l = r
		n = 3
		goto a
	}
	bg = fm
	goto bw
bx:
	*(*int32)(unsafe.Add(a, _consts[48])) = bg
	goto by
X:
	bh = 0
	fq = m.G1
	if fq == 2 {
		goto bz
	}
	az = s
	bi = ay
	bj = bh
	bk = bh
	bl = s
bA:
	fA = m.G1
	fB = m.G1
	if fB == 2 {
		goto bB
	}
	cs = bh
bC:
	if base.B2i32(fA == 0)|base.B2i32(cs == 0) != 0 {
		goto bD
	}
	cu = az
bE:
	fK = m.G1
	if fK == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fU = m.G1
	if fU == 1 {
		g = ay
		h = d
		i = s
		j = c
		k = z
		l = r
		n = 4
		goto a
	}
	bm = cv
	goto Y
bz:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 20
	fu = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(S)))
	fw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(S)+16))
	az = fv
	bi = fw
	bj = fx
	bk = fy
	bl = fz
	goto bA
bG:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = ct
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = az
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bl
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 20
	cv = 0
	goto i
bB:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	cs = fH
	goto bC
bD:
	ct = 0
	m.StepsLeft = b - 1
	fI = Fn10752(m, az, bi, bj, bk, bl, ct)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto bG
	}
	cu = fI
	goto bE
bF:
	cv = cu
	goto i
Z:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bm
	aA = o + 12
	goto aa
ab:
	bn = 0
	fX = m.G1
	if fX == 2 {
		goto bH
	}
	aB = aA
	cx = bn
bI:
	f4 = m.G1
	if f4 == 2 {
		goto bJ
	}
	cy = bn
bK:
	gb = m.G1
	if gb == 0 {
		goto bL
	}
	A = cx
	cA = bn
bM:
	gc = m.G1
	if gc == 0 {
		goto bN
	}
bO:
	ge = m.G1
	cB = 0
	if base.B2i32(ge == cB)|base.B2i32(cy == cB) != 0 {
		goto bP
	}
	bo = A
bQ:
	gh = m.G1
	if gh == 0 {
		goto bR
	}
bS:
	cC = bo
bT:
	gi = m.G1
	if gi == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gt = m.G1
	if gt == 1 {
		g = aA
		h = d
		i = s
		j = c
		k = z
		l = r
		n = 5
		goto a
	}
	cF = cE
	goto ac
bH:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 8
	f1 = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	aB = f2
	cx = f3
	goto bI
bV:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aB
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = A
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 8
	cE = 0
	goto j
bJ:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	cy = ga
	goto bK
bL:
	cz = *(*int32)(unsafe.Add(a, uint32(aB)))
	A = cz
	cA = base.B2i32(cz == 0)
	goto bM
bN:
	if cA != 0 {
		goto k
	}
	if A&3 != 0 {
		goto k
	}
	gd = *(*int32)(unsafe.Add(a, uint32(A)))
	if gd&31 == 5 {
		cC = A
		goto bT
	}
k:
	goto bO
bP:
	m.StepsLeft = b - 1
	gf = Fn7537(m, A, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto bV
	}
	bo = gf
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bo
	goto bS
bU:
	cE = cC
	goto j
ad:
	gv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cG = gv
	goto ae
ag:
	aD = 0
	gx = m.G1
	if gx == 2 {
		goto bW
	}
	f = aC
	cH = aD
	cI = aD
	U = aD
bX:
	gG = m.G1
	if gG == 2 {
		goto bY
	}
	G = aD
bZ:
	gN = m.G1
	if gN == 0 {
		goto b0
	}
	aF = cH
	bq = cI
b1:
	gP = m.G1
	if aF != 0 {
		goto b2
	}
	cL = 1
b3:
	br = 0
	gQ = m.G1
	if base.B2i32(gQ == br)|base.B2i32(G == br) != 0 {
		goto b4
	}
	cM = br
b5:
	if cM != 0 {
		goto b6
	}
	t = bq
b7:
	gT = m.G1
	if gT != 0 {
		goto b8
	}
	aG = base.B2i32(t&-3 == 0)
b9:
	gU = m.G1
	if gU == 0 {
		goto ca
	}
	V = aG
	bs = U
cb:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(G == 1) != 0 {
		goto cc
	}
	W = bs
cd:
	gY = m.G1
	if gY == 0 {
		goto ce
	}
	aI = V
	aJ = t
cf:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(G == 2) != 0 {
		goto cg
	}
	cQ = f
ch:
	B = cQ
	H = aI
	I = aJ
	J = W
c:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(G == 3) != 0 {
		goto ci
	}
	aK = B
cj:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(G == 4) != 0 {
		goto ck
	}
	cR = aK
cl:
	ha = m.G1
	if ha == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hk = m.G1
	if hk == 1 {
		g = bp
		h = d
		i = aC
		j = c
		k = z
		l = r
		n = 6
		goto a
	}
	ac = cS
	goto ah
bW:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 16
	gB = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(aE)))
	gD = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	f = gC
	cH = gF
	cI = gE
	U = gD
	goto bX
b:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = ab
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = X
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = aa
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 16
	cS = 0
	goto l
bY:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 4
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	G = gM
	goto bZ
b0:
	gO = *(*int32)(unsafe.Add(a, uint32(f)))
	cJ = 127
	cK = int32(uint32(gO)>>22) & cJ
	aF = base.B2i32(cK != cJ)
	bq = cK
	goto b1
b2:
	cL = gP
	goto b3
b4:
	cM = cL
	goto b5
b6:
	m.StepsLeft = b - 1
	gR = Fn4484(m, f)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		X = f
		Y = aF
		Z = bq
		aa = U
		ab = 0
		goto b
	}
	t = gR
	goto b7
b8:
	aG = aF
	goto b9
ca:
	if aG != 0 {
		B = f
		H = aG
		I = t
		J = U
		goto c
	}
	m.StepsLeft = b - 1
	aH = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	if aH == t {
		B = f
		H = aH
		I = t
		J = U
		goto c
	}
	m.StepsLeft = b - 1
	cN = Fn4546(m)
	a = m.M
	b = m.StepsLeft
	cO = base.B2i32(cN == 0)
	if cN == 0 {
		B = f
		H = aH
		I = t
		J = cO
		goto c
	}
	V = aH
	bs = cO
	goto cb
cc:
	m.StepsLeft = b - 1
	gW = Fn9409(m, f)
	a = m.M
	b = m.StepsLeft
	cP = 1
	gX = m.G1
	if gX == cP {
		X = f
		Y = V
		Z = t
		aa = bs
		ab = cP
		goto b
	}
	W = gW
	goto cd
ce:
	if W != 0 {
		B = f
		H = V
		I = t
		J = W
		goto c
	}
	m.StepsLeft = b - 1
	gZ = Fn4491(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g0 = Fn4491(m, V)
	a = m.M
	b = m.StepsLeft
	aI = g0
	aJ = gZ
	goto cf
cg:
	m.StepsLeft = b - 1
	g2 = Fn9434(m, f, aJ, aI)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		X = f
		Y = aI
		Z = aJ
		aa = W
		ab = 2
		goto b
	}
	cQ = g2
	goto ch
ci:
	m.StepsLeft = b - 1
	g5 = Fn5318(m, B)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		X = B
		Y = H
		Z = I
		aa = J
		ab = 3
		goto b
	}
	aK = g5
	goto cj
ck:
	m.StepsLeft = b - 1
	g8 = Fn9441(m, aK)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		X = aK
		Y = H
		Z = I
		aa = J
		ab = 4
		goto b
	}
	cR = g8
	goto cl
cm:
	cS = cR
	goto l
ai:
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	cT = r + hm*12 + 4
	*(*int32)(unsafe.Add(a, uint32(cT))) = ac
	bt = cT
	goto aj
ak:
	m.StepsLeft = b - 1
	ho = Fn9445(m, ac)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		g = bt
		h = d
		i = ac
		j = c
		k = z
		l = r
		n = 7
		goto a
	}
	ad = ho
	goto al
am:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = r + cU*12
	*(*int32)(unsafe.Add(a, uint32(aM+8))) = ad
	cV = ad + 16
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if hr&32 != 0 {
		goto cn
	}
	cW = cV
co:
	*(*int32)(unsafe.Add(a, uint32(aM))) = cW
	ae = cU + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	cX = base.B2i32(ae < q)
	if ae < q {
		co = cX
		be = ae
		z = aM
		goto O
	}
	bu = cX
	cY = ae
	bv = aM
	goto an
cn:
	hs = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = hs
	goto co
ao:
	bw = cY
	goto ap
aq:
	m.StepsLeft = b - 1
	hv = Fn10065(m, 2725, c, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		g = bu
		h = d
		i = bw
		j = c
		k = bv
		l = r
		n = 8
		goto a
	}
	bx = hv
	goto ar
as:
	cZ = bu
	goto at
av:
	hz = *(*int32)(unsafe.Add(a, uint32(K-4)))
	hA = *(*int32)(unsafe.Add(a, uint32(K)))
	af = hA
	ag = hz
	goto aw
ax:
	hC = m.G1
	if hC == 2 {
		goto cp
	}
	by = ag
	bz = af
cq:
	hJ = m.G1
	hK = m.G1
	if hK == 2 {
		goto cr
	}
	c3 = 0
cs:
	if base.B2i32(hJ == 0)|base.B2i32(c3 == 0) != 0 {
		goto ct
	}
m:
	h1 = m.G1
	if h1 == 1 {
		g = aN
		h = af
		i = K
		j = c
		k = ag
		l = bx
		n = 9
		goto a
	}
	goto ay
cp:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 8
	hG = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = *(*int32)(unsafe.Add(a, uint32(c2)))
	hI = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	by = hH
	bz = hI
	goto cq
cu:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = by
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = bz
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 8
	goto m
cr:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	c3 = hQ
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn9447(m, by, bz)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto cu
	}
	goto m
az:
	c5 = K + 12
	bA = aN - 1
	if bA != 0 {
		aN = bA
		c0 = af
		K = c5
		c1 = ag
		goto au
	}
	c6 = bA
	c7 = c5
	goto aA
aC:
	bD = c8
	goto aD
aE:
	if bD != 0 {
		goto aN
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	h7 = *(*int32)(unsafe.Add(a, uint32(c+h6*12+24)))
	h8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if h8 != 0 {
		goto cv
	}
cw:
	aP = base.B2i32(ak == 0)
	ah = h5
	ai = h7
	goto aF
cv:
	bE = o + 8
	h9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if h9 == 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	da = 0
	*(*int32)(unsafe.Add(a, uint32(bE))) = da
	if bF == da {
		goto n
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	db = bF + 4
	ib = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(db))) = 0
	m.StepsLeft = b - 1
	Fn5720(m, ib, ia)
	a = m.M
	b = m.StepsLeft
n:
	goto cw
aG:
	dc = ic
	goto aH
aI:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(e == 10) != 0 {
		goto cx
	}
cy:
	goto aJ
cx:
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32, int32, int32))(m, ah, ai, aj)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		g = aP
		h = bB
		i = ah
		j = ai
		k = bC
		l = aO
		n = 10
		goto a
	}
	goto cy
aK:
	ih = m.G1
	if ih == 2 {
		goto cz
	}
	aQ = 16809361
	bH = ah
	bI = ai
cA:
	ip = m.G1
	if ip == 2 {
		goto cB
	}
	bJ = 0
cC:
	iw = m.G1
	dd = 0
	if base.B2i32(iw == dd)|base.B2i32(bJ == dd) != 0 {
		goto cD
	}
	bK = aQ
cE:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(bJ == 1) != 0 {
		goto cF
	}
cG:
	iB = m.G1
	if iB == 0 {
		goto cH
	}
cI:
	iL = m.G1
	if iL == 1 {
		g = aP
		h = bB
		i = ah
		j = ai
		k = bC
		l = aO
		n = 11
		goto a
	}
	goto aL
cz:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 12
	il = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(bG)))
	in = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	io = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	aQ = im
	bH = in
	bI = io
	goto cA
o:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = dg
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = df
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bI
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 12
	goto cI
cB:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	bJ = iv
	goto cC
cD:
	m.StepsLeft = b - 1
	ix = Fn5093(m, aQ, bH, bI)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		df = aQ
		dg = 0
		goto o
	}
	bK = ix
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn5130(m, bK)
	a = m.M
	b = m.StepsLeft
	de = 1
	iA = m.G1
	if iA == de {
		df = bK
		dg = de
		goto o
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	iO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if iO != 0 {
		goto cJ
	}
p:
	m.G0 = o + 16
	dj = 1
	m.StepsLeft = b
	return q<<(uint(dj)%32) | dj
cJ:
	bM = o + 8
	iP = *(*int32)(unsafe.Add(a, uint32(bM)))
	if iP == 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(bM))) = dh
	if bN == dh {
		goto q
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	di = bN + 4
	iR = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int64)(unsafe.Add(a, uint32(di))) = 0
	m.StepsLeft = b - 1
	Fn5720(m, iR, iQ)
	a = m.M
	b = m.StepsLeft
q:
	goto p
	goto p
}
func Fn6156(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c3, c4, c5, c6, c7, y, c8, c9, da, db, dc, dd, de, df, dg int32
	var c, r, a9, ba, bb, bc, C, bd, D, dh, di, dj, dk, dl, dm, dn int32
	var e, do, bY, N, dp, dq, dr, ds, dt, T, du, dv, dw, dx, dy, bZ int32
	var b0, b1, be, au, dz, dA, dB, dC, dD, dE, dF, av, dG, dH, b2, dI int32
	var dJ, U, aw, ax, dK, b3, dL, b4, dM, dN, bf, dO, ay, dP, b5, az int32
	var dQ, dR, b6, dS, V, dT, b7, b8, bg, bh, dU, dV, dW, b9, dX, ca int32
	var dY, bi, bj, bk, bl, dZ, d0, d1, d2, d3, d4, W, d5, d6, d7, cb int32
	var d8, d, d9, cc, cd, aA, aB, z, w, ea, eb, H, ec, bm, ed, ee int32
	var ef, eg, eh, X, ei, ej, ek, el, em, bn, bo, aC, ce, cf, en, eo int32
	var ep, eq, er, es, et, cg, eu, ev, bp, ch, ew, ex, ey, bq, br, ez int32
	var ci, eA, eB, cj, eC, eD, eE, eF, eG, eH, eI, Y, eJ, eK, eL, ck int32
	var cl, eM, s, eN, eO, cm, cn, bs, aD, aE, eP, aF, bt, bu, eQ, eR int32
	var eS, co, eT, cp, cq, eU, bv, cr, cs, ct, bw, Z, aG, aH, eV, eW int32
	var eX, cu, eY, cv, bx, aI, eZ, cw, q, cx, by, bz, bA, E, F, e0 int32
	var cy, e1, cz, cA, aJ, aK, x, t, e2, e3, I, e4, bB, e5, e6, e7 int32
	var e8, e9, aa, fa, fb, fc, fd, fe, bC, bD, aL, cB, cC, ff, fg, fh int32
	var fi, fj, fk, fl, cD, fm, fn, bE, cE, fo, fp, fq, bF, bG, fr, cF int32
	var fs, ft, cG, fu, fv, fw, fx, fy, fz, fA, ab, fB, fC, fD, cH, fE int32
	var u, fF, fG, cI, cJ, bH, aM, aN, fH, aO, bI, bJ, fI, fJ, fK, cK int32
	var fL, cL, cM, fM, bK, cN, cO, cP, bL, O, ac, ad, fN, fO, fP, aP int32
	var fQ, bM, bN, fR, G, cQ, P, bO, Q, J, K, fS, fT, L, fU, bP int32
	var fV, fW, fX, fY, fZ, ae, f0, f1, f2, f3, f4, bQ, bR, aQ, cR, cS int32
	var f5, f6, f7, f8, f9, ga, gb, cT, gc, gd, bS, cU, ge, gf, gg, bT int32
	var bU, gh, cV, gi, gj, cW, gk, gl, gm, gn, gp, gq, gr, af, gs, gt int32
	var gu, cX, gv, v, gw, gx, cY, cZ, aR, bV, aS, gy, aT, bW, bX, gz int32
	var gA, gB, c0, gC, c1, gD, aU, c2, aV, aW, aX, ag, aY, aZ, a0, gE int32
	var gF, gG, gH, ah, ai, R, aj, ak, al, am, gI, gJ, gK, an, ao, S int32
	var ap, aq, ar, as, gL, gM, gN, a1, a2, a3, a4, at, a5, a6, a7, a8 int32
	var gO, gP, gQ, f, g, h, i, j, k, l, n, o, p, gR, gS, gT int32
	var gU, gV, gW, A, gX, gY, gZ int32
	_ = gF
	B = 0
	c3 = m.G1
	if c3 == 2 {
		goto k
	}
	c = l0
	r = l1
	a9 = B
	ba = B
	bb = B
	bc = B
	C = B
	bd = B
	D = B
l:
	dh = m.G1
	if dh == 2 {
		goto m
	}
	e = B
n:
	do = m.G1
	bY = 0
	if base.B2i32(do == bY)|base.B2i32(e == bY) != 0 {
		goto o
	}
	d = bd
p:
	d9 = m.G1
	if d9 == 0 {
		goto q
	}
	aA = a9
	aB = ba
	z = bb
	w = bc
r:
	ea = m.G1
	if ea == 0 {
		goto s
	}
	H = aA
t:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	s = aB
v:
	eN = m.G1
	if eN == 0 {
		goto w
	}
	bs = H
	aD = C
	aE = D
x:
	eP = m.G1
	if eP == 0 {
		goto y
	}
	bu = bs
z:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	eS = m.G1
	if eS == 0 {
		goto C
	}
	co = bu
D:
	eT = m.G1
	if eT == 0 {
		goto E
	}
	cs = co
	ct = aD
F:
	bw = cs
	Z = s
	aG = ct
	aH = aE
G:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	cu = bw
I:
	eY = m.G1
	if eY == 0 {
		goto J
	}
	bx = r
	aI = cu
K:
	eZ = m.G1
	if aI != 0 {
		goto L
	}
	cw = 1
M:
	if cw == 0 {
		aV = bx
		aW = aI
		aX = Z
		ag = z
		aY = w
		aZ = aG
		a0 = aH
		goto f
	}
	q = bx
	cx = aI
	by = Z
	bz = z
	bA = w
	E = aG
	F = aH
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = m.G1
	if e0 == 0 {
		goto O
	}
	aJ = cx
	aK = by
	x = bz
	t = bA
P:
	e2 = m.G1
	if e2 == 0 {
		goto Q
	}
	I = aJ
R:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	u = aK
T:
	fF = m.G1
	if fF == 0 {
		goto U
	}
	bH = I
	aM = E
	aN = F
V:
	fH = m.G1
	if fH == 0 {
		goto W
	}
	bJ = bH
X:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	fK = m.G1
	if fK == 0 {
		goto aa
	}
	cK = bJ
ab:
	fL = m.G1
	if fL == 0 {
		goto ac
	}
	cO = cK
	cP = aM
ad:
	bL = cO
	O = u
	ac = cP
	ad = aN
ae:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 6) != 0 {
		goto af
	}
	aP = bL
ag:
	fQ = m.G1
	if fQ == 0 {
		goto ah
	}
	bN = q
ai:
	fR = m.G1
	if fR == 0 {
		aV = bN
		aW = aP
		aX = O
		ag = x
		aY = t
		aZ = ac
		a0 = ad
		goto f
	}
	G = bN
	cQ = aP
	P = O
	bO = x
	Q = t
	J = ac
	K = ad
aj:
	fS = m.G1
	if fS == 0 {
		goto ak
	}
	L = cQ
al:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
	v = bO
an:
	gw = m.G1
	if gw == 0 {
		goto ao
	}
	aR = L
	bV = P
	aS = Q
ap:
	gy = m.G1
	if gy == 0 {
		goto aq
	}
	bX = bV
ar:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 8) != 0 {
		goto as
	}
at:
	gB = m.G1
	if gB == 0 {
		goto au
	}
	c0 = bX
av:
	gC = m.G1
	if gC == 0 {
		goto aw
	}
	c2 = c0
ax:
	aV = G
	aW = aR
	aX = c2
	ag = v
	aY = aS
	aZ = J
	a0 = K
f:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 9) != 0 {
		goto ay
	}
az:
	gH = m.G1
	if gH == 0 {
		goto aA
	}
	ah = aV
	ai = aW
	R = aX
	aj = ag
	ak = aY
	al = aZ
	am = a0
b:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(e == 10) != 0 {
		goto aB
	}
aC:
	gK = m.G1
	if gK == 0 {
		goto aD
	}
	an = ah
	ao = ai
	S = R
	ap = aj
	aq = ak
	ar = al
	as = am
c:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 11) != 0 {
		goto aE
	}
aF:
	gN = m.G1
	if gN == 0 {
		goto aG
	}
	a1 = c
	a2 = an
	a3 = ao
	a4 = S
	at = ap
	a5 = aq
	a6 = ar
	a7 = d
	a8 = as
d:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(e == 12) != 0 {
		goto aH
	}
aI:
	gQ = m.G1
	if gQ == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 36
	c7 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(y)))
	c9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	da = *(*int32)(unsafe.Add(a, uint32(y)+12))
	db = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(y)+24))
	de = *(*int32)(unsafe.Add(a, uint32(y)+28))
	df = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = c8
	r = dg
	a9 = c9
	ba = da
	bb = db
	bc = dc
	C = dd
	bd = de
	D = df
	goto l
a:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = p
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = o
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 36
	m.StepsLeft = b
	return 0
m:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	e = dn
	goto n
o:
	N = 0
	dp = m.G1
	if dp == 2 {
		goto aK
	}
	bZ = N
	b0 = N
	b1 = N
	be = N
	au = N
aL:
	dz = m.G1
	if dz == 2 {
		goto aM
	}
	av = N
aN:
	dG = m.G1
	if dG == 0 {
		goto aO
	}
	U = bZ
	aw = b0
	ax = b1
aP:
	dK = m.G1
	if aw != 0 {
		goto aQ
	}
	b3 = 1
aR:
	if b3 != 0 {
		goto aS
	}
	ay = U
aT:
	dP = m.G1
	if dP == 0 {
		goto aU
	}
	az = aw
aV:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(av == 1) != 0 {
		goto aW
	}
	V = ay
aX:
	dT = m.G1
	if dT == 0 {
		goto aY
	}
	bg = az
	bh = au
aZ:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(av == 2) != 0 {
		goto a0
	}
	b9 = be
a1:
	dX = m.G1
	if dX == 0 {
		goto a2
	}
a3:
	ca = V
a4:
	dY = m.G1
	if dY == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d8 = m.G1
	if d8 == 1 {
		f = c
		g = r
		h = a9
		i = ba
		j = bb
		k = bc
		l = C
		n = bd
		o = D
		p = 0
		goto a
	}
	d = cb
	goto p
aK:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 20
	dt = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(T)))
	dv = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(T)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bZ = du
	b0 = dy
	b1 = dv
	be = dx
	au = dw
	goto aL
e:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bl
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bi
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = be
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 20
	cb = 0
	goto g
aM:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	av = dF
	goto aN
aO:
	dH = m.G0
	b2 = dH - 16
	m.G0 = b2
	dI = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	dJ = Fn5675(m, 24)
	a = m.M
	b = m.StepsLeft
	U = dI
	aw = base.B2i32(dJ == 0)
	ax = b2
	goto aP
aQ:
	b3 = dK
	goto aR
aS:
	dL = m.G1
	b4 = 0
	if base.B2i32(dL == b4)|base.B2i32(av == b4) != 0 {
		goto a6
	}
	bf = U
a7:
	dO = m.G1
	if dO == 0 {
		ca = bf
		goto a4
	}
	ay = bf
	goto aT
a6:
	m.StepsLeft = b - 1
	dM = Fn5522(m, U, 8199, 24)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bi = U
		bj = aw
		bk = au
		bl = 0
		goto e
	}
	bf = dM
	goto a7
aU:
	m.StepsLeft = b - 1
	b5 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = b5
	az = b5
	goto aV
aW:
	m.StepsLeft = b - 1
	dR = Fn5521(m, az, ay, 7, 24)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	dS = m.G1
	if dS == b6 {
		bi = ay
		bj = az
		bk = au
		bl = b6
		goto e
	}
	V = dR
	goto aX
aY:
	b7 = V + 20
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = V + 12
	*(*int64)(unsafe.Add(a, uint32(b8))) = 0
	bg = b7
	bh = b8
	goto aZ
a0:
	m.StepsLeft = b - 1
	dV = Fn5619(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bi = V
		bj = bg
		bk = bh
		bl = 2
		goto e
	}
	b9 = dV
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	*(*int32)(unsafe.Add(a, uint32(bg))) = b9
	goto a3
a5:
	m.G0 = ax + 16
	cb = ca
	goto g
q:
	cc = 2
	cd = *(*int32)(unsafe.Add(a, uint32(r+24)))
	aA = base.B2i32(cd == 0)
	aB = cc
	z = cc
	w = cd
	goto r
s:
	if aA != 0 {
		bw = aA
		Z = aB
		aG = C
		aH = D
		goto G
	}
	eb = *(*int32)(unsafe.Add(a, _consts[49]))
	H = eb
	goto t
u:
	bm = 0
	ed = m.G1
	if ed == 2 {
		goto a8
	}
	bn = H
	bo = 8
	aC = 19360076
	ce = bm
	cf = bm
a9:
	en = m.G1
	if en == 2 {
		goto ba
	}
	cg = bm
bb:
	eu = m.G1
	if eu == 0 {
		goto bc
	}
	bq = ce
	br = cf
bd:
	ez = m.G1
	ci = 0
	if base.B2i32(ez == ci)|base.B2i32(cg == ci) != 0 {
		goto be
	}
	cj = aC
bf:
	eC = m.G1
	if eC == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cl = 1
	eM = m.G1
	if eM == cl {
		f = c
		g = r
		h = H
		i = aB
		j = z
		k = w
		l = C
		n = d
		o = D
		p = cl
		goto a
	}
	s = ck
	goto v
a8:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 20
	eh = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(X)))
	ej = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(X)+8))
	el = *(*int32)(unsafe.Add(a, uint32(X)+12))
	em = *(*int32)(unsafe.Add(a, uint32(X)+16))
	bn = ei
	bo = ej
	aC = ek
	ce = em
	cf = el
	goto a9
bh:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = 0
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bn
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bq
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 20
	ck = 0
	goto h
ba:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	cg = et
	goto bb
bc:
	ev = m.G0
	bp = ev - 16
	m.G0 = bp
	m.StepsLeft = b - 1
	ch = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = ch
	ew = *(*int32)(unsafe.Add(a, uint32(ch+28)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+12)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+328)))
	bq = ey
	br = bp
	goto bd
be:
	m.StepsLeft = b - 1
	eA = Fn5533(m, bq, bn, bo, aC)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto bh
	}
	cj = eA
	goto bf
bg:
	m.G0 = br + 16
	ck = cj
	goto h
w:
	if s == 0 {
		ah = r
		ai = H
		R = s
		aj = z
		ak = w
		al = C
		am = D
		goto b
	}
	if s&3 != 0 {
		ah = r
		ai = H
		R = s
		aj = z
		ak = w
		al = C
		am = D
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(s)))
	if eO&31 != 12 {
		ah = r
		ai = H
		R = s
		aj = z
		ak = w
		al = C
		am = D
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s+16)))
	cn = cm & -2
	bs = cn
	aD = cn
	aE = cm
	goto x
y:
	aF = bs
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF == 19360076 {
		co = aF
		goto D
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aF+52)))
	if bt != 0 {
		aF = bt
		goto bi
	}
	bu = bt
	goto z
A:
	m.StepsLeft = b - 1
	Fn4999(m, aD, 19360076)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		f = c
		g = r
		h = bu
		i = s
		j = z
		k = w
		l = aD
		n = d
		o = aE
		p = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cp = s + 20
	cq = aE & 1
	if cq == 0 {
		goto bj
	}
	bv = cp
bk:
	*(*int32)(unsafe.Add(a, uint32(bv))) = c
	cr = bv + 4
	*(*int32)(unsafe.Add(a, uint32(cr))) = w
	cs = cr
	ct = cq
	goto F
bj:
	eU = *(*int32)(unsafe.Add(a, uint32(cp)))
	bv = eU
	goto bk
H:
	m.StepsLeft = b - 1
	eW = Fn3907(m, d, Z)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		f = c
		g = r
		h = bw
		i = Z
		j = z
		k = w
		l = aG
		n = d
		o = aH
		p = 3
		goto a
	}
	cu = eW
	goto I
J:
	cv = *(*int32)(unsafe.Add(a, uint32(r+32)))
	bx = cv
	aI = base.B2i32(cv == 0)
	goto K
L:
	cw = eZ
	goto M
O:
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	e1 = base.B2i32(cy&32512 != 11008)
	if cy&32512 != 11008 {
		G = q
		cQ = e1
		P = by
		bO = bz
		Q = bA
		J = E
		K = F
		goto aj
	}
	cz = 2
	cA = *(*int32)(unsafe.Add(a, uint32(q+24)))
	aJ = base.B2i32(cA == 0)
	aK = cz
	x = cz
	t = cA
	goto P
Q:
	if aJ != 0 {
		bL = aJ
		O = aK
		ac = E
		ad = F
		goto ae
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[49]))
	I = e3
	goto R
S:
	bB = 0
	e5 = m.G1
	if e5 == 2 {
		goto bl
	}
	bC = I
	bD = 8
	aL = 19360076
	cB = bB
	cC = bB
bm:
	ff = m.G1
	if ff == 2 {
		goto bn
	}
	cD = bB
bo:
	fm = m.G1
	if fm == 0 {
		goto bp
	}
	bF = cB
	bG = cC
bq:
	fr = m.G1
	cF = 0
	if base.B2i32(fr == cF)|base.B2i32(cD == cF) != 0 {
		goto br
	}
	cG = aL
bs:
	fu = m.G1
	if fu == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fE = m.G1
	if fE == 1 {
		f = c
		g = q
		h = I
		i = aK
		j = x
		k = t
		l = E
		n = d
		o = F
		p = 4
		goto a
	}
	u = cH
	goto T
bl:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 20
	e9 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(aa)))
	fb = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	bC = fa
	bD = fb
	aL = fc
	cB = fe
	cC = fd
	goto bm
bu:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bC
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bF
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 20
	cH = 0
	goto i
bn:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	cD = fl
	goto bo
bp:
	fn = m.G0
	bE = fn - 16
	m.G0 = bE
	m.StepsLeft = b - 1
	cE = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = cE
	fo = *(*int32)(unsafe.Add(a, uint32(cE+28)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+12)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp+328)))
	bF = fq
	bG = bE
	goto bq
br:
	m.StepsLeft = b - 1
	fs = Fn5533(m, bF, bC, bD, aL)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		goto bu
	}
	cG = fs
	goto bs
bt:
	m.G0 = bG + 16
	cH = cG
	goto i
U:
	if u == 0 {
		an = q
		ao = I
		S = u
		ap = x
		aq = t
		ar = E
		as = F
		goto c
	}
	if u&3 != 0 {
		an = q
		ao = I
		S = u
		ap = x
		aq = t
		ar = E
		as = F
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(u)))
	if fG&31 != 12 {
		an = q
		ao = I
		S = u
		ap = x
		aq = t
		ar = E
		as = F
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(u+16)))
	cJ = cI & -2
	bH = cJ
	aM = cJ
	aN = cI
	goto V
W:
	aO = bH
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 19360076 {
		cK = aO
		goto ab
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aO+52)))
	if bI != 0 {
		aO = bI
		goto bv
	}
	bJ = bI
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4999(m, aM, 19360076)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		f = c
		g = q
		h = bJ
		i = u
		j = x
		k = t
		l = aM
		n = d
		o = aN
		p = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cL = u + 20
	cM = aN & 1
	if cM == 0 {
		goto bw
	}
	bK = cL
bx:
	*(*int32)(unsafe.Add(a, uint32(bK))) = c
	cN = bK + 4
	*(*int32)(unsafe.Add(a, uint32(cN))) = t
	cO = cN
	cP = cM
	goto ad
bw:
	fM = *(*int32)(unsafe.Add(a, uint32(cL)))
	bK = fM
	goto bx
af:
	m.StepsLeft = b - 1
	fO = Fn3907(m, d, O)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		f = c
		g = q
		h = bL
		i = O
		j = x
		k = t
		l = ac
		n = d
		o = ad
		p = 6
		goto a
	}
	aP = fO
	goto ag
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(q+32)))
	if bM != 0 {
		q = bM
		cx = aP
		by = O
		bz = x
		bA = t
		E = ac
		F = ad
		goto N
	}
	bN = bM
	goto ai
ak:
	fT = *(*int32)(unsafe.Add(a, _consts[49]))
	L = fT
	goto al
am:
	bP = 0
	fV = m.G1
	if fV == 2 {
		goto by
	}
	bQ = L
	bR = 8
	aQ = 19360076
	cR = bP
	cS = bP
bz:
	f5 = m.G1
	if f5 == 2 {
		goto bA
	}
	cT = bP
bB:
	gc = m.G1
	if gc == 0 {
		goto bC
	}
	bT = cR
	bU = cS
bD:
	gh = m.G1
	cV = 0
	if base.B2i32(gh == cV)|base.B2i32(cT == cV) != 0 {
		goto bE
	}
	cW = aQ
bF:
	gk = m.G1
	if gk == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gv = m.G1
	if gv == 1 {
		f = c
		g = G
		h = L
		i = P
		j = bO
		k = Q
		l = J
		n = d
		o = K
		p = 7
		goto a
	}
	v = cX
	goto an
by:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 20
	fZ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	bQ = f0
	bR = f1
	aQ = f2
	cR = f4
	cS = f3
	goto bz
bH:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = 0
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bQ
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = bT
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 20
	cX = 0
	goto j
bA:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	cT = gb
	goto bB
bC:
	gd = m.G0
	bS = gd - 16
	m.G0 = bS
	m.StepsLeft = b - 1
	cU = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = cU
	ge = *(*int32)(unsafe.Add(a, uint32(cU+28)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge+12)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf+328)))
	bT = gg
	bU = bS
	goto bD
bE:
	m.StepsLeft = b - 1
	gi = Fn5533(m, bT, bQ, bR, aQ)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		goto bH
	}
	cW = gi
	goto bF
bG:
	m.G0 = bU + 16
	cX = cW
	goto j
ao:
	if v == 0 {
		a1 = c
		a2 = G
		a3 = L
		a4 = P
		at = v
		a5 = Q
		a6 = J
		a7 = d
		a8 = K
		goto d
	}
	if v&3 != 0 {
		a1 = c
		a2 = G
		a3 = L
		a4 = P
		at = v
		a5 = Q
		a6 = J
		a7 = d
		a8 = K
		goto d
	}
	gx = *(*int32)(unsafe.Add(a, uint32(v)))
	if gx&31 != 12 {
		a1 = c
		a2 = G
		a3 = L
		a4 = P
		at = v
		a5 = Q
		a6 = J
		a7 = d
		a8 = K
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(v+16)))
	cZ = cY & -2
	aR = cY
	bV = cZ
	aS = cZ
	goto ap
aq:
	aT = bV
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT == 19360076 {
		c0 = aT
		goto av
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aT+52)))
	if bW != 0 {
		aT = bW
		goto bI
	}
	bX = bW
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4999(m, aS, 19360076)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		f = c
		g = G
		h = aR
		i = bX
		j = v
		k = aS
		l = J
		n = d
		o = K
		p = 8
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	c1 = v + 20
	if aR&1 == 0 {
		goto bJ
	}
	aU = c1
bK:
	*(*int32)(unsafe.Add(a, uint32(aU))) = c
	*(*int32)(unsafe.Add(a, uint32(aU+4))) = G
	c2 = aU
	goto ax
bJ:
	gD = *(*int32)(unsafe.Add(a, uint32(c1)))
	aU = gD
	goto bK
ay:
	m.StepsLeft = b - 1
	gF = Fn3907(m, d, ag)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		f = c
		g = aV
		h = aW
		i = aX
		j = ag
		k = aY
		l = aZ
		n = d
		o = a0
		p = 9
		goto a
	}
	goto az
aA:
	m.StepsLeft = b
	return d
aB:
	m.StepsLeft = b - 1
	Fn5000(m, R, 16885926)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		f = c
		g = ah
		h = ai
		i = R
		j = aj
		k = ak
		l = al
		n = d
		o = am
		p = 10
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	Fn5000(m, S, 16885926)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		f = c
		g = an
		h = ao
		i = S
		j = ap
		k = aq
		l = ar
		n = d
		o = as
		p = 11
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	Fn5000(m, at, 16885926)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		f = a1
		g = a2
		h = a3
		i = a4
		j = at
		k = a5
		l = a6
		n = a7
		o = a8
		p = 12
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, dd, de, df, dg, dh, z, di, dj, dk, dl, dm, dn, v, A, c int32
	var bN, bO, bP, do, dp, dq, dr, ds, dt, du, f, dv, dw, bQ, Y, Z int32
	var r, dx, dy, aG, aH, bR, bS, H, aa, d, aI, dz, dA, bT, dB, dC int32
	var dD, dE, dF, dG, dH, ab, dI, dJ, dK, dL, dM, dN, dO, dP, bU, bV int32
	var dQ, dR, bW, dS, dT, dU, dV, dW, dX, bX, dY, dZ, d0, d1, d2, bY int32
	var d3, bZ, q, d4, aJ, d5, aK, aL, aM, aN, d6, b0, d7, d8, d9, ea int32
	var eb, ec, ed, u, ee, ef, eg, eh, ei, ej, ek, b1, el, b2, em, en int32
	var eo, b3, ep, eq, b4, b5, er, es, et, eu, ev, ew, b6, ex, ey, ez int32
	var eA, eB, b7, b8, eC, g, eD, eE, I, b9, eF, eG, eH, aO, eI, aP int32
	var eJ, eK, eL, ca, B, J, eM, cb, eN, eO, eP, cc, eQ, cd, eR, eS int32
	var aQ, ce, cf, cg, ac, aR, eT, ad, eU, eV, eW, eX, eY, ae, eZ, e0 int32
	var e1, e2, w, ch, ci, cj, e3, e4, e5, e6, e7, e8, e9, af, fa, aS int32
	var ag, K, aT, fb, ck, cl, aU, ah, fc, cm, aV, fd, cn, fe, ff, aW int32
	var fg, fh, co, fi, cp, cq, cr, ai, fj, fk, L, fl, fm, cs, fn, aX int32
	var fo, aY, fp, fq, aZ, a0, a1, a2, fr, fs, ft, fu, fv, fw, aj, fx int32
	var fy, fz, fA, fB, ct, fC, fD, a3, cu, fE, cv, cw, e, x, h, fF int32
	var a4, N, fG, cx, fH, fI, fJ, C, ak, a5, y, al, fK, cy, fL, O int32
	var fM, fN, fO, a6, fP, cz, a7, fQ, am, fR, a8, fS, fT, fU, fV, fW int32
	var an, fX, fY, fZ, f0, i, a9, ba, cA, f1, f2, f3, f4, f5, f6, f7 int32
	var P, f8, Q, f9, ga, ao, ap, cB, cC, gb, cD, gc, gd, ge, cE, D int32
	var gf, gg, gh, cF, gi, bb, gj, E, R, gk, gl, gm, cG, cH, gn, gp int32
	var bc, gq, gr, gs, aq, ar, as, gt, gu, gv, gw, gx, gy, at, gz, gA int32
	var gB, cI, gC, cJ, bd, au, gD, cK, gE, gF, gG, gH, gI, be, gJ, gK int32
	var gL, s, t, bf, gM, gN, gO, gP, gQ, gR, gS, av, gT, cL, gU, gV int32
	var cM, bg, cN, gW, cO, gX, bh, cP, cQ, gY, aw, cR, cS, bi, bj, gZ int32
	var cT, g0, g1, bk, g2, cU, cV, ax, g3, g4, g5, g6, ay, az, g7, cW int32
	var g8, g9, cX, cY, cZ, ha, hb, bl, hc, hd, he, bm, bn, bo, bp, hf int32
	var hg, hh, hi, hj, hk, bq, hl, hm, hn, br, ho, bs, hp, S, aA, aB int32
	var aC, aD, hq, c0, hr, hs, ht, hu, hv, bt, hw, hx, hy, aE, bu, bv int32
	var hz, hA, hB, hC, hD, hE, hF, bw, hG, c1, hH, hI, bx, hJ, c2, hK int32
	var hL, c3, c4, hM, hN, hO, hP, hQ, hR, by, hS, hT, hU, hV, hW, T int32
	var U, F, V, W, hX, hY, hZ, c5, bz, bA, bB, bC, h0, h1, aF, h2 int32
	var h3, h4, bD, bE, bF, bG, bH, h5, bI, h6, h7, h8, h9, ia, c6, ib int32
	var ic, c7, c8, id, ie, ig, ih, ii, ij, ik, c9, il, im, bJ, da, bK int32
	var bL, in, db, io, ip, iq, ir, is, it, iu, iv, dc, iw, ix, iy, iz int32
	var iA, iB, bM, iC, iD, iE, j, k, l, n, o, p, iF, iG, iH, iI int32
	var iJ, iK, G, iL, iM, iN int32
	X = 0
	dd = m.G1
	if dd == 2 {
		goto s
	}
	v = l0
	A = l1
	c = l2
	bN = X
	bO = X
	bP = X
t:
	do = m.G1
	if do == 2 {
		goto u
	}
	f = X
v:
	dv = m.G1
	if dv == 0 {
		goto w
	}
	Y = bN
	Z = bO
	r = bP
x:
	dx = m.G1
	if dx == 0 {
		goto y
	}
	H = v
	aa = A
	d = Y
	aI = Z
z:
	dz = m.G1
	if dz|aa == 0 {
		q = H >> 1
		goto A
	}
	dA = m.G1
	bT = 0
	if base.B2i32(dA == bT)|base.B2i32(f == bT) != 0 {
		goto B
	}
	bZ = aa
C:
	q = bZ
A:
	d4 = m.G1
	if d4 != 0 {
		goto D
	}
	aJ = d & -3
E:
	d5 = m.G1
	if d5 == 0 {
		goto F
	}
	aM = aJ
	aN = aI
G:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 1) != 0 {
		goto H
	}
	g = aM
I:
	eD = m.G1
	eE = m.G1
	if eE != 0 {
		goto J
	}
	I = base.B2i32(g != 2)
K:
	if I != 0 {
		goto L
	}
	b9 = 1
M:
	if b9 != 0 {
		goto N
	}
	aP = I
O:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
Q:
	eL = m.G1
	if eL == 0 {
		goto R
	}
	B = d
	J = aP
S:
	eM = m.G1
	if J != 0 {
		goto T
	}
	cb = 1
U:
	if cb != 0 {
		goto V
	}
	ac = B
	aR = J
W:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	fB = m.G1
	if fB == 0 {
		goto Z
	}
	cv = ac
	cw = aR
aa:
	e = g
	x = cv
	h = cw
b:
	fF = m.G1
	if fF == 0 {
		goto ab
	}
	N = x
ac:
	fG = m.G1
	if N != 0 {
		goto ad
	}
	cx = 1
ae:
	if cx != 0 {
		goto af
	}
ag:
	fJ = m.G1
	if fJ == 0 {
		goto ah
	}
	a5 = q
	y = c
	al = N
ai:
	fK = m.G1
	if fK == 0 {
		goto aj
	}
	O = a5
ak:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
	a6 = al
am:
	fP = m.G1
	if fP == 0 {
		bd = O
		au = a6
		goto an
	}
	cz = O
	a7 = a6
ao:
	fQ = m.G1
	if fQ != 0 {
		goto ap
	}
	am = r + 20
aq:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(f == 8) != 0 {
		goto ar
	}
	cJ = a7
as:
	bd = am
	au = cJ
an:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(f == 9) != 0 {
		goto at
	}
	bs = e
au:
	hp = m.G1
	if hp == 0 {
		goto av
	}
	S = bs
	aA = bd
	aB = y
	aC = au
	aD = h
k:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(f == 10) != 0 {
		goto aw
	}
ax:
	hW = m.G1
	if hW == 0 {
		goto ay
	}
	T = S
	U = aA
	F = aB
	V = aC
	W = aD
d:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(f == 11) != 0 {
		goto az
	}
aA:
	hZ = m.G1
	if hZ == 0 {
		goto aB
	}
	c5 = T
	bz = U
	bA = F
	bB = V
	bC = W
aC:
	h0 = m.G1
	if h0 == 0 {
		goto aD
	}
	aF = c5
aE:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(f == 12) != 0 {
		goto aF
	}
aG:
	h4 = m.G1
	if h4 == 0 {
		goto aH
	}
	bD = aF
	bE = bz
	bF = bA
	bG = bB
	bH = bC
aI:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(f == 13) != 0 {
		goto aJ
	}
aK:
	iA = m.G1
	if iA == 0 {
		goto aL
	}
	bM = bD
aM:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(f == 14) != 0 {
		goto aN
	}
aO:
	iE = m.G1
	if iE == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 24
	dh = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(z)))
	dj = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	v = di
	A = dn
	c = dj
	bN = dk
	bO = dl
	bP = dm
	goto t
a:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = p
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = r
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 24
	m.StepsLeft = b
	return 0
u:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	f = du
	goto v
w:
	dw = m.G0
	bQ = dw - 32
	m.G0 = bQ
	Y = base.B2i32(v <= 0)
	Z = 1
	r = bQ
	goto x
y:
	if Y != 0 {
		S = v
		aA = A
		aB = c
		aC = Y
		aD = Z
		goto k
	}
	if v != 1 {
		goto aQ
	}
	aG = 2
	aH = Z
aR:
	bR = base.B2i32(aH == 0)
	if aH == 0 {
		S = v
		aA = A
		aB = c
		aC = aG
		aD = bR
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	H = bS
	aa = base.B2i32(bS&1 == 0)
	d = aG
	aI = bR
	goto z
aQ:
	dy = *(*int32)(unsafe.Add(a, uint32(A+4)))
	aG = dy
	aH = base.B2i32(v == 2)
	goto aR
B:
	dB = m.G1
	if dB == 2 {
		goto aS
	}
	ab = H
aT:
	dI = m.G1
	dJ = m.G1
	if dJ == 2 {
		goto aU
	}
	bU = 0
aV:
	if base.B2i32(dI == 0)|base.B2i32(bU == 0) != 0 {
		goto aW
	}
	bW = ab
aX:
	dS = m.G1
	if dS == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d3 = m.G1
	if d3 == 1 {
		j = H
		k = aa
		l = c
		n = d
		o = aI
		p = 0
		goto a
	}
	bZ = bY
	goto C
aS:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	ab = dH
	goto aT
aZ:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = bV
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bX = 4
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + bX
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ab
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + bX
	bY = 0
	goto l
aU:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bU = dP
	goto aV
aW:
	bV = 0
	m.StepsLeft = b - 1
	dQ = Fn7348(m, ab, bV)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto aZ
	}
	bW = dQ
	goto aX
aY:
	bY = bW
	goto l
D:
	aJ = H
	goto E
F:
	if aJ == 0 {
		goto a0
	}
	aK = 1
	if d&aK != 0 {
		goto a1
	}
	aL = 6
	if d == aL {
		e = aL
		x = d
		h = aK
		goto b
	}
	aM = aL
	aN = aK
	goto G
a0:
	e = d
	x = d
	h = 0
	goto b
a1:
	e = d
	x = d
	h = d >> 1
	goto b
H:
	b0 = 0
	d7 = m.G1
	if d7 == 2 {
		goto a2
	}
	u = d
a3:
	ee = m.G1
	if ee == 2 {
		goto a4
	}
	b1 = b0
a5:
	el = m.G1
	if el != 0 {
		goto a6
	}
	b2 = base.B2i32(u == 0)
a7:
	em = m.G1
	if em == 0 {
		goto a8
	}
a9:
	eo = m.G1
	b3 = 0
	if base.B2i32(eo == b3)|base.B2i32(b1 == b3) != 0 {
		goto ba
	}
	b4 = u
bb:
	b5 = b4
bc:
	er = m.G1
	if er == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b8 = 1
	eC = m.G1
	if eC == b8 {
		j = aM
		k = q
		l = c
		n = d
		o = aN
		p = b8
		goto a
	}
	g = b7
	goto I
a2:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	u = ed
	goto a3
be:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	b6 = 4
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + b6
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = u
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + b6
	b7 = 0
	goto m
a4:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	b1 = ek
	goto a5
a6:
	b2 = b0
	goto a7
a8:
	if b2 != 0 {
		goto n
	}
	if u&3 != 0 {
		goto n
	}
	en = *(*int32)(unsafe.Add(a, uint32(u)))
	if en&31 == 5 {
		b5 = u
		goto bc
	}
n:
	goto a9
ba:
	m.StepsLeft = b - 1
	ep = Fn7540(m, u, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto be
	}
	b4 = ep
	goto bb
bd:
	b7 = b5
	goto m
J:
	I = aN
	goto K
L:
	b9 = eD
	goto M
N:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 2) != 0 {
		goto bf
	}
	aO = I
bg:
	eI = m.G1
	if eI == 0 {
		goto bh
	}
	aP = aO
	goto O
bf:
	m.StepsLeft = b - 1
	eG = Fn7322(m, d)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		j = g
		k = q
		l = c
		n = d
		o = I
		p = 2
		goto a
	}
	aO = eG
	goto bg
bh:
	e = d
	x = d
	h = aO
	goto b
P:
	m.StepsLeft = b - 1
	Fn9432(m, g)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		j = g
		k = q
		l = c
		n = d
		o = aP
		p = 3
		goto a
	}
	goto Q
R:
	ca = *(*int32)(unsafe.Add(a, uint32(g+12)))
	B = ca
	J = base.B2i32(256 < ca)
	goto S
T:
	cb = eM
	goto U
V:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(f == 4) != 0 {
		goto bi
	}
	cc = J
bj:
	eQ = m.G1
	if eQ != 0 {
		goto bk
	}
	cd = g + 16
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if eR&32 != 0 {
		goto bl
	}
	aQ = cd
bm:
	ce = 256 - B
	if ce != 0 {
		goto bn
	}
bo:
	cf = aQ
	cg = 257
bp:
	ac = cg
	aR = cf
	goto W
bi:
	m.StepsLeft = b - 1
	eO = Fn9391(m, g, 257)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		j = g
		k = q
		l = c
		n = B
		o = J
		p = 4
		goto a
	}
	cc = eO
	goto bj
bk:
	cf = cc
	cg = B
	goto bp
bl:
	eS = *(*int32)(unsafe.Add(a, uint32(cd)))
	aQ = eS
	goto bm
bn:
	base.MemoryFill(m, B+aQ, int32(0), ce)
	goto bo
X:
	ad = 0
	eU = m.G1
	if eU == 2 {
		goto bq
	}
	w = g
	ch = ad
	ci = ad
	cj = ad
br:
	e3 = m.G1
	if e3 == 2 {
		goto bs
	}
	af = ad
bt:
	fa = m.G1
	if fa == 0 {
		goto bu
	}
	ag = ch
	K = ci
	aT = cj
bv:
	fb = m.G1
	if fb == 0 {
		goto bw
	}
	aU = ag
	ah = aT
bx:
	fc = m.G1
	if ah != 0 {
		goto by
	}
	cm = 1
bz:
	aV = 0
	fd = m.G1
	if base.B2i32(fd == aV)|base.B2i32(af == aV) != 0 {
		goto bA
	}
	cn = aV
bB:
	if cn != 0 {
		goto bC
	}
	aW = aU
bD:
	fg = m.G1
	if fg == 0 {
		goto bE
	}
	cp = aW
	cq = ah
bF:
	cr = cp
	ai = cq
bG:
	fj = m.G1
	if fj == 0 {
		goto bH
	}
	L = cr
bI:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(af == 1) != 0 {
		goto bJ
	}
	aX = K
bK:
	fo = m.G1
	if fo != 0 {
		goto bL
	}
	aY = aX - L
bM:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(af == 2) != 0 {
		goto bN
	}
e:
	fA = m.G1
	if fA == 1 {
		j = g
		k = q
		l = c
		n = ac
		o = aR
		p = 5
		goto a
	}
	goto Y
bq:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 16
	eY = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	w = eZ
	ch = e2
	ci = e0
	cj = e1
	goto br
f:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = a2
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = w
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = a1
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 16
	goto e
bs:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	af = e9
	goto bt
bu:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if aS&8192 != 0 {
		goto e
	}
	ag = aS
	K = base.B2i32(uint32(aS&532676608) < 12582912)
	aT = 1
	goto bv
bw:
	if K != 0 {
		cr = ag
		ai = aT
		goto bG
	}
	ck = 127
	cl = int32(uint32(ag)>>22) & ck
	aU = cl
	ah = base.B2i32(cl != ck)
	goto bx
by:
	cm = fc
	goto bz
bA:
	cn = cm
	goto bB
bC:
	m.StepsLeft = b - 1
	fe = Fn4484(m, w)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		aZ = aU
		a0 = K
		a1 = ah
		a2 = 0
		goto f
	}
	aW = fe
	goto bD
bE:
	m.StepsLeft = b - 1
	fh = Fn4491(m, aW)
	a = m.M
	b = m.StepsLeft
	co = fh + 12
	fi = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = co
	cq = fi
	goto bF
bH:
	fk = *(*int32)(unsafe.Add(a, uint32(w+12)))
	L = fk
	goto bI
bJ:
	m.StepsLeft = b - 1
	fm = Fn9383(m, w)
	a = m.M
	b = m.StepsLeft
	cs = 1
	fn = m.G1
	if fn == cs {
		aZ = L
		a0 = K
		a1 = ai
		a2 = cs
		goto f
	}
	aX = fm
	goto bK
bL:
	aY = aX
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn9378(m, w, L, aY, ai)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		aZ = L
		a0 = aY
		a1 = ai
		a2 = 2
		goto f
	}
	goto e
Z:
	ct = g + 16
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if fC&32 != 0 {
		goto bO
	}
	a3 = ct
bP:
	cu = ac + a3 - 1
	fE = 17
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(fE)
	cv = cu
	cw = a3
	goto aa
bO:
	fD = *(*int32)(unsafe.Add(a, uint32(ct)))
	a3 = fD
	goto bP
ab:
	if c == 0 {
		T = e
		U = q
		F = c
		V = x
		W = h
		goto d
	}
	if c&3 != 0 {
		T = e
		U = q
		F = c
		V = x
		W = h
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4&2048 != 0 {
		T = e
		U = q
		F = c
		V = a4
		W = h
		goto d
	}
	N = base.B2i32(a4&16415 != 16389)
	goto ac
ad:
	cx = fG
	goto ae
af:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(f == 6) != 0 {
		goto bQ
	}
bR:
	goto ag
bQ:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		j = e
		k = q
		l = c
		n = N
		o = h
		p = 6
		goto a
	}
	goto bR
ah:
	C = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if C == 0 {
		c5 = e
		bz = q
		bA = C
		bB = N
		bC = h
		goto aC
	}
	ak = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if ak < 0 {
		bD = e
		bE = q
		bF = C
		bG = ak
		bH = h
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 3214
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = r + 8
	a5 = base.B2i32(e == 0)
	y = C
	al = ak
	goto ai
aj:
	if a5 != 0 {
		goto o
	}
	if e&3 != 0 {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	fL = base.B2i32(cy&31 == 5)
	if cy&31 == 5 {
		cz = fL
		a7 = al
		goto ao
	}
o:
	O = r + 8
	goto ak
al:
	m.StepsLeft = b - 1
	fN = Fn10075(m, y, 3214, O, 0)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		j = e
		k = O
		l = y
		n = al
		o = h
		p = 7
		goto a
	}
	a6 = fN
	goto am
ap:
	am = cz
	goto aq
ar:
	a8 = 0
	fS = m.G1
	if fS == 2 {
		goto bS
	}
	i = e
	a9 = 3215
	ba = am
	cA = a8
bT:
	f1 = m.G1
	if f1 == 2 {
		goto bU
	}
	P = a8
bV:
	f8 = m.G1
	if f8 != 0 {
		goto bW
	}
	Q = base.B2i32(i == 0)
bX:
	f9 = m.G1
	ga = m.G1
	if ga != 0 {
		goto bY
	}
	if Q != 0 {
		E = i
		R = Q
		goto g
	}
	if i&3 != 0 {
		E = i
		R = Q
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if ao&2048 != 0 {
		E = i
		R = ao
		goto g
	}
	ap = ao
	cB = base.B2i32(ao&16415 != 16389)
bZ:
	if cB != 0 {
		goto b0
	}
	cC = 1
b1:
	if cC != 0 {
		goto b2
	}
	D = ap
b3:
	gf = m.G1
	if gf == 0 {
		goto b4
	}
b5:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(P == 1) != 0 {
		goto b6
	}
	bb = i
b7:
	gj = m.G1
	if gj == 0 {
		goto b8
	}
	E = bb
	R = D
g:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(P == 2) != 0 {
		goto b9
	}
ca:
	gm = m.G1
	if gm == 0 {
		goto cb
	}
	cG = E
	cH = R
cc:
	gn = m.G1
	if gn == 0 {
		goto cd
	}
	bc = cG
ce:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(P == 3) != 0 {
		goto cf
	}
cg:
	gs = m.G1
	if gs == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gC = m.G1
	if gC == 1 {
		j = e
		k = am
		l = y
		n = a7
		o = h
		p = 8
		goto a
	}
	cJ = cI
	goto as
bS:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 16
	fW = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(an)))
	fY = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	i = fX
	a9 = fY
	ba = fZ
	cA = f0
	goto bT
c:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = as
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 16
	cI = 0
	goto p
bU:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	P = f7
	goto bV
bW:
	Q = cA
	goto bX
bY:
	ap = Q
	cB = a8
	goto bZ
b0:
	cC = f9
	goto b1
b2:
	gb = m.G1
	cD = 0
	if base.B2i32(gb == cD)|base.B2i32(P == cD) != 0 {
		goto ci
	}
cj:
	gd = m.G1
	if gd != 0 {
		goto ck
	}
	ge = *(*int32)(unsafe.Add(a, uint32(i)))
	cE = ge
cl:
	D = cE
	goto b3
ci:
	m.StepsLeft = b - 1
	Fn9432(m, i)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		aq = i
		ar = ap
		as = 0
		goto c
	}
	goto cj
ck:
	cE = ap
	goto cl
b4:
	if D&524288 != 0 {
		cG = i
		cH = D
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D | 524288
	goto b5
b6:
	m.StepsLeft = b - 1
	gh = Fn5174(m, a9, ba, 3209, i)
	a = m.M
	b = m.StepsLeft
	cF = 1
	gi = m.G1
	if gi == cF {
		aq = i
		ar = D
		as = cF
		goto c
	}
	bb = gh
	goto b7
b8:
	cI = bb
	goto p
b9:
	m.StepsLeft = b - 1
	Fn5100(m, E)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		aq = E
		ar = R
		as = 2
		goto c
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	gp = *(*int32)(unsafe.Add(a, _consts[36]))
	bc = gp
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn4959(m, bc, 16861321, 0)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		aq = bc
		ar = cH
		as = 3
		goto c
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cK = 0
	gE = m.G1
	if gE == 2 {
		goto cm
	}
	s = au
	t = e
	bf = y
cn:
	gM = m.G1
	if gM == 2 {
		goto co
	}
	av = cK
cp:
	gT = m.G1
	if gT != 0 {
		goto cq
	}
	cL = base.B2i32(s < 0)
cr:
	gU = m.G1
	if gU == 0 {
		goto cs
	}
	bi = t
	bj = bf
ct:
	gZ = m.G1
	cT = 0
	if base.B2i32(gZ == cT)|base.B2i32(av == cT) != 0 {
		goto cu
	}
	bk = s
cv:
	g2 = m.G1
	if g2 == 0 {
		goto cw
	}
	cU = bk
	cV = bi
	ax = bj
cx:
	g3 = m.G1
	if g3 == 0 {
		goto cy
	}
	ay = cU
	az = cV
cz:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(av == 1) != 0 {
		goto cA
	}
cB:
	g9 = m.G1
	if g9 == 0 {
		goto cC
	}
	cX = ay
	cY = az
	cZ = ax
cD:
	ha = m.G1
	if ha == 0 {
		goto cE
	}
	bl = cX
cF:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(av == 2) != 0 {
		goto cG
	}
cH:
	he = m.G1
	if he == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ho = m.G1
	if ho == 1 {
		j = e
		k = bd
		l = y
		n = au
		o = h
		p = 9
		goto a
	}
	bs = br
	goto au
cm:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 12
	gI = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(be)))
	gK = *(*int32)(unsafe.Add(a, uint32(be)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(be)+8))
	s = gJ
	t = gK
	bf = gL
	goto cn
i:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = bp
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bm
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = bo
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 12
	br = 0
	goto h
co:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	av = gS
	goto cp
cq:
	cL = cK
	goto cr
cs:
	if cL != 0 {
		cU = s
		cV = t
		ax = bf
		goto cx
	}
	gV = base.B2i32(t == 0)
	if t == 0 {
		aw = gV
		goto j
	}
	cM = t & 3
	if cM != 0 {
		aw = cM
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if bg&31 != 5 {
		aw = bg
		goto j
	}
	cN = t + 16
	if bg&8192 != 0 {
		goto cJ
	}
	cO = cN
cK:
	gX = *(*int32)(unsafe.Add(a, uint32(t+12)))
	bh = cO + gX - 1
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	cQ = base.B2i32(cP != 17)
	if cP != 17 {
		cX = s
		cY = bh
		cZ = cQ
		goto cD
	}
	gY = 0
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(gY)
	aw = cQ
j:
	cR = base.B2i32(1073741823 < uint32(s))
	if cR == 0 {
		goto cL
	}
	bi = cR
	bj = aw
	goto ct
cJ:
	gW = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = gW
	goto cK
cL:
	cS = 1
	br = s<<(uint(cS)%32) | cS
	goto h
cu:
	m.StepsLeft = b - 1
	g0 = Fn4118(m, s)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		bm = s
		bn = bi
		bo = bj
		bp = 0
		goto i
	}
	bk = g0
	goto cv
cw:
	br = bk
	goto h
cy:
	m.StepsLeft = b - 1
	g4 = Fn5222(m)
	a = m.M
	b = m.StepsLeft
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(ax+24)))
	ay = g5
	az = g6
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn5092(m, 16859075, ay, az)
	a = m.M
	b = m.StepsLeft
	cW = 1
	g8 = m.G1
	if g8 == cW {
		bm = ay
		bn = az
		bo = ax
		bp = cW
		goto i
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	hb = *(*int32)(unsafe.Add(a, _consts[12]))
	bl = hb
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn4959(m, bl, 16861033, 0)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		bm = bl
		bn = cY
		bo = cZ
		bp = 2
		goto i
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.G0 = r + 32
	m.StepsLeft = b
	return bs
aw:
	c0 = 2
	hr = m.G1
	if hr == c0 {
		goto cM
	}
	aE = S
	bu = 1
	bv = c0
cN:
	hz = m.G1
	if hz == 2 {
		goto cO
	}
	bw = 0
cP:
	hG = m.G1
	c1 = 0
	if base.B2i32(hG == c1)|base.B2i32(bw == c1) != 0 {
		goto cQ
	}
	bx = aE
cR:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(bw == 1) != 0 {
		goto cS
	}
cT:
	hL = m.G1
	if hL == 0 {
		goto cU
	}
cV:
	hV = m.G1
	if hV == 1 {
		j = S
		k = aA
		l = aB
		n = aC
		o = aD
		p = 10
		goto a
	}
	goto ax
cM:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 12
	hv = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(bt)))
	hx = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	aE = hw
	bu = hx
	bv = hy
	goto cN
q:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = c4
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(by))) = c3
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = bv
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 12
	goto cV
cO:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	bw = hF
	goto cP
cQ:
	m.StepsLeft = b - 1
	hH = Fn10703(m, aE, bu, bv)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		c3 = aE
		c4 = 0
		goto q
	}
	bx = hH
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn5130(m, bx)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	hK = m.G1
	if hK == c2 {
		c3 = bx
		c4 = c2
		goto q
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = b - 1
	Fn5100(m, F)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		j = T
		k = U
		l = F
		n = V
		o = W
		p = 11
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	h1 = *(*int32)(unsafe.Add(a, _consts[10]))
	aF = h1
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4959(m, aF, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		j = aF
		k = bz
		l = bA
		n = bB
		o = bC
		p = 12
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	bI = 0
	h6 = m.G1
	if h6 == 2 {
		goto cW
	}
	c7 = bI
	c8 = bI
cX:
	id = m.G1
	if id == 2 {
		goto cY
	}
	c9 = bI
cZ:
	il = m.G1
	if il == 0 {
		goto c0
	}
	bK = c7
	bL = c8
c1:
	in = m.G1
	db = 0
	if base.B2i32(in == db)|base.B2i32(c9 == db) != 0 {
		goto c2
	}
c3:
	ip = m.G1
	if ip == 0 {
		goto c4
	}
r:
	iz = m.G1
	if iz == 1 {
		j = bD
		k = bE
		l = bF
		n = bG
		o = bH
		p = 13
		goto a
	}
	goto aK
cW:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 8
	ia = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(c6)))
	ic = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	c7 = ic
	c8 = ib
	goto cX
c5:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = 0
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bL
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = bK
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 8
	goto r
cY:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	c9 = ik
	goto cZ
c0:
	im = m.G0
	bJ = im - 16
	m.G0 = bJ
	m.StepsLeft = b - 1
	da = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = da
	bK = da
	bL = bJ
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn10059(m, bK)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		goto c5
	}
	goto c3
c4:
	m.G0 = bL + 16
	goto r
aL:
	iB = *(*int32)(unsafe.Add(a, _consts[10]))
	bM = iB
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4959(m, bM, 19360624, 0)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		j = bM
		k = bE
		l = bF
		n = bG
		o = bH
		p = 14
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, b5, b6, b7, b8, b9, A, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, t, u, c, bz, aa, E, bA, F, s, x, ck, cl, cm, cn, co int32
	var cp, cq, e, cr, cs, bB, H, d, ct, ab, I, O, cu, bC, aA, cv int32
	var bD, cw, cx, cy, bE, bF, ac, aB, J, cz, P, bG, aC, aD, aE, cA int32
	var bH, cB, cC, bI, aF, cD, Q, cE, bJ, cF, cG, bK, ad, ae, f, y int32
	var af, cH, cI, cJ, C, cK, cL, cM, v, ag, w, z, cN, cO, cP, G int32
	var cQ, R, cR, cS, bL, bM, aG, K, L, cT, ah, aH, aI, cU, cV, cW int32
	var bN, cX, cY, N, ai, cZ, aj, aJ, aK, c0, aL, aM, c1, c2, aN, c3 int32
	var S, T, U, V, W, X, Y, Z, c4, c5, c6, ak, aO, aP, aQ, aR int32
	var aS, aT, aU, c7, c8, c9, da, db, dc, aV, dd, de, df, al, aW, aX int32
	var dg, dh, di, dj, dk, dl, dm, aY, dn, bO, do, dp, aZ, dq, bP, dr int32
	var ds, bQ, bR, dt, du, dv, dw, dx, dy, a0, dz, dA, dB, dC, dD, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, dE, dF, dG, bS, a9, ba, bb, bc, bd int32
	var be, bf, dH, dI, am, dJ, dK, dL, bT, bg, bh, bi, bj, bk, bl, bm int32
	var dM, dN, an, dO, dP, dQ, bn, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, dR, dS, ay, dT, dU, dV, bo, bp, az, bq, br, bs, bt, bu, bv int32
	var bw, bx, dW, dX, dY, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var dZ, d0, by, d1, d2, d3, g, h, i, j, k, l, n, o, p, q int32
	var r, d4, d5, d6, d7, d8, d9, B, ea, eb, ec int32
	D = 0
	b5 = m.G1
	if b5 == 2 {
		goto f
	}
	t = l0
	u = l1
	c = l2
	bz = D
	aa = D
	E = D
	bA = D
	F = D
	s = D
	x = D
g:
	ck = m.G1
	if ck == 2 {
		goto h
	}
	e = D
i:
	cr = m.G1
	if cr == 0 {
		goto j
	}
	H = bz
	d = bA
k:
	ct = m.G1
	if ct == 0 {
		goto l
	}
	I = H
	O = aa
m:
	cu = m.G1
	if I != 0 {
		goto n
	}
	bC = 1
o:
	aA = 0
	cv = m.G1
	if base.B2i32(cv == aA)|base.B2i32(e == aA) != 0 {
		goto p
	}
	bD = aA
q:
	if bD != 0 {
		goto r
	}
s:
	cx = m.G1
	if cx == 0 {
		goto t
	}
	ac = I
	aB = O
	J = F
u:
	cz = m.G1
	if cz == 0 {
		goto v
	}
	aD = aB
	aE = E
w:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	cC = m.G1
	if cC == 0 {
		goto z
	}
	bI = aD
	aF = aE
A:
	cD = m.G1
	if cD == 0 {
		goto B
	}
	ad = t
	ae = u
	f = ac
	y = bI
	af = aF
C:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	C = ae
E:
	cK = m.G1
	if cK == 0 {
		goto F
	}
	v = ad
	ag = af
	w = J
	z = x
G:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	G = ag
I:
	cQ = m.G1
	if cQ == 0 {
		goto J
	}
	aG = C
	K = G
	L = s
K:
	cT = m.G1
	if cT == 0 {
		goto L
	}
	aI = aG
M:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
O:
	cW = m.G1
	if cW == 0 {
		goto P
	}
	bN = aI
Q:
	cX = m.G1
	if cX == 0 {
		goto R
	}
	aj = v
	aJ = bN
	aK = y
S:
	c0 = m.G1
	if c0 == 0 {
		goto T
	}
	aM = aj
U:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
W:
	aN = aM
c:
	c3 = m.G1
	if c3 == 0 {
		goto X
	}
	S = aN
	T = aJ
	U = f
	V = aK
	W = K
	X = w
	Y = L
	Z = z
b:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
Z:
	c6 = m.G1
	if c6 == 0 {
		goto aa
	}
	ak = S
	aO = T
	aP = U
	aQ = V
	aR = W
	aS = X
	aT = Y
	aU = Z
ab:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
ad:
	dD = m.G1
	if dD == 0 {
		goto ae
	}
	a1 = ak
	a2 = aO
	a3 = aP
	a4 = aQ
	a5 = aR
	a6 = aS
	a7 = aT
	a8 = aU
af:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
ah:
	dG = m.G1
	if dG == 0 {
		goto ai
	}
	bS = a1
	a9 = a2
	ba = a3
	bb = a4
	bc = a5
	bd = a6
	be = a7
	bf = a8
aj:
	dH = m.G1
	if dH == 0 {
		goto ak
	}
	am = bS
al:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 9) != 0 {
		goto am
	}
an:
	dL = m.G1
	if dL == 0 {
		goto ao
	}
	bT = am
	bg = a9
	bh = ba
	bi = bb
	bj = bc
	bk = bd
	bl = be
	bm = bf
ap:
	dM = m.G1
	if dM == 0 {
		goto aq
	}
	an = bT
ar:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(e == 10) != 0 {
		goto as
	}
at:
	dQ = m.G1
	if dQ == 0 {
		goto au
	}
	bn = an
	ao = bg
	ap = c
	aq = bh
	ar = e
	as = bi
	at = bj
	au = d
	av = bk
	aw = bl
	ax = bm
d:
	dR = m.G1
	if dR == 0 {
		goto av
	}
	ay = bn
aw:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(ar == 11) != 0 {
		goto ax
	}
ay:
	dV = m.G1
	if dV == 0 {
		goto az
	}
	bo = ay
	bp = ao
	az = ap
	bq = aq
	br = ar
	bs = as
	bt = at
	bu = au
	bv = av
	bw = aw
	bx = ax
aA:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(br == 12) != 0 {
		goto aB
	}
aC:
	dY = m.G1
	if dY == 0 {
		goto aD
	}
	bU = bo
	bV = bp
	bW = az
	bX = bq
	bY = br
	bZ = bs
	b0 = bt
	b1 = bu
	b2 = bv
	b3 = bw
	b4 = bx
aE:
	dZ = m.G1
	if dZ == 0 {
		goto aF
	}
	by = bU
aG:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(bY == 13) != 0 {
		goto aH
	}
aI:
	d3 = m.G1
	if d3 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 40
	b9 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(A)))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+32))
	ci = *(*int32)(unsafe.Add(a, uint32(A)+36))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	t = ca
	u = cj
	c = cb
	bz = cc
	aa = cd
	E = ce
	bA = cf
	F = cg
	s = ch
	x = ci
	goto g
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = r
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(d9)))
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
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 40
	m.StepsLeft = b
	return 0
h:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	e = cq
	goto i
j:
	cs = m.G0
	bB = cs - 16
	m.G0 = bB
	H = base.B2i32(c == 0)
	d = bB
	goto k
l:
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
	goto m
n:
	bC = cu
	goto o
p:
	bD = bC
	goto q
r:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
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
	goto s
t:
	if uint32(t-4) <= 4294967292 {
		ak = t
		aO = u
		aP = I
		aQ = O
		aR = E
		aS = F
		aT = s
		aU = x
		goto ab
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if cy&31 != 12 {
		a1 = t
		a2 = u
		a3 = I
		a4 = O
		a5 = E
		a6 = F
		a7 = s
		a8 = x
		goto af
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bF = bE & -2
	ac = bF
	aB = bF
	J = bE
	goto u
v:
	P = aB
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = base.B2i32(P == 19360848)
	if P == 19360848 {
		bI = P
		aF = bG
		goto A
	}
	aC = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if aC != 0 {
		P = aC
		goto aK
	}
	aD = aC
	aE = bG
	goto w
x:
	m.StepsLeft = b - 1
	Fn4999(m, ac, 19360848)
	a = m.M
	b = m.StepsLeft
	bH = 1
	cB = m.G1
	if cB == bH {
		g = t
		h = u
		i = c
		j = ac
		k = aD
		l = aE
		n = d
		o = J
		p = s
		q = x
		r = bH
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Q = c + 20
	if J&1 != 0 {
		goto aL
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Q)))
	bJ = cE
aM:
	cF = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	if cF != 2 {
		bS = t
		a9 = u
		ba = Q
		bb = Q
		bc = aF
		bd = J
		be = s
		bf = x
		goto aj
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	bK = 4
	ad = d + bK
	ae = u + bK
	f = cG
	y = Q
	af = t - 1
	goto C
aL:
	bJ = Q
	goto aM
D:
	m.StepsLeft = b - 1
	cI = Fn6596(m, f, af, ae, ad, d)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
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
	C = cI
	goto E
F:
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = cM
	ag = d + 8
	w = cL
	z = d + 12
	goto G
H:
	m.StepsLeft = b - 1
	cO = Fn6516(m, C, z, ag)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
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
	G = cO
	goto I
J:
	if G == 0 {
		bT = v
		bg = C
		bh = f
		bi = y
		bj = G
		bk = w
		bl = s
		bm = z
		goto ap
	}
	R = v + w
	if uint32(R) < uint32(v) {
		bn = v
		ao = C
		ap = c
		aq = f
		ar = e
		as = y
		at = G
		au = d
		av = w
		aw = R
		ax = z
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if uint32(cR) < uint32(R) {
		bn = v
		ao = C
		ap = c
		aq = f
		ar = e
		as = y
		at = G
		au = d
		av = w
		aw = R
		ax = z
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if cS&31 != 12 {
		bo = v
		bp = C
		az = c
		bq = f
		br = e
		bs = y
		bt = G
		bu = d
		bv = w
		bw = R
		bx = z
		goto aA
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bM = bL & -2
	aG = bM
	K = bM
	L = bL
	goto K
L:
	ah = aG
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 19360848 {
		bN = ah
		goto Q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if aH != 0 {
		ah = aH
		goto aN
	}
	aI = aH
	goto M
N:
	m.StepsLeft = b - 1
	Fn4999(m, K, 19360848)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		g = v
		h = aI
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
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if L&1 == 0 {
		goto aO
	}
	N = y
aP:
	ai = N + 12
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cZ != 2 {
		bU = v
		bV = ai
		bW = c
		bX = f
		bY = e
		bZ = N
		b0 = K
		b1 = d
		b2 = w
		b3 = L
		b4 = z
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = v
	*(*int32)(unsafe.Add(a, uint32(ai))) = f
	*(*int32)(unsafe.Add(a, uint32(N+4))) = w
	aj = base.B2i32(f == 0)
	aJ = ai
	aK = N
	goto S
aO:
	cY = *(*int32)(unsafe.Add(a, uint32(y)))
	N = cY
	goto aP
T:
	if aj != 0 {
		aN = aj
		goto c
	}
	aL = f & 3
	if aL != 0 {
		aN = aL
		goto c
	}
	aM = aL
	goto U
V:
	m.StepsLeft = b - 1
	Fn5526(m, c, f)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		g = aM
		h = aJ
		i = c
		j = f
		k = aK
		l = K
		n = d
		o = w
		p = L
		q = z
		r = 5
		goto a
	}
	goto W
X:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
Y:
	m.StepsLeft = b - 1
	Fn5100(m, c)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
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
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	c8 = m.G1
	if c8 == 2 {
		goto aQ
	}
	al = ak
	aW = 1
	aX = 3
aR:
	dg = m.G1
	if dg == 2 {
		goto aS
	}
	aY = 0
aT:
	dn = m.G1
	bO = 0
	if base.B2i32(dn == bO)|base.B2i32(aY == bO) != 0 {
		goto aU
	}
	aZ = al
aV:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(aY == 1) != 0 {
		goto aW
	}
aX:
	ds = m.G1
	if ds == 0 {
		goto aY
	}
aZ:
	dC = m.G1
	if dC == 1 {
		g = ak
		h = aO
		i = c
		j = aP
		k = aQ
		l = aR
		n = d
		o = aS
		p = aT
		q = aU
		r = 7
		goto a
	}
	goto ad
aQ:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 12
	dc = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(aV)))
	de = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	df = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	al = dd
	aW = de
	aX = df
	goto aR
e:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bR
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = bQ
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aX
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 12
	goto aZ
aS:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aY = dm
	goto aT
aU:
	m.StepsLeft = b - 1
	do = Fn10703(m, al, aW, aX)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		bQ = al
		bR = 0
		goto e
	}
	aZ = do
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5130(m, aZ)
	a = m.M
	b = m.StepsLeft
	bP = 1
	dr = m.G1
	if dr == bP {
		bQ = aZ
		bR = bP
		goto e
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn5000(m, c, 16829921)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		g = a1
		h = a2
		i = c
		j = a3
		k = a4
		l = a5
		n = d
		o = a6
		p = a7
		q = a8
		r = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dI = *(*int32)(unsafe.Add(a, _consts[36]))
	am = dI
	goto al
am:
	m.StepsLeft = b - 1
	Fn4959(m, am, 16987225, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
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
		r = 9
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	dN = *(*int32)(unsafe.Add(a, _consts[50]))
	an = dN
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4959(m, an, 16987301, 0)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		g = an
		h = bg
		i = c
		j = bh
		k = bi
		l = bj
		n = d
		o = bk
		p = bl
		q = bm
		r = 10
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dS = *(*int32)(unsafe.Add(a, _consts[12]))
	ay = dS
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4959(m, ay, 16986384, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		g = ay
		h = ao
		i = ap
		j = aq
		k = as
		l = at
		n = au
		o = av
		p = aw
		q = ax
		r = 11
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	Fn5000(m, az, 16829921)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		g = bo
		h = bp
		i = az
		j = bq
		k = bs
		l = bt
		n = bu
		o = bv
		p = bw
		q = bx
		r = 12
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	d0 = *(*int32)(unsafe.Add(a, _consts[36]))
	by = d0
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4959(m, by, 16987225, 0)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		g = by
		h = bV
		i = bW
		j = bX
		k = bZ
		l = b0
		n = b1
		o = b2
		p = b3
		q = b4
		r = 13
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6856(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b0 = Fn6656(m, y, 36)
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
	b8 = Fn6656(m, A, 36)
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
	cj = Fn6656(m, D, 12)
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
	ct = Fn6662(m, i, c, ad, bb)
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
func Fn6936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bp, bq, br, bs, bt, f, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, L, i, N, O, al, am, an, ao, ap, aq, ar int32
	var as, at, au, bI, bJ, bK, bL, bM, bN, bO, r, bP, bQ, n, av, bR int32
	var aw, bS, ax, P, ay, c, j, k, bT, az, aA, Q, v, R, w, l int32
	var s, bU, bV, S, bW, t, aB, bX, bY, aC, x, y, T, bZ, aD, b0 int32
	var b1, d, b2, b3, aE, aF, aG, U, aH, b4, aI, aJ, b5, b6, aK, z int32
	var V, W, X, b7, b8, aL, b9, e, ca, cb, aM, aN, Y, cc, aO, aP int32
	var aQ, aR, aS, aT, o, A, cd, aU, u, B, ce, cf, cg, aV, C, ch int32
	var ci, cj, p, ck, Z, aW, aX, aY, aa, aZ, a0, a1, a2, ab, q, cl int32
	var a3, a4, cm, a5, cn, co, a6, a7, a8, a9, cp, ac, ad, D, cq, ba int32
	var cr, cs, bb, ae, ct, af, bc, cu, bd, be, bf, bg, bh, cv, ag, ah int32
	var ai, aj, ak, cw, bi, bj, cx, cy, bk, bl, bm, cz, cA, cB, E, F int32
	var G, H, I, J, K, cC, cD, cE, cF, cG, cH, g, cI, cJ, cK int32
	var bn, bo int64
	h = 0
	bp = m.G1
	if bp == 2 {
		goto e
	}
	L = l0
	i = l1
	N = l2
	O = l3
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
	r = h
h:
	bP = m.G1
	if bP == 0 {
		goto i
	}
	P = al
	ay = am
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
	aA = P
	Q = ay
	v = ao
	R = ap
	w = aq
	l = az
	s = au
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto n
	}
	S = aA
o:
	bW = m.G1
	if bW == 0 {
		goto p
	}
	x = S
	y = Q
	T = R
q:
	bZ = m.G1
	aD = 0
	if base.B2i32(bZ == aD)|base.B2i32(r == aD) != 0 {
		goto r
	}
	d = w
s:
	b2 = m.G1
	if b2 == 0 {
		goto t
	}
	z = x
	V = y
	W = v
	X = T
u:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
	e = W
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	aP = z
	aQ = V
	aR = X
y:
	aS = aP
	aT = aQ
	o = aR
	A = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = m.G1
	if cd == 0 {
		goto A
	}
	u = aS
	B = aT
B:
	ce = m.G1
	if ce == 0 {
		goto C
	}
	C = B
D:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(r == 2) != 0 {
		goto E
	}
	p = A
F:
	ck = m.G1
	if ck == 0 {
		goto G
	}
	a0 = u
	a1 = C
H:
	a2 = a0
	ab = a1
	q = p
I:
	cl = m.G1
	if cl == 0 {
		goto J
	}
	a5 = a2
K:
	cn = m.G1
	if cn == 0 {
		goto L
	}
	ac = a5
	ad = ab
	D = o
M:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(r == 3) != 0 {
		goto N
	}
O:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	bd = ad
	be = e
	bf = D
	bg = d
	bh = q
Q:
	cv = m.G1
	if cv|N == 0 {
		goto c
	}
	ag = bd
	ah = be
	ai = bf
	aj = bg
	ak = bh
d:
	cw = m.G1
	if cw == 0 {
		goto R
	}
c:
	cx = m.G1
	if cx == 0 {
		goto S
	}
b:
	cB = m.G1
	if cB == 0 {
		goto T
	}
U:
	m.StepsLeft = b
	return
e:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 56
	bt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	by = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = bu
	i = bH
	N = bv
	O = bw
	al = bx
	am = by
	an = bz
	ao = bB
	ap = bA
	aq = bC
	ar = bD
	as = bE
	at = bF
	au = bG
	goto f
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = K
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = J
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 56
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
	r = bO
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
	P = aw
	ay = ax
	c = n
	j = av
	k = bS
	goto j
k:
	if k != 0 {
		az = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = k
	goto b
n:
	bV = *(*int32)(unsafe.Add(a, uint32(l+8)))
	S = base.B2i32(bV == 0)
	goto o
p:
	if S != 0 {
		bd = Q
		be = v
		bf = R
		bg = w
		bh = s
		goto Q
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	bX = base.B2i32(aB&16 == t)
	if aB&16 == t {
		goto V
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = bY
W:
	x = t
	y = aC + 44
	T = bX
	goto q
V:
	aC = t
	goto W
r:
	m.StepsLeft = b - 1
	b0 = Fn6656(m, y, 36)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		E = x
		F = y
		G = v
		H = T
		I = w
		J = s
		K = 0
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
	bn = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = bn
	U = 16
	*(*int64)(unsafe.Add(a, uint32(d+U))) = bn
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aF
	aH = d + 32
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aI = b4 & 192
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	b5 = base.B2i32(aJ&U == 0)
	if aJ&U == 0 {
		goto X
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	aK = b6
Y:
	z = aK + 44
	V = b5
	W = aG
	X = aI
	goto u
X:
	aK = x
	goto Y
v:
	m.StepsLeft = b - 1
	b8 = Fn6656(m, z, 36)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b9 = m.G1
	if b9 == aL {
		E = z
		F = V
		G = W
		H = X
		I = d
		J = s
		K = aL
		goto a
	}
	e = b8
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = cb + 68
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN + 1
	bo = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = bo
	*(*int64)(unsafe.Add(a, uint32(e+16))) = bo
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aN
	Y = e + 32
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aO = cc & 192
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aO)
	aP = Y
	aQ = aO
	aR = k
	goto y
A:
	aU = *(*int32)(unsafe.Add(a, uint32(o+8)))
	u = aU
	B = base.B2i32(aU == 0)
	goto B
C:
	if B != 0 {
		a2 = u
		ab = B
		q = A
		goto I
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if cf&16 != 0 {
		goto Z
	}
	aV = 0
aa:
	C = aV + 44
	goto D
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = cg
	goto aa
E:
	m.StepsLeft = b - 1
	ci = Fn6656(m, C, 12)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		E = u
		F = C
		G = e
		H = o
		I = d
		J = A
		K = 2
		goto a
	}
	p = ci
	goto F
G:
	Z = u
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = Z + 8
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX != 0 {
		Z = aX
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 0
	aY = 4
	aa = Z + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(p+aY))) = aZ
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(aW))) = p
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	a0 = aa
	a1 = aZ
	goto H
J:
	a3 = base.B2i32(o == l)
	if a3 != 0 {
		a5 = a3
		goto K
	}
	a4 = o + 4
	cm = *(*int32)(unsafe.Add(a, uint32(a4)))
	aS = a4
	aT = ab
	o = cm
	A = q
	goto z
L:
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = d + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(a7+a8))) = d
	a9 = *(*int32)(unsafe.Add(a, uint32(l+a8)))
	*(*int32)(unsafe.Add(a, uint32(co+36))) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = cp
	ad = a9
	D = a6
	goto M
N:
	ba = 1
	m.StepsLeft = b - 1
	Fn6700(m, i, ac, c, ba, O)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == ba {
		E = ac
		F = ad
		G = e
		H = D
		I = d
		J = q
		K = 3
		goto a
	}
	goto O
P:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bb+4))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bb
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = base.B2i32(ae == 0)
	if ae == 0 {
		ag = ct
		ah = e
		ai = D
		aj = d
		ak = q
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bc = af + 4
	*(*int32)(unsafe.Add(a, uint32(bc))) = ae
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cu+8))) = af
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	ag = af
	ah = e
	ai = bc
	aj = d
	ak = q
	goto d
R:
	bi = l + 4
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 0 {
		aA = bi
		Q = ag
		v = ah
		R = ai
		w = aj
		l = bj
		s = ak
		goto m
	}
	goto c
S:
	cy = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(cy+36))) = k
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bk == 0 {
		goto b
	}
	bl = L + 12
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm+4))) = bk
	cz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cA+8))) = bm
	goto b
T:
	m.G0 = c + 32
	goto U
}
func Fn7113(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ez, eA, eB, eC, eD, e, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, g, cc, cd, ce, a9, cf, ba, bb int32
	var cg, ch, ci, bc, bd, be, bf, bg, bh, eV, eW, eX, eY, eZ, e0, e1 int32
	var P, e2, e3, cj, bi, e4, e5, c, e6, af, e7, ag, e8, ck, ah, e9 int32
	var bj, B, cl, cm, cn, co, bk, cp, cq, cr, bl, cs, ct, fa, Q, s int32
	var C, cu, t, cv, ai, cw, cx, bm, bn, cy, aj, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, bo, fb, cO, fc, cP, fd int32
	var cQ, R, bp, cR, bq, ak, al, am, cS, cT, cU, cV, cW, br, bs, bt int32
	var bu, an, cX, cY, cZ, bv, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, bw, D, ao, v, bx, de, fe, S, ff, df, fg, dg int32
	var fh, dh, by, di, E, T, ap, dj, fi, dk, fj, dl, fk, dm, bz, dn int32
	var do, dp, dq, dr, aq, U, ar, w, u, as, V, fl, ds, fm, fn, bA int32
	var fo, bB, fp, F, fq, dt, du, G, dv, W, dw, H, I, X, Y, Z int32
	var dx, dy, dz, dA, x, J, fr, bC, fs, ft, dB, dC, dD, p, y, at int32
	var K, fu, dE, dF, fv, dG, dH, dI, dJ, fw, q, au, bD, fx, bE, aa int32
	var dK, fy, av, fz, bF, fA, fB, fC, fD, fE, bG, fF, fG, fH, aw, dL int32
	var dM, fI, fJ, fK, fL, fM, fN, fO, dN, fP, dO, ax, z, fQ, dP, bH int32
	var bI, bJ, fR, dQ, fS, fT, ay, fU, fV, dR, dS, dT, fW, dU, fX, dV int32
	var fY, fZ, f0, f1, f2, f3, bK, f4, f5, f6, dW, dX, f7, dY, f8, f9 int32
	var dZ, az, i, bL, L, ga, aA, gb, d0, d1, bM, N, bN, ab, d2, bO int32
	var d3, d4, aB, aC, d5, d6, gc, d7, A, aD, gd, d8, d9, ge, aE, aF int32
	var gf, gg, gh, aG, gi, bP, gj, gk, gl, gm, gn, bQ, gp, gq, gr, k int32
	var ea, eb, gs, gt, gu, gv, gw, gx, gy, bR, gz, gA, ec, ed, gB, gC int32
	var gD, bS, ac, gE, gF, gG, bT, gH, bU, gI, aH, gJ, ee, gK, gL, aI int32
	var gM, gN, ef, bV, gO, gP, eg, gQ, gR, gS, eh, ei, gT, gU, gV, gW int32
	var gX, gY, bW, gZ, g0, g1, ej, g2, bX, g3, aJ, g4, g5, ad, g6, g7 int32
	var g8, O, g9, ek, el, ha, em, en, eo, ep, eq, bY, er, ae, hb, r int32
	var aK, bZ, es, aL, et, b0, b1, aM, b2, b3, b4, aN, eu, aO, aP, hc int32
	var ev, ew, hd, aQ, b5, b6, b7, b8, aR, b9, ca, cb, aS, ex, aT, aU int32
	var ey, l, j, n, o, he, h, hf, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, hg, hh, hi, hj, hk, hl, f, hm, hn, ho int32
	_, _ = fe, gP
	d = 0
	ez = m.G1
	if ez == 2 {
		goto z
	}
	g = l0
	cc = d
	cd = d
	ce = d
	a9 = d
	cf = d
	ba = d
	bb = d
	cg = d
	ch = d
	ci = d
	bc = d
	bd = d
	be = d
	bf = d
	bg = d
	bh = d
A:
	eV = m.G1
	if eV == 2 {
		goto B
	}
	P = d
C:
	e2 = m.G1
	if e2 == 0 {
		goto D
	}
	aq = cc
	U = cd
	ar = ce
	w = cf
	u = cg
	as = ch
	V = ci
E:
	fl = m.G1
	ds = 0
	if base.B2i32(fl == ds)|base.B2i32(P == ds) != 0 {
		goto F
	}
	bA = aq
G:
	fo = m.G1
	if fo != 0 {
		goto H
	}
	bB = base.B2i32(bA == 0)
I:
	fp = m.G1
	if fp == 0 {
		goto J
	}
	du = bB
	G = ba
	dv = bb
	W = as
	dw = bc
	H = bd
	I = be
	X = bf
	Y = bg
	Z = bh
K:
	dx = du
	dy = U
	dz = ar
	dA = a9
	x = dv
	J = dw
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = m.G1
	if fr == 0 {
		goto M
	}
	p = dx
	y = dy
	at = dz
	K = dA
N:
	fu = m.G1
	if fu == 0 {
		goto O
	}
	q = p
	au = y
	bD = at
P:
	fx = m.G1
	if fx == 0 {
		goto Q
	}
	av = q
R:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(P == 1) != 0 {
		goto S
	}
	dY = au
T:
	f8 = m.G1
	if f8 == 0 {
		goto U
	}
	dZ = av
V:
	az = dZ
	i = dY
	bL = bD
	L = K
j:
	ga = m.G1
	if ga == 0 {
		goto W
	}
	A = az
	aD = bL
X:
	gd = m.G1
	if gd == 0 {
		goto Y
	}
	aE = aD
	aF = L
Z:
	gf = m.G1
	if gf == 0 {
		goto aa
	}
	aG = aE
ab:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(P == 2) != 0 {
		goto ac
	}
	bX = aG
ad:
	g3 = m.G1
	if g3 == 0 {
		goto ae
	}
af:
	aJ = bX
ag:
	g4 = m.G1
	if g4 == 0 {
		goto ah
	}
	ad = aF
ai:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(P == 3) != 0 {
		goto aj
	}
	O = A
ak:
	g9 = m.G1
	if g9 == 0 {
		goto al
	}
	en = O
	eo = i
	ep = aJ
am:
	eq = en
	bY = eo
	er = ep
	ae = ad
an:
	hb = m.G1
	if hb == 0 {
		goto ao
	}
	l = eq
	j = bY
	n = er
	o = ae
b:
	he = m.G1
	if he == 0 {
		goto ap
	}
	h = j
a:
	hf = m.G1
	if hf == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 68
	eD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	eF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	eK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	eM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	eN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	eO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(e)+48))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+52))
	eR = *(*int32)(unsafe.Add(a, uint32(e)+56))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+60))
	eT = *(*int32)(unsafe.Add(a, uint32(e)+64))
	eU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = eE
	cc = eU
	cd = eF
	ce = eG
	a9 = eH
	cf = eI
	ba = eK
	bb = eM
	cg = eL
	ch = eJ
	ci = eN
	bc = eO
	bd = eP
	be = eQ
	bf = eR
	bg = eS
	bh = eT
	goto A
c:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = a8
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aZ
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = a0
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = a2
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = a3
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = a5
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = a6
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = a7
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 68
	m.StepsLeft = b
	return 0
B:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	P = e1
	goto C
D:
	e3 = m.G0
	cj = 16
	bi = e3 - cj
	m.G0 = bi
	e4 = *(*int32)(unsafe.Add(a, uint32(g+24)))
	e5 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	c = *(*int32)(unsafe.Add(a, uint32(g+cj)))
	if c&3 == 0 {
		B = c
		goto d
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e6 == 0 {
		goto ar
	}
	af = c + 1
	if af&3 == 0 {
		B = af
		goto d
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if e7 == 0 {
		Q = af
		goto e
	}
	ag = c + 2
	if ag&3 == 0 {
		B = ag
		goto d
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if e8 == 0 {
		Q = ag
		goto e
	}
	ck = 3
	ah = c + ck
	if ah&ck == 0 {
		B = ah
		goto d
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if e9 == 0 {
		Q = ah
		goto e
	}
	bj = c + 4
	if bj&3 != 0 {
		Q = bj
		goto e
	}
	B = bj
d:
	cl = B - 5
	cm = B - 4
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = 4
	co = cl + cn
	bk = cm + cn
	cp = *(*int32)(unsafe.Add(a, uint32(bk)))
	cq = -2139062144
	if (16843008-cp|cp)&cq == cq {
		cl = co
		cm = bk
		goto as
	}
	cr = co
	bl = bk
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = 1
	ct = cr + cs
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if fa != 0 {
		cr = ct
		bl = bl + cs
		goto at
	}
	Q = ct
e:
	s = Q - c
au:
	C = -22609762
	cu = 0
	if uint32(s) < 4 {
		goto av
	}
	t = c & 3
	switch t - 1 {
	case 0:
		goto aw
	case 1:
		cO = cu
		goto k
	case 2:
		cP = cu
		goto l
	default:
	}
	cv = 4
	ai = s - cv
	if ai&cv != 0 {
		goto ax
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	cx = int32(uint32(cw*-862048943)>>15) | cw*1520566272 ^ C
	bm = c + 4
	bn = int32(uint32(cx*461845907)>>21) | cx*967612416
	cy = ai
ay:
	if uint32(ai) < 4 {
		E = bm
		T = bn
		ap = ai
		goto f
	}
	aj = bm
	cz = bn
	cA = cy
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	cC = -862048943
	cD = 15
	cE = 1520566272
	cF = *(*int32)(unsafe.Add(a, uint32(aj)))
	cG = int32(uint32(cF*cC)>>(uint(cD)%32)) | cF*cE ^ cz
	cH = 461845907
	cI = 21
	cJ = 967612416
	cK = int32(uint32(cB*cC)>>(uint(cD)%32)) | cB*cE ^ (int32(uint32(cG*cH)>>(uint(cI)%32)) | cG*cJ)
	cL = int32(uint32(cK*cH)>>(uint(cI)%32)) | cK*cJ
	cM = 8
	cN = aj + cM
	bo = cA - cM
	if 3 < uint32(bo) {
		aj = cN
		cz = cL
		cA = bo
		goto az
	}
	E = cN
	T = cL
	ap = bo
f:
	dj = 0
	switch ap - 1 {
	case 0:
		dl = dj
		goto m
	case 1:
		dk = dj
		goto n
	case 2:
		goto aA
	default:
		dn = T
	}
aB:
	do = s ^ dn
	dp = 16
	dq = (int32(uint32(do)>>(uint(dp)%32)) ^ do) * -2048144789
	dr = (int32(uint32(dq)>>13) ^ dq) * -1028477387
	aq = e5
	U = 0
	ar = bi + 12
	w = bi
	u = e4
	as = int32(uint32(dr)>>(uint(dp)%32)) ^ dr
	V = c
	goto E
ar:
	s = 0
	goto au
o:
	dn = (dm ^ bz - base.I32_rotl(bz, int32(7))) * 461845907
	goto aB
av:
	E = c
	T = C
	ap = s
	goto f
l:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cQ = 3
	R = t << (uint(cQ) % 32)
	bp = (cP | fd) << (uint(R) % 32)
	cR = 4
	bq = cR - t
	ak = bq << (uint(cQ) % 32)
	al = c + bq
	am = s - bq
	if uint32(am) < uint32(cR) {
		D = al
		ao = C
		v = am
		bx = bp
		goto p
	}
	cS = s + t
	if cS&4 == 0 {
		goto aC
	}
	br = al
	bs = C
	bt = am
	bu = bp
aD:
	if cS&-4 == 8 {
		D = br
		ao = bs
		v = bt
		bx = bu
		goto p
	}
	an = br
	cX = bs
	cY = bt
	cZ = bu
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(an+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	c1 = int32(int64(bv<<(uint(ak)%32)) | int64(int32(uint32(c0)>>(uint(R)%32))))
	c2 = -862048943
	c3 = 15
	c4 = 1520566272
	c5 = int32(int64(int32(uint32(cZ)>>(uint(R)%32))) | int64(c0<<(uint(ak)%32)))
	c6 = int32(uint32(c5*c2)>>(uint(c3)%32)) | c5*c4 ^ cX
	c7 = 461845907
	c8 = 21
	c9 = 967612416
	da = int32(uint32(c1*c2)>>(uint(c3)%32)) | c1*c4 ^ (int32(uint32(c6*c7)>>(uint(c8)%32)) | c6*c9)
	db = int32(uint32(da*c7)>>(uint(c8)%32)) | da*c9
	dc = 8
	dd = an + dc
	bw = cY - dc
	if 3 < uint32(bw) {
		an = dd
		cX = db
		cY = bw
		cZ = bv
		goto aE
	}
	D = dd
	ao = db
	v = bw
	bx = bv
p:
	de = 0
	fe = base.B2i32(uint32(v) < uint32(t))
	if uint32(v) < uint32(t) {
		goto aF
	}
	S = t
aG:
	switch S - 1 {
	case 0:
		dg = de
		goto q
	case 1:
		df = de
		goto r
	case 2:
		goto aH
	default:
		dh = S
	}
aI:
	by = int32(int64(dh<<(uint(ak)%32)) | int64(int32(uint32(bx)>>(uint(R)%32))))
	if uint32(v) < uint32(t) {
		dm = ao
		bz = by
		goto o
	}
	di = by*1520566272 | int32(uint32(by*-862048943)>>15) ^ ao
	E = D + S
	T = int32(uint32(di*461845907)>>21) | di*967612416
	ap = v - S
	goto f
k:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	cP = fc<<8 | cO
	goto l
aw:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	cO = fb << 16
	goto k
ax:
	bm = c
	bn = C
	cy = s
	goto ay
aC:
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	cU = int32(int64(int32(uint32(bp)>>(uint(R)%32))) | int64(cT<<(uint(ak)%32)))
	cV = int32(uint32(cU*-862048943)>>15) | cU*1520566272 ^ C
	cW = 4
	br = al + cW
	bs = int32(uint32(cV*461845907)>>21) | cV*967612416
	bt = am - cW
	bu = cT
	goto aD
aF:
	S = v
	goto aG
q:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	dh = dg | fh
	goto aI
r:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	dg = fg<<8 | df
	goto q
aH:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	df = ff << 16
	goto r
m:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	dm = T
	bz = dl | fk
	goto o
n:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	dl = fj<<8 | dk
	goto m
aA:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	dk = fi << 16
	goto n
F:
	m.StepsLeft = b - 1
	fm = Fn9298(m, aq, as, ar)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		aV = aq
		aW = U
		aX = ar
		aY = a9
		aZ = ba
		a0 = bb
		a1 = as
		a2 = bc
		a3 = bd
		a4 = be
		a5 = bf
		a6 = bg
		a7 = bh
		a8 = 0
		goto c
	}
	bA = fm
	goto G
H:
	bB = bA
	goto I
J:
	if bB != 0 {
		h = U
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fq = base.B2i32(F == 2)
	if F == 2 {
		h = U
		goto a
	}
	dt = 1
	du = fq
	G = F
	dv = 0
	W = F >> (uint(dt) % 32)
	dw = F + 8
	H = g + 40
	I = g + 36
	X = F & dt
	Y = g + 32
	Z = g + 28
	goto K
M:
	if X != 0 {
		goto aJ
	}
	bC = 0
	if G == bC {
		h = bC
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(fs) <= uint32(x) {
		h = bC
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(J)))
	dB = ft
aK:
	dC = *(*int32)(unsafe.Add(a, uint32(g+8)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	p = dB
	y = dC
	at = dD
	K = dD & 8192
	goto N
aJ:
	if x == 0 {
		dB = W
		goto aK
	}
	h = 0
	goto a
O:
	if K == 0 {
		goto aL
	}
	dG = base.B2i32(int32(uint32(at)>>15)&127 <= p)
	if int32(uint32(at)>>15)&127 <= p {
		l = p
		j = y
		n = dG
		o = K
		goto b
	}
	dH = dG
	dI = y + 12
aM:
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+p<<2)))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = dJ
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	q = dJ
	au = base.B2i32(fw != 1)
	bD = dH
	goto P
aL:
	dE = *(*int32)(unsafe.Add(a, uint32(y+12)))
	dF = base.B2i32(dE <= p)
	if dE <= p {
		l = p
		j = y
		n = dF
		o = K
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(y+20)))
	dH = dF
	dI = fv
	goto aM
Q:
	if au != 0 {
		av = w + 8
		goto R
	}
	bE = -1
	if q == 0 {
		h = bE
		goto a
	}
	if q&3 != 0 {
		h = bE
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	dK = base.B2i32(aa&31 != 5)
	if aa&31 != 5 {
		h = bE
		goto a
	}
	if aa&8192 != 0 {
		fy = *(*int32)(unsafe.Add(a, uint32(q+16)))
		az = q
		i = fy
		bL = aa
		L = dK
		goto j
	}
	az = q
	i = q + 16
	bL = aa
	L = dK
	goto j
S:
	bF = 0
	fA = m.G1
	if fA == 2 {
		goto aN
	}
	aw = av
	dL = bF
	dM = bF
aO:
	fI = m.G1
	if fI == 2 {
		goto aP
	}
	dN = bF
aQ:
	fP = m.G1
	if fP == 0 {
		goto aR
	}
	ax = dL
	z = dM
aS:
	fQ = m.G1
	if fQ == 0 {
		goto aT
	}
	bJ = ax
aU:
	fR = m.G1
	dQ = 0
	if base.B2i32(fR == dQ)|base.B2i32(dN == dQ) != 0 {
		goto aV
	}
	ay = z
aW:
	fU = m.G1
	if fU == 0 {
		goto aX
	}
	dR = bJ
aY:
	dS = dR
	dT = ay
aZ:
	fW = m.G1
	if fW == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dX = 1
	f7 = m.G1
	if f7 == dX {
		aV = av
		aW = au
		aX = bD
		aY = K
		aZ = G
		a0 = x
		a1 = W
		a2 = J
		a3 = H
		a4 = I
		a5 = X
		a6 = Y
		a7 = Z
		a8 = dX
		goto c
	}
	dY = dW
	goto T
aN:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 12
	fE = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(bG)))
	fG = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	aw = fF
	dL = fH
	dM = fG
	goto aO
a1:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 0
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aw
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = bJ
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 12
	dW = 0
	goto s
aP:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	dN = fO
	goto aQ
aR:
	dO = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = base.B2i32(dO == 0)
	z = dO
	goto aS
aT:
	if ax != 0 {
		bI = ax
		goto t
	}
	dP = z & 3
	if dP != 0 {
		bI = dP
		goto t
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if bH&31 == 5 {
		dS = bH
		dT = z
		goto aZ
	}
	bI = bH
t:
	bJ = bI
	goto aU
aV:
	m.StepsLeft = b - 1
	fS = Fn7537(m, z, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto a1
	}
	ay = fS
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay
	fV = *(*int32)(unsafe.Add(a, uint32(ay)))
	dR = fV
	goto aY
a0:
	dU = dT + 16
	if dS&8192 != 0 {
		goto a2
	}
	dV = dU
a3:
	dW = dV
	goto s
a2:
	fX = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = fX
	goto a3
U:
	f9 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dZ = f9
	goto V
W:
	aA = *(*int32)(unsafe.Add(a, uint32(az+12)))
	gb = base.B2i32(aA < u)
	if aA < u {
		l = aA
		j = i
		n = gb
		o = L
		goto b
	}
	if u == 0 {
		goto a4
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d0 == 0 {
		goto a5
	}
	d1 = 1
	bM = i + d1
	N = V
	bN = u - d1
	ab = d0
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ab != d2 {
		aB = N
		aC = ab
		goto g
	}
	if d2 == 0 {
		aB = N
		aC = ab
		goto g
	}
	if bN == 0 {
		aB = N
		aC = ab
		goto g
	}
	bO = 1
	d3 = N + bO
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if d4 != 0 {
		bM = bM + bO
		N = d3
		bN = bN - bO
		ab = d4
		goto a6
	}
	aB = d3
	aC = 0
g:
	d5 = aB
	d6 = aC
a7:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	d7 = d6 - gc
a8:
	A = aA
	aD = base.B2i32(d7 == 0)
	goto X
a4:
	d7 = 0
	goto a8
a5:
	d5 = V
	d6 = 0
	goto a7
Y:
	if aD != 0 {
		eq = A
		bY = i
		er = aD
		ae = L
		goto an
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if d8 != 0 {
		l = A
		j = i
		n = d8
		o = L
		goto b
	}
	d9 = g + 12
	ge = *(*int32)(unsafe.Add(a, uint32(d9)))
	aE = ge
	aF = d9
	goto Z
aa:
	if aE != 0 {
		aJ = aE
		goto ag
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if gg == 0 {
		gh = *(*int32)(unsafe.Add(a, uint32(g)))
		aG = gh
		goto ab
	}
	h = -1
	goto a
ac:
	bP = 0
	gj = m.G1
	if gj == 2 {
		goto a9
	}
	k = aG
	ea = bP
	eb = bP
ba:
	gs = m.G1
	if gs == 2 {
		goto bb
	}
	bR = bP
bc:
	gz = m.G1
	if gz == 0 {
		goto bd
	}
	bS = ea
	ac = eb
be:
	gE = m.G1
	if gE == 0 {
		goto bf
	}
	bT = bS
bg:
	gH = m.G1
	if gH == 0 {
		goto bh
	}
	aH = bT
bi:
	gJ = m.G1
	ee = 0
	if base.B2i32(gJ == ee)|base.B2i32(bR == ee) != 0 {
		goto bj
	}
bk:
	gL = m.G1
	if gL == 0 {
		goto bl
	}
	ef = aH
bm:
	bV = ef
u:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(bR == 1) != 0 {
		goto bn
	}
v:
	gR = m.G1
	if gR == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	g2 = m.G1
	if g2 == 1 {
		aV = A
		aW = i
		aX = aG
		aY = aF
		aZ = G
		a0 = x
		a1 = W
		a2 = J
		a3 = H
		a4 = I
		a5 = X
		a6 = Y
		a7 = Z
		a8 = 2
		goto c
	}
	bX = ej
	goto ad
a9:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 12
	gn = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bQ)))
	gq = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	k = gp
	ea = gq
	eb = gr
	goto ba
x:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = ei
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = k
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = ac
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 12
	ej = 0
	goto w
bb:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	bR = gy
	goto bc
bd:
	gA = m.G0
	ec = 16
	ed = gA - ec
	m.G0 = ed
	gB = *(*int32)(unsafe.Add(a, uint32(k+ec)))
	gC = *(*int32)(unsafe.Add(a, uint32(k+12)))
	m.StepsLeft = b - 1
	gD = Fn3885(m, gB, gC)
	a = m.M
	b = m.StepsLeft
	bS = base.B2i32(gD&-3 == 0)
	ac = ed
	goto be
bf:
	if bS == 0 {
		goto bp
	}
bq:
	gG = *(*int32)(unsafe.Add(a, _consts[30]))
	bT = base.B2i32(gG == 0)
	goto bg
bp:
	gF = *(*int32)(unsafe.Add(a, uint32(k+20)))
	if gF == 0 {
		goto v
	}
	goto bq
bh:
	if bT != 0 {
		aH = ac + 12
		goto bi
	}
	bU = k + 56
	gI = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = gI + 1
	bV = bU
	goto u
bj:
	m.StepsLeft = b - 1
	Fn11338(m, aH)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		eh = aH
		ei = 0
		goto x
	}
	goto bk
bl:
	aI = k + 56
	gM = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = gM + 1
	gN = *(*int32)(unsafe.Add(a, _consts[30]))
	if gN != 0 {
		bV = aI
		goto u
	}
	m.StepsLeft = b - 1
	Fn11342(m, ac+12)
	a = m.M
	b = m.StepsLeft
	ef = aI
	goto bm
bn:
	m.StepsLeft = b - 1
	gP = Fn5174(m, 3412, k, 3413, k)
	a = m.M
	b = m.StepsLeft
	eg = 1
	gQ = m.G1
	if gQ == eg {
		eh = bV
		ei = eg
		goto x
	}
	goto v
bo:
	gS = *(*int32)(unsafe.Add(a, uint32(k+24)))
	m.G0 = ac + 16
	ej = gS
	goto w
ae:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bX
	goto af
ah:
	g5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	ad = g5
	goto ai
aj:
	m.StepsLeft = b - 1
	g7 = Fn7158(m, i, A, V, u, ad, aJ)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		aV = A
		aW = i
		aX = aJ
		aY = ad
		aZ = G
		a0 = x
		a1 = W
		a2 = J
		a3 = H
		a4 = I
		a5 = X
		a6 = Y
		a7 = Z
		a8 = 3
		goto c
	}
	O = g7
	goto ak
al:
	ek = base.B2i32(O == 0)
	if O == 0 {
		l = O
		j = i
		n = ek
		o = ad
		goto b
	}
	el = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = el
	ha = *(*int32)(unsafe.Add(a, uint32(O+12)))
	em = i + ha
	en = em
	eo = em + el
	ep = ek
	goto am
ao:
	r = bY + u
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bZ = base.B2i32(aK == 46)
	if bZ == 0 {
		goto br
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aL != 0 {
		goto bs
	}
bt:
	b0 = 115
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aM == 0 {
		aO = b1
		aP = aM
		goto h
	}
	if b1 != aM {
		aO = b1
		aP = aM
		goto h
	}
	b2 = r + 1
	b3 = 16837058
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if aN == 0 {
		aO = b4
		aP = aN
		goto h
	}
	eu = 1
	if b4 == aN {
		b2 = b2 + eu
		b3 = b3 + eu
		goto bu
	}
	aO = b4
	aP = aN
h:
	if aP-aO == 0 {
		h = b0
		goto a
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	ev = base.B2i32(hc != 111)
	if ev == 0 {
		goto bv
	}
	aQ = ev
bw:
	if aL != 0 {
		b6 = b0
		b7 = aQ
		goto y
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if b5 != 0 {
		l = r
		j = b5
		n = aL
		o = aQ
		goto b
	}
	b6 = b5
	b7 = aQ
y:
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aR == 0 {
		aT = b8
		aU = aR
		goto i
	}
	if b8 != aR {
		aT = b8
		aU = aR
		goto i
	}
	b9 = r + 1
	ca = 16910400
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if aS == 0 {
		aT = cb
		aU = aS
		goto i
	}
	ex = 1
	if cb == aS {
		b9 = b9 + ex
		ca = ca + ex
		goto bx
	}
	aT = cb
	aU = aS
i:
	ey = aU - aT
	if ey != 0 {
		l = ey
		j = b6
		n = aL
		o = b7
		goto b
	}
	h = 114
	goto a
br:
	if aK != 0 {
		l = r
		j = aK
		n = bZ
		o = ae
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if es != 0 {
		l = es
		j = aK
		n = bZ
		o = ae
		goto b
	}
	h = 117
	goto a
bs:
	et = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if et != 0 {
		b6 = et
		b7 = ae
		goto y
	}
	goto bt
bv:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	hd = base.B2i32(ew == 0)
	if ew == 0 {
		h = b0
		goto a
	}
	aQ = hd
	goto bw
ap:
	dx = l
	dy = j
	dz = n
	dA = o
	x = x + 1
	J = J + 4
	goto L
aq:
	m.G0 = w + 16
	m.StepsLeft = b
	return h
}
func Fn7161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ds, dt, du, dv, dw, i, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var bV, d, D, ae, af, aY, ag, o, bW, dG, dH, dI, dJ, dK, dL, dM int32
	var f, dN, dO, ah, e, dP, dQ, dR, bX, ai, aj, n, K, dS, bY, bZ int32
	var aZ, dT, dU, a0, b0, dV, a1, a2, E, ak, dW, b1, b2, dX, dY, L int32
	var dZ, b3, b4, b5, d0, d1, b6, b7, a3, al, a4, a5, a6, am, b8, an int32
	var ao, ap, b9, ca, cb, cc, c, aq, F, N, d2, G, d3, g, a7, p int32
	var d4, q, H, d5, cd, d6, h, d7, ce, O, cf, cg, ch, d8, ci, cj int32
	var a8, ar, a9, ba, bb, as, ck, at, au, cl, cm, av, d9, aw, ax, bc int32
	var bd, be, ay, ea, P, bf, Q, I, R, j, az, aA, bg, cn, co, cp int32
	var S, aB, aC, aD, aE, aF, eb, ec, cq, ed, aG, ee, ef, aH, aI, aJ int32
	var bh, aK, aL, aM, eg, bi, eh, ei, ej, bj, ek, cr, cs, ct, bk, bl int32
	var cu, cv, cw, cx, el, aN, k, cy, T, r, aO, aP, em, aQ, cz, aR int32
	var en, eo, bm, cA, bn, cB, cC, cD, cE, cF, cG, cH, cI, ep, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, eq, U, V, W, J, X, Y, Z int32
	var aa, ab, ac, er, cT, es, et, eu, ev, ew, bo, ex, ey, ez, ad, bp int32
	var cU, eA, eB, eC, eD, eE, eF, eG, bq, eH, eI, aS, cV, eJ, cW, cX int32
	var eK, eL, eM, eN, br, eO, cY, eP, eQ, cZ, c0, eR, eS, eT, eU, eV int32
	var eW, bs, eX, eY, eZ, e0, e1, bt, bu, bv, aT, bw, bx, by, bz, bA int32
	var bB, e2, c1, e3, e4, e5, e6, e7, c2, e8, e9, bC, c3, fa, fb, fc int32
	var fd, fe, ff, fg, c4, fh, fi, aU, fj, bD, bE, fk, c5, fl, fm, fn int32
	var fo, fp, fq, fr, fs, c6, ft, fu, fv, fw, fx, bF, bG, bH, bI, bJ int32
	var bK, bL, aV, bM, bN, fy, c7, fz, fA, fB, fC, fD, c8, fE, fF, bO int32
	var c9, fG, fH, fI, fJ, fK, fL, fM, da, fN, fO, aW, fP, bP, bQ, fQ int32
	var db, fR, fS, fT, fU, fV, fW, fX, fY, dc, fZ, f0, f1, f2, f3, dd int32
	var bR, de, df, dg, dh, di, dj, dk, dl, f4, dm, f5, f6, f7, f8, f9 int32
	var dn, ga, gb, bS, do, gc, gd, ge, gf, gg, gh, gi, dp, gj, gk, aX int32
	var gl, bT, bU, gm, dq, gn, gp, gq, gr, gs, gt, gu, gv, dr, gw, gx int32
	var gy, gz, gA, s, t, u, v, w, x, y, z, A, B, gB, gC, gD int32
	var gE, gF, gG, l, gH, gI, gJ int32
	C = 0
	ds = m.G1
	if ds == 2 {
		goto j
	}
	bV = l0
	d = l1
	D = l2
	ae = l3
	af = C
	aY = C
	ag = C
	o = C
	bW = C
k:
	dG = m.G1
	if dG == 2 {
		goto l
	}
	f = C
m:
	dN = m.G1
	if dN == 0 {
		goto n
	}
	ah = bV
	e = bW
o:
	dP = m.G1
	if dP == 0 {
		goto p
	}
	ai = ah
	aj = D
	n = ae
	K = aY
q:
	dS = m.G1
	if dS == 0 {
		goto r
	}
	a1 = ai
	a2 = aj
	E = af
	ak = ag
s:
	dW = m.G1
	b1 = 0
	if base.B2i32(dW == b1)|base.B2i32(f == b1) != 0 {
		goto t
	}
	L = K
u:
	dZ = m.G1
	if dZ == 0 {
		goto v
	}
	cc = a1
	c = a2
	aq = E
	F = L
	N = ak
w:
	d2 = m.G1
	if d2 != 0 {
		goto x
	}
	G = base.B2i32(n&1 == 0)
y:
	d3 = m.G1
	if d3 == 0 {
		goto z
	}
	S = G
	aB = n
	aC = aq
	aD = F
	aE = N
	aF = o
A:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	aG = c
C:
	ee = m.G1
	if ee == 0 {
		goto D
	}
	aH = S
	aI = aG
	aJ = aB
	bh = aC
	aK = aD
	aL = aE
	aM = aF
e:
	eg = m.G1
	if eg != 0 {
		goto E
	}
	bi = 0
F:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	bj = aI
H:
	ek = m.G1
	if ek == 0 {
		goto I
	}
	cr = aJ
	cs = aK
J:
	ct = aH
	bk = bj
	bl = cr
	cu = bi
	cv = cs
	cw = aL
	cx = aM
K:
	el = m.G1
	if el == 0 {
		goto L
	}
M:
	aN = ct
	k = bk
	cy = bl
	T = cu
	r = cv
	aO = cw
	aP = cx
N:
	em = m.G1
	if em == 0 {
		goto O
	}
	cC = aN
	cD = k
	cE = cy
	cF = T
	cG = r
	cH = aO
	cI = aP
P:
	ep = m.G1
	if ep == 0 {
		goto Q
	}
R:
	cJ = cC
	cK = d
	cL = cD
	cM = cE
	cN = cF
	cO = cG
	cP = cH
	cQ = cI
	cR = f
	cS = e
S:
	eq = m.G1
	if eq == 0 {
		goto T
	}
	U = cJ
	V = cK
	W = cL
	J = cM
	X = cN
	Y = cO
	Z = cP
	aa = cQ
	ab = cR
	ac = cS
b:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(ab == 3) != 0 {
		goto U
	}
V:
	e1 = m.G1
	if e1 == 0 {
		goto W
	}
	bt = U
	bu = V
	bv = W
	aT = J
	bw = X
	bx = Y
	by = Z
	bz = aa
	bA = ab
	bB = ac
X:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(bA == 4) != 0 {
		goto Y
	}
Z:
	fx = m.G1
	if fx == 0 {
		goto aa
	}
	bF = bt
	bG = bu
	bH = bv
	bI = aT
	bJ = bw
	bK = bx
	bL = by
	aV = bz
	bM = bA
	bN = bB
ab:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(bM == 5) != 0 {
		goto ac
	}
ad:
	f3 = m.G1
	if f3 == 0 {
		goto ae
	}
	dd = bF
	bR = bG
	de = bH
	df = bI
	dg = bJ
	dh = bK
	di = bL
	dj = aV
	dk = bM
	dl = bN
af:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(dk == 6) != 0 {
		goto ag
	}
ah:
	gA = m.G1
	if gA == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 36
	dw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	dy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bV = dx
	d = dF
	D = dy
	ae = dz
	af = dA
	aY = dB
	ag = dC
	o = dD
	bW = dE
	goto k
a:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = B
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = A
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 36
	m.StepsLeft = b
	return 0
l:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	f = dM
	goto m
n:
	dO = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ah = base.B2i32(ae == 0)
	e = dO
	goto o
p:
	if ah != 0 {
		cC = ah
		cD = D
		cE = ae
		cF = af
		cG = aY
		cH = ag
		cI = o
		goto P
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(D+8))))
	dR = *(*int32)(unsafe.Add(a, uint32(D)))
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = base.B2i32(bX&1 == 0)
	aj = bX
	n = dQ
	K = dR
	goto q
r:
	if ai != 0 {
		cc = ai
		c = aj
		aq = af
		F = K
		N = ag
		goto w
	}
	bY = aj >> 1
	bZ = 32
	aZ = *(*int32)(unsafe.Add(a, uint32(K+bZ)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+1)))
	if dT&bZ != 0 {
		goto aj
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aZ+20)))
	a0 = dU
ak:
	b0 = bY<<2 + a0
	dV = *(*int32)(unsafe.Add(a, uint32(b0)))
	a1 = b0
	a2 = a0
	E = dV
	ak = bY
	goto s
aj:
	a0 = aZ + 12
	goto ak
t:
	b2 = 1
	m.StepsLeft = b - 1
	dX = Fn5534(m, b2, 16)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == b2 {
		s = a1
		t = d
		u = a2
		v = n
		w = E
		x = K
		y = ak
		z = o
		A = e
		B = 0
		goto a
	}
	L = dX
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(L))) = 8589934594
	b3 = 0
	if n&1 == b3 {
		ap = b3
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if b4 < 4 {
		ap = 1
		goto f
	}
	b5 = E + 16
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if d0&32 != 0 {
		goto al
	}
	b6 = b5
am:
	b7 = b6 + b4 - 3
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if al == 0 {
		an = a3
		ao = al
		goto c
	}
	if a3 != al {
		an = a3
		ao = al
		goto c
	}
	a4 = b7 + 1
	a5 = 16910400
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if am == 0 {
		an = a6
		ao = am
		goto c
	}
	b8 = 1
	if a6 == am {
		a4 = a4 + b8
		a5 = a5 + b8
		goto an
	}
	an = a6
	ao = am
c:
	ap = base.B2i32(ao-an != 0)
f:
	b9 = 2
	ca = L + 8
	*(*int32)(unsafe.Add(a, uint32(ap<<(uint(b9)%32)+ca))) = ak
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	cb = 1
	*(*int32)(unsafe.Add(a, uint32(ca+(ap^cb)<<(uint(b9)%32)))) = e >> (uint(cb) % 32)
	m.StepsLeft = b
	return 0
al:
	d1 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = d1
	goto am
x:
	G = cc
	goto y
z:
	if G != 0 {
		aw = G
		ax = n
		bc = aq
		bd = F
		be = N
		ay = o
		goto g
	}
	if c == 0 {
		aH = G
		aI = c
		aJ = n
		bh = aq
		aK = F
		aL = N
		aM = o
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		aw = G
		ax = n
		bc = g
		bd = F
		be = N
		ay = o
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F+32)))
	p = a7 + 12
	d4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	q = 0
	H = c + 8
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d4&8192 != 0 {
		goto ap
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(a7+20)))
	cd = d5
aq:
	d6 = *(*int32)(unsafe.Add(a, uint32(H)))
	h = *(*int32)(unsafe.Add(a, uint32(cd+d6<<2)))
	d7 = base.B2i32(h == 0)
	if h == 0 {
		U = p
		V = d
		W = c
		J = h
		X = g
		Y = q
		Z = H
		aa = d7
		ab = f
		ac = e
		goto b
	}
	ce = h & 3
	if ce != 0 {
		U = p
		V = d
		W = c
		J = h
		X = g
		Y = q
		Z = H
		aa = ce
		ab = f
		ac = e
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O&31 != 5 {
		U = p
		V = d
		W = c
		J = h
		X = g
		Y = q
		Z = H
		aa = O
		ab = f
		ac = e
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if cf < 4 {
		P = p
		bf = h
		Q = g
		I = q
		R = O
		goto h
	}
	cg = h + 16
	ch = base.B2i32(O&8192 == 0)
	if O&8192 == 0 {
		goto ar
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = d8
as:
	cj = ci + cf - 3
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if ar == 0 {
		at = a8
		au = ar
		goto d
	}
	if a8 != ar {
		at = a8
		au = ar
		goto d
	}
	a9 = cj + 1
	ba = 16910400
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if as == 0 {
		at = bb
		au = as
		goto d
	}
	ck = 1
	if bb == as {
		a9 = a9 + ck
		ba = ba + ck
		goto at
	}
	at = bb
	au = as
d:
	cl = au - at
	if cl != 0 {
		P = p
		bf = cl
		Q = g
		I = q
		R = ch
		goto h
	}
	cm = H + 4
	av = q + 1
	d9 = base.B2i32(g != av)
	if g != av {
		q = av
		H = cm
		goto ao
	}
	aw = p
	ax = d9
	bc = g
	bd = av
	be = cm
	ay = ch
g:
	if c == 0 {
		aH = aw
		aI = c
		aJ = ax
		bh = bc
		aK = bd
		aL = be
		aM = ay
		goto e
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	P = aw
	bf = ax
	Q = ea
	I = -1
	R = ay
h:
	j = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(Q) < uint32(j) {
		aN = P
		k = c
		cy = bf
		T = Q
		r = I
		aO = j
		aP = R
		goto N
	}
	if j == 0 {
		goto au
	}
	az = j << 1
	if 1073741824 <= uint32(az) {
		bt = P
		bu = d
		bv = c
		aT = az
		bw = Q
		bx = I
		by = j
		bz = R
		bA = f
		bB = e
		goto X
	}
	aA = j << 3
	bg = aA + 8
	if uint32(bg) < uint32(aA) {
		bF = P
		bG = d
		bH = c
		bI = az
		bJ = bg
		bK = I
		bL = j
		aV = aA
		bM = f
		bN = e
		goto ab
	}
	cn = az
	co = bg
	cp = aA
av:
	S = j<<2 + 8
	aB = cn
	aC = co
	aD = I
	aE = j
	aF = cp
	goto A
ap:
	cd = p
	goto aq
ar:
	ci = cg
	goto as
au:
	cn = 1
	co = 12
	cp = R
	goto av
B:
	m.StepsLeft = b - 1
	ec = Fn5715(m, c, aC, S)
	a = m.M
	b = m.StepsLeft
	cq = 1
	ed = m.G1
	if ed == cq {
		s = S
		t = d
		u = c
		v = aB
		w = aC
		x = aD
		y = aE
		z = aF
		A = e
		B = cq
		goto a
	}
	aG = ec
	goto C
D:
	ef = *(*int32)(unsafe.Add(a, uint32(aG)))
	ct = S
	bk = aG
	bl = aB
	cu = ef
	cv = aD
	cw = aE
	cx = aF
	goto K
E:
	bi = bh
	goto F
G:
	m.StepsLeft = b - 1
	ei = Fn5715(m, 0, 12, 8)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		s = aH
		t = d
		u = aI
		v = aJ
		w = bi
		x = aK
		y = aL
		z = aM
		A = e
		B = 2
		goto a
	}
	bj = ei
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	cr = 1
	cs = -1
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(bk+4))) = bl
	goto M
O:
	aQ = k + 8
	cz = 1
	aR = e >> (uint(cz) % 32)
	*(*int32)(unsafe.Add(a, uint32(aQ+T<<2))) = aR
	en = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = en + cz
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if r < 0 {
		cJ = aN
		cK = d
		cL = k
		cM = aQ
		cN = T
		cO = r
		cP = aO
		cQ = aP
		cR = f
		cS = aR
		goto S
	}
	eo = *(*int32)(unsafe.Add(a, uint32(k)))
	bm = eo + (r ^ -1)
	if 1073741824 <= uint32(bm) {
		dd = aN
		bR = bm
		de = k
		df = aQ
		dg = T
		dh = r
		di = aO
		dj = aP
		dk = f
		dl = aR
		goto af
	}
	cA = 2
	bn = aQ + r<<(uint(cA)%32)
	cB = bm << (uint(cA) % 32)
	if cB != 0 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(bn))) = aR
	m.StepsLeft = b
	return 0
aw:
	base.MemoryCopy(m, bn+4, bn, cB)
	goto ax
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto R
T:
	m.StepsLeft = b
	return 0
U:
	cT = 0
	es = m.G1
	if es == 2 {
		goto ay
	}
	ad = J
	bp = 5
	cU = cT
az:
	eA = m.G1
	if eA == 2 {
		goto aA
	}
	bq = cT
aB:
	eH = m.G1
	eI = m.G1
	if eI != 0 {
		goto aC
	}
	aS = base.B2i32(ad != 10)
aD:
	if aS != 0 {
		goto aE
	}
	cV = 1
aF:
	if cV != 0 {
		goto aG
	}
aH:
	eM = m.G1
	if eM == 0 {
		goto aI
	}
	br = aS
aJ:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(bq == 1) != 0 {
		goto aK
	}
aL:
	eQ = m.G1
	if eQ == 0 {
		goto aM
	}
aN:
	e0 = m.G1
	if e0 == 1 {
		s = U
		t = V
		u = W
		v = J
		w = X
		x = Y
		y = Z
		z = aa
		A = ac
		B = 3
		goto a
	}
	goto V
ay:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 12
	ew = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(bo)))
	ey = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	ad = ex
	bp = ey
	cU = ez
	goto az
i:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = c0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ad
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = cZ
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 12
	goto aN
aA:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bq = eG
	goto aB
aC:
	aS = cU
	goto aD
aE:
	cV = eH
	goto aF
aG:
	eJ = m.G1
	cW = 0
	if base.B2i32(eJ == cW)|base.B2i32(bq == cW) != 0 {
		goto aO
	}
aP:
	eL = m.G1
	if eL == 0 {
		goto aQ
	}
	goto aH
aO:
	cX = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, cX)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		cZ = aS
		c0 = cX
		goto i
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	eN = Fn5003(m, ad)
	a = m.M
	b = m.StepsLeft
	br = eN
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5002(m, ad, br, bp)
	a = m.M
	b = m.StepsLeft
	cY = 1
	eP = m.G1
	if eP == cY {
		cZ = br
		c0 = cY
		goto i
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	c1 = 0
	e3 = m.G1
	if e3 == 2 {
		goto aR
	}
	bC = aT
	c3 = c1
aS:
	fa = m.G1
	if fa == 2 {
		goto aT
	}
	c4 = c1
aU:
	fh = m.G1
	if fh == 0 {
		goto aV
	}
	bD = bC
	bE = c3
aW:
	fk = m.G1
	c5 = 0
	if base.B2i32(fk == c5)|base.B2i32(c4 == c5) != 0 {
		goto aX
	}
aY:
	fm = m.G1
	if fm == 0 {
		goto aZ
	}
a0:
	fw = m.G1
	if fw == 1 {
		s = bt
		t = bu
		u = bv
		v = aT
		w = bw
		x = bx
		y = by
		z = bz
		A = bB
		B = 4
		goto a
	}
	goto Z
aR:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 8
	e7 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(c2)))
	e9 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	bC = e8
	c3 = e9
	goto aS
a1:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = bD
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = bE
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 8
	goto a0
aT:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	c4 = fg
	goto aU
aV:
	fi = m.G0
	aU = fi - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU))) = bC
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 4
	fj = *(*int32)(unsafe.Add(a, _consts[12]))
	bD = fj
	bE = aU
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4959(m, bD, 16960390, bE)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto a1
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	c7 = 0
	fz = m.G1
	if fz == 2 {
		goto a2
	}
	bO = aV
	c9 = c7
a3:
	fG = m.G1
	if fG == 2 {
		goto a4
	}
	da = c7
a5:
	fN = m.G1
	if fN == 0 {
		goto a6
	}
	bP = bO
	bQ = c9
a7:
	fQ = m.G1
	db = 0
	if base.B2i32(fQ == db)|base.B2i32(da == db) != 0 {
		goto a8
	}
a9:
	fS = m.G1
	if fS == 0 {
		goto ba
	}
bb:
	f2 = m.G1
	if f2 == 1 {
		s = bF
		t = bG
		u = bH
		v = bI
		w = bJ
		x = bK
		y = bL
		z = aV
		A = bN
		B = 5
		goto a
	}
	goto ad
a2:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 8
	fD = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(c8)))
	fF = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	bO = fE
	c9 = fF
	goto a3
bc:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bP
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = bQ
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 8
	goto bb
a4:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	da = fM
	goto a5
a6:
	fO = m.G0
	aW = fO - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW))) = bO
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = 8
	fP = *(*int32)(unsafe.Add(a, _consts[12]))
	bP = fP
	bQ = aW
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn4959(m, bP, 16960346, bQ)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto bc
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	dm = 0
	f5 = m.G1
	if f5 == 2 {
		goto bd
	}
	bS = 4
	do = dm
be:
	gc = m.G1
	if gc == 2 {
		goto bf
	}
	dp = dm
bg:
	gj = m.G1
	if gj == 0 {
		goto bh
	}
	bT = bS
	bU = do
bi:
	gm = m.G1
	dq = 0
	if base.B2i32(gm == dq)|base.B2i32(dp == dq) != 0 {
		goto bj
	}
bk:
	gp = m.G1
	if gp == 0 {
		goto bl
	}
bm:
	gz = m.G1
	if gz == 1 {
		s = dd
		t = bR
		u = de
		v = df
		w = dg
		x = dh
		y = di
		z = dj
		A = dl
		B = 6
		goto a
	}
	goto ah
bd:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 8
	f9 = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(dn)))
	gb = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	bS = ga
	do = gb
	goto be
bn:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = 0
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bT
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = bU
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 8
	goto bm
bf:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	dp = gi
	goto bg
bh:
	gk = m.G0
	aX = gk - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX))) = bS
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bR
	gl = *(*int32)(unsafe.Add(a, _consts[12]))
	bT = gl
	bU = aX
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn4959(m, bT, 16960390, bU)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		goto bn
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7772(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, E, F, G, H, I, J, K, h, L, N, O, P, Q, R, S int32
	var n, T, o, p, U, q, r, V, s, d, W, t, e, X, Y, Z int32
	var aa, ab, i, ac, ad, ae, f, u, v, af, ag, ah, ai, aj, ak, al int32
	var w, am, an, x, y, ao, j, c, z, ap, aq, k, ar, A, as, at int32
	var au, av, aw, ax, ay, az, aA, l, aB, aC, aD, B, aE, C, aF, aG int32
	var aH, aI, aJ, aK, D, aL, aM, aN, aO, aP int32
	g = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	h = l0
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	n = g
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	d = h
g:
	W = m.G1
	t = 0
	if base.B2i32(W == t)|base.B2i32(n == t) != 0 {
		goto h
	}
	C = d
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	h = K
	goto c
k:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + D
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = d
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + D
	m.StepsLeft = b
	return 0
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	n = S
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(h+128)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 2 <= uint32(p) {
		goto l
	}
	q = g
m:
	r = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if 2 <= uint32(r) {
		goto n
	}
	s = g
o:
	d = q + s
	goto g
l:
	U = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = U
	goto m
n:
	V = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = V
	goto o
h:
	e = 0
	X = m.G1
	if X == 2 {
		goto p
	}
	f = d
	u = e
	v = e
q:
	af = m.G1
	if af == 2 {
		goto r
	}
	w = e
s:
	am = m.G1
	if am == 0 {
		goto t
	}
	j = u
	c = v
	z = e
u:
	ap = m.G1
	if ap == 0 {
		goto v
	}
	k = f
w:
	ar = m.G1
	A = 0
	if base.B2i32(ar == A)|base.B2i32(w == A) != 0 {
		goto x
	}
y:
	at = m.G1
	if at == 0 {
		goto z
	}
A:
	au = m.G1
	if au == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aE = m.G1
	if aE == 1 {
		goto k
	}
	C = B
	goto i
p:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	f = ac
	u = ae
	v = ad
	goto q
C:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 12
	B = 0
	goto a
r:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	w = al
	goto s
t:
	an = m.G0
	x = an - 16
	m.G0 = x
	y = 268369920 - f
	ao = *(*int32)(unsafe.Add(a, _consts[53]))
	j = y
	c = x
	z = base.B2i32(uint32(ao) <= uint32(y))
	goto u
v:
	if z != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	aq = *(*int32)(unsafe.Add(a, _consts[36]))
	k = aq
	goto w
x:
	m.StepsLeft = b - 1
	Fn4959(m, k, 16891916, c)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto C
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.G0 = c + 16
	B = j<<4 | 15
	goto a
j:
	m.StepsLeft = b
	return C
}
func Fn7942(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, cl, cm, cn, co, cp, j, cq, cr, cs, ct, e, d, aP, aQ, cu int32
	var cv, cw, cx, cy, cz, cA, k, cB, cC, N, l, cD, aR, aS, O, cE int32
	var aT, aU, cF, cG, aV, cH, cI, aW, aX, aY, P, n, aZ, Q, R, S int32
	var o, a0, p, q, T, U, r, cJ, V, s, a1, cK, cL, a2, W, t int32
	var a3, X, Y, Z, u, a4, v, w, aa, a5, cM, cN, a6, cO, cP, a7 int32
	var cQ, cR, a8, a9, ba, ab, x, bb, ac, ad, ae, y, bc, z, A, B int32
	var bd, cS, cT, be, cU, cV, bf, cW, cX, bg, cY, cZ, bh, bi, bj, af int32
	var C, bk, ag, ah, ai, D, bl, E, F, bm, bn, aj, bo, ak, al, c0 int32
	var bp, c1, c2, bq, c3, c4, am, an, br, c5, c6, bs, ao, bt, bu, bv int32
	var bw, ap, bx, aq, ar, c7, by, c8, c9, bz, da, db, as, at, bA, dc int32
	var dd, bB, au, bC, bD, av, bE, de, df, bF, aw, bG, ax, ay, dg, bH int32
	var dh, di, bI, dj, dk, az, aA, bJ, dl, dm, bK, aB, bL, bM, bN, dn int32
	var do, bO, bP, aC, bQ, aD, aE, dp, bR, dq, dr, bS, ds, dt, aF, aG int32
	var bT, du, dv, bU, aH, bV, bW, bX, dw, dx, c, f, g, dy, bY, aI int32
	var dz, dA, dB, dC, dD, bZ, dE, dF, b0, b1, dG, dH, dI, dJ, dK, dL int32
	var dM, b2, dN, dO, b3, dP, G, h, dQ, dR, b4, dS, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, b5, d1, d2, d3, b6, d4, H, d5, aJ, d6, d7, d8 int32
	var d9, ea, b7, eb, ec, b8, b9, ed, ee, ef, eg, eh, ei, ej, ca, ek int32
	var el, cb, em, I, i, en, eo, cc, ep, eq, er, es, et, eu, ev, ew int32
	var ex, cd, ey, ez, eA, ce, cf, eB, aK, eC, eD, eE, eF, eG, eH, eI int32
	var cg, eJ, eK, aL, J, eL, eM, eN, eO, eP, eQ, eR, ch, eS, eT, ci int32
	var eU, cj, eV, eW, eX, eY, eZ, e0, e1, e2, ck, e3, e4, e5, e6, e7 int32
	var aM, aN, aO, e8, e9, fa, fb, fc, fd, K, fe, ff, fg int32
	L = 0
	cl = m.G1
	if cl == 2 {
		goto j
	}
	e = l0
	d = l1
	aP = L
	aQ = L
k:
	cu = m.G1
	if cu == 2 {
		goto l
	}
	k = L
m:
	cB = m.G1
	if cB == 0 {
		goto n
	}
	f = aP
	g = aQ
o:
	dy = m.G1
	bY = 0
	if base.B2i32(dy == bY)|base.B2i32(k == bY) != 0 {
		goto p
	}
	H = e
q:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	aK = d
s:
	eC = m.G1
	if eC == 0 {
		goto t
	}
u:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	e7 = m.G1
	if e7 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	cr = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = cq
	d = ct
	aP = cr
	aQ = cs
	goto k
b:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = aO
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aM
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = g
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 16
	m.StepsLeft = b
	return 0
l:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	k = cA
	goto m
n:
	cC = m.G0
	N = cC - 16
	m.G0 = N
	l = 0
	if e == d {
		c = l
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = 8
	aS = 127
	O = int32(uint32(cD)>>(uint(aR)%32)) & aS
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if O != int32(uint32(cE)>>(uint(aR)%32))&aS {
		goto y
	}
	switch O - 59 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	default:
	case 9:
		goto E
	case 42:
		goto F
	case 50:
		goto G
	case 51:
		goto H
	case 52:
		goto I
	}
	f = O
	g = N
	goto o
a:
	m.G0 = N + 16
	m.StepsLeft = b
	return c
y:
	c = -1
	goto a
I:
	bX = 24
	dw = *(*int32)(unsafe.Add(a, uint32(e+bX)))
	dx = *(*int32)(unsafe.Add(a, uint32(d+bX)))
	c = base.B2i32(dw != dx)
	goto a
H:
	bO = 1
	bP = 24
	aC = *(*int32)(unsafe.Add(a, uint32(e+bP)))
	bQ = 8
	aD = *(*int32)(unsafe.Add(a, uint32(aC+bQ)))
	aE = *(*int32)(unsafe.Add(a, uint32(d+bP)))
	dp = *(*int32)(unsafe.Add(a, uint32(aE+bQ)))
	if aD != dp {
		c = bO
		goto a
	}
	bR = 4
	dq = *(*int32)(unsafe.Add(a, uint32(aC+bR)))
	dr = *(*int32)(unsafe.Add(a, uint32(aE+bR)))
	if dq != dr {
		c = bO
		goto a
	}
	bS = 12
	ds = *(*int32)(unsafe.Add(a, uint32(aC+bS)))
	dt = *(*int32)(unsafe.Add(a, uint32(aE+bS)))
	if aD != 0 {
		goto J
	}
K:
	bW = 0
L:
	c = base.B2i32(bW != 0)
	goto a
G:
	bN = 4
	dn = *(*int32)(unsafe.Add(a, uint32(e+bN)))
	do = *(*int32)(unsafe.Add(a, uint32(d+bN)))
	c = base.B2i32(dn != do)
	goto a
E:
	av = 1
	bE = 28
	de = *(*int32)(unsafe.Add(a, uint32(e+bE)))
	df = *(*int32)(unsafe.Add(a, uint32(d+bE)))
	if de != df {
		c = av
		goto a
	}
	bF = 24
	aw = *(*int32)(unsafe.Add(a, uint32(e+bF)))
	bG = 8
	ax = *(*int32)(unsafe.Add(a, uint32(aw+bG)))
	ay = *(*int32)(unsafe.Add(a, uint32(d+bF)))
	dg = *(*int32)(unsafe.Add(a, uint32(ay+bG)))
	if ax != dg {
		c = av
		goto a
	}
	bH = 4
	dh = *(*int32)(unsafe.Add(a, uint32(aw+bH)))
	di = *(*int32)(unsafe.Add(a, uint32(ay+bH)))
	if dh != di {
		c = av
		goto a
	}
	bI = 12
	dj = *(*int32)(unsafe.Add(a, uint32(aw+bI)))
	dk = *(*int32)(unsafe.Add(a, uint32(ay+bI)))
	if ax != 0 {
		goto M
	}
N:
	bM = 0
O:
	c = base.B2i32(bM != 0)
	goto a
F:
	bv = 1
	bw = 24
	ap = *(*int32)(unsafe.Add(a, uint32(e+bw)))
	bx = 8
	aq = *(*int32)(unsafe.Add(a, uint32(ap+bx)))
	ar = *(*int32)(unsafe.Add(a, uint32(d+bw)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ar+bx)))
	if aq != c7 {
		c = bv
		goto a
	}
	by = 4
	c8 = *(*int32)(unsafe.Add(a, uint32(ap+by)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ar+by)))
	if c8 != c9 {
		c = bv
		goto a
	}
	bz = 12
	da = *(*int32)(unsafe.Add(a, uint32(ap+bz)))
	db = *(*int32)(unsafe.Add(a, uint32(ar+bz)))
	if aq != 0 {
		goto P
	}
Q:
	bD = 0
R:
	c = base.B2i32(bD != 0)
	goto a
D:
	bm = 1
	bn = 24
	aj = *(*int32)(unsafe.Add(a, uint32(e+bn)))
	bo = 8
	ak = *(*int32)(unsafe.Add(a, uint32(aj+bo)))
	al = *(*int32)(unsafe.Add(a, uint32(d+bn)))
	c0 = *(*int32)(unsafe.Add(a, uint32(al+bo)))
	if ak != c0 {
		c = bm
		goto a
	}
	bp = 4
	c1 = *(*int32)(unsafe.Add(a, uint32(aj+bp)))
	c2 = *(*int32)(unsafe.Add(a, uint32(al+bp)))
	if c1 != c2 {
		c = bm
		goto a
	}
	bq = 12
	c3 = *(*int32)(unsafe.Add(a, uint32(aj+bq)))
	c4 = *(*int32)(unsafe.Add(a, uint32(al+bq)))
	if ak != 0 {
		goto S
	}
T:
	bu = 0
U:
	c = base.B2i32(bu != 0)
	goto a
C:
	B = 1
	bd = 28
	cS = *(*int32)(unsafe.Add(a, uint32(e+bd)))
	cT = *(*int32)(unsafe.Add(a, uint32(d+bd)))
	if cS != cT {
		c = B
		goto a
	}
	be = 32
	cU = *(*int32)(unsafe.Add(a, uint32(e+be)))
	cV = *(*int32)(unsafe.Add(a, uint32(d+be)))
	if cU != cV {
		c = B
		goto a
	}
	bf = 36
	cW = *(*int32)(unsafe.Add(a, uint32(e+bf)))
	cX = *(*int32)(unsafe.Add(a, uint32(d+bf)))
	if cW != cX {
		c = B
		goto a
	}
	bg = 40
	cY = *(*int32)(unsafe.Add(a, uint32(e+bg)))
	cZ = *(*int32)(unsafe.Add(a, uint32(d+bg)))
	if cY != cZ {
		c = B
		goto a
	}
	bh = 24
	bi = *(*int32)(unsafe.Add(a, uint32(e+bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(d+bh)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if C == 0 {
		E = af
		F = C
		goto c
	}
	if af != C {
		E = af
		F = C
		goto c
	}
	bk = 1
	ag = bi + bk
	ah = bj + bk
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if D == 0 {
		E = ai
		F = D
		goto c
	}
	bl = 1
	if ai == D {
		ag = ag + bl
		ah = ah + bl
		goto V
	}
	E = ai
	F = D
c:
	c = base.B2i32(F-E != 0)
	goto a
B:
	aa = 1
	a5 = 28
	cM = *(*int32)(unsafe.Add(a, uint32(e+a5)))
	cN = *(*int32)(unsafe.Add(a, uint32(d+a5)))
	if cM != cN {
		c = aa
		goto a
	}
	a6 = 32
	cO = *(*int32)(unsafe.Add(a, uint32(e+a6)))
	cP = *(*int32)(unsafe.Add(a, uint32(d+a6)))
	if cO != cP {
		c = aa
		goto a
	}
	a7 = 36
	cQ = *(*int32)(unsafe.Add(a, uint32(e+a7)))
	cR = *(*int32)(unsafe.Add(a, uint32(d+a7)))
	if cQ != cR {
		c = aa
		goto a
	}
	a8 = 24
	a9 = *(*int32)(unsafe.Add(a, uint32(e+a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(d+a8)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if x == 0 {
		z = ab
		A = x
		goto d
	}
	if ab != x {
		z = ab
		A = x
		goto d
	}
	bb = 1
	ac = a9 + bb
	ad = ba + bb
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if y == 0 {
		z = ae
		A = y
		goto d
	}
	bc = 1
	if ae == y {
		ac = ac + bc
		ad = ad + bc
		goto W
	}
	z = ae
	A = y
d:
	c = base.B2i32(A-z != 0)
	goto a
A:
	T = *(*int32)(unsafe.Add(a, uint32(e+24)))
	U = T
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if r == 0 {
		goto e
	}
	if r == 69 {
		goto e
	}
	if r == 101 {
		goto e
	}
	if 9 <= uint32((r-49)&255) {
		U = U + 1
		goto X
	}
Y:
	a1 = 28
	cK = *(*int32)(unsafe.Add(a, uint32(e+a1)))
	cL = *(*int32)(unsafe.Add(a, uint32(d+a1)))
	if cK != cL {
		goto Z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if t == 0 {
		v = W
		w = t
		goto f
	}
	if W != t {
		v = W
		w = t
		goto f
	}
	a3 = 1
	X = T + a3
	Y = a2 + a3
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if u == 0 {
		v = Z
		w = u
		goto f
	}
	a4 = 1
	if Z == u {
		X = X + a4
		Y = Y + a4
		goto aa
	}
	v = Z
	w = u
f:
	c = base.B2i32(w-v != 0)
	goto a
z:
	aT = 1
	aU = 28
	cF = *(*int32)(unsafe.Add(a, uint32(e+aU)))
	cG = *(*int32)(unsafe.Add(a, uint32(d+aU)))
	if cF != cG {
		c = aT
		goto a
	}
	aV = 32
	cH = *(*int32)(unsafe.Add(a, uint32(e+aV)))
	cI = *(*int32)(unsafe.Add(a, uint32(d+aV)))
	if cH != cI {
		c = aT
		goto a
	}
	aW = 24
	aX = *(*int32)(unsafe.Add(a, uint32(e+aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(d+aW)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if n == 0 {
		p = P
		q = n
		goto g
	}
	if P != n {
		p = P
		q = n
		goto g
	}
	aZ = 1
	Q = aX + aZ
	R = aY + aZ
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if o == 0 {
		p = S
		q = o
		goto g
	}
	a0 = 1
	if S == o {
		Q = Q + a0
		R = R + a0
		goto ab
	}
	p = S
	q = o
g:
	c = base.B2i32(q-p != 0)
	goto a
e:
	cJ = *(*int32)(unsafe.Add(a, uint32(d+24)))
	V = cJ
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if s == 0 {
		c = l
		goto a
	}
	if s == 69 {
		c = l
		goto a
	}
	if s == 101 {
		c = l
		goto a
	}
	if 8 < uint32((s-49)&255) {
		V = V + 1
		goto ac
	}
	goto Y
Z:
	c = 1
	goto a
S:
	am = c3
	an = c4
	br = ak
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bs = c5 - c6
	if bs != 0 {
		bu = bs
		goto U
	}
	ao = 1
	bt = br - ao
	if bt != 0 {
		am = am + ao
		an = an + ao
		br = bt
		goto ad
	}
	goto T
P:
	as = da
	at = db
	bA = aq
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bB = dc - dd
	if bB != 0 {
		bD = bB
		goto R
	}
	au = 1
	bC = bA - au
	if bC != 0 {
		as = as + au
		at = at + au
		bA = bC
		goto ae
	}
	goto Q
M:
	az = dj
	aA = dk
	bJ = ax
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bK = dl - dm
	if bK != 0 {
		bM = bK
		goto O
	}
	aB = 1
	bL = bJ - aB
	if bL != 0 {
		az = az + aB
		aA = aA + aB
		bJ = bL
		goto af
	}
	goto N
J:
	aF = ds
	aG = dt
	bT = aD
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bU = du - dv
	if bU != 0 {
		bW = bU
		goto L
	}
	aH = 1
	bV = bT - aH
	if bV != 0 {
		aF = aF + aH
		aG = aG + aH
		bT = bV
		goto ag
	}
	goto K
p:
	aI = 0
	dz = m.G1
	if dz == 2 {
		goto ah
	}
	b0 = aI
	b1 = aI
ai:
	dG = m.G1
	if dG == 2 {
		goto aj
	}
	b2 = aI
ak:
	dN = m.G1
	if dN == 0 {
		goto al
	}
	G = b0
	h = b1
am:
	dQ = m.G1
	if dQ == 0 {
		goto an
	}
ao:
	dR = m.G1
	b4 = 0
	if base.B2i32(dR == b4)|base.B2i32(b2 == b4) != 0 {
		goto ap
	}
aq:
	dT = m.G1
	if dT == 0 {
		goto ar
	}
as:
	dU = m.G1
	if dU == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d4 = m.G1
	if d4 == 1 {
		aM = e
		aN = d
		aO = 0
		goto b
	}
	H = b6
	goto q
ah:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 8
	dD = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(bZ)))
	dF = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	b0 = dF
	b1 = dE
	goto ai
au:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = h
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = G
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	b6 = 0
	goto h
aj:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	b2 = dM
	goto ak
al:
	dO = m.G0
	b3 = dO - 16
	m.G0 = b3
	m.StepsLeft = b - 1
	dP = Fn7279(m, f)
	a = m.M
	b = m.StepsLeft
	G = dP
	h = b3
	goto am
an:
	if G != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4989(m, 16907745, h)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto au
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.G0 = h + 16
	b6 = G
	goto h
r:
	aJ = 0
	d6 = m.G1
	if d6 == 2 {
		goto av
	}
	b8 = aJ
	b9 = aJ
aw:
	ed = m.G1
	if ed == 2 {
		goto ax
	}
	ca = aJ
ay:
	ek = m.G1
	if ek == 0 {
		goto az
	}
	I = b8
	i = b9
aA:
	en = m.G1
	if en == 0 {
		goto aB
	}
aC:
	eo = m.G1
	cc = 0
	if base.B2i32(eo == cc)|base.B2i32(ca == cc) != 0 {
		goto aD
	}
aE:
	eq = m.G1
	if eq == 0 {
		goto aF
	}
aG:
	er = m.G1
	if er == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cf = 1
	eB = m.G1
	if eB == cf {
		aM = H
		aN = d
		aO = cf
		goto b
	}
	aK = ce
	goto s
av:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 8
	ea = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(b7)))
	ec = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	b8 = ec
	b9 = eb
	goto aw
aI:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = i
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = I
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 8
	ce = 0
	goto i
ax:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ca = ej
	goto ay
az:
	el = m.G0
	cb = el - 16
	m.G0 = cb
	m.StepsLeft = b - 1
	em = Fn7279(m, f)
	a = m.M
	b = m.StepsLeft
	I = em
	i = cb
	goto aA
aB:
	if I != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4989(m, 16907745, i)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto aI
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.G0 = i + 16
	ce = I
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	goto u
v:
	eE = m.G1
	if eE == 2 {
		goto aJ
	}
	aL = 16819555
	J = g
aK:
	eL = m.G1
	if eL == 2 {
		goto aL
	}
	ch = 0
aM:
	eS = m.G1
	if eS == 0 {
		goto aN
	}
aO:
	eU = m.G1
	cj = 0
	if base.B2i32(eU == cj)|base.B2i32(ch == cj) != 0 {
		goto aP
	}
aQ:
	eW = m.G1
	if eW == 0 {
		goto aR
	}
aS:
	e6 = m.G1
	if e6 == 1 {
		aM = H
		aN = aK
		aO = 2
		goto b
	}
	goto w
aJ:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 8
	eI = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	eK = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	aL = eJ
	J = eK
	goto aK
aT:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aL
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = J
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	goto aS
aL:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	ch = eR
	goto aM
aN:
	eT = m.G0
	ci = eT - 16
	m.G0 = ci
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = J
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4987(m, aL, J)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto aT
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4990(m)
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
func Fn8656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, dH, dI, dJ, dK, dL, v, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, g, d, B, C, a9, D, b3, b4, b5, b6, dW, dX, dY, dZ, d0 int32
	var d1, d2, h, d3, d4, ba, x, e, bb, d5, aq, b7, ar, as, d6, b8 int32
	var b9, at, d7, d8, d9, ea, eb, au, ec, ed, ee, ef, bc, ca, cb, cc int32
	var eg, eh, ei, ej, ek, el, em, cd, en, eo, bd, Y, ep, E, eq, er int32
	var es, et, eu, ev, ce, ew, ex, be, ey, cf, ez, bf, eA, av, bg, bh int32
	var bi, eB, cg, ch, eC, eD, eE, eF, eG, eH, eI, eJ, aw, eK, eL, eM int32
	var eN, eO, Z, t, eP, ci, cj, eQ, ax, bj, eR, eS, bk, eT, eU, ay int32
	var ck, cl, A, az, y, eV, cm, cn, aA, aB, eW, aa, eX, eY, eZ, e0 int32
	var e1, F, e2, e3, e4, e5, e6, e7, e8, bl, ab, bm, co, cp, aC, aD int32
	var e9, fa, fb, fc, fd, fe, ff, aE, fg, fh, cq, aF, aG, fi, fj, aH int32
	var fk, cr, cs, fl, fm, ac, fn, ct, aI, fo, cu, fp, cv, fq, G, fr int32
	var cw, fs, cx, bn, bo, ft, fu, fv, bp, fw, bq, br, bs, bt, bu, fx int32
	var fy, fz, fA, fB, fC, H, fD, fE, fF, cy, cz, fG, cA, cB, I, fH int32
	var aJ, aK, fI, fJ, fK, i, fL, ad, fM, aL, fN, bv, cC, fO, cD, fP int32
	var aM, fQ, cE, aN, fR, fS, fT, fU, fV, aO, fW, fX, fY, fZ, bw, cF int32
	var cG, cH, f0, f1, f2, f3, f4, f5, f6, cI, f7, f8, bx, ae, f9, J int32
	var ga, gb, gc, gd, ge, gf, cJ, gg, gh, by, gi, cK, gj, bz, gk, aP int32
	var bA, bB, bC, gl, cL, cM, gm, gn, gp, gq, gr, gs, gt, gu, aQ, gv int32
	var gw, gx, gy, gz, j, gA, cN, gB, Q, gC, K, gD, gE, gF, gG, cO int32
	var gH, gI, bD, gJ, cP, gK, bE, gL, gM, cQ, R, gN, gO, cR, gP, gQ int32
	var cS, cT, bF, gR, gS, bG, cU, gT, aR, aS, gU, gV, gW, c, gX, gY int32
	var gZ, g0, S, u, f, g1, g2, g3, g4, g5, g6, g7, g8, cV, g9, ha int32
	var z, hb, hc, af, bH, hd, he, hf, hg, ag, cW, bI, hh, hi, ah, bJ int32
	var hj, hk, hl, hm, hn, cX, ho, hp, hq, hr, hs, ht, hu, hv, hw, bK int32
	var hx, bL, cY, hy, cZ, hz, aT, hA, aU, hB, c0, hC, hD, hE, hF, hG int32
	var c1, hH, hI, L, c2, hJ, hK, hL, hM, hN, hO, hP, c3, hQ, hR, bM int32
	var hS, hT, bN, hU, c4, c5, hV, hW, c6, c7, hX, hY, hZ, h0, h1, h2 int32
	var h3, c8, h4, h5, h6, c9, h7, N, h8, T, h9, ia, ib, ic, id, aV int32
	var ie, da, ig, ih, ii, ij, ik, db, il, im, O, U, in, io, ip, iq int32
	var ir, is, it, dc, iu, dd, iv, iw, de, ix, iy, iz, iA, iB, iC, iD int32
	var iE, df, iF, iG, iH, dg, iI, bO, iJ, dh, bP, iK, di, dj, bQ, V int32
	var iL, W, iM, iN, iO, iP, aW, iQ, iR, iS, iT, iU, aX, iV, iW, iX int32
	var iY, bR, dk, dl, dm, iZ, i0, i1, i2, i3, i4, i5, dn, i6, i7, bS int32
	var ai, i8, P, i9, ja, jb, jc, jd, je, do, jf, jg, bT, jh, dp, ji int32
	var bU, jj, aY, bV, bW, bX, jk, dq, dr, jl, jm, jn, jo, jp, jq, jr int32
	var js, aZ, jt, ju, jv, jw, jx, ds, dt, a0, a1, aj, a2, a3, a4, a5 int32
	var jy, a6, ak, al, am, an, ao, ap, jz, jA, a7, jB, jC, jD, du, dv int32
	var bY, dw, dx, dy, dz, jE, bZ, jF, dA, jG, jH, jI, jJ, jK, dB, jL int32
	var jM, b0, dC, jN, jO, jP, jQ, jR, jS, jT, dD, jU, jV, a8, jW, b1 int32
	var b2, jX, dE, jY, jZ, j0, j1, j2, j3, j4, j5, dF, j6, j7, j8, j9 int32
	var ka, k, l, n, o, p, q, r, s, kb, kc, kd, ke, kf, kg, w int32
	var kh, ki, kj int32
	var dG, kk, kl int64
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
	b3 = X
	b4 = X
	b5 = X
	b6 = X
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
	x = b3
	e = b4
	bb = b5
H:
	d5 = m.G1
	if d5|bb == 0 {
		goto I
	}
	ar = bb
	as = b6
J:
	d6 = m.G1
	b8 = 0
	if base.B2i32(d6 == b8)|base.B2i32(h == b8) != 0 {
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
	cA = aB
T:
	cB = aA
	I = cA
U:
	fH = m.G1
	if fH == 0 {
		goto V
	}
	aJ = A
	aK = cB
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
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(h == 3) != 0 {
		goto ad
	}
ae:
	gz = m.G1
	if gz == 0 {
		a0 = aM
		a1 = d
		aj = i
		a2 = ad
		a3 = I
		a4 = y
		a5 = t
		goto d
	}
	j = aM
af:
	gA = m.G1
	if gA == 0 {
		goto ag
	}
	aR = ad
	aS = I
ah:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(h == 4) != 0 {
		goto ai
	}
	c = aS
aj:
	gX = m.G1
	if gX == 0 {
		goto ak
	}
	S = aR
	u = y
	f = t
al:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(h == 5) != 0 {
		goto am
	}
an:
	hw = m.G1
	if hw == 0 {
		goto ao
	}
	aT = S
ap:
	hA = m.G1
	if hA == 0 {
		goto aq
	}
	aU = aT
ar:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(h == 6) != 0 {
		goto as
	}
	N = d
at:
	h8 = m.G1
	if h8 == 0 {
		goto au
	}
	T = aU
av:
	h9 = m.G1
	if h9 == 0 {
		goto aw
	}
ax:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(h == 7) != 0 {
		goto ay
	}
e:
	ic = m.G1
	if ic == 0 {
		goto az
	}
	aV = N
aA:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(h == 8) != 0 {
		goto aB
	}
	bO = aV
aC:
	iJ = m.G1
	if iJ == 0 {
		bQ = bO
		V = T
		goto n
	}
	dh = bO
	bP = T
aD:
	iK = m.G1
	if iK == 0 {
		goto aE
	}
	dj = dh
aF:
	bQ = dj
	V = bP
n:
	iL = m.G1
	if iL == 0 {
		goto aG
	}
	W = bQ
aH:
	iM = m.G1
	if iM == 0 {
		goto aI
	}
aJ:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(h == 9) != 0 {
		goto aK
	}
f:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(h == 10) != 0 {
		goto aL
	}
aM:
	jx = m.G1
	if jx == 0 {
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
	jy = m.G1
	if jy == 0 {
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
	jz = m.G1
	if jz == 0 {
		goto aQ
	}
	a7 = a6
aR:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(h == 11) != 0 {
		goto aS
	}
aT:
	jD = m.G1
	if jD == 0 {
		goto aU
	}
	du = a7
	dv = ak
	bY = al
	dw = am
	dx = an
	dy = ao
	dz = ap
aV:
	jE = m.G1
	if jE != 0 {
		goto aW
	}
	bZ = bY << 1
aX:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(h == 12) != 0 {
		goto aY
	}
aZ:
	ka = m.G1
	if ka == 0 {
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
	b3 = dR
	b4 = dS
	b5 = dT
	b6 = dU
	goto D
a:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = s
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(kg)))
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
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 40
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
	b7 = base.B2i32(B <= aq)
	if B <= aq {
		Z = b7
		t = aq
		goto N
	}
	ar = b7
	as = aq
	goto J
K:
	b9 = 2
	at = 0
	d7 = m.G1
	if d7 == b9 {
		goto a1
	}
	bc = b9
	ca = at
	cb = at
	cc = at
a2:
	eg = m.G1
	if eg == 2 {
		goto a3
	}
	cd = at
a4:
	en = m.G1
	if en == 0 {
		goto a5
	}
	bg = ca
	bh = cb
	bi = cc
a6:
	eB = m.G1
	cg = 0
	if base.B2i32(eB == cg)|base.B2i32(cd == cg) != 0 {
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
	ca = ed
	cb = ef
	cc = ee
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
	cd = em
	goto a4
a5:
	eo = m.G0
	bd = eo - 16
	m.G0 = bd
	Y = *(*int32)(unsafe.Add(a, _consts[26]))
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
	ce = E + 28
	ew = *(*int32)(unsafe.Add(a, uint32(Y)))
	ex = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if uint32(ce) < uint32(ew+ex<<2) {
		E = ce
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
	cf = be
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cf-4)))
	bf = ez & -4
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if eA&2 == 0 {
		cf = bf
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
	ch = 1
	m.StepsLeft = b - 1
	Fn10778(m, bh, bg, ch, bc)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == ch {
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
	ci = t
bi:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ci
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	eQ = base.B2i32(cj&2 == 0)
	if cj&2 == 0 {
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
	ck = 4
	if ck < ay {
		goto bl
	}
	cl = ck
bm:
	A = cl
	az = ay
	y = base.B2i32(127 < ay)
	goto P
bh:
	ci = 0
	goto bi
bj:
	eS = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = eS
	goto bk
bl:
	cl = ay
	goto bm
Q:
	if y == 0 {
		goto bn
	}
	if 536870912 <= uint32(az) {
		du = g
		dv = d
		bY = A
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
	cm = (A<<3 + 15) & -16
	cn = x - cm
	m.G0 = cn
	cB = cm
	I = cn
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
	co = aa
	cp = aa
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
	aF = co
	aG = cp
bt:
	fi = m.G1
	if fi == 0 {
		goto bu
	}
	aH = bl
bv:
	fk = m.G1
	cr = 0
	if base.B2i32(fk == cr)|base.B2i32(aE == cr) != 0 {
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
	G = aI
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
	cz = 1
	fG = m.G1
	if fG == cz {
		k = g
		l = d
		n = A
		o = aA
		p = aB
		q = y
		r = t
		s = cz
		goto a
	}
	cA = cy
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
	co = e4
	cp = e5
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
	H = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bq
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = bt
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 28
	cy = 0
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
	cq = fh - 16
	m.G0 = cq
	aF = base.B2i32(0 <= ab)
	aG = cq
	goto bt
bu:
	if aF != 0 {
		ac = bl
		goto bz
	}
	fj = *(*int32)(unsafe.Add(a, _consts[12]))
	aH = fj
	goto bv
bw:
	cs = 0
	m.StepsLeft = b - 1
	Fn4959(m, aH, 16967202, cs)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		bq = aH
		br = aF
		bs = aC
		bt = aD
		bu = cs
		goto i
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	m.StepsLeft = b - 1
	ct = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = ct
	aI = ct
	goto bB
bC:
	cu = 0
	m.StepsLeft = b - 1
	fp = Fn5518(m, aI, cu, 32794, 1610612736, cu, 16)
	a = m.M
	b = m.StepsLeft
	cv = 1
	fq = m.G1
	if fq == cv {
		bq = ac
		br = aI
		bs = aC
		bt = aD
		bu = cv
		goto i
	}
	G = fp
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5528(m, G)
	a = m.M
	b = m.StepsLeft
	cw = G + 12
	fs = 0
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(fs)
	cx = G + 4
	*(*int64)(unsafe.Add(a, uint32(cx))) = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = G
	bn = cw
	bo = cx
	goto bF
bG:
	m.StepsLeft = b - 1
	fu = Fn5695(m, ab)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		bq = ac
		br = G
		bs = bn
		bt = bo
		bu = 2
		goto i
	}
	bp = fu
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(G+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(bm)
	m.G0 = aG + 16
	cy = bp
	goto p
V:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I + A<<2
	aJ = e + 4
	aK = e + 24
	goto W
X:
	m.StepsLeft = b - 1
	fJ = Fn8650(m, g, d, 4131, aK, aJ)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		k = g
		l = d
		n = aJ
		o = aK
		p = I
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
	bv = *(*int32)(unsafe.Add(a, uint32(aL)))
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = cC
	if bv == cC {
		goto q
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	cD = bv + 4
	fP = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int64)(unsafe.Add(a, uint32(cD))) = 0
	m.StepsLeft = b - 1
	Fn5720(m, fP, fO)
	a = m.M
	b = m.StepsLeft
q:
	aM = aL
	goto ac
ad:
	cE = 2
	aN = 0
	fR = m.G1
	if fR == cE {
		goto bJ
	}
	bw = cE
	cF = aN
	cG = aN
	cH = aN
bK:
	f0 = m.G1
	if f0 == 2 {
		goto bL
	}
	cI = aN
bM:
	f7 = m.G1
	if f7 == 0 {
		goto bN
	}
	bA = cF
	bB = cG
	bC = cH
bO:
	gl = m.G1
	cL = 0
	if base.B2i32(gl == cL)|base.B2i32(cI == cL) != 0 {
		goto bP
	}
bQ:
	gn = m.G1
	if gn == 0 {
		goto bR
	}
r:
	gy = m.G1
	if gy == 1 {
		k = aM
		l = d
		n = i
		o = ad
		p = I
		q = y
		r = t
		s = 3
		goto a
	}
	goto ae
bJ:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 16
	fV = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(aO)))
	fX = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	bw = fW
	cF = fX
	cG = fZ
	cH = fY
	goto bK
bS:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bw
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bB
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	goto r
bL:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cI = f6
	goto bM
bN:
	f8 = m.G0
	bx = f8 - 16
	m.G0 = bx
	ae = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = ae
	f9 = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	J = f9
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = *(*int32)(unsafe.Add(a, uint32(J)))
	if ga != 0 {
		goto bU
	}
bV:
	gc = *(*int32)(unsafe.Add(a, uint32(J+16)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if gd&2147418113 == 1717960705 {
		goto bW
	}
	cJ = J + 28
	gg = *(*int32)(unsafe.Add(a, uint32(ae)))
	gh = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if uint32(cJ) < uint32(gg+gh<<2) {
		J = cJ
		goto bT
	}
	aP = 0
j:
	bA = aP
	bB = ae
	bC = bx
	goto bO
bX:
	by = *(*int32)(unsafe.Add(a, uint32(J+16)))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if gi&2 != 0 {
		aP = by
		goto j
	}
	cK = by
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cK-4)))
	bz = gj & -4
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if gk&2 == 0 {
		cK = bz
		goto bY
	}
	aP = bz
	goto j
bU:
	gb = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if gb != 0 {
		goto bX
	}
	goto bV
bW:
	ge = *(*int32)(unsafe.Add(a, uint32(J+8)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge+4)))
	aP = gf
	goto j
bP:
	cM = 1
	m.StepsLeft = b - 1
	Fn10778(m, bB, bA, cM, bw)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == cM {
		goto bS
	}
	goto bQ
bR:
	m.G0 = bC + 16
	goto r
ag:
	if D != 0 {
		goto bZ
	}
b0:
	gB = m.G0
	Q = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(gB-16)+12)) = Q
	gC = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	K = gC
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = *(*int32)(unsafe.Add(a, uint32(K)))
	if gD != 0 {
		goto b2
	}
b3:
	gF = *(*int32)(unsafe.Add(a, uint32(K+16)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	if gG&2147418113 == 1717960705 {
		goto b4
	}
	cO = K + 28
	gH = *(*int32)(unsafe.Add(a, uint32(Q)))
	gI = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if uint32(cO) < uint32(gH+gI<<2) {
		K = cO
		goto b1
	}
k:
	cS = Q + 68
b5:
	cT = 2
	bF = *(*int32)(unsafe.Add(a, uint32(cS)))
	if bF == 0 {
		bG = cT
		goto s
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gR&126976 != 8192 {
		bG = cT
		goto s
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	bG = gS
s:
	cU = bG
b6:
	gT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = gT
	aS = cU
	goto ah
bZ:
	cN = *(*int32)(unsafe.Add(a, uint32(D)))
	if cN != 2 {
		cU = cN
		goto b6
	}
	goto b0
t:
	cS = R - 8
	goto b5
l:
	gN = *(*int32)(unsafe.Add(a, uint32(Q - -64)))
	if gN == R {
		goto k
	}
	gO = *(*int32)(unsafe.Add(a, uint32(R)))
	cR = 5
	if gO&cR != cR {
		goto t
	}
	gP = *(*int32)(unsafe.Add(a, uint32(R+4)))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+1)))
	if gQ&1 == 0 {
		goto t
	}
	goto k
b4:
	gM = *(*int32)(unsafe.Add(a, uint32(K+8)))
	cQ = *(*int32)(unsafe.Add(a, uint32(gM+4)))
	if cQ == 0 {
		goto k
	}
	R = cQ
	goto l
b7:
	bD = *(*int32)(unsafe.Add(a, uint32(K+16)))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if gJ&2 != 0 {
		R = bD
		goto l
	}
	cP = bD
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = *(*int32)(unsafe.Add(a, uint32(cP-4)))
	bE = gK & -4
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if gL&2 == 0 {
		cP = bE
		goto b8
	}
	R = bE
	goto l
b2:
	gE = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if gE != 0 {
		goto b7
	}
	goto b3
ai:
	m.StepsLeft = b - 1
	gV = Fn8643(m, aS, aR)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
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
	c = gV
	goto aj
ak:
	gY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = g0
	u = gZ
	f = gY
	goto al
am:
	g2 = m.G1
	if g2 == 2 {
		goto b9
	}
	cV = 0
ca:
	g9 = m.G1
	if g9 == 0 {
		goto cb
	}
cc:
	hn = m.G1
	cX = 0
	if base.B2i32(hn == cX)|base.B2i32(cV == cX) != 0 {
		goto cd
	}
ce:
	hp = m.G1
	if hp == 0 {
		goto cf
	}
u:
	hv = m.G1
	if hv == 1 {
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
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = 0
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	goto u
b9:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	cV = g8
	goto ca
cb:
	ha = m.G0
	z = ha - 16
	m.G0 = z
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if hb&32 != 0 {
		goto ch
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if f<<1 <= hg {
		goto ci
	}
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = dG
	*(*int64)(unsafe.Add(a, uint32(z))) = dG
	m.StepsLeft = b - 1
	hi = Fn8866(m, z, f)
	a = m.M
	b = m.StepsLeft
	if hi != 0 {
		goto v
	}
	ah = f << 2
	if ah == 0 {
		goto w
	}
	bJ = 0
	hj = base.B2i32(ah == bJ)
	if hj == bJ {
		goto cj
	}
ck:
	if ah == bJ {
		goto w
	}
	hl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	base.MemoryCopy(m, hl, S, ah)
w:
	kk = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(c+44))) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c+36))) = kl
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = hm | 8192
b:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = f
	m.G0 = z + 16
	goto u
v:
	goto cc
ch:
	m.StepsLeft = b - 1
	hc = Fn8866(m, c+36, f)
	a = m.M
	b = m.StepsLeft
	if hc != 0 {
		goto v
	}
	af = f << 2
	if af == 0 {
		goto b
	}
	bH = 0
	hd = base.B2i32(af == bH)
	if hd == bH {
		goto cl
	}
cm:
	if af == bH {
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c+48)))
	base.MemoryCopy(m, hf, S, af)
	goto b
cl:
	he = *(*int32)(unsafe.Add(a, uint32(c+44)))
	base.MemoryCopy(m, he, u, af)
	goto cm
ci:
	ag = f << 2
	if ag == 0 {
		goto b
	}
	cW = c + 36
	bI = 0
	hh = base.B2i32(ag == bI)
	if hh == bI {
		goto cn
	}
co:
	if ag == bI {
		goto b
	}
	base.MemoryCopy(m, cW+f<<2, S, ag)
	goto b
cn:
	base.MemoryCopy(m, cW, u, ag)
	goto co
cj:
	hk = *(*int32)(unsafe.Add(a, uint32(z)+8))
	base.MemoryCopy(m, hk, u, ah)
	goto ck
cd:
	m.StepsLeft = b - 1
	Fn5507(m)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		goto cg
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bK = e + 20
	hx = *(*int32)(unsafe.Add(a, uint32(bK)))
	if hx == 0 {
		goto x
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(bK))) = cY
	if bL == cY {
		goto x
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bL+8)))
	cZ = bL + 4
	hz = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(cZ))) = 0
	m.StepsLeft = b - 1
	Fn5720(m, hz, hy)
	a = m.M
	b = m.StepsLeft
x:
	aT = base.B2i32(a9 == 0)
	goto ap
aq:
	if aT != 0 {
		dh = d
		bP = aT
		goto aD
	}
	aU = c + 12
	goto ar
as:
	c0 = 0
	hC = m.G1
	if hC == 2 {
		goto cp
	}
	L = d
	c2 = c0
cq:
	hJ = m.G1
	if hJ == 2 {
		goto cr
	}
	c3 = c0
cs:
	hQ = m.G1
	if hQ == 0 {
		goto ct
	}
	bM = c2
cu:
	hS = m.G1
	if hS == 0 {
		goto cv
	}
	bN = bM
cw:
	hU = m.G1
	c4 = 0
	if base.B2i32(hU == c4)|base.B2i32(c3 == c4) != 0 {
		goto cx
	}
	c6 = L
cy:
	c7 = c6
cz:
	hX = m.G1
	if hX == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	h7 = m.G1
	if h7 == 1 {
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
	N = c9
	goto at
cp:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 8
	hG = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = *(*int32)(unsafe.Add(a, uint32(c1)))
	hI = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	L = hH
	c2 = hI
	goto cq
cB:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = 0
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = L
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = bN
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 8
	c9 = 0
	goto y
cr:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	c3 = hP
	goto cs
ct:
	hR = *(*int32)(unsafe.Add(a, uint32(L)))
	bM = base.B2i32(hR&18432 == 2048)
	goto cu
cv:
	if bM != 0 {
		c7 = L
		goto cz
	}
	m.StepsLeft = b - 1
	hT = Fn7494(m, L)
	a = m.M
	b = m.StepsLeft
	bN = hT
	goto cw
cx:
	c5 = 1
	m.StepsLeft = b - 1
	hV = Fn9395(m, bN, L, c5)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == c5 {
		goto cB
	}
	c6 = hV
	goto cy
cA:
	c9 = c7
	goto y
au:
	*(*int32)(unsafe.Add(a, uint32(aU))) = N
	T = base.B2i32(N == 0)
	goto av
aw:
	if T != 0 {
		goto e
	}
	if N&3 != 0 {
		goto e
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5526(m, c, N)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		k = j
		l = N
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
	id = *(*int32)(unsafe.Add(a, _consts[54]))
	aV = id
	goto aA
aB:
	da = 0
	ig = m.G1
	if ig == 2 {
		goto cC
	}
	O = c
	U = aV
cD:
	in = m.G1
	if in == 2 {
		goto cE
	}
	dc = da
cF:
	iu = m.G1
	if iu != 0 {
		goto cG
	}
	dd = base.B2i32(O == 0)
cH:
	iv = m.G1
	if iv == 0 {
		goto cI
	}
cJ:
	iw = m.G1
	de = 0
	if base.B2i32(iw == de)|base.B2i32(dc == de) != 0 {
		goto cK
	}
c:
	iy = m.G1
	if iy == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	iI = m.G1
	if iI == 1 {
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
	bO = dg
	goto aC
cC:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 8
	ik = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(db)))
	im = *(*int32)(unsafe.Add(a, uint32(db)+4))
	O = il
	U = im
	goto cD
cM:
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = 0
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 4
	iE = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(df))) = O
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = U
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 8
	dg = 0
	goto z
cE:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 4
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	dc = it
	goto cF
cG:
	dd = da
	goto cH
cI:
	if dd != 0 {
		goto c
	}
	if O&3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O+4))) = U
	if U == 0 {
		goto c
	}
	if U&3 != 0 {
		goto c
	}
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn5526(m, O, U)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		goto cM
	}
	goto c
cL:
	dg = O
	goto z
aE:
	di = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if di != 0 {
		bQ = di
		V = bP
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
	Fn5526(m, c, j)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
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
	iQ = m.G1
	if iQ == 2 {
		goto cN
	}
	bR = c
	dk = aW
	dl = aW
	dm = aW
cO:
	iZ = m.G1
	if iZ == 2 {
		goto cP
	}
	dn = aW
cQ:
	i6 = m.G1
	if i6 == 0 {
		goto cR
	}
	bV = dk
	bW = dl
	bX = dm
cS:
	jk = m.G1
	dq = 0
	if base.B2i32(jk == dq)|base.B2i32(dn == dq) != 0 {
		goto cT
	}
cU:
	jm = m.G1
	if jm == 0 {
		goto cV
	}
B:
	jw = m.G1
	if jw == 1 {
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
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 16
	iU = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(aX)))
	iW = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	bR = iV
	dk = iW
	dl = iY
	dm = iX
	goto cO
cW:
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = 0
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 4
	js = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bR
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = bW
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 16
	goto B
cP:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	dn = i5
	goto cQ
cR:
	i7 = m.G0
	bS = i7 - 16
	m.G0 = bS
	ai = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = ai
	i8 = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	P = i8
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if i9 != 0 {
		goto cY
	}
cZ:
	jb = *(*int32)(unsafe.Add(a, uint32(P+16)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	if jc&2147418113 == 1717960705 {
		goto c0
	}
	do = P + 28
	jf = *(*int32)(unsafe.Add(a, uint32(ai)))
	jg = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if uint32(do) < uint32(jf+jg<<2) {
		P = do
		goto cX
	}
	aY = 0
m:
	bV = aY
	bW = ai
	bX = bS
	goto cS
c1:
	bT = *(*int32)(unsafe.Add(a, uint32(P+16)))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if jh&2 != 0 {
		aY = bT
		goto m
	}
	dp = bT
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = *(*int32)(unsafe.Add(a, uint32(dp-4)))
	bU = ji & -4
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if jj&2 == 0 {
		dp = bU
		goto c2
	}
	aY = bU
	goto m
cY:
	ja = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if ja != 0 {
		goto c1
	}
	goto cZ
c0:
	jd = *(*int32)(unsafe.Add(a, uint32(P+8)))
	je = *(*int32)(unsafe.Add(a, uint32(jd+4)))
	aY = je
	goto m
cT:
	dr = 1
	m.StepsLeft = b - 1
	Fn10778(m, bW, bV, dr, bR)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == dr {
		goto cW
	}
	goto cU
cV:
	m.G0 = bX + 16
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
	jA = *(*int32)(unsafe.Add(a, _consts[13]))
	a7 = jA
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4959(m, a7, 16832569, 0)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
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
	bZ = du
	goto aX
aY:
	dA = 0
	jG = m.G1
	if jG == 2 {
		goto c3
	}
	b0 = bZ
	dC = dA
c4:
	jN = m.G1
	if jN == 2 {
		goto c5
	}
	dD = dA
c6:
	jU = m.G1
	if jU == 0 {
		goto c7
	}
	b1 = b0
	b2 = dC
c8:
	jX = m.G1
	dE = 0
	if base.B2i32(jX == dE)|base.B2i32(dD == dE) != 0 {
		goto c9
	}
da:
	jZ = m.G1
	if jZ == 0 {
		goto db
	}
dc:
	j9 = m.G1
	if j9 == 1 {
		k = bZ
		l = dv
		n = bY
		o = dw
		p = dx
		q = dy
		r = dz
		s = 12
		goto a
	}
	goto aZ
c3:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 8
	jK = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(jK)))
	jL = *(*int32)(unsafe.Add(a, uint32(dB)))
	jM = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	b0 = jL
	dC = jM
	goto c4
dd:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = 0
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = b1
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = b2
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 8
	goto dc
c5:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	dD = jT
	goto c6
c7:
	jV = m.G0
	a8 = jV - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8))) = b0
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = 4
	jW = *(*int32)(unsafe.Add(a, _consts[12]))
	b1 = jW
	b2 = a8
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn4959(m, b1, 16960390, b2)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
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
func Fn8936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cv = Fn8815(m, am, r, t)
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
	cC = Fn8815(m, aq, r, d)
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
	cQ = Fn8937(m, as, e, ad, ad, 0)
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
	cY = Fn8815(m, L, at, u)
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
	c = Fn12590(m, 44)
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
	de = Fn12589(m, bu)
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
	ak = Fn12589(m, az+17)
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
	dd = Fn12595(m, C, bu)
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
	du = Fn12589(m, bN)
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
	al = Fn12589(m, aH+17)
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
	dt = Fn12595(m, D, bN)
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
	O = Fn12590(m, 44)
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
	Fn8900(m, dF)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn12592(m, f)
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
	Fn12592(m, f)
	a = m.M
	b = m.StepsLeft
	goto o
a7:
	dK = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn8900(m, dK)
	a = m.M
	b = m.StepsLeft
	goto a
a8:
	dJ = *(*int32)(unsafe.Add(a, uint32(f+36)))
	m.StepsLeft = b - 1
	Fn12592(m, dJ)
	a = m.M
	b = m.StepsLeft
	goto a
a9:
	dI = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b - 1
	Fn8900(m, dI)
	a = m.M
	b = m.StepsLeft
	goto a
ba:
	dH = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn8900(m, dH)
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
	Fn12592(m, dG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12592(m, a3)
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
	Fn12592(m, a2)
	a = m.M
	b = m.StepsLeft
	goto a
as:
	m.G0 = G + 16
	m.StepsLeft = b
	return F
}
func Fn8978(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d7, d8, d9, ea, eb, h, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ac, cf, cg, ch, aY, ci, cj, aZ, ck, a0, a1, a2 int32
	var a3, ep, eq, er, es, et, eu, ev, q, ew, ex, cl, ad, n, ey, ez int32
	var eA, P, a4, eB, eC, cm, a5, ae, a6, a7, Q, a8, eD, cn, co, af int32
	var R, a9, f, S, d, T, ag, U, V, eE, eF, ah, eG, cp, ba, eH int32
	var eI, eJ, eK, eL, bb, eM, eN, eO, ai, cq, cr, eP, eQ, eR, eS, eT int32
	var eU, eV, cs, eW, ct, aj, H, eX, cu, bc, bd, be, eY, cv, eZ, e0 int32
	var ak, e1, e2, cw, cx, cy, e3, cz, e4, cA, e5, e6, e7, e8, e9, fa int32
	var bf, fb, fc, fd, cB, fe, c, ff, cC, fg, cD, bg, al, cE, fh, bh int32
	var cF, cG, cH, cI, cJ, j, k, r, cK, o, s, cL, cM, fi, cN, am int32
	var p, l, fj, fk, fl, I, fm, cO, W, J, K, fn, cP, fo, fp, fq int32
	var fr, fs, bi, ft, fu, fv, an, bj, cQ, fw, fx, fy, fz, fA, fB, fC int32
	var cR, fD, fE, bk, fF, cS, cT, fG, fH, cU, fI, fJ, fK, fL, fM, fN int32
	var fO, bl, fP, fQ, fR, cV, cW, fS, L, fT, cX, cY, fU, cZ, G, fV int32
	var c0, fW, c1, fX, fY, fZ, f0, f1, bm, f2, f3, f4, bn, X, bo, f5 int32
	var f6, f7, f8, f9, ga, gb, bp, gc, gd, ao, ge, c2, c3, gf, gg, ap int32
	var gh, gi, bq, gj, gk, c4, gl, c5, gm, c6, c7, c8, gn, gp, gq, gr int32
	var gs, gt, br, gu, gv, gw, c9, gx, bs, gy, aq, gz, ar, gA, gB, gC int32
	var da, db, dc, gD, gE, gF, as, Y, gG, dd, gH, gI, gJ, gK, gL, bt int32
	var gM, gN, gO, at, bu, bv, gP, gQ, gR, gS, gT, gU, gV, gW, de, df int32
	var gX, gY, dg, gZ, g0, g1, g2, g3, g4, g5, bw, g6, g7, g8, dh, g9 int32
	var au, ha, hb, hc, hd, he, hf, hg, hh, bx, hi, hj, hk, hl, hm, hn int32
	var ho, hp, di, hq, hr, hs, ht, hu, hv, hw, dj, hx, hy, hz, hA, hB int32
	var hC, hD, by, bz, bA, av, bB, hE, dk, aw, Z, ax, bC, ay, hF, bD int32
	var dl, aa, bE, bF, hG, hH, az, hI, aA, hJ, hK, hL, hM, hN, aB, hO int32
	var hP, hQ, hR, aC, bG, bH, bI, hS, hT, hU, hV, hW, hX, hY, bJ, hZ int32
	var h0, aD, h1, dm, dn, h2, h3, ab, h4, h5, h6, h7, bK, bL, bM, h8 int32
	var h9, do, ia, dp, ib, dq, dr, ds, dt, du, ic, id, ie, ig, ih, ii int32
	var aE, ij, ik, il, dv, im, bN, in, bO, dw, bP, N, aF, io, ip, iq int32
	var aG, bQ, dx, ir, dy, dz, is, aH, aI, bR, it, iu, iv, iw, ix, iy int32
	var dA, iz, iA, aJ, bS, iB, iC, iD, iE, iF, iG, iH, bT, iI, dB, iJ int32
	var iK, aK, iL, iM, dC, iN, dD, iO, dE, dF, iP, iQ, iR, iS, iT, iU int32
	var dG, iV, iW, iX, dH, iY, bU, iZ, dI, dJ, dK, dL, i0, dM, aL, aM int32
	var aN, aO, O, aP, aQ, aR, aS, aT, aU, i1, dN, dO, i2, bV, bW, dP int32
	var bX, i3, bY, i4, i5, i6, i7, i8, bZ, i9, ja, jb, e, dQ, dR, jc int32
	var jd, je, jf, jg, jh, ji, aV, jj, dS, b0, t, jk, dT, dU, jl, b1 int32
	var b2, dV, dW, b3, b4, jm, dX, jn, jo, dY, dZ, jp, d0, d1, aW, jq int32
	var jr, b5, js, b6, jt, ju, d2, d3, d4, d5, jv, aX, b7, b8, jw, jx int32
	var jy, b9, ca, cb, cc, jz, jA, jB, jC, jD, jE, cd, jF, jG, jH, jI int32
	var jJ, d6, ce, jK, u, v, w, x, y, z, A, B, C, D, E, F int32
	var jL, jM, jN, jO, jP, jQ, i, jR, jS, jT int32
	g = 0
	d7 = m.G1
	if d7 == 2 {
		goto u
	}
	ac = l0
	cf = g
	cg = g
	ch = g
	aY = g
	ci = g
	cj = g
	aZ = g
	ck = g
	a0 = g
	a1 = g
	a2 = g
	a3 = g
v:
	ep = m.G1
	if ep == 2 {
		goto w
	}
	q = g
x:
	ew = m.G1
	if ew == 0 {
		goto y
	}
	ad = cf
	n = ch
z:
	ey = m.G1
	if ey == 0 {
		goto A
	}
	ae = ac
	a6 = cg
	a7 = ci
	Q = cj
	a8 = ck
B:
	eD = m.G1
	if ae != 0 {
		goto C
	}
	cn = 1
D:
	if cn == 0 {
		aL = ae
		aM = ad
		aN = a6
		aO = aY
		O = a7
		aP = aZ
		aQ = a8
		aR = a0
		aS = a1
		aT = a2
		aU = a3
		goto b
	}
	co = ae
	af = ad
	R = a6
	a9 = aY
	f = a7
	S = aZ
	d = a8
	T = a0
	ag = a1
	U = a2
	V = a3
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = m.G1
	if eE == 0 {
		goto F
	}
	ah = co
G:
	eG = m.G1
	cp = 0
	if base.B2i32(eG == cp)|base.B2i32(q == cp) != 0 {
		goto H
	}
	c = a9
I:
	ff = m.G1
	if ff == 0 {
		goto J
	}
	cG = ah
	cH = af
	cI = R
	cJ = S
	j = ag
	k = U
K:
	r = cG
	cK = cH
	o = cI
	s = cJ
	cL = T
	cM = V
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = m.G1
	if fi == 0 {
		goto M
	}
	am = cK
	p = cL
	l = cM
N:
	fj = m.G1
	if fj == 0 {
		goto O
	}
	W = am
	J = s
	K = p
P:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(q == 1) != 0 {
		goto Q
	}
	L = r
R:
	fT = m.G1
	if fT == 0 {
		goto S
	}
	G = o
T:
	fV = m.G1
	if G != 0 {
		goto U
	}
	c0 = 1
V:
	if c0 != 0 {
		goto W
	}
	aq = L
X:
	gz = m.G1
	if gz != 0 {
		goto Y
	}
	ar = G - c
Z:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(q == 3) != 0 {
		goto aa
	}
	da = aq
ab:
	db = da
	dc = ar
ac:
	gD = m.G1
	if gD == 0 {
		goto ad
	}
	as = db
	Y = dc
ae:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(q == 4) != 0 {
		goto af
	}
	au = as
ag:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(q == 5) != 0 {
		goto ah
	}
ai:
	hD = m.G1
	if hD == 0 {
		goto aj
	}
	by = au
	bz = Y
	bA = G
	av = J
	bB = K
e:
	hE = m.G1
	if hE != 0 {
		goto ak
	}
	dk = av
al:
	aw = by
	Z = dk
	ax = bA
	bC = av
	ay = bB
f:
	hF = m.G1
	if hF == 0 {
		goto am
	}
	bD = aw
	dl = Z
	aa = ax
	bE = bC
	bF = ay
an:
	hG = m.G1
	if hG == 0 {
		goto ao
	}
	az = dl
ap:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(q == 6) != 0 {
		goto aq
	}
	bN = az
ar:
	in = m.G1
	if in == 0 {
		goto as
	}
at:
	bO = bD
	dw = bN
	bP = aa
	N = bE
	aF = bF
au:
	io = m.G1
	if io == 0 {
		goto av
	}
	aH = bO
	aI = dw
	bR = bP
aw:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(q == 7) != 0 {
		goto ax
	}
	bU = aH
ay:
	iZ = m.G1
	if iZ == 0 {
		goto az
	}
	dJ = bR
	dK = f
	dL = d
aA:
	i0 = m.G1
	if i0 != 0 {
		goto aB
	}
	dM = 0
aC:
	aL = bU
	aM = aI
	aN = dJ
	aO = c
	O = dM
	aP = N
	aQ = dL
	aR = aF
	aS = j
	aT = k
	aU = l
b:
	i1 = m.G1
	if i1 == 0 {
		goto aD
	}
	bW = aL
	dP = aN
aE:
	bX = dP
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(q == 8) != 0 {
		goto aG
	}
aH:
	jJ = m.G1
	if jJ == 0 {
		goto aI
	}
aJ:
	ce = bW
g:
	jK = m.G1
	if jK == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 52
	eb = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	ed = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(h)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(h)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ei = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ej = *(*int32)(unsafe.Add(a, uint32(h)+36))
	ek = *(*int32)(unsafe.Add(a, uint32(h)+40))
	el = *(*int32)(unsafe.Add(a, uint32(h)+44))
	em = *(*int32)(unsafe.Add(a, uint32(h)+48))
	en = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ac = ec
	cf = en
	cg = eo
	ch = ed
	aY = ef
	ci = ee
	cj = eg
	aZ = eh
	ck = ei
	a0 = ej
	a1 = ek
	a2 = el
	a3 = em
	goto v
a:
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = F
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 4
	jQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = E
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 52
	m.StepsLeft = b
	return 0
w:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	q = ev
	goto x
y:
	ex = m.G0
	cl = ex - 16
	m.G0 = cl
	ad = base.B2i32(ac <= 0)
	n = cl
	goto z
A:
	if ad != 0 {
		ce = ac
		goto g
	}
	ez = *(*int32)(unsafe.Add(a, _consts[55]))
	eA = *(*int32)(unsafe.Add(a, uint32(ez+20)))
	P = *(*int32)(unsafe.Add(a, uint32(eA+16)))
	a4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a4&8192 != 0 {
		goto aL
	}
	eB = *(*int32)(unsafe.Add(a, uint32(P+20)))
	eC = *(*int32)(unsafe.Add(a, uint32(P+12)))
	cm = eB
	a5 = eC
aM:
	ae = base.B2i32(a5 <= 0)
	a6 = a4
	a7 = a5
	Q = P
	a8 = cm
	goto B
aL:
	cm = P + 12
	a5 = int32(uint32(a4)>>15) & 127
	goto aM
C:
	cn = eD
	goto D
F:
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = eF
	ah = n + 12
	goto G
H:
	ba = 0
	eH = m.G1
	if eH == 2 {
		goto aN
	}
	ai = ah
	cq = ba
	cr = ba
aO:
	eP = m.G1
	if eP == 2 {
		goto aP
	}
	cs = ba
aQ:
	eW = m.G1
	if eW == 0 {
		goto aR
	}
	aj = cq
	H = cr
aS:
	eX = m.G1
	if eX == 0 {
		goto aT
	}
	be = aj
aU:
	eY = m.G1
	cv = 0
	if base.B2i32(eY == cv)|base.B2i32(cs == cv) != 0 {
		goto aV
	}
	ak = H
aW:
	e1 = m.G1
	if e1 == 0 {
		goto aX
	}
	cw = be
aY:
	cx = cw
	cy = ak
aZ:
	e3 = m.G1
	if e3 == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fe = m.G1
	if fe == 1 {
		u = ah
		v = af
		w = R
		x = a9
		y = f
		z = S
		A = d
		B = T
		C = ag
		D = U
		E = V
		F = 0
		goto a
	}
	c = cB
	goto I
aN:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 12
	eL = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(bb)))
	eN = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	ai = eM
	cq = eO
	cr = eN
	goto aO
a1:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ai
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = be
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 12
	cB = 0
	goto h
aP:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	cs = eV
	goto aQ
aR:
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = base.B2i32(ct == 0)
	H = ct
	goto aS
aT:
	if aj != 0 {
		bd = aj
		goto i
	}
	cu = H & 3
	if cu != 0 {
		bd = cu
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if bc&31 == 5 {
		cx = bc
		cy = H
		goto aZ
	}
	bd = bc
i:
	be = bd
	goto aU
aV:
	m.StepsLeft = b - 1
	eZ = Fn7537(m, H, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto a1
	}
	ak = eZ
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak
	e2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	cw = e2
	goto aY
a0:
	cz = cy + 16
	if cx&8192 != 0 {
		goto a2
	}
	cA = cz
a3:
	cB = cA
	goto h
a2:
	e4 = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = e4
	goto a3
J:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	fg = base.B2i32(cC != 45)
	if cC != 45 {
		aL = fg
		aM = af
		aN = R
		aO = c
		O = f
		aP = S
		aQ = d
		aR = T
		aS = ag
		aT = U
		aU = V
		goto b
	}
	cD = 1
	bg = f - cD
	al = c + cD
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	fh = base.B2i32(cE != 45)
	if cE != 45 {
		cF = fh
		goto j
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if bh != 0 {
		cF = bh
		goto j
	}
	aL = al
	aM = bh
	aN = R
	aO = c
	O = bg
	aP = S
	aQ = d
	aR = T
	aS = bg
	aT = U
	aU = V
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 6
	cG = al
	cH = cF
	cI = al
	cJ = 0
	j = bg
	k = d + 4
	goto K
M:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	am = 1
	p = cN
	l = cN - 45
	goto N
O:
	switch l {
	case 0:
		aw = r
		Z = am
		ax = o
		bC = s
		ay = p
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto a4
	case 16:
		bD = r
		dl = am
		aa = o
		bE = s
		bF = p
		goto an
	default:
	}
	fk = base.B2i32(p == 95)
	if p == 95 {
		by = r
		bz = fk
		bA = o
		av = s
		bB = p
		goto e
	}
	fl = base.B2i32(p == 0)
	if p == 0 {
		bO = r
		dw = fl
		bP = o
		N = s
		aF = p
		goto au
	}
a4:
	I = base.I32_extend8_s(p)
	fm = base.B2i32(4294967269 < uint32(I&-33-91))
	if 4294967269 < uint32(I&-33-91) {
		by = r
		bz = fm
		bA = o
		av = s
		bB = I
		goto e
	}
	cO = base.B2i32(4294967285 < uint32(I-58))
	if 4294967285 < uint32(I-58) {
		aw = r
		Z = s
		ax = o
		bC = cO
		ay = I
		goto f
	}
	W = s
	J = cO
	K = I
	goto P
Q:
	cP = 0
	fo = m.G1
	if fo == 2 {
		goto a5
	}
	an = 16994722
	bj = 35
	cQ = cP
a6:
	fw = m.G1
	if fw == 2 {
		goto a7
	}
	cR = cP
a8:
	fD = m.G1
	if fD == 0 {
		goto a9
	}
	bk = cQ
ba:
	fF = m.G1
	cS = 0
	if base.B2i32(fF == cS)|base.B2i32(cR == cS) != 0 {
		goto bb
	}
	cU = an
bc:
	fI = m.G1
	if fI == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cW = 1
	fS = m.G1
	if fS == cW {
		u = r
		v = W
		w = o
		x = c
		y = f
		z = J
		A = d
		B = K
		C = j
		D = k
		E = l
		F = cW
		goto a
	}
	L = cV
	goto R
a5:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 12
	fs = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(bi)))
	fu = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	an = ft
	bj = fu
	cQ = fv
	goto a6
be:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = cT
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = an
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bk
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 12
	cV = 0
	goto k
a7:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	cR = fC
	goto a8
a9:
	fE = *(*int32)(unsafe.Add(a, _consts[9]))
	bk = fE
	goto ba
bb:
	cT = 0
	m.StepsLeft = b - 1
	fG = Fn9419(m, bk, an, bj, cT)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		goto be
	}
	cU = fG
	goto bc
bd:
	cV = cU
	goto k
S:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L
	cX = 61
	m.StepsLeft = b - 1
	cY = Fn12568(m, o, cX)
	a = m.M
	b = m.StepsLeft
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if fU == cX {
		goto bf
	}
	cZ = 0
bg:
	G = cZ
	goto T
bf:
	cZ = cY
	goto bg
U:
	c0 = fV
	goto V
W:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(q == 2) != 0 {
		goto bh
	}
	bs = L
bi:
	gy = m.G1
	if gy == 0 {
		db = bs
		dc = W
		goto ac
	}
	aq = bs
	goto X
bh:
	c1 = 0
	fX = m.G1
	if fX == 2 {
		goto bj
	}
	bn = L
	X = c
	bo = c1
bk:
	f5 = m.G1
	if f5 == 2 {
		goto bl
	}
	bp = c1
bm:
	gc = m.G1
	if gc == 0 {
		goto bn
	}
	ao = bn
bo:
	ge = m.G1
	c2 = 0
	if base.B2i32(ge == c2)|base.B2i32(bp == c2) != 0 {
		goto bp
	}
bq:
	gg = m.G1
	if gg == 0 {
		goto br
	}
	ap = ao
bs:
	gh = m.G1
	if gh == 0 {
		goto bt
	}
	bq = bo
bu:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(bp == 1) != 0 {
		goto bv
	}
	c5 = ap
bw:
	gm = m.G1
	if gm == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gx = m.G1
	if gx == 1 {
		u = L
		v = W
		w = G
		x = c
		y = f
		z = J
		A = d
		B = K
		C = j
		D = k
		E = l
		F = 2
		goto a
	}
	bs = c9
	goto bi
bj:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 12
	f1 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	bn = f2
	X = f3
	bo = f4
	goto bk
m:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = c8
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(br))) = c6
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = c7
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 12
	c9 = 0
	goto l
bl:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	bp = gb
	goto bm
bn:
	if X != 0 {
		ap = bn
		goto bs
	}
	gd = *(*int32)(unsafe.Add(a, _consts[12]))
	ao = gd
	goto bo
bp:
	c3 = 0
	m.StepsLeft = b - 1
	Fn4959(m, ao, 16846072, c3)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		c6 = ao
		c7 = bo
		c8 = c3
		goto m
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	m.StepsLeft = b - 1
	gi = Fn12576(m, X)
	a = m.M
	b = m.StepsLeft
	bq = gi
	goto bu
bv:
	m.StepsLeft = b - 1
	gk = Fn9433(m, ap, X, bq)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	gl = m.G1
	if gl == c4 {
		c6 = ap
		c7 = bq
		c8 = c4
		goto m
	}
	c5 = gk
	goto bw
bx:
	c9 = c5
	goto l
Y:
	ar = W
	goto Z
aa:
	m.StepsLeft = b - 1
	gB = Fn9433(m, aq, c, ar)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		u = aq
		v = ar
		w = G
		x = c
		y = f
		z = J
		A = d
		B = K
		C = j
		D = k
		E = l
		F = 3
		goto a
	}
	da = gB
	goto ab
ad:
	gE = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = gE
	gF = *(*int32)(unsafe.Add(a, _consts[56]))
	as = gF
	Y = n + 4
	goto ae
af:
	dd = 2
	gH = m.G1
	if gH == dd {
		goto by
	}
	at = dd
	bu = Y
	bv = as
bz:
	gP = m.G1
	gQ = m.G1
	if gQ == 2 {
		goto bA
	}
	de = 0
bB:
	if base.B2i32(gP == 0)|base.B2i32(de == 0) != 0 {
		goto bC
	}
	dg = at
bD:
	gZ = m.G1
	if gZ == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g9 = m.G1
	if g9 == 1 {
		u = as
		v = Y
		w = G
		x = c
		y = f
		z = J
		A = d
		B = K
		C = j
		D = k
		E = l
		F = 4
		goto a
	}
	au = dh
	goto ag
by:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 12
	gL = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(bt)))
	gN = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	at = gM
	bu = gN
	bv = gO
	goto bz
bF:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = df
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = at
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bv
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 12
	dh = 0
	goto n
bA:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	de = gW
	goto bB
bC:
	df = 0
	m.StepsLeft = b - 1
	gX = Fn7527(m, at, bu, bv, df)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		goto bF
	}
	dg = gX
	goto bD
bE:
	dh = dg
	goto n
ah:
	hb = m.G1
	if hb == 2 {
		goto bG
	}
	bx = au
bH:
	hi = m.G1
	hj = m.G1
	if hj == 2 {
		goto bI
	}
	di = 0
bJ:
	if base.B2i32(hi == 0)|base.B2i32(di == 0) != 0 {
		goto bK
	}
bL:
	hr = m.G1
	if hr == 0 {
		goto bM
	}
bN:
	hC = m.G1
	if hC == 1 {
		u = au
		v = Y
		w = G
		x = c
		y = f
		z = J
		A = d
		B = K
		C = j
		D = k
		E = l
		F = 5
		goto a
	}
	goto ai
bG:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	bx = hh
	goto bH
bO:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = 0
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	dj = 4
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + dj
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = bx
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + dj
	goto bN
bI:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	di = hp
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn5154(m, bx, 6, 10)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		goto bO
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dk = bz
	goto al
am:
	r = aw
	cK = Z
	o = ax + 1
	s = Z
	cL = ay
	cM = l
	goto L
ao:
	hH = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(hH)
	az = aa + 1
	goto ap
aq:
	aA = 0
	hJ = m.G1
	if hJ == 2 {
		goto bP
	}
	aC = az
	bG = aA
	bH = aA
	bI = aA
bQ:
	hS = m.G1
	if hS == 2 {
		goto bR
	}
	bJ = aA
bS:
	hZ = m.G1
	if hZ == 0 {
		goto bT
	}
	aD = aC
bU:
	h1 = m.G1
	dm = 0
	if base.B2i32(h1 == dm)|base.B2i32(bJ == dm) != 0 {
		goto bV
	}
bW:
	h3 = m.G1
	if h3 == 0 {
		goto bX
	}
	ab = aD
bY:
	h4 = m.G1
	if h4 == 0 {
		goto bZ
	}
	bK = bG
	bL = bH
	bM = bI
b0:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(bJ == 1) != 0 {
		goto b1
	}
	dp = ab
b2:
	ib = m.G1
	if ib == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	im = m.G1
	if im == 1 {
		u = bD
		v = az
		w = aa
		x = c
		y = f
		z = bE
		A = d
		B = bF
		C = j
		D = k
		E = l
		F = 6
		goto a
	}
	bN = dv
	goto ar
bP:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 16
	hN = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(aB)))
	hP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = hO
	bG = hR
	bH = hP
	bI = hQ
	goto bQ
p:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = du
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = dq
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = dr
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 16
	dv = 0
	goto o
bR:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	bJ = hY
	goto bS
bT:
	if aC != 0 {
		ab = aC
		goto bY
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[12]))
	aD = h0
	goto bU
bV:
	dn = 0
	m.StepsLeft = b - 1
	Fn4959(m, aD, 16846072, dn)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		dq = aD
		dr = bG
		ds = bH
		dt = bI
		du = dn
		goto p
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	h5 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	h6 = Fn12576(m, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h7 = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	bK = h6
	bL = h7
	bM = h5
	goto b0
b1:
	m.StepsLeft = b - 1
	h9 = Fn9388(m, bM, ab, bK, bL)
	a = m.M
	b = m.StepsLeft
	do = 1
	ia = m.G1
	if ia == do {
		dq = ab
		dr = bK
		ds = bL
		dt = bM
		du = do
		goto p
	}
	dp = h9
	goto b2
b3:
	dv = dp
	goto o
as:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bN
	goto at
av:
	ip = 36
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ip)
	iq = base.B2i32(N == 0)
	if N == 0 {
		dy = iq
		dz = bP
		goto q
	}
	aG = bO
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	dx = base.B2i32(bQ == 45)
	if dx == 0 {
		goto b5
	}
	ir = 95
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(ir)
b6:
	aG = aG + 1
	goto b4
q:
	is = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = is
	aI = dy
	bR = dz
	goto aw
b5:
	if bQ != 0 {
		goto b6
	}
	dy = dx
	dz = bQ
	goto q
ax:
	iu = m.G1
	if iu == 2 {
		goto b7
	}
	aJ = c
	bS = aH
b8:
	iB = m.G1
	if iB == 2 {
		goto b9
	}
	bT = 0
ca:
	iI = m.G1
	dB = 0
	if base.B2i32(iI == dB)|base.B2i32(bT == dB) != 0 {
		goto cb
	}
	aK = aJ
cc:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(bT == 1) != 0 {
		goto cd
	}
	dD = aK
ce:
	iO = m.G1
	if iO == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iY = m.G1
	if iY == 1 {
		u = aH
		v = aI
		w = bR
		x = c
		y = f
		z = N
		A = d
		B = aF
		C = j
		D = k
		E = l
		F = 7
		goto a
	}
	bU = dH
	goto ay
b7:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 8
	iy = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(dA)))
	iA = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	aJ = iz
	bS = iA
	goto b8
s:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = dF
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dE
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = bS
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 8
	dH = 0
	goto r
b9:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 4
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	bT = iH
	goto ca
cb:
	m.StepsLeft = b - 1
	iJ = Fn10502(m, aJ)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		dE = aJ
		dF = 0
		goto s
	}
	aK = iJ
	goto cc
cd:
	m.StepsLeft = b - 1
	iM = Fn10508(m, aK, bS)
	a = m.M
	b = m.StepsLeft
	dC = 1
	iN = m.G1
	if iN == dC {
		dE = aK
		dF = dC
		goto s
	}
	dD = iM
	goto ce
cf:
	dH = dD
	goto r
az:
	dI = base.B2i32(1 < f)
	if 1 < f {
		co = bU
		af = aI
		R = dI
		a9 = c
		f = j
		S = N
		d = k
		T = aF
		ag = j
		U = k
		V = l
		goto E
	}
	dJ = dI
	dK = j
	dL = k
	goto aA
aB:
	dM = dK
	goto aC
aD:
	dN = -1
	dO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if dO&8192 != 0 {
		goto cg
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bV = i2
ch:
	if O == bV {
		ce = dN
		goto g
	}
	bW = dN
	dP = O - bV
	goto aE
cg:
	bV = int32(uint32(dO)>>15) & 127
	goto ch
aG:
	bY = 0
	i4 = m.G1
	if i4 == 2 {
		goto ci
	}
	e = Q
	dQ = bY
	dR = bY
cj:
	jc = m.G1
	if jc == 2 {
		goto ck
	}
	aV = bY
cl:
	jj = m.G1
	if jj == 0 {
		goto cm
	}
	b0 = dQ
	t = dR
cn:
	jk = m.G1
	if jk == 0 {
		goto co
	}
	b3 = b0
	b4 = t
cp:
	jm = m.G1
	dX = 0
	if base.B2i32(jm == dX)|base.B2i32(aV == dX) != 0 {
		goto cq
	}
cr:
	jo = m.G1
	if jo == 0 {
		goto c
	}
	dY = b3
	dZ = b4
cs:
	jp = m.G1
	if jp != 0 {
		goto ct
	}
	d0 = e + 12
cu:
	d1 = dY
	aW = d0
cv:
	jq = m.G1
	if jq == 0 {
		goto cw
	}
	b5 = d1
cx:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(aV == 1) != 0 {
		goto cy
	}
	d2 = e
cz:
	d3 = d2
	d4 = b5
	d5 = aW
cA:
	jv = m.G1
	if jv == 0 {
		goto c
	}
	aX = d3
	b7 = d4
	b8 = d5
t:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(aV == 2) != 0 {
		goto cB
	}
cC:
	jy = m.G1
	if jy == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	jI = m.G1
	if jI == 1 {
		u = bW
		v = aM
		w = bX
		x = aO
		y = O
		z = aP
		A = aQ
		B = aR
		C = aS
		D = aT
		E = aU
		F = 8
		goto a
	}
	goto aH
ci:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 12
	i8 = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ja = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	e = i9
	dQ = ja
	dR = jb
	goto cj
d:
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = cc
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 4
	jE = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = b9
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = cb
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 12
	goto c
ck:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	aV = ji
	goto cl
cm:
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	b0 = dS & 8192
	t = dS
	goto cn
co:
	if b0 == 0 {
		goto cE
	}
	b1 = t & 4161536
	if b1 != 0 {
		dY = b1
		dZ = t
		goto cs
	}
	b2 = b1
cF:
	if e == 0 {
		aX = e
		b7 = b2
		b8 = t
		goto t
	}
	if t&2048|e&3 != 0 {
		aX = e
		b7 = b2
		b8 = t
		goto t
	}
	dV = 2
	dW = base.B2i32(t&16415 != 16389)
	if t&16415 != 16389 {
		d3 = e
		d4 = dV
		d5 = dW
		goto cA
	}
	b3 = dV
	b4 = dW
	goto cp
cE:
	dT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	dU = base.B2i32(dT == 0)
	if dT == 0 {
		b2 = dU
		goto cF
	}
	jl = *(*int32)(unsafe.Add(a, uint32(e+20)))
	d1 = dU
	aW = jl
	goto cv
cq:
	m.StepsLeft = b - 1
	Fn9432(m, e)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		b9 = e
		ca = b3
		cb = b4
		cc = 0
		goto d
	}
	goto cr
ct:
	d0 = dZ
	goto cu
cw:
	jr = *(*int32)(unsafe.Add(a, uint32(aW)))
	b5 = jr
	goto cx
cy:
	b6 = 1
	m.StepsLeft = b - 1
	jt = Fn3912(m, e, b6)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == b6 {
		b9 = e
		ca = b5
		cb = aW
		cc = b6
		goto d
	}
	d2 = jt
	goto cz
cB:
	m.StepsLeft = b - 1
	Fn5100(m, aX)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		b9 = aX
		ca = b7
		cb = b8
		cc = 2
		goto d
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	d6 = bX + 1
	if d6 != 0 {
		bX = d6
		goto aF
	}
	goto aJ
aK:
	m.G0 = n + 16
	m.StepsLeft = b
	return ce
}
func Fn9308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, b9, ca, cb, cc, cd, c, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, e, x, ak, aF, a7 int32
	var aG, aH, aI, aJ, aK, a8, aL, aM, aN, aO, aP, aQ, aR, a9, aS, cy int32
	var cz, cA, cB, cC, cD, cE, G, cF, cG, ba, bb, cH, cI, al, A, aT int32
	var cJ, bc, cK, cL, J, cM, cN, aU, bd, y, B, C, D, E, v, n int32
	var o, s, t, p, u, q, r, cO, be, cP, cQ, cR, am, cS, cT, bf int32
	var bg, aV, an, g, h, cU, bh, cV, bi, bj, i, j, aW, k, bk, l int32
	var bl, cW, cX, aX, w, cY, ao, bm, bn, cZ, c0, ap, aq, c1, c2, c3 int32
	var K, c4, bo, c5, bp, c6, bq, ar, br, bs, bt, bu, L, as, bv, c7 int32
	var bw, aY, bx, at, by, au, c8, bz, av, aw, c9, aZ, da, bA, N, a0 int32
	var ax, ay, az, aA, aB, db, bB, a1, O, P, bC, Q, R, S, T, dc int32
	var aC, H, dd, de, df, z, dg, bD, a2, dh, bE, bF, bG, bH, a3, bI int32
	var bJ, bK, bL, bM, di, dj, bN, bO, bP, bQ, bR, bS, bT, bU, bV, dk int32
	var dl, bW, bX, a4, bY, bZ, b0, b1, b2, b3, F, dm, dn, do, b4, dp int32
	var b5, a5, b6, a6, U, b7, aD, dq, aE, dr, b8, I, ds, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, dt, du, dv, dw int32
	var dx, dy, d, dz, dA, dB int32
	f = 0
	b9 = m.G1
	if b9 == 2 {
		goto f
	}
	e = l0
	x = l1
	ak = l2
	aF = l3
	a7 = f
	aG = f
	aH = f
	aI = f
	aJ = f
	aK = f
	a8 = f
	aL = f
	aM = f
	aN = f
	aO = f
	aP = f
	aQ = f
	aR = f
	a9 = f
	aS = f
g:
	cy = m.G1
	if cy == 2 {
		goto h
	}
	G = f
i:
	cF = m.G1
	if cF == 0 {
		goto j
	}
	al = a7
	A = a8
	aT = a9
k:
	cJ = m.G1
	bc = 0
	if base.B2i32(cJ == bc)|base.B2i32(G == bc) != 0 {
		goto l
	}
	J = aG
m:
	cM = m.G1
	if cM == 0 {
		goto n
	}
	bd = al
	y = aJ
	B = aM
	C = aN
	D = aO
	E = aP
o:
	v = bd
	n = J
	o = aH
	s = aI
	t = aK
	p = aL
	u = aQ
	q = aR
	r = aS
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(G == 1) != 0 {
		goto p
	}
q:
	cQ = m.G1
	if cQ == 0 {
		goto r
	}
	am = v
s:
	cS = m.G1
	if cS == 0 {
		goto t
	}
	aV = am
	an = s
	g = t
	h = u
u:
	cU = m.G1
	if cU == 0 {
		goto v
	}
	bi = aV
	bj = n
	i = q
	j = r
w:
	aW = bi
	k = bj
	bk = o
	l = an
	bl = p
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = m.G1
	if cW == 0 {
		goto y
	}
	aX = bk
	w = bl
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	ap = aW
	aq = aX
B:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(G == 2) != 0 {
		goto C
	}
	K = aq
D:
	c4 = m.G1
	if c4 == 0 {
		goto E
	}
	bs = ap
	bt = K
	bu = w
F:
	L = bs
	as = bt
	bv = bu
G:
	c7 = m.G1
	if c7 == 0 {
		goto H
	}
	au = bv
I:
	c8 = m.G1
	if au&base.B2i32(c8 == 0) != 0 {
		v = L
		n = k
		o = as
		s = l
		t = g
		p = au
		u = h
		q = i
		r = j
		goto a
	}
	bz = L
	av = as
	aw = au
J:
	c9 = m.G1
	if c9 == 0 {
		goto K
	}
	bA = bz
L:
	N = bA
	a0 = k
	ax = av
	ay = l
	az = aw
	aA = i
	aB = j
d:
	db = m.G1
	if db == 0 {
		goto M
	}
	bB = N
	a1 = a0
	O = ax
	P = ay
	bC = g
	Q = az
	R = h
	S = aA
	T = aB
N:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	aC = bB
	H = bC
P:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(G == 3) != 0 {
		goto Q
	}
	z = a1
R:
	dg = m.G1
	if dg == 0 {
		goto S
	}
	a2 = aC
T:
	dh = m.G1
	if dh == 0 {
		goto U
	}
	bE = P
V:
	bF = a2
	bG = z
	bH = O
	a3 = bE
	bI = H
	bJ = Q
	bK = R
	bL = S
	bM = T
W:
	di = m.G1
	if di == 0 {
		goto X
	}
	bN = bF
	bO = bG
	bP = bH
	bQ = a3
	bR = bI
	bS = bJ
	bT = bK
	bU = bL
	bV = bM
Y:
	dk = m.G1
	if dk != 0 {
		goto Z
	}
	dl = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bW = dl
aa:
	bX = bN
	a4 = bP
	bY = bQ
	bZ = bR
	b0 = bS
	b1 = bT
	b2 = bU
	b3 = bV
	F = bW
ab:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(G == 4) != 0 {
		goto ac
	}
	b4 = a4
ad:
	dp = m.G1
	if dp == 0 {
		goto ae
	}
	b8 = x
af:
	I = b8
b:
	ds = m.G1
	if ds == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 80
	cd = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	co = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = ce
	x = cx
	ak = cf
	aF = cg
	a7 = ch
	aG = ci
	aH = ck
	aI = cj
	aJ = cn
	aK = cl
	a8 = cm
	aL = co
	aM = cp
	aN = cq
	aO = cr
	aP = cs
	aQ = ct
	aR = cu
	a9 = cv
	aS = cw
	goto g
c:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aj
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ai
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 80
	m.StepsLeft = b
	return 0
h:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	G = cE
	goto i
j:
	cG = m.G0
	ba = cG - 16
	m.G0 = ba
	bb = e + 8
	cH = *(*int32)(unsafe.Add(a, uint32(bb)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+4)))
	al = cI
	A = ba
	aT = bb
	goto k
l:
	m.StepsLeft = b - 1
	cK = m.T0[al].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		V = al
		W = aG
		X = aH
		Y = aI
		Z = aJ
		aa = aK
		ab = aL
		ac = aM
		ad = aN
		ae = aO
		af = aP
		ag = aQ
		ah = aR
		ai = aS
		aj = 0
		goto c
	}
	J = cK
	goto m
n:
	cN = base.B2i32(J == -1)
	if J == -1 {
		goto ah
	}
	aU = J
ai:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aU
	bd = cN
	y = e + 20
	B = e + 3
	C = aU
	D = e + 16
	E = e + 12
	goto o
ah:
	aU = 0
	goto ai
p:
	m.StepsLeft = b - 1
	Fn9302(m, e)
	a = m.M
	b = m.StepsLeft
	be = 1
	cP = m.G1
	if cP == be {
		V = v
		W = n
		X = o
		Y = s
		Z = y
		aa = t
		ab = p
		ac = B
		ad = C
		ae = D
		af = E
		ag = u
		ah = q
		ai = r
		aj = be
		goto c
	}
	goto q
r:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	am = base.B2i32(4 < uint32(cR))
	goto s
t:
	if am != 0 {
		bB = am
		a1 = n
		O = o
		P = s
		bC = t
		Q = p
		R = u
		S = q
		T = r
		goto N
	}
	cT = *(*int32)(unsafe.Add(a, uint32(E)))
	bf = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	aV = base.B2i32(uint32(bf) < uint32(bg))
	an = bf
	g = cT
	h = bg
	goto u
v:
	if aV != 0 {
		bh = *(*int32)(unsafe.Add(a, uint32(y)))
		cV = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
		bi = g
		bj = bh + an*12
		i = bh
		j = cV
		goto w
	}
	N = g
	a0 = n
	ax = o
	ay = an
	az = p
	aA = q
	aB = r
	goto d
y:
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	aX = 0
	w = base.B2i32(C != cX)
	goto z
A:
	if w != 0 {
		L = aW
		as = aX
		bv = w
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if x != ao {
		cZ = *(*int32)(unsafe.Add(a, uint32(aT)))
		c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
		ap = c0
		aq = ao
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	bn = base.B2i32(i != bm)
	if i != bm {
		v = bn
		n = k
		o = ao
		s = l
		t = g
		p = w
		u = h
		q = i
		r = j
		goto a
	}
	bz = bn
	av = ao
	aw = w
	goto J
C:
	m.StepsLeft = b - 1
	c2 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, x, aq)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		V = ap
		W = k
		X = aq
		Y = l
		Z = y
		aa = g
		ab = w
		ac = B
		ad = C
		ae = D
		af = E
		ag = h
		ah = i
		ai = j
		aj = 2
		goto c
	}
	K = c2
	goto D
E:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	c5 = base.B2i32(j != bo)
	if j != bo {
		v = c5
		n = k
		o = K
		s = l
		t = g
		p = w
		u = h
		q = i
		r = j
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	c6 = base.B2i32(h != bp)
	if h != bp {
		v = c6
		n = k
		o = K
		s = l
		t = g
		p = w
		u = h
		q = i
		r = j
		goto a
	}
	bq = base.B2i32(K == 0)
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	br = base.B2i32(g != ar)
	if g != ar {
		v = ar
		n = k
		o = bq
		s = l
		t = g
		p = br
		u = h
		q = i
		r = j
		goto a
	}
	bs = ar
	bt = bq
	bu = br
	goto F
H:
	bw = *(*int32)(unsafe.Add(a, uint32(y)))
	aY = base.B2i32(i != bw)
	if i != bw {
		goto e
	}
	if as != 0 {
		goto e
	}
	bx = k + 12
	at = l + 1
	by = base.B2i32(h != at)
	if h != at {
		aW = L
		k = bx
		bk = by
		l = at
		bl = aY
		goto x
	}
	N = L
	a0 = bx
	ax = by
	ay = at
	az = aY
	aA = i
	aB = j
	goto d
e:
	au = aY
	goto I
K:
	aZ = l + 2
	switch aZ {
	case 0:
		v = aZ
		n = k
		o = av
		s = l
		t = g
		p = aw
		u = h
		q = i
		r = j
		goto a
	case 1:
	default:
		bF = aZ
		bG = k
		bH = av
		a3 = l
		bI = g
		bJ = aw
		bK = h
		bL = i
		bM = j
		goto W
	}
	da = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bA = da
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = N + 1
	bX = N
	a4 = ax
	bY = ay
	bZ = g
	b0 = az
	b1 = h
	b2 = aA
	b3 = aB
	F = -1
	goto ab
O:
	aC = A + 12
	H = A + 8
	goto P
Q:
	m.StepsLeft = b - 1
	de = Fn9303(m, e, aC, x, H)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		V = aC
		W = a1
		X = O
		Y = P
		Z = y
		aa = H
		ab = Q
		ac = B
		ad = C
		ae = D
		af = E
		ag = R
		ah = S
		ai = T
		aj = 3
		goto c
	}
	z = de
	goto R
S:
	bD = base.B2i32(z == -2)
	if z == -2 {
		v = bD
		n = z
		o = O
		s = P
		t = H
		p = Q
		u = R
		q = S
		r = T
		goto a
	}
	a2 = bD
	goto T
U:
	if z == -1 {
		bN = a2
		bO = z
		bP = O
		bQ = P
		bR = H
		bS = Q
		bT = R
		bU = S
		bV = T
		goto Y
	}
	bE = z - 2
	goto V
X:
	dj = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*int32)(unsafe.Add(a, uint32(dj+a3*12+8))) = ak
	I = 1
	goto b
Z:
	bW = bO
	goto aa
ac:
	m.StepsLeft = b - 1
	dn = m.T0[aF].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		V = bX
		W = F
		X = a4
		Y = bY
		Z = y
		aa = bZ
		ab = b0
		ac = B
		ad = C
		ae = D
		af = E
		ag = b1
		ah = b2
		ai = b3
		aj = 4
		goto c
	}
	b4 = dn
	goto ad
ae:
	b5 = e + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = a5 + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	a6 = b6 + a5*12
	*(*int32)(unsafe.Add(a, uint32(a6))) = C
	*(*int32)(unsafe.Add(a, uint32(a6+8))) = ak
	*(*int32)(unsafe.Add(a, uint32(a6+4))) = b4
	U = 0
	if F == -1 {
		I = U
		goto b
	}
	b7 = 2
	aD = a5 + b7
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aE = int32(int64(b6) + int64(int32(12)<<(uint(dq)%32)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(e+b7))))
	switch dr {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aE+F<<2))) = aD
	b8 = U
	goto af
al:
	*(*int32)(unsafe.Add(a, uint32(aE+F<<2))) = aD
	I = U
	goto b
ak:
	*(*uint16)(unsafe.Add(a, uint32(aE+F<<1))) = uint16(aD)
	I = U
	goto b
aj:
	*(*uint8)(unsafe.Add(a, uint32(F+aE))) = uint8(aD)
	I = U
	goto b
ag:
	m.G0 = A + 16
	m.StepsLeft = b
	return I
}
func Fn9350(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bT, bU, bV, bW, bX, d, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, c, D, ah, a3, ai, a4, aj, ak int32
	var al, am, an, ao, ap, a5, aq, ar, as, cf, cg, ch, ci, cj, ck, cl int32
	var Q, cm, a6, cn, co, cp, R, S, at, cq, a7, cr, cs, E, ct, cu int32
	var a8, a9, F, C, G, H, q, z, r, A, s, t, u, v, w, x int32
	var cv, cw, cx, T, o, cy, au, ba, cz, bb, bc, bd, be, bf, bg, bh int32
	var g, h, j, p, k, i, l, bi, bj, cA, cB, av, U, cC, V, aw int32
	var bk, bl, cD, cE, W, X, cF, cG, bm, cH, I, cI, bn, cJ, bo, cK int32
	var bp, bq, br, bs, bt, J, bu, cL, bv, Y, bw, Z, bx, by, bz, bA int32
	var bB, cM, aa, ab, ac, K, cN, bC, bD, L, ax, bE, ay, cO, az, bF int32
	var bG, aA, aB, ad, aC, aD, aE, aF, aG, aH, cP, N, cQ, cR, cS, n int32
	var cT, aI, bH, cU, ae, cV, O, bI, cW, cX, cY, cZ, af, c0, y, ag int32
	var c1, bJ, bK, bL, P, B, c2, c3, aJ, bM, c4, bN, c5, c6, bO, aK int32
	var bP, aL, bQ, aM, c7, bR, bS, aN, c8, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, c9, da, db, dc, dd, de, e, df int32
	var dg, dh int32
	f = 0
	bT = m.G1
	if bT == 2 {
		goto g
	}
	c = l0
	D = l1
	ah = f
	a3 = f
	ai = f
	a4 = f
	aj = f
	ak = f
	al = f
	am = f
	an = f
	ao = f
	ap = f
	a5 = f
	aq = f
	ar = f
	as = f
h:
	cf = m.G1
	if cf == 2 {
		goto i
	}
	Q = f
j:
	cm = m.G1
	if cm == 0 {
		goto k
	}
	R = a3
	S = a4
	at = a5
l:
	cq = m.G1
	a7 = 0
	if base.B2i32(cq == a7)|base.B2i32(Q == a7) != 0 {
		goto m
	}
	E = R
n:
	ct = m.G1
	if ct == 0 {
		goto o
	}
	a9 = S
	F = ak
	C = al
	G = am
	H = an
p:
	q = ah
	z = E
	r = ai
	A = a9
	s = aj
	t = ao
	u = ap
	v = aq
	w = ar
	x = as
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto q
	}
	T = z
	o = A
r:
	cy = m.G1
	if cy == 0 {
		goto s
	}
	bf = q
	bg = T
	bh = r
	g = t
	h = u
	j = v
	p = w
	k = x
t:
	i = bf
	l = bg
	bi = bh
	bj = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = m.G1
	if cA == 0 {
		goto v
	}
	av = bi
	U = bj
w:
	cC = m.G1
	if cC == 0 {
		goto x
	}
	W = av
	X = U
y:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(Q == 1) != 0 {
		goto z
	}
	I = W
A:
	cI = m.G1
	if cI == 0 {
		goto B
	}
	bs = I
	bt = X
C:
	J = bs
	bu = bt
D:
	cL = m.G1
	if cL == 0 {
		goto E
	}
	by = i
	bz = l
	bA = J
	bB = bu
F:
	cM = m.G1
	if cM == 0 {
		goto G
	}
	aa = by
	ab = bz
	ac = bA
	K = bB
e:
	cN = m.G1
	if K != 0 {
		goto H
	}
	bC = 1
I:
	if bC == 0 {
		q = aa
		z = ab
		r = ac
		A = o
		s = K
		t = g
		u = h
		v = j
		w = p
		x = k
		goto a
	}
	bD = aa
	L = ab
	ax = ac
	bE = o
	ay = K
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	bG = bD
	aA = L
	aB = ax
	ad = bE
	aC = ay
	aD = g
	aE = h
	aF = j
	aG = p
	aH = k
L:
	cP = m.G1
	if cP != 0 {
		goto M
	}
	N = 0
N:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(Q == 2) != 0 {
		goto O
	}
	n = aB
P:
	cT = m.G1
	if cT == 0 {
		goto Q
	}
	bH = aA
R:
	cU = m.G1
	if cU == 0 {
		goto S
	}
	bK = N
	bL = bH
T:
	P = bK
	B = bL
b:
	c2 = m.G1
	if c2 == 0 {
		goto U
	}
	bS = P
V:
	aN = bS
f:
	c8 = m.G1
	if c8 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 68
	bX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = bY
	D = ce
	ah = bZ
	a3 = b0
	ai = b1
	a4 = b2
	aj = b3
	ak = b4
	al = b5
	am = b6
	an = b7
	ao = b8
	ap = b9
	a5 = ca
	aq = cb
	ar = cc
	as = cd
	goto h
c:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = a2
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aW
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aX
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aY
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aZ
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = a1
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 68
	m.StepsLeft = b
	return 0
i:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	Q = cl
	goto j
k:
	a6 = c + 8
	cn = *(*int32)(unsafe.Add(a, uint32(a6)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	R = cp
	S = co
	at = a6
	goto l
m:
	m.StepsLeft = b - 1
	cr = m.T0[S].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		aO = ah
		aP = R
		aQ = ai
		aR = S
		aS = aj
		aT = ak
		aU = al
		aV = am
		aW = an
		aX = ao
		aY = ap
		aZ = aq
		a0 = ar
		a1 = as
		a2 = 0
		goto c
	}
	E = cr
	goto n
o:
	cu = base.B2i32(E == -1)
	if E == -1 {
		goto X
	}
	a8 = E
Y:
	a9 = cu
	F = a8
	C = c + 20
	G = c + 16
	H = c + 12
	goto p
X:
	a8 = 0
	goto Y
q:
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	T = base.B2i32(4 < uint32(cx))
	o = cw
	goto r
s:
	if T != 0 {
		bG = q
		aA = T
		aB = r
		ad = o
		aC = s
		aD = t
		aE = u
		aF = v
		aG = w
		aH = x
		goto L
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if !(uint32(ba) <= uint32(au)) {
		cz = *(*int32)(unsafe.Add(a, uint32(H)))
		bb = 3
		bc = c + bb
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
		be = *(*int32)(unsafe.Add(a, uint32(C)))
		bf = be + au<<(uint(bb)%32)
		bg = au
		bh = bd
		g = ba
		h = be
		j = cz
		p = bc
		k = bd
		goto t
	}
	m.StepsLeft = b
	return 0
v:
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	av = 0
	U = base.B2i32(F != cB)
	goto w
x:
	if U != 0 {
		J = av
		bu = U
		goto D
	}
	V = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aw = base.B2i32(V != o)
	if aw != 0 {
		cD = *(*int32)(unsafe.Add(a, uint32(at)))
		cE = *(*int32)(unsafe.Add(a, uint32(cD)))
		W = V
		X = cE
		goto y
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	bl = base.B2i32(h != bk)
	if h != bk {
		q = i
		z = l
		r = V
		A = bl
		s = aw
		t = g
		u = h
		v = j
		w = p
		x = k
		goto a
	}
	bD = i
	L = l
	ax = V
	bE = bl
	ay = aw
	goto J
z:
	m.StepsLeft = b - 1
	cG = m.T0[X].(func(*base.Module, int32, int32) int32)(m, o, W)
	a = m.M
	b = m.StepsLeft
	bm = 1
	cH = m.G1
	if cH == bm {
		aO = i
		aP = l
		aQ = W
		aR = o
		aS = X
		aT = F
		aU = C
		aV = G
		aW = H
		aX = g
		aY = h
		aZ = j
		a0 = p
		a1 = k
		a2 = bm
		goto c
	}
	I = cG
	goto A
B:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	cJ = base.B2i32(k != bn)
	if k != bn {
		q = i
		z = l
		r = I
		A = o
		s = cJ
		t = g
		u = h
		v = j
		w = p
		x = k
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	cK = base.B2i32(g != bo)
	if g != bo {
		q = i
		z = l
		r = I
		A = o
		s = cK
		t = g
		u = h
		v = j
		w = p
		x = k
		goto a
	}
	bp = base.B2i32(I == 0)
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	br = base.B2i32(j != bq)
	if j != bq {
		q = i
		z = l
		r = bp
		A = o
		s = br
		t = g
		u = h
		v = j
		w = p
		x = k
		goto a
	}
	bs = bp
	bt = br
	goto C
E:
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = base.B2i32(h != bv)
	if h != bv {
		aa = i
		ab = l
		ac = J
		K = Y
		goto e
	}
	if J != 0 {
		aa = i
		ab = l
		ac = J
		K = Y
		goto e
	}
	bw = i + 8
	Z = l + 1
	bx = base.B2i32(g != Z)
	if g != Z {
		i = bw
		l = Z
		bi = bx
		bj = Y
		goto u
	}
	by = bw
	bz = Z
	bA = bx
	bB = Y
	goto F
G:
	m.StepsLeft = b
	return 0
H:
	bC = cN
	goto I
K:
	az = 0
	bF = L + 2
	switch bF {
	case 0:
		q = az
		z = L
		r = ax
		A = bF
		s = ay
		t = g
		u = h
		v = j
		w = p
		x = k
		goto a
	case 1:
		aN = az
		goto f
	default:
		P = az
		B = L
		goto b
	}
M:
	N = bG
	goto N
O:
	m.StepsLeft = b - 1
	cR = Fn9351(m, c, F, ad)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aO = N
		aP = aA
		aQ = aB
		aR = ad
		aS = aC
		aT = F
		aU = C
		aV = G
		aW = H
		aX = aD
		aY = aE
		aZ = aF
		a0 = aG
		a1 = aH
		a2 = 2
		goto c
	}
	n = cR
	goto P
Q:
	aI = n + 2
	switch aI {
	case 0:
		q = N
		z = aI
		r = n
		A = ad
		s = aC
		t = aD
		u = aE
		v = aF
		w = aG
		x = aH
		goto a
	case 1:
		aN = N
		goto f
	default:
	}
	bH = aI
	goto R
S:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 5 <= uint32(ae) {
		goto Z
	}
	O = 0
aa:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	switch bI {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	default:
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(n<<2+O)))
	af = cZ
d:
	if 5 <= uint32(ae) {
		goto ae
	}
	y = 0
af:
	ag = af - 2
	switch bI {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(y+n<<2))) = 1
	bK = y
	bL = ag
	goto T
Z:
	cV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	O = int32(int64(cV) + int64(int32(8)<<(uint(ae)%32)))
	goto aa
ad:
	cY = *(*int32)(unsafe.Add(a, uint32(n<<2+O)))
	af = cY
	goto d
ac:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1+O))))
	af = cX
	goto d
ab:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(O+n))))
	af = cW
	goto d
ae:
	c0 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	y = int32(int64(c0) + int64(int32(8)<<(uint(ae)%32)))
	goto af
ai:
	*(*int32)(unsafe.Add(a, uint32(y+n<<2))) = 1
	P = y
	B = ag
	goto b
ah:
	bJ = 1
	*(*uint16)(unsafe.Add(a, uint32(y+n<<(uint(bJ)%32)))) = uint16(bJ)
	P = y
	B = ag
	goto b
ag:
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(y+n))) = uint8(c1)
	P = y
	B = ag
	goto b
U:
	c3 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aJ = c3 + B<<3
	bM = 4
	c4 = *(*int32)(unsafe.Add(a, uint32(aJ+bM)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c4
	*(*int32)(unsafe.Add(a, uint32(aJ))) = -1
	bN = c + 12
	c5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = c5 - 1
	c6 = *(*int32)(unsafe.Add(a, uint32(c+bM)))
	if c6 == B {
		goto aj
	}
ak:
	bS = 1
	goto V
aj:
	bO = B + 1
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if uint32(bO) < uint32(aK) {
		goto al
	}
	bP = bO
am:
	aL = aJ + 8
	bQ = B
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = bQ + 1
	if uint32(aK) <= uint32(aM) {
		goto ao
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if c7 == -1 {
		aL = aL + 8
		bQ = aM
		goto an
	}
	bR = aM
ap:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = bR
	goto ak
al:
	bP = aK
	goto am
ao:
	bR = bP
	goto ap
W:
	m.StepsLeft = b
	return aN
}
func Fn9407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bW = Fn4528(m, x, c, k)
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
	b2 = Fn4528(m, z, c, k)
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
func Fn9458(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, bY, bZ, b0, b1, b2, g, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var c, b, a4, a5, X, Y, Z, az, aA, cc, cd, ce, cf, cg, ch, ci int32
	var u, cj, ck, a6, a7, A, aB, cl, a8, aC, cm, a9, cn, co, B, cp int32
	var ba, bb, cq, cr, aD, cs, o, v, ct, bc, cu, cv, aE, bd, be, bf int32
	var aF, bg, cw, aG, bh, cx, cy, cz, aH, bi, bj, C, p, f, w, h int32
	var cA, aI, bk, aJ, bl, cB, D, bm, cC, cD, E, cE, aa, cF, q, cG int32
	var ab, F, cH, cI, cJ, cK, cL, ac, cM, cN, cO, cP, r, bn, bo, ad int32
	var cQ, cR, cS, cT, cU, cV, cW, ae, cX, cY, bp, cZ, aK, i, bq, c0 int32
	var br, aL, af, c1, aM, c2, bs, c3, c4, ag, c5, c6, bt, c7, aN, c8 int32
	var bu, bv, c9, da, db, aO, aP, aQ, dc, dd, de, df, dg, dh, ah, di int32
	var dj, dk, bw, dl, x, dm, ai, dn, bx, do, by, bz, bA, aj, ak, n int32
	var al, dp, bB, bC, dq, bD, aR, bE, dr, ds, bF, G, y, j, am, dt int32
	var du, dv, e, H, dw, dx, I, z, dy, dz, dA, dB, dC, dD, aS, dE int32
	var dF, J, bG, s, dG, bH, K, L, N, dH, dI, an, ao, ap, aq, dJ int32
	var bI, dK, dL, dM, bJ, aT, ar, aU, aV, aW, dN, bK, as, at, au, av int32
	var aw, dO, bL, dP, dQ, dR, dS, dT, aX, dU, dV, dW, t, ax, bM, dX int32
	var dY, dZ, d0, d1, d2, d3, aY, d4, d5, aZ, bN, d6, d7, d8, ay, O int32
	var d9, bO, ea, bP, eb, ec, a0, ed, a1, bQ, ee, a2, ef, eg, bR, eh int32
	var bS, bT, bU, ei, ej, ek, el, em, en, a3, eo, ep, eq, er, es, et int32
	var P, Q, R, S, T, U, V, W, eu, ev, ew, ex, ey, ez, k, eA int32
	var eB, eC int32
	var bV, bW, bX int64
	_ = eg
	l = 0
	bY = m.G1
	if bY == 2 {
		goto r
	}
	c = l0
	b = l1
	a4 = l
	a5 = l
	X = l
	Y = l
	Z = l
	az = l
	aA = l
s:
	cc = m.G1
	if cc == 2 {
		goto t
	}
	u = l
u:
	cj = m.G1
	if cj == 0 {
		goto v
	}
	A = a4
	aB = a5
w:
	cl = m.G1
	if A != 0 {
		goto x
	}
	a8 = 1
y:
	aC = 0
	cm = m.G1
	if base.B2i32(cm == aC)|base.B2i32(u == aC) != 0 {
		goto z
	}
	a9 = aC
A:
	if a9 != 0 {
		goto B
	}
	B = aB
C:
	cp = m.G1
	if cp == 0 {
		goto D
	}
	o = az
	v = aA
E:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(u == 1) != 0 {
		goto F
	}
G:
	cv = m.G1
	if cv == 0 {
		goto H
	}
	C = A
	p = B
	f = X
	w = Y
	h = Z
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	aa = w
K:
	cF = m.G1
	if cF == 0 {
		goto L
	}
	q = aa
M:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(u == 2) != 0 {
		goto N
	}
	x = h
O:
	dm = m.G1
	if dm == 0 {
		goto P
	}
	bz = p
	bA = f
Q:
	aj = bz
	ak = bA
	n = q
	al = x
c:
	dp = m.G1
	if dp == 0 {
		goto R
	}
	G = C
	y = aj
	j = ak
	am = al
S:
	dt = m.G1
	if dt == 0 {
		goto T
	}
	e = G
	H = am
U:
	dw = m.G1
	if dw == 0 {
		goto V
	}
	I = n
	z = H
W:
	dy = m.G1
	if dy == 0 {
		goto X
	}
Y:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(u == 3) != 0 {
		goto Z
	}
d:
	dB = m.G1
	if dB == 0 {
		goto aa
	}
	bH = j
ab:
	K = bH
	L = I
	N = z
e:
	dH = m.G1
	if dH == 0 {
		goto ac
	}
	an = e
	ao = K
	ap = L
	aq = N
j:
	dJ = m.G1
	if dJ == 0 {
		goto ad
	}
	bJ = y
ae:
	aT = an
	ar = bJ
	aU = ao
	aV = ap
	aW = aq
k:
	dN = m.G1
	if dN == 0 {
		goto af
	}
ag:
	as = aT
	at = ar
	au = aU
	av = aV
	aw = aW
f:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(u == 4) != 0 {
		goto ah
	}
ai:
	es = m.G1
	if es == 0 {
		goto aj
	}
ak:
	m.StepsLeft = d
	return
r:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 36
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
	cb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = b3
	b = cb
	a4 = b4
	a5 = b5
	X = b6
	Y = b7
	Z = b8
	az = b9
	aA = ca
	goto s
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = W
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = V
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 36
	m.StepsLeft = d
	return
t:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	u = ci
	goto u
v:
	ck = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = 127
	a7 = int32(uint32(ck)>>22) & a6
	A = base.B2i32(a7 != a6)
	aB = a7
	goto w
x:
	a8 = cl
	goto y
z:
	a9 = a8
	goto A
B:
	m.StepsLeft = d - 1
	cn = Fn4484(m, b)
	a = m.M
	d = m.StepsLeft
	co = m.G1
	if co == 1 {
		P = A
		Q = aB
		R = X
		S = Y
		T = Z
		U = az
		V = aA
		W = 0
		goto a
	}
	B = cn
	goto C
D:
	ba = 0
	if B < ba {
		aD = ba
		goto l
	}
	bb = B & 16777215
	cq = *(*int32)(unsafe.Add(a, _consts[7]))
	if cq <= bb {
		aD = 0
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bb<<4)+uint32(_consts[8])))
	aD = cr
l:
	cs = *(*int32)(unsafe.Add(a, uint32(b)))
	o = aD
	v = cs
	goto E
F:
	m.StepsLeft = d - 1
	Fn9459(m, c)
	a = m.M
	d = m.StepsLeft
	bc = 1
	cu = m.G1
	if cu == bc {
		P = A
		Q = B
		R = X
		S = Y
		T = Z
		U = o
		V = v
		W = bc
		goto a
	}
	goto G
H:
	aE = 12
	bd = *(*int32)(unsafe.Add(a, uint32(b+aE)))
	*(*int32)(unsafe.Add(a, uint32(c+aE))) = bd
	be = c & 3
	bf = *(*int32)(unsafe.Add(a, uint32(o+aE)))
	if c == 0 {
		goto b
	}
	if be != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF&31 != 26 {
		goto b
	}
	if aF&127002 == 53274 {
		goto b
	}
	if aF&131072 != 0 {
		goto al
	}
	bg = 1610612736
am:
	aG = bg
an:
	bh = 66584576
	if aG&bh != bh {
		goto ao
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx+16))))
	cz = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aH = cz
	bi = cy
ap:
	bj = aH + bf
	C = be
	p = aH
	f = bj
	w = base.B2i32(bi-16 < bj)
	h = bf
	goto I
b:
	cw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aG = cw
	goto an
al:
	bg = 1879048193
	goto am
ao:
	aH = bd
	bi = int32(uint32(aG)>>17)&508 + 12
	goto ap
J:
	if w != 0 {
		cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
		aa = cE & 32
		goto K
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if c == 0 {
		aJ = aI
		goto m
	}
	if C != 0 {
		aJ = aI
		goto m
	}
	bk = aI & -1073754113
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	aJ = bk
m:
	bl = c + 16
	if aJ&8192 != 0 {
		goto aq
	}
	D = bl
ar:
	bm = b + 16
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cC&32 != 0 {
		goto as
	}
	E = bm
at:
	if f == 0 {
		as = D
		at = E
		au = f
		av = w
		aw = h
		goto f
	}
	if f == 0 {
		as = D
		at = E
		au = f
		av = w
		aw = h
		goto f
	}
	base.MemoryCopy(m, D, E, f)
	as = D
	at = E
	au = f
	av = w
	aw = h
	goto f
aq:
	cB = *(*int32)(unsafe.Add(a, uint32(bl)))
	D = cB
	goto ar
as:
	cD = *(*int32)(unsafe.Add(a, uint32(bm)))
	E = cD
	goto at
L:
	if aa != 0 {
		aj = p
		ak = f
		n = aa
		al = h
		goto c
	}
	q = b + 16
	goto M
N:
	ab = 1
	F = 0
	cH = m.G1
	if cH == 2 {
		goto au
	}
	r = p
	bn = F
	bo = F
	ad = F
av:
	cQ = m.G1
	if cQ == 2 {
		goto aw
	}
	ae = F
ax:
	cX = m.G1
	if cX == 0 {
		goto ay
	}
	aK = bn
	i = bo
	bq = F
	bW = 0
az:
	c0 = m.G1
	if c0 == 0 {
		goto aA
	}
	aM = ad
aB:
	c2 = m.G1
	bs = 0
	if base.B2i32(c2 == bs)|base.B2i32(ae == bs) != 0 {
		goto aC
	}
aD:
	c4 = m.G1
	if c4 == 0 {
		goto aE
	}
	ag = aM
aF:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(ae == 1) != 0 {
		goto aG
	}
	aN = r
aH:
	c8 = m.G1
	if c8 == 0 {
		goto aI
	}
	bu = aN
	bv = ag
aJ:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(ae == 2) != 0 {
		goto aK
	}
aL:
	db = m.G1
	if db == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dl = m.G1
	if dl == 1 {
		P = C
		Q = p
		R = f
		S = q
		T = h
		U = o
		V = v
		W = 2
		goto a
	}
	x = bw
	goto O
au:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(ac)))
	cN = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	r = cM
	bn = cP
	bo = cN
	ad = cO
	goto av
g:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aQ
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aO
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aK
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	bw = 0
	goto n
aw:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	ae = cW
	goto ax
ay:
	cY = m.G0
	bp = cY - 32
	m.G0 = bp
	bV = base.I64_extend_i32_u(r) * base.I64_extend_i32_u(ab)
	cZ = *(*int32)(unsafe.Add(a, _consts[12]))
	aK = cZ
	i = bp
	bq = base.I32_wrap_i64(int64(uint64(bV) >> 32))
	bW = bV
	goto az
aA:
	if bq != 0 {
		af = ad
		goto o
	}
	bX = base.I64_extend_i32_u(ab) * base.I64_extend_i32_u(h)
	if base.I32_wrap_i64(int64(uint64(bX)>>32)) != 0 {
		af = ad
		goto o
	}
	br = base.I32_wrap_i64(bW)
	aL = br + base.I32_wrap_i64(bX)
	if uint32(br) <= uint32(aL) {
		ag = aL
		goto aF
	}
	af = aL
o:
	m.StepsLeft = d - 1
	c1 = Fn5505(m)
	a = m.M
	d = m.StepsLeft
	if c1 != 0 {
		bu = r
		bv = af
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(i+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	aM = af
	goto aB
aC:
	m.StepsLeft = d - 1
	Fn5506(m, aK, 16891817, i)
	a = m.M
	d = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		aO = r
		aP = aM
		aQ = 0
		goto g
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = d - 1
	c6 = Fn5695(m, ag)
	a = m.M
	d = m.StepsLeft
	bt = 1
	c7 = m.G1
	if c7 == bt {
		aO = r
		aP = ag
		aQ = bt
		goto g
	}
	aN = c6
	goto aH
aI:
	m.G0 = i + 32
	bw = aN
	goto n
aK:
	m.StepsLeft = d - 1
	Fn5507(m)
	a = m.M
	d = m.StepsLeft
	da = m.G1
	if da == 1 {
		aO = bu
		aP = bv
		aQ = 2
		goto g
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if f == 0 {
		goto p
	}
	if f == 0 {
		goto p
	}
	base.MemoryCopy(m, x, q, f)
p:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	ai = b + 12
	*(*int32)(unsafe.Add(a, uint32(ai))) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	dn = base.B2i32(b == 0)
	if b == 0 {
		aj = dn
		ak = ai
		n = q
		al = x
		goto c
	}
	bx = b & 3
	if bx != 0 {
		aj = bx
		ak = ai
		n = q
		al = x
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)))
	by = do&-405505 | 8192
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	bz = by
	bA = ai
	goto Q
R:
	bB = 0
	bC = base.B2i32(C == bB) & base.B2i32(c != bB)
	if bC != 0 {
		goto aN
	}
aO:
	bD = 16
	aR = b + bD
	bE = c + bD
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if dr&32 != 0 {
		goto aP
	}
	bF = aR
aQ:
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	G = base.B2i32(b == 0)
	y = aR
	j = bC
	am = bE
	goto S
aN:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dq&-405505 | 8192
	goto aO
aP:
	ds = *(*int32)(unsafe.Add(a, uint32(aR)))
	bF = ds
	goto aQ
T:
	if G != 0 {
		an = G
		ao = j
		ap = n
		aq = am
		goto j
	}
	if b&3 != 0 {
		an = G
		ao = j
		ap = n
		aq = am
		goto j
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	dv = *(*int32)(unsafe.Add(a, uint32(b+20)))
	e = dv
	H = du & 16
	goto U
V:
	if H == 0 {
		goto aR
	}
	if j != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	I = base.B2i32(e == 0)
	z = e & 3
	goto W
aR:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	K = j
	L = n
	N = H
	goto e
aS:
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if dx < 0 {
		K = j
		L = n
		N = H
		goto e
	}
	goto aT
X:
	if I != 0 {
		goto d
	}
	if z != 0 {
		goto d
	}
	goto Y
Z:
	m.StepsLeft = d - 1
	Fn5526(m, c, e)
	a = m.M
	d = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		P = e
		Q = y
		R = j
		S = I
		T = z
		U = o
		V = v
		W = 3
		goto a
	}
	goto d
aa:
	if j != 0 {
		goto aU
	}
aV:
	dD = m.G0
	aS = dD - 16
	m.G0 = aS
	dE = *(*int32)(unsafe.Add(a, _consts[30]))
	if dE == 0 {
		goto aW
	}
aX:
	m.G0 = aS + 16
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if J&131072 != 0 {
		s = J
		goto h
	}
	if e == 0 {
		s = J
		goto h
	}
	if z != 0 {
		s = J
		goto h
	}
	bG = J | 131072
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	s = bG
h:
	dG = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if dG|s&262144 != 0 {
		K = s
		L = I
		N = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s | 262144
	bH = s
	goto ab
aU:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dC | 4096
	goto aV
aW:
	m.StepsLeft = d - 1
	dF = Fn10996(m)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = dF
	goto aX
ac:
	dI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dI & -1073754113
	aT = e
	ar = y
	aU = K
	aV = L
	aW = N
	goto k
ad:
	bI = 20
	dK = *(*int32)(unsafe.Add(a, uint32(b+bI)))
	*(*int32)(unsafe.Add(a, uint32(c+bI))) = dK
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if dL&32 == 0 {
		aT = an
		ar = y
		aU = ao
		aV = ap
		aW = aq
		goto k
	}
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	bJ = dM
	goto ae
af:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = bK
	goto ag
ah:
	bL = 0
	dP = m.G1
	if dP == 2 {
		goto aY
	}
	t = c
	ax = o
	bM = bL
aZ:
	dX = m.G1
	if dX == 2 {
		goto a0
	}
	aY = bL
a1:
	d4 = m.G1
	if d4 == 0 {
		goto a2
	}
	ay = ax
	O = bM
a3:
	d9 = m.G1
	if O != 0 {
		goto a4
	}
	bO = 1
a5:
	if bO != 0 {
		goto a6
	}
	a1 = O
a7:
	bQ = 1
	ee = m.G1
	if ee != 0 {
		goto a8
	}
	a2 = ay<<(uint(bQ)%32) | bQ
a9:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(aY == 1) != 0 {
		goto ba
	}
i:
	er = m.G1
	if er == 1 {
		P = as
		Q = at
		R = au
		S = av
		T = aw
		U = o
		V = v
		W = 4
		goto a
	}
	goto ai
aY:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 12
	dT = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(aX)))
	dV = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	t = dU
	ax = dW
	bM = dV
	goto aZ
q:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = bU
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = t
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = bT
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 12
	goto i
a0:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aY = d3
	goto a1
a2:
	if ax == 0 {
		goto bb
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ax+68)))
	aZ = d5 & 16777215
	if 126 < uint32(aZ) {
		goto bc
	}
	bN = aZ
bd:
	d6 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d6&-532676609 | bN<<22
	goto i
bc:
	d7 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d7 | 532676608
	d8 = *(*int32)(unsafe.Add(a, _consts[57]))
	ay = aZ
	O = d8
	goto a3
bb:
	bN = 0
	goto bd
a4:
	bO = d9
	goto a5
a6:
	ea = m.G1
	bP = 0
	if base.B2i32(ea == bP)|base.B2i32(aY == bP) != 0 {
		goto be
	}
	a0 = O
bf:
	ed = m.G1
	if ed == 0 {
		goto bg
	}
bh:
	a1 = a0
	goto a7
be:
	m.StepsLeft = d - 1
	eb = Fn9860(m, 16862812, 8)
	a = m.M
	d = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		bS = ay
		bT = O
		bU = 0
		goto q
	}
	a0 = eb
	goto bf
bg:
	*(*int32)(unsafe.Add(a, _consts[57])) = a0
	goto bh
a8:
	a2 = ay
	goto a9
ba:
	m.StepsLeft = d - 1
	eg = Fn10564(m, t, a1, a2)
	a = m.M
	d = m.StepsLeft
	bR = 1
	eh = m.G1
	if eh == bR {
		bS = a2
		bT = a1
		bU = bR
		goto q
	}
	goto i
aj:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = et&-3145729 | v&3145728
	goto ak
}
func Fn9671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ds, dt, du, dv, dw, e, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, O, X, c, a7, b1, an, b2, ao, Y, Z, aa, ab, dJ int32
	var dK, dL, dM, dN, dO, dP, f, dQ, b3, b4, a8, d, dR, b5, ac, dS int32
	var dT, dU, dV, dW, ad, dX, dY, dZ, d0, d1, g, b6, b7, a9, ba, d2 int32
	var d3, d4, d5, d6, d7, d8, ap, d9, b8, aq, ar, ea, b9, eb, ca, ec int32
	var ed, y, ee, as, bb, at, au, ef, cb, cc, av, aw, eg, cd, eh, ei int32
	var ce, ej, cf, bc, ek, el, cg, em, ch, ci, bd, be, en, eo, ep, eq int32
	var cj, D, er, ck, bf, bg, bh, bi, bj, es, et, eu, ev, ew, ex, ae int32
	var ey, ez, eA, eB, eC, eD, cl, cm, ax, ay, eE, cn, eF, eG, co, eH int32
	var cp, az, eI, cq, cr, eJ, eK, bk, bl, eL, eM, cs, bm, v, aA, bn int32
	var eN, bo, ct, E, cu, cv, F, bp, bq, br, bs, eO, bt, G, aB, eP int32
	var cw, cx, cy, bu, bv, eQ, eR, eS, bw, eT, P, bx, eU, z, A, w int32
	var x, eV, eW, eX, H, eY, eZ, e0, cz, aC, cA, by, bz, aD, e1, af int32
	var e2, e3, e4, e5, e6, ag, e7, e8, e9, fa, fb, h, cB, cC, bA, bB int32
	var fc, fd, fe, ff, fg, fh, fi, aE, fj, cD, aF, aG, fk, cE, fl, cF int32
	var fm, fn, B, fo, aH, bC, aI, aJ, fp, cG, cH, aK, aL, fq, cI, fr int32
	var fs, cJ, ft, cK, bD, fu, fv, cL, fw, cM, cN, bE, bF, fx, fy, fz int32
	var fA, cO, I, fB, cP, bG, bH, bI, bJ, bK, fC, fD, fE, fF, fG, fH int32
	var ah, fI, fJ, fK, fL, fM, fN, cQ, cR, aM, aN, fO, cS, fP, fQ, fR int32
	var cT, aO, fS, cU, cV, fT, fU, bL, fV, fW, bM, cW, fX, fY, aP, J int32
	var Q, aQ, K, aR, ai, fZ, f0, f1, aj, f2, f3, f4, aS, aT, aU, aV int32
	var f5, f6, f7, bN, f8, cX, L, cY, bO, R, bP, cZ, bQ, bR, f9, c0 int32
	var c1, bS, S, aW, ga, aX, gb, gc, gd, ge, gf, T, gg, gh, gi, gj int32
	var gk, gl, aY, N, C, bT, c2, c3, gm, gn, gp, gq, gr, gs, gt, bU int32
	var gu, gv, c4, c5, U, c6, ak, gw, gx, c7, gy, gz, bV, gA, c8, c9 int32
	var V, gB, aZ, gC, gD, da, gE, a0, gF, gG, a1, gH, bW, gI, db, gJ int32
	var a2, dc, gK, dd, de, al, gL, df, bX, gM, dg, dh, di, gN, gO, gP int32
	var gQ, gR, gS, W, gT, gU, gV, dj, gW, a3, gX, bY, gY, gZ, g0, dk int32
	var am, a4, bZ, dl, dm, g1, dn, a5, a6, do, b0, dp, g2, dq, dr, j int32
	var k, l, n, o, p, q, r, s, t, g3, g4, g5, g6, g7, g8, i int32
	var g9, ha, hb int32
	u = 0
	ds = m.G1
	if ds == 2 {
		goto t
	}
	O = l0
	X = l1
	c = l2
	a7 = u
	b1 = u
	an = u
	b2 = u
	ao = u
	Y = u
	Z = u
	aa = u
	ab = u
u:
	dJ = m.G1
	if dJ == 2 {
		goto v
	}
	f = u
w:
	dQ = m.G1
	if dQ == 0 {
		goto x
	}
	a8 = b1
	d = b2
y:
	dR = m.G1
	b5 = 0
	if base.B2i32(dR == b5)|base.B2i32(f == b5) != 0 {
		goto z
	}
A:
	eC = m.G1
	if eC == 0 {
		goto B
	}
	ax = a7
	ay = a8
C:
	eE = m.G1
	if ay != 0 {
		goto D
	}
	cn = 1
E:
	if cn != 0 {
		goto F
	}
	az = ax
G:
	eI = m.G1
	if eI == 0 {
		goto H
	}
	bm = az
	v = ay
	aA = an
	bn = ao
I:
	eN = m.G1
	if eN == 0 {
		goto J
	}
	ct = bn
K:
	E = X
	cu = bm
	cv = aA
	F = ct
	bp = Y
	bq = Z
	br = aa
	bs = ab
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = m.G1
	if eO == 0 {
		goto M
	}
	G = cu
	aB = cv
N:
	eP = m.G1
	if eP == 0 {
		goto O
	}
	bv = aB
P:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(f == 2) != 0 {
		goto Q
	}
	bw = G
R:
	eT = m.G1
	if eT == 0 {
		goto S
	}
T:
	P = bw
	bx = bv
U:
	eU = m.G1
	if eU == 0 {
		goto V
	}
	z = bp
	A = bq
	w = br
	x = bs
W:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 3) != 0 {
		goto X
	}
	H = bx
Y:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 4) != 0 {
		goto Z
	}
aa:
	e0 = m.G1
	if e0 == 0 {
		goto ab
	}
	by = E
	bz = P
	aD = F
ac:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
ae:
	fM = m.G1
	if fM == 0 {
		goto af
	}
	aM = by
	aN = bz
ag:
	fO = m.G1
	if aM != 0 {
		goto ah
	}
	cS = 1
ai:
	if cS != 0 {
		goto aj
	}
	aO = aN
ak:
	fS = m.G1
	if fS == 0 {
		goto al
	}
	aP = aM
	J = aO
	Q = v
	aQ = H
	K = aD
	aR = z
	ai = A
am:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
	aj = aP
ao:
	f2 = m.G1
	if f2 == 0 {
		goto ap
	}
	aS = aQ
	aT = aR
	aU = w
	aV = x
aq:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(f == 8) != 0 {
		goto ar
	}
	bN = Q
as:
	f8 = m.G1
	if f8 == 0 {
		am = aj
		a4 = J
		bZ = bN
		dl = K
		dm = ai
		goto at
	}
	cX = aj
	L = J
	cY = bN
	bO = aS
	R = K
	bP = aT
	cZ = ai
	bQ = aU
	bR = aV
au:
	f9 = m.G1
	if f9 == 0 {
		goto av
	}
	bS = cX
	S = cY
	aW = cZ
aw:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(f == 9) != 0 {
		goto ax
	}
	a3 = bS
ay:
	gX = m.G1
	if gX != 0 {
		goto az
	}
	bY = a3 + L
aA:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(f == 10) != 0 {
		goto aB
	}
	dk = S
aC:
	am = a3
	a4 = L
	bZ = dk
	dl = R
	dm = aW
at:
	g1 = m.G1
	if g1 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 48
	dw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dG = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = dx
	X = dI
	c = dy
	a7 = dz
	b1 = dA
	an = dB
	b2 = dC
	ao = dD
	Y = dE
	Z = dF
	aa = dG
	ab = dH
	goto u
a:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = t
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = s
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 48
	m.StepsLeft = b
	return 0
v:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	f = dP
	goto w
x:
	b3 = m.G0
	b4 = b3 - 288
	m.G0 = b4
	a8 = b3
	d = b4
	goto y
z:
	ac = 0
	dS = m.G1
	if dS == 2 {
		goto aE
	}
	g = c
	b6 = ac
	b7 = ac
	a9 = ac
	ba = ac
aF:
	d2 = m.G1
	if d2 == 2 {
		goto aG
	}
	ap = ac
aH:
	d9 = m.G1
	if d9 == 0 {
		goto aI
	}
	aq = b6
	ar = b7
aJ:
	ea = m.G1
	if ar != 0 {
		goto aK
	}
	b9 = 1
aL:
	if b9 == 0 {
		D = aq
		goto b
	}
	eb = m.G1
	ca = 0
	if base.B2i32(eb == ca)|base.B2i32(ap == ca) != 0 {
		goto aM
	}
aN:
	ed = m.G1
	if ed == 0 {
		goto aO
	}
	as = aq
	bb = ar
	at = a9
	au = ba
aP:
	ef = m.G1
	if ef == 0 {
		goto aQ
	}
	av = as
	aw = bb
aR:
	eg = m.G1
	if aw != 0 {
		goto aS
	}
	cd = 1
aT:
	if cd != 0 {
		goto aU
	}
	bc = av
aV:
	ek = m.G1
	if ek == 0 {
		goto aW
	}
	ch = bc
	ci = aw
aX:
	bd = ch
	be = ci
aY:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(ap == 2) != 0 {
		goto aZ
	}
a0:
	ep = m.G1
	if ep == 0 {
		goto a1
	}
	cj = bd
a2:
	D = cj
b:
	er = m.G1
	ck = 3145728
	if base.B2i32(er == 0)&base.B2i32(D&ck == ck) != 0 {
		goto a3
	}
g:
	eB = m.G1
	if eB == 1 {
		j = X
		k = a7
		l = a8
		n = an
		o = ao
		p = Y
		q = Z
		r = aa
		s = ab
		t = 0
		goto a
	}
	goto A
aE:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 20
	dW = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ad)))
	dY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	g = dX
	b6 = d1
	b7 = dY
	a9 = dZ
	ba = d0
	goto aF
d:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bj
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = g
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bi
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 20
	goto g
aG:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	ap = d8
	goto aH
aI:
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = b8
	ar = base.B2i32(b8&1074288640 == 0)
	goto aJ
aK:
	b9 = ea
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn9394(m, g)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		bf = aq
		bg = ar
		bh = a9
		bi = ba
		bj = 0
		goto d
	}
	goto aN
aO:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y&8192 == 0 {
		D = y
		goto b
	}
	if g == 0 {
		D = y
		goto b
	}
	if g&3 != 0 {
		D = y
		goto b
	}
	if y&1073745920 == 0 {
		D = y
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(g+12)))
	as = y
	bb = 1
	at = ee
	au = base.B2i32(uint32(y&532676608) < 12582912)
	goto aP
aQ:
	if au != 0 {
		bd = as
		be = bb
		goto aY
	}
	cb = 127
	cc = int32(uint32(as)>>22) & cb
	av = cc
	aw = base.B2i32(cc != cb)
	goto aR
aS:
	cd = eg
	goto aT
aU:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(ap == 1) != 0 {
		goto a4
	}
	cf = av
a5:
	bc = cf
	goto aV
a4:
	m.StepsLeft = b - 1
	ei = Fn4484(m, g)
	a = m.M
	b = m.StepsLeft
	ce = 1
	ej = m.G1
	if ej == ce {
		bf = av
		bg = aw
		bh = at
		bi = au
		bj = ce
		goto d
	}
	cf = ei
	goto a5
aW:
	m.StepsLeft = b - 1
	el = Fn4491(m, bc)
	a = m.M
	b = m.StepsLeft
	cg = el + 12
	em = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = cg
	ci = em
	goto aX
aZ:
	m.StepsLeft = b - 1
	Fn9378(m, g, at, 0, be)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		bf = bd
		bg = be
		bh = at
		bi = au
		bj = 2
		goto d
	}
	goto a0
a1:
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	cj = eq
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(g))) = D & -3145729
	goto g
B:
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = 127
	cm = int32(uint32(eD)>>22) & cl
	ax = cm
	ay = base.B2i32(cm != cl)
	goto C
D:
	cn = eE
	goto E
F:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 1) != 0 {
		goto a6
	}
	cp = ax
a7:
	az = cp
	goto G
a6:
	m.StepsLeft = b - 1
	eG = Fn4484(m, c)
	a = m.M
	b = m.StepsLeft
	co = 1
	eH = m.G1
	if eH == co {
		j = X
		k = ax
		l = ay
		n = an
		o = ao
		p = Y
		q = Z
		r = aa
		s = ab
		t = co
		goto a
	}
	cp = eG
	goto a7
H:
	cq = 0
	if az < cq {
		bk = cq
		goto h
	}
	cr = az & 16777215
	eJ = *(*int32)(unsafe.Add(a, _consts[7]))
	if eJ <= cr {
		bk = 0
		goto h
	}
	eK = *(*int32)(unsafe.Add(a, uint32(cr<<4)+uint32(_consts[8])))
	bk = eK
h:
	bl = c + 16
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eL&32 != 0 {
		goto a8
	}
	cs = bl
a9:
	bm = cs
	v = bl
	aA = base.B2i32(O <= 0)
	bn = bk
	goto I
a8:
	eM = *(*int32)(unsafe.Add(a, uint32(bl)))
	cs = eM
	goto a9
J:
	if aA != 0 {
		cX = X
		L = bm
		cY = v
		bO = aA
		R = bn
		bP = Y
		cZ = Z
		bQ = aa
		bR = ab
		goto au
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bo
	ct = bo
	goto K
M:
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = bt
	G = bt
	aB = base.B2i32(bt == 0)
	goto N
O:
	if aB != 0 {
		bu = aB
		goto i
	}
	cw = G & 3
	if cw != 0 {
		bu = cw
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(G)))
	cy = base.B2i32(cx&31 == 5)
	if cx&31 == 5 {
		P = G
		bx = cy
		goto U
	}
	bu = cy
i:
	bv = bu
	goto P
Q:
	m.StepsLeft = b - 1
	eR = Fn7537(m, G, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		j = E
		k = G
		l = v
		n = bv
		o = F
		p = bp
		q = bq
		r = br
		s = bs
		t = 2
		goto a
	}
	bw = eR
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = bw
	goto T
V:
	z = d + 8
	A = d + 16
	w = base.B2i32(F == 0)
	x = d + 12
	goto W
X:
	m.StepsLeft = b - 1
	eW = Fn4521(m, c, P)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		j = E
		k = P
		l = v
		n = bx
		o = F
		p = z
		q = A
		r = w
		s = x
		t = 3
		goto a
	}
	H = eW
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn9745(m, P, A, w, x, z, H)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		j = E
		k = P
		l = v
		n = H
		o = F
		p = z
		q = A
		r = w
		s = x
		t = 4
		goto a
	}
	goto aa
ab:
	cz = E + 4
	aC = F + 1
	cA = base.B2i32(aC != O)
	if aC != O {
		E = cz
		cu = cA
		cv = H
		F = aC
		bp = z
		bq = A
		br = w
		bs = x
		goto L
	}
	by = cz
	bz = cA
	aD = aC
	goto ac
ad:
	af = 0
	e2 = m.G1
	if e2 == 2 {
		goto ba
	}
	h = c
	cB = af
	cC = af
	bA = af
	bB = af
bb:
	fc = m.G1
	if fc == 2 {
		goto bc
	}
	aE = af
bd:
	fj = m.G1
	if fj == 0 {
		goto be
	}
	aF = cB
	aG = cC
bf:
	fk = m.G1
	if aG != 0 {
		goto bg
	}
	cE = 1
bh:
	if cE == 0 {
		I = aF
		goto c
	}
	fl = m.G1
	cF = 0
	if base.B2i32(fl == cF)|base.B2i32(aE == cF) != 0 {
		goto bi
	}
bj:
	fn = m.G1
	if fn == 0 {
		goto bk
	}
	aH = aF
	bC = aG
	aI = bA
	aJ = bB
bl:
	fp = m.G1
	if fp == 0 {
		goto bm
	}
	aK = aH
	aL = bC
bn:
	fq = m.G1
	if aL != 0 {
		goto bo
	}
	cI = 1
bp:
	if cI != 0 {
		goto bq
	}
	bD = aK
br:
	fu = m.G1
	if fu == 0 {
		goto bs
	}
	cM = bD
	cN = aL
bt:
	bE = cM
	bF = cN
bu:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(aE == 2) != 0 {
		goto bv
	}
bw:
	fz = m.G1
	if fz == 0 {
		goto bx
	}
	cO = bE
by:
	I = cO
c:
	fB = m.G1
	cP = 3145728
	if base.B2i32(fB == 0)&base.B2i32(I&cP == cP) != 0 {
		goto bz
	}
j:
	fL = m.G1
	if fL == 1 {
		j = by
		k = bz
		l = v
		n = H
		o = aD
		p = z
		q = A
		r = w
		s = x
		t = 5
		goto a
	}
	goto ae
ba:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 20
	e6 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	h = e7
	cB = fb
	cC = e8
	bA = e9
	bB = fa
	goto bb
e:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = bK
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = h
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = bJ
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 20
	goto j
bc:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	aE = fi
	goto bd
be:
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = cD
	aG = base.B2i32(cD&1074288640 == 0)
	goto bf
bg:
	cE = fk
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn9394(m, h)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		bG = aF
		bH = aG
		bI = bA
		bJ = bB
		bK = 0
		goto e
	}
	goto bj
bk:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B&8192 == 0 {
		I = B
		goto c
	}
	if h == 0 {
		I = B
		goto c
	}
	if h&3 != 0 {
		I = B
		goto c
	}
	if B&1073745920 == 0 {
		I = B
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aH = B
	bC = 1
	aI = fo
	aJ = base.B2i32(uint32(B&532676608) < 12582912)
	goto bl
bm:
	if aJ != 0 {
		bE = aH
		bF = bC
		goto bu
	}
	cG = 127
	cH = int32(uint32(aH)>>22) & cG
	aK = cH
	aL = base.B2i32(cH != cG)
	goto bn
bo:
	cI = fq
	goto bp
bq:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(aE == 1) != 0 {
		goto bA
	}
	cK = aK
bB:
	bD = cK
	goto br
bA:
	m.StepsLeft = b - 1
	fs = Fn4484(m, h)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	ft = m.G1
	if ft == cJ {
		bG = aK
		bH = aL
		bI = aI
		bJ = aJ
		bK = cJ
		goto e
	}
	cK = fs
	goto bB
bs:
	m.StepsLeft = b - 1
	fv = Fn4491(m, bD)
	a = m.M
	b = m.StepsLeft
	cL = fv + 12
	fw = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = cL
	cN = fw
	goto bt
bv:
	m.StepsLeft = b - 1
	Fn9378(m, h, aI, 0, bF)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		bG = bE
		bH = bF
		bI = aI
		bJ = aJ
		bK = 2
		goto e
	}
	goto bw
bx:
	fA = *(*int32)(unsafe.Add(a, uint32(h)))
	cO = fA
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(h))) = I & -3145729
	goto j
af:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	cQ = 127
	cR = int32(uint32(fN)>>22) & cQ
	aM = base.B2i32(cR != cQ)
	aN = cR
	goto ag
ah:
	cS = fO
	goto ai
aj:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 6) != 0 {
		goto bC
	}
	cT = aN
bD:
	aO = cT
	goto ak
bC:
	m.StepsLeft = b - 1
	fQ = Fn4484(m, c)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		j = aM
		k = aN
		l = v
		n = H
		o = aD
		p = z
		q = A
		r = w
		s = x
		t = 6
		goto a
	}
	cT = fQ
	goto bD
al:
	cU = 0
	if aO < cU {
		bL = cU
		goto k
	}
	cV = aO & 16777215
	fT = *(*int32)(unsafe.Add(a, _consts[7]))
	if fT <= cV {
		bL = 0
		goto k
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cV<<4)+uint32(_consts[8])))
	bL = fU
k:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fV&32 != 0 {
		goto bE
	}
	bM = v
bF:
	cW = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = fY
	J = bM
	Q = bM + cW
	aQ = fX
	K = bL
	aR = d + 16
	ai = cW
	goto am
bE:
	fW = *(*int32)(unsafe.Add(a, uint32(v)))
	bM = fW
	goto bF
an:
	m.StepsLeft = b - 1
	f0 = Fn9746(m, J, Q, K, aR, aQ, aP)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		j = aP
		k = J
		l = Q
		n = aQ
		o = K
		p = aR
		q = ai
		r = w
		s = x
		t = 7
		goto a
	}
	aj = f0
	goto ao
ap:
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = f4
	aT = f3
	aU = aj + J
	aV = d + 16
	goto aq
ar:
	m.StepsLeft = b - 1
	f6 = Fn9747(m, c, aU, Q, K, aV, aT, aS)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		j = aj
		k = J
		l = Q
		n = aS
		o = K
		p = aT
		q = ai
		r = aU
		s = aV
		t = 8
		goto a
	}
	bN = f6
	goto as
av:
	c0 = c + 12
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bS = c0
	S = c1 + L
	aW = c1
	goto aw
ax:
	aX = 0
	gb = m.G1
	if gb == 2 {
		goto bG
	}
	aY = c
	N = L
	C = S
	bT = R
	c2 = aX
	c3 = aX
bH:
	gm = m.G1
	if gm == 2 {
		goto bI
	}
	bU = aX
bJ:
	gu = m.G1
	if gu == 0 {
		goto bK
	}
	U = c2
	c6 = aX
	ak = c3
bL:
	gw = m.G1
	if gw == 0 {
		goto bM
	}
bN:
	gx = m.G1
	c7 = 0
	if base.B2i32(gx == c7)|base.B2i32(bU == c7) != 0 {
		goto bO
	}
	bV = aY
bP:
	gA = m.G1
	if gA == 0 {
		goto bQ
	}
	c8 = U
bR:
	c9 = bV
	V = c8
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = m.G1
	if gB != 0 {
		goto bT
	}
	aZ = ak + 12
bU:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(bU == 1) != 0 {
		goto bV
	}
	a0 = aZ
bW:
	gF = m.G1
	if gF == 0 {
		goto bX
	}
	bW = V
bY:
	gI = m.G1
	if gI == 0 {
		al = bW
		goto f
	}
	db = bW
bZ:
	gJ = m.G1
	if gJ == 0 {
		goto b0
	}
	de = db
b1:
	al = de
f:
	gL = m.G1
	if gL != 0 {
		goto b2
	}
	df = al - N
b3:
	bX = df
l:
	gM = m.G1
	if gM == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gW = m.G1
	if gW == 1 {
		j = bS
		k = L
		l = S
		n = bO
		o = R
		p = bP
		q = aW
		r = bQ
		s = bR
		t = 9
		goto a
	}
	a3 = dj
	goto ay
bG:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 24
	gf = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(T)))
	gh = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(T)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(T)+20))
	aY = gg
	N = gh
	C = gi
	bT = gj
	c2 = gk
	c3 = gl
	goto bH
n:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = di
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(W))) = dg
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = dh
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = ak
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 24
	dj = 0
	goto m
bI:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	bU = gt
	goto bJ
bK:
	gv = m.G0
	c4 = gv - 16
	m.G0 = c4
	c5 = 0
	U = c5
	c6 = base.B2i32(N == c5)
	ak = c4
	goto bL
bM:
	if c6 != 0 {
		bX = U
		goto l
	}
	if uint32(C) <= uint32(N) {
		bX = U
		goto l
	}
	goto bN
bO:
	m.StepsLeft = b - 1
	gy = Fn9478(m, aY)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		dg = aY
		dh = U
		di = 0
		goto n
	}
	bV = gy
	goto bP
bQ:
	if bV != 0 {
		db = U
		goto bZ
	}
	c8 = N
	goto bR
bT:
	aZ = c9
	goto bU
bV:
	m.StepsLeft = b - 1
	gD = Fn4530(m, V, C, aZ, bT)
	a = m.M
	b = m.StepsLeft
	da = 1
	gE = m.G1
	if gE == da {
		dg = aZ
		dh = V
		di = da
		goto n
	}
	a0 = gD
	goto bW
bX:
	if uint32(a0-9) < 5 {
		goto o
	}
	if a0 == 0 {
		goto o
	}
	if a0 != 32 {
		al = V
		goto f
	}
o:
	gG = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	a1 = V + gG
	gH = base.B2i32(uint32(a1) < uint32(C))
	if uint32(a1) < uint32(C) {
		c9 = gH
		V = a1
		goto bS
	}
	bW = a1
	goto bY
b0:
	a2 = N
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if dc != 0 {
		goto b6
	}
b7:
	dd = a2 + 1
	if dd != C {
		a2 = dd
		goto b5
	}
	de = C
	goto b1
b6:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[58]))))
	if gK == 0 {
		al = a2
		goto f
	}
	goto b7
b2:
	df = al
	goto b3
b4:
	m.G0 = ak + 16
	dj = bX
	goto m
az:
	bY = bO
	goto aA
aB:
	m.StepsLeft = b - 1
	gZ = Fn9749(m, c, bY, S, R)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		j = a3
		k = L
		l = S
		n = bY
		o = R
		p = bP
		q = aW
		r = bQ
		s = bR
		t = 10
		goto a
	}
	dk = gZ
	goto aC
aD:
	if am <= 0 {
		goto b8
	}
p:
	dn = dm - bZ
	if am <= 0 {
		a6 = dn
		goto q
	}
	a5 = dn - am
	if a5 == 0 {
		a6 = a5
		goto q
	}
	base.MemoryCopy(m, a4, am+a4, a5)
	a6 = a5
q:
	do = 12
	*(*int32)(unsafe.Add(a, uint32(c+do))) = a6
	b0 = *(*int32)(unsafe.Add(a, uint32(dl+do)))
	dp = a4 + a6
	g2 = 0
	*(*uint8)(unsafe.Add(a, uint32(dp))) = uint8(g2)
	if b0 < 2 {
		goto r
	}
	if b0 == 0 {
		goto r
	}
	base.MemoryFill(m, dp, int32(0), b0)
r:
	if O <= 0 {
		goto s
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if dq&3145728 == 1048576 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dq & -3145729
s:
	dr = c
b9:
	m.G0 = d + 288
	m.StepsLeft = b
	return dr
b8:
	if bZ <= 0 {
		dr = 2
		goto b9
	}
	goto p
	goto p
}
func Fn9693(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cH, cI, cJ, cK, cL, E, cM, cN, cO, cP, cQ, cR, c, k, bo int32
	var S, bp, n, cS, cT, cU, cV, cW, cX, cY, d, cZ, c0, bq, ai, p int32
	var c1, br, c2, bs, aH, c3, bt, aI, c4, c5, c6, c7, c8, F, c9, da int32
	var db, dc, dd, de, aj, ak, aJ, al, aK, bu, df, T, dg, dh, di, dj int32
	var dk, dl, dm, aL, dn, bv, aM, do, dp, r, dq, dr, bw, U, ds, aN int32
	var aO, bx, dt, aP, by, du, bz, dv, dw, bA, bB, bC, bD, dx, dy, dz int32
	var dA, dB, dC, G, dD, dE, dF, bE, dG, V, dH, dI, bF, bG, bH, am int32
	var dJ, aQ, dK, dL, dM, dN, dO, H, dP, dQ, dR, dS, dT, dU, an, ao int32
	var aR, ap, aS, bI, dV, W, dW, dX, dY, dZ, d0, d1, d2, aT, d3, bJ int32
	var aU, d4, d5, s, d6, d7, bK, X, d8, aV, aW, bL, d9, aX, bM, ea int32
	var bN, eb, ec, bO, bP, bQ, bR, ed, ee, ef, eg, eh, ei, I, ej, ek int32
	var el, bS, bT, em, Y, en, bU, bV, l, w, eo, ep, bW, bX, eq, er int32
	var aq, es, et, eu, ev, ew, ex, ar, ey, ez, eA, eB, as, aY, aZ, a0 int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, bY, bZ, b0, eK, eL, b1, eM, eN int32
	var eO, eP, eQ, eR, eS, at, eT, eU, eV, b2, eW, au, eX, eY, eZ, J int32
	var e0, y, e1, e2, e3, e4, b3, e5, e6, a1, e7, b4, e8, a2, e9, fa int32
	var b5, K, fb, fc, b6, fd, fe, b7, b8, a3, ff, fg, z, fh, fi, fj int32
	var b9, fk, ca, a4, fl, cb, L, av, Z, fm, fn, fo, aa, fp, fq, fr int32
	var ab, x, N, fs, ft, aw, fu, fv, fw, ac, fx, cc, cd, O, q, ce int32
	var fy, cf, fz, a5, a6, fA, A, ad, fB, fC, fD, u, fE, fF, fG, fH int32
	var B, fI, fJ, fK, C, fL, fM, fN, ax, fO, fP, fQ, a7, fR, o, ay int32
	var az, P, t, fS, fT, fU, ae, aA, fV, cg, fW, fX, v, fY, fZ, f0 int32
	var f1, f2, f3, ch, f4, f5, a8, aB, f6, f7, f8, f9, ga, gb, gc, a9 int32
	var gd, ci, ge, gf, ba, gg, gh, cj, gi, ck, cl, gj, gk, gl, gm, gn int32
	var gp, cm, gq, gr, gs, gt, gu, gv, gw, aC, af, gx, cn, gy, gz, D int32
	var gA, gB, gC, gD, gE, gF, co, gG, gH, bb, aD, gI, gJ, gK, gL, gM int32
	var gN, gO, bc, gP, cp, gQ, gR, bd, gS, gT, cq, gU, cr, cs, gV, gW int32
	var gX, gY, gZ, g0, ct, g1, g2, g3, g4, g5, g6, ag, g7, g8, g9, aE int32
	var ha, hb, hc, hd, cu, be, cv, cw, cx, cy, he, bf, aF, bg, bh, bi int32
	var hf, cz, hg, hh, hi, hj, hk, bj, hl, hm, hn, ah, bk, cA, ho, hp int32
	var hq, hr, hs, ht, hu, bl, hv, hw, aG, cB, hx, cC, cD, hy, hz, hA int32
	var hB, bm, hC, cE, hD, hE, cF, cG, hF, hG, hH, hI, hJ, hK, bn, hL int32
	var hM, hN, hO, hP, e, f, g, h, i, j, hQ, hR, hS, hT, hU, hV int32
	var Q, hW, hX, hY int32
	_, _ = gh, gT
	R = 0
	cH = m.G1
	if cH == 2 {
		goto y
	}
	c = l0
	k = l1
	bo = R
	S = R
	bp = R
	n = R
z:
	cS = m.G1
	if cS == 2 {
		goto A
	}
	d = R
B:
	cZ = m.G1
	if cZ == 0 {
		goto C
	}
	ai = bo
	p = bp
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	aH = ai
F:
	c3 = m.G1
	bt = 0
	if base.B2i32(c3 == bt)|base.B2i32(d == bt) != 0 {
		goto G
	}
	V = aH
H:
	dH = m.G1
	if dH == 0 {
		goto I
	}
	am = V
f:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 1) != 0 {
		goto J
	}
	Y = am
K:
	en = m.G1
	if en == 0 {
		goto L
	}
	bV = S
M:
	l = Y
	w = bV
g:
	eo = m.G1
	if eo == 0 {
		goto N
	}
	aq = k
O:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(d == 2) != 0 {
		goto P
	}
	au = aq
Q:
	eX = m.G1
	if eX == 0 {
		goto R
	}
	L = au
	av = l
	Z = w
S:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(d == 3) != 0 {
		goto T
	}
	aa = av
U:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
W:
	fr = m.G1
	if fr == 0 {
		O = L
		q = aa
		ce = Z
		goto X
	}
	ab = L
	x = aa
	N = Z
b:
	fs = m.G1
	if fs == 0 {
		goto Y
	}
	aw = ab
Z:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(d == 5) != 0 {
		goto aa
	}
	ac = aw
ab:
	fx = m.G1
	if fx == 0 {
		goto ac
	}
	cd = N
ad:
	O = ac
	q = x
	ce = cd
X:
	fy = m.G1
	if fy == 0 {
		goto ae
	}
	A = ce
	ad = n
af:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(d == 6) != 0 {
		goto ag
	}
	u = O
ah:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
aj:
	fG = m.G1
	if fG == 0 {
		goto ak
	}
	B = ad
al:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(d == 8) != 0 {
		goto am
	}
	C = A
an:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(d == 9) != 0 {
		goto ao
	}
ap:
	fN = m.G1
	if fN == 0 {
		goto aq
	}
	ax = c
ar:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(d == 10) != 0 {
		goto as
	}
	a7 = ax
at:
	fR = m.G1
	if fR == 0 {
		be = a7
		cv = u
		cw = q
		cx = C
		cy = B
		goto au
	}
	o = a7
	ay = u
	az = q
	P = C
	t = B
c:
	fS = m.G1
	if fS == 0 {
		goto av
	}
	ae = ay
	aA = az
aw:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(d == 11) != 0 {
		goto ax
	}
	v = aA
ay:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(d == 12) != 0 {
		goto az
	}
aA:
	gu = m.G1
	if gu == 0 {
		goto aB
	}
	aC = ae
	af = P
aC:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(d == 13) != 0 {
		goto aD
	}
	D = aC
aE:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(d == 14) != 0 {
		goto aF
	}
aG:
	g5 = m.G1
	if g5 == 0 {
		goto aH
	}
	ag = af
aI:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(d == 15) != 0 {
		goto aJ
	}
	aE = o
aK:
	ha = m.G1
	if ha == 0 {
		goto aL
	}
aM:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(d == 16) != 0 {
		goto aN
	}
	cu = aE
aO:
	be = cu
	cv = D
	cw = v
	cx = ag
	cy = t
au:
	he = m.G1
	if he == 0 {
		goto aP
	}
	bf = be
	aF = cv
	bg = cw
	bh = cx
	bi = cy
h:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(d == 17) != 0 {
		goto aQ
	}
aR:
	hP = m.G1
	if hP == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 24
	cL = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	cN = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(E)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = cM
	k = cR
	bo = cN
	S = cO
	bp = cP
	n = cQ
	goto z
a:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = j
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = i
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 24
	m.StepsLeft = b
	return 0
A:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	d = cY
	goto B
C:
	c0 = m.G0
	bq = c0 - 32
	m.G0 = bq
	ai = base.B2i32(k == 0)
	p = bq
	goto D
E:
	if ai != 0 {
		am = ai
		goto f
	}
	br = k & 3
	if br != 0 {
		am = br
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	bs = base.B2i32(2 <= uint32(c2&31-5))
	if bs != 0 {
		aH = bs
		goto F
	}
	l = k
	w = S
	goto g
G:
	aI = 0
	c4 = m.G1
	if c4 == 2 {
		goto aT
	}
	aj = k
	ak = 5
	aJ = 16861417
	al = 3377
	aK = aI
	bu = aI
aU:
	df = m.G1
	if df != 0 {
		goto aV
	}
	T = 2
aW:
	dg = m.G1
	if dg == 2 {
		goto aX
	}
	aL = aI
aY:
	dn = m.G1
	bv = 0
	if base.B2i32(dn == bv)|base.B2i32(aL == bv) != 0 {
		goto aZ
	}
	r = aK
a0:
	dq = m.G1
	if dq == 0 {
		goto a1
	}
	aP = ak
	by = T
a2:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(aL == 1) != 0 {
		goto a3
	}
a4:
	dw = m.G1
	if dw == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dG = m.G1
	if dG == 1 {
		e = c
		f = k
		g = aH
		h = S
		i = n
		j = 0
		goto a
	}
	V = bE
	goto H
j:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bD
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aj
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bB
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 24
	bE = 0
	goto i
aT:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 24
	c8 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(F)))
	da = *(*int32)(unsafe.Add(a, uint32(F)+4))
	db = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(F)+16))
	de = *(*int32)(unsafe.Add(a, uint32(F)+20))
	aj = c9
	ak = da
	aJ = db
	al = dc
	aK = dd
	bu = de
	goto aU
aV:
	T = bu
	goto aW
aX:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aL = dm
	goto aY
aZ:
	aM = 0
	m.StepsLeft = b - 1
	do = Fn10917(m, aj, al, aM, aM)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		bA = ak
		bB = T
		bC = aK
		bD = aM
		goto j
	}
	r = do
	goto a0
a1:
	switch r - 2 {
	case 0, 8:
		bx = T
		goto a6
	default:
	}
	if r == 0 {
		goto k
	}
	if r&3 != 0 {
		goto k
	}
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	aN = T
	aO = dr & 31
l:
	if aO != ak {
		goto a7
	}
	bx = r
a6:
	bE = bx
	goto i
a7:
	m.StepsLeft = b - 1
	dt = Fn9870(m, al)
	a = m.M
	b = m.StepsLeft
	aP = dt
	by = aN
	goto a2
k:
	bw = 1
	U = base.I32_rotl(r, int32(31))
	if base.B2i32(uint32(U) <= 5)&(int32(base.Ui32(int32(43))>>(uint(U)%32))&bw) == 0 {
		aN = U
		aO = r&bw | 20
		goto l
	}
	ds = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[59])))
	aN = U
	aO = ds
	goto l
a3:
	m.StepsLeft = b - 1
	Fn5025(m, aj, aJ, aP, r)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dv = m.G1
	if dv == bz {
		bA = aP
		bB = by
		bC = r
		bD = bz
		goto j
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	dI = base.B2i32(V != 2)
	if V != 2 {
		l = V
		w = dI
		goto g
	}
	bF = 2
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	bH = base.B2i32(bG&31 == 6)
	if bG&31 == 6 {
		ab = k
		x = bF
		N = bH
		goto b
	}
	bf = c
	aF = k
	bg = bF
	bh = bH
	bi = n
	goto h
J:
	aQ = 0
	dK = m.G1
	if dK == 2 {
		goto a8
	}
	an = k
	ao = 5
	aR = 16861417
	ap = 3377
	aS = aQ
	bI = aQ
a9:
	dV = m.G1
	if dV != 0 {
		goto ba
	}
	W = 2
bb:
	dW = m.G1
	if dW == 2 {
		goto bc
	}
	aT = aQ
bd:
	d3 = m.G1
	bJ = 0
	if base.B2i32(d3 == bJ)|base.B2i32(aT == bJ) != 0 {
		goto be
	}
	s = aS
bf:
	d6 = m.G1
	if d6 == 0 {
		goto bg
	}
	aX = ao
	bM = W
bh:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aT == 1) != 0 {
		goto bi
	}
bj:
	ec = m.G1
	if ec == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bT = 1
	em = m.G1
	if em == bT {
		e = c
		f = k
		g = am
		h = S
		i = n
		j = bT
		goto a
	}
	Y = bS
	goto K
n:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bR
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(I))) = an
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bP
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 24
	bS = 0
	goto m
a8:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 24
	dO = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(H)))
	dQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(H)+20))
	an = dP
	ao = dQ
	aR = dR
	ap = dS
	aS = dT
	bI = dU
	goto a9
ba:
	W = bI
	goto bb
bc:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	aT = d2
	goto bd
be:
	aU = 0
	m.StepsLeft = b - 1
	d4 = Fn10917(m, an, ap, aU, aU)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		bO = ao
		bP = W
		bQ = aS
		bR = aU
		goto n
	}
	s = d4
	goto bf
bg:
	switch s - 2 {
	case 0, 8:
		bL = W
		goto bl
	default:
	}
	if s == 0 {
		goto o
	}
	if s&3 != 0 {
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(s)))
	aV = W
	aW = d7 & 31
p:
	if aW != ao {
		goto bm
	}
	bL = s
bl:
	bS = bL
	goto m
bm:
	m.StepsLeft = b - 1
	d9 = Fn9870(m, ap)
	a = m.M
	b = m.StepsLeft
	aX = d9
	bM = aV
	goto bh
o:
	bK = 1
	X = base.I32_rotl(s, int32(31))
	if base.B2i32(uint32(X) <= 5)&(int32(base.Ui32(int32(43))>>(uint(X)%32))&bK) == 0 {
		aV = X
		aW = s&bK | 20
		goto p
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[59])))
	aV = X
	aW = d8
	goto p
bi:
	m.StepsLeft = b - 1
	Fn5025(m, an, aR, aX, s)
	a = m.M
	b = m.StepsLeft
	bN = 1
	eb = m.G1
	if eb == bN {
		bO = aX
		bP = bM
		bQ = s
		bR = bN
		goto n
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bU = base.B2i32(Y == 2)
	if Y == 2 {
		bf = c
		aF = k
		bg = Y
		bh = bU
		bi = n
		goto h
	}
	bV = bU
	goto M
N:
	ep = base.B2i32(l == 0)
	if l == 0 {
		ab = ep
		x = l
		N = w
		goto b
	}
	bW = l & 3
	if bW != 0 {
		ab = bW
		x = l
		N = w
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	eq = base.B2i32(bX&31 != 6)
	if bX&31 != 6 {
		ab = eq
		x = l
		N = w
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aq = er
	goto O
P:
	et = m.G1
	if et == 2 {
		goto bn
	}
	as = l
	aY = c
	aZ = aq
	a0 = 1
bo:
	eC = m.G1
	eD = m.G1
	if eD == 2 {
		goto bp
	}
	bY = 0
bq:
	if base.B2i32(eC == 0)|base.B2i32(bY == 0) != 0 {
		goto br
	}
	b1 = as
bs:
	eM = m.G1
	if eM == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eW = m.G1
	if eW == 1 {
		e = c
		f = aq
		g = l
		h = w
		i = n
		j = 2
		goto a
	}
	au = b2
	goto Q
bn:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 16
	ex = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(ar)))
	ez = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = ey
	aY = ez
	aZ = eA
	a0 = eB
	goto bo
bu:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = b0
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(at))) = as
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = a0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 16
	b2 = 0
	goto q
bp:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bY = eJ
	goto bq
br:
	bZ = 1
	b0 = 0
	m.StepsLeft = b - 1
	eK = Fn8656(m, as, aY, aZ, a0, bZ, b0)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == bZ {
		goto bu
	}
	b1 = eK
	goto bs
bt:
	b2 = b1
	goto q
R:
	eY = base.B2i32(au < 0)
	if au < 0 {
		o = c
		ay = eY
		az = l
		P = w
		t = n
		goto c
	}
	eZ = m.G0
	J = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(eZ-16)+12)) = J
	e0 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	y = e0
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if e1 != 0 {
		goto bw
	}
bx:
	e3 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if e4&2147418113 == 1717960705 {
		goto by
	}
	b3 = y + 28
	e5 = *(*int32)(unsafe.Add(a, uint32(J)))
	e6 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if uint32(b3) < uint32(e5+e6<<2) {
		y = b3
		goto bv
	}
d:
	b7 = J + 68
bz:
	b8 = 2
	a3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if a3 == 0 {
		z = b8
		goto r
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a3)))
	if ff&126976 != 8192 {
		z = b8
		goto r
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	z = fg
r:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if fh&32 != 0 {
		goto bA
	}
	b9 = z + 36
	fk = *(*int32)(unsafe.Add(a, uint32(z+28)))
	ca = b9
	a4 = b9 + fk<<2
bB:
	fl = *(*int32)(unsafe.Add(a, uint32(a4)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	L = cb
	av = fl - cb
	Z = a4
	goto S
s:
	b7 = K - 8
	goto bz
e:
	fb = *(*int32)(unsafe.Add(a, uint32(J - -64)))
	if fb == K {
		goto d
	}
	fc = *(*int32)(unsafe.Add(a, uint32(K)))
	b6 = 5
	if fc&b6 != b6 {
		goto s
	}
	fd = *(*int32)(unsafe.Add(a, uint32(K+4)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+1)))
	if fe&1 == 0 {
		goto s
	}
	goto d
by:
	fa = *(*int32)(unsafe.Add(a, uint32(y+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(fa+4)))
	if b5 == 0 {
		goto d
	}
	K = b5
	goto e
bC:
	a1 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if e7&2 != 0 {
		K = a1
		goto e
	}
	b4 = a1
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b4-4)))
	a2 = e8 & -4
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if e9&2 == 0 {
		b4 = a2
		goto bD
	}
	K = a2
	goto e
bw:
	e2 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if e2 != 0 {
		goto bC
	}
	goto bx
bA:
	fi = *(*int32)(unsafe.Add(a, uint32(z+44)))
	fj = *(*int32)(unsafe.Add(a, uint32(z+48)))
	ca = fi
	a4 = fj
	goto bB
T:
	m.StepsLeft = b - 1
	fn = Fn9505(m, c, L, av)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		e = c
		f = L
		g = av
		h = Z
		i = n
		j = 3
		goto a
	}
	aa = fn
	goto U
V:
	m.StepsLeft = b - 1
	Fn9485(m, aa, c)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		e = c
		f = L
		g = aa
		h = Z
		i = n
		j = 4
		goto a
	}
	goto W
Y:
	ft = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aw = ft
	goto Z
aa:
	m.StepsLeft = b - 1
	fv = Fn9723(m, c, x, aw)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		e = c
		f = aw
		g = x
		h = N
		i = n
		j = 5
		goto a
	}
	ac = fv
	goto ab
ac:
	cc = base.B2i32(ac < 0)
	if ac < 0 {
		o = c
		ay = ac
		az = x
		P = cc
		t = n
		goto c
	}
	cd = cc
	goto ad
ae:
	cf = 12
	fz = *(*int32)(unsafe.Add(a, uint32(q+cf)))
	a5 = fz + O
	a6 = c + cf
	fA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if fA < a5 {
		o = c
		ay = O
		az = q
		P = a5
		t = a6
		goto c
	}
	A = a5
	ad = a6
	goto af
ag:
	m.StepsLeft = b - 1
	fC = Fn9505(m, c, 0, O)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		e = c
		f = O
		g = q
		h = A
		i = ad
		j = 6
		goto a
	}
	u = fC
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn9485(m, u, c)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		e = c
		f = u
		g = q
		h = A
		i = ad
		j = 7
		goto a
	}
	goto aj
ak:
	fH = *(*int32)(unsafe.Add(a, uint32(ad)))
	B = fH - A
	goto al
am:
	m.StepsLeft = b - 1
	fJ = Fn9505(m, c, A, B)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		e = c
		f = u
		g = q
		h = A
		i = B
		j = 8
		goto a
	}
	C = fJ
	goto an
ao:
	m.StepsLeft = b - 1
	Fn9485(m, C, c)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		e = c
		f = u
		g = q
		h = C
		i = B
		j = 9
		goto a
	}
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = u
	ax = p + 16
	goto ar
as:
	m.StepsLeft = b - 1
	fP = Fn3889(m, 3, ax)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		e = ax
		f = u
		g = q
		h = C
		i = B
		j = 10
		goto a
	}
	a7 = fP
	goto at
av:
	fT = *(*int32)(unsafe.Add(a, _consts[9]))
	fU = *(*int32)(unsafe.Add(a, _consts[60]))
	ae = fT
	aA = fU
	goto aw
ax:
	cg = 0
	m.StepsLeft = b - 1
	fW = Fn9388(m, ae, cg, cg, aA)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		e = o
		f = ae
		g = aA
		h = P
		i = t
		j = 11
		goto a
	}
	v = fW
	goto ay
az:
	fZ = m.G1
	if fZ == 2 {
		goto bE
	}
	a8 = v
	aB = o
bF:
	f6 = m.G1
	if f6 == 2 {
		goto bG
	}
	a9 = 0
bH:
	gd = m.G1
	ci = 0
	if base.B2i32(gd == ci)|base.B2i32(a9 == ci) != 0 {
		goto bI
	}
	ba = aB
bJ:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(a9 == 1) != 0 {
		goto bK
	}
t:
	gt = m.G1
	if gt == 1 {
		e = o
		f = ae
		g = v
		h = P
		i = t
		j = 12
		goto a
	}
	goto aA
bE:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 8
	f3 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	f5 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	a8 = f4
	aB = f5
	goto bF
u:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = cl
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = a8
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = ck
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 8
	goto t
bG:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	a9 = gc
	goto bH
bI:
	m.StepsLeft = b - 1
	ge = Fn4484(m, aB)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		ck = aB
		cl = 0
		goto u
	}
	ba = ge
	goto bJ
bK:
	m.StepsLeft = b - 1
	gh = Fn4516(m, a8, ba)
	a = m.M
	b = m.StepsLeft
	cj = 1
	gi = m.G1
	if gi == cj {
		ck = ba
		cl = cj
		goto u
	}
	goto t
aB:
	gv = *(*int32)(unsafe.Add(a, _consts[9]))
	gw = *(*int32)(unsafe.Add(a, _consts[60]))
	aC = gv
	af = gw
	goto aC
aD:
	cn = 0
	m.StepsLeft = b - 1
	gy = Fn9388(m, aC, cn, cn, af)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		e = o
		f = aC
		g = v
		h = af
		i = t
		j = 13
		goto a
	}
	D = gy
	goto aE
aF:
	gB = m.G1
	if gB == 2 {
		goto bL
	}
	bb = D
	aD = o
bM:
	gI = m.G1
	if gI == 2 {
		goto bN
	}
	bc = 0
bO:
	gP = m.G1
	cp = 0
	if base.B2i32(gP == cp)|base.B2i32(bc == cp) != 0 {
		goto bP
	}
	bd = aD
bQ:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(bc == 1) != 0 {
		goto bR
	}
v:
	g4 = m.G1
	if g4 == 1 {
		e = o
		f = D
		g = v
		h = af
		i = t
		j = 14
		goto a
	}
	goto aG
bL:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 8
	gF = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(co)))
	gH = *(*int32)(unsafe.Add(a, uint32(co)+4))
	bb = gG
	aD = gH
	goto bM
w:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = cs
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = bb
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = cr
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 8
	goto v
bN:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	bc = gO
	goto bO
bP:
	m.StepsLeft = b - 1
	gQ = Fn4484(m, aD)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		cr = aD
		cs = 0
		goto w
	}
	bd = gQ
	goto bQ
bR:
	m.StepsLeft = b - 1
	gT = Fn4516(m, bb, bd)
	a = m.M
	b = m.StepsLeft
	cq = 1
	gU = m.G1
	if gU == cq {
		cr = bd
		cs = cq
		goto w
	}
	goto v
aH:
	g6 = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = g6
	goto aI
aJ:
	m.StepsLeft = b - 1
	g8 = Fn9425(m, ag, o)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		e = o
		f = D
		g = v
		h = ag
		i = t
		j = 15
		goto a
	}
	aE = g8
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	goto aM
aN:
	m.StepsLeft = b - 1
	hc = Fn3889(m, 3, p)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		e = aE
		f = D
		g = v
		h = ag
		i = t
		j = 16
		goto a
	}
	cu = hc
	goto aO
aP:
	m.G0 = p + 32
	m.StepsLeft = b
	return be
aQ:
	cz = 0
	hg = m.G1
	if hg == 2 {
		goto bS
	}
	ah = aF
	bk = 6
	cA = cz
bT:
	ho = m.G1
	if ho == 2 {
		goto bU
	}
	bl = cz
bV:
	hv = m.G1
	hw = m.G1
	if hw != 0 {
		goto bW
	}
	aG = base.B2i32(ah != 10)
bX:
	if aG != 0 {
		goto bY
	}
	cB = 1
bZ:
	if cB != 0 {
		goto b0
	}
b1:
	hA = m.G1
	if hA == 0 {
		goto b2
	}
	bm = aG
b3:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(bl == 1) != 0 {
		goto b4
	}
b5:
	hE = m.G1
	if hE == 0 {
		goto b6
	}
b7:
	hO = m.G1
	if hO == 1 {
		e = bf
		f = aF
		g = bg
		h = bh
		i = bi
		j = 17
		goto a
	}
	goto aR
bS:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 12
	hk = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(bj)))
	hm = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	ah = hl
	bk = hm
	cA = hn
	goto bT
x:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = cG
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ah
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = cF
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 12
	goto b7
bU:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	bl = hu
	goto bV
bW:
	aG = cA
	goto bX
bY:
	cB = hv
	goto bZ
b0:
	hx = m.G1
	cC = 0
	if base.B2i32(hx == cC)|base.B2i32(bl == cC) != 0 {
		goto b8
	}
b9:
	hz = m.G1
	if hz == 0 {
		goto ca
	}
	goto b1
b8:
	cD = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, cD)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		cF = aG
		cG = cD
		goto x
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	m.StepsLeft = b - 1
	hB = Fn5003(m, ah)
	a = m.M
	b = m.StepsLeft
	bm = hB
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn5002(m, ah, bm, bk)
	a = m.M
	b = m.StepsLeft
	cE = 1
	hD = m.G1
	if hD == cE {
		cF = bm
		cG = cE
		goto x
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9788(m *base.Module, l0 int32, l1 int32) int32 {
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
	cx = Fn3887(m, a3, ak)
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
	Fn3904(m, c, R, al)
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
	cU = Fn9850(m, i)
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
	Fn3904(m, c, S, i)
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
	Fn3904(m, c, an, I)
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
	Fn10463(m, c)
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
	ar = 19475188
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
	m.StepsLeft = b - 1
	bu = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bu
	dy = *(*int32)(unsafe.Add(a, uint32(bu+28)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+12)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+328)))
	aN = dA
	aO = aM
	goto a0
a1:
	m.StepsLeft = b - 1
	dC = Fn5533(m, aN, aK, aL, ar)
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
	Fn5526(m, e, f)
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
	Fn5526(m, e, d)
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
	Fn8231(m, at)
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
	Fn8231(m, au)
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
	Fn8231(m, av)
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
	Fn5526(m, U, e)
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
func Fn10269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bl, eo, ep, eq, er, es, O, et, eu, ev, ew, ex, Y, Z, u, cr int32
	var cs, ey, ez, eA, eB, eC, eD, eE, c, eF, eG, ct, aD, P, eH, aE int32
	var v, eI, aa, eJ, ab, ac, eK, eL, cu, eM, eN, cv, w, eO, cw, aF int32
	var eP, eQ, eR, eS, eT, eU, cx, eV, eW, aG, bm, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, cy, e5, e6, cz, e7, e8, e9, fa, fb, fc, fd, cA, fe int32
	var ff, fg, cB, cC, fh, aH, fi, cD, fj, fk, fl, fm, fn, bn, fo, fp int32
	var fq, aI, bo, cE, fr, fs, ft, fu, fv, fw, fx, cF, fy, fz, bp, fA int32
	var cG, fB, fC, cH, fD, fE, fF, fG, fH, fI, fJ, bq, fK, fL, fM, cI int32
	var fN, cJ, ad, Q, e, fO, ae, fP, fQ, fR, fS, fT, af, fU, fV, fW int32
	var fX, fY, x, ag, ah, cK, cL, fZ, f0, f1, f2, f3, f4, f5, aJ, f6 int32
	var f7, cM, R, ai, f8, f9, cN, cO, br, aj, ak, ga, aK, bs, bt, gb int32
	var cP, gc, gd, cQ, ge, cR, gf, aL, gg, al, am, an, gh, cS, gi, gj int32
	var cT, cU, cV, gk, gl, gm, bu, gn, gp, gq, bv, bw, bx, by, gr, gs int32
	var gt, gu, gv, gw, ao, gx, gy, gz, cW, gA, o, gB, aM, gC, cX, cY int32
	var bz, gD, cZ, gE, gF, gG, gH, gI, bA, gJ, c0, gK, gL, gM, gN, gO int32
	var gP, gQ, c1, gR, c2, gS, aN, gT, c3, c4, gU, gV, y, gW, c5, c6 int32
	var c7, gX, c8, gY, gZ, g0, g1, g2, g3, g4, bB, g5, g6, g7, bC, g8 int32
	var bD, g9, c9, ha, da, I, hb, aO, hc, bE, bF, bG, db, dc, dd, bH int32
	var hd, bI, he, hf, hg, hh, hi, aP, hj, hk, hl, hm, p, C, de, df int32
	var hn, ho, hp, hq, hr, hs, ht, ap, hu, hv, bJ, aQ, aR, hw, dg, dh int32
	var di, bK, hx, dj, hy, hz, bL, hA, r, aS, hB, aq, hC, hD, aT, hE int32
	var bM, hF, hG, bN, hH, J, hI, hJ, hK, bO, hL, hM, hN, dk, bP, hO int32
	var aU, aV, aW, aX, hP, hQ, hR, hS, hT, hU, aY, hV, hW, hX, dl, hY int32
	var dm, dn, q, hZ, bQ, h0, h1, do, h2, h3, d, dp, dq, h4, dr, ds int32
	var dt, f, bR, h5, bS, h6, h7, h8, h9, ia, bT, ib, ic, id, aZ, S int32
	var du, ie, ig, ih, ii, ij, ik, il, dv, im, in, dw, T, io, dx, ip int32
	var iq, D, ir, dy, dz, is, it, bU, dA, a0, bV, ar, bW, dB, dC, iu int32
	var bX, iv, dD, bY, iw, ix, iy, iz, iA, iB, bZ, iC, iD, iE, dE, iF int32
	var a1, iG, iH, a2, iI, dF, iJ, iK, U, iL, dG, iM, dH, s, z, iN int32
	var as, K, iO, a3, iP, dI, dJ, b0, iQ, dK, iR, iS, iT, iU, iV, b1 int32
	var iW, dL, iX, iY, iZ, i0, i1, i2, i3, dM, i4, dN, i5, a4, i6, dO int32
	var dP, i7, i8, A, i9, dQ, dR, dS, ja, dT, jb, jc, jd, je, jf, jg int32
	var jh, b2, ji, jj, jk, b3, jl, b4, jm, dU, jn, dV, at, jo, a5, jp int32
	var jq, jr, js, jt, a6, ju, jv, jw, jx, g, V, dW, a7, jy, jz, jA int32
	var jB, jC, jD, jE, a8, jF, jG, dX, b5, au, jH, av, b6, b7, aw, a9 int32
	var dY, dZ, d0, W, jI, jJ, jK, d1, jL, jM, b8, jN, ax, jO, jP, b9 int32
	var jQ, jR, d2, ba, ay, jS, d3, d4, jT, jU, jV, ca, cb, cc, jW, jX int32
	var jY, jZ, j0, j1, bb, j2, j3, j4, d5, j5, bc, j6, j7, bd, j8, j9 int32
	var ka, cd, kb, be, ce, cf, cg, kc, d6, kd, ke, kf, kg, kh, ch, ki int32
	var kj, kk, bf, ci, cj, kl, km, kn, ko, kp, kq, kr, ck, ks, d7, kt int32
	var ku, cl, kv, d8, kw, kx, d9, ea, ky, kz, kA, kB, kC, kD, cm, kE int32
	var kF, kG, kH, kI, eb, ec, ed, ee, kJ, kK, cn, kL, kM, kN, h, i int32
	var j, k, l, kO, kP, kQ, kR, kS, kT, X, kU, kV, kW int32
	var kX, E, ef, bg, bh, az, kY, kZ, L, eg, eh, F, co, t, aA, bi int64
	var ei, bj, ej, B, ek, G, bk, aB, k0, k1, N, el, em, H, cp, aC int64
	var cq, en, n int64
	bl = 0
	eo = m.G1
	if eo == 2 {
		goto D
	}
	Y = l0
	Z = l1
	u = l2
	E = 0
	cr = bl
	cs = bl
E:
	ey = m.G1
	if ey == 2 {
		goto F
	}
	c = bl
G:
	eF = m.G1
	if eF == 0 {
		goto H
	}
	aD = cr
	P = cs
I:
	eH = m.G1
	if eH == 0 {
		goto J
	}
	aE = Y
	v = aD
K:
	eI = m.G1
	if eI == 0 {
		goto L
	}
	ab = aE
	ac = Z
M:
	eK = m.G1
	if eK|ac == 0 {
		w = ab >> 1
		goto N
	}
	eL = m.G1
	cu = 0
	if base.B2i32(eL == cu)|base.B2i32(c == cu) != 0 {
		goto O
	}
	cv = ab
P:
	w = cv
N:
	eO = m.G1
	if eO == 0 {
		goto Q
	}
	aF = ac
R:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(c == 1) != 0 {
		goto S
	}
	aH = w
T:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(c == 2) != 0 {
		goto U
	}
	cJ = v
V:
	ad = aH
	Q = aF
	e = cJ
e:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(c == 3) != 0 {
		goto W
	}
	o = u
X:
	gB = m.G1
	if gB == 0 {
		goto Y
	}
	aM = ad
	bg = E
Z:
	gC = m.G1
	if gC == 0 {
		goto aa
	}
	bz = aM
	az = bg
ab:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(c == 4) != 0 {
		goto ac
	}
	bD = bz
ad:
	g9 = m.G1
	if g9 == 0 {
		I = bD
		t = az
		goto p
	}
	c9 = bD
	co = az
ae:
	ha = m.G1
	if ha != 0 {
		goto af
	}
	da = base.I32_wrap_i64(co)
ag:
	I = da
	t = co
p:
	hb = m.G1
	if hb != 0 {
		goto ah
	}
	aO = base.B2i32(I&1 == 0)
ai:
	hc = m.G1
	if hc == 0 {
		goto aj
	}
	bH = aO
ak:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(c == 5) != 0 {
		goto al
	}
	dm = I
am:
	dn = bH
	q = dm
an:
	hZ = m.G1
	if hZ != 0 {
		goto ao
	}
	bQ = base.B2i32(q == 0)
ap:
	h0 = m.G1
	if h0 == 0 {
		goto aq
	}
	f = q
	bR = bQ
ar:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(c == 6) != 0 {
		goto as
	}
	a1 = bR
at:
	iG = m.G1
	if iG == 0 {
		goto au
	}
	a2 = a1
	aA = t
av:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(c == 7) != 0 {
		goto aw
	}
	U = a2
ax:
	iL = m.G1
	if iL == 0 {
		goto ay
	}
	s = f
	z = U
	B = aA
b:
	iN = m.G1
	if iN != 0 {
		goto az
	}
	ek = base.I64_extend_i32_u(s)
aA:
	as = s
	K = z
	G = ek
c:
	iO = m.G1
	if iO != 0 {
		goto aB
	}
	a3 = base.B2i32(G&1 == 0)
aC:
	iP = m.G1
	if iP == 0 {
		goto aD
	}
	b0 = a3
	aB = G
aE:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(c == 8) != 0 {
		goto aF
	}
	b4 = b0
aG:
	jm = m.G1
	if jm == 0 {
		at = b4
		aC = aB
		goto q
	}
	dU = b4
	cp = aB
aH:
	jn = m.G1
	if jn != 0 {
		goto aI
	}
	dV = base.I32_wrap_i64(cp)
aJ:
	at = dV
	aC = cp
q:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(c == 9) != 0 {
		goto aK
	}
	bc = at
aL:
	j6 = m.G1
	if j6 == 0 {
		goto aM
	}
	bd = K
aN:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(c == 10) != 0 {
		goto aO
	}
	cd = bc
aP:
	kb = m.G1
	if kb == 0 {
		goto aQ
	}
	be = cd
	ce = bd
	cf = o
	cq = aC
	cg = e
aR:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(c == 11) != 0 {
		goto aS
	}
aT:
	kI = m.G1
	if kI == 0 {
		goto aU
	}
	eb = be
	ec = ce
	ed = cf
	en = cq
	ee = cg
aV:
	kJ = m.G1
	if kJ == 0 {
		goto aW
	}
	cn = eb
aX:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(c == 12) != 0 {
		goto aY
	}
aZ:
	kN = m.G1
	if kN == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 28
	es = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(O)))
	eu = *(*int32)(unsafe.Add(a, uint32(O)+8))
	kX = *(*int64)(unsafe.Add(a, uint32(O)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(O)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(O)+24))
	ex = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Y = et
	Z = ex
	u = eu
	E = kX
	cr = ev
	cs = ew
	goto E
a:
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = l
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 4
	kT = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(X))) = h
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(X)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = P
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW + 28
	m.StepsLeft = b
	return 0
F:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	c = eE
	goto G
H:
	eG = m.G0
	ct = eG - 16
	m.G0 = ct
	aD = base.B2i32(2 <= uint32(Y))
	P = ct
	goto I
J:
	if aD != 0 {
		be = Y
		ce = Z
		cf = u
		cq = E
		cg = aD
		goto aR
	}
	aE = base.B2i32(Y == 0)
	v = 3
	goto K
L:
	if aE != 0 {
		ad = aE
		Q = Z
		e = v
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	eJ = base.B2i32(aa == 2)
	if aa == 2 {
		ad = aa
		Q = eJ
		e = v
		goto e
	}
	ab = aa
	ac = base.B2i32(aa&1 == 0)
	goto M
O:
	m.StepsLeft = b - 1
	eM = Fn7322(m, ab)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		h = ab
		i = ac
		j = u
		n = E
		k = v
		l = 0
		goto a
	}
	cv = eM
	goto P
Q:
	if w < 0 {
		eb = w
		ec = ac
		ed = u
		en = E
		ee = v
		goto aV
	}
	cw = base.B2i32(w == 0)
	if w == 0 {
		ad = w
		Q = cw
		e = v
		goto e
	}
	aF = cw
	goto R
S:
	eQ = m.G1
	if eQ == 2 {
		goto a1
	}
	aG = 10
	bm = w
a2:
	eX = m.G1
	eY = m.G1
	if eY == 2 {
		goto a3
	}
	cy = 0
a4:
	if base.B2i32(eX == 0)|base.B2i32(cy == 0) != 0 {
		goto a5
	}
	cz = aG
a6:
	e7 = m.G1
	if e7 == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cC = 1
	fh = m.G1
	if fh == cC {
		h = w
		i = aF
		j = u
		n = E
		k = v
		l = cC
		goto a
	}
	aH = cB
	goto T
a1:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 8
	eU = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(cx)))
	eW = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	aG = eV
	bm = eW
	goto a2
a8:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aG
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = bm
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 8
	cB = 0
	goto r
a3:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	cy = e4
	goto a4
a5:
	m.StepsLeft = b - 1
	e5 = Fn7330(m, aG, bm)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto a8
	}
	cz = e5
	goto a6
a7:
	cB = cz
	goto r
U:
	cD = 0
	fj = m.G1
	if fj == 2 {
		goto a9
	}
	aI = 3
	bo = aH
	cE = cD
ba:
	fr = m.G1
	if fr == 2 {
		goto bb
	}
	cF = cD
bc:
	fy = m.G1
	if fy == 0 {
		goto bd
	}
	bp = cE
be:
	fA = m.G1
	cG = 0
	if base.B2i32(fA == cG)|base.B2i32(cF == cG) != 0 {
		goto bf
	}
	cH = aI
bg:
	fD = m.G1
	if fD == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fN = m.G1
	if fN == 1 {
		h = aH
		i = aF
		j = u
		n = E
		k = v
		l = 2
		goto a
	}
	cJ = cI
	goto V
a9:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 12
	fn = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(bn)))
	fp = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	aI = fo
	bo = fp
	cE = fq
	goto ba
bi:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = 0
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = aI
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = bp
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 12
	cI = 0
	goto s
bb:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	cF = fx
	goto bc
bd:
	fz = *(*int32)(unsafe.Add(a, _consts[61]))
	bp = fz
	goto be
bf:
	m.StepsLeft = b - 1
	fB = Fn8532(m, bp, aI, bo)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		goto bi
	}
	cH = fB
	goto bg
bh:
	cI = cH
	goto s
W:
	ae = 0
	fP = m.G1
	if fP == 2 {
		goto bj
	}
	x = u
	ag = ae
	ah = ae
	cK = ae
	cL = ae
bk:
	fZ = m.G1
	if fZ == 2 {
		goto bl
	}
	aJ = ae
bm:
	f6 = m.G1
	if f6 == 0 {
		goto bn
	}
	R = cK
	ai = cL
bo:
	f8 = m.G1
	if f8 == 0 {
		goto bp
	}
	br = ag
	aj = ah
	ak = R
bq:
	ga = m.G1
	if ga == 0 {
		goto br
	}
	bt = br
bs:
	gb = m.G1
	cP = 0
	if base.B2i32(gb == cP)|base.B2i32(aJ == cP) != 0 {
		goto bt
	}
bu:
	gd = m.G1
	if gd == 0 {
		goto bv
	}
	cQ = bt
bw:
	ge = m.G1
	if ge == 0 {
		goto bx
	}
	al = cQ
	am = aj
	an = ak
f:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(aJ == 1) != 0 {
		goto by
	}
bz:
	gj = m.G1
	if gj == 0 {
		goto bA
	}
	cT = al
	cU = am
	cV = an
bB:
	gk = m.G1
	if gk == 0 {
		goto bC
	}
	bu = cT
bD:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(aJ == 2) != 0 {
		goto bE
	}
bF:
	gq = m.G1
	if gq == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gA = m.G1
	if gA == 1 {
		h = ad
		i = Q
		j = u
		n = E
		k = e
		l = 3
		goto a
	}
	o = cW
	goto X
bj:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 20
	fT = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(af)))
	fV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(af)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(af)+16))
	x = fU
	ag = fV
	ah = fY
	cK = fW
	cL = fX
	goto bk
g:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = by
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = x
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = bw
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 20
	cW = 0
	goto t
bl:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	aJ = f5
	goto bm
bn:
	f7 = m.G0
	cM = f7 - 16
	m.G0 = cM
	R = base.B2i32(x == 0)
	ai = cM
	goto bo
bp:
	if R != 0 {
		al = ag
		am = ah
		an = R
		goto f
	}
	if x&3 != 0 {
		al = ag
		am = ah
		an = R
		goto f
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if f9&31 != 12 {
		al = ag
		am = ah
		an = R
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(x+16)))
	cO = cN & -2
	br = cO
	aj = cN
	ak = cO
	goto bq
br:
	aK = br
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == 19477072 {
		cQ = aK
		goto bw
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aK+52)))
	if bs != 0 {
		aK = bs
		goto bH
	}
	bt = bs
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn4999(m, ak, 19477072)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		bv = bt
		bw = aj
		bx = ak
		by = 0
		goto g
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	cR = x + 20
	if aj&1 == 0 {
		goto bI
	}
	aL = cR
bJ:
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(aL+28))))
	if gg&14336 == 6144 {
		cT = aL
		cU = aj
		cV = ak
		goto bB
	}
	m.G0 = ai + 16
	cW = aL
	goto t
bI:
	gf = *(*int32)(unsafe.Add(a, uint32(cR)))
	aL = gf
	goto bJ
by:
	m.StepsLeft = b - 1
	Fn5000(m, x, 16877973)
	a = m.M
	b = m.StepsLeft
	cS = 1
	gi = m.G1
	if gi == cS {
		bv = al
		bw = am
		bx = an
		by = cS
		goto g
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	gl = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	gm = Fn7494(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai))) = gm
	bu = gl
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn4959(m, bu, 16996858, ai)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		bv = bu
		bw = cU
		bx = cV
		by = 2
		goto g
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ef = *(*int64)(unsafe.Add(a, uint32(o)))
	aM = base.B2i32(ef&1 == 0)
	bg = ef
	goto Z
aa:
	if aM != 0 {
		c9 = aM
		co = bg
		goto ae
	}
	bh = bg >> 1
	cX = base.B2i32(2147483647 < uint64(bh+1073741824))
	if cX != 0 {
		bz = cX
		az = bh
		goto ab
	}
	cY = 1
	I = base.I32_wrap_i64(bh)<<(uint(cY)%32) | cY
	t = bh
	goto p
ac:
	cZ = 0
	gE = m.G1
	if gE == 2 {
		goto bK
	}
	L = az
	c0 = cZ
	eg = 0
bL:
	gK = m.G1
	if gK == 2 {
		goto bM
	}
	c1 = cZ
bN:
	gR = m.G1
	if gR == 0 {
		goto bO
	}
	aN = c0
	F = eg
bP:
	gT = m.G1
	c3 = 0
	if base.B2i32(gT == c3)|base.B2i32(c1 == c3) != 0 {
		goto bQ
	}
	y = aN
bR:
	gW = m.G1
	if gW == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g8 = m.G1
	if g8 == 1 {
		h = bz
		i = Q
		j = o
		n = az
		k = e
		l = 4
		goto a
	}
	bD = bC
	goto ad
bK:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 20
	gI = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(gI)))
	kY = *(*int64)(unsafe.Add(a, uint32(bA)))
	kZ = *(*int64)(unsafe.Add(a, uint32(bA)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	L = kY
	c0 = gJ
	eg = kZ
	goto bL
bT:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = 0
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = L
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(bB)+12)) = F
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 20
	bC = 0
	goto h
bM:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	c1 = gQ
	goto bN
bO:
	if !(uint64(L+1073741824) <= 2147483647) {
		eh = L >> 63
		gS = *(*int32)(unsafe.Add(a, _consts[62]))
		aN = gS
		F = eh ^ L - eh
		goto bP
	}
	c2 = 1
	bC = base.I32_wrap_i64(L)<<(uint(c2)%32) | c2
	goto h
bQ:
	c4 = 1
	m.StepsLeft = b - 1
	gU = Fn4097(m, aN, 2, c4)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == c4 {
		goto bT
	}
	y = gU
	goto bR
bS:
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c5&16384 != 0 {
		goto bU
	}
	gX = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int64)(unsafe.Add(a, uint32(gX))) = F
	if 4294967296 <= uint64(F) {
		goto bV
	}
	c8 = base.B2i32(base.I32_wrap_i64(F) != 0)
bW:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = c8
bX:
	if L < 0 {
		goto bY
	}
bZ:
	bC = y
	goto h
bU:
	*(*int64)(unsafe.Add(a, uint32(y+12))) = F
	if base.I32_wrap_i64(F) != 0 {
		goto b0
	}
	c6 = 0
b1:
	if 4294967296 <= uint64(F) {
		goto b2
	}
	c7 = c6
b3:
	*(*int32)(unsafe.Add(a, uint32(y))) = c5&-16744449 | c7
	goto bX
b0:
	c6 = 32768
	goto b1
b2:
	c7 = 65536
	goto b3
bV:
	c8 = 2
	goto bW
bY:
	gY = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = gY & -8193
	goto bZ
af:
	da = c9
	goto ag
ah:
	aO = Q
	goto ai
aj:
	if aO != 0 {
		dd = aO
		goto u
	}
	bE = I >> 1
	bF = 1000000000
	bG = base.I32_div_s(bE, bF)
	db = base.B2i32(bG*bF != bE)
	if bG*bF != bE {
		dd = db
		goto u
	}
	dc = 1
	dn = db
	q = bG<<(uint(dc)%32) | dc
	goto an
u:
	bH = dd
	goto ak
al:
	bI = 0
	he = m.G1
	if he == 2 {
		goto b4
	}
	p = I
	C = 2000000001
	de = bI
	df = bI
b5:
	hn = m.G1
	if hn == 2 {
		goto b6
	}
	ap = bI
b7:
	hu = m.G1
	if hu == 0 {
		goto b8
	}
	aQ = de
	aR = df
b9:
	hw = m.G1
	if hw == 0 {
		goto ca
	}
	bK = aQ
cb:
	hx = m.G1
	dj = 0
	if base.B2i32(hx == dj)|base.B2i32(ap == dj) != 0 {
		goto cc
	}
	bL = C
cd:
	hA = m.G1
	if hA == 0 {
		bP = bL
		goto v
	}
	r = bL
	aS = bK
i:
	hB = m.G1
	if hB != 0 {
		goto ce
	}
	aq = base.B2i32(r == 0)
cf:
	hC = m.G1
	if hC == 0 {
		goto cg
	}
	aT = r
ch:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(ap == 1) != 0 {
		goto ci
	}
	bN = aT
cj:
	hH = m.G1
	if hH == 0 {
		bP = bN
		goto v
	}
	J = bN
j:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(ap == 2) != 0 {
		goto ck
	}
	bO = p
cl:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(ap == 3) != 0 {
		goto cm
	}
	dk = J
cn:
	bP = dk
v:
	hO = m.G1
	if hO == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hY = m.G1
	if hY == 1 {
		h = I
		i = bH
		j = o
		n = t
		k = e
		l = 5
		goto a
	}
	dm = dl
	goto am
b4:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 16
	hi = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(aP)))
	hk = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	p = hj
	C = hm
	de = hk
	df = hl
	goto b5
d:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = aX
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aU
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = aR
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 16
	dl = 0
	goto w
b6:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	ap = ht
	goto b7
b8:
	hv = m.G0
	bJ = hv - 16
	m.G0 = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = C
	aQ = base.B2i32(p == 0)
	aR = bJ
	goto b9
ca:
	if aQ != 0 {
		r = C
		aS = aQ
		goto i
	}
	dg = p & 3
	if dg != 0 {
		r = C
		aS = dg
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(p)))
	di = base.B2i32(dh&31 != 14)
	if dh&31 != 14 {
		r = C
		aS = di
		goto i
	}
	bK = di
	goto cb
cc:
	m.StepsLeft = b - 1
	hy = Fn4407(m, p, C)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		aU = p
		aV = C
		aW = bK
		aX = 0
		goto d
	}
	bL = hy
	goto cd
ce:
	aq = aS
	goto cf
cg:
	if aq != 0 {
		J = r
		goto j
	}
	if r&3 != 0 {
		J = r
		goto j
	}
	hD = *(*int32)(unsafe.Add(a, uint32(r)))
	if hD&31 != 4 {
		J = r
		goto j
	}
	aT = aR + 12
	goto ch
ci:
	bM = 1
	m.StepsLeft = b - 1
	hF = Fn10856(m, p, 3729, bM, aT)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == bM {
		aU = p
		aV = aT
		aW = aq
		aX = bM
		goto d
	}
	bN = hF
	goto cj
ck:
	m.StepsLeft = b - 1
	hJ = Fn7535(m, p, 15, 16852538, 16832093)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		aU = p
		aV = J
		aW = aq
		aX = 2
		goto d
	}
	bO = hJ
	goto cl
cm:
	m.StepsLeft = b - 1
	hM = Fn8542(m, bO, J)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		aU = bO
		aV = J
		aW = aq
		aX = 3
		goto d
	}
	dk = hM
	goto cn
co:
	m.G0 = aR + 16
	dl = bP
	goto w
ao:
	bQ = dn
	goto ap
aq:
	if bQ != 0 {
		d = q
		goto k
	}
	if q&3 != 0 {
		d = q
		goto k
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if h1&31 != 15 {
		d = q
		goto k
	}
	do = *(*int32)(unsafe.Add(a, uint32(q+16)))
	h2 = base.B2i32(do != 3)
	if do != 3 {
		s = q
		z = h2
		B = t
		goto b
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	d = h3
k:
	dp = 0
	dq = base.B2i32(d&1 == dp)
	if dq == dp {
		goto cp
	}
	h4 = base.B2i32(d == 0)
	if d == 0 {
		s = d
		z = h4
		B = t
		goto b
	}
	dr = d & 2
	if dr != 0 {
		s = d
		z = dr
		B = t
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	dt = base.B2i32(ds&31 != 10)
	if ds&31 != 10 {
		s = d
		z = dt
		B = t
		goto b
	}
	f = d
	bR = dt
	goto ar
cp:
	as = d
	K = dq
	G = base.I64_extend_i32_s(d)
	goto c
as:
	bS = 0
	h6 = m.G1
	if h6 == 2 {
		goto cq
	}
	aZ = f
	S = bS
	du = bS
cr:
	ie = m.G1
	if ie == 2 {
		goto cs
	}
	dv = bS
ct:
	im = m.G1
	if im == 0 {
		goto cu
	}
	T = du
cv:
	io = m.G1
	dx = 0
	if base.B2i32(io == dx)|base.B2i32(dv == dx) != 0 {
		goto cw
	}
	D = aZ
cx:
	ir = m.G1
	if ir == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	iF = m.G1
	if iF == 1 {
		h = f
		i = bR
		j = o
		n = t
		k = e
		l = 6
		goto a
	}
	a1 = dE
	goto at
cq:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 12
	ia = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(bT)))
	ic = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	id = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	aZ = ib
	S = id
	du = ic
	goto cr
cz:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = 0
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = T
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 12
	dE = 0
	goto x
cs:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	dv = il
	goto ct
cu:
	in = m.G0
	dw = in - 16
	m.G0 = dw
	T = dw
	goto cv
cw:
	m.StepsLeft = b - 1
	ip = Fn7542(m, aZ)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		goto cz
	}
	D = ip
	goto cx
cy:
	if D&1 != 0 {
		goto cA
	}
	dz = *(*int32)(unsafe.Add(a, uint32(D)))
	if dz&16384 == 0 {
		goto cB
	}
	bU = D + 12
	dA = int32(uint32(dz)>>15) & 511
cC:
	a0 = bU
	bV = dA<<2 + bU
cD:
	ar = bV
	bW = a0 - bV
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ar) <= uint32(a0) {
		goto cF
	}
	dB = 4
	dC = ar - dB
	iu = *(*int32)(unsafe.Add(a, uint32(dC)))
	if iu == 0 {
		ar = dC
		bW = bW + dB
		goto cE
	}
cF:
	if ar == a0 {
		goto cG
	}
	iv = *(*int32)(unsafe.Add(a, uint32(ar-4)))
	dD = base.I32_clz(iv)
	if S != 0 {
		goto cH
	}
cI:
	bY = 0 - (bW + int32(uint32(dD)>>3))
y:
	m.G0 = T + 16
	dE = bY
	goto x
cA:
	dy = D >> 31
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = D>>1 ^ dy - dy
	a0 = T + 12
	bV = T + 16
	goto cD
cB:
	is = *(*int32)(unsafe.Add(a, uint32(D+16)))
	it = *(*int32)(unsafe.Add(a, uint32(D+12)))
	bU = is
	dA = it
	goto cC
cG:
	bX = 0
	if S == bX {
		bY = bX
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	bY = bX
	goto y
cH:
	*(*int32)(unsafe.Add(a, uint32(S))) = dD & 7
	goto cI
au:
	iH = base.B2i32(8 < uint32(a1))
	if 8 < uint32(a1) {
		s = f
		z = iH
		B = t
		goto b
	}
	a2 = P + 8
	aA = 1
	goto av
aw:
	dF = 1
	m.StepsLeft = b - 1
	iJ = Fn4122(m, f, a2, dF, 8, 0, 64)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == dF {
		h = f
		i = a2
		j = o
		n = aA
		k = e
		l = 7
		goto a
	}
	U = iJ
	goto ax
ay:
	switch U + 1 {
	case 0:
		goto cJ
	case 1:
		as = f
		K = U
		G = aA
		goto c
	default:
	}
	iM = base.B2i32(U != 1)
	if U != 1 {
		s = f
		z = iM
		B = aA
		goto b
	}
	bj = *(*int64)(unsafe.Add(a, uint32(P)+8))
	dH = base.B2i32(4611686018427387903 < uint64(bj))
	if 4611686018427387903 < uint64(bj) {
		s = f
		z = dH
		B = bj
		goto b
	}
	ej = 1
	as = f
	K = dH
	G = bj<<(uint(ej)%64) | ej
	goto c
cJ:
	bi = *(*int64)(unsafe.Add(a, uint32(P)+8))
	dG = base.B2i32(4611686018427387904 < uint64(bi))
	if 4611686018427387904 < uint64(bi) {
		s = f
		z = dG
		B = bi
		goto b
	}
	ei = 1
	as = f
	K = dG
	G = ei - bi<<(uint(ei)%64)
	goto c
az:
	ek = B
	goto aA
aB:
	a3 = as
	goto aC
aD:
	if a3 != 0 {
		dU = a3
		cp = G
		goto aH
	}
	bk = G >> 1
	dI = base.B2i32(2147483647 < uint64(bk+1073741824))
	if dI != 0 {
		b0 = dI
		aB = bk
		goto aE
	}
	dJ = 1
	at = base.I32_wrap_i64(bk)<<(uint(dJ)%32) | dJ
	aC = bk
	goto q
aF:
	dK = 0
	iR = m.G1
	if iR == 2 {
		goto cK
	}
	N = aB
	dL = dK
	el = 0
cL:
	iX = m.G1
	if iX == 2 {
		goto cM
	}
	dM = dK
cN:
	i4 = m.G1
	if i4 == 0 {
		goto cO
	}
	a4 = dL
	H = el
cP:
	i6 = m.G1
	dO = 0
	if base.B2i32(i6 == dO)|base.B2i32(dM == dO) != 0 {
		goto cQ
	}
	A = a4
cR:
	i9 = m.G1
	if i9 == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	jl = m.G1
	if jl == 1 {
		h = b0
		i = K
		j = o
		n = aB
		k = e
		l = 8
		goto a
	}
	b4 = b3
	goto aG
cK:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 20
	iV = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(iV)))
	k0 = *(*int64)(unsafe.Add(a, uint32(b1)))
	k1 = *(*int64)(unsafe.Add(a, uint32(b1)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	N = k0
	dL = iW
	el = k1
	goto cL
cT:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = 0
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int64)(unsafe.Add(a, uint32(b2))) = N
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(b2)+12)) = H
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 20
	b3 = 0
	goto l
cM:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	dM = i3
	goto cN
cO:
	if !(uint64(N+1073741824) <= 2147483647) {
		em = N >> 63
		i5 = *(*int32)(unsafe.Add(a, _consts[62]))
		a4 = i5
		H = em ^ N - em
		goto cP
	}
	dN = 1
	b3 = base.I32_wrap_i64(N)<<(uint(dN)%32) | dN
	goto l
cQ:
	dP = 1
	m.StepsLeft = b - 1
	i7 = Fn4097(m, a4, 2, dP)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == dP {
		goto cT
	}
	A = i7
	goto cR
cS:
	dQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if dQ&16384 != 0 {
		goto cU
	}
	ja = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int64)(unsafe.Add(a, uint32(ja))) = H
	if 4294967296 <= uint64(H) {
		goto cV
	}
	dT = base.B2i32(base.I32_wrap_i64(H) != 0)
cW:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = dT
cX:
	if N < 0 {
		goto cY
	}
cZ:
	b3 = A
	goto l
cU:
	*(*int64)(unsafe.Add(a, uint32(A+12))) = H
	if base.I32_wrap_i64(H) != 0 {
		goto c0
	}
	dR = 0
c1:
	if 4294967296 <= uint64(H) {
		goto c2
	}
	dS = dR
c3:
	*(*int32)(unsafe.Add(a, uint32(A))) = dQ&-16744449 | dS
	goto cX
c0:
	dR = 32768
	goto c1
c2:
	dS = 65536
	goto c3
cV:
	dT = 2
	goto cW
cY:
	jb = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = jb & -8193
	goto cZ
aI:
	dV = dU
	goto aJ
aK:
	a5 = 0
	jp = m.G1
	if jp == 2 {
		goto c4
	}
	g = at
	V = e
	dW = a5
	a7 = a5
c5:
	jy = m.G1
	if jy == 2 {
		goto c6
	}
	a8 = a5
c7:
	jF = m.G1
	if jF == 0 {
		goto c8
	}
	b5 = a5
	au = dW
c9:
	jH = m.G1
	if jH == 0 {
		goto da
	}
	d0 = b5
	W = a7
db:
	jI = m.G1
	if jI == 0 {
		goto dc
	}
dd:
	jK = m.G1
	d1 = 0
	if base.B2i32(jK == d1)|base.B2i32(a8 == d1) != 0 {
		goto de
	}
	b8 = W
df:
	jN = m.G1
	if jN == 0 {
		ba = g
		ay = b8
		goto m
	}
	ax = b8
n:
	jO = m.G1
	if jO == 0 {
		goto dg
	}
dh:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(a8 == 1) != 0 {
		goto di
	}
	d2 = ax
dj:
	ba = g
	ay = d2
m:
	jS = m.G1
	if jS == 0 {
		goto dk
	}
	d3 = ba
	d4 = ay
dl:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(a8 == 2) != 0 {
		goto dm
	}
dn:
	jV = m.G1
	if jV == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	j5 = m.G1
	if j5 == 1 {
		h = at
		i = K
		j = o
		n = aC
		k = e
		l = 9
		goto a
	}
	bc = d5
	goto aL
c4:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 16
	jt = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = *(*int32)(unsafe.Add(a, uint32(a6)))
	jv = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	g = ju
	V = jv
	dW = jx
	a7 = jw
	goto c5
o:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = cc
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 4
	j1 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ca
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = au
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 16
	d5 = 0
	goto z
c6:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 4
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	a8 = jE
	goto c7
c8:
	jG = m.G0
	dX = jG - 16
	m.G0 = dX
	b5 = base.B2i32(V&1 == 0)
	au = dX
	goto c9
da:
	if b5 != 0 {
		dZ = a7
		goto A
	}
	av = V >> 1
	if av == 0 {
		d3 = g
		d4 = a7
		goto dl
	}
	b6 = 1
	if g&b6 == 0 {
		dZ = b6
		goto A
	}
	b7 = g >> 1
	if base.B2i32(b7 == -1073741824)&base.B2i32(av == -1) != 0 {
		ba = b7
		ay = b6
		goto m
	}
	aw = base.I32_rem_s(b7, av)
	if 0 < av {
		goto dp
	}
	if aw <= 0 {
		a9 = aw
		goto B
	}
dq:
	a9 = aw + av
B:
	dY = 1
	ba = a9
	ay = a9<<(uint(dY)%32) | dY
	goto m
A:
	d0 = base.B2i32(g == 0)
	W = dZ
	goto db
dp:
	if aw < 0 {
		goto dq
	}
	a9 = aw
	goto B
dc:
	if d0 != 0 {
		ax = W
		goto n
	}
	if g&3 != 0 {
		ax = W
		goto n
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if jJ&31 != 10 {
		ax = W
		goto n
	}
	goto dd
de:
	m.StepsLeft = b - 1
	jL = Fn4184(m, g, V)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		ca = g
		cb = W
		cc = 0
		goto o
	}
	b8 = jL
	goto df
dg:
	*(*int32)(unsafe.Add(a, uint32(au))) = V
	goto dh
di:
	b9 = 1
	m.StepsLeft = b - 1
	jQ = Fn10737(m, g, 37, b9, au)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == b9 {
		ca = g
		cb = ax
		cc = b9
		goto o
	}
	d2 = jQ
	goto dj
dk:
	m.G0 = au + 16
	d5 = ay
	goto z
dm:
	m.StepsLeft = b - 1
	Fn7294(m)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		ca = d3
		cb = d4
		cc = 2
		goto o
	}
	goto dn
do:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	j7 = *(*int32)(unsafe.Add(a, _consts[63]))
	bd = j7
	goto aN
aO:
	m.StepsLeft = b - 1
	j9 = Fn10310(m, bd, o, bc, -1)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		h = bc
		i = bd
		j = o
		n = aC
		k = e
		l = 10
		goto a
	}
	cd = j9
	goto aP
aQ:
	m.G0 = P + 16
	m.StepsLeft = b
	return cd
aS:
	d6 = 0
	kd = m.G1
	if kd == 2 {
		goto dr
	}
	bf = be
	ci = d6
	cj = 1
ds:
	kl = m.G1
	if kl == 2 {
		goto dt
	}
	ck = d6
du:
	ks = m.G1
	d7 = 0
	if base.B2i32(ks == d7)|base.B2i32(ck == d7) != 0 {
		goto dv
	}
	cl = bf
dw:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(ck == 1) != 0 {
		goto dx
	}
dy:
	kx = m.G1
	if kx == 0 {
		goto dz
	}
dA:
	kH = m.G1
	if kH == 1 {
		h = be
		i = ce
		j = cf
		n = cq
		k = cg
		l = 11
		goto a
	}
	goto aT
dr:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 12
	kh = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(kh)))
	ki = *(*int32)(unsafe.Add(a, uint32(ch)))
	kj = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	bf = ki
	ci = kj
	cj = kk
	goto ds
C:
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = ea
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 4
	kD = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = d9
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = cj
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 12
	goto dA
dt:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ck = kr
	goto du
dv:
	m.StepsLeft = b - 1
	kt = Fn10703(m, bf, ci, cj)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		d9 = bf
		ea = 0
		goto C
	}
	cl = kt
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn5130(m, cl)
	a = m.M
	b = m.StepsLeft
	d8 = 1
	kw = m.G1
	if kw == d8 {
		d9 = cl
		ea = d8
		goto C
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	kK = *(*int32)(unsafe.Add(a, _consts[12]))
	cn = kK
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn4959(m, cn, 16845984, 0)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		h = cn
		i = ec
		j = ed
		n = en
		k = ee
		l = 12
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, dv, dw, dx, dy, dz, f, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, u, q, d, c, aQ, aR, aS, aT, aU, aV, aW int32
	var bM, bN, aX, dO, dP, dQ, dR, dS, dT, dU, e, dV, dW, bO, al, v int32
	var dX, dY, dZ, bP, aY, bQ, d0, d1, L, am, d2, aZ, d3, bR, a0, d4 int32
	var d5, d6, d7, d8, bS, d9, ea, H, bT, eb, ec, ed, ee, ef, eg, eh int32
	var a1, ei, bU, an, bV, ej, ao, ek, bW, el, em, a2, en, N, bX, eo int32
	var ep, a3, eq, er, bY, es, bZ, et, b0, b1, b2, eu, ev, ew, ex, ey int32
	var ez, b3, eA, eB, eC, a4, eD, b4, r, t, eE, eF, eG, O, eH, P int32
	var a5, b5, ap, Q, aq, eI, eJ, b6, eK, w, b7, eL, R, eM, eN, eO int32
	var eP, b8, a6, eQ, a7, S, T, x, eR, ar, eS, U, eT, eU, eV, a8 int32
	var eW, b9, ca, eX, cb, a9, ba, as, p, eY, eZ, V, at, e0, e1, e2 int32
	var y, e3, W, e4, cc, cd, e5, e6, bb, e7, bc, e8, e9, fa, fb, fc int32
	var ce, fd, fe, au, cf, ff, fg, fh, fi, fj, fk, fl, cg, fm, ch, z int32
	var ci, fn, fo, fp, cj, fq, fr, bd, fs, ck, ft, fu, fv, fw, fx, fy int32
	var fz, cl, fA, fB, fC, cm, fD, av, fE, cn, fF, fG, fH, fI, fJ, co int32
	var fK, fL, A, cp, fM, fN, fO, fP, fQ, fR, fS, cq, fT, fU, be, fV int32
	var fW, bf, fX, cr, cs, fY, fZ, ct, cu, f0, f1, f2, f3, f4, f5, f6 int32
	var cv, f7, f8, f9, cw, ga, bg, gb, s, cx, gc, gd, X, aw, ge, gf int32
	var gg, B, gh, gi, cy, cz, cA, gj, gk, bh, gl, bi, gm, gn, gp, gq int32
	var gr, cB, gs, gt, ax, cC, gu, gv, gw, gx, gy, gz, gA, cD, gB, cE int32
	var C, cF, gC, gD, gE, cG, gF, gG, bj, gH, cH, gI, gJ, gK, gL, gM int32
	var gN, gO, cI, gP, gQ, gR, cJ, gS, ay, gT, cK, gU, gV, gW, gX, gY int32
	var cL, gZ, g0, D, cM, g1, g2, g3, g4, g5, g6, g7, cN, g8, g9, bk int32
	var ha, hb, bl, hc, cO, cP, hd, he, cQ, cR, hf, hg, hh, hi, hj, hk int32
	var hl, cS, hm, hn, ho, cT, hp, bm, hq, E, cU, hr, I, hs, ht, hu int32
	var az, hv, hw, hx, hy, hz, bn, hA, hB, hC, Y, cV, cW, hD, hE, hF int32
	var hG, hH, hI, hJ, Z, hK, hL, cX, cY, F, cZ, aa, hM, hN, hO, c0 int32
	var hP, hQ, bo, hR, aA, hS, ab, hT, hU, c1, hV, aB, hW, c2, hX, aC int32
	var hY, hZ, h0, bp, h1, bq, h2, h3, h4, aD, aE, aF, h5, h6, h7, h8 int32
	var h9, ia, br, ib, ic, id, c3, ie, c4, aG, ig, ih, c5, ii, ij, aH int32
	var ik, il, im, in, io, bs, ip, iq, ir, ac, c6, c7, is, it, iu, iv int32
	var iw, ix, iy, ad, iz, iA, c8, c9, G, da, ae, iB, iC, iD, db, iE int32
	var iF, bt, iG, aI, iH, af, iI, iJ, dc, iK, aJ, iL, dd, iM, aK, iN int32
	var iO, iP, bu, iQ, bv, iR, iS, iT, aL, aM, aN, iU, iV, iW, iX, iY int32
	var iZ, bw, i0, i1, i2, de, i3, df, bx, i4, i5, J, ag, ah, ai, aj int32
	var ak, i6, dg, i7, i8, i9, ja, jb, by, jc, jd, je, aO, bz, bA, jf int32
	var jg, jh, ji, jj, jk, jl, bB, jm, dh, jn, jo, bC, jp, di, jq, jr int32
	var dj, dk, js, jt, ju, jv, jw, jx, bD, jy, jz, jA, jB, jC, bE, dl int32
	var dm, dn, do, dp, jD, bF, jE, dq, jF, jG, jH, jI, jJ, bG, jK, jL int32
	var jM, aP, bH, bI, jN, jO, jP, jQ, jR, jS, jT, bJ, jU, dr, jV, jW int32
	var bK, jX, ds, jY, jZ, dt, du, j0, j1, j2, j3, j4, j5, bL, j6, j7 int32
	var j8, j9, ka, g, h, i, j, k, l, n, kb, kc, kd, ke, kf, kg int32
	var o, kh, ki, kj int32
	K = 0
	dv = m.G1
	if dv == 2 {
		goto w
	}
	u = l0
	q = l1
	d = l2
	c = l3
	aQ = l4
	aR = l5
	aS = l6
	aT = l7
	aU = l8
	aV = l9
	aW = K
	bM = K
	bN = K
	aX = K
x:
	dO = m.G1
	if dO == 2 {
		goto y
	}
	e = K
z:
	dV = m.G1
	if dV == 0 {
		goto A
	}
	al = bM
	v = bN
B:
	dX = m.G1
	if dX == 0 {
		goto C
	}
	L = aW
	am = al
D:
	d2 = m.G1
	if d2 == 0 {
		goto E
	}
	aZ = u
F:
	d3 = m.G1
	bR = 0
	if base.B2i32(d3 == bR)|base.B2i32(e == bR) != 0 {
		goto G
	}
	b4 = am
H:
	r = aZ
	t = b4
I:
	eE = m.G1
	if eE == 0 {
		goto J
	}
	O = L
K:
	eH = m.G1
	if eH == 0 {
		goto L
	}
	ap = q
	Q = O
	aq = t
M:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(e == 1) != 0 {
		goto N
	}
	w = r
O:
	b7 = 1
	eL = m.G1
	if eL != 0 {
		goto P
	}
	R = base.B2i32(w&b7 == 0)
Q:
	eM = m.G1
	if R|eM == 0 {
		a6 = w >> (uint(b7) % 32)
		goto R
	}
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
	b8 = aq
T:
	a6 = b8
R:
	eQ = m.G1
	if eQ == 0 {
		goto U
	}
	a7 = w
	S = R
	T = Q
	x = a6
f:
	eR = m.G1
	if eR != 0 {
		goto V
	}
	ar = base.B2i32(x == 2)
W:
	eS = m.G1
	if eS == 0 {
		goto X
	}
	U = ar
Y:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 3) != 0 {
		goto Z
	}
	a8 = x
aa:
	eW = m.G1
	if eW == 0 {
		a9 = U
		ba = S
		as = T
		p = a8
		goto g
	}
	b9 = U
	ca = a8
ab:
	eX = m.G1
	if eX == 0 {
		goto ac
	}
	cb = ca
ad:
	a9 = b9
	ba = S
	as = T
	p = cb
g:
	eY = m.G1
	if eY == 0 {
		goto ae
	}
	V = a9
	at = ba
af:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 4) != 0 {
		goto ag
	}
	y = at
ah:
	e3 = m.G1
	if e3 != 0 {
		goto ai
	}
	W = base.B2i32(y < 0)
aj:
	e4 = m.G1
	if W|e4 == 0 {
		goto ak
	}
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(e == 5) != 0 {
		goto al
	}
	av = y
am:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 6) != 0 {
		goto an
	}
	bg = av
ao:
	gb = m.G1
	if gb == 0 {
		goto ap
	}
aq:
	s = V
	cx = bg
ar:
	gc = m.G1
	if gc == 0 {
		goto as
	}
	X = cx
	aw = W
at:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(e == 7) != 0 {
		goto au
	}
	B = aw
av:
	gh = m.G1
	gi = m.G1
	if gi != 0 {
		goto aw
	}
	cy = base.B2i32(B < 0)
ax:
	if gh|cy == 0 {
		goto ay
	}
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(e == 8) != 0 {
		goto az
	}
	ay = B
aA:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(e == 9) != 0 {
		goto aB
	}
	bm = ay
aC:
	hq = m.G1
	if hq == 0 {
		goto aD
	}
aE:
	E = X
	cU = bm
aF:
	hr = m.G1
	if hr != 0 {
		goto aG
	}
	I = base.B2i32(s == 0)
aH:
	hs = m.G1
	if I|hs == 0 {
		goto aI
	}
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(e == 10) != 0 {
		goto aJ
	}
	c4 = d
aK:
	aG = c4
aL:
	ig = m.G1
	ih = m.G1
	if ih != 0 {
		goto aM
	}
	c5 = base.B2i32(E == 0)
aN:
	if ig|c5 == 0 {
		goto aO
	}
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(e == 11) != 0 {
		goto aP
	}
	df = c
aQ:
	bx = df
aR:
	i4 = m.G1
	if i4 == 0 {
		goto aS
	}
	J = s
	ag = E
	ah = aG
	ai = bx
	aj = I
	ak = p
d:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(e == 12) != 0 {
		goto aT
	}
aU:
	jC = m.G1
	if jC == 0 {
		goto aV
	}
	bE = J
	dl = ag
	dm = ah
	dn = ai
	do = aj
	dp = ak
aW:
	jD = m.G1
	if jD != 0 {
		goto aX
	}
	bF = bE + 1
aY:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(e == 13) != 0 {
		goto aZ
	}
a0:
	ka = m.G1
	if ka == 0 {
		goto a1
	}
	m.StepsLeft = b
	return
w:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 56
	dz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	dB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dI = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	dK = *(*int32)(unsafe.Add(a, uint32(f)+44))
	dL = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dM = *(*int32)(unsafe.Add(a, uint32(f)+52))
	dN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = dA
	q = dN
	d = dB
	c = dC
	aQ = dD
	aR = dE
	aS = dF
	aT = dG
	aU = dH
	aV = dI
	aW = dJ
	bM = dK
	bN = dL
	aX = dM
	goto x
a:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = n
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aT
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = aV
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = aX
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 56
	m.StepsLeft = b
	return
y:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	e = dU
	goto z
A:
	dW = m.G0
	bO = dW - 16
	m.G0 = bO
	al = base.B2i32(u <= 0)
	v = bO
	goto B
C:
	if al != 0 {
		J = u
		ag = q
		ah = d
		ai = c
		aj = aW
		ak = al
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(u<<2+q-4)))
	dZ = m.G0
	bP = 16
	aY = dZ - bP
	m.G0 = aY
	m.StepsLeft = b - 1
	bQ = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bQ
	d0 = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	m.StepsLeft = b - 1
	d1 = Fn10683(m, d0)
	a = m.M
	b = m.StepsLeft
	m.G0 = aY + bP
	L = d1
	am = dY
	goto D
E:
	if L == 0 {
		r = u
		t = 2
		goto I
	}
	aZ = u - 1
	goto F
G:
	a0 = 0
	d4 = m.G1
	if d4 == 2 {
		goto a2
	}
	H = am
	bT = a0
a3:
	eb = m.G1
	if eb == 2 {
		goto a4
	}
	a1 = a0
a5:
	ei = m.G1
	if ei == 0 {
		goto a6
	}
	an = bT
	bV = a0
a7:
	ej = m.G1
	if ej == 0 {
		goto a8
	}
	ao = an
a9:
	ek = m.G1
	bW = 0
	if base.B2i32(ek == bW)|base.B2i32(a1 == bW) != 0 {
		goto ba
	}
	a2 = H
bb:
	en = m.G1
	if en == 0 {
		goto bc
	}
	N = a2
	bX = ao
bd:
	eo = m.G1
	if eo == 0 {
		goto be
	}
	a3 = bX
bf:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(a1 == 1) != 0 {
		goto bg
	}
	bZ = N
bh:
	et = m.G1
	if et == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eD = m.G1
	if eD == 1 {
		g = aZ
		h = q
		i = d
		j = c
		k = L
		l = am
		n = 0
		goto a
	}
	b4 = a4
	goto H
a2:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 8
	d8 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bS)))
	ea = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	H = d9
	bT = ea
	goto a3
h:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = b2
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b0
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = b1
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 8
	a4 = 0
	goto e
a4:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	a1 = eh
	goto a5
a6:
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	an = bU
	bV = bU & 32768
	goto a7
a8:
	if bV != 0 {
		N = H
		bX = an
		goto bd
	}
	ao = int32(uint32(an)>>16) & 15
	goto a9
ba:
	m.StepsLeft = b - 1
	el = Fn5876(m, H, ao)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		b0 = H
		b1 = ao
		b2 = 0
		goto h
	}
	a2 = el
	goto bb
bc:
	a4 = a2
	goto e
be:
	ep = *(*int32)(unsafe.Add(a, uint32(N+28)))
	a3 = ep
	goto bf
bg:
	m.StepsLeft = b - 1
	er = Fn5876(m, N, a3)
	a = m.M
	b = m.StepsLeft
	bY = 1
	es = m.G1
	if es == bY {
		b0 = N
		b1 = a3
		b2 = bY
		goto h
	}
	bZ = er
	goto bh
bi:
	a4 = bZ
	goto e
J:
	if uint32(r) < 2 {
		J = r
		ag = q
		ah = d
		ai = c
		aj = L
		ak = t
		goto d
	}
	eF = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eG
	O = base.B2i32(r == 2)
	goto K
L:
	if O != 0 {
		a7 = r
		S = q
		T = O
		x = t
		goto f
	}
	if r != 3 {
		J = r
		ag = q
		ah = d
		ai = c
		aj = O
		ak = t
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(q+8)))
	a5 = base.B2i32(P == 2)
	if P == 2 {
		a7 = r
		S = P
		T = a5
		x = t
		goto f
	}
	b5 = base.B2i32(t != 2)
	if t != 2 {
		bE = r
		dl = P
		dm = d
		dn = c
		do = a5
		dp = b5
		goto aW
	}
	ap = P
	Q = a5
	aq = b5
	goto M
N:
	m.StepsLeft = b - 1
	eJ = Fn7542(m, ap)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	eK = m.G1
	if eK == b6 {
		g = r
		h = ap
		i = d
		j = c
		k = Q
		l = aq
		n = b6
		goto a
	}
	w = eJ
	goto O
P:
	R = ap
	goto Q
S:
	m.StepsLeft = b - 1
	eO = Fn7322(m, w)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		g = w
		h = R
		i = d
		j = c
		k = Q
		l = aq
		n = 2
		goto a
	}
	b8 = eO
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 2
	a9 = w
	ba = R
	as = Q
	p = a6
	goto g
V:
	ar = a7
	goto W
X:
	if ar != 0 {
		b9 = ar
		ca = x
		goto ab
	}
	U = v + 12
	goto Y
Z:
	m.StepsLeft = b - 1
	eU = Fn10381(m, x, U, 0)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		g = U
		h = S
		i = d
		j = c
		k = T
		l = x
		n = 3
		goto a
	}
	a8 = eU
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 2
	cb = 0
	goto ad
ae:
	eZ = *(*int32)(unsafe.Add(a, uint32(d)))
	V = 0
	at = eZ
	goto af
ag:
	m.StepsLeft = b - 1
	e1 = Fn4482(m, at)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		g = V
		h = at
		i = d
		j = c
		k = as
		l = p
		n = 4
		goto a
	}
	y = e1
	goto ah
ai:
	W = as
	goto aj
ak:
	cc = 0
	if y < cc {
		bb = cc
		goto i
	}
	cd = y & 16777215
	e5 = *(*int32)(unsafe.Add(a, _consts[7]))
	if e5 <= cd {
		bb = 0
		goto i
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(cd<<4)+uint32(_consts[8])))
	bb = e6
i:
	s = bb
	cx = y
	goto ar
al:
	bc = 0
	e8 = m.G1
	if e8 == 2 {
		goto bj
	}
	au = d
	cf = bc
bk:
	ff = m.G1
	if ff == 2 {
		goto bl
	}
	cg = bc
bm:
	fm = m.G1
	if fm == 0 {
		goto bn
	}
	z = cf
	ci = bc
bo:
	fn = m.G1
	if fn == 0 {
		goto bp
	}
bq:
	fp = m.G1
	cj = 0
	if base.B2i32(fp == cj)|base.B2i32(cg == cj) != 0 {
		goto br
	}
	bd = z
bs:
	fs = m.G1
	if fs == 0 {
		goto bt
	}
bu:
	ck = bd
bv:
	ft = m.G1
	if ft == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fD = m.G1
	if fD == 1 {
		g = V
		h = y
		i = d
		j = c
		k = W
		l = p
		n = 5
		goto a
	}
	av = cm
	goto am
bj:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 8
	fc = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(ce)))
	fe = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	au = fd
	cf = fe
	goto bk
bx:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = au
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = z
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	cm = 0
	goto j
bl:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	cg = fl
	goto bm
bn:
	ch = *(*int32)(unsafe.Add(a, uint32(au)))
	z = ch
	ci = base.B2i32(ch == 0)
	goto bo
bp:
	if ci != 0 {
		goto k
	}
	if z&3 != 0 {
		goto k
	}
	fo = *(*int32)(unsafe.Add(a, uint32(z)))
	if fo&31 == 5 {
		ck = z
		goto bv
	}
k:
	goto bq
br:
	m.StepsLeft = b - 1
	fq = Fn7537(m, z, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto bx
	}
	bd = fq
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(au))) = bd
	goto bu
bw:
	cm = ck
	goto j
an:
	cn = 0
	fF = m.G1
	if fF == 2 {
		goto by
	}
	A = av
	cp = cn
bz:
	fM = m.G1
	if fM == 2 {
		goto bA
	}
	cq = cn
bB:
	fT = m.G1
	if fT == 0 {
		goto bC
	}
	be = cp
bD:
	fV = m.G1
	if fV == 0 {
		goto bE
	}
	bf = be
bF:
	fX = m.G1
	cr = 0
	if base.B2i32(fX == cr)|base.B2i32(cq == cr) != 0 {
		goto bG
	}
	ct = A
bH:
	cu = ct
bI:
	f0 = m.G1
	if f0 == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ga = m.G1
	if ga == 1 {
		g = V
		h = av
		i = d
		j = c
		k = W
		l = p
		n = 6
		goto a
	}
	bg = cw
	goto ao
by:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 8
	fJ = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(co)))
	fL = *(*int32)(unsafe.Add(a, uint32(co)+4))
	A = fK
	cp = fL
	goto bz
bK:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = 0
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = A
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = bf
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 8
	cw = 0
	goto l
bA:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	cq = fS
	goto bB
bC:
	fU = *(*int32)(unsafe.Add(a, uint32(A)))
	be = base.B2i32(fU&18432 == 2048)
	goto bD
bE:
	if be != 0 {
		cu = A
		goto bI
	}
	m.StepsLeft = b - 1
	fW = Fn7494(m, A)
	a = m.M
	b = m.StepsLeft
	bf = fW
	goto bF
bG:
	cs = 1
	m.StepsLeft = b - 1
	fY = Fn9395(m, bf, A, cs)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == cs {
		goto bK
	}
	ct = fY
	goto bH
bJ:
	cw = cu
	goto l
ap:
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	goto aq
as:
	gd = *(*int32)(unsafe.Add(a, uint32(c)))
	X = 0
	aw = gd
	goto at
au:
	m.StepsLeft = b - 1
	gf = Fn4482(m, aw)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		g = s
		h = X
		i = d
		j = c
		k = aw
		l = p
		n = 7
		goto a
	}
	B = gf
	goto av
aw:
	cy = aX
	goto ax
ay:
	cz = 0
	if B < cz {
		bh = cz
		goto m
	}
	cA = B & 16777215
	gj = *(*int32)(unsafe.Add(a, _consts[7]))
	if gj <= cA {
		bh = 0
		goto m
	}
	gk = *(*int32)(unsafe.Add(a, uint32(cA<<4)+uint32(_consts[8])))
	bh = gk
m:
	E = bh
	cU = B
	goto aF
az:
	bi = 0
	gm = m.G1
	if gm == 2 {
		goto bL
	}
	ax = c
	cC = bi
bM:
	gu = m.G1
	if gu == 2 {
		goto bN
	}
	cD = bi
bO:
	gB = m.G1
	if gB == 0 {
		goto bP
	}
	C = cC
	cF = bi
bQ:
	gC = m.G1
	if gC == 0 {
		goto bR
	}
bS:
	gE = m.G1
	cG = 0
	if base.B2i32(gE == cG)|base.B2i32(cD == cG) != 0 {
		goto bT
	}
	bj = C
bU:
	gH = m.G1
	if gH == 0 {
		goto bV
	}
bW:
	cH = bj
bX:
	gI = m.G1
	if gI == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gS = m.G1
	if gS == 1 {
		g = s
		h = X
		i = d
		j = c
		k = B
		l = p
		n = 8
		goto a
	}
	ay = cJ
	goto aA
bL:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 8
	gr = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = *(*int32)(unsafe.Add(a, uint32(cB)))
	gt = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	ax = gs
	cC = gt
	goto bM
bZ:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = 0
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = ax
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = C
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 8
	cJ = 0
	goto n
bN:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	cD = gA
	goto bO
bP:
	cE = *(*int32)(unsafe.Add(a, uint32(ax)))
	C = cE
	cF = base.B2i32(cE == 0)
	goto bQ
bR:
	if cF != 0 {
		goto o
	}
	if C&3 != 0 {
		goto o
	}
	gD = *(*int32)(unsafe.Add(a, uint32(C)))
	if gD&31 == 5 {
		cH = C
		goto bX
	}
o:
	goto bS
bT:
	m.StepsLeft = b - 1
	gF = Fn7537(m, C, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto bZ
	}
	bj = gF
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bj
	goto bW
bY:
	cJ = cH
	goto n
aB:
	cK = 0
	gU = m.G1
	if gU == 2 {
		goto b0
	}
	D = ay
	cM = cK
b1:
	g1 = m.G1
	if g1 == 2 {
		goto b2
	}
	cN = cK
b3:
	g8 = m.G1
	if g8 == 0 {
		goto b4
	}
	bk = cM
b5:
	ha = m.G1
	if ha == 0 {
		goto b6
	}
	bl = bk
b7:
	hc = m.G1
	cO = 0
	if base.B2i32(hc == cO)|base.B2i32(cN == cO) != 0 {
		goto b8
	}
	cQ = D
b9:
	cR = cQ
ca:
	hf = m.G1
	if hf == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hp = m.G1
	if hp == 1 {
		g = s
		h = X
		i = d
		j = c
		k = ay
		l = p
		n = 9
		goto a
	}
	bm = cT
	goto aC
b0:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 8
	gY = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(cL)))
	g0 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	D = gZ
	cM = g0
	goto b1
cc:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = 0
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = D
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = bl
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 8
	cT = 0
	goto p
b2:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	cN = g7
	goto b3
b4:
	g9 = *(*int32)(unsafe.Add(a, uint32(D)))
	bk = base.B2i32(g9&18432 == 2048)
	goto b5
b6:
	if bk != 0 {
		cR = D
		goto ca
	}
	m.StepsLeft = b - 1
	hb = Fn7494(m, D)
	a = m.M
	b = m.StepsLeft
	bl = hb
	goto b7
b8:
	cP = 1
	m.StepsLeft = b - 1
	hd = Fn9395(m, bl, D, cP)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == cP {
		goto cc
	}
	cQ = hd
	goto b9
cb:
	cT = cR
	goto p
aD:
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	goto aE
aG:
	I = cU
	goto aH
aI:
	ht = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aG = ht
	goto aL
aJ:
	az = 0
	hv = m.G1
	if hv == 2 {
		goto cd
	}
	Y = d
	cV = az
	cW = az
ce:
	hD = m.G1
	if hD == 2 {
		goto cf
	}
	Z = az
cg:
	hK = m.G1
	if hK == 0 {
		goto ch
	}
	F = cV
	cZ = az
	aa = cW
ci:
	hM = m.G1
	if hM == 0 {
		goto cj
	}
ck:
	hO = m.G1
	c0 = 0
	if base.B2i32(hO == c0)|base.B2i32(Z == c0) != 0 {
		goto cl
	}
	bo = F
cm:
	hR = m.G1
	if hR == 0 {
		goto cn
	}
co:
	aA = bo
cp:
	hS = m.G1
	if hS != 0 {
		goto cq
	}
	ab = aa + 12
cr:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(Z == 1) != 0 {
		goto cs
	}
	aB = aA
ct:
	hW = m.G1
	if hW == 0 {
		goto cu
	}
	aC = aB
cv:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(Z == 2) != 0 {
		goto cw
	}
cx:
	h0 = m.G1
	if h0 == 0 {
		goto cy
	}
	bp = aC
cz:
	h1 = m.G1
	if h1 == 0 {
		goto cA
	}
	bq = bp
cB:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(Z == 3) != 0 {
		goto cC
	}
cD:
	h4 = m.G1
	if h4 == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ie = m.G1
	if ie == 1 {
		g = s
		h = E
		i = d
		j = c
		k = I
		l = p
		n = 10
		goto a
	}
	c4 = c3
	goto aK
cd:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 12
	hz = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(bn)))
	hB = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	Y = hA
	cV = hB
	cW = hC
	goto ce
b:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = aF
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(br))) = aD
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = aa
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 12
	c3 = 0
	goto q
cf:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	Z = hJ
	goto cg
ch:
	hL = m.G0
	cX = hL - 16
	m.G0 = cX
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	F = cY
	cZ = base.B2i32(cY == 0)
	aa = cX
	goto ci
cj:
	if cZ != 0 {
		goto r
	}
	if F&3 != 0 {
		goto r
	}
	hN = *(*int32)(unsafe.Add(a, uint32(F)))
	if hN&31 == 5 {
		aA = F
		goto cp
	}
r:
	goto ck
cl:
	m.StepsLeft = b - 1
	hP = Fn7537(m, F, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		aD = Y
		aE = F
		aF = 0
		goto b
	}
	bo = hP
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bo
	goto co
cq:
	ab = Y
	goto cr
cs:
	m.StepsLeft = b - 1
	hU = Fn9492(m, aA, ab)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	hV = m.G1
	if hV == c1 {
		aD = ab
		aE = aA
		aF = c1
		goto b
	}
	aB = hU
	goto ct
cu:
	if aB != 0 {
		bp = aB
		goto cz
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[12]))
	hX = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if hX != 0 {
		bq = c2
		goto cB
	}
	aC = c2
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn4959(m, aC, 16868703, 0)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		aD = ab
		aE = aC
		aF = 2
		goto b
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	m.G0 = aa + 16
	c3 = bp
	goto q
cC:
	m.StepsLeft = b - 1
	Fn4959(m, bq, 16831989, 0)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		aD = ab
		aE = bq
		aF = 3
		goto b
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	c5 = I
	goto aN
aO:
	ii = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bx = ii
	goto aR
aP:
	aH = 0
	ik = m.G1
	if ik == 2 {
		goto cF
	}
	ac = c
	c6 = aH
	c7 = aH
cG:
	is = m.G1
	if is == 2 {
		goto cH
	}
	ad = aH
cI:
	iz = m.G1
	if iz == 0 {
		goto cJ
	}
	G = c6
	da = aH
	ae = c7
cK:
	iB = m.G1
	if iB == 0 {
		goto cL
	}
cM:
	iD = m.G1
	db = 0
	if base.B2i32(iD == db)|base.B2i32(ad == db) != 0 {
		goto cN
	}
	bt = G
cO:
	iG = m.G1
	if iG == 0 {
		goto cP
	}
cQ:
	aI = bt
cR:
	iH = m.G1
	if iH != 0 {
		goto cS
	}
	af = ae + 12
cT:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(ad == 1) != 0 {
		goto cU
	}
	aJ = aI
cV:
	iL = m.G1
	if iL == 0 {
		goto cW
	}
	aK = aJ
cX:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(ad == 2) != 0 {
		goto cY
	}
cZ:
	iP = m.G1
	if iP == 0 {
		goto c0
	}
	bu = aK
c1:
	iQ = m.G1
	if iQ == 0 {
		goto c2
	}
	bv = bu
c3:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(ad == 3) != 0 {
		goto c4
	}
c5:
	iT = m.G1
	if iT == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i3 = m.G1
	if i3 == 1 {
		g = s
		h = E
		i = aG
		j = c
		k = I
		l = p
		n = 11
		goto a
	}
	df = de
	goto aQ
cF:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 12
	io = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(bs)))
	iq = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	ac = ip
	c6 = iq
	c7 = ir
	goto cG
c:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = aN
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aL
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = ae
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 12
	de = 0
	goto s
cH:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	ad = iy
	goto cI
cJ:
	iA = m.G0
	c8 = iA - 16
	m.G0 = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	G = c9
	da = base.B2i32(c9 == 0)
	ae = c8
	goto cK
cL:
	if da != 0 {
		goto t
	}
	if G&3 != 0 {
		goto t
	}
	iC = *(*int32)(unsafe.Add(a, uint32(G)))
	if iC&31 == 5 {
		aI = G
		goto cR
	}
t:
	goto cM
cN:
	m.StepsLeft = b - 1
	iE = Fn7537(m, G, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		aL = ac
		aM = G
		aN = 0
		goto c
	}
	bt = iE
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(ac))) = bt
	goto cQ
cS:
	af = ac
	goto cT
cU:
	m.StepsLeft = b - 1
	iJ = Fn9492(m, aI, af)
	a = m.M
	b = m.StepsLeft
	dc = 1
	iK = m.G1
	if iK == dc {
		aL = af
		aM = aI
		aN = dc
		goto c
	}
	aJ = iJ
	goto cV
cW:
	if aJ != 0 {
		bu = aJ
		goto c1
	}
	dd = *(*int32)(unsafe.Add(a, _consts[12]))
	iM = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if iM != 0 {
		bv = dd
		goto c3
	}
	aK = dd
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn4959(m, aK, 16868703, 0)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		aL = af
		aM = aK
		aN = 2
		goto c
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	m.G0 = ae + 16
	de = bu
	goto s
c4:
	m.StepsLeft = b - 1
	Fn4959(m, bv, 16831989, 0)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		aL = af
		aM = bv
		aN = 3
		goto c
	}
	goto c5
c6:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aG
	*(*int32)(unsafe.Add(a, uint32(aS))) = s
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	i5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(aV))) = i5
	*(*int32)(unsafe.Add(a, uint32(aR))) = bx
	*(*int32)(unsafe.Add(a, uint32(aT))) = E
	m.G0 = v + 16
	m.StepsLeft = b
	return
aT:
	dg = 2
	i7 = m.G1
	if i7 == dg {
		goto c7
	}
	aO = J
	bz = dg
	bA = 3
c8:
	jf = m.G1
	if jf == 2 {
		goto c9
	}
	bB = 0
da:
	jm = m.G1
	dh = 0
	if base.B2i32(jm == dh)|base.B2i32(bB == dh) != 0 {
		goto db
	}
	bC = aO
dc:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(bB == 1) != 0 {
		goto dd
	}
de:
	jr = m.G1
	if jr == 0 {
		goto df
	}
dg:
	jB = m.G1
	if jB == 1 {
		g = J
		h = ag
		i = ah
		j = ai
		k = aj
		l = ak
		n = 12
		goto a
	}
	goto aU
c7:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 12
	jb = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(jb)))
	jc = *(*int32)(unsafe.Add(a, uint32(by)))
	jd = *(*int32)(unsafe.Add(a, uint32(by)+4))
	je = *(*int32)(unsafe.Add(a, uint32(by)+8))
	aO = jc
	bz = jd
	bA = je
	goto c8
u:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = dk
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = dj
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = bA
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 12
	goto dg
c9:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 4
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	bB = jl
	goto da
db:
	m.StepsLeft = b - 1
	jn = Fn10703(m, aO, bz, bA)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		dj = aO
		dk = 0
		goto u
	}
	bC = jn
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn5130(m, bC)
	a = m.M
	b = m.StepsLeft
	di = 1
	jq = m.G1
	if jq == di {
		dj = bC
		dk = di
		goto u
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bF = bE
	goto aY
aZ:
	dq = 2
	jF = m.G1
	if jF == dq {
		goto dh
	}
	aP = bF
	bH = dq
	bI = 3
di:
	jN = m.G1
	if jN == 2 {
		goto dj
	}
	bJ = 0
dk:
	jU = m.G1
	dr = 0
	if base.B2i32(jU == dr)|base.B2i32(bJ == dr) != 0 {
		goto dl
	}
	bK = aP
dm:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(bJ == 1) != 0 {
		goto dn
	}
do:
	jZ = m.G1
	if jZ == 0 {
		goto dp
	}
dq:
	j9 = m.G1
	if j9 == 1 {
		g = bF
		h = dl
		i = dm
		j = dn
		k = do
		l = dp
		n = 13
		goto a
	}
	goto a0
dh:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 12
	jJ = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(bG)))
	jL = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	aP = jK
	bH = jL
	bI = jM
	goto di
v:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = du
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = dt
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bI
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 12
	goto dq
dj:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	bJ = jT
	goto dk
dl:
	m.StepsLeft = b - 1
	jV = Fn10703(m, aP, bH, bI)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		dt = aP
		du = 0
		goto v
	}
	bK = jV
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn5130(m, bK)
	a = m.M
	b = m.StepsLeft
	ds = 1
	jY = m.G1
	if jY == ds {
		dt = bK
		du = ds
		goto v
	}
	goto do
dp:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10514(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cV, cW, cX, cY, cZ, y, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, c, bi, aD, aE, S, t, bj, z, T, A, da, db, dc, dd, de int32
	var df, dg, f, dh, bk, bl, aF, L, di, bm, aG, dj, dk, dl, dm, dn int32
	var bn, do, dp, bo, bp, dq, dr, ds, dt, du, dv, dw, bq, dx, dy, br int32
	var dz, af, ag, dA, dB, bs, ah, dC, bt, dD, dE, bu, aH, dF, dG, dH int32
	var dI, dJ, dK, dL, bv, dM, dN, dO, bw, dP, u, dQ, dR, ai, v, dS int32
	var aj, dT, U, dU, dV, dW, dX, dY, ak, dZ, d0, d1, d2, al, bx, by int32
	var bz, d3, d4, d5, d6, d7, d8, d9, bA, ea, eb, aI, bB, bC, bD, bE int32
	var bF, ec, am, ed, bG, an, bH, ao, ee, bI, ef, bJ, bK, bL, bM, bN int32
	var eg, aJ, aK, eh, bO, aL, ei, ej, ek, el, em, en, eo, ep, ap, eq int32
	var er, es, bP, et, bQ, eu, aq, ev, bR, ew, ex, g, ey, ez, V, eA int32
	var F, eB, bS, eC, bT, bU, eD, bV, eE, eF, ar, bW, bX, bY, eG, bZ int32
	var b0, aM, W, h, d, e, eH, eI, eJ, eK, eL, eM, b1, eN, eO, as int32
	var aN, eP, eQ, eR, eS, eT, eU, eV, eW, b2, b3, eX, eY, b4, eZ, b5 int32
	var e0, e1, e2, e3, e4, e5, b6, e6, e7, e8, b7, e9, aO, fa, X, fb int32
	var at, fc, fd, fe, aP, ff, b8, b9, fg, ca, cb, fh, N, cc, aQ, cd int32
	var fi, fj, fk, aR, ce, fl, cf, fm, fn, B, au, av, Q, fo, fp, fq int32
	var G, fr, fs, Y, ft, cg, fu, fv, fw, aS, fx, Z, fy, aT, fz, fA int32
	var fB, fC, fD, aa, fE, fF, fG, fH, fI, aU, aV, aw, ch, ci, fJ, fK int32
	var fL, fM, fN, fO, fP, cj, fQ, fR, aW, ck, aX, aY, fS, cl, fT, fU int32
	var cm, fV, fW, fX, fY, fZ, f0, f1, ab, f2, f3, f4, cn, f5, aZ, f6 int32
	var H, f7, f8, ac, f9, co, ga, gb, gc, a0, gd, ax, ge, cp, gf, gg int32
	var cq, R, a1, gh, gi, gj, cr, cs, gk, ad, gl, gm, gn, gp, gq, ay int32
	var gr, gs, gt, gu, ct, cu, cv, cw, gv, gw, gx, gy, gz, gA, gB, cx int32
	var gC, gD, a2, cy, cz, cA, cB, cC, gE, a3, a4, a5, a6, a7, gF, cD int32
	var a8, gG, gH, gI, gJ, gK, gL, gM, gN, az, gO, gP, gQ, gR, gS, cE int32
	var cF, a9, ba, gT, gU, gV, cG, O, C, D, w, I, J, K, gW, gX int32
	var P, gY, cH, gZ, g0, bb, g1, cI, g2, g3, ae, g4, cJ, g5, g6, g7 int32
	var g8, aA, aB, aC, g9, ha, hb, cK, cL, cM, bc, hc, bd, cN, cO, hd int32
	var be, he, hf, hg, hh, hi, cP, hj, hk, cQ, cR, hl, hm, hn, ho, hp int32
	var hq, hr, cS, hs, ht, bf, hu, hv, bg, bh, hw, cT, hx, hy, hz, hA int32
	var hB, hC, hD, hE, cU, hF, hG, hH, hI, hJ, i, j, k, l, n, o int32
	var p, q, r, s, hK, hL, hM, hN, hO, hP, E, hQ, hR, hS int32
	x = 0
	cV = m.G1
	if cV == 2 {
		goto p
	}
	c = l0
	bi = x
	aD = x
	aE = x
	S = x
	t = x
	bj = x
	z = x
	T = x
	A = x
q:
	da = m.G1
	if da == 2 {
		goto r
	}
	f = x
s:
	dh = m.G1
	if dh == 0 {
		goto t
	}
	aF = bi
	L = bj
u:
	di = m.G1
	bm = 0
	if base.B2i32(di == bm)|base.B2i32(f == bm) != 0 {
		goto v
	}
	u = aD
w:
	dQ = m.G1
	if dQ == 0 {
		goto x
	}
	ai = aF
	v = aE
y:
	dS = m.G1
	if dS == 0 {
		goto z
	}
	aj = ai
A:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
C:
	bQ = aj
D:
	eu = m.G1
	if eu != 0 {
		goto E
	}
	aq = L + 15
F:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	g = T
H:
	ey = m.G1
	if ey == 0 {
		goto I
	}
	V = aq
J:
	eA = m.G1
	if eA == 0 {
		goto K
	}
	aM = V
	W = u
	h = S
	d = z
	e = A
L:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	aO = aM
N:
	fa = m.G1
	if fa != 0 {
		goto O
	}
	X = base.B2i32(aO&-3 == 0)
P:
	fb = m.G1
	if fb == 0 {
		goto Q
	}
	at = v
R:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	aP = W
T:
	ff = m.G1
	if ff == 0 {
		O = X
		C = aP
		D = at
		w = h
		I = t
		J = d
		K = e
		goto b
	}
	b8 = aP
	b9 = at
U:
	fg = m.G1
	if fg == 0 {
		goto V
	}
	B = X
	au = b8
	av = b9
	Q = t
W:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
	G = au
Y:
	fr = m.G1
	if fr == 0 {
		goto Z
	}
	Y = av
aa:
	ft = m.G1
	if Y != 0 {
		goto ab
	}
	cg = 1
ac:
	if cg != 0 {
		goto ad
	}
	Z = Y
ae:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
	aZ = Q
ag:
	f6 = m.G1
	if f6 != 0 {
		goto ah
	}
	H = base.B2i32(aZ == 0)
ai:
	f7 = m.G1
	if f7 == 0 {
		goto aj
	}
	ac = Z
ak:
	f9 = m.G1
	if ac != 0 {
		goto al
	}
	co = 1
am:
	if co != 0 {
		goto an
	}
	ax = ac
ao:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(f == 9) != 0 {
		goto ap
	}
	cq = G
aq:
	R = cq
	a1 = ax
ar:
	gh = m.G1
	gi = m.G1
	if gi != 0 {
		goto as
	}
	gj = *(*int32)(unsafe.Add(a, _consts[30]))
	cr = gj
at:
	if cr != 0 {
		goto au
	}
	cs = 1
av:
	if cs != 0 {
		goto aw
	}
ax:
	gS = m.G1
	if gS == 0 {
		goto ay
	}
	a9 = B
	ba = a1
az:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(f == 11) != 0 {
		goto aA
	}
	cG = a9
aB:
	O = cG
	C = R
	D = ba
	w = h
	I = H
	J = d
	K = e
b:
	gW = m.G1
	if gW == 0 {
		goto aC
	}
	ae = O
aD:
	g4 = m.G1
	if ae != 0 {
		goto aE
	}
	cJ = 1
aF:
	if cJ != 0 {
		goto aG
	}
	bd = c
	cN = ae
	cO = C
aH:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(f == 13) != 0 {
		goto aI
	}
aJ:
	hJ = m.G1
	if hJ == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 40
	cZ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(y)))
	c1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+28))
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+32))
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+36))
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = c0
	bi = c9
	aD = c8
	aE = c1
	S = c2
	t = c3
	bj = c4
	z = c5
	T = c6
	A = c7
	goto q
a:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = s
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = r
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 40
	m.StepsLeft = b
	return 0
r:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	f = dg
	goto s
t:
	bk = m.G0
	bl = bk - 16
	m.G0 = bl
	aF = bk
	L = bl
	goto u
v:
	aG = 0
	dj = m.G1
	if dj == 2 {
		goto aL
	}
	bo = aG
	bp = aG
aM:
	dq = m.G1
	if dq == 2 {
		goto aN
	}
	bq = aG
aO:
	dx = m.G1
	if dx == 0 {
		goto aP
	}
	af = bo
	ag = bp
aQ:
	dA = m.G1
	if dA == 0 {
		goto aR
	}
	ah = af
aS:
	dC = m.G1
	bt = 0
	if base.B2i32(dC == bt)|base.B2i32(bq == bt) != 0 {
		goto aT
	}
	bu = ah
aU:
	aH = bu
c:
	dF = m.G1
	if dF == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dP = m.G1
	if dP == 1 {
		i = c
		j = aF
		k = aD
		l = aE
		n = S
		o = t
		p = z
		q = T
		r = A
		s = 0
		goto a
	}
	u = bw
	goto w
aL:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 8
	dn = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bn)))
	dp = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = do
	bp = dp
	goto aM
aW:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ah
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = ag
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	bw = 0
	goto d
aN:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bq = dw
	goto aO
aP:
	dy = m.G0
	br = dy - 16
	m.G0 = br
	dz = *(*int32)(unsafe.Add(a, _consts[64]))
	af = dz
	ag = br
	goto aQ
aR:
	if af == 0 {
		goto aX
	}
	dB = *(*int32)(unsafe.Add(a, _consts[65]))
	if dB == 0 {
		aH = af
		goto c
	}
	m.StepsLeft = b - 1
	bs = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bs
	ah = bs
	goto aS
aX:
	aH = 20100480
	goto c
aT:
	m.StepsLeft = b - 1
	dD = Fn11049(m, ah)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto aW
	}
	bu = dD
	goto aU
aV:
	m.G0 = ag + 16
	bw = aH
	goto d
x:
	dR = *(*int32)(unsafe.Add(a, _consts[30]))
	ai = dR
	v = 0
	goto y
z:
	if ai != 0 {
		bQ = ai
		goto D
	}
	aj = L + 8
	goto A
B:
	U = 0
	dU = m.G1
	if dU == 2 {
		goto aY
	}
	al = aj
	bx = U
	by = U
	bz = U
aZ:
	d3 = m.G1
	if d3 == 2 {
		goto a0
	}
	bA = U
a1:
	ea = m.G1
	if ea == 0 {
		goto a2
	}
	bG = U
	an = bx
	bH = by
	ao = bz
a3:
	ee = m.G1
	if ee == 0 {
		goto a4
	}
	aK = bH
a5:
	eh = m.G1
	bO = 0
	if base.B2i32(eh == bO)|base.B2i32(bA == bO) != 0 {
		goto a6
	}
e:
	ej = m.G1
	if ej == 0 {
		goto a7
	}
f:
	bP = 1
	et = m.G1
	if et == bP {
		i = c
		j = aj
		k = u
		l = v
		n = S
		o = t
		p = z
		q = T
		r = A
		s = bP
		goto a
	}
	goto C
aY:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 16
	dY = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = dZ
	bx = d2
	by = d0
	bz = d1
	goto aZ
a8:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = aL
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = al
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = an
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 16
	goto f
a0:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bA = d9
	goto a1
a2:
	eb = m.G0
	aI = eb - 16
	m.G0 = aI
	bB = *(*int32)(unsafe.Add(a, _consts[32]))
	bC = *(*int32)(unsafe.Add(a, _consts[30]))
	if bC != 0 {
		am = bC
		goto g
	}
	m.StepsLeft = b - 1
	bD = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bD
	bE = 0
	bF = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	if bF == bE {
		am = bE
		goto g
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	am = ec
g:
	ed = *(*int32)(unsafe.Add(a, uint32(bB+44)))
	bG = base.B2i32(am != ed)
	an = aI
	bH = am
	ao = bB
	goto a3
a4:
	if bG == 0 {
		goto a9
	}
	bK = *(*int32)(unsafe.Add(a, _consts[30]))
	if bK != 0 {
		aJ = bK
		goto h
	}
	m.StepsLeft = b - 1
	bL = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bL
	bM = 0
	bN = *(*int32)(unsafe.Add(a, uint32(bL+28)))
	if bN == bM {
		aJ = bM
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bN+12)))
	aJ = eg
h:
	aK = aJ
	goto a5
a9:
	bI = ao + 48
	ef = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = ef + 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	*(*int32)(unsafe.Add(a, uint32(al))) = bJ
	goto e
a6:
	aL = 0
	m.StepsLeft = b - 1
	Fn11339(m, aK, ao, aL, aL, al)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto a8
	}
	goto e
a7:
	m.G0 = an + 16
	goto f
E:
	aq = bQ
	goto F
G:
	bR = 1
	m.StepsLeft = b - 1
	ew = Fn10487(m, c, bR, aq)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == bR {
		i = c
		j = aq
		k = u
		l = v
		n = S
		o = t
		p = z
		q = T
		r = A
		s = 2
		goto a
	}
	g = ew
	goto H
I:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(L)+15)))
	V = base.B2i32(ez == 0)
	goto J
K:
	if V == 0 {
		goto ba
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if u == 0 {
		O = V
		C = u
		D = v
		w = F
		I = t
		J = z
		K = A
		goto b
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(u+73))))
	bS = base.B2i32(eB == 1)
	if bS == 0 {
		O = bS
		C = u
		D = v
		w = F
		I = t
		J = z
		K = A
		goto b
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(F+37))))
	bT = 0
	bU = base.B2i32(eC == bT)
	if bU == bT {
		O = bU
		C = u
		D = v
		w = F
		I = t
		J = z
		K = A
		goto b
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(F+36))))
	if eD != 1 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(F+16)))
	eE = base.B2i32(bV != 3187)
	if bV != 3187 {
		goto i
	}
	O = eE
	C = u
	D = v
	w = F
	I = t
	J = z
	K = A
	goto b
ba:
	O = V
	C = u
	D = v
	w = 0
	I = t
	J = z
	K = A
	goto b
i:
	eF = *(*int32)(unsafe.Add(a, uint32(u - -64)))
	ar = *(*int32)(unsafe.Add(a, uint32(F+32)))
	bW = 0
	bX = base.B2i32(ar&1 == bW)
	if bX == bW {
		goto bb
	}
	m.StepsLeft = b - 1
	eG = Fn9868(m, ar)
	a = m.M
	b = m.StepsLeft
	bZ = bX
	b0 = eG
bc:
	aM = bZ
	W = ar
	h = F
	d = b0
	e = eF
	goto L
bb:
	bY = ar << 8
	bZ = bY
	b0 = bY | 14
	goto bc
M:
	eI = m.G1
	if eI == 2 {
		goto bd
	}
	as = e
	aN = d
be:
	eP = m.G1
	eQ = m.G1
	if eQ == 2 {
		goto bf
	}
	b2 = 0
bg:
	if base.B2i32(eP == 0)|base.B2i32(b2 == 0) != 0 {
		goto bh
	}
	b4 = as
bi:
	eZ = m.G1
	if eZ == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e9 = m.G1
	if e9 == 1 {
		i = c
		j = aM
		k = W
		l = v
		n = h
		o = t
		p = d
		q = g
		r = e
		s = 3
		goto a
	}
	aO = b7
	goto N
bd:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 8
	eM = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(b1)))
	eO = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	as = eN
	aN = eO
	goto be
bk:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = b3
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = as
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = aN
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 8
	b7 = 0
	goto j
bf:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	b2 = eW
	goto bg
bh:
	b3 = 0
	m.StepsLeft = b - 1
	eX = Fn5893(m, as, aN, b3)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		goto bk
	}
	b4 = eX
	goto bi
bj:
	if b4 != 0 {
		goto bl
	}
	b5 = 0
bm:
	b7 = b5
	goto j
bl:
	b5 = 6
	goto bm
O:
	X = aO
	goto P
Q:
	if X != 0 {
		b8 = W
		b9 = v
		goto U
	}
	at = 1
	goto R
S:
	m.StepsLeft = b - 1
	fd = Fn5894(m, e, d)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		i = c
		j = X
		k = W
		l = at
		n = h
		o = t
		p = d
		q = g
		r = e
		s = 4
		goto a
	}
	aP = fd
	goto T
V:
	ca = h + 12
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	fh = *(*int32)(unsafe.Add(a, _consts[30]))
	if fh == 0 {
		goto bn
	}
	cf = cb
bo:
	fm = *(*int32)(unsafe.Add(a, uint32(h+8)))
	fn = *(*int32)(unsafe.Add(a, uint32(g+4)))
	B = cb
	au = cf
	av = fn
	Q = fm
	goto W
bn:
	N = *(*int32)(unsafe.Add(a, _consts[32]))
	cc = N + 48
	aQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(N+44)))
	fi = *(*int32)(unsafe.Add(a, uint32(N+184)))
	if cd != fi {
		aR = aQ
		goto k
	}
	fj = *(*int32)(unsafe.Add(a, uint32(N+188)))
	if fj != aQ {
		aR = aQ
		goto k
	}
	m.StepsLeft = b - 1
	Fn9966(m, N, cd)
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, uint32(N+48)))
	aR = fk
k:
	ce = aR - 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce
	if ce == 0 {
		goto bp
	}
bq:
	fl = *(*int32)(unsafe.Add(a, uint32(ca)))
	cf = fl
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(N+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, N+40)
	a = m.M
	b = m.StepsLeft
	goto bq
X:
	m.StepsLeft = b - 1
	fp = m.T0[au].(func(*base.Module, int32, int32) int32)(m, av, Q)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		i = c
		j = B
		k = au
		l = av
		n = h
		o = Q
		p = d
		q = g
		r = e
		s = 5
		goto a
	}
	G = fp
	goto Y
Z:
	fs = *(*int32)(unsafe.Add(a, _consts[66]))
	Y = fs
	goto aa
ab:
	cg = ft
	goto ac
ad:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(f == 6) != 0 {
		goto br
	}
	aS = Y
bs:
	fx = m.G1
	if fx == 0 {
		goto bt
	}
bu:
	Z = aS
	goto ae
br:
	m.StepsLeft = b - 1
	fv = Fn9860(m, 16876941, 5)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		i = c
		j = B
		k = G
		l = Y
		n = h
		o = Q
		p = d
		q = g
		r = e
		s = 6
		goto a
	}
	aS = fv
	goto bs
bt:
	*(*int32)(unsafe.Add(a, _consts[66])) = aS
	goto bu
af:
	aT = 0
	fz = m.G1
	if fz == 2 {
		goto bv
	}
	aU = G
	aV = Z
	aw = 1
	ch = aT
	ci = aT
bw:
	fJ = m.G1
	if fJ == 2 {
		goto bx
	}
	cj = aT
by:
	fQ = m.G1
	if fQ == 0 {
		goto bz
	}
	aX = ch
	aY = ci
bA:
	fS = m.G1
	cl = 0
	if base.B2i32(fS == cl)|base.B2i32(cj == cl) != 0 {
		goto bB
	}
	cm = aw
bC:
	fV = m.G1
	if fV == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f5 = m.G1
	if f5 == 1 {
		i = c
		j = B
		k = G
		l = Z
		n = h
		o = Q
		p = d
		q = g
		r = e
		s = 7
		goto a
	}
	aZ = cn
	goto ag
bv:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 20
	fD = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(aa)))
	fF = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	aU = fE
	aV = fF
	aw = fG
	ch = fI
	ci = fH
	goto bw
bE:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aU
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = aX
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 20
	cn = 0
	goto l
bx:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	cj = fP
	goto by
bz:
	fR = m.G0
	aW = fR - 16
	m.G0 = aW
	ck = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = ck
	aX = ck
	aY = aW
	goto bA
bB:
	m.StepsLeft = b - 1
	fT = Fn10750(m, aX, aU, aV, aw)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		goto bE
	}
	cm = fT
	goto bC
bD:
	m.G0 = aY + 16
	cn = cm
	goto l
ah:
	H = aZ
	goto ai
aj:
	if H != 0 {
		R = G
		a1 = Z
		goto ar
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[67]))
	ac = f8
	goto ak
al:
	co = f9
	goto am
an:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(f == 8) != 0 {
		goto bF
	}
	a0 = ac
bG:
	gd = m.G1
	if gd == 0 {
		goto bH
	}
bI:
	ax = a0
	goto ao
bF:
	m.StepsLeft = b - 1
	gb = Fn9860(m, 16876941, 5)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		i = c
		j = B
		k = G
		l = ac
		n = h
		o = H
		p = d
		q = g
		r = e
		s = 8
		goto a
	}
	a0 = gb
	goto bG
bH:
	*(*int32)(unsafe.Add(a, _consts[67])) = a0
	goto bI
ap:
	cp = 0
	m.StepsLeft = b - 1
	gf = Fn10737(m, G, ax, cp, cp)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		i = c
		j = B
		k = G
		l = ax
		n = h
		o = H
		p = d
		q = g
		r = e
		s = 9
		goto a
	}
	cq = gf
	goto aq
as:
	cr = H
	goto at
au:
	cs = gh
	goto av
aw:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(f == 10) != 0 {
		goto bJ
	}
bK:
	goto ax
bJ:
	ad = 0
	gl = m.G1
	if gl == 2 {
		goto bL
	}
	ct = ad
	cu = ad
	cv = ad
	cw = ad
bM:
	gv = m.G1
	if gv == 2 {
		goto bN
	}
	cx = ad
bO:
	gC = m.G1
	if gC == 0 {
		goto bP
	}
	a4 = ct
	a5 = cu
	a6 = cv
	a7 = cw
bQ:
	gF = m.G1
	cD = 0
	if base.B2i32(gF == cD)|base.B2i32(cx == cD) != 0 {
		goto bR
	}
bS:
	gH = m.G1
	if gH == 0 {
		goto bT
	}
m:
	gR = m.G1
	if gR == 1 {
		i = c
		j = B
		k = R
		l = a1
		n = h
		o = H
		p = d
		q = g
		r = e
		s = 10
		goto a
	}
	goto bK
bL:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 16
	gq = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(ay)))
	gs = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ct = gu
	cu = gr
	cv = gs
	cw = gt
	goto bM
bU:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = a8
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(az))) = a5
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = a4
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 16
	goto m
bN:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	cx = gB
	goto bO
bP:
	gD = m.G0
	a2 = gD - 16
	m.G0 = a2
	cy = *(*int32)(unsafe.Add(a, _consts[32]))
	cz = *(*int32)(unsafe.Add(a, _consts[30]))
	if cz != 0 {
		a3 = cz
		goto n
	}
	m.StepsLeft = b - 1
	cA = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = cA
	cB = 0
	cC = *(*int32)(unsafe.Add(a, uint32(cA+28)))
	if cC == cB {
		a3 = cB
		goto n
	}
	gE = *(*int32)(unsafe.Add(a, uint32(cC+12)))
	a3 = gE
n:
	a4 = cy
	a5 = cy + 48
	a6 = a2
	a7 = a3
	goto bQ
bR:
	a8 = 0
	m.StepsLeft = b - 1
	Fn11339(m, a7, a4, a8, a8, a5)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto bU
	}
	goto bS
bT:
	m.G0 = a6 + 16
	goto m
ay:
	cE = 1
	cF = base.B2i32(B == 4860)
	if B == 4860 {
		O = cF
		C = R
		D = cE
		w = h
		I = H
		J = d
		K = e
		goto b
	}
	a9 = cF
	ba = cE
	goto az
aA:
	m.StepsLeft = b - 1
	gU = Fn5910(m, e, d, R)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		i = c
		j = a9
		k = R
		l = ba
		n = h
		o = H
		p = d
		q = g
		r = e
		s = 11
		goto a
	}
	cG = gU
	goto aB
aC:
	gX = *(*int32)(unsafe.Add(a, _consts[30]))
	if gX == 0 {
		goto bV
	}
bW:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+15)))
	ae = base.B2i32(g3 == 1)
	goto aD
bV:
	P = *(*int32)(unsafe.Add(a, _consts[32]))
	gY = *(*int32)(unsafe.Add(a, uint32(P+184)))
	cH = *(*int32)(unsafe.Add(a, uint32(P+44)))
	if gY != cH {
		goto o
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(P+188)))
	g0 = *(*int32)(unsafe.Add(a, uint32(P+48)))
	if gZ != g0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn9966(m, P, cH)
	a = m.M
	b = m.StepsLeft
o:
	bb = P + 48
	g1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	cI = g1 - 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cI
	*(*int32)(unsafe.Add(a, uint32(L+8))) = cI
	g2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if g2 == 0 {
		goto bX
	}
bY:
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(P+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, P+40)
	a = m.M
	b = m.StepsLeft
	goto bY
aE:
	cJ = g4
	goto aF
aG:
	g5 = m.G1
	if g5 == 0 {
		goto bZ
	}
	aA = c
	aB = ae
	aC = C
b0:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(f == 12) != 0 {
		goto b1
	}
	cK = aC
b2:
	cL = aA
	cM = aB
	bc = cK
b3:
	hc = m.G1
	if hc == 0 {
		goto b4
	}
	bd = cL
	cN = cM
	cO = bc
	goto aH
bZ:
	if D != 0 {
		cL = c
		cM = ae
		bc = C
		goto b3
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	g7 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	g8 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	aA = g8
	aB = g7
	aC = g6
	goto b0
b1:
	m.StepsLeft = b - 1
	ha = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, aC, aB)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		i = aA
		j = aB
		k = aC
		l = D
		n = w
		o = I
		p = J
		q = g
		r = K
		s = 12
		goto a
	}
	cK = ha
	goto b2
b4:
	m.G0 = L + 16
	m.StepsLeft = b
	return bc
aI:
	be = 0
	he = m.G1
	if he == 2 {
		goto b5
	}
	cQ = be
	cR = be
b6:
	hl = m.G1
	if hl == 2 {
		goto b7
	}
	cS = be
b8:
	hs = m.G1
	if hs == 0 {
		goto b9
	}
	bg = cQ
	bh = cR
ca:
	hw = m.G1
	cT = 0
	if base.B2i32(hw == cT)|base.B2i32(cS == cT) != 0 {
		goto cb
	}
cc:
	hy = m.G1
	if hy == 0 {
		goto cd
	}
ce:
	hI = m.G1
	if hI == 1 {
		i = bd
		j = cN
		k = cO
		l = D
		n = w
		o = I
		p = J
		q = g
		r = K
		s = 13
		goto a
	}
	goto aJ
b5:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 8
	hi = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(cP)))
	hk = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	cQ = hk
	cR = hj
	goto b6
cf:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = 0
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = bh
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = bg
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 8
	goto ce
b7:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	cS = hr
	goto b8
b9:
	ht = m.G0
	bf = ht - 16
	m.G0 = bf
	hu = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	hv = Fn9870(m, bd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bf))) = hv
	bg = hu
	bh = bf
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn4959(m, bg, 16821699, bh)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		goto cf
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10604(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, dr, ds, dt, du, dv, z, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var c, d, b4, bl, b5, u, bm, f, g, dF, dG, dH, dI, dJ, dK, dL int32
	var j, dM, dN, b6, ac, e, dO, b7, dP, dQ, w, dR, bn, dS, b8, dT int32
	var dU, ay, az, dV, dW, bo, bp, b9, ca, cb, dX, cc, cd, bq, dY, dZ int32
	var ce, d0, br, d1, aA, d2, d3, d4, d5, ad, d6, I, d7, cf, cg, bs int32
	var d8, ch, d9, ea, eb, ec, ed, bt, ee, ef, eg, aB, aC, ci, eh, A int32
	var ei, ej, ek, el, em, en, eo, ae, ep, cj, eq, er, af, es, bu, et int32
	var eu, bv, ev, bw, aD, ew, ex, ck, ey, J, ez, eA, aE, eB, eC, eD int32
	var K, eE, eF, aF, eG, aG, eH, bx, ag, eI, eJ, eK, cl, eL, eM, cm int32
	var aH, eN, cn, U, eO, aI, aJ, aK, aL, eP, eQ, eR, eS, eT, eU, by int32
	var eV, eW, eX, co, eY, aM, eZ, e0, e1, aN, ah, aO, e2, e3, e4, h int32
	var e5, e6, cp, e7, bz, aP, e8, e9, cq, cr, aQ, fa, fb, cs, fc, ct int32
	var cu, fd, fe, B, ff, L, bA, bB, aR, cv, bC, bD, bE, aS, cw, ai int32
	var aj, cx, bF, bG, bH, bI, bJ, ak, fg, aT, fh, fi, fj, fk, fl, aU int32
	var fm, fn, fo, fp, E, V, al, cy, fq, fr, fs, ft, fu, fv, fw, bK int32
	var fx, W, fy, fz, cz, cA, cB, aV, aW, fA, bL, cC, fB, cD, fC, fD int32
	var fE, cE, fF, cF, aX, aY, fG, fH, bM, fI, cG, fJ, fK, cH, cI, cJ int32
	var cK, fL, fM, fN, fO, fP, fQ, aZ, fR, fS, fT, cL, fU, v, fV, fW int32
	var a0, fX, a1, fY, fZ, f0, f1, f2, a2, f3, f4, f5, f6, F, X, am int32
	var cM, f7, f8, f9, ga, gb, gc, gd, bN, ge, Y, gf, gg, cN, cO, cP int32
	var a3, a4, gh, bO, cQ, gi, cR, gj, gk, gl, cS, gm, cT, a5, a6, gn int32
	var gp, bP, gq, cU, gr, gs, cV, cW, cX, cY, gt, gu, gv, gw, gx, gy int32
	var a7, gz, gA, gB, cZ, gC, i, gD, gE, bQ, gF, c0, c1, gG, bR, a8 int32
	var Z, gH, bS, gI, gJ, gK, gL, gM, c2, gN, gO, c3, bT, gP, gQ, gR int32
	var gS, gT, gU, gV, c4, gW, gX, bU, gY, c5, gZ, g0, a9, g1, c6, g2 int32
	var g3, bV, bW, g4, g5, g6, g7, g8, g9, c7, ha, hb, hc, c8, hd, G int32
	var he, an, hf, hg, hh, hi, hj, ba, bb, bc, hk, ao, hl, hm, hn, ho int32
	var hp, ap, hq, hr, hs, ht, H, aq, c9, da, hu, hv, hw, hx, hy, hz int32
	var hA, bX, hB, hC, bY, db, bZ, aa, b0, hD, hE, dc, dd, de, bd, be int32
	var hF, b1, df, hG, dg, hH, hI, hJ, dh, hK, di, dj, bf, bg, hL, dk int32
	var hM, hN, dl, dm, dn, hO, hP, hQ, hR, hS, hT, ar, hU, hV, hW, do int32
	var hX, bh, hY, N, O, P, Q, R, S, hZ, bi, as, at, T, au, av int32
	var h0, h1, x, h2, h3, h4, ab, h5, h6, h7, h8, h9, aw, ia, ib, ic int32
	var id, ie, b2, b3, ig, ih, ii, dp, ij, y, ik, k, l, n, o, p int32
	var q, r, s, t, il, im, in, io, ip, iq, C, ir, is, it int32
	var iu, iv, iw, ix, iy, iz, ax, iA, bj, iB, bk, dq int64
	D = 0
	dr = m.G1
	if dr == 2 {
		goto x
	}
	c = l0
	d = l1
	b4 = D
	bl = D
	b5 = D
	u = D
	bm = D
	f = D
	g = D
y:
	dF = m.G1
	if dF == 2 {
		goto z
	}
	j = D
A:
	dM = m.G1
	if dM == 0 {
		goto B
	}
	ac = b4
	e = b5
C:
	dO = m.G1
	b7 = 0
	if base.B2i32(dO == b7)|base.B2i32(j == b7) != 0 {
		goto D
	}
	w = bm
E:
	dR = m.G1
	if dR != 0 {
		goto F
	}
	bn = base.B2i32(w == 0)
G:
	dS = m.G1
	if dS == 0 {
		goto H
	}
	ay = ac
	az = bn
I:
	dV = m.G1
	if dV == 0 {
		goto J
	}
	bq = ay
K:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(j == 1) != 0 {
		goto L
	}
	br = bq
M:
	d1 = m.G1
	if d1 == 0 {
		y = br
		goto b
	}
	aA = br
m:
	d2 = m.G1
	if d2 == 0 {
		goto N
	}
O:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(j == 2) != 0 {
		goto P
	}
	ad = aA
Q:
	d6 = m.G1
	if d6 != 0 {
		goto R
	}
	I = base.B2i32(ad == 0)
S:
	d7 = m.G1
	if d7 == 0 {
		goto T
	}
	bs = ad
U:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(j == 3) != 0 {
		goto V
	}
	aM = bs
W:
	eZ = m.G1
	if eZ == 0 {
		goto X
	}
	aN = aM
	ah = I
	aO = w
Y:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(j == 4) != 0 {
		goto Z
	}
	h = aO
aa:
	e5 = m.G1
	if e5 == 0 {
		goto ab
	}
	bI = aN
	bJ = ah
	ak = u
ac:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(j == 5) != 0 {
		goto ad
	}
	v = bJ
ae:
	fV = m.G1
	if fV == 0 {
		goto af
	}
	a0 = bI
ag:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(j == 6) != 0 {
		goto ah
	}
	i = a0
ai:
	gD = m.G1
	if gD == 0 {
		goto aj
	}
	bQ = ak
ak:
	gF = m.G1
	if gF == 0 {
		goto al
	}
	bR = bQ
	a8 = f
	Z = g
am:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(j == 7) != 0 {
		goto an
	}
	G = bR
ao:
	he = m.G1
	if he == 0 {
		goto ap
	}
	an = a8
aq:
	hf = m.G1
	if hf == 0 {
		goto ar
	}
as:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(j == 8) != 0 {
		goto at
	}
f:
	hi = m.G1
	if hi == 0 {
		goto au
	}
	ba = G
	bb = an
	bc = Z
av:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(j == 9) != 0 {
		goto aw
	}
	bh = ba
ax:
	hY = m.G1
	if hY|bh == 0 {
		bi = i
		as = v
		at = bh
		T = h
		au = bb
		av = bc
		goto n
	}
	N = i
	O = v
	P = bh
	Q = h
	R = bb
	S = bc
c:
	hZ = m.G1
	if hZ == 0 {
		goto ay
	}
	bi = N
	as = O
	at = P
	T = Q
	au = R
	av = S
n:
	h0 = m.G1
	if h0 == 0 {
		goto az
	}
	x = bi
aA:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(j == 10) != 0 {
		goto aB
	}
	ab = as
aC:
	h5 = m.G1
	if h5 == 0 {
		goto aD
	}
aE:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(j == 11) != 0 {
		goto aF
	}
	aw = d
aG:
	ia = m.G1
	if ia == 0 {
		goto aH
	}
	b2 = c
	b3 = aw
aI:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(j == 12) != 0 {
		goto aJ
	}
	dp = x
aK:
	ij = m.G1
	if ij == 0 {
		goto aL
	}
aM:
	y = dp
b:
	ik = m.G1
	if ik == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 36
	dv = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(z)))
	dx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dD = *(*int32)(unsafe.Add(a, uint32(z)+32))
	dE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = dw
	d = dE
	b4 = dx
	bl = dz
	b5 = dy
	u = dA
	bm = dB
	f = dC
	g = dD
	goto y
a:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = t
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = s
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 36
	m.StepsLeft = b
	return 0
z:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	j = dL
	goto A
B:
	dN = m.G0
	b6 = dN - 32
	m.G0 = b6
	ac = 0
	e = b6
	goto C
D:
	m.StepsLeft = b - 1
	dP = Fn10596(m, c, d)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		k = c
		l = d
		n = ac
		o = bl
		p = u
		q = bm
		r = f
		s = g
		t = 0
		goto a
	}
	w = dP
	goto E
F:
	bn = bl
	goto G
H:
	if bn != 0 {
		y = ac
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	dT = base.B2i32(b8 != 10)
	if b8 != 10 {
		y = ac
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, _consts[30]))
	ay = dU
	az = dT
	goto I
J:
	if ay != 0 {
		aA = ay
		goto m
	}
	dW = m.G0
	bo = 16
	bp = dW - bo
	m.G0 = bp
	m.StepsLeft = b - 1
	b9 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(b9+28)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	dX = *(*int32)(unsafe.Add(a, uint32(ca+bo)))
	cc = *(*int32)(unsafe.Add(a, uint32(dX+32)))
	m.G0 = bp + bo
	cd = base.B2i32(cc == cb)
	if cc == cb {
		aA = cd
		goto m
	}
	bq = cd
	goto K
L:
	m.StepsLeft = b - 1
	dZ = Fn8343(m, c, d)
	a = m.M
	b = m.StepsLeft
	ce = 1
	d0 = m.G1
	if d0 == ce {
		k = c
		l = d
		n = bq
		o = az
		p = u
		q = w
		r = f
		s = g
		t = ce
		goto a
	}
	br = dZ
	goto M
N:
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	goto O
P:
	m.StepsLeft = b - 1
	d4 = Fn10596(m, c, d)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		k = c
		l = d
		n = aA
		o = az
		p = u
		q = w
		r = f
		s = g
		t = 2
		goto a
	}
	ad = d4
	goto Q
R:
	I = az
	goto S
T:
	if I != 0 {
		N = ad
		O = I
		P = u
		Q = w
		R = f
		S = g
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	cg = base.B2i32(cf != 10)
	if cf != 10 {
		N = cg
		O = I
		P = u
		Q = w
		R = f
		S = g
		goto c
	}
	bs = cg
	goto U
V:
	ch = 0
	d9 = m.G1
	if d9 == 2 {
		goto aO
	}
	aB = c
	aC = d
	ci = ch
aP:
	eh = m.G1
	if eh != 0 {
		goto aQ
	}
	A = 0
aR:
	ei = m.G1
	if ei == 2 {
		goto aS
	}
	ae = ch
aT:
	ep = m.G1
	cj = 0
	if base.B2i32(ep == cj)|base.B2i32(ae == cj) != 0 {
		goto aU
	}
	af = aC
aV:
	es = m.G1
	if es != 0 {
		goto aW
	}
	bu = base.B2i32(af == 0)
aX:
	et = m.G1
	if et == 0 {
		goto aY
	}
	bw = bu
	aD = af
aZ:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(ae == 1) != 0 {
		goto a0
	}
	J = bw
a1:
	ez = m.G1
	if ez == 0 {
		goto a2
	}
	aE = aD
a3:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(ae == 2) != 0 {
		goto a4
	}
	K = aE
a5:
	eE = m.G1
	if eE == 0 {
		goto a6
	}
	aF = A
a7:
	eG = m.G1
	if eG == 0 {
		goto a8
	}
	bx = K
	ag = aF
a9:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(ae == 3) != 0 {
		goto ba
	}
	cl = bx
bb:
	eL = m.G1
	if eL == 0 {
		goto bc
	}
	cm = ag
bd:
	aH = cm
g:
	eN = m.G1
	if eN != 0 {
		goto be
	}
	cn = 0
bf:
	U = cn
d:
	eO = m.G1
	if eO == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eY = m.G1
	if eY == 1 {
		k = c
		l = d
		n = bs
		o = I
		p = u
		q = w
		r = f
		s = g
		t = 3
		goto a
	}
	aM = co
	goto W
aO:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 12
	ed = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(bt)))
	ef = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	aB = ee
	aC = eg
	ci = ef
	goto aP
e:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = aL
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(by))) = aI
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = aK
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 12
	co = 0
	goto o
aQ:
	A = ci
	goto aR
aS:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ae = eo
	goto aT
aU:
	m.StepsLeft = b - 1
	eq = Fn10596(m, aB, aC)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		aI = aB
		aJ = aC
		aK = A
		aL = 0
		goto e
	}
	af = eq
	goto aV
aW:
	bu = aB
	goto aX
aY:
	if bu != 0 {
		U = A
		goto d
	}
	eu = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if eu != 10 {
		U = A
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(af+12)))
	ev = base.B2i32(bv == 0)
	if bv == 0 {
		U = A
		goto d
	}
	bw = ev
	aD = bv
	goto aZ
a0:
	m.StepsLeft = b - 1
	ex = Fn5004(m, aD, 19479944)
	a = m.M
	b = m.StepsLeft
	ck = 1
	ey = m.G1
	if ey == ck {
		aI = bw
		aJ = aD
		aK = A
		aL = ck
		goto e
	}
	J = ex
	goto a1
a2:
	eA = *(*int32)(unsafe.Add(a, uint32(J+8)))
	aE = eA
	goto a3
a4:
	m.StepsLeft = b - 1
	eC = Fn5004(m, aE, 19480008)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		aI = J
		aJ = aE
		aK = A
		aL = 2
		goto e
	}
	K = eC
	goto a5
a6:
	if K == 0 {
		U = A
		goto d
	}
	iu = *(*int64)(unsafe.Add(a, uint32(K+8)))
	eF = *(*int32)(unsafe.Add(a, _consts[32]))
	iv = *(*int64)(unsafe.Add(a, uint32(eF+192)))
	aF = base.B2i32(iu == iv)
	goto a7
a8:
	if aF == 0 {
		goto bh
	}
	aG = *(*int32)(unsafe.Add(a, uint32(K+4)))
	eH = base.B2i32(aG == 2)
	if aG == 2 {
		aH = aG
		goto g
	}
	bx = eH
	ag = aG
	goto a9
bh:
	*(*int64)(unsafe.Add(a, uint32(K+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(K+4))) = 2
	aH = aF
	goto g
ba:
	m.StepsLeft = b - 1
	eJ = Fn9985(m, ag)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		aI = J
		aJ = bx
		aK = ag
		aL = 3
		goto e
	}
	cl = eJ
	goto bb
bc:
	if cl == 0 {
		aH = ag
		goto g
	}
	eM = *(*int32)(unsafe.Add(a, uint32(J+28)))
	if eM != 10 {
		U = J
		goto d
	}
	cm = J
	goto bd
be:
	cn = aH
	goto bf
bg:
	co = U
	goto o
X:
	if aM != 0 {
		N = aM
		O = I
		P = u
		Q = w
		R = f
		S = g
		goto c
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = e1
	ah = e0
	aO = e + 28
	goto Y
Z:
	m.StepsLeft = b - 1
	e3 = Fn10605(m, aN, ah, aO)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		k = c
		l = d
		n = aN
		o = ah
		p = u
		q = aO
		r = f
		s = g
		t = 4
		goto a
	}
	h = e3
	goto aa
ab:
	e6 = base.B2i32(h == 0)
	if h == 0 {
		N = e6
		O = ah
		P = u
		Q = h
		R = f
		S = g
		goto c
	}
	cp = 0
	e7 = m.G0
	bz = e7 - 16
	m.G0 = bz
	aP = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = aP
	e8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	cq = e8 + e9<<2
	cr = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	if uint32(cq) <= uint32(cr) {
		B = cp
		goto h
	}
	aQ = cr
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	if fb&128 != 0 {
		goto bj
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	ct = Fn7028(m, fc)
	a = m.M
	b = m.StepsLeft
	cu = ct + 16
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+1)))
	if fd&32 == 0 {
		B = cu
		goto h
	}
	fe = *(*int32)(unsafe.Add(a, uint32(cu)))
	B = fe
h:
	m.G0 = bz + 16
	ff = base.B2i32(B == 0)
	if B == 0 {
		bF = B
		bG = ff
		bH = u
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bA = base.B2i32(L == 0)
	if L == 0 {
		bF = B
		bG = L
		bH = bA
		goto p
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aR == 0 {
		ai = bB
		aj = aR
		goto i
	}
	if bB != aR {
		ai = bB
		aj = aR
		goto i
	}
	cv = 1
	bC = B + cv
	bD = L + cv
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if aS == 0 {
		ai = bE
		aj = aS
		goto i
	}
	cw = 1
	if bE == aS {
		bC = bC + cw
		bD = bD + cw
		goto bk
	}
	ai = bE
	aj = aS
i:
	cx = base.B2i32(aj-ai == 0)
	if aj-ai == 0 {
		N = cx
		O = L
		P = bA
		Q = h
		R = f
		S = g
		goto c
	}
	bF = cx
	bG = L
	bH = bA
p:
	bI = bF
	bJ = bG
	ak = bH
	goto ac
bj:
	cs = aQ + 28
	if uint32(cs) < uint32(cq) {
		aQ = cs
		goto bi
	}
	B = cp
	goto h
ad:
	aT = 0
	fh = m.G1
	if fh == 2 {
		goto bl
	}
	E = h
	V = 19479944
	al = aT
	cy = aT
bm:
	fq = m.G1
	if fq == 2 {
		goto bn
	}
	bK = aT
bo:
	fx = m.G1
	if fx != 0 {
		goto bp
	}
	W = base.B2i32(E == 0)
bq:
	fy = m.G1
	if fy == 0 {
		goto br
	}
	cB = aT
	aV = al
	aW = W
bs:
	fA = m.G1
	if fA == 0 {
		goto bt
	}
bu:
	fB = m.G1
	cD = 0
	if base.B2i32(fB == cD)|base.B2i32(bK == cD) != 0 {
		goto bv
	}
bw:
	fD = m.G1
	if fD == 0 {
		goto bx
	}
by:
	fE = m.G1
	if fE == 0 {
		goto bz
	}
	aX = aV
	aY = aW
j:
	fG = m.G1
	if fG == 0 {
		goto bA
	}
	bM = V
bB:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(bK == 1) != 0 {
		goto bC
	}
bD:
	fK = m.G1
	if fK == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fU = m.G1
	if fU == 1 {
		k = c
		l = d
		n = bI
		o = bJ
		p = ak
		q = h
		r = f
		s = g
		t = 5
		goto a
	}
	v = cL
	goto ae
bl:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 16
	fl = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(aU)))
	fn = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	E = fm
	V = fn
	al = fp
	cy = fo
	goto bm
r:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = cK
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = E
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = cI
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 16
	cL = 0
	goto q
bn:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	bK = fw
	goto bo
bp:
	W = cy
	goto bq
br:
	if W != 0 {
		aX = al
		aY = W
		goto j
	}
	if E&3 != 0 {
		aX = al
		aY = W
		goto j
	}
	fz = *(*int32)(unsafe.Add(a, uint32(E)))
	if fz&31 != 12 {
		aX = al
		aY = W
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(E+16)))
	cA = cz & -2
	cB = cA
	aV = cz
	aW = cA
	goto bs
bt:
	bL = cB
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == bL {
		goto by
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bL+52)))
	if cC != 0 {
		bL = cC
		goto bF
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn4999(m, aW, V)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		cH = V
		cI = aV
		cJ = aW
		cK = 0
		goto r
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	cE = E + 20
	if aV&1 != 0 {
		goto bG
	}
	fF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = fF
bH:
	cL = cF
	goto q
bG:
	cF = cE
	goto bH
bA:
	fH = *(*int32)(unsafe.Add(a, uint32(V)))
	bM = fH
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn5000(m, E, bM)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fJ = m.G1
	if fJ == cG {
		cH = bM
		cI = aX
		cJ = aY
		cK = cG
		goto r
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	fW = *(*int32)(unsafe.Add(a, uint32(v+8)))
	a0 = fW
	goto ag
ah:
	a1 = 0
	fY = m.G1
	if fY == 2 {
		goto bI
	}
	F = a0
	X = 19480008
	am = a1
	cM = a1
bJ:
	f7 = m.G1
	if f7 == 2 {
		goto bK
	}
	bN = a1
bL:
	ge = m.G1
	if ge != 0 {
		goto bM
	}
	Y = base.B2i32(F == 0)
bN:
	gf = m.G1
	if gf == 0 {
		goto bO
	}
	cP = a1
	a3 = am
	a4 = Y
bP:
	gh = m.G1
	if gh == 0 {
		goto bQ
	}
bR:
	gi = m.G1
	cR = 0
	if base.B2i32(gi == cR)|base.B2i32(bN == cR) != 0 {
		goto bS
	}
bT:
	gk = m.G1
	if gk == 0 {
		goto bU
	}
bV:
	gl = m.G1
	if gl == 0 {
		goto bW
	}
	a5 = a3
	a6 = a4
k:
	gn = m.G1
	if gn == 0 {
		goto bX
	}
	bP = X
bY:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(bN == 1) != 0 {
		goto bZ
	}
b0:
	gs = m.G1
	if gs == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gC = m.G1
	if gC == 1 {
		k = c
		l = d
		n = a0
		o = v
		p = ak
		q = h
		r = f
		s = g
		t = 6
		goto a
	}
	i = cZ
	goto ai
bI:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 16
	f2 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	F = f3
	X = f4
	am = f6
	cM = f5
	goto bJ
t:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = cY
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = F
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cW
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 16
	cZ = 0
	goto s
bK:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	bN = gd
	goto bL
bM:
	Y = cM
	goto bN
bO:
	if Y != 0 {
		a5 = am
		a6 = Y
		goto k
	}
	if F&3 != 0 {
		a5 = am
		a6 = Y
		goto k
	}
	gg = *(*int32)(unsafe.Add(a, uint32(F)))
	if gg&31 != 12 {
		a5 = am
		a6 = Y
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(F+16)))
	cO = cN & -2
	cP = cO
	a3 = cN
	a4 = cO
	goto bP
bQ:
	bO = cP
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == bO {
		goto bV
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bO+52)))
	if cQ != 0 {
		bO = cQ
		goto b2
	}
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn4999(m, a4, X)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		cV = X
		cW = a3
		cX = a4
		cY = 0
		goto t
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	cS = F + 20
	if a3&1 != 0 {
		goto b3
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = gm
b4:
	cZ = cT
	goto s
b3:
	cT = cS
	goto b4
bX:
	gp = *(*int32)(unsafe.Add(a, uint32(X)))
	bP = gp
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn5000(m, F, bP)
	a = m.M
	b = m.StepsLeft
	cU = 1
	gr = m.G1
	if gr == cU {
		cV = bP
		cW = a5
		cX = a6
		cY = cU
		goto t
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if i == 0 {
		N = i
		O = v
		P = ak
		Q = h
		R = f
		S = g
		goto c
	}
	iw = *(*int64)(unsafe.Add(a, uint32(i+8)))
	gE = *(*int32)(unsafe.Add(a, _consts[32]))
	ix = *(*int64)(unsafe.Add(a, uint32(gE+192)))
	bQ = base.B2i32(iw == ix)
	goto ak
al:
	if bQ == 0 {
		goto b5
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if c0 != 2 {
		ba = c0
		bb = f
		bc = g
		goto av
	}
b6:
	c1 = v + 8
	gG = *(*int32)(unsafe.Add(a, uint32(c1)))
	bR = c1
	a8 = i + 4
	Z = gG
	goto am
b5:
	*(*int64)(unsafe.Add(a, uint32(i+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 2
	goto b6
an:
	bS = 0
	gI = m.G1
	if gI == 2 {
		goto b7
	}
	c3 = bS
	bT = bS
b8:
	gP = m.G1
	if gP == 2 {
		goto b9
	}
	c4 = bS
ca:
	gW = m.G1
	if gW == 0 {
		goto cb
	}
	bU = c3
cc:
	gY = m.G1
	c5 = 0
	if base.B2i32(gY == c5)|base.B2i32(c4 == c5) != 0 {
		goto cd
	}
	a9 = bT
ce:
	g1 = m.G1
	if g1 == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hd = m.G1
	if hd == 1 {
		k = c
		l = d
		n = i
		o = v
		p = bR
		q = h
		r = a8
		s = Z
		t = 7
		goto a
	}
	G = c8
	goto ao
b7:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 8
	gM = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(c2)))
	gO = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	c3 = gN
	bT = gO
	goto b8
cg:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = 0
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = bU
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = bT
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 8
	c8 = 0
	goto u
b9:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	c4 = gV
	goto ca
cb:
	gX = *(*int32)(unsafe.Add(a, _consts[69]))
	bU = gX
	goto cc
cd:
	m.StepsLeft = b - 1
	gZ = Fn5532(m, bU, 24, 19475808)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		goto cg
	}
	a9 = gZ
	goto ce
cf:
	c6 = a9 + 20
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(a9+16))))
	if g2&1 == 0 {
		goto ch
	}
	bV = c6
ci:
	bW = bV + 16
	*(*int32)(unsafe.Add(a, uint32(bV+20))) = bW
	*(*int32)(unsafe.Add(a, uint32(bW))) = bW
	c8 = a9
	goto u
ch:
	g3 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bV = g3
	goto ci
ap:
	*(*int32)(unsafe.Add(a, uint32(a8))) = G
	an = base.B2i32(G == 0)
	goto aq
ar:
	if an != 0 {
		goto f
	}
	if G&3 != 0 {
		goto f
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn5526(m, Z, G)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		k = c
		l = d
		n = i
		o = v
		p = G
		q = h
		r = an
		s = Z
		t = 8
		goto a
	}
	goto f
au:
	hj = *(*int32)(unsafe.Add(a, _consts[32]))
	iy = *(*int64)(unsafe.Add(a, uint32(hj+192)))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = iy
	bi = i
	as = v
	at = G
	T = h
	au = an
	av = Z
	goto n
aw:
	ao = 0
	hl = m.G1
	if hl == 2 {
		goto cj
	}
	H = ba
	aq = ao
	c9 = ao
	da = ao
	ax = 0
ck:
	hu = m.G1
	if hu == 2 {
		goto cl
	}
	bX = ao
cm:
	hB = m.G1
	if hB == 0 {
		goto cn
	}
	bZ = ao
	aa = c9
	b0 = da
co:
	hD = m.G1
	if hD == 0 {
		goto cp
	}
	de = bZ
	bd = aq
	be = aa
	bj = ax
cq:
	hF = m.G1
	if hF == 0 {
		goto cr
	}
cs:
	hG = m.G1
	dg = 0
	if base.B2i32(hG == dg)|base.B2i32(bX == dg) != 0 {
		goto ct
	}
cu:
	hI = m.G1
	if hI == 0 {
		goto cv
	}
cw:
	hJ = m.G1
	if hJ == 0 {
		goto cx
	}
	bf = bd
	bg = be
	bk = bj
l:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(bX == 1) != 0 {
		goto cy
	}
cz:
	hN = m.G1
	if hN == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hX = m.G1
	if hX == 1 {
		k = c
		l = d
		n = i
		o = v
		p = ba
		q = h
		r = bb
		s = bc
		t = 9
		goto a
	}
	bh = do
	goto ax
cj:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 24
	hp = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(ap)))
	hr = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	iz = *(*int64)(unsafe.Add(a, uint32(ap)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	H = hq
	aq = ht
	c9 = hr
	da = hs
	ax = iz
	goto ck
w:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = dn
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = H
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(ar)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = dl
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 24
	do = 0
	goto v
cl:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	bX = hA
	goto cm
cn:
	hC = m.G0
	bY = hC - 16
	m.G0 = bY
	m.StepsLeft = b - 1
	db = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = db
	bZ = db
	aa = base.B2i32(H == 0)
	b0 = bY
	goto co
cp:
	if aa != 0 {
		bf = aq
		bg = aa
		bk = ax
		goto l
	}
	if H&3 != 0 {
		bf = aq
		bg = aa
		bk = ax
		goto l
	}
	hE = *(*int32)(unsafe.Add(a, uint32(H)))
	if hE&31 != 12 {
		bf = aq
		bg = aa
		bk = ax
		goto l
	}
	iA = *(*int64)(unsafe.Add(a, uint32(bZ+32)))
	dc = *(*int32)(unsafe.Add(a, uint32(H+16)))
	dd = dc & -2
	de = dd
	bd = dc
	be = dd
	bj = iA
	goto cq
cr:
	b1 = de
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b1 == 19475808 {
		goto cw
	}
	df = *(*int32)(unsafe.Add(a, uint32(b1+52)))
	if df != 0 {
		b1 = df
		goto cB
	}
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn4999(m, be, 19475808)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		dl = bd
		dm = be
		dq = bj
		dn = 0
		goto w
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	dh = H + 20
	if bd&1 != 0 {
		goto cC
	}
	hK = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = hK
cD:
	iB = *(*int64)(unsafe.Add(a, uint32(di)))
	m.G0 = b0 + 16
	if bj == iB {
		goto cE
	}
	dj = 0
cF:
	do = dj
	goto v
cC:
	di = dh
	goto cD
cE:
	dj = 6
	goto cF
cy:
	m.StepsLeft = b - 1
	Fn5000(m, H, 16782526)
	a = m.M
	b = m.StepsLeft
	dk = 1
	hM = m.G1
	if hM == dk {
		dl = bf
		dm = bg
		dq = bk
		dn = dk
		goto w
	}
	goto cz
cA:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	y = 0
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = as
	h1 = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	x = 0
	goto aA
aB:
	m.StepsLeft = b - 1
	h3 = Fn10596(m, c, d)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		k = c
		l = d
		n = x
		o = as
		p = at
		q = T
		r = au
		s = av
		t = 10
		goto a
	}
	ab = h3
	goto aC
aD:
	if ab == 0 {
		y = x
		goto b
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if h6 != 10 {
		y = x
		goto b
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	h8 = Fn10596(m, c, d)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		k = c
		l = d
		n = x
		o = ab
		p = at
		q = T
		r = au
		s = av
		t = 11
		goto a
	}
	aw = h8
	goto aG
aH:
	if aw == 0 {
		y = x
		goto b
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if ib != 10 {
		y = x
		goto b
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	if T != ic {
		y = x
		goto b
	}
	id = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = id & 511
	ie = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b2 = ie
	b3 = e + 4
	goto aI
aJ:
	m.StepsLeft = b - 1
	ih = Fn9993(m, b2, 4882, b3)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		k = b2
		l = b3
		n = x
		o = ab
		p = at
		q = T
		r = au
		s = av
		t = 12
		goto a
	}
	dp = ih
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = e
	goto aM
aN:
	m.G0 = e + 32
	m.StepsLeft = b
	return y
}
func Fn10760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bL, bM, bN, bO, bP, e, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, aW, J, W, X, Y, Z, K, aX, aA, aY, L, aa int32
	var aZ, b3, b4, b5, b6, b7, b8, b9, i, ca, cb, a0, cc, cd, aB, ce int32
	var cf, cg, a1, aC, a2, ch, ci, N, O, n, j, aD, cj, ck, c, cl int32
	var a3, cm, cn, h, co, a4, P, a5, a6, aE, aF, ab, cp, a7, aG, d int32
	var aH, ac, k, cq, cr, a8, cs, f, ct, ad, cu, ae, aI, a9, cv, ba int32
	var cw, af, aJ, cx, cy, cz, o, cA, cB, bb, cC, cD, Q, R, cE, cF int32
	var cG, ag, cH, bc, S, A, B, cI, cJ, ah, cK, aK, aL, bd, be, aM int32
	var C, cL, aN, cM, cN, cO, cP, cQ, bf, cR, cS, bg, bh, cT, cU, cV int32
	var cW, cX, cY, cZ, bi, c0, c1, bj, c2, ai, aj, c3, c4, bk, ak, c5 int32
	var bl, c6, c7, bm, aO, c8, c9, da, db, dc, dd, de, bn, df, dg, dh int32
	var bo, di, p, dj, dk, bp, dl, bq, D, al, dm, am, dn, do, an, T int32
	var U, dp, dq, dr, ao, ds, br, dt, bs, bt, ap, E, aq, ar, du, bu int32
	var bv, bw, bx, aP, as, at, au, av, dv, aQ, aR, by, bz, dw, bA, z int32
	var aw, ax, ay, F, dx, aS, V, G, H, I, dy, bB, dz, dA, dB, aT int32
	var dC, az, dD, dE, dF, bC, aU, dG, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var dH, dI, aV, dJ, dK, dL, q, r, s, t, u, v, w, x, y, dM int32
	var dN, dO, dP, dQ, dR, g, dS, dT, dU int32
	l = 0
	bL = m.G1
	if bL == 2 {
		goto k
	}
	aW = l0
	J = l1
	W = l2
	X = l3
	Y = l4
	Z = l
	K = l
	aX = l
	aA = l
	aY = l
	L = l
	aa = l
	aZ = l
l:
	b3 = m.G1
	if b3 == 2 {
		goto m
	}
	i = l
n:
	ca = m.G1
	if ca == 0 {
		goto o
	}
	N = aW
	O = J
	n = aX
	j = aY
	aD = aZ
p:
	cj = m.G1
	if cj == 0 {
		goto q
	}
	c = aA
r:
	cl = m.G1
	a3 = 0
	if base.B2i32(cl == a3)|base.B2i32(i == a3) != 0 {
		goto s
	}
	h = aa
t:
	co = m.G1
	if co == 0 {
		goto u
	}
	aE = N
	aF = O
	ab = Z
v:
	cp = m.G1
	if ab != 0 {
		goto w
	}
	a7 = 1
x:
	if a7 == 0 {
		z = aE
		aw = aF
		ax = ab
		ay = K
		F = L
		goto d
	}
	aG = aE
	d = aF
	aH = ab
	ac = K
	k = L
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	f = aH
A:
	ct = m.G1
	if ct != 0 {
		goto B
	}
	ad = base.B2i32(f == 0)
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	af = ad
	aJ = ac
E:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	o = af
G:
	cA = m.G1
	if cA == 0 {
		goto H
	}
	Q = f
	R = aJ
I:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	ag = o
K:
	cH = m.G1
	if ag != 0 {
		goto L
	}
	bc = 1
M:
	if bc == 0 {
		z = ag
		aw = d
		ax = Q
		ay = R
		F = k
		goto d
	}
	S = ag
	A = Q
	B = R
b:
	cI = m.G1
	if cI == 0 {
		goto N
	}
	ah = S
O:
	cK = m.G1
	if cK == 0 {
		goto P
	}
	aM = ah
	C = B
Q:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
	p = aM
S:
	dj = m.G1
	if dj == 0 {
		goto T
	}
	D = A
	al = k
U:
	dm = m.G1
	if dm == 0 {
		goto V
	}
	an = p
	T = C
	U = al
W:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 5) != 0 {
		goto X
	}
	ao = an
Y:
	ds = m.G1
	if ds == 0 {
		goto Z
	}
	bs = ao
	bt = D
aa:
	ap = bs
	E = bt
	aq = T
	ar = U
e:
	du = m.G1
	if du != 0 {
		goto ab
	}
	bu = d + 16
	if E != 0 {
		goto ac
	}
	bv = bu
ad:
	bw = bu
	bx = bv
ae:
	aP = bw
	as = E
	at = aq
	au = ar
	av = bx
f:
	dv = m.G1
	if dv == 0 {
		goto af
	}
	by = aP
	bz = av
ag:
	dw = m.G1
	if dw != 0 {
		goto ah
	}
	bA = 0
ai:
	z = bA
	aw = bz
	ax = as
	ay = at
	F = au
d:
	dx = m.G1
	if dx == 0 {
		goto aj
	}
	V = aw
	G = ax
	H = ay
	I = j
ak:
	dy = m.G1
	if z != 0 {
		goto al
	}
	bB = 1
am:
	if bB != 0 {
		goto an
	}
	az = V
ao:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 7) != 0 {
		goto ap
	}
	bC = az
aq:
	aU = bC
ar:
	dG = m.G1
	if dG == 0 {
		goto as
	}
	bD = z
	bE = aU
	bF = G
	bG = H
	bH = c
	bI = I
	bJ = F
	bK = h
at:
	dH = m.G1
	if dH == 0 {
		goto au
	}
	aV = bD
av:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(i == 8) != 0 {
		goto aw
	}
ax:
	dL = m.G1
	if dL == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 52
	bP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = bQ
	J = b2
	W = bR
	X = bS
	Y = bT
	Z = bU
	K = bV
	aX = bW
	aA = bX
	aY = bY
	L = bZ
	aa = b0
	aZ = b1
	goto l
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = y
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aD
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 52
	m.StepsLeft = b
	return 0
m:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	i = b9
	goto n
o:
	cb = m.G0
	a0 = cb - 16
	m.G0 = a0
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if cc&32 != 0 {
		goto az
	}
	cd = *(*int32)(unsafe.Add(a, uint32(J+20)))
	aB = cd
aA:
	ce = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(aB)))
	cg = m.G0
	a1 = 16
	aC = cg - a1
	m.G0 = aC
	m.StepsLeft = b - 1
	a2 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = a2
	ch = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	m.StepsLeft = b - 1
	ci = Fn10683(m, ch)
	a = m.M
	b = m.StepsLeft
	m.G0 = aC + a1
	N = base.B2i32(W <= 0)
	O = cf
	n = a0
	j = ce
	aD = ci
	goto p
az:
	aB = J + 12
	goto aA
q:
	if N != 0 {
		bD = N
		bE = O
		bF = Z
		bG = K
		bH = aA
		bI = j
		bJ = L
		bK = aa
		goto at
	}
	ck = *(*int32)(unsafe.Add(a, uint32(X)))
	c = ck
	goto r
s:
	m.StepsLeft = b - 1
	cm = Fn9850(m, O)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		q = N
		r = O
		s = Z
		t = K
		u = c
		v = j
		w = L
		x = aa
		y = 0
		goto a
	}
	h = cm
	goto t
u:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	P = c + 4
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(P)))
	a6 = 0
	aE = a6
	aF = a5
	ab = base.B2i32(a5 == a6)
	goto v
g:
	switch c {
	case 0:
		P = 20116356
		goto c
	default:
	case 2:
		goto aB
	case 6:
		goto aC
	}
	if c&1 != 0 {
		goto aD
	}
	a4 = 20117852
aE:
	P = a4
	goto c
aC:
	P = 20116352
	goto c
aB:
	P = 20116348
	goto c
aD:
	a4 = 20116284
	goto aE
w:
	a7 = cp
	goto x
z:
	m.StepsLeft = b - 1
	cr = Fn10728(m, d, h, 0)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cs = m.G1
	if cs == a8 {
		q = aG
		r = d
		s = aH
		t = ac
		u = c
		v = j
		w = k
		x = h
		y = a8
		goto a
	}
	f = cr
	goto A
B:
	ad = aG
	goto C
D:
	if ad != 0 {
		S = ad
		A = f
		B = ac
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aI = base.B2i32(ae == 0)
	if ae == 0 {
		S = ae
		A = f
		B = aI
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cv = base.B2i32(a9&15 == 7)
	if a9&15 == 7 {
		S = cv
		A = f
		B = aI
		goto b
	}
	ba = 4
	cw = *(*int32)(unsafe.Add(a, uint32(f+ba)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cw
	af = n + ba
	aJ = aI
	goto E
F:
	m.StepsLeft = b - 1
	cy = Fn10861(m, j, f, af)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		q = af
		r = d
		s = f
		t = aJ
		u = c
		v = j
		w = k
		x = h
		y = 2
		goto a
	}
	o = cy
	goto G
H:
	cB = base.B2i32(o == 0)
	if o == 0 {
		S = o
		A = f
		B = cB
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bb != 0 {
		z = o
		aw = d
		ax = f
		ay = bb
		F = k
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Q = cD
	R = cC
	goto I
J:
	m.StepsLeft = b - 1
	cF = Fn10741(m, o, Q, R)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		q = o
		r = d
		s = Q
		t = R
		u = c
		v = j
		w = k
		x = h
		y = 3
		goto a
	}
	ag = cF
	goto K
L:
	bc = cH
	goto M
N:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ah = base.B2i32(cJ&1 == 0)
	goto O
P:
	if ah == 0 {
		goto aF
	}
	bd = ah
	be = B
aG:
	aP = bd
	as = A
	at = be
	au = k
	av = d + 16
	goto f
aH:
	aM = aL
	C = aK
	goto Q
aF:
	aK = d + 96
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL != 0 {
		goto aH
	}
	bd = aL
	be = aK
	goto aG
R:
	aN = 0
	cM = m.G1
	if cM == 2 {
		goto aI
	}
	bg = aN
	bh = aN
aJ:
	cT = m.G1
	if cT == 2 {
		goto aK
	}
	bi = aN
aL:
	c0 = m.G1
	if c0 == 0 {
		goto aM
	}
	ai = bg
	aj = bh
aN:
	c3 = m.G1
	if c3 == 0 {
		goto aO
	}
	ak = ai
aP:
	c5 = m.G1
	bl = 0
	if base.B2i32(c5 == bl)|base.B2i32(bi == bl) != 0 {
		goto aQ
	}
	bm = ak
aR:
	aO = bm
h:
	c8 = m.G1
	if c8 == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	di = m.G1
	if di == 1 {
		q = aM
		r = d
		s = A
		t = C
		u = c
		v = j
		w = k
		x = h
		y = 4
		goto a
	}
	p = bo
	goto S
aI:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(bf)))
	cS = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = cR
	bh = cS
	goto aJ
aT:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ak
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = aj
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 8
	bo = 0
	goto i
aK:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bi = cZ
	goto aL
aM:
	c1 = m.G0
	bj = c1 - 16
	m.G0 = bj
	c2 = *(*int32)(unsafe.Add(a, _consts[64]))
	ai = c2
	aj = bj
	goto aN
aO:
	if ai == 0 {
		goto aU
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[65]))
	if c4 == 0 {
		aO = ai
		goto h
	}
	m.StepsLeft = b - 1
	bk = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bk
	ak = bk
	goto aP
aU:
	aO = 20100480
	goto h
aQ:
	m.StepsLeft = b - 1
	c6 = Fn11049(m, ak)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aT
	}
	bm = c6
	goto aR
aS:
	m.G0 = aj + 16
	bo = aO
	goto i
T:
	if p == 0 {
		goto j
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(p+72))))
	if dk != 0 {
		goto j
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(p+73))))
	if bp == 0 {
		aP = p
		as = bp
		at = C
		au = k
		av = d + 16
		goto f
	}
j:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bq = 0
	D = bq
	al = base.B2i32(dl&1 == bq)
	goto U
V:
	if al != 0 {
		ap = p
		E = D
		aq = C
		ar = al
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	dn = base.B2i32(am == 0)
	if am == 0 {
		ap = p
		E = D
		aq = am
		ar = dn
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	an = do
	T = am
	U = n + 8
	goto W
X:
	m.StepsLeft = b - 1
	dq = Fn9298(m, T, an, U)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		q = an
		r = d
		s = D
		t = T
		u = c
		v = j
		w = U
		x = h
		y = 5
		goto a
	}
	ao = dq
	goto Y
Z:
	br = base.B2i32(ao == 0)
	if ao == 0 {
		ap = br
		E = D
		aq = T
		ar = U
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bs = br
	bt = dt
	goto aa
ab:
	bw = ap
	bx = d
	goto ae
ac:
	bv = E
	goto ad
af:
	aQ = av + 4
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR != 0 {
		aG = aQ
		d = aR
		aH = as
		ac = at
		k = au
		goto y
	}
	by = aQ
	bz = aR
	goto ag
ah:
	bA = by
	goto ai
aj:
	aS = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aS
	if Y != 2 {
		goto aV
	}
aW:
	V = aS
	G = W - 1
	H = base.B2i32(aD != 0)
	I = X + 4
	goto ak
aV:
	*(*int32)(unsafe.Add(a, uint32(aS+80))) = Y
	goto aW
al:
	bB = dy
	goto am
an:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 6) != 0 {
		goto aX
	}
	aT = V
aY:
	dC = m.G1
	if dC == 0 {
		aU = aT
		goto ar
	}
	az = aT
	goto ao
aX:
	m.StepsLeft = b - 1
	dA = Fn10840(m, V, c, h, G, I, 0, H)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		q = z
		r = V
		s = G
		t = H
		u = c
		v = I
		w = F
		x = h
		y = 6
		goto a
	}
	aT = dA
	goto aY
ap:
	m.StepsLeft = b - 1
	dE = Fn10761(m, az, c, h, G, I, z, H)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		q = z
		r = az
		s = G
		t = H
		u = c
		v = I
		w = F
		x = h
		y = 7
		goto a
	}
	bC = dE
	goto aq
as:
	m.G0 = n + 16
	m.StepsLeft = b
	return aU
au:
	dI = *(*int32)(unsafe.Add(a, _consts[12]))
	aV = dI
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4959(m, aV, 16846054, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		q = aV
		r = bE
		s = bF
		t = bG
		u = bH
		v = bI
		w = bJ
		x = bK
		y = 8
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ct, cu, cv, cw, cx, e, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, p, i, q, d, be, bf, bg, bh, bi, bj, g, cJ, cK, cL int32
	var cM, cN, cO, cP, k, cQ, cR, h, cS, az, bk, bl, bm, aA, bn, cT int32
	var bo, cU, aB, c, aC, S, ae, I, l, cV, bp, cW, cX, r, cY, cZ int32
	var bq, c0, c1, c2, c3, c4, br, c5, c6, af, bs, c7, c8, aD, c9, da int32
	var db, dc, dd, de, df, dg, bt, dh, di, bu, dj, dk, dl, dm, dn, do int32
	var dp, bv, dq, dr, ds, bw, bx, dt, T, du, aE, by, ag, aF, ah, s int32
	var dv, ai, bz, dw, aG, bA, bB, J, aH, bC, dx, t, K, L, N, dy int32
	var bD, aj, aI, aJ, ak, al, dz, dA, dB, am, dC, dD, dE, aK, aL, u int32
	var v, U, V, dF, dG, n, dH, W, dI, dJ, dK, dL, dM, an, dN, dO int32
	var dP, dQ, X, bE, bF, bG, dR, dS, dT, dU, dV, dW, dX, bH, dY, dZ int32
	var bI, bJ, bK, bL, d0, bM, bN, bO, d1, d2, d3, aM, bP, aN, aO, aP int32
	var bQ, bR, aQ, d4, bS, d5, d6, d7, d8, d9, ea, eb, ec, ao, ed, ee int32
	var ef, bT, eg, Y, eh, bU, ap, ei, aR, bV, ej, bW, bX, bY, aq, aS int32
	var aT, O, o, Z, ek, P, aa, bZ, Q, el, em, en, ar, eo, ep, eq int32
	var as, er, es, at, et, eu, ev, b0, aU, ew, b1, aV, ex, ey, ez, eA int32
	var b2, b3, ab, eB, b4, b5, b6, b7, b8, b9, eC, aW, eD, ca, cb, cc int32
	var cd, ce, cf, aX, R, aY, cg, ch, ci, cj, eE, eF, aZ, eG, ck, a0 int32
	var a1, cl, eH, ac, eI, eJ, au, eK, eL, a2, a3, av, aw, w, ax, a4 int32
	var a5, a6, a7, eM, eN, a8, eO, cm, a9, ba, cn, eP, ad, eQ, eR, ay int32
	var eS, eT, bb, eU, eV, eW, eX, eY, eZ, e0, e1, bc, e2, e3, e4, e5 int32
	var e6, e7, e8, co, e9, cp, fa, bd, fb, cq, cr, fc, fd, fe, ff, fg int32
	var fh, fi, cs, fj, fk, fl, fm, fn, fo, fp, x, y, z, A, B, C int32
	var D, E, F, G, H, fq, fr, fs, ft, fu, fv, f, fw, fx, fy int32
	j = 0
	ct = m.G1
	if ct == 2 {
		goto j
	}
	p = l0
	i = l1
	q = l2
	d = l3
	be = j
	bf = j
	bg = j
	bh = j
	bi = j
	bj = j
	g = j
k:
	cJ = m.G1
	if cJ == 2 {
		goto l
	}
	k = j
m:
	cQ = m.G1
	if cQ == 0 {
		goto n
	}
	c = be
	aC = bf
	S = bg
	ae = bh
	I = bi
	l = bj
o:
	cV = m.G1
	bp = 0
	if base.B2i32(cV == bp)|base.B2i32(k == bp) != 0 {
		goto p
	}
	r = aC
q:
	cY = m.G1
	if cY == 0 {
		goto r
	}
s:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	T = ae
u:
	du = m.G1
	if du == 0 {
		goto v
	}
	aj = q
	aI = r
	aJ = S
	ak = T
	al = I
w:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	am = p
y:
	dC = m.G1
	if dC == 0 {
		goto z
	}
	aK = am
	aL = aj
	u = aI
	v = aJ
	U = ak
	V = al
A:
	dF = m.G1
	if dF == 0 {
		goto B
	}
	n = d
C:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
	Y = aL
E:
	eh = m.G1
	if eh == 0 {
		goto F
	}
	aq = aK
	aS = i
	aT = Y
	O = U
	o = V
	Z = l
G:
	ek = m.G1
	if ek == 0 {
		goto H
	}
	P = aS
	aa = g
I:
	bZ = aq
	Q = aT
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = m.G1
	if el == 0 {
		goto K
	}
	ar = bZ
L:
	eo = m.G1
	if eo == 0 {
		goto M
	}
	as = ar
N:
	er = m.G1
	if er == 0 {
		goto O
	}
	at = as
P:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(k == 4) != 0 {
		goto Q
	}
	b0 = at
R:
	aU = b0
S:
	ew = m.G1
	if ew == 0 {
		goto T
	}
	aV = aU
U:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(k == 5) != 0 {
		goto V
	}
W:
	ez = m.G1
	if ez == 0 {
		goto X
	}
	b2 = Q
Y:
	b3 = aV
	ab = b2
Z:
	eB = m.G1
	if eB == 0 {
		goto aa
	}
	b5 = b3
ab:
	b6 = b5
	b7 = P
	b8 = ab
	b9 = aa
ac:
	eC = m.G1
	if eC == 0 {
		goto ad
	}
	cb = b6
	cc = b8
ae:
	cd = cb
	ce = b7
	cf = cc
	aX = n
	R = u
	aY = v
	cg = O
	ch = o
	ci = Z
	cj = b9
af:
	eE = m.G1
	if eE == 0 {
		goto ag
	}
	a2 = cd
	a3 = ce
	av = cf
	aw = aX
	w = R
	ax = aY
	a4 = cg
	a5 = ch
	a6 = ci
	a7 = cj
g:
	eM = m.G1
	if eM == 0 {
		goto ah
	}
	bb = a2
ai:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(k == 6) != 0 {
		goto aj
	}
ak:
	fp = m.G1
	if fp == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 44
	cx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = cy
	i = cI
	q = cz
	d = cA
	be = cB
	bf = cC
	bg = cD
	bh = cE
	bi = cF
	bj = cG
	g = cH
	goto k
a:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = H
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = G
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 44
	m.StepsLeft = b
	return 0
l:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	k = cP
	goto m
n:
	cR = m.G0
	h = cR - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = d
	cS = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = cS
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 10
	az = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = az
	bk = 12
	bl = *(*int32)(unsafe.Add(a, uint32(d+bk)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aA = *(*int32)(unsafe.Add(a, uint32(bm+16)))
	bn = *(*int32)(unsafe.Add(a, uint32(aA+44)))
	cT = *(*int32)(unsafe.Add(a, uint32(bm+bk)))
	bo = base.B2i32(bn != cT)
	if bo == az {
		goto am
	}
	aB = az
an:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aB
	c = h
	aC = aB
	S = bl
	ae = bo
	I = aA
	l = bn
	goto o
am:
	cU = *(*int32)(unsafe.Add(a, uint32(aA+48)))
	aB = cU
	goto an
p:
	m.StepsLeft = b - 1
	cW = Fn5695(m, 49176)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		x = p
		y = i
		z = q
		A = d
		B = aC
		C = S
		D = ae
		E = I
		F = l
		G = g
		H = 0
		goto a
	}
	r = cW
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[70]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	goto s
t:
	bq = 0
	c0 = m.G1
	if c0 == 2 {
		goto ao
	}
	af = r
	bs = bq
ap:
	c7 = m.G0
	c8 = m.G1
	if c8 != 0 {
		goto aq
	}
	aD = c7
ar:
	c9 = m.G1
	da = m.G1
	if da == 2 {
		goto as
	}
	bt = bq
at:
	if base.B2i32(c9 == 0)|base.B2i32(bt == 0) != 0 {
		goto au
	}
	bu = af
av:
	dj = m.G1
	if dj == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bx = 1
	dt = m.G1
	if dt == bx {
		x = p
		y = i
		z = q
		A = d
		B = r
		C = S
		D = ae
		E = I
		F = l
		G = g
		H = bx
		goto a
	}
	T = bw
	goto u
ax:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = af
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aD
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 8
	bw = 0
	goto h
ao:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(br)))
	c6 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	af = c5
	bs = c6
	goto ap
aq:
	aD = bs
	goto ar
as:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bt = dg
	goto at
au:
	m.StepsLeft = b - 1
	dh = Fn12260(m, af)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto ax
	}
	bu = dh
	goto av
aw:
	m.G0 = aD
	bw = bu
	goto h
v:
	if T != 0 {
		aK = p
		aL = q
		u = r
		v = S
		U = T
		V = I
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c + 8
	aE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q != 0 {
		goto ay
	}
	ag = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(aF)))
	s = ah & 2147418113
	dv = base.B2i32(s == 858980353)
	if s == 858980353 {
		t = ag
		K = s
		L = ah
		N = dv
		goto b
	}
	ai = base.B2i32(s == 1145307137)
	if s == 1145307137 {
		t = ag
		K = s
		L = ah
		N = ai
		goto b
	}
	if ah&2 == 0 {
		goto az
	}
	bB = aF
	J = s
aA:
	aH = base.B2i32(J == 858980353)
	if J == 858980353 {
		t = ag
		K = J
		L = aH
		N = ai
		goto b
	}
	bC = base.B2i32(J == 1145307137)
	if J == 1145307137 {
		t = ag
		K = bC
		L = aH
		N = ai
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bB-4)))
	t = dx
	K = bC
	L = aH
	N = ai
b:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bD = dy + 80
	*(*int32)(unsafe.Add(a, uint32(bD))) = t
	aj = t
	aI = bD
	aJ = K
	ak = L
	al = N
	goto w
ay:
	by = aE + 20
	*(*int32)(unsafe.Add(a, uint32(by))) = q
	t = aE + 12 | 3
	K = by
	L = T
	N = I
	goto b
az:
	bz = aF
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bz-4)))
	aG = dw & -4
	bA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bA&2 == 0 {
		bz = aG
		goto aB
	}
	bB = aG
	J = bA & 2147418113
	goto aA
x:
	m.StepsLeft = b - 1
	dA = m.T0[p].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		x = p
		y = i
		z = aj
		A = d
		B = aI
		C = aJ
		D = ak
		E = al
		F = l
		G = g
		H = 2
		goto a
	}
	am = dA
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = am
	dD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cd = am
	ce = i
	cf = aj
	aX = d
	R = dD
	aY = dE
	cg = ak
	ch = al
	ci = l
	cj = g
	goto af
B:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n = dG
	goto C
D:
	W = 0
	dI = m.G1
	if dI == 2 {
		goto aC
	}
	X = n
	bE = W
	bF = W
	bG = W
aD:
	dR = m.G1
	if dR == 2 {
		goto aE
	}
	bH = W
aF:
	dY = m.G1
	dZ = m.G1
	if dZ != 0 {
		goto aG
	}
	bI = 12
	bJ = *(*int32)(unsafe.Add(a, uint32(X+bI)))
	bK = 16
	bL = bJ + bK
	d0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(X+28)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+bK)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bO+44)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bN+bI)))
	if d1 == d2 {
		goto aH
	}
	aM = bM
aI:
	bP = *(*int32)(unsafe.Add(a, uint32(bJ+20)))
	aN = d0
	aO = bP
	aP = aM
	bQ = base.B2i32(aM == bP)
aJ:
	if bQ != 0 {
		goto aK
	}
	bR = 1
aL:
	aQ = 0
	d4 = m.G1
	if base.B2i32(d4 == aQ)|base.B2i32(bH == aQ) != 0 {
		goto aM
	}
	bS = aQ
aN:
	if bS != 0 {
		goto aO
	}
aP:
	d6 = m.G1
	if d6 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eg = m.G1
	if eg == 1 {
		x = aK
		y = i
		z = aL
		A = n
		B = u
		C = v
		D = U
		E = V
		F = l
		G = g
		H = 3
		goto a
	}
	Y = bT
	goto E
aC:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 16
	dM = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(an)))
	dO = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(an)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(an)+12))
	X = dN
	bE = dQ
	bF = dO
	bG = dP
	goto aD
aR:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = X
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aN
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	bT = 0
	goto i
aE:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bH = dX
	goto aF
aG:
	aN = bE
	aO = bF
	aP = bG
	bQ = W
	goto aJ
aH:
	d3 = *(*int32)(unsafe.Add(a, uint32(bO+48)))
	aM = d3
	goto aI
aK:
	bR = dY
	goto aL
aM:
	bS = bR
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn11346(m, X, aO, aP)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto aR
	}
	goto aP
aQ:
	bT = aN
	goto i
F:
	bU = Y - 2
	switch bU {
	case 0, 2:
	default:
		a2 = bU
		a3 = i
		av = Y
		aw = n
		w = u
		ax = v
		a4 = U
		a5 = V
		a6 = l
		a7 = g
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(ei+76)))
	bV = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	ej = base.B2i32(ap != bV)
	if ap != bV {
		a2 = ej
		a3 = ap
		av = Y
		aw = n
		w = u
		ax = v
		a4 = U
		a5 = V
		a6 = aR
		a7 = g
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aq = base.B2i32(bX == bY)
	aS = ap
	aT = bX
	O = bY
	o = bW
	Z = aR
	goto G
H:
	if aq != 0 {
		b6 = aq
		b7 = aS
		b8 = aT
		b9 = g
		goto ac
	}
	P = o + 8
	aa = o + 20
	goto I
K:
	em = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	ar = base.B2i32(en&2147418113 == 1431633921)
	goto L
M:
	if ar != 0 {
		aV = ar
		goto U
	}
	ep = *(*int32)(unsafe.Add(a, uint32(o+16)))
	eq = *(*int32)(unsafe.Add(a, uint32(aa)))
	as = base.B2i32(ep&(eq^-1) == 0)
	goto N
O:
	if as != 0 {
		aU = as
		goto S
	}
	es = *(*int32)(unsafe.Add(a, uint32(o+28)))
	at = es
	goto P
Q:
	m.StepsLeft = b - 1
	eu = Fn9944(m, at, 0)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		x = at
		y = P
		z = Q
		A = n
		B = u
		C = v
		D = O
		E = o
		F = Z
		G = aa
		H = 4
		goto a
	}
	b0 = eu
	goto R
T:
	b1 = Q + 28
	*(*int32)(unsafe.Add(a, uint32(P))) = b1
	b3 = aU
	ab = b1
	goto Z
V:
	m.StepsLeft = b - 1
	Fn10947(m)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		x = aV
		y = P
		z = Q
		A = n
		B = u
		C = v
		D = O
		E = o
		F = Z
		G = aa
		H = 5
		goto a
	}
	goto W
X:
	eA = *(*int32)(unsafe.Add(a, uint32(P)))
	b2 = eA
	goto Y
aa:
	b4 = base.B2i32(ab != O)
	if ab != O {
		bZ = b4
		Q = ab
		goto J
	}
	b5 = b4
	goto ab
ad:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aW+76))) = 2
	eD = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	*(*int32)(unsafe.Add(a, uint32(eD+16))) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ca
	cb = ca
	cc = aW
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(aX+12))) = aY
	eF = m.G0
	aZ = eF - 16
	m.G0 = aZ
	if R == 0 {
		goto e
	}
	eG = *(*int32)(unsafe.Add(a, _consts[32]))
	if eG != 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	Fn12592(m, R)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = aZ + 16
	eL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.G0 = c + 48
	m.StepsLeft = b
	return eL
aS:
	ck = *(*int32)(unsafe.Add(a, _consts[30]))
	if ck == 0 {
		goto aT
	}
	ac = ck
aU:
	if ac == 0 {
		au = ac
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, _consts[71]))
	if eI != 0 {
		au = ac
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ac+328)))
	m.StepsLeft = b - 1
	Fn5620(m, eJ, R)
	a = m.M
	b = m.StepsLeft
	goto e
c:
	m.StepsLeft = b - 1
	eK = Fn5502(m, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5620(m, eK, R)
	a = m.M
	b = m.StepsLeft
	goto e
aT:
	m.StepsLeft = b - 1
	a0 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = a0
	a1 = 0
	if a0 == a1 {
		au = a1
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	if cl == 0 {
		au = a1
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	ac = eH
	goto aU
ah:
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = ax
	eN = m.G0
	a8 = eN - 16
	m.G0 = a8
	if w == 0 {
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, _consts[32]))
	if eO != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn12592(m, w)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = a8 + 16
	eT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bb = eT
	goto ai
aV:
	cm = *(*int32)(unsafe.Add(a, _consts[30]))
	if cm == 0 {
		goto aW
	}
	ad = cm
aX:
	if ad == 0 {
		ay = ad
		goto d
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[71]))
	if eQ != 0 {
		ay = ad
		goto d
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ad+328)))
	m.StepsLeft = b - 1
	Fn5620(m, eR, w)
	a = m.M
	b = m.StepsLeft
	goto f
d:
	m.StepsLeft = b - 1
	eS = Fn5502(m, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5620(m, eS, w)
	a = m.M
	b = m.StepsLeft
	goto f
aW:
	m.StepsLeft = b - 1
	a9 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = a9
	ba = 0
	if a9 == ba {
		ay = ba
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a9+28)))
	if cn == 0 {
		ay = ba
		goto d
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cn+12)))
	ad = eP
	goto aX
aj:
	eV = m.G1
	if eV == 2 {
		goto aY
	}
	bc = bb
aZ:
	e2 = m.G1
	if e2 == 2 {
		goto a0
	}
	co = 0
a1:
	e9 = m.G1
	if e9 == 0 {
		goto a2
	}
	bd = bc
a3:
	fb = m.G1
	cq = 0
	if base.B2i32(fb == cq)|base.B2i32(co == cq) != 0 {
		goto a4
	}
a5:
	fd = m.G1
	if fd == 0 {
		goto a6
	}
a7:
	fo = m.G1
	if fo == 1 {
		x = bb
		y = a3
		z = av
		A = aw
		B = w
		C = ax
		D = a4
		E = a5
		F = a6
		G = a7
		H = 6
		goto a
	}
	goto ak
aY:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	bc = e1
	goto aZ
a8:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	cs = 4
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + cs
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bd
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + cs
	goto a7
a0:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	co = e8
	goto a1
a2:
	cp = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	*(*int32)(unsafe.Add(a, uint32(cp+16))) = av
	fa = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	bd = fa
	goto a3
a4:
	cr = 1
	m.StepsLeft = b - 1
	Fn12261(m, bd, cr)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == cr {
		goto a8
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn11114(m, v, i, o, d)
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
	cK = Fn7540(m, q, 7, 16781400, 3361)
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
	Fn11151(m, Z, aa, 0, C, d, d)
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
	dj = Fn11155(m, ac, ad, ag, o, ae, af)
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
	bI = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = bI
	aF = bI
	goto aM
aN:
	bK = 1
	m.StepsLeft = b - 1
	Fn10695(m, aF, bK)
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
func Fn11062(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bY, bZ, b0, b1, b2, v, b3, b4, b5, b6, b7, b8, b9, ca, d int32
	var c, a3, aD, aE, a4, aF, J, cb, cc, cd, ce, cf, cg, ch, e, ci int32
	var a5, E, Y, cj, a6, ck, a7, a8, cl, a9, aG, Z, F, p, cm, ba int32
	var K, aa, bb, cn, co, L, cp, bc, cq, cr, bd, aH, be, bf, bg, aI int32
	var aJ, cs, bh, bi, bj, bk, N, q, G, ct, cu, cv, f, ab, cw, bl int32
	var cx, cy, cz, ac, cA, cB, cC, cD, ad, cE, cF, cG, bm, z, ae, cH int32
	var aK, bn, cI, cJ, A, cK, bo, bp, cL, af, aL, aM, cM, cN, cO, cP int32
	var bq, w, O, H, cQ, ag, cR, br, cS, bs, cT, B, C, cU, cV, ah int32
	var cW, cX, cY, cZ, bt, ai, c0, c1, c2, P, c3, c4, c5, c6, aj, c7 int32
	var c8, aN, ak, al, am, c9, an, bu, bv, bw, aO, r, s, I, t, u int32
	var da, db, ao, dc, bx, dd, aP, de, ap, by, aQ, bz, df, aq, dg, aR int32
	var dh, di, aS, dj, dk, bA, aT, bB, aU, dl, Q, dm, dn, do, dp, dq int32
	var R, dr, ds, dt, du, dv, ar, S, bC, bD, bE, dw, dx, dy, dz, dA int32
	var dB, dC, aV, dD, T, U, dE, aW, aX, as, at, aY, bF, dF, bG, au int32
	var V, bH, dG, dH, W, dI, bI, dJ, dK, bJ, aZ, bK, bL, bM, bN, bO int32
	var dL, bP, bQ, av, dM, dN, a0, dO, bR, dP, dQ, a1, dR, bS, bT, bU int32
	var bV, dS, dT, dU, dV, dW, dX, X, dY, dZ, d0, d1, aw, d2, d3, ax int32
	var d4, d5, d6, d7, ay, d8, d9, ea, bW, az, D, eb, bX, ec, ed, ee int32
	var ef, aA, eg, eh, ei, ej, aB, ek, el, em, en, aC, eo, ep, eq, er int32
	var a2, es, et, g, h, i, j, k, l, n, o, eu, ev, ew, ex, ey int32
	var ez, x, eA, eB, eC int32
	y = 0
	bY = m.G1
	if bY == 2 {
		goto j
	}
	d = l0
	c = l1
	a3 = y
	aD = y
	aE = y
	a4 = y
	aF = y
	J = y
k:
	cb = m.G1
	if cb == 2 {
		goto l
	}
	e = y
m:
	ci = m.G1
	if ci == 0 {
		goto n
	}
	E = a3
	Y = a4
o:
	cj = m.G1
	if cj == 0 {
		goto p
	}
	aG = aD
	Z = aE
	F = Y
	p = aF
q:
	cm = m.G1
	if Z != 0 {
		goto r
	}
	ba = 1
s:
	if ba != 0 {
		goto t
	}
	bg = E
	aI = aG
	aJ = Z
u:
	cs = m.G1
	if cs == 0 {
		goto v
	}
	bi = bg
w:
	bj = bi
	bk = aI
	N = aJ
	q = F
	G = J
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = m.G1
	if ct == 0 {
		goto y
	}
	f = bj
	ab = bk
z:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
B:
	cy = m.G1
	if cy == 0 {
		goto C
	}
	ac = ab
D:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
F:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	ad = ac
H:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
J:
	cG = m.G1
	if cG == 0 {
		goto K
	}
	z = ad
	ae = N
L:
	cH = m.G1
	if cH == 0 {
		goto M
	}
	af = z
	aL = ae
	aM = G
N:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	cO = m.G1
	if cO == 0 {
		goto Q
	}
	bq = af
R:
	w = bq
	O = aL
	H = aM
b:
	cQ = m.G1
	if cQ != 0 {
		goto S
	}
	ag = w & 2
T:
	cR = m.G1
	if cR == 0 {
		goto U
	}
	B = ag
	C = H
V:
	cU = m.G1
	if cU == 0 {
		goto W
	}
	ah = w
X:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	cY = m.G1
	if cY == 0 {
		goto aa
	}
	bt = ah
ab:
	ai = bt
ac:
	c0 = m.G1
	if c0 == 0 {
		goto ad
	}
	P = ai
ae:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 6) != 0 {
		goto af
	}
ag:
	c5 = m.G1
	if c5 == 0 {
		goto ah
	}
	aj = f
ai:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
ak:
	aN = aj
	ak = P
	al = B
	am = C
d:
	c9 = m.G1
	if c9 == 0 {
		goto al
	}
	bv = aN
	bw = q
am:
	aO = bv
	r = ak
	s = al
	I = bw
	t = p
	u = am
e:
	da = m.G1
	if da == 0 {
		goto an
	}
	ao = aO
ao:
	dc = m.G1
	if dc == 0 {
		goto ap
	}
	aU = ao
aq:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
as:
	aw = aU
c:
	d2 = m.G1
	if d2 == 0 {
		goto at
	}
	ax = aw
au:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
aw:
	d6 = m.G1
	if d6 == 0 {
		goto ax
	}
	ay = ax
ay:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 10) != 0 {
		goto az
	}
aA:
	ea = m.G1
	if ea == 0 {
		goto aB
	}
	az = ay
	D = I
aC:
	eb = m.G1
	if az != 0 {
		goto aD
	}
	bX = 1
aE:
	if bX != 0 {
		goto aF
	}
aG:
	ee = m.G1
	if ee == 0 {
		goto aH
	}
	aA = az
aI:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(e == 12) != 0 {
		goto aJ
	}
aK:
	ei = m.G1
	if ei == 0 {
		goto aL
	}
	aB = aA
aM:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(e == 13) != 0 {
		goto aN
	}
aO:
	em = m.G1
	if em == 0 {
		goto aP
	}
	aC = aB
aQ:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 14) != 0 {
		goto aR
	}
aS:
	eq = m.G1
	if eq == 0 {
		goto aT
	}
	a2 = c
aU:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 15) != 0 {
		goto aV
	}
f:
	m.StepsLeft = b
	return
j:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 32
	b2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(v)+28))
	d = b3
	c = b4
	a3 = b5
	aD = b6
	aE = b7
	a4 = b8
	aF = ca
	J = b9
	goto k
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = o
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = l
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 32
	m.StepsLeft = b
	return
l:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	e = ch
	goto m
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	E = a5
	Y = base.B2i32(a5 == 0)
	goto o
p:
	if Y != 0 {
		aO = E
		r = aD
		s = aE
		I = Y
		t = aF
		u = J
		goto e
	}
	a6 = 4
	ck = *(*int32)(unsafe.Add(a, uint32(c+a6)))
	a7 = 2
	a8 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cl = *(*int32)(unsafe.Add(a, uint32(a8+a6)))
	a9 = (cl - E) >> (uint(a7) % 32)
	aG = a9
	Z = base.B2i32(a9 <= 0)
	F = a8
	p = ck<<(uint(a7)%32) + E
	goto q
r:
	ba = cm
	goto s
t:
	K = E
	aa = aG
	bb = Z
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = m.G1
	if cn == 0 {
		goto aX
	}
	L = bb
aY:
	cp = m.G1
	bc = 0
	if base.B2i32(cp == bc)|base.B2i32(e == bc) != 0 {
		goto aZ
	}
a0:
	cr = m.G1
	if cr == 0 {
		goto a1
	}
	be = K
	bf = aa
a2:
	bg = be
	aI = bf
	aJ = L
	goto u
aX:
	co = *(*int32)(unsafe.Add(a, uint32(K)))
	L = co
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5588(m, d, L)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		g = c
		h = K
		i = aa
		j = L
		k = F
		l = p
		n = J
		o = 0
		goto a
	}
	goto a0
a1:
	bd = K + 4
	aH = aa - 1
	if aH != 0 {
		K = bd
		aa = aH
		bb = L
		goto aW
	}
	be = bd
	bf = aH
	goto a2
v:
	bh = base.B2i32(F == p)
	if F == p {
		aO = bh
		r = aI
		s = aJ
		I = F
		t = p
		u = J
		goto e
	}
	bi = bh
	goto w
y:
	cu = *(*int32)(unsafe.Add(a, uint32(q+12)))
	cv = *(*int32)(unsafe.Add(a, uint32(q+16)))
	f = cv
	ab = cu
	goto z
A:
	m.StepsLeft = b - 1
	Fn5588(m, d, ab)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cx = m.G1
	if cx == bl {
		g = c
		h = f
		i = ab
		j = N
		k = q
		l = p
		n = G
		o = bl
		goto a
	}
	goto B
C:
	cz = *(*int32)(unsafe.Add(a, uint32(q+8)))
	ac = cz
	goto D
E:
	m.StepsLeft = b - 1
	Fn5588(m, d, ac)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = c
		h = f
		i = ac
		j = N
		k = q
		l = p
		n = G
		o = 2
		goto a
	}
	goto F
G:
	cD = *(*int32)(unsafe.Add(a, uint32(q+20)))
	ad = cD
	goto H
I:
	m.StepsLeft = b - 1
	Fn5588(m, d, ad)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		g = c
		h = f
		i = ad
		j = N
		k = q
		l = p
		n = G
		o = 3
		goto a
	}
	goto J
K:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	z = bm
	ae = base.B2i32(bm&2 == 0)
	goto L
M:
	if ae != 0 {
		w = z
		O = ae
		H = G
		goto b
	}
	aK = z & 2147418113
	bn = base.B2i32(aK == 1145307137)
	if bn == 0 {
		goto a3
	}
a4:
	cJ = *(*int32)(unsafe.Add(a, uint32(f-4)))
	A = cJ & -4
	cK = base.B2i32(A == 0)
	if A == 0 {
		w = z
		O = A
		H = cK
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(A+73))))
	bp = base.B2i32(bo != 1)
	if bo != 1 {
		w = z
		O = A
		H = bp
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(A)))
	af = cL
	aL = A
	aM = bp
	goto N
a3:
	cI = base.B2i32(aK != 858980353)
	if aK != 858980353 {
		w = z
		O = cI
		H = bn
		goto b
	}
	goto a4
O:
	m.StepsLeft = b - 1
	Fn5588(m, d, af)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		g = c
		h = f
		i = af
		j = aL
		k = q
		l = p
		n = aM
		o = 4
		goto a
	}
	goto P
Q:
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	bq = cP
	goto R
S:
	ag = O
	goto T
U:
	if ag != 0 {
		aN = f
		ak = w
		al = ag
		am = H
		goto d
	}
	br = 4
	cS = *(*int32)(unsafe.Add(a, uint32(f-br)))
	bs = cS & -4
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	B = bs
	C = base.B2i32(cT&br == 0)
	goto V
W:
	if C != 0 {
		ai = w
		goto ac
	}
	cV = *(*int32)(unsafe.Add(a, uint32(B+4)))
	ah = cV
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5588(m, d, ah)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		g = c
		h = f
		i = ah
		j = B
		k = q
		l = p
		n = C
		o = 5
		goto a
	}
	goto Z
aa:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = cZ
	goto ab
ad:
	c1 = base.B2i32(ai&4 == 0)
	if ai&4 == 0 {
		aN = f
		ak = c1
		al = B
		am = C
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	P = c2
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5588(m, d, P)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		g = c
		h = f
		i = P
		j = B
		k = q
		l = p
		n = C
		o = 6
		goto a
	}
	goto ag
ah:
	c6 = *(*int32)(unsafe.Add(a, uint32(f-8)))
	aj = c6
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5591(m, d, aj)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		g = c
		h = aj
		i = P
		j = B
		k = q
		l = p
		n = C
		o = 7
		goto a
	}
	goto ak
al:
	an = q + 28
	bu = base.B2i32(p != an)
	if p != an {
		bj = bu
		bk = ak
		N = al
		q = an
		G = am
		goto x
	}
	bv = bu
	bw = an
	goto am
an:
	db = *(*int32)(unsafe.Add(a, uint32(c+100)))
	ao = base.B2i32(db == 0)
	goto ao
ap:
	if ao != 0 {
		aw = ao
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+104)))
	dd = base.B2i32(bx == 0)
	if bx == 0 {
		aw = dd
		goto c
	}
	aP = 0
	de = m.G0
	ap = de - 16
	m.G0 = ap
	by = *(*int32)(unsafe.Add(a, _consts[30]))
	if by == aP {
		goto a5
	}
	aq = by
a6:
	if aq != 0 {
		goto a7
	}
a8:
	aR = aq
g:
	m.StepsLeft = b - 1
	dh = Fn5502(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = dh
a9:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aS+16))))
	if dj&64 != 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	bA = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bA
	aT = bA
bb:
	m.G0 = ap + 16
	bB = base.B2i32(aT == c)
	if aT == c {
		aw = bB
		goto c
	}
	aU = bB
	goto aq
bc:
	di = *(*int32)(unsafe.Add(a, uint32(aq+328)))
	aS = di
	goto a9
a5:
	m.StepsLeft = b - 1
	aQ = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = aQ
	if aQ == 0 {
		aR = aP
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	if bz == 0 {
		aR = aP
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(bz+12)))
	aq = df
	goto a6
a7:
	dg = *(*int32)(unsafe.Add(a, _consts[71]))
	if dg == 0 {
		goto bc
	}
	goto a8
ba:
	dk = *(*int32)(unsafe.Add(a, uint32(aS+1348)))
	aT = dk
	goto bb
ar:
	Q = 0
	dm = m.G1
	if dm == 2 {
		goto bd
	}
	ar = d
	S = c
	bC = Q
	bD = Q
	bE = Q
be:
	dw = m.G1
	if dw == 2 {
		goto bf
	}
	aV = Q
bg:
	dD = m.G1
	if dD == 0 {
		goto bh
	}
	as = bC
	at = bD
	aY = bE
	bF = Q
bi:
	dF = m.G1
	if dF == 0 {
		goto bj
	}
	bG = as
bk:
	au = bG
	V = at
	bH = aY
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = m.G1
	if dG == 0 {
		goto bm
	}
	W = bH
bn:
	dI = m.G1
	bI = 0
	if base.B2i32(dI == bI)|base.B2i32(aV == bI) != 0 {
		goto bo
	}
bp:
	dK = m.G1
	if dK == 0 {
		goto bq
	}
	bK = au
	bL = V
br:
	bM = bK
	bN = bL
	bO = W
bs:
	dL = m.G1
	if dL != 0 {
		goto bt
	}
	bP = 112
bu:
	bQ = bM
	av = bP
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = m.G1
	if dM == 0 {
		goto bw
	}
	a0 = bQ
bx:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(aV == 1) != 0 {
		goto by
	}
bz:
	dQ = m.G1
	if dQ == 0 {
		goto bA
	}
h:
	d1 = m.G1
	if d1 == 1 {
		g = c
		h = aU
		i = r
		j = s
		k = I
		l = t
		n = u
		o = 8
		goto a
	}
	goto as
bd:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 20
	dq = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(R)))
	ds = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(R)+8))
	du = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ar = dr
	S = ds
	bC = dt
	bD = du
	bE = dv
	goto be
i:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bV
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ar
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bU
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	goto h
bf:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aV = dC
	goto bg
bh:
	T = *(*int32)(unsafe.Add(a, uint32(S+104)))
	U = *(*int32)(unsafe.Add(a, uint32(S+100)))
	dE = base.B2i32(uint32(T) < uint32(U))
	if uint32(T) < uint32(U) {
		goto bB
	}
	aW = T
bC:
	if uint32(T) < uint32(U) {
		goto bD
	}
	aX = U
bE:
	as = base.B2i32(uint32(aW) <= uint32(aX))
	at = aX
	aY = dE
	bF = aW
	goto bi
bB:
	aW = U
	goto bC
bD:
	aX = T
	goto bE
bj:
	if as != 0 {
		bM = as
		bN = at
		bO = aY
		goto bs
	}
	bG = (bF - at) >> 2
	goto bk
bm:
	dH = *(*int32)(unsafe.Add(a, uint32(V)))
	W = dH
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5593(m, ar, W)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bS = au
		bT = V
		bU = W
		bV = 0
		goto i
	}
	goto bp
bq:
	bJ = V + 4
	aZ = au - 1
	if aZ != 0 {
		au = aZ
		V = bJ
		bH = W
		goto bl
	}
	bK = aZ
	bL = bJ
	goto br
bt:
	bP = bN
	goto bu
bw:
	dN = *(*int32)(unsafe.Add(a, uint32(S+av)))
	a0 = dN
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5593(m, ar, a0)
	a = m.M
	b = m.StepsLeft
	bR = 1
	dP = m.G1
	if dP == bR {
		bS = a0
		bT = av
		bU = bO
		bV = bR
		goto i
	}
	goto bz
bA:
	a1 = av + 4
	dR = base.B2i32(a1 != 49288)
	if a1 != 49288 {
		bQ = dR
		av = a1
		goto bv
	}
	goto h
at:
	d3 = *(*int32)(unsafe.Add(a, uint32(c+76)))
	ax = d3
	goto au
av:
	m.StepsLeft = b - 1
	Fn5591(m, d, ax)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		g = c
		h = ax
		i = r
		j = s
		k = I
		l = t
		n = u
		o = 9
		goto a
	}
	goto aw
ax:
	d7 = *(*int32)(unsafe.Add(a, uint32(c+68)))
	ay = d7
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5591(m, d, ay)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		g = c
		h = ay
		i = r
		j = s
		k = I
		l = t
		n = u
		o = 10
		goto a
	}
	goto aA
aB:
	bW = *(*int32)(unsafe.Add(a, uint32(c+48)))
	az = base.B2i32(bW == 0)
	D = bW
	goto aC
aD:
	bX = eb
	goto aE
aF:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 11) != 0 {
		goto bF
	}
bG:
	goto aG
bF:
	m.StepsLeft = b - 1
	Fn9907(m, D, 4973, d)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		g = c
		h = az
		i = r
		j = s
		k = D
		l = t
		n = u
		o = 11
		goto a
	}
	goto bG
aH:
	ef = *(*int32)(unsafe.Add(a, uint32(c+52)))
	aA = ef
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5591(m, d, aA)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		g = c
		h = aA
		i = r
		j = s
		k = D
		l = t
		n = u
		o = 12
		goto a
	}
	goto aK
aL:
	ej = *(*int32)(unsafe.Add(a, uint32(c+56)))
	aB = ej
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5591(m, d, aB)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		g = c
		h = aB
		i = r
		j = s
		k = D
		l = t
		n = u
		o = 13
		goto a
	}
	goto aO
aP:
	en = *(*int32)(unsafe.Add(a, uint32(c+88)))
	aC = en
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5591(m, d, aC)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		g = c
		h = aC
		i = r
		j = s
		k = D
		l = t
		n = u
		o = 14
		goto a
	}
	goto aS
aT:
	er = *(*int32)(unsafe.Add(a, uint32(c+60)))
	a2 = er
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5588(m, d, a2)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		g = a2
		h = aC
		i = r
		j = s
		k = D
		l = t
		n = u
		o = 15
		goto a
	}
	goto f
	goto f
}
func Fn12090(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, en, eo, ep, eq, er, h, es, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, d, aB, cy, O, cz, P, Q, R, S, T, eC, eD, eE, eF, eG int32
	var eH, eI, G, eJ, cA, eK, U, x, eL, H, aC, eM, I, eN, cB, p int32
	var cC, f, cD, cE, i, k, l, n, aD, J, cF, cG, eO, eP, eQ, K int32
	var V, e, o, eR, eS, L, eT, cH, eU, eV, aE, eW, q, aF, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, cI, e5, cJ, cK, e6, e7, cL, e8, e9, cM int32
	var fa, fb, cN, cO, fc, fd, fe, aG, ff, cP, fg, fh, fi, fj, fk, fl int32
	var fm, N, cQ, fn, cR, t, cS, fo, fp, cT, cU, r, W, cV, aH, fq int32
	var fr, cW, c, aI, aJ, aK, aL, X, cX, aM, cY, cZ, aN, c0, aO, aP int32
	var aQ, Y, c1, aR, c2, c3, aS, c4, fs, aT, aU, aV, aW, Z, c5, aX int32
	var c6, c7, aY, c8, aZ, a0, a1, aa, c9, a2, da, db, a3, dc, a4, a5 int32
	var a6, ab, dd, a7, de, df, a8, dg, a9, ba, bb, ac, dh, bc, di, dj int32
	var bd, dk, be, bf, bg, ad, dl, bh, dm, dn, bi, do, bj, bk, bl, ae int32
	var dp, bm, dq, dr, bn, ds, bo, bp, bq, af, dt, br, du, dv, bs, dw int32
	var bt, bu, bv, ag, dx, bw, dy, dz, bx, dA, by, bz, bA, ah, dB, bB int32
	var dC, dD, bC, dE, bD, bE, bF, ai, dF, bG, dG, dH, bH, dI, dJ, bI int32
	var bJ, bK, aj, dK, bL, dL, dM, bM, dN, bN, bO, bP, ak, dO, bQ, dP int32
	var dQ, bR, dR, bS, bT, bU, al, dS, bV, dT, dU, bW, dV, bX, bY, bZ int32
	var am, dW, b0, dX, dY, b1, dZ, b2, b3, b4, an, d0, b5, d1, d2, b6 int32
	var d3, b7, b8, b9, ca, ao, d4, cb, d5, d6, cc, d7, cd, ce, cf, ap int32
	var d8, cg, d9, ea, ch, eb, ci, cj, ck, aq, ec, cl, ed, ee, cm, ef int32
	var u, eg, ft, cn, eh, fu, s, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var fv, ei, fw, fx, fy, fz, fA, fB, fC, ej, fD, fE, fF, fG, fH, fI int32
	var fJ, ek, fK, fL, y, cx, fM, el, fN, fO, fP, fQ, fR, fS, fT, fU int32
	var em, fV, fW, fX, fY, fZ, f0, f1, z, v, A, w, B, C, D, E int32
	var F, f2, f3, f4, ar, as, at, au, av, aw, ax, ay, az, aA, f5, f6 int32
	var f7, f8, f9, ga, j, gb, gc, gd int32
	_ = fN
	g = 0
	en = m.G1
	if en == 2 {
		goto k
	}
	d = l0
	aB = g
	cy = g
	O = g
	cz = g
	P = g
	Q = g
	R = g
	S = g
	T = g
l:
	eC = m.G1
	if eC == 2 {
		goto m
	}
	G = g
n:
	eJ = m.G1
	if eJ == 0 {
		goto o
	}
	U = cy
	x = cz
p:
	eL = m.G1
	if eL == 0 {
		goto q
	}
	cC = aB
	f = U
	cD = O
	cE = x
	i = P
	k = R
	l = S
	n = T
r:
	aD = cC
	J = cD
	cF = cE
	cG = Q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = m.G1
	if eO == 0 {
		goto t
	}
	K = aD
	V = J
	e = cF
	o = cG
u:
	eR = m.G1
	if eR == 0 {
		goto v
	}
	L = V
w:
	eT = m.G1
	cH = 0
	if base.B2i32(eT == cH)|base.B2i32(G == cH) != 0 {
		goto x
	}
	aE = K
y:
	eW = m.G1
	if eW == 0 {
		t = aE
		cS = L
		goto z
	}
	q = aE
	aF = L
A:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(G == 1) != 0 {
		goto B
	}
	cR = q
C:
	t = cR
	cS = aF
z:
	fo = m.G1
	if fo == 0 {
		goto D
	}
	aH = cS
E:
	fq = m.G1
	if fq == 0 {
		goto F
	}
	co = t
	cp = f
	cq = aH
	cr = e
	cs = i
	ct = o
	cu = k
	cv = l
	cw = n
G:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(G == 2) != 0 {
		goto H
	}
I:
	f1 = m.G1
	if f1 == 0 {
		goto J
	}
	z = co
	v = cp
	A = cq
	w = cr
	B = cs
	C = ct
	D = cu
	E = cv
	F = cw
e:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(G == 3) != 0 {
		goto K
	}
b:
	f4 = m.G1
	if f4 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 40
	er = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(h)))
	et = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ex = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ey = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ez = *(*int32)(unsafe.Add(a, uint32(h)+36))
	eA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = es
	aB = eB
	cy = et
	O = eA
	cz = eu
	P = ev
	Q = ew
	R = ex
	S = ey
	T = ez
	goto l
g:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = aA
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = az
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 40
	m.StepsLeft = b
	return 0
m:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	G = eI
	goto n
o:
	cA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	U = base.B2i32(eK|32 != 112)
	x = cA
	goto p
q:
	if U != 0 {
		co = aB
		cp = U
		cq = O
		cr = x
		cs = P
		ct = Q
		cu = R
		cv = S
		cw = T
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aC = x + 1
	if uint32(aC) < uint32(H) {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aC
	m.StepsLeft = b
	return 0
O:
	I = x + 2
	*(*int32)(unsafe.Add(a, uint32(d+12))) = I
	if uint32(H) <= uint32(I) {
		p = I
		goto i
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if eN != 94 {
		p = I
		goto i
	}
	cB = x + 3
	*(*int32)(unsafe.Add(a, uint32(d+12))) = cB
	p = cB
i:
	if uint32(H) <= uint32(p) {
		z = H
		v = p
		A = O
		w = p
		B = P
		C = Q
		D = R
		E = S
		F = T
		goto e
	}
	cC = H
	f = p
	cD = p
	cE = p
	i = d + 12
	k = d + 61
	l = d + 40
	n = d + 16
	goto r
M:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if eM == 123 {
		goto O
	}
	goto N
t:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	K = aD - J
	V = base.B2i32(eQ != 1)
	e = J
	o = eP
	goto u
v:
	if V != 0 {
		q = K
		aF = V
		goto A
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l)))
	L = eS
	goto w
x:
	m.StepsLeft = b - 1
	eU = Fn11547(m, L, e, K)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		ar = K
		as = f
		at = L
		au = e
		av = i
		aw = o
		ax = k
		ay = l
		az = n
		aA = 0
		goto g
	}
	aE = eU
	goto y
B:
	eY = m.G1
	if eY == 2 {
		goto P
	}
	cI = 0
Q:
	e5 = m.G1
	cJ = 0
	if base.B2i32(e5 == cJ)&base.B2i32(cJ <= q) != 0 {
		goto R
	}
	ff = m.G1
	cP = 0
	if base.B2i32(ff == cP)|base.B2i32(cI == cP) != 0 {
		goto S
	}
T:
	fh = m.G1
	if fh == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cQ = 1
	fn = m.G1
	if fn == cQ {
		ar = q
		as = f
		at = aF
		au = e
		av = i
		aw = o
		ax = k
		ay = l
		az = n
		aA = cQ
		goto g
	}
	cR = N
	goto C
V:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	N = 0
	goto f
P:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	cI = e4
	goto Q
R:
	cK = 0
	if q == cK {
		aG = cK
		goto j
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+uint32(_consts[72]))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+uint32(_consts[73]))))
	if cL == 0 {
		goto W
	}
	if q == 1 {
		goto h
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+uint32(_consts[72]))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e9+cL<<4)+uint32(_consts[73]))))
	if cM == 0 {
		goto X
	}
	if q == 2 {
		goto h
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[72]))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(fb+cM<<4)+uint32(_consts[73]))))
	if cN == 0 {
		goto Y
	}
	if q == 3 {
		goto h
	}
	cO = 4
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc)+uint32(_consts[72]))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd+cN<<(uint(cO)%32))+uint32(_consts[73]))))
	if fe == 0 {
		aG = cO
		goto j
	}
h:
	aG = 0
j:
	N = aG
	goto f
W:
	N = 1
	goto f
X:
	N = 2
	goto f
Y:
	N = 3
	goto f
S:
	m.StepsLeft = b - 1
	Fn12441(m, 16952671, 16909586, 365, 16857049)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto V
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	fp = *(*int32)(unsafe.Add(a, uint32(i)))
	cT = 1
	if uint32(t) <= uint32(cT) {
		goto Z
	}
	cU = t
aa:
	r = fp + cU
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	switch o - 123 {
	case 0, 1:
		z = t
		v = f
		A = r
		w = e
		B = i
		C = o
		D = k
		E = l
		F = n
		goto e
	case 2:
		goto ab
	default:
	}
	if uint32(o-40) < 2 {
		z = t
		v = f
		A = r
		w = e
		B = i
		C = o
		D = k
		E = l
		F = n
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	cV = base.B2i32(uint32(W) <= uint32(r))
	if uint32(W) <= uint32(r) {
		z = W
		v = f
		A = r
		w = e
		B = i
		C = cV
		D = k
		E = l
		F = n
		goto e
	}
	aD = W
	J = r
	cF = e
	cG = cV
	goto s
Z:
	cU = cT
	goto aa
ab:
	aH = r
	goto E
F:
	if f == e {
		z = t
		v = f
		A = aH
		w = e
		B = i
		C = o
		D = k
		E = l
		F = n
		goto e
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	cW = base.B2i32(fr == 94)
	c = f + cW
	aI = e - f
	switch aI - cW - 3 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	default:
	case 5:
		goto ag
	}
a:
	u = 1
d:
	eg = d + 44
	ft = *(*int32)(unsafe.Add(a, uint32(eg)))
	if ft == 0 {
		goto ah
	}
ai:
	cn = 1
	if u == 0 {
		s = cn
		goto c
	}
	eh = d + 52
	fu = *(*int32)(unsafe.Add(a, uint32(eh)))
	if fu != 0 {
		s = cn
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d+56))) = aI
	*(*int32)(unsafe.Add(a, uint32(eh))) = f
	s = cn
c:
	m.StepsLeft = b
	return s
ag:
	b7 = 0
	b8 = c
	b9 = 16910813
	ca = 7
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if uint32((ao-65)&255) < 26 {
		goto ak
	}
	d4 = ao
al:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if uint32((cb-65)&255) < 26 {
		goto am
	}
	d5 = cb
an:
	d6 = d4 - d5
	if d6 != 0 {
		d7 = d6
		goto ao
	}
	if ao == 0 {
		goto ap
	}
	cc = 1
	if ca != 0 {
		b8 = b8 + cc
		b9 = b9 + cc
		ca = ca - cc
		goto aj
	}
ap:
	d7 = 0
ao:
	if d7 == 0 {
		u = b7
		goto d
	}
	cd = c
	ce = 16910804
	cf = 7
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if uint32((ap-65)&255) < 26 {
		goto ar
	}
	d8 = ap
as:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if uint32((cg-65)&255) < 26 {
		goto at
	}
	d9 = cg
au:
	ea = d8 - d9
	if ea != 0 {
		eb = ea
		goto av
	}
	if ap == 0 {
		goto aw
	}
	ch = 1
	if cf != 0 {
		cd = cd + ch
		ce = ce + ch
		cf = cf - ch
		goto aq
	}
aw:
	eb = 0
av:
	if eb == 0 {
		u = b7
		goto d
	}
	ci = c
	cj = 16908919
	ck = 7
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if uint32((aq-65)&255) < 26 {
		goto ay
	}
	ec = aq
az:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if uint32((cl-65)&255) < 26 {
		goto aA
	}
	ed = cl
aB:
	ee = ec - ed
	if ee != 0 {
		ef = ee
		goto aC
	}
	if aq == 0 {
		goto aD
	}
	cm = 1
	if ck != 0 {
		ci = ci + cm
		cj = cj + cm
		ck = ck - cm
		goto ax
	}
aD:
	ef = 0
aC:
	if ef == 0 {
		u = b7
		goto d
	}
	goto a
af:
	b2 = c
	b3 = 16794659
	b4 = 5
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if uint32((an-65)&255) < 26 {
		goto aF
	}
	d0 = an
aG:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if uint32((b5-65)&255) < 26 {
		goto aH
	}
	d1 = b5
aI:
	d2 = d0 - d1
	if d2 != 0 {
		d3 = d2
		goto aJ
	}
	if an == 0 {
		goto aK
	}
	b6 = 1
	if b4 != 0 {
		b2 = b2 + b6
		b3 = b3 + b6
		b4 = b4 - b6
		goto aE
	}
aK:
	d3 = 0
aJ:
	if d3 == 0 {
		goto b
	}
	goto a
ae:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch fs | 32 - 97 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aO
	default:
		goto a
	case 6:
		goto aP
	case 11:
		goto aQ
	case 15:
		goto aR
	case 18:
		goto aS
	case 20:
		goto aT
	}
ad:
	aO = c
	aP = 16892196
	aQ = 3
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if uint32((Y-65)&255) < 26 {
		goto aV
	}
	c1 = Y
aW:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if uint32((aR-65)&255) < 26 {
		goto aX
	}
	c2 = aR
aY:
	c3 = c1 - c2
	if c3 != 0 {
		c4 = c3
		goto aZ
	}
	if Y == 0 {
		goto a0
	}
	aS = 1
	if aQ != 0 {
		aO = aO + aS
		aP = aP + aS
		aQ = aQ - aS
		goto aU
	}
a0:
	c4 = 0
aZ:
	if c4 == 0 {
		goto b
	}
	goto a
ac:
	aJ = c
	aK = 16847730
	aL = 2
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if uint32((X-65)&255) < 26 {
		goto a2
	}
	cX = X
a3:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if uint32((aM-65)&255) < 26 {
		goto a4
	}
	cY = aM
a5:
	cZ = cX - cY
	if cZ != 0 {
		c0 = cZ
		goto a6
	}
	if X == 0 {
		goto a7
	}
	aN = 1
	if aL != 0 {
		aJ = aJ + aN
		aK = aK + aN
		aL = aL - aN
		goto a1
	}
a7:
	c0 = 0
a6:
	if c0 != 0 {
		goto a
	}
	u = 0
	goto d
a2:
	cX = X | 32
	goto a3
a4:
	cY = aM | 32
	goto a5
aV:
	c1 = Y | 32
	goto aW
aX:
	c2 = aR | 32
	goto aY
aT:
	bX = c
	bY = 16828427
	bZ = 4
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if uint32((am-65)&255) < 26 {
		goto a9
	}
	dW = am
ba:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if uint32((b0-65)&255) < 26 {
		goto bb
	}
	dX = b0
bc:
	dY = dW - dX
	if dY != 0 {
		dZ = dY
		goto bd
	}
	if am == 0 {
		goto be
	}
	b1 = 1
	if bZ != 0 {
		bX = bX + b1
		bY = bY + b1
		bZ = bZ - b1
		goto a8
	}
be:
	dZ = 0
bd:
	if dZ == 0 {
		goto b
	}
	goto a
aS:
	bS = c
	bT = 16891645
	bU = 4
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if uint32((al-65)&255) < 26 {
		goto bg
	}
	dS = al
bh:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if uint32((bV-65)&255) < 26 {
		goto bi
	}
	dT = bV
bj:
	dU = dS - dT
	if dU != 0 {
		dV = dU
		goto bk
	}
	if al == 0 {
		goto bl
	}
	bW = 1
	if bU != 0 {
		bS = bS + bW
		bT = bT + bW
		bU = bU - bW
		goto bf
	}
bl:
	dV = 0
bk:
	if dV == 0 {
		goto b
	}
	goto a
aR:
	dJ = 1
	bI = c
	bJ = 16788986
	bK = 4
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if uint32((aj-65)&255) < 26 {
		goto bn
	}
	dK = aj
bo:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if uint32((bL-65)&255) < 26 {
		goto bp
	}
	dL = bL
bq:
	dM = dK - dL
	if dM != 0 {
		dN = dM
		goto br
	}
	if aj == 0 {
		goto bs
	}
	bM = 1
	if bK != 0 {
		bI = bI + bM
		bJ = bJ + bM
		bK = bK - bM
		goto bm
	}
bs:
	dN = 0
br:
	if dN == 0 {
		s = dJ
		goto c
	}
	bN = c
	bO = 16797190
	bP = 4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if uint32((ak-65)&255) < 26 {
		goto bu
	}
	dO = ak
bv:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if uint32((bQ-65)&255) < 26 {
		goto bw
	}
	dP = bQ
bx:
	dQ = dO - dP
	if dQ != 0 {
		dR = dQ
		goto by
	}
	if ak == 0 {
		goto bz
	}
	bR = 1
	if bP != 0 {
		bN = bN + bR
		bO = bO + bR
		bP = bP - bR
		goto bt
	}
bz:
	dR = 0
by:
	if dR != 0 {
		goto a
	}
	s = dJ
	goto c
aQ:
	by = c
	bz = 16825900
	bA = 4
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if uint32((ah-65)&255) < 26 {
		goto bB
	}
	dB = ah
bC:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if uint32((bB-65)&255) < 26 {
		goto bD
	}
	dC = bB
bE:
	dD = dB - dC
	if dD != 0 {
		dE = dD
		goto bF
	}
	if ah == 0 {
		goto bG
	}
	bC = 1
	if bA != 0 {
		by = by + bC
		bz = bz + bC
		bA = bA - bC
		goto bA
	}
bG:
	dE = 0
bF:
	if dE == 0 {
		goto b
	}
	bD = c
	bE = 16845163
	bF = 4
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if uint32((ai-65)&255) < 26 {
		goto bI
	}
	dF = ai
bJ:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if uint32((bG-65)&255) < 26 {
		goto bK
	}
	dG = bG
bL:
	dH = dF - dG
	if dH != 0 {
		dI = dH
		goto bM
	}
	if ai == 0 {
		goto bN
	}
	bH = 1
	if bF != 0 {
		bD = bD + bH
		bE = bE + bH
		bF = bF - bH
		goto bH
	}
bN:
	dI = 0
bM:
	if dI != 0 {
		goto a
	}
	u = 0
	goto d
aP:
	bo = c
	bp = 16858357
	bq = 4
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if uint32((af-65)&255) < 26 {
		goto bP
	}
	dt = af
bQ:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if uint32((br-65)&255) < 26 {
		goto bR
	}
	du = br
bS:
	dv = dt - du
	if dv != 0 {
		dw = dv
		goto bT
	}
	if af == 0 {
		goto bU
	}
	bs = 1
	if bq != 0 {
		bo = bo + bs
		bp = bp + bs
		bq = bq - bs
		goto bO
	}
bU:
	dw = 0
bT:
	if dw == 0 {
		goto b
	}
	bt = c
	bu = 16853535
	bv = 4
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if uint32((ag-65)&255) < 26 {
		goto bW
	}
	dx = ag
bX:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if uint32((bw-65)&255) < 26 {
		goto bY
	}
	dy = bw
bZ:
	dz = dx - dy
	if dz != 0 {
		dA = dz
		goto b0
	}
	if ag == 0 {
		goto b1
	}
	bx = 1
	if bv != 0 {
		bt = bt + bx
		bu = bu + bx
		bv = bv - bx
		goto bV
	}
b1:
	dA = 0
b0:
	if dA != 0 {
		goto a
	}
	u = 0
	goto d
aO:
	bj = c
	bk = 16794660
	bl = 4
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if uint32((ae-65)&255) < 26 {
		goto b3
	}
	dp = ae
b4:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if uint32((bm-65)&255) < 26 {
		goto b5
	}
	dq = bm
b6:
	dr = dp - dq
	if dr != 0 {
		ds = dr
		goto b7
	}
	if ae == 0 {
		goto b8
	}
	bn = 1
	if bl != 0 {
		bj = bj + bn
		bk = bk + bn
		bl = bl - bn
		goto b2
	}
b8:
	ds = 0
b7:
	if ds == 0 {
		goto b
	}
	goto a
aN:
	be = c
	bf = 16849336
	bg = 4
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if uint32((ad-65)&255) < 26 {
		goto ca
	}
	dl = ad
cb:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if uint32((bh-65)&255) < 26 {
		goto cc
	}
	dm = bh
cd:
	dn = dl - dm
	if dn != 0 {
		do = dn
		goto ce
	}
	if ad == 0 {
		goto cf
	}
	bi = 1
	if bg != 0 {
		be = be + bi
		bf = bf + bi
		bg = bg - bi
		goto b9
	}
cf:
	do = 0
ce:
	if do == 0 {
		goto b
	}
	goto a
aM:
	a9 = c
	ba = 16853434
	bb = 4
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32((ac-65)&255) < 26 {
		goto ch
	}
	dh = ac
ci:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if uint32((bc-65)&255) < 26 {
		goto cj
	}
	di = bc
ck:
	dj = dh - di
	if dj != 0 {
		dk = dj
		goto cl
	}
	if ac == 0 {
		goto cm
	}
	bd = 1
	if bb != 0 {
		a9 = a9 + bd
		ba = ba + bd
		bb = bb - bd
		goto cg
	}
cm:
	dk = 0
cl:
	if dk == 0 {
		goto b
	}
	goto a
aL:
	aT = 1
	aU = c
	aV = 16847843
	aW = 4
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if uint32((Z-65)&255) < 26 {
		goto co
	}
	c5 = Z
cp:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if uint32((aX-65)&255) < 26 {
		goto cq
	}
	c6 = aX
cr:
	c7 = c5 - c6
	if c7 != 0 {
		c8 = c7
		goto cs
	}
	if Z == 0 {
		goto ct
	}
	aY = 1
	if aW != 0 {
		aU = aU + aY
		aV = aV + aY
		aW = aW - aY
		goto cn
	}
ct:
	c8 = 0
cs:
	if c8 == 0 {
		s = aT
		goto c
	}
	aZ = c
	a0 = 16911362
	a1 = 4
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if uint32((aa-65)&255) < 26 {
		goto cv
	}
	c9 = aa
cw:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if uint32((a2-65)&255) < 26 {
		goto cx
	}
	da = a2
cy:
	db = c9 - da
	if db != 0 {
		dc = db
		goto cz
	}
	if aa == 0 {
		goto cA
	}
	a3 = 1
	if a1 != 0 {
		aZ = aZ + a3
		a0 = a0 + a3
		a1 = a1 - a3
		goto cu
	}
cA:
	dc = 0
cz:
	if dc == 0 {
		s = aT
		goto c
	}
	a4 = c
	a5 = 16927970
	a6 = 4
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if uint32((ab-65)&255) < 26 {
		goto cC
	}
	dd = ab
cD:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if uint32((a7-65)&255) < 26 {
		goto cE
	}
	de = a7
cF:
	df = dd - de
	if df != 0 {
		dg = df
		goto cG
	}
	if ab == 0 {
		goto cH
	}
	a8 = 1
	if a6 != 0 {
		a4 = a4 + a8
		a5 = a5 + a8
		a6 = a6 - a8
		goto cB
	}
cH:
	dg = 0
cG:
	if dg != 0 {
		goto a
	}
	s = aT
	goto c
co:
	c5 = Z | 32
	goto cp
cq:
	c6 = aX | 32
	goto cr
cv:
	c9 = aa | 32
	goto cw
cx:
	da = a2 | 32
	goto cy
cC:
	dd = ab | 32
	goto cD
cE:
	de = a7 | 32
	goto cF
ch:
	dh = ac | 32
	goto ci
cj:
	di = bc | 32
	goto ck
ca:
	dl = ad | 32
	goto cb
cc:
	dm = bh | 32
	goto cd
b3:
	dp = ae | 32
	goto b4
b5:
	dq = bm | 32
	goto b6
bP:
	dt = af | 32
	goto bQ
bR:
	du = br | 32
	goto bS
bW:
	dx = ag | 32
	goto bX
bY:
	dy = bw | 32
	goto bZ
bB:
	dB = ah | 32
	goto bC
bD:
	dC = bB | 32
	goto bE
bI:
	dF = ai | 32
	goto bJ
bK:
	dG = bG | 32
	goto bL
bn:
	dK = aj | 32
	goto bo
bp:
	dL = bL | 32
	goto bq
bu:
	dO = ak | 32
	goto bv
bw:
	dP = bQ | 32
	goto bx
bg:
	dS = al | 32
	goto bh
bi:
	dT = bV | 32
	goto bj
a9:
	dW = am | 32
	goto ba
bb:
	dX = b0 | 32
	goto bc
aF:
	d0 = an | 32
	goto aG
aH:
	d1 = b5 | 32
	goto aI
ak:
	d4 = ao | 32
	goto al
am:
	d5 = cb | 32
	goto an
ar:
	d8 = ap | 32
	goto as
at:
	d9 = cg | 32
	goto au
ay:
	ec = aq | 32
	goto az
aA:
	ed = cl | 32
	goto aB
ah:
	*(*int32)(unsafe.Add(a, uint32(d+48))) = aI
	*(*int32)(unsafe.Add(a, uint32(eg))) = f
	goto ai
H:
	ei = 0
	fw = m.G1
	if fw == 2 {
		goto cI
	}
	ej = ei
cJ:
	fD = m.G1
	if fD == 2 {
		goto cK
	}
	ek = ei
cL:
	fK = m.G1
	if fK == 0 {
		goto cM
	}
	cx = ej
cN:
	fM = m.G1
	el = 0
	if base.B2i32(fM == el)|base.B2i32(ek == el) != 0 {
		goto cO
	}
cP:
	fP = m.G1
	if fP == 0 {
		goto cQ
	}
cR:
	f0 = m.G1
	if f0 == 1 {
		ar = co
		as = cp
		at = cq
		au = cr
		av = cs
		aw = ct
		ax = cu
		ay = cv
		az = cw
		aA = 2
		goto g
	}
	goto I
cI:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	ej = fC
	goto cJ
cS:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	em = 4
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + em
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = cx
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + em
	goto cR
cK:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	ek = fJ
	goto cL
cM:
	fL = m.G0
	y = fL - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1040
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 16876158
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 16909456
	*(*int32)(unsafe.Add(a, uint32(y))) = 16979833
	cx = y
	goto cN
cO:
	m.StepsLeft = b - 1
	fN = Fn12531(m, 20085344, 17012581, cx)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		goto cS
	}
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn12384(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn12078(m, d, v, w, 19498176)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		ar = z
		as = v
		at = A
		au = w
		av = B
		aw = C
		ax = D
		ay = E
		az = F
		aA = 3
		goto g
	}
	goto b
L:
	m.StepsLeft = b
	return 1
}
func Fn12600(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var am, an, i, j, ao, ap, aq, ar, as, at, n, H, o, N, au, av int64
	var aw, ax, O, P, ba, bb, ay, Q, p, q, az, aA, aB, R, S, bc int64
	var bd, aC, T, U, aD, r, s, aE, V, W, aF, X, Y, be, bf, bg int64
	var bh, x, k, Z, I, aa, v, l, aG, aH, aI, ab, ac, bi, bj, ad int64
	var J, ae, e, f, K, aJ, af, ag, aK, ah, ai, bk, bl, bm, bn, aj int64
	var ak, aL, g, y, aM, aN, aO, aP, z, A, aQ, aR, c, d int64
	var bo, b, aS, aT, aU, aV, aW, bp, B, aX, aY, aZ, a0, bq, a1, C int32
	var t, a2, br, a3, D, al, u, a4, E, a5, a6, bs, w, h, a7, a8 int32
	var L, F, a9, G int32
	_, _, _, _ = bp, bq, br, bs
	am = 0
	bo = m.G0
	b = bo - 112
	m.G0 = b
	an = 9223372036854775807
	i = l4 & an
	aS = base.B2i32(l1 == am)
	j = l2 & an
	if j == am {
		goto m
	}
	aT = base.B2i32(uint64(j-9223090561878065152) < 9223653511831486464)
n:
	if aT == 0 {
		goto o
	}
p:
	aq = 9223090561878065152
	if j == aq {
		goto q
	}
	aV = base.B2i32(uint64(j) < uint64(aq))
r:
	if aV == 0 {
		goto s
	}
	ar = 9223090561878065152
	if i == ar {
		goto t
	}
	aW = base.B2i32(uint64(i) < uint64(ar))
u:
	if aW == 0 {
		goto v
	}
	if l1|(j^9223090561878065152) == 0 {
		goto w
	}
	if l3|(i^9223090561878065152) == 0 {
		c = l3
		d = l4
		goto a
	}
	if l1|j == 0 {
		goto x
	}
	if l3|i != 0 {
		goto d
	}
	c = l1
	d = l2
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 112
	return
d:
	if j == i {
		goto y
	}
	B = base.B2i32(uint64(j) < uint64(i))
z:
	if B != 0 {
		goto A
	}
	n = l1
B:
	if B != 0 {
		goto C
	}
	H = l2
D:
	o = H & 281474976710655
	if B != 0 {
		goto E
	}
	N = l4
F:
	au = 48
	aX = 32767
	aY = base.I32_wrap_i64(int64(uint64(N)>>(uint(au)%64))) & aX
	aZ = base.I32_wrap_i64(int64(uint64(H)>>(uint(au)%64))) & aX
	if aZ == 0 {
		goto G
	}
	ay = o
	t = aZ
	Q = n
H:
	if B != 0 {
		goto I
	}
	p = l3
J:
	q = N & 281474976710655
	if aY == 0 {
		goto K
	}
	aC = q
	T = p
	al = aY
L:
	U = 3
	aD = 61
	r = aC<<(uint(U)%64) | int64(uint64(T)>>(uint(aD)%64)) | 2251799813685248
	s = T << (uint(U) % 64)
	if t == al {
		x = r
		k = s
		goto e
	}
	u = t - al
	if 127 < uint32(u) {
		goto M
	}
	a4 = b - -64
	E = 128 - u
	if E&64 != 0 {
		goto N
	}
	if E == 0 {
		V = s
		W = r
		goto f
	}
	aE = base.I64_extend_i32_u(E)
	V = s << (uint(aE) % 64)
	W = r<<(uint(aE)%64) | int64(uint64(s)>>(uint(base.I64_extend_i32_u(64-E))%64))
f:
	*(*int64)(unsafe.Add(a, uint32(a4))) = V
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = W
	a5 = b + 48
	if u&64 != 0 {
		goto O
	}
	if u == 0 {
		X = s
		Y = r
		goto g
	}
	aF = base.I64_extend_i32_u(u)
	X = r<<(uint(base.I64_extend_i32_u(64-u))%64) | int64(uint64(s)>>(uint(aF)%64))
	Y = int64(uint64(r) >> (uint(aF) % 64))
g:
	*(*int64)(unsafe.Add(a, uint32(a5))) = X
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = Y
	be = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	x = bh
	k = be | base.I64_extend_i32_u(base.B2i32(bf|bg != 0))
e:
	Z = ay<<(uint(U)%64) | int64(uint64(Q)>>(uint(aD)%64)) | 2251799813685248
	I = Q << 3
	if l2^l4 < 0 {
		goto P
	}
	ad = k + I
	J = base.I64_extend_i32_u(base.B2i32(uint64(ad) < uint64(k))) + (x + Z)
	if J&4503599627370496 == 0 {
		e = ad
		f = J
		h = t
		goto b
	}
	ae = 1
	e = k&ae | (J<<63 | int64(uint64(ad)>>(uint(ae)%64)))
	f = int64(uint64(J) >> (uint(ae) % 64))
	h = t + 1
b:
	K = H & int64(-9223372036854775807-1)
	if 32767 <= h {
		goto Q
	}
	a7 = 0
	if a7 < h {
		goto R
	}
	a8 = b + 16
	L = h + 127
	if L&64 != 0 {
		goto S
	}
	if L == 0 {
		af = e
		ag = f
		goto h
	}
	aJ = base.I64_extend_i32_u(L)
	af = e << (uint(aJ) % 64)
	ag = f<<(uint(aJ)%64) | int64(uint64(e)>>(uint(base.I64_extend_i32_u(64-L))%64))
h:
	*(*int64)(unsafe.Add(a, uint32(a8))) = af
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = ag
	F = 1 - h
	if F&64 != 0 {
		goto T
	}
	if F == 0 {
		ah = e
		ai = f
		goto i
	}
	aK = base.I64_extend_i32_u(F)
	ah = f<<(uint(base.I64_extend_i32_u(64-F))%64) | int64(uint64(e)>>(uint(aK)%64))
	ai = int64(uint64(f) >> (uint(aK) % 64))
i:
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	bk = *(*int64)(unsafe.Add(a, uint32(b)))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aj = bk | base.I64_extend_i32_u(base.B2i32(bl|bm != 0))
	ak = bn
	a9 = a7
U:
	aL = 3
	g = ak<<61 | int64(uint64(aj)>>(uint(aL)%64))
	y = int64(uint64(ak)>>(uint(aL)%64))&281474976710655 | base.I64_extend_i32_u(a9)<<48 | K
	G = base.I32_wrap_i64(aj) & 7
	switch int32(0) {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
		z = g
		A = y
	}
c:
	if G == 0 {
		c = z
		d = A
		goto a
	}
	aQ = z
	aR = A
Y:
	c = aQ
	d = aR
	goto a
m:
	aT = aS
	goto n
o:
	ao = i - 9223090561878065152
	ap = -9223090561878065152
	if ao == ap {
		goto Z
	}
	aU = base.B2i32(uint64(ap) < uint64(ao))
aa:
	if aU != 0 {
		goto d
	}
	goto p
Z:
	aU = base.B2i32(l3 != 0)
	goto aa
q:
	aV = aS
	goto r
s:
	c = l1
	d = l2 | 140737488355328
	goto a
t:
	aW = base.B2i32(l3 == 0)
	goto u
v:
	c = l3
	d = l4 | 140737488355328
	goto a
w:
	bp = base.B2i32(l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0)
	if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0 {
		goto ab
	}
	as = l2
ac:
	if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0 {
		goto ad
	}
	at = l1
ae:
	c = at
	d = as
	goto a
ab:
	as = 9223231299366420480
	goto ac
ad:
	at = 0
	goto ae
x:
	if l3|i != 0 {
		c = l3
		d = l4
		goto a
	}
	c = l1 & l3
	d = l2 & l4
	goto a
y:
	B = base.B2i32(uint64(l1) < uint64(l3))
	goto z
A:
	n = l3
	goto B
C:
	H = l4
	goto D
E:
	N = l2
	goto F
G:
	a0 = b + 96
	bq = base.B2i32(o == 0)
	if o == 0 {
		goto af
	}
	av = o
ag:
	if o == 0 {
		goto ah
	}
	aw = 0
ai:
	a1 = base.I32_wrap_i64(base.I64_clz(av) + aw)
	C = a1 - 15
	if C&64 != 0 {
		goto aj
	}
	if C == 0 {
		O = n
		P = o
		goto j
	}
	ax = base.I64_extend_i32_u(C)
	O = n << (uint(ax) % 64)
	P = o<<(uint(ax)%64) | int64(uint64(n)>>(uint(base.I64_extend_i32_u(64-C))%64))
j:
	*(*int64)(unsafe.Add(a, uint32(a0))) = O
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = P
	ba = *(*int64)(unsafe.Add(a, uint32(b)+96))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ay = bb
	t = 16 - a1
	Q = ba
	goto H
af:
	av = n
	goto ag
ah:
	aw = 64
	goto ai
aj:
	O = 0
	P = n << (uint(base.I64_extend_i32_u(C+-64)) % 64)
	goto j
I:
	p = l1
	goto J
K:
	a2 = b + 80
	br = base.B2i32(q == 0)
	if q == 0 {
		goto ak
	}
	az = q
al:
	if q == 0 {
		goto am
	}
	aA = 0
an:
	a3 = base.I32_wrap_i64(base.I64_clz(az) + aA)
	D = a3 - 15
	if D&64 != 0 {
		goto ao
	}
	if D == 0 {
		R = p
		S = q
		goto k
	}
	aB = base.I64_extend_i32_u(D)
	R = p << (uint(aB) % 64)
	S = q<<(uint(aB)%64) | int64(uint64(p)>>(uint(base.I64_extend_i32_u(64-D))%64))
k:
	*(*int64)(unsafe.Add(a, uint32(a2))) = R
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = S
	bc = *(*int64)(unsafe.Add(a, uint32(b)+80))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aC = bd
	T = bc
	al = 16 - a3
	goto L
ak:
	az = p
	goto al
am:
	aA = 64
	goto an
ao:
	R = 0
	S = p << (uint(base.I64_extend_i32_u(D+-64)) % 64)
	goto k
M:
	x = 0
	k = 1
	goto e
N:
	V = 0
	W = s << (uint(base.I64_extend_i32_u(E+-64)) % 64)
	goto f
O:
	X = int64(uint64(r) >> (uint(base.I64_extend_i32_u(u+-64)) % 64))
	Y = 0
	goto g
P:
	aa = 0
	if k^I|(x^Z) == aa {
		c = aa
		d = aa
		goto a
	}
	v = I - k
	l = Z - x - base.I64_extend_i32_u(base.B2i32(uint64(I) < uint64(k)))
	if 2251799813685247 < uint64(l) {
		e = v
		f = l
		h = t
		goto b
	}
	a6 = b + 32
	bs = base.B2i32(l == 0)
	if l == 0 {
		goto ap
	}
	aG = l
aq:
	if l == 0 {
		goto ar
	}
	aH = 0
as:
	w = base.I32_wrap_i64(base.I64_clz(aG)|aH) - 12
	if w&64 != 0 {
		goto at
	}
	if w == 0 {
		ab = v
		ac = l
		goto l
	}
	aI = base.I64_extend_i32_u(w)
	ab = v << (uint(aI) % 64)
	ac = l<<(uint(aI)%64) | int64(uint64(v)>>(uint(base.I64_extend_i32_u(64-w))%64))
l:
	*(*int64)(unsafe.Add(a, uint32(a6))) = ab
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = ac
	bi = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	e = bj
	f = bi
	h = t - w
	goto b
ap:
	aG = v
	goto aq
ar:
	aH = 64
	goto as
at:
	ab = 0
	ac = v << (uint(base.I64_extend_i32_u(w+-64)) % 64)
	goto l
Q:
	c = 0
	d = K | 9223090561878065152
	goto a
R:
	aj = e
	ak = f
	a9 = h
	goto U
S:
	af = 0
	ag = e << (uint(base.I64_extend_i32_u(h+63)) % 64)
	goto h
T:
	ah = int64(uint64(f) >> (uint(base.I64_extend_i32_u(F+-64)) % 64))
	ai = 0
	goto i
X:
	aP = g + base.I64_extend_i32_u(base.B2i32(K == 0)&base.B2i32(G != 0))
	z = aP
	A = y + base.I64_extend_i32_u(base.B2i32(uint64(aP) < uint64(g)))
	goto c
W:
	aO = g + base.I64_extend_i32_u(base.B2i32(G != 0)&base.B2i32(K != 0))
	z = aO
	A = y + base.I64_extend_i32_u(base.B2i32(uint64(aO) < uint64(g)))
	goto c
V:
	if G == 4 {
		aN = g + g&1
		aQ = aN
		aR = y + base.I64_extend_i32_u(base.B2i32(uint64(aN) < uint64(g)))
		goto Y
	}
	aM = g + base.I64_extend_i32_u(base.B2i32(4 < uint32(G)))
	z = aM
	A = y + base.I64_extend_i32_u(base.B2i32(uint64(aM) < uint64(g)))
	goto c
}
