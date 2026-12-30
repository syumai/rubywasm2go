package p106

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p96"
	"math"
	"unsafe"
)

func Fn55(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, bX, bY, bZ, b0, b1, D, b2, b3, b4, b5, ap, aq, a8, E, b6 int32
	var b7, b8, b9, ca, cb, cc, c, cd, ce, n, t, F, o, cf, a9, cg int32
	var ch, G, ci, cj, ba, ck, ar, cl, cm, cn, H, j, I, co, cp, cq int32
	var p, cr, bb, as, at, cs, l, ct, au, cu, cv, cw, cx, cy, av, cz int32
	var cA, cB, J, bc, bd, cC, cD, cE, cF, cG, cH, cI, be, cJ, cK, aw int32
	var bf, ax, ay, cL, bg, cM, cN, bh, cO, cP, cQ, cR, cS, cT, cU, az int32
	var cV, cW, cX, bi, cY, r, cZ, bj, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var u, c8, c9, da, v, db, dc, dd, h, de, df, dg, K, dh, di, k int32
	var dj, dk, dl, dm, dn, do, aA, dp, dq, dr, aB, aC, L, ds, dt, du int32
	var dv, dw, dx, dy, aD, dz, bk, dA, dB, N, dC, bl, dD, dE, bm, bn int32
	var dF, dG, dH, dI, dJ, dK, aE, dL, dM, dN, bo, dO, O, dP, dQ, dR int32
	var dS, dT, s, dU, bp, dV, dW, dX, dY, dZ, d0, d1, i, d2, d3, d4 int32
	var d5, d6, d7, d8, aF, d9, bq, ea, eb, ec, w, br, P, bs, ed, bt int32
	var ee, ef, eg, bu, eh, ei, bv, ej, ek, el, em, en, bw, eo, ep, eq int32
	var er, es, et, eu, bx, ev, ew, ex, ey, ez, Q, eA, eB, eC, eD, R int32
	var x, aG, aH, eE, eF, eG, eH, eI, eJ, eK, S, eL, by, bz, eM, eN int32
	var T, eO, eP, bA, eQ, aI, eR, bB, eS, aJ, aK, aL, eT, eU, eV, eW int32
	var eX, eY, U, eZ, e0, e1, e2, e3, bC, e4, e5, e6, e7, e8, V, e9 int32
	var fa, fb, fc, W, y, aM, aN, fd, fe, ff, fg, fh, fi, fj, X, fk int32
	var bD, bE, fl, fm, Y, fn, fo, bF, fp, aO, fq, bG, fr, aP, aQ, aR int32
	var fs, ft, fu, fv, fw, fx, Z, fy, fz, fA, fB, fC, q, fD, fE, fF int32
	var fG, fH, fI, aa, fJ, fK, fL, fM, ab, z, aS, aT, fN, fO, fP, fQ int32
	var fR, fS, fT, ac, fU, bH, bI, fV, fW, ad, fX, fY, bJ, fZ, aU, f0 int32
	var bK, f1, aV, aW, aX, f2, f3, f4, f5, f6, f7, ae, f8, f9, ga, gb int32
	var gc, bL, gd, ge, gf, gg, gh, af, gi, gj, gk, gl, ag, A, aY, aZ int32
	var gm, gn, gp, gq, gr, gs, gt, ah, gu, bM, bN, gv, gw, ai, gx, gy int32
	var bO, gz, a0, gA, bP, gB, a1, a2, a3, gC, gD, gE, gF, gG, gH, aj int32
	var gI, gJ, gK, gL, gM, gN, gO, B, C, gP, bQ, gQ, gR, gS, a4, gT int32
	var ak, gU, gV, gW, gX, gY, gZ, bR, g0, g1, al, a5, g2, g3, g4, g5 int32
	var g6, g7, g8, g9, bS, a6, bT, ha, hb, bU, hc, hd, he, hf, hg, hh int32
	var hi, bV, hj, hk, hl, bW, hm, a7, hn, ho, hp, am, hq, d, e, f int32
	var g, hr, hs, ht, hu, hv, hw, an, hx, hy, hz int32
	ao = 0
	bX = m.G1
	if bX == 2 {
		goto s
	}
	ap = l0
	aq = l1
	a8 = ao
	E = ao
t:
	b6 = m.G1
	if b6 == 2 {
		goto u
	}
	c = ao
v:
	cd = m.G1
	if cd == 0 {
		goto w
	}
	t = ap
	F = aq
	o = a8
x:
	cf = m.G1
	a9 = 0
	if base.B2i32(cf == a9)|base.B2i32(c == a9) != 0 {
		goto y
	}
z:
	ch = m.G1
	if ch != 0 {
		goto A
	}
	G = 0
B:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(c == 1) != 0 {
		goto C
	}
	ar = t
D:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	H = ar
	j = G
	I = E
F:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(c == 2) != 0 {
		goto G
	}
	p = H
H:
	cr = m.G1
	if cr == 0 {
		goto I
	}
	l = I
J:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(c == 3) != 0 {
		goto K
	}
	r = p
L:
	cZ = m.G1
	if r != 0 {
		goto M
	}
	bj = 1
N:
	if bj == 0 {
		am = j
		goto b
	}
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(c == 4) != 0 {
		goto O
	}
P:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(c == 5) != 0 {
		goto Q
	}
R:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(c == 6) != 0 {
		goto S
	}
T:
	c6 = m.G1
	if c6 == 0 {
		goto U
	}
	u = r
V:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(c == 7) != 0 {
		goto W
	}
	v = j
X:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(c == 8) != 0 {
		goto Y
	}
	h = u
Z:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(c == 9) != 0 {
		goto aa
	}
	K = v
ab:
	dh = m.G1
	if dh == 0 {
		goto ac
	}
	k = l
ad:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(c == 10) != 0 {
		goto ae
	}
	O = K
af:
	dP = m.G1
	if dP == 0 {
		goto ag
	}
ah:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(c == 11) != 0 {
		goto ai
	}
aj:
	dS = m.G1
	if dS == 0 {
		goto ak
	}
	s = O
al:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(c == 12) != 0 {
		goto am
	}
an:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(c == 13) != 0 {
		goto ao
	}
ap:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(c == 14) != 0 {
		goto aq
	}
ar:
	fC = m.G1
	if fC != 0 {
		goto as
	}
	q = 1
at:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(c == 15) != 0 {
		goto au
	}
av:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(c == 16) != 0 {
		goto aw
	}
ax:
	gM = m.G1
	if gM == 0 {
		goto ay
	}
	B = h
	C = k
az:
	gP = m.G1
	if B != 0 {
		goto aA
	}
	bQ = 1
aB:
	if bQ != 0 {
		goto aC
	}
	ak = B
aD:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(c == 18) != 0 {
		goto aE
	}
	a7 = ak
aF:
	hn = m.G1
	if hn == 0 {
		goto aG
	}
aH:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(c == 19) != 0 {
		goto aI
	}
aJ:
	am = q
b:
	hq = m.G1
	if hq == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 16
	b1 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ap = b2
	aq = b5
	a8 = b3
	E = b4
	goto t
a:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = g
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(an))) = d
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = f
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 16
	m.StepsLeft = b
	return 0
u:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	c = cc
	goto v
w:
	ce = m.G0
	n = ce - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ap
	*(*int32)(unsafe.Add(a, _consts[0])) = n + 4
	t = n + 12
	F = n + 8
	o = n
	goto x
y:
	m.StepsLeft = b - 1
	Fn8983(m, t, F)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		d = t
		e = F
		f = E
		g = 0
		goto a
	}
	goto z
A:
	G = F
	goto B
C:
	m.StepsLeft = b - 1
	cj = Fn5138(m)
	a = m.M
	b = m.StepsLeft
	ba = 1
	ck = m.G1
	if ck == ba {
		d = t
		e = G
		f = E
		g = ba
		goto a
	}
	ar = cj
	goto D
E:
	if ar != 0 {
		am = G
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	H = cn
	j = 0
	I = cm
	goto F
G:
	m.StepsLeft = b - 1
	cp = Fn5141(m, H, I)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		d = H
		e = j
		f = I
		g = 2
		goto a
	}
	p = cp
	goto H
I:
	switch p {
	case 0:
		goto aL
	default:
	case 6:
		as = 0
		goto h
	}
	bb = 1
	if p&bb == 0 {
		at = bb
		goto aM
	}
	as = p >> 1
h:
	if o != 0 {
		goto aN
	}
aO:
	at = 0
aM:
	cs = base.B2i32(at == 0)
	if at == 0 {
		am = j
		goto b
	}
	l = cs
	goto J
aL:
	as = 1
	goto h
aN:
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	goto aO
K:
	au = 0
	cu = m.G1
	if cu == 2 {
		goto aP
	}
	J = p
	bc = au
	bd = au
aQ:
	cC = m.G1
	if cC == 2 {
		goto aR
	}
	be = au
aS:
	cJ = m.G1
	if cJ == 0 {
		goto aT
	}
	ax = bc
	ay = bd
aU:
	cL = m.G1
	bg = 0
	if base.B2i32(cL == bg)|base.B2i32(be == bg) != 0 {
		goto aV
	}
	bh = J
aW:
	cO = m.G1
	if cO == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cY = m.G1
	if cY == 1 {
		d = p
		e = j
		f = l
		g = 3
		goto a
	}
	r = bi
	goto L
aP:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 12
	cy = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(av)))
	cA = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(av)+8))
	J = cz
	bc = cB
	bd = cA
	goto aQ
aY:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ax
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
	bi = 0
	goto i
aR:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	be = cI
	goto aS
aT:
	cK = m.G0
	aw = cK - 16
	m.G0 = aw
	m.StepsLeft = b - 1
	bf = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bf
	ax = bf
	ay = aw
	goto aU
aV:
	m.StepsLeft = b - 1
	cM = Fn5149(m, ax, J)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aY
	}
	bh = cM
	goto aW
aX:
	m.G0 = ay + 16
	bi = bh
	goto i
M:
	bj = cZ
	goto N
O:
	m.StepsLeft = b - 1
	Fn740(m)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		d = r
		e = j
		f = l
		g = 4
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1562(m)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		d = r
		e = j
		f = l
		g = 5
		goto a
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn68(m)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		d = r
		e = j
		f = l
		g = 6
		goto a
	}
	goto T
U:
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	u = c7
	goto V
W:
	m.StepsLeft = b - 1
	c9 = Fn9860(m, 16844618, 14)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		d = u
		e = j
		f = l
		g = 7
		goto a
	}
	v = c9
	goto X
Y:
	m.StepsLeft = b - 1
	dc = Fn4319(m, u, v)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		d = u
		e = v
		f = l
		g = 8
		goto a
	}
	h = dc
	goto Z
aa:
	m.StepsLeft = b - 1
	df = Fn9860(m, 16910799, 4)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		d = h
		e = v
		f = l
		g = 9
		goto a
	}
	K = df
	goto ab
ac:
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	k = di
	goto ad
ae:
	dk = m.G1
	if dk == 2 {
		goto aZ
	}
	aB = h
	aC = K
	L = k
a0:
	ds = m.G1
	if ds == 2 {
		goto a1
	}
	aD = 0
a2:
	dz = m.G1
	bk = 0
	if base.B2i32(dz == bk)|base.B2i32(aD == bk) != 0 {
		goto a3
	}
	N = L
a4:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(aD == 1) != 0 {
		goto a5
	}
a6:
	dE = m.G1
	if dE == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dO = m.G1
	if dO == 1 {
		d = h
		e = K
		f = k
		g = 10
		goto a
	}
	O = bo
	goto af
aZ:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(aA)))
	dq = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aB = dp
	aC = dq
	L = dr
	goto a0
k:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = bn
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bm
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	bo = 0
	goto j
a1:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aD = dy
	goto a2
a3:
	m.StepsLeft = b - 1
	dA = Fn4314(m, aB, aC, L)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		bm = L
		bn = 0
		goto k
	}
	N = dA
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn10974(m, N)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dD = m.G1
	if dD == bl {
		bm = N
		bn = bl
		goto k
	}
	goto a6
a7:
	bo = N
	goto j
ag:
	*(*int32)(unsafe.Add(a, _consts[2])) = O
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5644(m, 20085792)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		d = h
		e = O
		f = k
		g = 11
		goto a
	}
	goto aj
ak:
	dT = *(*int32)(unsafe.Add(a, _consts[2]))
	s = dT
	goto al
am:
	bp = 0
	dV = m.G1
	if dV == 2 {
		goto a8
	}
	i = s
a9:
	d2 = m.G1
	if d2 == 2 {
		goto ba
	}
	aF = bp
bb:
	d9 = m.G1
	if d9 != 0 {
		goto bc
	}
	bq = base.B2i32(i == 0)
bd:
	ea = m.G1
	if ea == 0 {
		goto be
	}
bf:
	ed = m.G1
	bt = 0
	if base.B2i32(ed == bt)|base.B2i32(aF == bt) != 0 {
		goto bg
	}
bh:
	ef = m.G1
	if ef == 0 {
		goto l
	}
c:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(aF == 1) != 0 {
		goto bi
	}
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
l:
	et = m.G1
	if et == 1 {
		d = h
		e = s
		f = k
		g = 12
		goto a
	}
	goto an
a8:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	i = d1
	goto a9
m:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bv
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bw = 4
	*(*int32)(unsafe.Add(a, uint32(el))) = en + bw
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = i
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + bw
	goto l
ba:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	aF = d8
	goto bb
bc:
	bq = bp
	goto bd
be:
	if bq != 0 {
		goto c
	}
	if i&3 != 0 {
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(i)))
	if eb&31 != 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i+68))) = -1
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	w = ec
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = w | 131072
	if w != br {
		goto bm
	}
bn:
	goto bf
bm:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == P {
		goto bo
	}
	bs = P
bp:
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if w != P {
		w = P
		goto bl
	}
	goto bn
bo:
	bs = br
	goto bp
bg:
	m.StepsLeft = b - 1
	Fn4283(m, i, 4927, -1)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		bv = 0
		goto m
	}
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn4962(m, i, 2)
	a = m.M
	b = m.StepsLeft
	bu = 1
	eh = m.G1
	if eh == bu {
		bv = bu
		goto m
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bx = 2
	ev = m.G1
	if ev == bx {
		goto bq
	}
	R = h
	x = 16850208
	aG = bx
	aH = 4
br:
	eE = m.G1
	if eE == 2 {
		goto bs
	}
	S = 0
bt:
	eL = m.G1
	by = 0
	if base.B2i32(eL == by)|base.B2i32(S == by) != 0 {
		goto bu
	}
	T = R
bv:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(S == 1) != 0 {
		goto bw
	}
	aI = x
bx:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(S == 2) != 0 {
		goto by
	}
n:
	e2 = m.G1
	if e2 == 1 {
		d = h
		e = s
		f = k
		g = 13
		goto a
	}
	goto ap
bq:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 16
	ez = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(Q)))
	eB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = eA
	x = eB
	aG = eC
	aH = eD
	goto br
d:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = aL
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aJ
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aH
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 16
	goto n
bs:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	S = eK
	goto bt
bu:
	bz = 0
	m.StepsLeft = b - 1
	eM = Fn4325(m, R, bz, 10)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		aJ = R
		aK = x
		aL = bz
		goto d
	}
	T = eM
	goto bv
bw:
	m.StepsLeft = b - 1
	eP = Fn9861(m, x)
	a = m.M
	b = m.StepsLeft
	bA = 1
	eQ = m.G1
	if eQ == bA {
		aJ = T
		aK = x
		aL = bA
		goto d
	}
	aI = eP
	goto bx
by:
	bB = 1
	m.StepsLeft = b - 1
	Fn10817(m, T, aI, aG, aH, bB)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == bB {
		aJ = T
		aK = aI
		aL = 2
		goto d
	}
	goto n
aq:
	bC = 3
	e4 = m.G1
	if e4 == 2 {
		goto bz
	}
	W = h
	y = 16834269
	aM = bC
	aN = bC
bA:
	fd = m.G1
	if fd == 2 {
		goto bB
	}
	X = 0
bC:
	fk = m.G1
	bD = 0
	if base.B2i32(fk == bD)|base.B2i32(X == bD) != 0 {
		goto bD
	}
	Y = W
bE:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(X == 1) != 0 {
		goto bF
	}
	aO = y
bG:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(X == 2) != 0 {
		goto bH
	}
o:
	fB = m.G1
	if fB == 1 {
		d = h
		e = s
		f = k
		g = 14
		goto a
	}
	goto ar
bz:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 16
	e8 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(V)))
	fa = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = e9
	y = fa
	aM = fb
	aN = fc
	goto bA
e:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = aR
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aN
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 16
	goto o
bB:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	X = fj
	goto bC
bD:
	bE = 0
	m.StepsLeft = b - 1
	fl = Fn4325(m, W, bE, 10)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		aP = W
		aQ = y
		aR = bE
		goto e
	}
	Y = fl
	goto bE
bF:
	m.StepsLeft = b - 1
	fo = Fn9861(m, y)
	a = m.M
	b = m.StepsLeft
	bF = 1
	fp = m.G1
	if fp == bF {
		aP = Y
		aQ = y
		aR = bF
		goto e
	}
	aO = fo
	goto bG
bH:
	bG = 1
	m.StepsLeft = b - 1
	Fn10817(m, Y, aO, aM, aN, bG)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == bG {
		aP = Y
		aQ = aO
		aR = 2
		goto e
	}
	goto o
as:
	q = s
	goto at
au:
	fE = m.G1
	if fE == 2 {
		goto bI
	}
	ab = h
	z = 16863630
	aS = 4
	aT = 1
bJ:
	fN = m.G1
	if fN == 2 {
		goto bK
	}
	ac = 0
bL:
	fU = m.G1
	bH = 0
	if base.B2i32(fU == bH)|base.B2i32(ac == bH) != 0 {
		goto bM
	}
	ad = ab
bN:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(ac == 1) != 0 {
		goto bO
	}
	aU = z
bP:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(ac == 2) != 0 {
		goto bQ
	}
p:
	gb = m.G1
	if gb == 1 {
		d = h
		e = q
		f = k
		g = 15
		goto a
	}
	goto av
bI:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 16
	fI = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	fK = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = fJ
	z = fK
	aS = fL
	aT = fM
	goto bJ
f:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = aX
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aV
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aT
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 16
	goto p
bK:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	ac = fT
	goto bL
bM:
	bI = 0
	m.StepsLeft = b - 1
	fV = Fn4325(m, ab, bI, 10)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		aV = ab
		aW = z
		aX = bI
		goto f
	}
	ad = fV
	goto bN
bO:
	m.StepsLeft = b - 1
	fY = Fn9861(m, z)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	fZ = m.G1
	if fZ == bJ {
		aV = ad
		aW = z
		aX = bJ
		goto f
	}
	aU = fY
	goto bP
bQ:
	bK = 1
	m.StepsLeft = b - 1
	Fn10817(m, ad, aU, aS, aT, bK)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == bK {
		aV = ad
		aW = aU
		aX = 2
		goto f
	}
	goto p
aw:
	bL = 2
	gd = m.G1
	if gd == bL {
		goto bR
	}
	ag = h
	A = 16891678
	aY = 5
	aZ = bL
bS:
	gm = m.G1
	if gm == 2 {
		goto bT
	}
	ah = 0
bU:
	gu = m.G1
	bM = 0
	if base.B2i32(gu == bM)|base.B2i32(ah == bM) != 0 {
		goto bV
	}
	ai = ag
bW:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(ah == 1) != 0 {
		goto bX
	}
	a0 = A
bY:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(ah == 2) != 0 {
		goto bZ
	}
q:
	gL = m.G1
	if gL == 1 {
		d = h
		e = q
		f = k
		g = 16
		goto a
	}
	goto ax
bR:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 16
	gh = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(af)))
	gj = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = gi
	A = gj
	aY = gk
	aZ = gl
	goto bS
g:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = a3
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a1
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aZ
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 16
	goto q
bT:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	ah = gt
	goto bU
bV:
	bN = 0
	m.StepsLeft = b - 1
	gv = Fn4325(m, ag, bN, 10)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		a1 = ag
		a2 = A
		a3 = bN
		goto g
	}
	ai = gv
	goto bW
bX:
	m.StepsLeft = b - 1
	gy = Fn9861(m, A)
	a = m.M
	b = m.StepsLeft
	bO = 1
	gz = m.G1
	if gz == bO {
		a1 = ai
		a2 = A
		a3 = bO
		goto g
	}
	a0 = gy
	goto bY
bZ:
	bP = 1
	m.StepsLeft = b - 1
	Fn10817(m, ai, a0, aY, aZ, bP)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == bP {
		a1 = ai
		a2 = a0
		a3 = 2
		goto g
	}
	goto q
ay:
	gN = *(*int32)(unsafe.Add(a, _consts[1]))
	gO = *(*int32)(unsafe.Add(a, _consts[3]))
	B = gO
	C = gN
	goto az
aA:
	bQ = gP
	goto aB
aC:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(c == 17) != 0 {
		goto b0
	}
	a4 = B
b1:
	gT = m.G1
	if gT == 0 {
		goto b2
	}
b3:
	ak = a4
	goto aD
b0:
	m.StepsLeft = b - 1
	gR = Fn9860(m, 16928732, 16)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		d = B
		e = q
		f = C
		g = 17
		goto a
	}
	a4 = gR
	goto b1
b2:
	*(*int32)(unsafe.Add(a, _consts[3])) = a4
	goto b3
aE:
	gV = m.G1
	if gV == 2 {
		goto b4
	}
	al = C
	a5 = ak
b5:
	g2 = m.G1
	g3 = m.G1
	if g3 == 2 {
		goto b6
	}
	bS = 0
b7:
	if base.B2i32(g2 == 0)|base.B2i32(bS == 0) != 0 {
		goto b8
	}
	bU = al
b9:
	hc = m.G1
	if hc == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hm = m.G1
	if hm == 1 {
		d = ak
		e = q
		f = C
		g = 18
		goto a
	}
	a7 = bW
	goto aF
b4:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 8
	gZ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(bR)))
	g1 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	al = g0
	a5 = g1
	goto b5
cb:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = a6
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = al
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = a5
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 8
	bW = 0
	goto r
b6:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	bS = g9
	goto b7
b8:
	a6 = 0
	bT = 1
	m.StepsLeft = b - 1
	ha = Fn10614(m, al, a5, a6, bT, a6)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == bT {
		goto cb
	}
	bU = ha
	goto b9
ca:
	bW = bU
	goto r
aG:
	*(*int32)(unsafe.Add(a, _consts[4])) = a7
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5644(m, 20085800)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		d = a7
		e = q
		f = C
		g = 19
		goto a
	}
	goto aJ
aK:
	m.G0 = o + 16
	m.StepsLeft = b
	return am
}
func Fn428(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a4, a5, a6, a7, a8, v, a9, ba, bb, bc, bd, be, f, aG, C int32
	var D, j, E, bf, bg, bh, bi, bj, bk, bl, i, bm, w, bn, bo, aH int32
	var aI, V, an, W, bp, F, aJ, ao, ap, aq, bq, aK, br, bs, ar, as int32
	var bt, aL, bu, at, bv, bw, X, Y, d, bx, au, by, bz, bA, bB, bC int32
	var G, bD, bE, bF, bG, bH, av, aw, Z, aM, aN, bI, bJ, bK, bL, bM int32
	var bN, bO, aO, bP, bQ, ax, aP, bR, bS, bT, ay, az, bU, aQ, bV, bW int32
	var aR, bX, bY, bZ, b0, b1, b2, b3, H, b4, b5, b6, aS, aT, b7, c int32
	var b8, aU, e, aa, k, x, b9, ca, l, cb, aV, aW, aA, ab, ac, cc int32
	var ad, aB, aC, cd, ce, cf, aX, cg, ch, ae, aY, y, I, ci, cj, g int32
	var ck, aZ, a0, aD, af, ag, cl, ah, aE, aF, cm, cn, co, a1, cp, cq int32
	var h, cr, z, J, K, L, N, O, cs, ct, cu, P, Q, A, R, S int32
	var T, cv, cw, cx, ai, aj, U, ak, al, am, cy, cz, cA, n, o, p int32
	var q, r, s, t, cB, cC, cD, cE, cF, cG, B, cH, cI, cJ int32
	var cK, cL, cM, a2, cN, cO, cP, a3 int64
	u = 0
	a4 = m.G1
	if a4 == 2 {
		goto f
	}
	f = l0
	aG = u
	C = u
	D = u
	j = u
	E = u
g:
	bf = m.G1
	if bf == 2 {
		goto h
	}
	i = u
i:
	bm = m.G1
	if bm != 0 {
		goto j
	}
	w = base.B2i32(f == 0)
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	V = w
	an = C
	W = D
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	ap = an
	aq = E
o:
	bq = m.G1
	aK = 0
	if base.B2i32(bq == aK)|base.B2i32(i == aK) != 0 {
		goto p
	}
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	ar = ap
	as = aq
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	X = f
	Y = V
	d = W
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	c = ar
w:
	b8 = m.G1
	if b8 == 0 {
		goto x
	}
	e = X
	aa = Y
	k = j
	x = as
y:
	b9 = m.G1
	if b9 == 0 {
		goto z
	}
	aA = aa
	ab = k
	ac = x
A:
	cc = m.G1
	if cc == 0 {
		goto B
	}
	aC = aA
C:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
E:
	cf = m.G1
	if cf == 0 {
		goto F
	}
	aX = aC
G:
	cg = m.G1
	if cg == 0 {
		goto H
	}
	aY = aX
	y = ab
	I = ac
I:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	aD = aY
	af = y
	ag = I
K:
	cl = m.G1
	if cl == 0 {
		goto L
	}
	aF = aD
M:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
O:
	co = m.G1
	if co == 0 {
		goto P
	}
	a1 = aF
Q:
	cp = m.G1
	if cp == 0 {
		goto R
	}
	z = e
	J = a1
	K = c
	L = d
	N = af
	O = ag
b:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 4) != 0 {
		goto S
	}
T:
	cu = m.G1
	if cu == 0 {
		goto U
	}
	P = z
	Q = J
	A = K
	R = L
	S = N
	T = O
c:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 5) != 0 {
		goto V
	}
W:
	cx = m.G1
	if cx == 0 {
		goto X
	}
	ai = P
	aj = Q
	U = A
	ak = R
	al = S
	am = T
d:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 6) != 0 {
		goto Y
	}
Z:
	cA = m.G1
	if cA == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+20))
	be = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = a9
	aG = be
	C = ba
	D = bb
	j = bc
	E = bd
	goto g
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = t
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = s
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 24
	m.StepsLeft = b
	return 0
h:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	i = bl
	goto i
j:
	w = aG
	goto k
l:
	if w != 0 {
		z = f
		J = w
		K = C
		L = D
		N = j
		O = E
		goto b
	}
	if f&3 != 0 {
		z = f
		J = w
		K = C
		L = D
		N = j
		O = E
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo&31 != 12 {
		z = f
		J = w
		K = C
		L = D
		N = j
		O = E
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aI = aH & -2
	V = aH
	an = aI
	W = aI
	goto m
n:
	F = an
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = base.B2i32(F == 17210948)
	if F == 17210948 {
		ar = F
		as = aJ
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if ao != 0 {
		F = ao
		goto ab
	}
	ap = ao
	aq = aJ
	goto o
p:
	m.StepsLeft = b - 1
	Fn4999(m, W, 17210948)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		n = f
		o = V
		p = ap
		q = W
		r = j
		s = aq
		t = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aL = f + 20
	if V&1 == 0 {
		goto ac
	}
	at = aL
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(at)))
	bw = *(*int32)(unsafe.Add(a, _consts[5]))
	X = bw
	Y = bv
	d = at
	goto u
ac:
	bu = *(*int32)(unsafe.Add(a, uint32(aL)))
	at = bu
	goto ad
v:
	au = 0
	by = m.G1
	if by == 2 {
		goto ae
	}
	av = X
	aw = 36
	Z = 17210948
	aM = au
	aN = au
af:
	bI = m.G1
	if bI == 2 {
		goto ag
	}
	aO = au
ah:
	bP = m.G1
	if bP == 0 {
		goto ai
	}
	ay = aM
	az = aN
aj:
	bU = m.G1
	aQ = 0
	if base.B2i32(bU == aQ)|base.B2i32(aO == aQ) != 0 {
		goto ak
	}
	aR = Z
al:
	bX = m.G1
	if bX == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = 1
	b7 = m.G1
	if b7 == aT {
		n = X
		o = Y
		p = ar
		q = d
		r = j
		s = as
		t = aT
		goto a
	}
	c = aS
	goto w
ae:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(G)+16))
	av = bD
	aw = bE
	Z = bF
	aM = bH
	aN = bG
	goto af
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
	*(*int32)(unsafe.Add(a, uint32(H))) = av
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ay
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 20
	aS = 0
	goto e
ag:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aO = bO
	goto ah
ai:
	bQ = m.G0
	ax = bQ - 16
	m.G0 = ax
	m.StepsLeft = b - 1
	aP = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = aP
	bR = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+328)))
	ay = bT
	az = ax
	goto aj
ak:
	m.StepsLeft = b - 1
	bV = Fn5533(m, ay, av, aw, Z)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto an
	}
	aR = bV
	goto al
am:
	m.G0 = az + 16
	aS = aR
	goto e
x:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = c + 20
	aa = Y & 128
	k = aU & 1
	x = aU
	goto y
z:
	if aa != 0 {
		aY = aa
		y = k
		I = x
		goto I
	}
	if k == 0 {
		goto ao
	}
	l = e
ap:
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 5335732447000657921
	*(*int64)(unsafe.Add(a, uint32(l))) = 1
	if c == 0 {
		P = e
		Q = l
		A = c
		R = d
		S = k
		T = x
		goto c
	}
	if c&3 != 0 {
		P = e
		Q = l
		A = c
		R = d
		S = k
		T = x
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if cb&31 != 12 {
		P = e
		Q = l
		A = c
		R = d
		S = k
		T = x
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = aV & -2
	aA = aW
	ab = aV
	ac = aW
	goto A
ao:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	l = ca
	goto ap
B:
	ad = aA
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 17210948 {
		aX = ad
		goto G
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if aB != 0 {
		ad = aB
		goto aq
	}
	aC = aB
	goto C
D:
	m.StepsLeft = b - 1
	Fn4999(m, ac, 17210948)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		n = e
		o = aC
		p = c
		q = d
		r = ab
		s = ac
		t = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if ab&1 == 0 {
		goto ar
	}
	ae = e
as:
	cK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = cM
	m.StepsLeft = b
	return c
ar:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = ch
	goto as
J:
	if y == 0 {
		goto at
	}
	g = e
au:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 5335732447000657921
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a2
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(g))) = 131
	if c == 0 {
		ai = e
		aj = g
		U = c
		ak = d
		al = y
		am = I
		goto d
	}
	if c&3 != 0 {
		ai = e
		aj = g
		U = c
		ak = d
		al = y
		am = I
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if ck&31 != 12 {
		ai = e
		aj = g
		U = c
		ak = d
		al = y
		am = I
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = aZ & -2
	aD = a0
	af = aZ
	ag = a0
	goto K
at:
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	g = cj
	goto au
L:
	ah = aD
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 17210948 {
		a1 = ah
		goto Q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	if aE != 0 {
		ah = aE
		goto av
	}
	aF = aE
	goto M
N:
	m.StepsLeft = b - 1
	Fn4999(m, ag, 17210948)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		n = e
		o = aF
		p = c
		q = d
		r = af
		s = ag
		t = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if af&1 == 0 {
		goto aw
	}
	h = e
ax:
	cN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cP
	a3 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(h))) = a3
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(h))) = base.I32_wrap_i64(a3) | 10
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cr & 66977792
	m.StepsLeft = b
	return c
aw:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	h = cq
	goto ax
S:
	m.StepsLeft = b - 1
	Fn5000(m, z, 16872165)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		n = z
		o = J
		p = K
		q = L
		r = N
		s = O
		t = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn5000(m, A, 16872165)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		n = P
		o = Q
		p = A
		q = R
		r = S
		s = T
		t = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn5000(m, U, 16872165)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		n = ai
		o = aj
		p = U
		q = ak
		r = al
		s = am
		t = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aI, aJ, aK, aL, aM, n, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, E, S, w, T, U, ag, ah, V, ai, p, aX, aY, aZ, a0, a1 int32
	var a2, a3, e, a4, a5, aj, a6, x, f, y, a7, ak, a8, al, a9, ba int32
	var W, bb, F, bc, q, bd, X, be, bf, c, bg, G, bh, bi, z, bj int32
	var am, bk, bl, bm, Y, bn, H, bo, I, bp, an, bq, br, d, bs, bt int32
	var A, bu, ao, bv, bw, bx, Z, by, J, bz, K, bA, ap, bB, bC, r int32
	var bD, bE, B, bF, aq, bG, bH, bI, aa, bJ, s, bK, L, bL, bM, bN int32
	var bO, ar, N, bP, O, bQ, bR, bS, bT, as, v, bU, at, C, au, bV int32
	var av, bW, ab, bX, bY, bZ, b0, b1, ac, b2, b3, b4, D, aw, ax, b5 int32
	var b6, b7, b8, b9, ca, cb, ay, cc, az, cd, P, Q, ce, aA, ad, cf int32
	var cg, t, ch, ae, aB, ci, aC, aD, cj, ck, cl, cm, cn, co, af, cp int32
	var cq, cr, aE, cs, aF, R, ct, cu, cv, cw, cx, cy, cz, cA, aG, aH int32
	var cB, g, h, i, j, k, l, cC, cD, cE, cF, cG, cH, o, cI, cJ int32
	var cK int32
	_, _ = cv, cy
	u = 0
	aI = m.G1
	if aI == 2 {
		goto c
	}
	E = l0
	S = l1
	w = l2
	T = l3
	U = l4
	ag = u
	ah = u
	V = u
	ai = u
	p = u
d:
	aX = m.G1
	if aX == 2 {
		goto e
	}
	e = u
f:
	a4 = m.G1
	if a4 == 0 {
		goto g
	}
	x = ag
	f = ah
	y = ai
h:
	a7 = m.G1
	if y != 0 {
		goto i
	}
	ak = 1
j:
	if ak != 0 {
		goto k
	}
	F = y
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	q = V
n:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	c = F
p:
	bg = m.G1
	if bg != 0 {
		goto q
	}
	G = base.B2i32(c == 2)
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	z = x
t:
	bj = m.G1
	if z != 0 {
		goto u
	}
	am = 1
v:
	if am != 0 {
		goto w
	}
	H = z
x:
	bo = m.G1
	if bo == 0 {
		goto y
	}
	I = G
z:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	d = H
B:
	bs = m.G1
	if bs == 0 {
		goto C
	}
	A = I
D:
	bu = m.G1
	if A != 0 {
		goto E
	}
	ao = 1
F:
	if ao != 0 {
		goto G
	}
	J = A
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
	K = q
J:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
	r = J
L:
	bD = m.G1
	if bD == 0 {
		goto M
	}
	B = K
N:
	bF = m.G1
	if B != 0 {
		goto O
	}
	aq = 1
P:
	if aq != 0 {
		goto Q
	}
	s = B
R:
	bK = m.G1
	if bK != 0 {
		goto S
	}
	L = base.B2i32(r&1 == 0)
T:
	bL = m.G1
	if L|bL != 0 {
		goto U
	}
	N = r >> 1
V:
	bP = m.G1
	if bP != 0 {
		goto W
	}
	O = base.B2i32(d&1 == 0)
X:
	bQ = m.G1
	if O|bQ != 0 {
		goto Y
	}
	v = d >> 1
Z:
	bU = m.G1
	if bU != 0 {
		goto aa
	}
	at = N - v
	C = at
	au = base.B2i32(at+1073741824 < 0)
ab:
	bV = m.G1
	if au|bV == 0 {
		goto ac
	}
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 9) != 0 {
		goto ad
	}
	aF = C
ae:
	R = aF
af:
	ct = m.G1
	if ct == 0 {
		goto ag
	}
ah:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 10) != 0 {
		goto ai
	}
aj:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 11) != 0 {
		goto ak
	}
al:
	cA = m.G1
	if cA != 0 {
		goto am
	}
	aG = 1
an:
	aH = aG
ao:
	cB = m.G1
	if cB == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 40
	aM = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	E = aN
	S = aW
	w = aO
	T = aP
	U = aQ
	ag = aR
	ah = aS
	V = aT
	ai = aU
	p = aV
	goto d
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = l
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = k
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 40
	m.StepsLeft = b
	return 0
e:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	e = a3
	goto f
g:
	a5 = m.G0
	aj = a5 + -64
	m.G0 = aj
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	x = 0
	f = aj
	y = a6
	goto h
i:
	ak = a7
	goto j
k:
	a8 = m.G1
	al = 0
	if base.B2i32(a8 == al)|base.B2i32(e == al) != 0 {
		goto aq
	}
	W = y
ar:
	bb = m.G1
	if bb == 0 {
		goto as
	}
at:
	F = W
	goto l
aq:
	m.StepsLeft = b - 1
	a9 = Fn9860(m, 16858661, 5)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		g = w
		h = x
		i = V
		j = y
		k = p
		l = 0
		goto a
	}
	W = a9
	goto ar
as:
	*(*int32)(unsafe.Add(a, _consts[6])) = W
	goto at
m:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = E
	q = f + 48
	goto n
o:
	X = 1
	m.StepsLeft = b - 1
	be = Fn10737(m, w, F, X, q)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == X {
		g = w
		h = x
		i = q
		j = F
		k = p
		l = X
		goto a
	}
	c = be
	goto p
q:
	G = w
	goto r
s:
	if G != 0 {
		aH = x
		goto ao
	}
	bi = *(*int32)(unsafe.Add(a, _consts[7]))
	z = bi
	goto t
u:
	am = bj
	goto v
w:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 2) != 0 {
		goto au
	}
	Y = z
av:
	bn = m.G1
	if bn == 0 {
		goto aw
	}
ax:
	H = Y
	goto x
au:
	m.StepsLeft = b - 1
	bl = Fn9860(m, 16845499, 5)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		g = G
		h = z
		i = q
		j = c
		k = p
		l = 2
		goto a
	}
	Y = bl
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[7])) = Y
	goto ax
y:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 1
	I = f + 32
	goto z
A:
	an = 1
	m.StepsLeft = b - 1
	bq = Fn10737(m, c, H, an, I)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == an {
		g = I
		h = H
		i = q
		j = c
		k = p
		l = 3
		goto a
	}
	d = bq
	goto B
C:
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	A = bt
	goto D
E:
	ao = bu
	goto F
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 4) != 0 {
		goto ay
	}
	Z = A
az:
	by = m.G1
	if by == 0 {
		goto aA
	}
aB:
	J = Z
	goto H
ay:
	m.StepsLeft = b - 1
	bw = Fn9860(m, 16893927, 3)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		g = A
		h = d
		i = q
		j = c
		k = p
		l = 4
		goto a
	}
	Z = bw
	goto az
aA:
	*(*int32)(unsafe.Add(a, _consts[8])) = Z
	goto aB
I:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	K = f + 16
	goto J
K:
	ap = 1
	m.StepsLeft = b - 1
	bB = Fn10737(m, c, J, ap, K)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == ap {
		g = J
		h = d
		i = K
		j = c
		k = p
		l = 5
		goto a
	}
	r = bB
	goto L
M:
	bE = *(*int32)(unsafe.Add(a, _consts[9]))
	B = bE
	goto N
O:
	aq = bF
	goto P
Q:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 6) != 0 {
		goto aC
	}
	aa = B
aD:
	bJ = m.G1
	if bJ == 0 {
		goto aE
	}
aF:
	s = aa
	goto R
aC:
	m.StepsLeft = b - 1
	bH = Fn9860(m, 16943405, 3)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		g = r
		h = d
		i = B
		j = c
		k = p
		l = 6
		goto a
	}
	aa = bH
	goto aD
aE:
	*(*int32)(unsafe.Add(a, _consts[9])) = aa
	goto aF
S:
	L = p
	goto T
U:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 7) != 0 {
		goto aG
	}
	ar = r
aH:
	N = ar
	goto V
aG:
	m.StepsLeft = b - 1
	bN = Fn7322(m, r)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = r
		h = d
		i = s
		j = c
		k = L
		l = 7
		goto a
	}
	ar = bN
	goto aH
W:
	O = L
	goto X
Y:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 8) != 0 {
		goto aI
	}
	as = O
aJ:
	v = as
	goto Z
aI:
	m.StepsLeft = b - 1
	bS = Fn7322(m, d)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		g = N
		h = d
		i = s
		j = c
		k = O
		l = 8
		goto a
	}
	as = bS
	goto aJ
aa:
	C = N
	au = v
	goto ab
ac:
	av = 1
	R = C<<(uint(av)%32) | av
	goto af
ad:
	ab = 0
	bX = m.G1
	if bX == 2 {
		goto aK
	}
	D = C
	aw = ab
	ax = ab
aL:
	b5 = m.G1
	if b5 == 2 {
		goto aM
	}
	ay = ab
aN:
	cc = m.G1
	if cc == 0 {
		goto aO
	}
	P = aw
	Q = ax
aP:
	ce = m.G1
	aA = 0
	if base.B2i32(ce == aA)|base.B2i32(ay == aA) != 0 {
		goto aQ
	}
	t = P
aR:
	ch = m.G1
	if ch == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cs = m.G1
	if cs == 1 {
		g = C
		h = d
		i = s
		j = c
		k = v
		l = 9
		goto a
	}
	aF = aE
	goto ae
aK:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 12
	b1 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	D = b2
	aw = b3
	ax = b4
	goto aL
aT:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(af))) = D
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = Q
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	aE = 0
	goto b
aM:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ay = cb
	goto aN
aO:
	az = D >> 31
	cd = *(*int32)(unsafe.Add(a, _consts[10]))
	P = cd
	Q = az ^ D - az
	goto aP
aQ:
	ad = 1
	m.StepsLeft = b - 1
	cf = Fn4097(m, P, ad, ad)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == ad {
		goto aT
	}
	t = cf
	goto aR
aS:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if ae&16384 != 0 {
		goto aU
	}
	ci = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = Q
	aC = ae
	aD = 1
aV:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = aD
	if D < 0 {
		goto aW
	}
aX:
	aE = t
	goto b
aU:
	aB = ae&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	aC = aB
	aD = Q
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(t))) = aC & -8193
	goto aX
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	goto ah
ai:
	m.StepsLeft = b - 1
	cv = Fn10737(m, E, s, 3, f)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		g = R
		h = d
		i = s
		j = c
		k = v
		l = 10
		goto a
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	cy = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		g = R
		h = d
		i = s
		j = c
		k = v
		l = 11
		goto a
	}
	goto al
am:
	aG = d
	goto an
ap:
	m.G0 = f - -64
	m.StepsLeft = b
	return aH
}
func Fn514(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, eM, eN, eO, eP, eQ, z, eR, eS, eT, eU, eV, eW, eX, eY, s int32
	var ax, cS, bW, cT, aN, ay, Q, eZ, e0, e1, e2, e3, e4, e5, g, e6 int32
	var cU, cV, bX, az, e7, cW, bY, e8, e9, fa, fb, fc, aO, fd, fe, ff int32
	var fg, u, c, cX, cY, fh, fi, fj, fk, fl, fm, fn, bZ, fo, cZ, R int32
	var D, fp, fq, b0, b1, S, fr, c0, c1, b2, c2, fs, b3, ft, b4, b5 int32
	var fu, fv, aP, aQ, b6, aR, fw, c3, fx, fy, c4, T, U, E, V, fz int32
	var c5, c6, c7, c8, fA, fB, b7, fC, c9, fD, fE, da, db, dc, dd, de int32
	var fF, fG, fH, fI, fJ, fK, aS, fL, fM, fN, df, fO, v, fP, F, fQ int32
	var dg, b8, fR, fS, fT, fU, fV, aT, fW, fX, fY, fZ, w, d, dh, di int32
	var f0, f1, f2, f3, f4, f5, f6, b9, f7, dj, W, G, f8, f9, ca, cb int32
	var X, ga, dk, dl, cc, dm, gb, cd, gc, ce, cf, gd, ge, aU, aV, cg int32
	var aW, gf, dn, gg, gh, do, Y, Z, H, aa, gi, dp, dq, dr, ds, gj int32
	var gk, ch, gl, dt, gm, gn, du, dv, dw, dx, dy, gp, gq, gr, gs, gt int32
	var gu, aX, gv, gw, gx, dz, dA, gy, h, gz, ci, gA, gB, gC, gD, gE int32
	var aY, gF, gG, gH, gI, x, e, dB, dC, gJ, gK, gL, gM, gN, gO, gP int32
	var cj, gQ, dD, ab, I, gR, gS, ck, cl, ac, gT, dE, dF, cm, dG, gU int32
	var cn, gV, co, cp, gW, gX, aZ, a0, cq, a1, gY, dH, gZ, g0, dI, ad int32
	var ae, J, af, g1, dJ, dK, dL, dM, g2, g3, cr, g4, dN, g5, g6, dO int32
	var dP, dQ, dR, dS, g7, g8, g9, ha, hb, hc, a2, hd, he, hf, dT, hg int32
	var q, hh, cs, hi, hj, hk, hl, hm, a3, hn, ho, hp, hq, y, f, dU int32
	var dV, hr, hs, ht, hu, hv, hw, hx, ct, hy, dW, ag, K, hz, hA, cu int32
	var cv, ah, hB, dX, dY, cw, dZ, hC, cx, hD, cy, cz, hE, hF, a4, a5 int32
	var cA, a6, hG, d0, hH, hI, d1, ai, aj, L, ak, hJ, d2, d3, d4, d5 int32
	var hK, hL, cB, hM, d6, hN, hO, d7, d8, d9, ea, eb, hP, hQ, hR, hS int32
	var hT, hU, a7, hV, hW, hX, ec, hY, r, hZ, h0, h1, ed, h2, al, h3 int32
	var am, aA, h4, ee, h5, ef, h6, h7, cC, h8, cD, h9, ia, A, ib, aB int32
	var ic, id, ie, ig, ih, an, ii, ij, ik, il, im, in, cE, ao, a8, eg int32
	var a9, ba, io, ip, iq, ir, is, it, iu, aC, iv, iw, bb, bc, N, ix int32
	var eh, iy, iz, ei, iA, iB, bd, iC, ej, iD, iE, cF, ek, iF, iG, el int32
	var em, iH, be, bf, bg, iI, iJ, iK, aD, iL, cG, iM, iN, bh, iO, iP int32
	var iQ, bi, iR, en, bj, bk, bl, bm, bn, iS, iT, iU, iV, iW, iX, ap int32
	var iY, iZ, i0, eo, i1, t, i2, i3, ep, i4, i5, bo, i6, i7, i8, eq int32
	var i9, ja, aE, jb, er, jc, jd, je, cH, jf, cI, jg, jh, aF, ji, aG int32
	var jj, jk, jl, jm, jn, aq, jo, jp, jq, jr, js, jt, cJ, ar, bp, es int32
	var bq, br, ju, jv, jw, jx, jy, jz, jA, aH, jB, jC, bs, bt, O, jD int32
	var et, jE, jF, eu, jG, jH, bu, jI, ev, jJ, jK, cK, ew, jL, jM, ex int32
	var ey, jN, bv, bw, bx, jO, jP, jQ, aI, jR, cL, jS, jT, by, jU, jV int32
	var jW, bz, jX, ez, bA, bB, bC, bD, bE, jY, jZ, j0, j1, j2, j3, as int32
	var j4, j5, j6, eA, j7, at, j8, j9, ka, eB, kb, kc, aJ, kd, eC, ke int32
	var kf, kg, cM, kh, cN, ki, kj, bF, kk, aK, kl, km, kn, ko, kp, au int32
	var kq, kr, ks, kt, ku, kv, cO, av, bG, eD, bH, bI, kw, kx, ky, kz int32
	var kA, kB, kC, aL, kD, kE, bJ, bK, P, kF, eE, kG, kH, eF, kI, kJ int32
	var bL, kK, eG, kL, kM, cP, eH, kN, kO, eI, eJ, kP, bM, bN, bO, kQ int32
	var kR, kS, aM, kT, cQ, kU, kV, bP, kW, kX, kY, bQ, kZ, eK, bR, bS int32
	var bT, bU, bV, k0, k1, k2, k3, k4, k5, aw, k6, k7, k8, eL, k9, cR int32
	var la, lb, lc, ld, i, j, k, l, n, o, p, le, lf, lg, lh, li int32
	var lj, B, lk, ll, lm int32
	_ = lb
	C = 0
	eM = m.G1
	if eM == 2 {
		goto x
	}
	s = l0
	ax = l1
	cS = C
	bW = C
	cT = C
	aN = C
	ay = C
	Q = C
y:
	eZ = m.G1
	if eZ == 2 {
		goto z
	}
	g = C
A:
	e6 = m.G1
	if e6 == 0 {
		goto B
	}
	bX = cS
	az = cT
C:
	e7 = m.G1
	cW = 0
	if base.B2i32(e7 == cW)|base.B2i32(g == cW) != 0 {
		goto D
	}
	v = bW
E:
	fP = m.G1
	if fP != 0 {
		goto F
	}
	F = v + 16
G:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	h = aN
I:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	q = ay
K:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
	r = Q
M:
	hZ = m.G1
	if hZ == 0 {
		goto N
	}
	am = s
	aA = F
O:
	h4 = m.G1
	if aA != 0 {
		goto P
	}
	ee = 1
Q:
	if ee != 0 {
		goto R
	}
	cD = aA
S:
	h9 = m.G1
	if h9 == 0 {
		goto T
	}
	A = cD
U:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
	t = v
W:
	i2 = m.G1
	if i2 == 0 {
		goto X
	}
Y:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
	bo = am
aa:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(g == 7) != 0 {
		goto ab
	}
	eq = bo
ac:
	i9 = m.G1
	if i9 == 0 {
		goto ad
	}
	aE = eq
ae:
	jb = m.G1
	if aE != 0 {
		goto af
	}
	er = 1
ag:
	if er != 0 {
		goto ah
	}
	cI = aE
ai:
	jg = m.G1
	if jg == 0 {
		goto aj
	}
	aF = cI
ak:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(g == 9) != 0 {
		goto al
	}
	at = A
am:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(g == 10) != 0 {
		goto an
	}
	eB = aF
ao:
	kb = m.G1
	if kb == 0 {
		goto ap
	}
	aJ = eB
aq:
	kd = m.G1
	if aJ != 0 {
		goto ar
	}
	eC = 1
as:
	if eC != 0 {
		goto at
	}
	cN = aJ
au:
	ki = m.G1
	if ki == 0 {
		goto av
	}
	bF = cN
aw:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(g == 12) != 0 {
		goto ax
	}
	cR = at
ay:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(g == 13) != 0 {
		goto az
	}
aA:
	ld = m.G1
	if ld == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 32
	eQ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(z)))
	eS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(z)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(z)+24))
	eX = *(*int32)(unsafe.Add(a, uint32(z)+28))
	eY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	s = eR
	ax = eY
	cS = eS
	bW = eT
	cT = eU
	aN = eV
	ay = eW
	Q = eX
	goto y
a:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = p
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = o
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 32
	m.StepsLeft = b
	return 0
z:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	g = e5
	goto A
B:
	cU = m.G0
	cV = cU - 16
	m.G0 = cV
	bX = cU
	az = cV
	goto C
D:
	bY = 0
	e8 = m.G1
	if e8 == 2 {
		goto aC
	}
	u = 1
	c = s
	cX = bY
	cY = bY
aD:
	fh = m.G1
	if fh == 2 {
		goto aE
	}
	bZ = bY
aF:
	fo = m.G1
	if fo == 0 {
		goto aG
	}
	R = cX
	D = cY
aH:
	fp = m.G1
	if fp == 0 {
		goto aI
	}
	aP = u
	aQ = c
	b6 = R
	aR = D
aJ:
	fw = m.G1
	c3 = 0
	if base.B2i32(fw == c3)|base.B2i32(bZ == c3) != 0 {
		goto aK
	}
	c4 = b6
aL:
	T = aP
	U = aQ
	E = c4
	V = aR
b:
	fz = m.G1
	if fz == 0 {
		goto aM
	}
	c5 = T
	c6 = U
	c7 = E
	c8 = V
aN:
	fA = m.G1
	if fA == 0 {
		goto aO
	}
	b7 = c5
aP:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(bZ == 1) != 0 {
		goto aQ
	}
aR:
	fE = m.G1
	if fE == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fO = m.G1
	if fO == 1 {
		i = s
		j = bX
		k = bW
		l = aN
		n = ay
		o = Q
		p = 0
		goto a
	}
	v = df
	goto E
aC:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 16
	fc = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(aO)))
	fe = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	u = fd
	c = fg
	cX = fe
	cY = ff
	goto aD
k:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = de
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = da
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = dd
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 16
	df = 0
	goto j
aE:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bZ = fn
	goto aF
aG:
	cZ = 2
	R = cZ
	D = base.B2i32(c == cZ)
	goto aH
aI:
	if D != 0 {
		T = u
		U = c
		E = R
		V = D
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if fq == 0 {
		c5 = u
		c6 = c
		c7 = R
		c8 = D
		goto aN
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if b0 <= u {
		T = u
		U = c
		E = R
		V = D
		goto b
	}
	if u < 0 {
		goto aT
	}
	S = u
aU:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fr&32 == 0 {
		goto aV
	}
	c2 = 2
	fs = *(*int32)(unsafe.Add(a, uint32(c+44)))
	b3 = *(*int32)(unsafe.Add(a, uint32(fs+S<<(uint(c2)%32))))
	if b3 == -1 {
		T = S
		U = c
		E = c2
		V = b3
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c+48)))
	b4 = b3
	b5 = ft
aW:
	fu = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fv = *(*int32)(unsafe.Add(a, uint32(b5+S<<2)))
	aP = fv - b4
	aQ = fu
	b6 = b5
	aR = b4
	goto aJ
aT:
	b1 = u + b0
	if b1 <= 0 {
		T = b1
		U = c
		E = R
		V = D
		goto b
	}
	S = b1
	goto aU
aV:
	c0 = 2
	c1 = c + 36
	b2 = *(*int32)(unsafe.Add(a, uint32(c1+S<<(uint(c0)%32))))
	if b2 == -1 {
		T = S
		U = c
		E = c0
		V = b2
		goto b
	}
	b4 = b2
	b5 = c1 + b0<<2
	goto aW
aK:
	m.StepsLeft = b - 1
	fx = Fn9504(m, aQ, aR, aP)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		da = aP
		db = aQ
		dc = b6
		dd = aR
		de = 0
		goto k
	}
	c4 = fx
	goto aL
aM:
	df = E
	goto j
aO:
	fB = *(*int32)(unsafe.Add(a, _consts[11]))
	b7 = fB
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn4959(m, b7, 16910744, 0)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	fD = m.G1
	if fD == c9 {
		da = b7
		db = c6
		dc = c7
		dd = c8
		de = c9
		goto k
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	F = bX
	goto G
H:
	dg = 2
	b8 = 0
	fR = m.G1
	if fR == dg {
		goto aX
	}
	w = dg
	d = s
	dh = b8
	di = b8
aY:
	f0 = m.G1
	if f0 == 2 {
		goto aZ
	}
	b9 = b8
a0:
	f7 = m.G1
	if f7 == 0 {
		goto a1
	}
	W = dh
	G = di
a2:
	f8 = m.G1
	if f8 == 0 {
		goto a3
	}
	aU = w
	aV = d
	cg = W
	aW = G
a4:
	gf = m.G1
	dn = 0
	if base.B2i32(gf == dn)|base.B2i32(b9 == dn) != 0 {
		goto a5
	}
	do = cg
a6:
	Y = aU
	Z = aV
	H = do
	aa = aW
c:
	gi = m.G1
	if gi == 0 {
		goto a7
	}
	dp = Y
	dq = Z
	dr = H
	ds = aa
a8:
	gj = m.G1
	if gj == 0 {
		goto a9
	}
	ch = dp
ba:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(b9 == 1) != 0 {
		goto bb
	}
bc:
	gn = m.G1
	if gn == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dA = 1
	gy = m.G1
	if gy == dA {
		i = s
		j = F
		k = v
		l = aN
		n = ay
		o = Q
		p = dA
		goto a
	}
	h = dz
	goto I
aX:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 16
	fV = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(aT)))
	fX = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	w = fW
	d = fZ
	dh = fX
	di = fY
	goto aY
m:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = dy
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = du
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = dx
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	dz = 0
	goto l
aZ:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	b9 = f6
	goto a0
a1:
	dj = 2
	W = dj
	G = base.B2i32(d == dj)
	goto a2
a3:
	if G != 0 {
		Y = w
		Z = d
		H = W
		aa = G
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if f9 == 0 {
		dp = w
		dq = d
		dr = W
		ds = G
		goto a8
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if ca <= w {
		Y = w
		Z = d
		H = W
		aa = G
		goto c
	}
	if w < 0 {
		goto be
	}
	X = w
bf:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ga&32 == 0 {
		goto bg
	}
	dm = 2
	gb = *(*int32)(unsafe.Add(a, uint32(d+44)))
	cd = *(*int32)(unsafe.Add(a, uint32(gb+X<<(uint(dm)%32))))
	if cd == -1 {
		Y = X
		Z = d
		H = dm
		aa = cd
		goto c
	}
	gc = *(*int32)(unsafe.Add(a, uint32(d+48)))
	ce = cd
	cf = gc
bh:
	gd = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ge = *(*int32)(unsafe.Add(a, uint32(cf+X<<2)))
	aU = ge - ce
	aV = gd
	cg = cf
	aW = ce
	goto a4
be:
	cb = w + ca
	if cb <= 0 {
		Y = cb
		Z = d
		H = W
		aa = G
		goto c
	}
	X = cb
	goto bf
bg:
	dk = 2
	dl = d + 36
	cc = *(*int32)(unsafe.Add(a, uint32(dl+X<<(uint(dk)%32))))
	if cc == -1 {
		Y = X
		Z = d
		H = dk
		aa = cc
		goto c
	}
	ce = cc
	cf = dl + ca<<2
	goto bh
a5:
	m.StepsLeft = b - 1
	gg = Fn9504(m, aV, aW, aU)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		du = aU
		dv = aV
		dw = cg
		dx = aW
		dy = 0
		goto m
	}
	do = gg
	goto a6
a7:
	dz = H
	goto l
a9:
	gk = *(*int32)(unsafe.Add(a, _consts[11]))
	ch = gk
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn4959(m, ch, 16910744, 0)
	a = m.M
	b = m.StepsLeft
	dt = 1
	gm = m.G1
	if gm == dt {
		du = ch
		dv = dq
		dw = dr
		dx = ds
		dy = dt
		goto m
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ci = 0
	gA = m.G1
	if gA == 2 {
		goto bi
	}
	x = 3
	e = s
	dB = ci
	dC = ci
bj:
	gJ = m.G1
	if gJ == 2 {
		goto bk
	}
	cj = ci
bl:
	gQ = m.G1
	if gQ == 0 {
		goto bm
	}
	ab = dB
	I = dC
bn:
	gR = m.G1
	if gR == 0 {
		goto bo
	}
	aZ = x
	a0 = e
	cq = ab
	a1 = I
bp:
	gY = m.G1
	dH = 0
	if base.B2i32(gY == dH)|base.B2i32(cj == dH) != 0 {
		goto bq
	}
	dI = cq
br:
	ad = aZ
	ae = a0
	J = dI
	af = a1
d:
	g1 = m.G1
	if g1 == 0 {
		goto bs
	}
	dJ = ad
	dK = ae
	dL = J
	dM = af
bt:
	g2 = m.G1
	if g2 == 0 {
		goto bu
	}
	cr = dJ
bv:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(cj == 1) != 0 {
		goto bw
	}
bx:
	g6 = m.G1
	if g6 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hg = m.G1
	if hg == 1 {
		i = s
		j = F
		k = v
		l = h
		n = ay
		o = Q
		p = 2
		goto a
	}
	q = dT
	goto K
bi:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 16
	gE = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(aY)))
	gG = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	x = gF
	e = gI
	dB = gG
	dC = gH
	goto bj
o:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = dS
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = dO
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = dR
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 16
	dT = 0
	goto n
bk:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	cj = gP
	goto bl
bm:
	dD = 2
	ab = dD
	I = base.B2i32(e == dD)
	goto bn
bo:
	if I != 0 {
		ad = x
		ae = e
		J = ab
		af = I
		goto d
	}
	gS = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if gS == 0 {
		dJ = x
		dK = e
		dL = ab
		dM = I
		goto bt
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if ck <= x {
		ad = x
		ae = e
		J = ab
		af = I
		goto d
	}
	if x < 0 {
		goto bz
	}
	ac = x
bA:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gT&32 == 0 {
		goto bB
	}
	dG = 2
	gU = *(*int32)(unsafe.Add(a, uint32(e+44)))
	cn = *(*int32)(unsafe.Add(a, uint32(gU+ac<<(uint(dG)%32))))
	if cn == -1 {
		ad = ac
		ae = e
		J = dG
		af = cn
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(e+48)))
	co = cn
	cp = gV
bC:
	gW = *(*int32)(unsafe.Add(a, uint32(e+12)))
	gX = *(*int32)(unsafe.Add(a, uint32(cp+ac<<2)))
	aZ = gX - co
	a0 = gW
	cq = cp
	a1 = co
	goto bp
bz:
	cl = x + ck
	if cl <= 0 {
		ad = cl
		ae = e
		J = ab
		af = I
		goto d
	}
	ac = cl
	goto bA
bB:
	dE = 2
	dF = e + 36
	cm = *(*int32)(unsafe.Add(a, uint32(dF+ac<<(uint(dE)%32))))
	if cm == -1 {
		ad = ac
		ae = e
		J = dE
		af = cm
		goto d
	}
	co = cm
	cp = dF + ck<<2
	goto bC
bq:
	m.StepsLeft = b - 1
	gZ = Fn9504(m, a0, a1, aZ)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		dO = aZ
		dP = a0
		dQ = cq
		dR = a1
		dS = 0
		goto o
	}
	dI = gZ
	goto br
bs:
	dT = J
	goto n
bu:
	g3 = *(*int32)(unsafe.Add(a, _consts[11]))
	cr = g3
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn4959(m, cr, 16910744, 0)
	a = m.M
	b = m.StepsLeft
	dN = 1
	g5 = m.G1
	if g5 == dN {
		dO = cr
		dP = dK
		dQ = dL
		dR = dM
		dS = dN
		goto o
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cs = 0
	hi = m.G1
	if hi == 2 {
		goto bD
	}
	y = 4
	f = s
	dU = cs
	dV = cs
bE:
	hr = m.G1
	if hr == 2 {
		goto bF
	}
	ct = cs
bG:
	hy = m.G1
	if hy == 0 {
		goto bH
	}
	ag = dU
	K = dV
bI:
	hz = m.G1
	if hz == 0 {
		goto bJ
	}
	a4 = y
	a5 = f
	cA = ag
	a6 = K
bK:
	hG = m.G1
	d0 = 0
	if base.B2i32(hG == d0)|base.B2i32(ct == d0) != 0 {
		goto bL
	}
	d1 = cA
bM:
	ai = a4
	aj = a5
	L = d1
	ak = a6
e:
	hJ = m.G1
	if hJ == 0 {
		goto bN
	}
	d2 = ai
	d3 = aj
	d4 = L
	d5 = ak
bO:
	hK = m.G1
	if hK == 0 {
		goto bP
	}
	cB = d2
bQ:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(ct == 1) != 0 {
		goto bR
	}
bS:
	hO = m.G1
	if hO == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hY = m.G1
	if hY == 1 {
		i = s
		j = F
		k = v
		l = h
		n = q
		o = Q
		p = 3
		goto a
	}
	r = ec
	goto M
bD:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 16
	hm = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(a3)))
	ho = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	y = hn
	f = hq
	dU = ho
	dV = hp
	goto bE
q:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = eb
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = d7
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = ea
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 16
	ec = 0
	goto p
bF:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	ct = hx
	goto bG
bH:
	dW = 2
	ag = dW
	K = base.B2i32(f == dW)
	goto bI
bJ:
	if K != 0 {
		ai = y
		aj = f
		L = ag
		ak = K
		goto e
	}
	hA = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if hA == 0 {
		d2 = y
		d3 = f
		d4 = ag
		d5 = K
		goto bO
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if cu <= y {
		ai = y
		aj = f
		L = ag
		ak = K
		goto e
	}
	if y < 0 {
		goto bU
	}
	ah = y
bV:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if hB&32 == 0 {
		goto bW
	}
	dZ = 2
	hC = *(*int32)(unsafe.Add(a, uint32(f+44)))
	cx = *(*int32)(unsafe.Add(a, uint32(hC+ah<<(uint(dZ)%32))))
	if cx == -1 {
		ai = ah
		aj = f
		L = dZ
		ak = cx
		goto e
	}
	hD = *(*int32)(unsafe.Add(a, uint32(f+48)))
	cy = cx
	cz = hD
bX:
	hE = *(*int32)(unsafe.Add(a, uint32(f+12)))
	hF = *(*int32)(unsafe.Add(a, uint32(cz+ah<<2)))
	a4 = hF - cy
	a5 = hE
	cA = cz
	a6 = cy
	goto bK
bU:
	cv = y + cu
	if cv <= 0 {
		ai = cv
		aj = f
		L = ag
		ak = K
		goto e
	}
	ah = cv
	goto bV
bW:
	dX = 2
	dY = f + 36
	cw = *(*int32)(unsafe.Add(a, uint32(dY+ah<<(uint(dX)%32))))
	if cw == -1 {
		ai = ah
		aj = f
		L = dX
		ak = cw
		goto e
	}
	cy = cw
	cz = dY + cu<<2
	goto bX
bL:
	m.StepsLeft = b - 1
	hH = Fn9504(m, a5, a6, a4)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		d7 = a4
		d8 = a5
		d9 = cA
		ea = a6
		eb = 0
		goto q
	}
	d1 = hH
	goto bM
bN:
	ec = L
	goto p
bP:
	hL = *(*int32)(unsafe.Add(a, _consts[11]))
	cB = hL
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn4959(m, cB, 16910744, 0)
	a = m.M
	b = m.StepsLeft
	d6 = 1
	hN = m.G1
	if hN == d6 {
		d7 = cB
		d8 = d3
		d9 = d4
		ea = d5
		eb = d6
		goto q
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if h0&32 != 0 {
		goto bY
	}
	ed = F
bZ:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	switch h2 - 72 {
	case 0, 32:
		goto b0
	default:
	case 5, 37:
		al = 3735
		goto f
	case 10, 42:
		goto b1
	case 11, 43:
		goto b2
	case 12, 44:
		goto b3
	}
	al = 1
f:
	h3 = *(*int32)(unsafe.Add(a, _consts[12]))
	am = al
	aA = h3
	goto O
b1:
	al = 4037
	goto f
b0:
	al = 3977
	goto f
b2:
	al = 3851
	goto f
b3:
	al = 3823
	goto f
bY:
	h1 = *(*int32)(unsafe.Add(a, uint32(F)))
	ed = h1
	goto bZ
P:
	ee = h4
	goto Q
R:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(g == 4) != 0 {
		goto b4
	}
	cC = aA
b5:
	h8 = m.G1
	if h8 == 0 {
		goto b6
	}
b7:
	cD = cC
	goto S
b4:
	ef = 4
	m.StepsLeft = b - 1
	h6 = Fn9860(m, 16832037, ef)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		i = am
		j = aA
		k = v
		l = h
		n = q
		o = r
		p = ef
		goto a
	}
	cC = h6
	goto b5
b6:
	*(*int32)(unsafe.Add(a, _consts[12])) = cC
	goto b7
T:
	m.StepsLeft = b - 1
	ia = Fn9868(m, cD)
	a = m.M
	b = m.StepsLeft
	A = ia
	goto U
V:
	aB = 0
	ic = m.G1
	if ic == 2 {
		goto b8
	}
	cE = h
	ao = 10
	a8 = aB
	eg = aB
	a9 = aB
	ba = aB
b9:
	io = m.G1
	if io == 2 {
		goto ca
	}
	aC = aB
cb:
	iv = m.G1
	if iv == 0 {
		goto cc
	}
	bc = cE
	N = eg
cd:
	ix = m.G1
	eh = 0
	if base.B2i32(ix == eh)|base.B2i32(aC == eh) != 0 {
		goto ce
	}
	ei = bc
cf:
	iA = m.G1
	if iA == 0 {
		goto cg
	}
	bd = ei
ch:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(aC == 1) != 0 {
		goto ci
	}
cj:
	iE = m.G1
	if iE == 0 {
		goto ck
	}
	be = bd
	bf = a9
	bg = ba
cl:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(aC == 2) != 0 {
		goto cm
	}
	aD = be
cn:
	iL = m.G1
	if iL != 0 {
		goto co
	}
	cG = base.B2i32(a8 == 0)
cp:
	iM = m.G1
	if iM == 0 {
		goto cq
	}
	bh = aD
cr:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(aC == 3) != 0 {
		goto cs
	}
ct:
	iQ = m.G1
	if iQ == 0 {
		goto cu
	}
	bi = bh
r:
	iR = m.G1
	if iR == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i1 = m.G1
	if i1 == 1 {
		i = am
		j = A
		k = v
		l = h
		n = q
		o = r
		p = 5
		goto a
	}
	t = eo
	goto W
b8:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 24
	ih = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(an)))
	ij = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(an)+12))
	il = *(*int32)(unsafe.Add(a, uint32(an)+16))
	im = *(*int32)(unsafe.Add(a, uint32(an)+20))
	in = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cE = ii
	ao = in
	a8 = ij
	eg = ik
	a9 = il
	ba = im
	goto b9
g:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = bn
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bj
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = bm
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 24
	eo = 0
	goto s
ca:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	aC = iu
	goto cb
cc:
	iw = m.G0
	bb = iw - 16
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = cE
	bc = bb + 12
	N = bb
	goto cd
ce:
	m.StepsLeft = b - 1
	iy = Fn9482(m, bc)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		bj = bc
		bk = ao
		bl = a9
		bm = ba
		bn = 0
		goto g
	}
	ei = iy
	goto cf
cg:
	iB = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bd = iB
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn9487(m, bd)
	a = m.M
	b = m.StepsLeft
	ej = 1
	iD = m.G1
	if iD == ej {
		bj = bd
		bk = ao
		bl = a9
		bm = ba
		bn = ej
		goto g
	}
	goto cj
ck:
	cF = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ek = cF + 16
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+1)))
	if iF&32 != 0 {
		goto cw
	}
	el = ek
cx:
	if a8 != 0 {
		goto cy
	}
	em = N + 8
cz:
	iH = *(*int32)(unsafe.Add(a, uint32(cF+12)))
	be = iH
	bf = el
	bg = em
	goto cl
cw:
	iG = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = iG
	goto cx
cy:
	em = 0
	goto cz
cm:
	m.StepsLeft = b - 1
	iJ = Fn4131(m, bf, be, bg, 0, ao, 7)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		bj = be
		bk = ao
		bl = bf
		bm = bg
		bn = 2
		goto g
	}
	aD = iJ
	goto cn
co:
	cG = ao
	goto cp
cq:
	if cG != 0 {
		bi = aD
		goto r
	}
	if aD != 2 {
		bi = aD
		goto r
	}
	iN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bh = iN
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn4138(m, bh)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		bj = bh
		bk = cG
		bl = bf
		bm = bg
		bn = 3
		goto g
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	m.G0 = N + 16
	if bi == 2 {
		goto cA
	}
	en = bi
cB:
	eo = en
	goto s
cA:
	en = 1
	goto cB
X:
	*(*int32)(unsafe.Add(a, uint32(az))) = am
	goto Y
Z:
	ep = 1
	m.StepsLeft = b - 1
	i4 = Fn10737(m, t, 43, ep, az)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == ep {
		i = am
		j = A
		k = t
		l = h
		n = q
		o = r
		p = 6
		goto a
	}
	bo = i4
	goto aa
ab:
	m.StepsLeft = b - 1
	i7 = Fn5910(m, ax, A, bo)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		i = bo
		j = A
		k = t
		l = h
		n = q
		o = r
		p = 7
		goto a
	}
	eq = i7
	goto ac
ad:
	ja = *(*int32)(unsafe.Add(a, _consts[13]))
	aE = ja
	goto ae
af:
	er = jb
	goto ag
ah:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(g == 8) != 0 {
		goto cC
	}
	cH = aE
cD:
	jf = m.G1
	if jf == 0 {
		goto cE
	}
cF:
	cI = cH
	goto ai
cC:
	m.StepsLeft = b - 1
	jd = Fn9860(m, 16838711, 3)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		i = aE
		j = A
		k = t
		l = h
		n = q
		o = r
		p = 8
		goto a
	}
	cH = jd
	goto cD
cE:
	*(*int32)(unsafe.Add(a, _consts[13])) = cH
	goto cF
aj:
	m.StepsLeft = b - 1
	jh = Fn9868(m, cI)
	a = m.M
	b = m.StepsLeft
	aF = jh
	goto ak
al:
	aG = 0
	jj = m.G1
	if jj == 2 {
		goto cG
	}
	cJ = q
	ar = 10
	bp = aG
	es = aG
	bq = aG
	br = aG
cH:
	ju = m.G1
	if ju == 2 {
		goto cI
	}
	aH = aG
cJ:
	jB = m.G1
	if jB == 0 {
		goto cK
	}
	bt = cJ
	O = es
cL:
	jD = m.G1
	et = 0
	if base.B2i32(jD == et)|base.B2i32(aH == et) != 0 {
		goto cM
	}
	eu = bt
cN:
	jG = m.G1
	if jG == 0 {
		goto cO
	}
	bu = eu
cP:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(aH == 1) != 0 {
		goto cQ
	}
cR:
	jK = m.G1
	if jK == 0 {
		goto cS
	}
	bv = bu
	bw = bq
	bx = br
cT:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(aH == 2) != 0 {
		goto cU
	}
	aI = bv
cV:
	jR = m.G1
	if jR != 0 {
		goto cW
	}
	cL = base.B2i32(bp == 0)
cX:
	jS = m.G1
	if jS == 0 {
		goto cY
	}
	by = aI
cZ:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(aH == 3) != 0 {
		goto c0
	}
c1:
	jW = m.G1
	if jW == 0 {
		goto c2
	}
	bz = by
t:
	jX = m.G1
	if jX == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	j7 = m.G1
	if j7 == 1 {
		i = aF
		j = A
		k = t
		l = h
		n = q
		o = r
		p = 9
		goto a
	}
	at = eA
	goto am
cG:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 24
	jn = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(jn)))
	jo = *(*int32)(unsafe.Add(a, uint32(aq)))
	jp = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	jq = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	jr = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	js = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	jt = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cJ = jo
	ar = jt
	bp = jp
	es = jq
	bq = jr
	br = js
	goto cH
h:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = bE
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bA
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = bD
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 24
	eA = 0
	goto u
cI:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	aH = jA
	goto cJ
cK:
	jC = m.G0
	bs = jC - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = cJ
	bt = bs + 12
	O = bs
	goto cL
cM:
	m.StepsLeft = b - 1
	jE = Fn9482(m, bt)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		bA = bt
		bB = ar
		bC = bq
		bD = br
		bE = 0
		goto h
	}
	eu = jE
	goto cN
cO:
	jH = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bu = jH
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn9487(m, bu)
	a = m.M
	b = m.StepsLeft
	ev = 1
	jJ = m.G1
	if jJ == ev {
		bA = bu
		bB = ar
		bC = bq
		bD = br
		bE = ev
		goto h
	}
	goto cR
cS:
	cK = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ew = cK + 16
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+1)))
	if jL&32 != 0 {
		goto c4
	}
	ex = ew
c5:
	if bp != 0 {
		goto c6
	}
	ey = O + 8
c7:
	jN = *(*int32)(unsafe.Add(a, uint32(cK+12)))
	bv = jN
	bw = ex
	bx = ey
	goto cT
c4:
	jM = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = jM
	goto c5
c6:
	ey = 0
	goto c7
cU:
	m.StepsLeft = b - 1
	jP = Fn4131(m, bw, bv, bx, 0, ar, 7)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		bA = bv
		bB = ar
		bC = bw
		bD = bx
		bE = 2
		goto h
	}
	aI = jP
	goto cV
cW:
	cL = ar
	goto cX
cY:
	if cL != 0 {
		bz = aI
		goto t
	}
	if aI != 2 {
		bz = aI
		goto t
	}
	jT = *(*int32)(unsafe.Add(a, uint32(O)+12))
	by = jT
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn4138(m, by)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		bA = by
		bB = cL
		bC = bw
		bD = bx
		bE = 3
		goto h
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	m.G0 = O + 16
	if bz == 2 {
		goto c8
	}
	ez = bz
c9:
	eA = ez
	goto u
c8:
	ez = 1
	goto c9
an:
	m.StepsLeft = b - 1
	j9 = Fn5910(m, ax, aF, at)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		i = aF
		j = at
		k = t
		l = h
		n = q
		o = r
		p = 10
		goto a
	}
	eB = j9
	goto ao
ap:
	kc = *(*int32)(unsafe.Add(a, _consts[14]))
	aJ = kc
	goto aq
ar:
	eC = kd
	goto as
at:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(g == 11) != 0 {
		goto da
	}
	cM = aJ
db:
	kh = m.G1
	if kh == 0 {
		goto dc
	}
dd:
	cN = cM
	goto au
da:
	m.StepsLeft = b - 1
	kf = Fn9860(m, 16781491, 4)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		i = aJ
		j = at
		k = t
		l = h
		n = q
		o = r
		p = 11
		goto a
	}
	cM = kf
	goto db
dc:
	*(*int32)(unsafe.Add(a, _consts[14])) = cM
	goto dd
av:
	m.StepsLeft = b - 1
	kj = Fn9868(m, cN)
	a = m.M
	b = m.StepsLeft
	bF = kj
	goto aw
ax:
	aK = 0
	kl = m.G1
	if kl == 2 {
		goto de
	}
	cO = r
	av = 10
	bG = aK
	eD = aK
	bH = aK
	bI = aK
df:
	kw = m.G1
	if kw == 2 {
		goto dg
	}
	aL = aK
dh:
	kD = m.G1
	if kD == 0 {
		goto di
	}
	bK = cO
	P = eD
dj:
	kF = m.G1
	eE = 0
	if base.B2i32(kF == eE)|base.B2i32(aL == eE) != 0 {
		goto dk
	}
	eF = bK
dl:
	kI = m.G1
	if kI == 0 {
		goto dm
	}
	bL = eF
dn:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(aL == 1) != 0 {
		goto do
	}
dp:
	kM = m.G1
	if kM == 0 {
		goto dq
	}
	bM = bL
	bN = bH
	bO = bI
dr:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(aL == 2) != 0 {
		goto ds
	}
	aM = bM
dt:
	kT = m.G1
	if kT != 0 {
		goto du
	}
	cQ = base.B2i32(bG == 0)
dv:
	kU = m.G1
	if kU == 0 {
		goto dw
	}
	bP = aM
dx:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(aL == 3) != 0 {
		goto dy
	}
dz:
	kY = m.G1
	if kY == 0 {
		goto dA
	}
	bQ = bP
v:
	kZ = m.G1
	if kZ == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	k9 = m.G1
	if k9 == 1 {
		i = bF
		j = at
		k = t
		l = h
		n = q
		o = r
		p = 12
		goto a
	}
	cR = eL
	goto ay
de:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 24
	kp = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(kp)))
	kq = *(*int32)(unsafe.Add(a, uint32(au)))
	kr = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ks = *(*int32)(unsafe.Add(a, uint32(au)+12))
	kt = *(*int32)(unsafe.Add(a, uint32(au)+16))
	ku = *(*int32)(unsafe.Add(a, uint32(au)+20))
	kv = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cO = kq
	av = kv
	bG = kr
	eD = ks
	bH = kt
	bI = ku
	goto df
i:
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = bV
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 4
	k5 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bR
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = bT
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = bU
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 24
	eL = 0
	goto w
dg:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	aL = kC
	goto dh
di:
	kE = m.G0
	bJ = kE - 16
	m.G0 = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = cO
	bK = bJ + 12
	P = bJ
	goto dj
dk:
	m.StepsLeft = b - 1
	kG = Fn9482(m, bK)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		bR = bK
		bS = av
		bT = bH
		bU = bI
		bV = 0
		goto i
	}
	eF = kG
	goto dl
dm:
	kJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bL = kJ
	goto dn
do:
	m.StepsLeft = b - 1
	Fn9487(m, bL)
	a = m.M
	b = m.StepsLeft
	eG = 1
	kL = m.G1
	if kL == eG {
		bR = bL
		bS = av
		bT = bH
		bU = bI
		bV = eG
		goto i
	}
	goto dp
dq:
	cP = *(*int32)(unsafe.Add(a, uint32(P)+12))
	eH = cP + 16
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+1)))
	if kN&32 != 0 {
		goto dC
	}
	eI = eH
dD:
	if bG != 0 {
		goto dE
	}
	eJ = P + 8
dF:
	kP = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	bM = kP
	bN = eI
	bO = eJ
	goto dr
dC:
	kO = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = kO
	goto dD
dE:
	eJ = 0
	goto dF
ds:
	m.StepsLeft = b - 1
	kR = Fn4131(m, bN, bM, bO, 0, av, 7)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		bR = bM
		bS = av
		bT = bN
		bU = bO
		bV = 2
		goto i
	}
	aM = kR
	goto dt
du:
	cQ = av
	goto dv
dw:
	if cQ != 0 {
		bQ = aM
		goto v
	}
	if aM != 2 {
		bQ = aM
		goto v
	}
	kV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bP = kV
	goto dx
dy:
	m.StepsLeft = b - 1
	Fn4138(m, bP)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		bR = bP
		bS = cQ
		bT = bN
		bU = bO
		bV = 3
		goto i
	}
	goto dz
dA:
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	m.G0 = P + 16
	if bQ == 2 {
		goto dG
	}
	eK = bQ
dH:
	eL = eK
	goto w
dG:
	eK = 1
	goto dH
az:
	m.StepsLeft = b - 1
	lb = Fn5910(m, ax, bF, cR)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		i = bF
		j = cR
		k = t
		l = h
		n = q
		o = r
		p = 13
		goto a
	}
	goto aA
aB:
	m.G0 = az + 16
	m.StepsLeft = b
	return 1
}
func Fn662(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bD, bE, bF, bG, bH, k, bI, bJ, bK, bL, bM, bN, bO, aJ, V int32
	var o, p, aK, q, f, bP, bQ, bR, bS, bT, bU, bV, l, bW, bX, aL int32
	var W, r, bY, bZ, s, b0, aM, b1, aN, aO, b2, b3, g, b4, b5, aP int32
	var aQ, ao, X, G, b6, H, aR, ap, aq, ar, b7, aS, b8, b9, aT, as int32
	var ca, aU, aV, cb, I, cc, aW, at, aX, aY, au, cd, av, aZ, aw, a0 int32
	var a1, a2, a3, ax, a4, ay, a5, a6, a7, a8, a9, J, az, c, D, K int32
	var ce, cf, cg, e, ch, ci, ba, bb, aA, E, t, u, cj, Y, aB, aC int32
	var ck, cl, cm, bc, cn, bd, co, h, cp, Z, be, bf, bg, bh, L, F int32
	var N, O, P, Q, cq, aa, R, ab, ac, ad, ae, cr, cs, ct, af, S int32
	var ag, ah, ai, aj, cu, cv, cw, bi, bj, aD, bk, bl, bm, cx, bn, cy int32
	var cz, cA, cB, cC, bo, cD, cE, aE, bp, cF, cG, cH, cI, cJ, cK, cL int32
	var bq, cM, cN, ak, cO, aF, aG, cP, br, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, bs, cY, cZ, c0, c1, c2, v, w, x, y, z, A, B, c3, c4 int32
	var c5, c6, c7, c8, n, c9, da, db int32
	var dc, d, bt, bu, T, bv, al, bw, bx, by, aH, bz, bA, aI, dd, bB int64
	var i, U, am, an, bC, C int64
	j = 0
	bD = m.G1
	if bD == 2 {
		goto e
	}
	d = l0
	aJ = j
	V = j
	o = j
	p = j
	aK = j
	q = j
	f = j
f:
	bP = m.G1
	if bP == 2 {
		goto g
	}
	l = j
h:
	bW = m.G1
	if bW == 0 {
		goto i
	}
	W = aJ
	r = aK
j:
	bY = m.G1
	if bY == 0 {
		goto k
	}
	s = W
l:
	b0 = m.G1
	if s != 0 {
		goto m
	}
	aM = 1
n:
	if aM != 0 {
		goto o
	}
	aW = s
	at = V
	aX = o
	aY = p
	au = q
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
	i = d
	J = aW
	az = at
	c = aX
	D = aY
	K = au
r:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(l == 2) != 0 {
		goto s
	}
	e = az
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	aA = J
	E = D
	t = K
	u = f
v:
	cj = m.G1
	if cj == 0 {
		goto w
	}
	aC = aA
x:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(l == 3) != 0 {
		goto y
	}
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
	bc = aC
B:
	cn = m.G1
	if cn == 0 {
		goto C
	}
	bf = bc
	bg = c
	bh = E
D:
	U = i
	L = bf
	F = e
	N = bg
	O = bh
	P = t
	Q = u
b:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	am = U
	aa = L
	R = F
	ab = N
	ac = O
	ad = P
	ae = Q
c:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(l == 4) != 0 {
		goto F
	}
G:
	ct = m.G1
	if ct == 0 {
		goto H
	}
	an = am
	af = aa
	S = R
	ag = ab
	ah = ac
	ai = ad
	aj = ae
d:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(l == 5) != 0 {
		goto I
	}
J:
	cw = m.G1
	if cw == 0 {
		goto K
	}
	bC = an
	bi = af
	bj = S
	aD = ag
	bk = ah
	bl = ai
	bm = aj
L:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(l == 6) != 0 {
		goto M
	}
N:
	c2 = m.G1
	if c2 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 36
	bH = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bH)))
	dc = *(*int64)(unsafe.Add(a, uint32(k)))
	bI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = dc
	aJ = bO
	V = bN
	o = bI
	p = bJ
	aK = bK
	q = bL
	f = bM
	goto f
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = B
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int64)(unsafe.Add(a, uint32(n))) = C
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = A
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 36
	m.StepsLeft = b
	return 0
g:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	l = bV
	goto h
i:
	bX = m.G0
	aL = bX - 16
	m.G0 = aL
	W = base.B2i32(d != 0)
	r = aL
	goto j
k:
	if W != 0 {
		s = base.B2i32(999999999 < uint64(d))
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[15]))
	U = d
	L = W
	F = bZ
	N = o
	O = p
	P = q
	Q = f
	goto b
m:
	aM = b0
	goto n
o:
	b1 = m.G1
	aN = 0
	if base.B2i32(b1 == aN)|base.B2i32(l == aN) != 0 {
		goto P
	}
	g = V
Q:
	b4 = m.G1
	if b4 == 0 {
		goto R
	}
	ao = s
	X = o
	G = p
S:
	b6 = m.G1
	if b6 == 0 {
		goto T
	}
	aq = ao
	ar = q
U:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(l == 1) != 0 {
		goto V
	}
W:
	b9 = m.G1
	if b9 == 0 {
		goto X
	}
	aT = aq
	as = ar
Y:
	ca = m.G1
	if ca == 0 {
		goto Z
	}
	aW = aT
	at = g
	aX = X
	aY = G
	au = as
	goto p
P:
	aO = 1
	m.StepsLeft = b - 1
	b2 = Fn556(m, aO)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == aO {
		C = d
		v = s
		w = V
		x = o
		y = p
		z = q
		A = f
		B = 0
		goto a
	}
	g = b2
	goto Q
R:
	if g&3 != 0 {
		am = d
		aa = s
		R = g
		ab = o
		ac = p
		ad = q
		ae = f
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b5&31 != 12 {
		am = d
		aa = s
		R = g
		ab = o
		ac = p
		ad = q
		ae = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aQ = aP & -2
	ao = aQ
	X = aP
	G = aQ
	goto S
T:
	H = ao
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = base.B2i32(H == 17222656)
	if H == 17222656 {
		aT = H
		as = aR
		goto Y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if ap != 0 {
		H = ap
		goto aa
	}
	aq = ap
	ar = aR
	goto U
V:
	m.StepsLeft = b - 1
	Fn4999(m, G, 17222656)
	a = m.M
	b = m.StepsLeft
	aS = 1
	b8 = m.G1
	if b8 == aS {
		C = d
		v = aq
		w = g
		x = X
		y = G
		z = ar
		A = f
		B = aS
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	aU = g + 20
	aV = X & 1
	if aV == 0 {
		goto ab
	}
	I = aU
ac:
	*(*uint32)(unsafe.Add(a, uint32(I)+16)) = uint32(d)
	cc = 2
	*(*uint16)(unsafe.Add(a, uint32(I)+12)) = uint16(cc)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 4294967297
	U = d
	L = I
	F = g
	N = aV
	O = G
	P = as
	Q = f
	goto b
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(aU)))
	I = cb
	goto ac
q:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = av
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = bt
	bu = base.I64_rem_u_s(d, int64(1000000000))
	if bu != bt {
		goto ad
	}
	T = d
	aZ = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = aZ + 1
	bv = 1000000000
	al = base.I64_div_u_s(T, bv)
	bw = base.I64_rem_u_s(al, bv)
	if bw != 0 {
		goto af
	}
	if 999999999 < uint64(T) {
		T = al
		aZ = aw
		goto ae
	}
af:
	a0 = base.B2i32(uint64(T) < 1000000000)
	if uint64(T) < 1000000000 {
		bB = al
		a5 = av
		a6 = at
		a7 = aw
		a8 = a0
		a9 = 0
		goto ag
	}
	bx = al
	a1 = aw
	a2 = a0
	by = bw
ah:
	aH = bx
	a3 = av
	ax = r + 8
	bz = by
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint32)(unsafe.Add(a, uint32(ax))) = uint32(bz)
	a4 = ax - 4
	ay = a3 + 1
	bA = 1000000000
	aI = base.I64_div_u_s(aH, bA)
	dd = base.I64_rem_u_s(aI, bA)
	if 999999999 < uint64(aH) {
		aH = aI
		a3 = ay
		ax = a4
		bz = dd
		goto ai
	}
	bB = aI
	a5 = ay
	a6 = a4
	a7 = a1
	a8 = a2
	a9 = ay
ag:
	i = bB
	J = a5
	az = a6
	c = a9
	D = a7
	K = a8
	goto r
ad:
	bx = d
	a1 = 0
	a2 = au
	by = bu
	goto ah
s:
	m.StepsLeft = b - 1
	cf = Fn556(m, c)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		C = i
		v = J
		w = az
		x = c
		y = D
		z = K
		A = f
		B = 2
		goto a
	}
	e = cf
	goto t
u:
	if e&3 != 0 {
		an = i
		af = J
		S = e
		ag = c
		ah = D
		ai = K
		aj = f
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if ci&31 != 12 {
		an = i
		af = J
		S = e
		ag = c
		ah = D
		ai = K
		aj = f
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = ba & -2
	aA = bb
	E = c + D
	t = bb
	u = ba
	goto v
w:
	Y = aA
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 17222656 {
		bc = Y
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if aB != 0 {
		Y = aB
		goto aj
	}
	aC = aB
	goto x
y:
	m.StepsLeft = b - 1
	Fn4999(m, t, 17222656)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		C = i
		v = aC
		w = e
		x = c
		y = E
		z = t
		A = u
		B = 3
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bd = e + 20
	if u&1 == 0 {
		goto ak
	}
	h = bd
al:
	cp = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(cp)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	if 1073741824 <= uint32(c) {
		bC = i
		bi = h
		bj = e
		aD = c
		bk = E
		bl = t
		bm = u
		goto L
	}
	if c == 0 {
		U = i
		L = h
		F = e
		N = c
		O = E
		P = t
		Q = u
		goto b
	}
	Z = c << 2
	if Z == 0 {
		U = i
		L = h
		F = e
		N = c
		O = Z
		P = t
		Q = u
		goto b
	}
	be = r - c<<2 + 12
	base.MemoryCopy(m, h+16, be, Z)
	bf = h
	bg = be
	bh = Z
	goto D
ak:
	co = *(*int32)(unsafe.Add(a, uint32(bd)))
	h = co
	goto al
E:
	m.G0 = r + 16
	m.StepsLeft = b
	return F
F:
	m.StepsLeft = b - 1
	Fn5000(m, R, 16852811)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		C = am
		v = aa
		w = R
		x = ab
		y = ac
		z = ad
		A = ae
		B = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn5000(m, S, 16852811)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		C = an
		v = af
		w = S
		x = ag
		y = ah
		z = ai
		A = aj
		B = 5
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bn = 0
	cy = m.G1
	if cy == 2 {
		goto am
	}
	aE = 4
	bp = bn
an:
	cF = m.G1
	if cF == 2 {
		goto ao
	}
	bq = bn
ap:
	cM = m.G1
	if cM == 0 {
		goto aq
	}
	aF = aE
	aG = bp
ar:
	cP = m.G1
	br = 0
	if base.B2i32(cP == br)|base.B2i32(bq == br) != 0 {
		goto as
	}
at:
	cR = m.G1
	if cR == 0 {
		goto au
	}
av:
	c1 = m.G1
	if c1 == 1 {
		C = bC
		v = bi
		w = bj
		x = aD
		y = bk
		z = bl
		A = bm
		B = 6
		goto a
	}
	goto N
am:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(bo)))
	cE = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	aE = cD
	bp = cE
	goto an
aw:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = aF
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = aG
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	goto av
ao:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	bq = cL
	goto ap
aq:
	cN = m.G0
	ak = cN - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak))) = aE
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aD
	cO = *(*int32)(unsafe.Add(a, _consts[16]))
	aF = cO
	aG = ak
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4959(m, aF, 16960390, aG)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aw
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn672(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, dB, dC, dD, dE, dF, h, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var c, d, cd, ce, F, o, cf, G, p, dP, dQ, dR, dS, dT, dU, dV int32
	var i, dW, dX, cg, a6, ch, dY, dZ, d0, ap, aq, L, d1, ci, cj, d2 int32
	var d3, d4, d5, d6, a7, d7, d8, d9, ar, as, ck, ea, eb, ec, ed, ee int32
	var ef, eg, cl, eh, ei, cm, T, ej, cn, ek, el, a8, em, en, eo, ep int32
	var co, eq, er, cp, a9, es, et, eu, ev, ew, ex, ba, ey, ez, eA, cq int32
	var eB, at, eC, au, eD, eE, cr, bb, cs, eF, eG, eH, U, av, eI, bc int32
	var eJ, eK, eL, eM, eN, V, eO, eP, eQ, eR, eS, e, W, q, ct, N int32
	var eT, eU, eV, eW, eX, eY, eZ, X, e0, Y, e1, e2, bd, be, e3, cu int32
	var e4, e5, O, e6, cv, e7, r, Z, e8, e9, fa, cw, fb, fc, cx, fd int32
	var bf, fe, ff, aw, fg, fh, fi, cy, cz, fj, aa, ax, ay, fk, fl, fm int32
	var az, aA, aB, aC, fn, fo, fp, fq, fr, fs, ab, ft, fu, fv, aD, cA int32
	var fw, bg, fx, H, cB, fy, cC, bh, bi, fz, fA, fB, fC, fD, fE, fF int32
	var fG, aE, fH, fI, fJ, fK, fL, fM, fN, fO, cD, cE, fP, fQ, cF, fR int32
	var fS, fT, fU, fV, fW, cG, fX, fY, fZ, f0, f1, cH, f2, cI, bj, bk int32
	var f, f3, cJ, I, aF, f4, bl, f5, bm, cK, bn, j, f6, J, bo, f7 int32
	var cL, cM, bp, bq, f8, ac, br, k, aG, s, f9, cN, bs, ga, gb, gc int32
	var bt, gd, bu, aH, cO, cP, bv, aI, ge, aJ, cQ, cR, gf, cS, bw, cT int32
	var gg, gh, gi, aK, bx, ad, ae, gj, cU, gk, gl, gm, gn, gp, by, gq int32
	var gr, gs, aL, aM, cV, gt, gu, gv, gw, gx, gy, gz, cW, gA, gB, cX int32
	var af, gC, cY, gD, gE, bz, gF, gG, gH, gI, cZ, gJ, gK, c0, bA, gL int32
	var gM, gN, gO, gP, gQ, bB, gR, gS, gT, c1, gU, K, gV, gW, gX, c2 int32
	var bC, c3, gY, gZ, g0, aN, ag, g1, bD, g2, g3, g4, g5, g6, ah, g7 int32
	var g8, g9, ha, hb, g, ai, t, c4, P, hc, hd, he, hf, hg, hh, hi int32
	var aj, hj, ak, hk, hl, bE, bF, hm, c5, hn, ho, Q, hp, c6, hq, u int32
	var al, hr, hs, ht, c7, hu, hv, c8, hw, bG, hx, hy, aO, hz, hA, hB int32
	var c9, da, hC, am, aP, aQ, hD, hE, hF, aR, aS, aT, aU, hG, hH, hI int32
	var hJ, hK, hL, an, hM, hN, hO, aV, hP, bH, hQ, db, dc, dd, bI, de int32
	var df, hR, dg, dh, bJ, bK, bL, bM, bN, bO, bP, hS, bQ, aW, bR, bS int32
	var bT, bU, bV, hT, bW, hU, hV, hW, hX, hY, bX, hZ, h0, h1, aX, di int32
	var dj, h2, h3, h4, h5, h6, h7, h8, aY, h9, ia, bY, v, aZ, ib, dk int32
	var ic, id, R, ie, ig, a0, ih, ii, a1, a2, ij, dl, ik, il, ao, S int32
	var im, in, a3, io, ip, iq, bZ, b0, ir, b1, b2, b3, b4, is, it, iu int32
	var iv, iw, ix, b5, iy, iz, iA, dm, iB, dn, do, dp, b6, dq, b7, dr int32
	var b8, iC, a4, iD, ds, a5, dt, du, iE, dv, dw, dx, b9, ca, cb, dy int32
	var dz, iF, iG, iH, dA, cc, iI, w, x, y, z, A, B, C, D, E int32
	var iJ, iK, iL, iM, iN, iO, l, iP, iQ, iR int32
	_, _ = e9, hs
	n = 0
	dB = m.G1
	if dB == 2 {
		goto t
	}
	c = l0
	d = l1
	cd = n
	ce = n
	F = n
	o = n
	cf = n
	G = n
	p = n
u:
	dP = m.G1
	if dP == 2 {
		goto v
	}
	i = n
w:
	dW = m.G1
	if dW == 0 {
		goto x
	}
	ap = cd
	aq = ce
	L = cf
y:
	d1 = m.G1
	ci = 0
	if base.B2i32(d1 == ci)|base.B2i32(i == ci) != 0 {
		goto z
	}
	at = ap
A:
	eC = m.G1
	if eC != 0 {
		goto B
	}
	au = base.B2i32(at != 2)
C:
	eD = m.G1
	if eD == 0 {
		goto D
	}
	U = at
	av = au
E:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	bg = av
G:
	fx = m.G1
	if fx == 0 {
		bj = U
		bk = bg
		f = L
		goto i
	}
	H = U
	cB = bg
H:
	fy = m.G1
	if fy == 0 {
		goto I
	}
	bi = cB
J:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
	cI = L
L:
	bj = H
	bk = bi
	f = cI
i:
	f3 = m.G1
	if f3 == 0 {
		goto M
	}
	I = bj
	aF = bk
N:
	f4 = m.G1
	if f4 == 0 {
		goto O
	}
	bm = I
	cK = aF
	bn = F
	j = G
P:
	f6 = m.G1
	if f6 == 0 {
		goto Q
	}
	ac = bm
	br = cK
	k = bn
	aG = o
	s = p
R:
	f9 = m.G1
	if f9 == 0 {
		goto S
	}
	bs = br
T:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(i == 3) != 0 {
		goto U
	}
	bt = bs
V:
	gd = m.G1
	if gd == 0 {
		goto W
	}
	cO = ac
	cP = bt
X:
	bv = cO
	aI = cP
j:
	ge = m.G1
	if ge == 0 {
		goto Y
	}
	aK = d
	bx = bv
	ad = aI
	ae = aG
Z:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(i == 4) != 0 {
		goto aa
	}
	K = bx
ab:
	gV = m.G1
	if gV == 0 {
		goto ac
	}
	aN = aK
	ag = ad
ad:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(i == 5) != 0 {
		goto ae
	}
	bH = aN
af:
	hQ = m.G1
	if hQ == 0 {
		do = bH
		dp = K
		b6 = ag
		dq = k
		b7 = j
		dr = s
		b8 = 3
		goto ag
	}
	db = bH
	dc = K
	dd = ag
	bI = k
	de = ae
	df = s
ah:
	hR = m.G1
	if hR == 0 {
		goto ai
	}
	bJ = db
	bK = dc
	bL = dd
	bM = bI
	bN = de
	bO = j
	bP = df
k:
	hS = m.G1
	if hS == 0 {
		goto aj
	}
	bQ = bJ
	aW = bK
	bR = bL
	bS = bM
	bT = bN
	bU = bO
	bV = bP
ak:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(i == 6) != 0 {
		goto al
	}
	dn = bT
am:
	do = bQ
	dp = aW
	b6 = bR
	dq = bS
	b7 = bU
	dr = bV
	b8 = dn
ag:
	iC = m.G1
	if iC == 0 {
		goto an
	}
	ca = do
	cb = dp
	dy = b6
	dz = dq
ao:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(i == 7) != 0 {
		goto ap
	}
	dA = cb
aq:
	cc = dA
l:
	iI = m.G1
	if iI == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 36
	dF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(h)))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = dG
	d = dO
	cd = dH
	ce = dI
	F = dJ
	o = dK
	cf = dL
	G = dM
	p = dN
	goto u
a:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = E
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = D
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 36
	m.StepsLeft = b
	return 0
v:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	i = dV
	goto w
x:
	dX = m.G0
	cg = 16
	a6 = dX - cg
	m.G0 = a6
	m.StepsLeft = b - 1
	ch = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ch
	dY = *(*int32)(unsafe.Add(a, uint32(ch+28)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+8)))
	m.G0 = a6 + cg
	d0 = *(*int32)(unsafe.Add(a, _consts[17]))
	ap = dZ
	aq = d0
	L = 0
	goto y
z:
	cj = 0
	d2 = m.G1
	if d2 == 2 {
		goto as
	}
	ar = ap
	as = aq
	ck = cj
at:
	ea = m.G1
	if ea == 2 {
		goto au
	}
	cl = cj
av:
	eh = m.G1
	if eh == 0 {
		goto aw
	}
	T = ck
ax:
	ej = m.G1
	cn = 0
	if base.B2i32(ej == cn)|base.B2i32(cl == cn) != 0 {
		goto ay
	}
	a8 = ar
az:
	em = m.G1
	if em == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eB = m.G1
	if eB == 1 {
		w = d
		x = ap
		y = aq
		z = F
		A = o
		B = L
		C = G
		D = p
		E = 0
		goto a
	}
	at = cq
	goto A
as:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 12
	d6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	ar = d7
	as = d8
	ck = d9
	goto at
aB:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ar
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = T
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 12
	cq = 0
	goto m
au:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	cl = eg
	goto av
aw:
	ei = m.G0
	cm = ei - 16
	m.G0 = cm
	T = cm
	goto ax
ay:
	m.StepsLeft = b - 1
	ek = Fn5004(m, ar, 19480624)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto aB
	}
	a8 = ek
	goto az
aA:
	if as == 3249 {
		goto aC
	}
	ep = *(*int32)(unsafe.Add(a, uint32(a8+24)))
	co = *(*int32)(unsafe.Add(a, uint32(ep+48)))
	if co == 0 {
		a9 = 2
		goto n
	}
	m.StepsLeft = b - 1
	eq = Fn9902(m, co, as, T+12)
	a = m.M
	b = m.StepsLeft
	er = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if eq != 0 {
		goto aD
	}
	cp = 2
aE:
	a9 = cp
n:
	m.G0 = T + 16
	cq = a9
	goto m
aC:
	en = *(*int32)(unsafe.Add(a, uint32(a8+24)))
	eo = *(*int32)(unsafe.Add(a, uint32(en+52)))
	a9 = eo
	goto n
aD:
	cp = er
	goto aE
B:
	au = aq
	goto C
D:
	if au != 0 {
		H = at
		cB = au
		goto H
	}
	eE = m.G0
	cr = 16
	bb = eE - cr
	m.G0 = bb
	m.StepsLeft = b - 1
	cs = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = cs
	eF = *(*int32)(unsafe.Add(a, uint32(cs+28)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+8)))
	m.G0 = bb + cr
	eH = *(*int32)(unsafe.Add(a, _consts[17]))
	U = eG
	av = eH
	goto E
F:
	bc = 0
	eJ = m.G1
	if eJ == 2 {
		goto aF
	}
	e = U
	W = av
	q = 1
	ct = bc
	N = bc
aG:
	eT = m.G1
	if eT == 2 {
		goto aH
	}
	X = bc
aI:
	e0 = m.G1
	if e0 != 0 {
		goto aJ
	}
	Y = base.B2i32(e == 0)
aK:
	e1 = m.G1
	if e1 == 0 {
		goto aL
	}
	be = Y
aM:
	e3 = m.G1
	cu = 0
	if base.B2i32(e3 == cu)|base.B2i32(X == cu) != 0 {
		goto aN
	}
	O = be
aO:
	e6 = m.G1
	if e6 == 0 {
		goto aP
	}
	r = e
	Z = N
aQ:
	e8 = m.G1
	if e8|Z == 0 {
		goto aR
	}
	fa = m.G1
	if r != 0 {
		goto aS
	}
	cw = 1
aT:
	if cw != 0 {
		goto aU
	}
	aw = r
aV:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(X == 2) != 0 {
		goto aW
	}
	cy = aw
aX:
	cz = cy
aY:
	fj = m.G1
	if fj == 0 {
		goto aZ
	}
	aa = cz
	ax = O
	ay = Z
f:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(X == 3) != 0 {
		goto a0
	}
a1:
	fm = m.G1
	if fm == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cA = 1
	fw = m.G1
	if fw == cA {
		w = d
		x = U
		y = av
		z = F
		A = o
		B = L
		C = G
		D = p
		E = cA
		goto a
	}
	bg = aD
	goto G
aF:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 20
	eN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(V)))
	eP = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(V)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	e = eO
	W = eS
	q = eP
	ct = eQ
	N = eR
	goto aG
c:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = aC
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = az
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = aB
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 20
	aD = 0
	goto b
aH:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	X = eZ
	goto aI
aJ:
	Y = ct
	goto aK
aL:
	if Y != 0 {
		aa = e
		ax = Y
		ay = N
		goto f
	}
	if e&3 != 0 {
		aa = e
		ax = Y
		ay = N
		goto f
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bd = e2 & 8
	if bd != 0 {
		aa = e
		ax = bd
		ay = N
		goto f
	}
	be = bd
	goto aM
aN:
	m.StepsLeft = b - 1
	e4 = Fn5004(m, e, 19480624)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		az = e
		aA = be
		aB = N
		aC = 0
		goto c
	}
	O = e4
	goto aO
aP:
	cv = *(*int32)(unsafe.Add(a, uint32(O+24)))
	if W != 3249 {
		e7 = *(*int32)(unsafe.Add(a, uint32(cv+48)))
		r = e7
		Z = base.B2i32(q != 2)
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cv+52))) = q
	aD = q
	goto b
aR:
	if r == 0 {
		cz = r
		goto aY
	}
	m.StepsLeft = b - 1
	e9 = Fn9905(m, r, W)
	a = m.M
	b = m.StepsLeft
	aD = q
	goto b
aS:
	cw = fa
	goto aT
aU:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(X == 1) != 0 {
		goto a3
	}
	bf = r
a4:
	fe = m.G1
	if fe == 0 {
		goto a5
	}
a6:
	aw = bf
	goto aV
a3:
	m.StepsLeft = b - 1
	fc = Fn9897(m, 0)
	a = m.M
	b = m.StepsLeft
	cx = 1
	fd = m.G1
	if fd == cx {
		az = r
		aA = O
		aB = Z
		aC = cx
		goto c
	}
	bf = fc
	goto a4
a5:
	ff = *(*int32)(unsafe.Add(a, uint32(O+24)))
	*(*int32)(unsafe.Add(a, uint32(ff+48))) = bf
	goto a6
aW:
	m.StepsLeft = b - 1
	fh = Fn9903(m, aw, W, q)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		az = aw
		aA = O
		aB = Z
		aC = 2
		goto c
	}
	cy = fh
	goto aX
aZ:
	aD = q
	goto b
a0:
	m.StepsLeft = b - 1
	Fn5099(m, aa, 16807536, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		az = aa
		aA = ax
		aB = ay
		aC = 3
		goto c
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cC = 0
	bh = base.B2i32(H&1 == cC)
	if bh != cC {
		bi = bh
		goto J
	}
	bj = H
	bk = bh
	f = H >> 1
	goto i
K:
	fA = m.G1
	if fA == 2 {
		goto a7
	}
	aE = H
a8:
	fH = m.G1
	fI = m.G1
	if fI == 2 {
		goto a9
	}
	cD = 0
ba:
	if base.B2i32(fH == 0)|base.B2i32(cD == 0) != 0 {
		goto bb
	}
	cF = aE
bc:
	fR = m.G1
	if fR == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f2 = m.G1
	if f2 == 1 {
		w = d
		x = H
		y = bi
		z = F
		A = o
		B = L
		C = G
		D = p
		E = 2
		goto a
	}
	cI = cH
	goto L
a7:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	aE = fG
	goto a8
be:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = cE
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	cG = 4
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + cG
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = aE
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + cG
	cH = 0
	goto o
a9:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cD = fO
	goto ba
bb:
	cE = 0
	m.StepsLeft = b - 1
	fP = Fn7348(m, aE, cE)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto be
	}
	cF = fP
	goto bc
bd:
	cH = cF
	goto o
M:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	I = cJ
	aF = base.B2i32(3 < uint32(cJ))
	goto N
O:
	if base.B2i32(aF == 0)&base.B2i32(I != 2) != 0 {
		bJ = d
		bK = I
		bL = aF
		bM = F
		bN = o
		bO = G
		bP = p
		goto k
	}
	bl = I - 65533
	switch bl {
	case 0, 2:
		bJ = d
		bK = I
		bL = bl
		bM = F
		bN = o
		bO = G
		bP = p
		goto k
	default:
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = f5
	cK = bl
	bn = base.I32_extend16_s(I)
	j = c + 16
	goto P
Q:
	J = bm
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		db = d
		dc = J
		dd = J
		bI = bn
		de = o
		df = p
		goto ah
	}
	bo = J - 1
	f7 = *(*int32)(unsafe.Add(a, uint32(j+bo<<2)))
	if f7 == 0 {
		J = bo
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	cL = 1
	cM = c + 12
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = cL - 1
	bq = cM + 4
	f8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if f8 == 0 {
		cL = bp
		cM = bq
		goto bg
	}
	ac = bo
	br = J
	k = bp
	aG = bq
	s = base.B2i32(bp == 0)
	goto R
S:
	if s != 0 {
		bv = ac
		aI = br
		goto j
	}
	cN = ac + k + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cN
	bs = cN
	goto T
U:
	m.StepsLeft = b - 1
	gb = Fn561(m, c, k)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		w = d
		x = ac
		y = bs
		z = k
		A = aG
		B = f
		C = j
		D = s
		E = 3
		goto a
	}
	bt = gb
	goto V
W:
	if bt == 0 {
		goto bh
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = bu << 2
	if aH == 0 {
		bv = aH
		aI = bu
		goto j
	}
	base.MemoryCopy(m, j, aG, aH)
	cO = aH
	cP = bu
	goto X
bh:
	m.StepsLeft = b
	return -1
Y:
	aJ = 0
	if f == aJ {
		cc = aJ
		goto l
	}
	cQ = base.I32_div_u_s(f+8, int32(9))
	if d != 0 {
		goto bi
	}
	cR = aI
bj:
	if uint32(cR) < uint32(cQ) {
		cc = aJ
		goto l
	}
	gf = m.G0
	cS = 16
	bw = gf - cS
	m.G0 = bw
	m.StepsLeft = b - 1
	cT = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = cT
	gg = *(*int32)(unsafe.Add(a, uint32(cT+28)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+8)))
	m.G0 = bw + cS
	gi = *(*int32)(unsafe.Add(a, _consts[18]))
	aK = gi
	bx = aJ
	ad = gh
	ae = cQ
	goto Z
bi:
	cR = d + 1
	goto bj
aa:
	cU = 0
	gk = m.G1
	if gk == 2 {
		goto bk
	}
	aL = ad
	aM = aK
	cV = cU
bl:
	gt = m.G1
	if gt == 2 {
		goto bm
	}
	cW = cU
bn:
	gA = m.G1
	if gA == 0 {
		goto bo
	}
	af = cV
bp:
	gC = m.G1
	cY = 0
	if base.B2i32(gC == cY)|base.B2i32(cW == cY) != 0 {
		goto bq
	}
	bz = aL
br:
	gF = m.G1
	if gF == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gU = m.G1
	if gU == 1 {
		w = aK
		x = bx
		y = ad
		z = k
		A = ae
		B = f
		C = j
		D = s
		E = 4
		goto a
	}
	K = c1
	goto ab
bk:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 12
	gp = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(by)))
	gr = *(*int32)(unsafe.Add(a, uint32(by)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(by)+8))
	aL = gq
	aM = gr
	cV = gs
	goto bl
bt:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aL
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = af
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 12
	c1 = 0
	goto p
bm:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	cW = gz
	goto bn
bo:
	gB = m.G0
	cX = gB - 16
	m.G0 = cX
	af = cX
	goto bp
bq:
	m.StepsLeft = b - 1
	gD = Fn5004(m, aL, 19480624)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto bt
	}
	bz = gD
	goto br
bs:
	if aM == 3249 {
		goto bu
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bz+24)))
	cZ = *(*int32)(unsafe.Add(a, uint32(gI+48)))
	if cZ == 0 {
		bA = 2
		goto q
	}
	m.StepsLeft = b - 1
	gJ = Fn9902(m, cZ, aM, af+12)
	a = m.M
	b = m.StepsLeft
	gK = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if gJ != 0 {
		goto bv
	}
	c0 = 2
bw:
	bA = c0
q:
	m.G0 = af + 16
	c1 = bA
	goto p
bu:
	gG = *(*int32)(unsafe.Add(a, uint32(bz+24)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG+52)))
	bA = gH
	goto q
bv:
	c0 = gK
	goto bw
ac:
	gW = base.B2i32(K != 2)
	if K != 2 {
		bQ = gW
		aW = K
		bR = ad
		bS = k
		bT = ae
		bU = j
		bV = s
		goto ak
	}
	gX = m.G0
	c2 = 16
	bC = gX - c2
	m.G0 = bC
	m.StepsLeft = b - 1
	c3 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = c3
	gY = *(*int32)(unsafe.Add(a, uint32(c3+28)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY+8)))
	m.G0 = bC + c2
	g0 = *(*int32)(unsafe.Add(a, _consts[18]))
	aN = g0
	ag = gZ
	goto ad
ae:
	bD = 0
	g2 = m.G1
	if g2 == 2 {
		goto bx
	}
	g = ag
	ai = aN
	t = 7
	c4 = bD
	P = bD
by:
	hc = m.G1
	if hc == 2 {
		goto bz
	}
	aj = bD
bA:
	hj = m.G1
	if hj != 0 {
		goto bB
	}
	ak = base.B2i32(g == 0)
bC:
	hk = m.G1
	if hk == 0 {
		goto bD
	}
	bF = ak
bE:
	hm = m.G1
	c5 = 0
	if base.B2i32(hm == c5)|base.B2i32(aj == c5) != 0 {
		goto bF
	}
	Q = bF
bG:
	hp = m.G1
	if hp == 0 {
		goto bH
	}
	u = g
	al = P
bI:
	hr = m.G1
	if hr|al == 0 {
		goto bJ
	}
	ht = m.G1
	if u != 0 {
		goto bK
	}
	c7 = 1
bL:
	if c7 != 0 {
		goto bM
	}
	aO = u
bN:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(aj == 2) != 0 {
		goto bO
	}
	c9 = aO
bP:
	da = c9
bQ:
	hC = m.G1
	if hC == 0 {
		goto bR
	}
	am = da
	aP = Q
	aQ = al
g:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(aj == 3) != 0 {
		goto bS
	}
bT:
	hF = m.G1
	if hF == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hP = m.G1
	if hP == 1 {
		w = aN
		x = K
		y = ag
		z = k
		A = ae
		B = f
		C = j
		D = s
		E = 5
		goto a
	}
	bH = aV
	goto af
bx:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 20
	g6 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	g8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g = g7
	ai = hb
	t = g8
	c4 = g9
	P = ha
	goto by
e:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = aU
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aR
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = aT
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 20
	aV = 0
	goto d
bz:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	aj = hi
	goto bA
bB:
	ak = c4
	goto bC
bD:
	if ak != 0 {
		am = g
		aP = ak
		aQ = P
		goto g
	}
	if g&3 != 0 {
		am = g
		aP = ak
		aQ = P
		goto g
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bE = hl & 8
	if bE != 0 {
		am = g
		aP = bE
		aQ = P
		goto g
	}
	bF = bE
	goto bE
bF:
	m.StepsLeft = b - 1
	hn = Fn5004(m, g, 19480624)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		aR = g
		aS = bF
		aT = P
		aU = 0
		goto e
	}
	Q = hn
	goto bG
bH:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q+24)))
	if ai != 3249 {
		hq = *(*int32)(unsafe.Add(a, uint32(c6+48)))
		u = hq
		al = base.B2i32(t != 2)
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c6+52))) = t
	aV = t
	goto d
bJ:
	if u == 0 {
		da = u
		goto bQ
	}
	m.StepsLeft = b - 1
	hs = Fn9905(m, u, ai)
	a = m.M
	b = m.StepsLeft
	aV = t
	goto d
bK:
	c7 = ht
	goto bL
bM:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(aj == 1) != 0 {
		goto bV
	}
	bG = u
bW:
	hx = m.G1
	if hx == 0 {
		goto bX
	}
bY:
	aO = bG
	goto bN
bV:
	m.StepsLeft = b - 1
	hv = Fn9897(m, 0)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	hw = m.G1
	if hw == c8 {
		aR = u
		aS = Q
		aT = al
		aU = c8
		goto e
	}
	bG = hv
	goto bW
bX:
	hy = *(*int32)(unsafe.Add(a, uint32(Q+24)))
	*(*int32)(unsafe.Add(a, uint32(hy+48))) = bG
	goto bY
bO:
	m.StepsLeft = b - 1
	hA = Fn9903(m, aO, ai, t)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		aR = aO
		aS = Q
		aT = al
		aU = 2
		goto e
	}
	c9 = hA
	goto bP
bR:
	aV = t
	goto d
bS:
	m.StepsLeft = b - 1
	Fn5099(m, am, 16807536, 0)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		aR = am
		aS = aP
		aT = aQ
		aU = 3
		goto e
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dg
	if bI <= dg {
		goto bZ
	}
	dh = 1
b0:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(dh)
	m.StepsLeft = b
	return -1
bZ:
	dh = -1
	goto b0
aj:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b
	return -1
al:
	bW = 0
	hU = m.G1
	if hU == 2 {
		goto b1
	}
	aX = aW
	di = bW
	dj = bW
b2:
	h2 = m.G1
	if h2 == 2 {
		goto b3
	}
	aY = bW
b4:
	h9 = m.G1
	if h9 == 0 {
		goto b5
	}
	v = di
	aZ = dj
b6:
	ib = m.G1
	dk = 0
	if base.B2i32(ib == dk)|base.B2i32(aY == dk) != 0 {
		goto b7
	}
	R = aX
b8:
	ie = m.G1
	if ie == 0 {
		goto b9
	}
	a0 = aZ
ca:
	ih = m.G1
	if ih == 0 {
		goto cb
	}
	a1 = R
	a2 = v
cc:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(aY == 1) != 0 {
		goto cd
	}
ce:
	il = m.G1
	if il == 0 {
		goto cf
	}
	ao = a1
	S = a2
cg:
	im = m.G1
	if im == 0 {
		goto ch
	}
	a3 = ao
ci:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(aY == 2) != 0 {
		goto cj
	}
ck:
	iq = m.G1
	if iq == 0 {
		goto cl
	}
	bZ = a3
	b0 = S
r:
	ir = m.G1
	if ir == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iB = m.G1
	if iB == 1 {
		w = bQ
		x = aW
		y = bR
		z = bS
		A = bT
		B = f
		C = bU
		D = bV
		E = 6
		goto a
	}
	dn = dm
	goto am
b1:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 12
	hY = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(bX)))
	h0 = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	aX = hZ
	di = h1
	dj = h0
	goto b2
h:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = b4
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b1
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b3
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 12
	dm = 0
	goto s
b3:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	aY = h8
	goto b4
b5:
	ia = m.G0
	bY = ia - 32
	m.G0 = bY
	v = bY
	aZ = bY + 28
	goto b6
b7:
	m.StepsLeft = b - 1
	ic = Fn7348(m, aX, aZ)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		b1 = aX
		b2 = v
		b3 = aZ
		b4 = 0
		goto h
	}
	R = ic
	goto b8
b9:
	ig = *(*int32)(unsafe.Add(a, uint32(v)+28))
	a0 = base.B2i32(ig == 0)
	goto ca
cb:
	if a0 != 0 {
		ao = R
		S = v
		goto cg
	}
	if 4294934527 < uint32(R) {
		bZ = R
		b0 = v
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = R
	ii = *(*int32)(unsafe.Add(a, _consts[19]))
	a1 = ii
	a2 = v + 16
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn4959(m, a1, 16977963, a2)
	a = m.M
	b = m.StepsLeft
	dl = 1
	ik = m.G1
	if ik == dl {
		b1 = a1
		b2 = a2
		b3 = a0
		b4 = dl
		goto h
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	if uint32(ao) < 65536 {
		bZ = ao
		b0 = S
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao
	in = *(*int32)(unsafe.Add(a, _consts[19]))
	a3 = in
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn4959(m, a3, 16978016, S)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		b1 = a3
		b2 = S
		b3 = a0
		b4 = 2
		goto h
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	m.G0 = b0 + 32
	dm = bZ & 65535
	goto s
an:
	a4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if a4 == 0 {
		goto cn
	}
	iD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ds = f + iD*-9
	if 10 <= uint32(a4) {
		goto co
	}
	dw = a4
	dx = b6
	b9 = ds
cp:
	ca = b9 + 8
	cb = dw
	dy = dx
	dz = b9
	goto ao
cn:
	m.StepsLeft = b
	return 0
co:
	a5 = a4
	dt = ds
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = dt - 1
	iE = base.B2i32(99 < uint32(a5))
	dv = base.I32_div_u_s(a5, int32(10))
	if 99 < uint32(a5) {
		a5 = dv
		dt = du
		goto cq
	}
	dw = dv
	dx = iE
	b9 = du
	goto cp
ap:
	m.StepsLeft = b - 1
	iG = Fn654(m, c, b8, ca)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		w = ca
		x = cb
		y = dy
		z = dz
		A = b8
		B = f
		C = b7
		D = dr
		E = 7
		goto a
	}
	dA = iG
	goto aq
ar:
	m.StepsLeft = b
	return cc
}
func Fn1739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bD, bE, bF, bG, bH, u, bI, bJ, bK, bL, bM, bN, c, e, z int32
	var aJ, A, B, bO, bP, bQ, bR, bS, bT, bU, g, bV, C, bW, aK, aL int32
	var aM, aN, q, aO, r, aj, bX, D, aP, ak, al, am, bY, aQ, bZ, b0 int32
	var E, aR, b1, aS, b2, F, b3, aT, aU, an, G, s, d, b4, X, ao int32
	var ap, b5, aV, b6, b7, aW, b8, aX, b9, H, aq, f, v, I, ca, aY int32
	var J, K, cb, cc, cd, Y, ce, aZ, a0, Z, aa, L, cf, a1, cg, a2 int32
	var ch, ci, cj, ck, cl, a3, cm, cn, N, a4, co, cp, cq, cr, cs, ct int32
	var cu, a5, cv, cw, ar, cx, a6, cy, cz, a7, cA, cB, cC, cD, cE, cF int32
	var cG, a8, cH, cI, cJ, a9, cK, ba, as, cL, bb, bc, t, ab, cM, bd int32
	var cN, cO, be, cP, ac, ad, cQ, at, cR, cS, cT, cU, cV, ae, cW, cX int32
	var cY, cZ, af, au, bf, bg, c0, c1, c2, c3, c4, c5, c6, bh, c7, c8 int32
	var c9, av, aw, da, bi, db, dc, bj, dd, de, df, dg, dh, di, dj, ag int32
	var dk, dl, dm, bk, dn, h, do, bl, dp, dq, ax, dr, bm, bn, bo, bp int32
	var bq, ds, br, bs, bt, bu, bv, bw, dt, O, P, Q, R, S, du, dv int32
	var dw, w, T, U, V, W, dx, dy, dz, ay, az, aA, aB, aC, dA, dB int32
	var ah, dC, dD, dE, bx, aD, aE, aF, aG, aH, dF, dG, ai, dH, dI, dJ int32
	var by, bz, aI, bA, bB, bC, dK, dL, dM, i, j, k, l, n, o, p int32
	var dN, dO, dP, dQ, dR, dS, x, dT, dU, dV int32
	y = 0
	bD = m.G1
	if bD == 2 {
		goto g
	}
	c = l0
	e = l1
	z = y
	aJ = y
	A = y
	B = y
h:
	bO = m.G1
	if bO == 2 {
		goto i
	}
	g = y
j:
	bV = m.G1
	if bV != 0 {
		goto k
	}
	C = base.B2i32(c == 0)
l:
	bW = m.G1
	if bW == 0 {
		goto m
	}
	q = z
	aO = C
	r = A
	aj = B
n:
	bX = m.G1
	if bX == 0 {
		goto o
	}
	al = aO
	am = aj
p:
	bY = m.G1
	aQ = 0
	if base.B2i32(bY == aQ)|base.B2i32(g == aQ) != 0 {
		goto q
	}
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	E = al
	aR = am
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	an = q
	G = E
	s = r
	d = aR
v:
	b4 = m.G1
	if b4 == 0 {
		goto w
	}
	ap = an
x:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
z:
	b7 = m.G1
	if b7 == 0 {
		goto A
	}
	aW = ap
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	f = e
	v = aW
	I = G
D:
	ca = m.G1
	if ca == 0 {
		goto E
	}
	J = I
	K = s
F:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	Y = v
H:
	ce = m.G1
	if ce == 0 {
		goto I
	}
	Z = Y
	aa = J
	L = K
J:
	cf = m.G1
	if aa != 0 {
		goto K
	}
	a1 = 1
L:
	if a1 != 0 {
		goto M
	}
	as = Z
N:
	cL = m.G1
	if cL == 0 {
		goto O
	}
	t = as
	ab = aa
P:
	cM = m.G1
	if cM == 0 {
		goto Q
	}
	ac = ab
	ad = L
R:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	h = ac
T:
	do = m.G1
	if do == 0 {
		goto U
	}
	bm = t
	bn = ad
V:
	bo = bm
	bp = h
	bq = bn
W:
	ds = m.G1
	if ds == 0 {
		goto X
	}
	bs = f
Y:
	bt = bs
	bu = bo
	bv = bp
	bw = bq
Z:
	dt = m.G1
	if dt == 0 {
		goto aa
	}
	O = bt
	P = bu
	Q = bv
	R = bw
	S = d
b:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 5) != 0 {
		goto ab
	}
ac:
	dw = m.G1
	if dw == 0 {
		goto ad
	}
	w = O
	T = P
	U = Q
	V = R
	W = S
c:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(g == 6) != 0 {
		goto ae
	}
af:
	dz = m.G1
	if dz == 0 {
		goto ag
	}
	ay = w
	az = T
	aA = U
	aB = V
	aC = W
ah:
	dA = m.G1
	if dA == 0 {
		goto ai
	}
	ah = c
aj:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(g == 7) != 0 {
		goto ak
	}
al:
	dE = m.G1
	if dE == 0 {
		goto am
	}
	bx = ah
	aD = ay
	aE = az
	aF = aA
	aG = aB
	aH = aC
an:
	dF = m.G1
	if dF == 0 {
		goto ao
	}
	ai = bx
ap:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(g == 8) != 0 {
		goto aq
	}
ar:
	dJ = m.G1
	if dJ == 0 {
		goto as
	}
	by = ai
	bz = aD
	aI = aE
	bA = aF
	bB = aG
	bC = aH
at:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 9) != 0 {
		goto au
	}
av:
	dM = m.G1
	if dM == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 24
	bH = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bI
	e = bN
	z = bK
	aJ = bJ
	A = bL
	B = bM
	goto h
a:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = p
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = o
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 24
	m.StepsLeft = b
	return 0
i:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	g = bU
	goto j
k:
	C = aJ
	goto l
m:
	if C != 0 {
		O = e
		P = z
		Q = C
		R = A
		S = B
		goto b
	}
	if c&3 != 0 {
		O = e
		P = z
		Q = C
		R = A
		S = B
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = base.B2i32(aK&31 != 12)
	if aK&31 != 12 {
		O = e
		P = z
		Q = aL
		R = A
		S = B
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = aM & -2
	q = aM
	aO = aL
	r = aN
	aj = aN
	goto n
o:
	D = aj
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = base.B2i32(D == 19315800)
	if D == 19315800 {
		E = aP
		aR = D
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if ak != 0 {
		D = ak
		goto ax
	}
	al = aP
	am = ak
	goto p
q:
	m.StepsLeft = b - 1
	Fn4999(m, r, 19315800)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		i = c
		j = e
		k = q
		l = al
		n = r
		o = am
		p = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aS = c + 20
	if q&1 == 0 {
		goto ay
	}
	F = aS
az:
	if e == 0 {
		w = e
		T = q
		U = E
		V = r
		W = F
		goto c
	}
	if e&3 != 0 {
		w = e
		T = q
		U = E
		V = r
		W = F
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b3&31 != 12 {
		w = e
		T = q
		U = E
		V = r
		W = F
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aU = aT & -2
	an = aU
	G = aU
	s = aT
	d = F
	goto v
ay:
	b2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	F = b2
	goto az
w:
	X = an
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 19315800 {
		aW = X
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(X)+52))
	if ao != 0 {
		X = ao
		goto aA
	}
	ap = ao
	goto x
y:
	m.StepsLeft = b - 1
	Fn4999(m, G, 19315800)
	a = m.M
	b = m.StepsLeft
	aV = 1
	b6 = m.G1
	if b6 == aV {
		i = c
		j = e
		k = ap
		l = G
		n = s
		o = d
		p = aV
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aX = e + 20
	if s&1 == 0 {
		goto aB
	}
	H = aX
aC:
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	if aq&1 == 0 {
		ay = H
		az = aq
		aA = G
		aB = s
		aC = d
		goto ah
	}
	f = H
	v = aq
	I = base.B2i32(H == d)
	goto D
aB:
	b9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	H = b9
	goto aC
E:
	if I != 0 {
		bt = f
		bu = v
		bv = I
		bw = s
		goto Z
	}
	if v&64 != 0 {
		bx = c
		aD = f
		aE = v
		aF = I
		aG = s
		aH = d
		goto an
	}
	aY = 20
	J = f + aY
	K = d + aY
	goto F
G:
	m.StepsLeft = b - 1
	cc = Fn1686(m, K, J)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		i = c
		j = f
		k = v
		l = J
		n = K
		o = d
		p = 2
		goto a
	}
	Y = cc
	goto H
I:
	if Y != 0 {
		by = c
		bz = f
		aI = Y
		bA = J
		bB = K
		bC = d
		goto at
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a0 = 2
	Z = a0
	aa = base.B2i32(aZ == a0)
	L = aZ
	goto J
K:
	a1 = cf
	goto L
M:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 3) != 0 {
		goto aD
	}
	ba = Z
aE:
	as = ba
	goto N
aD:
	a2 = 0
	ch = m.G1
	if ch == 2 {
		goto aF
	}
	N = L
	a4 = a2
aG:
	co = m.G1
	if co == 2 {
		goto aH
	}
	a5 = a2
aI:
	cv = m.G1
	if cv == 0 {
		goto aJ
	}
	ar = a4
aK:
	cx = m.G1
	a6 = 0
	if base.B2i32(cx == a6)|base.B2i32(a5 == a6) != 0 {
		goto aL
	}
	a7 = N
aM:
	cA = m.G1
	if cA == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cK = m.G1
	if cK == 1 {
		i = c
		j = f
		k = Z
		l = aa
		n = L
		o = d
		p = 3
		goto a
	}
	ba = a9
	goto aE
aF:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(a3)))
	cn = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	N = cm
	a4 = cn
	goto aG
aO:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = N
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = ar
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 8
	a9 = 0
	goto d
aH:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	a5 = cu
	goto aI
aJ:
	m.StepsLeft = b - 1
	cw = Fn7494(m, N)
	a = m.M
	b = m.StepsLeft
	ar = cw
	goto aK
aL:
	m.StepsLeft = b - 1
	cy = Fn9425(m, ar, N)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto aO
	}
	a7 = cy
	goto aM
aN:
	a9 = a7
	goto d
O:
	bb = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = bc
	ab = base.B2i32(bc == bb)
	goto P
Q:
	if ab != 0 {
		bo = t
		bp = ab
		bq = L
		goto W
	}
	bd = t + 16
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if cN&32 != 0 {
		goto aP
	}
	be = bd
aQ:
	cP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ac = cP
	ad = be
	goto R
aP:
	cO = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = cO
	goto aQ
S:
	at = 0
	cR = m.G1
	if cR == 2 {
		goto aR
	}
	af = ad
	au = ac
	bf = at
	bg = at
aS:
	c0 = m.G1
	if c0 == 2 {
		goto aT
	}
	bh = at
aU:
	c7 = m.G1
	if c7 == 0 {
		goto aV
	}
	av = bf
	aw = bg
aW:
	da = m.G1
	bi = 0
	if base.B2i32(da == bi)|base.B2i32(bh == bi) != 0 {
		goto aX
	}
	bj = af
aY:
	dd = m.G1
	if dd == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dn = m.G1
	if dn == 1 {
		i = c
		j = f
		k = t
		l = ac
		n = ad
		o = d
		p = 4
		goto a
	}
	h = bk
	goto T
aR:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 16
	cV = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(ae)))
	cX = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = cW
	au = cX
	bf = cZ
	bg = cY
	goto aS
a0:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = av
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	bk = 0
	goto e
aT:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bh = c6
	goto aU
aV:
	c8 = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	c9 = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	av = c8
	aw = c9
	goto aW
aX:
	m.StepsLeft = b - 1
	db = Fn9388(m, av, af, au, aw)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto a0
	}
	bj = db
	goto aY
aZ:
	bk = bj
	goto e
U:
	if h == 0 {
		goto f
	}
	if h&3 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	bl = h + 16
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if dp&32 != 0 {
		goto a1
	}
	ax = bl
a2:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ax + dr
	bm = h
	bn = ax
	goto V
a1:
	dq = *(*int32)(unsafe.Add(a, uint32(bl)))
	ax = dq
	goto a2
X:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	bs = br
	goto Y
aa:
	m.StepsLeft = b
	return c
ab:
	m.StepsLeft = b - 1
	Fn5000(m, c, 16849033)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		i = c
		j = O
		k = P
		l = Q
		n = R
		o = S
		p = 5
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn5000(m, w, 16849033)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		i = c
		j = w
		k = T
		l = U
		n = V
		o = W
		p = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dB = *(*int32)(unsafe.Add(a, _consts[21]))
	ah = dB
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4959(m, ah, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		i = ah
		j = ay
		k = az
		l = aA
		n = aB
		o = aC
		p = 7
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	dG = *(*int32)(unsafe.Add(a, _consts[22]))
	ai = dG
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4959(m, ai, 16802718, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		i = ai
		j = aD
		k = aE
		l = aF
		n = aG
		o = aH
		p = 8
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn1806(m, aI, 0)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		i = by
		j = bz
		k = aI
		l = bA
		n = bB
		o = bC
		p = 9
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2071(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, de, df, dg, dh, di, t, dj, dk, dl, dm, dn, c, d, bz, bA int32
	var bB, do, dp, dq, dr, ds, dt, du, f, dv, dw, aM, bC, bD, Y, n int32
	var Z, dx, dy, bE, q, dz, bF, aN, dA, bG, bH, dB, dC, dD, dE, dF int32
	var bI, dG, aO, dH, dI, dJ, dK, dL, dM, dN, bJ, dO, dP, bK, dQ, G int32
	var bL, bM, dR, bN, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, bO, d2 int32
	var d3, d4, d5, d6, A, d7, aa, d8, bP, d9, ea, eb, ec, ed, aP, ee int32
	var ef, eg, ab, H, bQ, eh, I, ei, ej, ek, el, em, en, eo, ep, bR int32
	var bS, bT, eq, er, bU, es, ac, et, eu, ev, ew, ex, ey, aQ, ez, eA int32
	var eB, bV, bW, eC, ad, eD, bX, aR, eE, bY, eF, eG, eH, eI, eJ, bZ int32
	var eK, aS, eL, eM, eN, eO, eP, eQ, eR, b0, eS, eT, b1, eU, J, b2 int32
	var b3, eV, b4, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, b5, e6, e7 int32
	var e8, e9, fa, B, K, fb, b6, fc, fd, fe, ff, fg, aT, fh, fi, e int32
	var b7, fj, fk, fl, fm, fn, fo, fp, C, fq, aU, fr, fs, b8, b9, aV int32
	var ft, ca, fu, fv, cb, fw, fx, D, fy, fz, cc, fA, fB, fC, fD, fE int32
	var fF, fG, fH, fI, cd, fJ, fK, ce, fL, L, N, fM, fN, fO, fP, fQ int32
	var fR, aW, fS, fT, fU, fV, fW, cf, fX, fY, fZ, f0, f1, cg, f2, aX int32
	var f3, f4, f5, f6, f7, f8, f9, ch, ga, gb, ci, gc, E, cj, ck, gd int32
	var cl, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, cm, gr, gs int32
	var gt, gu, gv, r, cn, gw, co, O, gx, gy, P, gz, cp, gA, gB, gC int32
	var ae, gD, af, cq, cr, cs, ct, aY, gE, ag, gF, aZ, gG, gH, gI, gJ int32
	var gK, a0, gL, gM, gN, ah, cu, cv, gO, gP, gQ, gR, gS, gT, gU, cw int32
	var gV, cx, ai, u, gW, cy, a1, a2, a3, gX, cz, gY, gZ, aj, g0, g1 int32
	var cA, cB, cC, g2, cD, g3, cE, g4, g5, g6, g7, g8, g9, a4, ha, hb int32
	var hc, cF, hd, ak, he, hf, hg, al, hh, hi, hj, hk, hl, hm, am, hn int32
	var ho, hp, hq, a5, a6, a7, a8, hr, hs, ht, hu, hv, hw, hx, hy, cG int32
	var cH, hz, hA, hB, hC, hD, hE, hF, an, hG, hH, hI, hJ, hK, cI, a9 int32
	var hL, ao, hM, ba, hN, hO, hP, hQ, hR, bb, hS, hT, hU, ap, cJ, cK int32
	var hV, hW, hX, hY, hZ, h0, h1, cL, h2, cM, aq, v, h3, cN, bc, bd int32
	var be, h4, cO, h5, h6, ar, h7, h8, cP, cQ, cR, h9, cS, ia, cT, ib int32
	var ic, id, ie, ig, ih, bf, ii, ij, ik, cU, il, as, im, in, io, at int32
	var ip, iq, ir, is, it, iu, au, iv, iw, ix, iy, bg, bh, bi, bj, iz int32
	var iA, iB, iC, iD, iE, iF, iG, cV, cW, iH, iI, iJ, iK, iL, iM, iN int32
	var av, iO, iP, iQ, iR, iS, s, Q, iT, iU, iV, iW, iX, cX, cY, iY int32
	var aw, R, ax, iZ, ay, i0, i1, i2, i3, i4, az, i5, i6, i7, i8, bk int32
	var cZ, c0, c1, i9, ja, jb, jc, jd, je, jf, c2, jg, jh, bl, ji, aA int32
	var bm, bn, bo, jj, c3, jk, jl, aB, jm, c4, jn, jo, bp, jp, jq, jr int32
	var js, jt, ju, aC, jv, jw, jx, c5, jy, aD, jz, jA, jB, jC, aE, bq int32
	var br, jD, c6, jE, jF, jG, jH, jI, jJ, jK, bs, jL, jM, jN, jO, jP int32
	var jQ, jR, c7, jS, jT, c8, jU, aF, c9, da, jV, db, jW, jX, jY, jZ int32
	var j0, j1, j2, j3, j4, dc, j5, j6, j7, j8, j9, ka, kb, g, h, i int32
	var j, kc, kd, ke, kf, kg, kh, w, ki, kj, kk int32
	var kl, p, aG, km, aH, aI, kn, ko, kp, aJ, kq, aK, S, x, T, bt int64
	var k int64
	var kr, o, ks, y, kt, ku, bu, bv, kv, bw, bx, dd, kw, U, F, aL float64
	var kx, V, z, W, by, l float64
	X = 0
	de = m.G1
	if de == 2 {
		goto A
	}
	c = l0
	d = l1
	bz = X
	bA = X
	p = 0
	bB = X
	o = float64(0)
B:
	do = m.G1
	if do == 2 {
		goto C
	}
	f = X
D:
	dv = m.G1
	if dv == 0 {
		goto E
	}
	Y = bz
	n = bA
	Z = bB
F:
	dx = m.G1
	if dx == 0 {
		goto G
	}
	q = Y
H:
	dz = m.G1
	if dz == 0 {
		goto I
	}
	aN = d
	aG = p
J:
	dA = m.G1
	bG = 0
	if base.B2i32(dA == bG)|base.B2i32(f == bG) != 0 {
		goto K
	}
L:
	d6 = m.G1
	if d6 == 0 {
		goto b
	}
	A = aN
	aI = aG
M:
	d7 = m.G1
	if d7 != 0 {
		goto N
	}
	aa = n + 16
O:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(f == 1) != 0 {
		goto P
	}
	ad = aa
Q:
	eD = m.G1
	if eD == 0 {
		goto R
	}
	aR = ad
	aJ = aI
S:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(f == 2) != 0 {
		goto T
	}
U:
	fa = m.G1
	if fa == 0 {
		goto b
	}
	B = A
	K = aR
	S = aJ
k:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	aL = o
W:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
Y:
	gv = m.G1
	if gv == 0 {
		goto b
	}
	r = B
	cn = K
	x = S
	z = aL
Z:
	gw = m.G1
	if gw == 0 {
		goto aa
	}
	P = cn
ab:
	gz = m.G1
	if P != 0 {
		goto ac
	}
	cp = 1
ad:
	if cp != 0 {
		goto ae
	}
	ct = r
	aY = P
af:
	gE = m.G1
	if gE != 0 {
		goto ag
	}
	ag = n + 28
ah:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
	ak = ag
aj:
	he = m.G1
	if he == 0 {
		goto ak
	}
	al = aY
al:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(f == 7) != 0 {
		goto am
	}
an:
	hK = m.G1
	if hK == 0 {
		goto b
	}
	cI = ak
	a9 = al
ao:
	hL = m.G1
	if hL != 0 {
		goto ap
	}
	ao = n + 28
aq:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(f == 8) != 0 {
		goto ar
	}
	as = ao
as:
	im = m.G1
	if im == 0 {
		goto at
	}
	at = a9
au:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(f == 9) != 0 {
		goto av
	}
aw:
	iS = m.G1
	if iS == 0 {
		goto b
	}
	s = as
	Q = at
	T = x
	W = z
l:
	iT = m.G1
	if iT == 0 {
		goto ax
	}
	R = c
	ax = s
ay:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(f == 10) != 0 {
		goto az
	}
	aD = ax
aA:
	jz = m.G1
	if jz == 0 {
		goto aB
	}
aC:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(f == 11) != 0 {
		goto aD
	}
aE:
	jC = m.G1
	if jC == 0 {
		goto aF
	}
	aE = R
	bq = aD
	br = Q
	bt = T
	by = W
m:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(f == 12) != 0 {
		goto aG
	}
b:
	kb = m.G1
	if kb == 0 {
		goto aH
	}
aI:
	m.StepsLeft = b
	return
A:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 36
	di = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(t)))
	dk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(t)+12))
	kl = *(*int64)(unsafe.Add(a, uint32(t)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(t)+24))
	kr = *(*float64)(unsafe.Add(a, uint32(t)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = dj
	d = dn
	bz = dk
	bA = dl
	p = kl
	bB = dm
	o = kr
	goto B
a:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = j
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = Z
	*(*float64)(unsafe.Add(a, uint32(w)+28)) = l
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 36
	m.StepsLeft = b
	return
C:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	f = du
	goto D
E:
	dw = m.G0
	aM = dw - 32
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+28)) = d
	bC = 0
	bD = base.B2i32(d == bC)
	Y = bD
	n = aM
	Z = bD | base.B2i32(d&3 != bC)
	goto F
G:
	if Z == 0 {
		goto aJ
	}
	switch base.I32_rotl(d, int32(31)) {
	case 0, 3, 5:
		s = d
		Q = Y
		T = p
		W = o
		goto l
	case 1:
		aE = c
		bq = d
		br = Y
		bt = p
		by = o
		goto m
	default:
	}
	bE = d&1 | 20
aK:
	q = bE - 4
	goto H
aJ:
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	bE = dy & 31
	goto aK
I:
	switch q {
	case 0:
		B = d
		K = q
		S = p
		goto k
	case 1:
		r = d
		cn = q
		x = p
		z = o
		goto Z
	default:
		s = d
		Q = q
		T = p
		W = o
		goto l
	case 6:
		A = d
		aI = p
		goto M
	case 13:
		aE = c
		bq = d
		br = q
		bt = p
		by = o
		goto m
	case 17:
	}
	bF = d >> 1
	aN = bF
	aG = base.I64_extend_i32_s(bF)
	goto J
K:
	bH = 0
	dB = m.G1
	if dB == 2 {
		goto aL
	}
	aO = c
	aH = aG
aM:
	dH = m.G1
	if dH == 2 {
		goto aN
	}
	bJ = bH
aO:
	dO = m.G1
	dP = m.G1
	if dP != 0 {
		goto aP
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aO)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+17)))
	G = bK
	bL = base.B2i32(dQ&144 == 0)
aQ:
	if bL != 0 {
		goto aR
	}
	bM = 1
aS:
	if bM != 0 {
		goto aT
	}
aU:
	dU = m.G1
	if dU == 0 {
		goto aV
	}
f:
	d5 = m.G1
	if d5 == 1 {
		g = c
		h = aN
		i = q
		k = aG
		l = o
		j = 0
		goto a
	}
	goto L
aL:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 12
	dF = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(bI)))
	km = *(*int64)(unsafe.Add(a, uint32(bI)+4))
	aO = dG
	aH = km
	goto aM
aW:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = G
	*(*int64)(unsafe.Add(a, uint32(bO)+4)) = aH
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 12
	goto f
aN:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bJ = dN
	goto aO
aP:
	G = aO
	bL = bH
	goto aQ
aR:
	bM = dO
	goto aS
aT:
	dR = m.G1
	bN = 0
	if base.B2i32(dR == bN)|base.B2i32(bJ == bN) != 0 {
		goto aX
	}
aY:
	dT = m.G1
	if dT == 0 {
		goto f
	}
	goto aU
aX:
	m.StepsLeft = b - 1
	Fn2237(m, G, aH)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto aW
	}
	goto aY
aV:
	dV = 4
	*(*uint16)(unsafe.Add(a, uint32(G)+16)) = uint16(dV)
	*(*int64)(unsafe.Add(a, uint32(G))) = aH
	goto f
N:
	aa = q
	goto O
P:
	bP = 0
	d9 = m.G1
	if d9 == 2 {
		goto aZ
	}
	ab = A
	H = aa
	bQ = bP
a0:
	eh = m.G1
	if eh != 0 {
		goto a1
	}
	I = 0
a2:
	ei = m.G1
	ej = m.G1
	if ej == 2 {
		goto a3
	}
	bR = bP
a4:
	if base.B2i32(ei == 0)|base.B2i32(bR == 0) != 0 {
		goto a5
	}
	bU = ab
a6:
	es = m.G1
	if es == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bW = 1
	eC = m.G1
	if eC == bW {
		g = c
		h = A
		i = aa
		k = aI
		l = o
		j = bW
		goto a
	}
	ad = bV
	goto Q
a8:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bT
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ab
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = I
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	bV = 0
	goto n
aZ:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 12
	ed = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(aP)))
	ef = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ab = ee
	H = ef
	bQ = eg
	goto a0
a1:
	I = bQ
	goto a2
a3:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bR = ep
	goto a4
a5:
	bS = 1
	bT = 0
	m.StepsLeft = b - 1
	eq = Fn4122(m, ab, H, bS, 8, bT, 192)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == bS {
		goto a8
	}
	bU = eq
	goto a6
a7:
	switch bU + 2 {
	case 0, 4:
		ac = I
		goto g
	case 1:
		goto a9
	default:
	case 3:
		goto ba
	}
o:
	ac = 1
g:
	bV = ac
	goto n
a9:
	ko = *(*int64)(unsafe.Add(a, uint32(H)))
	if 0 <= ko {
		ac = I
		goto g
	}
	goto o
ba:
	kn = *(*int64)(unsafe.Add(a, uint32(H)))
	if 0 <= kn {
		goto o
	}
	ac = I
	goto g
R:
	bX = base.B2i32(ad == 0)
	if ad == 0 {
		B = A
		K = bX
		S = aI
		goto k
	}
	kp = *(*int64)(unsafe.Add(a, uint32(n)+16))
	aR = bX
	aJ = kp
	goto S
T:
	bY = 0
	eF = m.G1
	if eF == 2 {
		goto bb
	}
	aS = c
	aK = aJ
bc:
	eL = m.G1
	if eL == 2 {
		goto bd
	}
	b0 = bY
be:
	eS = m.G1
	eT = m.G1
	if eT != 0 {
		goto bf
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+17)))
	J = b1
	b2 = base.B2i32(eU&144 == 0)
bg:
	if b2 != 0 {
		goto bh
	}
	b3 = 1
bi:
	if b3 != 0 {
		goto bj
	}
bk:
	eY = m.G1
	if eY == 0 {
		goto bl
	}
h:
	e9 = m.G1
	if e9 == 1 {
		g = c
		h = A
		i = aR
		k = aJ
		l = o
		j = 2
		goto a
	}
	goto U
bb:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	kq = *(*int64)(unsafe.Add(a, uint32(bZ)+4))
	aS = eK
	aK = kq
	goto bc
bm:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = J
	*(*int64)(unsafe.Add(a, uint32(b5)+4)) = aK
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 12
	goto h
bd:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	b0 = eR
	goto be
bf:
	J = aS
	b2 = bY
	goto bg
bh:
	b3 = eS
	goto bi
bj:
	eV = m.G1
	b4 = 0
	if base.B2i32(eV == b4)|base.B2i32(b0 == b4) != 0 {
		goto bn
	}
bo:
	eX = m.G1
	if eX == 0 {
		goto h
	}
	goto bk
bn:
	m.StepsLeft = b - 1
	Fn2237(m, J, aK)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		goto bm
	}
	goto bo
bl:
	eZ = 4
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(eZ)
	*(*int64)(unsafe.Add(a, uint32(J))) = aK
	goto h
V:
	b6 = 0
	fc = m.G1
	if fc == 2 {
		goto bp
	}
	e = B
	b7 = b6
	y = float64(0)
bq:
	fj = m.G1
	if fj == 2 {
		goto br
	}
	C = b6
bs:
	fq = m.G1
	if fq != 0 {
		goto bt
	}
	aU = base.B2i32(e == 0)
bu:
	fr = m.G1
	if fr == 0 {
		goto bv
	}
	aV = aU
bw:
	ft = m.G1
	ca = 0
	if base.B2i32(ft == ca)|base.B2i32(C == ca) != 0 {
		goto bx
	}
by:
	fv = m.G1
	if fv == 0 {
		goto bz
	}
	cb = aV
bA:
	fw = m.G1
	if fw == 0 {
		goto bB
	}
	D = cb
bC:
	fy = m.G1
	if fy == 0 {
		goto bD
	}
bE:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(C == 1) != 0 {
		goto bF
	}
	bu = y
bG:
	fB = m.G1
	if fB == 0 {
		goto bH
	}
	bv = bu
bI:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(C == 2) != 0 {
		goto bJ
	}
	bw = bv
bK:
	fE = m.G1
	if fE == 0 {
		goto bL
	}
	bx = bw
bM:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(C == 3) != 0 {
		goto bN
	}
bO:
	fH = m.G1
	if fH == 0 {
		goto bP
	}
	dd = bx
bQ:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(C == 4) != 0 {
		goto bR
	}
	ce = e
bS:
	fL = m.G1
	if fL == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fV = m.G1
	if fV == 1 {
		g = c
		h = B
		i = K
		k = S
		l = o
		j = 3
		goto a
	}
	aL = F
	goto W
bp:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 16
	fg = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(aT)))
	ks = *(*float64)(unsafe.Add(a, uint32(aT)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	e = fh
	b7 = fi
	y = ks
	goto bq
d:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = N
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = e
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = L
	*(*float64)(unsafe.Add(a, uint32(aW)+8)) = U
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 16
	F = float64(0)
	goto c
br:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	C = fp
	goto bs
bt:
	aU = b7
	goto bu
bv:
	if aU == 0 {
		goto bU
	}
bV:
	b8 = 0
	b9 = base.B2i32(e&1 == b8)
	if b9 == b8 {
		goto bW
	}
	aV = b9
	goto bw
bU:
	fs = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		cb = fs
		goto bA
	}
	goto bV
bW:
	F = base.F64_convert_i32_s(e >> 1)
	goto c
bx:
	m.StepsLeft = b - 1
	Fn5021(m, e, 16798889)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		L = aV
		U = y
		N = 0
		goto d
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	fx = *(*int32)(unsafe.Add(a, uint32(e)))
	D = fx&31 - 4
	goto bC
bD:
	switch D {
	case 0:
		goto bX
	case 1:
		bx = y
		goto bM
	default:
		dd = y
		goto bQ
	case 6:
	case 11:
		bv = y
		goto bI
	}
	goto bE
bX:
	kt = *(*float64)(unsafe.Add(a, uint32(e+12)))
	F = kt
	goto c
bF:
	m.StepsLeft = b - 1
	ku = Fn4156(m, e)
	a = m.M
	b = m.StepsLeft
	cc = 1
	fA = m.G1
	if fA == cc {
		L = D
		U = y
		N = cc
		goto d
	}
	bu = ku
	goto bG
bH:
	F = bu
	goto c
bJ:
	m.StepsLeft = b - 1
	kv = Fn7560(m, e)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		L = D
		U = bv
		N = 2
		goto d
	}
	bw = kv
	goto bK
bL:
	F = bw
	goto c
bN:
	m.StepsLeft = b - 1
	Fn5021(m, e, 16798889)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		L = D
		U = bx
		N = 3
		goto d
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	cd = 4
	m.StepsLeft = b - 1
	fJ = Fn7537(m, e, cd, 16798889, 3505)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		L = D
		U = dd
		N = cd
		goto d
	}
	ce = fJ
	goto bS
bT:
	kw = *(*float64)(unsafe.Add(a, uint32(ce+12)))
	F = kw
	goto c
X:
	cf = 0
	fX = m.G1
	if fX == 2 {
		goto bY
	}
	aX = c
	V = aL
bZ:
	f3 = m.G1
	if f3 == 2 {
		goto b0
	}
	ch = cf
b1:
	ga = m.G1
	gb = m.G1
	if gb != 0 {
		goto b2
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aX)))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+17)))
	E = ci
	cj = base.B2i32(gc&144 == 0)
b3:
	if cj != 0 {
		goto b4
	}
	ck = 1
b5:
	if ck != 0 {
		goto b6
	}
b7:
	gg = m.G1
	if gg == 0 {
		goto b8
	}
p:
	gi = m.G1
	if base.B2i32(gi == 0)&base.F64_eq(V, V) != 0 {
		goto b9
	}
q:
	gu = m.G1
	if gu == 1 {
		g = c
		h = B
		i = K
		k = S
		l = aL
		j = 4
		goto a
	}
	goto Y
bY:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 12
	f1 = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	kx = *(*float64)(unsafe.Add(a, uint32(cg)+4))
	aX = f2
	V = kx
	goto bZ
ca:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = 0
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = E
	*(*float64)(unsafe.Add(a, uint32(cm)+4)) = V
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 12
	goto q
b0:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ch = f9
	goto b1
b2:
	E = aX
	cj = cf
	goto b3
b4:
	ck = ga
	goto b5
b6:
	gd = m.G1
	cl = 0
	if base.B2i32(gd == cl)|base.B2i32(ch == cl) != 0 {
		goto cb
	}
cc:
	gf = m.G1
	if gf == 0 {
		goto p
	}
	goto b7
cb:
	m.StepsLeft = b - 1
	Fn2239(m, E)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		goto ca
	}
	goto cc
b8:
	gh = 1
	*(*uint16)(unsafe.Add(a, uint32(E)+16)) = uint16(gh)
	goto p
b9:
	gj = 8
	*(*uint16)(unsafe.Add(a, uint32(E)+16)) = uint16(gj)
	*(*float64)(unsafe.Add(a, uint32(E))) = V
	goto q
aa:
	if Z == 0 {
		goto cd
	}
	switch r {
	case 0:
		O = 20116356
		goto e
	default:
	case 2:
		goto ce
	case 6:
		goto cf
	}
	if r&1 != 0 {
		goto cg
	}
	co = 20117852
ch:
	O = co
e:
	gx = *(*int32)(unsafe.Add(a, uint32(O)))
	gy = *(*int32)(unsafe.Add(a, _consts[23]))
	P = base.B2i32(gx == gy)
	goto ab
cd:
	O = r + 4
	goto e
cf:
	O = 20116352
	goto e
ce:
	O = 20116348
	goto e
cg:
	co = 20116284
	goto ch
ac:
	cp = gz
	goto ad
ae:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(f == 5) != 0 {
		goto ci
	}
	ae = r
cj:
	gD = m.G1
	if gD == 0 {
		goto ck
	}
	cr = ae
	cs = P
cl:
	ct = cr
	aY = cs
	goto af
ci:
	m.StepsLeft = b - 1
	gB = Fn4484(m, r)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		g = c
		h = r
		i = P
		k = x
		l = z
		j = 5
		goto a
	}
	ae = gB
	goto cj
ck:
	af = 0
	cq = base.B2i32(af != ae)
	if af != ae {
		cI = cq
		a9 = af
		goto ao
	}
	cr = cq
	cs = af
	goto cl
ag:
	ag = ct
	goto ah
ai:
	aZ = 0
	gG = m.G1
	if gG == 2 {
		goto cm
	}
	ah = ag
	cu = aZ
	cv = aZ
cn:
	gO = m.G1
	if gO == 2 {
		goto co
	}
	cw = aZ
cp:
	gV = m.G1
	if gV == 0 {
		goto cq
	}
	ai = cu
	u = cv
cr:
	gW = m.G1
	if gW == 0 {
		goto cs
	}
	a3 = ai
ct:
	gX = m.G1
	cz = 0
	if base.B2i32(gX == cz)|base.B2i32(cw == cz) != 0 {
		goto cu
	}
	aj = u
cv:
	g0 = m.G1
	if g0 == 0 {
		goto cw
	}
	cA = a3
cx:
	cB = cA
	cC = aj
cy:
	g2 = m.G1
	if g2 == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hd = m.G1
	if hd == 1 {
		g = c
		h = ag
		i = aY
		k = x
		l = z
		j = 6
		goto a
	}
	ak = cF
	goto aj
cm:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 12
	gK = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(a0)))
	gM = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	ah = gL
	cu = gN
	cv = gM
	goto cn
cA:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = 0
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ah
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a3
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 12
	cF = 0
	goto r
co:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	cw = gU
	goto cp
cq:
	cx = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = base.B2i32(cx == 0)
	u = cx
	goto cr
cs:
	if ai != 0 {
		a2 = ai
		goto s
	}
	cy = u & 3
	if cy != 0 {
		a2 = cy
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a1&31 == 5 {
		cB = a1
		cC = u
		goto cy
	}
	a2 = a1
s:
	a3 = a2
	goto ct
cu:
	m.StepsLeft = b - 1
	gY = Fn7537(m, u, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		goto cA
	}
	aj = gY
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj
	g1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	cA = g1
	goto cx
cz:
	cD = cC + 16
	if cB&8192 != 0 {
		goto cB
	}
	cE = cD
cC:
	cF = cE
	goto r
cB:
	g3 = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = g3
	goto cC
ak:
	hf = *(*int32)(unsafe.Add(a, uint32(n)+28))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+12))
	al = hg
	goto al
am:
	hi = m.G1
	if hi == 2 {
		goto cD
	}
	a5 = c
	a6 = ak
	a7 = al
	a8 = -1
cE:
	hr = m.G1
	hs = m.G1
	if hs == 2 {
		goto cF
	}
	cG = 0
cG:
	if base.B2i32(hr == 0)|base.B2i32(cG == 0) != 0 {
		goto cH
	}
t:
	hJ = m.G1
	if hJ == 1 {
		g = c
		h = ak
		i = al
		k = x
		l = z
		j = 7
		goto a
	}
	goto an
cD:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 16
	hm = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(am)))
	ho = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(am)+12))
	a5 = hn
	a6 = ho
	a7 = hp
	a8 = hq
	goto cE
cI:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = cH
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a5
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a8
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 16
	goto t
cF:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	cG = hy
	goto cG
cH:
	cH = 0
	m.StepsLeft = b - 1
	Fn2323(m, a5, a6, a7, cH, a8)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		goto cI
	}
	goto t
ap:
	ao = cI
	goto aq
ar:
	ba = 0
	hN = m.G1
	if hN == 2 {
		goto cJ
	}
	ap = ao
	cJ = ba
	cK = ba
cK:
	hV = m.G1
	if hV == 2 {
		goto cL
	}
	cL = ba
cM:
	h2 = m.G1
	if h2 == 0 {
		goto cN
	}
	aq = cJ
	v = cK
cO:
	h3 = m.G1
	if h3 == 0 {
		goto cP
	}
	be = aq
cQ:
	h4 = m.G1
	cO = 0
	if base.B2i32(h4 == cO)|base.B2i32(cL == cO) != 0 {
		goto cR
	}
	ar = v
cS:
	h7 = m.G1
	if h7 == 0 {
		goto cT
	}
	cP = be
cU:
	cQ = cP
	cR = ar
cV:
	h9 = m.G1
	if h9 == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	il = m.G1
	if il == 1 {
		g = c
		h = ao
		i = a9
		k = x
		l = z
		j = 8
		goto a
	}
	as = cU
	goto as
cJ:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 12
	hR = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(bb)))
	hT = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	ap = hS
	cJ = hU
	cK = hT
	goto cK
cX:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = 0
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ap
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = be
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 12
	cU = 0
	goto u
cL:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	cL = h1
	goto cM
cN:
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = base.B2i32(cM == 0)
	v = cM
	goto cO
cP:
	if aq != 0 {
		bd = aq
		goto v
	}
	cN = v & 3
	if cN != 0 {
		bd = cN
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if bc&31 == 5 {
		cQ = bc
		cR = v
		goto cV
	}
	bd = bc
v:
	be = bd
	goto cQ
cR:
	m.StepsLeft = b - 1
	h5 = Fn7537(m, v, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		goto cX
	}
	ar = h5
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar
	h8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	cP = h8
	goto cU
cW:
	cS = cR + 16
	if cQ&8192 != 0 {
		goto cY
	}
	cT = cS
cZ:
	cU = cT
	goto u
cY:
	ia = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = ia
	goto cZ
at:
	in = *(*int32)(unsafe.Add(a, uint32(n)+28))
	io = *(*int32)(unsafe.Add(a, uint32(in)+12))
	at = io
	goto au
av:
	iq = m.G1
	if iq == 2 {
		goto c0
	}
	bg = c
	bh = as
	bi = at
	bj = -1
c1:
	iz = m.G1
	iA = m.G1
	if iA == 2 {
		goto c2
	}
	cV = 0
c3:
	if base.B2i32(iz == 0)|base.B2i32(cV == 0) != 0 {
		goto c4
	}
w:
	iR = m.G1
	if iR == 1 {
		g = c
		h = as
		i = at
		k = x
		l = z
		j = 9
		goto a
	}
	goto aw
c0:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 16
	iu = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(au)))
	iw = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(au)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bg = iv
	bh = iw
	bi = ix
	bj = iy
	goto c1
c5:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = 0
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bg
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bj
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 16
	goto w
c2:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	cV = iG
	goto c3
c4:
	cW = 1
	m.StepsLeft = b - 1
	Fn2323(m, bg, bh, bi, cW, bj)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == cW {
		goto c5
	}
	goto w
ax:
	iU = *(*int32)(unsafe.Add(a, _consts[24]))
	if s == 0 {
		goto x
	}
	if s&3 != 0 {
		goto x
	}
	iV = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aw = iV
i:
	R = iU
	ax = aw
	goto ay
x:
	switch s {
	case 0:
		cY = 20116356
		goto c6
	default:
	case 2:
		goto c7
	case 6:
		goto c8
	}
	if s&1 != 0 {
		goto c9
	}
	cX = 20117852
da:
	cY = cX
c6:
	iY = *(*int32)(unsafe.Add(a, uint32(cY)))
	aw = iY
	goto i
c8:
	iX = *(*int32)(unsafe.Add(a, _consts[25]))
	aw = iX
	goto i
c7:
	iW = *(*int32)(unsafe.Add(a, _consts[26]))
	aw = iW
	goto i
c9:
	cX = 20116284
	goto da
az:
	ay = 0
	i0 = m.G1
	if i0 == 2 {
		goto db
	}
	bk = ax
	cZ = ay
	c0 = ay
	c1 = ay
dc:
	i9 = m.G1
	if i9 == 2 {
		goto dd
	}
	c2 = ay
de:
	jg = m.G1
	if jg == 0 {
		goto df
	}
	aA = bk
	bm = cZ
	bn = c0
	bo = c1
dg:
	jj = m.G1
	c3 = 0
	if base.B2i32(jj == c3)|base.B2i32(c2 == c3) != 0 {
		goto dh
	}
	aB = aA
di:
	jm = m.G1
	if jm == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jy = m.G1
	if jy == 1 {
		g = R
		h = ax
		i = Q
		k = T
		l = W
		j = 10
		goto a
	}
	aD = c5
	goto aA
db:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 16
	i4 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(az)))
	i6 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	bk = i5
	cZ = i8
	c0 = i6
	c1 = i7
	goto dc
dk:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = 0
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bm
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 16
	c5 = 0
	goto y
dd:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	c2 = jf
	goto de
df:
	jh = m.G0
	bl = jh - 16
	m.G0 = bl
	m.StepsLeft = b - 1
	ji = Fn7493(m, bk)
	a = m.M
	b = m.StepsLeft
	aA = ji
	bm = bl + 15
	bn = 0
	bo = bl
	goto dg
dh:
	m.StepsLeft = b - 1
	jk = Fn10462(m, aA, bm, 4850)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		goto dk
	}
	aB = jk
	goto di
dj:
	if aB == 2 {
		bp = bn
		goto z
	}
	c4 = aB + 16
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	if jn&32 == 0 {
		bp = c4
		goto z
	}
	jo = *(*int32)(unsafe.Add(a, uint32(c4)))
	bp = jo
z:
	m.G0 = bo + 16
	c5 = bp
	goto y
aB:
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4959(m, R, 16813645, n)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		g = R
		h = aD
		i = Q
		k = T
		l = W
		j = 11
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	c6 = 0
	jE = m.G1
	if jE == 2 {
		goto dl
	}
	bs = aE
dm:
	jL = m.G1
	if jL == 2 {
		goto dn
	}
	c7 = c6
do:
	jS = m.G1
	jT = m.G1
	if jT != 0 {
		goto dp
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+17)))
	aF = c8
	c9 = base.B2i32(jU&144 == 0)
dq:
	if c9 != 0 {
		goto dr
	}
	da = 1
ds:
	if da != 0 {
		goto dt
	}
du:
	jY = m.G1
	if jY == 0 {
		goto dv
	}
j:
	ka = m.G1
	if ka == 1 {
		g = aE
		h = bq
		i = br
		k = bt
		l = by
		j = 12
		goto a
	}
	goto b
dl:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	bs = jK
	goto dm
dw:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = 0
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	dc = 4
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + dc
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = aF
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + dc
	goto j
dn:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 4
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	c7 = jR
	goto do
dp:
	aF = bs
	c9 = c6
	goto dq
dr:
	da = jS
	goto ds
dt:
	jV = m.G1
	db = 0
	if base.B2i32(jV == db)|base.B2i32(c7 == db) != 0 {
		goto dx
	}
dy:
	jX = m.G1
	if jX == 0 {
		goto j
	}
	goto du
dx:
	m.StepsLeft = b - 1
	Fn2239(m, aF)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		goto dw
	}
	goto dy
dv:
	jZ = 1
	*(*uint16)(unsafe.Add(a, uint32(aF)+16)) = uint16(jZ)
	goto j
aH:
	m.G0 = n + 32
	goto aI
}
func Fn2168(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aH, aI, aJ, aK, aL, p, aM, aN, aO, aP, aQ, aR, q, B, Y int32
	var N, O, Z, aS, aT, aU, aV, aW, aX, aY, g, aZ, aa, a0, c, C int32
	var r, a1, ab, e, ac, w, D, a2, a3, x, a4, ad, a5, ae, a6, a7 int32
	var a8, P, af, a9, ag, ba, d, Q, s, bb, bc, ah, bd, ai, be, y int32
	var bf, aj, bg, ak, bh, bi, bj, bk, bl, E, bm, bn, F, bo, bp, bq int32
	var R, br, bs, bt, bu, bv, al, am, an, bw, bx, G, by, bz, z, bA int32
	var ao, ap, aq, bB, ar, bC, as, at, S, T, bD, H, au, av, aw, bE int32
	var ax, ay, I, az, h, aA, U, bF, bG, V, bH, f, bI, bJ, bK, aB int32
	var bL, aC, bM, i, A, bN, aD, bO, bP, bQ, bR, bS, J, bT, bU, K int32
	var bV, bW, bX, W, bY, bZ, b0, b1, b2, aE, aF, aG, b3, b4, L, b5 int32
	var b6, t, b7, X, b8, j, k, l, n, o, b9, ca, cb, cc, cd, ce int32
	var u, cf, cg, ch int32
	_, _, _, _ = bs, bu, bZ, b1
	v = 0
	aH = m.G1
	if aH == 2 {
		goto e
	}
	q = l0
	B = l1
	Y = v
	N = v
	O = v
	Z = v
f:
	aS = m.G1
	if aS == 2 {
		goto g
	}
	g = v
h:
	aZ = m.G1
	if aZ == 0 {
		goto i
	}
	c = B
	C = Y
	r = Z
j:
	a1 = m.G1
	if C != 0 {
		goto k
	}
	ab = 1
l:
	if ab != 0 {
		goto m
	}
	ax = q
	ay = C
	I = N
	az = O
n:
	h = ax
	aA = ay
	U = az
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = m.G1
	if bF == 0 {
		goto p
	}
	V = aA
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	i = V
	A = U
s:
	bN = m.G1
	if A != 0 {
		goto t
	}
	aD = 1
u:
	if aD != 0 {
		goto v
	}
w:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	J = A
y:
	bT = m.G1
	if bT == 0 {
		goto z
	}
	K = J
A:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(g == 5) != 0 {
		goto B
	}
	W = K
C:
	bY = m.G1
	if bY == 0 {
		goto D
	}
	aF = W
E:
	aG = aF
F:
	b3 = m.G1
	if b3 == 0 {
		goto G
	}
	L = aG
H:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 6) != 0 {
		goto I
	}
J:
	t = L
b:
	b7 = m.G1
	if b7 == 0 {
		goto K
	}
c:
	m.StepsLeft = b
	return
e:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 24
	aL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = aM
	B = aR
	Y = aN
	N = aO
	O = aP
	Z = aQ
	goto f
a:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = o
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = r
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 24
	m.StepsLeft = b
	return
g:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	g = aY
	goto h
i:
	if q == 0 {
		goto c
	}
	if B == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)+552))
	c = aa
	C = a0
	r = B*40 + q
	goto j
k:
	ab = a1
	goto l
m:
	e = q
	ac = C
	w = N
	D = O
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = m.G1
	if a2 == 0 {
		goto M
	}
	x = ac
N:
	a4 = m.G1
	if x != 0 {
		goto O
	}
	ad = 1
P:
	if ad != 0 {
		goto Q
	}
R:
	a8 = m.G1
	if a8 == 0 {
		goto S
	}
	d = x
	Q = w
	s = D
T:
	bb = m.G1
	if bb == 0 {
		goto U
	}
	y = Q
V:
	bf = m.G1
	if y != 0 {
		goto W
	}
	aj = 1
X:
	if aj != 0 {
		goto Y
	}
Z:
	bj = m.G1
	if bj == 0 {
		goto aa
	}
	E = y
ab:
	bm = m.G1
	if bm == 0 {
		goto ac
	}
	F = E
ad:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(g == 2) != 0 {
		goto ae
	}
	R = F
af:
	br = m.G1
	if br == 0 {
		goto ag
	}
	am = R
ah:
	an = am
ai:
	bw = m.G1
	if bw == 0 {
		goto aj
	}
	G = an
ak:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 3) != 0 {
		goto al
	}
am:
	z = G
d:
	bA = m.G1
	if bA == 0 {
		goto an
	}
ao:
	ao = d
	ap = z
	aq = s
ap:
	bB = m.G1
	if bB == 0 {
		goto aq
	}
	as = ao
ar:
	at = as
	S = ap
	T = aq
as:
	bD = m.G1
	if bD == 0 {
		goto at
	}
	av = e
	aw = at
au:
	bE = m.G1
	if bE == 0 {
		goto c
	}
	ax = av
	ay = aw
	I = S
	az = T
	goto n
M:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	x = base.B2i32(a3&144 == 0)
	goto N
O:
	ad = a4
	goto P
Q:
	a5 = m.G1
	ae = 0
	if base.B2i32(a5 == ae)|base.B2i32(g == ae) != 0 {
		goto av
	}
aw:
	a7 = m.G1
	if a7 == 0 {
		ao = x
		ap = w
		aq = D
		goto ap
	}
	goto R
av:
	m.StepsLeft = b - 1
	Fn2307(m, e)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		j = e
		k = x
		l = w
		n = D
		o = 0
		goto a
	}
	goto aw
S:
	P = e + 24
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	a9 = base.B2i32(af == 0)
	if af == 0 {
		at = a9
		S = w
		T = P
		goto as
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+32)))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+380))
	d = ag
	Q = base.B2i32(uint32(ba) <= uint32(ag))
	s = P
	goto T
U:
	if Q != 0 {
		goto ax
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bc) <= uint32(d) {
		goto ay
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(bd)) {
		ai = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = ai
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		z = ai
		goto d
	}
ax:
	be = *(*int32)(unsafe.Add(a, uint32(c)+552))
	y = base.B2i32(be == 0)
	goto V
ay:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	z = ah
	goto d
W:
	aj = bf
	goto X
Y:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 1) != 0 {
		goto az
	}
aA:
	bi = m.G1
	if bi == 0 {
		z = y
		goto d
	}
	goto Z
az:
	m.StepsLeft = b - 1
	Fn2165(m, c, d)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bh = m.G1
	if bh == ak {
		j = e
		k = d
		l = y
		n = s
		o = ak
		goto a
	}
	goto aA
aa:
	bk = base.B2i32(d == 0)
	if d == 0 {
		z = bk
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, _consts[27]))
	E = base.B2i32(bl == 0)
	goto ab
ac:
	if E != 0 {
		an = E
		goto ai
	}
	bn = *(*int32)(unsafe.Add(a, _consts[28]))
	F = bn
	goto ad
ae:
	m.StepsLeft = b - 1
	bp = m.T0[F].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		j = e
		k = d
		l = F
		n = s
		o = 2
		goto a
	}
	R = bp
	goto af
ag:
	bs = 20090600
	bt = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bt - R
	bu = 20090636
	bv = *(*int32)(unsafe.Add(a, _consts[30]))
	al = bv - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = al
	am = al
	goto ah
aj:
	bx = *(*int32)(unsafe.Add(a, _consts[31]))
	G = bx
	goto ak
al:
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = e
		k = d
		l = G
		n = s
		o = 3
		goto a
	}
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	goto ao
aq:
	ar = e + 16
	bC = 0
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(bC)
	as = ar
	goto ar
at:
	H = e + 40
	au = base.B2i32(uint32(H) < uint32(r))
	if uint32(H) < uint32(r) {
		e = H
		ac = au
		w = S
		D = T
		goto L
	}
	av = H
	aw = au
	goto au
p:
	bG = *(*int32)(unsafe.Add(a, uint32(h+24)))
	V = base.B2i32(bG == 0)
	goto q
r:
	if V != 0 {
		t = U
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(h+32)))
	bI = base.B2i32(f == 0)
	if f == 0 {
		t = bI
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bJ) <= uint32(f) {
		goto aB
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bK) <= uint32(f) {
		goto aC
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(f) < uint32(bL)) {
		aC = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = aC
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = f
		t = aC
		goto b
	}
aB:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+552))
	i = f
	A = base.B2i32(bM == 0)
	goto s
aC:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = f
	t = aB
	goto b
t:
	aD = bN
	goto u
v:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 4) != 0 {
		goto aD
	}
aE:
	bQ = m.G1
	if bQ == 0 {
		t = A
		goto b
	}
	goto w
aD:
	m.StepsLeft = b - 1
	Fn2165(m, c, i)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		j = h
		k = i
		l = I
		n = A
		o = 4
		goto a
	}
	goto aE
x:
	bS = *(*int32)(unsafe.Add(a, _consts[27]))
	J = base.B2i32(bS == 0)
	goto y
z:
	if J != 0 {
		aG = J
		goto F
	}
	bU = *(*int32)(unsafe.Add(a, _consts[28]))
	K = bU
	goto A
B:
	m.StepsLeft = b - 1
	bW = m.T0[K].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		j = h
		k = i
		l = I
		n = K
		o = 5
		goto a
	}
	W = bW
	goto C
D:
	bZ = 20090600
	b0 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = b0 - W
	b1 = 20090636
	b2 = *(*int32)(unsafe.Add(a, _consts[30]))
	aE = b2 - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aE
	aF = aE
	goto E
G:
	b4 = *(*int32)(unsafe.Add(a, _consts[31]))
	L = b4
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		j = h
		k = i
		l = I
		n = L
		o = 6
		goto a
	}
	goto J
K:
	X = h + 40
	b8 = base.B2i32(uint32(X) < uint32(r))
	if uint32(X) < uint32(r) {
		h = X
		aA = b8
		U = t
		goto o
	}
	goto c
	goto c
}
func Fn2241(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aS, aT, aU, aV, aW, k, aX, aY, aZ, a0, a1, a2, a3, a4, i int32
	var ag, ah, ai, aj, ak, E, q, a5, a6, a7, a8, a9, ba, bb, o, bc int32
	var bd, N, be, bf, bg, al, r, s, F, e, t, bh, am, an, bi, bj int32
	var u, bk, G, bl, bm, bn, bo, O, bp, P, bq, Q, H, R, br, ao int32
	var bs, bt, S, ap, aq, v, bu, ar, c, as, at, bv, au, d, T, bw int32
	var bx, av, by, aw, bz, ax, bA, bB, bC, I, f, U, V, W, bD, ay int32
	var az, aA, aB, aC, p, J, aD, bE, bF, aE, bG, bH, g, h, X, bI int32
	var aF, aG, Y, bJ, bK, Z, bL, aa, aH, aI, K, aJ, aK, aL, aM, aN int32
	var aO, ab, aP, ac, ad, ae, bM, bN, af, bO, L, aQ, aR, bP, bQ, bR int32
	var bS, bT, n, bU, w, x, y, z, A, B, C, D, bV, bW, bX, bY int32
	var bZ, b0, l, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	_ = bQ
	j = 0
	aS = m.G1
	if aS == 2 {
		goto c
	}
	i = l0
	ag = j
	ah = j
	ai = j
	aj = j
	ak = j
	E = j
	q = j
d:
	a5 = m.G1
	if a5 == 2 {
		goto e
	}
	o = j
f:
	bc = m.G1
	if bc == 0 {
		goto g
	}
	r = ag
	s = ah
	F = ai
	e = aj
	t = ak
h:
	bh = m.G1
	am = 0
	if base.B2i32(bh == am)|base.B2i32(o == am) != 0 {
		goto i
	}
	u = F
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	Q = i
	H = r
	R = u
l:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(o == 1) != 0 {
		goto m
	}
n:
	bt = m.G1
	if bt == 0 {
		goto o
	}
	c = Q
	as = H
	at = R
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	I = as
	f = s
	U = at
	V = e
	W = E
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	az = V
	aA = W
t:
	aB = I
	aC = U
	p = az
	J = aA
	aD = q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = m.G1
	if bE == 0 {
		goto v
	}
	g = aB
	h = aC
	X = aD
w:
	bI = m.G1
	if bI|X == 0 {
		goto x
	}
	Y = X
y:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
A:
	Z = Y
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	aL = g
	aM = h
	aN = p
	aO = J
D:
	ab = aL
	aP = aM
	ac = aN
	ad = aO
	ae = Z
E:
	bM = m.G1
	bN = m.G1
	if bN != 0 {
		goto F
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = af
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+151)))
	L = af
	aQ = base.B2i32(bO == af)
G:
	if aQ != 0 {
		goto H
	}
	aR = 1
I:
	if aR != 0 {
		goto J
	}
K:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(o == 4) != 0 {
		goto L
	}
M:
	n = L
a:
	bU = m.G1
	if bU == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 32
	aW = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i = aX
	ag = a4
	ah = aY
	ai = a3
	aj = aZ
	ak = a0
	E = a1
	q = a2
	goto d
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = D
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = C
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 32
	m.StepsLeft = b
	return 0
e:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	o = bb
	goto f
g:
	bd = m.G0
	N = bd - 256
	m.G0 = N
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+150)))
	if i != 0 {
		goto O
	}
	al = 0
P:
	r = al
	s = bf
	F = N + 12
	e = be
	t = N
	goto h
O:
	bg = *(*int32)(unsafe.Add(a, uint32(i)+200))
	al = bg
	goto P
i:
	an = 0
	m.StepsLeft = b - 1
	bi = Fn2221(m, e, r, -1, s, i, F, an)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		w = i
		x = r
		y = s
		z = F
		A = e
		B = E
		C = q
		D = an
		goto b
	}
	u = bi
	goto j
k:
	switch u {
	case 0:
		c = i
		as = r
		at = u
		goto p
	default:
		n = u
		goto a
	case 7:
	}
	G = 7
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if bl != 0 {
		n = G
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if bm != 0 {
		n = G
		goto a
	}
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 0 < bo {
		goto Q
	}
R:
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(O)
	bp = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = bp + 1
	P = *(*int32)(unsafe.Add(a, uint32(e)+288))
	bq = base.B2i32(P == O)
	if P == O {
		n = G
		goto a
	}
	Q = bq
	H = P
	R = G
	goto l
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 1
	goto R
m:
	m.StepsLeft = b - 1
	Fn2234(m, H, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bs = m.G1
	if bs == ao {
		w = Q
		x = H
		y = s
		z = R
		A = e
		B = E
		C = q
		D = ao
		goto b
	}
	goto n
o:
	S = 7
	ap = *(*int32)(unsafe.Add(a, uint32(e)+288))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = S
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+164))
	if aq == 0 {
		n = S
		goto a
	}
	v = aq
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 7
	bu = *(*int32)(unsafe.Add(a, uint32(v)+40))
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = bu + 1
	ar = *(*int32)(unsafe.Add(a, uint32(v)+164))
	if ar != 0 {
		v = ar
		goto S
	}
	n = S
	goto a
q:
	au = t + 16
	d = *(*int32)(unsafe.Add(a, uint32(t)+12))
	T = 240
	base.MemoryCopy(m, au, d, T)
	base.MemoryCopy(m, d, c, T)
	base.MemoryCopy(m, c, au, T)
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bx
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = by
	aw = *(*int32)(unsafe.Add(a, uint32(d)+200))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = bz
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+150)))
	*(*uint8)(unsafe.Add(a, uint32(c)+150)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = aw
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(d)+172))
	*(*int64)(unsafe.Add(a, uint32(c)+172)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(d)+180))
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(d)+188))
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = b7
	bA = *(*int32)(unsafe.Add(a, uint32(d)+196))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = bB + 1
	bC = int32(*(*int16)(unsafe.Add(a, uint32(d)+16)))
	I = base.B2i32(bC <= 0)
	f = d
	U = av
	V = aw
	W = ax
	goto r
s:
	if I != 0 {
		ab = I
		aP = U
		ac = V
		ad = W
		ae = q
		goto E
	}
	ay = 0
	az = ay
	aA = ay
	goto t
v:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aE = p + bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aE+17))))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+100))
	g = p + bH
	h = aE
	X = bG & 144
	goto w
x:
	aF = *(*int32)(unsafe.Add(a, uint32(h+24)))
	aG = base.B2i32(aF == 0)
	if aF == 0 {
		Z = aG
		goto B
	}
	Y = aG
	goto y
z:
	m.StepsLeft = b - 1
	Fn2307(m, h)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		w = c
		x = g
		y = f
		z = h
		A = p
		B = J
		C = Y
		D = 2
		goto b
	}
	goto A
C:
	b8 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cc
	aa = g + 24
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	aH = 1
	*(*uint16)(unsafe.Add(a, uint32(g+16))) = uint16(aH)
	aI = p + 40
	K = J + aH
	aJ = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	aK = base.B2i32(K < aJ)
	if K < aJ {
		aB = aK
		aC = aa
		p = aI
		J = K
		aD = Z
		goto u
	}
	aL = aK
	aM = aa
	aN = aI
	aO = K
	goto D
F:
	L = aP
	aQ = c
	goto G
H:
	aR = bM
	goto I
J:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(o == 3) != 0 {
		goto T
	}
U:
	goto K
T:
	m.StepsLeft = b - 1
	bQ = Fn2232(m, f)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		w = c
		x = ab
		y = f
		z = L
		A = ac
		B = ad
		C = ae
		D = 3
		goto b
	}
	goto U
L:
	m.StepsLeft = b - 1
	Fn2163(m, f)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		w = c
		x = ab
		y = f
		z = L
		A = ac
		B = ad
		C = ae
		D = 4
		goto b
	}
	goto M
N:
	m.G0 = t + 256
	m.StepsLeft = b
	return n
}
func Fn2750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aJ, aK, aL, aM, aN, p, aO, aP, aQ, aR, aS, aT, aU, v, G int32
	var d, S, an, ao, ap, aV, aW, aX, aY, aZ, a0, a1, f, a2, a3, T int32
	var H, I, J, a4, aq, U, a5, a6, w, a7, q, V, W, X, Y, Z int32
	var aa, ab, ac, ad, B, K, x, y, z, a8, r, s, t, a9, ar, ae int32
	var af, ag, ba, ah, ai, g, e, bb, bc, as, bd, L, be, bf, N, at int32
	var aj, ak, bg, bh, bi, c, au, bj, O, bk, bl, av, aw, bm, ax, ay int32
	var az, bn, aA, aB, aC, P, bo, bp, bq, Q, br, aD, h, i, bs, bt int32
	var bu, C, bv, aE, aF, D, al, bw, am, E, F, bx, aG, by, bz, bA int32
	var R, bB, bC, aH, bD, bE, bF, aI, bG, j, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, u, bN, bO, bP int32
	_ = bE
	A = 0
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	v = l0
	G = l1
	d = l2
	S = A
	an = A
	ao = A
	ap = A
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	f = A
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	H = an
	I = ao
	J = ap
m:
	a4 = m.G1
	aq = 0
	if base.B2i32(a4 == aq)|base.B2i32(f == aq) != 0 {
		goto n
	}
	w = S
o:
	a7 = m.G1
	if a7 == 0 {
		goto p
	}
	ah = d
	ai = w
	g = H
	e = I
q:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	L = ah
s:
	be = m.G1
	bf = m.G1
	if bf != 0 {
		goto t
	}
	N = base.B2i32(L != 100)
u:
	if N != 0 {
		goto v
	}
	at = 1
w:
	if at == 0 {
		D = L
		al = N
		goto e
	}
	aj = L
	ak = N
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	c = aj
z:
	au = 0
	bj = m.G1
	if bj != 0 {
		goto A
	}
	O = base.B2i32(g&base.B2i32(c != au) == au)
B:
	bk = m.G1
	if bk == 0 {
		goto C
	}
	P = O
D:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	Q = c
F:
	br = m.G1
	if Q != 0 {
		goto G
	}
	aD = 1
H:
	if aD == 0 {
		D = Q
		al = P
		goto e
	}
	h = Q
	i = P
b:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
	C = h
J:
	bv = m.G1
	if bv == 0 {
		goto K
	}
	aF = i
L:
	D = C
	al = aF
e:
	bw = m.G1
	if bw == 0 {
		goto M
	}
	E = D
	F = al
N:
	bx = m.G1
	if E != 0 {
		goto O
	}
	aG = 1
P:
	if aG != 0 {
		goto Q
	}
	aH = E
R:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 7) != 0 {
		goto S
	}
T:
	aI = F
U:
	bG = m.G1
	if bG == 0 {
		goto V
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
	p = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	v = aO
	G = aU
	d = aP
	S = aR
	an = aQ
	ao = aS
	ap = aT
	goto i
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = J
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 28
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
	f = a1
	goto k
l:
	a3 = m.G0
	T = a3 - 16
	m.G0 = T
	H = 0
	I = T + 12
	J = T
	goto m
n:
	U = 0
	m.StepsLeft = b - 1
	a5 = Fn2221(m, v, d, -1, 128, U, I, U)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		j = d
		k = S
		l = H
		n = I
		o = U
		goto a
	}
	w = a5
	goto o
p:
	if w != 0 {
		aI = w
		goto U
	}
	if d == 0 {
		ae = d
		af = w
		ag = H
		goto f
	}
	q = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if V == q {
		goto W
	}
	W = base.B2i32(V&223 == 83)
	if W == 0 {
		goto X
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if X == 0 {
		goto Y
	}
	Y = base.B2i32(X&223 == 69)
	if Y == 0 {
		goto Z
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if Z == 0 {
		goto aa
	}
	aa = base.B2i32(Z&223 == 76)
	if aa == 0 {
		goto ab
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ab == 0 {
		goto ac
	}
	ac = base.B2i32(ab&223 == 69)
	if ac == 0 {
		goto ad
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ad == 0 {
		goto ae
	}
	B = base.B2i32(ad&223 == 67)
	if B == 0 {
		goto af
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if K == 0 {
		goto ag
	}
	if K&223 == 84 {
		ae = K
		af = B
		ag = 1
		goto f
	}
	x = B
	y = K + 19316848
	z = 16918251
d:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	r = z
	s = x
	t = a8
c:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[32]))))
	ae = ar
	af = s
	ag = base.B2i32(t == ar)
f:
	ba = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ah = ae
	ai = af
	g = ag
	e = ba
	goto q
W:
	r = 16918246
	s = w
	t = q
	goto c
X:
	x = W
	y = V + 19316848
	z = 16918246
	goto d
Y:
	r = 16918247
	s = W
	t = q
	goto c
Z:
	x = Y
	y = X + 19316848
	z = 16918247
	goto d
aa:
	r = 16918248
	s = Y
	t = q
	goto c
ab:
	x = aa
	y = Z + 19316848
	z = 16918248
	goto d
ac:
	r = 16918249
	s = aa
	t = q
	goto c
ad:
	x = ac
	y = ab + 19316848
	z = 16918249
	goto d
ae:
	r = 16918250
	s = ac
	t = q
	goto c
af:
	x = B
	y = ad + 19316848
	z = 16918250
	goto d
ag:
	r = 16918251
	s = B
	t = q
	goto c
r:
	m.StepsLeft = b - 1
	bc = Fn2222(m, e)
	a = m.M
	b = m.StepsLeft
	as = 1
	bd = m.G1
	if bd == as {
		j = ah
		k = ai
		l = g
		n = e
		o = as
		goto a
	}
	L = bc
	goto s
t:
	N = ai
	goto u
v:
	at = be
	goto w
y:
	m.StepsLeft = b - 1
	bh = Fn2244(m, e, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		j = aj
		k = ak
		l = g
		n = e
		o = 2
		goto a
	}
	c = bh
	goto z
A:
	O = ak
	goto B
C:
	if O != 0 {
		h = c
		i = O
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	av = bl - 67
	switch av {
	case 0:
		goto ah
	default:
		h = c
		i = av
		goto b
	case 6:
		goto ai
	}
g:
	P = aC
	goto D
ai:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bn = base.B2i32(az != 78)
	if az != 78 {
		h = c
		i = bn
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aB = base.B2i32(aA != 83)
	if aA != 83 {
		h = c
		i = aB
		goto b
	}
	aC = aB
	goto g
ah:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bm = base.B2i32(aw != 82)
	if aw != 82 {
		h = c
		i = bm
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ay = base.B2i32(ax == 69)
	if ax == 69 {
		aC = ay
		goto g
	}
	h = c
	i = ay
	goto b
E:
	m.StepsLeft = b - 1
	bp = Fn2750(m, v, G, c)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		j = c
		k = P
		l = g
		n = e
		o = 3
		goto a
	}
	Q = bp
	goto F
G:
	aD = br
	goto H
I:
	m.StepsLeft = b - 1
	bt = Fn2222(m, e)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		j = h
		k = i
		l = g
		n = e
		o = 4
		goto a
	}
	C = bt
	goto J
K:
	aE = base.B2i32(C == 100)
	if C == 100 {
		aj = C
		ak = aE
		goto x
	}
	aF = aE
	goto L
M:
	if D != 101 {
		goto aj
	}
	am = 0
ak:
	E = base.B2i32(am == 0)
	F = am
	goto N
aj:
	am = D
	goto ak
O:
	aG = bx
	goto P
Q:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 5) != 0 {
		goto al
	}
	R = E
am:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 6) != 0 {
		goto an
	}
ao:
	aH = R
	goto R
al:
	m.StepsLeft = b - 1
	bz = Fn2245(m, v)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		j = E
		k = F
		l = g
		n = e
		o = 5
		goto a
	}
	R = bz
	goto am
an:
	m.StepsLeft = b - 1
	Fn2741(m, G, v, R)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = R
		k = F
		l = g
		n = e
		o = 6
		goto a
	}
	goto ao
S:
	m.StepsLeft = b - 1
	bE = Fn2228(m, e)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = aH
		k = F
		l = g
		n = e
		o = 7
		goto a
	}
	goto T
V:
	m.G0 = J + 16
	m.StepsLeft = b
	return aI
}
func Fn2762(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a3, a4, a5, a6, a7, e, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, l, r, am, Y, an, ao, ap, aq, ar, Z, bi, bj, bk, bl, bm int32
	var bn, bo, p, bp, bq, as, br, bs, bt, bu, bv, G, c, H, C, I int32
	var J, bw, at, au, bx, by, K, bz, av, bA, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, j, f, aG, aa, ab, d, n, g, bB, bC, L, bD int32
	var N, bE, aH, bF, bG, aI, bH, aJ, bI, O, P, Q, bJ, bK, bL, R int32
	var bM, S, o, bN, aK, bO, bP, ac, aL, aM, bQ, k, ad, ae, bR, aN int32
	var bS, T, D, bT, bU, bV, aO, af, bW, aP, aQ, aR, aS, bX, aT, aU int32
	var aV, aW, U, ag, ah, V, bY, bZ, b0, aX, s, aY, ai, W, b1, aZ int32
	var q, X, b2, b3, a0, a1, E, b4, b5, aj, b6, b7, ak, b8, al, b9 int32
	var ca, a2, F, cb, t, u, v, w, x, y, z, A, B, cc, cd, ce int32
	var cf, cg, ch, h, ci, cj, ck int32
	i = 0
	a3 = m.G1
	if a3 == 2 {
		goto d
	}
	l = l0
	r = l1
	am = i
	Y = i
	an = i
	ao = i
	ap = i
	aq = i
	ar = i
	Z = i
e:
	bi = m.G1
	if bi == 2 {
		goto f
	}
	p = i
g:
	bp = m.G1
	if bp == 0 {
		goto h
	}
	G = am
	c = an
	H = ao
	C = ap
	I = aq
	J = ar
i:
	bw = m.G1
	at = 0
	if base.B2i32(bw == at)|base.B2i32(p == at) != 0 {
		goto j
	}
	K = G
k:
	bz = m.G1
	if bz == 0 {
		goto l
	}
	aB = l
	aC = K
	aD = H
	aE = C
	aF = I
	j = J
	f = Z
m:
	aG = aB
	aa = aC
	ab = Y
	d = aD
	n = aE
	g = aF
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = m.G1
	if bB == 0 {
		goto o
	}
	L = aG
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	N = aa
r:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	bG = m.G1
	if bG == 0 {
		F = N
		goto b
	}
	aI = N
u:
	bH = m.G1
	if bH == 0 {
		goto v
	}
	O = L
	P = aI
	Q = ab
w:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(p == 2) != 0 {
		goto x
	}
	R = P
y:
	bM = m.G1
	if bM == 0 {
		goto z
	}
	k = O
	ad = R
	ae = Q
A:
	bR = m.G1
	if bR == 0 {
		goto B
	}
	T = ad
	D = ae
C:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(p == 3) != 0 {
		goto D
	}
E:
	bV = m.G1
	if bV == 0 {
		s = T
		aY = D
		ai = d
		W = n
		goto F
	}
	aO = T
	af = D
G:
	bW = m.G1
	if bW == 0 {
		goto H
	}
	U = aO
	ag = af
	ah = d
	V = n
I:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(p == 4) != 0 {
		goto J
	}
	aX = U
K:
	s = aX
	aY = ag
	ai = ah
	W = V
F:
	b1 = m.G1
	if b1 == 0 {
		goto L
	}
	q = k
	X = aY
M:
	b2 = m.G1
	if b2 == 0 {
		goto N
	}
	aj = X
O:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(p == 5) != 0 {
		goto P
	}
Q:
	ak = aj
c:
	b8 = m.G1
	if b8 == 0 {
		goto R
	}
S:
	ca = m.G1
	if ca != 0 {
		goto T
	}
	a2 = 0
U:
	F = a2
b:
	cb = m.G1
	if cb == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 40
	a7 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	be = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = a8
	r = bh
	am = a9
	Y = ba
	an = bb
	ao = bc
	ap = bd
	aq = be
	ar = bf
	Z = bg
	goto e
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = B
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = A
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 40
	m.StepsLeft = b
	return 0
f:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	p = bo
	goto g
h:
	bq = m.G0
	as = bq - 32
	m.G0 = as
	br = *(*int32)(unsafe.Add(a, uint32(r)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+116))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(l)+48)))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+40))
	G = bv
	c = as
	H = br
	C = bt
	I = bu
	J = bs
	goto i
j:
	au = 0
	m.StepsLeft = b - 1
	bx = Fn2761(m, C, G, r, au, I)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		t = l
		u = G
		v = Y
		w = H
		x = C
		y = I
		z = J
		A = Z
		B = au
		goto a
	}
	K = bx
	goto k
l:
	if K != 0 {
		F = K
		goto b
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l)+48)))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(av+bA)))
	ax = 16711935
	ay = base.I32_rotr(aw&ax, int32(8))
	az = *(*int32)(unsafe.Add(a, uint32(C)+52))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+40))
	aB = aA
	aC = ay
	aD = ay | base.I32_rotr(aw, int32(24))&ax
	aE = aA - 4
	aF = av
	j = az
	f = H + J
	goto m
o:
	bC = *(*int32)(unsafe.Add(a, uint32(j)+48))
	L = base.B2i32(uint32(d) <= uint32(bC))
	goto p
q:
	if L != 0 {
		aI = aa
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 83517
	*(*int32)(unsafe.Add(a, uint32(c))) = 16838833
	N = 11
	goto r
s:
	m.StepsLeft = b - 1
	Fn2159(m, 11, 16913728, c)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bF = m.G1
	if bF == aH {
		t = L
		u = N
		v = ab
		w = d
		x = n
		y = g
		z = j
		A = f
		B = aH
		goto a
	}
	goto t
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	bI = *(*int32)(unsafe.Add(a, uint32(aJ)+220))
	O = aJ
	P = c + 28
	Q = bI
	goto w
x:
	m.StepsLeft = b - 1
	bK = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, O, d, P, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		t = O
		u = P
		v = Q
		w = d
		x = n
		y = g
		z = j
		A = f
		B = 2
		goto a
	}
	R = bK
	goto y
z:
	if R != 0 {
		F = R
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = base.B2i32(d != bN)
	if aK == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	bP = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = bP
	if d == 1 {
		goto X
	}
	ac = 0
Y:
	*(*uint8)(unsafe.Add(a, uint32(o)+9)) = uint8(ac)
	aL = S
	aM = ac
Z:
	bQ = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	k = o
	ad = base.B2i32(bQ != 1)
	ae = aM
	goto A
W:
	bO = *(*int32)(unsafe.Add(a, uint32(o)+72))
	aL = bO
	aM = aK
	goto Z
X:
	ac = 100
	goto Y
B:
	if ad == 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 83522
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16838833
	T = 11
	D = c + 16
	goto C
aa:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bS = base.B2i32(aN == 0)
	if aN == 0 {
		aO = bS
		af = ae
		goto G
	}
	goto ab
D:
	m.StepsLeft = b - 1
	Fn2159(m, 11, 16913728, D)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		t = k
		u = T
		v = D
		w = d
		x = n
		y = g
		z = j
		A = f
		B = 3
		goto a
	}
	goto E
H:
	if uint32(n+g) < uint32(f) {
		goto ac
	}
	bX = *(*int32)(unsafe.Add(a, uint32(k)+56))
	aT = bX
	aU = af
	aV = d
	aW = f - g
ad:
	U = aT + 4
	ag = aU
	ah = aV
	V = aW
	goto I
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(k)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = 16711935
	aS = base.I32_rotr(aQ&aR, int32(8))
	aT = aP
	aU = aS
	aV = aS | base.I32_rotr(aQ, int32(24))&aR
	aW = n
	goto ad
J:
	m.StepsLeft = b - 1
	bZ = Fn2761(m, k, U, r, g, V)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		t = k
		u = U
		v = ag
		w = ah
		x = V
		y = g
		z = j
		A = f
		B = 4
		goto a
	}
	aX = bZ
	goto K
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+72))
	q = aZ
	X = base.B2i32(aZ == 0)
	goto M
N:
	if X != 0 {
		ak = X
		goto c
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+28)))
	a0 = 0
	a1 = base.B2i32(b3&32 == a0)
	if a1 != a0 {
		aj = a1
		goto O
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(E)+144))
	*(*int32)(unsafe.Add(a, uint32(E)+144)) = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+128))
	*(*int32)(unsafe.Add(a, uint32(E)+128)) = b5 - 1
	ak = E
	goto c
P:
	m.StepsLeft = b - 1
	Fn2227(m, q)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		t = q
		u = s
		v = aj
		w = ai
		x = W
		y = g
		z = j
		A = f
		B = 5
		goto a
	}
	goto Q
R:
	if s != 0 {
		F = s
		goto b
	}
	al = W + g
	b9 = base.B2i32(al < f)
	if al < f {
		aG = b9
		aa = s
		ab = ak
		d = ai
		n = W
		g = al
		goto n
	}
	goto S
T:
	a2 = s
	goto U
V:
	m.G0 = c + 32
	m.StepsLeft = b
	return F
}
func Fn2839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aU, aV, aW, aX, aY, e, aZ, a0, a1, a2, a3, a4, a5, a6, b int32
	var s, v, q, h, Z, A, w, a7, a8, a9, ba, bb, bc, bd, N, be int32
	var O, bf, B, bg, C, r, t, x, D, bh, bi, aa, bj, ab, bk, y int32
	var f, E, bl, bm, F, ac, P, ad, Q, ae, af, ag, ah, ai, aj, R int32
	var S, ak, al, k, l, n, T, am, an, ao, bn, ap, aq, bo, u, G int32
	var U, ar, bp, as, at, bq, o, H, br, au, bs, av, bt, bu, V, bv int32
	var d, bw, aw, bx, by, ax, ay, bz, az, I, W, bA, bB, aA, bC, aB int32
	var J, X, bD, bE, z, K, bF, bG, bH, bI, aC, aD, Y, aE, bJ, aF int32
	var aG, aH, bK, bL, bM, bN, aI, aJ, aK, bO, bP, bQ, bR, bS, bT, g int32
	var bU, bV, bW int32
	var aL, bX, bY, aM, aN, aO, aP, p, aQ, L, aR, aS, i, aT int64
	j = 0
	aL = 0
	aU = m.G1
	if aU == 2 {
		goto h
	}
	b = l0
	s = l1
	v = l2
	q = l3
	h = l4
	Z = j
	A = j
	aM = aL
	w = j
	aN = aL
i:
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	N = j
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	O = Z
	aP = aM
	p = aN
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	T = O
	am = A
	an = w
	ao = j
o:
	bn = m.G1
	if bn == 0 {
		goto p
	}
	u = T
	G = am
	L = aP
	U = an
	ar = ao
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	o = G
	i = L
	H = U
s:
	br = m.G1
	if u != 0 {
		goto t
	}
	au = 1
u:
	if au != 0 {
		goto v
	}
	d = u
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	W = H
y:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(N == 1) != 0 {
		goto z
	}
	aB = d
A:
	J = aB
	X = W
B:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	z = J
	K = X
c:
	bF = m.G1
	if bF == 0 {
		goto D
	}
	aC = z
	aD = K
E:
	Y = aC
	aE = aD
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
f:
	bM = m.G1
	if bM == 0 {
		goto H
	}
a:
	m.StepsLeft = c
	return
h:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 48
	aY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int64)(unsafe.Add(a, uint32(e)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bY = *(*int64)(unsafe.Add(a, uint32(e)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = aZ
	s = a6
	v = a0
	q = a1
	h = a2
	Z = a3
	A = a4
	aM = bX
	w = a5
	aN = bY
	goto i
g:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aK
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aJ
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = p
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 48
	m.StepsLeft = c
	return
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	N = bd
	goto k
l:
	aO = base.I64_extend_i32_u(h)
	O = base.B2i32(q == 0)
	aP = aO
	p = aO - base.I64_extend_i32_u(v)
	goto m
n:
	if O != 0 {
		k = A
		l = w
		n = j
		goto b
	}
	if uint64(p) < 18446744073709551608 {
		k = A
		l = w
		n = j
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bg = base.B2i32(uint32(B&15) < 3)
	if uint32(B&15) < 3 {
		k = bg
		l = w
		n = j
		goto b
	}
	C = base.I32_wrap_i64(p)
	r = 0 - C
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	x = int32(uint32(B)>>4) - 12
	switch x {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		k = r
		l = t
		n = x
		goto b
	default:
	}
	D = 1
	bh = base.B2i32(D<<(uint(r)%32)&278 == 0)
	if D<<(uint(r)%32)&278 == 0 {
		k = bh
		l = t
		n = D
		goto b
	}
	y = D
	f = 1 - C
d:
	E = s + t
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))))
	bm = bl | B&15
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bm)
	F = h - y
	if F != 0 {
		goto L
	}
M:
	if f&3 != 1 {
		goto N
	}
	ai = f
	aj = F
O:
	if uint32(f-2) < 3 {
		goto a
	}
	R = ai
	S = aj
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ak = 16711935
	*(*int32)(unsafe.Add(a, uint32(R+(E-4)))) = base.I32_rotr(S, int32(24))&ak | base.I32_rotr(S&ak, int32(8))
	al = R - 4
	if al != 1 {
		R = al
		S = 0
		goto P
	}
	goto a
b:
	T = base.B2i32(v == h)
	am = k
	an = l
	ao = n
	goto o
K:
	bk = base.B2i32(p != -4)
	if p != -4 {
		k = bk
		l = t
		n = x
		goto b
	}
	y = 5
	f = 9
	goto d
J:
	bj = base.B2i32(r&11 != 2)
	if r&11 != 2 {
		k = bj
		l = t
		n = x
		goto b
	}
	ab = 3
	y = ab
	f = ab - C
	goto d
I:
	bi = base.B2i32(int32(1)<<(uint(r)%32)&138 == 0)
	if int32(1)<<(uint(r)%32)&138 == 0 {
		k = bi
		l = t
		n = x
		goto b
	}
	aa = 2
	y = aa
	f = aa - C
	goto d
L:
	base.MemoryCopy(m, f+E, q+y, F)
	goto M
N:
	ac = 1
	P = f
	ad = (f - ac) & 3
	Q = F
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(P+(E-ac)))) = uint8(Q)
	ae = int32(uint32(Q) >> 8)
	af = 1
	ag = P - af
	ah = ad - af
	if ah != 0 {
		P = ag
		ad = ah
		Q = ae
		goto Q
	}
	ai = ag
	aj = ae
	goto O
p:
	if T != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aQ = p + base.I64_extend_i32_u(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	u = bo
	G = aq
	L = aQ
	U = ap
	ar = base.B2i32(aQ <= base.I64_extend_i32_u(aq))
	goto q
r:
	if ar != 0 {
		Y = u
		aE = U
		goto F
	}
	as = G << 1
	if G != 0 {
		goto R
	}
	at = 100
S:
	aR = base.I64_extend_i32_u(at)
	if uint64(aR) < uint64(L) {
		goto T
	}
	aS = aR
U:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = bq
	i = aS
	H = as
	goto s
R:
	at = as
	goto S
T:
	aS = L + 100
	goto U
t:
	au = br
	goto u
v:
	bs = m.G1
	av = 0
	if base.B2i32(bs == av)|base.B2i32(N == av) != 0 {
		goto V
	}
	V = u
W:
	bv = m.G1
	if bv == 0 {
		J = V
		X = H
		goto B
	}
	d = V
	goto w
V:
	m.StepsLeft = c - 1
	bt = Fn2190(m, o, i)
	a = m.M
	c = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		aI = u
		aJ = H
		aK = 0
		goto g
	}
	V = bt
	goto W
x:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+380))
	bx = base.B2i32(uint32(aw) <= uint32(d))
	if uint32(aw) <= uint32(d) {
		I = bx
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)+372))
	if uint32(by) <= uint32(d) {
		goto X
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)+376))
	bz = base.B2i32(uint32(d) < uint32(ay))
	if uint32(d) < uint32(ay) {
		I = bz
		goto e
	}
	aT = int64(*(*uint16)(unsafe.Add(a, uint32(o)+334)))
	az = base.B2i32(uint64(i) <= uint64(aT))
	if uint64(i) <= uint64(aT) {
		z = d
		K = az
		goto c
	}
	I = az
e:
	W = I
	goto y
X:
	ax = base.B2i32(129 <= uint64(i))
	if 129 <= uint64(i) {
		I = ax
		goto e
	}
	z = d
	K = ax
	goto c
z:
	m.StepsLeft = c - 1
	bB = Fn2191(m, o, d, i)
	a = m.M
	c = m.StepsLeft
	aA = 1
	bC = m.G1
	if bC == aA {
		aI = d
		aJ = W
		aK = aA
		goto g
	}
	aB = bB
	goto A
C:
	if J != 0 {
		z = J
		K = X
		goto c
	}
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(bE)
	goto a
D:
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(i)
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = bI
	aD = bH
	goto E
G:
	aF = s + v
	aG = aE - aF
	if aG != 0 {
		goto Y
	}
Z:
	aH = base.I32_wrap_i64(p)
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH + bK
	bL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL + aH
	goto f
Y:
	base.MemoryCopy(m, s+Y+h, aF+Y, aG)
	goto Z
H:
	if q == 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, s+bN, q, h)
	goto a
}
func Fn2865(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aB, aC, aD, aE, aF, q, aG, aH, aI, aJ, aK, c, o, aa, ab int32
	var J, aL, aM, aN, aO, aP, aQ, aR, g, aS, aT, ac, K, x, aU, y int32
	var ad, L, ae, af, N, aV, ag, r, p, d, aW, ah, aX, ai, aY, aZ int32
	var O, a0, aj, a1, a2, z, a3, a4, A, a5, a6, ak, a7, s, a8, a9 int32
	var ba, B, bb, bc, bd, h, be, bf, C, bg, bh, bi, P, bj, bk, bl int32
	var Q, bm, bn, bo, t, bp, al, R, bq, br, D, bs, bt, bu, am, E int32
	var S, bv, e, u, bw, bx, by, bz, F, bA, an, G, bB, ao, T, bC int32
	var ap, aq, ar, as, f, at, U, bD, au, V, W, bE, bF, H, bG, bH int32
	var bI, bJ, av, X, bK, Y, bL, aw, I, bM, i, j, k, l, n, bN int32
	var bO, bP, bQ, bR, bS, v, bT, bU, bV int32
	var ax, ay, az, aA, Z, bW int64
	_, _ = bk, bn
	w = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	c = l0
	o = l1
	aa = w
	ab = w
	J = w
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	g = w
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	K = aa
	x = ab
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	r = K
	p = x
	d = J
m:
	aW = m.G1
	if r != 0 {
		goto n
	}
	ah = 1
o:
	if ah != 0 {
		goto p
	}
	aj = r
q:
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	z = aj
s:
	a3 = m.G1
	if a3 == 0 {
		goto t
	}
	A = z
u:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	s = A
w:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	B = p
y:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	h = s
A:
	be = m.G1
	if be == 0 {
		goto B
	}
	C = B
C:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	P = C
E:
	bj = m.G1
	if bj == 0 {
		goto F
	}
	al = h
	R = P
G:
	bq = m.G1
	if bq == 0 {
		goto H
	}
	D = al
I:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	am = D
K:
	E = am
	S = R
L:
	bv = m.G1
	if bv == 0 {
		goto M
	}
	e = E
	u = S
b:
	bw = m.G1
	if bw == 0 {
		goto N
	}
O:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
	ap = c
	aq = e
	ar = d
S:
	as = ap
	f = aq
	at = u
	U = ar
T:
	bD = m.G1
	if bD == 0 {
		goto U
	}
	V = as
	W = at
V:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	H = V
X:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 6) != 0 {
		goto Y
	}
Z:
	bI = m.G1
	if bI == 0 {
		goto aa
	}
	av = H
ab:
	X = av
ac:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
	aw = U
ae:
	I = aw
c:
	bM = m.G1
	if bM == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 20
	aF = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aG
	o = aK
	aa = aH
	ab = aI
	J = aJ
	goto g
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = n
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	m.StepsLeft = b
	return 0
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	g = aR
	goto i
j:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+232))
	K = ac
	x = base.B2i32(ac == 0)
	goto k
l:
	if x != 0 {
		N = x
		goto e
	}
	y = K
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(y)+4))
	L = base.B2i32(ad == -429938)
	if ad == -429938 {
		goto ah
	}
	ae = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if ae != 0 {
		y = ae
		goto ag
	}
	N = L
e:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	r = base.B2i32(ag == 0)
	p = N
	d = ag
	goto m
ah:
	af = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if af != 0 {
		as = c
		f = af
		at = L
		U = J
		goto T
	}
	N = L
	goto e
n:
	ah = aW
	goto o
p:
	aX = m.G1
	ai = 0
	if base.B2i32(aX == ai)|base.B2i32(g == ai) != 0 {
		goto ai
	}
	O = r
aj:
	a0 = m.G1
	if a0 == 0 {
		E = O
		S = p
		goto L
	}
	aj = O
	goto q
ai:
	m.StepsLeft = b - 1
	aY = Fn2190(m, d, 24)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		i = c
		j = r
		k = p
		l = d
		n = 0
		goto a
	}
	O = aY
	goto aj
r:
	a2 = *(*int32)(unsafe.Add(a, _consts[27]))
	z = base.B2i32(a2 == 0)
	goto s
t:
	if z != 0 {
		al = z
		R = p
		goto G
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[34]))
	A = a4
	goto u
v:
	m.StepsLeft = b - 1
	a6 = m.T0[A].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a7 = m.G1
	if a7 == ak {
		i = c
		j = A
		k = p
		l = d
		n = ak
		goto a
	}
	s = a6
	goto w
x:
	a9 = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(a9) <= 23 {
		goto ak
	}
al:
	ax = *(*int64)(unsafe.Add(a, _consts[36]))
	if ax <= 0 {
		goto d
	}
	ay = base.I64_extend_i32_s(s)
	az = int64(*(*uint32)(unsafe.Add(a, _consts[29])))
	if ax-ay <= az {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 0
d:
	ba = *(*int32)(unsafe.Add(a, _consts[38]))
	B = ba
	goto y
ak:
	*(*int32)(unsafe.Add(a, _consts[35])) = 24
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[37])) = 1
	aA = *(*int64)(unsafe.Add(a, _consts[39]))
	if aA == 0 {
		goto d
	}
	if az < aA-ay {
		goto d
	}
	m.StepsLeft = b
	return 7
z:
	m.StepsLeft = b - 1
	bc = m.T0[B].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		i = c
		j = s
		k = B
		l = d
		n = 2
		goto a
	}
	h = bc
	goto A
B:
	if h != 0 {
		bf = *(*int32)(unsafe.Add(a, _consts[28]))
		C = bf
		goto C
	}
	m.StepsLeft = b
	return 7
D:
	m.StepsLeft = b - 1
	bh = m.T0[C].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		i = c
		j = h
		k = C
		l = d
		n = 3
		goto a
	}
	P = bh
	goto E
F:
	bk = 20090600
	bl = *(*int32)(unsafe.Add(a, _consts[29]))
	Q = bl + P
	*(*int32)(unsafe.Add(a, _consts[29])) = Q
	bm = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(bm) < uint32(Q) {
		goto an
	}
ao:
	bn = 20090636
	bo = *(*int32)(unsafe.Add(a, _consts[30]))
	t = bo + 1
	*(*int32)(unsafe.Add(a, _consts[30])) = t
	bp = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(t) <= uint32(bp) {
		e = h
		u = t
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = t
	e = h
	u = t
	goto b
an:
	*(*int32)(unsafe.Add(a, _consts[40])) = Q
	goto ao
H:
	br = *(*int32)(unsafe.Add(a, _consts[38]))
	D = br
	goto I
J:
	m.StepsLeft = b - 1
	bt = m.T0[D].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		i = c
		j = D
		k = R
		l = d
		n = 4
		goto a
	}
	am = bt
	goto K
M:
	if E != 0 {
		e = E
		u = S
		goto b
	}
	m.StepsLeft = b
	return 7
N:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	goto O
P:
	m.StepsLeft = b - 1
	Fn2349(m, c, -429938, e, 1392)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		i = c
		j = e
		k = u
		l = d
		n = 5
		goto a
	}
	goto Q
R:
	F = 7
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(bA)+232))
	if an == 0 {
		I = F
		goto c
	}
	G = an
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bB == -429938 {
		goto aq
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if ao != 0 {
		G = ao
		goto ap
	}
	I = F
	goto c
aq:
	T = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bC = base.B2i32(T == 0)
	if T == 0 {
		I = F
		goto c
	}
	ap = bC
	aq = T
	ar = F
	goto S
U:
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = au
	W = base.B2i32(au < 4)
	goto V
W:
	if W != 0 {
		X = V
		goto ac
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = bF
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2867(m, H)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		i = H
		j = f
		k = W
		l = U
		n = 6
		goto a
	}
	goto Z
aa:
	bW = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bW
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bJ
	av = 3
	goto ab
ad:
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+38)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = X + Y
	bL = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = bL + Y
	*(*int32)(unsafe.Add(a, uint32(f+X<<2+8))) = o
	aw = 0
	goto ae
af:
	m.StepsLeft = b
	return I
}
func Fn2868(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aF, aG, aH, aI, aJ, k, aK, aL, aM, aN, aO, c, U, V, W int32
	var X, aP, aQ, aR, aS, aT, aU, aV, f, l, Y, Z, aa, aW, aX, ab int32
	var q, r, s, e, aY, ac, N, aZ, ad, a0, a1, ae, t, u, a2, af int32
	var a3, ag, a4, a5, ah, v, w, a6, ai, a7, a8, a9, aj, x, y, ba int32
	var ak, bb, bc, bd, al, d, z, be, A, bf, bg, bh, am, bi, an, ao int32
	var ap, B, bj, bk, bl, O, bm, bn, C, bo, bp, D, bq, br, bs, P int32
	var bt, bu, bv, bw, bx, aq, ar, as, by, bz, E, bA, bB, Q, bC, at int32
	var au, F, j, bD, bE, bF, av, bG, aw, ax, ay, G, bH, bI, bJ, R int32
	var n, bK, bL, H, bM, bN, I, bO, bP, bQ, S, bR, bS, az, bT, bU int32
	var aA, aB, aC, aD, T, bV, bW, J, bX, bY, K, L, bZ, aE, g, h int32
	var i, b0, b1, b2, b3, b4, b5, o, b6, b7, b8 int32
	_, _, _, _ = bu, bw, bS, bT
	p = 0
	aF = m.G1
	if aF == 2 {
		goto f
	}
	c = l0
	U = l1
	V = p
	W = p
	X = p
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	f = p
i:
	l = U
	Y = V
	Z = W
	aa = X
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = m.G1
	if aW == 0 {
		goto k
	}
	q = l
	r = Y
	s = Z
	e = aa
l:
	aY = m.G1
	if s != 0 {
		goto m
	}
	ac = 1
n:
	N = 0
	aZ = m.G1
	if base.B2i32(aZ == N)|base.B2i32(f == N) != 0 {
		goto o
	}
	ad = N
p:
	if ad != 0 {
		goto q
	}
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	t = r
	u = s
t:
	a2 = m.G1
	if u != 0 {
		goto u
	}
	af = 1
v:
	if af != 0 {
		goto w
	}
x:
	a5 = m.G1
	if a5 == 0 {
		goto y
	}
	v = t
	w = u
z:
	a6 = m.G1
	if w != 0 {
		goto A
	}
	ai = 1
B:
	if ai != 0 {
		goto C
	}
D:
	a9 = m.G1
	if a9 == 0 {
		goto E
	}
	x = v
	y = w
F:
	ba = m.G1
	if y != 0 {
		goto G
	}
	ak = 1
H:
	if ak != 0 {
		goto I
	}
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	d = x
	z = y
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	A = z
N:
	bf = m.G1
	if bf == 0 {
		goto O
	}
	B = A
P:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
R:
	bl = m.G1
	if bl == 0 {
		F = d
		j = B
		goto b
	}
	O = B
d:
	bm = m.G1
	if bm == 0 {
		goto S
	}
	C = O
T:
	bo = m.G1
	if bo == 0 {
		goto U
	}
	D = C
V:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
	P = D
X:
	bt = m.G1
	if bt == 0 {
		goto Y
	}
	ar = P
Z:
	as = ar
aa:
	by = m.G1
	if by == 0 {
		goto ab
	}
	E = as
ac:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
ae:
	Q = E
af:
	bC = m.G1
	if bC == 0 {
		goto ag
	}
	au = d
ah:
	F = au
	j = Q
b:
	bD = m.G1
	if bD == 0 {
		goto ai
	}
	G = F
aj:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	bJ = m.G1
	if bJ == 0 {
		K = G
		L = j
		goto c
	}
	R = G
	n = j
e:
	bK = m.G1
	if bK == 0 {
		goto am
	}
	H = R
an:
	bM = m.G1
	if bM == 0 {
		goto ao
	}
	I = H
ap:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
	S = I
ar:
	bR = m.G1
	if bR == 0 {
		goto as
	}
	aB = S
	aC = n
at:
	aD = aB
	T = aC
au:
	bV = m.G1
	if bV == 0 {
		goto av
	}
	J = aD
aw:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 9) != 0 {
		goto ax
	}
ay:
	K = J
	L = T
c:
	bZ = m.G1
	if q != 0 {
		goto az
	}
	aE = 1
aA:
	if aE == 0 {
		l = q
		Y = K
		Z = L
		aa = e
		goto j
	}
	m.StepsLeft = b
	return
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aK
	U = aO
	V = aL
	W = aM
	X = aN
	goto g
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = i
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = e
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
	m.StepsLeft = b
	return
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
k:
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	q = aX
	r = ab
	s = base.B2i32(ab == 0)
	e = l
	goto l
m:
	ac = aY
	goto n
o:
	ad = ac
	goto p
q:
	m.StepsLeft = b - 1
	Fn2411(m, c, r)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		g = r
		h = s
		i = 0
		goto a
	}
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = ae
	u = base.B2i32(ae == 0)
	goto t
u:
	af = a2
	goto v
w:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(f == 1) != 0 {
		goto aB
	}
aC:
	goto x
aB:
	m.StepsLeft = b - 1
	Fn2166(m, c, t)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a4 = m.G1
	if a4 == ag {
		g = t
		h = u
		i = ag
		goto a
	}
	goto aC
y:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = ah
	w = base.B2i32(ah == 0)
	goto z
A:
	ai = a6
	goto B
C:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(f == 2) != 0 {
		goto aD
	}
aE:
	goto D
aD:
	m.StepsLeft = b - 1
	Fn2411(m, c, v)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		g = v
		h = w
		i = 2
		goto a
	}
	goto aE
E:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = aj
	y = base.B2i32(aj == 0)
	goto F
G:
	ak = ba
	goto H
I:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 3) != 0 {
		goto aF
	}
aG:
	goto J
aF:
	m.StepsLeft = b - 1
	Fn2166(m, c, x)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		g = x
		h = y
		i = 3
		goto a
	}
	goto aG
K:
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = al
	z = base.B2i32(al == 0)
	goto L
M:
	if z != 0 {
		Q = z
		goto af
	}
	A = base.B2i32(c == 0)
	goto N
O:
	if A != 0 {
		O = A
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bg) <= uint32(d) {
		goto aH
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bh) <= uint32(d) {
		goto aI
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(bi)) {
		an = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = an
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		F = d
		j = an
		goto b
	}
aH:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+552))
	ap = base.B2i32(ao == 0)
	if ao == 0 {
		O = ap
		goto d
	}
	B = ap
	goto P
aI:
	am = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	F = d
	j = am
	goto b
Q:
	m.StepsLeft = b - 1
	Fn2165(m, c, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		g = d
		h = B
		i = 4
		goto a
	}
	goto R
S:
	bn = *(*int32)(unsafe.Add(a, _consts[27]))
	C = base.B2i32(bn == 0)
	goto T
U:
	if C != 0 {
		as = C
		goto aa
	}
	bp = *(*int32)(unsafe.Add(a, _consts[28]))
	D = bp
	goto V
W:
	m.StepsLeft = b - 1
	br = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		g = d
		h = D
		i = 5
		goto a
	}
	P = br
	goto X
Y:
	bu = 20090600
	bv = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bv - P
	bw = 20090636
	bx = *(*int32)(unsafe.Add(a, _consts[30]))
	aq = bx - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aq
	ar = aq
	goto Z
ab:
	bz = *(*int32)(unsafe.Add(a, _consts[31]))
	E = bz
	goto ac
ad:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		g = d
		h = E
		i = 6
		goto a
	}
	goto ae
ag:
	at = base.B2i32(c == 0)
	if c == 0 {
		R = at
		n = Q
		goto e
	}
	au = at
	goto ah
ai:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bE) <= uint32(e) {
		goto aJ
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bF) <= uint32(e) {
		goto aK
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(e) < uint32(bG)) {
		aw = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = aw
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = e
		K = aw
		L = j
		goto c
	}
aJ:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+552))
	ay = base.B2i32(ax == 0)
	if ax == 0 {
		R = ay
		n = j
		goto e
	}
	G = ay
	goto aj
aK:
	av = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	K = av
	L = j
	goto c
ak:
	m.StepsLeft = b - 1
	Fn2165(m, c, e)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		g = G
		h = j
		i = 7
		goto a
	}
	goto al
am:
	bL = *(*int32)(unsafe.Add(a, _consts[27]))
	H = base.B2i32(bL == 0)
	goto an
ao:
	if H != 0 {
		aD = H
		T = n
		goto au
	}
	bN = *(*int32)(unsafe.Add(a, _consts[28]))
	I = bN
	goto ap
aq:
	m.StepsLeft = b - 1
	bP = m.T0[I].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		g = I
		h = n
		i = 8
		goto a
	}
	S = bP
	goto ar
as:
	bS = 20090600
	az = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = az - S
	bT = 20090636
	bU = *(*int32)(unsafe.Add(a, _consts[30]))
	aA = bU - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aA
	aB = aA
	aC = az
	goto at
av:
	bW = *(*int32)(unsafe.Add(a, _consts[31]))
	J = bW
	goto aw
ax:
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = J
		h = T
		i = 9
		goto a
	}
	goto ay
az:
	aE = bZ
	goto aA
}
func Fn2916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, an, ao, ap, aq, ar, n, as, at, au, av, aw, ax, ay, az, f int32
	var d, x, t, y, z, U, r, aA, aB, aC, aD, aE, aF, aG, g, aH int32
	var aI, A, V, aJ, W, aK, aL, N, aM, X, aN, aO, B, aP, aQ, C int32
	var aR, aS, Y, aT, u, aU, aV, aW, v, aX, aY, aZ, o, a0, a1, D int32
	var a2, a3, a4, O, a5, a6, a7, P, a8, a9, ba, Q, bb, R, Z, S int32
	var bc, bd, E, be, bf, bg, aa, ab, F, ac, bh, ad, e, T, s, bi int32
	var bj, p, ae, bk, bl, bm, bn, G, af, bo, bp, bq, br, H, ag, bs int32
	var bt, bu, bv, I, ah, bw, bx, by, bz, J, ai, bA, bB, bC, K, c int32
	var bD, h, i, j, k, l, bE, bF, bG, bH, bI, bJ, q, bK, bL, bM int32
	var aj, ak, al, am, w int64
	_, _ = a6, a9
	L = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	f = l0
	d = l1
	x = l2
	t = l3
	y = l4
	z = l5
	U = L
	r = L
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	g = L
h:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto i
	}
	A = base.B2i32(f == 0)
j:
	if A != 0 {
		goto k
	}
	V = 1
l:
	if V != 0 {
		goto m
	}
	X = A
n:
	aN = m.G1
	if aN == 0 {
		goto o
	}
	B = X
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	C = B
r:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	u = C
t:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	v = r
v:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	o = u
x:
	a0 = m.G1
	if a0 == 0 {
		goto y
	}
	D = f
z:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
	O = D
B:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	R = O
	Z = o
	S = v
D:
	bc = m.G1
	if bc == 0 {
		goto E
	}
	E = Z
F:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
	aa = E
H:
	ab = R
	F = aa
	ac = S
I:
	bh = m.G1
	if F != 0 {
		goto J
	}
	ad = 1
K:
	if ad == 0 {
		K = d
		c = F
		goto b
	}
	e = ab
	T = F
	s = ac
d:
	bi = m.G1
	bj = m.G1
	if bj != 0 {
		goto L
	}
	p = base.B2i32(d == 0)
M:
	if p != 0 {
		goto N
	}
	ae = 1
O:
	if ae != 0 {
		goto P
	}
Q:
	bm = m.G1
	bn = m.G1
	if bn != 0 {
		goto R
	}
	G = base.B2i32(x == 0)
S:
	if G != 0 {
		goto T
	}
	af = 1
U:
	if af != 0 {
		goto V
	}
W:
	bq = m.G1
	br = m.G1
	if br != 0 {
		goto X
	}
	H = base.B2i32(t == 0)
Y:
	if H != 0 {
		goto Z
	}
	ag = 1
aa:
	if ag != 0 {
		goto ab
	}
ac:
	bu = m.G1
	bv = m.G1
	if bv != 0 {
		goto ad
	}
	I = base.B2i32(y == 0)
ae:
	if I != 0 {
		goto af
	}
	ah = 1
ag:
	if ah != 0 {
		goto ah
	}
ai:
	by = m.G1
	bz = m.G1
	if bz != 0 {
		goto aj
	}
	J = base.B2i32(z == 0)
ak:
	if J != 0 {
		goto al
	}
	ai = 1
am:
	if ai != 0 {
		goto an
	}
ao:
	bC = m.G1
	if bC == 0 {
		goto ap
	}
	K = J
	c = p
b:
	bD = m.G1
	if bD == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 32
	ar = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(n)+8))
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+28))
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = as
	d = az
	x = at
	t = au
	y = av
	z = aw
	U = ax
	r = ay
	goto f
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = l
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = k
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 32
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
	g = aG
	goto h
i:
	A = U
	goto j
k:
	V = aH
	goto l
m:
	aJ = m.G1
	W = 0
	if base.B2i32(aJ == W)|base.B2i32(g == W) != 0 {
		goto ar
	}
	N = A
as:
	aM = m.G1
	if aM == 0 {
		ab = f
		F = N
		ac = r
		goto I
	}
	X = N
	goto n
ar:
	m.StepsLeft = b - 1
	aK = Fn2190(m, f, 48)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		h = f
		i = d
		j = A
		k = r
		l = 0
		goto a
	}
	N = aK
	goto as
o:
	aO = *(*int32)(unsafe.Add(a, _consts[27]))
	B = base.B2i32(aO == 0)
	goto p
q:
	if B != 0 {
		R = f
		Z = B
		S = r
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[34]))
	C = aQ
	goto r
s:
	m.StepsLeft = b - 1
	aS = m.T0[C].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aT = m.G1
	if aT == Y {
		h = f
		i = d
		j = C
		k = r
		l = Y
		goto a
	}
	u = aS
	goto t
u:
	aV = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(aV) <= 47 {
		goto at
	}
au:
	aj = *(*int64)(unsafe.Add(a, _consts[36]))
	if aj <= 0 {
		goto c
	}
	ak = base.I64_extend_i32_s(u)
	al = int64(*(*uint32)(unsafe.Add(a, _consts[29])))
	if aj-ak <= al {
		goto av
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 0
c:
	aW = *(*int32)(unsafe.Add(a, _consts[38]))
	v = aW
	goto v
at:
	*(*int32)(unsafe.Add(a, _consts[35])) = 48
	goto au
av:
	*(*int32)(unsafe.Add(a, _consts[37])) = 1
	am = *(*int64)(unsafe.Add(a, _consts[39]))
	if am == 0 {
		goto c
	}
	if al < am-ak {
		goto c
	}
	e = f
	T = u
	s = r
	goto d
w:
	m.StepsLeft = b - 1
	aY = m.T0[v].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		h = f
		i = d
		j = u
		k = v
		l = 2
		goto a
	}
	o = aY
	goto x
y:
	if o == 0 {
		e = f
		T = o
		s = v
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[28]))
	D = a1
	goto z
A:
	m.StepsLeft = b - 1
	a3 = m.T0[D].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		h = D
		i = d
		j = o
		k = v
		l = 3
		goto a
	}
	O = a3
	goto B
C:
	a6 = 20090600
	a7 = *(*int32)(unsafe.Add(a, _consts[29]))
	P = a7 + O
	*(*int32)(unsafe.Add(a, _consts[29])) = P
	a8 = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(a8) < uint32(P) {
		goto aw
	}
ax:
	a9 = 20090636
	ba = *(*int32)(unsafe.Add(a, _consts[30]))
	Q = ba + 1
	*(*int32)(unsafe.Add(a, _consts[30])) = Q
	bb = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(Q) <= uint32(bb) {
		K = d
		c = o
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = Q
	K = d
	c = o
	goto b
aw:
	*(*int32)(unsafe.Add(a, _consts[40])) = P
	goto ax
E:
	bd = *(*int32)(unsafe.Add(a, _consts[38]))
	E = bd
	goto F
G:
	m.StepsLeft = b - 1
	bf = m.T0[E].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		h = R
		i = d
		j = E
		k = S
		l = 4
		goto a
	}
	aa = bf
	goto H
J:
	ad = bh
	goto K
L:
	p = T
	goto M
N:
	ae = bi
	goto O
P:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 5) != 0 {
		goto ay
	}
az:
	goto Q
ay:
	m.StepsLeft = b - 1
	Fn2411(m, e, d)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		h = e
		i = d
		j = p
		k = s
		l = 5
		goto a
	}
	goto az
R:
	G = d
	goto S
T:
	af = bm
	goto U
V:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(g == 6) != 0 {
		goto aA
	}
aB:
	goto W
aA:
	m.StepsLeft = b - 1
	Fn2166(m, e, x)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		h = e
		i = G
		j = p
		k = s
		l = 6
		goto a
	}
	goto aB
X:
	H = G
	goto Y
Z:
	ag = bq
	goto aa
ab:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 7) != 0 {
		goto aC
	}
aD:
	goto ac
aC:
	m.StepsLeft = b - 1
	Fn2411(m, e, t)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		h = e
		i = H
		j = p
		k = s
		l = 7
		goto a
	}
	goto aD
ad:
	I = H
	goto ae
af:
	ah = bu
	goto ag
ah:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 8) != 0 {
		goto aE
	}
aF:
	goto ai
aE:
	m.StepsLeft = b - 1
	Fn2166(m, e, y)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		h = e
		i = I
		j = p
		k = s
		l = 8
		goto a
	}
	goto aF
aj:
	J = I
	goto ak
al:
	ai = by
	goto am
an:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 9) != 0 {
		goto aG
	}
aH:
	goto ao
aG:
	m.StepsLeft = b - 1
	Fn2868(m, e, z)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		h = e
		i = J
		j = p
		k = s
		l = 9
		goto a
	}
	goto aH
ap:
	m.StepsLeft = b
	return 0
aq:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(base.B2i32(t != 0))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	m.StepsLeft = b
	return c
}
func Fn3335(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, aI, aJ, aK, aL, aM, r, aN, aO, aP, aQ, aR, aS, u, V, W int32
	var X, Y, Z, aT, aU, aV, aW, aX, aY, aZ, i, a0, N, a1, aa, a2 int32
	var a3, ab, ac, ad, d, ae, s, af, ag, ah, O, a4, ai, aj, v, x int32
	var y, a5, P, z, a6, ak, a7, a8, a9, al, p, e, ba, A, bb, bc int32
	var b, bd, am, be, bf, B, bg, bh, C, bi, bj, bk, an, bl, ao, ap int32
	var aq, D, bm, bn, bo, Q, bp, bq, E, br, bs, F, bt, bu, bv, R int32
	var bw, bx, ar, by, bz, as, at, au, av, G, bA, bB, w, bC, bD, bE int32
	var aw, j, bF, bG, H, bH, bI, bJ, ax, bK, ay, az, aA, I, bL, bM int32
	var bN, S, bO, bP, J, bQ, bR, K, bS, bT, bU, T, bV, bW, aB, bX int32
	var bY, aC, aD, aE, aF, U, bZ, b0, L, b1, b2, f, g, h, b3, aG int32
	var aH, k, l, n, o, b4, b5, b6, b7, b8, b9, t, ca, cb, cc int32
	_, _, _, _ = bx, by, bW, bX
	q = 0
	aI = m.G1
	if aI == 2 {
		goto g
	}
	u = l0
	V = q
	W = q
	X = q
	Y = q
	Z = q
h:
	aT = m.G1
	if aT == 2 {
		goto i
	}
	i = q
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	ab = u
	ac = V
	ad = W
	d = X
	ae = Z
l:
	s = ab
	af = ac
	ag = ad
	ah = Y
	O = ae
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	v = af
	x = ag
	y = ah
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	z = y
q:
	a6 = m.G1
	ak = 0
	if base.B2i32(a6 == ak)|base.B2i32(i == ak) != 0 {
		goto r
	}
s:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	al = v
u:
	p = al
	e = z
d:
	ba = m.G1
	if ba != 0 {
		goto v
	}
	A = base.B2i32(p&48 == 0)
w:
	bb = m.G1
	if bb == 0 {
		goto x
	}
	b = A
y:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
A:
	bf = m.G1
	if bf != 0 {
		goto B
	}
	B = base.B2i32(p&16 == 0)
C:
	bg = m.G1
	if bg == 0 {
		goto D
	}
	C = B
E:
	bi = m.G1
	if bi == 0 {
		goto F
	}
	D = C
G:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
I:
	bo = m.G1
	if bo == 0 {
		f = D
		g = b
		h = e
		goto a
	}
	Q = D
e:
	bp = m.G1
	if bp == 0 {
		goto J
	}
	E = Q
K:
	br = m.G1
	if br == 0 {
		goto L
	}
	F = E
M:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	R = F
O:
	bw = m.G1
	if bw == 0 {
		goto P
	}
	at = R
	au = e
Q:
	av = at
	G = au
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	w = av
T:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 4) != 0 {
		goto U
	}
V:
	bE = m.G1
	if bE == 0 {
		f = w
		g = b
		h = G
		goto a
	}
	aw = w
	j = G
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	H = aw
Y:
	bH = m.G1
	if bH == 0 {
		goto Z
	}
	I = H
aa:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(i == 5) != 0 {
		goto ab
	}
ac:
	bN = m.G1
	if bN == 0 {
		f = I
		g = b
		h = j
		goto a
	}
	S = I
f:
	bO = m.G1
	if bO == 0 {
		goto ad
	}
	J = S
ae:
	bQ = m.G1
	if bQ == 0 {
		goto af
	}
	K = J
ag:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 6) != 0 {
		goto ah
	}
	T = K
ai:
	bV = m.G1
	if bV == 0 {
		goto aj
	}
	aD = T
	aE = j
ak:
	aF = aD
	U = aE
al:
	bZ = m.G1
	if bZ == 0 {
		goto am
	}
	L = aF
an:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 7) != 0 {
		goto ao
	}
ap:
	f = L
	g = b
	h = U
a:
	b3 = m.G1
	if b3 == 0 {
		goto aq
	}
c:
	m.StepsLeft = c
	return
g:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	u = aN
	V = aS
	W = aO
	X = aP
	Y = aQ
	Z = aR
	goto h
b:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = o
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = O
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 24
	m.StepsLeft = c
	return
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	i = aZ
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if N <= 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	aa = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ab = a3
	ac = N
	ad = aa
	d = a2
	ae = N * 48
	goto l
n:
	ai = s + 10
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	v = aj
	x = ai
	y = base.B2i32(aj&1 == 0)
	goto o
p:
	if y != 0 {
		p = v
		e = y
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P == 0 {
		p = v
		e = P
		goto d
	}
	z = P
	goto q
r:
	m.StepsLeft = c - 1
	Fn2166(m, d, z)
	a = m.M
	c = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		k = v
		l = x
		n = z
		o = 0
		goto b
	}
	goto s
t:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	al = a9
	goto u
v:
	A = x
	goto w
x:
	if A != 0 {
		f = p
		g = A
		h = e
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(s+24)))
	b = bc
	goto y
z:
	m.StepsLeft = c - 1
	Fn3335(m, b)
	a = m.M
	c = m.StepsLeft
	am = 1
	be = m.G1
	if be == am {
		k = p
		l = b
		n = e
		o = am
		goto b
	}
	goto A
B:
	B = p
	goto C
D:
	if B != 0 {
		aw = B
		j = e
		goto W
	}
	bh = base.B2i32(b == 0)
	if b == 0 {
		f = bh
		g = b
		h = e
		goto a
	}
	C = base.B2i32(d == 0)
	goto E
F:
	if C != 0 {
		Q = C
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(bj) <= uint32(b) {
		goto ar
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(bk) <= uint32(b) {
		goto as
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(b) < uint32(bl)) {
		ao = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = ao
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = b
		f = ao
		g = b
		h = e
		goto a
	}
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+552))
	aq = base.B2i32(ap == 0)
	if ap == 0 {
		Q = aq
		goto e
	}
	D = aq
	goto G
as:
	an = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b
	f = an
	g = b
	h = e
	goto a
H:
	m.StepsLeft = c - 1
	Fn2165(m, d, b)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		k = D
		l = b
		n = e
		o = 2
		goto b
	}
	goto I
J:
	bq = *(*int32)(unsafe.Add(a, _consts[27]))
	E = base.B2i32(bq == 0)
	goto K
L:
	if E != 0 {
		av = E
		G = e
		goto R
	}
	bs = *(*int32)(unsafe.Add(a, _consts[28]))
	F = bs
	goto M
N:
	m.StepsLeft = c - 1
	bu = m.T0[F].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		k = F
		l = b
		n = e
		o = 3
		goto b
	}
	R = bu
	goto O
P:
	bx = 20090600
	ar = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ar - R
	by = 20090636
	bz = *(*int32)(unsafe.Add(a, _consts[30]))
	as = bz - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = as
	at = as
	au = ar
	goto Q
S:
	bB = *(*int32)(unsafe.Add(a, _consts[31]))
	w = bB
	goto T
U:
	m.StepsLeft = c - 1
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		k = w
		l = b
		n = G
		o = 4
		goto b
	}
	goto V
X:
	bG = base.B2i32(b == 0)
	if b == 0 {
		f = bG
		g = b
		h = j
		goto a
	}
	H = base.B2i32(d == 0)
	goto Y
Z:
	if H != 0 {
		S = H
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(bI) <= uint32(b) {
		goto at
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(bJ) <= uint32(b) {
		goto au
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(b) < uint32(bK)) {
		ay = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = ay
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = b
		f = ay
		g = b
		h = j
		goto a
	}
at:
	az = *(*int32)(unsafe.Add(a, uint32(d)+552))
	aA = base.B2i32(az == 0)
	if az == 0 {
		S = aA
		goto f
	}
	I = aA
	goto aa
au:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b
	f = ax
	g = b
	h = j
	goto a
ab:
	m.StepsLeft = c - 1
	Fn2165(m, d, b)
	a = m.M
	c = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		k = I
		l = b
		n = j
		o = 5
		goto b
	}
	goto ac
ad:
	bP = *(*int32)(unsafe.Add(a, _consts[27]))
	J = base.B2i32(bP == 0)
	goto ae
af:
	if J != 0 {
		aF = J
		U = j
		goto al
	}
	bR = *(*int32)(unsafe.Add(a, _consts[28]))
	K = bR
	goto ag
ah:
	m.StepsLeft = c - 1
	bT = m.T0[K].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		k = K
		l = b
		n = j
		o = 6
		goto b
	}
	T = bT
	goto ai
aj:
	bW = 20090600
	aB = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = aB - T
	bX = 20090636
	bY = *(*int32)(unsafe.Add(a, _consts[30]))
	aC = bY - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aC
	aD = aC
	aE = aB
	goto ak
am:
	b0 = *(*int32)(unsafe.Add(a, _consts[31]))
	L = b0
	goto an
ao:
	m.StepsLeft = c - 1
	m.T0[L].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		k = L
		l = b
		n = U
		o = 7
		goto b
	}
	goto ap
aq:
	aG = 48
	aH = O - aG
	if aH != 0 {
		s = s + aG
		af = f
		ag = g
		ah = h
		O = aH
		goto m
	}
	goto c
	goto c
}
func Fn3356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a0, a1, a2, a3, a4, c, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, f, n, s, y, t, o, i, u, ai, aj, ak, al int32
	var am, bi, bj, bk, bl, bm, bn, bo, v, bp, an, ao, ap, bq, aq, e int32
	var V, j, h, br, ar, z, bs, bt, bu, bv, w, A, bw, as, bx, by int32
	var W, bz, bA, bB, B, bC, bD, at, bE, C, bF, bG, bH, au, av, bI int32
	var bJ, D, aw, bK, X, Y, bL, ax, ay, az, aA, aB, aC, E, aD, F int32
	var aE, G, aF, p, aG, k, bM, aH, H, bN, bO, aI, bP, I, x, Z int32
	var bQ, bR, bS, aa, bT, aJ, bU, ab, J, bV, bW, bX, ac, bY, bZ, b0 int32
	var aK, aL, aM, ad, aN, aO, aP, ae, af, aQ, b1, aR, g, b2, K, L int32
	var N, O, P, Q, R, S, T, b3, b4, b5, b6, b7, b8, d, b9, ca int32
	var cb int32
	var aS, cc, cd, aT, aU, ce, aV, aW, ag, aX, q, ah, cf, cg, ch, aY int64
	var r, ci, cj, aZ, U int64
	l = 0
	aS = 0
	a0 = m.G1
	if a0 == 2 {
		goto d
	}
	f = l0
	n = l1
	s = l2
	y = l3
	t = l4
	o = l5
	i = l6
	u = l7
	ai = l
	aj = l
	ak = l
	al = l
	aT = aS
	am = l
	aU = aS
e:
	bi = m.G1
	if bi == 2 {
		goto f
	}
	v = l
g:
	bp = m.G1
	if bp == 0 {
		goto h
	}
	e = ai
	V = aj
	j = ak
	q = aT
	h = am
	ah = aU
i:
	br = m.G1
	if br == 0 {
		goto j
	}
	w = V
	A = al
k:
	bw = m.G1
	as = 0
	if base.B2i32(bw == as)|base.B2i32(v == as) != 0 {
		goto l
	}
	W = A
m:
	bz = m.G1
	if bz|W == 0 {
		goto n
	}
	B = W
o:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(v == 1) != 0 {
		goto p
	}
	C = w
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	az = n
	aA = s
	aB = u
	aC = e
	E = C
	aD = j
	F = B
	aY = q
s:
	aE = az
	G = aA
	aF = o
	p = aB
	aG = aC
	k = aD
	r = aY
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = m.G1
	if bM == 0 {
		goto u
	}
	I = aE
	x = aF
	Z = aG
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(v == 2) != 0 {
		goto w
	}
	aa = Z
x:
	bT = m.G1
	if bT|aa == 0 {
		goto y
	}
	ab = I
	J = aa
z:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(v == 3) != 0 {
		goto A
	}
	ac = ab
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	aR = J
D:
	g = aR
a:
	b2 = m.G1
	if b2 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 68
	a4 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	be = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cc = *(*int64)(unsafe.Add(a, uint32(c)+48))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cd = *(*int64)(unsafe.Add(a, uint32(c)+60))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = a5
	n = bh
	s = a6
	y = a7
	t = a8
	o = a9
	i = ba
	u = bb
	ai = bc
	aj = bd
	ak = be
	al = bf
	aT = cc
	am = bg
	aU = cd
	goto e
b:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = T
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = ah
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 68
	m.StepsLeft = b
	return 0
f:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	v = bo
	goto g
h:
	ce = *(*int64)(unsafe.Add(a, uint32(i)))
	an = *(*int32)(unsafe.Add(a, uint32(n)+36))
	ao = t - 8
	aV = -1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = ao + 16
	aW = 1
	ag = aV + aW
	aX = aW << (uint(ag) % 64)
	if aX&ce != 0 {
		ao = ap
		aV = ag
		goto F
	}
	bq = *(*int32)(unsafe.Add(a, uint32(an)))
	aq = 0
	e = aq
	V = base.B2i32(bq <= aq)
	j = ap
	q = ag
	h = an
	ah = aX
	goto i
j:
	if V != 0 {
		g = e
		goto a
	}
	cf = int64(*(*int32)(unsafe.Add(a, uint32(t))))
	if cf <= q {
		g = e
		goto a
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(h)+20)))
	if ar == 0 {
		g = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	switch bs - 168 {
	case 0, 2:
	default:
		g = e
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if bt != y {
		g = e
		goto a
	}
	bu = int32(*(*int16)(unsafe.Add(a, uint32(z)+32)))
	if bu != ar-1 {
		g = e
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	w = bv
	A = z
	goto k
l:
	m.StepsLeft = b - 1
	bx = Fn2437(m, f, A)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		K = n
		L = s
		N = o
		O = u
		P = e
		Q = w
		R = j
		S = A
		U = q
		T = 0
		goto b
	}
	W = bx
	goto m
n:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	B = bB
	goto o
p:
	m.StepsLeft = b - 1
	bD = Fn2437(m, f, w)
	a = m.M
	b = m.StepsLeft
	at = 1
	bE = m.G1
	if bE == at {
		K = n
		L = s
		N = o
		O = u
		P = e
		Q = w
		R = j
		S = B
		U = q
		T = at
		goto b
	}
	C = bD
	goto q
r:
	if C != 0 {
		goto G
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	au = bH
H:
	if au != B {
		g = e
		goto a
	}
	av = u & 64
	if av != 0 {
		X = e
		Y = 0
		goto c
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	D = bI ^ bJ
	if D&2 != 0 {
		goto I
	}
	aw = 0
	if D&1 == aw {
		X = D
		Y = aw
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+43)))
	if bK&2 != 0 {
		goto J
	}
	cg = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = cg | int64(1)<<(uint(base.I64_extend_i32_u(s))%64)
	X = D
	Y = 1
c:
	ch = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ah | ch
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = base.B2i32(2 <= bL)
	if ax == 0 {
		goto K
	}
	ay = 24
	az = ax
	aA = 1
	aB = j + ay
	aC = X
	E = Y
	aD = h + ay
	F = av
	aY = q + 1
	goto s
G:
	au = C
	goto H
I:
	m.StepsLeft = b
	return 0
J:
	m.StepsLeft = b
	return 0
K:
	m.StepsLeft = b
	return 1
u:
	ci = int64(*(*int32)(unsafe.Add(a, uint32(t))))
	if ci <= r {
		goto L
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(k+12))))
	if aH == 0 {
		goto M
	}
	H = *(*int32)(unsafe.Add(a, uint32(p-8)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	switch bN - 168 {
	case 0, 2:
		goto N
	default:
		g = 1
		goto a
	}
L:
	m.StepsLeft = b
	return 1
M:
	m.StepsLeft = b
	return 1
N:
	bO = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if y != bO {
		goto O
	}
	aI = int32(*(*int16)(unsafe.Add(a, uint32(H)+32)))
	if aI != aH-1 {
		goto P
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	I = H
	x = bP
	Z = aI
	goto v
O:
	m.StepsLeft = b
	return 1
P:
	m.StepsLeft = b
	return 1
w:
	m.StepsLeft = b - 1
	bR = Fn2437(m, f, I)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		K = I
		L = G
		N = x
		O = p
		P = Z
		Q = E
		R = k
		S = F
		U = r
		T = 2
		goto b
	}
	aa = bR
	goto x
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	bU = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	ab = aJ
	J = bU
	goto z
A:
	m.StepsLeft = b - 1
	bW = Fn2437(m, f, x)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		K = ab
		L = G
		N = x
		O = p
		P = J
		Q = E
		R = k
		S = F
		U = r
		T = 3
		goto b
	}
	ac = bW
	goto B
C:
	if ac != 0 {
		goto Q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	aK = b0
R:
	if aK != J {
		goto S
	}
	if F == 0 {
		goto T
	}
	aO = x
U:
	cj = *(*int64)(unsafe.Add(a, uint32(i)))
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(i))) = cj | aZ<<(uint(r)%64)
	aP = 16
	ae = 1
	af = G + ae
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	b1 = base.B2i32(af < aQ)
	if af < aQ {
		aE = b1
		G = af
		aF = aO
		p = p + aP
		aG = ae
		k = k + aP
		r = r + aZ
		goto t
	}
	aR = ae
	goto D
Q:
	aK = ac
	goto R
S:
	m.StepsLeft = b
	return 1
T:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if (aL^aM)&2 != 0 {
		goto V
	}
	ad = 1
	aN = aM & ad
	if aN != E^aL&ad {
		g = ad
		goto a
	}
	aO = aN
	goto U
V:
	m.StepsLeft = b
	return 1
E:
	m.StepsLeft = b
	return g
}
func Fn3530(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bU, bV, bW, bX, bY, y, bZ, b0, b1, b2, b3, b4, n, ak, e int32
	var aI, aJ, al, b5, b6, b7, b8, b9, ca, cb, j, cc, cd, aK, Y, c int32
	var am, ce, aL, aM, k, x, Z, cf, aN, D, aO, cg, aP, aQ, ch, aR int32
	var L, ci, cj, ck, cl, aa, ab, aS, cm, ac, an, ao, ap, cn, aT, aU int32
	var co, cp, aV, cq, E, N, O, P, cr, cs, ad, ct, aq, cu, cv, aW int32
	var cw, aX, aY, aZ, a0, cx, a1, f, a2, g, a3, cy, a4, cz, cA, Q int32
	var o, cB, cC, cD, cE, ae, cF, af, a5, cG, cH, ag, cI, cJ, ah, cK int32
	var cL, cM, d, cN, l, cO, cP, cQ, a6, a7, cR, a8, cS, cT, cU, cV int32
	var cW, a9, cX, cY, F, ar, cZ, c0, c1, c2, c3, c4, c5, as, c6, c7 int32
	var ba, c8, R, bb, bc, c9, bd, da, db, dc, dd, de, at, df, be, dg int32
	var h, au, dh, di, dj, dk, bf, dl, bg, av, dm, bh, dn, do, bi, bj int32
	var S, dp, bk, bl, bm, bn, dq, dr, ds, dt, du, dv, bo, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, bp, dL, dM, dN int32
	var dO, dP, bq, dQ, dR, G, aw, dS, dT, dU, dV, dW, dX, dY, ax, dZ int32
	var d0, br, d1, T, bs, bt, d2, bu, d3, d4, d5, d6, d7, ay, d8, bv int32
	var d9, i, az, ea, eb, ec, ed, bw, ee, bx, aA, ef, by, eg, eh, bz int32
	var bA, U, ei, bB, bC, bD, bE, ej, ek, el, em, en, eo, bF, ep, eq int32
	var er, es, z, A, et, eu, bG, ev, V, bH, bI, ew, bJ, ex, ey, ez int32
	var eA, eB, bK, eC, H, eD, eE, eF, eG, eH, eI, eJ, bL, eK, eL, eM int32
	var bM, bN, aB, eN, bO, eO, eP, eQ, eR, eS, eT, eU, eV, eW, bP, eX int32
	var eY, eZ, e0, e1, e2, e3, e4, p, q, r, s, t, u, e5, e6, e7 int32
	var e8, e9, fa, B, fb, fc, fd int32
	var fe, I, ff, fg, J, aC, W, aD, aE, C, bQ, K, ai, bR, bS, aF int64
	var aj, aG, v, fh, aH, w int64
	var bT float64
	_ = cl
	X = 0
	bU = m.G1
	if bU == 2 {
		goto m
	}
	n = l0
	ak = l1
	e = l2
	aI = X
	aJ = X
	I = 0
	al = X
n:
	b5 = m.G1
	if b5 == 2 {
		goto o
	}
	j = X
p:
	cc = m.G1
	if cc == 0 {
		goto q
	}
	Y = ak
	c = aI
	am = aJ
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	k = Y
	x = am
	Z = al
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	ac = n
	an = k
	ao = x
	aC = I
	ap = Z
v:
	cn = m.G1
	aT = 0
	if base.B2i32(cn == aT)|base.B2i32(j == aT) != 0 {
		goto w
	}
	aV = ac
x:
	cq = m.G1
	if cq == 0 {
		goto e
	}
	E = aV
	N = an
	O = ao
	W = aC
	P = ap
f:
	cr = m.G1
	if cr == 0 {
		goto y
	}
	ad = E
z:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
	aW = ad
B:
	cw = m.G1
	if cw == 0 {
		goto e
	}
	aX = aW
	aY = N
	aZ = O
	aD = W
	a0 = P
C:
	cx = m.G1
	if cx != 0 {
		goto D
	}
	a1 = base.I32_wrap_i64(aD)
E:
	f = aX
	a2 = aY
	g = a1
	aE = aD
	a3 = a0
F:
	cy = m.G1
	if cy == 0 {
		goto G
	}
	Q = a2
	o = a3
H:
	cB = m.G1
	if cB == 0 {
		goto I
	}
J:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(j == 2) != 0 {
		goto K
	}
	ae = Q
L:
	cF = m.G1
	if cF == 0 {
		goto M
	}
	ag = ae
g:
	cI = m.G1
	if cI == 0 {
		goto N
	}
	ah = ag
	K = aE
O:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(j == 3) != 0 {
		goto P
	}
	d = e
Q:
	cN = m.G1
	if cN != 0 {
		goto R
	}
	l = base.B2i32(d == 0)
S:
	cO = m.G1
	cP = m.G1
	if cP != 0 {
		goto T
	}
	if l != 0 {
		aG = K
		goto U
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	a6 = base.B2i32(cQ == 0)
V:
	if a6 != 0 {
		goto W
	}
	a7 = 1
X:
	if a7 != 0 {
		goto Y
	}
	bR = K
Z:
	dE = m.G1
	if dE == 0 {
		goto aa
	}
	aj = bR
ab:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(j == 6) != 0 {
		goto ac
	}
ad:
	dJ = m.G1
	if dJ == 0 {
		z = l
		A = d
		v = aj
		goto b
	}
	aG = aj
U:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(j == 7) != 0 {
		goto ae
	}
af:
	z = l
	A = d
	v = aG
b:
	et = m.G1
	eu = m.G1
	if eu != 0 {
		goto ag
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+17)))
	V = bG
	bH = base.B2i32(ev&144 == 0)
ah:
	if bH != 0 {
		goto ai
	}
	bI = 1
aj:
	if bI != 0 {
		goto ak
	}
al:
	e2 = m.G1
	if e2 == 0 {
		goto am
	}
e:
	e4 = m.G1
	if e4 == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
m:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 32
	bY = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fe = *(*int64)(unsafe.Add(a, uint32(y)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = bZ
	ak = b4
	e = b0
	aI = b1
	aJ = b2
	I = fe
	al = b3
	goto n
a:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = u
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = t
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 32
	m.StepsLeft = b
	return
o:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	j = cb
	goto p
q:
	cd = m.G0
	aK = cd + -64
	m.G0 = aK
	Y = base.B2i32(ak != 2)
	c = aK
	am = 1
	goto r
s:
	if Y != 0 {
		f = n
		a2 = Y
		g = am
		aE = I
		a3 = al
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+16)))
	k = aL
	x = aM
	Z = base.B2i32(aM&36 == 0)
	goto t
u:
	if Z == 0 {
		goto ap
	}
	aN = 0
	D = base.B2i32(x&8 == aN)
	if D == aN {
		goto aq
	}
	cg = base.B2i32(x&18 == 0)
	if x&18 == 0 {
		E = n
		N = k
		O = cg
		W = I
		P = D
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = base.B2i32(aP == 0)
	if aP == 0 {
		E = n
		N = k
		O = aQ
		W = I
		P = D
		goto f
	}
	ch = m.G0
	aR = 16
	L = ch - aR
	m.G0 = L
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	m.StepsLeft = b - 1
	cl = Fn2383(m, ci, L+8, cj, ck)
	a = m.M
	b = m.StepsLeft
	fg = *(*int64)(unsafe.Add(a, uint32(L)+8))
	m.G0 = L + aR
	aa = aQ
	ab = D
	J = fg
h:
	aS = base.B2i32(uint64(J-1) < 15)
	if uint64(J-1) < 15 {
		aX = n
		aY = aS
		aZ = aa
		aD = J
		a0 = ab
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 1
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = cm
	an = aS
	ao = aa
	aC = J
	ap = ab
	goto v
ap:
	ff = *(*int64)(unsafe.Add(a, uint32(k)))
	aa = x
	ab = Z
	J = ff
	goto h
aq:
	bT = *(*float64)(unsafe.Add(a, uint32(k)))
	aO = base.F64_gt(base.F64_abs(bT), float64(9.223372036854775e+18))
	if aO != 0 {
		E = n
		N = aO
		O = x
		W = I
		P = D
		goto f
	}
	aa = x
	ab = D
	J = base.I64_trunc_sat_f64_s(bT)
	goto h
w:
	aU = 1
	m.StepsLeft = b - 1
	co = Fn2238(m, ac, 16948330, -1, aU, -1)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == aU {
		p = ac
		q = an
		r = e
		s = ao
		w = aC
		t = ap
		u = 0
		goto a
	}
	aV = co
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = 1
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	ad = cs
	goto z
A:
	aq = 1
	m.StepsLeft = b - 1
	cu = Fn2238(m, ad, 16948330, -1, aq, -1)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == aq {
		p = ad
		q = N
		r = e
		s = O
		w = W
		t = P
		u = aq
		goto a
	}
	aW = cu
	goto B
D:
	a1 = aZ
	goto E
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(a4)+16)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz&63)+uint32(_consts[42]))))
	Q = a4
	o = cA - 4
	goto H
I:
	switch o {
	case 0:
	case 1:
		goto e
	default:
		ag = Q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	goto J
K:
	m.StepsLeft = b - 1
	cD = Fn2822(m, Q, c)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		p = f
		q = Q
		r = e
		s = g
		w = aE
		t = o
		u = 2
		goto a
	}
	ae = cD
	goto L
M:
	af = base.B2i32(ae == 0)
	if ae == 0 {
		ag = af
		goto g
	}
	if g&4 != 0 {
		goto ar
	}
	if g&8 == 0 {
		goto as
	}
	a5 = 0
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	cH = Fn2836(m, c, a5, cG, 1)
	a = m.M
	b = m.StepsLeft
	z = af
	A = e
	v = base.I64_extend_i32_u(base.B2i32(cH == a5))
	goto b
ar:
	z = af
	A = e
	v = 1
	goto b
as:
	z = af
	A = e
	v = 0
	goto b
N:
	bQ = 0
	if g&3 == 0 {
		z = ag
		A = e
		v = bQ
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = cJ
	K = bQ
	goto O
P:
	m.StepsLeft = b - 1
	cL = Fn3513(m, f, ah, 6)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		p = f
		q = ah
		r = e
		s = g
		w = K
		t = o
		u = 3
		goto a
	}
	d = cL
	goto Q
R:
	l = ah
	goto S
T:
	a6 = l
	goto V
W:
	a7 = cO
	goto X
Y:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(j == 4) != 0 {
		goto at
	}
au:
	dA = m.G1
	if dA != 0 {
		goto av
	}
	ai = 0
aw:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(j == 5) != 0 {
		goto ax
	}
ay:
	dD = m.G1
	if dD == 0 {
		z = l
		A = d
		v = ai
		goto b
	}
	bR = ai
	goto Z
at:
	a8 = 0
	cS = m.G1
	if cS == 2 {
		goto az
	}
	F = f
	ar = a8
aA:
	cZ = m.G1
	if cZ == 2 {
		goto aB
	}
	as = a8
aC:
	c6 = m.G1
	c7 = m.G1
	if c7 != 0 {
		goto aD
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+17)))
	R = ba
	bb = base.B2i32(c8&144 == 0)
aE:
	if bb != 0 {
		goto aF
	}
	bc = 1
aG:
	if bc != 0 {
		goto aH
	}
aI:
	dd = m.G1
	if dd == 0 {
		goto aJ
	}
aK:
	at = R
aL:
	df = m.G1
	if df == 0 {
		goto aM
	}
	h = F
	au = at
aN:
	dh = m.G1
	if dh == 0 {
		goto aO
	}
	av = au
aP:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(as == 1) != 0 {
		goto aQ
	}
aR:
	do = m.G1
	if do == 0 {
		goto aS
	}
c:
	dz = m.G1
	if dz == 1 {
		p = f
		q = l
		r = d
		s = g
		w = K
		t = o
		u = 4
		goto a
	}
	goto au
az:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(a9)))
	cY = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	F = cX
	ar = cY
	goto aA
i:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bn
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bl
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bm
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 8
	goto c
aB:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	as = c5
	goto aC
aD:
	R = ar
	bb = ar
	goto aE
aF:
	bc = c6
	goto aG
aH:
	c9 = m.G1
	bd = 0
	if base.B2i32(c9 == bd)|base.B2i32(as == bd) != 0 {
		goto aT
	}
aU:
	db = m.G1
	if db == 0 {
		goto aV
	}
	goto aI
aT:
	m.StepsLeft = b - 1
	Fn2239(m, R)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		bl = F
		bm = R
		bn = 0
		goto i
	}
	goto aU
aV:
	dc = *(*int32)(unsafe.Add(a, uint32(F)))
	at = dc
	goto aL
aJ:
	de = 1
	*(*uint16)(unsafe.Add(a, uint32(R)+16)) = uint16(de)
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = 7
	be = *(*int32)(unsafe.Add(a, uint32(at)+20))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(be)+83)))
	h = be
	au = dg
	goto aN
aO:
	if au != 0 {
		goto c
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(h)+84)))
	if di != 0 {
		goto c
	}
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+83)) = uint8(dj)
	dk = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if 0 < dk {
		goto aW
	}
aX:
	bf = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+332)) = uint16(bf)
	dl = *(*int32)(unsafe.Add(a, uint32(h)+328))
	*(*int32)(unsafe.Add(a, uint32(h)+328)) = dl + 1
	bg = *(*int32)(unsafe.Add(a, uint32(h)+288))
	if bg == bf {
		goto c
	}
	av = bg
	goto aP
aW:
	*(*int32)(unsafe.Add(a, uint32(h)+320)) = 1
	goto aX
aQ:
	m.StepsLeft = b - 1
	Fn2234(m, av, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dn = m.G1
	if dn == bh {
		bl = h
		bm = av
		bn = bh
		goto i
	}
	goto aR
aS:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+288))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = 7
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+164))
	if bj == 0 {
		goto c
	}
	S = bj
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 7
	dp = *(*int32)(unsafe.Add(a, uint32(S)+40))
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = dp + 1
	bk = *(*int32)(unsafe.Add(a, uint32(S)+164))
	if bk != 0 {
		S = bk
		goto aY
	}
	goto c
av:
	ai = K
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2867(m, d)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		p = f
		q = l
		r = d
		s = g
		w = ai
		t = o
		u = 5
		goto a
	}
	goto ay
aa:
	bS = 0
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+34)))
	if dF != 0 {
		aF = bS
		goto j
	}
	if g&2 == 0 {
		goto aZ
	}
a0:
	aF = 1
j:
	aj = aF
	goto ab
aZ:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+37)))
	if dG != 0 {
		aF = bS
		goto j
	}
	goto a0
ac:
	m.StepsLeft = b - 1
	Fn2867(m, d)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		p = f
		q = l
		r = d
		s = g
		w = aj
		t = o
		u = 6
		goto a
	}
	goto ad
ae:
	bp = 0
	dL = m.G1
	if dL == 2 {
		goto a1
	}
	G = f
	aw = bp
a2:
	dS = m.G1
	if dS == 2 {
		goto a3
	}
	ax = bp
a4:
	dZ = m.G1
	d0 = m.G1
	if d0 != 0 {
		goto a5
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+17)))
	T = br
	bs = base.B2i32(d1&144 == 0)
a6:
	if bs != 0 {
		goto a7
	}
	bt = 1
a8:
	if bt != 0 {
		goto a9
	}
ba:
	d6 = m.G1
	if d6 == 0 {
		goto bb
	}
bc:
	ay = T
bd:
	d8 = m.G1
	if d8 == 0 {
		goto be
	}
	i = G
	az = ay
bf:
	ea = m.G1
	if ea == 0 {
		goto bg
	}
	aA = az
bh:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(ax == 1) != 0 {
		goto bi
	}
bj:
	eh = m.G1
	if eh == 0 {
		goto bk
	}
d:
	es = m.G1
	if es == 1 {
		p = f
		q = l
		r = d
		s = g
		w = aG
		t = o
		u = 7
		goto a
	}
	goto af
a1:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	dR = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	G = dQ
	aw = dR
	goto a2
k:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bE
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bC
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bD
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 8
	goto d
a3:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	ax = dY
	goto a4
a5:
	T = aw
	bs = aw
	goto a6
a7:
	bt = dZ
	goto a8
a9:
	d2 = m.G1
	bu = 0
	if base.B2i32(d2 == bu)|base.B2i32(ax == bu) != 0 {
		goto bl
	}
bm:
	d4 = m.G1
	if d4 == 0 {
		goto bn
	}
	goto ba
bl:
	m.StepsLeft = b - 1
	Fn2239(m, T)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		bC = G
		bD = T
		bE = 0
		goto k
	}
	goto bm
bn:
	d5 = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = d5
	goto bd
bb:
	d7 = 1
	*(*uint16)(unsafe.Add(a, uint32(T)+16)) = uint16(d7)
	goto bc
be:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = 7
	bv = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+83)))
	i = bv
	az = d9
	goto bf
bg:
	if az != 0 {
		goto d
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+84)))
	if eb != 0 {
		goto d
	}
	ec = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+83)) = uint8(ec)
	ed = *(*int32)(unsafe.Add(a, uint32(i)+220))
	if 0 < ed {
		goto bo
	}
bp:
	bw = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+332)) = uint16(bw)
	ee = *(*int32)(unsafe.Add(a, uint32(i)+328))
	*(*int32)(unsafe.Add(a, uint32(i)+328)) = ee + 1
	bx = *(*int32)(unsafe.Add(a, uint32(i)+288))
	if bx == bw {
		goto d
	}
	aA = bx
	goto bh
bo:
	*(*int32)(unsafe.Add(a, uint32(i)+320)) = 1
	goto bp
bi:
	m.StepsLeft = b - 1
	Fn2234(m, aA, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	by = 1
	eg = m.G1
	if eg == by {
		bC = i
		bD = aA
		bE = by
		goto k
	}
	goto bj
bk:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+288))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = 7
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+164))
	if bA == 0 {
		goto d
	}
	U = bA
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 7
	ei = *(*int32)(unsafe.Add(a, uint32(U)+40))
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = ei + 1
	bB = *(*int32)(unsafe.Add(a, uint32(U)+164))
	if bB != 0 {
		U = bB
		goto bq
	}
	goto d
ag:
	V = A
	bH = f
	goto ah
ai:
	bI = et
	goto aj
ak:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(j == 8) != 0 {
		goto br
	}
bs:
	e1 = m.G1
	if e1 == 0 {
		goto e
	}
	goto al
br:
	bJ = 0
	ex = m.G1
	if ex == 2 {
		goto bt
	}
	H = V
	aH = v
bu:
	eD = m.G1
	if eD == 2 {
		goto bv
	}
	bL = bJ
bw:
	eK = m.G1
	eL = m.G1
	if eL != 0 {
		goto bx
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	bM = base.B2i32(eM&144 == 0)
by:
	if bM != 0 {
		goto bz
	}
	bN = 1
bA:
	aB = 0
	eN = m.G1
	if base.B2i32(eN == aB)|base.B2i32(bL == aB) != 0 {
		goto bB
	}
	bO = aB
bC:
	if bO != 0 {
		goto bD
	}
bE:
	eP = m.G1
	if eP == 0 {
		goto bF
	}
l:
	e0 = m.G1
	if e0 == 1 {
		p = f
		q = z
		r = V
		s = g
		w = v
		t = o
		u = 8
		goto a
	}
	goto bs
bt:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 12
	eB = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(bK)))
	fh = *(*int64)(unsafe.Add(a, uint32(bK)+4))
	H = eC
	aH = fh
	goto bu
bG:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = H
	*(*int64)(unsafe.Add(a, uint32(bP)+4)) = aH
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 12
	goto l
bv:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bL = eJ
	goto bw
bx:
	bM = bJ
	goto by
bz:
	bN = eK
	goto bA
bB:
	bO = bN
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn2239(m, H)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bG
	}
	goto bE
bF:
	eQ = 4
	*(*uint16)(unsafe.Add(a, uint32(H)+16)) = uint16(eQ)
	*(*int64)(unsafe.Add(a, uint32(H))) = aH
	goto l
am:
	e3 = 4
	*(*uint16)(unsafe.Add(a, uint32(V)+16)) = uint16(e3)
	*(*int64)(unsafe.Add(a, uint32(V))) = v
	goto e
an:
	m.G0 = c - -64
	goto ao
}
func Fn3606(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cS, cT, cU, cV, cW, h, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, J, aF, bh, E, o, bi, p, bj, K, bk, c7, c8, c9, da, db int32
	var dc, dd, q, de, df, bl, bm, dg, V, k, L, W, dh, bn, di, dj int32
	var u, dk, aG, dl, dm, X, dn, bo, do, dp, dq, Y, dr, bp, ds, dt int32
	var r, du, bq, g, Z, dv, N, dw, br, bs, dx, O, dy, dz, dA, dB int32
	var dC, P, dD, dE, dF, dG, dH, c, bt, bu, aH, aa, dI, dJ, dK, dL int32
	var dM, dN, dO, aI, dP, bv, s, ab, dQ, dR, F, ac, dS, aJ, dT, bw int32
	var bx, by, ad, ae, dU, bz, bA, dV, dW, aK, dX, bB, dY, dZ, d0, d1 int32
	var bC, d2, bD, bE, af, ag, aL, aM, d3, d4, d5, ah, bF, bG, aN, d6 int32
	var bH, d7, d8, d9, aO, ea, eb, bI, bJ, ec, bK, bL, bM, bN, bO, ed int32
	var ee, ef, eg, eh, ei, Q, ej, ek, el, G, em, aP, en, ai, aQ, eo int32
	var bP, aj, ep, eq, er, bQ, aR, ak, es, R, et, eu, ev, ew, ex, S int32
	var ey, ez, eA, eB, eC, d, bR, bS, aS, al, eD, eE, eF, eG, eH, eI int32
	var eJ, aT, eK, bT, t, am, eL, eM, H, an, eN, aU, eO, bU, bV, bW int32
	var ao, ap, eP, bX, bY, eQ, eR, aV, eS, bZ, eT, eU, eV, eW, b0, eX int32
	var b1, b2, aq, ar, aW, aX, eY, eZ, e0, as, b3, b4, aY, e1, b5, e2 int32
	var e3, e4, aZ, e5, e6, b6, b7, e7, b8, b9, ca, cb, cc, e8, e9, fa int32
	var fb, fc, fd, T, fe, ff, fg, I, fh, a0, fi, fj, fk, at, au, fl int32
	var a1, fm, a2, fn, a3, fo, fp, fq, fr, fs, cd, ft, fu, f, av, fv int32
	var fw, fx, fy, fz, fA, fB, ce, fC, fD, aw, cf, fE, fF, cg, ax, fG int32
	var ch, fH, a4, a5, a6, fI, ci, fJ, fK, cj, fL, fM, fN, fO, fP, fQ int32
	var fR, fS, ck, fT, fU, fV, a7, fW, cl, cm, fX, ay, fY, cn, fZ, co int32
	var cp, e, a8, cq, cr, cs, a9, ct, cu, cv, l, ba, cw, cx, cy, bb int32
	var cz, U, cA, az, cB, bc, cC, cD, bd, aA, cE, cF, cG, cH, cI, cJ int32
	var f0, cK, n, f1, aB, aC, cL, cM, be, aD, cN, cO, cP, bf, bg, f2 int32
	var f3, cQ, cR, f4, v, w, x, y, z, A, B, f5, f6, f7, f8, f9 int32
	var ga, i, gb, gc, gd int32
	var ge, aE, gf, C, D int64
	j = 0
	cS = m.G1
	if cS == 2 {
		goto n
	}
	J = l0
	aF = j
	bh = j
	E = j
	o = j
	bi = j
	p = j
	bj = j
	K = j
	bk = j
	aE = 0
o:
	c7 = m.G1
	if c7 == 2 {
		goto p
	}
	q = j
q:
	de = m.G1
	if de == 0 {
		goto r
	}
	V = bh
	k = bi
	L = bj
	W = bk
s:
	dh = m.G1
	bn = 0
	if base.B2i32(dh == bn)|base.B2i32(q == bn) != 0 {
		goto t
	}
	u = aF
u:
	dk = m.G1
	if dk != 0 {
		goto v
	}
	aG = u - 100
w:
	dl = m.G1
	if dl == 0 {
		goto x
	}
	X = aG
y:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(q == 1) != 0 {
		goto z
	}
	C = aE
A:
	dp = m.G1
	if dp == 0 {
		goto B
	}
	Y = X
C:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(q == 2) != 0 {
		goto D
	}
	r = K
E:
	du = m.G1
	if du == 0 {
		goto F
	}
	g = u
	Z = Y
G:
	dv = m.G1
	if dv|Z == 0 {
		goto H
	}
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(q == 3) != 0 {
		goto I
	}
	aP = Z
J:
	en = m.G1
	if en == 0 {
		ay = aP
		goto K
	}
	ai = aP
	aQ = E
g:
	eo = m.G1
	if eo == 0 {
		goto L
	}
	aj = aQ
M:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(q == 4) != 0 {
		goto N
	}
O:
	er = m.G1
	if er != 0 {
		goto P
	}
	bQ = 19321496
Q:
	aR = ai
	ak = bQ
R:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(q == 5) != 0 {
		goto S
	}
	a0 = aR
T:
	fi = m.G1
	if fi == 0 {
		goto U
	}
	at = ak
	au = p
V:
	fl = m.G1
	if fl|au == 0 {
		goto W
	}
	a2 = o
X:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(q == 6) != 0 {
		goto Y
	}
	cl = a2
Z:
	cm = cl
aa:
	fX = m.G1
	if fX == 0 {
		goto ab
	}
ac:
	ay = a0
K:
	fY = m.G1
	if fY == 0 {
		goto ad
	}
	cO = g
	cP = W
ae:
	bf = cO
	bg = cP
h:
	f2 = m.G1
	if f2 == 0 {
		goto af
	}
	cQ = bf
ag:
	cR = cQ
ah:
	f4 = m.G1
	if f4 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 48
	cW = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	cY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	ge = *(*int64)(unsafe.Add(a, uint32(h)+40))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = cX
	aF = c6
	bh = c5
	E = cY
	o = cZ
	bi = c0
	p = c1
	bj = c2
	K = c4
	bk = c3
	aE = ge
	goto o
b:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = B
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = A
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = D
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 48
	m.StepsLeft = b
	return 0
p:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	q = dd
	goto q
r:
	df = m.G0
	bl = df - 16
	m.G0 = bl
	bm = *(*int32)(unsafe.Add(a, uint32(J)+56))
	dg = *(*int32)(unsafe.Add(a, uint32(bm)))
	V = dg
	k = bm
	L = bl
	W = 3
	goto s
t:
	m.StepsLeft = b - 1
	di = Fn2222(m, V)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		v = aF
		w = V
		x = E
		y = o
		z = p
		A = K
		D = aE
		B = 0
		goto b
	}
	u = di
	goto u
v:
	aG = V
	goto w
x:
	switch aG {
	case 0:
	case 1:
		bf = u
		bg = W
		goto h
	default:
		cR = u
		goto ah
	}
	dm = *(*int32)(unsafe.Add(a, uint32(k)))
	X = dm
	goto y
z:
	m.StepsLeft = b - 1
	gf = Fn2223(m, X, 0)
	a = m.M
	b = m.StepsLeft
	bo = 1
	do = m.G1
	if do == bo {
		v = u
		w = X
		x = E
		y = o
		z = p
		A = K
		D = aE
		B = bo
		goto b
	}
	C = gf
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = C
	dq = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = dq
	goto C
D:
	bp = 1
	m.StepsLeft = b - 1
	ds = Fn2353(m, Y, bp)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == bp {
		v = u
		w = Y
		x = E
		y = o
		z = p
		A = K
		D = C
		B = 2
		goto b
	}
	r = ds
	goto E
F:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	g = bq
	Z = base.B2i32(bq == 0)
	goto G
H:
	N = *(*int32)(unsafe.Add(a, uint32(g)+120))
	dw = base.B2i32(N == 0)
	if N == 0 {
		ai = dw
		aQ = N
		goto g
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(g)+144)))
	bs = base.B2i32(uint32(br) < 2)
	if uint32(br) < 2 {
		ai = bs
		aQ = N
		goto g
	}
	aR = bs
	ak = N + 40
	goto R
I:
	O = 0
	dy = m.G1
	if dy == 2 {
		goto aj
	}
	c = 19321496
	bt = O
	bu = O
	aH = O
	aa = O
ak:
	dI = m.G1
	if dI == 2 {
		goto al
	}
	aI = O
am:
	dP = m.G1
	if dP == 0 {
		goto an
	}
	s = bt
	ab = bu
ao:
	dQ = m.G1
	if dQ == 0 {
		goto ap
	}
	F = ab
	ac = aH
aq:
	dS = m.G1
	if dS == 0 {
		goto ar
	}
	ad = ac
	ae = aa
as:
	dU = m.G1
	bz = 0
	if base.B2i32(dU == bz)|base.B2i32(aI == bz) != 0 {
		goto at
	}
	aK = s
au:
	dX = m.G1
	if dX == 0 {
		goto av
	}
	bD = aK
	bE = F
aw:
	af = bD
	ag = bE
	aL = ad
	aM = ae
i:
	d3 = m.G1
	if d3 == 0 {
		goto ax
	}
	ah = af
	bF = ag
	bG = aL
	aN = aM
ay:
	d6 = m.G1
	if d6 == 0 {
		goto az
	}
aA:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aI == 1) != 0 {
		goto aB
	}
	bI = aN
aC:
	bJ = bI
aD:
	ec = m.G1
	if ec == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	em = m.G1
	if em == 1 {
		v = g
		w = Z
		x = E
		y = o
		z = p
		A = r
		D = C
		B = 3
		goto b
	}
	aP = G
	goto J
aj:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 20
	dC = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(P)))
	dE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c = dD
	bt = dH
	bu = dE
	aH = dF
	aa = dG
	goto ak
j:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bO
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bN
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 20
	G = 0
	goto c
al:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aI = dO
	goto am
an:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	s = bv
	ab = base.B2i32(bv&18 == 0)
	goto ao
ap:
	if ab != 0 {
		ah = s
		bF = ab
		bG = aH
		aN = aa
		goto ay
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = dR
	ac = base.B2i32(s&1024 == 0)
	goto aq
ar:
	if ac != 0 {
		af = s
		ag = F
		aL = ac
		aM = aa
		goto i
	}
	aJ = 0
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = dT + F
	if bw <= aJ {
		goto aF
	}
	by = bw
aG:
	ad = by
	ae = aJ
	goto as
aF:
	bx = 1
	if s&16 == 0 {
		af = s
		ag = F
		aL = bx
		aM = aJ
		goto i
	}
	by = bx
	goto aG
at:
	bA = 1
	m.StepsLeft = b - 1
	dV = Fn2235(m, c, ad, bA)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == bA {
		bK = s
		bL = F
		bM = ad
		bN = ae
		bO = 0
		goto j
	}
	aK = dV
	goto au
av:
	if aK != 0 {
		bJ = ae
		goto aD
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB != 0 {
		goto aH
	}
aI:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = d0 + d1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bC
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	bD = d2 & -1537
	bE = bC
	goto aw
aH:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, dY+dZ, int32(0), bB)
	goto aI
ax:
	d4 = af | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(d4)
	if ag != 0 {
		d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		G = d5
		goto c
	}
	G = 0
	goto c
az:
	bH = 514
	if ah&bH != bH {
		goto aJ
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if d7 == 1 {
		d8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		G = d8
		goto c
	}
aJ:
	if ah&1 == 0 {
		goto aA
	}
	G = 0
	goto c
aB:
	aO = 1
	m.StepsLeft = b - 1
	ea = Fn2183(m, c, aO)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == aO {
		bK = ah
		bL = bF
		bM = bG
		bN = aN
		bO = aO
		goto j
	}
	bI = ea
	goto aC
aE:
	G = bJ
	goto c
L:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(bP)+64)) = 25
	aj = bP
	goto M
N:
	m.StepsLeft = b - 1
	Fn2242(m, aj, 25)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		v = g
		w = ai
		x = aj
		y = o
		z = p
		A = r
		D = C
		B = 4
		goto b
	}
	goto O
P:
	bQ = aj
	goto Q
S:
	R = 0
	et = m.G1
	if et == 2 {
		goto aK
	}
	d = ak
	bR = R
	bS = R
	aS = R
	al = R
aL:
	eD = m.G1
	if eD == 2 {
		goto aM
	}
	aT = R
aN:
	eK = m.G1
	if eK == 0 {
		goto aO
	}
	t = bR
	am = bS
aP:
	eL = m.G1
	if eL == 0 {
		goto aQ
	}
	H = am
	an = aS
aR:
	eN = m.G1
	if eN == 0 {
		goto aS
	}
	ao = an
	ap = al
aT:
	eP = m.G1
	bX = 0
	if base.B2i32(eP == bX)|base.B2i32(aT == bX) != 0 {
		goto aU
	}
	aV = t
aV:
	eS = m.G1
	if eS == 0 {
		goto aW
	}
	b1 = aV
	b2 = H
aX:
	aq = b1
	ar = b2
	aW = ao
	aX = ap
k:
	eY = m.G1
	if eY == 0 {
		goto aY
	}
	as = aq
	b3 = ar
	b4 = aW
	aY = aX
aZ:
	e1 = m.G1
	if e1 == 0 {
		goto a0
	}
a1:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(aT == 1) != 0 {
		goto a2
	}
	b6 = aY
a3:
	b7 = b6
a4:
	e7 = m.G1
	if e7 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fh = m.G1
	if fh == 1 {
		v = g
		w = aR
		x = ak
		y = o
		z = p
		A = r
		D = C
		B = 5
		goto b
	}
	a0 = I
	goto T
aK:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 20
	ex = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(S)))
	ez = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(S)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	d = ey
	bR = eC
	bS = ez
	aS = eA
	al = eB
	goto aL
l:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = cc
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(T))) = d
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = cb
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	I = 0
	goto d
aM:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	aT = eJ
	goto aN
aO:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	t = bT
	am = base.B2i32(bT&18 == 0)
	goto aP
aQ:
	if am != 0 {
		as = t
		b3 = am
		b4 = aS
		aY = al
		goto aZ
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = eM
	an = base.B2i32(t&1024 == 0)
	goto aR
aS:
	if an != 0 {
		aq = t
		ar = H
		aW = an
		aX = al
		goto k
	}
	aU = 0
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	bU = eO + H
	if bU <= aU {
		goto a6
	}
	bW = bU
a7:
	ao = bW
	ap = aU
	goto aT
a6:
	bV = 1
	if t&16 == 0 {
		aq = t
		ar = H
		aW = bV
		aX = aU
		goto k
	}
	bW = bV
	goto a7
aU:
	bY = 1
	m.StepsLeft = b - 1
	eQ = Fn2235(m, d, ao, bY)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == bY {
		b8 = t
		b9 = H
		ca = ao
		cb = ap
		cc = 0
		goto l
	}
	aV = eQ
	goto aV
aW:
	if aV != 0 {
		b7 = ap
		goto a4
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bZ != 0 {
		goto a8
	}
a9:
	eV = *(*int32)(unsafe.Add(a, uint32(d)))
	eW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b0 = eV + eW
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b0
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	b1 = eX & -1537
	b2 = b0
	goto aX
a8:
	eT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryFill(m, eT+eU, int32(0), bZ)
	goto a9
aY:
	eZ = aq | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(eZ)
	if ar != 0 {
		e0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
		I = e0
		goto d
	}
	I = 0
	goto d
a0:
	b5 = 514
	if as&b5 != b5 {
		goto ba
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if e2 == 1 {
		e3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
		I = e3
		goto d
	}
ba:
	if as&1 == 0 {
		goto a1
	}
	I = 0
	goto d
a2:
	aZ = 1
	m.StepsLeft = b - 1
	e5 = Fn2183(m, d, aZ)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == aZ {
		b8 = as
		b9 = b3
		ca = b4
		cb = aY
		cc = aZ
		goto l
	}
	b6 = e5
	goto a3
a5:
	I = b7
	goto d
U:
	fj = *(*int32)(unsafe.Add(a, uint32(g)+36))
	fk = *(*int32)(unsafe.Add(a, uint32(g)))
	at = fk
	au = fj
	goto V
W:
	a1 = 0
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(at)+83)))
	if fm == a1 {
		cm = a1
		goto aa
	}
	a2 = a1
	goto X
Y:
	a3 = 0
	fo = m.G1
	if fo == 2 {
		goto bb
	}
	f = at
	av = au
bc:
	fv = m.G1
	if fv == 2 {
		goto bd
	}
	ce = a3
be:
	fC = m.G1
	if fC == 0 {
		goto bf
	}
	aw = a3
	cf = a3
bg:
	fE = m.G1
	if fE == 0 {
		goto bh
	}
	a6 = av
bi:
	fI = m.G1
	ci = 0
	if base.B2i32(fI == ci)|base.B2i32(ce == ci) != 0 {
		goto bj
	}
bk:
	fK = m.G1
	if fK == 0 {
		goto bl
	}
	cj = a6
bm:
	fL = m.G1
	if fL == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fW = m.G1
	if fW == 1 {
		v = g
		w = a0
		x = at
		y = a2
		z = au
		A = r
		D = C
		B = 6
		goto b
	}
	cl = a7
	goto Z
bb:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 8
	fs = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(cd)))
	fu = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	f = ft
	av = fu
	goto bc
bo:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = 0
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = f
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = a6
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 8
	a7 = 0
	goto e
bd:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	ce = fB
	goto be
bf:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	aw = fD
	cf = base.B2i32(av == 3082)
	goto bg
bh:
	if cf|aw&255 == 0 {
		cj = av
		goto bm
	}
	fF = base.B2i32(aw&255 == 0)
	if aw&255 == 0 {
		a5 = fF
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if cg != 0 {
		a5 = cg
		goto m
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = ax
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(ax)
	fG = *(*int32)(unsafe.Add(a, uint32(f)+328))
	ch = fG - 1
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = ch
	if ch == ax {
		goto bp
	}
	a4 = ax
bq:
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(a4)
	a5 = a4
m:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 7
	a6 = a5
	goto bi
bp:
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	a4 = fH
	goto bq
bj:
	m.StepsLeft = b - 1
	Fn2242(m, f, 7)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto bo
	}
	goto bk
bl:
	a7 = 7
	goto e
bn:
	fM = *(*int32)(unsafe.Add(a, uint32(f)+72))
	a7 = cj & fM
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = cm
	goto ac
ad:
	cn = 78
	fZ = base.B2i32(r <= 0)
	if r <= 0 {
		bf = fZ
		bg = cn
		goto h
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if 2 <= cp {
		goto br
	}
	aD = ay
	cN = co
bs:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(k+cN<<2)+24)) = ay + r - aD
	cO = aD
	cP = cn
	goto ae
br:
	e = ay
	a8 = k + 24
	cq = 0
	cr = co
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	a9 = cs & 255
	if 0 <= cs {
		goto bu
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	cu = ct & 255
	if 0 <= ct {
		goto bv
	}
	cv = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= cv {
		goto bw
	}
	l = L + 8
	ba = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= ba {
		goto bx
	}
	cw = 255
	cx = ba & cw
	cy = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	bb = cy & cw
	if 0 <= cy {
		goto by
	}
	cz = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	U = (cz&127 | cx<<14) & 2080895
	if 0 <= cz {
		goto bz
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	az = (bb<<14 | cA&127) & 2080895
	if 0 <= cA {
		goto bA
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	bc = cB | U<<14
	cC = base.I32_extend8_s(cB)
	if 0 <= cC {
		goto bB
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	bd = cD&255 | az<<14
	aA = az | U<<7
	if 0 <= cD {
		goto bC
	}
	cE = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	cF = cE&255 | bc<<14
	if 0 <= cE {
		goto bD
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	cI = cH&255 | bd<<14
	cJ = cF & 2080895
	if 0 <= cH {
		goto bE
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	cK = 15
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(cI<<8&532709120|(f0|cJ<<(uint(cK)%32))) | base.I64_extend_i32_u(int32(uint32(cC)>>3)&cK|aA<<4)<<32
	n = 9
a:
	f1 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aB = n
	aC = f1 & 2147483647
f:
	cL = aC + cq
	*(*int32)(unsafe.Add(a, uint32(a8))) = cL
	cM = aB + e
	be = cr + 1
	if be < cp-1 {
		e = cM
		a8 = a8 + 4
		cq = cL
		cr = be
		goto bt
	}
	aD = cM
	cN = be
	goto bs
bu:
	aB = 1
	aC = a9
	goto f
bv:
	aB = 2
	aC = cu | a9<<7&16256
	goto f
bw:
	aB = 3
	aC = cv | (a9<<14&2080768 | cu<<7&16256)
	goto f
bx:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(ba) & 255
	n = 1
	goto a
by:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(cx<<7&16256 | bb)
	n = 2
	goto a
bz:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(U | bb<<7&16256)
	n = 3
	goto a
bA:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(az | U<<7)
	n = 4
	goto a
bB:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bc|az<<7) | base.I64_extend_i32_u(int32(uint32(U)>>18))<<32
	n = 5
	goto a
bC:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bd|bc<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aA)>>18))<<32
	n = 6
	goto a
bD:
	cG = 7
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(cF&-266354561|bd<<(uint(cG)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aA)>>11))<<32
	n = cG
	goto a
bE:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(cI&-266354561|cJ<<7) | base.I64_extend_i32_u(int32(uint32(aA)>>4))<<32
	n = 8
	goto a
af:
	f3 = *(*int32)(unsafe.Add(a, uint32(J)+60))
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = bg | f3
	cQ = 0
	goto ag
ai:
	m.G0 = L + 16
	m.StepsLeft = b
	return cR
}
func Fn3622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, a9, ba, bb, bc, bd, f, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var i, v, w, ad, ae, af, ag, ah, ai, bn, bo, bp, bq, br, bs, bt int32
	var J, bu, aj, x, ak, al, K, am, c, L, y, bv, an, ao, ap, aq int32
	var ar, as, p, at, au, d, l, bw, n, r, bx, z, N, g, A, B int32
	var by, av, aw, C, bz, O, P, ax, Q, R, ay, bA, az, aA, D, E int32
	var s, S, F, aB, aC, e, aD, T, aE, G, aF, aG, U, aH, aI, aJ int32
	var t, V, bB, aK, aL, H, u, q, bC, aM, bD, bE, bF, W, bG, aN int32
	var aO, X, I, bH, aP, bI, Y, bJ, bK, bL, Z, aQ, aR, aS, bM, aT int32
	var aU, j, k, bN, aV, aW, aX, bO, bP, bQ, bR, bS, bT, h, bU, bV int32
	var bW int32
	var aY, aZ, a0, a1, bX, bY, bZ, b0, aa, b1, b2, b3, b4, ab, a2, a3 int64
	var a4, a5, b5, a6, b6, a7, ac, a8, b7 int64
	_, _, _ = bx, by, bz
	o = 0
	a9 = m.G1
	if a9 == 2 {
		goto f
	}
	i = l0
	v = l1
	w = l2
	ad = l3
	ae = o
	af = o
	ag = o
	ah = o
	ai = o
g:
	bn = m.G1
	if bn == 2 {
		goto h
	}
	J = o
i:
	bu = m.G1
	if bu == 0 {
		goto j
	}
	K = w
	am = ae
	c = ag
	L = ah
	y = ai
k:
	bv = m.G1
	if bv == 0 {
		goto l
	}
	ap = K
	aq = L
	ar = y
m:
	as = ap
	p = ad
	at = am
	au = af
	d = aq
	l = ar
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto o
	}
	H = as
	u = at
	q = au
p:
	bC = m.G1
	aM = 0
	if base.B2i32(bC == aM)|base.B2i32(J == aM) != 0 {
		goto q
	}
r:
	bE = m.G1
	if bE == 0 {
		goto s
	}
	W = H
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	X = W
	I = u
v:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(J == 1) != 0 {
		goto w
	}
x:
	Y = I
b:
	bJ = m.G1
	if bJ == 0 {
		goto y
	}
	aT = d
	aU = l
z:
	j = aT
	k = aU
a:
	bN = m.G1
	if bN == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 36
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = be
	v = bm
	w = bf
	ad = bg
	ae = bh
	af = bi
	ag = bj
	ah = bk
	ai = bl
	goto g
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aX
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 36
	m.StepsLeft = b
	return 0
h:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	J = bt
	goto i
j:
	aj = m.G0
	x = aj - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = w
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ak
	al = 0
	K = base.B2i32(w <= al)
	am = aj
	c = x
	L = ak
	y = al
	goto k
l:
	if K != 0 {
		j = L
		k = y
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if ao != 0 {
		j = an
		k = y
		goto a
	}
	ap = ao
	aq = an
	ar = 0
	goto m
o:
	n = 0
	r = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bx = base.B2i32(r <= n)
	if r <= n {
		Q = n
		R = n
		goto d
	}
	z = d + 36
	N = n
	g = n
	A = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(z-4)))
	if B != 0 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(z)))
	bz = base.B2i32(g < C)
	if g < C {
		goto D
	}
	O = g
E:
	if g < C {
		goto F
	}
	P = N
G:
	ax = A + 1
	if r != ax {
		z = z + 12
		N = P
		g = O
		A = ax
		goto B
	}
	Q = P
	R = O
d:
	if R < p {
		goto H
	}
	aL = Q
I:
	H = c + 8
	u = c + 12
	q = aL
	goto p
C:
	by = base.B2i32(g < B)
	if g < B {
		goto J
	}
	av = g
K:
	if g < B {
		goto L
	}
	aw = N
M:
	Q = aw
	R = av
	goto d
J:
	av = p
	goto K
L:
	aw = A
	goto M
D:
	O = C
	goto E
F:
	P = A
	goto G
H:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = *(*int32)(unsafe.Add(a, uint32(ay)+40))
	if bA == 0 {
		j = d
		k = l
		goto a
	}
	if r <= n {
		j = d
		k = l
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+156))
	if az <= 0 {
		j = d
		k = l
		goto a
	}
	aA = 0
	D = -1
	E = aA
	s = aA
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = d + 32 + E*12
	F = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if F <= 0 {
		t = D
		V = s
		goto e
	}
	aB = F & 3
	aC = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(F) < 4 {
		goto O
	}
	aZ = 0
	e = aC
	aD = 0
	a0 = aZ
	a1 = aZ
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int64)(unsafe.Add(a, uint32(e+208)))
	bY = *(*int64)(unsafe.Add(a, uint32(e+152)))
	bZ = *(*int64)(unsafe.Add(a, uint32(e+96)))
	b0 = *(*int64)(unsafe.Add(a, uint32(e+40)))
	aa = bX + (bY + (bZ + (b0 + a1)))
	b1 = *(*int64)(unsafe.Add(a, uint32(e+216)))
	b2 = *(*int64)(unsafe.Add(a, uint32(e+160)))
	b3 = *(*int64)(unsafe.Add(a, uint32(e+104)))
	b4 = *(*int64)(unsafe.Add(a, uint32(e+48)))
	ab = b1 + (b2 + (b3 + (b4 + a0)))
	T = aD + 4
	if T != F&2147483644 {
		e = e + 224
		aD = T
		a0 = ab
		a1 = aa
		goto P
	}
	if aB == 0 {
		ac = ab
		a8 = aa
		goto Q
	}
	aE = T
	a2 = ab
	a3 = aa
R:
	G = aC + aE*56 + 40
	aF = aB
	a4 = a2
	a5 = a3
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(G)))
	a6 = b5 + a5
	b6 = *(*int64)(unsafe.Add(a, uint32(G+8)))
	a7 = b6 + a4
	aG = aF - 1
	if aG != 0 {
		G = G + 56
		aF = aG
		a4 = a7
		a5 = a6
		goto S
	}
	ac = a7
	a8 = a6
Q:
	if ac <= 0 {
		t = D
		V = s
		goto e
	}
	b7 = base.I64_div_s(a8*100, ac)
	U = base.I32_wrap_i64(b7)
	aH = base.B2i32(az <= U) & base.B2i32(s < U)
	if aH != 0 {
		goto T
	}
	aI = D
U:
	if aH != 0 {
		goto V
	}
	aJ = s
W:
	t = aI
	V = aJ
e:
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if bB == 0 {
		goto X
	}
Y:
	if t < 0 {
		j = d
		k = l
		goto a
	}
	aL = t
	goto I
O:
	aY = 0
	aE = 0
	a2 = aY
	a3 = aY
	goto R
T:
	aI = E
	goto U
V:
	aJ = U
	goto W
X:
	aK = E + 1
	if r != aK {
		D = t
		E = aK
		s = V
		goto N
	}
	goto Y
q:
	m.StepsLeft = b - 1
	Fn3624(m, i, H, q, u)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		aV = H
		aW = u
		aX = 0
		goto c
	}
	goto r
s:
	bF = *(*int32)(unsafe.Add(a, uint32(i)+44))
	W = bF
	goto t
u:
	if W != 0 {
		Y = u
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+q*12)+32))
	if aO != 0 {
		Y = aO
		goto b
	}
	X = aN
	I = q + 1
	goto v
w:
	m.StepsLeft = b - 1
	Fn3744(m, i, I, X)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bI = m.G1
	if bI == aP {
		aV = X
		aW = I
		aX = aP
		goto c
	}
	goto x
y:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bK <= 0 {
		goto Z
	}
	Z = 1
	if p == Z {
		goto aa
	}
	aQ = p
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+44))
	bM = base.B2i32(aS == 0)
	if aS == 0 {
		as = bM
		p = aQ
		at = Y
		au = q
		d = aR
		l = Z
		goto n
	}
	aT = aR
	aU = Z
	goto z
Z:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = bL
	k = 1
	goto a
aa:
	aQ = 2
	goto ab
A:
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	m.G0 = c + 16
	m.StepsLeft = b
	return k
}
func Fn3661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bE, bF, bG, bH, bI, h, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var g, e, B, o, aO, aP, C, D, E, bS, bT, bU, bV, bW, bX, bY int32
	var k, bZ, b0, aQ, b1, as, c, b2, b3, K, b4, aR, b5, aS, b6, b7 int32
	var R, b8, aT, aU, b9, at, F, ca, aV, cb, cc, aW, S, p, cd, ce int32
	var au, aX, cf, cg, aY, L, ch, av, ci, cj, ck, cl, cm, T, cn, co int32
	var cp, f, aZ, a0, cq, cr, cs, ct, cu, cv, cw, U, cx, a1, N, V int32
	var cy, a2, cz, a3, cA, cB, aw, cC, ax, cD, cE, a4, cF, a5, l, cG int32
	var cH, cI, a6, cJ, cK, cL, cM, cN, a7, a8, cO, cP, cQ, ay, az, cR int32
	var cS, cT, cU, cV, cW, W, cX, cY, cZ, aA, c0, aB, c1, X, Y, c2 int32
	var c3, a9, aC, Z, c4, ba, bb, bc, bd, c5, be, d, bf, c6, c7, aa int32
	var c8, ab, c9, bg, ac, da, aD, G, bh, bi, bj, bk, aE, bl, bm, bn int32
	var aF, bo, bp, db, O, bq, br, j, ad, dc, bs, bt, bu, ae, aG, H int32
	var I, dd, de, bv, df, dg, J, P, dh, bw, di, dj, dk, af, dl, bx int32
	var ag, dm, dn, do, Q, dp, dq, by, ah, ai, dr, ds, bz, aH, aI, dt int32
	var aJ, aj, ak, al, am, du, dv, dw, an, dx, dy, ao, dz, dA, dB, aK int32
	var dC, dD, dE, dF, dG, bA, bB, bC, dH, dI, aL, dJ, dK, dL, q, r int32
	var s, t, u, v, w, x, dM, dN, dO, dP, dQ, dR, i, dS, dT, dU int32
	var dV, y, dW, bD, dX, ap, aq, n, aM, aN, ar, z int64
	_, _ = dD, dF
	A = 0
	bE = m.G1
	if bE == 2 {
		goto j
	}
	g = l0
	e = l1
	B = l2
	o = l3
	aO = A
	aP = A
	C = A
	y = 0
	D = A
	E = A
k:
	bS = m.G1
	if bS == 2 {
		goto l
	}
	k = A
m:
	bZ = m.G1
	if bZ == 0 {
		goto n
	}
	as = aO
	c = aP
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	K = as
q:
	b4 = m.G1
	if K != 0 {
		goto r
	}
	aR = 1
s:
	if aR != 0 {
		goto t
	}
	aU = K
u:
	b9 = m.G1
	if b9 == 0 {
		goto v
	}
	F = aU
w:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	S = B
	p = o
A:
	cd = m.G1
	if cd == 0 {
		goto B
	}
	L = S
C:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	aB = p
E:
	c1 = m.G1
	if c1 == 0 {
		aC = L
		Z = aB
		goto F
	}
	X = L
	Y = aB
d:
	c2 = m.G1
	if c2 == 0 {
		goto G
	}
	a9 = Y
H:
	aC = X
	Z = a9
F:
	c4 = m.G1
	if Z != 0 {
		goto I
	}
	ba = 1
J:
	if ba == 0 {
		be = aC
		d = Z
		bf = F
		goto K
	}
	bb = aC
	bc = Z
	bd = F
L:
	c5 = m.G1
	if c5 == 0 {
		goto M
	}
	be = bb
	d = bc
	bf = bd
K:
	c6 = m.G1
	if c6 == 0 {
		goto N
	}
	j = be
	ad = bf
O:
	dc = m.G1
	if dc == 0 {
		goto P
	}
	ae = ad
	aG = C
	H = D
	I = E
Q:
	dd = m.G1
	if dd == 0 {
		goto R
	}
	J = ae
	P = aG
	n = y
S:
	dh = m.G1
	if P != 0 {
		goto T
	}
	bw = 1
U:
	if bw != 0 {
		goto V
	}
	ag = P
W:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(k == 4) != 0 {
		goto X
	}
	Q = J
Y:
	dp = m.G1
	if dp == 0 {
		goto Z
	}
	by = ag
aa:
	ah = Q
	ai = by
	aM = n
ab:
	dr = m.G1
	if dr == 0 {
		goto ac
	}
	aH = ah
	aI = ai
	aN = aM
h:
	dt = m.G1
	if dt == 0 {
		goto ad
	}
ae:
	aJ = g
	aj = aH
	ak = aI
	ar = aN
	al = H
	am = I
i:
	du = m.G1
	if du == 0 {
		goto af
	}
	an = aJ
ag:
	dx = m.G1
	if dx == 0 {
		goto ah
	}
	ao = an
ai:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(k == 5) != 0 {
		goto aj
	}
	aK = ao
ak:
	dC = m.G1
	if dC == 0 {
		goto al
	}
	bB = aK
am:
	bC = bB
an:
	dH = m.G1
	if dH == 0 {
		goto ao
	}
	aL = bC
ap:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(k == 6) != 0 {
		goto aq
	}
e:
	dL = m.G1
	if dL == 0 {
		goto ar
	}
as:
	m.StepsLeft = b
	return
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 44
	bI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dV = *(*int64)(unsafe.Add(a, uint32(h)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+40))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = bJ
	e = bR
	B = bK
	o = bL
	aO = bM
	aP = bN
	C = bO
	y = dV
	D = bP
	E = bQ
	goto k
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = x
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = w
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 44
	m.StepsLeft = b
	return
l:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	k = bY
	goto m
n:
	b0 = m.G0
	aQ = b0 - 112
	m.G0 = aQ
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	as = b1
	c = aQ
	goto o
p:
	if as != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	b3 = *(*int32)(unsafe.Add(a, _consts[43]))
	K = b3
	goto q
r:
	aR = b4
	goto s
t:
	b5 = m.G1
	aS = 0
	if base.B2i32(b5 == aS)|base.B2i32(k == aS) != 0 {
		goto at
	}
	R = K
au:
	b8 = m.G1
	if R != 0 {
		goto av
	}
	aT = 1
aw:
	if aT == 0 {
		bb = B
		bc = o
		bd = R
		goto L
	}
	aU = R
	goto u
at:
	m.StepsLeft = b - 1
	b6 = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		q = g
		r = B
		s = o
		t = K
		u = C
		z = y
		v = D
		w = E
		x = 0
		goto a
	}
	R = b6
	goto au
av:
	aT = b8
	goto aw
v:
	at = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	F = c + 8
	goto w
x:
	m.StepsLeft = b - 1
	Fn2179(m, F, B, o)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cb = m.G1
	if cb == aV {
		q = g
		r = B
		s = o
		t = F
		u = C
		z = y
		v = D
		w = E
		x = aV
		goto a
	}
	goto y
z:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = base.B2i32(aW == 0)
	p = aW
	goto A
B:
	if S != 0 {
		X = S
		Y = p
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(p+ce))) = uint8(au)
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cf = base.B2i32(aX == au)
	if aX == au {
		X = cf
		Y = p
		goto d
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	aY = cg & 4
	if aY != 0 {
		X = aY
		Y = p
		goto d
	}
	L = c + 8
	goto C
D:
	av = 0
	ci = m.G1
	if ci == 2 {
		goto ax
	}
	f = L
	aZ = av
	a0 = av
	bD = 0
ay:
	cq = m.G1
	if cq == 2 {
		goto az
	}
	U = av
aA:
	cx = m.G1
	if cx == 0 {
		goto aB
	}
	N = aZ
	V = a0
	ap = bD
aC:
	cy = m.G1
	if V != 0 {
		goto aD
	}
	a2 = 1
aE:
	if a2 != 0 {
		goto aF
	}
	ax = N
aG:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(U == 1) != 0 {
		goto aH
	}
	a5 = ax
aI:
	l = a5
aJ:
	cG = m.G1
	cH = m.G1
	if cH != 0 {
		goto aK
	}
	if l != 0 {
		goto aL
	}
	cM = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(cM)
	cN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = base.B2i32(cN == 0)
aM:
	if a7 != 0 {
		goto aN
	}
	a8 = 1
aO:
	if a8 != 0 {
		goto aP
	}
aQ:
	cQ = m.G1
	if cQ == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c0 = m.G1
	if c0 == 1 {
		q = g
		r = L
		s = p
		t = F
		u = C
		z = y
		v = D
		w = E
		x = 2
		goto a
	}
	aB = aA
	goto E
ax:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 20
	cm = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	co = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dW = *(*int64)(unsafe.Add(a, uint32(T)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	f = cn
	aZ = cp
	a0 = co
	bD = dW
	goto ay
g:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = az
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(W))) = f
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(W)+12)) = ap
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 20
	aA = 0
	goto f
az:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	U = cw
	goto aA
aB:
	dX = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	N = a1
	V = base.B2i32(a1 == 0)
	ap = dX + 1
	goto aC
aD:
	a2 = cy
	goto aE
aF:
	cz = m.G1
	a3 = 0
	if base.B2i32(cz == a3)|base.B2i32(U == a3) != 0 {
		goto aS
	}
	aw = N
aT:
	cC = m.G1
	if cC == 0 {
		l = aw
		goto aJ
	}
	ax = aw
	goto aG
aS:
	m.StepsLeft = b - 1
	cA = Fn2190(m, N, ap)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ay = N
		az = 0
		goto g
	}
	aw = cA
	goto aT
aH:
	m.StepsLeft = b - 1
	cE = Fn2174(m, ap)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cF = m.G1
	if cF == a4 {
		ay = ax
		az = a4
		goto g
	}
	a5 = cE
	goto aI
aK:
	a7 = V
	goto aM
aL:
	cI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a6 = cI + 1
	if a6 != 0 {
		goto aU
	}
aV:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	cL = cK | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	aA = l
	goto f
aU:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	base.MemoryCopy(m, l, cJ, a6)
	goto aV
aN:
	a8 = cG
	goto aO
aP:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(U == 2) != 0 {
		goto aW
	}
aX:
	goto aQ
aW:
	m.StepsLeft = b - 1
	Fn2186(m, f)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		ay = l
		az = 2
		goto g
	}
	goto aX
aR:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	aA = l
	goto f
G:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = c3
	goto H
I:
	ba = c4
	goto J
M:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	goto e
N:
	if d&3 == 0 {
		G = d
		goto b
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if c7 == 0 {
		goto aY
	}
	aa = d + 1
	if aa&3 == 0 {
		G = aa
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if c8 == 0 {
		O = aa
		goto c
	}
	ab = d + 2
	if ab&3 == 0 {
		G = ab
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if c9 == 0 {
		O = ab
		goto c
	}
	bg = 3
	ac = d + bg
	if ac&bg == 0 {
		G = ac
		goto b
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if da == 0 {
		O = ac
		goto c
	}
	aD = d + 4
	if aD&3 != 0 {
		O = aD
		goto c
	}
	G = aD
b:
	bh = G - 5
	bi = G - 4
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 4
	bk = bh + bj
	aE = bi + bj
	bl = *(*int32)(unsafe.Add(a, uint32(aE)))
	bm = -2139062144
	if (16843008-bl|bl)&bm == bm {
		bh = bk
		bi = aE
		goto aZ
	}
	bn = bk
	aF = aE
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = 1
	bp = bn + bo
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if db != 0 {
		bn = bp
		aF = aF + bo
		goto a0
	}
	O = bp
c:
	bq = O - d
a1:
	br = bq + 1
	j = br
	ad = base.B2i32(br == 0)
	goto O
aY:
	bq = 0
	goto a1
P:
	if ad != 0 {
		aJ = g
		aj = ad
		ak = C
		ar = y
		al = D
		am = E
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = bt + j
	ae = bs
	aG = bt
	H = base.B2i32(uint32(bs) < uint32(bu))
	I = bu
	goto Q
R:
	if H == 0 {
		goto a2
	}
	if ae != 0 {
		goto a3
	}
	bv = 64
a4:
	aq = base.I64_extend_i32_s(bv)
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(aq) < uint64(base.I64_extend_i32_u(I)) {
		aq = aq << 1
		goto a5
	}
	df = *(*int32)(unsafe.Add(a, _consts[43]))
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	J = dg
	P = df
	n = aq
	goto S
a2:
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = de
	ai = aG
	aM = y
	goto ab
a3:
	bv = ae
	goto a4
T:
	bw = dh
	goto U
V:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(k == 3) != 0 {
		goto a6
	}
	af = P
a7:
	dl = m.G1
	if af != 0 {
		goto a8
	}
	bx = 1
a9:
	if bx == 0 {
		aH = J
		aI = af
		aN = n
		goto h
	}
	ag = af
	goto W
a6:
	m.StepsLeft = b - 1
	dj = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		q = g
		r = j
		s = d
		t = J
		u = P
		z = n
		v = H
		w = I
		x = 3
		goto a
	}
	af = dj
	goto a7
a8:
	bx = dl
	goto a9
X:
	m.StepsLeft = b - 1
	dn = Fn2177(m, J, n)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		q = g
		r = j
		s = d
		t = J
		u = ag
		z = n
		v = H
		w = I
		x = 4
		goto a
	}
	Q = dn
	goto Y
Z:
	if Q == 0 {
		aH = Q
		aI = ag
		aN = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(n)
	dq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = dq
	goto aa
ac:
	if j != 0 {
		goto ba
	}
bb:
	ds = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bz = j + ds
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bz
	aJ = bz
	aj = ah
	ak = ai
	ar = aM
	al = H
	am = I
	goto i
ba:
	base.MemoryCopy(m, ah+ai, d, j)
	goto bb
ad:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	goto ae
af:
	dv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dv - 1
	dw = *(*int32)(unsafe.Add(a, _consts[27]))
	an = base.B2i32(dw == 0)
	goto ag
ah:
	if an != 0 {
		bC = an
		goto an
	}
	dy = *(*int32)(unsafe.Add(a, _consts[28]))
	ao = dy
	goto ai
aj:
	m.StepsLeft = b - 1
	dA = m.T0[ao].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		q = ao
		r = j
		s = d
		t = aj
		u = ak
		z = ar
		v = al
		w = am
		x = 5
		goto a
	}
	aK = dA
	goto ak
al:
	dD = 20090600
	dE = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = dE - aK
	dF = 20090636
	dG = *(*int32)(unsafe.Add(a, _consts[30]))
	bA = dG - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bA
	bB = bA
	goto am
ao:
	dI = *(*int32)(unsafe.Add(a, _consts[31]))
	aL = dI
	goto ap
aq:
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		q = aL
		r = j
		s = d
		t = aj
		u = ak
		z = ar
		v = al
		w = am
		x = 6
		goto a
	}
	goto e
ar:
	m.G0 = c + 112
	goto as
}
func Fn3755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aO, aP, aQ, aR, aS, s, aT, aU, aV, aW, aX, aY, aZ, g, t int32
	var h, C, aj, ak, al, a0, a1, a2, a3, a4, a5, a6, i, a7, a8, am int32
	var W, A, a9, ba, d, D, bb, an, X, bc, ao, bd, be, e, bf, bg int32
	var E, bh, F, bi, bj, bk, G, bl, ap, bm, aq, bn, H, bo, Y, Z int32
	var bp, ar, bq, as, at, au, br, bs, I, bt, bu, J, bv, bw, bx, aa int32
	var by, bz, bA, bB, bC, av, aw, ax, bD, bE, K, bF, bG, r, L, bH int32
	var bI, bJ, u, bK, ay, bL, bM, az, bN, bO, N, bP, bQ, bR, aA, bS int32
	var bT, O, bU, bV, bW, aB, bX, bY, c, bZ, b0, x, P, b1, aC, b2 int32
	var b3, b4, B, b5, b6, b7, Q, b8, ab, b9, ca, cb, cc, ac, cd, ce int32
	var cf, cg, ch, aD, ci, cj, f, R, ck, cl, cm, cn, co, cp, cq, aE int32
	var cr, cs, S, aF, ct, cu, aG, T, cv, aH, cw, ad, ae, af, cx, aI int32
	var cy, cz, aJ, cA, cB, cC, cD, cE, cF, cG, cH, aK, cI, cJ, cK, ag int32
	var cL, aL, ah, cM, cN, j, k, l, n, o, p, cO, cP, cQ, cR, cS int32
	var cT, v, cU, cV, cW int32
	var cX, ai, aM, w, U, V, y, cY, aN, q int64
	_, _ = bz, bB
	z = 0
	aO = m.G1
	if aO == 2 {
		goto g
	}
	g = l0
	t = l1
	h = l2
	C = z
	aj = z
	ak = z
	ai = 0
	al = z
h:
	a0 = m.G1
	if a0 == 2 {
		goto i
	}
	i = z
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	W = aj
	A = al
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	d = W
	D = ak
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	X = D
	w = ai
p:
	bc = m.G1
	ao = 0
	if base.B2i32(bc == ao)|base.B2i32(i == ao) != 0 {
		goto q
	}
	e = X
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	E = C
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	F = E
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	G = F
x:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	H = G
z:
	bo = m.G1
	if bo == 0 {
		goto A
	}
	Z = H
B:
	bp = m.G1
	if bp == 0 {
		goto C
	}
	ar = Z
D:
	bq = m.G1
	if bq == 0 {
		goto E
	}
	at = ar
F:
	au = at
G:
	br = m.G1
	if br == 0 {
		goto H
	}
	I = au
I:
	bt = m.G1
	if bt == 0 {
		goto J
	}
	J = I
K:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(i == 2) != 0 {
		goto L
	}
	aa = J
M:
	by = m.G1
	if by == 0 {
		goto N
	}
	aw = aa
O:
	ax = aw
P:
	bD = m.G1
	if bD == 0 {
		goto Q
	}
	K = ax
R:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 3) != 0 {
		goto S
	}
T:
	r = K
	L = e
	U = w
b:
	bH = m.G1
	if bH == 0 {
		goto U
	}
	u = L
	V = U
V:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(i == 4) != 0 {
		goto W
	}
	az = t
X:
	bN = m.G1
	if bN == 0 {
		goto Y
	}
	N = az
	y = V
Z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 5) != 0 {
		goto aa
	}
	aA = N
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	O = aA
ad:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 6) != 0 {
		goto ae
	}
	aB = O
af:
	bX = m.G1
	if bX == 0 {
		goto ag
	}
	c = h
ah:
	bZ = m.G1
	if bZ == 0 {
		goto ai
	}
	x = aB
	P = d
aj:
	b1 = m.G1
	if P != 0 {
		goto ak
	}
	aC = 1
al:
	if aC != 0 {
		goto am
	}
an:
	b4 = m.G1
	if b4 != 0 {
		goto ao
	}
	B = 0
ap:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 8) != 0 {
		goto aq
	}
	Q = u
ar:
	b8 = m.G1
	if b8 == 0 {
		goto as
	}
at:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 9) != 0 {
		goto au
	}
	aL = B
av:
	ah = aL
e:
	cM = m.G1
	if cM == 0 {
		goto aw
	}
c:
	cN = m.G1
	if cN == 0 {
		goto ax
	}
ay:
	m.StepsLeft = b
	return
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 36
	aS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cX = *(*int64)(unsafe.Add(a, uint32(s)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = aT
	t = aZ
	h = aU
	C = aV
	aj = aW
	ak = aX
	ai = cX
	al = aY
	goto h
a:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = p
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = A
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 36
	m.StepsLeft = b
	return
i:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	i = a6
	goto j
k:
	a8 = m.G0
	am = a8 - 16
	m.G0 = am
	W = base.B2i32(h == 1)
	A = am
	goto l
m:
	if W != 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+88))
	d = g + 88
	D = ba
	goto n
o:
	if D != 0 {
		r = C
		L = D
		U = ai
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = aM
	X = an
	w = aM
	goto p
q:
	m.StepsLeft = b - 1
	bd = Fn2195(m, 16972470, A)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		j = t
		k = h
		l = C
		n = d
		o = X
		q = w
		p = 0
		goto a
	}
	e = bd
	goto r
s:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+44))
	E = bg
	goto t
u:
	if E != 0 {
		ar = E
		goto D
	}
	F = base.B2i32(e == 0)
	goto v
w:
	if F != 0 {
		Z = F
		goto B
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	G = bk
	goto x
y:
	ap = 0
	m.StepsLeft = b - 1
	bm = Fn2221(m, G, e, -1, 165, ap, d, ap)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bn = m.G1
	if bn == aq {
		j = t
		k = h
		l = G
		n = d
		o = e
		q = w
		p = aq
		goto a
	}
	H = bm
	goto z
A:
	if H == 1 {
		goto az
	}
	Y = H
aA:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = Y
	au = Y
	goto G
az:
	Y = 11
	goto aA
C:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 7
	r = Z
	L = e
	U = w
	goto b
E:
	as = base.B2i32(e == 0)
	if e == 0 {
		r = as
		L = e
		U = w
		goto b
	}
	at = as
	goto F
H:
	bs = *(*int32)(unsafe.Add(a, _consts[27]))
	I = base.B2i32(bs == 0)
	goto I
J:
	if I != 0 {
		ax = I
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, _consts[28]))
	J = bu
	goto K
L:
	m.StepsLeft = b - 1
	bw = m.T0[J].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		j = t
		k = h
		l = J
		n = d
		o = e
		q = w
		p = 2
		goto a
	}
	aa = bw
	goto M
N:
	bz = 20090600
	bA = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bA - aa
	bB = 20090636
	bC = *(*int32)(unsafe.Add(a, _consts[30]))
	av = bC - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = av
	aw = av
	goto O
Q:
	bE = *(*int32)(unsafe.Add(a, _consts[31]))
	K = bE
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		j = t
		k = h
		l = K
		n = d
		o = e
		q = w
		p = 3
		goto a
	}
	goto T
U:
	bI = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if bI != 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	u = bJ
	V = base.I64_extend_i32_s(t)
	goto V
W:
	ay = 1
	m.StepsLeft = b - 1
	bL = Fn2364(m, u, ay, V)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == ay {
		j = t
		k = h
		l = r
		n = d
		o = u
		q = V
		p = 4
		goto a
	}
	az = bL
	goto X
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	N = bO
	y = base.I64_extend_i32_s(h)
	goto Z
aa:
	m.StepsLeft = b - 1
	bQ = Fn2364(m, N, 2, y)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = N
		k = h
		l = r
		n = d
		o = u
		q = y
		p = 5
		goto a
	}
	aA = bQ
	goto ab
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	O = bT
	goto ad
ae:
	m.StepsLeft = b - 1
	bV = Fn2222(m, O)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		j = O
		k = h
		l = r
		n = d
		o = u
		q = y
		p = 6
		goto a
	}
	aB = bV
	goto af
ag:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	c = bY
	goto ah
ai:
	if c != 0 {
		cY = *(*int64)(unsafe.Add(a, uint32(c)+136))
		b0 = *(*int32)(unsafe.Add(a, uint32(c)))
		x = b0
		P = base.B2i32(cY <= 0)
		goto aj
	}
	ah = 0
	goto e
ak:
	aC = b1
	goto al
am:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(i == 7) != 0 {
		goto aB
	}
aC:
	goto an
aB:
	m.StepsLeft = b - 1
	Fn2231(m, x, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		j = x
		k = c
		l = r
		n = P
		o = u
		q = y
		p = 7
		goto a
	}
	goto aC
ao:
	B = P
	goto ap
aq:
	m.StepsLeft = b - 1
	b6 = Fn2232(m, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		j = x
		k = c
		l = r
		n = B
		o = u
		q = y
		p = 8
		goto a
	}
	Q = b6
	goto ar
as:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ab
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(b9)
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aN
	ca = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(ca)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ab
	if Q == ab {
		goto aD
	}
aE:
	goto at
aD:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(x)+83)))
	if cb == 0 {
		ah = B
		goto e
	}
	goto aE
au:
	ac = 0
	cd = m.G1
	if cd == 2 {
		goto aF
	}
	f = x
	R = Q
aG:
	ck = m.G1
	if ck == 2 {
		goto aH
	}
	aE = ac
aI:
	cr = m.G1
	if cr == 0 {
		goto aJ
	}
	S = ac
	aF = ac
aK:
	ct = m.G1
	if ct == 0 {
		goto aL
	}
	af = R
aM:
	cx = m.G1
	aI = 0
	if base.B2i32(cx == aI)|base.B2i32(aE == aI) != 0 {
		goto aN
	}
aO:
	cz = m.G1
	if cz == 0 {
		goto aP
	}
	aJ = af
aQ:
	cA = m.G1
	if cA == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cL = m.G1
	if cL == 1 {
		j = x
		k = c
		l = r
		n = B
		o = Q
		q = y
		p = 9
		goto a
	}
	aL = ag
	goto av
aF:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 8
	ch = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aD)))
	cj = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	f = ci
	R = cj
	goto aG
aS:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = f
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = af
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	ag = 0
	goto d
aH:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aE = cq
	goto aI
aJ:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	S = cs
	aF = base.B2i32(R == 3082)
	goto aK
aL:
	if aF|S&255 == 0 {
		aJ = R
		goto aQ
	}
	cu = base.B2i32(S&255 == 0)
	if S&255 == 0 {
		ae = cu
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if aG != 0 {
		ae = aG
		goto f
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = T
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(T)
	cv = *(*int32)(unsafe.Add(a, uint32(f)+328))
	aH = cv - 1
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = aH
	if aH == T {
		goto aT
	}
	ad = T
aU:
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(ad)
	ae = ad
f:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 7
	af = ae
	goto aM
aT:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	ad = cw
	goto aU
aN:
	m.StepsLeft = b - 1
	Fn2242(m, f, 7)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto aS
	}
	goto aO
aP:
	ag = 7
	goto d
aR:
	cB = *(*int32)(unsafe.Add(a, uint32(f)+72))
	ag = aJ & cB
	goto d
aw:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ah
	goto c
ax:
	m.G0 = A + 16
	goto ay
}
func Fn4466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, b6, b7, b8, b9, ca, y, cb, cc, cd, ce, cf, n, l, E, aX int32
	var aY, cg, ch, ci, cj, ck, cl, cm, d, cn, aZ, c, af, co, cp, a0 int32
	var a1, cq, a2, z, a3, a4, ag, a5, a6, cr, a7, ah, ai, cs, a8, ct int32
	var cu, aj, cv, a9, A, o, cw, cx, F, cy, cz, ba, cA, f, cB, cC int32
	var cD, bb, cE, G, cF, bc, cG, cH, cI, cJ, cK, ak, cL, cM, cN, al int32
	var B, am, cO, cP, cQ, cR, cS, cT, cU, an, cV, cW, H, cX, bd, be int32
	var cY, cZ, I, c0, c1, ao, c2, c3, bf, c4, bg, c5, bh, bi, bj, c6 int32
	var c7, c8, c9, da, db, ap, dc, dd, de, bk, df, bl, dg, bm, J, e int32
	var dh, di, bn, dj, s, bo, K, dk, aq, dl, dm, dn, do, dp, ar, dq int32
	var dr, ds, t, bp, as, dt, du, dv, dw, dx, dy, dz, at, dA, L, dB int32
	var bq, au, br, bs, av, aw, dC, bt, dD, dE, ax, dF, u, bu, dG, v int32
	var ay, dH, dI, dJ, dK, bv, dL, bw, N, dM, bx, by, bz, bA, dN, dO int32
	var dP, dQ, dR, dS, az, dT, dU, dV, O, dW, aA, dX, P, Q, dY, aB int32
	var dZ, d0, d1, d2, d3, R, d4, d5, d6, aC, bB, bC, d7, d8, d9, ea int32
	var eb, ec, ed, aD, ee, ef, aE, bD, eg, S, T, aF, eh, bE, ei, ej int32
	var p, ek, aG, el, em, en, bF, eo, ep, bG, bH, bI, eq, er, es, et int32
	var eu, ev, U, ew, ex, ey, bJ, ez, aH, eA, V, W, eB, aI, eC, eD int32
	var eE, eF, eG, aJ, eH, eI, eJ, k, bK, bL, eK, eL, eM, eN, eO, eP int32
	var eQ, aK, eR, bM, r, aL, eS, eT, eU, bN, bO, aM, eV, bP, eW, eX int32
	var aN, eY, bQ, C, eZ, e0, X, aO, e1, e2, bR, e3, bS, aP, e4, bT int32
	var bU, bV, bW, e5, e6, e7, e8, e9, fa, aQ, fb, fc, fd, bX, fe, aR int32
	var ff, Y, Z, fg, fh, fi, aS, fj, aa, w, fk, fl, ab, fm, bY, fn int32
	var fo, bZ, x, q, fp, fq, fr, ac, fs, ft, fu, ad, fv, fw, aT, fx int32
	var fy, b0, fz, fA, aU, b1, b2, fB, b3, fC, fD, fE, b4, fF, fG, fH int32
	var g, h, i, j, fI, fJ, fK, fL, fM, fN, D, fO, fP, fQ int32
	var aV, fR, fS, b5, fT, aW float64
	_, _, _ = cC, fC, fF
	ae = 0
	b6 = m.G1
	if b6 == 2 {
		goto t
	}
	n = l0
	l = l1
	E = l2
	aX = ae
	aY = ae
u:
	cg = m.G1
	if cg == 2 {
		goto v
	}
	d = ae
w:
	cn = m.G1
	if cn == 0 {
		goto x
	}
	c = aX
	af = aY
y:
	co = m.G1
	if co == 0 {
		goto z
	}
	ai = af
A:
	cs = m.G1
	a8 = 0
	if base.B2i32(cs == a8)|base.B2i32(d == a8) != 0 {
		goto B
	}
	aj = c
C:
	cv = m.G1
	if cv != 0 {
		goto D
	}
	a9 = base.B2i32(aj == 0)
E:
	A = ai
	o = a9
b:
	cw = m.G1
	if cw == 0 {
		goto F
	}
	F = A
G:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	f = F
I:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
K:
	if o != 0 {
		goto L
	}
	bb = 16959358
M:
	cE = m.G1
	if cE != 0 {
		goto N
	}
	G = bb
O:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 3) != 0 {
		goto P
	}
	bl = G
Q:
	dg = m.G1
	if dg == 0 {
		goto R
	}
	J = n
	e = bl
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	K = J
U:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
	aA = e
W:
	dX = m.G1
	if dX == 0 {
		x = K
		q = aA
		goto c
	}
	P = K
	Q = aA
X:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
	aH = Q
Z:
	eA = m.G1
	if eA == 0 {
		x = P
		q = aH
		goto c
	}
	V = P
	W = aH
aa:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(d == 6) != 0 {
		goto ab
	}
	aR = W
ac:
	ff = m.G1
	if ff == 0 {
		x = V
		q = aR
		goto c
	}
	Y = V
	Z = aR
ad:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
	aS = Z
af:
	fj = m.G1
	if fj == 0 {
		x = Y
		q = aS
		goto c
	}
	aa = Y
	w = aS
g:
	fk = m.G1
	if fk == 0 {
		goto ag
	}
	ab = aa
ah:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(d == 8) != 0 {
		goto ai
	}
	bZ = w
aj:
	x = ab
	q = bZ
c:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(d == 9) != 0 {
		goto ak
	}
	ac = x
al:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 10) != 0 {
		goto am
	}
	ad = ac
an:
	fv = m.G1
	fw = m.G1
	if fw != 0 {
		goto ao
	}
	aT = l + 16
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if fx&32 != 0 {
		goto ap
	}
	b0 = aT
aq:
	fz = *(*int32)(unsafe.Add(a, uint32(l+12)))
	fA = int32(*(*int8)(unsafe.Add(a, uint32(b0+fz-1))))
	aU = aT
	b1 = base.B2i32(4294967285 < uint32(fA-58))
ar:
	if b1 != 0 {
		goto as
	}
	b2 = 1
at:
	if b2 != 0 {
		goto au
	}
av:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(d == 12) != 0 {
		goto aw
	}
ax:
	fH = m.G1
	if fH == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 20
	ca = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	cc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = cb
	l = cf
	E = cc
	aX = cd
	aY = ce
	goto u
a:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = j
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = i
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 20
	m.StepsLeft = b
	return 0
v:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	d = cm
	goto w
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(n+16)))
	c = aZ
	af = base.B2i32(aZ == 0)
	goto y
z:
	if af != 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if cp&31 == 4 {
		aV = *(*float64)(unsafe.Add(a, uint32(c+12)))
		a0 = base.B2i32(0 <= base.I64_reinterpret_f64(aV))
		A = a0
		o = base.F64_ne(aV, aV) | a0
		goto b
	}
j:
	a1 = c & 1
	if a1 == 0 {
		goto az
	}
	a3 = a1
	a4 = int32(uint32(c) >> 31)
aA:
	A = a3
	o = a4 ^ 1
	goto b
h:
	ai = ah
	goto A
aB:
	ag = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a5 = 0
	a6 = base.B2i32(ag&1 == a5)
	if a6 == a5 {
		goto aC
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	a7 = base.B2i32(cr&32 == 0)
aD:
	A = a6
	o = a7 ^ 1
	goto b
aE:
	fR = *(*float64)(unsafe.Add(a, uint32(c+12)))
	A = z
	o = base.B2i32(base.F64_lt(fR, float64(0)) == 0)
	goto b
aF:
	a3 = z
	a4 = base.B2i32(z&8192 == 0)
	goto aA
az:
	cq = base.B2i32(c == 0)
	if c == 0 {
		ah = cq
		goto h
	}
	a2 = c & 2
	if a2 != 0 {
		ah = a2
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	switch z&31 - 4 {
	case 0:
		goto aE
	default:
		ah = z
		goto h
	case 6:
		goto aF
	case 11:
		goto aB
	}
aC:
	a7 = int32(uint32(ag) >> 31)
	goto aD
B:
	m.StepsLeft = b - 1
	ct = Fn7299(m, c)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		g = n
		h = c
		i = ai
		j = 0
		goto a
	}
	aj = ct
	goto C
D:
	a9 = aj
	goto E
F:
	cx = *(*int32)(unsafe.Add(a, uint32(n+12)))
	F = cx
	goto G
H:
	m.StepsLeft = b - 1
	cz = m.T0[E].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cA = m.G1
	if cA == ba {
		g = n
		h = o
		i = F
		j = ba
		goto a
	}
	f = cz
	goto I
J:
	m.StepsLeft = b - 1
	cC = Fn9526(m, l, f)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		g = n
		h = o
		i = f
		j = 2
		goto a
	}
	goto K
L:
	bb = 16959428
	goto M
N:
	G = o
	goto O
P:
	bc = 0
	cG = m.G1
	if cG == 2 {
		goto aG
	}
	al = l
	B = G
	am = bc
aH:
	cO = m.G1
	if cO == 2 {
		goto aI
	}
	an = bc
aJ:
	cV = m.G1
	if cV == 0 {
		goto aK
	}
	H = al
aL:
	cX = m.G1
	bd = 0
	if base.B2i32(cX == bd)|base.B2i32(an == bd) != 0 {
		goto aM
	}
aN:
	cZ = m.G1
	if cZ == 0 {
		goto aO
	}
	I = H
aP:
	c0 = m.G1
	if c0 == 0 {
		goto aQ
	}
	ao = am
aR:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(an == 1) != 0 {
		goto aS
	}
	bg = I
aT:
	c5 = m.G1
	if c5 == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	df = m.G1
	if df == 1 {
		g = n
		h = G
		i = f
		j = 3
		goto a
	}
	bl = bk
	goto Q
aG:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 12
	cK = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(ak)))
	cM = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = cL
	B = cM
	am = cN
	goto aH
l:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = bj
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bh
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bi
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 12
	bk = 0
	goto k
aI:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	an = cU
	goto aJ
aK:
	if B != 0 {
		I = al
		goto aP
	}
	cW = *(*int32)(unsafe.Add(a, _consts[16]))
	H = cW
	goto aL
aM:
	be = 0
	m.StepsLeft = b - 1
	Fn4959(m, H, 16846072, be)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		bh = H
		bi = am
		bj = be
		goto l
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	c1 = Fn12576(m, B)
	a = m.M
	b = m.StepsLeft
	ao = c1
	goto aR
aS:
	m.StepsLeft = b - 1
	c3 = Fn9433(m, I, B, ao)
	a = m.M
	b = m.StepsLeft
	bf = 1
	c4 = m.G1
	if c4 == bf {
		bh = I
		bi = ao
		bj = bf
		goto l
	}
	bg = c3
	goto aT
aU:
	bk = bg
	goto k
R:
	bm = *(*int32)(unsafe.Add(a, uint32(n+16)))
	J = bm & 1
	e = bm
	goto S
T:
	if J != 0 {
		bo = J
		goto aV
	}
	di = base.B2i32(e == 0)
	if e == 0 {
		aa = di
		w = e
		goto g
	}
	bn = e & 2
	if bn != 0 {
		aa = bn
		w = e
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	s = dj&31 - 4
	switch s {
	case 0:
		P = s
		Q = e
		goto X
	default:
		aa = s
		w = e
		goto g
	case 6:
		bo = s
	case 10:
		Y = s
		Z = e
		goto ad
	case 11:
		V = s
		W = e
		goto aa
	}
aV:
	K = bo
	goto U
V:
	aq = 0
	dl = m.G1
	if dl == 2 {
		goto aW
	}
	t = e
	bp = aq
	as = aq
aX:
	dt = m.G1
	if dt == 2 {
		goto aY
	}
	at = aq
aZ:
	dA = m.G1
	if dA != 0 {
		goto a0
	}
	L = base.B2i32(t&1 == 0)
a1:
	dB = m.G1
	if dB == 0 {
		goto a2
	}
	av = t
	aw = L
a3:
	dC = m.G1
	bt = 0
	if base.B2i32(dC == bt)|base.B2i32(at == bt) != 0 {
		goto a4
	}
	ax = av
a5:
	dF = m.G1
	if dF == 0 {
		goto a6
	}
	u = ax
	bu = aw
a7:
	dG = m.G1
	if dG == 0 {
		goto a8
	}
	v = bu
	ay = as
a9:
	dH = m.G1
	if dH == 0 {
		goto ba
	}
bb:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(at == 1) != 0 {
		goto bc
	}
	bw = v
bd:
	N = bw
i:
	dM = m.G1
	if dM == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dW = m.G1
	if dW == 1 {
		g = K
		h = e
		i = f
		j = 4
		goto a
	}
	aA = O
	goto W
aW:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(ar)))
	dr = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	t = dq
	bp = ds
	as = dr
	goto aX
m:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = bA
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bx
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bz
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 12
	O = 0
	goto d
aY:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	at = dz
	goto aZ
a0:
	L = bp
	goto a1
a2:
	if L != 0 {
		u = t
		bu = L
		goto a7
	}
	bq = t >> 31
	au = t>>1 ^ bq - bq
	br = base.B2i32(1073741823 < uint32(au))
	if br != 0 {
		av = au
		aw = br
		goto a3
	}
	bs = 1
	O = au<<(uint(bs)%32) | bs
	goto d
a4:
	m.StepsLeft = b - 1
	dD = Fn4118(m, 1073741824)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		bx = av
		by = aw
		bz = as
		bA = 0
		goto m
	}
	ax = dD
	goto a5
a6:
	O = ax
	goto d
a8:
	v = 2
	ay = base.B2i32(u == 0)
	goto a9
ba:
	if ay != 0 {
		N = v
		goto i
	}
	if u&2 != 0 {
		N = v
		goto i
	}
	dI = *(*int32)(unsafe.Add(a, uint32(u)))
	if dI&31 != 10 {
		N = v
		goto i
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	dK = Fn4203(m, u)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dL = m.G1
	if dL == bv {
		bx = u
		by = v
		bz = ay
		bA = bv
		goto m
	}
	bw = dK
	goto bd
be:
	O = N
	goto d
Y:
	aB = 0
	dZ = m.G1
	if dZ == 2 {
		goto bf
	}
	aC = Q
	bB = aB
	bC = aB
	b5 = float64(0)
bg:
	d7 = m.G1
	if d7 == 2 {
		goto bh
	}
	aD = aB
bi:
	ee = m.G1
	if ee == 0 {
		goto bj
	}
	S = aC
	T = bB
	aF = bC
	aW = b5
bk:
	eh = m.G1
	bE = 0
	if base.B2i32(eh == bE)|base.B2i32(aD == bE) != 0 {
		goto bl
	}
	p = S
bm:
	ek = m.G1
	if ek == 0 {
		goto bn
	}
	aG = T
bo:
	el = m.G1
	if el == 0 {
		goto bp
	}
bq:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(aD == 1) != 0 {
		goto br
	}
e:
	ep = m.G1
	if ep == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ez = m.G1
	if ez == 1 {
		g = P
		h = Q
		i = f
		j = 5
		goto a
	}
	aH = bJ
	goto Z
bf:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 20
	d3 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(R)))
	fS = *(*float64)(unsafe.Add(a, uint32(R)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aC = d4
	bB = d5
	bC = d6
	b5 = fS
	goto bg
o:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = bI
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bG
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aF
	*(*float64)(unsafe.Add(a, uint32(U)+12)) = aW
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 20
	bJ = 0
	goto n
bh:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	aD = ed
	goto bi
bj:
	ef = m.G0
	aE = ef - 16
	m.G0 = aE
	fT = *(*float64)(unsafe.Add(a, uint32(aC+12)))
	m.StepsLeft = b - 1
	bD = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bD
	eg = *(*int32)(unsafe.Add(a, _consts[44]))
	S = bD
	T = eg
	aF = aE
	aW = fT
	goto bk
bl:
	m.StepsLeft = b - 1
	ei = Fn5521(m, S, T, 4, 20)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		bG = S
		bH = T
		bI = 0
		goto o
	}
	p = ei
	goto bm
bn:
	*(*float64)(unsafe.Add(a, uint32(p+12))) = base.F64_abs(aW)
	aG = base.B2i32(p == 0)
	goto bo
bp:
	if aG != 0 {
		goto e
	}
	if p&3 != 0 {
		goto e
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if em&8 != 0 {
		goto e
	}
	goto bq
br:
	m.StepsLeft = b - 1
	Fn10463(m, p)
	a = m.M
	b = m.StepsLeft
	bF = 1
	eo = m.G1
	if eo == bF {
		bG = p
		bH = aG
		bI = bF
		goto o
	}
	goto e
bs:
	m.G0 = aF + 16
	bJ = p
	goto n
ab:
	aI = 0
	eC = m.G1
	if eC == 2 {
		goto bt
	}
	k = W
	bK = aI
	bL = aI
bu:
	eK = m.G1
	if eK == 2 {
		goto bv
	}
	aK = aI
bw:
	eR = m.G1
	if eR == 0 {
		goto bx
	}
	r = bK
	aL = bL
by:
	eS = m.G1
	if eS == 0 {
		goto bz
	}
	aM = aL
bA:
	eV = m.G1
	bP = 0
	if base.B2i32(eV == bP)|base.B2i32(aK == bP) != 0 {
		goto bB
	}
	aN = aM
bC:
	eY = m.G1
	if eY == 0 {
		goto bD
	}
	X = k
	aO = r
bE:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aK == 1) != 0 {
		goto bF
	}
	bS = X
bG:
	aP = bS
p:
	e4 = m.G1
	if e4 == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fe = m.G1
	if fe == 1 {
		g = V
		h = W
		i = f
		j = 6
		goto a
	}
	aR = bX
	goto ac
bt:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 12
	eG = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	eI = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	k = eH
	bK = eJ
	bL = eI
	goto bu
r:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bW
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bT
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bV
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 12
	bX = 0
	goto q
bv:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	aK = eQ
	goto bw
bx:
	bM = *(*int32)(unsafe.Add(a, uint32(k+12)))
	r = bM
	aL = base.B2i32(bM&1 == 0)
	goto by
bz:
	if aL == 0 {
		goto bI
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	bN = eU & 32
	if bN != 0 {
		aP = k
		goto p
	}
	bO = bN
bJ:
	aM = bO
	goto bA
bI:
	eT = base.B2i32(r < 0)
	if r < 0 {
		bO = eT
		goto bJ
	}
	aP = k
	goto p
bB:
	m.StepsLeft = b - 1
	eW = Fn7388(m, r)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		bT = k
		bU = r
		bV = aM
		bW = 0
		goto r
	}
	aN = eW
	goto bC
bD:
	if k == 0 {
		goto s
	}
	if k&3 != 0 {
		goto s
	}
	C = k + 4
f:
	eZ = *(*int32)(unsafe.Add(a, uint32(C)))
	e0 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	X = e0
	aO = eZ
	goto bE
s:
	switch k {
	case 0:
		C = 20116356
		goto f
	default:
	case 2:
		goto bK
	case 6:
		goto bL
	}
	if k&1 != 0 {
		goto bM
	}
	bQ = 20117852
bN:
	C = bQ
	goto f
bL:
	C = 20116352
	goto f
bK:
	C = 20116348
	goto f
bM:
	bQ = 20116284
	goto bN
bF:
	m.StepsLeft = b - 1
	e2 = Fn8535(m, aO, aN, X)
	a = m.M
	b = m.StepsLeft
	bR = 1
	e3 = m.G1
	if e3 == bR {
		bT = X
		bU = aO
		bV = aN
		bW = bR
		goto r
	}
	bS = e2
	goto bG
bH:
	bX = aP
	goto q
ae:
	m.StepsLeft = b - 1
	fh = Fn4410(m, Z)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		g = Y
		h = Z
		i = f
		j = 7
		goto a
	}
	aS = fh
	goto af
ag:
	fl = *(*int32)(unsafe.Add(a, _consts[45]))
	ab = fl
	goto ah
ai:
	bY = 0
	m.StepsLeft = b - 1
	fn = Fn10737(m, w, ab, bY, bY)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		g = ab
		h = w
		i = f
		j = 8
		goto a
	}
	bZ = fn
	goto aj
ak:
	m.StepsLeft = b - 1
	fq = m.T0[E].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		g = x
		h = q
		i = f
		j = 9
		goto a
	}
	ac = fq
	goto al
am:
	m.StepsLeft = b - 1
	ft = Fn9526(m, l, ac)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		g = ac
		h = q
		i = f
		j = 10
		goto a
	}
	ad = ft
	goto an
ao:
	aU = q
	b1 = ad
	goto ar
ap:
	fy = *(*int32)(unsafe.Add(a, uint32(aT)))
	b0 = fy
	goto aq
as:
	b2 = fv
	goto at
au:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(d == 11) != 0 {
		goto bO
	}
bP:
	goto av
bO:
	b3 = 1
	m.StepsLeft = b - 1
	fC = Fn9433(m, l, 16959488, b3)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == b3 {
		g = ad
		h = aU
		i = f
		j = 11
		goto a
	}
	goto bP
aw:
	b4 = 1
	m.StepsLeft = b - 1
	fF = Fn9433(m, l, 16856526, b4)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == b4 {
		g = ad
		h = aU
		i = f
		j = 12
		goto a
	}
	goto ax
ay:
	m.StepsLeft = b
	return l
}
func Fn4679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bu, cC, cD, cE, cF, cG, z, cH, cI, cJ, cK, cL, cM, bv, u, r int32
	var v, A, B, cN, cO, cP, cQ, cR, cS, cT, h, cU, I, cV, cW, bw int32
	var aE, cX, cY, cZ, c0, c1, X, c2, c3, c4, c5, w, Y, bx, aF, c6 int32
	var c7, c8, c9, da, db, dc, aG, dd, de, Z, df, by, dg, dh, s, di int32
	var aH, dj, dk, bz, dl, dm, bA, dn, bB, bC, bD, do, dp, dq, dr, ds int32
	var dt, aa, du, dv, dw, aI, dx, C, dy, bE, aJ, dz, D, dA, dB, dC int32
	var dD, dE, ab, dF, dG, dH, dI, aK, bF, bG, bH, dJ, dK, dL, dM, dN int32
	var dO, dP, aL, dQ, dR, bI, ac, aM, dS, bJ, bK, bL, E, F, bM, aN int32
	var ad, bN, dT, bO, dU, aO, bP, ae, J, aP, aQ, K, L, aR, aS, dV int32
	var bQ, bR, dW, dX, af, bS, dY, aT, dZ, ag, ah, d0, d1, bT, d2, bU int32
	var bV, bW, d3, d4, d5, d6, d7, d8, ai, d9, ea, eb, bX, bY, ec, aU int32
	var ed, bZ, aV, ee, ef, N, eg, eh, ei, aW, ej, aj, ak, ek, t, el int32
	var em, en, eo, ep, O, eq, er, es, et, eu, aX, aY, b0, b1, b2, ev int32
	var ew, ex, ey, ez, eA, eB, aZ, eC, eD, b3, a0, a1, eE, b4, b5, b6 int32
	var b7, G, a2, a3, a4, b8, eF, b9, eG, a5, ca, al, a6, a7, P, a8 int32
	var eH, cb, cc, eI, eJ, am, eK, Q, eL, cd, eM, ce, eN, cf, cg, eO int32
	var eP, eQ, eR, eS, eT, R, eU, eV, eW, ch, eX, ci, e, c, eY, cj int32
	var ck, a9, i, S, eZ, an, e0, ba, bb, e1, e2, ao, e3, d, e4, ap int32
	var e5, e6, cl, aq, e7, cm, e8, T, e9, x, fa, fb, cn, fc, fd, bc int32
	var ar, fe, ff, fg, bd, fh, j, co, fi, fj, cp, cq, fk, fl, be, as int32
	var fm, bf, fn, fo, fp, fq, fr, at, fs, ft, fu, fv, U, au, bg, bh int32
	var fw, fx, fy, fz, fA, fB, fC, av, fD, cr, fE, fF, y, fG, aw, fH int32
	var cs, ct, bi, fI, fJ, cu, fK, bj, fL, bk, fM, fN, fO, bl, bm, bn int32
	var bo, fP, fQ, fR, fS, fT, fU, ax, fV, fW, fX, bp, fY, bq, fZ, f int32
	var g, f0, f1, f2, f3, f4, f5, ay, f6, f7, f8, f9, az, br, bs, bt int32
	var ga, gb, gc, gd, ge, gf, gg, gh, cv, cw, gi, gj, cx, gk, gl, gm int32
	var gn, gp, gq, gr, aA, gs, gt, gu, cy, gv, aB, gw, gx, aC, gy, gz int32
	var gA, cz, V, W, gB, aD, gC, gD, gE, gF, cA, cB, gG, gH, gI, k int32
	var l, n, o, p, q, gJ, gK, gL, gM, gN, gO, H, gP, gQ, gR int32
	bu = 0
	cC = m.G1
	if cC == 2 {
		goto v
	}
	bv = l0
	u = l1
	r = l2
	v = l3
	A = l4
	B = bu
w:
	cN = m.G1
	if cN == 2 {
		goto x
	}
	h = bu
y:
	cU = m.G1
	if cU != 0 {
		goto z
	}
	I = 2
A:
	cV = m.G1
	if cV == 0 {
		goto B
	}
C:
	cW = m.G1
	bw = 0
	if base.B2i32(cW == bw)|base.B2i32(h == bw) != 0 {
		goto D
	}
	C = I
E:
	dy = m.G1
	if dy == 0 {
		goto F
	}
	aJ = r
G:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
	aU = aJ
I:
	ed = m.G1
	if ed == 0 {
		e = C
		c = aU
		goto l
	}
	bZ = C
	aV = aU
J:
	ee = m.G1
	if ee == 0 {
		goto K
	}
	N = bZ
L:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
	aW = aV
N:
	ej = m.G1
	if ej == 0 {
		e = N
		c = aW
		goto l
	}
	aj = N
	ak = aW
m:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	ci = ak
P:
	e = aj
	c = ci
l:
	eY = m.G1
	if eY == 0 {
		goto Q
	}
	a9 = v
	i = A
	S = B
R:
	eZ = m.G1
	if eZ == 0 {
		goto S
	}
	an = a9
T:
	e0 = m.G1
	if e0 == 0 {
		goto U
	}
	bb = an
V:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(h == 4) != 0 {
		goto W
	}
X:
	ao = bb
n:
	e3 = m.G1
	if e3 == 0 {
		goto Y
	}
	d = ao
Z:
	e4 = m.G1
	if e4 != 0 {
		goto aa
	}
	ap = base.B2i32(c&d&1 == 0)
ab:
	e5 = m.G1
	if e5 == 0 {
		goto ac
	}
	aq = ap
ad:
	e7 = m.G1
	if e7 == 0 {
		goto ae
	}
	T = aq
af:
	e9 = m.G1
	if e9 == 0 {
		goto ag
	}
	ar = T
ah:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(h == 5) != 0 {
		goto ai
	}
	bd = d
aj:
	fh = m.G1
	if fh == 0 {
		V = bd
		W = ar
		goto f
	}
	j = bd
	co = ar
ak:
	fi = m.G1
	if fi == 0 {
		goto al
	}
	as = co
am:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(h == 6) != 0 {
		goto an
	}
	bq = j
ao:
	fZ = m.G1
	if fZ == 0 {
		V = bq
		W = as
		goto f
	}
	f = bq
	g = as
a:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(h == 7) != 0 {
		goto ap
	}
	aB = f
aq:
	gw = m.G1
	if gw == 0 {
		goto ar
	}
	aC = g
as:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(h == 8) != 0 {
		goto at
	}
	cz = aB
au:
	V = cz
	W = aC
f:
	gB = m.G1
	if gB == 0 {
		goto av
	}
	aD = V
aw:
	gC = m.G1
	if gC == 0 {
		goto ax
	}
ay:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(h == 9) != 0 {
		goto az
	}
g:
	gF = m.G1
	if gF == 0 {
		goto aA
	}
aB:
	cA = aD
	cB = W
aC:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(h == 10) != 0 {
		goto aD
	}
c:
	gI = m.G1
	if gI == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 24
	cG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(z)))
	cI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bv = cH
	u = cM
	r = cI
	v = cJ
	A = cK
	B = cL
	goto w
b:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = q
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = p
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 24
	m.StepsLeft = b
	return 0
x:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	h = cT
	goto y
z:
	I = bv
	goto A
B:
	switch r {
	case 0:
		aj = I
		ak = r
		goto m
	case 1:
		bZ = I
		aV = r
		goto J
	default:
	}
	goto C
D:
	aE = 0
	cX = m.G1
	if cX == 2 {
		goto aF
	}
	w = r
	Y = v
	bx = aE
	aF = aE
aG:
	c6 = m.G1
	if c6 == 2 {
		goto aH
	}
	aG = aE
aI:
	dd = m.G1
	if dd == 0 {
		goto aJ
	}
	Z = bx
aK:
	df = m.G1
	by = 0
	if base.B2i32(df == by)|base.B2i32(aG == by) != 0 {
		goto aL
	}
	s = Z
aM:
	di = m.G1
	if di != 0 {
		goto aN
	}
	aH = base.B2i32(w <= 0)
aO:
	dj = m.G1
	if dj == 0 {
		goto aP
	}
aQ:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(aG == 1) != 0 {
		goto aR
	}
aS:
	dm = m.G1
	if dm == 0 {
		goto aT
	}
h:
	dn = m.G1
	if dn == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dx = m.G1
	if dx == 1 {
		k = I
		l = r
		n = v
		o = A
		p = B
		q = 0
		goto b
	}
	C = aI
	goto E
aF:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 16
	c1 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(X)))
	c3 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	w = c2
	Y = c5
	bx = c3
	aF = c4
	goto aG
o:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = bD
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = w
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bC
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 16
	aI = 0
	goto i
aH:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	aG = dc
	goto aI
aJ:
	de = *(*int32)(unsafe.Add(a, _consts[47]))
	Z = de
	goto aK
aL:
	m.StepsLeft = b - 1
	dg = Fn3887(m, Z, w)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		bB = Z
		bC = aF
		bD = 0
		goto o
	}
	s = dg
	goto aM
aN:
	aH = aF
	goto aO
aP:
	if aH != 0 {
		goto h
	}
	if Y == 0 {
		goto h
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3891(m, s, 0, w, Y, s)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dl = m.G1
	if dl == bz {
		bB = s
		bC = aH
		bD = bz
		goto o
	}
	goto aS
aT:
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	if bA&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(s+12))) = w
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bA&-4161537 | w<<15
	aI = s
	goto i
aU:
	aI = s
	goto i
F:
	bE = base.B2i32(r < 2)
	if r < 2 {
		aj = C
		ak = bE
		goto m
	}
	aJ = bE
	goto G
H:
	D = 0
	dA = m.G1
	if dA == 2 {
		goto aV
	}
	aK = C
	bF = D
	bG = D
	bH = D
aW:
	dJ = m.G1
	if dJ == 2 {
		goto aX
	}
	aL = D
aY:
	dQ = m.G1
	if dQ == 0 {
		goto aZ
	}
	E = aK
	F = bF
	bM = D
	aN = bG
	ad = bH
	bN = D
a0:
	dT = m.G1
	if dT == 0 {
		goto a1
	}
	aR = E
	aS = F
a2:
	dV = m.G1
	bQ = 0
	if base.B2i32(dV == bQ)|base.B2i32(aL == bQ) != 0 {
		goto a3
	}
a4:
	dX = m.G1
	if dX == 0 {
		goto a5
	}
	af = aR
	bS = aS
a6:
	dY = m.G1
	if dY != 0 {
		goto a7
	}
	aT = ad + 12
a8:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aL == 1) != 0 {
		goto a9
	}
	bT = af
ba:
	d2 = m.G1
	if d2 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bY = 1
	ec = m.G1
	if ec == bY {
		k = C
		l = aJ
		n = v
		o = A
		p = B
		q = bY
		goto b
	}
	aU = bX
	goto I
aV:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 16
	dE = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(ab)))
	dG = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	aK = dF
	bF = dG
	bG = dI
	bH = dH
	goto aW
q:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bW
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bU
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aN
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 16
	bX = 0
	goto p
aX:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aL = dP
	goto aY
aZ:
	dR = m.G0
	bI = 16
	ac = dR - bI
	m.G0 = ac
	aM = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aK
	dS = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(dS+bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = bK & 2147418113
	E = bJ
	F = bL
	bM = base.B2i32(bL == 858980353)
	aN = aM
	ad = ac
	bN = bK
	goto a0
a1:
	if bM != 0 {
		K = E
		L = F
		goto d
	}
	if F == 1145307137 {
		K = E
		L = F
		goto d
	}
	if bN&2 == 0 {
		goto bc
	}
	ae = E
	J = F
bd:
	if J == 858980353 {
		K = ae
		L = J
		goto d
	}
	aP = base.B2i32(J == 1145307137)
	if J == 1145307137 {
		K = ae
		L = aP
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ae-4)))
	if aQ != 0 {
		af = aQ
		bS = aP
		goto a6
	}
	K = aQ
	L = aP
d:
	aR = K
	aS = L
	goto a2
bc:
	bO = E
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bO-4)))
	aO = dU & -4
	bP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if bP&2 == 0 {
		bO = aO
		goto be
	}
	ae = aO
	J = bP & 2147418113
	goto bd
a3:
	bR = 0
	m.StepsLeft = b - 1
	Fn10724(m, 16846149, 2, bR)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bU = aR
		bV = aS
		bW = bR
		goto q
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	aT = bS
	goto a8
a9:
	ag = 1
	ah = 0
	m.StepsLeft = b - 1
	d0 = Fn10935(m, aN, af, ag, aT, ah, ah, ah, ah, ag)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == ag {
		bU = af
		bV = aT
		bW = ag
		goto q
	}
	bT = d0
	goto ba
bb:
	m.G0 = ad + 16
	bX = bT
	goto p
K:
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	N = ef
	goto L
M:
	m.StepsLeft = b - 1
	eh = Fn10936(m, N)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		k = N
		l = aV
		n = v
		o = A
		p = B
		q = 2
		goto b
	}
	aW = eh
	goto N
O:
	t = 0
	el = m.G1
	if el == 2 {
		goto bf
	}
	aX = t
	aY = t
	b0 = t
	b1 = t
	b2 = t
bg:
	ev = m.G1
	if ev == 2 {
		goto bh
	}
	aZ = t
bi:
	eC = m.G1
	if eC == 0 {
		goto bj
	}
	b7 = t
	G = b0
	a2 = b1
	a3 = t
	a4 = b2
	b8 = t
bk:
	eF = m.G1
	if eF == 0 {
		goto bl
	}
	a8 = G
bm:
	eH = m.G1
	cb = 0
	if base.B2i32(eH == cb)|base.B2i32(aZ == cb) != 0 {
		goto bn
	}
bo:
	eJ = m.G1
	if eJ == 0 {
		goto bp
	}
	am = a8
bq:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aZ == 1) != 0 {
		goto br
	}
	ce = am
bs:
	eN = m.G1
	if eN == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eX = m.G1
	if eX == 1 {
		k = aj
		l = ak
		n = v
		o = A
		p = B
		q = 3
		goto b
	}
	ci = ch
	goto P
bf:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 20
	ep = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(O)))
	er = *(*int32)(unsafe.Add(a, uint32(O)+4))
	es = *(*int32)(unsafe.Add(a, uint32(O)+8))
	et = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(O)+16))
	aX = eq
	aY = er
	b0 = es
	b1 = eu
	b2 = et
	goto bg
s:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = cg
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aX
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = a2
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 20
	ch = 0
	goto r
bh:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aZ = eB
	goto bi
bj:
	eD = m.G0
	b3 = 16
	a0 = eD - b3
	m.G0 = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = a1
	eE = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	b4 = *(*int32)(unsafe.Add(a, uint32(eE+b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = b5 & 2147418113
	b7 = base.B2i32(b6 == 858980353)
	G = b4
	a2 = a1
	a3 = b6
	a4 = a0
	b8 = b5
	goto bk
bl:
	if b7 != 0 {
		P = G
		goto e
	}
	if a3 == 1145307137 {
		P = G
		goto e
	}
	if b8&2 == 0 {
		goto bu
	}
	al = G
	a6 = a3
bv:
	if a6 == 858980353 {
		P = al
		goto e
	}
	if a6 == 1145307137 {
		P = al
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(al-4)))
	if a7 != 0 {
		am = a7
		goto bq
	}
	P = a7
e:
	a8 = P
	goto bm
bu:
	b9 = G
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b9-4)))
	a5 = eG & -4
	ca = *(*int32)(unsafe.Add(a, uint32(a5)))
	if ca&2 == 0 {
		b9 = a5
		goto bw
	}
	al = a5
	a6 = ca & 2147418113
	goto bv
bn:
	cc = 0
	m.StepsLeft = b - 1
	Fn10724(m, 16846149, 2, cc)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		cf = a8
		cg = cc
		goto s
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Q = 0
	m.StepsLeft = b - 1
	eL = Fn10935(m, a2, am, aX, aY, Q, Q, Q, Q, Q)
	a = m.M
	b = m.StepsLeft
	cd = 1
	eM = m.G1
	if eM == cd {
		cf = am
		cg = cd
		goto s
	}
	ce = eL
	goto bs
bt:
	m.G0 = a4 + 16
	ch = ce
	goto r
Q:
	cj = u + 4
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	a9 = ck
	i = cj
	S = base.B2i32(ck != 10)
	goto R
S:
	if S != 0 {
		d = a9
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	an = base.B2i32(c == 0)
	goto T
U:
	if an != 0 {
		ao = an
		goto n
	}
	ba = c & 3
	if ba != 0 {
		ao = ba
		goto n
	}
	bb = ba
	goto V
W:
	m.StepsLeft = b - 1
	Fn5526(m, u, c)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		k = e
		l = c
		n = bb
		o = i
		p = S
		q = 4
		goto b
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(u+8))) = e
	if e == 0 {
		goto c
	}
	if e&3 == 0 {
		cA = ao
		cB = S
		goto aC
	}
	goto c
aa:
	ap = S
	goto ab
ac:
	if ap != 0 {
		goto t
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if e6&1 != 0 {
		goto t
	}
	if d < c {
		goto c
	}
	if c < d {
		goto bx
	}
	cl = 0
by:
	V = cl
	W = ap
	goto f
t:
	aq = base.B2i32(c == 0)
	goto ad
bx:
	cl = -1
	goto by
ae:
	if aq != 0 {
		f = d
		g = aq
		goto a
	}
	cm = c & 3
	if cm != 0 {
		f = d
		g = cm
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	T = e8&31 - 4
	goto af
ag:
	switch T {
	case 0:
		j = d
		co = T
		goto ak
	case 1:
	default:
		f = d
		g = T
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fa = *(*int32)(unsafe.Add(a, _consts[20]))
	if x != fa {
		f = d
		g = x
		goto a
	}
	if d == 0 {
		f = d
		g = x
		goto a
	}
	if d&3 != 0 {
		f = d
		g = x
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(d)))
	if fb&31 != 5 {
		f = d
		g = x
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fc = base.B2i32(cn != x)
	if cn != x {
		f = d
		g = fc
		goto a
	}
	fd = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	bc = fd & 4
	if bc != 0 {
		f = d
		g = bc
		goto a
	}
	ar = bc
	goto ah
ai:
	m.StepsLeft = b - 1
	ff = Fn9531(m, c, d)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		k = e
		l = c
		n = d
		o = i
		p = ar
		q = 5
		goto b
	}
	bd = ff
	goto aj
al:
	fj = base.B2i32(j == 0)
	if j == 0 {
		f = j
		g = fj
		goto a
	}
	cp = j & 3
	if cp != 0 {
		f = j
		g = cp
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	fk = base.B2i32(cq&31 != 4)
	if cq&31 != 4 {
		f = j
		g = fk
		goto a
	}
	fl = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	be = fl & 2
	if be != 0 {
		f = j
		g = be
		goto a
	}
	as = be
	goto am
an:
	bf = 0
	fn = m.G1
	if fn == 2 {
		goto bz
	}
	U = c
	au = j
	bg = bf
	bh = bf
bA:
	fw = m.G1
	if fw == 2 {
		goto bB
	}
	av = bf
bC:
	fD = m.G1
	cr = 0
	if base.B2i32(fD == cr)|base.B2i32(av == cr) != 0 {
		goto bD
	}
	y = bg
bE:
	fG = m.G1
	if fG != 0 {
		goto bF
	}
	aw = base.B2i32(y == 2)
bG:
	fH = m.G1
	if fH == 0 {
		goto bH
	}
	bi = U
bI:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(av == 1) != 0 {
		goto bJ
	}
	bj = bi
bK:
	fL = m.G1
	if fL == 0 {
		goto bL
	}
	bk = bj
bM:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(av == 2) != 0 {
		goto bN
	}
bO:
	fO = m.G1
	if fO == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fY = m.G1
	if fY == 1 {
		k = e
		l = c
		n = j
		o = i
		p = as
		q = 6
		goto b
	}
	bq = bp
	goto ao
bz:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 16
	fr = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(at)))
	ft = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(at)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(at)+4))
	U = fs
	au = fv
	bg = ft
	bh = fu
	goto bA
k:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = bo
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bl
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bn
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 16
	bp = 0
	goto j
bB:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	av = fC
	goto bC
bD:
	m.StepsLeft = b - 1
	fE = Fn7321(m, U, au)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		bl = U
		bm = bg
		bn = bh
		bo = 0
		goto k
	}
	y = fE
	goto bE
bF:
	aw = bh
	goto bG
bH:
	if aw != 0 {
		bk = U
		goto bM
	}
	cs = 0
	ct = base.B2i32(y&1 == cs)
	if ct != cs {
		bi = ct
		goto bI
	}
	bp = y >> 1
	goto j
bJ:
	m.StepsLeft = b - 1
	fJ = Fn7322(m, y)
	a = m.M
	b = m.StepsLeft
	cu = 1
	fK = m.G1
	if fK == cu {
		bl = bi
		bm = y
		bn = aw
		bo = cu
		goto k
	}
	bj = fJ
	goto bK
bL:
	bp = bj
	goto j
bN:
	m.StepsLeft = b - 1
	Fn4379(m, bk, au, 16850887)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		bl = bk
		bm = y
		bn = aw
		bo = 2
		goto k
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	f1 = m.G1
	if f1 == 2 {
		goto bQ
	}
	az = c
	br = 135
	bs = 1
	bt = i
bR:
	ga = m.G1
	gb = m.G1
	if gb == 2 {
		goto bS
	}
	cv = 0
bT:
	if base.B2i32(ga == 0)|base.B2i32(cv == 0) != 0 {
		goto bU
	}
	cx = az
bV:
	gk = m.G1
	if gk == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gv = m.G1
	if gv == 1 {
		k = e
		l = c
		n = f
		o = i
		p = g
		q = 7
		goto b
	}
	aB = cy
	goto aq
bQ:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 16
	f5 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	f7 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = f6
	br = f7
	bs = f8
	bt = f9
	goto bR
bX:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = 0
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bt
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 16
	cy = 0
	goto u
bS:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	cv = gh
	goto bT
bU:
	cw = 1
	m.StepsLeft = b - 1
	gi = Fn10770(m, az, br, bs, bt, cw)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == cw {
		goto bX
	}
	cx = gi
	goto bV
bW:
	cy = cx
	goto u
ar:
	gx = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = gx
	goto as
at:
	m.StepsLeft = b - 1
	gz = Fn4112(m, aB, c, aC)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		k = e
		l = c
		n = aB
		o = i
		p = aC
		q = 8
		goto b
	}
	cz = gz
	goto au
av:
	if 0 <= V {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	aD = base.B2i32(c == 0)
	goto aw
ax:
	if aD != 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5526(m, u, c)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		k = e
		l = c
		n = aD
		o = i
		p = W
		q = 9
		goto b
	}
	goto g
aA:
	*(*int32)(unsafe.Add(a, uint32(u+8))) = e
	if e == 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto aB
aD:
	m.StepsLeft = b - 1
	Fn5526(m, u, e)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		k = e
		l = c
		n = cA
		o = i
		p = cB
		q = 10
		goto b
	}
	goto c
aE:
	m.StepsLeft = b
	return 2
}
func Fn4686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, cB, cC, cD, cE, cF, y, cG, cH, cI, cJ, cK, cL, t, H, bm int32
	var aI, bn, z, cM, cN, cO, cP, cQ, cR, cS, f, cT, cU, bo, cV, cW int32
	var bp, bq, I, J, u, cX, cY, br, cZ, c0, bs, d, c1, c2, K, c3 int32
	var bt, c4, c5, bu, c6, aJ, c7, s, c8, Z, c9, aa, da, aK, bv, db int32
	var dc, dd, de, df, L, dg, dh, di, dj, dk, ab, aL, aM, aN, aO, dl int32
	var dm, dn, do, dp, dq, dr, ds, bw, bx, dt, du, by, dv, dw, dx, dy int32
	var dz, dA, dB, N, dC, dD, dE, bz, dF, c, dG, p, dH, ac, dI, bA int32
	var bB, bC, aP, dJ, bD, dK, dL, ad, dM, dN, O, dO, P, g, dP, dQ int32
	var aQ, dR, dS, dT, dU, dV, aR, dW, dX, dY, Q, bE, bF, dZ, d0, d1 int32
	var d2, d3, d4, d5, bG, d6, bH, d7, ae, af, d8, bI, aS, d9, ea, v int32
	var eb, aT, bJ, ec, bK, bL, ed, ee, ef, eg, eh, ei, aU, ej, ek, el int32
	var bM, em, bN, bO, A, en, bP, eo, ep, eq, aV, er, es, et, eu, ev int32
	var ag, ew, ex, ey, ez, B, w, bQ, bR, eA, eB, eC, eD, eE, eF, eG int32
	var R, eH, eI, bS, h, ah, eJ, bT, eK, bU, eL, eM, aW, eN, q, eO int32
	var S, eP, eQ, eR, eS, bV, eT, aX, eU, T, eV, ai, aj, eW, bW, eX int32
	var eY, eZ, e0, ak, e1, bX, e2, e3, bY, aY, e4, al, am, an, ao, e5 int32
	var e6, e7, e8, e9, fa, ap, fb, fc, fd, bZ, fe, aZ, ff, C, fg, aq int32
	var fh, fi, fj, fk, fl, fm, ar, fn, fo, fp, fq, as, a0, a1, a2, fr int32
	var fs, ft, fu, fv, fw, fx, fy, b0, b1, fz, fA, b2, fB, fC, fD, fE int32
	var fF, fG, fH, at, fI, fJ, fK, b3, fL, b4, e, b5, fM, au, fN, fO int32
	var a3, fP, fQ, fR, fS, fT, a4, fU, fV, fW, U, b6, b7, fX, fY, fZ int32
	var f0, f1, f2, f3, b8, f4, b9, f5, av, aw, f6, ca, a5, f7, f8, x int32
	var f9, a6, cb, ga, cc, cd, gb, gc, gd, ge, gf, gg, a7, gh, gi, gj int32
	var ce, gk, cf, cg, D, gl, a8, gm, gn, ch, ci, cj, a9, gp, ck, gq int32
	var gr, gs, gt, gu, ba, gv, gw, gx, E, V, cl, gy, gz, gA, gB, gC int32
	var gD, gE, ax, gF, cm, gG, ay, cn, gH, co, gI, gJ, bb, gK, r, gL int32
	var az, gM, gN, gO, gP, cp, gQ, bc, gR, F, gS, gT, gU, cq, gV, bd int32
	var be, bf, gW, gX, gY, gZ, g0, g1, bg, g2, g3, g4, aA, g5, bh, g6 int32
	var W, g7, aB, g8, g9, ha, hb, hc, hd, aC, he, hf, hg, hh, aD, bi int32
	var bj, bk, hi, hj, hk, hl, hm, hn, ho, hp, cr, cs, hq, hr, ct, hs int32
	var ht, hu, hv, hw, hx, hy, aE, hz, hA, hB, cu, hC, cv, aF, aG, X int32
	var aH, hD, cw, cx, cy, cz, cA, hE, hF, bl, hG, hH, hI, i, j, k int32
	var l, n, o, hJ, hK, hL, hM, hN, hO, G, hP, hQ, hR int32
	Y = 0
	cB = m.G1
	if cB == 2 {
		goto r
	}
	t = l0
	H = l1
	bm = l2
	aI = Y
	bn = Y
	z = Y
s:
	cM = m.G1
	if cM == 2 {
		goto t
	}
	f = Y
u:
	cT = m.G1
	if cT == 0 {
		goto v
	}
	I = H
	J = bm
	u = bn
w:
	cX = m.G1
	if cX|J == 0 {
		d = I >> 1
		goto x
	}
	cY = m.G1
	br = 0
	if base.B2i32(cY == br)|base.B2i32(f == br) != 0 {
		goto y
	}
	bs = I
z:
	d = bs
x:
	c1 = m.G1
	if c1 == 0 {
		goto A
	}
	K = aI
B:
	c3 = m.G1
	if K != 0 {
		goto C
	}
	bt = 1
D:
	if bt != 0 {
		goto E
	}
	s = K
F:
	c8 = m.G1
	if c8 != 0 {
		goto G
	}
	Z = base.B2i32(d <= 0)
H:
	c9 = m.G1
	if c9 == 0 {
		goto I
	}
	aa = Z
J:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 2) != 0 {
		goto K
	}
	c = t
L:
	dG = m.G1
	if dG != 0 {
		goto M
	}
	p = base.B2i32(c == 2)
N:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	ac = aa
P:
	dI = m.G1
	if dI == 0 {
		goto Q
	}
	aP = ac
R:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 3) != 0 {
		goto S
	}
	ad = aP
T:
	dM = m.G1
	if dM == 0 {
		goto U
	}
	O = ad
b:
	dO = m.G1
	if dO == 0 {
		goto V
	}
	P = O
	g = s
W:
	dP = m.G1
	if dP|g != 0 {
		goto X
	}
	bO = 1
	A = P<<(uint(bO)%32) | bO
Y:
	en = m.G1
	if en != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = A
	bP = c & 1
aa:
	eo = m.G1
	if bP|eo == 0 {
		goto ab
	}
ac:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	aZ = c
ae:
	ff = m.G1
	if ff == 0 {
		e = aZ
		b5 = A
		goto af
	}
	C = aZ
e:
	fg = m.G1
	if fg != 0 {
		goto ag
	}
	aq = u + 8
ah:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
	b4 = C
aj:
	e = b4
	b5 = aq
af:
	fM = m.G1
	if fM != 0 {
		goto ak
	}
	au = base.B2i32(1073741823 < uint32(d))
al:
	fN = m.G1
	if au|fN != 0 {
		goto am
	}
	cg = 1
	D = d<<(uint(cg)%32) | cg
an:
	gl = m.G1
	if gl == 0 {
		goto ao
	}
	a8 = au
ap:
	gm = m.G1
	if gm|a8 == 0 {
		goto aq
	}
	a9 = a8
ar:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(f == 8) != 0 {
		goto as
	}
	bh = a9
at:
	g6 = m.G1
	if g6 == 0 {
		aF = e
		aG = D
		X = bh
		aH = g
		goto f
	}
	W = bh
g:
	g7 = m.G1
	if g7 != 0 {
		goto au
	}
	aB = u + 12
av:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
	cv = W
ax:
	aF = e
	aG = aB
	X = cv
	aH = g
f:
	hD = m.G1
	if hD == 0 {
		goto ay
	}
	cw = aF
	cx = aG
	cy = X
	cz = aH
	cA = p
az:
	hE = m.G1
	if hE == 0 {
		goto aA
	}
	bl = cw
aB:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(f == 10) != 0 {
		goto aC
	}
aD:
	hI = m.G1
	if hI == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 24
	cF = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(y)))
	cH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(y)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	t = cG
	H = cL
	bm = cH
	aI = cI
	bn = cJ
	z = cK
	goto s
a:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = o
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = n
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 24
	m.StepsLeft = b
	return 0
t:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	f = cS
	goto u
v:
	cU = m.G0
	bo = cU - 16
	m.G0 = bo
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if cV&32 != 0 {
		goto aF
	}
	cW = *(*int32)(unsafe.Add(a, uint32(H+20)))
	bp = cW
aG:
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	I = bq
	J = base.B2i32(bq&1 == 0)
	u = bo
	goto w
aF:
	bp = H + 12
	goto aG
y:
	m.StepsLeft = b - 1
	cZ = Fn7322(m, I)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		i = t
		j = I
		k = J
		l = aI
		n = z
		o = 0
		goto a
	}
	bs = cZ
	goto z
A:
	c2 = *(*int32)(unsafe.Add(a, _consts[49]))
	K = c2
	goto B
C:
	bt = c3
	goto D
E:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 1) != 0 {
		goto aH
	}
	aJ = K
aI:
	c7 = m.G1
	if c7 == 0 {
		goto aJ
	}
aK:
	s = aJ
	goto F
aH:
	m.StepsLeft = b - 1
	c5 = Fn9860(m, 16940363, 9)
	a = m.M
	b = m.StepsLeft
	bu = 1
	c6 = m.G1
	if c6 == bu {
		i = t
		j = d
		k = J
		l = K
		n = z
		o = bu
		goto a
	}
	aJ = c5
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, _consts[49])) = aJ
	goto aK
G:
	Z = J
	goto H
I:
	if Z != 0 {
		cw = t
		cx = d
		cy = Z
		cz = s
		cA = z
		goto az
	}
	aa = 2
	goto J
K:
	aK = 0
	bv = 2
	db = m.G1
	if db == bv {
		goto aL
	}
	ab = t
	aL = 3121
	aM = aK
	aN = aK
	aO = bv
aM:
	dl = m.G1
	dm = m.G1
	if dm == 2 {
		goto aN
	}
	bw = aK
aO:
	if base.B2i32(dl == 0)|base.B2i32(bw == 0) != 0 {
		goto aP
	}
	by = ab
aQ:
	dv = m.G1
	if dv == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dF = m.G1
	if dF == 1 {
		i = t
		j = d
		k = aa
		l = s
		n = z
		o = 2
		goto a
	}
	c = bz
	goto L
aL:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 20
	df = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(L)))
	dh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	di = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ab = dg
	aL = dh
	aM = di
	aN = dj
	aO = dk
	goto aM
aS:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = bx
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ab
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aO
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 20
	bz = 0
	goto k
aN:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bw = ds
	goto aO
aP:
	bx = 0
	m.StepsLeft = b - 1
	dt = Fn10752(m, ab, aL, aM, aN, aO, bx)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aS
	}
	by = dt
	goto aQ
aR:
	bz = by
	goto k
M:
	p = z
	goto N
O:
	if p != 0 {
		aF = c
		aG = d
		X = aa
		aH = s
		goto f
	}
	ac = base.B2i32(c == 0)
	goto P
Q:
	if ac != 0 {
		O = ac
		goto b
	}
	bA = c & 3
	if bA != 0 {
		O = bA
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = base.B2i32(bB&31 != 4)
	if bB&31 != 4 {
		O = bC
		goto b
	}
	aP = bC
	goto R
S:
	bD = 0
	m.StepsLeft = b - 1
	dK = Fn10737(m, c, s, bD, bD)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		i = c
		j = d
		k = aP
		l = s
		n = p
		o = 3
		goto a
	}
	ad = dK
	goto T
U:
	dN = base.B2i32(ad&-3 == 0)
	if ad&-3 == 0 {
		O = dN
		goto b
	}
	aF = c
	aG = d
	X = c
	aH = s
	goto f
V:
	P = d - 1
	g = base.B2i32(1073741824 < uint32(d))
	goto W
X:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 4) != 0 {
		goto aT
	}
	bN = P
aU:
	A = bN
	goto Y
aT:
	aQ = 0
	dR = m.G1
	if dR == 2 {
		goto aV
	}
	Q = P
	bE = aQ
	bF = aQ
aW:
	dZ = m.G1
	if dZ == 2 {
		goto aX
	}
	bG = aQ
aY:
	d6 = m.G1
	if d6 == 0 {
		goto aZ
	}
	ae = bE
	af = bF
a0:
	d8 = m.G1
	bI = 0
	if base.B2i32(d8 == bI)|base.B2i32(bG == bI) != 0 {
		goto a1
	}
	v = ae
a2:
	eb = m.G1
	if eb == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	em = m.G1
	if em == 1 {
		i = c
		j = d
		k = P
		l = g
		n = p
		o = 4
		goto a
	}
	bN = bM
	goto aU
aV:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 12
	dV = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(aR)))
	dX = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	Q = dW
	bE = dX
	bF = dY
	goto aW
a4:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = Q
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = af
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	bM = 0
	goto l
aX:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bG = d5
	goto aY
aZ:
	bH = Q >> 31
	d7 = *(*int32)(unsafe.Add(a, _consts[10]))
	ae = d7
	af = bH ^ Q - bH
	goto a0
a1:
	aS = 1
	m.StepsLeft = b - 1
	d9 = Fn4097(m, ae, aS, aS)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == aS {
		goto a4
	}
	v = d9
	goto a2
a3:
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if aT&16384 != 0 {
		goto a5
	}
	ec = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = af
	bK = aT
	bL = 1
a6:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = bL
	if Q < 0 {
		goto a7
	}
a8:
	bM = v
	goto l
a5:
	bJ = aT&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	bK = bJ
	bL = af
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(v))) = bK & -8193
	goto a8
Z:
	bP = g
	goto aa
ab:
	if c == 0 {
		C = c
		goto e
	}
	if c&2 != 0 {
		C = c
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if ep&31 != 10 {
		C = c
		goto e
	}
	goto ac
ad:
	aV = 0
	er = m.G1
	if er == 2 {
		goto a9
	}
	B = c
	w = A
	bQ = aV
	bR = aV
ba:
	eA = m.G1
	if eA == 2 {
		goto bb
	}
	R = aV
bc:
	eH = m.G1
	if eH == 0 {
		goto bd
	}
	h = bQ
	ah = bR
be:
	eJ = m.G1
	if ah != 0 {
		goto bf
	}
	bT = 1
bg:
	if bT != 0 {
		goto bh
	}
	q = B
bi:
	eO = m.G1
	if eO != 0 {
		goto bj
	}
	S = base.B2i32(q == 0)
bk:
	eP = m.G1
	if eP == 0 {
		goto bl
	}
bm:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(R == 1) != 0 {
		goto bn
	}
	aX = q
bo:
	eU = m.G1
	if eU == 0 {
		aY = aX
		goto m
	}
	T = aX
h:
	eV = m.G1
	if eV == 0 {
		goto bp
	}
	ai = T
	aj = w
bq:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(R == 2) != 0 {
		goto br
	}
bs:
	eY = m.G1
	if eY == 0 {
		goto bt
	}
	ak = ai
bu:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(R == 3) != 0 {
		goto bv
	}
	bY = ak
bw:
	aY = bY
m:
	e4 = m.G1
	if e4 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fe = m.G1
	if fe == 1 {
		i = c
		j = d
		k = A
		l = g
		n = p
		o = 5
		goto a
	}
	aZ = bZ
	goto ae
a9:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 16
	ev = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(ag)))
	ex = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	B = ew
	w = ez
	bQ = ex
	bR = ey
	goto ba
c:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = ao
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = al
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = an
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 16
	bZ = 0
	goto n
bb:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	R = eG
	goto bc
bd:
	eI = m.G0
	bS = eI - 16
	m.G0 = bS
	h = bS
	ah = base.B2i32(B&1 == 0)
	goto be
bf:
	bT = eJ
	goto bg
bh:
	eK = m.G1
	bU = 0
	if base.B2i32(eK == bU)|base.B2i32(R == bU) != 0 {
		goto by
	}
	aW = B
bz:
	eN = m.G1
	if eN == 0 {
		aY = aW
		goto m
	}
	q = aW
	goto bi
by:
	m.StepsLeft = b - 1
	eL = Fn7340(m, B, w)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		al = B
		am = w
		an = ah
		ao = 0
		goto c
	}
	aW = eL
	goto bz
bj:
	S = ah
	goto bk
bl:
	if S != 0 {
		T = q
		goto h
	}
	if q&2 != 0 {
		T = q
		goto h
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if eQ&31 != 10 {
		T = q
		goto h
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	eS = Fn4171(m, q, w)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eT = m.G1
	if eT == bV {
		al = q
		am = w
		an = S
		ao = bV
		goto c
	}
	aX = eS
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	ai = h + 12
	aj = h + 8
	goto bq
br:
	bW = 1
	m.StepsLeft = b - 1
	Fn7301(m, ai, aj, bW)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == bW {
		al = ai
		am = aj
		an = S
		ao = 2
		goto c
	}
	goto bs
bt:
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = e0
	goto bu
bv:
	bX = 1
	m.StepsLeft = b - 1
	e2 = Fn10737(m, ak, 43, bX, h)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == bX {
		al = ak
		am = aj
		an = S
		ao = 3
		goto c
	}
	bY = e2
	goto bw
bx:
	m.G0 = h + 16
	bZ = aY
	goto n
ag:
	aq = A
	goto ah
ai:
	fi = m.G1
	if fi == 2 {
		goto bA
	}
	as = C
	a0 = 43
	a1 = 1
	a2 = aq
bB:
	fr = m.G1
	fs = m.G1
	if fs == 2 {
		goto bC
	}
	b0 = 0
bD:
	if base.B2i32(fr == 0)|base.B2i32(b0 == 0) != 0 {
		goto bE
	}
	b2 = as
bF:
	fB = m.G1
	if fB == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fL = m.G1
	if fL == 1 {
		i = C
		j = d
		k = aq
		l = g
		n = p
		o = 6
		goto a
	}
	b4 = b3
	goto aj
bA:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 16
	fm = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(ar)))
	fo = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = fn
	a0 = fo
	a1 = fp
	a2 = fq
	goto bB
bH:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(at))) = as
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = a2
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	b3 = 0
	goto o
bC:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	b0 = fy
	goto bD
bE:
	b1 = 1
	m.StepsLeft = b - 1
	fz = Fn10770(m, as, a0, a1, a2, b1)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == b1 {
		goto bH
	}
	b2 = fz
	goto bF
bG:
	b3 = b2
	goto o
ak:
	au = b5
	goto al
am:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(f == 7) != 0 {
		goto bI
	}
	cf = d
bJ:
	D = cf
	goto an
bI:
	a3 = 0
	fP = m.G1
	if fP == 2 {
		goto bK
	}
	U = d
	b6 = a3
	b7 = a3
bL:
	fX = m.G1
	if fX == 2 {
		goto bM
	}
	b8 = a3
bN:
	f4 = m.G1
	if f4 == 0 {
		goto bO
	}
	av = b6
	aw = b7
bP:
	f6 = m.G1
	ca = 0
	if base.B2i32(f6 == ca)|base.B2i32(b8 == ca) != 0 {
		goto bQ
	}
	x = av
bR:
	f9 = m.G1
	if f9 == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gk = m.G1
	if gk == 1 {
		i = e
		j = d
		k = au
		l = g
		n = p
		o = 7
		goto a
	}
	cf = ce
	goto bJ
bK:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 12
	fT = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(a4)))
	fV = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	U = fU
	b6 = fV
	b7 = fW
	goto bL
bT:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = U
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = aw
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 12
	ce = 0
	goto p
bM:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	b8 = f3
	goto bN
bO:
	b9 = U >> 31
	f5 = *(*int32)(unsafe.Add(a, _consts[10]))
	av = f5
	aw = b9 ^ U - b9
	goto bP
bQ:
	a5 = 1
	m.StepsLeft = b - 1
	f7 = Fn4097(m, av, a5, a5)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == a5 {
		goto bT
	}
	x = f7
	goto bR
bS:
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a6&16384 != 0 {
		goto bU
	}
	ga = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = aw
	cc = a6
	cd = 1
bV:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = cd
	if U < 0 {
		goto bW
	}
bX:
	ce = x
	goto p
bU:
	cb = a6&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(x))) = cb
	cc = cb
	cd = aw
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(x))) = cc & -8193
	goto bX
ao:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = D
	a8 = e & 1
	goto ap
aq:
	gn = base.B2i32(e == 0)
	if e == 0 {
		W = gn
		goto g
	}
	ch = e & 2
	if ch != 0 {
		W = ch
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	cj = base.B2i32(ci&31 != 10)
	if ci&31 != 10 {
		W = cj
		goto g
	}
	a9 = cj
	goto ar
as:
	ck = 0
	gq = m.G1
	if gq == 2 {
		goto bY
	}
	E = e
	V = D
	cl = ck
bZ:
	gy = m.G1
	if gy == 2 {
		goto b0
	}
	ax = ck
b1:
	gF = m.G1
	cm = 1
	gG = m.G1
	if gG != 0 {
		goto b2
	}
	ay = base.B2i32(E&cm == 0)
b3:
	if ay != 0 {
		goto b4
	}
	cn = cm
b5:
	if cn != 0 {
		goto b6
	}
	r = E
b7:
	gL = m.G1
	if gL != 0 {
		goto b8
	}
	az = base.B2i32(r == 0)
b9:
	gM = m.G1
	if gM == 0 {
		goto ca
	}
cb:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(ax == 1) != 0 {
		goto cc
	}
	bc = r
cd:
	gR = m.G1
	if gR == 0 {
		goto ce
	}
	F = bc
i:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(ax == 2) != 0 {
		goto cf
	}
	cq = F
cg:
	gV = m.G1
	if gV == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g5 = m.G1
	if g5 == 1 {
		i = e
		j = D
		k = a9
		l = g
		n = p
		o = 8
		goto a
	}
	bh = aA
	goto at
bY:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 12
	gu = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(ba)))
	gw = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	E = gv
	V = gx
	cl = gw
	goto bZ
j:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = bf
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bd
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = be
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 12
	aA = 0
	goto d
b0:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	ax = gE
	goto b1
b2:
	ay = cl
	goto b3
b4:
	cn = gF
	goto b5
b6:
	gH = m.G1
	co = 0
	if base.B2i32(gH == co)|base.B2i32(ax == co) != 0 {
		goto ci
	}
	bb = E
cj:
	gK = m.G1
	if gK == 0 {
		goto ck
	}
	r = bb
	goto b7
ci:
	m.StepsLeft = b - 1
	gI = Fn7333(m, E, V, 3697)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		bd = E
		be = ay
		bf = 0
		goto j
	}
	bb = gI
	goto cj
ck:
	aA = bb
	goto d
b8:
	az = ay
	goto b9
ca:
	if az != 0 {
		F = r
		goto i
	}
	if r&2 != 0 {
		F = r
		goto i
	}
	gN = *(*int32)(unsafe.Add(a, uint32(r)))
	if gN&31 != 10 {
		F = r
		goto i
	}
	goto cb
cc:
	m.StepsLeft = b - 1
	gP = Fn4183(m, r, V)
	a = m.M
	b = m.StepsLeft
	cp = 1
	gQ = m.G1
	if gQ == cp {
		bd = r
		be = az
		bf = cp
		goto j
	}
	bc = gP
	goto cd
ce:
	aA = bc
	goto d
cf:
	m.StepsLeft = b - 1
	gT = Fn7366(m, F, V)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		bd = F
		be = az
		bf = 2
		goto j
	}
	cq = gT
	goto cg
ch:
	aA = cq
	goto d
au:
	aB = D
	goto av
aw:
	g9 = m.G1
	if g9 == 2 {
		goto cl
	}
	aD = e
	bi = 3697
	bj = 1
	bk = aB
cm:
	hi = m.G1
	hj = m.G1
	if hj == 2 {
		goto cn
	}
	cr = 0
co:
	if base.B2i32(hi == 0)|base.B2i32(cr == 0) != 0 {
		goto cp
	}
	ct = aD
cq:
	hs = m.G1
	if hs == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hC = m.G1
	if hC == 1 {
		i = e
		j = aB
		k = W
		l = g
		n = p
		o = 9
		goto a
	}
	cv = cu
	goto ax
cl:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 16
	hd = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(aC)))
	hf = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = he
	bi = hf
	bj = hg
	bk = hh
	goto cm
cs:
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = 0
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 4
	hy = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bk
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 16
	cu = 0
	goto q
cn:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	cr = hp
	goto co
cp:
	cs = 1
	m.StepsLeft = b - 1
	hq = Fn10770(m, aD, bi, bj, bk, cs)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == cs {
		goto cs
	}
	ct = hq
	goto cq
cr:
	cu = ct
	goto q
ay:
	m.G0 = u + 16
	m.StepsLeft = b
	return X
aA:
	hF = *(*int32)(unsafe.Add(a, _consts[16]))
	bl = hF
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4959(m, bl, 16865289, 0)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		i = bl
		j = cx
		k = cy
		l = cz
		n = cA
		o = 10
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, aG, aH, aI, aJ, aK, h, aL, aM, aN, aO, aP, aQ, aR, aS, d int32
	var N, f, e, ak, al, v, i, aT, aU, aV, aW, aX, aY, aZ, g, a0 int32
	var a1, am, t, y, a2, an, a3, H, O, P, Q, R, a4, ao, a5, z int32
	var A, B, a6, a7, ap, a8, u, a9, S, ba, T, U, bb, aq, ar, V int32
	var w, C, bc, as, bd, be, b, bf, bg, bh, at, W, bi, j, X, bj int32
	var au, av, D, E, F, G, bk, bl, I, bm, bn, bo, aw, Y, Z, aa int32
	var ab, bp, bq, J, br, bs, bt, ax, ac, ad, ae, af, bu, bv, K, bw int32
	var bx, by, ay, ag, ah, ai, aj, bz, bA, L, bB, bC, bD, az, aA, aB int32
	var aC, aD, aE, bE, bF, bG, k, l, n, o, p, q, r, bH, bI, bJ int32
	var bK, bL, bM, s, bN, bO, bP int32
	var aF int64
	x = 0
	aG = m.G1
	if aG == 2 {
		goto d
	}
	d = l0
	N = l1
	f = l2
	e = l3
	ak = x
	al = x
	v = x
	i = x
e:
	aT = m.G1
	if aT == 2 {
		goto f
	}
	g = x
g:
	a0 = m.G1
	if a0 == 0 {
		goto h
	}
	t = ak
	y = al
i:
	a2 = m.G1
	if a2 == 0 {
		goto j
	}
	Q = t
	R = v
k:
	a4 = m.G1
	ao = 0
	if base.B2i32(a4 == ao)|base.B2i32(g == ao) != 0 {
		goto l
	}
m:
	z = e
	A = Q
	B = R
c:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
	u = i
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	V = z
	w = A
	C = B
q:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	b = V
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	D = b
	E = w
	F = C
	G = u
b:
	bk = m.G1
	if bk == 0 {
		goto u
	}
	I = d
v:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
x:
	bo = m.G1
	if bo == 0 {
		goto y
	}
	aw = I
	Y = D
	Z = E
	aa = F
	ab = G
z:
	bp = m.G1
	if bp == 0 {
		goto A
	}
	J = aw
B:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 4) != 0 {
		goto C
	}
D:
	bt = m.G1
	if bt == 0 {
		goto E
	}
	ax = J
	ac = Y
	ad = Z
	ae = aa
	af = ab
F:
	bu = m.G1
	if bu == 0 {
		goto G
	}
	K = ax
H:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 5) != 0 {
		goto I
	}
J:
	by = m.G1
	if by == 0 {
		goto K
	}
	ay = K
	ag = ac
	ah = ad
	ai = ae
	aj = af
L:
	bz = m.G1
	if bz == 0 {
		goto M
	}
	L = ay
N:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 6) != 0 {
		goto O
	}
P:
	bD = m.G1
	if bD == 0 {
		goto Q
	}
	az = L
	aA = f
	aB = ag
	aC = ah
	aD = ai
	aE = aj
R:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 7) != 0 {
		goto S
	}
T:
	bG = m.G1
	if bG == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 32
	aK = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aL
	N = aS
	f = aM
	e = aN
	ak = aO
	al = aP
	v = aQ
	i = aR
	goto e
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = r
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = q
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 32
	m.StepsLeft = c
	return 0
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	g = aZ
	goto g
h:
	a1 = m.G0
	am = a1 - 16
	m.G0 = am
	t = e - 2
	y = am
	goto i
j:
	switch t {
	case 0:
		z = e
		A = t
		B = v
		goto c
	default:
	case 4, 8:
		goto V
	}
	if e == 0 {
		D = e
		E = t
		F = v
		G = i
		goto b
	}
	if e&3 != 0 {
		D = e
		E = t
		F = v
		G = i
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	O = base.B2i32(H&31 != 8)
	if H&31 != 8 {
		D = e
		E = H
		F = O
		G = i
		goto b
	}
	P = H & 2048
	if P != 0 {
		aw = d
		Y = e
		Z = P
		aa = O
		ab = i
		goto z
	}
	Q = P
	R = O
	goto k
V:
	an = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = an
	a3 = *(*int32)(unsafe.Add(a, uint32(an+60)))
	z = a3
	A = t
	B = v
	goto c
l:
	m.StepsLeft = c - 1
	Fn5864(m, e, 2260, 10)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		k = d
		l = f
		n = e
		o = Q
		p = R
		q = i
		r = 0
		goto a
	}
	goto m
n:
	m.StepsLeft = c - 1
	a7 = Fn7505(m, z)
	a = m.M
	c = m.StepsLeft
	ap = 1
	a8 = m.G1
	if a8 == ap {
		k = d
		l = f
		n = z
		o = A
		p = B
		q = i
		r = ap
		goto a
	}
	u = a7
	goto o
p:
	S = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = S
	ba = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if ba != 0 {
		ax = d
		ac = S
		ad = A
		ae = B
		af = u
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(S+28)))
	U = T + 24
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	aq = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	ar = base.B2i32(aq == 0)
	if aq == 0 {
		ay = d
		ag = ar
		ah = T
		ai = U
		aj = u
		goto L
	}
	V = ar
	w = T
	C = U
	goto q
r:
	as = 1
	m.StepsLeft = c - 1
	bd = Fn5534(m, as, 164144)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == as {
		k = d
		l = f
		n = V
		o = w
		p = C
		q = u
		r = 2
		goto a
	}
	b = bd
	goto s
t:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))))
	bh = bg&231 | f<<3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = uint8(bh)
	at = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	W = b + 48
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	base.MemoryCopy(m, W, bi, int32(49288))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	m.StepsLeft = c - 1
	j = Fn12594(m, at, 12)
	a = m.M
	c = m.StepsLeft
	if j == 0 {
		az = d
		aA = j
		aB = b
		aC = w
		aD = C
		aE = u
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 0
	X = *(*int32)(unsafe.Add(a, _consts[51]))
	if X != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, _consts[51])) = j
	*(*int32)(unsafe.Add(a, uint32(j+8))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = j
	bj = *(*int32)(unsafe.Add(a, uint32(w+12)))
	au = bj + 280
	aF = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	*(*int64)(unsafe.Add(a, uint32(au))) = aF + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(W))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+56))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = b
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 20108992
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	m.G0 = y + 16
	m.StepsLeft = c
	return d
W:
	*(*int32)(unsafe.Add(a, uint32(X+4))) = j
	goto X
u:
	bl = *(*int32)(unsafe.Add(a, _consts[11]))
	I = bl
	goto v
w:
	m.StepsLeft = c - 1
	Fn4959(m, I, 16858207, 0)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		k = I
		l = f
		n = D
		o = E
		p = F
		q = G
		r = 3
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bq = *(*int32)(unsafe.Add(a, _consts[57]))
	J = bq
	goto B
C:
	m.StepsLeft = c - 1
	Fn4959(m, J, 16845902, 0)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		k = J
		l = f
		n = Y
		o = Z
		p = aa
		q = ab
		r = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bv = *(*int32)(unsafe.Add(a, _consts[24]))
	K = bv
	goto H
I:
	m.StepsLeft = c - 1
	Fn4959(m, K, 16890811, 0)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		k = K
		l = f
		n = ac
		o = ad
		p = ae
		q = af
		r = 5
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bA = *(*int32)(unsafe.Add(a, _consts[58]))
	L = bA
	goto N
O:
	m.StepsLeft = c - 1
	Fn4959(m, L, 16904323, 0)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		k = L
		l = f
		n = ag
		o = ah
		p = ai
		q = aj
		r = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = c - 1
	Fn5507(m)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		k = az
		l = aA
		n = aB
		o = aC
		p = aD
		q = aE
		r = 7
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4987(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, cI, cJ, cK, cL, cM, v, cN, cO, cP, cQ, cR, cS, J, e, be int32
	var ay, bf, bg, cT, cU, cV, cW, cX, cY, cZ, g, c0, c1, U, bh, bi int32
	var V, d, W, c2, X, c3, bj, B, c4, c5, c6, c7, c8, K, c9, da int32
	var db, dc, dd, C, bk, bl, bm, bn, de, df, dg, dh, di, dj, dk, bo int32
	var dl, dm, az, Y, dn, do, bp, bq, aA, aB, L, aC, br, dp, Z, dq int32
	var dr, bs, bt, aa, ab, ds, bu, dt, bv, du, dv, bw, dw, dx, dy, aD int32
	var bx, dz, dA, by, N, dB, dC, dD, dE, dF, dG, dH, O, dI, dJ, dK int32
	var bz, dL, bA, bB, h, dM, bC, dN, aE, bD, w, ac, dO, aF, bE, bF int32
	var aG, bG, bH, ad, dP, ae, dQ, aH, dR, dS, dT, dU, dV, aI, dW, dX int32
	var dY, aJ, af, bI, dZ, aK, d0, d1, d2, d3, d4, d5, d6, d7, bJ, bK int32
	var d8, d9, aL, ea, bL, eb, ec, ed, ee, ef, eg, aM, eh, ei, ej, bM int32
	var bN, ek, aN, el, aO, bO, em, y, aP, aQ, en, eo, ag, ah, ep, eq int32
	var er, c, es, et, aR, eu, bP, ev, ew, bQ, ex, u, ey, aS, ez, eA int32
	var eB, eC, eD, D, eE, eF, eG, eH, eI, eJ, z, ai, aT, aU, bR, bS int32
	var eK, eL, eM, eN, eO, eP, eQ, bT, eR, eS, bU, aj, i, eT, bV, bW int32
	var eU, bX, aV, aW, aX, eV, bY, eW, eX, aY, eY, eZ, e0, aZ, e1, e2 int32
	var e3, e4, e5, e6, e7, E, e8, e9, fa, bZ, fb, b0, fc, ak, fd, b1 int32
	var fe, ff, fg, fh, fi, a0, fj, fk, fl, P, a1, b2, fm, fn, fo, fp int32
	var fq, fr, fs, b3, ft, fu, al, fv, b4, b5, fw, fx, b6, fy, b7, fz int32
	var fA, fB, fC, fD, fE, a2, fF, fG, fH, b8, fI, b9, fJ, fK, am, fL int32
	var a3, fM, fN, fO, fP, fQ, F, fR, fS, fT, fU, fV, fW, A, an, a4 int32
	var ao, ca, cb, fX, fY, fZ, f0, f1, f2, f3, cc, f4, f5, cd, ap, f int32
	var f6, ce, cf, f7, cg, a5, a6, a7, f8, ch, f9, ga, a8, gb, gc, gd int32
	var a9, ge, gf, gg, gh, gi, gj, gk, G, gl, gm, gn, ci, gp, cj, gq int32
	var aq, gr, ck, gs, gt, gu, gv, gw, ba, gx, gy, gz, Q, bb, cl, gA int32
	var gB, gC, gD, gE, gF, gG, cm, gH, gI, ar, gJ, cn, co, gK, gL, cp int32
	var gM, cq, gN, gO, gP, gQ, gR, gS, bc, gT, gU, gV, cr, gW, bd, gX int32
	var gY, gZ, cs, g0, g1, as, g2, ct, cu, cv, cw, H, at, g3, g4, g5 int32
	var au, R, g6, g7, g8, cx, av, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var g9, ha, hb, hc, hd, he, hf, j, k, l, n, o, p, hg, hh, hi int32
	var hj, hk, hl, x, hm, hn, ho int32
	var cH, hp, hq, S, T, hr, hs, aw, ax, q, r, s, t int64
	_, _ = dN, hd
	I = 0
	cH = 0
	cI = m.G1
	if cI == 2 {
		goto m
	}
	J = l0
	e = l1
	be = I
	ay = I
	bf = I
	bg = I
	S = cH
	T = cH
n:
	cT = m.G1
	if cT == 2 {
		goto o
	}
	g = I
p:
	c0 = m.G1
	if c0 == 0 {
		goto q
	}
	V = be
	d = bf
	W = bg
r:
	c2 = m.G1
	if c2 == 0 {
		goto s
	}
	X = V
t:
	c3 = m.G1
	bj = 0
	if base.B2i32(c3 == bj)|base.B2i32(g == bj) != 0 {
		goto u
	}
	bA = W
v:
	bB = X
	h = bA
w:
	dM = m.G1
	if dM == 0 {
		goto x
	}
	w = bB
	ac = ay
y:
	dO = m.G1
	if dO == 0 {
		goto z
	}
	aG = w
	bG = ac
	aw = S
	ax = T
A:
	bH = J
	ad = bG
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	if dP == 0 {
		goto C
	}
	ae = bH
D:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
	aN = ae
F:
	el = m.G1
	if el == 0 {
		goto G
	}
	bO = ad
H:
	em = m.G1
	if em == 0 {
		goto b
	}
	y = aN
	aP = aG
	aQ = bO
	q = aw
	r = ax
d:
	en = m.G1
	if en == 0 {
		goto I
	}
	ag = aP
	ah = aQ
J:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	c = ag
L:
	es = m.G1
	if es == 0 {
		goto M
	}
	aR = ah
N:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	bQ = aR
P:
	ex = m.G1
	if ex != 0 {
		goto Q
	}
	u = d + 16
R:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	b0 = y
T:
	fc = m.G1
	if fc != 0 {
		goto U
	}
	ak = d + 16
V:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
	b9 = ak
X:
	fJ = m.G1
	if fJ == 0 {
		goto Y
	}
	am = b9
Z:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
	cj = am
ab:
	gq = m.G1
	if gq != 0 {
		goto ac
	}
	aq = d + 16
ad:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(g == 7) != 0 {
		goto ae
	}
	bd = aq
af:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(g == 8) != 0 {
		goto ag
	}
	cs = bd
ah:
	g0 = m.G1
	if g0 == 0 {
		goto ai
	}
	as = cs
aj:
	g2 = m.G1
	if g2 == 0 {
		goto ak
	}
	ct = u
	cu = h
al:
	cv = as
	cw = e
	H = ct
	at = cu
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = m.G1
	if g3 == 0 {
		goto an
	}
	au = cv
	R = cw
ao:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(g == 9) != 0 {
		goto ap
	}
aq:
	g8 = m.G1
	if g8 == 0 {
		goto ar
	}
	cA = au
	cB = H
	cC = at
as:
	cD = cA
	cE = R
	cF = cB
	cG = cC
at:
	g9 = m.G1
	if g9 == 0 {
		goto au
	}
av:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(g == 10) != 0 {
		goto aw
	}
b:
	hf = m.G1
	if hf == 0 {
		goto ax
	}
ay:
	m.StepsLeft = b
	return
m:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 40
	cM = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	cO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(v)+20))
	hp = *(*int64)(unsafe.Add(a, uint32(v)+24))
	hq = *(*int64)(unsafe.Add(a, uint32(v)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	J = cN
	e = cS
	be = cO
	ay = cP
	bf = cQ
	bg = cR
	S = hp
	T = hq
	goto n
a:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = p
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = t
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 40
	m.StepsLeft = b
	return
o:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	g = cZ
	goto p
q:
	c1 = m.G0
	U = c1 - 272
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 0
	bh = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = bh
	bi = 0
	V = base.B2i32(bh == bi)
	d = U
	W = bi
	goto r
s:
	if V != 0 {
		bB = V
		h = W
		goto w
	}
	X = d + 12
	goto t
u:
	B = 0
	c4 = m.G1
	if c4 == 2 {
		goto az
	}
	C = X
	bk = B
	bl = B
	bm = B
	bn = B
aA:
	de = m.G1
	if de == 2 {
		goto aB
	}
	bo = B
aC:
	dl = m.G1
	if dl == 0 {
		goto aD
	}
	aA = bk
	aB = bl
	L = bm
	aC = bn
	br = B
aE:
	dp = m.G1
	if dp == 0 {
		goto aF
	}
	aa = aA
	ab = aB
aG:
	ds = m.G1
	if ab != 0 {
		goto aH
	}
	bu = 1
aI:
	if bu != 0 {
		goto aJ
	}
aK:
	dx = m.G1
	if dx == 0 {
		goto aL
	}
	by = L
aM:
	N = by
c:
	dB = m.G1
	if dB == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dL = m.G1
	if dL == 1 {
		j = J
		k = e
		l = X
		n = ay
		o = W
		s = S
		t = T
		p = 0
		goto a
	}
	bA = bz
	goto v
az:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 20
	c8 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(K)))
	da = *(*int32)(unsafe.Add(a, uint32(K)+12))
	db = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	C = c9
	bk = dd
	bl = dc
	bm = da
	bn = db
	goto aA
aO:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(O))) = C
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aC
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 20
	bz = 0
	goto e
aB:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bo = dk
	goto aC
aD:
	dm = m.G0
	az = dm - 16
	m.G0 = az
	Y = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = Y
	dn = *(*int32)(unsafe.Add(a, uint32(Y)))
	do = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	bp = dn + do<<2
	bq = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	aA = bq
	aB = bp
	L = 0
	aC = az
	br = base.B2i32(uint32(bp) <= uint32(bq))
	goto aE
aF:
	if br == 0 {
		goto aP
	}
aQ:
	if C == 0 {
		N = L
		goto c
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	N = bt
	goto c
aR:
	aa = Z
	ab = base.B2i32(C == 0)
	goto aG
aP:
	Z = aA
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if dr&128 == 0 {
		goto aR
	}
	bs = Z + 28
	if uint32(bs) < uint32(aB) {
		Z = bs
		goto aS
	}
	goto aQ
aH:
	bu = ds
	goto aI
aJ:
	dt = m.G1
	bv = 0
	if base.B2i32(dt == bv)|base.B2i32(bo == bv) != 0 {
		goto aT
	}
	bw = ab
aU:
	dw = m.G1
	if dw == 0 {
		goto aV
	}
aW:
	goto aK
aT:
	m.StepsLeft = b - 1
	du = Fn11278(m, aa)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aO
	}
	bw = du
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	goto aW
aL:
	dy = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	aD = Fn7028(m, dy)
	a = m.M
	b = m.StepsLeft
	if aD == 2 {
		N = L
		goto c
	}
	bx = aD + 16
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	if dz&32 == 0 {
		N = bx
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dA
	goto aM
aN:
	m.G0 = aC + 16
	bz = N
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	bC = *(*int32)(unsafe.Add(a, _consts[46]))
	dN = 20111484
	aE = *(*int32)(unsafe.Add(a, _consts[59]))
	if aE != 0 {
		goto aX
	}
	bD = 1
aY:
	*(*int32)(unsafe.Add(a, _consts[59])) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bC
	w = bC
	ac = aE
	goto y
aX:
	bD = aE
	goto aY
z:
	if ac == 0 {
		goto aZ
	}
	if w != 0 {
		goto a0
	}
	bF = w
a1:
	hr = *(*int64)(unsafe.Add(a, _consts[60]))
	hs = *(*int64)(unsafe.Add(a, _consts[61]))
	aG = bF
	bG = 100
	aw = hr
	ax = hs
	goto A
aZ:
	*(*int32)(unsafe.Add(a, _consts[62])) = w
	y = J
	aP = w
	aQ = ac
	q = S
	r = T
	goto d
a0:
	aF = *(*int32)(unsafe.Add(a, _consts[62]))
	bE = base.B2i32(aF == w)
	if aF == w {
		y = J
		aP = bE
		aQ = aF
		q = S
		r = T
		goto d
	}
	bF = bE
	goto a1
C:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ax
	ae = d + 16
	goto D
E:
	aH = 0
	dR = m.G1
	if dR == 2 {
		goto a2
	}
	aJ = ae
	af = aH
	bI = aH
a3:
	dZ = m.G1
	if dZ != 0 {
		goto a4
	}
	aK = 0
a5:
	d0 = m.G1
	d1 = m.G1
	if d1 == 2 {
		goto a6
	}
	bJ = aH
a7:
	if base.B2i32(d0 == 0)|base.B2i32(bJ == 0) != 0 {
		goto a8
	}
	aL = af
a9:
	ea = m.G1
	if ea == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bN = 1
	ek = m.G1
	if ek == bN {
		j = ae
		k = e
		l = aG
		n = ad
		o = h
		s = aw
		t = ax
		p = bN
		goto a
	}
	aN = bM
	goto F
bb:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = bK
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aK
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 12
	bM = 0
	goto f
a2:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 12
	dV = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(aI)))
	dX = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aJ = dW
	af = dX
	bI = dY
	goto a3
a4:
	aK = bI
	goto a5
a6:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bJ = d7
	goto a7
a8:
	bK = 0
	m.StepsLeft = b - 1
	d8 = Fn12332(m, 20056100, bK, aJ, af)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		goto bb
	}
	aL = d8
	goto a9
ba:
	if aL != 0 {
		goto bc
	}
	bL = aK
bd:
	bM = bL
	goto f
bc:
	*(*int32)(unsafe.Add(a, _consts[63])) = aL
	bL = -1
	goto bd
G:
	aO = ad - 1
	if aO != 0 {
		bH = aN
		ad = aO
		goto B
	}
	bO = aO
	goto H
I:
	eo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = eo
	ah = d + 8
	goto J
K:
	m.StepsLeft = b - 1
	eq = Fn4988(m, h, ag, ah)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		j = y
		k = e
		l = ag
		n = ah
		o = h
		s = q
		t = r
		p = 2
		goto a
	}
	c = eq
	goto L
M:
	et = base.B2i32(c == 0)
	if c == 0 {
		goto b
	}
	aR = et
	goto N
O:
	bP = 1
	m.StepsLeft = b - 1
	ev = Fn12537(m, 16988902, 6, bP, c)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == bP {
		j = y
		k = e
		l = c
		n = aR
		o = h
		s = q
		t = r
		p = 3
		goto a
	}
	bQ = ev
	goto P
Q:
	u = bQ
	goto R
S:
	aS = 0
	ez = m.G1
	if ez == 2 {
		goto be
	}
	z = u
	ai = 256
	aT = y
	aU = e
	bR = aS
	bS = aS
bf:
	eK = m.G1
	if eK == 2 {
		goto bg
	}
	bT = aS
bh:
	eR = m.G1
	if eR == 0 {
		goto bi
	}
	aj = bR
	i = bS
bj:
	eT = m.G1
	if eT == 0 {
		goto bk
	}
	aW = ai
	aX = aj
bl:
	eV = m.G1
	bY = 0
	if base.B2i32(eV == bY)|base.B2i32(bT == bY) != 0 {
		goto bm
	}
	aY = aX
bn:
	eY = m.G1
	if eY == 0 {
		goto bo
	}
bp:
	aZ = aY
g:
	e1 = m.G1
	if e1 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fb = m.G1
	if fb == 1 {
		j = y
		k = e
		l = c
		n = u
		o = h
		s = q
		t = r
		p = 4
		goto a
	}
	b0 = bZ
	goto T
be:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 24
	eD = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(D)))
	eF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(D)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(D)+20))
	z = eE
	ai = eF
	aT = eG
	aU = eH
	bR = eJ
	bS = eI
	goto bf
br:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(E))) = z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aX
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 24
	bZ = 0
	goto h
bg:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	bT = eQ
	goto bh
bi:
	eS = m.G0
	bU = eS - 32
	m.G0 = bU
	aj = base.B2i32(z == 0)
	i = bU
	goto bj
bk:
	if aj == 0 {
		goto bs
	}
	bW = aj
bt:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	eU = 520
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(eU)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 4361
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bX
	if z != 0 {
		goto bu
	}
	aV = bX
bv:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aV
	aW = i + 4
	aX = bW
	goto bl
bs:
	bV = -1
	if ai <= 0 {
		aZ = bV
		goto g
	}
	bW = bV
	goto bt
bu:
	aV = ai - 1
	goto bv
bm:
	m.StepsLeft = b - 1
	eW = Fn9275(m, aW, aT, aU)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		goto br
	}
	aY = eW
	goto bn
bo:
	if z == 0 {
		aZ = aY
		goto g
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(eZ))) = uint8(e0)
	goto bp
bq:
	m.G0 = i + 32
	bZ = aZ
	goto h
U:
	ak = b0
	goto V
W:
	b1 = 0
	fe = m.G1
	if fe == 2 {
		goto bw
	}
	P = ak
	a1 = c
	b2 = b1
bx:
	fm = m.G1
	if fm == 2 {
		goto by
	}
	b3 = b1
bz:
	ft = m.G1
	if ft == 0 {
		goto bA
	}
	al = b2
bB:
	fv = m.G1
	b4 = 0
	if base.B2i32(fv == b4)|base.B2i32(b3 == b4) != 0 {
		goto bC
	}
	b6 = P
bD:
	fy = m.G1
	if fy == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fI = m.G1
	if fI == 1 {
		j = ak
		k = e
		l = c
		n = u
		o = h
		s = q
		t = r
		p = 5
		goto a
	}
	b9 = b8
	goto X
bw:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 12
	fi = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(a0)))
	fk = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	P = fj
	a1 = fk
	b2 = fl
	goto bx
bF:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = P
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = al
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 12
	b8 = 0
	goto i
by:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	b3 = fs
	goto bz
bA:
	m.StepsLeft = b - 1
	fu = Fn12576(m, P)
	a = m.M
	b = m.StepsLeft
	al = fu
	goto bB
bC:
	b5 = 1
	m.StepsLeft = b - 1
	fw = Fn12537(m, P, b5, al, a1)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == b5 {
		goto bF
	}
	b6 = fw
	goto bD
bE:
	if b6 != al {
		goto bG
	}
	b7 = 0
bH:
	b8 = b7
	goto i
bG:
	b7 = -1
	goto bH
Y:
	fK = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(d))) = fK
	am = d + 16
	goto Z
aa:
	a3 = 0
	fM = m.G1
	if fM == 2 {
		goto bI
	}
	A = am
	an = 256
	a4 = 17014209
	ao = d
	ca = a3
	cb = a3
bJ:
	fX = m.G1
	if fX == 2 {
		goto bK
	}
	cc = a3
bL:
	f4 = m.G1
	if f4 == 0 {
		goto bM
	}
	ap = ca
	f = cb
bN:
	f6 = m.G1
	if f6 == 0 {
		goto bO
	}
	a6 = an
	a7 = ap
bP:
	f8 = m.G1
	ch = 0
	if base.B2i32(f8 == ch)|base.B2i32(cc == ch) != 0 {
		goto bQ
	}
	a8 = a7
bR:
	gb = m.G1
	if gb == 0 {
		goto bS
	}
bT:
	a9 = a8
j:
	ge = m.G1
	if ge == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gp = m.G1
	if gp == 1 {
		j = am
		k = e
		l = c
		n = u
		o = h
		s = q
		t = r
		p = 6
		goto a
	}
	cj = ci
	goto ab
bI:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 24
	fQ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(F)))
	fS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(F)+20))
	A = fR
	an = fS
	a4 = fT
	ao = fU
	ca = fW
	cb = fV
	goto bJ
bV:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = 0
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(G))) = A
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = a7
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 24
	ci = 0
	goto k
bK:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	cc = f3
	goto bL
bM:
	f5 = m.G0
	cd = f5 - 32
	m.G0 = cd
	ap = base.B2i32(A == 0)
	f = cd
	goto bN
bO:
	if ap == 0 {
		goto bW
	}
	cf = ap
bX:
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	f7 = 520
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(f7)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 4361
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cg
	if A != 0 {
		goto bY
	}
	a5 = cg
bZ:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a5
	a6 = f + 4
	a7 = cf
	goto bP
bW:
	ce = -1
	if an <= 0 {
		a9 = ce
		goto j
	}
	cf = ce
	goto bX
bY:
	a5 = an - 1
	goto bZ
bQ:
	m.StepsLeft = b - 1
	f9 = Fn9275(m, a6, a4, ao)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		goto bV
	}
	a8 = f9
	goto bR
bS:
	if A == 0 {
		a9 = a8
		goto j
	}
	gc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(gc))) = uint8(gd)
	goto bT
bU:
	m.G0 = f + 32
	ci = a9
	goto k
ac:
	aq = cj
	goto ad
ae:
	ck = 0
	gs = m.G1
	if gs == 2 {
		goto b0
	}
	Q = aq
	bb = c
	cl = ck
b1:
	gA = m.G1
	if gA == 2 {
		goto b2
	}
	cm = ck
b3:
	gH = m.G1
	if gH == 0 {
		goto b4
	}
	ar = cl
b5:
	gJ = m.G1
	cn = 0
	if base.B2i32(gJ == cn)|base.B2i32(cm == cn) != 0 {
		goto b6
	}
	cp = Q
b7:
	gM = m.G1
	if gM == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gW = m.G1
	if gW == 1 {
		j = aq
		k = e
		l = c
		n = u
		o = h
		s = q
		t = r
		p = 7
		goto a
	}
	bd = cr
	goto af
b0:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 12
	gw = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(ba)))
	gy = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	Q = gx
	bb = gy
	cl = gz
	goto b1
b9:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = 0
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = Q
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = ar
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 12
	cr = 0
	goto l
b2:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	cm = gG
	goto b3
b4:
	m.StepsLeft = b - 1
	gI = Fn12576(m, Q)
	a = m.M
	b = m.StepsLeft
	ar = gI
	goto b5
b6:
	co = 1
	m.StepsLeft = b - 1
	gK = Fn12537(m, Q, co, ar, bb)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == co {
		goto b9
	}
	cp = gK
	goto b7
b8:
	if cp != ar {
		goto ca
	}
	cq = 0
cb:
	cr = cq
	goto l
ca:
	cq = -1
	goto cb
ag:
	m.StepsLeft = b - 1
	gY = Fn11335(m, 0, c)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		j = bd
		k = e
		l = c
		n = u
		o = h
		s = q
		t = r
		p = 8
		goto a
	}
	cs = gY
	goto ah
ai:
	g1 = *(*int32)(unsafe.Add(a, _consts[65]))
	as = base.B2i32(g1 <= 0)
	goto aj
ak:
	if as != 0 {
		cD = as
		cE = e
		cF = u
		cG = h
		goto at
	}
	ct = 20109200
	cu = 0
	goto al
an:
	g4 = *(*int32)(unsafe.Add(a, uint32(H)))
	g5 = *(*int32)(unsafe.Add(a, uint32(H+4)))
	au = g5
	R = g4
	goto ao
ap:
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32, int32))(m, c, au)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		j = au
		k = R
		l = c
		n = H
		o = at
		s = q
		t = r
		p = 9
		goto a
	}
	goto aq
ar:
	cx = H + 8
	av = at + 1
	cy = *(*int32)(unsafe.Add(a, _consts[65]))
	cz = base.B2i32(av < cy)
	if av < cy {
		cv = cz
		cw = R
		H = cx
		at = av
		goto am
	}
	cA = cz
	cB = cx
	cC = av
	goto as
au:
	ha = *(*int32)(unsafe.Add(a, _consts[66]))
	if c == ha {
		goto b
	}
	hb = *(*int32)(unsafe.Add(a, _consts[67]))
	if c == hb {
		goto b
	}
	goto av
aw:
	m.StepsLeft = b - 1
	hd = Fn12526(m, c)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		j = cD
		k = cE
		l = c
		n = cF
		o = cG
		s = q
		t = r
		p = 10
		goto a
	}
	goto b
ax:
	m.G0 = d + 272
	goto ay
}
func Fn5170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, bS, bT, bU, bV, bW, v, bX, bY, bZ, b0, b1, b2, i, j, al int32
	var am, an, aM, b3, b4, b5, b6, b7, b8, b9, g, ca, cb, d, k, cc int32
	var ao, cd, aN, aO, aP, aQ, ce, cf, cg, ap, aq, e, t, c, ch, aR int32
	var ci, cj, w, ck, cl, aS, cm, cn, co, cp, cq, aT, cr, cs, P, aU int32
	var ct, cu, ar, cv, cw, cx, cy, cz, cA, cB, cC, aV, cD, cE, aW, cF int32
	var cG, cH, cI, cJ, cK, cL, aX, cM, cN, cO, aY, aZ, cP, Q, cQ, a0 int32
	var cR, f, cS, D, cT, cU, cV, cW, cX, R, cY, cZ, c0, c1, E, a1 int32
	var a2, a3, c2, c3, c4, c5, c6, c7, c8, a4, c9, da, a5, a6, a7, a8 int32
	var db, a9, ba, bb, dc, dd, de, as, bc, at, au, av, bd, be, aw, df int32
	var bf, dg, dh, di, dj, dk, dl, dm, dn, S, do, dp, dq, bg, dr, h int32
	var ds, dt, du, dv, dw, T, l, dx, F, dy, dz, dA, dB, dC, x, dD int32
	var dE, dF, dG, dH, dI, y, G, bh, bi, bj, bk, dJ, dK, dL, dM, dN int32
	var dO, dP, ax, dQ, bl, bm, ay, bn, U, bo, H, dR, dS, dT, V, dU int32
	var dV, dW, W, dX, dY, X, dZ, bp, bq, d0, d1, br, d2, bs, bt, d3 int32
	var bu, d4, d5, d6, bv, Y, d7, d8, bw, bx, d9, ea, eb, ec, ed, ee int32
	var z, ef, eg, eh, ei, ej, ek, by, bz, bA, bB, el, bC, Z, em, en int32
	var eo, aa, A, ep, eq, er, ab, es, bD, bE, et, eu, ac, ev, ew, ex int32
	var ey, ez, ad, ae, af, eA, eB, eC, az, eD, bF, aA, bG, eE, eF, bH int32
	var eG, aB, aC, bI, eH, I, J, ag, ah, ai, eI, eJ, eK, aD, eL, eM int32
	var bJ, bK, K, L, N, B, u, eN, eO, aj, eP, aE, eQ, bL, aF, aG int32
	var bM, eR, O, eS, eT, ak, eU, aH, eV, eW, aI, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, aJ, e5, e6, e7, e8, e9, fa, fb, bN, fc, bO, fd, aK int32
	var fe, bP, bQ, ff, fg, fh, fi, fj, fk, fl, bR, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, n, o, p, q, r, s, fv, fw, fx, fy, fz, fA int32
	var C, fB, fC, fD int32
	_ = d0
	aL = 0
	bS = m.G1
	if bS == 2 {
		goto j
	}
	i = l0
	j = l1
	al = l2
	am = l3
	an = l4
	aM = aL
k:
	b3 = m.G1
	if b3 == 2 {
		goto l
	}
	g = aL
m:
	ca = m.G1
	if ca == 0 {
		goto n
	}
	aq = al
	e = am
	t = an
	c = aM
o:
	ch = m.G1
	aR = 0
	if base.B2i32(ch == aR)|base.B2i32(g == aR) != 0 {
		goto p
	}
	w = aq
q:
	ck = m.G1
	if ck == 0 {
		goto r
	}
s:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	Q = w
u:
	cQ = m.G1
	if cQ == 0 {
		goto v
	}
	f = Q
w:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	h = t
y:
	ds = m.G1
	if ds == 0 {
		goto z
	}
	T = i
	l = j
A:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	ej = m.G1
	if ej == 0 {
		goto D
	}
	bz = T
E:
	bA = bz
	bB = h
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = m.G1
	if el == 0 {
		goto G
	}
	aa = bA
	A = bB
H:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	ab = aa
J:
	es = m.G1
	if es == 0 {
		goto K
	}
	bE = ab
L:
	et = m.G1
	if et == 0 {
		goto M
	}
	ac = bE
N:
	ev = m.G1
	if ev == 0 {
		goto O
	}
	ad = ac
	ae = l
	af = A
P:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
	az = ad
R:
	eD = m.G1
	if eD == 0 {
		goto S
	}
T:
	bF = az
	aA = ae
	bG = af
U:
	eE = m.G1
	if eE == 0 {
		goto V
	}
	aB = bF
	aC = aA
	bI = bG
W:
	eH = m.G1
	if eH == 0 {
		goto X
	}
	I = aB
	J = aC
	ag = f
	ah = e
	ai = bI
f:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 6) != 0 {
		goto Y
	}
	aD = I
Z:
	eL = m.G1
	if eL == 0 {
		goto aa
	}
	bJ = ah
	bK = ai
ab:
	K = aD
	L = J
	N = ag
	B = bJ
	u = bK
b:
	eN = m.G1
	if eN == 0 {
		goto ac
	}
	aH = K
ad:
	eV = m.G1
	if eV == 0 {
		goto ae
	}
	aI = aH
af:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
ah:
	fs = m.G1
	if fs == 0 {
		goto ai
	}
aj:
	ft = m.G1
	if ft == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 24
	bW = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	bY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = bX
	j = b2
	al = bY
	am = bZ
	an = b0
	aM = b1
	goto k
a:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = s
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = c
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 24
	m.StepsLeft = b
	return 0
l:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	g = b9
	goto m
n:
	cb = m.G0
	d = cb + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = an
	k = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = k
	cc = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cc
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = am
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ao
	cd = *(*int32)(unsafe.Add(a, uint32(k+76)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cd
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ao
	aN = 12
	aO = *(*int32)(unsafe.Add(a, uint32(k+aN)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(k+28)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+16)))
	ce = *(*int32)(unsafe.Add(a, uint32(aQ+44)))
	cf = *(*int32)(unsafe.Add(a, uint32(aP+aN)))
	if ce == cf {
		goto al
	}
	ap = ao
am:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ap
	aq = ap
	e = aO
	t = k
	c = d
	goto o
al:
	cg = *(*int32)(unsafe.Add(a, uint32(aQ+48)))
	ap = cg
	goto am
p:
	m.StepsLeft = b - 1
	ci = Fn5695(m, 49176)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		n = i
		o = j
		p = aq
		q = e
		r = t
		s = 0
		goto a
	}
	w = ci
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[68]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	goto s
t:
	aS = 0
	cm = m.G1
	if cm == 2 {
		goto an
	}
	P = w
	aU = aS
ao:
	ct = m.G0
	cu = m.G1
	if cu != 0 {
		goto ap
	}
	ar = ct
aq:
	cv = m.G1
	cw = m.G1
	if cw == 2 {
		goto ar
	}
	aV = aS
as:
	if base.B2i32(cv == 0)|base.B2i32(aV == 0) != 0 {
		goto at
	}
	aW = P
au:
	cF = m.G1
	if cF == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = 1
	cP = m.G1
	if cP == aZ {
		n = i
		o = j
		p = w
		q = e
		r = t
		s = aZ
		goto a
	}
	Q = aY
	goto u
aw:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = P
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ar
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	aY = 0
	goto g
an:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(aT)))
	cs = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	P = cr
	aU = cs
	goto ao
ap:
	ar = aU
	goto aq
ar:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aV = cC
	goto as
at:
	m.StepsLeft = b - 1
	cD = Fn12260(m, P)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto aw
	}
	aW = cD
	goto au
av:
	m.G0 = ar
	aY = aW
	goto g
v:
	if Q != 0 {
		cR = *(*int32)(unsafe.Add(a, uint32(c)+32))
		f = cR
		goto w
	}
	a0 = c + 8
	*(*int32)(unsafe.Add(a, uint32(t+12))) = a0
	I = i
	J = j
	ag = Q
	ah = a0
	ai = t
	goto f
x:
	D = 0
	cT = m.G1
	if cT == 2 {
		goto ax
	}
	E = f
	a1 = D
	a2 = D
	a3 = D
ay:
	c2 = m.G1
	if c2 == 2 {
		goto az
	}
	a4 = D
aA:
	c9 = m.G1
	da = m.G1
	if da != 0 {
		goto aB
	}
	a5 = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(E+a5)))
	a7 = 16
	a8 = a6 + a7
	db = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(E+28)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+a7)))
	dc = *(*int32)(unsafe.Add(a, uint32(bb+44)))
	dd = *(*int32)(unsafe.Add(a, uint32(ba+a5)))
	if dc == dd {
		goto aC
	}
	as = a9
aD:
	bc = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	at = db
	au = bc
	av = as
	bd = base.B2i32(as == bc)
aE:
	if bd != 0 {
		goto aF
	}
	be = 1
aG:
	aw = 0
	df = m.G1
	if base.B2i32(df == aw)|base.B2i32(a4 == aw) != 0 {
		goto aH
	}
	bf = aw
aI:
	if bf != 0 {
		goto aJ
	}
aK:
	dh = m.G1
	if dh == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dr = m.G1
	if dr == 1 {
		n = i
		o = j
		p = f
		q = e
		r = t
		s = 2
		goto a
	}
	h = bg
	goto y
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
	E = cY
	a1 = c1
	a2 = cZ
	a3 = c0
	goto ay
aM:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(S))) = E
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = at
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 16
	bg = 0
	goto h
az:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	a4 = c8
	goto aA
aB:
	at = a1
	au = a2
	av = a3
	bd = D
	goto aE
aC:
	de = *(*int32)(unsafe.Add(a, uint32(bb+48)))
	as = de
	goto aD
aF:
	be = c9
	goto aG
aH:
	bf = be
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn11346(m, E, au, av)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aM
	}
	goto aK
aL:
	bg = at
	goto h
z:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if dt == 0 {
		dv = *(*int32)(unsafe.Add(a, uint32(c)+52))
		dw = *(*int32)(unsafe.Add(a, uint32(c)+56))
		T = dw
		l = dv
		goto A
	}
	if h != 4 {
		K = i
		L = j
		N = f
		B = e
		u = h
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(du+76))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	I = i
	J = j
	ag = f
	ah = e
	ai = h
	goto f
B:
	F = 0
	dy = m.G1
	if dy == 2 {
		goto aN
	}
	y = T
	G = l
	bh = F
	bi = F
	bj = F
	bk = F
aO:
	dJ = m.G1
	if dJ == 2 {
		goto aP
	}
	ax = F
aQ:
	dQ = m.G1
	if dQ == 0 {
		goto aR
	}
	ay = bh
	bn = bj
	U = bk
aS:
	bo = bi
	H = bn
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = m.G1
	if dR == 0 {
		goto aU
	}
	V = bo
aV:
	dU = m.G1
	if dU == 0 {
		goto aW
	}
	W = V
aX:
	dX = m.G1
	if dX == 0 {
		goto aY
	}
	X = W
aZ:
	dZ = m.G1
	bp = 0
	if base.B2i32(dZ == bp)|base.B2i32(ax == bp) != 0 {
		goto a0
	}
a1:
	br = X
a2:
	d2 = m.G1
	if d2 == 0 {
		goto a3
	}
	bt = br
a4:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(ax == 1) != 0 {
		goto a5
	}
a6:
	d5 = m.G1
	if d5 == 0 {
		goto a7
	}
	bv = H
a8:
	Y = bv
a9:
	d7 = m.G1
	if d7 == 0 {
		goto ba
	}
d:
	ei = m.G1
	if ei == 1 {
		n = T
		o = l
		p = f
		q = e
		r = h
		s = 3
		goto a
	}
	goto C
aN:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 24
	dC = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(x)))
	dE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(x)+20))
	y = dD
	G = dE
	bh = dI
	bi = dF
	bj = dG
	bk = dH
	goto aO
i:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bx
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = ay
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 24
	goto d
aP:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	ax = dP
	goto aQ
aR:
	bl = y + 8
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bm == G {
		goto d
	}
	ay = y + 20
	bn = bm
	U = bl
	goto aS
aU:
	dS = *(*int32)(unsafe.Add(a, uint32(H+16)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	V = base.B2i32(dT&2147418113 == 1431633921)
	goto aV
aW:
	if V != 0 {
		bt = V
		goto a4
	}
	dV = *(*int32)(unsafe.Add(a, uint32(y+16)))
	dW = *(*int32)(unsafe.Add(a, uint32(ay)))
	W = base.B2i32(dV&(dW^-1) == 0)
	goto aX
aY:
	if W != 0 {
		br = W
		goto a2
	}
	dY = *(*int32)(unsafe.Add(a, uint32(y+28)))
	X = dY
	goto aZ
a0:
	bq = 0
	m.StepsLeft = b - 1
	d0 = Fn9944(m, X, bq)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		bw = X
		bx = bq
		goto i
	}
	goto a1
a3:
	bs = H + 28
	*(*int32)(unsafe.Add(a, uint32(U))) = bs
	Y = bs
	goto a9
a5:
	m.StepsLeft = b - 1
	Fn10947(m)
	a = m.M
	b = m.StepsLeft
	bu = 1
	d4 = m.G1
	if d4 == bu {
		bw = bt
		bx = bu
		goto i
	}
	goto a6
a7:
	d6 = *(*int32)(unsafe.Add(a, uint32(U)))
	bv = d6
	goto a8
ba:
	d8 = base.B2i32(G != Y)
	if G != Y {
		bo = d8
		H = Y
		goto aT
	}
	goto d
D:
	ek = base.B2i32(h != 6)
	if h != 6 {
		K = ek
		L = l
		N = f
		B = e
		u = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	by = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = by
	bz = by
	goto E
G:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bC + 4
	Z = *(*int32)(unsafe.Add(a, uint32(bC)))
	em = base.B2i32(Z == 0)
	if Z == 0 {
		aB = em
		aC = l
		bI = Z
		goto W
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eo = *(*int32)(unsafe.Add(a, uint32(en+76)))
	aa = eo
	A = Z
	goto H
I:
	m.StepsLeft = b - 1
	eq = Fn7513(m, aa, A)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		n = aa
		o = l
		p = f
		q = e
		r = A
		s = 4
		goto a
	}
	ab = eq
	goto J
K:
	bD = base.B2i32(ab == 0)
	if ab == 0 {
		bA = bD
		bB = A
		goto F
	}
	bE = bD
	goto L
M:
	eu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ac = base.B2i32(eu == 0)
	goto N
O:
	if ac != 0 {
		bF = ac
		aA = l
		bG = A
		goto U
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+76)))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ad = ez
	ae = ey
	af = ew
	goto P
Q:
	m.StepsLeft = b - 1
	eB = m.T0[af].(func(*base.Module, int32, int32) int32)(m, ad, ae)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		n = ad
		o = ae
		p = f
		q = e
		r = af
		s = 5
		goto a
	}
	az = eB
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = az
	goto T
V:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bH = eF + 76
	eG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bH))) = eG
	K = bH
	L = aA
	N = f
	B = e
	u = 0
	goto b
X:
	K = aB
	L = aC
	N = f
	B = e
	u = 6
	goto b
Y:
	m.StepsLeft = b - 1
	eJ = m.T0[I].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		n = I
		o = J
		p = ag
		q = ah
		r = ai
		s = 6
		goto a
	}
	aD = eJ
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aD
	eM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = eM
	bK = 0
	goto ab
ac:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(eO+12))) = B
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eP = m.G0
	aE = eP - 16
	m.G0 = aE
	if aj == 0 {
		goto e
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[69]))
	if eQ != 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn12592(m, aj)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = aE + 16
	aH = base.B2i32(u == 0)
	goto ad
bb:
	bL = *(*int32)(unsafe.Add(a, _consts[70]))
	if bL == 0 {
		goto bc
	}
	O = bL
bd:
	if O == 0 {
		ak = O
		goto c
	}
	eS = *(*int32)(unsafe.Add(a, _consts[71]))
	if eS != 0 {
		ak = O
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, uint32(O+328)))
	m.StepsLeft = b - 1
	Fn5620(m, eT, aj)
	a = m.M
	b = m.StepsLeft
	goto e
c:
	m.StepsLeft = b - 1
	eU = Fn5502(m, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5620(m, eU, aj)
	a = m.M
	b = m.StepsLeft
	goto e
bc:
	m.StepsLeft = b - 1
	aF = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aF
	aG = 0
	if aF == aG {
		ak = aG
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	if bM == 0 {
		ak = aG
		goto c
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bM+12)))
	O = eR
	goto bd
ae:
	if aH != 0 {
		goto aj
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aI = eW
	goto af
ag:
	eY = m.G1
	if eY == 2 {
		goto be
	}
	aJ = aI
bf:
	e5 = m.G1
	if e5 == 2 {
		goto bg
	}
	bN = 0
bh:
	fc = m.G1
	if fc == 0 {
		goto bi
	}
	aK = aJ
bj:
	fe = m.G1
	bP = 0
	if base.B2i32(fe == bP)|base.B2i32(bN == bP) != 0 {
		goto bk
	}
bl:
	fg = m.G1
	if fg == 0 {
		goto bm
	}
bn:
	fr = m.G1
	if fr == 1 {
		n = aI
		o = L
		p = N
		q = B
		r = u
		s = 7
		goto a
	}
	goto ah
be:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	aJ = e4
	goto bf
bo:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = 0
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	bR = 4
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + bR
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = aK
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + bR
	goto bn
bg:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bN = fb
	goto bh
bi:
	bO = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	*(*int32)(unsafe.Add(a, uint32(bO+16))) = u
	fd = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	aK = fd
	goto bj
bk:
	bQ = 1
	m.StepsLeft = b - 1
	Fn12261(m, aK, bQ)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == bQ {
		goto bo
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.G0 = c - -64
	m.StepsLeft = b
	return fu
}
func Fn5252(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bP, bQ, bR, bS, bT, x, bU, bV, bW, bX, bY, bZ, b0, c, A int32
	var u, t, a0, a1, ap, b1, b2, b3, b4, b5, b6, b7, g, b8, b9, a2 int32
	var B, d, ca, cb, a3, cc, cd, a4, r, ce, V, cf, a5, aq, ar, F int32
	var G, cg, a6, ch, a7, ci, cj, W, ck, cl, cm, cn, co, X, cp, cq int32
	var cr, cs, v, C, H, a8, ct, cu, cv, cw, cx, cy, cz, as, cA, D int32
	var cB, cC, a9, ba, bb, Y, Z, cD, at, bc, cE, bd, cF, cG, cH, be int32
	var cI, bf, aa, ab, cJ, cK, au, cL, bg, cM, cN, bh, bi, bj, bk, cO int32
	var cP, cQ, cR, cS, cT, ac, cU, cV, cW, bl, cX, h, cY, bm, cZ, c0 int32
	var bn, av, bo, c1, bp, aw, ax, bq, e, f, ay, c2, c3, az, ad, c4 int32
	var c5, c6, br, c7, aA, bs, aB, bt, ae, aC, af, aD, c8, c9, da, E int32
	var I, J, K, L, db, dc, dd, aE, aF, aG, aH, aI, de, bu, df, dg int32
	var dh, di, dj, dk, dl, bv, dm, dn, do, dp, dq, dr, ds, bw, dt, du int32
	var aJ, dv, bx, by, dw, dx, dy, dz, dA, dB, dC, bz, dD, dE, dF, dG int32
	var dH, dI, dJ, aK, ag, N, ah, aL, dK, ai, dL, aM, O, dM, aN, bA int32
	var dN, dO, aO, bB, dP, dQ, aP, bC, dR, dS, bD, aj, dT, aQ, aR, ak int32
	var aS, dU, dV, dW, s, i, w, P, Q, dX, bE, bF, dY, aT, bG, dZ int32
	var bH, d0, d1, bI, al, bJ, d2, bK, aU, bL, d3, aV, bM, R, d4, bN int32
	var S, T, U, am, d5, an, d6, d7, d8, d9, aW, ea, eb, ao, ec, ed int32
	var ee, aX, bO, ef, eg, aY, aZ, eh, ei, ej, j, k, l, n, o, p int32
	var q, ek, el, em, en, eo, ep, y, eq, er, es int32
	z = 0
	bP = m.G1
	if bP == 2 {
		goto j
	}
	c = l0
	A = l1
	u = z
	t = z
	a0 = z
	a1 = z
	ap = z
k:
	b1 = m.G1
	if b1 == 2 {
		goto l
	}
	g = z
m:
	b8 = m.G1
	if b8 == 0 {
		goto n
	}
	B = a0
	d = a1
o:
	ca = m.G1
	if ca|B != 0 {
		goto p
	}
	r = A >> 1
q:
	ce = m.G1
	if ce != 0 {
		goto r
	}
	V = base.B2i32(c == 0)
s:
	cf = m.G1
	if cf == 0 {
		goto t
	}
	F = V
	G = B
u:
	cg = m.G1
	if F != 0 {
		goto v
	}
	a6 = 1
w:
	if a6 != 0 {
		goto x
	}
y:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	h = u
A:
	cY = m.G1
	if cY == 0 {
		goto B
	}
	e = F
	f = t
	ay = G
C:
	c2 = m.G1
	if c2 == 0 {
		goto D
	}
	ad = ay
E:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	c6 = m.G1
	if c6 == 0 {
		s = c
		i = e
		w = h
		P = f
		Q = ad
		goto b
	}
	br = ad
H:
	c7 = m.G1
	if c7 == 0 {
		goto I
	}
	ae = c
	aC = h
	af = f
	aD = br
J:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
L:
	da = m.G1
	if da == 0 {
		goto M
	}
	E = ae
	I = e
	J = aC
	K = af
	L = aD
c:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
O:
	dd = m.G1
	if dd == 0 {
		goto P
	}
	aE = E
	aF = I
	aG = J
	aH = K
	aI = L
Q:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 6) != 0 {
		goto R
	}
S:
	dJ = m.G1
	if dJ == 0 {
		goto T
	}
	aK = aE
	ag = aF
	N = aG
	ah = aH
	aL = aI
U:
	dK = m.G1
	if dK == 0 {
		goto V
	}
	ak = aK
	aS = N
W:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(g == 7) != 0 {
		goto X
	}
Y:
	dW = m.G1
	if dW == 0 {
		goto Z
	}
	s = ak
	i = ag
	w = aS
	P = ah
	Q = aL
b:
	dX = m.G1
	if dX == 0 {
		goto aa
	}
	S = w
	T = P
	U = Q
	am = r
ab:
	d5 = m.G1
	if d5 == 0 {
		goto ac
	}
	an = U
ad:
	d6 = m.G1
	if d6 == 0 {
		goto ae
	}
af:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(g == 8) != 0 {
		goto ag
	}
d:
	d9 = m.G1
	if d9 == 0 {
		goto ah
	}
	aW = an
ai:
	ea = m.G1
	if ea == 0 {
		goto aj
	}
	ao = s
ak:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 9) != 0 {
		goto al
	}
am:
	ee = m.G1
	if ee == 0 {
		goto an
	}
	aX = ao
	bO = aW
ao:
	ef = m.G1
	if ef == 0 {
		goto ap
	}
	aY = aX
	aZ = i
aq:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(g == 10) != 0 {
		goto ar
	}
as:
	ej = m.G1
	if ej == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 28
	bT = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = bU
	A = b0
	u = bV
	t = bW
	a0 = bX
	a1 = bY
	ap = bZ
	goto k
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = q
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = p
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 28
	m.StepsLeft = b
	return 0
l:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	g = b7
	goto m
n:
	b9 = m.G0
	a2 = b9 + -64
	m.G0 = a2
	B = base.B2i32(A&1 == 0)
	d = a2
	goto o
p:
	cb = m.G1
	a3 = 0
	if base.B2i32(cb == a3)|base.B2i32(g == a3) != 0 {
		goto au
	}
	a4 = ap
av:
	r = a4
	goto q
au:
	m.StepsLeft = b - 1
	cc = Fn7322(m, A)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		j = c
		k = A
		l = u
		n = t
		o = B
		p = ap
		q = 0
		goto a
	}
	a4 = cc
	goto av
r:
	V = A
	goto s
t:
	if V != 0 {
		E = c
		I = V
		J = u
		K = t
		L = B
		goto c
	}
	a5 = c & 3
	if a5 != 0 {
		E = c
		I = a5
		J = u
		K = t
		L = B
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = aq & 2048
	if ar != 0 {
		E = c
		I = aq
		J = u
		K = t
		L = ar
		goto c
	}
	F = base.B2i32(aq&16415 != 16389)
	G = ar
	goto u
v:
	a6 = cg
	goto w
x:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 1) != 0 {
		goto aw
	}
ax:
	goto y
aw:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	ci = m.G1
	if ci == a7 {
		j = c
		k = F
		l = u
		n = t
		o = G
		p = r
		q = a7
		goto a
	}
	goto ax
z:
	W = 0
	ck = m.G1
	if ck == 2 {
		goto ay
	}
	v = c
	C = 19359152
	H = W
	a8 = W
az:
	ct = m.G1
	if ct == 2 {
		goto aA
	}
	as = W
aB:
	cA = m.G1
	if cA != 0 {
		goto aC
	}
	D = base.B2i32(v == 0)
aD:
	cB = m.G1
	if cB == 0 {
		goto aE
	}
	bb = W
	Y = H
	Z = D
aF:
	cD = m.G1
	if cD == 0 {
		goto aG
	}
aH:
	cE = m.G1
	bd = 0
	if base.B2i32(cE == bd)|base.B2i32(as == bd) != 0 {
		goto aI
	}
aJ:
	cG = m.G1
	if cG == 0 {
		goto aK
	}
aL:
	cH = m.G1
	if cH == 0 {
		goto aM
	}
	aa = Y
	ab = Z
e:
	cJ = m.G1
	if cJ == 0 {
		goto aN
	}
	au = C
aO:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(as == 1) != 0 {
		goto aP
	}
aQ:
	cN = m.G1
	if cN == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cX = m.G1
	if cX == 1 {
		j = c
		k = F
		l = u
		n = t
		o = G
		p = r
		q = 2
		goto a
	}
	h = bl
	goto A
ay:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 16
	co = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(X)))
	cq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(X)+12))
	v = cp
	C = cq
	H = cs
	a8 = cr
	goto az
g:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = bk
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = v
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bi
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	bl = 0
	goto f
aA:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	as = cz
	goto aB
aC:
	D = a8
	goto aD
aE:
	if D != 0 {
		aa = H
		ab = D
		goto e
	}
	if v&3 != 0 {
		aa = H
		ab = D
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(v)))
	if cC&31 != 12 {
		aa = H
		ab = D
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	ba = a9 & -2
	bb = ba
	Y = a9
	Z = ba
	goto aF
aG:
	at = bb
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == at {
		goto aL
	}
	bc = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if bc != 0 {
		at = bc
		goto aS
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4999(m, Z, C)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		bh = C
		bi = Y
		bj = Z
		bk = 0
		goto g
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	be = v + 20
	if Y&1 != 0 {
		goto aT
	}
	cI = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = cI
aU:
	bl = bf
	goto f
aT:
	bf = be
	goto aU
aN:
	cK = *(*int32)(unsafe.Add(a, uint32(C)))
	au = cK
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5000(m, v, au)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cM = m.G1
	if cM == bg {
		bh = au
		bi = aa
		bj = ab
		bk = bg
		goto g
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	cZ = base.B2i32(bm == 0)
	if bm == 0 {
		aE = c
		aF = cZ
		aG = h
		aH = t
		aI = G
		goto Q
	}
	c0 = m.G0
	bn = 16
	av = c0 - bn
	m.G0 = av
	m.StepsLeft = b - 1
	bo = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bo
	c1 = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	bp = *(*int32)(unsafe.Add(a, uint32(c1+8)))
	m.G0 = av + bn
	aw = h + 8
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax != 0 {
		goto aV
	}
	bq = bp
aW:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bq
	e = ax
	f = bp
	ay = aw
	goto C
aV:
	bq = ax
	goto aW
D:
	if e != 0 {
		br = ay
		goto H
	}
	c3 = base.B2i32(f == 0)
	if f == 0 {
		s = c
		i = e
		w = h
		P = f
		Q = c3
		goto b
	}
	az = f & 3
	if az != 0 {
		s = c
		i = e
		w = h
		P = f
		Q = az
		goto b
	}
	ad = az
	goto E
F:
	m.StepsLeft = b - 1
	Fn5526(m, c, f)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		j = c
		k = e
		l = h
		n = f
		o = ad
		p = r
		q = 3
		goto a
	}
	goto G
I:
	aA = base.B2i32(e == f)
	if e == f {
		s = c
		i = e
		w = h
		P = f
		Q = aA
		goto b
	}
	bs = h + 16
	aB = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = *(*int32)(unsafe.Add(a, _consts[72]))
	if aB != 0 {
		aK = c
		ag = e
		N = aB
		ah = bt
		aL = aA
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	ae = d + 32
	aC = aB
	af = bt
	aD = aA
	goto J
K:
	m.StepsLeft = b - 1
	Fn4959(m, af, 16995760, ae)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		j = ae
		k = e
		l = aC
		n = af
		o = aD
		p = r
		q = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn5100(m, E)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		j = E
		k = I
		l = J
		n = K
		o = L
		p = r
		q = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bu = 0
	df = m.G1
	if df == 2 {
		goto aX
	}
	bv = bu
aY:
	dm = m.G1
	if dm == 2 {
		goto aZ
	}
	bw = bu
a0:
	dt = m.G1
	if dt == 0 {
		goto a1
	}
	aJ = bv
a2:
	dv = m.G1
	bx = 0
	if base.B2i32(dv == bx)|base.B2i32(bw == bx) != 0 {
		goto a3
	}
a4:
	dx = m.G1
	if dx == 0 {
		goto a5
	}
a6:
	dI = m.G1
	if dI == 1 {
		j = aE
		k = aF
		l = aG
		n = aH
		o = aI
		p = r
		q = 6
		goto a
	}
	goto S
aX:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bv = dl
	goto aY
a7:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = by
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + bz
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = aJ
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + bz
	goto a6
aZ:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bw = ds
	goto a0
a1:
	du = *(*int32)(unsafe.Add(a, _consts[72]))
	aJ = du
	goto a2
a3:
	by = 0
	m.StepsLeft = b - 1
	Fn4959(m, aJ, 16778589, by)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto a7
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ai = 0
	dL = m.G0
	aM = dL - 16
	if 174 < uint32(N) {
		goto a8
	}
	O = N
a9:
	if O == 0 {
		aQ = ai
		goto h
	}
	dM = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(dM) <= uint32(O) {
		aQ = ai
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aN
	bA = aN + 20
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(aN+16))))
	if dN&1 == 0 {
		goto ba
	}
	aO = bA
bb:
	bB = int32(uint32(O) >> 9)
	dP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(dP) <= uint32(bB) {
		aj = ai
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(dQ+bB<<2)))
	if aP == 0 {
		aj = ai
		goto i
	}
	bC = aP + 20
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aP+16))))
	if dR&1 == 0 {
		goto bc
	}
	bD = bC
bd:
	aj = bD + O&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aM + 12
	if aj == 0 {
		goto be
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	aQ = dT
h:
	aR = aQ
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aK
	ak = d + 48
	aS = aR
	goto W
a8:
	O = int32(uint32(N) >> 4)
	goto a9
ba:
	dO = *(*int32)(unsafe.Add(a, uint32(bA)))
	aO = dO
	goto bb
bc:
	dS = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dS
	goto bd
be:
	aR = 0
	goto bf
X:
	m.StepsLeft = b - 1
	Fn4959(m, ah, 16995908, ak)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		j = ak
		k = ag
		l = aS
		n = ah
		o = aL
		p = r
		q = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bE = 16
	bF = w + bE
	dY = m.G0
	aT = dY - bE
	m.G0 = aT
	m.StepsLeft = b - 1
	bG = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bG
	dZ = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	m.StepsLeft = b - 1
	bH = Fn10708(m, dZ)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		goto bg
	}
	bI = 0
bh:
	m.G0 = aT + 16
	*(*int32)(unsafe.Add(a, uint32(bF))) = bI
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = base.I64_extend_i32_u(r)
	bJ = *(*int32)(unsafe.Add(a, uint32(al)+24))
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = bJ
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = bJ
	d2 = m.G0
	bK = 16
	aU = d2 - bK
	m.G0 = aU
	m.StepsLeft = b - 1
	bL = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bL
	d3 = *(*int32)(unsafe.Add(a, uint32(bL+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(d3+8)))
	m.G0 = aU + bK
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bM = w + 8
	R = *(*int32)(unsafe.Add(a, uint32(bM)))
	d4 = base.B2i32(aV == R)
	if aV == R {
		goto bi
	}
	bN = R
bj:
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	S = R
	T = d4
	U = base.B2i32(R == 0)
	am = aV
	goto ab
bg:
	d0 = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+32)))
	bI = d1
	goto bh
bi:
	bN = i
	goto bj
ac:
	if U != 0 {
		aW = U
		goto ai
	}
	if T == 0 {
		aX = s
		bO = U
		goto ao
	}
	an = base.B2i32(i == 0)
	goto ad
ae:
	if an != 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5526(m, s, i)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		j = s
		k = i
		l = S
		n = T
		o = an
		p = am
		q = 8
		goto a
	}
	goto d
ah:
	m.G0 = d - -64
	m.StepsLeft = b
	return s
aj:
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	eb = *(*int32)(unsafe.Add(a, _consts[72]))
	ao = eb
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4959(m, ao, 16872916, d)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = ao
		k = i
		l = S
		n = T
		o = aW
		p = am
		q = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S
	eg = *(*int32)(unsafe.Add(a, _consts[72]))
	aY = d + 16
	aZ = eg
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4959(m, aZ, 16995792, aY)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		j = aY
		k = aZ
		l = S
		n = T
		o = bO
		p = am
		q = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6318(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, b7, b8, b9, ca, cb, r, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var H, bk, as, s, t, u, B, v, w, cl, cm, cn, co, cp, cq, cr int32
	var d, cs, ct, bl, at, bm, cu, cv, W, cw, cx, au, bn, cy, bo, cz int32
	var cA, X, bp, bq, cB, br, Y, av, cC, bs, I, cD, cE, cF, cG, cH int32
	var F, cI, cJ, cK, cL, cM, cN, Z, aw, ax, ay, az, bt, cO, cP, cQ int32
	var cR, cS, cT, cU, bu, cV, cW, aA, cX, bv, cY, cZ, bw, c0, c1, c2 int32
	var c3, c4, c5, c6, G, c7, c8, c9, bx, da, aB, db, c, by, aa, dc int32
	var J, dd, aC, aD, K, aE, de, bz, df, bA, dg, dh, x, aF, bB, bC int32
	var bD, y, p, z, C, D, E, bE, bF, di, bG, aG, ab, dj, bH, aH int32
	var bI, dk, ac, bJ, bK, dl, ad, L, dm, dn, do, ae, dp, dq, dr, ds int32
	var aI, af, bL, bM, bN, aJ, N, dt, bO, bP, aK, du, dv, dw, ag, dx int32
	var bQ, bR, dy, O, P, Q, R, S, T, U, V, dz, dA, dB, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, dC, dD, ah, dE, dF, dG, aT, ai, aj, ak int32
	var al, am, an, ao, ap, dH, aU, dI, dJ, dK, dL, dM, bS, dN, dO, bT int32
	var bU, dP, dQ, dR, dS, dT, dU, dV, bV, dW, dX, aV, bW, aW, aX, dY int32
	var bX, dZ, d0, d1, d2, d3, d4, d5, d6, bY, d7, d8, d9, ea, eb, ec int32
	var aq, ed, ee, ef, bZ, aY, aZ, a0, a1, a2, a3, a4, a5, eg, eh, ar int32
	var ei, ej, ek, a6, a7, a8, a9, ba, bb, bc, bd, be, el, bf, em, en int32
	var eo, ep, eq, b0, er, es, b1, b2, et, eu, ev, ew, ex, ey, ez, b3 int32
	var eA, eB, bg, b4, bh, bi, eC, b5, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var b6, eL, eM, eN, eO, eP, eQ, bj, eR, eS, eT, e, f, g, h, i int32
	var j, k, l, n, o, eU, eV, eW, eX, eY, eZ, A, e0, e1, e2 int32
	q = 0
	b7 = m.G1
	if b7 == 2 {
		goto f
	}
	H = l0
	bk = q
	as = q
	s = q
	t = q
	u = q
	B = q
	v = q
	w = q
g:
	cl = m.G1
	if cl == 2 {
		goto h
	}
	d = q
i:
	cs = m.G1
	if cs == 0 {
		goto j
	}
	W = bk
k:
	cw = m.G1
	if cw == 0 {
		goto l
	}
	Y = W
	av = as
m:
	cC = m.G1
	bs = 0
	if base.B2i32(cC == bs)|base.B2i32(d == bs) != 0 {
		goto n
	}
	aB = H
o:
	db = m.G1
	if db == 0 {
		goto p
	}
	c = aB
	by = Y
	aa = av
q:
	dc = m.G1
	if dc != 0 {
		goto r
	}
	J = base.B2i32(c == 0)
s:
	dd = m.G1
	if dd == 0 {
		goto t
	}
	K = J
	aE = aa
u:
	de = m.G1
	if K != 0 {
		goto v
	}
	bz = 1
w:
	if bz != 0 {
		goto x
	}
y:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	bD = K
	y = aE
	p = s
	z = u
	C = B
	D = v
	E = w
A:
	bE = bD
	bF = t
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = m.G1
	if di == 0 {
		goto C
	}
	aG = bE
	ab = bF
D:
	dj = m.G1
	if ab != 0 {
		goto E
	}
	bH = 1
F:
	if bH != 0 {
		goto G
	}
	aJ = aG
	N = ab
H:
	dt = m.G1
	if dt|aJ == 0 {
		goto I
	}
	aK = aJ
J:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
	ag = aK
L:
	dx = m.G1
	if dx == 0 {
		goto M
	}
	bR = ag
N:
	dy = m.G1
	if dy == 0 {
		goto O
	}
	O = bR
	P = y
	Q = p
	R = N
	S = z
	T = C
	U = D
	V = E
b:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
Q:
	dB = m.G1
	if dB == 0 {
		goto R
	}
	aL = O
	aM = P
	aN = Q
	aO = R
	aP = S
	aQ = T
	aR = U
	aS = V
S:
	dC = m.G1
	if dC == 0 {
		goto T
	}
	ah = c
U:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(d == 6) != 0 {
		goto V
	}
W:
	dG = m.G1
	if dG == 0 {
		goto X
	}
	aT = ah
	ai = aL
	aj = aM
	ak = aN
	al = aO
	am = aP
	an = aQ
	ao = aR
	ap = aS
Y:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(d == 7) != 0 {
		goto Z
	}
aa:
	eb = m.G1
	if eb == 0 {
		goto ab
	}
	aq = aT
ac:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 8) != 0 {
		goto ad
	}
ae:
	ef = m.G1
	if ef == 0 {
		goto af
	}
	bZ = aq
	aY = ai
	aZ = aj
	a0 = ak
	a1 = al
	a2 = am
	a3 = an
	a4 = ao
	a5 = ap
ag:
	eg = m.G1
	if eg == 0 {
		goto ah
	}
	ar = bZ
ai:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(d == 9) != 0 {
		goto aj
	}
ak:
	ek = m.G1
	if ek == 0 {
		goto al
	}
	a6 = ar
	a7 = aY
	a8 = aZ
	a9 = a0
	ba = a1
	bb = a2
	bc = a3
	bd = a4
	be = a5
am:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(d == 10) != 0 {
		goto an
	}
ao:
	eP = m.G1
	if eP == 0 {
		goto ap
	}
	bj = a6
aq:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 11) != 0 {
		goto ar
	}
as:
	eT = m.G1
	if eT == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 36
	cb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	cd = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(r)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(r)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H = cc
	bk = ck
	as = cd
	s = ce
	t = cf
	u = cg
	B = ch
	v = ci
	w = cj
	goto g
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = o
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = n
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 36
	m.StepsLeft = b
	return 0
h:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	d = cr
	goto i
j:
	ct = m.G0
	bl = 16
	at = ct - bl
	m.G0 = at
	m.StepsLeft = b - 1
	bm = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bm
	cu = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	m.StepsLeft = b - 1
	cv = Fn10684(m, cu)
	a = m.M
	b = m.StepsLeft
	m.G0 = at + bl
	W = base.B2i32(cv != 0)
	goto k
l:
	if W != 0 {
		c = H
		by = W
		aa = as
		goto q
	}
	cx = m.G0
	au = cx - 16
	m.G0 = au
	m.StepsLeft = b - 1
	bn = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bn
	cy = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	m.StepsLeft = b - 1
	bo = Fn10708(m, cy)
	a = m.M
	b = m.StepsLeft
	if bo != 0 {
		goto au
	}
	X = 0
av:
	m.G0 = au + 16
	bp = 0
	bq = base.B2i32(X&1 == bp)
	if bq == bp {
		goto aw
	}
	m.StepsLeft = b - 1
	cB = Fn9868(m, X)
	a = m.M
	b = m.StepsLeft
	br = cB
ax:
	Y = br
	av = bq
	goto m
au:
	cz = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+32)))
	X = cA
	goto av
aw:
	br = X<<8 | 14
	goto ax
n:
	I = 0
	cD = m.G1
	if cD == 2 {
		goto ay
	}
	Z = H
	aw = Y
	ax = I
	ay = I
	az = I
	bt = I
az:
	cO = m.G1
	if cO == 2 {
		goto aA
	}
	bu = I
aB:
	cV = m.G1
	if cV == 0 {
		goto aC
	}
	aA = bt
aD:
	cX = m.G1
	bv = 0
	if base.B2i32(cX == bv)|base.B2i32(bu == bv) != 0 {
		goto aE
	}
	bw = Z
aF:
	c0 = m.G1
	if c0 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	da = m.G1
	if da == 1 {
		e = H
		f = Y
		g = av
		h = s
		i = t
		j = u
		k = B
		l = v
		n = w
		o = 0
		goto a
	}
	aB = bx
	goto o
ay:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 24
	cH = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	cJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(F)+20))
	Z = cI
	aw = cJ
	ax = cK
	ay = cL
	az = cM
	bt = cN
	goto az
aH:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aA
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 24
	bx = 0
	goto c
aA:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	bu = cU
	goto aB
aC:
	m.StepsLeft = b - 1
	cW = Fn5167(m)
	a = m.M
	b = m.StepsLeft
	aA = cW
	goto aD
aE:
	m.StepsLeft = b - 1
	cY = Fn4793(m, Z, aw, ax, ay, az, aA)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aH
	}
	bw = cY
	goto aF
aG:
	bx = bw
	goto c
p:
	m.StepsLeft = b
	return aB
r:
	J = by
	goto s
t:
	if J != 0 {
		O = J
		P = aa
		Q = s
		R = t
		S = u
		T = B
		U = v
		V = w
		goto b
	}
	if c&3 != 0 {
		O = J
		P = aa
		Q = s
		R = t
		S = u
		T = B
		U = v
		V = w
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = aC & 2048
	if aD != 0 {
		O = aC
		P = aD
		Q = s
		R = t
		S = u
		T = B
		U = v
		V = w
		goto b
	}
	K = base.B2i32(aC&16415 != 16389)
	aE = aD
	goto u
v:
	bz = de
	goto w
x:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(d == 1) != 0 {
		goto aI
	}
aJ:
	goto y
aI:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dg = m.G1
	if dg == bA {
		e = c
		f = K
		g = aE
		h = s
		i = t
		j = u
		k = B
		l = v
		n = w
		o = bA
		goto a
	}
	goto aJ
z:
	x = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if x == 0 {
		aL = K
		aM = x
		aN = s
		aO = t
		aP = u
		aQ = B
		aR = v
		aS = w
		goto S
	}
	aF = x + 8
	bB = *(*int32)(unsafe.Add(a, uint32(aF)))
	bC = base.B2i32(bB < 0)
	if bB < 0 {
		aT = c
		ai = bC
		aj = x
		ak = s
		al = t
		am = u
		an = aF
		ao = v
		ap = w
		goto Y
	}
	bD = bC
	y = x
	p = x + 56
	z = x + 52
	C = aF
	D = x + 48
	E = x + 96
	goto A
C:
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = bG
	ab = base.B2i32(bG <= 0)
	goto D
E:
	bH = dj
	goto F
G:
	aH = aG
	bI = ab
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = m.G1
	if dk == 0 {
		goto aL
	}
	ad = aH
	L = bI
aM:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(d == 2) != 0 {
		goto aN
	}
	ae = ad
aO:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 3) != 0 {
		goto aP
	}
aQ:
	dr = m.G1
	if dr == 0 {
		goto aR
	}
	bM = ae
	bN = L
aS:
	aJ = bM
	N = bN
	goto H
aL:
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH - ac
	bJ = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ + ac
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bK+bJ))))
	ad = dl<<(uint(ac)%32) | ac
	L = bK
	goto aM
aN:
	m.StepsLeft = b - 1
	dn = Fn10936(m, ad)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		e = c
		f = ad
		g = y
		h = p
		i = L
		j = z
		k = C
		l = D
		n = E
		o = 2
		goto a
	}
	ae = dn
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn6181(m, y)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		e = c
		f = ae
		g = y
		h = p
		i = L
		j = z
		k = C
		l = D
		n = E
		o = 3
		goto a
	}
	goto aQ
aR:
	ds = *(*int32)(unsafe.Add(a, uint32(E)))
	if ds != 0 {
		bZ = c
		aY = ae
		aZ = y
		a0 = p
		a1 = L
		a2 = z
		a3 = C
		a4 = D
		a5 = E
		goto ag
	}
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = aI
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	bL = base.B2i32(aI < af)
	if aI < af {
		aH = af
		bI = bL
		goto aK
	}
	bM = af
	bN = bL
	goto aS
I:
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	bP = base.B2i32(bO < 0)
	if bO < 0 {
		a6 = c
		a7 = bP
		a8 = y
		a9 = p
		ba = N
		bb = z
		bc = C
		bd = D
		be = E
		goto am
	}
	aK = bP
	goto J
K:
	m.StepsLeft = b - 1
	dv = Fn6200(m, y)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		e = c
		f = aK
		g = y
		h = p
		i = N
		j = z
		k = C
		l = D
		n = E
		o = 4
		goto a
	}
	ag = dv
	goto L
M:
	bQ = base.B2i32(0 <= ag)
	if 0 <= ag {
		bE = bQ
		bF = N
		goto B
	}
	bR = bQ
	goto N
O:
	m.StepsLeft = b
	return c
P:
	m.StepsLeft = b - 1
	Fn5100(m, c)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		e = c
		f = O
		g = P
		h = Q
		i = R
		j = S
		k = T
		l = U
		n = V
		o = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dD = *(*int32)(unsafe.Add(a, _consts[72]))
	ah = dD
	goto U
V:
	m.StepsLeft = b - 1
	Fn4959(m, ah, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		e = ah
		f = aL
		g = aM
		h = aN
		i = aO
		j = aP
		k = aQ
		l = aR
		n = aS
		o = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	aU = 0
	dI = m.G1
	if dI == 2 {
		goto aT
	}
	bT = aU
	bU = aU
aU:
	dP = m.G1
	if dP == 2 {
		goto aV
	}
	bV = aU
aW:
	dW = m.G1
	if dW == 0 {
		goto aX
	}
	aW = bT
	aX = bU
aY:
	dY = m.G1
	bX = 0
	if base.B2i32(dY == bX)|base.B2i32(bV == bX) != 0 {
		goto aZ
	}
a0:
	d0 = m.G1
	if d0 == 0 {
		goto a1
	}
d:
	ea = m.G1
	if ea == 1 {
		e = aT
		f = ai
		g = aj
		h = ak
		i = al
		j = am
		k = an
		l = ao
		n = ap
		o = 7
		goto a
	}
	goto aa
aT:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 8
	dM = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(bS)))
	dO = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bT = dO
	bU = dN
	goto aU
a2:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aX
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = aW
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	goto d
aV:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bV = dV
	goto aW
aX:
	dX = m.G0
	aV = dX - 16
	m.G0 = aV
	m.StepsLeft = b - 1
	bW = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bW
	aW = bW
	aX = aV
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn10059(m, aW)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto a2
	}
	goto a0
a1:
	m.G0 = aX + 16
	goto d
ab:
	ec = *(*int32)(unsafe.Add(a, _consts[72]))
	aq = ec
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4959(m, aq, 19360624, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		e = aq
		f = ai
		g = aj
		h = ak
		i = al
		j = am
		k = an
		l = ao
		n = ap
		o = 8
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	eh = *(*int32)(unsafe.Add(a, _consts[72]))
	ar = eh
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4959(m, ar, 16924095, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		e = ar
		f = aY
		g = aZ
		h = a0
		i = a1
		j = a2
		k = a3
		l = a4
		n = a5
		o = 9
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bf = 0
	em = m.G1
	if em == 2 {
		goto a3
	}
	b1 = bf
	b2 = bf
a4:
	et = m.G1
	if et == 2 {
		goto a5
	}
	b3 = bf
a6:
	eA = m.G1
	if eA == 0 {
		goto a7
	}
	bh = b1
	bi = b2
a8:
	eC = m.G1
	b5 = 0
	if base.B2i32(eC == b5)|base.B2i32(b3 == b5) != 0 {
		goto a9
	}
ba:
	eE = m.G1
	if eE == 0 {
		goto bb
	}
e:
	eO = m.G1
	if eO == 1 {
		e = a6
		f = a7
		g = a8
		h = a9
		i = ba
		j = bb
		k = bc
		l = bd
		n = be
		o = 10
		goto a
	}
	goto ao
a3:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 8
	eq = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(b0)))
	es = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	b1 = es
	b2 = er
	goto a4
bc:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = bi
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = bh
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 8
	goto e
a5:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	b3 = ez
	goto a6
a7:
	eB = m.G0
	bg = eB - 16
	m.G0 = bg
	m.StepsLeft = b - 1
	b4 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = b4
	bh = b4
	bi = bg
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn10059(m, bh)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto bc
	}
	goto ba
bb:
	m.G0 = bi + 16
	goto e
ap:
	eQ = *(*int32)(unsafe.Add(a, _consts[72]))
	bj = eQ
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4959(m, bj, 19360624, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		e = bj
		f = a7
		g = a8
		h = a9
		i = ba
		j = bb
		k = bc
		l = bd
		n = be
		o = 11
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cc, cd, ce, cf, cg, k, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, y, e, c, z, au, ba, bb, bc, bd, av, cr, cs, ct, cu, cv int32
	var cw, cx, h, cy, cz, be, bf, bg, f, A, Z, aw, cA, cB, aa, B int32
	var cC, G, cD, ab, ax, cE, bh, ay, cF, cG, cH, cI, cJ, bi, cK, cL int32
	var ac, bj, cM, cN, cO, cP, cQ, cR, cS, bk, cT, bl, C, bm, cU, cV int32
	var cW, bn, cX, cY, az, cZ, bo, c0, c1, c2, c3, c4, c5, c6, bp, c7 int32
	var c8, c9, bq, da, br, db, bs, bt, aA, aB, dc, N, ad, ae, dd, bu int32
	var de, df, dg, dh, di, aC, dj, dk, dl, af, aD, aE, dm, dn, do, dp int32
	var dq, dr, ds, aF, dt, bv, du, dv, aG, dw, bw, dx, dy, bx, by, dz int32
	var dA, dB, dC, dD, dE, aH, dF, dG, dH, bz, dI, dJ, O, w, g, dK int32
	var aI, dL, dM, dN, dO, dP, ag, dQ, dR, dS, dT, ah, ai, bA, bB, dU int32
	var dV, dW, dX, dY, dZ, d0, aJ, d1, d2, aK, D, aL, d3, bC, bD, bE int32
	var d4, d5, aM, d6, aN, d7, d8, aj, ak, d9, ea, aO, eb, bF, ec, ed int32
	var ee, bG, aP, ef, bH, bI, bJ, eg, eh, ei, ej, ek, el, al, em, en int32
	var eo, bK, ep, i, eq, er, es, H, et, am, bL, aQ, P, eu, ev, ew int32
	var aR, ex, an, d, ey, ez, bM, j, x, eA, eB, eC, Q, eD, aS, bN int32
	var eE, eF, eG, eH, eI, I, eJ, eK, eL, eM, eN, eO, aT, aU, aV, aW int32
	var R, bO, eP, eQ, eR, eS, eT, eU, eV, bP, eW, eX, aX, aY, eY, bQ int32
	var eZ, e0, bR, e1, e2, e3, e4, e5, e6, e7, J, e8, e9, fa, bS, fb int32
	var aZ, fc, bT, bU, fd, fe, ao, ap, ff, fg, fh, bV, bW, aq, fi, E int32
	var fj, a0, fk, fl, ar, fm, fn, fo, bX, fp, K, a1, fq, bY, a2, a3 int32
	var a4, fr, as, fs, ft, fu, fv, fw, a5, fx, fy, fz, at, a6, bZ, fA int32
	var fB, fC, fD, fE, fF, fG, b0, fH, fI, a7, fJ, b1, b2, fK, fL, b3 int32
	var fM, fN, fO, fP, fQ, fR, fS, a8, fT, fU, fV, b4, fW, b5, L, S int32
	var fX, T, U, V, W, X, Y, fY, b6, fZ, f0, f1, f2, f3, f4, f5 int32
	var b7, f6, f7, f8, f9, ga, gb, gc, b8, gd, ge, a9, gf, b9, ca, gg int32
	var gh, gi, gj, gk, gl, gm, cb, gn, gp, gq, gr, gs, gt, gu, l, n int32
	var o, p, q, r, s, t, u, gv, gw, gx, gy, gz, gA, v, gB, gC int32
	var gD int32
	F = 0
	cc = m.G1
	if cc == 2 {
		goto o
	}
	y = l0
	e = l1
	c = l2
	z = l3
	au = l4
	ba = F
	bb = F
	bc = F
	bd = F
	av = F
p:
	cr = m.G1
	if cr == 2 {
		goto q
	}
	h = F
r:
	cy = m.G1
	if cy == 0 {
		goto s
	}
	f = ba
	A = bb
	Z = bc
	aw = bd
t:
	cA = m.G1
	if cA == 0 {
		goto u
	}
	aa = Z
	B = av
v:
	cC = m.G1
	if cC == 0 {
		goto w
	}
	ab = A
	ax = aa
x:
	cE = m.G1
	bh = 0
	if base.B2i32(cE == bh)|base.B2i32(h == bh) != 0 {
		goto y
	}
	br = ab
z:
	db = m.G1
	if db == 0 {
		goto A
	}
	aA = br
	aB = ax
B:
	dc = m.G1
	if dc == 0 {
		goto C
	}
	N = aA
	ad = aB
	ae = B
e:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(h == 1) != 0 {
		goto D
	}
E:
	dJ = m.G1
	if dJ == 0 {
		goto F
	}
	O = N
	w = ad
	g = ae
d:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	i = O
H:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	H = z
J:
	et = m.G1
	if et == 0 {
		goto K
	}
	aQ = y
	P = f
L:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	aR = aQ
N:
	ex = m.G1
	if ex == 0 {
		T = aR
		U = e
		V = c
		W = H
		X = P
		Y = w
		goto b
	}
	an = aR
	d = P
O:
	ey = m.G1
	if ey == 0 {
		goto P
	}
	j = H
	x = w
Q:
	eA = m.G1
	if eA == 0 {
		goto R
	}
	Q = an
S:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(h == 5) != 0 {
		goto T
	}
	aZ = e
U:
	fc = m.G1
	if fc == 0 {
		bW = Q
		aq = aZ
		goto V
	}
	bT = Q
	bU = aZ
W:
	fd = m.G1
	if fd == 0 {
		goto X
	}
	ao = bT
	ap = bU
Y:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(h == 6) != 0 {
		goto Z
	}
	bV = ap
aa:
	bW = ao
	aq = bV
V:
	fi = m.G1
	if fi != 0 {
		goto ab
	}
	E = base.B2i32(aq != 2)
ac:
	fj = m.G1
	if fj == 0 {
		goto ad
	}
	ar = aq
ae:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
ag:
	fo = m.G1
	if fo == 0 {
		goto ah
	}
	a3 = ar
	a4 = c
ai:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(h == 8) != 0 {
		goto aj
	}
	b5 = a3
ak:
	L = b5
	S = a4
c:
	fX = m.G1
	if fX == 0 {
		goto al
	}
	T = E
	U = L
	V = S
	W = j
	X = d
	Y = x
b:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(h == 9) != 0 {
		goto am
	}
an:
	gu = m.G1
	if gu == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 40
	cg = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	ci = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+28))
	co = *(*int32)(unsafe.Add(a, uint32(k)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	y = ch
	e = cq
	c = ci
	z = cj
	au = ck
	ba = cl
	bb = cm
	bc = cn
	bd = co
	av = cp
	goto p
a:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = u
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = t
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 40
	m.StepsLeft = b
	return 0
q:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	h = cx
	goto r
s:
	cz = m.G0
	be = cz - 32
	m.G0 = be
	bf = base.B2i32(z != 2)
	bg = y - bf
	f = be
	A = bg
	Z = base.B2i32(bg <= 0)
	aw = bf
	goto t
u:
	if Z != 0 {
		N = A
		ad = Z
		ae = av
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = base.B2i32(A == 1)
	B = cB
	goto v
w:
	if aa != 0 {
		aA = A
		aB = aa
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = G
	if A != 2 {
		N = A
		ad = G
		ae = B
		goto e
	}
	cD = base.B2i32(G == 2)
	if G == 2 {
		O = cD
		w = G
		g = B
		goto d
	}
	ab = f + 28
	ax = G
	goto x
y:
	ay = 0
	cF = m.G1
	if cF == 2 {
		goto ap
	}
	ac = ab
	bj = ay
aq:
	cM = m.G1
	if cM == 2 {
		goto ar
	}
	bk = ay
as:
	cT = m.G1
	if cT == 0 {
		goto at
	}
	C = bj
	bm = ay
au:
	cU = m.G1
	if cU == 0 {
		goto av
	}
aw:
	cW = m.G1
	bn = 0
	if base.B2i32(cW == bn)|base.B2i32(bk == bn) != 0 {
		goto ax
	}
	az = C
ay:
	cZ = m.G1
	if cZ == 0 {
		goto az
	}
aA:
	bo = az
aB:
	c0 = m.G1
	if c0 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	da = m.G1
	if da == 1 {
		l = y
		n = e
		o = c
		p = z
		q = f
		r = ab
		s = ax
		t = B
		u = 0
		goto a
	}
	br = bq
	goto z
ap:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(bi)))
	cL = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ac = cK
	bj = cL
	goto aq
aD:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ac
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = C
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	bq = 0
	goto f
ar:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	bk = cS
	goto as
at:
	bl = *(*int32)(unsafe.Add(a, uint32(ac)))
	C = bl
	bm = base.B2i32(bl == 0)
	goto au
av:
	if bm != 0 {
		goto g
	}
	if C&3 != 0 {
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	if cV&31 == 5 {
		bo = C
		goto aB
	}
g:
	goto aw
ax:
	m.StepsLeft = b - 1
	cX = Fn7537(m, C, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aD
	}
	az = cX
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(ac))) = az
	goto aA
aC:
	bq = bo
	goto f
A:
	bs = e + 4
	bt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	O = bs
	w = bt
	g = B
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 2
	O = aA
	w = aB
	g = B
	goto d
D:
	bu = 2
	de = m.G1
	if de == bu {
		goto aE
	}
	af = N
	aD = 1
	aE = bu
aF:
	dm = m.G1
	if dm == 2 {
		goto aG
	}
	aF = 0
aH:
	dt = m.G1
	bv = 0
	if base.B2i32(dt == bv)|base.B2i32(aF == bv) != 0 {
		goto aI
	}
	aG = af
aJ:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(aF == 1) != 0 {
		goto aK
	}
aL:
	dy = m.G1
	if dy == 0 {
		goto aM
	}
aN:
	bz = 1
	dI = m.G1
	if dI == bz {
		l = y
		n = e
		o = c
		p = z
		q = f
		r = N
		s = ad
		t = ae
		u = bz
		goto a
	}
	goto E
aE:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 12
	di = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(aC)))
	dk = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	af = dj
	aD = dk
	aE = dl
	goto aF
h:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = by
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bx
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aE
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	goto aN
aG:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	aF = ds
	goto aH
aI:
	m.StepsLeft = b - 1
	du = Fn10703(m, af, aD, aE)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		bx = af
		by = 0
		goto h
	}
	aG = du
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5130(m, aG)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dx = m.G1
	if dx == bw {
		bx = aG
		by = bw
		goto h
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aI = 0
	dL = m.G1
	if dL == 2 {
		goto aO
	}
	ah = z
	ai = 1
	bA = aI
	bB = aI
aP:
	dU = m.G1
	if dU == 2 {
		goto aQ
	}
	aJ = aI
aR:
	d1 = m.G1
	if d1 == 0 {
		goto aS
	}
	D = bA
	aL = bB
aT:
	d3 = m.G1
	bC = 0
	if base.B2i32(d3 == bC)|base.B2i32(aJ == bC) != 0 {
		goto aU
	}
	aM = ah
aV:
	d6 = m.G1
	if d6 != 0 {
		goto aW
	}
	aN = base.B2i32(aM == 0)
aX:
	d7 = m.G1
	if d7 == 0 {
		goto aY
	}
	aj = aN
	ak = ai
aZ:
	d9 = m.G1
	if d9 == 0 {
		goto a0
	}
	aO = aj
a1:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aJ == 1) != 0 {
		goto a2
	}
a3:
	ed = m.G1
	if ed == 0 {
		goto a4
	}
a5:
	ee = m.G1
	if ee != 0 {
		goto a6
	}
	bG = 0
a7:
	aP = bG
i:
	ef = m.G1
	if ef == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ep = m.G1
	if ep == 1 {
		l = y
		n = e
		o = c
		p = z
		q = f
		r = O
		s = w
		t = g
		u = 2
		goto a
	}
	i = bK
	goto H
aO:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 16
	dP = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	dR = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = dQ
	ai = dT
	bA = dR
	bB = dS
	goto aP
k:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bJ
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bH
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aL
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 16
	bK = 0
	goto j
aQ:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aJ = d0
	goto aR
aS:
	d2 = m.G0
	aK = d2 - 16
	m.G0 = aK
	D = aK
	aL = aK + 12
	goto aT
aU:
	bD = 0
	bE = 1
	m.StepsLeft = b - 1
	d4 = Fn4375(m, ah, 19368772, bD, bE, aL)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == bE {
		bH = ah
		bI = ai
		bJ = bD
		goto k
	}
	aM = d4
	goto aV
aW:
	aN = aM
	goto aX
aY:
	if aN != 0 {
		aP = ai
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aj = d8
	ak = 1
	goto aZ
a0:
	switch aj {
	case 0:
		goto a5
	default:
	case 6:
		aP = ak
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 16839219
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aj
	ea = *(*int32)(unsafe.Add(a, _consts[16]))
	aO = ea
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn4959(m, aO, 19368736, D)
	a = m.M
	b = m.StepsLeft
	bF = 1
	ec = m.G1
	if ec == bF {
		bH = aO
		bI = ak
		bJ = bF
		goto k
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	bG = ak
	goto a7
a8:
	m.G0 = D + 16
	bK = aP
	goto j
I:
	m.StepsLeft = b - 1
	er = Fn6273(m, c)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		l = y
		n = e
		o = c
		p = z
		q = f
		r = i
		s = w
		t = g
		u = 3
		goto a
	}
	H = er
	goto J
K:
	if H != 0 {
		an = y
		d = f
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bL = base.B2i32(am == 2)
	if am == 2 {
		T = bL
		U = e
		V = c
		W = H
		X = am
		Y = w
		goto b
	}
	aQ = bL
	P = am
	goto L
M:
	m.StepsLeft = b - 1
	ev = Fn9391(m, P, 0)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		l = aQ
		n = e
		o = c
		p = H
		q = P
		r = i
		s = w
		t = g
		u = 4
		goto a
	}
	aR = ev
	goto N
P:
	ez = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(ez+4)))
	j = bM
	x = base.B2i32(bM == 0)
	goto Q
R:
	if x != 0 {
		goto l
	}
	if j&3 != 0 {
		goto l
	}
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	if eB&31 == 11 {
		bT = an
		bU = e
		goto W
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	eC = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(d))) = eC
	Q = d + 12
	goto S
T:
	aS = 0
	bN = 2
	eE = m.G1
	if eE == bN {
		goto a9
	}
	aT = 3226
	aU = Q
	aV = aS
	aW = bN
	R = d
	bO = aS
ba:
	eP = m.G1
	if eP == 2 {
		goto bb
	}
	bP = aS
bc:
	eW = m.G1
	if eW == 0 {
		goto bd
	}
	aY = bO
be:
	eY = m.G1
	bQ = 0
	if base.B2i32(eY == bQ)|base.B2i32(bP == bQ) != 0 {
		goto bf
	}
	bR = R
bg:
	e1 = m.G1
	if e1 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fb = m.G1
	if fb == 1 {
		l = Q
		n = e
		o = c
		p = j
		q = d
		r = i
		s = x
		t = g
		u = 5
		goto a
	}
	aZ = bS
	goto U
a9:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 24
	eI = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(I)))
	eK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(I)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(I)+20))
	aT = eJ
	aU = eK
	aV = eL
	aW = eM
	R = eN
	bO = eO
	goto ba
bi:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aT
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = aY
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 24
	bS = 0
	goto m
bb:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bP = eV
	goto bc
bd:
	eX = m.G0
	aX = eX - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = R
	aY = aX
	goto be
bf:
	m.StepsLeft = b - 1
	eZ = Fn5170(m, aT, aU, aV, aW, R)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto bi
	}
	bR = eZ
	goto bg
bh:
	m.G0 = aY + 16
	bS = bR
	goto m
X:
	fe = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ao = fe
	ap = base.B2i32(i == 0)
	goto Y
Z:
	m.StepsLeft = b - 1
	fg = Fn6450(m, j, g, ao, ap, au)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		l = ao
		n = ap
		o = c
		p = j
		q = d
		r = i
		s = x
		t = g
		u = 6
		goto a
	}
	bV = fg
	goto aa
ab:
	E = bW
	goto ac
ad:
	if E != 0 {
		L = aq
		S = c
		goto c
	}
	a0 = c + 20
	fk = *(*int32)(unsafe.Add(a, uint32(a0)))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(fk+41))))
	if fl != 255 {
		ar = a0
		goto ae
	}
	if i != 0 {
		T = E
		U = a0
		V = c
		W = j
		X = d
		Y = x
		goto b
	}
	L = 2
	S = c
	goto c
af:
	m.StepsLeft = b - 1
	Fn6276(m, c)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		l = E
		n = ar
		o = c
		p = j
		q = d
		r = i
		s = x
		t = g
		u = 7
		goto a
	}
	goto ag
ah:
	bX = *(*int32)(unsafe.Add(a, uint32(ar)))
	fp = 1
	*(*uint8)(unsafe.Add(a, uint32(bX+41))) = uint8(fp)
	K = *(*int32)(unsafe.Add(a, uint32(bX+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a1&8192 != 0 {
		goto bj
	}
	fq = *(*int32)(unsafe.Add(a, uint32(K+12)))
	bY = fq
bk:
	if bY == 0 {
		goto bl
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if a2 != 2 {
		L = a2
		S = K
		goto c
	}
	a3 = a2
	a4 = K
	goto ai
bj:
	bY = int32(uint32(a1)>>15) & 127
	goto bk
bl:
	if i != 0 {
		T = E
		U = a1
		V = K
		W = j
		X = d
		Y = x
		goto b
	}
	L = 2
	S = K
	goto c
aj:
	as = 0
	fs = m.G1
	if fs == 2 {
		goto bm
	}
	at = as
	a6 = as
	bZ = as
bn:
	fA = m.G1
	if fA == 2 {
		goto bo
	}
	b0 = as
bp:
	fH = m.G1
	if fH == 0 {
		goto bq
	}
	a7 = bZ
br:
	fJ = m.G1
	b1 = 0
	if base.B2i32(fJ == b1)|base.B2i32(b0 == b1) != 0 {
		goto bs
	}
	b3 = at
bt:
	fM = m.G1
	if fM == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fW = m.G1
	if fW == 1 {
		l = E
		n = a3
		o = a4
		p = j
		q = d
		r = i
		s = x
		t = g
		u = 8
		goto a
	}
	b5 = b4
	goto ak
bm:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 12
	fw = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(a5)))
	fy = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	at = fx
	a6 = fy
	bZ = fz
	goto bn
bv:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = b2
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = at
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a7
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 12
	b4 = 0
	goto n
bo:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	b0 = fG
	goto bp
bq:
	fI = *(*int32)(unsafe.Add(a, _consts[20]))
	a7 = fI
	goto br
bs:
	b2 = 0
	m.StepsLeft = b - 1
	fK = Fn9419(m, a7, at, a6, b2)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		goto bv
	}
	b3 = fK
	goto bt
bu:
	b4 = b3
	goto n
al:
	m.G0 = d + 32
	m.StepsLeft = b
	return L
am:
	b6 = 0
	fZ = m.G1
	if fZ == 2 {
		goto bw
	}
	b7 = b6
bx:
	f6 = m.G1
	if f6 == 2 {
		goto by
	}
	b8 = b6
bz:
	gd = m.G1
	if gd == 0 {
		goto bA
	}
	a9 = b7
bB:
	gf = m.G1
	b9 = 0
	if base.B2i32(gf == b9)|base.B2i32(b8 == b9) != 0 {
		goto bC
	}
bD:
	gh = m.G1
	if gh == 0 {
		goto bE
	}
bF:
	gt = m.G1
	if gt == 1 {
		l = T
		n = U
		o = V
		p = W
		q = X
		r = i
		s = Y
		t = g
		u = 9
		goto a
	}
	goto an
bw:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	b7 = f5
	goto bx
bG:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = ca
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	cb = 4
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + cb
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = a9
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + cb
	goto bF
by:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	b8 = gc
	goto bz
bA:
	ge = *(*int32)(unsafe.Add(a, _consts[75]))
	a9 = ge
	goto bB
bC:
	ca = 0
	m.StepsLeft = b - 1
	Fn4959(m, a9, 16903252, ca)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto bG
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, cz, cA, cB, cC, cD, t, cE, cF, cG, cH, cI, cJ, r, s, n int32
	var bo, bp, R, cK, cL, cM, cN, cO, cP, cQ, f, cR, cS, bq, c, z int32
	var cT, br, cU, bs, cV, cW, e, cX, cY, S, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, T, c7, c8, c9, da, db, dc, dd, de, bt, df, dg, bu, dh int32
	var di, dj, dk, dl, dm, bv, dn, do, dp, dq, dr, bw, bx, ds, d, dt int32
	var by, du, dv, bz, bA, bB, A, B, dw, bC, dx, U, dy, dz, dA, dB int32
	var dC, V, dD, dE, dF, dG, az, bD, bE, bF, dH, dI, dJ, dK, dL, dM int32
	var dN, aA, dO, dP, aB, aC, dQ, bG, aD, bH, bI, bJ, dR, bK, C, aE int32
	var D, W, aF, X, dS, dT, bL, dU, dV, dW, bM, bN, aG, Y, aH, dX int32
	var Z, aI, aJ, dY, bO, dZ, d0, bP, d1, bQ, aK, d2, aL, bR, d3, bS int32
	var aa, d4, bT, bU, bV, bW, d5, d6, d7, d8, d9, ea, ab, eb, ec, ed int32
	var E, ee, ac, ef, ad, F, eg, eh, ei, ae, ej, ek, af, ag, el, em int32
	var en, bX, eo, ep, eq, G, H, ah, er, es, et, aM, eu, aN, aO, q int32
	var ev, ew, ex, p, ey, bY, ez, eA, aP, aQ, eB, eC, eD, bZ, eE, u int32
	var eF, ai, eG, eH, eI, eJ, eK, aj, eL, eM, eN, eO, o, I, b0, J int32
	var eP, eQ, eR, eS, eT, eU, eV, K, eW, v, eX, eY, b1, b2, aR, ak int32
	var L, eZ, al, aS, aT, e0, b3, e1, e2, b4, e3, b5, b6, e4, b7, am int32
	var aU, e5, e6, b8, e7, an, e8, aV, aW, N, O, P, e9, fa, fb, b9 int32
	var ca, cb, fc, fd, aX, fe, ff, fg, ao, ap, aq, ar, as, fh, fi, fj int32
	var fk, fl, fm, at, fn, fo, fp, cc, fq, au, fr, aY, fs, ft, fu, fv int32
	var fw, w, fx, fy, fz, fA, fB, fC, aZ, a0, a1, av, cd, ce, fD, fE int32
	var fF, fG, fH, fI, fJ, cf, fK, fL, a2, cg, a3, a4, fM, ch, fN, fO int32
	var ci, fP, fQ, fR, fS, fT, fU, fV, x, fW, fX, fY, cj, fZ, a5, f0 int32
	var f1, f2, f3, f4, f5, ck, f6, f7, a6, a7, f8, f9, ga, gb, gc, gd int32
	var ge, gf, cl, gg, gh, gi, gj, gk, gl, gm, cm, gn, gp, gq, gr, cn int32
	var co, a8, gs, aw, a9, ba, bb, bc, gt, gu, gv, gw, gx, gy, bd, gz int32
	var gA, gB, ax, be, bf, gC, gD, gE, gF, gG, gH, gI, bg, gJ, cp, gK int32
	var gL, bh, gM, cq, gN, gO, cr, cs, gP, gQ, gR, gS, gT, gU, bi, gV int32
	var gW, gX, gY, gZ, ct, bj, bk, bl, bm, g0, g1, ay, g2, g3, g4, cu int32
	var cv, cw, cx, cy, g5, g6, bn, g7, g8, g9, g, h, i, j, k, l int32
	var ha, hb, hc, hd, he, hf, y, hg, hh, hi int32
	Q = 0
	cz = m.G1
	if cz == 2 {
		goto l
	}
	r = l0
	s = l1
	n = l2
	bo = Q
	bp = Q
	R = Q
m:
	cK = m.G1
	if cK == 2 {
		goto n
	}
	f = Q
o:
	cR = m.G1
	if cR == 0 {
		goto p
	}
	c = bo
	z = bp
q:
	cT = m.G1
	if z != 0 {
		goto r
	}
	br = 1
s:
	if br != 0 {
		goto t
	}
	aw = r
	a9 = s
	ba = n
	bb = z
	bc = R
u:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(f == 11) != 0 {
		goto v
	}
w:
	gZ = m.G1
	if gZ == 0 {
		goto x
	}
	ct = aw
	bj = a9
	bk = ba
	bl = bb
	bm = bc
y:
	g0 = m.G1
	if g0 == 0 {
		goto z
	}
	ay = ct
A:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(f == 12) != 0 {
		goto B
	}
C:
	g4 = m.G1
	if g4 == 0 {
		goto D
	}
	cu = ay
	cv = bj
	cw = bk
	cx = bl
	cy = bm
E:
	g5 = m.G1
	if g5 == 0 {
		goto F
	}
	bn = cu
G:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 13) != 0 {
		goto H
	}
I:
	g9 = m.G1
	if g9 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 24
	cD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	r = cE
	s = cJ
	n = cF
	bo = cG
	bp = cH
	R = cI
	goto m
a:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = l
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = k
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 24
	m.StepsLeft = b
	return 0
n:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	f = cQ
	goto o
p:
	cS = m.G0
	bq = cS - 48
	m.G0 = bq
	c = bq
	z = base.B2i32(uint32(r-5) <= 4294967291)
	goto q
r:
	br = cT
	goto s
t:
	cU = m.G1
	bs = 0
	if base.B2i32(cU == bs)|base.B2i32(f == bs) != 0 {
		goto K
	}
	e = R
L:
	cX = m.G1
	if cX == 0 {
		goto M
	}
	S = z
N:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 1) != 0 {
		goto O
	}
	d = S
P:
	dt = m.G1
	if dt == 0 {
		goto Q
	}
	A = r
	B = s
R:
	dw = m.G1
	if A != 0 {
		goto S
	}
	bC = 1
T:
	if bC != 0 {
		goto U
	}
	aN = A
	aO = B
	q = n
V:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
	p = aN
X:
	ey = m.G1
	if ey == 0 {
		goto Y
	}
	aQ = aO
Z:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
	bZ = aQ
ab:
	eE = m.G1
	if eE == 0 {
		goto ac
	}
	u = bZ
ad:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 8) != 0 {
		goto ae
	}
	au = q
af:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(f == 9) != 0 {
		goto ag
	}
	a5 = au
ah:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(f == 10) != 0 {
		goto ai
	}
aj:
	cn = p
	co = u
	a8 = a5
ak:
	gs = m.G1
	if gs == 0 {
		goto al
	}
	aw = cn
	a9 = co
	ba = a8
	bb = d
	bc = e
	goto u
K:
	m.StepsLeft = b - 1
	cV = Fn6526(m, n)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		g = r
		h = s
		i = n
		j = z
		k = R
		l = 0
		goto a
	}
	e = cV
	goto L
M:
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	S = cY
	goto N
O:
	c0 = m.G1
	if c0 == 2 {
		goto am
	}
	T = S
an:
	c7 = m.G1
	c8 = m.G1
	if c8 == 2 {
		goto ao
	}
	bt = 0
ap:
	if base.B2i32(c7 == 0)|base.B2i32(bt == 0) != 0 {
		goto aq
	}
	bu = T
ar:
	dh = m.G1
	if dh == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bx = 1
	ds = m.G1
	if ds == bx {
		g = r
		h = s
		i = n
		j = S
		k = e
		l = bx
		goto a
	}
	d = bw
	goto P
am:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	T = c6
	goto an
at:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bv = 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + bv
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = T
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + bv
	bw = 0
	goto f
ao:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bt = de
	goto ap
aq:
	m.StepsLeft = b - 1
	df = Fn7537(m, T, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto at
	}
	bu = df
	goto ar
as:
	bw = bu
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	by = d + 16
	du = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if du&32 != 0 {
		goto au
	}
	bz = by
av:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bz
	bA = s + 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r - 1
	bB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bB
	A = base.B2i32(1048575 < uint32(bB))
	B = bA
	goto R
au:
	dv = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = dv
	goto av
S:
	bC = dw
	goto T
U:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 2) != 0 {
		goto aw
	}
	ac = A
ax:
	ef = m.G1
	if ef == 0 {
		goto ay
	}
	ad = ac
	F = B
az:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 3) != 0 {
		goto aA
	}
	ae = ad
aB:
	ej = m.G1
	if ej == 0 {
		goto aC
	}
	af = ae
	ag = F
aD:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 4) != 0 {
		goto aE
	}
	bX = af
aF:
	eo = m.G1
	if eo == 0 {
		goto aG
	}
	G = bX
	H = ag
	ah = n
aH:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 5) != 0 {
		goto aI
	}
	aM = ah
aJ:
	eu = m.G1
	if eu == 0 {
		cn = G
		co = H
		a8 = aM
		goto ak
	}
	aN = G
	aO = H
	q = aM
	goto V
aw:
	U = 0
	dy = m.G1
	if dy == 2 {
		goto aK
	}
	az = e
	bD = U
	bE = U
	bF = U
aL:
	dH = m.G1
	if dH == 2 {
		goto aM
	}
	aA = U
aN:
	dO = m.G1
	if dO == 0 {
		goto aO
	}
	aB = bD
	aC = bF
aP:
	dQ = m.G1
	if aC != 0 {
		goto aQ
	}
	bG = 1
aR:
	if bG == 0 {
		aa = aB
		goto d
	}
	aD = az
	bH = aB
	bI = bE
	bJ = aC
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = m.G1
	if dR == 0 {
		goto aT
	}
	D = aD
	W = bH
	aF = bI
	X = bJ
aU:
	dS = m.G1
	if dS == 0 {
		goto aV
	}
aW:
	dT = m.G1
	bL = 0
	if base.B2i32(dT == bL)|base.B2i32(aA == bL) != 0 {
		goto aX
	}
aY:
	dV = m.G1
	if dV == 0 {
		goto aZ
	}
a0:
	dW = m.G1
	if dW == 0 {
		goto a1
	}
	aG = W
	Y = aF
	aH = X
a2:
	dX = m.G1
	if dX == 0 {
		goto a3
	}
	aJ = aG
a4:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aA == 1) != 0 {
		goto a5
	}
a6:
	d0 = m.G1
	if d0 == 0 {
		goto a7
	}
	bP = aJ
a8:
	d1 = m.G1
	if d1 == 0 {
		goto a9
	}
	bS = bP
ba:
	aa = bS
d:
	d4 = m.G1
	if d4 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ee = m.G1
	if ee == 1 {
		g = A
		h = B
		i = n
		j = d
		k = e
		l = 2
		goto a
	}
	ac = E
	goto ax
aK:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(V)))
	dE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	az = dD
	bD = dE
	bE = dG
	bF = dF
	goto aL
g:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bW
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = D
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bU
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	E = 0
	goto b
aM:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aA = dN
	goto aN
aO:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(az+8))))
	aB = 1
	aC = dP & 128
	goto aP
aQ:
	bG = dQ
	goto aR
aT:
	bK = 0
	C = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	if C == 2 {
		aa = bK
		goto d
	}
	if C == 0 {
		goto bc
	}
	if C&3 != 0 {
		goto bd
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if aE&2048 != 0 {
		goto be
	}
	D = C
	W = bK
	aF = aE
	X = aE&31 - 5
	goto aU
bc:
	E = 1
	goto b
bd:
	E = 1
	goto b
be:
	E = 1
	goto b
aV:
	switch X {
	case 0:
		aa = W
		goto d
	default:
	case 7:
		goto a0
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5000(m, D, 16829921)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		bT = W
		bU = aF
		bV = X
		bW = 0
		goto g
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	bM = *(*int32)(unsafe.Add(a, uint32(D+16)))
	bN = bM & -2
	aG = bN
	Y = bM
	aH = bN
	goto a2
a3:
	Z = aG
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 19360848 {
		bP = Z
		goto a8
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if aI != 0 {
		Z = aI
		goto bf
	}
	aJ = aI
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4999(m, aH, 19360848)
	a = m.M
	b = m.StepsLeft
	bO = 1
	dZ = m.G1
	if dZ == bO {
		bT = aJ
		bU = Y
		bV = aH
		bW = bO
		goto g
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	bQ = D + 20
	aK = 1
	if Y&aK == 0 {
		goto bg
	}
	aL = bQ
bh:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aL+8))))
	d3 = base.B2i32(bR&128 == 0)
	if bR&128 == 0 {
		aD = aL
		bH = aK
		bI = Y
		bJ = d3
		goto aS
	}
	bS = aK
	goto ba
bg:
	d2 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aL = d2
	goto bh
bb:
	E = aa
	goto b
ay:
	if ac != 0 {
		ct = ac
		bj = B
		bk = n
		bl = d
		bm = e
		goto y
	}
	ad = c + 36
	F = c + 32
	goto az
aA:
	m.StepsLeft = b - 1
	eh = Fn6516(m, e, ad, F)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		g = ad
		h = F
		i = n
		j = d
		k = e
		l = 3
		goto a
	}
	ae = eh
	goto aB
aC:
	ek = base.B2i32(ae == 0)
	if ae == 0 {
		cu = ek
		cv = F
		cw = n
		cx = d
		cy = e
		goto E
	}
	af = c + 36
	ag = c + 32
	goto aD
aE:
	m.StepsLeft = b - 1
	em = Fn6516(m, e, af, ag)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		g = af
		h = ag
		i = n
		j = d
		k = e
		l = 4
		goto a
	}
	bX = em
	goto aF
aG:
	ep = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = eq
	H = ep
	ah = c + 8
	goto aH
aI:
	m.StepsLeft = b - 1
	es = Fn6606(m, G, H, ah)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		g = G
		h = H
		i = ah
		j = d
		k = e
		l = 5
		goto a
	}
	aM = es
	goto aJ
W:
	m.StepsLeft = b - 1
	ew = Fn9445(m, d)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		g = aN
		h = aO
		i = q
		j = d
		k = e
		l = 6
		goto a
	}
	p = ew
	goto X
Y:
	bY = p + 16
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if ez&32 != 0 {
		goto bi
	}
	aP = bY
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aP
	aQ = aP
	goto Z
bi:
	eA = *(*int32)(unsafe.Add(a, uint32(bY)))
	aP = eA
	goto bj
aa:
	m.StepsLeft = b - 1
	eC = Fn6526(m, q)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		g = p
		h = aQ
		i = q
		j = d
		k = e
		l = 7
		goto a
	}
	bZ = eC
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3311
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 8
	u = c + 36
	goto ad
ae:
	ai = 0
	eG = m.G1
	if eG == 2 {
		goto bk
	}
	o = q
	I = ai
	b0 = ai
	J = ai
bl:
	eP = m.G1
	if eP == 2 {
		goto bm
	}
	K = ai
bn:
	eW = m.G1
	if eW != 0 {
		goto bo
	}
	v = base.B2i32(o == 0)
bp:
	eX = m.G1
	if eX == 0 {
		goto bq
	}
	aR = I
	ak = v
	L = J
br:
	eZ = m.G1
	if eZ == 0 {
		goto bs
	}
	aT = aR
bt:
	e0 = m.G1
	b3 = 0
	if base.B2i32(e0 == b3)|base.B2i32(K == b3) != 0 {
		goto bu
	}
bv:
	e2 = m.G1
	if e2 == 0 {
		goto bw
	}
	b4 = aT
bx:
	e3 = m.G1
	if e3 == 0 {
		goto by
	}
	am = b4
	aU = ak
bz:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(K == 1) != 0 {
		goto bA
	}
	an = aU
bB:
	e8 = m.G1
	if e8 == 0 {
		goto bC
	}
	N = am
	O = an
	P = L
e:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(K == 2) != 0 {
		goto bD
	}
bE:
	fb = m.G1
	if fb == 0 {
		goto bF
	}
	b9 = N
	ca = O
	cb = P
bG:
	fc = m.G1
	if fc == 0 {
		goto bH
	}
	aX = o
bI:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(K == 3) != 0 {
		goto bJ
	}
bK:
	fg = m.G1
	if fg == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fq = m.G1
	if fq == 1 {
		g = p
		h = u
		i = q
		j = d
		k = e
		l = 8
		goto a
	}
	au = cc
	goto af
bk:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 16
	eK = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(aj)))
	eM = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	o = eL
	I = eO
	b0 = eN
	J = eM
	goto bl
c:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = as
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ao
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 16
	cc = 0
	goto h
bm:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	K = eV
	goto bn
bo:
	v = b0
	goto bp
bq:
	if v != 0 {
		N = I
		O = v
		P = J
		goto e
	}
	if o&3 != 0 {
		N = I
		O = v
		P = J
		goto e
	}
	eY = *(*int32)(unsafe.Add(a, uint32(o)))
	if eY&31 != 12 {
		N = I
		O = v
		P = J
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	b2 = b1 & -2
	aR = b2
	ak = b2
	L = b1
	goto br
bs:
	al = aR
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 19360848 {
		b4 = al
		goto bx
	}
	aS = *(*int32)(unsafe.Add(a, uint32(al+52)))
	if aS != 0 {
		al = aS
		goto bM
	}
	aT = aS
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn4999(m, ak, 19360848)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		ao = o
		ap = aT
		aq = ak
		ar = L
		as = 0
		goto c
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	b5 = o + 20
	b6 = L & 1
	if b6 != 0 {
		goto bN
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = e4
bO:
	am = b7
	aU = b6
	goto bz
bN:
	b7 = b5
	goto bO
bA:
	m.StepsLeft = b - 1
	e6 = Fn6512(m, am)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	e7 = m.G1
	if e7 == b8 {
		ao = o
		ap = am
		aq = aU
		ar = L
		as = b8
		goto c
	}
	an = e6
	goto bB
bC:
	aV = an + 16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == -1 {
		b9 = aV
		ca = an
		cb = aW
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW + 1
	cc = o
	goto h
bD:
	m.StepsLeft = b - 1
	Fn5000(m, o, 16829921)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		ao = o
		ap = N
		aq = O
		ar = P
		as = 2
		goto c
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	fd = *(*int32)(unsafe.Add(a, _consts[76]))
	aX = fd
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn4959(m, aX, 16986020, 0)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		ao = aX
		ap = b9
		aq = ca
		ar = cb
		as = 3
		goto c
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	aY = 0
	fs = m.G1
	if fs == 2 {
		goto bP
	}
	aZ = 3312
	a0 = u
	a1 = 3241
	av = au
	cd = aY
	ce = aY
bQ:
	fD = m.G1
	if fD == 2 {
		goto bR
	}
	cf = aY
bS:
	fK = m.G1
	if fK == 0 {
		goto bT
	}
	a3 = cd
	a4 = ce
bU:
	fM = m.G1
	ch = 0
	if base.B2i32(fM == ch)|base.B2i32(cf == ch) != 0 {
		goto bV
	}
	ci = av
bW:
	fP = m.G1
	if fP == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fZ = m.G1
	if fZ == 1 {
		g = p
		h = u
		i = au
		j = d
		k = e
		l = 9
		goto a
	}
	a5 = cj
	goto ah
bP:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 24
	fw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(w)))
	fy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aZ = fx
	a0 = fy
	a1 = fz
	av = fA
	cd = fC
	ce = fB
	goto bQ
bY:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = a3
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 24
	cj = 0
	goto i
bR:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	cf = fJ
	goto bS
bT:
	fL = m.G0
	a2 = fL - 16
	m.G0 = a2
	m.StepsLeft = b - 1
	cg = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = cg
	a3 = cg
	a4 = a2
	goto bU
bV:
	m.StepsLeft = b - 1
	fN = Fn5173(m, a3, aZ, a0, a1, av)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		goto bY
	}
	ci = fN
	goto bW
bX:
	m.G0 = a4 + 16
	cj = ci
	goto i
ai:
	f1 = m.G1
	if f1 == 2 {
		goto bZ
	}
	a6 = d
	a7 = p
b0:
	f8 = m.G1
	f9 = m.G1
	if f9 == 2 {
		goto b1
	}
	cl = 0
b2:
	if base.B2i32(f8 == 0)|base.B2i32(cl == 0) != 0 {
		goto b3
	}
j:
	gr = m.G1
	if gr == 1 {
		g = p
		h = u
		i = a5
		j = d
		k = e
		l = 10
		goto a
	}
	goto aj
bZ:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 8
	f5 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(ck)))
	f7 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	a6 = f6
	a7 = f7
	goto b0
b4:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = 0
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = a6
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = a7
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 8
	goto j
b1:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	cl = gf
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn9447(m, a6, a7)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto b4
	}
	goto j
al:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 28
	m.G0 = c + 48
	m.StepsLeft = b
	return a8
v:
	gu = m.G1
	if gu == 2 {
		goto b5
	}
	ax = aw
	be = 1
	bf = 4
b6:
	gC = m.G1
	if gC == 2 {
		goto b7
	}
	bg = 0
b8:
	gJ = m.G1
	cp = 0
	if base.B2i32(gJ == cp)|base.B2i32(bg == cp) != 0 {
		goto b9
	}
	bh = ax
ca:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(bg == 1) != 0 {
		goto cb
	}
cc:
	gO = m.G1
	if gO == 0 {
		goto cd
	}
ce:
	gY = m.G1
	if gY == 1 {
		g = aw
		h = a9
		i = ba
		j = bb
		k = bc
		l = 11
		goto a
	}
	goto w
b5:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 12
	gy = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(bd)))
	gA = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	ax = gz
	be = gA
	bf = gB
	goto b6
k:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cs
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = cr
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bf
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 12
	goto ce
b7:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	bg = gI
	goto b8
b9:
	m.StepsLeft = b - 1
	gK = Fn10703(m, ax, be, bf)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		cr = ax
		cs = 0
		goto k
	}
	bh = gK
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn5130(m, bh)
	a = m.M
	b = m.StepsLeft
	cq = 1
	gN = m.G1
	if gN == cq {
		cr = bh
		cs = cq
		goto k
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	g1 = *(*int32)(unsafe.Add(a, _consts[77]))
	ay = g1
	goto A
B:
	m.StepsLeft = b - 1
	Fn4959(m, ay, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		g = ay
		h = bj
		i = bk
		j = bl
		k = bm
		l = 12
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	g6 = *(*int32)(unsafe.Add(a, _consts[78]))
	bn = g6
	goto G
H:
	m.StepsLeft = b - 1
	Fn4959(m, bn, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		g = bn
		h = cv
		i = cw
		j = cx
		k = cy
		l = 13
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6630(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var aj, ea, bX, eb, ec, bY, aU, aV, aW, ed, ee, ak, ef, eg, eh, bZ int32
	var aX, aY, aZ, ei, ej, al, ek, el, em, a0, am, C, D, en, eo, an int32
	var ep, eq, er, b0, a1, a2, a3, es, et, ao, eu, ev, ew, b1, a4, a5 int32
	var a6, ex, ey, ap, ez, eA, eB, aq, a7, ar, a8, eC, eD, a9, ba, eE int32
	var eF, eG, h, i, j, k, l, n, eH, eI, eJ, eK, eL, eM, q, eN int32
	var eO, eP int32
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
	ed = m.G1
	if ed == 0 {
		goto P
	}
	ak = bY
Q:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(f == 7) != 0 {
		goto R
	}
S:
	eh = m.G1
	if eh == 0 {
		goto T
	}
	bZ = ak
	aX = aU
	aY = aV
	aZ = aW
U:
	ei = m.G1
	if ei == 0 {
		goto V
	}
	al = bZ
W:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 8) != 0 {
		goto X
	}
Y:
	em = m.G1
	if em == 0 {
		goto Z
	}
	a0 = al
	am = aX
	C = aY
	D = aZ
f:
	en = m.G1
	if en == 0 {
		goto aa
	}
	an = a0
ab:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(f == 9) != 0 {
		goto ac
	}
ad:
	er = m.G1
	if er == 0 {
		goto ae
	}
	b0 = an
	a1 = am
	a2 = C
	a3 = D
af:
	es = m.G1
	if es == 0 {
		goto ag
	}
	ao = b0
ah:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(f == 10) != 0 {
		goto ai
	}
aj:
	ew = m.G1
	if ew == 0 {
		goto ak
	}
	b1 = ao
	a4 = a1
	a5 = a2
	a6 = a3
al:
	ex = m.G1
	if ex == 0 {
		goto am
	}
	ap = b1
an:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 11) != 0 {
		goto ao
	}
ap:
	eB = m.G1
	if eB == 0 {
		goto aq
	}
	aq = ap
	a7 = a4
	ar = a5
	a8 = a6
g:
	eC = m.G1
	if eC == 0 {
		goto ar
	}
	a9 = aq
	ba = e
as:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(f == 12) != 0 {
		goto at
	}
au:
	eG = m.G1
	if eG == 0 {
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
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = n
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 24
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
	Fn5000(m, s, 16829921)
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
	if L == 19360848 {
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
	Fn4999(m, aB, 19360848)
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
	c6 = Fn6516(m, c, Q, u)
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
	db = Fn6516(m, c, S, T)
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
	bA = V + 2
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
	dg = Fn7322(m, g)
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
	Fn5000(m, y, 16829921)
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
	if ab == 19360848 {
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
	Fn4999(m, aO, 19360848)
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
	d2 = Fn6516(m, c, af, A)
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
	d7 = Fn6516(m, c, ah, ai)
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
	aj = B + 2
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
	bX = 8
	eb = o<<(uint(bX)%32) | int32(uint32(o&65280)>>(uint(bX)%32))
	*(*uint16)(unsafe.Add(a, uint32(ea+B))) = uint16(eb)
	ec = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ec + 2
	m.G0 = d + 48
	m.StepsLeft = b
	return
P:
	ee = *(*int32)(unsafe.Add(a, _consts[77]))
	ak = ee
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4959(m, ak, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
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
	ej = *(*int32)(unsafe.Add(a, _consts[78]))
	al = ej
	goto W
X:
	m.StepsLeft = b - 1
	Fn4959(m, al, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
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
	eo = *(*int32)(unsafe.Add(a, _consts[16]))
	an = eo
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4959(m, an, 16968778, d)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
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
	et = *(*int32)(unsafe.Add(a, _consts[77]))
	ao = et
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4959(m, ao, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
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
	ey = *(*int32)(unsafe.Add(a, _consts[78]))
	ap = ey
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4959(m, ap, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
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
	eD = *(*int32)(unsafe.Add(a, _consts[16]))
	a9 = eD
	ba = d + 16
	goto as
at:
	m.StepsLeft = b - 1
	Fn4959(m, a9, 16968778, ba)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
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
func Fn6631(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, b7, b8, b9, ca, cb, p, cc, cd, ce, cf, cg, ch, c, e, g int32
	var at, bc, F, ci, cj, ck, cl, cm, cn, co, f, cp, cq, bd, d, cr int32
	var be, G, cs, ct, cu, cv, cw, H, cx, cy, cz, cA, au, bf, bg, bh int32
	var cB, cC, cD, cE, cF, cG, cH, av, cI, cJ, aw, ax, cK, bi, ay, bj int32
	var bk, bl, cL, bm, r, az, s, I, aA, J, cM, cN, bn, cO, cP, cQ int32
	var bo, bp, aB, K, aC, cR, L, aD, aE, cS, bq, cT, cU, br, cV, bs int32
	var aF, cW, aG, bt, cX, bu, N, cY, bv, bw, bx, by, cZ, c0, c1, c2 int32
	var c3, c4, O, c5, c6, c7, t, c8, P, c9, Q, u, da, db, bz, dc int32
	var R, dd, de, S, T, df, dg, dh, bA, di, U, V, bB, v, w, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, W, ds, dt, du, dv, dw, dx, dy int32
	var dz, bC, bD, dA, dB, bE, dC, dD, dE, dF, dG, dH, bF, dI, dJ, dK int32
	var dL, dM, bG, dN, bH, o, dO, X, dP, dQ, dR, dS, dT, Y, dU, dV int32
	var dW, dX, aH, bI, bJ, bK, dY, dZ, d0, d1, d2, d3, d4, aI, d5, d6 int32
	var aJ, aK, d7, bL, aL, bM, bN, bO, d8, bP, x, aM, y, Z, aN, aa int32
	var d9, ea, bQ, eb, ec, ed, bR, bS, aO, ab, aP, ee, ac, aQ, aR, ef int32
	var bT, eg, eh, bU, ei, bV, aS, ej, aT, bW, ek, bX, ad, el, bY, bZ int32
	var b0, b1, em, en, eo, ep, eq, er, ae, es, et, eu, z, ev, af, ew int32
	var ag, A, ex, ey, ez, ah, eA, eB, ai, aj, eC, eD, eE, b2, eF, aU int32
	var B, ak, eG, eH, b3, aV, aW, aX, eI, eJ, al, eK, eL, eM, b4, aY int32
	var aZ, a0, eN, eO, am, eP, eQ, eR, a1, an, C, D, eS, eT, ao, eU int32
	var eV, eW, b5, a2, a3, a4, eX, eY, ap, eZ, e0, e1, b6, a5, a6, a7 int32
	var e2, e3, aq, e4, e5, e6, ar, a8, as, a9, e7, e8, ba, bb, e9, fa int32
	var fb, h, i, j, k, l, n, fc, fd, fe, ff, fg, fh, q, fi, fj int32
	var fk int32
	E = 0
	b7 = m.G1
	if b7 == 2 {
		goto k
	}
	c = l0
	e = l1
	g = l2
	at = E
	bc = E
	F = E
l:
	ci = m.G1
	if ci == 2 {
		goto m
	}
	f = E
n:
	cp = m.G1
	if cp == 0 {
		goto o
	}
	d = bc
p:
	cr = m.G1
	be = 0
	if base.B2i32(cr == be)|base.B2i32(f == be) != 0 {
		goto q
	}
	P = at
r:
	c9 = m.G1
	if c9 == 0 {
		goto s
	}
	Q = P
	u = F
t:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	R = Q
v:
	dd = m.G1
	if dd == 0 {
		goto w
	}
	S = R
	T = u
x:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	bA = S
z:
	di = m.G1
	if di == 0 {
		goto A
	}
	v = bA
	w = T
B:
	dj = m.G1
	if dj|v != 0 {
		goto C
	}
	o = g >> 1
D:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	af = v
F:
	ew = m.G1
	if ew == 0 {
		goto G
	}
	ag = af
	A = w
H:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
	ah = ag
J:
	eA = m.G1
	if eA == 0 {
		goto K
	}
	ai = ah
	aj = A
L:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 6) != 0 {
		goto M
	}
	b2 = c
N:
	eF = m.G1
	if eF == 0 {
		goto O
	}
	b3 = b2
	aV = o
	aW = ai
	aX = aj
P:
	eI = m.G1
	if eI == 0 {
		goto Q
	}
	al = b3
R:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 7) != 0 {
		goto S
	}
T:
	eM = m.G1
	if eM == 0 {
		goto U
	}
	b4 = al
	aY = aV
	aZ = aW
	a0 = aX
V:
	eN = m.G1
	if eN == 0 {
		goto W
	}
	am = b4
X:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 8) != 0 {
		goto Y
	}
Z:
	eR = m.G1
	if eR == 0 {
		goto aa
	}
	a1 = am
	an = aY
	C = aZ
	D = a0
f:
	eS = m.G1
	if eS == 0 {
		goto ab
	}
	ao = a1
ac:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(f == 9) != 0 {
		goto ad
	}
ae:
	eW = m.G1
	if eW == 0 {
		goto af
	}
	b5 = ao
	a2 = an
	a3 = C
	a4 = D
ag:
	eX = m.G1
	if eX == 0 {
		goto ah
	}
	ap = b5
ai:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(f == 10) != 0 {
		goto aj
	}
ak:
	e1 = m.G1
	if e1 == 0 {
		goto al
	}
	b6 = ap
	a5 = a2
	a6 = a3
	a7 = a4
am:
	e2 = m.G1
	if e2 == 0 {
		goto an
	}
	aq = b6
ao:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(f == 11) != 0 {
		goto ap
	}
aq:
	e6 = m.G1
	if e6 == 0 {
		goto ar
	}
	ar = aq
	a8 = a5
	as = a6
	a9 = a7
g:
	e7 = m.G1
	if e7 == 0 {
		goto as
	}
	ba = ar
	bb = e
at:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(f == 12) != 0 {
		goto au
	}
av:
	fb = m.G1
	if fb == 0 {
		goto aw
	}
	m.StepsLeft = b
	return
k:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 24
	cb = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = cc
	e = ch
	g = cd
	at = ce
	bc = cf
	F = cg
	goto l
a:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = n
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 24
	m.StepsLeft = b
	return
m:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	f = co
	goto n
o:
	cq = m.G0
	bd = cq - 48
	m.G0 = bd
	d = bd
	goto p
q:
	G = 0
	cs = m.G1
	if cs == 2 {
		goto ax
	}
	au = c
	bf = G
	bg = G
	bh = G
ay:
	cB = m.G1
	if cB == 2 {
		goto az
	}
	av = G
aA:
	cI = m.G1
	if cI == 0 {
		goto aB
	}
	aw = bf
	ax = bh
aC:
	cK = m.G1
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
	cL = m.G1
	if cL == 0 {
		goto aG
	}
	s = ay
	I = bj
	aA = bk
	J = bl
aH:
	cM = m.G1
	if cM == 0 {
		goto aI
	}
aJ:
	cN = m.G1
	bn = 0
	if base.B2i32(cN == bn)|base.B2i32(av == bn) != 0 {
		goto aK
	}
aL:
	cP = m.G1
	if cP == 0 {
		goto aM
	}
aN:
	cQ = m.G1
	if cQ == 0 {
		goto aO
	}
	aB = I
	K = aA
	aC = J
aP:
	cR = m.G1
	if cR == 0 {
		goto aQ
	}
	aE = aB
aR:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(av == 1) != 0 {
		goto aS
	}
aT:
	cU = m.G1
	if cU == 0 {
		goto aU
	}
	br = aE
aV:
	cV = m.G1
	if cV == 0 {
		goto aW
	}
	bu = br
aX:
	N = bu
d:
	cY = m.G1
	if cY == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c8 = m.G1
	if c8 == 1 {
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
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 16
	cw = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(H)))
	cy = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	au = cx
	bf = cy
	bg = cA
	bh = cz
	goto ay
h:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = by
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(O))) = s
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bw
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	t = 0
	goto b
az:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	av = cH
	goto aA
aB:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(au+8))))
	aw = 1
	ax = cJ & 128
	goto aC
aD:
	bi = cK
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
	Fn5000(m, s, 16829921)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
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
	if L == 19360848 {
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
	Fn4999(m, aC, 19360848)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cT = m.G1
	if cT == bq {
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
	cX = base.B2i32(bt&128 == 0)
	if bt&128 == 0 {
		ay = aG
		bj = aF
		bk = K
		bl = cX
		goto aF
	}
	bu = aF
	goto aX
a3:
	cW = *(*int32)(unsafe.Add(a, uint32(bs)))
	aG = cW
	goto a4
aY:
	t = N
	goto b
s:
	if P != 0 {
		b3 = c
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
	db = Fn6516(m, c, Q, u)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dc = m.G1
	if dc == bz {
		h = c
		i = e
		j = g
		k = Q
		l = u
		n = bz
		goto a
	}
	R = db
	goto v
w:
	de = base.B2i32(R == 0)
	if R == 0 {
		b4 = c
		aY = g
		aZ = de
		a0 = u
		goto V
	}
	S = d + 36
	T = d + 32
	goto x
y:
	m.StepsLeft = b - 1
	dg = Fn6516(m, c, S, T)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		h = c
		i = e
		j = g
		k = S
		l = T
		n = 2
		goto a
	}
	bA = dg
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
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 3) != 0 {
		goto a5
	}
	bH = g
a6:
	o = bH
	goto D
a5:
	dl = m.G1
	if dl == 2 {
		goto a7
	}
	W = g
a8:
	ds = m.G1
	dt = m.G1
	if dt == 2 {
		goto a9
	}
	bC = 0
ba:
	if base.B2i32(ds == 0)|base.B2i32(bC == 0) != 0 {
		goto bb
	}
	bE = W
bc:
	dC = m.G1
	if dC == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dN = m.G1
	if dN == 1 {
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
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	W = dr
	goto a8
be:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bD
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bF = 4
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + bF
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = W
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + bF
	bG = 0
	goto i
a9:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bC = dz
	goto ba
bb:
	bD = 0
	m.StepsLeft = b - 1
	dA = Fn7348(m, W, bD)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto be
	}
	bE = dA
	goto bc
bd:
	bG = bE
	goto i
E:
	X = 0
	dP = m.G1
	if dP == 2 {
		goto bf
	}
	aH = c
	bI = X
	bJ = X
	bK = X
bg:
	dY = m.G1
	if dY == 2 {
		goto bh
	}
	aI = X
bi:
	d5 = m.G1
	if d5 == 0 {
		goto bj
	}
	aJ = bI
	aK = bK
bk:
	d7 = m.G1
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
	d8 = m.G1
	if d8 == 0 {
		goto bo
	}
	y = aL
	Z = bM
	aN = bN
	aa = bO
bp:
	d9 = m.G1
	if d9 == 0 {
		goto bq
	}
br:
	ea = m.G1
	bQ = 0
	if base.B2i32(ea == bQ)|base.B2i32(aI == bQ) != 0 {
		goto bs
	}
bt:
	ec = m.G1
	if ec == 0 {
		goto bu
	}
bv:
	ed = m.G1
	if ed == 0 {
		goto bw
	}
	aO = Z
	ab = aN
	aP = aa
bx:
	ee = m.G1
	if ee == 0 {
		goto by
	}
	aR = aO
bz:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(aI == 1) != 0 {
		goto bA
	}
bB:
	eh = m.G1
	if eh == 0 {
		goto bC
	}
	bU = aR
bD:
	ei = m.G1
	if ei == 0 {
		goto bE
	}
	bX = bU
bF:
	ad = bX
e:
	el = m.G1
	if el == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ev = m.G1
	if ev == 1 {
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
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 16
	dT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(Y)))
	dV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aH = dU
	bI = dV
	bJ = dX
	bK = dW
	goto bg
j:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = b1
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bZ
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 16
	z = 0
	goto c
bh:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aI = d4
	goto bi
bj:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aH+8))))
	aJ = 1
	aK = d6 & 128
	goto bk
bl:
	bL = d7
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
	Fn5000(m, y, 16829921)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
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
	if ac == 19360848 {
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
	Fn4999(m, aP, 19360848)
	a = m.M
	b = m.StepsLeft
	bT = 1
	eg = m.G1
	if eg == bT {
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
	ek = base.B2i32(bW&128 == 0)
	if bW&128 == 0 {
		aL = aT
		bM = aS
		bN = ab
		bO = ek
		goto bn
	}
	bX = aS
	goto bF
bL:
	ej = *(*int32)(unsafe.Add(a, uint32(bV)))
	aT = ej
	goto bM
bG:
	z = ad
	goto c
G:
	if af != 0 {
		b5 = c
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
	ey = Fn6516(m, c, ag, A)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		h = c
		i = e
		j = o
		k = ag
		l = A
		n = 5
		goto a
	}
	ah = ey
	goto J
K:
	eB = base.B2i32(ah == 0)
	if ah == 0 {
		b6 = c
		a5 = o
		a6 = eB
		a7 = A
		goto am
	}
	ai = d + 36
	aj = d + 32
	goto L
M:
	m.StepsLeft = b - 1
	eD = Fn6516(m, c, ai, aj)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		h = c
		i = e
		j = o
		k = ai
		l = aj
		n = 6
		goto a
	}
	b2 = eD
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
	eG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(eG+B))) = o
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = eH + 4
	m.G0 = d + 48
	m.StepsLeft = b
	return
Q:
	eJ = *(*int32)(unsafe.Add(a, _consts[77]))
	al = eJ
	goto R
S:
	m.StepsLeft = b - 1
	Fn4959(m, al, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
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
	eO = *(*int32)(unsafe.Add(a, _consts[78]))
	am = eO
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4959(m, am, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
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
	eT = *(*int32)(unsafe.Add(a, _consts[16]))
	ao = eT
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4959(m, ao, 16968778, d)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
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
	eY = *(*int32)(unsafe.Add(a, _consts[77]))
	ap = eY
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4959(m, ap, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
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
	e3 = *(*int32)(unsafe.Add(a, _consts[78]))
	aq = e3
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4959(m, aq, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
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
	e8 = *(*int32)(unsafe.Add(a, _consts[16]))
	ba = e8
	bb = d + 16
	goto at
au:
	m.StepsLeft = b - 1
	Fn4959(m, ba, 16968778, bb)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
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
func Fn6633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, b1, b2, b3, b4, b5, p, b6, b7, b8, b9, ca, cb, c, e, g int32
	var as, bb, F, cc, cd, ce, cf, cg, ch, ci, f, cj, ck, bc, d, cl int32
	var bd, G, cm, cn, co, cp, cq, H, cr, cs, ct, cu, at, be, bf, bg int32
	var cv, cw, cx, cy, cz, cA, cB, au, cC, cD, av, aw, cE, bh, ax, bi int32
	var bj, bk, cF, bl, r, ay, s, I, az, J, cG, cH, bm, cI, cJ, cK int32
	var bn, bo, aA, K, aB, cL, L, aC, aD, cM, bp, cN, cO, bq, cP, br int32
	var aE, cQ, aF, bs, cR, bt, N, cS, bu, bv, bw, bx, cT, cU, cV, cW int32
	var cX, cY, O, cZ, c0, c1, t, c2, P, c3, Q, u, c4, c5, by, c6 int32
	var R, c7, c8, S, T, c9, da, db, bz, dc, U, V, bA, v, w, dd int32
	var de, df, dg, bB, o, dh, W, di, dj, dk, dl, dm, X, dn, do, dp int32
	var dq, aG, bC, bD, bE, dr, ds, dt, du, dv, dw, dx, aH, dy, dz, aI int32
	var aJ, dA, bF, aK, bG, bH, bI, dB, bJ, x, aL, y, Y, aM, Z, dC int32
	var dD, bK, dE, dF, dG, bL, bM, aN, aa, aO, dH, ab, aP, aQ, dI, bN int32
	var dJ, dK, bO, dL, bP, aR, dM, aS, bQ, dN, bR, ac, dO, bS, bT, bU int32
	var bV, dP, dQ, dR, dS, dT, dU, ad, dV, dW, dX, z, dY, ae, dZ, af int32
	var A, d0, d1, d2, ag, d3, d4, ah, ai, d5, d6, d7, bW, d8, aT, B int32
	var aj, d9, ea, bX, aU, aV, aW, eb, ec, ak, ed, ee, ef, bY, aX, aY int32
	var aZ, eg, eh, al, ei, ej, ek, a0, am, C, D, el, em, an, en, eo int32
	var ep, bZ, a1, a2, a3, eq, er, ao, es, et, eu, b0, a4, a5, a6, ev int32
	var ew, ap, ex, ey, ez, aq, a7, ar, a8, eA, eB, a9, ba, eC, eD, eE int32
	var h, i, j, k, l, n, eF, eG, eH, eI, eJ, eK, q, eL, eM, eN int32
	E = 0
	b1 = m.G1
	if b1 == 2 {
		goto j
	}
	c = l0
	e = l1
	g = l2
	as = E
	bb = E
	F = E
k:
	cc = m.G1
	if cc == 2 {
		goto l
	}
	f = E
m:
	cj = m.G1
	if cj == 0 {
		goto n
	}
	d = bb
o:
	cl = m.G1
	bd = 0
	if base.B2i32(cl == bd)|base.B2i32(f == bd) != 0 {
		goto p
	}
	P = as
q:
	c3 = m.G1
	if c3 == 0 {
		goto r
	}
	Q = P
	u = F
s:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	R = Q
u:
	c7 = m.G1
	if c7 == 0 {
		goto v
	}
	S = R
	T = u
w:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	bz = S
y:
	dc = m.G1
	if dc == 0 {
		goto z
	}
	v = bz
	w = T
A:
	dd = m.G1
	if dd|v != 0 {
		goto B
	}
	o = g >> 1
C:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
	ae = v
E:
	dZ = m.G1
	if dZ == 0 {
		goto F
	}
	af = ae
	A = w
G:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	ag = af
I:
	d3 = m.G1
	if d3 == 0 {
		goto J
	}
	ah = ag
	ai = A
K:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(f == 6) != 0 {
		goto L
	}
	bW = c
M:
	d8 = m.G1
	if d8 == 0 {
		goto N
	}
	bX = bW
	aU = o
	aV = ah
	aW = ai
O:
	eb = m.G1
	if eb == 0 {
		goto P
	}
	ak = bX
Q:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 7) != 0 {
		goto R
	}
S:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	bY = ak
	aX = aU
	aY = aV
	aZ = aW
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	al = bY
W:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(f == 8) != 0 {
		goto X
	}
Y:
	ek = m.G1
	if ek == 0 {
		goto Z
	}
	a0 = al
	am = aX
	C = aY
	D = aZ
f:
	el = m.G1
	if el == 0 {
		goto aa
	}
	an = a0
ab:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(f == 9) != 0 {
		goto ac
	}
ad:
	ep = m.G1
	if ep == 0 {
		goto ae
	}
	bZ = an
	a1 = am
	a2 = C
	a3 = D
af:
	eq = m.G1
	if eq == 0 {
		goto ag
	}
	ao = bZ
ah:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 10) != 0 {
		goto ai
	}
aj:
	eu = m.G1
	if eu == 0 {
		goto ak
	}
	b0 = ao
	a4 = a1
	a5 = a2
	a6 = a3
al:
	ev = m.G1
	if ev == 0 {
		goto am
	}
	ap = b0
an:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 11) != 0 {
		goto ao
	}
ap:
	ez = m.G1
	if ez == 0 {
		goto aq
	}
	aq = ap
	a7 = a4
	ar = a5
	a8 = a6
g:
	eA = m.G1
	if eA == 0 {
		goto ar
	}
	a9 = aq
	ba = e
as:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 12) != 0 {
		goto at
	}
au:
	eE = m.G1
	if eE == 0 {
		goto av
	}
	m.StepsLeft = b
	return
j:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 24
	b5 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = b6
	e = cb
	g = b7
	as = b8
	bb = b9
	F = ca
	goto k
a:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = n
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 24
	m.StepsLeft = b
	return
l:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	f = ci
	goto m
n:
	ck = m.G0
	bc = ck - 48
	m.G0 = bc
	d = bc
	goto o
p:
	G = 0
	cm = m.G1
	if cm == 2 {
		goto aw
	}
	at = c
	be = G
	bf = G
	bg = G
ax:
	cv = m.G1
	if cv == 2 {
		goto ay
	}
	au = G
az:
	cC = m.G1
	if cC == 0 {
		goto aA
	}
	av = be
	aw = bg
aB:
	cE = m.G1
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
	cF = m.G1
	if cF == 0 {
		goto aF
	}
	s = ax
	I = bi
	az = bj
	J = bk
aG:
	cG = m.G1
	if cG == 0 {
		goto aH
	}
aI:
	cH = m.G1
	bm = 0
	if base.B2i32(cH == bm)|base.B2i32(au == bm) != 0 {
		goto aJ
	}
aK:
	cJ = m.G1
	if cJ == 0 {
		goto aL
	}
aM:
	cK = m.G1
	if cK == 0 {
		goto aN
	}
	aA = I
	K = az
	aB = J
aO:
	cL = m.G1
	if cL == 0 {
		goto aP
	}
	aD = aA
aQ:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(au == 1) != 0 {
		goto aR
	}
aS:
	cO = m.G1
	if cO == 0 {
		goto aT
	}
	bq = aD
aU:
	cP = m.G1
	if cP == 0 {
		goto aV
	}
	bt = bq
aW:
	N = bt
d:
	cS = m.G1
	if cS == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c2 = m.G1
	if c2 == 1 {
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
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(H)))
	cs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(H)+12))
	at = cr
	be = cs
	bf = cu
	bg = ct
	goto ax
h:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = bx
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(O))) = s
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bv
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 16
	t = 0
	goto b
ay:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	au = cB
	goto az
aA:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(at+8))))
	av = 1
	aw = cD & 128
	goto aB
aC:
	bh = cE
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
	Fn5000(m, s, 16829921)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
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
	if L == 19360848 {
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
	Fn4999(m, aB, 19360848)
	a = m.M
	b = m.StepsLeft
	bp = 1
	cN = m.G1
	if cN == bp {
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
	cR = base.B2i32(bs&128 == 0)
	if bs&128 == 0 {
		ax = aF
		bi = aE
		bj = K
		bk = cR
		goto aE
	}
	bt = aE
	goto aW
a2:
	cQ = *(*int32)(unsafe.Add(a, uint32(br)))
	aF = cQ
	goto a3
aX:
	t = N
	goto b
r:
	if P != 0 {
		bX = c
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
	c5 = Fn6516(m, c, Q, u)
	a = m.M
	b = m.StepsLeft
	by = 1
	c6 = m.G1
	if c6 == by {
		h = c
		i = e
		j = g
		k = Q
		l = u
		n = by
		goto a
	}
	R = c5
	goto u
v:
	c8 = base.B2i32(R == 0)
	if R == 0 {
		bY = c
		aX = g
		aY = c8
		aZ = u
		goto U
	}
	S = d + 36
	T = d + 32
	goto w
x:
	m.StepsLeft = b - 1
	da = Fn6516(m, c, S, T)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		h = c
		i = e
		j = g
		k = S
		l = T
		n = 2
		goto a
	}
	bz = da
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
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 3) != 0 {
		goto a4
	}
	bB = g
a5:
	o = bB
	goto C
a4:
	m.StepsLeft = b - 1
	df = Fn7322(m, g)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		h = c
		i = e
		j = g
		k = v
		l = w
		n = 3
		goto a
	}
	bB = df
	goto a5
D:
	W = 0
	di = m.G1
	if di == 2 {
		goto a6
	}
	aG = c
	bC = W
	bD = W
	bE = W
a7:
	dr = m.G1
	if dr == 2 {
		goto a8
	}
	aH = W
a9:
	dy = m.G1
	if dy == 0 {
		goto ba
	}
	aI = bC
	aJ = bE
bb:
	dA = m.G1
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
	dB = m.G1
	if dB == 0 {
		goto bf
	}
	y = aK
	Y = bG
	aM = bH
	Z = bI
bg:
	dC = m.G1
	if dC == 0 {
		goto bh
	}
bi:
	dD = m.G1
	bK = 0
	if base.B2i32(dD == bK)|base.B2i32(aH == bK) != 0 {
		goto bj
	}
bk:
	dF = m.G1
	if dF == 0 {
		goto bl
	}
bm:
	dG = m.G1
	if dG == 0 {
		goto bn
	}
	aN = Y
	aa = aM
	aO = Z
bo:
	dH = m.G1
	if dH == 0 {
		goto bp
	}
	aQ = aN
bq:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(aH == 1) != 0 {
		goto br
	}
bs:
	dK = m.G1
	if dK == 0 {
		goto bt
	}
	bO = aQ
bu:
	dL = m.G1
	if dL == 0 {
		goto bv
	}
	bR = bO
bw:
	ac = bR
e:
	dO = m.G1
	if dO == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dY = m.G1
	if dY == 1 {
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
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 16
	dm = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(X)))
	do = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aG = dn
	bC = do
	bD = dq
	bE = dp
	goto a7
i:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bV
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = y
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bT
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	z = 0
	goto c
a8:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	aH = dx
	goto a9
ba:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aG+8))))
	aI = 1
	aJ = dz & 128
	goto bb
bc:
	bF = dA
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
	Fn5000(m, y, 16829921)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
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
	if ab == 19360848 {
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
	Fn4999(m, aO, 19360848)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dJ = m.G1
	if dJ == bN {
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
	dN = base.B2i32(bQ&128 == 0)
	if bQ&128 == 0 {
		aK = aS
		bG = aR
		bH = aa
		bI = dN
		goto be
	}
	bR = aR
	goto bw
bC:
	dM = *(*int32)(unsafe.Add(a, uint32(bP)))
	aS = dM
	goto bD
bx:
	z = ac
	goto c
F:
	if ae != 0 {
		bZ = c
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
	d1 = Fn6516(m, c, af, A)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		h = c
		i = e
		j = o
		k = af
		l = A
		n = 5
		goto a
	}
	ag = d1
	goto I
J:
	d4 = base.B2i32(ag == 0)
	if ag == 0 {
		b0 = c
		a4 = o
		a5 = d4
		a6 = A
		goto al
	}
	ah = d + 36
	ai = d + 32
	goto K
L:
	m.StepsLeft = b - 1
	d6 = Fn6516(m, c, ah, ai)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		h = c
		i = e
		j = o
		k = ah
		l = ai
		n = 6
		goto a
	}
	bW = d6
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
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d9+B))) = o
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ea + 4
	m.G0 = d + 48
	m.StepsLeft = b
	return
P:
	ec = *(*int32)(unsafe.Add(a, _consts[77]))
	ak = ec
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4959(m, ak, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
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
	eh = *(*int32)(unsafe.Add(a, _consts[78]))
	al = eh
	goto W
X:
	m.StepsLeft = b - 1
	Fn4959(m, al, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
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
	em = *(*int32)(unsafe.Add(a, _consts[16]))
	an = em
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4959(m, an, 16968778, d)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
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
	er = *(*int32)(unsafe.Add(a, _consts[77]))
	ao = er
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4959(m, ao, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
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
	ew = *(*int32)(unsafe.Add(a, _consts[78]))
	ap = ew
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4959(m, ap, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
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
	eB = *(*int32)(unsafe.Add(a, _consts[16]))
	a9 = eB
	ba = d + 16
	goto as
at:
	m.StepsLeft = b - 1
	Fn4959(m, a9, 16968778, ba)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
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
func Fn6725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aD, aE, aF, aG, aH, e, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, g, u, h, G, c, O, d, ac, ad, ae, af, ag, aU int32
	var aV, aW, aX, aY, aZ, a0, i, a1, a2, ah, a3, a4, a5, ai, a6, P int32
	var a7, aj, ak, v, z, k, w, y, Q, a8, al, a9, am, an, ba, bb int32
	var bc, bd, H, be, R, bf, bg, A, bh, ao, ap, aq, ar, as, at, bi int32
	var bj, j, l, bk, bl, I, bm, bn, bo, B, bp, au, bq, br, S, bs int32
	var bt, J, bu, av, bv, aw, bw, bx, C, by, T, U, K, V, D, bz int32
	var ax, bA, bB, E, bC, W, ay, X, Y, Z, bD, az, bE, bF, F, bG int32
	var aa, ab, aA, L, bH, aB, bI, bJ, N, bK, aC, n, o, p, q, r int32
	var s, t, bL, bM, bN, bO, bP, bQ, f, bR, bS, bT int32
	x = 0
	aD = m.G1
	if aD == 2 {
		goto b
	}
	g = l0
	u = l1
	h = l2
	G = l3
	c = l4
	O = l5
	d = l6
	ac = x
	ad = x
	ae = x
	af = x
	ag = x
c:
	aU = m.G1
	if aU == 2 {
		goto d
	}
	i = x
e:
	a1 = m.G1
	if a1 == 0 {
		goto f
	}
	v = G
	z = ac
	k = ad
	w = ae
	y = af
	Q = ag
g:
	a8 = m.G1
	if y != 0 {
		goto h
	}
	al = 1
i:
	if al != 0 {
		goto j
	}
k:
	bc = m.G1
	if bc == 0 {
		goto l
	}
	H = z
m:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
	A = H
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	ar = y
q:
	as = A
	at = ar
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	j = as
	l = at
t:
	bk = m.G1
	if bk == 0 {
		goto u
	}
	I = u
v:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	B = I
x:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 3) != 0 {
		goto y
	}
z:
	br = m.G1
	if br == 0 {
		J = B
		goto A
	}
	S = B
B:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 4) != 0 {
		goto C
	}
D:
	J = S
A:
	bu = m.G1
	if O != 0 {
		goto E
	}
	av = 1
F:
	if av != 0 {
		goto G
	}
	X = J
	Y = h
	Z = d
H:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(i == 7) != 0 {
		goto I
	}
	F = Z
J:
	bG = m.G1
	if bG == 0 {
		goto K
	}
	aA = X
	L = c
L:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(i == 8) != 0 {
		goto M
	}
	N = g
N:
	bK = m.G1
	if bK == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
b:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 48
	aH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = aI
	u = aT
	h = aJ
	G = aK
	c = aL
	O = aM
	d = aN
	ac = aO
	ad = aP
	ae = aQ
	af = aR
	ag = aS
	goto c
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = t
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Q
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 48
	m.StepsLeft = b
	return
d:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	i = a0
	goto e
f:
	a2 = m.G0
	ah = a2 - 48
	m.G0 = ah
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+84)))
	ai = *(*int32)(unsafe.Add(a, uint32(u+16)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai+20)))
	P = *(*int32)(unsafe.Add(a, uint32(a5+a6<<2-4)))
	if P&1 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	a7 = Fn9868(m, P)
	a = m.M
	b = m.StepsLeft
	aj = a7
R:
	ak = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	v = a4
	z = ak
	k = ah
	w = a3
	y = base.B2i32(ak == 0)
	Q = aj
	goto g
Q:
	aj = P<<8 | 14
	goto R
h:
	al = a8
	goto i
j:
	a9 = m.G1
	am = 0
	if base.B2i32(a9 == am)|base.B2i32(i == am) != 0 {
		goto S
	}
T:
	bb = m.G1
	if bb == 0 {
		as = z
		at = y
		goto r
	}
	goto k
S:
	an = 0
	m.StepsLeft = b - 1
	Fn6700(m, g, z, c, an, d)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		n = u
		o = h
		p = c
		q = d
		r = z
		s = y
		t = an
		goto a
	}
	goto T
l:
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = bd
	H = k + 32
	goto m
n:
	R = 1
	m.StepsLeft = b - 1
	bf = Fn6655(m, g, v, w, 7, R, H)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == R {
		n = u
		o = h
		p = c
		q = d
		r = H
		s = y
		t = R
		goto a
	}
	A = bf
	goto o
p:
	ao = c + 12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(A+8))) = ap
	*(*int32)(unsafe.Add(a, uint32(ao))) = A
	aq = ap + 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = A
	ar = aq
	goto q
s:
	bj = *(*int32)(unsafe.Add(a, uint32(u+28)))
	j = bj
	l = base.B2i32(h == 0)
	goto t
u:
	if l != 0 {
		S = u
		goto B
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u+16)))
	I = bl
	goto v
w:
	m.StepsLeft = b - 1
	bn = Fn6942(m, I, d)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		n = I
		o = h
		p = c
		q = d
		r = j
		s = l
		t = 2
		goto a
	}
	B = bn
	goto x
y:
	au = 1
	m.StepsLeft = b - 1
	Fn6943(m, g, j, h, B, c, d, au)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == au {
		n = B
		o = h
		p = c
		q = d
		r = j
		s = l
		t = 3
		goto a
	}
	goto z
C:
	m.StepsLeft = b - 1
	Fn6700(m, g, j, c, 0, d)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		n = S
		o = h
		p = c
		q = d
		r = j
		s = l
		t = 4
		goto a
	}
	goto D
E:
	av = bu
	goto F
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(i == 5) != 0 {
		goto U
	}
	C = J
V:
	by = m.G1
	if by == 0 {
		goto W
	}
	K = C
	V = h
	D = d
X:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 6) != 0 {
		goto Y
	}
	E = K
Z:
	bC = m.G1
	if bC == 0 {
		goto aa
	}
	ay = V
ab:
	X = E
	Y = ay
	Z = D
	goto H
U:
	aw = 0
	m.StepsLeft = b - 1
	bw = Fn6652(m, g, v, w, 57, aw, aw)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		n = J
		o = h
		p = c
		q = d
		r = j
		s = l
		t = 5
		goto a
	}
	C = bw
	goto V
W:
	T = c + 12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = U
	*(*int32)(unsafe.Add(a, uint32(T))) = C
	*(*int32)(unsafe.Add(a, uint32(U+4))) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 3
	K = k + 16
	V = U
	D = T
	goto X
Y:
	ax = 1
	m.StepsLeft = b - 1
	bA = Fn6655(m, g, v, w, 59, ax, K)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == ax {
		n = K
		o = V
		p = c
		q = D
		r = j
		s = l
		t = 6
		goto a
	}
	E = bA
	goto Z
aa:
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = W
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	*(*int32)(unsafe.Add(a, uint32(W+4))) = E
	ay = W
	goto ab
I:
	az = 0
	m.StepsLeft = b - 1
	bE = Fn6652(m, g, v, w, 57, az, az)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		n = X
		o = Y
		p = c
		q = Z
		r = j
		s = l
		t = 7
		goto a
	}
	F = bE
	goto J
K:
	aa = c + 12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(aa))) = F
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = F
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	aA = ab
	L = aa
	goto L
M:
	aB = 1
	m.StepsLeft = b - 1
	bI = Fn6655(m, g, v, w, 38, aB, k)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == aB {
		n = aA
		o = Y
		p = L
		q = F
		r = j
		s = l
		t = 8
		goto a
	}
	N = bI
	goto N
O:
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = aC
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	*(*int32)(unsafe.Add(a, uint32(aC+4))) = N
	m.G0 = k + 48
	goto P
}
func Fn6900(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cd, ce, cf, cg, ch, e, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, c, aB, a5, a6, a7, a8, a9, ba, S, aC, s, ct, cu, cv int32
	var cw, cx, cy, cz, t, cA, cB, aD, aE, bb, bc, cC, bd, cD, i, ae int32
	var o, af, aF, ag, u, cE, ah, p, d, be, T, bf, cF, cG, cH, U int32
	var V, ai, aj, aG, bg, bh, bi, bj, bk, cI, A, B, C, D, bl, bm int32
	var h, aH, ak, cJ, bn, cK, al, bo, cL, cM, cN, W, aI, aJ, v, am int32
	var bp, bq, cO, br, aK, aL, an, bs, bt, bu, X, bv, bw, Y, Z, aa int32
	var w, ab, bx, by, bz, cP, cQ, cR, cS, ao, q, x, cT, bA, cU, cV int32
	var aM, cW, aN, cX, bB, cY, ap, cZ, c0, bC, c1, bD, aq, bE, c2, aO int32
	var bF, aP, bG, bH, bI, c3, bJ, bK, ar, as, at, au, j, av, k, r int32
	var l, c4, bL, bM, c5, bN, bO, bP, aQ, aw, ac, y, z, c6, ax, c7 int32
	var c8, c9, bQ, da, db, bR, dc, bS, bT, ad, E, dd, F, de, df, dg int32
	var dh, di, dj, ay, dk, dl, dm, aR, az, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, dn, bU, bV, bW, bX, a0, bY, bZ, b0, b1, b2, do, b3, dp, dq int32
	var dr, ds, dt, b4, du, dv, a1, b5, dw, dx, dy, dz, dA, dB, dC, b6 int32
	var dD, dE, aA, dF, a2, a3, dG, b7, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var b8, dP, dQ, dR, dS, dT, G, H, I, J, K, L, N, O, P, Q int32
	var R, dU, dV, dW, dX, dY, dZ, f, d0, d1, d2 int32
	var b9, a4, ca, n, cb, cc int64
	_, _ = df, dl
	g = 0
	cd = m.G1
	if cd == 2 {
		goto g
	}
	c = l0
	aB = l1
	a5 = g
	a6 = g
	a7 = g
	a8 = g
	a9 = g
	ba = g
	S = g
	aC = g
	s = g
h:
	ct = m.G1
	if ct == 2 {
		goto i
	}
	t = g
j:
	cA = m.G1
	if cA == 0 {
		goto k
	}
	i = aB
	ae = a5
	o = a6
	af = a7
	aF = a8
	ag = a9
	u = ba
	ca = 0
l:
	cE = m.G1
	if cE == 0 {
		goto m
	}
	h = ae
	aH = af
	ak = aF
	cc = ca
n:
	cJ = m.G1
	if cJ == 0 {
		goto o
	}
	bt = i
	bu = h
	X = aH
	bv = ak
	bw = ag
	Y = S
	Z = aC
	aa = s
p:
	w = bt
	ab = bu
	bx = o
	by = bv
	bz = bw
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto r
	}
	ao = bx
	q = by
	x = bz
s:
	cT = m.G1
	bA = 0
	if base.B2i32(cT == bA)|base.B2i32(t == bA) != 0 {
		goto t
	}
	aM = ao
u:
	cW = m.G1
	if cW != 0 {
		goto v
	}
	aN = base.B2i32(aM == 0)
w:
	cX = m.G1
	if cX == 0 {
		goto x
	}
	ap = aN
y:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
	bD = q
A:
	aq = ap
	bE = bD
B:
	c2 = m.G1
	if c2 == 0 {
		goto C
	}
	bG = w
	bH = ab
	bI = bE
D:
	c3 = m.G1
	if c3 != 0 {
		goto E
	}
	bJ = 0
	bK = X << 2
F:
	ar = bG
	as = bH
	at = aq
	au = X
	j = bJ
	av = Y
	k = Z
	r = aa
	l = bK
c:
	c4 = m.G1
	if c4 == 0 {
		goto G
	}
	aQ = ar
	aw = as
	ac = at
	y = au
	z = av
H:
	c6 = m.G1
	if c6 == 0 {
		goto I
	}
	ax = aQ
J:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(t == 2) != 0 {
		goto K
	}
	bQ = ax
L:
	da = m.G1
	if da == 0 {
		goto M
	}
	bS = bQ
	bT = ac
N:
	ad = bS
	E = bT
O:
	dd = m.G1
	if dd != 0 {
		goto P
	}
	F = u + 12
Q:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(t == 3) != 0 {
		goto R
	}
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	ay = c
U:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(t == 4) != 0 {
		goto V
	}
W:
	aR = ay
	az = ad
	aS = F
	aT = E
	aU = y
	aV = j
	aW = l
	aX = z
	aY = k
	aZ = r
d:
	dn = m.G1
	if dn == 0 {
		goto X
	}
	bU = aR
	bV = az
	bW = aS
	bX = aT
	a0 = aU
	bY = aV
	bZ = aW
	b0 = aX
	b1 = aY
	b2 = aZ
Y:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(t == 5) != 0 {
		goto Z
	}
aa:
	dT = m.G1
	if dT == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 44
	ch = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	co = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ci
	aB = cs
	a5 = cj
	a6 = ck
	a7 = cl
	a8 = cm
	a9 = cn
	ba = co
	S = cp
	aC = cq
	s = cr
	goto h
a:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = R
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = Q
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 44
	m.StepsLeft = b
	return 0
i:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	t = cz
	goto j
k:
	cB = m.G0
	aD = cB - 32
	m.G0 = aD
	aE = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	bb = aE + 16
	b9 = *(*int64)(unsafe.Add(a, uint32(bb)))
	bc = aE + 17
	a4 = b9 & 1
	cC = base.B2i32(a4 == 0)
	if a4 == 0 {
		goto ac
	}
	bd = bc
ad:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	i = aE
	ae = bb
	o = aD
	af = cD & 48
	aF = bc
	ag = cC
	u = aD
	ca = a4
	goto l
ac:
	bd = base.I32_wrap_i64(b9)
	goto ad
m:
	if af == 0 {
		goto ae
	}
	ah = u + 12
	p = 0
	n = *(*int64)(unsafe.Add(a, uint32(i+16)))
	d = base.I32_wrap_i64(n)
	if n&1 == 0 {
		goto af
	}
	be = i + 17
ag:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if d&1 == 0 {
		goto ah
	}
	ai = base.I32_wrap_i64(int64(uint64(n)>>48)) & 255
	if T&16 != 0 {
		goto ai
	}
	aj = p
aj:
	aG = int32(uint32(d)>>1) & 127
	if T&32 == 0 {
		A = p
		B = aG
		C = aj
		D = ai
		goto b
	}
	bg = base.I32_wrap_i64(int64(uint64(n) >> 8))
	bh = base.I32_wrap_i64(int64(uint64(n)>>56)) + int32(uint32(d)>>24) + base.I32_wrap_i64(int64(uint64(n)>>32))&255 + int32(uint32(bg)>>2)&1
	if bg&16 == 0 {
		A = bh
		B = aG
		C = aj
		D = ai
		goto b
	}
	A = base.I32_wrap_i64(int64(uint64(n)>>48))&255 + bh + 1
	B = aG
	C = aj
	D = ai
b:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(ah))) = D
	bl = 1
	cb = *(*int64)(unsafe.Add(a, uint32(ae)))
	bm = base.I32_wrap_i64(cb)
	h = bm
	aH = bm & bl
	ak = bl
	cc = cb
	goto n
ae:
	aR = c
	az = 0
	aS = ae
	aT = o
	aU = af
	aV = aF
	aW = ag
	aX = S
	aY = aC
	aZ = s
	goto d
af:
	be = d
	goto ag
e:
	cI = *(*int32)(unsafe.Add(a, uint32(d+36)))
	A = cI
	B = V
	C = bk
	D = U
	goto b
ak:
	bi = 32
	bj = *(*int32)(unsafe.Add(a, uint32(d+bi)))
	if T&bi == 0 {
		A = p
		B = V
		C = bj
		D = U
		goto b
	}
	bk = bj
	goto e
ah:
	if d == -24 {
		U = p
		V = 0
		goto f
	}
	bf = 0
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if cF&48 == bf {
		U = p
		V = bf
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d+24)))
	cH = *(*int32)(unsafe.Add(a, uint32(d+28)))
	U = cG
	V = cH
f:
	if T&16 != 0 {
		goto ak
	}
	if T&32 != 0 {
		bk = p
		goto e
	}
	A = p
	B = V
	C = p
	D = U
	goto b
ai:
	aj = base.I32_wrap_i64(int64(uint64(n)>>56)) + int32(uint32(d)>>24) + base.I32_wrap_i64(int64(uint64(n)>>32))&255 + int32(uint32(d)>>10)&1 + ai
	goto aj
o:
	if aH == 0 {
		goto al
	}
	W = int32(uint32(h)>>1) & 127
	aI = ag
	aJ = base.I32_wrap_i64(int64(uint64(cc)>>48)) & 255
am:
	v = aJ - W
	am = 0
	bp = base.B2i32(aJ == W)
	if bp == am {
		goto an
	}
	aK = i
	aL = bp
	an = am
ao:
	if v == 0 {
		goto ap
	}
	if 1073741824 <= uint32(v) {
		bU = c
		bV = aK
		bW = aL
		bX = o
		a0 = v
		bY = W
		bZ = aI
		b0 = an
		b1 = am
		b2 = s
		goto Y
	}
	bs = o - (v<<2+15)&-16
	m.G0 = bs
	bt = 0
	bu = v
	X = v
	bv = W
	bw = aI
	Y = an
	Z = bs
	aa = c + 12
	goto p
aq:
	al = 0
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	cL = base.B2i32(bo&48 == al)
	if bo&48 == al {
		ar = i
		as = h
		at = o
		au = cL
		j = ak
		av = S
		k = bn
		r = s
		l = al
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h+28)))
	cN = *(*int32)(unsafe.Add(a, uint32(h+24)))
	W = cM
	aI = al
	aJ = cN
	goto am
al:
	bn = 0
	cK = base.B2i32(h != -24)
	if h != -24 {
		goto aq
	}
	ar = i
	as = h
	at = o
	au = cK
	j = ak
	av = S
	k = bn
	r = s
	l = 0
	goto c
an:
	bq = *(*int32)(unsafe.Add(a, uint32(i+24)))
	cO = *(*int32)(unsafe.Add(a, uint32(i+8)))
	br = cO << 2
	aK = br
	aL = bq
	an = bq + br
	goto ao
ap:
	ar = aK
	as = aL
	at = o
	au = v
	j = 1
	av = an
	k = am
	r = s
	l = 0
	goto c
r:
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	cS = *(*int32)(unsafe.Add(a, uint32(w+Y)))
	ao = u + 28
	q = cR
	x = cS
	goto s
t:
	m.StepsLeft = b - 1
	cU = Fn9298(m, q, x, ao)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		G = c
		H = w
		I = ab
		J = ao
		K = X
		L = q
		N = x
		O = Y
		P = Z
		Q = aa
		R = 0
		goto a
	}
	aM = cU
	goto u
v:
	aN = aM
	goto w
x:
	if aN == 0 {
		goto ar
	}
as:
	cY = *(*int32)(unsafe.Add(a, uint32(q+12)))
	ap = cY
	goto y
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if 0 <= bB {
		aq = bB
		bE = q
		goto B
	}
	goto as
z:
	m.StepsLeft = b - 1
	c0 = Fn9301(m, q, x, ap)
	a = m.M
	b = m.StepsLeft
	bC = 1
	c1 = m.G1
	if c1 == bC {
		G = c
		H = w
		I = ab
		J = ap
		K = X
		L = q
		N = x
		O = Y
		P = Z
		Q = aa
		R = bC
		goto a
	}
	bD = c0
	goto A
C:
	aO = w + Z
	*(*int32)(unsafe.Add(a, uint32(aO))) = aq
	bF = w + 4
	aP = ab - 1
	if aP != 0 {
		w = bF
		ab = aP
		bx = aq
		by = aO
		bz = x
		goto q
	}
	bG = bF
	bH = aP
	bI = aO
	goto D
E:
	bJ = bI
	bK = x
	goto F
G:
	bL = 12
	bM = c + bL
	c5 = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(c5)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+bL)))
	bP = bO & 3
	aQ = bO
	aw = bM
	ac = bN
	y = base.B2i32(bP == 0)
	z = bP
	goto H
I:
	if y != 0 {
		ad = aQ
		E = ac
		goto O
	}
	ax = 4 - z
	goto J
K:
	m.StepsLeft = b - 1
	c8 = Fn9433(m, ac, 19361303, ax)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		G = c
		H = ax
		I = aw
		J = ac
		K = y
		L = j
		N = l
		O = z
		P = k
		Q = r
		R = 2
		goto a
	}
	bQ = c8
	goto L
M:
	db = *(*int32)(unsafe.Add(a, uint32(aw)))
	bR = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	bS = dc
	bT = bR
	goto N
P:
	F = aw
	goto Q
R:
	m.StepsLeft = b - 1
	df = Fn9433(m, E, F, 16)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		G = c
		H = ad
		I = F
		J = E
		K = y
		L = j
		N = l
		O = z
		P = k
		Q = r
		R = 3
		goto a
	}
	goto S
T:
	if j != 0 {
		aR = c
		az = ad
		aS = F
		aT = E
		aU = y
		aV = j
		aW = l
		aX = z
		aY = k
		aZ = r
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	ay = dj
	goto U
V:
	m.StepsLeft = b - 1
	dl = Fn9433(m, ay, k, l)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		G = ay
		H = ad
		I = F
		J = E
		K = y
		L = j
		N = l
		O = z
		P = k
		Q = r
		R = 4
		goto a
	}
	goto W
X:
	m.G0 = u + 32
	m.StepsLeft = b
	return az
Z:
	b3 = 0
	dp = m.G1
	if dp == 2 {
		goto at
	}
	a1 = 4
	b5 = b3
au:
	dw = m.G1
	if dw == 2 {
		goto av
	}
	b6 = b3
aw:
	dD = m.G1
	if dD == 0 {
		goto ax
	}
	a2 = a1
	a3 = b5
ay:
	dG = m.G1
	b7 = 0
	if base.B2i32(dG == b7)|base.B2i32(b6 == b7) != 0 {
		goto az
	}
aA:
	dI = m.G1
	if dI == 0 {
		goto aB
	}
aC:
	dS = m.G1
	if dS == 1 {
		G = bU
		H = bV
		I = bW
		J = bX
		K = a0
		L = bY
		N = bZ
		O = b0
		P = b1
		Q = b2
		R = 5
		goto a
	}
	goto aa
at:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 8
	dt = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(b4)))
	dv = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	a1 = du
	b5 = dv
	goto au
aD:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = a2
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = a3
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 8
	goto aC
av:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	b6 = dC
	goto aw
ax:
	dE = m.G0
	aA = dE - 16
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA))) = a1
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = a0
	dF = *(*int32)(unsafe.Add(a, _consts[16]))
	a2 = dF
	a3 = aA
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4959(m, a2, 16960390, a3)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto aD
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aH, aI, aJ, aK, aL, g, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var k, F, r, l, p, i, ab, ac, ad, aV, aW, aX, aY, aZ, a0, a1 int32
	var G, a2, a3, d, H, ae, e, s, n, j, af, a4, t, I, a5, ag int32
	var u, J, v, K, ah, L, a6, ai, N, w, O, a7, aj, ak, a8, P int32
	var a9, al, x, Q, y, z, ba, A, R, am, bb, bc, B, C, S, an int32
	var bd, be, ao, D, T, f, bf, ap, bg, bh, c, bi, bj, aq, ar, as int32
	var bk, bl, at, au, av, U, V, bm, aw, bn, bo, o, W, bp, E, X int32
	var bq, ax, br, ay, Y, bs, Z, bt, bu, bv, bw, az, bx, aa, aA, aB int32
	var by, bz, aC, aD, aE, aF, bA, bB, bC, bD, bE, bF, h, bG, bH, bI int32
	var aG int64
	_ = ba
	q = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	k = l0
	F = l1
	r = l2
	l = l3
	p = l4
	i = l5
	ab = q
	ac = q
	ad = q
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	G = q
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	D = ab
	T = ac
	f = ad
l:
	bf = m.G1
	ap = 0
	if base.B2i32(bf == ap)|base.B2i32(G == ap) != 0 {
		goto m
	}
	c = T
n:
	bi = m.G1
	if bi == 0 {
		goto o
	}
	U = l
	V = D
p:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(G == 1) != 0 {
		goto q
	}
r:
	bo = m.G1
	if bo == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 36
	aL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = aM
	F = aU
	r = aN
	l = aO
	p = aP
	i = aQ
	ab = aR
	ac = aS
	ad = aT
	goto h
d:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aF
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = f
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 36
	m.StepsLeft = b
	return
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	G = a1
	goto j
k:
	a3 = m.G0
	d = a3 - 16
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	ae = 8
	e = *(*int32)(unsafe.Add(a, uint32(r+ae)))
	s = *(*int32)(unsafe.Add(a, uint32(i+60)))
	n = *(*int32)(unsafe.Add(a, uint32(s+ae)))
	j = *(*int32)(unsafe.Add(a, uint32(i+112)))
	af = n + j<<2
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(a4) <= uint32(e) {
		goto u
	}
	ai = j - 8
	if uint32(j) < uint32(ai) {
		goto v
	}
	N = ai
w:
	w = j
	O = af - 4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = base.B2i32(uint32(w) <= uint32(N))
	if uint32(w) <= uint32(N) {
		P = a7
		goto b
	}
	aj = w - 1
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	a8 = base.B2i32(uint32(e) < uint32(ak))
	if uint32(e) < uint32(ak) {
		w = aj
		O = O - 4
		goto x
	}
	B = aj
	C = a8
c:
	*(*int32)(unsafe.Add(a, uint32(i+112))) = B
	S = C
e:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	if bd&16 != 0 {
		goto y
	}
	ao = an
z:
	D = ao + 44
	T = S
	f = d
	goto l
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	al = *(*int32)(unsafe.Add(a, uint32(s+8)))
	x = 0
	Q = a9 - 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(uint32(Q-x)>>1) + x
	z = *(*int32)(unsafe.Add(a, uint32(al+y<<2)))
	if e == z {
		goto B
	}
	ba = base.B2i32(uint32(z) < uint32(e))
	if uint32(z) < uint32(e) {
		goto C
	}
	A = x
D:
	if uint32(z) < uint32(e) {
		goto E
	}
	R = y - 1
F:
	if uint32(A) <= uint32(R) {
		x = A
		Q = R
		goto A
	}
	am = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = am + H
	bb = *(*int32)(unsafe.Add(a, uint32(al+am<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e - bb
G:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	B = bc - H
	C = P
	goto c
u:
	t = j + 1
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(I) <= uint32(t) {
		S = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t<<2+n)))
	if uint32(e) < uint32(a5) {
		S = n
		goto e
	}
	ag = j + 9
	if uint32(ag) < uint32(I) {
		goto H
	}
	u = I
I:
	if uint32(u) <= uint32(t) {
		P = n
		goto b
	}
	J = n + j<<2 + 4
	v = t
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(e) < uint32(K) {
		goto K
	}
	ah = base.B2i32(e != K)
	if ah == 0 {
		goto L
	}
	L = v + 1
	a6 = base.B2i32(u != L)
	if u != L {
		J = J + 4
		v = L
		goto J
	}
	P = a6
	goto b
H:
	u = ag
	goto I
K:
	B = v - 1
	C = K
	goto c
L:
	B = v
	C = ah
	goto c
v:
	N = 0
	goto w
B:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = H + y
	goto G
C:
	A = y + 1
	goto D
E:
	R = Q
	goto F
y:
	be = *(*int32)(unsafe.Add(a, uint32(k+8)))
	ao = be
	goto z
m:
	m.StepsLeft = b - 1
	bg = Fn6656(m, D, 36)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		aC = l
		aD = D
		aE = T
		aF = 0
		goto d
	}
	c = bg
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	bj = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aq = bj + 68
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + 1
	aG = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+24))) = aG
	*(*int64)(unsafe.Add(a, uint32(c+16))) = aG
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ar
	as = c + 32
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bl = bk & 192
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bl)
	if l != 0 {
		goto M
	}
	at = c
N:
	if p != 0 {
		goto O
	}
	au = c
P:
	if l != 0 {
		goto Q
	}
	av = p
R:
	U = av
	V = at
	goto p
M:
	at = l
	goto N
O:
	au = p
	goto P
Q:
	av = au
	goto R
q:
	m.StepsLeft = b - 1
	Fn6940(m, k, f, r, V, U, i)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bn = m.G1
	if bn == aw {
		aC = U
		aD = V
		aE = c
		aF = aw
		goto d
	}
	goto r
s:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o == 0 {
		goto a
	}
	W = o
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	E = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if bp&-2 == 2 {
		goto T
	}
	if E != 0 {
		W = E
		goto S
	}
a:
	bw = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bw != 0 {
		goto U
	}
	aa = o
V:
	if aa == 0 {
		goto f
	}
	aA = F + 12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB+4))) = aa
	by = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(aA))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(bz+8))) = aB
f:
	m.G0 = f + 16
	goto t
T:
	if E != 0 {
		goto W
	}
X:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if br&-2 != 2 {
		goto Y
	}
	Z = o
Z:
	bt = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if bt != 23 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if c == bv {
		goto f
	}
	goto a
W:
	X = E
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	if bq&-2 == 2 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if ax != 0 {
		X = ax
		goto aa
	}
	goto X
Y:
	ay = o
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bs&-2 != 2 {
		ay = Y
		goto ab
	}
	Z = Y
	goto Z
U:
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(az+4))) = c
	*(*int32)(unsafe.Add(a, uint32(c+8))) = az
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	bx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = bx
	goto V
}
func Fn7328(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, da, db, dc, dd, de, v, df, dg, dh, di, dj, Y, Z, bq, br int32
	var N, dk, dl, dm, dn, do, dp, dq, g, dr, ds, bs, O, h, dt, bt int32
	var du, aa, ab, dv, bu, aM, dw, dx, dy, dz, dA, B, dB, dC, dD, dE int32
	var dF, dG, aN, ac, ad, ae, bv, bw, dH, dI, dJ, dK, dL, dM, dN, aO int32
	var dO, dP, aP, bx, dQ, dR, dS, af, ag, aQ, dT, by, bz, dU, dV, k int32
	var dW, dX, bA, ah, ai, aR, dY, bB, bC, bD, dZ, bE, bF, bG, bH, d0 int32
	var bI, d1, d2, bJ, bK, bL, bM, d3, d4, d5, d6, d7, d8, C, d9, ea int32
	var eb, bN, ec, e, ed, ee, bO, aS, ef, bP, eg, eh, D, i, ei, aj int32
	var ej, P, bQ, aT, ek, ak, el, bR, E, w, em, en, aU, bS, bT, eo int32
	var al, am, an, ep, aV, eq, er, es, et, eu, F, ev, ew, ex, ey, ez int32
	var eA, aW, ao, ap, aq, bU, bV, eB, eC, eD, eE, eF, eG, eH, aX, eI int32
	var eJ, aY, bW, eK, eL, eM, ar, as, aZ, eN, bX, bY, eO, eP, l, eQ int32
	var eR, bZ, at, au, a0, eS, b0, b1, b2, eT, b3, b4, b5, b6, eU, b7 int32
	var eV, eW, b8, b9, ca, cb, eX, eY, eZ, e0, e1, e2, G, e3, e4, e5 int32
	var cc, e6, f, e7, cd, e8, H, x, I, e9, fa, ce, cf, fb, cg, fc int32
	var fd, fe, ff, fg, a1, fh, fi, fj, av, y, a2, fk, fl, fm, fn, fo int32
	var fp, fq, Q, fr, ch, fs, ft, R, fu, fv, ci, fw, fx, cj, fy, ck int32
	var cl, aw, fz, fA, fB, ax, fC, fD, fE, cm, fF, ay, az, aA, fG, fH int32
	var fI, fJ, fK, fL, a3, fM, fN, fO, cn, fP, a4, fQ, co, fR, fS, fT int32
	var fU, aB, aC, fV, a5, fW, fX, fY, fZ, f0, J, f1, f2, f3, f4, f5 int32
	var f6, a6, aD, aE, aF, cp, cq, f7, f8, f9, ga, gb, gc, gd, a7, ge int32
	var gf, a8, cr, gg, gh, gi, aG, aH, a9, gj, cs, ct, gk, gl, n, gm int32
	var gn, cu, aI, aJ, ba, gp, cv, cw, cx, gq, cy, cz, cA, cB, gr, cC int32
	var gs, gt, cD, cE, cF, cG, gu, gv, gw, gx, gy, gz, K, gA, gB, gC int32
	var cH, gD, j, gE, cI, gF, cJ, cK, cL, S, bb, bc, gG, gH, gI, cM int32
	var T, bd, be, gJ, aK, gK, gL, cN, cO, bf, gM, cP, gN, gO, gP, gQ int32
	var gR, cQ, gS, bg, gT, gU, gV, gW, gX, gY, gZ, bh, g0, cR, g1, g2 int32
	var aL, g3, g4, cS, g5, cT, g6, cU, cV, g7, g8, g9, ha, hb, hc, cW int32
	var hd, he, hf, cX, hg, cY, U, hh, cZ, hi, hj, hk, c0, d, hl, o int32
	var p, q, r, s, hm, hn, ho, hp, hq, hr, z, hs, ht, hu int32
	var c1, hv, hw, c2, V, c3, c, hx, c4, bi, W, hy, L, c5, bj, bk float64
	var c6, c7, bl, bm, bn, bo, c8, A, hz, bp, t, u float64
	var c9 int64
	X = 0
	c1 = float64(0)
	da = m.G1
	if da == 2 {
		goto s
	}
	Y = l0
	Z = l1
	bq = X
	c2 = c1
	br = X
	V = c1
	N = X
t:
	dk = m.G1
	if dk == 2 {
		goto u
	}
	g = X
v:
	dr = m.G1
	if dr == 0 {
		goto w
	}
	O = bq
	c = c2
	h = br
x:
	dt = m.G1
	if dt == 0 {
		goto y
	}
	aa = Y
	ab = Z
z:
	dv = m.G1
	bu = 0
	if base.B2i32(dv == bu)|base.B2i32(g == bu) != 0 {
		goto A
	}
	e = aa
B:
	ed = m.G1
	if ed == 0 {
		goto C
	}
	aS = ab
D:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
F:
	eh = m.G1
	if eh == 0 {
		d = e
		goto a
	}
	D = e
	i = aS
G:
	ei = m.G1
	if ei != 0 {
		goto H
	}
	aj = base.B2i32(i <= 0)
I:
	ej = m.G1
	if ej == 0 {
		goto J
	}
	E = aj
	W = V
	w = N
K:
	em = m.G1
	if em == 0 {
		goto L
	}
	al = D
	am = i
	an = E
M:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
	f = al
O:
	e7 = m.G1
	if e7 == 0 {
		goto P
	}
	H = f
	x = am
	I = an
g:
	e9 = m.G1
	fa = m.G1
	if fa != 0 {
		goto Q
	}
	ce = base.B2i32(uint32(x) < 15)
R:
	if ce != 0 {
		goto S
	}
	cf = 1
T:
	if cf != 0 {
		goto U
	}
	co = H
V:
	fR = m.G1
	if fR == 0 {
		goto W
	}
	aB = co
	aC = x
	L = W
X:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(g == 4) != 0 {
		goto Y
	}
	j = aB
Z:
	gE = m.G1
	if gE == 0 {
		goto aa
	}
	cK = aC
	cL = I
	c6 = c
	c7 = L
ab:
	S = j
	bb = cK
	bc = cL
	bl = c6
	bm = c7
ac:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
ae:
	gI = m.G1
	if gI == 0 {
		d = S
		goto a
	}
	cM = S
	T = bb
	bd = bc
	bn = bl
	bo = bm
	be = w
af:
	gJ = m.G1
	if gJ == 0 {
		goto ag
	}
	aK = cM
	A = bn
ah:
	gK = m.G1
	if gK == 0 {
		goto ai
	}
	bf = aK
aj:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(g == 6) != 0 {
		goto ak
	}
	cY = bf
al:
	U = cY
am:
	hh = m.G1
	cZ = 0
	if base.B2i32(hh == cZ)&base.B2i32(cZ <= T) != 0 {
		d = U
		goto a
	}
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(g == 7) != 0 {
		goto an
	}
	c0 = U
ao:
	d = c0
a:
	hl = m.G1
	if hl == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 36
	de = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(v)))
	dg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hv = *(*float64)(unsafe.Add(a, uint32(v)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(v)+20))
	hw = *(*float64)(unsafe.Add(a, uint32(v)+24))
	di = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Y = df
	Z = dj
	bq = dg
	c2 = hv
	br = dh
	V = hw
	N = di
	goto t
b:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = s
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(z)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = h
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = r
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 36
	m.StepsLeft = b
	return 0
u:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	g = dq
	goto v
w:
	ds = m.G0
	bs = ds - 16
	m.G0 = bs
	c3 = *(*float64)(unsafe.Add(a, uint32(Y+12)))
	O = base.F64_ne(c3, float64(0))
	c = c3
	h = bs
	goto x
y:
	if O != 0 {
		D = Y
		i = Z
		goto G
	}
	if Z <= 0 {
		d = 1
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bt
	du = *(*int32)(unsafe.Add(a, _consts[44]))
	aa = bt
	ab = du
	goto z
A:
	aM = 0
	dw = m.G1
	if dw == 2 {
		goto aq
	}
	aN = aa
	ac = ab
	ad = 4
	ae = 20
	bv = aM
	bw = aM
ar:
	dH = m.G1
	if dH == 2 {
		goto as
	}
	aO = aM
at:
	dO = m.G1
	if dO == 0 {
		goto au
	}
	af = aN
	ag = bv
	aQ = bw
av:
	dT = m.G1
	by = 0
	if base.B2i32(dT == by)|base.B2i32(aO == by) != 0 {
		goto aw
	}
	k = af
ax:
	dW = m.G1
	dX = m.G1
	if dX != 0 {
		goto ay
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if k&3 != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if ah&31 != 26 {
		goto d
	}
	if ah&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ah & -131078
	bC = ah
	bD = bA
az:
	dZ = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	bE = bC
	bF = bD
	bG = base.B2i32(dZ&64 == 0)
aA:
	if bG != 0 {
		goto aB
	}
	bH = 1
aC:
	if bH != 0 {
		goto aD
	}
aE:
	d2 = m.G1
	if d2 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ec = m.G1
	if ec == 1 {
		o = aa
		p = ab
		q = O
		t = c
		u = V
		r = N
		s = 0
		goto b
	}
	e = bN
	goto B
aq:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 24
	dA = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(B)))
	dC = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(B)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aN = dB
	ac = dG
	ad = dC
	ae = dD
	bv = dE
	bw = dF
	goto ar
i:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bM
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aQ
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 24
	bN = 0
	goto h
as:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aO = dN
	goto at
au:
	dP = m.G0
	aP = dP - 16
	m.G0 = aP
	bx = 12
	dQ = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+bx)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR+328)))
	af = dS
	ag = aP
	aQ = aP + bx
	goto av
aw:
	bz = 1
	m.StepsLeft = b - 1
	dU = Fn5519(m, af, ac, ad, bz, ae, aQ)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == bz {
		bJ = af
		bK = ad
		bL = ae
		bM = 0
		goto i
	}
	k = dU
	goto ax
ay:
	bE = ad
	bF = ae
	bG = ac
	goto aA
d:
	ai = int32(uint32(bA-12) >> 2)
	aR = 127
	dY = base.B2i32(uint32(ai) < uint32(aR))
	if uint32(ai) < uint32(aR) {
		goto aG
	}
	bB = aR
aH:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = bB<<19 | 1610612736
	bC = dY
	bD = ai
	goto az
aG:
	bB = ai
	goto aH
aB:
	bH = dW
	goto aC
aD:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(aO == 1) != 0 {
		goto aI
	}
aJ:
	goto aE
aI:
	m.StepsLeft = b - 1
	Fn5520(m, k)
	a = m.M
	b = m.StepsLeft
	bI = 1
	d1 = m.G1
	if d1 == bI {
		bJ = k
		bK = bE
		bL = bF
		bM = bI
		goto i
	}
	goto aJ
aF:
	m.G0 = ag + 16
	bN = k
	goto h
C:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = c
	if e == 0 {
		d = e
		goto a
	}
	if e&3 != 0 {
		d = e
		goto a
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bO = ee & 8
	if bO != 0 {
		d = e
		goto a
	}
	aS = bO
	goto D
E:
	m.StepsLeft = b - 1
	Fn10463(m, e)
	a = m.M
	b = m.StepsLeft
	bP = 1
	eg = m.G1
	if eg == bP {
		o = e
		p = aS
		q = O
		t = c
		u = V
		r = N
		s = bP
		goto b
	}
	goto F
H:
	aj = O
	goto I
J:
	if aj != 0 {
		cM = D
		T = i
		bd = aj
		bn = c
		bo = V
		be = N
		goto af
	}
	P = h + 8
	c9 = base.I64_reinterpret_f64(c)
	bQ = 2047
	aT = base.I32_wrap_i64(int64(uint64(c9)>>52)) & bQ
	if aT != bQ {
		goto aK
	}
	c4 = c
aL:
	bi = c4
j:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < ak {
		goto aM
	}
	el = base.I32_div_u_s(0-ak, int32(3))
	bR = el ^ -1
aN:
	if 17-bR <= i {
		d = D
		goto a
	}
	E = ak
	W = bi
	w = base.B2i32(base.F64_gt(c, float64(0)) == 0)
	goto K
aK:
	if aT != 0 {
		*(*int32)(unsafe.Add(a, uint32(P))) = aT - 1022
		c4 = base.F64_reinterpret_i64(c9&-9218868437227405313 | 4602678819172646912)
		goto aL
	}
	if base.F64_eq(c, float64(0)) == 0 {
		m.StepsLeft = b - 1
		hx = Fn12489(m, base.F64_mul(c, float64(1.8446744073709552e+19)), P)
		a = m.M
		b = m.StepsLeft
		ek = *(*int32)(unsafe.Add(a, uint32(P)))
		*(*int32)(unsafe.Add(a, uint32(P))) = ek + -64
		bi = hx
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	bi = c
	goto j
aM:
	bR = int32(uint32(ak) >> 2)
	goto aN
L:
	if w != 0 {
		H = D
		x = i
		I = E
		goto g
	}
	if 0 < E {
		goto aO
	}
	aU = int32(uint32(0-E) >> 2)
aP:
	bS = base.B2i32(aU <= i)
	if aU <= i {
		H = D
		x = i
		I = bS
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bT
	eo = *(*int32)(unsafe.Add(a, _consts[44]))
	al = bT
	am = eo
	an = bS
	goto M
aO:
	en = base.I32_div_u_s(E, int32(3))
	aU = en ^ -1
	goto aP
N:
	aV = 0
	eq = m.G1
	if eq == 2 {
		goto aQ
	}
	aW = al
	ao = am
	ap = 4
	aq = 20
	bU = aV
	bV = aV
aR:
	eB = m.G1
	if eB == 2 {
		goto aS
	}
	aX = aV
aT:
	eI = m.G1
	if eI == 0 {
		goto aU
	}
	ar = aW
	as = bU
	aZ = bV
aV:
	eN = m.G1
	bX = 0
	if base.B2i32(eN == bX)|base.B2i32(aX == bX) != 0 {
		goto aW
	}
	l = ar
aX:
	eQ = m.G1
	eR = m.G1
	if eR != 0 {
		goto aY
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if l&3 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if at&31 != 26 {
		goto e
	}
	if at&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at & -131078
	b1 = at
	b2 = bZ
aZ:
	eT = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	b3 = b1
	b4 = b2
	b5 = base.B2i32(eT&64 == 0)
a0:
	if b5 != 0 {
		goto a1
	}
	b6 = 1
a2:
	if b6 != 0 {
		goto a3
	}
a4:
	eW = m.G1
	if eW == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e6 = m.G1
	if e6 == 1 {
		o = al
		p = am
		q = an
		t = c
		u = W
		r = w
		s = 2
		goto b
	}
	f = cc
	goto O
aQ:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 24
	eu = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(F)))
	ew = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aW = ev
	ao = eA
	ap = ew
	aq = ex
	bU = ey
	bV = ez
	goto aR
l:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = cb
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aZ
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 24
	cc = 0
	goto k
aS:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aX = eH
	goto aT
aU:
	eJ = m.G0
	aY = eJ - 16
	m.G0 = aY
	bW = 12
	eK = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+bW)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL+328)))
	ar = eM
	as = aY
	aZ = aY + bW
	goto aV
aW:
	bY = 1
	m.StepsLeft = b - 1
	eO = Fn5519(m, ar, ao, ap, bY, aq, aZ)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == bY {
		b8 = ar
		b9 = ap
		ca = aq
		cb = 0
		goto l
	}
	l = eO
	goto aX
aY:
	b3 = ap
	b4 = aq
	b5 = ao
	goto a0
e:
	au = int32(uint32(bZ-12) >> 2)
	a0 = 127
	eS = base.B2i32(uint32(au) < uint32(a0))
	if uint32(au) < uint32(a0) {
		goto a6
	}
	b0 = a0
a7:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = b0<<19 | 1610612736
	b1 = eS
	b2 = au
	goto aZ
a6:
	b0 = au
	goto a7
a1:
	b6 = eQ
	goto a2
a3:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aX == 1) != 0 {
		goto a8
	}
a9:
	goto a4
a8:
	m.StepsLeft = b - 1
	Fn5520(m, l)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eV = m.G1
	if eV == b7 {
		b8 = l
		b9 = b3
		ca = b4
		cb = b7
		goto l
	}
	goto a9
a5:
	m.G0 = as + 16
	cc = l
	goto k
P:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 0
	if f == 0 {
		d = f
		goto a
	}
	if f&3 != 0 {
		d = f
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	e8 = base.B2i32(cd&8 == 0)
	if cd&8 == 0 {
		S = f
		bb = e8
		bc = an
		bl = c
		bm = W
		goto ac
	}
	d = f
	goto a
Q:
	ce = I
	goto R
S:
	cf = e9
	goto T
U:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(g == 3) != 0 {
		goto ba
	}
	a4 = H
bb:
	fQ = m.G1
	if fQ == 0 {
		d = a4
		goto a
	}
	co = a4
	goto V
ba:
	cg = 0
	fc = m.G1
	if fc == 2 {
		goto bc
	}
	av = H
	y = x
	a2 = cg
bd:
	fk = m.G1
	if fk == 2 {
		goto be
	}
	Q = cg
bf:
	fr = m.G1
	ch = 0
	if base.B2i32(fr == ch)|base.B2i32(Q == ch) != 0 {
		goto bg
	}
	R = av
bh:
	fu = m.G1
	fv = m.G1
	if fv != 0 {
		goto bi
	}
	ci = base.B2i32(y+1073741824 < 0)
bj:
	if fu|ci != 0 {
		goto bk
	}
	cl = 1
	aw = y<<(uint(cl)%32) | cl
bl:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(Q == 2) != 0 {
		goto bm
	}
	ax = R
bn:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(Q == 3) != 0 {
		goto bo
	}
	cm = ax
bp:
	fF = m.G1
	if fF == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fP = m.G1
	if fP == 1 {
		o = H
		p = x
		q = I
		t = c
		u = W
		r = w
		s = 3
		goto b
	}
	a4 = cn
	goto bb
bc:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 12
	fg = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(a1)))
	fi = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	av = fh
	y = fj
	a2 = fi
	goto bd
c:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = aA
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ay
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a2
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 12
	cn = 0
	goto m
be:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	Q = fq
	goto bf
bg:
	m.StepsLeft = b - 1
	fs = Fn8553(m, av)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		ay = av
		az = y
		aA = 0
		goto c
	}
	R = fs
	goto bh
bi:
	ci = a2
	goto bj
bk:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(Q == 1) != 0 {
		goto br
	}
	ck = y
bs:
	aw = ck
	goto bl
br:
	m.StepsLeft = b - 1
	fx = Fn4118(m, y)
	a = m.M
	b = m.StepsLeft
	cj = 1
	fy = m.G1
	if fy == cj {
		ay = R
		az = y
		aA = cj
		goto c
	}
	ck = fx
	goto bs
bm:
	m.StepsLeft = b - 1
	fA = Fn8551(m, R, aw, 4073)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		ay = R
		az = aw
		aA = 2
		goto c
	}
	ax = fA
	goto bn
bo:
	m.StepsLeft = b - 1
	fD = Fn8543(m, ax)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		ay = ax
		az = aw
		aA = 3
		goto c
	}
	cm = fD
	goto bp
bq:
	cn = cm
	goto m
W:
	fS = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fS
	m.StepsLeft = b - 1
	hy = Fn12502(m, float64(10), base.F64_convert_i32_u(x))
	a = m.M
	b = m.StepsLeft
	fT = *(*int32)(unsafe.Add(a, _consts[44]))
	fU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = fU
	aC = fT
	L = hy
	goto X
Y:
	a5 = 0
	fW = m.G1
	if fW == 2 {
		goto bt
	}
	a6 = aB
	aD = aC
	aE = 4
	aF = 20
	cp = a5
	cq = a5
bu:
	f7 = m.G1
	if f7 == 2 {
		goto bv
	}
	a7 = a5
bw:
	ge = m.G1
	if ge == 0 {
		goto bx
	}
	aG = a6
	aH = cp
	a9 = cq
by:
	gj = m.G1
	cs = 0
	if base.B2i32(gj == cs)|base.B2i32(a7 == cs) != 0 {
		goto bz
	}
	n = aG
bA:
	gm = m.G1
	gn = m.G1
	if gn != 0 {
		goto bB
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if n&3 != 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if aI&31 != 26 {
		goto f
	}
	if aI&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aI & -131078
	cw = aI
	cx = cu
bC:
	gq = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	cy = cw
	cz = cx
	cA = base.B2i32(gq&64 == 0)
bD:
	if cA != 0 {
		goto bE
	}
	cB = 1
bF:
	if cB != 0 {
		goto bG
	}
bH:
	gt = m.G1
	if gt == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gD = m.G1
	if gD == 1 {
		o = aB
		p = aC
		q = I
		t = c
		u = L
		r = w
		s = 4
		goto b
	}
	j = cH
	goto Z
bt:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 24
	f0 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(J)))
	f2 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	f5 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	f6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a6 = f1
	aD = f6
	aE = f2
	aF = f3
	cp = f4
	cq = f5
	goto bu
o:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = cG
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(K))) = cD
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cF
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = a9
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 24
	cH = 0
	goto n
bv:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	a7 = gd
	goto bw
bx:
	gf = m.G0
	a8 = gf - 16
	m.G0 = a8
	cr = 12
	gg = *(*int32)(unsafe.Add(a, uint32(a6+28)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+cr)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh+328)))
	aG = gi
	aH = a8
	a9 = a8 + cr
	goto by
bz:
	ct = 1
	m.StepsLeft = b - 1
	gk = Fn5519(m, aG, aD, aE, ct, aF, a9)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == ct {
		cD = aG
		cE = aE
		cF = aF
		cG = 0
		goto o
	}
	n = gk
	goto bA
bB:
	cy = aE
	cz = aF
	cA = aD
	goto bD
f:
	aJ = int32(uint32(cu-12) >> 2)
	ba = 127
	gp = base.B2i32(uint32(aJ) < uint32(ba))
	if uint32(aJ) < uint32(ba) {
		goto bJ
	}
	cv = ba
bK:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = cv<<19 | 1610612736
	cw = gp
	cx = aJ
	goto bC
bJ:
	cv = aJ
	goto bK
bE:
	cB = gm
	goto bF
bG:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(a7 == 1) != 0 {
		goto bL
	}
bM:
	goto bH
bL:
	m.StepsLeft = b - 1
	Fn5520(m, n)
	a = m.M
	b = m.StepsLeft
	cC = 1
	gs = m.G1
	if gs == cC {
		cD = n
		cE = cy
		cF = cz
		cG = cC
		goto o
	}
	goto bM
bI:
	m.G0 = aH + 16
	cH = n
	goto n
aa:
	c5 = base.F64_floor(base.F64_mul(L, c))
	bj = base.F64_div(base.F64_add(c5, float64(1)), L)
	cI = base.F64_gt(bj, c)
	if cI != 0 {
		goto bN
	}
	bk = bj
bO:
	*(*float64)(unsafe.Add(a, uint32(j+12))) = bk
	if j == 0 {
		d = j
		goto a
	}
	if j&3 != 0 {
		d = j
		goto a
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	cJ = gF & 8
	if cJ != 0 {
		d = j
		goto a
	}
	cK = cJ
	cL = cI
	c6 = bk
	c7 = bj
	goto ab
bN:
	bk = base.F64_div(c5, L)
	goto bO
ad:
	m.StepsLeft = b - 1
	Fn10463(m, S)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		o = S
		p = bb
		q = bc
		t = bl
		u = bm
		r = w
		s = 5
		goto b
	}
	goto ae
ag:
	c8 = base.F64_floor(bn)
	aK = base.B2i32(base.F64_lt(c8, float64(1.073741824e+09)) == 0)
	A = c8
	goto ah
ai:
	if aK != 0 {
		cO = aK
		goto p
	}
	gL = base.B2i32(base.F64_ge(A, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(A, float64(-1.073741824e+09)) == 0 {
		cO = gL
		goto p
	}
	cN = 1
	U = base.I32_trunc_sat_f64_s(A)<<(uint(cN)%32) | cN
	goto am
p:
	bf = cO
	goto aj
ak:
	cP = 0
	gN = m.G1
	if gN == 2 {
		goto bP
	}
	bp = A
	bg = cP
bQ:
	gT = m.G1
	if gT == 2 {
		goto bR
	}
	bh = cP
bS:
	g0 = m.G1
	cR = 0
	if base.B2i32(g0 == cR)|base.B2i32(bh == cR) != 0 {
		goto bT
	}
	aL = bg
bU:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(bh == 1) != 0 {
		goto bV
	}
	cT = aL
bW:
	g6 = m.G1
	if g6 == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hg = m.G1
	if hg == 1 {
		o = bf
		p = T
		q = bd
		t = A
		u = bo
		r = be
		s = 6
		goto b
	}
	cY = cX
	goto al
bP:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 12
	gR = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(gR)))
	hz = *(*float64)(unsafe.Add(a, uint32(cQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	bp = hz
	bg = gS
	goto bQ
r:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = cV
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*float64)(unsafe.Add(a, uint32(cW))) = bp
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = cU
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 12
	cX = 0
	goto q
bR:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	bh = gZ
	goto bS
bT:
	m.StepsLeft = b - 1
	g1 = Fn4155(m, bp)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		cU = bg
		cV = 0
		goto r
	}
	aL = g1
	goto bU
bV:
	m.StepsLeft = b - 1
	g4 = Fn4116(m, aL)
	a = m.M
	b = m.StepsLeft
	cS = 1
	g5 = m.G1
	if g5 == cS {
		cU = aL
		cV = cS
		goto r
	}
	cT = g4
	goto bW
bX:
	cX = cT
	goto q
an:
	m.StepsLeft = b - 1
	hj = Fn7329(m, U, T)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		o = U
		p = T
		q = bd
		t = A
		u = bo
		r = be
		s = 7
		goto b
	}
	c0 = hj
	goto ao
ap:
	m.G0 = h + 16
	m.StepsLeft = b
	return d
}
func Fn7334(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, bB, bC, bD, bE, bF, w, bG, bH, bI, bJ, x, y, aK, aL, bK int32
	var bL, bM, bN, bO, bP, bQ, g, bR, bS, aM, c, L, bT, N, bU, aN int32
	var aO, aP, aQ, ao, ap, bV, aR, aS, bW, bX, bY, bZ, b0, aq, b1, aT int32
	var b2, b3, b4, b5, b6, b7, b8, aU, b9, aV, ca, O, cb, aW, aX, cc int32
	var cd, q, ce, aY, aZ, a0, cf, a1, cg, ch, ci, cj, ck, cl, cm, ar int32
	var cn, co, cp, as, cq, at, cr, h, d, cs, P, ct, a2, cu, z, cv int32
	var a3, au, cw, cx, a4, cy, av, cz, Q, a5, cA, a6, cB, R, S, cC int32
	var aw, cD, cE, cF, cG, cH, A, cI, cJ, cK, cL, cM, cN, ax, T, U int32
	var V, a7, a8, cO, cP, cQ, cR, cS, cT, cU, ay, cV, cW, az, a9, cX int32
	var cY, cZ, W, X, aA, c0, ba, bb, c1, c2, s, c3, c4, bc, Y, Z int32
	var aB, c5, bd, be, bf, c6, bg, bh, bi, bj, c7, bk, c8, c9, bl, bm int32
	var bn, bo, da, db, dc, dd, de, df, B, dg, dh, di, bp, dj, f, dk int32
	var bq, dl, br, bs, aC, aD, dm, dn, do, aa, ab, aE, dp, dq, dr, aF int32
	var ds, F, G, C, dt, ac, ad, du, bt, dv, dw, dx, dy, ae, af, dz int32
	var bu, dA, dB, aG, dC, i, H, bv, dD, I, dE, dF, dG, dH, dI, aH int32
	var dJ, J, dK, ag, ah, dL, bw, dM, dN, dO, dP, ai, dQ, bx, dR, dS int32
	var by, e, dT, j, k, l, n, dU, dV, dW, dX, dY, dZ, D, d0, d1 int32
	var d2 int32
	var d3, aj, aI, ak, d4, d5, v, bz, bA, t, u, al, o int64
	var d6, r, d7, K, aJ, E, am, p float64
	an = 0
	bB = m.G1
	if bB == 2 {
		goto i
	}
	x = l0
	y = l1
	aK = an
	aL = an
	aj = 0
	r = float64(0)
j:
	bK = m.G1
	if bK == 2 {
		goto k
	}
	g = an
l:
	bR = m.G1
	if bR == 0 {
		goto m
	}
	c = aK
	L = aL
n:
	bT = m.G1
	if bT == 0 {
		goto o
	}
	N = L
p:
	bU = m.G1
	if bU == 0 {
		goto q
	}
	ao = x
	ap = y
	ak = aj
r:
	bV = m.G1
	aR = 0
	if base.B2i32(bV == aR)|base.B2i32(g == aR) != 0 {
		goto s
	}
	at = ao
t:
	cr = m.G1
	if cr == 0 {
		e = at
		goto a
	}
	h = at
	d = ap
	u = ak
u:
	cs = m.G1
	if cs != 0 {
		goto v
	}
	P = base.B2i32(d == 0)
w:
	ct = m.G1
	if ct == 0 {
		goto x
	}
	z = P
y:
	cv = m.G1
	if cv == 0 {
		goto z
	}
	au = z
A:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	av = h
C:
	cz = m.G1
	if cz == 0 {
		e = av
		goto a
	}
	Q = av
	a5 = au
D:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	R = d
	S = a5
	K = r
F:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	f = R
H:
	dk = m.G1
	if dk == 0 {
		goto I
	}
	aC = Q
	aD = S
J:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
L:
	do = m.G1
	if do == 0 {
		goto M
	}
	aa = aC
	ab = f
	aE = aD
	aJ = K
N:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
	aF = aa
P:
	ds = m.G1
	if ds == 0 {
		e = aF
		goto a
	}
	F = aF
	G = ab
	C = aE
	E = aJ
c:
	dt = m.G1
	if dt == 0 {
		goto Q
	}
	ac = F
	ad = G
R:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
T:
	dw = m.G1
	if dw == 0 {
		goto U
	}
	ae = ac
	af = ad
V:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(g == 6) != 0 {
		goto W
	}
	aG = ae
X:
	dC = m.G1
	if dC == 0 {
		e = aG
		goto a
	}
	i = aG
	H = af
	bv = C
	al = u
	am = E
Y:
	dD = m.G1
	if dD != 0 {
		goto Z
	}
	I = base.B2i32(i == 0)
aa:
	dE = m.G1
	if dE == 0 {
		goto ab
	}
ac:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 7) != 0 {
		goto ad
	}
	aH = i
ae:
	dJ = m.G1
	if dJ == 0 {
		e = aH
		goto a
	}
	J = aH
d:
	dK = m.G1
	if dK == 0 {
		goto af
	}
	ag = J
	ah = H
ag:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(g == 8) != 0 {
		goto ah
	}
ai:
	dN = m.G1
	if dN == 0 {
		goto aj
	}
	ai = ag
ak:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(g == 9) != 0 {
		goto al
	}
	by = ai
am:
	e = by
a:
	dT = m.G1
	if dT == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 32
	bF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d3 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	d6 = *(*float64)(unsafe.Add(a, uint32(w)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = bG
	y = bJ
	aK = bH
	aL = bI
	aj = d3
	r = d6
	goto j
b:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = n
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = o
	*(*float64)(unsafe.Add(a, uint32(D)+24)) = p
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 32
	m.StepsLeft = b
	return 0
k:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	g = bQ
	goto l
m:
	bS = m.G0
	aM = bS - 32
	m.G0 = aM
	c = aM
	L = base.B2i32(x&1 == 0)
	goto n
o:
	if L != 0 {
		i = x
		H = y
		bv = L
		al = aj
		am = r
		goto Y
	}
	N = base.B2i32(y&1 == 0)
	goto p
q:
	if N != 0 {
		h = x
		d = y
		u = aj
		goto u
	}
	aN = 1
	aO = y >> (uint(aN) % 32)
	aI = base.I64_extend_i32_s(aO) * base.I64_extend_i32_s(x>>(uint(aN)%32))
	aP = base.B2i32(2147483647 < uint64(aI+1073741824))
	if aP != 0 {
		ao = aP
		ap = aO
		ak = aI
		goto r
	}
	aQ = 1
	e = base.I32_wrap_i64(aI)<<(uint(aQ)%32) | aQ
	goto a
s:
	aS = 0
	bW = m.G1
	if bW == 2 {
		goto ao
	}
	v = ak
	aT = aS
	bz = 0
ap:
	b2 = m.G1
	if b2 == 2 {
		goto aq
	}
	aU = aS
ar:
	b9 = m.G1
	if b9 == 0 {
		goto as
	}
	O = aT
	t = bz
at:
	cb = m.G1
	aW = 0
	if base.B2i32(cb == aW)|base.B2i32(aU == aW) != 0 {
		goto au
	}
	q = O
av:
	ce = m.G1
	if ce == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cq = m.G1
	if cq == 1 {
		j = ao
		k = ap
		l = N
		o = ak
		p = r
		n = 0
		goto b
	}
	at = as
	goto t
ao:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b0)))
	d4 = *(*int64)(unsafe.Add(a, uint32(aq)))
	d5 = *(*int64)(unsafe.Add(a, uint32(aq)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	v = d4
	aT = b1
	bz = d5
	goto ap
ax:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = v
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(ar)+12)) = t
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 20
	as = 0
	goto e
aq:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aU = b8
	goto ar
as:
	if !(uint64(v+1073741824) <= 2147483647) {
		bA = v >> 63
		ca = *(*int32)(unsafe.Add(a, _consts[10]))
		O = ca
		t = bA ^ v - bA
		goto at
	}
	aV = 1
	as = base.I32_wrap_i64(v)<<(uint(aV)%32) | aV
	goto e
au:
	aX = 1
	m.StepsLeft = b - 1
	cc = Fn4097(m, O, 2, aX)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == aX {
		goto ax
	}
	q = cc
	goto av
aw:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if aY&16384 != 0 {
		goto ay
	}
	cf = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int64)(unsafe.Add(a, uint32(cf))) = t
	if 4294967296 <= uint64(t) {
		goto az
	}
	a1 = base.B2i32(base.I32_wrap_i64(t) != 0)
aA:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = a1
aB:
	if v < 0 {
		goto aC
	}
aD:
	as = q
	goto e
ay:
	*(*int64)(unsafe.Add(a, uint32(q+12))) = t
	if base.I32_wrap_i64(t) != 0 {
		goto aE
	}
	aZ = 0
aF:
	if 4294967296 <= uint64(t) {
		goto aG
	}
	a0 = aZ
aH:
	*(*int32)(unsafe.Add(a, uint32(q))) = aY&-16744449 | a0
	goto aB
aE:
	aZ = 32768
	goto aF
aG:
	a0 = 65536
	goto aH
az:
	a1 = 2
	goto aA
aC:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cg & -8193
	goto aD
v:
	P = N
	goto w
x:
	if P != 0 {
		F = h
		G = d
		C = P
		E = r
		goto c
	}
	a2 = d & 2
	if a2 != 0 {
		F = h
		G = d
		C = a2
		E = r
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	z = cu&31 - 4
	goto y
z:
	switch z {
	case 0:
		Q = h
		a5 = z
		goto D
	default:
		F = h
		G = d
		C = z
		E = r
		goto c
	case 6:
	case 10:
		aa = h
		ab = d
		aE = z
		aJ = r
		goto N
	}
	a3 = h - 1
	switch a3 {
	case 0:
		e = h
		goto a
	default:
	case 2:
		goto aI
	}
	au = a3
	goto A
aI:
	e = d
	goto a
B:
	m.StepsLeft = b - 1
	cx = Fn4177(m, d, h)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cy = m.G1
	if cy == a4 {
		j = h
		k = d
		l = au
		o = u
		p = r
		n = a4
		goto b
	}
	av = cx
	goto C
E:
	d7 = *(*float64)(unsafe.Add(a, uint32(d+12)))
	a6 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a6
	cB = *(*int32)(unsafe.Add(a, _consts[44]))
	R = a6
	S = cB
	K = d7
	goto F
G:
	aw = 0
	cD = m.G1
	if cD == 2 {
		goto aJ
	}
	ax = R
	T = S
	U = 4
	V = 20
	a7 = aw
	a8 = aw
aK:
	cO = m.G1
	if cO == 2 {
		goto aL
	}
	ay = aw
aM:
	cV = m.G1
	if cV == 0 {
		goto aN
	}
	W = ax
	X = a7
	aA = a8
aO:
	c0 = m.G1
	ba = 0
	if base.B2i32(c0 == ba)|base.B2i32(ay == ba) != 0 {
		goto aP
	}
	s = W
aQ:
	c3 = m.G1
	c4 = m.G1
	if c4 != 0 {
		goto aR
	}
	bc = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if s&3 != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if Y&31 != 26 {
		goto f
	}
	if Y&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Y & -131078
	be = Y
	bf = bc
aS:
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	bg = be
	bh = bf
	bi = base.B2i32(c6&64 == 0)
aT:
	if bi != 0 {
		goto aU
	}
	bj = 1
aV:
	if bj != 0 {
		goto aW
	}
aX:
	c9 = m.G1
	if c9 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dj = m.G1
	if dj == 1 {
		j = Q
		k = R
		l = S
		o = u
		p = K
		n = 2
		goto b
	}
	f = bp
	goto H
aJ:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 24
	cH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(A)))
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ax = cI
	T = cN
	U = cJ
	V = cK
	a7 = cL
	a8 = cM
	goto aK
h:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bo
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aA
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 24
	bp = 0
	goto g
aL:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ay = cU
	goto aM
aN:
	cW = m.G0
	az = cW - 16
	m.G0 = az
	a9 = 12
	cX = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+a9)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+328)))
	W = cZ
	X = az
	aA = az + a9
	goto aO
aP:
	bb = 1
	m.StepsLeft = b - 1
	c1 = Fn5519(m, W, T, U, bb, V, aA)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == bb {
		bl = W
		bm = U
		bn = V
		bo = 0
		goto h
	}
	s = c1
	goto aQ
aR:
	bg = U
	bh = V
	bi = T
	goto aT
f:
	Z = int32(uint32(bc-12) >> 2)
	aB = 127
	c5 = base.B2i32(uint32(Z) < uint32(aB))
	if uint32(Z) < uint32(aB) {
		goto aZ
	}
	bd = aB
a0:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = bd<<19 | 1610612736
	be = c5
	bf = Z
	goto aS
aZ:
	bd = Z
	goto a0
aU:
	bj = c3
	goto aV
aW:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(ay == 1) != 0 {
		goto a1
	}
a2:
	goto aX
a1:
	m.StepsLeft = b - 1
	Fn5520(m, s)
	a = m.M
	b = m.StepsLeft
	bk = 1
	c8 = m.G1
	if c8 == bk {
		bl = s
		bm = bg
		bn = bh
		bo = bk
		goto h
	}
	goto a2
aY:
	m.G0 = X + 16
	bp = s
	goto g
I:
	bq = f + 12
	*(*float64)(unsafe.Add(a, uint32(bq))) = base.F64_mul(K, base.F64_convert_i32_s(Q>>1))
	if f == 0 {
		goto a3
	}
	if f&3 != 0 {
		goto a4
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	br = 0
	bs = base.B2i32(dl&8 == br)
	if bs == br {
		goto a5
	}
	aC = bs
	aD = bq
	goto J
a3:
	e = f
	goto a
a4:
	e = f
	goto a
a5:
	e = f
	goto a
K:
	m.StepsLeft = b - 1
	Fn10463(m, f)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		j = aC
		k = f
		l = aD
		o = u
		p = K
		n = 3
		goto b
	}
	goto L
M:
	e = f
	goto a
O:
	m.StepsLeft = b - 1
	dq = Fn4404(m, ab, aa)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		j = aa
		k = ab
		l = aE
		o = u
		p = aJ
		n = 4
		goto b
	}
	aF = dq
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	ac = c + 28
	ad = c + 24
	goto R
S:
	bt = 1
	m.StepsLeft = b - 1
	Fn7301(m, ac, ad, bt)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == bt {
		j = ac
		k = ad
		l = C
		o = u
		p = E
		n = 5
		goto b
	}
	goto T
U:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ae = dy
	af = c + 16
	goto V
W:
	bu = 1
	m.StepsLeft = b - 1
	dA = Fn10737(m, ae, 42, bu, af)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == bu {
		j = ae
		k = af
		l = C
		o = u
		p = E
		n = 6
		goto b
	}
	aG = dA
	goto X
Z:
	I = bv
	goto aa
ab:
	if I != 0 {
		J = i
		goto d
	}
	if i&2 != 0 {
		J = i
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	if dF&31 != 10 {
		J = i
		goto d
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	dH = Fn4177(m, i, H)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		j = i
		k = H
		l = I
		o = al
		p = am
		n = 7
		goto b
	}
	aH = dH
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	ag = c + 28
	ah = c + 24
	goto ag
ah:
	bw = 1
	m.StepsLeft = b - 1
	Fn7301(m, ag, ah, bw)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == bw {
		j = ag
		k = ah
		l = I
		o = al
		p = am
		n = 8
		goto b
	}
	goto ai
aj:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ai = dP
	goto ak
al:
	bx = 1
	m.StepsLeft = b - 1
	dR = Fn10737(m, ai, 42, bx, c)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == bx {
		j = ai
		k = ah
		l = I
		o = al
		p = am
		n = 9
		goto b
	}
	by = dR
	goto am
an:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
}
func Fn7523(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, ek, el, em, en, eo, al, ep, eq, er, es, J, ci, am, cj, et int32
	var eu, ev, ew, ex, ey, ez, c, eA, eB, ck, eC, R, K, eD, cl, eE int32
	var cm, cn, eF, eG, eH, eI, eJ, bb, eK, eL, eM, an, bc, co, eN, eO int32
	var eP, eQ, eR, eS, eT, cp, eU, eV, bd, eW, cq, eX, eY, cr, eZ, e0 int32
	var e1, e2, e3, e4, e5, be, e6, e7, e8, cs, e9, n, fa, ct, o, ao int32
	var fb, cu, fc, S, fd, cv, fe, bf, ff, fg, fh, fi, fj, bg, fk, fl int32
	var fm, ap, aq, T, fn, fo, fp, fq, fr, fs, ft, q, fu, cw, bh, fv int32
	var fw, ar, fx, fy, cx, fz, i, fA, fB, U, fC, cy, fD, fE, fF, cz int32
	var L, fG, fH, bi, fI, cA, cB, as, fJ, fK, fL, at, fM, V, bj, fN int32
	var fO, fP, W, fQ, fR, bk, fS, fT, fU, bl, fV, cC, cD, cE, fW, fX int32
	var fY, cF, au, fZ, v, w, x, y, f0, f1, f2, f3, f4, f5, bm, f6 int32
	var f7, f8, cG, cH, f9, bn, ga, av, gb, r, bo, gc, cI, cJ, s, N int32
	var gd, ge, aw, gf, ax, gg, gh, gi, gj, gk, ay, gl, gm, gn, gp, bp int32
	var cK, cL, cM, gq, gr, gs, gt, gu, gv, gw, bq, gx, gy, br, gz, az int32
	var aA, bs, aB, gA, cN, gB, gC, aC, gD, gE, cO, cP, gF, gG, cQ, gH int32
	var cR, cS, gI, cT, cU, gJ, gK, gL, gM, gN, gO, aD, gP, gQ, gR, cV int32
	var gS, aE, gT, gU, aF, gV, gW, gX, gY, gZ, X, g0, g1, g2, g3, g4 int32
	var bt, aG, cW, bu, cX, g5, g6, g7, g8, g9, ha, hb, bv, hc, cY, bw int32
	var bx, by, hd, cZ, he, hf, O, hg, c0, hh, hi, c1, bz, hj, c2, hk int32
	var hl, c3, c4, c5, hm, hn, ho, hp, hq, hr, Y, hs, ht, hu, c6, hv int32
	var c7, aH, aI, hw, bA, hx, hy, hz, hA, hB, bB, hC, hD, hE, bC, p int32
	var c8, hF, hG, hH, hI, hJ, hK, hL, bD, hM, hN, bE, c9, aJ, hO, hP int32
	var hQ, da, hR, hS, bF, hT, aK, hU, hV, db, hW, dc, hX, dd, de, hY int32
	var hZ, h0, h1, h2, h3, bG, h4, h5, h6, df, h7, bH, h8, dg, h9, ia int32
	var dh, ib, l, bI, bJ, ic, di, id, ie, ig, ih, ii, dj, ij, ik, aL int32
	var dk, il, im, in, io, ip, iq, ir, bK, is, it, Z, iu, dl, iv, dm int32
	var iw, ix, bL, iy, bM, iz, iA, dn, iB, do, iC, dp, dq, iD, iE, iF int32
	var iG, iH, iI, dr, iJ, iK, iL, ds, iM, z, iN, iO, aa, dt, iP, du int32
	var iQ, iR, iS, iT, iU, bN, iV, iW, iX, aM, bO, dv, iY, iZ, i0, i1 int32
	var i2, i3, i4, dw, i5, i6, bP, i7, dx, i8, i9, dy, ja, jb, jc, jd int32
	var je, jf, jg, bQ, jh, ji, jj, dz, jk, h, jl, bR, jm, jn, jo, jp int32
	var jq, bS, jr, js, jt, aN, aO, ab, ju, jv, jw, jx, jy, jz, jA, t int32
	var jB, dA, bT, jC, jD, aP, jE, jF, dB, jG, j, jH, jI, ac, jJ, dC int32
	var jK, jL, jM, dD, P, jN, jO, bU, jP, dE, dF, aQ, jQ, jR, jS, aR int32
	var jT, ad, bV, jU, jV, jW, ae, jX, jY, bW, jZ, j0, j1, bX, j2, dG int32
	var dH, dI, j3, j4, j5, dJ, aS, j6, A, B, C, D, j7, j8, j9, ka int32
	var kb, kc, bY, kd, ke, kf, dK, kg, aT, kh, ki, kj, bZ, kk, dL, kl int32
	var km, dM, kn, ko, af, kp, dN, kq, kr, ks, b0, kt, E, ku, kv, kw int32
	var kx, ky, kz, dO, kA, kB, aU, b1, kC, kD, kE, kF, kG, kH, kI, kJ int32
	var dP, kK, kL, dQ, kM, kN, kO, kP, kQ, kR, kS, dR, kT, kU, kV, dS int32
	var kW, aV, kX, b2, kY, kZ, k0, k1, k2, b3, k3, k4, k5, aW, aX, ag int32
	var k6, k7, k8, k9, la, lb, lc, u, ld, dT, b4, le, lf, aY, lg, lh int32
	var dU, li, k, lj, lk, ah, ll, dV, lm, ln, lo, dW, Q, lp, lq, b5 int32
	var lr, dX, dY, aZ, ls, lt, lu, a0, lv, ai, b6, lw, lx, ly, aj, lz int32
	var lA, b7, lB, lC, lD, b8, lE, dZ, d0, d1, lF, lG, lH, d2, a1, lI int32
	var F, G, H, I, lJ, lK, lL, lM, lN, lO, b9, lP, lQ, lR, d3, lS int32
	var a2, lT, lU, lV, ca, lW, d4, lX, lY, d5, lZ, cb, d6, cc, l1, a3 int32
	var l2, l3, l4, l5, l6, a4, l7, l8, l9, ma, cd, d7, d8, d9, mb, mc int32
	var md, me, mf, mg, mh, ce, mi, mj, cf, mk, a5, a6, cg, a7, ml, ea int32
	var mm, mn, a8, mo, mp, eb, ec, mq, mr, ed, ms, ee, ef, mt, eg, eh int32
	var mu, mv, mw, mx, my, mz, a9, mA, mB, mC, ei, mD, ej, ch, mE, d int32
	var e, f, g, mF, mG, mH, mI, mJ, mK, ba, mL, mM, mN int32
	ak = 0
	ek = m.G1
	if ek == 2 {
		goto B
	}
	J = l0
	ci = ak
	am = ak
	cj = ak
C:
	et = m.G1
	if et == 2 {
		goto D
	}
	c = ak
E:
	eA = m.G1
	if eA == 0 {
		goto F
	}
	R = ci
	K = cj
G:
	eD = m.G1
	if R != 0 {
		goto H
	}
	cl = 1
I:
	if cl != 0 {
		goto J
	}
	l = J
	bI = R
	bJ = am
K:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(c == 6) != 0 {
		goto L
	}
	z = bI
M:
	iN = m.G1
	iO = m.G1
	if iO != 0 {
		goto N
	}
	aa = base.B2i32(z == 2)
O:
	if aa != 0 {
		goto P
	}
	dt = 1
Q:
	if dt != 0 {
		goto R
	}
	cb = l
	d6 = z
	cc = aa
S:
	l1 = m.G1
	if base.B2i32(l1 == 0)|base.B2i32(c == 16) != 0 {
		goto T
	}
	ej = cc
U:
	ch = ej
i:
	mE = m.G1
	if mE == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 16
	eo = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(al)))
	eq = *(*int32)(unsafe.Add(a, uint32(al)+8))
	er = *(*int32)(unsafe.Add(a, uint32(al)+12))
	es = *(*int32)(unsafe.Add(a, uint32(al)+4))
	J = ep
	ci = es
	am = eq
	cj = er
	goto C
a:
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = g
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 4
	mK = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = d
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = K
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 16
	m.StepsLeft = b
	return 0
D:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	c = ez
	goto E
F:
	eB = m.G0
	ck = eB - 16
	m.G0 = ck
	eC = *(*int32)(unsafe.Add(a, uint32(J)))
	R = base.B2i32(eC&8223 != 8194)
	K = ck
	goto G
H:
	cl = eD
	goto I
J:
	eE = m.G1
	cm = 0
	if base.B2i32(eE == cm)|base.B2i32(c == cm) != 0 {
		goto W
	}
	n = am
X:
	fa = m.G1
	if fa == 0 {
		goto Y
	}
	o = J
	ao = R
Z:
	fb = m.G1
	if fb == 0 {
		goto aa
	}
	S = ao
ab:
	fd = m.G1
	if S != 0 {
		goto ac
	}
	cv = 1
ad:
	if cv != 0 {
		goto ae
	}
	av = o
af:
	gb = m.G1
	if gb == 0 {
		goto ag
	}
	r = av
	bo = S
j:
	gc = m.G1
	if gc == 0 {
		goto ah
	}
	cJ = bo
ai:
	s = r
	N = cJ
e:
	gd = m.G1
	if gd == 0 {
		goto aj
	}
	aw = N
ak:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(c == 2) != 0 {
		goto al
	}
	aE = aw
am:
	gT = m.G1
	if gT == 0 {
		goto an
	}
ao:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(c == 3) != 0 {
		goto ap
	}
	c7 = s
aq:
	aH = c7
	aI = aE
ar:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(c == 4) != 0 {
		goto as
	}
	bH = aH
at:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(c == 5) != 0 {
		goto au
	}
	dh = bH
av:
	ib = m.G1
	if ib == 0 {
		ch = n
		goto i
	}
	l = dh
	bI = aI
	bJ = n
	goto K
W:
	cn = 0
	eF = m.G1
	if eF == 2 {
		goto aw
	}
	an = 16944379
	bc = 8
	co = cn
ax:
	eN = m.G1
	if eN == 2 {
		goto ay
	}
	cp = cn
az:
	eU = m.G1
	if eU == 0 {
		goto aA
	}
	bd = co
aB:
	eW = m.G1
	cq = 0
	if base.B2i32(eW == cq)|base.B2i32(cp == cq) != 0 {
		goto aC
	}
	cr = an
aD:
	eZ = m.G1
	if eZ == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e9 = m.G1
	if e9 == 1 {
		d = J
		e = R
		f = am
		g = 0
		goto a
	}
	n = cs
	goto X
aw:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(bb)))
	eL = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	an = eK
	bc = eL
	co = eM
	goto ax
aF:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(be))) = an
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = bd
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 12
	cs = 0
	goto k
ay:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	cp = eT
	goto az
aA:
	eV = *(*int32)(unsafe.Add(a, _consts[20]))
	bd = eV
	goto aB
aC:
	m.StepsLeft = b - 1
	eX = Fn9419(m, bd, an, bc, 2)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		goto aF
	}
	cr = eX
	goto aD
aE:
	cs = cr
	goto k
Y:
	ct = *(*int32)(unsafe.Add(a, uint32(J+68)))
	o = ct
	ao = base.B2i32(ct == 0)
	goto Z
aa:
	if ao != 0 {
		r = o
		bo = ao
		goto j
	}
	cu = o & 3
	if cu != 0 {
		r = o
		bo = cu
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(o)))
	S = base.B2i32(fc&30 != 2)
	goto ab
ac:
	cv = fd
	goto ad
ae:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(c == 1) != 0 {
		goto aG
	}
	bn = o
aH:
	ga = m.G1
	if ga == 0 {
		aH = bn
		aI = S
		goto ar
	}
	av = bn
	goto af
aG:
	bf = 0
	ff = m.G1
	if ff == 2 {
		goto aI
	}
	ap = o
	aq = bf
	T = bf
aJ:
	fn = m.G1
	if fn == 2 {
		goto aK
	}
	q = bf
aL:
	fu = m.G1
	cw = 0
	if base.B2i32(fu == cw)|base.B2i32(q == cw) != 0 {
		goto aM
	}
	ar = ap
aN:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(q == 1) != 0 {
		goto aO
	}
	i = ar
aP:
	fA = m.G1
	if fA == 0 {
		goto aQ
	}
	U = aq
aR:
	fC = m.G1
	if U != 0 {
		goto aS
	}
	cy = 1
aT:
	if cy != 0 {
		goto aU
	}
	L = U
aV:
	fG = m.G1
	if fG == 0 {
		goto aW
	}
	bi = T
aX:
	fI = m.G1
	if fI|bi == 0 {
		goto aY
	}
	as = bi
aZ:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(q == 3) != 0 {
		goto a0
	}
	at = L
a1:
	fM = m.G1
	if fM == 0 {
		goto a2
	}
	V = at
	bj = as
a3:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(q == 4) != 0 {
		goto a4
	}
	W = bj
a5:
	fQ = m.G1
	if fQ == 0 {
		goto a6
	}
	bk = V
a7:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(q == 5) != 0 {
		goto a8
	}
	bl = bk
a9:
	fV = m.G1
	if bl != 0 {
		goto ba
	}
	cC = 1
bb:
	if cC == 0 {
		au = i
		goto f
	}
	cD = bl
	cE = W
bc:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(q == 6) != 0 {
		goto bd
	}
	cF = i
be:
	au = cF
f:
	fZ = m.G1
	if fZ == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cH = 1
	f9 = m.G1
	if f9 == cH {
		d = o
		e = S
		f = n
		g = cH
		goto a
	}
	bn = cG
	goto aH
aI:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 12
	fj = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(bg)))
	fl = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ap = fk
	aq = fm
	T = fl
	goto aJ
b:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = y
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = v
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = x
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 12
	cG = 0
	goto l
aK:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	q = ft
	goto aL
aM:
	bh = 0
	m.StepsLeft = b - 1
	fv = Fn10856(m, ap, 2865, bh, bh)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		v = ap
		w = aq
		x = T
		y = bh
		goto b
	}
	ar = fv
	goto aN
aO:
	m.StepsLeft = b - 1
	fy = Fn9460(m, ar)
	a = m.M
	b = m.StepsLeft
	cx = 1
	fz = m.G1
	if fz == cx {
		v = ar
		w = aq
		x = T
		y = cx
		goto b
	}
	i = fy
	goto aP
aQ:
	m.StepsLeft = b - 1
	fB = Fn4546(m)
	a = m.M
	b = m.StepsLeft
	U = fB
	goto aR
aS:
	cy = fC
	goto aT
aU:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(q == 2) != 0 {
		goto bg
	}
	cz = U
bh:
	L = cz
	goto aV
bg:
	m.StepsLeft = b - 1
	fE = Fn4542(m)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		v = i
		w = U
		x = T
		y = 2
		goto b
	}
	cz = fE
	goto bh
aW:
	fH = *(*int32)(unsafe.Add(a, uint32(L+12)))
	bi = base.B2i32(fH != 1)
	goto aX
aY:
	m.StepsLeft = b - 1
	cA = Fn4481(m, L)
	a = m.M
	b = m.StepsLeft
	cB = base.B2i32(cA == 0)
	if cA == 0 {
		V = L
		bj = cB
		goto a3
	}
	as = cB
	goto aZ
a0:
	m.StepsLeft = b - 1
	fK = Fn9409(m, i)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		v = i
		w = L
		x = as
		y = 3
		goto b
	}
	at = fK
	goto a1
a2:
	if at == 0 {
		cD = at
		cE = as
		goto bc
	}
	au = i
	goto f
a4:
	m.StepsLeft = b - 1
	fO = Fn4486(m, i)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		v = i
		w = V
		x = bj
		y = 4
		goto b
	}
	W = fO
	goto a5
a6:
	fR = base.B2i32(V == W)
	if V == W {
		au = i
		goto f
	}
	bk = fR
	goto a7
a8:
	m.StepsLeft = b - 1
	fT = Fn9409(m, i)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		v = i
		w = bk
		x = W
		y = 5
		goto b
	}
	bl = fT
	goto a9
ba:
	cC = fV
	goto bb
bd:
	m.StepsLeft = b - 1
	fX = Fn9554(m, i)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		v = i
		w = cD
		x = cE
		y = 6
		goto b
	}
	cF = fX
	goto be
bf:
	cG = au
	goto l
ag:
	s = av
	N = av + 4
	goto e
ah:
	switch r {
	case 0:
		s = r
		N = 20116356
		goto e
	default:
	case 2:
		goto bi
	case 6:
		goto bj
	}
	if r&1 != 0 {
		goto bk
	}
	cI = 20117852
bl:
	cJ = cI
	goto ai
bj:
	s = r
	N = 20116352
	goto e
bi:
	s = r
	N = 20116348
	goto e
bk:
	cI = 20116284
	goto bl
aj:
	ge = *(*int32)(unsafe.Add(a, uint32(N)))
	aw = ge
	goto ak
al:
	ax = 0
	gg = m.G1
	if gg == 2 {
		goto bm
	}
	bp = aw
	cK = ax
	cL = ax
	cM = ax
bn:
	gq = m.G1
	if gq == 2 {
		goto bo
	}
	bq = ax
bp:
	gx = m.G1
	if gx == 0 {
		goto bq
	}
	az = bp
	aA = cK
	bs = cL
	aB = cM
br:
	gA = m.G1
	cN = 0
	if base.B2i32(gA == cN)|base.B2i32(bq == cN) != 0 {
		goto bs
	}
	aC = az
bt:
	gD = m.G1
	gE = m.G1
	if gE != 0 {
		goto bu
	}
	cO = base.B2i32(aC == 2)
bv:
	if cO != 0 {
		goto bw
	}
	cP = 1
bx:
	if cP != 0 {
		goto by
	}
	cS = aA
bz:
	gI = m.G1
	if gI == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gS = m.G1
	if gS == 1 {
		d = s
		e = aw
		f = n
		g = 2
		goto a
	}
	aE = cV
	goto am
bm:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 16
	gk = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(ay)))
	gm = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bp = gl
	cK = gn
	cL = gp
	cM = gm
	goto bn
n:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = cU
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = cT
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aB
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 16
	cV = 0
	goto m
bo:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	bq = gw
	goto bp
bq:
	gy = m.G0
	br = gy - 16
	m.G0 = br
	m.StepsLeft = b - 1
	gz = Fn7493(m, bp)
	a = m.M
	b = m.StepsLeft
	az = gz
	aA = 2
	bs = br
	aB = br + 15
	goto br
bs:
	m.StepsLeft = b - 1
	gB = Fn10462(m, az, aB, 4850)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		cT = az
		cU = 0
		goto n
	}
	aC = gB
	goto bt
bu:
	cO = aB
	goto bv
bw:
	cP = gD
	goto bx
by:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(bq == 1) != 0 {
		goto bB
	}
	cR = aA
bC:
	cS = cR
	goto bz
bB:
	m.StepsLeft = b - 1
	gG = Fn9428(m, aC)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	gH = m.G1
	if gH == cQ {
		cT = aC
		cU = cQ
		goto n
	}
	cR = gG
	goto bC
bA:
	m.G0 = bs + 16
	cV = cS
	goto m
an:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(K))) = aE
	goto ao
ap:
	aF = 0
	gV = m.G1
	if gV == 2 {
		goto bD
	}
	bt = 16941774
	aG = K
	cW = aF
	bu = aF
	cX = aF
bE:
	g5 = m.G1
	if g5 == 2 {
		goto bF
	}
	bv = aF
bG:
	hc = m.G1
	if hc == 0 {
		goto bH
	}
	bx = cW
	by = cX
bI:
	hd = m.G1
	cZ = 0
	if base.B2i32(hd == cZ)|base.B2i32(bv == cZ) != 0 {
		goto bJ
	}
	O = bx
bK:
	hg = m.G1
	if hg == 0 {
		goto bL
	}
	bz = bu
bM:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(bv == 1) != 0 {
		goto bN
	}
bO:
	hl = m.G1
	if hl == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hv = m.G1
	if hv == 1 {
		d = s
		e = aE
		f = n
		g = 3
		goto a
	}
	c7 = c6
	goto aq
bD:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 20
	gZ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(X)))
	g1 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(X)+16))
	g4 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bt = g0
	aG = g4
	cW = g1
	bu = g2
	cX = g3
	goto bE
p:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = c5
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bt
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = by
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 20
	c6 = 0
	goto o
bF:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	bv = hb
	goto bG
bH:
	cY = m.G0
	bw = cY - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = aG
	bx = cY
	by = bw
	goto bI
bJ:
	m.StepsLeft = b - 1
	he = Fn9426(m, 120)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		c3 = bx
		c4 = bu
		c5 = 0
		goto p
	}
	O = he
	goto bK
bL:
	c0 = O + 16
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if hh&32 != 0 {
		goto bQ
	}
	c1 = c0
bR:
	bz = c1
	goto bM
bQ:
	hi = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = hi
	goto bR
bN:
	m.StepsLeft = b - 1
	Fn9277(m, O, bz, bt, aG)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	hk = m.G1
	if hk == c2 {
		c3 = O
		c4 = bz
		c5 = c2
		goto p
	}
	goto bO
bP:
	m.G0 = by + 16
	c6 = O
	goto o
as:
	bA = 0
	hx = m.G1
	if hx == 2 {
		goto bS
	}
	bC = n
	p = aH
	c8 = bA
bT:
	hF = m.G1
	if hF == 2 {
		goto bU
	}
	bD = bA
bV:
	hM = m.G1
	if hM == 0 {
		goto bW
	}
	c9 = bA
	aJ = c8
bX:
	hO = m.G1
	if hO == 0 {
		goto bY
	}
bZ:
	hQ = m.G1
	da = 0
	if base.B2i32(hQ == da)|base.B2i32(bD == da) != 0 {
		goto b0
	}
	bF = p
b1:
	hT = m.G1
	if hT == 0 {
		goto b2
	}
b3:
	aK = bF
b4:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(bD == 1) != 0 {
		goto b5
	}
	dc = aK
b6:
	hX = m.G1
	if hX == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h7 = m.G1
	if h7 == 1 {
		d = aH
		e = aI
		f = n
		g = 4
		goto a
	}
	bH = df
	goto at
bS:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 12
	hB = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(bB)))
	hD = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	bC = hC
	p = hD
	c8 = hE
	goto bT
r:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = de
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bC
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = aJ
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 12
	df = 0
	goto q
bU:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 4
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	bD = hL
	goto bV
bW:
	hN = m.G0
	bE = hN - 16
	m.G0 = bE
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = p
	c9 = base.B2i32(p == 0)
	aJ = bE
	goto bX
bY:
	if c9 != 0 {
		goto s
	}
	if p&3 != 0 {
		goto s
	}
	hP = *(*int32)(unsafe.Add(a, uint32(p)))
	if hP&31 == 5 {
		aK = p
		goto b4
	}
s:
	goto bZ
b0:
	m.StepsLeft = b - 1
	hR = Fn7537(m, p, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		dd = p
		de = 0
		goto r
	}
	bF = hR
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bF
	goto b3
b5:
	m.StepsLeft = b - 1
	hV = Fn9521(m, bC, aK)
	a = m.M
	b = m.StepsLeft
	db = 1
	hW = m.G1
	if hW == db {
		dd = aK
		de = db
		goto r
	}
	dc = hV
	goto b6
b7:
	m.G0 = aJ + 16
	df = dc
	goto q
au:
	dg = 1
	m.StepsLeft = b - 1
	h9 = Fn9433(m, n, 16942691, dg)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == dg {
		d = bH
		e = aI
		f = n
		g = 5
		goto a
	}
	dh = h9
	goto av
L:
	di = 0
	id = m.G1
	if id == 2 {
		goto b8
	}
	aL = l
	dk = di
b9:
	il = m.G1
	if il == 2 {
		goto ca
	}
	bK = di
cb:
	is = m.G1
	if is == 0 {
		goto cc
	}
	Z = dk
cd:
	iu = m.G1
	if Z != 0 {
		goto ce
	}
	dl = 1
cf:
	if dl != 0 {
		goto cg
	}
	bM = Z
ch:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(bK == 1) != 0 {
		goto ci
	}
	do = aL
cj:
	iC = m.G1
	if iC == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iM = m.G1
	if iM == 1 {
		d = l
		e = bI
		f = bJ
		g = 6
		goto a
	}
	z = ds
	goto M
b8:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 8
	ii = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(dj)))
	ik = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	aL = ij
	dk = ik
	goto b9
u:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = dq
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aL
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = dp
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 8
	ds = 0
	goto t
ca:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	bK = ir
	goto cb
cc:
	it = *(*int32)(unsafe.Add(a, _consts[80]))
	Z = it
	goto cd
ce:
	dl = iu
	goto cf
cg:
	iv = m.G1
	dm = 0
	if base.B2i32(iv == dm)|base.B2i32(bK == dm) != 0 {
		goto cl
	}
	bL = Z
cm:
	iy = m.G1
	if iy == 0 {
		goto cn
	}
co:
	bM = bL
	goto ch
cl:
	m.StepsLeft = b - 1
	iw = Fn9860(m, 16913217, 17)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		dp = Z
		dq = 0
		goto u
	}
	bL = iw
	goto cm
cn:
	*(*int32)(unsafe.Add(a, _consts[80])) = bL
	goto co
ci:
	m.StepsLeft = b - 1
	iA = Fn10549(m, aL, bM)
	a = m.M
	b = m.StepsLeft
	dn = 1
	iB = m.G1
	if iB == dn {
		dp = bM
		dq = dn
		goto u
	}
	do = iA
	goto cj
ck:
	ds = do
	goto t
N:
	aa = bJ
	goto O
P:
	dt = iN
	goto Q
R:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(c == 7) != 0 {
		goto cp
	}
	h = aa
cq:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(c == 8) != 0 {
		goto cr
	}
	aT = z
cs:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(c == 9) != 0 {
		goto ct
	}
	bZ = aT
cu:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(c == 10) != 0 {
		goto cv
	}
	dM = bZ
cw:
	kn = m.G1
	if kn == 0 {
		goto cx
	}
	af = dM
cy:
	kp = m.G1
	if af != 0 {
		goto cz
	}
	dN = 1
cA:
	if dN != 0 {
		goto cB
	}
	E = af
cC:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(c == 12) != 0 {
		goto cD
	}
	aV = l
cE:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(c == 13) != 0 {
		goto cF
	}
	a2 = aV
cG:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(c == 14) != 0 {
		goto cH
	}
	ca = a2
cI:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(c == 15) != 0 {
		goto cJ
	}
	d5 = ca
cK:
	lZ = m.G1
	if lZ == 0 {
		ch = h
		goto i
	}
	cb = d5
	d6 = E
	cc = h
	goto S
cp:
	du = 0
	iQ = m.G1
	if iQ == 2 {
		goto cL
	}
	aM = 16944191
	bO = 13
	dv = du
cM:
	iY = m.G1
	if iY == 2 {
		goto cN
	}
	dw = du
cO:
	i5 = m.G1
	if i5 == 0 {
		goto cP
	}
	bP = dv
cQ:
	i7 = m.G1
	dx = 0
	if base.B2i32(i7 == dx)|base.B2i32(dw == dx) != 0 {
		goto cR
	}
	dy = aM
cS:
	ja = m.G1
	if ja == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jk = m.G1
	if jk == 1 {
		d = l
		e = z
		f = aa
		g = 7
		goto a
	}
	h = dz
	goto cq
cL:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 12
	iU = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(bN)))
	iW = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	aM = iV
	bO = iW
	dv = iX
	goto cM
cU:
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = 0
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 4
	jg = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aM
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bP
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 12
	dz = 0
	goto v
cN:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	dw = i4
	goto cO
cP:
	i6 = *(*int32)(unsafe.Add(a, _consts[20]))
	bP = i6
	goto cQ
cR:
	m.StepsLeft = b - 1
	i8 = Fn9419(m, bP, aM, bO, 2)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		goto cU
	}
	dy = i8
	goto cS
cT:
	dz = dy
	goto v
cr:
	bR = 0
	jm = m.G1
	if jm == 2 {
		goto cV
	}
	aN = z
	aO = bR
	ab = bR
cW:
	ju = m.G1
	if ju == 2 {
		goto cX
	}
	t = bR
cY:
	jB = m.G1
	dA = 0
	if base.B2i32(jB == dA)|base.B2i32(t == dA) != 0 {
		goto cZ
	}
	aP = aN
c0:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(t == 1) != 0 {
		goto c1
	}
	j = aP
c2:
	jH = m.G1
	if jH == 0 {
		goto c3
	}
	ac = aO
c4:
	jJ = m.G1
	if ac != 0 {
		goto c5
	}
	dC = 1
c6:
	if dC != 0 {
		goto c7
	}
	P = ac
c8:
	jN = m.G1
	if jN == 0 {
		goto c9
	}
	bU = ab
da:
	jP = m.G1
	if jP|bU == 0 {
		goto db
	}
	aQ = bU
dc:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(t == 3) != 0 {
		goto dd
	}
	aR = P
de:
	jT = m.G1
	if jT == 0 {
		goto df
	}
	ad = aR
	bV = aQ
dg:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(t == 4) != 0 {
		goto dh
	}
	ae = bV
di:
	jX = m.G1
	if jX == 0 {
		goto dj
	}
	bW = ad
dk:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(t == 5) != 0 {
		goto dl
	}
	bX = bW
dm:
	j2 = m.G1
	if bX != 0 {
		goto dn
	}
	dG = 1
do:
	if dG == 0 {
		aS = j
		goto g
	}
	dH = bX
	dI = ae
dp:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(t == 6) != 0 {
		goto dq
	}
	dJ = j
dr:
	aS = dJ
g:
	j6 = m.G1
	if j6 == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kg = m.G1
	if kg == 1 {
		d = l
		e = z
		f = h
		g = 8
		goto a
	}
	aT = dK
	goto cs
cV:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 12
	jq = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(jq)))
	jr = *(*int32)(unsafe.Add(a, uint32(bS)))
	js = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	aN = jr
	aO = jt
	ab = js
	goto cW
c:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = D
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = A
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = C
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 12
	dK = 0
	goto w
cX:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	t = jA
	goto cY
cZ:
	bT = 0
	m.StepsLeft = b - 1
	jC = Fn10856(m, aN, 2865, bT, bT)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		A = aN
		B = aO
		C = ab
		D = bT
		goto c
	}
	aP = jC
	goto c0
c1:
	m.StepsLeft = b - 1
	jF = Fn9460(m, aP)
	a = m.M
	b = m.StepsLeft
	dB = 1
	jG = m.G1
	if jG == dB {
		A = aP
		B = aO
		C = ab
		D = dB
		goto c
	}
	j = jF
	goto c2
c3:
	m.StepsLeft = b - 1
	jI = Fn4546(m)
	a = m.M
	b = m.StepsLeft
	ac = jI
	goto c4
c5:
	dC = jJ
	goto c6
c7:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(t == 2) != 0 {
		goto dt
	}
	dD = ac
du:
	P = dD
	goto c8
dt:
	m.StepsLeft = b - 1
	jL = Fn4542(m)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		A = j
		B = ac
		C = ab
		D = 2
		goto c
	}
	dD = jL
	goto du
c9:
	jO = *(*int32)(unsafe.Add(a, uint32(P+12)))
	bU = base.B2i32(jO != 1)
	goto da
db:
	m.StepsLeft = b - 1
	dE = Fn4481(m, P)
	a = m.M
	b = m.StepsLeft
	dF = base.B2i32(dE == 0)
	if dE == 0 {
		ad = P
		bV = dF
		goto dg
	}
	aQ = dF
	goto dc
dd:
	m.StepsLeft = b - 1
	jR = Fn9409(m, j)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		A = j
		B = P
		C = aQ
		D = 3
		goto c
	}
	aR = jR
	goto de
df:
	if aR == 0 {
		dH = aR
		dI = aQ
		goto dp
	}
	aS = j
	goto g
dh:
	m.StepsLeft = b - 1
	jV = Fn4486(m, j)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		A = j
		B = ad
		C = bV
		D = 4
		goto c
	}
	ae = jV
	goto di
dj:
	jY = base.B2i32(ad == ae)
	if ad == ae {
		aS = j
		goto g
	}
	bW = jY
	goto dk
dl:
	m.StepsLeft = b - 1
	j0 = Fn9409(m, j)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		A = j
		B = bW
		C = ae
		D = 5
		goto c
	}
	bX = j0
	goto dm
dn:
	dG = j2
	goto do
dq:
	m.StepsLeft = b - 1
	j4 = Fn9554(m, j)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		A = j
		B = dH
		C = dI
		D = 6
		goto c
	}
	dJ = j4
	goto dr
ds:
	dK = aS
	goto w
ct:
	m.StepsLeft = b - 1
	ki = Fn9526(m, h, aT)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		d = l
		e = aT
		f = h
		g = 9
		goto a
	}
	bZ = ki
	goto cu
cv:
	dL = 1
	m.StepsLeft = b - 1
	kl = Fn9433(m, h, 16938815, dL)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == dL {
		d = l
		e = bZ
		f = h
		g = 10
		goto a
	}
	dM = kl
	goto cw
cx:
	ko = *(*int32)(unsafe.Add(a, _consts[81]))
	af = ko
	goto cy
cz:
	dN = kp
	goto cA
cB:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(c == 11) != 0 {
		goto dv
	}
	b0 = af
dw:
	kt = m.G1
	if kt == 0 {
		goto dx
	}
dy:
	E = b0
	goto cC
dv:
	m.StepsLeft = b - 1
	kr = Fn9860(m, 16913160, 14)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		d = l
		e = af
		f = h
		g = 11
		goto a
	}
	b0 = kr
	goto dw
dx:
	*(*int32)(unsafe.Add(a, _consts[81])) = b0
	goto dy
cD:
	kv = m.G1
	if kv == 2 {
		goto dz
	}
	aU = l
	b1 = E
dA:
	kC = m.G1
	kD = m.G1
	if kD == 2 {
		goto dB
	}
	dP = 0
dC:
	if base.B2i32(kC == 0)|base.B2i32(dP == 0) != 0 {
		goto dD
	}
	dQ = aU
dE:
	kM = m.G1
	if kM == 0 {
		goto dF
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kW = m.G1
	if kW == 1 {
		d = l
		e = E
		f = h
		g = 12
		goto a
	}
	aV = dS
	goto cE
dz:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 8
	kz = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = *(*int32)(unsafe.Add(a, uint32(dO)))
	kB = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	aU = kA
	b1 = kB
	goto dA
dG:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = 0
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	kS = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aU
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = b1
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 8
	dS = 0
	goto x
dB:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	dP = kJ
	goto dC
dD:
	m.StepsLeft = b - 1
	kK = Fn10545(m, aU, b1, 2)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		goto dG
	}
	dQ = kK
	goto dE
dF:
	dS = dQ
	goto x
cF:
	b2 = 0
	kY = m.G1
	if kY == 2 {
		goto dH
	}
	aW = aV
	aX = b2
	ag = b2
dI:
	k6 = m.G1
	if k6 == 2 {
		goto dJ
	}
	u = b2
dK:
	ld = m.G1
	dT = 0
	if base.B2i32(ld == dT)|base.B2i32(u == dT) != 0 {
		goto dL
	}
	aY = aW
dM:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(u == 1) != 0 {
		goto dN
	}
	k = aY
dO:
	lj = m.G1
	if lj == 0 {
		goto dP
	}
	ah = aX
dQ:
	ll = m.G1
	if ah != 0 {
		goto dR
	}
	dV = 1
dS:
	if dV != 0 {
		goto dT
	}
	Q = ah
dU:
	lp = m.G1
	if lp == 0 {
		goto dV
	}
	b5 = ag
dW:
	lr = m.G1
	if lr|b5 == 0 {
		goto dX
	}
	aZ = b5
dY:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(u == 3) != 0 {
		goto dZ
	}
	a0 = Q
d0:
	lv = m.G1
	if lv == 0 {
		goto d1
	}
	ai = a0
	b6 = aZ
d2:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(u == 4) != 0 {
		goto d3
	}
	aj = b6
d4:
	lz = m.G1
	if lz == 0 {
		goto d5
	}
	b7 = ai
d6:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(u == 5) != 0 {
		goto d7
	}
	b8 = b7
d8:
	lE = m.G1
	if b8 != 0 {
		goto d9
	}
	dZ = 1
ea:
	if dZ == 0 {
		a1 = k
		goto h
	}
	d0 = b8
	d1 = aj
eb:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(u == 6) != 0 {
		goto ec
	}
	d2 = k
ed:
	a1 = d2
h:
	lI = m.G1
	if lI == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lS = m.G1
	if lS == 1 {
		d = aV
		e = E
		f = h
		g = 13
		goto a
	}
	a2 = d3
	goto cG
dH:
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 - 12
	k2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	k4 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	k5 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	aW = k3
	aX = k5
	ag = k4
	goto dI
d:
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = I
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 4
	lO = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = F
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = H
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 12
	d3 = 0
	goto y
dJ:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 4
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	u = lc
	goto dK
dL:
	b4 = 0
	m.StepsLeft = b - 1
	le = Fn10856(m, aW, 2865, b4, b4)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		F = aW
		G = aX
		H = ag
		I = b4
		goto d
	}
	aY = le
	goto dM
dN:
	m.StepsLeft = b - 1
	lh = Fn9460(m, aY)
	a = m.M
	b = m.StepsLeft
	dU = 1
	li = m.G1
	if li == dU {
		F = aY
		G = aX
		H = ag
		I = dU
		goto d
	}
	k = lh
	goto dO
dP:
	m.StepsLeft = b - 1
	lk = Fn4546(m)
	a = m.M
	b = m.StepsLeft
	ah = lk
	goto dQ
dR:
	dV = ll
	goto dS
dT:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(u == 2) != 0 {
		goto ef
	}
	dW = ah
eg:
	Q = dW
	goto dU
ef:
	m.StepsLeft = b - 1
	ln = Fn4542(m)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		F = k
		G = ah
		H = ag
		I = 2
		goto d
	}
	dW = ln
	goto eg
dV:
	lq = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	b5 = base.B2i32(lq != 1)
	goto dW
dX:
	m.StepsLeft = b - 1
	dX = Fn4481(m, Q)
	a = m.M
	b = m.StepsLeft
	dY = base.B2i32(dX == 0)
	if dX == 0 {
		ai = Q
		b6 = dY
		goto d2
	}
	aZ = dY
	goto dY
dZ:
	m.StepsLeft = b - 1
	lt = Fn9409(m, k)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		F = k
		G = Q
		H = aZ
		I = 3
		goto d
	}
	a0 = lt
	goto d0
d1:
	if a0 == 0 {
		d0 = a0
		d1 = aZ
		goto eb
	}
	a1 = k
	goto h
d3:
	m.StepsLeft = b - 1
	lx = Fn4486(m, k)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		F = k
		G = ai
		H = b6
		I = 4
		goto d
	}
	aj = lx
	goto d4
d5:
	lA = base.B2i32(ai == aj)
	if ai == aj {
		a1 = k
		goto h
	}
	b7 = lA
	goto d6
d7:
	m.StepsLeft = b - 1
	lC = Fn9409(m, k)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		F = k
		G = b7
		H = aj
		I = 5
		goto d
	}
	b8 = lC
	goto d8
d9:
	dZ = lE
	goto ea
ec:
	m.StepsLeft = b - 1
	lG = Fn9554(m, k)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		F = k
		G = d0
		H = d1
		I = 6
		goto d
	}
	d2 = lG
	goto ed
ee:
	d3 = a1
	goto y
cH:
	m.StepsLeft = b - 1
	lU = Fn9526(m, h, a2)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		d = a2
		e = E
		f = h
		g = 14
		goto a
	}
	ca = lU
	goto cI
cJ:
	d4 = 1
	m.StepsLeft = b - 1
	lX = Fn9433(m, h, 16942691, d4)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == d4 {
		d = ca
		e = E
		f = h
		g = 15
		goto a
	}
	d5 = lX
	goto cK
T:
	a3 = 0
	l2 = m.G1
	if l2 == 2 {
		goto eh
	}
	cd = cb
	d7 = a3
	d8 = a3
	d9 = a3
ei:
	mb = m.G1
	if mb == 2 {
		goto ej
	}
	ce = a3
ek:
	mi = m.G1
	if mi == 0 {
		goto el
	}
	a5 = cd
	a6 = d7
	cg = d8
	a7 = d9
em:
	ml = m.G1
	ea = 0
	if base.B2i32(ml == ea)|base.B2i32(ce == ea) != 0 {
		goto en
	}
	a8 = a5
eo:
	mo = m.G1
	mp = m.G1
	if mp != 0 {
		goto ep
	}
	eb = base.B2i32(a8 == 2)
eq:
	if eb != 0 {
		goto er
	}
	ec = 1
es:
	if ec != 0 {
		goto et
	}
	ef = a6
eu:
	mt = m.G1
	if mt == 0 {
		goto ev
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	mD = m.G1
	if mD == 1 {
		d = cb
		e = d6
		f = cc
		g = 16
		goto a
	}
	ej = ei
	goto U
eh:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 16
	l6 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	l8 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	l9 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	ma = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	cd = l7
	d7 = l9
	d8 = ma
	d9 = l8
	goto ei
A:
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = eh
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 4
	mz = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = eg
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = a7
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + 16
	ei = 0
	goto z
ej:
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me - 4
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	ce = mh
	goto ek
el:
	mj = m.G0
	cf = mj - 16
	m.G0 = cf
	m.StepsLeft = b - 1
	mk = Fn7493(m, cd)
	a = m.M
	b = m.StepsLeft
	a5 = mk
	a6 = 2
	cg = cf
	a7 = cf + 15
	goto em
en:
	m.StepsLeft = b - 1
	mm = Fn10462(m, a5, a7, 4850)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		eg = a5
		eh = 0
		goto A
	}
	a8 = mm
	goto eo
ep:
	eb = a7
	goto eq
er:
	ec = mo
	goto es
et:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(ce == 1) != 0 {
		goto ew
	}
	ee = a6
ex:
	ef = ee
	goto eu
ew:
	m.StepsLeft = b - 1
	mr = Fn9428(m, a8)
	a = m.M
	b = m.StepsLeft
	ed = 1
	ms = m.G1
	if ms == ed {
		eg = a8
		eh = ed
		goto A
	}
	ee = mr
	goto ex
ev:
	m.G0 = cg + 16
	ei = ef
	goto z
V:
	m.G0 = K + 16
	m.StepsLeft = b
	return ch
}
func Fn8375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ch, ci, cj, ck, cl, o, cm, cn, co, cp, cq, cr, ac, B, a1 int32
	var a2, a3, a4, cs, ct, cu, cv, cw, cx, cy, d, cz, cA, a5, a6, cB int32
	var ad, a7, C, a8, a9, ae, af, D, E, c, j, l, cC, ba, bb, cD int32
	var s, F, cE, bc, ag, cF, bd, G, cG, cH, cI, cJ, cK, ah, cL, cM int32
	var cN, ai, aj, be, cO, cP, cQ, cR, cS, cT, cU, ak, cV, cW, bf, H int32
	var cX, bg, bh, cY, cZ, I, c0, c1, al, am, c2, c3, an, c4, c5, bi int32
	var c6, c7, bj, bk, bl, c8, c9, da, db, dc, dd, ao, de, df, dg, dh int32
	var di, bm, bn, ap, dj, bo, bp, bq, br, aq, dk, bs, bt, ar, t, bu int32
	var dl, as, at, au, e, u, k, dm, av, dn, do, dp, dq, dr, ds, dt int32
	var bv, du, dv, dw, dx, dy, dz, dA, aw, dB, bw, J, bx, dC, ax, by int32
	var ay, dD, bz, p, bA, dE, az, bB, dF, dG, v, bC, bD, bE, dH, bF int32
	var aA, dI, bG, bH, dJ, dK, aB, dL, bI, dM, dN, bJ, bK, dO, dP, dQ int32
	var dR, dS, bL, dT, dU, dV, dW, dX, bM, dY, dZ, bN, bO, bP, d0, aC int32
	var K, d1, d2, d3, L, d4, d5, d6, d7, d8, bQ, bR, w, x, bS, bT int32
	var d9, aD, ea, eb, ec, ed, ee, N, ef, eg, eh, ei, aE, aF, O, bU int32
	var ej, ek, el, em, en, eo, ep, bV, eq, er, y, aG, aH, es, bW, aI int32
	var et, eu, bX, ev, ew, ex, ey, ez, eA, eB, P, eC, eD, eE, bY, eF int32
	var bZ, eG, Q, eH, aJ, eI, b0, b1, b2, b3, eJ, aK, eK, aL, b4, b5 int32
	var b6, eL, b7, aM, aN, eM, eN, R, eO, eP, eQ, b8, aO, aP, eR, eS int32
	var S, eT, eU, eV, b9, aQ, aR, eW, eX, T, eY, eZ, e0, aS, U, aT int32
	var e1, aU, e2, e3, e4, e5, e6, V, e7, e8, e9, fa, aV, aW, ca, aX int32
	var fb, fc, fd, fe, ff, fg, fh, z, fi, fj, W, fk, cb, fl, fm, n int32
	var fn, fo, A, fp, cc, fq, fr, cd, fs, aY, ft, X, fu, fv, fw, fx int32
	var fy, fz, Y, Z, aa, fA, fB, fC, fD, fE, fF, ab, fG, fH, fI, ce int32
	var fJ, aZ, fK, fL, fM, fN, fO, fP, fQ, fR, a0, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, cf, f0, f1, f2, f3, f4, f5, f6, cg, f7, f8, f9, ga int32
	var gb, gc, gd, f, g, h, i, ge, gf, gg, gh, gi, gj, q, gk, gl int32
	var gm int32
	_, _ = c5, fv
	r = 0
	ch = m.G1
	if ch == 2 {
		goto m
	}
	ac = l0
	B = l1
	a1 = r
	a2 = r
	a3 = r
	a4 = r
n:
	cs = m.G1
	if cs == 2 {
		goto o
	}
	d = r
p:
	cz = m.G1
	if cz == 0 {
		goto q
	}
	D = ac
	E = a1
	c = a2
	j = a3
	l = a4
r:
	cC = m.G1
	if cC == 0 {
		goto s
	}
	s = D
	F = E
t:
	cE = m.G1
	if F != 0 {
		goto u
	}
	bc = 1
v:
	if bc != 0 {
		goto w
	}
	br = s
	aq = F
x:
	dk = m.G1
	if dk == 0 {
		goto y
	}
	e = br
	u = aq
	k = l
z:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
B:
	dZ = m.G1
	if dZ == 0 {
		goto C
	}
	K = e
D:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 2) != 0 {
		goto E
	}
F:
	d3 = m.G1
	if d3 != 0 {
		goto G
	}
	L = c + 328
H:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
J:
	d6 = m.G1
	d7 = m.G1
	if d7 != 0 {
		goto K
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c+120)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d8
	bQ = c + 288
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	w = bQ
	x = bR
	bS = base.B2i32(bR == 0)
L:
	if bS != 0 {
		goto M
	}
	bT = 1
N:
	if bT != 0 {
		goto O
	}
	b2 = w
	b3 = x
P:
	eJ = m.G1
	if eJ == 0 {
		goto Q
	}
	b7 = b2
	aM = b3
	aN = k
R:
	eM = m.G1
	if eM == 0 {
		goto S
	}
	R = b7
T:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
V:
	eQ = m.G1
	if eQ == 0 {
		goto W
	}
	b8 = R
	aO = aM
	aP = aN
X:
	eR = m.G1
	if eR == 0 {
		goto Y
	}
	S = b8
Z:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
ab:
	eV = m.G1
	if eV == 0 {
		goto ac
	}
	b9 = S
	aQ = aO
	aR = aP
ad:
	eW = m.G1
	if eW == 0 {
		goto ae
	}
	T = b9
af:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(d == 7) != 0 {
		goto ag
	}
ah:
	e0 = m.G1
	if e0 == 0 {
		goto ai
	}
	aS = T
	U = aQ
	aT = aR
aj:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(d == 8) != 0 {
		goto ak
	}
	aZ = aS
al:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(d == 9) != 0 {
		goto am
	}
an:
	gd = m.G1
	if gd == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 24
	cl = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	co = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ac = cm
	B = cr
	a1 = cn
	a2 = co
	a3 = cp
	a4 = cq
	goto n
a:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = i
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = h
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 24
	m.StepsLeft = b
	return 0
o:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	d = cy
	goto p
q:
	cA = m.G0
	a5 = cA - 16
	m.G0 = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if a6 != 0 {
		goto ap
	}
	ad = 0
aq:
	a7 = *(*int32)(unsafe.Add(a, uint32(B+20)))
	C = a7 + 116
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a8 == 0 {
		goto ar
	}
	af = a8
as:
	D = base.B2i32(ad != af)
	E = af
	c = a7
	j = a5
	l = C
	goto r
ap:
	cB = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	ad = cB
	goto aq
ar:
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a9 != 0 {
		goto at
	}
	ae = ad
au:
	*(*int32)(unsafe.Add(a, uint32(C))) = ae
	af = ae
	goto as
at:
	ae = a9
	goto au
s:
	if D != 0 {
		b7 = D
		aM = E
		aN = l
		goto R
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c+125))))
	if ba != 0 {
		b8 = ba
		aO = E
		aP = l
		goto X
	}
	bb = c + 264
	cD = *(*int32)(unsafe.Add(a, uint32(bb)))
	s = bb
	F = base.B2i32(cD == 3)
	goto t
u:
	bc = cE
	goto v
w:
	ag = F
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	bd = 0
	if base.B2i32(cF == bd)|base.B2i32(d == bd) != 0 {
		goto aw
	}
ax:
	di = m.G1
	if di == 0 {
		goto ay
	}
	ap = ag
az:
	dj = m.G1
	if dj == 0 {
		goto aA
	}
	bq = s
aB:
	br = bq
	aq = ap
	goto x
aw:
	G = 0
	cG = m.G1
	if cG == 2 {
		goto aC
	}
	ai = G
	aj = G
	be = G
aD:
	cO = m.G1
	if cO == 2 {
		goto aE
	}
	ak = G
aF:
	cV = m.G1
	if cV == 0 {
		goto aG
	}
	H = be
aH:
	cX = m.G1
	bg = 0
	if base.B2i32(cX == bg)|base.B2i32(ak == bg) != 0 {
		goto aI
	}
aJ:
	cZ = m.G1
	if cZ == 0 {
		goto aK
	}
	al = ai
	am = aj
aL:
	c2 = m.G1
	if c2 == 0 {
		goto aM
	}
	an = am
aN:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(ak == 1) != 0 {
		goto aO
	}
c:
	c7 = m.G1
	if c7 == 0 {
		goto aP
	}
d:
	dh = m.G1
	if dh == 1 {
		f = s
		g = ag
		h = l
		i = 0
		goto a
	}
	goto ax
aC:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 12
	cK = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	cM = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = cN
	aj = cL
	be = cM
	goto aD
e:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bl
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bk
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bj
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 12
	goto d
aE:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ak = cU
	goto aF
aG:
	cW = m.G0
	bf = cW - 16
	m.G0 = bf
	H = bf
	goto aH
aI:
	bh = 0
	m.StepsLeft = b - 1
	Fn10063(m, bh)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		bj = ai
		bk = aj
		bl = bh
		goto e
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	I = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = I
	c0 = *(*int32)(unsafe.Add(a, uint32(I+20)))
	c1 = *(*int32)(unsafe.Add(a, uint32(I+16)))
	al = base.B2i32((c0^-1)&c1 == 0)
	am = I
	goto aL
aM:
	if al != 0 {
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(am+28)))
	an = c3
	goto aN
aO:
	m.StepsLeft = b - 1
	c5 = Fn9944(m, an, 0)
	a = m.M
	b = m.StepsLeft
	bi = 1
	c6 = m.G1
	if c6 == bi {
		bj = al
		bk = an
		bl = bi
		goto e
	}
	goto c
aP:
	m.G0 = H + 16
	goto d
ay:
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = base.B2i32(bm != 3)
	if bm != 3 {
		ag = bn
		goto av
	}
	ap = bn
	goto az
aA:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c+125))))
	bp = base.B2i32(bo == 1)
	if bo == 1 {
		b9 = bp
		aQ = ap
		aR = l
		goto ad
	}
	bq = bp
	goto aB
y:
	bs = *(*int32)(unsafe.Add(a, _consts[70]))
	if bs != 0 {
		as = bs
		at = aq
		au = l
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bt
	ar = 0
	t = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	bu = base.B2i32(t == ar)
	if t == ar {
		as = ar
		at = t
		au = bu
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t+12)))
	as = dl
	at = t
	au = bu
f:
	e = as
	u = at
	k = au
	goto z
A:
	av = 0
	dn = m.G1
	if dn == 2 {
		goto aQ
	}
	bv = av
aR:
	du = m.G1
	if du == 2 {
		goto aS
	}
	aw = av
aT:
	dB = m.G1
	if dB == 0 {
		goto aU
	}
	J = bv
	bx = av
aV:
	dC = m.G1
	if dC == 0 {
		goto aW
	}
	aA = J
aX:
	dI = m.G1
	bG = 0
	if base.B2i32(dI == bG)|base.B2i32(aw == bG) != 0 {
		goto aY
	}
aZ:
	dK = m.G1
	if dK == 0 {
		goto a0
	}
	aB = aA
a1:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(aw == 1) != 0 {
		goto a2
	}
a3:
	dN = m.G1
	if dN == 0 {
		goto a4
	}
g:
	bM = 1
	dY = m.G1
	if dY == bM {
		f = e
		g = u
		h = k
		i = bM
		goto a
	}
	goto B
aQ:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bv = dt
	goto aR
h:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = bK
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + bL
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = bJ
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + bL
	goto g
aS:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	aw = dA
	goto aT
aU:
	bw = *(*int32)(unsafe.Add(a, uint32(c+132)))
	J = bw
	bx = base.B2i32(bw == 0)
	goto aV
aW:
	if bx == 0 {
		goto a5
	}
a6:
	goto g
a7:
	aA = p
	goto aX
a5:
	ax = *(*int32)(unsafe.Add(a, uint32(e+136)))
	by = *(*int32)(unsafe.Add(a, uint32(e+132)))
	ay = by + J
	if uint32(ay) <= uint32(ax) {
		goto a8
	}
	if ax != 0 {
		goto a9
	}
	bz = 64
ba:
	p = bz
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) < uint32(ay) {
		p = p << 1
		goto bb
	}
	bA = e + 128
	dE = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.StepsLeft = b - 1
	az = Fn12595(m, dE, p<<2)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e+136))) = p
	*(*int32)(unsafe.Add(a, uint32(bA))) = az
	bB = 132
	dF = *(*int32)(unsafe.Add(a, uint32(c+bB)))
	dG = *(*int32)(unsafe.Add(a, uint32(e+bB)))
	v = dF
	bC = az
	bD = dG
bc:
	if 1073741824 <= uint32(v) {
		aB = v
		goto a1
	}
	if v == 0 {
		goto i
	}
	bE = v << 2
	if bE == 0 {
		goto i
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c+128)))
	base.MemoryCopy(m, bD<<2+bC, dH, bE)
i:
	bF = 132
	*(*int32)(unsafe.Add(a, uint32(e+bF))) = ay
	*(*int32)(unsafe.Add(a, uint32(c+bF))) = 0
	goto a6
a8:
	dD = *(*int32)(unsafe.Add(a, uint32(e+128)))
	v = J
	bC = dD
	bD = by
	goto bc
a9:
	bz = ax
	goto ba
aY:
	bH = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16778882, bH)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bJ = aA
		bK = bH
		goto h
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.StepsLeft = b - 1
	Fn5630(m, 4, aB)
	a = m.M
	b = m.StepsLeft
	bI = 1
	dM = m.G1
	if dM == bI {
		bJ = aB
		bK = bI
		goto h
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bN = *(*int32)(unsafe.Add(a, _consts[70]))
	if bN != 0 {
		aC = bN
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(bO+28)))
	if bP == 0 {
		goto bd
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	aC = d0
j:
	K = aC
	goto D
bd:
	aC = 0
	goto j
E:
	m.StepsLeft = b - 1
	Fn8224(m, K, c)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		f = K
		g = u
		h = k
		i = 2
		goto a
	}
	goto F
G:
	L = K
	goto H
I:
	m.StepsLeft = b - 1
	Fn5657(m, L)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		f = L
		g = u
		h = k
		i = 3
		goto a
	}
	goto J
K:
	w = L
	x = u
	bS = k
	goto L
M:
	bT = d6
	goto N
O:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(d == 4) != 0 {
		goto be
	}
	bZ = x
bf:
	eG = m.G1
	if eG == 0 {
		goto bg
	}
	b1 = w
bh:
	b2 = b1
	b3 = bZ
	goto P
be:
	aD = 0
	ea = m.G1
	if ea == 2 {
		goto bi
	}
	aE = x
	aF = 3955
	O = aD
	bU = aD
bj:
	ej = m.G1
	if ej == 2 {
		goto bk
	}
	bV = aD
bl:
	eq = m.G1
	if eq == 0 {
		goto bm
	}
	aG = aF
	aH = bU
bn:
	es = m.G1
	bW = 0
	if base.B2i32(es == bW)|base.B2i32(bV == bW) != 0 {
		goto bo
	}
	bX = O
bp:
	ev = m.G1
	if ev == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eF = m.G1
	if eF == 1 {
		f = w
		g = x
		h = k
		i = 4
		goto a
	}
	bZ = bY
	goto bf
bi:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 16
	ee = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	eg = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aE = ef
	aF = eg
	O = eh
	bU = ei
	goto bj
br:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = aI
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aE
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aH
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	bY = 0
	goto k
bk:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bV = ep
	goto bl
bm:
	er = m.G0
	y = er - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aF
	aG = y + 8
	aH = y
	goto bn
bo:
	aI = 0
	m.StepsLeft = b - 1
	et = Fn9318(m, aE, 4364, aI, aG, aI)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto br
	}
	bX = et
	goto bp
bq:
	m.G0 = aH + 16
	bY = bX
	goto k
bg:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	eH = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if 5 <= uint32(aJ) {
		goto bs
	}
	b0 = 0
bt:
	m.StepsLeft = b - 1
	Fn5720(m, eH, int32(int64(b0)+int64(int32(12)<<(uint(aJ)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5720(m, Q, 24)
	a = m.M
	b = m.StepsLeft
	b1 = Q
	goto bh
bs:
	eI = *(*int32)(unsafe.Add(a, uint32(aJ<<3)+uint32(_consts[82])))
	b0 = eI << 2
	goto bt
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(c+292)))
	if aK != 0 {
		goto bu
	}
bv:
	*(*int64)(unsafe.Add(a, uint32(c+288))) = 0
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(c+125))) = uint8(aL)
	b4 = c + 120
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+124))))
	eL = base.B2i32(b6 == aL)
	if b6 == aL {
		aS = eL
		U = b5
		aT = k
		goto aj
	}
	m.G0 = j + 16
	m.StepsLeft = b
	return b5
bu:
	eK = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	m.StepsLeft = b - 1
	Fn5623(m, eK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5623(m, aK)
	a = m.M
	b = m.StepsLeft
	goto bv
S:
	eN = *(*int32)(unsafe.Add(a, _consts[83]))
	R = eN
	goto T
U:
	m.StepsLeft = b - 1
	Fn4959(m, R, 16868353, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = R
		g = aM
		h = aN
		i = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	eS = *(*int32)(unsafe.Add(a, _consts[83]))
	S = eS
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4959(m, S, 16847462, 0)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		f = S
		g = aO
		h = aP
		i = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	eX = *(*int32)(unsafe.Add(a, _consts[83]))
	T = eX
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4959(m, T, 16847462, 0)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		f = T
		g = aQ
		h = aR
		i = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aU = 0
	e2 = m.G1
	if e2 == 2 {
		goto bw
	}
	aV = U
	aW = B
	ca = aU
	aX = aU
bx:
	fb = m.G1
	if fb == 2 {
		goto by
	}
	z = aU
bz:
	fi = m.G1
	if fi == 0 {
		goto bA
	}
	W = ca
bB:
	fk = m.G1
	cb = 0
	if base.B2i32(fk == cb)|base.B2i32(z == cb) != 0 {
		goto bC
	}
	n = aX
bD:
	fn = m.G1
	if fn == 0 {
		goto bE
	}
	A = W
bF:
	fp = m.G1
	if A != 0 {
		goto bG
	}
	cc = 1
bH:
	if cc != 0 {
		goto bI
	}
	X = A
bJ:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(z == 2) != 0 {
		goto bK
	}
bL:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(z == 3) != 0 {
		goto bM
	}
bN:
	fz = m.G1
	if fz == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fJ = m.G1
	if fJ == 1 {
		f = aS
		g = U
		h = aT
		i = 8
		goto a
	}
	aZ = ce
	goto al
bw:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 16
	e6 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(V)))
	e8 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aV = e7
	aW = fa
	ca = e8
	aX = e9
	goto bx
b:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = aa
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aV
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Z
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	ce = 0
	goto l
by:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	z = fh
	goto bz
bA:
	fj = *(*int32)(unsafe.Add(a, _consts[84]))
	W = fj
	goto bB
bC:
	m.StepsLeft = b - 1
	fl = Fn5005(m, W, 16955267, 24)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		Y = W
		Z = aX
		aa = 0
		goto b
	}
	n = fl
	goto bD
bE:
	fo = *(*int32)(unsafe.Add(a, _consts[85]))
	A = fo
	goto bF
bG:
	cc = fp
	goto bH
bI:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(z == 1) != 0 {
		goto bP
	}
	aY = A
bQ:
	ft = m.G1
	if ft == 0 {
		goto bR
	}
bS:
	X = aY
	goto bJ
bP:
	m.StepsLeft = b - 1
	fr = Fn9860(m, 16820767, 7)
	a = m.M
	b = m.StepsLeft
	cd = 1
	fs = m.G1
	if fs == cd {
		Y = A
		Z = n
		aa = cd
		goto b
	}
	aY = fr
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, _consts[85])) = aY
	goto bS
bK:
	m.StepsLeft = b - 1
	fv = Fn10564(m, n, X, aW)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		Y = X
		Z = n
		aa = 2
		goto b
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5152(m, 0, n, aV)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		Y = X
		Z = n
		aa = 3
		goto b
	}
	goto bN
bO:
	ce = n
	goto l
am:
	fL = m.G1
	if fL == 2 {
		goto bT
	}
	a0 = aZ
bU:
	fS = m.G1
	fT = m.G1
	if fT == 2 {
		goto bV
	}
	cf = 0
bW:
	if base.B2i32(fS == 0)|base.B2i32(cf == 0) != 0 {
		goto bX
	}
bY:
	f1 = m.G1
	if f1 == 0 {
		goto bZ
	}
b0:
	gc = m.G1
	if gc == 1 {
		f = aZ
		g = U
		h = aT
		i = 9
		goto a
	}
	goto an
bT:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	a0 = fR
	goto bU
b1:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = 0
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cg = 4
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + cg
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = a0
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + cg
	goto b0
bV:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cf = fZ
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn5154(m, a0, 6, 10)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto b1
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, cA, cB, cC, cD, cE, w, cF, cG, cH, cI, cJ, cK, c, bs, bt int32
	var bu, bv, x, cL, cM, cN, cO, cP, cQ, cR, d, cS, cT, bw, cU, cV int32
	var aE, bx, K, l, f, L, cW, by, e, y, cX, cY, cZ, z, N, c0 int32
	var bz, c1, c2, aF, c3, r, c4, bA, aG, aH, aI, B, c5, c6, bB, c7 int32
	var aJ, c8, bC, O, c9, da, C, db, P, dc, dd, de, df, dg, Q, dh int32
	var di, dj, dk, s, bD, bE, bF, dl, dm, dn, do, dp, dq, dr, bG, ds int32
	var dt, aK, bH, D, du, dv, aL, R, aM, aN, dw, bI, dx, dy, S, dz int32
	var bJ, dA, dB, aO, dC, dD, dE, dF, dG, dH, T, dI, dJ, dK, bK, dL int32
	var aP, dM, U, dN, dO, dP, V, p, n, o, dQ, W, dR, aQ, dS, dT int32
	var bL, bM, bN, aR, dU, X, dV, dW, dX, dY, dZ, Y, d0, d1, d2, bO int32
	var bP, bQ, d3, d4, d5, d6, d7, d8, d9, aS, ea, eb, aT, bR, ec, Z int32
	var aa, aU, ed, bS, ee, ef, q, eg, aV, eh, ei, ej, bT, ek, el, bU int32
	var bV, bW, em, en, eo, ep, eq, er, ab, es, et, eu, bX, ev, aW, ew int32
	var ac, ex, ey, E, ez, ad, eA, eB, eC, eD, eE, ae, eF, eG, eH, eI int32
	var t, bY, bZ, b0, eJ, eK, eL, eM, eN, eO, eP, b1, eQ, eR, aX, b2 int32
	var F, eS, eT, aY, af, aZ, a0, eU, b3, eV, eW, ag, eX, b4, eY, eZ int32
	var a1, e0, e1, e2, e3, e4, e5, ah, e6, e7, e8, b5, e9, a2, fa, ai int32
	var fb, fc, fd, b6, aj, fe, ak, ff, a3, fg, fh, fi, fj, fk, al, fl int32
	var fm, fn, fo, a4, am, b7, b8, fp, fq, fr, fs, ft, fu, fv, b9, fw int32
	var fx, a5, ca, a6, a7, fy, cb, cc, fz, fA, cd, fB, fC, fD, fE, fF int32
	var fG, fH, an, fI, fJ, fK, ce, fL, ao, fM, cf, cg, ap, a8, a9, ba int32
	var fN, ch, bb, aq, ar, fO, fP, G, fQ, ci, as, fR, fS, fT, fU, fV int32
	var at, fW, fX, fY, fZ, u, cj, ck, cl, f0, f1, f2, f3, f4, f5, f6 int32
	var cm, f7, f8, bc, cn, H, f9, ga, bd, au, be, bf, gb, co, gc, gd int32
	var av, ge, cp, gf, gg, bg, gh, gi, gj, gk, gl, gm, aw, gn, gp, gq int32
	var cq, gr, ax, gs, gt, gu, gv, cr, bh, bi, bj, gw, gx, ay, gy, az int32
	var gz, gA, gB, gC, gD, aA, gE, gF, gG, gH, v, cs, ct, cu, gI, gJ int32
	var gK, gL, gM, gN, gO, cv, gP, gQ, bk, cw, I, gR, gS, bl, aB, bm int32
	var bn, gT, cx, gU, gV, aC, gW, cy, gX, gY, bo, gZ, g0, g1, g2, g3 int32
	var g4, aD, g5, g6, g7, cz, g8, bp, g9, bq, ha, hb, hc, g, h, i int32
	var j, k, hd, he, hf, hg, hh, hi, A, hj, hk, hl int32
	var hm, br float64
	J = 0
	cA = m.G1
	if cA == 2 {
		goto z
	}
	c = l0
	bs = l1
	bt = l2
	bu = J
	bv = J
	x = J
A:
	cL = m.G1
	if cL == 2 {
		goto B
	}
	d = J
C:
	cS = m.G1
	if cS == 0 {
		goto D
	}
	K = bs
	l = bt
	f = bu
	L = bv
E:
	cW = m.G1
	if cW == 0 {
		goto F
	}
	e = K
	y = L
G:
	cX = m.G1
	if cX == 0 {
		goto H
	}
	z = y
	N = x
I:
	c0 = m.G1
	bz = 0
	if base.B2i32(c0 == bz)|base.B2i32(d == bz) != 0 {
		goto J
	}
	aF = N
K:
	c3 = m.G1
	if c3 != 0 {
		goto L
	}
	r = base.B2i32(aF == 0)
M:
	c4 = m.G1
	if c4 == 0 {
		goto N
	}
	aI = c
	B = z
O:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(d == 1) != 0 {
		goto P
	}
	aJ = aI
Q:
	c8 = m.G1
	if c8 == 0 {
		ap = aJ
		a8 = e
		a9 = B
		ba = r
		goto i
	}
	bC = aJ
	O = B
R:
	c9 = m.G1
	if c9 == 0 {
		goto S
	}
	C = bC
T:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(d == 2) != 0 {
		goto U
	}
	aP = e
V:
	dM = m.G1
	if dM == 0 {
		goto W
	}
	U = aP
X:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 3) != 0 {
		goto Y
	}
Z:
	dP = m.G1
	if dP == 0 {
		goto aa
	}
	V = C
	p = U
	n = O
	o = r
g:
	dQ = m.G1
	if dQ != 0 {
		goto ab
	}
	W = base.B2i32(p != 2)
ac:
	dR = m.G1
	if dR == 0 {
		goto ad
	}
	aQ = W
ae:
	dS = m.G1
	if dS|aQ == 0 {
		goto af
	}
	aR = aQ
ag:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(d == 4) != 0 {
		goto ah
	}
	aW = aR
ai:
	ew = m.G1
	if ew == 0 {
		ap = aW
		a8 = p
		a9 = n
		ba = o
		goto i
	}
	ac = aW
h:
	ex = m.G1
	if ex == 0 {
		goto aj
	}
	E = ac
ak:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(d == 5) != 0 {
		goto al
	}
	a2 = p
am:
	fa = m.G1
	if fa == 0 {
		goto an
	}
	ai = a2
ao:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 6) != 0 {
		goto ap
	}
aq:
	fd = m.G1
	if fd == 0 {
		goto ar
	}
	b6 = E
	aj = ai
as:
	fe = m.G1
	if fe != 0 {
		goto at
	}
	ak = 2
au:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 7) != 0 {
		goto av
	}
	ao = aj
aw:
	fM = m.G1
	if fM == 0 {
		goto ax
	}
	cg = ao
ay:
	ap = ak
	a8 = cg
	a9 = n
	ba = o
i:
	fN = m.G1
	if fN == 0 {
		goto az
	}
	ch = ap
	bb = a8
	aq = a9
	ar = ba
aA:
	fO = m.G1
	if fO == 0 {
		goto aB
	}
	G = ch
aC:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(d == 8) != 0 {
		goto aD
	}
	ax = bb
aE:
	gs = m.G1
	if gs == 0 {
		goto aF
	}
aG:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(d == 9) != 0 {
		goto aH
	}
aI:
	gv = m.G1
	if gv == 0 {
		goto aJ
	}
	cr = G
	bh = ax
	bi = aq
	bj = ar
aK:
	gw = m.G1
	if gw == 0 {
		goto aL
	}
	ay = cr
aM:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(d == 10) != 0 {
		goto aN
	}
	bp = bh
aO:
	g9 = m.G1
	if g9 == 0 {
		goto aP
	}
	bq = bp
aQ:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(d == 11) != 0 {
		goto aR
	}
aS:
	hc = m.G1
	if hc == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 24
	cE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = cF
	bs = cK
	bt = cG
	bu = cH
	bv = cI
	x = cJ
	goto A
a:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = k
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = j
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 24
	m.StepsLeft = b
	return 0
B:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	d = cR
	goto C
D:
	cT = m.G0
	bw = cT + -64
	m.G0 = bw
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if cU&4064 != 0 {
		goto aU
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aE = cV
aV:
	bx = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	K = aE
	l = bw
	f = bx
	L = base.B2i32(bx == 2)
	goto E
aU:
	aE = c + 16
	goto aV
F:
	if L != 0 {
		ch = c
		bb = K
		aq = L
		ar = x
		goto aA
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	e = by
	y = by & 1
	goto G
H:
	if y == 0 {
		goto aW
	}
aX:
	cZ = *(*int32)(unsafe.Add(a, _consts[86]))
	z = 0
	N = cZ
	goto I
aW:
	if e == 0 {
		V = c
		p = e
		n = y
		o = x
		goto g
	}
	if e&2 != 0 {
		V = c
		p = e
		n = y
		o = x
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if cY&31 != 10 {
		V = c
		p = e
		n = y
		o = x
		goto g
	}
	goto aX
J:
	m.StepsLeft = b - 1
	c1 = Fn7513(m, f, N)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		g = c
		h = e
		i = z
		j = N
		k = 0
		goto a
	}
	aF = c1
	goto K
L:
	r = aF
	goto M
N:
	if r != 0 {
		bC = c
		O = z
		goto R
	}
	if c == 0 {
		aG = c
		aH = z
		goto j
	}
	if c&3 != 0 {
		aG = c
		aH = z
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = bA
	aH = int32(uint32(bA) >> 31)
j:
	aI = aG
	B = aH
	goto O
P:
	m.StepsLeft = b - 1
	c6 = Fn7345(m, e, f, 3, B)
	a = m.M
	b = m.StepsLeft
	bB = 1
	c7 = m.G1
	if c7 == bB {
		g = aI
		h = e
		i = B
		j = r
		k = bB
		goto a
	}
	aJ = c6
	goto Q
S:
	da = *(*int32)(unsafe.Add(a, _consts[11]))
	C = da
	goto T
U:
	P = 0
	dc = m.G1
	if dc == 2 {
		goto aY
	}
	s = f
	bD = P
	bE = P
	bF = P
aZ:
	dl = m.G1
	if dl == 2 {
		goto a0
	}
	bG = P
a1:
	ds = m.G1
	if ds == 0 {
		goto a2
	}
	aL = s
	R = bD
	aM = bE
	aN = bF
a3:
	dw = m.G1
	bI = 0
	if base.B2i32(dw == bI)|base.B2i32(bG == bI) != 0 {
		goto a4
	}
	S = R
a5:
	dz = m.G1
	if dz == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dL = m.G1
	if dL == 1 {
		g = C
		h = e
		i = O
		j = r
		k = 2
		goto a
	}
	aP = bK
	goto V
aY:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 16
	dg = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(Q)))
	di = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	s = dh
	bD = di
	bE = dk
	bF = dj
	goto aZ
a7:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aL
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aM
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 16
	bK = 0
	goto k
a0:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bG = dr
	goto a1
a2:
	dt = m.G0
	aK = dt - 16
	m.G0 = aK
	if s == 0 {
		goto l
	}
	if s&3 != 0 {
		goto l
	}
	D = s + 4
b:
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	dv = Fn7493(m, du)
	a = m.M
	b = m.StepsLeft
	aL = 0
	R = dv
	aM = aK + 15
	aN = aK
	goto a3
l:
	switch s {
	case 0:
		D = 20116356
		goto b
	default:
	case 2:
		goto a8
	case 6:
		goto a9
	}
	if s&1 != 0 {
		goto ba
	}
	bH = 20117852
bb:
	D = bH
	goto b
a9:
	D = 20116352
	goto b
a8:
	D = 20116348
	goto b
ba:
	bH = 20116284
	goto bb
a4:
	m.StepsLeft = b - 1
	dx = Fn10462(m, R, aM, 4850)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto a7
	}
	S = dx
	goto a5
a6:
	if S == 2 {
		aO = aL
		goto m
	}
	bJ = S + 16
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if dA&32 == 0 {
		aO = bJ
		goto m
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aO = dB
m:
	m.G0 = aN + 16
	bK = aO
	goto k
W:
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = aP
	U = l + 48
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4959(m, C, 16814089, U)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		g = C
		h = U
		i = O
		j = r
		k = 3
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	W = V
	goto ac
ad:
	if W != 0 {
		b6 = W
		aj = p
		goto as
	}
	aQ = f & 1
	goto ae
af:
	dT = base.B2i32(f == 0)
	if f == 0 {
		ac = dT
		goto h
	}
	bL = f & 2
	if bL != 0 {
		ac = bL
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	bN = base.B2i32(bM&31 != 10)
	if bM&31 != 10 {
		ac = bN
		goto h
	}
	aR = bN
	goto ag
ah:
	X = 0
	dV = m.G1
	if dV == 2 {
		goto bc
	}
	br = math.Float64frombits(uint64(0x7ff0000000000000))
	bO = X
	bP = X
	bQ = X
bd:
	d3 = m.G1
	if d3 == 2 {
		goto be
	}
	aS = X
bf:
	ea = m.G1
	if ea == 0 {
		goto bg
	}
	Z = bO
	aa = bP
	aU = bQ
bh:
	ed = m.G1
	bS = 0
	if base.B2i32(ed == bS)|base.B2i32(aS == bS) != 0 {
		goto bi
	}
	q = Z
bj:
	eg = m.G1
	if eg == 0 {
		goto bk
	}
	aV = aa
bl:
	eh = m.G1
	if eh == 0 {
		goto bm
	}
bn:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(aS == 1) != 0 {
		goto bo
	}
c:
	el = m.G1
	if el == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ev = m.G1
	if ev == 1 {
		g = aR
		h = p
		i = n
		j = o
		k = 4
		goto a
	}
	aW = bX
	goto ai
bc:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 20
	dZ = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dZ)))
	hm = *(*float64)(unsafe.Add(a, uint32(Y)))
	d0 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	br = hm
	bO = d2
	bP = d0
	bQ = d1
	goto bd
o:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bW
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*float64)(unsafe.Add(a, uint32(ab))) = br
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = aU
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 20
	bX = 0
	goto n
be:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	aS = d9
	goto bf
bg:
	eb = m.G0
	aT = eb - 16
	m.G0 = aT
	m.StepsLeft = b - 1
	bR = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bR
	ec = *(*int32)(unsafe.Add(a, _consts[44]))
	Z = bR
	aa = ec
	aU = aT
	goto bh
bi:
	m.StepsLeft = b - 1
	ee = Fn5521(m, Z, aa, 4, 20)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bU = Z
		bV = aa
		bW = 0
		goto o
	}
	q = ee
	goto bj
bk:
	*(*float64)(unsafe.Add(a, uint32(q+12))) = br
	aV = base.B2i32(q == 0)
	goto bl
bm:
	if aV != 0 {
		goto c
	}
	if q&3 != 0 {
		goto c
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if ei&8 != 0 {
		goto c
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn10463(m, q)
	a = m.M
	b = m.StepsLeft
	bT = 1
	ek = m.G1
	if ek == bT {
		bU = q
		bV = aV
		bW = bT
		goto o
	}
	goto c
bp:
	m.G0 = aU + 16
	bX = q
	goto n
aj:
	ey = *(*int32)(unsafe.Add(a, _consts[11]))
	E = ey
	goto ak
al:
	ad = 0
	eA = m.G1
	if eA == 2 {
		goto bq
	}
	t = f
	bY = ad
	bZ = ad
	b0 = ad
br:
	eJ = m.G1
	if eJ == 2 {
		goto bs
	}
	b1 = ad
bt:
	eQ = m.G1
	if eQ == 0 {
		goto bu
	}
	aY = t
	af = bY
	aZ = bZ
	a0 = b0
bv:
	eU = m.G1
	b3 = 0
	if base.B2i32(eU == b3)|base.B2i32(b1 == b3) != 0 {
		goto bw
	}
	ag = af
bx:
	eX = m.G1
	if eX == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e9 = m.G1
	if e9 == 1 {
		g = E
		h = p
		i = n
		j = o
		k = 5
		goto a
	}
	a2 = b5
	goto am
bq:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 16
	eE = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(ae)))
	eG = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	t = eF
	bY = eG
	bZ = eI
	b0 = eH
	goto br
bz:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aZ
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 16
	b5 = 0
	goto p
bs:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	b1 = eP
	goto bt
bu:
	eR = m.G0
	aX = eR - 16
	m.G0 = aX
	if t == 0 {
		goto q
	}
	if t&3 != 0 {
		goto q
	}
	F = t + 4
d:
	eS = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	eT = Fn7493(m, eS)
	a = m.M
	b = m.StepsLeft
	aY = 0
	af = eT
	aZ = aX + 15
	a0 = aX
	goto bv
q:
	switch t {
	case 0:
		F = 20116356
		goto d
	default:
	case 2:
		goto bA
	case 6:
		goto bB
	}
	if t&1 != 0 {
		goto bC
	}
	b2 = 20117852
bD:
	F = b2
	goto d
bB:
	F = 20116352
	goto d
bA:
	F = 20116348
	goto d
bC:
	b2 = 20116284
	goto bD
bw:
	m.StepsLeft = b - 1
	eV = Fn10462(m, af, aZ, 4850)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		goto bz
	}
	ag = eV
	goto bx
by:
	if ag == 2 {
		a1 = aY
		goto r
	}
	b4 = ag + 16
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if eY&32 == 0 {
		a1 = b4
		goto r
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b4)))
	a1 = eZ
r:
	m.G0 = a0 + 16
	b5 = a1
	goto p
an:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = a2
	ai = l + 16
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4959(m, E, 16814089, ai)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		g = E
		h = ai
		i = n
		j = o
		k = 6
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	ak = b6
	goto au
av:
	a3 = 0
	fg = m.G1
	if fg == 2 {
		goto bE
	}
	a4 = aj
	am = 3153
	b7 = a3
	b8 = a3
bF:
	fp = m.G1
	if fp == 2 {
		goto bG
	}
	b9 = a3
bH:
	fw = m.G1
	if fw == 0 {
		goto bI
	}
	a6 = b7
	a7 = b8
bJ:
	fy = m.G1
	cb = 0
	if base.B2i32(fy == cb)|base.B2i32(b9 == cb) != 0 {
		goto bK
	}
	cd = am
bL:
	fB = m.G1
	if fB == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fL = m.G1
	if fL == 1 {
		g = ak
		h = aj
		i = n
		j = o
		k = 7
		goto a
	}
	ao = ce
	goto aw
bE:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 16
	fk = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(al)))
	fm = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(al)+12))
	a4 = fl
	am = fm
	b7 = fo
	b8 = fn
	goto bF
bN:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = cc
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a4
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a6
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	ce = 0
	goto s
bG:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	b9 = fv
	goto bH
bI:
	fx = m.G0
	a5 = fx - 16
	m.G0 = a5
	ca = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ca
	a6 = ca
	a7 = a5
	goto bJ
bK:
	cc = 0
	m.StepsLeft = b - 1
	fz = Fn10750(m, a6, a4, am, cc)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bN
	}
	cd = fz
	goto bL
bM:
	m.G0 = a7 + 16
	ce = cd
	goto s
ax:
	cf = base.B2i32(ao == 0)
	if ao == 0 {
		cr = ak
		bh = cf
		bi = n
		bj = o
		goto aK
	}
	cg = cf
	goto ay
az:
	m.G0 = l - -64
	m.StepsLeft = b
	return ap
aB:
	fP = *(*int32)(unsafe.Add(a, _consts[11]))
	G = fP
	goto aC
aD:
	ci = 2
	as = 0
	fR = m.G1
	if fR == ci {
		goto bO
	}
	u = ci
	cj = as
	ck = as
	cl = as
bP:
	f0 = m.G1
	if f0 == 2 {
		goto bQ
	}
	cm = as
bR:
	f7 = m.G1
	if f7 == 0 {
		goto bS
	}
	bd = u
	au = cj
	be = ck
	bf = cl
bT:
	gb = m.G1
	co = 0
	if base.B2i32(gb == co)|base.B2i32(cm == co) != 0 {
		goto bU
	}
	av = au
bV:
	ge = m.G1
	if ge == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gr = m.G1
	if gr == 1 {
		g = G
		h = bb
		i = aq
		j = ar
		k = 8
		goto a
	}
	ax = cq
	goto aE
bO:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 16
	fV = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(at)))
	fX = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	u = fW
	cj = fX
	ck = fZ
	cl = fY
	goto bP
bX:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = 0
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bd
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = be
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 16
	cq = 0
	goto t
bQ:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cm = f6
	goto bR
bS:
	f8 = m.G0
	bc = f8 - 16
	m.G0 = bc
	if u == 0 {
		goto u
	}
	if u&3 != 0 {
		goto u
	}
	H = u + 4
e:
	f9 = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	ga = Fn7493(m, f9)
	a = m.M
	b = m.StepsLeft
	bd = 0
	au = ga
	be = bc + 15
	bf = bc
	goto bT
u:
	switch u {
	case 0:
		H = 20116356
		goto e
	default:
	case 2:
		goto bY
	case 6:
		goto bZ
	}
	if u&1 != 0 {
		goto b0
	}
	cn = 20117852
b1:
	H = cn
	goto e
bZ:
	H = 20116352
	goto e
bY:
	H = 20116348
	goto e
b0:
	cn = 20116284
	goto b1
bU:
	m.StepsLeft = b - 1
	gc = Fn10462(m, au, be, 4850)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		goto bX
	}
	av = gc
	goto bV
bW:
	if av == 2 {
		bg = bd
		goto v
	}
	cp = av + 16
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if gf&32 == 0 {
		bg = cp
		goto v
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cp)))
	bg = gg
v:
	m.G0 = bf + 16
	cq = bg
	goto t
aF:
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4959(m, G, 16814089, l)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		g = G
		h = ax
		i = aq
		j = ar
		k = 9
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	gx = *(*int32)(unsafe.Add(a, _consts[11]))
	ay = gx
	goto aM
aN:
	az = 0
	gz = m.G1
	if gz == 2 {
		goto b2
	}
	v = f
	cs = az
	ct = az
	cu = az
b3:
	gI = m.G1
	if gI == 2 {
		goto b4
	}
	cv = az
b5:
	gP = m.G1
	if gP == 0 {
		goto b6
	}
	bl = v
	aB = cs
	bm = ct
	bn = cu
b7:
	gT = m.G1
	cx = 0
	if base.B2i32(gT == cx)|base.B2i32(cv == cx) != 0 {
		goto b8
	}
	aC = aB
b9:
	gW = m.G1
	if gW == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	g8 = m.G1
	if g8 == 1 {
		g = ay
		h = bh
		i = bi
		j = bj
		k = 10
		goto a
	}
	bp = cz
	goto aO
b2:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 16
	gD = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(aA)))
	gF = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	v = gE
	cs = gF
	ct = gH
	cu = gG
	goto b3
cb:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = 0
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bl
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bm
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 16
	cz = 0
	goto w
b4:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	cv = gO
	goto b5
b6:
	gQ = m.G0
	bk = gQ - 16
	m.G0 = bk
	if v == 0 {
		goto x
	}
	if v&3 != 0 {
		goto x
	}
	I = v + 4
f:
	gR = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	gS = Fn7493(m, gR)
	a = m.M
	b = m.StepsLeft
	bl = 0
	aB = gS
	bm = bk + 15
	bn = bk
	goto b7
x:
	switch v {
	case 0:
		I = 20116356
		goto f
	default:
	case 2:
		goto cc
	case 6:
		goto cd
	}
	if v&1 != 0 {
		goto ce
	}
	cw = 20117852
cf:
	I = cw
	goto f
cd:
	I = 20116352
	goto f
cc:
	I = 20116348
	goto f
ce:
	cw = 20116284
	goto cf
b8:
	m.StepsLeft = b - 1
	gU = Fn10462(m, aB, bm, 4850)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto cb
	}
	aC = gU
	goto b9
ca:
	if aC == 2 {
		bo = bl
		goto y
	}
	cy = aC + 16
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if gX&32 == 0 {
		bo = cy
		goto y
	}
	gY = *(*int32)(unsafe.Add(a, uint32(cy)))
	bo = gY
y:
	m.G0 = bn + 16
	cz = bo
	goto w
aP:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = bp
	bq = l + 32
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4959(m, ay, 16814089, bq)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		g = ay
		h = bq
		i = bi
		j = bj
		k = 11
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8588(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ce, cf, cg, ch, ci, v, cj, ck, cl, cm, cn, co, E, be, bf int32
	var aI, bg, bh, cp, cq, cr, cs, ct, cu, cv, d, cw, cx, X, F, bi int32
	var aJ, cy, bj, bk, aK, n, w, u, cz, bl, bm, cA, cB, cC, cD, cE int32
	var bn, cF, aL, cG, cH, cI, cJ, cK, cL, cM, aM, cN, bo, cO, cP, Y int32
	var cQ, cR, bp, cS, bq, cT, br, bs, cU, cV, cW, cX, cY, cZ, bt, c0 int32
	var c1, c2, bu, c3, k, c4, aN, c5, c6, bv, aO, aP, bw, c7, aQ, bx int32
	var by, c8, bz, bA, bB, aR, aS, bC, c9, bD, J, K, bE, Z, bF, aa int32
	var ab, da, db, bG, dc, ac, dd, de, ad, df, dg, dh, aT, di, o, L int32
	var x, dj, dk, dl, y, dm, N, dn, bH, do, dp, dq, dr, ds, bI, dt int32
	var du, ae, aU, dv, dw, dx, dy, dz, dA, dB, dC, bJ, dD, dE, bK, dF int32
	var dG, dH, dI, dJ, dK, dL, bL, dM, dN, dO, bM, dP, p, dQ, aV, dR int32
	var dS, dT, dU, dV, af, dW, dX, dY, dZ, G, z, bN, bO, d0, d1, d2 int32
	var d3, d4, d5, d6, O, d7, d8, bP, q, ag, d9, bQ, ea, bR, eb, ec int32
	var aW, ed, s, ee, P, ef, eg, eh, ei, bS, ej, aX, ek, Q, el, ah int32
	var ai, em, bT, en, eo, ep, eq, aj, er, bU, es, et, bV, aY, eu, ak int32
	var al, am, an, ev, ew, ex, ey, ez, eA, ao, eB, eC, eD, bW, eE, c int32
	var eF, aZ, eG, eH, eI, eJ, eK, ap, eL, eM, eN, eO, H, A, bX, bY int32
	var eP, eQ, eR, eS, eT, eU, eV, R, eW, eX, bZ, r, aq, eY, b0, eZ int32
	var b1, e0, e1, a0, e2, t, e3, S, e4, e5, e6, e7, b2, e8, a1, e9 int32
	var T, fa, ar, as, fb, b3, fc, fd, fe, ff, at, fg, b4, fh, fi, b5 int32
	var a2, fj, au, av, aw, ax, fk, fl, fm, fn, fo, fp, ay, fq, fr, fs int32
	var b6, ft, l, fu, a3, fv, a4, fw, b7, b8, b9, a5, a6, fx, fy, fz int32
	var U, fA, az, fB, fC, fD, aA, fE, aB, fF, fG, fH, a7, fI, I, B int32
	var fJ, fK, aC, fL, fM, fN, V, fO, fP, aD, fQ, fR, fS, aE, fT, aF int32
	var aG, fU, fV, fW, fX, fY, fZ, a8, aH, a9, f0, f1, f2, ca, ba, f3 int32
	var e, f, g, h, i, j, f4, f5, f6, f7, f8, f9, C, ga, gb, gc int32
	var gd, cb, W, ge, cc, bb, gf, bc, gg, bd float64
	var cd int64
	D = 0
	ce = m.G1
	if ce == 2 {
		goto y
	}
	E = l0
	be = D
	bf = D
	aI = D
	bg = D
	bh = D
	cb = float64(0)
z:
	cp = m.G1
	if cp == 2 {
		goto A
	}
	d = D
B:
	cw = m.G1
	if cw == 0 {
		goto C
	}
	aK = be
	n = bf
	w = bg
	u = bh
	bc = cb
D:
	cz = m.G1
	bl = 0
	if base.B2i32(cz == bl)|base.B2i32(d == bl) != 0 {
		goto E
	}
	k = aK
F:
	c4 = m.G1
	if c4 != 0 {
		goto G
	}
	aN = base.B2i32(k&1 == 0)
H:
	c5 = m.G1
	if c5 == 0 {
		goto I
	}
	aa = E
	ab = aN
J:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(d == 1) != 0 {
		goto K
	}
	ac = k
L:
	dd = m.G1
	if dd == 0 {
		goto M
	}
	ad = aa
N:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	aT = ac
P:
	di = m.G1
	if di == 0 {
		ba = aT
		goto j
	}
	o = ad
	L = aT
	x = ab
k:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(d == 3) != 0 {
		goto Q
	}
	y = n
R:
	dm = m.G1
	if dm != 0 {
		goto S
	}
	N = 54 - u
T:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 4) != 0 {
		goto U
	}
	p = u
V:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(d == 5) != 0 {
		goto W
	}
	c = N
X:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(d == 6) != 0 {
		goto Y
	}
	l = y
Z:
	fu = m.G1
	if fu != 0 {
		goto aa
	}
	a3 = base.B2i32(c&1 == 0)
ab:
	fv = m.G1
	if fv == 0 {
		goto ac
	}
	a6 = a3
ad:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
	U = a6
af:
	fA = m.G1
	if fA == 0 {
		goto ag
	}
	az = U
l:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(d == 8) != 0 {
		goto ah
	}
	aA = az
ai:
	fE = m.G1
	if fE|aA&-3 == 0 {
		I = c
		B = aA
		goto e
	}
	aB = aA
m:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(d == 9) != 0 {
		goto aj
	}
	a7 = c
ak:
	fI = m.G1
	if fI == 0 {
		ba = a7
		goto j
	}
	I = a7
	B = aB
e:
	fJ = m.G1
	if fJ == 0 {
		goto al
	}
	aC = o
am:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(d == 10) != 0 {
		goto an
	}
	V = aC
ao:
	fO = m.G1
	if fO == 0 {
		goto ap
	}
	aD = I
aq:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(d == 11) != 0 {
		goto ar
	}
	aE = aD
as:
	fT = m.G1
	if fT == 0 {
		goto at
	}
	aF = l
	aG = p
au:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(d == 12) != 0 {
		goto av
	}
aw:
	fW = m.G1
	if fW == 0 {
		goto ax
	}
	a8 = V
	aH = aE
	a9 = aF
ay:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(d == 13) != 0 {
		goto az
	}
	ca = aH
aA:
	ba = ca
j:
	f3 = m.G1
	if f3 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 32
	ci = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(v)))
	ck = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+20))
	gd = *(*float64)(unsafe.Add(a, uint32(v)+24))
	co = *(*int32)(unsafe.Add(a, uint32(v)+4))
	E = cj
	be = co
	bf = ck
	aI = cl
	bg = cm
	bh = cn
	cb = gd
	goto z
a:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = j
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = i
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = bc
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 32
	m.StepsLeft = b
	return 0
A:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	d = cv
	goto B
C:
	cx = m.G0
	X = cx - 16
	m.G0 = X
	W = *(*float64)(unsafe.Add(a, uint32(E+12)))
	F = X + 4
	cd = base.I64_reinterpret_f64(W)
	bi = 2047
	aJ = base.I32_wrap_i64(int64(uint64(cd)>>52)) & bi
	if aJ != bi {
		goto aC
	}
	cc = W
aD:
	bb = cc
n:
	bj = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bk = 53
	m.StepsLeft = b - 1
	gf = Fn12506(m, bb, bk)
	a = m.M
	b = m.StepsLeft
	aK = F
	n = bj - bk
	w = X
	u = bj
	bc = gf
	goto D
aC:
	if aJ != 0 {
		*(*int32)(unsafe.Add(a, uint32(F))) = aJ - 1022
		cc = base.F64_reinterpret_i64(cd&-9218868437227405313 | 4602678819172646912)
		goto aD
	}
	if base.F64_eq(W, float64(0)) == 0 {
		m.StepsLeft = b - 1
		ge = Fn12489(m, base.F64_mul(W, float64(1.8446744073709552e+19)), F)
		a = m.M
		b = m.StepsLeft
		cy = *(*int32)(unsafe.Add(a, uint32(F)))
		*(*int32)(unsafe.Add(a, uint32(F))) = cy + -64
		bb = ge
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	bb = W
	goto n
E:
	bm = 0
	cA = m.G1
	if cA == 2 {
		goto aE
	}
	bd = bc
	aL = bm
aF:
	cG = m.G1
	if cG == 2 {
		goto aG
	}
	aM = bm
aH:
	cN = m.G1
	bo = 0
	if base.B2i32(cN == bo)|base.B2i32(aM == bo) != 0 {
		goto aI
	}
	Y = aL
aJ:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(aM == 1) != 0 {
		goto aK
	}
	bq = Y
aL:
	cT = m.G1
	if cT == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c3 = m.G1
	if c3 == 1 {
		e = E
		f = aK
		g = n
		h = aI
		i = u
		j = 0
		goto a
	}
	k = bu
	goto F
aE:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 12
	cE = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(cE)))
	gg = *(*float64)(unsafe.Add(a, uint32(bn)))
	cF = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	bd = gg
	aL = cF
	goto aF
p:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = bs
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*float64)(unsafe.Add(a, uint32(bt))) = bd
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = br
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	bu = 0
	goto o
aG:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aM = cM
	goto aH
aI:
	m.StepsLeft = b - 1
	cO = Fn4155(m, bd)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		br = aL
		bs = 0
		goto p
	}
	Y = cO
	goto aJ
aK:
	m.StepsLeft = b - 1
	cR = Fn4116(m, Y)
	a = m.M
	b = m.StepsLeft
	bp = 1
	cS = m.G1
	if cS == bp {
		br = Y
		bs = bp
		goto p
	}
	bq = cR
	goto aL
aM:
	bu = bq
	goto o
G:
	aN = aI
	goto H
I:
	if aN == 0 {
		goto aN
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if aO&16384 == 0 {
		goto aO
	}
	aQ = 1
	bx = aO & 16744448
	if bx == 0 {
		J = aQ
		goto b
	}
	by = k + 12
	c8 = *(*int32)(unsafe.Add(a, uint32(by)))
	if c8 == 0 {
		goto aP
	}
	K = 0
f:
	if K != 0 {
		Z = K
		goto g
	}
	bE = base.B2i32(n < 0)
	if n < 0 {
		o = E
		L = k
		x = bE
		goto k
	}
	Z = bE
g:
	bF = 1
	aa = n<<(uint(bF)%32) | bF
	ab = Z
	goto J
aN:
	c6 = base.B2i32(k == 1)
	if k == 1 {
		Z = c6
		goto g
	}
	bv = base.B2i32(0 <= n)
	if 0 <= n {
		Z = bv
		goto g
	}
	o = E
	L = k
	x = bv
	goto k
b:
	K = J
	goto f
q:
	J = 1
	goto b
r:
	aS = aR<<2 + bB - 4
	bC = aR
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if c9 != 0 {
		goto aR
	}
	bD = bC - 1
	if bD != 0 {
		aS = aS - 4
		bC = bD
		goto aQ
	}
	goto q
aP:
	if bx == 32768 {
		J = aQ
		goto b
	}
	bA = int32(uint32(aO)>>15) & 511
	if bA == 0 {
		J = aQ
		goto b
	}
	bB = by
	aR = bA
	goto r
aS:
	bz = 1
	if aP != bz {
		bB = bw
		aR = aP
		goto r
	}
	J = bz
	goto b
aO:
	aP = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if aP == 0 {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k+16)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if c7 == 0 {
		goto aS
	}
	K = 0
	goto f
aR:
	K = 0
	goto f
K:
	m.StepsLeft = b - 1
	db = Fn7385(m, k, aa)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dc = m.G1
	if dc == bG {
		e = aa
		f = k
		g = n
		h = ab
		i = u
		j = bG
		goto a
	}
	ac = db
	goto L
M:
	de = *(*int32)(unsafe.Add(a, _consts[87]))
	ad = de
	goto N
O:
	m.StepsLeft = b - 1
	dg = Fn8532(m, ad, ac, 3)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		e = ad
		f = ac
		g = n
		h = ab
		i = u
		j = 2
		goto a
	}
	aT = dg
	goto P
Q:
	m.StepsLeft = b - 1
	dk = Fn7334(m, 5, L)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		e = o
		f = L
		g = n
		h = x
		i = u
		j = 3
		goto a
	}
	y = dk
	goto R
S:
	N = L
	goto T
U:
	bH = 2
	do = m.G1
	if do == bH {
		goto aT
	}
	ae = bH
	aU = N
aU:
	dv = m.G1
	dw = m.G1
	if dw == 2 {
		goto aV
	}
	bJ = 0
aW:
	if base.B2i32(dv == 0)|base.B2i32(bJ == 0) != 0 {
		goto aX
	}
	bK = ae
aY:
	dF = m.G1
	if dF == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dP = m.G1
	if dP == 1 {
		e = o
		f = N
		g = y
		h = x
		i = u
		j = 4
		goto a
	}
	p = bM
	goto V
aT:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(bI)))
	du = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	ae = dt
	aU = du
	goto aU
a0:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ae
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aU
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	bM = 0
	goto s
aV:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	bJ = dC
	goto aW
aX:
	m.StepsLeft = b - 1
	dD = Fn7330(m, ae, aU)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto a0
	}
	bK = dD
	goto aY
aZ:
	bM = bK
	goto s
W:
	aV = 0
	dR = m.G1
	if dR == 2 {
		goto a1
	}
	G = y
	z = 3
	bN = aV
	bO = aV
a2:
	d0 = m.G1
	if d0 == 2 {
		goto a3
	}
	O = aV
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
	q = bN
	ag = bO
a6:
	d9 = m.G1
	if ag != 0 {
		goto a7
	}
	bQ = 1
a8:
	if bQ != 0 {
		goto a9
	}
	s = G
ba:
	ee = m.G1
	if ee != 0 {
		goto bb
	}
	P = base.B2i32(s == 0)
bc:
	ef = m.G1
	if ef == 0 {
		goto bd
	}
be:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(O == 1) != 0 {
		goto bf
	}
	aX = s
bg:
	ek = m.G1
	if ek == 0 {
		aY = aX
		goto t
	}
	Q = aX
h:
	el = m.G1
	if el == 0 {
		goto bh
	}
	ah = Q
	ai = z
bi:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(O == 2) != 0 {
		goto bj
	}
bk:
	eo = m.G1
	if eo == 0 {
		goto bl
	}
	aj = ah
bm:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(O == 3) != 0 {
		goto bn
	}
	bV = aj
bo:
	aY = bV
t:
	eu = m.G1
	if eu == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	eE = m.G1
	if eE == 1 {
		e = o
		f = N
		g = y
		h = x
		i = p
		j = 5
		goto a
	}
	c = bW
	goto X
a1:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 16
	dV = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(af)))
	dX = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(af)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	G = dW
	z = dZ
	bN = dX
	bO = dY
	goto a2
c:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = an
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ak
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = am
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	bW = 0
	goto u
a3:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	O = d6
	goto a4
a5:
	d8 = m.G0
	bP = d8 - 16
	m.G0 = bP
	q = bP
	ag = base.B2i32(G&1 == 0)
	goto a6
a7:
	bQ = d9
	goto a8
a9:
	ea = m.G1
	bR = 0
	if base.B2i32(ea == bR)|base.B2i32(O == bR) != 0 {
		goto bq
	}
	aW = G
br:
	ed = m.G1
	if ed == 0 {
		aY = aW
		goto t
	}
	s = aW
	goto ba
bq:
	m.StepsLeft = b - 1
	eb = Fn7341(m, G, z)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		ak = G
		al = z
		am = ag
		an = 0
		goto c
	}
	aW = eb
	goto br
bb:
	P = ag
	goto bc
bd:
	if P != 0 {
		Q = s
		goto h
	}
	if s&2 != 0 {
		Q = s
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if eg&31 != 10 {
		Q = s
		goto h
	}
	goto be
bf:
	m.StepsLeft = b - 1
	ei = Fn4176(m, s, z)
	a = m.M
	b = m.StepsLeft
	bS = 1
	ej = m.G1
	if ej == bS {
		ak = s
		al = z
		am = P
		an = bS
		goto c
	}
	aX = ei
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = z
	ah = q + 12
	ai = q + 8
	goto bi
bj:
	bT = 1
	m.StepsLeft = b - 1
	Fn7301(m, ah, ai, bT)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == bT {
		ak = ah
		al = ai
		am = P
		an = 2
		goto c
	}
	goto bk
bl:
	ep = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aj = eq
	goto bm
bn:
	bU = 1
	m.StepsLeft = b - 1
	es = Fn10737(m, aj, 45, bU, q)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == bU {
		ak = aj
		al = ai
		am = P
		an = 3
		goto c
	}
	bV = es
	goto bo
bp:
	m.G0 = q + 16
	bW = aY
	goto u
Y:
	aZ = 0
	eG = m.G1
	if eG == 2 {
		goto bs
	}
	H = y
	A = 3
	bX = aZ
	bY = aZ
bt:
	eP = m.G1
	if eP == 2 {
		goto bu
	}
	R = aZ
bv:
	eW = m.G1
	if eW == 0 {
		goto bw
	}
	r = bX
	aq = bY
bx:
	eY = m.G1
	if aq != 0 {
		goto by
	}
	b0 = 1
bz:
	if b0 != 0 {
		goto bA
	}
	t = H
bB:
	e3 = m.G1
	if e3 != 0 {
		goto bC
	}
	S = base.B2i32(t == 0)
bD:
	e4 = m.G1
	if e4 == 0 {
		goto bE
	}
bF:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(R == 1) != 0 {
		goto bG
	}
	a1 = t
bH:
	e9 = m.G1
	if e9 == 0 {
		a2 = a1
		goto v
	}
	T = a1
i:
	fa = m.G1
	if fa == 0 {
		goto bI
	}
	ar = T
	as = A
bJ:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(R == 2) != 0 {
		goto bK
	}
bL:
	fd = m.G1
	if fd == 0 {
		goto bM
	}
	at = ar
bN:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(R == 3) != 0 {
		goto bO
	}
	b5 = at
bP:
	a2 = b5
v:
	fj = m.G1
	if fj == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ft = m.G1
	if ft == 1 {
		e = o
		f = c
		g = y
		h = x
		i = p
		j = 6
		goto a
	}
	l = b6
	goto Z
bs:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 16
	eK = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(ap)))
	eM = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	H = eL
	A = eO
	bX = eM
	bY = eN
	goto bt
d:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = ax
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = au
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = aw
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 16
	b6 = 0
	goto w
bu:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	R = eV
	goto bv
bw:
	eX = m.G0
	bZ = eX - 16
	m.G0 = bZ
	r = bZ
	aq = base.B2i32(H&1 == 0)
	goto bx
by:
	b0 = eY
	goto bz
bA:
	eZ = m.G1
	b1 = 0
	if base.B2i32(eZ == b1)|base.B2i32(R == b1) != 0 {
		goto bR
	}
	a0 = H
bS:
	e2 = m.G1
	if e2 == 0 {
		a2 = a0
		goto v
	}
	t = a0
	goto bB
bR:
	m.StepsLeft = b - 1
	e0 = Fn7340(m, H, A)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		au = H
		av = A
		aw = aq
		ax = 0
		goto d
	}
	a0 = e0
	goto bS
bC:
	S = aq
	goto bD
bE:
	if S != 0 {
		T = t
		goto i
	}
	if t&2 != 0 {
		T = t
		goto i
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if e5&31 != 10 {
		T = t
		goto i
	}
	goto bF
bG:
	m.StepsLeft = b - 1
	e7 = Fn4171(m, t, A)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	e8 = m.G1
	if e8 == b2 {
		au = t
		av = A
		aw = S
		ax = b2
		goto d
	}
	a1 = e7
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = A
	ar = r + 12
	as = r + 8
	goto bJ
bK:
	b3 = 1
	m.StepsLeft = b - 1
	Fn7301(m, ar, as, b3)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == b3 {
		au = ar
		av = as
		aw = S
		ax = 2
		goto d
	}
	goto bL
bM:
	fe = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(r)+12))
	at = ff
	goto bN
bO:
	b4 = 1
	m.StepsLeft = b - 1
	fh = Fn10737(m, at, 43, b4, r)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == b4 {
		au = at
		av = as
		aw = S
		ax = 3
		goto d
	}
	b5 = fh
	goto bP
bQ:
	m.G0 = r + 16
	b6 = a2
	goto w
aa:
	a3 = x
	goto ab
ac:
	if a3 == 0 {
		goto bT
	}
	fw = base.B2i32(c == 0)
	if c == 0 {
		a5 = fw
		goto x
	}
	b7 = c & 2
	if b7 != 0 {
		a5 = b7
		goto x
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	b9 = base.B2i32(b8&31 == 10)
	if b8&31 == 10 {
		az = b9
		goto l
	}
	a5 = b9
x:
	a6 = a5
	goto ad
bT:
	a4 = base.B2i32(l&1 == 0)
	if l&1 == 0 {
		az = a4
		goto l
	}
	if c == l {
		aB = a4
		goto m
	}
	I = c
	B = a4
	goto e
ae:
	m.StepsLeft = b - 1
	fy = Fn8586(m, c, l)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		e = o
		f = c
		g = l
		h = a6
		i = p
		j = 7
		goto a
	}
	U = fy
	goto af
ag:
	if U == 0 {
		I = c
		B = U
		goto e
	}
	aB = U
	goto m
ah:
	m.StepsLeft = b - 1
	fC = Fn7376(m, c, l)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		e = o
		f = c
		g = l
		h = az
		i = p
		j = 8
		goto a
	}
	aA = fC
	goto ai
aj:
	m.StepsLeft = b - 1
	fG = Fn8553(m, o)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		e = o
		f = c
		g = l
		h = aB
		i = p
		j = 9
		goto a
	}
	a7 = fG
	goto ak
al:
	fK = *(*int32)(unsafe.Add(a, _consts[87]))
	aC = fK
	goto am
an:
	m.StepsLeft = b - 1
	fM = Fn8532(m, aC, I, p)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		e = aC
		f = I
		g = l
		h = B
		i = p
		j = 10
		goto a
	}
	V = fM
	goto ao
ap:
	fP = *(*int32)(unsafe.Add(a, _consts[87]))
	aD = fP
	goto aq
ar:
	m.StepsLeft = b - 1
	fR = Fn8532(m, aD, l, p)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		e = V
		f = aD
		g = l
		h = B
		i = p
		j = 11
		goto a
	}
	aE = fR
	goto as
at:
	aF = w + 12
	aG = w + 8
	goto au
av:
	m.StepsLeft = b - 1
	Fn8587(m, V, aE, aF, aG)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		e = V
		f = aE
		g = aF
		h = B
		i = aG
		j = 12
		goto a
	}
	goto aw
ax:
	fX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fZ = *(*int32)(unsafe.Add(a, _consts[87]))
	a8 = fZ
	aH = fX
	a9 = fY
	goto ay
az:
	m.StepsLeft = b - 1
	f1 = Fn8532(m, a8, aH, a9)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		e = a8
		f = aH
		g = a9
		h = B
		i = aG
		j = 13
		goto a
	}
	ca = f1
	goto aA
aB:
	m.G0 = w + 16
	m.StepsLeft = b
	return ba
}
func Fn9159(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bT, bU, bV, bW, bX, v, bY, bZ, b0, b1, b2, c, d, aY, K int32
	var l, b3, b4, b5, b6, b7, b8, b9, e, ca, o, cb, L, N, p, cc int32
	var aZ, ak, cd, a0, ce, cf, cg, O, ch, ci, a1, cj, al, ck, w, cl int32
	var cm, a2, a3, P, am, q, cn, Q, an, ao, co, cp, cq, a4, cr, a5 int32
	var a6, cs, a7, R, x, ct, cu, cv, a8, ap, r, cw, cx, S, cy, aq int32
	var cz, cA, cB, cC, cD, T, cE, cF, cG, cH, ar, U, a9, ba, cI, cJ int32
	var cK, cL, cM, cN, cO, bb, cP, cQ, as, bc, at, au, cR, bd, be, cS int32
	var cT, bf, cU, cV, cW, cX, cY, cZ, c0, V, c1, c2, c3, bg, c4, av int32
	var c5, y, c6, c7, W, c8, aw, c9, da, db, dc, dd, X, de, df, dg int32
	var dh, ax, Y, bh, bi, di, dj, dk, dl, dm, dn, do, bj, dp, dq, ay int32
	var bk, az, aA, dr, bl, bm, ds, dt, bn, du, dv, dw, dx, dy, dz, dA int32
	var Z, dB, dC, dD, bo, dE, aa, dF, bp, bq, aB, ab, dG, ac, dH, dI int32
	var dJ, dK, dL, s, dM, dN, dO, dP, dQ, dR, aC, ad, aD, z, aE, br int32
	var dS, dT, dU, dV, dW, dX, dY, aF, dZ, d0, n, aG, ae, aH, A, d1 int32
	var bs, aI, d2, bt, bu, d3, d4, aJ, d5, bv, aK, aL, d6, d7, bw, d8 int32
	var bx, d9, by, bz, bA, bB, ea, eb, ec, ed, ee, ef, t, eg, eh, ei int32
	var bC, ej, bD, bE, bF, af, ag, ek, bG, B, u, el, bH, bI, aM, C int32
	var D, em, ah, aN, aO, en, eo, ep, bJ, eq, bK, er, bL, ai, es, et int32
	var bM, bN, bO, eu, E, F, G, H, ev, ew, ex, aP, aQ, aR, aS, ey int32
	var ez, eA, aT, aU, aV, aW, eB, eC, aj, eD, eE, eF, aX, bP, bQ, bR int32
	var bS, eG, eH, eI, f, g, h, i, j, k, eJ, eK, eL, eM, eN, eO int32
	var I, eP, eQ, eR int32
	J = 0
	bT = m.G1
	if bT == 2 {
		goto g
	}
	c = l0
	d = l1
	aY = J
	K = J
	l = J
h:
	b3 = m.G1
	if b3 == 2 {
		goto i
	}
	e = J
j:
	ca = m.G1
	if ca != 0 {
		goto k
	}
	o = base.B2i32(c == 0)
l:
	cb = m.G1
	if cb == 0 {
		goto m
	}
	N = o
	p = K
n:
	cc = m.G1
	if N != 0 {
		goto o
	}
	aZ = 1
p:
	ak = 0
	cd = m.G1
	if base.B2i32(cd == ak)|base.B2i32(e == ak) != 0 {
		goto q
	}
	a0 = ak
r:
	if a0 != 0 {
		goto s
	}
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	O = N
v:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	al = O
x:
	ck = m.G1
	if ck != 0 {
		goto y
	}
	w = base.B2i32(al == 0)
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	P = w
	am = p
	q = l
B:
	cn = m.G1
	if cn == 0 {
		goto C
	}
	ao = am
D:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	a4 = ao
H:
	cr = m.G1
	if cr == 0 {
		goto I
	}
	R = P
	x = a4
J:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	cv = m.G1
	if cv == 0 {
		bE = d
		bF = R
		af = x
		ag = q
		goto M
	}
	a8 = R
	ap = x
	r = q
N:
	cw = m.G1
	if cw == 0 {
		goto O
	}
	S = a8
P:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
	av = S
R:
	c5 = m.G1
	if c5 != 0 {
		goto S
	}
	y = base.B2i32(av == 0)
T:
	c6 = m.G1
	if c6 == 0 {
		goto U
	}
	W = ap
V:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
	aa = y
X:
	dF = m.G1
	if dF == 0 {
		goto Y
	}
	bq = aa
Z:
	aB = bq
	ab = W
aa:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
	bD = d
ac:
	bE = bD
	bF = aB
	af = ab
	ag = r
M:
	ek = m.G1
	if ek == 0 {
		goto ad
	}
	B = bE
	u = bF
ae:
	el = m.G1
	if el == 0 {
		goto af
	}
	aM = B
	C = af
	D = ag
ag:
	em = m.G1
	if em == 0 {
		goto ah
	}
	aO = aM
ai:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
ak:
	ep = m.G1
	if ep == 0 {
		goto al
	}
	bJ = aO
am:
	eq = m.G1
	if eq == 0 {
		goto an
	}
	ai = bJ
ao:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 8) != 0 {
		goto ap
	}
aq:
	bM = ai
	bN = C
	bO = D
ar:
	eu = m.G1
	if eu == 0 {
		goto as
	}
	E = bM
	F = u
	G = bN
	H = bO
b:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 9) != 0 {
		goto at
	}
au:
	ex = m.G1
	if ex == 0 {
		goto av
	}
	aP = E
	aQ = F
	aR = G
	aS = H
aw:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
ay:
	eA = m.G1
	if eA == 0 {
		goto az
	}
	aT = aP
	aU = aQ
	aV = aR
	aW = aS
aA:
	eB = m.G1
	if eB == 0 {
		goto aB
	}
	aj = c
aC:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 11) != 0 {
		goto aD
	}
aE:
	eF = m.G1
	if eF == 0 {
		goto aF
	}
	aX = aj
	bP = aT
	bQ = aU
	bR = aV
	bS = aW
aG:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 12) != 0 {
		goto aH
	}
aI:
	eI = m.G1
	if eI == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	c = bY
	d = b2
	aY = bZ
	K = b0
	l = b1
	goto h
a:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = k
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = j
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 20
	m.StepsLeft = b
	return 0
i:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	e = b9
	goto j
k:
	o = aY
	goto l
m:
	if o != 0 {
		E = d
		F = o
		G = K
		H = l
		goto b
	}
	if c&3 != 0 {
		E = d
		F = o
		G = K
		H = l
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&2048 != 0 {
		E = d
		F = o
		G = L
		H = l
		goto b
	}
	N = base.B2i32(L&16415 != 16389)
	p = L
	goto n
o:
	aZ = cc
	goto p
q:
	a0 = aZ
	goto r
s:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		f = c
		g = d
		h = N
		i = p
		j = l
		k = 0
		goto a
	}
	goto t
u:
	cg = *(*int32)(unsafe.Add(a, _consts[88]))
	O = cg
	goto v
w:
	m.StepsLeft = b - 1
	ci = Fn7513(m, d, O)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cj = m.G1
	if cj == a1 {
		f = c
		g = d
		h = O
		i = p
		j = l
		k = a1
		goto a
	}
	al = ci
	goto x
y:
	w = al
	goto z
A:
	if w != 0 {
		a8 = w
		ap = p
		r = l
		goto N
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if cm&31 != 12 {
		aP = d
		aQ = w
		aR = p
		aS = l
		goto aw
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a3 = a2 & -2
	P = a3
	am = a3
	q = a2
	goto B
C:
	Q = am
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 19472476 {
		a4 = Q
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if an != 0 {
		Q = an
		goto aK
	}
	ao = an
	goto D
E:
	m.StepsLeft = b - 1
	Fn4999(m, P, 19472476)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		f = c
		g = d
		h = P
		i = ao
		j = q
		k = 2
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a5 = c + 20
	a6 = q & 1
	if a6 != 0 {
		goto aL
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = cs
aM:
	R = a6
	x = a7
	goto J
aL:
	a7 = a5
	goto aM
K:
	m.StepsLeft = b - 1
	Fn9104(m, d, 4328, x)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		f = c
		g = d
		h = R
		i = x
		j = q
		k = 3
		goto a
	}
	goto L
O:
	cx = *(*int32)(unsafe.Add(a, _consts[89]))
	S = cx
	goto P
Q:
	aq = 0
	cz = m.G1
	if cz == 2 {
		goto aN
	}
	ar = d
	U = S
	a9 = aq
	ba = aq
aO:
	cI = m.G1
	if cI == 2 {
		goto aP
	}
	bb = aq
aQ:
	cP = m.G1
	if cP == 0 {
		goto aR
	}
	at = a9
	au = ba
aS:
	cR = m.G1
	bd = 0
	if base.B2i32(cR == bd)|base.B2i32(bb == bd) != 0 {
		goto aT
	}
	bf = U
aU:
	cU = m.G1
	if cU == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c4 = m.G1
	if c4 == 1 {
		f = c
		g = d
		h = S
		i = ap
		j = r
		k = 4
		goto a
	}
	av = bg
	goto R
aN:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 16
	cD = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(T)))
	cF = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ar = cE
	U = cF
	a9 = cH
	ba = cG
	goto aO
aW:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = be
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ar
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = at
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	bg = 0
	goto c
aP:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	bb = cO
	goto aQ
aR:
	cQ = m.G0
	as = cQ - 16
	m.G0 = as
	bc = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bc
	at = bc
	au = as
	goto aS
aT:
	be = 0
	m.StepsLeft = b - 1
	cS = Fn10750(m, at, ar, U, be)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto aW
	}
	bf = cS
	goto aU
aV:
	m.G0 = au + 16
	bg = bf
	goto c
S:
	y = av
	goto T
U:
	if y != 0 {
		W = 3169
		goto V
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[89]))
	aB = y
	ab = c7
	goto aa
W:
	aw = 0
	c9 = m.G1
	if c9 == 2 {
		goto aX
	}
	ax = d
	Y = 3169
	bh = aw
	bi = aw
aY:
	di = m.G1
	if di == 2 {
		goto aZ
	}
	bj = aw
a0:
	dp = m.G1
	if dp == 0 {
		goto a1
	}
	az = bh
	aA = bi
a2:
	dr = m.G1
	bl = 0
	if base.B2i32(dr == bl)|base.B2i32(bj == bl) != 0 {
		goto a3
	}
	bn = Y
a4:
	du = m.G1
	if du == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dE = m.G1
	if dE == 1 {
		f = c
		g = d
		h = y
		i = W
		j = r
		k = 5
		goto a
	}
	aa = bo
	goto X
aX:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(X)))
	df = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ax = de
	Y = df
	bh = dh
	bi = dg
	goto aY
a6:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bm
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = az
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 16
	bo = 0
	goto d
aZ:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bj = do
	goto a0
a1:
	dq = m.G0
	ay = dq - 16
	m.G0 = ay
	bk = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bk
	az = bk
	aA = ay
	goto a2
a3:
	bm = 0
	m.StepsLeft = b - 1
	ds = Fn10750(m, az, ax, Y, bm)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto a6
	}
	bn = ds
	goto a4
a5:
	m.G0 = aA + 16
	bo = bn
	goto d
Y:
	bp = base.B2i32(aa == 0)
	if aa == 0 {
		aT = d
		aU = bp
		aV = W
		aW = r
		goto aA
	}
	bq = bp
	goto Z
ab:
	ac = 0
	dH = m.G1
	if dH == 2 {
		goto a7
	}
	aC = d
	ad = ab
	aD = ac
	z = 4329
	aE = c
	br = ac
a8:
	dS = m.G1
	if dS == 2 {
		goto a9
	}
	aF = ac
ba:
	dZ = m.G1
	if dZ == 0 {
		goto bb
	}
	ae = aC
	aH = aD
	A = br
bc:
	d1 = m.G1
	if ae != 0 {
		goto bd
	}
	bs = 1
be:
	aI = 0
	d2 = m.G1
	if base.B2i32(d2 == aI)|base.B2i32(aF == aI) != 0 {
		goto bf
	}
	bt = aI
bg:
	if bt != 0 {
		goto bh
	}
	aJ = aH
bi:
	d5 = m.G1
	if d5 == 0 {
		goto bj
	}
	aK = ae
	aL = ad
bk:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aF == 1) != 0 {
		goto bl
	}
	bx = z
bm:
	d9 = m.G1
	if d9 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ej = m.G1
	if ej == 1 {
		f = c
		g = d
		h = aB
		i = ab
		j = r
		k = 6
		goto a
	}
	bD = bC
	goto ac
a7:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 24
	dL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	dN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aC = dM
	ad = dN
	aD = dO
	z = dP
	aE = dQ
	br = dR
	goto a8
f:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = bB
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = A
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 24
	bC = 0
	goto e
a9:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aF = dY
	goto ba
bb:
	d0 = m.G0
	n = d0 - 32
	m.G0 = n
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aC
	ae = base.B2i32(z == aG)
	aH = aG
	A = n
	goto bc
bd:
	bs = d1
	goto be
bf:
	bt = bs
	goto bg
bh:
	bu = 0
	m.StepsLeft = b - 1
	d3 = Fn7965(m, z, aE, bu, -1)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		by = ae
		bz = ad
		bA = aH
		bB = bu
		goto f
	}
	aJ = d3
	goto bi
bj:
	bv = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = bv
	aK = A + 8
	aL = bv
	goto bk
bl:
	m.StepsLeft = b - 1
	d7 = Fn10944(m, 4949, aK, aJ, aL)
	a = m.M
	b = m.StepsLeft
	bw = 1
	d8 = m.G1
	if d8 == bw {
		by = aK
		bz = aL
		bA = aJ
		bB = bw
		goto f
	}
	bx = d7
	goto bm
bn:
	m.G0 = A + 32
	bC = bx
	goto e
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	B = bG
	u = base.B2i32(33554431 < uint32(bG))
	goto ae
af:
	if u != 0 {
		bM = B
		bN = af
		bO = ag
		goto ar
	}
	if B&31 != 12 {
		aX = c
		bP = B
		bQ = u
		bR = af
		bS = ag
		goto aG
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bI = bH & -2
	aM = bI
	C = bH
	D = bI
	goto ag
ah:
	ah = aM
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 19472476 {
		bJ = ah
		goto am
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if aN != 0 {
		ah = aN
		goto bo
	}
	aO = aN
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4999(m, D, 19472476)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		f = c
		g = aO
		h = u
		i = C
		j = D
		k = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bK = c + 20
	if C&1 != 0 {
		goto bp
	}
	er = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = er
bq:
	ai = bL
	goto ao
bp:
	bL = bK
	goto bq
ap:
	m.StepsLeft = b - 1
	Fn9358(m, ai)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		f = c
		g = ai
		h = u
		i = C
		j = D
		k = 8
		goto a
	}
	goto aq
as:
	m.StepsLeft = b
	return c
at:
	m.StepsLeft = b - 1
	Fn5100(m, c)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		f = c
		g = E
		h = F
		i = G
		j = H
		k = 9
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn5000(m, c, 16796398)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		f = c
		g = aP
		h = aQ
		i = aR
		j = aS
		k = 10
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	eC = *(*int32)(unsafe.Add(a, _consts[16]))
	aj = eC
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4959(m, aj, 16881961, 0)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		f = aj
		g = aT
		h = aU
		i = aV
		j = aW
		k = 11
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	Fn5000(m, aX, 16796398)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = aX
		g = bP
		h = bQ
		i = bR
		j = bS
		k = 12
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, b0, b1, b2, b3, b4, d, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, s, at, au, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, co, cp, cq int32
	var cr, cs, ct, cu, aa, cv, a9, ba, bb, bc, av, bd, be, Q, aw, cw int32
	var bf, cx, bg, B, C, bh, D, bi, R, ax, x, bj, S, ab, T, U int32
	var V, cy, bk, bl, ay, W, E, cz, cA, cB, cC, ac, ad, z, cD, bm int32
	var cE, cF, X, cG, bn, az, aA, cH, bo, cI, bp, t, v, n, o, w int32
	var u, p, q, r, cJ, cK, cL, ae, c, cM, aB, aC, bq, br, cN, bs int32
	var bt, bu, bv, g, j, h, i, bw, k, l, bx, cO, cP, aD, af, cQ int32
	var by, ag, bz, cR, cS, cT, cU, ah, ai, cV, cW, bA, cX, Y, cY, bB int32
	var cZ, bC, c0, bD, bE, bF, bG, bH, Z, bI, c1, bJ, aj, bK, ak, bL int32
	var bM, bN, aE, aF, c2, al, y, F, A, c3, c4, bO, aG, am, an, ao int32
	var ap, aq, ar, c5, c6, c7, G, c8, c9, da, bP, H, I, J, K, L int32
	var N, O, P, db, dc, bQ, bR, bS, bT, as, bU, bV, bW, bX, bY, bZ int32
	var dd, aH, de, df, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, dg int32
	var dh, di, dj, dk, dl, e, dm, dn, do int32
	f = 0
	b0 = m.G1
	if b0 == 2 {
		goto f
	}
	s = l0
	at = l1
	au = l2
	aT = f
	aU = f
	aV = f
	aW = f
	aX = f
	aY = f
	aZ = f
	a0 = f
	a1 = f
	a2 = f
	a3 = f
	a4 = f
	a5 = f
	a6 = f
	a7 = f
	a8 = f
g:
	co = m.G1
	if co == 2 {
		goto h
	}
	aa = f
i:
	cv = m.G1
	if cv == 0 {
		goto j
	}
	av = aT
	bd = aU
	be = aX
	Q = a1
	aw = a5
k:
	cw = m.G1
	if cw == 0 {
		goto l
	}
	bg = aY
	B = aZ
	C = a0
m:
	bh = av
	D = bd
	bi = aV
	R = aW
	ax = be
	x = bg
	bj = a2
	S = a3
	ab = a4
	T = a6
	U = a7
	V = a8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = m.G1
	if cy == 0 {
		goto o
	}
	ay = bh
	W = bi
	E = bj
p:
	cz = m.G1
	if cz == 0 {
		goto q
	}
	ac = ay
	ad = W
	z = ax
r:
	cD = m.G1
	bm = 0
	if base.B2i32(cD == bm)|base.B2i32(aa == bm) != 0 {
		goto s
	}
	X = ab
t:
	cG = m.G1
	if cG == 0 {
		goto u
	}
	az = ac
	aA = ad
v:
	cH = m.G1
	if cH|az == 0 {
		goto w
	}
	bp = az
x:
	t = bp
	v = D
	n = aA
	o = R
	w = x
	u = S
	p = T
	q = U
	r = V
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = m.G1
	if cJ == 0 {
		goto y
	}
	ae = v
	c = w
z:
	cM = m.G1
	if cM == 0 {
		goto A
	}
	bt = t
	bu = ae
	bv = n
	g = u
	j = p
	h = q
	i = r
B:
	bw = bt
	k = bu
	l = bv
	bx = o
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = m.G1
	if cO == 0 {
		goto D
	}
	aD = bw
	af = bx
E:
	cQ = m.G1
	if cQ == 0 {
		goto F
	}
	ah = aD
	ai = af
G:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(aa == 1) != 0 {
		goto H
	}
	Y = ah
I:
	cY = m.G1
	if cY == 0 {
		goto J
	}
	bG = Y
	bH = ai
K:
	Z = bG
	bI = bH
L:
	c1 = m.G1
	if c1 == 0 {
		goto M
	}
	bM = Z
	bN = k
	aE = l
	aF = bI
N:
	c2 = m.G1
	if c2 == 0 {
		goto O
	}
	al = bM
	y = bN
	F = aE
	A = aF
e:
	c3 = m.G1
	if c3 == 0 {
		goto P
	}
	bO = al
	aG = y
	am = F
	an = A
	ao = g
	ap = j
	aq = h
	ar = i
Q:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(aa == 2) != 0 {
		goto R
	}
	G = aG
S:
	c8 = m.G1
	if c8 == 0 {
		goto T
	}
U:
	da = m.G1
	if da != 0 {
		goto V
	}
	bP = G - 2
W:
	H = bP
	I = am
	J = an
	K = c
	L = ao
	N = ap
	O = aq
	P = ar
b:
	db = m.G1
	if db == 0 {
		goto X
	}
	bQ = z
Y:
	bR = H
	bS = I
	bT = J
	as = bQ
	bU = K
	bV = L
	bW = X
	bX = N
	bY = O
	bZ = P
Z:
	dd = m.G1
	if dd == 0 {
		goto aa
	}
c:
	df = m.G1
	if df == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 76
	b4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = b5
	at = cn
	au = b6
	aT = b7
	aU = b8
	aV = b9
	aW = ca
	aX = cb
	aY = cc
	aZ = cd
	a0 = ce
	a1 = cf
	a2 = cg
	a3 = ch
	a4 = cj
	a5 = ci
	a6 = ck
	a7 = cl
	a8 = cm
	goto g
d:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = aS
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aM
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = aR
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 76
	m.StepsLeft = b
	return 0
h:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aa = cu
	goto i
j:
	a9 = s + 4
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = s + 16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	av = base.B2i32(uint32(bc) <= uint32(ba))
	bd = ba
	be = bc
	Q = bb
	aw = a9
	goto k
l:
	if av != 0 {
		goto c
	}
	bf = s + 20
	cx = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = cx
	B = s + 3
	C = bf
	goto m
o:
	bk = x + D*12
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ay = base.B2i32(bl == -1)
	W = bk
	E = bl
	goto p
q:
	if ay != 0 {
		bR = D
		bS = W
		bT = R
		as = ax
		bU = x
		bV = S
		bW = ab
		bX = T
		bY = U
		bZ = V
		goto Z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(W+4)))
	cB = *(*int32)(unsafe.Add(a, uint32(W+8)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ac = cC
	ad = cB
	z = cA
	goto r
s:
	m.StepsLeft = b - 1
	cE = m.T0[at].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, ad, E, au)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		aI = ac
		aJ = D
		aK = ad
		aL = R
		aM = x
		aN = S
		aO = ab
		aP = T
		aQ = U
		aR = V
		aS = 0
		goto d
	}
	X = cE
	goto t
u:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	az = base.B2i32(bn != ac)
	aA = bn
	goto v
w:
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	cI = base.B2i32(x == bo)
	if x == bo {
		H = D
		I = aA
		J = R
		K = x
		L = S
		N = T
		O = U
		P = V
		goto b
	}
	bp = cI
	goto x
y:
	cK = *(*int32)(unsafe.Add(a, uint32(C)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ae = base.B2i32(4 < uint32(cL))
	c = cK
	goto z
A:
	if ae != 0 {
		bO = t
		aG = ae
		am = n
		an = o
		ao = u
		ap = p
		aq = q
		ar = r
		goto Q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aw)))
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if !(uint32(aC) <= uint32(aB)) {
		bq = 12
		br = s + bq
		cN = *(*int32)(unsafe.Add(a, uint32(br)))
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
		bt = bs
		bu = aB
		bv = c + aB*bq
		g = aC
		j = br
		h = cN
		i = bs
		goto B
	}
	H = -1
	I = n
	J = o
	K = c
	L = aC
	N = p
	O = q
	P = r
	goto b
D:
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = 0
	af = base.B2i32(E != cP)
	goto E
F:
	if af != 0 {
		Z = aD
		bI = af
		goto L
	}
	by = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ag = base.B2i32(z != by)
	if ag != 0 {
		cT = *(*int32)(unsafe.Add(a, uint32(s+8)))
		cU = *(*int32)(unsafe.Add(a, uint32(cT)))
		ah = by
		ai = cU
		goto G
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	cR = base.B2i32(c != bz)
	if c != bz {
		t = cR
		v = k
		n = l
		o = ag
		w = c
		u = g
		p = j
		q = h
		r = i
		goto a
	}
	cS = base.B2i32(k == -2)
	if k == -2 {
		t = cS
		v = k
		n = l
		o = ag
		w = c
		u = g
		p = j
		q = h
		r = i
		goto a
	}
	H = k
	I = l
	J = ag
	K = c
	L = g
	N = j
	O = h
	P = i
	goto b
H:
	m.StepsLeft = b - 1
	cW = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, z, ah)
	a = m.M
	b = m.StepsLeft
	bA = 1
	cX = m.G1
	if cX == bA {
		aI = ah
		aJ = k
		aK = l
		aL = ai
		aM = c
		aN = g
		aO = X
		aP = j
		aQ = h
		aR = i
		aS = bA
		goto d
	}
	Y = cW
	goto I
J:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	cZ = base.B2i32(i != bB)
	if i != bB {
		t = Y
		v = k
		n = l
		o = cZ
		w = c
		u = g
		p = j
		q = h
		r = i
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	c0 = base.B2i32(g != bC)
	if g != bC {
		t = Y
		v = k
		n = l
		o = c0
		w = c
		u = g
		p = j
		q = h
		r = i
		goto a
	}
	bD = base.B2i32(Y == 0)
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	bF = base.B2i32(h != bE)
	if h != bE {
		t = bD
		v = k
		n = l
		o = bF
		w = c
		u = g
		p = j
		q = h
		r = i
		goto a
	}
	bG = bD
	bH = bF
	goto K
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	aj = base.B2i32(c != bJ)
	if c != bJ {
		al = Z
		y = k
		F = l
		A = aj
		goto e
	}
	if Z != 0 {
		al = Z
		y = k
		F = l
		A = aj
		goto e
	}
	bK = l + 12
	ak = k + 1
	bL = base.B2i32(g != ak)
	if g != ak {
		bw = bL
		k = ak
		l = bK
		bx = aj
		goto C
	}
	bM = bL
	bN = ak
	aE = bK
	aF = aj
	goto N
O:
	H = -1
	I = aE
	J = aF
	K = c
	L = g
	N = j
	O = h
	P = i
	goto b
P:
	if A != 0 {
		t = al
		v = y
		n = F
		o = A
		w = c
		u = g
		p = j
		q = h
		r = i
		goto a
	}
	c4 = base.B2i32(y == -2)
	if y == -2 {
		t = c4
		v = y
		n = F
		o = A
		w = c
		u = g
		p = j
		q = h
		r = i
		goto a
	}
	H = y
	I = F
	J = A
	K = c
	L = g
	N = j
	O = h
	P = i
	goto b
R:
	m.StepsLeft = b - 1
	c6 = Fn9299(m, s, E, z)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		aI = bO
		aJ = aG
		aK = am
		aL = an
		aM = c
		aN = ao
		aO = X
		aP = ap
		aQ = aq
		aR = ar
		aS = 2
		goto d
	}
	G = c6
	goto S
T:
	c9 = base.B2i32(G == -2)
	if G == -2 {
		t = c9
		v = G
		n = am
		o = an
		w = c
		u = ao
		p = ap
		q = aq
		r = ar
		goto a
	}
	goto U
V:
	bP = G
	goto W
X:
	if X == 1 {
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Q)))
	bQ = dc
	goto Y
aa:
	aH = bR + 1
	de = base.B2i32(uint32(aH) < uint32(as))
	if uint32(aH) < uint32(as) {
		bh = de
		D = aH
		bi = bS
		R = bT
		ax = as
		x = bU
		bj = E
		S = bV
		ab = bW
		T = bX
		U = bY
		V = bZ
		goto n
	}
	goto c
ab:
	m.StepsLeft = b
	return 0
}
func Fn9387(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bJ, bK, bL, bM, bN, F, bO, bP, bQ, bR, bS, bT, c, aV, G int32
	var O, A, aW, bU, bV, bW, bX, bY, bZ, b0, e, b1, b2, aX, P, Q int32
	var b3, Z, t, aa, b4, aY, b5, ab, u, b6, b7, R, S, b8, aZ, b9 int32
	var a0, ca, cb, ac, v, w, cc, a1, cd, ce, f, cf, cg, ch, ci, cj int32
	var ck, a2, cl, cm, aB, ad, cn, co, cp, cq, cr, cs, ct, aC, cu, a3 int32
	var cv, cw, aD, cx, cy, a4, cz, a5, a6, cA, cB, cC, cD, cE, cF, a7 int32
	var cG, cH, cI, a8, cJ, cK, cL, a9, cM, ba, ae, T, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, H, cV, cW, cX, cY, cZ, c0, c1, bb, c2, c3, c4 int32
	var bc, c5, c6, c7, c8, c9, da, bd, db, dc, dd, de, df, dg, dh, af int32
	var di, dj, dk, dl, dm, ag, dn, do, dp, dq, B, aE, U, be, dr, ds int32
	var dt, du, dv, dw, dx, aF, dy, dz, ah, dA, ai, aj, dB, ak, dC, bf int32
	var dD, dE, aG, dF, bg, bh, dG, aH, dH, dI, bi, dJ, bj, dK, bk, bl int32
	var bm, dL, dM, dN, dO, dP, dQ, al, dR, dS, dT, bn, dU, aI, dV, am int32
	var an, V, aJ, ao, dW, aK, ap, aL, bo, aM, dX, aN, bp, C, x, bq int32
	var br, I, dY, D, y, dZ, d0, d1, d2, d3, bs, d, aq, bt, z, o int32
	var d4, J, d5, d6, ar, d7, d8, d9, bu, ea, eb, bv, aO, ec, bw, as int32
	var ed, at, ee, ef, eg, aP, eh, bx, K, ei, au, ej, ek, el, L, em int32
	var by, en, eo, ep, W, eq, er, av, es, bz, et, eu, ev, bA, n, p int32
	var q, r, s, ew, X, aw, ax, ay, az, ex, bB, ey, ez, eA, eB, eC int32
	var aQ, eD, eE, eF, Y, aR, bC, eG, eH, eI, eJ, eK, eL, eM, aS, eN int32
	var eO, aA, bD, eP, bE, bF, eQ, eR, eS, eT, aT, eU, bG, eV, eW, bH int32
	var bI, eX, eY, eZ, e0, e1, e2, aU, e3, e4, e5, e6, e7, g, h, i int32
	var j, k, l, e8, e9, fa, fb, fc, fd, N, fe, ff, fg int32
	_ = cy
	E = 0
	bJ = m.G1
	if bJ == 2 {
		goto j
	}
	c = l0
	aV = E
	G = E
	O = E
	A = E
	aW = E
k:
	bU = m.G1
	if bU == 2 {
		goto l
	}
	e = E
m:
	b1 = m.G1
	if b1 == 0 {
		goto n
	}
	P = aV
	Q = aW
o:
	b3 = m.G1
	if b3 == 0 {
		goto p
	}
	t = P
	aa = O
q:
	b4 = m.G1
	if b4 == 0 {
		goto r
	}
	ab = G
	u = aa
s:
	b6 = m.G1
	if b6 == 0 {
		goto t
	}
	R = ab
	S = A
u:
	b8 = m.G1
	if b8 == 0 {
		goto v
	}
	ac = t
	v = R
	w = S
w:
	cc = m.G1
	a1 = 0
	if base.B2i32(cc == a1)|base.B2i32(e == a1) != 0 {
		goto x
	}
	f = ac
y:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
A:
	cK = m.G1
	if cK == 0 {
		goto B
	}
	ae = c
	T = u
C:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
E:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	aI = ae
G:
	dV = m.G1
	if dV == 0 {
		n = aI
		p = f
		q = v
		r = T
		s = w
		goto b
	}
	am = aI
	an = f
	V = v
	aJ = T
	ao = w
H:
	dW = m.G1
	if dW == 0 {
		goto I
	}
	aK = am
	ap = an
	aL = V
	bo = aJ
	aM = ao
J:
	dX = m.G1
	if dX == 0 {
		goto K
	}
	bp = bo
L:
	C = aK
	x = ap
	bq = aL
	br = bp
	I = aM
M:
	dY = m.G1
	if dY == 0 {
		goto N
	}
	D = bq
	y = br
O:
	dZ = m.G1
	if dZ == 0 {
		goto P
	}
Q:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 4) != 0 {
		goto R
	}
S:
	d2 = m.G1
	if d2 == 0 {
		n = C
		p = x
		q = D
		r = y
		s = I
		goto b
	}
T:
	d3 = m.G1
	if d3 != 0 {
		goto U
	}
	if y != 0 {
		n = C
		p = x
		q = D
		r = y
		s = I
		goto b
	}
	bs = 0
V:
	d = C
	aq = x
	bt = D
	z = I
	o = bs
W:
	d4 = m.G1
	if d4 != 0 {
		goto X
	}
	J = aq & 1073760256
Y:
	d5 = m.G1
	if d5 == 0 {
		goto Z
	}
	ar = aq
aa:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	bu = ar
ac:
	ea = m.G1
	if ea == 0 {
		goto ad
	}
	bv = bu
ae:
	aO = bv
af:
	ec = m.G1
	if ec == 0 {
		goto ag
	}
	as = aO
ah:
	ed = m.G1
	if ed == 0 {
		goto ai
	}
	at = as
aj:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 6) != 0 {
		goto ak
	}
	aP = J
al:
	eh = m.G1
	if eh == 0 {
		goto am
	}
an:
	bx = at
	K = aP
ao:
	ei = m.G1
	if ei != 0 {
		goto ap
	}
	au = Q + 14
aq:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 7) != 0 {
		goto ar
	}
	L = au
as:
	em = m.G1
	if o != 0 {
		goto at
	}
	by = 1
au:
	if by == 0 {
		goto av
	}
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 8) != 0 {
		goto aw
	}
	W = L
ax:
	eq = m.G1
	if eq == 0 {
		goto ay
	}
	av = d
az:
	es = m.G1
	if av != 0 {
		goto aA
	}
	bz = 1
aB:
	if bz != 0 {
		goto aC
	}
aD:
	ev = m.G1
	if ev != 0 {
		goto aE
	}
	bA = W
aF:
	n = bA
	p = W
	q = K
	r = o
	s = z
b:
	ew = m.G1
	if ew == 0 {
		goto aG
	}
	X = n
	aw = p
	ax = q
	ay = r
	az = s
d:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 10) != 0 {
		goto aH
	}
aI:
	e7 = m.G1
	if e7 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 24
	bN = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	bP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(F)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = bO
	aV = bT
	G = bP
	O = bQ
	A = bR
	aW = bS
	goto k
a:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = l
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = Q
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 24
	m.StepsLeft = b
	return 0
l:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	e = b0
	goto m
n:
	b2 = m.G0
	aX = b2 - 16
	m.G0 = aX
	P = base.B2i32(c == 0)
	Q = aX
	goto o
p:
	if P != 0 {
		X = c
		aw = P
		ax = G
		ay = O
		az = A
		goto d
	}
	if c&3 != 0 {
		X = c
		aw = P
		ax = G
		ay = O
		az = A
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 5 {
		X = c
		aw = Z
		ax = G
		ay = O
		az = A
		goto d
	}
	t = Z
	aa = Z & 536870912
	goto q
r:
	if aa != 0 {
		n = c
		p = t
		q = G
		r = aa
		s = A
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b5 = *(*int32)(unsafe.Add(a, _consts[20]))
	ab = base.B2i32(aY != b5)
	u = aY
	goto s
t:
	if ab != 0 {
		aK = c
		ap = t
		aL = ab
		bo = u
		aM = A
		goto J
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	R = b7 & 67633150
	S = base.B2i32(t&256 == 0)
	goto u
v:
	if S != 0 {
		am = c
		an = t
		V = R
		aJ = u
		ao = S
		goto H
	}
	if R != 0 {
		n = c
		p = t
		q = R
		r = u
		s = S
		goto b
	}
	aZ = c + 16
	if t&8192 != 0 {
		goto aK
	}
	a0 = aZ
aL:
	ca = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cb = *(*int32)(unsafe.Add(a, _consts[90]))
	ac = ca
	v = a0
	w = cb
	goto w
aK:
	b9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = b9
	goto aL
x:
	m.StepsLeft = b - 1
	cd = Fn9388(m, u, v, ac, w)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		g = c
		h = ac
		i = v
		j = u
		k = w
		l = 0
		goto a
	}
	f = cd
	goto y
z:
	cg = m.G1
	if cg == 2 {
		goto aM
	}
	aB = f
	ad = c
aN:
	cn = m.G1
	if cn == 2 {
		goto aO
	}
	aC = 0
aP:
	cu = m.G1
	a3 = 0
	if base.B2i32(cu == a3)|base.B2i32(aC == a3) != 0 {
		goto aQ
	}
	aD = ad
aR:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(aC == 1) != 0 {
		goto aS
	}
e:
	a8 = 1
	cJ = m.G1
	if cJ == a8 {
		g = c
		h = f
		i = v
		j = u
		k = w
		l = a8
		goto a
	}
	goto A
aM:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 8
	ck = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(a2)))
	cm = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	aB = cl
	ad = cm
	goto aN
f:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = a6
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = aB
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = a5
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	goto e
aO:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aC = ct
	goto aP
aQ:
	m.StepsLeft = b - 1
	cv = Fn4484(m, ad)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		a5 = ad
		a6 = 0
		goto f
	}
	aD = cv
	goto aR
aS:
	m.StepsLeft = b - 1
	cy = Fn4516(m, aB, aD)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cz = m.G1
	if cz == a4 {
		a5 = aD
		a6 = a4
		goto f
	}
	goto e
B:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = cL & -3145729
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = a9 | cM&3145728
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	ae = ba
	T = a9
	goto C
D:
	cO = m.G1
	if cO == 2 {
		goto aT
	}
	H = f
aU:
	cV = m.G1
	if cV == 2 {
		goto aV
	}
	bb = 0
aW:
	c2 = m.G1
	if c2 == 0 {
		goto aX
	}
aY:
	c4 = m.G1
	bc = 0
	if base.B2i32(c4 == bc)|base.B2i32(bb == bc) != 0 {
		goto aZ
	}
c:
	dg = m.G1
	if dg == 1 {
		g = ae
		h = f
		i = v
		j = T
		k = w
		l = 2
		goto a
	}
	goto E
aT:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	H = cU
	goto aU
a0:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + bd
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = H
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + bd
	goto c
aV:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bb = c1
	goto aW
aX:
	if H == 0 {
		goto c
	}
	if H&3 != 0 {
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if c3&8 != 0 {
		goto c
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn10463(m, H)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto a0
	}
	goto c
F:
	af = 0
	di = m.G1
	if di == 2 {
		goto a1
	}
	B = f
	aE = af
	U = af
	be = af
a2:
	dr = m.G1
	if dr == 2 {
		goto a3
	}
	aF = af
a4:
	dy = m.G1
	if dy == 0 {
		goto a5
	}
	ai = aE
	aj = be
a6:
	dB = m.G1
	if dB == 0 {
		goto a7
	}
	ak = ai
a8:
	dC = m.G1
	bf = 0
	if base.B2i32(dC == bf)|base.B2i32(aF == bf) != 0 {
		goto a9
	}
	aG = U
ba:
	dF = m.G1
	if dF == 0 {
		goto bb
	}
bc:
	bg = ak
	bh = aG
bd:
	dG = m.G1
	if dG != 0 {
		goto be
	}
	aH = aj + 14
bf:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aF == 1) != 0 {
		goto bg
	}
	bj = B
bh:
	dK = m.G1
	if dK == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dU = m.G1
	if dU == 1 {
		g = ae
		h = f
		i = v
		j = T
		k = w
		l = 3
		goto a
	}
	aI = bn
	goto G
a1:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 16
	dm = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(ag)))
	do = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	B = dn
	aE = dq
	U = do
	be = dp
	goto a2
h:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bm
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(al))) = B
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aj
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	bn = 0
	goto g
a3:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	aF = dx
	goto a4
a5:
	dz = m.G0
	ah = dz - 16
	m.G0 = ah
	*(*uint8)(unsafe.Add(a, uint32(ah)+15)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(ah)+14)) = uint8(aE)
	dA = *(*int32)(unsafe.Add(a, uint32(B)))
	ai = base.B2i32(0 <= dA)
	aj = ah
	goto a6
a7:
	if ai != 0 {
		bg = ai
		bh = U
		goto bd
	}
	ak = B + 20
	goto a8
a9:
	m.StepsLeft = b - 1
	dD = Fn9392(m, B)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		bk = ak
		bl = U
		bm = 0
		goto h
	}
	aG = dD
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aG
	goto bc
be:
	aH = bg
	goto bf
bg:
	m.StepsLeft = b - 1
	dI = Fn9366(m, 20117808, B, aH)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dJ = m.G1
	if dJ == bi {
		bk = aH
		bl = bh
		bm = bi
		goto h
	}
	bj = dI
	goto bh
bi:
	m.G0 = aj + 16
	bn = bj
	goto g
I:
	if V != 0 {
		C = am
		x = an
		bq = V
		br = aJ
		I = ao
		goto M
	}
	d = am
	aq = an
	bt = V
	z = ao
	o = 1
	goto W
K:
	aN = ap & 256
	if aN != 0 {
		n = aK
		p = ap
		q = aL
		r = aN
		s = aM
		goto b
	}
	bp = aN
	goto L
N:
	D = x & 8192
	y = x & 2048
	goto O
P:
	if D != 0 {
		goto T
	}
	if y != 0 {
		n = C
		p = x
		q = D
		r = y
		s = I
		goto b
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn10463(m, C)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		g = C
		h = x
		i = D
		j = y
		k = I
		l = 4
		goto a
	}
	goto S
U:
	bs = y
	goto V
X:
	J = bt
	goto Y
Z:
	if J != 0 {
		aO = aq
		goto af
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ar = d6
	goto aa
ab:
	m.StepsLeft = b - 1
	d8 = Fn9391(m, d, ar)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		g = d
		h = ar
		i = J
		j = o
		k = z
		l = 5
		goto a
	}
	bu = d8
	goto ac
ad:
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = eb
	goto ae
ag:
	bw = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+14)) = uint16(bw)
	as = base.B2i32(bw <= aO)
	goto ah
ai:
	if as != 0 {
		bx = as
		K = J
		goto ao
	}
	at = d + 20
	goto aj
ak:
	m.StepsLeft = b - 1
	ef = Fn9392(m, d)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		g = d
		h = at
		i = J
		j = o
		k = z
		l = 6
		goto a
	}
	aP = ef
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(at))) = aP
	goto an
ap:
	au = bx
	goto aq
ar:
	m.StepsLeft = b - 1
	ek = Fn9366(m, 20117808, d, au)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		g = d
		h = au
		i = K
		j = o
		k = z
		l = 7
		goto a
	}
	L = ek
	goto as
at:
	by = em
	goto au
av:
	n = L
	p = L
	q = K
	r = o
	s = z
	goto b
aw:
	m.StepsLeft = b - 1
	eo = Fn9393(m, d, L)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		g = d
		h = L
		i = K
		j = o
		k = z
		l = 8
		goto a
	}
	W = eo
	goto ax
ay:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	av = er & 8
	goto az
aA:
	bz = es
	goto aB
aC:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 9) != 0 {
		goto bj
	}
bk:
	goto aD
bj:
	m.StepsLeft = b - 1
	Fn10463(m, W)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		g = av
		h = W
		i = K
		j = o
		k = z
		l = 9
		goto a
	}
	goto bk
aE:
	bA = av
	goto aF
aG:
	m.G0 = Q + 16
	m.StepsLeft = b
	return n
aH:
	bB = 0
	ey = m.G1
	if ey == 2 {
		goto bl
	}
	Y = X
	aR = 5
	bC = bB
bm:
	eG = m.G1
	if eG == 2 {
		goto bn
	}
	aS = bB
bo:
	eN = m.G1
	eO = m.G1
	if eO != 0 {
		goto bp
	}
	aA = base.B2i32(Y != 10)
bq:
	if aA != 0 {
		goto br
	}
	bD = 1
bs:
	if bD != 0 {
		goto bt
	}
bu:
	eS = m.G1
	if eS == 0 {
		goto bv
	}
	aT = aA
bw:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aS == 1) != 0 {
		goto bx
	}
by:
	eW = m.G1
	if eW == 0 {
		goto bz
	}
bA:
	e6 = m.G1
	if e6 == 1 {
		g = X
		h = aw
		i = ax
		j = ay
		k = az
		l = 10
		goto a
	}
	goto aI
bl:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	Y = eD
	aR = eE
	bC = eF
	goto bm
i:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bI
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = Y
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = bH
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 12
	goto bA
bn:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	aS = eM
	goto bo
bp:
	aA = bC
	goto bq
br:
	bD = eN
	goto bs
bt:
	eP = m.G1
	bE = 0
	if base.B2i32(eP == bE)|base.B2i32(aS == bE) != 0 {
		goto bB
	}
bC:
	eR = m.G1
	if eR == 0 {
		goto bD
	}
	goto bu
bB:
	bF = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, bF)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		bH = aA
		bI = bF
		goto i
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	m.StepsLeft = b - 1
	eT = Fn5003(m, Y)
	a = m.M
	b = m.StepsLeft
	aT = eT
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn5002(m, Y, aT, aR)
	a = m.M
	b = m.StepsLeft
	bG = 1
	eV = m.G1
	if eV == bG {
		bH = aT
		bI = bG
		goto i
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9536(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bd, be, bf, bg, bh, l, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var n, h, aI, af, ag, ah, H, aJ, ai, br, bs, bt, bu, bv, bw, bx int32
	var t, by, aK, aL, aj, o, bz, aM, ak, bA, bB, bC, bD, bE, L, bF int32
	var bG, bH, bI, I, N, al, O, bJ, bK, bL, bM, bN, bO, bP, P, bQ int32
	var aN, bR, bS, Q, bT, bU, aO, bV, am, bW, bX, bY, aP, bZ, an, ao int32
	var ap, b0, b1, b2, b3, b4, b5, R, b6, b7, b8, aQ, b9, e, ca, aR int32
	var aS, aT, cb, cc, aq, cd, ce, cf, ar, cg, f, g, c, d, ch, ci int32
	var aU, cj, as, ck, cl, J, aV, cm, cn, co, S, cp, cq, at, au, T int32
	var U, av, aw, aW, aX, V, W, ax, cr, cs, aY, aZ, ay, i, j, X int32
	var ct, Y, cu, cv, cw, u, cx, Z, cy, cz, cA, p, cB, aa, cC, cD int32
	var az, aA, a0, cE, cF, a1, a2, ab, cG, cH, cI, ac, cJ, cK, cL, cM int32
	var k, cN, F, cO, aB, aC, aD, a3, cP, cQ, a4, aE, a5, aF, a6, cR int32
	var a7, aG, ad, aH, cS, K, ae, cT, a8, a9, q, v, cU, ba, bb, bc int32
	var G, cV, w, x, y, z, A, B, C, D, E, cW, cX, cY, cZ, c0 int32
	var c1, r, c2, c3, c4 int32
	_ = cO
	s = 0
	bd = m.G1
	if bd == 2 {
		goto j
	}
	n = l0
	h = l1
	aI = s
	af = s
	ag = s
	ah = s
	H = s
	aJ = s
	ai = s
k:
	br = m.G1
	if br == 2 {
		goto l
	}
	t = s
m:
	by = m.G1
	if by == 0 {
		goto n
	}
	aj = aI
	o = aJ
o:
	bz = m.G1
	aM = 0
	if base.B2i32(bz == aM)|base.B2i32(t == aM) != 0 {
		goto p
	}
	e = ag
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	f = aj
	g = af
	c = ah
	d = ai
s:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(t == 1) != 0 {
		goto t
	}
	as = n
u:
	ck = m.G1
	cl = m.G1
	if cl != 0 {
		goto v
	}
	J = base.B2i32(as == 0)
w:
	if J != 0 {
		goto x
	}
	aV = 1
y:
	if aV == 0 {
		ax = J
		goto e
	}
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(t == 2) != 0 {
		goto z
	}
	S = J
A:
	cp = m.G1
	if cp == 0 {
		goto B
	}
	ax = S
e:
	cr = m.G1
	if cr == 0 {
		goto C
	}
	aY = ax
D:
	aZ = aY
	ay = h
	i = f
	j = g
	X = H
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = m.G1
	if ct != 0 {
		goto F
	}
	Y = o + 12
G:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(t == 3) != 0 {
		goto H
	}
	u = Y
I:
	cx = m.G1
	if cx != 0 {
		goto J
	}
	Z = o + 8
K:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(t == 4) != 0 {
		goto L
	}
	p = Z
M:
	cB = m.G1
	if cB != 0 {
		goto N
	}
	aa = base.B2i32(u < 0)
O:
	cC = m.G1
	if cC == 0 {
		goto P
	}
	ab = aa
Q:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(t == 5) != 0 {
		goto R
	}
	ac = u
S:
	cJ = m.G1
	if cJ == 0 {
		goto T
	}
U:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(t == 6) != 0 {
		goto V
	}
	k = ac
W:
	cN = m.G1
	if cN == 0 {
		goto X
	}
	aG = k
	ad = p
	aH = ab
f:
	cS = m.G1
	if cS == 0 {
		goto Y
	}
	a8 = i
	a9 = j
Z:
	q = a8
	v = a9
a:
	cU = m.G1
	if cU != 0 {
		goto aa
	}
	if q == c {
		goto ab
	}
	ba = -1
ac:
	if v != d {
		goto ad
	}
	bb = ba
ae:
	bc = bb
af:
	G = bc
c:
	cV = m.G1
	if cV == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 36
	bh = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = bi
	h = bq
	aI = bj
	af = bk
	ag = bl
	ah = bm
	H = bn
	aJ = bo
	ai = bp
	goto k
b:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = E
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = D
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 36
	m.StepsLeft = b
	return 0
l:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	t = bx
	goto m
n:
	aK = m.G0
	aL = aK - 16
	m.G0 = aL
	aj = aK
	o = aL
	goto o
p:
	ak = 0
	bA = m.G1
	if bA == 2 {
		goto ah
	}
	I = n
	N = h
	al = ak
	O = ak
ai:
	bJ = m.G1
	if bJ == 2 {
		goto aj
	}
	P = ak
ak:
	bQ = m.G1
	aN = 0
	if base.B2i32(bQ == aN)|base.B2i32(P == aN) != 0 {
		goto al
	}
	Q = al
am:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(P == 1) != 0 {
		goto an
	}
	am = O
ao:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(P == 2) != 0 {
		goto ap
	}
	aP = I
aq:
	bZ = m.G1
	if bZ == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b9 = m.G1
	if b9 == 1 {
		w = n
		x = h
		y = aj
		z = af
		A = ag
		B = ah
		C = H
		D = ai
		E = 0
		goto b
	}
	e = aQ
	goto q
ah:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	bG = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(L)+4))
	I = bF
	N = bI
	al = bG
	O = bH
	goto ai
d:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ap
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(R))) = I
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ao
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	aQ = 0
	goto g
aj:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	P = bP
	goto ak
al:
	m.StepsLeft = b - 1
	bR = Fn4484(m, I)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		an = al
		ao = O
		ap = 0
		goto d
	}
	Q = bR
	goto am
an:
	m.StepsLeft = b - 1
	bU = Fn4484(m, N)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bV = m.G1
	if bV == aO {
		an = Q
		ao = O
		ap = aO
		goto d
	}
	am = bU
	goto ao
ap:
	m.StepsLeft = b - 1
	bX = Fn4520(m, I, N, Q, am)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		an = Q
		ao = am
		ap = 2
		goto d
	}
	aP = bX
	goto aq
ar:
	aQ = aP
	goto g
r:
	if e == 0 {
		G = 2
		goto c
	}
	aR = 16
	aS = n + aR
	aT = h + aR
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if cb&32 != 0 {
		goto as
	}
	aq = aS
at:
	cd = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ce&32 != 0 {
		goto au
	}
	ar = aT
av:
	cg = *(*int32)(unsafe.Add(a, uint32(h+12)))
	f = ar
	g = aq
	c = cg + ar
	d = cd + aq
	goto s
as:
	cc = *(*int32)(unsafe.Add(a, uint32(aS)))
	aq = cc
	goto at
au:
	cf = *(*int32)(unsafe.Add(a, uint32(aT)))
	ar = cf
	goto av
t:
	m.StepsLeft = b - 1
	ci = Fn9478(m, n)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cj = m.G1
	if cj == aU {
		w = n
		x = h
		y = f
		z = g
		A = e
		B = c
		C = H
		D = d
		E = aU
		goto b
	}
	as = ci
	goto u
v:
	J = as
	goto w
x:
	aV = ck
	goto y
z:
	m.StepsLeft = b - 1
	cn = Fn9478(m, h)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		w = J
		x = h
		y = f
		z = g
		A = e
		B = c
		C = H
		D = d
		E = 2
		goto b
	}
	S = cn
	goto A
B:
	cq = base.B2i32(S == 0)
	if S == 0 {
		ax = cq
		goto e
	}
	if uint32(d) <= uint32(g) {
		q = f
		v = g
		goto a
	}
	if uint32(c) <= uint32(f) {
		q = f
		v = g
		goto a
	}
	at = f
	au = g
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if T == U {
		goto h
	}
	if uint32((T-91)&255) < 230 {
		goto ax
	}
	av = T | 32
ay:
	if uint32((U-91)&255) < 230 {
		goto az
	}
	aw = U | 32
aA:
	if av == aw {
		goto h
	}
	if uint32(av) < uint32(aw) {
		goto aB
	}
	aW = 3
aC:
	G = aW
	goto c
aD:
	q = V
	v = W
	goto a
h:
	aX = 1
	V = at + aX
	W = au + aX
	if uint32(d) <= uint32(W) {
		q = V
		v = W
		goto a
	}
	if uint32(V) < uint32(c) {
		at = V
		au = W
		goto aw
	}
	goto aD
ax:
	av = T
	goto ay
az:
	aw = U
	goto aA
aB:
	aW = -1
	goto aC
C:
	if uint32(d) <= uint32(g) {
		q = f
		v = g
		goto a
	}
	cs = base.B2i32(uint32(c) <= uint32(f))
	if uint32(c) <= uint32(f) {
		q = f
		v = g
		goto a
	}
	aY = cs
	goto D
F:
	Y = aZ
	goto G
H:
	m.StepsLeft = b - 1
	cv = Fn4529(m, j, d, Y, e)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		w = Y
		x = ay
		y = i
		z = j
		A = e
		B = c
		C = X
		D = d
		E = 3
		goto b
	}
	u = cv
	goto I
J:
	Z = ay
	goto K
L:
	m.StepsLeft = b - 1
	cz = Fn4529(m, i, c, Z, e)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		w = u
		x = Z
		y = i
		z = j
		A = e
		B = c
		C = X
		D = d
		E = 4
		goto b
	}
	p = cz
	goto M
N:
	aa = X
	goto O
P:
	if aa != 0 {
		a2 = aa
		goto i
	}
	cD = base.B2i32(p < 0)
	if p < 0 {
		a2 = cD
		goto i
	}
	if uint32(u-91) < 4294967270 {
		goto aE
	}
	az = u | 32
aF:
	if uint32(p-91) < 4294967270 {
		goto aG
	}
	aA = p | 32
aH:
	a0 = base.B2i32(az != aA)
	if a0 == 0 {
		goto aI
	}
	if uint32(az) < uint32(aA) {
		goto aJ
	}
	a1 = 3
aK:
	G = a1
	goto c
i:
	ab = a2
	goto Q
aE:
	az = u
	goto aF
aG:
	aA = p
	goto aH
aI:
	cE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aG = cE
	ad = cF
	aH = a0
	goto f
aJ:
	a1 = -1
	goto aK
R:
	m.StepsLeft = b - 1
	cH = Fn4527(m, j, d, e)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		w = u
		x = p
		y = i
		z = j
		A = e
		B = c
		C = ab
		D = d
		E = 5
		goto b
	}
	ac = cH
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac
	goto U
V:
	m.StepsLeft = b - 1
	cL = Fn4527(m, i, c, e)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		w = ac
		x = p
		y = i
		z = j
		A = e
		B = c
		C = ab
		D = d
		E = 6
		goto b
	}
	k = cL
	goto W
X:
	F = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cO = base.B2i32(F < k)
	if F < k {
		goto aL
	}
	aB = k
aM:
	if aB != 0 {
		goto aN
	}
aO:
	aF = 0
aP:
	if aF != 0 {
		goto aQ
	}
	cR = base.B2i32(k == F)
	if k == F {
		aG = k
		ad = k
		aH = cR
		goto f
	}
	if F < k {
		goto aR
	}
	a7 = 3
aS:
	G = a7
	goto c
aL:
	aB = F
	goto aM
aN:
	aC = j
	aD = i
	a3 = aB
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	a4 = cP - cQ
	if a4 != 0 {
		aF = a4
		goto aP
	}
	aE = 1
	a5 = a3 - aE
	if a5 != 0 {
		aC = aC + aE
		aD = aD + aE
		a3 = a5
		goto aT
	}
	goto aO
aQ:
	if 0 <= aF {
		goto aU
	}
	a6 = -1
aV:
	G = a6
	goto c
aU:
	a6 = 3
	goto aV
aR:
	a7 = -1
	goto aS
Y:
	K = aG + i
	ae = ad + j
	if uint32(d) <= uint32(ae) {
		q = K
		v = ae
		goto a
	}
	cT = base.B2i32(uint32(K) < uint32(c))
	if uint32(K) < uint32(c) {
		aZ = cT
		ay = ad
		i = K
		j = ae
		X = aH
		goto E
	}
	a8 = K
	a9 = ae
	goto Z
aa:
	bc = q
	goto af
ab:
	ba = 1
	goto ac
ad:
	bb = 3
	goto ae
ag:
	m.G0 = o + 16
	m.StepsLeft = b
	return G
}
func Fn9736(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bx, by, bz, bA, bB, e, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var f, r, ay, K, L, N, az, O, u, bL, bM, bN, bO, bP, bQ, bR int32
	var c, bS, aA, aB, ae, g, bT, aC, bU, bV, af, bW, P, bX, aD, aE int32
	var bY, aF, aG, w, C, aH, x, aI, bZ, b0, b1, aJ, b2, aK, D, y int32
	var b3, aL, b4, b5, aM, b6, ag, b7, Q, b8, b9, ca, aN, aO, cb, R int32
	var aP, aQ, aR, aS, cc, aT, aU, aV, ah, ai, cd, aW, d, S, aj, ce int32
	var aX, E, T, cf, aY, ak, cg, aZ, a0, U, ch, a1, ci, cj, al, ck int32
	var cl, a2, v, V, cm, a3, cn, a4, co, a5, a6, F, W, X, Y, cp int32
	var a7, cq, cr, cs, a8, Z, ct, a9, am, ba, cu, cv, G, cw, cx, bb int32
	var an, s, z, A, cy, bc, bd, t, ao, cz, ap, cA, aq, be, bf, aa int32
	var ar, cB, cC, cD, H, cE, bg, bh, as, at, bi, cF, ab, au, cG, bj int32
	var cH, cI, cJ, cK, cL, bk, cM, cN, ac, bl, cO, cP, cQ, cR, cS, cT int32
	var cU, bm, cV, cW, ad, cX, bn, av, cY, cZ, B, c0, bo, c1, bp, c2 int32
	var c3, c4, c5, c6, c7, bq, c8, c9, da, br, db, bs, bt, I, dc, dd int32
	var J, bu, de, df, dg, bv, dh, aw, di, dj, dk, dl, dm, ax, dn, do int32
	var dp, bw, h, i, j, k, l, n, o, dq, dr, ds, dt, du, dv, p int32
	var dw, dx, dy int32
	_ = dj
	q = 0
	bx = m.G1
	if bx == 2 {
		goto h
	}
	f = l0
	r = l1
	ay = q
	K = q
	L = q
	N = q
	az = q
	O = q
	u = q
i:
	bL = m.G1
	if bL == 2 {
		goto j
	}
	c = q
k:
	bS = m.G1
	if bS == 0 {
		goto l
	}
	ae = ay
	g = az
m:
	bT = m.G1
	aC = 0
	if base.B2i32(bT == aC)|base.B2i32(c == aC) != 0 {
		goto n
	}
	af = ae
o:
	bW = m.G1
	if bW != 0 {
		goto p
	}
	P = base.B2i32(af == 0)
q:
	bX = m.G1
	if bX == 0 {
		goto r
	}
	aF = P
	aG = K
	w = L
	C = O
s:
	aH = aF
	x = aG
	aI = N
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	D = aH
	y = aI
v:
	b3 = m.G1
	if y != 0 {
		goto w
	}
	aL = 1
x:
	if aL != 0 {
		goto y
	}
	Q = D
z:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(c == 2) != 0 {
		goto A
	}
	aN = Q
B:
	aO = aN
C:
	cb = m.G1
	if cb == 0 {
		goto D
	}
	aR = aO
	aS = x
E:
	cc = m.G1
	if cc == 0 {
		goto c
	}
	aT = aR
	aU = aS
	aV = w
	ah = y
	ai = C
F:
	cd = m.G1
	if cd == 0 {
		goto G
	}
	d = aT
	S = aU
	aj = aV
H:
	ce = m.G1
	if ce == 0 {
		goto I
	}
	U = aj
J:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(c == 3) != 0 {
		goto K
	}
	al = d
L:
	ck = m.G1
	if ck == 0 {
		goto M
	}
	a2 = U
N:
	v = al
	V = a2
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	F = S
	W = V
	X = ah
	Y = ai
Q:
	cp = m.G1
	if W != 0 {
		goto R
	}
	a7 = 1
S:
	if a7 != 0 {
		goto T
	}
	Z = X
U:
	ct = m.G1
	if ct == 0 {
		goto V
	}
	an = v
	s = W
	z = Z
	A = Y
W:
	cy = m.G1
	if an != 0 {
		goto X
	}
	bc = 1
Y:
	if bc != 0 {
		goto Z
	}
aa:
	do = m.G1
	if do == 0 {
		goto ab
	}
c:
	dp = m.G1
	if dp == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 36
	bB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bC
	r = bK
	ay = bD
	K = bE
	L = bF
	N = bI
	az = bG
	O = bH
	u = bJ
	goto i
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = o
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = n
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 36
	m.StepsLeft = b
	return 0
j:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	c = bR
	goto k
l:
	aA = m.G0
	aB = aA - 16
	m.G0 = aB
	ae = aA
	g = aB
	goto m
n:
	m.StepsLeft = b - 1
	bU = Fn9478(m, f)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		h = ae
		i = K
		j = L
		k = N
		l = O
		n = u
		o = 0
		goto a
	}
	af = bU
	goto o
p:
	P = af
	goto q
r:
	if P != 0 {
		aT = P
		aU = K
		aV = L
		ah = N
		ai = O
		goto F
	}
	aD = f + 12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	bY = base.B2i32(aE <= 0)
	if aE <= 0 {
		goto c
	}
	aF = bY
	aG = 0
	w = f + 16
	C = aD
	goto s
u:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if b0&32 != 0 {
		goto ad
	}
	aJ = w
ae:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+x))))
	aK = 1
	D = b2<<(uint(aK)%32) | aK
	y = base.B2i32(r == 0)
	goto v
ad:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	aJ = b1
	goto ae
w:
	aL = b3
	goto x
y:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(c == 1) != 0 {
		goto af
	}
	ag = D
ag:
	b7 = m.G1
	if b7 == 0 {
		aO = ag
		goto C
	}
	Q = ag
	goto z
af:
	m.StepsLeft = b - 1
	b5 = Fn3907(m, r, D)
	a = m.M
	b = m.StepsLeft
	aM = 1
	b6 = m.G1
	if b6 == aM {
		h = D
		i = x
		j = w
		k = y
		l = C
		n = u
		o = aM
		goto a
	}
	ag = b5
	goto ag
A:
	m.StepsLeft = b - 1
	b9 = Fn10936(m, Q)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		h = Q
		i = x
		j = w
		k = y
		l = C
		n = u
		o = 2
		goto a
	}
	aN = b9
	goto B
D:
	R = x + 1
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	aQ = base.B2i32(R < aP)
	if R < aP {
		aH = aQ
		x = R
		aI = y
		goto t
	}
	aR = aQ
	aS = R
	goto E
G:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	d = f
	S = base.B2i32(aW&18432 == 2048)
	aj = aW
	goto H
I:
	if S != 0 {
		v = d
		V = aj
		goto O
	}
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	E = d + 4
b:
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if T == 0 {
		goto ah
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if cf&8220 != 0 {
		goto ai
	}
	aZ = T
aj:
	a0 = aZ
ak:
	U = a0
	goto J
d:
	switch d {
	case 0:
		E = 20116356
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
	aX = 20117852
ao:
	E = aX
	goto b
am:
	E = 20116352
	goto b
al:
	E = 20116348
	goto b
an:
	aX = 20116284
	goto ao
ah:
	a0 = 0
	goto ak
ai:
	aY = T
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aY+20)))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if cg&8220 != 0 {
		aY = ak
		goto ap
	}
	aZ = ak
	goto aj
K:
	a1 = 1
	m.StepsLeft = b - 1
	ci = Fn9395(m, U, d, a1)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == a1 {
		h = d
		i = S
		j = U
		k = ah
		l = ai
		n = u
		o = 3
		goto a
	}
	al = ci
	goto L
M:
	cl = *(*int32)(unsafe.Add(a, uint32(al)))
	a2 = cl
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	a3 = v + 16
	if V&8192 != 0 {
		goto aq
	}
	a4 = a3
ar:
	co = *(*int32)(unsafe.Add(a, uint32(v+12)))
	a5 = 127
	a6 = int32(uint32(V)>>22) & a5
	F = a4
	W = base.B2i32(a6 != a5)
	X = a6
	Y = co
	goto Q
aq:
	cn = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cn
	goto ar
R:
	a7 = cp
	goto S
T:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(c == 4) != 0 {
		goto as
	}
	a8 = X
at:
	Z = a8
	goto U
as:
	m.StepsLeft = b - 1
	cr = Fn4484(m, v)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		h = v
		i = F
		j = W
		k = X
		l = Y
		n = u
		o = 4
		goto a
	}
	a8 = cr
	goto at
V:
	a9 = F + Y
	am = 0
	if Z < am {
		G = am
		goto e
	}
	ba = Z & 16777215
	cu = *(*int32)(unsafe.Add(a, _consts[91]))
	if cu <= ba {
		G = 0
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[92])))
	G = cv
e:
	cw = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if cw == 1 {
		goto au
	}
	bb = am
av:
	an = base.B2i32(uint32(a9) <= uint32(F))
	s = a9
	z = G
	A = bb
	goto W
au:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(G+71))))
	bb = base.B2i32(cx&1 == 0)
	goto av
X:
	bc = cy
	goto Y
Z:
	bd = an
	t = F
	ao = u
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = m.G1
	if cz == 0 {
		goto ax
	}
	ap = bd
ay:
	cA = m.G1
	if cA == 0 {
		goto az
	}
	aa = ap
	ar = ao
aA:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(c == 5) != 0 {
		goto aB
	}
	H = aa
aC:
	cE = m.G1
	if cE == 0 {
		goto aD
	}
	bh = ar
aE:
	as = H
	at = bh
aF:
	bi = 1
	cF = m.G1
	if cF == 0 {
		bt = at
		I = as<<(uint(bi)%32) | bi
		goto aG
	}
	ab = as
	au = at
aH:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(c == 6) != 0 {
		goto aI
	}
	bs = ab
aJ:
	bt = au
	I = bs
aG:
	dc = m.G1
	dd = m.G1
	if dd != 0 {
		goto aK
	}
	J = base.B2i32(r == 0)
aL:
	if J != 0 {
		goto aM
	}
	bu = 1
aN:
	if bu != 0 {
		goto aO
	}
	aw = I
aP:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(c == 8) != 0 {
		goto aQ
	}
f:
	dl = m.G1
	if dl == 0 {
		goto aR
	}
aS:
	goto aa
ax:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	ap = base.B2i32(A == 0)
	goto ay
az:
	if ap == 0 {
		goto aT
	}
	bf = ao
aU:
	aa = g + 8
	ar = bf
	goto aA
aT:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	be = base.B2i32(0 <= aq)
	if 0 <= aq {
		as = aq
		at = be
		goto aF
	}
	bf = be
	goto aU
aB:
	m.StepsLeft = b - 1
	cC = Fn4530(m, t, s, aa, z)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		h = aa
		i = t
		j = s
		k = z
		l = A
		n = ar
		o = 5
		goto a
	}
	H = cC
	goto aC
aD:
	bg = base.B2i32(1073741823 < uint32(H))
	if 1073741823 < uint32(H) {
		ab = H
		au = bg
		goto aH
	}
	bh = bg
	goto aE
aI:
	bj = 0
	cH = m.G1
	if cH == 2 {
		goto aV
	}
	ac = ab
	bl = bj
aW:
	cO = m.G1
	if cO == 2 {
		goto aX
	}
	bm = bj
aY:
	cV = m.G1
	if cV == 0 {
		goto aZ
	}
	ad = bl
a0:
	cX = m.G1
	bn = 0
	if base.B2i32(cX == bn)|base.B2i32(bm == bn) != 0 {
		goto a1
	}
	B = ad
a2:
	c0 = m.G1
	if c0 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	db = m.G1
	if db == 1 {
		h = ab
		i = t
		j = s
		k = z
		l = A
		n = au
		o = 6
		goto a
	}
	bs = br
	goto aJ
aV:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(bk)))
	cN = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	ac = cM
	bl = cN
	goto aW
a4:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ac
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = ad
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 8
	br = 0
	goto g
aX:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	bm = cU
	goto aY
aZ:
	cW = *(*int32)(unsafe.Add(a, _consts[10]))
	ad = cW
	goto a0
a1:
	av = 1
	m.StepsLeft = b - 1
	cY = Fn4097(m, ad, av, av)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == av {
		goto a4
	}
	B = cY
	goto a2
a3:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if bo&16384 != 0 {
		goto a5
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = ac
	bp = 1
a6:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = bp
	br = B
	goto g
a5:
	*(*int32)(unsafe.Add(a, uint32(B))) = bo&-16744449 | 32768
	bp = ac
	goto a6
aK:
	J = bt
	goto aL
aM:
	bu = dc
	goto aN
aO:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(c == 7) != 0 {
		goto a7
	}
	bv = I
a8:
	dh = m.G1
	if dh == 0 {
		goto f
	}
	aw = bv
	goto aP
a7:
	m.StepsLeft = b - 1
	df = Fn3907(m, r, I)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		h = I
		i = t
		j = s
		k = z
		l = A
		n = J
		o = 7
		goto a
	}
	bv = df
	goto a8
aQ:
	m.StepsLeft = b - 1
	dj = Fn10936(m, aw)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		h = aw
		i = t
		j = s
		k = z
		l = A
		n = J
		o = 8
		goto a
	}
	goto f
aR:
	dm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = t + dm
	dn = base.B2i32(uint32(ax) < uint32(s))
	if uint32(ax) < uint32(s) {
		bd = dn
		t = ax
		ao = J
		goto aw
	}
	goto aS
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 12
	goto c
ac:
	m.G0 = g + 16
	if r != 0 {
		goto a9
	}
	bw = f
ba:
	m.StepsLeft = b
	return bw
a9:
	bw = r
	goto ba
}
func Fn10221(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ar, cj, ck, cl, cm, cn, t, co, cp, cq, cr, cs, R, as, e, f int32
	var aX, ct, cu, cv, cw, cx, cy, cz, l, cA, cB, aY, ac, S, cC, cD int32
	var cE, cF, cG, cH, cI, aZ, a0, at, cJ, a1, a2, cK, cL, cM, cN, cO int32
	var au, cP, a3, cQ, cR, cS, cT, cU, cV, cW, a4, cX, a5, cY, ad, cZ int32
	var a6, a7, c0, c1, h, c2, a8, a9, ba, c3, bb, c4, c5, c6, c7, c8 int32
	var c9, da, av, db, dc, dd, aw, de, ax, df, bc, dg, bd, u, dh, ae int32
	var di, be, bf, ay, dj, bg, dk, dl, dm, dn, do, az, dp, bh, dq, dr int32
	var ds, dt, du, dv, dw, bi, dx, bj, dy, af, dz, bk, bl, dA, dB, i int32
	var dC, bm, bn, bo, dD, bp, dE, dF, dG, dH, dI, dJ, dK, aA, dL, dM int32
	var dN, aB, bq, dO, aC, dP, br, dQ, bs, K, dR, L, dS, bt, aD, bu int32
	var bv, aE, ag, dT, bw, dU, dV, dW, dX, dY, aF, dZ, bx, d0, d1, d2 int32
	var d3, d4, d5, d6, by, d7, bz, d8, ah, d9, bA, bB, ea, eb, j, ec int32
	var bC, bD, bE, ed, bF, ee, ef, eg, eh, ei, ej, ek, aG, el, em, en int32
	var aH, eo, aI, ep, g, v, eq, N, er, es, et, eu, ev, aJ, ew, O int32
	var ex, ey, bG, ez, eA, bH, P, T, U, eB, eC, eD, w, x, y, eE int32
	var bI, aK, eF, bJ, eG, eH, eI, eJ, eK, aL, eL, bK, eM, eN, eO, eP int32
	var eQ, eR, eS, bL, eT, bM, eU, ai, eV, bN, bO, eW, eX, k, eY, bP int32
	var bQ, bR, eZ, bS, e0, e1, e2, e3, e4, e5, e6, aM, e7, e8, e9, aN int32
	var fa, bT, fb, fc, z, A, B, C, fd, fe, ff, fg, fh, fi, D, fj int32
	var fk, fl int32
	var bU, fm, fn, bV, bW, bX, bY, aO, d, b, bZ, b0, b1, b2, b3, b4 int64
	var aj, ak, V, fo, fp, E, b5, b6, n, b7, aP, fq, b8, Q, aQ, b9 int64
	var aR, al, aS, W, am, fr, fs, F, ca, cb, o, aT, cc, an, ao, ap int64
	var aU, X, aq, ft, fu, G, cd, ce, p, Y, Z, aa, ab, q, r, cf int64
	var aV, cg, aW, fv, fw, H, ch, ci, s, I, J int64
	ar = 0
	bU = 0
	cj = m.G1
	if cj == 2 {
		goto m
	}
	R = l0
	as = l1
	e = l2
	bV = bU
	bW = bU
	f = ar
	aX = ar
n:
	ct = m.G1
	if ct == 2 {
		goto o
	}
	l = ar
p:
	cA = m.G1
	if cA == 0 {
		goto q
	}
	ac = as
	aO = bV
	d = bW
	S = aX
r:
	cC = m.G1
	if cC == 0 {
		goto s
	}
	at = ac
	ak = aO
	V = d
t:
	cJ = m.G1
	a1 = 0
	if base.B2i32(cJ == a1)|base.B2i32(l == a1) != 0 {
		goto u
	}
	ax = at
v:
	df = m.G1
	if df == 0 {
		u = ax
		Q = ak
		aQ = V
		goto k
	}
	bc = ax
	b7 = ak
	aP = V
w:
	dg = m.G1
	if dg == 0 {
		goto x
	}
	bd = bc
	b8 = b7
y:
	u = bd
	Q = b8
	aQ = aP
k:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	ae = e
	aR = aQ
A:
	di = m.G1
	if di == 0 {
		goto B
	}
	ay = ae
	W = Q
	am = aR
C:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	aC = ay
E:
	dP = m.G1
	if dP == 0 {
		K = aC
		an = W
		ao = am
		goto l
	}
	br = aC
	aT = W
	cc = am
F:
	dQ = m.G1
	if dQ != 0 {
		goto G
	}
	bs = base.I32_wrap_i64(aT)
H:
	K = bs
	an = aT
	ao = cc
l:
	dR = m.G1
	if dR != 0 {
		goto I
	}
	L = base.B2i32(u&K&1 == 0)
J:
	dS = m.G1
	if dS == 0 {
		goto K
	}
	aE = u
	ag = K
	X = an
	aq = ao
L:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(l == 2) != 0 {
		goto M
	}
	aI = aE
N:
	ep = m.G1
	if ep == 0 {
		P = aI
		T = ag
		aa = X
		ab = aq
		U = L
		goto d
	}
	g = aI
	v = ag
	Y = X
	Z = aq
O:
	eq = m.G1
	if eq != 0 {
		goto P
	}
	N = base.B2i32(g == 0)
Q:
	er = m.G1
	if er == 0 {
		goto R
	}
S:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(l == 3) != 0 {
		goto T
	}
	aJ = g
U:
	ew = m.G1
	if ew == 0 {
		P = aJ
		T = v
		aa = Y
		ab = Z
		U = N
		goto d
	}
	O = aJ
e:
	ex = m.G1
	if ex == 0 {
		goto V
	}
W:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(l == 4) != 0 {
		goto X
	}
	bH = O
Y:
	P = bH
	T = v
	aa = Y
	ab = Z
	U = N
d:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(l == 5) != 0 {
		goto Z
	}
aa:
	eD = m.G1
	if eD == 0 {
		goto f
	}
	w = P
	x = T
	q = aa
	r = ab
	y = U
b:
	eE = m.G1
	if eE == 0 {
		goto ab
	}
	aK = w
	aW = q
ac:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(l == 6) != 0 {
		goto ad
	}
	bT = aK
ae:
	fb = m.G1
	if fb == 0 {
		goto af
	}
f:
	fc = m.G1
	if fc == 0 {
		goto ag
	}
ah:
	m.StepsLeft = c
	return
m:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 36
	cn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fm = *(*int64)(unsafe.Add(a, uint32(t)+12))
	fn = *(*int64)(unsafe.Add(a, uint32(t)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	R = co
	as = cs
	e = cp
	bV = fm
	bW = fn
	f = cq
	aX = cr
	goto n
a:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = C
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(D))) = R
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = I
	*(*int64)(unsafe.Add(a, uint32(D)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = S
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 36
	m.StepsLeft = c
	return
o:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	l = cz
	goto p
q:
	cB = m.G0
	aY = cB - 16
	m.G0 = aY
	bX = *(*int64)(unsafe.Add(a, uint32(as)))
	bY = bX & 1
	ac = base.B2i32(bY == 0)
	aO = bY
	d = bX
	S = aY
	goto r
s:
	if ac != 0 {
		bc = ac
		b7 = aO
		aP = d
		goto w
	}
	b = *(*int64)(unsafe.Add(a, uint32(e)))
	if b&1 == 0 {
		goto c
	}
	cD = base.B2i32(uint64(d) < 2)
	if uint64(d) < 2 {
		w = cD
		x = e
		q = b
		r = d
		y = f
		goto b
	}
	if 18446744073709551614 <= uint64(d) {
		goto ai
	}
	if 2 <= d {
		goto aj
	}
	b1 = 0 - d>>1
	if 2 <= b {
		goto ak
	}
	b3 = base.I64_div_u_s(int64(4611686018427387903), b1)
	cH = base.B2i32(b>>1 < 0-b3)
	if !(b>>1 < 0-b3) {
		w = cH
		x = e
		q = b
		r = d
		y = f
		goto b
	}
c:
	aj = d >> 1
	aZ = base.B2i32(2147483647 < uint64(aj+1073741824))
	if aZ == 0 {
		goto al
	}
	at = aZ
	ak = b
	V = aj
	goto t
ai:
	cE = base.B2i32(-9223372036854775806 <= b)
	if -9223372036854775806 <= b {
		w = cE
		x = e
		q = b
		r = d
		y = f
		goto b
	}
	goto c
am:
	b4 = base.I64_div_u_s(int64(4611686018427387904), bZ)
	cI = base.B2i32(0-b4 <= b>>1)
	if 0-b4 <= b>>1 {
		w = cI
		x = e
		q = b
		r = d
		y = f
		goto b
	}
	goto c
aj:
	bZ = int64(uint64(d) >> 1)
	if b < 2 {
		goto am
	}
	b0 = base.I64_div_u_s(int64(4611686018427387903), bZ)
	cF = base.B2i32(uint64(int64(uint64(b)>>1)) <= uint64(b0))
	if uint64(int64(uint64(b)>>1)) <= uint64(b0) {
		w = cF
		x = e
		q = b
		r = d
		y = f
		goto b
	}
	goto c
ak:
	b2 = base.I64_div_u_s(int64(4611686018427387904), b1)
	cG = base.B2i32(uint64(int64(uint64(b)>>1)) <= uint64(b2))
	if uint64(int64(uint64(b)>>1)) <= uint64(b2) {
		w = cG
		x = e
		q = b
		r = d
		y = f
		goto b
	}
	goto c
al:
	a0 = 1
	u = base.I32_wrap_i64(aj)<<(uint(a0)%32) | a0
	Q = b
	aQ = aj
	goto k
u:
	a2 = 0
	cK = m.G1
	if cK == 2 {
		goto an
	}
	E = V
	a3 = a2
	b5 = 0
ao:
	cQ = m.G1
	if cQ == 2 {
		goto ap
	}
	a4 = a2
aq:
	cX = m.G1
	if cX == 0 {
		goto ar
	}
	ad = a3
	n = b5
as:
	cZ = m.G1
	a6 = 0
	if base.B2i32(cZ == a6)|base.B2i32(a4 == a6) != 0 {
		goto at
	}
	h = ad
au:
	c2 = m.G1
	if c2 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	de = m.G1
	if de == 1 {
		z = at
		A = e
		I = ak
		J = V
		B = f
		C = 0
		goto a
	}
	ax = aw
	goto v
an:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 20
	cO = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cO)))
	fo = *(*int64)(unsafe.Add(a, uint32(au)))
	fp = *(*int64)(unsafe.Add(a, uint32(au)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(au)+8))
	E = fo
	a3 = cP
	b5 = fp
	goto ao
aw:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(av))) = E
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = n
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	aw = 0
	goto g
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a4 = cW
	goto aq
ar:
	if !(uint64(E+1073741824) <= 2147483647) {
		b6 = E >> 63
		cY = *(*int32)(unsafe.Add(a, _consts[10]))
		ad = cY
		n = b6 ^ E - b6
		goto as
	}
	a5 = 1
	aw = base.I32_wrap_i64(E)<<(uint(a5)%32) | a5
	goto g
at:
	a7 = 1
	m.StepsLeft = c - 1
	c0 = Fn4097(m, ad, 2, a7)
	a = m.M
	c = m.StepsLeft
	c1 = m.G1
	if c1 == a7 {
		goto aw
	}
	h = c0
	goto au
av:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a8&16384 != 0 {
		goto ax
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(c3))) = n
	if 4294967296 <= uint64(n) {
		goto ay
	}
	bb = base.B2i32(base.I32_wrap_i64(n) != 0)
az:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bb
aA:
	if E < 0 {
		goto aB
	}
aC:
	aw = h
	goto g
ax:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = n
	if base.I32_wrap_i64(n) != 0 {
		goto aD
	}
	a9 = 0
aE:
	if 4294967296 <= uint64(n) {
		goto aF
	}
	ba = a9
aG:
	*(*int32)(unsafe.Add(a, uint32(h))) = a8&-16744449 | ba
	goto aA
aD:
	a9 = 32768
	goto aE
aF:
	ba = 65536
	goto aG
ay:
	bb = 2
	goto az
aB:
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c4 & -8193
	goto aC
x:
	fq = *(*int64)(unsafe.Add(a, uint32(e)))
	bd = base.I32_wrap_i64(aP)
	b8 = fq
	goto y
z:
	b9 = Q & 1
	ae = base.B2i32(b9 == 0)
	aR = b9
	goto A
B:
	if ae != 0 {
		br = ae
		aT = Q
		cc = aR
		goto F
	}
	al = Q >> 1
	aS = al + 1073741824
	be = base.B2i32(2147483647 < uint64(aS))
	if be != 0 {
		ay = be
		W = al
		am = aS
		goto C
	}
	bf = 1
	K = base.I32_wrap_i64(al)<<(uint(bf)%32) | bf
	an = al
	ao = aS
	goto l
D:
	bg = 0
	dk = m.G1
	if dk == 2 {
		goto aH
	}
	F = W
	bh = bg
	ca = 0
aI:
	dq = m.G1
	if dq == 2 {
		goto aJ
	}
	bi = bg
aK:
	dx = m.G1
	if dx == 0 {
		goto aL
	}
	af = bh
	o = ca
aM:
	dz = m.G1
	bk = 0
	if base.B2i32(dz == bk)|base.B2i32(bi == bk) != 0 {
		goto aN
	}
	i = af
aO:
	dC = m.G1
	if dC == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bq = 1
	dO = m.G1
	if dO == bq {
		z = u
		A = ay
		I = W
		J = am
		B = f
		C = bq
		goto a
	}
	aC = aB
	goto E
aH:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 20
	do = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(do)))
	fr = *(*int64)(unsafe.Add(a, uint32(az)))
	fs = *(*int64)(unsafe.Add(a, uint32(az)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(az)+8))
	F = fr
	bh = dp
	ca = fs
	goto aI
aQ:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = F
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(aA)+12)) = o
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 20
	aB = 0
	goto h
aJ:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bi = dw
	goto aK
aL:
	if !(uint64(F+1073741824) <= 2147483647) {
		cb = F >> 63
		dy = *(*int32)(unsafe.Add(a, _consts[10]))
		af = dy
		o = cb ^ F - cb
		goto aM
	}
	bj = 1
	aB = base.I32_wrap_i64(F)<<(uint(bj)%32) | bj
	goto h
aN:
	bl = 1
	m.StepsLeft = c - 1
	dA = Fn4097(m, af, 2, bl)
	a = m.M
	c = m.StepsLeft
	dB = m.G1
	if dB == bl {
		goto aQ
	}
	i = dA
	goto aO
aP:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if bm&16384 != 0 {
		goto aR
	}
	dD = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int64)(unsafe.Add(a, uint32(dD))) = o
	if 4294967296 <= uint64(o) {
		goto aS
	}
	bp = base.B2i32(base.I32_wrap_i64(o) != 0)
aT:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bp
aU:
	if F < 0 {
		goto aV
	}
aW:
	aB = i
	goto h
aR:
	*(*int64)(unsafe.Add(a, uint32(i+12))) = o
	if base.I32_wrap_i64(o) != 0 {
		goto aX
	}
	bn = 0
aY:
	if 4294967296 <= uint64(o) {
		goto aZ
	}
	bo = bn
a0:
	*(*int32)(unsafe.Add(a, uint32(i))) = bm&-16744449 | bo
	goto aU
aX:
	bn = 32768
	goto aY
aZ:
	bo = 65536
	goto a0
aS:
	bp = 2
	goto aT
aV:
	dE = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dE & -8193
	goto aW
G:
	bs = br
	goto H
I:
	L = f
	goto J
K:
	if L != 0 {
		g = u
		v = K
		Y = an
		Z = ao
		goto O
	}
	bt = 1
	aD = K >> (uint(bt) % 32)
	ap = base.I64_extend_i32_s(aD) * base.I64_extend_i32_s(u>>(uint(bt)%32))
	aU = ap + 1073741824
	bu = base.B2i32(2147483647 < uint64(aU))
	if bu != 0 {
		aE = bu
		ag = aD
		X = ap
		aq = aU
		goto L
	}
	bv = 1
	P = base.I32_wrap_i64(ap)<<(uint(bv)%32) | bv
	T = aD
	aa = ap
	ab = aU
	U = L
	goto d
M:
	bw = 0
	dU = m.G1
	if dU == 2 {
		goto a1
	}
	G = X
	bx = bw
	cd = 0
a2:
	d0 = m.G1
	if d0 == 2 {
		goto a3
	}
	by = bw
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
	ah = bx
	p = cd
a6:
	d9 = m.G1
	bA = 0
	if base.B2i32(d9 == bA)|base.B2i32(by == bA) != 0 {
		goto a7
	}
	j = ah
a8:
	ec = m.G1
	if ec == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eo = m.G1
	if eo == 1 {
		z = aE
		A = ag
		I = X
		J = aq
		B = L
		C = 2
		goto a
	}
	aI = aH
	goto N
a1:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 20
	dY = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dY)))
	ft = *(*int64)(unsafe.Add(a, uint32(aF)))
	fu = *(*int64)(unsafe.Add(a, uint32(aF)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	G = ft
	bx = dZ
	cd = fu
	goto a2
ba:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = G
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(aG)+12)) = p
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 20
	aH = 0
	goto i
a3:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	by = d6
	goto a4
a5:
	if !(uint64(G+1073741824) <= 2147483647) {
		ce = G >> 63
		d8 = *(*int32)(unsafe.Add(a, _consts[10]))
		ah = d8
		p = ce ^ G - ce
		goto a6
	}
	bz = 1
	aH = base.I32_wrap_i64(G)<<(uint(bz)%32) | bz
	goto i
a7:
	bB = 1
	m.StepsLeft = c - 1
	ea = Fn4097(m, ah, 2, bB)
	a = m.M
	c = m.StepsLeft
	eb = m.G1
	if eb == bB {
		goto ba
	}
	j = ea
	goto a8
a9:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if bC&16384 != 0 {
		goto bb
	}
	ed = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(ed))) = p
	if 4294967296 <= uint64(p) {
		goto bc
	}
	bF = base.B2i32(base.I32_wrap_i64(p) != 0)
bd:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = bF
be:
	if G < 0 {
		goto bf
	}
bg:
	aH = j
	goto i
bb:
	*(*int64)(unsafe.Add(a, uint32(j+12))) = p
	if base.I32_wrap_i64(p) != 0 {
		goto bh
	}
	bD = 0
bi:
	if 4294967296 <= uint64(p) {
		goto bj
	}
	bE = bD
bk:
	*(*int32)(unsafe.Add(a, uint32(j))) = bC&-16744449 | bE
	goto be
bh:
	bD = 32768
	goto bi
bj:
	bE = 65536
	goto bk
bc:
	bF = 2
	goto bd
bf:
	ee = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ee & -8193
	goto bg
P:
	N = L
	goto Q
R:
	if N != 0 {
		O = g
		goto e
	}
	if g&3 != 0 {
		O = g
		goto e
	}
	es = *(*int32)(unsafe.Add(a, uint32(g)))
	if es&31 != 10 {
		O = g
		goto e
	}
	goto S
T:
	m.StepsLeft = c - 1
	eu = Fn4177(m, g, v)
	a = m.M
	c = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		z = g
		A = v
		I = Y
		J = Z
		B = N
		C = 3
		goto a
	}
	aJ = eu
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(S))) = v
	goto W
X:
	bG = 1
	m.StepsLeft = c - 1
	ez = Fn10737(m, O, 42, bG, S)
	a = m.M
	c = m.StepsLeft
	eA = m.G1
	if eA == bG {
		z = O
		A = v
		I = Y
		J = Z
		B = N
		C = 4
		goto a
	}
	bH = ez
	goto Y
Z:
	m.StepsLeft = c - 1
	Fn10231(m, R, P)
	a = m.M
	c = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		z = P
		A = T
		I = aa
		J = ab
		B = U
		C = 5
		goto a
	}
	goto aa
ab:
	cf = 1
	aV = q >> (uint(cf) % 64) * (r >> (uint(cf) % 64))
	bI = base.B2i32(aV - -4611686018427387904 < 0)
	if bI != 0 {
		aK = bI
		aW = aV
		goto ac
	}
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(R))) = aV<<(uint(cg)%64) | cg
	goto f
ad:
	bJ = 0
	eG = m.G1
	if eG == 2 {
		goto bl
	}
	H = aW
	bK = bJ
	ch = 0
bm:
	eM = m.G1
	if eM == 2 {
		goto bn
	}
	bL = bJ
bo:
	eT = m.G1
	if eT == 0 {
		goto bp
	}
	ai = bK
	s = ch
bq:
	eV = m.G1
	bN = 0
	if base.B2i32(eV == bN)|base.B2i32(bL == bN) != 0 {
		goto br
	}
	k = ai
bs:
	eY = m.G1
	if eY == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fa = m.G1
	if fa == 1 {
		z = aK
		A = x
		I = aW
		J = r
		B = y
		C = 6
		goto a
	}
	bT = aN
	goto ae
bl:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 20
	eK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(eK)))
	fv = *(*int64)(unsafe.Add(a, uint32(aL)))
	fw = *(*int64)(unsafe.Add(a, uint32(aL)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	H = fv
	bK = eL
	ch = fw
	goto bm
bu:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = H
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(aM)+12)) = s
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 20
	aN = 0
	goto j
bn:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bL = eS
	goto bo
bp:
	if !(uint64(H+1073741824) <= 2147483647) {
		ci = H >> 63
		eU = *(*int32)(unsafe.Add(a, _consts[10]))
		ai = eU
		s = ci ^ H - ci
		goto bq
	}
	bM = 1
	aN = base.I32_wrap_i64(H)<<(uint(bM)%32) | bM
	goto j
br:
	bO = 1
	m.StepsLeft = c - 1
	eW = Fn4097(m, ai, 2, bO)
	a = m.M
	c = m.StepsLeft
	eX = m.G1
	if eX == bO {
		goto bu
	}
	k = eW
	goto bs
bt:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if bP&16384 != 0 {
		goto bv
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int64)(unsafe.Add(a, uint32(eZ))) = s
	if 4294967296 <= uint64(s) {
		goto bw
	}
	bS = base.B2i32(base.I32_wrap_i64(s) != 0)
bx:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bS
by:
	if H < 0 {
		goto bz
	}
bA:
	aN = k
	goto j
bv:
	*(*int64)(unsafe.Add(a, uint32(k+12))) = s
	if base.I32_wrap_i64(s) != 0 {
		goto bB
	}
	bQ = 0
bC:
	if 4294967296 <= uint64(s) {
		goto bD
	}
	bR = bQ
bE:
	*(*int32)(unsafe.Add(a, uint32(k))) = bP&-16744449 | bR
	goto by
bB:
	bQ = 32768
	goto bC
bD:
	bR = 65536
	goto bE
bw:
	bS = 2
	goto bx
bz:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e0 & -8193
	goto bA
af:
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(bT)
	goto f
ag:
	m.G0 = S + 16
	goto ah
}
func Fn10532(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, aV, aW, aX, aY, aZ, p, a0, a1, a2, a3, a4, b, X, Y, Z int32
	var aa, a5, a6, a7, a8, a9, ba, bb, k, bc, bd, ab, ac, ad, e, g int32
	var h, i, be, B, bf, bg, ae, bh, J, K, af, ag, ah, bi, ai, aj int32
	var bj, L, ak, al, bk, bl, am, an, ao, N, bm, ap, bn, bo, O, bp int32
	var aq, bq, br, ar, bs, bt, as, bu, at, l, q, bv, au, bw, av, C int32
	var bx, j, aw, r, by, ax, bz, bA, D, s, n, bB, bC, ay, bD, P int32
	var bE, bF, az, aA, aB, Q, bG, aC, bH, bI, bJ, bK, bL, aD, bM, bN int32
	var R, E, bO, bP, bQ, bR, bS, bT, bU, aE, bV, bW, aF, bX, aG, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, aH, b6, b7, b8, b9, ca, F, t, u int32
	var cb, cc, v, cd, ce, S, cf, cg, ch, ci, cj, aI, ck, cl, aJ, aK int32
	var cm, cn, co, cp, cq, cr, cs, aL, ct, cu, aM, cv, G, H, cw, cx int32
	var aN, I, cy, aO, cz, cA, aP, T, cB, cC, cD, cE, cF, cG, cH, aQ int32
	var cI, cJ, cK, aR, cL, f, cM, cN, cO, cP, cQ, cR, aS, U, V, cS int32
	var cT, aT, d, cU, w, x, y, z, cV, cW, cX, cY, cZ, c0, A, c1 int32
	var c2, c3 int32
	var W, aU int64
	o = 0
	aV = m.G1
	if aV == 2 {
		goto m
	}
	b = l0
	X = o
	Y = o
	Z = o
	aa = o
n:
	a5 = m.G1
	if a5 == 2 {
		goto o
	}
	k = o
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
	e = X
	g = Y
	h = Z
	i = aa
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	N = e
t:
	bm = m.G1
	ap = 0
	if base.B2i32(bm == ap)|base.B2i32(k == ap) != 0 {
		goto u
	}
	O = N
v:
	bp = m.G1
	if bp == 0 {
		d = O
		goto a
	}
	aq = O
w:
	bq = m.G1
	if bq == 0 {
		goto x
	}
	ar = aq
y:
	bs = m.G1
	if bs == 0 {
		goto z
	}
	as = ar
A:
	bu = m.G1
	if bu != 0 {
		goto B
	}
	at = b & 3
C:
	l = as
	q = at
e:
	bv = m.G1
	if bv == 0 {
		goto D
	}
	D = l
	s = q
	n = i
E:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 1) != 0 {
		goto F
	}
	P = D
G:
	bE = m.G1
	if bE == 0 {
		goto H
	}
	Q = P
I:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(k == 2) != 0 {
		goto J
	}
K:
	ca = m.G1
	if ca == 0 {
		goto L
	}
	F = Q
	t = s
	u = n
f:
	cb = m.G1
	if cb == 0 {
		goto M
	}
	v = F
N:
	cd = m.G1
	if cd|v == 0 {
		U = v
		V = b + 16
		goto g
	}
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(k == 3) != 0 {
		goto O
	}
	f = v
P:
	cM = m.G1
	if cM == 0 {
		goto Q
	}
R:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(k == 4) != 0 {
		goto S
	}
	aS = b
T:
	U = f
	V = aS
g:
	cS = m.G1
	if cS == 0 {
		goto U
	}
	aT = U
V:
	d = aT
a:
	cU = m.G1
	if cU == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = a0
	X = a4
	Y = a1
	Z = a2
	aa = a3
	goto n
b:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = z
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(A))) = b
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = y
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 20
	m.StepsLeft = c
	return 0
o:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	k = bb
	goto p
q:
	bd = m.G0
	ab = bd - 16
	m.G0 = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = ac & 31
	e = ac
	g = ad - 1
	h = ab
	i = ad
	goto r
s:
	switch g {
	case 0:
		goto X
	case 1, 2:
	default:
		as = e
		goto A
	case 8:
		ar = e
		goto y
	case 11:
		aq = e
		goto w
	case 25:
		goto Y
	}
	W = *(*int64)(unsafe.Add(a, uint32(b+80)))
	if W == 0 {
		goto Z
	}
	bj = m.G0
	L = bj - 16
	m.G0 = L
	ak = *(*int32)(unsafe.Add(a, _consts[70]))
	if ak == 0 {
		goto aa
	}
	am = ak
ab:
	aU = *(*int64)(unsafe.Add(a, uint32(am+8)))
	m.G0 = L + 16
	an = base.B2i32(W == aU)
	if W == aU {
		F = an
		t = g
		u = i
		goto f
	}
	ao = an
ac:
	N = ao
	goto t
X:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if bf&96 == 0 {
		goto ad
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = bg
	goto a
Y:
	B = b & 3
	if b == 0 {
		l = e
		q = B
		goto e
	}
	if B != 0 {
		l = e
		q = B
		goto e
	}
	if e&127007 != 53274 {
		l = e
		q = B
		goto e
	}
	d = b
	goto a
ad:
	d = b
	goto a
Z:
	ae = *(*int32)(unsafe.Add(a, _consts[70]))
	if ae != 0 {
		F = ae
		t = g
		u = i
		goto f
	}
	bh = m.G0
	J = 16
	K = bh - J
	m.G0 = K
	m.StepsLeft = c - 1
	af = Fn10996(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(af+28)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	bi = *(*int32)(unsafe.Add(a, uint32(ag+J)))
	ai = *(*int32)(unsafe.Add(a, uint32(bi+32)))
	m.G0 = K + J
	aj = base.B2i32(base.B2i32(ai == ah) == 0)
	if base.B2i32(ai == ah) == 0 {
		ao = aj
		goto ac
	}
	F = aj
	t = g
	u = i
	goto f
aa:
	m.StepsLeft = c - 1
	al = Fn10996(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = al
	bk = *(*int32)(unsafe.Add(a, uint32(al+28)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	am = bl
	goto ab
u:
	m.StepsLeft = c - 1
	bn = Fn10533(m, b)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		w = N
		x = g
		y = i
		z = 0
		goto b
	}
	O = bn
	goto v
x:
	br = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = br
	goto a
z:
	bt = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = bt
	goto a
B:
	at = g
	goto C
D:
	if b == 0 {
		goto c
	}
	if q != 0 {
		goto c
	}
	if i != 26 {
		goto c
	}
	if l&127002 == 53274 {
		goto c
	}
	if l&131072 != 0 {
		goto ae
	}
	au = 1610612736
af:
	av = au
ag:
	if av&67633151 == 0 {
		goto ah
	}
	C = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	bx = *(*int32)(unsafe.Add(a, uint32(C+92)))
	if bx != b {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(C+96)))
	if j == 10 {
		goto h
	}
	if j == 0 {
		goto i
	}
	if j&3 != 0 {
		goto i
	}
	r = j + 4
d:
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if by == b {
		d = j
		goto a
	}
h:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ax
	bz = *(*int32)(unsafe.Add(a, _consts[70]))
	if bz != ax {
	}
	bA = *(*int32)(unsafe.Add(a, _consts[93]))
	D = bA
	s = h + 12
	n = C
	goto E
c:
	bw = *(*int32)(unsafe.Add(a, uint32(b+8)))
	av = bw
	goto ag
ae:
	au = 1879048193
	goto af
ah:
	d = 0
	goto a
i:
	switch j {
	case 0:
		r = 20116356
		goto d
	default:
	case 2:
		goto ai
	case 6:
		goto aj
	}
	if j&1 != 0 {
		goto ak
	}
	aw = 20117852
al:
	r = aw
	goto d
aj:
	r = 20116352
	goto d
ai:
	r = 20116348
	goto d
ak:
	aw = 20116284
	goto al
F:
	m.StepsLeft = c - 1
	bC = Fn9298(m, D, b, s)
	a = m.M
	c = m.StepsLeft
	ay = 1
	bD = m.G1
	if bD == ay {
		w = D
		x = s
		y = n
		z = ay
		goto b
	}
	P = bC
	goto G
H:
	bF = *(*int32)(unsafe.Add(a, _consts[70]))
	if bF != 0 {
	}
	az = 0
	aA = base.B2i32(P == az)
	if aA != az {
		Q = aA
		goto I
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(n+92))) = b
	*(*int32)(unsafe.Add(a, uint32(n+96))) = aB
	d = aB
	goto a
J:
	aC = 0
	bH = m.G1
	if bH == 2 {
		goto am
	}
	R = 16851360
	E = aC
an:
	bO = m.G1
	if bO == 2 {
		goto ao
	}
	aE = aC
ap:
	bV = m.G1
	if bV == 0 {
		goto aq
	}
ar:
	bX = m.G1
	aG = 0
	if base.B2i32(bX == aG)|base.B2i32(aE == aG) != 0 {
		goto as
	}
at:
	bZ = m.G1
	if bZ == 0 {
		goto au
	}
av:
	b9 = m.G1
	if b9 == 1 {
		w = Q
		x = s
		y = n
		z = 2
		goto b
	}
	goto K
am:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(aD)))
	bN = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	R = bM
	E = bN
	goto an
aw:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = R
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = E
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	goto av
ao:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aE = bU
	goto ap
aq:
	bW = m.G0
	aF = bW - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = E
	goto ar
as:
	m.StepsLeft = c - 1
	Fn4987(m, R, E)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto aw
	}
	goto at
au:
	m.StepsLeft = c - 1
	Fn4990(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	v = base.B2i32(cc&64 == 0)
	goto N
O:
	S = 0
	cf = m.G1
	if cf == 2 {
		goto ax
	}
	aJ = S
	aK = S
ay:
	cm = m.G1
	if cm == 2 {
		goto az
	}
	aL = S
aA:
	ct = m.G1
	if ct == 0 {
		goto aB
	}
	G = aJ
	H = aK
aC:
	cw = m.G1
	if cw == 0 {
		goto aD
	}
	I = G
aE:
	cy = m.G1
	aO = 0
	if base.B2i32(cy == aO)|base.B2i32(aL == aO) != 0 {
		goto aF
	}
	aP = I
aG:
	T = aP
j:
	cB = m.G1
	if cB == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cL = m.G1
	if cL == 1 {
		w = v
		x = t
		y = u
		z = 3
		goto b
	}
	f = aR
	goto P
ax:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aI)))
	cl = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = ck
	aK = cl
	goto ay
aI:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = I
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = H
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	aR = 0
	goto k
az:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aL = cs
	goto aA
aB:
	cu = m.G0
	aM = cu - 16
	m.G0 = aM
	cv = *(*int32)(unsafe.Add(a, _consts[94]))
	G = cv
	H = aM
	goto aC
aD:
	if G == 0 {
		goto aJ
	}
	cx = *(*int32)(unsafe.Add(a, _consts[95]))
	if cx == 0 {
		T = G
		goto j
	}
	m.StepsLeft = c - 1
	aN = Fn10996(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aN
	I = aN
	goto aE
aJ:
	T = 20100480
	goto j
aF:
	m.StepsLeft = c - 1
	cz = Fn11049(m, I)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aI
	}
	aP = cz
	goto aG
aH:
	m.G0 = H + 16
	aR = T
	goto k
Q:
	if f == 0 {
		goto l
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if cN != 0 {
		goto l
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if cO == 0 {
		U = f
		V = b + 16
		goto g
	}
l:
	goto R
S:
	m.StepsLeft = c - 1
	cQ = Fn10529(m, b, f)
	a = m.M
	c = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		w = f
		x = t
		y = u
		z = 4
		goto b
	}
	aS = cQ
	goto T
U:
	cT = *(*int32)(unsafe.Add(a, uint32(V+8)))
	aT = cT
	goto V
W:
	m.G0 = h + 16
	m.StepsLeft = c
	return d
}
func Fn10661(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ce, cf, cg, ch, ci, w, cj, ck, cl, cm, cn, co, cp, c, e int32
	var a0, i, D, j, k, cq, cr, cs, ct, cu, cv, cw, f, cx, E, cy int32
	var cz, cA, al, am, a1, a2, cB, cC, cD, cE, an, a3, a4, cF, cG, a5 int32
	var cH, F, cI, cJ, a6, ao, cK, cL, cM, cN, cO, a7, cP, cQ, a8, a9 int32
	var cR, cS, cT, cU, cV, cW, cX, ba, cY, cZ, bb, c0, T, U, c1, c2 int32
	var bc, V, c3, bd, c4, c5, be, ap, c6, c7, c8, c9, da, db, dc, bf int32
	var dd, de, df, bg, dg, g, dh, di, bh, aq, ar, as, dj, dk, bi, dl int32
	var bj, at, G, W, dm, bk, H, I, dn, bl, do, dp, dq, d, dr, bm int32
	var bn, J, K, bo, bp, au, bq, av, br, aw, ax, ay, ds, X, Y, x int32
	var y, z, dt, du, az, dv, dw, dx, dy, dz, bs, dA, dB, bt, bu, dC int32
	var dD, dE, dF, dG, dH, dI, bv, dJ, dK, bw, dL, Z, aa, dM, dN, bx int32
	var ab, dO, by, dP, dQ, bz, aA, dR, dS, dT, dU, dV, dW, dX, bA, dY int32
	var dZ, d0, bB, d1, l, d2, d3, bC, aB, aC, aD, d4, d5, d6, bD, aE int32
	var n, d7, bE, d8, h, d9, bF, ea, eb, ec, bG, bH, aF, ed, aG, bI int32
	var aH, bJ, ee, ac, ef, aI, eg, eh, bK, L, ei, ej, ek, bL, bM, bN int32
	var bO, el, bP, bQ, aJ, aK, em, N, en, eo, ep, eq, er, O, es, et int32
	var eu, ev, ew, aL, P, bR, bS, bT, ex, ey, ez, eA, eB, eC, eD, ad int32
	var eE, eF, bU, eG, A, aM, eH, Q, eI, aN, bV, eJ, aO, aP, ae, bW int32
	var eK, af, R, eL, bX, eM, eN, aQ, eO, ag, bY, eP, ah, eQ, eR, bZ int32
	var eS, b0, b1, eT, eU, eV, eW, eX, eY, aR, aS, aT, eZ, e0, e1, e2 int32
	var e3, e4, S, e5, e6, e7, e8, e9, ai, aU, fa, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, fb, aj, ak, aV, aW, aX, aY, aZ, fc, fd, o int32
	var p, q, r, s, t, u, v, fe, ff, fg, fh, fi, fj, B, fk, fl int32
	var fm int32
	var cc, cd, fn, fo int64
	_, _ = eR, eW
	C = 0
	ce = m.G1
	if ce == 2 {
		goto w
	}
	c = l0
	e = l1
	a0 = C
	i = C
	D = C
	j = C
	k = C
x:
	cq = m.G1
	if cq == 2 {
		goto y
	}
	f = C
z:
	cx = m.G1
	if cx == 0 {
		goto A
	}
	E = a0
	cd = 0
B:
	cy = m.G1
	if cy == 0 {
		goto C
	}
	F = E
D:
	cI = m.G1
	if cI|F == 0 {
		at = F
		G = D
		W = e + 16
		goto j
	}
	cJ = m.G1
	a6 = 0
	if base.B2i32(cJ == a6)|base.B2i32(f == a6) != 0 {
		goto E
	}
	g = F
F:
	dh = m.G1
	if dh == 0 {
		goto G
	}
	as = D
H:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 1) != 0 {
		goto I
	}
	bj = e
J:
	at = g
	G = as
	W = bj
j:
	dm = m.G1
	if dm == 0 {
		goto K
	}
	H = W
	I = at
L:
	dn = m.G1
	if I != 0 {
		goto M
	}
	bl = 1
N:
	if bl != 0 {
		goto O
	}
	b5 = c
	b6 = H
	b7 = I
	b8 = i
	b9 = G
	ca = j
	cb = k
P:
	fb = m.G1
	if fb == 0 {
		goto Q
	}
	aj = b5
	ak = b6
	aV = b7
	aW = b8
	aX = b9
	aY = ca
	aZ = cb
k:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(f == 7) != 0 {
		goto R
	}
l:
	m.StepsLeft = b
	return
w:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 28
	ci = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(w)+20))
	co = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = cj
	e = cp
	a0 = ck
	i = cl
	D = cm
	j = cn
	k = co
	goto x
a:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = v
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = u
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 28
	m.StepsLeft = b
	return
y:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	f = cw
	goto z
A:
	cc = *(*int64)(unsafe.Add(a, uint32(e+80)))
	E = base.B2i32(cc != 0)
	cd = cc
	goto B
C:
	if E == 0 {
		goto S
	}
	cE = m.G0
	an = cE - 16
	m.G0 = an
	a3 = *(*int32)(unsafe.Add(a, _consts[70]))
	if a3 == 0 {
		goto T
	}
	a5 = a3
U:
	fn = *(*int64)(unsafe.Add(a, uint32(a5+8)))
	m.G0 = an + 16
	if base.B2i32(cd == fn) == 0 {
		aj = c
		ak = e
		aV = E
		aW = i
		aX = D
		aY = j
		aZ = k
		goto k
	}
m:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	F = base.B2i32(cH&64 == 0)
	goto D
S:
	cz = *(*int32)(unsafe.Add(a, _consts[70]))
	if cz != 0 {
		goto m
	}
	cA = m.G0
	al = 16
	am = cA - al
	m.G0 = am
	m.StepsLeft = b - 1
	a1 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	cB = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	cC = *(*int32)(unsafe.Add(a, uint32(a2+al)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+32)))
	m.G0 = am + al
	if cD == cB {
		goto m
	}
	aj = c
	ak = e
	aV = E
	aW = i
	aX = D
	aY = j
	aZ = k
	goto k
T:
	m.StepsLeft = b - 1
	a4 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a4
	cF = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF+12)))
	a5 = cG
	goto U
E:
	ao = 0
	cK = m.G1
	if cK == 2 {
		goto V
	}
	a8 = ao
	a9 = ao
W:
	cR = m.G1
	if cR == 2 {
		goto X
	}
	ba = ao
Y:
	cY = m.G1
	if cY == 0 {
		goto Z
	}
	T = a8
	U = a9
aa:
	c1 = m.G1
	if c1 == 0 {
		goto ab
	}
	V = T
ac:
	c3 = m.G1
	bd = 0
	if base.B2i32(c3 == bd)|base.B2i32(ba == bd) != 0 {
		goto ad
	}
	be = V
ae:
	ap = be
n:
	c6 = m.G1
	if c6 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dg = m.G1
	if dg == 1 {
		o = c
		p = e
		q = F
		r = i
		s = D
		t = j
		u = k
		v = 0
		goto a
	}
	g = bg
	goto F
V:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 8
	cO = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(a7)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = cP
	a9 = cQ
	goto W
ag:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = V
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = U
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	bg = 0
	goto o
X:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	ba = cX
	goto Y
Z:
	cZ = m.G0
	bb = cZ - 16
	m.G0 = bb
	c0 = *(*int32)(unsafe.Add(a, _consts[94]))
	T = c0
	U = bb
	goto aa
ab:
	if T == 0 {
		goto ah
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[95]))
	if c2 == 0 {
		ap = T
		goto n
	}
	m.StepsLeft = b - 1
	bc = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bc
	V = bc
	goto ac
ah:
	ap = 20100480
	goto n
ad:
	m.StepsLeft = b - 1
	c4 = Fn11049(m, V)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto ag
	}
	be = c4
	goto ae
af:
	m.G0 = U + 16
	bg = ap
	goto o
G:
	di = base.B2i32(g == 0)
	if g == 0 {
		ar = di
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if bh != 0 {
		ar = bh
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if aq != 0 {
		ar = aq
		goto c
	}
	at = g
	G = aq
	W = e + 16
	goto j
c:
	as = ar
	goto H
I:
	m.StepsLeft = b - 1
	dk = Fn10529(m, e, g)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dl = m.G1
	if dl == bi {
		o = c
		p = e
		q = g
		r = i
		s = as
		t = j
		u = k
		v = bi
		goto a
	}
	bj = dk
	goto J
K:
	bk = *(*int32)(unsafe.Add(a, uint32(W+8)))
	H = bk
	I = base.B2i32(bk == 0)
	goto L
M:
	bl = dn
	goto N
O:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 2) != 0 {
		goto ai
	}
	d = H
aj:
	dr = m.G1
	if dr == 0 {
		goto ak
	}
	X = I
	Y = i
	x = G
	y = j
	z = k
al:
	dt = m.G1
	if dt|X == 0 {
		aE = Y
		n = c + 16
		goto p
	}
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(f == 3) != 0 {
		goto am
	}
	l = X
an:
	d2 = m.G1
	if d2 == 0 {
		goto ao
	}
	aD = Y
ap:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(f == 4) != 0 {
		goto aq
	}
	bD = l
ar:
	aE = aD
	n = bD
p:
	d7 = m.G1
	if d7 == 0 {
		goto as
	}
	h = aE
at:
	d9 = m.G1
	bF = 0
	if z&base.B2i32(d9 == bF) == bF {
		goto au
	}
av:
	ec = m.G1
	if ec == 0 {
		goto aw
	}
	aK = d
ax:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 6) != 0 {
		goto ay
	}
az:
	e9 = m.G1
	if e9 == 0 {
		goto aA
	}
	b3 = c
	b4 = aK
aB:
	b5 = b3
	b6 = b4
	b7 = n
	b8 = h
	b9 = x
	ca = y
	cb = z
	goto P
ai:
	m.StepsLeft = b - 1
	dp = Fn6107(m, H)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		o = c
		p = H
		q = I
		r = i
		s = G
		t = j
		u = k
		v = 2
		goto a
	}
	d = dp
	goto aj
ak:
	bm = 0
	bn = base.B2i32(d == bm) | base.B2i32(d&3 != bm)
	if bn != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if J&31 != 26 {
		goto d
	}
	if J&127002 == 53274 {
		goto d
	}
	if J&131072 != 0 {
		goto aC
	}
	K = 1610612736
aD:
	bo = K & 268435457
	bp = 0
	au = base.B2i32(K&268435456 == bp)
	if au == bp {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J & -131078
	aw = au
	ax = K
	ay = bo
q:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	X = base.B2i32(ds&64 == 0)
	Y = aw
	x = ax
	y = ay
	z = bn
	goto al
d:
	bq = d + 8
	av = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = av & -134217729
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	aw = br
	ax = av
	ay = av & -1811415041
	goto q
aC:
	K = 1879048193
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(d))) = J | 131072
	aw = au
	ax = K
	ay = bo
	goto q
am:
	az = 0
	dv = m.G1
	if dv == 2 {
		goto aF
	}
	bt = az
	bu = az
aG:
	dC = m.G1
	if dC == 2 {
		goto aH
	}
	bv = az
aI:
	dJ = m.G1
	if dJ == 0 {
		goto aJ
	}
	Z = bt
	aa = bu
aK:
	dM = m.G1
	if dM == 0 {
		goto aL
	}
	ab = Z
aM:
	dO = m.G1
	by = 0
	if base.B2i32(dO == by)|base.B2i32(bv == by) != 0 {
		goto aN
	}
	bz = ab
aO:
	aA = bz
r:
	dR = m.G1
	if dR == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	d1 = m.G1
	if d1 == 1 {
		o = c
		p = d
		q = X
		r = Y
		s = x
		t = y
		u = z
		v = 3
		goto a
	}
	l = bB
	goto an
aF:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 8
	dz = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bs)))
	dB = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bt = dA
	bu = dB
	goto aG
aQ:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ab
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aa
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 8
	bB = 0
	goto s
aH:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bv = dI
	goto aI
aJ:
	dK = m.G0
	bw = dK - 16
	m.G0 = bw
	dL = *(*int32)(unsafe.Add(a, _consts[94]))
	Z = dL
	aa = bw
	goto aK
aL:
	if Z == 0 {
		goto aR
	}
	dN = *(*int32)(unsafe.Add(a, _consts[95]))
	if dN == 0 {
		aA = Z
		goto r
	}
	m.StepsLeft = b - 1
	bx = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bx
	ab = bx
	goto aM
aR:
	aA = 20100480
	goto r
aN:
	m.StepsLeft = b - 1
	dP = Fn11049(m, ab)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aQ
	}
	bz = dP
	goto aO
aP:
	m.G0 = aa + 16
	bB = aA
	goto s
ao:
	d3 = base.B2i32(l == 0)
	if l == 0 {
		aC = d3
		goto e
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l+72))))
	if bC != 0 {
		aC = bC
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l+73))))
	if aB != 0 {
		aC = aB
		goto e
	}
	aE = aB
	n = c + 16
	goto p
e:
	aD = aC
	goto ap
aq:
	m.StepsLeft = b - 1
	d5 = Fn10529(m, c, l)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		o = c
		p = d
		q = l
		r = aD
		s = x
		t = y
		u = z
		v = 4
		goto a
	}
	bD = d5
	goto ar
as:
	bE = n + 8
	d8 = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = d
	h = d8
	goto at
au:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(f == 5) != 0 {
		goto aS
	}
aT:
	goto av
aS:
	m.StepsLeft = b - 1
	Fn5526(m, c, d)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		o = c
		p = d
		q = n
		r = h
		s = x
		t = y
		u = z
		v = 5
		goto a
	}
	goto aT
aw:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(n+12))) = bG
	if h == bG {
		aJ = d
		goto t
	}
	bH = base.B2i32(d == h)
	if d == h {
		aJ = bH
		goto t
	}
	aF = 0
	ed = m.G0
	aG = ed - 16
	m.G0 = aG
	bI = *(*int32)(unsafe.Add(a, _consts[70]))
	if bI == aF {
		goto aU
	}
	ac = bI
aV:
	if ac != 0 {
		goto aW
	}
aX:
	aI = ac
u:
	m.StepsLeft = b - 1
	eg = Fn5502(m, aI)
	a = m.M
	b = m.StepsLeft
	bK = eg
aY:
	L = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	ei = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if ei != 0 {
		goto aZ
	}
a0:
	fo = *(*int64)(unsafe.Add(a, uint32(L+8)))
	ek = *(*int32)(unsafe.Add(a, uint32(L+4)))
	bL = base.I32_wrap_i64(int64(uint64(fo*base.I64_extend_i32_u(h-ek)) >> 48))
	bM = int32(1) << (uint(bL) % 32)
	bN = L + int32(uint32(bL)>>3)&8188 + 1596
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if bM&bO == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO & int32(int64(bM)^int64(int32(-1)))
	el = *(*int32)(unsafe.Add(a, uint32(L+36)))
	bP = el + 512
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bQ == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ - 1
f:
	m.G0 = aG + 16
	aJ = bH
t:
	aK = aJ
	goto ax
a1:
	eh = *(*int32)(unsafe.Add(a, uint32(ac+328)))
	bK = eh
	goto aY
aU:
	m.StepsLeft = b - 1
	aH = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aH
	if aH == 0 {
		aI = aF
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	if bJ == 0 {
		aI = aF
		goto u
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	ac = ee
	goto aV
aW:
	ef = *(*int32)(unsafe.Add(a, _consts[71]))
	if ef == 0 {
		goto a1
	}
	goto aX
aZ:
	ej = *(*int32)(unsafe.Add(a, uint32(L+36)))
	if ej != bK {
		goto f
	}
	goto a0
ay:
	N = 0
	en = m.G1
	if en == 2 {
		goto a2
	}
	aL = c
	P = n
	bR = N
	bS = N
	bT = N
a3:
	ex = m.G1
	if ex == 2 {
		goto a4
	}
	ad = N
a5:
	eE = m.G1
	if eE == 0 {
		goto a6
	}
	A = bR
	aM = bS
a7:
	eH = m.G1
	if eH == 0 {
		goto a8
	}
	aP = aM
	ae = bT
	bW = N
a9:
	eK = m.G1
	if eK == 0 {
		goto ba
	}
	af = aP
	R = ae
bb:
	eL = m.G1
	bX = 0
	if base.B2i32(eL == bX)|base.B2i32(ad == bX) != 0 {
		goto bc
	}
	aQ = af
bd:
	eO = m.G1
	if eO == 0 {
		b0 = aQ
		b1 = R
		goto be
	}
	ag = aQ
	bY = R
bf:
	eP = m.G1
	if eP != 0 {
		goto bg
	}
	ah = A + 15
bh:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(ad == 1) != 0 {
		goto bi
	}
bj:
	b0 = ag
	b1 = ah
be:
	eT = m.G1
	if eT == 0 {
		goto bk
	}
bl:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(ad == 2) != 0 {
		goto bm
	}
b:
	eY = m.G1
	if eY == 0 {
		goto bn
	}
v:
	e8 = m.G1
	if e8 == 1 {
		o = c
		p = aK
		q = n
		r = h
		s = x
		t = y
		u = z
		v = 6
		goto a
	}
	goto az
a2:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 20
	er = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(O)))
	et = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(O)+16))
	aL = es
	P = et
	bR = ew
	bS = eu
	bT = ev
	goto a3
g:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aT
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aL
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = A
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 20
	goto v
a4:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	ad = eD
	goto a5
a6:
	eF = m.G0
	bU = eF - 16
	m.G0 = bU
	eG = *(*int32)(unsafe.Add(a, uint32(P+12)))
	A = bU
	aM = eG
	goto a7
a8:
	if aM != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if Q == 0 {
		goto b
	}
	eI = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+15)) = uint8(eI)
	if Q&3 != 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aN&31 != 26 {
		goto h
	}
	if aN&127002 == 53274 {
		goto h
	}
	if aN&131072 != 0 {
		goto bo
	}
	bV = 1610612736
bp:
	aO = bV
bq:
	aP = aO
	ae = Q
	bW = base.B2i32(aO&67108864 == 0)
	goto a9
h:
	eJ = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	aO = eJ
	goto bq
bo:
	bV = 1879048193
	goto bp
ba:
	if bW != 0 {
		ag = aP
		bY = ae
		goto bf
	}
	af = ae + 12
	R = A + 15
	goto bb
bc:
	m.StepsLeft = b - 1
	eM = Fn9319(m, af, 4872, R)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		aR = af
		aS = R
		aT = 0
		goto g
	}
	aQ = eM
	goto bd
bg:
	ah = bY
	goto bh
bi:
	m.StepsLeft = b - 1
	eR = Fn9227(m, ag, 4873, ah)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	eS = m.G1
	if eS == bZ {
		aR = ag
		aS = ah
		aT = bZ
		goto g
	}
	goto bj
bk:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(A)+15)))
	if eU != 1 {
		goto b
	}
	goto bl
bm:
	m.StepsLeft = b - 1
	eW = Fn10520(m, aL, P)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		aR = b0
		aS = b1
		aT = 2
		goto g
	}
	goto b
bn:
	m.G0 = A + 16
	goto v
aA:
	if c&3 != 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&31 != 26 {
		goto i
	}
	if ai&127002 == 53274 {
		goto i
	}
	if x&268435456 != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai & -131078
	m.StepsLeft = b
	return
i:
	aU = c + 8
	fa = *(*int32)(unsafe.Add(a, uint32(aU)))
	b2 = y | fa&1677197312
	*(*int32)(unsafe.Add(a, uint32(aU))) = b2
	b3 = aU
	b4 = b2
	goto aB
br:
	*(*int32)(unsafe.Add(a, uint32(c))) = ai | 131072
	m.StepsLeft = b
	return
Q:
	m.StepsLeft = b
	return
R:
	m.StepsLeft = b - 1
	Fn10662(m, aj, ak)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		o = aj
		p = ak
		q = aV
		r = aW
		s = aX
		t = aY
		u = aZ
		v = 7
		goto a
	}
	goto l
	goto l
}
func Fn10744(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cl, cm, cn, co, cp, t, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var d, c, bc, u, v, aL, bd, s, e, cz, cA, cB, cC, cD, cE, cF int32
	var f, cG, cH, be, cI, af, F, cJ, ag, cK, bf, N, cL, cM, cN, cO int32
	var cP, ah, cQ, cR, cS, cT, ai, bg, bh, bi, cU, cV, cW, cX, cY, cZ int32
	var c0, bj, c1, c2, aM, bk, bl, bm, bn, bo, c3, aj, c4, bp, ak, bq int32
	var al, c5, br, c6, bs, bt, bu, bv, bw, c7, aN, aO, c8, bx, aP, c9 int32
	var da, db, dc, dd, de, df, dg, am, dh, di, dj, dk, by, dl, bz, dm int32
	var O, P, dn, bA, do, dp, bB, dq, g, dr, ds, aQ, an, dt, du, dv int32
	var aR, ao, dw, Q, dx, dy, dz, dA, dB, R, dC, dD, dE, dF, dG, h int32
	var aS, S, bC, bD, dH, dI, dJ, dK, dL, dM, dN, ap, dO, dP, bE, I int32
	var T, dQ, dR, bF, bG, bH, U, aq, dS, aT, bI, dT, bJ, dU, dV, dW int32
	var bK, dX, bL, dY, ar, as, dZ, d0, bM, d1, aU, d2, d3, bN, V, at int32
	var au, d4, d5, d6, aV, aW, aX, aY, d7, d8, d9, ea, eb, ec, W, ed int32
	var ee, ef, bO, eg, X, eh, ei, bP, av, aw, i, ej, ek, A, ax, el int32
	var bQ, bR, aZ, em, a0, en, eo, ep, eq, er, bS, es, et, bT, bU, eu int32
	var ev, ew, ex, ey, ez, eA, bV, eB, eC, bW, eD, ay, az, eE, eF, bX int32
	var aA, eG, bY, eH, eI, bZ, a1, eJ, eK, eL, eM, eN, eO, eP, b0, eQ int32
	var eR, eS, b1, eT, w, eU, eV, b2, eW, eX, b3, J, aB, eY, a2, eZ int32
	var aC, Y, Z, e0, e1, e2, aD, e3, e4, b4, K, aE, aF, aG, b5, e5 int32
	var b6, aa, aH, B, C, D, e6, b7, e7, ab, aI, e8, ac, b8, b9, a3 int32
	var e9, fa, fb, ca, G, L, fc, fd, aJ, fe, ff, fg, x, fh, cb, a4 int32
	var H, ad, fi, fj, fk, fl, fm, cc, ae, fn, fo, fp, fq, fr, fs, cd int32
	var ft, fu, aK, a5, fv, fw, fx, fy, fz, fA, fB, ce, fC, fD, cf, fE int32
	var fF, fG, fH, fI, fJ, fK, cg, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, a6, fV, fW, fX, a7, a8, a9, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var ch, f6, f7, f8, f9, ga, gb, gc, gd, ba, ge, gf, gg, gh, ci, gi int32
	var gj, E, gk, cj, gl, gm, bb, gn, ck, gp, j, k, l, n, o, p int32
	var q, r, gq, gr, gs, gt, gu, gv, y, gw, gx, gy int32
	_ = f6
	z = 0
	cl = m.G1
	if cl == 2 {
		goto t
	}
	d = l0
	c = l1
	bc = z
	u = z
	v = z
	aL = z
	bd = z
	s = z
	e = z
u:
	cz = m.G1
	if cz == 2 {
		goto v
	}
	f = z
w:
	cG = m.G1
	if cG == 0 {
		goto x
	}
	af = bc
	F = bd
y:
	cJ = m.G1
	if cJ == 0 {
		goto z
	}
	ag = af
A:
	cK = m.G1
	bf = 0
	if base.B2i32(cK == bf)|base.B2i32(f == bf) != 0 {
		goto B
	}
C:
	by = ag
D:
	dl = m.G1
	if dl == 0 {
		goto E
	}
	O = by
	P = aL
F:
	dn = m.G1
	if P != 0 {
		goto G
	}
	bA = 1
H:
	if bA != 0 {
		goto I
	}
	aR = O
	ao = P
J:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	X = aR
L:
	eh = m.G1
	if eh == 0 {
		goto M
	}
	bP = u
N:
	av = X
	aw = bP
	i = ao
c:
	ej = m.G1
	if ej == 0 {
		goto O
	}
	A = av
	ax = aw
P:
	el = m.G1
	if el == 0 {
		goto Q
	}
	aZ = ax
R:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	w = v
T:
	eU = m.G1
	if eU == 0 {
		goto U
	}
	J = aZ
	aB = s
V:
	eY = m.G1
	if eY == 0 {
		goto W
	}
	aC = w
	Y = aB
	Z = e
X:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	aD = aC
Z:
	e3 = m.G1
	if e3 == 0 {
		goto aa
	}
	b4 = J
ab:
	K = b4
	aE = aD
	aF = Y
	aG = Z
d:
	if K != 0 {
		goto ac
	}
	b5 = A
ad:
	e5 = m.G1
	if e5 != 0 {
		goto ae
	}
	b6 = b5
af:
	aa = b6
	aH = K
	B = aE
	C = aF
	D = aG
e:
	e6 = m.G1
	if e6 == 0 {
		goto ag
	}
	ab = aa
	aI = aH
ah:
	e8 = m.G1
	if e8 == 0 {
		goto ai
	}
	a3 = aI
aj:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(f == 6) != 0 {
		goto ak
	}
	ca = c
al:
	G = ca
	L = a3
b:
	fc = m.G1
	if fc == 0 {
		goto am
	}
	aJ = ab
an:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(f == 7) != 0 {
		goto ao
	}
	x = aJ
ap:
	fh = m.G1
	if fh == 0 {
		goto aq
	}
	H = G
	ad = L
ar:
	fi = m.G1
	if fi == 0 {
		goto as
	}
at:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 8) != 0 {
		goto au
	}
av:
	fl = m.G1
	if fl == 0 {
		goto aw
	}
	cc = H
ax:
	ae = cc
i:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 9) != 0 {
		goto ay
	}
az:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 10) != 0 {
		goto aA
	}
aB:
	ci = x
aC:
	gi = m.G1
	if gi == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 36
	cp = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = cq
	c = cy
	bc = cr
	u = cs
	v = ct
	aL = cu
	bd = cv
	s = cw
	e = cx
	goto u
a:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = r
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = q
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 36
	m.StepsLeft = b
	return 0
v:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	f = cF
	goto w
x:
	cH = m.G0
	be = cH - 16
	m.G0 = be
	cI = *(*int32)(unsafe.Add(a, _consts[70]))
	af = cI
	F = be
	goto y
z:
	if af != 0 {
		by = af
		goto D
	}
	ag = F + 8
	goto A
B:
	N = 0
	cL = m.G1
	if cL == 2 {
		goto aE
	}
	ai = ag
	bg = N
	bh = N
	bi = N
aF:
	cU = m.G1
	if cU == 2 {
		goto aG
	}
	bj = N
aH:
	c1 = m.G1
	if c1 == 0 {
		goto aI
	}
	bp = N
	ak = bg
	bq = bh
	al = bi
aJ:
	c5 = m.G1
	if c5 == 0 {
		goto aK
	}
	aO = bq
aL:
	c8 = m.G1
	bx = 0
	if base.B2i32(c8 == bx)|base.B2i32(bj == bx) != 0 {
		goto aM
	}
j:
	da = m.G1
	if da == 0 {
		goto aN
	}
k:
	dk = m.G1
	if dk == 1 {
		j = c
		k = ag
		l = u
		n = v
		o = aL
		p = s
		q = e
		r = 0
		goto a
	}
	goto C
aE:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	cR = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = cQ
	bg = cT
	bh = cR
	bi = cS
	goto aF
aO:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aP
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ak
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 16
	goto k
aG:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	bj = c0
	goto aH
aI:
	c2 = m.G0
	aM = c2 - 16
	m.G0 = aM
	bk = *(*int32)(unsafe.Add(a, _consts[69]))
	bl = *(*int32)(unsafe.Add(a, _consts[70]))
	if bl != 0 {
		aj = bl
		goto l
	}
	m.StepsLeft = b - 1
	bm = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bm
	bn = 0
	bo = *(*int32)(unsafe.Add(a, uint32(bm+28)))
	if bo == bn {
		aj = bn
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	aj = c3
l:
	c4 = *(*int32)(unsafe.Add(a, uint32(bk+44)))
	bp = base.B2i32(aj != c4)
	ak = aM
	bq = aj
	al = bk
	goto aJ
aK:
	if bp == 0 {
		goto aP
	}
	bt = *(*int32)(unsafe.Add(a, _consts[70]))
	if bt != 0 {
		aN = bt
		goto m
	}
	m.StepsLeft = b - 1
	bu = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bu
	bv = 0
	bw = *(*int32)(unsafe.Add(a, uint32(bu+28)))
	if bw == bv {
		aN = bv
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	aN = c7
m:
	aO = aN
	goto aL
aP:
	br = al + 48
	c6 = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs
	goto j
aM:
	aP = 0
	m.StepsLeft = b - 1
	Fn11339(m, aO, al, aP, aP, ai)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aO
	}
	goto j
aN:
	m.G0 = ak + 16
	goto k
E:
	bz = c + 72
	dm = *(*int32)(unsafe.Add(a, uint32(bz)))
	O = bz
	P = dm
	goto F
G:
	bA = dn
	goto H
I:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 1) != 0 {
		goto aQ
	}
	g = P
aR:
	dr = m.G1
	if dr == 0 {
		goto aS
	}
	an = O
aT:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 2) != 0 {
		goto aU
	}
aV:
	dv = m.G1
	if dv == 0 {
		av = an
		aw = u
		i = g
		goto c
	}
	aR = an
	ao = g
	goto J
aQ:
	m.StepsLeft = b - 1
	dp = Fn11417(m)
	a = m.M
	b = m.StepsLeft
	bB = 1
	dq = m.G1
	if dq == bB {
		j = c
		k = O
		l = u
		n = v
		o = P
		p = s
		q = e
		r = bB
		goto a
	}
	g = dp
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(O))) = g
	ds = base.B2i32(g == 0)
	if g == 0 {
		av = ds
		aw = u
		i = g
		goto c
	}
	aQ = g & 3
	if aQ != 0 {
		av = aQ
		aw = u
		i = g
		goto c
	}
	an = aQ
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5526(m, c, g)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		j = c
		k = an
		l = u
		n = v
		o = g
		p = s
		q = e
		r = 2
		goto a
	}
	goto aV
K:
	Q = 0
	dx = m.G1
	if dx == 2 {
		goto aW
	}
	h = ao
	aS = d
	S = Q
	bC = Q
	bD = Q
aX:
	dH = m.G1
	if dH == 2 {
		goto aY
	}
	ap = Q
aZ:
	dO = m.G1
	if dO == 0 {
		goto a0
	}
	I = bC
	T = bD
a1:
	dQ = m.G1
	if dQ == 0 {
		goto a2
	}
	bH = Q
	U = S
	aq = I
a3:
	dS = m.G1
	if dS == 0 {
		goto a4
	}
a5:
	dT = m.G1
	bJ = 0
	if base.B2i32(dT == bJ)|base.B2i32(ap == bJ) != 0 {
		goto a6
	}
a7:
	dV = m.G1
	if dV == 0 {
		goto a8
	}
a9:
	dW = m.G1
	if dW == 0 {
		goto ba
	}
	ar = h
	as = aq
bb:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(ap == 1) != 0 {
		goto bc
	}
	aU = ar
bd:
	d2 = m.G1
	if d2 == 0 {
		goto be
	}
	V = aU
	at = U
	au = as
f:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(ap == 2) != 0 {
		goto bf
	}
bg:
	d6 = m.G1
	if d6 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eg = m.G1
	if eg == 1 {
		j = c
		k = aR
		l = u
		n = v
		o = ao
		p = s
		q = e
		r = 3
		goto a
	}
	X = bO
	goto L
aW:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 20
	dB = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(R)))
	dD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(R)+16))
	h = dC
	aS = dD
	S = dG
	bC = dE
	bD = dF
	goto aX
g:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aY
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aV
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = aW
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 20
	bO = 0
	goto n
aY:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	ap = dN
	goto aZ
a0:
	dP = m.G0
	bE = dP - 16
	m.G0 = bE
	I = base.B2i32(h == 0)
	T = bE
	goto a1
a2:
	if I != 0 {
		V = h
		at = S
		au = I
		goto f
	}
	if h&3 != 0 {
		V = h
		at = S
		au = I
		goto f
	}
	dR = *(*int32)(unsafe.Add(a, uint32(h)))
	if dR&31 != 12 {
		V = h
		at = S
		au = I
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bG = bF & -2
	bH = bG
	U = bF
	aq = bG
	goto a3
a4:
	aT = bH
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT == 19482900 {
		goto a9
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aT+52)))
	if bI != 0 {
		aT = bI
		goto bi
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn4999(m, aq, 19482900)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		aV = h
		aW = U
		aX = aq
		aY = 0
		goto g
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	bK = h + 20
	if U&1 != 0 {
		goto bj
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = dX
bk:
	dY = *(*int32)(unsafe.Add(a, uint32(bL)))
	ar = T + 12
	as = dY
	goto bb
bj:
	bL = bK
	goto bk
bc:
	m.StepsLeft = b - 1
	d0 = Fn9298(m, as, aS, ar)
	a = m.M
	b = m.StepsLeft
	bM = 1
	d1 = m.G1
	if d1 == bM {
		aV = ar
		aW = U
		aX = as
		aY = bM
		goto g
	}
	aU = d0
	goto bd
be:
	d3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	m.G0 = T + 16
	if aU != 0 {
		goto bl
	}
	bN = 10
bm:
	bO = bN
	goto n
bl:
	bN = d3
	goto bm
bf:
	m.StepsLeft = b - 1
	Fn5000(m, V, 16834372)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		aV = V
		aW = at
		aX = au
		aY = 2
		goto g
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ei = base.B2i32(X != 10)
	if X != 10 {
		ci = X
		goto aC
	}
	bP = ei
	goto N
O:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	A = d + 16
	ax = base.B2i32(ek&1 == 0)
	goto P
Q:
	if ax != 0 {
		aa = A
		aH = ax
		B = v
		C = s
		D = e
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d+96)))
	bR = base.B2i32(bQ == 0)
	if bQ == 0 {
		aa = A
		aH = bR
		B = v
		C = s
		D = e
		goto e
	}
	aZ = bR
	goto R
S:
	a0 = 0
	en = m.G1
	if en == 2 {
		goto bn
	}
	bT = a0
	bU = a0
bo:
	eu = m.G1
	if eu == 2 {
		goto bp
	}
	bV = a0
bq:
	eB = m.G1
	if eB == 0 {
		goto br
	}
	ay = bT
	az = bU
bs:
	eE = m.G1
	if eE == 0 {
		goto bt
	}
	aA = ay
bu:
	eG = m.G1
	bY = 0
	if base.B2i32(eG == bY)|base.B2i32(bV == bY) != 0 {
		goto bv
	}
	bZ = aA
bw:
	a1 = bZ
o:
	eJ = m.G1
	if eJ == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eT = m.G1
	if eT == 1 {
		j = c
		k = A
		l = aZ
		n = v
		o = i
		p = s
		q = e
		r = 4
		goto a
	}
	w = b1
	goto T
bn:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 8
	er = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(bS)))
	et = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bT = es
	bU = et
	goto bo
by:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = 0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aA
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = az
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 8
	b1 = 0
	goto p
bp:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bV = eA
	goto bq
br:
	eC = m.G0
	bW = eC - 16
	m.G0 = bW
	eD = *(*int32)(unsafe.Add(a, _consts[94]))
	ay = eD
	az = bW
	goto bs
bt:
	if ay == 0 {
		goto bz
	}
	eF = *(*int32)(unsafe.Add(a, _consts[95]))
	if eF == 0 {
		a1 = ay
		goto o
	}
	m.StepsLeft = b - 1
	bX = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bX
	aA = bX
	goto bu
bz:
	a1 = 20100480
	goto o
bv:
	m.StepsLeft = b - 1
	eH = Fn11049(m, aA)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		goto by
	}
	bZ = eH
	goto bw
bx:
	m.G0 = az + 16
	b1 = a1
	goto p
U:
	if w == 0 {
		goto q
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(w+72))))
	if eV != 0 {
		goto q
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(w+73))))
	eW = base.B2i32(b2 != 1)
	if b2 != 1 {
		aa = A
		aH = eW
		B = w
		C = s
		D = e
		goto e
	}
q:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	b3 = 0
	J = b3
	aB = base.B2i32(eX&1 == b3)
	goto V
W:
	if aB != 0 {
		K = J
		aE = w
		aF = aB
		aG = e
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if a2 == 0 {
		K = J
		aE = w
		aF = a2
		aG = e
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	aC = eZ
	Y = a2
	Z = F + 12
	goto X
Y:
	m.StepsLeft = b - 1
	e1 = Fn9298(m, Y, aC, Z)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		j = c
		k = A
		l = J
		n = aC
		o = i
		p = Y
		q = Z
		r = 5
		goto a
	}
	aD = e1
	goto Z
aa:
	if aD == 0 {
		K = J
		aE = aD
		aF = Y
		aG = Z
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	b4 = e4
	goto ab
ac:
	b5 = K
	goto ad
ae:
	b6 = A
	goto af
ag:
	b7 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	e7 = *(*int32)(unsafe.Add(a, uint32(b7)))
	ab = b7
	aI = base.B2i32(e7&31 != 28)
	goto ah
ai:
	if aI != 0 {
		G = c
		L = aI
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if ac == 0 {
		G = c
		L = ac
		goto b
	}
	if ac&3 != 0 {
		G = c
		L = ac
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b9 = base.B2i32(b8&8223 != 8195)
	if b8&8223 != 8195 {
		G = c
		L = b9
		goto b
	}
	a3 = b9
	goto aj
ak:
	m.StepsLeft = b - 1
	fa = Fn10744(m, ab, c)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		j = c
		k = ab
		l = a3
		n = B
		o = i
		p = C
		q = D
		r = 6
		goto a
	}
	ca = fa
	goto al
am:
	fd = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aJ = fd
	goto an
ao:
	m.StepsLeft = b - 1
	ff = Fn4320(m, aJ, G)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		j = G
		k = aJ
		l = L
		n = B
		o = i
		p = C
		q = D
		r = 7
		goto a
	}
	x = ff
	goto ap
aq:
	cb = -64
	a4 = *(*int32)(unsafe.Add(a, uint32(d-cb)))
	*(*int32)(unsafe.Add(a, uint32(x-cb))) = a4
	H = a4
	ad = base.B2i32(a4 == 0)
	goto ar
as:
	if ad != 0 {
		ae = H
		goto i
	}
	if H&3 != 0 {
		ae = H
		goto i
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn5526(m, x, H)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		j = H
		k = x
		l = ad
		n = B
		o = i
		p = C
		q = D
		r = 8
		goto a
	}
	goto av
aw:
	fm = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	cc = fm
	goto ax
ay:
	fo = m.G1
	if fo == 2 {
		goto bA
	}
	aK = ae
	a5 = x
bB:
	fv = m.G1
	if fv == 2 {
		goto bC
	}
	ce = 0
bD:
	fC = m.G1
	if fC == 0 {
		goto bE
	}
bF:
	fD = m.G1
	cf = 0
	if base.B2i32(fD == cf)|base.B2i32(ce == cf) != 0 {
		goto bG
	}
h:
	fO = m.G1
	if fO == 1 {
		j = ae
		k = x
		l = ad
		n = B
		o = i
		p = C
		q = D
		r = 9
		goto a
	}
	goto az
bA:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 8
	fs = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(cd)))
	fu = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	aK = ft
	a5 = fu
	goto bB
bH:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = 0
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aK
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = a5
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 8
	goto h
bC:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	ce = fB
	goto bD
bE:
	switch aK {
	case 0, 10:
		goto h
	default:
	}
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn4282(m, aK, a5)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto bH
	}
	goto h
aA:
	fQ = m.G1
	if fQ == 2 {
		goto bI
	}
	a7 = i
	a8 = d
	a9 = x
bJ:
	fY = m.G1
	fZ = m.G1
	if fZ == 2 {
		goto bK
	}
	ch = 0
bL:
	if base.B2i32(fY == 0)|base.B2i32(ch == 0) != 0 {
		goto bM
	}
r:
	gh = m.G1
	if gh == 1 {
		j = ae
		k = x
		l = ad
		n = B
		o = i
		p = C
		q = D
		r = 10
		goto a
	}
	goto aB
bI:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 12
	fU = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(a6)))
	fW = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	a7 = fV
	a8 = fW
	a9 = fX
	goto bJ
bN:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = 0
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a7
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a9
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 12
	goto r
bK:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	ch = f5
	goto bL
bM:
	m.StepsLeft = b - 1
	f6 = Fn11420(m, a7, a8, a9)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		goto bN
	}
	goto r
aD:
	gj = *(*int32)(unsafe.Add(a, _consts[70]))
	if gj == 0 {
		goto bO
	}
bP:
	m.G0 = F + 16
	m.StepsLeft = b
	return ci
bO:
	E = *(*int32)(unsafe.Add(a, _consts[69]))
	gk = *(*int32)(unsafe.Add(a, uint32(E+184)))
	cj = *(*int32)(unsafe.Add(a, uint32(E+44)))
	if gk != cj {
		goto s
	}
	gl = *(*int32)(unsafe.Add(a, uint32(E+188)))
	gm = *(*int32)(unsafe.Add(a, uint32(E+48)))
	if gl != gm {
		goto s
	}
	m.StepsLeft = b - 1
	Fn9966(m, E, cj)
	a = m.M
	b = m.StepsLeft
s:
	bb = E + 48
	gn = *(*int32)(unsafe.Add(a, uint32(bb)))
	ck = gn - 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ck
	*(*int32)(unsafe.Add(a, uint32(F+8))) = ck
	gp = *(*int32)(unsafe.Add(a, uint32(bb)))
	if gp == 0 {
		goto bQ
	}
bR:
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(E+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, E+40)
	a = m.M
	b = m.StepsLeft
	goto bR
}
func Fn10861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bB, bC, bD, bE, bF, e, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, P, aq, j, aI, aJ, aK, aL, aM, aN, aO, bQ, bR, bS, bT, bU int32
	var bV, bW, t, bX, aP, aQ, aR, J, bY, ar, d, as, aS, Q, aT, p int32
	var bZ, aU, b0, b1, aV, at, q, b2, aW, b3, K, R, b4, aX, au, b5 int32
	var b6, b7, b8, b9, S, ca, cb, cc, cd, av, T, aY, aZ, ce, cf, cg int32
	var ch, ci, cj, ck, a0, cl, cm, aw, ax, U, cn, a1, co, cp, a2, cq int32
	var cr, a3, cs, ct, cu, cv, cw, cx, V, cy, cz, cA, a4, cB, c, cC int32
	var cD, a5, u, W, cE, a6, a7, a8, cF, r, cG, a9, ba, bb, X, ay int32
	var cH, cI, bc, cJ, bd, s, f, g, cK, cL, Y, cM, cN, cO, k, cP int32
	var cQ, Z, be, cR, bf, w, x, v, cS, cT, L, bg, bh, cU, aa, l int32
	var cV, az, aA, bi, bj, aB, y, cW, aC, cX, cY, cZ, c0, c1, bk, c2 int32
	var c3, bl, bm, c4, c5, c6, c7, c8, c9, da, bn, db, dc, bo, dd, ab int32
	var ac, de, df, bp, ad, dg, bq, dh, di, br, aD, dj, dk, dl, dm, dn int32
	var do, dp, bs, dq, dr, ds, bt, dt, n, du, dv, bu, dw, bv, z, ae int32
	var dx, af, dy, dz, ag, N, O, dA, dB, dC, ah, dD, dE, bw, ai, aj int32
	var A, ak, bx, dF, by, aE, al, aF, am, an, dG, bz, dH, ao, B, aG int32
	var dI, dJ, dK, ap, dL, aH, bA, dM, h, dN, C, D, E, F, G, H int32
	var I, dO, dP, dQ, dR, dS, dT, i, dU, dV, dW int32
	o = 0
	bB = m.G1
	if bB == 2 {
		goto k
	}
	P = l0
	aq = l1
	j = l2
	aI = o
	aJ = o
	aK = o
	aL = o
	aM = o
	aN = o
	aO = o
l:
	bQ = m.G1
	if bQ == 2 {
		goto m
	}
	t = o
n:
	bX = m.G1
	if bX == 0 {
		goto o
	}
	aR = aJ
	J = aN
p:
	bY = m.G1
	if bY == 0 {
		goto q
	}
	ar = aO
r:
	d = aq
	as = aI
	aS = aR
	Q = aK
	aT = aL
	p = aM
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	at = aS
	q = aT
u:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	K = as
	R = at
w:
	b4 = m.G1
	aX = 0
	if base.B2i32(b4 == aX)|base.B2i32(t == aX) != 0 {
		goto x
	}
	c = R
y:
	cC = m.G1
	if cC == 0 {
		goto z
	}
	u = K
	W = Q
A:
	cE = m.G1
	if cE == 0 {
		goto B
	}
	X = u
	ay = W
C:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(t == 1) != 0 {
		goto D
	}
	bd = c
E:
	s = X
	f = bd
	g = ay
b:
	cK = m.G1
	if cK == 0 {
		goto F
	}
	Y = s
G:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(t == 2) != 0 {
		goto H
	}
	k = f
I:
	cP = m.G1
	if cP == 0 {
		goto J
	}
	w = Y
	x = k
	v = g
d:
	cS = m.G1
	if cS == 0 {
		goto K
	}
	aa = w
	l = x
L:
	cV = m.G1
	if cV == 0 {
		goto M
	}
	aB = aa
	y = v
N:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(t == 3) != 0 {
		goto O
	}
	n = aB
P:
	du = m.G1
	if du == 0 {
		goto Q
	}
	z = q
	ae = p
R:
	dx = m.G1
	if dx == 0 {
		goto S
	}
	ag = n
	N = y
	O = ae
T:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(t == 4) != 0 {
		goto U
	}
	ah = ag
V:
	dD = m.G1
	if dD == 0 {
		goto W
	}
	bw = z
X:
	ai = ah
	aj = N
	A = bw
	ak = O
e:
	if A != 0 {
		goto Y
	}
	bx = l + 16
Z:
	dF = m.G1
	if dF != 0 {
		goto aa
	}
	by = bx
ab:
	aE = ai
	al = aj
	aF = A
	am = ak
	an = by
f:
	dG = m.G1
	if dG == 0 {
		goto ac
	}
	ao = d
	B = an
	aG = aF
ad:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(t == 5) != 0 {
		goto ae
	}
	ap = ao
af:
	dL = m.G1
	if dL == 0 {
		goto ag
	}
ah:
	h = B
a:
	dN = m.G1
	if dN == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 40
	bF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = bG
	aq = bP
	j = bH
	aI = bI
	aJ = bJ
	aK = bK
	aL = bL
	aM = bM
	aN = bN
	aO = bO
	goto l
c:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = I
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ar
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 40
	m.StepsLeft = b
	return 0
m:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	t = bW
	goto n
o:
	aP = m.G0
	aQ = aP - 16
	m.G0 = aQ
	aR = aP
	J = aQ
	goto p
q:
	if aq != 0 {
		ar = base.B2i32(P == 2)
		goto r
	}
	h = 0
	goto a
t:
	aU = d + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	aV = base.B2i32(b1&15 == 11)
	if aV != 0 {
		at = aV
		q = aU
		goto u
	}
	h = d
	goto a
v:
	if ar != 0 {
		w = as
		x = at
		v = Q
		goto d
	}
	aW = d + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	K = aW
	R = b3
	goto w
x:
	au = 0
	b5 = m.G1
	if b5 == 2 {
		goto aj
	}
	av = P
	T = R
	aY = au
	aZ = au
ak:
	ce = m.G1
	if ce == 2 {
		goto al
	}
	a0 = au
am:
	cl = m.G1
	if cl == 0 {
		goto an
	}
	ax = aY
	U = aZ
ao:
	cn = m.G1
	a1 = 0
	if base.B2i32(cn == a1)|base.B2i32(a0 == a1) != 0 {
		goto ap
	}
	a2 = T
aq:
	cq = m.G1
	if cq == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cB = m.G1
	if cB == 1 {
		C = d
		D = K
		E = R
		F = Q
		G = q
		H = p
		I = 0
		goto c
	}
	c = a4
	goto y
aj:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	cb = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(S)+12))
	av = ca
	T = cb
	aY = cd
	aZ = cc
	goto ak
as:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(V))) = av
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ax
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 16
	a4 = 0
	goto g
al:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	a0 = ck
	goto am
an:
	cm = m.G0
	aw = cm - 16
	m.G0 = aw
	ax = aw + 12
	U = aw
	goto ao
ap:
	m.StepsLeft = b - 1
	co = Fn5893(m, av, T, ax)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto as
	}
	a2 = co
	goto aq
ar:
	cr = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.G0 = U + 16
	if a2 != 0 {
		goto at
	}
	a3 = 2
au:
	a4 = a3
	goto g
at:
	a3 = cr
	goto au
z:
	cD = base.B2i32(c == 2)
	if c == 2 {
		w = K
		x = c
		v = cD
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	u = a5
	W = base.B2i32(a5 == 0)
	goto A
B:
	if W != 0 {
		s = u
		f = c
		g = W
		goto b
	}
	a6 = u & 3
	if a6 != 0 {
		s = u
		f = c
		g = a6
		goto b
	}
	a7 = base.B2i32(j == 0)
	if j == 0 {
		s = u
		f = c
		g = a7
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	cF = base.B2i32(a8&31 != 3)
	if a8&31 != 3 {
		s = cF
		f = c
		g = a7
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	cG = base.B2i32(r == 0)
	if r == 0 {
		s = r
		f = c
		g = cG
		goto b
	}
	a9 = r & 3
	if a9 != 0 {
		s = r
		f = c
		g = a9
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	bb = base.B2i32(ba&31 != 28)
	if ba&31 != 28 {
		s = r
		f = c
		g = bb
		goto b
	}
	X = r
	ay = bb
	goto C
D:
	m.StepsLeft = b - 1
	cI = Fn10744(m, c, X)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cJ = m.G1
	if cJ == bc {
		C = d
		D = X
		E = c
		F = ay
		G = q
		H = p
		I = bc
		goto c
	}
	bd = cI
	goto E
F:
	cL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Y = cL
	goto G
H:
	m.StepsLeft = b - 1
	cN = Fn10800(m, f, Y, j, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		C = d
		D = Y
		E = f
		F = g
		G = q
		H = p
		I = 2
		goto c
	}
	k = cN
	goto I
J:
	cQ = base.B2i32(k == 0)
	if k == 0 {
		w = cQ
		x = k
		v = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	be = base.B2i32(Z == 0)
	if Z == 0 {
		w = Z
		x = k
		v = be
		goto d
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bf = cR&15 - 7
	switch bf {
	case 0, 4:
		w = bf
		x = k
		v = be
		goto d
	default:
		h = k
		goto a
	}
K:
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(cT+8)))
	if L == 0 {
		bh = *(*int32)(unsafe.Add(a, uint32(d+16)))
		cU = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+2)))
		aa = base.B2i32(cU&1 == 0)
		l = bh
		goto L
	}
	if j == 0 {
		h = L
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if bg == 0 {
		h = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	h = L
	goto a
M:
	if aa == 0 {
		goto av
	}
	bi = aa
	bj = v
aw:
	aE = bi
	al = bj
	aF = q
	am = p
	an = l + 16
	goto f
ax:
	aB = aA
	y = az
	goto N
av:
	az = l + 96
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA != 0 {
		goto ax
	}
	bi = aA
	bj = az
	goto aw
O:
	aC = 0
	cX = m.G1
	if cX == 2 {
		goto ay
	}
	bl = aC
	bm = aC
az:
	c4 = m.G1
	if c4 == 2 {
		goto aA
	}
	bn = aC
aB:
	db = m.G1
	if db == 0 {
		goto aC
	}
	ab = bl
	ac = bm
aD:
	de = m.G1
	if de == 0 {
		goto aE
	}
	ad = ab
aF:
	dg = m.G1
	bq = 0
	if base.B2i32(dg == bq)|base.B2i32(bn == bq) != 0 {
		goto aG
	}
	br = ad
aH:
	aD = br
h:
	dj = m.G1
	if dj == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dt = m.G1
	if dt == 1 {
		C = d
		D = aB
		E = l
		F = y
		G = q
		H = p
		I = 3
		goto c
	}
	n = bt
	goto P
ay:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bl = c2
	bm = c3
	goto az
aJ:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ad
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = ac
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 8
	bt = 0
	goto i
aA:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bn = da
	goto aB
aC:
	dc = m.G0
	bo = dc - 16
	m.G0 = bo
	dd = *(*int32)(unsafe.Add(a, _consts[94]))
	ab = dd
	ac = bo
	goto aD
aE:
	if ab == 0 {
		goto aK
	}
	df = *(*int32)(unsafe.Add(a, _consts[95]))
	if df == 0 {
		aD = ab
		goto h
	}
	m.StepsLeft = b - 1
	bp = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bp
	ad = bp
	goto aF
aK:
	aD = 20100480
	goto h
aG:
	m.StepsLeft = b - 1
	dh = Fn11049(m, ad)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aJ
	}
	br = dh
	goto aH
aI:
	m.G0 = ac + 16
	bt = aD
	goto i
Q:
	if n == 0 {
		goto j
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(n+72))))
	if dv != 0 {
		goto j
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(n+73))))
	if bu == 0 {
		aE = n
		al = y
		aF = bu
		am = p
		an = l + 16
		goto f
	}
j:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	bv = 0
	z = bv
	ae = base.B2i32(dw&1 == bv)
	goto R
S:
	if ae != 0 {
		ai = n
		aj = y
		A = z
		ak = ae
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	dy = base.B2i32(af == 0)
	if af == 0 {
		ai = n
		aj = af
		A = z
		ak = dy
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = dz
	N = af
	O = J + 12
	goto T
U:
	m.StepsLeft = b - 1
	dB = Fn9298(m, N, ag, O)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		C = d
		D = ag
		E = l
		F = N
		G = z
		H = O
		I = 4
		goto c
	}
	ah = dB
	goto V
W:
	if ah == 0 {
		ai = ah
		aj = N
		A = z
		ak = O
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bw = dE
	goto X
Y:
	bx = A
	goto Z
aa:
	by = l
	goto ab
ac:
	bz = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if bz != 0 {
		dH = *(*int32)(unsafe.Add(a, uint32(d+12)))
		ao = dH
		B = 0
		aG = bz
		goto ad
	}
	h = 0
	goto a
ae:
	m.StepsLeft = b - 1
	dJ = Fn10800(m, aG, ao, j, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		C = ao
		D = aE
		E = B
		F = al
		G = aG
		H = am
		I = 5
		goto c
	}
	ap = dJ
	goto af
ag:
	if ap == 0 {
		h = B
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	if aH == 0 {
		h = B
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	dM = base.B2i32(bA&15 != 7)
	if bA&15 != 7 {
		d = ap
		as = dM
		aS = B
		Q = al
		aT = aH
		p = am
		goto s
	}
	goto ah
ai:
	m.G0 = J + 16
	m.StepsLeft = b
	return h
}
func Fn11112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aM, aN, aO, aP, aQ, d, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, i, g, c, U, V, W, X, Y, Z, aa, a1, a2, a3, a4, a5 int32
	var a6, a7, q, a8, a9, A, ba, ab, ac, ad, ae, bb, B, bc, af, bd int32
	var be, bf, C, bg, r, s, t, u, v, n, o, j, bh, ag, bi, bj int32
	var p, bk, bl, w, bm, ah, D, ai, bn, x, bo, y, aj, ak, bp, al int32
	var am, E, an, ao, F, G, h, ap, H, k, bq, br, bs, bt, I, aq int32
	var ar, l, as, at, J, au, K, av, L, aw, N, ax, ay, bu, az, bv int32
	var bw, aA, aB, aC, bx, aD, by, bz, bA, bB, bC, bD, bE, aE, bF, bG int32
	var bH, bI, bJ, bK, bL, aF, bM, bN, aG, aH, O, bO, aI, aJ, bP, bQ int32
	var bR, bS, bT, bU, bV, aK, bW, bX, bY, bZ, b0, b1, b2, P, Q, R int32
	var S, T, b3, b4, b5, b6, b7, b8, e, b9, ca, cb int32
	var aL, z int64
	f = 0
	aM = m.G1
	if aM == 2 {
		goto c
	}
	i = l0
	g = l1
	c = l2
	U = f
	V = f
	W = f
	X = f
	Y = f
	Z = f
	aa = f
d:
	a1 = m.G1
	if a1 == 2 {
		goto e
	}
	q = f
f:
	a8 = m.G1
	if a8 == 0 {
		goto g
	}
	s = U
	t = V
	u = W
	v = X
	n = Y
	o = Z
	j = aa
h:
	bh = m.G1
	ag = 0
	if base.B2i32(bh == ag)|base.B2i32(q == ag) != 0 {
		goto i
	}
	p = v
j:
	bk = m.G1
	if bk != 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(bl)))
	if w&1 != 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w+12)))
	ah = bm
m:
	D = w
	ai = ah & 128
n:
	bn = m.G1
	if ai|bn == 0 {
		goto o
	}
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	aA = g
	aB = D
	aC = n
s:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(q == 2) != 0 {
		goto t
	}
u:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 40
	aQ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = aR
	g = a0
	c = aS
	U = aT
	V = aU
	W = aV
	X = aX
	Y = aW
	Z = aY
	aa = aZ
	goto d
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = T
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = j
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 40
	m.StepsLeft = b
	return 0
e:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	q = a7
	goto f
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	A = 8
	ba = *(*int32)(unsafe.Add(a, uint32(a9+A)))
	ab = *(*int32)(unsafe.Add(a, uint32(ba+A)))
	ac = 16
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac)))
	aL = *(*int64)(unsafe.Add(a, uint32(ad+ac)))
	ae = base.I32_wrap_i64(aL)
	if ae&1 == 0 {
		goto w
	}
	B = base.I32_wrap_i64(int64(uint64(aL)>>40)) & 255
x:
	bc = *(*int32)(unsafe.Add(a, uint32(ab+A)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(bf)))
	if C&1 != 0 {
		goto y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C+16)))
	r = bg
z:
	s = r
	t = B
	u = af
	v = bd - be<<2
	n = bc
	o = r + af
	j = B + r
	goto h
w:
	bb = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	B = bb
	goto x
y:
	r = int32(uint32(C)>>1) & 7
	goto z
i:
	m.StepsLeft = b - 1
	bi = Fn11126(m, i, c, n, v, j, o)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		P = g
		Q = s
		R = v
		S = n
		T = 0
		goto a
	}
	p = bi
	goto j
k:
	D = s
	ai = s
	goto n
l:
	ah = int32(uint32(w) >> 4)
	goto m
o:
	x = 4
	bo = *(*int32)(unsafe.Add(a, uint32(c+x)))
	y = 8
	aj = *(*int32)(unsafe.Add(a, uint32(bo+y)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+y)))
	bp = *(*int32)(unsafe.Add(a, uint32(ak+y)))
	al = 16
	am = *(*int32)(unsafe.Add(a, uint32(ak+al)))
	E = g + x
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	ao = *(*int32)(unsafe.Add(a, uint32(c+al)))
	F = 2
	G = an - ao<<(uint(F)%32)
	*(*int32)(unsafe.Add(a, uint32(E))) = G - x
	h = *(*int32)(unsafe.Add(a, uint32(i+y)))
	ap = 28
	H = h - ap
	k = G + o<<(uint(F)%32)
	bq = *(*int32)(unsafe.Add(a, uint32(am+x)))
	if uint32(H) <= uint32(k+bq<<(uint(F)%32)+ap) {
		aA = E
		aB = h
		aC = k
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(am)))
	bs = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(c+12)))
	I = u - t
	if I <= 0 {
		goto b
	}
	aq = I & 7
	if uint32(t-u) <= 4294967288 {
		goto A
	}
	au = 0
B:
	K = 2
	av = aq
	L = an + (au<<(uint(K)%32) + j<<(uint(K)%32) - ao<<(uint(K)%32))
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 2
	aw = av - 1
	if aw != 0 {
		av = aw
		L = L + 4
		goto C
	}
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	N = 8
	ax = k + N
	*(*int32)(unsafe.Add(a, uint32(ax))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(k+4))) = bs
	*(*int64)(unsafe.Add(a, uint32(h-N))) = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = br + p<<2
	ay = 12
	*(*int32)(unsafe.Add(a, uint32(h-ay))) = ax
	*(*int32)(unsafe.Add(a, uint32(h-20))) = bp
	*(*int32)(unsafe.Add(a, uint32(h-24))) = k + ay
	*(*int32)(unsafe.Add(a, uint32(h-16))) = bt
	*(*int32)(unsafe.Add(a, uint32(i+N))) = H
	m.StepsLeft = b
	return 10
A:
	ar = 0
	l = G + j<<2
	as = ar
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 8589934594
	*(*int64)(unsafe.Add(a, uint32(l))) = z
	*(*int64)(unsafe.Add(a, uint32(l+24))) = z
	*(*int64)(unsafe.Add(a, uint32(l+16))) = z
	at = 8
	*(*int64)(unsafe.Add(a, uint32(l+at))) = z
	J = as - at
	if ar-I&2147483640 != J {
		l = l + 32
		as = J
		goto D
	}
	if aq == 0 {
		goto b
	}
	au = 0 - J
	goto B
p:
	m.StepsLeft = b - 1
	Fn11127(m, i, g, c, p, j, o)
	a = m.M
	b = m.StepsLeft
	az = 1
	bv = m.G1
	if bv == az {
		P = g
		Q = D
		R = p
		S = n
		T = az
		goto a
	}
	goto q
r:
	m.StepsLeft = b
	return 10
t:
	aD = 0
	by = m.G1
	if by == 2 {
		goto E
	}
	aE = aD
F:
	bF = m.G1
	if bF == 2 {
		goto G
	}
	aF = aD
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	O = aE
J:
	bO = m.G1
	aI = 0
	if base.B2i32(bO == aI)|base.B2i32(aF == aI) != 0 {
		goto K
	}
L:
	bQ = m.G1
	if bQ == 0 {
		goto M
	}
N:
	b1 = m.G1
	if b1 == 1 {
		P = aA
		Q = aB
		R = p
		S = aC
		T = 2
		goto a
	}
	goto u
E:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aE = bE
	goto F
O:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + aK
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = O
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + aK
	goto N
G:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aF = bL
	goto H
I:
	bN = m.G0
	aG = bN - 16
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aH
	O = aH
	goto J
K:
	aJ = 1
	m.StepsLeft = b - 1
	Fn10695(m, O, aJ)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == aJ {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cs, ct, cu, cv, cw, k, cx, cy, cz, cA, cB, cC, cD, cE, g int32
	var y, f, I, bo, J, bp, h, cF, cG, cH, cI, cJ, cK, cL, i, cM int32
	var cN, bq, B, j, cO, cP, br, bs, aG, R, l, cQ, S, aH, aI, cR int32
	var bt, cS, cT, bu, cU, bv, bw, cV, bx, T, C, U, cW, cX, K, cY int32
	var by, cZ, c0, c1, c2, c3, aJ, c4, c5, c6, aK, aL, bz, c7, c8, c9 int32
	var da, db, dc, dd, bA, de, df, D, aM, V, dg, bB, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, aN, dq, dr, ds, bC, bD, dt, aO, du, W, aP int32
	var dv, bE, bF, aQ, L, dw, bG, dx, aR, aS, aT, aU, X, d, dy, Y int32
	var dz, dA, dB, dC, dD, aV, dE, dF, dG, n, N, bH, dH, dI, dJ, dK int32
	var dL, dM, dN, aW, dO, E, dP, dQ, bI, bJ, bK, Z, aa, dR, aX, bL int32
	var dS, bM, dT, dU, dV, bN, dW, bO, dX, dY, ab, ac, dZ, bP, d0, d1 int32
	var bQ, bR, bS, d2, d3, d4, d5, d6, d7, aY, d8, d9, ea, bT, eb, e int32
	var ec, O, ad, ed, ee, ef, ae, eg, z, aZ, a0, af, o, bU, a1, eh int32
	var ei, ag, bV, a2, bW, bX, bY, bZ, a3, a4, ej, ek, ah, a5, ai, c int32
	var el, aj, F, em, b0, en, eo, ep, eq, er, a6, es, et, eu, ak, a7 int32
	var a8, ev, ew, ex, ey, ez, eA, eB, eC, b1, eD, eE, b2, eF, eG, eH int32
	var eI, eJ, eK, eL, a9, eM, eN, eO, b3, eP, b4, eQ, ba, al, eR, bb int32
	var bc, eS, bd, be, bf, eT, G, eU, eV, eW, eX, eY, am, eZ, e0, e1 int32
	var e2, b5, b6, b7, b8, e3, e4, e5, e6, e7, e8, e9, b9, fa, H, P int32
	var fb, ca, A, an, ao, bg, fc, fd, fe, cb, cc, cd, ce, ff, fg, bh int32
	var bi, bj, cf, cg, ch, fh, fi, ci, ap, bk, bl, bm, cj, fj, fk, ck int32
	var fl, fm, fn, fo, fp, fq, fr, aq, fs, ft, fu, fv, bn, ar, as, fw int32
	var fx, at, fy, cl, fz, fA, fB, fC, fD, fE, fF, Q, fG, fH, fI, fJ int32
	var fK, fL, fM, cm, fN, cn, co, cp, fO, fP, cq, fQ, fR, fS, fT, fU int32
	var fV, fW, fX, cr, fY, fZ, f0, f1, f2, f3, au, av, aw, ax, ay, az int32
	var f4, aA, aB, aC, aD, aE, aF, f5, f6, f7, p, q, r, s, t, u int32
	var v, f8, f9, ga, gb, gc, gd, w, ge, gf, gg int32
	x = 0
	cs = m.G1
	if cs == 2 {
		goto n
	}
	g = l0
	y = l1
	f = l2
	I = x
	bo = x
	J = x
	bp = x
	h = x
o:
	cF = m.G1
	if cF == 2 {
		goto p
	}
	i = x
q:
	cM = m.G1
	if cM == 0 {
		goto r
	}
	B = bo
	j = bp
s:
	cO = m.G1
	if cO == 0 {
		goto t
	}
	aG = I
	R = B
	l = J
u:
	cQ = m.G1
	if cQ == 0 {
		goto v
	}
	aI = aG
w:
	cR = m.G1
	bt = 0
	if base.B2i32(cR == bt)|base.B2i32(i == bt) != 0 {
		goto x
	}
y:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	bu = aI
A:
	cU = m.G1
	if cU == 0 {
		goto B
	}
	T = y
	C = bu
	U = R
C:
	cW = m.G1
	if cW == 0 {
		goto D
	}
	K = T
E:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	aO = g
G:
	du = m.G1
	if du == 0 {
		au = aO
		av = K
		aw = C
		ax = U
		ay = l
		az = h
		goto d
	}
	W = aO
	aP = K
H:
	dv = m.G1
	if dv == 0 {
		goto I
	}
	aU = aP
	X = C
	d = U
J:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
	e = h
L:
	ec = m.G1
	if ec == 0 {
		goto M
	}
	O = W
	ad = aU
N:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(i == 3) != 0 {
		goto O
	}
	ae = ad
P:
	eg = m.G1
	if eg == 0 {
		goto Q
	}
	ah = O
	a5 = ae
	ai = X
	c = l
R:
	el = m.G1
	if el == 0 {
		goto S
	}
	aj = ah
	F = a5
T:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(i == 4) != 0 {
		goto U
	}
	b4 = aj
V:
	eQ = m.G1
	if eQ == 0 {
		goto W
	}
	be = b4
	bf = ai
X:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(i == 5) != 0 {
		goto Y
	}
Z:
	bn = be
	ar = F
	as = bf
g:
	fw = m.G1
	if fw == 0 {
		goto aa
	}
	at = bn
ab:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(i == 6) != 0 {
		goto ac
	}
ad:
	au = at
	av = ar
	aw = as
	ax = d
	ay = c
	az = e
d:
	f4 = m.G1
	if f4 == 0 {
		goto ae
	}
	aA = au
	aB = av
	aC = aw
	aD = ax
	aE = ay
	aF = az
e:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(i == 7) != 0 {
		goto af
	}
ag:
	f7 = m.G1
	if f7 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 32
	cw = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	cy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = cx
	y = cE
	f = cy
	I = cz
	bo = cA
	J = cB
	bp = cC
	h = cD
	goto o
a:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = v
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = u
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 32
	m.StepsLeft = b
	return 0
p:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	i = cL
	goto q
r:
	cN = m.G0
	bq = cN - 16
	m.G0 = bq
	B = base.B2i32(f == 0)
	j = bq
	goto s
t:
	if B != 0 {
		aA = g
		aB = y
		aC = I
		aD = B
		aE = J
		aF = h
		goto e
	}
	if f&3 != 0 {
		aA = g
		aB = y
		aC = I
		aD = B
		aE = J
		aF = h
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if cP&31 != 12 {
		aA = g
		aB = y
		aC = I
		aD = B
		aE = J
		aF = h
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bs = br & -2
	aG = bs
	R = bs
	l = br
	goto u
v:
	S = aG
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 19482768 {
		bu = S
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if aH != 0 {
		S = aH
		goto ai
	}
	aI = aH
	goto w
x:
	m.StepsLeft = b - 1
	Fn4999(m, R, 19482768)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		p = g
		q = y
		r = aI
		s = R
		t = l
		u = h
		v = 0
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bv = f + 20
	bw = l & 1
	if bw == 0 {
		goto aj
	}
	bx = bv
ak:
	T = base.B2i32(y == 0)
	C = bx
	U = bw
	goto C
aj:
	cV = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = cV
	goto ak
D:
	if T != 0 {
		W = g
		aP = T
		goto H
	}
	cX = *(*int32)(unsafe.Add(a, uint32(C+28)))
	K = cX
	goto E
F:
	by = 0
	cZ = m.G1
	if cZ == 2 {
		goto al
	}
	aK = g
	aL = f
	bz = by
am:
	c7 = m.G1
	if c7 == 2 {
		goto an
	}
	bA = by
ao:
	de = m.G1
	if de == 0 {
		goto ap
	}
	aM = aL
	V = bz
aq:
	dg = m.G1
	bB = 0
	if base.B2i32(dg == bB)|base.B2i32(bA == bB) != 0 {
		goto ar
	}
as:
	di = m.G1
	if di == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bD = 1
	dt = m.G1
	if dt == bD {
		p = g
		q = K
		r = C
		s = U
		t = l
		u = h
		v = bD
		goto a
	}
	aO = bC
	goto G
al:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 12
	c3 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aK = c4
	aL = c5
	bz = c6
	goto am
au:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aK
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = V
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	bC = 0
	goto h
an:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bA = dd
	goto ao
ap:
	df = m.G0
	D = df - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aL
	aM = D + 4
	V = D
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn7061(m, aK, aM)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto au
	}
	goto as
at:
	dj = *(*int32)(unsafe.Add(a, uint32(V)+8))
	m.G0 = V + 16
	bC = dj
	goto h
I:
	bE = *(*int32)(unsafe.Add(a, _consts[70]))
	if bE != 0 {
		aR = aP
		aS = C
		aT = bE
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bF
	aQ = 0
	L = *(*int32)(unsafe.Add(a, uint32(bF+28)))
	dw = base.B2i32(L == aQ)
	if L == aQ {
		aR = dw
		aS = L
		aT = aQ
		goto i
	}
	bG = L + 12
	dx = *(*int32)(unsafe.Add(a, uint32(bG)))
	aR = bG
	aS = L
	aT = dx
i:
	aU = aR
	X = aS
	d = aT
	goto J
K:
	Y = 0
	dz = m.G1
	if dz == 2 {
		goto av
	}
	n = W
	N = Y
	bH = Y
aw:
	dH = m.G1
	if dH == 2 {
		goto ax
	}
	aW = Y
ay:
	dO = m.G1
	if dO != 0 {
		goto az
	}
	E = base.B2i32(n == 0)
aA:
	dP = m.G1
	if dP == 0 {
		goto aB
	}
	bK = Y
	Z = N
	aa = E
aC:
	dR = m.G1
	if dR == 0 {
		goto aD
	}
aE:
	dS = m.G1
	bM = 0
	if base.B2i32(dS == bM)|base.B2i32(aW == bM) != 0 {
		goto aF
	}
aG:
	dU = m.G1
	if dU == 0 {
		goto aH
	}
aI:
	dV = m.G1
	if dV == 0 {
		goto aJ
	}
	ab = Z
	ac = aa
f:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aW == 1) != 0 {
		goto aK
	}
aL:
	d1 = m.G1
	if d1 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eb = m.G1
	if eb == 1 {
		p = W
		q = aU
		r = X
		s = d
		t = l
		u = h
		v = 2
		goto a
	}
	e = bT
	goto L
av:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 12
	dD = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(aV)))
	dF = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	n = dE
	N = dG
	bH = dF
	goto aw
k:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bS
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = n
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = bQ
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	bT = 0
	goto j
ax:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aW = dN
	goto ay
az:
	E = bH
	goto aA
aB:
	if E != 0 {
		ab = N
		ac = E
		goto f
	}
	if n&3 != 0 {
		ab = N
		ac = E
		goto f
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if dQ&31 != 12 {
		ab = N
		ac = E
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n+16)))
	bJ = bI & -2
	bK = bJ
	Z = bI
	aa = bJ
	goto aC
aD:
	aX = bK
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX == 19465920 {
		goto aI
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aX+52)))
	if bL != 0 {
		aX = bL
		goto aN
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4999(m, aa, 19465920)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bQ = Z
		bR = aa
		bS = 0
		goto k
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	bN = n + 20
	if Z&1 != 0 {
		goto aO
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = dW
aP:
	dX = *(*int32)(unsafe.Add(a, uint32(bO+16)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+8)))
	bT = dY
	goto j
aO:
	bO = bN
	goto aP
aK:
	m.StepsLeft = b - 1
	Fn5000(m, n, 16892919)
	a = m.M
	b = m.StepsLeft
	bP = 1
	d0 = m.G1
	if d0 == bP {
		bQ = ab
		bR = ac
		bS = bP
		goto k
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	O = j + 12
	ad = d + 36
	goto N
O:
	m.StepsLeft = b - 1
	ee = Fn9298(m, ad, e, O)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		p = O
		q = ad
		r = X
		s = d
		t = l
		u = e
		v = 3
		goto a
	}
	ae = ee
	goto P
Q:
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aZ == 0 {
		goto aQ
	}
	if ae != 0 {
		goto aR
	}
	a0 = 0
aS:
	af = 0
	o = aZ
	bU = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	eh = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if f != eh {
		goto aT
	}
	bW = 1
	bX = 16
	*(*uint8)(unsafe.Add(a, uint32(z+bX))) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(o))) = a1 | 2
	bY = *(*int32)(unsafe.Add(a, uint32(o+bX)))
	if bY != 0 {
		o = bY
		bU = bW
		goto l
	}
	bZ = a0 + 4
	*(*int32)(unsafe.Add(a, uint32(bZ))) = af
	a3 = bZ
aU:
	a4 = e + 24
	ej = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ej - 1
	ek = *(*int32)(unsafe.Add(a, uint32(a3)))
	ah = ek
	a5 = a4
	ai = a3
	c = z
	goto R
aQ:
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 0
	au = O
	av = ae
	aw = aZ
	ax = d
	ay = z
	az = e
	goto d
aR:
	a0 = z
	goto aS
aT:
	if a1&2 == 0 {
		goto aV
	}
	ag = af
aW:
	bV = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if bV != 0 {
		af = ag
		o = bV
		goto l
	}
	a2 = a0 + 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = ag
	if bU != 0 {
		a3 = a2
		goto aU
	}
	au = ag
	av = a1
	aw = a2
	ax = d
	ay = z
	az = e
	goto d
aV:
	ei = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ag = ei | af
	goto aW
S:
	if ah != 0 {
		bn = ah
		ar = a5
		as = ai
		goto g
	}
	aj = j + 4
	F = d + 36
	goto T
U:
	b0 = 0
	en = m.G1
	if en == 2 {
		goto aX
	}
	ak = F
	a7 = aj
	a8 = b0
aY:
	ev = m.G1
	ew = m.G1
	if ew == 2 {
		goto aZ
	}
	b1 = b0
a0:
	if base.B2i32(ev == 0)|base.B2i32(b1 == 0) != 0 {
		goto a1
	}
	b2 = ak
a2:
	eF = m.G1
	if eF == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eP = m.G1
	if eP == 1 {
		p = aj
		q = F
		r = ai
		s = d
		t = c
		u = e
		v = 4
		goto a
	}
	b4 = b3
	goto V
aX:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 12
	er = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(a6)))
	et = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	ak = es
	a7 = et
	a8 = eu
	goto aY
a4:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ak
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a8
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 12
	b3 = 0
	goto m
aZ:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	b1 = eC
	goto a0
a1:
	m.StepsLeft = b - 1
	eD = Fn9312(m, ak, a7, a8)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto a4
	}
	b2 = eD
	goto a2
a3:
	b3 = b2
	goto m
W:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba != 0 {
		goto a5
	}
	bc = ba
a6:
	eS = 1
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(eS)
	bd = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bd != 0 {
		bn = bd
		ar = F
		as = bc
		goto g
	}
	be = bd
	bf = bc
	goto X
a5:
	al = ba
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = eR | 2
	bb = *(*int32)(unsafe.Add(a, uint32(al+16)))
	if bb != 0 {
		al = bb
		goto a7
	}
	bc = bb
	goto a6
Y:
	G = 0
	eU = m.G1
	if eU == 2 {
		goto a8
	}
	b5 = G
	b6 = G
	b7 = G
	b8 = G
a9:
	e3 = m.G1
	if e3 == 2 {
		goto ba
	}
	b9 = G
bb:
	fa = m.G1
	if fa != 0 {
		goto bc
	}
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(H)
	P = c + 4
	fb = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = H
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if ca != 0 {
		goto bd
	}
	cg = H
	ch = H
be:
	fh = *(*int32)(unsafe.Add(a, uint32(P)))
	fi = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ci = 1
	ap = fh
	bk = cg
	bl = ch
	bm = fb
	cj = base.B2i32(uint32(ci) < uint32(fi-ci))
bf:
	fj = m.G1
	if cj|fj == 0 {
		goto bg
	}
	fk = m.G1
	ck = 0
	if base.B2i32(fk == ck)|base.B2i32(b9 == ck) != 0 {
		goto bh
	}
b:
	fv = m.G1
	if fv == 1 {
		p = be
		q = F
		r = bf
		s = d
		t = c
		u = e
		v = 5
		goto a
	}
	goto Z
a8:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 16
	eY = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(am)))
	e0 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	b5 = eZ
	b6 = e1
	b7 = e2
	b8 = e0
	goto a9
bi:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bm
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 16
	goto b
ba:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	b9 = e9
	goto bb
bc:
	ap = b5
	bk = b6
	bl = b7
	bm = b8
	cj = G
	goto bf
bd:
	A = ca
	an = H
	ao = H
	bg = c
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if fc&2 != 0 {
		goto bk
	}
	ff = *(*int32)(unsafe.Add(a, uint32(A+4)))
	fg = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ff | fg
	bh = an
	bi = ao
	bj = A + 16
bl:
	cf = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cf != 0 {
		A = cf
		an = bh
		ao = bi
		bg = bj
		goto bj
	}
	cg = bh
	ch = bi
	goto be
bk:
	fd = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if 2 <= uint32(fe-1) {
		goto bm
	}
	cd = an
	ce = ao
bn:
	m.StepsLeft = b - 1
	Fn5720(m, A, 28)
	a = m.M
	b = m.StepsLeft
	bh = cd
	bi = ce
	bj = bg
	goto bl
bm:
	cb = *(*int32)(unsafe.Add(a, uint32(A+4)))
	cc = 0
	cd = an - base.B2i32(cb&20351 != cc)
	ce = ao - base.B2i32(cb&96 != cc)
	goto bn
bg:
	if ap != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5720(m, c, 20)
	a = m.M
	b = m.StepsLeft
	goto b
bh:
	m.StepsLeft = b - 1
	Fn11351(m, bm, ap, bk, bl)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto bi
	}
	goto b
aa:
	fx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	at = fx
	goto ab
ac:
	cl = 0
	fz = m.G1
	if fz == 2 {
		goto bo
	}
	Q = at
bp:
	fG = m.G1
	if fG == 2 {
		goto bq
	}
	cm = cl
br:
	fN = m.G1
	if fN == 0 {
		goto bs
	}
	cp = cl
bt:
	fO = m.G1
	if fO == 0 {
		goto bu
	}
bv:
	fP = m.G1
	cq = 0
	if base.B2i32(fP == cq)|base.B2i32(cm == cq) != 0 {
		goto bw
	}
bx:
	fR = m.G1
	if fR == 0 {
		goto by
	}
bz:
	fS = m.G1
	if fS == 0 {
		goto bA
	}
c:
	f3 = m.G1
	if f3 == 1 {
		p = at
		q = ar
		r = as
		s = d
		t = c
		u = e
		v = 6
		goto a
	}
	goto ad
bo:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	Q = fF
	goto bp
bB:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + cr
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = Q
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + cr
	goto c
bq:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	cm = fM
	goto br
bs:
	if Q == 0 {
		goto c
	}
	cn = Q + 4
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co - 1
	cp = co
	goto bt
bu:
	switch cp {
	case 0:
	case 1:
		goto bz
	default:
		goto c
	}
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn4995(m, 16909618, 1026, 16873654, 16953226)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bB
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	m.StepsLeft = b - 1
	Fn5720(m, Q, 48)
	a = m.M
	b = m.StepsLeft
	goto c
ae:
	m.G0 = j + 16
	m.StepsLeft = b
	return 0
af:
	m.StepsLeft = b - 1
	Fn5000(m, f, 16789107)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		p = aA
		q = aB
		r = aC
		s = aD
		t = aE
		u = aF
		v = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12093(m *base.Module, l0 int32, l1 int32) int32 {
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
	bU = Fn12079(m, c, A, t)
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
	Fn12078(m, c, C, u, 19498212)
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16878373
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	cJ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = cJ
	T = bs + 276
	U = Q - d
	V = bs + 4
	goto C
D:
	m.StepsLeft = b - 1
	Fn11537(m, V, T, d, U, 253, f)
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
	Fn12077(m, aS, d, aT, 16878373, 27)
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
func Fn12314(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cz, cA, cB, cC, cD, f, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, c, bn, bo, bp, bq, br, bs, bt, bu, bv, cO, cP, cQ, cR, cS int32
	var cT, cU, aH, cV, bw, bx, by, J, aI, aJ, aK, aL, an, aM, S, T int32
	var cW, bz, bA, bB, U, ao, aN, K, cX, ap, cY, aq, l, d, e, bC int32
	var V, ar, aO, r, cZ, W, c0, X, n, bD, c1, Y, bE, bF, Z, c2 int32
	var aa, bG, bH, ab, c3, bI, ac, bJ, bK, ad, c4, bL, h, i, s, c5 int32
	var as, aP, c6, bM, bN, bO, bP, aQ, aR, at, L, N, au, bQ, c7, bR int32
	var bS, bT, bU, bV, av, bW, aS, w, c8, aT, bX, aU, bY, c9, ae, aV int32
	var aW, aX, aY, da, aw, af, ax, O, ag, ah, ai, db, bZ, dc, dd, x int32
	var de, df, aZ, a0, b0, a1, a2, a3, a4, dg, a5, a6, j, o, p, t int32
	var y, dh, a7, di, z, ay, dj, dk, dl, b1, dm, P, dn, b2, do, dp int32
	var dq, dr, ds, az, dt, du, dv, dw, aj, ak, aA, aB, dx, dy, dz, dA int32
	var dB, dC, dD, a8, dE, dF, b3, dG, dH, b4, dI, dJ, a9, dK, aC, dL int32
	var dM, b5, dN, b6, dO, b7, b8, dP, dQ, dR, dS, dT, dU, aD, dV, dW int32
	var dX, ba, b9, dY, bb, dZ, d0, ca, d1, cb, d2, cc, cd, d3, ce, cf int32
	var cg, bc, bd, aE, d4, d5, ch, ci, A, B, u, C, D, E, F, d6 int32
	var be, aF, bf, bg, bh, bi, bj, d7, cj, ck, cl, cm, cn, co, cp, cq int32
	var d8, d9, ea, eb, ec, ed, g, ee, ef, eg int32
	var cr, eh, ei, cs, ct, Q, q, al, am, cu, cv, ej, R, bk, v, G int64
	var ek, cw, aG, H, I, bl, bm, cx, cy int64
	k = 0
	cr = 0
	cz = m.G1
	if cz == 2 {
		goto p
	}
	c = l0
	bn = k
	bo = k
	bp = k
	bq = k
	br = k
	bs = k
	cs = cr
	bt = k
	bu = k
	bv = k
	ct = cr
q:
	cO = m.G1
	if cO == 2 {
		goto r
	}
	aH = k
s:
	cV = m.G1
	if cV == 0 {
		goto t
	}
	by = bn
	J = bt
	aI = bu
u:
	aJ = by
	aK = bo
	aL = bp
	an = bq
	aM = br
	S = bs
	Q = cs
	T = bv
	q = ct
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = m.G1
	if cW == 0 {
		goto v
	}
	U = aJ
	ao = aK
	aN = aL
	K = aM
w:
	cX = m.G1
	if cX == 0 {
		goto x
	}
	aw = U
	af = ao
	ax = aN
	O = an
	ag = K
	ah = S
	R = Q
	ai = T
y:
	db = m.G1
	bZ = 0
	if base.B2i32(db == bZ)|base.B2i32(aH == bZ) != 0 {
		goto z
	}
	x = aw
A:
	de = m.G1
	if de == 0 {
		goto B
	}
	aZ = x
	a0 = af
	b0 = ax
	a1 = O
	a2 = ag
	a3 = ah
	bk = R
	a4 = ai
C:
	dg = m.G1
	if dg == 0 {
		goto D
	}
	a5 = aZ
	a6 = a0
	j = b0
	o = a1
	p = a2
	t = a3
	v = bk
	y = a4
	G = q
g:
	dh = m.G1
	if dh == 0 {
		goto E
	}
	z = a5
	ay = a6
F:
	dj = m.G1
	if dj == 0 {
		goto G
	}
	P = ay
H:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(aH == 1) != 0 {
		goto I
	}
	bb = z
J:
	dZ = m.G1
	if dZ == 0 {
		goto K
	}
	cf = bb
	cg = p
	cw = v
L:
	bc = cf
	bd = P
	aE = cg
	aG = cw
h:
	d4 = m.G1
	if d4 == 0 {
		goto M
	}
	ci = bc
N:
	A = ci
	B = bd
	u = j
	C = o
	D = aE
	E = t
	H = aG
	F = y
	I = G
b:
	d6 = m.G1
	if d6 == 0 {
		goto O
	}
	be = A
	aF = B
	bf = u
	bg = C
	bh = D
	bi = E
	bl = H
	bj = F
	bm = I
i:
	d7 = m.G1
	if d7 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 56
	cD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	eh = *(*int64)(unsafe.Add(a, uint32(f)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cM = *(*int32)(unsafe.Add(a, uint32(f)+44))
	ei = *(*int64)(unsafe.Add(a, uint32(f)+48))
	cN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = cE
	bn = cN
	bo = cF
	bp = cG
	bq = cH
	br = cI
	bs = cJ
	cs = eh
	bt = cK
	bu = cL
	bv = cM
	ct = ei
	goto q
j:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = cq
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = co
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = cx
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = cp
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = cy
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 56
	m.StepsLeft = b
	return 0
r:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aH = cU
	goto s
t:
	bw = m.G0
	bx = bw - 144
	m.G0 = bx
	by = bw
	J = bx
	aI = c + 28
	goto u
v:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bB = bz - bA
	U = bA
	ao = bz
	aN = base.B2i32(23 < uint32(bB))
	K = bB
	goto w
x:
	if aN == 0 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = aq + U
	d = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e = d + 24
	bC = 0
	V = base.B2i32(d == bC)
	if V == bC {
		goto R
	}
	bU = K
	cu = Q
	bV = V
	cv = q
S:
	be = U
	aF = U + e
	bf = aq
	bg = d
	bh = bU
	bi = e
	bl = cu
	bj = bV
	bm = cv
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	ej = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aw = ae
	af = 0
	ax = aV
	O = da
	ag = aW
	ah = aX
	R = ej
	ai = aY
	goto y
T:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = ap
	aV = c9
	aW = K
	aX = S
	aY = T
	goto d
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cY = base.B2i32(uint32(ap) <= uint32(ao))
	if uint32(ap) <= uint32(ao) {
		goto T
	}
	A = ap
	B = cY
	u = 0
	C = an
	D = K
	E = S
	H = Q
	F = T
	I = q
	goto b
U:
	av = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bW = d + 10
	aS = base.B2i32(uint32(bW) <= uint32(av))
	if aS == 0 {
		goto V
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bY != 0 {
		a5 = av
		a6 = aS
		j = bY
		o = d
		p = X
		t = e
		v = al
		y = n
		G = am
		goto g
	}
	A = av
	B = aS
	u = 0
	C = d
	D = X
	E = e
	H = al
	F = n
	I = am
	goto b
R:
	ar = base.B2i32(uint32(e) <= uint32(K))
	if ar == 0 {
		goto W
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	al = *(*int64)(unsafe.Add(a, uint32(l)+8))
	am = *(*int64)(unsafe.Add(a, uint32(l)))
	n = l + 24
	bD = 0
	if n&3 == bD {
		goto k
	}
	if d == 0 {
		goto k
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if c1 == 0 {
		goto X
	}
	Y = d - 1
	bE = 0
	bF = base.B2i32(Y != bE)
	Z = l + 25
	if Z&3 == bE {
		h = Z
		i = Y
		s = bF
		goto a
	}
	if Y == 0 {
		h = Z
		i = Y
		s = bF
		goto a
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if c2 == 0 {
		L = Z
		N = Y
		goto c
	}
	aa = d - 2
	bG = 0
	bH = base.B2i32(aa != bG)
	ab = l + 26
	if ab&3 == bG {
		h = ab
		i = aa
		s = bH
		goto a
	}
	if aa == 0 {
		h = ab
		i = aa
		s = bH
		goto a
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if c3 == 0 {
		L = ab
		N = aa
		goto c
	}
	bI = 3
	ac = d - bI
	bJ = 0
	bK = base.B2i32(ac != bJ)
	ad = l + 27
	if ad&bI == bJ {
		h = ad
		i = ac
		s = bK
		goto a
	}
	if ac == 0 {
		h = ad
		i = ac
		s = bK
		goto a
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if c4 == 0 {
		L = ad
		N = ac
		goto c
	}
	bL = d - 4
	h = l + 28
	i = bL
	s = base.B2i32(bL != 0)
a:
	if s == 0 {
		goto l
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if c5 == 0 {
		aR = h
		at = i
		goto m
	}
	if uint32(i) < 4 {
		aR = h
		at = i
		goto m
	}
	as = h
	aP = i
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(as)))
	bM = c6 ^ 0
	bN = -2139062144
	if (16843008-bM|bM)&bN != bN {
		L = as
		N = aP
		goto c
	}
	bO = 4
	bP = as + bO
	aQ = aP - bO
	if 3 < uint32(aQ) {
		as = bP
		aP = aQ
		goto Y
	}
	aR = bP
	at = aQ
m:
	if at == 0 {
		goto l
	}
	L = aR
	N = at
c:
	au = L
	bQ = N
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if 0 == c7 {
		goto aa
	}
	bR = 1
	bS = bQ - bR
	if bS != 0 {
		au = au + bR
		bQ = bS
		goto Z
	}
l:
	bT = 0
ab:
	if bT == 0 {
		goto U
	}
	bU = X
	cu = al
	bV = n
	cv = am
	goto S
W:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(e) <= uint32(aO) {
		goto ac
	}
	r = aO
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = base.B2i32(uint32(r) < uint32(e))
	if uint32(r) < uint32(e) {
		r = r << 1
		goto ad
	}
	m.StepsLeft = b - 1
	W = Fn12595(m, aq, r)
	a = m.M
	b = m.StepsLeft
	c0 = base.B2i32(W == 0)
	if W == 0 {
		aZ = r
		a0 = c0
		b0 = W
		a1 = cZ
		a2 = ar
		a3 = e
		bk = Q
		a4 = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	ae = r
	aV = W
	aW = ar
	aX = e
	aY = V
	goto d
ac:
	ae = aO
	aV = aq
	aW = ar
	aX = e
	aY = V
	goto d
k:
	h = n
	i = d
	s = base.B2i32(d != bD)
	goto a
X:
	L = n
	N = d
	goto c
aa:
	bT = au
	goto ab
V:
	w = av
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) < uint32(bW) {
		w = w << 1
		goto ae
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	aT = Fn12595(m, c8, w)
	a = m.M
	b = m.StepsLeft
	bX = 0
	aU = base.B2i32(aT == bX)
	if aU != bX {
		*(*int32)(unsafe.Add(a, _consts[63])) = 48
		A = aU
		B = w
		u = 0
		C = d
		D = X
		E = e
		H = al
		F = n
		I = am
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aT
	a5 = aU
	a6 = w
	j = aT
	o = d
	p = X
	t = e
	v = al
	y = n
	G = am
	goto g
z:
	m.StepsLeft = b - 1
	dc = Fn12364(m, O, ax, aw, R, aI)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		cj = aw
		ck = af
		cl = ax
		cm = O
		cn = ag
		co = ah
		cx = R
		cp = ai
		cy = q
		cq = 0
		goto j
	}
	x = dc
	goto A
B:
	df = base.B2i32(x == 0)
	if x == 0 {
		be = x
		aF = af
		bf = df
		bg = O
		bh = ag
		bi = ah
		bl = R
		bj = ai
		bm = q
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = x
	A = x
	B = af
	u = 0
	C = O
	D = ag
	E = ah
	H = R
	F = ai
	I = q
	goto b
D:
	*(*int32)(unsafe.Add(a, _consts[63])) = 48
	A = aZ
	B = a0
	u = 0
	C = a1
	D = a2
	E = a3
	H = bk
	F = a4
	I = q
	goto b
E:
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(p)
	a7 = j + 9
	if o != 0 {
		goto af
	}
ag:
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(a7+o))) = uint8(di)
	z = a7
	ay = base.B2i32(v != 0)
	goto F
af:
	base.MemoryCopy(m, a7, y, o)
	goto ag
G:
	if ay != 0 {
		bc = z
		bd = ay
		aE = p
		aG = v
		goto h
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if dk != 46 {
		goto n
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+10)))
	if dl != 46 {
		goto n
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+11)))
	if b1 == 0 {
		bc = z
		bd = b1
		aE = p
		aG = 0
		goto h
	}
n:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	P = dm
	goto H
I:
	b2 = 0
	do = m.G1
	if do == 2 {
		goto ah
	}
	aj = P
	ak = z
	aA = J
	aB = 1
ai:
	dx = m.G1
	if dx == 2 {
		goto aj
	}
	a8 = b2
ak:
	dE = m.G1
	dF = m.G1
	if dF != 0 {
		goto al
	}
	b3 = base.B2i32(aj == -2)
am:
	if dE|b3 == 0 {
		goto an
	}
ao:
	dH = m.G1
	b4 = 0
	if base.B2i32(dH == b4)|base.B2i32(a8 == b4) != 0 {
		goto ap
	}
	a9 = aj
aq:
	dK = m.G1
	if dK == 0 {
		goto ar
	}
	aC = a9
as:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(a8 == 1) != 0 {
		goto at
	}
	b6 = aC
au:
	dO = m.G1
	if dO == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b9 = 1
	dY = m.G1
	if dY == b9 {
		cj = z
		ck = P
		cl = j
		cm = o
		cn = p
		co = t
		cx = v
		cp = y
		cy = G
		cq = b9
		goto j
	}
	bb = ba
	goto J
ah:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(az)))
	du = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aj = dt
	ak = du
	aA = dv
	aB = dw
	goto ai
o:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = b8
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = b7
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aB
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	ba = 0
	goto e
aj:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	a8 = dD
	goto ak
al:
	b3 = b2
	goto am
an:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if dG != 47 {
		aC = aj
		goto as
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	dI = Fn12428(m, ak, aA, aB)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		b7 = aj
		b8 = 0
		goto o
	}
	a9 = dI
	goto aq
ar:
	ba = a9
	goto e
at:
	m.StepsLeft = b - 1
	dM = Fn12391(m, aC, ak, aA, aB)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	dN = m.G1
	if dN == b5 {
		b7 = aC
		b8 = b5
		goto o
	}
	b6 = dM
	goto au
av:
	ba = b6
	goto e
K:
	if bb != 0 {
		goto aw
	}
	ek = *(*int64)(unsafe.Add(a, uint32(J)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+24))
	cc = d2 & 61440
	cd = base.I32_rotl(cc-4096, int32(20))
	if uint32(cd) <= 11 {
		goto ax
	}
	ce = 0
ay:
	cf = cc
	cg = ce
	cw = ek
	goto L
aw:
	d0 = *(*int32)(unsafe.Add(a, _consts[63]))
	ca = base.B2i32(d0 == 44)
	if ca != 0 {
		d1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
		cb = t + d1
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = cb
		aJ = cb
		aK = P
		aL = j
		an = o
		aM = p
		S = t
		Q = v
		T = y
		q = G
		goto f
	}
	A = ca
	B = P
	u = 0
	C = o
	D = p
	E = t
	H = v
	F = y
	I = G
	goto b
ax:
	d3 = *(*int32)(unsafe.Add(a, uint32(cd<<2)+uint32(_consts[97])))
	ce = d3
	goto ay
M:
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(j))) = aG
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ch = t + d5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ch
	ci = ch
	goto N
O:
	m.G0 = J + 144
	m.StepsLeft = b
	return u
P:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	aJ = be
	aK = aF
	aL = bf
	an = bg
	aM = bh
	S = bi
	Q = bl
	T = bj
	q = bm
	goto f
}
func Fn12502(m *base.Module, l0 float64, l1 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, Q, R, q, r, S, k, s, T, i, U, t, V, g, u int32
	var l, W, X int32
	var c, Y, d, Z, v, w, aa, ab, ac, ad, ae, n, o, af, x, ag int64
	var ah, ai, y, aL, z, aj int64
	var A, ak, B, al, C, am, an, aM, aN, ao, ap, aq, D, ar, as, at float64
	var au, aO, aP, av, aw, e, E, F, ax, aQ, aR, G, aS, aT, aU, aV float64
	var aW, aX, ay, H, I, J, az, aY, aZ, a0, aA, aB, aC, a1, a2, j float64
	var K, a3, a4, a5, a6, a7, L, aD, N, aE, h, p, aF, aG, aH, aI float64
	var aJ, aK, f float64
	O = 0
	c = base.I64_reinterpret_f64(l1)
	Y = 52
	P = 2047
	Q = base.I32_wrap_i64(int64(uint64(c)>>(uint(Y)%64))) & P
	R = Q - 1086
	d = base.I64_reinterpret_f64(l0)
	q = base.I32_wrap_i64(int64(uint64(d) >> (uint(Y) % 64)))
	if 4294965250 <= uint32(q-P) {
		goto f
	}
g:
	Z = 1
	v = c << (uint(Z) % 64)
	if 18437736874454810623 <= uint64(v-Z) {
		goto h
	}
	aa = 1
	if 18437736874454810623 <= uint64(d<<(uint(aa)%64)-aa) {
		goto i
	}
	if d < 0 {
		goto j
	}
	n = d
	t = O
	V = q
k:
	if uint32(R) <= 4294967167 {
		goto l
	}
	if V != 0 {
		o = n
		g = t
		goto d
	}
	o = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15)))&9223372036854775807 - 234187180623265792
	g = t
d:
	af = -134217728
	ao = base.F64_reinterpret_i64(c & af)
	x = o - 4604531861337669632
	ag = o - x&-4503599627370496
	ap = base.F64_reinterpret_i64((ag + 2147483648) & -4294967296)
	u = base.I32_wrap_i64(int64(uint64(x)>>45)) & 127 << 5
	aq = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[98])))
	D = base.F64_add(base.F64_mul(ap, aq), float64(-1))
	ar = *(*float64)(unsafe.Add(a, _consts[99]))
	as = base.F64_mul(D, ar)
	at = base.F64_mul(D, as)
	ah = 52
	au = base.F64_convert_i64_s(x >> (uint(ah) % 64))
	aO = *(*float64)(unsafe.Add(a, _consts[100]))
	aP = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[101])))
	av = base.F64_add(base.F64_mul(au, aO), aP)
	aw = base.F64_mul(aq, base.F64_sub(base.F64_reinterpret_i64(ag), ap))
	e = base.F64_add(D, aw)
	E = base.F64_add(av, e)
	F = base.F64_add(at, E)
	ax = base.F64_mul(ar, e)
	aQ = *(*float64)(unsafe.Add(a, _consts[102]))
	aR = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[103])))
	G = base.F64_mul(e, ax)
	aS = *(*float64)(unsafe.Add(a, _consts[104]))
	aT = *(*float64)(unsafe.Add(a, _consts[105]))
	aU = *(*float64)(unsafe.Add(a, _consts[106]))
	aV = *(*float64)(unsafe.Add(a, _consts[107]))
	aW = *(*float64)(unsafe.Add(a, _consts[108]))
	aX = *(*float64)(unsafe.Add(a, _consts[109]))
	ay = base.F64_add(base.F64_add(base.F64_add(at, base.F64_sub(E, F)), base.F64_add(base.F64_mul(aw, base.F64_add(as, ax)), base.F64_add(base.F64_add(base.F64_mul(au, aQ), aR), base.F64_add(e, base.F64_sub(av, E))))), base.F64_mul(base.F64_mul(e, G), base.F64_add(base.F64_mul(G, base.F64_add(base.F64_mul(G, base.F64_add(base.F64_mul(e, aS), aT)), base.F64_add(base.F64_mul(e, aU), aV))), base.F64_add(base.F64_mul(e, aW), aX))))
	H = base.F64_add(F, ay)
	I = base.F64_reinterpret_i64(base.I64_reinterpret_f64(H) & af)
	J = base.F64_mul(ao, I)
	ai = base.I64_reinterpret_f64(J)
	l = base.I32_wrap_i64(int64(uint64(ai)>>(uint(ah)%64))) & 2047
	if uint32(l-969) < 63 {
		W = l
		goto e
	}
	if uint32(l) <= 968 {
		goto m
	}
	if uint32(l) < 1033 {
		W = 0
		goto e
	}
	if ai < 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aZ = Fn12482(m, g, float64(3.105036184601418e+231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aZ
a:
	m.StepsLeft = b
	return f
f:
	if 4294967167 < uint32(R) {
		o = d
		g = O
		goto d
	}
	goto g
h:
	A = float64(1)
	if d == 4607182418800017408 {
		f = A
		goto a
	}
	if v == 0 {
		f = A
		goto a
	}
	w = d << 1
	if base.B2i32(uint64(v) < 18437736874454810625)&base.B2i32(uint64(w) <= 18437736874454810624) == 0 {
		goto o
	}
	if w == 9214364837600034816 {
		f = A
		goto a
	}
	if base.B2i32(c < 0)^base.B2i32(uint64(w) < 9214364837600034816) != 0 {
		goto p
	}
	ak = base.F64_mul(l1, l1)
q:
	m.StepsLeft = b
	return ak
o:
	m.StepsLeft = b
	return base.F64_add(l0, l1)
p:
	ak = float64(0)
	goto q
i:
	B = base.F64_mul(l0, l0)
	if d < 0 {
		goto r
	}
	C = B
s:
	if 0 <= c {
		f = C
		goto a
	}
	m.StepsLeft = b
	return base.F64_div(float64(1), C)
r:
	r = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if uint32(r) < 1023 {
		k = 0
		goto b
	}
	if 1075 < uint32(r) {
		k = 2
		goto b
	}
	ab = 1
	ac = ab << (uint(base.I64_extend_i32_u(1075-r)) % 64)
	if (ac-ab)&c != 0 {
		k = 0
		goto b
	}
	if c&ac == 0 {
		goto t
	}
	S = 1
u:
	k = S
b:
	if k == 1 {
		goto v
	}
	al = B
w:
	C = al
	goto s
t:
	S = 2
	goto u
v:
	al = base.F64_neg(B)
	goto w
j:
	s = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if uint32(s) < 1023 {
		i = 0
		goto c
	}
	if 1075 < uint32(s) {
		i = 2
		goto c
	}
	ad = 1
	ae = ad << (uint(base.I64_extend_i32_u(1075-s)) % 64)
	if (ae-ad)&c != 0 {
		i = 0
		goto c
	}
	if c&ae == 0 {
		goto x
	}
	T = 1
y:
	i = T
c:
	if i == 0 {
		goto z
	}
	if i == 1 {
		goto A
	}
	U = 0
B:
	n = base.I64_reinterpret_f64(l0) & 9223372036854775807
	t = U
	V = q & 2047
	goto k
x:
	T = 2
	goto y
z:
	am = base.F64_sub(l0, l0)
	m.StepsLeft = b
	return base.F64_div(am, am)
A:
	U = 262144
	goto B
l:
	an = float64(1)
	if n == 4607182418800017408 {
		f = an
		goto a
	}
	if uint32(Q) < 958 {
		f = an
		goto a
	}
	if base.B2i32(c < 0) == base.B2i32(4607182418800017408 < uint64(n)) {
		m.StepsLeft = b - 1
		aN = Fn12482(m, 0, float64(1.2882297539194267e-231))
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return aN
	}
	m.StepsLeft = b - 1
	aM = Fn12482(m, 0, float64(3.105036184601418e+231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aM
e:
	a0 = *(*float64)(unsafe.Add(a, _consts[110]))
	aA = *(*float64)(unsafe.Add(a, _consts[111]))
	aB = base.F64_add(base.F64_mul(J, a0), aA)
	aC = base.F64_sub(aB, aA)
	a1 = *(*float64)(unsafe.Add(a, _consts[112]))
	a2 = *(*float64)(unsafe.Add(a, _consts[113]))
	j = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, ao), I), base.F64_mul(l1, base.F64_add(base.F64_add(ay, base.F64_sub(F, H)), base.F64_sub(H, I)))), base.F64_add(base.F64_mul(aC, a1), base.F64_add(base.F64_mul(aC, a2), J)))
	K = base.F64_mul(j, j)
	a3 = *(*float64)(unsafe.Add(a, _consts[114]))
	a4 = *(*float64)(unsafe.Add(a, _consts[115]))
	a5 = *(*float64)(unsafe.Add(a, _consts[116]))
	a6 = *(*float64)(unsafe.Add(a, _consts[117]))
	y = base.I64_reinterpret_f64(aB)
	X = base.I32_wrap_i64(y) << 4 & 2032
	a7 = *(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[118])))
	L = base.F64_add(base.F64_mul(base.F64_mul(K, K), base.F64_add(base.F64_mul(j, a3), a4)), base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(j, a5), a6)), base.F64_add(a7, j)))
	aL = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[119])))
	z = aL + (y+base.I64_extend_i32_u(g))<<45
	if W == 0 {
		goto C
	}
	aK = base.F64_reinterpret_i64(z)
	f = base.F64_add(base.F64_mul(aK, L), aK)
	goto a
m:
	if g != 0 {
		goto D
	}
	az = float64(1)
E:
	m.StepsLeft = b
	return az
D:
	az = float64(-1)
	goto E
n:
	m.StepsLeft = b - 1
	aY = Fn12482(m, g, float64(1.2882297539194267e-231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aY
C:
	if y&2147483648 == 0 {
		goto F
	}
	aj = z + 4602678819172646912
	N = base.F64_reinterpret_i64(aj)
	aE = base.F64_mul(N, L)
	h = base.F64_add(aE, N)
	if base.F64_lt(base.F64_abs(h), float64(1)) != 0 {
		goto G
	}
	aI = h
H:
	aJ = base.F64_mul(aI, float64(2.2250738585072014e-308))
I:
	m.StepsLeft = b
	return aJ
F:
	aD = base.F64_reinterpret_i64(z - 4544132024016830464)
	aJ = base.F64_mul(base.F64_add(base.F64_mul(aD, L), aD), float64(5.486124068793689e+303))
	goto I
G:
	if base.F64_lt(h, float64(0)) != 0 {
		goto J
	}
	p = float64(1)
K:
	aF = base.F64_add(h, p)
	aG = base.F64_sub(base.F64_add(aF, base.F64_add(base.F64_add(aE, base.F64_sub(N, h)), base.F64_add(h, base.F64_sub(p, aF)))), p)
	if base.F64_eq(aG, float64(0)) != 0 {
		goto L
	}
	aH = aG
M:
	aI = aH
	goto H
J:
	p = float64(-1)
	goto K
L:
	aH = base.F64_reinterpret_i64(aj & int64(-9223372036854775807-1))
	goto M
}
