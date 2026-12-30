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
	Fn9073(m, t, F)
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
	cj = Fn5223(m)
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
	cp = Fn5226(m, H, I)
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
	bf = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bf
	ax = bf
	ay = aw
	goto aU
aV:
	m.StepsLeft = b - 1
	cM = Fn5234(m, ax, J)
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
	Fn811(m)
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
	Fn1644(m)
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
	c9 = Fn9951(m, 25233630, 14)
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
	dc = Fn4401(m, u, v)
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
	df = Fn9951(m, 25300057, 4)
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
	dA = Fn4396(m, aB, aC, L)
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
	Fn11076(m, N)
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
	Fn5729(m, 28475552)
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
	Fn4365(m, i, 5001, -1)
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
	Fn5044(m, i, 2)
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
	x = 25239230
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
	eM = Fn4407(m, R, bz, 10)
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
	eP = Fn9952(m, x)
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
	Fn10919(m, T, aI, aG, aH, bB)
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
	y = 25223198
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
	fl = Fn4407(m, W, bE, 10)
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
	fo = Fn9952(m, y)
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
	Fn10919(m, Y, aO, aM, aN, bG)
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
	z = 25252747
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
	fV = Fn4407(m, ab, bI, 10)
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
	fY = Fn9952(m, z)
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
	Fn10919(m, ad, aU, aS, aT, bK)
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
	A = 25280843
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
	gv = Fn4407(m, ag, bN, 10)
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
	gy = Fn9952(m, A)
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
	Fn10919(m, ai, a0, aY, aZ, bP)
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
	gR = Fn9951(m, 25318072, 16)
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
	ha = Fn10716(m, al, a5, a6, bT, a6)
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
	Fn5729(m, 28475560)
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
func Fn415(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, b9, ca, cb, cc, cd, l, ce, cf, cg, ch, ci, cj, ck, g, D int32
	var aW, aX, E, F, i, cl, cm, cn, co, cp, cq, cr, n, cs, ct, aY int32
	var A, e, cu, cv, aZ, a0, an, S, G, cw, H, a1, ao, ap, aq, cx int32
	var a2, cy, cz, ar, B, cA, a3, cB, as, cC, c, T, cD, a4, cE, U int32
	var cF, cG, cH, cI, cJ, V, cK, cL, cM, d, a5, a6, cN, cO, cP, cQ int32
	var cR, cS, cT, a7, cU, cV, a8, a9, W, ba, k, cW, cX, cY, at, bb int32
	var bc, I, bd, be, au, bf, bg, cZ, bh, bi, av, c0, bj, c1, c2, bk int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, X, df, dg, dh int32
	var bl, di, dj, bm, bn, J, K, aw, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, Y, dt, du, dv, dw, dx, dy, dz, dA, bo, dB, dC, bp, dD, bq int32
	var dE, dF, dG, dH, dI, br, dJ, dK, dL, dM, dN, bs, dO, ax, dP, bt int32
	var ay, bu, L, dQ, bv, N, Z, dR, bw, dS, az, bx, aA, aB, f, q int32
	var C, dT, dU, dV, by, bz, dW, j, bA, dX, bB, bC, bD, bE, dY, dZ int32
	var aC, aD, d0, bF, bG, bH, bI, d1, d2, aE, bJ, bK, bL, bM, bN, d3 int32
	var bO, bP, aF, aG, aH, aI, aJ, d4, d5, d6, d7, bQ, r, aK, aa, O int32
	var ab, d8, d9, ac, ea, eb, aL, bR, ec, bS, P, bT, bU, aM, ad, aN int32
	var aO, bV, bW, bX, ae, aP, aQ, ed, ee, ef, eg, eh, ei, ej, ek, af int32
	var el, em, en, eo, ep, eq, er, es, bY, et, eu, bZ, ev, b0, ew, ex int32
	var ey, ez, eA, b1, eB, eC, eD, eE, eF, b2, eG, aR, eH, b3, aS, b4 int32
	var b5, eI, b6, aT, Q, ag, ah, ai, aj, ak, eJ, eK, eL, s, t, u int32
	var v, w, x, y, eM, eN, eO, eP, eQ, eR, o, eS, eT, eU int32
	var eV, h, eW, aU, eX, b7, eY, R, aV, al, am, z float64
	var b8 int64
	p = 0
	b9 = m.G1
	if b9 == 2 {
		goto i
	}
	g = l0
	D = p
	aW = p
	aX = p
	E = p
	F = p
	h = float64(0)
	i = p
j:
	cl = m.G1
	if cl == 2 {
		goto k
	}
	n = p
l:
	cs = m.G1
	if cs == 0 {
		goto m
	}
	A = aW
	e = aX
n:
	cu = m.G1
	if cu == 0 {
		goto o
	}
	an = D
	S = A
	G = E
p:
	cw = m.G1
	if cw == 0 {
		goto q
	}
	ap = an
	aq = F
r:
	cx = m.G1
	a2 = 0
	if base.B2i32(cx == a2)|base.B2i32(n == a2) != 0 {
		goto s
	}
t:
	cz = m.G1
	if cz == 0 {
		goto u
	}
	ar = ap
	B = aq
v:
	cA = m.G1
	if cA == 0 {
		goto w
	}
	c = g
	T = S
x:
	cD = m.G1
	if T != 0 {
		goto y
	}
	a4 = 1
z:
	if a4 != 0 {
		goto A
	}
B:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	J = ar
	K = T
	aw = G
D:
	dk = m.G1
	if dk|K == 0 {
		goto E
	}
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	ax = K
G:
	dP = m.G1
	if dP != 0 {
		goto H
	}
	bt = ax >> 1
I:
	ay = bt
	bu = ax
	L = aw
J:
	dQ = m.G1
	if dQ == 0 {
		goto K
	}
	N = ay
	Z = bu
L:
	dR = m.G1
	if dR == 0 {
		goto M
	}
	aA = N
	aB = Z
	f = L
	q = B
	C = i
N:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(n == 3) != 0 {
		goto O
	}
	R = h
P:
	dV = m.G1
	if dV == 0 {
		goto Q
	}
	aF = aA
	aG = aB
	aH = f
	aI = q
	aV = R
	aJ = C
R:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(n == 4) != 0 {
		goto S
	}
T:
	d6 = m.G1
	if d6 == 0 {
		goto U
	}
	bQ = aF
V:
	r = bQ
	aK = aG
	aa = aH
	O = aI
	al = aV
	ab = aJ
c:
	d8 = m.G1
	if d8 == 0 {
		goto W
	}
	ac = aK
X:
	ea = m.G1
	if ea == 0 {
		goto Y
	}
	ae = c
	aP = r
	aQ = O
Z:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(n == 5) != 0 {
		goto aa
	}
	aR = ae
ab:
	eH = m.G1
	if eH != 0 {
		goto ac
	}
	b3 = aR >> 1
ad:
	aS = b3
	b4 = aP
	b5 = aQ
ae:
	eI = m.G1
	if eI == 0 {
		goto af
	}
	Q = aS
	ag = b4
	ah = ac
	ai = aa
	aj = b5
	am = al
	ak = ab
b:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(n == 6) != 0 {
		goto ag
	}
ah:
	eL = m.G1
	if eL == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 36
	cd = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+24))
	eV = *(*float64)(unsafe.Add(a, uint32(l)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g = ce
	D = ck
	aW = cj
	aX = cf
	E = cg
	F = ch
	h = eV
	i = ci
	goto j
a:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = y
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(o))) = s
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = x
	*(*float64)(unsafe.Add(a, uint32(o)+28)) = z
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 36
	m.StepsLeft = b
	return 0
k:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	n = cr
	goto l
m:
	ct = m.G0
	aY = ct - 32
	m.G0 = aY
	A = base.B2i32(g == 0)
	e = aY
	goto n
o:
	if A != 0 {
		Q = g
		ag = D
		ah = A
		ai = E
		aj = F
		am = h
		ak = i
		goto b
	}
	if g&3 != 0 {
		Q = g
		ag = D
		ah = A
		ai = E
		aj = F
		am = h
		ak = i
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	if cv&31 != 12 {
		Q = g
		ag = D
		ah = A
		ai = E
		aj = F
		am = h
		ak = i
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a0 = aZ & -2
	an = a0
	S = a0
	G = aZ
	goto p
q:
	H = an
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = base.B2i32(H == 25600644)
	if H == 25600644 {
		ar = H
		B = a1
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if ao != 0 {
		H = ao
		goto aj
	}
	ap = ao
	aq = a1
	goto r
s:
	m.StepsLeft = b - 1
	Fn5081(m, S, 25600644)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		s = g
		t = ap
		u = S
		v = G
		w = aq
		z = h
		x = i
		y = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a3 = g + 20
	if G&1 == 0 {
		goto ak
	}
	as = a3
al:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	c = as
	T = base.B2i32(cC&128 == 0)
	goto x
ak:
	cB = *(*int32)(unsafe.Add(a, uint32(a3)))
	as = cB
	goto al
y:
	a4 = cD
	goto z
A:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(n == 1) != 0 {
		goto am
	}
an:
	goto B
am:
	U = 0
	cF = m.G1
	if cF == 2 {
		goto ao
	}
	d = c
	a5 = U
	a6 = U
	aU = float64(0)
ap:
	cN = m.G1
	if cN == 2 {
		goto aq
	}
	a7 = U
ar:
	cU = m.G1
	if cU == 0 {
		goto as
	}
	W = a5
	ba = U
	k = a6
at:
	cW = m.G1
	if cW == 0 {
		goto au
	}
	av = W
av:
	c0 = m.G1
	bj = 0
	if base.B2i32(c0 == bj)|base.B2i32(a7 == bj) != 0 {
		goto aw
	}
	b7 = aU
ax:
	c2 = m.G1
	if c2 == 0 {
		goto ay
	}
d:
	c8 = m.G1
	if c8 == 0 {
		goto az
	}
e:
	bl = 1
	di = m.G1
	if di == bl {
		s = c
		t = ar
		u = T
		v = G
		w = B
		z = h
		x = i
		y = bl
		goto a
	}
	goto an
ao:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 20
	cJ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(V)))
	cL = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eW = *(*float64)(unsafe.Add(a, uint32(V)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d = cK
	a5 = cM
	a6 = cL
	aU = eW
	goto ap
aA:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(X))) = d
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(X)+12)) = aU
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 20
	goto e
aq:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	a7 = cT
	goto ar
as:
	cV = m.G0
	a8 = cV - 16
	m.G0 = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	W = a9
	ba = a9 & 4
	k = a8
	goto at
au:
	if ba != 0 {
		goto d
	}
	if W&2 != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W | 2
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bb = 63
	bc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	I = at&bb - bc + int32(uint32(at)>>12)&31*3600 + int32(uint32(at)>>6)&bb*60
	bd = 86400
	if 86399 < uint32(I) {
		goto aC
	}
	be = I
aD:
	if I < 0 {
		goto aE
	}
	au = be
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = au
	bf = au
	bg = bc
aG:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = bf + bg
	if bh < 0 {
		goto aH
	}
	bi = base.B2i32(86399 < uint32(bh))
aI:
	av = cZ + bi
	goto av
aB:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bf = cY
	bg = cX
	goto aG
aC:
	be = I - bd
	goto aD
aE:
	au = I + bd
	goto aF
aH:
	bi = -1
	goto aI
aw:
	m.StepsLeft = b - 1
	eX = Fn486(m, d)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aA
	}
	b7 = eX
	goto ax
ay:
	bk = 4
	m.StepsLeft = b - 1
	Fn484(m, av, b7, k+12, k+8, k+bk)
	a = m.M
	b = m.StepsLeft
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = c4 | bk
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c5&131071 | c6<<22 | c7<<17
	goto d
az:
	m.G0 = k + 16
	goto e
C:
	bm = 1
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = bn
	K = base.B2i32(bn&bm == 0)
	aw = bm
	goto D
E:
	ay = J
	bu = K
	L = 0
	goto J
F:
	dm = m.G1
	if dm == 2 {
		goto aJ
	}
	Y = J
aK:
	dt = m.G1
	du = m.G1
	if du == 2 {
		goto aL
	}
	bo = 0
aM:
	if base.B2i32(dt == 0)|base.B2i32(bo == 0) != 0 {
		goto aN
	}
	bp = Y
aO:
	dD = m.G1
	if dD == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dO = m.G1
	if dO == 1 {
		s = c
		t = J
		u = K
		v = aw
		w = B
		z = h
		x = i
		y = 2
		goto a
	}
	ax = bs
	goto G
aJ:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	Y = ds
	goto aK
aQ:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	br = 4
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + br
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = Y
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + br
	bs = 0
	goto f
aL:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bo = dA
	goto aM
aN:
	m.StepsLeft = b - 1
	dB = Fn5939(m, Y, 2887)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto aQ
	}
	bp = dB
	goto aO
aP:
	bq = 1
	bs = bp<<(uint(bq)%32) | bq
	goto f
H:
	bt = J
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	N = bv
	Z = bv & 128
	goto L
M:
	if Z != 0 {
		aF = N
		aG = Z
		aH = L
		aI = B
		aV = h
		aJ = i
		goto R
	}
	bw = N & 1
	if bw != 0 {
		r = N
		aK = bw
		aa = L
		O = B
		al = h
		ab = i
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bx = int32(uint32(az) >> 17)
	aA = az
	aB = bx
	f = int32(uint32(az)>>22) & 15
	q = bx & 31
	C = dS
	goto N
O:
	m.StepsLeft = b - 1
	eY = Fn483(m, c)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		s = c
		t = aA
		u = aB
		v = f
		w = q
		z = h
		x = C
		y = 3
		goto a
	}
	R = eY
	goto P
Q:
	by = e + 28
	bz = e + 24
	dW = base.B2i32(f < 3)
	j = C - dW
	if base.F64_eq(R, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto aR
	}
	if f < 3 {
		goto aS
	}
	aD = f
aT:
	d0 = base.I32_div_s(aD*979-2919, int32(32))
	bF = j * 1461
	bG = 2
	if j < 0 {
		goto aU
	}
	bH = int32(uint32(bF) >> (uint(bG) % 32))
aV:
	if j < 0 {
		goto aW
	}
	d2 = base.I32_div_u_s(j, int32(100))
	aE = d2
aX:
	bJ = q + d0 + bH - aE + aE>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(bJ), R) != 0 {
		goto aY
	}
	bM = bJ
	bN = 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(bz))) = bN
	*(*int32)(unsafe.Add(a, uint32(by))) = bM
a0:
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d3
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = bO | 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	r = bP
	aK = bO
	aa = f
	O = q
	al = R
	ab = C
	goto c
aR:
	if f < 3 {
		goto a1
	}
	bA = f
a2:
	dX = base.I32_div_s(bA*979-2919, int32(32))
	bB = j * 1461
	bC = 2
	if j < 0 {
		goto a3
	}
	bD = int32(uint32(bB) >> (uint(bC) % 32))
a4:
	if j < 0 {
		goto a5
	}
	dZ = base.I32_div_u_s(j, int32(100))
	aC = dZ
a6:
	*(*int32)(unsafe.Add(a, uint32(by))) = q + dX + bD - aC + aC>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(bz))) = 1
	goto a0
a1:
	bA = f + 12
	goto a2
a3:
	bD = bB >> (uint(bC) % 32)
	goto a4
a5:
	bE = -1
	dY = base.I32_div_u_s(j^bE, int32(100))
	aC = dY ^ bE
	goto a6
aS:
	aD = f + 12
	goto aT
aU:
	bH = bF >> (uint(bG) % 32)
	goto aV
aW:
	bI = -1
	d1 = base.I32_div_u_s(j^bI, int32(100))
	aE = d1 ^ bI
	goto aX
aY:
	bK = 0
	if f < 3 {
		goto a7
	}
	bL = bK
a8:
	bM = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(C+bL+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(aD+1), float64(30.6001)))), base.F64_convert_i32_s(q)), float64(-1524)))
	bN = bK
	goto aZ
a7:
	bL = -1
	goto a8
S:
	m.StepsLeft = b - 1
	Fn489(m, c)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		s = c
		t = aF
		u = aG
		v = aH
		w = aI
		z = aV
		x = aJ
		y = 4
		goto a
	}
	goto T
U:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	bQ = d7
	goto V
W:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d9
	ac = base.B2i32(r&128 == 0)
	goto X
Y:
	if ac == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	bV = 1
	bW = r
	bX = O
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	aS = bV
	b4 = bW
	b5 = bX
	goto ae
bb:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	ae = aO
	aP = ad
	aQ = aN
	goto Z
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ad
	aO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aO&1 == 0 {
		goto bb
	}
	bV = aO
	bW = ad
	bX = aN
	goto ba
bc:
	*(*int32)(unsafe.Add(a, uint32(c))) = r | 2
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bR = 63
	ec = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bS = aL&bR - ec
	P = bS + int32(uint32(aL)>>12)&31*3600 + int32(uint32(aL)>>6)&bR*60
	bT = 86400
	if 86399 < uint32(P) {
		goto bd
	}
	bU = P
be:
	if P < 0 {
		goto bf
	}
	aM = bU
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	ad = aM
	aN = bS
	goto g
