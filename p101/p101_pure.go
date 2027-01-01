package p101

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p91"
	"unsafe"
)

func Fn468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, dn, do, dp, dq, dr, f, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, R, K, d, cg, S, ch, T, U, V, W, X, L, dE int32
	var dF, dG, dH, dI, dJ, dK, h, dL, dM, ci, c, N, dN, dO, cj, ck int32
	var dP, dQ, dR, dS, dT, a1, dU, dV, dW, as, a2, a3, dX, dY, dZ, d0 int32
	var d1, d2, d3, a4, d4, cl, d5, d6, a5, d7, cm, d8, d9, cn, co, ea int32
	var eb, ec, ed, ee, ef, a6, eg, eh, ei, ej, ek, el, em, at, en, cp int32
	var eo, ep, eq, er, es, a7, et, eu, e, cq, ev, ew, ex, ey, ez, eA int32
	var eB, aa, eC, a8, eD, eE, cr, cs, a9, eF, ct, eG, eH, cu, eI, eJ int32
	var ab, eK, eL, cv, eM, eN, eO, eP, eQ, eR, eS, eT, eU, cw, eV, eW int32
	var cx, eX, af, ag, eY, eZ, e0, e1, e2, e3, ba, e4, e5, e6, cy, e7 int32
	var cz, e8, au, e9, bb, fa, fb, fc, fd, fe, av, ff, fg, fh, fi, bc int32
	var ah, cA, cB, fj, fk, fl, fm, fn, fo, fp, cC, fq, fr, bd, fs, aw int32
	var be, ax, ft, cD, fu, fv, bf, fw, cE, cF, fx, fy, fz, fA, fB, fC int32
	var ay, fD, fE, fF, cG, fG, bg, fH, az, fI, bh, bi, fJ, bj, fK, fL int32
	var fM, fN, fO, fP, fQ, cH, fR, O, ac, aA, bk, aB, ai, j, k, l int32
	var fS, bl, fT, aj, fU, fV, fW, fX, fY, ak, fZ, f0, f1, f2, f3, al int32
	var ad, cI, cJ, bm, f4, f5, f6, f7, f8, f9, ga, aC, gb, gc, cK, gd int32
	var ge, bn, P, gf, aD, gg, cL, gh, gi, aE, gj, gk, aF, gl, gm, cM int32
	var gn, bo, gp, gq, gr, bp, bq, br, gs, cN, gt, gu, gv, bs, bt, bu int32
	var bv, bw, gw, gx, gy, gz, gA, gB, am, gC, gD, gE, gF, H, gG, aG int32
	var aH, C, gH, gI, gJ, gK, cO, Q, aI, E, F, gL, gM, bx, gN, gO int32
	var gP, gQ, gR, by, gS, gT, gU, an, cP, cQ, gV, gW, gX, gY, gZ, g0 int32
	var g1, cR, g2, cS, g3, aJ, aK, g4, cT, bz, g5, g6, Y, g7, bA, cU int32
	var g8, cV, cW, g9, ha, hb, hc, hd, he, bB, hf, hg, hh, cX, hi, cY int32
	var cZ, aL, hj, hk, I, hl, c0, hm, hn, i, ho, hp, c1, c2, bC, ao int32
	var ap, hq, aM, bD, bE, hr, hs, ht, c3, hu, c4, hv, c5, aN, hw, hx int32
	var hy, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, hz, hA, hB, hC int32
	var hD, hE, hF, hG, aO, hH, hI, hJ, hK, hL, hM, hN, bQ, hO, c6, hP int32
	var hQ, bR, hR, c7, hS, hT, c8, c9, hU, hV, hW, hX, hY, da, hZ, h0 int32
	var h1, h2, h3, h4, h5, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var h6, h7, h8, h9, ia, ib, ic, id, aP, ie, ig, ih, ii, ij, ik, il int32
	var b3, im, db, in, io, b4, ip, dc, iq, ir, dd, de, is, it, iu, iv int32
	var iw, df, ix, iy, iz, iA, iB, iC, iD, aq, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, iE, iF, iG, n, o, p, q, r, s, t, u, v int32
	var w, x, y, iH, iI, iJ, iK, iL, iM, g, iN, iO, iP int32
	var dg, iQ, iR, b5, G, b6, dh, b7, b8, iS, Z, iT, iU, b9, ca, iV float64
	var cb, cc, di, iW, ar, ae, dj, z, iX, J, cd, ce, a0, A, B float64
	var dk, dl, dm, iY, iZ, cf, i0 int64
	_ = gt
	D = 0
	dg = float64(0)
	dn = m.G1
	if dn == 2 {
		goto m
	}
	R = l0
	K = l1
	d = l2
	cg = D
	S = D
	ch = D
	T = D
	U = D
	b5 = dg
	V = D
	W = D
	X = D
	L = D
	G = dg
n:
	dE = m.G1
	if dE == 2 {
		goto o
	}
	h = D
p:
	dL = m.G1
	if dL == 0 {
		goto q
	}
	c = cg
	N = ch
r:
	dN = m.G1
	if dN == 0 {
		goto s
	}
	b7 = b5
t:
	dO = m.G1
	cj = 0
	if base.B2i32(dO == cj)|base.B2i32(h == cj) != 0 {
		goto u
	}
v:
	ek = m.G1
	if ek == 0 {
		goto w
	}
	b8 = b7
x:
	el = m.G1
	if el == 0 {
		goto y
	}
	at = R
z:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	dj = b8
B:
	cz = at
	z = dj
C:
	e8 = m.G1
	if e8 != 0 {
		goto D
	}
	au = c + 72
E:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	bg = au
G:
	fH = m.G1
	if fH != 0 {
		goto H
	}
	az = base.B2i32(bg == -1)
I:
	fI = m.G1
	if fI == 0 {
		goto J
	}
	O = az
	ac = K
	aA = S
	bk = N
	aB = T
	ai = U
	j = V
	k = W
	l = X
K:
	fS = m.G1
	if fS == 0 {
		goto L
	}
	bl = bk
M:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
O:
	H = bl
P:
	gG = m.G1
	if gG == 0 {
		goto Q
	}
	aG = aA
	aH = aB
	C = L
R:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
T:
	gJ = m.G1
	if gJ == 0 {
		goto U
	}
	Q = ac
	aI = aG
	E = aH
	F = ai
V:
	gL = m.G1
	if gL|aI != 0 {
		goto W
	}
	cZ = 1
	aL = O<<(uint(cZ)%32) | cZ
X:
	hj = m.G1
	if hj == 0 {
		goto Y
	}
	I = aI
	J = G
Z:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
	i = aL
ab:
	ho = m.G1
	if ho == 0 {
		goto ac
	}
	bC = Q
	ao = d
	ap = H
ad:
	hq = m.G1
	if hq == 0 {
		goto ae
	}
	bE = bC
af:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(h == 7) != 0 {
		goto ag
	}
ah:
	ht = m.G1
	if ht == 0 {
		goto ai
	}
	c3 = bE
aj:
	hu = m.G1
	if hu == 0 {
		goto ak
	}
	aN = c3
al:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(h == 8) != 0 {
		goto am
	}
an:
	hy = m.G1
	if hy == 0 {
		goto ao
	}
	bF = i
	bG = aN
	bH = ao
	bI = I
	bJ = ap
	bK = E
	bL = F
	bM = j
	bN = k
	bO = l
	bP = C
	cd = J
ap:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(h == 9) != 0 {
		goto aq
	}
ar:
	h5 = m.G1
	if h5 == 0 {
		goto as
	}
	bS = bF
	bT = bG
	bU = bH
	bV = bI
	bW = bJ
	bX = bK
	bY = bL
	bZ = bM
	b0 = bN
	b1 = bO
	b2 = bP
	ce = cd
at:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(h == 10) != 0 {
		goto au
	}
av:
	iD = m.G1
	if iD == 0 {
		goto aw
	}
	aq = bS
	aQ = bT
	aR = bU
	aS = bV
	aT = bW
	aU = bX
	aV = bY
	aW = bZ
	aX = b0
	aY = b1
	aZ = b2
	a0 = ce
d:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(h == 11) != 0 {
		goto ax
	}
ay:
	iG = m.G1
	if iG == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + -64
	dr = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	du = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(f)+28))
	iQ = *(*float64)(unsafe.Add(a, uint32(f)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(f)+40))
	dA = *(*int32)(unsafe.Add(a, uint32(f)+44))
	dB = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dC = *(*int32)(unsafe.Add(a, uint32(f)+52))
	iR = *(*float64)(unsafe.Add(a, uint32(f)+56))
	dD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = ds
	K = dD
	d = dt
	cg = du
	S = dv
	ch = dw
	T = dx
	U = dy
	b5 = iQ
	V = dz
	W = dA
	X = dB
	L = dC
	G = iR
	goto n
a:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = y
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = x
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = B
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - -64
	m.StepsLeft = b
	return 0
o:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	h = dK
	goto p
q:
	dM = m.G0
	ci = dM - 96
	m.G0 = ci
	c = ci
	N = base.B2i32(R < 0)
	goto r
s:
	if N != 0 {
		dh = b5
		goto aA
	}
	b6 = float64(2.299161e+06)
	switch R {
	case 0:
		cz = R
		z = b6
		goto C
	case 1:
		b8 = b6
		goto x
	default:
		dh = b6
	}
aA:
	b7 = dh
	goto t
u:
	ck = 0
	dP = m.G1
	if dP == 2 {
		goto aB
	}
	as = R
	a2 = ck
	a3 = 1
aC:
	dX = m.G1
	if dX == 2 {
		goto aD
	}
	a4 = ck
aE:
	d4 = m.G1
	cl = 0
	if base.B2i32(d4 == cl)|base.B2i32(a4 == cl) != 0 {
		goto aF
	}
	a5 = as
aG:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(a4 == 1) != 0 {
		goto aH
	}
aI:
	d9 = m.G1
	if d9 == 0 {
		goto aJ
	}
aK:
	ej = m.G1
	if ej == 1 {
		n = R
		o = K
		p = d
		q = S
		r = N
		s = T
		t = U
		A = b7
		u = V
		v = W
		w = X
		x = L
		B = G
		y = 0
		goto a
	}
	goto v
aB:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 12
	dT = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(a1)))
	dV = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	as = dU
	a2 = dV
	a3 = dW
	goto aC
f:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = co
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cn
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a3
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 12
	goto aK
aD:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	a4 = d3
	goto aE
aF:
	m.StepsLeft = b - 1
	d5 = Fn10881(m, as, a2, a3)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		cn = as
		co = 0
		goto f
	}
	a5 = d5
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5273(m, a5)
	a = m.M
	b = m.StepsLeft
	cm = 1
	d8 = m.G1
	if d8 == cm {
		cn = a5
		co = cm
		goto f
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	em = *(*int32)(unsafe.Add(a, uint32(K)))
	at = em
	goto z
A:
	cp = 0
	eo = m.G1
	if eo == 2 {
		goto aL
	}
	e = at
	cq = cp
	Z = float64(0)
aM:
	ev = m.G1
	if ev == 2 {
		goto aN
	}
	aa = cp
aO:
	eC = m.G1
	if eC != 0 {
		goto aP
	}
	a8 = base.B2i32(e == 0)
aQ:
	eD = m.G1
	if eD == 0 {
		goto aR
	}
	a9 = a8
aS:
	eF = m.G1
	ct = 0
	if base.B2i32(eF == ct)|base.B2i32(aa == ct) != 0 {
		goto aT
	}
aU:
	eH = m.G1
	if eH == 0 {
		goto aV
	}
	cu = a9
aW:
	eI = m.G1
	if eI == 0 {
		goto aX
	}
	ab = cu
aY:
	eK = m.G1
	if eK == 0 {
		goto aZ
	}
a0:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(aa == 1) != 0 {
		goto a1
	}
	b9 = Z
a2:
	eN = m.G1
	if eN == 0 {
		goto a3
	}
	ca = b9
a4:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(aa == 2) != 0 {
		goto a5
	}
	cb = ca
a6:
	eQ = m.G1
	if eQ == 0 {
		goto a7
	}
	cc = cb
a8:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(aa == 3) != 0 {
		goto a9
	}
ba:
	eT = m.G1
	if eT == 0 {
		goto bb
	}
	di = cc
bc:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aa == 4) != 0 {
		goto bd
	}
	cx = e
be:
	eX = m.G1
	if eX == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cy = 1
	e7 = m.G1
	if e7 == cy {
		n = at
		o = K
		p = d
		q = S
		r = N
		s = T
		t = U
		A = b8
		u = V
		v = W
		w = X
		x = L
		B = G
		y = cy
		goto a
	}
	dj = ae
	goto B
aL:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 16
	es = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(a7)))
	iS = *(*float64)(unsafe.Add(a, uint32(a7)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	e = et
	cq = eu
	Z = iS
	goto aM
c:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ag
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = e
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = af
	*(*float64)(unsafe.Add(a, uint32(ba)+8)) = ar
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 16
	ae = float64(0)
	goto b
aN:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aa = eB
	goto aO
aP:
	a8 = cq
	goto aQ
aR:
	if a8 == 0 {
		goto bg
	}
bh:
	cr = 0
	cs = base.B2i32(e&1 == cr)
	if cs == cr {
		goto bi
	}
	a9 = cs
	goto aS
bg:
	eE = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		cu = eE
		goto aW
	}
	goto bh
bi:
	ae = base.F64_convert_i32_s(e >> 1)
	goto b
aT:
	m.StepsLeft = b - 1
	Fn5161(m, e, 25187920)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		af = a9
		ar = Z
		ag = 0
		goto c
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = eJ&31 - 4
	goto aY
aZ:
	switch ab {
	case 0:
		goto bj
	case 1:
		cc = Z
		goto a8
	default:
		di = Z
		goto bc
	case 6:
	case 11:
		ca = Z
		goto a4
	}
	goto a0
bj:
	iT = *(*float64)(unsafe.Add(a, uint32(e+12)))
	ae = iT
	goto b
a1:
	m.StepsLeft = b - 1
	iU = Fn4295(m, e)
	a = m.M
	b = m.StepsLeft
	cv = 1
	eM = m.G1
	if eM == cv {
		af = ab
		ar = Z
		ag = cv
		goto c
	}
	b9 = iU
	goto a2
a3:
	ae = b9
	goto b
a5:
	m.StepsLeft = b - 1
	iV = Fn7722(m, e)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		af = ab
		ar = ca
		ag = 2
		goto c
	}
	cb = iV
	goto a6
a7:
	ae = cb
	goto b
a9:
	m.StepsLeft = b - 1
	Fn5161(m, e, 25187920)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		af = ab
		ar = cc
		ag = 3
		goto c
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	cw = 4
	m.StepsLeft = b - 1
	eV = Fn7699(m, e, cw, 25187920, 3505)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		af = ab
		ar = di
		ag = cw
		goto c
	}
	cx = eV
	goto be
bf:
	iW = *(*float64)(unsafe.Add(a, uint32(cx+12)))
	ae = iW
	goto b
D:
	au = cz
	goto E
F:
	bb = 0
	fa = m.G1
	if fa == 2 {
		goto bk
	}
	bc = 28457844
	ah = au
	cA = bb
	cB = bb
bl:
	fj = m.G1
	if fj == 2 {
		goto bm
	}
	cC = bb
bn:
	fq = m.G1
	if fq == 0 {
		goto bo
	}
	aw = bc
	be = cA
	ax = cB
bp:
	ft = m.G1
	cD = 0
	if base.B2i32(ft == cD)|base.B2i32(cC == cD) != 0 {
		goto bq
	}
	bf = aw
br:
	fw = m.G1
	if fw == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fG = m.G1
	if fG == 1 {
		n = au
		o = K
		p = d
		q = S
		r = N
		s = T
		t = U
		A = z
		u = V
		v = W
		w = X
		x = L
		B = G
		y = 2
		goto a
	}
	bg = cG
	goto G
bk:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 16
	fe = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(av)))
	fg = *(*int32)(unsafe.Add(a, uint32(av)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(av)+12))
	bc = ff
	ah = fg
	cA = fi
	cB = fh
	goto bl
bt:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = 0
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = be
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 16
	cG = 0
	goto g
bm:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	cC = fp
	goto bn
bo:
	fr = m.G0
	bd = fr - 16
	m.G0 = bd
	fs = *(*int32)(unsafe.Add(a, uint32(bc)))
	aw = fs
	be = bd + 8
	ax = bd
	goto bp
bq:
	m.StepsLeft = b - 1
	fu = Fn12526(m, aw, 1, be)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bt
	}
	bf = fu
	goto br
bs:
	if bf != 0 {
		goto bu
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cE
	dk = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	dl = 1000000000
	dm = base.I64_div_u_s(dk, dl)
	*(*int64)(unsafe.Add(a, uint32(ah))) = dm
	iY = dk - dm*dl
	*(*uint32)(unsafe.Add(a, uint32(ah)+8)) = uint32(iY)
	cF = cE
bv:
	m.G0 = ax + 16
	cG = cF
	goto g
bu:
	*(*int32)(unsafe.Add(a, _consts[0])) = bf
	cF = -1
	goto bv
H:
	az = bg
	goto I
J:
	if az != 0 {
		bF = az
		bG = K
		bH = d
		bI = S
		bJ = N
		bK = T
		bL = U
		bM = V
		bN = W
		bO = X
		bP = L
		cd = G
		goto ap
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = iZ
	bh = c + 16
	cf = *(*int64)(unsafe.Add(a, uint32(c - -64)))
	if 18310926899920143615 <= uint64(cf-67908586878892801) {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, _consts[0])) = 61
	bj = 0
by:
	fK = base.B2i32(bj == 0)
	if bj == 0 {
		bS = fK
		bT = K
		bU = d
		bV = S
		bW = N
		bX = T
		bY = U
		bZ = V
		b0 = W
		b1 = X
		b2 = L
		ce = G
		goto at
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+80))
	O = fR
	ac = fL
	aA = base.B2i32(4294794494 < uint32(cH-86401))
	bk = cH
	aB = fQ
	ai = fP
	j = fM
	k = fN
	l = fO
	goto K
bw:
	bi = 0
	m.StepsLeft = b - 1
	Fn12625(m, cf, bi, c+48, c+52, bi, c+56)
	a = m.M
	b = m.StepsLeft
	i0 = int64(*(*int32)(unsafe.Add(a, uint32(bh)+36)))
	m.StepsLeft = b - 1
	fJ = Fn12624(m, cf+i0, bh)
	a = m.M
	b = m.StepsLeft
	if bi <= fJ {
		bj = bh
		goto by
	}
	goto bx
L:
	if aA != 0 {
		H = bk
		goto P
	}
	bl = 0
	goto M
N:
	aj = 0
	fU = m.G1
	if fU == 2 {
		goto bz
	}
	al = 25289717
	ad = aj
	cI = aj
	cJ = aj
	bm = aj
bA:
	f4 = m.G1
	if f4 == 2 {
		goto bB
	}
	aC = aj
bC:
	gb = m.G1
	if gb == 0 {
		goto bD
	}
	bn = cI
	P = cJ
bE:
	gf = m.G1
	if gf == 0 {
		goto bF
	}
	aD = bn
bG:
	gg = m.G1
	cL = 0
	if base.B2i32(gg == cL)|base.B2i32(aC == cL) != 0 {
		goto bH
	}
	aE = aD
bI:
	gj = m.G1
	if gj == 0 {
		goto bJ
	}
	aF = bm
bK:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(aC == 1) != 0 {
		goto bL
	}
	bo = ad
bM:
	gp = m.G1
	if gp == 0 {
		goto bN
	}
	bp = al
	bq = bo
	br = aE
bO:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(aC == 2) != 0 {
		goto bP
	}
h:
	gv = m.G1
	if gv == 0 {
		goto bQ
	}
i:
	gF = m.G1
	if gF == 1 {
		n = O
		o = ac
		p = d
		q = aA
		r = bl
		s = aB
		t = ai
		A = z
		u = j
		v = k
		w = l
		x = L
		B = G
		y = 3
		goto a
	}
	goto O
bz:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 20
	fY = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	f0 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = fZ
	ad = f3
	cI = f0
	cJ = f1
	bm = f2
	goto bA
e:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = bw
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bs
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = bv
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 20
	goto i
bB:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	aC = ga
	goto bC
bD:
	gc = m.G0
	cK = gc - 16
	m.G0 = cK
	m.StepsLeft = b - 1
	gd = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	bn = base.B2i32(ge&-3 == 0)
	P = cK
	goto bE
bF:
	if bn != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ad
	aD = P + 8
	goto bG
bH:
	m.StepsLeft = b - 1
	gh = Fn11179(m, aD)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		bs = al
		bt = ad
		bu = aD
		bv = bm
		bw = 0
		goto e
	}
	aE = gh
	goto bI
bJ:
	gk = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aF = gk
	goto bK
bL:
	m.StepsLeft = b - 1
	gm = Fn5107(m, 0, aE, aF, al, ad)
	a = m.M
	b = m.StepsLeft
	cM = 1
	gn = m.G1
	if gn == cM {
		bs = al
		bt = ad
		bu = aE
		bv = aF
		bw = cM
		goto e
	}
	bo = gm
	goto bM
bN:
	gq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bo
	gr = *(*int32)(unsafe.Add(a, _consts[2]))
	bp = gq
	bq = gr
	br = P + 12
	goto bO
bP:
	cN = 1
	m.StepsLeft = b - 1
	gt = Fn11034(m, bp, bq, cN, br)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == cN {
		bs = bp
		bt = bq
		bu = br
		bv = aF
		bw = 2
		goto e
	}
	goto h
bQ:
	m.G0 = P + 16
	goto i
Q:
	aG = c + 92
	aH = aB<<1 + 3801
	C = c + 12
	goto R
S:
	m.StepsLeft = b - 1
	Fn501(m, aH, float64(-1), aG, C)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		n = O
		o = ac
		p = d
		q = aG
		r = H
		s = aH
		t = ai
		A = z
		u = j
		v = k
		w = l
		x = C
		B = G
		y = 4
		goto a
	}
	goto T
U:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if ac == 60 {
		goto bR
	}
	cO = ac
bS:
	Q = cO
	aI = base.B2i32(O+1073741824 < 0)
	E = gK
	F = ai + 1
	goto V
bR:
	cO = 59
	goto bS
W:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(h == 5) != 0 {
		goto bT
	}
	cY = O
bU:
	aL = cY
	goto X
bT:
	bx = 0
	gN = m.G1
	if gN == 2 {
		goto bV
	}
	an = O
	cP = bx
	cQ = bx
bW:
	gV = m.G1
	if gV == 2 {
		goto bX
	}
	cR = bx
bY:
	g2 = m.G1
	if g2 == 0 {
		goto bZ
	}
	aJ = cP
	aK = cQ
b0:
	g4 = m.G1
	cT = 0
	if base.B2i32(g4 == cT)|base.B2i32(cR == cT) != 0 {
		goto b1
	}
	Y = aJ
b2:
	g7 = m.G1
	if g7 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hi = m.G1
	if hi == 1 {
		n = O
		o = Q
		p = d
		q = aI
		r = H
		s = E
		t = F
		A = z
		u = j
		v = k
		w = l
		x = C
		B = G
		y = 5
		goto a
	}
	cY = cX
	goto bU
bV:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 12
	gR = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(by)))
	gT = *(*int32)(unsafe.Add(a, uint32(by)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(by)+8))
	an = gS
	cP = gT
	cQ = gU
	goto bW
b4:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = an
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = aK
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	cX = 0
	goto j
bX:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	cR = g1
	goto bY
bZ:
	cS = an >> 31
	g3 = *(*int32)(unsafe.Add(a, _consts[3]))
	aJ = g3
	aK = cS ^ an - cS
	goto b0
b1:
	bz = 1
	m.StepsLeft = b - 1
	g5 = Fn4236(m, aJ, bz, bz)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == bz {
		goto b4
	}
	Y = g5
	goto b2
b3:
	bA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bA&16384 != 0 {
		goto b5
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = aK
	cV = bA
	cW = 1
b6:
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = cW
	if an < 0 {
		goto b7
	}
b8:
	cX = Y
	goto j
b5:
	cU = bA&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(Y))) = cU
	cV = cU
	cW = aK
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(Y))) = cV & -8193
	goto b8
Y:
	iX = *(*float64)(unsafe.Add(a, _consts[4]))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = hk
	J = iX
	goto Z
aa:
	c0 = 0
	m.StepsLeft = b - 1
	hm = Fn526(m, d, E, c0, c0, aL, H, J, I, F, l, k, j, Q, 12)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		n = aL
		o = Q
		p = d
		q = I
		r = H
		s = E
		t = F
		A = z
		u = j
		v = k
		w = l
		x = C
		B = J
		y = 6
		goto a
	}
	i = hm
	goto ab
ac:
	if i == 0 {
		aq = i
		aQ = Q
		aR = d
		aS = I
		aT = H
		aU = E
		aV = F
		aW = j
		aX = k
		aY = l
		aZ = C
		a0 = J
		goto d
	}
	if i&3 != 0 {
		aq = i
		aQ = Q
		aR = d
		aS = I
		aT = H
		aU = E
		aV = F
		aW = j
		aX = k
		aY = l
		aZ = C
		a0 = J
		goto d
	}
	hp = *(*int32)(unsafe.Add(a, uint32(i)))
	if hp&31 != 12 {
		aq = i
		aQ = Q
		aR = d
		aS = I
		aT = H
		aU = E
		aV = F
		aW = j
		aX = k
		aY = l
		aZ = C
		a0 = J
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c2 = c1 & -2
	bC = c2
	ao = c2
	ap = c1
	goto ad
ae:
	aM = bC
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM == 25603588 {
		c3 = aM
		goto aj
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aM)+52))
	if bD != 0 {
		aM = bD
		goto b9
	}
	bE = bD
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5139(m, ao, 25603588)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		n = i
		o = bE
		p = ao
		q = I
		r = ap
		s = E
		t = F
		A = z
		u = j
		v = k
		w = l
		x = C
		B = J
		y = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	c4 = i + 20
	if ap&1 != 0 {
		goto ca
	}
	hv = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = hv
cb:
	aN = c5
	goto al
ca:
	c5 = c4
	goto cb
am:
	m.StepsLeft = b - 1
	Fn506(m, aN, z)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		n = i
		o = aN
		p = ao
		q = I
		r = ap
		s = E
		t = F
		A = z
		u = j
		v = k
		w = l
		x = C
		B = J
		y = 8
		goto a
	}
	goto an
ao:
	m.G0 = c + 96
	m.StepsLeft = b
	return i
aq:
	hA = m.G1
	if hA == 2 {
		goto cc
	}
	aO = 25267426
cd:
	hH = m.G1
	if hH == 2 {
		goto ce
	}
	bQ = 0
cf:
	hO = m.G1
	c6 = 0
	if base.B2i32(hO == c6)|base.B2i32(bQ == c6) != 0 {
		goto cg
	}
	bR = aO
ch:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(bQ == 1) != 0 {
		goto ci
	}
cj:
	hT = m.G1
	if hT == 0 {
		goto ck
	}
cl:
	h4 = m.G1
	if h4 == 1 {
		n = bF
		o = bG
		p = bH
		q = bI
		r = bJ
		s = bK
		t = bL
		A = z
		u = bM
		v = bN
		w = bO
		x = bP
		B = cd
		y = 9
		goto a
	}
	goto ar
cc:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	aO = hG
	goto cd
k:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = c9
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	da = 4
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + da
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = c8
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + da
	goto cl
ce:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	bQ = hN
	goto cf
cg:
	m.StepsLeft = b - 1
	hP = Fn5231(m, aO)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		c8 = aO
		c9 = 0
		goto k
	}
	bR = hP
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn5273(m, bR)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	hS = m.G1
	if hS == c7 {
		c8 = bR
		c9 = c7
		goto k
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	h7 = m.G1
	if h7 == 2 {
		goto cm
	}
	aP = 25267494
cn:
	ie = m.G1
	if ie == 2 {
		goto co
	}
	b3 = 0
cp:
	im = m.G1
	db = 0
	if base.B2i32(im == db)|base.B2i32(b3 == db) != 0 {
		goto cq
	}
	b4 = aP
cr:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(b3 == 1) != 0 {
		goto cs
	}
ct:
	ir = m.G1
	if ir == 0 {
		goto cu
	}
cv:
	iC = m.G1
	if iC == 1 {
		n = bS
		o = bT
		p = bU
		q = bV
		r = bW
		s = bX
		t = bY
		A = z
		u = bZ
		v = b0
		w = b1
		x = b2
		B = ce
		y = 10
		goto a
	}
	goto av
cm:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	aP = id
	goto cn
l:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = de
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	df = 4
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + df
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = dd
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + df
	goto cv
co:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	b3 = il
	goto cp
cq:
	m.StepsLeft = b - 1
	in = Fn5231(m, aP)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		dd = aP
		de = 0
		goto l
	}
	b4 = in
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn5273(m, b4)
	a = m.M
	b = m.StepsLeft
	dc = 1
	iq = m.G1
	if iq == dc {
		dd = b4
		de = dc
		goto l
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn5140(m, aq, 25261850)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		n = aq
		o = aQ
		p = aR
		q = aS
		r = aT
		s = aU
		t = aV
		A = z
		u = aW
		v = aX
		w = aY
		x = aZ
		B = a0
		y = 11
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, cd, ce, cf, cg, ch, f, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, b, d, u, R, bj, aq, ar, as, bk, at, cs, ct, cu, cv, cw int32
	var cx, cy, i, cz, cA, bl, cB, S, e, cC, bm, au, bn, bo, cD, av int32
	var T, aw, ax, ay, az, aA, cE, bp, cF, bq, br, aB, aC, aD, aE, cG int32
	var aF, cH, bs, j, U, cI, bt, aG, cJ, cK, bu, cL, cM, bv, bw, cN int32
	var bx, aH, aI, aJ, by, V, cO, bz, cP, cQ, bA, bB, aK, v, C, W int32
	var w, cR, aL, cS, cT, cU, cV, cW, aM, cX, cY, cZ, D, bC, bD, c0 int32
	var c1, c2, c3, c4, c5, c6, bE, c7, c8, c9, da, X, aN, aO, db, bF int32
	var dc, dd, bG, de, df, dg, dh, di, dj, dk, aP, dl, dm, dn, bH, bI int32
	var do, E, dp, Y, dq, aQ, dr, aR, ds, dt, du, dv, dw, aS, dx, dy int32
	var dz, x, bJ, bK, dA, dB, dC, dD, dE, dF, dG, bL, dH, dI, bM, F int32
	var aT, dJ, bN, bO, dK, aU, aV, dL, bP, dM, dN, aW, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, aX, dW, dX, dY, bQ, dZ, Z, d0, d1, aa, d2, bR int32
	var d3, d4, aY, d5, aZ, ab, bS, G, ac, H, d6, I, d7, bT, d8, d9 int32
	var g, ea, a0, eb, ec, ad, ed, bU, bV, ee, ef, eg, bW, J, bX, y int32
	var ae, bY, af, eh, ag, bZ, a1, a2, ei, ah, ej, ek, el, em, en, K int32
	var eo, ep, eq, er, es, ai, aj, L, b0, a3, et, eu, ev, ew, ex, ey int32
	var ez, ak, eA, eB, a4, N, eC, b1, eD, eE, al, eF, eG, eH, O, am int32
	var eI, b2, eJ, eK, b3, eL, a5, eM, a6, eN, eO, b4, eP, eQ, eR, a7 int32
	var a8, a9, ba, eS, eT, eU, eV, eW, eX, P, eY, eZ, e0, e1, e2, k int32
	var bb, z, bc, A, bd, e3, e4, b5, Q, an, B, e5, e6, e7, e8, e9 int32
	var fa, be, fb, fc, fd, ao, bf, bg, fe, ff, fg, fh, fi, fj, fk, fl int32
	var b6, b7, fm, fn, b8, fo, fp, fq, fr, fs, ft, fu, bh, fv, fw, fx int32
	var b9, fy, ap, fz, ca, cb, bi, cc, fA, fB, fC, fD, fE, fF, l, n int32
	var o, p, q, r, s, fG, fH, fI, fJ, fK, fL, h, fM, fN, fO int32
	_ = eP
	t = 0
	cd = m.G1
	if cd == 2 {
		goto k
	}
	b = l0
	d = l1
	u = l2
	R = l3
	bj = t
	aq = t
	ar = t
	as = t
	bk = t
	at = t
l:
	cs = m.G1
	if cs == 2 {
		goto m
	}
	i = t
n:
	cz = m.G1
	if cz == 0 {
		goto o
	}
	S = bj
	e = bk
p:
	cC = m.G1
	if cC == 0 {
		goto q
	}
	T = R
	aw = S
	ax = aq
	ay = ar
	az = as
	aA = at
r:
	cE = m.G1
	bp = 0
	if base.B2i32(cE == bp)|base.B2i32(i == bp) != 0 {
		goto s
	}
t:
	bq = T
	br = aw
	aB = ax
	aC = ay
	aD = az
	aE = aA
u:
	cG = m.G1
	if cG != 0 {
		goto v
	}
	aF = base.B2i32(uint32(u) <= uint32(d))
w:
	cH = m.G1
	if cH == 0 {
		goto x
	}
	j = aF
	U = br
y:
	cI = m.G1
	if cI == 0 {
		goto z
	}
	aK = U
	v = aB
	C = aC
	W = aD
	w = aE
A:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
	E = j
C:
	dp = m.G1
	if dp == 0 {
		goto D
	}
	aQ = aK
E:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	Z = aQ
G:
	d0 = m.G1
	if d0 == 0 {
		goto H
	}
	aa = W
I:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	aY = E
K:
	d5 = m.G1
	if d5 == 0 {
		goto L
	}
M:
	aZ = aY
	ab = Z
	bS = v
	G = C
	ac = aa
	H = w
N:
	d6 = m.G1
	if d6 != 0 {
		goto O
	}
	I = 0
P:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(i == 4) != 0 {
		goto Q
	}
	g = aZ
R:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 5) != 0 {
		goto S
	}
	ad = ab
T:
	ed = m.G1
	if ed == 0 {
		goto U
	}
	J = g
	bX = ad
	y = I
	ae = G
	bY = ac
	af = H
V:
	eh = m.G1
	if eh == 0 {
		goto W
	}
	a1 = bX
	a2 = bY
X:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(i == 6) != 0 {
		goto Y
	}
Z:
	e2 = m.G1
	if e2 == 0 {
		goto c
	}
	k = J
	bb = a1
	z = y
	bc = ae
	A = a2
	bd = af
d:
	e3 = m.G1
	if e3 == 0 {
		goto aa
	}
	Q = bb
	an = bc
	B = bd
ab:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(i == 7) != 0 {
		goto ac
	}
	ap = an
ad:
	fz = m.G1
	if fz == 0 {
		goto ae
	}
c:
	fC = m.G1
	if fC == 0 {
		goto af
	}
e:
	fF = m.G1
	if fF == 0 {
		goto ag
	}
ah:
	m.StepsLeft = c
	return
k:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 40
	ch = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	co = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = ci
	d = cr
	u = cj
	R = ck
	bj = cl
	aq = cm
	ar = co
	as = cn
	bk = cp
	at = cq
	goto l
a:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = s
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = r
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 40
	m.StepsLeft = c
	return
m:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	i = cy
	goto n
o:
	cA = m.G0
	bl = cA - 48
	m.G0 = bl
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	S = base.B2i32(cB&1 == 0)
	e = bl
	goto p
q:
	if S != 0 {
		bq = R
		br = S
		aB = aq
		aC = ar
		aD = as
		aE = at
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bo = e + 32
	cD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cD - av
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = av - au
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = au - bm
	T = e + 16
	aw = bm
	ax = au
	ay = av
	az = bn
	aA = bo
	goto r
s:
	m.StepsLeft = c - 1
	Fn7832(m, b, 25402785, T)
	a = m.M
	c = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		l = T
		n = aw
		o = ax
		p = ay
		q = az
		r = aA
		s = 0
		goto a
	}
	goto t
v:
	aF = bq
	goto w
x:
	if aF != 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	j = bs
	U = base.B2i32(bs == 0)
	goto y
z:
	if U != 0 {
		aZ = j
		ab = U
		bS = aB
		G = aC
		ac = aD
		H = aE
		goto N
	}
	bt = 0
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aG <= bt {
		goto ai
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aG+cK-1))))
	cL = base.B2i32(bu == 10)
	cM = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bv = cL + cM
	if bu == 10 {
		bx = bv
		aH = bt
		goto aj
	}
	bw = bv
ak:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	bx = bw
	aH = cN
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	by = base.B2i32(aJ != bx)
	if by == 0 {
		goto al
	}
	bz = by
am:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bB = bA + aI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bB
	aK = bB
	v = cQ
	C = bz
	W = bA
	w = aJ
	goto A
ai:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bw = cJ
	goto ak
al:
	V = d - aI
	cO = base.B2i32(V == aH)
	if V == aH {
		J = j
		bX = aI
		y = aG
		ae = V
		bY = cO
		af = aJ
		goto V
	}
	bz = V
	goto am
B:
	aL = 0
	cS = m.G1
	if cS == 2 {
		goto an
	}
	D = j
	bC = aL
	bD = aL
ao:
	c0 = m.G1
	if c0 == 2 {
		goto ap
	}
	bE = aL
aq:
	c7 = m.G1
	if c7 == 0 {
		goto ar
	}
	X = D
	aN = bC
	aO = bD
as:
	db = m.G1
	bF = 0
	if base.B2i32(db == bF)|base.B2i32(bE == bF) != 0 {
		goto at
	}
	bG = X
au:
	de = m.G1
	if de == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bI = 1
	do = m.G1
	if do == bI {
		l = j
		n = aK
		o = v
		p = C
		q = W
		r = w
		s = bI
		goto a
	}
	E = bH
	goto C
an:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(aM)))
	cY = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	D = cX
	bC = cZ
	bD = cY
	goto ao
aw:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = X
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aN
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 12
	bH = 0
	goto f
ap:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bE = c6
	goto aq
ar:
	c8 = *(*int32)(unsafe.Add(a, uint32(D+12)))
	c9 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	da = *(*int32)(unsafe.Add(a, uint32(D+4)))
	X = da
	aN = c9
	aO = c8
	goto as
at:
	m.StepsLeft = c - 1
	dc = Fn9579(m, aO, aN, X)
	a = m.M
	c = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto aw
	}
	bG = dc
	goto au
av:
	bH = bG
	goto f
D:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if Y != 0 {
		goto ax
	}
ay:
	aQ = Y
	goto E
ax:
	dq = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	m.StepsLeft = c - 1
	Fn5766(m, dq)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn5766(m, Y)
	a = m.M
	c = m.StepsLeft
	goto ay
F:
	aR = 0
	ds = m.G1
	if ds == 2 {
		goto az
	}
	x = 321
	bJ = aR
	bK = aR
aA:
	dA = m.G1
	if dA == 2 {
		goto aB
	}
	bL = aR
aC:
	dH = m.G1
	if dH == 0 {
		goto aD
	}
	F = bJ
	aT = bK
aE:
	dJ = m.G1
	if dJ == 0 {
		goto aF
	}
	aU = x
	aV = aT
aG:
	dL = m.G1
	bP = 0
	if base.B2i32(dL == bP)|base.B2i32(bL == bP) != 0 {
		goto aH
	}
aI:
	dN = m.G1
	if dN == 0 {
		goto aJ
	}
	aW = aV
g:
	dO = m.G1
	if dO == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dZ = m.G1
	if dZ == 1 {
		l = E
		n = aQ
		o = v
		p = C
		q = W
		r = w
		s = 2
		goto a
	}
	Z = bQ
	goto G
az:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 12
	dw = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(aS)))
	dy = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	x = dx
	bJ = dz
	bK = dy
	goto aA
aL:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = F
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	bQ = 0
	goto h
aB:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bL = dG
	goto aC
aD:
	dI = m.G0
	bM = dI - 16
	m.G0 = bM
	F = bM
	aT = base.B2i32(360 < uint32(x))
	goto aE
aF:
	if aT != 0 {
		goto aM
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[5]))))
	if bN != 0 {
		aW = bN + 28491339
		goto g
	}
aM:
	bO = 28491540
	if x < 128 {
		aW = bO
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = x
	dK = *(*int32)(unsafe.Add(a, _consts[6]))
	aU = dK
	aV = bO
	goto aG
aH:
	m.StepsLeft = c - 1
	Fn5099(m, aU, 25296149, F)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto aL
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	dP = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.G0 = F + 16
	bQ = dP
	goto h
H:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	aa = d1
	goto I
J:
	bR = 1
	m.StepsLeft = c - 1
	d3 = Fn10915(m, aa, Z, bR, e)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == bR {
		l = E
		n = Z
		o = v
		p = C
		q = aa
		r = w
		s = 3
		goto a
	}
	aY = d3
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	goto M
O:
	I = bS
	goto P
Q:
	bT = 1
	m.StepsLeft = c - 1
	d8 = Fn5677(m, bT, 16)
	a = m.M
	c = m.StepsLeft
	d9 = m.G1
	if d9 == bT {
		l = aZ
		n = ab
		o = I
		p = G
		q = ac
		r = H
		s = 4
		goto a
	}
	g = d8
	goto R
S:
	a0 = 1
	m.StepsLeft = c - 1
	eb = Fn5677(m, a0, a0)
	a = m.M
	c = m.StepsLeft
	ec = m.G1
	if ec == a0 {
		l = g
		n = ab
		o = I
		p = G
		q = ac
		r = H
		s = 5
		goto a
	}
	ad = eb
	goto T
U:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(bU)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ee = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bV != ee {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bW = d - eg
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bW
	k = g
	bb = bW
	z = I
	bc = G
	A = u - d
	bd = H
	goto d
aN:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bV
	goto aO
W:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	ag = u - d
	bZ = base.B2i32(y <= ag^2147483647)
	if y <= ag^2147483647 {
		k = J
		bb = bZ
		z = y
		bc = ae
		A = ag
		bd = af
		goto d
	}
	a1 = bZ
	a2 = ag
	goto X
Y:
	ah = 0
	ej = m.G1
	if ej == 2 {
		goto aP
	}
	ai = b
	aj = 25252856
	L = ah
	b0 = ah
	a3 = ah
aQ:
	et = m.G1
	if et == 2 {
		goto aR
	}
	ak = ah
aS:
	eA = m.G1
	if eA == 0 {
		goto aT
	}
	N = b0
aU:
	eC = m.G1
	b1 = 0
	if base.B2i32(eC == b1)|base.B2i32(ak == b1) != 0 {
		goto aV
	}
	al = aj
aW:
	eF = m.G1
	if eF == 0 {
		goto aX
	}
	O = L
	am = a3
aY:
	eI = m.G1
	if O != 0 {
		goto aZ
	}
	b2 = 1
a0:
	if b2 != 0 {
		goto a1
	}
	a6 = O
a2:
	eN = m.G1
	if eN == 0 {
		goto a3
	}
a4:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(ak == 2) != 0 {
		goto a5
	}
a6:
	eR = m.G1
	if eR == 0 {
		goto a7
	}
i:
	e1 = m.G1
	if e1 == 1 {
		l = J
		n = a1
		o = y
		p = ae
		q = a2
		r = af
		s = 6
		goto a
	}
	goto Z
aP:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 20
	en = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(K)))
	ep = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(K)+12))
	er = *(*int32)(unsafe.Add(a, uint32(K)+16))
	es = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ai = eo
	aj = es
	L = ep
	b0 = eq
	a3 = er
	goto aQ
b:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = ba
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ai
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = a9
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 20
	goto i
aR:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	ak = ez
	goto aS
aT:
	eB = m.G0
	a4 = eB - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = L
	N = a4
	goto aU
aV:
	m.StepsLeft = c - 1
	eD = Fn9446(m, aj, L)
	a = m.M
	c = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		a7 = aj
		a8 = L
		a9 = a3
		ba = 0
		goto b
	}
	al = eD
	goto aW
aX:
	m.StepsLeft = c - 1
	eG = Fn1378(m, ai)
	a = m.M
	c = m.StepsLeft
	eH = *(*int32)(unsafe.Add(a, _consts[7]))
	O = eH
	am = eG
	goto aY
aZ:
	b2 = eI
	goto a0
a1:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(ak == 1) != 0 {
		goto a8
	}
	a5 = O
a9:
	eM = m.G1
	if eM == 0 {
		goto ba
	}
bb:
	a6 = a5
	goto a2
a8:
	m.StepsLeft = c - 1
	eK = Fn10027(m, 25213448, 13)
	a = m.M
	c = m.StepsLeft
	b3 = 1
	eL = m.G1
	if eL == b3 {
		a7 = al
		a8 = O
		a9 = am
		ba = b3
		goto b
	}
	a5 = eK
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[7])) = a5
	goto bb
a3:
	*(*int32)(unsafe.Add(a, uint32(N))) = al
	goto a4
a5:
	b4 = 1
	m.StepsLeft = c - 1
	eP = Fn10915(m, am, a6, b4, N)
	a = m.M
	c = m.StepsLeft
	eQ = m.G1
	if eQ == b4 {
		a7 = al
		a8 = a6
		a9 = am
		ba = 2
		goto b
	}
	goto a6
a7:
	m.StepsLeft = c - 1
	Fn1329(m, ai)
	a = m.M
	c = m.StepsLeft
	m.G0 = N + 16
	goto i
aa:
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b5 = z + A
	Q = b5
	an = b5 + 1
	B = e4
	goto ab
ac:
	e6 = m.G1
	if e6 == 2 {
		goto bc
	}
	ao = B
	bf = an
	bg = 1
bd:
	fe = m.G1
	ff = m.G1
	if ff == 2 {
		goto be
	}
	b6 = 0
bf:
	if base.B2i32(fe == 0)|base.B2i32(b6 == 0) != 0 {
		goto bg
	}
	b8 = ao
bh:
	fo = m.G1
	if fo == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fy = m.G1
	if fy == 1 {
		l = k
		n = Q
		o = z
		p = an
		q = A
		r = B
		s = 7
		goto a
	}
	ap = b9
	goto ad
bc:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 12
	fa = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(be)))
	fc = *(*int32)(unsafe.Add(a, uint32(be)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ao = fb
	bf = fc
	bg = fd
	goto bd
bj:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = b7
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ao
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bg
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 12
	b9 = 0
	goto j
be:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	b6 = fl
	goto bf
bg:
	b7 = 0
	m.StepsLeft = c - 1
	fm = Fn5861(m, ao, bf, bg, b7)
	a = m.M
	c = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		goto bj
	}
	b8 = fm
	goto bh
bi:
	b9 = b8
	goto j
ae:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ap
	if A != 0 {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Q
	fA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fB = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+fA))) = uint8(fB)
	goto c
bk:
	ca = -1
	if uint32(z+B) < uint32(d) {
		goto bm
	}
	cb = d - B
bn:
	if uint32(d) < uint32(B) {
		goto bo
	}
	bi = cb
bp:
	if bi == -1 {
		goto bq
	}
	cc = ap + bi
br:
	base.MemoryCopy(m, z+ap, cc, A)
	goto bl
bm:
	cb = ca
	goto bn
bo:
	bi = ca
	goto bp
bq:
	cc = d
	goto br
af:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	fD = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = u - fE
	goto e
ag:
	m.G0 = e + 48
	goto ah
}
func Fn1788(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, bC, bD, bE, bF, bG, h, bH, bI, bJ, bK, bL, bM, b, aw, A int32
	var r, V, i, bN, bO, bP, bQ, bR, bS, bT, g, bU, B, bV, ax, C int32
	var j, bW, ay, D, e, bX, W, X, k, az, E, bY, bZ, F, G, b0 int32
	var aA, b1, b2, Y, b3, aB, Z, aC, aD, b4, H, aE, aF, aG, aH, l int32
	var aI, d, I, b5, aJ, aK, b6, J, K, aL, aM, L, s, aN, aO, aP int32
	var aQ, aR, N, aS, O, b7, P, aT, b8, b9, aU, aV, ca, aa, aW, aX int32
	var aY, aZ, ab, a0, a1, cb, a2, a3, a4, Q, ac, ad, cc, a5, cd, ce int32
	var cf, a6, a7, a8, ae, a9, cg, ch, ci, ba, bb, cj, ck, bc, cl, R int32
	var S, T, af, U, cm, cn, bd, co, ag, cp, be, bf, ah, ai, aj, ak int32
	var al, cq, bg, cr, cs, ct, cu, cv, cw, cx, bh, cy, cz, cA, cB, cC int32
	var cD, cE, bi, cF, cG, n, am, cH, bj, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, bk, cQ, cR, cS, cT, cU, cV, cW, an, ao, ap, aq, ar, as, at int32
	var cX, bl, cY, cZ, c0, c1, c2, c3, c4, bm, c5, c6, c7, c8, c9, da int32
	var db, bn, dc, dd, o, au, de, bo, df, dg, dh, di, dj, dk, dl, dm int32
	var bp, dn, do, dp, dq, dr, ds, dt, bq, br, bs, bt, bu, bv, bw, du int32
	var bx, dv, dw, dx, dy, dz, dA, dB, by, dC, dD, dE, dF, dG, dH, dI int32
	var bz, dJ, dK, p, av, dL, bA, dM, dN, dO, dP, dQ, dR, dS, dT, bB int32
	var dU, dV, dW, dX, dY, dZ, d0, t, u, v, w, x, y, z, d1, d2 int32
	var d3, d4, d5, d6, q, d7, d8, d9 int32
	_, _, _, _, _ = b5, b6, cI, df, dM
	f = 0
	bC = m.G1
	if bC == 2 {
		goto d
	}
	b = l0
	aw = f
	A = f
	r = f
	V = f
	i = f
e:
	bN = m.G1
	if bN == 2 {
		goto f
	}
	g = f
g:
	bU = m.G1
	if bU != 0 {
		goto h
	}
	B = base.B2i32(b == 0)
i:
	bV = m.G1
	if bV == 0 {
		goto j
	}
	C = B
	j = V
k:
	bW = m.G1
	if bW == 0 {
		goto l
	}
	D = C
	e = A
m:
	bX = m.G1
	if bX == 0 {
		goto n
	}
	k = D
	az = f
	E = r
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	F = E
	G = i
q:
	b0 = m.G1
	aA = 0
	if base.B2i32(b0 == aA)|base.B2i32(g == aA) != 0 {
		goto r
	}
	Y = k
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	Z = Y
	aC = F
	aD = G
u:
	b4 = m.G1
	if b4 == 0 {
		goto v
	}
	R = Z
	S = e
	T = aC
	af = j
	U = aD
w:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	ag = R
y:
	cp = m.G1
	if cp == 0 {
		goto z
	}
	ah = ag
	ai = S
	aj = T
	ak = af
	al = U
A:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	cW = m.G1
	if cW == 0 {
		goto D
	}
	an = b
	ao = ah
	ap = ai
	aq = aj
	ar = ak
	as = al
	at = g
E:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(at == 3) != 0 {
		goto F
	}
G:
	dt = m.G1
	if dt == 0 {
		goto H
	}
	bq = an
	br = ao
	bs = ap
	bt = aq
	bu = ar
	bv = as
	bw = at
I:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(bw == 4) != 0 {
		goto J
	}
K:
	d0 = m.G1
	if d0 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b = bH
	aw = bL
	A = bM
	r = bI
	V = bJ
	i = bK
	goto e
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = z
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = y
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 24
	m.StepsLeft = c
	return 0
f:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	g = bT
	goto g
h:
	B = aw
	goto i
j:
	if B != 0 {
		bq = b
		br = B
		bs = A
		bt = r
		bu = V
		bv = i
		bw = g
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = base.B2i32(ax == 0)
	j = ax
	goto k
l:
	if C != 0 {
		an = b
		ao = C
		ap = A
		aq = r
		ar = j
		as = i
		at = g
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	D = base.B2i32(ay == 0)
	e = ay
	goto m
n:
	if D != 0 {
		ah = D
		ai = e
		aj = r
		ak = j
		al = i
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	if X != W {
		k = X
		az = W
		E = base.B2i32(e != 1)
		goto o
	}
	m.StepsLeft = c
	return 1
p:
	if E != 0 {
		Z = k
		aC = E
		aD = i
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = bZ
	G = az - k
	goto q
r:
	m.StepsLeft = c - 1
	b1 = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, F, k, G)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		t = b
		u = k
		v = e
		w = F
		x = j
		y = G
		z = 0
		goto a
	}
	Y = b1
	goto s
t:
	if Y == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25213676
		*(*int32)(unsafe.Add(a, uint32(b))) = 6
		m.StepsLeft = c
		return 0
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	m.StepsLeft = c
	return 1
v:
	H = 2
	aE = base.B2i32(e != H)
	if e != H {
		goto M
	}
	aF = H
N:
	if e != H {
		goto O
	}
	aG = 3
P:
	aH = base.B2i32(e == 2)
	l = Z
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	d = aI & 255
	if 0 <= aI {
		aL = d
		aM = 1
		goto b
	}
	if d&224 != 192 {
		goto R
	}
	L = d & 31
	s = 2
c:
	aN = 1
	aO = s - aN
	aP = 3
	aQ = aO & aP
	if uint32(aP) <= uint32(s-2) {
		goto S
	}
	aX = L
	aY = aN
T:
	aZ = aX
	ab = aY + l
	a0 = aQ
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a1 = aZ << 6
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	a2 = a1 | cb&63
	a3 = 1
	a4 = a0 - a3
	if a4 != 0 {
		aZ = a2
		ab = ab + a3
		a0 = a4
		goto U
	}
	Q = a2
	ac = a1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + s
	if 65535 < uint32(ac) {
		goto W
	}
	ad = Q
X:
	a6 = aE
	a7 = ad
	a8 = int32(uint32(ad) >> 8)
	ae = 2
	a9 = aH
Y:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(a9+cg))) = uint8(a8)
	ch = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(ch+a6))) = uint8(a7)
	ci = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ba = ae + ci
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bb != cj {
		l = bb
		goto Q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = cl
	S = bc
	T = ba - bc
	af = ae
	U = ck
	goto w
M:
	aF = 3
	goto N
O:
	aG = 2
	goto P
W:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a5 = Q - 65536
	cd = int32(uint32(a5)>>18) - 40
	*(*uint8)(unsafe.Add(a, uint32(aH+cc))) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cf = int32(uint32(a5) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(aE+ce))) = uint8(cf)
	a6 = aF
	a7 = Q
	a8 = int32(uint32(ac)>>8) - 36
	ae = 4
	a9 = aG
	goto Y
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + aM
	ad = aL
	goto X
R:
	I = d & 248
	b5 = base.B2i32(I == 240)
	if I == 240 {
		goto Z
	}
	aJ = 0
aa:
	if I == 240 {
		goto ab
	}
	aK = 0
ac:
	b6 = base.B2i32(d&240 == 224)
	if d&240 == 224 {
		goto ad
	}
	J = aK
ae:
	if d&240 == 224 {
		goto af
	}
	K = aJ
ag:
	if d&240 == 224 {
		L = J
		s = K
		goto c
	}
	if I != 240 {
		aL = J
		aM = K
		goto b
	}
	L = J
	s = K
	goto c
Z:
	aJ = 4
	goto aa
ab:
	aK = d & 7
	goto ac
ad:
	J = d & 15
	goto ae
af:
	K = 3
	goto ag
S:
	aR = L
	N = 0
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aS = 12
	O = l + N
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	P = 63
	aT = 6
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	aU = (aR<<(uint(aS)%32)|b7&P<<(uint(aT)%32)|b8&P)<<(uint(aS)%32) | b9&P<<(uint(aT)%32)
	aV = 4
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(O+aV))))
	aa = aU | ca&P
	aW = N + aV
	if aO&-4 != aW {
		aR = aa
		N = aW
		goto ah
	}
	if aQ == 0 {
		Q = aa
		ac = aU
		goto V
	}
	aX = aa
	aY = N + 5
	goto T
x:
	m.StepsLeft = c - 1
	cn = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, R, S, T)
	a = m.M
	c = m.StepsLeft
	bd = 1
	co = m.G1
	if co == bd {
		t = b
		u = R
		v = S
		w = T
		x = af
		y = U
		z = bd
		goto a
	}
	ag = cn
	goto y
z:
	if ag == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25213676
		*(*int32)(unsafe.Add(a, uint32(b))) = 6
		m.StepsLeft = c
		return 0
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	m.StepsLeft = c
	return 1
B:
	bg = 0
	cr = m.G1
	if cr == 2 {
		goto ai
	}
	bh = bg
aj:
	cy = m.G1
	if cy == 2 {
		goto ak
	}
	bi = bg
al:
	cF = m.G1
	if cF == 0 {
		goto am
	}
	am = bh
an:
	cH = m.G1
	bj = 0
	if base.B2i32(cH == bj)|base.B2i32(bi == bj) != 0 {
		goto ao
	}
ap:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
ar:
	cV = m.G1
	if cV == 1 {
		t = b
		u = ah
		v = ai
		w = aj
		x = ak
		y = al
		z = 2
		goto a
	}
	goto C
ai:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	bh = cx
	goto aj
as:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	bk = 4
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + bk
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = am
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + bk
	goto ar
ak:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	bi = cE
	goto al
am:
	cG = m.G0
	n = cG - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 38
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25247181
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25299318
	*(*int32)(unsafe.Add(a, uint32(n))) = 25252033
	am = n
	goto an
ao:
	m.StepsLeft = c - 1
	cI = Fn12706(m, 28487104, 25402922, am)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto as
	}
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn12559(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bl = 0
	cY = m.G1
	if cY == 2 {
		goto at
	}
	bm = bl
au:
	c5 = m.G1
	if c5 == 2 {
		goto av
	}
	bn = bl
aw:
	dc = m.G1
	if dc == 0 {
		goto ax
	}
	au = bm
ay:
	de = m.G1
	bo = 0
	if base.B2i32(de == bo)|base.B2i32(bn == bo) != 0 {
		goto az
	}
aA:
	dh = m.G1
	if dh == 0 {
		goto aB
	}
aC:
	ds = m.G1
	if ds == 1 {
		t = an
		u = ao
		v = ap
		w = aq
		x = ar
		y = as
		z = 3
		goto a
	}
	goto G
at:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bm = c4
	goto au
aD:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + bp
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = au
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + bp
	goto aC
av:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bn = db
	goto aw
ax:
	dd = m.G0
	o = dd - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 37
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25247181
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25299318
	*(*int32)(unsafe.Add(a, uint32(o))) = 25218004
	au = o
	goto ay
az:
	m.StepsLeft = c - 1
	df = Fn12706(m, 28487104, 25402922, au)
	a = m.M
	c = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aD
	}
	goto aA
aB:
	m.StepsLeft = c - 1
	Fn12559(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bx = 0
	dv = m.G1
	if dv == 2 {
		goto aE
	}
	by = bx
aF:
	dC = m.G1
	if dC == 2 {
		goto aG
	}
	bz = bx
aH:
	dJ = m.G1
	if dJ == 0 {
		goto aI
	}
	av = by
aJ:
	dL = m.G1
	bA = 0
	if base.B2i32(dL == bA)|base.B2i32(bz == bA) != 0 {
		goto aK
	}
aL:
	dO = m.G1
	if dO == 0 {
		goto aM
	}
aN:
	dZ = m.G1
	if dZ == 1 {
		t = bq
		u = br
		v = bs
		w = bt
		x = bu
		y = bv
		z = 4
		goto a
	}
	goto K
aE:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	by = dB
	goto aF
aO:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bB
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = av
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + bB
	goto aN
aG:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bz = dI
	goto aH
aI:
	dK = m.G0
	p = dK - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 36
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 25247181
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 25299318
	*(*int32)(unsafe.Add(a, uint32(p))) = 25215441
	av = p
	goto aJ
aK:
	m.StepsLeft = c - 1
	dM = Fn12706(m, 28487104, 25402922, av)
	a = m.M
	c = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aO
	}
	goto aL
aM:
	m.StepsLeft = c - 1
	Fn12559(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, eq, er, es, et, eu, n, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, c, R, S, E, cg, ch, ci, cj, ck, cl, eF, eG, eH, eI, eJ int32
	var eK, eL, d, eM, eN, cm, cn, co, cp, T, U, bh, bi, p, eO, cq int32
	var v, w, x, eP, cr, at, au, eQ, cs, bj, eR, eS, eT, eU, eV, V int32
	var eW, eX, eY, eZ, e0, y, av, bk, ct, bl, e1, e2, e3, e4, e5, e6 int32
	var e7, aw, e8, e9, ax, ay, az, fa, cu, fb, fc, aA, fd, cv, fe, ff int32
	var fg, bm, aB, bn, aC, fh, fi, cw, fj, aD, fk, fl, cx, fm, bo, bp int32
	var bq, br, fn, fo, fp, fq, fr, fs, W, ft, fu, fv, cy, fw, bs, fx int32
	var aE, bt, fy, bu, fz, fA, fB, fC, fD, aF, fE, fF, fG, fH, aG, bv int32
	var cz, cA, fI, fJ, fK, fL, fM, fN, fO, cB, fP, fQ, fR, bw, bx, fS int32
	var cC, fT, fU, cD, fV, fW, fX, fY, fZ, f0, f1, aH, f2, f3, f4, cE int32
	var cF, f5, cG, F, cH, f6, aI, f7, cI, f8, f9, by, ga, gb, aJ, bz int32
	var gc, t, cJ, cK, cL, q, bA, gd, cM, cN, ge, cO, bB, aK, bC, gf int32
	var bD, gg, gh, gi, gj, gk, cP, gl, gm, G, cQ, gn, gp, gq, gr, gs int32
	var gt, gu, cR, gv, cS, bE, X, gw, gx, cT, gy, gz, cU, gA, gB, cV int32
	var gC, aL, Y, gD, cW, gE, cX, gF, cY, cZ, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, gP, c0, gQ, gR, gS, gT, gU, aM, aN, gV, bF, c1, z int32
	var aO, r, Z, gW, c2, gX, H, gY, gZ, g0, g1, g2, aa, g3, g4, g5 int32
	var g6, g7, aP, c3, c4, c5, c6, g8, g9, ha, hb, hc, hd, he, aQ, hf int32
	var hg, c7, c8, c9, bG, hh, hi, ab, ac, ad, aR, hj, da, aS, hk, db int32
	var hl, hm, ae, hn, dc, I, dd, ho, de, aT, hp, hq, df, hr, J, hs int32
	var bH, ht, aU, hu, hv, bI, hw, hx, dg, hy, bJ, bK, bL, bM, hz, hA int32
	var hB, hC, hD, hE, af, hF, hG, hH, dh, hI, bN, hJ, bO, hK, di, ag int32
	var K, hL, dj, hM, dk, hN, hO, hP, hQ, hR, dl, hS, hT, ah, dm, hU int32
	var hV, hW, hX, hY, hZ, h0, dn, h1, h2, bP, h3, do, h4, h5, dp, h6 int32
	var h7, h8, h9, ia, ib, ic, dq, id, ie, ig, dr, ih, bQ, ii, bR, ij int32
	var aV, ik, bS, il, im, in, io, ip, aW, iq, ir, is, it, aX, bT, ds int32
	var dt, iu, iv, iw, ix, iy, iz, iA, du, iB, iC, iD, bU, bV, iE, dv int32
	var iF, iG, dw, iH, iI, iJ, iK, iL, iM, iN, aY, iO, iP, iQ, dx, iR int32
	var dy, aZ, A, ai, iS, iT, dz, iU, iV, dA, iW, dB, dC, dD, dE, bW int32
	var dF, dG, iX, bX, bY, iY, dH, B, dI, dJ, bZ, dK, C, dL, a0, iZ int32
	var b0, dM, dN, a1, s, D, aj, i0, dO, i1, L, i2, i3, i4, i5, i6 int32
	var ak, i7, i8, i9, ja, jb, a2, dP, dQ, dR, dS, jc, jd, je, jf, jg int32
	var jh, ji, a3, jj, jk, dT, dU, dV, b1, jl, jm, al, am, an, a4, jn int32
	var dW, a5, jo, dX, jp, jq, ao, jr, dY, N, dZ, js, d0, a6, jt, ju int32
	var d1, jv, O, jw, b2, jx, a7, jy, jz, b3, jA, jB, d2, jC, b4, b5 int32
	var b6, b7, jD, jE, jF, jG, jH, jI, ap, jJ, jK, jL, d3, jM, b8, jN int32
	var a8, jO, d4, P, Q, jP, d5, jQ, d6, jR, jS, jT, jU, jV, d7, jW int32
	var jX, aq, d8, jY, jZ, j0, j1, j2, j3, j4, d9, j5, j6, b9, j7, ea int32
	var j8, j9, eb, ka, kb, kc, kd, ke, kf, kg, ec, kh, ki, kj, ed, kk int32
	var ca, kl, ar, km, a9, kn, cb, ko, kp, kq, kr, ks, ba, kt, ku, kv int32
	var kw, bb, cc, ee, ef, kx, ky, kz, kA, kB, kC, kD, eg, kE, kF, kG int32
	var cd, ce, kH, eh, kI, kJ, ei, kK, kL, kM, kN, kO, kP, kQ, bc, kR int32
	var kS, kT, ej, kU, ek, as, cf, bd, be, kV, bf, kW, el, kX, kY, em int32
	var kZ, k0, en, k1, eo, bg, k2, e, f, g, h, i, j, k, l, k3 int32
	var k4, k5, k6, k7, k8, o, k9, la, lb int32
	var ep int64
	_ = gA
	u = 0
	eq = m.G1
	if eq == 2 {
		goto r
	}
	c = l0
	R = l1
	S = l2
	E = l3
	cg = u
	ch = u
	ci = u
	cj = u
	ck = u
	cl = u
s:
	eF = m.G1
	if eF == 2 {
		goto t
	}
	d = u
u:
	eM = m.G1
	if eM == 0 {
		goto v
	}
	T = cg
	U = ch
	bh = ci
	bi = cj
	p = ck
w:
	eO = m.G1
	if eO == 0 {
		goto x
	}
	v = bh
	w = bi
	x = cl
y:
	eP = m.G1
	if eP == 0 {
		goto z
	}
	at = T
	au = U
A:
	eQ = m.G1
	cs = 0
	if base.B2i32(eQ == cs)|base.B2i32(d == cs) != 0 {
		goto B
	}
	bs = at
C:
	fx = m.G1
	if fx == 0 {
		F = bs
		cH = au
		goto D
	}
	aE = bs
	bt = au
E:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(d == 1) != 0 {
		goto F
	}
	cG = aE
G:
	F = cG
	cH = bt
D:
	f6 = m.G1
	if f6 == 0 {
		goto H
	}
	aI = cH
I:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
	by = aI
K:
	ga = m.G1
	if ga == 0 {
		goto L
	}
	aJ = E
	bz = v
M:
	gc = m.G1
	if gc == 0 {
		goto N
	}
	t = w
O:
	cJ = aJ
	cK = F
	cL = by
	q = bz
	bA = x
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = m.G1
	if gd == 0 {
		goto Q
	}
	bB = cJ
	aK = cK
	bC = cL
R:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(d == 3) != 0 {
		goto S
	}
T:
	gU = m.G1
	if gU == 0 {
		goto U
	}
	z = bB
	aO = aK
	r = bC
	Z = bA
V:
	gW = m.G1
	c2 = 0
	if Z&base.B2i32(gW == c2) == c2 {
		goto W
	}
	bO = aO
X:
	hK = m.G1
	if hK == 0 {
		goto Y
	}
	ag = bO
	K = Z
Z:
	hL = m.G1
	dj = 0
	if K&base.B2i32(hL == dj) == dj {
		goto aa
	}
	bR = ag
ab:
	ij = m.G1
	if ij != 0 {
		goto ac
	}
	aV = z - r
ad:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	dy = bR
af:
	aZ = aV
	A = dy
	ai = K
g:
	iS = m.G1
	if iS == 0 {
		goto ag
	}
ah:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
	dA = aZ
aj:
	iW = m.G1
	if iW == 0 {
		goto ak
	}
	dC = dA
	dD = A
	dE = r
	bW = q
	dF = t
	dG = ai
al:
	iX = m.G1
	if iX == 0 {
		goto am
	}
	dH = c
	B = dC
	dI = dD
an:
	dJ = dH
	bZ = dI
	dK = dE
	C = bW
	dL = dF
	a0 = dG
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = m.G1
	if iZ == 0 {
		goto ap
	}
	a1 = dJ
	s = bZ
	D = dK
	aj = dL
aq:
	i0 = m.G1
	if aj != 0 {
		goto ar
	}
	dO = 1
as:
	if dO != 0 {
		goto at
	}
	a8 = a1
au:
	jO = m.G1
	if jO == 0 {
		goto av
	}
	P = aj
	Q = a0
aw:
	jP = m.G1
	d5 = 0
	if Q&base.B2i32(jP == d5) == d5 {
		goto ax
	}
	ar = a8
ay:
	km = m.G1
	if km != 0 {
		goto az
	}
	a9 = D - ar
aA:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(d == 10) != 0 {
		goto aB
	}
	ek = ar
aC:
	as = ek
	cf = a9
	bd = P
	be = Q
h:
	kV = m.G1
	if kV == 0 {
		goto aD
	}
	bf = cf
aE:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(d == 11) != 0 {
		goto aF
	}
	em = bf
aG:
	kZ = m.G1
	if kZ == 0 {
		goto aH
	}
	eo = C
aI:
	bg = eo
c:
	k2 = m.G1
	if k2 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 40
	eu = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(n)))
	ew = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(n)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(n)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(n)+28))
	eC = *(*int32)(unsafe.Add(a, uint32(n)+32))
	eD = *(*int32)(unsafe.Add(a, uint32(n)+36))
	eE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = ev
	R = eE
	S = ew
	E = ex
	cg = ey
	ch = ez
	ci = eA
	cj = eB
	ck = eC
	cl = eD
	goto s
a:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = l
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 4
	k8 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = k
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 40
	m.StepsLeft = b
	return 0
t:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	d = eL
	goto u
v:
	eN = m.G0
	cm = eN - 48
	m.G0 = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	co = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	T = cn
	U = co
	bh = cp
	bi = base.B2i32(cn != cp)
	p = cm
	goto w
x:
	if bi != 0 {
		cq = *(*int32)(unsafe.Add(a, uint32(U)+16))
		v = bh - T
		w = cq
		x = base.B2i32(cq == 0)
		goto y
	}
	bg = 0
	goto c
z:
	if x != 0 {
		aE = T
		bt = U
		goto E
	}
	cr = *(*int32)(unsafe.Add(a, uint32(U)))
	at = T - cr
	au = cr
	goto A
B:
	bj = 0
	eR = m.G1
	if eR == 2 {
		goto aK
	}
	y = w
	av = at
	bk = v
	ct = bj
	bl = bj
aL:
	e1 = m.G1
	if e1 == 2 {
		goto aM
	}
	aw = bj
aN:
	e8 = m.G1
	if e8 == 0 {
		goto aO
	}
	ay = bk
	az = ct
aP:
	fa = m.G1
	cu = 0
	if base.B2i32(fa == cu)|base.B2i32(aw == cu) != 0 {
		goto aQ
	}
	aA = av
aR:
	fd = m.G1
	if fd == 0 {
		goto aS
	}
	aB = aA
	bn = ay
	aC = bl
aT:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(aw == 1) != 0 {
		goto aU
	}
	aD = bn
aV:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(aw == 2) != 0 {
		goto aW
	}
aX:
	cx = aD
aY:
	fm = m.G1
	if fm == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fw = m.G1
	if fw == 1 {
		e = c
		f = E
		g = at
		h = au
		i = v
		j = w
		k = x
		l = 0
		goto a
	}
	bs = cy
	goto C
aK:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 20
	eV = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(V)))
	eX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(V)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(V)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	y = eW
	av = e0
	bk = eX
	ct = eY
	bl = eZ
	goto aL
d:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = br
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(W))) = y
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bq
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 20
	cy = 0
	goto i
aM:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aw = e7
	goto aN
aO:
	e9 = m.G0
	ax = e9 - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bk
	ay = ax + 12
	az = ax
	goto aP
aQ:
	m.StepsLeft = b - 1
	fb = Fn9673(m, y, av, ay)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		bo = av
		bp = ay
		bq = bl
		br = 0
		goto d
	}
	aA = fb
	goto aR
aS:
	if aA == 0 {
		goto a0
	}
	cv = y + 16
	fe = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if ff&32 != 0 {
		goto a1
	}
	bm = cv
a2:
	aB = aA - bm
	bn = bm
	aC = fe
	goto aT
a0:
	cx = 2
	goto aY
a1:
	fg = *(*int32)(unsafe.Add(a, uint32(cv)))
	bm = fg
	goto a2
aU:
	m.StepsLeft = b - 1
	fi = Fn9672(m, y, aB, aC)
	a = m.M
	b = m.StepsLeft
	cw = 1
	fj = m.G1
	if fj == cw {
		bo = aB
		bp = bn
		bq = aC
		br = cw
		goto d
	}
	aD = fi
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn9652(m, aD, y)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		bo = aB
		bp = aD
		bq = aC
		br = 2
		goto d
	}
	goto aX
aZ:
	m.G0 = az + 16
	cy = cx
	goto i
F:
	bu = 0
	fz = m.G1
	if fz == 2 {
		goto a3
	}
	aG = aE
	bv = v
	cz = bu
	cA = bu
a4:
	fI = m.G1
	if fI == 2 {
		goto a5
	}
	cB = bu
a6:
	fP = m.G1
	if fP == 0 {
		goto a7
	}
	bw = cz
	bx = cA
a8:
	fS = m.G1
	cC = 0
	if base.B2i32(fS == cC)|base.B2i32(cB == cC) != 0 {
		goto a9
	}
	cD = aG
ba:
	fV = m.G1
	if fV == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cF = 1
	f5 = m.G1
	if f5 == cF {
		e = c
		f = E
		g = aE
		h = bt
		i = v
		j = w
		k = x
		l = cF
		goto a
	}
	cG = cE
	goto G
a3:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 16
	fD = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(aF)))
	fF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = fE
	bv = fF
	cz = fH
	cA = fG
	goto a4
bc:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bw
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 16
	cE = 0
	goto j
a5:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cB = fO
	goto a6
a7:
	fQ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	fR = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	bw = fQ
	bx = fR
	goto a8
a9:
	m.StepsLeft = b - 1
	fT = Fn9554(m, bw, aG, bv, bx)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		goto bc
	}
	cD = fT
	goto ba
bb:
	cE = cD
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = F
	aI = p + 32
	goto I
J:
	cI = 1
	m.StepsLeft = b - 1
	f8 = Fn10915(m, R, S, cI, aI)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == cI {
		e = c
		f = E
		g = F
		h = aI
		i = v
		j = w
		k = x
		l = 2
		goto a
	}
	by = f8
	goto K
L:
	gb = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aJ = base.B2i32(E == 0)
	bz = gb
	goto M
N:
	if aJ != 0 {
		dC = aJ
		dD = F
		dE = by
		bW = bz
		dF = w
		dG = x
		goto al
	}
	t = c + 8
	goto O
Q:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cN = cM + 8
	ge = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cO = base.B2i32(cN != ge)
	if cO == 0 {
		goto bd
	}
be:
	bB = cO
	aK = cM
	bC = cN
	goto R
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto be
S:
	bD = 0
	gg = m.G1
	if gg == 2 {
		goto bf
	}
	G = aK
	cQ = bD
bg:
	gn = m.G1
	if gn == 2 {
		goto bh
	}
	cR = bD
bi:
	gv = m.G1
	if gv == 0 {
		goto bj
	}
	bE = bD
	X = cQ
bk:
	gw = m.G1
	if gw == 0 {
		goto bl
	}
	cT = bE
bm:
	gy = m.G1
	if gy == 0 {
		goto bn
	}
bo:
	gF = m.G1
	cY = 0
	if base.B2i32(gF == cY)|base.B2i32(cR == cY) != 0 {
		goto bp
	}
bq:
	gH = m.G1
	if gH == 0 {
		goto br
	}
bs:
	gI = m.G1
	if gI == 0 {
		goto bt
	}
b:
	gJ = m.G1
	if gJ == 0 {
		goto bu
	}
k:
	gT = m.G1
	if gT == 1 {
		e = c
		f = bB
		g = aK
		h = bC
		i = q
		j = t
		k = bA
		l = 3
		goto a
	}
	goto T
bf:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 8
	gk = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(cP)))
	gm = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	G = gl
	cQ = gm
	goto bg
bv:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = cZ
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = G
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = X
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 8
	goto k
bh:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cR = gu
	goto bi
bj:
	cS = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bE = base.B2i32(cS == 0)
	X = cS
	goto bk
bl:
	if bE != 0 {
		goto b
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(G)+20)))
	cT = base.B2i32(gx != 1)
	goto bm
bn:
	if cT != 0 {
		goto bs
	}
	gz = *(*int32)(unsafe.Add(a, _consts[9]))
	cU = X - gz
	if uint32(cU) <= 131071 {
		goto bw
	}
	cV = *(*int32)(unsafe.Add(a, _consts[10]))
	gC = *(*int32)(unsafe.Add(a, _consts[11]))
	aL = gC
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == cV {
		goto bo
	}
	Y = aL - 8
	gD = *(*int32)(unsafe.Add(a, uint32(aL-4)))
	cW = X - gD
	if 131071 < uint32(cW) {
		aL = Y
		goto bx
	}
	gE = *(*int32)(unsafe.Add(a, uint32(Y)))
	cX = int32(int64(gE) | int64(int32(1)<<(uint(int32(uint32(cW)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cX
	if Y == cV {
		goto b
	}
	if cX != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2120(m, 28492160, Y)
	a = m.M
	b = m.StepsLeft
	goto b
bw:
	gA = 28492160
	gB = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = int32(int64(gB) | int64(int32(1)<<(uint(int32(uint32(cU)>>12))%32)))
	goto b
bp:
	cZ = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25330245, cZ)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto bv
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	m.StepsLeft = b - 1
	Fn5766(m, X)
	a = m.M
	b = m.StepsLeft
	goto b
bu:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
	goto k
U:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aM != t {
		aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
		gV = *(*int32)(unsafe.Add(a, uint32(c)+36))
		*(*int32)(unsafe.Add(a, uint32(aM)+12)) = gV
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = aM
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = aN
		bF = *(*int32)(unsafe.Add(a, uint32(aN)))
		*(*int32)(unsafe.Add(a, uint32(c))) = bF
		c1 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
		z = c1
		aO = aN
		r = bF
		Z = base.B2i32(bF != c1)
		goto V
	}
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = ep
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ep
	bg = q
	goto c
W:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 4) != 0 {
		goto by
	}
	bN = aO
bz:
	hJ = m.G1
	if hJ == 0 {
		aZ = z
		A = bN
		ai = Z
		goto g
	}
	bO = bN
	goto X
by:
	H = 0
	gY = m.G1
	if gY == 2 {
		goto bA
	}
	aP = H
	c3 = H
	c4 = H
	c5 = H
	c6 = H
bB:
	g8 = m.G1
	if g8 == 2 {
		goto bC
	}
	aQ = H
bD:
	hf = m.G1
	if hf == 0 {
		goto bE
	}
	ab = c3
	ac = c4
	ad = c5
	aR = c6
bF:
	hj = m.G1
	if hj == 0 {
		goto bG
	}
	aS = aP
bH:
	hk = m.G1
	db = 0
	if base.B2i32(hk == db)|base.B2i32(aQ == db) != 0 {
		goto bI
	}
	ae = ab
bJ:
	hn = m.G1
	if hn == 0 {
		goto bK
	}
	I = aS
	dd = ae
bL:
	ho = m.G1
	if ho == 0 {
		goto bM
	}
	aT = dd
bN:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(aQ == 1) != 0 {
		goto bO
	}
	J = aT
bP:
	hs = m.G1
	if hs == 0 {
		goto bQ
	}
	bH = ac
bR:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(aQ == 2) != 0 {
		goto bS
	}
	bI = I
bT:
	hw = m.G1
	if hw == 0 {
		goto bU
	}
bV:
	dg = J
bW:
	hy = m.G1
	if hy == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hI = m.G1
	if hI == 1 {
		e = c
		f = z
		g = aO
		h = r
		i = q
		j = t
		k = Z
		l = 4
		goto a
	}
	bN = dh
	goto bz
bA:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 20
	g2 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	g4 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	g7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aP = g3
	c3 = g7
	c4 = g4
	c5 = g5
	c6 = g6
	goto bB
e:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = bM
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bJ
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = aR
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 20
	dh = 0
	goto l
bC:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	aQ = he
	goto bD
bE:
	hg = m.G0
	c7 = hg - 16
	m.G0 = c7
	c8 = aP + 17
	c9 = 24
	if uint32(c9) < uint32(c8) {
		goto bY
	}
	bG = c9
bZ:
	m.StepsLeft = b - 1
	hh = Fn5818(m, bG)
	a = m.M
	b = m.StepsLeft
	hi = *(*int32)(unsafe.Add(a, _consts[8]))
	ab = base.B2i32(hh == 0)
	ac = bG
	ad = c7
	aR = hi
	goto bF
bY:
	bG = c8
	goto bZ
bG:
	if ab != 0 {
		I = aP
		dd = ab
		goto bL
	}
	m.StepsLeft = b - 1
	da = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = da
	aS = da
	goto bH
bI:
	m.StepsLeft = b - 1
	hl = Fn5664(m, aS, aR, 5, ac)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		bJ = aS
		bK = ab
		bL = ac
		bM = 0
		goto e
	}
	ae = hl
	goto bJ
bK:
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+16))) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(ae+12))) = dc
	dg = ae
	goto bW
bM:
	m.StepsLeft = b - 1
	de = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = de
	aT = de
	goto bN
bO:
	m.StepsLeft = b - 1
	hq = Fn5664(m, aT, aR, 8197, 24)
	a = m.M
	b = m.StepsLeft
	df = 1
	hr = m.G1
	if hr == df {
		bJ = I
		bK = aT
		bL = ac
		bM = df
		goto e
	}
	J = hq
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(J+20))) = I
	*(*int64)(unsafe.Add(a, uint32(J+12))) = 0
	bH = J + 16
	goto bR
bS:
	aU = 1
	m.StepsLeft = b - 1
	hu = Fn5866(m, aU, I, aU, aU)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == aU {
		bJ = I
		bK = J
		bL = bH
		bM = 2
		goto e
	}
	bI = hu
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	hx = 0
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(hx)
	goto bV
bX:
	m.G0 = ad + 16
	dh = dg
	goto l
Y:
	di = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	ag = di
	K = base.B2i32(di == 0)
	goto Z
aa:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(d == 5) != 0 {
		goto b0
	}
	bQ = ag
b1:
	ii = m.G1
	if ii == 0 {
		aZ = z
		A = bQ
		ai = K
		goto g
	}
	bR = bQ
	goto ab
b0:
	dk = 0
	hN = m.G1
	if hN == 2 {
		goto b2
	}
	ah = ag
	dm = dk
b3:
	hU = m.G1
	if hU == 2 {
		goto b4
	}
	dn = dk
b5:
	h1 = m.G1
	if h1 == 0 {
		goto b6
	}
	bP = dm
b7:
	h3 = m.G1
	do = 0
	if base.B2i32(h3 == do)|base.B2i32(dn == do) != 0 {
		goto b8
	}
	dp = ah
b9:
	h6 = m.G1
	if h6 == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ih = m.G1
	if ih == 1 {
		e = c
		f = z
		g = ag
		h = r
		i = q
		j = t
		k = K
		l = 5
		goto a
	}
	bQ = dr
	goto b1
b2:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 8
	hR = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(dl)))
	hT = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	ah = hS
	dm = hT
	goto b3
cb:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = 0
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ah
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = bP
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 8
	dr = 0
	goto m
b4:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	dn = h0
	goto b5
b6:
	m.StepsLeft = b - 1
	h2 = Fn7656(m, ah)
	a = m.M
	b = m.StepsLeft
	bP = h2
	goto b7
b8:
	m.StepsLeft = b - 1
	h4 = Fn9591(m, bP, ah)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		goto cb
	}
	dp = h4
	goto b9
ca:
	dr = dp
	goto m
ac:
	aV = z
	goto ad
ae:
	bS = 0
	il = m.G1
	if il == 2 {
		goto cc
	}
	aX = r
	bT = aV
	ds = bS
	dt = bS
cd:
	iu = m.G1
	if iu == 2 {
		goto ce
	}
	du = bS
cf:
	iB = m.G1
	if iB == 0 {
		goto cg
	}
	bU = ds
	bV = dt
ch:
	iE = m.G1
	dv = 0
	if base.B2i32(iE == dv)|base.B2i32(du == dv) != 0 {
		goto ci
	}
	dw = aX
cj:
	iH = m.G1
	if iH == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iR = m.G1
	if iR == 1 {
		e = c
		f = aV
		g = bR
		h = r
		i = q
		j = t
		k = K
		l = 6
		goto a
	}
	dy = dx
	goto af
cc:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 16
	ip = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(ip)))
	iq = *(*int32)(unsafe.Add(a, uint32(aW)))
	ir = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	is = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	it = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = iq
	bT = ir
	ds = it
	dt = is
	goto cd
cl:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = 0
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bU
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 16
	dx = 0
	goto n
ce:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	du = iA
	goto cf
cg:
	iC = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	iD = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	bU = iC
	bV = iD
	goto ch
ci:
	m.StepsLeft = b - 1
	iF = Fn9554(m, bU, aX, bT, bV)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		goto cl
	}
	dw = iF
	goto cj
ck:
	dx = dw
	goto n
ag:
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	goto ah
ai:
	dz = 1
	m.StepsLeft = b - 1
	iU = Fn10915(m, R, S, dz, p)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == dz {
		e = c
		f = aZ
		g = A
		h = r
		i = q
		j = t
		k = ai
		l = 7
		goto a
	}
	dA = iU
	goto aj
ak:
	dB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cJ = dB
	cK = A
	cL = r
	q = q + dB
	bA = ai
	goto P
am:
	bX = c + 8
	bY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iY = base.B2i32(bX == bY)
	if bX == bY {
		bg = bW
		goto c
	}
	dH = iY
	B = bX
	dI = bY
	goto an
ap:
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(b0)))
	a1 = dN
	s = b0
	D = dM
	aj = base.B2i32(dM != dN)
	goto aq
ar:
	dO = i0
	goto as
at:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(d == 8) != 0 {
		goto cm
	}
	b8 = a1
cn:
	jN = m.G1
	if jN == 0 {
		as = b8
		cf = D
		bd = aj
		be = a0
		goto h
	}
	a8 = b8
	goto au
cm:
	L = 0
	i2 = m.G1
	if i2 == 2 {
		goto co
	}
	a2 = L
	dP = L
	dQ = L
	dR = L
	dS = L
cp:
	jc = m.G1
	if jc == 2 {
		goto cq
	}
	a3 = L
cr:
	jj = m.G1
	if jj == 0 {
		goto cs
	}
	al = dP
	am = dQ
	an = dR
	a4 = dS
ct:
	jn = m.G1
	if jn == 0 {
		goto cu
	}
	a5 = a2
cv:
	jo = m.G1
	dX = 0
	if base.B2i32(jo == dX)|base.B2i32(a3 == dX) != 0 {
		goto cw
	}
	ao = al
cx:
	jr = m.G1
	if jr == 0 {
		goto cy
	}
	N = a5
	dZ = ao
cz:
	js = m.G1
	if js == 0 {
		goto cA
	}
	a6 = dZ
cB:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(a3 == 1) != 0 {
		goto cC
	}
	O = a6
cD:
	jw = m.G1
	if jw == 0 {
		goto cE
	}
	b2 = am
cF:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(a3 == 2) != 0 {
		goto cG
	}
	b3 = N
cH:
	jA = m.G1
	if jA == 0 {
		goto cI
	}
cJ:
	d2 = O
cK:
	jC = m.G1
	if jC == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jM = m.G1
	if jM == 1 {
		e = a1
		f = B
		g = s
		h = D
		i = C
		j = aj
		k = a0
		l = 8
		goto a
	}
	b8 = d3
	goto cn
co:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 20
	i6 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	i8 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	jb = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	a2 = i7
	dP = jb
	dQ = i8
	dR = i9
	dS = ja
	goto cp
f:
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = b7
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 4
	jI = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = b4
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = a4
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 20
	d3 = 0
	goto o
cq:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	a3 = ji
	goto cr
cs:
	jk = m.G0
	dT = jk - 16
	m.G0 = dT
	dU = a2 + 17
	dV = 24
	if uint32(dV) < uint32(dU) {
		goto cM
	}
	b1 = dV
cN:
	m.StepsLeft = b - 1
	jl = Fn5818(m, b1)
	a = m.M
	b = m.StepsLeft
	jm = *(*int32)(unsafe.Add(a, _consts[8]))
	al = base.B2i32(jl == 0)
	am = b1
	an = dT
	a4 = jm
	goto ct
cM:
	b1 = dU
	goto cN
cu:
	if al != 0 {
		N = a2
		dZ = al
		goto cz
	}
	m.StepsLeft = b - 1
	dW = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = dW
	a5 = dW
	goto cv
cw:
	m.StepsLeft = b - 1
	jp = Fn5664(m, a5, a4, 5, am)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		b4 = a5
		b5 = al
		b6 = am
		b7 = 0
		goto f
	}
	ao = jp
	goto cx
cy:
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+16))) = uint8(dY)
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = dY
	d2 = ao
	goto cK
cA:
	m.StepsLeft = b - 1
	d0 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = d0
	a6 = d0
	goto cB
cC:
	m.StepsLeft = b - 1
	ju = Fn5664(m, a6, a4, 8197, 24)
	a = m.M
	b = m.StepsLeft
	d1 = 1
	jv = m.G1
	if jv == d1 {
		b4 = N
		b5 = a6
		b6 = am
		b7 = d1
		goto f
	}
	O = ju
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(O+20))) = N
	*(*int64)(unsafe.Add(a, uint32(O+12))) = 0
	b2 = O + 16
	goto cF
cG:
	a7 = 1
	m.StepsLeft = b - 1
	jy = Fn5866(m, a7, N, a7, a7)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == a7 {
		b4 = N
		b5 = O
		b6 = b2
		b7 = 2
		goto f
	}
	b3 = jy
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	jB = 0
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(jB)
	goto cJ
cL:
	m.G0 = an + 16
	d3 = d2
	goto o
av:
	d4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	P = d4
	Q = base.B2i32(d4 == 0)
	goto aw
ax:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(d == 9) != 0 {
		goto cO
	}
	ca = a8
cP:
	kl = m.G1
	if kl == 0 {
		as = ca
		cf = D
		bd = P
		be = Q
		goto h
	}
	ar = ca
	goto ay
cO:
	d6 = 0
	jR = m.G1
	if jR == 2 {
		goto cQ
	}
	aq = P
	d8 = d6
cR:
	jY = m.G1
	if jY == 2 {
		goto cS
	}
	d9 = d6
cT:
	j5 = m.G1
	if j5 == 0 {
		goto cU
	}
	b9 = d8
cV:
	j7 = m.G1
	ea = 0
	if base.B2i32(j7 == ea)|base.B2i32(d9 == ea) != 0 {
		goto cW
	}
	eb = aq
cX:
	ka = m.G1
	if ka == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kk = m.G1
	if kk == 1 {
		e = a8
		f = B
		g = s
		h = D
		i = C
		j = P
		k = Q
		l = 9
		goto a
	}
	ca = ed
	goto cP
cQ:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 8
	jV = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(d7)))
	jX = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	aq = jW
	d8 = jX
	goto cR
cZ:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = 0
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = aq
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = b9
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 8
	ed = 0
	goto p
cS:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	d9 = j4
	goto cT
cU:
	m.StepsLeft = b - 1
	j6 = Fn7656(m, aq)
	a = m.M
	b = m.StepsLeft
	b9 = j6
	goto cV
cW:
	m.StepsLeft = b - 1
	j8 = Fn9591(m, b9, aq)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		goto cZ
	}
	eb = j8
	goto cX
cY:
	ed = eb
	goto p
az:
	a9 = D
	goto aA
aB:
	cb = 0
	ko = m.G1
	if ko == 2 {
		goto c0
	}
	bb = ar
	cc = a9
	ee = cb
	ef = cb
c1:
	kx = m.G1
	if kx == 2 {
		goto c2
	}
	eg = cb
c3:
	kE = m.G1
	if kE == 0 {
		goto c4
	}
	cd = ee
	ce = ef
c5:
	kH = m.G1
	eh = 0
	if base.B2i32(kH == eh)|base.B2i32(eg == eh) != 0 {
		goto c6
	}
	ei = bb
c7:
	kK = m.G1
	if kK == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kU = m.G1
	if kU == 1 {
		e = ar
		f = B
		g = s
		h = a9
		i = C
		j = P
		k = Q
		l = 10
		goto a
	}
	ek = ej
	goto aC
c0:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 16
	ks = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(ba)))
	ku = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = kt
	cc = ku
	ee = kw
	ef = kv
	goto c1
c9:
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = 0
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 4
	kQ = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cd
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 16
	ej = 0
	goto q
c2:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 4
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	eg = kD
	goto c3
c4:
	kF = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	kG = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	cd = kF
	ce = kG
	goto c5
c6:
	m.StepsLeft = b - 1
	kI = Fn9554(m, cd, bb, cc, ce)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		goto c9
	}
	ei = kI
	goto c7
c8:
	ej = ei
	goto q
aD:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = as
	bf = p + 16
	goto aE
aF:
	el = 1
	m.StepsLeft = b - 1
	kX = Fn10915(m, R, S, el, bf)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == el {
		e = as
		f = B
		g = s
		h = bf
		i = C
		j = bd
		k = be
		l = 11
		goto a
	}
	em = kX
	goto aG
aH:
	k0 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	en = C + k0
	k1 = base.B2i32(B != s)
	if B != s {
		dJ = k1
		bZ = s
		dK = em
		C = en
		dL = bd
		a0 = be
		goto ao
	}
	eo = en
	goto aI
aJ:
	m.G0 = p + 48
	m.StepsLeft = b
	return bg
}
func Fn2228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, cO, cP, cQ, cR, cS, u, cT, cU, cV, cW, cX, cY, cZ, c, q int32
	var v, K, bs, bt, L, c0, c1, c2, c3, c4, c5, c6, e, c7, c8, bu int32
	var Z, o, c9, bv, bw, da, bx, by, aQ, aa, p, db, ab, aR, aS, dc int32
	var bz, dd, de, bA, df, bB, dg, A, bC, dh, di, dj, dk, aT, bD, ac int32
	var x, H, aU, dl, aV, dm, dn, do, dp, dq, bE, dr, ds, ad, bF, dt int32
	var du, dv, dw, dx, dy, dz, bG, dA, bH, B, bI, dB, dC, dD, bJ, dE int32
	var dF, aW, dG, bK, dH, dI, dJ, dK, dL, dM, dN, bL, dO, dP, dQ, bM int32
	var bN, dR, bO, dS, bP, dT, N, aX, dU, ae, dV, dW, dX, dY, dZ, aY int32
	var d0, d1, d2, O, bQ, bR, d3, d4, d5, d6, d7, d8, d9, P, ea, eb int32
	var bS, bT, C, bU, Q, ec, ed, ee, bV, ef, eg, aZ, eh, af, ei, R int32
	var ej, ek, bW, el, ag, em, bX, en, ah, eo, ep, eq, a0, er, a1, es int32
	var et, eu, ai, aj, ak, ev, ew, ex, ey, ez, eA, a2, eB, eC, eD, bY int32
	var eE, a3, eF, S, T, U, V, W, eG, eH, eI, a4, al, am, an, ao int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, ap, eR, eS, eT, eU, eV, eW, eX int32
	var a5, eY, bZ, eZ, e0, aq, e1, e2, b0, e3, b1, e4, b2, b3, e5, e6 int32
	var e7, e8, e9, b4, fa, fb, fc, fd, fe, b5, ff, ar, fg, fh, fi, b6 int32
	var as, at, a6, au, fj, av, fk, a7, fl, fm, fn, fo, fp, b7, fq, fr int32
	var aw, b8, fs, ft, fu, fv, fw, fx, fy, b9, fz, ca, D, cb, fA, fB int32
	var fC, cc, fD, fE, a8, fF, cd, fG, fH, fI, fJ, fK, fL, fM, ce, fN int32
	var fO, fP, cf, fQ, a9, fR, X, ax, ay, az, aA, fS, cg, fT, fU, fV int32
	var fW, fX, ba, fY, fZ, f0, aB, bb, bc, f1, f2, f3, f4, f5, f6, f7 int32
	var bd, f8, ch, f9, ga, be, gb, ci, gc, gd, cj, ck, ge, gf, gg, gh int32
	var gi, gj, bf, gk, gl, gm, gn, gp, aC, I, d, t, E, gq, gr, aD int32
	var gs, gt, cl, F, gu, bg, gv, gw, gx, gy, gz, bh, gA, gB, cm, cn int32
	var gC, gD, gE, gF, gG, gH, gI, bi, gJ, gK, Y, aE, gL, co, gM, cp int32
	var gN, gO, bj, gP, cq, cr, gQ, gR, cs, gS, ct, cu, gT, cv, cw, gU int32
	var gV, gW, gX, gY, gZ, bk, g0, g1, g2, cx, g3, y, g4, cy, cz, g5 int32
	var g6, bl, bm, g7, g8, aF, aG, g9, ha, hb, aH, hc, hd, he, aI, hf int32
	var hg, hh, bn, aJ, aK, hi, hj, hk, hl, hm, hn, ho, hp, aL, hq, hr int32
	var hs, ht, hu, hv, hw, bo, hx, cA, hy, hz, aM, hA, hB, cB, hC, cC int32
	var hD, cD, cE, hE, hF, hG, hH, hI, cF, hJ, hK, hL, hM, hN, cG, hO int32
	var aN, hP, hQ, hR, cH, cI, cJ, hS, hT, bp, hU, hV, hW, f, g, h int32
	var i, j, k, hX, hY, hZ, h0, h1, h2, w, h3, h4, h5 int32
	var cK, h6, h7, r, s, cL, G, z, h8, bq, cM, aO, aP, br, cN, l int64
	var n int64
	J = 0
	cK = 0
	cO = m.G1
	if cO == 2 {
		goto s
	}
	c = l0
	q = l1
	v = l2
	K = J
	bs = J
	bt = J
	L = J
	r = cK
	s = cK
t:
	c0 = m.G1
	if c0 == 2 {
		goto u
	}
	e = J
v:
	c7 = m.G1
	if c7 == 0 {
		goto w
	}
	Z = bs
	o = bt
x:
	c9 = m.G1
	if c9 == 0 {
		goto y
	}
	aQ = K
	aa = Z
	p = L
z:
	db = m.G1
	if db == 0 {
		goto A
	}
	aS = aQ
B:
	dc = m.G1
	bz = 0
	if base.B2i32(dc == bz)|base.B2i32(e == bz) != 0 {
		goto C
	}
D:
	de = m.G1
	if de == 0 {
		goto E
	}
	bA = aS
F:
	df = m.G1
	if df == 0 {
		goto G
	}
	ac = c
	x = q
	H = bA
	aU = aa
H:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 1) != 0 {
		goto I
	}
	bO = ac
J:
	dS = m.G1
	if dS == 0 {
		goto K
	}
	N = bO
	aX = aU
L:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 2) != 0 {
		goto M
	}
	a3 = aX
N:
	eF = m.G1
	if eF == 0 {
		aC = N
		I = x
		d = H
		t = a3
		E = p
		goto c
	}
	S = N
	T = x
	U = H
	V = a3
	W = p
d:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
P:
	eI = m.G1
	if eI == 0 {
		goto Q
	}
	a4 = S
	al = T
	am = U
	an = V
	ao = W
R:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	ar = a4
T:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
V:
	fi = m.G1
	if fi == 0 {
		goto W
	}
	b6 = ar
	as = al
	at = am
	a6 = an
	au = ao
X:
	fj = m.G1
	if fj == 0 {
		goto Y
	}
	av = b6
Z:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
	a9 = av
ab:
	fR = m.G1
	if fR == 0 {
		goto ac
	}
	X = a9
	ax = as
	ay = at
	az = a6
	aA = au
e:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
ae:
	gp = m.G1
	if gp == 0 {
		goto af
	}
	aC = X
	I = ax
	d = ay
	t = az
	E = aA
c:
	gq = m.G1
	if gq == 0 {
		goto ag
	}
	aD = aC
ah:
	gs = m.G1
	if gs == 0 {
		goto ai
	}
	F = aD
	G = r
	z = s
aj:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(e == 8) != 0 {
		goto ak
	}
	y = I
al:
	g4 = m.G1
	if g4 == 0 {
		goto am
	}
	aF = F
	aG = E
an:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(e == 9) != 0 {
		goto ao
	}
	aH = aF
ap:
	hc = m.G1
	if hc == 0 {
		goto aq
	}
	aI = y
ar:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(e == 10) != 0 {
		goto as
	}
at:
	hh = m.G1
	if hh == 0 {
		goto au
	}
	bn = aH
	aJ = aI
	aK = aG
	aO = G
	aP = z
av:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(e == 11) != 0 {
		goto aw
	}
	aN = bn
ax:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(e == 12) != 0 {
		goto ay
	}
az:
	hR = m.G1
	if hR == 0 {
		goto aA
	}
	cH = aN
	cI = aJ
	cJ = aK
	br = aO
	cN = aP
aB:
	hS = m.G1
	if hS == 0 {
		goto aC
	}
	bp = cH
aD:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(e == 13) != 0 {
		goto aE
	}
aF:
	hW = m.G1
	if hW == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 44
	cS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(u)))
	cU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(u)+24))
	h6 = *(*int64)(unsafe.Add(a, uint32(u)+28))
	h7 = *(*int64)(unsafe.Add(a, uint32(u)+36))
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = cT
	q = cZ
	v = cU
	K = cV
	bs = cW
	bt = cX
	L = cY
	r = h6
	s = h7
	goto t
a:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = k
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(w)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(w)+36)) = n
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 44
	m.StepsLeft = b
	return 0
u:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	e = c6
	goto v
w:
	c8 = m.G0
	bu = c8 - 16
	m.G0 = bu
	Z = base.B2i32(v == 0)
	o = bu
	goto x
y:
	if Z != 0 {
		S = c
		T = q
		U = K
		V = Z
		W = L
		goto d
	}
	bv = v & 3
	if bv != 0 {
		S = c
		T = q
		U = K
		V = bv
		W = L
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	da = base.B2i32(bw&31 != 12)
	if bw&31 != 12 {
		S = c
		T = q
		U = K
		V = da
		W = L
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v)+16))
	by = bx & -2
	aQ = by
	aa = by
	p = bx
	goto z
A:
	ab = aQ
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 27718212 {
		bA = ab
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	if aR != 0 {
		ab = aR
		goto aH
	}
	aS = aR
	goto B
C:
	m.StepsLeft = b - 1
	Fn5139(m, aa, 27718212)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		f = c
		g = q
		h = aS
		i = aa
		j = p
		l = r
		n = s
		k = 0
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bB = v + 20
	if p&1 == 0 {
		goto aI
	}
	A = bB
aJ:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	dh = base.B2i32(bC == 0)
	if bC == 0 {
		a4 = c
		al = q
		am = A
		an = dh
		ao = p
		goto R
	}
	di = base.B2i32(c <= 0)
	if c <= 0 {
		X = c
		ax = q
		ay = A
		az = di
		aA = p
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = dj
	dk = base.B2i32(c == 1)
	if c == 1 {
		b6 = c
		as = q
		at = A
		a6 = dk
		au = p
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aT
	bD = base.B2i32(c != 2)
	if c != 2 {
		X = c
		ax = aT
		ay = A
		az = bD
		aA = p
		goto e
	}
	ac = o + 12
	x = aT
	H = A
	aU = bD
	goto H
aI:
	dg = *(*int32)(unsafe.Add(a, uint32(bB)))
	A = dg
	goto aJ
I:
	aV = 0
	dm = m.G1
	if dm == 2 {
		goto aK
	}
	ad = ac
	bF = aV
aL:
	dt = m.G1
	if dt == 2 {
		goto aM
	}
	bG = aV
aN:
	dA = m.G1
	if dA == 0 {
		goto aO
	}
	B = bF
	bI = aV
aP:
	dB = m.G1
	if dB == 0 {
		goto aQ
	}
aR:
	dD = m.G1
	bJ = 0
	if base.B2i32(dD == bJ)|base.B2i32(bG == bJ) != 0 {
		goto aS
	}
	aW = B
aT:
	dG = m.G1
	if dG == 0 {
		goto aU
	}
aV:
	bK = aW
aW:
	dH = m.G1
	if dH == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bN = 1
	dR = m.G1
	if dR == bN {
		f = ac
		g = x
		h = H
		i = aU
		j = p
		l = r
		n = s
		k = bN
		goto a
	}
	bO = bM
	goto J
aK:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 8
	dq = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(bE)))
	ds = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ad = dr
	bF = ds
	goto aL
aY:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ad
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = B
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	bM = 0
	goto f
aM:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bG = dz
	goto aN
aO:
	bH = *(*int32)(unsafe.Add(a, uint32(ad)))
	B = bH
	bI = base.B2i32(bH == 0)
	goto aP
aQ:
	if bI != 0 {
		goto g
	}
	if B&3 != 0 {
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(B)))
	if dC&31 == 5 {
		bK = B
		goto aW
	}
g:
	goto aR
aS:
	m.StepsLeft = b - 1
	dE = Fn7699(m, B, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aY
	}
	aW = dE
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aW
	goto aV
aX:
	bM = bK
	goto f
K:
	bP = 0
	dT = base.B2i32(x == 2)
	if x == 2 {
		aC = dT
		I = x
		d = H
		t = bP
		E = p
		goto c
	}
	N = o + 8
	aX = bP
	goto L
M:
	ae = 0
	dV = m.G1
	if dV == 2 {
		goto aZ
	}
	O = N
	bQ = ae
	bR = ae
a0:
	d3 = m.G1
	if d3 == 2 {
		goto a1
	}
	P = ae
a2:
	ea = m.G1
	if ea == 0 {
		goto a3
	}
	C = bQ
	bU = ae
	Q = bR
a4:
	ec = m.G1
	if ec == 0 {
		goto a5
	}
a6:
	ee = m.G1
	bV = 0
	if base.B2i32(ee == bV)|base.B2i32(P == bV) != 0 {
		goto a7
	}
	aZ = C
a8:
	eh = m.G1
	if eh == 0 {
		goto a9
	}
ba:
	af = aZ
bb:
	ei = m.G1
	if ei != 0 {
		goto bc
	}
	R = Q + 12
bd:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(P == 1) != 0 {
		goto be
	}
	ag = af
bf:
	em = m.G1
	if em == 0 {
		goto bg
	}
	ah = ag
bh:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(P == 2) != 0 {
		goto bi
	}
bj:
	eq = m.G1
	if eq == 0 {
		goto bk
	}
	a0 = ah
bl:
	er = m.G1
	if er == 0 {
		goto bm
	}
	a1 = a0
bn:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(P == 3) != 0 {
		goto bo
	}
bp:
	eu = m.G1
	if eu == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eE = m.G1
	if eE == 1 {
		f = N
		g = x
		h = H
		i = aX
		j = p
		l = r
		n = s
		k = 2
		goto a
	}
	a3 = bY
	goto N
aZ:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 12
	dZ = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	O = d0
	bQ = d1
	bR = d2
	goto a0
b:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ak
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ai
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = Q
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 12
	bY = 0
	goto h
a1:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	P = d9
	goto a2
a3:
	eb = m.G0
	bS = eb - 16
	m.G0 = bS
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	C = bT
	bU = base.B2i32(bT == 0)
	Q = bS
	goto a4
a5:
	if bU != 0 {
		goto i
	}
	if C&3 != 0 {
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	if ed&31 == 5 {
		af = C
		goto bb
	}
i:
	goto a6
a7:
	m.StepsLeft = b - 1
	ef = Fn7699(m, C, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		ai = O
		aj = C
		ak = 0
		goto b
	}
	aZ = ef
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ
	goto ba
bc:
	R = O
	goto bd
be:
	m.StepsLeft = b - 1
	ek = Fn9659(m, af, R)
	a = m.M
	b = m.StepsLeft
	bW = 1
	el = m.G1
	if el == bW {
		ai = R
		aj = af
		ak = bW
		goto b
	}
	ag = ek
	goto bf
bg:
	if ag != 0 {
		a0 = ag
		goto bl
	}
	bX = *(*int32)(unsafe.Add(a, _consts[13]))
	en = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if en != 0 {
		a1 = bX
		goto bn
	}
	ah = bX
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5099(m, ah, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		ai = R
		aj = ah
		ak = 2
		goto b
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	m.G0 = Q + 16
	bY = a0
	goto h
bo:
	m.StepsLeft = b - 1
	Fn5099(m, a1, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		ai = R
		aj = a1
		ak = 3
		goto b
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn5140(m, v, 25264167)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = S
		g = T
		h = U
		i = V
		j = W
		l = r
		n = s
		k = 3
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	eK = m.G1
	if eK == 2 {
		goto br
	}
	ap = 25229473
bs:
	eR = m.G1
	if eR == 2 {
		goto bt
	}
	a5 = 0
bu:
	eY = m.G1
	bZ = 0
	if base.B2i32(eY == bZ)|base.B2i32(a5 == bZ) != 0 {
		goto bv
	}
	aq = ap
bw:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(a5 == 1) != 0 {
		goto bx
	}
	b1 = aq
by:
	e4 = m.G1
	if e4 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ff = m.G1
	if ff == 1 {
		f = a4
		g = al
		h = am
		i = an
		j = ao
		l = r
		n = s
		k = 4
		goto a
	}
	ar = b5
	goto T
br:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	ap = eQ
	goto bs
k:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = b3
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + b4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = b2
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + b4
	b5 = 0
	goto j
bt:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	a5 = eX
	goto bu
bv:
	m.StepsLeft = b - 1
	eZ = Fn9580(m, ap)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		b2 = ap
		b3 = 0
		goto k
	}
	aq = eZ
	goto bw
bx:
	m.StepsLeft = b - 1
	e2 = Fn10647(m, aq)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	e3 = m.G1
	if e3 == b0 {
		b2 = aq
		b3 = b0
		goto k
	}
	b1 = e2
	goto by
bz:
	b5 = b1
	goto j
U:
	m.StepsLeft = b - 1
	Fn5099(m, ar, 25264055, 0)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		f = ar
		g = al
		h = am
		i = an
		j = ao
		l = r
		n = s
		k = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 2
	av = o + 12
	goto Z
aa:
	a7 = 0
	fl = m.G1
	if fl == 2 {
		goto bA
	}
	aw = av
	b8 = a7
bB:
	fs = m.G1
	if fs == 2 {
		goto bC
	}
	b9 = a7
bD:
	fz = m.G1
	if fz == 0 {
		goto bE
	}
	D = b8
	cb = a7
bF:
	fA = m.G1
	if fA == 0 {
		goto bG
	}
bH:
	fC = m.G1
	cc = 0
	if base.B2i32(fC == cc)|base.B2i32(b9 == cc) != 0 {
		goto bI
	}
	a8 = D
bJ:
	fF = m.G1
	if fF == 0 {
		goto bK
	}
bL:
	cd = a8
bM:
	fG = m.G1
	if fG == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fQ = m.G1
	if fQ == 1 {
		f = av
		g = as
		h = at
		i = a6
		j = au
		l = r
		n = s
		k = 6
		goto a
	}
	a9 = cf
	goto ab
bA:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 8
	fp = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(b7)))
	fr = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	aw = fq
	b8 = fr
	goto bB
bO:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aw
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = D
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 8
	cf = 0
	goto l
bC:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	b9 = fy
	goto bD
bE:
	ca = *(*int32)(unsafe.Add(a, uint32(aw)))
	D = ca
	cb = base.B2i32(ca == 0)
	goto bF
bG:
	if cb != 0 {
		goto m
	}
	if D&3 != 0 {
		goto m
	}
	fB = *(*int32)(unsafe.Add(a, uint32(D)))
	if fB&31 == 5 {
		cd = D
		goto bM
	}
m:
	goto bH
bI:
	m.StepsLeft = b - 1
	fD = Fn7699(m, D, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto bO
	}
	a8 = fD
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(aw))) = a8
	goto bL
bN:
	cf = cd
	goto l
ac:
	aC = a9
	I = as
	d = at
	t = 0
	E = au
	goto c
ad:
	cg = 2
	fT = m.G1
	if fT == cg {
		goto bP
	}
	aB = X
	bb = 1
	bc = cg
bQ:
	f1 = m.G1
	if f1 == 2 {
		goto bR
	}
	bd = 0
bS:
	f8 = m.G1
	ch = 0
	if base.B2i32(f8 == ch)|base.B2i32(bd == ch) != 0 {
		goto bT
	}
	be = aB
bU:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(bd == 1) != 0 {
		goto bV
	}
bW:
	gd = m.G1
	if gd == 0 {
		goto bX
	}
bY:
	gn = m.G1
	if gn == 1 {
		f = X
		g = ax
		h = ay
		i = az
		j = aA
		l = r
		n = s
		k = 7
		goto a
	}
	goto ae
bP:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 12
	fX = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(ba)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	aB = fY
	bb = fZ
	bc = f0
	goto bQ
n:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = ck
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cj
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bc
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 12
	goto bY
bR:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	bd = f7
	goto bS
bT:
	m.StepsLeft = b - 1
	f9 = Fn10881(m, aB, bb, bc)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		cj = aB
		ck = 0
		goto n
	}
	be = f9
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn5273(m, be)
	a = m.M
	b = m.StepsLeft
	ci = 1
	gc = m.G1
	if gc == ci {
		cj = be
		ck = ci
		goto n
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	gr = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aD = gr
	goto ah
ai:
	if aD != 0 {
		bn = aD
		aJ = I
		aK = E
		aO = r
		aP = s
		goto av
	}
	gt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	cL = base.I64_extend_i32_s(cl)
	F = cl
	G = cL + 20
	z = cL
	goto aj
ak:
	bg = 0
	gv = m.G1
	if gv == 2 {
		goto bZ
	}
	bq = G
	cm = bg
	cn = bg
b0:
	gC = m.G1
	if gC == 2 {
		goto b1
	}
	bi = bg
b2:
	gJ = m.G1
	if gJ == 0 {
		goto b3
	}
	Y = cm
	aE = cn
b4:
	gL = m.G1
	if Y != 0 {
		goto b5
	}
	co = 1
b6:
	if co != 0 {
		goto b7
	}
	cr = Y
b8:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(bi == 1) != 0 {
		goto b9
	}
	ct = aE
ca:
	cu = ct
cb:
	gT = m.G1
	if gT == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g3 = m.G1
	if g3 == 1 {
		f = F
		g = I
		h = d
		i = t
		j = E
		l = G
		n = z
		k = 8
		goto a
	}
	y = cx
	goto al
bZ:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 16
	gz = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(gz)))
	h8 = *(*int64)(unsafe.Add(a, uint32(bh)))
	gA = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bq = h8
	cm = gB
	cn = gA
	goto b0
p:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = cw
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int64)(unsafe.Add(a, uint32(bk))) = bq
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = aE
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 16
	cx = 0
	goto o
b1:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	bi = gI
	goto b2
b3:
	gK = *(*int32)(unsafe.Add(a, _consts[14]))
	Y = gK
	aE = 0
	goto b4
b5:
	co = gL
	goto b6
b7:
	gM = m.G1
	cp = 0
	if base.B2i32(gM == cp)|base.B2i32(bi == cp) != 0 {
		goto cd
	}
	bj = Y
ce:
	gP = m.G1
	if bj != 0 {
		goto cf
	}
	cq = 1
cg:
	if cq == 0 {
		cu = aE
		goto cb
	}
	cr = bj
	goto b8
cd:
	m.StepsLeft = b - 1
	gN = Fn2296(m)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		cv = Y
		cw = 0
		goto p
	}
	bj = gN
	goto ce
cf:
	cq = gP
	goto cg
b9:
	m.StepsLeft = b - 1
	gR = Fn2302(m, bq)
	a = m.M
	b = m.StepsLeft
	cs = 1
	gS = m.G1
	if gS == cs {
		cv = cr
		cw = cs
		goto p
	}
	ct = gR
	goto ca
cc:
	cx = cu
	goto o
am:
	if y == 0 {
		cH = F
		cI = y
		cJ = E
		br = G
		cN = z
		goto aB
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cz = cy + 16
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+1)))
	if g5&32 != 0 {
		goto ch
	}
	bl = cz
ci:
	if F != 0 {
		goto cj
	}
ck:
	bm = F + y
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = 0
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = cM
	*(*int64)(unsafe.Add(a, uint32(bm))) = cM
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = g7 + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = g8
	aG = bl
	goto an
ch:
	g6 = *(*int32)(unsafe.Add(a, uint32(cz)))
	bl = g6
	goto ci
cj:
	base.MemoryCopy(m, y, bl, F)
	goto ck
ao:
	m.StepsLeft = b - 1
	ha = Fn2375(m, aF, t, y, z, z, 3)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		f = aF
		g = y
		h = d
		i = t
		j = aG
		l = G
		n = z
		k = 9
		goto a
	}
	aH = ha
	goto ap
aq:
	hd = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = hd - 1
	he = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = he
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2166(m, aI, aH)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		f = aH
		g = aI
		h = d
		i = t
		j = aG
		l = G
		n = z
		k = 10
		goto a
	}
	goto at
au:
	m.G0 = o + 16
	m.StepsLeft = b
	return v
aw:
	hj = m.G1
	if hj == 2 {
		goto cl
	}
	aL = 25228796
cm:
	hq = m.G1
	if hq == 2 {
		goto cn
	}
	bo = 0
co:
	hx = m.G1
	cA = 0
	if base.B2i32(hx == cA)|base.B2i32(bo == cA) != 0 {
		goto cp
	}
	aM = aL
cq:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(bo == 1) != 0 {
		goto cr
	}
	cC = aM
cs:
	hD = m.G1
	if hD == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hO = m.G1
	if hO == 1 {
		f = bn
		g = aJ
		h = d
		i = t
		j = aK
		l = aO
		n = aP
		k = 11
		goto a
	}
	aN = cG
	goto ax
cl:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	aL = hp
	goto cm
r:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = cE
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	cF = 4
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + cF
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = cD
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + cF
	cG = 0
	goto q
cn:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	bo = hw
	goto co
cp:
	m.StepsLeft = b - 1
	hy = Fn9580(m, aL)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		cD = aL
		cE = 0
		goto r
	}
	aM = hy
	goto cq
cr:
	m.StepsLeft = b - 1
	hB = Fn10647(m, aM)
	a = m.M
	b = m.StepsLeft
	cB = 1
	hC = m.G1
	if hC == cB {
		cD = aM
		cE = cB
		goto r
	}
	cC = hB
	goto cs
ct:
	cG = cC
	goto q
ay:
	m.StepsLeft = b - 1
	Fn5099(m, aN, 25292934, 0)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		f = aN
		g = aJ
		h = d
		i = t
		j = aK
		l = aO
		n = aP
		k = 12
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(o))) = br
	hT = *(*int32)(unsafe.Add(a, _consts[15]))
	bp = hT
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5099(m, bp, 25231361, o)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		f = bp
		g = cI
		h = d
		i = t
		j = cJ
		l = br
		n = cN
		k = 13
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bd, be, bf, bg, bh, t, bi, bj, bk, bl, bm, bn, bo, D, ak int32
	var z, au, av, al, am, bp, bq, br, bs, bt, bu, bv, h, bw, bx, aw int32
	var by, ax, bz, an, c, N, bA, O, bB, ay, bC, bD, P, bE, az, bF int32
	var bG, aA, aB, ao, aC, e, aD, bH, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var ap, d, E, Q, bI, aM, aq, bJ, aN, bK, R, S, bL, aO, bM, bN int32
	var aP, ar, bO, aQ, T, i, bP, U, V, bQ, bR, bS, F, bT, as, aR int32
	var aS, aT, bU, bV, aU, bW, bX, W, G, X, bY, bZ, b0, g, b1, b2 int32
	var A, Y, b3, b4, f, b5, b6, j, b7, b8, H, k, b9, aV, ca, aW int32
	var aX, aY, aZ, a0, u, a1, v, cb, cc, cd, Z, ce, aa, I, cf, cg int32
	var ch, at, ab, ci, cj, ck, a2, B, a3, cl, w, cm, cn, a4, a5, J int32
	var a6, co, ac, ad, cp, cq, cr, ae, af, ag, ah, cs, ct, cu, a7, ai int32
	var x, aj, cv, cw, a8, cx, a9, K, cy, l, n, o, p, q, r, s int32
	var cz, cA, cB, cC, cD, cE, y, cF, cG, cH int32
	var ba, cI, cJ, bb, cK, L, cL, bc, cM int64
	C = 0
	bd = m.G1
	if bd == 2 {
		goto e
	}
	D = l0
	ak = l1
	z = l2
	au = C
	av = C
	al = C
	am = C
f:
	bp = m.G1
	if bp == 2 {
		goto g
	}
	h = C
h:
	bw = m.G1
	if bw == 0 {
		goto i
	}
	an = ak
	c = au
	N = av
j:
	bA = m.G1
	if bA == 0 {
		goto k
	}
	O = an
l:
	bB = m.G1
	ay = 0
	if base.B2i32(bB == ay)|base.B2i32(h == ay) != 0 {
		goto m
	}
n:
	bD = m.G1
	if bD == 0 {
		K = O
		goto b
	}
	P = O
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	ao = D
	aC = z
	e = N
	aD = am
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	aI = ao
	aJ = P
	aK = aC
s:
	aL = aI
	ap = aJ
	d = aK
	E = al
	Q = aD
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if bI == 0 {
		goto u
	}
	aq = aL
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
	R = aq
	S = ap
x:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
z:
	bN = m.G1
	if bN == 0 {
		K = S
		goto b
	}
	aP = R
	ar = S
A:
	bO = m.G1
	if bO == 0 {
		goto B
	}
	T = aP
	i = Q
C:
	bP = m.G1
	if bP == 0 {
		goto D
	}
	U = T
	V = ar
E:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	F = V
G:
	bT = m.G1
	if bT == 0 {
		goto H
	}
	aR = U
I:
	aS = aR
	aT = F
J:
	bU = m.G1
	if bU == 0 {
		goto K
	}
	W = aS
	G = aT
	X = E
L:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	g = W
N:
	b1 = m.G1
	if b1 == 0 {
		goto O
	}
	aY = g
	aZ = G
	a0 = X
P:
	u = aY
	a1 = aZ
	v = a0
Q:
	cb = m.G1
	if cb == 0 {
		goto R
	}
	Z = a1
S:
	ce = m.G1
	if ce == 0 {
		goto T
	}
	aa = Z
	I = d
U:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 4) != 0 {
		goto V
	}
W:
	ch = m.G1
	if ch == 0 {
		B = aa
		a3 = I
		goto X
	}
	at = aa
	ab = I
Y:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
	a2 = at
aa:
	B = a2
	a3 = ab
X:
	cl = m.G1
	if cl == 0 {
		goto ab
	}
	ac = u
	ad = a3
ac:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 6) != 0 {
		goto ad
	}
ae:
	cr = m.G1
	if cr == 0 {
		ai = ac
		x = B
		aj = v
		goto c
	}
	ae = ac
	af = B
	ag = ad
	ah = v
d:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
	a7 = af
ag:
	ai = ae
	x = a7
	aj = ah
c:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
ai:
	a8 = x
aj:
	cx = m.G1
	if cx != 0 {
		goto ak
	}
	a9 = 0
al:
	K = a9
b:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 28
	bh = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	D = bi
	ak = bo
	z = bj
	au = bk
	av = bl
	al = bm
	am = bn
	goto f
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = s
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = r
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 28
	m.StepsLeft = b
	return 0
g:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	h = bv
	goto h
i:
	bx = m.G0
	aw = bx + -64
	m.G0 = aw
	by = int32(*(*uint16)(unsafe.Add(a, uint32(z)+18)))
	ax = by + ak
	bz = *(*int32)(unsafe.Add(a, uint32(D)+60))
	an = ax
	c = aw
	N = base.B2i32(uint32(ax) <= uint32(bz))
	goto j
k:
	if N != 0 {
		P = an
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 81171
	*(*int32)(unsafe.Add(a, uint32(c))) = 25228376
	O = 11
	goto l
m:
	m.StepsLeft = b - 1
	Fn2284(m, 11, 25303715, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		l = D
		n = O
		o = z
		p = N
		q = al
		r = am
		s = 0
		goto a
	}
	goto n
p:
	az = *(*int32)(unsafe.Add(a, uint32(D)+52))
	bF = *(*int32)(unsafe.Add(a, uint32(az)+40))
	ba = base.I64_extend_i32_u(bF - 4)
	bG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	cI = base.I64_div_u_s(ba+base.I64_extend_i32_u(bG-aA)-1, ba)
	aB = base.I32_wrap_i64(cI)
	ao = base.B2i32(aB == 0)
	aC = aA
	e = az
	aD = aB
	goto q
r:
	if ao != 0 {
		a8 = P
		goto aj
	}
	aE = *(*int32)(unsafe.Add(a, uint32(P-4)))
	aF = 16711935
	aG = base.I32_rotr(aE&aF, int32(8))
	aH = base.I32_rotr(aE, int32(24)) & aF
	aI = aG
	aJ = aH
	aK = aG | aH
	goto s
u:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aM
	aq = base.B2i32(uint32(d) < 2)
	goto v
w:
	if aq == 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 81186
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25228376
	R = c + 16
	S = 11
	goto x
an:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bK = base.B2i32(uint32(d) <= uint32(aN))
	if uint32(d) <= uint32(aN) {
		aP = bK
		ar = ap
		goto A
	}
	goto ao
y:
	m.StepsLeft = b - 1
	Fn2284(m, 11, 25303715, R)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bM = m.G1
	if bM == aO {
		l = R
		n = S
		o = d
		p = e
		q = E
		r = Q
		s = aO
		goto a
	}
	goto z
B:
	aQ = Q - 1
	T = base.B2i32(aQ == 0)
	i = aQ
	goto C
D:
	if T != 0 {
		aS = T
		aT = ar
		goto J
	}
	U = c + 56
	V = c + 60
	goto E
F:
	m.StepsLeft = b - 1
	bR = Fn2741(m, e, d, U, V)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		l = U
		n = V
		o = d
		p = e
		q = E
		r = i
		s = 2
		goto a
	}
	F = bR
	goto G
H:
	if F != 0 {
		K = F
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if as != 0 {
		u = as
		a1 = F
		v = E
		goto Q
	}
	aR = as
	goto I
K:
	bV = *(*int32)(unsafe.Add(a, _consts[16]))
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = *(*int32)(unsafe.Add(a, uint32(aU)+228))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+52))
	W = bX
	G = aU
	X = bV
	goto L
M:
	m.StepsLeft = b - 1
	bZ = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, W, d, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		l = W
		n = G
		o = d
		p = e
		q = X
		r = i
		s = 3
		goto a
	}
	g = bZ
	goto N
O:
	b2 = base.B2i32(g == 0)
	if g == 0 {
		ae = g
		af = G
		ag = d
		ah = b2
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(G)+228))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b3 != 0 {
		goto ap
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = b4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = L
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 48
	b6 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b5
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b7 == 0 {
		f = j
		goto aq
	}
	cL = *(*int64)(unsafe.Add(a, uint32(A)+16))
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cL + bc
	cM = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = cM + bc
	b8 = base.B2i32(j == 0)
	if j == 0 {
		ae = b8
		af = j
		ag = d
		ah = A
		goto d
	}
	H = j
ar:
	k = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aV = base.B2i32(b9 == d)
	if aV == 0 {
		goto as
	}
	aX = H
at:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	aY = k
	aZ = aX
	a0 = aV
	goto P
ap:
	cJ = *(*int64)(unsafe.Add(a, uint32(A)+16))
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cJ + bb
	cK = *(*int64)(unsafe.Add(a, uint32(Y)+32))
	*(*int64)(unsafe.Add(a, uint32(Y)+32)) = cK + bb
	H = Y
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = e
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+9)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	aW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = aW
	aX = aW
	goto at
R:
	cc = *(*int32)(unsafe.Add(a, uint32(u)+72))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+32))
	Z = base.B2i32(cd == 1)
	goto S
T:
	if Z != 0 {
		at = Z
		ab = d
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 81206
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25228376
	aa = 11
	I = c + 32
	goto U
V:
	m.StepsLeft = b - 1
	Fn2284(m, 11, 25303715, I)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		l = u
		n = aa
		o = I
		p = e
		q = v
		r = i
		s = 4
		goto a
	}
	goto W
Z:
	m.StepsLeft = b - 1
	cj = Fn2868(m, e, u, ab)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		l = u
		n = at
		o = ab
		p = e
		q = v
		r = i
		s = 5
		goto a
	}
	a2 = cj
	goto aa
ab:
	w = *(*int32)(unsafe.Add(a, uint32(u)+72))
	cm = base.B2i32(w == 0)
	if w == 0 {
		ai = cm
		x = B
		aj = v
		goto c
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(w)+28)))
	a4 = 0
	a5 = base.B2i32(cn&32 == a4)
	if a5 != a4 {
		ac = a5
		ad = w
		goto ac
	}
	J = *(*int32)(unsafe.Add(a, uint32(w)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+144))
	*(*int32)(unsafe.Add(a, uint32(J)+144)) = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = a6
	co = *(*int32)(unsafe.Add(a, uint32(J)+128))
	*(*int32)(unsafe.Add(a, uint32(J)+128)) = co - 1
	ai = J
	x = B
	aj = a6
	goto c
ad:
	m.StepsLeft = b - 1
	Fn2355(m, ad)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		l = ac
		n = B
		o = ad
		p = e
		q = v
		r = i
		s = 6
		goto a
	}
	goto ae
af:
	m.StepsLeft = b - 1
	ct = Fn2868(m, e, 0, ag)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		l = ae
		n = af
		o = ag
		p = e
		q = ah
		r = i
		s = 7
		goto a
	}
	a7 = ct
	goto ag
ah:
	if x != 0 {
		K = x
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if i != 0 {
		aL = ai
		ap = x
		d = cw
		E = aj
		Q = i
		goto t
	}
	goto ai
ak:
	a9 = a8
	goto al
am:
	m.G0 = c - -64
	m.StepsLeft = b
	return K
}
func Fn3083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cc, cd, ce, cf, cg, i, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, g, f, R, w, a8, a9, ba, aE, aF, ad, bb, ae, ct int32
	var cu, cv, cw, cx, cy, cz, h, cA, cB, aG, bc, bd, cC, be, af, aH int32
	var bf, bg, bh, cD, aI, bi, bj, bk, bl, bm, cE, cF, ag, c, ah, ai int32
	var aj, S, e, cG, bn, bo, cH, cI, d, cJ, ak, cK, bp, aJ, aK, bq int32
	var br, bs, cL, bt, bu, bv, bw, aL, T, K, G, L, H, cM, cN, U int32
	var cO, bx, cP, cQ, cR, cS, al, cT, cU, am, cV, cW, cX, an, cY, by int32
	var bz, aM, aN, aO, aP, aQ, aR, cZ, c0, c1, x, y, V, A, ao, C int32
	var c2, c3, c4, ap, c5, c6, c7, aS, c8, c9, bA, da, W, I, D, db int32
	var dc, dd, N, de, aq, df, dg, dh, di, dj, X, dk, dl, dm, dn, do int32
	var B, Y, bB, aT, ar, dp, dq, dr, ds, dt, du, dv, aU, dw, dx, as int32
	var dy, bC, dz, bD, bE, aV, dA, bF, dB, dC, bG, E, dD, aW, dE, dF int32
	var aX, bH, bI, bJ, dG, bK, bL, aY, at, bM, dH, dI, dJ, bN, dK, au int32
	var av, bO, bP, dL, dM, bQ, dN, bR, dO, aZ, dP, dQ, Z, bS, bT, bU int32
	var bV, bW, bX, dR, dS, dT, dU, dV, dW, aa, dX, dY, dZ, d0, d1, d2 int32
	var aw, d3, d4, d5, bY, a0, a1, a2, d6, d7, d8, ab, d9, ea, eb, ec int32
	var ed, O, ee, ef, eg, eh, ei, ej, F, J, ax, bZ, b0, b1, ek, el int32
	var em, en, eo, ep, eq, ay, er, az, es, et, eu, ev, b2, ew, ac, aA int32
	var aB, b3, ex, b4, ey, b5, b6, ez, eA, a3, eB, aC, eC, b7, eD, P int32
	var b8, b9, eE, eF, aD, eG, ca, eH, eI, eJ, a4, eK, cb, eL, a5, a6 int32
	var a7, eM, eN, eO, eP, eQ, eR, Q, eS, eT, eU, eV, eW, j, k, l int32
	var n, o, p, q, r, s, t, u, eX, eY, eZ, e0, e1, e2, v, e3 int32
	var e4, e5 int32
	var e6 int64
	z = 0
	cc = m.G1
	if cc == 2 {
		goto g
	}
	g = l0
	f = l1
	R = l2
	w = l3
	a8 = z
	a9 = z
	ba = z
	aE = z
	aF = z
	ad = z
	bb = z
	ae = z
h:
	ct = m.G1
	if ct == 2 {
		goto i
	}
	h = z
j:
	cA = m.G1
	if cA == 0 {
		goto k
	}
	ag = a8
	c = a9
	ah = ba
	ai = aE
	aj = aF
	S = ad
	e = bb
l:
	cG = m.G1
	bn = 0
	if base.B2i32(cG == bn)|base.B2i32(h == bn) != 0 {
		goto m
	}
	d = ah
n:
	cJ = m.G1
	if cJ != 0 {
		goto o
	}
	ak = base.B2i32(d == 0)
p:
	cK = m.G1
	if cK == 0 {
		goto q
	}
	T = ak
	K = ai
	G = aj
	L = S
	H = ae
r:
	cM = m.G1
	if cM == 0 {
		goto s
	}
	U = R
t:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
v:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
x:
	cS = m.G1
	if cS == 0 {
		goto b
	}
	al = U
y:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	am = T
A:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
	an = K
C:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	bz = an
E:
	aM = al
	aN = am
	aO = bz
	aP = G
	aQ = L
	aR = H
F:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	c1 = m.G1
	if c1 == 0 {
		goto b
	}
	x = aM
	y = aN
	V = aO
	A = aP
	ao = aQ
	C = aR
I:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(h == 5) != 0 {
		goto J
	}
K:
	c4 = m.G1
	if c4 != 0 {
		goto L
	}
	ap = c + 76
M:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(h == 6) != 0 {
		goto N
	}
	aS = ap
O:
	c8 = m.G1
	if c8 == 0 {
		goto P
	}
	W = aS
	I = w
	D = ao
Q:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 7) != 0 {
		goto R
	}
	N = V
S:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 8) != 0 {
		goto T
	}
U:
	d1 = m.G1
	if d1 == 0 {
		goto V
	}
	aw = W
W:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(h == 9) != 0 {
		goto X
	}
Y:
	d5 = m.G1
	if d5 == 0 {
		goto Z
	}
	a1 = aw
	a2 = e
aa:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(h == 10) != 0 {
		goto ab
	}
ac:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(h == 11) != 0 {
		goto ad
	}
b:
	eW = m.G1
	if eW == 0 {
		goto ae
	}
af:
	m.StepsLeft = b
	return
g:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 48
	cg = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+28))
	co = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+40))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = ch
	f = cs
	R = ci
	w = cj
	a8 = ck
	a9 = cl
	ba = cm
	aE = cn
	aF = co
	ad = cp
	bb = cq
	ae = cr
	goto h
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = u
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = t
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 48
	m.StepsLeft = b
	return
i:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	h = cz
	goto j
k:
	cB = m.G0
	aG = cB - 80
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = 0
	bc = f + 52
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	if cC&1 != 0 {
		goto ag
	}
	bj = aE
	bk = aF
	bl = ad
	bm = bc
ah:
	cE = *(*int32)(unsafe.Add(a, uint32(bm)))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = cE
	c = aG
	ah = cF
	ai = bj
	aj = bk
	S = bl
	e = bd
	goto l
ag:
	be = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	af = *(*int32)(unsafe.Add(a, uint32(bc)))
	if af == 0 {
		goto ai
	}
	aH = be + 12
	bf = -1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = bf + 1
	bh = *(*int32)(unsafe.Add(a, uint32(aH)))
	cD = base.B2i32(af != bh)
	if af != bh {
		aH = aH + 16
		bf = bg
		goto aj
	}
	aI = bg
	bi = cD
ak:
	bj = af
	bk = aI
	bl = bi
	bm = be + aI<<4
	goto ah
ai:
	aI = -32768
	bi = ad
	goto ak
m:
	bo = 0
	m.StepsLeft = b - 1
	cH = Fn2513(m, g, bo, ah, ag)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		j = f
		k = R
		l = w
		n = ag
		o = ah
		p = ai
		q = aj
		r = S
		s = e
		t = ae
		u = bo
		goto a
	}
	d = cH
	goto n
o:
	ak = ag
	goto p
q:
	if ak != 0 {
		aM = R
		aN = ak
		aO = ai
		aP = aj
		aQ = S
		aR = ae
		goto F
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if aJ == 0 {
		goto al
	}
	aK = bp + 12
	bq = -1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = bq + 1
	bs = *(*int32)(unsafe.Add(a, uint32(aK)))
	cL = base.B2i32(aJ != bs)
	if aJ != bs {
		aK = aK + 16
		bq = br
		goto am
	}
	bt = br
	bu = cL
an:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if bv == 2 {
		goto ao
	}
	bw = 0
ap:
	if bv == 1 {
		goto aq
	}
	aL = bw
ar:
	T = aL
	K = base.B2i32(aL == 0)
	G = bt
	L = bu
	H = bp
	goto r
al:
	bt = -32768
	bu = S
	goto an
ao:
	bw = 25172681
	goto ap
aq:
	aL = 25271246
	goto ar
s:
	if K != 0 {
		al = R
		goto y
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cN
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25253567
	U = c - -64
	goto t
u:
	m.StepsLeft = b - 1
	Fn2362(m, g, 25372611, U)
	a = m.M
	b = m.StepsLeft
	bx = 1
	cP = m.G1
	if cP == bx {
		j = f
		k = U
		l = w
		n = T
		o = d
		p = K
		q = G
		r = L
		s = e
		t = H
		u = bx
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn2882(m, e, f)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		j = f
		k = U
		l = w
		n = T
		o = d
		p = K
		q = G
		r = L
		s = e
		t = H
		u = 2
		goto a
	}
	goto x
z:
	cU = *(*int32)(unsafe.Add(a, uint32(H+G<<4)))
	am = cU
	goto A
B:
	m.StepsLeft = b - 1
	cW = Fn3300(m, g, d)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		j = f
		k = al
		l = w
		n = am
		o = d
		p = K
		q = G
		r = L
		s = e
		t = H
		u = 3
		goto a
	}
	an = cW
	goto C
D:
	by = base.B2i32(an == 0)
	if an == 0 {
		x = al
		y = am
		V = by
		A = G
		ao = L
		C = H
		goto I
	}
	bz = by
	goto E
G:
	m.StepsLeft = b - 1
	Fn2882(m, e, f)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		j = f
		k = aM
		l = w
		n = aN
		o = d
		p = aO
		q = aP
		r = aQ
		s = e
		t = aR
		u = 4
		goto a
	}
	goto H
J:
	m.StepsLeft = b - 1
	Fn2882(m, e, f)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		j = f
		k = x
		l = w
		n = y
		o = d
		p = V
		q = A
		r = ao
		s = e
		t = C
		u = 5
		goto a
	}
	goto K
L:
	ap = f
	goto M
N:
	m.StepsLeft = b - 1
	c6 = Fn3308(m, g, d, x, ap)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		j = ap
		k = x
		l = w
		n = y
		o = d
		p = V
		q = A
		r = ao
		s = e
		t = C
		u = 6
		goto a
	}
	aS = c6
	goto O
P:
	if aS != 0 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+204))
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	da = *(*int32)(unsafe.Add(a, uint32(g)))
	W = da
	I = c9 - bA
	D = bA
	goto Q
R:
	m.StepsLeft = b - 1
	dc = Fn3303(m, W, D, I)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		j = W
		k = x
		l = I
		n = y
		o = d
		p = V
		q = A
		r = D
		s = e
		t = C
		u = 7
		goto a
	}
	N = dc
	goto S
T:
	aq = 0
	df = m.G1
	if df == 2 {
		goto as
	}
	B = g
	Y = d
	bB = aq
	aT = aq
	ar = aq
at:
	dp = m.G1
	if dp == 2 {
		goto au
	}
	aU = aq
av:
	dw = m.G1
	if dw == 0 {
		goto aw
	}
	as = bB
ax:
	dy = m.G1
	if dy == 0 {
		goto ay
	}
	aV = as
az:
	dA = m.G1
	bF = 0
	if base.B2i32(dA == bF)|base.B2i32(aU == bF) != 0 {
		goto aA
	}
	bG = aV
aB:
	E = bG
aC:
	dD = m.G1
	if dD == 0 {
		goto aD
	}
	aY = B
	at = aT
	bM = ar
aE:
	dH = m.G1
	dI = m.G1
	if dI != 0 {
		goto aF
	}
	if aY != 0 {
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(E)+108))
	dK = *(*int32)(unsafe.Add(a, uint32(E)+112))
	au = bN
	av = dJ
	bO = base.B2i32(bN < dK)
aG:
	if bO != 0 {
		goto aH
	}
	bP = 1
aI:
	if bP != 0 {
		goto aJ
	}
	aZ = au
aK:
	dP = m.G1
	if dP == 0 {
		goto aL
	}
c:
	d0 = m.G1
	if d0 == 1 {
		j = W
		k = x
		l = I
		n = y
		o = d
		p = N
		q = A
		r = D
		s = e
		t = C
		u = 8
		goto a
	}
	goto U
as:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 20
	dj = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(X)))
	dl = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(X)+16))
	do = *(*int32)(unsafe.Add(a, uint32(X)+4))
	B = dk
	Y = do
	bB = dl
	aT = dm
	ar = dn
	goto at
f:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bX
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bT
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bW
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 20
	goto c
au:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	aU = dv
	goto av
aw:
	dx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	as = dx
	goto ax
ay:
	if as != 0 {
		E = as
		goto aC
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)+112))
	if bC == 0 {
		goto aM
	}
	bE = bC
aN:
	aV = bE
	goto az
aM:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(B)+27)))
	bD = dz | 128
	*(*uint16)(unsafe.Add(a, uint32(B)+27)) = uint16(bD)
	bE = bD
	goto aN
aA:
	m.StepsLeft = b - 1
	dB = Fn2518(m, B)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bT = B
		bU = aV
		bV = aT
		bW = ar
		bX = 0
		goto f
	}
	bG = dB
	goto aB
aD:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+60))
	if aW == 0 {
		goto aO
	}
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+16))
	aX = dF + 12
	bH = -1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = bH + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	dG = base.B2i32(aW != bJ)
	if aW != bJ {
		aX = aX + 16
		bH = bI
		goto aP
	}
	bK = bI
	bL = dG
aQ:
	aY = base.B2i32(E == 0)
	at = bK
	bM = bL
	goto aE
aO:
	bK = -32768
	bL = ar
	goto aQ
aF:
	au = aY
	av = bM
	bO = Y
	goto aG
aH:
	bP = dH
	goto aI
aJ:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(aU == 1) != 0 {
		goto aR
	}
	bR = au
aS:
	dO = m.G1
	if dO == 0 {
		goto c
	}
	aZ = bR
	goto aK
aR:
	m.StepsLeft = b - 1
	dM = Fn2533(m, E, 148, av, at, 0)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	dN = m.G1
	if dN == bQ {
		bT = au
		bU = E
		bV = at
		bW = av
		bX = bQ
		goto f
	}
	bR = dM
	goto aS
aL:
	*(*int32)(unsafe.Add(a, uint32(E)+108)) = aZ + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(E)+104))
	Z = dQ + aZ*20
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(Z))) = 148
	goto c
V:
	e6 = *(*int64)(unsafe.Add(a, uint32(x)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 19
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = base.I64_rotl(e6, int64(32))
	aw = c + 32
	goto W
X:
	m.StepsLeft = b - 1
	Fn3118(m, g, 25316528, aw)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = aw
		k = x
		l = I
		n = y
		o = d
		p = N
		q = A
		r = D
		s = e
		t = C
		u = 9
		goto a
	}
	goto Y
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = a0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bY
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	a1 = bY
	a2 = a0
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3118(m, g, 25263499, c)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		j = a1
		k = x
		l = I
		n = y
		o = d
		p = N
		q = A
		r = D
		s = a2
		t = C
		u = 10
		goto a
	}
	goto ac
ad:
	ab = 0
	d9 = m.G1
	if d9 == 2 {
		goto aT
	}
	F = g
	J = A
	ax = 4
	bZ = ab
	b0 = ab
	b1 = ab
aU:
	ek = m.G1
	if ek == 2 {
		goto aV
	}
	ay = ab
aW:
	er = m.G1
	if er != 0 {
		goto aX
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if az == 0 {
		goto d
	}
	es = *(*int32)(unsafe.Add(a, uint32(F)))
	et = *(*int32)(unsafe.Add(a, uint32(es)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(et+J<<4)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+108))
	ew = *(*int32)(unsafe.Add(a, uint32(az)+112))
	ac = az
	aA = b2
	aB = ev + 1
	b3 = base.B2i32(b2 < ew)
aY:
	ex = m.G1
	b4 = 0
	if b3&base.B2i32(ex == b4) == b4 {
		goto aZ
	}
	aC = ac
a0:
	eC = m.G1
	if eC == 0 {
		goto a1
	}
	b8 = aC
a2:
	b9 = b8
a3:
	eE = m.G1
	if eE == 0 {
		goto a4
	}
	aD = b9
a5:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(ay == 1) != 0 {
		goto a6
	}
a7:
	eI = m.G1
	if eI == 0 {
		goto a8
	}
	a4 = F
a9:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(ay == 2) != 0 {
		goto ba
	}
d:
	eV = m.G1
	if eV == 1 {
		j = a1
		k = x
		l = I
		n = y
		o = d
		p = N
		q = A
		r = D
		s = a2
		t = C
		u = 11
		goto a
	}
	goto b
aT:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 24
	ed = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(O)))
	ef = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(O)+20))
	F = ee
	J = ef
	ax = eg
	bZ = eh
	b0 = ej
	b1 = ei
	goto aU
e:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = a7
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = a5
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = aA
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 24
	goto d
aV:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	ay = eq
	goto aW
aX:
	ac = bZ
	aA = b0
	aB = b1
	b3 = ab
	goto aY
aZ:
	ey = m.G1
	b5 = 0
	if base.B2i32(ey == b5)|base.B2i32(ay == b5) != 0 {
		goto bb
	}
	a3 = ac
bc:
	eB = m.G1
	if eB == 0 {
		b9 = a3
		goto a3
	}
	aC = a3
	goto a0
bb:
	b6 = 1
	m.StepsLeft = b - 1
	ez = Fn2533(m, ac, 101, J, b6, aB)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == b6 {
		a5 = F
		a6 = ac
		a7 = 0
		goto e
	}
	a3 = ez
	goto bc
a1:
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(aC)+108)) = aA + b7
	eD = *(*int32)(unsafe.Add(a, uint32(aC)+104))
	P = eD + aA*20
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(P))) = 101
	b8 = P
	goto a2
a4:
	eF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aD = eF
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn3120(m, aD, J, 0, ax)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eH = m.G1
	if eH == ca {
		a5 = F
		a6 = aD
		a7 = ca
		goto e
	}
	goto a7
a8:
	if J == 1 {
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a4 = eJ
	goto a9
ba:
	cb = 1
	m.StepsLeft = b - 1
	Fn3120(m, a4, cb, 0, ax)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == cb {
		a5 = a4
		a6 = aD
		a7 = 2
		goto e
	}
	goto d
ae:
	m.G0 = c + 80
	goto af
}
func Fn3089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aY, aZ, a0, a1, a2, g, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var i, y, e, c, ae, J, az, aA, w, bc, bd, be, bf, bg, bh, bi int32
	var j, bj, aB, G, d, bk, aC, bl, aD, bm, bn, af, bo, K, bp, bq int32
	var L, br, bs, N, bt, bu, aE, bv, z, bw, bx, by, O, P, bz, bA int32
	var bB, k, bC, aF, bD, Q, ag, bE, bF, bG, R, bH, bI, bJ, ah, bK int32
	var bL, bM, ai, bN, aj, aG, ak, bO, bP, S, bQ, bR, bS, aH, T, U int32
	var V, bT, A, al, am, bU, f, W, B, bV, bW, H, bX, X, bY, aI int32
	var bZ, b0, b1, b2, an, b3, aJ, b4, b5, ao, b6, aK, ap, C, b7, aL int32
	var aM, b8, aq, ar, I, b9, ca, cb, l, cc, aN, as, cd, Y, Z, aa int32
	var aO, aP, ce, aQ, aR, aS, cf, aT, ab, cg, ch, n, o, p, q, r int32
	var s, t, u, ci, cj, ck, cl, cm, cn, h, co, cp, cq int32
	var cr, x, aU, aV, aW, aX, at, au, ac, D, av, ad, aw, ax, E, ay int64
	var v int64
	_, _ = bI, bL
	F = 0
	aY = m.G1
	if aY == 2 {
		goto g
	}
	i = l0
	y = l1
	e = l2
	c = l3
	ae = l4
	J = F
	az = F
	aA = F
	x = 0
	w = F
h:
	bc = m.G1
	if bc == 2 {
		goto i
	}
	j = F
j:
	bj = m.G1
	if bj == 0 {
		goto k
	}
	G = az
	d = aA
l:
	bk = m.G1
	if G != 0 {
		goto m
	}
	aC = 1
n:
	if aC != 0 {
		goto o
	}
	K = J
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
	L = G
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	N = L
t:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	z = N
v:
	bw = m.G1
	if bw == 0 {
		goto w
	}
	O = K
	D = x
	P = w
x:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
	k = z
z:
	bC = m.G1
	if bC == 0 {
		goto A
	}
	Q = O
	ag = P
B:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	R = ag
D:
	bH = m.G1
	if bH == 0 {
		goto E
	}
	aj = Q
	aG = k
	av = D
	ak = R
F:
	bO = m.G1
	if bO == 0 {
		goto G
	}
	S = aG
H:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(j == 4) != 0 {
		goto I
	}
	aH = aj
J:
	T = aH
	U = S
	ad = av
	V = ak
K:
	bT = m.G1
	if bT == 0 {
		goto L
	}
	A = T
	al = U
	aw = ad
	am = V
e:
	bU = m.G1
	if bU == 0 {
		goto M
	}
N:
	f = A
	W = al
	E = aw
	B = am
b:
	bV = m.G1
	if bV == 0 {
		goto O
	}
	H = W
P:
	bX = m.G1
	if bX == 0 {
		goto Q
	}
	X = i
R:
	bY = m.G1
	if X != 0 {
		goto S
	}
	aI = 1
T:
	if aI != 0 {
		goto U
	}
V:
	b1 = m.G1
	if b1 == 0 {
		goto W
	}
	an = X
X:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(j == 6) != 0 {
		goto Y
	}
Z:
	b5 = m.G1
	if b5 == 0 {
		goto aa
	}
	ao = an
ab:
	b6 = m.G1
	if b6 == 0 {
		goto ac
	}
	ap = e
	C = d
ad:
	b7 = m.G1
	if b7 == 0 {
		goto ae
	}
	aq = ao
	ar = ap
	I = c
	ay = E
af:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 7) != 0 {
		goto ag
	}
	l = y
ah:
	cc = m.G1
	if cc == 0 {
		goto ai
	}
	aT = C
aj:
	ab = aT
c:
	cg = m.G1
	if cg == 0 {
		goto ak
	}
f:
	ch = m.G1
	if ch == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 44
	a2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cr = *(*int64)(unsafe.Add(a, uint32(g)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = a3
	y = bb
	e = a4
	c = a5
	ae = a6
	J = a7
	az = a8
	aA = a9
	x = cr
	w = ba
	goto h
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = u
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = t
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 44
	m.StepsLeft = b
	return 0
i:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	j = bi
	goto j
k:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	G = base.B2i32(aB == 0)
	d = aB
	goto l
m:
	aC = bk
	goto n
o:
	bl = m.G1
	aD = 0
	if base.B2i32(bl == aD)|base.B2i32(j == aD) != 0 {
		goto am
	}
	af = J
an:
	bo = m.G1
	if bo == 0 {
		T = af
		U = G
		ad = x
		V = w
		goto K
	}
	K = af
	goto p
am:
	m.StepsLeft = b - 1
	bm = Fn2318(m, d, 24)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		n = i
		o = e
		p = c
		q = J
		r = G
		s = d
		v = x
		t = w
		u = 0
		goto a
	}
	af = bm
	goto an
q:
	bq = *(*int32)(unsafe.Add(a, _consts[17]))
	L = base.B2i32(bq == 0)
	goto r
s:
	if L != 0 {
		aj = K
		aG = L
		av = x
		ak = w
		goto F
	}
	bs = *(*int32)(unsafe.Add(a, _consts[18]))
	N = bs
	goto t
u:
	m.StepsLeft = b - 1
	bu = m.T0[N].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bv = m.G1
	if bv == aE {
		n = i
		o = e
		p = c
		q = K
		r = N
		s = d
		v = x
		t = w
		u = aE
		goto a
	}
	z = bu
	goto v
w:
	bx = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(bx) <= 23 {
		goto ao
	}
ap:
	aU = *(*int64)(unsafe.Add(a, _consts[20]))
	if aU <= 0 {
		ac = x
		goto d
	}
	aV = base.I64_extend_i32_s(z)
	aW = aU - aV
	aX = int64(*(*uint32)(unsafe.Add(a, _consts[21])))
	if aW <= aX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	ac = aW
d:
	by = *(*int32)(unsafe.Add(a, _consts[23]))
	O = 0
	D = ac
	P = by
	goto x
ao:
	*(*int32)(unsafe.Add(a, _consts[19])) = 24
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[22])) = 1
	at = *(*int64)(unsafe.Add(a, _consts[24]))
	if at == 0 {
		ac = at
		goto d
	}
	au = at - aV
	if aX < au {
		ac = au
		goto d
	}
	f = 0
	W = z
	E = au
	B = w
	goto b
y:
	m.StepsLeft = b - 1
	bA = m.T0[P].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		n = i
		o = e
		p = c
		q = O
		r = z
		s = d
		v = D
		t = P
		u = 2
		goto a
	}
	k = bA
	goto z
A:
	aF = base.B2i32(k == 0)
	if k == 0 {
		f = O
		W = k
		E = D
		B = aF
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, _consts[25]))
	Q = bD
	ag = aF
	goto B
C:
	m.StepsLeft = b - 1
	bF = m.T0[Q].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		n = i
		o = e
		p = c
		q = Q
		r = k
		s = d
		v = D
		t = ag
		u = 3
		goto a
	}
	R = bF
	goto D
E:
	bI = 28492568
	bJ = *(*int32)(unsafe.Add(a, _consts[21]))
	ah = R + bJ
	*(*int32)(unsafe.Add(a, _consts[21])) = ah
	bK = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(bK) < uint32(ah) {
		goto ar
	}
as:
	bL = 28492604
	bM = *(*int32)(unsafe.Add(a, _consts[27]))
	ai = bM + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = ai
	bN = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(bN) < uint32(ai) {
		goto at
	}
au:
	A = k
	al = k
	aw = D
	am = R
	goto e
ar:
	*(*int32)(unsafe.Add(a, _consts[26])) = ah
	goto as
at:
	*(*int32)(unsafe.Add(a, _consts[28])) = ai
	goto au
G:
	bP = *(*int32)(unsafe.Add(a, _consts[23]))
	S = bP
	goto H
I:
	m.StepsLeft = b - 1
	bR = m.T0[S].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		n = i
		o = e
		p = c
		q = aj
		r = S
		s = d
		v = av
		t = ak
		u = 4
		goto a
	}
	aH = bR
	goto J
L:
	if T != 0 {
		A = T
		al = U
		aw = ad
		am = V
		goto e
	}
	f = 0
	W = U
	E = ad
	B = V
	goto b
M:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(A))) = ax
	goto N
O:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	H = base.B2i32(bW == 0)
	goto P
Q:
	if H != 0 {
		ao = i
		goto ab
	}
	X = base.B2i32(e == 0)
	goto R
S:
	aI = bY
	goto T
U:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 5) != 0 {
		goto av
	}
aw:
	goto V
av:
	m.StepsLeft = b - 1
	Fn2539(m, d, e)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		n = X
		o = e
		p = c
		q = f
		r = H
		s = d
		v = E
		t = B
		u = 5
		goto a
	}
	goto aw
W:
	b2 = base.B2i32(c == 0)
	if c == 0 {
		goto f
	}
	an = b2
	goto X
Y:
	aJ = 1
	m.StepsLeft = b - 1
	Fn2883(m, d, c, aJ)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == aJ {
		n = an
		o = e
		p = c
		q = f
		r = H
		s = d
		v = E
		t = B
		u = 6
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b
	return f
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	aK = 0
	ap = base.B2i32(y == aK)
	C = aK
	goto ad
ae:
	if ap != 0 {
		ab = C
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if aL == 0 {
		ab = C
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = b8
	ar = aL
	I = aM
	ay = base.I64_extend_i32_u(aM) + 1
	goto af
ag:
	m.StepsLeft = b - 1
	ca = Fn2318(m, aq, ay)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		n = aq
		o = ar
		p = I
		q = f
		r = H
		s = C
		v = ay
		t = B
		u = 7
		goto a
	}
	l = ca
	goto ah
ai:
	if l == 0 {
		ab = C
		goto c
	}
	if I != 0 {
		goto ax
	}
ay:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l+I))) = uint8(aN)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	cd = int32(*(*int8)(unsafe.Add(a, uint32(as)+uint32(_consts[29]))))
	if cd < aN {
		goto az
	}
aA:
	aT = l
	goto aj
ax:
	base.MemoryCopy(m, l, ar, I)
	goto ay
az:
	if as == 91 {
		goto aB
	}
	Y = as
aC:
	Z = l
	aa = 1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l+aa))))
	if Y == aO {
		goto aE
	}
	aQ = aO
	aR = aa
aF:
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aQ)
	aS = 1
	Z = Z + aS
	aa = aR + aS
	goto aD
aB:
	Y = 93
	goto aC
aG:
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cf)
	goto aA
aE:
	aP = aa + 1
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aP+l))))
	if ce != Y {
		goto aG
	}
	aQ = Y
	aR = aP
	goto aF
ak:
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	goto f
al:
	m.StepsLeft = b
	return f
}
func Fn3162(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bV, bW, bX, bY, bZ, g, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var y, c, aW, aX, aY, aZ, a0, S, ap, b9, ca, cb, cc, cd, ce, cf int32
	var p, cg, ch, ci, a1, cj, aq, q, e, l, ck, z, T, a2, U, cl int32
	var a3, ar, as, cm, a4, a5, a6, V, at, cn, a7, co, au, a8, cp, cq int32
	var W, a9, ba, cr, bb, X, Y, A, r, Z, cs, bc, ct, bd, be, s int32
	var B, av, aa, cu, cv, ab, cw, bf, bg, cx, cy, ac, cz, cA, bh, ad int32
	var aw, bi, bj, bk, bl, bm, bn, cB, cC, bo, C, ae, t, u, cD, bp int32
	var cE, bq, cF, f, cG, cH, cI, cJ, af, cK, cL, ag, cM, br, cN, cO int32
	var cP, cQ, cR, ax, cS, cT, cU, ah, D, ay, cV, cW, cX, cY, cZ, c0 int32
	var c1, az, c2, bs, c3, c4, h, c5, c6, bt, c7, c8, c9, da, bu, bv int32
	var db, dc, dd, de, df, dg, aA, dh, di, dj, aB, dk, aC, dl, o, dm int32
	var bw, dn, aD, E, do, dp, F, dq, aE, dr, ds, dt, du, dv, G, dw int32
	var dx, dy, dz, i, d, H, bx, dA, dB, dC, dD, dE, dF, dG, ai, dH int32
	var by, dI, n, bz, dJ, dK, dL, dM, dN, bA, dO, dP, v, dQ, bB, dR int32
	var bC, dS, dT, dU, aj, bD, dV, dW, dX, aF, aG, dY, bE, I, dZ, bF int32
	var aH, aI, aJ, aK, d0, d1, d2, d3, d4, d5, J, d6, d7, d8, aL, d9 int32
	var aM, ea, ak, al, eb, aN, bG, bH, bI, bJ, K, aO, am, ec, bK, bL int32
	var bM, bN, ed, ee, bO, bP, aP, aQ, aR, bQ, ef, aS, eg, bR, eh, ei int32
	var an, aT, aU, ej, ek, el, em, en, eo, bS, ep, eq, er, es, et, eu int32
	var ao, ev, bT, w, ew, L, N, O, P, Q, R, ex, ey, ez, eA, eB int32
	var eC, j, eD, eE, eF int32
	var eG, bU, aV, x int64
	k = 0
	bV = m.G1
	if bV == 2 {
		goto q
	}
	y = l0
	c = l1
	aW = k
	aX = k
	aY = k
	aZ = k
	a0 = k
	S = k
	ap = k
r:
	b9 = m.G1
	if b9 == 2 {
		goto s
	}
	p = k
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	aq = aW
	q = aY
	e = aZ
	l = a0
v:
	ck = m.G1
	if ck == 0 {
		goto w
	}
	X = y
	Y = aq
	A = aX
	r = S
	Z = ap
x:
	cs = m.G1
	if cs == 0 {
		goto y
	}
	bd = X
	be = Y
z:
	s = bd
	B = be
	av = A
	aa = q
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = m.G1
	if cu == 0 {
		goto B
	}
	ab = av
C:
	cw = m.G1
	bf = 0
	if base.B2i32(cw == bf)|base.B2i32(p == bf) != 0 {
		goto D
	}
	ac = ab
E:
	cz = m.G1
	if cz == 0 {
		goto F
	}
	bk = s
	bl = B
	bm = ac
	bn = aa
G:
	cB = m.G1
	if cB == 0 {
		goto H
	}
	bo = bk
I:
	C = bo
	ae = bl
	t = bm
	u = bn
j:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(p == 1) != 0 {
		goto J
	}
	f = ae
K:
	cG = m.G1
	if cG == 0 {
		goto L
	}
	af = C
M:
	cK = m.G1
	if cK == 0 {
		goto N
	}
	ag = af
O:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(p == 2) != 0 {
		goto P
	}
	aC = ag
Q:
	dl = m.G1
	if dl == 0 {
		K = aC
		aO = t
		am = u
		goto k
	}
	o = aC
R:
	dm = m.G1
	if dm == 0 {
		goto S
	}
	aD = t
	E = u
T:
	do = m.G1
	if do == 0 {
		goto U
	}
	F = aD
V:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(p == 3) != 0 {
		goto W
	}
	aM = o
X:
	ea = m.G1
	if ea == 0 {
		K = aM
		aO = F
		am = E
		goto k
	}
	ak = aM
	al = F
Y:
	eb = m.G1
	if eb == 0 {
		goto Z
	}
	bI = al
	bJ = E
aa:
	K = ak
	aO = bI
	am = bJ
k:
	ec = m.G1
	if ec == 0 {
		goto ab
	}
	bK = K
	bL = f
	bM = aO
	bN = am
ac:
	ed = m.G1
	if ed == 0 {
		goto ad
	}
	bO = bK
	bP = bM
ae:
	aP = bO
	aQ = bL
	aR = bP
	bQ = bN
af:
	ef = m.G1
	if ef != 0 {
		goto ag
	}
	aS = base.B2i32(aP == 0)
ah:
	eg = m.G1
	if eg == 0 {
		goto ai
	}
	an = aS
	aT = bQ
	aU = r
aj:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(p == 4) != 0 {
		goto ak
	}
al:
	el = m.G1
	if el == 0 {
		goto am
	}
c:
	es = m.G1
	if es == 0 {
		goto an
	}
ao:
	ao = Z
d:
	ev = m.G1
	if ev != 0 {
		goto ap
	}
	bT = 0
aq:
	w = bT
a:
	ew = m.G1
	if ew == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 36
	bZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = b0
	c = b8
	aW = b1
	aX = b2
	aY = b3
	aZ = b4
	a0 = b5
	S = b6
	ap = b7
	goto r
b:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = R
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = Z
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 36
	m.StepsLeft = b
	return 0
s:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	p = cf
	goto t
u:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	aq = base.B2i32(cj == 0)
	q = ch
	e = a1
	l = ci
	goto v
w:
	if aq == 0 {
		goto as
	}
	V = S
	at = ap
at:
	switch q - 168 {
	case 0, 1, 11:
		W = V
	default:
		ao = at
		goto d
	case 4:
		goto au
	}
e:
	a9 = 2
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+83)))
	if cr != 0 {
		w = a9
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = ba
	Y = base.B2i32(bb == 0)
	A = bb
	r = W
	Z = a9
	goto x
av:
	cp = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cp != cq {
		w = z
		goto a
	}
	W = S
	goto e
as:
	z = 0
	switch q - 168 {
	case 0:
	case 1:
		goto av
	default:
		w = z
		goto a
	}
	T = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a2)))
	cl = base.B2i32(U <= T)
	if U <= T {
		a5 = T
		a6 = cl
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = a2 + 24
	as = T
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cm == a3 {
		a5 = as
		a6 = a3
		goto l
	}
	a4 = as + 1
	if U != a4 {
		ar = ar + 48
		as = a4
		goto aw
	}
	ao = z
	goto d
l:
	if a5 == U {
		w = z
		goto a
	}
	V = a6
	at = z
	goto at
au:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if cn&1 == 0 {
		ao = at
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a7 == 0 {
		W = V
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+44))
	au = a7
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == co {
		m.StepsLeft = b
		return 1
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(au)+36))
	if a8 != 0 {
		au = a8
		goto ax
	}
	W = V
	goto e
y:
	if Y != 0 {
		C = X
		ae = Y
		t = A
		u = q
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	ct = base.B2i32(bc <= 0)
	if bc <= 0 {
		C = X
		ae = ct
		t = A
		u = q
		goto j
	}
	bd = 8
	be = 0
	goto z
B:
	cv = *(*int32)(unsafe.Add(a, uint32(s+av)))
	ab = cv
	goto C
D:
	bg = 0
	m.StepsLeft = b - 1
	cx = Fn3334(m, bg, ab, c, -1)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		L = s
		N = B
		O = ab
		P = aa
		Q = r
		R = bg
		goto b
	}
	ac = cx
	goto E
F:
	cA = base.B2i32(ac == 0)
	if ac == 0 {
		bK = s
		bL = B
		bM = cA
		bN = aa
		goto ac
	}
	bh = s + 16
	ad = B + 1
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	bj = base.B2i32(ad < bi)
	if ad < bi {
		s = bh
		B = ad
		av = aw
		aa = bj
		goto A
	}
	bk = bh
	bl = ad
	bm = aw
	bn = bj
	goto G
H:
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	bo = cC
	goto I
J:
	bp = 0
	m.StepsLeft = b - 1
	cE = Fn3121(m, C, c, bp, bp)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cF = m.G1
	if cF == bq {
		L = C
		N = ae
		O = t
		P = u
		Q = r
		R = bq
		goto b
	}
	f = cE
	goto K
L:
	if f == 0 {
		goto m
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cH != 169 {
		goto m
	}
	cI = 172
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cI)
m:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = cJ
	goto M
N:
	if af != 0 {
		o = af
		goto R
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = cL
	goto O
P:
	br = 0
	cN = m.G1
	if cN == 2 {
		goto ay
	}
	ah = ag
	D = f
	ay = br
az:
	cV = m.G1
	if cV == 2 {
		goto aA
	}
	az = br
aB:
	c2 = m.G1
	bs = 0
	if base.B2i32(c2 == bs)|base.B2i32(az == bs) != 0 {
		goto aC
	}
	h = ay
aD:
	c5 = m.G1
	if c5 == 0 {
		goto aE
	}
aF:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(az == 1) != 0 {
		goto aG
	}
aH:
	c8 = m.G1
	if c8 == 0 {
		goto aI
	}
aJ:
	c9 = m.G1
	if c9 == 0 {
		goto aK
	}
n:
	da = m.G1
	if da == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dk = m.G1
	if dk == 1 {
		L = ag
		N = f
		O = t
		P = u
		Q = r
		R = 2
		goto b
	}
	aC = aB
	goto Q
ay:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(ax)))
	cT = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ah = cS
	D = cU
	ay = cT
	goto az
o:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bv
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ah
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bu
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	aB = 0
	goto f
aA:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	az = c1
	goto aB
aC:
	m.StepsLeft = b - 1
	c3 = Fn2318(m, ah, 72)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bu = ay
		bv = 0
		goto o
	}
	h = c3
	goto aD
aE:
	if h != 0 {
		goto aJ
	}
	if D == 0 {
		goto n
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2291(m, ah, D)
	a = m.M
	b = m.StepsLeft
	bt = 1
	c7 = m.G1
	if c7 == bt {
		bu = h
		bv = bt
		goto o
	}
	goto aH
aI:
	aB = h
	goto f
aK:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	goto n
aL:
	aB = h
	goto f
S:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	dn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = bw
	E = base.B2i32(bw < dn)
	goto T
U:
	if E != 0 {
		ak = o
		al = aD
		goto Y
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	F = dp
	goto V
W:
	aE = 0
	dr = m.G1
	if dr == 2 {
		goto aM
	}
	i = F
	d = o
	H = f
	bx = aE
	bU = 0
aN:
	dA = m.G1
	if dA == 2 {
		goto aO
	}
	ai = aE
aP:
	dH = m.G1
	if dH == 0 {
		goto aQ
	}
	n = bx
	bz = aE
aR:
	dJ = m.G1
	if dJ == 0 {
		goto aS
	}
	aV = bU
aT:
	dN = m.G1
	bA = 0
	if base.B2i32(dN == bA)|base.B2i32(ai == bA) != 0 {
		goto aU
	}
	v = n
aV:
	dQ = m.G1
	if v != 0 {
		goto aW
	}
	bB = 1
aX:
	if bB == 0 {
		I = v
		goto aY
	}
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(ai == 1) != 0 {
		goto aZ
	}
a0:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto a1
	}
	aj = base.B2i32(H == 0)
a2:
	if aj != 0 {
		goto a3
	}
	bD = 1
a4:
	if bD != 0 {
		goto a5
	}
a6:
	dX = m.G1
	if dX == 0 {
		goto a7
	}
	aF = aj
	aG = v
p:
	dY = m.G1
	if dY != 0 {
		goto a8
	}
	bE = aF
a9:
	I = bE
aY:
	dZ = m.G1
	if dZ == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d9 = m.G1
	if d9 == 1 {
		L = o
		N = f
		O = F
		P = E
		Q = r
		R = 3
		goto b
	}
	aM = aL
	goto X
aM:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 24
	dv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(G)))
	dx = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eG = *(*int64)(unsafe.Add(a, uint32(G)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = dw
	d = dz
	H = dx
	bx = dy
	bU = eG
	goto aN
h:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = aK
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aJ
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = aV
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 24
	aL = 0
	goto g
aO:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	ai = dG
	goto aP
aQ:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = by << 1
	dI = *(*int32)(unsafe.Add(a, uint32(i)+380))
	n = by<<5 | 8
	bz = base.B2i32(uint32(dI) <= uint32(d))
	goto aR
aS:
	if bz != 0 {
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)+372))
	if uint32(dK) <= uint32(d) {
		goto bb
	}
	dL = *(*int32)(unsafe.Add(a, uint32(i)+376))
	if uint32(d) < uint32(dL) {
		goto i
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+334)))
	if uint32(n) <= uint32(dM) {
		aF = d
		aG = n
		goto p
	}
i:
	aV = base.I64_extend_i32_u(n)
	goto aT
bb:
	if 129 <= uint32(n) {
		goto i
	}
	aF = d
	aG = n
	goto p
aU:
	m.StepsLeft = b - 1
	dO = Fn2319(m, i, d, aV)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		aI = d
		aJ = n
		aK = 0
		goto h
	}
	v = dO
	goto aV
aW:
	bB = dQ
	goto aX
aZ:
	m.StepsLeft = b - 1
	Fn2539(m, i, d)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dS = m.G1
	if dS == bC {
		aI = d
		aJ = v
		aK = bC
		goto h
	}
	goto a0
a1:
	aj = d
	goto a2
a3:
	bD = dT
	goto a4
a5:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(ai == 2) != 0 {
		goto bc
	}
bd:
	goto a6
bc:
	m.StepsLeft = b - 1
	Fn2291(m, i, H)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		aI = aj
		aJ = v
		aK = 2
		goto h
	}
	goto bd
a7:
	aL = 0
	goto g
a8:
	bE = aG
	goto a9
ba:
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bF + 1
	aH = I + bF<<4
	*(*int32)(unsafe.Add(a, uint32(aH+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(aH+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aH+8))) = H
	aL = I
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(ak))) = al + 1
	aN = al<<4 + ak
	*(*int32)(unsafe.Add(a, uint32(aN+20))) = 0
	bG = aN + 12
	*(*int64)(unsafe.Add(a, uint32(bG))) = 0
	bH = aN + 8
	*(*int32)(unsafe.Add(a, uint32(bH))) = f
	bI = bH
	bJ = bG
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	aP = K
	aQ = -1
	aR = 1
	bQ = am
	goto af
ad:
	ee = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bO = ee
	bP = 0
	goto ae
ag:
	aS = aP
	goto ah
ai:
	if aS != 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bR | 134217728
	eh = *(*int32)(unsafe.Add(a, uint32(l)))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+36))
	an = bR
	aT = ei
	aU = eh
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2291(m, aU, c)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		L = an
		N = aQ
		O = aR
		P = aT
		Q = aU
		R = 4
		goto b
	}
	goto al
am:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	em = 168
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(em)
	if aR != 0 {
		goto be
	}
	bS = aQ
bf:
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = an & 515
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+48))
	er = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = er
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eq
	if an&3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aT
	goto c
be:
	en = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bS = eo - 1
	goto bf
an:
	et = *(*int32)(unsafe.Add(a, uint32(l)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et)+83)))
	if eu != 0 {
		w = Z
		goto a
	}
	goto ao
ap:
	bT = ao
	goto aq
ar:
	m.StepsLeft = b
	return w
}
func Fn3173(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bV, bW, bX, bY, bZ, r, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var h, d, aR, aS, aT, aU, aV, aW, aX, b9, ca, cb, cc, cd, ce, cf int32
	var g, cg, aY, aZ, am, i, a0, ch, a1, ci, cj, ck, cl, a2, an, cm int32
	var ao, cn, a3, a4, a5, a6, I, a7, E, J, a8, K, a9, co, ba, bb int32
	var L, S, s, cp, cq, ap, bc, cr, e, cs, T, ct, cu, cv, cw, aq int32
	var cx, cy, z, cz, cA, cB, cC, cD, cE, bd, ar, cF, U, F, as, N int32
	var C, cG, be, cH, cI, G, cJ, cK, V, cL, bf, cM, cN, cO, W, cP int32
	var bg, cQ, cR, cS, cT, cU, bh, cV, H, cW, cX, cY, cZ, c0, c1, c2 int32
	var at, c3, c4, bi, bj, c5, bk, c6, c7, au, c8, av, c9, da, bl, db int32
	var bm, X, dc, bn, bo, bp, dd, de, df, dg, dh, di, bq, dj, dk, dl int32
	var br, dm, Y, dn, do, bs, bt, bu, t, j, aw, dp, dq, dr, ds, dt int32
	var Z, u, f, du, dv, dw, bv, dx, O, aa, dy, bw, dz, bx, dA, dB int32
	var by, ab, dC, dD, v, dE, bz, dF, dG, dH, dI, dJ, ax, dK, dL, dM int32
	var ac, P, ay, dN, dO, dP, dQ, dR, dS, dT, az, dU, bA, dV, dW, w int32
	var dX, dY, bB, dZ, d0, d1, d2, bC, bD, d3, d4, d5, d6, d7, d8, aA int32
	var d9, ea, eb, aB, ec, ad, ed, ee, bE, ef, eg, D, eh, bF, ei, ej int32
	var ek, el, em, aC, en, eo, ep, Q, A, ae, eq, er, es, et, eu, ev int32
	var ew, aD, ex, bG, ey, ez, bH, aE, eA, bI, eB, eC, af, eD, aF, eE int32
	var eF, aG, eG, aH, eH, bJ, bK, bL, bM, eI, eJ, eK, eL, eM, eN, aI int32
	var eO, eP, eQ, eR, eS, eT, ag, bN, eU, eV, eW, bO, B, eX, eY, ah int32
	var eZ, ai, bP, aJ, aK, e0, e1, aj, ak, e2, bQ, bR, bS, bT, aL, bU int32
	var e3, e4, e5, aM, al, aN, aO, aP, aQ, e6, c, e7, k, l, n, o int32
	var p, q, e8, e9, fa, fb, fc, fd, x, fe, ff, fg int32
	var fh, R int64
	y = 0
	bV = m.G1
	if bV == 2 {
		goto m
	}
	h = l0
	d = l1
	aR = y
	aS = y
	aT = y
	aU = y
	aV = y
	aW = y
	aX = y
n:
	b9 = m.G1
	if b9 == 2 {
		goto o
	}
	g = y
p:
	cg = m.G1
	if cg == 0 {
		goto q
	}
	am = aR
	i = aS
	a0 = aT
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	a3 = am
	a4 = i
	a5 = aU
	a6 = aV
	I = aX
t:
	a7 = a3
	E = a4
	J = a0
	a8 = a5
	K = a6
	a9 = aW
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto v
	}
	L = a7
	S = a8
	s = a9
w:
	cp = m.G1
	if cp == 0 {
		goto x
	}
	U = L
	F = E
	as = J
	N = S
	C = K
y:
	cG = m.G1
	be = 0
	if base.B2i32(cG == be)|base.B2i32(g == be) != 0 {
		goto z
	}
	G = as
A:
	cJ = m.G1
	if cJ == 0 {
		goto B
	}
	V = U
C:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	cN = m.G1
	if cN == 0 {
		goto F
	}
	W = V
G:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
	Y = W
I:
	dn = m.G1
	if dn == 0 {
		goto J
	}
K:
	do = m.G1
	if do == 0 {
		goto L
	}
	bs = N
M:
	bt = Y
	bu = F
	t = G
	j = bs
	aw = s
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = m.G1
	if dp == 0 {
		goto O
	}
	Z = bt
	u = bu
	f = t
P:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	bv = Z
R:
	dx = m.G1
	if dx == 0 {
		goto S
	}
	O = bv
	aa = aw
T:
	dy = m.G1
	if aa != 0 {
		goto U
	}
	bw = 1
V:
	if bw != 0 {
		goto W
	}
	ab = O
X:
	dC = m.G1
	if dC == 0 {
		goto Y
	}
	v = aa
Z:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	ad = ab
ab:
	ed = m.G1
	if ed == 0 {
		goto ac
	}
ad:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 6) != 0 {
		goto ae
	}
	D = ad
af:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
ah:
	eS = m.G1
	eT = m.G1
	if eT != 0 {
		goto ai
	}
	ag = base.B2i32(j == 0)
aj:
	if ag != 0 {
		goto ak
	}
	bN = 1
al:
	if bN != 0 {
		goto am
	}
	B = D
an:
	eX = m.G1
	if eX == 0 {
		goto ao
	}
	ah = ag
ap:
	eZ = m.G1
	if eZ == 0 {
		goto aq
	}
	aJ = ah
	aK = j
ar:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(g == 9) != 0 {
		goto as
	}
at:
	aj = aJ
	ak = aK
e:
	e2 = m.G1
	if f != 0 {
		goto au
	}
	bQ = 1
av:
	if bQ == 0 {
		bt = B
		bu = aj
		t = f
		j = ak
		aw = v
		goto N
	}
	bR = B
	bS = aj
	bT = f
	aL = ak
	bU = v
aw:
	e3 = m.G1
	if e3 == 0 {
		goto ax
	}
	aM = bR
	al = bS
	aN = bT
	aO = aL
	aP = C
	aQ = bU
f:
	e6 = m.G1
	if e6 == 0 {
		goto ay
	}
	c = al
a:
	e7 = m.G1
	if e7 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 36
	bZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = b0
	d = b8
	aR = b1
	aS = b2
	aT = b3
	aU = b4
	aV = b5
	aW = b6
	aX = b7
	goto n
b:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = q
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = I
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 36
	m.StepsLeft = b
	return 0
o:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	g = cf
	goto p
q:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = base.B2i32(aZ&8 == aY)
	i = aY
	a0 = aZ
	goto r
s:
	if am != 0 {
		c = i
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(a1)))
	if ci != 1 {
		c = i
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cj != 0 {
		c = i
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ck != 0 {
		c = i
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cl != 0 {
		c = i
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if a2 != 0 {
		c = i
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cm != 169 {
		c = i
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cn = base.B2i32(ao == 0)
	if ao == 0 {
		c = i
		goto a
	}
	a3 = cn
	a4 = 0
	a5 = a2
	a6 = ao
	I = an
	goto t
v:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(E+K))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[30]))))
	L = ba
	S = bb
	s = base.B2i32(ba != bb)
	goto w
x:
	if s == 0 {
		goto aA
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[31]))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[31]))))
	cr = base.B2i32(ap == bc)
	if ap == bc {
		aM = cr
		al = E
		aN = J
		aO = ap
		aP = K
		aQ = s
		goto f
	}
	m.StepsLeft = b
	return 0
aB:
	e = 0
	cs = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if cs != 0 {
		c = e
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(T)))
	if ct != 1 {
		c = e
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(I)+7)))
	if cu&1 != 0 {
		c = e
		goto a
	}
	if J&536870912 != 0 {
		c = e
		goto a
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(T)+21)))
	if cv&4 == 0 {
		c = e
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(T)+52))
	aq = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aq)+44))
	if cx == 0 {
		c = e
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+7)))
	if cy&4 != 0 {
		c = e
		goto a
	}
	z = aq
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cz != 136 {
		goto aD
	}
aE:
	cB = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if cB != 0 {
		c = e
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if cC != 0 {
		c = e
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(z)+60))
	if cD != 0 {
		c = e
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	bd = cE & 9
	if bd != 0 {
		c = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if ar != 0 {
		z = ar
		goto aC
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	U = T + 8
	F = e
	as = ar
	N = bd
	C = cF
	goto y
aA:
	cq = base.B2i32(L == 0)
	if L == 0 {
		goto aB
	}
	aM = cq
	al = E
	aN = J
	aO = S
	aP = K
	aQ = s
	goto f
aD:
	cA = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if cA != 0 {
		c = e
		goto a
	}
	goto aE
z:
	m.StepsLeft = b - 1
	cH = Fn3216(m, C, U)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		k = U
		l = F
		n = as
		o = N
		p = s
		q = 0
		goto b
	}
	G = cH
	goto A
B:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	V = cK
	goto C
D:
	m.StepsLeft = b - 1
	Fn2882(m, C, V)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cM = m.G1
	if cM == bf {
		k = V
		l = F
		n = G
		o = N
		p = s
		q = bf
		goto b
	}
	goto E
F:
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	W = cO
	goto G
H:
	bg = 0
	cQ = m.G1
	if cQ == 2 {
		goto aF
	}
	H = W
	R = 56
aG:
	cW = m.G1
	if cW == 2 {
		goto aH
	}
	at = bg
aI:
	c3 = m.G1
	c4 = m.G1
	if c4 != 0 {
		goto aJ
	}
	bi = base.B2i32(H == 0)
aK:
	if bi != 0 {
		goto aL
	}
	bj = 1
aM:
	if bj != 0 {
		goto aN
	}
	av = H
aO:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(at == 1) != 0 {
		goto aP
	}
	bm = av
aQ:
	X = bm
aR:
	dc = m.G1
	if dc == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dm = m.G1
	if dm == 1 {
		k = W
		l = F
		n = G
		o = N
		p = s
		q = 2
		goto b
	}
	Y = br
	goto I
aF:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(bh)))
	fh = *(*int64)(unsafe.Add(a, uint32(bh)+4))
	H = cV
	R = fh
	goto aG
h:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bp
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bo
	*(*int64)(unsafe.Add(a, uint32(bq)+4)) = R
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	br = 0
	goto g
aH:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	at = c2
	goto aI
aJ:
	bi = bg
	goto aK
aL:
	bj = c3
	goto aM
aN:
	c5 = m.G1
	bk = 0
	if base.B2i32(c5 == bk)|base.B2i32(at == bk) != 0 {
		goto aT
	}
	au = H
aU:
	c8 = m.G1
	if c8 == 0 {
		X = au
		goto aR
	}
	av = au
	goto aO
aT:
	m.StepsLeft = b - 1
	c6 = Fn2318(m, H, R)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		bo = H
		bp = 0
		goto h
	}
	au = c6
	goto aU
aP:
	m.StepsLeft = b - 1
	da = Fn2302(m, R)
	a = m.M
	b = m.StepsLeft
	bl = 1
	db = m.G1
	if db == bl {
		bo = av
		bp = bl
		goto h
	}
	bm = da
	goto aQ
aS:
	if X == 0 {
		goto i
	}
	bn = base.I32_wrap_i64(R)
	if bn == 0 {
		goto i
	}
	base.MemoryFill(m, X, int32(0), bn)
i:
	br = X
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	goto K
L:
	if G != 0 {
		bs = 0
		goto M
	}
	bR = Y
	bS = F
	bT = G
	aL = 0
	bU = s
	goto aw
O:
	dq = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(t)+44))
	*(*int64)(unsafe.Add(a, uint32(t)+44)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ds&-265 | 8
	dt = *(*int32)(unsafe.Add(a, uint32(t)+20))
	Z = dt
	u = t
	f = dr
	goto P
Q:
	m.StepsLeft = b - 1
	dv = Fn3150(m, h, 1494, Z)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		k = Z
		l = u
		n = f
		o = j
		p = aw
		q = 3
		goto b
	}
	bv = dv
	goto R
S:
	O = I
	aa = base.B2i32(f == 0)
	goto T
U:
	bw = dy
	goto V
W:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(g == 4) != 0 {
		goto aV
	}
	by = O
aW:
	ab = by
	goto X
aV:
	bx = 0
	m.StepsLeft = b - 1
	dA = Fn3121(m, C, O, bx, bx)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		k = O
		l = u
		n = f
		o = j
		p = aa
		q = 4
		goto b
	}
	by = dA
	goto aW
Y:
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	v = dD
	goto Z
aa:
	bz = 0
	dF = m.G1
	if dF == 2 {
		goto aX
	}
	ac = v
	P = ab
	ay = bz
aY:
	dN = m.G1
	if dN == 2 {
		goto aZ
	}
	az = bz
a0:
	dU = m.G1
	bA = 0
	if base.B2i32(dU == bA)|base.B2i32(az == bA) != 0 {
		goto a1
	}
	w = ay
a2:
	dX = m.G1
	if dX == 0 {
		goto a3
	}
a4:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(az == 1) != 0 {
		goto a5
	}
a6:
	d0 = m.G1
	if d0 == 0 {
		goto a7
	}
a8:
	d1 = m.G1
	if d1 == 0 {
		goto a9
	}
j:
	d2 = m.G1
	if d2 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ec = m.G1
	if ec == 1 {
		k = ab
		l = u
		n = f
		o = j
		p = v
		q = 5
		goto b
	}
	ad = aB
	goto ab
aX:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 12
	dJ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(ax)))
	dL = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ac = dK
	P = dM
	ay = dL
	goto aY
k:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bD
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ac
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bC
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 12
	aB = 0
	goto d
aZ:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	az = dT
	goto a0
a1:
	m.StepsLeft = b - 1
	dV = Fn2318(m, ac, 72)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bC = ay
		bD = 0
		goto k
	}
	w = dV
	goto a2
a3:
	if w != 0 {
		goto a8
	}
	if P == 0 {
		goto j
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn2291(m, ac, P)
	a = m.M
	b = m.StepsLeft
	bB = 1
	dZ = m.G1
	if dZ == bB {
		bC = w
		bD = bB
		goto k
	}
	goto a6
a7:
	aB = w
	goto d
a9:
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = P
	goto j
ba:
	aB = w
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ad
	goto ad
ae:
	bE = 0
	m.StepsLeft = b - 1
	ef = Fn3008(m, h, 139, bE, bE)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		k = ad
		l = u
		n = f
		o = j
		p = v
		q = 6
		goto b
	}
	D = ef
	goto af
ag:
	bF = 0
	ei = m.G1
	if ei == 2 {
		goto bb
	}
	Q = h
	A = D
	ae = u
bc:
	eq = m.G1
	if eq == 2 {
		goto bd
	}
	aD = bF
be:
	ex = m.G1
	if ex != 0 {
		goto bf
	}
	bG = base.B2i32(A == 0)
bg:
	ey = m.G1
	if ey == 0 {
		goto bh
	}
	aE = ae
bi:
	eA = m.G1
	bI = 0
	if base.B2i32(eA == bI)|base.B2i32(aD == bI) != 0 {
		goto bj
	}
bk:
	eC = m.G1
	if eC == 0 {
		goto c
	}
	af = aE
bl:
	eD = m.G1
	if eD != 0 {
		goto bm
	}
	aF = base.B2i32(af == 0)
bn:
	eE = m.G1
	if eE == 0 {
		goto bo
	}
	aG = Q
bp:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(aD == 1) != 0 {
		goto bq
	}
c:
	eR = m.G1
	if eR == 1 {
		k = D
		l = u
		n = f
		o = j
		p = v
		q = 7
		goto b
	}
	goto ah
bb:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 12
	em = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(aC)))
	eo = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	Q = en
	A = eo
	ae = ep
	goto bc
l:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bM
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bL
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 12
	goto c
bd:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	aD = ew
	goto be
bf:
	bG = bF
	goto bg
bh:
	if bG != 0 {
		af = ae
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = ae
	ez = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bH = ez | 4198400
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bH
	aE = bH
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn3057(m, Q, A)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bJ = Q
		bK = A
		bL = aE
		bM = 0
		goto l
	}
	goto bk
bm:
	aF = A
	goto bn
bo:
	if aF != 0 {
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(Q)))
	aG = eF
	goto bp
bq:
	aH = 1
	m.StepsLeft = b - 1
	Fn2883(m, aG, af, aH)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == aH {
		bJ = aG
		bK = aF
		bL = af
		bM = aH
		goto l
	}
	goto c
ai:
	ag = u
	goto aj
ak:
	bN = eS
	goto al
am:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(g == 8) != 0 {
		goto br
	}
	bO = D
bs:
	B = bO
	goto an
br:
	m.StepsLeft = b - 1
	eV = Fn3008(m, h, 107, D, j)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		k = D
		l = ag
		n = f
		o = j
		p = v
		q = 8
		goto b
	}
	bO = eV
	goto bs
ao:
	eY = *(*int32)(unsafe.Add(a, uint32(h)+40))
	ah = eY
	goto ap
aq:
	if ah == 0 {
		goto bt
	}
	ai = 0
	bP = base.B2i32(B == ai)
	if B == ai {
		aj = bP
		ak = ai
		goto e
	}
	aJ = bP
	aK = ai
	goto ar
bt:
	aj = ah
	ak = B
	goto e
as:
	m.StepsLeft = b - 1
	Fn2291(m, C, B)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		k = B
		l = aJ
		n = f
		o = aK
		p = v
		q = 9
		goto b
	}
	goto at
au:
	bQ = e2
	goto av
ax:
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(e4)+8)) = aL
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e5 & -9
	c = 1
	goto a
ay:
	a7 = aM
	E = al + 1
	J = aN
	a8 = aO
	K = aP
	a9 = aQ
	goto u
az:
	m.StepsLeft = b
	return c
}
func Fn3197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a9, ba, bb, bc, bd, c, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, t, R, C, ae, D, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, bv, bw, bx, by, bz, bA, bB int32
	var A, bC, bD, aC, aD, af, n, aE, bE, aF, bF, aG, bG, aH, S, aI int32
	var aJ, aK, e, aL, B, ag, ah, ai, aj, ak, g, aM, E, aN, al, F int32
	var i, bH, bI, T, U, bJ, G, aO, aP, aQ, bK, V, u, v, H, bL int32
	var aR, bM, aS, aT, bN, bO, aU, bP, W, bQ, aV, w, X, j, am, x int32
	var o, bR, Y, bS, bT, Z, bU, aa, bV, bW, aW, bX, aX, bY, aY, aZ int32
	var a0, a1, bZ, I, b0, b1, b2, a2, b3, J, an, b4, h, b5, b6, b7 int32
	var k, b8, b9, ca, cb, cc, a3, y, cd, ce, ab, cf, cg, ch, a4, ci int32
	var ac, K, cj, a5, ck, cl, cm, a6, cn, ao, co, a7, z, ad, a8, p int32
	var q, r, s, l, cp, ap, cq, cr, L, N, O, P, Q, cs, ct, cu int32
	var cv, cw, cx, d, cy, cz, cA int32
	f = 0
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	t = l0
	R = l1
	C = l2
	ae = l3
	D = l4
	aq = f
	ar = f
	as = f
	at = f
	au = f
	av = f
	aw = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
h:
	bv = m.G1
	if bv == 2 {
		goto i
	}
	A = f
j:
	bC = m.G1
	if bC == 0 {
		goto k
	}
	af = ar
	n = au
	aE = aw
l:
	bE = m.G1
	if bE == 0 {
		goto m
	}
	aI = R
	aJ = D
	aK = aq
	e = af
	aL = as
	B = av
	ag = ax
	ah = ay
	ai = az
	aj = aA
	ak = aB
n:
	g = aI
	aM = ae
	E = aJ
	aN = aK
	al = aL
	F = at
	i = aE
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = m.G1
	if bH == 0 {
		goto p
	}
	T = aM
	U = aN
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	V = T
	u = U
	v = al
	H = F
s:
	bL = m.G1
	if H != 0 {
		goto t
	}
	aR = 1
u:
	if aR != 0 {
		goto v
	}
	W = V
w:
	bQ = m.G1
	if bQ == 0 {
		goto x
	}
	j = W
	am = u
	x = v
	o = H
d:
	bR = m.G1
	if bR != 0 {
		goto y
	}
	Y = base.B2i32(ah == 0)
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	Z = Y
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	aa = Z
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(A == 1) != 0 {
		goto E
	}
	aX = aa
F:
	bY = m.G1
	if bY == 0 {
		goto G
	}
	a0 = aX
H:
	a1 = a0
I:
	bZ = m.G1
	if bZ != 0 {
		goto J
	}
	I = g + C
K:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(A == 2) != 0 {
		goto L
	}
	a2 = j
M:
	b3 = m.G1
	if b3 == 0 {
		p = g
		q = I
		r = x
		s = o
		l = i
		goto a
	}
	J = a2
	an = I
e:
	b4 = m.G1
	if b4 != 0 {
		goto N
	}
	h = g + C
O:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(A == 3) != 0 {
		goto P
	}
	k = x
Q:
	b8 = m.G1
	if b8 == 0 {
		goto R
	}
	ac = J
	K = o
S:
	cj = m.G1
	if K != 0 {
		goto T
	}
	a5 = 1
U:
	if a5 != 0 {
		goto V
	}
	ao = ac
W:
	co = m.G1
	if co == 0 {
		goto X
	}
	a8 = K
Y:
	p = g
	q = h
	r = k
	s = a8
	l = i
a:
	cp = m.G1
	if cp == 0 {
		goto Z
	}
f:
	cr = m.G1
	if cr == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b
	return
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 68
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
	bo = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	br = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = be
	R = bu
	C = bf
	ae = bg
	D = bh
	aq = bi
	ar = bj
	as = bk
	at = bl
	au = bm
	av = bn
	aw = bo
	ax = bp
	ay = bq
	az = br
	aA = bs
	aB = bt
	goto h
b:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = Q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ak
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 68
	m.StepsLeft = b
	return
i:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	A = bB
	goto j
k:
	bD = m.G0
	aC = bD - 32
	m.G0 = aC
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	af = base.B2i32(aD <= 0)
	n = aC
	aE = aD
	goto l
m:
	if af != 0 {
		goto f
	}
	aF = D & 1
	bF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aG = D & 253
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+27)))
	aH = bG & 128
	if aH != 0 {
		goto ac
	}
	S = aG
ad:
	aI = 0
	aJ = R + 20
	aK = aG
	e = bF
	aL = aH
	B = 82 - aF
	ag = aF
	ah = S & 2
	ai = S & 8
	aj = S & 4
	ak = ae - 1
	goto n
ac:
	S = D
	goto ad
p:
	bI = *(*int32)(unsafe.Add(a, uint32(E-12)))
	T = bI
	U = base.B2i32(aj == 0)
	goto q
r:
	if U != 0 {
		j = T
		am = U
		x = al
		o = F
		goto d
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	aO = base.B2i32(G == 0)
	if G == 0 {
		j = T
		am = G
		x = aO
		o = F
		goto d
	}
	if ai == 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(e)+108))
		bK = *(*int32)(unsafe.Add(a, uint32(e)+112))
		V = aQ
		u = G + ak
		v = g + C
		H = base.B2i32(aQ < bK)
		goto s
	}
	aP = 1
	p = g - aP
	q = G
	r = aO
	s = F
	l = i - aP
	goto a
t:
	aR = bL
	goto u
v:
	bM = m.G1
	aS = 0
	if base.B2i32(bM == aS)|base.B2i32(A == aS) != 0 {
		goto ae
	}
	aU = V
af:
	bP = m.G1
	if bP == 0 {
		p = g
		q = u
		r = v
		s = H
		l = i
		goto a
	}
	W = aU
	goto w
ae:
	aT = 0
	m.StepsLeft = b - 1
	bN = Fn2533(m, e, B, u, v, aT)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		L = V
		N = u
		O = v
		P = H
		Q = aT
		goto b
	}
	aU = bN
	goto af
x:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = W + 1
	aV = *(*int32)(unsafe.Add(a, uint32(e)+104))
	w = aV + W*20
	X = 0
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(X)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(X)
	p = g
	q = u
	r = v
	s = aV
	l = i
	goto a
y:
	Y = am
	goto z
A:
	if Y != 0 {
		J = j
		an = Y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1462
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1463
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	bT = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+24)) = uint16(bT)
	Z = base.B2i32(j == 0)
	goto B
C:
	if Z != 0 {
		a1 = Z
		goto I
	}
	aa = n + 4
	goto D
E:
	m.StepsLeft = b - 1
	bW = Fn2517(m, aa, j)
	a = m.M
	b = m.StepsLeft
	aW = 1
	bX = m.G1
	if bX == aW {
		L = j
		N = aa
		O = x
		P = o
		Q = aW
		goto b
	}
	aX = bW
	goto F
G:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(n)+24)))
	aZ = base.B2i32(aY == 0)
	if aY == 0 {
		J = j
		an = aZ
		goto e
	}
	a0 = aZ
	goto H
J:
	I = a1
	goto K
L:
	m.StepsLeft = b - 1
	b1 = Fn3325(m, t, j, I)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		L = j
		N = I
		O = x
		P = o
		Q = 2
		goto b
	}
	a2 = b1
	goto M
N:
	h = an
	goto O
P:
	m.StepsLeft = b - 1
	b6 = Fn3267(m, t, J, h)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		L = J
		N = h
		O = x
		P = o
		Q = 3
		goto b
	}
	k = b6
	goto Q
R:
	if h == k {
		p = g
		q = h
		r = k
		s = o
		l = i
		goto a
	}
	if ag == 0 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+83)))
	if ca == 0 {
		goto ag
	}
	y = 28492984
ah:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cd != 81 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ab = ce + 1
	cf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ab+cf != k {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cg+ab != h {
		goto c
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	if ch == 0 {
		*(*int32)(unsafe.Add(a, uint32(y)+12)) = ab
		p = g
		q = h
		r = k
		s = ab
		l = i
		goto a
	}
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+112))
	ac = a4
	K = base.B2i32(a4 < ci)
	goto S
ag:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+104))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+108))
	a3 = 20
	y = cb + cc*a3 - a3
	goto ah
T:
	a5 = cj
	goto U
V:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(A == 4) != 0 {
		goto ai
	}
	a6 = ac
aj:
	cn = m.G1
	if cn == 0 {
		p = g
		q = h
		r = k
		s = K
		l = i
		goto a
	}
	ao = a6
	goto W
ai:
	m.StepsLeft = b - 1
	cl = Fn2533(m, e, B, k, h, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		L = ac
		N = h
		O = k
		P = K
		Q = 4
		goto b
	}
	a6 = cl
	goto aj
X:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = ao + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	z = a7 + ao*20
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(ad)
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(ad)
	a8 = a7
	goto Y
Z:
	ap = p + 1
	cq = base.B2i32(ap < l)
	if ap < l {
		g = ap
		aM = cq
		E = E + 16
		aN = q
		al = r
		F = s
		i = l
		goto o
	}
	goto f
aa:
	m.G0 = n + 32
	goto ab
}
func Fn3219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var q, aF, aG, aH, aI, aJ, h, aK, aL, aM, aN, aO, aP, aQ, r, e int32
	var f, g, J, K, L, aR, aS, aT, aU, aV, aW, aX, y, aY, aZ, N int32
	var O, P, a0, Q, z, n, s, a1, u, a2, a3, R, a4, a5, a6, S int32
	var a7, o, A, a8, a9, ba, bb, bc, T, bd, v, be, bf, U, w, B int32
	var bg, i, l, bh, C, V, j, W, p, X, D, Y, b, Z, c, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, bi, at, au, E, av, aw, x, bj, ax, ay, az, bk, bl, bm int32
	var bn, bo, bp, k, bq, br, bs int32
	var aA, bt, bu, F, G, aB, aC, H, t, I, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, aD, aE int64
	q = 0
	aA = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	r = l0
	e = l1
	f = l2
	g = l3
	J = q
	K = q
	F = aA
	L = q
	G = aA
f:
	aR = m.G1
	if aR == 2 {
		goto g
	}
	y = q
h:
	aY = m.G1
	if aY == 0 {
		goto i
	}
	Q = q
	z = J
	n = K
	s = L
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	u = z
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
n:
	a3 = m.G1
	R = 0
	if base.B2i32(a3 == R)|base.B2i32(y == R) != 0 {
		goto o
	}
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
	o = r
	A = u
	t = F
	I = G
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
v:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(y == 1) != 0 {
		goto w
	}
	v = e
x:
	be = m.G1
	if be == 0 {
		goto y
	}
	U = n
z:
	w = v
	B = U
c:
	bg = m.G1
	if bg == 0 {
		goto A
	}
B:
	i = w
	l = B
C:
	bh = m.G1
	if bh == 0 {
		goto D
	}
E:
	x = i
a:
	bj = m.G1
	if bj == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 44
	aJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bt = *(*int64)(unsafe.Add(a, uint32(h)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bu = *(*int64)(unsafe.Add(a, uint32(h)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = aK
	e = aQ
	f = aL
	g = aM
	J = aN
	K = aO
	F = bt
	L = aP
	G = bu
	goto f
d:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = az
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = aE
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 44
	m.StepsLeft = d
	return 0
g:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	y = aX
	goto h
i:
	aZ = m.G0
	N = aZ - 16
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = O + f
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = P
	z = base.B2i32(uint32(P) <= uint32(a0))
	n = O
	s = N
	goto j
k:
	if z != 0 {
		i = e
		l = n
		goto C
	}
	u = base.B2i32(Q < 200)
	goto l
m:
	if u != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 200
	goto n
o:
	m.StepsLeft = d - 1
	Fn2362(m, r, 25297052, s)
	a = m.M
	d = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		ax = r
		ay = u
		aD = F
		aE = G
		az = 0
		goto d
	}
	goto p
q:
	x = 0
	goto a
s:
	aB = base.I64_extend_i32_s(f) + base.I64_extend_i32_s(n)<<1
	aC = 200
	if aB < aC {
		goto G
	}
	H = aC
H:
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)+380))
	o = S
	A = base.B2i32(uint32(a7) <= uint32(e))
	t = H*48 | 8
	I = H
	goto t
G:
	H = aB
	goto H
u:
	if A != 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+372))
	if uint32(a9) <= uint32(e) {
		goto I
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)+376))
	if uint32(e) < uint32(ba) {
		goto b
	}
	bv = int64(*(*uint16)(unsafe.Add(a, uint32(o)+334)))
	if uint64(t) <= uint64(bv) {
		w = e
		B = n
		goto c
	}
b:
	goto v
I:
	if 129 <= uint64(t) {
		goto b
	}
	w = e
	B = n
	goto c
w:
	m.StepsLeft = d - 1
	bc = Fn2319(m, o, e, t)
	a = m.M
	d = m.StepsLeft
	T = 1
	bd = m.G1
	if bd == T {
		ax = o
		ay = A
		aD = t
		aE = I
		az = T
		goto d
	}
	v = bc
	goto x
y:
	if v != 0 {
		bf = *(*int32)(unsafe.Add(a, uint32(v)))
		U = bf
		goto z
	}
	x = 0
	goto a
A:
	*(*uint32)(unsafe.Add(a, uint32(w)+4)) = uint32(I)
	goto B
D:
	if g < l {
		goto J
	}
	at = l
K:
	*(*int32)(unsafe.Add(a, uint32(i))) = at + f
	au = f * 48
	if au != 0 {
		goto L
	}
M:
	if f <= 0 {
		x = i
		goto a
	}
	E = i + g*48 + 24
	av = g
N:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = -1
	aw = av + 1
	if aw < f+g {
		E = E + 48
		av = aw
		goto N
	}
	goto E
J:
	C = (l - g) & 3
	if C != 0 {
		goto O
	}
	D = l
P:
	if uint32(g-l) <= 4294967292 {
		goto Q
	}
R:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	at = bi
	goto K
O:
	V = 48
	j = i + l*V - 40
	W = C
S:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	p = j + f*V
	bw = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(p))) = bB
	X = W - 1
	if X != 0 {
		j = j - 48
		W = X
		goto S
	}
	D = l - C
	goto P
Q:
	Y = 48
	b = i + D*Y - 184
	Z = D
T:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c = b + f*Y
	aa = 184
	bC = *(*int64)(unsafe.Add(a, uint32(b+aa)))
	*(*int64)(unsafe.Add(a, uint32(c+aa))) = bC
	ab = 176
	bD = *(*int64)(unsafe.Add(a, uint32(b+ab)))
	*(*int64)(unsafe.Add(a, uint32(c+ab))) = bD
	ac = 168
	bE = *(*int64)(unsafe.Add(a, uint32(b+ac)))
	*(*int64)(unsafe.Add(a, uint32(c+ac))) = bE
	ad = 160
	bF = *(*int64)(unsafe.Add(a, uint32(b+ad)))
	*(*int64)(unsafe.Add(a, uint32(c+ad))) = bF
	ae = 152
	bG = *(*int64)(unsafe.Add(a, uint32(b+ae)))
	*(*int64)(unsafe.Add(a, uint32(c+ae))) = bG
	af = 144
	bH = *(*int64)(unsafe.Add(a, uint32(b+af)))
	*(*int64)(unsafe.Add(a, uint32(c+af))) = bH
	ag = 96
	bI = *(*int64)(unsafe.Add(a, uint32(b+ag)))
	*(*int64)(unsafe.Add(a, uint32(c+ag))) = bI
	ah = 104
	bJ = *(*int64)(unsafe.Add(a, uint32(b+ah)))
	*(*int64)(unsafe.Add(a, uint32(c+ah))) = bJ
	ai = 112
	bK = *(*int64)(unsafe.Add(a, uint32(b+ai)))
	*(*int64)(unsafe.Add(a, uint32(c+ai))) = bK
	aj = 120
	bL = *(*int64)(unsafe.Add(a, uint32(b+aj)))
	*(*int64)(unsafe.Add(a, uint32(c+aj))) = bL
	ak = 128
	bM = *(*int64)(unsafe.Add(a, uint32(b+ak)))
	*(*int64)(unsafe.Add(a, uint32(c+ak))) = bM
	al = 136
	bN = *(*int64)(unsafe.Add(a, uint32(b+al)))
	*(*int64)(unsafe.Add(a, uint32(c+al))) = bN
	am = 88
	bO = *(*int64)(unsafe.Add(a, uint32(b+am)))
	*(*int64)(unsafe.Add(a, uint32(c+am))) = bO
	an = 80
	bP = *(*int64)(unsafe.Add(a, uint32(b+an)))
	*(*int64)(unsafe.Add(a, uint32(c+an))) = bP
	ao = 72
	bQ = *(*int64)(unsafe.Add(a, uint32(b+ao)))
	*(*int64)(unsafe.Add(a, uint32(c+ao))) = bQ
	ap = -64
	bR = *(*int64)(unsafe.Add(a, uint32(b-ap)))
	*(*int64)(unsafe.Add(a, uint32(c-ap))) = bR
	aq = 56
	bS = *(*int64)(unsafe.Add(a, uint32(b+aq)))
	*(*int64)(unsafe.Add(a, uint32(c+aq))) = bS
	ar = 48
	bT = *(*int64)(unsafe.Add(a, uint32(b+ar)))
	*(*int64)(unsafe.Add(a, uint32(c+ar))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bZ
	as = Z - 4
	if g < as {
		b = b - 192
		Z = as
		goto T
	}
	goto R
L:
	base.MemoryFill(m, g*48+i+8, int32(0), au)
	goto M
F:
	m.G0 = s + 16
	m.StepsLeft = d
	return x
}
func Fn3314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, a6, a7, a8, a9, ba, g, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, d, e, f, n, as, ac, J, at, B, ad, bl, bm, bn, bo, bp int32
	var bq, br, j, bs, au, bt, bu, K, L, bv, av, bw, aw, ax, bx, by int32
	var bz, bA, bB, bC, ay, N, b, ae, k, bD, az, bE, G, C, O, bF int32
	var aA, bG, bH, aB, bI, af, bJ, P, bK, aC, aD, bL, D, aE, aF, aG int32
	var ag, ah, h, H, bM, aH, Q, ai, bN, bO, A, bP, R, bQ, aI, aJ int32
	var aK, S, T, aj, bR, aL, bS, bT, aM, l, ak, o, bU, bV, p, bW int32
	var aN, bX, bY, bZ, b0, aO, aP, b1, b2, b3, b4, U, b5, aQ, b6, aR int32
	var aS, V, b7, aT, aU, b8, W, al, am, an, b9, aV, ca, cb, aW, cc int32
	var ao, E, F, X, Y, cd, ce, cf, aX, cg, Z, aY, aZ, ch, a0, ci int32
	var cj, ap, ck, aa, cl, cm, I, a1, ab, a2, cn, co, cp, cq, cr, a3 int32
	var aq, ar, cs, a4, ct, cu, cv, cw, cx, cy, a5, cz, cA, cB, q, r int32
	var s, t, u, v, w, x, y, cC, cD, cE, cF, cG, cH, i, cI, cJ int32
	var cK int32
	z = 0
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	d = l0
	e = l1
	f = l2
	n = l3
	as = z
	ac = z
	J = z
	at = z
	B = z
	ad = z
h:
	bl = m.G1
	if bl == 2 {
		goto i
	}
	j = z
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	K = as
	L = at
l:
	bv = m.G1
	if K != 0 {
		goto m
	}
	av = 1
n:
	if av != 0 {
		goto o
	}
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	N = K
	b = ac
	ae = L
	k = ad
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	G = N
	C = J
	O = ae
t:
	bF = m.G1
	if G != 0 {
		goto u
	}
	aA = 1
v:
	if aA != 0 {
		goto w
	}
	P = O
x:
	bK = m.G1
	if bK == 0 {
		goto y
	}
	aF = G
	aG = B
z:
	ag = aF
	ah = C
	h = P
	H = aG
d:
	bM = m.G1
	if bM == 0 {
		goto A
	}
	Q = ag
	ai = ah
B:
	bN = m.G1
	if bN == 0 {
		goto C
	}
	S = Q
	T = ai
	aj = H
D:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
	aM = S
F:
	l = T
	ak = aj
	o = aM
e:
	bU = m.G1
	if bU == 0 {
		goto G
	}
	p = ak
H:
	bW = m.G1
	if p != 0 {
		goto I
	}
	aN = 1
J:
	if aN != 0 {
		goto K
	}
L:
	bZ = m.G1
	b0 = m.G1
	if b0 != 0 {
		goto M
	}
	aO = base.B2i32(o == 0)
N:
	if aO != 0 {
		goto O
	}
	aP = 1
P:
	if aP != 0 {
		goto Q
	}
R:
	b3 = m.G1
	if b3 == 0 {
		goto S
	}
	U = o
T:
	b5 = m.G1
	if b5 == 0 {
		goto U
	}
	W = f
	al = U
	am = l
	an = p
V:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
	aW = e
X:
	cc = m.G1
	if cc == 0 {
		goto b
	}
	ao = aW
	E = W
	F = al
	X = am
	Y = an
f:
	cd = m.G1
	ce = m.G1
	if ce != 0 {
		goto Y
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(E)+5)))
	if cf < 66 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Z = aX
	aY = base.B2i32(aX < cg)
Z:
	if aY != 0 {
		goto aa
	}
	aZ = 1
ab:
	if aZ != 0 {
		goto ac
	}
	aa = Z
ad:
	cl = m.G1
	if cl == 0 {
		goto ae
	}
	a1 = F
af:
	ab = aa
	a2 = a1
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
	aq = ab
	ar = E
ai:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(j == 7) != 0 {
		goto aj
	}
b:
	cu = m.G1
	if cu == 0 {
		goto ak
	}
al:
	m.StepsLeft = c
	return
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 40
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bb
	e = bk
	f = bc
	n = bd
	as = be
	ac = bf
	J = bg
	at = bh
	B = bi
	ad = bj
	goto h
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = y
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = x
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 40
	m.StepsLeft = c
	return
i:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	j = br
	goto j
k:
	au = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+140))
	K = base.B2i32(au < bu)
	L = au
	goto l
m:
	av = bv
	goto n
o:
	bw = m.G1
	aw = 0
	if base.B2i32(bw == aw)|base.B2i32(j == aw) != 0 {
		goto am
	}
an:
	by = m.G1
	if by == 0 {
		goto ao
	}
	goto p
am:
	ax = 0
	m.StepsLeft = c - 1
	Fn2362(m, d, 25223561, ax)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		q = e
		r = f
		s = K
		t = ac
		u = J
		v = L
		w = B
		x = ad
		y = ax
		goto a
	}
	goto an
ao:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bz)+68)) = -1
	m.StepsLeft = c
	return
q:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = L + 1
	ay = *(*int32)(unsafe.Add(a, uint32(d)+56))
	N = base.B2i32(0 < ay)
	b = bC
	ae = ay
	k = bB
	goto r
s:
	if N != 0 {
		az = *(*int32)(unsafe.Add(a, uint32(b)+108))
		bE = *(*int32)(unsafe.Add(a, uint32(b)+112))
		G = base.B2i32(az < bE)
		C = ae - 1
		O = az
		goto t
	}
	ag = N
	ah = J
	h = 0
	H = B
	goto d
u:
	aA = bF
	goto v
w:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 1) != 0 {
		goto ap
	}
	af = O
aq:
	bJ = m.G1
	if bJ == 0 {
		ag = G
		ah = C
		h = af
		H = B
		goto d
	}
	P = af
	goto x
ap:
	m.StepsLeft = c - 1
	bH = Fn2533(m, b, 20, C, 0, n)
	a = m.M
	c = m.StepsLeft
	aB = 1
	bI = m.G1
	if bI == aB {
		q = e
		r = f
		s = G
		t = b
		u = C
		v = O
		w = B
		x = k
		y = aB
		goto a
	}
	af = bH
	goto aq
y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P + 1
	aC = 20
	aD = P * aC
	bL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	D = aD + bL
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = aC
	aF = D
	aG = aD
	goto z
A:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	Q = aH
	ai = base.B2i32(aH == 0)
	goto B
C:
	if ai != 0 {
		R = H
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if bO != 0 {
		R = H
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if A == 0 {
		R = A
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if Q <= bP {
		goto ar
	}
	R = A
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	l = bQ
	ak = R
	o = 0
	goto e
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(A+Q<<4-8)))
	if aK == aJ {
		l = aI
		ak = A
		o = aJ
		goto e
	}
	S = aK
	T = aI
	aj = A
	goto D
E:
	aL = 0
	m.StepsLeft = c - 1
	bS = Fn3121(m, T, S, aL, aL)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		q = e
		r = f
		s = S
		t = b
		u = T
		v = h
		w = aj
		x = k
		y = 2
		goto a
	}
	aM = bS
	goto F
G:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+83)))
	p = bV
	goto H
I:
	aN = bW
	goto J
K:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(j == 3) != 0 {
		goto as
	}
at:
	goto L
as:
	m.StepsLeft = c - 1
	Fn3098(m, d, o, n)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		q = e
		r = f
		s = o
		t = b
		u = l
		v = h
		w = p
		x = k
		y = 3
		goto a
	}
	goto at
M:
	aO = p
	goto N
O:
	aP = bZ
	goto P
Q:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(j == 4) != 0 {
		goto au
	}
av:
	goto R
au:
	m.StepsLeft = c - 1
	Fn2291(m, l, o)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		q = e
		r = f
		s = o
		t = b
		u = l
		v = h
		w = p
		x = k
		y = 4
		goto a
	}
	goto av
S:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	U = base.B2i32(b4&32 == 0)
	goto T
U:
	if U != 0 {
		ao = e
		E = f
		F = U
		X = l
		Y = p
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+30)))
	b6 = base.B2i32(aQ&1 == 0)
	if aQ&1 == 0 {
		ao = e
		E = f
		F = b6
		X = l
		Y = p
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if aS != 0 {
		goto aw
	}
	V = d
ax:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(V)+27)))
	aT = 2
	aU = b7 | aT
	*(*uint16)(unsafe.Add(a, uint32(V)+27)) = uint16(aU)
	b8 = base.I32_div_s(f-aR, int32(12))
	W = b8 + aT
	al = aR
	am = V
	an = aU
	goto V
aw:
	V = aS
	goto ax
W:
	aV = 1
	m.StepsLeft = c - 1
	ca = Fn3096(m, b, 96, n, aV, W, e, -5)
	a = m.M
	c = m.StepsLeft
	cb = m.G1
	if cb == aV {
		q = e
		r = W
		s = al
		t = b
		u = am
		v = h
		w = an
		x = k
		y = 5
		goto a
	}
	aW = ca
	goto X
Y:
	Z = ao
	aY = F
	goto Z
aa:
	aZ = cd
	goto ab
ac:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 6) != 0 {
		goto ay
	}
	ap = Z
az:
	ck = m.G1
	if ck == 0 {
		ab = ap
		a2 = F
		goto ag
	}
	aa = ap
	goto ad
ay:
	a0 = 1
	m.StepsLeft = c - 1
	ci = Fn2533(m, b, 97, n, a0, 0)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == a0 {
		q = Z
		r = E
		s = F
		t = b
		u = X
		v = h
		w = Y
		x = k
		y = 6
		goto a
	}
	ap = ci
	goto az
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa + 1
	cm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = cm + aa*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I))) = 97
	a1 = I
	goto af
ah:
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+83)))
	if cp != 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab < 0 {
		goto aA
	}
	a3 = ab
aB:
	aq = cq + a3*20
	ar = E + 5
	goto ai
aA:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a3 = cr - 1
	goto aB
aj:
	a4 = 1
	m.StepsLeft = c - 1
	Fn2521(m, b, aq, ar, a4)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == a4 {
		q = aq
		r = ar
		s = a2
		t = b
		u = X
		v = h
		w = Y
		x = k
		y = 7
		goto a
	}
	goto b
ak:
	if h != 0 {
		goto aC
	}
aD:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if k < cz {
		goto aE
	}
aF:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cB - 1
	goto al
aC:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cw = *(*int32)(unsafe.Add(a, uint32(b)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+83)))
	if cx != 0 {
		goto aG
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a5 = cy + h*20
aH:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = cv
	goto aD
aG:
	a5 = 28492984
	goto aH
aE:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(cA)+68)) = -1
	goto aF
}
func Fn3315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bs, bt, bu, bv, bw, h, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, f, ah, aA, aB, aC, aD, aE, aF, aG, aH, bH, bI, bJ, bK, bL int32
	var bM, bN, n, bO, bP, aI, aJ, aK, ai, aL, aj, i, bQ, bR, aM, z int32
	var o, A, c, B, ak, aN, N, bS, bT, O, bU, P, aO, aP, bV, bW int32
	var bX, g, Q, C, aQ, R, bY, aR, bZ, b0, D, E, S, b1, aS, b2 int32
	var aT, al, b3, b4, am, b5, T, b6, aU, aV, b7, F, aW, aX, aY, aZ int32
	var a0, b8, b9, a1, a2, a3, an, ao, k, ca, cb, U, cc, cd, a4, ce int32
	var d, cf, ap, cg, a5, V, e, G, ch, a6, ci, a7, cj, ck, aq, cl int32
	var W, cm, cn, H, a8, I, a9, co, cp, cq, X, cr, cs, ct, ba, Y int32
	var Z, cu, bb, cv, bc, aa, cw, bd, be, ab, q, cx, ac, cy, cz, cA int32
	var bf, cB, bg, cC, ar, cD, bh, J, r, p, cE, bi, cF, bj, cG, cH int32
	var as, cI, bk, cJ, bl, K, bm, bn, ad, ae, af, cK, cL, cM, bo, cN int32
	var cO, cP, bp, at, au, av, aw, ag, ax, ay, az, cQ, bq, L, cR, s int32
	var t, u, v, w, x, y, cS, cT, cU, cV, cW, cX, j, cY, cZ, c0 int32
	var br int64
	l = 0
	bs = m.G1
	if bs == 2 {
		goto e
	}
	f = l0
	ah = l1
	aA = l2
	aB = l
	aC = l
	aD = l
	aE = l
	aF = l
	aG = l
	aH = l
f:
	bH = m.G1
	if bH == 2 {
		goto g
	}
	n = l
h:
	bO = m.G1
	if bO == 0 {
		goto i
	}
	ai = aB
	aL = aC
	aj = aD
	i = aG
j:
	bQ = m.G1
	if bQ == 0 {
		goto k
	}
	aM = ai
l:
	z = ah
	o = aA
	A = aM
	c = aL
	B = aj
	ak = aE
	aN = aF
	N = aH
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = m.G1
	if bS == 0 {
		goto n
	}
	O = aN
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	g = z
	Q = A
	C = ak
	aQ = O
	R = N
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
	D = Q
	E = B
	S = aQ
s:
	b1 = m.G1
	if E != 0 {
		goto t
	}
	aS = 1
u:
	if aS != 0 {
		goto v
	}
	T = S
w:
	b6 = m.G1
	if b6 == 0 {
		goto x
	}
	aW = E
	aX = C
y:
	aY = aW
	aZ = aX
	a0 = T
z:
	b8 = m.G1
	if b8 == 0 {
		goto A
	}
	a2 = D
B:
	a3 = a2
	an = aY
	ao = aZ
	k = a0
C:
	ca = m.G1
	if ca == 0 {
		goto D
	}
	U = a3
E:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(n == 1) != 0 {
		goto F
	}
	d = an
G:
	cf = m.G1
	if cf == 0 {
		goto H
	}
	V = o
	e = U
	G = ao
I:
	ch = m.G1
	if G != 0 {
		goto J
	}
	a6 = 1
K:
	if a6 != 0 {
		goto L
	}
	W = V
M:
	cm = m.G1
	if cm == 0 {
		goto N
	}
	a8 = G
O:
	I = W
	a9 = a8
P:
	co = m.G1
	if co == 0 {
		goto Q
	}
	X = a9
R:
	cr = m.G1
	if cr == 0 {
		goto S
	}
	Y = I
	Z = X
T:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(n == 3) != 0 {
		goto U
	}
V:
	bc = Y
	aa = Z
W:
	cw = m.G1
	if cw == 0 {
		goto X
	}
	ab = bc
	q = c
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
	ac = ab
aa:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(n == 4) != 0 {
		goto ab
	}
	bf = ac
ac:
	cB = m.G1
	if cB == 0 {
		goto ad
	}
	J = bf
	r = e
	p = q
ae:
	cE = m.G1
	if J != 0 {
		goto af
	}
	bi = 1
ag:
	if bi != 0 {
		goto ah
	}
	bk = J
ai:
	cJ = m.G1
	if cJ == 0 {
		goto aj
	}
	bm = bk
	bn = p
ak:
	ad = bm
	ae = r
	af = bn
c:
	cK = m.G1
	if cK == 0 {
		goto al
	}
	at = g
	au = ad
	av = ae
	aw = af
	ag = d
	ax = aa
	ay = k
	az = R
d:
	cQ = m.G1
	if cQ == 0 {
		goto am
	}
an:
	L = ag
b:
	cR = m.G1
	if cR == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 40
	bw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	by = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = bx
	ah = bG
	aA = by
	aB = bz
	aC = bA
	aD = bB
	aE = bC
	aF = bD
	aG = bE
	aH = bF
	goto f
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = y
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = R
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 40
	m.StepsLeft = b
	return 0
g:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	n = bN
	goto h
i:
	bP = m.G0
	aI = bP - 32
	m.G0 = aI
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(f)+84))
	ai = base.B2i32(aK == aJ)
	aL = aK
	aj = aJ
	i = aI
	goto j
k:
	if ai != 0 {
		L = aj
		goto b
	}
	bR = int32(*(*int16)(unsafe.Add(a, uint32(ah)+32)))
	aM = bR
	goto l
n:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = base.B2i32(bT != A)
	goto o
p:
	if O != 0 {
		at = z
		au = o
		av = A
		aw = c
		ag = B
		ax = ak
		ay = O
		az = N
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+28))
	aP = base.B2i32(P != aO)
	if P != aO {
		at = z
		au = o
		av = A
		aw = c
		ag = B
		ax = P
		ay = aP
		az = N
		goto d
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = bX
	Q = bW
	C = P
	aQ = aP
	R = bV
	goto q
r:
	if Q != 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(g)+108))
		bZ = *(*int32)(unsafe.Add(a, uint32(g)+112))
		b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		D = b0
		E = base.B2i32(aR < bZ)
		S = aR
		goto s
	}
	a3 = Q
	an = B
	ao = C
	k = 0
	goto C
t:
	aS = b1
	goto u
v:
	b2 = m.G1
	aT = 0
	if base.B2i32(b2 == aT)|base.B2i32(n == aT) != 0 {
		goto ap
	}
	am = S
aq:
	b5 = m.G1
	if b5 == 0 {
		aY = E
		aZ = C
		a0 = am
		goto z
	}
	T = am
	goto w
ap:
	al = 0
	m.StepsLeft = b - 1
	b3 = Fn2533(m, g, 20, D, al, al)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		s = o
		t = D
		u = c
		v = E
		w = C
		x = S
		y = al
		goto a
	}
	am = b3
	goto aq
x:
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = T + 1
	aU = 20
	aV = T * aU
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	F = aV + b7
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
	aW = F
	aX = aV
	goto y
A:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	a1 = b9 & 65407
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(a1)
	a2 = a1
	goto B
D:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	U = cb
	goto E
F:
	m.StepsLeft = b - 1
	cd = Fn3267(m, f, U, o)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	ce = m.G1
	if ce == a4 {
		s = o
		t = U
		u = c
		v = an
		w = ao
		x = k
		y = a4
		goto a
	}
	d = cd
	goto G
H:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(ap)+112))
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)+108))
	V = a5
	e = ap
	G = base.B2i32(a5 < cg)
	goto I
J:
	a6 = ch
	goto K
L:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(n == 2) != 0 {
		goto ar
	}
	aq = V
as:
	cl = m.G1
	if cl == 0 {
		I = aq
		a9 = G
		goto P
	}
	W = aq
	goto M
ar:
	a7 = 1
	m.StepsLeft = b - 1
	cj = Fn2533(m, e, 97, d, a7, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == a7 {
		s = V
		t = e
		u = c
		v = d
		w = G
		x = k
		y = 2
		goto a
	}
	aq = cj
	goto as
N:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = W + 1
	cn = *(*int32)(unsafe.Add(a, uint32(e)+104))
	H = cn + W*20
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(H))) = 97
	a8 = H
	goto O
Q:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+83)))
	X = cq
	goto R
S:
	if X != 0 {
		bc = I
		aa = X
		goto W
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if I < 0 {
		goto at
	}
	ba = I
au:
	Y = cs + ba*20
	Z = c + 17
	goto T
at:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ba = ct - 1
	goto au
U:
	bb = 1
	m.StepsLeft = b - 1
	Fn2521(m, e, Y, Z, bb)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == bb {
		s = Y
		t = e
		u = c
		v = d
		w = Z
		x = k
		y = 3
		goto a
	}
	goto V
X:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = be
	br = 0
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = br
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1526
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	ab = base.B2i32(bd == be)
	q = bd
	goto Y
Z:
	if ab != 0 {
		ad = ab
		ae = e
		af = q
		goto c
	}
	ac = i + 4
	goto aa
ab:
	m.StepsLeft = b - 1
	cz = Fn2517(m, ac, q)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		s = ac
		t = e
		u = q
		v = d
		w = aa
		x = k
		y = 4
		goto a
	}
	bf = cz
	goto ac
ad:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(i)+24)))
	cC = base.B2i32(bg == 0)
	if bg == 0 {
		ad = cC
		ae = e
		af = q
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(ar)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(ar)+108))
	J = base.B2i32(bh < cD)
	r = bh
	p = ar
	goto ae
af:
	bi = cE
	goto ag
ah:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(n == 5) != 0 {
		goto av
	}
	as = J
aw:
	cI = m.G1
	if cI == 0 {
		ad = as
		ae = r
		af = p
		goto c
	}
	bk = as
	goto ai
av:
	bj = 0
	m.StepsLeft = b - 1
	cG = Fn2533(m, p, 184, d, bj, bj)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		s = J
		t = r
		u = p
		v = d
		w = aa
		x = k
		y = 5
		goto a
	}
	as = cG
	goto aw
aj:
	*(*int32)(unsafe.Add(a, uint32(p)+108)) = r + 1
	bl = *(*int32)(unsafe.Add(a, uint32(p)+104))
	K = bl + r*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(K))) = 184
	bm = bl
	bn = K
	goto ak
al:
	if k == 0 {
		L = d
		goto b
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	cM = cL&65407 | R&128
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(cM)
	bo = *(*int32)(unsafe.Add(a, uint32(g)+108))
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+83)))
	if cO == 0 {
		cP = *(*int32)(unsafe.Add(a, uint32(g)+104))
		bp = cP + k*20
		*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bo
		*(*int32)(unsafe.Add(a, uint32(bp)+12)) = d
		L = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = bo
	*(*int32)(unsafe.Add(a, _consts[33])) = d
	L = d
	goto b
am:
	bq = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if bq != 0 {
		z = at
		o = au
		A = av
		c = bq
		B = ag
		ak = ax
		aN = ay
		N = az
		goto m
	}
	goto an
ao:
	m.G0 = i + 32
	m.StepsLeft = b
	return L
}
func Fn3323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bq, br, bs, bt, bu, e, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, E, f, aw, ax, s, aj, ay, ak, aQ, aR, aS, aT, bH int32
	var bI, bJ, bK, bL, bM, bN, F, bO, bP, aU, bQ, al, v, g, w, bR int32
	var c, bS, aV, i, az, bT, aW, x, bU, t, K, aX, bV, bW, aA, aY int32
	var bX, y, z, A, am, an, ao, bY, aZ, bZ, b0, aB, b1, l, G, H int32
	var B, b2, b3, a0, b4, I, b5, a1, b6, ap, X, b7, a2, b8, a3, b9 int32
	var ca, aC, cb, aq, cc, a4, cd, Y, a5, a6, Z, a7, aD, ce, cf, ar int32
	var cg, ch, ci, aE, cj, a8, L, aF, a9, ba, aG, ck, cl, cm, bb, aH int32
	var as, cn, bc, bd, aa, be, aI, n, co, bf, bg, ab, o, d, cp, cq int32
	var bh, J, cr, u, ac, C, N, cs, ct, ad, ae, af, bi, cu, at, au int32
	var O, av, ag, cv, bj, cw, bk, cx, cy, aJ, cz, ah, cA, bl, ai, aK int32
	var aL, aM, aN, aO, cB, j, k, p, q, r, cC, cD, aP, cE, cF, cG int32
	var bm, bn, bo, bp, cH, P, Q, R, S, T, U, V, W, cI, cJ, cK int32
	var cL, cM, cN, h, cO, cP, cQ int32
	D = 0
	bq = m.G1
	if bq == 2 {
		goto f
	}
	E = l0
	f = l1
	aw = l2
	ax = l3
	s = l4
	aj = l5
	ay = D
	ak = D
	aQ = D
	aR = D
	aS = D
	aT = D
g:
	bH = m.G1
	if bH == 2 {
		goto h
	}
	F = D
i:
	bO = m.G1
	if bO == 0 {
		goto j
	}
	al = aQ
	v = aR
	g = aS
	w = aT
k:
	bR = m.G1
	if bR == 0 {
		goto l
	}
	am = ay
	an = ak
	ao = al
m:
	bY = m.G1
	aZ = 0
	if base.B2i32(bY == aZ)|base.B2i32(F == aZ) != 0 {
		goto n
	}
	aB = s
o:
	b1 = m.G1
	if b1 == 0 {
		L = aB
		aF = am
		a9 = an
		ba = ao
		aG = w
		goto p
	}
	l = aB
	G = am
	H = an
	B = ao
d:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(F == 1) != 0 {
		goto q
	}
	I = G
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	ap = H
	X = B
t:
	b7 = m.G1
	if X != 0 {
		goto u
	}
	a2 = 1
v:
	if a2 != 0 {
		goto w
	}
	aq = ap
x:
	cc = m.G1
	if cc == 0 {
		goto y
	}
	a5 = X
	a6 = w
z:
	Z = aq
	a7 = a5
	aD = a6
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
	ar = a7
C:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(F == 3) != 0 {
		goto D
	}
	aE = l
E:
	cj = m.G1
	if Z != 0 {
		goto F
	}
	a8 = 1
G:
	if a8 == 0 {
		bn = aE
		bo = I
		bp = Z
		goto H
	}
	L = aE
	aF = I
	a9 = Z
	ba = ar
	aG = aD
p:
	ck = m.G1
	if ck == 0 {
		goto I
	}
	aH = a9
	as = ba
J:
	cn = m.G1
	if as != 0 {
		goto K
	}
	bc = 1
L:
	if bc == 0 {
		j = aF
		k = aH
		p = as
		q = v
		r = aG
		goto a
	}
	bd = aF
	aa = aH
	be = as
	aI = v
	n = aG
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto N
	}
	ab = bd
	o = be
	d = aI
O:
	cp = m.G1
	if cp == 0 {
		goto P
	}
	at = ab
	au = aa
	O = o
	av = d
	ag = n
Q:
	cv = m.G1
	if O != 0 {
		goto R
	}
	bj = 1
S:
	if bj != 0 {
		goto T
	}
	ah = au
U:
	cA = m.G1
	if cA == 0 {
		goto V
	}
	aK = at
	aL = ah
	aM = O
	aN = av
	aO = ag
W:
	cB = m.G1
	if cB == 0 {
		goto X
	}
	j = aK
	k = aL
	p = aM
	q = aN
	r = aO
a:
	cC = m.G1
	if cC == 0 {
		goto Y
	}
	aP = f
Z:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(F == 5) != 0 {
		goto aa
	}
	bm = j
ab:
	bn = L
	bo = bm
	bp = k
H:
	cH = m.G1
	if cH == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 48
	bu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	by = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = bv
	f = bG
	aw = bw
	ax = bx
	s = by
	aj = bz
	ay = bA
	ak = bB
	aQ = bC
	aR = bD
	aS = bE
	aT = bF
	goto g
c:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = W
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = V
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 48
	m.StepsLeft = b
	return 0
h:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	F = bN
	goto i
j:
	bP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+6)))
	al = base.B2i32(bQ&64 == 0)
	v = f + 12
	g = bP
	w = aU
	goto k
l:
	if al != 0 {
		y = ay
		z = ak
		A = al
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	aV = bS & 64
	if aV != 0 {
		y = aV
		z = ak
		A = c
		goto b
	}
	i = c
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 2 <= uint32(az-173) {
		goto ae
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	i = bX
	goto ad
b:
	am = y
	an = z
	ao = A
	goto m
af:
	y = aY
	z = x
	A = c
	goto b
ae:
	if az == 176 {
		goto ag
	}
	aW = az
ah:
	x = aW & 255
	switch x - 154 {
	case 0, 1, 2:
		y = i
		z = x
		A = c
		goto b
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		l = s
		G = i
		H = x
		B = c
		goto d
	case 14:
		goto ai
	default:
	}
	aY = base.B2i32(x != 118)
	if x != 118 {
		l = s
		G = aY
		H = x
		B = c
		goto d
	}
	goto af
ai:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if bU&32 != 0 {
		l = s
		G = i
		H = x
		B = c
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if t == 0 {
		l = s
		G = i
		H = t
		B = c
		goto d
	}
	K = int32(*(*int16)(unsafe.Add(a, uint32(i)+32)))
	if K < 0 {
		y = K
		z = t
		A = c
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aX == 0 {
		y = K
		z = t
		A = c
		goto b
	}
	bV = int32(*(*int16)(unsafe.Add(a, uint32(t)+34)))
	if bV <= K {
		y = K
		z = t
		A = c
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aX+K*12)+4)))
	aA = bW & 15
	if aA != 0 {
		y = aA
		z = t
		A = c
		goto b
	}
	l = s
	G = aA
	H = t
	B = c
	goto d
ag:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	aW = bT
	goto ah
n:
	m.StepsLeft = b - 1
	bZ = Fn3321(m, E, w, s)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		P = f
		Q = s
		R = am
		S = an
		T = ao
		U = v
		V = w
		W = 0
		goto c
	}
	aB = bZ
	goto o
q:
	m.StepsLeft = b - 1
	b3 = Fn3321(m, E, B, aj)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	b4 = m.G1
	if b4 == a0 {
		P = f
		Q = l
		R = G
		S = H
		T = B
		U = v
		V = w
		W = a0
		goto c
	}
	I = b3
	goto r
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+108))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+112))
	ap = a1
	X = base.B2i32(a1 < b6)
	goto t
u:
	a2 = b7
	goto v
w:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(F == 2) != 0 {
		goto aj
	}
	aC = ap
ak:
	cb = m.G1
	if cb == 0 {
		Z = aC
		a7 = X
		aD = w
		goto A
	}
	aq = aC
	goto x
aj:
	a3 = 0
	m.StepsLeft = b - 1
	b9 = Fn2533(m, g, 51, I, a3, a3)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		P = f
		Q = l
		R = I
		S = ap
		T = X
		U = v
		V = w
		W = 2
		goto c
	}
	aC = b9
	goto ak
y:
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = aq + 1
	a4 = aq * 20
	cd = *(*int32)(unsafe.Add(a, uint32(g)+104))
	Y = a4 + cd
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(Y))) = 51
	a5 = a4
	a6 = Y
	goto z
B:
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	ar = cf
	goto C
D:
	m.StepsLeft = b - 1
	ch = Fn3321(m, E, ar, l)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		P = f
		Q = l
		R = I
		S = Z
		T = ar
		U = v
		V = aD
		W = 3
		goto c
	}
	aE = ch
	goto E
F:
	a8 = cj
	goto G
I:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+6)))
	bb = 0
	aH = bb
	as = base.B2i32(cm&64 == bb)
	goto J
K:
	bc = cn
	goto L
N:
	bf = *(*int32)(unsafe.Add(a, uint32(aI)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	ab = bg
	o = base.B2i32(uint32(bg-173) < 2)
	d = bf
	goto O
P:
	if o != 0 {
		aK = ab
		aL = aa
		aM = o
		aN = d
		aO = n
		goto W
	}
	if ab == 176 {
		goto al
	}
	bh = ab
am:
	J = bh & 255
	switch J - 154 {
	case 0, 1, 2:
		j = J
		k = aa
		p = o
		q = d
		r = n
		goto a
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		ad = J
		ae = d
		af = n
		goto e
	case 14:
		goto an
	default:
	}
	if J != 118 {
		ad = J
		ae = d
		af = n
		goto e
	}
	j = J
	k = aa
	p = o
	q = d
	r = n
	goto a
e:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+108))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+112))
	at = ad
	au = bi
	O = base.B2i32(bi < cu)
	av = ae
	ag = af
	goto Q
an:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if cr&32 != 0 {
		ad = J
		ae = d
		af = n
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if u == 0 {
		ad = u
		ae = d
		af = n
		goto e
	}
	ac = 0
	C = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	if C < ac {
		j = u
		k = ac
		p = o
		q = C
		r = n
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if N == 0 {
		j = u
		k = ac
		p = o
		q = C
		r = N
		goto a
	}
	cs = int32(*(*int16)(unsafe.Add(a, uint32(u)+34)))
	if cs <= C {
		j = u
		k = ac
		p = o
		q = C
		r = N
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(N+C*12)+4)))
	if ct&15 != 0 {
		j = u
		k = ac
		p = o
		q = C
		r = N
		goto a
	}
	ad = u
	ae = C
	af = N
	goto e
al:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bh = cq
	goto am
R:
	bj = cv
	goto S
T:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(F == 4) != 0 {
		goto ao
	}
	aJ = au
ap:
	cz = m.G1
	if cz == 0 {
		j = at
		k = aJ
		p = O
		q = av
		r = ag
		goto a
	}
	ah = aJ
	goto U
ao:
	bk = 0
	m.StepsLeft = b - 1
	cx = Fn2533(m, g, 51, L, bk, bk)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		P = f
		Q = L
		R = at
		S = au
		T = O
		U = av
		V = ag
		W = 4
		goto c
	}
	aJ = cx
	goto ap
V:
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = ah + 1
	bl = *(*int32)(unsafe.Add(a, uint32(g)+104))
	ai = bl + ah*20
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(ai))) = 51
	j = bl
	k = ah
	p = O
	q = ai
	r = ag
	goto a
X:
	bd = aK
	aa = aL
	be = aM
	aI = aN + 12
	n = aO
	goto M
Y:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aP = cD
	goto Z
aa:
	m.StepsLeft = b - 1
	cF = Fn3321(m, E, aP, aj)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		P = aP
		Q = L
		R = j
		S = k
		T = p
		U = q
		V = r
		W = 5
		goto c
	}
	bm = cF
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bn
	*(*int32)(unsafe.Add(a, uint32(ax))) = bo
	m.StepsLeft = b
	return bp
}
func Fn3582(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aX, aY, aZ, a0, a1, t, a2, a3, a4, a5, a6, a7, n, ai, aj int32
	var ak, f, o, a8, a9, ba, bb, bc, bd, be, g, bf, bg, al, C, q int32
	var c, bh, bi, D, bj, am, W, bk, an, bl, bm, X, bn, ao, bo, ap int32
	var bp, aq, E, u, bq, ar, br, F, as, Y, bs, bt, Z, at, au, bu int32
	var x, bv, av, G, y, bw, bx, by, aw, aa, bz, bA, H, bB, bC, bD int32
	var ax, I, e, bE, J, bF, bG, bH, ay, bI, az, aA, aB, K, bJ, bK int32
	var bL, ab, bM, bN, L, bO, bP, N, bQ, bR, bS, ac, bT, bU, aC, bV int32
	var bW, aD, aE, aF, aG, ad, bX, bY, O, bZ, b0, z, v, b1, aH, ae int32
	var P, b2, aI, Q, aJ, aK, p, b3, b4, r, d, R, b5, b6, b7, aL int32
	var b8, aM, aN, aO, S, b9, ca, cb, af, cc, cd, T, ce, cf, U, cg int32
	var ch, ci, ag, cj, ck, cl, cm, cn, aP, aQ, aR, ah, co, cp, V, cq int32
	var cr, A, B, cs, aS, aT, aU, aV, aW, ct, cu, h, i, j, k, l int32
	var cv, cw, cx, cy, cz, cA, w, cB, cC, cD int32
	_, _, _, _ = bU, bV, ck, cm
	s = 0
	aX = m.G1
	if aX == 2 {
		goto h
	}
	n = l0
	ai = s
	aj = s
	ak = s
	f = s
	o = s
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	g = s
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	C = ai
	q = aj
	c = ak
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	D = C
o:
	bj = m.G1
	if D != 0 {
		goto p
	}
	am = 1
q:
	W = 0
	bk = m.G1
	if base.B2i32(bk == W)|base.B2i32(g == W) != 0 {
		goto r
	}
	an = W
s:
	if an != 0 {
		goto t
	}
	X = D
u:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
w:
	ap = X
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	E = ap
	u = q
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	Y = E
B:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	Z = Y
d:
	at = Z
	au = u
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = m.G1
	if bu == 0 {
		goto F
	}
	G = at
	y = au
G:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
I:
	by = m.G1
	if by == 0 {
		at = G
		au = y
		goto E
	}
	aw = G
	aa = y
J:
	bz = m.G1
	if bz == 0 {
		goto K
	}
	H = aw
L:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	bD = m.G1
	if bD == 0 {
		goto O
	}
	I = H
	e = aa
P:
	bE = m.G1
	if bE == 0 {
		goto Q
	}
	J = I
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	K = J
T:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
V:
	bL = m.G1
	if bL == 0 {
		z = K
		v = f
		goto b
	}
	ab = K
e:
	bM = m.G1
	if bM == 0 {
		goto W
	}
	L = ab
X:
	bO = m.G1
	if bO == 0 {
		goto Y
	}
	N = L
Z:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
	ac = N
ab:
	bT = m.G1
	if bT == 0 {
		goto ac
	}
	aE = ac
	aF = f
ad:
	aG = aE
	ad = aF
ae:
	bX = m.G1
	if bX == 0 {
		goto af
	}
	O = aG
ag:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 7) != 0 {
		goto ah
	}
ai:
	z = O
	v = ad
b:
	b1 = m.G1
	if b1 == 0 {
		goto aj
	}
	ae = z
	P = e
ak:
	b2 = m.G1
	if P != 0 {
		goto al
	}
	aI = 1
am:
	if aI != 0 {
		goto an
	}
	aT = ae
	aU = P
	aV = v
	aW = o
ao:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 11) != 0 {
		goto ap
	}
f:
	m.StepsLeft = b
	return
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 24
	a1 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	n = a2
	ai = a6
	aj = a7
	ak = a3
	f = a4
	o = a5
	goto i
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = l
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 24
	m.StepsLeft = b
	return
j:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	g = be
	goto k
l:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	al = *(*int32)(unsafe.Add(a, uint32(n)+8))
	C = base.B2i32(al == 0)
	q = al
	c = bg
	goto m
n:
	if C != 0 {
		ap = C
		goto x
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(q)+151)))
	D = base.B2i32(bi == 0)
	goto o
p:
	am = bj
	goto q
r:
	an = am
	goto s
t:
	m.StepsLeft = b - 1
	bl = Fn2360(m, q)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		h = D
		i = q
		j = f
		k = o
		l = 0
		goto a
	}
	X = bl
	goto u
v:
	m.StepsLeft = b - 1
	Fn2288(m, q)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bo = m.G1
	if bo == ao {
		h = X
		i = q
		j = f
		k = o
		l = ao
		goto a
	}
	goto w
y:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+268))
	E = base.B2i32(aq == 0)
	u = aq
	goto z
A:
	if E != 0 {
		Z = E
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if ar == 0 {
		goto aq
	}
	as = ar
ar:
	Y = as
	goto B
aq:
	br = *(*int32)(unsafe.Add(a, uint32(u)+24))
	F = br - 1
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = F
	if F != 0 {
		Z = F
		goto d
	}
	as = F
	goto ar
C:
	m.StepsLeft = b - 1
	Fn2287(m, c, u)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		h = Y
		i = u
		j = f
		k = o
		l = 2
		goto a
	}
	goto D
F:
	x = *(*int32)(unsafe.Add(a, uint32(n)+272))
	bv = base.B2i32(x == 0)
	if x == 0 {
		aw = bv
		aa = x
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+272)) = av
	G = av
	y = x
	goto G
H:
	m.StepsLeft = b - 1
	Fn2803(m, c, y)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		h = G
		i = y
		j = f
		k = o
		l = 3
		goto a
	}
	goto I
K:
	bA = *(*int32)(unsafe.Add(a, uint32(n)+276))
	H = bA
	goto L
M:
	m.StepsLeft = b - 1
	Fn2286(m, c, H)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = H
		i = aa
		j = f
		k = o
		l = 4
		goto a
	}
	goto N
O:
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = base.B2i32(ax == 0)
	e = ax
	goto P
Q:
	if I != 0 {
		z = I
		v = f
		goto b
	}
	J = base.B2i32(c == 0)
	goto R
S:
	if J != 0 {
		ab = J
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bG) <= uint32(e) {
		goto as
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bH) <= uint32(e) {
		goto at
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(e) < uint32(bI)) {
		az = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = az
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = e
		z = az
		v = f
		goto b
	}
as:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+552))
	aB = base.B2i32(aA == 0)
	if aA == 0 {
		ab = aB
		goto e
	}
	K = aB
	goto T
at:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	z = ay
	v = f
	goto b
U:
	m.StepsLeft = b - 1
	Fn2290(m, c, e)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		h = K
		i = e
		j = f
		k = o
		l = 5
		goto a
	}
	goto V
W:
	bN = *(*int32)(unsafe.Add(a, _consts[17]))
	L = base.B2i32(bN == 0)
	goto X
Y:
	if L != 0 {
		aG = L
		ad = f
		goto ae
	}
	bP = *(*int32)(unsafe.Add(a, _consts[25]))
	N = bP
	goto Z
aa:
	m.StepsLeft = b - 1
	bR = m.T0[N].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		h = N
		i = e
		j = f
		k = o
		l = 6
		goto a
	}
	ac = bR
	goto ab
ac:
	bU = 28492568
	aC = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = aC - ac
	bV = 28492604
	bW = *(*int32)(unsafe.Add(a, _consts[27]))
	aD = bW - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = aD
	aE = aD
	aF = aC
	goto ad
af:
	bY = *(*int32)(unsafe.Add(a, _consts[34]))
	O = bY
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		h = O
		i = e
		j = ad
		k = o
		l = 7
		goto a
	}
	goto ai
aj:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+300))
	ae = aH
	P = base.B2i32(aH == 0)
	goto ak
al:
	aI = b2
	goto am
an:
	Q = ae
	aJ = P
	aK = v
	p = o
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = m.G1
	if b3 == 0 {
		goto av
	}
	r = Q
	d = aJ
	R = aK
aw:
	b5 = m.G1
	if b5 == 0 {
		goto ax
	}
	S = R
ay:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 8) != 0 {
		goto az
	}
aA:
	cb = m.G1
	if cb == 0 {
		A = S
		B = p
		goto c
	}
	af = S
g:
	cc = m.G1
	if cc == 0 {
		goto aB
	}
	T = af
aC:
	ce = m.G1
	if ce == 0 {
		goto aD
	}
	U = T
aE:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 9) != 0 {
		goto aF
	}
	ag = p
aG:
	cj = m.G1
	if cj == 0 {
		goto aH
	}
	aQ = U
aI:
	aR = aQ
	ah = ag
aJ:
	co = m.G1
	if co == 0 {
		goto aK
	}
	V = aR
aL:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 10) != 0 {
		goto aM
	}
aN:
	A = V
	B = ah
c:
	cs = m.G1
	if r != 0 {
		goto aO
	}
	aS = 1
aP:
	if aS == 0 {
		Q = r
		aJ = d
		aK = A
		p = B
		goto au
	}
	aT = r
	aU = d
	aV = A
	aW = B
	goto ao
av:
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = b4
	d = Q
	R = base.B2i32(c == 0)
	goto aw
ax:
	if R != 0 {
		af = R
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(b6) <= uint32(d) {
		goto aQ
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(b7) <= uint32(d) {
		goto aR
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(b8)) {
		aM = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aM
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		A = aM
		B = p
		goto c
	}
aQ:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+552))
	aO = base.B2i32(aN == 0)
	if aN == 0 {
		af = aO
		goto g
	}
	S = aO
	goto ay
aR:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	A = aL
	B = p
	goto c
az:
	m.StepsLeft = b - 1
	Fn2290(m, c, d)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		h = r
		i = d
		j = S
		k = p
		l = 8
		goto a
	}
	goto aA
aB:
	cd = *(*int32)(unsafe.Add(a, _consts[17]))
	T = base.B2i32(cd == 0)
	goto aC
aD:
	if T != 0 {
		aR = T
		ah = p
		goto aJ
	}
	cf = *(*int32)(unsafe.Add(a, _consts[25]))
	U = cf
	goto aE
aF:
	m.StepsLeft = b - 1
	ch = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		h = r
		i = d
		j = U
		k = p
		l = 9
		goto a
	}
	ag = ch
	goto aG
aH:
	ck = 28492568
	cl = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = cl - ag
	cm = 28492604
	cn = *(*int32)(unsafe.Add(a, _consts[27]))
	aP = cn - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = aP
	aQ = aP
	goto aI
aK:
	cp = *(*int32)(unsafe.Add(a, _consts[34]))
	V = cp
	goto aL
aM:
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		h = r
		i = d
		j = V
		k = ah
		l = 10
		goto a
	}
	goto aN
aO:
	aS = cs
	goto aP
ap:
	m.StepsLeft = b - 1
	Fn2383(m, n)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		h = aT
		i = aU
		j = aV
		k = aW
		l = 11
		goto a
	}
	goto f
	goto f
}
func Fn3772(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bH, bI, bJ, bK, bL, i, bM, bN, bO, bP, bQ, bR, bS, G, x int32
	var aC, y, aa, aD, z, bT, bU, bV, bW, bX, bY, bZ, f, b0, aE, aF int32
	var aG, A, B, c, b1, b2, aH, b3, b4, H, b5, ab, aI, ac, I, b6 int32
	var aJ, J, e, b7, aK, K, ad, b8, aL, aM, t, ae, aN, af, b9, ca int32
	var aO, ag, L, cb, aP, j, aQ, aR, N, cc, cd, ce, g, O, cf, cg int32
	var P, ch, ci, aS, cj, ah, ck, cl, aT, cm, cn, aU, aV, aW, aX, Q int32
	var co, cp, C, cq, cr, cs, aY, ct, cu, aZ, a0, D, ai, aj, cv, R int32
	var a1, a2, a3, a4, a5, ak, a6, a7, cw, al, a8, a9, ba, bb, S, bc int32
	var bd, be, bf, bg, am, an, cx, bh, bi, ao, d, cy, bj, bk, bl, ap int32
	var aq, cz, bm, T, ar, cA, bn, bo, u, as, E, bp, bq, cB, br, v int32
	var w, cC, cD, U, cE, cF, V, cG, cH, cI, at, cJ, cK, bs, cL, cM int32
	var bt, bu, bv, bw, au, cN, cO, W, cP, cQ, cR, cS, bx, F, av, cT int32
	var by, X, bz, bA, bB, bC, bD, aw, ax, ay, az, cU, cV, Y, cW, cX int32
	var Z, cY, cZ, c0, aA, c1, c2, c3, c4, c5, bE, bF, bG, c6, c7, aB int32
	var c8, c9, da, db, dc, k, l, n, o, p, q, r, dd, de, df, dg int32
	var dh, di, s, dj, dk, dl int32
	_, _, _, _, _, _ = cl, cm, cK, cL, c2, c4
	h = 0
	bH = m.G1
	if bH == 2 {
		goto e
	}
	G = l0
	x = h
	aC = h
	y = h
	aa = h
	aD = h
	z = h
f:
	bT = m.G1
	if bT == 2 {
		goto g
	}
	f = h
h:
	b0 = m.G1
	if b0 == 0 {
		goto i
	}
	A = G
	B = aC
	c = aD
j:
	b1 = m.G1
	if b1 == 0 {
		goto k
	}
l:
	b2 = m.G1
	aH = 0
	if base.B2i32(b2 == aH)|base.B2i32(f == aH) != 0 {
		goto m
	}
	H = A
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	aI = B
p:
	ac = H
	I = aI
b:
	b6 = m.G1
	if b6 == 0 {
		goto q
	}
	J = ac
	e = aa
r:
	b7 = m.G1
	if b7 == 0 {
		goto s
	}
	K = J
	ad = I
t:
	b8 = m.G1
	if b8 == 0 {
		goto u
	}
	aL = x
v:
	aM = K
	t = aL
	ae = ad
	aN = y
	af = z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = m.G1
	if b9 == 0 {
		goto x
	}
	ag = aM
	L = aN
y:
	cb = m.G1
	if L != 0 {
		goto z
	}
	aP = 1
A:
	if aP != 0 {
		goto B
	}
	a0 = ag
	D = ae
	ai = L
	aj = af
C:
	cv = m.G1
	if cv == 0 {
		goto D
	}
	a2 = a0
	a3 = t
E:
	a4 = a2
	a5 = a3
	ak = D
	a6 = ai
	a7 = aj
F:
	cw = m.G1
	if cw == 0 {
		goto G
	}
	bc = a4
	bd = ak
H:
	be = bc
	bf = a5
	bg = bd
	am = a6
	an = a7
I:
	cx = m.G1
	if cx == 0 {
		goto J
	}
	ao = be
	d = e
K:
	cy = m.G1
	if cy == 0 {
		goto L
	}
	ap = ao
	aq = bg
M:
	cz = m.G1
	if cz == 0 {
		goto N
	}
	T = ap
	ar = bf
O:
	cA = m.G1
	if cA == 0 {
		goto P
	}
	bn = T
	bo = aq
Q:
	u = bn
	as = ar
	E = bo
	bp = am
	bq = an
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = m.G1
	if cB == 0 {
		goto S
	}
	v = bp
	w = bq
T:
	cC = m.G1
	if cC == 0 {
		goto U
	}
	U = as
V:
	cE = m.G1
	if cE == 0 {
		goto W
	}
	V = U
X:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 3) != 0 {
		goto Y
	}
	at = V
Z:
	cJ = m.G1
	if cJ == 0 {
		goto aa
	}
	bu = at
	bv = w
ab:
	bw = bu
	au = bv
ac:
	cN = m.G1
	if cN == 0 {
		goto ad
	}
	W = bw
ae:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 4) != 0 {
		goto af
	}
ag:
	cR = m.G1
	if cR == 0 {
		goto ah
	}
	bx = W
ai:
	F = bx
	av = au
aj:
	cT = m.G1
	if cT == 0 {
		goto ak
	}
	bA = u
	bB = E
	bC = v
al:
	bD = bA
	aw = F
	ax = bB
	ay = bC
	az = av
am:
	cU = m.G1
	if cU == 0 {
		goto an
	}
	Y = bD
ao:
	cW = m.G1
	if cW == 0 {
		goto ap
	}
	Z = Y
aq:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 5) != 0 {
		goto ar
	}
	aA = Z
as:
	c1 = m.G1
	if c1 == 0 {
		goto at
	}
	bF = aA
au:
	bG = bF
av:
	c6 = m.G1
	if c6 == 0 {
		goto aw
	}
	aB = bG
ax:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 6) != 0 {
		goto ay
	}
c:
	da = m.G1
	if da == 0 {
		goto az
	}
d:
	db = m.G1
	if db == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 28
	bL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = bM
	x = bS
	aC = bN
	y = bO
	aa = bP
	aD = bQ
	z = bR
	goto f
a:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = r
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = q
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 28
	m.StepsLeft = b
	return 0
g:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	f = bZ
	goto h
i:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	A = aG
	B = base.B2i32(aG == aE)
	c = aF
	goto j
k:
	if B != 0 {
		ac = A
		I = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	goto l
m:
	m.StepsLeft = b - 1
	b3 = Fn2540(m, A)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		k = A
		l = x
		n = B
		o = y
		p = aa
		q = z
		r = 0
		goto a
	}
	H = b3
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ab != 0 {
		ac = H
		I = ab
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	aI = ab
	goto p
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = base.B2i32(aJ == 0)
	e = aJ
	goto r
s:
	if J != 0 {
		be = J
		bf = x
		bg = I
		am = y
		an = z
		goto I
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = base.B2i32(aK <= 0)
	ad = aK
	goto t
u:
	if K != 0 {
		a4 = K
		a5 = x
		ak = ad
		a6 = y
		a7 = z
		goto F
	}
	aL = 0
	goto v
x:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(ca+t<<2)))
	ag = aO
	L = base.B2i32(aO == 0)
	goto y
z:
	aP = cb
	goto A
B:
	j = ag
	aQ = ae
	aR = L
	N = af
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = m.G1
	if cc == 0 {
		goto aC
	}
	g = aQ
	O = aR
aD:
	cf = m.G1
	if cf == 0 {
		goto aE
	}
	P = O
aF:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 1) != 0 {
		goto aG
	}
	ah = P
aH:
	ck = m.G1
	if ck == 0 {
		goto aI
	}
	aV = ah
	aW = N
aJ:
	aX = aV
	Q = aW
aK:
	co = m.G1
	if co == 0 {
		goto aL
	}
	C = aX
aM:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 2) != 0 {
		goto aN
	}
aO:
	cs = m.G1
	if cs == 0 {
		goto aP
	}
	aY = j
aQ:
	ct = m.G1
	if ct != 0 {
		goto aR
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = cu
aS:
	a0 = aY
	D = aZ
	ai = C
	aj = Q
	goto C
aC:
	cd = *(*int32)(unsafe.Add(a, _consts[17]))
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	g = ce
	O = base.B2i32(cd == 0)
	goto aD
aE:
	if O != 0 {
		aX = O
		Q = N
		goto aK
	}
	cg = *(*int32)(unsafe.Add(a, _consts[25]))
	P = cg
	goto aF
aG:
	m.StepsLeft = b - 1
	ci = m.T0[P].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cj = m.G1
	if cj == aS {
		k = j
		l = t
		n = g
		o = P
		p = e
		q = N
		r = aS
		goto a
	}
	ah = ci
	goto aH
aI:
	cl = 28492568
	aT = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = aT - ah
	cm = 28492604
	cn = *(*int32)(unsafe.Add(a, _consts[27]))
	aU = cn - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = aU
	aV = aU
	aW = aT
	goto aJ
aL:
	cp = *(*int32)(unsafe.Add(a, _consts[34]))
	C = cp
	goto aM
aN:
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		k = j
		l = t
		n = g
		o = C
		p = e
		q = Q
		r = 2
		goto a
	}
	goto aO
aP:
	if g != 0 {
		j = g
		aQ = g
		aR = C
		N = Q
		goto aB
	}
	aY = g
	goto aQ
aR:
	aZ = g
	goto aS
D:
	R = t + 1
	a1 = base.B2i32(R < D)
	if R < D {
		aM = a1
		t = R
		ae = D
		aN = ai
		af = aj
		goto w
	}
	a2 = a1
	a3 = R
	goto E
G:
	al = ak << 2
	a8 = 0
	a9 = base.B2i32(al == a8)
	if a9 == a8 {
		goto aT
	}
	bb = a9
aU:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	bc = al
	bd = bb
	goto H
aT:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+20))
	base.MemoryFill(m, ba, int32(0), al)
	bb = ba
	goto aU
J:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ao = base.B2i32(bi == bh)
	d = bi
	goto K
L:
	if ao != 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = 1
	bl = bj - bk
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	ap = base.B2i32(bk < bj)
	aq = bl
	goto M
N:
	if ap != 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	T = base.B2i32(bm <= 0)
	ar = bm
	goto O
P:
	if T != 0 {
		bD = T
		aw = ar
		ax = aq
		ay = am
		az = an
		goto am
	}
	bn = d + 40
	bo = 0
	goto Q
S:
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	v = br
	w = base.B2i32(br == 0)
	goto T
U:
	if w != 0 {
		F = as
		av = w
		goto aj
	}
	cD = *(*int32)(unsafe.Add(a, _consts[17]))
	U = base.B2i32(cD == 0)
	goto V
W:
	if U != 0 {
		bw = U
		au = w
		goto ac
	}
	cF = *(*int32)(unsafe.Add(a, _consts[25]))
	V = cF
	goto X
Y:
	m.StepsLeft = b - 1
	cH = m.T0[V].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		k = u
		l = V
		n = E
		o = v
		p = d
		q = w
		r = 3
		goto a
	}
	at = cH
	goto Z
aa:
	cK = 28492568
	bs = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = bs - at
	cL = 28492604
	cM = *(*int32)(unsafe.Add(a, _consts[27]))
	bt = cM - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = bt
	bu = bt
	bv = bs
	goto ab
ad:
	cO = *(*int32)(unsafe.Add(a, _consts[34]))
	W = cO
	goto ae
af:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		k = u
		l = W
		n = E
		o = v
		p = d
		q = au
		r = 4
		goto a
	}
	goto ag
ah:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bx = cS
	goto ai
ak:
	by = u + 12
	X = E + 1
	bz = base.B2i32(X < F)
	if X < F {
		u = by
		as = F
		E = X
		bp = bz
		bq = av
		goto R
	}
	bA = by
	bB = X
	bC = bz
	goto al
an:
	cV = *(*int32)(unsafe.Add(a, _consts[17]))
	Y = base.B2i32(cV == 0)
	goto ao
ap:
	if Y != 0 {
		bG = Y
		goto av
	}
	cX = *(*int32)(unsafe.Add(a, _consts[25]))
	Z = cX
	goto aq
ar:
	m.StepsLeft = b - 1
	cZ = m.T0[Z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		k = Z
		l = aw
		n = ax
		o = ay
		p = d
		q = az
		r = 5
		goto a
	}
	aA = cZ
	goto as
at:
	c2 = 28492568
	c3 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = c3 - aA
	c4 = 28492604
	c5 = *(*int32)(unsafe.Add(a, _consts[27]))
	bE = c5 - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = bE
	bF = bE
	goto au
aw:
	c7 = *(*int32)(unsafe.Add(a, _consts[34]))
	aB = c7
	goto ax
ay:
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		k = aB
		l = aw
		n = ax
		o = ay
		p = d
		q = az
		r = 6
		goto a
	}
	goto c
az:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	goto d
aA:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	m.StepsLeft = b
	return dc
}
func Fn3872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bD, bE, bF, bG, bH, d, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, k, q, l, aj, ak, al, am, an, ao, ap, aq, ar, bU int32
	var bV, bW, bX, bY, bZ, b0, J, b1, b2, as, K, at, au, b3, av, b4 int32
	var b5, r, L, N, aw, ax, ay, s, z, az, aA, O, n, aB, b6, b7 int32
	var aC, P, b8, b9, aD, A, Q, R, aE, aF, ca, cb, aG, aH, o, cc int32
	var aI, aJ, t, S, cd, B, aK, ce, T, U, cf, aL, aM, aN, aO, h int32
	var aP, aQ, aR, V, aS, W, aT, aU, X, aV, Y, Z, C, cg, aa, ch int32
	var aW, ab, u, i, ci, aX, aY, aZ, a0, a1, ac, a2, a3, p, a4, cj int32
	var ck, a5, cl, cm, cn, co, cp, cq, v, D, w, cr, a6, cs, a7, ct int32
	var cu, E, cv, a8, F, cw, a9, ba, ad, cx, cy, bb, cz, G, cA, bc int32
	var bd, be, cB, c, bf, cC, cD, bg, bh, bi, bj, ae, cE, cF, g, cG int32
	var x, cH, bk, af, bl, bm, bn, bo, bp, cI, cJ, bq, br, bs, H, bt int32
	var cK, ag, cL, bu, bv, bw, cM, cN, cO, cP, cQ, cR, e, cS, cT, cU int32
	var cV, bx, ah, I, y, by, bz, j, cW, cX, cY, cZ, c0, c1, ai, bA int64
	var bB, bC int64
	_ = cc
	f = 0
	bD = m.G1
	if bD == 2 {
		goto d
	}
	k = l0
	q = l1
	l = l2
	aj = f
	ak = f
	al = f
	am = f
	an = f
	ao = f
	ap = f
	aq = f
	bx = 0
	ar = f
e:
	bU = m.G1
	if bU == 2 {
		goto f
	}
	J = f
g:
	b1 = m.G1
	if b1 == 0 {
		goto h
	}
	aM = q
	aN = aj
	aO = ak
	h = al
	aP = am
	aQ = an
	aR = ao
	V = ap
	aS = aq
	W = ar
i:
	aT = aM
	aU = aN
	X = aO
	aV = aP
	Y = aQ
	Z = aR
	C = aS
	ah = bx
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = m.G1
	if cg == 0 {
		goto k
	}
	ab = aT
	u = aU
	i = aV
l:
	ci = m.G1
	if ci == 0 {
		goto m
	}
	aZ = ab
	a0 = u
	a1 = Y
n:
	ac = aZ
	a2 = a0
	a3 = X
	p = a1
	a4 = Z
	I = ah
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto p
	}
	v = a2
	D = a3
	w = a4
q:
	cr = m.G1
	if w != 0 {
		goto r
	}
	a6 = 1
s:
	if a6 != 0 {
		goto t
	}
	F = w
u:
	cw = m.G1
	if cw == 0 {
		goto v
	}
	ad = v
	y = I
w:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(J == 1) != 0 {
		goto x
	}
	G = ad
y:
	cA = m.G1
	if G != 0 {
		goto z
	}
	bc = 1
A:
	if bc == 0 {
		c = G
		bf = F
		bz = y
		goto B
	}
	bd = G
	be = F
	by = y
C:
	cB = m.G1
	if cB == 0 {
		goto D
	}
	c = bd
	bf = be
	bz = by
B:
	cC = m.G1
	if cC == 0 {
		goto E
	}
	bm = c
	bn = D
	bo = p
	bp = bf
	bA = bz
F:
	cI = m.G1
	if cI == 0 {
		goto G
	}
	bq = bo
H:
	br = bm
	bs = bn
	H = bq
	bt = bp
	bB = bA
I:
	cK = m.G1
	if cK == 0 {
		goto J
	}
a:
	m.StepsLeft = b
	return
d:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 56
	bH = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cV = *(*int64)(unsafe.Add(a, uint32(d)+44))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bI
	q = bT
	l = bJ
	aj = bK
	ak = bL
	al = bM
	am = bN
	an = bO
	ao = bP
	ap = bQ
	aq = bR
	bx = cV
	ar = bS
	goto e
b:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = bw
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bv
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = bC
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = W
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 56
	m.StepsLeft = b
	return
f:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	J = b0
	goto g
h:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if b2 != 0 {
		goto a
	}
	as = q * 12
	K = l + 32
	at = as + K
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if au == 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	av = b3 + au*56
	b4 = *(*int32)(unsafe.Add(a, uint32(av-48)))
	b5 = *(*int32)(unsafe.Add(a, uint32(av-52)))
	r = b4 - b5 + 1
	L = q
	N = l + as + 40
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 0
	if L <= aw {
		t = -1
		S = aw
		goto L
	}
	ax = L - 1
	ay = N - 12
	s = *(*int32)(unsafe.Add(a, uint32(N-16)))
	if s == 0 {
		L = ax
		N = ay
		goto K
	}
	z = 0
	if s <= z {
		o = z
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = 0
	if s != 1 {
		goto M
	}
	R = z
	aE = aA
N:
	aF = az + aE*56
	ca = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = ca - cb + 1
	if aG < R {
		goto O
	}
	aH = aG
P:
	o = aH
c:
	cc = base.B2i32(o < r)
	if o < r {
		goto Q
	}
	aI = ax
R:
	if o < r {
		goto S
	}
	aJ = o
T:
	t = aI
	S = aJ
L:
	cd = base.B2i32(t < 0)
	if t < 0 {
		goto U
	}
	B = t
V:
	aK = K + B*12
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ce != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+28))
	U = B + 1
	cf = base.B2i32(T <= U)
	if T <= U {
		goto a
	}
	if t < 0 {
		goto W
	}
	aL = S
X:
	aM = cf
	aN = B
	aO = S
	h = aK
	aP = cd
	aQ = T
	aR = r
	V = aL
	aS = U
	W = K
	goto i
M:
	O = z
	n = az + 60
	aB = aA
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n-52)))
	b7 = *(*int32)(unsafe.Add(a, uint32(n-56)))
	aC = b6 - b7 + 1
	if aC < O {
		goto Z
	}
	P = aC
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = b8 - b9 + 1
	if aD < P {
		goto ab
	}
	A = aD
ac:
	Q = aB + 2
	if s&2147483646 != Q {
		O = A
		n = n + 112
		aB = Q
		goto Y
	}
	if s&1 == 0 {
		o = A
		goto c
	}
	R = A
	aE = Q
	goto N
Z:
	P = O
	goto aa
ab:
	A = P
	goto ac
O:
	aH = R
	goto P
Q:
	aI = -1
	goto R
S:
	aJ = 0
	goto T
U:
	B = q
	goto V
W:
	aL = r
	goto X
k:
	aa = W + C*12
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ch != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = base.B2i32(aW <= 0)
	u = aW
	i = aa
	goto l
m:
	if ab != 0 {
		br = u
		bs = X
		H = Y
		bt = Z
		bB = ah
		goto I
	}
	aX = 56
	aY = u * aX
	aZ = u + 1
	a0 = aY
	a1 = aY - aX
	goto n
p:
	ck = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = p + ck
	cl = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	cm = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	if V < cl-cm+1 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cp = *(*int32)(unsafe.Add(a, _consts[14]))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = cq
	D = co
	w = cp
	goto q
r:
	a6 = cr
	goto s
t:
	cs = m.G1
	a7 = 0
	if base.B2i32(cs == a7)|base.B2i32(J == a7) != 0 {
		goto ad
	}
	E = w
ae:
	cv = m.G1
	if E != 0 {
		goto af
	}
	a8 = 1
ag:
	if a8 == 0 {
		bd = v
		be = E
		by = I
		goto C
	}
	F = E
	goto u
ad:
	m.StepsLeft = b - 1
	ct = Fn2296(m)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		bu = v
		bv = w
		bC = I
		bw = 0
		goto b
	}
	E = ct
	goto ae
af:
	a8 = cv
	goto ag
v:
	a9 = 56
	ba = v*a9 + a9
	ad = ba
	y = base.I64_extend_i32_u(ba)
	goto w
x:
	m.StepsLeft = b - 1
	cy = Fn2305(m, D, y)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cz = m.G1
	if cz == bb {
		bu = ad
		bv = F
		bC = y
		bw = bb
		goto b
	}
	G = cy
	goto y
z:
	bc = cA
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 7
	goto a
E:
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = cD * 56
	bh = 0
	bi = base.B2i32(bg == bh)
	if bi == bh {
		goto ah
	}
	ae = bi
ai:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	cE = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	g = p + cF
	cW = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c1
	ai = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ai
	cG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cG + x
	cH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cH - x
	bk = p - 56
	af = ac - x
	bl = base.B2i32(uint32(x) < uint32(af))
	if uint32(x) < uint32(af) {
		ac = af
		a2 = bl
		a3 = g
		p = bk
		a4 = ae
		I = ai
		goto o
	}
	bm = bl
	bn = g
	bo = bk
	bp = ae
	bA = ai
	goto F
ah:
	bj = c + 56
	base.MemoryCopy(m, bj, c, bg)
	ae = bj
	goto ai
G:
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bq = cJ
	goto H
J:
	ag = C + 1
	cL = base.B2i32(ag < H)
	if ag < H {
		aT = cL
		aU = br
		X = bs
		aV = i
		Y = H
		Z = bt
		C = ag
		ah = bB
		goto j
	}
	goto a
	goto a
}
func Fn4053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b3, b4, b5, b6, b7, i, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, J, aj, b, be, ao, q, K, bf, L, bg, r, s int32
	var t, cl, cm, cn, co, cp, cq, cr, u, cs, ct, bh, bi, g, f, ak int32
	var cu, cv, bj, cw, al, cx, ap, bk, bl, aq, ar, as, cy, bm, cz, cA int32
	var bn, bo, bp, cB, bq, br, bs, d, j, aP, e, cC, bt, am, h, cD int32
	var bu, cE, cF, bv, cG, aQ, cH, at, cI, au, aR, bw, cJ, bx, av, v int32
	var o, l, p, cK, by, bz, bA, aS, aw, cL, cM, cN, aT, cO, ax, w int32
	var cP, cQ, bB, bC, cR, cS, cT, aU, cU, P, cV, cW, ay, cX, az, an int32
	var Q, N, cY, bD, cZ, c0, c1, bE, aV, aW, aX, aA, aY, aZ, a0, c2 int32
	var bF, bG, bH, O, R, S, T, U, V, W, X, c3, c4, c5, bI, bJ int32
	var bK, bL, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, c6, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, c7, c8, c9, bM, a1, a2, a3 int32
	var a4, a5, a6, aM, a7, a8, a9, da, db, aN, dc, dd, de, bN, bO, bP int32
	var bQ, bR, ba, bS, bT, bU, bV, bW, df, bX, dg, dh, di, dj, dk, bY int32
	var dl, dm, bb, bZ, dn, do, dp, dq, dr, ds, dt, b0, du, dv, aO, dw int32
	var bc, bd, dx, b1, dy, dz, dA, dB, dC, dD, dE, dF, b2, dG, dH, dI int32
	var dJ, dK, x, y, z, A, B, C, D, E, F, G, H, I, dL, dM int32
	var dN, dO, dP, dQ, k, dR, dS, dT int32
	n = 0
	b3 = m.G1
	if b3 == 2 {
		goto g
	}
	J = l0
	aj = l1
	b = l2
	be = n
	ao = n
	q = n
	K = n
	bf = n
	L = n
	bg = n
	r = n
	s = n
	t = n
h:
	cl = m.G1
	if cl == 2 {
		goto i
	}
	u = n
j:
	cs = m.G1
	if cs == 0 {
		goto k
	}
	g = be
	f = bf
	ak = bg
l:
	cu = m.G1
	if cu == 0 {
		goto m
	}
	aq = J
	ar = aj
	as = ao
n:
	cy = m.G1
	bm = 0
	if base.B2i32(cy == bm)|base.B2i32(u == bm) != 0 {
		goto o
	}
p:
	cA = m.G1
	if cA == 0 {
		aB = aq
		aC = ar
		aD = g
		aE = as
		aF = q
		aG = K
		aH = f
		aI = L
		aJ = r
		aK = s
		aL = t
		goto c
	}
	bn = aq
	bo = ar
	bp = as
q:
	cB = m.G1
	if cB != 0 {
		goto r
	}
	bq = int32(uint32(g) >> 15)
	br = bq
	bs = bq & 127
s:
	d = bn
	j = bo
	aP = br
	e = bs
t:
	cC = m.G1
	if cC == 0 {
		goto u
	}
	am = aP
	h = L
v:
	cD = m.G1
	if am != 0 {
		goto w
	}
	bu = 1
x:
	if bu != 0 {
		goto y
	}
	at = g
z:
	cI = m.G1
	if cI == 0 {
		goto A
	}
	av = am
	v = q
	o = r
	l = s
	p = t
B:
	cK = m.G1
	if cK == 0 {
		goto C
	}
	aw = av
D:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(u == 2) != 0 {
		goto E
	}
	aT = at
F:
	cO = m.G1
	if cO == 0 {
		O = aT
		R = aw
		S = v
		T = e
		U = f
		V = o
		W = l
		X = p
		goto d
	}
	ax = aT
	w = aw
G:
	cP = m.G1
	cQ = m.G1
	if cQ != 0 {
		goto H
	}
	bB = base.B2i32(h <= l)
I:
	if bB != 0 {
		goto J
	}
	bC = 1
K:
	if bC != 0 {
		goto L
	}
	P = ax
M:
	cV = m.G1
	if cV == 0 {
		goto N
	}
	an = P
	Q = v
	N = f
O:
	cY = m.G1
	if an != 0 {
		goto P
	}
	bD = 1
Q:
	if bD != 0 {
		goto R
	}
S:
	c1 = m.G1
	if c1 == 0 {
		goto T
	}
	bF = an
	bG = w
	bH = e
U:
	O = bF
	R = bG
	S = Q
	T = bH
	U = N
	V = o
	W = l
	X = p
d:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(u == 5) != 0 {
		goto V
	}
W:
	c5 = m.G1
	if c5 == 0 {
		goto X
	}
	bL = d
Y:
	aB = bL
	aC = j
	aD = O
	aE = R
	aF = S
	aG = T
	aH = U
	aI = h
	aJ = V
	aK = W
	aL = X
c:
	c6 = m.G1
	if c6 == 0 {
		goto Z
	}
	Y = aB
	Z = aC
	aa = aD
	ab = aE
	ac = aF
	ad = aG
	ae = aH
	af = aI
	ag = aJ
	ah = aK
	ai = aL
b:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(u == 6) != 0 {
		goto aa
	}
ab:
	c9 = m.G1
	if c9 == 0 {
		goto ac
	}
	bM = Y
	a1 = Z
	a2 = aa
	a3 = ab
	a4 = ac
	a5 = ad
	a6 = ae
	aM = af
	a7 = ag
	a8 = ah
	a9 = ai
ad:
	da = m.G1
	if da == 0 {
		goto ae
	}
	aN = bM
af:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(u == 7) != 0 {
		goto ag
	}
ah:
	de = m.G1
	if de == 0 {
		goto ai
	}
	bN = aN
	bO = a1
	bP = a2
	bQ = a3
	bR = a4
	ba = a5
	bS = a6
	bT = aM
	bU = a7
	bV = a8
	bW = a9
aj:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(u == 8) != 0 {
		goto ak
	}
al:
	dK = m.G1
	if dK == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 52
	b7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+40))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+48))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = b8
	aj = ck
	b = b9
	be = ca
	ao = cb
	q = cc
	K = cd
	bf = ce
	L = cf
	bg = cg
	r = ch
	s = ci
	t = cj
	goto h
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = I
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = H
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 52
	m.StepsLeft = c
	return 0
i:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	u = cr
	goto j
k:
	ct = m.G0
	bh = ct - 16
	m.G0 = bh
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	g = bi
	f = bi & 8192
	ak = bh
	goto l
m:
	if f == 0 {
		goto an
	}
	if J != 0 {
		bn = J
		bo = aj
		bp = ao
		goto q
	}
	al = ao
ao:
	cx = base.B2i32(b == 0)
	if b == 0 {
		Y = cx
		Z = aj
		aa = g
		ab = al
		ac = q
		ad = K
		ae = f
		af = L
		ag = r
		ah = s
		ai = t
		goto b
	}
	ap = g & 2048
	bk = ap | b&3
	if bk != 0 {
		Y = bk
		Z = ap
		aa = g
		ab = al
		ac = q
		ad = K
		ae = f
		af = L
		ag = r
		ah = s
		ai = t
		goto b
	}
	bl = base.B2i32(g&16415 != 16389)
	if g&16415 != 16389 {
		aB = bl
		aC = ap
		aD = g
		aE = al
		aF = q
		aG = K
		aH = f
		aI = L
		aJ = r
		aK = s
		aL = t
		goto c
	}
	aq = bl
	ar = ap
	as = al
	goto n
an:
	cv = base.B2i32(J == 0)
	if J == 0 {
		al = cv
		goto ao
	}
	bj = b + 12
	cw = *(*int32)(unsafe.Add(a, uint32(bj)))
	d = J
	j = aj
	aP = bj
	e = cw
	goto t
o:
	m.StepsLeft = c - 1
	Fn9598(m, b)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		x = aq
		y = ar
		z = g
		A = as
		B = q
		C = K
		D = f
		E = L
		F = r
		G = s
		H = t
		I = 0
		goto a
	}
	goto p
r:
	br = bp
	bs = K
	goto s
u:
	bt = d + e
	if 536870911-d < e {
		bM = d
		a1 = j
		a2 = g
		a3 = aP
		a4 = q
		a5 = e
		a6 = f
		aM = bt
		a7 = r
		a8 = s
		a9 = t
		goto ad
	}
	am = g & 4096
	h = bt
	goto v
w:
	bu = cD
	goto x
y:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(u == 1) != 0 {
		goto ap
	}
	aQ = g
aq:
	cH = m.G1
	if cH == 0 {
		O = aQ
		R = am
		S = q
		T = e
		U = f
		V = r
		W = s
		X = t
		goto d
	}
	at = aQ
	goto z
ap:
	m.StepsLeft = c - 1
	cF = Fn4054(m, b, d)
	a = m.M
	c = m.StepsLeft
	bv = 1
	cG = m.G1
	if cG == bv {
		x = d
		y = j
		z = g
		A = am
		B = q
		C = e
		D = f
		E = h
		F = r
		G = s
		H = t
		I = bv
		goto a
	}
	aQ = cF
	goto aq
A:
	au = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aR = *(*int32)(unsafe.Add(a, uint32(au)))
	bw = aR & 8192
	if bw != 0 {
		goto ar
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(au+12)))
	bx = cJ
as:
	av = base.B2i32(au == 0)
	v = au
	o = aR
	l = bx
	p = bw
	goto B
ar:
	bx = int32(uint32(aR)>>15) & 127
	goto as
C:
	if av != 0 {
		aS = av
		goto e
	}
	by = v&3 | o&2048
	if by != 0 {
		aS = by
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bA = base.B2i32(bz == 1)
	if bz == 1 {
		ax = at
		w = bA
		goto G
	}
	aS = bA
e:
	aw = aS
	goto D
E:
	m.StepsLeft = c - 1
	cM = Fn4054(m, b, d)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		x = d
		y = j
		z = at
		A = aw
		B = v
		C = e
		D = f
		E = h
		F = o
		G = l
		H = p
		I = 2
		goto a
	}
	aT = cM
	goto F
H:
	bB = w
	goto I
J:
	bC = cP
	goto K
L:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(u == 3) != 0 {
		goto at
	}
	aU = ax
au:
	cU = m.G1
	if cU == 0 {
		O = aU
		R = w
		S = v
		T = e
		U = f
		V = o
		W = l
		X = p
		goto d
	}
	P = aU
	goto M
at:
	m.StepsLeft = c - 1
	cS = Fn4054(m, b, d)
	a = m.M
	c = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		x = d
		y = j
		z = ax
		A = w
		B = v
		C = e
		D = f
		E = h
		F = o
		G = l
		H = p
		I = 3
		goto a
	}
	aU = cS
	goto au
N:
	if f != 0 {
		goto av
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ay = cW
aw:
	if p != 0 {
		goto ax
	}
	cX = *(*int32)(unsafe.Add(a, uint32(v+20)))
	az = cX
ay:
	if b == 0 {
		Y = d
		Z = j
		aa = P
		ab = w
		ac = az
		ad = e
		ae = ay
		af = h
		ag = o
		ah = l
		ai = p
		goto b
	}
	if b&3|P&2048 != 0 {
		Y = d
		Z = j
		aa = P
		ab = w
		ac = az
		ad = e
		ae = ay
		af = h
		ag = o
		ah = l
		ai = p
		goto b
	}
	an = base.B2i32(P&16415 != 16389)
	Q = az
	N = ay
	goto O
av:
	ay = b + 12
	goto aw
ax:
	az = v + 12
	goto ay
P:
	bD = cY
	goto Q
R:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(u == 4) != 0 {
		goto az
	}
aA:
	goto S
az:
	m.StepsLeft = c - 1
	Fn9598(m, b)
	a = m.M
	c = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		x = d
		y = j
		z = an
		A = w
		B = Q
		C = e
		D = N
		E = h
		F = o
		G = l
		H = p
		I = 4
		goto a
	}
	goto aA
T:
	if d <= (N-Q)>>2 {
		goto aB
	}
	if 1073741824 <= uint32(e) {
		bN = d
		bO = j
		bP = an
		bQ = w
		bR = Q
		ba = e
		bS = N
		bT = h
		bU = o
		bV = l
		bW = p
		goto aj
	}
	bE = l - h
	aV = bE >> 4
	aW = 2
	aX = Q + d<<(uint(aW)%32) + (bE-aV)<<(uint(aW)%32)
	aA = e << (uint(aW) % 32)
	if aA == 0 {
		aY = aX
		aZ = aV
		a0 = aA
		goto f
	}
	base.MemoryCopy(m, aX, N, aA)
	aY = aX
	aZ = aV
	a0 = aA
f:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aY - d<<2
	c2 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bF = c2
	bG = aZ
	bH = a0
	goto U
aB:
	aY = N
	aZ = w
	a0 = e
	goto f
V:
	m.StepsLeft = c - 1
	Fn4030(m, b, 0, d, j, O)
	a = m.M
	c = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		x = d
		y = j
		z = O
		A = R
		B = S
		C = T
		D = U
		E = h
		F = V
		G = W
		H = X
		I = 5
		goto a
	}
	goto W
X:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	if bI&8192 == 0 {
		bK = b + 12
		*(*int32)(unsafe.Add(a, uint32(bK))) = h
		bL = bK
		goto Y
	}
	bJ = bI&-4161537 | h<<15
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	aB = bJ
	aC = j
	aD = O
	aE = R
	aF = S
	aG = T
	aH = U
	aI = h
	aJ = V
	aK = W
	aL = X
	goto c
Z:
	m.G0 = ak + 16
	m.StepsLeft = c
	return b
aa:
	m.StepsLeft = c - 1
	Fn5243(m, b)
	a = m.M
	c = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		x = Y
		y = Z
		z = aa
		A = ab
		B = ac
		C = ad
		D = ae
		E = af
		F = ag
		G = ah
		H = ai
		I = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM
	db = *(*int32)(unsafe.Add(a, _consts[35]))
	aN = db
	goto af
ag:
	m.StepsLeft = c - 1
	Fn5099(m, aN, 25253059, ak)
	a = m.M
	c = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		x = aN
		y = a1
		z = a2
		A = a3
		B = a4
		C = a5
		D = a6
		E = aM
		F = a7
		G = a8
		H = a9
		I = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bX = 0
	dg = m.G1
	if dg == 2 {
		goto aC
	}
	bb = 4
	bZ = bX
aD:
	dn = m.G1
	if dn == 2 {
		goto aE
	}
	b0 = bX
aF:
	du = m.G1
	if du == 0 {
		goto aG
	}
	bc = bb
	bd = bZ
aH:
	dx = m.G1
	b1 = 0
	if base.B2i32(dx == b1)|base.B2i32(b0 == b1) != 0 {
		goto aI
	}
aJ:
	dz = m.G1
	if dz == 0 {
		goto aK
	}
aL:
	dJ = m.G1
	if dJ == 1 {
		x = bN
		y = bO
		z = bP
		A = bQ
		B = bR
		C = ba
		D = bS
		E = bT
		F = bU
		G = bV
		H = bW
		I = 8
		goto a
	}
	goto al
aC:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(bY)))
	dm = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	bb = dl
	bZ = dm
	goto aD
aM:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bc
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = bd
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 8
	goto aL
aE:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	b0 = dt
	goto aF
aG:
	dv = m.G0
	aO = dv - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO))) = bb
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = ba
	dw = *(*int32)(unsafe.Add(a, _consts[13]))
	bc = dw
	bd = aO
	goto aH
aI:
	m.StepsLeft = c - 1
	Fn5099(m, bc, 25350671, bd)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aM
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4095(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, aJ, aK, aL, aM, aN, u, aO, aP, aQ, aR, aS, aT, b, E, ad int32
	var A, h, i, aU, aV, aW, aX, aY, aZ, a0, g, a1, ap, a2, a3, d int32
	var a4, B, a5, ae, af, F, G, a6, aq, a7, ar, a8, a9, H, ba, r int32
	var bb, as, bc, bd, I, be, at, bf, bg, J, K, au, av, bh, ag, aw int32
	var ax, bi, bj, ah, ay, L, ai, s, f, bk, bl, bm, az, aA, N, O int32
	var bn, bo, bp, bq, aB, br, aC, aD, aj, bs, P, bt, j, C, bu, bv int32
	var bw, Q, bx, by, bz, bA, aE, R, bB, bC, bD, v, ak, al, w, bE int32
	var bF, bG, e, bH, bI, S, aF, bJ, aG, bK, D, bL, aH, bM, aI, bN int32
	var t, x, am, an, ao, bO, bP, T, U, V, W, X, bQ, Y, Z, aa int32
	var ab, ac, bR, bS, bT, k, l, n, o, p, q, bU, bV, bW, bX, bY int32
	var bZ, y, b0, b1, b2 int32
	z = 0
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	b = l0
	E = l1
	ad = z
	A = z
	h = z
	i = z
i:
	aU = m.G1
	if aU == 2 {
		goto j
	}
	g = z
k:
	a1 = m.G1
	ap = 0
	if base.B2i32(a1 == ap)|base.B2i32(g == ap) != 0 {
		goto l
	}
	d = E
m:
	a4 = m.G1
	if a4 != 0 {
		goto n
	}
	B = base.B2i32(b == 0)
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	F = B
	G = A
q:
	a6 = m.G1
	if F != 0 {
		goto r
	}
	aq = 1
s:
	if aq != 0 {
		goto t
	}
u:
	a9 = m.G1
	if a9 != 0 {
		goto v
	}
	H = base.B2i32(b == d)
w:
	ba = m.G1
	if ba == 0 {
		goto x
	}
	L = H
	ai = G
	s = h
	f = i
y:
	bk = m.G1
	if bk == 0 {
		goto z
	}
	N = L
	O = ai
A:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	bp = m.G1
	if bp == 0 {
		goto D
	}
	aD = N
	aj = O
E:
	bs = m.G1
	if bs != 0 {
		goto F
	}
	P = base.B2i32(f == 0)
G:
	bt = m.G1
	if bt == 0 {
		goto H
	}
	j = P
	C = aj
I:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
	Q = s
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	R = d
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	v = R
	ak = j
	al = C
	w = Q
Q:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	e = ak
S:
	bH = m.G1
	if bH == 0 {
		goto T
	}
	am = v
	an = al
	ao = w
U:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	T = am
	U = e
	V = an
	W = ao
	X = f
b:
	bQ = m.G1
	if bQ == 0 {
		goto X
	}
	Y = T
	Z = U
	aa = V
	ab = W
	ac = X
c:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 7) != 0 {
		goto Y
	}
Z:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b = aO
	E = aT
	ad = aP
	A = aQ
	h = aR
	i = aS
	goto i
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = q
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	m.StepsLeft = c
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
	m.StepsLeft = c - 1
	a2 = Fn7699(m, E, 7, 25170190, 3361)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		k = E
		l = ad
		n = A
		o = h
		p = i
		q = 0
		goto a
	}
	d = a2
	goto m
n:
	B = ad
	goto o
p:
	if B != 0 {
		Y = d
		Z = B
		aa = A
		ab = h
		ac = i
		goto c
	}
	if b&3 != 0 {
		Y = d
		Z = B
		aa = A
		ab = h
		ac = i
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = ae & 2048
	if af != 0 {
		Y = d
		Z = ae
		aa = af
		ab = h
		ac = i
		goto c
	}
	F = base.B2i32(ae&16415 != 16389)
	G = af
	goto q
r:
	aq = a6
	goto s
t:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 1) != 0 {
		goto ab
	}
ac:
	goto u
ab:
	m.StepsLeft = c - 1
	Fn9598(m, b)
	a = m.M
	c = m.StepsLeft
	ar = 1
	a8 = m.G1
	if a8 == ar {
		k = d
		l = F
		n = G
		o = h
		p = i
		q = ar
		goto a
	}
	goto ac
v:
	H = F
	goto w
x:
	if H != 0 {
		T = d
		U = H
		V = G
		W = h
		X = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r&12288 == 0 {
		goto ad
	}
	if r&4096 == 0 {
		K = r
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if I == 0 {
		J = r
		goto d
	}
	if I&3 != 0 {
		J = r
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if be&8 != 0 {
		J = r
		goto d
	}
	at = I + 16
	bf = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bf - 1
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	J = bg
d:
	K = J & -4097
f:
	au = 8192
	*(*int32)(unsafe.Add(a, uint32(b))) = K&-4169729 | au
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av&au != 0 {
		goto ae
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ag = bh
af:
	if K&31 == 26 {
		ah = 0
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ax = 66584576
	if aw&ax != ax {
		goto ag
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi+16))))
	ah = bj - 12
g:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	L = base.B2i32(int32(uint32(ah)>>2) < ag)
	ai = ag
	s = ay
	f = ay & 8192
	goto y
ad:
	bb = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if r&16777216 != 0 {
		goto ah
	}
	as = 16
ai:
	bc = *(*int32)(unsafe.Add(a, uint32(as+b)))
	m.StepsLeft = c - 1
	Fn5863(m, bb, bc<<2)
	a = m.M
	c = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	K = bd
	goto f
ah:
	as = 12
	goto ai
ae:
	ag = int32(uint32(av)>>15) & 127
	goto af
ag:
	ah = int32(uint32(aw)>>17) & 508
	goto g
z:
	if L != 0 {
		aD = L
		aj = ai
		goto E
	}
	if f != 0 {
		goto aj
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bm = *(*int32)(unsafe.Add(a, uint32(d+20)))
	az = bl
	aA = bm
ak:
	N = aA
	O = az
	goto A
aj:
	az = int32(uint32(s)>>15) & 127
	aA = d + 12
	goto ak
B:
	m.StepsLeft = c - 1
	Fn4030(m, b, 0, O, N, b)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		k = d
		l = N
		n = O
		o = s
		p = f
		q = 2
		goto a
	}
	goto C
D:
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if aB&8192 != 0 {
		goto al
	}
	br = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aC = br
am:
	*(*int32)(unsafe.Add(a, uint32(b))) = bq&-4161537 | aC<<15
	m.StepsLeft = c
	return b
al:
	aC = int32(uint32(aB)>>15) & 127
	goto am
F:
	P = aD
	goto G
H:
	if P != 0 {
		v = d
		ak = P
		al = aj
		w = s
		goto Q
	}
	j = int32(uint32(s)>>15) & 127
	C = b + 20
	goto I
J:
	m.StepsLeft = c - 1
	bv = Fn5762(m, j, 4)
	a = m.M
	c = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		k = d
		l = j
		n = C
		o = s
		p = f
		q = 3
		goto a
	}
	Q = bv
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(C))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+16))) = j
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = by & -4169729
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bz&32 != 0 {
		goto an
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aE = bA
ao:
	R = aE
	goto M
an:
	aE = d + 12
	goto ao
N:
	m.StepsLeft = c - 1
	Fn4030(m, b, 0, j, R, b)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		k = R
		l = j
		n = C
		o = Q
		p = f
		q = 4
		goto a
	}
	goto O
P:
	m.StepsLeft = c
	return b
R:
	m.StepsLeft = c - 1
	bF = Fn4052(m, v)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		k = v
		l = ak
		n = al
		o = w
		p = f
		q = 5
		goto a
	}
	e = bF
	goto S
T:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	S = bI & -4169729
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	aF = 20
	bJ = *(*int32)(unsafe.Add(a, uint32(v+aF)))
	*(*int32)(unsafe.Add(a, uint32(b+aF))) = bJ
	aG = 12
	bK = *(*int32)(unsafe.Add(a, uint32(v+aG)))
	*(*int32)(unsafe.Add(a, uint32(b+aG))) = bK
	D = e & 3
	if e == 0 {
		t = S
		x = w
		goto e
	}
	if D != 0 {
		t = S
		x = w
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bL&8 != 0 {
		t = S
		x = w
		goto e
	}
	aH = e + 16
	bM = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = bM + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	t = bN
	x = aI
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = t | 4096
	if e == 0 {
		T = D
		U = e
		V = t
		W = x
		X = f
		goto b
	}
	if D != 0 {
		T = D
		U = e
		V = t
		W = x
		X = f
		goto b
	}
	am = D
	an = t
	ao = x
	goto U
V:
	m.StepsLeft = c - 1
	Fn5669(m, b, e)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		k = am
		l = e
		n = an
		o = ao
		p = f
		q = 6
		goto a
	}
	goto W
X:
	m.StepsLeft = c
	return b
Y:
	m.StepsLeft = c - 1
	Fn5243(m, b)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		k = Y
		l = Z
		n = aa
		o = ab
		p = ac
		q = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4128(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c8, c9, da, db, dc, e, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, c, al, bg, bh, bi, bj, bk, bl, bm, bn, z, do, dp, dq int32
	var dr, ds, dt, du, p, dv, bW, dw, dx, d, dy, bo, bX, dz, bp, bY int32
	var bq, q, am, an, br, dA, bs, bZ, dB, ao, dC, ap, aq, ar, r, as int32
	var dD, b0, b1, b2, s, b3, A, at, b4, b5, au, b6, k, b7, dE, dF int32
	var dG, b8, b9, dH, ca, cb, cc, cd, B, j, ce, av, cf, dI, C, cg int32
	var dJ, dK, ch, ci, cj, dL, ck, cl, dM, aw, ax, ay, az, dN, dO, cm int32
	var dP, aA, dQ, cn, bt, dR, bu, bv, aB, aC, aD, D, aE, E, F, dS int32
	var dT, aF, dU, aG, dV, G, co, dW, cp, cq, l, bw, aH, bx, aI, by int32
	var dX, bz, dY, dZ, d0, d1, d2, bA, d3, d4, d5, bB, cr, bC, d6, d7 int32
	var d8, d9, ea, eb, ec, bD, ed, ee, aJ, ef, cs, eg, eh, H, ei, ct int32
	var ej, ek, cu, bE, el, em, cv, en, eo, cw, cx, cy, ep, eq, er, es int32
	var et, eu, bF, ev, ew, ex, cz, ey, t, ez, cA, aK, I, n, cB, aL int32
	var J, cC, o, eA, cD, bG, K, eB, cE, eC, eD, cF, cG, cH, cI, cJ int32
	var L, aM, N, cK, aN, cL, eE, bH, eF, eG, cM, eH, aO, aP, aQ, aR int32
	var eI, aS, eJ, eK, eL, eM, eN, aT, eO, eP, eQ, eR, f, bI, O, cN int32
	var eS, eT, eU, eV, eW, eX, eY, aU, eZ, u, e0, e1, cO, cP, cQ, P int32
	var Q, e2, bJ, cR, e3, cS, e4, e5, e6, cT, e7, cU, aV, e8, e9, cV int32
	var fa, bK, fb, R, aW, aX, fc, fd, fe, bL, bM, bN, bO, ff, fg, fh int32
	var fi, fj, fk, aY, fl, fm, fn, cW, fo, aZ, fp, cX, bP, fq, a0, a1 int32
	var S, a2, a3, a4, fr, fs, a5, ft, a6, fu, fv, fw, fx, fy, T, fz int32
	var fA, fB, fC, fD, i, v, U, cY, V, fE, fF, fG, fH, fI, fJ, fK int32
	var W, fL, w, fM, fN, cZ, c0, bQ, x, y, fO, a7, bR, bS, fP, c1 int32
	var fQ, fR, c2, fS, c3, fT, c4, a8, fU, fV, c5, fW, X, fX, fY, fZ int32
	var f0, a9, ba, bb, f1, f2, f3, bc, bd, be, bf, f4, f5, f6, f7, f8 int32
	var f9, Y, ga, gb, gc, c6, gd, bT, ge, bU, gf, c7, bV, gg, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, gh, gi, gj, gk, gl, gm int32
	var g, gn, gp, gq int32
	_ = em
	h = 0
	c8 = m.G1
	if c8 == 2 {
		goto s
	}
	c = l0
	al = l1
	bg = h
	bh = h
	bi = h
	bj = h
	bk = h
	bl = h
	bm = h
	bn = h
	z = h
t:
	do = m.G1
	if do == 2 {
		goto u
	}
	p = h
v:
	dv = m.G1
	bW = 0
	if base.B2i32(dv == bW)|base.B2i32(p == bW) != 0 {
		goto w
	}
	d = bj
x:
	dy = m.G1
	if dy == 0 {
		goto y
	}
	bq = al
	q = bg
	am = bh
	an = bi
	br = bk
z:
	dA = m.G1
	if dA == 0 {
		goto A
	}
	ap = bq
	aq = br
	ar = bl
	r = bm
	as = bn
B:
	dD = m.G1
	if dD == 0 {
		goto C
	}
	b2 = ap
	s = an
	b3 = ar
	A = as
	at = z
D:
	b4 = b2
	b5 = q
	au = am
	b6 = aq
	k = b3
	b7 = r
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = m.G1
	if dE == 0 {
		goto F
	}
	cb = b4
	cc = b5
	cd = au
	B = b6
G:
	j = cb
	ce = cc
	av = cd
	cf = b7
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = m.G1
	if dI == 0 {
		goto I
	}
	aw = j
	ax = ce
	ay = av
	az = cf
J:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(p == 1) != 0 {
		goto K
	}
	aA = ax
L:
	dQ = m.G1
	if dQ == 0 {
		goto M
	}
	bt = aA
N:
	dR = m.G1
	if dR == 0 {
		bU = bt
		goto g
	}
	bu = aw
	bv = bt
	aB = ay
	aC = s
	aD = B
	D = k
	aE = az
	E = A
	F = at
h:
	dS = m.G1
	if dS == 0 {
		goto O
	}
	l = c
	bw = bu
	aH = bv
	bx = aB
	aI = aC
	by = aD
P:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(p == 2) != 0 {
		goto Q
	}
	t = bw
R:
	ez = m.G1
	if ez == 0 {
		goto S
	}
	cA = t
	aK = D
	I = aE
T:
	n = cA
	cB = aH
	aL = bx
	J = aI
	cC = d
	o = by
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = m.G1
	if eA == 0 {
		goto V
	}
	bG = cB
	K = cC
W:
	eB = m.G1
	if eB == 0 {
		goto X
	}
	cH = n
	cI = bG
	cJ = aL
	L = J
	aM = o
Y:
	N = cH
	cK = cI
	aN = cJ
	cL = K
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = m.G1
	if eE == 0 {
		goto aa
	}
	aO = N
	aP = cK
	aQ = aN
	aR = cL
ab:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(p == 3) != 0 {
		goto ac
	}
	aZ = aP
ad:
	fp = m.G1
	if fp == 0 {
		goto ae
	}
	bP = aZ
af:
	fq = m.G1
	if fq == 0 {
		bU = bP
		goto g
	}
	a0 = aO
	a1 = bP
	S = aQ
	a2 = L
	a3 = aR
	a4 = aM
i:
	fr = m.G1
	if fr == 0 {
		goto ag
	}
	a5 = a1
ah:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(p == 4) != 0 {
		goto ai
	}
	bT = a5
aj:
	ge = m.G1
	if ge == 0 {
		goto ak
	}
	bU = bT
g:
	gf = m.G1
	if gf != 0 {
		goto al
	}
	c7 = 6
am:
	bV = c7
j:
	gg = m.G1
	if gg == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 44
	dc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	de = *(*int32)(unsafe.Add(a, uint32(e)+8))
	df = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	di = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = dd
	al = dn
	bg = de
	bh = df
	bi = dg
	bj = dh
	bk = di
	bl = dj
	bm = dk
	bn = dl
	z = dm
	goto t
a:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = ak
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aj
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 44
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
	p = du
	goto v
w:
	m.StepsLeft = b - 1
	dw = Fn7699(m, al, 7, 25170190, 3361)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		Z = c
		aa = al
		ab = bg
		ac = bh
		ad = bi
		ae = bj
		af = bk
		ag = bl
		ah = bm
		ai = bn
		aj = z
		ak = 0
		goto a
	}
	d = dw
	goto x
y:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = bo & 8192
	if bX != 0 {
		goto ao
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bp = dz
ap:
	bY = 0
	bq = bp
	q = bY
	am = bo
	an = bX
	br = base.B2i32(bp == bY)
	goto z
ao:
	bp = int32(uint32(bo)>>15) & 127
	goto ap
A:
	if br != 0 {
		bV = q
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = bs & 8192
	if bZ != 0 {
		goto aq
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ao = dB
ar:
	dC = base.B2i32(ao == 0)
	if ao == 0 {
		bV = q
		goto j
	}
	ap = base.B2i32(16 < bq)
	aq = bs
	ar = bZ
	r = ao
	as = dC
	goto B
aq:
	ao = int32(uint32(bs)>>15) & 127
	goto ar
C:
	if ap != 0 {
		bu = ap
		bv = q
		aB = am
		aC = an
		aD = aq
		D = ar
		aE = r
		E = as
		F = z
		goto h
	}
	b0 = base.B2i32(16 < r)
	if 16 < r {
		bu = b0
		bv = q
		aB = am
		aC = an
		aD = aq
		D = ar
		aE = r
		E = as
		F = z
		goto h
	}
	b1 = 12
	b2 = b0
	s = d + b1
	b3 = 0
	A = c + b1
	at = c + 20
	goto D
F:
	if au&8192 == 0 {
		goto as
	}
	if k < int32(uint32(au)>>15)&127 {
		b8 = A
		goto k
	}
	m.StepsLeft = b
	return 0
k:
	b9 = k << 2
	dH = *(*int32)(unsafe.Add(a, uint32(b8+b9)))
	ca = 0
	cb = ca
	cc = b9
	cd = ca
	B = dH
	goto G
at:
	dG = *(*int32)(unsafe.Add(a, uint32(at)))
	b8 = dG
	goto k
as:
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	if k < dF {
		goto at
	}
	m.StepsLeft = b
	return 0
I:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&8192 == 0 {
		goto au
	}
	ch = base.B2i32(uint32(j) < uint32(int32(uint32(C)>>15)&127))
	if uint32(j) < uint32(int32(uint32(C)>>15)&127) {
		ck = s
		cl = ch
		goto l
	}
	ci = s
	cj = ch
av:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = j
	b5 = ci
	au = dL
	b6 = B
	k = k + 1
	b7 = cj
	goto E
l:
	dM = *(*int32)(unsafe.Add(a, uint32(ck+av)))
	aw = j + 1
	ax = dM
	ay = av + 4
	az = cl
	goto J
au:
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	dJ = base.B2i32(cg <= j)
	if cg <= j {
		ci = dJ
		cj = C
		goto av
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ck = dK
	cl = C
	goto l
K:
	m.StepsLeft = b - 1
	dO = Fn4108(m, B, ax)
	a = m.M
	b = m.StepsLeft
	cm = 1
	dP = m.G1
	if dP == cm {
		Z = c
		aa = aw
		ab = ax
		ac = ay
		ad = s
		ae = d
		af = B
		ag = k
		ah = az
		ai = A
		aj = at
		ak = cm
		goto a
	}
	aA = dO
	goto L
M:
	cn = base.B2i32(aA == 0)
	if aA == 0 {
		j = aw
		ce = cn
		av = ay
		cf = az
		goto H
	}
	bt = cn
	goto N
O:
	if aC != 0 {
		goto aw
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aF = dT
ax:
	if D != 0 {
		goto ay
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aG = dU
az:
	dV = base.B2i32(aG < aF)
	if aG < aF {
		goto aA
	}
	G = c
aB:
	co = *(*int32)(unsafe.Add(a, uint32(G)))
	if co&8192 != 0 {
		goto aC
	}
	dW = *(*int32)(unsafe.Add(a, uint32(G+12)))
	cp = dW
aD:
	if aG < aF {
		goto aE
	}
	cq = d
aF:
	l = cq
	bw = dV
	aH = cp
	bx = 0
	aI = G
	by = G + 12
	goto P
aw:
	aF = int32(uint32(aB)>>15) & 127
	goto ax
ay:
	aG = int32(uint32(aD)>>15) & 127
	goto az
aA:
	G = d
	goto aB
aC:
	cp = int32(uint32(co)>>15) & 127
	goto aD
aE:
	cq = c
	goto aF
Q:
	bz = 0
	dY = m.G1
	if dY == 2 {
		goto aG
	}
	bB = aH
	cr = bz
	bC = bz
aH:
	d6 = m.G1
	if d6 == 2 {
		goto aI
	}
	bD = bz
aJ:
	ed = m.G1
	if ed == 0 {
		goto aK
	}
	aJ = cr
aL:
	ef = m.G1
	cs = 0
	if base.B2i32(ef == cs)|base.B2i32(bD == cs) != 0 {
		goto aM
	}
	H = aJ
aN:
	ei = m.G1
	if ei == 0 {
		goto aO
	}
	bE = bC
aP:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(bD == 1) != 0 {
		goto aQ
	}
aR:
	eo = m.G1
	if eo == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ey = m.G1
	if ey == 1 {
		Z = l
		aa = bw
		ab = aH
		ac = bx
		ad = aI
		ae = d
		af = by
		ag = D
		ah = aE
		ai = E
		aj = F
		ak = 2
		goto a
	}
	t = cz
	goto R
aG:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 12
	d2 = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bA)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	bB = d3
	cr = d5
	bC = d4
	goto aH
n:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = cy
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bB
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = cx
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	cz = 0
	goto m
aI:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bD = ec
	goto aJ
aK:
	ee = *(*int32)(unsafe.Add(a, _consts[36]))
	aJ = ee
	goto aL
aM:
	m.StepsLeft = b - 1
	eg = Fn5675(m, aJ, 24, 27874220)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		cw = aJ
		cx = bC
		cy = 0
		goto n
	}
	H = eg
	goto aN
aO:
	ct = H + 20
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	if ej&1 != 0 {
		goto aT
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = ek
aU:
	bE = cu
	goto aP
aT:
	cu = ct
	goto aU
aQ:
	m.StepsLeft = b - 1
	em = Fn9503(m, bE, 27874292, bB)
	a = m.M
	b = m.StepsLeft
	cv = 1
	en = m.G1
	if en == cv {
		cw = H
		cx = bE
		cy = cv
		goto n
	}
	goto aR
aS:
	cz = H
	goto m
S:
	if t == 0 {
		goto o
	}
	if t&3 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 0
o:
	cA = 0
	aK = aI + 20
	I = t
	goto T
V:
	cD = *(*int32)(unsafe.Add(a, uint32(J)))
	bG = cD & 8192
	K = cD
	goto W
X:
	if bG == 0 {
		goto aV
	}
	if uint32(n) < uint32(int32(uint32(K)>>15)&127) {
		a0 = n
		a1 = o
		S = aL
		a2 = J
		a3 = K
		a4 = o
		goto i
	}
	cF = o
aW:
	cG = 0
	cH = cG
	cI = cF
	cJ = cG
	L = l + 12
	aM = l + 20
	goto Y
aV:
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	eC = base.B2i32(cE <= n)
	if cE <= n {
		cF = eC
		goto aW
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aK)))
	a0 = n
	a1 = eD
	S = aL
	a2 = J
	a3 = K
	a4 = o
	goto i
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if bH&8192 == 0 {
		goto aX
	}
	if uint32(N) < uint32(int32(uint32(bH)>>15)&127) {
		cM = L
		goto p
	}
	m.StepsLeft = b
	return 0
p:
	eH = *(*int32)(unsafe.Add(a, uint32(cM+aN)))
	aO = N + 1
	aP = eH
	aQ = aN + 4
	aR = bH
	goto ab
aY:
	eG = *(*int32)(unsafe.Add(a, uint32(aM)))
	cM = eG
	goto p
aX:
	eF = *(*int32)(unsafe.Add(a, uint32(L)))
	if N < eF {
		goto aY
	}
	m.StepsLeft = b
	return 0
ac:
	aS = 0
	eJ = m.G1
	if eJ == 2 {
		goto aZ
	}
	f = I
	bI = aP
	O = aS
	cN = aS
a0:
	eS = m.G1
	if eS == 2 {
		goto a1
	}
	aU = aS
a2:
	eZ = m.G1
	if eZ != 0 {
		goto a3
	}
	u = base.B2i32(f == 0)
a4:
	e0 = m.G1
	if e0 == 0 {
		goto a5
	}
	cQ = aS
	P = O
	Q = u
a6:
	e2 = m.G1
	if e2 == 0 {
		goto a7
	}
a8:
	e3 = m.G1
	cS = 0
	if base.B2i32(e3 == cS)|base.B2i32(aU == cS) != 0 {
		goto a9
	}
ba:
	e5 = m.G1
	if e5 == 0 {
		goto bb
	}
bc:
	e6 = m.G1
	if e6 == 0 {
		goto bd
	}
	aV = f
be:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(aU == 1) != 0 {
		goto bf
	}
	bK = aV
bg:
	fb = m.G1
	if fb == 0 {
		goto bh
	}
	R = bK
	aW = P
	aX = Q
d:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aU == 2) != 0 {
		goto bi
	}
bj:
	fe = m.G1
	if fe == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fo = m.G1
	if fo == 1 {
		Z = l
		aa = aO
		ab = aP
		ac = aQ
		ad = L
		ae = aR
		af = aM
		ag = aK
		ah = I
		ai = E
		aj = F
		ak = 3
		goto a
	}
	aZ = cW
	goto ad
aZ:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 16
	eN = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(aT)))
	eP = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	f = eO
	bI = eP
	O = eR
	cN = eQ
	goto a0
e:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = bO
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bL
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bM
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 16
	cW = 0
	goto q
a1:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	aU = eY
	goto a2
a3:
	u = cN
	goto a4
a5:
	if u != 0 {
		R = f
		aW = O
		aX = u
		goto d
	}
	if f&3 != 0 {
		R = f
		aW = O
		aX = u
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if e1&31 != 12 {
		R = f
		aW = O
		aX = u
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f+16)))
	cP = cO & -2
	cQ = cP
	P = cO
	Q = cP
	goto a6
a7:
	bJ = cQ
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bJ == 27874220 {
		goto bc
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bJ+52)))
	if cR != 0 {
		bJ = cR
		goto bl
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5139(m, Q, 27874220)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		bL = f
		bM = P
		bN = Q
		bO = 0
		goto e
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	cT = f + 20
	if P&1 != 0 {
		goto bm
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = e7
bn:
	aV = cU
	goto be
bm:
	cU = cT
	goto bn
bf:
	m.StepsLeft = b - 1
	e9 = Fn9511(m, aV, bI)
	a = m.M
	b = m.StepsLeft
	cV = 1
	fa = m.G1
	if fa == cV {
		bL = aV
		bM = P
		bN = Q
		bO = cV
		goto e
	}
	bK = e9
	goto bg
bh:
	cW = base.B2i32(bK != 0)
	goto q
bi:
	m.StepsLeft = b - 1
	Fn5140(m, R, 25185429)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		bL = R
		bM = aW
		bN = aX
		bO = 2
		goto e
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cX = base.B2i32(aZ == 0)
	if aZ == 0 {
		N = aO
		cK = cX
		aN = aQ
		cL = aR
		goto Z
	}
	bP = cX
	goto af
ag:
	fs = *(*int32)(unsafe.Add(a, uint32(a1+S)))
	a5 = fs
	goto ah
ai:
	a6 = 0
	fu = m.G1
	if fu == 2 {
		goto bo
	}
	i = I
	v = a5
	U = a6
	cY = a6
	V = a6
bp:
	fE = m.G1
	if fE == 2 {
		goto bq
	}
	W = a6
br:
	fL = m.G1
	if fL != 0 {
		goto bs
	}
	w = base.B2i32(i == 0)
bt:
	fM = m.G1
	if fM == 0 {
		goto bu
	}
	bQ = U
	x = w
	y = V
bv:
	fO = m.G1
	if fO == 0 {
		goto bw
	}
	bS = bQ
bx:
	fP = m.G1
	c1 = 0
	if base.B2i32(fP == c1)|base.B2i32(W == c1) != 0 {
		goto by
	}
bz:
	fR = m.G1
	if fR == 0 {
		goto bA
	}
	c2 = bS
bB:
	fS = m.G1
	if fS == 0 {
		goto bC
	}
	a8 = c2
bD:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(W == 1) != 0 {
		goto bE
	}
	X = a8
bF:
	fX = m.G1
	if fX == 0 {
		goto bG
	}
bH:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(W == 2) != 0 {
		goto bI
	}
b:
	f0 = m.G1
	if f0 == 0 {
		goto bJ
	}
	a9 = X
	ba = x
	bb = y
f:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(W == 3) != 0 {
		goto bK
	}
bL:
	f3 = m.G1
	if f3 == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gd = m.G1
	if gd == 1 {
		Z = l
		aa = a0
		ab = a5
		ac = S
		ad = a2
		ae = a3
		af = a4
		ag = aK
		ah = I
		ai = E
		aj = F
		ak = 4
		goto a
	}
	bT = c6
	goto aj
bo:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 20
	fy = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(T)))
	fA = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(T)+16))
	fD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	i = fz
	v = fD
	U = fA
	cY = fB
	V = fC
	goto bp
c:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = bf
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = i
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = be
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 20
	c6 = 0
	goto r
bq:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	W = fK
	goto br
bs:
	w = cY
	goto bt
bu:
	if w != 0 {
		a9 = U
		ba = w
		bb = V
		goto f
	}
	if i&3 != 0 {
		a9 = U
		ba = w
		bb = V
		goto f
	}
	fN = *(*int32)(unsafe.Add(a, uint32(i)))
	if fN&31 != 12 {
		a9 = U
		ba = w
		bb = V
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	c0 = cZ & -2
	bQ = c0
	x = c0
	y = cZ
	goto bv
bw:
	a7 = bQ
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a7 == 27874220 {
		c2 = a7
		goto bB
	}
	bR = *(*int32)(unsafe.Add(a, uint32(a7+52)))
	if bR != 0 {
		a7 = bR
		goto bN
	}
	bS = bR
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5139(m, x, 27874220)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		bc = bS
		bd = x
		be = y
		bf = 0
		goto c
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	c3 = i + 20
	if y&1 != 0 {
		goto bO
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = fT
bP:
	a8 = c4
	goto bD
bO:
	c4 = c3
	goto bP
bE:
	m.StepsLeft = b - 1
	fV = Fn9513(m, a8, v)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	fW = m.G1
	if fW == c5 {
		bc = a8
		bd = x
		be = y
		bf = c5
		goto c
	}
	X = fV
	goto bF
bG:
	if X != 0 {
		goto b
	}
	if v == 0 {
		goto b
	}
	if v&3 != 0 {
		goto b
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5669(m, i, v)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		bc = X
		bd = x
		be = y
		bf = 2
		goto c
	}
	goto b
bJ:
	c6 = base.B2i32(X == 0)
	goto r
bK:
	m.StepsLeft = b - 1
	Fn5140(m, i, 25185429)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		bc = a9
		bd = ba
		be = bb
		bf = 3
		goto c
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	n = a0 + 1
	cB = bT
	aL = S + 4
	J = a2
	cC = a3
	o = a4
	goto U
al:
	c7 = bU
	goto am
an:
	m.StepsLeft = b
	return bV
}
func Fn4339(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bl, bm, bn, bo, bp, l, bq, br, bs, bt, bu, bv, bw, e, c int32
	var v, aM, O, w, aN, bx, by, bz, bA, bB, bC, bD, x, bE, bF, aO int32
	var P, d, bG, aP, n, bH, aQ, bI, bJ, aR, ap, Q, y, r, R, aS int32
	var bK, aq, o, bL, bM, z, aT, ar, as, S, bN, aU, bO, bP, bQ, aV int32
	var A, T, f, h, bR, at, au, bS, av, aw, B, U, C, D, bT, V int32
	var bU, bV, bW, aW, bX, aX, E, bY, bZ, aY, aZ, W, ax, b0, ay, az int32
	var a0, a1, aA, aB, aC, aD, b1, b2, b3, g, b4, a2, a3, b5, b6, aE int32
	var a4, s, aF, p, X, a5, a6, a7, b7, aG, b8, Y, Z, aH, aI, b9 int32
	var a8, aa, ab, ac, F, ca, cb, a9, G, t, H, ad, ae, af, I, cc int32
	var cd, ce, ba, J, bb, aJ, u, cf, K, ag, cg, ch, bc, aK, bd, L int32
	var N, be, bf, bg, aL, ci, bh, bi, bj, bk, i, j, cj, ah, ai, aj int32
	var ak, al, am, an, ao, ck, cl, cm, cn, co, cp, q, cq, cr, cs int32
	k = 0
	bl = m.G1
	if bl == 2 {
		goto j
	}
	e = l0
	c = l1
	v = k
	aM = k
	O = k
	w = k
	aN = k
k:
	bx = m.G1
	if bx == 2 {
		goto l
	}
	x = k
m:
	bE = m.G1
	if bE == 0 {
		goto n
	}
	P = aM
	d = aN
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	Q = v
	y = P
	r = O
	R = w
	aS = k
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	ar = Q
	as = y
	S = R
s:
	bN = m.G1
	aU = 0
	if base.B2i32(bN == aU)|base.B2i32(x == aU) != 0 {
		goto t
	}
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	aV = r
w:
	A = ar
	T = as
	f = aV
	h = S
e:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	B = A
	U = T
	C = f
	D = h
c:
	bT = m.G1
	if bT != 0 {
		goto y
	}
	V = base.B2i32(c&1 == 0)
z:
	bU = m.G1
	if V|bU != 0 {
		goto A
	}
	E = c >> 1
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	aY = E
	aZ = V
	W = C
	ax = D
D:
	b0 = m.G1
	if b0 == 0 {
		goto E
	}
	a0 = aY
	a1 = aZ
F:
	aA = a0
	aB = a1
	aC = W
	aD = ax
G:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(x == 2) != 0 {
		goto H
	}
	g = aA
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	Y = g
	Z = aB
	aH = aC
	aI = aD
f:
	b9 = m.G1
	if b9 != 0 {
		goto K
	}
	a8 = Y - int32(uint32(base.I32_clz(Z))>>3)
L:
	aa = Z
	ab = aH
	ac = aI
	F = a8
g:
	ca = m.G1
	if ca == 0 {
		goto M
	}
	G = e
	t = c
	H = F
	ad = aa
	ae = ab
	af = ac
	I = d
d:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(x == 3) != 0 {
		goto N
	}
	ba = H
O:
	J = G
	bb = t
	aJ = ba
	u = I
P:
	cf = m.G1
	if cf != 0 {
		goto Q
	}
	K = int32(uint32(aJ) >> 5)
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if ag&16384 == 0 {
		goto R
	}
	if uint32(K) < uint32(int32(uint32(ag)>>15)&511) {
		goto S
	}
T:
	if ag&8192 != 0 {
		goto U
	}
	bc = 3
V:
	i = u
	j = bc
a:
	cj = m.G1
	if cj == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 28
	bp = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	br = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = bq
	c = bw
	v = br
	aM = bs
	O = bt
	w = bu
	aN = bv
	goto k
b:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ao
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = an
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 28
	m.StepsLeft = b
	return 0
l:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	x = bD
	goto m
n:
	bF = m.G0
	aO = bF - 16
	m.G0 = aO
	P = base.B2i32(c == 0)
	d = aO
	goto o
p:
	if P != 0 {
		B = v
		U = P
		C = O
		D = w
		goto c
	}
	aP = c & 3
	if aP != 0 {
		B = v
		U = aP
		C = O
		D = w
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = base.B2i32(n&31 != 10)
	if n&31 != 10 {
		B = v
		U = bH
		C = n
		D = w
		goto c
	}
	if n&8192 == 0 {
		i = d
		j = 1
		goto a
	}
	aQ = n & 16384
	if aQ != 0 {
		goto X
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aR = bI
	ap = bJ
Y:
	Q = aR
	y = ap
	r = n
	R = base.B2i32(ap == 0)
	aS = aQ
	goto q
X:
	aR = c + 12
	ap = int32(uint32(n)>>15) & 511
	goto Y
r:
	if R != 0 {
		A = Q
		T = y
		f = r
		h = R
		goto e
	}
	aq = y<<2 + Q - 4
	o = y
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 1 {
		goto aa
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bL == 0 {
		aq = aq - 4
		o = o - 1
		goto Z
	}
aa:
	if aS == 0 {
		goto ab
	}
	z = int32(uint32(r)>>15) & 511
ac:
	aT = base.B2i32(uint32(z) <= uint32(o))
	if uint32(z) <= uint32(o) {
		A = z
		T = aT
		f = r
		h = o
		goto e
	}
	ar = z
	as = aT
	S = o
	goto s
ab:
	bM = *(*int32)(unsafe.Add(a, uint32(c+12)))
	z = bM
	goto ac
t:
	m.StepsLeft = b - 1
	Fn4247(m, c, S)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		ah = e
		ai = c
		aj = ar
		ak = as
		al = r
		am = S
		an = d
		ao = 0
		goto b
	}
	goto u
v:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = bQ
	goto w
x:
	if f&16384 == 0 {
		goto ad
	}
	aw = f & 16744448
	if aw != 0 {
		aY = A
		aZ = aw
		W = f
		ax = h
		goto D
	}
	G = e
	t = c
	H = A
	ad = aw
	ae = f
	af = h
	I = d
	goto d
ad:
	at = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if at == 0 {
		G = e
		t = c
		H = at
		ad = T
		ae = f
		af = h
		I = d
		goto d
	}
	au = at << 2
	bS = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = *(*int32)(unsafe.Add(a, uint32(au+bS-4)))
	if av == 0 {
		aA = au
		aB = av
		aC = f
		aD = h
		goto G
	}
	Y = au
	Z = av
	aH = f
	aI = h
	goto f
y:
	V = U
	goto z
A:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(x == 1) != 0 {
		goto ae
	}
	aX = B
af:
	E = aX
	goto B
ae:
	m.StepsLeft = b - 1
	bW = Fn7484(m, c)
	a = m.M
	b = m.StepsLeft
	aW = 1
	bX = m.G1
	if bX == aW {
		ah = e
		ai = c
		aj = B
		ak = V
		al = C
		am = D
		an = d
		ao = aW
		goto b
	}
	aX = bW
	goto af
C:
	bZ = base.B2i32(0 <= E)
	if 0 <= E {
		J = e
		bb = bZ
		aJ = E
		u = d
		goto P
	}
	i = d
	j = 1
	goto a
E:
	ay = int32(uint32(W)>>13) & 2044
	az = *(*int32)(unsafe.Add(a, uint32(ay+c+8)))
	if az != 0 {
		Y = ay
		Z = az
		aH = W
		aI = ax
		goto f
	}
	a0 = ay
	a1 = az
	goto F
H:
	m.StepsLeft = b - 1
	b2 = Fn7704(m, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		ah = e
		ai = c
		aj = aA
		ak = aB
		al = aC
		am = aD
		an = d
		ao = 2
		goto b
	}
	g = b2
	goto I
J:
	if g&1 != 0 {
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a3&16384 == 0 {
		goto ah
	}
	aE = g + 12
	a4 = int32(uint32(a3)>>15) & 511
ai:
	s = aE
	aF = a4<<2 + aE
aj:
	p = aF
	X = s - aF
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(s) {
		aG = X
		goto al
	}
	a5 = 4
	a6 = X + a5
	a7 = p - a5
	b7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if b7 == 0 {
		p = a7
		X = a6
		goto ak
	}
	aG = a6
al:
	if p == s {
		aa = p
		ab = s
		ac = aG
		F = 0
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(p-4)))
	aa = p
	ab = s
	ac = aG
	F = 0 - (X + int32(uint32(base.I32_clz(b8))>>3))
	goto g
ag:
	a2 = g >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g>>1 ^ a2 - a2
	s = d + 12
	aF = d + 16
	goto aj
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	b6 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aE = b5
	a4 = b6
	goto ai
K:
	a8 = Y
	goto L
M:
	if uint32(F) < 5 {
		G = e
		t = c
		H = F
		ad = aa
		ae = ab
		af = ac
		I = d
		goto d
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cb&32 != 0 {
		goto am
	}
	a9 = 3
an:
	i = d
	j = a9
	goto a
am:
	a9 = 1
	goto an
N:
	m.StepsLeft = b - 1
	cd = Fn4288(m, t, 25249283)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		ah = G
		ai = t
		aj = H
		ak = ad
		al = ae
		am = af
		an = I
		ao = 3
		goto b
	}
	ba = cd
	goto O
Q:
	bk = bb
ao:
	i = u
	j = bk
	goto a
h:
	bd = 1
	L = bd << (uint(aJ) % 32)
	N = *(*int32)(unsafe.Add(a, uint32(aK+K<<2)))
	if L&N != 0 {
		goto ap
	}
	be = bd
aq:
	if ag&8192 != 0 {
		i = u
		j = be
		goto a
	}
	if N&(L-1) == 0 {
		goto ar
	}
	if L&N != 0 {
		goto as
	}
	bf = 3
at:
	i = u
	j = bf
	goto a
S:
	aK = J + 12
	goto h
R:
	cg = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if uint32(cg) <= uint32(K) {
		goto T
	}
	ch = *(*int32)(unsafe.Add(a, uint32(J+16)))
	aK = ch
	goto h
U:
	bc = 1
	goto V
ap:
	be = 3
	goto aq
i:
	if L&N != 0 {
		goto au
	}
	bj = 1
av:
	bk = bj
	goto ao
aw:
	bg = K
	aL = aK
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ci == 0 {
		goto ay
	}
	if L&N != 0 {
		goto az
	}
	bi = 3
aA:
	i = u
	j = bi
	goto a
ar:
	if K == 0 {
		goto i
	}
	goto aw
as:
	bf = 1
	goto at
ay:
	bh = bg - 1
	if bh != 0 {
		bg = bh
		aL = aL + 4
		goto ax
	}
	goto i
az:
	bi = 1
	goto aA
au:
	bj = 3
	goto av
W:
	m.G0 = i + 16
	m.StepsLeft = b
	return j
}
func Fn4473(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, cK, cL, cM, cN, cO, j, cP, cQ, cR, cS, cT, cU, cV, cW, d int32
	var k, bs, r, l, n, bt, e, cX, cY, cZ, c0, c1, c2, c3, o, c4 int32
	var c5, bu, B, f, c6, c7, c8, Z, c9, a0, bv, a1, da, bw, a2, db int32
	var dc, dd, de, df, bx, dg, dh, by, bz, di, dj, dk, dl, dm, dn, do int32
	var bA, dp, dq, bB, dr, aa, ab, ds, dt, bC, ac, du, bD, dv, dw, bE int32
	var a3, dx, dy, dz, dA, dB, dC, dD, bF, dE, dF, dG, bG, dH, g, dI int32
	var dJ, bH, dK, bI, C, ad, dL, ae, dM, dN, af, R, S, dO, dP, bJ int32
	var dQ, ag, dR, bK, dS, bL, bM, D, ah, ai, aj, bN, dT, bO, a4, ak int32
	var al, a5, am, dU, bP, bQ, a6, an, s, dV, bR, c, bS, bT, ao, E int32
	var dW, bU, ap, F, dX, a7, dY, a8, bV, bW, a9, G, dZ, ba, d0, d1 int32
	var d2, d3, d4, bX, d5, d6, bY, bZ, d7, d8, d9, ea, eb, ec, ed, b0 int32
	var ee, ef, b1, eg, aq, ar, eh, ei, b2, as, ej, b3, ek, el, b4, bb int32
	var em, en, eo, ep, eq, er, es, b5, et, eu, ev, b6, ew, h, ex, ey int32
	var ez, eA, b7, H, at, eB, au, eC, eD, av, T, U, eE, eF, eG, aw int32
	var eH, b8, eI, b9, ca, I, ax, ay, az, eJ, cb, cc, cd, ce, J, K int32
	var L, aA, eK, eL, cf, cg, ch, aB, N, V, t, eM, eN, aC, eO, bc int32
	var bd, ci, cj, be, O, eP, bf, eQ, eR, eS, eT, eU, ck, eV, eW, cl int32
	var cm, eX, eY, eZ, e0, e1, e2, e3, cn, e4, e5, co, e6, aD, aE, e7 int32
	var e8, cp, aF, e9, cq, fa, fb, cr, bg, fc, fd, fe, ff, fg, fh, fi int32
	var cs, fj, fk, fl, ct, fm, i, fn, fo, cu, fp, cv, P, aG, fq, aH int32
	var fr, fs, aI, W, X, ft, fu, fv, aJ, fw, cw, fx, cx, cy, Q, aK int32
	var aL, aM, cz, fy, cA, aN, aO, aP, aQ, aR, fz, bh, cB, bi, bj, bk int32
	var bl, bm, aS, fA, aT, aU, aV, aW, aX, aY, fB, cC, fC, fD, fE, fF int32
	var fG, bn, fH, fI, fJ, Y, bo, cD, fK, fL, fM, fN, fO, fP, fQ, bp int32
	var fR, fS, aZ, cE, fT, cF, cG, fU, fV, fW, fX, bq, fY, cH, fZ, f0 int32
	var cI, cJ, f1, f2, f3, f4, f5, f6, br, f7, f8, f9, ga, gb, u, v int32
	var w, x, y, z, A, gc, gd, ge, gf, gg, gh, p, gi, gj, gk int32
	q = 0
	cK = m.G1
	if cK == 2 {
		goto u
	}
	d = l0
	k = l1
	bs = q
	r = q
	l = q
	n = q
	bt = q
	e = q
v:
	cX = m.G1
	if cX == 2 {
		goto w
	}
	o = q
x:
	c4 = m.G1
	if c4 == 0 {
		goto y
	}
	B = bs
	f = bt
z:
	c6 = m.G1
	if c6 == 0 {
		goto A
	}
	Z = B
B:
	c9 = m.G1
	if c9 == 0 {
		goto C
	}
	a1 = Z
D:
	da = m.G1
	bw = 0
	if base.B2i32(da == bw)|base.B2i32(o == bw) != 0 {
		goto E
	}
	g = r
F:
	dI = m.G1
	if dI == 0 {
		goto G
	}
	C = a1
	ad = l
H:
	dL = m.G1
	if dL == 0 {
		goto I
	}
	af = g
	R = ad
	S = e
J:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(o == 1) != 0 {
		goto K
	}
	ag = af
L:
	dR = m.G1
	if dR == 0 {
		goto M
	}
	bL = C
	bM = ag
N:
	D = bL
	ah = bM
	ai = R
	aj = S
b:
	if D != 0 {
		goto O
	}
	bN = d + 16
P:
	dT = m.G1
	if dT != 0 {
		goto Q
	}
	bO = bN
R:
	a4 = D
	ak = ah
	al = ai
	a5 = aj
	am = bO
g:
	dU = m.G1
	if dU == 0 {
		goto S
	}
	a6 = am
	an = a4
	s = a5
T:
	dV = m.G1
	if an != 0 {
		goto U
	}
	bR = 1
V:
	if bR == 0 {
		bi = a6
		bj = an
		bk = ak
		bl = al
		bm = n
		aS = s
		goto h
	}
	c = a6
	bS = an
	bT = ak
	ao = al
	E = n
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = m.G1
	if dW == 0 {
		goto X
	}
	ap = bS
	F = bT
Y:
	dX = m.G1
	if dX == 0 {
		goto Z
	}
	a7 = ap
aa:
	dY = m.G1
	if dY == 0 {
		goto ab
	}
	a9 = a7
	G = ao
ac:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(o == 2) != 0 {
		goto ad
	}
	h = F
ae:
	ex = m.G1
	if ex == 0 {
		goto af
	}
	H = a9
	at = E
ag:
	eB = m.G1
	if eB == 0 {
		goto ah
	}
	av = h
	T = G
	U = at
ai:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(o == 3) != 0 {
		goto aj
	}
	aw = av
ak:
	eH = m.G1
	if eH == 0 {
		goto al
	}
	b9 = H
	ca = aw
am:
	I = b9
	ax = ca
	ay = T
	az = U
c:
	eJ = m.G1
	if eJ != 0 {
		goto an
	}
	cb = c + 16
	if I != 0 {
		goto ao
	}
	cc = cb
ap:
	cd = cb
	ce = cc
aq:
	J = cd
	K = ay
	L = az
	aA = ce
i:
	eK = m.G1
	if eK == 0 {
		goto ar
	}
	aB = aA
	N = J
	V = K
	t = L
d:
	eM = m.G1
	if eM == 0 {
		goto as
	}
	aC = aB
at:
	eO = m.G1
	if eO == 0 {
		goto au
	}
	be = aC
	O = V
av:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(o == 4) != 0 {
		goto aw
	}
	i = N
ax:
	fn = m.G1
	if fn == 0 {
		goto ay
	}
	P = be
	aG = t
az:
	fq = m.G1
	if fq == 0 {
		goto aA
	}
	aI = i
	W = O
	X = aG
aB:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(o == 5) != 0 {
		goto aC
	}
	aJ = aI
aD:
	fw = m.G1
	if fw == 0 {
		goto aE
	}
	cx = P
	cy = aJ
aF:
	Q = cx
	aK = cy
	aL = W
	aM = X
e:
	if Q != 0 {
		goto aG
	}
	cz = c + 16
aH:
	fy = m.G1
	if fy != 0 {
		goto aI
	}
	cA = cz
aJ:
	aN = Q
	aO = aK
	aP = aL
	aQ = aM
	aR = cA
j:
	fz = m.G1
	if fz == 0 {
		goto aK
	}
	cB = aR
aL:
	bi = cB
	bj = aN
	bk = aO
	bl = aP
	bm = aQ
	aS = s
h:
	fA = m.G1
	if fA == 0 {
		goto aM
	}
	aT = bi
	aU = bj
	aV = bk
	aW = bl
	aX = bm
	aY = aS
f:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(o == 6) != 0 {
		goto aN
	}
aO:
	gb = m.G1
	if gb == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 32
	cO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = cP
	k = cW
	bs = cQ
	r = cR
	l = cS
	n = cT
	bt = cU
	e = cV
	goto v
a:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = A
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = z
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 32
	m.StepsLeft = b
	return 0
w:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	o = c3
	goto x
y:
	c5 = m.G0
	bu = c5 - 16
	m.G0 = bu
	B = base.B2i32(k == 0)
	f = bu
	goto z
A:
	if B != 0 {
		aT = d
		aU = B
		aV = r
		aW = l
		aX = n
		aY = e
		goto f
	}
	if k&3 != 0 {
		aT = d
		aU = B
		aV = r
		aW = l
		aX = n
		aY = e
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if c7&31 != 3 {
		aT = d
		aU = B
		aV = r
		aW = l
		aX = n
		aY = e
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	Z = base.B2i32(c8&1 == 0)
	goto B
C:
	if Z == 0 {
		goto aQ
	}
	bv = Z
aR:
	a4 = bv
	ak = r
	al = l
	a5 = e
	am = d + 16
	goto g
aS:
	a1 = a0
	goto D
aQ:
	a0 = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if a0 != 0 {
		goto aS
	}
	bv = a0
	goto aR
E:
	a2 = 0
	db = m.G1
	if db == 2 {
		goto aT
	}
	by = a2
	bz = a2
aU:
	di = m.G1
	if di == 2 {
		goto aV
	}
	bA = a2
aW:
	dp = m.G1
	if dp == 0 {
		goto aX
	}
	aa = by
	ab = bz
aY:
	ds = m.G1
	if ds == 0 {
		goto aZ
	}
	ac = aa
a0:
	du = m.G1
	bD = 0
	if base.B2i32(du == bD)|base.B2i32(bA == bD) != 0 {
		goto a1
	}
	bE = ac
a2:
	a3 = bE
k:
	dx = m.G1
	if dx == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dH = m.G1
	if dH == 1 {
		u = d
		v = a1
		w = r
		x = l
		y = n
		z = e
		A = 0
		goto a
	}
	g = bG
	goto F
aT:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 8
	df = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(bx)))
	dh = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = dg
	bz = dh
	goto aU
a4:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ac
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = ab
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 8
	bG = 0
	goto l
aV:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bA = do
	goto aW
aX:
	dq = m.G0
	bB = dq - 16
	m.G0 = bB
	dr = *(*int32)(unsafe.Add(a, _consts[37]))
	aa = dr
	ab = bB
	goto aY
aZ:
	if aa == 0 {
		goto a5
	}
	dt = *(*int32)(unsafe.Add(a, _consts[38]))
	if dt == 0 {
		a3 = aa
		goto k
	}
	m.StepsLeft = b - 1
	bC = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bC
	ac = bC
	goto a0
a5:
	a3 = 28502544
	goto k
a1:
	m.StepsLeft = b - 1
	dv = Fn11228(m, ac)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto a4
	}
	bE = dv
	goto a2
a3:
	m.G0 = ab + 16
	bG = a3
	goto l
G:
	if g == 0 {
		goto m
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if dJ != 0 {
		goto m
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if bH == 0 {
		a4 = bH
		ak = g
		al = l
		a5 = e
		am = d + 16
		goto g
	}
m:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bI = 0
	C = bI
	ad = base.B2i32(dK&1 == bI)
	goto H
I:
	if ad != 0 {
		D = C
		ah = g
		ai = ad
		aj = e
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+96)))
	dM = base.B2i32(ae == 0)
	if ae == 0 {
		D = C
		ah = g
		ai = ae
		aj = dM
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)))
	af = dN
	R = ae
	S = f + 4
	goto J
K:
	m.StepsLeft = b - 1
	dP = Fn9464(m, R, af, S)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	dQ = m.G1
	if dQ == bJ {
		u = d
		v = C
		w = af
		x = R
		y = n
		z = S
		A = bJ
		goto a
	}
	ag = dP
	goto L
M:
	bK = base.B2i32(ag == 0)
	if ag == 0 {
		D = C
		ah = bK
		ai = R
		aj = S
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = dS
	bM = bK
	goto N
O:
	bN = D
	goto P
Q:
	bO = d
	goto R
S:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(am+4)))
	a6 = bQ
	an = base.B2i32(bQ == bP)
	s = bP
	goto T
U:
	bR = dV
	goto V
X:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = bU
	F = base.B2i32(bU&31 != 28)
	goto Y
Z:
	if F != 0 {
		aB = ap
		N = F
		V = ao
		t = E
		goto d
	}
	a7 = base.B2i32(ap&65536 == 0)
	goto aa
ab:
	if a7 == 0 {
		goto a6
	}
	bW = ao
a7:
	J = F
	K = bW
	L = E
	aA = c + 16
	goto i
a8:
	a9 = bV
	G = a8
	goto ac
a6:
	a8 = c + 96
	bV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if bV != 0 {
		goto a8
	}
	bW = a8
	goto a7
ad:
	ba = 0
	d0 = m.G1
	if d0 == 2 {
		goto a9
	}
	bY = ba
	bZ = ba
ba:
	d7 = m.G1
	if d7 == 2 {
		goto bb
	}
	b0 = ba
bc:
	ee = m.G1
	if ee == 0 {
		goto bd
	}
	aq = bY
	ar = bZ
be:
	eh = m.G1
	if eh == 0 {
		goto bf
	}
	as = aq
bg:
	ej = m.G1
	b3 = 0
	if base.B2i32(ej == b3)|base.B2i32(b0 == b3) != 0 {
		goto bh
	}
	b4 = as
bi:
	bb = b4
n:
	em = m.G1
	if em == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ew = m.G1
	if ew == 1 {
		u = c
		v = a9
		w = F
		x = G
		y = E
		z = s
		A = 2
		goto a
	}
	h = b6
	goto ae
a9:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bY = d5
	bZ = d6
	goto ba
bk:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = as
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = ar
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 8
	b6 = 0
	goto o
bb:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	b0 = ed
	goto bc
bd:
	ef = m.G0
	b1 = ef - 16
	m.G0 = b1
	eg = *(*int32)(unsafe.Add(a, _consts[37]))
	aq = eg
	ar = b1
	goto be
bf:
	if aq == 0 {
		goto bl
	}
	ei = *(*int32)(unsafe.Add(a, _consts[38]))
	if ei == 0 {
		bb = aq
		goto n
	}
	m.StepsLeft = b - 1
	b2 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b2
	as = b2
	goto bg
bl:
	bb = 28502544
	goto n
bh:
	m.StepsLeft = b - 1
	ek = Fn11228(m, as)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto bk
	}
	b4 = ek
	goto bi
bj:
	m.G0 = ar + 16
	b6 = bb
	goto o
af:
	if h == 0 {
		goto p
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if ey != 0 {
		goto p
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if ez == 0 {
		J = h
		K = G
		L = E
		aA = c + 16
		goto i
	}
p:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	b7 = 0
	H = b7
	at = base.B2i32(eA&1 == b7)
	goto ag
ah:
	if at != 0 {
		I = H
		ax = h
		ay = G
		az = at
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	eC = base.B2i32(au == 0)
	if au == 0 {
		I = H
		ax = h
		ay = au
		az = eC
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	av = eD
	T = au
	U = f + 8
	goto ai
aj:
	m.StepsLeft = b - 1
	eF = Fn9464(m, T, av, U)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		u = c
		v = H
		w = av
		x = T
		y = U
		z = s
		A = 3
		goto a
	}
	aw = eF
	goto ak
al:
	b8 = base.B2i32(aw == 0)
	if aw == 0 {
		I = H
		ax = b8
		ay = T
		az = U
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b9 = eI
	ca = b8
	goto am
an:
	cd = ax
	ce = I
	goto aq
ao:
	cc = I
	goto ap
ar:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aA+78))))
	cf = eL & 4
	if cf != 0 {
		aB = cf
		N = J
		V = K
		t = L
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ch = base.B2i32(cg != k)
	if cg != k {
		aB = ch
		N = J
		V = K
		t = L
		goto d
	}
	bi = c
	bj = ch
	bk = J
	bl = K
	bm = L
	aS = 6
	goto h
as:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aC = base.B2i32(eN&1 == 0)
	goto at
au:
	if aC == 0 {
		goto bm
	}
	ci = aC
	cj = V
bn:
	aN = ci
	aO = N
	aP = cj
	aQ = t
	aR = c + 16
	goto j
bo:
	be = bd
	O = bc
	goto av
bm:
	bc = c + 96
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bd != 0 {
		goto bo
	}
	ci = bd
	cj = bc
	goto bn
aw:
	bf = 0
	eQ = m.G1
	if eQ == 2 {
		goto bp
	}
	cl = bf
	cm = bf
bq:
	eX = m.G1
	if eX == 2 {
		goto br
	}
	cn = bf
bs:
	e4 = m.G1
	if e4 == 0 {
		goto bt
	}
	aD = cl
	aE = cm
bu:
	e7 = m.G1
	if e7 == 0 {
		goto bv
	}
	aF = aD
bw:
	e9 = m.G1
	cq = 0
	if base.B2i32(e9 == cq)|base.B2i32(cn == cq) != 0 {
		goto bx
	}
	cr = aF
by:
	bg = cr
q:
	fc = m.G1
	if fc == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fm = m.G1
	if fm == 1 {
		u = c
		v = be
		w = N
		x = O
		y = t
		z = s
		A = 4
		goto a
	}
	i = ct
	goto ax
bp:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 8
	eU = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(ck)))
	eW = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = eV
	cm = eW
	goto bq
bA:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = 0
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aF
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = aE
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 8
	ct = 0
	goto r
br:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	cn = e3
	goto bs
bt:
	e5 = m.G0
	co = e5 - 16
	m.G0 = co
	e6 = *(*int32)(unsafe.Add(a, _consts[37]))
	aD = e6
	aE = co
	goto bu
bv:
	if aD == 0 {
		goto bB
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[38]))
	if e8 == 0 {
		bg = aD
		goto q
	}
	m.StepsLeft = b - 1
	cp = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cp
	aF = cp
	goto bw
bB:
	bg = 28502544
	goto q
bx:
	m.StepsLeft = b - 1
	fa = Fn11228(m, aF)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		goto bA
	}
	cr = fa
	goto by
bz:
	m.G0 = aE + 16
	ct = bg
	goto r
ay:
	if i == 0 {
		goto s
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(i+72))))
	if fo != 0 {
		goto s
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(i+73))))
	if cu == 0 {
		aN = cu
		aO = i
		aP = O
		aQ = t
		aR = c + 16
		goto j
	}
s:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cv = 0
	P = cv
	aG = base.B2i32(fp&1 == cv)
	goto az
aA:
	if aG != 0 {
		Q = P
		aK = i
		aL = O
		aM = aG
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	fr = base.B2i32(aH == 0)
	if aH == 0 {
		Q = P
		aK = i
		aL = aH
		aM = fr
		goto e
	}
	fs = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = fs
	W = aH
	X = f + 12
	goto aB
aC:
	m.StepsLeft = b - 1
	fu = Fn9464(m, W, aI, X)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		u = c
		v = P
		w = aI
		x = W
		y = X
		z = s
		A = 5
		goto a
	}
	aJ = fu
	goto aD
aE:
	cw = base.B2i32(aJ == 0)
	if aJ == 0 {
		Q = P
		aK = cw
		aL = W
		aM = X
		goto e
	}
	fx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cx = fx
	cy = cw
	goto aF
aG:
	cz = Q
	goto aH
aI:
	cA = c
	goto aJ
aK:
	bh = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	if bh != 0 {
		c = bh
		bS = aN
		bT = aO
		ao = aP
		E = aQ
		goto W
	}
	cB = bh
	goto aL
aM:
	m.G0 = f + 16
	m.StepsLeft = b
	return aS
aN:
	cC = 0
	fC = m.G1
	if fC == 2 {
		goto bC
	}
	Y = k
	bo = 3
	cD = cC
bD:
	fK = m.G1
	if fK == 2 {
		goto bE
	}
	bp = cC
bF:
	fR = m.G1
	fS = m.G1
	if fS != 0 {
		goto bG
	}
	aZ = base.B2i32(Y != 10)
bH:
	if aZ != 0 {
		goto bI
	}
	cE = 1
bJ:
	if cE != 0 {
		goto bK
	}
bL:
	fW = m.G1
	if fW == 0 {
		goto bM
	}
	bq = aZ
bN:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(bp == 1) != 0 {
		goto bO
	}
bP:
	f0 = m.G1
	if f0 == 0 {
		goto bQ
	}
bR:
	ga = m.G1
	if ga == 1 {
		u = aT
		v = aU
		w = aV
		x = aW
		y = aX
		z = aY
		A = 6
		goto a
	}
	goto aO
bC:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 12
	fG = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(bn)))
	fI = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	Y = fH
	bo = fI
	cD = fJ
	goto bD
t:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = cJ
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Y
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = cI
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 12
	goto bR
bE:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	bp = fQ
	goto bF
bG:
	aZ = cD
	goto bH
bI:
	cE = fR
	goto bJ
bK:
	fT = m.G1
	cF = 0
	if base.B2i32(fT == cF)|base.B2i32(bp == cF) != 0 {
		goto bS
	}
bT:
	fV = m.G1
	if fV == 0 {
		goto bU
	}
	goto bL
bS:
	cG = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, cG)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		cI = aZ
		cJ = cG
		goto t
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	m.StepsLeft = b - 1
	fX = Fn5143(m, Y)
	a = m.M
	b = m.StepsLeft
	bq = fX
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn5142(m, Y, bq, bo)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fZ = m.G1
	if fZ == cH {
		cI = bq
		cJ = cH
		goto t
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, dk, dl, dm, dn, do, g, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, bE, ab, x, y, N, bF, aL, bG, O, bH, dz, dA, dB, dC, dD int32
	var dE, dF, e, dG, dH, aM, dI, ac, bI, dJ, aN, C, aO, d, s, ad int32
	var dK, bJ, bK, dL, dM, dN, dO, dP, bL, dQ, dR, ae, bM, dS, dT, dU int32
	var dV, dW, dX, dY, bN, dZ, d0, aP, d1, bO, d2, d3, bP, d4, d5, d6 int32
	var d7, d8, d9, ea, bQ, eb, ec, ed, bR, ee, c, ef, af, eg, eh, ei int32
	var aQ, ej, ek, el, em, en, ag, eo, ep, eq, er, z, ah, bS, aR, es int32
	var et, eu, ev, ew, ex, ey, aS, ez, eA, ai, eB, bT, eC, eD, t, eE int32
	var aT, eF, eG, bU, eH, eI, bV, eJ, bW, bX, bY, eK, eL, eM, eN, eO int32
	var eP, aj, eQ, eR, eS, aU, bZ, eT, b0, P, eU, eV, eW, b1, b2, b3 int32
	var b4, f, Q, A, h, b5, b6, eX, b7, ak, u, eY, b8, eZ, e0, b9 int32
	var e1, e2, ca, cb, al, D, e3, cc, cd, e4, aV, R, E, v, e5, ce int32
	var e6, F, e7, e8, e9, fa, fb, am, fc, fd, fe, ff, aW, cf, cg, ch int32
	var fg, fh, fi, fj, fk, fl, fm, aX, fn, fo, ci, an, aY, fp, cj, ck int32
	var cl, G, H, cm, aZ, ao, cn, fq, co, fr, a0, cp, ap, S, a1, a2 int32
	var T, U, a3, a4, fs, cq, cr, ft, fu, aq, cs, fv, a5, fw, ar, as int32
	var fx, fy, ct, fz, cu, cv, cw, fA, fB, fC, fD, fE, fF, at, fG, fH int32
	var fI, cx, fJ, a6, fK, cy, fL, au, fM, fN, a7, fO, av, aw, fP, fQ int32
	var fR, a8, fS, a9, ax, fT, w, fU, fV, fW, fX, fY, V, fZ, f0, f1 int32
	var f2, f3, ba, bb, cz, cA, cB, f4, f5, f6, f7, f8, f9, ga, bc, gb int32
	var gc, cC, bd, be, gd, cD, cE, cF, cG, I, bf, bg, bh, cH, ge, cI int32
	var gf, bi, cJ, ay, bj, bk, W, bl, gg, cK, cL, gh, gi, az, gj, X int32
	var gk, cM, gl, cN, gm, cO, cP, gn, gp, gq, gr, gs, gt, Y, gu, gv int32
	var gw, cQ, gx, bm, gy, bn, bo, bp, gz, gA, gB, cR, aA, aB, aC, gC int32
	var bq, aD, br, cS, gD, cT, cU, cV, aE, aF, aG, bs, gE, gF, gG, bt int32
	var gH, bu, cW, cX, cY, gI, cZ, Z, J, aH, bv, gJ, gK, gL, c0, aI int32
	var aJ, gM, c1, gN, gO, gP, gQ, gR, K, gS, gT, gU, gV, gW, gX, bw int32
	var bx, by, bz, aa, c2, gY, gZ, g0, g1, g2, g3, g4, c3, g5, g6, bA int32
	var bB, g7, c4, g8, g9, c5, ha, hb, hc, hd, he, hf, hg, L, hh, hi int32
	var hj, c6, hk, c7, hl, c8, c9, hm, hn, da, bC, db, ho, dc, dd, aK int32
	var bD, hp, hq, hr, de, df, dg, dh, di, dj, hs, i, j, k, l, n int32
	var o, p, q, ht, hu, hv, hw, hx, hy, r, hz, hA, hB int32
	B = 0
	dk = m.G1
	if dk == 2 {
		goto o
	}
	bE = l0
	ab = l1
	x = l2
	y = l3
	N = l4
	bF = B
	aL = B
	bG = B
	O = B
	bH = B
p:
	dz = m.G1
	if dz == 2 {
		goto q
	}
	e = B
r:
	dG = m.G1
	if dG == 0 {
		goto s
	}
	C = bE
	aO = ab
	d = bF
	s = bG
	ad = bH
t:
	dK = m.G1
	bJ = 0
	if base.B2i32(dK == bJ)|base.B2i32(e == bJ) != 0 {
		goto u
	}
	c = aL
v:
	ef = m.G1
	if ef != 0 {
		goto w
	}
	af = 2
x:
	eg = m.G1
	if eg == 0 {
		goto y
	}
z:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	b0 = af
B:
	P = b0
g:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
D:
	eW = m.G1
	if eW == 0 {
		goto E
	}
	b2 = C
	b3 = P
	b4 = x
	f = O
F:
	Q = b2
	A = b3
	h = b4
	b5 = y
	b6 = N
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = m.G1
	if eX == 0 {
		goto H
	}
	ak = b5
	u = b6
I:
	eY = m.G1
	if eY == 0 {
		goto J
	}
	al = Q
	D = ak
K:
	e3 = m.G1
	if e3 == 0 {
		goto L
	}
	R = al
	E = A
	v = h
M:
	e5 = m.G1
	if R != 0 {
		goto N
	}
	ce = 1
O:
	if ce != 0 {
		goto P
	}
	cy = R
Q:
	fL = m.G1
	if fL != 0 {
		goto R
	}
	au = base.B2i32(E != 1)
S:
	fM = m.G1
	if fM == 0 {
		goto T
	}
	av = au
	aw = E
U:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	a8 = av
W:
	fS = m.G1
	if fS == 0 {
		aA = a8
		aB = aw
		aC = v
		goto d
	}
	a9 = a8
	ax = aw
X:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
	bm = a9
Z:
	gy = m.G1
	if gy == 0 {
		aA = bm
		aB = ax
		aC = v
		goto d
	}
	bn = bm
	bo = ax
	bp = v
aa:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
	cR = bn
ac:
	aA = cR
	aB = bo
	aC = bp
d:
	gC = m.G1
	if gC == 0 {
		goto ad
	}
	bq = aA
	aD = aB
	br = aC
	cS = D
ae:
	gD = m.G1
	if gD == 0 {
		goto af
	}
	cV = cS
ag:
	aE = bq
	aF = aD
	aG = br
	bs = cV
ah:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 7) != 0 {
		goto ai
	}
	bt = bs
aj:
	gH = m.G1
	if gH == 0 {
		df = aE
		dg = aF
		dh = aG
		di = bt
		dj = u
		goto ak
	}
	bu = aE
	cW = aF
	cX = aG
	cY = bt
al:
	gI = m.G1
	if gI != 0 {
		goto am
	}
	cZ = bu
an:
	Z = bu
	J = cW
	aH = cX
	bv = cZ
ao:
	gJ = m.G1
	if gJ == 0 {
		goto ap
	}
	aI = bv
	aJ = u
aq:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
	c7 = aI
as:
	hl = m.G1
	if hl == 0 {
		goto at
	}
	aK = c7
	bD = aJ
au:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
	de = aK
aw:
	df = Z
	dg = J
	dh = aH
	di = de
	dj = bD
ak:
	hs = m.G1
	if hs == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 40
	do = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	dq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(g)+20))
	du = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bE = dp
	ab = dy
	x = dq
	y = dr
	N = ds
	bF = dt
	aL = dv
	bG = du
	O = dw
	bH = dx
	goto p
a:
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = q
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 4
	hy = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = ad
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 40
	m.StepsLeft = b
	return 0
q:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	e = dF
	goto r
s:
	dH = m.G0
	aM = dH - 32
	m.G0 = aM
	dI = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = ac
	bI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bI&8192 != 0 {
		goto ay
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	aN = dJ
az:
	C = aN + 1
	aO = aN
	d = aM
	s = ac
	ad = dI
	goto t
ay:
	aN = int32(uint32(bI)>>15) & 127
	goto az
u:
	bK = 0
	dL = m.G1
	if dL == 2 {
		goto aA
	}
	ae = C
	bM = bK
aB:
	dS = m.G1
	if dS == 2 {
		goto aC
	}
	bN = bK
aD:
	dZ = m.G1
	if dZ == 0 {
		goto aE
	}
	aP = bM
aF:
	d1 = m.G1
	bO = 0
	if base.B2i32(d1 == bO)|base.B2i32(bN == bO) != 0 {
		goto aG
	}
	bP = ae
aH:
	d4 = m.G1
	if d4 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ee = m.G1
	if ee == 1 {
		i = C
		j = aO
		k = x
		l = y
		n = N
		o = aL
		p = O
		q = 0
		goto a
	}
	c = bR
	goto v
aA:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bL)))
	dR = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ae = dQ
	bM = dR
	goto aB
aJ:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ae
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aP
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	bR = 0
	goto h
aC:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bN = dY
	goto aD
aE:
	d0 = *(*int32)(unsafe.Add(a, _consts[39]))
	aP = d0
	goto aF
aG:
	m.StepsLeft = b - 1
	d2 = Fn4026(m, aP, ae)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto aJ
	}
	bP = d2
	goto aH
aI:
	bR = bP
	goto h
w:
	af = aO
	goto x
y:
	switch x {
	case 0:
		P = af
		goto g
	case 1:
		goto aK
	default:
	}
	goto z
aK:
	eh = *(*int32)(unsafe.Add(a, uint32(y)))
	P = eh
	goto g
A:
	aQ = 0
	ej = m.G1
	if ej == 2 {
		goto aL
	}
	z = x
	ah = y
	bS = aQ
	aR = aQ
aM:
	es = m.G1
	if es == 2 {
		goto aN
	}
	aS = aQ
aO:
	ez = m.G1
	if ez == 0 {
		goto aP
	}
	ai = bS
aQ:
	eB = m.G1
	bT = 0
	if base.B2i32(eB == bT)|base.B2i32(aS == bT) != 0 {
		goto aR
	}
	t = ai
aS:
	eE = m.G1
	if eE != 0 {
		goto aT
	}
	aT = base.B2i32(z <= 0)
aU:
	eF = m.G1
	if eF == 0 {
		goto aV
	}
aW:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(aS == 1) != 0 {
		goto aX
	}
aY:
	eI = m.G1
	if eI == 0 {
		goto aZ
	}
e:
	eJ = m.G1
	if eJ == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bZ = 1
	eT = m.G1
	if eT == bZ {
		i = C
		j = af
		k = x
		l = y
		n = N
		o = c
		p = O
		q = bZ
		goto a
	}
	b0 = aU
	goto B
aL:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 16
	en = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(ag)))
	ep = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	er = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	z = eo
	ah = er
	bS = ep
	aR = eq
	goto aM
i:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = bY
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = z
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bX
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 16
	aU = 0
	goto f
aN:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	aS = ey
	goto aO
aP:
	eA = *(*int32)(unsafe.Add(a, _consts[39]))
	ai = eA
	goto aQ
aR:
	m.StepsLeft = b - 1
	eC = Fn4026(m, ai, z)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		bW = ai
		bX = aR
		bY = 0
		goto i
	}
	t = eC
	goto aS
aT:
	aT = aR
	goto aU
aV:
	if aT != 0 {
		goto e
	}
	if ah == 0 {
		goto e
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4030(m, t, 0, z, ah, t)
	a = m.M
	b = m.StepsLeft
	bU = 1
	eH = m.G1
	if eH == bU {
		bW = t
		bX = aT
		bY = bU
		goto i
	}
	goto aY
aZ:
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if bV&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t+12))) = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bV&-4161537 | z<<15
	aU = t
	goto f
a0:
	aU = t
	goto f
C:
	m.StepsLeft = b - 1
	Fn4043(m, c, 0, P)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		i = C
		j = P
		k = x
		l = y
		n = N
		o = c
		p = O
		q = 2
		goto a
	}
	goto D
E:
	b1 = 0
	b2 = s + 12
	b3 = b1
	b4 = b1
	f = s + 20
	goto F
H:
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = b7
	u = b7 & 8192
	goto I
J:
	if u == 0 {
		goto a1
	}
	ca = base.B2i32(uint32(h) < uint32(int32(uint32(ak)>>15)&127))
	if uint32(h) < uint32(int32(uint32(ak)>>15)&127) {
		bq = Q
		aD = A
		br = h
		cS = ca
		goto ae
	}
	cb = ca
a2:
	al = base.B2i32(ad != 2)
	D = cb
	goto K
a1:
	b8 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	eZ = base.B2i32(b8 <= h)
	if b8 <= h {
		cb = eZ
		goto a2
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(f)))
	b9 = *(*int32)(unsafe.Add(a, uint32(e0+A)))
	e1 = base.B2i32(b9 == 2)
	if b9 == 2 {
		aE = Q
		aF = A
		aG = h
		bs = e1
		goto ah
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = Q
	J = A
	aH = h
	bv = e2
	goto ao
L:
	if al != 0 {
		bn = al
		bo = A
		bp = h
		goto aa
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	cd = cc & 8192
	if cd != 0 {
		goto a3
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aV = e4
a4:
	R = base.B2i32(aV < 2)
	E = aV
	v = cd
	goto M
a3:
	aV = int32(uint32(cc)>>15) & 127
	goto a4
N:
	ce = e5
	goto O
P:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 3) != 0 {
		goto a5
	}
	a6 = R
a6:
	fK = m.G1
	if fK == 0 {
		aA = a6
		aB = E
		aC = v
		goto d
	}
	cy = a6
	goto Q
a5:
	F = 0
	e7 = m.G1
	if e7 == 2 {
		goto a7
	}
	aW = c
	cf = F
	cg = F
	ch = F
a8:
	fg = m.G1
	if fg == 2 {
		goto a9
	}
	aX = F
ba:
	fn = m.G1
	if fn == 0 {
		goto bb
	}
	G = aW
	H = cf
	cm = F
	aZ = cg
	ao = ch
	cn = F
bc:
	fq = m.G1
	if fq == 0 {
		goto bd
	}
	a3 = G
	a4 = H
be:
	fs = m.G1
	cq = 0
	if base.B2i32(fs == cq)|base.B2i32(aX == cq) != 0 {
		goto bf
	}
bg:
	fu = m.G1
	if fu == 0 {
		goto bh
	}
	aq = a3
	cs = a4
bi:
	fv = m.G1
	if fv != 0 {
		goto bj
	}
	a5 = ao + 12
bk:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(aX == 1) != 0 {
		goto bl
	}
	ct = aq
bm:
	fz = m.G1
	if fz == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fJ = m.G1
	if fJ == 1 {
		i = R
		j = E
		k = v
		l = D
		n = u
		o = c
		p = f
		q = 3
		goto a
	}
	a6 = cx
	goto a6
a7:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 16
	fb = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(am)))
	fd = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(am)+12))
	aW = fc
	cf = fd
	cg = ff
	ch = fe
	goto a8
k:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = cw
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cu
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aZ
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	cx = 0
	goto j
a9:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aX = fm
	goto ba
bb:
	fo = m.G0
	ci = 16
	an = fo - ci
	m.G0 = an
	aY = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aW
	fp = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	cj = *(*int32)(unsafe.Add(a, uint32(fp+ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = ck & 2147418113
	G = cj
	H = cl
	cm = base.B2i32(cl == 858980353)
	aZ = aY
	ao = an
	cn = ck
	goto bc
bd:
	if cm != 0 {
		T = G
		U = H
		goto b
	}
	if H == 1145307137 {
		T = G
		U = H
		goto b
	}
	if cn&2 == 0 {
		goto bo
	}
	ap = G
	S = H
bp:
	if S == 858980353 {
		T = ap
		U = S
		goto b
	}
	a1 = base.B2i32(S == 1145307137)
	if S == 1145307137 {
		T = ap
		U = a1
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ap-4)))
	if a2 != 0 {
		aq = a2
		cs = a1
		goto bi
	}
	T = a2
	U = a1
b:
	a3 = T
	a4 = U
	goto be
bo:
	co = G
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = *(*int32)(unsafe.Add(a, uint32(co-4)))
	a0 = fr & -4
	cp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cp&2 == 0 {
		co = a0
		goto bq
	}
	ap = a0
	S = cp & 2147418113
	goto bp
bf:
	cr = 0
	m.StepsLeft = b - 1
	Fn10902(m, 25235692, 2, cr)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		cu = a3
		cv = a4
		cw = cr
		goto k
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	a5 = cs
	goto bk
bl:
	ar = 1
	as = 0
	m.StepsLeft = b - 1
	fx = Fn11113(m, aZ, aq, ar, a5, as, as, as, as, ar)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == ar {
		cu = aq
		cv = a5
		cw = ar
		goto k
	}
	ct = fx
	goto bm
bn:
	m.G0 = ao + 16
	cx = ct
	goto j
R:
	au = cy
	goto S
T:
	if au != 0 {
		a9 = au
		ax = E
		goto X
	}
	if v != 0 {
		goto br
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a7 = fN
bs:
	fO = *(*int32)(unsafe.Add(a, uint32(a7)))
	av = fO
	aw = a7
	goto U
br:
	a7 = c + 12
	goto bs
V:
	m.StepsLeft = b - 1
	fQ = Fn11114(m, av)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		i = av
		j = aw
		k = v
		l = D
		n = u
		o = c
		p = f
		q = 4
		goto a
	}
	a8 = fQ
	goto W
Y:
	w = 0
	fU = m.G1
	if fU == 2 {
		goto bt
	}
	ba = w
	bb = w
	cz = w
	cA = w
	cB = w
bu:
	f4 = m.G1
	if f4 == 2 {
		goto bv
	}
	bc = w
bw:
	gb = m.G1
	if gb == 0 {
		goto bx
	}
	cG = w
	I = cz
	bf = cA
	bg = w
	bh = cB
	cH = w
by:
	ge = m.G1
	if ge == 0 {
		goto bz
	}
	bl = I
bA:
	gg = m.G1
	cK = 0
	if base.B2i32(gg == cK)|base.B2i32(bc == cK) != 0 {
		goto bB
	}
bC:
	gi = m.G1
	if gi == 0 {
		goto bD
	}
	az = bl
bE:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(bc == 1) != 0 {
		goto bF
	}
	cN = az
bG:
	gm = m.G1
	if gm == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gx = m.G1
	if gx == 1 {
		i = a9
		j = ax
		k = v
		l = D
		n = u
		o = c
		p = f
		q = 5
		goto a
	}
	bm = cQ
	goto Z
bt:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 20
	fY = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(V)))
	f0 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	ba = fZ
	bb = f0
	cz = f1
	cA = f3
	cB = f2
	goto bu
m:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = cP
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ba
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bf
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 20
	cQ = 0
	goto l
bv:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	bc = ga
	goto bw
bx:
	gc = m.G0
	cC = 16
	bd = gc - cC
	m.G0 = bd
	be = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = be
	gd = *(*int32)(unsafe.Add(a, uint32(be+8)))
	cD = *(*int32)(unsafe.Add(a, uint32(gd+cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = cE & 2147418113
	cG = base.B2i32(cF == 858980353)
	I = cD
	bf = be
	bg = cF
	bh = bd
	cH = cE
	goto by
bz:
	if cG != 0 {
		W = I
		goto c
	}
	if bg == 1145307137 {
		W = I
		goto c
	}
	if cH&2 == 0 {
		goto bI
	}
	ay = I
	bj = bg
bJ:
	if bj == 858980353 {
		W = ay
		goto c
	}
	if bj == 1145307137 {
		W = ay
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ay-4)))
	if bk != 0 {
		az = bk
		goto bE
	}
	W = bk
c:
	bl = W
	goto bA
bI:
	cI = I
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cI-4)))
	bi = gf & -4
	cJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cJ&2 == 0 {
		cI = bi
		goto bK
	}
	ay = bi
	bj = cJ & 2147418113
	goto bJ
bB:
	cL = 0
	m.StepsLeft = b - 1
	Fn10902(m, 25235692, 2, cL)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		cO = bl
		cP = cL
		goto m
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	X = 0
	m.StepsLeft = b - 1
	gk = Fn11113(m, bf, az, ba, bb, X, X, X, X, X)
	a = m.M
	b = m.StepsLeft
	cM = 1
	gl = m.G1
	if gl == cM {
		cO = az
		cP = cM
		goto m
	}
	cN = gk
	goto bG
bH:
	m.G0 = bh + 16
	cQ = cN
	goto l
ab:
	m.StepsLeft = b - 1
	gA = Fn4046(m, ad, c)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		i = bn
		j = bo
		k = bp
		l = D
		n = u
		o = c
		p = f
		q = 6
		goto a
	}
	cR = gA
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 20
	m.G0 = d + 32
	m.StepsLeft = b
	return 2
af:
	cT = *(*int32)(unsafe.Add(a, uint32(aD+s+12)))
	cU = base.B2i32(cT != 2)
	if cT != 2 {
		bu = bq
		cW = aD
		cX = br
		cY = cU
		goto al
	}
	cV = cU
	goto ag
ai:
	m.StepsLeft = b - 1
	gF = Fn4046(m, c, 2)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		i = aE
		j = aF
		k = aG
		l = bs
		n = u
		o = c
		p = f
		q = 7
		goto a
	}
	bt = gF
	goto aj
am:
	cZ = cY
	goto an
ap:
	gK = *(*int32)(unsafe.Add(a, uint32(J+bv)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gK
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	gL = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(d))) = gL
	c0 = d + 12
	aI = c0
	aJ = c0
	goto aq
ar:
	c1 = 0
	gN = m.G1
	if gN == 2 {
		goto bL
	}
	bw = 2359
	bx = aI
	by = 2360
	bz = aJ
	aa = d
	c2 = c1
bM:
	gY = m.G1
	if gY == 2 {
		goto bN
	}
	c3 = c1
bO:
	g5 = m.G1
	if g5 == 0 {
		goto bP
	}
	bB = c2
bQ:
	g7 = m.G1
	c4 = 0
	if base.B2i32(g7 == c4)|base.B2i32(c3 == c4) != 0 {
		goto bR
	}
	c5 = aa
bS:
	ha = m.G1
	if ha == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hk = m.G1
	if hk == 1 {
		i = Z
		j = J
		k = aH
		l = aI
		n = aJ
		o = c
		p = f
		q = 8
		goto a
	}
	c7 = c6
	goto as
bL:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 24
	gR = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(K)))
	gT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(K)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(K)+20))
	bw = gS
	bx = gT
	by = gU
	bz = gV
	aa = gW
	c2 = gX
	goto bM
bU:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = 0
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bB
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 24
	c6 = 0
	goto n
bN:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	c3 = g4
	goto bO
bP:
	g6 = m.G0
	bA = g6 - 16
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = aa
	bB = bA
	goto bQ
bR:
	m.StepsLeft = b - 1
	g8 = Fn5313(m, bw, bx, by, bz, aa)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto bU
	}
	c5 = g8
	goto bS
bT:
	m.G0 = bB + 16
	c6 = c5
	goto n
at:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c9 = base.B2i32(c8 != 10)
	if c9 == 0 {
		goto bV
	}
	dc = c8
	dd = c9
bW:
	aK = dc
	bD = dd
	goto au
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if hm&32 != 0 {
		goto bX
	}
	hn = *(*int32)(unsafe.Add(a, uint32(f)))
	da = hn
bY:
	bC = 2
	*(*int32)(unsafe.Add(a, uint32(da+J))) = bC
	db = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = db
	ho = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bC
	dc = bC
	dd = ho
	goto bW
bX:
	da = Z
	goto bY
av:
	m.StepsLeft = b - 1
	hq = Fn4046(m, c, aK)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		i = Z
		j = J
		k = aH
		l = aK
		n = bD
		o = c
		p = f
		q = 9
		goto a
	}
	de = hq
	goto aw
ax:
	Q = df
	A = dg + 4
	h = dh + 1
	b5 = di
	b6 = dj
	goto G
}
func Fn5245(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cK, cL, cM, cN, cO, x, cP, cQ, cR, cS, cT, l, y, bb, bc int32
	var o, cU, cV, cW, cX, cY, cZ, c0, d, c1, c2, bd, c3, be, bf, bg int32
	var bh, c4, as, c5, z, e, c6, c7, O, c8, bi, r, c9, da, db, dc int32
	var dd, P, de, df, dg, dh, s, bj, bk, bl, di, dj, dk, dl, dm, dn int32
	var do, bm, dp, dq, at, Q, dr, ds, bn, bo, bp, bq, R, au, av, br int32
	var dt, S, du, dv, bs, A, T, dw, bt, dx, bu, dy, dz, aw, dA, bv int32
	var dB, dC, dD, bw, ax, dE, dF, dG, dH, dI, dJ, dK, U, dL, dM, dN int32
	var bx, dO, B, dP, dQ, t, by, dR, V, dS, dT, dU, dV, dW, ay, dX int32
	var dY, dZ, W, az, bz, d0, d1, d2, d3, d4, d5, d6, bA, d7, d8, aA int32
	var d9, bB, bC, ea, eb, bD, ec, ed, ee, ef, eg, eh, ei, aB, ej, ek int32
	var el, bE, bF, em, aC, en, X, eo, bG, ep, eq, er, es, et, bH, eu int32
	var ev, C, bI, ew, ex, ey, ez, eA, eB, eC, bJ, eD, eE, aD, eF, bK int32
	var eG, eH, bL, eI, eJ, eK, eL, eM, eN, eO, bM, eP, eQ, eR, bN, eS int32
	var u, eT, bO, Y, D, eU, Z, eV, bP, eW, eX, eY, eZ, e0, aa, e1 int32
	var e2, e3, e4, aE, aF, E, bQ, e5, e6, e7, e8, e9, fa, fb, bR, fc int32
	var fd, aG, aH, fe, bS, ff, fg, bT, fh, fi, fj, fk, fl, fm, fn, ab int32
	var fo, fp, fq, bU, fr, bV, aI, fs, ft, fu, bW, aJ, c, k, fv, fw int32
	var fx, bX, fy, fz, bY, bZ, fA, b0, ac, aK, fB, fC, fD, fE, fF, fG int32
	var b1, fH, fI, ad, aL, fJ, fK, fL, fM, fN, fO, fP, fQ, b2, fR, fS int32
	var b3, fT, fU, fV, fW, fX, fY, fZ, b4, f0, f1, f2, b5, f3, p, f4 int32
	var ae, f5, aM, f6, b6, b7, F, G, f7, f8, f9, ga, b8, aN, gb, af int32
	var gc, aO, gd, ge, gf, gg, gh, b9, gi, gj, ag, ca, gk, gl, gm, gn int32
	var gp, gq, gr, cb, gs, cc, q, cd, gt, gu, gv, ce, gw, gx, aP, gy int32
	var cf, gz, gA, gB, gC, gD, gE, gF, cg, gG, gH, gI, ch, gJ, H, gK int32
	var ci, cj, ah, I, gL, gM, gN, aQ, gO, J, aR, gP, ck, gQ, gR, aS int32
	var gS, aT, gT, gU, gV, gW, gX, aU, gY, gZ, g0, aV, n, cl, g1, g2 int32
	var g3, g4, g5, g6, g7, aW, g8, g9, aX, cm, ai, ha, hb, hc, cn, hd int32
	var he, aY, hf, aj, hg, hh, co, hi, cp, hj, cq, cr, hk, hl, hm, hn int32
	var ho, hp, aZ, hq, hr, hs, cs, ht, ct, hu, cu, ak, K, hv, al, hw int32
	var cv, hx, hy, hz, hA, hB, am, hC, hD, hE, hF, a0, a1, L, cw, hG int32
	var hH, hI, hJ, hK, hL, hM, cx, hN, hO, a2, a3, hP, cy, hQ, hR, cz int32
	var hS, hT, hU, hV, hW, hX, hY, an, hZ, h0, h1, cA, h2, cB, a4, h3 int32
	var h4, h5, cC, cD, cE, h6, h7, ao, v, h8, cF, h9, ia, ap, ib, ic int32
	var aq, id, a5, ar, ie, ig, a6, a7, a8, a9, ih, cG, cH, cI, cJ, ii int32
	var ij, ba, ik, il, im, f, g, h, i, j, in, io, ip, iq, ir, is int32
	var N, it, iu, iv int32
	w = 0
	cK = m.G1
	if cK == 2 {
		goto r
	}
	l = l0
	y = w
	bb = w
	bc = w
	o = w
s:
	cU = m.G1
	if cU == 2 {
		goto t
	}
	d = w
u:
	c1 = m.G1
	if c1 == 0 {
		goto v
	}
	z = bb
	e = bc
w:
	c6 = m.G1
	if c6 == 0 {
		goto x
	}
	O = z
y:
	c8 = m.G1
	bi = 0
	if base.B2i32(c8 == bi)|base.B2i32(d == bi) != 0 {
		goto z
	}
	B = O
A:
	dP = m.G1
	dQ = m.G1
	if dQ != 0 {
		goto B
	}
	t = base.B2i32(B != 2)
C:
	if t != 0 {
		goto D
	}
	by = 1
E:
	if by != 0 {
		goto F
	}
	X = B
G:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
	u = X
I:
	eT = m.G1
	if eT == 0 {
		goto J
	}
	Y = t
	D = o
K:
	eU = m.G1
	if eU == 0 {
		goto L
	}
	Z = Y
M:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(d == 3) != 0 {
		goto N
	}
	bV = Z
O:
	aI = bV
P:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 4) != 0 {
		goto Q
	}
	bW = aI
R:
	aJ = bW
	c = u
	k = D
S:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
	bX = aJ
U:
	fy = m.G1
	if fy == 0 {
		goto V
	}
	ac = l
	aK = bX
W:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(d == 6) != 0 {
		goto X
	}
	p = ac
Y:
	f4 = m.G1
	if f4 != 0 {
		goto Z
	}
	ae = base.B2i32(p == 2)
aa:
	f5 = m.G1
	if f5 == 0 {
		goto ab
	}
	F = p
	G = ae
ac:
	f7 = m.G1
	if f7|G == 0 {
		aN = F >> 1
		goto ad
	}
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
	b8 = F
af:
	aN = b8
ad:
	gb = m.G1
	if gb == 0 {
		goto ag
	}
	af = aN
ah:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(d == 8) != 0 {
		goto ai
	}
	H = af
aj:
	gK = m.G1
	if gK == 0 {
		goto ak
	}
	cj = G
al:
	ah = H
	I = cj
b:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(d == 9) != 0 {
		goto am
	}
	aQ = ah
an:
	gO = m.G1
	if gO == 0 {
		cD = aQ
		cE = I
		goto ao
	}
	J = aQ
	aR = I
ap:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(d == 10) != 0 {
		goto aq
	}
	aS = aR
ar:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(d == 11) != 0 {
		goto as
	}
	ct = J
at:
	hu = m.G1
	if hu == 0 {
		goto au
	}
	ak = ct
	K = aS
av:
	hv = m.G1
	if hv == 0 {
		goto aw
	}
	al = ak
ax:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(d == 12) != 0 {
		goto ay
	}
	cB = al
az:
	a4 = cB
aA:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(d == 13) != 0 {
		goto aB
	}
	cC = a4
aC:
	cD = cC
	cE = K
ao:
	h6 = m.G1
	if h6 == 0 {
		goto aD
	}
	ao = cD
	v = cE
aE:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(d == 14) != 0 {
		goto aF
	}
	ap = ao
aG:
	ib = m.G1
	if ib == 0 {
		goto aH
	}
	ar = ap
aI:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(d == 15) != 0 {
		goto aJ
	}
aK:
	a6 = ar
	a7 = v
	a8 = c
	a9 = k
c:
	ih = m.G1
	if ih == 0 {
		goto aL
	}
	cG = a6
	cH = a7
	cI = a8
	cJ = a9
aM:
	ii = m.G1
	if ii == 0 {
		goto aN
	}
	ba = cG
aO:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(d == 16) != 0 {
		goto aP
	}
aQ:
	im = m.G1
	if im == 0 {
		goto aR
	}
	m.StepsLeft = b
	return
r:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 20
	cO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(x)))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = cP
	y = cT
	bb = cQ
	bc = cR
	o = cS
	goto s
a:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = j
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = i
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 20
	m.StepsLeft = b
	return
t:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	d = c0
	goto u
v:
	c2 = m.G0
	bd = c2 - 48
	m.G0 = bd
	c3 = m.G0
	be = *(*int32)(unsafe.Add(a, _consts[42]))
	if be != 0 {
		as = be
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(c3-16)+12)) = bf
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(bf+28)))
	if bh == bg {
		as = bg
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	as = c4
d:
	c5 = *(*int32)(unsafe.Add(a, uint32(as+312)))
	z = base.B2i32(c5 == 2)
	e = bd
	goto w
x:
	if z != 0 {
		a6 = l
		a7 = y
		a8 = z
		a9 = o
		goto c
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if c7&2 != 0 {
		a6 = l
		a7 = y
		a8 = z
		a9 = o
		goto c
	}
	O = e + 40
	goto y
z:
	r = 0
	c9 = m.G1
	if c9 == 2 {
		goto aS
	}
	s = O
	bj = r
	bk = r
	bl = r
aT:
	di = m.G1
	if di == 2 {
		goto aU
	}
	bm = r
aV:
	dp = m.G1
	if dp == 0 {
		goto aW
	}
	bq = r
	R = bj
	au = bk
	av = bl
	br = r
aX:
	dt = m.G1
	if dt == 0 {
		goto aY
	}
	A = R
	T = av
aZ:
	dw = m.G1
	if A != 0 {
		goto a0
	}
	bt = 1
a1:
	if bt != 0 {
		goto a2
	}
	bv = A
a3:
	dB = m.G1
	if dB == 0 {
		goto a4
	}
	bw = bv
a5:
	ax = bw
e:
	dE = m.G1
	if dE == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dO = m.G1
	if dO == 1 {
		f = l
		g = y
		h = O
		i = o
		j = 0
		goto a
	}
	B = bx
	goto A
aS:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(P)))
	df = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(P)+12))
	s = de
	bj = dg
	bk = dh
	bl = df
	goto aT
a7:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = au
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 16
	bx = 0
	goto f
aU:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bm = do
	goto aV
aW:
	dq = m.G0
	at = dq - 16
	m.G0 = at
	Q = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = Q
	dr = *(*int32)(unsafe.Add(a, uint32(Q)))
	ds = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bn = 2
	bo = dr + ds<<(uint(bn)%32)
	bp = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bq = bo
	R = bn
	au = at
	av = bp
	br = base.B2i32(uint32(bo) <= uint32(bp))
	goto aX
aY:
	if br == 0 {
		goto a8
	}
a9:
	if s == 0 {
		ax = R
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	ax = R
	goto e
ba:
	A = base.B2i32(s == 0)
	T = S
	goto aZ
a8:
	S = av
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(S+16)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if dv&128 == 0 {
		goto ba
	}
	bs = S + 28
	if uint32(bs) < uint32(bq) {
		S = bs
		goto bb
	}
	goto a9
a0:
	bt = dw
	goto a1
a2:
	dx = m.G1
	bu = 0
	if base.B2i32(dx == bu)|base.B2i32(bm == bu) != 0 {
		goto bc
	}
	aw = A
bd:
	dA = m.G1
	if dA == 0 {
		goto be
	}
bf:
	bv = aw
	goto a3
bc:
	m.StepsLeft = b - 1
	dy = Fn11457(m, T)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto a7
	}
	aw = dy
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	goto bf
a4:
	dC = *(*int32)(unsafe.Add(a, uint32(T+8)))
	m.StepsLeft = b - 1
	dD = Fn7186(m, dC)
	a = m.M
	b = m.StepsLeft
	bw = dD
	goto a5
a6:
	m.G0 = au + 16
	bx = ax
	goto f
B:
	t = y
	goto C
D:
	by = dP
	goto E
F:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 1) != 0 {
		goto bg
	}
	aC = B
bh:
	en = m.G1
	if en == 0 {
		aJ = t
		c = aC
		k = o
		goto S
	}
	X = aC
	goto G
bg:
	V = 0
	dS = m.G1
	if dS == 2 {
		goto bi
	}
	W = V
	az = V
	bz = V
bj:
	d0 = m.G1
	if d0 == 2 {
		goto bk
	}
	bA = V
bl:
	d7 = m.G1
	if d7 == 0 {
		goto bm
	}
	aA = bz
bn:
	d9 = m.G1
	bB = 0
	if base.B2i32(d9 == bB)|base.B2i32(bA == bB) != 0 {
		goto bo
	}
	bD = W
bp:
	ec = m.G1
	if ec == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bF = 1
	em = m.G1
	if em == bF {
		f = l
		g = t
		h = B
		i = o
		j = bF
		goto a
	}
	aC = bE
	goto bh
bi:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ay)))
	dY = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	W = dX
	az = dY
	bz = dZ
	goto bj
br:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bC
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = W
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	bE = 0
	goto g
bk:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bA = d6
	goto bl
bm:
	d8 = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = d8
	goto bn
bo:
	bC = 0
	m.StepsLeft = b - 1
	ea = Fn9585(m, aA, W, az, bC)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto br
	}
	bD = ea
	goto bp
bq:
	bE = bD
	goto g
H:
	bG = 0
	ep = m.G1
	if ep == 2 {
		goto bs
	}
	C = X
	bI = bG
bt:
	ew = m.G1
	if ew == 2 {
		goto bu
	}
	bJ = bG
bv:
	eD = m.G1
	if eD == 0 {
		goto bw
	}
	aD = bI
bx:
	eF = m.G1
	bK = 0
	if base.B2i32(eF == bK)|base.B2i32(bJ == bK) != 0 {
		goto by
	}
	bL = C
bz:
	eI = m.G1
	if eI == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eS = m.G1
	if eS == 1 {
		f = l
		g = t
		h = X
		i = o
		j = 2
		goto a
	}
	u = bN
	goto I
bs:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 8
	et = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(bH)))
	ev = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	C = eu
	bI = ev
	goto bt
bB:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = C
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aD
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 8
	bN = 0
	goto h
bu:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bJ = eC
	goto bv
bw:
	m.StepsLeft = b - 1
	eE = Fn7656(m, C)
	a = m.M
	b = m.StepsLeft
	aD = eE
	goto bx
by:
	m.StepsLeft = b - 1
	eG = Fn9591(m, aD, C)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto bB
	}
	bL = eG
	goto bz
bA:
	bN = bL
	goto h
J:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+40))
	Y = bO
	D = base.B2i32(bO == 0)
	goto K
L:
	if D != 0 {
		aI = Y
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Y
	Z = e + 32
	goto M
N:
	bP = 0
	eW = m.G1
	if eW == 2 {
		goto bC
	}
	aE = u
	aF = 25295418
	E = Z
	bQ = bP
bD:
	e5 = m.G1
	if e5 == 2 {
		goto bE
	}
	bR = bP
bF:
	fc = m.G1
	if fc == 0 {
		goto bG
	}
	aH = bQ
bH:
	fe = m.G1
	bS = 0
	if base.B2i32(fe == bS)|base.B2i32(bR == bS) != 0 {
		goto bI
	}
	bT = E
bJ:
	fh = m.G1
	if fh == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fr = m.G1
	if fr == 1 {
		f = l
		g = Z
		h = u
		i = D
		j = 3
		goto a
	}
	bV = bU
	goto O
bC:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 16
	e0 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aE = e1
	aF = e2
	E = e3
	bQ = e4
	goto bD
bL:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aH
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 16
	bU = 0
	goto i
bE:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bR = fb
	goto bF
bG:
	fd = m.G0
	aG = fd - 16
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = E
	aH = aG
	goto bH
bI:
	m.StepsLeft = b - 1
	ff = Fn9438(m, aE, aF, E)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto bL
	}
	bT = ff
	goto bJ
bK:
	m.G0 = aH + 16
	bU = bT
	goto i
Q:
	m.StepsLeft = b - 1
	ft = Fn9599(m, u, 25384943, 2)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		f = l
		g = aI
		h = u
		i = D
		j = 4
		goto a
	}
	bW = ft
	goto R
T:
	m.StepsLeft = b - 1
	fw = Fn9599(m, c, 25264237, 52)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		f = l
		g = aJ
		h = c
		i = k
		j = 5
		goto a
	}
	bX = fw
	goto U
V:
	fz = *(*int32)(unsafe.Add(a, uint32(l)))
	bY = 12288
	bZ = base.B2i32(fz&bY != bY)
	if bZ == 0 {
		goto bM
	}
	b0 = l
bN:
	ac = b0
	aK = bZ
	goto W
bM:
	fA = *(*int32)(unsafe.Add(a, uint32(l+20)))
	b0 = fA
	goto bN
X:
	fC = m.G1
	if fC == 2 {
		goto bO
	}
	ad = ac
	aL = 174
bP:
	fJ = m.G1
	fK = m.G1
	if fK == 2 {
		goto bQ
	}
	b2 = 0
bR:
	if base.B2i32(fJ == 0)|base.B2i32(b2 == 0) != 0 {
		goto bS
	}
	b3 = ad
bT:
	fT = m.G1
	if fT == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f3 = m.G1
	if f3 == 1 {
		f = ac
		g = aK
		h = c
		i = k
		j = 6
		goto a
	}
	p = b5
	goto Y
bO:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 8
	fG = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(b1)))
	fI = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	ad = fH
	aL = fI
	goto bP
bV:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = 0
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ad
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = aL
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 8
	b5 = 0
	goto j
bQ:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	b2 = fQ
	goto bR
bS:
	m.StepsLeft = b - 1
	fR = Fn10723(m, ad, aL, 2)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto bV
	}
	b3 = fR
	goto bT
bU:
	b5 = b3
	goto j
Z:
	ae = aK
	goto aa
ab:
	if ae != 0 {
		ah = p
		I = ae
		goto b
	}
	m.StepsLeft = b - 1
	aM = Fn4056(m, p, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aM
	f6 = base.B2i32(aM == 2)
	if aM == 2 {
		ah = p
		I = f6
		goto b
	}
	b6 = 1
	m.StepsLeft = b - 1
	b7 = Fn4056(m, p, b6)
	a = m.M
	b = m.StepsLeft
	F = b7
	G = base.B2i32(b7&b6 == 0)
	goto ac
ae:
	m.StepsLeft = b - 1
	f9 = Fn7484(m, F)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		f = F
		g = G
		h = c
		i = k
		j = 7
		goto a
	}
	b8 = f9
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aN
	af = e + 44
	goto ah
ai:
	aO = 0
	gd = m.G1
	if gd == 2 {
		goto bW
	}
	ag = af
	ca = aO
bX:
	gk = m.G1
	if gk == 2 {
		goto bY
	}
	cb = aO
bZ:
	gs = m.G1
	if gs == 0 {
		goto b0
	}
	q = ca
	cd = aO
b1:
	gt = m.G1
	if gt == 0 {
		goto b2
	}
b3:
	gv = m.G1
	ce = 0
	if base.B2i32(gv == ce)|base.B2i32(cb == ce) != 0 {
		goto b4
	}
	aP = q
b5:
	gy = m.G1
	if gy == 0 {
		goto b6
	}
b7:
	cf = aP
b8:
	gz = m.G1
	if gz == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gJ = m.G1
	if gJ == 1 {
		f = af
		g = G
		h = c
		i = k
		j = 8
		goto a
	}
	H = ch
	goto aj
bW:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 8
	gh = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(b9)))
	gj = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	ag = gi
	ca = gj
	goto bX
ca:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = 0
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ag
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = q
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 8
	ch = 0
	goto k
bY:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cb = gr
	goto bZ
b0:
	cc = *(*int32)(unsafe.Add(a, uint32(ag)))
	q = cc
	cd = base.B2i32(cc == 0)
	goto b1
b2:
	if cd != 0 {
		goto l
	}
	if q&3 != 0 {
		goto l
	}
	gu = *(*int32)(unsafe.Add(a, uint32(q)))
	if gu&31 == 5 {
		cf = q
		goto b8
	}
l:
	goto b3
b4:
	m.StepsLeft = b - 1
	gw = Fn7699(m, q, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto ca
	}
	aP = gw
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP
	goto b7
b9:
	ch = cf
	goto k
ak:
	ci = base.B2i32(H != 2)
	if H != 2 {
		J = H
		aR = ci
		goto ap
	}
	cj = ci
	goto al
am:
	m.StepsLeft = b - 1
	gM = Fn9599(m, c, 25402445, 63)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		f = ah
		g = I
		h = c
		i = k
		j = 9
		goto a
	}
	aQ = gM
	goto an
aq:
	ck = 1
	m.StepsLeft = b - 1
	gQ = Fn9599(m, c, 25404896, ck)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == ck {
		f = J
		g = aR
		h = c
		i = k
		j = 10
		goto a
	}
	aS = gQ
	goto ar
as:
	aT = 0
	gT = m.G1
	if gT == 2 {
		goto cb
	}
	aV = c
	n = J
	cl = aT
cc:
	g1 = m.G1
	if g1 == 2 {
		goto cd
	}
	aW = aT
ce:
	g8 = m.G1
	if g8 == 0 {
		goto cf
	}
	cm = aT
	ai = cl
cg:
	ha = m.G1
	if ha == 0 {
		goto ch
	}
ci:
	hc = m.G1
	cn = 0
	if base.B2i32(hc == cn)|base.B2i32(aW == cn) != 0 {
		goto cj
	}
	aY = n
ck:
	hf = m.G1
	if hf == 0 {
		goto cl
	}
cm:
	aj = aY
cn:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(aW == 1) != 0 {
		goto co
	}
	cp = aj
cp:
	hj = m.G1
	if hj == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ht = m.G1
	if ht == 1 {
		f = J
		g = aS
		h = c
		i = k
		j = 11
		goto a
	}
	ct = cs
	goto at
cb:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 12
	gX = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(aU)))
	gZ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = gY
	n = gZ
	cl = g0
	goto cc
n:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = cr
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aV
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = ai
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 12
	cs = 0
	goto m
cd:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	aW = g7
	goto ce
cf:
	g9 = m.G0
	aX = g9 - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = n
	cm = base.B2i32(n == 0)
	ai = aX
	goto cg
ch:
	if cm != 0 {
		goto o
	}
	if n&3 != 0 {
		goto o
	}
	hb = *(*int32)(unsafe.Add(a, uint32(n)))
	if hb&31 == 5 {
		aj = n
		goto cn
	}
o:
	goto ci
cj:
	m.StepsLeft = b - 1
	hd = Fn7699(m, n, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		cq = n
		cr = 0
		goto n
	}
	aY = hd
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aY
	goto cm
co:
	m.StepsLeft = b - 1
	hh = Fn9688(m, aV, aj)
	a = m.M
	b = m.StepsLeft
	co = 1
	hi = m.G1
	if hi == co {
		cq = aj
		cr = co
		goto n
	}
	cp = hh
	goto cp
cq:
	m.G0 = ai + 16
	cs = cp
	goto m
au:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ak = cu
	K = base.B2i32(cu == 0)
	goto av
aw:
	if K != 0 {
		a4 = ak
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = e + 16
	goto ax
ay:
	cv = 0
	hx = m.G1
	if hx == 2 {
		goto cr
	}
	a0 = c
	a1 = 25295418
	L = al
	cw = cv
cs:
	hG = m.G1
	if hG == 2 {
		goto ct
	}
	cx = cv
cu:
	hN = m.G1
	if hN == 0 {
		goto cv
	}
	a3 = cw
cw:
	hP = m.G1
	cy = 0
	if base.B2i32(hP == cy)|base.B2i32(cx == cy) != 0 {
		goto cx
	}
	cz = L
cy:
	hS = m.G1
	if hS == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	h2 = m.G1
	if h2 == 1 {
		f = al
		g = K
		h = c
		i = k
		j = 12
		goto a
	}
	cB = cA
	goto az
cr:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 16
	hB = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(am)))
	hD = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(am)+12))
	a0 = hC
	a1 = hD
	L = hE
	cw = hF
	goto cs
cA:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = 0
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a0
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a3
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 16
	cA = 0
	goto p
ct:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	cx = hM
	goto cu
cv:
	hO = m.G0
	a2 = hO - 16
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = L
	a3 = a2
	goto cw
cx:
	m.StepsLeft = b - 1
	hQ = Fn9438(m, a0, a1, L)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto cA
	}
	cz = hQ
	goto cy
cz:
	m.G0 = a3 + 16
	cA = cz
	goto p
aB:
	m.StepsLeft = b - 1
	h4 = Fn9599(m, c, 25394392, 36)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		f = a4
		g = K
		h = c
		i = k
		j = 13
		goto a
	}
	cC = h4
	goto aC
aD:
	h7 = *(*int32)(unsafe.Add(a, _consts[44]))
	ao = h7
	v = e + 44
	goto aE
aF:
	cF = 1
	m.StepsLeft = b - 1
	h9 = Fn9464(m, ao, cF, v)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == cF {
		f = ao
		g = v
		h = c
		i = k
		j = 14
		goto a
	}
	ap = h9
	goto aG
aH:
	ic = base.B2i32(ap == 0)
	if ap == 0 {
		cG = ic
		cH = v
		cI = c
		cJ = k
		goto aM
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aq == 0 {
		a5 = 2
		goto q
	}
	if aq&1 != 0 {
		a5 = aq<<8 | 14
		goto q
	}
	m.StepsLeft = b - 1
	id = Fn10035(m, aq)
	a = m.M
	b = m.StepsLeft
	a5 = id
q:
	ar = a5
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5112(m, c, ar)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		f = ar
		g = v
		h = c
		i = k
		j = 15
		goto a
	}
	goto aK
aL:
	m.G0 = e + 48
	m.StepsLeft = b
	return
aN:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	ij = *(*int32)(unsafe.Add(a, _consts[13]))
	ba = ij
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5099(m, ba, 25297009, e)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		f = ba
		g = cH
		h = cI
		i = cJ
		j = 16
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, cS, cT, cU, cV, cW, o, cX, cY, cZ, c0, c1, c2, c3, e, f int32
	var h, j, bh, q, bi, c4, c5, c6, c7, c8, c9, da, r, db, dc, bj int32
	var bk, dd, R, A, de, bl, df, ay, bm, dg, B, az, S, dh, bn, di int32
	var bo, dj, dk, aA, dl, T, dm, bp, dn, do, bq, dp, U, dq, br, k int32
	var V, dr, bs, bt, bu, bv, bw, s, l, ds, bx, dt, W, du, dv, dw int32
	var dx, dy, aB, dz, dA, dB, C, by, bz, dC, dD, dE, dF, dG, dH, dI int32
	var X, dJ, dK, bA, dL, t, aC, dM, dN, dO, dP, dQ, dR, dS, dT, bB int32
	var bC, Y, bD, dU, Z, dV, bE, dW, dX, bF, dY, D, dZ, bG, d0, d1 int32
	var d2, d3, aD, aE, d4, d5, d6, d7, d8, d9, aF, ea, eb, ec, ed, ee int32
	var aG, aa, ef, ab, eg, eh, ei, ej, ek, ac, el, em, en, eo, E, ad int32
	var bH, bI, ep, eq, er, es, et, eu, ev, ae, ew, ex, bJ, ey, ez, aH int32
	var u, v, eA, eB, eC, eD, bK, eE, af, eF, bL, eG, eH, aI, eI, F int32
	var eJ, bM, eK, eL, eM, G, eN, aJ, aK, eO, eP, eQ, eR, eS, eT, ag int32
	var eU, eV, eW, bN, eX, aL, eY, bO, bP, eZ, aM, aN, bQ, aO, aP, e0 int32
	var aQ, e1, bR, aR, aS, e2, e3, e4, e5, e6, e7, bS, e8, e9, aT, ah int32
	var fa, fb, fc, fd, fe, ff, fg, bT, fh, fi, bU, fj, bV, fk, fl, fm int32
	var fn, fo, fp, fq, fr, bW, fs, ft, fu, fv, fw, d, ai, bX, aU, bY int32
	var fx, aj, w, x, bZ, fy, b0, fz, b1, ak, b2, b3, aV, b4, aW, al int32
	var b5, b6, aX, fA, b7, b8, fB, b9, fC, ca, am, cb, cc, aY, cd, aZ int32
	var an, ce, cf, a0, cg, ao, ch, ci, a1, cj, a2, ap, ck, cl, a3, cm int32
	var aq, a4, a5, a6, ar, fD, cn, c, g, n, fE, co, cp, cq, cr, y int32
	var cs, z, H, ct, cu, as, cv, cw, a7, cx, a8, at, cy, cz, a9, fF int32
	var cA, cB, fG, cC, fH, cD, au, cE, cF, ba, cG, bb, av, cH, cI, bc int32
	var cJ, cK, aw, cL, cM, bd, cN, be, ax, cO, cP, bf, fI, cQ, bg, fJ int32
	var cR, fK, i, fL, I, J, K, L, N, O, P, fM, fN, fO, fP, fQ int32
	var fR, p, fS, fT, fU int32
	Q = 0
	cS = m.G1
	if cS == 2 {
		goto s
	}
	e = l0
	f = l1
	h = l2
	j = l3
	bh = Q
	q = Q
	bi = Q
t:
	c4 = m.G1
	if c4 == 2 {
		goto u
	}
	r = Q
v:
	db = m.G1
	if db == 0 {
		goto w
	}
	R = bh
	A = bi
x:
	de = m.G1
	if de == 0 {
		goto y
	}
	S = R
z:
	dh = m.G1
	if f != 0 {
		goto A
	}
	bn = 1
B:
	if bn != 0 {
		goto C
	}
	T = S
D:
	dm = m.G1
	if h != 0 {
		goto E
	}
	bp = 1
F:
	if bp != 0 {
		goto G
	}
	k = h
	V = T
H:
	dr = m.G1
	if dr == 0 {
		goto I
	}
	s = j
	l = q
J:
	ds = m.G1
	if s != 0 {
		goto K
	}
	bx = 1
L:
	if bx != 0 {
		goto M
	}
	bO = s
	bP = V
N:
	eZ = m.G1
	if eZ == 0 {
		goto O
	}
	aN = k
	bQ = bO
	aO = bP
	aP = l
P:
	e0 = m.G1
	if e0 == 0 {
		goto Q
	}
	aR = e
	aS = f
R:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(r == 4) != 0 {
		goto S
	}
T:
	fw = m.G1
	if fw == 0 {
		goto U
	}
	d = aR
	ai = aS
	bX = aN
	aU = aO
	bY = aP
V:
	fx = m.G1
	if fx == 0 {
		goto W
	}
	aq = d
	a4 = ai
	a5 = bX
	a6 = aU
	ar = bY
j:
	fD = m.G1
	if fD == 0 {
		goto X
	}
	c = aq
	g = a6
	n = ar
e:
	fE = m.G1
	if fE == 0 {
		goto Y
	}
Z:
	i = g
a:
	fL = m.G1
	if fL == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 28
	cW = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(o)))
	cY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = cX
	f = c3
	h = cY
	j = cZ
	bh = c0
	q = c1
	bi = c2
	goto t
c:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = P
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = A
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 28
	m.StepsLeft = b
	return 0
u:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	r = da
	goto v
w:
	dc = m.G0
	bj = 16
	bk = dc - bj
	m.G0 = bk
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(e+bj))))
	R = base.B2i32(dd&72 != 64)
	A = bk
	goto x
y:
	if R != 0 {
		az = R
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, _consts[42]))
	df = base.B2i32(bl == 0)
	if bl == 0 {
		az = df
		goto k
	}
	ay = 0
	bm = *(*int32)(unsafe.Add(a, _consts[45]))
	if bm == ay {
		B = ay
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bm+168)))
	if dg != 0 {
		B = ay
		goto l
	}
	B = 1
l:
	if B != 0 {
		aN = h
		bQ = j
		aO = B
		aP = q
		goto P
	}
	az = B
k:
	S = az
	goto z
A:
	bn = dh
	goto B
C:
	di = m.G1
	bo = 0
	if base.B2i32(di == bo)|base.B2i32(r == bo) != 0 {
		goto ab
	}
	aA = S
ac:
	dl = m.G1
	if dl == 0 {
		i = aA
		goto a
	}
	T = aA
	goto D
ab:
	m.StepsLeft = b - 1
	dj = Fn5764(m, e, h, j)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		I = e
		J = f
		K = h
		L = j
		N = S
		O = q
		P = 0
		goto c
	}
	aA = dj
	goto ac
E:
	bp = dm
	goto F
G:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(r == 1) != 0 {
		goto ad
	}
	U = T
ae:
	dq = m.G1
	if dq != 0 {
		goto af
	}
	if U != 0 {
		d = e
		ai = f
		bX = h
		aU = U
		bY = q
		goto V
	}
	br = 1
ag:
	k = br
	V = U
	goto H
ad:
	m.StepsLeft = b - 1
	do = Fn5764(m, e, 0, j)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dp = m.G1
	if dp == bq {
		I = e
		J = f
		K = h
		L = j
		N = T
		O = q
		P = bq
		goto c
	}
	U = do
	goto ae
af:
	br = h
	goto ag
I:
	if f == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f-4)))
	bt = bs & 3
	if bt == 1 {
		goto m
	}
	bu = -8
	if bt != 0 {
		goto ah
	}
	bv = bu
ai:
	bw = bs&bu + bv
aj:
	s = base.B2i32(j == 0)
	l = bw
	goto J
m:
	bw = 0
	goto aj
ah:
	bv = -4
	goto ai
K:
	bx = ds
	goto L
M:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(r == 2) != 0 {
		goto ak
	}
al:
	ee = m.G1
	if ee == 0 {
		goto am
	}
	aa = V
an:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(r == 3) != 0 {
		goto ao
	}
	aL = s
ap:
	eY = m.G1
	if eY == 0 {
		goto aq
	}
	bO = aL
	bP = aa
	goto N
ak:
	W = 0
	du = m.G1
	if du == 2 {
		goto ar
	}
	C = e
	by = W
	bz = W
as:
	dC = m.G1
	if dC == 2 {
		goto at
	}
	X = W
au:
	dJ = m.G1
	if dJ == 0 {
		goto av
	}
	t = by
	aC = bz
aw:
	dM = m.G1
	if dM == 0 {
		goto ax
	}
	Y = aC
	bD = W
ay:
	dU = m.G1
	if dU == 0 {
		goto az
	}
	Z = C
aA:
	dV = m.G1
	bE = 0
	if base.B2i32(dV == bE)|base.B2i32(X == bE) != 0 {
		goto aB
	}
	bF = Z
aC:
	dY = m.G1
	if dY == 0 {
		goto b
	}
	D = bF
aD:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(X == 1) != 0 {
		goto aE
	}
aF:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(X == 2) != 0 {
		goto aG
	}
b:
	d3 = m.G1
	if d3 == 0 {
		goto aH
	}
n:
	ed = m.G1
	if ed == 1 {
		I = e
		J = f
		K = k
		L = s
		N = V
		O = l
		P = 2
		goto c
	}
	goto al
ar:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 12
	dy = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(aB)))
	dA = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	C = dz
	by = dB
	bz = dA
	goto as
f:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = aE
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = t
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 12
	goto n
at:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	X = dI
	goto au
av:
	dK = m.G0
	bA = dK - 16
	m.G0 = bA
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	t = bA
	aC = base.B2i32(dL != 1)
	goto aw
ax:
	if aC != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dN = Fn10355(m)
	a = m.M
	b = m.StepsLeft
	if dN == 0 {
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, _consts[47]))
	dP = *(*int32)(unsafe.Add(a, _consts[48]))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+608)))
	if dQ != 0 {
		goto b
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(C+16))))
	if dR&8 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dS = Fn10355(m)
	a = m.M
	b = m.StepsLeft
	if dS == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dT = Fn10247(m)
	a = m.M
	b = m.StepsLeft
	bB = 9
	if dO&bB == bB {
		goto aI
	}
	bC = 45568
aJ:
	Y = bC
	bD = dT
	goto ay
aI:
	bC = 111104
	goto aJ
az:
	if bD != 0 {
		D = C
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = C
	Z = t + 8
	goto aA
aB:
	m.StepsLeft = b - 1
	dW = Fn10246(m, 2870, Z)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		aD = Z
		aE = 0
		goto f
	}
	bF = dW
	goto aC
aE:
	m.StepsLeft = b - 1
	Fn5711(m, D)
	a = m.M
	b = m.StepsLeft
	bG = 1
	d0 = m.G1
	if d0 == bG {
		aD = D
		aE = bG
		goto f
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5790(m, D, Y)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		aD = D
		aE = 2
		goto f
	}
	goto b
aH:
	m.G0 = t + 16
	goto n
am:
	m.StepsLeft = b - 1
	aG = Fn12773(m, f, k)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		c = e
		g = aG
		n = l
		goto e
	}
	aa = aG
	goto an
ao:
	ab = 0
	eg = m.G1
	if eg == 2 {
		goto aK
	}
	E = e
	ad = 107008
	bH = ab
	bI = ab
aL:
	ep = m.G1
	if ep == 2 {
		goto aM
	}
	ae = ab
aN:
	ew = m.G1
	if ew == 0 {
		goto aO
	}
	aH = ab
	u = bH
	v = bI
aP:
	eA = m.G1
	if eA == 0 {
		goto aQ
	}
	bK = aH
aR:
	eE = m.G1
	if eE == 0 {
		goto aS
	}
	af = E
aT:
	eF = m.G1
	bL = 0
	if base.B2i32(eF == bL)|base.B2i32(ae == bL) != 0 {
		goto aU
	}
	aI = af
aV:
	eI = m.G1
	if eI == 0 {
		goto aW
	}
	F = aI
aX:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(ae == 1) != 0 {
		goto aY
	}
aZ:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(ae == 2) != 0 {
		goto a0
	}
a1:
	G = u
d:
	eN = m.G1
	if eN == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eX = m.G1
	if eX == 1 {
		I = e
		J = f
		K = k
		L = s
		N = aa
		O = l
		P = 3
		goto c
	}
	aL = bN
	goto ap
aK:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 16
	ek = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(ac)))
	em = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	E = el
	ad = em
	bH = eo
	bI = en
	goto aL
g:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = aK
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = u
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 16
	bN = 0
	goto o
aM:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ae = ev
	goto aN
aO:
	ex = m.G0
	bJ = ex - 16
	m.G0 = bJ
	ey = *(*int32)(unsafe.Add(a, _consts[48]))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+608)))
	aH = ez
	u = 1
	v = bJ
	goto aP
aQ:
	if aH != 0 {
		G = u
		goto d
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if eB&8 != 0 {
		G = u
		goto d
	}
	m.StepsLeft = b - 1
	eC = Fn10355(m)
	a = m.M
	b = m.StepsLeft
	if eC == 0 {
		G = u
		goto d
	}
	m.StepsLeft = b - 1
	eD = Fn10247(m)
	a = m.M
	b = m.StepsLeft
	bK = eD
	goto aR
aS:
	if bK != 0 {
		F = E
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = E
	af = v + 8
	goto aT
aU:
	m.StepsLeft = b - 1
	eG = Fn10246(m, 2870, af)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		aJ = af
		aK = 0
		goto g
	}
	aI = eG
	goto aV
aW:
	G = base.B2i32(aI != 0)
	goto d
aY:
	m.StepsLeft = b - 1
	Fn5711(m, F)
	a = m.M
	b = m.StepsLeft
	bM = 1
	eK = m.G1
	if eK == bM {
		aJ = F
		aK = bM
		goto g
	}
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5790(m, F, ad)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		aJ = F
		aK = 2
		goto g
	}
	goto a1
a2:
	m.G0 = v + 16
	bN = G
	goto o
aq:
	if aL != 0 {
		aq = e
		a4 = f
		a5 = k
		a6 = aa
		ar = l
		goto j
	}
	i = 0
	goto a
O:
	m.StepsLeft = b - 1
	aM = Fn12773(m, f, k)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		aq = e
		a4 = f
		a5 = k
		a6 = aM
		ar = l
		goto j
	}
	c = e
	g = aM
	n = l
	goto e
Q:
	aQ = e + 16
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	bR = e1&65463 | 8
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(bR)
	*(*int32)(unsafe.Add(a, uint32(A))) = 25298485
	aR = aQ
	aS = bR
	goto R
S:
	e3 = m.G1
	if e3 == 2 {
		goto a3
	}
	aT = 25328399
	ah = A
a4:
	fa = m.G1
	if fa == 2 {
		goto a5
	}
	bT = 0
a6:
	fh = m.G1
	if fh == 0 {
		goto a7
	}
a8:
	fj = m.G1
	bV = 0
	if base.B2i32(fj == bV)|base.B2i32(bT == bV) != 0 {
		goto a9
	}
ba:
	fl = m.G1
	if fl == 0 {
		goto bb
	}
bc:
	fv = m.G1
	if fv == 1 {
		I = aR
		J = aS
		K = aN
		L = bQ
		N = aO
		O = aP
		P = 4
		goto c
	}
	goto T
a3:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 8
	e7 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bS)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	aT = e8
	ah = e9
	goto a4
bd:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aT
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = ah
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 8
	goto bc
a5:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bT = fg
	goto a6
a7:
	fi = m.G0
	bU = fi - 16
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = ah
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5127(m, aT, ah)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto bd
	}
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	aj = Fn12777(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12770(m, ai)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(aj) <= 8191 {
		goto be
	}
	if w == 0 {
		goto h
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = b8
	if b8 < w {
		goto bf
	}
	ca = 0 - w
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	cb = am - ca
	if uint32(cb) <= uint32(am) {
		goto bh
	}
	cc = 0
bi:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if am == aY {
		goto bj
	}
	cd = aY
bk:
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if am != aY {
		goto bg
	}
	aZ = d + 4
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ce = an - ca
	if uint32(ce) <= uint32(an) {
		goto bm
	}
	cf = 0
bn:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if an == a0 {
		goto bo
	}
	cg = a0
bp:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cg
	if an != a0 {
		goto bl
	}
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ch = ao - aj
	if uint32(ch) <= uint32(ao) {
		goto bq
	}
	ci = 0
br:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao == a1 {
		goto bs
	}
	cj = a1
bt:
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if ao != a1 {
		goto h
	}
	a2 = d + 4
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(a2)))
	ck = ap - aj
	if uint32(ck) <= uint32(ap) {
		goto bv
	}
	cl = 0
bw:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if ap == a3 {
		goto bx
	}
	cm = a3
by:
	*(*int32)(unsafe.Add(a, uint32(a2))) = cm
	if ap != a3 {
		goto bu
	}
i:
	i = aU
	goto a
be:
	x = w - aj
	*(*int32)(unsafe.Add(a, _consts[49])) = x
	if 4294950912 < uint32(x+-8192) {
		goto i
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = bZ
	if bZ < x {
		goto bz
	}
	b1 = 0 - x
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	b2 = ak - b1
	if uint32(b2) <= uint32(ak) {
		goto bB
	}
	b3 = 0
bC:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak == aV {
		goto bD
	}
	b4 = aV
bE:
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if ak != aV {
		goto bA
	}
	aW = d + 4
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(aW)))
	b5 = al - b1
	if uint32(b5) <= uint32(al) {
		goto bG
	}
	b6 = 0
bH:
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	fA = base.B2i32(al == aX)
	if al == aX {
		goto bI
	}
	b7 = aX
bJ:
	*(*int32)(unsafe.Add(a, uint32(aW))) = b7
	if fA == 0 {
		goto bF
	}
	goto i
bz:
	fy = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = fy + x
	b0 = d + 4
	fz = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = fz + x
	goto i
bB:
	b3 = b2
	goto bC
bD:
	b4 = b3
	goto bE
bG:
	b6 = b5
	goto bH
bI:
	b7 = b6
	goto bJ
bf:
	fB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = fB + w
	b9 = d + 4
	fC = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = fC + w
	goto h
bh:
	cc = cb
	goto bi
bj:
	cd = cc
	goto bk
bm:
	cf = ce
	goto bn
bo:
	cg = cf
	goto bp
bq:
	ci = ch
	goto br
bs:
	cj = ci
	goto bt
bv:
	cl = ck
	goto bw
bx:
	cm = cl
	goto by
X:
	m.StepsLeft = b - 1
	cn = Fn12773(m, a4, a5)
	a = m.M
	b = m.StepsLeft
	if cn != 0 {
		c = aq
		g = cn
		n = ar
		goto e
	}
	i = 0
	goto a
Y:
	if g == 0 {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(g-4)))
	cp = co & 3
	if cp == 1 {
		goto p
	}
	cq = -8
	if cp != 0 {
		goto bK
	}
	cr = cq
bL:
	y = co&cq + cr
bM:
	cs = y - n
	z = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(n|y) <= 8191 {
		goto bN
	}
	if z == 0 {
		goto q
	}
	cB = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = cB
	if cB < z {
		goto bO
	}
	cD = 0 - z
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	cE = au - cD
	if uint32(cE) <= uint32(au) {
		goto bQ
	}
	cF = 0
bR:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba == au {
		goto bS
	}
	cG = ba
bT:
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if au != ba {
		goto bP
	}
	bb = c + 4
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(bb)))
	cH = av - cD
	if uint32(cH) <= uint32(av) {
		goto bV
	}
	cI = 0
bW:
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if av == bc {
		goto bX
	}
	cJ = bc
bY:
	*(*int32)(unsafe.Add(a, uint32(bb))) = cJ
	if av != bc {
		goto bU
	}
q:
	if uint32(n) < uint32(y) {
		bg = cs
		goto r
	}
	if n == y {
		i = g
		goto a
	}
	cK = n - y
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	cL = aw - cK
	if uint32(cL) <= uint32(aw) {
		goto b0
	}
	cM = 0
b1:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd == aw {
		goto b2
	}
	cN = bd
b3:
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if aw != bd {
		goto bZ
	}
	be = c + 4
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(be)))
	cO = ax - cK
	if uint32(cO) <= uint32(ax) {
		goto b5
	}
	cP = 0
b6:
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	fI = base.B2i32(bf == ax)
	if bf == ax {
		goto b7
	}
	cQ = bf
b8:
	*(*int32)(unsafe.Add(a, uint32(be))) = cQ
	if fI == 0 {
		goto b4
	}
	i = g
	goto a
p:
	y = 0
	goto bM
bK:
	cr = -4
	goto bL
r:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + fJ
	cR = c + 4
	fK = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = bg + fK
	goto Z
bN:
	H = z + cs
	*(*int32)(unsafe.Add(a, _consts[49])) = H
	if 4294950912 < uint32(H+-8192) {
		i = g
		goto a
	}
	ct = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = ct
	if ct < H {
		bg = H
		goto r
	}
	cu = 0 - H
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = as - cu
	if uint32(cv) <= uint32(as) {
		goto ca
	}
	cw = 0
cb:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7 == as {
		goto cc
	}
	cx = a7
cd:
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if as != a7 {
		goto b9
	}
	a8 = c + 4
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(a8)))
	cy = at - cu
	if uint32(cy) <= uint32(at) {
		goto cf
	}
	cz = 0
cg:
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	fF = base.B2i32(a9 == at)
	if a9 == at {
		goto ch
	}
	cA = a9
ci:
	*(*int32)(unsafe.Add(a, uint32(a8))) = cA
	if fF == 0 {
		goto ce
	}
	i = g
	goto a
ca:
	cw = cv
	goto cb
cc:
	cx = cw
	goto cd
cf:
	cz = cy
	goto cg
ch:
	cA = cz
	goto ci
bO:
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fG + z
	cC = c + 4
	fH = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = fH + z
	goto q
bQ:
	cF = cE
	goto bR
bS:
	cG = cF
	goto bT
bV:
	cI = cH
	goto bW
bX:
	cJ = cI
	goto bY
b0:
	cM = cL
	goto b1
b2:
	cN = cM
	goto b3
b5:
	cP = cO
	goto b6
b7:
	cQ = cP
	goto b8
aa:
	m.G0 = A + 16
	m.StepsLeft = b
	return i
}
func Fn6459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cL, cM, cN, cO, cP, s, cQ, cR, cS, cT, cU, cV, cW, cX, p int32
	var d, T, bk, bl, az, aA, aB, cY, cZ, c0, c1, c2, c3, c4, f, c5 int32
	var c6, bm, U, c, c7, bn, c8, c9, bo, aC, bp, da, db, V, H, I int32
	var W, dc, bq, dd, br, aD, de, df, dg, dh, di, bs, dj, dk, C, bt int32
	var dl, dm, dn, do, dp, dq, dr, aE, ds, bu, X, bv, dt, Y, du, bw int32
	var dv, dw, aF, dx, J, bx, dy, dz, aG, dA, dB, by, dC, bz, dD, bA int32
	var bB, bC, dE, dF, dG, dH, dI, dJ, bD, dK, dL, dM, aH, dN, Z, dO int32
	var aI, q, aa, dP, bE, ab, ac, bF, bG, bH, bI, K, ad, ae, af, ag int32
	var dQ, dR, dS, dT, dU, dV, aJ, dW, dX, dY, ah, aK, aL, dZ, d0, d1 int32
	var d2, d3, d4, d5, aM, d6, bJ, d7, d8, aN, d9, bK, ea, eb, bL, bM int32
	var ec, ed, ee, ef, eg, eh, aO, ei, ej, ek, bN, el, em, ai, aP, bO int32
	var aQ, e, en, eo, bP, aR, bQ, ep, eq, aj, er, es, aS, bR, et, bS int32
	var eu, ev, ak, bT, bU, ew, bV, al, aT, ex, aU, ey, ez, eA, eB, eC int32
	var D, eD, eE, eF, eG, eH, eI, am, aV, aW, aX, aY, bW, eJ, eK, eL int32
	var eM, eN, eO, eP, bX, eQ, eR, aZ, eS, bY, eT, eU, bZ, eV, eW, eX int32
	var eY, eZ, e0, e1, E, e2, e3, e4, b0, e5, a0, e6, r, b1, e7, b2 int32
	var b3, L, t, an, e8, a1, N, e9, b4, fa, fb, fc, fd, fe, ff, fg int32
	var u, fh, fi, fj, fk, fl, fm, fn, b5, fo, b6, fp, fq, fr, b7, fs int32
	var ft, b8, b9, fu, fv, fw, fx, fy, fz, ca, fA, fB, fC, fD, fE, cb int32
	var fF, ao, fG, cc, fH, cd, a2, fI, a3, ap, ce, fJ, aq, a4, a5, fK int32
	var a6, fL, fM, fN, fO, fP, cf, fQ, fR, ar, cg, fS, fT, fU, fV, fW int32
	var fX, fY, ch, fZ, ci, A, cj, f0, f1, f2, ck, f3, f4, a7, f5, cl int32
	var f6, f7, f8, f9, ga, gb, gc, cm, gd, ge, gf, cn, gg, co, gh, gi int32
	var cp, a8, v, g, gj, cq, cr, a9, gk, gl, gm, ba, gn, O, as, at int32
	var gp, cs, P, w, x, gq, au, gr, gs, gt, ct, cu, y, av, Q, gu int32
	var gv, R, gw, cv, gx, gy, gz, bb, gA, cw, gB, aw, gC, gD, gE, cx int32
	var gF, cy, cz, cA, cB, cC, S, gG, ax, gH, gI, gJ, bc, gK, gL, gM int32
	var gN, gO, F, gP, gQ, gR, gS, gT, gU, bd, be, bf, ay, cD, cE, gV int32
	var gW, gX, gY, gZ, g0, g1, cF, g2, g3, bg, cG, bh, bi, g4, cH, g5 int32
	var g6, cI, g7, g8, g9, ha, hb, hc, hd, G, he, hf, hg, cJ, hh, cK int32
	var bj, hi, h, i, j, k, l, n, o, hj, hk, hl, hm, hn, ho, z int32
	var hp, hq, hr int32
	B = 0
	cL = m.G1
	if cL == 2 {
		goto q
	}
	p = l0
	d = l1
	T = l2
	bk = B
	bl = B
	az = B
	aA = B
	aB = B
r:
	cY = m.G1
	if cY == 2 {
		goto s
	}
	f = B
t:
	c5 = m.G1
	if c5 == 0 {
		goto u
	}
	U = bk
	c = bl
v:
	c7 = m.G1
	if c7 == 0 {
		goto w
	}
	V = U
	H = az
	I = aA
	W = aB
x:
	dc = m.G1
	if I != 0 {
		goto y
	}
	bq = 1
z:
	if bq == 0 {
		q = V
		aa = W
		goto e
	}
	dd = m.G1
	br = 0
	if base.B2i32(dd == br)|base.B2i32(f == br) != 0 {
		goto A
	}
	Z = W
B:
	dO = m.G1
	if dO == 0 {
		goto C
	}
	q = V
	aa = Z
e:
	dP = m.G1
	if dP == 0 {
		goto D
	}
	bG = p
	bH = H
	bI = I
E:
	K = bG
	ad = q
	ae = bH
	af = bI
	ag = aa
f:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
G:
	em = m.G1
	if em == 0 {
		goto H
	}
	ai = K
	aP = ad
	bO = ae
	aQ = af
	e = ag
I:
	en = m.G1
	if en == 0 {
		goto J
	}
	aj = bO
K:
	er = m.G1
	if er == 0 {
		goto L
	}
	al = aP
	aT = aj
M:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 2) != 0 {
		goto N
	}
	a0 = al
O:
	e6 = m.G1
	if e6 == 0 {
		bj = a0
		goto g
	}
	r = a0
	b1 = aT
P:
	e7 = m.G1
	if e7 == 0 {
		goto Q
	}
	L = ai
	t = b1
	an = aQ
R:
	e8 = m.G1
	if e8 == 0 {
		goto S
	}
	N = an
T:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(f == 3) != 0 {
		goto U
	}
	ao = L
V:
	fG = m.G1
	if fG == 0 {
		goto W
	}
	cd = ao
	a2 = N
X:
	fI = m.G1
	if fI == 0 {
		goto Y
	}
	aq = cd
	a4 = t
	a5 = a2
Z:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	co = aq
ab:
	gh = m.G1
	if gh == 0 {
		goto ac
	}
	cp = a4
ad:
	a8 = co
	v = cp
	g = a5
h:
	gj = m.G1
	if gj == 0 {
		goto ae
	}
	a9 = a8
af:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(f == 5) != 0 {
		goto ag
	}
	ba = a9
ah:
	gn = m.G1
	if gn == 0 {
		P = ba
		w = v
		x = g
		goto b
	}
	O = ba
	as = v
	at = g
c:
	gp = m.G1
	if gp == 0 {
		goto ai
	}
	cs = O
aj:
	P = cs
	w = as
	x = at
b:
	gq = m.G1
	if gq == 0 {
		goto ak
	}
	au = P
al:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(f == 6) != 0 {
		goto am
	}
an:
	gt = m.G1
	if gt == 0 {
		goto ao
	}
	y = au
	av = d
	Q = r
ap:
	gu = m.G1
	if gu == 0 {
		goto aq
	}
	R = av
ar:
	gw = m.G1
	if R != 0 {
		goto as
	}
	cv = 1
at:
	if cv != 0 {
		goto au
	}
	cw = R
av:
	gB = m.G1
	if gB != 0 {
		goto aw
	}
	aw = c + 28
ax:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(f == 8) != 0 {
		goto ay
	}
	cx = aw
az:
	gF = m.G1
	if gF == 0 {
		goto aA
	}
	cA = cx
	cB = Q
aB:
	cC = cA
	S = cB
aC:
	gG = m.G1
	if gG == 0 {
		goto aD
	}
	ax = cC
aE:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(f == 9) != 0 {
		goto aF
	}
aG:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(f == 10) != 0 {
		goto aH
	}
	cK = S
aI:
	bj = cK
g:
	hi = m.G1
	if hi == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 32
	cP = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	cR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	p = cQ
	d = cX
	T = cR
	bk = cS
	bl = cT
	az = cU
	aA = cV
	aB = cW
	goto r
a:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = o
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = n
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 32
	m.StepsLeft = b
	return 0
s:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	f = c4
	goto t
u:
	c6 = m.G0
	bm = c6 - 32
	m.G0 = bm
	U = base.B2i32(p <= 0)
	c = bm
	goto v
w:
	if U != 0 {
		K = p
		ad = U
		ae = az
		af = aA
		ag = aB
		goto f
	}
	bn = 2
	c8 = *(*int32)(unsafe.Add(a, uint32(p<<(uint(bn)%32)+d-4)))
	c9 = m.G0
	bo = 16
	aC = c9 - bo
	m.G0 = aC
	m.StepsLeft = b - 1
	bp = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bp
	da = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	m.StepsLeft = b - 1
	db = Fn10861(m, da)
	a = m.M
	b = m.StepsLeft
	m.G0 = aC + bo
	V = p
	H = c8
	I = base.B2i32(db == 0)
	W = bn
	goto x
y:
	bq = dc
	goto z
A:
	aD = 0
	de = m.G1
	if de == 2 {
		goto aK
	}
	C = H
	bt = aD
aL:
	dl = m.G1
	if dl == 2 {
		goto aM
	}
	aE = aD
aN:
	ds = m.G1
	if ds == 0 {
		goto aO
	}
	X = bt
	bv = aD
aP:
	dt = m.G1
	if dt == 0 {
		goto aQ
	}
	Y = X
aR:
	du = m.G1
	bw = 0
	if base.B2i32(du == bw)|base.B2i32(aE == bw) != 0 {
		goto aS
	}
	aF = C
aT:
	dx = m.G1
	if dx == 0 {
		goto aU
	}
	J = aF
	bx = Y
aV:
	dy = m.G1
	if dy == 0 {
		goto aW
	}
	aG = bx
aX:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(aE == 1) != 0 {
		goto aY
	}
	bz = J
aZ:
	dD = m.G1
	if dD == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dN = m.G1
	if dN == 1 {
		h = p
		i = d
		j = V
		k = H
		l = I
		n = W
		o = 0
		goto a
	}
	Z = aH
	goto B
aK:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 8
	di = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(bs)))
	dk = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	C = dj
	bt = dk
	goto aL
i:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bC
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bA
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bB
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 8
	aH = 0
	goto d
aM:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aE = dr
	goto aN
aO:
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	X = bu
	bv = bu & 32768
	goto aP
aQ:
	if bv != 0 {
		J = C
		bx = X
		goto aV
	}
	Y = int32(uint32(X)>>16) & 15
	goto aR
aS:
	m.StepsLeft = b - 1
	dv = Fn6033(m, C, Y)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bA = C
		bB = Y
		bC = 0
		goto i
	}
	aF = dv
	goto aT
aU:
	aH = aF
	goto d
aW:
	dz = *(*int32)(unsafe.Add(a, uint32(J+28)))
	aG = dz
	goto aX
aY:
	m.StepsLeft = b - 1
	dB = Fn6033(m, J, aG)
	a = m.M
	b = m.StepsLeft
	by = 1
	dC = m.G1
	if dC == by {
		bA = J
		bB = aG
		bC = by
		goto i
	}
	bz = dB
	goto aZ
a0:
	aH = bz
	goto d
C:
	aI = p - 1
	if aI != 0 {
		q = aI
		aa = Z
		goto e
	}
	K = 0
	ad = aI
	ae = H
	af = I
	ag = Z
	goto f
D:
	bE = 1
	if uint32(bE) < uint32(q) {
		goto a1
	}
	ab = bE
a2:
	ac = base.B2i32(uint32(ab) < uint32(q))
	bF = base.B2i32(ab+ac == q)
	if ab+ac == q {
		ai = p
		aP = q
		bO = bF
		aQ = ac
		e = aa
		goto I
	}
	bG = q
	bH = bF
	bI = ac
	goto E
a1:
	ab = 2
	goto a2
F:
	dR = m.G1
	if dR == 2 {
		goto a3
	}
	ah = K
	aK = 1
	aL = 3
a4:
	dZ = m.G1
	if dZ == 2 {
		goto a5
	}
	aM = 0
a6:
	d6 = m.G1
	bJ = 0
	if base.B2i32(d6 == bJ)|base.B2i32(aM == bJ) != 0 {
		goto a7
	}
	aN = ah
a8:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aM == 1) != 0 {
		goto a9
	}
ba:
	eb = m.G1
	if eb == 0 {
		goto bb
	}
bc:
	bN = 1
	el = m.G1
	if el == bN {
		h = K
		i = d
		j = ad
		k = ae
		l = af
		n = ag
		o = bN
		goto a
	}
	goto G
a3:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 12
	dV = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dX = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	ah = dW
	aK = dX
	aL = dY
	goto a4
j:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bM
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aL
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	goto bc
a5:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aM = d5
	goto a6
a7:
	m.StepsLeft = b - 1
	d7 = Fn10881(m, ah, aK, aL)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		bL = ah
		bM = 0
		goto j
	}
	aN = d7
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5273(m, aN)
	a = m.M
	b = m.StepsLeft
	bK = 1
	ea = m.G1
	if ea == bK {
		bL = aN
		bM = bK
		goto j
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	eo = m.G0
	bP = 16
	aR = eo - bP
	m.G0 = aR
	m.StepsLeft = b - 1
	bQ = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bQ
	ep = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	m.StepsLeft = b - 1
	eq = Fn10862(m, ep)
	a = m.M
	b = m.StepsLeft
	m.G0 = aR + bP
	aj = base.B2i32(eq != 0)
	goto K
L:
	if aj != 0 {
		r = aP
		b1 = aj
		goto P
	}
	es = m.G0
	aS = es - 16
	m.G0 = aS
	m.StepsLeft = b - 1
	bR = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bR
	et = *(*int32)(unsafe.Add(a, uint32(bR+8)))
	m.StepsLeft = b - 1
	bS = Fn10886(m, et)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		goto bd
	}
	ak = 0
be:
	m.G0 = aS + 16
	bT = 0
	bU = base.B2i32(ak&1 == bT)
	if bU == bT {
		goto bf
	}
	m.StepsLeft = b - 1
	ew = Fn10035(m, ak)
	a = m.M
	b = m.StepsLeft
	bV = ew
bg:
	al = bV
	aT = bU
	goto M
bd:
	eu = *(*int32)(unsafe.Add(a, uint32(bS+8)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu+32)))
	ak = ev
	goto be
bf:
	bV = ak<<8 | 14
	goto bg
N:
	aU = 0
	ey = m.G1
	if ey == 2 {
		goto bh
	}
	am = T
	aV = al
	aW = ai
	aX = d
	aY = aU
	bW = aU
bi:
	eJ = m.G1
	if eJ == 2 {
		goto bj
	}
	bX = aU
bk:
	eQ = m.G1
	if eQ == 0 {
		goto bl
	}
	aZ = bW
bm:
	eS = m.G1
	bY = 0
	if base.B2i32(eS == bY)|base.B2i32(bX == bY) != 0 {
		goto bn
	}
	bZ = am
bo:
	eV = m.G1
	if eV == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e5 = m.G1
	if e5 == 1 {
		h = ai
		i = d
		j = al
		k = aT
		l = aQ
		n = e
		o = 2
		goto a
	}
	a0 = b0
	goto O
bh:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 24
	eC = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(D)))
	eE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(D)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(D)+20))
	am = eD
	aV = eE
	aW = eF
	aX = eG
	aY = eH
	bW = eI
	goto bi
bq:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(E))) = am
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aZ
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 24
	b0 = 0
	goto k
bj:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	bX = eP
	goto bk
bl:
	m.StepsLeft = b - 1
	eR = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	aZ = eR
	goto bm
bn:
	m.StepsLeft = b - 1
	eT = Fn4933(m, am, aV, aW, aX, aY, aZ)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto bq
	}
	bZ = eT
	goto bo
bp:
	b0 = bZ
	goto k
Q:
	b2 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b2
	b3 = 2
	L = b3
	t = b2
	an = base.B2i32(r != b3)
	goto R
S:
	if an != 0 {
		cd = L
		a2 = an
		goto X
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if a1 == 2 {
		O = L
		as = t
		at = a1
		goto c
	}
	N = a1
	goto T
U:
	b4 = 0
	fa = m.G1
	if fa == 2 {
		goto br
	}
	u = N
bs:
	fh = m.G1
	if fh == 2 {
		goto bt
	}
	b5 = b4
bu:
	fo = m.G1
	if fo != 0 {
		goto bv
	}
	b6 = base.B2i32(u == 0)
bw:
	fp = m.G1
	if fp == 0 {
		goto bx
	}
by:
	fr = m.G1
	b7 = 0
	if base.B2i32(fr == b7)|base.B2i32(b5 == b7) != 0 {
		goto bz
	}
	b8 = u
bA:
	b9 = b8
bB:
	fu = m.G1
	if fu == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fF = m.G1
	if fF == 1 {
		h = L
		i = d
		j = r
		k = t
		l = N
		n = e
		o = 3
		goto a
	}
	ao = cb
	goto V
br:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	u = fg
	goto bs
bD:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + ca
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = u
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + ca
	cb = 0
	goto l
bt:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	b5 = fn
	goto bu
bv:
	b6 = b4
	goto bw
bx:
	if b6 != 0 {
		goto m
	}
	if u&3 != 0 {
		goto m
	}
	fq = *(*int32)(unsafe.Add(a, uint32(u)))
	if fq&31 == 5 {
		b9 = u
		goto bB
	}
m:
	goto by
bz:
	m.StepsLeft = b - 1
	fs = Fn7702(m, u, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		goto bD
	}
	b8 = fs
	goto bA
bC:
	cb = b9
	goto l
W:
	if ao != 2 {
		O = ao
		as = t
		at = N
		goto c
	}
	cc = d + 4
	fH = *(*int32)(unsafe.Add(a, uint32(cc)))
	a8 = cc
	v = t
	g = fH
	goto h
Y:
	if uint32(r) < 3 {
		O = t
		as = t
		at = a2
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3
	ap = 2
	ce = *(*int32)(unsafe.Add(a, uint32(d+8)))
	fJ = base.B2i32(a3 == ap)
	if a3 == ap {
		a8 = fJ
		v = ap
		g = ce
		goto h
	}
	aq = c + 16
	a4 = ap
	a5 = ce
	goto Z
aa:
	a6 = 0
	fL = m.G1
	if fL == 2 {
		goto bE
	}
	ar = aq
	cg = a6
bF:
	fS = m.G1
	if fS == 2 {
		goto bG
	}
	ch = a6
bH:
	fZ = m.G1
	if fZ == 0 {
		goto bI
	}
	A = cg
	cj = a6
bJ:
	f0 = m.G1
	if f0 == 0 {
		goto bK
	}
bL:
	f2 = m.G1
	ck = 0
	if base.B2i32(f2 == ck)|base.B2i32(ch == ck) != 0 {
		goto bM
	}
	a7 = A
bN:
	f5 = m.G1
	if f5 == 0 {
		goto bO
	}
bP:
	cl = a7
bQ:
	f6 = m.G1
	if f6 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gg = m.G1
	if gg == 1 {
		h = aq
		i = d
		j = r
		k = a4
		l = a5
		n = e
		o = 4
		goto a
	}
	co = cn
	goto ab
bE:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 8
	fP = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cf)))
	fR = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	ar = fQ
	cg = fR
	goto bF
bS:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = 0
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ar
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = A
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 8
	cn = 0
	goto n
bG:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	ch = fY
	goto bH
bI:
	ci = *(*int32)(unsafe.Add(a, uint32(ar)))
	A = ci
	cj = base.B2i32(ci == 0)
	goto bJ
bK:
	if cj != 0 {
		goto o
	}
	if A&3 != 0 {
		goto o
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if f1&31 == 5 {
		cl = A
		goto bQ
	}
o:
	goto bL
bM:
	m.StepsLeft = b - 1
	f3 = Fn7699(m, A, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bS
	}
	a7 = f3
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(ar))) = a7
	goto bP
bR:
	cn = cl
	goto n
ac:
	gi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = gi
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	if g == 2 {
		P = -1
		w = v
		x = g
		goto b
	}
	cq = 0
	cr = base.B2i32(g&1 == cq)
	if cr != cq {
		a9 = cr
		goto af
	}
	P = g >> 1
	w = v
	x = g
	goto b
ag:
	m.StepsLeft = b - 1
	gl = Fn7484(m, g)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		h = a9
		i = d
		j = r
		k = v
		l = g
		n = e
		o = 5
		goto a
	}
	ba = gl
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	cs = -1
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	au = c + 16
	goto al
am:
	m.StepsLeft = b - 1
	Fn6586(m, T, r, d, e, au)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		h = au
		i = d
		j = r
		k = w
		l = x
		n = e
		o = 6
		goto a
	}
	goto an
ao:
	ct = 2
	cu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cu == ct {
		bj = ct
		goto g
	}
	y = cu
	av = base.B2i32(e == 2)
	Q = 0
	goto ap
aq:
	if av != 0 {
		cC = av
		S = Q
		goto aC
	}
	gv = *(*int32)(unsafe.Add(a, _consts[51]))
	R = gv
	goto ar
as:
	cv = gw
	goto at
au:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(f == 7) != 0 {
		goto bT
	}
	bb = R
bU:
	gA = m.G1
	if gA == 0 {
		goto bV
	}
bW:
	cw = bb
	goto av
bT:
	m.StepsLeft = b - 1
	gy = Fn10027(m, 25223070, 5)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		h = y
		i = R
		j = Q
		k = w
		l = x
		n = e
		o = 7
		goto a
	}
	bb = gy
	goto bU
bV:
	*(*int32)(unsafe.Add(a, _consts[51])) = bb
	goto bW
aw:
	aw = cw
	goto ax
ay:
	m.StepsLeft = b - 1
	gD = Fn4514(m, e, 28515136, 0, -2, aw)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		h = y
		i = aw
		j = Q
		k = w
		l = x
		n = e
		o = 8
		goto a
	}
	cx = gD
	goto az
aA:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cz = base.B2i32(cy != 10)
	cA = cz
	cB = cz & base.B2i32(cy&-3 != 0)
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(S)
	ax = c + 4
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn6587(m, ax, y)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		h = y
		i = ax
		j = S
		k = w
		l = x
		n = e
		o = 9
		goto a
	}
	goto aG
aH:
	bc = 0
	gK = m.G1
	if gK == 2 {
		goto bX
	}
	bd = 3313
	be = c
	bf = 3314
	ay = y
	cD = bc
	cE = bc
bY:
	gV = m.G1
	if gV == 2 {
		goto bZ
	}
	cF = bc
b0:
	g2 = m.G1
	if g2 == 0 {
		goto b1
	}
	bh = cD
	bi = cE
b2:
	g4 = m.G1
	cH = 0
	if base.B2i32(g4 == cH)|base.B2i32(cF == cH) != 0 {
		goto b3
	}
	cI = ay
b4:
	g7 = m.G1
	if g7 == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hh = m.G1
	if hh == 1 {
		h = y
		i = ax
		j = S
		k = w
		l = x
		n = e
		o = 10
		goto a
	}
	cK = cJ
	goto aI
bX:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 24
	gO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(F)))
	gQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(F)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(F)+20))
	bd = gP
	be = gQ
	bf = gR
	ay = gS
	cD = gU
	cE = gT
	goto bY
b6:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = 0
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bh
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 24
	cJ = 0
	goto p
bZ:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	cF = g1
	goto b0
b1:
	g3 = m.G0
	bg = g3 - 16
	m.G0 = bg
	m.StepsLeft = b - 1
	cG = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cG
	bh = cG
	bi = bg
	goto b2
b3:
	m.StepsLeft = b - 1
	g5 = Fn5316(m, bh, bd, be, bf, ay)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		goto b6
	}
	cI = g5
	goto b4
b5:
	m.G0 = bi + 16
	cJ = cI
	goto p
aJ:
	m.G0 = c + 32
	m.StepsLeft = b
	return bj
}
func Fn6544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cE, cF, cG, cH, cI, g, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, t, u, K, aa, bq, br, aH, x, bs, ab, y, cU, cV, cW int32
	var cX, cY, cZ, c0, f, c1, c2, bt, bu, ac, h, ad, c3, c4, N, ae int32
	var bv, bw, af, aI, ag, aJ, A, c, ah, c5, ai, bx, aK, aL, aj, c6 int32
	var by, c7, c8, bz, ak, C, d, c9, al, da, aM, db, dc, dd, de, df int32
	var bA, dg, dh, am, bB, di, dj, dk, dl, dm, dn, do, bC, dp, bD, D int32
	var bE, dq, dr, ds, bF, dt, du, aN, dv, bG, dw, dx, dy, dz, dA, dB int32
	var dC, bH, dD, dE, dF, bI, bJ, dG, bK, dH, dI, an, dJ, dK, dL, bL int32
	var dM, bM, bN, aO, dN, dO, dP, aP, dQ, ao, dR, e, bO, bP, bQ, v int32
	var ap, dS, dT, bR, aQ, E, dU, bS, dV, dW, aR, bT, dX, bU, dY, dZ int32
	var bV, O, d0, d1, d2, d3, d4, d5, aq, d6, d7, d8, d9, ar, aS, aT int32
	var aU, ea, eb, ec, ed, ee, ef, eg, eh, bW, bX, ei, ej, bY, ek, el int32
	var em, en, eo, ep, eq, as, er, es, et, bZ, eu, aV, ev, aW, at, ew int32
	var ex, ey, b0, b1, i, ez, b2, au, L, eA, b3, eB, b4, av, eC, aX int32
	var eD, eE, eF, eG, eH, aY, eI, eJ, eK, aZ, z, b5, eL, eM, eN, eO int32
	var eP, eQ, eR, a0, eS, eT, a1, b6, aw, eU, eV, eW, b7, eX, eY, a2 int32
	var eZ, ax, e0, e1, b8, e2, b9, e3, ca, cb, e4, e5, e6, e7, e8, e9 int32
	var a3, fa, fb, fc, cc, fd, cd, fe, ay, ce, cf, cg, az, a4, F, G int32
	var ff, fg, a5, aA, ch, ci, cj, ck, a6, P, fh, a7, fi, fj, fk, fl int32
	var fm, a8, fn, fo, fp, Q, cl, cm, fq, fr, fs, ft, fu, fv, fw, cn int32
	var fx, co, fy, aB, aC, fz, cp, a9, fA, fB, H, fC, ba, cq, fD, cr int32
	var cs, fE, fF, fG, fH, fI, fJ, bb, fK, fL, fM, ct, fN, aD, fO, B int32
	var I, R, J, fP, fQ, cu, cv, bc, fR, fS, fT, fU, fV, cw, aE, S int32
	var T, U, fW, fX, fY, aF, fZ, cx, V, W, X, Y, Z, f0, f1, bd int32
	var be, bf, bg, bh, bi, bj, f2, cy, cz, f3, f4, f5, f6, f7, bk, f8 int32
	var f9, ga, aG, bl, bm, gb, gc, gd, ge, gf, gg, gh, bn, gi, cA, gj int32
	var gk, bo, gl, cB, gm, gn, cC, cD, gp, gq, gr, gs, gt, gu, bp, gv int32
	var gw, gx, gy, gz, j, k, l, n, o, p, q, r, gA, gB, gC, gD int32
	var gE, gF, s, gG, gH, gI int32
	w = 0
	cE = m.G1
	if cE == 2 {
		goto p
	}
	t = l0
	u = l1
	K = l2
	aa = w
	bq = w
	br = w
	aH = w
	x = w
	bs = w
	ab = w
	y = w
q:
	cU = m.G1
	if cU == 2 {
		goto r
	}
	f = w
s:
	c1 = m.G1
	if c1 == 0 {
		goto t
	}
	ac = bq
	h = br
	ad = bs
u:
	c3 = m.G1
	if c3 == 0 {
		goto v
	}
	ag = aa
	aJ = ac
	A = aH
	c = ad
	ah = ab
w:
	c5 = m.G1
	if c5 == 0 {
		goto x
	}
	aL = ag
	aj = aJ
y:
	c6 = m.G1
	by = 0
	if base.B2i32(c6 == by)|base.B2i32(f == by) != 0 {
		goto z
	}
	bz = ah
A:
	ak = aL
	C = aj
	d = bz
d:
	c9 = m.G1
	if c9 == 0 {
		goto B
	}
	al = ak
C:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	bK = al
E:
	dH = m.G1
	if dH == 0 {
		goto F
	}
	an = bK
G:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	bL = an
I:
	dM = m.G1
	if dM == 0 {
		goto J
	}
	bN = bL
K:
	aO = bN
L:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	aP = aO
N:
	dQ = m.G1
	if dQ != 0 {
		goto O
	}
	ao = base.B2i32(aP == 0)
P:
	dR = m.G1
	if dR == 0 {
		goto Q
	}
	e = A
	bO = x
R:
	bP = ao
	bQ = C
	v = bO
	ap = y
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = m.G1
	if dS == 0 {
		goto T
	}
	aQ = bP
	E = bQ
U:
	dU = m.G1
	if dU == 0 {
		goto V
	}
	O = aQ
W:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
	aV = E
Y:
	ev = m.G1
	if ev == 0 {
		b1 = O
		i = aV
		goto Z
	}
	aW = O
	at = aV
aa:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
	b0 = at
ac:
	b1 = aW
	i = b0
Z:
	ez = m.G1
	if ez == 0 {
		goto ad
	}
	au = b1
	L = ap
ae:
	eA = m.G1
	if eA == 0 {
		goto af
	}
	av = L
ag:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
	cd = au
ai:
	fe = m.G1
	if fe == 0 {
		goto aj
	}
	cf = cd
	cg = i
ak:
	az = cf
	a4 = cg
	F = v
	G = av
al:
	ff = m.G1
	if ff == 0 {
		goto am
	}
	a6 = az
	P = a4
an:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(f == 7) != 0 {
		goto ao
	}
	aD = a6
ap:
	fO = m.G1
	if fO == 0 {
		goto aq
	}
	B = aD
	I = P
	R = F
	J = G
b:
	fP = m.G1
	if fP == 0 {
		goto ar
	}
	bc = R
as:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(f == 8) != 0 {
		goto at
	}
au:
	fT = m.G1
	if fT == 0 {
		goto av
	}
	cw = bc
aw:
	aE = B
	S = I
	T = cw
	U = J
e:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(f == 9) != 0 {
		goto ax
	}
	aF = aE
ay:
	fZ = m.G1
	if aF != 0 {
		goto az
	}
	cx = 1
aA:
	if cx == 0 {
		bP = aF
		bQ = S
		v = T
		ap = U
		goto S
	}
	V = aF
	W = S
	X = e
	Y = T
	Z = U
c:
	f0 = m.G1
	if f0 == 0 {
		goto aB
	}
	bd = V
	be = W
	bf = X
	bg = Y
	bh = c
	bi = d
	bj = Z
f:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(f == 10) != 0 {
		goto aC
	}
aD:
	gz = m.G1
	if gz == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 44
	cI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = cJ
	u = cT
	K = cK
	aa = cL
	bq = cM
	br = cN
	aH = cP
	x = cO
	bs = cQ
	ab = cR
	y = cS
	goto q
a:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = r
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = q
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 44
	m.StepsLeft = b
	return 0
r:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	f = c0
	goto s
t:
	c2 = m.G0
	bt = c2 - 16
	m.G0 = bt
	bu = 0
	ac = bu
	h = bt
	ad = base.B2i32(t < bu)
	goto u
v:
	if ad != 0 {
		bd = aa
		be = ac
		bf = aH
		bg = x
		bh = ad
		bi = ab
		bj = y
		goto f
	}
	if t <= 0 {
		goto aF
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(u)))
	N = 1
	ae = c4
aG:
	if uint32(t) <= uint32(N) {
		goto aH
	}
	bv = 2
	bw = *(*int32)(unsafe.Add(a, uint32(N<<(uint(bv)%32)+u)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bw
	af = N + 1
	aI = base.B2i32(bw == bv)
aI:
	if t != af {
		bd = aa
		be = af
		bf = aI
		bg = x
		bh = ae
		bi = ab
		bj = y
		goto f
	}
	ag = base.B2i32(ae == 2)
	aJ = af
	A = aI
	c = ae
	ah = 0
	goto w
aF:
	N = ac
	ae = 2
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 2
	af = N
	aI = 1
	goto aI
x:
	if ag != 0 {
		ak = ag
		C = aJ
		d = ah
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	bx = 0
	aK = base.B2i32(ai&1 == bx)
	if aK != bx {
		aL = aK
		aj = ai
		goto y
	}
	ak = aK
	C = ai
	d = ai >> 1
	goto d
z:
	m.StepsLeft = b - 1
	c7 = Fn7484(m, aj)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		j = aL
		k = aj
		l = A
		n = x
		o = c
		p = ah
		q = y
		r = 0
		goto a
	}
	bz = c7
	goto A
B:
	if A != 0 {
		aO = ak
		goto L
	}
	al = h + 12
	goto C
D:
	aM = 0
	db = m.G1
	if db == 2 {
		goto aJ
	}
	am = al
	bB = aM
aK:
	di = m.G1
	if di == 2 {
		goto aL
	}
	bC = aM
aM:
	dp = m.G1
	if dp == 0 {
		goto aN
	}
	D = bB
	bE = aM
aO:
	dq = m.G1
	if dq == 0 {
		goto aP
	}
aQ:
	ds = m.G1
	bF = 0
	if base.B2i32(ds == bF)|base.B2i32(bC == bF) != 0 {
		goto aR
	}
	aN = D
aS:
	dv = m.G1
	if dv == 0 {
		goto aT
	}
aU:
	bG = aN
aV:
	dw = m.G1
	if dw == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bJ = 1
	dG = m.G1
	if dG == bJ {
		j = al
		k = C
		l = A
		n = x
		o = c
		p = d
		q = y
		r = bJ
		goto a
	}
	bK = bI
	goto E
aJ:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 8
	df = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(bA)))
	dh = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	am = dg
	bB = dh
	goto aK
aX:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = am
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = D
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 8
	bI = 0
	goto g
aL:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bC = do
	goto aM
aN:
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	D = bD
	bE = base.B2i32(bD == 0)
	goto aO
aP:
	if bE != 0 {
		goto h
	}
	if D&3 != 0 {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(D)))
	if dr&31 == 5 {
		bG = D
		goto aV
	}
h:
	goto aQ
aR:
	m.StepsLeft = b - 1
	dt = Fn7699(m, D, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aX
	}
	aN = dt
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(am))) = aN
	goto aU
aW:
	bI = bG
	goto g
F:
	dI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = dI
	goto G
H:
	m.StepsLeft = b - 1
	dK = Fn9557(m, an, 0)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		j = an
		k = C
		l = A
		n = x
		o = c
		p = d
		q = y
		r = 2
		goto a
	}
	bL = dK
	goto I
J:
	bM = u + 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = 2
	bN = bM
	goto K
M:
	m.StepsLeft = b - 1
	dO = Fn6431(m, K)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = aO
		k = C
		l = A
		n = x
		o = c
		p = d
		q = y
		r = 3
		goto a
	}
	aP = dO
	goto N
O:
	ao = aP
	goto P
Q:
	if ao != 0 {
		V = ao
		W = C
		X = A
		Y = x
		Z = y
		goto c
	}
	e = K + 20
	bO = c
	goto R
T:
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	bR = *(*int32)(unsafe.Add(a, uint32(dT+4)))
	aQ = base.B2i32(bR == 0)
	E = bR
	goto U
V:
	if aQ != 0 {
		goto i
	}
	if E&3 != 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	dV = base.B2i32(bS&31 == 11)
	if bS&31 == 11 {
		aW = dV
		at = E
		goto aa
	}
i:
	dW = m.G0
	aR = dW - 16
	m.G0 = aR
	m.StepsLeft = b - 1
	bT = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bT
	dX = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.StepsLeft = b - 1
	bU = Fn10886(m, dX)
	a = m.M
	b = m.StepsLeft
	if bU != 0 {
		goto aY
	}
	bV = 0
aZ:
	m.G0 = aR + 16
	O = bV
	goto W
aY:
	dY = *(*int32)(unsafe.Add(a, uint32(bU+8)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+32)))
	bV = dZ
	goto aZ
X:
	d1 = m.G1
	if d1 == 2 {
		goto a0
	}
	ar = E
	aS = O
	aT = t
	aU = u
a1:
	ea = m.G1
	eb = m.G1
	if eb == 2 {
		goto a2
	}
	bW = 0
a3:
	if base.B2i32(ea == 0)|base.B2i32(bW == 0) != 0 {
		goto a4
	}
	bY = ar
a5:
	ek = m.G1
	if ek == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eu = m.G1
	if eu == 1 {
		j = O
		k = E
		l = e
		n = v
		o = c
		p = d
		q = ap
		r = 4
		goto a
	}
	aV = bZ
	goto Y
a0:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 16
	d5 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = d6
	aS = d7
	aT = d8
	aU = d9
	goto a1
a7:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bX
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aU
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 16
	bZ = 0
	goto j
a2:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bW = eh
	goto a3
a4:
	bX = 0
	m.StepsLeft = b - 1
	ei = Fn10948(m, ar, aS, aT, aU, bX)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		goto a7
	}
	bY = ei
	goto a5
a6:
	bZ = bY
	goto j
ab:
	m.StepsLeft = b - 1
	ex = Fn6493(m, t, u, at)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		j = aW
		k = at
		l = e
		n = v
		o = c
		p = d
		q = ap
		r = 5
		goto a
	}
	b0 = ex
	goto ac
ad:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = b2
	L = base.B2i32(b2 == 2)
	goto ae
af:
	if L == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	eB = base.B2i32(i == 2)
	if i == 2 {
		B = c
		I = i
		R = eB
		J = L
		goto b
	}
	b4 = base.B2i32(c != 2)
	if c != 2 {
		az = c
		a4 = b4
		F = c
		G = L
		goto al
	}
	B = c
	I = b4
	R = c
	J = L
	goto b
a9:
	av = b3
	goto ag
a8:
	b3 = base.B2i32(i != 2)
	if i != 2 {
		goto a9
	}
	B = v
	I = i
	R = v
	J = b3
	goto b
ah:
	aX = 0
	eD = m.G1
	if eD == 2 {
		goto ba
	}
	aZ = au
	z = i
	b5 = aX
bb:
	eL = m.G1
	if eL == 2 {
		goto bc
	}
	a0 = aX
bd:
	eS = m.G1
	if eS == 0 {
		goto be
	}
	b6 = aX
	aw = b5
bf:
	eU = m.G1
	if eU == 0 {
		goto bg
	}
bh:
	eW = m.G1
	b7 = 0
	if base.B2i32(eW == b7)|base.B2i32(a0 == b7) != 0 {
		goto bi
	}
	a2 = z
bj:
	eZ = m.G1
	if eZ == 0 {
		goto bk
	}
bl:
	ax = a2
bm:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(a0 == 1) != 0 {
		goto bn
	}
	b9 = ax
bo:
	e3 = m.G1
	if e3 == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fd = m.G1
	if fd == 1 {
		j = au
		k = i
		l = e
		n = v
		o = c
		p = d
		q = av
		r = 6
		goto a
	}
	cd = cc
	goto ai
ba:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(aY)))
	eJ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	aZ = eI
	z = eJ
	b5 = eK
	goto bb
l:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = cb
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = aw
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 12
	cc = 0
	goto k
bc:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	a0 = eR
	goto bd
be:
	eT = m.G0
	a1 = eT - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = z
	b6 = base.B2i32(z == 0)
	aw = a1
	goto bf
bg:
	if b6 != 0 {
		goto m
	}
	if z&3 != 0 {
		goto m
	}
	eV = *(*int32)(unsafe.Add(a, uint32(z)))
	if eV&31 == 5 {
		ax = z
		goto bm
	}
m:
	goto bh
bi:
	m.StepsLeft = b - 1
	eX = Fn7699(m, z, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		ca = z
		cb = 0
		goto l
	}
	a2 = eX
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a2
	goto bl
bn:
	m.StepsLeft = b - 1
	e1 = Fn9688(m, aZ, ax)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	e2 = m.G1
	if e2 == b8 {
		ca = ax
		cb = b8
		goto l
	}
	b9 = e1
	goto bo
bp:
	m.G0 = aw + 16
	cc = b9
	goto k
aj:
	ay = 2
	ce = base.B2i32(v == ay)
	if v == ay {
		B = ay
		I = ce
		R = v
		J = av
		goto b
	}
	cf = ay
	cg = ce
	goto ak
am:
	if t <= 0 {
		V = az
		W = a4
		X = e
		Y = F
		Z = G
		goto c
	}
	fg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(fg+12)))
	if d <= a5 {
		V = az
		W = a5
		X = e
		Y = F
		Z = G
		goto c
	}
	aA = d - a5
	ch = 0
	ci = base.B2i32(aA+1073741824 < ch)
	if ci != ch {
		a6 = ci
		P = aA
		goto an
	}
	cj = 1
	ck = aA<<(uint(cj)%32) | cj
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	aE = ck
	S = aA
	T = F
	U = G
	goto e
ao:
	a7 = 0
	fi = m.G1
	if fi == 2 {
		goto bq
	}
	Q = P
	cl = a7
	cm = a7
br:
	fq = m.G1
	if fq == 2 {
		goto bs
	}
	cn = a7
bt:
	fx = m.G1
	if fx == 0 {
		goto bu
	}
	aB = cl
	aC = cm
bv:
	fz = m.G1
	cp = 0
	if base.B2i32(fz == cp)|base.B2i32(cn == cp) != 0 {
		goto bw
	}
	H = aB
bx:
	fC = m.G1
	if fC == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fN = m.G1
	if fN == 1 {
		j = a6
		k = P
		l = e
		n = F
		o = c
		p = d
		q = G
		r = 7
		goto a
	}
	aD = ct
	goto ap
bq:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 12
	fm = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(a8)))
	fo = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	Q = fn
	cl = fo
	cm = fp
	goto br
bz:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = 0
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = Q
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = aC
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 12
	ct = 0
	goto n
bs:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	cn = fw
	goto bt
bu:
	co = Q >> 31
	fy = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = fy
	aC = co ^ Q - co
	goto bv
bw:
	a9 = 1
	m.StepsLeft = b - 1
	fA = Fn4236(m, aB, a9, a9)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == a9 {
		goto bz
	}
	H = fA
	goto bx
by:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba&16384 != 0 {
		goto bA
	}
	fD = *(*int32)(unsafe.Add(a, uint32(H+16)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = aC
	cr = ba
	cs = 1
bB:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = cs
	if Q < 0 {
		goto bC
	}
bD:
	ct = H
	goto n
bA:
	cq = ba&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(H))) = cq
	cr = cq
	cs = aC
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(H))) = cr & -8193
	goto bD
aq:
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	aE = aD
	S = P
	T = F
	U = G
	goto e
ar:
	fQ = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+41))))
	cv = base.B2i32(cu == 255)
	if cu == 255 {
		V = B
		W = I
		X = e
		Y = cv
		Z = J
		goto c
	}
	bc = cv
	goto as
at:
	m.StepsLeft = b - 1
	Fn6434(m, K)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		j = B
		k = I
		l = e
		n = bc
		o = c
		p = d
		q = J
		r = 8
		goto a
	}
	goto au
av:
	fU = *(*int32)(unsafe.Add(a, uint32(e)))
	fV = 1
	*(*uint8)(unsafe.Add(a, uint32(fU+41))) = uint8(fV)
	cw = B
	goto aw
ax:
	m.StepsLeft = b - 1
	fX = Fn6431(m, K)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		j = aE
		k = S
		l = e
		n = T
		o = c
		p = d
		q = U
		r = 9
		goto a
	}
	aF = fX
	goto ay
az:
	cx = fZ
	goto aA
aB:
	f1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	m.StepsLeft = b
	return f1
aC:
	cy = 0
	cz = 2
	f3 = m.G1
	if f3 == cz {
		goto bE
	}
	aG = t
	bl = cy
	bm = cz
bF:
	gb = m.G1
	if gb == 2 {
		goto bG
	}
	bn = cy
bH:
	gi = m.G1
	cA = 0
	if base.B2i32(gi == cA)|base.B2i32(bn == cA) != 0 {
		goto bI
	}
	bo = aG
bJ:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(bn == 1) != 0 {
		goto bK
	}
bL:
	gn = m.G1
	if gn == 0 {
		goto bM
	}
bN:
	gy = m.G1
	if gy == 1 {
		j = bd
		k = be
		l = bf
		n = bg
		o = bh
		p = bi
		q = bj
		r = 10
		goto a
	}
	goto aD
bE:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 12
	f7 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	f9 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	aG = f8
	bl = f9
	bm = ga
	goto bF
o:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = cD
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = cC
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bm
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 12
	goto bN
bG:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	bn = gh
	goto bH
bI:
	m.StepsLeft = b - 1
	gj = Fn10881(m, aG, bl, bm)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		cC = aG
		cD = 0
		goto o
	}
	bo = gj
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn5273(m, bo)
	a = m.M
	b = m.StepsLeft
	cB = 1
	gm = m.G1
	if gm == cB {
		cC = bo
		cD = cB
		goto o
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bN, bO, bP, bQ, bR, d, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, z, F, h, S, a5, a6, G, a7, v, A, w, x, b4 int32
	var b5, b6, b7, b8, b9, ca, f, cb, cc, a8, cd, ce, L, c, N, cf int32
	var cg, a9, aC, ch, ci, cj, ck, cl, aD, cm, cn, co, aE, ba, bb, cp int32
	var cq, cr, cs, ct, cu, cv, aF, cw, aG, cx, cy, cz, af, ag, aH, cA int32
	var bc, cB, cC, T, cD, cE, cF, bd, be, cG, cH, bf, cI, cJ, bg, bh int32
	var cK, cL, cM, cN, cO, cP, aI, cQ, cR, cS, bi, cT, ah, cU, U, cV int32
	var cW, cX, cY, cZ, H, c0, c1, c2, c3, c4, c5, c6, aJ, ai, O, aj int32
	var ak, bj, bk, c7, c8, c9, da, db, dc, dd, P, de, df, bl, dg, V int32
	var aK, dh, bm, di, dj, B, dk, al, dl, dm, Q, dn, do, bn, dp, W int32
	var dq, dr, ds, dt, du, dv, bo, bp, dw, dx, dy, dz, X, Y, Z, aa int32
	var dA, dB, dC, dD, dE, dF, I, dG, dH, dI, bq, br, dJ, C, dK, bs int32
	var dL, dM, am, aL, an, dN, bt, dO, dP, R, dQ, bu, bv, aM, bw, aN int32
	var aO, aP, dR, dS, dT, y, g, D, bx, J, dU, ao, dV, dW, dX, aQ int32
	var dY, by, ap, ab, dZ, d0, d1, K, d2, d3, d4, E, d5, d6, aR, d7 int32
	var bz, d8, aq, ar, as, ac, d9, bA, ea, eb, ad, ec, bB, aS, bC, at int32
	var aT, aU, ed, aV, aW, ee, ef, aX, eg, eh, bD, bE, bF, bG, aY, aZ int32
	var a0, ei, bH, ej, bI, au, av, aw, ax, ay, a1, ek, el, em, ae, en int32
	var a2, a3, eo, ep, az, aA, a4, bJ, eq, bK, bL, er, es, aB, et, bM int32
	var eu, i, j, k, l, n, o, p, q, r, s, t, ev, ew, ex, ey int32
	var ez, eA, e, eB, eC, eD int32
	_, _ = cH, dx
	u = 0
	bN = m.G1
	if bN == 2 {
		goto i
	}
	z = l0
	F = l1
	h = l2
	S = l3
	a5 = u
	a6 = u
	G = u
	a7 = u
	v = u
	A = u
	w = u
	x = u
j:
	b4 = m.G1
	if b4 == 2 {
		goto k
	}
	f = u
l:
	cb = m.G1
	if cb == 0 {
		goto m
	}
	L = a5
	c = a6
	N = a7
n:
	cf = m.G1
	if cf == 0 {
		goto o
	}
p:
	cg = m.G1
	a9 = 0
	if base.B2i32(cg == a9)|base.B2i32(f == a9) != 0 {
		goto q
	}
	ah = S
r:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	C = ah
t:
	dK = m.G1
	if dK == 0 {
		goto u
	}
	am = h
	aL = L
	an = N
v:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	R = am
x:
	dQ = m.G1
	if dQ == 0 {
		goto y
	}
	aN = F
	aO = aL
	aP = an
z:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	dT = m.G1
	if dT == 0 {
		goto b
	}
	y = aN
	g = R
	D = C
	bx = aO
	J = aP
C:
	dU = m.G1
	if dU == 0 {
		goto D
	}
	ao = bx
E:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
	aQ = ao
G:
	dY = m.G1
	if dY == 0 {
		goto H
	}
	ap = aQ
	ab = G
I:
	dZ = m.G1
	if dZ == 0 {
		goto J
	}
	K = A
K:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
	E = ap
M:
	d5 = m.G1
	if d5 == 0 {
		goto N
	}
	aq = ab
	ar = v
	as = w
	ac = x
O:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 6) != 0 {
		goto P
	}
	ad = aq
Q:
	ec = m.G1
	if ec == 0 {
		goto R
	}
	at = ad
	aT = ar
	aU = as
S:
	ed = m.G1
	if ed == 0 {
		goto T
	}
	aW = at
U:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 7) != 0 {
		goto V
	}
W:
	aX = aW
d:
	eg = m.G1
	if eg != 0 {
		goto X
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bD = eh + 1
Y:
	bE = aX
	bF = aT
	bG = K
	aY = aU
	aZ = ac
	a0 = bD
Z:
	ei = m.G1
	if ei == 0 {
		goto aa
	}
	av = a0
	aw = bE
	ax = J
	ay = bF
	a1 = bG
ab:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 8) != 0 {
		goto ac
	}
	ae = ax
ad:
	en = m.G1
	if en == 0 {
		goto ae
	}
	az = y
	aA = g
	a4 = D
	bJ = av
af:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 9) != 0 {
		goto ag
	}
	aB = aA
ah:
	et = m.G1
	if et == 0 {
		goto ai
	}
b:
	eu = m.G1
	if eu == 0 {
		goto aj
	}
ak:
	m.StepsLeft = b
	return
i:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 48
	bR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = bS
	F = b3
	h = bT
	S = bU
	a5 = bV
	a6 = bW
	G = bX
	a7 = bY
	v = bZ
	A = b0
	w = b1
	x = b2
	goto j
a:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = t
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = s
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 48
	m.StepsLeft = b
	return
k:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	f = ca
	goto l
m:
	cc = m.G0
	a8 = cc + -64
	m.G0 = a8
	cd = *(*int32)(unsafe.Add(a, uint32(h+28)))
	ce = *(*int32)(unsafe.Add(a, uint32(h+32)))
	L = ce
	c = a8
	N = cd
	goto n
o:
	if L != 0 {
		y = F
		g = h
		D = S
		bx = L
		J = N
		goto C
	}
	if S != 0 {
		goto b
	}
	goto p
q:
	aC = 0
	ch = m.G1
	if ch == 2 {
		goto al
	}
	aE = h
	ba = aC
	bb = aC
am:
	cp = m.G1
	if cp == 2 {
		goto an
	}
	aF = aC
ao:
	cw = m.G1
	if cw == 0 {
		goto ap
	}
	af = aE
	ag = ba
	aH = bb
aq:
	cA = m.G1
	bc = 0
	if base.B2i32(cA == bc)|base.B2i32(aF == bc) != 0 {
		goto ar
	}
	T = af
as:
	cD = m.G1
	cE = m.G1
	if cE != 0 {
		goto at
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	bd = cF & 48
au:
	if bd != 0 {
		goto av
	}
	be = 1
aw:
	if be != 0 {
		goto ax
	}
ay:
	cJ = m.G1
	if cJ == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cT = m.G1
	if cT == 1 {
		i = F
		j = h
		k = S
		l = L
		n = G
		o = N
		p = v
		q = A
		r = w
		s = x
		t = 0
		goto a
	}
	ah = bi
	goto r
al:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 12
	cl = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aD)))
	cn = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	co = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aE = cm
	ba = co
	bb = cn
	goto am
f:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = bh
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bg
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	bi = 0
	goto e
an:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aF = cv
	goto ao
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(aE+24)))
	cx = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	cy = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	cz = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	af = cz
	ag = cx
	aH = cy
	goto aq
ar:
	m.StepsLeft = b - 1
	cB = Fn9746(m, ag, aH, af)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		bg = af
		bh = 0
		goto f
	}
	T = cB
	goto as
at:
	bd = ag
	goto au
av:
	be = cD
	goto aw
ax:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(aF == 1) != 0 {
		goto aA
	}
aB:
	goto ay
aA:
	m.StepsLeft = b - 1
	cH = Fn9574(m, T)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cI = m.G1
	if cI == bf {
		bg = T
		bh = bf
		goto f
	}
	goto aB
az:
	bi = T
	goto e
s:
	U = 0
	cV = m.G1
	if cV == 2 {
		goto aC
	}
	aJ = z
	ai = ah
	O = N
	aj = U
	ak = U
	bj = U
	bk = U
aD:
	c7 = m.G1
	if c7 == 2 {
		goto aE
	}
	P = U
aF:
	de = m.G1
	if de == 0 {
		goto aG
	}
	V = bj
	aK = bk
aH:
	dh = m.G1
	bm = 0
	if base.B2i32(dh == bm)|base.B2i32(P == bm) != 0 {
		goto aI
	}
	B = aj
aJ:
	dk = m.G1
	if dk != 0 {
		goto aK
	}
	al = base.B2i32(B != 2)
aL:
	dl = m.G1
	if dl == 0 {
		goto aM
	}
	Q = al
aN:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(P == 1) != 0 {
		goto aO
	}
	W = O
aP:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(P == 2) != 0 {
		goto aQ
	}
aR:
	ds = m.G1
	if ds == 0 {
		goto aS
	}
aT:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(P == 3) != 0 {
		goto aU
	}
aV:
	dv = m.G1
	if dv == 0 {
		goto g
	}
	bo = Q
	bp = W
aW:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(P == 4) != 0 {
		goto aX
	}
g:
	dz = m.G1
	if dz == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	br = 1
	dJ = m.G1
	if dJ == br {
		i = F
		j = h
		k = ah
		l = L
		n = G
		o = N
		p = v
		q = A
		r = w
		s = x
		t = br
		goto a
	}
	C = bq
	goto t
aC:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 28
	cZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(H)))
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aJ = c0
	ai = c6
	O = c1
	aj = c2
	ak = c3
	bj = c4
	bk = c5
	goto aD
c:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = aa
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aJ
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = aK
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 28
	bq = 0
	goto h
aE:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	P = dd
	goto aF
aG:
	df = m.G0
	bl = df - 16
	m.G0 = bl
	m.StepsLeft = b - 1
	dg = Fn5330(m)
	a = m.M
	b = m.StepsLeft
	V = bl
	aK = dg
	goto aH
aI:
	m.StepsLeft = b - 1
	di = Fn8847(m, ai, O, aj, ak)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		X = ai
		Y = O
		Z = aj
		aa = 0
		goto c
	}
	B = di
	goto aJ
aK:
	al = ai
	goto aL
aM:
	if al != 0 {
		bo = al
		bp = O
		goto aW
	}
	m.StepsLeft = b - 1
	dm = Fn5330(m)
	a = m.M
	b = m.StepsLeft
	Q = dm
	goto aN
aO:
	m.StepsLeft = b - 1
	do = Fn10727(m, Q, 3601)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dp = m.G1
	if dp == bn {
		X = Q
		Y = O
		Z = B
		aa = bn
		goto c
	}
	W = do
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5331(m, aK)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		X = Q
		Y = W
		Z = B
		aa = 2
		goto c
	}
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn6819(m, aJ, ak, 25388721, V)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		X = Q
		Y = W
		Z = B
		aa = 3
		goto c
	}
	goto aV
aX:
	m.StepsLeft = b - 1
	dx = Fn8396(m, B)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		X = bo
		Y = bp
		Z = B
		aa = 4
		goto c
	}
	goto g
aY:
	m.G0 = V + 16
	bq = B
	goto h
u:
	bs = h + 20
	dL = *(*int32)(unsafe.Add(a, uint32(bs)))
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	am = dM >> 15
	aL = bs
	an = dL
	goto v
w:
	bt = 1
	m.StepsLeft = b - 1
	dO = Fn6813(m, z, am, an, 7, bt, c)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bt {
		i = F
		j = am
		k = C
		l = aL
		n = G
		o = an
		p = v
		q = A
		r = w
		s = x
		t = 2
		goto a
	}
	R = dO
	goto x
y:
	bu = R + 8
	bv = F + 12
	aM = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aM
	*(*int32)(unsafe.Add(a, uint32(bv))) = R
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = R
	if C == 0 {
		goto b
	}
	bw = C & 3
	if bw != 0 {
		goto b
	}
	aN = bw
	aO = bu
	aP = aM
	goto z
A:
	m.StepsLeft = b - 1
	Fn5669(m, z, C)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		i = aN
		j = R
		k = C
		l = aO
		n = G
		o = aP
		p = v
		q = A
		r = w
		s = x
		t = 3
		goto a
	}
	goto B
D:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	ao = c + 40
	goto E
F:
	m.StepsLeft = b - 1
	dW = Fn7030(m, ao, g)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		i = y
		j = g
		k = D
		l = ao
		n = G
		o = J
		p = v
		q = A
		r = w
		s = x
		t = 4
		goto a
	}
	aQ = dW
	goto G
H:
	if aQ == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ap = by
	ab = base.B2i32(by != 2)
	goto I
J:
	if ab != 0 {
		d1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
		K = d1
		goto K
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bE = ab
	bF = v
	bG = A
	aY = w
	aZ = x
	a0 = d0
	goto Z
L:
	m.StepsLeft = b - 1
	d3 = Fn9553(m, ap)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		i = y
		j = g
		k = D
		l = ap
		n = ab
		o = J
		p = v
		q = K
		r = w
		s = x
		t = 5
		goto a
	}
	E = d3
	goto M
N:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aR != 0 {
		goto aZ
	}
	bz = -1
a0:
	d8 = *(*int32)(unsafe.Add(a, uint32(aR+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	aq = d8
	ar = d6
	as = bz
	ac = c + 32
	goto O
aZ:
	d7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	bz = d7 >> 15
	goto a0
P:
	bA = 1
	m.StepsLeft = b - 1
	ea = Fn6813(m, K, as, aq, 7, bA, ac)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == bA {
		i = y
		j = g
		k = D
		l = E
		n = aq
		o = J
		p = ar
		q = K
		r = as
		s = ac
		t = 6
		goto a
	}
	ad = ea
	goto Q
R:
	bB = ar + 12
	aS = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = aS
	*(*int32)(unsafe.Add(a, uint32(bB))) = ad
	bC = aS + 4
	*(*int32)(unsafe.Add(a, uint32(bC))) = ad
	at = base.B2i32(E == 0)
	aT = bC
	aU = aS
	goto S
T:
	if at != 0 {
		aX = at
		goto d
	}
	aV = E & 3
	if aV != 0 {
		aX = aV
		goto d
	}
	aW = aV
	goto U
V:
	m.StepsLeft = b - 1
	Fn5669(m, K, E)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		i = y
		j = g
		k = D
		l = E
		n = aW
		o = J
		p = aT
		q = K
		r = aU
		s = ac
		t = 7
		goto a
	}
	goto W
X:
	bD = E
	goto Y
aa:
	bH = g + 20
	ej = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a0<<(uint(au)%32) | au
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J<<(uint(au)%32) | au
	av = bI >> 15
	aw = ej
	ax = c + 16
	ay = bH
	a1 = bI
	goto ab
ac:
	m.StepsLeft = b - 1
	el = Fn6813(m, z, av, aw, 43, 2, ax)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		i = y
		j = g
		k = D
		l = av
		n = aw
		o = ax
		p = ay
		q = a1
		r = aY
		s = aZ
		t = 8
		goto a
	}
	ae = el
	goto ad
ae:
	a2 = y + 12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = a3
	*(*int32)(unsafe.Add(a, uint32(a2))) = ae
	*(*int32)(unsafe.Add(a, uint32(a3+4))) = ae
	if D == 0 {
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ay)))
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	az = a2
	aA = ep >> 15
	a4 = eo
	bJ = a3
	goto af
ag:
	bK = 9
	bL = 0
	m.StepsLeft = b - 1
	er = Fn6810(m, z, aA, a4, bK, bL, bL)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		i = az
		j = aA
		k = a4
		l = bJ
		n = aw
		o = ae
		p = ay
		q = a1
		r = aY
		s = aZ
		t = bK
		goto a
	}
	aB = er
	goto ah
ai:
	bM = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = bM
	*(*int32)(unsafe.Add(a, uint32(az))) = aB
	*(*int32)(unsafe.Add(a, uint32(bM+4))) = aB
	goto b
aj:
	m.G0 = c - -64
	goto ak
}
func Fn7093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bb, bc, bd, be, bf, c, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, i, h, J, ac, F, N, O int32
	var av, aw, P, ad, ax, Q, R, ay, ae, S, T, by, bz, bA, bB, bC int32
	var bD, bE, p, bF, bG, az, bH, bI, bJ, bK, af, U, ag, G, r, bL int32
	var aA, bM, bN, d, bO, bP, aB, aC, aD, ah, bQ, bR, V, ai, aj, bS int32
	var bT, aE, aF, f, aG, n, j, aH, aI, ak, k, K, al, q, bU, bV int32
	var W, bW, aJ, bX, bY, bZ, aK, b0, aL, b1, X, o, l, b2, aM, b3 int32
	var aN, b4, b5, H, b6, aO, Y, b7, aP, b8, b9, s, ca, am, cb, Z int32
	var cc, aQ, cd, ce, I, cf, an, ao, aa, ap, cg, ch, aR, ci, cj, L int32
	var ck, aq, cl, aS, aT, ar, as, at, cm, aU, ab, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, cn, co, au, cp, cq, cr, a8, a9 int32
	var t, u, v, w, x, y, z, A, B, C, D, E, cs, ct, cu, cv int32
	var cw, cx, e, cy, cz, cA int32
	var ba int64
	g = 0
	bb = m.G1
	if bb == 2 {
		goto b
	}
	i = l0
	h = l1
	J = l2
	ac = l3
	F = l4
	N = l5
	O = l6
	av = g
	aw = g
	P = g
	ad = g
	ax = g
	Q = g
	R = g
	ay = g
	ae = g
	S = g
	T = g
c:
	by = m.G1
	if by == 2 {
		goto d
	}
	p = g
e:
	bF = m.G1
	if bF == 0 {
		goto f
	}
	U = av
	ag = aw
	G = ax
	r = ay
g:
	bL = m.G1
	aA = 0
	if base.B2i32(bL == aA)|base.B2i32(p == aA) != 0 {
		goto h
	}
	d = ad
i:
	bO = m.G1
	if bO == 0 {
		goto j
	}
	V = U
	ai = ag
	aj = ae
k:
	bS = m.G1
	if bS == 0 {
		goto l
	}
	aF = V
	f = ai
	aG = G
	n = aj
	j = S
	aH = T
m:
	aI = aF
	ak = P
	k = aG
	K = Q
	al = R
	q = aH
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto o
	}
	W = aI
p:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
r:
	bY = m.G1
	if bY == 0 {
		goto s
	}
	X = W
	o = ak
	l = al
t:
	b2 = m.G1
	if N != 0 {
		goto u
	}
	aM = 1
v:
	if aM != 0 {
		goto w
	}
	ao = X
	aa = o
	ap = K
x:
	cg = m.G1
	if cg == 0 {
		goto y
	}
z:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(p == 5) != 0 {
		goto A
	}
	L = aa
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	aS = l
D:
	aT = ao
	ar = L
	as = ap
	at = aS
E:
	cm = m.G1
	if cm == 0 {
		goto F
	}
	aW = aT
	aX = k
	aY = q
G:
	aZ = aW
	a0 = f
	a1 = ar
	a2 = aX
	a3 = as
	a4 = at
	a5 = n
	a6 = j
	a7 = aY
H:
	cn = m.G1
	if cn == 0 {
		goto I
	}
	au = h
J:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(p == 6) != 0 {
		goto K
	}
L:
	cr = m.G1
	if cr == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
b:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 72
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	br = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = bg
	h = bx
	J = bh
	ac = bi
	F = bj
	N = bk
	O = bl
	av = bm
	aw = bn
	P = bo
	ad = bq
	ax = bp
	Q = bs
	R = br
	ay = bt
	ae = bu
	S = bv
	T = bw
	goto c
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = E
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = D
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 72
	m.StepsLeft = b
	return
d:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	p = bE
	goto e
f:
	bG = m.G0
	az = bG - 32
	m.G0 = az
	bH = *(*int32)(unsafe.Add(a, uint32(J+4)))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if bJ&16 != 0 {
		goto O
	}
	af = 0
P:
	U = af + 44
	ag = af
	G = bI
	r = az
	goto g
O:
	bK = *(*int32)(unsafe.Add(a, uint32(i+8)))
	af = bK
	goto P
h:
	m.StepsLeft = b - 1
	bM = Fn6814(m, U, 36)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		t = h
		u = U
		v = ag
		w = P
		x = ad
		y = G
		z = Q
		A = R
		B = ae
		C = S
		D = T
		E = 0
		goto a
	}
	d = bM
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	bP = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aB = bP + 68
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = aC + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD
	ba = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = ba
	*(*int64)(unsafe.Add(a, uint32(d+16))) = ba
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aC
	ah = d + 32
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bR = bQ & 192
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bR)
	V = base.B2i32(uint32(h) < 2)
	ai = ah
	aj = aD
	goto k
l:
	if V != 0 {
		aZ = V
		a0 = ai
		a1 = P
		a2 = G
		a3 = Q
		a4 = R
		a5 = aj
		a6 = S
		a7 = T
		goto H
	}
	bT = base.B2i32(G&65535 == 4)
	if G&65535 == 4 {
		goto Q
	}
	aE = 21
R:
	aF = bT
	f = F + 12
	aG = J
	n = aE
	j = d + 28
	aH = 1
	goto m
Q:
	aE = 15
	goto R
o:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	W = bV
	goto p
q:
	m.StepsLeft = b - 1
	Fn6858(m, i, W, F, 0, O)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bX = m.G1
	if bX == aJ {
		t = h
		u = W
		v = f
		w = ak
		x = d
		y = k
		z = K
		A = al
		B = n
		C = j
		D = q
		E = aJ
		goto a
	}
	goto r
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	aK = 4
	b0 = *(*int32)(unsafe.Add(a, uint32(k+aK)))
	aL = b0 + aK
	b1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	X = aL
	o = b1
	l = bZ
	goto t
u:
	aM = b2
	goto v
w:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(p == 2) != 0 {
		goto S
	}
	H = K
T:
	b6 = m.G1
	if b6 == 0 {
		goto U
	}
	Y = X
V:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(p == 3) != 0 {
		goto W
	}
	s = H
X:
	ca = m.G1
	if ca == 0 {
		goto Y
	}
	Z = Y
Z:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(p == 4) != 0 {
		goto aa
	}
	I = o
ab:
	cf = m.G1
	if cf == 0 {
		goto ac
	}
	ao = Z
	aa = I
	ap = s
	goto x
S:
	aN = 0
	m.StepsLeft = b - 1
	b4 = Fn6810(m, i, l, o, 18, aN, aN)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		t = h
		u = X
		v = f
		w = o
		x = d
		y = k
		z = K
		A = l
		B = n
		C = j
		D = q
		E = 2
		goto a
	}
	H = b4
	goto T
U:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = aO
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = H
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = d
	Y = r + 16
	goto V
W:
	aP = 1
	m.StepsLeft = b - 1
	b8 = Fn6813(m, i, l, o, n, aP, Y)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == aP {
		t = h
		u = Y
		v = f
		w = o
		x = d
		y = k
		z = H
		A = l
		B = n
		C = j
		D = q
		E = 3
		goto a
	}
	s = b8
	goto X
Y:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(s+8))) = am
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(am+4))) = s
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cb + 1
	Z = am
	goto Z
aa:
	aQ = 0
	m.StepsLeft = b - 1
	cd = Fn6810(m, i, l, o, 9, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		t = h
		u = Z
		v = f
		w = o
		x = d
		y = k
		z = s
		A = l
		B = n
		C = j
		D = q
		E = 4
		goto a
	}
	I = cd
	goto ab
ac:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = an
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	*(*int32)(unsafe.Add(a, uint32(an+4))) = I
	aT = Z
	ar = I
	as = s
	at = an
	goto E
y:
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	goto z
A:
	aR = 1
	m.StepsLeft = b - 1
	ci = Fn6813(m, i, l, aa, n, aR, r)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == aR {
		t = h
		u = ao
		v = f
		w = aa
		x = d
		y = k
		z = ap
		A = l
		B = n
		C = j
		D = q
		E = 5
		goto a
	}
	L = ci
	goto B
C:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = aq
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = L
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cl + 1
	aS = aq
	goto D
F:
	aU = k + 8
	ab = q + 2
	aV = base.B2i32(uint32(ab) < uint32(h))
	if uint32(ab) < uint32(h) {
		aI = aV
		ak = ar
		k = aU
		K = as
		al = at
		q = ab
		goto n
	}
	aW = aV
	aX = aU
	aY = ab
	goto G
I:
	co = *(*int32)(unsafe.Add(a, uint32(J+h<<2-4)))
	au = co
	goto J
K:
	m.StepsLeft = b - 1
	Fn6858(m, i, au, F, N, O)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		t = au
		u = aZ
		v = a0
		w = a1
		x = d
		y = a2
		z = a3
		A = a4
		B = a5
		C = a6
		D = a7
		E = 6
		goto a
	}
	goto L
M:
	a8 = F + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = a9
	*(*int32)(unsafe.Add(a, uint32(a8))) = d
	*(*int32)(unsafe.Add(a, uint32(a9+4))) = d
	m.G0 = r + 32
	goto N
}
func Fn7104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cK, cL, cM, cN, cO, e, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, ae, c, g, h, q, bC, bD, af, aq, bE, bF, bG, c1 int32
	var c2, c3, c4, c5, c6, c7, r, c8, c9, bH, bI, bJ, da, bK, db, a1 int32
	var a2, d, v, s, dc, bL, dd, de, j, df, dg, ar, dh, di, as, bM int32
	var bN, bO, N, bP, bQ, w, dj, dk, a3, dl, at, dm, dn, bR, do, au int32
	var dp, dq, dr, bS, ds, dt, av, bT, bU, bV, bW, O, P, aw, du, ax int32
	var dv, dw, ag, bX, dx, bY, bZ, b0, a4, a5, a6, b1, Q, R, dy, dz int32
	var b2, b3, dA, a7, ay, dB, dC, dD, dE, dF, dG, b4, dH, dI, ah, ai int32
	var dJ, dK, dL, dM, dN, dO, dP, a8, dQ, b5, dR, b6, b7, dS, dT, a9 int32
	var dU, az, dV, dW, ba, dX, dY, b8, dZ, b9, d0, ca, cb, cc, d1, d2 int32
	var d3, d4, d5, d6, cd, d7, d8, d9, bb, ea, ce, aA, aj, eb, cf, ec int32
	var ed, ee, i, ef, eg, l, cg, k, t, S, u, eh, ak, aB, ei, T int32
	var aC, aD, al, am, an, ch, ci, cj, ck, bc, aE, aF, aG, aH, ej, ao int32
	var U, ap, bd, aI, aJ, ek, be, aK, aL, aM, cl, bf, bg, cm, cn, n int32
	var aN, x, aO, aP, aQ, aR, aS, V, el, co, aT, em, cp, aU, bh, aV int32
	var aW, en, aX, bi, cq, eo, cr, cs, ct, cu, W, X, y, Y, Z, aa int32
	var ab, z, ac, ad, ep, bj, eq, er, es, et, eu, bk, ev, ew, ex, o int32
	var cv, bl, ey, ez, eA, eB, eC, eD, eE, bm, eF, eG, cw, cx, eH, bn int32
	var bo, eI, cy, bp, eJ, eK, A, eL, bq, eM, eN, eO, eP, cz, eQ, cA int32
	var cB, eR, cC, cD, cE, eS, eT, eU, eV, eW, eX, br, eY, eZ, e0, bs int32
	var e1, bt, e2, e3, e4, e5, e6, e7, e8, aY, e9, fa, fb, fc, bu, bv int32
	var bw, bx, fd, fe, ff, fg, fh, fi, fj, by, fk, fl, bz, fm, fn, aZ int32
	var bA, fo, cF, cG, fp, fq, bB, fr, cH, fs, ft, cI, cJ, fu, fv, fw int32
	var fx, fy, fz, a0, fA, fB, fC, fD, fE, B, C, D, E, F, G, H int32
	var I, J, K, L, fF, fG, fH, fI, fJ, fK, f, fL, fM, fN int32
	_ = en
	p = 0
	cK = m.G1
	if cK == 2 {
		goto n
	}
	ae = l0
	c = l1
	g = l2
	h = l3
	q = l4
	bC = p
	bD = p
	af = p
	aq = p
	bE = p
	bF = p
	bG = p
o:
	c1 = m.G1
	if c1 == 2 {
		goto p
	}
	r = p
q:
	c8 = m.G1
	if c8 == 0 {
		goto r
	}
	a1 = bC
	a2 = bD
	d = bE
	v = bF
	s = bG
s:
	dc = m.G1
	bL = 0
	if base.B2i32(dc == bL)|base.B2i32(r == bL) != 0 {
		goto t
	}
	j = a2
u:
	df = m.G1
	if df == 0 {
		goto v
	}
	ar = a1
w:
	dh = m.G1
	if dh == 0 {
		goto x
	}
	bO = ar
	N = af
	bP = aq
y:
	bQ = bO
	w = bP
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = m.G1
	if dj == 0 {
		goto A
	}
	at = bQ
B:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(r == 1) != 0 {
		goto C
	}
	au = at
D:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(r == 2) != 0 {
		goto E
	}
	bS = au
F:
	ds = m.G1
	if ds == 0 {
		goto G
	}
	bV = bS
	bW = w
H:
	O = bV
	P = N
	aw = bW
c:
	du = m.G1
	if du != 0 {
		goto I
	}
	ax = 0
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	b1 = g
	Q = h
	R = ax
L:
	dy = m.G1
	if dy|q == 0 {
		goto M
	}
	a7 = b1
	ay = q
N:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(r == 3) != 0 {
		goto O
	}
	ce = a7
P:
	aA = ce
	aj = ay
Q:
	eb = m.G1
	if R != 0 {
		goto R
	}
	cf = 1
S:
	if cf == 0 {
		aE = aA
		aF = Q
		aG = aj
		aH = R
		goto d
	}
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(r == 4) != 0 {
		goto T
	}
	i = R
U:
	ef = m.G1
	if ef == 0 {
		goto V
	}
	aE = aA
	aF = Q
	aG = aj
	aH = i
d:
	ej = m.G1
	if ej == 0 {
		goto W
	}
	ao = aE
	U = aF
	ap = aG
	bd = O
	aI = aH
	aJ = s
X:
	ek = m.G1
	if ek == 0 {
		goto Y
	}
	n = ao
	aN = U
	x = ap
	aO = bd
	aP = j
	aQ = P
	aR = aI
	aS = d
	V = aJ
e:
	el = m.G1
	if el == 0 {
		goto Z
	}
	ct = c
	cu = aN
aa:
	W = ct
	X = n
	y = cu
	Y = x
	Z = aO
	aa = aP
	ab = aQ
	z = aR
	ac = aS
	ad = V
b:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(r == 5) != 0 {
		goto ab
	}
	bt = W
ac:
	e2 = m.G1
	if e2 == 0 {
		goto ad
	}
ae:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(r == 6) != 0 {
		goto af
	}
ag:
	fE = m.G1
	if fE == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 48
	cO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = cP
	c = c0
	g = cQ
	h = cR
	q = cS
	bC = cT
	bD = cU
	af = cV
	aq = cW
	bE = cX
	bF = cY
	bG = cZ
	goto o
a:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = L
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = K
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 48
	m.StepsLeft = b
	return 0
p:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	r = c7
	goto q
r:
	c9 = m.G0
	bH = c9 - 16
	m.G0 = bH
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = bI << 2
	da = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bK = bJ + da
	db = *(*int32)(unsafe.Add(a, uint32(bK)))
	a1 = bJ
	a2 = bK
	d = db
	v = bH
	s = bI
	goto s
t:
	m.StepsLeft = b - 1
	dd = Fn7109(m, ae, d, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		B = c
		C = g
		D = h
		E = q
		F = a1
		G = a2
		H = af
		I = aq
		J = d
		K = s
		L = 0
		goto a
	}
	j = dd
	goto u
v:
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	ar = base.B2i32(dg != 142)
	goto w
x:
	if ar != 0 {
		O = ar
		P = af
		aw = aq
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(h)))
	as = di + 1
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	bN = base.B2i32(uint32(bM) <= uint32(as))
	if uint32(bM) <= uint32(as) {
		O = bN
		P = af
		aw = as
		goto c
	}
	bO = bN
	N = g + 4
	bP = as
	goto y
A:
	dk = *(*int32)(unsafe.Add(a, uint32(N)))
	a3 = *(*int32)(unsafe.Add(a, uint32(dk+w<<2)))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if dl != 142 {
		O = a3
		P = N
		aw = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	at = a3
	goto B
C:
	m.StepsLeft = b - 1
	dn = Fn7109(m, ae, at, c)
	a = m.M
	b = m.StepsLeft
	bR = 1
	do = m.G1
	if do == bR {
		B = c
		C = g
		D = h
		E = q
		F = at
		G = j
		H = N
		I = w
		J = d
		K = s
		L = bR
		goto a
	}
	au = dn
	goto D
E:
	m.StepsLeft = b - 1
	dq = Fn9693(m, j, au)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		B = c
		C = g
		D = h
		E = q
		F = au
		G = j
		H = N
		I = w
		J = d
		K = s
		L = 2
		goto a
	}
	bS = dq
	goto F
G:
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	av = dt + 1
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	bU = base.B2i32(uint32(av) < uint32(bT))
	if uint32(av) < uint32(bT) {
		bQ = bU
		w = av
		goto z
	}
	bV = bU
	bW = av
	goto H
I:
	ax = aw
	goto J
K:
	if s != 0 {
		a4 = g
		a5 = h
		a6 = ax
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = dw + 1
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	dx = base.B2i32(ag != bX)
	if ag != bX {
		a4 = dx
		a5 = ag
		a6 = ax
		goto i
	}
	bY = 1
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	b0 = base.B2i32(bZ == 48)
	if bZ == 48 {
		aE = b0
		aF = ag
		aG = q
		aH = bY
		goto d
	}
	a4 = b0
	a5 = ag
	a6 = bY
i:
	b1 = a4
	Q = a5
	R = a6
	goto L
M:
	dz = *(*int32)(unsafe.Add(a, uint32(c+40)))
	b2 = *(*int32)(unsafe.Add(a, uint32(dz+336)))
	b3 = base.B2i32(base.B2i32(b2 == 27891596) == 0)
	if base.B2i32(b2 == 27891596) == 0 {
		aA = b3
		aj = q
		goto Q
	}
	dA = *(*int32)(unsafe.Add(a, _consts[52]))
	a7 = b3
	ay = dA
	goto N
O:
	dC = m.G1
	if dC == 2 {
		goto ai
	}
	ah = j
	ai = ay
aj:
	dJ = m.G1
	if dJ == 2 {
		goto ak
	}
	a8 = 0
al:
	dQ = m.G1
	if ai != 0 {
		goto am
	}
	b5 = 1
an:
	if b5 != 0 {
		goto ao
	}
	az = ah
ap:
	dV = m.G1
	if dV == 0 {
		goto aq
	}
	ba = ai
ar:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(a8 == 1) != 0 {
		goto as
	}
	b9 = az
at:
	d0 = m.G1
	if d0 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ea = m.G1
	if ea == 1 {
		B = c
		C = a7
		D = Q
		E = ay
		F = O
		G = j
		H = P
		I = R
		J = d
		K = s
		L = 3
		goto a
	}
	ce = bb
	goto P
ai:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 8
	dG = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(b4)))
	dI = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	ah = dH
	ai = dI
	goto aj
j:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = cc
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ca
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = cb
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	bb = 0
	goto f
ak:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	a8 = dP
	goto al
am:
	b5 = dQ
	goto an
ao:
	dR = m.G1
	b6 = 0
	if base.B2i32(dR == b6)|base.B2i32(a8 == b6) != 0 {
		goto av
	}
	a9 = ah
aw:
	dU = m.G1
	if dU == 0 {
		goto ax
	}
	az = a9
	goto ap
av:
	b7 = 0
	m.StepsLeft = b - 1
	dS = Fn4656(m, ah, b7)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		ca = ah
		cb = ai
		cc = b7
		goto j
	}
	a9 = dS
	goto aw
ax:
	bb = a9
	goto f
aq:
	dW = *(*int32)(unsafe.Add(a, uint32(ai+68)))
	ba = dW & 16777215
	goto ar
as:
	m.StepsLeft = b - 1
	dY = Fn4656(m, az, ba)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	dZ = m.G1
	if dZ == b8 {
		ca = az
		cb = ba
		cc = b8
		goto j
	}
	b9 = dY
	goto at
au:
	bb = b9
	goto f
R:
	cf = eb
	goto S
T:
	m.StepsLeft = b - 1
	ed = Fn8834(m, j)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		B = c
		C = aA
		D = Q
		E = aj
		F = O
		G = j
		H = P
		I = R
		J = d
		K = s
		L = 4
		goto a
	}
	i = ed
	goto U
V:
	eg = base.B2i32(i == 2)
	if i == 2 {
		aE = eg
		aF = Q
		aG = aj
		aH = i
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	cg = 8
	k = *(*int32)(unsafe.Add(a, uint32(d+cg)))
	t = *(*int32)(unsafe.Add(a, uint32(c+60)))
	S = *(*int32)(unsafe.Add(a, uint32(t+cg)))
	u = *(*int32)(unsafe.Add(a, uint32(c+112)))
	eh = *(*int32)(unsafe.Add(a, uint32(S+u<<2)))
	if uint32(k) < uint32(eh) {
		ao = k
		U = u
		ap = l
		bd = S
		aI = i
		aJ = t
		goto X
	}
	ak = u + 1
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(ak) < uint32(aB) {
		goto ay
	}
az:
	W = c
	X = k
	y = u + l
	Y = l
	Z = S
	aa = ak
	ab = aB
	z = i
	ac = d
	ad = t
	goto b
aA:
	T = u + 9
	if uint32(T) < uint32(aB) {
		goto aB
	}
	aC = aB
aC:
	if uint32(aC) <= uint32(ak) {
		n = k
		aN = u
		x = l
		aO = S
		aP = ak
		aQ = aC
		aR = i
		aS = T
		V = t
		goto e
	}
	aD = aC - 1
	al = u
	am = S + u<<2 + 4
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(k) < uint32(an) {
		goto aE
	}
	if k == an {
		goto aF
	}
	ck = am + 4
	bc = al + 1
	if aD != bc {
		al = bc
		am = ck
		goto aD
	}
	n = k
	aN = bc
	x = l
	aO = ck
	aP = an
	aQ = aD
	aR = i
	aS = T
	V = t
	goto e
ay:
	ei = *(*int32)(unsafe.Add(a, uint32(ak<<2+S)))
	if uint32(ei) <= uint32(k) {
		goto aA
	}
	goto az
aB:
	aC = T
	goto aC
aE:
	ch = c + 112
	*(*int32)(unsafe.Add(a, uint32(ch))) = al
	W = ch
	X = k
	y = al + l
	Y = l
	Z = am
	aa = an
	ab = aD
	z = i
	ac = T
	ad = t
	goto b
aF:
	ci = c + 112
	cj = al + 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	W = ci
	X = k
	y = cj + l
	Y = l
	Z = am
	aa = an
	ab = aD
	z = i
	ac = T
	ad = t
	goto b
W:
	m.G0 = v + 16
	m.StepsLeft = b
	return j
Y:
	be = U - 8
	if uint32(U) < uint32(be) {
		goto aG
	}
	aK = be
aH:
	aL = U
	aM = bd + U<<2 - 4
	cl = be
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aL) <= uint32(aK) {
		n = ao
		aN = aL
		x = ap
		aO = aM
		aP = cl
		aQ = aK
		aR = aI
		aS = d
		V = aJ
		goto e
	}
	bf = aL - 1
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	cm = aM - 4
	if uint32(ao) < uint32(bg) {
		aL = bf
		aM = cm
		cl = bg
		goto aI
	}
	cn = c + 112
	*(*int32)(unsafe.Add(a, uint32(cn))) = bf
	W = cn
	X = ao
	y = bf + ap
	Y = ap
	Z = cm
	aa = bg
	ab = aK
	z = aI
	ac = d
	ad = aJ
	goto b
aG:
	aK = 0
	goto aH
Z:
	co = 8
	aT = v + co
	em = *(*int32)(unsafe.Add(a, uint32(V)))
	cp = *(*int32)(unsafe.Add(a, uint32(V+co)))
	aU = 0
	bh = em - 1
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(uint32(bh-aU)>>1) + aU
	aW = *(*int32)(unsafe.Add(a, uint32(cp+aV<<2)))
	if n == aW {
		goto aK
	}
	en = base.B2i32(uint32(aW) < uint32(n))
	if uint32(aW) < uint32(n) {
		goto aL
	}
	aX = aU
aM:
	if uint32(aW) < uint32(n) {
		goto aN
	}
	bi = aV - 1
aO:
	if uint32(aX) <= uint32(bi) {
		aU = aX
		bh = bi
		goto aJ
	}
	cq = aX - 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cq + x
	eo = *(*int32)(unsafe.Add(a, uint32(cp+cq<<2)))
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = n - eo
aP:
	cr = c + 112
	cs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs - x
	ct = cr
	cu = cs
	goto aa
aK:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aT))) = x + aV
	goto aP
aL:
	aX = aV + 1
	goto aM
aN:
	bi = bh
	goto aO
ab:
	bj = 0
	eq = m.G1
	if eq == 2 {
		goto aQ
	}
	o = z
	cv = bj
	bl = bj
aR:
	ey = m.G1
	if ey == 2 {
		goto aS
	}
	bm = bj
aT:
	eF = m.G1
	if eF == 0 {
		goto aU
	}
	bo = cv
aV:
	eI = m.G1
	cy = 0
	if base.B2i32(eI == cy)|base.B2i32(bm == cy) != 0 {
		goto aW
	}
	A = bo
aX:
	eL = m.G1
	if eL != 0 {
		goto aY
	}
	bq = base.B2i32(A == 0)
aZ:
	eM = m.G1
	if eM == 0 {
		goto a0
	}
a1:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(bm == 1) != 0 {
		goto a2
	}
	cA = A
a3:
	cB = cA
a4:
	eR = m.G1
	if eR == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e1 = m.G1
	if e1 == 1 {
		B = W
		C = X
		D = y
		E = Y
		F = Z
		G = aa
		H = ab
		I = z
		J = ac
		K = ad
		L = 5
		goto a
	}
	bt = bs
	goto ac
aQ:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 12
	eu = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(bk)))
	ew = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	o = ev
	cv = ex
	bl = ew
	goto aR
k:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = cE
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(br))) = o
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = cD
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	bs = 0
	goto g
aS:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bm = eE
	goto aT
aU:
	eG = base.B2i32(o == 0)
	if o == 0 {
		bn = eG
		goto h
	}
	cw = o & 3
	if cw != 0 {
		bn = cw
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	eH = base.B2i32(cx&31 != 5)
	if cx&31 != 5 {
		bn = eH
		goto h
	}
	bs = o
	goto g
h:
	bo = bn
	goto aV
aW:
	bp = 0
	m.StepsLeft = b - 1
	eJ = Fn10915(m, o, 3473, bp, bp)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		cC = bo
		cD = bl
		cE = bp
		goto k
	}
	A = eJ
	goto aX
aY:
	bq = bl
	goto aZ
a0:
	if bq != 0 {
		goto l
	}
	if A&3 != 0 {
		goto l
	}
	eN = *(*int32)(unsafe.Add(a, uint32(A)))
	if eN&31 == 5 {
		cB = A
		goto a4
	}
l:
	goto a1
a2:
	m.StepsLeft = b - 1
	eP = Fn7672(m, o)
	a = m.M
	b = m.StepsLeft
	cz = 1
	eQ = m.G1
	if eQ == cz {
		cC = A
		cD = bq
		cE = cz
		goto k
	}
	cA = eP
	goto a3
a5:
	bs = cB
	goto g
ad:
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	goto ae
af:
	e4 = m.G1
	if e4 == 2 {
		goto a6
	}
	bu = ae
	bv = y
	bw = 25388721
	bx = v
a7:
	fd = m.G1
	if fd == 2 {
		goto a8
	}
	by = 0
a9:
	fk = m.G1
	if fk == 0 {
		goto ba
	}
	aZ = bu
	bA = bx
bb:
	fo = m.G1
	cF = 0
	if base.B2i32(fo == cF)|base.B2i32(by == cF) != 0 {
		goto bc
	}
	bB = aZ
bd:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(by == 1) != 0 {
		goto be
	}
bf:
	ft = m.G1
	if ft == 0 {
		goto bg
	}
bh:
	fD = m.G1
	if fD == 1 {
		B = bt
		C = X
		D = y
		E = Y
		F = Z
		G = aa
		H = ab
		I = z
		J = ac
		K = ad
		L = 6
		goto a
	}
	goto ag
a6:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 16
	e8 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	fa = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	bu = e9
	bv = fa
	bw = fb
	bx = fc
	goto a7
m:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = cJ
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = cI
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = bA
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 16
	goto bh
a8:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	by = fj
	goto a9
ba:
	fl = m.G0
	bz = fl - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = bx
	m.StepsLeft = b - 1
	fm = Fn7186(m, bu)
	a = m.M
	b = m.StepsLeft
	fn = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aZ = fm
	bA = fn
	goto bb
bc:
	cG = 0
	m.StepsLeft = b - 1
	fp = Fn5098(m, 2, aZ, bv, -1, cG, bw, bA)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		cI = aZ
		cJ = cG
		goto m
	}
	bB = fp
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5273(m, bB)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fs = m.G1
	if fs == cH {
		cI = bB
		cJ = cH
		goto m
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, bW, bX, bY, bZ, b0, s, b1, b2, b3, b4, b5, b6, d, c, e int32
	var E, aU, aV, b7, b8, b9, ca, cb, cc, cd, g, ce, cf, aW, aj, cg int32
	var aX, F, G, ch, ci, aY, aZ, cj, ck, ak, cl, H, cm, al, cn, a0 int32
	var I, co, cp, am, cq, cr, an, cs, J, ct, ao, cu, a1, K, cv, cw int32
	var a2, cx, cy, ap, cz, L, cA, aq, cB, a3, N, cC, a4, cD, cE, cF int32
	var ar, cG, U, cH, as, cI, a5, O, cJ, a6, a7, at, a8, V, au, cK int32
	var W, cL, cM, cN, cO, cP, X, cQ, cR, cS, a9, ba, bb, cT, cU, cV int32
	var cW, cX, cY, cZ, av, c0, c1, aw, bc, c2, Y, Z, ax, c3, bd, c4 int32
	var c5, h, c6, ay, c7, c8, c9, be, da, db, bf, bg, bh, dc, dd, de int32
	var df, dg, dh, aa, di, dj, dk, bi, dl, az, dm, i, P, dn, aA, do int32
	var bj, t, dp, dq, dr, ds, dt, du, dv, bk, dw, ab, dx, dy, dz, dA int32
	var dB, dC, dD, bl, dE, bm, aB, dF, bn, dG, dH, bo, dI, dJ, dK, dL int32
	var dM, dN, dO, bp, dP, dQ, dR, bq, dS, aC, dT, A, dU, Q, dV, br int32
	var bs, bt, aD, aE, dW, ac, dX, dY, dZ, d0, d1, ad, d2, d3, d4, bu int32
	var bv, bw, d5, d6, d7, d8, d9, ea, eb, aF, ec, ed, aG, bx, ee, ae int32
	var af, aH, ef, by, eg, eh, j, ei, aI, ej, ek, el, bz, em, en, bA int32
	var bB, bC, eo, ep, eq, er, es, et, ag, eu, ev, ew, bD, ex, bE, u int32
	var v, k, w, ey, bF, bG, aJ, bH, ez, eA, aK, eB, eC, eD, l, n int32
	var o, p, q, eE, eF, eG, eH, eI, eJ, x, eK, eL, eM int32
	var eN, f, bI, aL, R, eO, aM, S, eP, bJ, aN, ah, eQ, aO, y, bK float64
	var r float64
	var B, bL, bM, bN, bO, bP, aP, z, aQ, bQ, eR, eS, bR, eT, aR, eU int64
	var C, T, bS, bT, bU, aS, D, aT, bV, eV, eW, eX, eY, eZ, e0, e1 int64
	var e2 int64
	ai = 0
	bW = m.G1
	if bW == 2 {
		goto l
	}
	d = l0
	c = l1
	e = l2
	E = l3
	aU = ai
	f = float64(0)
	aV = ai
m:
	b7 = m.G1
	if b7 == 2 {
		goto n
	}
	g = ai
o:
	ce = m.G1
	if ce == 0 {
		goto p
	}
	F = aU
	G = aV
q:
	ch = m.G1
	if ch == 0 {
		goto r
	}
s:
	ci = m.G1
	aY = 0
	if base.B2i32(ci == aY)|base.B2i32(g == aY) != 0 {
		goto t
	}
	ak = E
u:
	cl = m.G1
	if cl == 0 {
		u = d
		v = c
		k = ak
		w = F
		y = f
		goto b
	}
	H = ak
v:
	cm = m.G1
	if cm == 0 {
		goto w
	}
	I = F
x:
	co = m.G1
	if co == 0 {
		goto y
	}
z:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	an = H
B:
	cs = m.G1
	if cs == 0 {
		u = d
		v = c
		k = an
		w = I
		y = f
		goto b
	}
	J = an
C:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	K = I
E:
	cv = m.G1
	if cv == 0 {
		goto F
	}
G:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
	ap = J
I:
	cz = m.G1
	if cz == 0 {
		u = d
		v = c
		k = ap
		w = K
		y = f
		goto b
	}
	L = ap
J:
	cA = m.G1
	if cA == 0 {
		goto K
	}
	N = K
L:
	cC = m.G1
	if N != 0 {
		goto M
	}
	a4 = 1
N:
	if a4 != 0 {
		goto O
	}
	U = L
P:
	cH = m.G1
	if cH == 0 {
		goto Q
	}
	O = N
R:
	cJ = m.G1
	if cJ == 0 {
		goto S
	}
	V = d
	au = U
	R = f
T:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
	az = au
V:
	dm = m.G1
	if dm == 0 {
		u = V
		v = c
		k = az
		w = O
		y = R
		goto b
	}
	i = V
	P = az
	S = R
W:
	dn = m.G1
	if dn == 0 {
		goto X
	}
	t = O
Y:
	dp = m.G1
	if dp == 0 {
		goto Z
	}
aa:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 5) != 0 {
		goto ab
	}
	aC = P
ac:
	dT = m.G1
	if dT == 0 {
		u = i
		v = c
		k = aC
		w = t
		y = S
		goto b
	}
	A = aC
ad:
	dU = m.G1
	if dU == 0 {
		goto ae
	}
	aD = i
	aE = c
	ah = S
af:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	bE = A
ah:
	u = aD
	v = aE
	k = bE
	w = t
	y = ah
b:
	ey = m.G1
	if ey == 0 {
		goto ai
	}
	bF = u
	bG = v
	aJ = k
	bH = w
	bK = y
aj:
	ez = m.G1
	if ez == 0 {
		goto ak
	}
	aK = bF
al:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
an:
	eD = m.G1
	if eD == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 32
	b0 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	eN = *(*float64)(unsafe.Add(a, uint32(s)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = b1
	c = b6
	e = b2
	E = b3
	aU = b4
	f = eN
	aV = b5
	goto m
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = q
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = p
	*(*float64)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = G
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 32
	m.StepsLeft = b
	return 0
n:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	g = cd
	goto o
p:
	cf = m.G0
	aW = cf - 16
	m.G0 = aW
	aj = *(*int32)(unsafe.Add(a, _consts[53]))
	if aj&1 != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	cg = Fn10035(m, aj)
	a = m.M
	b = m.StepsLeft
	aX = cg
aq:
	F = base.B2i32(aX != E)
	G = aW
	goto q
ap:
	aX = aj<<8 | 14
	goto aq
r:
	if F != 0 {
		H = E
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000000000
	goto s
t:
	aZ = 1
	m.StepsLeft = b - 1
	cj = Fn8377(m, d, c, aZ, e)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == aZ {
		l = d
		n = c
		o = E
		p = F
		r = f
		q = 0
		goto a
	}
	ak = cj
	goto u
w:
	al = *(*int32)(unsafe.Add(a, _consts[54]))
	if al&1 != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	cn = Fn10035(m, al)
	a = m.M
	b = m.StepsLeft
	a0 = cn
as:
	I = base.B2i32(a0 != H)
	goto x
ar:
	a0 = al<<8 | 14
	goto as
y:
	if I != 0 {
		J = H
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000000
	goto z
A:
	am = 1
	m.StepsLeft = b - 1
	cq = Fn8377(m, d, c, am, e)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == am {
		l = d
		n = c
		o = H
		p = I
		r = f
		q = am
		goto a
	}
	an = cq
	goto B
D:
	ao = *(*int32)(unsafe.Add(a, _consts[55]))
	if ao&1 != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	cu = Fn10035(m, ao)
	a = m.M
	b = m.StepsLeft
	a1 = cu
au:
	K = base.B2i32(a1 != J)
	goto E
at:
	a1 = ao<<8 | 14
	goto au
F:
	if K != 0 {
		L = J
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000
	goto G
H:
	a2 = 1
	m.StepsLeft = b - 1
	cx = Fn8377(m, d, c, a2, e)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == a2 {
		l = d
		n = c
		o = J
		p = K
		r = f
		q = 2
		goto a
	}
	ap = cx
	goto I
K:
	aq = *(*int32)(unsafe.Add(a, _consts[56]))
	if aq&1 != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	cB = Fn10035(m, aq)
	a = m.M
	b = m.StepsLeft
	a3 = cB
aw:
	N = base.B2i32(a3 != L)
	goto L
av:
	a3 = aq<<8 | 14
	goto aw
M:
	a4 = cC
	goto N
O:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(g == 3) != 0 {
		goto ax
	}
	ar = L
ay:
	cG = m.G1
	if cG == 0 {
		u = d
		v = c
		k = ar
		w = N
		y = f
		goto b
	}
	U = ar
	goto P
ax:
	m.StepsLeft = b - 1
	cE = Fn8377(m, d, c, 0, e)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		l = d
		n = c
		o = L
		p = N
		r = f
		q = 3
		goto a
	}
	ar = cE
	goto ay
Q:
	as = *(*int32)(unsafe.Add(a, _consts[57]))
	if as&1 != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	cI = Fn10035(m, as)
	a = m.M
	b = m.StepsLeft
	a5 = cI
aA:
	O = base.B2i32(a5 != U)
	goto R
az:
	a5 = as<<8 | 14
	goto aA
S:
	if O != 0 {
		i = d
		P = U
		S = f
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000000
	bI = float64(1e+06)
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	a6 = base.B2i32(B != 1)
	if a6 == 0 {
		goto aB
	}
	bL = 1000000
	if bL <= B {
		goto aC
	}
	bM = B
aD:
	bN = 1000000
	if B <= bN {
		goto aE
	}
	bO = B
aF:
	aP = bO
	aQ = bM
	bP = aP
	z = aQ
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = base.I64_rem_s(bP, z)
	if bQ != 0 {
		aP = z
		aQ = bQ
		bP = aP
		z = aQ
		goto aG
	}
	a7 = base.B2i32(z == 1)
	if z == 1 {
		at = a7
		aL = bI
		aR = B
		goto f
	}
	eR = base.I64_div_s(int64(1000000), z)
	*(*int64)(unsafe.Add(a, uint32(c))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(e)))
	bR = base.I64_div_s(eS, z)
	*(*int64)(unsafe.Add(a, uint32(e))) = bR
	eT = *(*int64)(unsafe.Add(a, uint32(c)))
	at = a7
	aL = base.F64_convert_i64_s(eT)
	aR = bR
f:
	eU = *(*int64)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	V = a8
	au = at
	R = base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i64_s(eU), float64(1e+09)), base.F64_convert_i32_s(a8)), aL), base.F64_convert_i64_s(aR))
	goto T
aB:
	at = a6
	aL = bI
	aR = 1
	goto f
aC:
	bM = bL
	goto aD
aE:
	bO = bN
	goto aF
U:
	W = 0
	cL = m.G1
	if cL == 2 {
		goto aH
	}
	aM = R
	a9 = W
	ba = W
	bb = W
aI:
	cT = m.G1
	if cT == 2 {
		goto aJ
	}
	av = W
aK:
	c0 = m.G1
	if c0 == 0 {
		goto aL
	}
	Y = a9
	Z = ba
	ax = bb
aM:
	c3 = m.G1
	bd = 0
	if base.B2i32(c3 == bd)|base.B2i32(av == bd) != 0 {
		goto aN
	}
	h = Y
aO:
	c6 = m.G1
	if c6 == 0 {
		goto aP
	}
	ay = Z
aQ:
	c7 = m.G1
	if c7 == 0 {
		goto aR
	}
aS:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(av == 1) != 0 {
		goto aT
	}
c:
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
		l = V
		n = c
		o = au
		p = O
		r = R
		q = 4
		goto a
	}
	az = bi
	goto V
aH:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 20
	cP = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cP)))
	eO = *(*float64)(unsafe.Add(a, uint32(X)))
	cQ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(X)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(X)+8))
	aM = eO
	a9 = cS
	ba = cQ
	bb = cR
	goto aI
h:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bh
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*float64)(unsafe.Add(a, uint32(aa))) = aM
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = ax
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	bi = 0
	goto g
aJ:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	av = cZ
	goto aK
aL:
	c1 = m.G0
	aw = c1 - 16
	m.G0 = aw
	m.StepsLeft = b - 1
	bc = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bc
	c2 = *(*int32)(unsafe.Add(a, _consts[58]))
	Y = bc
	Z = c2
	ax = aw
	goto aM
aN:
	m.StepsLeft = b - 1
	c4 = Fn5664(m, Y, Z, 4, 20)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bf = Y
		bg = Z
		bh = 0
		goto h
	}
	h = c4
	goto aO
aP:
	*(*float64)(unsafe.Add(a, uint32(h+12))) = aM
	ay = base.B2i32(h == 0)
	goto aQ
aR:
	if ay != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if c8&8 != 0 {
		goto c
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn10641(m, h)
	a = m.M
	b = m.StepsLeft
	be = 1
	da = m.G1
	if da == be {
		bf = h
		bg = ay
		bh = be
		goto h
	}
	goto c
aU:
	m.G0 = ax + 16
	bi = h
	goto g
X:
	aA = *(*int32)(unsafe.Add(a, _consts[59]))
	if aA&1 != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	do = Fn10035(m, aA)
	a = m.M
	b = m.StepsLeft
	bj = do
aW:
	t = base.B2i32(bj != P)
	goto Y
aV:
	bj = aA<<8 | 14
	goto aW
Z:
	if t != 0 {
		A = P
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000
	goto aa
ab:
	dr = m.G1
	if dr == 2 {
		goto aX
	}
	ab = i
	bJ = float64(0)
aY:
	dx = m.G1
	if dx == 2 {
		goto aZ
	}
	bl = 0
a0:
	dE = m.G1
	if dE == 0 {
		goto a1
	}
	aB = ab
	aN = bJ
a2:
	dF = m.G1
	bn = 0
	if base.B2i32(dF == bn)|base.B2i32(bl == bn) != 0 {
		goto a3
	}
	bo = aB
a4:
	dI = m.G1
	if dI == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dS = m.G1
	if dS == 1 {
		l = i
		n = c
		o = P
		p = t
		r = S
		q = 5
		goto a
	}
	aC = bq
	goto ac
aX:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 12
	dv = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(bk)))
	eP = *(*float64)(unsafe.Add(a, uint32(bk)+4))
	ab = dw
	bJ = eP
	goto aY
a6:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aB
	*(*float64)(unsafe.Add(a, uint32(bp)+4)) = aN
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 12
	bq = 0
	goto i
aZ:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bl = dD
	goto a0
a1:
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	if C == 1 {
		goto e
	}
	T = *(*int64)(unsafe.Add(a, uint32(e)))
	if T == 1 {
		goto e
	}
	if C < T {
		goto a7
	}
	bS = T
a8:
	if T < C {
		goto a9
	}
	bT = T
ba:
	aS = bT
	aT = bS
	bU = aS
	D = aT
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = base.I64_rem_s(bU, D)
	if bV != 0 {
		aS = D
		aT = bV
		bU = aS
		D = aT
		goto bb
	}
	if D == 1 {
		goto e
	}
	eV = base.I64_div_s(C, D)
	*(*int64)(unsafe.Add(a, uint32(c))) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(e)))
	eX = base.I64_div_s(eW, D)
	*(*int64)(unsafe.Add(a, uint32(e))) = eX
e:
	eY = *(*int64)(unsafe.Add(a, uint32(ab)))
	bm = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	eZ = *(*int64)(unsafe.Add(a, uint32(c)))
	e0 = *(*int64)(unsafe.Add(a, uint32(e)))
	aB = bm
	aN = base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i64_s(eY), float64(1e+09)), base.F64_convert_i32_s(bm)), base.F64_convert_i64_s(eZ)), base.F64_convert_i64_s(e0))
	goto a2
a7:
	bS = C
	goto a8
a9:
	bT = C
	goto ba
a3:
	m.StepsLeft = b - 1
	dG = Fn7468(m, aN)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto a6
	}
	bo = dG
	goto a4
a5:
	bq = bo
	goto i
ae:
	if A != 2 {
		goto bc
	}
	bs = c
bd:
	e1 = *(*int64)(unsafe.Add(a, uint32(i)))
	bt = *(*int32)(unsafe.Add(a, uint32(i+8)))
	e2 = *(*int64)(unsafe.Add(a, uint32(e)))
	aD = bt
	aE = bs
	ah = base.F64_div(base.F64_add(base.F64_mul(base.F64_convert_i64_s(e1), float64(1e+09)), base.F64_convert_i32_s(bt)), base.F64_convert_i64_s(e2))
	goto af
bc:
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
	if Q&1 != 0 {
		goto be
	}
	m.StepsLeft = b - 1
	dV = Fn10035(m, Q)
	a = m.M
	b = m.StepsLeft
	br = dV
bf:
	if br != A {
		bF = i
		bG = Q
		aJ = A
		bH = t
		bK = S
		goto aj
	}
	bs = Q
	goto bd
be:
	br = Q<<8 | 14
	goto bf
ag:
	ac = 0
	dX = m.G1
	if dX == 2 {
		goto bg
	}
	aO = ah
	bu = ac
	bv = ac
	bw = ac
bh:
	d5 = m.G1
	if d5 == 2 {
		goto bi
	}
	aF = ac
bj:
	ec = m.G1
	if ec == 0 {
		goto bk
	}
	ae = bu
	af = bv
	aH = bw
bl:
	ef = m.G1
	by = 0
	if base.B2i32(ef == by)|base.B2i32(aF == by) != 0 {
		goto bm
	}
	j = ae
bn:
	ei = m.G1
	if ei == 0 {
		goto bo
	}
	aI = af
bp:
	ej = m.G1
	if ej == 0 {
		goto bq
	}
br:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(aF == 1) != 0 {
		goto bs
	}
d:
	en = m.G1
	if en == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ex = m.G1
	if ex == 1 {
		l = aD
		n = aE
		o = A
		p = t
		r = ah
		q = 6
		goto a
	}
	bE = bD
	goto ah
bg:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 20
	d1 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(d1)))
	eQ = *(*float64)(unsafe.Add(a, uint32(ad)))
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aO = eQ
	bu = d4
	bv = d2
	bw = d3
	goto bh
k:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bC
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*float64)(unsafe.Add(a, uint32(ag))) = aO
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = aH
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 20
	bD = 0
	goto j
bi:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aF = eb
	goto bj
bk:
	ed = m.G0
	aG = ed - 16
	m.G0 = aG
	m.StepsLeft = b - 1
	bx = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bx
	ee = *(*int32)(unsafe.Add(a, _consts[58]))
	ae = bx
	af = ee
	aH = aG
	goto bl
bm:
	m.StepsLeft = b - 1
	eg = Fn5664(m, ae, af, 4, 20)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		bA = ae
		bB = af
		bC = 0
		goto k
	}
	j = eg
	goto bn
bo:
	*(*float64)(unsafe.Add(a, uint32(j+12))) = aO
	aI = base.B2i32(j == 0)
	goto bp
bq:
	if aI != 0 {
		goto d
	}
	if j&3 != 0 {
		goto d
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ek&8 != 0 {
		goto d
	}
	goto br
bs:
	m.StepsLeft = b - 1
	Fn10641(m, j)
	a = m.M
	b = m.StepsLeft
	bz = 1
	em = m.G1
	if em == bz {
		bA = j
		bB = aI
		bC = bz
		goto k
	}
	goto d
bt:
	m.G0 = aH + 16
	bD = j
	goto j
ai:
	m.G0 = G + 16
	m.StepsLeft = b
	return k
ak:
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ
	eA = *(*int32)(unsafe.Add(a, _consts[13]))
	aK = eA
	goto al
am:
	m.StepsLeft = b - 1
	Fn5099(m, aK, 25387473, G)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		l = aK
		n = bG
		o = aJ
		p = bH
		r = bK
		q = 7
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8553(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cL, cM, cN, cO, cP, t, cQ, cR, cS, cT, cU, cV, cW, c, ao int32
	var bc, ap, aq, v, h, cX, i, cY, cZ, c0, c1, c2, c3, c4, f, c5 int32
	var bd, ar, c6, c7, c8, c9, da, L, db, dc, dd, de, as, at, N, be int32
	var df, dg, dh, di, dj, dk, dl, bf, dm, dn, z, au, av, do, bg, aw int32
	var dp, dq, bh, dr, ds, dt, du, dv, dw, dx, O, dy, dz, dA, bi, dB int32
	var bj, dC, bk, bl, A, B, j, dD, bm, dE, ax, dF, dG, dH, dI, dJ int32
	var P, dK, dL, dM, dN, ay, az, Q, bn, dO, dP, dQ, dR, dS, dT, dU int32
	var bo, dV, dW, C, aA, aB, dX, bp, aC, dY, dZ, bq, d0, d1, d2, d3 int32
	var d4, d5, d6, R, d7, d8, d9, br, bs, ea, bt, eb, S, ec, aD, ed int32
	var bu, bv, bw, bx, ee, aE, by, bz, ef, T, aF, eg, bA, eh, ei, ej int32
	var ek, el, em, en, w, eo, ep, eq, er, es, et, eu, bB, ev, ew, bC int32
	var U, ex, bD, ey, ez, bE, bF, aG, eA, bG, eB, eC, eD, eE, eF, eG int32
	var bH, eH, eI, eJ, eK, eL, eM, eN, eO, aH, eP, bI, bJ, eQ, bK, bL int32
	var eR, aI, eS, eT, bM, V, D, E, eU, aJ, aK, eV, eW, eX, bN, bO int32
	var aL, eY, bP, W, d, eZ, bQ, aM, X, e0, bR, g, bS, bT, bU, bV int32
	var e1, aN, bW, aO, aP, e2, x, F, Y, aQ, aR, e3, aS, Z, bX, aT int32
	var aa, ab, e4, e5, e6, ac, ad, ae, e7, bY, bZ, b0, b1, b2, b3, b4 int32
	var e8, b5, b6, G, af, ag, e9, fa, b7, b8, H, I, b9, ca, fb, aU int32
	var fc, fd, fe, ff, fg, ah, fh, fi, fj, fk, aV, aW, ai, cb, fl, fm int32
	var fn, fo, fp, fq, fr, cc, fs, ft, J, aX, aY, fu, cd, aZ, fv, fw int32
	var ce, fx, fy, fz, fA, fB, fC, fD, aj, fE, fF, fG, cf, fH, cg, fI int32
	var ak, fJ, a0, fK, ch, ci, cj, fL, ck, fM, fN, cl, cm, fO, fP, a1 int32
	var al, fQ, fR, e, fS, a2, fT, fU, fV, fW, fX, fY, fZ, cn, f0, f1 int32
	var f2, f3, f4, f5, f6, a3, f7, co, am, cp, f8, a4, cq, a5, f9, cr int32
	var y, cs, ga, a6, ct, gb, gc, K, cu, cv, cw, gd, cx, a7, ge, cy int32
	var cz, gf, gg, a8, gh, cA, gi, gj, cB, cC, gk, gl, gm, gn, gp, cD int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, a9, gz, gA, gB, gC, ba, gD int32
	var bb, cE, an, cF, gE, cG, cH, gF, gG, gH, cI, gI, cJ, gJ, cK, gK int32
	var k, l, n, o, p, q, r, gL, gM, gN, gO, gP, gQ, u, gR, gS int32
	var gT int32
	s = 0
	cL = m.G1
	if cL == 2 {
		goto m
	}
	c = l0
	ao = s
	bc = s
	ap = s
	aq = s
	v = s
	h = s
n:
	cX = m.G1
	if cX != 0 {
		goto o
	}
	i = c + 36
p:
	cY = m.G1
	if cY == 2 {
		goto q
	}
	f = s
r:
	c5 = m.G1
	bd = 0
	if base.B2i32(c5 == bd)|base.B2i32(f == bd) != 0 {
		goto s
	}
	bj = ao
t:
	dC = m.G1
	if dC == 0 {
		goto u
	}
	A = bj
	B = ap
	j = aq
v:
	dD = m.G1
	if B != 0 {
		goto w
	}
	bm = 1
x:
	if bm != 0 {
		goto y
	}
	bw = A
	bx = B
z:
	ee = m.G1
	if ee == 0 {
		goto A
	}
	T = bw
	aF = bx
B:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	eN = m.G1
	if eN == 0 {
		goto E
	}
	V = T
	D = i
	E = aF
F:
	eU = m.G1
	if eU == 0 {
		goto G
	}
	aK = V
H:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
J:
	eX = m.G1
	if eX == 0 {
		goto K
	}
	bO = aK
L:
	aL = bO
b:
	eY = m.G1
	if eY == 0 {
		goto M
	}
	W = aL
	d = v
N:
	eZ = m.G1
	if eZ == 0 {
		goto O
	}
	aM = W
	X = D
P:
	e0 = m.G1
	if X != 0 {
		goto Q
	}
	bR = 1
R:
	if bR != 0 {
		goto S
	}
	b0 = aM
	b1 = X
	b2 = E
	b3 = j
	b4 = h
T:
	e8 = m.G1
	if e8 == 0 {
		goto U
	}
V:
	b5 = b0
	b6 = b1
	G = b2
	af = b3
	ag = b4
W:
	e9 = m.G1
	fa = m.G1
	if fa != 0 {
		goto X
	}
	b7 = c + 84
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	H = b8
	I = b7
	b9 = base.B2i32(b8 == 0)
Y:
	if b9 != 0 {
		goto Z
	}
	ca = 1
aa:
	if ca != 0 {
		goto ab
	}
	cj = H
ac:
	fL = m.G1
	if fL == 0 {
		goto ad
	}
	a1 = cj
	al = I
ae:
	fQ = m.G1
	if fQ == 0 {
		goto af
	}
	e = a1
ag:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
ai:
	gw = m.G1
	if gw == 0 {
		goto aj
	}
	a9 = e
ak:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
am:
	gB = m.G1
	if gB == 0 {
		goto c
	}
an:
	gC = m.G1
	if gC == 0 {
		goto ao
	}
c:
	gH = m.G1
	if gH == 0 {
		goto ap
	}
aq:
	m.StepsLeft = b
	return
a:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = r
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 28
	m.StepsLeft = b
	return
m:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 28
	cP = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(t)))
	cR = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = cQ
	ao = cV
	bc = cW
	ap = cR
	aq = cS
	v = cT
	h = cU
	goto n
o:
	i = bc
	goto p
q:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	f = c4
	goto r
s:
	ar = 0
	c6 = m.G1
	if c6 == 2 {
		goto ar
	}
	as = i
	at = 4074
	N = ar
	be = ar
as:
	df = m.G1
	if df == 2 {
		goto at
	}
	bf = ar
au:
	dm = m.G1
	if dm == 0 {
		goto av
	}
	au = at
	av = be
aw:
	do = m.G1
	bg = 0
	if base.B2i32(do == bg)|base.B2i32(bf == bg) != 0 {
		goto ax
	}
	bh = N
ay:
	dr = m.G1
	if dr == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dB = m.G1
	if dB == 1 {
		k = ao
		l = i
		n = ap
		o = aq
		p = v
		q = h
		r = 0
		goto a
	}
	bj = bi
	goto t
ar:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 16
	da = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(L)))
	dc = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(L)+8))
	de = *(*int32)(unsafe.Add(a, uint32(L)+12))
	as = db
	at = dc
	N = dd
	be = de
	goto as
aA:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = aw
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(O))) = as
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = av
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	bi = 0
	goto d
at:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bf = dl
	goto au
av:
	dn = m.G0
	z = dn - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = at
	au = z + 8
	av = z
	goto aw
ax:
	aw = 0
	m.StepsLeft = b - 1
	dp = Fn9484(m, as, 4482, aw, au, aw)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto aA
	}
	bh = dp
	goto ay
az:
	m.G0 = av + 16
	bi = bh
	goto d
u:
	bk = c + 288
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	A = bk
	B = base.B2i32(bl == 0)
	j = bl
	goto v
w:
	bm = dD
	goto x
y:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(f == 1) != 0 {
		goto aB
	}
	bt = B
aC:
	eb = m.G1
	if eb == 0 {
		goto aD
	}
	bv = A
aE:
	bw = bv
	bx = bt
	goto z
aB:
	ax = 0
	dF = m.G1
	if dF == 2 {
		goto aF
	}
	ay = j
	az = 4073
	Q = ax
	bn = ax
aG:
	dO = m.G1
	if dO == 2 {
		goto aH
	}
	bo = ax
aI:
	dV = m.G1
	if dV == 0 {
		goto aJ
	}
	aA = az
	aB = bn
aK:
	dX = m.G1
	bp = 0
	if base.B2i32(dX == bp)|base.B2i32(bo == bp) != 0 {
		goto aL
	}
	bq = Q
aM:
	d0 = m.G1
	if d0 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = 1
	ea = m.G1
	if ea == bs {
		k = A
		l = i
		n = B
		o = j
		p = v
		q = h
		r = bs
		goto a
	}
	bt = br
	goto aC
aF:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 16
	dJ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(P)))
	dL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ay = dK
	az = dL
	Q = dM
	bn = dN
	goto aG
aO:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = aC
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ay
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aB
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	br = 0
	goto e
aH:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bo = dU
	goto aI
aJ:
	dW = m.G0
	C = dW - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = az
	aA = C + 8
	aB = C
	goto aK
aL:
	aC = 0
	m.StepsLeft = b - 1
	dY = Fn9484(m, ay, 4482, aC, aA, aC)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto aO
	}
	bq = dY
	goto aM
aN:
	m.G0 = aB + 16
	br = bq
	goto e
aD:
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	ec = *(*int32)(unsafe.Add(a, uint32(S+20)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 5 <= uint32(aD) {
		goto aP
	}
	bu = 0
aQ:
	m.StepsLeft = b - 1
	Fn5863(m, ec, int32(int64(bu)+int64(int32(12)<<(uint(aD)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, S, 24)
	a = m.M
	b = m.StepsLeft
	bv = S
	goto aE
aP:
	ed = *(*int32)(unsafe.Add(a, uint32(aD<<3)+uint32(_consts[61])))
	bu = ed << 2
	goto aQ
A:
	aE = *(*int32)(unsafe.Add(a, uint32(c+292)))
	by = 0
	bz = base.B2i32(aE == by)
	if bz == by {
		goto aR
	}
aS:
	T = c + 16
	aF = bz
	goto B
aR:
	ef = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	m.StepsLeft = b - 1
	Fn5766(m, ef)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5766(m, aE)
	a = m.M
	b = m.StepsLeft
	goto aS
C:
	bA = 0
	eh = m.G1
	if eh == 2 {
		goto aT
	}
	w = T
aU:
	eo = m.G1
	if eo == 2 {
		goto aV
	}
	bB = bA
aW:
	ev = m.G1
	ew = m.G1
	if ew != 0 {
		goto aX
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if bC != 0 {
		goto aY
	}
aZ:
	ey = 1
	*(*uint8)(unsafe.Add(a, uint32(w+16))) = uint8(ey)
	ez = *(*int32)(unsafe.Add(a, uint32(w+8)))
	bE = ez
a0:
	if bE != 0 {
		goto a1
	}
	bF = 1
a2:
	aG = 0
	eA = m.G1
	if base.B2i32(eA == aG)|base.B2i32(bB == aG) != 0 {
		goto a3
	}
	bG = aG
a4:
	if bG != 0 {
		goto a5
	}
f:
	eM = m.G1
	if eM == 1 {
		k = T
		l = i
		n = aF
		o = j
		p = v
		q = h
		r = 2
		goto a
	}
	goto D
aT:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	w = en
	goto aU
a6:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bH = 4
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + bH
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = w
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + bH
	goto f
aV:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bB = eu
	goto aW
aX:
	bE = bA
	goto a0
aY:
	U = bC
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ex | 2
	bD = *(*int32)(unsafe.Add(a, uint32(U+16)))
	if bD != 0 {
		U = bD
		goto a7
	}
	goto aZ
a1:
	bF = ev
	goto a2
a3:
	bG = bF
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn11529(m, w)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto a6
	}
	goto f
E:
	eO = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 5 <= uint32(aH) {
		goto a8
	}
	bI = 0
a9:
	m.StepsLeft = b - 1
	Fn5863(m, eO, int32(int64(bI)+int64(int32(12)<<(uint(aH)%32))))
	a = m.M
	b = m.StepsLeft
	bJ = c + 324
	eQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = 0
	bL = base.B2i32(eQ == bK)
	if bL == bK {
		goto ba
	}
bb:
	bM = *(*int32)(unsafe.Add(a, uint32(c+328)))
	V = base.B2i32(bM == 0)
	D = bM
	E = bL
	goto F
a8:
	eP = *(*int32)(unsafe.Add(a, uint32(aH<<3)+uint32(_consts[61])))
	bI = eP << 2
	goto a9
ba:
	eR = m.G0
	aI = eR - 16
	m.G0 = aI
	eS = *(*int32)(unsafe.Add(a, _consts[42]))
	if eS == 0 {
		goto bc
	}
bd:
	m.G0 = aI + 16
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	goto bb
bc:
	m.StepsLeft = b - 1
	eT = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = eT
	goto bd
G:
	if V != 0 {
		aL = V
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+321))))
	if aJ != 0 {
		aL = aJ
		goto b
	}
	aK = aJ
	goto H
I:
	m.StepsLeft = b - 1
	Fn5794(m, D)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		k = aK
		l = D
		n = E
		o = j
		p = v
		q = h
		r = 3
		goto a
	}
	goto J
K:
	bN = c + 328
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = bN
	goto L
M:
	bP = *(*int32)(unsafe.Add(a, uint32(c+68)))
	W = base.B2i32(bP == 0)
	d = bP
	goto N
O:
	if W != 0 {
		b5 = W
		b6 = D
		G = E
		af = j
		ag = h
		goto W
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = bQ
	X = base.B2i32(d == bQ)
	goto P
Q:
	bR = e0
	goto R
S:
	g = aM
	bS = X
	bT = E
	bU = j
	bV = h
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = m.G1
	if e1 == 0 {
		goto bf
	}
	x = g
	F = bS
	Y = bT
	aQ = bU
	aR = bV
bg:
	e3 = m.G1
	if e3 == 0 {
		goto bh
	}
	aT = Y
	aa = aQ
	ab = aR
bi:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(f == 4) != 0 {
		goto bj
	}
bk:
	e6 = m.G1
	if e6 == 0 {
		goto bl
	}
bm:
	ac = aT
	ad = aa
	ae = ab
g:
	e7 = m.G1
	if e7 == 0 {
		goto bn
	}
	bZ = F
bo:
	b0 = x
	b1 = bZ
	b2 = ac
	b3 = ad
	b4 = ae
	goto T
bf:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	bW = 4
	aO = g + bW
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN+bW))) = aP
	*(*int32)(unsafe.Add(a, uint32(aP))) = aN
	*(*int32)(unsafe.Add(a, uint32(aO))) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = g
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	x = aN
	F = g
	Y = base.B2i32(e2 != 1)
	aQ = aO
	aR = aP
	goto bg
bh:
	if Y != 0 {
		ac = Y
		ad = aQ
		ae = aR
		goto g
	}
	aS = F - 4
	Z = *(*int32)(unsafe.Add(a, uint32(aS)))
	bX = base.B2i32(Z == 0)
	if Z == 0 {
		ac = bX
		ad = aS
		ae = Z
		goto g
	}
	aT = bX
	aa = aS
	ab = Z
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn8392(m, ab)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		k = x
		l = F
		n = aT
		o = aa
		p = d
		q = ab
		r = 4
		goto a
	}
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn5863(m, F-12, 24)
	a = m.M
	b = m.StepsLeft
	bY = base.B2i32(x != d)
	if x != d {
		g = x
		bS = bY
		bT = ac
		bU = ad
		bV = ae
		goto be
	}
	bZ = bY
	goto bo
U:
	m.StepsLeft = b - 1
	Fn5863(m, d, 12)
	a = m.M
	b = m.StepsLeft
	goto V
X:
	H = b5
	I = b6
	b9 = G
	goto Y
Z:
	ca = e9
	goto aa
ab:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(f == 5) != 0 {
		goto bp
	}
	cg = H
bq:
	fI = m.G1
	if fI == 0 {
		goto br
	}
	ci = cg
bs:
	cj = ci
	goto ac
bp:
	aU = 0
	fc = m.G1
	if fc == 2 {
		goto bt
	}
	aV = H
	aW = 4075
	ai = aU
	cb = aU
bu:
	fl = m.G1
	if fl == 2 {
		goto bv
	}
	cc = aU
bw:
	fs = m.G1
	if fs == 0 {
		goto bx
	}
	aX = aW
	aY = cb
by:
	fu = m.G1
	cd = 0
	if base.B2i32(fu == cd)|base.B2i32(cc == cd) != 0 {
		goto bz
	}
	ce = ai
bA:
	fx = m.G1
	if fx == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fH = m.G1
	if fH == 1 {
		k = H
		l = I
		n = G
		o = af
		p = d
		q = ag
		r = 5
		goto a
	}
	cg = cf
	goto bq
bt:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 16
	fg = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(ah)))
	fi = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aV = fh
	aW = fi
	ai = fj
	cb = fk
	goto bu
bC:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = aZ
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aV
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aY
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 16
	cf = 0
	goto h
bv:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	cc = fr
	goto bw
bx:
	ft = m.G0
	J = ft - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aW
	aX = J + 8
	aY = J
	goto by
bz:
	aZ = 0
	m.StepsLeft = b - 1
	fv = Fn9484(m, aV, 4482, aZ, aX, aZ)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		goto bC
	}
	ce = fv
	goto bA
bB:
	m.G0 = aY + 16
	cf = ce
	goto h
br:
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	fJ = *(*int32)(unsafe.Add(a, uint32(ak+20)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if 5 <= uint32(a0) {
		goto bD
	}
	ch = 0
bE:
	m.StepsLeft = b - 1
	Fn5863(m, fJ, int32(int64(ch)+int64(int32(12)<<(uint(a0)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, ak, 24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	ci = ak
	goto bs
bD:
	fK = *(*int32)(unsafe.Add(a, uint32(a0<<3)+uint32(_consts[61])))
	ch = fK << 2
	goto bE
ad:
	ck = c + 276
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if fM == 1 {
		goto bF
	}
bG:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(c+321))))
	fP = *(*int32)(unsafe.Add(a, _consts[48]))
	a1 = fO
	al = fP
	goto ae
bF:
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(fN)
	cl = *(*int32)(unsafe.Add(a, uint32(c+272)))
	cm = *(*int32)(unsafe.Add(a, uint32(c+268)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	*(*int32)(unsafe.Add(a, uint32(cm+4))) = cl
	goto bG
af:
	if a1 != 0 {
		goto an
	}
	fR = *(*int32)(unsafe.Add(a, uint32(al+32)))
	e = fR
	goto ag
ah:
	a2 = 0
	fT = m.G1
	if fT == 2 {
		goto bH
	}
	cn = a2
bI:
	f0 = m.G1
	if f0 == 2 {
		goto bJ
	}
	a3 = a2
bK:
	f7 = m.G1
	if f7 == 0 {
		goto bL
	}
	am = cn
	cp = a2
bM:
	f8 = m.G1
	if f8 == 0 {
		goto bN
	}
	a7 = am
bO:
	ge = m.G1
	cy = 0
	if base.B2i32(ge == cy)|base.B2i32(a3 == cy) != 0 {
		goto bP
	}
bQ:
	gg = m.G1
	if gg == 0 {
		goto bR
	}
	a8 = a7
bS:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(a3 == 1) != 0 {
		goto bT
	}
bU:
	gj = m.G1
	if gj == 0 {
		goto bV
	}
i:
	gv = m.G1
	if gv == 1 {
		k = e
		l = al
		n = G
		o = af
		p = d
		q = ag
		r = 6
		goto a
	}
	goto ai
bH:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cn = fZ
	goto bI
j:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = cC
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	cD = 4
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + cD
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = cB
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + cD
	goto i
bJ:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	a3 = f6
	goto bK
bL:
	co = *(*int32)(unsafe.Add(a, uint32(c+132)))
	am = co
	cp = base.B2i32(co == 0)
	goto bM
bN:
	if cp == 0 {
		goto bW
	}
bX:
	goto i
bY:
	a7 = y
	goto bO
bW:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+136)))
	cq = *(*int32)(unsafe.Add(a, uint32(e+132)))
	a5 = cq + am
	if uint32(a5) <= uint32(a4) {
		goto bZ
	}
	if a4 != 0 {
		goto b0
	}
	cr = 64
b1:
	y = cr
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) < uint32(a5) {
		y = y << 1
		goto b2
	}
	cs = e + 128
	ga = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.StepsLeft = b - 1
	a6 = Fn12773(m, ga, y<<2)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(e+136))) = y
	*(*int32)(unsafe.Add(a, uint32(cs))) = a6
	ct = 132
	gb = *(*int32)(unsafe.Add(a, uint32(c+ct)))
	gc = *(*int32)(unsafe.Add(a, uint32(e+ct)))
	K = gb
	cu = a6
	cv = gc
b3:
	if 1073741824 <= uint32(K) {
		a8 = K
		goto bS
	}
	if K == 0 {
		goto k
	}
	cw = K << 2
	if cw == 0 {
		goto k
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c+128)))
	base.MemoryCopy(m, cv<<2+cu, gd, cw)
k:
	cx = 132
	*(*int32)(unsafe.Add(a, uint32(e+cx))) = a5
	*(*int32)(unsafe.Add(a, uint32(c+cx))) = 0
	goto bX
bZ:
	f9 = *(*int32)(unsafe.Add(a, uint32(e+128)))
	K = am
	cu = f9
	cv = cq
	goto b3
b0:
	cr = a4
	goto b1
bP:
	cz = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25167582, cz)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		cB = a7
		cC = cz
		goto j
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	m.StepsLeft = b - 1
	Fn5773(m, 4, a8)
	a = m.M
	b = m.StepsLeft
	cA = 1
	gi = m.G1
	if gi == cA {
		cB = a8
		cC = cA
		goto j
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	gx = *(*int32)(unsafe.Add(a, _consts[48]))
	gy = *(*int32)(unsafe.Add(a, uint32(gx+32)))
	a9 = gy
	goto ak
al:
	m.StepsLeft = b - 1
	Fn8388(m, a9, c)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		k = a9
		l = al
		n = G
		o = af
		p = d
		q = ag
		r = 7
		goto a
	}
	goto am
ao:
	ba = *(*int32)(unsafe.Add(a, _consts[48]))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(c+152))))
	if gD == 1 {
		goto b4
	}
b5:
	goto c
b4:
	bb = *(*int32)(unsafe.Add(a, uint32(ba+600)))
	if bb == 0 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ba+596)))
	an = cE
	cF = bb
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = *(*int32)(unsafe.Add(a, uint32(an)))
	if c != gE {
		goto b7
	}
	cH = bb - 1
	*(*int32)(unsafe.Add(a, uint32(ba+600))) = cH
	gF = *(*int32)(unsafe.Add(a, uint32(cE+cH<<2)))
	*(*int32)(unsafe.Add(a, uint32(an))) = gF
l:
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(c+152))) = uint8(gG)
	goto b5
b7:
	cG = cF - 1
	if cG != 0 {
		an = an + 4
		cF = cG
		goto b6
	}
	goto l
ap:
	cI = c + 128
	gI = *(*int32)(unsafe.Add(a, uint32(cI)))
	m.StepsLeft = b - 1
	Fn12771(m, gI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+136))) = 0
	*(*int64)(unsafe.Add(a, uint32(cI))) = 0
	cJ = c + 140
	gJ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	m.StepsLeft = b - 1
	Fn12771(m, gJ)
	a = m.M
	b = m.StepsLeft
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(c+148))) = cK
	*(*int64)(unsafe.Add(a, uint32(cJ))) = 0
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(c+321))))
	if gK == cK {
		goto b8
	}
b9:
	goto aq
b8:
	m.StepsLeft = b - 1
	Fn5863(m, c, 336)
	a = m.M
	b = m.StepsLeft
	goto b9
}
func Fn8667(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, bA, bB, bC, bD, bE, t, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, p, u, a2, Z, aa, a3, ab, ac, ad, L, bP, bQ, bR, bS, bT int32
	var bU, bV, s, bW, bX, a4, bY, ae, H, bZ, a5, b0, b1, aA, b2, af int32
	var b3, a6, b4, aB, a7, a8, b5, aC, b6, aD, b7, b8, b, ag, d, f int32
	var g, I, q, b9, ca, T, cb, cc, a9, cd, P, ce, aE, e, cf, aF int32
	var r, ah, cg, ch, U, ci, cj, ck, Q, cl, aG, h, cm, ai, cn, co int32
	var aj, cp, ba, cq, cr, R, cs, ct, cu, cv, ak, cw, V, cx, cy, cz int32
	var bb, al, cA, bc, cB, cC, am, cD, cE, bd, N, aH, cF, cG, W, cH int32
	var cI, cJ, S, cK, aI, be, an, ao, J, cL, aJ, cM, bf, aK, X, cN int32
	var cO, cP, K, cQ, cR, ap, bg, bh, aL, aM, aN, aO, cS, bi, j, k int32
	var i, l, n, o, cT, bj, O, aP, aQ, aR, aS, aT, aU, aV, cU, cV int32
	var bk, Y, aq, cW, bl, aW, cX, bm, bn, ar, as, cY, at, cZ, c0, c1 int32
	var c2, c3, au, c4, c5, c6, c7, aX, bo, bp, bq, c8, c9, da, db, dc int32
	var dd, de, aY, df, dg, aZ, dh, av, aw, a0, ax, di, br, dj, dk, ay int32
	var dl, dm, bs, bt, dn, do, bu, dp, bv, bw, dq, bx, by, dr, ds, dt int32
	var du, dv, dw, az, dx, dy, dz, bz, dA, a1, dB, dC, dD, dE, v, w int32
	var x, y, z, A, B, C, D, E, dF, dG, dH, dI, dJ, dK, F, dL int32
	var dM, dN int32
	G = 0
	bA = m.G1
	if bA == 2 {
		goto l
	}
	p = l0
	u = l1
	a2 = G
	Z = G
	aa = G
	a3 = G
	ab = G
	ac = G
	ad = G
	L = G
m:
	bP = m.G1
	if bP == 2 {
		goto n
	}
	s = G
o:
	bW = m.G1
	if bW == 0 {
		goto p
	}
	ae = a2
	H = a3
q:
	bZ = m.G1
	a5 = 0
	if base.B2i32(bZ == a5)|base.B2i32(s == a5) != 0 {
		goto r
	}
	aA = ae
s:
	b2 = m.G1
	if b2 != 0 {
		goto t
	}
	af = base.B2i32(aA == 0)
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	b = u
	ag = af
	d = Z
	f = aa
	g = ab
	I = ac
	q = ad
w:
	b9 = m.G1
	if b9 == 0 {
		goto x
	}
	T = ag
y:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(s == 1) != 0 {
		goto z
	}
	P = L
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
C:
	aE = T
	e = P
e:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	r = p
	ah = aE
E:
	cg = m.G1
	if cg == 0 {
		goto F
	}
	U = ah
G:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(s == 2) != 0 {
		goto H
	}
	Q = I
I:
	cl = m.G1
	if cl == 0 {
		goto J
	}
K:
	aG = U
	h = Q
f:
	cm = m.G1
	if cm != 0 {
		goto L
	}
	ai = base.B2i32(d == 2)
M:
	cn = m.G1
	if cn == 0 {
		goto N
	}
	aj = ai
O:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(s == 3) != 0 {
		goto P
	}
	R = aj
Q:
	cs = m.G1
	if base.B2i32(cs == 0)&base.B2i32(R == 2) != 0 {
		aL = r
		aM = b
		aN = R
		aO = d
		goto g
	}
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(s == 4) != 0 {
		goto R
	}
	ak = R
S:
	cw = m.G1
	if cw == 0 {
		goto T
	}
	V = ak
U:
	cx = m.G1
	if cx == 0 {
		goto V
	}
	al = r
W:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(s == 5) != 0 {
		goto X
	}
	am = al
Y:
	cD = m.G1
	if cD == 0 {
		goto Z
	}
	N = am
	aH = V
h:
	cF = m.G1
	if cF == 0 {
		goto aa
	}
	W = aH
ab:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(s == 6) != 0 {
		goto ac
	}
	S = d
ad:
	cK = m.G1
	if cK == 0 {
		goto ae
	}
	be = N
af:
	an = be
	ao = W
	J = S
d:
	cL = m.G1
	if cL == 0 {
		goto ag
	}
	aK = an
	X = ao
ah:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(s == 7) != 0 {
		goto ai
	}
	K = b
aj:
	cQ = m.G1
	if cQ == 0 {
		goto ak
	}
	bh = aK
al:
	aL = bh
	aM = K
	aN = X
	aO = J
g:
	cS = m.G1
	if cS != 0 {
		goto am
	}
	bi = 0
an:
	j = aL
	k = aM
	i = bi
	l = aO
	n = h
	o = e
a:
	cT = m.G1
	if cT == 0 {
		goto ao
	}
	bj = j
	O = k
	aP = i
	aQ = l
	aR = f
	aS = g
	aT = n
	aU = q
	aV = o
ap:
	cU = m.G1
	if cU == 0 {
		goto aq
	}
	ar = bj
	as = O
ar:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(s == 8) != 0 {
		goto as
	}
	a1 = as
at:
	dB = m.G1
	if dB == 0 {
		goto au
	}
av:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(s == 9) != 0 {
		goto aw
	}
ax:
	dE = m.G1
	if dE == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 40
	bE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	p = bF
	u = bO
	a2 = bG
	Z = bH
	aa = bI
	a3 = bJ
	ab = bK
	ac = bL
	ad = bM
	L = bN
	goto m
b:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = E
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(F))) = v
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = D
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 40
	m.StepsLeft = c
	return 0
n:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	s = bV
	goto o
p:
	bX = m.G0
	a4 = bX - 48
	m.G0 = a4
	bY = *(*int32)(unsafe.Add(a, _consts[62]))
	ae = bY
	H = a4
	goto q
r:
	m.StepsLeft = c - 1
	b0 = Fn7675(m, u, ae)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		v = p
		w = u
		x = ae
		y = Z
		z = aa
		A = ab
		B = ac
		C = ad
		D = L
		E = 0
		goto b
	}
	aA = b0
	goto s
t:
	af = aA
	goto u
v:
	if af != 0 {
		bj = p
		O = u
		aP = af
		aQ = Z
		aR = aa
		aS = ab
		aT = ac
		aU = ad
		aV = L
		goto ap
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6&1040384 != 0 {
		goto az
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	aB = b4
aA:
	a7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a8&1040384 != 0 {
		goto aB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u+20)))
	aC = b5
aC:
	b6 = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	aD = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	b = b8
	ag = base.B2i32(a7 == 2)
	d = a7
	f = b7
	g = b6
	I = a6
	q = base.B2i32(u&3 == aD) & base.B2i32(u != aD) & base.B2i32(a8 < aD)
	goto w
az:
	aB = p + 16
	goto aA
aB:
	aC = u + 16
	goto aC
x:
	if ag != 0 {
		aE = ag
		e = L
		goto e
	}
	ca = base.B2i32(f == 2)
	if f == 2 {
		aE = ca
		e = L
		goto e
	}
	T = 0
	goto y
z:
	m.StepsLeft = c - 1
	cc = Fn8671(m, d, f)
	a = m.M
	c = m.StepsLeft
	a9 = 1
	cd = m.G1
	if cd == a9 {
		v = p
		w = b
		x = T
		y = d
		z = f
		A = g
		B = I
		C = q
		D = L
		E = a9
		goto b
	}
	P = cc
	goto A
B:
	if 0 < P {
		j = p
		k = b
		i = T
		l = d
		n = I
		o = P
		goto a
	}
	if q&base.B2i32(P == 0) != 0 {
		j = p
		k = b
		i = T
		l = d
		n = I
		o = P
		goto a
	}
	goto C
D:
	aF = 0
	r = base.B2i32(p&3 == aF) & base.B2i32(p != aF) & base.B2i32(I < aF)
	ah = base.B2i32(g == 2)
	goto E
F:
	if ah != 0 {
		aG = ah
		h = I
		goto f
	}
	ch = base.B2i32(b == 2)
	if b == 2 {
		aG = ch
		h = I
		goto f
	}
	U = 0
	goto G
H:
	m.StepsLeft = c - 1
	cj = Fn8671(m, b, g)
	a = m.M
	c = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		v = r
		w = b
		x = U
		y = d
		z = f
		A = g
		B = I
		C = q
		D = e
		E = 2
		goto b
	}
	Q = cj
	goto I
J:
	if 0 < Q {
		j = r
		k = b
		i = U
		l = d
		n = Q
		o = e
		goto a
	}
	if base.B2i32(Q == 0)&r != 0 {
		j = r
		k = b
		i = U
		l = d
		n = Q
		o = e
		goto a
	}
	goto K
L:
	ai = aG
	goto M
N:
	if ai != 0 {
		V = ai
		goto U
	}
	co = base.B2i32(b == 2)
	if b == 2 {
		N = r
		aH = co
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = b
	aj = H + 32
	goto O
P:
	ba = 1
	m.StepsLeft = c - 1
	cq = Fn10915(m, d, 135, ba, aj)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == ba {
		v = r
		w = b
		x = aj
		y = d
		z = f
		A = g
		B = h
		C = q
		D = e
		E = 3
		goto b
	}
	R = cq
	goto Q
R:
	m.StepsLeft = c - 1
	cu = Fn4251(m, R, d, b)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		v = r
		w = b
		x = R
		y = d
		z = f
		A = g
		B = h
		C = q
		D = e
		E = 4
		goto b
	}
	ak = cu
	goto S
T:
	if ak != 0 {
		N = r
		aH = ak
		goto h
	}
	j = r
	k = b
	i = 6
	l = d
	n = h
	o = e
	goto a
V:
	cy = base.B2i32(g == 2)
	if g == 2 {
		an = cy
		ao = V
		J = d
		goto d
	}
	cz = base.B2i32(b != 2)
	if b != 2 {
		an = cz
		ao = V
		J = d
		goto d
	}
	bb = base.B2i32(f != 2)
	if bb != 0 {
		*(*int32)(unsafe.Add(a, uint32(H)+16)) = f
		al = H + 16
		goto W
	}
	j = bb
	k = b
	i = 6
	l = d
	n = h
	o = e
	goto a
X:
	bc = 1
	m.StepsLeft = c - 1
	cB = Fn10915(m, g, 135, bc, al)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == bc {
		v = al
		w = b
		x = V
		y = d
		z = f
		A = g
		B = h
		C = q
		D = e
		E = 5
		goto b
	}
	am = cB
	goto Y
Z:
	cE = base.B2i32(am == 2)
	if am == 2 {
		goto aD
	}
	bd = 6
aE:
	j = cE
	k = b
	i = bd
	l = d
	n = h
	o = e
	goto a
aD:
	bd = 0
	goto aE
aa:
	cG = base.B2i32(g == 2)
	if g == 2 {
		an = N
		ao = cG
		J = d
		goto d
	}
	W = 0
	goto ab
ac:
	m.StepsLeft = c - 1
	cI = Fn8671(m, d, g)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		v = N
		w = b
		x = W
		y = d
		z = f
		A = g
		B = h
		C = q
		D = e
		E = 6
		goto b
	}
	S = cI
	goto ad
ae:
	if 0 < S {
		j = N
		k = b
		i = W
		l = S
		n = h
		o = e
		goto a
	}
	aI = base.B2i32(S == 0) & N
	if aI != 0 {
		j = aI
		k = b
		i = W
		l = S
		n = h
		o = e
		goto a
	}
	be = aI
	goto af
ag:
	aJ = 6
	cM = base.B2i32(b == 2)
	if b == 2 {
		j = cM
		k = b
		i = aJ
		l = J
		n = h
		o = e
		goto a
	}
	bf = base.B2i32(f == 2)
	if f == 2 {
		j = bf
		k = b
		i = aJ
		l = J
		n = h
		o = e
		goto a
	}
	aK = bf
	X = aJ
	goto ah
ai:
	m.StepsLeft = c - 1
	cO = Fn8671(m, b, f)
	a = m.M
	c = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		v = aK
		w = b
		x = X
		y = J
		z = f
		A = g
		B = h
		C = q
		D = e
		E = 7
		goto b
	}
	K = cO
	goto aj
ak:
	cR = base.B2i32(0 < K)
	if 0 < K {
		aL = cR
		aM = K
		aN = X
		aO = J
		goto g
	}
	ap = 0
	bg = base.B2i32(q&base.B2i32(K == ap) == ap)
	if q&base.B2i32(K == ap) == ap {
		j = bg
		k = K
		i = X
		l = J
		n = h
		o = e
		goto a
	}
	bh = bg
	goto al
am:
	bi = aN
	goto an
ao:
	m.G0 = H + 48
	m.StepsLeft = c
	return i
aq:
	cV = *(*int32)(unsafe.Add(a, _consts[63]))
	if O == 0 {
		goto i
	}
	if O&3 != 0 {
		goto i
	}
	Y = O + 4
c:
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aq == 0 {
		goto aF
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if cW&8220 != 0 {
		goto aG
	}
	bm = aq
aH:
	bn = bm
aI:
	ar = cV
	as = bn
	goto ar
i:
	switch O {
	case 0:
		Y = 28518452
		goto c
	default:
	case 2:
		goto aJ
	case 6:
		goto aK
	}
	if O&1 != 0 {
		goto aL
	}
	bk = 28520028
aM:
	Y = bk
	goto c
aK:
	Y = 28518448
	goto c
aJ:
	Y = 28518444
	goto c
aL:
	bk = 28518380
	goto aM
aF:
	bn = 0
	goto aI
aG:
	bl = aq
aN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(bl+20)))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if cX&8220 != 0 {
		bl = aW
		goto aN
	}
	bm = aW
	goto aH
as:
	at = 0
	cZ = m.G1
	if cZ == 2 {
		goto aO
	}
	aX = as
	bo = at
	bp = at
	bq = at
aP:
	c8 = m.G1
	if c8 == 2 {
		goto aQ
	}
	aY = at
aR:
	df = m.G1
	if df == 0 {
		goto aS
	}
	av = aX
	aw = bo
	a0 = bp
	ax = bq
aT:
	di = m.G1
	br = 0
	if base.B2i32(di == br)|base.B2i32(aY == br) != 0 {
		goto aU
	}
	ay = av
aV:
	dl = m.G1
	dm = m.G1
	if dm != 0 {
		goto aW
	}
	bs = base.B2i32(ay == 2)
aX:
	if bs != 0 {
		goto aY
	}
	bt = 1
aZ:
	if bt != 0 {
		goto a0
	}
	bw = aw
a1:
	dq = m.G1
	if dq == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dA = m.G1
	if dA == 1 {
		v = ar
		w = as
		x = aP
		y = aQ
		z = aR
		A = aS
		B = aT
		C = aU
		D = aV
		E = 8
		goto b
	}
	a1 = bz
	goto at
aO:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 16
	c3 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(au)))
	c5 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	aX = c4
	bo = c6
	bp = c7
	bq = c5
	goto aP
k:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = by
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bx
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = ax
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	bz = 0
	goto j
aQ:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	aY = de
	goto aR
aS:
	dg = m.G0
	aZ = dg - 16
	m.G0 = aZ
	m.StepsLeft = c - 1
	dh = Fn7655(m, aX)
	a = m.M
	c = m.StepsLeft
	av = dh
	aw = 2
	a0 = aZ
	ax = aZ + 15
	goto aT
aU:
	m.StepsLeft = c - 1
	dj = Fn10640(m, av, ax, 4972)
	a = m.M
	c = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		bx = av
		by = 0
		goto k
	}
	ay = dj
	goto aV
aW:
	bs = ax
	goto aX
aY:
	bt = dl
	goto aZ
a0:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(aY == 1) != 0 {
		goto a3
	}
	bv = aw
a4:
	bw = bv
	goto a1
a3:
	m.StepsLeft = c - 1
	do = Fn9594(m, ay)
	a = m.M
	c = m.StepsLeft
	bu = 1
	dp = m.G1
	if dp == bu {
		bx = ay
		by = bu
		goto k
	}
	bv = do
	goto a4
a2:
	m.G0 = a0 + 16
	bz = bw
	goto j
au:
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	goto av
aw:
	m.StepsLeft = c - 1
	Fn5099(m, ar, 25359032, H)
	a = m.M
	c = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		v = ar
		w = a1
		x = aP
		y = aQ
		z = aR
		A = aS
		B = aT
		C = aU
		D = aV
		E = 9
		goto b
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	var l, n, d, o, e, p, q, r, f, s, h, i, t, u, v, g int32
	var w, c, b, x, j, k, y int32
	l = 0
	n = l1 >> 31
	d = l1 ^ n - n
	if l0 != 0 {
		goto b
	}
	y = d
c:
	m.StepsLeft = a
	return y
b:
	o = l0 >> 31
	e = l0 ^ o - o
	if l1 == 0 {
		goto d
	}
	if (e|d)&1 == 0 {
		goto e
	}
	t = e
	u = d
	v = l
f:
	g = t
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	if g&w == 0 {
		g = int32(uint32(g) >> (uint(w) % 32))
		goto g
	}
	c = g
	b = u
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	if b&x == 0 {
		b = int32(uint32(b) >> (uint(x) % 32))
		goto a
	}
	if uint32(c) < uint32(b) {
		goto h
	}
	j = b
i:
	if uint32(b) < uint32(c) {
		goto j
	}
	k = b - c
k:
	if k != 0 {
		c = j
		b = k
		goto a
	}
	y = j << (uint(v) % 32)
	goto c
d:
	m.StepsLeft = a
	return e
e:
	p = e
	q = d
	r = l
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 1
	s = r + f
	h = int32(uint32(q) >> (uint(f) % 32))
	i = int32(uint32(p) >> (uint(f) % 32))
	if (h|i)&f == 0 {
		p = i
		q = h
		r = s
		goto l
	}
	t = i
	u = h
	v = s
	goto f
h:
	j = c
	goto i
j:
	k = c - b
	goto k
}
func Fn9343(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bt, bu, bv, bw, bx, x, by, bz, bA, bB, bC, bD, bE, bF, c int32
	var i, ab, aG, B, aH, C, y, bG, bH, bI, bJ, bK, bL, bM, g, bN int32
	var bO, aI, E, d, bP, ac, ad, I, bQ, aJ, bR, aK, bS, bT, bU, aL int32
	var ae, bV, aM, aN, aO, aj, aP, F, G, bW, J, bX, aQ, ak, al, am int32
	var bY, aR, bZ, b0, aS, aT, b1, aU, b2, an, aV, f, K, t, b3, aW int32
	var b4, af, b5, b6, b7, b8, b9, L, ca, cb, cc, cd, ce, ao, ap, ag int32
	var aX, aY, cf, cg, ch, ci, cj, ck, cl, aZ, cm, cn, aq, a0, co, cp int32
	var cq, ar, as, cr, a1, cs, ct, a2, cu, cv, cw, cx, cy, cz, cA, N int32
	var cB, cC, cD, a3, cE, e, cF, at, cG, cH, a4, D, u, cI, cJ, cK int32
	var O, cL, cM, a5, a6, au, v, w, cN, ah, av, aw, cO, cP, cQ, a7 int32
	var cR, cS, ax, ai, h, cT, cU, cV, a8, a9, P, cW, cX, cY, cZ, c0 int32
	var ay, ba, bb, bc, bd, c1, be, bf, bg, bh, bi, c2, Q, R, S, T int32
	var U, V, c3, c4, c5, az, aA, aB, aC, aD, aE, c6, c7, c8, W, X int32
	var Y, H, Z, aa, c9, da, db, bj, bk, bl, bm, bn, bo, bp, dc, dd int32
	var aF, de, df, dg, j, k, l, n, o, p, q, r, s, dh, di, dj int32
	var dk, dl, dm, z, dn, do, dp int32
	var bq, dq, br, dr, bs, ds int64
	A = 0
	bt = m.G1
	if bt == 2 {
		goto e
	}
	c = l0
	i = l1
	ab = A
	aG = A
	B = A
	aH = A
	C = A
	y = A
f:
	bG = m.G1
	if bG == 2 {
		goto g
	}
	g = A
h:
	bN = m.G1
	if bN == 0 {
		goto i
	}
	E = aG
	d = aH
j:
	bP = m.G1
	if bP == 0 {
		goto k
	}
	ad = ab
	I = E
l:
	bQ = m.G1
	if I != 0 {
		goto m
	}
	aJ = 1
n:
	if aJ != 0 {
		goto o
	}
	ae = ad
p:
	bV = m.G1
	if bV == 0 {
		goto q
	}
	aj = ae
	aP = I
	F = B
	G = C
r:
	bW = m.G1
	if bW == 0 {
		goto s
	}
	al = aj
	am = aP
t:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
v:
	b0 = m.G1
	if b0 == 0 {
		goto w
	}
	aS = al
	aT = am
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	f = aS
	K = aT
	t = y
z:
	b3 = m.G1
	if K != 0 {
		goto A
	}
	aW = 1
B:
	if aW != 0 {
		goto C
	}
	ay = i
	ba = K
	bb = F
	bc = G
	bd = t
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
F:
	be = ay
	bf = ba
	bg = bb
	bh = bc
	bi = bd
G:
	c2 = m.G1
	if c2 == 0 {
		goto H
	}
	Q = be
	R = f
	S = bf
	T = bg
	U = bh
	V = bi
b:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(g == 8) != 0 {
		goto I
	}
J:
	c5 = m.G1
	if c5 == 0 {
		goto K
	}
	az = Q
	aA = R
	aB = S
	aC = T
	aD = U
	aE = V
L:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 9) != 0 {
		goto M
	}
N:
	c8 = m.G1
	if c8 == 0 {
		goto O
	}
	W = az
	X = aA
	Y = aB
	H = aC
	Z = aD
	aa = aE
c:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(g == 10) != 0 {
		goto P
	}
Q:
	db = m.G1
	if db == 0 {
		goto R
	}
	bj = W
	bk = X
	bl = Y
	bm = H
	bn = d
	bo = Z
	bp = aa
S:
	dc = m.G1
	if dc == 0 {
		goto T
	}
	aF = c
U:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 11) != 0 {
		goto V
	}
W:
	dg = m.G1
	if dg == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 32
	bx = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	bz = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = by
	i = bF
	ab = bz
	aG = bA
	B = bB
	aH = bC
	C = bD
	y = bE
	goto f
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = s
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = r
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 32
	m.StepsLeft = b
	return 0
g:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	g = bM
	goto h
i:
	bO = m.G0
	aI = bO - 48
	m.G0 = aI
	E = base.B2i32(c == 0)
	d = aI
	goto j
k:
	if E != 0 {
		Q = i
		R = ab
		S = E
		T = B
		U = C
		V = y
		goto b
	}
	if c&3 != 0 {
		Q = i
		R = ab
		S = E
		T = B
		U = C
		V = y
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&2048 != 0 {
		Q = i
		R = ac
		S = E
		T = B
		U = C
		V = y
		goto b
	}
	ad = ac
	I = base.B2i32(ac&16415 != 16389)
	goto l
m:
	aJ = bQ
	goto n
o:
	bR = m.G1
	aK = 0
	if base.B2i32(bR == aK)|base.B2i32(g == aK) != 0 {
		goto Y
	}
Z:
	bT = m.G1
	if bT != 0 {
		goto aa
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = bU
ab:
	ae = aL
	goto p
Y:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		j = c
		k = i
		l = ad
		n = I
		o = B
		p = d
		q = C
		r = y
		s = 0
		goto a
	}
	goto Z
aa:
	aL = ad
	goto ab
q:
	if ae&31 != 12 {
		az = i
		aA = ae
		aB = I
		aC = B
		aD = C
		aE = y
		goto L
	}
	aM = c + 16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = aN & -2
	aj = aO
	aP = aM
	F = aO
	G = aN
	goto r
s:
	J = aj
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = base.B2i32(J == 27874220)
	if J == 27874220 {
		aS = J
		aT = bX
		goto x
	}
	aQ = J + 52
	ak = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ak != 0 {
		J = ak
		goto ac
	}
	al = ak
	am = aQ
	goto t
u:
	m.StepsLeft = b - 1
	Fn5139(m, F, 27874220)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bZ = m.G1
	if bZ == aR {
		j = c
		k = i
		l = al
		n = am
		o = F
		p = d
		q = G
		r = y
		s = aR
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aU = c + 20
	if G&1 == 0 {
		goto ad
	}
	an = aU
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(an+12)))
	f = an
	K = base.B2i32(aV == 0)
	t = aV
	goto z
ad:
	b2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	an = b2
	goto ae
A:
	aW = b3
	goto B
C:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 2) != 0 {
		goto af
	}
	e = F
ag:
	cF = m.G1
	if cF == 0 {
		goto ah
	}
	D = K
	u = G
ai:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 3) != 0 {
		goto aj
	}
	O = i
ak:
	cL = m.G1
	if cL == 0 {
		goto al
	}
	au = O
	v = D
	w = t
am:
	cN = m.G1
	if cN == 0 {
		goto an
	}
	aw = au
ao:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(g == 4) != 0 {
		goto ap
	}
aq:
	cQ = m.G1
	if cQ == 0 {
		goto ar
	}
	a7 = aw
as:
	cR = m.G1
	if cR == 0 {
		goto at
	}
	ai = a7
	h = u
au:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 5) != 0 {
		goto av
	}
aw:
	cV = m.G1
	if cV == 0 {
		goto ax
	}
	P = ai
ay:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 6) != 0 {
		goto az
	}
aA:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 7) != 0 {
		goto aB
	}
aC:
	c0 = m.G1
	if c0 == 0 {
		goto aD
	}
	ay = P
	ba = v
	bb = e
	bc = h
	bd = w
	goto D
af:
	af = 0
	b5 = m.G1
	if b5 == 2 {
		goto aE
	}
	ao = af
	ap = 24
	ag = 27874220
	aX = af
	aY = af
aF:
	cf = m.G1
	if cf == 2 {
		goto aG
	}
	aZ = af
aH:
	cm = m.G1
	if cm == 0 {
		goto aI
	}
	ar = aX
	as = aY
aJ:
	cr = m.G1
	a1 = 0
	if base.B2i32(cr == a1)|base.B2i32(aZ == a1) != 0 {
		goto aK
	}
	a2 = ag
aL:
	cu = m.G1
	if cu == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cE = m.G1
	if cE == 1 {
		j = c
		k = i
		l = f
		n = K
		o = F
		p = d
		q = G
		r = t
		s = 2
		goto a
	}
	e = a3
	goto ag
aE:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 20
	b9 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(L)))
	cb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ao = ca
	ap = cb
	ag = cc
	aX = ce
	aY = cd
	goto aF
aN:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ao
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = ar
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	a3 = 0
	goto d
aG:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aZ = cl
	goto aH
aI:
	cn = m.G0
	aq = cn - 16
	m.G0 = aq
	m.StepsLeft = b - 1
	a0 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a0
	co = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+12)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+328)))
	ar = cq
	as = aq
	goto aJ
aK:
	m.StepsLeft = b - 1
	cs = Fn5676(m, ar, ao, ap, ag)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto aN
	}
	a2 = cs
	goto aL
aM:
	m.G0 = as + 16
	a3 = a2
	goto d
ah:
	at = e + 20
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if cG&1 != 0 {
		goto aO
	}
	cH = *(*int32)(unsafe.Add(a, uint32(at)))
	a4 = cH
aP:
	D = a4
	u = at
	goto ai
aO:
	a4 = at
	goto aP
aj:
	m.StepsLeft = b - 1
	cJ = Fn9503(m, D, i, t)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		j = c
		k = i
		l = f
		n = D
		o = e
		p = d
		q = u
		r = t
		s = 3
		goto a
	}
	O = cJ
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = e
	if e == 0 {
		W = O
		X = f
		Y = D
		H = e
		Z = u
		aa = t
		goto c
	}
	if e&3 != 0 {
		W = O
		X = f
		Y = D
		H = e
		Z = u
		aa = t
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if cM&31 != 12 {
		W = O
		X = f
		Y = D
		H = e
		Z = u
		aa = t
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	a6 = a5 & -2
	au = a6
	v = a6
	w = a5
	goto am
an:
	ah = au
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 27874220 {
		a7 = ah
		goto as
	}
	av = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if av != 0 {
		ah = av
		goto aQ
	}
	aw = av
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5139(m, v, 27874220)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		j = c
		k = aw
		l = f
		n = v
		o = e
		p = d
		q = u
		r = w
		s = 4
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if w&1 == 0 {
		goto aR
	}
	ax = u
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	ai = d + 36
	h = ax
	goto au
aR:
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = cS
	goto aS
av:
	m.StepsLeft = b - 1
	Fn9270(m, c, 4450, ai)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		j = c
		k = ai
		l = f
		n = v
		o = e
		p = d
		q = h
		r = w
		s = 5
		goto a
	}
	goto aw
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = base.B2i32(33554432 <= uint32(a8))
	if 33554432 <= uint32(a8) {
		bj = a9
		bk = f
		bl = v
		bm = e
		bn = d
		bo = h
		bp = w
		goto S
	}
	bq = *(*int64)(unsafe.Add(a, uint32(f)+16))
	dq = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dq
	br = *(*int64)(unsafe.Add(a, uint32(f)+8))
	dr = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dr
	bs = *(*int64)(unsafe.Add(a, uint32(f)))
	ds = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ds
	*(*int64)(unsafe.Add(a, uint32(h))) = bs
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bq
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bq
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = br
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bs
	P = a9
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5771(m, c)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		j = c
		k = P
		l = f
		n = v
		o = e
		p = d
		q = h
		r = w
		s = 6
		goto a
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5771(m, e)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		j = c
		k = P
		l = f
		n = v
		o = e
		p = d
		q = h
		r = w
		s = 7
		goto a
	}
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 44
	be = P
	bf = v
	bg = e
	bh = h
	bi = w
	goto G
E:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = ay
	goto F
H:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
I:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		j = c
		k = Q
		l = R
		n = S
		o = T
		p = d
		q = U
		r = V
		s = 8
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25185429)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		j = c
		k = az
		l = aA
		n = aB
		o = aC
		p = d
		q = aD
		r = aE
		s = 9
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn5140(m, H, 25185429)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		j = c
		k = W
		l = X
		n = Y
		o = H
		p = d
		q = Z
		r = aa
		s = 10
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dd = *(*int32)(unsafe.Add(a, _consts[6]))
	aF = dd
	goto U
V:
	m.StepsLeft = b - 1
	Fn5099(m, aF, 25231713, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		j = aF
		k = bj
		l = bk
		n = bl
		o = bm
		p = bn
		q = bo
		r = bp
		s = 11
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9648(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bx, by, bz, bA, bB, e, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, c, j, ay, Q, az, ak, F, R, S, I, J, bN, bO, bP int32
	var bQ, bR, bS, bT, o, bU, bV, T, U, k, bW, aA, aB, aC, al, am int32
	var bX, aD, bY, bZ, an, b0, r, ao, b1, K, b2, b3, aE, b4, d, b5 int32
	var b6, b7, aF, aG, aH, b8, b9, aI, aJ, V, i, l, L, s, ca, cb int32
	var cc, W, n, p, cd, ce, cf, f, cg, aK, ch, ci, X, cj, aL, ap int32
	var aq, ck, cl, aM, cm, Y, ar, Z, G, cn, co, aN, aO, aa, ab, cp int32
	var aP, cq, cr, cs, aQ, ac, ct, aR, aS, aT, cu, cv, ad, aU, aV, aW int32
	var aX, aY, cw, aZ, a0, a1, a2, a3, H, cx, a4, cy, ae, t, cz, cA int32
	var a5, a6, af, ag, cB, a7, cC, cD, cE, a8, N, cF, a9, ba, bb, cG int32
	var cH, as, bc, bd, be, cI, cJ, bf, at, O, cK, bg, au, ah, cL, bh int32
	var cM, cN, cO, cP, cQ, bi, cR, cS, q, ai, cT, cU, cV, cW, cX, cY int32
	var cZ, P, c0, av, c1, c2, bj, bk, bl, aw, c3, bm, c4, c5, c6, bn int32
	var c7, c8, c9, da, db, dc, dd, aj, de, df, dg, dh, di, dj, bo, dk int32
	var dl, dm, dn, do, dp, bp, bq, br, bs, bt, bu, bv, bw, dq, dr, ax int32
	var ds, dt, du, u, v, w, x, y, z, A, B, C, D, E, dv, dw int32
	var dx, dy, dz, dA, g, dB, dC, dD int32
	_ = c6
	h = 0
	bx = m.G1
	if bx == 2 {
		goto l
	}
	c = l0
	j = l1
	ay = h
	Q = h
	az = h
	ak = h
	F = h
	R = h
	S = h
	I = h
	J = h
m:
	bN = m.G1
	if bN == 2 {
		goto n
	}
	o = h
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	U = ay
	k = az
q:
	bW = m.G1
	if bW == 0 {
		goto r
	}
	am = U
s:
	bX = m.G1
	aD = 0
	if base.B2i32(bX == aD)|base.B2i32(o == aD) != 0 {
		goto t
	}
	an = j
u:
	b0 = m.G1
	if b0 == 0 {
		goto v
	}
w:
	r = an
	ao = am
x:
	b1 = m.G1
	if b1 != 0 {
		goto y
	}
	K = c + 16
z:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(o == 1) != 0 {
		goto A
	}
	d = R
B:
	b5 = m.G1
	if b5 == 0 {
		goto C
	}
	V = r
	i = ao
	l = Q
	L = K
	s = S
D:
	ca = m.G1
	if ca == 0 {
		goto E
	}
	W = V
	n = I
	p = J
F:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(o == 2) != 0 {
		goto G
	}
	f = W
H:
	cg = m.G1
	if cg == 0 {
		goto I
	}
	Y = i
	ar = l
	Z = L
	G = F
J:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	aa = Y
	ab = ar
L:
	cp = m.G1
	if ab != 0 {
		goto M
	}
	aP = 1
N:
	if aP != 0 {
		goto O
	}
	ac = aa
P:
	ct = m.G1
	if ct == 0 {
		goto Q
	}
	aV = ac
	aW = ab
R:
	aX = aV
	aY = aW
S:
	cw = m.G1
	if cw != 0 {
		goto T
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = aZ
	a1 = aZ & 3145728
U:
	a2 = a0
	a3 = aX
	H = a1
V:
	cx = m.G1
	if cx == 0 {
		goto W
	}
	ae = a2
	t = a3
X:
	cz = m.G1
	if cz == 0 {
		goto Y
	}
	af = ae
	ag = Z
Z:
	cB = m.G1
	if af != 0 {
		goto aa
	}
	a7 = 1
ab:
	if a7 != 0 {
		goto ac
	}
	N = ag
ad:
	cF = m.G1
	if cF == 0 {
		goto ae
	}
	bc = af
af:
	bd = bc
	be = N
ag:
	cI = m.G1
	if cI != 0 {
		goto ah
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	bf = cJ & 3145728
ai:
	at = be
	O = bf
aj:
	cK = m.G1
	if cK == 0 {
		goto ak
	}
	ah = O
al:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(o == 5) != 0 {
		goto am
	}
an:
	do = m.G1
	if do == 0 {
		goto ao
	}
	bp = ah
	bq = f
	br = t
	bs = H
	bt = at
	bu = G
	bv = n
	bw = p
ap:
	dq = m.G1
	if dq == 0 {
		goto aq
	}
	ax = bp
ar:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(o == 6) != 0 {
		goto as
	}
at:
	du = m.G1
	if du == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 44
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
	bK = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bC
	j = bM
	ay = bD
	Q = bE
	az = bF
	ak = bG
	F = bH
	R = bI
	S = bJ
	I = bK
	J = bL
	goto m
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = E
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = D
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 44
	m.StepsLeft = b
	return 0
n:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	o = bT
	goto o
p:
	bV = m.G0
	T = bV - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = c
	U = base.B2i32(j == 0)
	k = T
	goto q
r:
	if U != 0 {
		al = U
		goto d
	}
	aA = j & 3
	if aA != 0 {
		al = aA
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = base.B2i32(aB&31 == 5)
	if aB&31 == 5 {
		r = j
		ao = aC
		goto x
	}
	al = aC
d:
	am = al
	goto s
t:
	m.StepsLeft = b - 1
	bY = Fn7699(m, j, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		u = c
		v = j
		w = am
		x = Q
		y = ak
		z = F
		A = R
		B = S
		C = I
		D = J
		E = 0
		goto a
	}
	an = bY
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = an
	goto w
y:
	K = ak
	goto z
A:
	m.StepsLeft = b - 1
	b3 = Fn4659(m, c, r)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b4 = m.G1
	if b4 == aE {
		u = c
		v = r
		w = ao
		x = Q
		y = K
		z = F
		A = R
		B = S
		C = I
		D = J
		E = aE
		goto a
	}
	d = b3
	goto B
C:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b6&32 != 0 {
		goto av
	}
	aF = K
aw:
	aG = r + 16
	aH = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if b8&32 != 0 {
		goto ax
	}
	aI = aG
ay:
	aJ = *(*int32)(unsafe.Add(a, uint32(r+12)))
	V = base.B2i32(aJ^2147483647 < aH)
	i = aJ
	l = aH
	L = aF
	s = aI
	goto D
av:
	b7 = *(*int32)(unsafe.Add(a, uint32(K)))
	aF = b7
	goto aw
ax:
	b9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = b9
	goto ay
E:
	if V != 0 {
		bp = c
		bq = V
		br = i
		bs = l
		bt = L
		bu = F
		bv = I
		bw = J
		goto ap
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cc = *(*int32)(unsafe.Add(a, _consts[8]))
	W = cc
	n = cb
	p = i + l
	goto F
G:
	m.StepsLeft = b - 1
	ce = Fn9554(m, W, 0, p, d)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		u = c
		v = W
		w = i
		x = l
		y = L
		z = F
		A = d
		B = s
		C = n
		D = p
		E = 2
		goto a
	}
	f = ce
	goto H
I:
	aK = f + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ch&32 != 0 {
		goto az
	}
	X = aK
aA:
	if l == 0 {
		goto e
	}
	if l == 0 {
		goto e
	}
	base.MemoryCopy(m, X, L, l)
e:
	cj = base.B2i32(i == 0)
	if i == 0 {
		ap = cj
		goto f
	}
	aL = base.B2i32(i == 0)
	if i == 0 {
		ap = aL
		goto f
	}
	base.MemoryCopy(m, l+X, s, i)
	ap = aL
f:
	aq = X + p
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ck)
	if n < 2 {
		goto g
	}
	if n == 0 {
		goto g
	}
	base.MemoryFill(m, aq, int32(0), n)
g:
	if d == 0 {
		goto aB
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d+68)))
	aM = cl & 16777215
aC:
	cm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Y = cm
	ar = aq
	Z = ap
	G = aM
	goto J
az:
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	X = ci
	goto aA
aB:
	aM = 0
	goto aC
K:
	if Y != 0 {
		aX = Y
		aY = ar
		goto S
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = 127
	aO = int32(uint32(co)>>22) & aN
	aa = aO
	ab = base.B2i32(aO != aN)
	goto L
M:
	aP = cp
	goto N
O:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(o == 3) != 0 {
		goto aD
	}
	aQ = aa
aE:
	ac = aQ
	goto P
aD:
	m.StepsLeft = b - 1
	cr = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		u = c
		v = f
		w = aa
		x = ab
		y = Z
		z = G
		A = d
		B = s
		C = n
		D = p
		E = 3
		goto a
	}
	aQ = cr
	goto aE
Q:
	aR = 1048576
	aS = 0
	if ac < aS {
		ad = aS
		goto h
	}
	aT = ac & 16777215
	cu = *(*int32)(unsafe.Add(a, _consts[64]))
	if cu <= aT {
		ad = 0
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aT<<4)+uint32(_consts[65])))
	ad = cv
h:
	aU = base.B2i32(ad != d)
	if ad != d {
		a2 = c
		a3 = aU
		H = aR
		goto V
	}
	aV = aU
	aW = aR
	goto R
T:
	a0 = c
	a1 = aY
	goto U
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	ae = cy
	t = a4
	goto X
Y:
	if ae != 0 {
		bd = ae
		be = Z
		goto ag
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	a5 = 127
	a6 = int32(uint32(cA)>>22) & a5
	af = base.B2i32(a6 != a5)
	ag = a6
	goto Z
aa:
	a7 = cB
	goto ab
ac:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(o == 4) != 0 {
		goto aF
	}
	a8 = ag
aG:
	N = a8
	goto ad
aF:
	m.StepsLeft = b - 1
	cD = Fn4623(m, t)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		u = af
		v = f
		w = t
		x = H
		y = ag
		z = G
		A = d
		B = s
		C = n
		D = p
		E = 4
		goto a
	}
	a8 = cD
	goto aG
ae:
	a9 = 1048576
	ba = 0
	if N < ba {
		as = ba
		goto i
	}
	bb = N & 16777215
	cG = *(*int32)(unsafe.Add(a, _consts[64]))
	if cG <= bb {
		as = 0
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bb<<4)+uint32(_consts[65])))
	as = cH
i:
	if as != d {
		at = N
		O = a9
		goto aj
	}
	bc = a9
	goto af
ah:
	bf = bd
	goto ai
ak:
	if H == 1048576 {
		au = O
		goto j
	}
	if H != 2097152 {
		goto aH
	}
	if O == 1048576 {
		goto aI
	}
	bg = O
aJ:
	au = bg
j:
	ah = au
	goto al
aH:
	au = 0
	goto j
aI:
	bg = 2097152
	goto aJ
am:
	bh = 0
	cM = m.G1
	if cM == 2 {
		goto aK
	}
	q = f
	ai = G
aL:
	cT = m.G1
	if cT == 2 {
		goto aM
	}
	P = bh
aN:
	c0 = m.G1
	if c0 != 0 {
		goto aO
	}
	av = base.B2i32(q == 0)
aP:
	c1 = m.G1
	c2 = m.G1
	if c2 != 0 {
		goto aQ
	}
	if av != 0 {
		goto c
	}
	if q&3 != 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if bj&2048 != 0 {
		goto c
	}
	bk = base.B2i32(bj&16415 != 16389)
aR:
	if bk != 0 {
		goto aS
	}
	bl = 1
aT:
	aw = 0
	c3 = m.G1
	if base.B2i32(c3 == aw)|base.B2i32(P == aw) != 0 {
		goto aU
	}
	bm = aw
aV:
	if bm != 0 {
		goto aW
	}
aX:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(P == 1) != 0 {
		goto aY
	}
aZ:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(P == 2) != 0 {
		goto a0
	}
a1:
	da = m.G1
	if da == 0 {
		goto k
	}
c:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(P == 3) != 0 {
		goto a2
	}
a3:
	dd = m.G1
	if dd == 0 {
		goto a4
	}
k:
	dn = m.G1
	if dn == 1 {
		u = ah
		v = f
		w = t
		x = H
		y = at
		z = G
		A = d
		B = s
		C = n
		D = p
		E = 5
		goto a
	}
	goto an
aK:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(bi)))
	cS = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	q = cR
	ai = cS
	goto aL
b:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aj
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = q
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = ai
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	goto k
aM:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	P = cZ
	goto aN
aO:
	av = bh
	goto aP
aQ:
	bk = av
	goto aR
aS:
	bl = c1
	goto aT
aU:
	bm = bl
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn9598(m, q)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aj = 0
		goto b
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	c6 = Fn4648(m, ai)
	a = m.M
	b = m.StepsLeft
	bn = 1
	c7 = m.G1
	if c7 == bn {
		aj = bn
		goto b
	}
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn4655(m, q, ai)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aj = 2
		goto b
	}
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5243(m, q)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		aj = 3
		goto b
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dp&-3145729 | ah
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 8
	m.G0 = k + 16
	m.StepsLeft = b
	return f
aq:
	dr = *(*int32)(unsafe.Add(a, _consts[13]))
	ax = dr
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5099(m, ax, 25252996, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		u = ax
		v = bq
		w = br
		x = bs
		y = bt
		z = bu
		A = d
		B = s
		C = bv
		D = bw
		E = 6
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bv, bw, bx, by, bz, f, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, d, c, h, H, aK, am, I, an, J, K, L, aL int32
	var D, bN, bO, bP, bQ, bR, bS, bT, n, bU, aM, aN, ao, N, bV, aO int32
	var bW, bX, e, bY, aP, V, W, bZ, aQ, aR, X, Y, b0, aS, b1, b2 int32
	var aT, b3, aU, Z, b4, aV, aW, aX, b5, b6, ap, b7, b8, b9, aY, aa int32
	var ab, ac, ca, cb, cc, aq, cd, ce, aZ, a0, ar, as, a1, cf, at, cg int32
	var a2, ch, ci, au, a3, av, cj, a4, a5, a6, i, F, o, j, q, k int32
	var ck, cl, cm, cn, E, co, cp, cq, cr, aw, cs, ax, ct, a7, a8, ay int32
	var az, cu, cv, cw, a9, O, P, cx, aA, ba, ad, cy, aB, ae, G, cz int32
	var af, cA, ag, cB, cC, cD, bb, bc, Q, cE, bd, ah, aC, be, bf, bg int32
	var bh, bi, aD, cF, bj, bk, bl, ai, aE, bm, bn, cG, bo, aj, cH, bp int32
	var bq, br, aF, R, ak, S, aG, bs, cI, T, cJ, cK, cL, U, cM, aH int32
	var aI, al, cN, bt, cO, aJ, cP, bu, p, cQ, r, s, t, u, v, w int32
	var x, y, z, A, B, C, cR, cS, cT, cU, cV, cW, g, cX, cY, cZ int32
	l = 0
	bv = m.G1
	if bv == 2 {
		goto e
	}
	d = l0
	c = l1
	h = l2
	H = l3
	aK = l
	am = l
	I = l
	an = l
	J = l
	K = l
	L = l
	aL = l
	D = l
f:
	bN = m.G1
	if bN == 2 {
		goto g
	}
	n = l
h:
	bU = m.G1
	if bU == 0 {
		goto i
	}
	ao = aK
	N = aL
j:
	bV = m.G1
	aO = 0
	if base.B2i32(bV == aO)|base.B2i32(n == aO) != 0 {
		goto k
	}
	e = an
l:
	bY = m.G1
	if bY == 0 {
		goto m
	}
	V = ao
	W = am
n:
	bZ = m.G1
	if bZ == 0 {
		goto o
	}
	X = V
	Y = W
p:
	b0 = m.G1
	if X != 0 {
		goto q
	}
	aS = 1
r:
	if aS != 0 {
		goto s
	}
	Z = Y
t:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	aa = X
	ab = Z
	ac = I
v:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	aq = aa
x:
	cd = m.G1
	if cd == 0 {
		goto y
	}
	a0 = ab
z:
	ar = aq
	as = a0
	a1 = ac
A:
	cf = m.G1
	if cf != 0 {
		goto B
	}
	at = base.B2i32(ar != 3145728)
C:
	cg = m.G1
	if cg == 0 {
		goto D
	}
	i = at
	F = as
	o = a1
	j = J
	q = K
	k = L
E:
	ck = m.G1
	if ck|h == 0 {
		goto F
	}
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(n == 3) != 0 {
		goto G
	}
	E = D
H:
	co = m.G1
	if co == 0 {
		goto I
	}
J:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(n == 4) != 0 {
		goto K
	}
	aw = d
L:
	cs = m.G1
	if cs == 0 {
		ay = aw
		az = F
		goto M
	}
	ax = aw
c:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	a7 = ax
	a8 = F
O:
	ay = a7
	az = a8
M:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(n == 5) != 0 {
		goto P
	}
	a9 = az
Q:
	O = ay
	P = a9
R:
	cx = m.G1
	if cx == 0 {
		goto S
	}
	aB = O
	ae = c
	G = h
T:
	cz = m.G1
	if cz == 0 {
		goto U
	}
	af = aB
V:
	cA = m.G1
	if cA == 0 {
		goto W
	}
	ag = af
X:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(n == 6) != 0 {
		goto Y
	}
	bb = ae
Z:
	bc = ag
	Q = bb
aa:
	cE = m.G1
	if cE == 0 {
		goto ab
	}
	be = bc
	bf = Q
	bg = G
ac:
	bh = be
	bi = bf
	aD = bg
ad:
	cF = m.G1
	if cF != 0 {
		goto ae
	}
	bj = aD + i
af:
	bk = bh
	bl = bi
	ai = aD
	aE = bj
	bm = P
	bn = E
ag:
	cG = m.G1
	if cG == 0 {
		goto ah
	}
	bp = bk
	bq = bl
	br = bm
ai:
	aF = bp
	R = bq
	ak = ai
	S = aE
	aG = br
	bs = o
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = m.G1
	if cI != 0 {
		goto ak
	}
	T = R + S
al:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(n == 7) != 0 {
		goto am
	}
	U = aF
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	bt = R
ap:
	cO = m.G1
	if cO == 0 {
		goto aq
	}
	aJ = bt
ar:
	cP = m.G1
	if cP != 0 {
		goto as
	}
	bu = aJ + ak
at:
	p = bu
a:
	cQ = m.G1
	if cQ == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 52
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bA
	c = bM
	h = bB
	H = bC
	aK = bD
	am = bE
	I = bF
	an = bG
	J = bH
	K = bI
	L = bJ
	aL = bK
	D = bL
	goto f
b:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = C
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = B
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 52
	m.StepsLeft = b
	return 0
g:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	n = bT
	goto h
i:
	aM = m.G0
	aN = aM - 16
	m.G0 = aN
	ao = aM
	N = aN
	goto j
k:
	m.StepsLeft = b - 1
	bW = Fn4661(m, d, c)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		r = d
		s = c
		t = h
		u = ao
		v = am
		w = I
		x = an
		y = J
		z = K
		A = L
		B = D
		C = 0
		goto b
	}
	e = bW
	goto l
m:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aP & 3145728
	W = aP
	goto n
o:
	if V != 0 {
		ar = V
		as = W
		a1 = I
		goto A
	}
	aQ = 127
	aR = int32(uint32(W)>>22) & aQ
	X = base.B2i32(aR != aQ)
	Y = aR
	goto p
q:
	aS = b0
	goto r
s:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(n == 1) != 0 {
		goto av
	}
	aU = Y
aw:
	Z = aU
	goto t
av:
	m.StepsLeft = b - 1
	b2 = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	aT = 1
	b3 = m.G1
	if b3 == aT {
		r = d
		s = c
		t = h
		u = X
		v = Y
		w = I
		x = e
		y = J
		z = K
		A = L
		B = D
		C = aT
		goto b
	}
	aU = b2
	goto aw
u:
	aV = c + 16
	aW = 0
	if Z < aW {
		ap = aW
		goto d
	}
	aX = Z & 16777215
	b5 = *(*int32)(unsafe.Add(a, _consts[64]))
	if b5 <= aX {
		ap = 0
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aX<<4)+uint32(_consts[65])))
	ap = b6
d:
	b7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b8&32 != 0 {
		goto ax
	}
	aY = aV
ay:
	aa = aY
	ab = ap
	ac = b7
	goto v
ax:
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	aY = b9
	goto ay
w:
	m.StepsLeft = b - 1
	cb = Fn9573(m, aa, ac, ab)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		r = d
		s = c
		t = h
		u = aa
		v = ab
		w = ac
		x = e
		y = J
		z = K
		A = L
		B = D
		C = 2
		goto b
	}
	aq = cb
	goto x
y:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = aq | ce&-3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	a0 = aZ
	goto z
B:
	at = ar
	goto C
D:
	if at == 0 {
		goto az
	}
	a2 = d + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ch&32 != 0 {
		goto aA
	}
	au = a2
aB:
	a3 = c + 16
	av = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if as&8192 != 0 {
		goto aC
	}
	a4 = a3
aD:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a6 = base.B2i32(a5 <= av)
	if a6 == 0 {
		goto aE
	}
	i = au
	F = a6
	o = av
	j = au + av
	q = a4
	k = a5
	goto E
az:
	p = -1
	goto a
aA:
	ci = *(*int32)(unsafe.Add(a, uint32(a2)))
	au = ci
	goto aB
aC:
	cj = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cj
	goto aD
aE:
	p = -1
	goto a
F:
	bk = d
	bl = c
	ai = 0
	aE = i
	bm = F
	bn = D
	goto ag
G:
	m.StepsLeft = b - 1
	cm = Fn9645(m, d)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		r = d
		s = c
		t = h
		u = i
		v = F
		w = o
		x = e
		y = j
		z = q
		A = k
		B = D
		C = 3
		goto b
	}
	E = cm
	goto H
I:
	if H != 0 {
		ax = d
		goto c
	}
	if E != 0 {
		ax = d
		goto c
	}
	goto J
K:
	m.StepsLeft = b - 1
	cq = Fn9644(m, d, e)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		r = d
		s = c
		t = h
		u = i
		v = F
		w = o
		x = e
		y = j
		z = q
		A = k
		B = E
		C = 4
		goto b
	}
	aw = cq
	goto L
N:
	if H != 0 {
		O = o
		P = k
		goto R
	}
	a7 = o
	a8 = k
	goto O
P:
	m.StepsLeft = b - 1
	cv = Fn9644(m, c, e)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		r = ay
		s = c
		t = h
		u = i
		v = az
		w = o
		x = e
		y = j
		z = q
		A = k
		B = E
		C = 5
		goto b
	}
	a9 = cv
	goto Q
S:
	aA = -1
	if h < 0 {
		goto aF
	}
	ad = h
aG:
	cy = base.B2i32(O-ad < P)
	if O-ad < P {
		p = aA
		goto a
	}
	aB = cy
	ae = aA
	G = ad
	goto T
aF:
	ba = O + h
	if ba < 0 {
		p = aA
		goto a
	}
	ad = ba
	goto aG
U:
	if H != 0 {
		bh = aB
		bi = ae
		aD = G
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = G
	af = base.B2i32(E == 0)
	goto V
W:
	if af == 0 {
		bc = af
		Q = G + i
		goto aa
	}
	ag = N + 12
	goto X
Y:
	m.StepsLeft = b - 1
	cC = Fn9668(m, i, j, ag, e)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		r = ag
		s = ae
		t = G
		u = i
		v = P
		w = o
		x = e
		y = j
		z = q
		A = k
		B = E
		C = 6
		goto b
	}
	bb = cC
	goto Z
ab:
	if uint32(j) < uint32(Q) {
		goto aH
	}
	bd = Q
aI:
	if Q != 0 {
		goto aJ
	}
	ah = 0
aK:
	if ah != 0 {
		goto aL
	}
	aC = j
aM:
	be = aC
	bf = ah
	bg = aC - i
	goto ac
aH:
	bd = j
	goto aI
aJ:
	ah = bd
	goto aK
aL:
	aC = ah
	goto aM
ae:
	bj = i
	goto af
ah:
	if k == 0 {
		goto aN
	}
	bo = o - ai
	m.StepsLeft = b - 1
	aj = Fn8787(m, q, k, aE, bo, e)
	a = m.M
	b = m.StepsLeft
	cH = base.B2i32(aj < 0)
	if aj < 0 {
		p = aj
		goto a
	}
	bp = cH
	bq = aj
	br = bo
	goto ai
aN:
	p = ai
	goto a
ak:
	T = bs
	goto al
am:
	m.StepsLeft = b - 1
	cK = Fn8990(m, e, S, T, j)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		r = aF
		s = R
		t = ak
		u = S
		v = aG
		w = T
		x = e
		y = j
		z = q
		A = k
		B = bn
		C = 7
		goto b
	}
	U = cK
	goto an
ao:
	if U == T {
		aJ = R
		goto ar
	}
	aH = U - S
	aI = aG - aH
	if !(0 < aI) {
		bt = aH
		goto ap
	}
	m.StepsLeft = b - 1
	al = Fn8787(m, q, k, U, aI, e)
	a = m.M
	b = m.StepsLeft
	cN = base.B2i32(al < 0)
	if al < 0 {
		p = al
		goto a
	}
	aF = cN
	R = al
	ak = aH + ak
	S = U
	aG = aI
	bs = T
	goto aj
aq:
	p = -1
	goto a
as:
	bu = aJ
	goto at
au:
	m.G0 = N + 16
	m.StepsLeft = b
	return p
}
func Fn9767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c7, c8, c9, da, db, E, dc, dd, de, df, dg, dh, di, s, B int32
	var z, bB, aQ, bC, aR, dj, dk, dl, dm, dn, do, dp, f, dq, dr, bD int32
	var ag, A, ds, ah, aS, dt, bE, ai, e, X, t, du, dv, bF, dw, dx int32
	var bG, C, dy, aT, bH, F, aj, dz, dA, Y, ak, dB, bI, bJ, bK, al int32
	var am, an, ao, dC, bL, ap, dD, dE, dF, dG, dH, aq, dI, dJ, dK, dL int32
	var aU, bM, bN, bO, dM, dN, dO, dP, dQ, dR, dS, bP, dT, dU, aV, Z int32
	var dV, G, dW, dX, dY, dZ, d0, d1, bQ, d2, d3, aW, d4, bR, d5, aX int32
	var d6, ar, aY, aZ, a0, d7, bS, bT, d8, d9, ea, eb, ec, ed, ee, ef int32
	var as, eg, eh, ei, bU, ej, ek, aa, at, au, av, aw, ax, el, bV, em int32
	var en, eo, ep, eq, a1, er, es, et, ay, a2, a3, eu, ev, ew, ex, ey int32
	var ez, eA, a4, eB, bW, eC, eD, a5, eE, bX, eF, eG, bY, bZ, eH, eI int32
	var eJ, eK, eL, eM, a6, eN, eO, eP, eQ, eR, ab, H, d, T, c, I int32
	var eS, eT, eU, az, eV, b0, eW, eX, b1, eY, aA, D, eZ, b2, e0, e1 int32
	var e2, e3, e4, b3, e5, e6, aB, b4, e7, a7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, b5, fg, fh, a8, fi, b6, fj, fk, a9, fl, fm, fn, fo, fp int32
	var fq, b7, fr, fs, ft, b8, fu, ac, fv, aC, J, fw, fx, fy, aD, fz int32
	var b9, fA, ca, cb, cc, g, q, h, fB, aE, fC, cd, ce, cf, ba, fD int32
	var cg, fE, fF, fG, fH, fI, aF, fJ, fK, fL, fM, aG, bb, bc, bd, fN int32
	var fO, fP, fQ, fR, fS, fT, fU, ch, ci, cj, fV, fW, ck, fX, fY, fZ int32
	var f0, f1, f2, f3, aH, f4, f5, f6, cl, f7, be, f8, cm, cn, f9, U int32
	var ga, K, gb, gc, gd, ge, co, gf, gg, bf, gh, cp, gi, bg, gj, gk int32
	var cq, V, gl, gm, cr, gn, gp, cs, ct, bh, gq, gr, ad, gs, gt, cu int32
	var bi, cv, cw, cx, cy, aI, aJ, gu, bj, gv, gw, gx, gy, gz, bk, gA int32
	var gB, gC, ae, cz, cA, gD, gE, gF, gG, gH, gI, gJ, cB, gK, cC, gL int32
	var aK, aL, gM, cD, bl, gN, gO, L, gP, bm, cE, gQ, cF, cG, gR, gS int32
	var gT, gU, gV, gW, bn, gX, gY, gZ, cH, g0, bo, g1, aM, N, g2, cI int32
	var aN, O, g3, cJ, cK, cL, bp, bq, g4, g5, g6, br, g7, bs, P, g8 int32
	var cM, g9, ha, Q, hb, cN, cO, cP, cQ, cR, bt, hc, bu, hd, he, hf int32
	var hg, hh, bv, hi, hj, hk, af, cS, cT, hl, hm, hn, ho, hp, hq, hr int32
	var cU, hs, cV, ht, aO, aP, hu, cW, bw, hv, hw, R, hx, bx, cX, hy int32
	var cY, cZ, hz, hA, hB, hC, hD, hE, by, hF, hG, hH, c0, hI, c1, u int32
	var v, r, w, x, y, hJ, c2, c3, c4, c5, bz, c6, hK, hL, bA, hM int32
	var hN, hO, i, j, k, l, n, o, p, hP, hQ, hR, hS, hT, hU, S int32
	var hV, hW, hX int32
	W = 0
	c7 = m.G1
	if c7 == 2 {
		goto s
	}
	s = l0
	B = l1
	z = l2
	bB = W
	aQ = W
	bC = W
	aR = W
t:
	dj = m.G1
	if dj == 2 {
		goto u
	}
	f = W
v:
	dq = m.G1
	if dq == 0 {
		goto w
	}
	ag = bB
	A = bC
x:
	ds = m.G1
	if ds == 0 {
		goto y
	}
	ai = s
	e = ag
	X = aQ
	t = aR
z:
	du = m.G1
	if du|ai == 0 {
		C = X >> 1
		goto A
	}
	dv = m.G1
	bF = 0
	if base.B2i32(dv == bF)|base.B2i32(f == bF) != 0 {
		goto B
	}
	bG = X
C:
	C = bG
A:
	dy = m.G1
	if dy == 0 {
		goto D
	}
	al = ai
	am = B
	an = z
	ao = C
E:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
G:
	ek = m.G1
	if ek == 0 {
		u = al
		v = am
		r = an
		w = e
		x = ao
		y = t
		goto b
	}
	aa = al
	at = am
	au = an
	av = e
	aw = ao
	ax = t
h:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
I:
	eR = m.G1
	if eR == 0 {
		goto J
	}
	ab = aa
	H = at
	d = au
	T = av
	c = aw
	I = ax
c:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	az = ab
L:
	eV = m.G1
	if eV == 0 {
		goto M
	}
	aA = az
	D = T
N:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
	ac = I
P:
	fv = m.G1
	if fv == 0 {
		goto Q
	}
	aC = aA
	J = H
R:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
	aD = aC
T:
	fz = m.G1
	if fz == 0 {
		goto U
	}
	ca = aD
	cb = D
V:
	cc = ca
	g = J
	q = cb
	h = ac
W:
	fB = m.G1
	if fB != 0 {
		goto X
	}
	aE = base.B2i32(q == 0)
Y:
	fC = m.G1
	if fC == 0 {
		goto Z
	}
	ba = aE
aa:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(f == 6) != 0 {
		goto ab
	}
	be = ba
ac:
	f8 = m.G1
	if f8 == 0 {
		goto ad
	}
	aI = be
	aJ = d
ae:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
	bo = aJ
ag:
	g1 = m.G1
	if g1 == 0 {
		u = aI
		v = g
		r = bo
		w = q
		x = c
		y = h
		goto b
	}
	aM = aI
	N = bo
d:
	g2 = m.G1
	if g2 == 0 {
		goto ah
	}
	aN = aM
	O = q
ai:
	g3 = m.G1
	if g3 == 0 {
		goto aj
	}
	bq = aN
ak:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(f == 8) != 0 {
		goto al
	}
	br = O
am:
	g7 = m.G1
	if g7 == 0 {
		goto an
	}
ao:
	bs = bq
	P = br
ap:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(f == 9) != 0 {
		goto aq
	}
	Q = N
ar:
	hb = m.G1
	if hb == 0 {
		goto as
	}
	bt = bs
at:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(f == 10) != 0 {
		goto au
	}
	c1 = Q
av:
	u = bt
	v = g
	r = c1
	w = P
	x = c
	y = h
b:
	hJ = m.G1
	if hJ == 0 {
		goto aw
	}
	c2 = u
	c3 = v
	c4 = r
	c5 = w
	bz = x
	c6 = y
ax:
	hK = m.G1
	if hK == 0 {
		goto ay
	}
	bA = c2
az:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(f == 11) != 0 {
		goto aA
	}
aB:
	hO = m.G1
	if hO == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 28
	db = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(E)))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+8))
	de = *(*int32)(unsafe.Add(a, uint32(E)+12))
	df = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+24))
	di = *(*int32)(unsafe.Add(a, uint32(E)+4))
	s = dc
	B = di
	z = dd
	bB = de
	aQ = df
	bC = dg
	aR = dh
	goto t
a:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = p
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(S))) = i
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = o
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 28
	m.StepsLeft = b
	return 0
u:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	f = dp
	goto v
w:
	dr = m.G0
	bD = dr - 16
	m.G0 = bD
	ag = base.B2i32(s <= 0)
	A = bD
	goto x
y:
	if ag != 0 {
		aa = s
		at = B
		au = z
		av = ag
		aw = aQ
		ax = aR
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ah
	aS = base.B2i32(s == 1)
	if s == 1 {
		ab = s
		H = B
		d = z
		T = ah
		c = 0
		I = aS
		goto c
	}
	dt = base.B2i32(s != 2)
	if s != 2 {
		aa = s
		at = B
		au = z
		av = ah
		aw = dt
		ax = aS
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(B+4)))
	ai = base.B2i32(bE&1 == 0)
	e = ah
	X = bE
	t = aS
	goto z
B:
	m.StepsLeft = b - 1
	dw = Fn7484(m, X)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		i = ai
		j = B
		k = z
		l = e
		n = X
		o = t
		p = 0
		goto a
	}
	bG = dw
	goto C
D:
	aT = *(*int32)(unsafe.Add(a, uint32(z+12)))
	bH = 0
	F = base.B2i32(bH <= C)
	if F == bH {
		goto aD
	}
	dA = base.B2i32(C <= aT)
	if C <= aT {
		ab = dA
		H = F
		d = z
		T = e
		c = C
		I = t
		goto c
	}
	Y = C
aE:
	ak = 2
	dB = base.B2i32(e == 0)
	if e == 0 {
		u = dB
		v = F
		r = ak
		w = e
		x = Y
		y = t
		goto b
	}
	bI = e & 3
	if bI != 0 {
		u = bI
		v = F
		r = ak
		w = e
		x = Y
		y = t
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = base.B2i32(bJ&31 != 6)
	if bJ&31 != 6 {
		u = bK
		v = F
		r = ak
		w = e
		x = Y
		y = t
		goto b
	}
	al = bK
	am = F
	an = ak
	ao = Y
	goto E
aD:
	aj = aT + C
	dz = base.B2i32(aj < 0)
	if aj < 0 {
		Y = aj
		goto aE
	}
	ab = dz
	H = F
	d = z
	T = e
	c = aj
	I = t
	goto c
F:
	bL = 2
	ap = 0
	dD = m.G1
	if dD == bL {
		goto aF
	}
	aU = bL
	bM = ap
	bN = ap
	bO = ap
aG:
	dM = m.G1
	if dM == 2 {
		goto aH
	}
	bP = ap
aI:
	dT = m.G1
	if dT == 0 {
		goto aJ
	}
	aY = bM
	aZ = bN
	a0 = bO
aK:
	d7 = m.G1
	bS = 0
	if base.B2i32(d7 == bS)|base.B2i32(bP == bS) != 0 {
		goto aL
	}
aM:
	d9 = m.G1
	if d9 == 0 {
		goto aN
	}
i:
	bU = 1
	ej = m.G1
	if ej == bU {
		i = al
		j = am
		k = an
		l = e
		n = ao
		o = t
		p = bU
		goto a
	}
	goto G
aF:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(aq)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	aU = dI
	bM = dJ
	bN = dL
	bO = dK
	goto aG
aO:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aU
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aZ
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 16
	goto i
aH:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bP = dS
	goto aI
aJ:
	dU = m.G0
	aV = dU - 16
	m.G0 = aV
	Z = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = Z
	dV = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	G = dV
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = *(*int32)(unsafe.Add(a, uint32(G)))
	if dW != 0 {
		goto aQ
	}
aR:
	dY = *(*int32)(unsafe.Add(a, uint32(G+16)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if dZ&2147418113 == 1717960705 {
		goto aS
	}
	bQ = G + 28
	d2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	d3 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if uint32(bQ) < uint32(d2+d3<<2) {
		G = bQ
		goto aP
	}
	ar = 0
e:
	aY = ar
	aZ = Z
	a0 = aV
	goto aK
aT:
	aW = *(*int32)(unsafe.Add(a, uint32(G+16)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if d4&2 != 0 {
		ar = aW
		goto e
	}
	bR = aW
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bR-4)))
	aX = d5 & -4
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if d6&2 == 0 {
		bR = aX
		goto aU
	}
	ar = aX
	goto e
aQ:
	dX = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if dX != 0 {
		goto aT
	}
	goto aR
aS:
	d0 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+4)))
	ar = d1
	goto e
aL:
	bT = 1
	m.StepsLeft = b - 1
	Fn10956(m, aZ, aY, bT, aU)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == bT {
		goto aO
	}
	goto aM
aN:
	m.G0 = a0 + 16
	goto i
H:
	bV = 2
	em = m.G1
	if em == bV {
		goto aV
	}
	ay = aa
	a2 = 1
	a3 = bV
aW:
	eu = m.G1
	if eu == 2 {
		goto aX
	}
	a4 = 0
aY:
	eB = m.G1
	bW = 0
	if base.B2i32(eB == bW)|base.B2i32(a4 == bW) != 0 {
		goto aZ
	}
	a5 = ay
a0:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(a4 == 1) != 0 {
		goto a1
	}
a2:
	eG = m.G1
	if eG == 0 {
		goto a3
	}
a4:
	eQ = m.G1
	if eQ == 1 {
		i = aa
		j = at
		k = au
		l = av
		n = aw
		o = ax
		p = 2
		goto a
	}
	goto I
aV:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 12
	eq = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(a1)))
	es = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	ay = er
	a2 = es
	a3 = et
	goto aW
j:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bZ
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = bY
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a3
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 12
	goto a4
aX:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	a4 = eA
	goto aY
aZ:
	m.StepsLeft = b - 1
	eC = Fn10881(m, ay, a2, a3)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		bY = ay
		bZ = 0
		goto j
	}
	a5 = eC
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5273(m, a5)
	a = m.M
	b = m.StepsLeft
	bX = 1
	eF = m.G1
	if eF == bX {
		bY = a5
		bZ = bX
		goto j
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	eT = Fn9645(m, d)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		i = ab
		j = H
		k = d
		l = T
		n = c
		o = I
		p = 3
		goto a
	}
	az = eT
	goto L
M:
	if az != 0 {
		cc = az
		g = H
		q = T
		h = I
		goto W
	}
	b0 = d + 16
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eW&32 != 0 {
		goto a5
	}
	b1 = b0
a6:
	eY = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aA = eY
	D = b1
	goto N
a5:
	eX = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = eX
	goto a6
O:
	b2 = 0
	e0 = m.G1
	if e0 == 2 {
		goto a7
	}
	aB = d
	b4 = b2
a8:
	e7 = m.G1
	if e7 != 0 {
		goto a9
	}
	a7 = 0
ba:
	e8 = m.G1
	e9 = m.G1
	if e9 == 2 {
		goto bb
	}
	b5 = b2
bc:
	if base.B2i32(e8 == 0)|base.B2i32(b5 == 0) != 0 {
		goto bd
	}
	a8 = aB
be:
	fi = m.G1
	if fi == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fu = m.G1
	if fu == 1 {
		i = aA
		j = H
		k = d
		l = D
		n = c
		o = I
		p = 4
		goto a
	}
	ac = b8
	goto P
bg:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aB
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = a7
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 8
	b8 = 0
	goto k
a7:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 8
	e4 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	e6 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	aB = e5
	b4 = e6
	goto a8
a9:
	a7 = b4
	goto ba
bb:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	b5 = ff
	goto bc
bd:
	m.StepsLeft = b - 1
	fg = Fn4623(m, aB)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bg
	}
	a8 = fg
	goto be
bf:
	if a8 < 0 {
		a9 = a7
		goto l
	}
	b6 = a8 & 16777215
	fj = *(*int32)(unsafe.Add(a, _consts[64]))
	if fj <= b6 {
		a9 = 0
		goto l
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b6<<4)+uint32(_consts[65])))
	a9 = fk
l:
	b8 = a9
	goto k
Q:
	aC = aA + D
	J = D + c
	goto R
S:
	m.StepsLeft = b - 1
	fx = Fn8997(m, ac, D, J, aC)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		i = aC
		j = J
		k = d
		l = D
		n = c
		o = ac
		p = 5
		goto a
	}
	aD = fx
	goto T
U:
	b9 = base.B2i32(aD != J)
	if aD != J {
		c2 = b9
		c3 = J
		c4 = d
		c5 = D
		bz = c
		c6 = ac
		goto ax
	}
	fA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ca = b9
	cb = fA
	goto V
X:
	aE = cc
	goto Y
Z:
	if aE != 0 {
		aM = aE
		N = d
		goto d
	}
	cd = q & 3
	if cd != 0 {
		aM = cd
		N = d
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	cf = base.B2i32(ce&31 != 6)
	if ce&31 != 6 {
		aM = cf
		N = d
		goto d
	}
	ba = cf
	goto aa
ab:
	cg = 0
	fE = m.G1
	if fE == 2 {
		goto bh
	}
	aG = q
	bb = d
	bc = c
	bd = cg
bi:
	fN = m.G1
	fO = m.G1
	if fO == 2 {
		goto bj
	}
	ch = cg
bk:
	if base.B2i32(fN == 0)|base.B2i32(ch == 0) != 0 {
		goto bl
	}
	ck = aG
bm:
	fX = m.G1
	if fX == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f7 = m.G1
	if f7 == 1 {
		i = ba
		j = g
		k = d
		l = q
		n = c
		o = h
		p = 6
		goto a
	}
	be = cl
	goto ac
bh:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 16
	fI = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	fK = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = fJ
	bb = fK
	bc = fL
	bd = fM
	goto bi
bo:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = cj
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bd
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 16
	cl = 0
	goto m
bj:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ch = fU
	goto bk
bl:
	ci = 1
	cj = 0
	m.StepsLeft = b - 1
	fV = Fn8822(m, aG, bb, bc, bd, ci, cj)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == ci {
		goto bo
	}
	ck = fV
	goto bm
bn:
	cl = ck
	goto m
ad:
	cm = 0
	cn = base.B2i32(cm <= be)
	if cn == cm {
		goto bp
	}
	f9 = m.G0
	U = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(f9-16)+12)) = U
	ga = *(*int32)(unsafe.Add(a, uint32(U+8)))
	K = ga
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = *(*int32)(unsafe.Add(a, uint32(K)))
	if gb != 0 {
		goto br
	}
bs:
	gd = *(*int32)(unsafe.Add(a, uint32(K+16)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	if ge&2147418113 == 1717960705 {
		goto bt
	}
	co = K + 28
	gf = *(*int32)(unsafe.Add(a, uint32(U)))
	gg = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if uint32(co) < uint32(gf+gg<<2) {
		K = co
		goto bq
	}
f:
	cs = U + 68
bu:
	ct = 2
	bh = *(*int32)(unsafe.Add(a, uint32(cs)))
	if bh == 0 {
		ad = ct
		goto n
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bh)))
	if gq&126976 != 8192 {
		ad = ct
		goto n
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	ad = gr
n:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if gs&32 != 0 {
		goto bv
	}
	cu = ad + 36
bw:
	bi = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = 0
	cw = base.B2i32(bi+1073741824 < cv)
	if cw == cv {
		goto bx
	}
	aI = cw
	aJ = bi
	goto ae
bp:
	u = cn
	v = g
	r = 2
	w = q
	x = c
	y = h
	goto b
o:
	cs = V - 8
	goto bu
g:
	gl = *(*int32)(unsafe.Add(a, uint32(U - -64)))
	if gl == V {
		goto f
	}
	gm = *(*int32)(unsafe.Add(a, uint32(V)))
	cr = 5
	if gm&cr != cr {
		goto o
	}
	gn = *(*int32)(unsafe.Add(a, uint32(V+4)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+1)))
	if gp&1 == 0 {
		goto o
	}
	goto f
bt:
	gk = *(*int32)(unsafe.Add(a, uint32(K+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(gk+4)))
	if cq == 0 {
		goto f
	}
	V = cq
	goto g
by:
	bf = *(*int32)(unsafe.Add(a, uint32(K+16)))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if gh&2 != 0 {
		V = bf
		goto g
	}
	cp = bf
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cp-4)))
	bg = gi & -4
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if gj&2 == 0 {
		cp = bg
		goto bz
	}
	V = bg
	goto g
br:
	gc = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if gc != 0 {
		goto by
	}
	goto bs
bv:
	gt = *(*int32)(unsafe.Add(a, uint32(ad+44)))
	cu = gt
	goto bw
bx:
	cx = 1
	cy = bi << (uint(cx) % 32)
	u = cy
	v = g
	r = cy | cx
	w = q
	x = c
	y = h
	goto b
af:
	bj = 0
	gv = m.G1
	if gv == 2 {
		goto bA
	}
	ae = aJ
	cz = bj
	cA = bj
bB:
	gD = m.G1
	if gD == 2 {
		goto bC
	}
	cB = bj
bD:
	gK = m.G1
	if gK == 0 {
		goto bE
	}
	aK = cz
	aL = cA
bF:
	gM = m.G1
	cD = 0
	if base.B2i32(gM == cD)|base.B2i32(cB == cD) != 0 {
		goto bG
	}
	L = aK
bH:
	gP = m.G1
	if gP == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g0 = m.G1
	if g0 == 1 {
		i = aI
		j = g
		k = aJ
		l = q
		n = c
		o = h
		p = 7
		goto a
	}
	bo = cH
	goto ag
bA:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 12
	gz = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(bk)))
	gB = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	ae = gA
	cz = gB
	cA = gC
	goto bB
bJ:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = 0
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ae
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = aL
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 12
	cH = 0
	goto p
bC:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	cB = gJ
	goto bD
bE:
	cC = ae >> 31
	gL = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = gL
	aL = cC ^ ae - cC
	goto bF
bG:
	bl = 1
	m.StepsLeft = b - 1
	gN = Fn4236(m, aK, bl, bl)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == bl {
		goto bJ
	}
	L = gN
	goto bH
bI:
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if bm&16384 != 0 {
		goto bK
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(L+16)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = aL
	cF = bm
	cG = 1
bL:
	*(*int32)(unsafe.Add(a, uint32(L+12))) = cG
	if ae < 0 {
		goto bM
	}
bN:
	cH = L
	goto p
bK:
	cE = bm&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(L))) = cE
	cF = cE
	cG = aL
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(L))) = cF & -8193
	goto bN
ah:
	cI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aN = base.B2i32(cI == 0)
	O = cI
	goto ai
aj:
	if aN != 0 {
		bp = aN
		goto q
	}
	cJ = O & 3
	if cJ != 0 {
		bp = cJ
		goto q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	cL = base.B2i32(cK&31 == 5)
	if cK&31 == 5 {
		bs = cL
		P = O
		goto ap
	}
	bp = cL
q:
	bq = bp
	goto ak
al:
	m.StepsLeft = b - 1
	g5 = Fn7699(m, O, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		i = bq
		j = g
		k = N
		l = O
		n = c
		o = h
		p = 8
		goto a
	}
	br = g5
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = br
	goto ao
aq:
	cM = 1
	m.StepsLeft = b - 1
	g9 = Fn9718(m, N, P, c, cM)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == cM {
		i = bs
		j = g
		k = N
		l = P
		n = c
		o = h
		p = 9
		goto a
	}
	Q = g9
	goto ar
as:
	cN = 0
	cO = base.B2i32(cN <= Q)
	if cO == cN {
		goto bO
	}
	cP = base.B2i32(1073741823 < uint32(Q))
	if cP == 0 {
		goto bP
	}
	bt = cP
	goto at
bO:
	u = cO
	v = g
	r = 2
	w = P
	x = c
	y = h
	goto b
bP:
	cQ = 1
	cR = Q << (uint(cQ) % 32)
	u = cR
	v = g
	r = cR | cQ
	w = P
	x = c
	y = h
	goto b
au:
	bu = 0
	hd = m.G1
	if hd == 2 {
		goto bQ
	}
	af = Q
	cS = bu
	cT = bu
bR:
	hl = m.G1
	if hl == 2 {
		goto bS
	}
	cU = bu
bT:
	hs = m.G1
	if hs == 0 {
		goto bU
	}
	aO = cS
	aP = cT
bV:
	hu = m.G1
	cW = 0
	if base.B2i32(hu == cW)|base.B2i32(cU == cW) != 0 {
		goto bW
	}
	R = aO
bX:
	hx = m.G1
	if hx == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hI = m.G1
	if hI == 1 {
		i = bt
		j = g
		k = Q
		l = P
		n = c
		o = h
		p = 10
		goto a
	}
	c1 = c0
	goto av
bQ:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 12
	hh = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(bv)))
	hj = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	af = hi
	cS = hj
	cT = hk
	goto bR
bZ:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = 0
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(by))) = af
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = aP
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 12
	c0 = 0
	goto r
bS:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	cU = hr
	goto bT
bU:
	cV = af >> 31
	ht = *(*int32)(unsafe.Add(a, _consts[3]))
	aO = ht
	aP = cV ^ af - cV
	goto bV
bW:
	bw = 1
	m.StepsLeft = b - 1
	hv = Fn4236(m, aO, bw, bw)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == bw {
		goto bZ
	}
	R = hv
	goto bX
bY:
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if bx&16384 != 0 {
		goto b0
	}
	hy = *(*int32)(unsafe.Add(a, uint32(R+16)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = aP
	cY = bx
	cZ = 1
b1:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = cZ
	if af < 0 {
		goto b2
	}
b3:
	c0 = R
	goto r
b0:
	cX = bx&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(R))) = cX
	cY = cX
	cZ = aP
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(R))) = cY & -8193
	goto b3
aw:
	m.G0 = A + 16
	m.StepsLeft = b
	return r
ay:
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	hL = *(*int32)(unsafe.Add(a, _consts[35]))
	bA = hL
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5099(m, bA, 25168221, A)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		i = bA
		j = c3
		k = c4
		l = c5
		n = bz
		o = c6
		p = 11
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, bu, N, O, c int32
	var au, r, av, bv, bw, bx, by, bz, bA, bB, e, bC, aw, ax, ai, p int32
	var bD, ay, bE, bF, f, bG, bH, az, aA, P, Q, bI, aB, bJ, bK, aC int32
	var bL, aD, R, bM, aE, aF, bN, bO, S, bP, g, T, bQ, aj, bR, bS int32
	var bT, aG, bU, aH, bV, aI, bW, bX, aJ, bY, bZ, b0, U, V, W, w int32
	var b1, b2, b3, d, b4, b5, aK, aL, B, x, b6, aM, b7, b8, b9, C int32
	var ca, aN, cb, cc, cd, ce, cf, aO, cg, ch, q, X, ci, cj, ck, cl int32
	var cm, cn, co, D, cp, ak, cq, cr, aP, aQ, aR, al, cs, aS, ct, cu int32
	var cv, aT, cw, cx, cy, cz, cA, cB, cC, Y, cD, cE, cF, cG, cH, cI int32
	var aU, cJ, cK, cL, cM, cN, aV, cO, aW, cP, aX, aY, aZ, a0, a1, cQ int32
	var a2, cR, cS, s, E, t, cT, am, a3, Z, a4, cU, a5, a6, an, a7 int32
	var ao, cV, u, a8, cW, a9, ba, cX, bb, bc, cY, ap, bd, cZ, aa, c0 int32
	var h, ab, ac, ad, c1, ae, c2, c3, c4, c5, af, ag, y, c6, c7, c8 int32
	var F, c9, G, da, db, dc, be, aq, ar, dd, ah, de, df, dg, bf, H int32
	var I, J, z, K, dh, as, bg, bh, bi, bj, di, dj, dk, at, dl, dm int32
	var dn, i, j, k, l, n, o, do, dp, dq, dr, ds, dt, A, du, dv int32
	var dw int32
	_ = cv
	L = 0
	bk = m.G1
	if bk == 2 {
		goto i
	}
	N = l0
	O = l1
	c = l2
	au = L
	r = L
	av = L
j:
	bv = m.G1
	if bv == 2 {
		goto k
	}
	e = L
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	ai = au
	p = av
n:
	bD = m.G1
	ay = 0
	if base.B2i32(bD == ay)|base.B2i32(e == ay) != 0 {
		goto o
	}
	f = O
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	P = N
	Q = ai
r:
	bI = m.G1
	if Q != 0 {
		goto s
	}
	aB = 1
t:
	if aB != 0 {
		goto u
	}
	R = P
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	g = R
	T = Q
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	aj = T
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	U = g
	V = f
	W = aj
	w = r
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	d = W
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	B = U
	x = V
F:
	b6 = m.G1
	if B != 0 {
		goto G
	}
	aM = 1
H:
	if aM != 0 {
		goto I
	}
	aV = B
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	aY = aV
	aZ = x
L:
	a0 = aY
	a1 = aZ
M:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	h = a0
	ab = a1
	ac = d
	ad = w
f:
	c1 = m.G1
	if c1 != 0 {
		goto O
	}
	ae = base.B2i32(uint32(ab) < 4194304)
P:
	c2 = m.G1
	if c2 == 0 {
		goto Q
	}
	af = ae
	ag = ac
	y = ad
R:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	F = ag
T:
	c9 = m.G1
	if c9 != 0 {
		goto U
	}
	G = p + 12
V:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
X:
	dc = m.G1
	if dc == 0 {
		H = h
		I = G
		J = c
		z = F
		K = y
		goto b
	}
	be = G
	aq = F
	ar = y
Y:
	dd = m.G1
	if dd != 0 {
		goto Z
	}
	ah = p + 12
aa:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	bf = aq
ac:
	H = h
	I = ah
	J = c
	z = bf
	K = ar
b:
	dh = m.G1
	if dh == 0 {
		goto ad
	}
	as = H
	bg = I
	bh = J
	bi = z
	bj = K
ae:
	di = m.G1
	if di == 0 {
		goto af
	}
	at = as
ag:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
ai:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	N = bp
	O = bu
	c = bq
	au = br
	r = bs
	av = bt
	goto j
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = o
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = p
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 24
	m.StepsLeft = b
	return 0
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	e = bB
	goto l
m:
	aw = m.G0
	ax = aw - 16
	m.G0 = ax
	ai = aw
	p = ax
	goto n
o:
	m.StepsLeft = b - 1
	bE = Fn9898(m, N, O, 8192)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = N
		j = O
		k = c
		l = ai
		n = r
		o = 0
		goto a
	}
	f = bE
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	az = 127
	aA = int32(uint32(bH)>>22) & az
	P = aA
	Q = base.B2i32(aA != az)
	goto r
s:
	aB = bI
	goto t
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto ak
	}
	aD = P
al:
	R = aD
	goto v
ak:
	m.StepsLeft = b - 1
	bK = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bL = m.G1
	if bL == aC {
		i = P
		j = f
		k = c
		l = Q
		n = r
		o = aC
		goto a
	}
	aD = bK
	goto al
w:
	aE = 0
	if R < aE {
		S = aE
		goto g
	}
	aF = R & 16777215
	bN = *(*int32)(unsafe.Add(a, _consts[64]))
	if bN <= aF {
		S = 0
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[65])))
	S = bO
g:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(S+71))))
	g = S
	T = bP & 1
	goto x
y:
	if T != 0 {
		as = g
		bg = f
		bh = c
		bi = T
		bj = r
		goto ae
	}
	aj = base.B2i32(uint32(f) < 4194304)
	goto z
A:
	if aj == 0 {
		goto am
	}
an:
	aG = f & 1048576
	if aG != 0 {
		h = g
		ab = f
		ac = aG
		ad = r
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU&3145728 == 1048576 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[52]))
	bV = base.B2i32(aH != g)
	if aH != g {
		h = g
		ab = f
		ac = bV
		ad = r
		goto f
	}
d:
	aI = c + 16
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bW&32 != 0 {
		goto ao
	}
	aJ = aI
ap:
	bY = *(*int32)(unsafe.Add(a, _consts[8]))
	bZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b0 = *(*int32)(unsafe.Add(a, _consts[52]))
	U = bY
	V = aJ
	W = bZ
	w = b0
	goto B
am:
	bS = *(*int32)(unsafe.Add(a, _consts[66]))
	if bS == g {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bT == 1 {
		goto d
	}
	goto an
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bX
	goto ap
C:
	m.StepsLeft = b - 1
	b2 = Fn9554(m, U, V, W, w)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		i = U
		j = V
		k = c
		l = W
		n = w
		o = 2
		goto a
	}
	d = b2
	goto D
E:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = 127
	aL = int32(uint32(b5)>>22) & aK
	B = base.B2i32(aL != aK)
	x = aL
	goto F
G:
	aM = b6
	goto H
I:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 3) != 0 {
		goto aq
	}
	C = B
ar:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 4) != 0 {
		goto as
	}
at:
	cN = m.G1
	if cN == 0 {
		a0 = C
		a1 = x
		goto M
	}
	aV = C
	goto J
aq:
	m.StepsLeft = b - 1
	b8 = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = B
		j = x
		k = c
		l = d
		n = w
		o = 3
		goto a
	}
	C = b8
	goto ar
as:
	aN = 0
	cb = m.G1
	if cb == 2 {
		goto au
	}
	q = d
	X = C
av:
	ci = m.G1
	if ci == 2 {
		goto aw
	}
	D = aN
ax:
	cp = m.G1
	if cp != 0 {
		goto ay
	}
	ak = base.B2i32(q == 0)
az:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto aA
	}
	if ak != 0 {
		goto e
	}
	if q&3 != 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if aP&2048 != 0 {
		goto e
	}
	aQ = base.B2i32(aP&16415 != 16389)
aB:
	if aQ != 0 {
		goto aC
	}
	aR = 1
aD:
	al = 0
	cs = m.G1
	if base.B2i32(cs == al)|base.B2i32(D == al) != 0 {
		goto aE
	}
	aS = al
aF:
	if aS != 0 {
		goto aG
	}
aH:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(D == 1) != 0 {
		goto aI
	}
aJ:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(D == 2) != 0 {
		goto aK
	}
aL:
	cz = m.G1
	if cz == 0 {
		goto h
	}
e:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(D == 3) != 0 {
		goto aM
	}
aN:
	cC = m.G1
	if cC == 0 {
		goto aO
	}
h:
	cM = m.G1
	if cM == 1 {
		i = C
		j = x
		k = c
		l = d
		n = w
		o = 4
		goto a
	}
	goto at
au:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aO)))
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	q = cg
	X = ch
	goto av
c:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = Y
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = q
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = X
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	goto h
aw:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	D = co
	goto ax
ay:
	ak = aN
	goto az
aA:
	aQ = ak
	goto aB
aC:
	aR = cq
	goto aD
aE:
	aS = aR
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn9598(m, q)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		Y = 0
		goto c
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	cv = Fn4648(m, X)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cw = m.G1
	if cw == aT {
		Y = aT
		goto c
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4655(m, q, X)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		Y = 2
		goto c
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5243(m, q)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		Y = 3
		goto c
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aW = x << 22
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = aW | cP&-532676609
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	aY = aX
	aZ = aW
	goto L
N:
	a2 = d + 16
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cR&32 != 0 {
		goto aP
	}
	s = a2
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = s + E
	cT = base.B2i32(uint32(t) <= uint32(s))
	if uint32(t) <= uint32(s) {
		H = cT
		I = E
		J = s
		z = d
		K = t
		goto b
	}
	am = E & 3
	if am != 0 {
		goto aR
	}
	a7 = am
	ao = s
aS:
	cV = base.B2i32(uint32(E-1) < 3)
	if uint32(E-1) < 3 {
		H = cV
		I = a7
		J = ao
		z = d
		K = t
		goto b
	}
	u = ao
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((a8-97)&255) <= 25 {
		goto aU
	}
aV:
	a9 = u + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32((ba-97)&255) <= 25 {
		goto aW
	}
aX:
	bb = u + 2
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if uint32((bc-97)&255) <= 25 {
		goto aY
	}
aZ:
	ap = u + 3
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if uint32((bd-97)&255) <= 25 {
		goto a0
	}
a1:
	aa = u + 4
	c0 = base.B2i32(t != aa)
	if t != aa {
		u = aa
		goto aT
	}
	H = c0
	I = ap
	J = aa
	z = d
	K = t
	goto b
aP:
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	s = cS
	goto aQ
aR:
	a3 = am
	Z = s
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((a4-97)&255) <= 25 {
		goto a3
	}
a4:
	a5 = 1
	a6 = Z + a5
	an = a3 - a5
	if an != 0 {
		a3 = an
		Z = a6
		goto a2
	}
	a7 = an
	ao = a6
	goto aS
a3:
	cU = a4 - 32
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cU)
	goto a4
aU:
	cW = a8 - 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cW)
	goto aV
aW:
	cX = ba - 32
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cX)
	goto aX
aY:
	cY = bc - 32
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cY)
	goto aZ
a0:
	cZ = bd - 32
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cZ)
	goto a1
O:
	ae = ab
	goto P
Q:
	if ae != 0 {
		be = ae
		aq = ac
		ar = ad
		goto Y
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[8]))
	c4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c5 = *(*int32)(unsafe.Add(a, _consts[52]))
	af = c3
	ag = c4
	y = c5
	goto R
S:
	m.StepsLeft = b - 1
	c7 = Fn9554(m, af, 0, ag, y)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = h
		j = af
		k = c
		l = ag
		n = y
		o = 5
		goto a
	}
	F = c7
	goto T
U:
	G = af
	goto V
W:
	m.StepsLeft = b - 1
	Fn9899(m, c, F, G, h)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		i = h
		j = G
		k = c
		l = F
		n = y
		o = 6
		goto a
	}
	goto X
Z:
	ah = be
	goto aa
ab:
	m.StepsLeft = b - 1
	df = Fn9900(m, c, ah, h)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = h
		j = ah
		k = c
		l = aq
		n = ar
		o = 7
		goto a
	}
	bf = df
	goto ac
ad:
	m.G0 = p + 16
	m.StepsLeft = b
	return z
af:
	dj = *(*int32)(unsafe.Add(a, uint32(as+4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = dj
	dk = *(*int32)(unsafe.Add(a, _consts[67]))
	at = dk
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5099(m, at, 25205651, p)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = at
		j = bg
		k = bh
		l = bi
		n = bj
		o = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, bu, N, O, c int32
	var au, r, av, bv, bw, bx, by, bz, bA, bB, e, bC, aw, ax, ai, p int32
	var bD, ay, bE, bF, f, bG, bH, az, aA, P, Q, bI, aB, bJ, bK, aC int32
	var bL, aD, R, bM, aE, aF, bN, bO, S, bP, g, T, bQ, aj, bR, bS int32
	var bT, aG, bU, aH, bV, aI, bW, bX, aJ, bY, bZ, b0, U, V, W, w int32
	var b1, b2, b3, d, b4, b5, aK, aL, B, x, b6, aM, b7, b8, b9, C int32
	var ca, aN, cb, cc, cd, ce, cf, aO, cg, ch, q, X, ci, cj, ck, cl int32
	var cm, cn, co, D, cp, ak, cq, cr, aP, aQ, aR, al, cs, aS, ct, cu int32
	var cv, aT, cw, cx, cy, cz, cA, cB, cC, Y, cD, cE, cF, cG, cH, cI int32
	var aU, cJ, cK, cL, cM, cN, aV, cO, aW, cP, aX, aY, aZ, a0, a1, cQ int32
	var a2, cR, cS, s, E, t, cT, am, a3, Z, a4, cU, a5, a6, an, a7 int32
	var ao, cV, u, a8, cW, a9, ba, cX, bb, bc, cY, ap, bd, cZ, aa, c0 int32
	var h, ab, ac, ad, c1, ae, c2, c3, c4, c5, af, ag, y, c6, c7, c8 int32
	var F, c9, G, da, db, dc, be, aq, ar, dd, ah, de, df, dg, bf, H int32
	var I, J, z, K, dh, as, bg, bh, bi, bj, di, dj, dk, at, dl, dm int32
	var dn, i, j, k, l, n, o, do, dp, dq, dr, ds, dt, A, du, dv int32
	var dw int32
	_ = cv
	L = 0
	bk = m.G1
	if bk == 2 {
		goto i
	}
	N = l0
	O = l1
	c = l2
	au = L
	r = L
	av = L
j:
	bv = m.G1
	if bv == 2 {
		goto k
	}
	e = L
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	ai = au
	p = av
n:
	bD = m.G1
	ay = 0
	if base.B2i32(bD == ay)|base.B2i32(e == ay) != 0 {
		goto o
	}
	f = O
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	P = N
	Q = ai
r:
	bI = m.G1
	if Q != 0 {
		goto s
	}
	aB = 1
t:
	if aB != 0 {
		goto u
	}
	R = P
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	g = R
	T = Q
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	aj = T
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	U = g
	V = f
	W = aj
	w = r
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	d = W
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	B = U
	x = V
F:
	b6 = m.G1
	if B != 0 {
		goto G
	}
	aM = 1
H:
	if aM != 0 {
		goto I
	}
	aV = B
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	aY = aV
	aZ = x
L:
	a0 = aY
	a1 = aZ
M:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	h = a0
	ab = a1
	ac = d
	ad = w
f:
	c1 = m.G1
	if c1 != 0 {
		goto O
	}
	ae = base.B2i32(uint32(ab) < 4194304)
P:
	c2 = m.G1
	if c2 == 0 {
		goto Q
	}
	af = ae
	ag = ac
	y = ad
R:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	F = ag
T:
	c9 = m.G1
	if c9 != 0 {
		goto U
	}
	G = p + 12
V:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
X:
	dc = m.G1
	if dc == 0 {
		H = h
		I = G
		J = c
		z = F
		K = y
		goto b
	}
	be = G
	aq = F
	ar = y
Y:
	dd = m.G1
	if dd != 0 {
		goto Z
	}
	ah = p + 12
aa:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	bf = aq
ac:
	H = h
	I = ah
	J = c
	z = bf
	K = ar
b:
	dh = m.G1
	if dh == 0 {
		goto ad
	}
	as = H
	bg = I
	bh = J
	bi = z
	bj = K
ae:
	di = m.G1
	if di == 0 {
		goto af
	}
	at = as
ag:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
ai:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	N = bp
	O = bu
	c = bq
	au = br
	r = bs
	av = bt
	goto j
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = o
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = p
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 24
	m.StepsLeft = b
	return 0
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	e = bB
	goto l
m:
	aw = m.G0
	ax = aw - 16
	m.G0 = ax
	ai = aw
	p = ax
	goto n
o:
	m.StepsLeft = b - 1
	bE = Fn9898(m, N, O, 16384)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = N
		j = O
		k = c
		l = ai
		n = r
		o = 0
		goto a
	}
	f = bE
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	az = 127
	aA = int32(uint32(bH)>>22) & az
	P = aA
	Q = base.B2i32(aA != az)
	goto r
s:
	aB = bI
	goto t
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto ak
	}
	aD = P
al:
	R = aD
	goto v
ak:
	m.StepsLeft = b - 1
	bK = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bL = m.G1
	if bL == aC {
		i = P
		j = f
		k = c
		l = Q
		n = r
		o = aC
		goto a
	}
	aD = bK
	goto al
w:
	aE = 0
	if R < aE {
		S = aE
		goto g
	}
	aF = R & 16777215
	bN = *(*int32)(unsafe.Add(a, _consts[64]))
	if bN <= aF {
		S = 0
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[65])))
	S = bO
g:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(S+71))))
	g = S
	T = bP & 1
	goto x
y:
	if T != 0 {
		as = g
		bg = f
		bh = c
		bi = T
		bj = r
		goto ae
	}
	aj = base.B2i32(uint32(f) < 4194304)
	goto z
A:
	if aj == 0 {
		goto am
	}
an:
	aG = f & 1048576
	if aG != 0 {
		h = g
		ab = f
		ac = aG
		ad = r
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU&3145728 == 1048576 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[52]))
	bV = base.B2i32(aH != g)
	if aH != g {
		h = g
		ab = f
		ac = bV
		ad = r
		goto f
	}
d:
	aI = c + 16
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bW&32 != 0 {
		goto ao
	}
	aJ = aI
ap:
	bY = *(*int32)(unsafe.Add(a, _consts[8]))
	bZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b0 = *(*int32)(unsafe.Add(a, _consts[52]))
	U = bY
	V = aJ
	W = bZ
	w = b0
	goto B
am:
	bS = *(*int32)(unsafe.Add(a, _consts[66]))
	if bS == g {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bT == 1 {
		goto d
	}
	goto an
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bX
	goto ap
C:
	m.StepsLeft = b - 1
	b2 = Fn9554(m, U, V, W, w)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		i = U
		j = V
		k = c
		l = W
		n = w
		o = 2
		goto a
	}
	d = b2
	goto D
E:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = 127
	aL = int32(uint32(b5)>>22) & aK
	B = base.B2i32(aL != aK)
	x = aL
	goto F
G:
	aM = b6
	goto H
I:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 3) != 0 {
		goto aq
	}
	C = B
ar:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 4) != 0 {
		goto as
	}
at:
	cN = m.G1
	if cN == 0 {
		a0 = C
		a1 = x
		goto M
	}
	aV = C
	goto J
aq:
	m.StepsLeft = b - 1
	b8 = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = B
		j = x
		k = c
		l = d
		n = w
		o = 3
		goto a
	}
	C = b8
	goto ar
as:
	aN = 0
	cb = m.G1
	if cb == 2 {
		goto au
	}
	q = d
	X = C
av:
	ci = m.G1
	if ci == 2 {
		goto aw
	}
	D = aN
ax:
	cp = m.G1
	if cp != 0 {
		goto ay
	}
	ak = base.B2i32(q == 0)
az:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto aA
	}
	if ak != 0 {
		goto e
	}
	if q&3 != 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if aP&2048 != 0 {
		goto e
	}
	aQ = base.B2i32(aP&16415 != 16389)
aB:
	if aQ != 0 {
		goto aC
	}
	aR = 1
aD:
	al = 0
	cs = m.G1
	if base.B2i32(cs == al)|base.B2i32(D == al) != 0 {
		goto aE
	}
	aS = al
aF:
	if aS != 0 {
		goto aG
	}
aH:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(D == 1) != 0 {
		goto aI
	}
aJ:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(D == 2) != 0 {
		goto aK
	}
aL:
	cz = m.G1
	if cz == 0 {
		goto h
	}
e:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(D == 3) != 0 {
		goto aM
	}
aN:
	cC = m.G1
	if cC == 0 {
		goto aO
	}
h:
	cM = m.G1
	if cM == 1 {
		i = C
		j = x
		k = c
		l = d
		n = w
		o = 4
		goto a
	}
	goto at
au:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aO)))
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	q = cg
	X = ch
	goto av
c:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = Y
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = q
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = X
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	goto h
aw:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	D = co
	goto ax
ay:
	ak = aN
	goto az
aA:
	aQ = ak
	goto aB
aC:
	aR = cq
	goto aD
aE:
	aS = aR
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn9598(m, q)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		Y = 0
		goto c
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	cv = Fn4648(m, X)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cw = m.G1
	if cw == aT {
		Y = aT
		goto c
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4655(m, q, X)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		Y = 2
		goto c
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5243(m, q)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		Y = 3
		goto c
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aW = x << 22
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = aW | cP&-532676609
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	aY = aX
	aZ = aW
	goto L
N:
	a2 = d + 16
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cR&32 != 0 {
		goto aP
	}
	s = a2
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = s + E
	cT = base.B2i32(uint32(t) <= uint32(s))
	if uint32(t) <= uint32(s) {
		H = cT
		I = E
		J = s
		z = d
		K = t
		goto b
	}
	am = E & 3
	if am != 0 {
		goto aR
	}
	a7 = am
	ao = s
aS:
	cV = base.B2i32(uint32(E-1) < 3)
	if uint32(E-1) < 3 {
		H = cV
		I = a7
		J = ao
		z = d
		K = t
		goto b
	}
	u = ao
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((a8-65)&255) <= 25 {
		goto aU
	}
aV:
	a9 = u + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32((ba-65)&255) <= 25 {
		goto aW
	}
aX:
	bb = u + 2
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if uint32((bc-65)&255) <= 25 {
		goto aY
	}
aZ:
	ap = u + 3
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if uint32((bd-65)&255) <= 25 {
		goto a0
	}
a1:
	aa = u + 4
	c0 = base.B2i32(t != aa)
	if t != aa {
		u = aa
		goto aT
	}
	H = c0
	I = ap
	J = aa
	z = d
	K = t
	goto b
aP:
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	s = cS
	goto aQ
aR:
	a3 = am
	Z = s
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((a4-65)&255) <= 25 {
		goto a3
	}
a4:
	a5 = 1
	a6 = Z + a5
	an = a3 - a5
	if an != 0 {
		a3 = an
		Z = a6
		goto a2
	}
	a7 = an
	ao = a6
	goto aS
a3:
	cU = a4 | 32
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cU)
	goto a4
aU:
	cW = a8 | 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cW)
	goto aV
aW:
	cX = ba | 32
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cX)
	goto aX
aY:
	cY = bc | 32
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cY)
	goto aZ
a0:
	cZ = bd | 32
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cZ)
	goto a1
O:
	ae = ab
	goto P
Q:
	if ae != 0 {
		be = ae
		aq = ac
		ar = ad
		goto Y
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[8]))
	c4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c5 = *(*int32)(unsafe.Add(a, _consts[52]))
	af = c3
	ag = c4
	y = c5
	goto R
S:
	m.StepsLeft = b - 1
	c7 = Fn9554(m, af, 0, ag, y)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = h
		j = af
		k = c
		l = ag
		n = y
		o = 5
		goto a
	}
	F = c7
	goto T
U:
	G = af
	goto V
W:
	m.StepsLeft = b - 1
	Fn9899(m, c, F, G, h)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		i = h
		j = G
		k = c
		l = F
		n = y
		o = 6
		goto a
	}
	goto X
Z:
	ah = be
	goto aa
ab:
	m.StepsLeft = b - 1
	df = Fn9900(m, c, ah, h)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = h
		j = ah
		k = c
		l = aq
		n = ar
		o = 7
		goto a
	}
	bf = df
	goto ac
ad:
	m.G0 = p + 16
	m.StepsLeft = b
	return z
af:
	dj = *(*int32)(unsafe.Add(a, uint32(as+4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = dj
	dk = *(*int32)(unsafe.Add(a, _consts[67]))
	at = dk
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5099(m, at, 25205651, p)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = at
		j = bg
		k = bh
		l = bi
		n = bj
		o = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, cd, ce, cf, cg, ch, f, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, u, ae, c, bm, bn, bo, aU, aV, af, ag, ah, ai, cu int32
	var cv, cw, cx, cy, cz, cA, e, cB, cC, bp, cD, bq, br, aW, aj, d int32
	var cE, bs, aX, cF, bt, cG, cH, ak, cI, bu, bv, cJ, cK, aY, aZ, cL int32
	var cM, bw, al, a0, a1, w, cN, a2, bx, A, by, B, bz, a3, a4, am int32
	var a5, cO, a6, C, an, cP, bA, bB, bC, a7, a8, cQ, cR, bD, cS, a9 int32
	var cT, H, bE, cU, D, E, y, v, cV, cW, cX, x, cY, cZ, c0, bF int32
	var ao, bG, ba, bH, bb, c1, c2, bI, bJ, ap, aq, c3, bK, c4, c5, c6 int32
	var bL, ar, c7, bM, bN, c8, c9, bc, da, db, bd, bO, dc, dd, U, I int32
	var as, F, at, V, au, de, df, dg, W, dh, di, dj, X, Y, Z, aa int32
	var dk, dl, dm, be, dn, bP, bQ, bf, J, K, av, aw, ax, ay, az, do int32
	var bR, aA, L, dp, aB, dq, dr, ds, dt, du, N, dv, dw, dx, dy, dz int32
	var dA, aC, G, z, bg, bS, bT, dB, dC, dD, dE, dF, dG, dH, bh, dI int32
	var dJ, bU, bV, O, bW, ab, dK, dL, bX, dM, dN, bi, dO, bY, bZ, P int32
	var dP, aD, dQ, dR, b0, dS, aE, dT, dU, aF, dV, bj, dW, b1, dX, aG int32
	var b2, dY, b3, b4, ac, dZ, b5, bk, d0, b6, b7, b8, d1, d2, d3, d4 int32
	var d5, d6, Q, d7, d8, d9, b9, ea, aH, eb, aI, ec, ed, ee, ca, aJ int32
	var R, S, cb, aK, aL, aM, aN, aO, aP, ef, ad, eg, eh, aQ, ei, ej int32
	var ek, bl, el, aR, T, em, aS, en, eo, ep, aT, eq, er, cc, es, g int32
	var h, i, j, k, l, n, o, p, q, r, et, eu, ev, ew, ex, ey int32
	var s, ez, eA, eB int32
	t = 0
	cd = m.G1
	if cd == 2 {
		goto k
	}
	u = l0
	ae = l1
	c = l2
	bm = t
	bn = t
	bo = t
	aU = t
	aV = t
	af = t
	ag = t
	ah = t
	ai = t
l:
	cu = m.G1
	if cu == 2 {
		goto m
	}
	e = t
n:
	cB = m.G1
	if cB == 0 {
		goto o
	}
	aW = bm
	aj = bn
	d = bo
p:
	cE = m.G1
	if aj != 0 {
		goto q
	}
	bs = 1
r:
	aX = 0
	cF = m.G1
	if base.B2i32(cF == aX)|base.B2i32(e == aX) != 0 {
		goto s
	}
	bt = aX
t:
	if bt != 0 {
		goto u
	}
	ak = aW
v:
	cI = m.G1
	if cI == 0 {
		goto w
	}
	al = ak
	a0 = aj
	a1 = aU
	w = aV
x:
	cN = m.G1
	if cN == 0 {
		goto y
	}
	bx = a0
z:
	A = ae
	by = al
	B = bx
	bz = a1
	a3 = af
	a4 = ag
	am = ah
	a5 = ai
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = m.G1
	if cO == 0 {
		goto B
	}
	C = by
	an = bz
C:
	cP = m.G1
	if cP == 0 {
		goto D
	}
	a8 = an
E:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
	a9 = C
G:
	cT = m.G1
	if cT == 0 {
		goto H
	}
I:
	H = a9
	bE = a8
J:
	cU = m.G1
	if cU == 0 {
		goto K
	}
	D = bE
	E = a3
	y = a4
	v = a5
L:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 2) != 0 {
		goto M
	}
	x = am
N:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
P:
	c0 = m.G1
	if c0 == 0 {
		goto Q
	}
	ba = A
	bH = H
	bb = B
R:
	c1 = m.G1
	if c1 == 0 {
		goto S
	}
	ap = u
	aq = bH
T:
	c3 = m.G1
	if ap != 0 {
		goto U
	}
	bK = 1
V:
	if bK != 0 {
		goto W
	}
	ar = aq
X:
	c7 = m.G1
	if c7 == 0 {
		goto Y
	}
	U = ap
	I = ba
	as = ar
	F = bb
	at = D
	V = w
	au = E
Z:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	W = as
ab:
	dh = m.G1
	if dh == 0 {
		goto ac
	}
	X = at
	Y = V
	Z = au
	aa = y
ad:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
	be = I
af:
	dn = m.G1
	if dn == 0 {
		aJ = U
		R = be
		S = W
		cb = F
		aK = X
		aL = Y
		aM = Z
		aN = aa
		aO = x
		aP = v
		goto ag
	}
	bP = U
	bQ = be
	bf = W
	J = F
	K = X
	av = Y
	aw = Z
	ax = aa
	ay = x
	az = v
ah:
	do = m.G1
	if do == 0 {
		goto ai
	}
	aA = bP
	L = bQ
aj:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
	aH = bf
al:
	eb = m.G1
	if eb != 0 {
		goto am
	}
	aI = aH + J
an:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 8) != 0 {
		goto ao
	}
	ca = L
ap:
	aJ = aA
	R = ca
	S = aH
	cb = aI
	aK = K
	aL = av
	aM = aw
	aN = ax
	aO = ay
	aP = az
ag:
	ef = m.G1
	if ef != 0 {
		goto aq
	}
	ad = base.B2i32(0 < S)
ar:
	eg = m.G1
	if eg == 0 {
		goto as
	}
	aQ = aJ
at:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 9) != 0 {
		goto au
	}
	bl = S
av:
	el = m.G1
	if el == 0 {
		cc = bl
		goto aw
	}
	aR = aQ
	T = bl
c:
	em = m.G1
	if em != 0 {
		goto ax
	}
	aS = aR - (R + T)
ay:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 10) != 0 {
		goto az
	}
	aT = T
aA:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
aC:
	cc = aT
aw:
	es = m.G1
	if es == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 48
	ch = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	co = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+44))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = ci
	ae = ct
	c = cj
	bm = ck
	bn = cl
	bo = cm
	aU = cn
	aV = co
	af = cp
	ag = cq
	ah = cs
	ai = cr
	goto l
a:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = r
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = p
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 48
	m.StepsLeft = b
	return 0
m:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	e = cA
	goto n
o:
	cC = m.G0
	bp = cC - 288
	m.G0 = bp
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = 127
	br = int32(uint32(cD)>>22) & bq
	aW = br
	aj = base.B2i32(br != bq)
	d = bp
	goto p
q:
	bs = cE
	goto r
s:
	bt = bs
	goto t
u:
	m.StepsLeft = b - 1
	cG = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		g = u
		h = ae
		i = aW
		j = aj
		k = aU
		l = aV
		n = af
		o = ag
		p = ah
		q = ai
		r = 0
		goto a
	}
	ak = cG
	goto v
w:
	bu = 0
	if ak < bu {
		aY = bu
		goto d
	}
	bv = ak & 16777215
	cJ = *(*int32)(unsafe.Add(a, _consts[64]))
	if cJ <= bv {
		aY = 0
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bv<<4)+uint32(_consts[65])))
	aY = cK
d:
	aZ = c + 16
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cL&32 != 0 {
		goto aE
	}
	bw = aZ
aF:
	al = base.B2i32(u <= 0)
	a0 = bw
	a1 = aY
	w = aZ
	goto x
aE:
	cM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	bw = cM
	goto aF
y:
	if al != 0 {
		bP = u
		bQ = ae
		bf = al
		J = a0
		K = a1
		av = w
		aw = af
		ax = ag
		ay = ah
		az = ai
		goto ah
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a2
	bx = a2
	goto z
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = a6
	C = a6
	an = base.B2i32(a6 == 0)
	goto C
D:
	if an != 0 {
		a7 = an
		goto e
	}
	bA = C & 3
	if bA != 0 {
		a7 = bA
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	bC = base.B2i32(bB&31 == 5)
	if bB&31 == 5 {
		H = C
		bE = bC
		goto J
	}
	a7 = bC
e:
	a8 = a7
	goto E
F:
	m.StepsLeft = b - 1
	cR = Fn7699(m, C, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	bD = 1
	cS = m.G1
	if cS == bD {
		g = u
		h = A
		i = C
		j = B
		k = a8
		l = w
		n = a3
		o = a4
		p = am
		q = a5
		r = bD
		goto a
	}
	a9 = cR
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = a9
	goto I
K:
	D = d + 16
	E = base.B2i32(B == 0)
	y = d + 12
	v = d + 8
	goto L
M:
	m.StepsLeft = b - 1
	cW = Fn4661(m, c, H)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		g = u
		h = A
		i = H
		j = B
		k = D
		l = w
		n = E
		o = y
		p = am
		q = v
		r = 2
		goto a
	}
	x = cW
	goto N
O:
	m.StepsLeft = b - 1
	Fn9912(m, H, D, E, y, v, x)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		g = u
		h = A
		i = H
		j = B
		k = D
		l = w
		n = E
		o = y
		p = x
		q = v
		r = 3
		goto a
	}
	goto P
Q:
	bF = A + 4
	ao = B + 1
	bG = base.B2i32(ao != u)
	if ao != u {
		A = bF
		by = bG
		B = ao
		bz = D
		a3 = E
		a4 = y
		am = x
		a5 = v
		goto A
	}
	ba = bF
	bH = bG
	bb = ao
	goto R
S:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = 127
	bJ = int32(uint32(c2)>>22) & bI
	ap = base.B2i32(bJ != bI)
	aq = bJ
	goto T
U:
	bK = c3
	goto V
W:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 4) != 0 {
		goto aG
	}
	bL = aq
aH:
	ar = bL
	goto X
aG:
	m.StepsLeft = b - 1
	c5 = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		g = ap
		h = ba
		i = aq
		j = bb
		k = D
		l = w
		n = E
		o = y
		p = x
		q = v
		r = 4
		goto a
	}
	bL = c5
	goto aH
Y:
	bM = 0
	if ar < bM {
		bc = bM
		goto f
	}
	bN = ar & 16777215
	c8 = *(*int32)(unsafe.Add(a, _consts[64]))
	if c8 <= bN {
		bc = 0
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bN<<4)+uint32(_consts[65])))
	bc = c9
f:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if da&32 != 0 {
		goto aI
	}
	bd = w
aJ:
	bO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = bO
	I = bc
	as = d + 16
	F = bd + bO
	at = dc
	V = bd
	au = dd
	goto Z
aI:
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	bd = db
	goto aJ
aa:
	m.StepsLeft = b - 1
	df = Fn9913(m, V, F, I, as, at, au)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		g = U
		h = I
		i = as
		j = F
		k = at
		l = V
		n = au
		o = y
		p = x
		q = v
		r = 5
		goto a
	}
	W = df
	goto ab
ac:
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = d + 16
	Y = W + V
	Z = di
	aa = dj
	goto ad
ae:
	m.StepsLeft = b - 1
	dl = Fn9914(m, c, Y, F, I, X, Z, aa)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		g = U
		h = I
		i = W
		j = F
		k = X
		l = Y
		n = Z
		o = aa
		p = x
		q = v
		r = 6
		goto a
	}
	be = dl
	goto af
ai:
	bR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aA = bR
	L = J + bR
	goto aj
ak:
	aB = 0
	dq = m.G1
	if dq == 2 {
		goto aK
	}
	aC = c
	G = J
	z = L
	bg = K
	bS = aB
	bT = aB
aL:
	dB = m.G1
	if dB == 2 {
		goto aM
	}
	bh = aB
aN:
	dI = m.G1
	if dI == 0 {
		goto aO
	}
	O = bS
	bW = aB
	ab = bT
aP:
	dK = m.G1
	if dK == 0 {
		goto aQ
	}
aR:
	dL = m.G1
	bX = 0
	if base.B2i32(dL == bX)|base.B2i32(bh == bX) != 0 {
		goto aS
	}
	bi = aC
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
	bY = O
aV:
	bZ = bi
	P = bY
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	if dP != 0 {
		goto aX
	}
	aD = ab + 12
aY:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(bh == 1) != 0 {
		goto aZ
	}
	aE = aD
a0:
	dT = m.G1
	if dT == 0 {
		goto a1
	}
	bj = P
a2:
	dW = m.G1
	if dW == 0 {
		ac = bj
		goto b
	}
	b1 = bj
a3:
	dX = m.G1
	if dX == 0 {
		goto a4
	}
	b4 = b1
a5:
	ac = b4
b:
	dZ = m.G1
	if dZ != 0 {
		goto a6
	}
	b5 = ac - G
a7:
	bk = b5
g:
	d0 = m.G1
	if d0 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ea = m.G1
	if ea == 1 {
		g = aA
		h = L
		i = bf
		j = J
		k = K
		l = av
		n = aw
		o = ax
		p = ay
		q = az
		r = 7
		goto a
	}
	aH = b9
	goto al
aK:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 24
	du = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(N)))
	dw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(N)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(N)+20))
	aC = dv
	G = dw
	z = dx
	bg = dy
	bS = dz
	bT = dA
	goto aL
i:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = b8
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = ab
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 24
	b9 = 0
	goto h
aM:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bh = dH
	goto aN
aO:
	dJ = m.G0
	bU = dJ - 16
	m.G0 = bU
	bV = 0
	O = bV
	bW = base.B2i32(G == bV)
	ab = bU
	goto aP
aQ:
	if bW != 0 {
		bk = O
		goto g
	}
	if uint32(z) <= uint32(G) {
		bk = O
		goto g
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	dM = Fn9645(m, aC)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		b6 = aC
		b7 = O
		b8 = 0
		goto i
	}
	bi = dM
	goto aT
aU:
	if bi != 0 {
		b1 = O
		goto a3
	}
	bY = G
	goto aV
aX:
	aD = bZ
	goto aY
aZ:
	m.StepsLeft = b - 1
	dR = Fn4670(m, P, z, aD, bg)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	dS = m.G1
	if dS == b0 {
		b6 = aD
		b7 = P
		b8 = b0
		goto i
	}
	aE = dR
	goto a0
a1:
	if uint32(aE-9) < 5 {
		goto j
	}
	if aE == 0 {
		goto j
	}
	if aE != 32 {
		ac = P
		goto b
	}
j:
	dU = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	aF = P + dU
	dV = base.B2i32(uint32(aF) < uint32(z))
	if uint32(aF) < uint32(z) {
		bZ = dV
		P = aF
		goto aW
	}
	bj = aF
	goto a2
a4:
	aG = G
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if b2 != 0 {
		goto ba
	}
bb:
	b3 = aG + 1
	if b3 != z {
		aG = b3
		goto a9
	}
	b4 = z
	goto a5
ba:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[68]))))
	if dY == 0 {
		ac = aG
		goto b
	}
	goto bb
a6:
	b5 = ac
	goto a7
a8:
	m.G0 = ab + 16
	b9 = bk
	goto h
am:
	aI = J
	goto an
ao:
	m.StepsLeft = b - 1
	ed = Fn9916(m, c, aI, L, K)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		g = aA
		h = L
		i = aH
		j = aI
		k = K
		l = av
		n = aw
		o = ax
		p = ay
		q = az
		r = 8
		goto a
	}
	ca = ed
	goto ap
aq:
	ad = cb
	goto ar
as:
	if ad != 0 {
		aR = aJ
		T = S
		goto c
	}
	if 0 < R {
		aR = aJ
		T = S
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, _consts[8]))
	aQ = eh
	goto at
au:
	m.StepsLeft = b - 1
	ej = Fn9591(m, aQ, c)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		g = aQ
		h = R
		i = S
		j = ad
		k = aK
		l = aL
		n = aM
		o = aN
		p = aO
		q = aP
		r = 9
		goto a
	}
	bl = ej
	goto av
ax:
	aS = aR
	goto ay
az:
	m.StepsLeft = b - 1
	eo = Fn9672(m, c, T, aS)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		g = aS
		h = R
		i = T
		j = ad
		k = aK
		l = aL
		n = aM
		o = aN
		p = aO
		q = aP
		r = 10
		goto a
	}
	aT = eo
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn9652(m, aT, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		g = aS
		h = R
		i = aT
		j = ad
		k = aK
		l = aL
		n = aM
		o = aN
		p = aO
		q = aP
		r = 11
		goto a
	}
	goto aC
aD:
	m.G0 = d + 288
	m.StepsLeft = b
	return cc
}
func Fn9906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bW, bX, bY, bZ, b0, d, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, e, I, z, ac, aZ, aC, aD, a0, T, J, j, k, cd int32
	var ce, cf, cg, ch, ci, cj, h, ck, cl, a1, cm, ad, A, cn, a2, a3 int32
	var co, cp, U, cq, aE, cr, a4, cs, ct, cu, K, cv, B, cw, cx, cy int32
	var cz, a5, cA, cB, aF, cC, a6, cD, aG, cE, cF, a7, L, cG, cH, a8 int32
	var cI, cJ, a9, ba, aH, cK, cL, l, cM, cN, cO, bb, cP, bc, bd, cQ int32
	var cR, ae, aI, be, C, f, aJ, c, af, cS, cT, bf, bg, ag, ah, cU int32
	var bh, cV, cW, bi, cX, bj, ai, cY, bk, bl, cZ, c0, aK, bm, aj, V int32
	var W, c1, bn, c2, c3, aL, ak, X, c4, c5, c6, c7, c8, c9, aM, da int32
	var db, dc, al, aN, aO, dd, de, df, dg, dh, di, dj, dk, bo, dl, dm int32
	var bp, dn, do, dp, dq, dr, ds, dt, aP, du, dv, dw, bq, dx, aQ, dy int32
	var br, bs, dz, bt, Y, D, E, F, dA, am, dB, an, bu, G, aR, dC int32
	var bv, dD, dE, dF, dG, dH, bw, dI, dJ, ao, bx, dK, dL, dM, dN, dO int32
	var dP, dQ, by, dR, dS, aS, dT, bz, dU, dV, bA, dW, dX, dY, dZ, d0 int32
	var d1, d2, bB, d3, d4, d5, bC, d6, H, d7, ap, d8, bD, bE, N, O int32
	var P, Q, bF, R, n, bG, d9, ea, aT, eb, aU, ec, ed, bH, bI, bJ int32
	var ee, ef, aV, bK, eg, aq, Z, eh, ei, ej, ar, ek, el, aa, ab, em int32
	var en, eo, aW, ep, bL, aX, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var eq, as, at, S, au, av, aw, ax, ay, az, er, aA, es, et, eu, aB int32
	var ev, ew, aY, ex, o, p, q, r, s, t, u, v, w, x, y, ey int32
	var ez, eA, eB, eC, eD, g, eE, eF, eG int32
	i = 0
	bW = m.G1
	if bW == 2 {
		goto m
	}
	e = l0
	I = l1
	z = l2
	ac = l3
	aZ = i
	aC = i
	aD = i
	a0 = i
	T = i
	J = i
	j = i
	k = i
n:
	cd = m.G1
	if cd == 2 {
		goto o
	}
	h = i
p:
	ck = m.G1
	if ck == 0 {
		goto q
	}
	ad = aZ
	A = a0
r:
	cn = m.G1
	a2 = 0
	if base.B2i32(cn == a2)|base.B2i32(h == a2) != 0 {
		goto s
	}
	U = ac
t:
	cq = m.G1
	if cq != 0 {
		goto u
	}
	aE = base.B2i32(0 <= U)
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	C = I
	f = U
	aJ = aE
	c = aC
	af = aD
x:
	cS = m.G1
	if cS == 0 {
		goto y
	}
	ag = aJ
	ah = af
z:
	cU = m.G1
	if ah != 0 {
		goto A
	}
	bh = 1
B:
	if bh != 0 {
		goto C
	}
	ai = ag
D:
	cY = m.G1
	if cY == 0 {
		goto E
	}
	aj = ai
	V = ah
	W = T
F:
	c1 = m.G1
	if c1 == 0 {
		goto G
	}
	ak = aj
	X = J
H:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
	aQ = ak
J:
	dy = m.G1
	if dy == 0 {
		goto K
	}
	br = aQ
	bs = X
L:
	dz = m.G1
	if dz != 0 {
		goto M
	}
	bt = f + 1
N:
	Y = bt
	D = V
	E = W
	F = bs
d:
	dA = m.G1
	if dA == 0 {
		goto O
	}
	am = z
P:
	dB = m.G1
	if dB == 0 {
		goto Q
	}
	G = am
	aR = Y
R:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
	H = aR
T:
	d7 = m.G1
	if d7 != 0 {
		goto U
	}
	ap = base.B2i32(G < 2)
V:
	d8 = m.G1
	if d8 == 0 {
		goto W
	}
	bD = G
	bE = f
	N = E
	O = F
	P = j
	Q = k
X:
	bF = ap
	R = bD
	n = bE
	bG = D
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = m.G1
	if d9 == 0 {
		goto Z
	}
	aT = bF
aa:
	eb = m.G1
	if eb == 0 {
		goto ab
	}
	aq = aT
	Z = bG
ac:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(h == 4) != 0 {
		goto ad
	}
	ar = aq
ae:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(h == 5) != 0 {
		goto af
	}
ag:
	aa = ar
	ab = Z
e:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(h == 6) != 0 {
		goto ah
	}
	aW = aa
ai:
	ep = m.G1
	if ep == 0 {
		goto aj
	}
	bM = R
	bN = n
ak:
	bO = aW
	bP = bM
	bQ = bN
	bR = ab
	bS = N
	bT = O
	bU = P
	bV = Q
al:
	eq = m.G1
	if eq == 0 {
		goto am
	}
	as = bO
	at = bP
	S = bQ
	au = H
	av = bR
	aw = bS
	ax = bT
	ay = bU
	az = bV
f:
	er = m.G1
	if er != 0 {
		goto an
	}
	aA = as - S
ao:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(h == 7) != 0 {
		goto ap
	}
	aB = au
aq:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(h == 8) != 0 {
		goto ar
	}
as:
	aY = aB
g:
	ex = m.G1
	if ex == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 48
	b0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = b1
	I = cc
	z = b2
	ac = b3
	aZ = b4
	aC = b5
	aD = b6
	a0 = b7
	T = b8
	J = b9
	j = ca
	k = cb
	goto n
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = y
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = x
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 48
	m.StepsLeft = b
	return 0
o:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	h = cj
	goto p
q:
	cl = m.G0
	a1 = cl - 16
	m.G0 = a1
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	ad = cm
	A = a1
	goto r
s:
	a3 = 0
	m.StepsLeft = b - 1
	co = Fn9907(m, I, e, ad, ac, a3)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		o = I
		p = z
		q = ac
		r = ad
		s = aC
		t = aD
		u = T
		v = J
		w = j
		x = k
		y = a3
		goto a
	}
	U = co
	goto t
u:
	aE = ad
	goto v
w:
	if aE == 0 {
		goto au
	}
	a4 = 2
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a4
	cs = *(*int32)(unsafe.Add(a, uint32(I)))
	if cs&31 == 5 {
		goto av
	}
	cu = m.G0
	K = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(cu-16)+12)) = K
	cv = *(*int32)(unsafe.Add(a, uint32(K+8)))
	B = cv
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(B)))
	if cw != 0 {
		goto ax
	}
ay:
	cy = *(*int32)(unsafe.Add(a, uint32(B+16)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz&2147418113 == 1717960705 {
		goto az
	}
	a5 = B + 28
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	cB = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if uint32(a5) < uint32(cA+cB<<2) {
		B = a5
		goto aw
	}
b:
	a9 = K + 68
aA:
	ba = 2
	aH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if aH == 0 {
		l = ba
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cK&126976 != 8192 {
		l = ba
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	l = cL
h:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if cM&32 != 0 {
		goto aB
	}
	bb = l + 36
	cP = *(*int32)(unsafe.Add(a, uint32(l+28)))
	bc = bb
	bd = bb + cP<<2
aC:
	cQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	cR = *(*int32)(unsafe.Add(a, uint32(bc)))
	ae = cQ
	aI = cR
	be = l
aD:
	C = ae
	f = aI
	aJ = ae
	c = be
	af = base.B2i32(aI != ae)
	goto x
au:
	aY = 2
	goto g
av:
	ct = *(*int32)(unsafe.Add(a, uint32(I+12)))
	ae = U + ct
	aI = U
	be = a4
	goto aD
i:
	a9 = L - 8
	goto aA
c:
	cG = *(*int32)(unsafe.Add(a, uint32(K - -64)))
	if cG == L {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(L)))
	a8 = 5
	if cH&a8 != a8 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(L+4)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+1)))
	if cJ&1 == 0 {
		goto i
	}
	goto b
az:
	cF = *(*int32)(unsafe.Add(a, uint32(B+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(cF+4)))
	if a7 == 0 {
		goto b
	}
	L = a7
	goto c
aE:
	aF = *(*int32)(unsafe.Add(a, uint32(B+16)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cC&2 != 0 {
		L = aF
		goto c
	}
	a6 = aF
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(a6-4)))
	aG = cD & -4
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if cE&2 == 0 {
		a6 = aG
		goto aF
	}
	L = aG
	goto c
ax:
	cx = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if cx != 0 {
		goto aE
	}
	goto ay
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(l+44)))
	cO = *(*int32)(unsafe.Add(a, uint32(l+48)))
	bc = cN
	bd = cO
	goto aC
y:
	if af != 0 {
		Y = aJ
		D = af
		E = T
		F = J
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = 127
	bg = int32(uint32(cT)>>22) & bf
	ag = bg
	ah = base.B2i32(bg != bf)
	goto z
A:
	bh = cU
	goto B
C:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 1) != 0 {
		goto aG
	}
	bj = ag
aH:
	ai = bj
	goto D
aG:
	m.StepsLeft = b - 1
	cW = Fn4623(m, e)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cX = m.G1
	if cX == bi {
		o = C
		p = z
		q = f
		r = ag
		s = c
		t = ah
		u = T
		v = J
		w = j
		x = k
		y = bi
		goto a
	}
	bj = cW
	goto aH
E:
	bk = 0
	if ai < bk {
		aK = bk
		goto j
	}
	bl = ai & 16777215
	cZ = *(*int32)(unsafe.Add(a, _consts[64]))
	if cZ <= bl {
		aK = 0
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bl<<4)+uint32(_consts[65])))
	aK = c0
j:
	bm = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aj = base.B2i32(bm <= f)
	V = aK
	W = bm
	goto F
G:
	if aj != 0 {
		br = aj
		bs = J
		goto L
	}
	bn = e + 16
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if c2&32 != 0 {
		goto aI
	}
	aL = bn
aJ:
	ak = aL + W
	X = f + aL
	goto H
aI:
	c3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	aL = c3
	goto aJ
I:
	c5 = m.G1
	if c5 == 2 {
		goto aK
	}
	al = X
	aN = ak
	aO = V
aL:
	dd = m.G1
	de = m.G1
	if de == 2 {
		goto aM
	}
	bo = 0
aN:
	if base.B2i32(dd == 0)|base.B2i32(bo == 0) != 0 {
		goto aO
	}
	bp = al
aP:
	dn = m.G1
	if dn == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dx = m.G1
	if dx == 1 {
		o = C
		p = z
		q = f
		r = ak
		s = c
		t = V
		u = W
		v = X
		w = j
		x = k
		y = 2
		goto a
	}
	aQ = bq
	goto J
aK:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(aM)))
	db = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	al = da
	aN = db
	aO = dc
	goto aL
aR:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = al
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	bq = 0
	goto k
aM:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bo = dk
	goto aN
aO:
	m.StepsLeft = b - 1
	dl = Fn8988(m, al, aN, aO)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aR
	}
	bp = dl
	goto aP
aQ:
	bq = bp
	goto k
K:
	Y = f + aQ
	D = V
	E = W
	F = X
	goto d
M:
	bt = br
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	am = base.B2i32(c == 2)
	goto P
Q:
	if am != 0 {
		as = C
		at = am
		S = f
		au = Y
		av = D
		aw = E
		ax = F
		ay = j
		az = k
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bu = base.B2i32(an == 1)
	if an == 1 {
		as = C
		at = an
		S = f
		au = bu
		av = D
		aw = E
		ax = F
		ay = j
		az = k
		goto f
	}
	G = an
	aR = bu
	goto R
S:
	bv = 0
	dD = m.G1
	if dD == 2 {
		goto aS
	}
	ao = G
	bx = bv
aT:
	dK = m.G1
	if dK == 2 {
		goto aU
	}
	by = bv
aV:
	dR = m.G1
	if dR == 0 {
		goto aW
	}
	aS = bx
aX:
	dT = m.G1
	bz = 0
	if base.B2i32(dT == bz)|base.B2i32(by == bz) != 0 {
		goto aY
	}
	bA = ao
aZ:
	dW = m.G1
	if dW == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d6 = m.G1
	if d6 == 1 {
		o = C
		p = G
		q = f
		r = aR
		s = c
		t = D
		u = E
		v = F
		w = j
		x = k
		y = 3
		goto a
	}
	H = bC
	goto T
aS:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 8
	dH = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(bw)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ao = dI
	bx = dJ
	goto aT
a1:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ao
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aS
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 8
	bC = 0
	goto l
aU:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	by = dQ
	goto aV
aW:
	dS = *(*int32)(unsafe.Add(a, _consts[39]))
	aS = dS
	goto aX
aY:
	m.StepsLeft = b - 1
	dU = Fn4026(m, aS, ao)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto a1
	}
	bA = dU
	goto aZ
a0:
	bC = bA
	goto l
U:
	ap = C
	goto V
W:
	if ap != 0 {
		bO = ap
		bP = G
		bQ = f
		bR = D
		bS = E
		bT = F
		bU = j
		bV = k
		goto al
	}
	bD = G - 1
	bE = 40
	N = c + 44
	O = c + 36
	P = c + 28
	Q = c + 48
	goto X
Z:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aT = ea & 32
	goto aa
ab:
	if aT == 0 {
		goto a2
	}
	ed = *(*int32)(unsafe.Add(a, uint32(N)))
	bH = *(*int32)(unsafe.Add(a, uint32(n+ed-36)))
	bI = 0
	bJ = base.B2i32(bI <= bH)
	if bJ == bI {
		goto a3
	}
	ee = *(*int32)(unsafe.Add(a, uint32(Q)))
	aV = bH
	bK = ee
a4:
	eg = *(*int32)(unsafe.Add(a, uint32(bK+n-36)))
	aq = aV
	Z = eg - aV
	goto ac
a5:
	ef = *(*int32)(unsafe.Add(a, uint32(P)))
	aV = aU
	bK = O + ef<<2
	goto a4
a2:
	aU = *(*int32)(unsafe.Add(a, uint32(n+c)))
	ec = base.B2i32(0 <= aU)
	if 0 <= aU {
		goto a5
	}
	aa = 2
	ab = ec
	goto e
a3:
	aa = 2
	ab = bJ
	goto e
ad:
	m.StepsLeft = b - 1
	ei = Fn9672(m, e, aq, Z)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		o = aq
		p = R
		q = n
		r = H
		s = c
		t = Z
		u = N
		v = O
		w = P
		x = Q
		y = 4
		goto a
	}
	ar = ei
	goto ae
af:
	m.StepsLeft = b - 1
	Fn9652(m, ar, e)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		o = ar
		p = R
		q = n
		r = H
		s = c
		t = Z
		u = N
		v = O
		w = P
		x = Q
		y = 5
		goto a
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	en = Fn4046(m, H, aa)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		o = aa
		p = R
		q = n
		r = H
		s = c
		t = ab
		u = N
		v = O
		w = P
		x = Q
		y = 6
		goto a
	}
	aW = en
	goto ai
aj:
	bL = n + 4
	aX = R - 1
	if aX != 0 {
		bF = aW
		R = aX
		n = bL
		bG = ab
		goto Y
	}
	bM = aX
	bN = bL
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = A + 12
	aY = H
	goto g
an:
	aA = as
	goto ao
ap:
	m.StepsLeft = b - 1
	et = Fn9672(m, e, S, aA)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		o = aA
		p = at
		q = S
		r = au
		s = c
		t = av
		u = aw
		v = ax
		w = ay
		x = az
		y = 7
		goto a
	}
	aB = et
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn9652(m, aB, e)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		o = aA
		p = at
		q = S
		r = aB
		s = c
		t = av
		u = aw
		v = ax
		w = ay
		x = az
		y = 8
		goto a
	}
	goto as
at:
	m.G0 = A + 16
	m.StepsLeft = b
	return aY
}
func Fn9914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, co, cp, cq, cr, cs, e, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, f, c, y, t, aJ, S, u, aK, be, I, bf, q, cF int32
	var cG, cH, cI, cJ, cK, cL, g, cM, cN, bg, cO, T, z, cP, bh, U int32
	var V, cQ, bi, bj, W, aL, cR, bk, aM, cS, bl, cT, cU, X, cV, bm int32
	var bn, bo, cW, cX, aN, cY, cZ, c0, bp, Y, Z, aa, c1, c2, bq, c3 int32
	var aO, c4, c5, br, bs, v, aP, A, c6, c7, bt, J, K, c8, B, c9 int32
	var da, db, ab, dc, ac, dd, bu, aQ, L, bv, aR, C, de, d, r, df int32
	var dg, dh, w, di, ad, dj, ae, dk, bw, bx, dl, by, dm, dn, do, dp int32
	var dq, bz, dr, ds, af, bA, dt, du, dv, dw, dx, dy, dz, bB, dA, dB int32
	var ag, dC, bC, aS, dD, dE, E, dF, bD, dG, bE, dH, dI, dJ, dK, dL int32
	var dM, bF, dN, dO, dP, bG, dQ, bH, bI, s, dR, ah, dS, x, dT, aT int32
	var dU, dV, dW, dX, dY, ai, dZ, d0, d1, d2, aU, aj, bJ, bK, d3, d4 int32
	var d5, d6, d7, d8, d9, bL, ea, eb, aV, aW, ak, ec, bM, ed, ee, bN int32
	var ef, eg, bO, eh, ei, ej, ek, el, em, al, en, eo, ep, bP, eq, am int32
	var er, es, bQ, N, et, aX, eu, ev, ew, ex, ey, an, ez, eA, eB, eC int32
	var aY, ao, bR, bS, eD, eE, eF, eG, eH, eI, eJ, bT, eK, eL, aZ, a0 int32
	var ap, eM, bU, eN, eO, bV, eP, eQ, bW, eR, eS, eT, eU, eV, eW, aq int32
	var eX, eY, eZ, bX, e0, ar, e1, bY, bZ, O, b0, e2, b1, b2, as, at int32
	var e3, a1, e4, e5, e6, e7, e8, au, e9, fa, fb, fc, a2, av, b3, b4 int32
	var fd, fe, ff, fg, fh, fi, fj, b5, fk, fl, a3, a4, aw, fm, b6, fn int32
	var fo, b7, fp, fq, b8, fr, fs, ft, fu, fv, fw, ax, fx, fy, fz, b9 int32
	var fA, ay, fB, ca, cb, F, G, H, fC, cc, cd, ce, az, P, Q, fD int32
	var aA, fE, fF, fG, aB, fH, cf, aC, aD, R, aE, aF, fI, cg, aG, a5 int32
	var a6, a7, a8, fJ, ch, a9, ba, bb, bc, fK, fL, fM, aH, aI, fN, fO int32
	var fP, ci, cj, ck, cl, cm, cn, fQ, fR, fS, bd, fT, fU, fV, i, j int32
	var k, l, n, o, p, fW, fX, fY, fZ, f0, f1, h, f2, f3, f4 int32
	D = 0
	co = m.G1
	if co == 2 {
		goto k
	}
	f = l0
	c = l1
	y = l2
	t = l3
	aJ = l4
	S = l5
	u = l6
	aK = D
	be = D
	I = D
	bf = D
	q = D
l:
	cF = m.G1
	if cF == 2 {
		goto m
	}
	g = D
n:
	cM = m.G1
	if cM == 0 {
		goto o
	}
	T = be
	z = bf
p:
	cP = m.G1
	if cP == 0 {
		goto q
	}
	U = aK
	V = T
r:
	cQ = m.G1
	if cQ == 0 {
		goto s
	}
	W = U
	aL = V
t:
	cR = m.G1
	if W != 0 {
		goto u
	}
	bk = 1
v:
	aM = 0
	cS = m.G1
	if base.B2i32(cS == aM)|base.B2i32(g == aM) != 0 {
		goto w
	}
	bl = aM
x:
	if bl != 0 {
		goto y
	}
	X = aL
z:
	cV = m.G1
	if cV == 0 {
		goto A
	}
	Y = W
	Z = X
	aa = I
B:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	aO = Y
D:
	c4 = m.G1
	if c4 == 0 {
		goto E
	}
	bs = Z
F:
	v = aO
	aP = bs
	A = aa
G:
	c6 = m.G1
	if c6 == 0 {
		goto H
	}
	J = f
	K = aP
I:
	c8 = m.G1
	if c8 == 0 {
		goto J
	}
	B = K
K:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	ab = v
M:
	dc = m.G1
	if dc != 0 {
		goto N
	}
	ac = base.B2i32(ab == 0)
O:
	dd = m.G1
	if dd == 0 {
		goto P
	}
	bu = ac
Q:
	aQ = bu
	L = ab
	bv = B
	aR = A
	C = q
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto S
	}
	d = aQ
	r = bv
T:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 3) != 0 {
		goto U
	}
	w = L
V:
	di = m.G1
	if di != 0 {
		goto W
	}
	ad = base.B2i32(uint32(w) < 256)
X:
	dj = m.G1
	if dj == 0 {
		goto Y
	}
	ae = ad
Z:
	dk = m.G1
	if dk|ae == 0 {
		goto aa
	}
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
	bH = ae
ac:
	bI = w
	s = bH
ad:
	dR = m.G1
	if dR != 0 {
		goto ae
	}
	ah = base.B2i32(S == 0)
af:
	dS = m.G1
	if dS == 0 {
		goto ag
	}
	x = ah
ah:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 5) != 0 {
		goto ai
	}
	am = C
aj:
	er = m.G1
	if er == 0 {
		goto ak
	}
	N = am
al:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(g == 6) != 0 {
		goto am
	}
	ar = s
an:
	e1 = m.G1
	if e1 == 0 {
		goto ao
	}
	bZ = x
	O = ar
	b0 = N
ap:
	e2 = m.G1
	if e2 == 0 {
		goto aq
	}
	as = bZ
	at = b0
ar:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(g == 7) != 0 {
		goto as
	}
	ay = O
at:
	fB = m.G1
	if fB == 0 {
		goto au
	}
	cb = ay
av:
	F = as
	G = cb
	H = at
b:
	fC = m.G1
	if fC == 0 {
		goto aw
	}
	ce = F
ax:
	az = ce
	P = G
	Q = H
d:
	fD = m.G1
	if fD != 0 {
		goto ay
	}
	aA = d
az:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 8) != 0 {
		goto aA
	}
	aB = az
aB:
	fH = m.G1
	if aB != 0 {
		goto aC
	}
	cf = 1
aD:
	if cf == 0 {
		aQ = d
		L = aB
		bv = aA
		aR = P
		C = Q
		goto R
	}
	aC = d
	aD = aB
	R = aA
	aE = P
	aF = Q
c:
	fI = m.G1
	if fI != 0 {
		goto aE
	}
	cg = y - R
aF:
	aG = cg
	a5 = aD
	a6 = R
	a7 = aE
	a8 = aF
e:
	fJ = m.G1
	if fJ == 0 {
		goto aG
	}
	ch = aG
	a9 = a5
	ba = a6
	bb = a7
	bc = a8
aH:
	fK = m.G1
	if fK == 0 {
		goto aI
	}
	aH = ch
	aI = c
aJ:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(g == 9) != 0 {
		goto aK
	}
aL:
	fP = m.G1
	if fP == 0 {
		goto aM
	}
	ci = aH
	cj = aI
	ck = a9
	cl = ba
	cm = bb
	cn = bc
aN:
	fQ = m.G1
	if fQ == 0 {
		goto aO
	}
	bd = ci
aP:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(g == 10) != 0 {
		goto aQ
	}
aR:
	fV = m.G1
	if fV == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 48
	cs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ct
	c = cE
	y = cu
	t = cv
	aJ = cw
	S = cx
	u = cy
	aK = cz
	be = cA
	I = cB
	bf = cC
	q = cD
	goto l
a:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = p
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = o
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 48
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
	g = cL
	goto n
o:
	cN = m.G0
	bg = cN - 32
	m.G0 = bg
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(t+71))))
	T = cO & 1
	z = bg
	goto p
q:
	if T != 0 {
		ch = f
		a9 = aK
		ba = T
		bb = I
		bc = q
		goto aH
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	U = bh & 3145728
	V = bh
	goto r
s:
	if U != 0 {
		v = U
		aP = V
		A = I
		goto G
	}
	bi = 127
	bj = int32(uint32(V)>>22) & bi
	W = base.B2i32(bj != bi)
	aL = bj
	goto t
u:
	bk = cR
	goto v
w:
	bl = bk
	goto x
y:
	m.StepsLeft = b - 1
	cT = Fn4623(m, f)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		i = f
		j = c
		k = W
		l = aL
		n = I
		o = q
		p = 0
		goto a
	}
	X = cT
	goto z
A:
	bm = f + 16
	bn = 0
	if X < bn {
		aN = bn
		goto f
	}
	bo = X & 16777215
	cW = *(*int32)(unsafe.Add(a, _consts[64]))
	if cW <= bo {
		aN = 0
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bo<<4)+uint32(_consts[65])))
	aN = cX
f:
	cY = *(*int32)(unsafe.Add(a, uint32(f+12)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cZ&32 != 0 {
		goto aT
	}
	bp = bm
aU:
	Y = bp
	Z = aN
	aa = cY
	goto B
aT:
	c0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	bp = c0
	goto aU
C:
	m.StepsLeft = b - 1
	c2 = Fn9573(m, Y, aa, Z)
	a = m.M
	b = m.StepsLeft
	bq = 1
	c3 = m.G1
	if c3 == bq {
		i = f
		j = c
		k = Y
		l = Z
		n = aa
		o = q
		p = bq
		goto a
	}
	aO = c2
	goto D
E:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	br = c5&-3145729 | aO
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	bs = br
	goto F
H:
	c7 = base.B2i32(v == 3145728)
	if v == 3145728 {
		ci = c7
		cj = c
		ck = v
		cl = aP
		cm = A
		cn = q
		goto aN
	}
	bt = 0
	J = bt
	K = base.B2i32(c == bt)
	goto I
J:
	if K != 0 {
		aG = J
		a5 = v
		a6 = K
		a7 = A
		a8 = q
		goto e
	}
	if uint32(y) <= uint32(c) {
		aG = J
		a5 = v
		a6 = K
		a7 = A
		a8 = q
		goto e
	}
	B = y
	goto K
L:
	m.StepsLeft = b - 1
	da = Fn8992(m, t, c, B, B)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		i = J
		j = c
		k = v
		l = B
		n = A
		o = q
		p = 2
		goto a
	}
	ab = da
	goto M
N:
	ac = J
	goto O
P:
	if ac != 0 {
		aC = ac
		aD = ab
		R = B
		aE = A
		aF = q
		goto c
	}
	bu = B
	goto Q
S:
	d = L
	r = aQ
	goto T
U:
	m.StepsLeft = b - 1
	dg = Fn4670(m, L, y, 0, t)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		i = d
		j = c
		k = L
		l = r
		n = aR
		o = C
		p = 3
		goto a
	}
	w = dg
	goto V
W:
	ad = aR
	goto X
Y:
	if ad != 0 {
		F = w
		G = ad
		H = C
		goto b
	}
	ae = base.B2i32(1073741823 < uint32(w))
	goto Z
aa:
	bw = 1
	bx = w << (uint(bw) % 32)
	bI = bx
	s = bx | bw
	goto ad
ab:
	by = 0
	dm = m.G1
	if dm == 2 {
		goto aV
	}
	af = w
	bA = by
aW:
	dt = m.G1
	if dt == 2 {
		goto aX
	}
	bB = by
aY:
	dA = m.G1
	if dA == 0 {
		goto aZ
	}
	ag = bA
a0:
	dC = m.G1
	bC = 0
	if base.B2i32(dC == bC)|base.B2i32(bB == bC) != 0 {
		goto a1
	}
	E = ag
a2:
	dF = m.G1
	if dF == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dQ = m.G1
	if dQ == 1 {
		i = d
		j = c
		k = w
		l = r
		n = ae
		o = C
		p = 4
		goto a
	}
	bH = bG
	goto ac
aV:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 8
	dq = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(bz)))
	ds = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	af = dr
	bA = ds
	goto aW
a4:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = af
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = ag
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 8
	bG = 0
	goto g
aX:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bB = dz
	goto aY
aZ:
	dB = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = dB
	goto a0
a1:
	aS = 1
	m.StepsLeft = b - 1
	dD = Fn4236(m, ag, aS, aS)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == aS {
		goto a4
	}
	E = dD
	goto a2
a3:
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if bD&16384 != 0 {
		goto a5
	}
	dG = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = af
	bE = 1
a6:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = bE
	bG = E
	goto g
a5:
	*(*int32)(unsafe.Add(a, uint32(E))) = bD&-16744449 | 32768
	bE = af
	goto a6
ae:
	ah = bI
	goto af
ag:
	if ah != 0 {
		bZ = ah
		O = s
		b0 = C
		goto ap
	}
	x = 256
	goto ah
ai:
	aT = 0
	dU = m.G1
	if dU == 2 {
		goto a7
	}
	aU = S
	aj = s
	bJ = aT
	bK = aT
a8:
	d3 = m.G1
	if d3 == 2 {
		goto a9
	}
	bL = aT
ba:
	ea = m.G1
	if ea == 0 {
		goto bb
	}
	aW = bJ
	ak = bK
bc:
	ec = m.G1
	bM = 0
	if base.B2i32(ec == bM)|base.B2i32(bL == bM) != 0 {
		goto bd
	}
	bN = aj
be:
	ef = m.G1
	if ef == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eq = m.G1
	if eq == 1 {
		i = d
		j = c
		k = x
		l = r
		n = s
		o = C
		p = 5
		goto a
	}
	am = bP
	goto aj
a7:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 16
	dY = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aU = dZ
	aj = d0
	bJ = d2
	bK = d1
	goto a8
bg:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aU
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aW
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	bP = 0
	goto h
a9:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bL = d9
	goto ba
bb:
	eb = m.G0
	aV = eb - 16
	m.G0 = aV
	aW = aV + 12
	ak = aV
	goto bc
bd:
	m.StepsLeft = b - 1
	ed = Fn6050(m, aU, aj, aW)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto bg
	}
	bN = ed
	goto be
bf:
	eg = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	m.G0 = ak + 16
	if bN != 0 {
		goto bh
	}
	bO = 2
bi:
	bP = bO
	goto h
bh:
	bO = eg
	goto bi
ak:
	es = base.B2i32(am == 2)
	if am == 2 {
		F = x
		G = s
		H = es
		goto b
	}
	bQ = base.B2i32(u == 0)
	if u == 0 {
		az = x
		P = s
		Q = bQ
		goto d
	}
	N = bQ
	goto al
am:
	aX = 0
	eu = m.G1
	if eu == 2 {
		goto bj
	}
	aY = u
	ao = s
	bR = aX
	bS = aX
bk:
	eD = m.G1
	if eD == 2 {
		goto bl
	}
	bT = aX
bm:
	eK = m.G1
	if eK == 0 {
		goto bn
	}
	a0 = bR
	ap = bS
bo:
	eM = m.G1
	bU = 0
	if base.B2i32(eM == bU)|base.B2i32(bT == bU) != 0 {
		goto bp
	}
	bV = ao
bq:
	eP = m.G1
	if eP == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e0 = m.G1
	if e0 == 1 {
		i = d
		j = c
		k = x
		l = r
		n = s
		o = N
		p = 6
		goto a
	}
	ar = bX
	goto an
bj:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 16
	ey = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(an)))
	eA = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(an)+12))
	aY = ez
	ao = eA
	bR = eC
	bS = eB
	goto bk
bs:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a0
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 16
	bX = 0
	goto i
bl:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bT = eJ
	goto bm
bn:
	eL = m.G0
	aZ = eL - 16
	m.G0 = aZ
	a0 = aZ + 12
	ap = aZ
	goto bo
bp:
	m.StepsLeft = b - 1
	eN = Fn6050(m, aY, ao, a0)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bs
	}
	bV = eN
	goto bq
br:
	eQ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	m.G0 = ap + 16
	if bV != 0 {
		goto bt
	}
	bW = 2
bu:
	bX = bW
	goto i
bt:
	bW = eQ
	goto bu
ao:
	bY = base.B2i32(ar != 2)
	if ar != 2 {
		F = x
		G = bY
		H = N
		goto b
	}
	az = x
	P = bY
	Q = N
	goto d
aq:
	b1 = 256
	b2 = base.B2i32(u == 0)
	if u == 0 {
		F = b1
		G = O
		H = b2
		goto b
	}
	as = b1
	at = b2
	goto ar
as:
	a1 = 0
	e4 = m.G1
	if e4 == 2 {
		goto bv
	}
	a2 = u
	av = O
	b3 = a1
	b4 = a1
bw:
	fd = m.G1
	if fd == 2 {
		goto bx
	}
	b5 = a1
by:
	fk = m.G1
	if fk == 0 {
		goto bz
	}
	a4 = b3
	aw = b4
bA:
	fm = m.G1
	b6 = 0
	if base.B2i32(fm == b6)|base.B2i32(b5 == b6) != 0 {
		goto bB
	}
	b7 = av
bC:
	fp = m.G1
	if fp == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fA = m.G1
	if fA == 1 {
		i = d
		j = c
		k = as
		l = r
		n = O
		o = at
		p = 7
		goto a
	}
	ay = b9
	goto at
bv:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 16
	e8 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(au)))
	fa = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(au)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(au)+12))
	a2 = e9
	av = fa
	b3 = fc
	b4 = fb
	goto bw
bE:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = a4
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 16
	b9 = 0
	goto j
bx:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	b5 = fj
	goto by
bz:
	fl = m.G0
	a3 = fl - 16
	m.G0 = a3
	a4 = a3 + 12
	aw = a3
	goto bA
bB:
	m.StepsLeft = b - 1
	fn = Fn6050(m, a2, av, a4)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		goto bE
	}
	b7 = fn
	goto bC
bD:
	fq = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	m.G0 = aw + 16
	if b7 != 0 {
		goto bF
	}
	b8 = 2
bG:
	b9 = b8
	goto j
bF:
	b8 = fq
	goto bG
au:
	ca = base.B2i32(ay != 2)
	if ay != 2 {
		aC = d
		aD = as
		R = r
		aE = ca
		aF = at
		goto c
	}
	cb = ca
	goto av
aw:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+F))))
	cd = base.B2i32(cc == 0)
	if cc == 0 {
		aC = d
		aD = cd
		R = r
		aE = G
		aF = H
		goto c
	}
	ce = cd
	goto ax
ay:
	aA = r
	goto az
aA:
	m.StepsLeft = b - 1
	fF = Fn8992(m, t, c, d, y)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		i = d
		j = c
		k = az
		l = aA
		n = P
		o = Q
		p = 8
		goto a
	}
	aB = fF
	goto aB
aC:
	cf = fH
	goto aD
aE:
	cg = aC
	goto aF
aG:
	m.G0 = z + 32
	m.StepsLeft = b
	return aG
aI:
	fL = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = fL
	fM = *(*int32)(unsafe.Add(a, _consts[67]))
	aH = fM
	aI = z + 16
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5099(m, aH, 25205651, aI)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		i = aH
		j = aI
		k = a9
		l = ba
		n = bb
		o = bc
		p = 9
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	fR = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(z))) = fR
	fS = *(*int32)(unsafe.Add(a, _consts[67]))
	bd = fS
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5099(m, bd, 25203043, z)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		i = bd
		j = cj
		k = ck
		l = cl
		n = cm
		o = cn
		p = 10
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c2, c3, c4, c5, c6, u, c7, c8, c9, da, db, dc, dd, de, df int32
	var c, d, e, bS, v, C, an, f, bT, dg, dh, di, dj, dk, dl, dm int32
	var i, dn, do, a3, bU, dp, a4, bV, dq, dr, av, ao, ds, dt, ap, aw int32
	var bW, bX, a5, ax, du, bY, dv, dw, a6, dx, bZ, a7, dy, dz, Q, dA int32
	var dB, b0, a8, dC, b1, ay, dD, a9, b2, dE, b3, R, b4, dF, dG, ba int32
	var dH, S, D, b5, dI, F, b6, b7, b8, aq, w, x, az, dJ, b9, dK int32
	var ca, dL, dM, dN, dO, dP, bb, dQ, dR, dS, bc, aA, cb, dT, aB, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, cc, cd, d2, d3, aC, d4, ce, d5, cf int32
	var bd, d6, d7, d8, d9, ea, eb, be, ec, ed, ee, cg, ch, ef, T, eg int32
	var eh, bf, ci, bg, cj, ck, bh, aD, ei, ej, ek, g, el, aE, em, cl int32
	var aF, aG, aH, cm, U, cn, en, bi, eo, ep, co, aI, V, eq, bj, bk int32
	var er, es, aJ, et, cp, bl, cq, cr, cs, G, H, I, J, K, eu, ev int32
	var ct, ew, bm, aK, ex, ey, ez, j, y, W, X, z, L, N, eA, aL int32
	var eB, eC, eD, eE, eF, aM, eG, eH, eI, eJ, h, cu, bn, ar, eK, eL int32
	var eM, eN, eO, eP, eQ, aN, eR, aO, eS, eT, cv, aP, aQ, eU, cw, eV int32
	var eW, A, eX, aR, eY, eZ, cx, aS, aT, e0, e1, cy, e2, cz, e3, e4 int32
	var cA, cB, cC, cD, cE, e5, cF, cG, cH, cI, e6, e7, bo, e8, e9, fa int32
	var bp, bq, br, bs, bt, fb, fc, fd, fe, ff, fg, aU, fh, fi, fj, cJ int32
	var fk, Y, fl, aV, fm, cK, as, at, cL, cM, fn, fo, fp, aW, au, fq int32
	var fr, fs, ft, cN, aX, cO, cP, cQ, cR, bu, bv, bw, bx, fu, aY, fv int32
	var by, fw, fx, cS, Z, aa, ab, O, ac, ad, ae, af, fy, P, ag, ah int32
	var ai, aj, ak, al, am, fz, bz, fA, fB, fC, fD, fE, bA, fF, fG, fH int32
	var aZ, bB, bC, fI, fJ, fK, fL, fM, fN, fO, bD, fP, cT, fQ, fR, bE int32
	var fS, cU, fT, fU, cV, cW, fV, fW, fX, fY, fZ, f0, bF, f1, f2, f3 int32
	var f4, f5, a0, bG, bH, a1, bI, bJ, bK, bL, f6, cX, f7, f8, f9, ga int32
	var gb, bM, gc, gd, ge, a2, bN, bO, gf, gg, gh, gi, gj, gk, gl, bP int32
	var gm, cY, gn, gp, bQ, gq, cZ, gr, gs, c0, c1, gt, gu, gv, gw, gx int32
	var gy, bR, gz, gA, gB, gC, gD, k, l, n, o, p, q, r, s, t int32
	var gE, gF, gG, gH, gI, gJ, B, gK, gL, gM int32
	_ = fr
	E = 0
	c2 = m.G1
	if c2 == 2 {
		goto o
	}
	c = l0
	d = l1
	e = l2
	bS = E
	v = E
	C = E
	an = E
	f = E
	bT = E
p:
	dg = m.G1
	if dg == 2 {
		goto q
	}
	i = E
r:
	dn = m.G1
	if dn == 0 {
		goto s
	}
	av = bS
	ao = bT
t:
	ds = m.G1
	if ds == 0 {
		goto u
	}
	a5 = av
	ax = an
v:
	du = m.G1
	bY = 0
	if base.B2i32(du == bY)|base.B2i32(i == bY) != 0 {
		goto w
	}
	a6 = a5
x:
	dx = m.G1
	if dx == 0 {
		Z = c
		aa = d
		ab = e
		O = a6
		ac = v
		ad = C
		ae = ax
		af = f
		goto b
	}
	bZ = a6
	a7 = ax
y:
	dy = m.G1
	if dy == 0 {
		goto z
	}
	aq = bZ
	w = v
	x = C
	az = a7
A:
	dJ = m.G1
	if aq != 0 {
		goto B
	}
	b9 = 1
C:
	if b9 == 0 {
		j = c
		y = e
		W = aq
		X = w
		z = x
		L = az
		N = f
		goto c
	}
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	T = aq
E:
	eg = m.G1
	if eg == 0 {
		goto F
	}
	bh = T
	aD = az
G:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
	g = bh
I:
	el = m.G1
	if el != 0 {
		goto J
	}
	aE = base.B2i32(c == 0)
K:
	em = m.G1
	if em == 0 {
		goto L
	}
	cl = w
	aF = aD
	aG = f
M:
	aH = c
	cm = aE
	U = cl
	cn = x
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = m.G1
	if en == 0 {
		goto O
	}
	aI = cm
	V = cn
P:
	eq = m.G1
	if eq == 0 {
		goto Q
	}
	bk = aI
R:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(i == 3) != 0 {
		goto S
	}
T:
	aJ = bk
g:
	et = m.G1
	if et == 0 {
		goto U
	}
	cq = aH
	cr = U
V:
	cs = cq
	G = aJ
	H = cr
	I = V
	J = aF
	K = aG
W:
	eu = m.G1
	if eu == 0 {
		goto X
	}
	aK = cs
Y:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(i == 4) != 0 {
		goto Z
	}
aa:
	ez = m.G1
	if ez == 0 {
		Z = aK
		aa = d
		ab = G
		O = g
		ac = H
		ad = I
		ae = J
		af = K
		goto b
	}
	j = aK
	y = G
	W = g
	X = H
	z = I
	L = J
	N = K
c:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(i == 5) != 0 {
		goto ab
	}
	Y = X
ac:
	fl = m.G1
	if fl == 0 {
		goto ad
	}
	aV = W
ae:
	fm = m.G1
	if fm == 0 {
		goto af
	}
	cK = aV
ag:
	as = d
	at = cK
	cL = L
	cM = N
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = m.G1
	if fn == 0 {
		goto ai
	}
	aW = cL
	au = cM
aj:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(i == 6) != 0 {
		goto ak
	}
al:
	ft = m.G1
	if ft == 0 {
		goto am
	}
	cP = as
	cQ = at
	cR = aW
an:
	bu = cP
	bv = cQ
	bw = cR
	bx = au
ao:
	fu = m.G1
	if fu != 0 {
		goto ap
	}
	aY = ao + 12
aq:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(i == 7) != 0 {
		goto ar
	}
	cS = bv
as:
	Z = aY
	aa = bu
	ab = y
	O = cS
	ac = Y
	ad = z
	ae = bw
	af = bx
b:
	fy = m.G1
	if fy == 0 {
		goto at
	}
	P = Z
	ag = aa
	ah = ab
	ai = O
	aj = ac
	ak = ad
	al = ae
	am = af
d:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(i == 8) != 0 {
		goto au
	}
av:
	f5 = m.G1
	if f5 == 0 {
		goto aw
	}
	a0 = P
	bG = ag
	bH = ah
	a1 = ai
	bI = aj
	bJ = ak
	bK = al
	bL = am
h:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(i == 9) != 0 {
		goto ax
	}
ay:
	gD = m.G1
	if gD == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 36
	c6 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	da = *(*int32)(unsafe.Add(a, uint32(u)+16))
	db = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(u)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(u)+28))
	de = *(*int32)(unsafe.Add(a, uint32(u)+32))
	df = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = c7
	d = df
	e = c8
	bS = c9
	v = dc
	C = db
	an = da
	f = dd
	bT = de
	goto p
a:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = t
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = ao
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 36
	m.StepsLeft = b
	return 0
q:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	i = dm
	goto r
s:
	do = m.G0
	a3 = 16
	bU = do - a3
	m.G0 = bU
	dp = m.G0
	a4 = dp - a3
	m.G0 = a4
	m.StepsLeft = b - 1
	bV = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = bV
	dq = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	m.StepsLeft = b - 1
	dr = Fn10861(m, dq)
	a = m.M
	b = m.StepsLeft
	m.G0 = a4 + a3
	av = base.B2i32(dr == 0)
	ao = bU
	goto t
u:
	if av != 0 {
		bZ = av
		a7 = an
		goto y
	}
	dt = base.B2i32(1 < c)
	if 1 < c {
		P = c
		ag = d
		ah = e
		ai = dt
		aj = v
		ak = C
		al = an
		am = f
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap == 0 {
		P = c
		ag = d
		ah = e
		ai = ap
		aj = v
		ak = C
		al = an
		am = f
		goto d
	}
	aw = ap & 3
	if aw != 0 {
		P = c
		ag = d
		ah = e
		ai = ap
		aj = v
		ak = C
		al = aw
		am = f
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ap)))
	bX = base.B2i32(bW&31 != 8)
	if bW&31 != 8 {
		P = c
		ag = d
		ah = e
		ai = bX
		aj = v
		ak = C
		al = aw
		am = f
		goto d
	}
	a5 = bX
	ax = aw
	goto v
w:
	m.StepsLeft = b - 1
	dv = Fn7688(m, c, d, e)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		k = c
		l = d
		n = e
		o = a5
		p = v
		q = C
		r = ax
		s = f
		t = 0
		goto a
	}
	a6 = dv
	goto x
z:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(e+94))))
	if dz&32 == 0 {
		goto aA
	}
	a9 = e
aB:
	b2 = 2
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+2)))
	if dE&1 != 0 {
		goto aC
	}
	b3 = 96
aD:
	R = *(*int32)(unsafe.Add(a, uint32(b3+a9)))
	if R == 2 {
		S = R
		D = b2
		goto e
	}
	b4 = R + 20
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(R+16))))
	if dF&1 == 0 {
		goto aE
	}
	ba = b4
aF:
	if ba == 0 {
		S = R
		D = b2
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ba)))
	S = R
	D = dH
e:
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if b5&8192 != 0 {
		goto aG
	}
	dI = *(*int32)(unsafe.Add(a, uint32(D+12)))
	F = dI
aH:
	if c < 0 {
		a0 = c
		bG = d
		bH = e
		a1 = F
		bI = S
		bJ = D
		bK = a7
		bL = f
		goto h
	}
	b6 = base.B2i32(F == -1)
	if b6 == 0 {
		goto aI
	}
	b8 = b6
aJ:
	aq = base.B2i32(c != F)
	w = S
	x = D
	az = b8
	goto A
aA:
	Q = e
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if dA&8223 != 8194 {
		goto aL
	}
	if Q == 0 {
		goto aM
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if dB&8220 != 0 {
		goto aN
	}
	b1 = Q
aO:
	ay = b1
aP:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ay+94))))
	if dD&32 == 0 {
		Q = ay
		goto aK
	}
	a9 = ay
	goto aB
aL:
	S = v
	D = 2
	goto e
aM:
	ay = 0
	goto aP
aN:
	b0 = Q
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b0+20)))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if dC&8220 != 0 {
		b0 = a8
		goto aQ
	}
	b1 = a8
	goto aO
aC:
	b3 = 104
	goto aD
aE:
	dG = *(*int32)(unsafe.Add(a, uint32(b4)))
	ba = dG
	goto aF
aG:
	F = int32(uint32(b5)>>15) & 127
	goto aH
aI:
	b7 = base.B2i32(F < c)
	if F < c {
		a0 = c
		bG = d
		bH = e
		a1 = F
		bI = S
		bJ = D
		bK = b7
		bL = f
		goto h
	}
	b8 = b7
	goto aJ
B:
	b9 = dJ
	goto C
D:
	ca = 0
	dL = m.G1
	if dL == 2 {
		goto aR
	}
	bc = e
	aA = 3281
	cb = ca
aS:
	dT = m.G1
	if dT != 0 {
		goto aT
	}
	aB = 0
aU:
	dU = m.G1
	dV = m.G1
	if dV == 2 {
		goto aV
	}
	cc = ca
aW:
	if base.B2i32(dU == 0)|base.B2i32(cc == 0) != 0 {
		goto aX
	}
	aC = aA
aY:
	d4 = m.G1
	if d4 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ch = 1
	ef = m.G1
	if ef == ch {
		k = c
		l = d
		n = e
		o = aq
		p = w
		q = x
		r = az
		s = f
		t = ch
		goto a
	}
	T = cg
	goto E
a0:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = cd
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bc
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = aB
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 12
	cg = 0
	goto i
aR:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 12
	dP = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	dR = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bc = dQ
	aA = dR
	cb = dS
	goto aS
aT:
	aB = cb
	goto aU
aV:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	cc = d1
	goto aW
aX:
	cd = 0
	m.StepsLeft = b - 1
	d2 = Fn10906(m, bc, aA, cd)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto a0
	}
	aC = d2
	goto aY
aZ:
	if aC == 0 {
		bd = aB
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	if ce == 0 {
		bd = aB
		goto j
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if d5&15 != 7 {
		goto a1
	}
	cf = 0
a2:
	bd = cf
j:
	cg = bd
	goto i
a1:
	cf = aC
	goto a2
F:
	eh = base.B2i32(T == 0)
	if T == 0 {
		j = c
		y = e
		W = T
		X = w
		z = x
		L = eh
		N = f
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(T+8)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	bg = base.B2i32(ci&15 != 1)
	if ci&15 != 1 {
		j = c
		y = e
		W = bf
		X = w
		z = x
		L = bg
		N = f
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	ck = base.B2i32(cj != 4672)
	if cj != 4672 {
		j = c
		y = e
		W = ck
		X = w
		z = x
		L = bg
		N = f
		goto c
	}
	bh = ck
	aD = bg
	goto G
H:
	m.StepsLeft = b - 1
	ej = Fn7668(m, e)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		k = c
		l = d
		n = e
		o = bh
		p = w
		q = x
		r = aD
		s = f
		t = 2
		goto a
	}
	g = ej
	goto I
J:
	aE = e
	goto K
L:
	if aE != 0 {
		cs = c
		G = aE
		H = w
		I = x
		J = aD
		K = f
		goto W
	}
	cl = 0
	aF = g + 16
	aG = g + 20
	goto M
O:
	bi = *(*int32)(unsafe.Add(a, uint32(d+U)))
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(g)+1)))
	if eo&4064 != 0 {
		goto a3
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aG)))
	co = ep
a4:
	*(*int32)(unsafe.Add(a, uint32(co+U))) = bi
	aI = base.B2i32(bi == 0)
	V = bi
	goto P
a3:
	co = aF
	goto a4
Q:
	if aI != 0 {
		aJ = aI
		goto g
	}
	bj = V & 3
	if bj != 0 {
		aJ = bj
		goto g
	}
	bk = bj
	goto R
S:
	m.StepsLeft = b - 1
	Fn5669(m, g, V)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		k = aH
		l = d
		n = bk
		o = g
		p = U
		q = V
		r = aF
		s = aG
		t = 3
		goto a
	}
	goto T
U:
	cp = U + 4
	bl = aH - 1
	if bl != 0 {
		aH = bl
		cm = aJ
		U = cp
		cn = V
		goto N
	}
	cq = bl
	cr = cp
	goto V
X:
	ev = base.B2i32(g == 0)
	if g == 0 {
		Z = ev
		aa = d
		ab = G
		O = g
		ac = H
		ad = I
		ae = J
		af = K
		goto b
	}
	ct = g & 3
	if ct != 0 {
		Z = ct
		aa = d
		ab = G
		O = g
		ac = H
		ad = I
		ae = J
		af = K
		goto b
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bm = ew & 8
	if bm != 0 {
		Z = bm
		aa = d
		ab = G
		O = g
		ac = H
		ad = I
		ae = J
		af = K
		goto b
	}
	aK = bm
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn10641(m, g)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		k = aK
		l = d
		n = G
		o = g
		p = H
		q = I
		r = J
		s = K
		t = 4
		goto a
	}
	goto aa
ab:
	aL = 0
	eB = m.G1
	if eB == 2 {
		goto a5
	}
	h = j
	cu = aL
	bn = aL
	ar = aL
a6:
	eK = m.G1
	if eK == 2 {
		goto a7
	}
	aN = aL
a8:
	eR = m.G1
	if eR != 0 {
		goto a9
	}
	aO = base.B2i32(h < 0)
ba:
	eS = m.G1
	if eS == 0 {
		goto bb
	}
	aP = aO
	aQ = bn
bc:
	eU = m.G1
	cw = 0
	if base.B2i32(eU == cw)|base.B2i32(aN == cw) != 0 {
		goto bd
	}
	A = aP
be:
	eX = m.G1
	if eX == 0 {
		goto bf
	}
	aR = aQ
bg:
	eY = m.G1
	if eY == 0 {
		goto bh
	}
	aS = aR
	aT = ar
bi:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(aN == 1) != 0 {
		goto bj
	}
	cz = h
bk:
	e3 = m.G1
	if e3 == 0 {
		goto bl
	}
	cB = cz
bm:
	cC = cB
	cD = aS
	cE = aT
bn:
	e5 = m.G1
	if e5 == 0 {
		goto bo
	}
	cF = cC
	cG = A
	cH = cD
	cI = cE
bp:
	e6 = m.G1
	if e6 == 0 {
		goto bq
	}
	bo = cF
br:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(aN == 2) != 0 {
		goto bs
	}
bt:
	fa = m.G1
	if fa == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fk = m.G1
	if fk == 1 {
		k = j
		l = d
		n = y
		o = W
		p = X
		q = z
		r = L
		s = N
		t = 5
		goto a
	}
	Y = cJ
	goto ac
a5:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 16
	eF = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(aM)))
	eH = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	h = eG
	cu = eJ
	bn = eH
	ar = eI
	goto a6
f:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bt
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bp
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bs
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 16
	cJ = 0
	goto k
a7:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	aN = eQ
	goto a8
a9:
	aO = cu
	goto ba
bb:
	if aO != 0 {
		cF = h
		cG = aO
		cH = bn
		cI = ar
		goto bp
	}
	eT = *(*int32)(unsafe.Add(a, _consts[69]))
	if 4 < uint32(h) {
		goto l
	}
	if uint32(h) <= 2 {
		goto l
	}
	cv = h<<3 + 20
bv:
	aP = eT
	aQ = cv
	goto bc
l:
	cv = 40
	goto bv
bd:
	m.StepsLeft = b - 1
	eV = Fn5665(m, aP, 8, aQ)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		bp = h
		bq = aP
		br = aQ
		bs = ar
		bt = 0
		goto f
	}
	A = eV
	goto be
bf:
	*(*int64)(unsafe.Add(a, uint32(A+12))) = 2
	aR = base.B2i32(uint32(h) < 5)
	goto bg
bh:
	if aR != 0 {
		cC = h
		cD = aR
		cE = ar
		goto bn
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if eZ&16777216 != 0 {
		goto bw
	}
	cx = 27761744
bx:
	aS = A + 16
	aT = cx
	goto bi
bw:
	cx = 27761632
	goto bx
bj:
	m.StepsLeft = b - 1
	e1 = Fn9448(m, aS, aT, h)
	a = m.M
	b = m.StepsLeft
	cy = 1
	e2 = m.G1
	if e2 == cy {
		bp = h
		bq = A
		br = aS
		bs = aT
		bt = cy
		goto f
	}
	cz = e1
	goto bk
bl:
	e4 = *(*int32)(unsafe.Add(a, uint32(A)))
	cA = e4 | 32768
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	cB = cA
	goto bm
bo:
	cJ = A
	goto k
bq:
	e7 = *(*int32)(unsafe.Add(a, _consts[13]))
	bo = e7
	goto br
bs:
	m.StepsLeft = b - 1
	Fn5099(m, bo, 25357537, 0)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		bp = bo
		bq = cG
		br = cH
		bs = cI
		bt = 2
		goto f
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = Y
	aV = base.B2i32(j == 0)
	goto ae
af:
	if aV != 0 {
		bu = d
		bv = aV
		bw = L
		bx = N
		goto ao
	}
	cK = 0
	goto ag
ai:
	m.StepsLeft = b - 1
	fo = Fn4056(m, z, at)
	a = m.M
	b = m.StepsLeft
	fp = *(*int32)(unsafe.Add(a, uint32(as)))
	aW = fo
	au = fp
	goto aj
ak:
	m.StepsLeft = b - 1
	fr = Fn6067(m, Y, aW, au)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		k = j
		l = as
		n = y
		o = at
		p = Y
		q = z
		r = aW
		s = au
		t = 6
		goto a
	}
	goto al
am:
	cN = as + 4
	aX = at + 1
	cO = base.B2i32(aX != j)
	if aX != j {
		as = cN
		at = aX
		cL = cO
		cM = au
		goto ah
	}
	cP = cN
	cQ = aX
	cR = cO
	goto an
ap:
	aY = j
	goto aq
ar:
	by = 1
	m.StepsLeft = b - 1
	fw = Fn7689(m, by, aY, y, by)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == by {
		k = aY
		l = bu
		n = y
		o = bv
		p = Y
		q = z
		r = bw
		s = bx
		t = 7
		goto a
	}
	cS = fw
	goto as
at:
	m.G0 = ao + 16
	m.StepsLeft = b
	return O
au:
	bz = 0
	fA = m.G1
	if fA == 2 {
		goto by
	}
	aZ = P
	bB = bz
	bC = bz
bz:
	fI = m.G1
	if fI == 2 {
		goto bA
	}
	bD = bz
bB:
	fP = m.G1
	cT = 0
	if base.B2i32(fP == cT)|base.B2i32(bD == cT) != 0 {
		goto bC
	}
	bE = aZ
bD:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(bD == 1) != 0 {
		goto bE
	}
bF:
	fU = m.G1
	if fU == 0 {
		goto bG
	}
bH:
	f4 = m.G1
	if f4 == 1 {
		k = P
		l = ag
		n = ah
		o = ai
		p = aj
		q = ak
		r = al
		s = am
		t = 8
		goto a
	}
	goto av
by:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 12
	fE = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(bA)))
	fG = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	aZ = fF
	bB = fG
	bC = fH
	goto bz
m:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = cW
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = cV
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bC
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 12
	goto bH
bA:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	bD = fO
	goto bB
bC:
	m.StepsLeft = b - 1
	fQ = Fn10881(m, aZ, bB, bC)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		cV = aZ
		cW = 0
		goto m
	}
	bE = fQ
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5273(m, bE)
	a = m.M
	b = m.StepsLeft
	cU = 1
	fT = m.G1
	if fT == cU {
		cV = bE
		cW = cU
		goto m
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cX = 0
	f7 = m.G1
	if f7 == 2 {
		goto bI
	}
	a2 = a0
	bN = cX
	bO = a1
bJ:
	gf = m.G1
	if gf == 2 {
		goto bK
	}
	bP = cX
bL:
	gm = m.G1
	cY = 0
	if base.B2i32(gm == cY)|base.B2i32(bP == cY) != 0 {
		goto bM
	}
	bQ = a2
bN:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(bP == 1) != 0 {
		goto bO
	}
bP:
	gs = m.G1
	if gs == 0 {
		goto bQ
	}
bR:
	gC = m.G1
	if gC == 1 {
		k = a0
		l = bG
		n = bH
		o = a1
		p = bI
		q = bJ
		r = bK
		s = bL
		t = 9
		goto a
	}
	goto ay
bI:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 12
	gb = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(bM)))
	gd = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	a2 = gc
	bN = gd
	bO = ge
	goto bJ
n:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = c1
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = c0
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = bO
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 12
	goto bR
bK:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	bP = gl
	goto bL
bM:
	m.StepsLeft = b - 1
	gn = Fn10881(m, a2, bN, bO)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		c0 = a2
		c1 = 0
		goto n
	}
	bQ = gn
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn5273(m, bQ)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	gr = m.G1
	if gr == cZ {
		c0 = bQ
		c1 = cZ
		goto n
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, bR, bS, bT, bU, bV, t, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var x, d, S, e, aj, ak, T, U, i, b5, b6, b7, b8, b9, ca, cb int32
	var g, cc, a3, cd, ce, V, al, cf, a4, am, cg, ch, ci, cj, ck, an int32
	var cl, cm, cn, h, a5, a6, co, cp, cq, cr, cs, ct, cu, a7, cv, cw int32
	var a8, ao, F, cx, cy, ap, cz, aq, a9, cA, cB, ar, ba, bb, cC, cD int32
	var as, bc, cE, cF, bd, W, be, at, cG, bf, cH, cI, au, cJ, K, cK int32
	var bg, av, cL, cM, cN, cO, cP, cQ, cR, aw, cS, cT, cU, bh, cV, bi int32
	var y, ax, cW, X, cX, cY, bj, cZ, b, c0, bk, c1, c2, bl, ay, bm int32
	var c3, az, Y, G, u, c4, Z, c5, bn, aa, ab, c6, c7, c8, aA, c9 int32
	var aB, aC, da, bo, db, dc, dd, de, df, L, dg, dh, di, dj, dk, C int32
	var D, aD, aE, bp, dl, dm, dn, do, dp, dq, dr, aF, ds, bq, dt, aG int32
	var br, du, bs, dv, bt, bu, bv, ac, aH, aI, dw, bw, dx, dy, ad, dz int32
	var bx, dA, dB, by, bz, dC, dD, dE, dF, dG, dH, N, dI, dJ, dK, bA int32
	var dL, bB, f, aJ, bC, dM, H, dN, dO, dP, bD, dQ, ae, dR, aK, aL int32
	var dS, dT, af, dU, ag, bE, dV, dW, dX, dY, bF, v, ah, dZ, I, d0 int32
	var aM, d1, aN, aO, O, z, A, d2, d3, d4, d5, d6, bG, B, d7, d8 int32
	var J, bH, aP, d9, bI, bJ, P, Q, R, ea, eb, ec, aQ, ed, bK, aR int32
	var bL, bM, bN, ee, aS, aT, aU, aV, aW, aX, ef, bO, aY, ai, aZ, a0 int32
	var a1, a2, eg, eh, ei, ej, ek, bP, bQ, el, j, k, l, n, o, p int32
	var q, r, s, em, en, eo, ep, eq, er, w, es, et, eu int32
	E = 0
	bR = m.G1
	if bR == 2 {
		goto u
	}
	x = l0
	d = l1
	S = l2
	e = l3
	aj = E
	ak = E
	T = E
	U = E
	i = E
v:
	b5 = m.G1
	if b5 == 2 {
		goto w
	}
	g = E
x:
	cc = m.G1
	if cc == 0 {
		goto y
	}
	V = S
	al = ak
z:
	cf = m.G1
	a4 = 0
	if base.B2i32(cf == a4)|base.B2i32(g == a4) != 0 {
		goto A
	}
	bi = V
B:
	y = bi
	ax = al
C:
	cW = m.G1
	if cW != 0 {
		goto D
	}
	X = 0
E:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	b = ax
G:
	c0 = m.G1
	if c0 == 0 {
		goto H
	}
	Y = X
	G = T
	u = U
I:
	c4 = m.G1
	if c4 == 0 {
		goto J
	}
	Z = Y
K:
	c5 = m.G1
	if c5 == 0 {
		goto L
	}
	aa = Z
	ab = G
M:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
	aA = aa
O:
	c9 = m.G1
	if c9 == 0 {
		f = aA
		aJ = ab
		goto h
	}
	aB = aA
	aC = ab
P:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	bB = aB
R:
	f = bB
	aJ = aC
h:
	if f != 0 {
		goto S
	}
	bC = 0
T:
	dM = m.G1
	if dM != 0 {
		goto U
	}
	H = bC
V:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(g == 4) != 0 {
		goto W
	}
	bD = y
X:
	dQ = m.G1
	if dQ != 0 {
		goto Y
	}
	ae = base.B2i32(e == 0)
Z:
	dR = m.G1
	if dR == 0 {
		goto aa
	}
	aL = ae
ab:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 5) != 0 {
		goto ac
	}
ad:
	af = aL
i:
	dU = m.G1
	if dU == 0 {
		goto ae
	}
af:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
ah:
	dY = m.G1
	if dY == 0 {
		bQ = 255
		goto ai
	}
	bF = af
	v = f
	ah = H
aj:
	dZ = m.G1
	if dZ != 0 {
		goto ak
	}
	I = d & 524287
al:
	d0 = m.G1
	if d0 == 0 {
		goto am
	}
	O = ah
	z = u
	A = i
an:
	d2 = m.G1
	if d2 == 0 {
		goto ao
	}
ap:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 7) != 0 {
		goto aq
	}
ar:
	d5 = m.G1
	if d5 == 0 {
		goto as
	}
	bG = O
at:
	B = bG
j:
	d7 = m.G1
	if d7 == 0 {
		goto au
	}
	P = B
	Q = z
	R = A
k:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(g == 8) != 0 {
		goto av
	}
	aQ = e
aw:
	ed = m.G1
	if ed == 0 {
		aY = d
		ai = aQ
		aZ = v
		a0 = P
		a1 = Q
		a2 = R
		goto l
	}
	bK = aQ
	aR = v
	bL = P
	bM = Q
	bN = R
ax:
	ee = m.G1
	if ee == 0 {
		goto ay
	}
az:
	aS = d
	aT = bK
	aU = aR
	aV = bL
	aW = bM
	aX = bN
m:
	ef = m.G1
	if ef != 0 {
		goto aA
	}
	bO = b
aB:
	aY = aS
	ai = bO
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = aX
l:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(g == 9) != 0 {
		goto aC
	}
aD:
	ei = m.G1
	if ei != 0 {
		goto aE
	}
	ej = *(*int32)(unsafe.Add(a, _consts[70]))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej+I*20+16))))
	bP = ek - 1
aF:
	bQ = bP
ai:
	el = m.G1
	if el == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 36
	bV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	x = bW
	d = b4
	S = bX
	e = bY
	aj = bZ
	ak = b0
	T = b1
	U = b2
	i = b3
	goto v
a:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = s
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = r
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 36
	m.StepsLeft = c
	return 0
w:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	g = cb
	goto x
y:
	if S != 0 {
		y = S
		ax = ak
		goto C
	}
	a3 = d & 524287 * 20
	cd = *(*int32)(unsafe.Add(a, _consts[70]))
	ce = *(*int32)(unsafe.Add(a, uint32(a3+cd+4)))
	V = ce
	al = a3
	goto z
A:
	am = 0
	cg = m.G1
	if cg == 2 {
		goto aH
	}
	h = V
	a5 = am
	a6 = am
aI:
	co = m.G1
	if co == 2 {
		goto aJ
	}
	a7 = am
aK:
	cv = m.G1
	if cv == 0 {
		goto aL
	}
	ao = a5
	F = a6
aM:
	cx = m.G1
	if cx == 0 {
		goto aN
	}
	ap = ao
aO:
	cz = m.G1
	if cz == 0 {
		goto aP
	}
	at = ap
aQ:
	cG = m.G1
	bf = 0
	if base.B2i32(cG == bf)|base.B2i32(a7 == bf) != 0 {
		goto aR
	}
	au = h
aS:
	cJ = m.G1
	if cJ == 0 {
		av = au
		goto n
	}
	K = au
d:
	cK = m.G1
	if cK != 0 {
		goto aT
	}
	bg = K<<4 | 15
aU:
	av = bg
n:
	cL = m.G1
	if cL == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cV = m.G1
	if cV == 1 {
		j = d
		k = V
		l = e
		n = aj
		o = al
		p = T
		q = U
		r = i
		s = 0
		goto a
	}
	bi = bh
	goto B
aH:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(an)))
	cm = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	h = cl
	a5 = cn
	a6 = cm
	goto aI
aW:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = h
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = F
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	bh = 0
	goto o
aJ:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	a7 = cu
	goto aK
aL:
	cw = m.G0
	a8 = cw - 16
	m.G0 = a8
	ao = base.B2i32(uint32(h) < 175)
	F = a8
	goto aM
aN:
	if ao != 0 {
		av = h
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, _consts[71]))
	ap = base.B2i32(uint32(cy) <= uint32(h))
	goto aO
aP:
	if ap != 0 {
		K = h
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aq
	a9 = aq + 20
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aq+16))))
	if cA&1 == 0 {
		goto aX
	}
	ar = a9
aY:
	ba = 0
	bb = int32(uint32(h) >> 9)
	cC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(cC) <= uint32(bb) {
		W = ba
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = *(*int32)(unsafe.Add(a, uint32(cD+bb<<2)))
	if as == 0 {
		W = ba
		goto p
	}
	bc = as + 20
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	if cE&1 != 0 {
		goto aZ
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = cF
a0:
	W = bd + h&511<<3 + 8
p:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = F + 12
	if W == 0 {
		K = h
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(W)))
	if be == 0 {
		K = h
		goto d
	}
	at = be
	goto aQ
aX:
	cB = *(*int32)(unsafe.Add(a, uint32(a9)))
	ar = cB
	goto aY
aZ:
	bd = bc
	goto a0
aR:
	m.StepsLeft = c - 1
	cH = Fn10017(m, at)
	a = m.M
	c = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aW
	}
	au = cH
	goto aS
aT:
	bg = K
	goto aU
aV:
	m.G0 = F + 16
	bh = av
	goto o
D:
	X = aj
	goto E
F:
	m.StepsLeft = c - 1
	cY = Fn10710(m, x)
	a = m.M
	c = m.StepsLeft
	bj = 1
	cZ = m.G1
	if cZ == bj {
		j = d
		k = y
		l = e
		n = X
		o = ax
		p = T
		q = U
		r = i
		s = bj
		goto a
	}
	b = cY
	goto G
H:
	bk = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[42]))
	if c1 == bk {
		goto a1
	}
	bl = bk
a2:
	if b == 0 {
		az = X
		goto q
	}
	if b&3 != 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if ay&31 != 26 {
		goto e
	}
	if ay&127002 == 53274 {
		goto e
	}
	if ay&131072 != 0 {
		goto a3
	}
	bm = 1610612736
a4:
	az = bm
q:
	Y = az
	G = bl
	u = base.B2i32(d&67108864 == 0)
	goto I
a1:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	bl = c2 & 1
	goto a2
e:
	c3 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	az = c3
	goto q
a3:
	bm = 1879048193
	goto a4
J:
	if u != 0 {
		bF = y
		v = Y
		ah = G
		goto aj
	}
	Z = base.B2i32(Y&67108864 == 0)
	goto K
L:
	if Z != 0 {
		aB = Z
		aC = G
		goto P
	}
	bn = base.B2i32(G == 0)
	if G == 0 {
		f = b
		aJ = bn
		goto h
	}
	aa = b
	ab = bn
	goto M
N:
	m.StepsLeft = c - 1
	c7 = Fn6264(m, aa)
	a = m.M
	c = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		j = d
		k = y
		l = e
		n = aa
		o = b
		p = ab
		q = u
		r = i
		s = 2
		goto a
	}
	aA = c7
	goto O
Q:
	bo = 0
	db = m.G1
	if db == 2 {
		goto a5
	}
	C = x
	D = b
	aD = d
	aE = 1
	bp = bo
a6:
	dl = m.G1
	if dl == 2 {
		goto a7
	}
	aF = bo
a8:
	ds = m.G1
	if ds == 0 {
		goto a9
	}
	aH = aE
	aI = bp
ba:
	dw = m.G1
	bw = 0
	if base.B2i32(dw == bw)|base.B2i32(aF == bw) != 0 {
		goto bb
	}
	ad = C
bc:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(aF == 1) != 0 {
		goto bd
	}
be:
	dB = m.G1
	if dB == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dL = m.G1
	if dL == 1 {
		j = d
		k = y
		l = e
		n = aB
		o = b
		p = aC
		q = u
		r = i
		s = 3
		goto a
	}
	bB = bA
	goto R
a5:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 20
	df = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(L)))
	dh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	di = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(L)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	C = dg
	D = dk
	aD = dh
	aE = di
	bp = dj
	goto a6
s:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bz
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aI
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 20
	bA = 0
	goto r
a7:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aF = dr
	goto a8
a9:
	bq = 0
	if D != 0 {
		goto bg
	}
	bt = bq
bh:
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if bu&256 == 0 {
		ac = bq
		goto f
	}
	bv = 1
	if C == 0 {
		ac = bv
		goto f
	}
	if C&3 != 0 {
		ac = bv
		goto f
	}
	ac = base.B2i32(bu&30 != 2)
f:
	aH = aE + bt
	aI = ac
	goto ba
bg:
	dt = *(*int32)(unsafe.Add(a, _consts[70]))
	if D&3 != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if aG&31 != 26 {
		goto g
	}
	if aG&127002 == 53274 {
		goto g
	}
	if aG&131072 != 0 {
		goto bi
	}
	br = 1610612736
bj:
	bs = br
bk:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(dt+bs&524287*20+16))))
	bt = dv
	goto bh
g:
	du = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bs = du
	goto bk
bi:
	br = 1879048193
	goto bj
bb:
	m.StepsLeft = c - 1
	dx = Fn6263(m, C, aD, aH, aI)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		by = C
		bz = 0
		goto s
	}
	ad = dx
	goto bc
bd:
	m.StepsLeft = c - 1
	Fn10734(m, D, 4996, ad, 0)
	a = m.M
	c = m.StepsLeft
	bx = 1
	dA = m.G1
	if dA == bx {
		by = ad
		bz = bx
		goto s
	}
	goto be
bf:
	bA = ad
	goto r
S:
	bC = f + 12
	goto T
U:
	H = aJ
	goto V
W:
	m.StepsLeft = c - 1
	dO = Fn9467(m, H, y, e)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = d
		k = y
		l = e
		n = f
		o = b
		p = H
		q = u
		r = i
		s = 4
		goto a
	}
	bD = dO
	goto X
Y:
	ae = bD
	goto Z
aa:
	if ae != 0 {
		af = ae
		goto i
	}
	aK = e & 3
	if aK != 0 {
		af = aK
		goto i
	}
	aL = aK
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn5669(m, f, e)
	a = m.M
	c = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		j = d
		k = aL
		l = e
		n = f
		o = b
		p = H
		q = u
		r = i
		s = 5
		goto a
	}
	goto ad
ae:
	if f == 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if ag&31 != 26 {
		goto b
	}
	if ag&127002 == 53274 {
		goto b
	}
	if d&268435456 != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ag & -131078
t:
	goto af
b:
	bE = f + 8
	dV = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = dV&1677197312 | d&-1677197313
	goto t
bl:
	*(*int32)(unsafe.Add(a, uint32(f))) = ag | 131072
	goto t
ag:
	m.StepsLeft = c - 1
	Fn10720(m, x, f, b)
	a = m.M
	c = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		j = d
		k = af
		l = e
		n = f
		o = b
		p = H
		q = u
		r = i
		s = 6
		goto a
	}
	goto ah
ak:
	I = bF
	goto al
am:
	if ah != 0 {
		P = ah
		Q = u
		R = i
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, _consts[70]))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+I*20+16))))
	aN = d1 - 1
	aO = aN & 255
	if uint32(int32(uint32(v)>>19)&127) <= uint32(aO) {
		P = aM
		Q = aN
		R = aO
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aO<<2+b+12))) = e
	O = aM
	z = aN
	A = base.B2i32(e == 0)
	goto an
ao:
	if A != 0 {
		B = O
		goto j
	}
	if e&3 != 0 {
		B = O
		goto j
	}
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn5669(m, b, e)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = d
		k = I
		l = e
		n = v
		o = b
		p = O
		q = z
		r = A
		s = 7
		goto a
	}
	goto ar
as:
	d6 = *(*int32)(unsafe.Add(a, _consts[70]))
	bG = d6
	goto at
au:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(B+v&524287*20+16))))
	if uint32(z&255) < uint32(d8) {
		aY = d
		ai = b
		aZ = v
		a0 = B
		a1 = z
		a2 = A
		goto l
	}
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J&31 != 26 {
		goto c
	}
	bH = base.B2i32(J&127002 == 53274)
	if J&127002 == 53274 {
		goto c
	}
	if d&268435456 == 0 {
		bK = bH
		aR = J
		bL = B
		bM = z
		bN = A
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J | 131072
	aS = d
	aT = bH
	aU = J
	aV = B
	aW = z
	aX = A
	goto m
c:
	aP = b + 8
	d9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	bI = d9 & 1677197312
	bJ = bI | d&-1744306177
	*(*int32)(unsafe.Add(a, uint32(aP))) = bJ
	aS = bJ
	aT = bI
	aU = aP
	aV = B
	aW = z
	aX = A
	goto m
av:
	m.StepsLeft = c - 1
	eb = Fn10752(m, x, b, v, d, e)
	a = m.M
	c = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		j = d
		k = I
		l = e
		n = v
		o = b
		p = P
		q = Q
		r = R
		s = 8
		goto a
	}
	aQ = eb
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = aR & -131078
	goto az
aA:
	bO = aT
	goto aB
aC:
	m.StepsLeft = c - 1
	Fn10720(m, x, ai, b)
	a = m.M
	c = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		j = aY
		k = I
		l = ai
		n = aZ
		o = b
		p = a0
		q = a1
		r = a2
		s = 9
		goto a
	}
	goto aD
aE:
	bP = b
	goto aF
aG:
	m.StepsLeft = c
	return bQ & 255
}
func Fn10853(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ct, cu, cv, cw, cx, y, cy, cz, cA, cB, a8, P, s, o, cC int32
	var cD, cE, cF, cG, cH, cI, d, cJ, cK, t, cL, a9, cM, cN, z, cO int32
	var cP, ba, cQ, c, cR, bb, cS, cT, cU, cV, cW, Q, cX, cY, cZ, A int32
	var R, bc, c0, c1, c2, c3, c4, c5, c6, bd, c7, c8, S, c9, be, da int32
	var db, bf, dc, dd, de, df, dg, dh, di, T, dj, dk, dl, bg, dm, v int32
	var dn, do, dp, e, dq, bh, dr, ds, dt, du, dv, U, dw, dx, dy, B int32
	var V, bi, dz, dA, dB, dC, dD, dE, dF, bj, dG, dH, W, dI, bk, dJ int32
	var dK, bl, dL, dM, dN, dO, dP, dQ, dR, X, dS, dT, dU, bm, dV, p int32
	var dW, dX, dY, k, dZ, bn, d0, d1, d2, d3, d4, Y, d5, d6, d7, Z int32
	var aa, bo, d8, d9, ea, eb, ec, ed, ee, bp, ef, eg, ab, eh, bq, ei int32
	var ej, ek, el, em, en, eo, ac, ep, eq, er, es, et, eu, ev, br, ew int32
	var ex, ey, ez, eA, ad, eB, eC, eD, C, ae, bs, eE, eF, eG, eH, eI int32
	var eJ, eK, bt, eL, eM, af, eN, bu, eO, eP, bv, eQ, eR, eS, eT, eU int32
	var eV, eW, ag, eX, eY, eZ, bw, e0, D, e1, e2, e3, q, e4, bx, e5 int32
	var e6, e7, e8, e9, ah, fa, fb, fc, ai, aj, by, fd, fe, ff, fg, fh int32
	var fi, fj, bz, fk, fl, ak, fm, bA, fn, fo, fp, fq, fr, fs, ft, al int32
	var fu, fv, fw, fx, fy, fz, fA, bB, fB, fC, fD, fE, fF, am, fG, fH int32
	var fI, E, an, bC, fJ, fK, fL, fM, fN, fO, fP, bD, fQ, fR, ao, fS int32
	var bE, fT, fU, bF, fV, fW, fX, fY, fZ, f0, f1, ap, f2, f3, f4, bG int32
	var f5, F, f6, f7, f8, n, f9, bH, ga, gb, gc, gd, ge, aq, gf, gg int32
	var gh, ar, as, bI, gi, gj, gk, gl, gm, gn, gp, bJ, gq, gr, at, gs int32
	var bK, gt, gu, gv, gw, gx, gy, gz, au, gA, gB, gC, gD, gE, gF, gG int32
	var bL, gH, gI, gJ, gK, gL, av, gM, gN, gO, aw, ax, bM, gP, gQ, gR int32
	var gS, gT, gU, gV, bN, gW, gX, ay, gY, bO, gZ, g0, g1, g2, g3, g4 int32
	var g5, az, g6, g7, g8, g9, ha, bP, hb, hc, bQ, hd, he, hf, hg, hh int32
	var aA, hi, hj, hk, G, aB, bR, hl, hm, hn, ho, hp, hq, hr, bS, hs int32
	var ht, aC, hu, bT, hv, hw, bU, hx, hy, hz, hA, hB, hC, hD, aD, hE int32
	var hF, hG, bV, hH, H, hI, hJ, hK, r, hL, bW, hM, hN, hO, hP, hQ int32
	var aE, hR, hS, hT, aF, aG, bX, hU, hV, hW, hX, hY, hZ, h0, bY, h1 int32
	var h2, aH, h3, bZ, h4, h5, h6, h7, h8, h9, ia, aI, ib, ic, id, ie int32
	var ig, ih, ii, b0, ij, ik, il, im, in, aJ, io, ip, iq, I, aK, b1 int32
	var ir, is, it, iu, iv, iw, ix, b2, iy, iz, aL, iA, b3, iB, iC, b4 int32
	var iD, iE, iF, iG, iH, iI, iJ, aM, iK, iL, iM, b5, iN, J, iO, iP int32
	var iQ, l, iR, b6, iS, iT, iU, iV, iW, aN, iX, iY, iZ, aO, aP, b7 int32
	var i0, i1, i2, i3, i4, i5, i6, b8, i7, i8, aQ, i9, b9, ja, jb, jc int32
	var jd, je, jf, jg, aR, jh, ji, jj, jk, jl, jm, jn, ca, jo, jp, jq int32
	var jr, js, aS, jt, ju, jv, aT, aU, cb, jw, jx, jy, jz, jA, jB, jC int32
	var cc, jD, jE, aV, jF, cd, jG, jH, jI, jJ, jK, jL, jM, aW, jN, jO int32
	var jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, K, j1, j2, j3 int32
	var j4, j5, j6, j7, aX, j8, ce, j9, ka, w, kb, cf, kc, cg, kd, ch int32
	var ci, ke, kf, kg, kh, ki, cj, kj, kk, kl, km, kn, ko, kp, ck, kq int32
	var kr, ks, kt, ku, aY, kv, kw, kx, aZ, a0, cl, ky, kz, kA, kB, kC int32
	var kD, kE, cm, kF, kG, a1, kH, cn, kI, kJ, kK, kL, kM, kN, kO, a2 int32
	var kP, kQ, kR, kS, kT, kU, kV, co, kW, kX, kY, kZ, k0, cp, k1, k2 int32
	var x, a3, k3, k4, k5, k6, k7, k8, k9, L, la, cq, lb, lc, N, ld int32
	var le, cr, lf, a4, lg, lh, a5, a6, a7, li, lj, lk, ll, lm, ln, cs int32
	var lo, lp, lq, lr, f, g, h, i, j, ls, lt, lu, lv, lw, lx, O int32
	var ly, lz, lA int32
	u = 0
	ct = m.G1
	if ct == 2 {
		goto t
	}
	a8 = u
	P = u
	s = u
	o = u
u:
	cC = m.G1
	if cC == 2 {
		goto v
	}
	d = u
w:
	cJ = m.G1
	if cJ == 0 {
		goto x
	}
	t = a8
y:
	cL = m.G1
	a9 = 0
	if base.B2i32(cL == a9)|base.B2i32(d == a9) != 0 {
		goto z
	}
	z = P
A:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
	c = z
C:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(d == 2) != 0 {
		goto D
	}
	v = t
E:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	e = s
G:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	p = v
I:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
	k = o
K:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 6) != 0 {
		goto L
	}
M:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(d == 7) != 0 {
		goto N
	}
O:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(d == 8) != 0 {
		goto P
	}
	D = p
Q:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(d == 9) != 0 {
		goto R
	}
	q = D
S:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(d == 10) != 0 {
		goto T
	}
U:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(d == 11) != 0 {
		goto V
	}
W:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(d == 12) != 0 {
		goto X
	}
	F = q
Y:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(d == 13) != 0 {
		goto Z
	}
	n = F
aa:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(d == 14) != 0 {
		goto ab
	}
ac:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(d == 15) != 0 {
		goto ad
	}
ae:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(d == 16) != 0 {
		goto af
	}
ag:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(d == 17) != 0 {
		goto ah
	}
ai:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(d == 18) != 0 {
		goto aj
	}
	H = n
ak:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(d == 19) != 0 {
		goto al
	}
	r = H
am:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(d == 20) != 0 {
		goto an
	}
ao:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(d == 21) != 0 {
		goto ap
	}
aq:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(d == 22) != 0 {
		goto ar
	}
	J = r
as:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(d == 23) != 0 {
		goto at
	}
	l = J
au:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(d == 24) != 0 {
		goto av
	}
aw:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(d == 25) != 0 {
		goto ax
	}
ay:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(d == 26) != 0 {
		goto az
	}
aA:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(d == 27) != 0 {
		goto aB
	}
aC:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(d == 28) != 0 {
		goto aD
	}
aE:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(d == 29) != 0 {
		goto aF
	}
aG:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(d == 30) != 0 {
		goto aH
	}
aI:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(d == 31) != 0 {
		goto aJ
	}
aK:
	m.StepsLeft = b
	return
t:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 16
	cx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	cz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a8 = cy
	P = cB
	s = cz
	o = cA
	goto u
a:
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = j
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + 4
	lx = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = i
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + 16
	m.StepsLeft = b
	return
v:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	d = cI
	goto w
x:
	cK = *(*int32)(unsafe.Add(a, _consts[73]))
	t = cK
	goto y
z:
	m.StepsLeft = b - 1
	cM = Fn10027(m, 25169818, 4)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		f = t
		g = P
		h = s
		i = o
		j = 0
		goto a
	}
	z = cM
	goto A
B:
	m.StepsLeft = b - 1
	cP = Fn4458(m, t, z)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cQ = m.G1
	if cQ == ba {
		f = t
		g = z
		h = s
		i = o
		j = ba
		goto a
	}
	c = cP
	goto C
D:
	bb = 0
	cS = m.G1
	if cS == 2 {
		goto aL
	}
	A = 27881828
	R = 5
	bc = bb
aM:
	c0 = m.G1
	if c0 == 2 {
		goto aN
	}
	bd = bb
aO:
	c7 = m.G1
	if c7 == 0 {
		goto aP
	}
	S = bc
aQ:
	c9 = m.G1
	be = 0
	if base.B2i32(c9 == be)|base.B2i32(bd == be) != 0 {
		goto aR
	}
	bf = A
aS:
	dc = m.G1
	if dc == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dm = m.G1
	if dm == 1 {
		f = t
		g = c
		h = s
		i = o
		j = 2
		goto a
	}
	v = bg
	goto E
aL:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	cY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	A = cX
	R = cY
	bc = cZ
	goto aM
aU:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(T))) = A
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	bg = 0
	goto d
aN:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bd = c6
	goto aO
aP:
	c8 = *(*int32)(unsafe.Add(a, _consts[8]))
	S = c8
	goto aQ
aR:
	m.StepsLeft = b - 1
	da = Fn9585(m, S, A, R, 2)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aU
	}
	bf = da
	goto aS
aT:
	bg = bf
	goto d
F:
	m.StepsLeft = b - 1
	do = Fn7679(m, v)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		f = v
		g = c
		h = s
		i = o
		j = 3
		goto a
	}
	e = do
	goto G
H:
	bh = 0
	dr = m.G1
	if dr == 2 {
		goto aV
	}
	B = 27882034
	V = 4
	bi = bh
aW:
	dz = m.G1
	if dz == 2 {
		goto aX
	}
	bj = bh
aY:
	dG = m.G1
	if dG == 0 {
		goto aZ
	}
	W = bi
a0:
	dI = m.G1
	bk = 0
	if base.B2i32(dI == bk)|base.B2i32(bj == bk) != 0 {
		goto a1
	}
	bl = B
a2:
	dL = m.G1
	if dL == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dV = m.G1
	if dV == 1 {
		f = v
		g = c
		h = e
		i = o
		j = 4
		goto a
	}
	p = bm
	goto I
aV:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 12
	dv = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	dx = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(U)+8))
	B = dw
	V = dx
	bi = dy
	goto aW
a4:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(X))) = B
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	bm = 0
	goto e
aX:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bj = dF
	goto aY
aZ:
	dH = *(*int32)(unsafe.Add(a, _consts[8]))
	W = dH
	goto a0
a1:
	m.StepsLeft = b - 1
	dJ = Fn9585(m, W, B, V, 2)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto a4
	}
	bl = dJ
	goto a2
a3:
	bm = bl
	goto e
J:
	m.StepsLeft = b - 1
	dX = Fn7679(m, p)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		f = p
		g = c
		h = e
		i = o
		j = 5
		goto a
	}
	k = dX
	goto K
L:
	bn = 0
	d0 = m.G1
	if d0 == 2 {
		goto a5
	}
	Z = 25314836
	aa = e
	bo = bn
a6:
	d8 = m.G1
	if d8 == 2 {
		goto a7
	}
	bp = bn
a8:
	ef = m.G1
	if ef == 0 {
		goto a9
	}
	ab = bo
ba:
	eh = m.G1
	bq = 0
	if base.B2i32(eh == bq)|base.B2i32(bp == bq) != 0 {
		goto bb
	}
f:
	es = m.G1
	if es == 1 {
		f = p
		g = c
		h = e
		i = k
		j = 6
		goto a
	}
	goto M
a5:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 12
	d4 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	d6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = d5
	aa = d6
	bo = d7
	goto a6
bc:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	goto f
a7:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bp = ee
	goto a8
a9:
	eg = *(*int32)(unsafe.Add(a, _consts[73]))
	ab = eg
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn10817(m, ab, Z, aa)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto bc
	}
	goto f
N:
	m.StepsLeft = b - 1
	Fn10817(m, c, 25314841, e)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		f = p
		g = c
		h = e
		i = k
		j = 7
		goto a
	}
	goto O
P:
	br = 0
	ew = m.G1
	if ew == 2 {
		goto bd
	}
	C = 27881881
	ae = 10
	bs = br
be:
	eE = m.G1
	if eE == 2 {
		goto bf
	}
	bt = br
bg:
	eL = m.G1
	if eL == 0 {
		goto bh
	}
	af = bs
bi:
	eN = m.G1
	bu = 0
	if base.B2i32(eN == bu)|base.B2i32(bt == bu) != 0 {
		goto bj
	}
	bv = C
bk:
	eQ = m.G1
	if eQ == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e0 = m.G1
	if e0 == 1 {
		f = p
		g = c
		h = e
		i = k
		j = 8
		goto a
	}
	D = bw
	goto Q
bd:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 12
	eA = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(ad)))
	eC = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	C = eB
	ae = eC
	bs = eD
	goto be
bm:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = C
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 12
	bw = 0
	goto g
bf:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bt = eK
	goto bg
bh:
	eM = *(*int32)(unsafe.Add(a, _consts[8]))
	af = eM
	goto bi
bj:
	m.StepsLeft = b - 1
	eO = Fn9585(m, af, C, ae, 2)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto bm
	}
	bv = eO
	goto bk
bl:
	bw = bv
	goto g
R:
	m.StepsLeft = b - 1
	e2 = Fn7679(m, D)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		f = D
		g = c
		h = e
		i = k
		j = 9
		goto a
	}
	q = e2
	goto S
T:
	bx = 0
	e5 = m.G1
	if e5 == 2 {
		goto bn
	}
	ai = 25320318
	aj = q
	by = bx
bo:
	fd = m.G1
	if fd == 2 {
		goto bp
	}
	bz = bx
bq:
	fk = m.G1
	if fk == 0 {
		goto br
	}
	ak = by
bs:
	fm = m.G1
	bA = 0
	if base.B2i32(fm == bA)|base.B2i32(bz == bA) != 0 {
		goto bt
	}
h:
	fx = m.G1
	if fx == 1 {
		f = q
		g = c
		h = e
		i = k
		j = 10
		goto a
	}
	goto U
bn:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 12
	e9 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(ah)))
	fb = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = fa
	aj = fb
	by = fc
	goto bo
bu:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = 0
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 12
	goto h
bp:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	bz = fj
	goto bq
br:
	fl = *(*int32)(unsafe.Add(a, _consts[73]))
	ak = fl
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn10817(m, ak, ai, aj)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		goto bu
	}
	goto h
V:
	m.StepsLeft = b - 1
	Fn10817(m, c, 25320323, q)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		f = q
		g = c
		h = e
		i = k
		j = 11
		goto a
	}
	goto W
X:
	bB = 0
	fB = m.G1
	if fB == 2 {
		goto bv
	}
	E = 27881892
	an = 11
	bC = bB
bw:
	fJ = m.G1
	if fJ == 2 {
		goto bx
	}
	bD = bB
by:
	fQ = m.G1
	if fQ == 0 {
		goto bz
	}
	ao = bC
bA:
	fS = m.G1
	bE = 0
	if base.B2i32(fS == bE)|base.B2i32(bD == bE) != 0 {
		goto bB
	}
	bF = E
bC:
	fV = m.G1
	if fV == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f5 = m.G1
	if f5 == 1 {
		f = q
		g = c
		h = e
		i = k
		j = 12
		goto a
	}
	F = bG
	goto Y
bv:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 12
	fF = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(am)))
	fH = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(am)+8))
	E = fG
	an = fH
	bC = fI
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
	ap = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = E
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 12
	bG = 0
	goto i
bx:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	bD = fP
	goto by
bz:
	fR = *(*int32)(unsafe.Add(a, _consts[8]))
	ao = fR
	goto bA
bB:
	m.StepsLeft = b - 1
	fT = Fn9585(m, ao, E, an, 2)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		goto bE
	}
	bF = fT
	goto bC
bD:
	bG = bF
	goto i
Z:
	m.StepsLeft = b - 1
	f7 = Fn7679(m, F)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		f = F
		g = c
		h = e
		i = k
		j = 13
		goto a
	}
	n = f7
	goto aa
ab:
	bH = 0
	ga = m.G1
	if ga == 2 {
		goto bF
	}
	ar = 25316261
	as = n
	bI = bH
bG:
	gi = m.G1
	if gi == 2 {
		goto bH
	}
	bJ = bH
bI:
	gq = m.G1
	if gq == 0 {
		goto bJ
	}
	at = bI
bK:
	gs = m.G1
	bK = 0
	if base.B2i32(gs == bK)|base.B2i32(bJ == bK) != 0 {
		goto bL
	}
j:
	gD = m.G1
	if gD == 1 {
		f = n
		g = c
		h = e
		i = k
		j = 14
		goto a
	}
	goto ac
bF:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 12
	ge = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(aq)))
	gg = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = gf
	as = gg
	bI = gh
	goto bG
bM:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = 0
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = at
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 12
	goto j
bH:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	bJ = gp
	goto bI
bJ:
	gr = *(*int32)(unsafe.Add(a, _consts[73]))
	at = gr
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn10817(m, at, ar, as)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		goto bM
	}
	goto j
ad:
	m.StepsLeft = b - 1
	Fn10817(m, c, 25316266, n)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		f = n
		g = c
		h = e
		i = k
		j = 15
		goto a
	}
	goto ae
af:
	bL = 0
	gH = m.G1
	if gH == 2 {
		goto bN
	}
	aw = 25316975
	ax = 1
	bM = bL
bO:
	gP = m.G1
	if gP == 2 {
		goto bP
	}
	bN = bL
bQ:
	gW = m.G1
	if gW == 0 {
		goto bR
	}
	ay = bM
bS:
	gY = m.G1
	bO = 0
	if base.B2i32(gY == bO)|base.B2i32(bN == bO) != 0 {
		goto bT
	}
k:
	g9 = m.G1
	if g9 == 1 {
		f = n
		g = c
		h = e
		i = k
		j = 16
		goto a
	}
	goto ag
bN:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 12
	gL = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(av)))
	gN = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aw = gM
	ax = gN
	bM = gO
	goto bO
bU:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = 0
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ay
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 12
	goto k
bP:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	bN = gV
	goto bQ
bR:
	gX = *(*int32)(unsafe.Add(a, _consts[73]))
	ay = gX
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn10817(m, ay, aw, ax)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		goto bU
	}
	goto k
ah:
	bP = 1
	m.StepsLeft = b - 1
	Fn10817(m, c, 25316980, bP)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == bP {
		f = n
		g = c
		h = e
		i = k
		j = 17
		goto a
	}
	goto ai
aj:
	bQ = 0
	hd = m.G1
	if hd == 2 {
		goto bV
	}
	G = 27881840
	aB = 40
	bR = bQ
bW:
	hl = m.G1
	if hl == 2 {
		goto bX
	}
	bS = bQ
bY:
	hs = m.G1
	if hs == 0 {
		goto bZ
	}
	aC = bR
b0:
	hu = m.G1
	bT = 0
	if base.B2i32(hu == bT)|base.B2i32(bS == bT) != 0 {
		goto b1
	}
	bU = G
b2:
	hx = m.G1
	if hx == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hH = m.G1
	if hH == 1 {
		f = n
		g = c
		h = e
		i = k
		j = 18
		goto a
	}
	H = bV
	goto ak
bV:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 12
	hh = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(aA)))
	hj = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	G = hi
	aB = hj
	bR = hk
	goto bW
b4:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = 0
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = G
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aC
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 12
	bV = 0
	goto l
bX:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	bS = hr
	goto bY
bZ:
	ht = *(*int32)(unsafe.Add(a, _consts[8]))
	aC = ht
	goto b0
b1:
	m.StepsLeft = b - 1
	hv = Fn9585(m, aC, G, aB, 2)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		goto b4
	}
	bU = hv
	goto b2
b3:
	bV = bU
	goto l
al:
	m.StepsLeft = b - 1
	hJ = Fn7679(m, H)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		f = H
		g = c
		h = e
		i = k
		j = 19
		goto a
	}
	r = hJ
	goto am
an:
	bW = 0
	hM = m.G1
	if hM == 2 {
		goto b5
	}
	aF = 25315082
	aG = r
	bX = bW
b6:
	hU = m.G1
	if hU == 2 {
		goto b7
	}
	bY = bW
b8:
	h1 = m.G1
	if h1 == 0 {
		goto b9
	}
	aH = bX
ca:
	h3 = m.G1
	bZ = 0
	if base.B2i32(h3 == bZ)|base.B2i32(bY == bZ) != 0 {
		goto cb
	}
m:
	ie = m.G1
	if ie == 1 {
		f = r
		g = c
		h = e
		i = k
		j = 20
		goto a
	}
	goto ao
b5:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 12
	hQ = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(aE)))
	hS = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = hR
	aG = hS
	bX = hT
	goto b6
cc:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = 0
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aF
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 12
	goto m
b7:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	bY = h0
	goto b8
b9:
	h2 = *(*int32)(unsafe.Add(a, _consts[73]))
	aH = h2
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn10817(m, aH, aF, aG)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		goto cc
	}
	goto m
ap:
	m.StepsLeft = b - 1
	Fn10817(m, c, 25315087, r)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		f = r
		g = c
		h = e
		i = k
		j = 21
		goto a
	}
	goto aq
ar:
	b0 = 0
	ij = m.G1
	if ij == 2 {
		goto cd
	}
	I = 27881984
	aK = 49
	b1 = b0
ce:
	ir = m.G1
	if ir == 2 {
		goto cf
	}
	b2 = b0
cg:
	iy = m.G1
	if iy == 0 {
		goto ch
	}
	aL = b1
ci:
	iA = m.G1
	b3 = 0
	if base.B2i32(iA == b3)|base.B2i32(b2 == b3) != 0 {
		goto cj
	}
	b4 = I
ck:
	iD = m.G1
	if iD == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iN = m.G1
	if iN == 1 {
		f = r
		g = c
		h = e
		i = k
		j = 22
		goto a
	}
	J = b5
	goto as
cd:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 12
	in = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(in)))
	io = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ip = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	I = io
	aK = ip
	b1 = iq
	goto ce
cm:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = 0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = I
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aL
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 12
	b5 = 0
	goto n
cf:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 4
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	b2 = ix
	goto cg
ch:
	iz = *(*int32)(unsafe.Add(a, _consts[8]))
	aL = iz
	goto ci
cj:
	m.StepsLeft = b - 1
	iB = Fn9585(m, aL, I, aK, 2)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto cm
	}
	b4 = iB
	goto ck
cl:
	b5 = b4
	goto n
at:
	m.StepsLeft = b - 1
	iP = Fn7679(m, J)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		f = J
		g = c
		h = e
		i = k
		j = 23
		goto a
	}
	l = iP
	goto au
av:
	b6 = 0
	iS = m.G1
	if iS == 2 {
		goto cn
	}
	aO = 25307961
	aP = l
	b7 = b6
co:
	i0 = m.G1
	if i0 == 2 {
		goto cp
	}
	b8 = b6
cq:
	i7 = m.G1
	if i7 == 0 {
		goto cr
	}
	aQ = b7
cs:
	i9 = m.G1
	b9 = 0
	if base.B2i32(i9 == b9)|base.B2i32(b8 == b9) != 0 {
		goto ct
	}
o:
	jk = m.G1
	if jk == 1 {
		f = l
		g = c
		h = e
		i = k
		j = 24
		goto a
	}
	goto aw
cn:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 12
	iW = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = *(*int32)(unsafe.Add(a, uint32(aN)))
	iY = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	aO = iX
	aP = iY
	b7 = iZ
	goto co
cu:
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = 0
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 4
	jg = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aO
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aQ
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 12
	goto o
cp:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	b8 = i6
	goto cq
cr:
	i8 = *(*int32)(unsafe.Add(a, _consts[73]))
	aQ = i8
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn10817(m, aQ, aO, aP)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		goto cu
	}
	goto o
ax:
	m.StepsLeft = b - 1
	Fn10817(m, c, 25307966, l)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		f = l
		g = c
		h = e
		i = k
		j = 25
		goto a
	}
	goto ay
az:
	ca = 0
	jo = m.G1
	if jo == 2 {
		goto cv
	}
	aT = 25320926
	aU = k
	cb = ca
cw:
	jw = m.G1
	if jw == 2 {
		goto cx
	}
	cc = ca
cy:
	jD = m.G1
	if jD == 0 {
		goto cz
	}
	aV = cb
cA:
	jF = m.G1
	cd = 0
	if base.B2i32(jF == cd)|base.B2i32(cc == cd) != 0 {
		goto cB
	}
p:
	jQ = m.G1
	if jQ == 1 {
		f = l
		g = c
		h = e
		i = k
		j = 26
		goto a
	}
	goto aA
cv:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 12
	js = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(aS)))
	ju = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aT = jt
	aU = ju
	cb = jv
	goto cw
cC:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = 0
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 4
	jM = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aT
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aV
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 12
	goto p
cx:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	cc = jC
	goto cy
cz:
	jE = *(*int32)(unsafe.Add(a, _consts[73]))
	aV = jE
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn10817(m, aV, aT, aU)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		goto cC
	}
	goto p
aB:
	m.StepsLeft = b - 1
	Fn10817(m, c, 25320931, k)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		f = l
		g = c
		h = e
		i = k
		j = 27
		goto a
	}
	goto aC
aD:
	jU = m.G1
	if jU == 2 {
		goto cD
	}
	K = k
cE:
	j1 = m.G1
	if j1 == 2 {
		goto cF
	}
	aX = 0
cG:
	j8 = m.G1
	ce = 0
	if base.B2i32(j8 == ce)|base.B2i32(aX == ce) != 0 {
		goto cH
	}
	w = K
cI:
	kb = m.G1
	if kb == 0 {
		goto cJ
	}
cK:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(aX == 1) != 0 {
		goto cL
	}
q:
	ko = m.G1
	if ko == 1 {
		f = l
		g = c
		h = e
		i = k
		j = 28
		goto a
	}
	goto aE
cD:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	K = j0
	goto cE
r:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = ci
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	cj = 4
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + cj
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = ch
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + cj
	goto q
cF:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	aX = j7
	goto cG
cH:
	m.StepsLeft = b - 1
	j9 = Fn9608(m, K)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		ch = K
		ci = 0
		goto r
	}
	w = j9
	goto cI
cJ:
	cf = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(cf+556))) = w
	*(*int32)(unsafe.Add(a, uint32(cf+552))) = w
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn11274(m, w)
	a = m.M
	b = m.StepsLeft
	cg = 1
	kd = m.G1
	if kd == cg {
		ch = w
		ci = cg
		goto r
	}
	goto q
aF:
	ck = 0
	kq = m.G1
	if kq == 2 {
		goto cM
	}
	aZ = 25314921
	a0 = e
	cl = ck
cN:
	ky = m.G1
	if ky == 2 {
		goto cO
	}
	cm = ck
cP:
	kF = m.G1
	if kF == 0 {
		goto cQ
	}
	a1 = cl
cR:
	kH = m.G1
	cn = 0
	if base.B2i32(kH == cn)|base.B2i32(cm == cn) != 0 {
		goto cS
	}
s:
	kS = m.G1
	if kS == 1 {
		f = l
		g = c
		h = e
		i = k
		j = 29
		goto a
	}
	goto aG
cM:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 12
	ku = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ku)))
	kv = *(*int32)(unsafe.Add(a, uint32(aY)))
	kw = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	aZ = kv
	a0 = kw
	cl = kx
	goto cN
cT:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = 0
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a1
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 12
	goto s
cO:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 4
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	cm = kE
	goto cP
cQ:
	kG = *(*int32)(unsafe.Add(a, _consts[73]))
	a1 = kG
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn10817(m, a1, aZ, a0)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		goto cT
	}
	goto s
aH:
	m.StepsLeft = b - 1
	Fn10817(m, c, 25314926, e)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		f = l
		g = c
		h = e
		i = k
		j = 30
		goto a
	}
	goto aI
aJ:
	co = 0
	kW = m.G1
	if kW == 2 {
		goto cU
	}
	x = 25300163
	a3 = co
cV:
	k3 = m.G1
	if k3 == 2 {
		goto cW
	}
	L = co
cX:
	la = m.G1
	cq = 0
	if base.B2i32(la == cq)|base.B2i32(L == cq) != 0 {
		goto cY
	}
	N = a3
cZ:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(L == 1) != 0 {
		goto c0
	}
	a4 = x
c1:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(L == 2) != 0 {
		goto c2
	}
b:
	lr = m.G1
	if lr == 1 {
		f = l
		g = c
		h = e
		i = k
		j = 31
		goto a
	}
	goto aK
cU:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 8
	k0 = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(cp)))
	k2 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	x = k1
	a3 = k2
	goto cV
c:
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = a7
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 4
	ln = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = a5
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = a6
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 8
	goto b
cW:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	L = k9
	goto cX
cY:
	m.StepsLeft = b - 1
	lb = Fn4363(m)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		a5 = x
		a6 = a3
		a7 = 0
		goto c
	}
	N = lb
	goto cZ
c0:
	m.StepsLeft = b - 1
	le = Fn9570(m, x)
	a = m.M
	b = m.StepsLeft
	cr = 1
	lf = m.G1
	if lf == cr {
		a5 = x
		a6 = N
		a7 = cr
		goto c
	}
	a4 = le
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn7278(m, N, a4)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		a5 = a4
		a6 = N
		a7 = 2
		goto c
	}
	goto b
	goto b
}
func Fn10948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cu, cv, cw, cx, cy, i, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, g, ac, e, f, h, bk, bl, bm, am, ad, aX, aY int32
	var v, cM, cN, cO, cP, cQ, cR, cS, D, cT, cU, E, bn, bo, c, av int32
	var d, cV, bp, cW, cX, w, cY, cZ, c0, aw, y, c1, an, ax, c2, ae int32
	var af, F, c3, c4, bq, aZ, c5, c6, c7, c8, c9, ay, da, db, dc, dd int32
	var az, ag, br, bs, de, df, dg, dh, di, dj, dk, a0, dl, dm, aA, dn int32
	var aB, aC, do, bt, dp, dq, G, dr, ds, dt, du, a1, a2, dv, dw, bu int32
	var dx, bv, a3, dy, bw, bx, by, bz, dz, dA, dB, dC, dD, dE, aD, dF int32
	var dG, dH, bA, bB, dI, H, dJ, ao, bC, bD, bE, bF, A, B, bG, dK int32
	var dL, bH, q, x, dM, dN, I, dO, dP, ap, aE, dQ, dR, dS, aF, dT int32
	var bI, bJ, ah, dU, dV, bK, a4, a5, bL, bM, bN, a6, aG, dW, bO, dX int32
	var dY, dZ, bP, bQ, aH, aI, aJ, d0, aK, d1, d2, d3, d4, d5, J, d6 int32
	var d7, d8, d9, ea, eb, ec, aq, ar, ai, C, a7, bR, a8, ed, ee, ef int32
	var eg, eh, ei, ej, as, ek, el, em, aL, en, bS, eo, ep, K, eq, er int32
	var at, es, et, bT, eu, aM, ev, ew, bU, bV, ex, ey, ez, a9, eA, ba int32
	var eB, eC, eD, eE, eF, bW, bX, eG, aN, aO, aP, aQ, aR, eH, eI, eJ int32
	var eK, eL, eM, L, eN, eO, eP, bY, eQ, bZ, eR, eS, eT, b0, b1, N int32
	var aj, bb, ak, eU, bc, b2, b3, au, aS, aT, eV, eW, eX, bd, eY, j int32
	var k, l, n, r, o, s, t, u, eZ, e0, e1, b4, b5, b6, b7, b8 int32
	var b9, be, ca, cb, cc, e2, cd, ce, cf, cg, ch, aU, ci, cj, ck, e3 int32
	var bf, e4, cl, cm, cn, e5, bg, e6, e7, e8, e9, fa, co, fb, fc, O int32
	var al, fd, fe, ff, fg, fh, fi, fj, aV, fk, fl, cp, fm, aW, fn, cq int32
	var fo, fp, bh, fq, cr, fr, fs, cs, ft, fu, fv, fw, fx, fy, fz, fA int32
	var bi, bj, fB, fC, fD, fE, fF, fG, ct, fH, fI, fJ, fK, fL, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, fM, fN, fO, fP, fQ int32
	var fR, p, fS, fT, fU int32
	z = 0
	cu = m.G1
	if cu == 2 {
		goto m
	}
	g = l0
	ac = l1
	e = l2
	f = l3
	h = l4
	bk = z
	bl = z
	bm = z
	am = z
	ad = z
	aX = z
	aY = z
	v = z
n:
	cM = m.G1
	if cM == 2 {
		goto o
	}
	D = z
p:
	cT = m.G1
	if cT == 0 {
		goto q
	}
	c = bk
	av = bl
	d = bm
r:
	cV = m.G1
	bp = 0
	if base.B2i32(cV == bp)|base.B2i32(D == bp) != 0 {
		goto s
	}
	w = aX
t:
	cY = m.G1
	if cY == 0 {
		goto u
	}
	aw = av
	y = aY
v:
	c1 = m.G1
	if c1 == 0 {
		goto w
	}
	ae = aw
	af = am
	F = ad
x:
	c3 = m.G1
	if c3 == 0 {
		goto y
	}
z:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(D == 1) != 0 {
		goto A
	}
	H = ae
B:
	dJ = m.G1
	if dJ == 0 {
		goto C
	}
	bE = af
	bF = F
D:
	A = H
	B = bE
	bG = bF
E:
	dK = m.G1
	if dK == 0 {
		goto F
	}
	q = bG
	x = v
G:
	dM = m.G1
	if dM == 0 {
		goto H
	}
	aE = A
I:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(D == 2) != 0 {
		goto J
	}
	aF = aE
K:
	dT = m.G1
	if dT == 0 {
		goto L
	}
	bJ = aF
M:
	ah = bJ
c:
	dU = m.G1
	if dU == 0 {
		goto N
	}
	aG = h
O:
	dW = m.G1
	if dW == 0 {
		goto P
	}
	aH = e
	aI = aG
	aJ = ah
Q:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(D == 3) != 0 {
		goto R
	}
	bZ = f
S:
	eR = m.G1
	if eR == 0 {
		goto T
	}
	b0 = aH
	b1 = aJ
U:
	N = b0
	aj = bZ
	bb = aI
	ak = b1
g:
	eU = m.G1
	if eU == 0 {
		goto V
	}
	au = g
	aS = bb
	aT = B
W:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(D == 4) != 0 {
		goto X
	}
	bd = d
Y:
	eY = m.G1
	if eY == 0 {
		b5 = au
		b6 = N
		b7 = aj
		b8 = aS
		b9 = ak
		be = bd
		ca = aT
		cb = q
		cc = x
		goto Z
	}
	j = au
	k = N
	l = aj
	n = aS
	r = ak
	o = bd
	s = aT
	t = q
	u = x
a:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(D == 5) != 0 {
		goto aa
	}
	b4 = o
ab:
	b5 = j
	b6 = k
	b7 = l
	b8 = n
	b9 = r
	be = b4
	ca = s
	cb = t
	cc = u
Z:
	e2 = m.G1
	if e2 == 0 {
		goto ac
	}
	cd = b5
	ce = b6
	cf = b7
	cg = b8
	ch = b9
	aU = be
	ci = ca
	cj = cb
	ck = cc
ad:
	e3 = m.G1
	if e3 == 0 {
		goto ae
	}
	cm = cd
	cn = c
af:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(D == 6) != 0 {
		goto ag
	}
ah:
	fL = m.G1
	if fL == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 52
	cy = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(i)))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cH = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+40))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+48))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = cz
	ac = cL
	e = cA
	f = cB
	h = cC
	bk = cD
	bl = cE
	bm = cF
	am = cG
	ad = cH
	aX = cI
	aY = cJ
	v = cK
	goto n
b:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = ab
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aa
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 52
	m.StepsLeft = b
	return 0
o:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	D = cS
	goto p
q:
	cU = m.G0
	E = cU - 96
	m.G0 = E
	bn = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = bn
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = e
	if h != 0 {
		goto aj
	}
	bo = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ac
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = 303130
	c = E
	av = E + 4
	d = bn
	goto r
aj:
	bo = 4
	goto ak
s:
	m.StepsLeft = b - 1
	cW = Fn10914(m, d, g, ac, av)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		P = g
		Q = e
		R = f
		S = h
		T = c
		U = av
		V = d
		W = am
		X = ad
		Y = aX
		Z = aY
		aa = v
		ab = 0
		goto b
	}
	w = cW
	goto t
u:
	cZ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+12)))
	aw = base.B2i32(w == 0)
	y = c0
	goto v
w:
	if aw != 0 {
		j = g
		k = e
		l = f
		n = h
		r = aw
		o = d
		s = am
		t = ad
		u = v
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if an == 0 {
		j = g
		k = e
		l = f
		n = h
		r = an
		o = d
		s = am
		t = ad
		u = v
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if ax == 0 {
		j = g
		k = e
		l = f
		n = h
		r = an
		o = d
		s = ax
		t = ad
		u = v
		goto a
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ae = an
	af = ax
	F = c2&15 - 7
	goto x
y:
	switch F {
	case 0:
		j = g
		k = e
		l = f
		n = h
		r = ae
		o = d
		s = af
		t = F
		u = v
		goto a
	default:
		A = ae
		B = af
		bG = F
		goto E
	case 4:
	}
	goto z
A:
	bq = 2
	aZ = 0
	c5 = m.G1
	if c5 == bq {
		goto al
	}
	az = bq
	ag = ae
	br = aZ
	bs = aZ
am:
	de = m.G1
	if de == 2 {
		goto an
	}
	a0 = aZ
ao:
	dl = m.G1
	if dl == 0 {
		goto ap
	}
	aB = br
	aC = bs
aq:
	do = m.G1
	bt = 0
	if base.B2i32(do == bt)|base.B2i32(a0 == bt) != 0 {
		goto ar
	}
	G = az
as:
	dr = m.G1
	if dr == 0 {
		goto at
	}
	a1 = ag
	a2 = aC
au:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(a0 == 1) != 0 {
		goto av
	}
	bv = G
aw:
	a3 = bv
h:
	dy = m.G1
	if dy == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bB = 1
	dI = m.G1
	if dI == bB {
		P = g
		Q = e
		R = f
		S = h
		T = c
		U = ae
		V = d
		W = af
		X = F
		Y = w
		Z = y
		aa = v
		ab = bB
		goto b
	}
	H = bA
	goto B
al:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 16
	c9 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	db = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = da
	ag = dd
	br = db
	bs = dc
	goto am
j:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = bz
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bw
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = by
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 16
	bA = 0
	goto i
an:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	a0 = dk
	goto ao
ap:
	dm = m.G0
	aA = dm - 16
	m.G0 = aA
	dn = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = dn
	aB = aA
	aC = aA + 12
	goto aq
ar:
	m.StepsLeft = b - 1
	dp = Fn11039(m, az, ag, aC)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		bw = az
		bx = ag
		by = aC
		bz = 0
		goto j
	}
	G = dp
	goto as
at:
	if G == 0 {
		goto ay
	}
	ds = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if ds != 0 {
		a3 = G
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	du = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	a1 = du
	a2 = dt
	goto au
ay:
	a3 = 0
	goto h
av:
	m.StepsLeft = b - 1
	dw = Fn10919(m, G, a1, a2)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dx = m.G1
	if dx == bu {
		bw = G
		bx = a1
		by = a2
		bz = bu
		goto j
	}
	bv = dw
	goto aw
ax:
	m.G0 = aB + 16
	bA = a3
	goto i
C:
	if H == 0 {
		j = g
		k = e
		l = f
		n = h
		r = H
		o = d
		s = af
		t = F
		u = v
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if ao == 0 {
		j = g
		k = e
		l = f
		n = h
		r = H
		o = d
		s = ao
		t = F
		u = v
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bD = base.B2i32(bC&15 == 7)
	if bC&15 == 7 {
		j = g
		k = e
		l = f
		n = h
		r = H
		o = d
		s = ao
		t = bD
		u = v
		goto a
	}
	bE = ao
	bF = bD
	goto D
F:
	dL = *(*int32)(unsafe.Add(a, uint32(A)))
	bH = int32(uint32(dL)>>18) & 3
	q = bH
	x = base.B2i32(bH == 1)
	goto G
H:
	if x != 0 {
		ah = A
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(B+32)))
	if dN == 2961 {
		ah = A
		goto c
	}
	if base.B2i32(h == 0)&base.B2i32(q == 2) != 0 {
		j = g
		k = e
		l = f
		n = h
		r = A
		o = d
		s = B
		t = q
		u = x
		goto a
	}
	if h != 0 {
		ah = A
		goto c
	}
	if q != 3 {
		ah = A
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if I == 0 {
		ap = I
		goto e
	}
	if I&3 != 0 {
		ap = I
		goto e
	}
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if dO&31 != 28 {
		ap = I
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(I+4)))
	ap = dP
e:
	if y == 10 {
		j = g
		k = e
		l = f
		n = h
		r = ap
		o = d
		s = B
		t = q
		u = x
		goto a
	}
	aE = ap
	goto I
J:
	m.StepsLeft = b - 1
	dR = Fn7675(m, y, aE)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		P = g
		Q = e
		R = f
		S = h
		T = c
		U = aE
		V = d
		W = B
		X = q
		Y = w
		Z = y
		aa = x
		ab = 2
		goto b
	}
	aF = dR
	goto K
L:
	bI = base.B2i32(aF == 0)
	if aF == 0 {
		j = g
		k = e
		l = f
		n = h
		r = bI
		o = d
		s = B
		t = q
		u = x
		goto a
	}
	bJ = bI
	goto M
N:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(d+84))))
	if dV&2 == 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	aG = base.B2i32(129 <= e)
	goto O
az:
	bK = d + 104
	m.StepsLeft = b - 1
	Fn10231(m, bK)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+100)))
	if uint32(a4) < uint32(a5) {
		goto aB
	}
	bL = (a4-a5)>>2 + 1
aC:
	bM = *(*int32)(unsafe.Add(a, uint32(d+108)))
	bN = int32(uint32(bM) >> 2)
	if bN == 0 {
		goto aD
	}
	if uint32(bM) < 8196 {
		goto aE
	}
	a6 = base.B2i32(uint32(bN-2048) < uint32(bL))
k:
	if a6 != 0 {
		cd = g
		ce = e
		cf = f
		cg = h
		ch = ah
		aU = d
		ci = B
		cj = q
		ck = x
		goto ad
	}
	goto aA
aB:
	bL = (a5 - a4) >> 2
	goto aC
aD:
	a6 = 0
	goto k
aE:
	a6 = 1
	goto k
P:
	if aG == 0 {
		goto aF
	}
	bO = 8
	dX = *(*int32)(unsafe.Add(a, uint32(w+bO)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+bO)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	bP = 0
	bQ = base.B2i32(dZ&15 == bP)
	if bQ == bP {
		goto aG
	}
	aH = c + 80
	aI = c + 88
	aJ = c + 92
	goto Q
aF:
	N = e
	aj = f
	bb = aG
	ak = 0
	goto g
aG:
	N = e
	aj = f
	bb = bQ
	ak = 0
	goto g
R:
	aK = 0
	d1 = m.G1
	if d1 == 2 {
		goto aH
	}
	aq = aH
	ar = f
	ai = aI
	C = aJ
	a7 = aK
	bR = aK
	a8 = aK
aI:
	ed = m.G1
	if ed == 2 {
		goto aJ
	}
	as = aK
aK:
	ek = m.G1
	if ek == 0 {
		goto aL
	}
	aL = bR
aM:
	en = m.G1
	bS = 0
	if base.B2i32(en == bS)|base.B2i32(as == bS) != 0 {
		goto aN
	}
	K = aL
aO:
	eq = m.G1
	if eq == 0 {
		goto aP
	}
	at = a8
aQ:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(as == 1) != 0 {
		goto aR
	}
	aM = ar
aS:
	ev = m.G1
	ew = m.G1
	if ew != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = K
	*(*int32)(unsafe.Add(a, uint32(C))) = 2
	bU = base.B2i32(a7 == 0)
aU:
	if bU != 0 {
		goto aV
	}
	bV = 1
aW:
	if bV != 0 {
		goto aX
	}
	ba = C
aY:
	eB = m.G1
	if eB == 0 {
		goto aZ
	}
a0:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(as == 3) != 0 {
		goto a1
	}
	bW = ba
a2:
	bX = bW
a3:
	eG = m.G1
	if eG == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eQ = m.G1
	if eQ == 1 {
		P = g
		Q = aH
		R = f
		S = aI
		T = c
		U = aJ
		V = d
		W = B
		X = q
		Y = w
		Z = y
		aa = x
		ab = 3
		goto b
	}
	bZ = bY
	goto S
aH:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 28
	d5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(J)))
	d7 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(J)+20))
	eb = *(*int32)(unsafe.Add(a, uint32(J)+24))
	ec = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aq = d6
	ar = ec
	ai = d7
	C = d8
	a7 = d9
	bR = ea
	a8 = eb
	goto aI
d:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = aR
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aq
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = aQ
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 28
	bY = 0
	goto l
aJ:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	as = ej
	goto aK
aL:
	el = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = el | 1
	em = *(*int32)(unsafe.Add(a, uint32(C)))
	aL = em
	goto aM
aN:
	m.StepsLeft = b - 1
	eo = Fn4033(m, aL)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		aN = ar
		aO = C
		aP = aL
		aQ = a8
		aR = 0
		goto d
	}
	K = eo
	goto aO
aP:
	er = *(*int32)(unsafe.Add(a, uint32(C)))
	at = er
	goto aQ
aR:
	m.StepsLeft = b - 1
	et = Fn4048(m, K, ar, at)
	a = m.M
	b = m.StepsLeft
	bT = 1
	eu = m.G1
	if eu == bT {
		aN = ar
		aO = C
		aP = K
		aQ = at
		aR = bT
		goto d
	}
	aM = et
	goto aS
aT:
	bU = aM
	goto aU
aV:
	bV = ev
	goto aW
aX:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(as == 2) != 0 {
		goto a5
	}
	a9 = C
a6:
	eA = m.G1
	if eA == 0 {
		bX = a9
		goto a3
	}
	ba = a9
	goto aY
a5:
	m.StepsLeft = b - 1
	ey = Fn4049(m, K)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		aN = aM
		aO = C
		aP = K
		aQ = at
		aR = 2
		goto d
	}
	a9 = ey
	goto a6
aZ:
	eC = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = eC | 64
	goto a0
a1:
	m.StepsLeft = b - 1
	eE = Fn6030(m)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		aN = aM
		aO = ba
		aP = K
		aQ = at
		aR = 3
		goto d
	}
	bW = eE
	goto a2
a4:
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = bX
	bY = aq
	goto l
T:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+88))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b0 = eT
	b1 = eS
	goto U
V:
	bc = d + 80
	b2 = *(*int32)(unsafe.Add(a, uint32(bc)))
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 303130
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 44
	au = c + 52
	aS = bc
	aT = b2
	goto W
X:
	m.StepsLeft = b - 1
	eW = Fn11020(m, d, au, aj)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		P = au
		Q = N
		R = aj
		S = aS
		T = c
		U = ak
		V = d
		W = aT
		X = q
		Y = w
		Z = y
		aa = x
		ab = 4
		goto b
	}
	bd = eW
	goto Y
aa:
	m.StepsLeft = b - 1
	e0 = Fn11102(m, o, j, ac, k, l, n, y)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		P = j
		Q = k
		R = l
		S = n
		T = c
		U = r
		V = o
		W = s
		X = t
		Y = w
		Z = y
		aa = u
		ab = 5
		goto b
	}
	b4 = e0
	goto ab
ac:
	m.G0 = c + 96
	m.StepsLeft = b
	return be
ae:
	bf = aU + 84
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	cl = e4 | 2
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(cl)
	cm = cl
	cn = bf
	goto af
ag:
	bg = 0
	e6 = m.G1
	if e6 == 2 {
		goto a7
	}
	O = aU
	al = bg
a8:
	fd = m.G1
	if fd == 2 {
		goto a9
	}
	aV = bg
ba:
	fk = m.G1
	if fk == 0 {
		goto bb
	}
	cp = bg
bc:
	fm = m.G1
	if fm == 0 {
		goto bd
	}
	aW = al
be:
	fn = m.G1
	cq = 0
	if base.B2i32(fn == cq)|base.B2i32(aV == cq) != 0 {
		goto bf
	}
bg:
	fp = m.G1
	if fp == 0 {
		goto bh
	}
	bh = aW
bi:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(aV == 1) != 0 {
		goto bj
	}
bk:
	fs = m.G1
	if fs == 0 {
		goto bl
	}
	cs = bh
bm:
	ft = m.G1
	if ft == 0 {
		goto bn
	}
bo:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(aV == 2) != 0 {
		goto bp
	}
bq:
	fA = m.G1
	if fA == 0 {
		goto br
	}
bs:
	fK = m.G1
	if fK == 1 {
		P = cm
		Q = ce
		R = cf
		S = cg
		T = cn
		U = ch
		V = aU
		W = ci
		X = cj
		Y = w
		Z = y
		aa = ck
		ab = 6
		goto b
	}
	goto ah
a7:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 8
	fa = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(co)))
	fc = *(*int32)(unsafe.Add(a, uint32(co)+4))
	O = fb
	al = fc
	goto a8
f:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = bj
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = O
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = bi
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 8
	goto bs
a9:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	aV = fj
	goto ba
bb:
	m.StepsLeft = b - 1
	fl = Fn5648(m)
	a = m.M
	b = m.StepsLeft
	cp = fl
	goto bc
bd:
	if cp != 0 {
		bh = al
		goto bi
	}
	if 2 <= uint32(al) {
		cs = al
		goto bm
	}
	aW = al ^ 1
	goto be
bf:
	m.StepsLeft = b - 1
	Fn10873(m, O, aW)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		bi = aW
		bj = 0
		goto f
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.StepsLeft = b - 1
	Fn5129(m, 25329874, 0)
	a = m.M
	b = m.StepsLeft
	cr = 1
	fr = m.G1
	if fr == cr {
		bi = bh
		bj = cr
		goto f
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	fu = 2
	*(*uint8)(unsafe.Add(a, uint32(O+84))) = uint8(fu)
	fv = *(*int32)(unsafe.Add(a, uint32(O+28)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv+16)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw+216)))
	*(*int32)(unsafe.Add(a, uint32(O+76))) = fx
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn10874(m, O, 6)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		bi = cs
		bj = 2
		goto f
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11024(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bR, bS, bT, bU, bV, g, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var aA, H, aT, I, B, aU, aV, s, e, b5, b6, b7, b8, b9, ca, cb int32
	var n, cc, aW, aX, aY, h, cd, t, ce, aZ, cf, cg, c, Y, d, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, aB, ct, a0, aC, cu int32
	var a1, aD, cv, cw, cx, cy, cz, a2, cA, cB, a3, a4, cC, cD, cE, cF int32
	var cG, cH, cI, a5, cJ, cK, a6, cL, Z, aa, cM, cN, a7, ab, cO, a8 int32
	var cP, cQ, a9, aE, cR, cS, cT, cU, cV, cW, cX, ba, cY, cZ, c0, bb int32
	var c1, i, c2, c3, c4, c5, bc, C, ac, c6, ad, c7, c8, ae, J, K int32
	var c9, da, bd, db, af, dc, be, dd, bf, bg, D, ag, ah, ai, de, bh int32
	var bi, bj, bk, aF, L, E, aj, df, bl, dg, f, ak, dh, aG, bm, aH int32
	var di, aI, dj, dk, dl, dm, dn, bn, do, dp, bo, bp, dq, dr, ds, dt int32
	var du, dv, dw, bq, dx, dy, br, dz, al, am, dA, dB, bs, an, dC, bt int32
	var dD, dE, bu, aJ, dF, dG, dH, dI, dJ, dK, dL, bv, dM, dN, dO, bw int32
	var dP, j, dQ, dR, bx, dS, by, F, ao, dT, aK, dU, ap, N, O, dV int32
	var dW, dX, aq, dY, dZ, bz, G, ar, as, at, bA, d0, bB, au, o, p int32
	var q, P, d1, bC, aL, aM, av, bD, bE, bF, bG, bH, aN, bI, bJ, aO int32
	var bK, bL, aP, bM, bN, d2, aQ, aw, bO, r, ax, d3, bP, d4, d5, Q int32
	var d6, R, d7, aR, bQ, aS, d8, d9, ay, az, ea, eb, S, T, U, V int32
	var W, X, ec, ed, ee, u, v, w, x, y, z, A, ef, eg, eh, ei int32
	var ej, ek, k, el, em, en int32
	l = 0
	bR = m.G1
	if bR == 2 {
		goto r
	}
	aA = l0
	H = l1
	aT = l
	I = l
	B = l
	aU = l
	aV = l
	s = l
	e = l
s:
	b5 = m.G1
	if b5 == 2 {
		goto t
	}
	n = l
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
	aY = aT
	h = aV
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	c = aA
	Y = aY
	d = aU
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	aB = Y
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	aC = aB
C:
	cu = m.G1
	a1 = 0
	if base.B2i32(cu == a1)|base.B2i32(n == a1) != 0 {
		goto D
	}
	i = I
E:
	c2 = m.G1
	if c2 == 0 {
		goto F
	}
	C = aC
	ac = B
G:
	c6 = m.G1
	if c6 == 0 {
		goto H
	}
	ae = i
	J = ac
	K = s
I:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(n == 1) != 0 {
		goto J
	}
	af = ae
K:
	dc = m.G1
	if dc == 0 {
		goto L
	}
	bf = C
	bg = af
M:
	D = bf
	ag = bg
	ah = J
	ai = K
d:
	de = m.G1
	if de != 0 {
		goto N
	}
	bh = c + 16
	if D != 0 {
		goto O
	}
	bi = bh
P:
	bj = bh
	bk = bi
Q:
	aF = bj
	L = ah
	E = ai
	aj = bk
g:
	df = m.G1
	if df == 0 {
		goto R
	}
	f = aj
	ak = aF
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	aH = ak
U:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(n == 2) != 0 {
		goto V
	}
	j = L
W:
	dQ = m.G1
	if dQ == 0 {
		goto X
	}
	F = aH
	ao = E
Y:
	dT = m.G1
	if dT == 0 {
		goto Z
	}
	ap = j
	N = ao
	O = e
aa:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(n == 3) != 0 {
		goto ab
	}
	aq = ap
ac:
	dY = m.G1
	if dY == 0 {
		goto ad
	}
	bz = F
ae:
	G = bz
	ar = aq
	as = N
	at = O
e:
	if G != 0 {
		goto af
	}
	bA = f + 16
ag:
	d0 = m.G1
	if d0 != 0 {
		goto ah
	}
	bB = bA
ai:
	au = G
	o = ar
	p = as
	q = at
	P = bB
h:
	d1 = m.G1
	if d1 == 0 {
		goto aj
	}
	r = P
	ax = au
ak:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(n == 4) != 0 {
		goto al
	}
	Q = d
am:
	d6 = m.G1
	if d6 == 0 {
		goto an
	}
	ay = ax
	az = Q
ao:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(n == 5) != 0 {
		goto ap
	}
aq:
	S = r
	T = ay
	U = o
	V = az
	W = p
	X = q
c:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(n == 6) != 0 {
		goto ar
	}
i:
	ee = m.G1
	if ee == 0 {
		goto as
	}
at:
	m.StepsLeft = b
	return
r:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 36
	bV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = bW
	H = b4
	aT = bX
	I = bY
	B = bZ
	aU = b0
	aV = b1
	s = b2
	e = b3
	goto s
b:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = A
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = z
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 36
	m.StepsLeft = b
	return
t:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	n = cb
	goto u
v:
	aW = m.G0
	aX = aW - 16
	m.G0 = aX
	aY = aW
	h = aX
	goto w
x:
	t = aA
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto f
	}
	if t&3 != 0 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	if ce&31 != 28 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t+68)))
	switch aZ {
	case 0, 10:
		goto i
	default:
		t = aZ
		goto au
	}
av:
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	cg = *(*int32)(unsafe.Add(a, _consts[3]))
	c = t
	Y = base.B2i32(cg == t)
	d = cf
	goto y
f:
	goto av
z:
	if Y != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, _consts[58]))
	if ci == c {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, _consts[8]))
	if cj == c {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, _consts[39]))
	if ck == c {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, _consts[69]))
	if cl == c {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, _consts[74]))
	if cm == c {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, _consts[75]))
	if cn == c {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, _consts[76]))
	if co == c {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, _consts[77]))
	if cp == c {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[78]))
	if cq == c {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, _consts[79]))
	if cr != c {
		S = Y
		T = I
		U = B
		V = d
		W = s
		X = e
		goto c
	}
a:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aB = base.B2i32(cs&1 == 0)
	goto A
B:
	if aB == 0 {
		goto aw
	}
ax:
	aF = I
	L = B
	E = s
	aj = c + 16
	goto g
ay:
	aC = a0
	goto C
aw:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if a0 != 0 {
		goto ay
	}
	goto ax
D:
	aD = 0
	cv = m.G1
	if cv == 2 {
		goto az
	}
	a3 = aD
	a4 = aD
aA:
	cC = m.G1
	if cC == 2 {
		goto aB
	}
	a5 = aD
aC:
	cJ = m.G1
	if cJ == 0 {
		goto aD
	}
	Z = a3
	aa = a4
aE:
	cM = m.G1
	if cM == 0 {
		goto aF
	}
	ab = Z
aG:
	cO = m.G1
	a8 = 0
	if base.B2i32(cO == a8)|base.B2i32(a5 == a8) != 0 {
		goto aH
	}
	a9 = ab
aI:
	aE = a9
j:
	cR = m.G1
	if cR == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c1 = m.G1
	if c1 == 1 {
		u = aC
		v = I
		w = B
		x = d
		y = s
		z = e
		A = 0
		goto b
	}
	i = bb
	goto E
az:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(a2)))
	cB = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = cA
	a4 = cB
	goto aA
aK:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ab
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = aa
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	bb = 0
	goto k
aB:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	a5 = cI
	goto aC
aD:
	cK = m.G0
	a6 = cK - 16
	m.G0 = a6
	cL = *(*int32)(unsafe.Add(a, _consts[37]))
	Z = cL
	aa = a6
	goto aE
aF:
	if Z == 0 {
		goto aL
	}
	cN = *(*int32)(unsafe.Add(a, _consts[38]))
	if cN == 0 {
		aE = Z
		goto j
	}
	m.StepsLeft = b - 1
	a7 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = a7
	ab = a7
	goto aG
aL:
	aE = 28502544
	goto j
aH:
	m.StepsLeft = b - 1
	cP = Fn11228(m, ab)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aK
	}
	a9 = cP
	goto aI
aJ:
	m.G0 = aa + 16
	bb = aE
	goto k
F:
	if i == 0 {
		goto l
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+72))))
	if c3 != 0 {
		goto l
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+73))))
	if c4 == 0 {
		aF = i
		L = B
		E = s
		aj = c + 16
		goto g
	}
l:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bc = 0
	C = bc
	ac = base.B2i32(c5&1 == bc)
	goto G
H:
	if ac != 0 {
		D = C
		ag = i
		ah = ac
		ai = s
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+96)))
	c7 = base.B2i32(ad == 0)
	if ad == 0 {
		D = C
		ag = i
		ah = ad
		ai = c7
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = c8
	J = ad
	K = h + 4
	goto I
J:
	m.StepsLeft = b - 1
	da = Fn9464(m, J, ae, K)
	a = m.M
	b = m.StepsLeft
	bd = 1
	db = m.G1
	if db == bd {
		u = C
		v = ae
		w = J
		x = d
		y = K
		z = e
		A = bd
		goto b
	}
	af = da
	goto K
L:
	be = base.B2i32(af == 0)
	if af == 0 {
		D = C
		ag = be
		ah = J
		ai = K
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bf = dd
	bg = be
	goto M
N:
	bj = ag
	bk = D
	goto Q
O:
	bi = D
	goto P
R:
	bl = *(*int32)(unsafe.Add(a, uint32(aj+44)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+2)))
	f = bl
	ak = base.B2i32(dg&1 == 0)
	goto S
T:
	if ak == 0 {
		goto aM
	}
	bm = ak
aN:
	au = bm
	o = L
	p = E
	q = e
	P = f + 16
	goto h
aO:
	aH = aG
	goto U
aM:
	aG = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if aG != 0 {
		goto aO
	}
	bm = aG
	goto aN
V:
	aI = 0
	dj = m.G1
	if dj == 2 {
		goto aP
	}
	bo = aI
	bp = aI
aQ:
	dq = m.G1
	if dq == 2 {
		goto aR
	}
	bq = aI
aS:
	dx = m.G1
	if dx == 0 {
		goto aT
	}
	al = bo
	am = bp
aU:
	dA = m.G1
	if dA == 0 {
		goto aV
	}
	an = al
aW:
	dC = m.G1
	bt = 0
	if base.B2i32(dC == bt)|base.B2i32(bq == bt) != 0 {
		goto aX
	}
	bu = an
aY:
	aJ = bu
m:
	dF = m.G1
	if dF == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dP = m.G1
	if dP == 1 {
		u = f
		v = aH
		w = L
		x = d
		y = E
		z = e
		A = 2
		goto b
	}
	j = bw
	goto W
aP:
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
	goto aQ
a0:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = an
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = am
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	bw = 0
	goto n
aR:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bq = dw
	goto aS
aT:
	dy = m.G0
	br = dy - 16
	m.G0 = br
	dz = *(*int32)(unsafe.Add(a, _consts[37]))
	al = dz
	am = br
	goto aU
aV:
	if al == 0 {
		goto a1
	}
	dB = *(*int32)(unsafe.Add(a, _consts[38]))
	if dB == 0 {
		aJ = al
		goto m
	}
	m.StepsLeft = b - 1
	bs = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bs
	an = bs
	goto aW
a1:
	aJ = 28502544
	goto m
aX:
	m.StepsLeft = b - 1
	dD = Fn11228(m, an)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto a0
	}
	bu = dD
	goto aY
aZ:
	m.G0 = am + 16
	bw = aJ
	goto n
X:
	if j == 0 {
		goto o
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(j+72))))
	if dR != 0 {
		goto o
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(j+73))))
	if bx == 0 {
		au = bx
		o = j
		p = E
		q = e
		P = f + 16
		goto h
	}
o:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	by = 0
	F = by
	ao = base.B2i32(dS&1 == by)
	goto Y
Z:
	if ao != 0 {
		G = F
		ar = j
		as = ao
		at = e
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if aK == 0 {
		G = F
		ar = j
		as = aK
		at = e
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = dU
	N = aK
	O = h + 12
	goto aa
ab:
	m.StepsLeft = b - 1
	dW = Fn9464(m, N, ap, O)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		u = f
		v = F
		w = ap
		x = d
		y = N
		z = O
		A = 3
		goto b
	}
	aq = dW
	goto ac
ad:
	if aq == 0 {
		G = F
		ar = aq
		as = N
		at = O
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = dZ
	goto ae
af:
	bA = G
	goto ag
ah:
	bB = f
	goto ai
aj:
	bC = *(*int32)(unsafe.Add(a, uint32(P+16)))
	aL = 0
	aM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if aM <= aL {
		aQ = aL
		goto p
	}
	if 174 < uint32(d) {
		goto a2
	}
	av = d
a3:
	bD = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	bE = 2
	bF = bD + aM<<(uint(bE)%32)
	bG = 1
	bH = aM - bG
	aN = av & bH
	bI = *(*int32)(unsafe.Add(a, uint32(bF+aN<<(uint(bE)%32))))
	if av != int32(uint32(bI)>>(uint(bG)%32)) {
		goto a4
	}
	bN = aN
a5:
	d2 = *(*int32)(unsafe.Add(a, uint32(bD+bN<<2)))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = d2
	aQ = 1
p:
	if aQ == 0 {
		S = P
		T = au
		U = o
		V = d
		W = p
		X = q
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bO = base.B2i32(aw == 0)
	if aw == 0 {
		S = aw
		T = bO
		U = o
		V = d
		W = p
		X = q
		goto c
	}
	r = aw
	ax = bO
	goto ak
a2:
	av = int32(uint32(d) >> 4)
	goto a3
a4:
	bJ = aN
	aO = 1
	bK = bI
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bK&1 == 0 {
		aQ = aL
		goto p
	}
	bL = 1
	aP = (bJ + aO) & bH
	bM = *(*int32)(unsafe.Add(a, uint32(bF+aP<<2)))
	if av != int32(uint32(bM)>>(uint(bL)%32)) {
		bJ = aP
		aO = aO + bL
		bK = bM
		goto a6
	}
	bN = aP
	goto a5
al:
	bP = 0
	m.StepsLeft = b - 1
	d4 = Fn10978(m, c, d, bP, bP)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		u = r
		v = ax
		w = o
		x = d
		y = p
		z = q
		A = 4
		goto b
	}
	Q = d4
	goto am
an:
	if Q == 0 {
		aR = ax
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if R == 0 {
		aR = R
		goto q
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if d7&15 != 7 {
		bQ = R
		aS = Q
		goto a7
	}
	aR = R
q:
	bQ = aR
	aS = 0
a7:
	if r == aS {
		S = r
		T = bQ
		U = o
		V = aS
		W = p
		X = q
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(H+4)))
	d9 = *(*int32)(unsafe.Add(a, uint32(r+16)))
	ay = d9
	az = d8
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn11022(m, r, ay, az)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		u = r
		v = ay
		w = o
		x = az
		y = p
		z = q
		A = 5
		goto b
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4422(m, c, 5048, H)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		u = S
		v = T
		w = U
		x = V
		y = W
		z = X
		A = 6
		goto b
	}
	goto i
as:
	m.G0 = h + 16
	goto at
}
func Fn11296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ct, cu, cv, cw, cx, n, cy, cz, cA, cB, cC, cD, cE, cF, aQ int32
	var am, O, k, aR, aS, aT, r, cG, cH, cI, cJ, cK, cL, cM, t, cN int32
	var cO, aU, aV, aW, cP, aX, an, c, e, h, cQ, aY, ao, cR, cS, cT int32
	var cU, u, d, j, cV, aZ, cW, a0, cX, cY, cZ, ap, aq, a1, a2, c0 int32
	var c1, c2, c3, ar, a3, a4, c4, c5, a5, c6, x, c7, c8, a6, as, c9 int32
	var da, db, dc, dd, a7, de, df, a8, a9, dg, dh, di, dj, dk, dl, dm int32
	var ba, dn, do, bb, dp, P, Q, dq, dr, bc, R, ds, bd, dt, du, be int32
	var at, dv, dw, dx, dy, dz, dA, dB, bf, dC, dD, dE, bg, dF, l, dG int32
	var dH, bh, au, av, aw, dI, dJ, bi, dK, bj, ax, S, T, dL, bk, dM int32
	var ay, U, az, dN, dO, dP, dQ, dR, dS, dT, dU, V, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, bl, d3, d4, bm, d5, d6, d7, d8, d9, ea, bn, eb int32
	var ec, ed, ee, ef, bo, eg, bp, aA, aB, y, eh, ei, bq, br, v, bs int32
	var ej, aC, bt, ek, aD, aE, bu, bv, el, W, z, X, o, em, Y, en int32
	var eo, ep, aF, eq, er, bw, bx, aG, es, Z, A, w, by, aa, B, ab int32
	var bz, et, bA, bB, C, bC, bD, bE, eu, bF, bG, ev, bH, bI, i, ac int32
	var bJ, ew, bK, bL, D, ad, p, aH, ae, ex, bM, ey, aI, ez, aJ, eA int32
	var eB, eC, eD, eE, eF, bN, bO, af, eG, bP, bQ, bR, eH, ag, bS, eI int32
	var E, bT, bU, F, bV, bW, bX, eJ, bY, bZ, b0, b1, b2, aK, eK, b3 int32
	var b4, b5, b6, b7, eL, eM, eN, b8, b9, aL, eO, ca, cb, cc, cd, ce int32
	var eP, eQ, eR, f, cf, eS, eT, G, cg, ah, ch, ci, eU, eV, eW, H int32
	var cj, ai, ck, aM, aj, aN, aO, eX, eY, eZ, e0, e1, e2, cl, e3, e4 int32
	var ak, aP, e5, e6, e7, e8, e9, fa, fb, fc, cm, fd, fe, cn, ff, fg int32
	var fh, fi, fj, fk, fl, co, fm, fn, fo, cp, fp, cq, g, fq, I, J int32
	var K, L, N, fr, fs, ft, fu, fv, fw, q, fx, fy, fz int32
	var cr, fA, al, cs, fB int64
	s = 0
	ct = m.G1
	if ct == 2 {
		goto u
	}
	aQ = l0
	am = l1
	O = l2
	k = s
	aR = s
	aS = s
	aT = s
	r = s
v:
	cG = m.G1
	if cG == 2 {
		goto w
	}
	t = s
x:
	cN = m.G1
	if cN == 0 {
		goto y
	}
	an = aQ
	c = am
	e = aR
	h = aT
z:
	cQ = m.G1
	if cQ == 0 {
		goto A
	}
	u = an
	d = O
	j = aS
B:
	cV = m.G1
	if cV == 0 {
		goto C
	}
	x = u
D:
	c7 = m.G1
	if c7|x == 0 {
		ax = x
		S = k
		T = c + 16
		goto h
	}
	c8 = m.G1
	a6 = 0
	if base.B2i32(c8 == a6)|base.B2i32(t == a6) != 0 {
		goto E
	}
	l = x
F:
	dG = m.G1
	if dG == 0 {
		goto G
	}
	aw = k
H:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(t == 1) != 0 {
		goto I
	}
	bj = c
J:
	ax = l
	S = aw
	T = bj
h:
	dL = m.G1
	if dL == 0 {
		goto K
	}
	ay = ax
	U = T
	az = S
L:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(t == 2) != 0 {
		goto M
	}
	bp = U
N:
	aA = ay
	aB = az
	y = bp
i:
	eh = m.G1
	if eh == 0 {
		goto O
	}
	bq = aA
P:
	br = bq
	v = y
	bs = aB
Q:
	ej = m.G1
	if ej == 0 {
		goto R
	}
	W = br
	z = v
	X = bs
	o = r
S:
	em = m.G1
	if em == 0 {
		goto T
	}
	Y = W
U:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(t == 3) != 0 {
		goto V
	}
	aF = z
W:
	eq = m.G1
	if eq == 0 {
		goto X
	}
	bx = Y
	aG = aF
Y:
	es = m.G1
	if es == 0 {
		goto Z
	}
	aM = bx
	aj = aG
	aN = X
	aO = o
j:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(t == 4) != 0 {
		goto aa
	}
	cq = h
ab:
	g = cq
b:
	fq = m.G1
	if fq == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 32
	cx = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	cz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(n)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aQ = cy
	am = cF
	O = cz
	k = cA
	aR = cB
	aS = cC
	aT = cD
	r = cE
	goto v
c:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = N
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = L
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 32
	m.StepsLeft = b
	return 0
w:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	t = cM
	goto x
y:
	cO = m.G0
	aU = cO - 16
	m.G0 = aU
	aV = 4
	aW = am + aV
	cP = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cP - aV
	aX = *(*int32)(unsafe.Add(a, uint32(O+12)))
	an = base.B2i32(aX == 0)
	c = aX
	e = aU
	h = 2
	goto z
A:
	if an != 0 {
		g = h
		goto b
	}
	if c&3 != 0 {
		g = h
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O+4)))
	ao = 8
	cR = *(*int32)(unsafe.Add(a, uint32(aY+ao)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+ao)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+ao)))
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	u = cU&31 - 1
	d = aY
	j = cT
	goto B
C:
	switch u {
	case 0:
		goto ad
	case 1, 2:
	default:
		ay = u
		U = c
		az = k
		goto L
	}
	cr = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if cr == 0 {
		goto ae
	}
	c3 = m.G0
	ar = c3 - 16
	m.G0 = ar
	a3 = *(*int32)(unsafe.Add(a, _consts[42]))
	if a3 == 0 {
		goto af
	}
	a5 = a3
ag:
	fA = *(*int64)(unsafe.Add(a, uint32(a5+8)))
	m.G0 = ar + 16
	if base.B2i32(cr == fA) == 0 {
		aM = u
		aj = c
		aN = k
		aO = r
		goto j
	}
k:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	x = base.B2i32(c6&64 == 0)
	goto D
ad:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	cW = base.B2i32(aZ&96 == 0)
	if aZ&96 == 0 {
		br = cW
		v = c
		bs = k
		goto Q
	}
	a0 = c + 12
	cX = *(*int32)(unsafe.Add(a, uint32(a0)))
	aA = a0
	aB = k
	y = cX
	goto i
ae:
	cY = *(*int32)(unsafe.Add(a, _consts[42]))
	if cY != 0 {
		goto k
	}
	cZ = m.G0
	ap = 16
	aq = cZ - ap
	m.G0 = aq
	m.StepsLeft = b - 1
	a1 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	c0 = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	c1 = *(*int32)(unsafe.Add(a, uint32(a2+ap)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+32)))
	m.G0 = aq + ap
	if c2 == c0 {
		goto k
	}
	aM = u
	aj = c
	aN = k
	aO = r
	goto j
af:
	m.StepsLeft = b - 1
	a4 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a4
	c4 = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+12)))
	a5 = c5
	goto ag
E:
	as = 0
	c9 = m.G1
	if c9 == 2 {
		goto ah
	}
	a8 = as
	a9 = as
ai:
	dg = m.G1
	if dg == 2 {
		goto aj
	}
	ba = as
ak:
	dn = m.G1
	if dn == 0 {
		goto al
	}
	P = a8
	Q = a9
am:
	dq = m.G1
	if dq == 0 {
		goto an
	}
	R = P
ao:
	ds = m.G1
	bd = 0
	if base.B2i32(ds == bd)|base.B2i32(ba == bd) != 0 {
		goto ap
	}
	be = R
aq:
	at = be
l:
	dv = m.G1
	if dv == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dF = m.G1
	if dF == 1 {
		I = x
		J = c
		K = k
		L = r
		N = 0
		goto c
	}
	l = bg
	goto F
ah:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(a7)))
	df = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = de
	a9 = df
	goto ai
as:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = R
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = Q
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 8
	bg = 0
	goto m
aj:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	ba = dm
	goto ak
al:
	do = m.G0
	bb = do - 16
	m.G0 = bb
	dp = *(*int32)(unsafe.Add(a, _consts[37]))
	P = dp
	Q = bb
	goto am
an:
	if P == 0 {
		goto at
	}
	dr = *(*int32)(unsafe.Add(a, _consts[38]))
	if dr == 0 {
		at = P
		goto l
	}
	m.StepsLeft = b - 1
	bc = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bc
	R = bc
	goto ao
at:
	at = 28502544
	goto l
ap:
	m.StepsLeft = b - 1
	dt = Fn11228(m, R)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto as
	}
	be = dt
	goto aq
ar:
	m.G0 = Q + 16
	bg = at
	goto m
G:
	dH = base.B2i32(l == 0)
	if l == 0 {
		av = dH
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l+72))))
	if bh != 0 {
		av = bh
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l+73))))
	if au != 0 {
		av = au
		goto d
	}
	ax = l
	S = au
	T = c + 16
	goto h
d:
	aw = av
	goto H
I:
	m.StepsLeft = b - 1
	dJ = Fn10900(m, c, l)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dK = m.G1
	if dK == bi {
		I = l
		J = c
		K = aw
		L = r
		N = bi
		goto c
	}
	bj = dJ
	goto J
K:
	bk = T + 8
	dM = *(*int32)(unsafe.Add(a, uint32(bk)))
	aA = bk
	aB = S
	y = dM
	goto i
M:
	dO = m.G1
	if dO == 2 {
		goto au
	}
	V = U
av:
	dV = m.G1
	dW = m.G1
	if dW == 2 {
		goto aw
	}
	bl = 0
ax:
	if base.B2i32(dV == 0)|base.B2i32(bl == 0) != 0 {
		goto ay
	}
	bm = V
az:
	d5 = m.G1
	if d5 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eg = m.G1
	if eg == 1 {
		I = ay
		J = U
		K = az
		L = r
		N = 2
		goto c
	}
	bp = bo
	goto N
au:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	V = dU
	goto av
aB:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + bn
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = V
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + bn
	bo = 0
	goto n
aw:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bl = d2
	goto ax
ay:
	m.StepsLeft = b - 1
	d3 = Fn10710(m, V)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto aB
	}
	bm = d3
	goto az
aA:
	bo = bm
	goto n
O:
	ei = base.B2i32(y == 0)
	if y == 0 {
		g = h
		goto b
	}
	bq = ei
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 10
	if v&3 != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if aC&31 != 26 {
		goto e
	}
	if aC&127002 == 53274 {
		goto e
	}
	if aC&131072 != 0 {
		goto aC
	}
	bt = 1610612736
aD:
	aD = bt
aE:
	al = *(*int64)(unsafe.Add(a, uint32(d+16)))
	*(*uint32)(unsafe.Add(a, uint32(e)+4)) = uint32(al)
	aE = base.I32_wrap_i64(int64(uint64(al)>>32)) & 524287
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aE
	bu = v + 12
	bv = aD & -2079850497
	if aE == bv {
		goto aF
	}
	W = base.B2i32(aD&67108864 == 0)
	z = bu
	X = aE
	o = bv
	goto S
e:
	ek = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aD = ek
	goto aE
aC:
	bt = 1879048193
	goto aD
aF:
	cs = 255
	if al&cs == cs {
		g = h
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(bu+base.I32_wrap_i64(al)&255<<2)))
	g = el
	goto b
T:
	if W != 0 {
		bx = W
		aG = z
		goto Y
	}
	Y = e + 12
	goto U
V:
	m.StepsLeft = b - 1
	eo = Fn9464(m, z, j, Y)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		I = Y
		J = z
		K = X
		L = o
		N = 3
		goto c
	}
	aF = eo
	goto W
X:
	er = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aF != 0 {
		goto aG
	}
	bw = 2
aH:
	g = bw
	goto b
aG:
	bw = er
	goto aH
Z:
	Z = e + 4
	A = e + 8
	w = 0
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if by == 524287 {
		goto aI
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bH = 524287
	bI = 20
	i = *(*int32)(unsafe.Add(a, _consts[70]))
	ac = i + o&bH*bI
	bJ = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if bJ != 0 {
		goto aJ
	}
	bL = 2147483647
aK:
	if 174 < uint32(j) {
		goto aL
	}
	D = j
aM:
	ad = by&bH*bI + i
	p = ac
	aH = bL
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	if uint32(ev&255) < uint32(ae) {
		goto aO
	}
	af = p
aP:
	eG = *(*int32)(unsafe.Add(a, uint32(af+8)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	if bJ != 0 {
		goto aQ
	}
	bP = af
aR:
	if eG != 0 {
		goto aS
	}
	bQ = bP
aT:
	bR = 20
	eH = base.I32_div_s(bQ-i, bR)
	ag = i + eH&524287*bR
	bS = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if bS == 0 {
		goto o
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ag+16))))
	if uint32(eI) < 10 {
		goto o
	}
	E = 0
	bT = *(*int32)(unsafe.Add(a, _consts[80]))
	bU = bT + bS<<4 - 16
	if bU == E {
		f = E
		goto a
	}
	F = bU
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if D != bV {
		goto aV
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F+4)))
	b6 = i + eJ&524287*20
aW:
	b7 = 20
	eL = base.I32_div_s(b6-i, b7)
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(i+eL&524287*b7+16))))
	eN = eM - 1
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(eN)
f:
	f = 1
a:
	if f != 0 {
		goto aX
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if eV&64 != 0 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(d+16))) = base.I64_extend_i32_u(o)<<32 | 255
	eW = *(*int32)(unsafe.Add(a, uint32(d)))
	H = eW
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = H | 262144
	if cj == H {
		g = h
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if H == ai {
		goto a0
	}
	ck = ai
a1:
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ai != H {
		H = ai
		goto aZ
	}
	g = h
	goto b
p:
	ce = 20
	eP = base.I32_div_s(cd-B, ce)
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(B+eP&524287*ce+16))))
	eR = eQ - 1
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(eR)
	goto f
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if b8 == 524287 {
		f = w
		goto a
	}
	b9 = b8
	aL = ab
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if eO == aa {
		cd = aL
		goto p
	}
	ca = 524287
	cb = B + b9&ca*20
	cc = *(*int32)(unsafe.Add(a, uint32(cb+12)))
	if cc != ca {
		b9 = cc
		aL = cb
		goto a2
	}
	f = w
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	if 174 < uint32(j) {
		goto a3
	}
	aa = j
a4:
	B = *(*int32)(unsafe.Add(a, _consts[70]))
	ab = B + o&524287*20
	bz = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if bz == 0 {
		goto q
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ab+16))))
	if uint32(et) < 10 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, _consts[80]))
	bB = bA + bz<<4 - 16
	if bB == 0 {
		f = w
		goto a
	}
	C = bB
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if aa != bC {
		goto a6
	}
	eu = *(*int32)(unsafe.Add(a, uint32(C+4)))
	cd = B + eu&524287*20
	goto p
a3:
	aa = int32(uint32(j) >> 4)
	goto a4
a7:
	f = w
	goto a
r:
	bG = bA + bF<<4 - 16
	if bG != 0 {
		C = bG
		goto a5
	}
	goto a7
a6:
	if uint32(aa) < uint32(bC) {
		goto a8
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if bE != 0 {
		bF = bE
		goto r
	}
	f = w
	goto a
a8:
	bD = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if bD == 0 {
		f = w
		goto a
	}
	bF = bD
	goto r
aJ:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	if 9 < uint32(ew) {
		goto a9
	}
	bK = 2147483647
ba:
	bL = bK
	goto aK
a9:
	bK = 2
	goto ba
aL:
	D = int32(uint32(j) >> 4)
	goto aM
aO:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if uint32(ae) < uint32(ex) {
		goto bb
	}
	aJ = ad
bc:
	if aJ == p {
		goto bd
	}
	eB = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if D == eB {
		goto be
	}
	eF = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bN = i + eF&524287*20
	bO = 1
	if bO < aH {
		ad = aJ
		p = bN
		aH = aH - bO
		goto aN
	}
	af = bN
	goto aP
bb:
	bM = ad
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bM+12)))
	aI = i + ey&524287*20
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aI+16))))
	if uint32(ae) < uint32(ez) {
		bM = aI
		goto bf
	}
	aJ = aI
	goto bc
bd:
	eA = base.I32_div_s(p-i, int32(20))
	*(*int32)(unsafe.Add(a, uint32(A))) = eA
	goto f
be:
	eC = ae - 1
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(eC)
	eD = *(*int32)(unsafe.Add(a, _consts[70]))
	eE = base.I32_div_s(p-eD, int32(20))
	*(*int32)(unsafe.Add(a, uint32(A))) = eE
	goto f
o:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if b1 == 524287 {
		f = b0
		goto a
	}
	b2 = b1
	aK = ag
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if eK == D {
		b6 = aK
		goto aW
	}
	b3 = 524287
	b4 = i + b2&b3*20
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	if b5 != b3 {
		b2 = b5
		aK = b4
		goto bg
	}
	f = b0
	goto a
aQ:
	bP = ac
	goto aR
aS:
	bQ = af
	goto aT
bh:
	f = E
	goto a
s:
	bZ = bT + bY<<4 - 16
	if bZ != 0 {
		F = bZ
		goto aU
	}
	goto bh
aV:
	if uint32(D) < uint32(bV) {
		goto bi
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if bX != 0 {
		bY = bX
		goto s
	}
	f = E
	goto a
bi:
	bW = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if bW == 0 {
		f = E
		goto a
	}
	bY = bW
	goto s
aX:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X == cf {
		goto g
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if eS&64 != 0 {
		goto bj
	}
	fB = int64(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*int64)(unsafe.Add(a, uint32(d+16))) = fB | base.I64_extend_i32_u(cf)<<32
	eT = *(*int32)(unsafe.Add(a, uint32(d)))
	G = eT
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = G | 262144
	if cg == G {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah == G {
		goto bl
	}
	ch = ah
bm:
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if G != ah {
		G = ah
		goto bk
	}
g:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ci == 255 {
		g = h
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aG+ci<<2)))
	g = eU
	goto b
bj:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = -1
	goto g
bl:
	ch = cg
	goto bm
aY:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = -1
	g = h
	goto b
a0:
	ck = cj
	goto a1
aa:
	eY = m.G1
	if eY == 2 {
		goto bn
	}
	ak = aj
	aP = j
bo:
	e5 = m.G1
	e6 = m.G1
	if e6 == 2 {
		goto bp
	}
	cm = 0
bq:
	if base.B2i32(e5 == 0)|base.B2i32(cm == 0) != 0 {
		goto br
	}
	cn = ak
bs:
	ff = m.G1
	if ff == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fp = m.G1
	if fp == 1 {
		I = aM
		J = aj
		K = aN
		L = aO
		N = 4
		goto c
	}
	cq = cp
	goto ab
bn:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 8
	e2 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cl)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	ak = e3
	aP = e4
	goto bo
bu:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = 0
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ak
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = aP
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 8
	cp = 0
	goto t
bp:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	cm = fc
	goto bq
br:
	m.StepsLeft = b - 1
	fd = Fn10723(m, ak, aP, 2)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bu
	}
	cn = fd
	goto bs
bt:
	cp = cn
	goto t
ac:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
}
func Fn11449(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, cF, cG, cH, cI, cJ, A, cK, cL, cM, cN, cO, cP, cQ, cR, c int32
	var aT, d, bs, bt, B, aU, G, cS, cT, cU, cV, cW, cX, cY, h, cZ int32
	var bu, Z, aa, J, i, c0, bv, c1, c2, f, c3, ab, c4, c5, aV, c6 int32
	var bw, aW, c7, aX, c8, c9, da, db, dc, bx, dd, de, by, bz, df, dg int32
	var dh, di, dj, dk, dl, bA, dm, dn, bB, do, ac, ad, dp, dq, bC, ae int32
	var dr, bD, ds, dt, bE, aY, du, dv, dw, dx, dy, dz, dA, bF, dB, dC int32
	var dD, bG, bH, dE, z, dF, dG, dH, dI, bI, K, af, dJ, ag, dK, dL int32
	var ah, P, Q, dM, dN, dO, ai, dP, bJ, dQ, bK, bL, L, aj, ak, al int32
	var dR, bM, bN, bO, bP, C, t, aZ, am, dS, dT, an, e, dU, bQ, dV int32
	var dW, H, dX, dY, dZ, ao, ap, d0, d1, d2, R, d3, bR, bS, g, bT int32
	var d4, S, d5, aq, a0, T, a1, d6, bU, d7, U, ar, d8, bV, d9, ea int32
	var eb, bW, as, D, ec, ed, at, ee, au, ef, V, eg, eh, ei, ej, ek int32
	var av, el, em, en, eo, aw, bX, bY, bZ, ep, eq, er, es, et, eu, ev int32
	var b0, ew, ex, a2, b1, b2, b3, b4, b5, ey, ax, ez, b6, ay, b7, az int32
	var eA, b8, eB, b9, ca, cb, cc, cd, eC, a3, a4, eD, ce, a5, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, aA, eM, eN, eO, eP, cf, eQ, eR, a6, eS int32
	var cg, a7, eT, a8, aB, eU, ch, ci, cj, W, X, Y, eV, eW, eX, ck int32
	var cl, E, eY, cm, eZ, e0, a9, e1, cn, e2, ba, aC, bb, e3, e4, aD int32
	var aE, aF, aG, aH, e5, aI, co, bc, bd, be, bf, e6, e7, aJ, e8, bg int32
	var e9, fa, fb, fc, fd, aK, fe, ff, fg, fh, N, bh, cp, cq, fi, fj int32
	var fk, fl, fm, fn, fo, bi, fp, fq, cr, cs, aL, bj, fr, ct, fs, ft int32
	var bk, fu, cu, fv, fw, cv, cw, fx, fy, fz, fA, fB, fC, aM, fD, fE int32
	var fF, fG, fH, j, u, v, w, x, y, fI, bl, fJ, fK, fL, fM, fN int32
	var aN, fO, fP, fQ, fR, O, aO, bm, cx, fS, fT, fU, fV, fW, fX, fY int32
	var bn, fZ, bo, f0, aP, aQ, cy, f1, cz, f2, aR, bp, f3, cA, f4, f5 int32
	var bq, f6, f7, br, f8, cB, f9, ga, cC, cD, cE, gb, gc, gd, ge, gf int32
	var gg, aS, gh, gi, gj, gk, gl, k, l, n, o, p, q, r, s, gm int32
	var gn, gp, gq, gr, gs, F, gt, gu, gv int32
	I = 0
	cF = m.G1
	if cF == 2 {
		goto s
	}
	c = l0
	aT = l1
	d = l2
	bs = I
	bt = I
	B = I
	aU = I
	G = I
t:
	cS = m.G1
	if cS == 2 {
		goto u
	}
	h = I
v:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	aa = aT
	J = bs
	i = bt
x:
	c0 = m.G1
	bv = 0
	if base.B2i32(c0 == bv)|base.B2i32(h == bv) != 0 {
		goto y
	}
	f = aU
z:
	c3 = m.G1
	if c3 != 0 {
		goto A
	}
	ab = base.B2i32(f == 0)
B:
	c4 = m.G1
	if c4 == 0 {
		goto C
	}
	aV = ab
D:
	c6 = m.G1
	if c6 == 0 {
		goto E
	}
	aW = aV
F:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
	z = J
H:
	dF = m.G1
	if dF == 0 {
		goto I
	}
	K = aW
	af = G
J:
	dJ = m.G1
	if dJ == 0 {
		goto K
	}
	ah = z
	P = B
	Q = af
L:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
	ai = ah
N:
	dP = m.G1
	if dP == 0 {
		goto O
	}
	bK = K
	bL = ai
P:
	L = bK
	aj = bL
	ak = P
	al = Q
c:
	dR = m.G1
	if dR != 0 {
		goto Q
	}
	bM = c + 16
	if L != 0 {
		goto R
	}
	bN = bM
S:
	bO = bM
	bP = bN
T:
	C = bO
	t = ak
	aZ = al
	am = bP
f:
	dS = m.G1
	if dS == 0 {
		goto U
	}
	an = am
	e = aZ
V:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 3) != 0 {
		goto W
	}
	H = an
X:
	dX = m.G1
	if dX == 0 {
		goto Y
	}
	ao = H
	ap = C
Z:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 4) != 0 {
		goto aa
	}
	R = ao
ab:
	d3 = m.G1
	if d3 == 0 {
		goto ac
	}
	bS = ap
ad:
	g = R
	bT = bS
ae:
	d4 = m.G1
	if d4 == 0 {
		goto af
	}
	U = bT
	ar = t
ag:
	d8 = m.G1
	if U != 0 {
		goto ah
	}
	bV = 1
ai:
	if bV == 0 {
		aD = c
		aE = g
		aF = d
		aG = U
		aH = ar
		goto d
	}
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 5) != 0 {
		goto aj
	}
ak:
	eb = m.G1
	if eb == 0 {
		goto al
	}
	as = U
	D = ar
am:
	ec = m.G1
	if ec == 0 {
		goto an
	}
	at = as
ao:
	ee = m.G1
	if ee == 0 {
		goto ap
	}
	au = at
aq:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 6) != 0 {
		goto ar
	}
as:
	cf = au
at:
	eQ = m.G1
	if eQ == 0 {
		goto au
	}
	W = g
	X = d
	Y = cf
av:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(h == 7) != 0 {
		goto aw
	}
ax:
	eX = m.G1
	if eX == 0 {
		goto ay
	}
	ba = W
	aC = X
	bb = Y
az:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(h == 8) != 0 {
		goto aA
	}
aB:
	aD = c
	aE = ba
	aF = aC
	aG = bb
	aH = D
d:
	e5 = m.G1
	if e5 == 0 {
		goto aC
	}
	aI = aD
	co = aE
	bc = aF
	bd = aG
	be = aH
	bf = e
aD:
	e6 = m.G1
	if e6 == 0 {
		goto aE
	}
	aJ = co
aF:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(h == 9) != 0 {
		goto aG
	}
aH:
	fH = m.G1
	if fH == 0 {
		goto aI
	}
	j = aI
	u = aJ
	v = bc
	w = bd
	x = be
	y = bf
b:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(h == 10) != 0 {
		goto aJ
	}
aK:
	gl = m.G1
	if gl == 0 {
		goto aL
	}
	m.StepsLeft = b
	return
s:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 32
	cJ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	cL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(A)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = cK
	aT = cR
	d = cL
	bs = cM
	bt = cN
	B = cO
	aU = cP
	G = cQ
	goto t
a:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = s
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = r
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 32
	m.StepsLeft = b
	return
u:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	h = cY
	goto v
w:
	bu = m.G0
	Z = bu - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aT
	aa = Z + 4
	J = bu
	i = Z
	goto x
y:
	m.StepsLeft = b - 1
	c1 = Fn10050(m, aa)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		k = c
		l = aa
		n = d
		o = J
		p = B
		q = aU
		r = G
		s = 0
		goto a
	}
	f = c1
	goto z
A:
	ab = aa
	goto B
C:
	if ab != 0 {
		aI = c
		co = ab
		bc = d
		bd = J
		be = B
		bf = G
		goto aD
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aV = base.B2i32(c5&1 == 0)
	goto D
E:
	if aV == 0 {
		goto aM
	}
aN:
	C = J
	t = B
	aZ = G
	am = c + 16
	goto f
aO:
	aW = bw
	goto F
aM:
	bw = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if bw != 0 {
		goto aO
	}
	goto aN
G:
	aX = 0
	c8 = m.G1
	if c8 == 2 {
		goto aP
	}
	by = aX
	bz = aX
aQ:
	df = m.G1
	if df == 2 {
		goto aR
	}
	bA = aX
aS:
	dm = m.G1
	if dm == 0 {
		goto aT
	}
	ac = by
	ad = bz
aU:
	dp = m.G1
	if dp == 0 {
		goto aV
	}
	ae = ac
aW:
	dr = m.G1
	bD = 0
	if base.B2i32(dr == bD)|base.B2i32(bA == bD) != 0 {
		goto aX
	}
	bE = ae
aY:
	aY = bE
g:
	du = m.G1
	if du == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bH = 1
	dE = m.G1
	if dE == bH {
		k = c
		l = aW
		n = d
		o = J
		p = B
		q = f
		r = G
		s = bH
		goto a
	}
	z = bG
	goto H
aP:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 8
	dc = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(bx)))
	de = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = dd
	bz = de
	goto aQ
a0:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ae
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = ad
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 8
	bG = 0
	goto h
aR:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bA = dl
	goto aS
aT:
	dn = m.G0
	bB = dn - 16
	m.G0 = bB
	do = *(*int32)(unsafe.Add(a, _consts[37]))
	ac = do
	ad = bB
	goto aU
aV:
	if ac == 0 {
		goto a1
	}
	dq = *(*int32)(unsafe.Add(a, _consts[38]))
	if dq == 0 {
		aY = ac
		goto g
	}
	m.StepsLeft = b - 1
	bC = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bC
	ae = bC
	goto aW
a1:
	aY = 28502544
	goto g
aX:
	m.StepsLeft = b - 1
	ds = Fn11228(m, ae)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto a0
	}
	bE = ds
	goto aY
aZ:
	m.G0 = ad + 16
	bG = aY
	goto h
I:
	if z == 0 {
		goto i
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if dG != 0 {
		goto i
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	if dH == 0 {
		C = z
		t = B
		aZ = G
		am = c + 16
		goto f
	}
i:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bI = 0
	K = bI
	af = base.B2i32(dI&1 == bI)
	goto J
K:
	if af != 0 {
		L = K
		aj = z
		ak = B
		al = af
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+96)))
	dK = base.B2i32(ag == 0)
	if ag == 0 {
		L = K
		aj = z
		ak = dK
		al = ag
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	ah = dL
	P = i + 12
	Q = ag
	goto L
M:
	m.StepsLeft = b - 1
	dN = Fn9464(m, Q, ah, P)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		k = c
		l = K
		n = d
		o = ah
		p = P
		q = f
		r = Q
		s = 2
		goto a
	}
	ai = dN
	goto N
O:
	bJ = base.B2i32(ai == 0)
	if ai == 0 {
		L = K
		aj = bJ
		ak = P
		al = Q
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bK = dQ
	bL = bJ
	goto P
Q:
	bO = aj
	bP = L
	goto T
R:
	bN = L
	goto S
U:
	dT = *(*int32)(unsafe.Add(a, uint32(am+44)))
	an = i + 12
	e = dT
	goto V
W:
	bQ = 1
	m.StepsLeft = b - 1
	dV = Fn10978(m, e, f, an, bQ)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == bQ {
		k = c
		l = an
		n = d
		o = C
		p = t
		q = f
		r = e
		s = 3
		goto a
	}
	H = dV
	goto X
Y:
	if H != 0 {
		g = H
		bT = C
		goto ae
	}
	if c == 0 {
		j = c
		u = H
		v = d
		w = C
		x = t
		y = e
		goto b
	}
	if c&3 != 0 {
		j = c
		u = H
		v = d
		w = C
		x = t
		y = e
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if dY&31 != 3 {
		j = c
		u = H
		v = d
		w = C
		x = t
		y = e
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[73]))
	ao = dZ
	ap = i + 12
	goto Z
aa:
	m.StepsLeft = b - 1
	d1 = Fn10978(m, ao, f, ap, 0)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		k = c
		l = ao
		n = d
		o = ap
		p = t
		q = f
		r = e
		s = 4
		goto a
	}
	R = d1
	goto ab
ac:
	bR = base.B2i32(R == 0)
	if R == 0 {
		j = c
		u = R
		v = d
		w = bR
		x = t
		y = e
		goto b
	}
	bS = bR
	goto ad
af:
	S = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if S == 0 {
		j = c
		u = g
		v = d
		w = S
		x = t
		y = e
		goto b
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aq = d5&15 - 7
	switch aq {
	case 0:
		j = c
		u = g
		v = d
		w = S
		x = aq
		y = e
		goto b
	default:
		bU = aq
	case 4:
		goto a2
	}
a3:
	d7 = *(*int32)(unsafe.Add(a, uint32(g)))
	U = base.B2i32(int32(uint32(d7)>>18)&3 == d)
	ar = bU
	goto ag
a2:
	a0 = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if a0 == 0 {
		j = c
		u = g
		v = d
		w = a0
		x = aq
		y = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	a1 = base.B2i32(T == 0)
	if T == 0 {
		j = c
		u = g
		v = d
		w = T
		x = a1
		y = e
		goto b
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if d6&15 == 7 {
		j = c
		u = g
		v = d
		w = T
		x = a1
		y = e
		goto b
	}
	bU = a1
	goto a3
ah:
	bV = d8
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn11022(m, g, c, 0)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		k = c
		l = g
		n = d
		o = U
		p = ar
		q = f
		r = e
		s = 5
		goto a
	}
	goto ak
al:
	bW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	as = bW
	D = base.B2i32(bW == c)
	goto am
an:
	if base.B2i32(D == 0)&base.B2i32(as != e) != 0 {
		ba = g
		aC = d
		bb = as
		goto az
	}
	ed = *(*int32)(unsafe.Add(a, _consts[42]))
	at = ed
	goto ao
ap:
	if at != 0 {
		cf = at
		goto at
	}
	au = i + 8
	goto aq
ar:
	V = 0
	eg = m.G1
	if eg == 2 {
		goto a4
	}
	aw = au
	bX = V
	bY = V
	bZ = V
a5:
	ep = m.G1
	if ep == 2 {
		goto a6
	}
	b0 = V
a7:
	ew = m.G1
	if ew == 0 {
		goto a8
	}
	b6 = V
	ay = bX
	b7 = bY
	az = bZ
a9:
	eA = m.G1
	if eA == 0 {
		goto ba
	}
	a4 = b7
bb:
	eD = m.G1
	ce = 0
	if base.B2i32(eD == ce)|base.B2i32(b0 == ce) != 0 {
		goto bc
	}
j:
	eF = m.G1
	if eF == 0 {
		goto bd
	}
k:
	eP = m.G1
	if eP == 1 {
		k = c
		l = g
		n = d
		o = au
		p = D
		q = f
		r = e
		s = 6
		goto a
	}
	goto as
a4:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 16
	ek = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(av)))
	em = *(*int32)(unsafe.Add(a, uint32(av)+4))
	en = *(*int32)(unsafe.Add(a, uint32(av)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = el
	bX = eo
	bY = em
	bZ = en
	goto a5
be:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = a5
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aw
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = ay
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 16
	goto k
a6:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	b0 = ev
	goto a7
a8:
	ex = m.G0
	a2 = ex - 16
	m.G0 = a2
	b1 = *(*int32)(unsafe.Add(a, _consts[48]))
	b2 = *(*int32)(unsafe.Add(a, _consts[42]))
	if b2 != 0 {
		ax = b2
		goto l
	}
	m.StepsLeft = b - 1
	b3 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = b3
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(b3+28)))
	if b5 == b4 {
		ax = b4
		goto l
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	ax = ey
l:
	ez = *(*int32)(unsafe.Add(a, uint32(b1+44)))
	b6 = base.B2i32(ax != ez)
	ay = a2
	b7 = ax
	az = b1
	goto a9
ba:
	if b6 == 0 {
		goto bf
	}
	ca = *(*int32)(unsafe.Add(a, _consts[42]))
	if ca != 0 {
		a3 = ca
		goto m
	}
	m.StepsLeft = b - 1
	cb = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cb
	cc = 0
	cd = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	if cd == cc {
		a3 = cc
		goto m
	}
	eC = *(*int32)(unsafe.Add(a, uint32(cd+12)))
	a3 = eC
m:
	a4 = a3
	goto bb
bf:
	b8 = az + 48
	eB = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = eB + 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	*(*int32)(unsafe.Add(a, uint32(aw))) = b9
	goto j
bc:
	a5 = 0
	m.StepsLeft = b - 1
	Fn11518(m, a4, az, a5, a5, aw)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto be
	}
	goto j
bd:
	m.G0 = ay + 16
	goto k
au:
	eR = *(*int32)(unsafe.Add(a, _consts[42]))
	if eR != 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[48]))
	eS = *(*int32)(unsafe.Add(a, uint32(a6+184)))
	cg = *(*int32)(unsafe.Add(a, uint32(a6+44)))
	if eS == cg {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10131(m, a6, cg)
	a = m.M
	b = m.StepsLeft
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if eT&15 == 11 {
		goto bg
	}
	aB = g
bh:
	eU = *(*int32)(unsafe.Add(a, uint32(aB)))
	ch = eU&-786433 | d<<18
	*(*int32)(unsafe.Add(a, uint32(aB))) = ch
	ci = aB
	cj = ch
bi:
	W = ci
	X = cj
	Y = a7
	goto av
bg:
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	if a8 == 0 {
		ci = a8
		cj = d
		goto bi
	}
	aB = a8
	goto bh
aw:
	m.StepsLeft = b - 1
	Fn10971(m, c, f)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		k = c
		l = W
		n = X
		o = Y
		p = D
		q = f
		r = e
		s = 7
		goto a
	}
	goto ax
ay:
	ck = *(*int32)(unsafe.Add(a, _consts[42]))
	if ck != 0 {
		aD = ck
		aE = W
		aF = X
		aG = Y
		aH = D
		goto d
	}
	cl = i + 8
	E = *(*int32)(unsafe.Add(a, _consts[48]))
	eY = *(*int32)(unsafe.Add(a, uint32(E+184)))
	cm = *(*int32)(unsafe.Add(a, uint32(E+44)))
	if eY != cm {
		goto o
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(E+188)))
	e0 = *(*int32)(unsafe.Add(a, uint32(E+48)))
	if eZ != e0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10133(m, E, cm)
	a = m.M
	b = m.StepsLeft
o:
	a9 = E + 48
	e1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	cn = e1 - 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cn
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn
	e2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if e2 == 0 {
		goto bj
	}
bk:
	aD = cl
	aE = W
	aF = X
	aG = Y
	aH = D
	goto d
bj:
	*(*int32)(unsafe.Add(a, uint32(E+44))) = 0
	m.StepsLeft = b - 1
	Fn10115(m, E+40)
	a = m.M
	b = m.StepsLeft
	goto bk
aA:
	m.StepsLeft = b - 1
	Fn10996(m, c, f, 5, 0, aC)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		k = c
		l = ba
		n = aC
		o = bb
		p = D
		q = f
		r = e
		s = 8
		goto a
	}
	goto aB
aC:
	m.G0 = i + 16
	m.StepsLeft = b
	return
aE:
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aJ = e7
	goto aF
aG:
	bg = 0
	e9 = m.G1
	if e9 == 2 {
		goto bl
	}
	N = aI
	bh = aJ
	cp = bg
	cq = bg
bm:
	fi = m.G1
	if fi == 2 {
		goto bn
	}
	bi = bg
bo:
	fp = m.G1
	if fp == 0 {
		goto bp
	}
	aL = cp
	bj = cq
bq:
	fr = m.G1
	ct = 0
	if base.B2i32(fr == ct)|base.B2i32(bi == ct) != 0 {
		goto br
	}
	bk = aL
bs:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(bi == 1) != 0 {
		goto bt
	}
bu:
	fw = m.G1
	if fw == 0 {
		goto bv
	}
bw:
	fG = m.G1
	if fG == 1 {
		k = aI
		l = aJ
		n = bc
		o = bd
		p = be
		q = f
		r = bf
		s = 9
		goto a
	}
	goto aH
bl:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 16
	fd = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(aK)))
	ff = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	N = fe
	bh = fh
	cp = ff
	cq = fg
	goto bm
p:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = cw
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = N
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bj
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 16
	goto bw
bn:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	bi = fo
	goto bo
bp:
	if N == 0 {
		goto e
	}
	if N&3 != 0 {
		goto e
	}
	fq = *(*int32)(unsafe.Add(a, uint32(N)))
	if fq&31 != 3 {
		goto e
	}
	cr = 41
	cs = 25368981
bx:
	aL = cs
	bj = cr
	goto bq
e:
	cr = 40
	cs = 25368793
	goto bx
br:
	m.StepsLeft = b - 1
	fs = Fn9568(m, aL, bj)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		cv = aL
		cw = 0
		goto p
	}
	bk = fs
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5272(m, bk, N, bh)
	a = m.M
	b = m.StepsLeft
	cu = 1
	fv = m.G1
	if fv == cu {
		cv = bk
		cw = cu
		goto p
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	bl = 0
	fJ = m.G1
	if fJ == 2 {
		goto by
	}
	O = j
	aO = f
	bm = bl
	cx = bl
bz:
	fS = m.G1
	if fS == 2 {
		goto bA
	}
	bn = bl
bB:
	fZ = m.G1
	if fZ == 0 {
		goto bC
	}
	aR = bm
	bp = cx
bD:
	f3 = m.G1
	cA = 0
	if base.B2i32(f3 == cA)|base.B2i32(bn == cA) != 0 {
		goto bE
	}
	bq = aR
bF:
	f6 = m.G1
	if f6 == 0 {
		goto bG
	}
	br = aO
bH:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(bn == 1) != 0 {
		goto bI
	}
bJ:
	ga = m.G1
	if ga == 0 {
		goto bK
	}
bL:
	gk = m.G1
	if gk == 1 {
		k = j
		l = u
		n = v
		o = w
		p = x
		q = f
		r = y
		s = 10
		goto a
	}
	goto aK
by:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 16
	fN = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(aN)))
	fP = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	O = fO
	aO = fR
	bm = fP
	cx = fQ
	goto bz
q:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = cE
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = O
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bp
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 16
	goto bL
bA:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	bn = fY
	goto bB
bC:
	bo = 0
	if O == bo {
		aP = bo
		goto r
	}
	if O&3 != 0 {
		aP = bo
		goto r
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(O)))
	aP = base.B2i32(f0&31 == 3)
r:
	aQ = bm << 2 & 12
	if aP != 0 {
		goto bM
	}
	cy = aQ + 27760660
bN:
	f1 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if aP != 0 {
		goto bO
	}
	cz = aQ + 27760628
bP:
	f2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	aR = f2
	bp = f1
	goto bD
bM:
	cy = aQ + 27760676
	goto bN
bO:
	cz = aQ + 27760644
	goto bP
bE:
	m.StepsLeft = b - 1
	f4 = Fn9568(m, bp, aR)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		cC = aO
		cD = aR
		cE = 0
		goto q
	}
	bq = f4
	goto bF
bG:
	m.StepsLeft = b - 1
	f7 = Fn5271(m, aO)
	a = m.M
	b = m.StepsLeft
	br = f7
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5272(m, bq, O, br)
	a = m.M
	b = m.StepsLeft
	cB = 1
	f9 = m.G1
	if f9 == cB {
		cC = br
		cD = bq
		cE = cB
		goto q
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, cb, cc, cd, ce, cf, d, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, b, j, aw, ax, ay, W, a4, v, A, l, n int32
	var a5, X, o, cu, cv, cw, cx, cy, cz, cA, B, cB, cC, cD, C, f int32
	var cE, az, Y, a6, a7, cF, Z, a8, a9, aa, p, i, q, ab, cG, cH int32
	var D, ac, E, k, ba, bb, aA, aB, aC, aD, aE, aF, aG, aH, cI, bc int32
	var cJ, cK, bd, be, bf, aI, aJ, w, cL, ad, aK, cM, aL, cN, bg, ae int32
	var bh, bi, bj, bk, bl, bm, bn, F, bo, bp, af, G, x, H, cO, bq int32
	var br, I, h, r, cP, cQ, J, bs, bt, y, s, ag, ah, ai, cR, cS int32
	var aM, bu, bv, t, bw, aN, aO, cT, cU, bx, cV, by, cW, cX, bz, cY int32
	var bA, bB, bC, aj, bD, aP, ak, bE, cZ, bF, c0, c1, bG, c2, bH, bI int32
	var aQ, aR, bJ, K, bK, bL, bM, c3, bN, u, bO, bP, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, c4, L, N, O, P, Q, R, S, T, U int32
	var V, c5, bQ, c6, c7, c8, c9, da, db, dc, bR, dd, de, df, dg, dh int32
	var di, dj, bS, dk, dl, a2, dm, bT, bU, dn, do, dp, dq, dr, ds, dt int32
	var du, bV, dv, dw, dx, dy, dz, dA, dB, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, dC, b6, dD, dE, dF, dG, dH, dI, dJ, b7, dK, dL, dM int32
	var dN, dO, dP, dQ, b8, dR, dS, z, a3, dT, b9, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, ca, d2, d3, d4, d5, d6, d7, d8, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, d9, ea, eb, ec, ed, ee, e, ef, eg, eh int32
	_, _ = dn, dU
	g = 0
	cb = m.G1
	if cb == 2 {
		goto g
	}
	b = l0
	j = l1
	aw = l2
	ax = l3
	ay = l4
	W = g
	a4 = g
	v = g
	A = g
	l = g
	n = g
	a5 = g
	X = g
	o = g
h:
	cu = m.G1
	if cu == 2 {
		goto i
	}
	B = g
j:
	cB = m.G1
	if cB == 0 {
		goto k
	}
	C = a4
	f = a5
l:
	cE = m.G1
	if cE == 0 {
		goto m
	}
	aa = W
	p = C
	i = v
	q = A
	ab = X
n:
	cG = m.G1
	if cG == 0 {
		goto o
	}
	aE = aa
	aF = l
	aG = n
	aH = o
p:
	cI = m.G1
	bc = 0
	if base.B2i32(cI == bc)|base.B2i32(B == bc) != 0 {
		goto q
	}
	bd = p
r:
	be = aE
	bf = aF
	aI = aG
	aJ = aH
	w = bd
s:
	cL = m.G1
	if cL == 0 {
		goto t
	}
	bj = be
	bk = i
	bl = bf
	bm = ab
u:
	bn = bj
	F = w
	bo = bk
	bp = q
	af = bl
	G = aI
	x = bm
	H = aJ
v:
	cO = m.G1
	if cO == 0 {
		goto w
	}
	I = bn
	h = bo
	r = bp
x:
	cP = m.G1
	if cP == 0 {
		goto y
	}
	y = I
	s = F
	ag = af
	ah = G
	ai = H
z:
	cR = m.G1
	if cR == 0 {
		goto A
	}
	aO = ah
B:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(B == 1) != 0 {
		goto C
	}
	by = y
D:
	cW = m.G1
	if cW == 0 {
		goto E
	}
	bA = s
	bB = h
	bC = r
F:
	aj = by
	bD = bA
	aP = bB
	ak = bC
	bE = aO
G:
	cZ = m.G1
	if cZ == 0 {
		goto H
	}
	bH = bD
	bI = ak
I:
	aQ = aj
	aR = bH
	bJ = aP
	K = bI
	bK = ag
	bL = bE
	bM = ai
J:
	c3 = m.G1
	if c3 == 0 {
		goto K
	}
	bO = b
	bP = f
L:
	aS = bO
	aT = aQ
	aU = aR
	aV = bJ
	aW = K
	aX = bK
	aY = bL
	aZ = bP
	a0 = x
	a1 = bM
e:
	c4 = m.G1
	if c4 == 0 {
		goto M
	}
	L = aS
	N = aT
	O = aU
	P = aV
	Q = aW
	R = aX
	S = aY
	T = aZ
	U = a0
	V = a1
b:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(B == 2) != 0 {
		goto N
	}
O:
	dB = m.G1
	if dB == 0 {
		goto P
	}
	bW = L
	bX = N
	bY = O
	bZ = P
	b0 = Q
	b1 = R
	b2 = S
	b3 = T
	b4 = U
	b5 = V
Q:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(B == 3) != 0 {
		goto R
	}
S:
	d8 = m.G1
	if d8 == 0 {
		goto T
	}
	m.StepsLeft = c
	return
g:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 56
	cf = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	co = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = cg
	j = ct
	aw = ch
	ax = ci
	ay = cj
	W = ck
	a4 = cl
	v = cm
	A = cn
	l = co
	n = cp
	a5 = cq
	X = cr
	o = cs
	goto h
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = av
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = au
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 56
	m.StepsLeft = c
	return
i:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	B = cA
	goto j
k:
	cC = *(*int32)(unsafe.Add(a, uint32(b+288)))
	cD = *(*int32)(unsafe.Add(a, uint32(b+308)))
	C = base.B2i32(uint32(cD) <= uint32(j))
	f = cC
	goto l
m:
	if C == 0 {
		goto U
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if cF == 0 {
		aS = b
		aT = W
		aU = C
		aV = v
		aW = A
		aX = l
		aY = n
		aZ = f
		a0 = X
		a1 = o
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+376)))
	if 1073741824 <= uint32(Z) {
		L = b
		N = W
		O = C
		P = v
		Q = Z
		R = l
		S = n
		T = f
		U = X
		V = o
		goto b
	}
	a8 = b + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	aa = base.B2i32(a9 == 0)
	p = a9
	i = Z << 2
	q = Z
	ab = a8
	goto n
U:
	az = *(*int32)(unsafe.Add(a, uint32(b+304)))
	Y = *(*int32)(unsafe.Add(a, uint32(az+j<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	a7 = base.B2i32(uint32(Y) < uint32(a6))
	if uint32(Y) < uint32(a6) {
		bn = a7
		F = az
		bo = v
		bp = A
		af = l
		G = n
		x = Y
		H = o
		goto v
	}
	aS = b
	aT = a7
	aU = az
	aV = v
	aW = A
	aX = l
	aY = n
	aZ = f
	a0 = Y
	a1 = o
	goto e
o:
	if aa != 0 {
		aA = aa
		aB = l
		aC = n
		aD = o
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(p+4)))
	D = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ac = cH - D
	E = p + D
	k = (-12 - E) & 3
	if uint32(ac) < uint32(k) {
		aA = k
		aB = D
		aC = ac
		aD = E
		goto c
	}
	ba = base.B2i32(uint32(ac-k) < uint32(i))
	if uint32(ac-k) < uint32(i) {
		aA = k
		aB = D
		aC = ba
		aD = E
		goto c
	}
	bb = i + D + k
	*(*int32)(unsafe.Add(a, uint32(p+8))) = bb
	be = k
	bf = bb
	aI = ba
	aJ = E
	w = k + (E + 12)
	goto s
c:
	aE = aA
	aF = aB
	aG = aC
	aH = aD
	goto p
q:
	m.StepsLeft = c - 1
	cJ = Fn11646(m, ab, i, 4)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		al = b
		am = aE
		an = p
		ao = i
		ap = q
		aq = aF
		ar = aG
		as = f
		at = ab
		au = aH
		av = 0
		goto a
	}
	bd = cJ
	goto r
t:
	if i != 0 {
		goto V
	}
W:
	ad = b + 308
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	cM = base.B2i32(aK == 0)
	if aK == 0 {
		ae = cM
		goto f
	}
	aL = aK << 2
	cN = base.B2i32(aL == 0)
	if aL == 0 {
		ae = cN
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+304)))
	base.MemoryCopy(m, w, bg, aL)
	ae = bg
f:
	*(*int32)(unsafe.Add(a, uint32(ad))) = q
	*(*int32)(unsafe.Add(a, uint32(b+304))) = w
	bh = 0
	bi = base.B2i32(uint32(q) <= uint32(j))
	if uint32(q) <= uint32(j) {
		bW = b
		bX = bi
		bY = w
		bZ = ad
		b0 = q
		b1 = ae
		b2 = aI
		b3 = f
		b4 = bh
		b5 = aJ
		goto Q
	}
	bj = bi
	bk = ad
	bl = ae
	bm = bh
	goto u
V:
	base.MemoryFill(m, w, int32(0), i)
	goto W
w:
	bq = *(*int32)(unsafe.Add(a, uint32(b+300)))
	br = *(*int32)(unsafe.Add(a, uint32(b+296)))
	I = base.B2i32(uint32(bq) <= uint32(br))
	h = bq
	r = br
	goto x
y:
	if I == 0 {
		goto X
	}
	if h < 0 {
		L = b
		N = I
		O = F
		P = h
		Q = r
		R = af
		S = G
		T = f
		U = x
		V = H
		goto b
	}
	if h != 0 {
		goto Y
	}
	J = 16
Z:
	if 178956971 <= uint32(J) {
		L = b
		N = I
		O = F
		P = h
		Q = r
		R = J
		S = G
		T = f
		U = x
		V = H
		goto b
	}
	bs = b + 16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	y = J * 24
	s = bt
	ag = J
	ah = base.B2i32(bt == 0)
	ai = bs
	goto z
X:
	cQ = *(*int32)(unsafe.Add(a, uint32(b+292)))
	aQ = cQ
	aR = F
	bJ = h
	K = r
	bK = af
	bL = G
	bM = H
	goto J
Y:
	J = h << 1
	goto Z
A:
	if ah != 0 {
		aN = ah
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bu = cS - aM
	bv = aM + s
	t = (-12 - bv) & 3
	if uint32(bu) < uint32(t) {
		aN = t
		goto d
	}
	if uint32(bu-t) < uint32(y) {
		aN = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s+8))) = t + (aM + y)
	bw = bv + 12
	aj = t + bw
	bD = bw
	aP = h
	ak = r
	bE = t
	goto G
d:
	aO = aN
	goto B
C:
	m.StepsLeft = c - 1
	cU = Fn11646(m, ai, y, 4)
	a = m.M
	c = m.StepsLeft
	bx = 1
	cV = m.G1
	if cV == bx {
		al = b
		am = y
		an = s
		ao = h
		ap = r
		aq = ag
		ar = aO
		as = f
		at = x
		au = ai
		av = bx
		goto a
	}
	by = cU
	goto D
E:
	cX = *(*int32)(unsafe.Add(a, uint32(b+296)))
	bz = b + 300
	cY = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = bz
	bB = cY
	bC = cX
	goto F
H:
	if aP != 0 {
		goto aa
	}
	bG = ak
ab:
	*(*int32)(unsafe.Add(a, uint32(b+300))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+292))) = aj
	c2 = *(*int32)(unsafe.Add(a, uint32(b+304)))
	bH = c2
	bI = bG
	goto I
aa:
	bF = ak * 24
	if bF != 0 {
		goto ac
	}
ad:
	c1 = *(*int32)(unsafe.Add(a, uint32(b+296)))
	bG = c1
	goto ab
ac:
	c0 = *(*int32)(unsafe.Add(a, uint32(b+292)))
	base.MemoryCopy(m, aj, c0, bF)
	goto ad
K:
	*(*int32)(unsafe.Add(a, uint32(b+296))) = K + 1
	bN = *(*int32)(unsafe.Add(a, uint32(f+8)))
	u = aQ + K*24
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(aR+j<<2))) = K
	bO = u
	bP = bN
	goto L
M:
	m.StepsLeft = c
	return
N:
	bQ = 0
	c6 = m.G1
	if c6 == 2 {
		goto ae
	}
	bR = bQ
af:
	dd = m.G1
	if dd == 2 {
		goto ag
	}
	bS = bQ
ah:
	dk = m.G1
	if dk == 0 {
		goto ai
	}
	a2 = bR
aj:
	dm = m.G1
	bT = 0
	if base.B2i32(dm == bT)|base.B2i32(bS == bT) != 0 {
		goto ak
	}
al:
	dp = m.G1
	if dp == 0 {
		goto am
	}
an:
	dA = m.G1
	if dA == 1 {
		al = L
		am = N
		an = O
		ao = P
		ap = Q
		aq = R
		ar = S
		as = T
		at = U
		au = V
		av = 2
		goto a
	}
	goto O
ae:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bR = dc
	goto af
ao:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bV = 4
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + bV
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = a2
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + bV
	goto an
ag:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bS = dj
	goto ah
ai:
	dl = *(*int32)(unsafe.Add(a, _consts[81]))
	a2 = dl
	goto aj
ak:
	bU = 1
	m.StepsLeft = c - 1
	dn = Fn12712(m, 25394043, 33, bU, a2)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == bU {
		goto ao
	}
	goto al
am:
	m.StepsLeft = c - 1
	Fn12559(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	b6 = 0
	dD = m.G1
	if dD == 2 {
		goto ap
	}
	b7 = b6
aq:
	dK = m.G1
	if dK == 2 {
		goto ar
	}
	b8 = b6
as:
	dR = m.G1
	if dR == 0 {
		goto at
	}
	a3 = b7
au:
	dT = m.G1
	b9 = 0
	if base.B2i32(dT == b9)|base.B2i32(b8 == b9) != 0 {
		goto av
	}
aw:
	dW = m.G1
	if dW == 0 {
		goto ax
	}
ay:
	d7 = m.G1
	if d7 == 1 {
		al = bW
		am = bX
		an = bY
		ao = bZ
		ap = b0
		aq = b1
		ar = b2
		as = b3
		at = b4
		au = b5
		av = 3
		goto a
	}
	goto S
ap:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	b7 = dJ
	goto aq
az:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + ca
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = a3
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + ca
	goto ay
ar:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	b8 = dQ
	goto as
at:
	dS = m.G0
	z = dS - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 921
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 25258614
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 25299486
	*(*int32)(unsafe.Add(a, uint32(z))) = 25166739
	a3 = z
	goto au
av:
	m.StepsLeft = c - 1
	dU = Fn12706(m, 28487104, 25402922, a3)
	a = m.M
	c = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto az
	}
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn12559(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12264(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bn, bo, bp, bq, br, l, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var B, U, aL, aM, aN, aO, as, V, W, bB, bC, bD, bE, bF, bG, bH int32
	var x, bI, bJ, aP, aQ, aR, at, C, e, c, bK, aS, bL, au, bM, bN int32
	var X, Y, Z, bO, aT, bP, bQ, aa, av, aU, bR, aV, ab, t, bS, aw int32
	var bT, bU, ac, ad, ae, bV, aW, bW, bX, y, f, aX, bY, aY, z, d int32
	var D, bZ, ax, E, af, u, w, n, F, G, v, ag, H, aZ, h, i int32
	var j, k, g, a0, a1, a2, a3, a4, ay, I, az, J, a5, a6, ah, a7 int32
	var a8, aA, aB, b0, b1, ai, aj, ak, aC, b2, b3, b4, aD, a9, ba, aE int32
	var b5, aF, b6, b7, al, am, an, b8, b9, ca, bb, bc, bd, aG, cb, be int32
	var aH, aI, ao, bf, bg, bh, bi, ap, cc, aJ, cd, ce, aK, aq, ar, cf int32
	var cg, ch, bj, bk, bl, ci, bm, o, p, q, cj, A, ck, K, L, N int32
	var O, P, Q, R, S, T, cl, cm, cn, co, cp, cq, r, cr, cs, ct int32
	s = 0
	bn = m.G1
	if bn == 2 {
		goto f
	}
	B = l0
	U = l1
	aL = s
	aM = s
	aN = s
	aO = s
	as = s
	V = s
	W = s
g:
	bB = m.G1
	if bB == 2 {
		goto h
	}
	x = s
i:
	bI = m.G1
	if bI == 0 {
		goto j
	}
	at = aL
	C = aM
	e = aN
	c = aO
k:
	bK = m.G1
	if bK == 0 {
		goto l
	}
	X = B
	Y = U
	Z = at
m:
	bO = m.G1
	aT = 0
	if base.B2i32(bO == aT)|base.B2i32(x == aT) != 0 {
		goto n
	}
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	aa = X
	av = Y
	aU = Z
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	ab = aU
	t = as
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	ac = aa
	ad = av
	ae = ab
u:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(x == 1) != 0 {
		goto v
	}
w:
	bX = m.G1
	if bX == 0 {
		goto x
	}
	y = ac
	f = ad
	aX = ae
y:
	bY = m.G1
	if bY == 0 {
		goto z
	}
	z = aX
	d = V
	D = W
A:
	bZ = m.G1
	if bZ == 0 {
		goto B
	}
	ai = y
	aj = f
	ak = z
	aC = c
C:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(x == 2) != 0 {
		goto D
	}
E:
	b4 = m.G1
	if b4 == 0 {
		goto F
	}
	aD = ai
	a9 = aj
	ba = ak
	aE = aC
G:
	b5 = m.G1
	if b5 == 0 {
		goto H
	}
	al = aD
	am = a9
	an = ba
I:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(x == 3) != 0 {
		goto J
	}
K:
	ca = m.G1
	if ca == 0 {
		goto L
	}
	bb = al
	bc = am
	bd = an
	aG = aE
M:
	cb = m.G1
	if cb != 0 {
		goto N
	}
	be = aG + d
O:
	aH = bb
	aI = bc
	ao = bd
	bf = e
	bg = aG
	bh = t
	bi = D
	ap = be
P:
	cc = m.G1
	if cc == 0 {
		goto Q
	}
	aK = aH
	aq = aI
	ar = ao
R:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(x == 4) != 0 {
		goto S
	}
T:
	ch = m.G1
	if ch == 0 {
		goto U
	}
	bj = aq
	bk = ar
	bl = ap
V:
	ci = m.G1
	if ci != 0 {
		goto W
	}
	bm = 10
X:
	o = bj
	p = bm
	q = bl
b:
	cj = m.G1
	if cj == 0 {
		goto Y
	}
Z:
	A = p
c:
	ck = m.G1
	if ck == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 36
	br = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(l)+20))
	by = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+32))
	B = bs
	U = bt
	aL = bu
	aM = bA
	aN = bv
	aO = bw
	as = bx
	V = by
	W = bz
	goto g
d:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = T
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = C
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 36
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
	x = bH
	goto i
j:
	bJ = m.G0
	aP = bJ - 16
	m.G0 = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(B+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	at = base.B2i32(aQ == aR)
	C = aP
	e = aQ
	c = aR
	goto k
l:
	if at == 0 {
		goto ab
	}
ac:
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	bM = *(*int32)(unsafe.Add(a, uint32(au+20)))
	bN = *(*int32)(unsafe.Add(a, uint32(au+24)))
	X = au
	Y = bM
	Z = bN
	goto m
ab:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bL = base.B2i32(aS == 92)
	if aS == 92 {
		aa = B
		av = U
		aU = bL
		goto q
	}
	goto ac
n:
	m.StepsLeft = b - 1
	Fn12258(m, X, Y, Z, 25217210, 37)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		K = X
		L = Y
		N = Z
		O = e
		P = c
		Q = as
		R = V
		S = W
		T = 0
		goto d
	}
	goto o
p:
	A = -1
	goto c
r:
	aV = c + 1
	ab = base.B2i32(e != aV)
	t = aV
	goto s
t:
	if ab != 0 {
		y = aa
		f = av
		aX = ab
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	bT = *(*int32)(unsafe.Add(a, uint32(aw+20)))
	bU = *(*int32)(unsafe.Add(a, uint32(aw+24)))
	ac = aw
	ad = bT
	ae = bU
	goto u
v:
	m.StepsLeft = b - 1
	Fn12258(m, ac, ad, ae, 25279809, 25)
	a = m.M
	b = m.StepsLeft
	aW = 1
	bW = m.G1
	if bW == aW {
		K = ac
		L = ad
		N = ae
		O = e
		P = c
		Q = t
		R = V
		S = W
		T = aW
		goto d
	}
	goto w
x:
	A = -1
	goto c
z:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	z = aY
	d = c + 2
	D = aY - 48
	goto A
B:
	switch D {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto ad
	default:
		aD = y
		a9 = f
		ba = z
		aE = c
		goto G
	case 44:
		o = f
		p = z
		q = d
		goto b
	case 49:
		goto ae
	case 53:
		goto af
	case 54:
		goto ag
	case 62:
		bj = f
		bk = z
		bl = d
		goto V
	case 66:
		goto ah
	case 68:
		goto ai
	case 70:
		goto aj
	case 72:
	}
	a0 = 2
	a1 = 16
	a2 = C + 12
	a3 = 0
	a4 = e - d
	if uint32(a4) <= uint32(e) {
		goto ak
	}
	ay = a3
al:
	I = 0
	az = a3
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == a0 {
		a8 = a0
		goto an
	}
	if I == ay {
		goto ao
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d+I))))
	a5 = J - 48
	if uint32(a5&255) <= 9 {
		ah = a5
		goto e
	}
	if uint32((J-97)&255) <= 5 {
		goto ap
	}
	if 6 <= uint32((J-65)&255) {
		goto aq
	}
	a6 = J - 55
ar:
	ah = a6
e:
	a7 = I + 1
	if uint32(ah) < uint32(a1) {
		I = a7
		az = ah + a1*az
		goto am
	}
	a8 = a7 - 1
an:
	*(*int32)(unsafe.Add(a, uint32(a2))) = a8
as:
	aA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aA != 0 {
		bb = y
		bc = f
		bd = az
		aG = aA
		goto M
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aB+24)))
	ai = aB
	aj = b0
	ak = b1
	aC = aA
	goto C
ad:
	if uint32(e) <= uint32(t) {
		goto at
	}
	ax = e - t
	E = z - 48
	af = 1
	if uint32(e) < uint32(ax) {
		goto au
	}
	u = ax
av:
	if u == 1 {
		h = E
		i = u
		j = c
		k = ax
		g = af
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if 10 <= uint32((w-48)&255) {
		goto aw
	}
	n = w - 48
ax:
	if 7 < uint32(n) {
		h = E
		i = u
		j = c
		k = n
		g = af
		goto a
	}
	F = n + E<<3
	G = 2
	if u == G {
		h = F
		i = u
		j = c
		k = n
		g = G
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	ag = v - 48
	if 10 <= uint32(ag&255) {
		goto ay
	}
	H = ag
az:
	if 7 < uint32(H) {
		h = F
		i = v
		j = H
		k = n
		g = G
		goto a
	}
	aZ = 3
	h = H | F<<(uint(aZ)%32)
	i = v
	j = H
	k = n
	g = aZ
a:
	aH = y
	aI = f
	ao = h
	bf = i
	bg = j
	bh = k
	bi = g
	ap = d + g - 1
	goto P
af:
	o = f
	p = 27
	q = d
	goto b
ae:
	o = f
	p = 7
	q = d
	goto b
aj:
	o = f
	p = 11
	q = d
	goto b
ag:
	o = f
	p = 12
	q = d
	goto b
ah:
	o = f
	p = 13
	q = d
	goto b
ai:
	o = f
	p = 9
	q = d
	goto b
at:
	h = 0
	i = e
	j = c
	k = t
	g = 0
	goto a
au:
	u = 0
	goto av
aw:
	if uint32((w-97)&255) < 6 {
		h = E
		i = u
		j = c
		k = w
		g = af
		goto a
	}
	if 6 <= uint32((w-65)&255) {
		h = E
		i = u
		j = c
		k = w
		g = af
		goto a
	}
	n = w - 55
	goto ax
ay:
	if uint32((v-97)&255) < 6 {
		h = F
		i = v
		j = ag
		k = n
		g = G
		goto a
	}
	if 6 <= uint32((v-65)&255) {
		h = F
		i = v
		j = ag
		k = n
		g = G
		goto a
	}
	H = v - 55
	goto az
ak:
	ay = a4
	goto al
ao:
	*(*int32)(unsafe.Add(a, uint32(a2))) = ay
	goto as
ap:
	ah = J - 87
	goto e
aq:
	a6 = -1
	goto ar
D:
	m.StepsLeft = b - 1
	Fn12258(m, ai, aj, ak, 25266004, 18)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		K = ai
		L = aj
		N = ak
		O = e
		P = aC
		Q = t
		R = d
		S = D
		T = 2
		goto d
	}
	goto E
F:
	A = -1
	goto c
H:
	aF = *(*int32)(unsafe.Add(a, uint32(aD)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aF+20)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aF+24)))
	al = aF
	am = b6
	an = b7
	goto I
J:
	m.StepsLeft = b - 1
	Fn12258(m, al, am, an, 25279867, 26)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		K = al
		L = am
		N = an
		O = e
		P = aE
		Q = t
		R = d
		S = D
		T = 3
		goto d
	}
	goto K
L:
	A = -1
	goto c
N:
	be = d
	goto O
Q:
	if uint32(ao) < 256 {
		o = aI
		p = ao
		q = ap
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	cd = *(*int32)(unsafe.Add(a, uint32(aJ+20)))
	ce = *(*int32)(unsafe.Add(a, uint32(aJ+24)))
	aK = aJ
	aq = cd
	ar = ce
	goto R
S:
	m.StepsLeft = b - 1
	Fn12258(m, aK, aq, ar, 25276468, 19)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		K = aK
		L = aq
		N = ar
		O = bf
		P = bg
		Q = bh
		R = ap
		S = bi
		T = 4
		goto d
	}
	goto T
U:
	A = -1
	goto c
W:
	bm = bk
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	goto Z
aa:
	m.G0 = C + 16
	m.StepsLeft = b
	return A
}