a9:
	if r&2 == 0 {
		goto bc
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ad = eb
	aN = O
	goto g
bd:
	bU = P - bT
	goto be
bf:
	aM = P + bT
	goto bg
aa:
	ee = m.G1
	if ee == 2 {
		goto bh
	}
	af = ae
bi:
	el = m.G1
	em = m.G1
	if em == 2 {
		goto bj
	}
	bY = 0
bk:
	if base.B2i32(el == 0)|base.B2i32(bY == 0) != 0 {
		goto bl
	}
	bZ = af
bm:
	ev = m.G1
	if ev == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eG = m.G1
	if eG == 1 {
		s = ae
		t = aP
		u = ac
		v = aa
		w = aQ
		z = al
		x = ab
		y = 5
		goto a
	}
	aR = b2
	goto ab
bh:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	af = ek
	goto bi
bo:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	b1 = 4
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + b1
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = af
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + b1
	b2 = 0
	goto h
bj:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bY = es
	goto bk
bl:
	m.StepsLeft = b - 1
	et = Fn5939(m, af, 2887)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto bo
	}
	bZ = et
	goto bm
bn:
	b0 = 1
	b2 = bZ<<(uint(b0)%32) | b0
	goto h
ac:
	b3 = aR
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aS
	m.StepsLeft = b - 1
	b8 = Fn8515(m, 28506904, e, 24)
	a = m.M
	b = m.StepsLeft
	b6 = base.I32_wrap_i64(int64(uint64(b8)>>32) ^ b8)
	m.G0 = e + 32
	aT = 1
	m.StepsLeft = b
	return (b6&1073741823|int32(uint32(b6)>>(uint(aT)%32))&1073741824)<<(uint(aT)%32) | aT
ag:
	m.StepsLeft = b - 1
	Fn5082(m, Q, 25261287)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		s = Q
		t = ag
		u = ah
		v = ai
		w = aj
		z = am
		x = ak
		y = 6
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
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
	a9 = Fn9951(m, 25247702, 5)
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
	*(*int32)(unsafe.Add(a, _consts[5])) = W
	goto at
m:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = E
	q = f + 48
	goto n
o:
	X = 1
	m.StepsLeft = b - 1
	be = Fn10839(m, w, F, X, q)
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
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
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
	bl = Fn9951(m, 25234511, 5)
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
	*(*int32)(unsafe.Add(a, _consts[6])) = Y
	goto ax
y:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 1
	I = f + 32
	goto z
A:
	an = 1
	m.StepsLeft = b - 1
	bq = Fn10839(m, c, H, an, I)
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
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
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
	bw = Fn9951(m, 25283114, 3)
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
	*(*int32)(unsafe.Add(a, _consts[7])) = Z
	goto aB
I:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	K = f + 16
	goto J
K:
	ap = 1
	m.StepsLeft = b - 1
	bB = Fn10839(m, c, J, ap, K)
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
	bE = *(*int32)(unsafe.Add(a, _consts[8]))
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
	bH = Fn9951(m, 25332830, 3)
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
	*(*int32)(unsafe.Add(a, _consts[8])) = aa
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
	bN = Fn7412(m, r)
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
	bS = Fn7412(m, d)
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
	cd = *(*int32)(unsafe.Add(a, _consts[9]))
	P = cd
	Q = az ^ D - az
	goto aP
aQ:
	ad = 1
	m.StepsLeft = b - 1
	cf = Fn4179(m, P, ad, ad)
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
	cv = Fn10839(m, E, s, 3, f)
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
func Fn603(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cR, cS, cT, cU, cV, t, cW, cX, cY, cZ, c0, c1, c2, I, by int32
	var y, bz, z, r, A, c3, c4, c5, c6, c7, c8, c9, f, da, db, bA int32
	var dc, bB, aR, bC, dd, de, ah, d, df, dg, aS, bD, dh, bE, di, dj int32
	var bF, dk, J, dl, bG, K, dm, dn, do, dp, dq, C, dr, ds, dt, du int32
	var dv, dw, ai, aT, aU, aV, aW, bH, dx, dy, dz, dA, dB, dC, dD, bI int32
	var dE, dF, aX, dG, bJ, dH, dI, bK, dJ, dK, dL, dM, dN, dO, dP, D int32
	var dQ, dR, dS, bL, dT, aY, dU, c, L, dV, dW, bM, bN, aZ, N, E int32
	var dX, O, bO, a0, a1, a2, dY, bP, dZ, d0, bQ, bR, d1, aj, d2, bS int32
	var a3, P, ak, e, d3, a4, d4, d5, d6, d7, d8, Q, d9, ea, eb, ec int32
	var R, p, bT, bU, ed, ee, ef, eg, eh, ei, ej, al, ek, el, bV, em int32
	var am, F, en, bW, bX, eo, ep, an, eq, er, S, es, et, bY, eu, ao int32
	var ev, bZ, b0, b1, ew, ex, b2, b3, ey, a5, ez, eA, a6, a7, a8, eB int32
	var eC, eD, eE, eF, eG, T, eH, eI, eJ, eK, eL, ap, b4, b5, b6, aq int32
	var b7, U, b8, eM, ar, as, eN, eO, eP, eQ, eR, V, u, v, eS, a9 int32
	var eT, eU, eV, eW, eX, at, eY, eZ, e0, e1, au, ba, b9, ca, e2, e3 int32
	var e4, e5, e6, e7, e8, cb, e9, fa, fb, bb, bc, fc, cc, fd, fe, cd int32
	var ff, fg, fh, fi, fj, fk, fl, av, fm, fn, fo, ce, fp, B, fq, bd int32
	var fr, fs, ft, fu, fv, aw, fw, fx, fy, fz, ax, be, cf, cg, fA, fB int32
	var fC, fD, fE, fF, fG, ch, fH, fI, fJ, bf, bg, fK, ci, fL, fM, cj int32
	var fN, fO, fP, fQ, fR, fS, fT, ay, fU, fV, fW, ck, fX, az, fY, cl int32
	var fZ, f0, f1, f2, f3, cm, f4, f5, aA, cn, f6, f7, f8, f9, ga, gb int32
	var gc, co, gd, ge, aB, aC, gf, cp, gg, gh, cq, gi, gj, gk, gl, gm int32
	var gn, gp, cr, gq, gr, gs, cs, gt, aD, gu, gv, gw, bh, gx, gy, ct int32
	var cu, bi, W, G, gz, X, cv, bj, bk, bl, gA, gB, gC, cw, Y, gD int32
	var gE, cx, bm, Z, aa, gF, gG, gH, gI, gJ, gK, cy, gL, gM, aE, aF int32
	var gN, gO, gP, gQ, gR, gS, gT, cz, gU, gV, gW, cA, gX, gY, gZ, g0 int32
	var g1, g2, g3, cB, g4, g5, g6, g7, g8, bn, cC, aG, bo, bp, bq, br int32
	var bs, g9, H, ab, ac, ad, ae, af, ha, hb, hc, aH, aI, aJ, aK, aL int32
	var aM, hd, cD, he, hf, hg, hh, hi, hj, hk, cE, hl, hm, hn, ho, hp int32
	var hq, hr, cF, hs, ht, bt, hu, cG, cH, hv, hw, hx, hy, hz, hA, hB int32
	var cI, hC, hD, hE, hF, hG, hH, hI, bu, cJ, cK, cL, cM, cN, hJ, hK int32
	var hL, g, h, i, j, k, l, n, hM, hN, hO, hP, hQ, hR, w, hS int32
	var hT, hU int32
	var hV, s, hW, bv, hX, hY, aN, hZ, bw, aO, cO, q, h0, h1, aP, cP int64
	var bx, ag, aQ, cQ, o int64
	x = 0
	cR = m.G1
	if cR == 2 {
		goto l
	}
	I = l0
	by = x
	y = x
	bz = x
	z = x
	r = x
	s = 0
	A = x
m:
	c3 = m.G1
	if c3 == 2 {
		goto n
	}
	f = x
o:
	da = m.G1
	if da == 0 {
		goto p
	}
	ah = by
	d = bz
q:
	df = m.G1
	if df == 0 {
		goto r
	}
	J = ah
s:
	dl = m.G1
	bG = 0
	if base.B2i32(dl == bG)|base.B2i32(f == bG) != 0 {
		goto t
	}
	aY = I
u:
	dU = m.G1
	if dU == 0 {
		aG = aY
		bo = J
		bp = y
		bq = z
		br = r
		bx = s
		bs = A
		goto f
	}
	c = aY
	L = J
v:
	dV = m.G1
	if dV == 0 {
		goto w
	}
	aZ = L
	N = y
	E = z
x:
	dX = m.G1
	if dX == 0 {
		goto y
	}
	a1 = aZ
	a2 = A
z:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
B:
	d0 = m.G1
	if d0 == 0 {
		goto C
	}
	bQ = a1
	bR = a2
D:
	d1 = m.G1
	if d1 == 0 {
		goto E
	}
	P = bQ
	ak = N
	e = bR
F:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
H:
	eL = m.G1
	if eL == 0 {
		goto I
	}
	b5 = ak
	b6 = E
	cO = s
J:
	aq = P
	b7 = b5
	U = b6
	b8 = r
	q = cO
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = m.G1
	if eM == 0 {
		goto L
	}
	ar = b7
	as = b8
M:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
O:
	eP = m.G1
	if eP == 0 {
		goto P
	}
	V = aq
	u = ar
	v = as
Q:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	B = U
S:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
	az = V
U:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
	aD = az
W:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	bh = aD
Y:
	gx = m.G1
	if gx == 0 {
		goto Z
	}
	bi = bh
	W = u
	G = B
aa:
	gz = m.G1
	if gz == 0 {
		goto ab
	}
	bk = bi
	bl = v
ac:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(f == 8) != 0 {
		goto ad
	}
ae:
	gC = m.G1
	if gC == 0 {
		goto af
	}
	cw = bk
	Y = bl
ag:
	gD = m.G1
	if gD == 0 {
		goto ah
	}
	Z = cw
	aa = W
ai:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(f == 9) != 0 {
		goto aj
	}
ak:
	g8 = m.G1
	if g8 == 0 {
		goto al
	}
	cC = G
	cP = q
am:
	aG = c
	bo = Z
	bp = aa
	bq = cC
	br = Y
	bx = cP
	bs = e
f:
	g9 = m.G1
	if g9 == 0 {
		goto an
	}
	H = aG
	ab = bo
	ac = bp
	ad = bq
	ae = br
	ag = bx
	af = bs
c:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(f == 10) != 0 {
		goto ao
	}
ap:
	hc = m.G1
	if hc == 0 {
		goto aq
	}
	aH = H
	aI = ab
	aJ = ac
	aK = ad
	aL = ae
	aQ = ag
	aM = af
g:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(f == 11) != 0 {
		goto ar
	}
as:
	hI = m.G1
	if hI == 0 {
		goto at
	}
	bu = aH
	cJ = aI
	cK = aJ
	cL = aK
	cM = aL
	cQ = aQ
	cN = aM
au:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(f == 12) != 0 {
		goto av
	}
aw:
	hL = m.G1
	if hL == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 36
	cV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	cX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	hV = *(*int64)(unsafe.Add(a, uint32(t)+24))
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	I = cW
	by = c2
	y = cX
	bz = cY
	z = cZ
	r = c0
	s = hV
	A = c1
	goto m
a:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = n
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = l
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 36
	m.StepsLeft = b
	return 0
n:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	f = c9
	goto o
p:
	db = m.G0
	bA = db - 32
	m.G0 = bA
	dc = m.G0
	bB = 16
	aR = dc - bB
	m.G0 = aR
	m.StepsLeft = b - 1
	bC = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bC
	dd = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	m.StepsLeft = b - 1
	de = Fn10786(m, dd)
	a = m.M
	b = m.StepsLeft
	m.G0 = aR + bB
	ah = base.B2i32(de != 0)
	d = bA
	goto q
r:
	if ah != 0 {
		c = I
		L = ah
		goto v
	}
	dg = m.G0
	aS = dg - 16
	m.G0 = aS
	m.StepsLeft = b - 1
	bD = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bD
	dh = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	m.StepsLeft = b - 1
	bE = Fn10810(m, dh)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		goto ay
	}
	bF = 0
az:
	m.G0 = aS + 16
	m.StepsLeft = b - 1
	dk = Fn9959(m, bF)
	a = m.M
	b = m.StepsLeft
	J = dk
	goto s
ay:
	di = *(*int32)(unsafe.Add(a, uint32(bE+8)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+32)))
	bF = dj
	goto az
t:
	K = 0
	dm = m.G1
	if dm == 2 {
		goto aA
	}
	ai = I
	aT = J
	aU = K
	aV = K
	aW = K
	bH = K
aB:
	dx = m.G1
	if dx == 2 {
		goto aC
	}
	bI = K
aD:
	dE = m.G1
	if dE == 0 {
		goto aE
	}
	aX = bH
aF:
	dG = m.G1
	bJ = 0
	if base.B2i32(dG == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aG
	}
	bK = ai
aH:
	dJ = m.G1
	if dJ == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dT = m.G1
	if dT == 1 {
		g = I
		h = J
		i = y
		j = z
		k = r
		o = s
		l = A
		n = 0
		goto a
	}
	aY = bL
	goto u
aA:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 24
	dq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	ds = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	du = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ai = dr
	aT = ds
	aU = dt
	aV = du
	aW = dv
	bH = dw
	goto aB
aJ:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ai
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = aX
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 24
	bL = 0
	goto h
aC:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bI = dD
	goto aD
aE:
	m.StepsLeft = b - 1
	dF = Fn5252(m)
	a = m.M
	b = m.StepsLeft
	aX = dF
	goto aF
aG:
	m.StepsLeft = b - 1
	dH = Fn4875(m, ai, aT, aU, aV, aW, aX)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aJ
	}
	bK = dH
	goto aH
aI:
	bL = bK
	goto h
w:
	if c == 0 {
		H = c
		ab = L
		ac = y
		ad = z
		ae = r
		ag = s
		af = A
		goto c
	}
	if c&3 != 0 {
		H = c
		ab = L
		ac = y
		ad = z
		ae = r
		ag = s
		af = A
		goto c
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if dW&31 != 12 {
		H = c
		ab = L
		ac = y
		ad = z
		ae = r
		ag = s
		af = A
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = bM & -2
	aZ = bN
	N = bN
	E = bM
	goto x
y:
	O = aZ
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = base.B2i32(O == 25612340)
	if O == 25612340 {
		bQ = O
		bR = bO
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(O)+52))
	if a0 != 0 {
		O = a0
		goto aK
	}
	a1 = a0
	a2 = bO
	goto z
A:
	m.StepsLeft = b - 1
	Fn5081(m, N, 25612340)
	a = m.M
	b = m.StepsLeft
	bP = 1
	dZ = m.G1
	if dZ == bP {
		g = c
		h = a1
		i = N
		j = E
		k = r
		o = s
		l = a2
		n = bP
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aj = c + 20
	if E&1 != 0 {
		goto aL
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	bS = d2
aM:
	a3 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if a3 == 0 {
		aH = c
		aI = a3
		aJ = N
		aK = E
		aL = r
		aQ = s
		aM = aj
		goto g
	}
	P = a3
	ak = d + 16
	e = aj
	goto F
aL:
	bS = aj
	goto aM
G:
	a4 = 0
	d4 = m.G1
	if d4 == 2 {
		goto aN
	}
	R = ak
	p = P
	bT = a4
	bU = a4
	bv = 0
aO:
	ed = m.G1
	if ed == 2 {
		goto aP
	}
	al = a4
aQ:
	ek = m.G1
	if ek == 0 {
		goto aR
	}
	am = bT
	F = bU
aS:
	en = m.G1
	bW = 0
	if base.B2i32(en == bW)|base.B2i32(al == bW) != 0 {
		goto aT
	}
	aN = bv
aU:
	ep = m.G1
	if ep != 0 {
		goto aV
	}
	an = base.B2i32(aN < 0)
aW:
	eq = m.G1
	if eq == 0 {
		goto aX
	}
	S = an
aY:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(al == 1) != 0 {
		goto aZ
	}
	ao = F
a0:
	ev = m.G1
	bZ = 0
	if base.B2i32(ev == bZ)&base.B2i32(bZ <= ao) != 0 {
		b2 = S
		b3 = ao
		goto a1
	}
	b0 = S
	b1 = ao
a2:
	ew = m.G1
	if ew == 0 {
		goto a3
	}
	b2 = b0
	b3 = b1
a1:
	ey = m.G1
	if ey == 0 {
		goto a4
	}
a5:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(al == 2) != 0 {
		goto a6
	}
b:
	eK = m.G1
	if eK == 1 {
		g = c
		h = P
		i = ak
		j = E
		k = r
		o = s
		l = e
		n = 2
		goto a
	}
	goto H
aN:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 24
	d8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	ea = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hW = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = d9
	p = ec
	bT = ea
	bU = eb
	bv = hW
	goto aO
d:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = a8
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(T))) = R
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = a7
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = bw
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 24
	goto b
aP:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	al = ej
	goto aQ
aR:
	if p != 0 {
		bV = p + 44
		base.MemoryFill(m, bV, int32(0), int32(1024))
		em = *(*int32)(unsafe.Add(a, uint32(p)+4))
		am = em
		F = bV
		goto aS
	}
	m.StepsLeft = b - 1
	el = Fn5307(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(el))) = 28
	hX = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(R))) = hX
	goto b
aT:
	bX = 0
	m.StepsLeft = b - 1
	hY = Fn12443(m, am, 0, bX)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		a6 = am
		a7 = F
		bw = bv
		a8 = bX
		goto d
	}
	aN = hY
	goto aU
aV:
	an = am
	goto aW
aX:
	if an != 0 {
		b0 = an
		b1 = F
		goto a2
	}
	er = *(*int32)(unsafe.Add(a, uint32(p)+4))
	S = er
	goto aY
aZ:
	m.StepsLeft = b - 1
	et = Fn12446(m, S, F, 1024)
	a = m.M
	b = m.StepsLeft
	bY = 1
	eu = m.G1
	if eu == bY {
		a6 = S
		a7 = F
		bw = aN
		a8 = bY
		goto d
	}
	ao = et
	goto a0
a3:
	hZ = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(R))) = hZ
	ex = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ex | 2
	goto b
a4:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = a5
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = a5
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = a5
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn248(m, R, p)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		a6 = b2
		a7 = b3
		bw = aN
		a8 = 2
		goto d
	}
	goto b
I:
	aO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aO
	ap = base.I32_wrap_i64(aO)
	b4 = base.B2i32(ap == 0)
	if ap == 0 {
		aG = c
		bo = P
		bp = b4
		bq = ap
		br = r
		bx = aO
		bs = e
		goto f
	}
	b5 = b4
	b6 = ap
	cO = aO
	goto J
L:
	h0 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h0
	ar = d + 16
	as = d + 8
	goto M
N:
	m.StepsLeft = b - 1
	Fn243(m, ar, aq, as)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		g = c
		h = aq
		i = ar
		j = U
		k = as
		o = q
		l = e
		n = 3
		goto a
	}
	goto O
P:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = eR
	u = eQ
	v = base.I32_wrap_i64(int64(uint64(q) >> 32))
	goto Q
R:
	a9 = 0
	eT = m.G1
	if eT == 2 {
		goto a7
	}
	au = U
	ba = v
	b9 = a9
	ca = a9
a8:
	e2 = m.G1
	if e2 == 2 {
		goto a9
	}
	cb = a9
ba:
	e9 = m.G1
	if e9 == 0 {
		goto bb
	}
	bb = b9
	bc = ca
bc:
	fc = m.G1
	cc = 0
	if base.B2i32(fc == cc)|base.B2i32(cb == cc) != 0 {
		goto bd
	}
	cd = au
be:
	ff = m.G1
	if ff == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fp = m.G1
	if fp == 1 {
		g = c
		h = V
		i = u
		j = U
		k = v
		o = q
		l = e
		n = 4
		goto a
	}
	B = ce
	goto S
a7:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 16
	eX = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(at)))
	eZ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = eY
	ba = eZ
	b9 = e1
	ca = e0
	goto a8
bg:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = 0
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(av))) = au
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bb
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 16
	ce = 0
	goto i
a9:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	cb = e8
	goto ba
bb:
	fa = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	fb = Fn4584(m)
	a = m.M
	b = m.StepsLeft
	bb = fa
	bc = fb
	goto bc
bd:
	m.StepsLeft = b - 1
	fd = Fn9478(m, bb, au, ba, bc)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bg
	}
	cd = fd
	goto be
bf:
	ce = cd
	goto i
T:
	bd = 0
	fr = m.G1
	if fr == 2 {
		goto bh
	}
	ax = u
	be = V
	cf = bd
	cg = bd
bi:
	fA = m.G1
	if fA == 2 {
		goto bj
	}
	ch = bd
bk:
	fH = m.G1
	if fH == 0 {
		goto bl
	}
	bf = cf
	bg = cg
bm:
	fK = m.G1
	ci = 0
	if base.B2i32(fK == ci)|base.B2i32(ch == ci) != 0 {
		goto bn
	}
	cj = ax
bo:
	fN = m.G1
	if fN == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fX = m.G1
	if fX == 1 {
		g = c
		h = V
		i = u
		j = B
		k = v
		o = q
		l = e
		n = 5
		goto a
	}
	az = ck
	goto U
bh:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 16
	fv = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(aw)))
	fx = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = fw
	be = fx
	cf = fz
	cg = fy
	goto bi
bq:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = 0
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bf
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 16
	ck = 0
	goto j
bj:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	ch = fG
	goto bk
bl:
	fI = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	fJ = Fn4584(m)
	a = m.M
	b = m.StepsLeft
	bf = fI
	bg = fJ
	goto bm
bn:
	m.StepsLeft = b - 1
	fL = Fn9478(m, bf, ax, be, bg)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		goto bq
	}
	cj = fL
	goto bo
bp:
	ck = cj
	goto j
V:
	cl = 0
	fZ = m.G1
	if fZ == 2 {
		goto br
	}
	aA = az
	cn = cl
bs:
	f6 = m.G1
	if f6 == 2 {
		goto bt
	}
	co = cl
bu:
	gd = m.G1
	if gd == 0 {
		goto bv
	}
	aC = cn
bw:
	gf = m.G1
	cp = 0
	if base.B2i32(gf == cp)|base.B2i32(co == cp) != 0 {
		goto bx
	}
	cq = aA
by:
	gi = m.G1
	if gi == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gt = m.G1
	if gt == 1 {
		g = c
		h = az
		i = u
		j = B
		k = v
		o = q
		l = e
		n = 6
		goto a
	}
	aD = cs
	goto W
br:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 8
	f3 = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(cm)))
	f5 = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	aA = f4
	cn = f5
	goto bs
bA:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aA
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = aC
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 8
	cs = 0
	goto k
bt:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	co = gc
	goto bu
bv:
	ge = m.G0
	aB = ge - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aB))) = B
	aC = aB
	goto bw
bx:
	m.StepsLeft = b - 1
	gg = Fn3971(m, 2, aC)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto bA
	}
	cq = gg
	goto by
bz:
	m.G0 = aC + 16
	cs = cq
	goto k
X:
	m.StepsLeft = b - 1
	gv = Fn11038(m, aD)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		g = c
		h = aD
		i = u
		j = B
		k = v
		o = q
		l = e
		n = 7
		goto a
	}
	bh = gv
	goto Y
Z:
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if gy&31 != 12 {
		bu = c
		cJ = bh
		cK = u
		cL = B
		cM = v
		cQ = q
		cN = e
		goto au
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cu = ct & -2
	bi = cu
	W = cu
	G = ct
	goto aa
ab:
	X = bi
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = base.B2i32(X == 25612340)
	if X == 25612340 {
		cw = X
		Y = cv
		goto ag
	}
	bj = *(*int32)(unsafe.Add(a, uint32(X)+52))
	if bj != 0 {
		X = bj
		goto bB
	}
	bk = bj
	bl = cv
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5081(m, W, 25612340)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		g = c
		h = bk
		i = W
		j = G
		k = bl
		o = q
		l = e
		n = 8
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if G&1 != 0 {
		goto bC
	}
	gE = *(*int32)(unsafe.Add(a, uint32(e)))
	cx = gE
bD:
	bm = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if bm == 0 {
		aH = c
		aI = bm
		aJ = W
		aK = G
		aL = Y
		aQ = q
		aM = e
		goto g
	}
	Z = bm
	aa = d + 16
	goto ai
bC:
	cx = e
	goto bD
aj:
	gG = m.G1
	if gG == 2 {
		goto bE
	}
	aE = aa
	aF = Z
bF:
	gN = m.G1
	if gN == 2 {
		goto bG
	}
	cz = 0
bH:
	gU = m.G1
	if gU|aF == 0 {
		goto bI
	}
	gW = m.G1
	cA = 0
	if base.B2i32(gW == cA)|base.B2i32(cz == cA) != 0 {
		goto bJ
	}
e:
	g7 = m.G1
	if g7 == 1 {
		g = c
		h = Z
		i = aa
		j = G
		k = Y
		o = q
		l = e
		n = 9
		goto a
	}
	goto ak
bE:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 8
	gK = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(cy)))
	gM = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	aE = gL
	aF = gM
	goto bF
bK:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = 0
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aE
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = aF
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 8
	goto e
bG:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	cz = gT
	goto bH
bI:
	m.StepsLeft = b - 1
	gV = Fn5307(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gV))) = 28
	h1 = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(aE))) = h1
	goto e
bJ:
	m.StepsLeft = b - 1
	Fn248(m, aE, aF)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		goto bK
	}
	goto e
al:
	aP = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aP
	bn = base.I32_wrap_i64(aP)
	if bn != 0 {
		aq = Z
		b7 = aa
		U = bn
		b8 = Y
		q = aP
		goto K
	}
	cC = bn
	cP = aP
	goto am
an:
	m.G0 = d + 32
	m.StepsLeft = b
	return aG
ao:
	m.StepsLeft = b - 1
	Fn5082(m, H, 25237821)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		g = H
		h = ab
		i = ac
		j = ad
		k = ae
		o = ag
		l = af
		n = 10
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	cD = 0
	he = m.G1
	if he == 2 {
		goto bL
	}
	cE = cD
bM:
	hl = m.G1
	if hl == 2 {
		goto bN
	}
	cF = cD
bO:
	hs = m.G1
	if hs == 0 {
		goto bP
	}
	bt = cE
bQ:
	hu = m.G1
	cG = 0
	if base.B2i32(hu == cG)|base.B2i32(cF == cG) != 0 {
		goto bR
	}
bS:
	hw = m.G1
	if hw == 0 {
		goto bT
	}
bU:
	hH = m.G1
	if hH == 1 {
		g = aH
		h = aI
		i = aJ
		j = aK
		k = aL
		o = aQ
		l = aM
		n = 11
		goto a
	}
	goto as
bL:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	cE = hk
	goto bM
bV:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = cH
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	cI = 4
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + cI
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = bt
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + cI
	goto bU
bN:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	cF = hr
	goto bO
bP:
	ht = *(*int32)(unsafe.Add(a, _consts[12]))
	bt = ht
	goto bQ
bR:
	cH = 0
	m.StepsLeft = b - 1
	Fn5041(m, bt, 25269749, cH)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		goto bV
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	Fn5082(m, bu, 25237821)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		g = bu
		h = cJ
		i = cK
		j = cL
		k = cM
		o = cQ
		l = cN
		n = 12
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn733(m *base.Module, l0 int64) int32 {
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
	bZ = *(*int32)(unsafe.Add(a, _consts[13]))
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
	b2 = Fn627(m, aO)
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
	aR = base.B2i32(H == 25612416)
	if H == 25612416 {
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
	Fn5081(m, G, 25612416)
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
	cf = Fn627(m, c)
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
	if Y == 25612416 {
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
	Fn5081(m, t, 25612416)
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
	Fn5082(m, R, 25241833)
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
	Fn5082(m, S, 25241833)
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
	cO = *(*int32)(unsafe.Add(a, _consts[14]))
	aF = cO
	aG = ak
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5041(m, aF, 25349861, aG)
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
func Fn743(m *base.Module, l0 int32, l1 int32) int32 {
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
	ch = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ch
	dY = *(*int32)(unsafe.Add(a, uint32(ch+28)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+8)))
	m.G0 = a6 + cg
	d0 = *(*int32)(unsafe.Add(a, _consts[15]))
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
	ek = Fn5086(m, ar, 27870416)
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
	eq = Fn9993(m, co, as, T+12)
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
	cs = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = cs
	eF = *(*int32)(unsafe.Add(a, uint32(cs+28)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+8)))
	m.G0 = bb + cr
	eH = *(*int32)(unsafe.Add(a, _consts[15]))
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
	e4 = Fn5086(m, e, 27870416)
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
	e9 = Fn9996(m, r, W)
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
	fc = Fn9988(m, 0)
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
	fh = Fn9994(m, aw, W, q)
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
	Fn5184(m, aa, 25196348, 0)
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
	fP = Fn7438(m, aE, cE)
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
	gb = Fn632(m, c, k)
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
	cT = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = cT
	gg = *(*int32)(unsafe.Add(a, uint32(cT+28)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+8)))
	m.G0 = bw + cS
	gi = *(*int32)(unsafe.Add(a, _consts[16]))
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
	gD = Fn5086(m, aL, 27870416)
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
	gJ = Fn9993(m, cZ, aM, af+12)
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
	c3 = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = c3
	gY = *(*int32)(unsafe.Add(a, uint32(c3+28)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY+8)))
	m.G0 = bC + c2
	g0 = *(*int32)(unsafe.Add(a, _consts[16]))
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
	hn = Fn5086(m, g, 27870416)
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
	hs = Fn9996(m, u, ai)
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
	hv = Fn9988(m, 0)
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
	hA = Fn9994(m, aO, ai, t)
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
	Fn5184(m, am, 25196348, 0)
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
	ic = Fn7438(m, aX, aZ)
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
	ii = *(*int32)(unsafe.Add(a, _consts[17]))
	a1 = ii
	a2 = v + 16
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn5041(m, a1, 25367449, a2)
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
	in = *(*int32)(unsafe.Add(a, _consts[17]))
	a3 = in
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn5041(m, a3, 25367502, S)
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
	iG = Fn725(m, c, b8, ca)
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
func Fn771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b0 = Fn10805(m, y, V, W)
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
	Fn5215(m, Y)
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
	ci = *(*int32)(unsafe.Add(a, _consts[18]))
	z = ch
	A = ci
	goto v
w:
	az = 0
	m.StepsLeft = b - 1
	ck = Fn10839(m, c, A, az, az)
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
	cn = *(*int32)(unsafe.Add(a, _consts[19]))
	C = cn
	goto z
A:
	aB = 1
	m.StepsLeft = b - 1
	cp = Fn10839(m, c, C, aB, g)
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
	cs = *(*int32)(unsafe.Add(a, _consts[20]))
	D = cs
	goto D
E:
	aD = 0
	m.StepsLeft = b - 1
	cu = Fn10839(m, c, D, aD, aD)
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
	cx = *(*int32)(unsafe.Add(a, _consts[18]))
	F = cx
	goto H
I:
	aE = 0
	m.StepsLeft = b - 1
	cz = Fn10839(m, c, F, aE, aE)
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
	cV = Fn7592(m, h, 2)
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
	da = *(*int32)(unsafe.Add(a, _consts[20]))
	I = da
	goto P
Q:
	aO = 0
	m.StepsLeft = b - 1
	dc = Fn10839(m, H, I, aO, aO)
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
	dy = Fn7627(m, r, 5, 25250458, 3377)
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
	d8 = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	d9 = Fn4618(m)
	a = m.M
	b = m.StepsLeft
	ai = d8
	aj = d9
	goto a4
a5:
	m.StepsLeft = b - 1
	eb = Fn9478(m, ai, R, ah, aj)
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
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bl&15)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(bk)+1)) = uint8(ev)
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bl)>>4))+uint32(_consts[21]))))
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
	er = int32(*(*uint8)(unsafe.Add(a, uint32(be&bf)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(T+bc))) = uint8(er)
	an = 4
	es = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(an)%32)))+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(es)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bd+bc))))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bg&bf)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(T+3))) = uint8(et)
	bh = 2
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(an)%32)))+uint32(_consts[21]))))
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
	ey = *(*int32)(unsafe.Add(a, _consts[22]))
	ap = ey
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5041(m, ap, 25248544, 0)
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
func Fn1239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	S = 25295253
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
	df = *(*int32)(unsafe.Add(a, _consts[11]))
	aA = df
	goto aA
aB:
	m.StepsLeft = b - 1
	dh = Fn9509(m, aA, S, az, 2)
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
	dT = *(*int32)(unsafe.Add(a, _consts[11]))
	aH = dT
	goto aO
aP:
	m.StepsLeft = b - 1
	dV = Fn9478(m, aH, Z, aF, aG)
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
	ex = *(*int32)(unsafe.Add(a, _consts[11]))
	aN = ex
	goto a2
a3:
	m.StepsLeft = b - 1
	ez = Fn9478(m, aN, ai, aL, aM)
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
	eN = *(*int32)(unsafe.Add(a, _consts[23]))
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
	e6 = *(*int32)(unsafe.Add(a, _consts[9]))
	an = e6
	ao = b2 ^ B - b2
	goto be
bf:
	aQ = 1
	m.StepsLeft = b - 1
	e8 = Fn4179(m, an, aQ, aQ)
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
	fo = Fn10839(m, aw, al, ca, h)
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
func Fn1392(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bP, bQ, bR, bS, bT, j, bU, bV, bW, bX, e, d, aP, aQ, bY int32
	var bZ, b0, b1, b2, b3, b4, k, b5, b6, N, l, b7, aR, aS, O, b8 int32
	var aT, b9, ca, cb, cc, aU, aV, P, n, aW, Q, R, S, o, aX, p int32
	var q, T, U, r, cd, V, s, ce, cf, aY, W, t, aZ, X, Y, Z int32
	var u, a0, v, w, aa, cg, ch, ci, cj, ck, cl, a1, a2, ab, x, a3 int32
	var ac, ad, ae, y, a4, z, A, B, cm, cn, co, cp, cq, cr, cs, ct int32
	var a5, a6, af, C, a7, ag, ah, ai, D, a8, E, F, a9, aj, ak, al int32
	var cu, cv, cw, cx, cy, am, an, ba, cz, cA, bb, ao, bc, bd, be, ap int32
	var aq, ar, cB, cC, cD, cE, cF, as, at, bf, cG, cH, bg, au, bh, bi int32
	var av, cI, cJ, aw, ax, ay, cK, cL, cM, cN, cO, az, aA, bj, cP, cQ int32
	var bk, aB, bl, bm, cR, cS, bn, aC, aD, aE, cT, cU, cV, cW, cX, aF int32
	var aG, bo, cY, cZ, bp, aH, bq, br, c0, c1, c, f, g, c2, bs, aI int32
	var c3, c4, c5, c6, c7, bt, c8, c9, bu, bv, da, db, dc, dd, de, df int32
	var dg, bw, dh, di, bx, dj, G, h, dk, dl, by, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, bz, dv, dw, dx, bA, dy, H, dz, aJ, dA, dB, dC int32
	var dD, dE, bB, dF, dG, bC, bD, dH, dI, dJ, dK, dL, dM, dN, bE, dO int32
	var dP, bF, dQ, I, i, dR, dS, bG, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, bH, d2, d3, d4, bI, bJ, d5, aK, d6, d7, d8, d9, ea, eb, ec int32
	var bK, ed, ee, aL, J, ef, eg, eh, ei, ej, ek, el, bL, em, en, bM int32
	var eo, bN, ep, eq, er, es, et, eu, ev, ew, bO, ex, ey, ez, eA, eB int32
	var aM, aN, aO, eC, eD, eE, eF, eG, eH, K, eI, eJ, eK int32
	L = 0
	bP = m.G1
	if bP == 2 {
		goto j
	}
	e = l0
	d = l1
	aP = L
	aQ = L
k:
	bY = m.G1
	if bY == 2 {
		goto l
	}
	k = L
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	f = aP
	g = aQ
o:
	c2 = m.G1
	bs = 0
	if base.B2i32(c2 == bs)|base.B2i32(k == bs) != 0 {
		goto p
	}
	H = e
q:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	aK = d
s:
	d6 = m.G1
	if d6 == 0 {
		goto t
	}
u:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	eB = m.G1
	if eB == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 16
	bT = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = bU
	d = bX
	aP = bV
	aQ = bW
	goto k
b:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = aO
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aM
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = g
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 16
	m.StepsLeft = b
	return 0
l:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	k = b4
	goto m
n:
	b6 = m.G0
	N = b6 - 16
	m.G0 = N
	l = 0
	if e == d {
		c = l
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = 8
	aS = 127
	O = int32(uint32(b7)>>(uint(aR)%32)) & aS
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if O != int32(uint32(b8)>>(uint(aR)%32))&aS {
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
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = base.B2i32(c0 != c1)
	goto a
H:
	bn = 1
	aC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if aD != cT {
		c = bn
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if cU != cV {
		c = bn
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aD != 0 {
		goto J
	}
K:
	br = 0
L:
	c = base.B2i32(br != 0)
	goto a
G:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = base.B2i32(cR != cS)
	goto a
E:
	av = 1
	cI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cI != cJ {
		c = av
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if ax != cK {
		c = av
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if cL != cM {
		c = av
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if ax != 0 {
		goto M
	}
N:
	bm = 0
O:
	c = base.B2i32(bm != 0)
	goto a
F:
	be = 1
	ap = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if aq != cB {
		c = be
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if cC != cD {
		c = be
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if aq != 0 {
		goto P
	}
Q:
	bi = 0
R:
	c = base.B2i32(bi != 0)
	goto a
D:
	a9 = 1
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if ak != cu {
		c = a9
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if cv != cw {
		c = a9
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if ak != 0 {
		goto S
	}
T:
	bd = 0
U:
	c = base.B2i32(bd != 0)
	goto a
C:
	B = 1
	cm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cm != cn {
		c = B
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if co != cp {
		c = B
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cq != cr {
		c = B
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if cs != ct {
		c = B
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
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
	a7 = 1
	ag = a5 + a7
	ah = a6 + a7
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
	a8 = 1
	if ai == D {
		ag = ag + a8
		ah = ah + a8
		goto V
	}
	E = ai
	F = D
c:
	c = base.B2i32(F-E != 0)
	goto a
B:
	aa = 1
	cg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cg != ch {
		c = aa
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ci != cj {
		c = aa
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ck != cl {
		c = aa
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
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
	a3 = 1
	ac = a1 + a3
	ad = a2 + a3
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
	a4 = 1
	if ae == y {
		ac = ac + a4
		ad = ad + a4
		goto W
	}
	z = ae
	A = y
d:
	c = base.B2i32(A-z != 0)
	goto a
A:
	T = *(*int32)(unsafe.Add(a, uint32(e)+24))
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
	ce = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ce != cf {
		goto Z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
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
	aZ = 1
	X = T + aZ
	Y = aY + aZ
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
	a0 = 1
	if Z == u {
		X = X + a0
		Y = Y + a0
		goto aa
	}
	v = Z
	w = u
f:
	c = base.B2i32(w-v != 0)
	goto a
z:
	aT = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b9 != ca {
		c = aT
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cb != cc {
		c = aT
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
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
	aW = 1
	Q = aU + aW
	R = aV + aW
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
	aX = 1
	if S == o {
		Q = Q + aX
		R = R + aX
		goto ab
	}
	p = S
	q = o
g:
	c = base.B2i32(q-p != 0)
	goto a
e:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	V = cd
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
	am = cx
	an = cy
	ba = ak
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bb = cz - cA
	if bb != 0 {
		bd = bb
		goto U
	}
	ao = 1
	bc = ba - ao
	if bc != 0 {
		am = am + ao
		an = an + ao
		ba = bc
		goto ad
	}
	goto T
P:
	as = cE
	at = cF
	bf = aq
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bg = cG - cH
	if bg != 0 {
		bi = bg
		goto R
	}
	au = 1
	bh = bf - au
	if bh != 0 {
		as = as + au
		at = at + au
		bf = bh
		goto ae
	}
	goto Q
M:
	az = cN
	aA = cO
	bj = ax
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bk = cP - cQ
	if bk != 0 {
		bm = bk
		goto O
	}
	aB = 1
	bl = bj - aB
	if bl != 0 {
		az = az + aB
		aA = aA + aB
		bj = bl
		goto af
	}
	goto N
J:
	aF = cW
	aG = cX
	bo = aD
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bp = cY - cZ
	if bp != 0 {
		br = bp
		goto L
	}
	aH = 1
	bq = bo - aH
	if bq != 0 {
		aF = aF + aH
		aG = aG + aH
		bo = bq
		goto ag
	}
	goto K
p:
	aI = 0
	c3 = m.G1
	if c3 == 2 {
		goto ah
	}
	bu = aI
	bv = aI
ai:
	da = m.G1
	if da == 2 {
		goto aj
	}
	bw = aI
ak:
	dh = m.G1
	if dh == 0 {
		goto al
	}
	G = bu
	h = bv
am:
	dk = m.G1
	if dk == 0 {
		goto an
	}
ao:
	dl = m.G1
	by = 0
	if base.B2i32(dl == by)|base.B2i32(bw == by) != 0 {
		goto ap
	}
aq:
	dn = m.G1
	if dn == 0 {
		goto ar
	}
as:
	do = m.G1
	if do == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dy = m.G1
	if dy == 1 {
		aM = e
		aN = d
		aO = 0
		goto b
	}
	H = bA
	goto q
ah:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 8
	c7 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bu = c9
	bv = c8
	goto ai
au:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = h
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = G
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 8
	bA = 0
	goto h
aj:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bw = dg
	goto ak
al:
	di = m.G0
	bx = di - 16
	m.G0 = bx
	m.StepsLeft = b - 1
	dj = Fn7369(m, f)
	a = m.M
	b = m.StepsLeft
	G = dj
	h = bx
	goto am
an:
	if G != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5071(m, 25297003, h)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto au
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.G0 = h + 16
	bA = G
	goto h
r:
	aJ = 0
	dA = m.G1
	if dA == 2 {
		goto av
	}
	bC = aJ
	bD = aJ
aw:
	dH = m.G1
	if dH == 2 {
		goto ax
	}
	bE = aJ
ay:
	dO = m.G1
	if dO == 0 {
		goto az
	}
	I = bC
	i = bD
aA:
	dR = m.G1
	if dR == 0 {
		goto aB
	}
aC:
	dS = m.G1
	bG = 0
	if base.B2i32(dS == bG)|base.B2i32(bE == bG) != 0 {
		goto aD
	}
aE:
	dU = m.G1
	if dU == 0 {
		goto aF
	}
aG:
	dV = m.G1
	if dV == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bJ = 1
	d5 = m.G1
	if d5 == bJ {
		aM = H
		aN = d
		aO = bJ
		goto b
	}
	aK = bI
	goto s
av:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 8
	dE = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(bB)))
	dG = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = dG
	bD = dF
	goto aw
aI:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = i
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = I
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 8
	bI = 0
	goto i
ax:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bE = dN
	goto ay
az:
	dP = m.G0
	bF = dP - 16
	m.G0 = bF
	m.StepsLeft = b - 1
	dQ = Fn7369(m, f)
	a = m.M
	b = m.StepsLeft
	I = dQ
	i = bF
	goto aA
aB:
	if I != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5071(m, 25297003, i)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aI
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.G0 = i + 16
	bI = I
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	goto u
v:
	d8 = m.G1
	if d8 == 2 {
		goto aJ
	}
	aL = 25208413
	J = g
aK:
	ef = m.G1
	if ef == 2 {
		goto aL
	}
	bL = 0
aM:
	em = m.G1
	if em == 0 {
		goto aN
	}
aO:
	eo = m.G1
	bN = 0
	if base.B2i32(eo == bN)|base.B2i32(bL == bN) != 0 {
		goto aP
	}
aQ:
	eq = m.G1
	if eq == 0 {
		goto aR
	}
aS:
	eA = m.G1
	if eA == 1 {
		aM = H
		aN = aK
		aO = 2
		goto b
	}
	goto w
aJ:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 8
	ec = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(bK)))
	ee = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	aL = ed
	J = ee
	goto aK
aT:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aL
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = J
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 8
	goto aS
aL:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bL = el
	goto aM
aN:
	en = m.G0
	bM = en - 16
	m.G0 = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = J
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5069(m, aL, J)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto aT
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5072(m)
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
func Fn1768(m *base.Module, l0 int32, l1 int32) int32 {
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
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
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
	bk = Fn1756(m, c)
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
	bw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	ai = bw << 2
	if ai != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+2864)) = b + 2684
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = b + 2440
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = b + 148
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj + bz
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
func Fn1821(m *base.Module, l0 int32, l1 int32) int32 {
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
	aP = base.B2i32(D == 27705592)
	if D == 27705592 {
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
	Fn5081(m, r, 27705592)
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
	if X == 27705592 {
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
	Fn5081(m, G, 27705592)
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
	cc = Fn1768(m, K, J)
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
	cw = Fn7584(m, N)
	a = m.M
	b = m.StepsLeft
	ar = cw
	goto aK
aL:
	m.StepsLeft = b - 1
	cy = Fn9515(m, ar, N)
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
	c8 = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	c9 = Fn4584(m)
	a = m.M
	b = m.StepsLeft
	av = c8
	aw = c9
	goto aW
aX:
	m.StepsLeft = b - 1
	db = Fn9478(m, av, af, au, aw)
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
	Fn5082(m, c, 25238049)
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
	Fn5082(m, w, 25238049)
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
	dB = *(*int32)(unsafe.Add(a, _consts[26]))
	ah = dB
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5041(m, ah, 25169620, 0)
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
	dG = *(*int32)(unsafe.Add(a, _consts[27]))
	ai = dG
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5041(m, ai, 25191530, 0)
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
	Fn1888(m, aI, 0)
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
func Fn2250(m *base.Module, l0 int32, l1 int32) {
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
	Fn2389(m, e)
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
	Fn2247(m, c, d)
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
	bl = *(*int32)(unsafe.Add(a, _consts[28]))
	E = base.B2i32(bl == 0)
	goto ab
ac:
	if E != 0 {
		an = E
		goto ai
	}
	bn = *(*int32)(unsafe.Add(a, _consts[29]))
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
	bs = 28480488
	bt = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = bt - R
	bu = 28480524
	bv = *(*int32)(unsafe.Add(a, _consts[31]))
	al = bv - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = al
	am = al
	goto ah
aj:
	bx = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn2247(m, c, i)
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
	bS = *(*int32)(unsafe.Add(a, _consts[28]))
	J = base.B2i32(bS == 0)
	goto y
z:
	if J != 0 {
		aG = J
		goto F
	}
	bU = *(*int32)(unsafe.Add(a, _consts[29]))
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
	bZ = 28480488
	b0 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = b0 - W
	b1 = 28480524
	b2 = *(*int32)(unsafe.Add(a, _consts[31]))
	aE = b2 - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aE
	aF = aE
	goto E
G:
	b4 = *(*int32)(unsafe.Add(a, _consts[32]))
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
func Fn2323(m *base.Module, l0 int32) int32 {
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
	bi = Fn2303(m, e, r, -1, s, i, F, an)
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
	Fn2316(m, H, 25167726, 0)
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
	Fn2389(m, h)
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
	bQ = Fn2314(m, f)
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
	Fn2245(m, f)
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
func Fn2363(m *base.Module, l0 int32, l1 int32) int32 {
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
	bY = m.T0[S].(func(*base.Module, int32, int32, int32, int64) int32)(m, B, 27710000, 8, Z)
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
func Fn2720(m *base.Module, l0 int32) {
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
	a7 = *(*int32)(unsafe.Add(a, _consts[28]))
	x = base.B2i32(a7 == 0)
	goto o
p:
	if x != 0 {
		an = x
		goto v
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[29]))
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
	be = 28480488
	bf = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = bf - R
	bg = 28480524
	bh = *(*int32)(unsafe.Add(a, _consts[31]))
	al = bh - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = al
	am = al
	goto u
w:
	bj = *(*int32)(unsafe.Add(a, _consts[32]))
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
	bo = *(*int32)(unsafe.Add(a, _consts[28]))
	B = base.B2i32(bo == 0)
	goto E
F:
	if B != 0 {
		at = B
		goto L
	}
	bq = *(*int32)(unsafe.Add(a, _consts[29]))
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
	bv = 28480488
	bw = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = bw - S
	bx = 28480524
	by = *(*int32)(unsafe.Add(a, _consts[31]))
	ar = by - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = ar
	as = ar
	goto K
M:
	bA = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn2720(m, F)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[28]))
	G = base.B2i32(bJ == 0)
	goto Y
Z:
	if G != 0 {
		ay = G
		goto af
	}
	bL = *(*int32)(unsafe.Add(a, _consts[29]))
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
	bQ = 28480488
	bR = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = bR - T
	bS = 28480524
	bT = *(*int32)(unsafe.Add(a, _consts[31]))
	aw = bT - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aw
	ax = aw
	goto ae
ag:
	bV = *(*int32)(unsafe.Add(a, _consts[32]))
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
	b0 = *(*int32)(unsafe.Add(a, _consts[28]))
	K = base.B2i32(b0 == 0)
	goto ap
aq:
	if K != 0 {
		aI = K
		goto aw
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[29]))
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
	b7 = 28480488
	b8 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = b8 - Z
	b9 = 28480524
	ca = *(*int32)(unsafe.Add(a, _consts[31]))
	aG = ca - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aG
	aH = aG
	goto av
ax:
	cc = *(*int32)(unsafe.Add(a, _consts[32]))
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
func Fn2747(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, a6, a7, a8, a9, ba, t, bb, bc, bd, be, bf, b, f, at, au int32
	var e, bg, bh, bi, bj, bk, bl, bm, g, bn, bo, bp, o, ac, bq, p int32
	var br, bs, av, aw, ax, u, F, v, bt, bu, G, bv, ay, bw, bx, az int32
	var by, ad, bz, bA, H, bB, aA, aB, bC, I, J, K, bD, bE, aC, bF int32
	var aD, bG, bH, aE, L, N, bI, bJ, d, bK, aF, bL, bM, bN, w, bO int32
	var aG, ae, aH, aI, bP, aJ, aK, aL, aM, bQ, n, bR, bS, bT, af, O int32
	var bU, aN, bV, bW, P, x, bX, bY, bZ, Q, b0, b1, aO, R, ag, b2 int32
	var aP, b3, aQ, q, r, b4, aR, aS, y, z, S, b5, b6, T, b7, b8 int32
	var b9, aT, aU, U, ca, cb, aV, aW, s, A, V, cc, cd, B, ce, cf int32
	var W, cg, aX, ch, ci, aY, aZ, ah, cj, a0, a1, ck, a2, ai, aj, ak int32
	var cl, cm, cn, X, al, am, an, co, a3, ao, ap, aq, ar, cp, cq, cr int32
	var cs, C, Y, Z, aa, ct, a4, a5, cu, ab, as, cv, cw, cx, cy, cz int32
	var cA, h, i, j, k, l, cB, cC, cD, cE, cF, cG, D, cH, cI, cJ int32
	_ = cw
	E = 0
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	b = l0
	f = l1
	at = E
	au = E
	e = E
h:
	bg = m.G1
	if bg == 2 {
		goto i
	}
	g = E
j:
	bn = m.G1
	if bn == 0 {
		goto k
	}
	o = at
	ac = au
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	p = ac
n:
	br = m.G1
	if br == 0 {
		goto o
	}
	u = f
	F = o
	v = p
p:
	bt = m.G1
	if bt == 0 {
		goto q
	}
	G = F
r:
	bv = m.G1
	ay = 0
	if base.B2i32(bv == ay)|base.B2i32(g == ay) != 0 {
		goto s
	}
	az = G
t:
	by = m.G1
	if by == 0 {
		goto u
	}
v:
	ad = az
w:
	bz = m.G1
	if bz == 0 {
		goto x
	}
	H = u
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	I = H
	J = ad
	K = v
A:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	aD = I
C:
	bG = m.G1
	if bG == 0 {
		goto D
	}
	aE = aD
	L = J
	N = K
E:
	bI = m.G1
	if bI == 0 {
		goto F
	}
	d = aE
G:
	bK = m.G1
	if d != 0 {
		goto H
	}
	aF = 1
I:
	if aF != 0 {
		goto J
	}
	aI = L
K:
	bP = m.G1
	if bP == 0 {
		goto L
	}
	aK = aI
M:
	aL = aK
	aM = N
N:
	bQ = m.G1
	if bQ == 0 {
		goto O
	}
	af = aL
	O = aM
P:
	bU = m.G1
	if bU == 0 {
		goto Q
	}
	P = af
	x = O
R:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	Q = P
T:
	b0 = m.G1
	if b0 == 0 {
		goto U
	}
	aO = Q
V:
	R = aO
	ag = x
W:
	b2 = m.G1
	if b2 == 0 {
		goto X
	}
	aQ = R
Y:
	q = aQ
	r = ag
c:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	y = q
	z = r
	S = e
aa:
	b5 = m.G1
	if b5 == 0 {
		goto ab
	}
	T = S
ac:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(g == 4) != 0 {
		goto ad
	}
	aT = y
ae:
	aU = aT
	U = T
af:
	ca = m.G1
	if ca == 0 {
		goto ag
	}
	s = d
	A = aU
	V = z
ah:
	cc = m.G1
	if cc == 0 {
		goto ai
	}
	B = V
aj:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
	W = A
al:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 5) != 0 {
		goto am
	}
	aY = s
an:
	aZ = aY
	ah = W
ao:
	cj = m.G1
	if cj == 0 {
		goto ap
	}
	a2 = aZ
aq:
	ai = a2
	aj = ah
	ak = B
e:
	cl = m.G1
	if cl == 0 {
		goto ar
	}
	X = ai
	al = aj
	am = ak
	an = U
f:
	co = m.G1
	if X != 0 {
		goto as
	}
	a3 = 1
at:
	if a3 == 0 {
		goto b
	}
	ao = X
	ap = al
	aq = am
	ar = an
au:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(g == 6) != 0 {
		goto av
	}
aw:
	cr = m.G1
	if cr == 0 {
		goto ax
	}
	C = ao
	Y = ap
	Z = aq
	aa = ar
d:
	ct = m.G1
	if ct == 0 {
		goto ay
	}
	ab = C
	as = Y
az:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(g == 7) != 0 {
		goto aA
	}
aB:
	cy = m.G1
	if cy == 0 {
		goto aC
	}
b:
	cz = m.G1
	if cz == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 20
	ba = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+12))
	be = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = bb
	f = bf
	at = bc
	au = bd
	e = be
	goto h
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = l
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(D))) = b
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = k
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 20
	m.StepsLeft = c
	return 0
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	g = bm
	goto j
k:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	o = bp
	ac = base.B2i32(bo == 0)
	goto l
m:
	if ac != 0 {
		goto aE
	}
	switch f - 2 {
	case 0, 2:
	default:
		goto b
	}
aE:
	if f == o {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(f)
	p = f & 1
	goto n
o:
	if p != 0 {
		C = f
		Y = o
		Z = p
		aa = e
		goto d
	}
	bs = base.B2i32(o&5 != 1)
	if o&5 != 1 {
		C = f
		Y = bs
		Z = p
		aa = e
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if av != 0 {
		C = f
		Y = av
		Z = p
		aa = e
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	u = aw
	F = ax
	v = base.B2i32(ax == 0)
	goto p
q:
	if v != 0 {
		ad = F
		goto w
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = bu
	goto r
s:
	m.StepsLeft = c - 1
	bw = m.T0[G].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		h = u
		i = G
		j = v
		k = e
		l = 0
		goto a
	}
	az = bw
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	goto v
x:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	H = base.B2i32(uint32(bA) < 2)
	goto y
z:
	if H != 0 {
		aE = H
		L = ad
		N = v
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	if aB == 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	I = aA
	J = aB
	K = bC
	goto A
B:
	m.StepsLeft = c - 1
	bE = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, I, K, 0)
	a = m.M
	c = m.StepsLeft
	aC = 1
	bF = m.G1
	if bF == aC {
		h = I
		i = J
		j = K
		k = e
		l = aC
		goto a
	}
	aD = bE
	goto C
D:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	m.StepsLeft = c
	return bH
F:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	d = bJ
	goto G
H:
	aF = bK
	goto I
J:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 2) != 0 {
		goto aF
	}
	w = L
aG:
	bO = m.G1
	if bO == 0 {
		goto aH
	}
	aI = w
	goto K
aF:
	m.StepsLeft = c - 1
	bM = Fn2630(m, b)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		h = d
		i = L
		j = N
		k = e
		l = 2
		goto a
	}
	w = bM
	goto aG
aH:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	ae = base.B2i32(aG == 1)
	if aG == 1 {
		aL = w
		aM = ae
		goto N
	}
	aH = base.B2i32(w == 0)
	if w == 0 {
		q = aH
		r = ae
		goto c
	}
	ao = d
	ap = aH
	aq = ae
	ar = e
	goto au
L:
	aJ = base.B2i32(d != 1)
	if d != 1 {
		q = aJ
		r = N
		goto c
	}
	aK = aJ
	goto M
O:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	bR = base.B2i32(5 < uint32(n))
	if 5 < uint32(n) {
		q = n
		r = bR
		goto c
	}
	bS = base.B2i32(int32(1)<<(uint(n)%32)&35 == 0)
	if int32(1)<<(uint(n)%32)&35 == 0 {
		q = n
		r = bS
		goto c
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	af = n
	O = bT
	goto P
Q:
	if O != 0 {
		R = af
		ag = O
		goto W
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bV = *(*int32)(unsafe.Add(a, uint32(aN)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+28))
	P = aN
	x = bW
	goto R
S:
	m.StepsLeft = c - 1
	bY = m.T0[x].(func(*base.Module, int32, int32) int32)(m, P, 2)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		h = d
		i = P
		j = x
		k = e
		l = 3
		goto a
	}
	Q = bY
	goto T
U:
	if Q != 0 {
		X = d
		al = Q
		am = x
		an = e
		goto f
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	aO = b1
	goto V
X:
	aP = base.B2i32(R&255 == 5)
	if R&255 == 5 {
		q = aP
		r = ag
		goto c
	}
	b3 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(b3)
	aQ = aP
	goto Y
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+28))
	y = aR
	z = aS
	S = base.B2i32(aS == 0)
	goto aa
ab:
	if S != 0 {
		aU = y
		U = S
		goto af
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	T = b6
	goto ac
ad:
	m.StepsLeft = c - 1
	b8 = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, y, T, 0)
	a = m.M
	c = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		h = d
		i = y
		j = z
		k = T
		l = 4
		goto a
	}
	aT = b8
	goto ae
ag:
	cb = base.B2i32(d != 1)
	if d != 1 {
		X = d
		al = cb
		am = z
		an = U
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	s = aV
	A = aW
	V = base.B2i32(aW == 0)
	goto ah
ai:
	if V != 0 {
		ai = s
		aj = A
		ak = V
		goto e
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	B = cd
	goto aj
ak:
	if B != 0 {
		aZ = s
		ah = A
		goto ao
	}
	cf = *(*int32)(unsafe.Add(a, uint32(A)+32))
	W = cf
	goto al
am:
	aX = 1
	m.StepsLeft = c - 1
	ch = m.T0[W].(func(*base.Module, int32, int32) int32)(m, s, aX)
	a = m.M
	c = m.StepsLeft
	ci = m.G1
	if ci == aX {
		h = s
		i = W
		j = B
		k = U
		l = 5
		goto a
	}
	aY = ch
	goto an
ap:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	a1 = base.B2i32(a0 == 5)
	if a0 == 5 {
		ai = a1
		aj = ah
		ak = B
		goto e
	}
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(ck)
	a2 = a1
	goto aq
ar:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(cm)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	m.StepsLeft = c
	return cn
as:
	a3 = co
	goto at
av:
	m.StepsLeft = c - 1
	Fn2644(m, b)
	a = m.M
	c = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		h = ao
		i = ap
		j = aq
		k = ar
		l = 6
		goto a
	}
	goto aw
ax:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	m.StepsLeft = c
	return cs
ay:
	switch C - 2 {
	case 0, 2:
	default:
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 == 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ab = a4
	as = cu
	goto az
aA:
	m.StepsLeft = c - 1
	cw = m.T0[as].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	c = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		h = ab
		i = as
		j = Z
		k = aa
		l = 7
		goto a
	}
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	goto b
aD:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	m.StepsLeft = c
	return cA
}
func Fn2832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a5 = Fn2303(m, v, d, -1, 128, U, I, U)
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
	y = K + 27706640
	z = 25307541
d:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	r = z
	s = x
	t = a8
c:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[33]))))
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
	r = 25307536
	s = w
	t = q
	goto c
X:
	x = W
	y = V + 27706640
	z = 25307536
	goto d
Y:
	r = 25307537
	s = W
	t = q
	goto c
Z:
	x = Y
	y = X + 27706640
	z = 25307537
	goto d
aa:
	r = 25307538
	s = Y
	t = q
	goto c
ab:
	x = aa
	y = Z + 27706640
	z = 25307538
	goto d
ac:
	r = 25307539
	s = aa
	t = q
	goto c
ad:
	x = ac
	y = ab + 27706640
	z = 25307539
	goto d
ae:
	r = 25307540
	s = ac
	t = q
	goto c
af:
	x = B
	y = ad + 27706640
	z = 25307540
	goto d
ag:
	r = 25307541
	s = B
	t = q
	goto c
r:
	m.StepsLeft = b - 1
	bc = Fn2304(m, e)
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
	bh = Fn2326(m, e, 0)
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
	bp = Fn2832(m, v, G, c)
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
	bt = Fn2304(m, e)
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
	bz = Fn2327(m, v)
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
	Fn2823(m, G, v, R)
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
	bE = Fn2310(m, e)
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
func Fn2844(m *base.Module, l0 int32, l1 int32) int32 {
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
	bx = Fn2843(m, C, G, r, au, I)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25337407
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 83517
	*(*int32)(unsafe.Add(a, uint32(c))) = 25227845
	N = 11
	goto r
s:
	m.StepsLeft = b - 1
	Fn2241(m, 11, 25302986, c)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25337407
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 83522
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25227845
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
	Fn2241(m, 11, 25302986, D)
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
	bZ = Fn2843(m, k, U, r, g, V)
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
	Fn2309(m, q)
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
func Fn3417(m *base.Module, l0 int32) {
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
	Fn2248(m, d, z)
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
	Fn3417(m, b)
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
	Fn2247(m, d, b)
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
	bq = *(*int32)(unsafe.Add(a, _consts[28]))
	E = base.B2i32(bq == 0)
	goto K
L:
	if E != 0 {
		av = E
		G = e
		goto R
	}
	bs = *(*int32)(unsafe.Add(a, _consts[29]))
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
	bx = 28480488
	ar = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = ar - R
	by = 28480524
	bz = *(*int32)(unsafe.Add(a, _consts[31]))
	as = bz - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = as
	at = as
	au = ar
	goto Q
S:
	bB = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn2247(m, d, b)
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
	bP = *(*int32)(unsafe.Add(a, _consts[28]))
	J = base.B2i32(bP == 0)
	goto ae
af:
	if J != 0 {
		aF = J
		U = j
		goto al
	}
	bR = *(*int32)(unsafe.Add(a, _consts[29]))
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
	bW = 28480488
	aB = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = aB - T
	bX = 28480524
	bY = *(*int32)(unsafe.Add(a, _consts[31]))
	aC = bY - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aC
	aD = aC
	aE = aB
	goto ak
am:
	b0 = *(*int32)(unsafe.Add(a, _consts[32]))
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
func Fn3438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	bx = Fn2519(m, f, A)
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
	bD = Fn2519(m, f, w)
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
	bR = Fn2519(m, f, I)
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
	bW = Fn2519(m, f, x)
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
func Fn3612(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cl = Fn2465(m, ci, L+8, cj, ck)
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
	co = Fn2320(m, ac, 25337755, -1, aU, -1)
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
	cu = Fn2320(m, ad, 25337755, -1, aq, -1)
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
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz&63)+uint32(_consts[34]))))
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
	cD = Fn2904(m, Q, c)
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
	cH = Fn2918(m, c, a5, cG, 1)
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
	cL = Fn3595(m, f, ah, 6)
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
	Fn2321(m, R)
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
	Fn2316(m, av, 25167726, 0)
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
	Fn2949(m, d)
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
	Fn2949(m, d)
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
	Fn2321(m, T)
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
	Fn2316(m, aA, 25167726, 0)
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
	Fn2321(m, H)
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
func Fn3743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	b3 = *(*int32)(unsafe.Add(a, _consts[35]))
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
	b6 = Fn2252(m)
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
	Fn2261(m, F, B, o)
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
	cA = Fn2272(m, N, ap)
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
	cE = Fn2256(m, ap)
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
	Fn2268(m, f)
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
	df = *(*int32)(unsafe.Add(a, _consts[35]))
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
	dj = Fn2252(m)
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
	dn = Fn2259(m, J, n)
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
	dw = *(*int32)(unsafe.Add(a, _consts[28]))
	an = base.B2i32(dw == 0)
	goto ag
ah:
	if an != 0 {
		bC = an
		goto an
	}
	dy = *(*int32)(unsafe.Add(a, _consts[29]))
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
	dD = 28480488
	dE = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = dE - aK
	dF = 28480524
	dG = *(*int32)(unsafe.Add(a, _consts[31]))
	bA = dG - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = bA
	bB = bA
	goto am
ao:
	dI = *(*int32)(unsafe.Add(a, _consts[32]))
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
func Fn3748(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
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
	bX = Fn2277(m, 25361617, H)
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
	b6 = Fn2303(m, ab, i, -1, 165, aV, y, aV)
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
	ce = *(*int32)(unsafe.Add(a, _consts[28]))
	ae = base.B2i32(ce == 0)
	goto K
L:
	if ae != 0 {
		a5 = ae
		aB = ac
		goto R
	}
	cg = *(*int32)(unsafe.Add(a, _consts[29]))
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
	cl = 28480488
	a1 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = a1 - aA
	cm = 28480524
	cn = *(*int32)(unsafe.Add(a, _consts[31]))
	a2 = cn - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = a2
	a3 = a2
	a4 = a1
	goto Q
S:
	cp = *(*int32)(unsafe.Add(a, _consts[32]))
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
	cv = Fn2446(m, ah, a9, s)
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
	cA = Fn2443(m, j, ba)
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
	cE = Fn2320(m, A, e, C, bc, bc)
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
	Fn2324(m, K, w)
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
	Fn2324(m, f, 7)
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
	dI = Fn2304(m, c)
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
	Fn2313(m, B, c)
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
	dR = Fn2314(m, c)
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
	dY = Fn2315(m, B, as)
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
	ee = Fn2443(m, aN, bt)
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
func Fn3813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn3844(m, k, aN, h, av, aw)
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
func Fn3837(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bd = Fn2277(m, 25361956, A)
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
	bm = Fn2303(m, G, e, -1, 165, ap, d, ap)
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
	bs = *(*int32)(unsafe.Add(a, _consts[28]))
	I = base.B2i32(bs == 0)
	goto I
J:
	if I != 0 {
		ax = I
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, _consts[29]))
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
	bz = 28480488
	bA = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = bA - aa
	bB = 28480524
	bC = *(*int32)(unsafe.Add(a, _consts[31]))
	av = bC - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = av
	aw = av
	goto O
Q:
	bE = *(*int32)(unsafe.Add(a, _consts[32]))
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
	bL = Fn2446(m, u, ay, V)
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
	bQ = Fn2446(m, N, 2, y)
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
	bV = Fn2304(m, O)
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
	Fn2313(m, x, c)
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
	b6 = Fn2314(m, c)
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
	Fn2324(m, f, 7)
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
func Fn3844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	b9 = *(*int32)(unsafe.Add(a, _consts[35]))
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
	cc = Fn2252(m)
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
	cg = Fn2259(m, q, k)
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
	cq = Fn3789(m, cp, bi, bj, i)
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
		cz = *(*int32)(unsafe.Add(a, _consts[35]))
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
	cD = Fn2252(m)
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
	cJ = Fn2259(m, z, I)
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
	bA = Fn3789(m, cQ, by, bz, i)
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
func Fn4471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cr = Fn10805(m, G, av, aw)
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
	Fn5215(m, ay)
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
	cJ = Fn8559(m, t, H, y, u)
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
	c9 = Fn10872(m, O, aC, aD, aE, bg)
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
	dn = Fn4194(m, Q, p, f)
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
	dK = Fn10872(m, V, aF, aG, aH, bo)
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
	dY = Fn4194(m, X, d, v)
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
	en = Fn10872(m, ac, aI, aJ, aK, bt)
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
	eB = Fn4194(m, ae, d, A)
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
	eG = *(*int32)(unsafe.Add(a, _consts[36]))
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
	aj = 25238890
	bE = base.B2i32(n&254 == 14)
	goto bj
bq:
	al = 25239929
	goto b
br:
	al = 25218643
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
	aO = 25262666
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
	aO = 25256474
	goto bt
bm:
	m.StepsLeft = b - 1
	e0 = Fn10577(m, n)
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
	Fn5041(m, D, 25358182, c)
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
	fi = *(*int32)(unsafe.Add(a, _consts[14]))
	an = fi
	goto as
at:
	m.StepsLeft = b - 1
	Fn5041(m, an, 25274198, 0)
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
	fn = *(*int32)(unsafe.Add(a, _consts[14]))
	aU = fn
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5041(m, aU, 25178922, 0)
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
func Fn4548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bb = 25348829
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
	ct = Fn7389(m, c)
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
	cC = Fn9617(m, l, f)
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
	bb = 25348899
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
	cW = *(*int32)(unsafe.Add(a, _consts[14]))
	H = cW
	goto aL
aM:
	be = 0
	m.StepsLeft = b - 1
	Fn5041(m, H, 25235084, be)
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
	c1 = Fn12681(m, B)
	a = m.M
	b = m.StepsLeft
	ao = c1
	goto aR
aS:
	m.StepsLeft = b - 1
	c3 = Fn9523(m, I, B, ao)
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
	dD = Fn4200(m, 1073741824)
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
	dK = Fn4285(m, u)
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
	bD = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bD
	eg = *(*int32)(unsafe.Add(a, _consts[37]))
	S = bD
	T = eg
	aF = aE
	aW = fT
	goto bk
bl:
	m.StepsLeft = b - 1
	ei = Fn5606(m, S, T, 4, 20)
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
	Fn10565(m, p)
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
	eW = Fn7478(m, r)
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
		C = 28506244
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
	bQ = 28507740
bN:
	C = bQ
	goto f
bL:
	C = 28506240
	goto f
bK:
	C = 28506236
	goto f
bM:
	bQ = 28506172
	goto bN
bF:
	m.StepsLeft = b - 1
	e2 = Fn8625(m, aO, aN, X)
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
	fh = Fn4492(m, Z)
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
	fl = *(*int32)(unsafe.Add(a, _consts[38]))
	ab = fl
	goto ah
ai:
	bY = 0
	m.StepsLeft = b - 1
	fn = Fn10839(m, w, ab, bY, bY)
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
	ft = Fn9617(m, l, ac)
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
	fC = Fn9523(m, l, 25348959, b3)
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
	fF = Fn9523(m, l, 25245567, b4)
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
func Fn4706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ch = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = ch
	eL = *(*int32)(unsafe.Add(a, uint32(ch+8)))
	m.StepsLeft = b - 1
	eM = Fn10786(m, eL)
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
	ci = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = ci
	eP = *(*int32)(unsafe.Add(a, uint32(ci+8)))
	m.StepsLeft = b - 1
	cj = Fn10810(m, eP)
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
	eS = Fn9959(m, aC)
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
	be = 2308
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
	fd = Fn5252(m)
	a = m.M
	b = m.StepsLeft
	bf = fd
	goto aB
aC:
	m.StepsLeft = b - 1
	ff = Fn4875(m, aE, bb, bc, bd, be, bf)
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
	fy = Fn7412(m, ah)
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
	fW = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	fX = Fn5760(m, 24)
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
	f0 = Fn5607(m, am, 8199, 24)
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
	cF = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = cF
	aL = cF
	goto aR
aS:
	m.StepsLeft = b - 1
	f5 = Fn5606(m, aL, aK, 7, 24)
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
	f9 = Fn5704(m, 0, 4)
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
	ap = 2309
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
	gM = Fn8055(m, ap, bt, cQ, -1)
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
	cR = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = cR
	bz = aq + 8
	bA = cR
	goto bh
bi:
	m.StepsLeft = b - 1
	gQ = Fn11046(m, 5023, bz, by, bA)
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
	bI = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Fn10826(m, 25235161, 2, dB)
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
	hD = Fn11037(m, bJ, aY, aZ, bP, a0, a0, a0, a0, aZ)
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
	hW = Fn11038(m, a3)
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
	bY = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Fn10826(m, 25235161, 2, dV)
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
	ir = Fn11037(m, bZ, a5, bU, bV, aw, aw, aw, aw, aw)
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
	iX = Fn10805(m, a7, b9, ca)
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
	Fn5215(m, cc)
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
func Fn4761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	de = *(*int32)(unsafe.Add(a, _consts[39]))
	Z = de
	goto aK
aL:
	m.StepsLeft = b - 1
	dg = Fn3969(m, Z, w)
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
	Fn3973(m, s, 0, w, Y, s)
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
	aM = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Fn10826(m, 25235161, 2, bR)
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
	d0 = Fn11037(m, aN, af, ag, aT, ah, ah, ah, ah, ag)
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
	eh = Fn11038(m, N)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Fn10826(m, 25235161, 2, cc)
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
	eL = Fn11037(m, a2, am, aX, aY, Q, Q, Q, Q, Q)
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
	Fn5611(m, u, c)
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
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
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
	fa = *(*int32)(unsafe.Add(a, _consts[11]))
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
	fd = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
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
	ff = Fn9622(m, c, d)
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
	fl = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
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
	fE = Fn7411(m, U, au)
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
	fJ = Fn7412(m, y)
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
	Fn4461(m, bk, au, 25239909)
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
	gi = Fn10872(m, az, br, bs, bt, cw)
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
	gz = Fn4194(m, aB, c, aC)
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
	Fn5611(m, u, c)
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
	Fn5611(m, u, e)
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
func Fn4768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cZ = Fn7412(m, I)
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
	c2 = *(*int32)(unsafe.Add(a, _consts[42]))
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
	c5 = Fn9951(m, 25329767, 9)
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
	*(*int32)(unsafe.Add(a, _consts[42])) = aJ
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
	dt = Fn10854(m, ab, aL, aM, aN, aO, bx)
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
	dK = Fn10839(m, c, s, bD, bD)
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
	d7 = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = d7
	af = bH ^ Q - bH
	goto a0
a1:
	aS = 1
	m.StepsLeft = b - 1
	d9 = Fn4179(m, ae, aS, aS)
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
	eL = Fn7430(m, B, w)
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
	eS = Fn4253(m, q, w)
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
	Fn7391(m, ai, aj, bW)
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
	e2 = Fn10839(m, ak, 43, bX, h)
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
	fz = Fn10872(m, as, a0, a1, a2, b1)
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
	f5 = *(*int32)(unsafe.Add(a, _consts[9]))
	av = f5
	aw = b9 ^ U - b9
	goto bP
bQ:
	a5 = 1
	m.StepsLeft = b - 1
	f7 = Fn4179(m, av, a5, a5)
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
	gI = Fn7423(m, E, V, 3697)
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
	gP = Fn4265(m, r, V)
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
	gT = Fn7456(m, F, V)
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
	hq = Fn10872(m, aD, bi, bj, bk, cs)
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
	hF = *(*int32)(unsafe.Add(a, _consts[14]))
	bl = hF
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5041(m, bl, 25254411, 0)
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
func Fn5069(m *base.Module, l0 int32, l1 int32) {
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
	bh = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[40]))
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
	du = Fn11381(m, aa)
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
	aD = Fn7114(m, dy)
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
	bC = *(*int32)(unsafe.Add(a, _consts[40]))
	dN = 28501372
	aE = *(*int32)(unsafe.Add(a, _consts[43]))
	if aE != 0 {
		goto aX
	}
	bD = 1
aY:
	*(*int32)(unsafe.Add(a, _consts[43])) = bD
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
	hr = *(*int64)(unsafe.Add(a, _consts[44]))
	hs = *(*int64)(unsafe.Add(a, _consts[45]))
	aG = bF
	bG = 100
	aw = hr
	ax = hs
	goto A
aZ:
	*(*int32)(unsafe.Add(a, _consts[46])) = w
	y = J
	aP = w
	aQ = ac
	q = S
	r = T
	goto d
a0:
	aF = *(*int32)(unsafe.Add(a, _consts[46]))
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
	d8 = Fn12437(m, 28445892, bK, aJ, af)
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
	*(*int32)(unsafe.Add(a, _consts[47])) = aL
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
	eq = Fn5070(m, h, ag, ah)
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
	ev = Fn12642(m, 25378388, 6, bP, c)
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
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 4431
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
	eW = Fn9365(m, aW, aT, aU)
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
	fu = Fn12681(m, P)
	a = m.M
	b = m.StepsLeft
	al = fu
	goto bB
bC:
	b5 = 1
	m.StepsLeft = b - 1
	fw = Fn12642(m, P, b5, al, a1)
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
	fK = *(*int32)(unsafe.Add(a, _consts[48]))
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
	a4 = 25403740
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 4431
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
	f9 = Fn9365(m, a6, a4, ao)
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
	gI = Fn12681(m, Q)
	a = m.M
	b = m.StepsLeft
	ar = gI
	goto b5
b6:
	co = 1
	m.StepsLeft = b - 1
	gK = Fn12642(m, Q, co, ar, bb)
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
	gY = Fn11438(m, 0, c)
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
	g1 = *(*int32)(unsafe.Add(a, _consts[49]))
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
	ct = 28499088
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
	cy = *(*int32)(unsafe.Add(a, _consts[49]))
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
	ha = *(*int32)(unsafe.Add(a, _consts[50]))
	if c == ha {
		goto b
	}
	hb = *(*int32)(unsafe.Add(a, _consts[51]))
	if c == hb {
		goto b
	}
	goto av
aw:
	m.StepsLeft = b - 1
	hd = Fn12631(m, c)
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
func Fn5337(m *base.Module, l0 int32, l1 int32) int32 {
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
	cc = Fn7412(m, A)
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
	Fn9522(m, c)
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
	C = 27748944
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
	Fn5081(m, Z, C)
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
	Fn5082(m, v, au)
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
	bo = Fn11098(m)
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
	Fn5611(m, c, f)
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
	bt = *(*int32)(unsafe.Add(a, _consts[52]))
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
	Fn5041(m, af, 25385246, ae)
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
	Fn5185(m, E)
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
	du = *(*int32)(unsafe.Add(a, _consts[52]))
	aJ = du
	goto a2
a3:
	by = 0
	m.StepsLeft = b - 1
	Fn5041(m, aJ, 25167197, by)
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
	dM = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(dM) <= uint32(O) {
		aQ = ai
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn5041(m, ah, 25385394, ak)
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
	bG = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bG
	dZ = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	m.StepsLeft = b - 1
	bH = Fn10810(m, dZ)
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
	bL = Fn11098(m)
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
	Fn5611(m, s, i)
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
	eb = *(*int32)(unsafe.Add(a, _consts[52]))
	ao = eb
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5041(m, ao, 25262038, d)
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
	eg = *(*int32)(unsafe.Add(a, _consts[52]))
	aY = d + 16
	aZ = eg
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5041(m, aZ, 25385278, aY)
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
func Fn5435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	dw = Fn4609(m, j, n, aC)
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
	dY = Fn4609(m, k, e, y)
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
	d7 = Fn4609(m, r, e, y)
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
func Fn5860(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[40]))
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
	cP = Fn5780(m, 98328)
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
	da = Fn12365(m, L)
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
	Fn11449(m, D, ar, as)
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
	bC = *(*int32)(unsafe.Add(a, _consts[56]))
	if bC != 0 {
		av = bC
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, _consts[40]))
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
	F = 25384549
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
	eo = Fn10981(m)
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
	es = Fn11103(m, S)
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
	ex = Fn5049(m, 0, T, U, F, s)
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
	eA = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aA
	eB = *(*int32)(unsafe.Add(a, _consts[58]))
	aB = eA
	aC = eB
	aD = i + 12
	goto aR
aS:
	bN = 1
	m.StepsLeft = b - 1
	eD = Fn10958(m, aB, aC, bN, aD)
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
	Fn5211(m, X, Y, 2, bT)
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
	fS = Fn10854(m, ae, aS, aT, aU, 10, b4)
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
	gi = *(*int32)(unsafe.Add(a, _consts[59]))
	if gi != 0 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn12697(m, ah)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = aV + 16
	m.G0 = c - -64
	goto Z
be:
	ck = *(*int32)(unsafe.Add(a, _consts[56]))
	if ck == 0 {
		goto bf
	}
	J = ck
bg:
	if J == 0 {
		ai = J
		goto b
	}
	gk = *(*int32)(unsafe.Add(a, _consts[60]))
	if gk != 0 {
		ai = J
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(J+328)))
	m.StepsLeft = b - 1
	Fn5705(m, gl, ah)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	gm = Fn5587(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5705(m, gm, ah)
	a = m.M
	b = m.StepsLeft
	goto e
bf:
	m.StepsLeft = b - 1
	aW = Fn11098(m)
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
func Fn6322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	d1 = Fn12681(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aT = Fn12669(m, c, 58, d1+1)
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
	aY = 27750430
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
	a5 = 27750435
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
	ac = 25262336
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
	eu = Fn10981(m)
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
	ey = Fn11103(m, at)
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
	eD = Fn5049(m, ab, au, av, ac, B)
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
	eG = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bc
	eH = *(*int32)(unsafe.Add(a, _consts[58]))
	bd = eH
	be = eG
	bf = o + 12
	goto bx
by:
	cO = 1
	m.StepsLeft = b - 1
	eJ = Fn10958(m, be, bd, cO, bf)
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
	e2 = Fn4567(m, ay)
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
	e6 = *(*int32)(unsafe.Add(a, _consts[61]))
	if e6 <= c2 {
		bp = 0
		goto o
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c2<<4)+uint32(_consts[62])))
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
	ae = 25289274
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
	ft = Fn10981(m)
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
	fx = Fn11103(m, aE)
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
	fC = Fn5049(m, ad, aF, aG, ae, F)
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
	fF = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bt
	fG = *(*int32)(unsafe.Add(a, _consts[58]))
	bu = fG
	bv = fF
	bw = p + 12
	goto bW
bX:
	c9 = 1
	m.StepsLeft = b - 1
	fI = Fn10958(m, bv, bu, c9, bw)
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
	fZ = Fn4567(m, k)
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
	ag = 25289274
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
	gp = Fn10981(m)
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
	gt = Fn11103(m, aK)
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
	gy = Fn5049(m, af, aL, aM, ag, K)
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
	gB = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bJ
	gC = *(*int32)(unsafe.Add(a, _consts[58]))
	bK = gC
	bL = gB
	bM = q + 12
	goto ce
cf:
	di = 1
	m.StepsLeft = b - 1
	gE = Fn10958(m, bL, bK, di, bM)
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
	gT = *(*int32)(unsafe.Add(a, _consts[61]))
	if gT <= dk {
		bT = 0
		goto u
	}
	gU = *(*int32)(unsafe.Add(a, uint32(dk<<4)+uint32(_consts[62])))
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
	hd = *(*int32)(unsafe.Add(a, _consts[63]))
	aN = hd
	goto cp
cq:
	if aN != 0 {
		aP = aN
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, _consts[64]))
	if !(0 <= bV) {
		bX = bV
		aO = 0
		goto cr
	}
	dr = bV & 16777215
	hf = *(*int32)(unsafe.Add(a, _consts[61]))
	if dr < hf {
		goto cy
	}
	bW = 0
cz:
	*(*int32)(unsafe.Add(a, _consts[63])) = bW
	bZ = bW
	goto i
cy:
	hg = *(*int32)(unsafe.Add(a, uint32(dr<<4)+uint32(_consts[62])))
	bW = hg
	goto cz
cs:
	m.StepsLeft = b - 1
	hi = Fn4620(m)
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
	hl = *(*int32)(unsafe.Add(a, _consts[61]))
	if hl <= dt {
		aP = 0
		goto h
	}
	hm = *(*int32)(unsafe.Add(a, uint32(dt<<4)+uint32(_consts[62])))
	du = hm
	goto cv
cw:
	bZ = aP
	goto i
as:
	hz = *(*int32)(unsafe.Add(a, _consts[65]))
	if hz == r {
		goto cA
	}
	if w != 0 {
		x = w
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[66]))
	if b0 != 0 {
		b2 = b0
		goto w
	}
	dx = *(*int32)(unsafe.Add(a, _consts[67]))
	if dx < 0 {
		b2 = b0
		goto w
	}
	dy = dx & 16777215
	hA = *(*int32)(unsafe.Add(a, _consts[61]))
	if dy < hA {
		goto cB
	}
	b1 = 0
cC:
	*(*int32)(unsafe.Add(a, _consts[66])) = b1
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
	hB = *(*int32)(unsafe.Add(a, uint32(dy<<4)+uint32(_consts[62])))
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
func Fn6389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bx = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bx
	cV = *(*int32)(unsafe.Add(a, uint32(bx+8)))
	m.StepsLeft = b - 1
	cW = Fn10785(m, cV)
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
	dg = Fn5961(m, A, X)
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
	dm = Fn5961(m, N, aS)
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
	dF = Fn7412(m, d)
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
	dI = *(*int32)(unsafe.Add(a, _consts[14]))
	ac = dI
	aV = bQ
	goto G
H:
	m.StepsLeft = b - 1
	Fn5041(m, ac, 25235387, c)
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
	Fn6514(m, e, ad, f, g, C)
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
	Fn6514(m, e, af, f, g, ag)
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
	gE = Fn7440(m, d)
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
	dZ = Fn5257(m, 3269, aj, F)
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
	a0 = 3270
	a1 = an
	a2 = 3267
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
	b3 = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = b3
	a4 = b3
	a5 = a3
	goto aZ
a0:
	m.StepsLeft = b - 1
	eq = Fn5258(m, a4, a0, a1, a2, ao)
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
	eY = Fn6313(m, ax)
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
	Fn8193(m)
	a = m.M
	b = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = be
	bg = e3
	bh = ay + 12
	goto bf
bg:
	m.StepsLeft = b - 1
	e5 = Fn8196(m, bg, bh, 0)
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
	Fn5071(m, 25295301, S)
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
	fH = Fn5225(m)
	a = m.M
	b = m.StepsLeft
	bk = fH
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5250(m, bk, R)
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
	gd = Fn10805(m, aI, bm, bn)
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
	Fn5215(m, bp)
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
func Fn6404(m *base.Module, l0 int32) int32 {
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
	bm = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bm
	cu = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	m.StepsLeft = b - 1
	cv = Fn10786(m, cu)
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
	bn = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bn
	cy = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	m.StepsLeft = b - 1
	bo = Fn10810(m, cy)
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
	cB = Fn9959(m, X)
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
	cW = Fn5252(m)
	a = m.M
	b = m.StepsLeft
	aA = cW
	goto aD
aE:
	m.StepsLeft = b - 1
	cY = Fn4875(m, Z, aw, ax, ay, az, aA)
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
	Fn9522(m, c)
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
	dn = Fn11038(m, ad)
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
	Fn6266(m, y)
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
	*(*int32)(unsafe.Add(a, _consts[47])) = aI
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
	dv = Fn6285(m, y)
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
	Fn5185(m, c)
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
	dD = *(*int32)(unsafe.Add(a, _consts[52]))
	ah = dD
	goto U
V:
	m.StepsLeft = b - 1
	Fn5041(m, ah, 25238166, 0)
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
	bW = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bW
	aW = bW
	aX = aV
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn10150(m, aW)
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
	ec = *(*int32)(unsafe.Add(a, _consts[52]))
	aq = ec
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5041(m, aq, 27750416, 0)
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
	eh = *(*int32)(unsafe.Add(a, _consts[52]))
	ar = eh
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5041(m, ar, 25313411, 0)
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
	b4 = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = b4
	bh = b4
	bi = bg
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn10150(m, bh)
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
	eQ = *(*int32)(unsafe.Add(a, _consts[52]))
	bj = eQ
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5041(m, bj, 27750416, 0)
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
func Fn6549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cX = Fn7627(m, C, 5, 25250458, 3377)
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
	du = Fn10805(m, af, aD, aE)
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
	Fn5215(m, aG)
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
	d4 = Fn4457(m, ah, 27758564, bD, bE, aL)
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
	*(*int32)(unsafe.Add(a, uint32(D))) = 25228231
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aj
	ea = *(*int32)(unsafe.Add(a, _consts[14]))
	aO = ea
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5041(m, aO, 27758528, D)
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
	er = Fn6359(m, c)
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
	ev = Fn9481(m, P, 0)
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
	eC = *(*int32)(unsafe.Add(a, _consts[68]))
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
	aT = 3295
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
	eZ = Fn5255(m, aT, aU, aV, aW, R)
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
	fg = Fn6536(m, j, g, ao, ap, au)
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
	Fn6362(m, c)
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
	fI = *(*int32)(unsafe.Add(a, _consts[11]))
	a7 = fI
	goto br
bs:
	b2 = 0
	m.StepsLeft = b - 1
	fK = Fn9509(m, a7, at, a6, b2)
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
	ge = *(*int32)(unsafe.Add(a, _consts[68]))
	a9 = ge
	goto bB
bC:
	ca = 0
	m.StepsLeft = b - 1
	Fn5041(m, a9, 25292510, ca)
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
func Fn6716(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn5082(m, s, 25218793)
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
	if L == 27750640 {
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
	Fn5081(m, aB, 27750640)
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
	c6 = Fn6602(m, c, Q, u)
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
	db = Fn6602(m, c, S, T)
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
	dg = Fn7412(m, g)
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
	Fn5082(m, y, 25218793)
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
	if ab == 27750640 {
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
	Fn5081(m, aO, 27750640)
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
	d2 = Fn6602(m, c, af, A)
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
	d7 = Fn6602(m, c, ah, ai)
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
	ee = *(*int32)(unsafe.Add(a, _consts[69]))
	ak = ee
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5041(m, ak, 25376396, 0)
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
	ej = *(*int32)(unsafe.Add(a, _consts[70]))
	al = ej
	goto W
X:
	m.StepsLeft = b - 1
	Fn5041(m, al, 25376692, 0)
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
	eo = *(*int32)(unsafe.Add(a, _consts[14]))
	an = eo
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5041(m, an, 25358264, d)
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
	et = *(*int32)(unsafe.Add(a, _consts[69]))
	ao = et
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5041(m, ao, 25376396, 0)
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
	ey = *(*int32)(unsafe.Add(a, _consts[70]))
	ap = ey
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5041(m, ap, 25376692, 0)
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
	eD = *(*int32)(unsafe.Add(a, _consts[14]))
	a9 = eD
	ba = d + 16
	goto as
at:
	m.StepsLeft = b - 1
	Fn5041(m, a9, 25358264, ba)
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
func Fn6718(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn5082(m, s, 25218793)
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
	if L == 27750640 {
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
	Fn5081(m, aC, 27750640)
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
	dc = Fn6602(m, c, Q, u)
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
	dh = Fn6602(m, c, S, T)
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
	dB = Fn7438(m, W, bD)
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
	Fn5082(m, y, 25218793)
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
	if ac == 27750640 {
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
	Fn5081(m, aP, 27750640)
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
	ez = Fn6602(m, c, ag, A)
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
	eE = Fn6602(m, c, ai, aj)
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
	eK = *(*int32)(unsafe.Add(a, _consts[69]))
	al = eK
	goto R
S:
	m.StepsLeft = b - 1
	Fn5041(m, al, 25376396, 0)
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
	eP = *(*int32)(unsafe.Add(a, _consts[70]))
	am = eP
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5041(m, am, 25376692, 0)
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
	eU = *(*int32)(unsafe.Add(a, _consts[14]))
	ao = eU
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5041(m, ao, 25358264, d)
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
	eZ = *(*int32)(unsafe.Add(a, _consts[69]))
	ap = eZ
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5041(m, ap, 25376396, 0)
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
	e4 = *(*int32)(unsafe.Add(a, _consts[70]))
	aq = e4
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5041(m, aq, 25376692, 0)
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
	e9 = *(*int32)(unsafe.Add(a, _consts[14]))
	ba = e9
	bb = d + 16
	goto at
au:
	m.StepsLeft = b - 1
	Fn5041(m, ba, 25358264, bb)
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
func Fn6720(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn5082(m, s, 25218793)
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
	if L == 27750640 {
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
	Fn5081(m, aB, 27750640)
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
	c6 = Fn6602(m, c, Q, u)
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
	db = Fn6602(m, c, S, T)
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
	dg = Fn7412(m, g)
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
	Fn5082(m, y, 25218793)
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
	if ab == 27750640 {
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
	Fn5081(m, aO, 27750640)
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
	d2 = Fn6602(m, c, af, A)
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
	d7 = Fn6602(m, c, ah, ai)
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
	ed = *(*int32)(unsafe.Add(a, _consts[69]))
	ak = ed
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5041(m, ak, 25376396, 0)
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
	ei = *(*int32)(unsafe.Add(a, _consts[70]))
	al = ei
	goto W
X:
	m.StepsLeft = b - 1
	Fn5041(m, al, 25376692, 0)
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
	en = *(*int32)(unsafe.Add(a, _consts[14]))
	an = en
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5041(m, an, 25358264, d)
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
	es = *(*int32)(unsafe.Add(a, _consts[69]))
	ao = es
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5041(m, ao, 25376396, 0)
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
	ex = *(*int32)(unsafe.Add(a, _consts[70]))
	ap = ex
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5041(m, ap, 25376692, 0)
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
	eC = *(*int32)(unsafe.Add(a, _consts[14]))
	a9 = eC
	ba = d + 16
	goto as
at:
	m.StepsLeft = b - 1
	Fn5041(m, a9, 25358264, ba)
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
func Fn6721(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn5082(m, w, 25218793)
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
	if O == 27750640 {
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
	Fn5081(m, aE, 27750640)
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
	df = Fn6602(m, c, S, y)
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
	dk = Fn6602(m, c, U, V)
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
	eY = Fn7441(m, g)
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
	Fn5082(m, A, 25218793)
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
	if ad == 27750640 {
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
	Fn5081(m, aS, 27750640)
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
	ea = Fn6602(m, c, ah, C)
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
	ef = Fn6602(m, c, aj, ak)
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
	el = *(*int32)(unsafe.Add(a, _consts[69]))
	am = el
	goto S
T:
	m.StepsLeft = b - 1
	Fn5041(m, am, 25376396, 0)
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
	eq = *(*int32)(unsafe.Add(a, _consts[70]))
	an = eq
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5041(m, an, 25376692, 0)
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
	ev = *(*int32)(unsafe.Add(a, _consts[14]))
	ap = ev
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5041(m, ap, 25358264, d)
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
	eA = *(*int32)(unsafe.Add(a, _consts[69]))
	aq = eA
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5041(m, aq, 25376396, 0)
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
	eF = *(*int32)(unsafe.Add(a, _consts[70]))
	ar = eF
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5041(m, ar, 25376692, 0)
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
	eK = *(*int32)(unsafe.Add(a, _consts[14]))
	bd = eK
	be = d + 16
	goto au
av:
	m.StepsLeft = b - 1
	Fn5041(m, bd, 25358264, be)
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
func Fn6723(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn5082(m, w, 25218793)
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
	if O == 27750640 {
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
	Fn5081(m, aE, 27750640)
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
	df = Fn6602(m, c, S, y)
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
	dk = Fn6602(m, c, U, V)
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
	eY = Fn7440(m, g)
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
	Fn5082(m, A, 25218793)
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
	if ad == 27750640 {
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
	Fn5081(m, aS, 27750640)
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
	ea = Fn6602(m, c, ah, C)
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
	ef = Fn6602(m, c, aj, ak)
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
	el = *(*int32)(unsafe.Add(a, _consts[69]))
	am = el
	goto S
T:
	m.StepsLeft = b - 1
	Fn5041(m, am, 25376396, 0)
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
	eq = *(*int32)(unsafe.Add(a, _consts[70]))
	an = eq
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5041(m, an, 25376692, 0)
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
	ev = *(*int32)(unsafe.Add(a, _consts[14]))
	ap = ev
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5041(m, ap, 25358264, d)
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
	eA = *(*int32)(unsafe.Add(a, _consts[69]))
	aq = eA
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5041(m, aq, 25376396, 0)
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
	eF = *(*int32)(unsafe.Add(a, _consts[70]))
	ar = eF
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5041(m, ar, 25376692, 0)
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
	eK = *(*int32)(unsafe.Add(a, _consts[14]))
	bd = eK
	be = d + 16
	goto au
av:
	m.StepsLeft = b - 1
	Fn5041(m, bd, 25358264, be)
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
func Fn6730(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn5082(m, A, 25218793)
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
	if X == 27750640 {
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
	Fn5081(m, aM, 27750640)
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
	dE = Fn6602(m, c, ab, C)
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
	dJ = Fn6602(m, c, ad, ae)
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
	Fn5103(m, f, 25187701)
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
	f7 = Fn4238(m, f)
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
	f8 = Fn7650(m, f)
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
	Fn5103(m, f, 25187701)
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
	ek = Fn7627(m, f, b6, 25187701, 3505)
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
	Fn5082(m, I, 25218793)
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
	if al == 27750640 {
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
	Fn5081(m, a3, 27750640)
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
	fh = Fn6602(m, c, ap, K)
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
	fm = Fn6602(m, c, ar, as)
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
	fs = *(*int32)(unsafe.Add(a, _consts[69]))
	au = fs
	goto S
T:
	m.StepsLeft = b - 1
	Fn5041(m, au, 25376396, 0)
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
	fx = *(*int32)(unsafe.Add(a, _consts[70]))
	av = fx
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5041(m, av, 25376692, 0)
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
	fC = *(*int32)(unsafe.Add(a, _consts[14]))
	ax = fC
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5041(m, ax, 25358264, d)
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
	fH = *(*int32)(unsafe.Add(a, _consts[69]))
	ay = fH
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5041(m, ay, 25376396, 0)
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
	fM = *(*int32)(unsafe.Add(a, _consts[70]))
	az = fM
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5041(m, az, 25376692, 0)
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
	fR = *(*int32)(unsafe.Add(a, _consts[14]))
	bo = fR
	bp = d + 16
	goto au
av:
	m.StepsLeft = b - 1
	Fn5041(m, bo, 25358264, bp)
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
func Fn7051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	bg = Fn6742(m, D, 36)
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
	Fn7026(m, k, f, r, V, U, i)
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
func Fn7418(m *base.Module, l0 int32, l1 int32) int32 {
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
	bt = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bt
	du = *(*int32)(unsafe.Add(a, _consts[37]))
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
	dZ = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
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
	dU = Fn5604(m, af, ac, ad, bz, ae, aQ)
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
	Fn5605(m, k)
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
	Fn10565(m, e)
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
		hx = Fn12594(m, base.F64_mul(c, float64(1.8446744073709552e+19)), P)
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
	bT = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bT
	eo = *(*int32)(unsafe.Add(a, _consts[37]))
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
	eT = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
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
	eO = Fn5604(m, ar, ao, ap, bY, aq, aZ)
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
	Fn5605(m, l)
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
	fs = Fn8643(m, av)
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
	fx = Fn4200(m, y)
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
	fA = Fn8641(m, R, aw, 4143)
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
	fD = Fn8633(m, ax)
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
	fS = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fS
	m.StepsLeft = b - 1
	hy = Fn12607(m, float64(10), base.F64_convert_i32_u(x))
	a = m.M
	b = m.StepsLeft
	fT = *(*int32)(unsafe.Add(a, _consts[37]))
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
	gq = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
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
	gk = Fn5604(m, aG, aD, aE, ct, aF, a9)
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
	Fn5605(m, n)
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
	Fn10565(m, S)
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
	g1 = Fn4237(m, bp)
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
	g4 = Fn4198(m, aL)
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
	hj = Fn7419(m, U, T)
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
func Fn7613(m *base.Module, l0 int32) int32 {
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
	an = 25333804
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
	eV = *(*int32)(unsafe.Add(a, _consts[11]))
	bd = eV
	goto aB
aC:
	m.StepsLeft = b - 1
	eX = Fn9509(m, bd, an, bc, 2)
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
	fv = Fn10958(m, ap, 2865, bh, bh)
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
	fy = Fn9551(m, ar)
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
	fB = Fn4628(m)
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
	fE = Fn4624(m)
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
	cA = Fn4563(m, L)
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
	fK = Fn9499(m, i)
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
	fO = Fn4568(m, i)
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
	fT = Fn9499(m, i)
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
	fX = Fn9645(m, i)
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
		N = 28506244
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
	cI = 28507740
bl:
	cJ = cI
	goto ai
bj:
	s = r
	N = 28506240
	goto e
bi:
	s = r
	N = 28506236
	goto e
bk:
	cI = 28506172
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
	gz = Fn7583(m, bp)
	a = m.M
	b = m.StepsLeft
	az = gz
	aA = 2
	bs = br
	aB = br + 15
	goto br
bs:
	m.StepsLeft = b - 1
	gB = Fn10564(m, az, aB, 4924)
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
	gG = Fn9518(m, aC)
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
	bt = 25331189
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
	he = Fn9516(m, 120)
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
	Fn9367(m, O, bz, bt, aG)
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
	hR = Fn7627(m, p, 5, 25250458, 3377)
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
	hV = Fn9612(m, bC, aK)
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
	h9 = Fn9523(m, n, 25332106, dg)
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
	it = *(*int32)(unsafe.Add(a, _consts[72]))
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
	iw = Fn9951(m, 25302475, 17)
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
	*(*int32)(unsafe.Add(a, _consts[72])) = bL
	goto co
ci:
	m.StepsLeft = b - 1
	iA = Fn10651(m, aL, bM)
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
	aM = 25333616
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
	i6 = *(*int32)(unsafe.Add(a, _consts[11]))
	bP = i6
	goto cQ
cR:
	m.StepsLeft = b - 1
	i8 = Fn9509(m, bP, aM, bO, 2)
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
	jC = Fn10958(m, aN, 2865, bT, bT)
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
	jF = Fn9551(m, aP)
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
	jI = Fn4628(m)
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
	jL = Fn4624(m)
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
	dE = Fn4563(m, P)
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
	jR = Fn9499(m, j)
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
	jV = Fn4568(m, j)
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
	j0 = Fn9499(m, j)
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
	j4 = Fn9645(m, j)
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
	ki = Fn9617(m, h, aT)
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
	kl = Fn9523(m, h, 25328200, dL)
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
	ko = *(*int32)(unsafe.Add(a, _consts[73]))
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
	kr = Fn9951(m, 25302418, 14)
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
	*(*int32)(unsafe.Add(a, _consts[73])) = b0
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
	kK = Fn10647(m, aU, b1, 2)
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
	le = Fn10958(m, aW, 2865, b4, b4)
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
	lh = Fn9551(m, aY)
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
	lk = Fn4628(m)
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
	ln = Fn4624(m)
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
	dX = Fn4563(m, Q)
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
	lt = Fn9499(m, k)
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
	lx = Fn4568(m, k)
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
	lC = Fn9499(m, k)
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
	lG = Fn9645(m, k)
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
	lU = Fn9617(m, h, a2)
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
	lX = Fn9523(m, h, 25332106, d4)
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
	mk = Fn7583(m, cd)
	a = m.M
	b = m.StepsLeft
	a5 = mk
	a6 = 2
	cg = cf
	a7 = cf + 15
	goto em
en:
	m.StepsLeft = b - 1
	mm = Fn10564(m, a5, a7, 4924)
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
	mr = Fn9518(m, a8)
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
func Fn8579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aP = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aP
	bW = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	m.StepsLeft = b - 1
	bX = Fn10786(m, bW)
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
	cg = Fn10941(m, R, ak, aY)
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
	cx = Fn8577(m, z, i, d)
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
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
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
	cJ = *(*int32)(unsafe.Add(a, _consts[11]))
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
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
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
		bb = 28506244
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
	ba = 28507740
aR:
	bb = ba
aN:
	cO = *(*int32)(unsafe.Add(a, uint32(bb)))
	H = cO
	goto d
aP:
	cN = *(*int32)(unsafe.Add(a, _consts[74]))
	H = cN
	goto d
aO:
	cM = *(*int32)(unsafe.Add(a, _consts[75]))
	H = cM
	goto d
aQ:
	ba = 28506172
	goto aR
M:
	m.StepsLeft = b - 1
	cS = Fn9622(m, e, c)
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
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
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
	dh = Fn7411(m, I, X)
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
	dm = Fn7412(m, x)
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
	Fn4461(m, av, X, 25239909)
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
	dW = Fn10872(m, ad, aC, aD, aE, bk)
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
	ec = Fn4194(m, af, e, ag)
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
	ek = *(*int32)(unsafe.Add(a, _consts[17]))
	ah = ek
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5041(m, ah, 25273556, 0)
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
	ep = *(*int32)(unsafe.Add(a, _consts[17]))
	aJ = ep
	goto at
au:
	m.StepsLeft = b - 1
	Fn5041(m, aJ, 25281877, 0)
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
func Fn9368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Q = 25262666
	al = u
	goto c
aN:
	*(*int32)(unsafe.Add(a, uint32(H))) = 4
	ai = c
	aj = d
	ak = f
	Q = 25256474
	al = u
	goto c
aM:
	*(*int32)(unsafe.Add(a, uint32(H))) = 3
	ai = c
	aj = d
	ak = f
	Q = 25239929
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
	dU = Fn10958(m, ar, 2865, aY, aY)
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
	dX = Fn9551(m, at)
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
	d0 = Fn4628(m)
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
	d3 = Fn4624(m)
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
	bW = Fn4563(m, J)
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
	d9 = Fn9499(m, g)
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
	ed = Fn4568(m, g)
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
	ei = Fn9499(m, g)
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
	em = Fn9645(m, g)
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
	eG = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(eG) <= uint32(ay) {
		ba = V
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[54]))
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
	eP = Fn9660(m, C)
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
	eT = Fn9645(m, C)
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
	fg = Fn10839(m, s, 3473, bj, bj)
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
	fm = Fn7600(m, s)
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
	fB = Fn9661(m, O)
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
	fW = Fn4566(m, Z)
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
	fZ = Fn4566(m, aC)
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
	f2 = Fn4602(m, Z, aC, aF, bs)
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
	gB = Fn4598(m, aa, cx)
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
	gH = Fn4598(m, aH, by)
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
	hc = Fn4566(m, aI)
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
	hf = *(*int32)(unsafe.Add(a, _consts[61]))
	if hf <= cI {
		bD = 0
		goto x
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cI<<4)+uint32(_consts[62])))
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
	hI = Fn4566(m, aJ)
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
	hL = *(*int32)(unsafe.Add(a, _consts[61]))
	if hL <= cP {
		bG = 0
		goto z
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cP<<4)+uint32(_consts[62])))
	bG = hM
z:
	cR = bG
	goto y
au:
	m.StepsLeft = b - 1
	hY = Fn9514(m, i, aK, ac, 34, 2)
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
	io = Fn7627(m, G, 5, 25250458, 3377)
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
	it = Fn9583(m, aO, ag)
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
	c0 = *(*int32)(unsafe.Add(a, _consts[14]))
	iw = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if iw != 0 {
		bL = c0
		goto cW
	}
	aQ = c0
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn5041(m, aQ, 25257825, 0)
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
	Fn5041(m, bL, 25220861, 0)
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
	iU = *(*int32)(unsafe.Add(a, _consts[22]))
	bN = iU
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5041(m, bN, 25289791, 0)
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
func Fn9627(m *base.Module, l0 int32, l1 int32) int32 {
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
	bR = Fn4566(m, I)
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
	bU = Fn4566(m, N)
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
	bX = Fn4602(m, I, N, Q, am)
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
	ci = Fn9569(m, n)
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
	cn = Fn9569(m, h)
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
	cv = Fn4611(m, j, d, Y, e)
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
	cz = Fn4611(m, i, c, Z, e)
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
	cH = Fn4609(m, j, d, e)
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
	cL = Fn4609(m, i, c, e)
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
func Fn9827(m *base.Module, l0 int32, l1 int32) int32 {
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
	bU = Fn9569(m, f)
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
	b5 = Fn3989(m, r, D)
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
	b9 = Fn11038(m, Q)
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
		E = 28506244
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
	aX = 28507740
ao:
	E = aX
	goto b
am:
	E = 28506240
	goto b
al:
	E = 28506236
	goto b
an:
	aX = 28506172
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
	ci = Fn9485(m, U, d, a1)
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
	cr = Fn4566(m, v)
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
	cu = *(*int32)(unsafe.Add(a, _consts[61]))
	if cu <= ba {
		G = 0
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[62])))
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
	cC = Fn4612(m, t, s, aa, z)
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
	cW = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = cW
	goto a0
a1:
	av = 1
	m.StepsLeft = b - 1
	cY = Fn4179(m, ad, av, av)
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
	df = Fn3989(m, r, I)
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
	dj = Fn11038(m, aw)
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
func Fn9860(m *base.Module, l0 int32, l1 int32) int32 {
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
	cf = Fn4611(m, ab, ad, ac, d)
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
	ck = Fn4612(m, af, ag, ah, d)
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
	cr = Fn4611(m, L, n, ai, d)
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
	cy = Fn4612(m, ak, al, q, d)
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
	bu = *(*int32)(unsafe.Add(a, _consts[14]))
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
	Fn5041(m, am, 25231057, 0)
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
	Fn5041(m, a3, 25231097, e)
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
func Fn10634(m *base.Module, l0 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, _consts[56]))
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
	ae = *(*int32)(unsafe.Add(a, _consts[56]))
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
	af = Fn11098(m)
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
	al = Fn11098(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = al
	bk = *(*int32)(unsafe.Add(a, uint32(al+28)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	am = bl
	goto ab
u:
	m.StepsLeft = c - 1
	bn = Fn10635(m, b)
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
	C = *(*int32)(unsafe.Add(a, _consts[40]))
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
	bz = *(*int32)(unsafe.Add(a, _consts[56]))
	if bz != ax {
	}
	bA = *(*int32)(unsafe.Add(a, _consts[76]))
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
		r = 28506244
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
	aw = 28507740
al:
	r = aw
	goto d
aj:
	r = 28506240
	goto d
ai:
	r = 28506236
	goto d
ak:
	aw = 28506172
	goto al
F:
	m.StepsLeft = c - 1
	bC = Fn9388(m, D, b, s)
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
	bF = *(*int32)(unsafe.Add(a, _consts[56]))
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
	R = 25240382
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
	Fn5069(m, R, E)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto aw
	}
	goto at
au:
	m.StepsLeft = c - 1
	Fn5072(m)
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
	cv = *(*int32)(unsafe.Add(a, _consts[77]))
	G = cv
	H = aM
	goto aC
aD:
	if G == 0 {
		goto aJ
	}
	cx = *(*int32)(unsafe.Add(a, _consts[78]))
	if cx == 0 {
		T = G
		goto j
	}
	m.StepsLeft = c - 1
	aN = Fn11098(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aN
	I = aN
	goto aE
aJ:
	T = 28490368
	goto j
aF:
	m.StepsLeft = c - 1
	cz = Fn11152(m, I)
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
	cQ = Fn10631(m, b, f)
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
func Fn10846(m *base.Module, l0 int32, l1 int32) int32 {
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
	cI = *(*int32)(unsafe.Add(a, _consts[56]))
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
	bk = *(*int32)(unsafe.Add(a, _consts[59]))
	bl = *(*int32)(unsafe.Add(a, _consts[56]))
	if bl != 0 {
		aj = bl
		goto l
	}
	m.StepsLeft = b - 1
	bm = Fn11098(m)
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
	bt = *(*int32)(unsafe.Add(a, _consts[56]))
	if bt != 0 {
		aN = bt
		goto m
	}
	m.StepsLeft = b - 1
	bu = Fn11098(m)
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
	Fn11442(m, aO, al, aP, aP, ai)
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
	dp = Fn11522(m)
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
	Fn5611(m, c, g)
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
	if aT == 27872692 {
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
	Fn5081(m, aq, 27872692)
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
	d0 = Fn9388(m, as, aS, ar)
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
	Fn5082(m, V, 25223301)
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
	eD = *(*int32)(unsafe.Add(a, _consts[77]))
	ay = eD
	az = bW
	goto bs
bt:
	if ay == 0 {
		goto bz
	}
	eF = *(*int32)(unsafe.Add(a, _consts[78]))
	if eF == 0 {
		a1 = ay
		goto o
	}
	m.StepsLeft = b - 1
	bX = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bX
	aA = bX
	goto bu
bz:
	a1 = 28490368
	goto o
bv:
	m.StepsLeft = b - 1
	eH = Fn11152(m, aA)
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
	e1 = Fn9388(m, Y, aC, Z)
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
	fa = Fn10846(m, ab, c)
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
	ff = Fn4402(m, aJ, G)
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
	Fn5611(m, x, H)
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
	Fn4364(m, aK, a5)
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
	f6 = Fn11525(m, a7, a8, a9)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		goto bN
	}
	goto r
aD:
	gj = *(*int32)(unsafe.Add(a, _consts[56]))
	if gj == 0 {
		goto bO
	}
bP:
	m.G0 = F + 16
	m.StepsLeft = b
	return ci
bO:
	E = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn10057(m, E, cj)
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
	Fn10039(m, E+40)
	a = m.M
	b = m.StepsLeft
	goto bR
}
func Fn10963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	co = Fn5978(m, av, T, ax)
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
	cI = Fn10846(m, c, X)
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
	cN = Fn10902(m, f, Y, j, 0)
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
	dd = *(*int32)(unsafe.Add(a, _consts[77]))
	ab = dd
	ac = bo
	goto aD
aE:
	if ab == 0 {
		goto aK
	}
	df = *(*int32)(unsafe.Add(a, _consts[78]))
	if df == 0 {
		aD = ab
		goto h
	}
	m.StepsLeft = b - 1
	bp = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bp
	ad = bp
	goto aF
aK:
	aD = 28490368
	goto h
aG:
	m.StepsLeft = b - 1
	dh = Fn11152(m, ad)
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
	dB = Fn9388(m, N, ag, O)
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
	dJ = Fn10902(m, aG, ao, j, 0)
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
func Fn11057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bY = Fn11057(m, o, I, j)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[79]))
	X = U & -4
	Y = b5
	goto u
v:
	m.StepsLeft = b - 1
	b7 = Fn10808(m, k, X, Y, 0)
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
	cg = Fn5704(m, l, 4)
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
	cA = Fn5607(m, aD, af, aE)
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
	Fn5622(m, aj)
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
	dE = *(*int32)(unsafe.Add(a, _consts[14]))
	aL = dE
	aM = ak
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5041(m, aL, 25349861, aM)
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
func Fn12419(m *base.Module, l0 int32) int32 {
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
	W = Fn12700(m, aq, r)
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
	aT = Fn12700(m, c8, w)
	a = m.M
	b = m.StepsLeft
	bX = 0
	aU = base.B2i32(aT == bX)
	if aU != bX {
		*(*int32)(unsafe.Add(a, _consts[47])) = 48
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
	dc = Fn12469(m, O, ax, aw, R, aI)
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
	*(*int32)(unsafe.Add(a, _consts[47])) = x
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
	*(*int32)(unsafe.Add(a, _consts[47])) = 48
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
	dI = Fn12533(m, ak, aA, aB)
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
	dM = Fn12496(m, aC, ak, aA, aB)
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
	d0 = *(*int32)(unsafe.Add(a, _consts[47]))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(cd<<2)+uint32(_consts[80])))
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
func Fn12607(m *base.Module, l0 float64, l1 float64) float64 {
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
	aq = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[81])))
	D = base.F64_add(base.F64_mul(ap, aq), float64(-1))
	ar = *(*float64)(unsafe.Add(a, _consts[82]))
	as = base.F64_mul(D, ar)
	at = base.F64_mul(D, as)
	ah = 52
	au = base.F64_convert_i64_s(x >> (uint(ah) % 64))
	aO = *(*float64)(unsafe.Add(a, _consts[83]))
	aP = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[84])))
	av = base.F64_add(base.F64_mul(au, aO), aP)
	aw = base.F64_mul(aq, base.F64_sub(base.F64_reinterpret_i64(ag), ap))
	e = base.F64_add(D, aw)
	E = base.F64_add(av, e)
	F = base.F64_add(at, E)
	ax = base.F64_mul(ar, e)
	aQ = *(*float64)(unsafe.Add(a, _consts[85]))
	aR = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[86])))
	G = base.F64_mul(e, ax)
	aS = *(*float64)(unsafe.Add(a, _consts[87]))
	aT = *(*float64)(unsafe.Add(a, _consts[88]))
	aU = *(*float64)(unsafe.Add(a, _consts[89]))
	aV = *(*float64)(unsafe.Add(a, _consts[90]))
	aW = *(*float64)(unsafe.Add(a, _consts[91]))
	aX = *(*float64)(unsafe.Add(a, _consts[92]))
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
	aZ = Fn12587(m, g, float64(3.105036184601418e+231))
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
		aN = Fn12587(m, 0, float64(1.2882297539194267e-231))
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return aN
	}
	m.StepsLeft = b - 1
	aM = Fn12587(m, 0, float64(3.105036184601418e+231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aM
e:
	a0 = *(*float64)(unsafe.Add(a, _consts[93]))
	aA = *(*float64)(unsafe.Add(a, _consts[94]))
	aB = base.F64_add(base.F64_mul(J, a0), aA)
	aC = base.F64_sub(aB, aA)
	a1 = *(*float64)(unsafe.Add(a, _consts[95]))
	a2 = *(*float64)(unsafe.Add(a, _consts[96]))
	j = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, ao), I), base.F64_mul(l1, base.F64_add(base.F64_add(ay, base.F64_sub(F, H)), base.F64_sub(H, I)))), base.F64_add(base.F64_mul(aC, a1), base.F64_add(base.F64_mul(aC, a2), J)))
	K = base.F64_mul(j, j)
	a3 = *(*float64)(unsafe.Add(a, _consts[97]))
	a4 = *(*float64)(unsafe.Add(a, _consts[98]))
	a5 = *(*float64)(unsafe.Add(a, _consts[99]))
	a6 = *(*float64)(unsafe.Add(a, _consts[100]))
	y = base.I64_reinterpret_f64(aB)
	X = base.I32_wrap_i64(y) << 4 & 2032
	a7 = *(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[101])))
	L = base.F64_add(base.F64_mul(base.F64_mul(K, K), base.F64_add(base.F64_mul(j, a3), a4)), base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(j, a5), a6)), base.F64_add(a7, j)))
	aL = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[102])))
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
	aY = Fn12587(m, g, float64(1.2882297539194267e-231))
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
func Fn12676(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, r, s, t, i, u, v, w, j, x, k, y, l, z, A, d int32
	var c, e, B, n, C, D, E, F, o, f, G, g, p, h, q, H int32
	var I, J, K int32
	if (l0^l1)&3 != 0 {
		goto d
	}
	if l1&3 == 0 {
		d = l0
		c = l1
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
	if r == 0 {
		goto a
	}
	s = 1
	t = l0 + s
	i = l1 + s
	if i&3 == 0 {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	if u == 0 {
		goto a
	}
	v = 2
	w = l0 + v
	j = l1 + v
	if j&3 == 0 {
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	if x == 0 {
		goto a
	}
	k = 3
	y = l0 + k
	l = l1 + k
	if l&k == 0 {
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(z)
	if z == 0 {
		goto a
	}
	A = 4
	d = l0 + A
	c = l1 + A
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	B = -2139062144
	if (16843008-e|e)&B != B {
		g = d
		p = c
		h = e
		goto c
	}
	n = d
	C = c
	D = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	E = 4
	F = n + E
	o = C + E
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	G = -2139062144
	if (16843008-f|f)&G == G {
		n = F
		C = o
		D = f
		goto h
	}
	g = F
	p = o
	h = f
c:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(h)
	if h&255 == 0 {
		goto a
	}
	q = p + 1
	H = g
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	if K != 0 {
		q = q + I
		H = J
		goto i
	}
a:
	m.StepsLeft = b
	return l0
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = l0
	p = l1
	h = L
	goto c
e:
	d = t
	c = i
	goto b
f:
	d = w
	c = j
	goto b
g:
	d = y
	c = l
	goto b
	goto a
}
