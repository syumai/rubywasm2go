package p108

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p98"
	"math"
	"unsafe"
)

func Fn151(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cK, cL, cM, cN, cO, r, cP, cQ, cR, cS, cT, cU, cV, c, R int32
	var bu, p, n, bv, S, cW, cX, cY, cZ, c0, c1, c2, e, c3, bw, bx int32
	var aA, s, c4, by, aB, c5, c6, c7, c8, c9, aC, da, db, dc, T, U int32
	var E, dd, de, df, dg, dh, di, dj, q, dk, bz, aD, dl, dm, V, dn int32
	var do, bA, dp, l, dq, dr, F, ds, bB, dt, du, dv, bC, z, dw, dx int32
	var aE, dy, bD, bE, W, dz, dA, dB, X, dC, G, aF, dD, dE, dF, H int32
	var dG, dH, aG, dI, dJ, dK, aH, dL, bF, bG, bH, dM, dN, dO, bI, Y int32
	var dP, t, u, v, w, dQ, dR, dS, dT, dU, dV, aI, dW, dX, dY, bJ int32
	var dZ, aJ, d0, I, d1, Z, d2, d3, d4, d5, d6, J, d7, d8, d9, ea int32
	var eb, aK, aa, bK, aL, bL, ec, ed, ee, ef, eg, eh, ei, aM, ej, bM int32
	var aN, aO, aP, ek, bN, el, em, A, en, bO, eo, ep, bP, aQ, eq, bQ int32
	var er, es, bR, bS, bT, et, eu, ev, ew, ex, ey, K, ez, eA, eB, bU int32
	var bV, eC, d, eD, eE, eF, ab, eG, eH, eI, bW, eJ, eK, ac, eL, eM int32
	var ad, eN, bX, eO, eP, eQ, eR, eS, aR, eT, eU, eV, aS, aT, bY, eW int32
	var eX, eY, eZ, e0, e1, e2, aU, e3, e4, L, e5, ae, af, e6, bZ, e7 int32
	var e8, b0, e9, ag, fa, aV, fb, fc, b1, fd, b2, b3, fe, ff, fg, fh int32
	var fi, fj, aW, fk, fl, fm, b4, fn, o, fo, fp, ah, fq, fr, fs, ft int32
	var fu, fv, aX, fw, fx, fy, ai, aY, aj, fz, fA, fB, fC, fD, fE, fF int32
	var aZ, fG, b5, fH, fI, fJ, b6, fK, fL, b7, fM, fN, fO, fP, fQ, fR int32
	var a0, fS, fT, fU, b8, fV, b9, fW, fX, ak, fY, fZ, f0, f1, f2, f3 int32
	var a1, f4, f5, f6, al, a2, am, f7, f8, f9, ga, gb, gc, gd, a3, ge int32
	var ca, gf, gg, gh, cb, gi, gj, cc, gk, gl, gm, gn, gp, gq, a4, gr int32
	var gs, gt, cd, gu, a5, gv, gw, B, gx, gy, gz, an, gA, gB, gC, gD int32
	var gE, gF, a6, gG, gH, gI, ao, a7, ap, gJ, gK, gL, gM, gN, gO, gP int32
	var a8, gQ, ce, gR, gS, gT, cf, gU, gV, cg, gW, gX, gY, gZ, g0, g1 int32
	var a9, g2, g3, g4, ch, g5, ba, g6, ci, cj, ck, g7, cl, bb, bc, g8 int32
	var aq, cm, g9, ha, ar, C, as, hb, hc, hd, he, hf, hg, bd, hh, hi int32
	var hj, at, be, bf, hk, hl, hm, hn, ho, hp, hq, hr, cn, co, hs, ht int32
	var cp, hu, hv, hw, hx, hy, hz, hA, bg, hB, hC, hD, cq, hE, au, hF int32
	var cr, cs, ct, cu, bh, hG, cv, bi, cw, N, O, hH, cx, hI, hJ, hK int32
	var hL, hM, av, hN, hO, hP, hQ, bj, bk, P, cy, hR, hS, hT, hU, hV int32
	var hW, hX, cz, hY, hZ, bl, bm, h0, cA, h1, h2, cB, h3, h4, h5, h6 int32
	var h7, h8, h9, aw, ia, ib, ic, cC, id, bn, ie, ig, ih, cD, cE, D int32
	var ax, ii, ij, Q, ik, il, im, ay, in, io, ip, iq, ir, is, bo, it int32
	var iu, iv, az, bp, bq, iw, ix, iy, iz, iA, iB, iC, br, iD, cF, iE int32
	var iF, iG, cG, iH, iI, cH, iJ, iK, iL, iM, iN, iO, bs, iP, iQ, iR int32
	var iS, iT, iU, iV, iW, iX, iY, iZ, i0, bt, i1, i2, i3, i4, i5, i6 int32
	var i7, i8, cI, i9, ja, jb, jc, jd, je, jf, cJ, jg, jh, ji, jj, jk int32
	var jl, jm, f, g, h, i, j, k, jn, jo, jp, jq, jr, js, x, jt int32
	var ju, jv int32
	_, _, _, _ = fJ, gh, gT, iG
	y = 0
	cK = m.G1
	if cK == 2 {
		goto s
	}
	c = l0
	R = l1
	bu = y
	p = y
	n = y
	bv = y
	S = y
t:
	cW = m.G1
	if cW == 2 {
		goto u
	}
	e = y
v:
	c3 = m.G1
	if c3 == 0 {
		goto w
	}
	aA = bu
	s = bv
x:
	c4 = m.G1
	by = 0
	if base.B2i32(c4 == by)|base.B2i32(e == by) != 0 {
		goto y
	}
	aJ = aA
z:
	d0 = m.G1
	if d0 == 0 {
		goto A
	}
	I = aJ
B:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	d = S
D:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	ab = I
F:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	bW = ab
H:
	eJ = m.G1
	if eJ == 0 {
		goto I
	}
	ac = bW
J:
	eL = m.G1
	if eL == 0 {
		goto K
	}
	ad = ac
L:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	o = p
N:
	fo = m.G1
	if fo == 0 {
		goto O
	}
	ah = ad
P:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
	b9 = ah
R:
	fW = m.G1
	if fW == 0 {
		goto S
	}
	ak = b9
T:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
	a5 = ak
V:
	gv = m.G1
	if gv == 0 {
		goto W
	}
	B = n
X:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
	an = a5
Z:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(e == 8) != 0 {
		goto aa
	}
	ba = an
ab:
	g6 = m.G1
	if g6 == 0 {
		cE = ba
		D = o
		ax = B
		goto ac
	}
	ci = ba
	cj = o
	ck = B
ad:
	g7 = m.G1
	if g7 == 0 {
		goto ae
	}
	ar = ci
	C = cj
	as = ck
af:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(e == 9) != 0 {
		goto ag
	}
	au = ar
ah:
	hF = m.G1
	if hF == 0 {
		goto ai
	}
	N = C
	O = as
aj:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(e == 10) != 0 {
		goto ak
	}
	bn = au
al:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(e == 11) != 0 {
		goto am
	}
	cD = N
an:
	cE = bn
	D = cD
	ax = O
ac:
	ii = m.G1
	if ii == 0 {
		goto ao
	}
	Q = cE
ap:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(e == 12) != 0 {
		goto aq
	}
	ay = c
ar:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(e == 13) != 0 {
		goto as
	}
at:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(e == 14) != 0 {
		goto au
	}
av:
	jm = m.G1
	if jm == 0 {
		goto aw
	}
	m.StepsLeft = b
	return
s:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 28
	cO = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = cP
	R = cV
	bu = cQ
	p = cR
	n = cS
	bv = cT
	S = cU
	goto t
a:
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = k
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 4
	js = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = j
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 28
	m.StepsLeft = b
	return
u:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	e = c2
	goto v
w:
	bw = m.G0
	bx = bw - 32
	m.G0 = bx
	aA = bw
	s = bx
	goto x
y:
	aB = 0
	c5 = m.G1
	if c5 == 2 {
		goto ax
	}
	T = R
	U = aB
	E = aB
ay:
	dd = m.G1
	if dd == 2 {
		goto az
	}
	q = aB
aA:
	dk = m.G1
	bz = 0
	if base.B2i32(dk == bz)|base.B2i32(q == bz) != 0 {
		goto aB
	}
	V = T
aC:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(q == 1) != 0 {
		goto aD
	}
	l = V
aE:
	dq = m.G1
	if dq == 0 {
		goto aF
	}
	F = U
aG:
	ds = m.G1
	if F != 0 {
		goto aH
	}
	bB = 1
aI:
	if bB != 0 {
		goto aJ
	}
	z = F
aK:
	dw = m.G1
	if dw == 0 {
		goto aL
	}
	aE = E
aM:
	dy = m.G1
	if dy|aE == 0 {
		goto aN
	}
	W = aE
aO:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(q == 3) != 0 {
		goto aP
	}
	X = z
aQ:
	dC = m.G1
	if dC == 0 {
		goto aR
	}
	G = X
	aF = W
aS:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(q == 4) != 0 {
		goto aT
	}
	H = aF
aU:
	dG = m.G1
	if dG == 0 {
		goto aV
	}
	aG = G
aW:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(q == 5) != 0 {
		goto aX
	}
	aH = aG
aY:
	dL = m.G1
	if aH != 0 {
		goto aZ
	}
	bF = 1
a0:
	if bF == 0 {
		Y = l
		goto c
	}
	bG = aH
	bH = H
a1:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(q == 6) != 0 {
		goto a2
	}
	bI = l
a3:
	Y = bI
c:
	dP = m.G1
	if dP == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dZ = m.G1
	if dZ == 1 {
		f = c
		g = aA
		h = p
		i = n
		j = S
		k = 0
		goto a
	}
	aJ = bJ
	goto z
ax:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	db = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	T = da
	U = dc
	E = db
	goto ay
b:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = w
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = t
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = v
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	bJ = 0
	goto d
az:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	q = dj
	goto aA
aB:
	aD = 0
	m.StepsLeft = b - 1
	dl = Fn11018(m, T, 2865, aD, aD)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		t = T
		u = U
		v = E
		w = aD
		goto b
	}
	V = dl
	goto aC
aD:
	m.StepsLeft = b - 1
	do = Fn9611(m, V)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dp = m.G1
	if dp == bA {
		t = V
		u = U
		v = E
		w = bA
		goto b
	}
	l = do
	goto aE
aF:
	m.StepsLeft = b - 1
	dr = Fn4670(m)
	a = m.M
	b = m.StepsLeft
	F = dr
	goto aG
aH:
	bB = ds
	goto aI
aJ:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(q == 2) != 0 {
		goto a5
	}
	bC = F
a6:
	z = bC
	goto aK
a5:
	m.StepsLeft = b - 1
	du = Fn4666(m)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		t = l
		u = F
		v = E
		w = 2
		goto b
	}
	bC = du
	goto a6
aL:
	dx = *(*int32)(unsafe.Add(a, uint32(z+12)))
	aE = base.B2i32(dx != 1)
	goto aM
aN:
	m.StepsLeft = b - 1
	bD = Fn4605(m, z)
	a = m.M
	b = m.StepsLeft
	bE = base.B2i32(bD == 0)
	if bD == 0 {
		G = z
		aF = bE
		goto aS
	}
	W = bE
	goto aO
aP:
	m.StepsLeft = b - 1
	dA = Fn9559(m, l)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		t = l
		u = z
		v = W
		w = 3
		goto b
	}
	X = dA
	goto aQ
aR:
	if X == 0 {
		bG = X
		bH = W
		goto a1
	}
	Y = l
	goto c
aT:
	m.StepsLeft = b - 1
	dE = Fn4610(m, l)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		t = l
		u = G
		v = aF
		w = 4
		goto b
	}
	H = dE
	goto aU
aV:
	dH = base.B2i32(G == H)
	if G == H {
		Y = l
		goto c
	}
	aG = dH
	goto aW
aX:
	m.StepsLeft = b - 1
	dJ = Fn9559(m, l)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		t = l
		u = aG
		v = H
		w = 5
		goto b
	}
	aH = dJ
	goto aY
aZ:
	bF = dL
	goto a0
a2:
	m.StepsLeft = b - 1
	dN = Fn9705(m, l)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		t = l
		u = bG
		v = bH
		w = 6
		goto b
	}
	bI = dN
	goto a3
a4:
	bJ = Y
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aJ
	I = s + 16
	goto B
C:
	Z = 0
	d2 = m.G1
	if d2 == 2 {
		goto a7
	}
	aK = 25385917
	aa = I
	bK = Z
	aL = Z
	bL = Z
a8:
	ec = m.G1
	if ec == 2 {
		goto a9
	}
	aM = Z
ba:
	ej = m.G1
	if ej == 0 {
		goto bb
	}
	aO = bK
	aP = bL
bc:
	ek = m.G1
	bN = 0
	if base.B2i32(ek == bN)|base.B2i32(aM == bN) != 0 {
		goto bd
	}
	A = aO
be:
	en = m.G1
	if en == 0 {
		goto bf
	}
	aQ = aL
bg:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(aM == 1) != 0 {
		goto bh
	}
bi:
	es = m.G1
	if es == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bV = 1
	eC = m.G1
	if eC == bV {
		f = c
		g = I
		h = p
		i = n
		j = S
		k = bV
		goto a
	}
	d = bU
	goto D
a7:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 20
	d6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(J)))
	d8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(J)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aK = d7
	aa = eb
	bK = d8
	aL = d9
	bL = ea
	goto a8
f:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bT
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aK
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aP
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 20
	bU = 0
	goto e
a9:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aM = ei
	goto ba
bb:
	bM = m.G0
	aN = bM - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = aa
	aO = bM
	aP = aN
	goto bc
bd:
	m.StepsLeft = b - 1
	el = Fn9576(m, 120)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		bR = aO
		bS = aL
		bT = 0
		goto f
	}
	A = el
	goto be
bf:
	bO = A + 16
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if eo&32 != 0 {
		goto bk
	}
	bP = bO
bl:
	aQ = bP
	goto bg
bk:
	ep = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = ep
	goto bl
bh:
	m.StepsLeft = b - 1
	Fn9427(m, A, aQ, aK, aa)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	er = m.G1
	if er == bQ {
		bR = A
		bS = aQ
		bT = bQ
		goto f
	}
	goto bi
bj:
	m.G0 = aP + 16
	bU = A
	goto e
E:
	m.StepsLeft = b - 1
	eE = Fn139(m, 25404829, c)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		f = c
		g = I
		h = p
		i = n
		j = d
		k = 2
		goto a
	}
	ab = eE
	goto F
G:
	m.StepsLeft = b - 1
	eH = Fn9677(m, d, ab)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		f = c
		g = ab
		h = p
		i = n
		j = d
		k = 3
		goto a
	}
	bW = eH
	goto H
I:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+292))
	ac = base.B2i32(eK == 0)
	goto J
K:
	if ac != 0 {
		ci = ac
		cj = p
		ck = n
		goto ad
	}
	eM = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = eM
	goto L
M:
	bX = 0
	eO = m.G1
	if eO == 2 {
		goto bm
	}
	aS = ad
	aT = d
	bY = bX
bn:
	eW = m.G1
	if eW == 2 {
		goto bo
	}
	aU = bX
bp:
	e3 = m.G1
	if e3 == 0 {
		goto bq
	}
	ae = aT
	af = bY
br:
	e6 = m.G1
	bZ = 0
	if base.B2i32(e6 == bZ)|base.B2i32(aU == bZ) != 0 {
		goto bs
	}
	b0 = ae
bt:
	e9 = m.G1
	if e9 != 0 {
		goto bu
	}
	ag = af + 8
bv:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(aU == 1) != 0 {
		goto bw
	}
	b1 = ag
bx:
	fd = m.G1
	if fd == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fn = m.G1
	if fn == 1 {
		f = c
		g = ad
		h = p
		i = n
		j = d
		k = 4
		goto a
	}
	o = b4
	goto N
bm:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aR)))
	eU = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = eT
	aT = eV
	bY = eU
	goto bn
h:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = b3
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aS
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = af
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 12
	b4 = 0
	goto g
bo:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	aU = e2
	goto bp
bq:
	e4 = m.G0
	L = e4 - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aT
	m.StepsLeft = b - 1
	e5 = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = e5
	ae = L + 8
	af = L
	goto br
bs:
	m.StepsLeft = b - 1
	e7 = Fn9633(m, ae)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		b2 = ae
		b3 = 0
		goto h
	}
	b0 = e7
	goto bt
bu:
	ag = b0
	goto bv
bw:
	aV = 1
	m.StepsLeft = b - 1
	fb = Fn7674(m, aV, ag, aS)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == aV {
		b2 = ag
		b3 = aV
		goto h
	}
	b1 = fb
	goto bx
by:
	m.G0 = af + 16
	b4 = b1
	goto g
O:
	fp = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = fp
	goto P
Q:
	fr = m.G1
	if fr == 2 {
		goto bz
	}
	ai = o
	aY = ah
	aj = 1
bA:
	fz = m.G1
	if fz == 2 {
		goto bB
	}
	aZ = 0
bC:
	fG = m.G1
	b5 = 0
	if base.B2i32(fG == b5)|base.B2i32(aZ == b5) != 0 {
		goto bD
	}
bE:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(aZ == 1) != 0 {
		goto bF
	}
bG:
	fL = m.G1
	if fL == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fV = m.G1
	if fV == 1 {
		f = c
		g = ah
		h = o
		i = n
		j = d
		k = 5
		goto a
	}
	b9 = b8
	goto R
bz:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 12
	fv = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(aX)))
	fx = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	ai = fw
	aY = fx
	aj = fy
	goto bA
j:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = b7
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = ai
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aj
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 12
	b8 = 0
	goto i
bB:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	aZ = fF
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn10723(m, ai)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		b7 = 0
		goto j
	}
	goto bE
bF:
	m.StepsLeft = b - 1
	fJ = Fn10727(m, ai, aY, aj)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	fK = m.G1
	if fK == b6 {
		b7 = b6
		goto j
	}
	goto bG
bH:
	b8 = aj
	goto i
S:
	fX = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = fX
	goto T
U:
	fZ = m.G1
	if fZ == 2 {
		goto bI
	}
	al = o
	a2 = ak
	am = 1
bJ:
	f7 = m.G1
	if f7 == 2 {
		goto bK
	}
	a3 = 0
bL:
	ge = m.G1
	ca = 0
	if base.B2i32(ge == ca)|base.B2i32(a3 == ca) != 0 {
		goto bM
	}
bN:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(a3 == 1) != 0 {
		goto bO
	}
bP:
	gj = m.G1
	if gj == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gu = m.G1
	if gu == 1 {
		f = c
		g = ak
		h = o
		i = n
		j = d
		k = 6
		goto a
	}
	a5 = cd
	goto V
bI:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 12
	f3 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	f5 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	al = f4
	a2 = f5
	am = f6
	goto bJ
l:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = cc
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = al
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = am
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 12
	cd = 0
	goto k
bK:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	a3 = gd
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn10723(m, al)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		cc = 0
		goto l
	}
	goto bN
bO:
	m.StepsLeft = b - 1
	gh = Fn10727(m, al, a2, am)
	a = m.M
	b = m.StepsLeft
	cb = 1
	gi = m.G1
	if gi == cb {
		cc = cb
		goto l
	}
	goto bP
bQ:
	cd = am
	goto k
W:
	gw = *(*int32)(unsafe.Add(a, _consts[3]))
	B = gw
	goto X
Y:
	m.StepsLeft = b - 1
	gy = Fn146(m, c, 10)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		f = c
		g = a5
		h = o
		i = B
		j = d
		k = 7
		goto a
	}
	an = gy
	goto Z
aa:
	gB = m.G1
	if gB == 2 {
		goto bR
	}
	ao = o
	a7 = B
	ap = an
bS:
	gJ = m.G1
	if gJ == 2 {
		goto bT
	}
	a8 = 0
bU:
	gQ = m.G1
	ce = 0
	if base.B2i32(gQ == ce)|base.B2i32(a8 == ce) != 0 {
		goto bV
	}
bW:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(a8 == 1) != 0 {
		goto bX
	}
bY:
	gV = m.G1
	if gV == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g5 = m.G1
	if g5 == 1 {
		f = c
		g = an
		h = o
		i = B
		j = d
		k = 8
		goto a
	}
	ba = ch
	goto ab
bR:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 12
	gF = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(a6)))
	gH = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	ao = gG
	a7 = gH
	ap = gI
	goto bS
n:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = cg
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ao
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = ap
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 12
	ch = 0
	goto m
bT:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	a8 = gP
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn10723(m, ao)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		cg = 0
		goto n
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	gT = Fn10727(m, ao, a7, ap)
	a = m.M
	b = m.StepsLeft
	cf = 1
	gU = m.G1
	if gU == cf {
		cg = cf
		goto n
	}
	goto bY
bZ:
	ch = ap
	goto m
ae:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(bb) < uint32(cl) {
		goto b0
	}
	bc = cl
b1:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = bc
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g8) < uint32(aq) {
		goto b3
	}
b4:
	ha = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = bc
	C = aq
	as = ha
	goto af
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb
	bc = bb
	goto b1
b3:
	cm = aq - 1
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if g9 != 10 {
		aq = cm
		goto b2
	}
	goto b4
ag:
	hc = m.G1
	if hc == 2 {
		goto b5
	}
	at = C
	be = ar
	bf = as
b6:
	hk = m.G1
	hl = m.G1
	if hl == 2 {
		goto b7
	}
	cn = 0
b8:
	if base.B2i32(hk == 0)|base.B2i32(cn == 0) != 0 {
		goto b9
	}
	cp = at
ca:
	hu = m.G1
	if hu == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hE = m.G1
	if hE == 1 {
		f = c
		g = ar
		h = C
		i = as
		j = d
		k = 9
		goto a
	}
	au = cq
	goto ah
b5:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 12
	hg = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(bd)))
	hi = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	at = hh
	be = hi
	bf = hj
	goto b6
cc:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = co
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = at
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bf
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 12
	cq = 0
	goto o
b7:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	cn = hr
	goto b8
b9:
	co = 0
	m.StepsLeft = b - 1
	hs = Fn9626(m, at, be, bf, co)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		goto cc
	}
	cp = hs
	goto ca
cb:
	cq = cp
	goto o
ai:
	cr = 1
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(cs) < uint32(C) {
		goto cd
	}
	bi = cr
ce:
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	cw = au + 1
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cw
	N = cw
	O = bi
	goto aj
cd:
	ct = C
	cu = cr
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = ct - 1
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	cv = base.B2i32(hG == 10) + cu
	if uint32(cs) < uint32(bh) {
		ct = bh
		cu = cv
		goto cf
	}
	bi = cv
	goto ce
ak:
	cx = 0
	hI = m.G1
	if hI == 2 {
		goto cg
	}
	bj = d
	bk = 25284858
	P = s
	cy = cx
ch:
	hR = m.G1
	if hR == 2 {
		goto ci
	}
	cz = cx
cj:
	hY = m.G1
	if hY == 0 {
		goto ck
	}
	bm = cy
cl:
	h0 = m.G1
	cA = 0
	if base.B2i32(h0 == cA)|base.B2i32(cz == cA) != 0 {
		goto cm
	}
	cB = P
cn:
	h3 = m.G1
	if h3 == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	id = m.G1
	if id == 1 {
		f = c
		g = au
		h = N
		i = O
		j = d
		k = 10
		goto a
	}
	bn = cC
	goto al
cg:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 16
	hM = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = *(*int32)(unsafe.Add(a, uint32(av)))
	hO = *(*int32)(unsafe.Add(a, uint32(av)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(av)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(av)+12))
	bj = hN
	bk = hO
	P = hP
	cy = hQ
	goto ch
cp:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = 0
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bj
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bm
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 16
	cC = 0
	goto p
ci:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	cz = hX
	goto cj
ck:
	hZ = m.G0
	bl = hZ - 16
	m.G0 = bl
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = P
	bm = bl
	goto cl
cm:
	m.StepsLeft = b - 1
	h1 = Fn9422(m, bj, bk, P)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto cp
	}
	cB = h1
	goto cn
co:
	m.G0 = bm + 16
	cC = cB
	goto p
am:
	m.StepsLeft = b - 1
	ig = Fn140(m, c, d, O, N)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		f = c
		g = bn
		h = N
		i = O
		j = d
		k = 11
		goto a
	}
	cD = ig
	goto an
ao:
	ij = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = ij
	goto ap
aq:
	m.StepsLeft = b - 1
	il = Fn146(m, c, R)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		f = c
		g = Q
		h = D
		i = ax
		j = d
		k = 12
		goto a
	}
	ay = il
	goto ar
as:
	io = m.G1
	if io == 2 {
		goto cq
	}
	az = D
	bp = Q
	bq = ay
cr:
	iw = m.G1
	if iw == 2 {
		goto cs
	}
	br = 0
ct:
	iD = m.G1
	cF = 0
	if base.B2i32(iD == cF)|base.B2i32(br == cF) != 0 {
		goto cu
	}
cv:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(br == 1) != 0 {
		goto cw
	}
cx:
	iI = m.G1
	if iI == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iS = m.G1
	if iS == 1 {
		f = ay
		g = Q
		h = D
		i = ax
		j = d
		k = 13
		goto a
	}
	goto at
cq:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 12
	is = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(bo)))
	iu = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	az = it
	bp = iu
	bq = iv
	goto cr
r:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = cH
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = az
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = bq
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 12
	goto q
cs:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	br = iC
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn10723(m, az)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		cH = 0
		goto r
	}
	goto cv
cw:
	m.StepsLeft = b - 1
	iG = Fn10727(m, az, bp, bq)
	a = m.M
	b = m.StepsLeft
	cG = 1
	iH = m.G1
	if iH == cG {
		cH = cG
		goto r
	}
	goto cx
au:
	iU = m.G1
	if iU == 2 {
		goto cy
	}
	bt = D
cz:
	i1 = m.G1
	i2 = m.G1
	if i2 == 2 {
		goto cA
	}
	cI = 0
cB:
	if base.B2i32(i1 == 0)|base.B2i32(cI == 0) != 0 {
		goto cC
	}
cD:
	ja = m.G1
	if ja == 0 {
		goto cE
	}
cF:
	jl = m.G1
	if jl == 1 {
		f = ay
		g = Q
		h = D
		i = ax
		j = d
		k = 14
		goto a
	}
	goto av
cy:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	bt = i0
	goto cz
cG:
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = 0
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	cJ = 4
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + cJ
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = bt
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + cJ
	goto cF
cA:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 4
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	cI = i8
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn5281(m, bt, 6, 10)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		goto cG
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bR, bS, bT, bU, bV, q, bW, bX, bY, bZ, b0, b1, b2, b3, i int32
	var K, v, r, aV, aW, aX, aY, b4, b5, b6, b7, b8, b9, ca, h, cb int32
	var cc, aZ, cd, d, e, ce, cf, a0, L, N, O, cg, a1, au, ch, ci int32
	var cj, ck, cl, y, cm, cn, co, cp, cq, z, av, a2, a3, P, cr, cs int32
	var ct, cu, cv, cw, cx, Q, cy, cz, a4, A, R, cA, B, cB, a5, a6 int32
	var cC, cD, aw, cE, S, a7, cF, cG, T, U, cH, cI, a8, cJ, a9, V int32
	var ba, bb, cK, bc, ax, ay, cL, cM, W, cN, cO, cP, bd, be, cQ, az int32
	var aA, aB, aC, cR, cS, cT, cU, cV, cW, C, cX, cY, cZ, bf, c0, c int32
	var c1, X, c2, bg, c3, aD, c4, c5, s, c6, Y, c7, g, c8, Z, c9 int32
	var bh, da, db, aa, dc, bi, ab, dd, w, de, aE, df, dg, dh, di, dj int32
	var D, dk, dl, dm, dn, do, E, aF, bj, bk, ac, dp, dq, dr, ds, dt int32
	var du, dv, ad, dw, dx, bl, F, ae, dy, G, dz, bm, bn, dA, dB, aG int32
	var dC, af, bo, dD, dE, ag, ah, dF, dG, bp, dH, bq, ai, br, bs, dI int32
	var bt, aH, aI, dJ, dK, aj, dL, dM, dN, bu, bv, dO, aJ, aK, aL, aM int32
	var dP, dQ, dR, dS, dT, dU, H, dV, dW, dX, bw, dY, f, dZ, aN, aO int32
	var d0, bx, d1, d2, t, d3, ak, d4, al, d5, by, bz, aP, d6, d7, d8 int32
	var am, d9, bA, bB, aQ, ea, an, eb, ec, ed, ao, ee, bC, bD, bE, I int32
	var ef, eg, eh, ei, ej, ek, el, em, ap, en, eo, ep, eq, er, es, et int32
	var aR, eu, bF, ev, ew, ex, bG, ey, aS, ez, bH, eA, eB, eC, eD, eE int32
	var bI, eF, eG, eH, eI, eJ, eK, aq, ar, J, as, eL, eM, eN, eO, eP int32
	var eQ, eR, eS, at, eT, eU, eV, eW, eX, eY, eZ, aT, e0, bJ, e1, e2 int32
	var e3, bK, e4, aU, e5, bL, e6, e7, e8, e9, fa, bM, fb, fc, fd, fe int32
	var ff, fg, fh, fi, bN, bO, fj, j, k, l, n, o, p, fk, fl, fm int32
	var fn, fo, fp, u, fq, fr, fs int32
	var bP, bQ int64
	x = 0
	bR = m.G1
	if bR == 2 {
		goto o
	}
	i = l0
	K = l1
	v = l2
	r = l3
	aV = x
	aW = x
	aX = x
	aY = x
p:
	b4 = m.G1
	if b4 == 2 {
		goto q
	}
	h = x
r:
	cb = m.G1
	if cb == 0 {
		goto s
	}
	d = aV
	e = aW
t:
	ce = m.G1
	if ce == 0 {
		goto u
	}
	L = v
	N = aX
	O = aY
v:
	cg = m.G1
	a1 = 0
	if base.B2i32(cg == a1)|base.B2i32(h == a1) != 0 {
		goto w
	}
	c = L
x:
	c1 = m.G1
	if c1 == 0 {
		goto y
	}
	X = K
z:
	c2 = m.G1
	if X != 0 {
		goto A
	}
	bg = 1
B:
	if bg != 0 {
		goto C
	}
D:
	fh = m.G1
	if fh == 0 {
		goto E
	}
i:
	fi = m.G1
	if fi != 0 {
		goto F
	}
	bN = 0
G:
	bO = bN
H:
	fj = m.G1
	if fj == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 32
	bV = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	bX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = bW
	K = b3
	v = bX
	r = bY
	aV = bZ
	aW = b0
	aX = b1
	aY = b2
	goto p
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = p
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = O
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 32
	m.StepsLeft = b
	return 0
q:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	h = ca
	goto r
s:
	cc = m.G0
	aZ = cc - 208
	m.G0 = aZ
	m.StepsLeft = b - 1
	cd = Fn12756(m, 5168)
	a = m.M
	b = m.StepsLeft
	d = cd
	e = aZ
	goto t
u:
	if d == 0 {
		goto J
	}
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = bP
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bP
	if v&67108864 != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = r
	cf = base.B2i32(v&503316480 == 268435456)
	if v&503316480 == 268435456 {
		goto M
	}
	a0 = v
N:
	L = e + 48
	N = cf
	O = a0
	goto v
J:
	*(*int32)(unsafe.Add(a, _consts[5])) = 48
	goto i
K:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto L
M:
	a0 = v | 67108864
	goto N
w:
	au = 0
	ch = m.G1
	if ch == 2 {
		goto O
	}
	z = K
	av = O
	a2 = L
	a3 = au
	P = au
P:
	cr = m.G1
	if cr == 2 {
		goto Q
	}
	Q = au
R:
	cy = m.G1
	if cy == 0 {
		goto S
	}
	A = a2
	R = a3
T:
	cA = m.G1
	if cA == 0 {
		goto U
	}
	B = R
V:
	cB = m.G1
	a5 = 0
	if base.B2i32(cB == a5)|base.B2i32(Q == a5) != 0 {
		goto W
	}
	aw = z
X:
	cE = m.G1
	if cE == 0 {
		V = aw
		ba = B
		bb = P
		goto Y
	}
	S = aw
	a7 = B
Z:
	cF = m.G1
	if cF == 0 {
		goto aa
	}
	T = a7
	U = P
ab:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(Q == 1) != 0 {
		goto ac
	}
	a9 = S
ad:
	V = a9
	ba = T
	bb = U
Y:
	cK = m.G1
	if cK == 0 {
		goto ae
	}
	ax = ba
	ay = bb
af:
	cL = m.G1
	if cL == 0 {
		goto ag
	}
	W = ax
ah:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(Q == 2) != 0 {
		goto ai
	}
	bd = W
aj:
	be = bd
ak:
	cQ = m.G1
	if cQ == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c0 = m.G1
	if c0 == 1 {
		j = i
		k = K
		l = L
		n = r
		o = N
		p = 0
		goto a
	}
	c = bf
	goto x
O:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 20
	cl = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(y)))
	cn = *(*int32)(unsafe.Add(a, uint32(y)+8))
	co = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = cm
	av = cq
	a2 = cn
	a3 = co
	P = cp
	goto P
b:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aC
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(C))) = az
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aB
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 20
	bf = 0
	goto j
Q:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	Q = cx
	goto R
S:
	cz = m.G0
	a4 = cz - 16
	m.G0 = a4
	A = a4
	R = 0
	goto T
U:
	if R != 0 {
		S = z
		a7 = R
		goto Z
	}
	B = A + 12
	goto V
W:
	a6 = 1
	m.StepsLeft = b - 1
	cC = Fn12567(m, z, B, 28749972, 28749976, a6)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == a6 {
		az = z
		aA = B
		aB = P
		aC = 0
		goto b
	}
	aw = cC
	goto X
aa:
	cG = *(*int32)(unsafe.Add(a, _consts[6]))
	T = A + 12
	U = cG
	goto ab
ac:
	m.StepsLeft = b - 1
	cI = Fn12594(m, S, T, 28749972, U)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cJ = m.G1
	if cJ == a8 {
		az = S
		aA = T
		aB = U
		aC = a8
		goto b
	}
	a9 = cI
	goto ad
ae:
	bc = -1
	ax = bc
	ay = base.B2i32(V != bc)
	goto af
ag:
	if ay != 0 {
		cM = *(*int32)(unsafe.Add(a, _consts[7]))
		W = cM
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 44
	be = ax
	goto ak
ai:
	m.StepsLeft = b - 1
	cO = Fn12548(m, V, W, av)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		az = V
		aA = W
		aB = ay
		aC = 2
		goto b
	}
	bd = cO
	goto aj
al:
	m.G0 = A + 16
	bf = be
	goto j
y:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	X = base.B2i32(c == -1)
	goto z
A:
	bg = c2
	goto B
C:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 1) != 0 {
		goto am
	}
	s = X
an:
	c6 = m.G1
	if c6 != 0 {
		goto ao
	}
	Y = base.B2i32(s != -1)
ap:
	c7 = m.G1
	if c7 == 0 {
		goto aq
	}
	g = Y
ar:
	c8 = m.G1
	if c8 == 0 {
		goto as
	}
	Z = s
at:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(h == 2) != 0 {
		goto au
	}
	aa = Z
av:
	dc = m.G1
	if dc == 0 {
		goto aw
	}
	ab = aa
c:
	dd = m.G1
	if dd == 0 {
		goto ax
	}
	w = ab
ay:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 3) != 0 {
		goto az
	}
	f = r
aA:
	dZ = m.G1
	if dZ == 0 {
		goto aB
	}
	aO = i
aC:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 4) != 0 {
		goto aD
	}
	t = w
aE:
	d3 = m.G1
	if d3 != 0 {
		goto aF
	}
	ak = base.B2i32(t == -1)
aG:
	d4 = m.G1
	if d4 == 0 {
		goto aH
	}
	al = ak
aI:
	d5 = m.G1
	if d5 == 0 {
		goto aJ
	}
	aP = al
aK:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(h == 5) != 0 {
		goto aL
	}
	am = aP
aM:
	d9 = m.G1
	if d9 == 0 {
		goto aN
	}
	bB = am
aO:
	aQ = bB
k:
	ea = m.G1
	if ea != 0 {
		goto aP
	}
	an = e - -64
aQ:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(h == 6) != 0 {
		goto aR
	}
	ao = an
aS:
	ee = m.G1
	if ee == 0 {
		goto aT
	}
	I = ao
d:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 7) != 0 {
		goto aU
	}
aV:
	aq = I
	ar = t
	J = f
	as = g
e:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(h == 8) != 0 {
		goto aW
	}
aX:
	goto D
am:
	aD = 1
	m.StepsLeft = b - 1
	c4 = Fn12481(m, c, aD, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == aD {
		j = i
		k = X
		l = c
		n = r
		o = N
		p = aD
		goto a
	}
	s = c4
	goto an
ao:
	Y = N
	goto ap
aq:
	if Y != 0 {
		g = base.B2i32(c < 3)
		goto ar
	}
	aq = i
	ar = s
	J = c
	as = Y
	goto e
as:
	if g != 0 {
		ab = s
		goto c
	}
	if s&1 != 0 {
		ab = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s | 1
	Z = e + 32
	goto at
au:
	bh = 2
	m.StepsLeft = b - 1
	da = Fn12481(m, c, bh, Z)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		j = i
		k = Z
		l = c
		n = r
		o = g
		p = bh
		goto a
	}
	aa = da
	goto av
aw:
	bi = base.B2i32(aa != -1)
	if aa != -1 {
		ab = bi
		goto c
	}
	aq = i
	ar = bi
	J = c
	as = g
	goto e
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	w = e + 16
	goto ay
az:
	aE = 0
	df = m.G1
	if df == 2 {
		goto aY
	}
	E = i
	aF = O
	bj = w
	bk = aE
	ac = aE
aZ:
	dp = m.G1
	if dp == 2 {
		goto a0
	}
	ad = aE
a1:
	dw = m.G1
	if dw == 0 {
		goto a2
	}
	F = bj
	ae = bk
a3:
	dy = m.G1
	if dy == 0 {
		goto a4
	}
	G = ae
a5:
	dz = m.G1
	bm = 0
	if base.B2i32(dz == bm)|base.B2i32(ad == bm) != 0 {
		goto a6
	}
	aG = E
a7:
	dC = m.G1
	if dC == 0 {
		ai = aG
		br = G
		bs = ac
		goto a8
	}
	af = aG
	bo = G
a9:
	dD = m.G1
	if dD == 0 {
		goto ba
	}
	ag = bo
	ah = ac
bb:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(ad == 1) != 0 {
		goto bc
	}
	bq = af
bd:
	ai = bq
	br = ag
	bs = ah
a8:
	dI = m.G1
	if dI == 0 {
		goto be
	}
	aH = br
	aI = bs
bf:
	dJ = m.G1
	if dJ == 0 {
		goto bg
	}
	aj = aH
bh:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(ad == 2) != 0 {
		goto bi
	}
	bu = aj
bj:
	bv = bu
bk:
	dO = m.G1
	if dO == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dY = m.G1
	if dY == 1 {
		j = i
		k = w
		l = c
		n = r
		o = g
		p = 3
		goto a
	}
	f = bw
	goto aA
aY:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 20
	dj = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	dl = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(D)+16))
	do = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = dk
	aF = do
	bj = dl
	bk = dm
	ac = dn
	goto aZ
f:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aM
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aJ
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aL
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	bw = 0
	goto l
a0:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	ad = dv
	goto a1
a2:
	dx = m.G0
	bl = dx - 16
	m.G0 = bl
	F = bl
	ae = 0
	goto a3
a4:
	if ae != 0 {
		af = E
		bo = ae
		goto a9
	}
	G = F + 12
	goto a5
a6:
	bn = 1
	m.StepsLeft = b - 1
	dA = Fn12567(m, E, G, 28749972, 28749976, bn)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == bn {
		aJ = E
		aK = G
		aL = ac
		aM = 0
		goto f
	}
	aG = dA
	goto a7
ba:
	dE = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = F + 12
	ah = dE
	goto bb
bc:
	m.StepsLeft = b - 1
	dG = Fn12594(m, af, ag, 28749972, ah)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dH = m.G1
	if dH == bp {
		aJ = af
		aK = ag
		aL = ah
		aM = bp
		goto f
	}
	bq = dG
	goto bd
be:
	bt = -1
	aH = bt
	aI = base.B2i32(ai != bt)
	goto bf
bg:
	if aI != 0 {
		dK = *(*int32)(unsafe.Add(a, _consts[7]))
		aj = dK
		goto bh
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 44
	bv = aH
	goto bk
bi:
	m.StepsLeft = b - 1
	dM = Fn12548(m, ai, aj, aF)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		aJ = ai
		aK = aj
		aL = aI
		aM = 2
		goto f
	}
	bu = dM
	goto bj
bl:
	m.G0 = F + 16
	bw = bv
	goto l
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	aN = base.B2i32(f != -1)
	if aN != 0 {
		aO = aN
		goto aC
	}
	aq = aN
	ar = w
	J = c
	as = g
	goto e
aD:
	bx = 1
	m.StepsLeft = b - 1
	d1 = Fn12481(m, f, bx, 0)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == bx {
		j = aO
		k = w
		l = c
		n = f
		o = g
		p = 4
		goto a
	}
	t = d1
	goto aE
aF:
	ak = aO
	goto aG
aH:
	if ak != 0 {
		I = ak
		goto d
	}
	al = base.B2i32(f < 3)
	goto aI
aJ:
	if al != 0 {
		aQ = al
		goto k
	}
	by = t & 1
	if by != 0 {
		aQ = by
		goto k
	}
	bz = t | 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	aP = bz
	goto aK
aL:
	m.StepsLeft = b - 1
	d7 = Fn12481(m, f, 2, e)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		j = aP
		k = t
		l = c
		n = f
		o = g
		p = 5
		goto a
	}
	am = d7
	goto aM
aN:
	bA = base.B2i32(am == -1)
	if am == -1 {
		I = bA
		goto d
	}
	bB = bA
	goto aO
aP:
	an = aQ
	goto aQ
aR:
	m.StepsLeft = b - 1
	ec = Fn12490(m, f, an)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = an
		k = t
		l = c
		n = f
		o = g
		p = 6
		goto a
	}
	ao = ec
	goto aS
aT:
	if ao == -1 {
		I = ao
		goto d
	}
	bC = -1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bC
	bQ = *(*int64)(unsafe.Add(a, uint32(e)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bQ << 3
	if bQ != 0 {
		goto bm
	}
	bD = 0
bn:
	*(*int32)(unsafe.Add(a, uint32(d)+1068)) = bD
	bE = 0
	base.MemoryFill(m, d+44, bE, int32(1024))
	base.MemoryFill(m, d+1072, bE, int32(4096))
	bO = d
	goto H
bm:
	bD = bC
	goto bn
aU:
	eg = m.G1
	if eg == 2 {
		goto bo
	}
	ap = c
bp:
	en = m.G1
	if en == 2 {
		goto bq
	}
	aR = 0
br:
	eu = m.G1
	bF = 0
	if base.B2i32(eu == bF)|base.B2i32(aR == bF) != 0 {
		goto bs
	}
bt:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(aR == 1) != 0 {
		goto bu
	}
	aS = ap
bv:
	ez = m.G1
	if ez == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eK = m.G1
	if eK == 1 {
		j = I
		k = t
		l = c
		n = f
		o = g
		p = 7
		goto a
	}
	goto aV
bo:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	ap = em
	goto bp
m:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bH
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bI = 4
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + bI
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = ap
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + bI
	goto g
bq:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aR = et
	goto br
bs:
	m.StepsLeft = b - 1
	Fn12592(m)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		bH = 0
		goto m
	}
	goto bt
bu:
	m.StepsLeft = b - 1
	ex = Fn12516(m, ap)
	a = m.M
	b = m.StepsLeft
	bG = 1
	ey = m.G1
	if ey == bG {
		bH = bG
		goto m
	}
	aS = ex
	goto bv
bw:
	if aS == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = aS
	goto g
aW:
	eM = m.G1
	if eM == 2 {
		goto bx
	}
	at = J
by:
	eT = m.G1
	if eT == 2 {
		goto bz
	}
	aT = 0
bA:
	e0 = m.G1
	bJ = 0
	if base.B2i32(e0 == bJ)|base.B2i32(aT == bJ) != 0 {
		goto bB
	}
bC:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aT == 1) != 0 {
		goto bD
	}
	aU = at
bE:
	e5 = m.G1
	if e5 == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fg = m.G1
	if fg == 1 {
		j = aq
		k = ar
		l = c
		n = J
		o = as
		p = 8
		goto a
	}
	goto aX
bx:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	at = eS
	goto by
n:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = bL
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	bM = 4
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + bM
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = at
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + bM
	goto h
bz:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	aT = eZ
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn12592(m)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		bL = 0
		goto n
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	e3 = Fn12516(m, at)
	a = m.M
	b = m.StepsLeft
	bK = 1
	e4 = m.G1
	if e4 == bK {
		bL = bK
		goto n
	}
	aU = e3
	goto bE
bF:
	if aU == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = aU
	goto h
E:
	m.StepsLeft = b - 1
	Fn12759(m, d)
	a = m.M
	b = m.StepsLeft
	goto i
F:
	bN = d
	goto G
I:
	m.G0 = e + 208
	m.StepsLeft = b
	return bO
}
func Fn672(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aX, aY, aZ, a0, a1, h, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, S, F, ay, az, T, G, o, p, k, l, bc, bd, be, bf, bg int32
	var bh, bi, n, bj, bk, ae, U, c, bl, aA, aB, aC, bm, bn, aD, bo int32
	var d, V, bp, af, bq, br, ag, bs, aE, bt, aF, bu, f, W, H, bv int32
	var bw, bx, g, by, I, bz, bA, aG, aH, X, ah, Y, bB, J, aI, ai int32
	var aj, ak, bC, bD, bE, aJ, aK, bF, aL, bG, D, bH, bI, al, bJ, e int32
	var Z, q, K, L, N, bK, bL, bM, bN, bO, bP, bQ, aM, aN, aO, bR int32
	var am, aP, an, bS, E, aa, bT, aQ, aR, O, ab, bU, aS, ao, r, s int32
	var bV, bW, bX, ac, bY, bZ, ad, aT, aU, ap, b0, aV, aW, P, Q, R int32
	var b1, aq, ar, as, at, au, av, aw, ax, b2, b3, b4, t, u, v, w int32
	var x, y, z, A, B, C, b5, b6, b7, b8, b9, ca, i, cb, cc, cd int32
	j = 0
	aX = m.G1
	if aX == 2 {
		goto d
	}
	S = l0
	F = l1
	ay = j
	az = j
	T = j
	G = j
	o = j
	p = j
	k = j
	l = j
e:
	bc = m.G1
	if bc == 2 {
		goto f
	}
	n = j
g:
	bj = m.G1
	if bj == 0 {
		goto h
	}
	U = ay
	c = az
i:
	bl = m.G1
	aA = 0
	if base.B2i32(bl == aA)|base.B2i32(n == aA) != 0 {
		goto j
	}
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	d = S
	V = U
m:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	f = F
	W = V
	H = T
q:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(n == 2) != 0 {
		goto r
	}
	g = G
s:
	by = m.G1
	if by != 0 {
		goto t
	}
	I = g & 3
u:
	bz = m.G1
	if bz == 0 {
		goto v
	}
	X = I
	ah = H
	Y = o
w:
	bB = m.G1
	if bB == 0 {
		goto x
	}
	aj = ah
	ak = p
y:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(n == 3) != 0 {
		goto z
	}
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	aJ = aj
	aK = ak
C:
	bF = m.G1
	if bF == 0 {
		goto D
	}
	e = X
	Z = aJ
	q = Y
	K = aK
	L = k
	N = l
E:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(n == 4) != 0 {
		goto F
	}
G:
	bM = m.G1
	if bM == 0 {
		goto H
	}
	am = d
	aP = f
	an = Z
I:
	bS = m.G1
	if bS == 0 {
		goto J
	}
	ao = am
	r = aP
	s = an
K:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(n == 5) != 0 {
		goto L
	}
	ac = ao
M:
	bY = m.G1
	if bY == 0 {
		goto N
	}
	aT = ac
	aU = r
	ap = s
O:
	b0 = m.G1
	if b0 == 0 {
		goto P
	}
Q:
	P = aT
	Q = aU
	R = ap
b:
	b1 = m.G1
	if b1 == 0 {
		goto R
	}
	aq = P
	ar = Q
	as = e
	at = R
	au = q
	av = K
	aw = L
	ax = N
c:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(n == 6) != 0 {
		goto S
	}
T:
	b4 = m.G1
	if b4 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 40
	a1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = a2
	F = bb
	ay = a3
	az = a4
	T = a5
	G = a6
	o = a7
	p = a8
	k = a9
	l = ba
	goto e
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = C
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = B
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 40
	m.StepsLeft = b
	return 0
f:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	n = bi
	goto g
h:
	bk = m.G0
	ae = bk - 32
	m.G0 = ae
	U = ae + 24
	c = ae
	goto i
j:
	aB = 0
	aC = 1
	m.StepsLeft = b - 1
	Fn650(m, U, S, aB, aC)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == aC {
		t = S
		u = F
		v = U
		w = T
		x = G
		y = o
		z = p
		A = k
		B = l
		C = aB
		goto a
	}
	goto k
l:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	bo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bo
	d = aD
	V = c + 24
	goto m
n:
	af = 1
	m.StepsLeft = b - 1
	Fn650(m, V, F, 0, af)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == af {
		t = d
		u = F
		v = V
		w = T
		x = G
		y = o
		z = p
		A = k
		B = l
		C = af
		goto a
	}
	goto o
p:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bs
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aF = 9
	bu = base.I32_div_u_s((aE+bt)*aF+8, aF)
	f = ag
	W = bu
	H = aE
	goto q
r:
	m.StepsLeft = b - 1
	bw = Fn651(m, W)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		t = d
		u = f
		v = W
		w = H
		x = G
		y = o
		z = p
		A = k
		B = l
		C = 2
		goto a
	}
	g = bw
	goto s
t:
	I = W
	goto u
v:
	if I != 0 {
		aq = d
		ar = f
		as = I
		at = H
		au = o
		av = p
		aw = k
		ax = l
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if bA&31 != 12 {
		aq = d
		ar = f
		as = I
		at = H
		au = o
		av = p
		aw = k
		ax = l
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aH = aG & -2
	X = aH
	ah = aH
	Y = aG
	goto w
x:
	J = ah
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = base.B2i32(J == 25615296)
	if J == 25615296 {
		aJ = J
		aK = aI
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if ai != 0 {
		J = ai
		goto V
	}
	aj = ai
	ak = aI
	goto y
z:
	m.StepsLeft = b - 1
	Fn5123(m, X, 25615296)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		t = d
		u = f
		v = X
		w = aj
		x = g
		y = Y
		z = ak
		A = k
		B = l
		C = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aL = g + 20
	if Y&1 == 0 {
		goto W
	}
	D = aL
X:
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	bH = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+12)) = uint16(bH)
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = 16
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = D
	Z = bJ
	q = D + al
	K = bI
	L = d + al
	N = f + al
	goto E
W:
	bG = *(*int32)(unsafe.Add(a, uint32(aL)))
	D = bG
	goto X
F:
	m.StepsLeft = b - 1
	Fn671(m, Z, K, L, N, q)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		t = d
		u = f
		v = e
		w = Z
		x = g
		y = q
		z = K
		A = L
		B = N
		C = 4
		goto a
	}
	goto G
H:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bN + bO
	bP = int32(*(*int16)(unsafe.Add(a, uint32(d)+12)))
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(f)+12)))
	aM = bP * bQ
	if aM <= 0 {
		goto Y
	}
	aN = 2
Z:
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = aO + bR
	aP = aO
	an = aM
	goto I
Y:
	aN = -2
	goto Z
J:
	E = am
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		aT = E
		aU = E
		ap = an
		goto O
	}
	aa = E - 1
	bT = *(*int32)(unsafe.Add(a, uint32(q+aa<<2)))
	if bT == 0 {
		E = aa
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	aQ = 1
	aR = e + 12
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = aQ - 1
	ab = aR + 4
	bU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bU == 0 {
		aQ = O
		aR = ab
		goto ab
	}
	if O == 0 {
		P = aa
		Q = O
		R = ab
		goto b
	}
	aS = aa + O + 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aS
	ao = aS
	r = O
	s = ab
	goto K
L:
	m.StepsLeft = b - 1
	bW = Fn656(m, e, r)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		t = ao
		u = r
		v = e
		w = s
		x = g
		y = q
		z = K
		A = L
		B = N
		C = 5
		goto a
	}
	ac = bW
	goto M
N:
	if ac == 0 {
		P = ac
		Q = r
		R = s
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = bZ << 2
	if ad == 0 {
		P = ad
		Q = r
		R = s
		goto b
	}
	base.MemoryCopy(m, q, s, ad)
	P = ad
	Q = r
	R = s
	goto b
P:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 1
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aV
	if ap <= aV {
		goto ac
	}
	aW = 1
ad:
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(aW)
	goto Q
ac:
	aW = -1
	goto ad
R:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 8
	m.G0 = c + 32
	m.StepsLeft = b
	return g
S:
	m.StepsLeft = b - 1
	Fn5124(m, g, 25242379)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		t = aq
		u = ar
		v = as
		w = at
		x = g
		y = au
		z = av
		A = aw
		B = ax
		C = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1033(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bo, dU, dV, dW, dX, dY, bZ, dZ, d0, d1, b0, cB, i, d2, d3, d4 int32
	var d5, d6, d7, d8, d, d9, ea, ag, eb, cC, b1, ec, ed, ee, ef, eg int32
	var b2, eh, ei, ej, ah, cD, cE, ek, el, em, en, eo, ep, eq, cF, er int32
	var es, et, b3, b4, eu, cG, cH, ev, ew, cI, ex, ey, ez, eA, eB, eC int32
	var eD, b5, eE, eF, eG, cJ, eH, j, eI, eJ, eK, eL, eM, eN, cK, eO int32
	var eP, bp, b6, eQ, eR, eS, eT, eU, eV, eW, eX, cL, b7, cM, eY, eZ int32
	var cN, e0, e1, e2, e3, e4, e5, e6, cO, e7, e8, e9, cP, cQ, fa, c int32
	var fb, cR, fc, fd, fe, ff, fg, ai, fh, fi, fj, fk, fl, z, p, bq int32
	var br, b8, fm, fn, fo, fp, fq, fr, fs, J, ft, cS, fu, fv, K, fw int32
	var cT, fx, fy, fz, fA, bs, fB, fC, fD, b9, fE, cU, fF, aj, ak, al int32
	var am, fG, fH, fI, fJ, fK, fL, an, fM, fN, fO, fP, fQ, cV, fR, fS int32
	var fT, fU, fV, ao, fW, fX, fY, fZ, f0, A, q, bt, bu, ca, f1, f2 int32
	var f3, f4, f5, f6, f7, L, f8, cW, f9, ga, N, gb, cX, gc, gd, ge int32
	var gf, bv, gg, gh, gi, cb, gj, cY, gk, ap, aq, ar, as, gl, gm, gn int32
	var gp, gq, gr, at, gs, gt, gu, gv, gw, cZ, gx, gy, gz, gA, gB, au int32
	var gC, gD, gE, gF, gG, B, r, bw, bx, cc, gH, gI, gJ, gK, gL, gM int32
	var gN, O, gO, c0, gP, gQ, P, gR, c1, gS, gT, gU, gV, by, gW, gX int32
	var gY, cd, gZ, c2, g0, av, aw, ax, ay, g1, g2, g3, g4, g5, g6, az int32
	var g7, g8, g9, ha, hb, c3, hc, hd, he, hf, hg, aA, hh, hi, hj, hk int32
	var hl, C, s, bz, bA, ce, hm, hn, ho, hp, hq, hr, hs, Q, ht, c4 int32
	var hu, hv, R, hw, c5, hx, hy, hz, hA, bB, hB, hC, hD, cf, hE, c6 int32
	var hF, aB, aC, aD, aE, hG, hH, hI, hJ, hK, hL, aF, hM, hN, hO, hP int32
	var hQ, c7, hR, hS, hT, hU, hV, aG, hW, hX, hY, hZ, h0, D, t, bC int32
	var bD, cg, h1, h2, h3, h4, h5, h6, h7, S, h8, c8, h9, ia, T, ib int32
	var c9, ic, id, ie, ig, bE, ih, ii, ij, ch, ik, da, il, aH, aI, aJ int32
	var aK, im, in, io, ip, iq, ir, aL, is, it, iu, iv, iw, db, ix, iy int32
	var iz, iA, iB, aM, iC, iD, iE, iF, iG, E, u, bF, bG, ci, iH, iI int32
	var iJ, iK, iL, iM, iN, U, iO, dc, iP, iQ, V, iR, dd, iS, iT, iU int32
	var iV, bH, iW, iX, iY, cj, iZ, de, i0, aN, aO, aP, aQ, i1, i2, i3 int32
	var i4, i5, i6, aR, i7, i8, i9, ja, jb, df, jc, jd, je, jf, jg, aS int32
	var jh, ji, jj, jk, jl, F, v, bI, bJ, ck, jm, jn, jo, jp, jq, jr int32
	var js, W, jt, dg, ju, jv, X, jw, dh, jx, jy, jz, jA, bK, jB, jC int32
	var jD, cl, jE, di, jF, aT, aU, aV, aW, jG, jH, jI, jJ, jK, jL, aX int32
	var jM, jN, jO, jP, jQ, cm, jR, jS, jT, jU, jV, aY, jW, jX, jY, jZ int32
	var j0, G, w, bL, bM, cn, j1, j2, j3, j4, j5, j6, j7, Y, j8, dj int32
	var j9, ka, Z, kb, dk, kc, kd, ke, kf, bN, kg, kh, ki, co, kj, dl int32
	var kk, aZ, a0, a1, a2, kl, km, kn, ko, kp, kq, a3, kr, ks, kt, ku int32
	var kv, dm, kw, kx, ky, kz, kA, a4, kB, kC, kD, kE, kF, H, x, bO int32
	var bP, cp, kG, kH, kI, kJ, kK, kL, kM, aa, kN, dn, kO, kP, ab, kQ int32
	var do, kR, kS, kT, kU, bQ, kV, kW, kX, cq, kY, dp, kZ, a5, a6, a7 int32
	var a8, k0, k1, k2, k3, k4, k5, a9, k6, k7, k8, k9, la, dq, lb, lc int32
	var ld, le, lf, ba, lg, lh, li, lj, lk, I, y, bR, bS, cr, ll, lm int32
	var ln, lo, lp, lq, lr, ac, ls, dr, lt, lu, ad, lv, ds, lw, lx, ly int32
	var lz, bT, lA, lB, lC, cs, lD, dt, lE, bb, bc, bd, be, lF, lG, lH int32
	var lI, lJ, lK, bf, lL, lM, lN, lO, lP, lQ, lR, bU, lS, lT, ae, lU int32
	var lV, lW, lX, lY, lZ, ct, l0, l1, l2, cu, cv, bV, l3, l4, l5, l6 int32
	var l7, l8, l9, cw, ma, du, mb, mc, bW, md, dv, me, mf, dw, dx, mg int32
	var mh, mi, mj, mk, ml, cx, mm, mn, mo, dy, mp, bg, mq, mr, dz, ms int32
	var mt, mu, mv, mw, mx, my, l, mz, mA, mB, mC, mD, mE, mF, cy, mG int32
	var dA, mH, mI, mJ, bh, dB, bX, dC, mK, dD, mL, mM, mN, dE, mO, mP int32
	var dF, mQ, mR, mS, mT, mU, dG, mV, mW, mX, mY, mZ, m0, m1, m2, bi int32
	var m3, m4, m5, bj, m6, m7, m8, m9, bk, na, nb, nc, bl, nd, ne, nf int32
	var ng, af, nh, ni, nj, bm, nk, nl, nm, nn, no, np, nq, nr, ns, nt int32
	var k, nu, nv, nw, nx, ny, nz, nA, n, nB, dH, dI, nC, nD, dJ, nE int32
	var nF, nG, nH, nI, nJ, nK, nL, dK, nM, nN, dL, nO, nP, dM, nQ, nR int32
	var dN, nS, nT, dO, nU, o, nV, nW, nX, nY, nZ, dP, n0, n1, n2, n3 int32
	var n4, n5, n6, n7, n8, n9, oa, ob, oc, od, bn, oe, of, og, oh, oi int32
	var oj, ok, bY, ol, om, dQ, on, oo, dR, op, oq, dS, or, cz, os, ot int32
	var ou, ov, ow, dT, ox, oy, oz, oA, oB, oC, e, f, g, h, oD, oE int32
	var oF, oG, oH, oI, cA, oJ, oK, oL int32
	bo = 0
	dU = m.G1
	if dU == 2 {
		goto G
	}
	b0 = bo
	cB = bo
	i = bo
H:
	d2 = m.G1
	if d2 == 2 {
		goto I
	}
	d = bo
J:
	d9 = m.G1
	if d9 == 0 {
		goto K
	}
	ag = cB
L:
	eb = m.G1
	cC = 0
	if base.B2i32(eb == cC)|base.B2i32(d == cC) != 0 {
		goto M
	}
	j = b0
N:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(d == 1) != 0 {
		goto O
	}
	c = ag
P:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 2) != 0 {
		goto Q
	}
R:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(d == 3) != 0 {
		goto S
	}
T:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(d == 4) != 0 {
		goto U
	}
V:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(d == 5) != 0 {
		goto W
	}
X:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(d == 6) != 0 {
		goto Y
	}
Z:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(d == 7) != 0 {
		goto aa
	}
ab:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(d == 8) != 0 {
		goto ac
	}
ad:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(d == 9) != 0 {
		goto ae
	}
af:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(d == 10) != 0 {
		goto ag
	}
ah:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(d == 11) != 0 {
		goto ai
	}
aj:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(d == 12) != 0 {
		goto ak
	}
	bU = j
al:
	lS = m.G1
	if lS == 0 {
		goto am
	}
	ae = i
an:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(d == 13) != 0 {
		goto ao
	}
	bg = bU
ap:
	mq = m.G1
	if mq == 0 {
		goto aq
	}
ar:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(d == 14) != 0 {
		goto as
	}
at:
	m1 = m.G1
	if m1 == 0 {
		goto au
	}
	bi = bg
av:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(d == 15) != 0 {
		goto aw
	}
	bj = ae
ax:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(d == 16) != 0 {
		goto ay
	}
az:
	m8 = m.G1
	if m8 == 0 {
		goto aA
	}
	bk = bi
aB:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(d == 17) != 0 {
		goto aC
	}
	bl = bj
aD:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(d == 18) != 0 {
		goto aE
	}
aF:
	nf = m.G1
	if nf == 0 {
		goto aG
	}
	af = bk
aH:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(d == 19) != 0 {
		goto aI
	}
	bm = bl
aJ:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(d == 20) != 0 {
		goto aK
	}
aL:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(d == 21) != 0 {
		goto aM
	}
aN:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(d == 22) != 0 {
		goto aO
	}
aP:
	m.StepsLeft = b
	return
G:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 12
	dY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	b0 = d1
	cB = dZ
	i = d0
	goto H
a:
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = h
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 4
	oI = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = f
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = g
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL + 12
	m.StepsLeft = b
	return
I:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d = d8
	goto J
K:
	ea = *(*int32)(unsafe.Add(a, _consts[8]))
	ag = ea
	goto L
M:
	b1 = 0
	ec = m.G1
	if ec == 2 {
		goto aQ
	}
	ah = 25281405
	cD = b1
	cE = b1
aR:
	ek = m.G1
	if ek == 2 {
		goto aS
	}
	cF = b1
aT:
	er = m.G1
	if er == 0 {
		goto aU
	}
	b3 = cD
	b4 = cE
aV:
	eu = m.G1
	cG = 0
	if base.B2i32(eu == cG)|base.B2i32(cF == cG) != 0 {
		goto aW
	}
	cI = ah
aX:
	ex = m.G1
	if ex == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eH = m.G1
	if eH == 1 {
		e = b0
		f = ag
		g = i
		h = 0
		goto a
	}
	j = cJ
	goto N
aQ:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 12
	eg = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(b2)))
	ei = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	ah = eh
	cD = ej
	cE = ei
	goto aR
aZ:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = cH
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ah
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b3
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 12
	cJ = 0
	goto p
aS:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	cF = eq
	goto aT
aU:
	m.StepsLeft = b - 1
	es = Fn12742(m, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	et = Fn4660(m)
	a = m.M
	b = m.StepsLeft
	b3 = es
	b4 = et
	goto aV
aW:
	cH = 0
	m.StepsLeft = b - 1
	ev = Fn10010(m, ah, b3, b4, cH)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto aZ
	}
	cI = ev
	goto aX
aY:
	cJ = cI
	goto p
O:
	eJ = m.G1
	if eJ == 2 {
		goto a0
	}
	bp = ag
	b6 = j
a1:
	eQ = m.G1
	eR = m.G1
	if eR == 2 {
		goto a2
	}
	cL = 0
a3:
	if base.B2i32(eQ == 0)|base.B2i32(cL == 0) != 0 {
		goto a4
	}
	cN = bp
a5:
	e0 = m.G1
	if e0 == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cQ = 1
	fa = m.G1
	if fa == cQ {
		e = j
		f = ag
		g = i
		h = cQ
		goto a
	}
	c = cP
	goto P
a0:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 8
	eN = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(cK)))
	eP = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	bp = eO
	b6 = eP
	goto a1
a7:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = b7
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = bp
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = b6
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 8
	cP = 0
	goto q
a2:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	cL = eX
	goto a3
a4:
	b7 = 0
	cM = 1
	m.StepsLeft = b - 1
	eY = Fn10776(m, bp, b6, b7, cM, b7)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == cM {
		goto a7
	}
	cN = eY
	goto a5
a6:
	cP = cN
	goto q
Q:
	cR = 0
	fc = m.G1
	if fc == 2 {
		goto a8
	}
	z = c
	p = 25253532
	bq = 745
	br = 1
	b8 = cR
a9:
	fm = m.G1
	if fm == 2 {
		goto ba
	}
	J = cR
bb:
	ft = m.G1
	cS = 0
	if base.B2i32(ft == cS)|base.B2i32(J == cS) != 0 {
		goto bc
	}
	K = b8
bd:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(J == 1) != 0 {
		goto be
	}
bf:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(J == 2) != 0 {
		goto bg
	}
	bs = z
bh:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(J == 3) != 0 {
		goto bi
	}
	b9 = p
bj:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(J == 4) != 0 {
		goto bk
	}
r:
	fP = m.G1
	if fP == 1 {
		e = j
		f = c
		g = i
		h = 2
		goto a
	}
	goto R
a8:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 20
	fg = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(ai)))
	fi = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	z = fh
	p = fl
	bq = fi
	br = fj
	b8 = fk
	goto a9
c:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = am
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = al
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 20
	goto r
ba:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	J = fs
	goto bb
bc:
	m.StepsLeft = b - 1
	fu = Fn10012(m, p)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		aj = z
		ak = p
		al = b8
		am = 0
		goto c
	}
	K = fu
	goto bd
be:
	m.StepsLeft = b - 1
	Fn10979(m, z, K, bq, br, 2)
	a = m.M
	b = m.StepsLeft
	cT = 1
	fx = m.G1
	if fx == cT {
		aj = z
		ak = p
		al = K
		am = cT
		goto c
	}
	goto bf
bg:
	m.StepsLeft = b - 1
	fz = Fn4449(m, z, 0, 10)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		aj = z
		ak = p
		al = K
		am = 2
		goto c
	}
	bs = fz
	goto bh
bi:
	m.StepsLeft = b - 1
	fC = Fn10012(m, p)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		aj = bs
		ak = p
		al = K
		am = 3
		goto c
	}
	b9 = fC
	goto bj
bk:
	cU = 1
	m.StepsLeft = b - 1
	Fn10979(m, bs, b9, bq, br, cU)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == cU {
		aj = bs
		ak = b9
		al = K
		am = 4
		goto c
	}
	goto r
S:
	cV = 0
	fR = m.G1
	if fR == 2 {
		goto bl
	}
	A = c
	q = 25239984
	bt = 746
	bu = -1
	ca = cV
bm:
	f1 = m.G1
	if f1 == 2 {
		goto bn
	}
	L = cV
bo:
	f8 = m.G1
	cW = 0
	if base.B2i32(f8 == cW)|base.B2i32(L == cW) != 0 {
		goto bp
	}
	N = ca
bq:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(L == 1) != 0 {
		goto br
	}
bs:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(L == 2) != 0 {
		goto bt
	}
	bv = A
bu:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(L == 3) != 0 {
		goto bv
	}
	cb = q
bw:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(L == 4) != 0 {
		goto bx
	}
s:
	gv = m.G1
	if gv == 1 {
		e = j
		f = c
		g = i
		h = 3
		goto a
	}
	goto T
bl:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 20
	fV = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(ao)))
	fX = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	f0 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	A = fW
	q = f0
	bt = fX
	bu = fY
	ca = fZ
	goto bm
d:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = as
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = ar
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 20
	goto s
bn:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	L = f7
	goto bo
bp:
	m.StepsLeft = b - 1
	f9 = Fn10012(m, q)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		ap = A
		aq = q
		ar = ca
		as = 0
		goto d
	}
	N = f9
	goto bq
br:
	m.StepsLeft = b - 1
	Fn10979(m, A, N, bt, bu, 2)
	a = m.M
	b = m.StepsLeft
	cX = 1
	gc = m.G1
	if gc == cX {
		ap = A
		aq = q
		ar = N
		as = cX
		goto d
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	ge = Fn4449(m, A, 0, 10)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		ap = A
		aq = q
		ar = N
		as = 2
		goto d
	}
	bv = ge
	goto bu
bv:
	m.StepsLeft = b - 1
	gh = Fn10012(m, q)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		ap = bv
		aq = q
		ar = N
		as = 3
		goto d
	}
	cb = gh
	goto bw
bx:
	cY = 1
	m.StepsLeft = b - 1
	Fn10979(m, bv, cb, bt, bu, cY)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == cY {
		ap = bv
		aq = cb
		ar = N
		as = 4
		goto d
	}
	goto s
U:
	cZ = 0
	gx = m.G1
	if gx == 2 {
		goto by
	}
	B = c
	r = 25254332
	bw = 747
	bx = -1
	cc = cZ
bz:
	gH = m.G1
	if gH == 2 {
		goto bA
	}
	O = cZ
bB:
	gO = m.G1
	c0 = 0
	if base.B2i32(gO == c0)|base.B2i32(O == c0) != 0 {
		goto bC
	}
	P = cc
bD:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(O == 1) != 0 {
		goto bE
	}
bF:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(O == 2) != 0 {
		goto bG
	}
	by = B
bH:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(O == 3) != 0 {
		goto bI
	}
	cd = r
bJ:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(O == 4) != 0 {
		goto bK
	}
t:
	ha = m.G1
	if ha == 1 {
		e = j
		f = c
		g = i
		h = 4
		goto a
	}
	goto V
by:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 20
	gB = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(au)))
	gD = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(au)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(au)+16))
	gG = *(*int32)(unsafe.Add(a, uint32(au)+4))
	B = gC
	r = gG
	bw = gD
	bx = gE
	cc = gF
	goto bz
e:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = ay
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(az))) = av
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = ax
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 20
	goto t
bA:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	O = gN
	goto bB
bC:
	m.StepsLeft = b - 1
	gP = Fn10012(m, r)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		av = B
		aw = r
		ax = cc
		ay = 0
		goto e
	}
	P = gP
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn10979(m, B, P, bw, bx, 2)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	gS = m.G1
	if gS == c1 {
		av = B
		aw = r
		ax = P
		ay = c1
		goto e
	}
	goto bF
bG:
	m.StepsLeft = b - 1
	gU = Fn4449(m, B, 0, 10)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		av = B
		aw = r
		ax = P
		ay = 2
		goto e
	}
	by = gU
	goto bH
bI:
	m.StepsLeft = b - 1
	gX = Fn10012(m, r)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		av = by
		aw = r
		ax = P
		ay = 3
		goto e
	}
	cd = gX
	goto bJ
bK:
	c2 = 1
	m.StepsLeft = b - 1
	Fn10979(m, by, cd, bw, bx, c2)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == c2 {
		av = by
		aw = cd
		ax = P
		ay = 4
		goto e
	}
	goto t
W:
	c3 = 0
	hc = m.G1
	if hc == 2 {
		goto bL
	}
	C = c
	s = 25196454
	bz = 748
	bA = -1
	ce = c3
bM:
	hm = m.G1
	if hm == 2 {
		goto bN
	}
	Q = c3
bO:
	ht = m.G1
	c4 = 0
	if base.B2i32(ht == c4)|base.B2i32(Q == c4) != 0 {
		goto bP
	}
	R = ce
bQ:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(Q == 1) != 0 {
		goto bR
	}
bS:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(Q == 2) != 0 {
		goto bT
	}
	bB = C
bU:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(Q == 3) != 0 {
		goto bV
	}
	cf = s
bW:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(Q == 4) != 0 {
		goto bX
	}
u:
	hP = m.G1
	if hP == 1 {
		e = j
		f = c
		g = i
		h = 5
		goto a
	}
	goto X
bL:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 20
	hg = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(aA)))
	hi = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	C = hh
	s = hl
	bz = hi
	bA = hj
	ce = hk
	goto bM
f:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = aE
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aB
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = aD
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 20
	goto u
bN:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	Q = hs
	goto bO
bP:
	m.StepsLeft = b - 1
	hu = Fn10012(m, s)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		aB = C
		aC = s
		aD = ce
		aE = 0
		goto f
	}
	R = hu
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn10979(m, C, R, bz, bA, 2)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	hx = m.G1
	if hx == c5 {
		aB = C
		aC = s
		aD = R
		aE = c5
		goto f
	}
	goto bS
bT:
	m.StepsLeft = b - 1
	hz = Fn4449(m, C, 0, 10)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		aB = C
		aC = s
		aD = R
		aE = 2
		goto f
	}
	bB = hz
	goto bU
bV:
	m.StepsLeft = b - 1
	hC = Fn10012(m, s)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		aB = bB
		aC = s
		aD = R
		aE = 3
		goto f
	}
	cf = hC
	goto bW
bX:
	c6 = 1
	m.StepsLeft = b - 1
	Fn10979(m, bB, cf, bz, bA, c6)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == c6 {
		aB = bB
		aC = cf
		aD = R
		aE = 4
		goto f
	}
	goto u
Y:
	c7 = 0
	hR = m.G1
	if hR == 2 {
		goto bY
	}
	D = c
	t = 25191415
	bC = 749
	bD = -1
	cg = c7
bZ:
	h1 = m.G1
	if h1 == 2 {
		goto b0
	}
	S = c7
b1:
	h8 = m.G1
	c8 = 0
	if base.B2i32(h8 == c8)|base.B2i32(S == c8) != 0 {
		goto b2
	}
	T = cg
b3:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(S == 1) != 0 {
		goto b4
	}
b5:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(S == 2) != 0 {
		goto b6
	}
	bE = D
b7:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(S == 3) != 0 {
		goto b8
	}
	ch = t
b9:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(S == 4) != 0 {
		goto ca
	}
v:
	iv = m.G1
	if iv == 1 {
		e = j
		f = c
		g = i
		h = 6
		goto a
	}
	goto Z
bY:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 20
	hV = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = *(*int32)(unsafe.Add(a, uint32(aG)))
	hX = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	h0 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	D = hW
	t = h0
	bC = hX
	bD = hY
	cg = hZ
	goto bZ
g:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = aK
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aH
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = aJ
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 20
	goto v
b0:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	S = h7
	goto b1
b2:
	m.StepsLeft = b - 1
	h9 = Fn10012(m, t)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		aH = D
		aI = t
		aJ = cg
		aK = 0
		goto g
	}
	T = h9
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn10979(m, D, T, bC, bD, 2)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	ic = m.G1
	if ic == c9 {
		aH = D
		aI = t
		aJ = T
		aK = c9
		goto g
	}
	goto b5
b6:
	m.StepsLeft = b - 1
	ie = Fn4449(m, D, 0, 10)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		aH = D
		aI = t
		aJ = T
		aK = 2
		goto g
	}
	bE = ie
	goto b7
b8:
	m.StepsLeft = b - 1
	ii = Fn10012(m, t)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		aH = bE
		aI = t
		aJ = T
		aK = 3
		goto g
	}
	ch = ii
	goto b9
ca:
	da = 1
	m.StepsLeft = b - 1
	Fn10979(m, bE, ch, bC, bD, da)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == da {
		aH = bE
		aI = ch
		aJ = T
		aK = 4
		goto g
	}
	goto v
aa:
	db = 0
	ix = m.G1
	if ix == 2 {
		goto cb
	}
	E = c
	u = 25191228
	bF = 750
	bG = -1
	ci = db
cc:
	iH = m.G1
	if iH == 2 {
		goto cd
	}
	U = db
ce:
	iO = m.G1
	dc = 0
	if base.B2i32(iO == dc)|base.B2i32(U == dc) != 0 {
		goto cf
	}
	V = ci
cg:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(U == 1) != 0 {
		goto ch
	}
ci:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(U == 2) != 0 {
		goto cj
	}
	bH = E
ck:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(U == 3) != 0 {
		goto cl
	}
	cj = u
cm:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(U == 4) != 0 {
		goto cn
	}
w:
	ja = m.G1
	if ja == 1 {
		e = j
		f = c
		g = i
		h = 7
		goto a
	}
	goto ab
cb:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 20
	iB = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(aM)))
	iD = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	iG = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	E = iC
	u = iG
	bF = iD
	bG = iE
	ci = iF
	goto cc
h:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = aQ
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 4
	i6 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aN
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = aP
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 20
	goto w
cd:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	U = iN
	goto ce
cf:
	m.StepsLeft = b - 1
	iP = Fn10012(m, u)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		aN = E
		aO = u
		aP = ci
		aQ = 0
		goto h
	}
	V = iP
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn10979(m, E, V, bF, bG, 2)
	a = m.M
	b = m.StepsLeft
	dd = 1
	iS = m.G1
	if iS == dd {
		aN = E
		aO = u
		aP = V
		aQ = dd
		goto h
	}
	goto ci
cj:
	m.StepsLeft = b - 1
	iU = Fn4449(m, E, 0, 10)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		aN = E
		aO = u
		aP = V
		aQ = 2
		goto h
	}
	bH = iU
	goto ck
cl:
	m.StepsLeft = b - 1
	iX = Fn10012(m, u)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		aN = bH
		aO = u
		aP = V
		aQ = 3
		goto h
	}
	cj = iX
	goto cm
cn:
	de = 1
	m.StepsLeft = b - 1
	Fn10979(m, bH, cj, bF, bG, de)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == de {
		aN = bH
		aO = cj
		aP = V
		aQ = 4
		goto h
	}
	goto w
ac:
	df = 0
	jc = m.G1
	if jc == 2 {
		goto co
	}
	F = c
	v = 25238083
	bI = 751
	bJ = 1
	ck = df
cp:
	jm = m.G1
	if jm == 2 {
		goto cq
	}
	W = df
cr:
	jt = m.G1
	dg = 0
	if base.B2i32(jt == dg)|base.B2i32(W == dg) != 0 {
		goto cs
	}
	X = ck
ct:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(W == 1) != 0 {
		goto cu
	}
cv:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(W == 2) != 0 {
		goto cw
	}
	bK = F
cx:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(W == 3) != 0 {
		goto cy
	}
	cl = v
cz:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(W == 4) != 0 {
		goto cA
	}
x:
	jP = m.G1
	if jP == 1 {
		e = j
		f = c
		g = i
		h = 8
		goto a
	}
	goto ad
co:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 20
	jg = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(jg)))
	jh = *(*int32)(unsafe.Add(a, uint32(aS)))
	ji = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	jk = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	jl = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	F = jh
	v = jl
	bI = ji
	bJ = jj
	ck = jk
	goto cp
i:
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = aW
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 4
	jL = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aT
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = aV
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 20
	goto x
cq:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	W = js
	goto cr
cs:
	m.StepsLeft = b - 1
	ju = Fn10012(m, v)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		aT = F
		aU = v
		aV = ck
		aW = 0
		goto i
	}
	X = ju
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn10979(m, F, X, bI, bJ, 2)
	a = m.M
	b = m.StepsLeft
	dh = 1
	jx = m.G1
	if jx == dh {
		aT = F
		aU = v
		aV = X
		aW = dh
		goto i
	}
	goto cv
cw:
	m.StepsLeft = b - 1
	jz = Fn4449(m, F, 0, 10)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		aT = F
		aU = v
		aV = X
		aW = 2
		goto i
	}
	bK = jz
	goto cx
cy:
	m.StepsLeft = b - 1
	jC = Fn10012(m, v)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		aT = bK
		aU = v
		aV = X
		aW = 3
		goto i
	}
	cl = jC
	goto cz
cA:
	di = 1
	m.StepsLeft = b - 1
	Fn10979(m, bK, cl, bI, bJ, di)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == di {
		aT = bK
		aU = cl
		aV = X
		aW = 4
		goto i
	}
	goto x
ae:
	cm = 0
	jR = m.G1
	if jR == 2 {
		goto cB
	}
	G = c
	w = 25177256
	bL = 752
	bM = cm
	cn = cm
cC:
	j1 = m.G1
	if j1 == 2 {
		goto cD
	}
	Y = cm
cE:
	j8 = m.G1
	dj = 0
	if base.B2i32(j8 == dj)|base.B2i32(Y == dj) != 0 {
		goto cF
	}
	Z = cn
cG:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(Y == 1) != 0 {
		goto cH
	}
cI:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(Y == 2) != 0 {
		goto cJ
	}
	bN = G
cK:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(Y == 3) != 0 {
		goto cL
	}
	co = w
cM:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(Y == 4) != 0 {
		goto cN
	}
y:
	ku = m.G1
	if ku == 1 {
		e = j
		f = c
		g = i
		h = 9
		goto a
	}
	goto af
cB:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 20
	jV = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(aY)))
	jX = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	j0 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	G = jW
	w = j0
	bL = jX
	bM = jY
	cn = jZ
	goto cC
j:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = a2
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 4
	kq = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = a1
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 20
	goto y
cD:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	Y = j7
	goto cE
cF:
	m.StepsLeft = b - 1
	j9 = Fn10012(m, w)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		aZ = G
		a0 = w
		a1 = cn
		a2 = 0
		goto j
	}
	Z = j9
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn10979(m, G, Z, bL, bM, 2)
	a = m.M
	b = m.StepsLeft
	dk = 1
	kc = m.G1
	if kc == dk {
		aZ = G
		a0 = w
		a1 = Z
		a2 = dk
		goto j
	}
	goto cI
cJ:
	m.StepsLeft = b - 1
	ke = Fn4449(m, G, 0, 10)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		aZ = G
		a0 = w
		a1 = Z
		a2 = 2
		goto j
	}
	bN = ke
	goto cK
cL:
	m.StepsLeft = b - 1
	kh = Fn10012(m, w)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		aZ = bN
		a0 = w
		a1 = Z
		a2 = 3
		goto j
	}
	co = kh
	goto cM
cN:
	dl = 1
	m.StepsLeft = b - 1
	Fn10979(m, bN, co, bL, bM, dl)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == dl {
		aZ = bN
		a0 = co
		a1 = Z
		a2 = 4
		goto j
	}
	goto y
ag:
	dm = 0
	kw = m.G1
	if kw == 2 {
		goto cO
	}
	H = c
	x = 25253487
	bO = 753
	bP = 1
	cp = dm
cP:
	kG = m.G1
	if kG == 2 {
		goto cQ
	}
	aa = dm
cR:
	kN = m.G1
	dn = 0
	if base.B2i32(kN == dn)|base.B2i32(aa == dn) != 0 {
		goto cS
	}
	ab = cp
cT:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(aa == 1) != 0 {
		goto cU
	}
cV:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(aa == 2) != 0 {
		goto cW
	}
	bQ = H
cX:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(aa == 3) != 0 {
		goto cY
	}
	cq = x
cZ:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(aa == 4) != 0 {
		goto c0
	}
z:
	k9 = m.G1
	if k9 == 1 {
		e = j
		f = c
		g = i
		h = 10
		goto a
	}
	goto ah
cO:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 20
	kA = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(a4)))
	kC = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	kD = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	kE = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	kF = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	H = kB
	x = kF
	bO = kC
	bP = kD
	cp = kE
	goto cP
k:
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = a8
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 4
	k5 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a5
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = a7
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 20
	goto z
cQ:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	aa = kM
	goto cR
cS:
	m.StepsLeft = b - 1
	kO = Fn10012(m, x)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		a5 = H
		a6 = x
		a7 = cp
		a8 = 0
		goto k
	}
	ab = kO
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn10979(m, H, ab, bO, bP, 2)
	a = m.M
	b = m.StepsLeft
	do = 1
	kR = m.G1
	if kR == do {
		a5 = H
		a6 = x
		a7 = ab
		a8 = do
		goto k
	}
	goto cV
cW:
	m.StepsLeft = b - 1
	kT = Fn4449(m, H, 0, 10)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		a5 = H
		a6 = x
		a7 = ab
		a8 = 2
		goto k
	}
	bQ = kT
	goto cX
cY:
	m.StepsLeft = b - 1
	kW = Fn10012(m, x)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		a5 = bQ
		a6 = x
		a7 = ab
		a8 = 3
		goto k
	}
	cq = kW
	goto cZ
c0:
	dp = 1
	m.StepsLeft = b - 1
	Fn10979(m, bQ, cq, bO, bP, dp)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == dp {
		a5 = bQ
		a6 = cq
		a7 = ab
		a8 = 4
		goto k
	}
	goto z
ai:
	dq = 0
	lb = m.G1
	if lb == 2 {
		goto c1
	}
	I = c
	y = 25253514
	bR = 754
	bS = 1
	cr = dq
c2:
	ll = m.G1
	if ll == 2 {
		goto c3
	}
	ac = dq
c4:
	ls = m.G1
	dr = 0
	if base.B2i32(ls == dr)|base.B2i32(ac == dr) != 0 {
		goto c5
	}
	ad = cr
c6:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(ac == 1) != 0 {
		goto c7
	}
c8:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(ac == 2) != 0 {
		goto c9
	}
	bT = I
da:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(ac == 3) != 0 {
		goto db
	}
	cs = y
dc:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(ac == 4) != 0 {
		goto dd
	}
A:
	lO = m.G1
	if lO == 1 {
		e = j
		f = c
		g = i
		h = 11
		goto a
	}
	goto aj
c1:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 20
	lf = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(lf)))
	lg = *(*int32)(unsafe.Add(a, uint32(ba)))
	lh = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	li = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	lj = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	lk = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	I = lg
	y = lk
	bR = lh
	bS = li
	cr = lj
	goto c2
l:
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = be
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 4
	lK = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bb
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = bd
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 20
	goto A
c3:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 4
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ac = lr
	goto c4
c5:
	m.StepsLeft = b - 1
	lt = Fn10012(m, y)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		bb = I
		bc = y
		bd = cr
		be = 0
		goto l
	}
	ad = lt
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn10979(m, I, ad, bR, bS, 2)
	a = m.M
	b = m.StepsLeft
	ds = 1
	lw = m.G1
	if lw == ds {
		bb = I
		bc = y
		bd = ad
		be = ds
		goto l
	}
	goto c8
c9:
	m.StepsLeft = b - 1
	ly = Fn4449(m, I, 0, 10)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		bb = I
		bc = y
		bd = ad
		be = 2
		goto l
	}
	bT = ly
	goto da
db:
	m.StepsLeft = b - 1
	lB = Fn10012(m, y)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		bb = bT
		bc = y
		bd = ad
		be = 3
		goto l
	}
	cs = lB
	goto dc
dd:
	dt = 1
	m.StepsLeft = b - 1
	Fn10979(m, bT, cs, bR, bS, dt)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == dt {
		bb = bT
		bc = cs
		bd = ad
		be = 4
		goto l
	}
	goto A
ak:
	m.StepsLeft = b - 1
	lQ = Fn10011(m, 25217697, 21)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		e = j
		f = c
		g = i
		h = 12
		goto a
	}
	bU = lQ
	goto al
am:
	lT = *(*int32)(unsafe.Add(a, _consts[8]))
	ae = lT
	goto an
ao:
	lV = m.G1
	if lV == 2 {
		goto de
	}
	cu = c
	cv = bU
	bV = ae
df:
	l3 = m.G1
	if l3 == 2 {
		goto dg
	}
	cw = 0
dh:
	ma = m.G1
	du = 0
	if base.B2i32(ma == du)|base.B2i32(cw == du) != 0 {
		goto di
	}
	bW = bV
dj:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(cw == 1) != 0 {
		goto dk
	}
dl:
	mf = m.G1
	if mf == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mp = m.G1
	if mp == 1 {
		e = bU
		f = c
		g = ae
		h = 13
		goto a
	}
	bg = dy
	goto ap
de:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 12
	lZ = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l0 = *(*int32)(unsafe.Add(a, uint32(ct)))
	l1 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	l2 = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cu = l0
	cv = l1
	bV = l2
	goto df
C:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = dx
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 4
	ml = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cu
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = dw
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 12
	dy = 0
	goto B
dg:
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	cw = l9
	goto dh
di:
	m.StepsLeft = b - 1
	mb = Fn4438(m, cu, cv, bV)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		dw = bV
		dx = 0
		goto C
	}
	bW = mb
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn11136(m, bW)
	a = m.M
	b = m.StepsLeft
	dv = 1
	me = m.G1
	if me == dv {
		dw = bW
		dx = dv
		goto C
	}
	goto dl
dm:
	dy = bW
	goto B
aq:
	*(*int32)(unsafe.Add(a, _consts[9])) = bg
	goto ar
as:
	dz = 0
	ms = m.G1
	if ms == 2 {
		goto dn
	}
	l = bg
do:
	mz = m.G1
	if mz == 2 {
		goto dp
	}
	cy = dz
dq:
	mG = m.G1
	if mG != 0 {
		goto dr
	}
	dA = base.B2i32(l == 0)
ds:
	mH = m.G1
	if mH == 0 {
		goto dt
	}
du:
	mK = m.G1
	dD = 0
	if base.B2i32(mK == dD)|base.B2i32(cy == dD) != 0 {
		goto dv
	}
dw:
	mM = m.G1
	if mM == 0 {
		goto D
	}
m:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(cy == 1) != 0 {
		goto dx
	}
dy:
	mP = m.G1
	if mP == 0 {
		goto dz
	}
D:
	m0 = m.G1
	if m0 == 1 {
		e = bg
		f = c
		g = ae
		h = 14
		goto a
	}
	goto at
dn:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv - 4
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	l = my
	goto do
E:
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = dF
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	dG = 4
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU + dG
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = l
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + dG
	goto D
dp:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 4
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	cy = mF
	goto dq
dr:
	dA = dz
	goto ds
dt:
	if dA != 0 {
		goto m
	}
	if l&3 != 0 {
		goto m
	}
	mI = *(*int32)(unsafe.Add(a, uint32(l)))
	if mI&31 != 2 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l+68))) = -1
	mJ = *(*int32)(unsafe.Add(a, uint32(l)))
	bh = mJ
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = bh | 131072
	if bh != dB {
		goto dB
	}
dC:
	goto du
dB:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if bh == bX {
		goto dD
	}
	dC = bX
dE:
	*(*int32)(unsafe.Add(a, uint32(l))) = dC
	if bh != bX {
		bh = bX
		goto dA
	}
	goto dC
dD:
	dC = dB
	goto dE
dv:
	m.StepsLeft = b - 1
	Fn4407(m, l, 5045, -1)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		dF = 0
		goto E
	}
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn5086(m, l, 2)
	a = m.M
	b = m.StepsLeft
	dE = 1
	mO = m.G1
	if mO == dE {
		dF = dE
		goto E
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m2 = *(*int32)(unsafe.Add(a, _consts[9]))
	bi = m2
	goto av
aw:
	m.StepsLeft = b - 1
	m4 = Fn10011(m, 25265758, 4)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		e = bi
		f = c
		g = ae
		h = 15
		goto a
	}
	bj = m4
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4485(m, bi, bj, 755, 0)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		e = bi
		f = c
		g = bj
		h = 16
		goto a
	}
	goto az
aA:
	m9 = *(*int32)(unsafe.Add(a, _consts[9]))
	bk = m9
	goto aB
aC:
	m.StepsLeft = b - 1
	nb = Fn10011(m, 25186409, 7)
	a = m.M
	b = m.StepsLeft
	nc = m.G1
	if nc == 1 {
		e = bk
		f = c
		g = bj
		h = 17
		goto a
	}
	bl = nb
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4485(m, bk, bl, 756, 0)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		e = bk
		f = c
		g = bl
		h = 18
		goto a
	}
	goto aF
aG:
	ng = *(*int32)(unsafe.Add(a, _consts[9]))
	af = ng
	goto aH
aI:
	m.StepsLeft = b - 1
	ni = Fn10011(m, 25285918, 18)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		e = af
		f = c
		g = bl
		h = 19
		goto a
	}
	bm = ni
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4485(m, af, bm, 757, 0)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		e = af
		f = c
		g = bm
		h = 20
		goto a
	}
	goto aL
aM:
	nn = m.G1
	if nn == 2 {
		goto dF
	}
	k = c
dG:
	nu = m.G1
	if nu == 2 {
		goto dH
	}
	n = 0
dI:
	nB = m.G1
	dH = 0
	if base.B2i32(nB == dH)|base.B2i32(n == dH) != 0 {
		goto dJ
	}
dK:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(n == 1) != 0 {
		goto dL
	}
dM:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(n == 2) != 0 {
		goto dN
	}
dO:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(n == 3) != 0 {
		goto dP
	}
dQ:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(n == 4) != 0 {
		goto dR
	}
dS:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(n == 5) != 0 {
		goto dT
	}
dU:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(n == 6) != 0 {
		goto dV
	}
dW:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(n == 7) != 0 {
		goto dX
	}
dY:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(n == 8) != 0 {
		goto dZ
	}
d0:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(n == 9) != 0 {
		goto d1
	}
F:
	n5 = m.G1
	if n5 == 1 {
		e = af
		f = c
		g = bm
		h = 21
		goto a
	}
	goto aN
dF:
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq - 4
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	k = nt
	goto dG
b:
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = o
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	dP = 4
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ + dP
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = k
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + dP
	goto F
dH:
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx - 4
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	n = nA
	goto dI
dJ:
	dI = 0
	m.StepsLeft = b - 1
	Fn4494(m, k, 25195353, 722, dI)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		o = dI
		goto b
	}
	goto dK
dL:
	m.StepsLeft = b - 1
	Fn4494(m, k, 25176815, 723, 0)
	a = m.M
	b = m.StepsLeft
	dJ = 1
	nE = m.G1
	if nE == dJ {
		o = dJ
		goto b
	}
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn4494(m, k, 25222312, 724, 0)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		o = 2
		goto b
	}
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn4494(m, k, 25221360, 725, 0)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		o = 3
		goto b
	}
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn4494(m, k, 25176858, 726, 0)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		o = 4
		goto b
	}
	goto dS
dT:
	dK = 1
	m.StepsLeft = b - 1
	Fn4494(m, k, 25269702, 727, dK)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == dK {
		o = 5
		goto b
	}
	goto dU
dV:
	dL = 1
	m.StepsLeft = b - 1
	Fn4494(m, k, 25266734, 728, dL)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == dL {
		o = 6
		goto b
	}
	goto dW
dX:
	dM = 1
	m.StepsLeft = b - 1
	Fn4494(m, k, 25246801, 729, dM)
	a = m.M
	b = m.StepsLeft
	nQ = m.G1
	if nQ == dM {
		o = 7
		goto b
	}
	goto dY
dZ:
	dN = 1
	m.StepsLeft = b - 1
	Fn4494(m, k, 25286094, 730, dN)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == dN {
		o = 8
		goto b
	}
	goto d0
d1:
	dO = 1
	m.StepsLeft = b - 1
	Fn4494(m, k, 25232172, 731, dO)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == dO {
		o = 9
		goto b
	}
	goto F
aO:
	n7 = m.G1
	if n7 == 2 {
		goto d2
	}
	bn = c
d3:
	oe = m.G1
	if oe == 2 {
		goto d4
	}
	bY = 0
d5:
	ol = m.G1
	if ol == 0 {
		goto d6
	}
d7:
	om = m.G1
	dQ = 0
	if base.B2i32(om == dQ)|base.B2i32(bY == dQ) != 0 {
		goto d8
	}
d9:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(bY == 1) != 0 {
		goto ea
	}
eb:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(bY == 2) != 0 {
		goto ec
	}
n:
	oC = m.G1
	if oC == 1 {
		e = af
		f = c
		g = bm
		h = 22
		goto a
	}
	goto aP
d2:
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa - 4
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	bn = od
	goto d3
o:
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = cz
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	dT = 4
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow + dT
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = bn
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB + dT
	goto n
d4:
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh - 4
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	bY = ok
	goto d5
d6:
	m.StepsLeft = b - 1
	Fn7282(m, 1)
	a = m.M
	b = m.StepsLeft
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn4494(m, bn, 25222789, 771, 2)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		cz = 0
		goto o
	}
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn4494(m, bn, 25239965, 772, 4)
	a = m.M
	b = m.StepsLeft
	dR = 1
	op = m.G1
	if op == dR {
		cz = dR
		goto o
	}
	goto eb
ec:
	dS = 2
	m.StepsLeft = b - 1
	Fn4494(m, bn, 25198198, 773, dS)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		cz = dS
		goto o
	}
	goto n
	goto n
}
func Fn1074(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, bt, bu, bv, bw, bx, u, by, bz, bA, bB, bC, bD, bE, b, d int32
	var aN, aO, ai, F, j, bF, bG, bH, bI, bJ, bK, bL, g, bM, bN, v int32
	var G, bO, aj, bP, bQ, aP, R, bR, ak, aQ, bS, bT, al, aR, bU, bV int32
	var am, aS, bW, bX, aT, S, bY, an, T, U, V, bZ, aU, b0, aV, b1 int32
	var b2, b3, aW, aX, ao, ap, h, b4, aY, W, H, b5, y, b6, aq, b7 int32
	var b8, I, b9, ar, aZ, a0, a1, ca, as, a2, at, X, Y, J, K, cb int32
	var cc, cd, au, ce, av, Z, a3, L, aw, cf, z, aa, a4, a5, a6, a7 int32
	var A, B, N, f, i, cg, a8, a9, ba, ch, bb, ab, ax, e, ay, ci int32
	var cj, ck, bc, bd, az, aA, k, cl, be, O, ac, cm, bf, cn, bg, co int32
	var cp, ad, cq, bh, bi, cr, aB, bj, aC, ae, af, P, cs, ct, cu, cv int32
	var ag, aD, aE, cw, C, aF, bk, bl, D, E, Q, cx, cy, aG, aH, aI int32
	var aJ, aK, aL, cz, cA, ah, cB, cC, cD, bm, bn, bo, bp, bq, br, bs int32
	var cE, cF, aM, cG, cH, cI, l, n, o, p, q, r, s, t, cJ, cK int32
	var cL, cM, cN, cO, w, cP, cQ, cR int32
	var cS, cT int64
	_ = ct
	x = 0
	bt = m.G1
	if bt == 2 {
		goto h
	}
	b = l0
	d = l1
	aN = x
	aO = x
	ai = x
	F = x
	j = x
i:
	bF = m.G1
	if bF == 2 {
		goto j
	}
	g = x
k:
	bM = m.G1
	if bM == 0 {
		goto l
	}
	U = aN
	V = aO
m:
	bZ = m.G1
	if U != 0 {
		goto n
	}
	aU = 1
o:
	if aU != 0 {
		goto p
	}
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	ao = U
	ap = V
	h = ai
s:
	b4 = m.G1
	if b4 == 0 {
		goto t
	}
	W = ao
	H = ap
u:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	y = F
w:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	I = H
y:
	b9 = m.G1
	if b9 == 0 {
		goto z
	}
	a0 = I
	a1 = y
A:
	ca = m.G1
	if ca == 0 {
		goto B
	}
	X = W
	Y = a0
	J = a1
	K = j
C:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	au = h
E:
	ce = m.G1
	if ce == 0 {
		A = X
		B = Y
		N = au
		f = J
		i = K
		goto b
	}
	av = X
	Z = Y
	a3 = au
	L = J
	aw = K
F:
	cf = m.G1
	if cf == 0 {
		goto G
	}
	a5 = av
	a6 = Z
	a7 = a3
H:
	A = a5
	B = a6
	N = a7
	f = L
	i = aw
b:
	cg = m.G1
	if cg == 0 {
		goto I
	}
	ab = d
	ax = A
	e = B
	ay = N
J:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
L:
	ck = m.G1
	if ck == 0 {
		goto M
	}
	az = ab
	aA = ax
	k = ay
N:
	cl = m.G1
	if cl == 0 {
		goto O
	}
	O = az
	ac = aA
P:
	cm = m.G1
	if ac != 0 {
		goto Q
	}
	bf = 1
R:
	if bf != 0 {
		goto S
	}
	bi = O
T:
	cr = m.G1
	if cr == 0 {
		goto U
	}
	ae = bi
	af = ac
	P = f
V:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
X:
	cv = m.G1
	if cv == 0 {
		D = ae
		E = af
		Q = P
		goto c
	}
	ag = ae
	aD = af
	aE = P
Y:
	cw = m.G1
	if cw == 0 {
		goto Z
	}
	bk = ag
	bl = aD
aa:
	D = bk
	E = bl
	Q = aE
c:
	cx = m.G1
	if cx == 0 {
		goto ab
	}
	aG = D
	aH = E
	aI = e
	aJ = k
	aK = Q
	aL = i
ac:
	cz = m.G1
	if cz == 0 {
		goto ad
	}
	ah = b
ae:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
ag:
	cD = m.G1
	if cD == 0 {
		goto ah
	}
	bm = ah
	bn = aG
	bo = aH
	bp = aI
	bq = aJ
	br = aK
	bs = aL
ai:
	cE = m.G1
	if cE == 0 {
		goto aj
	}
	aM = bm
ak:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
am:
	cI = m.G1
	if cI == 0 {
		goto an
	}
	m.StepsLeft = c
	return
h:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 28
	bx = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b = by
	d = bE
	aN = bz
	aO = bA
	ai = bB
	F = bC
	j = bD
	goto i
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = t
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = s
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 28
	m.StepsLeft = c
	return
j:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	g = bL
	goto k
l:
	if d&1 != 0 {
		goto ao
	}
	m.StepsLeft = c - 1
	bN = Fn10019(m, d)
	a = m.M
	c = m.StepsLeft
	v = bN
ap:
	G = 0
	bO = m.G0
	aj = bO - 16
	if v == G {
		goto d
	}
	if v&3 != 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if bP&31 != 20 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(v+16)))
	T = bQ
e:
	U = base.B2i32(T&-3 == 0)
	V = T
	goto m
ao:
	v = d<<8 | 14
	goto ap
d:
	if 44799 < uint32(v) {
		goto aq
	}
	aP = 8
ar:
	R = int32(uint32(v) >> (uint(aP) % 32))
	if R == 0 {
		an = G
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(bR) <= uint32(R) {
		an = G
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ak
	aQ = ak + 20
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ak+16))))
	if bS&1 == 0 {
		goto as
	}
	al = aQ
at:
	aR = int32(uint32(R) >> 9)
	bU = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(bU) <= uint32(aR) {
		S = G
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = *(*int32)(unsafe.Add(a, uint32(bV+aR<<2)))
	if am == 0 {
		S = G
		goto g
	}
	aS = am + 20
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(am+16))))
	if bW&1 == 0 {
		goto au
	}
	aT = aS
av:
	S = aT + R&511<<3 + 8
g:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aj + 12
	if S == 0 {
		goto aw
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S+4)))
	an = bY
f:
	T = an
	goto e
aq:
	aP = 12
	goto ar
as:
	bT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	al = bT
	goto at
au:
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = bX
	goto av
aw:
	T = 0
	goto e
n:
	aU = bZ
	goto o
p:
	b0 = m.G1
	aV = 0
	if base.B2i32(b0 == aV)|base.B2i32(g == aV) != 0 {
		goto ax
	}
ay:
	b2 = m.G1
	if b2 == 0 {
		goto az
	}
	goto q
ax:
	m.StepsLeft = c - 1
	Fn1078(m, b, V)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		l = b
		n = d
		o = U
		p = V
		q = ai
		r = F
		s = j
		t = 0
		goto a
	}
	goto ay
az:
	m.StepsLeft = c
	return
r:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aX = aW + 13
	ao = base.B2i32(4096 <= uint32(aX))
	ap = aX
	h = aW
	goto s
t:
	if ao != 0 {
		aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
		W = base.B2i32(aY == 0)
		H = aY
		goto u
	}
	A = h
	B = ap
	N = h
	f = F
	i = j
	goto b
v:
	if W != 0 {
		a0 = H
		a1 = F
		goto A
	}
	y = b + 56
	goto w
x:
	aq = 1
	m.StepsLeft = c - 1
	b7 = Fn12700(m, y, aq, h, H)
	a = m.M
	c = m.StepsLeft
	b8 = m.G1
	if b8 == aq {
		l = b
		n = d
		o = W
		p = H
		q = h
		r = y
		s = j
		t = aq
		goto a
	}
	I = b7
	goto y
z:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aZ = base.B2i32(uint32(I) < uint32(ar))
	if uint32(I) < uint32(ar) {
		av = ar
		Z = I
		a3 = aZ
		L = y
		aw = j
		goto F
	}
	A = 0
	B = 13
	N = aZ
	f = y
	i = j
	goto b
B:
	as = 0
	a2 = 13
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if at == as {
		A = as
		B = a2
		N = h
		f = at
		i = j
		goto b
	}
	X = as
	Y = a2
	J = at
	K = b + 56
	goto C
D:
	m.StepsLeft = c - 1
	cc = Fn9583(m, J, K, h)
	a = m.M
	c = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		l = b
		n = d
		o = X
		p = Y
		q = h
		r = J
		s = K
		t = 2
		goto a
	}
	au = cc
	goto E
G:
	z = av - Z
	if z != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	aa = z + 13
	a4 = base.B2i32(4096 <= uint32(aa))
	if 4096 <= uint32(aa) {
		aG = d
		aH = z
		aI = aa
		aJ = a4
		aK = L
		aL = aw
		goto ac
	}
	a5 = z
	a6 = aa
	a7 = a4
	goto H
aA:
	base.MemoryCopy(m, L, Z+L, z)
	goto aB
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	a8 = b + 56
	a9 = a8 + A
	cS = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(a9)+5)) = cS
	cT = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(a9))) = cT
	ba = int32(uint32(d) >> 4)
	ch = base.B2i32(174 < uint32(d))
	if 174 < uint32(d) {
		goto aC
	}
	bb = d
aD:
	ab = bb
	ax = ba
	e = a8
	ay = ch
	goto J
aC:
	bb = ba
	goto aD
K:
	m.StepsLeft = c - 1
	Fn1073(m, b, ab)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		l = b
		n = ab
		o = ax
		p = e
		q = ay
		r = f
		s = i
		t = 3
		goto a
	}
	goto L
M:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bd = bc + 2
	az = bd
	aA = base.B2i32(4096 <= uint32(bd))
	k = bc
	goto N
O:
	if aA != 0 {
		be = *(*int32)(unsafe.Add(a, uint32(b)+12))
		O = be
		ac = base.B2i32(be == 0)
		goto P
	}
	D = az
	E = k
	Q = f
	goto c
Q:
	bf = cm
	goto R
S:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 4) != 0 {
		goto aE
	}
	ad = O
aF:
	cq = m.G1
	if cq == 0 {
		goto aG
	}
	bi = ad
	goto T
aE:
	bg = 1
	m.StepsLeft = c - 1
	co = Fn12700(m, e, bg, k, O)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == bg {
		l = b
		n = O
		o = ac
		p = e
		q = k
		r = f
		s = i
		t = 4
		goto a
	}
	ad = co
	goto aF
aG:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(ad) < uint32(bh) {
		ag = ad
		aD = bh
		aE = f
		goto Y
	}
	D = 2
	E = 0
	Q = f
	goto c
U:
	aB = 0
	bj = 2
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aC == aB {
		D = bj
		E = aB
		Q = aC
		goto c
	}
	ae = bj
	af = aB
	P = aC
	goto V
W:
	m.StepsLeft = c - 1
	ct = Fn9583(m, P, e, k)
	a = m.M
	c = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		l = b
		n = ae
		o = af
		p = e
		q = k
		r = P
		s = i
		t = 5
		goto a
	}
	goto X
Z:
	C = aD - ag
	if C != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	aF = C + 2
	if 4096 <= uint32(aF) {
		bm = b
		bn = aF
		bo = C
		bp = e
		bq = k
		br = aE
		bs = i
		goto ai
	}
	bk = aF
	bl = C
	goto aa
aH:
	base.MemoryCopy(m, e, ag+e, C)
	goto aI
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	cy = 8745
	*(*uint16)(unsafe.Add(a, uint32(E+e))) = uint16(cy)
	m.StepsLeft = c
	return
ad:
	cA = *(*int32)(unsafe.Add(a, _consts[14]))
	ah = cA
	goto ae
af:
	m.StepsLeft = c - 1
	Fn5083(m, ah, 25219190, 0)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		l = ah
		n = aG
		o = aH
		p = aI
		q = aJ
		r = aK
		s = aL
		t = 6
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cF = *(*int32)(unsafe.Add(a, _consts[14]))
	aM = cF
	goto ak
al:
	m.StepsLeft = c - 1
	Fn5083(m, aM, 25219190, 0)
	a = m.M
	c = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		l = aM
		n = bn
		o = bo
		p = bp
		q = bq
		r = br
		s = bs
		t = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bm, bn, bo, bp, bq, g, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, e, c, d, aR, aS, aT, aU, al, i, j, bB, bC, bD, bE, bF int32
	var bG, bH, k, bI, bJ, aV, am, f, l, bK, aW, J, W, bL, s, X int32
	var bM, aX, bN, bO, P, K, L, bP, aY, bQ, aZ, bR, bS, an, bT, ao int32
	var bU, bV, a0, bW, t, bX, bY, bZ, n, b0, N, b1, a1, a2, a3, a4 int32
	var Y, H, I, b2, b3, a5, b4, a6, Q, ap, b5, aq, b6, b7, b8, b9 int32
	var ca, R, cb, cc, cd, ce, cf, Z, aa, S, a7, ar, cg, ch, ci, cj int32
	var ck, cl, cm, ab, cn, co, as, T, cp, a8, cq, cr, ac, cs, ct, cu int32
	var U, ad, cv, a9, cw, cx, ba, cy, at, cz, au, cA, cB, bb, cC, cD int32
	var cE, av, aw, ax, ay, cF, cG, cH, cI, cJ, cK, V, cL, cM, cN, cO int32
	var cP, bc, az, u, cQ, bd, be, cR, cS, ae, af, cT, aA, cU, cV, aB int32
	var cW, aC, aD, cX, bf, bg, bh, bi, ag, cY, bj, aE, O, cZ, bk, bl int32
	var aF, c0, ah, ai, aG, c1, aH, c2, c3, aI, c4, aJ, aK, aL, c5, aM int32
	var c6, o, p, v, w, q, x, c7, c8, c9, aj, da, db, dc, dd, aN int32
	var aO, aP, aQ, de, df, dg, dh, ak, di, y, z, A, B, C, D, E int32
	var F, G, dj, dk, dl, dm, dn, do, h, dp, dq, dr int32
	_ = cC
	r = 0
	bm = m.G1
	if bm == 2 {
		goto i
	}
	e = l0
	c = l1
	d = l2
	aR = r
	aS = r
	aT = r
	aU = r
	al = r
	i = r
	j = r
j:
	bB = m.G1
	if bB == 2 {
		goto k
	}
	k = r
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	am = aR
	f = aT
	l = aU
n:
	bK = m.G1
	if bK == 0 {
		goto o
	}
	J = am
	W = aS
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
	P = J
	K = W
	L = al
r:
	bP = m.G1
	if P != 0 {
		goto s
	}
	aY = 1
t:
	if aY != 0 {
		goto u
	}
	ao = P
v:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	t = ao
x:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	n = K
z:
	b0 = m.G1
	if b0 == 0 {
		goto A
	}
	a3 = t
	a4 = L
B:
	Y = a3
	H = n
	I = a4
c:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	Q = Y
	ap = f
D:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	cP = m.G1
	if cP == 0 {
		goto G
	}
	az = e
	u = ap
H:
	cQ = m.G1
	if cQ == 0 {
		goto I
	}
	ae = az
	af = u
J:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
	aB = ae
L:
	cW = m.G1
	if cW == 0 {
		goto M
	}
N:
	aC = aB
	aD = af
f:
	cX = m.G1
	if cX == 0 {
		goto O
	}
	bh = aC
P:
	bi = bh
	ag = aD
Q:
	cY = m.G1
	if cY == 0 {
		goto R
	}
	aE = bi
	O = c
S:
	cZ = m.G1
	if cZ == 0 {
		goto T
	}
	ah = aE
	ai = O
	aG = ag
U:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(k == 5) != 0 {
		goto V
	}
	aI = ah
W:
	c4 = m.G1
	if c4 == 0 {
		goto X
	}
Y:
	aJ = aI
	aK = ai
	aL = aG
g:
	c5 = m.G1
	if c5 == 0 {
		goto Z
	}
	o = aJ
	p = aK
	v = Q
	w = H
	q = aL
	x = I
b:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(k == 6) != 0 {
		goto aa
	}
	aj = v
ab:
	da = m.G1
	if da == 0 {
		goto ac
	}
	aN = w
	aO = x
	aP = i
	aQ = j
ad:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(k == 7) != 0 {
		goto ae
	}
af:
	dg = m.G1
	if dg == 0 {
		goto ag
	}
ah:
	ak = q
d:
	di = m.G1
	if di == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 40
	bq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+28))
	by = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = br
	c = bA
	d = bs
	aR = bt
	aS = bv
	aT = bu
	aU = bw
	al = bx
	i = by
	j = bz
	goto j
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = G
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = F
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 40
	m.StepsLeft = b
	return 0
k:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	k = bH
	goto l
m:
	bJ = m.G0
	aV = bJ - 16
	m.G0 = aV
	am = base.B2i32(d == 0)
	f = 1
	l = aV
	goto n
o:
	if am != 0 {
		ak = f
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = aW
	W = base.B2i32(aW == 0)
	goto p
q:
	if W != 0 {
		Y = J
		H = W
		I = al
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = base.B2i32(s == 0)
	if s == 0 {
		Y = J
		H = s
		I = X
		goto c
	}
	bM = base.B2i32(J == s)
	if J == s {
		o = e
		p = c
		v = bM
		w = s
		q = f
		x = X
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bN = base.B2i32(aX == 0)
	if aX == 0 {
		o = e
		p = c
		v = bN
		w = s
		q = f
		x = X
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = bO
	K = s
	L = X
	goto r
s:
	aY = bP
	goto t
u:
	bQ = m.G1
	aZ = 0
	if base.B2i32(bQ == aZ)|base.B2i32(k == aZ) != 0 {
		goto aj
	}
	an = P
ak:
	bT = m.G1
	if bT == 0 {
		o = e
		p = c
		v = an
		w = K
		q = f
		x = L
		goto b
	}
	ao = an
	goto v
aj:
	m.StepsLeft = b - 1
	bR = Fn1370(m, d)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		y = e
		z = c
		A = P
		B = K
		C = f
		D = L
		E = i
		F = j
		G = 0
		goto a
	}
	an = bR
	goto ak
w:
	m.StepsLeft = b - 1
	bV = Fn1370(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bW = m.G1
	if bW == a0 {
		y = e
		z = c
		A = ao
		B = K
		C = f
		D = L
		E = i
		F = j
		G = a0
		goto a
	}
	t = bV
	goto x
y:
	m.StepsLeft = b - 1
	bY = Fn1370(m, d)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		y = e
		z = c
		A = t
		B = K
		C = f
		D = L
		E = i
		F = j
		G = 2
		goto a
	}
	n = bY
	goto z
A:
	N = base.B2i32(t == n)
	if N == 0 {
		goto al
	}
	a2 = base.B2i32(t == 1)
	if t == 1 {
		o = e
		p = c
		v = a2
		w = n
		q = f
		x = N
		goto b
	}
	a3 = a2
	a4 = N
	goto B
al:
	b1 = base.B2i32(t == 1)
	if t == 1 {
		o = e
		p = c
		v = b1
		w = n
		q = f
		x = N
		goto b
	}
	a1 = base.B2i32(n != 1)
	if n != 1 {
		Y = a1
		H = n
		I = N
		goto c
	}
	o = e
	p = c
	v = a1
	w = n
	q = f
	x = N
	goto b
C:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	Q = a6
	ap = a5
	goto D
E:
	aq = 0
	b6 = m.G1
	if b6 == 2 {
		goto am
	}
	Z = e
	aa = 25354228
	S = l
	a7 = aq
	ar = aq
an:
	cg = m.G1
	if cg == 2 {
		goto ao
	}
	ab = aq
ap:
	cn = m.G1
	if cn == 0 {
		goto aq
	}
	T = a7
ar:
	cp = m.G1
	a8 = 0
	if base.B2i32(cp == a8)|base.B2i32(ab == a8) != 0 {
		goto as
	}
	ac = aa
at:
	cs = m.G1
	if cs == 0 {
		goto au
	}
	U = S
	ad = ar
av:
	cv = m.G1
	if U != 0 {
		goto aw
	}
	a9 = 1
ax:
	if a9 != 0 {
		goto ay
	}
	au = U
az:
	cA = m.G1
	if cA == 0 {
		goto aA
	}
aB:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(ab == 2) != 0 {
		goto aC
	}
aD:
	cE = m.G1
	if cE == 0 {
		goto aE
	}
h:
	cO = m.G1
	if cO == 1 {
		y = e
		z = c
		A = Q
		B = H
		C = ap
		D = I
		E = i
		F = j
		G = 3
		goto a
	}
	goto F
am:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 20
	ca = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	cc = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(R)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(R)+4))
	Z = cb
	aa = cf
	S = cc
	a7 = cd
	ar = ce
	goto an
e:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = ay
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(V))) = Z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = ax
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 20
	goto h
ao:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	ab = cm
	goto ap
aq:
	co = m.G0
	as = co - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = S
	T = as
	goto ar
as:
	m.StepsLeft = b - 1
	cq = Fn9430(m, aa, S)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		av = aa
		aw = S
		ax = ar
		ay = 0
		goto e
	}
	ac = cq
	goto at
au:
	m.StepsLeft = b - 1
	ct = Fn1368(m, Z)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, _consts[15]))
	U = cu
	ad = ct
	goto av
aw:
	a9 = cv
	goto ax
ay:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(ab == 1) != 0 {
		goto aF
	}
	at = U
aG:
	cz = m.G1
	if cz == 0 {
		goto aH
	}
aI:
	au = at
	goto az
aF:
	m.StepsLeft = b - 1
	cx = Fn10011(m, 25213431, 13)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cy = m.G1
	if cy == ba {
		av = ac
		aw = U
		ax = ad
		ay = ba
		goto e
	}
	at = cx
	goto aG
aH:
	*(*int32)(unsafe.Add(a, _consts[15])) = at
	goto aI
aA:
	*(*int32)(unsafe.Add(a, uint32(T))) = ac
	goto aB
aC:
	bb = 1
	m.StepsLeft = b - 1
	cC = Fn10899(m, ad, au, bb, T)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == bb {
		av = ac
		aw = au
		ax = ad
		ay = 2
		goto e
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn1319(m, Z)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + 16
	goto h
G:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = base.B2i32(bc <= 0)
	u = bc
	goto H
I:
	if az == 0 {
		goto aJ
	}
	cR = base.B2i32(0 <= u)
	if 0 <= u {
		bi = cR
		ag = u
		goto Q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = cS
	af = u + 1
	goto J
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = base.B2i32(bd == 1)
	if bd == 1 {
		aC = be
		aD = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aC = be
	aD = u
	goto f
K:
	aA = 1
	m.StepsLeft = b - 1
	cU = Fn5845(m, ae, aA, aA, af)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == aA {
		y = ae
		z = c
		A = Q
		B = H
		C = af
		D = I
		E = i
		F = j
		G = 4
		goto a
	}
	aB = cU
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	goto N
O:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(bf)
	bh = bg
	goto P
R:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = base.B2i32(bj <= 0)
	O = bj
	goto S
T:
	if aE == 0 {
		goto aK
	}
	aF = 0
	if aF <= O {
		ak = aF
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = c0
	ai = O + 1
	aG = aF
	goto U
aK:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = base.B2i32(bk == 1)
	if bk == 1 {
		aJ = bl
		aK = O
		aL = ag
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aJ = bl
	aK = O
	aL = ag
	goto g
V:
	aH = 1
	m.StepsLeft = b - 1
	c2 = Fn5845(m, ah, aH, aH, ai)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == aH {
		y = ah
		z = ai
		A = Q
		B = H
		C = aG
		D = I
		E = i
		F = j
		G = 5
		goto a
	}
	aI = c2
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI
	goto Y
Z:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aM
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(c6))) = uint8(aM)
	ak = aM
	goto d
aa:
	m.StepsLeft = b - 1
	c8 = Fn1370(m, d)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		y = o
		z = p
		A = v
		B = w
		C = q
		D = x
		E = i
		F = j
		G = 6
		goto a
	}
	aj = c8
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aj
	db = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = dd
	aO = db
	aP = dc
	aQ = l + 12
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1371(m, o, p, aN, aO, aP, aj, aQ)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		y = o
		z = p
		A = aj
		B = aN
		C = q
		D = aO
		E = aP
		F = aQ
		G = 7
		goto a
	}
	goto af
ag:
	dh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	goto ah
ai:
	m.G0 = l + 16
	m.StepsLeft = b
	return ak
}
func Fn1946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bu, bv, bw, bx, by, u, bz, bA, bB, bC, bD, bE, c, v, e int32
	var aH, aI, aJ, bF, bG, bH, bI, bJ, bK, bL, h, bM, aa, bN, bO, ab int32
	var w, x, d, bP, bQ, bR, aK, ac, aL, bS, bT, bU, ad, aM, bV, aN int32
	var bW, bX, aO, E, ae, s, bY, aP, bZ, b0, af, b1, aQ, b2, b3, aR int32
	var b4, b5, ag, b6, F, ah, b7, b8, b9, ca, f, J, ai, cb, cc, aj int32
	var cd, ce, aS, cf, t, y, aT, aU, cg, ak, ch, ci, cj, ck, cl, K int32
	var cm, cn, co, cp, L, al, aV, aW, cq, cr, cs, ct, cu, cv, cw, aX int32
	var cx, cy, cz, am, an, cA, aY, cB, cC, aZ, cD, cE, cF, cG, cH, cI int32
	var cJ, N, cK, cL, cM, a0, cN, ao, cO, j, cP, cQ, cR, cS, cT, cU int32
	var a1, cV, cW, O, a2, z, ap, cX, cY, i, A, cZ, c0, a3, c1, c2 int32
	var P, c3, Q, c4, R, S, aq, ar, c5, c6, c7, T, a4, c8, c9, a5 int32
	var da, a6, a7, a8, U, B, k, G, V, db, a9, dc, dd, ba, bb, bc int32
	var as, W, de, X, df, dg, dh, di, dj, at, dk, dl, dm, g, bd, be int32
	var dn, do, dp, dq, dr, ds, dt, bf, du, bg, Y, au, bh, dv, bi, bj int32
	var av, Z, dw, bk, aw, dx, bl, dy, dz, ax, dA, dB, dC, dD, bm, bn int32
	var C, ay, dE, bo, dF, az, bp, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var aA, dP, dQ, dR, H, dS, aB, dT, bq, br, bs, aC, aD, aE, aF, aG int32
	var dU, dV, dW, bt, dX, l, n, o, p, q, r, dY, dZ, d0, d1, d2 int32
	var d3, D, d4, d5, d6 int32
	_ = cQ
	I = 0
	bu = m.G1
	if bu == 2 {
		goto h
	}
	c = l0
	v = l1
	e = l2
	aH = I
	aI = I
	aJ = I
i:
	bF = m.G1
	if bF == 2 {
		goto j
	}
	h = I
k:
	bM = m.G1
	if bM == 0 {
		goto l
	}
	w = aH
	x = aI
	d = aJ
m:
	bP = m.G1
	if bP == 0 {
		goto n
	}
	E = v
	ae = w
	s = x
o:
	bY = m.G1
	aP = 0
	if base.B2i32(bY == aP)|base.B2i32(h == aP) != 0 {
		goto p
	}
	af = ae
q:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	F = E
	ah = af
u:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
w:
	b9 = m.G1
	if b9 == 0 {
		goto x
	}
	f = F
	J = ah
	ai = s
y:
	cb = m.G1
	cc = m.G1
	if cc != 0 {
		goto z
	}
	aj = J + 16
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if cd&32 != 0 {
		goto A
	}
	aS = aj
B:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = aS + cf
	y = aj
	aT = base.B2i32(e != 2)
C:
	if aT != 0 {
		goto D
	}
	aU = 1
E:
	if aU != 0 {
		goto F
	}
	j = e
G:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
I:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 5) != 0 {
		goto J
	}
K:
	cU = m.G1
	if cU == 0 {
		goto L
	}
	a2 = y
M:
	z = j
	ap = a2
e:
	cX = m.G1
	if cX == 0 {
		goto N
	}
	R = f
	S = t
	aq = ap
	ar = d
O:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(h == 6) != 0 {
		goto P
	}
Q:
	c7 = m.G1
	if c7 == 0 {
		goto R
	}
	a7 = R
	a8 = S
S:
	U = a7
	B = z
	k = a8
	G = aq
	V = ar
d:
	db = m.G1
	if db == 0 {
		goto T
	}
	as = U
	W = V
U:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 7) != 0 {
		goto V
	}
	aB = as
W:
	dT = m.G1
	if dT == 0 {
		goto X
	}
	aC = aB
	aD = B
	aE = k
	aF = G
	aG = W
f:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 8) != 0 {
		goto Y
	}
	bt = c
Z:
	dX = m.G1
	if dX == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 24
	by = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bz
	v = bE
	e = bA
	aH = bB
	aI = bC
	aJ = bD
	goto i
a:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = r
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = q
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 24
	m.StepsLeft = b
	return 0
j:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	h = bL
	goto k
l:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aa != 2 {
		goto ab
	}
	ab = 0
ac:
	w = aa
	x = base.B2i32(v < ab)
	d = ab
	goto m
ab:
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = bN - bO
	goto ac
n:
	if x != 0 {
		f = v
		J = w
		ai = x
		goto y
	}
	if e == 2 {
		aC = v
		aD = e
		aE = w
		aF = x
		aG = d
		goto f
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bQ&20 == 0 {
		goto ad
	}
	ad = w
ae:
	aM = ad + 16
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	bW = base.B2i32(aN&32 == 0)
	if aN&32 == 0 {
		goto af
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = bX
ag:
	E = aO
	ae = bW
	s = bV
	goto o
ad:
	bR = m.G0
	aK = 16
	ac = bR - aK
	m.G0 = ac
	m.StepsLeft = b - 1
	aL = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aL
	bS = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	bT = Fn10846(m, bS)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aK
	if bT != 0 {
		aC = v
		aD = e
		aE = w
		aF = x
		aG = d
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = bU
	goto ae
af:
	aO = aM
	goto ag
p:
	m.StepsLeft = b - 1
	bZ = Fn9541(m, e, d)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		l = E
		n = e
		o = ae
		p = s
		q = d
		r = 0
		goto a
	}
	af = bZ
	goto q
r:
	m.StepsLeft = b - 1
	Fn9582(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	b2 = m.G1
	if b2 == aQ {
		l = E
		n = e
		o = af
		p = s
		q = d
		r = aQ
		goto a
	}
	goto s
t:
	aR = e + 16
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if b4&32 != 0 {
		goto ah
	}
	ag = aR
ai:
	if d != 0 {
		goto aj
	}
ak:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = b6
	ah = ag
	goto u
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	ag = b5
	goto ai
aj:
	base.MemoryCopy(m, ag, E+s, d)
	goto ak
v:
	m.StepsLeft = b - 1
	Fn9579(m, F, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		l = F
		n = e
		o = ah
		p = s
		q = d
		r = 2
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = F
	B = e
	k = ca
	G = s
	V = d
	goto d
z:
	t = J
	y = ai
	aT = ai
	goto C
A:
	ce = *(*int32)(unsafe.Add(a, uint32(aj)))
	aS = ce
	goto B
D:
	aU = cb
	goto E
F:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 3) != 0 {
		goto al
	}
	ao = e
am:
	cO = m.G1
	if cO == 0 {
		z = ao
		ap = y
		goto e
	}
	j = ao
	goto G
al:
	ak = 0
	ch = m.G1
	if ch == 2 {
		goto an
	}
	L = t
	al = f
	aV = ak
	aW = ak
ao:
	cq = m.G1
	if cq == 2 {
		goto ap
	}
	aX = ak
aq:
	cx = m.G1
	if cx == 0 {
		goto ar
	}
	am = aV
	an = aW
as:
	cA = m.G1
	aY = 0
	if base.B2i32(cA == aY)|base.B2i32(aX == aY) != 0 {
		goto at
	}
	aZ = L
au:
	cD = m.G1
	if cD == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cN = m.G1
	if cN == 1 {
		l = f
		n = e
		o = t
		p = y
		q = d
		r = 3
		goto a
	}
	ao = a0
	goto am
an:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 16
	cl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(K)))
	cn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	co = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = cm
	al = cn
	aV = cp
	aW = co
	goto ao
aw:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = am
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	a0 = 0
	goto g
ap:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aX = cw
	goto aq
ar:
	cy = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	cz = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	am = cy
	an = cz
	goto as
at:
	m.StepsLeft = b - 1
	cB = Fn9538(m, am, L, al, an)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aw
	}
	aZ = cB
	goto au
av:
	a0 = aZ
	goto g
H:
	m.StepsLeft = b - 1
	cQ = Fn9541(m, j, f)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		l = f
		n = j
		o = t
		p = y
		q = d
		r = 4
		goto a
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn9582(m, j)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		l = f
		n = j
		o = t
		p = y
		q = d
		r = 5
		goto a
	}
	goto K
L:
	a1 = j + 16
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cV&32 != 0 {
		goto ax
	}
	O = a1
ay:
	if f == 0 {
		z = j
		ap = O
		goto e
	}
	base.MemoryCopy(m, O, t, f)
	a2 = O
	goto M
ax:
	cW = *(*int32)(unsafe.Add(a, uint32(a1)))
	O = cW
	goto ay
N:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = cY + f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = base.B2i32(i < d-f)
	if i < d-f {
		U = cZ
		B = z
		k = A
		G = i
		V = d
		goto d
	}
	c0 = base.B2i32(i == 0)
	if i == 0 {
		U = c0
		B = z
		k = A
		G = i
		V = d
		goto d
	}
	a3 = A + 16
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if c1&32 != 0 {
		goto az
	}
	P = a3
aA:
	if A != 2 {
		goto aB
	}
	Q = 0
aC:
	if Q != 0 {
		goto aD
	}
aE:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = Q
	S = c4
	aq = i
	ar = P
	goto O
az:
	c2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	P = c2
	goto aA
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Q = c3 - i
	goto aC
aD:
	base.MemoryCopy(m, P, i+P, Q)
	goto aE
P:
	m.StepsLeft = b - 1
	Fn9579(m, S, R)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		l = R
		n = z
		o = S
		p = aq
		q = ar
		r = 6
		goto a
	}
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = T + 16
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if c8&32 != 0 {
		goto aF
	}
	a5 = a4
aG:
	da = *(*int32)(unsafe.Add(a, uint32(T)+12))
	a6 = a5 + da
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a6
	a7 = a6
	a8 = T
	goto S
aF:
	c9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = c9
	goto aG
T:
	a9 = k + 16
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if dc&32 != 0 {
		goto aH
	}
	ba = a9
aI:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bc = ba + bb
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bc
	as = bc
	W = bb
	goto U
aH:
	dd = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = dd
	goto aI
V:
	X = 0
	df = m.G1
	if df == 2 {
		goto aJ
	}
	g = k
	bd = X
	be = X
aK:
	dn = m.G1
	if dn == 2 {
		goto aL
	}
	bf = X
aM:
	du = m.G1
	if du == 0 {
		goto aN
	}
	Y = bd
	au = be
	bh = X
aO:
	dv = m.G1
	if dv == 0 {
		goto aP
	}
	av = Y
	Z = au
aQ:
	dw = m.G1
	if Z != 0 {
		goto aR
	}
	bk = 1
aS:
	aw = 0
	dx = m.G1
	if base.B2i32(dx == aw)|base.B2i32(bf == aw) != 0 {
		goto aT
	}
	bl = aw
aU:
	if bl != 0 {
		goto aV
	}
	ax = av
aW:
	dA = m.G1
	if dA == 0 {
		goto aX
	}
	bm = ax
	bn = Z
aY:
	C = bm
	ay = bn
aZ:
	dE = m.G1
	if dE == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dS = m.G1
	if dS == 1 {
		l = as
		n = B
		o = k
		p = G
		q = W
		r = 7
		goto a
	}
	aB = H
	goto W
aJ:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 12
	dj = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(at)))
	dl = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(at)+8))
	g = dk
	bd = dl
	be = dm
	goto aK
a1:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = g
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = Z
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 12
	H = 0
	goto b
aL:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bf = dt
	goto aM
aN:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = bg
	au = -17
	bh = base.B2i32(uint32(bg&532676608) < 12582912)
	goto aO
aP:
	if bh != 0 {
		C = Y
		ay = au
		goto aZ
	}
	bi = 127
	bj = int32(uint32(Y)>>22) & bi
	av = bj
	Z = base.B2i32(bj != bi)
	goto aQ
aR:
	bk = dw
	goto aS
aT:
	bl = bk
	goto aU
aV:
	m.StepsLeft = b - 1
	dy = Fn4608(m, g)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto a1
	}
	ax = dy
	goto aW
aX:
	m.StepsLeft = b - 1
	dB = Fn4615(m, ax)
	a = m.M
	b = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, uint32(dB+12)))
	dD = *(*int32)(unsafe.Add(a, uint32(g)))
	bm = dD
	bn = -16 - dC
	goto aY
a0:
	if C&8192 == 0 {
		goto a2
	}
	if C&1073745920 != 0 {
		goto a3
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g+20)))
	H = dI
	goto b
a2:
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	if C&31 != 26 {
		goto c
	}
	if C&118810 == 53274 {
		goto c
	}
	if C&131072 != 0 {
		goto a4
	}
	bo = 1610612736
a5:
	az = bo
a6:
	bp = 66584576
	if az&bp != bp {
		goto a7
	}
	m.StepsLeft = b - 1
	dG = Fn5644(m, g)
	a = m.M
	b = m.StepsLeft
	H = dG + ay
	goto b
c:
	dF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	az = dF
	goto a6
a4:
	bo = 1879048193
	goto a5
a7:
	H = ay + (int32(uint32(az)>>17)&508 + 12)
	goto b
a3:
	dH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	H = dH
	goto b
X:
	bq = aB - W
	br = 16384
	if bq < br {
		goto a8
	}
	bs = br
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bs
	m.StepsLeft = b
	return B
a8:
	bs = bq
	goto a9
Y:
	m.StepsLeft = b - 1
	dV = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		l = aC
		n = aD
		o = aE
		p = aF
		q = aG
		r = 8
		goto a
	}
	bt = dV
	goto Z
aa:
	m.StepsLeft = b
	return bt
}
func Fn1988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, b7, b8, b9, ca, cb, i, cc, cd, ce, cf, cg, ch, ci, c, e int32
	var d, aW, aX, aY, aZ, cj, ck, cl, cm, cn, co, cp, g, cq, a0, cr int32
	var a1, a2, f, as, h, t, cs, a3, P, a4, a5, ct, C, Q, u, cu int32
	var a6, at, cv, cw, cx, cy, cz, D, cA, cB, cC, cD, cE, j, R, au int32
	var a7, av, cF, cG, cH, cI, cJ, cK, cL, S, cM, cN, T, U, V, cO int32
	var a8, cP, cQ, W, cR, a9, cS, cT, cU, aw, X, ax, Y, cV, cW, ba int32
	var cX, Z, cY, cZ, bb, c0, ay, az, aA, aB, c1, c2, c3, c4, c5, c6 int32
	var E, c7, c8, c9, bc, da, aa, db, dc, bd, dd, be, de, df, aC, aD int32
	var dg, bf, dh, bg, aE, aF, F, ab, di, aG, dj, dk, dl, dm, dn, bh int32
	var do, dp, v, bi, dq, dr, ds, dt, du, dv, dw, bj, dx, bk, aH, G int32
	var dy, dz, bl, dA, dB, bm, dC, dD, bn, dE, ac, H, dF, bo, dG, bp int32
	var dH, bq, br, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, bs, dS, dT int32
	var dU, dV, dW, aI, dX, aJ, w, bt, bu, bv, bw, dY, bx, x, ad, y int32
	var ae, dZ, d0, d1, by, d2, d3, bz, af, k, d4, aK, d5, d6, d7, d8 int32
	var d9, bA, ea, eb, z, bB, ec, ed, ee, ef, eg, eh, ei, bC, ej, bD int32
	var aL, I, ek, el, bE, em, en, bF, eo, ep, bG, eq, ag, J, er, bH int32
	var es, bI, et, bJ, bK, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, bL int32
	var eE, eF, eG, eH, eI, ah, aM, eJ, ai, eK, aN, bM, K, bN, bO, bP int32
	var eL, bQ, eM, eN, aj, ak, al, am, an, eO, bR, ao, ap, aO, L, aP int32
	var eP, eQ, eR, eS, eT, aQ, aR, eU, eV, bS, aS, eW, aT, eX, eY, eZ int32
	var e0, e1, bT, e2, e3, A, bU, e4, e5, e6, e7, e8, e9, fa, bV, fb int32
	var bW, aU, N, fc, fd, bX, fe, ff, bY, fg, fh, bZ, fi, aq, O, fj int32
	var b0, fk, b1, fl, b2, b3, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var b4, fw, fx, fy, fz, fA, ar, aV, b5, fB, fC, fD, l, n, o, p int32
	var q, r, fE, fF, fG, fH, fI, fJ, s, fK, fL, fM int32
	var b6 int64
	_, _, _, _ = dC, eo, eQ, fg
	B = 0
	b7 = m.G1
	if b7 == 2 {
		goto l
	}
	c = l0
	e = l1
	d = l2
	aW = B
	aX = B
	aY = B
	aZ = B
m:
	cj = m.G1
	if cj == 2 {
		goto n
	}
	g = B
o:
	cq = m.G1
	if cq == 0 {
		goto p
	}
	f = aW
	as = aX
	h = aY
	t = aZ
q:
	cs = m.G1
	if cs == 0 {
		goto r
	}
	C = as
	Q = h
	u = t
s:
	cu = m.G1
	a6 = 0
	if base.B2i32(cu == a6)|base.B2i32(g == a6) != 0 {
		goto t
	}
	aa = Q
u:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	be = e
w:
	de = m.G1
	if de == 0 {
		goto x
	}
	aE = be
	aF = f
	F = C
	ab = aa
y:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
A:
	dW = m.G1
	if dW == 0 {
		goto B
	}
	w = aE
	bt = aF
	bu = F
	bv = ab
	bw = u
C:
	dY = m.G1
	if dY == 0 {
		goto D
	}
	bx = bv
	x = bw
E:
	ad = bt
	y = bu
	ae = bx
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	by = ad
H:
	d2 = m.G1
	if d2 == 0 {
		goto I
	}
	af = by
	k = ae
J:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
L:
	eI = m.G1
	if eI == 0 {
		goto M
	}
	bM = w
	K = af
	bN = y
	bO = k
	bP = x
N:
	eL = m.G1
	if eL == 0 {
		goto O
	}
	aj = bM
	ak = K
	al = bN
	am = bO
	an = bP
e:
	eO = m.G1
	if eO != 0 {
		goto P
	}
	bR = d
Q:
	ao = aj
	ap = ak
	aO = al
	L = bR
	aP = an
R:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
T:
	eS = m.G1
	if eS == 0 {
		goto U
	}
	bS = ap
	aS = aO
V:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(g == 6) != 0 {
		goto W
	}
X:
	fA = m.G1
	if fA == 0 {
		goto Y
	}
f:
	fD = m.G1
	if fD == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 28
	cb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = cc
	e = ci
	d = cd
	aW = ce
	aX = cf
	aY = cg
	aZ = ch
	goto m
a:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = r
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = q
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 28
	m.StepsLeft = b
	return 0
n:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	g = cp
	goto o
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = cr - a1
	f = a1
	as = a2
	h = a0
	t = base.B2i32(uint32(a2) < uint32(d))
	goto q
r:
	if t != 0 {
		w = e
		bt = f
		bu = as
		bv = h
		bw = t
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a3 != 0 {
		aj = e
		ak = f
		al = a3
		am = h
		an = t
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if P == 0 {
		aj = e
		ak = f
		al = P
		am = h
		an = t
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	a5 = base.B2i32(uint32(d) < uint32(a4))
	if uint32(d) < uint32(a4) {
		aj = e
		ak = f
		al = P
		am = h
		an = a5
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	C = P
	Q = f - ct
	u = a5
	goto s
t:
	at = 0
	cv = m.G1
	if cv == 2 {
		goto aa
	}
	j = C
	R = Q
	au = d
	a7 = at
	av = at
ab:
	cF = m.G1
	if cF == 2 {
		goto ac
	}
	S = at
ad:
	cM = m.G1
	if cM == 0 {
		goto ae
	}
	U = au
	V = a7
af:
	cO = m.G1
	a8 = 0
	if base.B2i32(cO == a8)|base.B2i32(S == a8) != 0 {
		goto ag
	}
	W = R
ah:
	cR = m.G1
	if cR == 0 {
		goto ai
	}
	X = W
	ax = U
	Y = av
aj:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(S == 1) != 0 {
		goto ak
	}
	Z = ax
al:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(S == 2) != 0 {
		goto am
	}
an:
	bb = Z
ao:
	c0 = m.G1
	if c0 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	da = m.G1
	if da == 1 {
		l = e
		n = f
		o = C
		p = Q
		q = u
		r = 0
		goto a
	}
	aa = bc
	goto u
aa:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 20
	cz = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(D)))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = cA
	R = cE
	au = cB
	a7 = cC
	av = cD
	goto ab
g:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aB
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aA
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 20
	bc = 0
	goto h
ac:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	S = cL
	goto ad
ae:
	cN = m.G0
	T = cN - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = au
	U = T + 12
	V = T
	goto af
ag:
	m.StepsLeft = b - 1
	cP = Fn9657(m, j, R, U)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		ay = R
		az = U
		aA = av
		aB = 0
		goto g
	}
	W = cP
	goto ah
ai:
	if W == 0 {
		goto aq
	}
	a9 = j + 16
	cS = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cT&32 != 0 {
		goto ar
	}
	aw = a9
as:
	X = W - aw
	ax = aw
	Y = cS
	goto aj
aq:
	bb = 2
	goto ao
ar:
	cU = *(*int32)(unsafe.Add(a, uint32(a9)))
	aw = cU
	goto as
ak:
	m.StepsLeft = b - 1
	cW = Fn9656(m, j, X, Y)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cX = m.G1
	if cX == ba {
		ay = X
		az = ax
		aA = Y
		aB = ba
		goto g
	}
	Z = cW
	goto al
am:
	m.StepsLeft = b - 1
	Fn9636(m, Z, j)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		ay = X
		az = Z
		aA = Y
		aB = 2
		goto g
	}
	goto an
ap:
	m.G0 = V + 16
	bc = bb
	goto h
v:
	m.StepsLeft = b - 1
	dc = Fn9624(m, e, aa)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dd = m.G1
	if dd == bd {
		l = e
		n = f
		o = C
		p = aa
		q = u
		r = bd
		goto a
	}
	be = dc
	goto w
x:
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = d + df
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dg = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if uint32(aC) < uint32(dg) {
		goto f
	}
	bf = aD + 8
	dh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bg = base.B2i32(bf != dh)
	if bg == 0 {
		goto at
	}
au:
	aE = bg
	aF = aC
	F = aD
	ab = bf
	goto y
at:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto au
z:
	aG = 0
	dj = m.G1
	if dj == 2 {
		goto av
	}
	v = F
	bi = aG
aw:
	dq = m.G1
	if dq == 2 {
		goto ax
	}
	bj = aG
ay:
	dx = m.G1
	if dx == 0 {
		goto az
	}
	aH = aG
	G = bi
aA:
	dy = m.G1
	if dy == 0 {
		goto aB
	}
	bl = aH
aC:
	dA = m.G1
	if dA == 0 {
		goto aD
	}
aE:
	dH = m.G1
	bq = 0
	if base.B2i32(dH == bq)|base.B2i32(bj == bq) != 0 {
		goto aF
	}
aG:
	dJ = m.G1
	if dJ == 0 {
		goto aH
	}
aI:
	dK = m.G1
	if dK == 0 {
		goto aJ
	}
b:
	dL = m.G1
	if dL == 0 {
		goto aK
	}
i:
	dV = m.G1
	if dV == 1 {
		l = aE
		n = aF
		o = F
		p = ab
		q = u
		r = 2
		goto a
	}
	goto A
av:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 8
	dn = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bh)))
	dp = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	v = do
	bi = dp
	goto aw
aL:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = br
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = v
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = G
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 8
	goto i
ax:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bj = dw
	goto ay
az:
	bk = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aH = base.B2i32(bk == 0)
	G = bk
	goto aA
aB:
	if aH != 0 {
		goto b
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(v)+20)))
	bl = base.B2i32(dz != 1)
	goto aC
aD:
	if bl != 0 {
		goto aI
	}
	dB = *(*int32)(unsafe.Add(a, _consts[17]))
	bm = G - dB
	if uint32(bm) <= 131071 {
		goto aM
	}
	bn = *(*int32)(unsafe.Add(a, _consts[18]))
	dE = *(*int32)(unsafe.Add(a, _consts[19]))
	ac = dE
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == bn {
		goto aE
	}
	H = ac - 8
	dF = *(*int32)(unsafe.Add(a, uint32(ac-4)))
	bo = G - dF
	if 131071 < uint32(bo) {
		ac = H
		goto aN
	}
	dG = *(*int32)(unsafe.Add(a, uint32(H)))
	bp = int32(int64(dG) | int64(int32(1)<<(uint(int32(uint32(bo)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if H == bn {
		goto b
	}
	if bp != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2105(m, 28484576, H)
	a = m.M
	b = m.StepsLeft
	goto b
aM:
	dC = 28484576
	dD = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = int32(int64(dD) | int64(int32(1)<<(uint(int32(uint32(bm)>>12))%32)))
	goto b
aF:
	br = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25330215, br)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aL
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.StepsLeft = b - 1
	Fn5750(m, G)
	a = m.M
	b = m.StepsLeft
	goto b
aK:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	goto i
B:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dX = base.B2i32(aI != c+8)
	if aI != c+8 {
		bM = dX
		K = aI
		bN = F
		bO = ab
		bP = u
		goto N
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aJ
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	m.StepsLeft = b
	return d
D:
	bx = d
	x = c + 8
	goto E
G:
	m.StepsLeft = b - 1
	d0 = Fn9583(m, w, ad, y)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		l = w
		n = ad
		o = y
		p = ae
		q = x
		r = 3
		goto a
	}
	by = d0
	goto H
I:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d3 == bz+8 {
		goto aO
	}
aP:
	af = bz
	k = ae - y
	goto J
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto aP
K:
	aK = 0
	d5 = m.G1
	if d5 == 2 {
		goto aQ
	}
	z = af
	bB = aK
aR:
	ec = m.G1
	if ec == 2 {
		goto aS
	}
	bC = aK
aT:
	ej = m.G1
	if ej == 0 {
		goto aU
	}
	aL = aK
	I = bB
aV:
	ek = m.G1
	if ek == 0 {
		goto aW
	}
	bE = aL
aX:
	em = m.G1
	if em == 0 {
		goto aY
	}
aZ:
	et = m.G1
	bJ = 0
	if base.B2i32(et == bJ)|base.B2i32(bC == bJ) != 0 {
		goto a0
	}
a1:
	ev = m.G1
	if ev == 0 {
		goto a2
	}
a3:
	ew = m.G1
	if ew == 0 {
		goto a4
	}
c:
	ex = m.G1
	if ex == 0 {
		goto a5
	}
j:
	eH = m.G1
	if eH == 1 {
		l = w
		n = af
		o = y
		p = k
		q = x
		r = 4
		goto a
	}
	goto L
aQ:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(bA)))
	eb = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	z = ea
	bB = eb
	goto aR
a6:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bK
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = z
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = I
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 8
	goto j
aS:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bC = ei
	goto aT
aU:
	bD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aL = base.B2i32(bD == 0)
	I = bD
	goto aV
aW:
	if aL != 0 {
		goto c
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(z)+20)))
	bE = base.B2i32(el != 1)
	goto aX
aY:
	if bE != 0 {
		goto a3
	}
	en = *(*int32)(unsafe.Add(a, _consts[17]))
	bF = I - en
	if uint32(bF) <= 131071 {
		goto a7
	}
	bG = *(*int32)(unsafe.Add(a, _consts[18]))
	eq = *(*int32)(unsafe.Add(a, _consts[19]))
	ag = eq
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == bG {
		goto aZ
	}
	J = ag - 8
	er = *(*int32)(unsafe.Add(a, uint32(ag-4)))
	bH = I - er
	if 131071 < uint32(bH) {
		ag = J
		goto a8
	}
	es = *(*int32)(unsafe.Add(a, uint32(J)))
	bI = int32(int64(es) | int64(int32(1)<<(uint(int32(uint32(bH)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if J == bG {
		goto c
	}
	if bI != -1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2105(m, 28484576, J)
	a = m.M
	b = m.StepsLeft
	goto c
a7:
	eo = 28484576
	ep = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = int32(int64(ep) | int64(int32(1)<<(uint(int32(uint32(bF)>>12))%32)))
	goto c
a0:
	bK = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25330215, bK)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto a6
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	m.StepsLeft = b - 1
	Fn5750(m, I)
	a = m.M
	b = m.StepsLeft
	goto c
a5:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	goto j
M:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ah == x {
		goto a9
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = eJ
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aM
	ai = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	eK = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = eK - ai
	if uint32(k) <= uint32(aN) {
		ao = w
		ap = ai
		aO = aN
		L = k
		aP = x
		goto R
	}
	ad = ai
	y = aN
	ae = k
	goto F
a9:
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b6
	m.StepsLeft = b
	return d - k
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = eM
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bQ
	eN = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eN
	goto f
P:
	bR = am
	goto Q
S:
	m.StepsLeft = b - 1
	eQ = Fn9583(m, ao, ap, L)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		l = ao
		n = ap
		o = aO
		p = L
		q = aP
		r = 5
		goto a
	}
	goto T
U:
	eT = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = L + eT
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eU = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if uint32(aQ) < uint32(eU) {
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if eV == aR+8 {
		goto ba
	}
bb:
	bS = aQ
	aS = aR
	goto V
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto bb
W:
	aT = 0
	eX = m.G1
	if eX == 2 {
		goto bc
	}
	A = aS
	bU = aT
bd:
	e4 = m.G1
	if e4 == 2 {
		goto be
	}
	bV = aT
bf:
	fb = m.G1
	if fb == 0 {
		goto bg
	}
	aU = aT
	N = bU
bh:
	fc = m.G1
	if fc == 0 {
		goto bi
	}
	bX = aU
bj:
	fe = m.G1
	if fe == 0 {
		goto bk
	}
bl:
	fl = m.G1
	b2 = 0
	if base.B2i32(fl == b2)|base.B2i32(bV == b2) != 0 {
		goto bm
	}
bn:
	fn = m.G1
	if fn == 0 {
		goto bo
	}
bp:
	fo = m.G1
	if fo == 0 {
		goto bq
	}
d:
	fp = m.G1
	if fp == 0 {
		goto br
	}
k:
	fz = m.G1
	if fz == 1 {
		l = ao
		n = bS
		o = aS
		p = L
		q = aP
		r = 6
		goto a
	}
	goto X
bc:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 8
	e1 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(bT)))
	e3 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	A = e2
	bU = e3
	goto bd
bs:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = b3
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = A
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = N
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 8
	goto k
be:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	bV = fa
	goto bf
bg:
	bW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aU = base.B2i32(bW == 0)
	N = bW
	goto bh
bi:
	if aU != 0 {
		goto d
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(A)+20)))
	bX = base.B2i32(fd != 1)
	goto bj
bk:
	if bX != 0 {
		goto bp
	}
	ff = *(*int32)(unsafe.Add(a, _consts[17]))
	bY = N - ff
	if uint32(bY) <= 131071 {
		goto bt
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[18]))
	fi = *(*int32)(unsafe.Add(a, _consts[19]))
	aq = fi
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == bZ {
		goto bl
	}
	O = aq - 8
	fj = *(*int32)(unsafe.Add(a, uint32(aq-4)))
	b0 = N - fj
	if 131071 < uint32(b0) {
		aq = O
		goto bu
	}
	fk = *(*int32)(unsafe.Add(a, uint32(O)))
	b1 = int32(int64(fk) | int64(int32(1)<<(uint(int32(uint32(b0)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b1
	if O == bZ {
		goto d
	}
	if b1 != -1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2105(m, 28484576, O)
	a = m.M
	b = m.StepsLeft
	goto d
bt:
	fg = 28484576
	fh = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = int32(int64(fh) | int64(int32(1)<<(uint(int32(uint32(bY)>>12))%32)))
	goto d
bm:
	b3 = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25330215, b3)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		goto bs
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	m.StepsLeft = b - 1
	Fn5750(m, N)
	a = m.M
	b = m.StepsLeft
	goto d
br:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	goto k
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ar != c+8 {
		b5 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
		fB = *(*int32)(unsafe.Add(a, uint32(c)+36))
		*(*int32)(unsafe.Add(a, uint32(ar)+12)) = fB
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = ar
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = b5
		fC = *(*int32)(unsafe.Add(a, uint32(b5)))
		*(*int32)(unsafe.Add(a, uint32(c))) = fC
		m.StepsLeft = b
		return d
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	m.StepsLeft = b
	return d
Z:
	m.StepsLeft = b
	return d
}
func Fn2408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aW, aX, aY, aZ, a0, u, a1, a2, a3, a4, a5, a6, y, am, an int32
	var ao, ap, aq, a7, a8, a9, ba, bb, bc, bd, f, be, ar, Z, G, bf int32
	var as, bg, aa, bh, at, au, e, g, h, c, av, ab, bi, H, bj, I int32
	var aw, ac, ad, i, bk, ax, bl, ae, bm, ay, bn, bo, J, bp, az, bq int32
	var aA, br, bs, bt, bu, aB, bv, bw, aC, aD, aE, k, bx, aF, by, af int32
	var bz, aG, aH, aI, z, aJ, d, bA, aK, K, l, bB, bC, L, bD, bE int32
	var N, bF, bG, bH, ag, bI, bJ, bK, bL, bM, aL, aM, aN, ah, bN, bO int32
	var O, bP, bQ, P, Q, bR, bS, bT, bU, bV, ai, aO, bW, A, v, B int32
	var j, aj, ak, bX, aP, w, R, bY, bZ, S, b0, b1, T, b2, b3, b4 int32
	var al, b5, b6, b7, b8, b9, aQ, aR, aS, ca, cb, U, cc, cd, aT, ce int32
	var cf, V, W, X, C, D, Y, cg, ch, ci, aU, cj, aV, E, ck, n int32
	var o, p, q, r, s, t, cl, cm, cn, co, cp, cq, x, cr, cs, ct int32
	_, _, _, _ = bJ, bL, b6, b8
	F = 0
	aW = m.G1
	if aW == 2 {
		goto e
	}
	y = l0
	am = l1
	an = l2
	ao = F
	ap = F
	aq = F
f:
	a7 = m.G1
	if a7 == 2 {
		goto g
	}
	f = F
h:
	be = m.G1
	if be == 0 {
		goto i
	}
	Z = ao
	G = ap
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	at = Z
	au = aq
l:
	e = y
	g = am
	h = an
	c = at
	av = G
	ab = au
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = m.G1
	if bi != 0 {
		goto n
	}
	H = base.B2i32(h == 0)
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	ad = H
	i = ab
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	ae = ad
s:
	bm = m.G1
	ay = 0
	if base.B2i32(bm == ay)|base.B2i32(f == ay) != 0 {
		goto t
	}
	J = ae
u:
	bp = m.G1
	if J != 0 {
		goto v
	}
	az = 1
w:
	if az != 0 {
		goto x
	}
y:
	bv = m.G1
	if bv == 0 {
		goto z
	}
	aD = g
A:
	aE = aD
	k = J
B:
	bx = m.G1
	if bx == 0 {
		goto C
	}
	aG = e
	aH = c
D:
	aI = aG
	z = aE
	aJ = h
	d = aH
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto F
	}
	K = aI
	l = aJ
G:
	bB = m.G1
	if bB == 0 {
		goto H
	}
	L = K
I:
	bD = m.G1
	if bD == 0 {
		goto J
	}
	N = L
K:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
	ag = z
M:
	bI = m.G1
	if bI == 0 {
		goto N
	}
	aM = N
O:
	aN = aM
	ah = ag
P:
	bN = m.G1
	if bN == 0 {
		goto Q
	}
	O = aN
R:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(f == 3) != 0 {
		goto S
	}
T:
	P = O
	Q = ah
U:
	bR = m.G1
	if bR == 0 {
		goto V
	}
W:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
Y:
	bV = m.G1
	if bV == 0 {
		goto Z
	}
	aO = d
aa:
	bW = m.G1
	if bW == 0 {
		E = k
		goto b
	}
	A = P
	v = Q
	B = l
	j = aO
	aj = k
	ak = i
c:
	bX = m.G1
	if bX == 0 {
		goto ab
	}
	w = aj
	R = ak
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	S = R
ae:
	b0 = m.G1
	if b0 == 0 {
		goto af
	}
	T = S
ag:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 5) != 0 {
		goto ah
	}
	al = T
ai:
	b5 = m.G1
	if b5 == 0 {
		goto aj
	}
	aR = al
ak:
	aS = aR
al:
	ca = m.G1
	if ca == 0 {
		goto am
	}
	U = aS
an:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(f == 6) != 0 {
		goto ao
	}
ap:
	aT = U
aq:
	ce = m.G1
	if ce == 0 {
		goto ar
	}
as:
	V = A
	W = v
	X = B
	C = j
	D = w
	Y = aT
d:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 7) != 0 {
		goto at
	}
au:
	ci = m.G1
	if ci == 0 {
		goto av
	}
aw:
	cj = m.G1
	if cj != 0 {
		goto ax
	}
	aV = 0
ay:
	E = aV
b:
	ck = m.G1
	if ck == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	y = a1
	am = a6
	an = a2
	ao = a3
	ap = a4
	aq = a5
	goto f
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = t
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = s
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 24
	m.StepsLeft = b
	return 0
g:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	f = bd
	goto h
i:
	ar = 0
	Z = base.B2i32(y == ar)
	G = ar
	goto j
k:
	if Z != 0 {
		E = G
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bg
	aa = *(*int32)(unsafe.Add(a, uint32(as)+8))
	bh = base.B2i32(aa == 0)
	if aa == 0 {
		E = G
		goto b
	}
	at = aa
	au = bh
	goto l
n:
	H = av
	goto o
p:
	if H != 0 {
		A = e
		v = g
		B = h
		j = c
		aj = H
		ak = ab
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aw = I & 1
	if aw != 0 {
		A = e
		v = g
		B = h
		j = c
		aj = I
		ak = aw
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ac {
	case 0, 2:
	default:
		V = e
		W = g
		X = h
		C = c
		D = I
		Y = ac
		goto d
	}
	ad = base.B2i32(I&64 == 0)
	i = ac
	goto q
r:
	if ad == 0 {
		goto aA
	}
	ax = base.B2i32(i != 2)
	if ax == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
aC:
	ae = ax
	goto s
aA:
	aE = g
	k = 2835
	goto B
aB:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bl)
	goto aC
t:
	m.StepsLeft = b - 1
	bn = Fn2724(m, c)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		n = e
		o = g
		p = h
		q = c
		r = ae
		s = i
		t = 0
		goto a
	}
	J = bn
	goto u
v:
	az = bp
	goto w
x:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 1) != 0 {
		goto aD
	}
aE:
	bs = m.G1
	if bs == 0 {
		goto aF
	}
	goto y
aD:
	m.StepsLeft = b - 1
	Fn2725(m, c)
	a = m.M
	b = m.StepsLeft
	aA = 1
	br = m.G1
	if br == aA {
		n = e
		o = g
		p = h
		q = c
		r = J
		s = i
		t = aA
		goto a
	}
	goto aE
aF:
	bt = 3
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aB = bu & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aB)
	V = e
	W = g
	X = h
	C = c
	D = aB
	Y = i
	goto d
z:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aC = bw & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aC)
	aD = aC
	goto A
C:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = by
	af = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	bz = base.B2i32(af == 0)
	if af == 0 {
		E = k
		goto b
	}
	aG = bz
	aH = af
	goto D
F:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = base.B2i32(aK == 0)
	l = aK
	goto G
H:
	if K != 0 {
		P = K
		Q = z
		goto U
	}
	bC = *(*int32)(unsafe.Add(a, _consts[21]))
	L = base.B2i32(bC == 0)
	goto I
J:
	if L != 0 {
		aN = L
		ah = z
		goto P
	}
	bE = *(*int32)(unsafe.Add(a, _consts[22]))
	N = bE
	goto K
L:
	m.StepsLeft = b - 1
	bG = m.T0[N].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		n = N
		o = z
		p = l
		q = d
		r = k
		s = i
		t = 2
		goto a
	}
	ag = bG
	goto M
N:
	bJ = 28484984
	bK = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = bK - ag
	bL = 28485020
	bM = *(*int32)(unsafe.Add(a, _consts[24]))
	aL = bM - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aL
	aM = aL
	goto O
Q:
	bO = *(*int32)(unsafe.Add(a, _consts[25]))
	O = bO
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		n = O
		o = ah
		p = l
		q = d
		r = k
		s = i
		t = 3
		goto a
	}
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	bS = 4
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bS)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	goto W
X:
	m.StepsLeft = b - 1
	Fn2725(m, d)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		n = P
		o = Q
		p = l
		q = d
		r = k
		s = i
		t = 4
		goto a
	}
	goto Y
Z:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ai != 0 {
		aI = P
		z = Q
		aJ = l
		d = ai
		goto E
	}
	aO = ai
	goto aa
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = aP
	R = base.B2i32(aP == 0)
	goto ac
ad:
	if R != 0 {
		aT = R
		goto aq
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[21]))
	S = base.B2i32(bZ == 0)
	goto ae
af:
	if S != 0 {
		aS = S
		goto al
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[22]))
	T = b1
	goto ag
ah:
	m.StepsLeft = b - 1
	b3 = m.T0[T].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		n = A
		o = v
		p = B
		q = j
		r = w
		s = T
		t = 5
		goto a
	}
	al = b3
	goto ai
aj:
	b6 = 28484984
	b7 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = b7 - al
	b8 = 28485020
	b9 = *(*int32)(unsafe.Add(a, _consts[24]))
	aQ = b9 - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aQ
	aR = aQ
	goto ak
am:
	cb = *(*int32)(unsafe.Add(a, _consts[25]))
	U = cb
	goto an
ao:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		n = A
		o = v
		p = B
		q = j
		r = w
		s = U
		t = 6
		goto a
	}
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	cf = 4
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	goto as
at:
	m.StepsLeft = b - 1
	Fn2725(m, C)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		n = V
		o = W
		p = X
		q = C
		r = D
		s = Y
		t = 7
		goto a
	}
	goto au
av:
	aU = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if aU != 0 {
		e = V
		g = W
		h = X
		c = aU
		av = D
		ab = Y
		goto m
	}
	goto aw
ax:
	aV = D
	goto ay
az:
	m.StepsLeft = b
	return E
}
func Fn2508(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bs, bt, bu, bv, bw, n, bx, by, bz, bA, bB, bC, bD, c, ai int32
	var aG, aH, aI, aJ, r, bE, bF, bG, bH, bI, bJ, bK, d, bL, bM, aK int32
	var aL, aM, bN, H, e, s, f, bO, u, bP, aN, aO, bQ, bR, bS, bT int32
	var bU, aP, bV, t, bW, bX, bY, bZ, b0, b1, b2, aQ, b3, b4, b5, aR int32
	var aS, aj, b6, aT, b7, b8, b9, ca, cb, cc, cd, ce, cf, aU, cg, ch int32
	var ci, cj, ck, I, cl, cm, aV, cn, co, v, cp, cq, cr, aW, cs, ak int32
	var ct, aX, cu, cv, J, cw, cx, cy, aY, K, cz, L, cA, aZ, cB, a0 int32
	var cC, al, N, O, w, cD, am, P, a1, a2, an, a3, cE, ao, Q, R int32
	var cF, a4, cG, cH, cI, cJ, cK, S, cL, cM, cN, cO, ap, aq, x, a5 int32
	var cP, cQ, cR, cS, cT, cU, cV, a6, cW, cX, ar, as, cY, a7, cZ, c0 int32
	var a8, c1, c2, c3, c4, c5, c6, c7, T, c8, c9, da, a9, db, U, dc int32
	var dd, V, de, df, dg, ba, dh, y, W, at, di, dj, dk, dl, bb, X int32
	var dm, dn, do, dp, bc, Y, bd, z, A, dq, be, B, dr, ds, dt, Z int32
	var du, dv, p, dw, aa, ab, dx, bf, dy, dz, dA, dB, dC, ac, dD, dE int32
	var dF, dG, au, av, C, bg, dH, dI, dJ, dK, dL, dM, dN, bh, dO, dP int32
	var aw, ax, dQ, bi, dR, dS, bj, dT, dU, dV, dW, dX, dY, dZ, ad, d0 int32
	var d1, d2, bk, d3, ay, d4, ae, az, d5, d6, d7, aA, d8, af, d9, bl int32
	var ea, eb, ec, ed, ee, ag, ef, eg, eh, ei, aB, aC, D, bm, ej, ek int32
	var el, em, en, eo, ep, bn, eq, er, aD, aE, es, bo, et, eu, bp, ev int32
	var ew, ex, ey, ez, eA, eB, ah, eC, eD, eE, bq, eF, br, E, F, eG int32
	var g, h, i, j, k, l, eH, eI, eJ, eK, eL, eM, o, eN, eO, eP int32
	var eQ, G, eR, aF int64
	q = 0
	bs = m.G1
	if bs == 2 {
		goto g
	}
	c = l0
	G = l1
	ai = l2
	aG = q
	aH = q
	aI = q
	aJ = q
	r = q
h:
	bE = m.G1
	if bE == 2 {
		goto i
	}
	d = q
j:
	bL = m.G1
	if bL == 0 {
		goto k
	}
	H = aG
	e = aH
	s = aI
	f = aJ
l:
	bO = m.G1
	if bO == 0 {
		goto m
	}
	u = H
n:
	bP = m.G1
	aN = 0
	if base.B2i32(bP == aN)|base.B2i32(d == aN) != 0 {
		goto o
	}
p:
	ck = m.G1
	if ck == 0 {
		aV = u
		goto q
	}
	I = u
r:
	cl = m.G1
	if cl == 0 {
		goto s
	}
t:
	aV = I
q:
	cn = m.G1
	if cn == 0 {
		goto u
	}
	v = aV
v:
	cp = m.G1
	if cp == 0 {
		goto w
	}
x:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	ak = v
z:
	ct = m.G1
	if ct == 0 {
		K = ak
		goto A
	}
	aX = ak
B:
	cu = m.G1
	if cu == 0 {
		goto C
	}
	J = aX
D:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(d == 2) != 0 {
		goto E
	}
	aY = J
F:
	K = aY
A:
	cz = m.G1
	if cz != 0 {
		goto G
	}
	L = base.B2i32(K != 100)
H:
	cA = m.G1
	if cA == 0 {
		goto I
	}
	al = K
	N = e
	O = L
	w = r
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	ao = al
	Q = N
	R = O
L:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
	U = Q
N:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	V = ao
P:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(d == 4) != 0 {
		goto Q
	}
	ba = V
R:
	dh = m.G1
	if dh == 0 {
		goto S
	}
	y = ba
	W = U
	at = R
T:
	di = m.G1
	if di == 0 {
		goto U
	}
	Y = y
	bd = W
	z = at
	A = w
V:
	dq = m.G1
	if dq == 0 {
		goto W
	}
	B = bd
X:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
	Z = Y
Z:
	du = m.G1
	if du == 0 {
		goto aa
	}
	p = c
ab:
	dw = m.G1
	if dw == 0 {
		goto ac
	}
	aa = Z
	ab = B
ad:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	ay = ab
af:
	d4 = m.G1
	if d4 == 0 {
		E = aa
		F = ay
		goto b
	}
	ae = aa
	az = ay
ag:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(d == 7) != 0 {
		goto ah
	}
	aA = az
ai:
	d8 = m.G1
	if d8 == 0 {
		goto aj
	}
	af = aA
ak:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(d == 8) != 0 {
		goto al
	}
	br = af
am:
	E = ae
	F = br
b:
	eG = m.G1
	if eG == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 36
	bw = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	by = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+32))
	eQ = *(*int64)(unsafe.Add(a, uint32(n)+4))
	c = bx
	G = eQ
	ai = by
	aG = bz
	aH = bA
	aI = bB
	aJ = bC
	r = bD
	goto h
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = l
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = k
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 36
	m.StepsLeft = b
	return 0
i:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	d = bK
	goto j
k:
	bM = m.G0
	aK = bM - 48
	m.G0 = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+57)))
	H = aM
	e = aL
	s = base.B2i32(bN&144 == 0)
	f = aK
	goto l
m:
	if s != 0 {
		I = H
		goto r
	}
	u = H + 40
	goto n
o:
	aO = 0
	bQ = m.G1
	if bQ == 2 {
		goto ao
	}
	t = u
	aF = G
ap:
	bW = m.G1
	if bW == 2 {
		goto aq
	}
	aQ = aO
ar:
	b3 = m.G1
	b4 = m.G1
	if b4 != 0 {
		goto as
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	aR = base.B2i32(b5&144 == 0)
at:
	if aR != 0 {
		goto au
	}
	aS = 1
av:
	aj = 0
	b6 = m.G1
	if base.B2i32(b6 == aj)|base.B2i32(aQ == aj) != 0 {
		goto aw
	}
	aT = aj
ax:
	if aT != 0 {
		goto ay
	}
az:
	b8 = m.G1
	if b8 == 0 {
		goto aA
	}
c:
	cj = m.G1
	if cj == 1 {
		g = c
		h = u
		i = e
		j = s
		k = r
		l = 0
		goto a
	}
	goto p
ao:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(aP)))
	eR = *(*int64)(unsafe.Add(a, uint32(aP)+4))
	t = bV
	aF = eR
	goto ap
aB:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = t
	*(*int64)(unsafe.Add(a, uint32(aU)+4)) = aF
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	goto c
aq:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aQ = b2
	goto ar
as:
	aR = aO
	goto at
au:
	aS = b3
	goto av
aw:
	aT = aS
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2352(m, t)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto aB
	}
	goto az
aA:
	b9 = 4
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(b9)
	*(*int64)(unsafe.Add(a, uint32(t))) = aF
	goto c
s:
	cm = 4
	*(*uint16)(unsafe.Add(a, uint32(I)+56)) = uint16(cm)
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = G
	goto t
u:
	co = *(*int32)(unsafe.Add(a, uint32(e)+32))
	v = base.B2i32(co < 5)
	goto v
w:
	if v != 0 {
		aX = v
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 4
	goto x
y:
	m.StepsLeft = b - 1
	cr = Fn2353(m, e)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cs = m.G1
	if cs == aW {
		g = c
		h = v
		i = e
		j = s
		k = r
		l = aW
		goto a
	}
	ak = cr
	goto z
C:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = cv
	goto D
E:
	m.StepsLeft = b - 1
	cx = Fn2335(m, J)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		g = c
		h = J
		i = e
		j = s
		k = r
		l = 2
		goto a
	}
	aY = cx
	goto F
G:
	L = s
	goto H
I:
	if L != 0 {
		Y = K
		bd = e
		z = L
		A = r
		goto V
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+96))
	a0 = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+54)))
	al = 25239482
	N = a0
	O = aZ
	w = base.B2i32(uint32(cC) <= uint32(aZ))
	goto J
K:
	if w == 0 {
		goto aC
	}
	an = al
	a3 = O
aD:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	ao = an
	Q = cE
	R = a3
	goto L
aC:
	am = N + O<<2 + 84
	P = *(*int32)(unsafe.Add(a, uint32(am)))
	if 11 < uint32(P) {
		y = P
		W = N
		at = am
		goto T
	}
	if P == 7 {
		goto aE
	}
	a1 = 25218980
aF:
	if P != 0 {
		goto aG
	}
	a2 = 25239482
aH:
	an = a2
	a3 = am
	goto aD
aE:
	a1 = 25242496
	goto aF
aG:
	a2 = a1
	goto aH
M:
	a4 = 0
	cG = m.G1
	if cG == 2 {
		goto aI
	}
	ap = Q
	aq = 25203616
	x = f
	a5 = a4
aJ:
	cP = m.G1
	if cP == 2 {
		goto aK
	}
	a6 = a4
aL:
	cW = m.G1
	if cW == 0 {
		goto aM
	}
	as = a5
aN:
	cY = m.G1
	a7 = 0
	if base.B2i32(cY == a7)|base.B2i32(a6 == a7) != 0 {
		goto aO
	}
	a8 = x
aP:
	c1 = m.G1
	if c1 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	db = m.G1
	if db == 1 {
		g = c
		h = ao
		i = Q
		j = R
		k = w
		l = 3
		goto a
	}
	U = a9
	goto N
aI:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(S)))
	cM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ap = cL
	aq = cM
	x = cN
	a5 = cO
	goto aJ
aR:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ap
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = as
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	a9 = 0
	goto d
aK:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	a6 = cV
	goto aL
aM:
	cX = m.G0
	ar = cX - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = x
	as = ar
	goto aN
aO:
	m.StepsLeft = b - 1
	cZ = Fn2365(m, ap, aq, x)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aR
	}
	a8 = cZ
	goto aP
aQ:
	m.G0 = as + 16
	a9 = a8
	goto d
O:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = dd
	goto P
Q:
	m.StepsLeft = b - 1
	df = Fn2341(m, V)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		g = c
		h = V
		i = U
		j = R
		k = w
		l = 4
		goto a
	}
	ba = df
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	E = 1
	F = U
	goto b
U:
	dj = int32(*(*int16)(unsafe.Add(a, uint32(W)+52)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj<<2+at)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dk
	if 128 <= uint32(y) {
		goto aS
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[26]))))
	bb = dl
aT:
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	X = *(*int32)(unsafe.Add(a, uint32(W)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	dm = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(dm)+11)) = uint8(dn)
	do = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	dp = do | 16
	*(*uint8)(unsafe.Add(a, uint32(X)+1)) = uint8(dp)
	bc = 0
	E = bc
	F = bc
	goto b
aS:
	bb = int32(uint32(y-12) >> 1)
	goto aT
W:
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if be != 0 {
		B = be
		goto X
	}
	E = Y
	F = 0
	goto b
Y:
	m.StepsLeft = b - 1
	ds = Fn2341(m, B)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		g = c
		h = Y
		i = B
		j = z
		k = A
		l = 5
		goto a
	}
	Z = ds
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = dv
	goto ab
ac:
	if Z != 0 {
		ae = Z
		az = B
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = G
	aa = 1
	ab = f + 16
	goto ad
ae:
	bf = 0
	dy = m.G1
	if dy == 2 {
		goto aU
	}
	au = p
	av = 25284068
	C = ab
	bg = bf
aV:
	dH = m.G1
	if dH == 2 {
		goto aW
	}
	bh = bf
aX:
	dO = m.G1
	if dO == 0 {
		goto aY
	}
	ax = bg
aZ:
	dQ = m.G1
	bi = 0
	if base.B2i32(dQ == bi)|base.B2i32(bh == bi) != 0 {
		goto a0
	}
	bj = C
a1:
	dT = m.G1
	if dT == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d3 = m.G1
	if d3 == 1 {
		g = p
		h = aa
		i = ab
		j = z
		k = A
		l = 6
		goto a
	}
	ay = bk
	goto af
aU:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(ac)))
	dE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	au = dD
	av = dE
	C = dF
	bg = dG
	goto aV
a3:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = au
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ax
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	bk = 0
	goto e
aW:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bh = dN
	goto aX
aY:
	dP = m.G0
	aw = dP - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = C
	ax = aw
	goto aZ
a0:
	m.StepsLeft = b - 1
	dR = Fn2365(m, au, av, C)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto a3
	}
	bj = dR
	goto a1
a2:
	m.G0 = ax + 16
	bk = bj
	goto e
ah:
	m.StepsLeft = b - 1
	d6 = Fn2358(m, p)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		g = p
		h = ae
		i = az
		j = z
		k = A
		l = 7
		goto a
	}
	aA = d6
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aA
	af = f + 32
	goto ak
al:
	bl = 0
	ea = m.G1
	if ea == 2 {
		goto a4
	}
	aB = p
	aC = 25208998
	D = af
	bm = bl
a5:
	ej = m.G1
	if ej == 2 {
		goto a6
	}
	bn = bl
a7:
	eq = m.G1
	if eq == 0 {
		goto a8
	}
	aE = bm
a9:
	es = m.G1
	bo = 0
	if base.B2i32(es == bo)|base.B2i32(bn == bo) != 0 {
		goto ba
	}
	bp = D
bb:
	ev = m.G1
	if ev == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eF = m.G1
	if eF == 1 {
		g = p
		h = ae
		i = af
		j = z
		k = A
		l = 8
		goto a
	}
	br = bq
	goto am
a4:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 16
	ee = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ag)))
	eg = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aB = ef
	aC = eg
	D = eh
	bm = ei
	goto a5
bd:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aE
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	bq = 0
	goto f
a6:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bn = ep
	goto a7
a8:
	er = m.G0
	aD = er - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = D
	aE = aD
	goto a9
ba:
	m.StepsLeft = b - 1
	et = Fn2365(m, aB, aC, D)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto bd
	}
	bp = et
	goto bb
bc:
	m.G0 = aE + 16
	bq = bp
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(ai))) = F
	m.G0 = f + 48
	m.StepsLeft = b
	return E
}
func Fn2606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aG, aH, aI, aJ, aK, g, aL, aM, aN, aO, aP, aQ, aR, h, l int32
	var n, e, ac, ad, ae, aS, aT, aU, aV, aW, aX, aY, u, aZ, a0, af int32
	var A, ag, j, B, ah, C, D, E, ai, a1, a2, aj, v, F, ak, a3 int32
	var a4, al, am, an, ao, G, H, a5, ap, a6, o, p, c, d, a7, a8 int32
	var aq, ar, a9, ba, k, as, bb, bc, at, au, I, bd, be, q, bf, bg int32
	var av, w, J, K, r, bh, aw, bi, bj, ax, bk, bl, ay, L, N, az int32
	var bm, aA, bn, bo, bp, O, P, Q, aB, bq, x, R, br, aC, bs, bt int32
	var y, aD, S, s, bu, bv, bw, T, z, bx, by, U, bz, bA, bB, aE int32
	var aF, bC, f, bD, V, W, X, Y, Z, aa, ab, bE, bF, bG, bH, bI int32
	var bJ, i, bK, bL, bM int32
	t = 0
	aG = m.G1
	if aG == 2 {
		goto g
	}
	h = l0
	l = l1
	n = l2
	e = l3
	ac = t
	ad = t
	ae = t
h:
	aS = m.G1
	if aS == 2 {
		goto i
	}
	u = t
j:
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	o = l
	p = ac
	c = ad
	d = ae
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	w = h
	J = o
	K = n
	r = p
n:
	bh = m.G1
	aw = 0
	if base.B2i32(bh == aw)|base.B2i32(u == aw) != 0 {
		goto o
	}
	ax = w
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	ay = ax
	L = J
	N = K
	az = r
r:
	bm = m.G1
	if bm == 0 {
		goto s
	}
	x = ay
	R = az
t:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(u == 1) != 0 {
		goto u
	}
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	y = x
	aD = L
	S = N
	s = R
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	T = c
	z = d
z:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	U = aD
B:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(u == 2) != 0 {
		goto C
	}
	aE = s
D:
	aF = aE
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
G:
	f = aF
a:
	bD = m.G1
	if bD == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 28
	aK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aL
	l = aR
	n = aM
	e = aN
	ac = aO
	ad = aP
	ae = aQ
	goto h
b:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ab
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aa
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 28
	m.StepsLeft = b
	return 0
i:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	u = aY
	goto j
k:
	if l == 0 {
		goto I
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if af <= 0 {
		f = 1
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ag = af - 1
	j = ag
	B = A + ag<<4
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if ah == 0 {
		goto c
	}
	C = ah
	D = l
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if E == ai {
		goto L
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[27]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[27]))))
	if a1 != a2 {
		goto c
	}
M:
	aj = 1
	C = C + aj
	D = D + aj
	goto K
d:
	G = *(*int32)(unsafe.Add(a, uint32(ao+an<<4)+4))
	if G == 0 {
		goto N
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a5
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)+64))
	o = n - 7
	p = a6
	c = H
	d = ap
	goto l
e:
	an = 0
	ao = am
	goto d
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	am = a0
	goto e
O:
	f = al
	goto a
c:
	if j != 0 {
		goto f
	}
	v = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[28]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l+v))))
	if F == ak {
		goto Q
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[27]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[27]))))
	if a3 != a4 {
		goto f
	}
R:
	v = v + 1
	goto P
L:
	if E != 0 {
		goto M
	}
	if 0 <= j {
		an = j
		ao = A
		goto d
	}
	m.StepsLeft = b
	return 1
f:
	al = 1
	if 0 < j {
		j = j - al
		B = B - 16
		goto J
	}
	goto O
Q:
	if F == 0 {
		am = A
		goto e
	}
	goto R
N:
	m.StepsLeft = b
	return 1
m:
	switch o {
	case 0:
		goto S
	default:
		y = h
		aD = o
		S = n
		s = p
		goto x
	case 20:
		goto T
	case 21:
		goto U
	case 28:
		goto V
	case 31:
	case 35:
		ay = h
		L = o
		N = n
		az = p
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	at = bb - bc
	if as < at {
		goto W
	}
	au = as
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	I = 0
	if 255 < uint32(k) {
		f = I
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(k)
	bd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	be = *(*int32)(unsafe.Add(a, uint32(c)+40))
	q = bd - be
	if k == q {
		f = I
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if bf&2 != 0 {
		f = I
		goto a
	}
	bg = base.B2i32(q < k)
	if q < k {
		goto Y
	}
	av = q
Z:
	w = c + 36
	J = q
	K = bg
	r = av
	goto n
V:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	m.StepsLeft = b
	return 0
U:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+232))
	if aq != 0 {
		goto aa
	}
	ar = d + 68
ab:
	a9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	m.StepsLeft = b
	return 0
T:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	m.StepsLeft = b
	return 0
S:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	m.StepsLeft = b
	return 0
aa:
	ar = aq + 8
	goto ab
W:
	au = at
	goto X
Y:
	av = k
	goto Z
o:
	m.StepsLeft = b - 1
	bi = Fn2607(m, d, w, r)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		V = w
		W = J
		X = K
		Y = r
		Z = c
		aa = d
		ab = 0
		goto b
	}
	ax = bi
	goto p
q:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bl - r&65535
	m.StepsLeft = b
	return 0
s:
	aA = 0
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bn != 0 {
		f = aA
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if bo != 0 {
		f = aA
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bp + 1
	O = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if O != 0 {
		goto ac
	}
	aB = O
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+228))
	x = bq
	R = aB
	goto t
ac:
	P = O
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = 1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+48))
	if Q != 0 {
		P = Q
		goto ae
	}
	aB = Q
	goto ad
u:
	m.StepsLeft = b - 1
	Fn2608(m, x, 0)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bs = m.G1
	if bs == aC {
		V = x
		W = L
		X = N
		Y = R
		Z = c
		aa = d
		ab = aC
		goto b
	}
	goto v
w:
	m.StepsLeft = b
	return 0
y:
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	bw = *(*int32)(unsafe.Add(a, uint32(y)+480))
	T = bw
	z = bv
	goto z
A:
	if z == 0 {
		aF = 12
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(z)+40))
	U = by
	goto B
C:
	m.StepsLeft = b - 1
	bA = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, s, S, e)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		V = y
		W = U
		X = S
		Y = s
		Z = T
		aa = z
		ab = 2
		goto b
	}
	aE = bA
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(y)+480)) = T
	goto G
H:
	m.StepsLeft = b
	return f
}
func Fn2715(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aX, aY, aZ, a0, a1, e, a2, a3, a4, a5, a6, a7, a8, b, ad int32
	var ae, af, ag, ah, ai, a9, ba, bb, bc, bd, be, bf, p, bg, aj, G int32
	var bh, j, ak, al, am, k, an, H, ao, ap, I, aq, q, bi, r, s int32
	var t, d, l, J, bj, ar, bk, K, L, bl, u, n, bm, as, bn, bo int32
	var v, bp, at, au, w, x, bq, N, O, br, av, P, bs, aw, bt, y int32
	var g, bu, z, bv, ax, bw, ay, bx, az, h, A, B, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, Q, aK, aL, by, aM, bz, aN, bA, bB, R int32
	var C, S, bC, bD, bE, o, bF, bG, bH, T, U, V, W, X, bI, bJ int32
	var bK, bL, bM, bN, f, bO, bP, bQ int32
	var aO, bR, bS, aP, Y, bT, bU, bV, bW, bX, bY, aQ, aR, aS, bZ, aT int64
	var aU, D, E, F, Z, aV, b0, aa, b1, aW, ab, ac int64
	i = 0
	aO = 0
	aX = m.G1
	if aX == 2 {
		goto e
	}
	b = l0
	ad = i
	ae = i
	af = i
	ag = i
	ah = i
	aP = aO
	Y = aO
	ai = i
f:
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	p = i
h:
	bg = m.G1
	if bg == 0 {
		goto i
	}
	r = ad
	s = ae
	t = af
	d = ag
	l = ah
	E = aP
	F = Y
	J = ai
j:
	bj = m.G1
	if bj == 0 {
		goto k
	}
	u = r
	n = s
l:
	bm = m.G1
	as = 0
	if base.B2i32(bm == as)|base.B2i32(p == as) != 0 {
		goto m
	}
	v = u
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	au = v
p:
	w = au
	x = n
c:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	N = w
	O = x
d:
	br = m.G1
	if br == 0 {
		goto r
	}
s:
	av = N
	P = O
t:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	y = av
	g = t
v:
	bu = m.G1
	if bu == 0 {
		goto w
	}
	z = y
x:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(p == 1) != 0 {
		goto y
	}
z:
	ay = z
A:
	bx = m.G1
	if bx == 0 {
		goto B
	}
	aI = ay
	aJ = P
	Z = E
C:
	Q = aI
	aK = aJ
	aL = l
	aV = F
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	by = m.G1
	if by == 0 {
		goto E
	}
	R = Q
	C = aK
	S = aL
	aa = aV
F:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(p == 2) != 0 {
		goto G
	}
	o = C
H:
	bF = m.G1
	if bF == 0 {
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
e:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 44
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bR = *(*int64)(unsafe.Add(a, uint32(e)+24))
	bS = *(*int64)(unsafe.Add(a, uint32(e)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = a2
	ad = a8
	ae = a3
	af = a4
	ag = a5
	ah = a6
	aP = bR
	Y = bS
	ai = a7
	goto f
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = X
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = W
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = J
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 44
	m.StepsLeft = c
	return 0
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	p = bf
	goto h
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	G = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+224))
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if j <= 0 {
		q = j
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	al = 0
	if j != 1 {
		goto L
	}
	ap = al
	I = j
M:
	aq = ak + ap*48
	bX = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	if bX != 0 {
		q = I
		goto b
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = bY
	q = I
b:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if aQ == 0 {
		goto N
	}
	aR = 1
	aS = base.I64_extend_i32_u(G)
	bZ = base.I64_div_s(aQ-aR, aS)
	aT = bZ + aR
	aU = aT
	D = aS * aT
O:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	r = bi
	s = q
	t = base.B2i32(uint32(G) < uint32(aj))
	d = bh
	l = G
	E = D
	F = aU
	J = aj
	goto j
L:
	am = al
	k = ak + 56
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	an = k - 48
	bT = *(*int64)(unsafe.Add(a, uint32(an)))
	if bT == 0 {
		goto Q
	}
R:
	bV = *(*int64)(unsafe.Add(a, uint32(k)))
	if bV == 0 {
		goto S
	}
T:
	H = am + 2
	if j&2147483646 != H {
		am = H
		k = k + 96
		goto P
	}
	ao = base.B2i32(j&1 == 0)
	if j&1 == 0 {
		q = ao
		goto b
	}
	ap = H
	I = ao
	goto M
Q:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(an))) = bU
	goto R
S:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(k))) = bW
	goto T
N:
	aU = Y
	D = 0
	goto O
k:
	if r != 0 {
		w = r
		x = s
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	bk = base.B2i32(ar == 4)
	if ar == 4 {
		w = bk
		x = s
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		N = K
		O = L
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)+48))
	u = K
	n = bl
	goto l
m:
	m.StepsLeft = c - 1
	bn = m.T0[n].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		T = u
		U = n
		V = t
		W = l
		ab = E
		ac = F
		X = 0
		goto a
	}
	v = bn
	goto n
o:
	at = base.B2i32(v&512 == 0)
	if v&512 == 0 {
		N = at
		O = n
		goto d
	}
	au = at
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(d))) = -2926318169871755815
	av = w
	P = x
	goto t
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto s
u:
	if t != 0 {
		goto U
	}
	aw = J
V:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	y = base.B2i32(bt == 4)
	g = aw
	goto v
U:
	aw = l
	goto V
w:
	if y != 0 {
		ay = y
		goto A
	}
	z = b + 52
	goto x
y:
	m.StepsLeft = c - 1
	Fn2310(m, 4, z)
	a = m.M
	c = m.StepsLeft
	ax = 1
	bw = m.G1
	if bw == ax {
		T = z
		U = P
		V = g
		W = l
		ab = E
		ac = F
		X = ax
		goto a
	}
	goto z
B:
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = 16711935
	A = 8
	B = 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(az&h, A) | base.I32_rotr(az, B)&h
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = base.I32_rotr(aA&h, A) | base.I32_rotr(aA, B)&h
	aB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_rotr(aB&h, A) | base.I32_rotr(aB, B)&h
	aC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = base.I32_rotr(aC&h, A) | base.I32_rotr(aC, B)&h
	aD = g - 28
	aE = 0
	aF = base.B2i32(aD == aE)
	if aF == aE {
		goto W
	}
	aH = aF
X:
	aI = 0 - g
	aJ = aH
	Z = base.I64_extend_i32_u(g)
	goto C
W:
	aG = d + 28
	base.MemoryFill(m, aG, int32(0), aD)
	aH = aG
	goto X
E:
	aM = Q + g
	bz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if !(uint32(bz) <= uint32(aM)) {
		b0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
		aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
		bA = *(*int32)(unsafe.Add(a, uint32(aN)))
		bB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
		R = aM
		C = aN
		S = bB
		aa = b0
		goto F
	}
	m.StepsLeft = c
	return 0
G:
	m.StepsLeft = c - 1
	bD = m.T0[S].(func(*base.Module, int32, int32, int32, int64) int32)(m, C, d, g, aa)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		T = R
		U = C
		V = g
		W = S
		ab = Z
		ac = aa
		X = 2
		goto a
	}
	o = bD
	goto H
I:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	aW = b1 + Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	bG = base.B2i32(o == 0)
	if o == 0 {
		Q = R
		aK = o
		aL = bG
		aV = aW
		goto D
	}
	goto J
K:
	m.StepsLeft = c
	return o
}
func Fn2774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aC, aD, aE, aF, aG, g, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var j, o, w, x, S, T, U, V, W, aQ, aR, aS, aT, aU, aV, aW int32
	var l, aX, X, aY, Y, Z, aa, ab, ac, y, C, e, N, D, ad, aZ int32
	var ae, a0, af, a1, a2, ag, ah, ai, aj, ak, E, a3, al, O, F, a4 int32
	var a5, G, a6, am, a7, b, d, h, a8, a9, ba, bb, bc, bd, be, bf int32
	var an, bg, bh, bi, bj, bk, H, bl, bm, I, bn, bo, bp, P, bq, br int32
	var bs, bt, bu, ao, ap, aq, bv, bw, J, bx, by, p, q, n, bz, ar int32
	var z, A, bA, as, bB, bC, bD, Q, bE, R, bF, bG, bH, at, B, bI int32
	var au, bJ, av, f, aw, bK, ax, bL, K, r, s, t, u, bM, bN, bO int32
	var bP, bQ, bR, i, bS, bT, bU int32
	var bV, ay, az, aA, v, L, aB int64
	_, _ = br, bt
	k = 0
	aC = m.G1
	if aC == 2 {
		goto d
	}
	j = l0
	o = l1
	w = l2
	x = l3
	S = k
	T = k
	U = k
	V = k
	ay = 0
	W = k
e:
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	l = k
g:
	aX = m.G1
	if aX != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if 0 < o {
		goto i
	}
	Y = X
j:
	Z = w<<3 + 96
	az = base.I64_extend_i32_u(Z)
	if x != 0 {
		goto k
	}
	aA = az + 200
l:
	aa = o << 2
	ab = *(*int32)(unsafe.Add(a, uint32(j)+96))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab)))
	y = aa
	C = ab
	e = Y
	N = Z
	v = aA
	D = ac
	ad = base.B2i32(ac == 0)
m:
	aZ = m.G1
	ae = 0
	if ad&base.B2i32(aZ == ae) == ae {
		goto n
	}
	ak = y
	E = C
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	O = ak
	F = D
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	G = O
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	b = G
	d = E
	h = F
u:
	a8 = m.G1
	if a8 == 0 {
		goto v
	}
w:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
y:
	bh = m.G1
	if bh == 0 {
		p = b
		q = d
		n = h
		goto b
	}
c:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	H = d
A:
	bl = m.G1
	if bl == 0 {
		goto B
	}
	I = H
C:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(l == 2) != 0 {
		goto D
	}
	P = I
E:
	bq = m.G1
	if bq == 0 {
		goto F
	}
	ap = P
G:
	aq = ap
H:
	bv = m.G1
	if bv == 0 {
		goto I
	}
	J = aq
J:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(l == 3) != 0 {
		goto K
	}
L:
	p = b
	q = J
	n = h
b:
	bz = m.G1
	if bz == 0 {
		goto M
	}
	z = p
	A = q
N:
	bA = m.G1
	if A != 0 {
		goto O
	}
	as = 1
P:
	if as != 0 {
		goto Q
	}
	R = z
R:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(l == 5) != 0 {
		goto S
	}
	at = R
T:
	B = at
U:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	av = A
W:
	f = B
	aw = av
X:
	bK = m.G1
	if bK == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 44
	aG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bV = *(*int64)(unsafe.Add(a, uint32(g)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+40))
	j = aH
	o = aI
	w = aJ
	x = aK
	S = aL
	T = aM
	U = aN
	V = aP
	ay = bV
	W = aO
	goto e
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = u
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = N
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 44
	m.StepsLeft = c
	return 0
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	l = aW
	goto g
h:
	y = S
	C = T
	e = U
	N = V
	v = ay
	D = W
	ad = k
	goto m
i:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Y = X + (aY-o)*40
	goto j
k:
	aA = az
	goto l
n:
	a0 = m.G1
	af = 0
	if base.B2i32(a0 == af)|base.B2i32(l == af) != 0 {
		goto Z
	}
aa:
	a2 = m.G1
	if a2 == 0 {
		goto ab
	}
	ai = y
	aj = C
ac:
	ak = ai
	E = aj
	goto o
Z:
	m.StepsLeft = c - 1
	Fn2741(m, j, D)
	a = m.M
	c = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		r = y
		s = C
		t = D
		u = 0
		goto a
	}
	goto aa
ab:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+96))
	ah = ag + y
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = ah
	aj = ag
	goto ac
p:
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	O = al
	F = base.B2i32(base.I64_extend_i32_s(al) < v)
	goto q
r:
	if F != 0 {
		G = base.B2i32(O <= 0)
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	f = a5
	aw = E
	goto X
t:
	if G != 0 {
		p = G
		q = E
		n = F
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b = a7
	d = am
	h = base.B2i32(am == 0)
	goto u
v:
	if h != 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(a9) <= uint32(b) {
		goto ad
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(ba) <= uint32(b) {
		goto ae
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(b) < uint32(bc)) {
		bd = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = bd
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = b
		p = b
		q = d
		n = h
		goto b
	}
ad:
	be = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if be == 0 {
		goto c
	}
	goto w
ae:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b
	p = b
	q = d
	n = h
	goto b
x:
	m.StepsLeft = c - 1
	Fn2275(m, d, b)
	a = m.M
	c = m.StepsLeft
	an = 1
	bg = m.G1
	if bg == an {
		r = b
		s = d
		t = h
		u = an
		goto a
	}
	goto y
z:
	bj = base.B2i32(b == 0)
	if b == 0 {
		p = b
		q = bj
		n = h
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, _consts[21]))
	H = base.B2i32(bk == 0)
	goto A
B:
	if H != 0 {
		aq = H
		goto H
	}
	bm = *(*int32)(unsafe.Add(a, _consts[22]))
	I = bm
	goto C
D:
	m.StepsLeft = c - 1
	bo = m.T0[I].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		r = b
		s = I
		t = h
		u = 2
		goto a
	}
	P = bo
	goto E
F:
	br = 28484984
	bs = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = bs - P
	bt = 28485020
	bu = *(*int32)(unsafe.Add(a, _consts[24]))
	ao = bu - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = ao
	ap = ao
	goto G
I:
	bw = *(*int32)(unsafe.Add(a, _consts[25]))
	J = bw
	goto J
K:
	m.StepsLeft = c - 1
	m.T0[J].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		r = b
		s = J
		t = h
		u = 3
		goto a
	}
	goto L
M:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+20))
	z = ar
	A = base.B2i32(ar == 0)
	goto N
O:
	as = bA
	goto P
Q:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 4) != 0 {
		goto af
	}
	Q = z
ag:
	bE = m.G1
	if bE == 0 {
		B = Q
		goto U
	}
	R = Q
	goto R
af:
	m.StepsLeft = c - 1
	bC = Fn2303(m, z, v)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		r = z
		s = A
		t = n
		u = 4
		goto a
	}
	Q = bC
	goto ag
S:
	m.StepsLeft = c - 1
	bG = Fn2287(m, v)
	a = m.M
	c = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		r = R
		s = A
		t = n
		u = 5
		goto a
	}
	at = bG
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	if B != 0 {
		*(*uint32)(unsafe.Add(a, uint32(e)+24)) = uint32(v)
		bJ = *(*int32)(unsafe.Add(a, uint32(j)+96))
		av = bJ
		goto W
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = au
	m.StepsLeft = c
	return au
Y:
	ax = 2
	*(*int32)(unsafe.Add(a, uint32(aw+o<<(uint(ax)%32)))) = f
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = L
	*(*uint16)(unsafe.Add(a, uint32(f)+52)) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = f + w<<(uint(ax)%32) + 84
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	if x == 0 {
		goto ah
	}
ai:
	m.StepsLeft = c
	return f
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = N + bL
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(K))) = aB
	goto ai
}
func Fn2789(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, aw, ax, ay, az, aA, o, aB, aC, aD, aE, aF, aG, b, f, S int32
	var T, J, K, aH, aI, aJ, aK, aL, aM, aN, g, aO, U, aP, y, L int32
	var aQ, V, W, h, X, p, aR, Y, e, z, aS, A, aT, aU, aV, Z int32
	var aW, aa, ab, ac, B, aX, ad, aY, aZ, N, a0, a1, C, a2, a3, D int32
	var a4, a5, ae, a6, O, a7, a8, a9, ba, bb, af, ag, ah, bc, bd, E int32
	var be, bf, q, bg, ai, F, aj, ak, al, am, an, bh, bi, ao, ap, d int32
	var u, v, bj, bk, w, bl, bm, bn, bo, bp, bq, r, br, aq, bs, bt int32
	var bu, bv, bw, G, bx, by, H, bz, bA, bB, P, bC, bD, bE, bF, bG int32
	var ar, as, at, bH, bI, I, bJ, bK, x, bL, bM, Q, bN, au, R, bO int32
	var bP, bQ, bR, av, bS, i, j, k, l, n, bT, bU, bV, bW, bX, bY int32
	var s, bZ, b0, b1 int32
	_, _, _, _ = a8, ba, bD, bF
	t = 0
	aw = m.G1
	if aw == 2 {
		goto g
	}
	b = l0
	f = l1
	S = t
	T = t
	J = t
	K = t
h:
	aH = m.G1
	if aH == 2 {
		goto i
	}
	g = t
j:
	aO = m.G1
	if aO == 0 {
		goto k
	}
	y = S
	L = T
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	V = K
n:
	W = y
	h = L
	X = J
	p = V
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aR = m.G1
	if aR == 0 {
		goto p
	}
	e = W
	z = X
q:
	aS = m.G1
	if aS == 0 {
		goto r
	}
	A = z
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	B = A
u:
	aX = m.G1
	ad = 0
	if base.B2i32(aX == ad)|base.B2i32(g == ad) != 0 {
		goto v
	}
w:
	aZ = m.G1
	if aZ == 0 {
		q = B
		goto b
	}
	N = B
f:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	C = N
y:
	a2 = m.G1
	if a2 == 0 {
		goto z
	}
	D = C
A:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	O = D
C:
	a7 = m.G1
	if a7 == 0 {
		goto D
	}
	ag = O
E:
	ah = ag
F:
	bc = m.G1
	if bc == 0 {
		goto G
	}
	E = ah
H:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
J:
	q = E
b:
	bg = m.G1
	if bg == 0 {
		goto K
	}
	al = e
	am = h
	an = p
L:
	bh = m.G1
	if bh == 0 {
		goto M
	}
	ao = am
N:
	ap = al
	d = ao
	u = q
	v = an
O:
	bj = m.G1
	if bj == 0 {
		goto P
	}
	w = ap
Q:
	bl = m.G1
	if bl == 0 {
		goto R
	}
	r = w
S:
	br = m.G1
	if r != 0 {
		goto T
	}
	aq = 1
U:
	if aq != 0 {
		goto V
	}
W:
	bv = m.G1
	if bv == 0 {
		goto X
	}
	G = r
Y:
	bx = m.G1
	if bx == 0 {
		goto Z
	}
	H = G
aa:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
	P = H
ac:
	bC = m.G1
	if bC == 0 {
		goto ad
	}
	as = P
ae:
	at = as
af:
	bH = m.G1
	if bH == 0 {
		goto ag
	}
	I = at
ah:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 5) != 0 {
		goto ai
	}
aj:
	x = I
c:
	bL = m.G1
	if bL == 0 {
		goto ak
	}
	Q = d
al:
	bN = m.G1
	if bN == 0 {
		goto am
	}
	R = Q
an:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 6) != 0 {
		goto ao
	}
e:
	bQ = m.G1
	if bQ == 0 {
		goto ap
	}
d:
	m.StepsLeft = c
	return
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 24
	aA = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b = aB
	f = aG
	S = aC
	T = aD
	J = aE
	K = aF
	goto h
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = n
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = l
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 24
	m.StepsLeft = c
	return
i:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	g = aN
	goto j
k:
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if U == 0 {
		goto d
	}
	aP = int32(*(*int16)(unsafe.Add(a, uint32(f)+34)))
	y = base.B2i32(aP <= 0)
	L = U
	goto l
m:
	if y != 0 {
		ap = y
		d = L
		u = J
		v = K
		goto O
	}
	V = 0
	goto n
p:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	e = Y
	z = base.B2i32(Y == 0)
	goto q
r:
	if z != 0 {
		q = z
		goto b
	}
	A = base.B2i32(b == 0)
	goto s
t:
	if A != 0 {
		N = A
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(aU) <= uint32(e) {
		goto aq
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(aV) <= uint32(e) {
		goto ar
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(e) < uint32(aW)) {
		aa = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = aa
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
		q = aa
		goto b
	}
aq:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+552))
	ac = base.B2i32(ab == 0)
	if ab == 0 {
		N = ac
		goto f
	}
	B = ac
	goto u
ar:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e
	q = Z
	goto b
v:
	m.StepsLeft = c - 1
	Fn2275(m, b, e)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		i = e
		j = h
		k = B
		l = p
		n = 0
		goto a
	}
	goto w
x:
	a1 = *(*int32)(unsafe.Add(a, _consts[21]))
	C = base.B2i32(a1 == 0)
	goto y
z:
	if C != 0 {
		ah = C
		goto F
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[22]))
	D = a3
	goto A
B:
	m.StepsLeft = c - 1
	a5 = m.T0[D].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	ae = 1
	a6 = m.G1
	if a6 == ae {
		i = e
		j = h
		k = D
		l = p
		n = ae
		goto a
	}
	O = a5
	goto C
D:
	a8 = 28484984
	a9 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = a9 - O
	ba = 28485020
	bb = *(*int32)(unsafe.Add(a, _consts[24]))
	af = bb - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = af
	ag = af
	goto E
G:
	bd = *(*int32)(unsafe.Add(a, _consts[25]))
	E = bd
	goto H
I:
	m.StepsLeft = c - 1
	m.T0[E].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		i = e
		j = h
		k = E
		l = p
		n = 2
		goto a
	}
	goto J
K:
	ai = h + 12
	F = p + 1
	aj = int32(*(*int16)(unsafe.Add(a, uint32(f)+34)))
	ak = base.B2i32(F < aj)
	if F < aj {
		W = ak
		h = ai
		X = q
		p = F
		goto o
	}
	al = ak
	am = ai
	an = F
	goto L
M:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = bi
	goto N
P:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+380))
	w = base.B2i32(uint32(bk) <= uint32(d))
	goto Q
R:
	if w != 0 {
		goto as
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bm) <= uint32(d) {
		goto at
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(bo)) {
		bp = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = bp
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		x = w
		goto c
	}
as:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+552))
	r = base.B2i32(bq == 0)
	goto S
at:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	x = w
	goto c
T:
	aq = br
	goto U
V:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 3) != 0 {
		goto au
	}
av:
	bu = m.G1
	if bu == 0 {
		x = r
		goto c
	}
	goto W
au:
	m.StepsLeft = c - 1
	Fn2275(m, b, d)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		i = r
		j = d
		k = u
		l = v
		n = 3
		goto a
	}
	goto av
X:
	if d == 0 {
		x = r
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, _consts[21]))
	G = base.B2i32(bw == 0)
	goto Y
Z:
	if G != 0 {
		at = G
		goto af
	}
	by = *(*int32)(unsafe.Add(a, _consts[22]))
	H = by
	goto aa
ab:
	m.StepsLeft = c - 1
	bA = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		i = H
		j = d
		k = u
		l = v
		n = 4
		goto a
	}
	P = bA
	goto ac
ad:
	bD = 28484984
	bE = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = bE - P
	bF = 28485020
	bG = *(*int32)(unsafe.Add(a, _consts[24]))
	ar = bG - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = ar
	as = ar
	goto ae
ag:
	bI = *(*int32)(unsafe.Add(a, _consts[25]))
	I = bI
	goto ah
ai:
	m.StepsLeft = c - 1
	m.T0[I].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		i = I
		j = d
		k = u
		l = v
		n = 5
		goto a
	}
	goto aj
ak:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	Q = bM
	goto al
am:
	if Q != 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if au == 0 {
		goto e
	}
	R = au
	goto an
ao:
	m.StepsLeft = c - 1
	Fn2524(m, b, R)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		i = x
		j = R
		k = u
		l = v
		n = 6
		goto a
	}
	goto e
ap:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if bR != 0 {
		goto d
	}
	av = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+34)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	if bS != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 0
	goto d
}
func Fn3076(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aK, aL, aM, aN, aO, f, aP, aQ, aR, aS, aT, aU, aV, aW, k int32
	var l, x, ai, R, aj, S, ak, aX, aY, aZ, a0, a1, a2, a3, g, a4 int32
	var a5, al, am, T, h, y, a6, E, a7, U, z, a8, A, B, an, ao int32
	var a9, ap, aq, ba, V, ar, as, at, au, W, X, Y, Z, bb, av, bc int32
	var bd, w, aw, F, G, be, bf, bg, ax, ay, H, I, J, C, bh, K int32
	var bi, az, bj, bk, e, i, aa, c, n, bl, bm, L, bn, bo, bp, ab int32
	var bq, aA, D, N, br, aB, bs, bt, bu, ac, bv, aC, bw, aD, ad, d int32
	var bx, O, by, bz, bA, bB, bC, bD, aE, aF, ae, bE, bF, bG, af, bH int32
	var bI, P, bJ, bK, Q, bL, bM, bN, ag, bO, bP, bQ, bR, bS, aG, aH int32
	var aI, aJ, bT, bU, ah, bV, bW, bX, bY, o, p, q, r, s, t, u int32
	var bZ, b0, b1, b2, b3, b4, j, b5, b6, b7 int32
	_, _ = bP, bR
	v = 0
	aK = m.G1
	if aK == 2 {
		goto g
	}
	k = l0
	l = l1
	x = l2
	ai = v
	R = v
	aj = v
	S = v
	ak = v
h:
	aX = m.G1
	if aX == 2 {
		goto i
	}
	g = v
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	T = ai
	h = aj
	y = ak
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	E = T
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	W = x
	X = E
	Y = R
	Z = S
p:
	bb = m.G1
	av = 0
	if base.B2i32(bb == av)|base.B2i32(g == av) != 0 {
		goto q
	}
r:
	bd = m.G1
	if bd == 0 {
		goto c
	}
	w = W
	aw = X
	F = Y
	G = Z
s:
	be = m.G1
	if be != 0 {
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bf == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bg == 0 {
		goto d
	}
	H = w
	I = F
	J = G
	C = 25262293
e:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	K = l
v:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	bk = m.G1
	if bk == 0 {
		goto c
	}
	e = K
	i = H
	aa = C
	c = I
	n = J
y:
	bl = m.G1
	if bl == 0 {
		goto z
	}
	L = k
A:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	ab = L
C:
	bq = m.G1
	if bq == 0 {
		goto D
	}
	D = ab
	N = aa
E:
	br = m.G1
	if D != 0 {
		goto F
	}
	aB = 1
G:
	if aB != 0 {
		goto H
	}
	aC = D
I:
	bw = m.G1
	if bw == 0 {
		goto J
	}
	ad = aC
	d = N
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	O = ad
M:
	by = m.G1
	if by == 0 {
		goto N
	}
	ae = O
O:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
Q:
	bG = m.G1
	if bG == 0 {
		goto b
	}
	af = ae
f:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	P = af
S:
	bJ = m.G1
	if bJ == 0 {
		goto T
	}
	Q = P
U:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
	ag = n
W:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	aH = Q
Y:
	aI = aH
	aJ = ag
Z:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	ah = aI
ab:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
b:
	bX = m.G1
	if bX == 0 {
		goto ad
	}
c:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
af:
	m.StepsLeft = b
	return
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 32
	aO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = aP
	l = aW
	x = aQ
	ai = aR
	R = aS
	aj = aT
	S = aU
	ak = aV
	goto h
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = u
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = y
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 32
	m.StepsLeft = b
	return
i:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	g = a3
	goto j
k:
	a5 = m.G0
	al = a5 - 32
	m.G0 = al
	am = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = base.B2i32(am == 0)
	h = al
	y = am
	goto l
m:
	if T != 0 {
		goto c
	}
	E = base.B2i32(x == 0)
	goto n
o:
	if E == 0 {
		goto ag
	}
	ar = x
	as = E
	at = R
	au = S
ah:
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	W = ar
	X = as
	Y = at
	Z = au
	goto p
ag:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	z = x
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+a8))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A+y))))
	if B == an {
		goto ak
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[27]))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[27]))))
	ba = base.B2i32(ap != aq)
	if ap != aq {
		goto al
	}
am:
	A = A + 1
	goto aj
an:
	ar = V
	as = A
	at = U
	au = ba
	goto ah
al:
	V = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if V != 0 {
		z = V
		goto ai
	}
	goto an
ak:
	if B != 0 {
		goto am
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a9 = base.B2i32(ao == 0)
	if ao == 0 {
		w = z
		aw = a9
		F = U
		G = B
		goto s
	}
	H = z
	I = U
	J = B
	C = 25262368
	goto e
q:
	m.StepsLeft = b - 1
	Fn2347(m, k, 25204540, h)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		o = k
		p = l
		q = W
		r = X
		s = Y
		t = Z
		u = 0
		goto a
	}
	goto r
t:
	ay = aw
ao:
	H = w
	I = F
	J = G
	C = ay
	goto e
d:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(w)+19)))
	if ax != 0 {
		e = l
		i = w
		aa = ax
		c = F
		n = G
		goto y
	}
	ay = 25232703
	goto ao
u:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	K = h + 16
	goto v
w:
	m.StepsLeft = b - 1
	Fn2347(m, k, 25204559, K)
	a = m.M
	b = m.StepsLeft
	az = 1
	bj = m.G1
	if bj == az {
		o = k
		p = K
		q = H
		r = C
		s = I
		t = J
		u = az
		goto a
	}
	goto x
z:
	bm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = bm
	goto A
B:
	m.StepsLeft = b - 1
	bo = Fn3132(m, c, L, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		o = L
		p = e
		q = i
		r = aa
		s = c
		t = n
		u = 2
		goto a
	}
	ab = bo
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	D = base.B2i32(aA == 0)
	N = aA
	goto E
F:
	aB = br
	goto G
H:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 3) != 0 {
		goto ap
	}
	ac = D
aq:
	bv = m.G1
	if bv == 0 {
		goto ar
	}
as:
	aC = ac
	goto I
ap:
	m.StepsLeft = b - 1
	bt = Fn3132(m, c, N, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		o = D
		p = e
		q = i
		r = N
		s = c
		t = n
		u = 3
		goto a
	}
	ac = bt
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	goto as
J:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = base.B2i32(aD == 0)
	d = aD
	goto K
L:
	if ad != 0 {
		goto b
	}
	O = base.B2i32(c == 0)
	goto M
N:
	if O != 0 {
		af = O
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bz) <= uint32(d) {
		goto at
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bA) <= uint32(d) {
		goto au
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(bC)) {
		bD = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = bD
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		goto b
	}
at:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+552))
	aF = base.B2i32(aE == 0)
	if aE == 0 {
		af = aF
		goto f
	}
	ae = aF
	goto O
au:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	goto b
P:
	m.StepsLeft = b - 1
	Fn2275(m, c, d)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		o = ae
		p = e
		q = i
		r = d
		s = c
		t = n
		u = 4
		goto a
	}
	goto Q
R:
	bI = *(*int32)(unsafe.Add(a, _consts[21]))
	P = base.B2i32(bI == 0)
	goto S
T:
	if P != 0 {
		aI = P
		aJ = n
		goto Z
	}
	bK = *(*int32)(unsafe.Add(a, _consts[22]))
	Q = bK
	goto U
V:
	m.StepsLeft = b - 1
	bM = m.T0[Q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		o = Q
		p = e
		q = i
		r = d
		s = c
		t = n
		u = 5
		goto a
	}
	ag = bM
	goto W
X:
	bP = 28484984
	bQ = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = bQ - ag
	bR = 28485020
	bS = *(*int32)(unsafe.Add(a, _consts[24]))
	aG = bS - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aG
	aH = aG
	goto Y
aa:
	bU = *(*int32)(unsafe.Add(a, _consts[25]))
	ah = bU
	goto ab
ac:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		o = ah
		p = e
		q = i
		r = d
		s = c
		t = aJ
		u = 6
		goto a
	}
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto c
ae:
	m.G0 = h + 32
	goto af
}
func Fn3135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, an, ao, ap, aq, ar, s, as, at, au, av, aw, c, A, t, W int32
	var X, ax, ay, az, aA, aB, aC, aD, e, aE, Y, u, h, aF, Z, aG int32
	var aa, aH, aI, B, aJ, aK, d, aL, aM, aN, aO, ab, aP, J, C, q int32
	var aQ, ac, aR, aS, ad, K, v, aT, L, N, O, aU, ae, w, i, aV int32
	var af, aW, aX, aY, P, aZ, ag, a0, a1, D, a2, a3, E, a4, a5, a6 int32
	var r, a7, a8, a9, x, ba, bb, bc, j, bd, be, F, bf, bg, bh, Q int32
	var bi, bj, bk, R, bl, bm, bn, y, bo, ah, S, bp, bq, G, br, bs int32
	var bt, ai, H, T, bu, p, U, bv, bw, f, g, bx, by, V, bz, bA int32
	var bB, k, l, n, o, bC, bD, bE, bF, bG, bH, z, bI, bJ, bK int32
	var aj, ak, al, am int64
	_, _ = bj, bm
	I = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	c = l0
	A = l1
	t = l2
	W = I
	X = I
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	e = I
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	u = W
	h = X
k:
	aF = m.G1
	if h != 0 {
		goto l
	}
	Z = 1
m:
	if Z == 0 {
		N = u
		O = h
		goto d
	}
	aG = m.G1
	aa = 0
	if base.B2i32(aG == aa)|base.B2i32(e == aa) != 0 {
		goto n
	}
	B = u
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	C = B
	q = h
q:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	N = C
	O = q
d:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	w = N
	i = O
v:
	aV = m.G1
	if i != 0 {
		goto w
	}
	af = 1
x:
	if af != 0 {
		goto y
	}
	ag = w
z:
	a0 = m.G1
	if a0 == 0 {
		goto A
	}
	D = ag
B:
	a2 = m.G1
	if a2 == 0 {
		goto C
	}
	E = D
D:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	r = E
F:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	x = i
H:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	j = r
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	F = x
L:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
	Q = F
N:
	bi = m.G1
	if bi == 0 {
		goto O
	}
	ah = j
	S = Q
P:
	bp = m.G1
	if bp == 0 {
		goto Q
	}
	G = ah
R:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	ai = G
T:
	H = ai
	T = S
U:
	bu = m.G1
	if bu|H == 0 {
		f = H
		g = T
		goto a
	}
	p = H
	U = T
e:
	bv = m.G1
	if bv == 0 {
		goto V
	}
	f = p
	g = U
a:
	bx = m.G1
	if bx == 0 {
		goto W
	}
	V = c
X:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
Z:
	bB = m.G1
	if bB == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	at = *(*int32)(unsafe.Add(a, uint32(s)+8))
	au = *(*int32)(unsafe.Add(a, uint32(s)+12))
	av = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = as
	A = aw
	t = at
	W = au
	X = av
	goto g
b:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = o
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	m.StepsLeft = b
	return 0
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	e = aD
	goto i
j:
	Y = *(*int32)(unsafe.Add(a, _consts[29]))
	u = Y
	h = base.B2i32(Y == 0)
	goto k
l:
	Z = aF
	goto m
n:
	m.StepsLeft = b - 1
	aH = m.T0[u].(func(*base.Module, int32) int32)(m, 300)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		k = c
		l = u
		n = h
		o = 0
		goto b
	}
	B = aH
	goto o
p:
	aK = base.B2i32(B == 0)
	if B == 0 {
		N = aK
		O = h
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if aL != 0 {
		f = d
		g = h
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if aM != 0 {
		f = d
		g = h
		goto a
	}
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < aO {
		goto ab
	}
ac:
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(ab)
	aP = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = aP + 1
	J = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if J == ab {
		f = d
		g = J
		goto a
	}
	C = d
	q = J
	goto q
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto ac
r:
	m.StepsLeft = b - 1
	Fn2347(m, q, 25167801, 0)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aR = m.G1
	if aR == ac {
		k = c
		l = C
		n = q
		o = ac
		goto b
	}
	goto s
t:
	ad = *(*int32)(unsafe.Add(a, uint32(C)+288))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 7
	K = *(*int32)(unsafe.Add(a, uint32(ad)+164))
	if K == 0 {
		f = K
		g = q
		goto a
	}
	v = K
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 7
	aT = *(*int32)(unsafe.Add(a, uint32(v)+40))
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = aT + 1
	L = *(*int32)(unsafe.Add(a, uint32(v)+164))
	if L != 0 {
		v = L
		goto ad
	}
	f = L
	g = q
	goto a
u:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ae
	i = base.B2i32(ae == 0)
	goto v
w:
	af = aV
	goto x
y:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto ae
	}
	P = w
af:
	aZ = m.G1
	if aZ == 0 {
		H = P
		T = i
		goto U
	}
	ag = P
	goto z
ae:
	m.StepsLeft = b - 1
	aX = Fn2303(m, w, 12)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		k = c
		l = w
		n = i
		o = 2
		goto b
	}
	P = aX
	goto af
A:
	a1 = *(*int32)(unsafe.Add(a, _consts[21]))
	D = base.B2i32(a1 == 0)
	goto B
C:
	if D != 0 {
		ah = D
		S = i
		goto P
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[30]))
	E = a3
	goto D
E:
	m.StepsLeft = b - 1
	a5 = m.T0[E].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		k = c
		l = E
		n = i
		o = 3
		goto b
	}
	r = a5
	goto F
G:
	a8 = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(a8) <= 11 {
		goto ag
	}
ah:
	aj = *(*int64)(unsafe.Add(a, _consts[32]))
	if aj <= 0 {
		goto c
	}
	ak = base.I64_extend_i32_s(r)
	al = int64(*(*uint32)(unsafe.Add(a, _consts[23])))
	if aj-ak <= al {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
c:
	a9 = *(*int32)(unsafe.Add(a, _consts[34]))
	x = a9
	goto H
ag:
	*(*int32)(unsafe.Add(a, _consts[31])) = 12
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[33])) = 1
	am = *(*int64)(unsafe.Add(a, _consts[35]))
	if am == 0 {
		goto c
	}
	if am-ak <= al {
		f = r
		g = i
		goto a
	}
	goto c
I:
	m.StepsLeft = b - 1
	bb = m.T0[x].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		k = c
		l = r
		n = x
		o = 4
		goto b
	}
	j = bb
	goto J
K:
	if j == 0 {
		f = j
		g = x
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[22]))
	F = be
	goto L
M:
	m.StepsLeft = b - 1
	bg = m.T0[F].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		k = c
		l = j
		n = F
		o = 5
		goto b
	}
	Q = bg
	goto N
O:
	bj = 28484984
	bk = *(*int32)(unsafe.Add(a, _consts[23]))
	R = bk + Q
	*(*int32)(unsafe.Add(a, _consts[23])) = R
	bl = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(bl) < uint32(R) {
		goto aj
	}
ak:
	bm = 28485020
	bn = *(*int32)(unsafe.Add(a, _consts[24]))
	y = bn + 1
	*(*int32)(unsafe.Add(a, _consts[24])) = y
	bo = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(y) <= uint32(bo) {
		p = j
		U = y
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = y
	p = j
	U = y
	goto e
aj:
	*(*int32)(unsafe.Add(a, _consts[36])) = R
	goto ak
Q:
	bq = *(*int32)(unsafe.Add(a, _consts[34]))
	G = bq
	goto R
S:
	m.StepsLeft = b - 1
	bs = m.T0[G].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		k = c
		l = G
		n = S
		o = 6
		goto b
	}
	ai = bs
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = t
	bw = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = p
	m.StepsLeft = b
	return t
W:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	V = by
	goto X
Y:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, V, t)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		k = V
		l = f
		n = g
		o = 7
		goto b
	}
	goto Z
aa:
	m.StepsLeft = b
	return 0
}
func Fn3218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bG, bH, bI, bJ, bK, c, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, s, f, t, aA, F, aB, aC, G, aD, R int32
	var aE, aF, aG, aH, aI, b0, b1, b2, b3, b4, b5, b6, aJ, b7, b8, aK int32
	var aL, S, b9, aM, aN, i, aO, ca, cb, T, aP, j, U, w, cc, V int32
	var cd, W, aQ, X, Y, Z, aR, ce, cf, aS, k, aT, x, cg, ch, ci int32
	var cj, ck, cl, cm, aa, ab, ac, aU, cn, co, aV, y, ad, o, H, cp int32
	var aW, cq, aX, n, cr, ae, cs, af, aY, aZ, ct, I, ag, J, K, cu int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, ah, a9, ai, z, aj, ba, L int32
	var g, h, bb, ak, A, bc, bd, be, cv, cw, bf, al, u, cx, cy, B int32
	var cz, am, bg, bh, bi, an, cA, ao, cB, N, C, ap, bj, cC, cD, bk int32
	var bl, aq, bm, ar, O, as, cE, at, bn, cF, bo, D, E, cG, cH, bp int32
	var cI, cJ, bq, v, cK, br, p, cL, bs, bt, cM, bu, bv, P, Q, cN int32
	var bw, bx, by, q, r, l, cO, bz, cP, au, av, aw, ax, cQ, bA, bB int32
	var bC, ay, az, bD, bE, cR, bF, cS, cT, cU, cV, cW, cX, d, cY, cZ int32
	var c0 int32
	e = 0
	bG = m.G1
	if bG == 2 {
		goto k
	}
	s = l0
	f = l1
	t = l2
	aA = l3
	F = l4
	aB = e
	aC = e
	G = e
	aD = e
	R = e
	aE = e
	aF = e
	aG = e
	aH = e
	aI = e
l:
	b0 = m.G1
	if b0 == 2 {
		goto m
	}
	aJ = e
n:
	b7 = m.G1
	if b7 == 0 {
		goto o
	}
	ad = aB
	o = aE
	H = aF
p:
	cp = m.G1
	if cp == 0 {
		goto q
	}
	a1 = ad
	a2 = aC
	a3 = G
	a4 = aD
	a5 = R
	a6 = aG
	a7 = aH
	a8 = aI
r:
	ah = s
	a9 = f
	ai = t
	z = aA
	aj = F
	ba = a1
	L = a2
	g = a3
	h = a4
	bb = a5
	ak = o
	A = H
	bc = a6
	bd = a7
	be = a8
	cv = aJ
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = m.G1
	if cw == 0 {
		goto t
	}
	al = ba
	u = bb
u:
	cx = m.G1
	if cx == 0 {
		goto v
	}
	O = al
	as = L
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	D = O
	E = as
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
A:
	cH = m.G1
	bp = 0
	if base.B2i32(cH == bp)|base.B2i32(cv == bp) != 0 {
		goto B
	}
C:
	cJ = m.G1
	if cJ != 0 {
		goto D
	}
	bq = 1
E:
	v = bq
f:
	cK = m.G1
	if cK == 0 {
		goto F
	}
	br = v
	p = E
G:
	cL = m.G1
	if cL == 0 {
		goto H
	}
	P = br
	Q = p
c:
	cN = m.G1
	if cN == 0 {
		goto I
	}
	bx = P
	by = g
J:
	q = bx
	r = Q
	l = by
b:
	cO = m.G1
	if cO == 0 {
		goto K
	}
L:
	cP = m.G1
	if cP == 0 {
		ay = aj
		az = l
		bD = ak
		bE = A
		goto M
	}
	au = aj
	av = l
	aw = ak
	ax = A
g:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	bB = av
	bC = aw
O:
	ay = au
	az = bB
	bD = bC
	bE = ax
M:
	cR = m.G1
	if cR == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 60
	bK = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = bL
	f = bZ
	t = bM
	aA = bN
	F = bO
	aB = bP
	aC = bQ
	G = bR
	aD = bS
	R = bU
	aE = bT
	aF = bV
	aG = bW
	aH = bX
	aI = bY
	goto l
Q:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = be
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 60
	m.StepsLeft = b
	return 0
m:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aJ = b6
	goto n
o:
	b8 = m.G0
	aK = b8 - 16
	m.G0 = aK
	aL = *(*int32)(unsafe.Add(a, uint32(s)+112))
	if aL != 0 {
		goto R
	}
	S = s
S:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+27)))
	if b9&8 != 0 {
		goto T
	}
	i = 0
U:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	T = *(*int32)(unsafe.Add(a, uint32(cb)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(T)+48))
	if aP != 0 {
		goto V
	}
	x = aO
W:
	if i == 0 {
		goto X
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if cg == 151 {
		goto Y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if cj == ck {
		goto h
	}
	y = x
d:
	ad = base.B2i32(y == 0)
	o = y
	H = aK
	goto p
R:
	S = aL
	goto S
T:
	aM = *(*int32)(unsafe.Add(a, uint32(S)+176))
	if aM != 0 {
		goto Z
	}
	aN = 0
aa:
	i = aN
	goto U
Z:
	aN = aM + 8
	goto aa
V:
	j = aO
	U = aP
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(w)+10)))
	if cc != 0 {
		k = j
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if V != cd {
		k = j
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aQ != 0 {
		goto ac
	}
	if W != 0 {
		k = j
		goto a
	}
	if T == V {
		k = j
		goto a
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = j
	k = w
a:
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	if aT != 0 {
		j = k
		U = aT
		goto ab
	}
	x = k
	goto W
ac:
	if W == 0 {
		k = j
		goto a
	}
	X = W
	Y = aQ
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Z == aR {
		goto af
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[27]))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[27]))))
	if ce != cf {
		k = j
		goto a
	}
ag:
	aS = 1
	X = X + aS
	Y = Y + aS
	goto ae
af:
	if Z != 0 {
		goto ag
	}
	if T != V {
		goto ad
	}
	k = j
	goto a
X:
	y = x
	goto d
h:
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = cl
	ab = cm
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if ac == aU {
		goto ai
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[27]))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[27]))))
	if cn == co {
		goto i
	}
	y = x
	goto d
Y:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ci
	goto h
i:
	aV = 1
	aa = aa + aV
	ab = ab + aV
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = x
	y = i
	goto d
ai:
	if ac == 0 {
		goto aj
	}
	goto i
q:
	if ad != 0 {
		au = F
		av = G
		aw = o
		ax = H
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+34)))
	aX = cq & 4
	if aX != 0 {
		J = aX
		K = R
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cr = base.B2i32(n == 0)
	if n == 0 {
		J = cr
		K = n
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ae != 0 {
		goto ak
	}
al:
	if n == o {
		au = F
		av = G
		aw = o
		ax = H
		goto g
	}
	I = o
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(I)+36))
	if ag == 0 {
		goto an
	}
	if ag != n {
		I = ag
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = 0
	J = I
	K = n
e:
	cu = base.B2i32(t == 129)
	if t == 129 {
		goto ao
	}
	a0 = 25320313
ap:
	a1 = cu
	a2 = J
	a3 = 0
	a4 = o
	a5 = K
	a6 = a0
	a7 = base.B2i32(t == 128)
	a8 = base.B2i32(t != 130)
	goto r
ak:
	cs = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	af = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = af + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(af+(cs+12))))
	ct = base.B2i32(ae != aZ)
	if ae != aZ {
		af = aY
		goto aq
	}
	if aY == 32 {
		J = ct
		K = n
		goto e
	}
	goto al
ao:
	a0 = 25320265
	goto ap
t:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	al = base.B2i32(bf != ai)
	u = bf
	goto u
v:
	if al != 0 {
		ar = L
		goto j
	}
	cy = base.B2i32(z == 0)
	if z == 0 {
		P = cy
		Q = L
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cz = base.B2i32(B == 0)
	if B == 0 {
		P = B
		Q = cz
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	bg = base.B2i32(am <= 0)
	if am <= 0 {
		ar = bg
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	bi = bg
	an = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < bh {
		goto as
	}
	aq = bi
at:
	bm = an + 1
	if am != bm {
		bi = aq
		an = bm
		goto ar
	}
	ar = aq
j:
	O = base.B2i32(u != 151)
	as = ar
	goto w
as:
	cA = *(*int32)(unsafe.Add(a, uint32(an<<4+z)+12))
	ao = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(B+4+ao<<2)))
	N = cB
	C = cA
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ap == bj {
		goto aw
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[27]))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[27]))))
	if cC != cD {
		goto ax
	}
ay:
	bk = 1
	N = N + bk
	C = C + bk
	goto av
az:
	aq = C
	goto at
ax:
	bl = ao + 1
	if bh != bl {
		ao = bl
		goto au
	}
	goto az
aw:
	if ap != 0 {
		goto ay
	}
	P = N
	Q = C
	goto c
x:
	if O != 0 {
		br = O
		p = as
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ai)
	at = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+43)))
	cF = base.B2i32(bn != at)
	if bn != at {
		goto aA
	}
	bo = at
aB:
	D = bo
	E = cF
	goto y
aA:
	bo = 2
	goto aB
z:
	if E != 0 {
		v = D
		goto f
	}
	if bd != 0 {
		v = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	goto A
B:
	m.StepsLeft = b - 1
	Fn2347(m, ah, 25198614, A)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto Q
	}
	goto C
D:
	bq = D
	goto E
F:
	*(*uint8)(unsafe.Add(a, uint32(h)+9)) = uint8(v)
	q = v
	r = E
	l = v | g
	goto b
H:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	bt = base.B2i32(bs == 0)
	if bs == 0 {
		q = bt
		r = p
		l = g
		goto b
	}
	if be != 0 {
		q = bt
		r = p
		l = g
		goto b
	}
	cM = base.B2i32(u != 128)
	if u != 128 {
		q = cM
		r = p
		l = g
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	if bu != 0 {
		q = bu
		r = p
		l = g
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	q = bv
	r = p
	l = g | bv
	goto b
I:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	bx = bw
	by = g | bw
	goto J
K:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if bz != 0 {
		ba = q
		L = r
		g = l
		h = bz
		bb = u
		goto s
	}
	goto L
N:
	bA = 0
	bB = bA
	bC = bA
	goto O
P:
	if ay != 0 {
		goto aC
	}
aD:
	m.G0 = bE + 16
	if az != 0 {
		goto aE
	}
	bF = 0
aF:
	m.StepsLeft = b
	return bF
aC:
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	goto aD
aE:
	bF = bD
	goto aF
}
func Fn3326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bs, bt, bu, bv, bw, r, bx, by, bz, bA, bB, bC, bD, s, H int32
	var z, aB, aC, aD, aE, bE, bF, bG, bH, bI, bJ, bK, g, bL, bM, aF int32
	var bN, ad, A, bO, bP, bQ, aG, aH, bR, O, P, Q, bS, aI, aJ, bT int32
	var bU, aK, bV, aL, aM, ae, af, R, bW, aN, bX, S, I, ag, e, f int32
	var bY, bZ, ah, ai, b0, aO, aj, b1, J, t, T, U, b2, b3, aP, b4 int32
	var c, b5, b6, B, V, b7, aQ, b8, b9, ca, ak, aR, K, W, cb, cc int32
	var al, aS, am, an, cd, ao, ce, cf, cg, ch, ci, ap, cj, ck, cl, d int32
	var aT, aU, cm, cn, co, cp, cq, cr, cs, aq, ct, aV, u, ar, cu, X int32
	var cv, cw, cx, aW, aX, aY, Y, Z, cy, aZ, a0, cz, cA, as, cB, a1 int32
	var cC, cD, cE, cF, cG, a2, a3, L, at, cH, cI, cJ, cK, cL, cM, a4 int32
	var cN, aa, cO, cP, a5, ab, cQ, cR, a6, au, cS, a7, a8, a9, cT, cU int32
	var cV, cW, cX, cY, av, cZ, c0, c1, ba, c2, bb, c3, c4, bc, h, aw int32
	var c5, v, C, c6, bd, be, bf, bg, ax, bh, ay, c7, bi, c8, c9, bj int32
	var da, bk, bl, bm, N, i, db, bn, dc, bo, bp, az, dd, de, df, aA int32
	var bq, dg, br, D, E, w, F, x, dh, di, dj, dk, ac, dl, j, k int32
	var l, n, o, p, q, dm, dn, do, dp, dq, dr, y, ds, dt, du int32
	var dv, dw int64
	G = 0
	bs = m.G1
	if bs == 2 {
		goto k
	}
	s = l0
	H = l1
	z = l2
	aB = G
	aC = G
	aD = G
	aE = G
l:
	bE = m.G1
	if bE == 2 {
		goto m
	}
	g = G
n:
	bL = m.G1
	if bL == 0 {
		goto o
	}
	ad = aC
	A = aE
p:
	bO = m.G1
	if bO == 0 {
		goto q
	}
	O = aB
	P = ad
	Q = aD
r:
	bS = m.G1
	aI = 0
	if base.B2i32(bS == aI)|base.B2i32(g == aI) != 0 {
		goto s
	}
	aK = z
t:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	S = H
	I = aK
	ag = O
	e = P
	f = Q
v:
	bY = m.G1
	if bY == 0 {
		goto w
	}
	J = s
	t = S
	T = I
	U = ag
x:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	c = T
z:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	B = J
	V = U
B:
	b7 = m.G1
	if V != 0 {
		goto C
	}
	aQ = 1
D:
	if aQ != 0 {
		goto E
	}
F:
	ca = m.G1
	if ca == 0 {
		goto G
	}
	K = B
	W = V
H:
	cb = m.G1
	if cb == 0 {
		goto I
	}
	am = K
	an = t
J:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	bb = am
L:
	c3 = m.G1
	if c3 == 0 {
		goto M
	}
	bc = bb
N:
	h = bc
	aw = an
e:
	c5 = m.G1
	if c5 == 0 {
		goto O
	}
	v = aw
	C = W
P:
	c6 = m.G1
	if c6 == 0 {
		goto Q
	}
	ay = h
R:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	bj = ay
T:
	da = m.G1
	if da == 0 {
		goto U
	}
	bl = bj
	bm = v
V:
	N = bl
	i = bm
b:
	db = m.G1
	if db == 0 {
		goto W
	}
	az = N
X:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
	aA = az
Z:
	if aA != 0 {
		goto aa
	}
	bq = 0
ab:
	dg = m.G1
	if dg != 0 {
		goto ac
	}
	br = bq
ad:
	D = aA
	E = i
	w = c
	F = C
	x = br
c:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 6) != 0 {
		goto ae
	}
af:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
ah:
	ac = x
d:
	dl = m.G1
	if dl == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 28
	bw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	by = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = bx
	H = bD
	z = by
	aB = bz
	aC = bA
	aD = bB
	aE = bC
	goto l
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = q
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = A
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 28
	m.StepsLeft = b
	return 0
m:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	g = bK
	goto n
o:
	bM = m.G0
	aF = bM - 16
	m.G0 = aF
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ad = base.B2i32(bN != 157)
	A = aF
	goto p
q:
	if ad == 0 {
		goto aj
	}
ak:
	aG = 2
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+34)))
	if bR&128 != 0 {
		ac = aG
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	O = A + 12
	P = aG
	Q = aH
	goto r
aj:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(z)+32)))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(H)+32)))
	if bP == bQ {
		ac = 0
		goto d
	}
	goto ak
s:
	aJ = 1
	m.StepsLeft = b - 1
	bT = Fn2551(m, Q, z, aJ, 65, O)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == aJ {
		j = s
		k = H
		l = z
		n = O
		o = P
		p = Q
		q = 0
		goto a
	}
	aK = bT
	goto t
u:
	aL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aL == 0 {
		ac = P
		goto d
	}
	aM = 1
	ae = int32(*(*int16)(unsafe.Add(a, uint32(H)+32)))
	if 31 < ae {
		goto al
	}
	af = aM << (uint(ae-aM) % 32)
am:
	R = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(R)+220))
	*(*int32)(unsafe.Add(a, uint32(R)+220)) = af | bW
	aN = *(*int32)(unsafe.Add(a, uint32(R)+224))
	*(*int32)(unsafe.Add(a, uint32(R)+224)) = aN & (af ^ -1)
	bX = *(*int32)(unsafe.Add(a, uint32(s)+260))
	S = ae
	I = bX
	ag = aN
	e = 2
	f = aL
	goto v
al:
	af = -2147483648
	goto am
w:
	if I == 0 {
		goto an
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(I)+100))
	ah = bZ + S*40
	ai = ah - 24
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aO = 0
	aj = base.B2i32(b0&1 == aO)
	if aj == aO {
		goto ao
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ah
	t = ai
	T = b1
	U = aj
	goto x
an:
	D = s
	E = S
	w = 0
	F = ag
	x = e
	goto c
ao:
	D = ah
	E = ai
	w = 0
	F = aj
	x = e
	goto c
y:
	m.StepsLeft = b - 1
	b3 = Fn2364(m, T)
	a = m.M
	b = m.StepsLeft
	aP = 1
	b4 = m.G1
	if b4 == aP {
		j = J
		k = t
		l = T
		n = U
		o = e
		p = f
		q = aP
		goto a
	}
	c = b3
	goto z
A:
	if c != 0 {
		b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
		B = J - 40
		V = base.B2i32(b6&144 == 0)
		goto B
	}
	D = J
	E = t
	w = 0
	F = U
	x = e
	goto c
C:
	aQ = b7
	goto D
E:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 2) != 0 {
		goto ap
	}
aq:
	goto F
ap:
	m.StepsLeft = b - 1
	Fn2352(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		j = B
		k = t
		l = c
		n = V
		o = e
		p = f
		q = 2
		goto a
	}
	goto aq
G:
	ak = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	dv = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(c))) = dw
	aR = ak & -4097
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aR)
	K = aR
	W = base.B2i32(ak&18 == 0)
	goto H
I:
	if W != 0 {
		h = K
		aw = t
		goto e
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	al = cc & 32
	if al != 0 {
		h = K
		aw = al
		goto e
	}
	aS = K | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aS)
	am = aS
	an = al
	goto J
K:
	ao = 0
	ce = m.G1
	if ce == 2 {
		goto ar
	}
	d = c
	aT = ao
	aU = ao
as:
	cm = m.G1
	if cm == 2 {
		goto at
	}
	aq = ao
au:
	ct = m.G1
	if ct == 0 {
		goto av
	}
	u = aT
	ar = aU
aw:
	cu = m.G1
	if cu == 0 {
		goto ax
	}
	X = ar
ay:
	cv = m.G1
	if cv == 0 {
		goto az
	}
	Y = u
	Z = X
aA:
	cy = m.G1
	aZ = 0
	if base.B2i32(cy == aZ)|base.B2i32(aq == aZ) != 0 {
		goto aB
	}
	as = Z
aC:
	cB = m.G1
	if cB == 0 {
		goto aD
	}
	a3 = Y
aE:
	L = a3
	at = as
f:
	cH = m.G1
	if cH == 0 {
		goto aF
	}
aG:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(aq == 1) != 0 {
		goto aH
	}
	aa = L
aI:
	cO = m.G1
	if cO == 0 {
		goto aJ
	}
	a5 = aa
aK:
	ab = a5
g:
	cQ = m.G1
	if cQ == 0 {
		goto aL
	}
	a6 = ab
aM:
	au = a6
h:
	cS = m.G1
	if cS == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c2 = m.G1
	if c2 == 1 {
		j = am
		k = an
		l = c
		n = W
		o = e
		p = f
		q = 3
		goto a
	}
	bb = ba
	goto L
ar:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(ap)))
	ck = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	d = cj
	aT = cl
	aU = ck
	goto as
j:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = a9
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(av))) = d
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = a8
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	ba = 0
	goto i
at:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aq = cs
	goto au
av:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	u = aV
	ar = base.B2i32(aV&18 == 0)
	goto aw
ax:
	if ar != 0 {
		ab = u
		goto g
	}
	X = base.B2i32(u&1024 == 0)
	goto ay
az:
	if X != 0 {
		L = u
		at = X
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = cw + cx
	if aW <= 0 {
		goto aO
	}
	aY = aW
aP:
	Y = 7
	Z = aY
	goto aA
aO:
	aX = 1
	if u&16 == 0 {
		L = u
		at = aX
		goto f
	}
	aY = aX
	goto aP
aB:
	a0 = 1
	m.StepsLeft = b - 1
	cz = Fn2348(m, d, Z, a0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == a0 {
		a7 = Y
		a8 = Z
		a9 = 0
		goto j
	}
	as = cz
	goto aC
aD:
	if as != 0 {
		au = Y
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1 != 0 {
		goto aQ
	}
aR:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cE + cF
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	a2 = cG & -1537
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(a2)
	a3 = a2
	goto aE
aQ:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryFill(m, cC+cD, int32(0), a1)
	goto aR
aF:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cI != 0 {
		goto aS
	}
aT:
	goto aG
aS:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cJ == cK {
		ab = L
		goto g
	}
	goto aT
aH:
	m.StepsLeft = b - 1
	cM = Fn2434(m, d)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cN = m.G1
	if cN == a4 {
		a7 = L
		a8 = at
		a9 = a4
		goto j
	}
	aa = cM
	goto aI
aJ:
	if aa != 0 {
		au = aa
		goto h
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	a5 = cP
	goto aK
aL:
	cR = ab & 49151
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cR)
	a6 = 0
	goto aM
aN:
	ba = au
	goto i
M:
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	bc = c4
	goto N
O:
	v = h & 63
	C = base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(h))%64)&1125899907104772 == 0)
	goto P
Q:
	if C != 0 {
		N = h
		i = v
		goto b
	}
	bd = 514
	if h&bd == bd {
		goto aU
	}
	ax = h & 1
	if ax != 0 {
		N = ax
		i = v
		goto b
	}
	bh = ax
aV:
	ay = bh
	goto R
aU:
	be = h & 1
	if be != 0 {
		N = be
		i = v
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	bg = base.B2i32(bf != 1)
	if bf != 1 {
		bh = bg
		goto aV
	}
	N = bg
	i = v
	goto b
S:
	bi = 1
	m.StepsLeft = b - 1
	c8 = Fn2296(m, c, bi)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == bi {
		j = ay
		k = v
		l = c
		n = C
		o = e
		p = f
		q = 4
		goto a
	}
	bj = c8
	goto T
U:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	bl = bk
	bm = bk & 63
	goto V
W:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[38]))))
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(dc&63)+uint32(_consts[38]))))
	bp = base.B2i32(bn != bo)
	if bn != bo {
		D = bp
		E = i
		w = c
		F = C
		x = e
		goto c
	}
	az = bp
	goto X
Y:
	m.StepsLeft = b - 1
	de = Fn2769(m, c, f, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		j = az
		k = i
		l = c
		n = C
		o = e
		p = f
		q = 5
		goto a
	}
	aA = de
	goto Z
aa:
	bq = 2
	goto ab
ac:
	br = e
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2415(m, f)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		j = D
		k = E
		l = w
		n = F
		o = x
		p = f
		q = 6
		goto a
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2415(m, w)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		j = D
		k = E
		l = w
		n = F
		o = x
		p = f
		q = 7
		goto a
	}
	goto ah
ai:
	m.G0 = A + 16
	m.StepsLeft = b
	return ac
}
func Fn3357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, as, at, au, av, aw, i, ax, ay, az, aA, aB, aC, aD, aE, n int32
	var J, K, c, f, Z, aa, ab, aF, aG, aH, aI, aJ, aK, aL, o, aM int32
	var aN, ac, aO, d, L, aP, aQ, aR, ad, q, r, p, N, aS, ae, aT int32
	var af, O, aU, aV, g, aW, aX, A, aY, aZ, P, a0, ag, a1, a2, s int32
	var a3, Q, R, ah, ai, a4, a5, aj, S, B, ak, a6, C, a7, a8, a9 int32
	var al, k, l, D, ba, bb, E, bc, bd, F, be, bf, bg, am, e, T int32
	var bh, bi, bj, bk, h, bl, t, bm, U, V, an, W, ao, bn, ap, bo int32
	var G, H, bp, I, X, aq, ar, bq, br, bs, bt, u, v, w, x, y int32
	var bu, bv, bw, bx, by, bz, j, bA, bB, bC int32
	var Y, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU int64
	_ = br
	z = 0
	as = m.G1
	if as == 2 {
		goto h
	}
	n = l0
	J = l1
	K = l2
	c = l3
	f = l4
	Z = z
	aa = z
	ab = z
i:
	aF = m.G1
	if aF == 2 {
		goto j
	}
	o = z
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	d = Z
	L = aa
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	q = J
	r = K
	p = L
	N = ab
o:
	aS = m.G1
	if q != 0 {
		goto p
	}
	ae = 1
q:
	if ae != 0 {
		goto r
	}
	R = n
	ah = q
	ai = r
s:
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	S = R
	B = ah
	ak = ai
u:
	a6 = m.G1
	if a6 != 0 {
		goto v
	}
	C = d - -64
w:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
	al = C
y:
	k = S
	l = B
	D = al
d:
	ba = m.G1
	if ba == 0 {
		goto z
	}
	E = D
A:
	bc = m.G1
	if bc == 0 {
		goto B
	}
	F = E
C:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(o == 3) != 0 {
		goto D
	}
	am = l
E:
	e = am
	T = F
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	aq = T
	ar = f
H:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(o == 4) != 0 {
		goto I
	}
a:
	bt = m.G1
	if bt == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 32
	aw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = ax
	J = aE
	K = ay
	c = az
	f = aA
	Z = aB
	aa = aC
	ab = aD
	goto i
b:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = y
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = N
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 32
	m.StepsLeft = b
	return
j:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	o = aL
	goto k
l:
	aN = m.G0
	ac = aN - 96
	m.G0 = ac
	aO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d = ac
	L = aO
	goto m
n:
	if L != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = *(*int32)(unsafe.Add(a, uint32(K<<4+J+8)))
	q = base.B2i32(ad == 0)
	r = ad
	p = aR
	N = aQ
	goto o
p:
	ae = aS
	goto q
r:
	aT = m.G1
	af = 0
	if base.B2i32(aT == af)|base.B2i32(o == af) != 0 {
		goto L
	}
	g = q
M:
	aW = m.G1
	if aW == 0 {
		goto N
	}
	A = r
O:
	aY = m.G1
	if aY == 0 {
		goto P
	}
	P = n
Q:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(o == 1) != 0 {
		goto R
	}
S:
	a2 = m.G1
	if a2 == 0 {
		goto a
	}
	s = P
T:
	a3 = m.G1
	if a3 == 0 {
		goto U
	}
	R = s
	ah = g
	ai = A
	goto s
L:
	O = 0
	m.StepsLeft = b - 1
	aU = Fn3106(m, p, r, O, O)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		u = n
		v = q
		w = r
		x = f
		y = O
		goto b
	}
	g = aU
	goto M
N:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+83)))
	A = base.B2i32(aX == 0)
	goto O
P:
	if A != 0 {
		s = n
		goto T
	}
	aZ = base.B2i32(g == 0)
	if g == 0 {
		goto a
	}
	P = aZ
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2276(m, p, g)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a1 = m.G1
	if a1 == ag {
		u = P
		v = g
		w = A
		x = f
		y = ag
		goto b
	}
	goto S
U:
	Q = base.B2i32(f <= 0)
	if f <= 0 {
		k = s
		l = g
		D = Q
		goto d
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1535
	if g != 0 {
		S = s
		B = g
		ak = Q
		goto u
	}
	k = s
	l = 0
	D = Q
	goto d
t:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+83)))
	if a5 != 0 {
		goto a
	}
	aj = 0
	k = R
	l = aj
	D = base.B2i32(f <= aj)
	goto d
v:
	C = ak
	goto w
x:
	m.StepsLeft = b - 1
	a8 = Fn2502(m, C, B)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		u = S
		v = B
		w = C
		x = f
		y = 2
		goto b
	}
	al = a8
	goto y
z:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	E = base.B2i32(bb != 114)
	goto A
B:
	if E != 0 {
		e = l
		T = E
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = bd
	goto C
D:
	m.StepsLeft = b - 1
	bf = Fn3359(m, k, l, F)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		u = k
		v = l
		w = F
		x = f
		y = 3
		goto b
	}
	am = bf
	goto E
G:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bi
	bD = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bI
	bj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bj
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bO
	bk = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bk
	bP = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bU
	if 0 <= N {
		G = T
		H = f
		goto c
	}
	h = c
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bl | -2147483648
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch t - 114 {
	case 0, 59:
		goto W
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 56, 57:
		G = h
		H = t
		goto c
	case 25:
		goto X
	case 44, 55, 58:
		U = h
		goto e
	default:
	}
	if t != 36 {
		G = h
		H = t
		goto c
	}
W:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	h = bo
	goto V
c:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if bp&1 == 0 {
		X = G
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if I == 0 {
		X = I
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I)+72)) = c
	X = I
f:
	aq = X
	ar = H
	goto H
e:
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if V == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if an <= 0 {
		goto g
	}
	W = V + 8
	ao = an
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	Fn3364(m, bn, 1)
	a = m.M
	b = m.StepsLeft
	ap = ao - 1
	if ap != 0 {
		W = W + 16
		ao = ap
		goto Y
	}
g:
	G = U
	H = t
	goto c
X:
	bm = *(*int32)(unsafe.Add(a, uint32(h)+20))
	U = bm
	goto e
I:
	m.StepsLeft = b - 1
	br = Fn3135(m, k, 1508, e)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		u = k
		v = e
		w = aq
		x = ar
		y = 4
		goto b
	}
	goto a
J:
	m.G0 = d + 96
	goto K
}
func Fn3501(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, aV, aW, ad, ae, aX, af, aY, j, aZ, ag, a0, k, l, L, a1 int64
	var ah, a2, n, a3, ai, a4, f, aj, D int64
	var E, a5, a6, a7, a8, a9, g, ba, bb, bc, bd, be, bf, u, ak, e int32
	var al, am, an, bg, bh, bi, bj, bk, bl, bm, v, bn, bo, ao, o, N int32
	var bp, bq, ap, w, br, bs, bt, bu, aq, p, O, bv, bw, ar, x, bx int32
	var by, bz, bA, as, y, q, r, P, bB, at, bC, au, bD, bE, Q, bF int32
	var R, bG, bH, av, bI, aw, c, bJ, ax, bK, ay, bL, bM, bN, bO, bP int32
	var az, bQ, bR, t, S, bS, bT, bU, bV, bW, bX, bY, T, bZ, b0, aA int32
	var b1, z, aB, aC, b2, aD, b3, b4, b5, b6, b7, U, b8, aE, b9, d int32
	var V, ca, cb, cc, cd, aF, ce, aG, W, cf, aH, cg, ch, aI, aJ, A int32
	var ci, aK, aL, aM, aN, cj, ck, cl, cm, cn, co, aO, cp, cq, cr, cs int32
	var ct, cu, s, X, cv, cw, aP, B, cx, cy, cz, cA, aQ, h, F, cB int32
	var cC, aR, C, cD, cE, cF, cG, cH, aS, aT, aU, cI, cJ, G, H, I int32
	var J, K, cK, cL, cM, cN, cO, cP, i, cQ, cR, cS int32
	var Y, Z, aa, ab float64
	_, _, _, _ = bu, bA, cA, cG
	ac = 0
	E = 0
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	u = l0
	ak = l1
	e = l2
	ad = ac
	al = E
	am = E
	ae = ac
	an = E
j:
	bg = m.G1
	if bg == 2 {
		goto k
	}
	v = E
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	y = ak
	l = ad
	q = al
	r = am
	L = ae
	P = an
n:
	bB = m.G1
	if y != 0 {
		goto o
	}
	at = 1
p:
	if at != 0 {
		goto q
	}
	R = y
r:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(v == 1) != 0 {
		goto s
	}
	aw = R
t:
	c = aw
u:
	bJ = m.G1
	if c != 0 {
		goto v
	}
	ax = 1
w:
	if ax != 0 {
		goto x
	}
y:
	cu = m.G1
	if cu == 0 {
		goto z
	}
	aS = e
	aj = l
	aT = q
	aU = r
A:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(v == 3) != 0 {
		goto B
	}
g:
	m.StepsLeft = b
	return
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 40
	a9 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(g)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aW = *(*int64)(unsafe.Add(a, uint32(g)+28))
	be = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = ba
	ak = bf
	e = bb
	ad = aV
	al = bc
	am = bd
	ae = aW
	an = be
	goto j
f:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = K
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = P
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 40
	m.StepsLeft = b
	return
k:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	v = bm
	goto l
m:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	ao = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(o)+16)))
	if N&36 != 0 {
		goto C
	}
	if N&8 != 0 {
		goto D
	}
	af = 0
	if N&18 == 0 {
		j = af
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bp == 0 {
		j = af
		goto a
	}
	bq = m.G0
	ap = 16
	w = bq - ap
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	m.StepsLeft = b - 1
	bu = Fn2496(m, br, w+8, bs, bt)
	a = m.M
	b = m.StepsLeft
	aY = *(*int64)(unsafe.Add(a, uint32(w)+8))
	m.G0 = w + ap
	j = aY
a:
	aq = base.I32_wrap_i64(j)
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	if O&36 != 0 {
		goto E
	}
	if O&8 != 0 {
		goto F
	}
	ag = 0
	if O&18 == 0 {
		k = ag
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bv == 0 {
		k = ag
		goto b
	}
	bw = m.G0
	ar = 16
	x = bw - ar
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	by = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(p)+18)))
	m.StepsLeft = b - 1
	bA = Fn2496(m, bx, x+8, by, bz)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	m.G0 = x + ar
	k = a0
b:
	as = aq<<3 + 48
	y = base.B2i32(ao == 0)
	l = base.I64_extend_i32_u(as)
	q = as
	r = ao
	L = k
	P = aq
	goto n
C:
	aX = *(*int64)(unsafe.Add(a, uint32(o)))
	j = aX
	goto a
D:
	Y = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(Y, float64(-9.223372036854775e+18)) != 0 {
		goto G
	}
	if base.F64_gt(Y, float64(9.223372036854775e+18)) != 0 {
		goto H
	}
	j = base.I64_trunc_sat_f64_s(Y)
	goto a
G:
	j = int64(-9223372036854775807 - 1)
	goto a
H:
	j = 9223372036854775807
	goto a
E:
	aZ = *(*int64)(unsafe.Add(a, uint32(p)))
	k = aZ
	goto b
F:
	Z = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(Z, float64(-9.223372036854775e+18)) != 0 {
		goto I
	}
	if base.F64_gt(Z, float64(9.223372036854775e+18)) != 0 {
		goto J
	}
	k = base.I64_trunc_sat_f64_s(Z)
	goto b
I:
	k = int64(-9223372036854775807 - 1)
	goto b
J:
	k = 9223372036854775807
	goto b
o:
	at = bB
	goto p
q:
	bC = m.G1
	au = 0
	if base.B2i32(bC == au)|base.B2i32(v == au) != 0 {
		goto K
	}
	Q = y
L:
	bF = m.G1
	if bF == 0 {
		c = Q
		goto u
	}
	R = Q
	goto r
K:
	m.StepsLeft = b - 1
	bD = Fn2303(m, r, l)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		G = y
		H = e
		D = l
		I = q
		J = r
		K = 0
		goto f
	}
	Q = bD
	goto L
s:
	m.StepsLeft = b - 1
	bH = Fn2287(m, l)
	a = m.M
	b = m.StepsLeft
	av = 1
	bI = m.G1
	if bI == av {
		G = R
		H = e
		D = l
		I = q
		J = r
		K = av
		goto f
	}
	aw = bH
	goto t
v:
	ax = bJ
	goto w
x:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(v == 2) != 0 {
		goto M
	}
N:
	ct = m.G1
	if ct == 0 {
		goto O
	}
	goto y
M:
	ay = 0
	bL = m.G1
	if bL == 2 {
		goto P
	}
	t = u
	S = ay
Q:
	bS = m.G1
	if bS == 2 {
		goto R
	}
	T = ay
S:
	bZ = m.G1
	b0 = m.G1
	if b0 != 0 {
		goto T
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+17)))
	z = aA
	aB = base.B2i32(b1&144 == 0)
U:
	if aB != 0 {
		goto V
	}
	aC = 1
W:
	if aC != 0 {
		goto X
	}
Y:
	b6 = m.G1
	if b6 == 0 {
		goto Z
	}
aa:
	U = z
ab:
	b8 = m.G1
	if b8 == 0 {
		goto ac
	}
	d = t
	V = U
ad:
	ca = m.G1
	if ca == 0 {
		goto ae
	}
	W = V
af:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(T == 1) != 0 {
		goto ag
	}
ah:
	ch = m.G1
	if ch == 0 {
		goto ai
	}
c:
	cs = m.G1
	if cs == 1 {
		G = c
		H = e
		D = l
		I = q
		J = r
		K = 2
		goto f
	}
	goto N
P:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	bR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	t = bQ
	S = bR
	goto Q
h:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aN
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	goto c
R:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	T = bY
	goto S
T:
	z = S
	aB = S
	goto U
V:
	aC = bZ
	goto W
X:
	b2 = m.G1
	aD = 0
	if base.B2i32(b2 == aD)|base.B2i32(T == aD) != 0 {
		goto aj
	}
ak:
	b4 = m.G1
	if b4 == 0 {
		goto al
	}
	goto Y
aj:
	m.StepsLeft = b - 1
	Fn2352(m, z)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		aL = t
		aM = z
		aN = 0
		goto h
	}
	goto ak
al:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	U = b5
	goto ab
Z:
	b7 = 1
	*(*uint16)(unsafe.Add(a, uint32(z)+16)) = uint16(b7)
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 7
	aE = *(*int32)(unsafe.Add(a, uint32(U)+20))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+83)))
	d = aE
	V = b9
	goto ad
ae:
	if V != 0 {
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if cb != 0 {
		goto c
	}
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < cd {
		goto am
	}
an:
	aF = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(aF)
	ce = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = ce + 1
	aG = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if aG == aF {
		goto c
	}
	W = aG
	goto af
am:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto an
ag:
	m.StepsLeft = b - 1
	Fn2347(m, W, 25167801, 0)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cg = m.G1
	if cg == aH {
		aL = d
		aM = W
		aN = aH
		goto h
	}
	goto ah
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = 7
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+164))
	if aJ == 0 {
		goto c
	}
	A = aJ
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 7
	ci = *(*int32)(unsafe.Add(a, uint32(A)+40))
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = ci + 1
	aK = *(*int32)(unsafe.Add(a, uint32(A)+164))
	if aK != 0 {
		A = aK
		goto ao
	}
	goto c
O:
	m.StepsLeft = b
	return
z:
	if q != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	if X&36 != 0 {
		goto ar
	}
	if X&8 != 0 {
		goto as
	}
	ah = 0
	if X&18 == 0 {
		n = ah
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if cv == 0 {
		n = ah
		goto d
	}
	cw = m.G0
	aP = 16
	B = cw - aP
	m.G0 = B
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(s)+18)))
	m.StepsLeft = b - 1
	cA = Fn2496(m, cx, B+8, cy, cz)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	m.G0 = B + aP
	n = a2
d:
	aQ = base.I32_wrap_i64(L)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if F&36 != 0 {
		goto at
	}
	if F&8 != 0 {
		goto au
	}
	ai = 0
	if F&18 == 0 {
		f = ai
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cB == 0 {
		f = ai
		goto e
	}
	cC = m.G0
	aR = 16
	C = cC - aR
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	m.StepsLeft = b - 1
	cG = Fn2496(m, cD, C+8, cE, cF)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	m.G0 = C + aR
	f = a4
e:
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(f)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 48
	aS = h
	aj = f
	aT = F
	aU = aQ
	goto A
ap:
	base.MemoryFill(m, c, int32(0), q)
	goto aq
ar:
	a1 = *(*int64)(unsafe.Add(a, uint32(s)))
	n = a1
	goto d
as:
	aa = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(aa, float64(-9.223372036854775e+18)) != 0 {
		goto av
	}
	if base.F64_gt(aa, float64(9.223372036854775e+18)) != 0 {
		goto aw
	}
	n = base.I64_trunc_sat_f64_s(aa)
	goto d
av:
	n = int64(-9223372036854775807 - 1)
	goto d
aw:
	n = 9223372036854775807
	goto d
at:
	a3 = *(*int64)(unsafe.Add(a, uint32(h)))
	f = a3
	goto e
au:
	ab = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(ab, float64(-9.223372036854775e+18)) != 0 {
		goto ax
	}
	if base.F64_gt(ab, float64(9.223372036854775e+18)) != 0 {
		goto ay
	}
	f = base.I64_trunc_sat_f64_s(ab)
	goto e
ax:
	f = int64(-9223372036854775807 - 1)
	goto e
ay:
	f = 9223372036854775807
	goto e
B:
	m.StepsLeft = b - 1
	Fn2436(m, u, c, 48, 0, 1546)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		G = c
		H = aS
		D = aj
		I = aT
		J = aU
		K = 3
		goto f
	}
	goto g
	goto g
}
func Fn3625(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bf, bg, bh, bi, bj, E, bk, bl, bm, bn, bo, bp, bq, br, c int32
	var F, K, aC, aD, X, aE, Y, bs, bt, bu, bv, bw, bx, by, g, bz int32
	var bA, aF, ao, N, bB, bC, Z, aa, bD, aG, bE, bF, d, bG, ab, bH int32
	var aH, aI, aJ, e, ap, aq, h, bI, ac, aK, aL, H, ad, u, bJ, bK int32
	var bL, ar, as, bM, at, bN, bO, aM, O, f, bP, bQ, bR, aN, ae, bS int32
	var aO, bT, bU, t, bV, aP, aQ, au, aR, af, aS, ag, bW, bX, bY, P int32
	var Q, R, S, T, bZ, b0, b1, ah, ai, v, w, x, b2, b3, b4, b5 int32
	var i, b6, I, b7, b8, aj, b9, aT, ca, cb, aU, cc, cd, ak, ce, cf int32
	var al, cg, ch, ci, av, cj, ck, cl, cm, cn, aV, aW, aX, am, co, cp int32
	var U, cq, cr, cs, an, aw, ct, aY, cu, cv, cw, cx, cy, aZ, cz, cA int32
	var L, ax, cB, cC, cD, cE, cF, cG, cH, ay, cI, cJ, a0, cK, V, a1 int32
	var a2, cL, a3, cM, cN, cO, cP, cQ, az, cR, a4, cS, j, aA, cT, cU int32
	var cV, cW, a5, cX, a6, aB, cY, a7, cZ, c0, a8, a9, W, c1, ba, bb int32
	var bc, bd, c2, c3, c4, c5, c6, c7, be, c8, c9, da, db, y, z, A int32
	var B, C, D, dc, dd, de, k, l, n, o, p, q, r, s, df, dg int32
	var dh, di, dj, dk, G, dl, dm, dn int32
	_, _ = ck, cm
	J = 0
	bf = m.G1
	if bf == 2 {
		goto g
	}
	c = l0
	F = l1
	K = l2
	aC = J
	aD = J
	X = J
	aE = J
	Y = J
h:
	bs = m.G1
	if bs == 2 {
		goto i
	}
	g = J
j:
	bz = m.G1
	if bz == 0 {
		goto k
	}
	ao = aD
	N = aE
l:
	bB = m.G1
	if bB == 0 {
		goto m
	}
	Z = aC
	aa = ao
n:
	bD = m.G1
	aG = 0
	if base.B2i32(bD == aG)|base.B2i32(g == aG) != 0 {
		goto o
	}
	d = aa
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	ab = Z
r:
	bH = m.G1
	if bH == 0 {
		goto s
	}
	aH = K
	aI = Y
t:
	aJ = F
	e = aH
	ap = ab
	aq = X
	h = aI
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if bI == 0 {
		goto v
	}
	H = aJ
	ad = ap
	u = aq
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	as = ad
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	aM = H
A:
	O = as
	f = aM
B:
	bP = m.G1
	if bP == 0 {
		goto C
	}
	ae = O
D:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	t = ae
F:
	bV = m.G1
	if bV == 0 {
		goto G
	}
	ag = u
H:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
J:
	bY = m.G1
	if bY == 0 {
		y = c
		z = f
		A = e
		B = t
		C = ag
		D = h
		goto b
	}
	P = f
	Q = e
	R = t
	S = ag
	T = h
e:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
L:
	b1 = m.G1
	if b1 == 0 {
		y = c
		z = P
		A = Q
		B = R
		C = S
		D = T
		goto b
	}
	ah = P
	ai = Q
	v = R
	w = S
	x = T
M:
	b2 = m.G1
	if b2 == 0 {
		goto N
	}
O:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
	i = ah
Q:
	b6 = m.G1
	if b6 == 0 {
		goto R
	}
	I = ai
S:
	b7 = m.G1
	if b7 == 0 {
		goto T
	}
	aj = c
U:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
	aU = aj
W:
	cc = m.G1
	if cc == 0 {
		goto X
	}
	ak = aU
Y:
	ce = m.G1
	if ce == 0 {
		goto Z
	}
	al = ak
aa:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 7) != 0 {
		goto ab
	}
	av = I
ac:
	cj = m.G1
	if cj == 0 {
		goto ad
	}
	aW = al
ae:
	aX = aW
	am = av
af:
	co = m.G1
	if co == 0 {
		goto ag
	}
	U = aX
ah:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 8) != 0 {
		goto ai
	}
aj:
	cs = m.G1
	if cs == 0 {
		y = U
		z = i
		A = am
		B = v
		C = w
		D = x
		goto b
	}
	an = U
	aw = am
ak:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 9) != 0 {
		goto al
	}
am:
	y = an
	z = i
	A = aw
	B = v
	C = w
	D = x
b:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(g == 10) != 0 {
		goto an
	}
d:
	de = m.G1
	if de == 0 {
		goto ao
	}
ap:
	m.StepsLeft = b
	return
g:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 32
	bj = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	bl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(E)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(E)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(E)+28))
	br = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = bk
	F = br
	K = bl
	aC = bm
	aD = bn
	X = bo
	aE = bp
	Y = bq
	goto h
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = s
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = r
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 32
	m.StepsLeft = b
	return
i:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	g = by
	goto j
k:
	bA = m.G0
	aF = bA - 16
	m.G0 = aF
	ao = base.B2i32(F <= 0)
	N = aF
	goto l
m:
	if ao != 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	Z = base.B2i32(F != 1)
	aa = bC
	goto n
o:
	m.StepsLeft = b - 1
	bE = Fn3626(m, c, aa, Z)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		k = c
		l = F
		n = K
		o = Z
		p = aa
		q = X
		r = Y
		s = 0
		goto a
	}
	d = bE
	goto p
q:
	if d == 0 {
		goto d
	}
	ab = base.B2i32(F == 1)
	goto r
s:
	if ab != 0 {
		P = F
		Q = K
		R = ab
		S = X
		T = Y
		goto e
	}
	aH = K + 4
	aI = F - 1
	goto t
v:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac == 0 {
		y = c
		z = ac
		A = e
		B = ap
		C = aq
		D = h
		goto b
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+16)))
	aL = 514
	H = ac
	ad = aK
	u = base.B2i32(aK&aL != aL)
	goto w
x:
	if u != 0 {
		goto aq
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(H)+18)))
	if bK == 1 {
		bL = *(*int32)(unsafe.Add(a, uint32(H)+8))
		O = ad
		f = bL
		goto B
	}
aq:
	ar = ad & 1
	if ar != 0 {
		y = c
		z = H
		A = e
		B = ar
		C = u
		D = h
		goto b
	}
	as = ar
	goto y
z:
	at = 1
	m.StepsLeft = b - 1
	bN = Fn2296(m, H, at)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == at {
		k = c
		l = H
		n = e
		o = as
		p = d
		q = u
		r = h
		s = at
		goto a
	}
	aM = bN
	goto A
C:
	if f == 0 {
		y = c
		z = f
		A = e
		B = O
		C = u
		D = h
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bQ != 36 {
		ah = f
		ai = e
		v = O
		w = u
		x = h
		goto M
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bR == 0 {
		y = c
		z = f
		A = e
		B = O
		C = u
		D = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+39)) = uint8(aN)
	ae = f + aN
	goto D
E:
	aO = 0
	m.StepsLeft = b - 1
	bT = Fn2939(m, d, aO, ae, aO)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		k = c
		l = f
		n = e
		o = ae
		p = d
		q = u
		r = h
		s = 2
		goto a
	}
	t = bT
	goto F
G:
	aP = base.B2i32(uint32(t) < 4294967291)
	if aP == 0 {
		goto ar
	}
	au = aP
as:
	aR = e + 4
	af = h - 1
	aS = base.B2i32(af == 0)
	if af == 0 {
		P = aS
		Q = aR
		R = t
		S = au
		T = af
		goto e
	}
	aJ = aS
	e = aR
	ap = t
	aq = au
	h = af
	goto u
at:
	ag = aQ
	goto H
ar:
	aQ = base.B2i32(t != -2)
	if t != -2 {
		goto at
	}
	au = aQ
	goto as
I:
	m.StepsLeft = b - 1
	Fn2951(m, c, f, t)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		k = c
		l = f
		n = e
		o = t
		p = d
		q = ag
		r = h
		s = 3
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn3627(m, c, d)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		k = c
		l = P
		n = Q
		o = R
		p = d
		q = S
		r = T
		s = 4
		goto a
	}
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(N))) = ah
	goto O
P:
	m.StepsLeft = b - 1
	b4 = Fn2308(m, 25313171, N)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		k = c
		l = ah
		n = ai
		o = v
		p = d
		q = w
		r = x
		s = 5
		goto a
	}
	i = b4
	goto Q
R:
	if c == 0 {
		y = c
		z = i
		A = ai
		B = v
		C = w
		D = x
		goto b
	}
	I = base.B2i32(i == 0)
	goto S
T:
	if I != 0 {
		an = c
		aw = I
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = b8
	goto U
V:
	aT = 1
	m.StepsLeft = b - 1
	ca = Fn2351(m, aj, i, -1, aT, -1)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == aT {
		k = aj
		l = i
		n = I
		o = v
		p = d
		q = w
		r = x
		s = 6
		goto a
	}
	aU = ca
	goto W
X:
	cd = *(*int32)(unsafe.Add(a, _consts[21]))
	ak = base.B2i32(cd == 0)
	goto Y
Z:
	if ak != 0 {
		aX = ak
		am = I
		goto af
	}
	cf = *(*int32)(unsafe.Add(a, _consts[22]))
	al = cf
	goto aa
ab:
	m.StepsLeft = b - 1
	ch = m.T0[al].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		k = al
		l = i
		n = I
		o = v
		p = d
		q = w
		r = x
		s = 7
		goto a
	}
	av = ch
	goto ac
ad:
	ck = 28484984
	cl = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = cl - av
	cm = 28485020
	cn = *(*int32)(unsafe.Add(a, _consts[24]))
	aV = cn - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aV
	aW = aV
	goto ae
ag:
	cp = *(*int32)(unsafe.Add(a, _consts[25]))
	U = cp
	goto ah
ai:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		k = U
		l = i
		n = am
		o = v
		p = d
		q = w
		r = x
		s = 8
		goto a
	}
	goto aj
al:
	aY = 0
	cu = m.G1
	if cu == 2 {
		goto au
	}
	L = an
	ax = aY
av:
	cB = m.G1
	if cB == 2 {
		goto aw
	}
	ay = aY
ax:
	cI = m.G1
	cJ = m.G1
	if cJ != 0 {
		goto ay
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+17)))
	V = a0
	a1 = base.B2i32(cK&144 == 0)
az:
	if a1 != 0 {
		goto aA
	}
	a2 = 1
aB:
	if a2 != 0 {
		goto aC
	}
aD:
	cP = m.G1
	if cP == 0 {
		goto aE
	}
aF:
	az = V
aG:
	cR = m.G1
	if cR == 0 {
		goto aH
	}
	j = L
	aA = az
aI:
	cT = m.G1
	if cT == 0 {
		goto aJ
	}
	aB = aA
aK:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(ay == 1) != 0 {
		goto aL
	}
aM:
	c0 = m.G1
	if c0 == 0 {
		goto aN
	}
c:
	db = m.G1
	if db == 1 {
		k = an
		l = i
		n = aw
		o = v
		p = d
		q = w
		r = x
		s = 9
		goto a
	}
	goto am
au:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cA = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	L = cz
	ax = cA
	goto av
f:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = bd
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bb
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bc
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 8
	goto c
aw:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	ay = cH
	goto ax
ay:
	V = ax
	a1 = ax
	goto az
aA:
	a2 = cI
	goto aB
aC:
	cL = m.G1
	a3 = 0
	if base.B2i32(cL == a3)|base.B2i32(ay == a3) != 0 {
		goto aO
	}
aP:
	cN = m.G1
	if cN == 0 {
		goto aQ
	}
	goto aD
aO:
	m.StepsLeft = b - 1
	Fn2352(m, V)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		bb = L
		bc = V
		bd = 0
		goto f
	}
	goto aP
aQ:
	cO = *(*int32)(unsafe.Add(a, uint32(L)))
	az = cO
	goto aG
aE:
	cQ = 1
	*(*uint16)(unsafe.Add(a, uint32(V)+16)) = uint16(cQ)
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = 7
	a4 = *(*int32)(unsafe.Add(a, uint32(az)+20))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+83)))
	j = a4
	aA = cS
	goto aI
aJ:
	if aA != 0 {
		goto c
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+84)))
	if cU != 0 {
		goto c
	}
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+83)) = uint8(cV)
	cW = *(*int32)(unsafe.Add(a, uint32(j)+220))
	if 0 < cW {
		goto aR
	}
aS:
	a5 = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+332)) = uint16(a5)
	cX = *(*int32)(unsafe.Add(a, uint32(j)+328))
	*(*int32)(unsafe.Add(a, uint32(j)+328)) = cX + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+288))
	if a6 == a5 {
		goto c
	}
	aB = a6
	goto aK
aR:
	*(*int32)(unsafe.Add(a, uint32(j)+320)) = 1
	goto aS
aL:
	m.StepsLeft = b - 1
	Fn2347(m, aB, 25167801, 0)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cZ = m.G1
	if cZ == a7 {
		bb = j
		bc = aB
		bd = a7
		goto f
	}
	goto aM
aN:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+288))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = 7
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+164))
	if a9 == 0 {
		goto c
	}
	W = a9
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 7
	c1 = *(*int32)(unsafe.Add(a, uint32(W)+40))
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = c1 + 1
	ba = *(*int32)(unsafe.Add(a, uint32(W)+164))
	if ba != 0 {
		W = ba
		goto aT
	}
	goto c
an:
	m.StepsLeft = b - 1
	Fn2980(m, d)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		k = y
		l = z
		n = A
		o = B
		p = d
		q = C
		r = D
		s = 10
		goto a
	}
	goto d
ao:
	m.G0 = N + 16
	goto ap
}
func Fn3785(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aD, aE, aF, aG, aH, q, aI, aJ, aK, aL, c, N, W, O, aM int32
	var aN, aO, aP, aQ, aR, aS, d, aT, u, aU, X, Y, r, aV, aW, v int32
	var aX, Z, aY, aZ, aa, ab, ac, ad, ae, af, a0, ag, l, n, w, a1 int32
	var a2, x, a3, a4, y, a5, a6, ah, a7, P, a8, a9, ba, bb, bc, ai int32
	var aj, ak, bd, be, z, bf, bg, k, bh, al, am, A, o, bi, bj, B int32
	var bk, bl, C, bm, bn, bo, Q, bp, bq, br, bs, bt, an, ao, ap, bu int32
	var bv, D, bw, bx, aq, by, ar, E, p, bz, bA, F, bB, bC, G, bD int32
	var bE, bF, R, bG, bH, bI, bJ, bK, as, at, au, bL, bM, H, bN, bO int32
	var S, bP, bQ, I, bR, bS, J, bT, bU, bV, T, bW, bX, bY, bZ, b0 int32
	var av, aw, ax, b1, b2, U, b3, b4, e, f, g, h, b5, b6, b7, b8 int32
	var b9, ca, s, cb, cc, cd int32
	var ce, ay, az, V, aA, K, L, aB, aC, i, j int64
	_, _, _, _, _, _, _, _ = a9, bb, bq, bs, bH, bJ, bX, bZ
	t = 0
	aD = m.G1
	if aD == 2 {
		goto c
	}
	c = l0
	N = t
	W = t
	O = t
	ay = 0
d:
	aM = m.G1
	if aM == 2 {
		goto e
	}
	d = t
f:
	aT = m.G1
	if aT == 0 {
		goto g
	}
	u = W
	V = ay
h:
	aU = m.G1
	if aU == 0 {
		goto i
	}
	X = u
	aA = V
j:
	Y = N
	r = X
	K = aA
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = m.G1
	if aV == 0 {
		goto l
	}
	v = Y
m:
	aX = m.G1
	Z = 0
	if base.B2i32(aX == Z)|base.B2i32(d == Z) != 0 {
		goto n
	}
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	ac = v
	ad = r
	aC = K
q:
	ae = ac
	af = ad
	i = aC
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
	l = ae
	n = af
	w = O
t:
	a1 = m.G1
	if a1 == 0 {
		goto u
	}
	x = w
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	y = x
x:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	P = y
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	aj = P
B:
	ak = aj
C:
	bd = m.G1
	if bd == 0 {
		goto D
	}
	z = ak
E:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
G:
	k = z
H:
	bh = m.G1
	if bh == 0 {
		goto I
	}
	A = l
	o = n
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
	B = A
L:
	bk = m.G1
	if bk == 0 {
		goto M
	}
	C = B
N:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(d == 3) != 0 {
		goto O
	}
	Q = C
P:
	bp = m.G1
	if bp == 0 {
		goto Q
	}
	ao = Q
R:
	ap = ao
S:
	bu = m.G1
	if bu == 0 {
		goto T
	}
	D = ap
U:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
W:
	aq = D
X:
	by = m.G1
	if by == 0 {
		goto Y
	}
	E = aq
	p = o
Z:
	bz = m.G1
	if bz == 0 {
		goto aa
	}
	F = E
ab:
	bB = m.G1
	if bB == 0 {
		goto ac
	}
	G = F
ad:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 5) != 0 {
		goto ae
	}
	R = G
af:
	bG = m.G1
	if bG == 0 {
		goto ag
	}
	at = R
ah:
	au = at
ai:
	bL = m.G1
	if bL == 0 {
		goto aj
	}
	H = au
ak:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(d == 6) != 0 {
		goto al
	}
am:
	S = H
an:
	bP = m.G1
	if bP == 0 {
		goto ao
	}
	I = p
ap:
	bR = m.G1
	if bR == 0 {
		goto aq
	}
	J = I
ar:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(d == 7) != 0 {
		goto as
	}
	T = J
at:
	bW = m.G1
	if bW == 0 {
		goto au
	}
	aw = T
av:
	ax = aw
aw:
	b1 = m.G1
	if b1 == 0 {
		goto ax
	}
	U = ax
ay:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(d == 8) != 0 {
		goto az
	}
b:
	m.StepsLeft = b
	return
c:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ce = *(*int64)(unsafe.Add(a, uint32(q)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aI
	N = aL
	W = aJ
	O = aK
	ay = ce
	goto d
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = h
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = j
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 24
	m.StepsLeft = b
	return
e:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	d = aS
	goto f
g:
	if c == 0 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(c)+32))
	u = base.B2i32(az <= 0)
	V = az
	goto h
i:
	if u != 0 {
		ae = N
		af = u
		i = V
		goto r
	}
	X = c + 56
	aA = 0
	goto j
l:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	v = aW
	goto m
n:
	m.StepsLeft = b - 1
	Fn3786(m, v)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		e = v
		f = r
		g = O
		j = K
		h = 0
		goto a
	}
	goto o
p:
	aa = r + 4
	L = K + 1
	aB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	ab = base.B2i32(L < aB)
	if L < aB {
		Y = ab
		r = aa
		K = L
		goto k
	}
	ac = ab
	ad = aa
	aC = L
	goto q
s:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = ag
	n = c + 20
	w = base.B2i32(ag == 0)
	goto t
u:
	if w != 0 {
		k = w
		goto H
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[21]))
	x = base.B2i32(a2 == 0)
	goto v
w:
	if x != 0 {
		ak = x
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[22]))
	y = a4
	goto x
y:
	m.StepsLeft = b - 1
	a6 = m.T0[y].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	ah = 1
	a7 = m.G1
	if a7 == ah {
		e = l
		f = n
		g = y
		j = i
		h = ah
		goto a
	}
	P = a6
	goto z
A:
	a9 = 28484984
	ba = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ba - P
	bb = 28485020
	bc = *(*int32)(unsafe.Add(a, _consts[24]))
	ai = bc - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = ai
	aj = ai
	goto B
D:
	be = *(*int32)(unsafe.Add(a, _consts[25]))
	z = be
	goto E
F:
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		e = l
		f = n
		g = z
		j = i
		h = 2
		goto a
	}
	goto G
I:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	am = *(*int32)(unsafe.Add(a, uint32(c)+48))
	A = base.B2i32(am == al)
	o = am
	goto J
K:
	if A != 0 {
		aq = A
		goto X
	}
	bj = *(*int32)(unsafe.Add(a, _consts[21]))
	B = base.B2i32(bj == 0)
	goto L
M:
	if B != 0 {
		ap = B
		goto S
	}
	bl = *(*int32)(unsafe.Add(a, _consts[22]))
	C = bl
	goto N
O:
	m.StepsLeft = b - 1
	bn = m.T0[C].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		e = C
		f = o
		g = k
		j = i
		h = 3
		goto a
	}
	Q = bn
	goto P
Q:
	bq = 28484984
	br = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = br - Q
	bs = 28485020
	bt = *(*int32)(unsafe.Add(a, _consts[24]))
	an = bt - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = an
	ao = an
	goto R
T:
	bv = *(*int32)(unsafe.Add(a, _consts[25]))
	D = bv
	goto U
V:
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		e = D
		f = o
		g = k
		j = i
		h = 4
		goto a
	}
	goto W
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = base.B2i32(ar == 0)
	p = ar
	goto Z
aa:
	if E != 0 {
		S = E
		goto an
	}
	bA = *(*int32)(unsafe.Add(a, _consts[21]))
	F = base.B2i32(bA == 0)
	goto ab
ac:
	if F != 0 {
		au = F
		goto ai
	}
	bC = *(*int32)(unsafe.Add(a, _consts[22]))
	G = bC
	goto ad
ae:
	m.StepsLeft = b - 1
	bE = m.T0[G].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		e = G
		f = p
		g = k
		j = i
		h = 5
		goto a
	}
	R = bE
	goto af
ag:
	bH = 28484984
	bI = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = bI - R
	bJ = 28485020
	bK = *(*int32)(unsafe.Add(a, _consts[24]))
	as = bK - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = as
	at = as
	goto ah
aj:
	bM = *(*int32)(unsafe.Add(a, _consts[25]))
	H = bM
	goto ak
al:
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		e = H
		f = p
		g = k
		j = i
		h = 6
		goto a
	}
	goto am
ao:
	bQ = *(*int32)(unsafe.Add(a, _consts[21]))
	I = base.B2i32(bQ == 0)
	goto ap
aq:
	if I != 0 {
		ax = I
		goto aw
	}
	bS = *(*int32)(unsafe.Add(a, _consts[22]))
	J = bS
	goto ar
as:
	m.StepsLeft = b - 1
	bU = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		e = S
		f = J
		g = k
		j = i
		h = 7
		goto a
	}
	T = bU
	goto at
au:
	bX = 28484984
	bY = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = bY - T
	bZ = 28485020
	b0 = *(*int32)(unsafe.Add(a, _consts[24]))
	av = b0 - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = av
	aw = av
	goto av
ax:
	b2 = *(*int32)(unsafe.Add(a, _consts[25]))
	U = b2
	goto ay
az:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		e = S
		f = U
		g = k
		j = i
		h = 8
		goto a
	}
	goto b
	goto b
}
func Fn3871(m *base.Module, l0 int32, l1 int64, l2 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aK, aL, aM, aN, aO, o, aP, aQ, aR, aS, aT, aU, f, ae, y int32
	var af, t, ag, aV, aW, aX, aY, aZ, a0, a1, g, a2, a3, ah, a4, R int32
	var u, a5, a6, z, c, a7, ai, S, a8, aj, a9, ba, h, bb, bc, A int32
	var bd, be, bf, B, bg, ak, bh, al, bi, v, bj, bk, T, am, bl, bm int32
	var an, ao, C, bn, bo, D, bp, bq, E, br, bs, bt, U, bu, bv, ap int32
	var bw, bx, aq, ar, as, at, V, by, bz, F, bA, bB, bC, bD, bE, au int32
	var G, w, q, bF, av, bG, bH, aw, bI, bJ, H, bK, bL, bM, ax, bN int32
	var bO, I, bP, bQ, bR, ay, bS, J, bT, K, r, d, bU, az, bV, bW int32
	var bX, x, bY, bZ, b0, L, b1, W, b2, b3, b4, b5, X, b6, b7, b8 int32
	var b9, ca, aA, cb, cc, e, N, cd, ce, cf, cg, ch, ci, cj, aB, ck int32
	var cl, O, aC, cm, cn, aD, P, co, aE, cp, Y, Z, aa, cq, aF, cr int32
	var cs, aG, ct, cu, cv, cw, cx, cy, cz, cA, aH, cB, cC, cD, ab, cE int32
	var aI, Q, cF, cG, i, j, k, l, n, cH, cI, cJ, cK, cL, cM, p int32
	var cN, cO, cP int32
	var cQ, cR, ac, ad, cS, cT, aJ int64
	_, _ = bv, bw
	s = 0
	aK = m.G1
	if aK == 2 {
		goto f
	}
	f = l0
	ac = l1
	ad = l2
	ae = s
	y = s
	af = s
	t = s
	ag = s
g:
	aV = m.G1
	if aV == 2 {
		goto h
	}
	g = s
i:
	a2 = m.G1
	if a2 == 0 {
		goto j
	}
	R = af
	u = ag
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	z = ae
	c = R
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	S = z
o:
	a8 = m.G1
	aj = 0
	if base.B2i32(a8 == aj)|base.B2i32(g == aj) != 0 {
		goto p
	}
	h = S
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	A = y
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	B = A
u:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	v = B
w:
	bj = m.G1
	if bj == 0 {
		goto x
	}
	am = v
y:
	bl = m.G1
	if bl == 0 {
		goto z
	}
	an = am
A:
	ao = an
	C = t
B:
	bn = m.G1
	if bn == 0 {
		goto C
	}
	D = ao
D:
	bp = m.G1
	if bp == 0 {
		goto E
	}
	E = D
F:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	U = E
H:
	bu = m.G1
	if bu == 0 {
		goto I
	}
	ar = U
	as = C
J:
	at = ar
	V = as
K:
	by = m.G1
	if by == 0 {
		goto L
	}
	F = at
M:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
O:
	bC = m.G1
	if bC == 0 {
		goto P
	}
	au = h
Q:
	G = au
	w = F
	q = V
R:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	aw = G
T:
	bI = m.G1
	if bI == 0 {
		goto U
	}
	H = aw
V:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
	ax = H
X:
	bN = m.G1
	if bN == 0 {
		goto Y
	}
	I = ax
Z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
	ay = I
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	K = ay
	r = w
	d = c
ad:
	bU = m.G1
	if K != 0 {
		goto ae
	}
	az = 1
af:
	if az != 0 {
		goto ag
	}
ah:
	bX = m.G1
	if bX != 0 {
		goto ai
	}
	x = 0
aj:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 8) != 0 {
		goto ak
	}
	L = q
al:
	b1 = m.G1
	if b1 == 0 {
		goto am
	}
an:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 9) != 0 {
		goto ao
	}
	aI = x
ap:
	Q = aI
c:
	cF = m.G1
	if cF == 0 {
		goto aq
	}
b:
	cG = m.G1
	if cG == 0 {
		goto ar
	}
as:
	m.StepsLeft = b
	return
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 40
	aO = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	cQ = *(*int64)(unsafe.Add(a, uint32(o)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+36))
	cR = *(*int64)(unsafe.Add(a, uint32(o)+4))
	f = aP
	ac = cR
	ad = cQ
	ae = aQ
	y = aR
	af = aS
	t = aT
	ag = aU
	goto g
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = n
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = ac
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = u
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 40
	m.StepsLeft = b
	return
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	g = a1
	goto i
j:
	a3 = m.G0
	ah = a3 - 16
	m.G0 = ah
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	R = a4
	u = ah
	goto k
l:
	if R != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	z = a6
	c = f - -64
	goto m
n:
	if z != 0 {
		G = z
		w = y
		q = t
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	cS = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = cS
	S = ai
	goto o
p:
	m.StepsLeft = b - 1
	a9 = Fn2308(m, 25331611, u)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		i = S
		j = y
		k = c
		l = t
		n = 0
		goto a
	}
	h = a9
	goto q
r:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+44))
	A = bc
	goto s
t:
	if A != 0 {
		am = A
		goto y
	}
	if h != 0 {
		be = *(*int32)(unsafe.Add(a, uint32(f)))
		bf = *(*int32)(unsafe.Add(a, uint32(be)))
		B = bf
		goto u
	}
	Q = 7
	goto c
v:
	ak = 0
	m.StepsLeft = b - 1
	bh = Fn2334(m, B, h, -1, 165, ak, c, ak)
	a = m.M
	b = m.StepsLeft
	al = 1
	bi = m.G1
	if bi == al {
		i = h
		j = B
		k = c
		l = t
		n = al
		goto a
	}
	v = bh
	goto w
x:
	bk = base.B2i32(v == 1)
	if v == 1 {
		goto at
	}
	T = v
au:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = T
	ao = T
	C = bk
	goto B
at:
	T = 11
	goto au
z:
	bm = base.B2i32(h == 0)
	if h == 0 {
		goto b
	}
	an = bm
	goto A
C:
	bo = *(*int32)(unsafe.Add(a, _consts[21]))
	D = base.B2i32(bo == 0)
	goto D
E:
	if D != 0 {
		at = D
		V = C
		goto K
	}
	bq = *(*int32)(unsafe.Add(a, _consts[22]))
	E = bq
	goto F
G:
	m.StepsLeft = b - 1
	bs = m.T0[E].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		i = h
		j = E
		k = c
		l = C
		n = 2
		goto a
	}
	U = bs
	goto H
I:
	bv = 28484984
	ap = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ap - U
	bw = 28485020
	bx = *(*int32)(unsafe.Add(a, _consts[24]))
	aq = bx - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aq
	ar = aq
	as = ap
	goto J
L:
	bz = *(*int32)(unsafe.Add(a, _consts[25]))
	F = bz
	goto M
N:
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		i = h
		j = F
		k = c
		l = V
		n = 3
		goto a
	}
	goto O
P:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if bD != 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	au = bE
	goto Q
S:
	av = 1
	m.StepsLeft = b - 1
	bG = Fn2477(m, G, av, ac)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == av {
		i = G
		j = w
		k = c
		l = q
		n = 4
		goto a
	}
	aw = bG
	goto T
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	H = bJ
	goto V
W:
	m.StepsLeft = b - 1
	bL = Fn2477(m, H, 2, ad)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		i = H
		j = w
		k = c
		l = q
		n = 5
		goto a
	}
	ax = bL
	goto X
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	I = bO
	goto Z
aa:
	m.StepsLeft = b - 1
	bQ = Fn2335(m, I)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		i = I
		j = w
		k = c
		l = q
		n = 6
		goto a
	}
	ay = bQ
	goto ab
ac:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 0 {
		bT = *(*int32)(unsafe.Add(a, uint32(J)))
		cT = *(*int64)(unsafe.Add(a, uint32(J)+136))
		K = base.B2i32(cT <= 0)
		r = bT
		d = J
		goto ad
	}
	Q = 0
	goto c
ae:
	az = bU
	goto af
ag:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(g == 7) != 0 {
		goto av
	}
aw:
	goto ah
av:
	m.StepsLeft = b - 1
	Fn2344(m, r, d)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		i = K
		j = r
		k = d
		l = q
		n = 7
		goto a
	}
	goto aw
ai:
	x = K
	goto aj
ak:
	m.StepsLeft = b - 1
	bZ = Fn2345(m, d)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		i = x
		j = r
		k = d
		l = q
		n = 8
		goto a
	}
	L = bZ
	goto al
am:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = W
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+151)) = uint8(b2)
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aJ
	b3 = 65282
	*(*uint16)(unsafe.Add(a, uint32(d)+148)) = uint16(b3)
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = W
	if L == W {
		goto ax
	}
ay:
	goto an
ax:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	if b4 == 0 {
		Q = x
		goto c
	}
	goto ay
ao:
	X = 0
	b6 = m.G1
	if b6 == 2 {
		goto az
	}
	e = r
	N = L
aA:
	cd = m.G1
	if cd == 2 {
		goto aB
	}
	aB = X
aC:
	ck = m.G1
	if ck == 0 {
		goto aD
	}
	O = X
	aC = X
aE:
	cm = m.G1
	if cm == 0 {
		goto aF
	}
	aa = N
aG:
	cq = m.G1
	aF = 0
	if base.B2i32(cq == aF)|base.B2i32(aB == aF) != 0 {
		goto aH
	}
aI:
	cs = m.G1
	if cs == 0 {
		goto aJ
	}
	aG = aa
aK:
	ct = m.G1
	if ct == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cE = m.G1
	if cE == 1 {
		i = x
		j = r
		k = d
		l = L
		n = 9
		goto a
	}
	aI = ab
	goto ap
az:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aA)))
	cc = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	e = cb
	N = cc
	goto aA
aM:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = e
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aa
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	ab = 0
	goto d
aB:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aB = cj
	goto aC
aD:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	O = cl
	aC = base.B2i32(N == 3082)
	goto aE
aF:
	if aC|O&255 == 0 {
		aG = N
		goto aK
	}
	cn = base.B2i32(O&255 == 0)
	if O&255 == 0 {
		Z = cn
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if aD != 0 {
		Z = aD
		goto e
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = P
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(P)
	co = *(*int32)(unsafe.Add(a, uint32(e)+328))
	aE = co - 1
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = aE
	if aE == P {
		goto aN
	}
	Y = P
aO:
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(Y)
	Z = Y
e:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 7
	aa = Z
	goto aG
aN:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(e)+334)))
	Y = cp
	goto aO
aH:
	m.StepsLeft = b - 1
	Fn2355(m, e, 7)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto aM
	}
	goto aI
aJ:
	ab = 7
	goto d
aL:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+72))
	ab = aG & cu
	goto d
aq:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Q
	goto b
ar:
	m.G0 = u + 16
	goto as
}
func Fn3925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, a2, a3, a4, a5, a6, d, a7, a8, a9, ba, bb, bc, bd, be, e int32
	var c, w, am, an, ao, ap, N, bf, bg, bh, bi, bj, bk, bl, O, bm int32
	var bn, x, bo, y, bp, aq, z, bq, P, k, ar, as, at, au, Q, av int32
	var aw, ax, R, ay, az, br, p, S, T, A, bs, bt, bu, bv, U, V int32
	var q, bw, aA, bx, aB, by, bz, B, bA, W, bB, bC, bD, aC, bE, r int32
	var bF, C, bG, D, f, E, X, aD, F, Y, aE, aF, aG, aH, aI, l int32
	var n, Z, G, o, H, i, aJ, aK, aL, s, aa, ab, aM, aN, ac, I int32
	var bH, J, ad, ae, af, aO, aP, aQ, aR, aS, t, K, aT, h, bI, bJ int32
	var aU, aV, ag, ah, ai, bK, aW, L, aX, aj, aY, u, v, bL, aZ, a0 int32
	var bM, bN, bO, bP, bQ, bR, g, bS, bT, bU int32
	var bV, ak, al, a1 int64
	_, _ = bH, bJ
	j = 0
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	e = l0
	c = l1
	w = l2
	am = j
	an = j
	ao = j
	ap = j
	N = j
	ak = 0
l:
	bf = m.G1
	if bf == 2 {
		goto m
	}
	O = j
n:
	bm = m.G1
	if bm == 0 {
		goto o
	}
	T = am
	A = an
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	U = T
	V = ao
	q = ap
r:
	bw = m.G1
	if q != 0 {
		goto s
	}
	aA = 1
t:
	if aA == 0 {
		W = q
		goto f
	}
	bx = m.G1
	aB = 0
	if base.B2i32(bx == aB)|base.B2i32(O == aB) != 0 {
		goto u
	}
	B = q
v:
	bA = m.G1
	if bA == 0 {
		goto w
	}
	W = B
f:
	bB = m.G1
	if bB != 0 {
		goto x
	}
	al = base.I64_extend_i32_u((U + A) << 2)
y:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(O == 1) != 0 {
		goto z
	}
	r = N
A:
	bF = m.G1
	if bF == 0 {
		goto B
	}
g:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 40
	a6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bV = *(*int64)(unsafe.Add(a, uint32(d)+32))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = a7
	c = be
	w = a8
	am = a9
	an = ba
	ao = bb
	ap = bc
	N = bd
	ak = bV
	goto l
h:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = a0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aZ
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = N
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = a1
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 40
	m.StepsLeft = b
	return 0
m:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	O = bl
	goto n
o:
	if c&3 == 0 {
		k = c
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bn == 0 {
		goto D
	}
	x = c + 1
	if x&3 == 0 {
		k = x
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bo == 0 {
		p = x
		goto b
	}
	y = c + 2
	if y&3 == 0 {
		k = y
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bp == 0 {
		p = y
		goto b
	}
	aq = 3
	z = c + aq
	if z&aq == 0 {
		k = z
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bq == 0 {
		p = z
		goto b
	}
	P = c + 4
	if P&3 != 0 {
		p = P
		goto b
	}
	k = P
a:
	ar = k - 5
	as = k - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 4
	au = ar + at
	Q = as + at
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	aw = -2139062144
	if (16843008-av|av)&aw == aw {
		ar = au
		as = Q
		goto E
	}
	ax = au
	R = Q
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 1
	az = ax + ay
	br = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if br != 0 {
		ax = az
		R = R + ay
		goto F
	}
	p = az
b:
	S = p - c
G:
	T = base.B2i32(S <= 0)
	A = S
	goto p
D:
	S = 0
	goto G
q:
	if T != 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+144))
	bu = *(*int32)(unsafe.Add(a, _consts[39]))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+140))
	U = bv
	V = bt
	q = bu
	goto r
s:
	aA = bw
	goto t
u:
	m.StepsLeft = b - 1
	by = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		aZ = q
		a1 = ak
		a0 = 0
		goto h
	}
	B = by
	goto v
w:
	if B == 0 {
		W = B
		goto f
	}
	m.StepsLeft = b
	return 7
x:
	al = ak
	goto y
z:
	m.StepsLeft = b - 1
	bD = Fn2290(m, V, al)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bE = m.G1
	if bE == aC {
		aZ = W
		a1 = al
		a0 = aC
		goto h
	}
	r = bD
	goto A
B:
	if r == 0 {
		goto H
	}
	C = c + A
	bG = *(*int32)(unsafe.Add(a, uint32(e)+140))
	D = c
	f = bG
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = D + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if uint32(X) < 192 {
		goto J
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[40]))))
	if uint32(C) <= uint32(E) {
		l = aD
		n = E
		goto i
	}
	F = E
	Y = aD
	aE = C - 1 - D
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aF&192 != 128 {
		l = Y
		n = F
		goto i
	}
	aG = aF&63 | Y<<6
	aH = 1
	aI = aE - aH
	if aI != 0 {
		F = F + aH
		Y = aG
		aE = aI
		goto K
	}
	l = aG
	n = C
i:
	Z = 65533
	if l&-2 == 65534 {
		H = n
		i = Z
		goto d
	}
	if uint32(l) < 128 {
		H = n
		i = Z
		goto d
	}
	if l&-2048 == 55296 {
		H = n
		i = Z
		goto d
	}
	G = n
	o = l
L:
	if uint32(o) <= 127 {
		goto M
	}
	if 1048575 < uint32(o) {
		goto N
	}
	H = G
	i = o
d:
	aJ = int32(uint32(i)>>15) & 131070
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+uint32(_consts[41]))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+uint32(_consts[42]))))
	if uint32(aK) <= uint32(aL) {
		goto O
	}
	s = i & 65535
	aa = aL
	ab = aK
	aM = -1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = aa + ab
	ac = int32(uint32(aN) >> 1)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(aN&-2)+uint32(_consts[43]))))
	bH = base.B2i32(uint32(s) < uint32(I))
	if uint32(s) < uint32(I) {
		goto Q
	}
	J = ac
R:
	if uint32(s) < uint32(I) {
		goto S
	}
	ad = ac + 1
T:
	if uint32(s) < uint32(I) {
		goto U
	}
	ae = ab
V:
	if ad < ae {
		aa = ad
		ab = ae
		aM = J
		goto P
	}
	af = 0
	if J < af {
		t = af
		goto c
	}
	aO = J << 1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+uint32(_consts[44]))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+uint32(_consts[43]))))
	if uint32(int32(uint32(aP)>>5)+aQ) <= uint32(s) {
		t = af
		goto c
	}
	aR = aP & 31
	if aR != 30 {
		t = aR
		goto c
	}
	if (i-aQ)&1 != 0 {
		goto W
	}
	aS = 9
X:
	t = aS
c:
	K = H
	aT = t
	h = i
Y:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aT+(e+148)))))
	if bI == w {
		u = K
		v = f
		goto e
	}
	if 4294967246 <= uint32(h-818) {
		goto Z
	}
aa:
	ag = 0
	if f <= ag {
		L = ag
		goto j
	}
	ah = r
	ai = ag
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(h) < uint32(bK) {
		L = ai
		goto j
	}
	aW = ai + 1
	if f != aW {
		ah = ah + 4
		ai = aW
		goto ab
	}
	L = f
j:
	aX = 2
	aj = r + L<<(uint(aX)%32)
	aY = (f - L) << (uint(aX) % 32)
	if aY != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(aj))) = h
	u = K
	v = f + 1
e:
	if uint32(u) < uint32(C) {
		D = u
		f = v
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = r
	goto g
H:
	m.StepsLeft = b
	return 7
N:
	K = G
	aT = 0
	h = o
	goto Y
J:
	G = E
	o = X
	goto L
M:
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(w)
	u = G
	v = f
	goto e
O:
	t = 0
	goto c
Q:
	J = aM
	goto R
S:
	ad = aa
	goto T
U:
	ae = ac
	goto V
W:
	aS = 5
	goto X
Z:
	bJ = base.B2i32(uint32(h) < 800)
	if uint32(h) < 800 {
		goto ae
	}
	aU = 221688
af:
	if uint32(h) < 800 {
		goto ag
	}
	aV = -800
ah:
	if int32(uint32(aU)>>(uint(h+aV)%32))&1 != 0 {
		u = K
		v = f
		goto e
	}
	goto aa
ae:
	aU = 134389727
	goto af
ag:
	aV = -768
	goto ah
ac:
	base.MemoryCopy(m, aj+4, aj, aY)
	goto ad
C:
	m.StepsLeft = b
	return 0
}
func Fn3944(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bI, bJ, bK, bL, bM, d, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, I, c, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, bZ int32
	var b0, b1, b2, b3, b4, b5, ad, b6, aT, b7, b8, ae, aU, o, b9, af int32
	var aV, aW, aX, aY, aZ, J, g, h, i, n, a0, K, ca, a1, cb, a2 int32
	var cc, ag, L, x, cd, ce, ah, ai, a3, a4, a5, a6, aj, ak, a7, a8 int32
	var a9, cf, ba, bb, A, N, O, B, cg, ch, ci, P, p, cj, bc, ck int32
	var bd, cl, cm, al, cn, Q, co, am, cp, cq, cr, cs, ct, R, cu, cv int32
	var cw, cx, C, q, be, an, cy, cz, cA, cB, cC, cD, cE, S, cF, cG int32
	var T, cH, D, cI, U, bf, bg, cJ, ao, bh, ap, E, V, cK, bi, cL int32
	var cM, F, cN, G, bj, bk, cO, H, cP, W, bl, bm, cQ, aq, bn, ar int32
	var X, as, cR, cS, bo, cT, Y, cU, bp, r, y, s, cV, cW, cX, bq int32
	var at, cY, au, av, aw, ax, cZ, c0, c1, c2, c3, c4, Z, c5, c6, c7 int32
	var br, bs, c8, bt, aa, c9, ay, az, bu, bv, aA, aB, t, da, ab, aC int32
	var aD, z, aE, bw, db, bx, dc, by, aF, bz, aG, bA, dd, u, v, j int32
	var k, l, w, de, aH, bB, df, dg, dh, di, aI, bC, dj, bD, ac, dk int32
	var dl, dm, bE, dn, do, bF, bG, dp, dq, dr, ds, dt, du, e, dv, dw int32
	var dx int32
	var bH float64
	f = 0
	bI = m.G1
	if bI == 2 {
		goto j
	}
	I = l0
	c = l1
	aJ = f
	aK = f
	aL = f
	aM = f
	aN = f
	aO = f
	aP = f
	aQ = f
	aR = f
	aS = f
k:
	bZ = m.G1
	if bZ == 2 {
		goto l
	}
	ad = f
m:
	b6 = m.G1
	if b6 == 0 {
		goto n
	}
	ae = aJ
	aU = aM
	o = aN
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	aV = aO
	aW = aP
	aX = aQ
q:
	aY = ae
	aZ = aK
	J = aL
	g = aU
	h = aV
	i = aW
	n = aX
	a0 = aR
	K = aS
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = m.G1
	if ca == 0 {
		goto s
	}
	ag = aY
	L = aZ
	x = a0
t:
	cd = m.G1
	if cd == 0 {
		goto u
	}
	A = ag
	N = L
	O = J
	B = K
v:
	cg = m.G1
	if cg == 0 {
		goto w
	}
	P = N
	p = O
x:
	cj = m.G1
	if P != 0 {
		goto y
	}
	bc = 1
z:
	if bc != 0 {
		goto A
	}
	Q = A
B:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(ad == 1) != 0 {
		goto C
	}
	bt = Q
D:
	aa = bt
E:
	c9 = m.G1
	if c9 == 0 {
		goto F
	}
	bu = P
	bv = B
G:
	aA = bu
	aB = p
	t = bv
f:
	da = m.G1
	if da == 0 {
		goto H
	}
	u = aA
	v = aB
	j = h
	k = i
	l = n
	w = t
a:
	de = m.G1
	if de == 0 {
		goto I
	}
J:
	dg = m.G1
	if dg == 0 {
		goto K
	}
	bD = o
L:
	ac = bD
d:
	dk = m.G1
	if dk == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 48
	bM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = bN
	c = bY
	aJ = bO
	aK = bP
	aL = bQ
	aM = bR
	aN = bS
	aO = bT
	aP = bU
	aQ = bV
	aR = bW
	aS = bX
	goto k
g:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bG
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = B
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 48
	m.StepsLeft = b
	return 0
l:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ad = b5
	goto m
n:
	aT = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = base.B2i32(aT < b8)
	aU = aT
	o = b7
	goto o
p:
	if ae != 0 {
		af = -1
		aV = af
		aW = af
		aX = af
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4696837146684686336
	ac = o
	goto d
s:
	a1 = g * 12
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = a1 + cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+5)))
	ag = base.B2i32(cc == 0)
	L = a1
	x = a2
	goto t
u:
	if ag != 0 {
		u = L
		v = J
		j = h
		k = i
		l = n
		w = K
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(x)))
	if ce != 0 {
		u = L
		v = J
		j = h
		k = i
		l = n
		w = K
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if a3 <= ah {
		goto N
	}
	a8 = ah
	a9 = ai
O:
	cf = *(*int32)(unsafe.Add(a, uint32(a9)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(cf+a8*48)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	A = ba
	N = bb
	O = base.B2i32(bb == 0)
	B = 27714541
	goto v
N:
	a4 = ah
	a5 = ai
	a6 = a3
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = a4 - a6
	ak = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if a7 <= aj {
		a4 = aj
		a5 = ak
		a6 = a7
		goto P
	}
	a8 = aj
	a9 = ak
	goto O
w:
	if O != 0 {
		aA = N
		aB = O
		t = B
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	P = base.B2i32(ci != 177)
	p = ch
	goto x
y:
	bc = cj
	goto z
A:
	ck = m.G1
	bd = 0
	if base.B2i32(ck == bd)|base.B2i32(ad == bd) != 0 {
		goto Q
	}
	al = A
R:
	cn = m.G1
	if cn == 0 {
		aa = al
		goto E
	}
	Q = al
	goto B
Q:
	m.StepsLeft = b - 1
	cl = Fn2548(m, p, A)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		bF = A
		bG = 0
		goto g
	}
	al = cl
	goto R
C:
	am = 0
	cp = m.G1
	if cp == 2 {
		goto S
	}
	C = p
	q = Q
	be = am
	an = am
T:
	cy = m.G1
	if cy == 2 {
		goto U
	}
	S = am
V:
	cF = m.G1
	if cF == 0 {
		goto W
	}
	T = be
X:
	cH = m.G1
	if cH == 0 {
		goto Y
	}
	ap = q
	E = T
	V = an
Z:
	cK = m.G1
	bi = 0
	if base.B2i32(cK == bi)|base.B2i32(S == bi) != 0 {
		goto aa
	}
	F = ap
ab:
	cN = m.G1
	if cN == 0 {
		goto ac
	}
	G = F
	bj = E
	bk = V
ad:
	cO = m.G1
	if cO == 0 {
		goto ae
	}
	ar = G
	X = bj
	as = bk
af:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(S == 1) != 0 {
		goto ag
	}
	Y = ar
ah:
	cU = m.G1
	if Y != 0 {
		goto ai
	}
	bp = 1
aj:
	if bp == 0 {
		at = Y
		goto h
	}
	r = Y
	y = X
	s = as
b:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(S == 2) != 0 {
		goto ak
	}
	bq = r
al:
	at = bq
h:
	cY = m.G1
	if cY == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bs = 1
	c8 = m.G1
	if c8 == bs {
		bF = Q
		bG = bs
		goto g
	}
	bt = br
	goto D
S:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 16
	ct = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	cv = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(R)+4))
	C = cu
	q = cx
	be = cv
	an = cw
	goto T
e:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = ax
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = C
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aw
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	br = 0
	goto i
U:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	S = cE
	goto V
W:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	T = base.B2i32(cG&4 == 0)
	goto X
Y:
	if T != 0 {
		G = q
		bj = T
		bk = an
		goto ad
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(D)+5)))
	if cI&2 != 0 {
		goto an
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bf = 0
	bg = base.B2i32(U == bf)
	if bg == bf {
		goto ao
	}
	bh = bg
ap:
	ap = bh
	E = D
	V = U
	goto Z
an:
	r = q
	y = D
	s = D
	goto b
ao:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(U)+5)))
	ao = cJ & 2
	if ao != 0 {
		r = ao
		y = D
		s = U
		goto b
	}
	bh = ao
	goto ap
aa:
	m.StepsLeft = b - 1
	cL = Fn2550(m, C, E)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		au = ap
		av = E
		aw = V
		ax = 0
		goto e
	}
	F = cL
	goto ab
ac:
	if F == 0 {
		r = F
		y = E
		s = V
		goto b
	}
	at = F
	goto h
ae:
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(H)+5)))
	if cP&2 != 0 {
		goto aq
	}
	W = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bl = 0
	bm = base.B2i32(W == bl)
	if bm == bl {
		goto ar
	}
	bn = bm
as:
	ar = bn
	X = H
	as = W
	goto af
aq:
	r = G
	y = H
	s = H
	goto b
ar:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+5)))
	aq = cQ & 2
	if aq != 0 {
		r = aq
		y = H
		s = W
		goto b
	}
	bn = aq
	goto as
ag:
	m.StepsLeft = b - 1
	cS = Fn2550(m, C, X)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cT = m.G1
	if cT == bo {
		au = ar
		av = X
		aw = as
		ax = bo
		goto e
	}
	Y = cS
	goto ah
ai:
	bp = cU
	goto aj
ak:
	m.StepsLeft = b - 1
	cW = Fn2550(m, C, s)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		au = r
		av = y
		aw = s
		ax = 2
		goto e
	}
	bq = cW
	goto al
am:
	br = at
	goto i
F:
	ay = base.B2i32(aa == 0)
	if aa == 0 {
		aA = ay
		aB = p
		t = B
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if az == 0 {
		u = ay
		v = p
		j = h
		k = i
		l = n
		w = az
		goto a
	}
	bu = ay
	bv = az
	goto G
H:
	ab = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[45]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ab+t))))
	if aC == aD {
		goto au
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[27]))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[27]))))
	dd = base.B2i32(aG != bA)
	if aG != bA {
		u = dd
		v = aG
		j = h
		k = i
		l = n
		w = t
		goto a
	}
av:
	ab = ab + 1
	goto at
au:
	if aC != 0 {
		goto av
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if z == 2 {
		goto aw
	}
	aE = n
ax:
	bw = *(*int32)(unsafe.Add(a, uint32(I)+36))
	db = base.B2i32(bw == 0)
	if bw == 0 {
		u = db
		v = aD
		j = h
		k = i
		l = aE
		w = t
		goto a
	}
	if z == 32 {
		goto ay
	}
	bx = i
az:
	dc = base.B2i32(z == 4)
	if z == 4 {
		goto aA
	}
	by = bx
aB:
	if z == 8 {
		goto aC
	}
	aF = h
aD:
	if z == 16 {
		goto aE
	}
	bz = aF
aF:
	u = aF
	v = dc
	j = bz
	k = by
	l = aE
	w = t
	goto a
aw:
	aE = g
	goto ax
ay:
	bx = g
	goto az
aA:
	by = g
	goto aB
aC:
	aF = g
	goto aD
aE:
	bz = g
	goto aF
I:
	aH = g + 1
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	df = base.B2i32(aH < bB)
	if aH < bB {
		aY = df
		aZ = u
		J = v
		g = aH
		h = j
		i = k
		n = l
		a0 = x
		K = w
		goto r
	}
	goto J
K:
	if 0 <= l {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4696837146684686336
	if k < 0 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4692333547057315840
	di = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(di+k<<3))) = 1
	aI = o | 512
	bH = float64(250000)
	bC = 2
aI:
	if j < 0 {
		ac = aI
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bH
	dj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(dj+j<<3))) = bC
	bD = aI | 1024
	goto L
aG:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4636737291354636288
	dh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(dh+l<<3))) = 1
	ac = o | 256
	goto d
aH:
	aI = o
	bH = float64(500000)
	bC = 1
	goto aI
M:
	dl = *(*int32)(unsafe.Add(a, uint32(I)+36))
	if dl == 0 {
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dm != 1 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dn != 0 {
		goto c
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+4)))
	if do != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	m.StepsLeft = b
	return 0
}
func Fn4919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bt, bu, bv, bw, bx, h, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, c, e, f, S, al, am, A, an, T, aP, w, bJ, bK, bL int32
	var bM, bN, bO, bP, i, bQ, B, bR, U, V, D, bS, aQ, bT, aR, bU int32
	var bV, bW, aS, W, bX, aT, aU, ao, E, k, bY, X, ap, aq, bZ, aV int32
	var b0, b1, aW, b2, aX, b3, F, d, Y, b4, ar, as, b5, b6, at, b7 int32
	var x, b8, au, b9, ca, cb, cc, cd, av, ce, cf, cg, g, aY, aZ, ch int32
	var ci, cj, ck, cl, cm, cn, G, co, cp, a0, aw, H, cq, cr, a1, a2 int32
	var a3, Z, cs, a4, ct, cu, ax, cv, C, a5, cw, a6, cx, y, I, cy int32
	var cz, a7, cA, aa, cB, ay, ab, cC, cD, cE, a8, az, a9, cF, aA, ba int32
	var cG, cH, aB, cI, cJ, cK, ac, ad, ae, cL, cM, cN, cO, cP, cQ, aC int32
	var cR, cS, cT, bb, cU, aD, cV, J, cW, v, cX, aE, cY, cZ, c0, c1 int32
	var c2, af, c3, c4, c5, c6, z, ag, bc, aF, c7, c8, c9, da, db, dc int32
	var dd, aG, de, df, ah, dg, bd, dh, di, u, dj, aH, dk, dl, be, dm int32
	var dn, bf, do, bg, bh, bi, dp, dq, dr, ds, dt, du, ai, dv, dw, dx int32
	var aI, dy, l, dz, dA, dB, dC, bj, bk, dD, bl, bm, aj, K, dE, bn int32
	var ak, dF, dG, dH, dI, L, N, O, P, Q, dJ, dK, dL, aJ, aK, aL int32
	var aM, aN, dM, dN, dO, bo, bp, bq, br, bs, dP, dQ, aO, dR, dS, dT int32
	var n, o, p, q, r, s, t, dU, dV, dW, dX, dY, dZ, j, d0, d1 int32
	var d2 int32
	R = 0
	bt = m.G1
	if bt == 2 {
		goto l
	}
	c = l0
	e = l1
	f = l2
	S = l3
	al = l4
	am = l5
	A = l6
	an = l7
	T = R
	aP = R
	w = R
m:
	bJ = m.G1
	if bJ == 2 {
		goto n
	}
	i = R
o:
	bQ = m.G1
	if bQ != 0 {
		goto p
	}
	B = base.B2i32(c == 0)
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	V = T
	D = B
s:
	bS = m.G1
	if D != 0 {
		goto t
	}
	aQ = 1
u:
	if aQ != 0 {
		goto v
	}
	W = V
w:
	bX = m.G1
	if bX == 0 {
		goto x
	}
	ao = W
	E = D
	k = w
y:
	bY = m.G1
	if bY == 0 {
		goto z
	}
	aq = ao
A:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
C:
	b1 = m.G1
	if b1 == 0 {
		goto D
	}
	aW = aq
E:
	b2 = m.G1
	if b2 == 0 {
		goto F
	}
	d = aW
	Y = E
G:
	b4 = m.G1
	if b4 == 0 {
		goto H
	}
	as = Y
I:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
K:
	at = as
i:
	b7 = m.G1
	if b7 != 0 {
		goto L
	}
	x = d + 4
M:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	aD = e
O:
	cV = m.G1
	if cV == 0 {
		goto P
	}
	J = aD
Q:
	cW = m.G1
	if cW == 0 {
		goto R
	}
	v = f
S:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(i == 4) != 0 {
		goto T
	}
	l = J
U:
	dz = m.G1
	if dz == 0 {
		goto V
	}
W:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(i == 5) != 0 {
		goto X
	}
Y:
	dC = m.G1
	if dC == 0 {
		aj = l
		K = v
		goto c
	}
	bj = l
	bk = v
Z:
	dD = m.G1
	if dD == 0 {
		goto aa
	}
	bm = bj
ab:
	aj = bm
	K = bk
c:
	dE = m.G1
	if dE == 0 {
		goto ac
	}
	ak = aj
ad:
	dF = m.G1
	if dF == 0 {
		goto ae
	}
af:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
d:
	dI = m.G1
	if dI == 0 {
		goto ah
	}
	L = ak
	N = K
	O = d
	P = x
	Q = k
e:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(i == 7) != 0 {
		goto ai
	}
aj:
	dL = m.G1
	if dL == 0 {
		goto ak
	}
	aJ = L
	aK = N
	aL = O
	aM = P
	aN = Q
al:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(i == 8) != 0 {
		goto am
	}
an:
	dO = m.G1
	if dO == 0 {
		goto ao
	}
	bo = aJ
	bp = aK
	bq = aL
	br = aM
	bs = aN
ap:
	dP = m.G1
	if dP == 0 {
		goto aq
	}
	aO = c
ar:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(i == 9) != 0 {
		goto as
	}
at:
	dT = m.G1
	if dT == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 44
	bx = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+40))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = by
	e = bI
	f = bz
	S = bA
	al = bB
	am = bC
	A = bD
	an = bE
	T = bF
	aP = bG
	w = bH
	goto m
a:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = t
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = s
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 44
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
	i = bP
	goto o
p:
	B = aP
	goto q
r:
	if B != 0 {
		L = e
		N = f
		O = T
		P = B
		Q = w
		goto e
	}
	if c&3 != 0 {
		L = e
		N = f
		O = T
		P = B
		Q = w
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&2048 != 0 {
		L = e
		N = f
		O = U
		P = B
		Q = w
		goto e
	}
	V = U
	D = base.B2i32(U&16415 != 16389)
	goto s
t:
	aQ = bS
	goto u
v:
	bT = m.G1
	aR = 0
	if base.B2i32(bT == aR)|base.B2i32(i == aR) != 0 {
		goto av
	}
aw:
	bV = m.G1
	if bV != 0 {
		goto ax
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = bW
ay:
	W = aS
	goto w
av:
	m.StepsLeft = b - 1
	Fn9582(m, c)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		n = c
		o = e
		p = f
		q = V
		r = D
		s = w
		t = 0
		goto a
	}
	goto aw
ax:
	aS = V
	goto ay
x:
	if W&31 != 12 {
		aJ = e
		aK = f
		aL = W
		aM = D
		aN = w
		goto al
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aU = aT & -2
	ao = aU
	E = aU
	k = aT
	goto y
z:
	X = ao
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 27751536 {
		aW = X
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if ap != 0 {
		X = ap
		goto az
	}
	aq = ap
	goto A
B:
	m.StepsLeft = b - 1
	Fn5123(m, E, 27751536)
	a = m.M
	b = m.StepsLeft
	aV = 1
	b0 = m.G1
	if b0 == aV {
		n = c
		o = e
		p = f
		q = aq
		r = E
		s = k
		t = aV
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aX = c + 20
	if k&1 == 0 {
		goto aA
	}
	F = aX
aB:
	if F == 0 {
		bo = e
		bp = f
		bq = F
		br = E
		bs = k
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	d = F
	Y = base.B2i32(e == 0)
	goto G
aA:
	b3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	F = b3
	goto aB
H:
	if Y != 0 {
		at = Y
		goto i
	}
	ar = e & 3
	if ar != 0 {
		at = ar
		goto i
	}
	as = ar
	goto I
J:
	m.StepsLeft = b - 1
	Fn5653(m, c, e)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		n = c
		o = e
		p = f
		q = d
		r = as
		s = k
		t = 2
		goto a
	}
	goto K
L:
	x = at
	goto M
N:
	au = 0
	b9 = m.G1
	if b9 == 2 {
		goto aC
	}
	g = f
	aY = au
	aZ = au
aD:
	ch = m.G1
	if ch == 2 {
		goto aE
	}
	G = au
aF:
	co = m.G1
	if co == 0 {
		goto aG
	}
	aw = aY
	H = aZ
aH:
	cq = m.G1
	if cq|aw == 0 {
		goto aI
	}
	Z = aw
aJ:
	cs = m.G1
	a4 = 0
	if base.B2i32(cs == a4)|base.B2i32(G == a4) != 0 {
		goto aK
	}
	ax = g
aL:
	cv = m.G1
	if cv == 0 {
		az = ax
		a9 = Z
		goto aM
	}
	C = ax
	a5 = Z
aN:
	cw = m.G1
	if cw == 0 {
		goto aO
	}
	y = C
	I = a5
f:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(G == 1) != 0 {
		goto aP
	}
	aa = I
aQ:
	cB = m.G1
	if base.B2i32(cB == 0)&base.B2i32(aa == 2) != 0 {
		aA = y
		ba = aa
		goto aR
	}
	ay = y
	ab = aa
aS:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(G == 2) != 0 {
		goto aT
	}
	a8 = ay
aU:
	az = a8
	a9 = ab
aM:
	cF = m.G1
	if cF == 0 {
		goto aV
	}
	aA = az
	ba = a9
aR:
	cG = m.G1
	if cG == 0 {
		goto aW
	}
	aB = aA
aX:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(G == 3) != 0 {
		goto aY
	}
aZ:
	cK = m.G1
	if cK == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cU = m.G1
	if cU == 1 {
		n = c
		o = e
		p = f
		q = d
		r = x
		s = k
		t = 3
		goto a
	}
	aD = bb
	goto O
aC:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 12
	cd = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(av)))
	cf = *(*int32)(unsafe.Add(a, uint32(av)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(av)+4))
	g = ce
	aY = cg
	aZ = cf
	goto aD
b:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ae
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ac
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = H
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	bb = 0
	goto j
aE:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	G = cn
	goto aF
aG:
	cp = m.G0
	a0 = cp - 16
	m.G0 = a0
	aw = base.B2i32(g&255 == 14)
	H = a0
	goto aH
aI:
	cr = base.B2i32(g == 0)
	if g == 0 {
		y = g
		I = cr
		goto f
	}
	a1 = g & 3
	if a1 != 0 {
		y = g
		I = a1
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = base.B2i32(a2&31 != 20)
	if a2&31 != 20 {
		C = g
		a5 = a3
		goto aN
	}
	Z = a3
	goto aJ
aK:
	m.StepsLeft = b - 1
	ct = Fn10001(m, g)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		ac = g
		ad = Z
		ae = 0
		goto b
	}
	ax = ct
	goto aL
aO:
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	cx = base.B2i32(a6&31 != 5)
	if a6&31 != 5 {
		y = C
		I = cx
		goto f
	}
	ay = C
	ab = C
	goto aS
aP:
	m.StepsLeft = b - 1
	cz = Fn7686(m, y, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cA = m.G1
	if cA == a7 {
		ac = y
		ad = I
		ae = a7
		goto b
	}
	aa = cz
	goto aQ
aT:
	m.StepsLeft = b - 1
	cD = Fn10013(m, ab)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		ac = ay
		ad = ab
		ae = 2
		goto b
	}
	a8 = cD
	goto aU
aV:
	m.G0 = H + 16
	bb = az
	goto j
aW:
	*(*int32)(unsafe.Add(a, uint32(H))) = aA
	cH = *(*int32)(unsafe.Add(a, _consts[46]))
	aB = cH
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5083(m, aB, 25250947, H)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		ac = aB
		ad = ba
		ae = 3
		goto b
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	J = base.B2i32(S == 0)
	goto Q
R:
	if J != 0 {
		bj = J
		bk = f
		goto Z
	}
	v = d + 8
	goto S
T:
	aE = 0
	cY = m.G1
	if cY == 2 {
		goto a1
	}
	z = S
	ag = al
	bc = aE
	aF = aE
a2:
	c7 = m.G1
	if c7 == 2 {
		goto a3
	}
	aG = aE
a4:
	de = m.G1
	if de == 0 {
		goto a5
	}
	ah = bc
a6:
	dg = m.G1
	bd = 0
	if base.B2i32(dg == bd)|base.B2i32(aG == bd) != 0 {
		goto a7
	}
	u = ah
a8:
	dj = m.G1
	if dj != 0 {
		goto a9
	}
	aH = base.B2i32(z <= 0)
ba:
	dk = m.G1
	if dk == 0 {
		goto bb
	}
bc:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(aG == 1) != 0 {
		goto bd
	}
be:
	dn = m.G1
	if dn == 0 {
		goto bf
	}
g:
	do = m.G1
	if do == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dy = m.G1
	if dy == 1 {
		n = c
		o = J
		p = v
		q = d
		r = x
		s = k
		t = 4
		goto a
	}
	l = aI
	goto U
a1:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 16
	c2 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(af)))
	c4 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	z = c3
	ag = c6
	bc = c4
	aF = c5
	goto a2
k:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bi
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = z
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bh
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 16
	aI = 0
	goto h
a3:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aG = dd
	goto a4
a5:
	df = *(*int32)(unsafe.Add(a, _consts[47]))
	ah = df
	goto a6
a7:
	m.StepsLeft = b - 1
	dh = Fn4011(m, ah, z)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		bg = ah
		bh = aF
		bi = 0
		goto k
	}
	u = dh
	goto a8
a9:
	aH = aF
	goto ba
bb:
	if aH != 0 {
		goto g
	}
	if ag == 0 {
		goto g
	}
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn4015(m, u, 0, z, ag, u)
	a = m.M
	b = m.StepsLeft
	be = 1
	dm = m.G1
	if dm == be {
		bg = u
		bh = aH
		bi = be
		goto k
	}
	goto be
bf:
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if bf&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(u+12))) = z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bf&-4161537 | z<<15
	aI = u
	goto h
bg:
	aI = u
	goto h
V:
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	if l == 0 {
		aj = l
		K = v
		goto c
	}
	if l&3 != 0 {
		aj = l
		K = v
		goto c
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn5653(m, c, l)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		n = c
		o = l
		p = v
		q = d
		r = x
		s = k
		t = 5
		goto a
	}
	goto Y
aa:
	bl = d + 8
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = bl
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = A
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(d+28))) = bn
	*(*int64)(unsafe.Add(a, uint32(d+20))) = 42949672970
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 8589934592
	ak = base.B2i32(A == bn)
	goto ad
ae:
	if ak != 0 {
		goto d
	}
	if A&3 != 0 {
		goto d
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5653(m, c, A)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		n = c
		o = ak
		p = K
		q = d
		r = x
		s = k
		t = 6
		goto a
	}
	goto d
ah:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = an
	*(*int32)(unsafe.Add(a, uint32(d+40))) = am
	*(*int32)(unsafe.Add(a, uint32(d+36))) = 0
	m.StepsLeft = b
	return c
ai:
	m.StepsLeft = b - 1
	Fn5227(m, c)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		n = c
		o = L
		p = N
		q = O
		r = P
		s = Q
		t = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn5124(m, c, 25212937)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		n = c
		o = aJ
		p = aK
		q = aL
		r = aM
		s = aN
		t = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	dQ = *(*int32)(unsafe.Add(a, _consts[48]))
	aO = dQ
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5083(m, aO, 25212925, 0)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		n = aO
		o = bo
		p = bp
		q = bq
		r = br
		s = bs
		t = 9
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5381(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ch, ci, cj, ck, cl, u, cm, cn, co, cp, cq, cr, cs, ct, e int32
	var a8, N, as, a9, O, P, y, cu, cv, cw, cx, cy, cz, cA, i, cB int32
	var ba, bb, at, d, cC, bc, Q, cD, cE, cF, cG, cH, R, cI, cJ, cK int32
	var cL, v, A, E, bd, cM, cN, cO, cP, cQ, cR, cS, au, cT, B, cU int32
	var cV, be, bf, bg, S, T, cW, av, bh, cX, bi, cY, cZ, c0, bj, c1 int32
	var bk, U, V, c2, c3, aw, c4, bl, c5, c6, bm, bn, bo, bp, c7, c8 int32
	var c9, da, db, dc, W, dd, de, df, bq, dg, g, dh, di, X, dj, dk int32
	var br, ax, bs, dl, bt, ay, az, aA, aB, f, c, F, dm, dn, aC, Y int32
	var do, bu, dp, dq, bv, dr, ds, bw, bx, by, dt, G, C, D, du, Z int32
	var dv, aD, H, dw, aE, bz, dx, dy, aF, bA, dz, dA, aG, bB, dB, dC int32
	var bC, aa, dD, aH, aI, ab, aJ, dE, dF, dG, aK, aL, dH, ac, dI, dJ int32
	var dK, h, I, J, j, dL, bD, bE, dM, aM, bF, dN, bG, dO, dP, bH int32
	var bI, bJ, ad, ae, af, ag, dQ, bK, dR, dS, dT, dU, dV, dW, dX, dY int32
	var aN, dZ, d0, d1, d2, d3, d4, d5, bL, d6, d7, ah, d8, bM, d9, ea int32
	var bN, eb, ec, ed, ee, ef, eg, bO, eh, ei, ej, ek, el, bP, em, aO int32
	var en, bQ, z, eo, ep, bR, aP, bS, eq, K, bT, w, L, bU, er, es int32
	var ai, aj, ak, al, et, aQ, aR, eu, ev, am, ew, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, ex, aS, aT, aU, aV, aW, aX, aY, ey, ez, an, eA, eB int32
	var eC, aZ, b3, a0, ao, a1, a2, a3, eD, eE, ap, aq, eF, eG, eH, b4 int32
	var b5, b6, b7, b8, b9, ca, eI, eJ, a4, eK, eL, eM, eN, eO, eP, cb int32
	var eQ, eR, ar, a5, eS, eT, eU, eV, eW, eX, eY, a6, eZ, cc, e0, e1 int32
	var a7, e2, cd, e3, e4, ce, cf, e5, e6, e7, e8, e9, fa, cg, fb, fc int32
	var fd, fe, ff, k, l, n, o, p, q, r, s, fg, fh, fi, fj, fk int32
	var fl, x, fm, fn, fo int32
	t = 0
	ch = m.G1
	if ch == 2 {
		goto k
	}
	e = l0
	a8 = t
	N = t
	as = t
	a9 = t
	O = t
	P = t
	y = t
l:
	cu = m.G1
	if cu == 2 {
		goto m
	}
	i = t
n:
	cB = m.G1
	if cB == 0 {
		goto o
	}
	at = a8
	d = a9
p:
	cC = m.G1
	bc = 0
	if base.B2i32(cC == bc)|base.B2i32(i == bc) != 0 {
		goto q
	}
	g = as
r:
	dh = m.G1
	if dh == 0 {
		goto s
	}
	X = at
t:
	dj = m.G1
	if dj == 0 {
		goto u
	}
	aB = X
	f = N
	c = O
	F = P
v:
	dm = m.G1
	if dm == 0 {
		goto w
	}
	Y = aB
x:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
z:
	dq = m.G1
	if dq == 0 {
		h = e
		I = Y
		J = f
		j = g
		goto b
	}
	bv = Y
A:
	dr = m.G1
	if dr == 0 {
		goto B
	}
	G = bv
	C = f
	D = g
C:
	du = m.G1
	if du == 0 {
		goto D
	}
	ab = e
	aJ = D
E:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
G:
	dG = m.G1
	if dG == 0 {
		goto H
	}
	aK = ab
	aL = aJ
I:
	dH = m.G1
	if dH == 0 {
		goto J
	}
	ac = aK
K:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(i == 3) != 0 {
		goto L
	}
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	h = ac
	I = G
	J = C
	j = aL
b:
	dL = m.G1
	if dL == 0 {
		goto O
	}
	ad = I
	ae = J
	af = F
	ag = y
P:
	dQ = m.G1
	if ad != 0 {
		goto Q
	}
	bK = 1
R:
	if bK != 0 {
		goto S
	}
	z = ae
T:
	eo = m.G1
	if eo == 0 {
		goto U
	}
	ai = ad
	aj = j
	ak = af
	al = ag
V:
	et = m.G1
	if et == 0 {
		goto W
	}
	aR = ai
X:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(i == 5) != 0 {
		goto Y
	}
Z:
	am = aR
d:
	ew = m.G1
	if z != 0 {
		goto aa
	}
	bV = 1
ab:
	if bV == 0 {
		b4 = h
		b5 = am
		b6 = z
		b7 = aj
		b8 = c
		b9 = ak
		ca = al
		goto ac
	}
	bW = h
	bX = am
	bY = z
	bZ = aj
	b0 = c
	b1 = ak
	b2 = al
ad:
	ex = m.G1
	if ex == 0 {
		goto ae
	}
	aS = bW
	aT = bX
	aU = bY
	aV = bZ
	aW = b0
	aX = b1
	aY = b2
af:
	ey = m.G1
	if ey == 0 {
		goto ag
	}
	an = aS
ah:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(i == 6) != 0 {
		goto ai
	}
aj:
	eC = m.G1
	if eC == 0 {
		goto ak
	}
	aZ = an
	b3 = aT
	a0 = aU
	ao = aV
	a1 = aW
	a2 = aX
	a3 = aY
al:
	eD = m.G1
	if eD == 0 {
		goto am
	}
	ap = aZ
	aq = b3
an:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(i == 7) != 0 {
		goto ao
	}
ap:
	eH = m.G1
	if eH == 0 {
		goto aq
	}
	b4 = ap
	b5 = aq
	b6 = a0
	b7 = ao
	b8 = a1
	b9 = a2
	ca = a3
ac:
	eI = m.G1
	if eI == 0 {
		goto ar
	}
	a4 = b4
as:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(i == 8) != 0 {
		goto at
	}
au:
	ff = m.G1
	if ff == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 32
	cl = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	cn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	co = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = cm
	a8 = ct
	N = cn
	as = cs
	a9 = co
	O = cp
	P = cq
	y = cr
	goto l
a:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = s
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = r
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 32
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
	i = cA
	goto n
o:
	ba = m.G0
	bb = ba + -64
	m.G0 = bb
	at = ba
	d = bb
	goto p
q:
	Q = 0
	cD = m.G1
	if cD == 2 {
		goto aw
	}
	v = e
	A = 27753360
	E = Q
	bd = Q
ax:
	cM = m.G1
	if cM == 2 {
		goto ay
	}
	au = Q
az:
	cT = m.G1
	if cT != 0 {
		goto aA
	}
	B = base.B2i32(v == 0)
aB:
	cU = m.G1
	if cU == 0 {
		goto aC
	}
	bg = Q
	S = E
	T = B
aD:
	cW = m.G1
	if cW == 0 {
		goto aE
	}
aF:
	cX = m.G1
	bi = 0
	if base.B2i32(cX == bi)|base.B2i32(au == bi) != 0 {
		goto aG
	}
aH:
	cZ = m.G1
	if cZ == 0 {
		goto aI
	}
aJ:
	c0 = m.G1
	if c0 == 0 {
		goto aK
	}
	U = S
	V = T
c:
	c2 = m.G1
	if c2 == 0 {
		goto aL
	}
	aw = A
aM:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(au == 1) != 0 {
		goto aN
	}
aO:
	c6 = m.G1
	if c6 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dg = m.G1
	if dg == 1 {
		k = e
		l = at
		n = N
		o = as
		p = O
		q = P
		r = y
		s = 0
		goto a
	}
	g = bq
	goto r
aw:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	cJ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	v = cI
	A = cJ
	E = cL
	bd = cK
	goto ax
f:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = bp
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(W))) = v
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bn
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	bq = 0
	goto e
ay:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	au = cS
	goto az
aA:
	B = bd
	goto aB
aC:
	if B != 0 {
		U = E
		V = B
		goto c
	}
	if v&3 != 0 {
		U = E
		V = B
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	if cV&31 != 12 {
		U = E
		V = B
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bf = be & -2
	bg = bf
	S = be
	T = bf
	goto aD
aE:
	av = bg
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == av {
		goto aJ
	}
	bh = *(*int32)(unsafe.Add(a, uint32(av+52)))
	if bh != 0 {
		av = bh
		goto aQ
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5123(m, T, A)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		bm = A
		bn = S
		bo = T
		bp = 0
		goto f
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	bj = v + 20
	if S&1 != 0 {
		goto aR
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = c1
aS:
	bq = bk
	goto e
aR:
	bk = bj
	goto aS
aL:
	c3 = *(*int32)(unsafe.Add(a, uint32(A)))
	aw = c3
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5124(m, v, aw)
	a = m.M
	b = m.StepsLeft
	bl = 1
	c5 = m.G1
	if c5 == bl {
		bm = aw
		bn = U
		bo = V
		bp = bl
		goto f
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	X = base.B2i32(di == 0)
	goto t
u:
	if X != 0 {
		bW = e
		bX = X
		bY = N
		bZ = g
		b0 = O
		b1 = P
		b2 = y
		goto ad
	}
	dk = m.G0
	br = 16
	ax = dk - br
	m.G0 = ax
	m.StepsLeft = b - 1
	bs = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bs
	dl = *(*int32)(unsafe.Add(a, uint32(bs+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(dl+8)))
	m.G0 = ax + br
	ay = g + 8
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az != 0 {
		goto aT
	}
	aA = bt
aU:
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA
	aB = ay
	f = bt
	c = az
	F = aA
	goto v
aT:
	aA = az
	goto aU
w:
	if c != 0 {
		bv = aB
		goto A
	}
	dn = base.B2i32(f == 0)
	if f == 0 {
		h = e
		I = dn
		J = f
		j = g
		goto b
	}
	aC = f & 3
	if aC != 0 {
		h = e
		I = aC
		J = f
		j = g
		goto b
	}
	Y = aC
	goto x
y:
	m.StepsLeft = b - 1
	Fn5653(m, e, f)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dp = m.G1
	if dp == bu {
		k = e
		l = Y
		n = f
		o = g
		p = c
		q = F
		r = y
		s = bu
		goto a
	}
	goto z
B:
	ds = base.B2i32(f == c)
	if f == c {
		h = e
		I = ds
		J = f
		j = g
		goto b
	}
	bw = g + 16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = 0
	*(*int32)(unsafe.Add(a, uint32(bw))) = by
	dt = *(*int32)(unsafe.Add(a, _consts[14]))
	G = base.B2i32(bx == by)
	C = dt
	D = bx
	goto C
D:
	if G != 0 {
		aK = e
		aL = D
		goto I
	}
	Z = 0
	dv = m.G0
	aD = dv - 16
	if 174 < uint32(D) {
		goto aV
	}
	H = D
aW:
	if H == 0 {
		aH = Z
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(dw) <= uint32(H) {
		aH = Z
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aE
	bz = aE + 20
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aE+16))))
	if dx&1 == 0 {
		goto aX
	}
	aF = bz
aY:
	bA = int32(uint32(H) >> 9)
	dz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(dz) <= uint32(bA) {
		aa = Z
		goto h
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(dA+bA<<2)))
	if aG == 0 {
		aa = Z
		goto h
	}
	bB = aG + 20
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aG+16))))
	if dB&1 == 0 {
		goto aZ
	}
	bC = bB
a0:
	aa = bC + H&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aD + 12
	if aa == 0 {
		goto a1
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	aH = dD
g:
	aI = aH
a2:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e
	ab = d + 48
	aJ = aI
	goto E
aV:
	H = int32(uint32(D) >> 4)
	goto aW
aX:
	dy = *(*int32)(unsafe.Add(a, uint32(bz)))
	aF = dy
	goto aY
aZ:
	dC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = dC
	goto a0
a1:
	aI = 0
	goto a2
F:
	m.StepsLeft = b - 1
	Fn5083(m, C, 25386134, ab)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		k = ab
		l = G
		n = C
		o = aJ
		p = c
		q = F
		r = y
		s = 2
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aK
	ac = d + 32
	goto K
L:
	m.StepsLeft = b - 1
	Fn5083(m, C, 25385986, ac)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		k = ac
		l = G
		n = C
		o = aL
		p = c
		q = F
		r = y
		s = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bD = 16
	bE = j + bD
	dM = m.G0
	aM = dM - bD
	m.G0 = aM
	m.StepsLeft = b - 1
	bF = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bF
	dN = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	m.StepsLeft = b - 1
	bG = Fn10870(m, dN)
	a = m.M
	b = m.StepsLeft
	if bG != 0 {
		goto a3
	}
	bH = 0
a4:
	m.G0 = aM + 16
	*(*int32)(unsafe.Add(a, uint32(bE))) = bH
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = base.B2i32(bJ == bI)
	ae = bI
	af = bJ
	ag = bE
	goto P
a3:
	dO = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+32)))
	bH = dP
	goto a4
Q:
	bK = dQ
	goto R
S:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(i == 4) != 0 {
		goto a5
	}
	aO = ae
a6:
	en = m.G1
	if en != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	bQ = int32(uint32(aO) >> 31)
a8:
	z = bQ
	goto T
a5:
	dS = m.G1
	if dS == 2 {
		goto a9
	}
	aN = af
ba:
	dZ = m.G1
	if dZ == 2 {
		goto bb
	}
	bL = 0
bc:
	d6 = m.G1
	if d6 == 0 {
		goto bd
	}
	ah = aN
be:
	d8 = m.G1
	bM = 0
	if base.B2i32(d8 == bM)|base.B2i32(bL == bM) != 0 {
		goto bf
	}
	bN = ah
bg:
	eb = m.G1
	if eb == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	em = m.G1
	if em == 1 {
		k = h
		l = ad
		n = ae
		o = j
		p = c
		q = af
		r = ag
		s = 4
		goto a
	}
	aO = bP
	goto a6
a9:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aN = dY
	goto ba
bi:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bO = 4
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + bO
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ah
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bO
	bP = 0
	goto i
bb:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bL = d5
	goto bc
bd:
	m.StepsLeft = b - 1
	d7 = Fn12475(m, aN)
	a = m.M
	b = m.StepsLeft
	ah = d7
	goto be
bf:
	m.StepsLeft = b - 1
	d9 = Fn12510(m, ah)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto bi
	}
	bN = d9
	goto bg
bh:
	bP = bN
	goto i
a7:
	bQ = aO
	goto a8
U:
	ep = m.G0
	bR = 16
	aP = ep - bR
	m.G0 = aP
	m.StepsLeft = b - 1
	bS = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bS
	eq = *(*int32)(unsafe.Add(a, uint32(bS+28)))
	K = *(*int32)(unsafe.Add(a, uint32(eq+8)))
	m.G0 = aP + bR
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	bT = j + 8
	w = *(*int32)(unsafe.Add(a, uint32(bT)))
	L = base.B2i32(K == w)
	if K == w {
		goto bj
	}
	bU = w
bk:
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	er = base.B2i32(w == 0)
	if w == 0 {
		aS = h
		aT = er
		aU = z
		aV = w
		aW = c
		aX = K
		aY = L
		goto af
	}
	es = base.B2i32(L == 0)
	if L == 0 {
		aZ = h
		b3 = es
		a0 = z
		ao = w
		a1 = c
		a2 = K
		a3 = L
		goto al
	}
	ai = base.B2i32(c == 0)
	aj = w
	ak = K
	al = L
	goto V
bj:
	bU = c
	goto bk
W:
	if ai != 0 {
		am = ai
		goto d
	}
	aQ = c & 3
	if aQ != 0 {
		am = aQ
		goto d
	}
	aR = aQ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5653(m, h, c)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		k = h
		l = aR
		n = z
		o = aj
		p = c
		q = ak
		r = al
		s = 5
		goto a
	}
	goto Z
aa:
	bV = ew
	goto ab
ae:
	m.G0 = d - -64
	m.StepsLeft = b
	return 2
ag:
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	ez = *(*int32)(unsafe.Add(a, _consts[14]))
	an = ez
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5083(m, an, 25262584, d)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		k = an
		l = aT
		n = aU
		o = aV
		p = aW
		q = aX
		r = aY
		s = 6
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ao
	eE = *(*int32)(unsafe.Add(a, _consts[14]))
	ap = d + 16
	aq = eE
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5083(m, aq, 25386018, ap)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		k = ap
		l = aq
		n = a0
		o = ao
		p = a1
		q = a2
		r = a3
		s = 7
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	eJ = *(*int32)(unsafe.Add(a, _consts[5]))
	a4 = eJ
	goto as
at:
	eL = m.G1
	if eL == 2 {
		goto bl
	}
	ar = a4
	a5 = 25215072
bm:
	eS = m.G1
	if eS == 2 {
		goto bn
	}
	a6 = 0
bo:
	eZ = m.G1
	cc = 0
	if base.B2i32(eZ == cc)|base.B2i32(a6 == cc) != 0 {
		goto bp
	}
	a7 = ar
bq:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(a6 == 1) != 0 {
		goto br
	}
bs:
	e4 = m.G1
	if e4 == 0 {
		goto bt
	}
bu:
	fe = m.G1
	if fe == 1 {
		k = a4
		l = b5
		n = b6
		o = b7
		p = b8
		q = b9
		r = ca
		s = 8
		goto a
	}
	goto au
bl:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 8
	eP = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	eR = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	ar = eQ
	a5 = eR
	goto bm
j:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = cf
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ce
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = a5
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 8
	goto bu
bn:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	a6 = eY
	goto bo
bp:
	m.StepsLeft = b - 1
	e0 = Fn5209(m, ar, a5)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		ce = ar
		cf = 0
		goto j
	}
	a7 = e0
	goto bq
br:
	m.StepsLeft = b - 1
	Fn5257(m, a7)
	a = m.M
	b = m.StepsLeft
	cd = 1
	e3 = m.G1
	if e3 == cd {
		ce = a7
		cf = cd
		goto j
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bR, bS, bT, bU, bV, z, bW, bX, bY, bZ, b0, aU, aV, P, n, v int32
	var b1, b2, b3, b4, b5, b6, b7, e, b8, b9, am, c, Q, ca, aW, cb int32
	var cc, R, cd, ce, A, cf, aX, cg, ch, aY, ci, an, cj, B, ck, cl int32
	var ao, w, S, cm, cn, C, co, ap, cp, cq, cr, cs, ct, aq, cu, cv int32
	var cw, T, U, D, cx, cy, cz, cA, cB, cC, cD, o, cE, aZ, ar, cF int32
	var cG, V, cH, cI, a0, cJ, d, cK, cL, E, cM, a1, cN, cO, cP, a2 int32
	var x, cQ, cR, as, cS, a3, a4, W, cT, cU, cV, X, cW, F, at, cX int32
	var cY, cZ, G, c0, c1, au, c2, c3, c4, av, c5, a5, a6, a7, c6, c7 int32
	var c8, a8, Y, c9, p, q, r, s, da, db, dc, dd, de, df, aw, dg int32
	var dh, di, a9, dj, Z, dk, dl, dm, dn, l, aa, do, ax, dp, dq, dr int32
	var ds, dt, ab, du, dv, dw, dx, y, ac, ba, bb, dy, dz, dA, dB, dC int32
	var dD, dE, ay, dF, dG, bc, H, t, dH, dI, bd, dJ, dK, be, ad, dL int32
	var bf, dM, dN, az, aA, dO, bg, dP, dQ, bh, bi, bj, bk, dR, dS, dT int32
	var dU, dV, dW, ae, dX, dY, dZ, bl, d0, aB, d1, d2, u, af, d3, d4 int32
	var I, d5, bm, d6, bn, d7, d8, d9, ea, eb, bo, ec, ed, J, bp, ee int32
	var ef, eg, eh, ei, ej, ek, bq, el, em, aC, en, br, eo, ep, bs, eq int32
	var er, es, et, eu, ev, ew, bt, ex, ey, ez, bu, eA, aD, eB, f, eC int32
	var eD, eE, bv, eF, eG, eH, aE, bw, K, eI, bx, eJ, eK, eL, eM, eN int32
	var by, eO, eP, ag, bz, eQ, aF, eR, eS, eT, eU, eV, eW, eX, eY, bA int32
	var eZ, e0, aG, e1, bB, e2, e3, aH, e4, e5, e6, e7, e8, e9, bC, fa int32
	var fb, fc, bD, fd, ah, fe, bE, L, ff, fg, fh, aI, fi, bF, N, bG int32
	var fj, bH, bI, fk, fl, bJ, aJ, ai, fm, fn, fo, bK, bL, aK, bM, fp int32
	var aL, fq, aM, fr, aj, aN, fs, ft, fu, fv, fw, fx, aO, fy, fz, fA int32
	var ak, aP, aQ, fB, fC, fD, fE, fF, fG, fH, aR, fI, bN, fJ, fK, aS int32
	var fL, bO, fM, fN, bP, bQ, fO, fP, fQ, fR, fS, fT, aT, fU, fV, fW int32
	var fX, fY, al, fZ, g, h, i, j, k, f0, f1, f2, f3, f4, f5, O int32
	var f6, f7, f8 int32
	bR = m.G1
	if bR == 2 {
		goto o
	}
	aU = l0
	aV = l1
	P = l2
	n = l3
	v = l4
p:
	b1 = m.G1
	if b1 == 2 {
		goto q
	}
	e = 0
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	c = aU
	Q = aV
t:
	ca = m.G1
	aW = 0
	if base.B2i32(ca == aW)|base.B2i32(e == aW) != 0 {
		goto u
	}
	R = Q
v:
	cd = m.G1
	if cd == 0 {
		goto w
	}
	A = P
x:
	cf = m.G1
	if A != 0 {
		goto y
	}
	aX = 1
z:
	if aX != 0 {
		goto A
	}
	B = A
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	w = R
	S = B
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	C = S
F:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	Z = w
H:
	dk = m.G1
	if dk == 0 {
		goto I
	}
J:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	dn = m.G1
	if dn == 0 {
		goto M
	}
	l = Z
	aa = C
e:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
	aB = n
O:
	d1 = m.G1
	if d1 == 0 {
		goto P
	}
	u = aa
	af = aB
Q:
	d3 = m.G1
	if d3 == 0 {
		goto R
	}
	I = af
S:
	d5 = m.G1
	if I != 0 {
		goto T
	}
	bm = 1
U:
	if bm != 0 {
		goto V
	}
	f = u
W:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	eE = m.G1
	if eE == 0 {
		goto Z
	}
	K = I
aa:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	ah = f
ac:
	fe = m.G1
	if fe == 0 {
		goto ad
	}
	L = l
ae:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 8) != 0 {
		goto af
	}
	aI = ah
ag:
	fi = m.G1
	if fi == 0 {
		bL = L
		aK = aI
		bM = K
		goto ah
	}
	bF = L
	N = aI
	bG = K
ai:
	fj = m.G1
	if fj == 0 {
		goto aj
	}
	aJ = bF
	ai = bG
ak:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
	bK = N
am:
	bL = aJ
	aK = bK
	bM = ai
ah:
	fp = m.G1
	if fp == 0 {
		goto an
	}
	aL = bL
ao:
	fq = m.G1
	if fq == 0 {
		goto ap
	}
	aj = c
	aN = aK
aq:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(e == 10) != 0 {
		goto ar
	}
as:
	fY = m.G1
	if fY == 0 {
		goto at
	}
	al = aj
c:
	fZ = m.G1
	if fZ == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 20
	bV = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	bX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	aU = bW
	aV = bX
	P = bY
	n = bZ
	v = b0
	goto p
a:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = k
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(O))) = g
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = v
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 20
	m.StepsLeft = b
	return 0
q:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	e = b7
	goto r
s:
	b9 = m.G0
	am = b9 - 32
	m.G0 = am
	c = am
	Q = am + 24
	goto t
u:
	m.StepsLeft = b - 1
	cb = Fn5412(m, P, Q)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		g = c
		h = Q
		i = P
		j = n
		k = 0
		goto a
	}
	R = cb
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
	ce = *(*int32)(unsafe.Add(a, _consts[49]))
	A = ce
	goto x
y:
	aX = cf
	goto z
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 1) != 0 {
		goto av
	}
	an = A
aw:
	cj = m.G1
	if cj == 0 {
		goto ax
	}
ay:
	B = an
	goto B
av:
	m.StepsLeft = b - 1
	ch = Fn10011(m, 25189733, 7)
	a = m.M
	b = m.StepsLeft
	aY = 1
	ci = m.G1
	if ci == aY {
		g = c
		h = R
		i = A
		j = n
		k = aY
		goto a
	}
	an = ch
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[49])) = an
	goto ay
C:
	if B&1 != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	cl = Fn10019(m, B)
	a = m.M
	b = m.StepsLeft
	ao = cl
aA:
	w = base.B2i32(v == ao)
	S = ao
	goto D
az:
	ao = B<<8 | 14
	goto aA
E:
	if w != 0 {
		l = w
		aa = S
		goto e
	}
	switch v {
	case 0, 6:
		l = w
		aa = S
		goto e
	default:
	}
	cn = *(*int32)(unsafe.Add(a, _consts[48]))
	C = cn
	goto F
G:
	ap = 0
	cp = m.G1
	if cp == 2 {
		goto aB
	}
	T = v
	U = ap
	D = ap
aC:
	cx = m.G1
	if cx == 2 {
		goto aD
	}
	o = ap
aE:
	cE = m.G1
	aZ = 0
	if base.B2i32(cE == aZ)|base.B2i32(o == aZ) != 0 {
		goto aF
	}
	V = T
aG:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(o == 1) != 0 {
		goto aH
	}
	d = V
aI:
	cK = m.G1
	if cK == 0 {
		goto aJ
	}
	E = U
aK:
	cM = m.G1
	if E != 0 {
		goto aL
	}
	a1 = 1
aM:
	if a1 != 0 {
		goto aN
	}
	x = E
aO:
	cQ = m.G1
	if cQ == 0 {
		goto aP
	}
	as = D
aQ:
	cS = m.G1
	if cS|as == 0 {
		goto aR
	}
	W = as
aS:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(o == 3) != 0 {
		goto aT
	}
	X = x
aU:
	cW = m.G1
	if cW == 0 {
		goto aV
	}
	F = X
	at = W
aW:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(o == 4) != 0 {
		goto aX
	}
	G = at
aY:
	c0 = m.G1
	if c0 == 0 {
		goto aZ
	}
	au = F
a0:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(o == 5) != 0 {
		goto a1
	}
	av = au
a2:
	c5 = m.G1
	if av != 0 {
		goto a3
	}
	a5 = 1
a4:
	if a5 == 0 {
		Y = d
		goto d
	}
	a6 = av
	a7 = G
a5:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(o == 6) != 0 {
		goto a6
	}
	a8 = d
a7:
	Y = a8
d:
	c9 = m.G1
	if c9 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dj = m.G1
	if dj == 1 {
		g = c
		h = w
		i = C
		j = n
		k = 2
		goto a
	}
	Z = a9
	goto H
aB:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(aq)))
	cv = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	T = cu
	U = cw
	D = cv
	goto aC
b:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = s
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = p
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = r
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	a9 = 0
	goto f
aD:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	o = cD
	goto aE
aF:
	ar = 0
	m.StepsLeft = b - 1
	cF = Fn11018(m, T, 2865, ar, ar)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		p = T
		q = U
		r = D
		s = ar
		goto b
	}
	V = cF
	goto aG
aH:
	m.StepsLeft = b - 1
	cI = Fn9611(m, V)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cJ = m.G1
	if cJ == a0 {
		p = V
		q = U
		r = D
		s = a0
		goto b
	}
	d = cI
	goto aI
aJ:
	m.StepsLeft = b - 1
	cL = Fn4670(m)
	a = m.M
	b = m.StepsLeft
	E = cL
	goto aK
aL:
	a1 = cM
	goto aM
aN:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(o == 2) != 0 {
		goto a9
	}
	a2 = E
ba:
	x = a2
	goto aO
a9:
	m.StepsLeft = b - 1
	cO = Fn4666(m)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		p = d
		q = E
		r = D
		s = 2
		goto b
	}
	a2 = cO
	goto ba
aP:
	cR = *(*int32)(unsafe.Add(a, uint32(x+12)))
	as = base.B2i32(cR != 1)
	goto aQ
aR:
	m.StepsLeft = b - 1
	a3 = Fn4605(m, x)
	a = m.M
	b = m.StepsLeft
	a4 = base.B2i32(a3 == 0)
	if a3 == 0 {
		F = x
		at = a4
		goto aW
	}
	W = a4
	goto aS
aT:
	m.StepsLeft = b - 1
	cU = Fn9559(m, d)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		p = d
		q = x
		r = W
		s = 3
		goto b
	}
	X = cU
	goto aU
aV:
	if X == 0 {
		a6 = X
		a7 = W
		goto a5
	}
	Y = d
	goto d
aX:
	m.StepsLeft = b - 1
	cY = Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		p = d
		q = F
		r = at
		s = 4
		goto b
	}
	G = cY
	goto aY
aZ:
	c1 = base.B2i32(F == G)
	if F == G {
		Y = d
		goto d
	}
	au = c1
	goto a0
a1:
	m.StepsLeft = b - 1
	c3 = Fn9559(m, d)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		p = d
		q = au
		r = G
		s = 5
		goto b
	}
	av = c3
	goto a2
a3:
	a5 = c5
	goto a4
a6:
	m.StepsLeft = b - 1
	c7 = Fn9705(m, d)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		p = d
		q = a6
		r = a7
		s = 6
		goto b
	}
	a8 = c7
	goto a7
a8:
	a9 = Y
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	goto J
K:
	m.StepsLeft = b - 1
	Fn5083(m, C, 25387224, c)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		g = c
		h = Z
		i = C
		j = n
		k = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ax = 0
	dp = m.G1
	if dp == 2 {
		goto bb
	}
	y = n
	ac = 25189733
	ba = ax
	bb = ax
bc:
	dy = m.G1
	if dy == 2 {
		goto bd
	}
	ay = ax
be:
	dF = m.G1
	if dF == 0 {
		goto bf
	}
	H = ba
	t = bb
bg:
	dH = m.G1
	if dH == 0 {
		goto bh
	}
	dI = m.G1
	bd = 0
	if base.B2i32(dI == bd)|base.B2i32(ay == bd) != 0 {
		goto bi
	}
bj:
	dK = m.G1
	if dK != 0 {
		goto bk
	}
	be = base.B2i32(y != 2)
bl:
	ad = be
g:
	dL = m.G1
	if dL == 0 {
		goto bm
	}
	bf = ad
bn:
	dM = m.G1
	if dM == 0 {
		goto bo
	}
	az = y
	aA = ac
bp:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ay == 1) != 0 {
		goto bq
	}
br:
	dQ = m.G1
	if dQ == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d0 = m.G1
	if d0 == 1 {
		g = c
		h = l
		i = aa
		j = n
		k = 4
		goto a
	}
	aB = bl
	goto O
bb:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(ab)))
	dv = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	y = du
	ac = dv
	ba = dx
	bb = dw
	goto bc
i:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bk
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bh
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bj
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	bl = 0
	goto h
bd:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	ay = dE
	goto be
bf:
	dG = m.G0
	bc = dG - 32
	m.G0 = bc
	H = 1
	t = bc
	goto bg
bh:
	switch y {
	case 0:
		goto bt
	default:
	case 6:
		ad = H
		goto g
	}
	bf = H
	goto bn
bt:
	ad = 0
	goto g
bi:
	m.StepsLeft = b - 1
	Fn5101(m, 27762944, t)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bh = y
		bi = ac
		bj = H
		bk = 0
		goto i
	}
	goto bj
bk:
	be = H
	goto bl
bm:
	m.G0 = t + 32
	bl = ad
	goto h
bo:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = y
	dN = *(*int32)(unsafe.Add(a, _consts[48]))
	az = dN
	aA = t + 16
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn5083(m, az, 27762944, aA)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dP = m.G1
	if dP == bg {
		bh = az
		bi = aA
		bj = bf
		bk = bg
		goto i
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = d2
	af = base.B2i32(aB&-3 == 0)
	goto Q
R:
	if af != 0 {
		bF = l
		N = u
		bG = af
		goto ai
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I = base.B2i32(d4 != u)
	goto S
T:
	bm = d5
	goto U
V:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(e == 5) != 0 {
		goto bu
	}
	aD = u
bv:
	eB = m.G1
	if eB == 0 {
		goto bw
	}
bx:
	f = aD
	goto W
bu:
	bn = 0
	d7 = m.G1
	if d7 == 2 {
		goto by
	}
	J = u
	bp = bn
bz:
	ee = m.G1
	if ee == 2 {
		goto bA
	}
	bq = bn
bB:
	el = m.G1
	if el == 0 {
		goto bC
	}
	aC = bp
bD:
	en = m.G1
	br = 0
	if base.B2i32(en == br)|base.B2i32(bq == br) != 0 {
		goto bE
	}
	bs = J
bF:
	eq = m.G1
	if eq == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eA = m.G1
	if eA == 1 {
		g = c
		h = l
		i = u
		j = I
		k = 5
		goto a
	}
	aD = bu
	goto bv
by:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 8
	eb = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(bo)))
	ed = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	J = ec
	bp = ed
	goto bz
bH:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = J
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aC
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 8
	bu = 0
	goto j
bA:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bq = ek
	goto bB
bC:
	m.StepsLeft = b - 1
	em = Fn7640(m, J)
	a = m.M
	b = m.StepsLeft
	aC = em
	goto bD
bE:
	m.StepsLeft = b - 1
	eo = Fn9575(m, aC, J)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto bH
	}
	bs = eo
	goto bF
bG:
	bu = bs
	goto j
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	goto bx
X:
	m.StepsLeft = b - 1
	Fn9582(m, f)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		g = c
		h = l
		i = f
		j = I
		k = 6
		goto a
	}
	goto Y
Z:
	if f == 0 {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 0
k:
	bv = f + 16
	eF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if eG&32 != 0 {
		goto bI
	}
	aE = bv
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE
	bw = aE + eF
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bw
	K = bw
	goto aa
bI:
	eH = *(*int32)(unsafe.Add(a, uint32(bv)))
	aE = eH
	goto bJ
ab:
	bx = 0
	eJ = m.G1
	if eJ == 2 {
		goto bK
	}
	ag = f
	bz = bx
bL:
	eQ = m.G1
	if eQ != 0 {
		goto bM
	}
	aF = 0
bN:
	eR = m.G1
	eS = m.G1
	if eS == 2 {
		goto bO
	}
	bA = bx
bP:
	if base.B2i32(eR == 0)|base.B2i32(bA == 0) != 0 {
		goto bQ
	}
	aG = ag
bR:
	e1 = m.G1
	if e1 == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fd = m.G1
	if fd == 1 {
		g = c
		h = l
		i = f
		j = K
		k = 7
		goto a
	}
	ah = bD
	goto ac
bT:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ag
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aF
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 8
	bD = 0
	goto l
bK:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 8
	eN = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(by)))
	eP = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ag = eO
	bz = eP
	goto bL
bM:
	aF = bz
	goto bN
bO:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	bA = eY
	goto bP
bQ:
	m.StepsLeft = b - 1
	eZ = Fn4608(m, ag)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto bT
	}
	aG = eZ
	goto bR
bS:
	if aG < 0 {
		aH = aF
		goto m
	}
	bB = aG & 16777215
	e2 = *(*int32)(unsafe.Add(a, _consts[50]))
	if e2 <= bB {
		aH = 0
		goto m
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bB<<4)+uint32(_consts[51])))
	aH = e3
m:
	bD = aH
	goto l
ad:
	bE = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(bE)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(bE)
	L = c + 8
	goto ae
af:
	m.StepsLeft = b - 1
	fg = Fn10216(m, 2683, L, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		g = c
		h = L
		i = ah
		j = K
		k = 8
		goto a
	}
	aI = fg
	goto ag
aj:
	bH = N + 16
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	fk = base.B2i32(bI&32 == 0)
	if bI&32 == 0 {
		goto bU
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = fl
bV:
	aJ = fk
	ai = bJ
	goto ak
bU:
	bJ = bH
	goto bV
al:
	m.StepsLeft = b - 1
	fn = Fn10216(m, 2684, ai, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		g = c
		h = aJ
		i = N
		j = ai
		k = 9
		goto a
	}
	bK = fn
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	aL = base.B2i32(0 <= aK)
	goto ao
ap:
	if aL != 0 {
		al = c
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	if v == 6 {
		goto bW
	}
bX:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aj = fr
	aN = aM
	goto aq
bW:
	if aM == 20 {
		al = c
		goto c
	}
	if aM == 55 {
		al = c
		goto c
	}
	goto bX
ar:
	ft = m.G1
	if ft == 2 {
		goto bY
	}
	ak = 25215010
	aP = aN
	aQ = aj
bZ:
	fB = m.G1
	if fB == 2 {
		goto b0
	}
	aR = 0
b1:
	fI = m.G1
	bN = 0
	if base.B2i32(fI == bN)|base.B2i32(aR == bN) != 0 {
		goto b2
	}
	aS = ak
b3:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(aR == 1) != 0 {
		goto b4
	}
b5:
	fN = m.G1
	if fN == 0 {
		goto b6
	}
b7:
	fX = m.G1
	if fX == 1 {
		g = aj
		h = aL
		i = aN
		j = bM
		k = 10
		goto a
	}
	goto as
bY:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 12
	fx = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(aO)))
	fz = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ak = fy
	aP = fz
	aQ = fA
	goto bZ
n:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = bQ
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = bP
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aQ
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 12
	goto b7
b0:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	aR = fH
	goto b1
b2:
	m.StepsLeft = b - 1
	fJ = Fn5219(m, ak, aP, aQ)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		bP = ak
		bQ = 0
		goto n
	}
	aS = fJ
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn5257(m, aS)
	a = m.M
	b = m.StepsLeft
	bO = 1
	fM = m.G1
	if fM == bO {
		bP = aS
		bQ = bO
		goto n
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.G0 = al + 32
	m.StepsLeft = b
	return 1
}
func Fn5939(m *base.Module, l0 int32, l1 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, bD, bE, bF, bG, bH, g, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, c, b, ad, ae, af, ag, ah, ai, aj, ak, al, bT, bU, bV int32
	var bW, bX, bY, bZ, am, b0, an, F, ao, w, ap, aq, b1, ar, b2, as int32
	var G, at, j, k, H, r, I, J, x, K, b3, au, y, av, aw, b4 int32
	var ax, ay, L, d, az, b5, b6, z, aA, aB, A, aC, aD, aE, aF, aG int32
	var l, aH, s, N, b7, O, b8, b9, aI, aJ, ca, aK, P, aL, aM, aN int32
	var aO, aP, cb, aQ, cc, aR, cd, ce, aS, Q, t, R, cf, aT, cg, B int32
	var S, T, U, V, ch, aU, ci, cj, ck, cl, aV, n, cm, aW, aX, cn int32
	var aY, aZ, W, e, a0, co, cp, C, a1, a2, D, a3, a4, a5, a6, a7 int32
	var o, a8, u, X, cq, Y, cr, cs, a9, ba, ct, bb, Z, bc, bd, be int32
	var bf, bg, cu, bh, cv, bi, cw, cx, bj, aa, q, cy, cz, cA, bk, E int32
	var p, cB, bl, cC, cD, v, bm, cE, bn, bo, ab, bp, bq, cF, cG, br int32
	var cH, bs, bt, cI, cJ, cK, cL, cM, cN, cO, h, cP, cQ, cR int32
	var cS, bu, bv, bw, bx, by, cT, bz, bA, bB, ac, bC float64
	var cU, cV int64
	_ = ci
	i = 0
	bD = m.G1
	if bD == 2 {
		goto f
	}
	c = l0
	b = l1
	ad = i
	ae = i
	af = i
	ag = i
	ah = i
	ai = i
	aj = i
	ak = i
	al = i
g:
	bT = m.G1
	if bT == 2 {
		goto h
	}
	am = i
i:
	b0 = m.G1
	if b0 == 0 {
		goto j
	}
	j = ad
	k = af
	H = ag
	r = ah
	I = ai
	J = aj
	x = ak
	K = al
k:
	b3 = m.G1
	if b3 == 0 {
		goto l
	}
	B = j
	S = ae
	T = H
	U = I
	V = J
m:
	ch = m.G1
	aU = 0
	if base.B2i32(ch == aU)|base.B2i32(am == aU) != 0 {
		goto n
	}
o:
	ck = m.G1
	if ck == 0 {
		goto p
	}
	aV = B
q:
	n = aV
b:
	cm = m.G1
	if cm == 0 {
		goto r
	}
a:
	m.StepsLeft = f
	return
f:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 44
	bH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+40))
	c = bI
	b = bJ
	ad = bK
	ae = bS
	af = bM
	ag = bL
	ah = bN
	ai = bO
	aj = bP
	ak = bQ
	al = bR
	goto g
s:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = S
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 44
	m.StepsLeft = f
	return
h:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	am = bZ
	goto i
j:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+16))))
	if an&8192 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ao = 0
	w = *(*int32)(unsafe.Add(a, uint32(b+84)))
	ap = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aq = *(*int32)(unsafe.Add(a, _consts[52]))
	b1 = base.B2i32(aq == c)
	if aq == c {
		goto t
	}
	ar = 28476700
u:
	b2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	G = base.I32_div_u_s(b2, as)
	cS = *(*float64)(unsafe.Add(a, _consts[53]))
	if uint32(G) < uint32(w) {
		goto v
	}
	at = G
w:
	j = F + ap
	k = base.I32_trunc_sat_f64_u(base.F64_mul(cS, base.F64_convert_i32_u(at)))
	H = an & 128
	r = w
	I = as
	J = b1
	x = base.B2i32(F == ao)&base.B2i32(w != ao) | base.B2i32(uint32(F) < uint32(ap))
	K = G
	goto k
t:
	ar = 28476696
	goto u
v:
	at = w
	goto w
l:
	if H != 0 {
		n = j
		goto b
	}
	if J != 0 {
		n = j
		goto b
	}
	if x == 0 {
		n = j
		goto b
	}
	if uint32(j) < uint32(r) {
		goto x
	}
	bu = float64(0)
y:
	bv = *(*float64)(unsafe.Add(a, _consts[54]))
	bw = base.F64_mul(bu, bv)
	bx = base.F64_sub(float64(1), bv)
	au = base.I32_div_s(int32(524288), I)
	if base.F64_lt(bw, base.F64_mul(bx, base.F64_convert_i32_u(au))) != 0 {
		goto z
	}
	y = au
A:
	if uint32(y) <= uint32(j) {
		t = j
		goto c
	}
	av = c + 468
	aw = c + 464
	b4 = base.I32_div_s(b-c-24, int32(11))
	ax = b + 80
	ay = b + 84
	L = j
B:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	if d == 0 {
		t = L
		goto c
	}
	az = d + 40
	b5 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(av))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = b6 - 1
	z = d + 28
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aB = aA & 231
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(d+32))) = b
	cU = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(d+8))) = cU
	A = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(d+16))) = uint16(A)
	aC = 4
	aD = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aE = aD + aC
	aF = base.I32_rem_u_s(aE, A)
	if aF != 0 {
		goto C
	}
	aG = 0
D:
	l = aG + aE
	*(*int32)(unsafe.Add(a, uint32(d+aC))) = l
	aH = d + 18
	s = base.I32_div_u_s(aD-l+65536, A)
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(s)
	N = 0
	base.MemoryFill(m, d+60, N, int32(256))
	base.MemoryFill(m, d+2108, N, int32(512))
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	O = s * b7
	if aA&32 == N {
		goto E
	}
	aI = aB
	aJ = s
F:
	ca = aI & 223
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ca)
	aK = 52
	P = d + aK
	*(*int32)(unsafe.Add(a, uint32(P))) = b + 56
	aL = b + 60
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(d+56))) = aM
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*uint16)(unsafe.Add(a, uint32(d+20))) = uint16(s)
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l+8))) = aN
	aO = 4
	*(*int32)(unsafe.Add(a, uint32(l+aO))) = l + O
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	*(*int32)(unsafe.Add(a, uint32(aM))) = P
	aP = b + aK
	cb = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = d
	*(*int32)(unsafe.Add(a, uint32(az))) = cb
	aQ = b + aO
	cc = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cc + aR
	*(*int32)(unsafe.Add(a, uint32(aL))) = P
	cd = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = cd + aR
	ce = *(*int32)(unsafe.Add(a, uint32(ay)))
	aS = 65535
	*(*int32)(unsafe.Add(a, uint32(ay))) = ce + aJ&aS
	Q = s&aS + L
	if uint32(Q) < uint32(y) {
		L = Q
		goto B
	}
	t = Q
c:
	if uint32(y) <= uint32(t) {
		n = t
		goto b
	}
	R = c + 548
	cf = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 65536
	aT = b + 84
	cg = *(*int32)(unsafe.Add(a, uint32(aT)))
	B = t
	S = cg
	T = R
	U = aT
	V = cf
	goto m
x:
	bu = base.F64_convert_i32_u(r - j)
	goto y
z:
	y = base.I32_trunc_sat_f64_u(base.F64_div(bw, bx))
	goto A
C:
	aG = A - aF
	goto D
E:
	if O != 0 {
		goto G
	}
H:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aI = b9
	aJ = b8
	goto F
G:
	base.MemoryFill(m, l, int32(0), O)
	goto H
n:
	m.StepsLeft = f - 1
	ci = Fn5915(m, c, b)
	a = m.M
	f = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto s
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(T))) = V
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	aV = cl + (B - S)
	goto q
r:
	if x&base.B2i32(uint32(n) < uint32(k)) == 0 {
		goto a
	}
	if uint32(k) <= uint32(n) {
		q = n
		goto d
	}
	aW = c + 468
	aX = c + 464
	cn = base.I32_div_s(b-c-24, int32(11))
	aY = b + 80
	aZ = b + 84
	W = n
I:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	if e == 0 {
		q = W
		goto d
	}
	a0 = e + 40
	co = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cp - 1
	C = e + 28
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	a2 = a1 & 231
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(e+32))) = b
	cV = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = cV
	D = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(e+16))) = uint16(D)
	a3 = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(e+44)))
	a5 = a4 + a3
	a6 = base.I32_rem_u_s(a5, D)
	if a6 != 0 {
		goto J
	}
	a7 = 0
K:
	o = a7 + a5
	*(*int32)(unsafe.Add(a, uint32(e+a3))) = o
	a8 = e + 18
	u = base.I32_div_u_s(a4-o+65536, D)
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(u)
	X = 0
	base.MemoryFill(m, e+60, X, int32(256))
	base.MemoryFill(m, e+2108, X, int32(512))
	cq = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	Y = u * cq
	if a1&32 == X {
		goto L
	}
	a9 = a2
	ba = u
M:
	ct = a9 & 223
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ct)
	bb = 52
	Z = e + bb
	*(*int32)(unsafe.Add(a, uint32(Z))) = b + 56
	bc = b + 60
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(e+56))) = bd
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*uint16)(unsafe.Add(a, uint32(e+20))) = uint16(u)
	be = 0
	*(*int32)(unsafe.Add(a, uint32(o+8))) = be
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(o+bf))) = o + Y
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z
	bg = b + bb
	cu = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = e
	*(*int32)(unsafe.Add(a, uint32(a0))) = cu
	bh = b + bf
	cv = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = cv + bi
	*(*int32)(unsafe.Add(a, uint32(bc))) = Z
	cw = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cw + bi
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	bj = 65535
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cx + ba&bj
	aa = u&bj + W
	if uint32(aa) < uint32(k) {
		W = aa
		goto I
	}
	q = aa
d:
	if uint32(k) <= uint32(q) {
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	if cy&8 != 0 {
		goto N
	}
O:
	bk = *(*int32)(unsafe.Add(a, uint32(c+548)))
	E = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	if uint32(E*k) <= uint32(bk) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+84)))
	by = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(by, float64(0)) != 0 {
		goto P
	}
	if p == 0 {
		goto Q
	}
	bz = *(*float64)(unsafe.Add(a, _consts[56]))
	bA = base.F64_convert_i32_u(p)
	bB = base.F64_div(base.F64_convert_i32_u(p-q), base.F64_mul(base.F64_sub(float64(1), by), bA))
	if base.F64_lt(bz, bB) != 0 {
		goto R
	}
	ac = bB
S:
	if base.F64_lt(ac, float64(1)) != 0 {
		goto T
	}
	bC = ac
U:
	v = base.I32_trunc_sat_f64_u(base.F64_mul(bC, bA))
e:
	bm = *(*int32)(unsafe.Add(a, _consts[57]))
	if bm != 0 {
		goto V
	}
	ab = v
W:
	if p == ab {
		goto X
	}
	bp = ab - p
Y:
	*(*int32)(unsafe.Add(a, uint32(c+548))) = bk + E*bp
	m.StepsLeft = f
	return
J:
	a7 = D - a6
	goto K
L:
	if Y != 0 {
		goto Z
	}
aa:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	a9 = cs
	ba = cr
	goto M
Z:
	base.MemoryFill(m, o, int32(0), Y)
	goto aa
ab:
	if uint32(r) < uint32(K) {
		goto a
	}
	bq = int32(uint32(k*7) >> 3)
	if uint32(bq) <= uint32(q) {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c+548)))
	cG = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	if uint32(cG*(bq-q)) <= uint32(cF) {
		goto a
	}
	br = c + 784
	cH = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(br))) = cH | bs
	bt = b + 8
	cI = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cI + bs
	goto a
N:
	cz = *(*int32)(unsafe.Add(a, uint32(c+712)))
	cA = *(*int32)(unsafe.Add(a, uint32(c+788)))
	if 2 < uint32(cz-cA) {
		goto ab
	}
	goto O
P:
	cT = *(*float64)(unsafe.Add(a, _consts[56]))
	v = base.I32_trunc_sat_f64_u(base.F64_mul(cT, base.F64_convert_i32_u(p)))
	goto e
Q:
	cB = *(*int32)(unsafe.Add(a, _consts[52]))
	if cB == c {
		goto ac
	}
	bl = 28476700
ad:
	cC = *(*int32)(unsafe.Add(a, uint32(bl)))
	cD = base.I32_div_u_s(cC, E)
	v = cD
	goto e
ac:
	bl = 28476696
	goto ad
R:
	ac = bz
	goto S
T:
	bC = float64(1.1)
	goto U
V:
	cE = base.I32_div_u_s(bm, E)
	bn = cE + p
	if uint32(v) < uint32(bn) {
		goto ae
	}
	bo = bn
af:
	ab = bo
	goto W
ae:
	bo = v
	goto af
X:
	bp = 1
	goto Y
}
func Fn6225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ct, cu, cv, cw, cx, z, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, c, aW, E, bA, ae, af, F, G, H, ag, cI, cJ, cK, cL, cM int32
	var cN, cO, o, cP, aX, cQ, cR, bB, bC, cS, bD, bE, ah, cT, aY, cU int32
	var cV, bF, ay, cW, aZ, bG, cX, cY, a0, bH, cZ, c0, a1, bI, c1, c2 int32
	var bJ, az, c3, a2, ai, aA, bK, d, a3, C, O, p, c4, bL, c5, c6 int32
	var aB, c7, c8, Z, c9, aj, da, aa, aC, db, dc, bM, aD, A, I, a4 int32
	var J, dd, bN, de, df, dg, dh, di, bO, dj, dk, aE, bP, dl, a5, dm int32
	var dn, do, dp, dq, dr, ds, dt, bQ, du, dv, a6, dw, bR, dx, dy, a7 int32
	var dz, dA, dB, dC, dD, dE, bS, dF, dG, dH, bT, bU, dI, P, dJ, aF int32
	var dK, dL, dM, a8, dN, bV, dO, a9, ab, ak, aG, al, am, an, ao, aH int32
	var dP, ba, bb, dQ, bc, dR, dS, dT, dU, dV, bd, dW, dX, dY, aI, aJ int32
	var ap, dZ, d0, d1, d2, d3, d4, d5, K, d6, bW, be, d7, d8, aK, d9 int32
	var ea, bX, eb, g, ec, ed, aq, ee, bY, ef, eg, eh, bZ, ac, ei, ej int32
	var bf, ek, b0, b1, aL, el, em, en, aM, eo, ar, bg, ep, eq, er, as int32
	var es, et, bh, eu, ev, ew, bi, ex, b2, b3, b4, ey, ez, eA, b5, aN int32
	var eB, Q, R, S, T, eC, eD, eE, eF, eG, eH, bj, eI, eJ, eK, b6 int32
	var eL, b7, h, L, e, i, j, k, l, f, eM, eN, at, eO, b8, eP int32
	var eQ, eR, bk, eS, bl, eT, eU, eV, eW, eX, eY, b9, eZ, e0, bm, aO int32
	var e1, e2, e3, e4, e5, e6, e7, bn, e8, ca, e9, fa, bo, fb, fc, cb int32
	var fd, cc, cd, fe, ff, fg, fh, fi, fj, ce, fk, fl, fm, fn, U, fo int32
	var fp, cf, cg, fq, fr, fs, ch, aP, ft, fu, fv, bp, fw, fx, fy, bq int32
	var fz, br, fA, fB, fC, fD, fE, bs, fF, fG, fH, aQ, aR, au, fI, fJ int32
	var fK, fL, fM, fN, fO, N, fP, ci, bt, fQ, fR, aS, fS, fT, cj, fU int32
	var n, fV, fW, av, fX, ck, fY, fZ, f0, cl, ad, f1, f2, bu, f3, cm int32
	var cn, aT, f4, f5, f6, aU, f7, aw, bv, f8, f9, ga, ax, gb, gc, bw int32
	var gd, ge, gf, bx, gg, co, cp, cq, gh, gi, gj, cr, aV, gk, V, W int32
	var X, Y, gl, gm, gn, gp, gq, gr, by, gs, gt, gu, cs, gv, bz, gw int32
	var gx, gy, gz, q, r, s, t, u, v, w, x, y, gA, gB, gC, gD int32
	var gE, gF, B, gG, gH, gI int32
	_, _ = fc, gx
	D = 0
	ct = m.G1
	if ct == 2 {
		goto r
	}
	c = l0
	aW = l1
	E = l2
	bA = D
	ae = D
	af = D
	F = D
	G = D
	H = D
	ag = D
s:
	cI = m.G1
	if cI == 2 {
		goto t
	}
	o = D
u:
	cP = m.G1
	if cP != 0 {
		goto v
	}
	aX = base.B2i32(c&255 == 14)
w:
	cQ = m.G1
	if cQ == 0 {
		goto x
	}
	d = c
	a3 = aX
	C = ae
	O = af
	p = ag
y:
	c4 = m.G1
	bL = 0
	if base.B2i32(c4 == bL)|base.B2i32(o == bL) != 0 {
		goto z
	}
	aB = a3
A:
	c7 = m.G1
	if c7 == 0 {
		goto B
	}
	aD = aB
	A = O
	I = F
	a4 = G
	J = H
C:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(o == 1) != 0 {
		goto D
	}
	P = a4
E:
	dJ = m.G1
	if dJ != 0 {
		goto F
	}
	aF = aD + J
G:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(o == 2) != 0 {
		goto H
	}
	a8 = aF
I:
	dN = m.G1
	if dN == 0 {
		goto J
	}
	ab = d
	ak = a8
	aG = C
	al = A
	am = I
	an = P
	ao = J
	aH = p
e:
	dP = m.G1
	if dP == 0 {
		goto K
	}
	ba = aG
	bb = aH
L:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(o == 3) != 0 {
		goto M
	}
	b7 = ab
N:
	h = b7
	L = ak
	e = ba
	i = al
	j = am
	k = an
	l = ao
	f = bb
b:
	eM = m.G1
	if eM == 0 {
		goto O
	}
	at = L
P:
	eO = m.G1
	if at != 0 {
		goto Q
	}
	b8 = 1
R:
	if b8 != 0 {
		goto S
	}
	bl = at
T:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(o == 5) != 0 {
		goto U
	}
V:
	U = bl
W:
	fo = m.G1
	fp = m.G1
	if fp != 0 {
		goto X
	}
	cf = base.B2i32(e == 0)
Y:
	if cf != 0 {
		goto Z
	}
	cg = 1
aa:
	if cg != 0 {
		goto ab
	}
	aP = h
ac:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(o == 7) != 0 {
		goto ad
	}
	bp = aP
ae:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(o == 8) != 0 {
		goto af
	}
	bq = bp
ag:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(o == 9) != 0 {
		goto ah
	}
	bz = bq
ai:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(o == 10) != 0 {
		goto aj
	}
ak:
	gz = m.G1
	if gz == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 40
	cx = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(z)))
	cz = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(z)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(z)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(z)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(z)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = cy
	aW = cH
	E = cz
	bA = cA
	ae = cB
	af = cC
	F = cD
	G = cE
	H = cF
	ag = cG
	goto s
a:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = y
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = x
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 40
	m.StepsLeft = b
	return 0
t:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	o = cO
	goto u
v:
	aX = bA
	goto w
x:
	if aX == 0 {
		goto am
	}
an:
	bD = 1
	bE = 25384873
	ah = 0
	cT = m.G0
	aY = cT - 16
	if c == ah {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if cU&31 != 20 {
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ai = cV
i:
	aA = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	bK = base.B2i32(aA == 0)
	if aA == 0 {
		h = ai
		L = bK
		e = bD
		i = aA
		j = F
		k = G
		l = H
		f = bE
		goto b
	}
	d = ai
	a3 = bK
	C = bD
	O = aA
	p = bE
	goto y
am:
	cR = base.B2i32(c == 0)
	if c == 0 {
		ab = c
		ak = cR
		aG = ae
		al = af
		am = F
		an = G
		ao = H
		aH = ag
		goto e
	}
	bB = c & 3
	if bB != 0 {
		ab = c
		ak = bB
		aG = ae
		al = af
		am = F
		an = G
		ao = H
		aH = ag
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	cS = base.B2i32(bC&31 != 20)
	if bC&31 != 20 {
		ab = c
		ak = cS
		aG = ae
		al = af
		am = F
		an = G
		ao = H
		aH = ag
		goto e
	}
	goto an
f:
	if 44799 < uint32(c) {
		goto ao
	}
	bF = 8
ap:
	ay = int32(uint32(c) >> (uint(bF) % 32))
	if ay == 0 {
		a2 = ah
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(cW) <= uint32(ay) {
		a2 = ah
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = aZ
	bG = aZ + 20
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+16))))
	if cX&1 == 0 {
		goto aq
	}
	a0 = bG
ar:
	bH = int32(uint32(ay) >> 9)
	cZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(cZ) <= uint32(bH) {
		az = ah
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c0+bH<<2)))
	if a1 == 0 {
		az = ah
		goto k
	}
	bI = a1 + 20
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+16))))
	if c1&1 == 0 {
		goto as
	}
	bJ = bI
at:
	az = bJ + ay&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aY + 12
	if az == 0 {
		goto au
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(az+4)))
	a2 = c3
j:
	ai = a2
	goto i
ao:
	bF = 12
	goto ap
aq:
	cY = *(*int32)(unsafe.Add(a, uint32(bG)))
	a0 = cY
	goto ar
as:
	c2 = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = c2
	goto at
au:
	ai = 0
	goto i
z:
	m.StepsLeft = b - 1
	c5 = Fn9720(m, d)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		q = d
		r = a3
		s = C
		t = O
		u = F
		v = G
		w = H
		x = p
		y = 0
		goto a
	}
	aB = c5
	goto A
B:
	c8 = base.B2i32(aB == 0)
	if aB == 0 {
		h = d
		L = c8
		e = C
		i = O
		j = F
		k = G
		l = H
		f = p
		goto b
	}
	Z = d + 16
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = c9 & 8192
	if aj != 0 {
		goto av
	}
	aa = Z
aw:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	switch aC - 33 {
	case 0, 3:
		h = d
		L = Z
		e = C
		i = O
		j = aa
		k = aj
		l = aC
		f = p
		goto b
	case 1, 2:
		goto ax
	default:
	}
	if aC == 64 {
		h = d
		L = Z
		e = C
		i = O
		j = aa
		k = aj
		l = aC
		f = p
		goto b
	}
ax:
	db = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aj != 0 {
		goto ay
	}
	bM = Z
az:
	aD = bM
	A = O + aa - 1
	I = aa
	a4 = aj
	J = db
	goto C
av:
	da = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = da
	goto aw
ay:
	dc = *(*int32)(unsafe.Add(a, uint32(Z)))
	bM = dc
	goto az
D:
	bN = 0
	de = m.G1
	if de == 2 {
		goto aA
	}
	aE = d
	bP = bN
aB:
	dl = m.G1
	if dl != 0 {
		goto aC
	}
	a5 = 0
aD:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto aE
	}
	bQ = bN
aF:
	if base.B2i32(dm == 0)|base.B2i32(bQ == 0) != 0 {
		goto aG
	}
	a6 = aE
aH:
	dw = m.G1
	if dw == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bU = 1
	dI = m.G1
	if dI == bU {
		q = d
		r = aD
		s = C
		t = A
		u = I
		v = a4
		w = J
		x = p
		y = bU
		goto a
	}
	P = bT
	goto E
aJ:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aE
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = a5
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	bT = 0
	goto l
aA:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 8
	di = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(bO)))
	dk = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	aE = dj
	bP = dk
	goto aB
aC:
	a5 = bP
	goto aD
aE:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bQ = dt
	goto aF
aG:
	m.StepsLeft = b - 1
	du = Fn4608(m, aE)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aJ
	}
	a6 = du
	goto aH
aI:
	if a6 < 0 {
		a7 = a5
		goto m
	}
	bR = a6 & 16777215
	dx = *(*int32)(unsafe.Add(a, _consts[50]))
	if dx <= bR {
		a7 = 0
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bR<<4)+uint32(_consts[51])))
	a7 = dy
m:
	bT = a7
	goto l
F:
	aF = aD
	goto G
H:
	m.StepsLeft = b - 1
	dL = Fn8981(m, P, I, A, aF)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		q = d
		r = aF
		s = C
		t = A
		u = I
		v = P
		w = J
		x = p
		y = 2
		goto a
	}
	a8 = dL
	goto I
J:
	bV = base.B2i32(a8 == A)
	if bV == 0 {
		goto aK
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	a9 = dO - 37
	switch a9 {
	case 0, 1, 5, 6, 8, 10, 23, 24, 25, 27, 56, 57, 59, 87, 89:
		h = d
		L = a9
		e = C
		i = A
		j = I
		k = P
		l = J
		f = p
		goto b
	default:
	}
	h = d
	L = a9
	e = 0
	i = A
	j = I
	k = P
	l = J
	f = p
	goto b
aK:
	h = d
	L = bV
	e = 0
	i = A
	j = I
	k = P
	l = J
	f = p
	goto b
K:
	ba = 0
	bb = 25379608
	goto L
M:
	bc = 0
	dR = m.G1
	if dR == 2 {
		goto aL
	}
	aI = ab
	aJ = bc
	ap = bc
aM:
	dZ = m.G1
	if dZ == 2 {
		goto aN
	}
	K = bc
aO:
	d6 = m.G1
	bW = 0
	if base.B2i32(d6 == bW)|base.B2i32(K == bW) != 0 {
		goto aP
	}
	aK = aI
aQ:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(K == 1) != 0 {
		goto aR
	}
	g = aK
aS:
	ec = m.G1
	if ec == 0 {
		goto aT
	}
	aq = aJ
aU:
	ee = m.G1
	if aq != 0 {
		goto aV
	}
	bY = 1
aW:
	if bY != 0 {
		goto aX
	}
	ac = aq
aY:
	ei = m.G1
	if ei == 0 {
		goto aZ
	}
	bf = ap
a0:
	ek = m.G1
	if ek|bf == 0 {
		goto a1
	}
	aL = bf
a2:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(K == 3) != 0 {
		goto a3
	}
	aM = ac
a4:
	eo = m.G1
	if eo == 0 {
		goto a5
	}
	ar = aM
	bg = aL
a6:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(K == 4) != 0 {
		goto a7
	}
	as = bg
a8:
	es = m.G1
	if es == 0 {
		goto a9
	}
	bh = ar
ba:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(K == 5) != 0 {
		goto bb
	}
	bi = bh
bc:
	ex = m.G1
	if bi != 0 {
		goto bd
	}
	b2 = 1
be:
	if b2 == 0 {
		aN = g
		goto g
	}
	b3 = bi
	b4 = as
bf:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(K == 6) != 0 {
		goto bg
	}
	b5 = g
bh:
	aN = b5
g:
	eB = m.G1
	if eB == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eL = m.G1
	if eL == 1 {
		q = ab
		r = ak
		s = ba
		t = al
		u = am
		v = an
		w = ao
		x = bb
		y = 3
		goto a
	}
	b7 = b6
	goto N
aL:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 12
	dV = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bd)))
	dX = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	aI = dW
	aJ = dY
	ap = dX
	goto aM
c:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = T
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = Q
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = S
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 12
	b6 = 0
	goto n
aN:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	K = d5
	goto aO
aP:
	be = 0
	m.StepsLeft = b - 1
	d7 = Fn11018(m, aI, 2865, be, be)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		Q = aI
		R = aJ
		S = ap
		T = be
		goto c
	}
	aK = d7
	goto aQ
aR:
	m.StepsLeft = b - 1
	ea = Fn9611(m, aK)
	a = m.M
	b = m.StepsLeft
	bX = 1
	eb = m.G1
	if eb == bX {
		Q = aK
		R = aJ
		S = ap
		T = bX
		goto c
	}
	g = ea
	goto aS
aT:
	m.StepsLeft = b - 1
	ed = Fn4670(m)
	a = m.M
	b = m.StepsLeft
	aq = ed
	goto aU
aV:
	bY = ee
	goto aW
aX:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(K == 2) != 0 {
		goto bj
	}
	bZ = aq
bk:
	ac = bZ
	goto aY
bj:
	m.StepsLeft = b - 1
	eg = Fn4666(m)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		Q = g
		R = aq
		S = ap
		T = 2
		goto c
	}
	bZ = eg
	goto bk
aZ:
	ej = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	bf = base.B2i32(ej != 1)
	goto a0
a1:
	m.StepsLeft = b - 1
	b0 = Fn4605(m, ac)
	a = m.M
	b = m.StepsLeft
	b1 = base.B2i32(b0 == 0)
	if b0 == 0 {
		ar = ac
		bg = b1
		goto a6
	}
	aL = b1
	goto a2
a3:
	m.StepsLeft = b - 1
	em = Fn9559(m, g)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		Q = g
		R = ac
		S = aL
		T = 3
		goto c
	}
	aM = em
	goto a4
a5:
	if aM == 0 {
		b3 = aM
		b4 = aL
		goto bf
	}
	aN = g
	goto g
a7:
	m.StepsLeft = b - 1
	eq = Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		Q = g
		R = ar
		S = bg
		T = 4
		goto c
	}
	as = eq
	goto a8
a9:
	et = base.B2i32(ar == as)
	if ar == as {
		aN = g
		goto g
	}
	bh = et
	goto ba
bb:
	m.StepsLeft = b - 1
	ev = Fn9559(m, g)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		Q = g
		R = bh
		S = as
		T = 5
		goto c
	}
	bi = ev
	goto bc
bd:
	b2 = ex
	goto be
bg:
	m.StepsLeft = b - 1
	ez = Fn9705(m, g)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		Q = g
		R = b3
		S = b4
		T = 6
		goto c
	}
	b5 = ez
	goto bh
bi:
	b6 = aN
	goto n
O:
	eN = *(*int32)(unsafe.Add(a, uint32(E+12)))
	at = base.B2i32(eN < 2)
	goto P
Q:
	b8 = eO
	goto R
S:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(o == 4) != 0 {
		goto bl
	}
	bk = at
bm:
	eS = m.G1
	if eS == 0 {
		U = bk
		goto W
	}
	bl = bk
	goto T
bl:
	m.StepsLeft = b - 1
	eQ = Fn9671(m, E, 25385095)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		q = h
		r = at
		s = e
		t = i
		u = j
		v = k
		w = l
		x = f
		y = 4
		goto a
	}
	bk = eQ
	goto bm
U:
	eU = m.G1
	if eU == 2 {
		goto bn
	}
	bm = E
	aO = h
bo:
	e1 = m.G1
	if e1 == 2 {
		goto bp
	}
	bn = 0
bq:
	e8 = m.G1
	ca = 0
	if base.B2i32(e8 == ca)|base.B2i32(bn == ca) != 0 {
		goto br
	}
	bo = aO
bs:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(bn == 1) != 0 {
		goto bt
	}
o:
	fn = m.G1
	if fn == 1 {
		q = h
		r = bl
		s = e
		t = i
		u = j
		v = k
		w = l
		x = f
		y = 5
		goto a
	}
	goto V
bn:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 8
	eY = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	e0 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	bm = eZ
	aO = e0
	goto bo
p:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = cd
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = bm
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = cc
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 8
	goto o
bp:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	bn = e7
	goto bq
br:
	m.StepsLeft = b - 1
	e9 = Fn4608(m, aO)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		cc = aO
		cd = 0
		goto p
	}
	bo = e9
	goto bs
bt:
	m.StepsLeft = b - 1
	fc = Fn4640(m, bm, bo)
	a = m.M
	b = m.StepsLeft
	cb = 1
	fd = m.G1
	if fd == cb {
		cc = bo
		cd = cb
		goto p
	}
	goto o
X:
	cf = U
	goto Y
Z:
	cg = fo
	goto aa
ab:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(o == 6) != 0 {
		goto bu
	}
	ch = h
bv:
	aP = ch
	goto ac
bu:
	m.StepsLeft = b - 1
	fr = Fn9706(m, h)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		q = h
		r = U
		s = e
		t = i
		u = j
		v = k
		w = l
		x = f
		y = 6
		goto a
	}
	ch = fr
	goto bv
ad:
	m.StepsLeft = b - 1
	fu = Fn9672(m, E, aP)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		q = aP
		r = U
		s = e
		t = i
		u = j
		v = k
		w = l
		x = f
		y = 7
		goto a
	}
	bp = fu
	goto ae
af:
	m.StepsLeft = b - 1
	fx = Fn9671(m, E, f)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		q = bp
		r = U
		s = e
		t = i
		u = j
		v = k
		w = l
		x = f
		y = 8
		goto a
	}
	bq = fx
	goto ag
ah:
	br = 0
	fA = m.G1
	if fA == 2 {
		goto bw
	}
	aQ = aW
	aR = br
	au = br
bx:
	fI = m.G1
	if fI == 2 {
		goto by
	}
	N = br
bz:
	fP = m.G1
	ci = 0
	if base.B2i32(fP == ci)|base.B2i32(N == ci) != 0 {
		goto bA
	}
	aS = aQ
bB:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(N == 1) != 0 {
		goto bC
	}
	n = aS
bD:
	fV = m.G1
	if fV == 0 {
		goto bE
	}
	av = aR
bF:
	fX = m.G1
	if av != 0 {
		goto bG
	}
	ck = 1
bH:
	if ck != 0 {
		goto bI
	}
	ad = av
bJ:
	f1 = m.G1
	if f1 == 0 {
		goto bK
	}
	bu = au
bL:
	f3 = m.G1
	if f3|bu == 0 {
		goto bM
	}
	aT = bu
bN:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(N == 3) != 0 {
		goto bO
	}
	aU = ad
bP:
	f7 = m.G1
	if f7 == 0 {
		goto bQ
	}
	aw = aU
	bv = aT
bR:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(N == 4) != 0 {
		goto bS
	}
	ax = bv
bT:
	gb = m.G1
	if gb == 0 {
		goto bU
	}
	bw = aw
bV:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(N == 5) != 0 {
		goto bW
	}
	bx = bw
bX:
	gg = m.G1
	if bx != 0 {
		goto bY
	}
	co = 1
bZ:
	if co == 0 {
		aV = n
		goto h
	}
	cp = bx
	cq = ax
b0:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(N == 6) != 0 {
		goto b1
	}
	cr = n
b2:
	aV = cr
h:
	gk = m.G1
	if gk == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gv = m.G1
	if gv == 1 {
		q = bq
		r = U
		s = e
		t = i
		u = j
		v = k
		w = l
		x = f
		y = 9
		goto a
	}
	bz = cs
	goto ai
bw:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 12
	fE = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(bs)))
	fG = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	aQ = fF
	aR = fH
	au = fG
	goto bx
d:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = Y
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(by))) = V
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = X
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 12
	cs = 0
	goto q
by:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	N = fO
	goto bz
bA:
	bt = 0
	m.StepsLeft = b - 1
	fQ = Fn11018(m, aQ, 2865, bt, bt)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		V = aQ
		W = aR
		X = au
		Y = bt
		goto d
	}
	aS = fQ
	goto bB
bC:
	m.StepsLeft = b - 1
	fT = Fn9611(m, aS)
	a = m.M
	b = m.StepsLeft
	cj = 1
	fU = m.G1
	if fU == cj {
		V = aS
		W = aR
		X = au
		Y = cj
		goto d
	}
	n = fT
	goto bD
bE:
	m.StepsLeft = b - 1
	fW = Fn4670(m)
	a = m.M
	b = m.StepsLeft
	av = fW
	goto bF
bG:
	ck = fX
	goto bH
bI:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(N == 2) != 0 {
		goto b4
	}
	cl = av
b5:
	ad = cl
	goto bJ
b4:
	m.StepsLeft = b - 1
	fZ = Fn4666(m)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		V = n
		W = av
		X = au
		Y = 2
		goto d
	}
	cl = fZ
	goto b5
bK:
	f2 = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	bu = base.B2i32(f2 != 1)
	goto bL
bM:
	m.StepsLeft = b - 1
	cm = Fn4605(m, ad)
	a = m.M
	b = m.StepsLeft
	cn = base.B2i32(cm == 0)
	if cm == 0 {
		aw = ad
		bv = cn
		goto bR
	}
	aT = cn
	goto bN
bO:
	m.StepsLeft = b - 1
	f5 = Fn9559(m, n)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		V = n
		W = ad
		X = aT
		Y = 3
		goto d
	}
	aU = f5
	goto bP
bQ:
	if aU == 0 {
		cp = aU
		cq = aT
		goto b0
	}
	aV = n
	goto h
bS:
	m.StepsLeft = b - 1
	f9 = Fn4610(m, n)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		V = n
		W = aw
		X = bv
		Y = 4
		goto d
	}
	ax = f9
	goto bT
bU:
	gc = base.B2i32(aw == ax)
	if aw == ax {
		aV = n
		goto h
	}
	bw = gc
	goto bV
bW:
	m.StepsLeft = b - 1
	ge = Fn9559(m, n)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		V = n
		W = bw
		X = ax
		Y = 5
		goto d
	}
	bx = ge
	goto bX
bY:
	co = gg
	goto bZ
b1:
	m.StepsLeft = b - 1
	gi = Fn9705(m, n)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		V = n
		W = cp
		X = cq
		Y = 6
		goto d
	}
	cr = gi
	goto b2
b3:
	cs = aV
	goto q
aj:
	m.StepsLeft = b - 1
	gx = Fn9672(m, E, bz)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		q = bz
		r = U
		s = e
		t = i
		u = j
		v = k
		w = l
		x = f
		y = 10
		goto a
	}
	goto ak
al:
	m.StepsLeft = b
	return 0
}
func Fn6440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c2, c3, c4, c5, c6, w, c7, c8, c9, da, db, dc, dd, q, E int32
	var bt, bu, aF, aG, aH, de, df, dg, dh, di, dj, dk, f, dl, dm, bv int32
	var Y, bw, d, dn, aI, bx, do, F, Z, by, dp, aJ, aK, aL, bz, aM int32
	var h, e, g, c, dq, bA, aN, dr, ds, dt, du, dv, aO, dw, dx, dy int32
	var r, bB, bC, dz, dA, dB, dC, dD, dE, dF, L, dG, dH, bD, aa, G int32
	var dI, dJ, dK, N, dL, bE, dM, bF, dN, dO, aP, dP, O, dQ, bG, dR int32
	var bH, dS, aQ, dT, ab, dU, dV, dW, bI, dX, dY, bJ, ac, bK, dZ, d0 int32
	var d1, bL, d2, ad, ae, af, d3, d4, d5, d6, d7, d8, aR, d9, ea, eb int32
	var bM, ec, aS, ed, bN, ag, P, ee, bO, ef, aT, eg, eh, ei, ej, ek int32
	var bP, el, em, s, Q, en, eo, ep, eq, er, es, et, aU, eu, aV, ev int32
	var ew, bQ, bR, bS, ex, ey, ez, bT, eA, eB, bU, ah, eC, bV, eD, bW int32
	var eE, t, eF, aW, eG, bX, bY, H, eH, bZ, b0, eI, eJ, eK, eL, eM int32
	var eN, b1, eO, eP, eQ, aX, b2, eR, u, eS, ai, eT, b3, aY, aj, eU int32
	var eV, eW, aZ, eX, b4, R, eY, ak, eZ, a0, e0, e1, e2, e3, e4, b5 int32
	var e5, e6, al, b6, e7, e8, e9, fa, fb, fc, fd, b7, fe, b8, x, b9 int32
	var ff, fg, fh, ca, fi, fj, a1, fk, cb, fl, fm, fn, fo, fp, fq, fr int32
	var cc, fs, ft, fu, cd, fv, ce, fw, am, fx, an, fy, fz, fA, fB, fC int32
	var a2, fD, fE, fF, S, cf, cg, fG, fH, fI, fJ, fK, fL, fM, T, fN int32
	var fO, ch, ci, y, cj, U, fP, fQ, fR, ck, fS, fT, a3, fU, ao, fV int32
	var V, fW, fX, cl, fY, ap, fZ, cm, f0, aq, f1, f2, f3, a4, f4, a5 int32
	var f5, f6, f7, ar, as, at, f8, f9, ga, gb, gc, gd, a6, ge, gf, gg int32
	var cn, gh, au, gi, gj, gk, I, gl, co, cp, cq, gm, cr, cs, ct, v int32
	var av, aw, gn, ax, ay, gp, cu, a7, a8, gq, gr, gs, gt, gu, gv, gw int32
	var gx, az, gy, gz, gA, gB, gC, gD, gE, gF, cv, cw, gG, gH, cx, gI int32
	var gJ, gK, gL, gM, gN, cy, gO, gP, gQ, gR, gS, cz, gT, cA, a9, z int32
	var gU, gV, aA, gW, cB, gX, gY, gZ, g0, g1, cC, g2, g3, A, cD, g4 int32
	var g5, g6, g7, g8, g9, ha, cE, hb, hc, ba, hd, he, bb, hf, cF, cG int32
	var hg, hh, cH, cI, hi, hj, hk, hl, hm, hn, ho, cJ, hp, hq, hr, cK int32
	var hs, W, ht, cL, hu, J, hv, hw, hx, K, hy, hz, cM, hA, bc, hB int32
	var hC, hD, hE, hF, bd, hG, hH, hI, X, cN, cO, hJ, hK, hL, hM, hN int32
	var hO, hP, cP, hQ, cQ, hR, aB, aC, hS, cR, be, hT, hU, B, hV, bf int32
	var cS, hW, cT, cU, hX, hY, hZ, h0, h1, h2, bg, h3, h4, h5, cV, h6 int32
	var cW, cX, bh, h7, aD, bi, bj, bk, bl, bm, h8, h9, ia, ib, ic, id int32
	var bn, ie, ig, ih, aE, bo, bp, ii, ij, ik, il, im, in, io, bq, ip int32
	var cY, iq, ir, br, is, cZ, it, iu, c0, c1, iv, iw, ix, iy, iz, iA int32
	var bs, iB, iC, iD, iE, iF, i, j, k, l, n, o, p, iG, iH, iI int32
	var iJ, iK, iL, C, iM, iN, iO int32
	D = 0
	c2 = m.G1
	if c2 == 2 {
		goto u
	}
	q = l0
	E = l1
	bt = l2
	bu = D
	aF = D
	aG = D
	aH = D
v:
	de = m.G1
	if de == 2 {
		goto w
	}
	f = D
x:
	dl = m.G1
	if dl == 0 {
		goto y
	}
	Y = bt
	bw = D
	d = bu
z:
	dn = m.G1
	if dn == 0 {
		goto A
	}
	aM = E
	h = Y
	e = aF
	g = aG
	c = aH
B:
	dq = m.G1
	bA = 0
	if base.B2i32(dq == bA)|base.B2i32(f == bA) != 0 {
		goto C
	}
	aS = q
D:
	ed = m.G1
	if ed == 0 {
		goto E
	}
	ag = aS
	P = aM
F:
	ee = m.G1
	if P != 0 {
		goto G
	}
	bO = 1
H:
	if bO == 0 {
		v = ag
		av = P
		aw = h
		goto e
	}
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(f == 1) != 0 {
		goto I
	}
	u = ag
J:
	eS = m.G1
	if eS != 0 {
		goto K
	}
	ai = base.B2i32(u == 2)
L:
	eT = m.G1
	if eT == 0 {
		goto M
	}
	aj = ai
N:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(f == 2) != 0 {
		goto O
	}
	aZ = u
P:
	eX = m.G1
	if eX == 0 {
		v = aZ
		av = aj
		aw = h
		goto e
	}
	b4 = aZ
	R = aj
Q:
	eY = m.G1
	if eY != 0 {
		goto R
	}
	ak = d + 8
S:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(f == 3) != 0 {
		goto T
	}
	ce = ak
U:
	fw = m.G1
	if fw != 0 {
		goto V
	}
	am = d + 8
W:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
	au = am
Y:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	I = au
aa:
	gl = m.G1
	if gl == 0 {
		goto ab
	}
	cr = I
	cs = R
	ct = h
ac:
	v = cr
	av = cs
	aw = ct
e:
	gn = m.G1
	if gn == 0 {
		goto ad
	}
	ax = av
	ay = aw
ae:
	gp = m.G1
	if gp == 0 {
		goto af
	}
	a8 = ax
ag:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
	cA = ay
ai:
	a9 = a8
	z = cA
g:
	gU = m.G1
	if gU == 0 {
		goto aj
	}
	aA = a9
ak:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
	W = g
am:
	ht = m.G1
	if ht == 0 {
		goto an
	}
	J = aA
ao:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(f == 8) != 0 {
		goto ap
	}
	K = v
aq:
	hy = m.G1
	hz = m.G1
	if hz != 0 {
		goto ar
	}
	cM = base.B2i32(1073741823 < uint32(K))
as:
	if hy|cM != 0 {
		goto at
	}
	cX = 1
	bh = K<<(uint(cX)%32) | cX
au:
	h7 = m.G1
	if h7 == 0 {
		goto av
	}
	aD = bh
	bi = J
	bj = z
	bk = e
	bl = W
	bm = c
h:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(f == 10) != 0 {
		goto aw
	}
ax:
	iF = m.G1
	if iF == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 28
	c6 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(w)))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	da = *(*int32)(unsafe.Add(a, uint32(w)+12))
	db = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(w)+24))
	q = c7
	E = c8
	bt = c9
	bu = da
	aF = dd
	aG = db
	aH = dc
	goto v
a:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = p
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = l
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 28
	m.StepsLeft = b
	return 0
w:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	f = dk
	goto x
y:
	dm = m.G0
	bv = dm - 16
	m.G0 = bv
	Y = 1
	bw = base.B2i32(q <= 0)
	d = bv
	goto z
A:
	if bw != 0 {
		aD = q
		bi = E
		bj = Y
		bk = aF
		bl = aG
		bm = aH
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI
	bx = 2
	if q != 1 {
		goto az
	}
	F = Y
	Z = bx
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	if uint32(q) <= uint32(F) {
		goto aB
	}
	by = F << 2
	dp = *(*int32)(unsafe.Add(a, uint32(by+E)))
	aJ = by
	aK = F + 1
	aL = dp
aC:
	bz = base.B2i32(q != aK)
	if q != aK {
		aD = q
		bi = bz
		bj = aJ
		bk = aI
		bl = Z
		bm = aL
		goto h
	}
	aM = bz
	h = aJ
	e = aI
	g = Z
	c = aL
	goto B
az:
	do = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = 2
	Z = do
	goto aA
aB:
	aJ = F
	aK = F
	aL = bx
	goto aC
C:
	aN = 0
	dr = m.G1
	if dr == 2 {
		goto aD
	}
	r = e
	bB = aN
	bC = aN
aE:
	dz = m.G1
	if dz == 2 {
		goto aF
	}
	L = aN
aG:
	dG = m.G1
	if dG == 0 {
		goto aH
	}
	aa = bB
	G = bC
aI:
	dI = m.G1
	if dI == 0 {
		goto aJ
	}
	N = aa
aK:
	dL = m.G1
	if N != 0 {
		goto aL
	}
	bE = 1
aM:
	if bE != 0 {
		goto aN
	}
	O = N
aO:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(L == 1) != 0 {
		goto aP
	}
	aQ = r
aQ:
	dT = m.G1
	if dT == 0 {
		goto aR
	}
	ab = aQ
aS:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(L == 2) != 0 {
		goto aT
	}
	bI = ab
aU:
	dX = m.G1
	if dX == 0 {
		goto aV
	}
	bJ = bI
aW:
	ac = bJ
	bK = O
aX:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(L == 3) != 0 {
		goto aY
	}
	bL = ac
aZ:
	d2 = m.G1
	if d2 == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ec = m.G1
	if ec == 1 {
		i = q
		j = aM
		k = h
		l = e
		n = g
		o = c
		p = 0
		goto a
	}
	aS = bM
	goto D
aD:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 12
	dv = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(aO)))
	dx = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	r = dw
	bB = dy
	bC = dx
	goto aE
c:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = af
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ad
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = G
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 12
	bM = 0
	goto i
aF:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	L = dF
	goto aG
aH:
	dH = m.G0
	bD = dH - 16
	m.G0 = bD
	aa = base.B2i32(r == 0)
	G = bD
	goto aI
aJ:
	if aa != 0 {
		goto j
	}
	if r&3 != 0 {
		goto j
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if dJ&31 == 5 {
		ac = r
		bK = aa
		goto aX
	}
j:
	dK = *(*int32)(unsafe.Add(a, _consts[58]))
	N = dK
	goto aK
aL:
	bE = dL
	goto aM
aN:
	dM = m.G1
	bF = 0
	if base.B2i32(dM == bF)|base.B2i32(L == bF) != 0 {
		goto a1
	}
	aP = N
a2:
	dP = m.G1
	if dP == 0 {
		goto a3
	}
a4:
	O = aP
	goto aO
a1:
	m.StepsLeft = b - 1
	dN = Fn10011(m, 25246870, 7)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		ad = r
		ae = N
		af = 0
		goto c
	}
	aP = dN
	goto a2
a3:
	*(*int32)(unsafe.Add(a, _consts[58])) = aP
	goto a4
aP:
	bG = 0
	m.StepsLeft = b - 1
	dR = Fn11080(m, r, O, bG, bG, r)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dS = m.G1
	if dS == bH {
		ad = r
		ae = O
		af = bH
		goto c
	}
	aQ = dR
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aQ
	ab = G + 12
	goto aS
aT:
	m.StepsLeft = b - 1
	dV = Fn9633(m, ab)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		ad = ab
		ae = O
		af = 2
		goto c
	}
	bI = dV
	goto aU
aV:
	dY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bJ = dY
	goto aW
aY:
	m.StepsLeft = b - 1
	d0 = Fn5444(m, ac)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		ad = ac
		ae = bK
		af = 3
		goto c
	}
	bL = d0
	goto aZ
a0:
	m.G0 = G + 16
	bM = bL
	goto i
E:
	bN = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bN))) = aS
	ag = 67108864
	P = base.B2i32(g == 2)
	goto F
G:
	bO = ee
	goto H
I:
	aT = 0
	eg = m.G1
	if eg == 2 {
		goto a5
	}
	s = g
	Q = 25178178
a6:
	en = m.G1
	if en == 2 {
		goto a7
	}
	aU = aT
a8:
	eu = m.G1
	if eu != 0 {
		goto a9
	}
	aV = s & 1
ba:
	ev = m.G1
	if ev != 0 {
		goto bb
	}
	if aV != 0 {
		H = s
		goto b
	}
	if s == 0 {
		goto k
	}
	if s&2 != 0 {
		goto k
	}
	ew = *(*int32)(unsafe.Add(a, uint32(s)))
	if ew&31 == 10 {
		H = s
		goto b
	}
k:
	m.StepsLeft = b - 1
	bQ = Fn7682(m, Q)
	a = m.M
	b = m.StepsLeft
	bR = bQ
	bS = base.B2i32(11 < uint32(bQ))
bc:
	ex = m.G1
	if bS|ex == 0 {
		goto bd
	}
	ez = m.G1
	bT = 0
	if base.B2i32(ez == bT)|base.B2i32(aU == bT) != 0 {
		goto be
	}
	bU = Q
bf:
	ah = bU
bg:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(aU == 1) != 0 {
		goto bh
	}
	t = ah
bi:
	eF = m.G1
	if eF == 0 {
		goto bj
	}
	bY = s
bk:
	H = bY
b:
	eH = m.G1
	if eH == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b2 = 1
	eR = m.G1
	if eR == b2 {
		i = ag
		j = P
		k = h
		l = e
		n = g
		o = c
		p = b2
		goto a
	}
	u = aX
	goto J
a5:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 8
	ek = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(bP)))
	em = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	s = el
	Q = em
	goto a6
l:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = b0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = s
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = bZ
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 8
	aX = 0
	goto f
a7:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aU = et
	goto a8
a9:
	aV = aT
	goto ba
bb:
	bR = aV
	bS = aT
	goto bc
bd:
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<3)+uint32(_consts[59]))))
	ah = ey
	goto bg
be:
	m.StepsLeft = b - 1
	eA = Fn10012(m, Q)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bZ = Q
		b0 = 0
		goto l
	}
	bU = eA
	goto bf
bh:
	bV = 0
	m.StepsLeft = b - 1
	eD = Fn11079(m, s, ah, bV, bV)
	a = m.M
	b = m.StepsLeft
	bW = 1
	eE = m.G1
	if eE == bW {
		bZ = ah
		b0 = bW
		goto l
	}
	t = eD
	goto bi
bj:
	aW = 2
	if t == 10 {
		H = aW
		goto b
	}
	if t&1 != 0 {
		goto bm
	}
	if t == 0 {
		H = aW
		goto b
	}
	if t&2 != 0 {
		H = aW
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(t)))
	if eG&31 != 10 {
		goto bn
	}
	bX = t
bo:
	bY = bX
	goto bk
bm:
	aX = t
	goto f
bn:
	bX = 2
	goto bo
bl:
	aX = H
	goto f
K:
	ai = P
	goto L
M:
	if ai != 0 {
		b4 = u
		R = ai
		goto Q
	}
	b3 = 0
	aY = base.B2i32(u&1 == b3)
	if aY != b3 {
		aj = aY
		goto N
	}
	v = u >> 1
	av = aY
	aw = h
	goto e
O:
	m.StepsLeft = b - 1
	eV = Fn7468(m, u)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		i = u
		j = aj
		k = h
		l = e
		n = g
		o = c
		p = 2
		goto a
	}
	aZ = eV
	goto P
R:
	ak = b4
	goto S
T:
	a0 = 0
	e0 = m.G1
	if e0 == 2 {
		goto bp
	}
	al = ak
	b6 = a0
bq:
	e7 = m.G1
	if e7 == 2 {
		goto br
	}
	b7 = a0
bs:
	fe = m.G1
	if fe == 0 {
		goto bt
	}
	x = b6
	b9 = a0
bu:
	ff = m.G1
	if ff == 0 {
		goto bv
	}
bw:
	fh = m.G1
	ca = 0
	if base.B2i32(fh == ca)|base.B2i32(b7 == ca) != 0 {
		goto bx
	}
	a1 = x
by:
	fk = m.G1
	if fk == 0 {
		goto bz
	}
bA:
	cb = a1
bB:
	fl = m.G1
	if fl == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fv = m.G1
	if fv == 1 {
		i = ak
		j = R
		k = h
		l = e
		n = g
		o = c
		p = 3
		goto a
	}
	ce = cd
	goto U
bp:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 8
	e4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(b5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	al = e5
	b6 = e6
	goto bq
bD:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = al
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = x
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 8
	cd = 0
	goto m
br:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	b7 = fd
	goto bs
bt:
	b8 = *(*int32)(unsafe.Add(a, uint32(al)))
	x = b8
	b9 = base.B2i32(b8 == 0)
	goto bu
bv:
	if b9 != 0 {
		goto n
	}
	if x&3 != 0 {
		goto n
	}
	fg = *(*int32)(unsafe.Add(a, uint32(x)))
	if fg&31 == 5 {
		cb = x
		goto bB
	}
n:
	goto bw
bx:
	m.StepsLeft = b - 1
	fi = Fn7683(m, x, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto bD
	}
	a1 = fi
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(al))) = a1
	goto bA
bC:
	cd = cb
	goto m
V:
	am = ce
	goto W
X:
	an = 0
	fy = m.G1
	if fy == 2 {
		goto bE
	}
	S = am
	cf = an
	cg = an
bF:
	fG = m.G1
	if fG == 2 {
		goto bG
	}
	T = an
bH:
	fN = m.G1
	if fN == 0 {
		goto bI
	}
	y = cf
	cj = an
	U = cg
bJ:
	fP = m.G1
	if fP == 0 {
		goto bK
	}
bL:
	fR = m.G1
	ck = 0
	if base.B2i32(fR == ck)|base.B2i32(T == ck) != 0 {
		goto bM
	}
	a3 = y
bN:
	fU = m.G1
	if fU == 0 {
		goto bO
	}
bP:
	ao = a3
bQ:
	fV = m.G1
	if fV != 0 {
		goto bR
	}
	V = U + 12
bS:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(T == 1) != 0 {
		goto bT
	}
	ap = ao
bU:
	fZ = m.G1
	if fZ == 0 {
		goto bV
	}
	aq = ap
bW:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(T == 2) != 0 {
		goto bX
	}
bY:
	f3 = m.G1
	if f3 == 0 {
		goto bZ
	}
	a4 = aq
b0:
	f4 = m.G1
	if f4 == 0 {
		goto b1
	}
	a5 = a4
b2:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(T == 3) != 0 {
		goto b3
	}
b4:
	f7 = m.G1
	if f7 == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gh = m.G1
	if gh == 1 {
		i = am
		j = R
		k = h
		l = e
		n = g
		o = c
		p = 4
		goto a
	}
	au = cn
	goto Y
bE:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 12
	fC = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(a2)))
	fE = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	S = fD
	cf = fE
	cg = fF
	goto bF
d:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = at
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ar
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = U
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 12
	cn = 0
	goto o
bG:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	T = fM
	goto bH
bI:
	fO = m.G0
	ch = fO - 16
	m.G0 = ch
	ci = *(*int32)(unsafe.Add(a, uint32(S)))
	y = ci
	cj = base.B2i32(ci == 0)
	U = ch
	goto bJ
bK:
	if cj != 0 {
		goto p
	}
	if y&3 != 0 {
		goto p
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if fQ&31 == 5 {
		ao = y
		goto bQ
	}
p:
	goto bL
bM:
	m.StepsLeft = b - 1
	fS = Fn7683(m, y, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		ar = S
		as = y
		at = 0
		goto d
	}
	a3 = fS
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(S))) = a3
	goto bP
bR:
	V = S
	goto bS
bT:
	m.StepsLeft = b - 1
	fX = Fn9643(m, ao, V)
	a = m.M
	b = m.StepsLeft
	cl = 1
	fY = m.G1
	if fY == cl {
		ar = V
		as = ao
		at = cl
		goto d
	}
	ap = fX
	goto bU
bV:
	if ap != 0 {
		a4 = ap
		goto b0
	}
	cm = *(*int32)(unsafe.Add(a, _consts[48]))
	f0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if f0 != 0 {
		a5 = cm
		goto b2
	}
	aq = cm
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn5083(m, aq, 25258371, 0)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		ar = V
		as = aq
		at = 2
		goto d
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	m.G0 = U + 16
	cn = a4
	goto o
b3:
	m.StepsLeft = b - 1
	Fn5083(m, a5, 25221297, 0)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		ar = V
		as = a5
		at = 3
		goto d
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	gj = Fn6375(m, au)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		i = au
		j = R
		k = h
		l = e
		n = g
		o = c
		p = 5
		goto a
	}
	I = gj
	goto aa
ab:
	co = I << 4
	cp = co & 16384
	cq = I<<5&4096 | (co&32768 | int32(uint32(I)>>6)&1) | cp
	gm = *(*int32)(unsafe.Add(a, uint32(I&3<<2)+uint32(_consts[60])))
	cr = cq | gm
	cs = cq
	ct = cp
	goto ac
ad:
	ax = base.B2i32(c == 2)
	ay = 438
	goto ae
af:
	if ax != 0 {
		a9 = ax
		z = ay
		goto g
	}
	cu = 0
	a7 = base.B2i32(c&1 == cu)
	if a7 != cu {
		a8 = a7
		goto ag
	}
	a9 = a7
	z = c >> 1
	goto g
ah:
	gr = m.G1
	if gr == 2 {
		goto b6
	}
	az = c
b7:
	gy = m.G1
	gz = m.G1
	if gz == 2 {
		goto b8
	}
	cv = 0
b9:
	if base.B2i32(gy == 0)|base.B2i32(cv == 0) != 0 {
		goto ca
	}
	cx = az
cb:
	gI = m.G1
	if gI == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gT = m.G1
	if gT == 1 {
		i = v
		j = a8
		k = ay
		l = e
		n = g
		o = c
		p = 6
		goto a
	}
	cA = cz
	goto ai
b6:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	az = gx
	goto b7
cd:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = cw
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + cy
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = az
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + cy
	cz = 0
	goto q
b8:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	cv = gF
	goto b9
ca:
	cw = 0
	m.StepsLeft = b - 1
	gG = Fn7494(m, az, cw)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		goto cd
	}
	cx = gG
	goto cb
cc:
	cz = cx
	goto q
aj:
	gV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = gV
	goto ak
al:
	cB = 0
	gX = m.G1
	if gX == 2 {
		goto ce
	}
	A = aA
	cD = cB
cf:
	g4 = m.G1
	if g4 == 2 {
		goto cg
	}
	cE = cB
ch:
	hb = m.G1
	if hb == 0 {
		goto ci
	}
	ba = cD
cj:
	hd = m.G1
	if hd == 0 {
		goto ck
	}
	bb = ba
cl:
	hf = m.G1
	cF = 0
	if base.B2i32(hf == cF)|base.B2i32(cE == cF) != 0 {
		goto cm
	}
	cH = A
cn:
	cI = cH
co:
	hi = m.G1
	if hi == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hs = m.G1
	if hs == 1 {
		i = v
		j = aA
		k = z
		l = e
		n = g
		o = c
		p = 7
		goto a
	}
	W = cK
	goto am
ce:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 8
	g1 = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(cC)))
	g3 = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	A = g2
	cD = g3
	goto cf
cq:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = 0
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = A
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = bb
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 8
	cK = 0
	goto r
cg:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	cE = ha
	goto ch
ci:
	hc = *(*int32)(unsafe.Add(a, uint32(A)))
	ba = base.B2i32(hc&18432 == 2048)
	goto cj
ck:
	if ba != 0 {
		cI = A
		goto co
	}
	m.StepsLeft = b - 1
	he = Fn7640(m, A)
	a = m.M
	b = m.StepsLeft
	bb = he
	goto cl
cm:
	cG = 1
	m.StepsLeft = b - 1
	hg = Fn9545(m, bb, A, cG)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == cG {
		goto cq
	}
	cH = hg
	goto cn
cp:
	cK = cI
	goto r
an:
	cL = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(cL))) = W
	hu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = hu
	goto ao
ap:
	m.StepsLeft = b - 1
	hw = Fn6419(m, J, v, z)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		i = v
		j = J
		k = z
		l = e
		n = W
		o = c
		p = 8
		goto a
	}
	K = hw
	goto aq
ar:
	cM = J
	goto as
at:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(f == 9) != 0 {
		goto cr
	}
	cW = K
cs:
	bh = cW
	goto au
cr:
	bc = 0
	hB = m.G1
	if hB == 2 {
		goto ct
	}
	X = K
	cN = bc
	cO = bc
cu:
	hJ = m.G1
	if hJ == 2 {
		goto cv
	}
	cP = bc
cw:
	hQ = m.G1
	if hQ == 0 {
		goto cx
	}
	aB = cN
	aC = cO
cy:
	hS = m.G1
	cR = 0
	if base.B2i32(hS == cR)|base.B2i32(cP == cR) != 0 {
		goto cz
	}
	B = aB
cA:
	hV = m.G1
	if hV == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	h6 = m.G1
	if h6 == 1 {
		i = K
		j = J
		k = z
		l = e
		n = W
		o = c
		p = 9
		goto a
	}
	cW = cV
	goto cs
ct:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 12
	hF = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(bd)))
	hH = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	X = hG
	cN = hH
	cO = hI
	goto cu
cC:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = 0
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = X
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = aC
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 12
	cV = 0
	goto s
cv:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	cP = hP
	goto cw
cx:
	cQ = X >> 31
	hR = *(*int32)(unsafe.Add(a, _consts[61]))
	aB = hR
	aC = cQ ^ X - cQ
	goto cy
cz:
	be = 1
	m.StepsLeft = b - 1
	hT = Fn4221(m, aB, be, be)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == be {
		goto cC
	}
	B = hT
	goto cA
cB:
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if bf&16384 != 0 {
		goto cD
	}
	hW = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = aC
	cT = bf
	cU = 1
cE:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = cU
	if X < 0 {
		goto cF
	}
cG:
	cV = B
	goto s
cD:
	cS = bf&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	cT = cS
	cU = aC
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(B))) = cT & -8193
	goto cG
av:
	m.G0 = d + 16
	m.StepsLeft = b
	return bh
aw:
	h9 = m.G1
	if h9 == 2 {
		goto cH
	}
	aE = aD
	bo = 1
	bp = 3
cI:
	ii = m.G1
	if ii == 2 {
		goto cJ
	}
	bq = 0
cK:
	ip = m.G1
	cY = 0
	if base.B2i32(ip == cY)|base.B2i32(bq == cY) != 0 {
		goto cL
	}
	br = aE
cM:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(bq == 1) != 0 {
		goto cN
	}
cO:
	iu = m.G1
	if iu == 0 {
		goto cP
	}
cQ:
	iE = m.G1
	if iE == 1 {
		i = aD
		j = bi
		k = bj
		l = bk
		n = bl
		o = bm
		p = 10
		goto a
	}
	goto ax
cH:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 12
	id = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(bn)))
	ig = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	aE = ie
	bo = ig
	bp = ih
	goto cI
t:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = c1
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = c0
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = bp
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 12
	goto cQ
cJ:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	bq = io
	goto cK
cL:
	m.StepsLeft = b - 1
	iq = Fn10865(m, aE, bo, bp)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		c0 = aE
		c1 = 0
		goto t
	}
	br = iq
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn5257(m, br)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	it = m.G1
	if it == cZ {
		c0 = br
		c1 = cZ
		goto t
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, a8, a9, ba, bb, bc, g, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var b, aj, F, ak, al, am, an, ao, ap, bm, bn, bo, bp, bq, br, bs int32
	var i, bt, bu, aq, ar, U, as, bv, at, V, bw, W, au, av, bx, aw int32
	var ax, ay, k, az, w, X, G, x, d, l, aA, by, H, bz, aB, bA int32
	var bB, aC, bC, bD, aD, aE, bE, aF, aG, aH, u, e, aI, bF, I, bG int32
	var aJ, bH, J, Y, bI, Z, bJ, bK, aK, bL, aL, aM, aN, y, j, aa int32
	var bM, aO, bN, bO, K, z, A, L, bP, bQ, bR, ab, bS, N, ac, aP int32
	var aQ, bT, bU, bV, aR, aS, aT, B, O, C, D, ad, bW, bX, E, bY int32
	var aU, bZ, b0, b1, b2, P, b3, b4, aV, aW, ae, af, ag, b5, b6, Q int32
	var R, b7, b8, aX, b9, ca, cb, cc, cd, aY, ce, cf, S, aZ, cg, ch int32
	var ci, cj, ck, cl, cm, a0, cn, co, T, cp, a1, ah, cq, cr, v, cs int32
	var a2, ct, a3, cu, cv, cw, cx, cy, cz, a4, cA, cB, cC, a5, cD, a6 int32
	var a7, ai, cE, cF, cG, cH, n, o, p, q, r, s, t, cI, cJ, cK int32
	var cL, cM, cN, h, cO, cP, cQ int32
	_, _ = bZ, cF
	f = 0
	a8 = m.G1
	if a8 == 2 {
		goto e
	}
	b = l0
	aj = l1
	F = l2
	ak = f
	al = f
	am = f
	an = f
	ao = f
	ap = f
f:
	bm = m.G1
	if bm == 2 {
		goto g
	}
	i = f
h:
	bt = m.G1
	if bt == 0 {
		goto i
	}
	k = aj
	az = f
	w = ak
	X = al
	G = am
	x = an
	d = ao
	l = ap
	aA = f
j:
	by = m.G1
	if by == 0 {
		goto k
	}
	H = X
l:
	bz = m.G1
	aB = 0
	if base.B2i32(bz == aB)|base.B2i32(i == aB) != 0 {
		goto m
	}
	aC = w
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	aF = aC
	aG = H
	aH = x
p:
	u = aF
	e = aG
	aI = aH
q:
	bF = m.G1
	if bF != 0 {
		goto r
	}
	I = base.B2i32(l == 0)
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	J = k
	Y = I
u:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	aK = J
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	K = b
	z = aK
	A = u
	L = Y
y:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
	ab = K
A:
	bS = m.G1
	if bS == 0 {
		aV = ab
		aW = z
		ae = A
		af = L
		ag = l
		goto B
	}
	N = ab
	ac = z
	aP = A
	aQ = L
C:
	bT = m.G1
	if bT != 0 {
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	bV = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if bV != 0 {
		goto E
	}
	aR = -128
F:
	aS = int32(uint32(bU)>>5) & 64
	aT = aR | ac
G:
	B = N
	O = ac
	C = aP
	D = aS
	ad = aT
H:
	bW = m.G1
	if bW == 0 {
		goto I
	}
	E = ad
J:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
L:
	b1 = m.G1
	if b1 == 0 {
		goto M
	}
	P = O
N:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 4) != 0 {
		goto O
	}
P:
	aV = B
	aW = P
	ae = C
	af = E
	ag = D
B:
	b5 = m.G1
	if b5 == 0 {
		goto Q
	}
	Q = aV
	R = aW
R:
	b7 = m.G1
	if b7|R != 0 {
		goto S
	}
	a7 = 1
	ai = e<<(uint(a7)%32) | a7
T:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
V:
	cH = m.G1
	if cH == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 36
	bc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b = bd
	aj = be
	F = bf
	ak = bh
	al = bg
	am = bl
	an = bi
	ao = bj
	ap = bk
	goto f
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = t
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = G
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 36
	m.StepsLeft = c
	return 0
g:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	i = bs
	goto h
i:
	bu = m.G0
	aq = bu - 16
	m.G0 = aq
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	U = 0
	as = base.B2i32(b == U) | base.B2i32(b&3 != U)
	if as == U {
		goto X
	}
	at = 1
	V = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(V) <= 5)&(int32(base.Ui32(int32(43))>>(uint(V)%32))&at) == 0 {
		W = b&at | 20
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[62])))
	W = bw
c:
	au = 12
	av = ar + au
	bx = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(bx)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+au)))
	ay = ax & 3
	k = W
	az = base.B2i32(ay == 0)
	w = aw
	X = ax
	G = ar
	x = av
	d = aq
	l = as
	aA = ay
	goto j
X:
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	W = bv & 31
	goto c
k:
	if az != 0 {
		u = w
		e = X
		aI = x
		goto q
	}
	H = 4 - aA
	goto l
m:
	m.StepsLeft = c - 1
	bA = Fn9583(m, w, 27755511, H)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		n = b
		o = k
		p = w
		q = H
		r = x
		s = l
		t = 0
		goto a
	}
	aC = bA
	goto n
o:
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	aD = *(*int32)(unsafe.Add(a, uint32(bD)))
	aE = aD + 12
	bE = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = aD
	aG = bE
	aH = aE
	goto p
r:
	I = aI
	goto s
t:
	if I != 0 {
		N = b
		ac = k
		aP = u
		aQ = I
		goto C
	}
	aJ = base.B2i32(b&255 != 14)
	if aJ != 0 {
		bH = k | 224
		*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(bH)
		J = d + 9
		Y = aJ
		goto u
	}
	B = b
	O = k
	C = u
	D = 64
	ad = k
	goto H
v:
	Z = 1
	m.StepsLeft = c - 1
	bJ = Fn9583(m, u, J, Z)
	a = m.M
	c = m.StepsLeft
	bK = m.G1
	if bK == Z {
		n = b
		o = J
		p = u
		q = e
		r = Y
		s = l
		t = Z
		goto a
	}
	aK = bJ
	goto w
x:
	if uint32(b) < 128 {
		y = b
		j = 0
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(b)
	aL = int32(uint32(b) >> 8)
	if uint32(b) < 16384 {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(aL)
	aM = int32(uint32(b) >> 16)
	if uint32(b) < 2097152 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aM)
	aN = int32(uint32(b) >> 24)
	if uint32(b) < 268435456 {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(aN)
	y = 0
	j = 4
b:
	aa = 1
	bM = (y<<(uint(aa)%32) | aa) << (uint(j) % 32)
	*(*uint8)(unsafe.Add(a, uint32(d-j+14))) = uint8(bM)
	aO = j ^ -1
	bN = *(*int32)(unsafe.Add(a, uint32(G+12)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	K = bO
	z = aO + d + 15
	A = j + aa
	L = aO
	goto y
Y:
	y = aL
	j = 1
	goto b
Z:
	y = aM
	j = 2
	goto b
aa:
	y = aN
	j = 3
	goto b
z:
	m.StepsLeft = c - 1
	bQ = Fn9583(m, K, z, A)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		n = K
		o = z
		p = A
		q = e
		r = L
		s = l
		t = 2
		goto a
	}
	ab = bQ
	goto A
D:
	aS = l
	aT = aQ
	goto G
E:
	aR = 0
	goto F
I:
	bX = ad | D
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(bX)
	E = d + 15
	goto J
K:
	aU = 1
	m.StepsLeft = c - 1
	bZ = Fn9583(m, C, E, aU)
	a = m.M
	c = m.StepsLeft
	b0 = m.G1
	if b0 == aU {
		n = B
		o = O
		p = C
		q = e
		r = E
		s = D
		t = 3
		goto a
	}
	goto L
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[63])))
	P = b2
	goto N
O:
	m.StepsLeft = c - 1
	m.T0[P].(func(*base.Module, int32, int32))(m, G, B)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		n = B
		o = P
		p = C
		q = e
		r = E
		s = D
		t = 4
		goto a
	}
	goto P
Q:
	b6 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	Q = b6
	R = base.B2i32(1073741823 < uint32(e))
	goto R
S:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 5) != 0 {
		goto ab
	}
	a6 = e
ac:
	ai = a6
	goto T
ab:
	aX = 0
	b9 = m.G1
	if b9 == 2 {
		goto ad
	}
	S = e
	aZ = aX
ae:
	cg = m.G1
	if cg == 2 {
		goto af
	}
	a0 = aX
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
	T = aZ
ai:
	cp = m.G1
	a1 = 0
	if base.B2i32(cp == a1)|base.B2i32(a0 == a1) != 0 {
		goto aj
	}
	v = T
ak:
	cs = m.G1
	if cs == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cD = m.G1
	if cD == 1 {
		n = Q
		o = R
		p = ae
		q = e
		r = af
		s = ag
		t = 5
		goto a
	}
	a6 = a5
	goto ac
ad:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aY)))
	cf = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	S = ce
	aZ = cf
	goto ae
am:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = S
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = T
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	a5 = 0
	goto d
af:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	a0 = cm
	goto ag
ah:
	co = *(*int32)(unsafe.Add(a, _consts[61]))
	T = co
	goto ai
aj:
	ah = 1
	m.StepsLeft = c - 1
	cq = Fn4221(m, T, ah, ah)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == ah {
		goto am
	}
	v = cq
	goto ak
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a2&16384 != 0 {
		goto an
	}
	ct = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = S
	a3 = 1
ao:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = a3
	a5 = v
	goto d
an:
	*(*int32)(unsafe.Add(a, uint32(v))) = a2&-16744449 | 32768
	a3 = S
	goto ao
U:
	m.StepsLeft = c - 1
	cF = Fn4031(m, Q, ai)
	a = m.M
	c = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		n = Q
		o = R
		p = ae
		q = ai
		r = af
		s = ag
		t = 6
		goto a
	}
	goto V
W:
	m.G0 = d + 16
	m.StepsLeft = c
	return 0
}
func Fn6910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, df, dg, dh, di, dj, z, dk, dl, dm, dn, do, dp, dq, dr, d int32
	var c, e, bT, bU, bV, bW, bX, ds, dt, du, dv, dw, dx, dy, f, dz int32
	var dA, bY, aY, aZ, dB, dC, bZ, ah, ai, F, A, aj, dD, b0, dE, dF int32
	var dG, dH, dI, b1, dJ, dK, ak, a0, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var b2, dT, dU, b3, dV, dW, dX, dY, dZ, d0, d1, b4, d2, d3, d4, b5 int32
	var d5, a1, d6, d7, al, u, g, d8, b6, d9, ea, b7, a2, U, eb, V int32
	var ec, ed, ee, ef, eg, O, eh, ei, ej, ek, el, em, am, an, ao, b8 int32
	var a3, b9, en, eo, ep, eq, er, es, et, W, eu, ev, ap, aq, X, ew int32
	var ca, ex, ey, ar, ez, as, eA, cb, cc, Y, eB, a4, eC, eD, a5, eE int32
	var eF, cd, eG, a6, eH, at, eI, eJ, eK, au, eL, P, ce, eM, eN, eO int32
	var av, eP, aw, ax, ay, eQ, eR, eS, eT, eU, eV, Q, eW, eX, eY, cf int32
	var cg, eZ, Z, e0, ch, az, G, e1, a7, e2, e3, e4, e5, e6, R, e7 int32
	var e8, e9, fa, fb, fc, a8, a9, ba, aA, ci, cj, fd, fe, ff, fg, fh int32
	var fi, fj, ck, fk, fl, bb, cl, bc, bd, fm, cm, fn, fo, cn, fp, fq int32
	var fr, fs, ft, fu, fv, S, fw, fx, fy, co, fz, h, fA, fB, be, aa int32
	var r, fC, fD, fE, ab, fF, fG, fH, bf, fI, cp, bg, aB, bh, bi, fJ int32
	var cq, fK, fL, fM, fN, fO, bj, fP, fQ, fR, bk, bl, bm, fS, fT, fU int32
	var fV, fW, fX, fY, fZ, cr, f0, f1, B, f2, f3, f4, f5, f6, f7, f8 int32
	var bn, f9, ga, gb, cs, gc, bo, gd, H, I, J, K, L, ge, gf, gg int32
	var ct, cu, cv, s, v, t, C, gh, aC, gi, cw, cx, cy, cz, gj, gk int32
	var gl, ac, gm, bp, gn, gp, gq, gr, gs, bq, gt, gu, gv, aD, br, cA int32
	var gw, gx, gy, gz, gA, gB, gC, bs, gD, gE, aE, gF, cB, gG, gH, aF int32
	var gI, gJ, cC, gK, gL, cD, cE, gM, gN, gO, gP, gQ, gR, bt, gS, gT int32
	var gU, cF, gV, D, gW, gX, gY, bu, gZ, bv, g0, g1, g2, g3, g4, bw int32
	var g5, g6, g7, bx, w, cG, g8, g9, ha, hb, hc, hd, he, by, hf, hg int32
	var bz, cH, aG, hh, hi, hj, cI, hk, hl, bA, hm, aH, hn, ho, cJ, hp int32
	var cK, hq, cL, cM, hr, hs, ht, hu, hv, hw, bB, hx, hy, hz, cN, hA int32
	var cO, hB, hC, ad, hD, cP, hE, hF, hG, hH, hI, bC, hJ, hK, hL, bD int32
	var bE, cQ, hM, hN, hO, hP, hQ, hR, hS, bF, hT, hU, ae, hV, aI, aJ int32
	var hW, cR, hX, hY, cS, hZ, aK, h0, bG, h1, h2, cT, h3, cU, cV, h4 int32
	var h5, h6, h7, h8, h9, bH, ia, ib, ic, cW, id, T, ie, ig, ih, aL int32
	var ii, ij, ik, il, im, in, bI, io, ip, iq, aM, bJ, bK, ir, is, it int32
	var iu, iv, iw, ix, bL, iy, cX, iz, iA, iB, cY, iC, iD, cZ, iE, iF int32
	var iG, iH, iI, iJ, bM, iK, iL, iM, iN, iO, c0, bN, iP, bO, iQ, iR int32
	var iS, iT, iU, aN, iV, iW, iX, iY, x, bP, c1, c2, iZ, i0, i1, i2 int32
	var i3, i4, i5, af, i6, i7, aO, i8, aP, y, bQ, i9, c3, ja, jb, aQ int32
	var jc, aR, jd, je, c4, jf, c5, jg, ag, jh, ji, jj, bR, jk, c6, c7 int32
	var jl, jm, c8, aS, c9, jn, bS, jo, da, jp, jq, db, jr, aT, aU, aV int32
	var js, jt, ju, jv, jw, jx, aW, jy, jz, jA, dc, jB, dd, aX, jC, i int32
	var j, k, l, n, o, p, q, jD, jE, jF, jG, jH, jI, E, jJ, jK int32
	var jL int32
	var de int64
	_, _ = gJ, iB
	N = 0
	df = m.G1
	if df == 2 {
		goto v
	}
	d = l0
	c = l1
	e = l2
	bT = N
	bU = N
	bV = N
	bW = N
	bX = N
w:
	ds = m.G1
	if ds == 2 {
		goto x
	}
	f = N
y:
	dz = m.G1
	if dz == 0 {
		goto z
	}
	ah = bT
	ai = bU
	F = bV
	A = bW
	aj = bX
A:
	dD = m.G1
	b0 = 0
	if base.B2i32(dD == b0)|base.B2i32(f == b0) != 0 {
		goto B
	}
	a1 = ai
C:
	d6 = m.G1
	if d6 == 0 {
		goto D
	}
	al = ah
	u = a1
	g = aj
E:
	d8 = m.G1
	if d8 == 0 {
		goto F
	}
	a2 = al
	U = F
G:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 1) != 0 {
		goto H
	}
	Z = a2
I:
	e0 = m.G1
	if e0 == 0 {
		goto J
	}
	az = Z
	G = U
K:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
	h = az
M:
	fA = m.G1
	if fA == 0 {
		goto N
	}
	aa = c
	r = G
O:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	ab = e
Q:
	fF = m.G1
	if fF == 0 {
		goto R
	}
	aB = d
	bh = aa
	bi = h
S:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
	bo = bh
U:
	gd = m.G1
	if gd == 0 {
		goto V
	}
	H = aB
	I = bo
	J = ab
	K = bi
	L = r
b:
	ge = m.G1
	if ge == 0 {
		goto W
	}
	ct = H
	cu = K
X:
	cv = ct
	s = I
	v = J
	t = cu
	C = L
Y:
	gh = m.G1
	if gh != 0 {
		goto Z
	}
	aC = base.B2i32(v == 0)
aa:
	gi = m.G1
	if gi == 0 {
		goto ab
	}
	ac = aC
ac:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	D = u
ae:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	bu = ac
ag:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
	cO = bu
ai:
	hB = m.G1
	if hB == 0 {
		goto aj
	}
	ad = cO
ak:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(f == 8) != 0 {
		goto al
	}
	T = D
am:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(f == 9) != 0 {
		goto an
	}
	aL = ad
ao:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(f == 10) != 0 {
		goto ap
	}
aq:
	iO = m.G1
	if iO == 0 {
		aX = T
		goto e
	}
	c0 = aL
	bN = T
ar:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(f == 11) != 0 {
		goto as
	}
	dd = bN
at:
	aX = dd
e:
	jC = m.G1
	if jC == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 32
	dj = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(z)))
	dl = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(z)+16))
	do = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = dk
	c = dr
	e = dl
	bT = dm
	bU = do
	bV = dn
	bW = dp
	bX = dq
	goto w
a:
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = q
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 4
	jI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = p
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 32
	m.StepsLeft = b
	return 0
x:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	f = dy
	goto y
z:
	dA = m.G0
	bY = 32
	aY = dA - bY
	m.G0 = aY
	aZ = c + 16
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dB&bY != 0 {
		goto av
	}
	bZ = aZ
aw:
	ah = d + 12
	ai = bZ
	F = aZ
	A = aY
	aj = aY + 28
	goto A
av:
	dC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	bZ = dC
	goto aw
B:
	dE = m.G1
	if dE == 2 {
		goto ax
	}
	ak = ai
	a0 = aj
ay:
	dL = m.G1
	dM = m.G1
	if dM == 2 {
		goto az
	}
	b2 = 0
aA:
	if base.B2i32(dL == 0)|base.B2i32(b2 == 0) != 0 {
		goto aB
	}
	b3 = ak
aC:
	dV = m.G1
	if dV == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d5 = m.G1
	if d5 == 1 {
		i = d
		j = c
		k = e
		l = ah
		n = ai
		o = F
		p = aj
		q = 0
		goto a
	}
	a1 = b5
	goto C
ax:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 8
	dI = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(b1)))
	dK = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	ak = dJ
	a0 = dK
	goto ay
aE:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ak
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = a0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 8
	b5 = 0
	goto g
az:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	b2 = dS
	goto aA
aB:
	m.StepsLeft = b - 1
	dT = Fn12286(m, ak, a0)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto aE
	}
	b3 = dT
	goto aC
aD:
	b5 = b3
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(ah))) = a1
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	al = 31
	u = 2
	g = d7
	goto E
F:
	switch g {
	case 0:
		aX = u
		goto e
	default:
		H = d
		I = c
		J = e
		K = al
		L = F
		goto b
	case 2:
		cv = d
		s = c
		v = e
		t = al
		C = F
		goto Y
	case 3:
	}
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 288230393331580930
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	d9 = base.B2i32(b6&32 == 0)
	if b6&32 == 0 {
		goto aF
	}
	ea = *(*int32)(unsafe.Add(a, uint32(F)))
	b7 = ea
aG:
	a2 = d9
	U = b7
	goto G
aF:
	b7 = F
	goto aG
H:
	V = 0
	ec = m.G1
	if ec == 2 {
		goto aH
	}
	am = U
	an = 67108868
	ao = V
	b8 = V
	a3 = V
	b9 = V
aI:
	en = m.G1
	if en == 2 {
		goto aJ
	}
	W = V
aK:
	eu = m.G1
	if eu == 0 {
		goto aL
	}
	aq = b8
	X = b9
aM:
	ew = m.G1
	ca = 0
	if base.B2i32(ew == ca)|base.B2i32(W == ca) != 0 {
		goto aN
	}
	ar = aq
aO:
	ez = m.G1
	if ez != 0 {
		goto aP
	}
	as = base.B2i32(ar != -1)
aQ:
	eA = m.G1
	if eA == 0 {
		goto aR
	}
	cb = as
aS:
	cc = ar
	Y = cb
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = m.G1
	if eB == 0 {
		goto aU
	}
	a5 = cc
aV:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(W == 1) != 0 {
		goto aW
	}
	a6 = a5
aX:
	eH = m.G1
	if eH == 0 {
		goto aY
	}
	at = Y
aZ:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(W == 2) != 0 {
		goto a0
	}
	au = a6
a1:
	eL = m.G1
	if base.B2i32(eL == 0)&base.B2i32(au == -1) != 0 {
		cc = au
		Y = at
		goto aT
	}
	P = au
	ce = at
a2:
	eM = m.G1
	if base.B2i32(eM == 0)&base.B2i32(2 < uint32(P)) != 0 {
		av = P
		goto f
	}
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(W == 3) != 0 {
		goto a3
	}
a4:
	av = P
f:
	eP = m.G1
	if eP == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cg = 1
	eZ = m.G1
	if eZ == cg {
		i = d
		j = c
		k = e
		l = a2
		n = u
		o = U
		p = g
		q = cg
		goto a
	}
	Z = cf
	goto I
aH:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 24
	eg = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(O)))
	ei = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(O)+16))
	el = *(*int32)(unsafe.Add(a, uint32(O)+20))
	em = *(*int32)(unsafe.Add(a, uint32(O)+4))
	am = eh
	an = em
	ao = ei
	b8 = ej
	a3 = ek
	b9 = el
	goto aI
c:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = ay
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = am
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = X
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 24
	cf = 0
	goto h
aJ:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	W = et
	goto aK
aL:
	ev = m.G0
	ap = ev - 32
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = ao
	aq = ap + 16
	X = ap
	goto aM
aN:
	m.StepsLeft = b - 1
	ex = Fn12574(m, am, an, aq)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		aw = aq
		ax = a3
		ay = 0
		goto c
	}
	ar = ex
	goto aO
aP:
	as = a3
	goto aQ
aR:
	if as != 0 {
		P = ar
		ce = as
		goto a2
	}
	cb = 0
	goto aS
aU:
	a4 = -1
	m.StepsLeft = b - 1
	eC = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if eD != 6 {
		av = a4
		goto f
	}
	if 9999 < uint32(Y) {
		av = a4
		goto f
	}
	a5 = a4
	goto aV
aW:
	m.StepsLeft = b - 1
	eF = Fn12505(m, 0)
	a = m.M
	b = m.StepsLeft
	cd = 1
	eG = m.G1
	if eG == cd {
		aw = a5
		ax = Y
		ay = cd
		goto c
	}
	a6 = eF
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(X))) = ao
	at = Y + 1
	goto aZ
a0:
	m.StepsLeft = b - 1
	eJ = Fn12574(m, am, an, X)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		aw = a6
		ax = at
		ay = 2
		goto c
	}
	au = eJ
	goto a1
a3:
	m.StepsLeft = b - 1
	Fn6309(m, P)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		aw = P
		ax = ce
		ay = 3
		goto c
	}
	goto a4
a5:
	m.G0 = X + 32
	cf = av
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = Z
	if Z == -1 {
		H = d
		I = c
		J = e
		K = Z
		L = U
		goto b
	}
	ch = A + 12
	az = ch
	G = ch
	goto K
L:
	a7 = 0
	e2 = m.G1
	if e2 == 2 {
		goto a6
	}
	a8 = 3441
	a9 = G
	ba = 3442
	aA = az
	ci = a7
	cj = a7
a7:
	fd = m.G1
	if fd == 2 {
		goto a8
	}
	ck = a7
a9:
	fk = m.G1
	if fk == 0 {
		goto ba
	}
	bc = ci
	bd = cj
bb:
	fm = m.G1
	cm = 0
	if base.B2i32(fm == cm)|base.B2i32(ck == cm) != 0 {
		goto bc
	}
	cn = aA
bd:
	fp = m.G1
	if fp == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fz = m.G1
	if fz == 1 {
		i = d
		j = c
		k = e
		l = az
		n = u
		o = G
		p = g
		q = 2
		goto a
	}
	h = co
	goto M
a6:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 24
	e6 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(R)))
	e8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(R)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(R)+20))
	a8 = e7
	a9 = e8
	ba = e9
	aA = fa
	ci = fc
	cj = fb
	goto a7
bf:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = 0
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(S))) = a8
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = bc
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 24
	co = 0
	goto i
a8:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	ck = fj
	goto a9
ba:
	fl = m.G0
	bb = fl - 16
	m.G0 = bb
	m.StepsLeft = b - 1
	cl = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = cl
	bc = cl
	bd = bb
	goto bb
bc:
	m.StepsLeft = b - 1
	fn = Fn5300(m, bc, a8, a9, ba, aA)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		goto bf
	}
	cn = fn
	goto bd
be:
	m.G0 = bd + 16
	co = cn
	goto i
N:
	if h == 0 {
		H = d
		I = c
		J = e
		K = h
		L = G
		goto b
	}
	if h&3 != 0 {
		H = d
		I = c
		J = e
		K = h
		L = G
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(h)))
	if fB&31 != 5 {
		H = d
		I = c
		J = e
		K = h
		L = G
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if be < 0 {
		H = d
		I = c
		J = e
		K = h
		L = be
		goto b
	}
	aa = h + 16
	r = be
	goto O
P:
	m.StepsLeft = b - 1
	fD = Fn5822(m, r)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		i = d
		j = aa
		k = e
		l = h
		n = u
		o = r
		p = g
		q = 3
		goto a
	}
	ab = fD
	goto Q
R:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if fG&32 != 0 {
		goto bg
	}
	bf = aa
bh:
	fI = base.B2i32(r == 0)
	if r == 0 {
		bg = fI
		goto j
	}
	cp = base.B2i32(r == 0)
	if r == 0 {
		bg = cp
		goto j
	}
	base.MemoryCopy(m, ab, bf, r)
	bg = cp
j:
	aB = d + 12
	bh = bf
	bi = bg
	goto S
bg:
	fH = *(*int32)(unsafe.Add(a, uint32(aa)))
	bf = fH
	goto bh
T:
	cq = 0
	fK = m.G1
	if fK == 2 {
		goto bi
	}
	bk = ab
	bl = r
	bm = cq
bj:
	fS = m.G1
	fT = m.G1
	if fT == 2 {
		goto bk
	}
	cr = cq
bl:
	if base.B2i32(fS == 0)|base.B2i32(cr == 0) != 0 {
		goto bm
	}
	B = bm
bn:
	f2 = m.G1
	if f2 == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gc = m.G1
	if gc == 1 {
		i = aB
		j = bh
		k = ab
		l = bi
		n = u
		o = r
		p = g
		q = 4
		goto a
	}
	bo = cs
	goto U
bi:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 12
	fO = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(bj)))
	fQ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	bk = fP
	bl = fQ
	bm = fR
	goto bj
bp:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bk
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bm
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 12
	cs = 0
	goto k
bk:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cr = fZ
	goto bl
bm:
	m.StepsLeft = b - 1
	f0 = Fn5822(m, 32)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		goto bp
	}
	B = f0
	goto bn
bo:
	de = 0
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = de
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = 0
	cs = B
	goto k
V:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bo
	aX = u
	goto e
W:
	gf = 28749940
	gg = *(*int32)(unsafe.Add(a, _consts[5]))
	ct = gf
	cu = gg
	goto X
Z:
	aC = cv
	goto aa
ab:
	if aC != 0 {
		c0 = aC
		bN = u
		goto ar
	}
	cw = *(*int32)(unsafe.Add(a, _consts[64]))
	if cw == 0 {
		goto bq
	}
	cy = cw
br:
	if uint32(t) <= 76 {
		goto bs
	}
	cz = 0
bt:
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(cz<<1)+uint32(_consts[65]))))
	gk = *(*int32)(unsafe.Add(a, uint32(cy)+20))
	m.StepsLeft = b - 1
	gl = Fn12623(m, gj+28450384, gk)
	a = m.M
	b = m.StepsLeft
	ac = gl
	goto ac
bq:
	cx = 28750020
	*(*int32)(unsafe.Add(a, _consts[64])) = cx
	cy = cx
	goto br
bs:
	cz = t
	goto bt
ad:
	bp = 0
	gn = m.G1
	if gn == 2 {
		goto bu
	}
	aD = ac
	br = bp
	cA = bp
bv:
	gw = m.G1
	if gw == 2 {
		goto bw
	}
	bs = bp
bx:
	gD = m.G1
	if gD == 0 {
		goto by
	}
	aE = cA
bz:
	gF = m.G1
	cB = 0
	if base.B2i32(gF == cB)|base.B2i32(bs == cB) != 0 {
		goto bA
	}
	aF = br
bB:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(bs == 1) != 0 {
		goto bC
	}
bD:
	gL = m.G1
	if gL == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gV = m.G1
	if gV == 1 {
		i = ac
		j = s
		k = v
		l = t
		n = u
		o = C
		p = g
		q = 5
		goto a
	}
	D = cF
	goto ae
bu:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 12
	gs = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(bq)))
	gu = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	aD = gt
	br = gv
	cA = gu
	goto bv
m:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = cE
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aD
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = cD
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 12
	cF = 0
	goto l
bw:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	bs = gC
	goto bx
by:
	m.StepsLeft = b - 1
	gE = Fn12742(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = gE
	goto bz
bA:
	m.StepsLeft = b - 1
	gG = Fn9576(m, aE)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		cD = br
		cE = 0
		goto m
	}
	aF = gG
	goto bB
bC:
	m.StepsLeft = b - 1
	gJ = Fn9583(m, aF, aD, aE)
	a = m.M
	b = m.StepsLeft
	cC = 1
	gK = m.G1
	if gK == cC {
		cD = aF
		cE = cC
		goto m
	}
	goto bD
bE:
	cF = aF
	goto l
af:
	m.StepsLeft = b - 1
	gX = Fn9583(m, D, 25384943, 4)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		i = ac
		j = s
		k = v
		l = t
		n = D
		o = C
		p = g
		q = 6
		goto a
	}
	bu = gX
	goto ag
ah:
	bv = 0
	g0 = m.G1
	if g0 == 2 {
		goto bF
	}
	bx = D
	w = s
	cG = bv
bG:
	g8 = m.G1
	if g8 == 2 {
		goto bH
	}
	by = bv
bI:
	hf = m.G1
	if hf == 0 {
		goto bJ
	}
	cH = bv
	aG = cG
bK:
	hh = m.G1
	if hh == 0 {
		goto bL
	}
bM:
	hj = m.G1
	cI = 0
	if base.B2i32(hj == cI)|base.B2i32(by == cI) != 0 {
		goto bN
	}
	bA = w
bO:
	hm = m.G1
	if hm == 0 {
		goto bP
	}
bQ:
	aH = bA
bR:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(by == 1) != 0 {
		goto bS
	}
	cK = aH
bT:
	hq = m.G1
	if hq == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hA = m.G1
	if hA == 1 {
		i = bu
		j = s
		k = v
		l = t
		n = D
		o = C
		p = g
		q = 7
		goto a
	}
	cO = cN
	goto ai
bF:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 12
	g4 = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	g6 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	bx = g5
	w = g6
	cG = g7
	goto bG
o:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = cM
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bx
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = aG
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 12
	cN = 0
	goto n
bH:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	by = he
	goto bI
bJ:
	hg = m.G0
	bz = hg - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = w
	cH = base.B2i32(w == 0)
	aG = bz
	goto bK
bL:
	if cH != 0 {
		goto p
	}
	if w&3 != 0 {
		goto p
	}
	hi = *(*int32)(unsafe.Add(a, uint32(w)))
	if hi&31 == 5 {
		aH = w
		goto bR
	}
p:
	goto bM
bN:
	m.StepsLeft = b - 1
	hk = Fn7683(m, w, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		cL = w
		cM = 0
		goto o
	}
	bA = hk
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bA
	goto bQ
bS:
	m.StepsLeft = b - 1
	ho = Fn9672(m, bx, aH)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	hp = m.G1
	if hp == cJ {
		cL = aH
		cM = cJ
		goto o
	}
	cK = ho
	goto bT
bU:
	m.G0 = aG + 16
	cN = cK
	goto n
aj:
	hC = *(*int32)(unsafe.Add(a, _consts[66]))
	ad = hC
	goto ak
al:
	cP = 0
	hE = m.G1
	if hE == 2 {
		goto bV
	}
	bD = ad
	bE = D
	cQ = cP
bW:
	hM = m.G1
	if hM == 2 {
		goto bX
	}
	bF = cP
bY:
	hT = m.G1
	if hT == 0 {
		goto bZ
	}
	aI = bE
	aJ = cQ
b0:
	hW = m.G1
	cR = 0
	if base.B2i32(hW == cR)|base.B2i32(bF == cR) != 0 {
		goto b1
	}
	cS = aI
b2:
	hZ = m.G1
	if hZ != 0 {
		goto b3
	}
	aK = aJ + 8
b4:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(bF == 1) != 0 {
		goto b5
	}
	cT = aK
b6:
	h3 = m.G1
	if h3 == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	id = m.G1
	if id == 1 {
		i = ad
		j = s
		k = v
		l = t
		n = D
		o = C
		p = g
		q = 8
		goto a
	}
	T = cW
	goto am
bV:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 12
	hI = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	hK = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bD = hJ
	bE = hL
	cQ = hK
	goto bW
r:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = cV
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bD
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = aJ
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 12
	cW = 0
	goto q
bX:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	bF = hS
	goto bY
bZ:
	hU = m.G0
	ae = hU - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bE
	m.StepsLeft = b - 1
	hV = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = hV
	aI = ae + 8
	aJ = ae
	goto b0
b1:
	m.StepsLeft = b - 1
	hX = Fn9633(m, aI)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		cU = aI
		cV = 0
		goto r
	}
	cS = hX
	goto b2
b3:
	aK = cS
	goto b4
b5:
	bG = 1
	m.StepsLeft = b - 1
	h1 = Fn7674(m, bG, aK, bD)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == bG {
		cU = aK
		cV = bG
		goto r
	}
	cT = h1
	goto b6
b7:
	m.G0 = aJ + 16
	cW = cT
	goto q
an:
	m.StepsLeft = b - 1
	ig = Fn10011(m, 25246957, 5)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		i = ad
		j = s
		k = v
		l = t
		n = T
		o = C
		p = g
		q = 9
		goto a
	}
	aL = ig
	goto ao
ap:
	ij = m.G1
	if ij == 2 {
		goto b8
	}
	aM = T
	bJ = aL
	bK = s
b9:
	ir = m.G1
	if ir == 2 {
		goto ca
	}
	bL = 0
cb:
	iy = m.G1
	cX = 0
	if base.B2i32(iy == cX)|base.B2i32(bL == cX) != 0 {
		goto cc
	}
cd:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(bL == 1) != 0 {
		goto ce
	}
cf:
	iD = m.G1
	if iD == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iN = m.G1
	if iN == 1 {
		i = aL
		j = s
		k = v
		l = t
		n = T
		o = C
		p = g
		q = 10
		goto a
	}
	goto aq
b8:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 12
	in = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(in)))
	io = *(*int32)(unsafe.Add(a, uint32(bI)))
	ip = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	aM = io
	bJ = ip
	bK = iq
	goto b9
t:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = cZ
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aM
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = bK
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 12
	goto s
ca:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 4
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	bL = ix
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn10723(m, aM)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		cZ = 0
		goto t
	}
	goto cd
ce:
	m.StepsLeft = b - 1
	iB = Fn10727(m, aM, bJ, bK)
	a = m.M
	b = m.StepsLeft
	cY = 1
	iC = m.G1
	if iC == cY {
		cZ = cY
		goto t
	}
	goto cf
as:
	bO = 0
	iQ = m.G1
	if iQ == 2 {
		goto cg
	}
	x = t
	bP = s
	c1 = bO
	c2 = bO
ch:
	iZ = m.G1
	if iZ == 2 {
		goto ci
	}
	af = bO
cj:
	i6 = m.G1
	if i6 == 0 {
		goto ck
	}
	aP = bP
	y = c1
	bQ = c2
cl:
	i9 = m.G1
	c3 = 0
	if base.B2i32(i9 == c3)|base.B2i32(af == c3) != 0 {
		goto cm
	}
	aQ = aP
cn:
	jc = m.G1
	if jc == 0 {
		goto co
	}
	aR = aQ
cp:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(af == 1) != 0 {
		goto cq
	}
	c5 = aR
cr:
	jg = m.G1
	if jg != 0 {
		goto cs
	}
	ag = y + 15
ct:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(af == 2) != 0 {
		goto cu
	}
	bR = x
cv:
	jk = m.G1
	if jk == 0 {
		aS = bR
		c9 = ag
		goto cw
	}
	c6 = bR
	c7 = ag
cx:
	jl = m.G1
	if jl == 0 {
		goto cy
	}
	c8 = c6
cz:
	aS = c8
	c9 = c7
cw:
	jn = m.G1
	if jn != 0 {
		goto cA
	}
	bS = y + 8
cB:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(af == 3) != 0 {
		goto cC
	}
	db = aS
cD:
	jr = m.G1
	if jr == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jB = m.G1
	if jB == 1 {
		i = c0
		j = s
		k = v
		l = t
		n = bN
		o = C
		p = g
		q = 11
		goto a
	}
	dd = dc
	goto at
cg:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 16
	iU = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(aN)))
	iW = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	x = iV
	bP = iY
	c1 = iW
	c2 = iX
	goto ch
d:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = aV
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aT
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bQ
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 16
	dc = 0
	goto u
ci:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	af = i5
	goto cj
ck:
	i7 = m.G0
	aO = i7 - 32
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bP
	i8 = *(*int32)(unsafe.Add(a, _consts[67]))
	aP = i8
	y = aO
	bQ = aO + 28
	goto cl
cm:
	m.StepsLeft = b - 1
	ja = Fn9448(m, aP, x, bQ)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		aT = x
		aU = aP
		aV = 0
		goto d
	}
	aQ = ja
	goto cn
co:
	if aQ != 0 {
		c6 = x
		c7 = aQ
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	aR = y + 15
	goto cp
cq:
	m.StepsLeft = b - 1
	je = Fn9426(m, aR, 13, 25294750, y)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	jf = m.G1
	if jf == c4 {
		aT = x
		aU = aR
		aV = c4
		goto d
	}
	c5 = je
	goto cr
cs:
	ag = c5
	goto ct
cu:
	m.StepsLeft = b - 1
	ji = Fn5210(m, x, ag)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		aT = x
		aU = ag
		aV = 2
		goto d
	}
	bR = ji
	goto cv
cy:
	jm = *(*int32)(unsafe.Add(a, uint32(y)+28))
	c8 = jm
	goto cz
cA:
	bS = c9
	goto cB
cC:
	da = 1
	m.StepsLeft = b - 1
	jp = Fn7674(m, da, bS, aS)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == da {
		aT = aS
		aU = bS
		aV = 3
		goto d
	}
	db = jp
	goto cD
cE:
	m.G0 = y + 32
	dc = db
	goto u
au:
	m.G0 = A + 32
	m.StepsLeft = b
	return aX
}
func Fn6977(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a9, ba, bb, bc, bd, d, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, B, C, v, aA, K, aB, D, w, h, i, bo, bp, bq, br, bs int32
	var bt, bu, e, bv, bw, aC, bx, E, c, by, aD, bz, aE, ac, bA, bB int32
	var bC, bD, bE, ad, bF, bG, bH, ae, aF, aG, bI, bJ, bK, bL, bM, bN int32
	var bO, af, bP, L, bQ, bR, bS, N, O, ag, bT, aH, bU, bV, F, bW int32
	var bX, bY, aI, aJ, bZ, b0, aK, b1, b2, aL, aM, b3, b4, b5, b6, b7 int32
	var b8, ah, b9, ca, cb, ai, cc, f, cd, ce, cf, P, Q, cg, aj, ch int32
	var ci, z, cj, aN, aO, ak, aP, al, R, S, ck, cl, cm, cn, co, cp int32
	var cq, cr, T, cs, ct, cu, cv, cw, cx, cy, cz, aQ, cA, cB, cC, cD int32
	var cE, cF, cG, aR, cH, cI, cJ, cK, cL, aS, cM, aT, cN, aU, am, cO int32
	var cP, cQ, x, j, aV, an, G, cR, U, cS, cT, cU, ao, cV, aW, V int32
	var H, cW, cX, cY, A, cZ, c0, c1, y, c2, c3, ap, c4, aX, c5, W int32
	var X, Y, I, c6, aY, c7, c8, J, c9, aq, ar, Z, as, at, da, au int32
	var av, db, dc, aw, dd, de, aZ, a0, a1, a2, a3, a4, ax, df, dg, dh int32
	var a5, aa, ay, az, di, a6, dj, dk, ab, dl, a7, a8, dm, k, l, n int32
	var o, p, q, r, s, t, dn, do, dp, dq, dr, ds, g, dt, du, dv int32
	_ = b0
	u = 0
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	B = l0
	C = l1
	v = l2
	aA = u
	K = u
	aB = u
	D = u
	w = u
	h = u
	i = u
h:
	bo = m.G1
	if bo == 2 {
		goto i
	}
	e = u
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	E = aA
	c = aB
l:
	by = m.G1
	if E != 0 {
		goto m
	}
	aD = 1
n:
	if aD != 0 {
		goto o
	}
	x = C
	j = v
	aV = E
	an = K
	G = D
p:
	cR = m.G1
	if cR == 0 {
		goto q
	}
	U = aV
r:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 4) != 0 {
		goto s
	}
	ao = U
t:
	cV = m.G1
	if cV == 0 {
		goto u
	}
	V = ao
	H = an
v:
	cW = m.G1
	if cW == 0 {
		goto w
	}
	A = w
x:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 5) != 0 {
		goto y
	}
	y = V
z:
	c2 = m.G1
	if c2 == 0 {
		goto A
	}
	W = H
	X = G
	Y = h
	I = i
B:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 6) != 0 {
		goto C
	}
	J = W
D:
	c9 = m.G1
	if c9 == 0 {
		goto E
	}
	Z = J
	as = X
	at = Y
F:
	da = m.G1
	if da == 0 {
		goto G
	}
	av = Z
H:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 7) != 0 {
		goto I
	}
J:
	aw = av
d:
	dd = m.G1
	if dd != 0 {
		goto K
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aZ = de + 1
L:
	a0 = aw
	a1 = as
	a2 = A
	a3 = at
	a4 = I
	ax = aZ
M:
	df = m.G1
	if df == 0 {
		goto N
	}
	aa = j
	ay = ax
	az = a0
O:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(e == 8) != 0 {
		goto P
	}
	ab = aa
Q:
	dl = m.G1
	if dl == 0 {
		goto R
	}
b:
	dm = m.G1
	if dm == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 40
	bd = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = be
	C = bn
	v = bf
	aA = bg
	K = bh
	aB = bi
	D = bj
	w = bk
	h = bl
	i = bm
	goto h
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = t
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = s
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 40
	m.StepsLeft = b
	return
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	e = bu
	goto j
k:
	bw = m.G0
	aC = bw + -64
	m.G0 = aC
	bx = *(*int32)(unsafe.Add(a, uint32(v+32)))
	E = bx
	c = aC
	goto l
m:
	aD = by
	goto n
o:
	bz = m.G1
	aE = 0
	if base.B2i32(bz == aE)|base.B2i32(e == aE) != 0 {
		goto U
	}
	f = E
V:
	cd = m.G1
	if cd == 0 {
		goto W
	}
	P = v
	Q = K
X:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 1) != 0 {
		goto Y
	}
	z = P
Z:
	cj = m.G1
	if cj == 0 {
		goto aa
	}
	al = C
	R = Q
	S = D
ab:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 2) != 0 {
		goto ac
	}
	aT = al
ad:
	cN = m.G1
	if cN == 0 {
		goto ae
	}
	am = aT
af:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 3) != 0 {
		goto ag
	}
ah:
	cQ = m.G1
	if cQ == 0 {
		goto b
	}
	x = am
	j = z
	aV = f
	an = R
	G = S
	goto p
U:
	ac = 0
	bA = m.G1
	if bA == 2 {
		goto ai
	}
	ae = v
	aF = ac
	aG = ac
aj:
	bI = m.G1
	if bI == 2 {
		goto ak
	}
	af = ac
al:
	bP = m.G1
	if bP == 0 {
		goto am
	}
	N = ae
	O = aF
	ag = aG
an:
	bT = m.G1
	aH = 0
	if base.B2i32(bT == aH)|base.B2i32(af == aH) != 0 {
		goto ao
	}
	F = N
ap:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto aq
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	aI = bY & 48
ar:
	if aI != 0 {
		goto as
	}
	aJ = 1
at:
	if aJ != 0 {
		goto au
	}
av:
	b2 = m.G1
	if b2 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cc = m.G1
	if cc == 1 {
		k = C
		l = v
		n = E
		o = K
		p = D
		q = w
		r = h
		s = i
		t = 0
		goto a
	}
	f = ai
	goto V
ai:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ad)))
	bG = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = bF
	aF = bH
	aG = bG
	goto aj
e:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aM
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aL
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	ai = 0
	goto c
ak:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	af = bO
	goto al
am:
	L = *(*int32)(unsafe.Add(a, uint32(ae+24)))
	if L != 0 {
		bQ = *(*int32)(unsafe.Add(a, uint32(L+12)))
		bR = *(*int32)(unsafe.Add(a, uint32(L+8)))
		bS = *(*int32)(unsafe.Add(a, uint32(L+4)))
		N = bS
		O = bQ
		ag = bR
		goto an
	}
	ai = 2
	goto c
ao:
	m.StepsLeft = b - 1
	bU = Fn9730(m, O, ag, N)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		aL = N
		aM = 0
		goto e
	}
	F = bU
	goto ap
aq:
	aI = O
	goto ar
as:
	aJ = bW
	goto at
au:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(af == 1) != 0 {
		goto ax
	}
ay:
	goto av
ax:
	m.StepsLeft = b - 1
	b0 = Fn9558(m, F)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b1 = m.G1
	if b1 == aK {
		aL = F
		aM = aK
		goto e
	}
	goto ay
aw:
	ai = F
	goto c
W:
	ce = *(*int32)(unsafe.Add(a, uint32(v+20)))
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	P = cf >> 15
	Q = ce
	goto X
Y:
	aj = 1
	m.StepsLeft = b - 1
	ch = Fn6797(m, B, P, Q, 13, aj, c)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == aj {
		k = C
		l = P
		n = f
		o = Q
		p = D
		q = w
		r = h
		s = i
		t = aj
		goto a
	}
	z = ch
	goto Z
aa:
	aN = z + 8
	aO = C + 12
	ak = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ak
	*(*int32)(unsafe.Add(a, uint32(aO))) = z
	aP = ak + 4
	*(*int32)(unsafe.Add(a, uint32(aP))) = z
	al = aP
	R = ak
	S = aN
	goto ab
ac:
	cl = m.G1
	if cl == 2 {
		goto az
	}
	T = f
aA:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto aB
	}
	aQ = 0
aC:
	if base.B2i32(cs == 0)|base.B2i32(aQ == 0) != 0 {
		goto aD
	}
aE:
	cB = m.G1
	if cB == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cM = m.G1
	if cM == 1 {
		k = al
		l = z
		n = f
		o = R
		p = S
		q = w
		r = h
		s = i
		t = 2
		goto a
	}
	aT = aS
	goto ad
az:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	T = cr
	goto aA
aG:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + aR
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = T
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aR
	aS = 0
	goto f
aB:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aQ = cz
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn8379(m, T)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aG
	}
	goto aE
aF:
	aS = T
	goto f
ae:
	if f == 0 {
		goto b
	}
	aU = f & 3
	if aU != 0 {
		goto b
	}
	am = aU
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5653(m, B, f)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		k = am
		l = z
		n = f
		o = R
		p = S
		q = w
		r = h
		s = i
		t = 3
		goto a
	}
	goto ah
q:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	U = c + 40
	goto r
s:
	m.StepsLeft = b - 1
	cT = Fn7014(m, U, j)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		k = x
		l = j
		n = U
		o = an
		p = G
		q = w
		r = h
		s = i
		t = 4
		goto a
	}
	ao = cT
	goto t
u:
	if ao == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	V = aW
	H = base.B2i32(aW != 2)
	goto v
w:
	if H != 0 {
		cY = *(*int32)(unsafe.Add(a, uint32(c)+40))
		A = cY
		goto x
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a0 = H
	a1 = G
	a2 = w
	a3 = h
	a4 = i
	ax = cX
	goto M
y:
	m.StepsLeft = b - 1
	c0 = Fn9537(m, V)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		k = x
		l = j
		n = V
		o = H
		p = G
		q = A
		r = h
		s = i
		t = 5
		goto a
	}
	y = c0
	goto z
A:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ap != 0 {
		goto aH
	}
	aX = -1
aI:
	c5 = *(*int32)(unsafe.Add(a, uint32(ap+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	W = c5
	X = aX
	Y = c3
	I = c + 32
	goto B
aH:
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aX = c4 >> 15
	goto aI
C:
	aY = 1
	m.StepsLeft = b - 1
	c7 = Fn6797(m, A, X, W, 7, aY, I)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == aY {
		k = x
		l = j
		n = y
		o = W
		p = X
		q = A
		r = Y
		s = I
		t = 6
		goto a
	}
	J = c7
	goto D
E:
	aq = Y + 12
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = ar
	*(*int32)(unsafe.Add(a, uint32(aq))) = J
	*(*int32)(unsafe.Add(a, uint32(ar+4))) = J
	Z = base.B2i32(y == 0)
	as = ar
	at = aq
	goto F
G:
	if Z != 0 {
		aw = Z
		goto d
	}
	au = y & 3
	if au != 0 {
		aw = au
		goto d
	}
	av = au
	goto H
I:
	m.StepsLeft = b - 1
	Fn5653(m, A, y)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		k = x
		l = j
		n = y
		o = av
		p = as
		q = A
		r = at
		s = I
		t = 7
		goto a
	}
	goto J
K:
	aZ = y
	goto L
N:
	dg = *(*int32)(unsafe.Add(a, uint32(j+20)))
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax<<(uint(a5)%32) | a5
	aa = dh >> 15
	ay = c + 16
	az = dg
	goto O
P:
	a6 = 1
	m.StepsLeft = b - 1
	dj = Fn6797(m, B, aa, az, 41, a6, ay)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == a6 {
		k = x
		l = aa
		n = ay
		o = az
		p = a1
		q = a2
		r = a3
		s = a4
		t = 8
		goto a
	}
	ab = dj
	goto Q
R:
	a7 = x + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = a8
	*(*int32)(unsafe.Add(a, uint32(a7))) = ab
	*(*int32)(unsafe.Add(a, uint32(a8+4))) = ab
	goto b
S:
	m.G0 = c - -64
	goto T
}
func Fn6991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aJ, aK, aL, aM, aN, e, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, g, k, c, h, ao, U, x, y, ap, l, aY, aZ, a0, a1, a2 int32
	var a3, a4, j, a5, a6, aq, a7, E, d, a8, V, a9, ar, ba, W, bb int32
	var F, X, bc, as, Y, bd, be, Z, bf, bg, bh, G, H, I, bi, aa int32
	var bj, bk, n, bl, ab, ac, ad, ae, af, bm, at, bn, bo, bp, J, K int32
	var o, L, bq, au, br, bs, z, bt, ag, av, bu, bv, N, A, O, B int32
	var bw, aw, bx, by, C, bz, ah, bA, bB, P, bC, ax, ai, Q, R, aj int32
	var bD, ay, bE, bF, D, bG, ak, al, az, aA, aB, aC, aD, aE, aF, bH int32
	var am, bI, bJ, bK, S, an, bL, aG, bM, bN, T, bO, aH, aI, bP, p int32
	var q, r, s, t, u, v, w, bQ, bR, bS, bT, bU, bV, f, bW, bX int32
	var bY int32
	i = 0
	aJ = m.G1
	if aJ == 2 {
		goto d
	}
	g = l0
	k = l1
	c = l2
	h = l3
	ao = i
	U = i
	x = i
	y = i
	ap = i
	l = i
e:
	aY = m.G1
	if aY == 2 {
		goto f
	}
	j = i
g:
	a5 = m.G1
	if a5 == 0 {
		goto h
	}
	E = ao
	d = ap
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	F = E
	X = U
k:
	bc = m.G1
	as = 0
	if base.B2i32(bc == as)|base.B2i32(j == as) != 0 {
		goto l
	}
	Z = X
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	G = F
	H = Z
	I = x
o:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	n = H
q:
	bl = m.G1
	if bl == 0 {
		goto r
	}
	ad = G
	ae = n
	af = I
b:
	bm = m.G1
	if bm == 0 {
		goto s
	}
	J = ad
	K = ae
	o = af
	L = y
t:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	z = J
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	N = z
	A = K
	O = L
	B = l
x:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
	C = N
z:
	bz = m.G1
	if bz == 0 {
		goto A
	}
	ai = C
	Q = A
	R = o
	aj = O
B:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(j == 4) != 0 {
		goto C
	}
	D = Q
D:
	bG = m.G1
	if bG == 0 {
		goto E
	}
	az = ai
	aA = R
F:
	aB = az
	aC = D
	aD = aA
	aE = aj
	aF = B
G:
	bH = m.G1
	if bH != 0 {
		goto H
	}
	am = base.B2i32(h == 0)
I:
	bI = m.G1
	if bI == 0 {
		goto J
	}
	S = c
	an = am
K:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(j == 5) != 0 {
		goto L
	}
	T = S
M:
	bO = m.G1
	if bO == 0 {
		goto N
	}
c:
	bP = m.G1
	if bP == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
d:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 40
	aN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = aO
	k = aX
	c = aP
	h = aQ
	ao = aR
	U = aS
	x = aT
	y = aU
	ap = aV
	l = aW
	goto e
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = w
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = v
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 40
	m.StepsLeft = b
	return
f:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	j = a4
	goto g
h:
	a6 = m.G0
	aq = a6 + -64
	m.G0 = aq
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	E = base.B2i32(a7&16 == 0)
	d = aq
	goto i
j:
	if E != 0 {
		ad = E
		ae = U
		af = x
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(g+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(V+100)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ba = base.B2i32(ar&1 == 0)
	if ar&1 == 0 {
		ad = ba
		ae = V
		af = x
		goto b
	}
	W = V + 84
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bb + 1
	F = c + 24
	X = W
	goto k
l:
	Y = 1
	m.StepsLeft = b - 1
	bd = Fn5239(m, Y, F, Y)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == Y {
		p = c
		q = h
		r = F
		s = X
		t = x
		u = y
		v = l
		w = 0
		goto a
	}
	Z = bd
	goto m
n:
	bg = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Z
	G = bh >> 15
	H = d + 48
	I = bg
	goto o
p:
	aa = 1
	m.StepsLeft = b - 1
	bj = Fn6797(m, g, G, I, 11, aa, H)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == aa {
		p = c
		q = h
		r = G
		s = H
		t = I
		u = y
		v = l
		w = aa
		goto a
	}
	n = bj
	goto q
r:
	ab = k + 12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ac
	*(*int32)(unsafe.Add(a, uint32(ab))) = n
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = n
	aB = ac
	aC = n
	aD = ab
	aE = y
	aF = l
	goto G
s:
	at = c + 20
	bn = *(*int32)(unsafe.Add(a, uint32(at)))
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bp
	J = bo >> 15
	K = bn
	o = at
	L = d + 32
	goto t
u:
	au = 1
	m.StepsLeft = b - 1
	br = Fn6797(m, g, J, K, 7, au, L)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == au {
		p = c
		q = h
		r = J
		s = K
		t = o
		u = L
		v = l
		w = 2
		goto a
	}
	z = br
	goto v
w:
	ag = k + 12
	av = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = av
	*(*int32)(unsafe.Add(a, uint32(ag))) = z
	*(*int32)(unsafe.Add(a, uint32(av+4))) = z
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6
	N = bu
	A = ag
	O = bv >> 15
	B = d + 16
	goto x
y:
	aw = 1
	m.StepsLeft = b - 1
	bx = Fn6797(m, g, O, N, 7, aw, B)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == aw {
		p = c
		q = h
		r = N
		s = A
		t = o
		u = O
		v = B
		w = 3
		goto a
	}
	C = bx
	goto z
A:
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = ah
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = C
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	P = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if P&1 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bC = Fn10019(m, P)
	a = m.M
	b = m.StepsLeft
	ax = bC
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ai = P
	Q = bA >> 15
	R = bB
	aj = ah
	goto B
Q:
	ax = P<<8 | 14
	goto R
C:
	ay = 1
	m.StepsLeft = b - 1
	bE = Fn6797(m, g, Q, R, 37, ay, d)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == ay {
		p = c
		q = h
		r = ai
		s = Q
		t = R
		u = aj
		v = B
		w = 4
		goto a
	}
	D = bE
	goto D
E:
	ak = k + 12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = al
	*(*int32)(unsafe.Add(a, uint32(ak))) = D
	*(*int32)(unsafe.Add(a, uint32(al+4))) = D
	az = al
	aA = ak
	goto F
H:
	am = h
	goto I
J:
	if am != 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = *(*int32)(unsafe.Add(a, uint32(c+20)))
	S = bK
	an = bJ >> 15
	goto K
L:
	aG = 0
	m.StepsLeft = b - 1
	bM = Fn6794(m, g, an, S, 9, aG, aG)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		p = S
		q = an
		r = aB
		s = aC
		t = aD
		u = aE
		v = aF
		w = 5
		goto a
	}
	T = bM
	goto M
N:
	aH = k + 12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = aI
	*(*int32)(unsafe.Add(a, uint32(aH))) = T
	*(*int32)(unsafe.Add(a, uint32(aI+4))) = T
	goto c
O:
	m.G0 = d - -64
	goto P
}
func Fn6994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cb, cc, cd, ce, cf, d, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var h, I, J, an, aR, aS, aT, aU, aV, cp, cq, cr, cs, ct, cu, cv int32
	var e, cw, cx, aW, aX, aY, x, ao, S, r, ap, cy, T, aZ, cz, cA int32
	var a0, cB, cC, K, U, V, cD, a1, a2, cE, a3, a4, cF, cG, cH, cI int32
	var cJ, a5, cK, cL, W, a6, cM, cN, cO, cP, cQ, cR, cS, a7, cT, cU int32
	var X, cV, a8, aq, cW, cX, y, cY, a9, cZ, ba, c0, c1, c2, c3, c4 int32
	var c5, bb, c6, c7, c8, bc, c9, bd, be, z, da, bf, L, Y, bg, db int32
	var dc, bh, dd, de, df, dg, dh, bi, di, dj, Z, bj, dk, dl, dm, dn int32
	var do, dp, dq, bk, dr, ds, aa, dt, bl, ar, du, dv, A, dw, bm, dx int32
	var bn, dy, dz, dA, dB, dC, dD, bo, dE, dF, dG, bp, bq, dH, br, B int32
	var dI, bs, bt, C, N, i, dJ, dK, as, dL, dM, dN, dO, dP, at, dQ int32
	var dR, dS, O, bu, bv, dT, dU, dV, dW, dX, dY, dZ, bw, d0, bx, d1 int32
	var ab, ac, d2, by, au, d3, d4, u, d5, av, bz, d6, bA, bB, d7, d8 int32
	var d9, ea, eb, ec, aw, ed, ee, ef, bC, eg, bD, bE, s, eh, ei, ej int32
	var ek, f, el, D, em, en, eo, ep, eq, E, er, es, et, eu, ev, ew int32
	var c, bF, bG, ad, ax, ae, ex, ey, ez, eA, eB, eC, eD, ay, eE, az int32
	var eF, bH, bI, af, aA, eG, aB, aC, aD, bJ, eH, P, ag, ah, ai, aj int32
	var eI, bK, eJ, eK, aE, eL, aF, aG, aH, aI, aJ, eM, eN, bL, eO, bM int32
	var ak, eP, bN, bO, bP, bQ, bR, bS, eQ, eR, eS, eT, eU, eV, F, eW int32
	var eX, eY, bT, eZ, bU, e0, e1, e2, aK, e3, e4, bV, aL, e5, bW, bX int32
	var e6, aM, e7, aN, G, v, e8, e9, fa, Q, fb, fc, bY, bZ, fd, fe int32
	var ff, R, fg, b0, fh, fi, fj, fk, fl, fm, fn, b1, fo, fp, fq, fr int32
	var fs, ft, fu, b2, fv, fw, al, fx, b3, fy, fz, aO, fA, fB, fC, fD int32
	var fE, fF, b4, fG, fH, fI, fJ, fK, b5, fL, t, fM, fN, fO, fP, b6 int32
	var fQ, am, b7, fR, fS, fT, b8, fU, b9, H, fV, j, k, l, n, o int32
	var p, q, fW, fX, fY, fZ, f0, f1, g, f2, f3, f4 int32
	var f5, ca, aP, aQ int64
	w = 0
	cb = m.G1
	if cb == 2 {
		goto l
	}
	h = l0
	I = l1
	J = l2
	an = l3
	aR = w
	aS = w
	aT = w
	aU = w
	aV = w
	ca = 0
m:
	cp = m.G1
	if cp == 2 {
		goto n
	}
	e = w
o:
	cw = m.G1
	if cw == 0 {
		goto p
	}
	x = aR
	ao = aS
	S = aT
	r = aU
	ap = aV
q:
	cy = m.G1
	if cy == 0 {
		goto r
	}
	K = x
	U = ao
	V = ap
	aQ = ca
s:
	cD = m.G1
	if cD|U == 0 {
		goto t
	}
	cE = m.G1
	a3 = 0
	if base.B2i32(cE == a3)|base.B2i32(e == a3) != 0 {
		goto u
	}
	bd = K
v:
	be = U
	z = bd
w:
	da = m.G1
	if da == 0 {
		goto x
	}
	L = be
	Y = S
y:
	bg = 1
	db = m.G1
	if db|Y == 0 {
		B = L<<(uint(bg)%32) | bg
		goto z
	}
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	br = L
B:
	B = br
z:
	dI = m.G1
	if dI == 0 {
		goto C
	}
	C = I
	N = Y
	i = V
D:
	dJ = m.G1
	if dJ|i != 0 {
		goto E
	}
	bE = 1
	s = N<<(uint(bE)%32) | bE
F:
	eh = m.G1
	if eh == 0 {
		goto G
	}
H:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	f = z
J:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	bU = C
L:
	e0 = m.G1
	if e0 == 0 {
		goto M
	}
	aN = h
	G = bU
	v = B
N:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
	Q = aN
P:
	fb = m.G1
	fc = m.G1
	if fc != 0 {
		goto Q
	}
	bY = base.B2i32(Q != 2)
R:
	if bY != 0 {
		goto S
	}
	bZ = 1
T:
	if bZ != 0 {
		goto U
	}
	am = Q
	b7 = f
V:
	fR = m.G1
	if fR == 0 {
		goto W
	}
	b9 = b7
X:
	H = b9
b:
	fV = m.G1
	if fV == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 44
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
	f5 = *(*int64)(unsafe.Add(a, uint32(d)+36))
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = cg
	I = co
	J = ch
	an = ci
	aR = ck
	aS = cj
	aT = cl
	aU = cm
	aV = cn
	ca = f5
	goto m
a:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = q
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = aQ
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 44
	m.StepsLeft = b
	return 0
n:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	e = cv
	goto o
p:
	cx = m.G0
	aW = cx - 16
	m.G0 = aW
	aX = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+80)))
	x = 10
	ao = aY
	S = aX
	r = aW
	ap = base.B2i32(aY == 0)
	goto q
r:
	if ap != 0 {
		H = x
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if T == 0 {
		H = x
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	cz = base.B2i32(aZ&32 == 0)
	if aZ&32 == 0 {
		goto Z
	}
	a0 = T + 12
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	if cB == 0 {
		H = x
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	if cC <= 0 {
		H = x
		goto b
	}
	aP = *(*int64)(unsafe.Add(a, uint32(S+96)))
	K = base.I32_wrap_i64(int64(uint64(aP) >> 32))
	U = base.B2i32(4611686018427387903 < uint64(aP))
	V = cz
	aQ = aP
	goto s
Z:
	cA = *(*int32)(unsafe.Add(a, uint32(T+20)))
	a0 = cA
	goto aa
t:
	a1 = 1
	a2 = K << (uint(a1) % 32)
	be = a2
	z = a2 | a1
	goto w
u:
	a4 = 0
	cF = m.G1
	if cF == 2 {
		goto ab
	}
	W = K
	a6 = a4
ac:
	cM = m.G1
	if cM == 2 {
		goto ad
	}
	a7 = a4
ae:
	cT = m.G1
	if cT == 0 {
		goto af
	}
	X = a6
ag:
	cV = m.G1
	a8 = 0
	if base.B2i32(cV == a8)|base.B2i32(a7 == a8) != 0 {
		goto ah
	}
	y = X
ai:
	cY = m.G1
	if cY == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c9 = m.G1
	if c9 == 1 {
		j = h
		k = I
		l = K
		n = U
		o = S
		p = V
		q = 0
		goto a
	}
	bd = bc
	goto v
ab:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(a5)))
	cL = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	W = cK
	a6 = cL
	goto ac
ak:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = W
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = X
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	bc = 0
	goto d
ad:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	a7 = cS
	goto ae
af:
	cU = *(*int32)(unsafe.Add(a, _consts[61]))
	X = cU
	goto ag
ah:
	aq = 1
	m.StepsLeft = b - 1
	cW = Fn4221(m, X, aq, aq)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == aq {
		goto ak
	}
	y = cW
	goto ai
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a9&16384 != 0 {
		goto al
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = W
	ba = 1
am:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = ba
	bc = y
	goto d
al:
	*(*int32)(unsafe.Add(a, uint32(y))) = a9&-16744449 | 32768
	ba = W
	goto am
x:
	bf = base.I32_wrap_i64(aQ)
	L = bf
	Y = base.B2i32(1073741823 < uint32(bf))
	goto y
A:
	bh = 0
	dd = m.G1
	if dd == 2 {
		goto an
	}
	Z = L
	bj = bh
ao:
	dk = m.G1
	if dk == 2 {
		goto ap
	}
	bk = bh
aq:
	dr = m.G1
	if dr == 0 {
		goto ar
	}
	aa = bj
as:
	dt = m.G1
	bl = 0
	if base.B2i32(dt == bl)|base.B2i32(bk == bl) != 0 {
		goto at
	}
	A = aa
au:
	dw = m.G1
	if dw == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bq = 1
	dH = m.G1
	if dH == bq {
		j = h
		k = I
		l = z
		n = L
		o = Y
		p = V
		q = bq
		goto a
	}
	br = bp
	goto B
an:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 8
	dh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(bi)))
	dj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	Z = di
	bj = dj
	goto ao
aw:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = Z
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = aa
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 8
	bp = 0
	goto e
ap:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bk = dq
	goto aq
ar:
	ds = *(*int32)(unsafe.Add(a, _consts[61]))
	aa = ds
	goto as
at:
	ar = 1
	m.StepsLeft = b - 1
	du = Fn4221(m, aa, ar, ar)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == ar {
		goto aw
	}
	A = du
	goto au
av:
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	if bm&16384 != 0 {
		goto ax
	}
	dx = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = Z
	bn = 1
ay:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = bn
	bp = A
	goto e
ax:
	*(*int32)(unsafe.Add(a, uint32(A))) = bm&-16744449 | 32768
	bn = Z
	goto ay
C:
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	bt = 1
	C = I<<(uint(bt)%32) | bt
	N = bs
	i = base.B2i32(bs+1073741824 < 0)
	goto D
E:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 2) != 0 {
		goto az
	}
	bD = N
aA:
	s = bD
	goto F
az:
	as = 0
	dL = m.G1
	if dL == 2 {
		goto aB
	}
	O = N
	bu = as
	bv = as
aC:
	dT = m.G1
	if dT == 2 {
		goto aD
	}
	bw = as
aE:
	d0 = m.G1
	if d0 == 0 {
		goto aF
	}
	ab = bu
	ac = bv
aG:
	d2 = m.G1
	by = 0
	if base.B2i32(d2 == by)|base.B2i32(bw == by) != 0 {
		goto aH
	}
	u = ab
aI:
	d5 = m.G1
	if d5 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eg = m.G1
	if eg == 1 {
		j = h
		k = C
		l = z
		n = B
		o = N
		p = i
		q = 2
		goto a
	}
	bD = bC
	goto aA
aB:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 12
	dP = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(at)))
	dR = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(at)+8))
	O = dQ
	bu = dR
	bv = dS
	goto aC
aK:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = O
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = ac
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 12
	bC = 0
	goto f
aD:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bw = dZ
	goto aE
aF:
	bx = O >> 31
	d1 = *(*int32)(unsafe.Add(a, _consts[61]))
	ab = d1
	ac = bx ^ O - bx
	goto aG
aH:
	au = 1
	m.StepsLeft = b - 1
	d3 = Fn4221(m, ab, au, au)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == au {
		goto aK
	}
	u = d3
	goto aI
aJ:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if av&16384 != 0 {
		goto aL
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(u+16)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = ac
	bA = av
	bB = 1
aM:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = bB
	if O < 0 {
		goto aN
	}
aO:
	bC = u
	goto f
aL:
	bz = av&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(u))) = bz
	bA = bz
	bB = ac
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(u))) = bA & -8193
	goto aO
G:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(r))) = z
	goto H
I:
	m.StepsLeft = b - 1
	ej = Fn4013(m, 4, r)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		j = h
		k = C
		l = z
		n = B
		o = s
		p = i
		q = 3
		goto a
	}
	f = ej
	goto J
K:
	D = 0
	em = m.G1
	if em == 2 {
		goto aP
	}
	c = f
	bF = D
	bG = D
	ad = D
	ax = D
	ae = D
aQ:
	ex = m.G1
	if ex == 2 {
		goto aR
	}
	ay = D
aS:
	eE = m.G1
	if eE != 0 {
		goto aT
	}
	az = base.B2i32(c == 0)
aU:
	eF = m.G1
	if eF == 0 {
		goto aV
	}
	af = az
	aA = bG
aW:
	eG = m.G1
	if eG == 0 {
		goto aX
	}
	P = af
	ag = aA
	ah = ad
	ai = ax
	aj = ae
aY:
	eI = m.G1
	bK = 0
	if base.B2i32(eI == bK)|base.B2i32(ay == bK) != 0 {
		goto aZ
	}
	aE = ag
a0:
	eL = m.G1
	if eL == 0 {
		goto a1
	}
a2:
	aF = P
	aG = aE
	aH = ah
	aI = ai
	aJ = aj
g:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(ay == 1) != 0 {
		goto a3
	}
	bM = c
a4:
	ak = bM
c:
	eP = m.G1
	if eP == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eZ = m.G1
	if eZ == 1 {
		j = h
		k = C
		l = f
		n = B
		o = s
		p = i
		q = 4
		goto a
	}
	bU = bT
	goto L
aP:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 24
	eq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(E)))
	es = *(*int32)(unsafe.Add(a, uint32(E)+12))
	et = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(E)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = er
	bF = ew
	bG = ev
	ad = es
	ax = et
	ae = eu
	goto aQ
i:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bS
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bR
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 24
	bT = 0
	goto h
aR:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	ay = eD
	goto aS
aT:
	az = bF
	goto aU
aV:
	if az != 0 {
		ak = c
		goto c
	}
	if c&3 != 0 {
		ak = c
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = bH & 2048
	if bI != 0 {
		ak = c
		goto c
	}
	af = bH & 16789504
	aA = bI
	goto aW
aX:
	if af != 0 {
		aF = af
		aG = aA
		aH = ad
		aI = ax
		aJ = ae
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aC = c + 16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD <= aB {
		aF = aB
		aG = aD
		aH = ad
		aI = aC
		aJ = ae
		goto g
	}
	bJ = c + 20
	eH = *(*int32)(unsafe.Add(a, uint32(bJ)))
	P = aB
	ag = aD
	ah = eH
	ai = aC
	aj = bJ
	goto aY
aZ:
	m.StepsLeft = b - 1
	eJ = Fn5845(m, ah, P, 4, ag)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		bN = P
		bO = ag
		bP = ah
		bQ = ai
		bR = aj
		bS = 0
		goto i
	}
	aE = eJ
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(ai))) = P
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE
	goto a2
a3:
	m.StepsLeft = b - 1
	eN = Fn7663(m, c)
	a = m.M
	b = m.StepsLeft
	bL = 1
	eO = m.G1
	if eO == bL {
		bN = aF
		bO = aG
		bP = aH
		bQ = aI
		bR = aJ
		bS = bL
		goto i
	}
	bM = eN
	goto a4
a5:
	bT = ak
	goto h
M:
	e1 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+80)))
	aK = *(*int32)(unsafe.Add(a, uint32(e2+8)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+1)))
	if e3&32 != 0 {
		goto a6
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aK+20)))
	bV = e4
a7:
	aL = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	bW = 0
	bX = base.B2i32(e5&32 == bW)
	if bX == bW {
		goto a8
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aL+20)))
	aM = e6
a9:
	e7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = aM
	G = bX
	v = e7
	goto N
a6:
	bV = aK + 12
	goto a7
a8:
	aM = aL + 12
	goto a9
O:
	m.StepsLeft = b - 1
	e9 = Fn6035(m, v, f)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		j = aN
		k = G
		l = f
		n = v
		o = s
		p = i
		q = 5
		goto a
	}
	Q = e9
	goto P
Q:
	bY = G
	goto R
S:
	bZ = fb
	goto T
U:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 6) != 0 {
		goto ba
	}
	R = Q
bb:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(e == 7) != 0 {
		goto bc
	}
	t = f
bd:
	fM = m.G1
	if fM == 0 {
		goto be
	}
bf:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 8) != 0 {
		goto bg
	}
	b6 = R
bh:
	fQ = m.G1
	if fQ == 0 {
		H = t
		goto b
	}
	am = b6
	b7 = t
	goto V
ba:
	m.StepsLeft = b - 1
	fe = Fn7020(m, J, an, v, f)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		j = Q
		k = G
		l = f
		n = v
		o = s
		p = i
		q = 6
		goto a
	}
	R = fe
	goto bb
bc:
	b0 = 0
	fh = m.G1
	if fh == 2 {
		goto bi
	}
	b1 = b0
bj:
	fo = m.G1
	if fo == 2 {
		goto bk
	}
	b2 = b0
bl:
	fv = m.G1
	if fv == 0 {
		goto bm
	}
	al = b1
bn:
	fx = m.G1
	b3 = 0
	if base.B2i32(fx == b3)|base.B2i32(b2 == b3) != 0 {
		goto bo
	}
	aO = al
bp:
	fA = m.G1
	if fA == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fL = m.G1
	if fL == 1 {
		j = R
		k = G
		l = f
		n = v
		o = s
		p = i
		q = 7
		goto a
	}
	t = b5
	goto bd
bi:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	b1 = fn
	goto bj
br:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + b4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = al
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + b4
	b5 = 0
	goto j
bk:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	b2 = fu
	goto bl
bm:
	fw = *(*int32)(unsafe.Add(a, _consts[68]))
	al = fw
	goto bn
bo:
	m.StepsLeft = b - 1
	fy = Fn5649(m, al, 8, 40)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		goto br
	}
	aO = fy
	goto bp
bq:
	*(*int64)(unsafe.Add(a, uint32(aO+12))) = 2
	b5 = aO
	goto j
be:
	if t == 0 {
		goto k
	}
	if t&3 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 0
k:
	goto bf
bg:
	m.StepsLeft = b - 1
	fO = Fn4031(m, R, t)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		j = R
		k = G
		l = t
		n = v
		o = s
		p = i
		q = 8
		goto a
	}
	b6 = fO
	goto bh
W:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if fS&32 != 0 {
		goto bs
	}
	fT = *(*int32)(unsafe.Add(a, uint32(am+20)))
	b8 = fT
bt:
	fU = *(*int32)(unsafe.Add(a, uint32(b8+20)))
	b9 = fU
	goto X
bs:
	b8 = am + 12
	goto bt
Y:
	m.G0 = r + 16
	m.StepsLeft = b
	return H
}
func Fn7190(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, Z, aa, ab, ac, ad, n, ae, af, ag, e, A, B, ah, ai, aj int32
	var ak, al, am, an, o, ao, ap, C, D, E, p, f, aq, ar, F, as int32
	var at, au, av, aw, G, ax, ay, q, h, az, aA, aB, aC, aD, aE, aF int32
	var H, aG, aH, I, aI, J, aJ, aK, aL, aM, aN, aO, aP, aQ, K, aR int32
	var aS, aT, aU, aV, aW, i, aX, r, aY, aZ, a0, a1, a2, s, a3, a4 int32
	var a5, j, L, N, a6, a7, a8, a9, ba, bb, bc, t, bd, be, c, u int32
	var bf, bg, k, d, v, bh, O, bi, bj, w, bk, l, x, bl, bm, P int32
	var bn, Q, bo, R, S, T, bp, bq, br, bs, bt, bu, y, bv, bw, bx int32
	var U, V, by, W, bz, X, Y, bA, bB, bC, bD, bE, bF, z, bG, bH int32
	var bI int32
	g = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	e = l0
	A = g
	B = g
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	o = g
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	E = g
	p = A
	f = B
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
k:
	ar = m.G1
	F = 0
	if base.B2i32(ar == F)|base.B2i32(o == F) != 0 {
		goto l
	}
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	i = e
q:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	W = i
s:
	bz = m.G1
	if bz == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	e = ae
	A = ag
	B = af
	goto e
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = Y
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(z))) = X
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 12
	m.StepsLeft = b
	return 0
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	o = an
	goto g
h:
	ap = m.G0
	C = ap - 16
	m.G0 = C
	D = e - 1
	E = base.B2i32(uint32(D) < 14)
	p = D
	f = C
	goto i
j:
	if E != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto k
l:
	as = m.G1
	if as == 2 {
		goto u
	}
	q = 25296334
	h = f
v:
	az = m.G1
	if az == 2 {
		goto w
	}
	H = 0
x:
	aG = m.G1
	if aG == 0 {
		goto y
	}
z:
	aI = m.G1
	J = 0
	if base.B2i32(aI == J)|base.B2i32(H == J) != 0 {
		goto A
	}
B:
	aK = m.G1
	if aK == 0 {
		goto C
	}
D:
	aU = m.G1
	if aU == 1 {
		X = e
		Y = 0
		goto a
	}
	goto m
u:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 8
	aw = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(G)+4))
	q = ax
	h = ay
	goto v
E:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = h
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 8
	goto D
w:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	H = aF
	goto x
y:
	aH = m.G0
	I = aH - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h
	goto z
A:
	m.StepsLeft = b - 1
	Fn5111(m, q, h)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto E
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn5114(m)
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
	i = p*18 + 27761008
	goto q
r:
	r = 0
	aY = m.G1
	if aY == 2 {
		goto F
	}
	j = i
	L = r
	N = r
G:
	a6 = m.G1
	if a6 == 2 {
		goto H
	}
	t = r
I:
	bd = m.G1
	if bd == 0 {
		goto J
	}
	k = j
	d = L
	v = N
K:
	bh = m.G1
	O = 0
	if base.B2i32(bh == O)|base.B2i32(t == O) != 0 {
		goto L
	}
	w = k
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
	l = w
	x = v
O:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(t == 1) != 0 {
		goto P
	}
	Q = l
Q:
	bo = m.G1
	if bo == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = 1
	by = m.G1
	if by == V {
		X = i
		Y = V
		goto a
	}
	W = U
	goto s
F:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 12
	a2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = a3
	L = a5
	N = a4
	goto G
c:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = T
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = S
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 12
	U = 0
	goto b
H:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	t = bc
	goto I
J:
	be = m.G0
	c = be - 32
	m.G0 = c
	m.StepsLeft = b - 1
	u = Fn12742(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	bf = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bf
	bg = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(bg)
	k = c + 4
	d = c
	v = u
	goto K
L:
	m.StepsLeft = b - 1
	bi = Fn9542(m, k)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		R = k
		S = v
		T = 0
		goto c
	}
	w = bi
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	l = d + 4
	x = d + 30
	goto O
P:
	m.StepsLeft = b - 1
	bm = Fn9516(m, 28512304, l, x)
	a = m.M
	b = m.StepsLeft
	P = 1
	bn = m.G1
	if bn == P {
		R = l
		S = x
		T = P
		goto c
	}
	Q = bm
	goto Q
R:
	m.G0 = d + 32
	U = Q
	goto b
t:
	m.G0 = f + 16
	m.StepsLeft = b
	return W
}
func Fn7207(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ck, cl, cm, cn, co, c, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, f, x, bd, be, bf, bg, bh, ao, aO int32
	var y, i, j, k, l, n, o, cF, cG, cH, cI, cJ, cK, cL, s, cM int32
	var cN, aw, bi, cO, t, p, ax, h, z, cP, bj, cQ, cR, ay, cS, aP int32
	var q, aQ, bk, ap, bl, A, az, aR, bm, cT, bn, cU, aA, aB, bo, bp int32
	var bq, br, cV, bs, cW, bt, bu, aS, bv, cX, bw, bx, by, bz, aC, B int32
	var r, aq, aD, C, cY, bA, aE, ar, aF, cZ, bB, c0, c1, c2, c3, c4 int32
	var aT, c5, c6, c7, aG, aU, aV, c8, c9, da, db, dc, dd, de, df, bC int32
	var dg, dh, bD, di, dj, dk, dl, dm, dn, do, aW, dp, dq, dr, bE, bF int32
	var ds, aX, dt, bG, du, dv, dw, dx, dy, dz, dA, D, dB, dC, dD, dE int32
	var dF, dG, dH, bH, dI, dJ, bI, aH, dK, bJ, dL, dM, bK, bL, aY, dN int32
	var bM, dO, dP, dQ, dR, dS, dT, bN, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var bO, E, aI, aJ, d2, bP, d3, bQ, aK, d4, bR, bS, as, F, G, H int32
	var I, J, aZ, g, a0, a1, a2, a3, a4, d5, d6, d7, d8, d9, bT, bU int32
	var bV, ea, at, bW, eb, bX, bY, bZ, a5, b0, b1, a6, b2, b3, ec, b4 int32
	var a7, ed, a8, b5, ee, b6, ef, eg, au, u, av, aL, K, L, eh, ei int32
	var ej, aM, ek, b7, a9, b8, b9, el, ca, em, cb, ba, en, eo, ep, eq int32
	var er, es, cc, et, eu, bb, aN, ev, ew, ex, ey, ez, eA, eB, cd, eC int32
	var eD, ce, eE, cf, eF, eG, eH, eI, eJ, eK, eL, eM, cg, eN, eO, eP int32
	var eQ, eR, v, N, O, P, Q, R, w, S, T, U, V, W, X, Y int32
	var eS, bc, eT, ch, ci, cj, eU, eV, eW, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, eX, eY, eZ, e0, e1, e2, d, e3 int32
	var e4, e5 int32
	var e6, e7, e8 int64
	e = 0
	ck = m.G1
	if ck == 2 {
		goto h
	}
	f = l0
	x = l1
	bd = e
	be = e
	bf = e
	bg = e
	bh = e
	ao = e
	aO = e
	y = e
	i = e
	j = e
	k = e
	l = e
	n = e
	o = e
i:
	cF = m.G1
	if cF == 2 {
		goto j
	}
	s = e
k:
	cM = m.G1
	if cM == 0 {
		goto l
	}
	t = bd
	p = be
	ax = bf
	h = bg
	z = bh
m:
	cP = m.G1
	bj = 0
	if base.B2i32(cP == bj)|base.B2i32(s == bj) != 0 {
		goto n
	}
	ay = ax
o:
	cS = m.G1
	if cS == 0 {
		goto p
	}
	aC = t
	B = ay
	r = z
	aq = ao
	aD = aO
	C = y
q:
	cY = m.G1
	if cY == 0 {
		goto r
	}
	aE = aC
	ar = p
	aF = aq
s:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
	aX = aE
u:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(s == 2) != 0 {
		goto v
	}
w:
	d0 = m.G1
	if d0 == 0 {
		goto x
	}
	bO = aX
y:
	E = bO
	aI = ar
	aJ = aF
c:
	d2 = m.G1
	if d2 == 0 {
		goto z
	}
	bR = E
	bS = aI
	as = aD
	F = C
	G = i
	H = j
	I = k
	J = l
A:
	aZ = bR
	g = bS
	a0 = B
	a1 = r
	a2 = aJ
	a3 = n
	a4 = o
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = m.G1
	if d5 == 0 {
		goto C
	}
	au = aZ
	u = a0
	av = a1
	aL = a2
	K = a3
	L = a4
D:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(s == 3) != 0 {
		goto E
	}
	aM = aL
F:
	ek = m.G1
	if aM != 0 {
		goto G
	}
	b7 = 1
H:
	if b7 == 0 {
		goto I
	}
	em = m.G1
	if em == 0 {
		goto J
	}
	ba = f
K:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(s == 4) != 0 {
		goto L
	}
M:
	eR = m.G1
	if eR == 0 {
		goto N
	}
	v = ba
	N = au
	O = g
	P = u
	Q = av
	R = aM
	w = as
	S = F
	T = G
	U = H
	V = I
	W = J
	X = K
	Y = L
b:
	eS = m.G1
	if eS == 0 {
		goto O
	}
	ci = N
	cj = O
P:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(s == 5) != 0 {
		goto Q
	}
R:
	eW = m.G1
	if eW == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
h:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + -64
	co = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = cp
	x = cE
	bd = cr
	be = cq
	bf = cs
	bg = ct
	bh = cu
	ao = cv
	aO = cw
	y = cx
	i = cy
	j = cz
	k = cA
	l = cB
	n = cC
	o = cD
	goto i
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = an
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = am
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - -64
	m.StepsLeft = b
	return
j:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	s = cL
	goto k
l:
	cN = m.G0
	aw = cN - 16
	m.G0 = aw
	bi = *(*int32)(unsafe.Add(a, uint32(x+8)))
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = f
	t = cO
	p = bi
	ax = bi + 36
	h = aw
	z = aw + 12
	goto m
n:
	m.StepsLeft = b - 1
	cQ = Fn9448(m, ax, f, z)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		Z = f
		aa = t
		ab = p
		ac = ax
		ad = z
		ae = ao
		af = aO
		ag = y
		ah = i
		ai = j
		aj = k
		ak = l
		al = n
		am = o
		an = 0
		goto a
	}
	ay = cQ
	goto o
p:
	if ay == 0 {
		goto U
	}
	aP = 0
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if q == aP {
		v = f
		N = t
		O = p
		P = q
		Q = z
		R = ao
		w = aP
		S = y
		T = i
		U = j
		V = k
		W = l
		X = n
		Y = o
		goto b
	}
	aQ = q + 4
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ap = 0
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if bl == ap {
		goto V
	}
	A = bl
	az = ap
	aR = ap
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	cT = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if t == cT {
		goto X
	}
	if bm&2 != 0 {
		aA = az
		aB = aR
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(A+4)))
	aA = cU | az
	aB = aR
d:
	bo = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if bo != 0 {
		A = bo
		az = aA
		aR = aB
		goto W
	}
	bp = aA
	bq = aB
Y:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = bp
	if bq == 0 {
		v = f
		N = t
		O = p
		P = q
		Q = aQ
		R = bk
		w = aP
		S = y
		T = i
		U = j
		V = k
		W = l
		X = n
		Y = o
		goto b
	}
	br = f + 8
	cV = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = cV - 1
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	cW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bt = 0
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if bu == bt {
		goto Z
	}
	aS = bu
	bv = bt
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aS)))
	bw = 1
	bx = int32(uint32(cX^-1)>>(uint(bw)%32))&bw + bv
	by = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	if by != 0 {
		aS = by
		bv = bx
		goto aa
	}
	bz = bx
ab:
	aC = f
	B = q
	r = cW
	aq = bk
	aD = bs
	C = bz
	goto q
U:
	v = f
	N = t
	O = p
	P = ay
	Q = z
	R = ao
	w = 0
	S = y
	T = i
	U = j
	V = k
	W = l
	X = n
	Y = o
	goto b
V:
	bp = ap
	bq = ap
	goto Y
X:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(q+16))) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(A))) = bm | 2
	aA = az
	aB = bn
	goto d
Z:
	bz = 0
	goto ab
r:
	if r != 0 {
		E = aC
		aI = p
		aJ = aq
		goto c
	}
	bA = base.B2i32(aq == 0)
	if aq == 0 {
		E = aC
		aI = p
		aJ = bA
		goto c
	}
	aE = p + 36
	ar = h + 8
	aF = bA
	goto s
t:
	bB = 0
	c0 = m.G1
	if c0 == 2 {
		goto ac
	}
	aG = aE
	aU = ar
	aV = bB
ad:
	c8 = m.G1
	c9 = m.G1
	if c9 == 2 {
		goto ae
	}
	bC = bB
af:
	if base.B2i32(c8 == 0)|base.B2i32(bC == 0) != 0 {
		goto ag
	}
	bD = aG
ah:
	di = m.G1
	if di == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bF = 1
	ds = m.G1
	if ds == bF {
		Z = f
		aa = aE
		ab = ar
		ac = B
		ad = r
		ae = aF
		af = aD
		ag = C
		ah = i
		ai = j
		aj = k
		ak = l
		al = n
		am = o
		an = bF
		goto a
	}
	aX = bE
	goto u
ac:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 12
	c4 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aG = c5
	aU = c6
	aV = c7
	goto ad
aj:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aG
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aV
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	bE = 0
	goto e
ae:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bC = df
	goto af
ag:
	m.StepsLeft = b - 1
	dg = Fn9462(m, aG, aU, aV)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aj
	}
	bD = dg
	goto ah
ai:
	bE = bD
	goto e
v:
	bG = 0
	du = m.G1
	if du == 2 {
		goto ak
	}
	D = B
al:
	dB = m.G1
	if dB == 2 {
		goto am
	}
	bH = bG
an:
	dI = m.G1
	dJ = m.G1
	if dJ != 0 {
		goto ao
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if bI != 0 {
		goto ap
	}
aq:
	dL = 1
	*(*uint8)(unsafe.Add(a, uint32(D+16))) = uint8(dL)
	dM = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bK = dM
ar:
	if bK != 0 {
		goto as
	}
	bL = 1
at:
	aY = 0
	dN = m.G1
	if base.B2i32(dN == aY)|base.B2i32(bH == aY) != 0 {
		goto au
	}
	bM = aY
av:
	if bM != 0 {
		goto aw
	}
f:
	dZ = m.G1
	if dZ == 1 {
		Z = f
		aa = aX
		ab = ar
		ac = B
		ad = r
		ae = aF
		af = aD
		ag = C
		ah = i
		ai = j
		aj = k
		ak = l
		al = n
		am = o
		an = 2
		goto a
	}
	goto w
ak:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	D = dA
	goto al
ax:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bN
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = D
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + bN
	goto f
am:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bH = dH
	goto an
ao:
	bK = bG
	goto ar
ap:
	aH = bI
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = dK | 2
	bJ = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	if bJ != 0 {
		aH = bJ
		goto ay
	}
	goto aq
as:
	bL = dI
	goto at
au:
	bM = bL
	goto av
aw:
	m.StepsLeft = b - 1
	Fn11513(m, D)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto ax
	}
	goto f
x:
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bO = d1
	goto y
z:
	bP = 1
	d3 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if C != d3 {
		v = f
		N = E
		O = aI
		P = B
		Q = r
		R = aJ
		w = bP
		S = C
		T = i
		U = j
		V = k
		W = l
		X = n
		Y = o
		goto b
	}
	bQ = E + 4
	aK = *(*int32)(unsafe.Add(a, uint32(bQ)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	bR = bQ
	bS = 0
	as = bP
	F = aK + 86
	G = r | r<<5&768
	H = d4
	I = aK + 88
	J = aK + 80
	goto A
C:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if d6&128 == 0 {
		goto az
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(J)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+24)))
	bT = d9
aA:
	if uint32(bT) <= uint32(g) {
		v = f
		N = aZ
		O = g
		P = a0
		Q = a1
		R = a2
		w = as
		S = F
		T = G
		U = H
		V = I
		W = J
		X = a3
		Y = a4
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bV = 0
	ea = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	at = *(*int32)(unsafe.Add(a, uint32(ea+60)))
	bW = *(*int32)(unsafe.Add(a, uint32(at)))
	switch bW {
	case 0:
		a8 = bV
		goto g
	case 1:
		goto aB
	default:
	}
	eb = *(*int32)(unsafe.Add(a, uint32(at+4)))
	bX = at + (eb+bW<<3+15)&-8
	if g <= 53 {
		goto aC
	}
	a5 = g - 54
	b0 = bX + int32(uint32(a5)>>9)*80
	b1 = b0 + 48
	a6 = int32(uint32(a5)>>6) & 7
	if a6 != 0 {
		goto aD
	}
	b3 = 0
aE:
	e8 = *(*int64)(unsafe.Add(a, uint32(b1+a6<<3+16)))
	ec = *(*int32)(unsafe.Add(a, uint32(b1)))
	b4 = base.I32_wrap_i64(base.I64_popcnt(e8<<(uint(base.I64_extend_i32_u(a5^-1))%64))) + (ec + b3)
aF:
	a7 = at + b4<<3
aG:
	if a7 == 0 {
		a8 = bV
		goto g
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(a7+4))))
	a8 = ed
g:
	b5 = 12
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(bU+b5))))
	b6 = H + g<<2
	ef = *(*int32)(unsafe.Add(a, uint32(b6)))
	eg = *(*int32)(unsafe.Add(a, _consts[69]))
	au = a8
	u = b6
	av = ee
	aL = eg
	K = ef
	L = h + b5
	goto D
az:
	d7 = *(*int32)(unsafe.Add(a, uint32(I)))
	bT = d7 & 8191
	goto aA
aB:
	a7 = at + 8
	goto aG
aC:
	bY = 9
	bZ = base.I32_div_s(g, bY)
	e6 = *(*int64)(unsafe.Add(a, uint32(bX+bZ<<3)))
	b4 = base.I32_wrap_i64(int64(uint64(e6)>>(uint(base.I64_extend_i32_u((g-bZ*bY)*7))%64))) & 127
	goto aF
aD:
	e7 = *(*int64)(unsafe.Add(a, uint32(b0+56)))
	b2 = 9
	b3 = base.I32_wrap_i64(int64(uint64(e7)>>(uint(base.I64_extend_i32_u(a6*b2-b2))%64))) & 511
	goto aE
E:
	m.StepsLeft = b - 1
	ei = Fn9448(m, aL, K, L)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		Z = f
		aa = au
		ab = g
		ac = u
		ad = av
		ae = aL
		af = as
		ag = F
		ah = G
		ai = H
		aj = I
		ak = J
		al = K
		am = L
		an = 3
		goto a
	}
	aM = ei
	goto F
G:
	b7 = ek
	goto H
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b8 = av | G
	if b8&au != 0 {
		goto aH
	}
	b9 = 8
aI:
	el = *(*int32)(unsafe.Add(a, uint32(a9+b9)))
	*(*int32)(unsafe.Add(a, uint32(u))) = el
	ca = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	aZ = ca
	g = g + ca
	a0 = u
	a1 = b8
	a2 = a9
	a3 = K
	a4 = L
	goto B
aH:
	b9 = 12
	goto aI
J:
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	ba = cb
	goto K
L:
	eo = m.G1
	if eo == 2 {
		goto aJ
	}
	bb = 25224615
	aN = h
aK:
	ev = m.G1
	if ev == 2 {
		goto aL
	}
	cd = 0
aM:
	eC = m.G1
	if eC == 0 {
		goto aN
	}
aO:
	eE = m.G1
	cf = 0
	if base.B2i32(eE == cf)|base.B2i32(cd == cf) != 0 {
		goto aP
	}
aQ:
	eG = m.G1
	if eG == 0 {
		goto aR
	}
aS:
	eQ = m.G1
	if eQ == 1 {
		Z = ba
		aa = au
		ab = g
		ac = u
		ad = av
		ae = aM
		af = as
		ag = F
		ah = G
		ai = H
		aj = I
		ak = J
		al = K
		am = L
		an = 4
		goto a
	}
	goto M
aJ:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 8
	es = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(cc)))
	eu = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	bb = et
	aN = eu
	goto aK
aT:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = bb
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = aN
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 8
	goto aS
aL:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	cd = eB
	goto aM
aN:
	eD = m.G0
	ce = eD - 16
	m.G0 = ce
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = aN
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5111(m, bb, aN)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto aT
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bc = x + 4
	eT = *(*int32)(unsafe.Add(a, uint32(bc)))
	ch = w + eT
	*(*int32)(unsafe.Add(a, uint32(bc))) = ch
	ci = ch
	cj = bc
	goto P
Q:
	m.StepsLeft = b - 1
	Fn7205(m, v, 3486, x)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		Z = v
		aa = ci
		ab = cj
		ac = P
		ad = Q
		ae = R
		af = w
		ag = S
		ah = T
		ai = U
		aj = V
		ak = W
		al = X
		am = Y
		an = 5
		goto a
	}
	goto R
S:
	m.G0 = h + 16
	goto T
}
func Fn7582(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, c4, c5, t, q, c6, c7, am, c8, u, a5, a6, a7, a8, a9, ba float64
	var r, bb, d, an, e, bc, bd, be, z, F, G, H, I, J, bf, K float64
	var bg, bh, bi, L, ao, bj, bk, bl, bm, f, s, c9, ap, bn, bo, bp float64
	var bq, j, k float64
	var aq, da, db, dc, dd, de, A, df, dg, dh, v, h, br, di, dj, dk int32
	var dl, dm, dn, do, i, dp, dq, bs, ar, c, dr, bt, bu, ds, dt, bv int32
	var N, B, du, bw, bx, dv, dw, dx, dy, C, dz, as, dA, dB, at, dC int32
	var au, O, dD, dE, dF, dG, dH, dI, by, dJ, P, dK, dL, dM, dN, dO int32
	var dP, dQ, av, dR, bz, dS, dT, dU, bA, bB, dV, bC, dW, dX, dY, bD int32
	var dZ, d0, d1, d2, d3, d4, bE, d5, d6, d7, d8, aw, bF, d9, ax, bG int32
	var Q, ay, ea, bH, bI, az, bJ, bK, bL, bM, aA, R, bN, bO, bP, aB int32
	var S, bQ, bR, aC, bS, bT, T, aD, bU, bV, aE, bW, bX, aF, bY, bZ int32
	var b0, aG, eb, U, ec, ed, b1, b2, b3, aH, ee, b4, ef, eg, eh, ei int32
	var ej, b5, ek, aI, el, em, en, eo, ep, eq, er, aJ, es, b6, et, eu int32
	var V, ev, ew, b7, ex, b8, ey, b9, ca, ez, eA, eB, eC, eD, eE, cb int32
	var eF, eG, eH, cc, eI, cd, ce, aK, eJ, cf, eK, W, X, eL, aL, eM int32
	var eN, eO, eP, eQ, w, eR, eS, eT, eU, eV, eW, aM, Y, Z, aa, cg int32
	var ch, eX, eY, eZ, e0, e1, e2, e3, aN, e4, e5, aO, ci, e6, e7, e8 int32
	var ab, ac, aP, e9, cj, ck, fa, fb, l, fc, fd, cl, ad, ae, aQ, fe int32
	var cm, cn, co, ff, cp, cq, cr, cs, fg, ct, fh, fi, cu, cv, cw, cx int32
	var fj, fk, fl, fm, fn, fo, x, fp, fq, fr, cy, fs, g, ft, af, fu int32
	var cz, fv, aR, aS, fw, fx, ag, fy, fz, ah, fA, cA, fB, fC, fD, fE int32
	var fF, cB, fG, fH, ai, cC, fI, fJ, fK, fL, fM, fN, fO, cD, fP, fQ int32
	var aj, ak, fR, cE, fS, fT, cF, fU, fV, fW, fX, fY, fZ, f0, cG, f1 int32
	var f2, f3, cH, f4, cI, cJ, aT, f5, cK, cL, f6, cM, f7, f8, f9, ga int32
	var gb, gc, gd, cN, ge, gf, gg, gh, gi, gj, gk, cO, gl, gm, aU, gn int32
	var cP, cQ, gp, gq, gr, gs, gt, gu, gv, cR, gw, gx, gy, gz, gA, gB int32
	var gC, n, o, p, gD, gE, gF, gG, gH, gI, D, gJ, gK, gL int32
	var E, aV, y, cS, cT, cU, cV, aW, cW, cX, cY, aX, aY, aZ, cZ, c0 int64
	var a0, a1, al, a2, c1, a3, c2, c3 int64
	a4 = float64(0)
	aq = 0
	da = m.G1
	if da == 2 {
		goto s
	}
	v = l0
	h = l1
	t = a4
	br = aq
	q = a4
t:
	di = m.G1
	if di == 2 {
		goto u
	}
	i = aq
v:
	dp = m.G1
	if dp == 0 {
		goto w
	}
	ar = aq
	c = br
x:
	dr = m.G1
	if dr == 0 {
		goto y
	}
	bu = ar
z:
	ds = m.G1
	if ds == 0 {
		goto A
	}
	N = v
	B = h
B:
	du = m.G1
	bw = 0
	if base.B2i32(du == bw)|base.B2i32(i == bw) != 0 {
		goto C
	}
D:
	dw = m.G1
	if dw == 0 {
		goto E
	}
	C = N
F:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 1) != 0 {
		goto G
	}
	at = B
H:
	dC = m.G1
	if dC == 0 {
		cJ = C
		aT = at
		bn = t
		bo = q
		goto I
	}
	au = C
	O = at
J:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
	ba = t
L:
	aw = au
	bF = O
	r = ba
M:
	d9 = m.G1
	if d9 == 0 {
		goto N
	}
	bG = bF
	bb = q
O:
	Q = aw
	ay = bG
	d = r
	an = bb
P:
	ea = m.G1
	if ea == 0 {
		goto Q
	}
	bY = Q
	bZ = ay
	bl = d
	bm = an
R:
	b0 = bY
	aG = bZ
	f = bl
	s = bm
S:
	eb = m.G1
	if eb != 0 {
		goto T
	}
	U = base.B2i32(base.F64_lt(f, float64(1.073741824e+09)) == 0)
U:
	ec = m.G1
	if ec == 0 {
		goto V
	}
	aH = U
W:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(i == 3) != 0 {
		goto X
	}
	cd = aG
Y:
	ce = aH
	aK = cd
Z:
	eJ = m.G1
	if eJ == 0 {
		goto aa
	}
	W = ce
	X = aK
ab:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(i == 4) != 0 {
		goto ac
	}
	g = X
ad:
	ft = m.G1
	if ft == 0 {
		goto ae
	}
	af = W
af:
	fu = m.G1
	if fu == 0 {
		goto ag
	}
	aS = af
ah:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(i == 5) != 0 {
		goto ai
	}
aj:
	ag = aS
c:
	fy = m.G1
	if fy == 0 {
		goto ak
	}
	ah = ag
al:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(i == 6) != 0 {
		goto am
	}
	cI = g
an:
	cJ = ah
	aT = cI
	bn = f
	bo = s
I:
	f5 = m.G1
	if f5 == 0 {
		goto ao
	}
	cK = cJ
	cL = aT
	bp = bn
	bq = bo
ap:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(i == 7) != 0 {
		goto aq
	}
ar:
	gC = m.G1
	if gC == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 28
	de = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(A)))
	c4 = *(*float64)(unsafe.Add(a, uint32(A)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(A)+16))
	c5 = *(*float64)(unsafe.Add(a, uint32(A)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	v = df
	h = dh
	t = c4
	br = dg
	q = c5
	goto t
a:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = p
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = o
	*(*float64)(unsafe.Add(a, uint32(D)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = c
	*(*float64)(unsafe.Add(a, uint32(D)+20)) = k
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 28
	m.StepsLeft = b
	return 0
u:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	i = do
	goto v
w:
	dq = m.G0
	bs = dq - 16
	m.G0 = bs
	ar = base.B2i32(h&1 == 0)
	c = bs
	goto x
y:
	if ar != 0 {
		bu = base.B2i32(h == 0)
		goto z
	}
	bt = h >> 1
	Q = v
	ay = bt
	d = base.F64_convert_i32_s(bt)
	an = q
	goto P
A:
	if bu != 0 {
		goto e
	}
	if h&2 != 0 {
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	switch dt&31 - 4 {
	case 0:
		goto at
	default:
	case 6:
		au = v
		O = h
		goto J
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	N = c + 12
	B = c + 8
	goto B
at:
	bv = h + 12
	c6 = *(*float64)(unsafe.Add(a, uint32(bv)))
	aw = v
	bF = bv
	r = c6
	goto M
C:
	bx = 1
	m.StepsLeft = b - 1
	Fn7447(m, N, B, bx)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == bx {
		n = N
		o = B
		j = t
		k = q
		p = 0
		goto a
	}
	goto D
E:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = dy
	goto F
G:
	as = 1
	m.StepsLeft = b - 1
	dA = Fn10899(m, C, 3713, as, c)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == as {
		n = C
		o = B
		j = t
		k = q
		p = as
		goto a
	}
	at = dA
	goto H
K:
	dE = m.G1
	if dE == 2 {
		goto au
	}
	P = O
	am = float64(0)
av:
	dK = m.G1
	if dK == 2 {
		goto aw
	}
	av = 0
ax:
	dR = m.G1
	bz = 0
	if base.B2i32(dR == bz)|base.B2i32(av == bz) != 0 {
		goto ay
	}
	u = am
az:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto aA
	}
	bA = base.F64_ne(base.F64_abs(u), math.Float64frombits(uint64(0x7ff0000000000000)))
aB:
	if bA != 0 {
		goto aC
	}
	bB = 1
aD:
	if bB != 0 {
		goto aE
	}
	a7 = u
aF:
	dY = m.G1
	if dY == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d8 = m.G1
	if d8 == 1 {
		n = au
		o = O
		j = t
		k = q
		p = 2
		goto a
	}
	ba = a9
	goto L
au:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(by)))
	c7 = *(*float64)(unsafe.Add(a, uint32(by)+4))
	P = dJ
	am = c7
	goto av
g:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bD
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = P
	*(*float64)(unsafe.Add(a, uint32(bE)+4)) = a8
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 12
	a9 = float64(0)
	goto f
aw:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	av = dQ
	goto ax
ay:
	m.StepsLeft = b - 1
	c8 = Fn4281(m, P)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		a8 = am
		bD = 0
		goto g
	}
	u = c8
	goto az
aA:
	bA = P
	goto aB
aC:
	bB = dT
	goto aD
aE:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(av == 1) != 0 {
		goto aH
	}
aI:
	dX = m.G1
	if dX != 0 {
		goto aJ
	}
	if base.F64_lt(u, float64(0)) != 0 {
		goto aK
	}
	a5 = math.Float64frombits(uint64(0x7ff0000000000000))
aL:
	a6 = a5
aM:
	a7 = a6
	goto aF
aH:
	m.StepsLeft = b - 1
	Fn5101(m, 25273999, 0)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dW = m.G1
	if dW == bC {
		a8 = u
		bD = bC
		goto g
	}
	goto aI
aJ:
	a6 = u
	goto aM
aK:
	a5 = math.Float64frombits(uint64(0xfff0000000000000))
	goto aL
aG:
	a9 = a7
	goto f
N:
	ax = base.F64_ne(r, r)
	if ax != 0 {
		b0 = aw
		aG = ax
		f = r
		s = r
		goto S
	}
	bG = ax
	bb = r
	goto O
Q:
	if base.F64_eq(d, float64(0)) != 0 {
		cK = Q
		cL = ay
		bp = d
		bq = an
		goto ap
	}
	e = *(*float64)(unsafe.Add(a, uint32(Q+12)))
	if base.F64_ne(e, float64(0)) != 0 {
		goto aN
	}
	aD = 1
	F = e
aO:
	bU = base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000)))
	if bU != 0 {
		aE = bU
		G = F
		goto h
	}
	bV = base.B2i32(aD == 0)
	if aD == 0 {
		bX = bV
		L = F
		ao = e
		goto aP
	}
	aE = bV
	G = F
h:
	H = base.F64_div(base.F64_sub(e, G), d)
	c3 = base.I64_reinterpret_f64(H)
	bW = base.I32_wrap_i64(int64(uint64(c3)>>52)) & 2047
	if uint32(bW) <= 1074 {
		goto aQ
	}
	bh = H
aR:
	bi = bh
aS:
	bX = aE
	L = G
	ao = bi
aP:
	aF = base.F64_lt(base.F64_mul(d, L), float64(0))
	if aF != 0 {
		goto aT
	}
	bj = L
aU:
	if aF != 0 {
		goto aV
	}
	bk = ao
aW:
	bY = bX
	bZ = aF
	bl = bk
	bm = bj
	goto R
aN:
	bc = base.F64_abs(e)
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aX
	}
aY:
	E = base.I64_reinterpret_f64(d)
	aV = E << 1
	if aV == 0 {
		goto i
	}
	if base.F64_ne(d, d) != 0 {
		goto i
	}
	y = base.I64_reinterpret_f64(e)
	bI = 2047
	az = base.I32_wrap_i64(int64(uint64(y)>>52)) & bI
	if az != bI {
		goto aZ
	}
i:
	bd = base.F64_mul(e, d)
	z = base.F64_div(bd, bd)
b:
	aD = base.F64_ne(bc, math.Float64frombits(uint64(0x7ff0000000000000)))
	F = z
	goto aO
aX:
	bH = base.F64_ne(bc, math.Float64frombits(uint64(0x7ff0000000000000)))
	if bH != 0 {
		aE = bH
		G = e
		goto h
	}
	goto aY
aZ:
	cS = y << 1
	if uint64(cS) <= uint64(aV) {
		goto a0
	}
	bJ = base.I32_wrap_i64(int64(uint64(E)>>52)) & 2047
	if az == 0 {
		goto a1
	}
	R = az
	aW = y&4503599627370495 | 4503599627370496
a2:
	if bJ == 0 {
		goto a3
	}
	S = bJ
	aX = E&4503599627370495 | 4503599627370496
a4:
	if S < R {
		goto a5
	}
	a0 = aW
	aC = R
a6:
	a1 = a0 - aX
	if a1 < 0 {
		al = a0
		goto j
	}
	if a1 != 0 {
		al = a1
		goto j
	}
	z = base.F64_mul(e, float64(0))
	goto b
a0:
	if aV == cS {
		goto a7
	}
	be = e
a8:
	z = be
	goto b
a7:
	be = base.F64_mul(e, float64(0))
	goto a8
a1:
	bK = 0
	cT = y << 12
	if 0 <= cT {
		goto a9
	}
	aA = bK
ba:
	R = aA
	aW = y << (uint(base.I64_extend_i32_u(1-aA)) % 64)
	goto a2
a9:
	cU = cT
	bL = bK
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = bL - 1
	cV = cU << 1
	if 0 <= cV {
		cU = cV
		bL = bM
		goto bb
	}
	aA = bM
	goto ba
a3:
	bN = 0
	cW = E << 12
	if 0 <= cW {
		goto bc
	}
	aB = bN
bd:
	S = aB
	aX = E << (uint(base.I64_extend_i32_u(1-aB)) % 64)
	goto a4
bc:
	cX = cW
	bO = bN
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = bO - 1
	cY = cX << 1
	if 0 <= cY {
		cX = cY
		bO = bP
		goto be
	}
	aB = bP
	goto bd
a5:
	aY = aW
	bQ = R
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY - aX
	if aZ < 0 {
		cZ = aY
		goto k
	}
	if aZ != 0 {
		cZ = aZ
		goto k
	}
	z = base.F64_mul(e, float64(0))
	goto b
bg:
	a0 = c0
	aC = S
	goto a6
k:
	c0 = cZ << 1
	bR = bQ - 1
	if S < bR {
		aY = c0
		bQ = bR
		goto bf
	}
	goto bg
j:
	if uint64(al) <= 4503599627370495 {
		goto bh
	}
	a3 = al
	T = aC
bi:
	if 0 < T {
		goto bj
	}
	c2 = int64(uint64(a3) >> (uint(base.I64_extend_i32_u(1-T)) % 64))
bk:
	z = base.F64_reinterpret_i64(y&int64(-9223372036854775807-1) | c2)
	goto b
bh:
	a2 = al
	bS = aC
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = bS - 1
	c1 = a2 << 1
	if uint64(a2) < 2251799813685248 {
		a2 = c1
		bS = bT
		goto bl
	}
	a3 = c1
	T = bT
	goto bi
bj:
	c2 = a3 - 4503599627370496 | base.I64_extend_i32_u(T)<<52
	goto bk
aQ:
	if uint32(bW) <= 1021 {
		goto bm
	}
	I = base.F64_abs(H)
	J = base.F64_sub(base.F64_add(base.F64_add(I, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), I)
	if base.F64_gt(J, float64(0.5)) != 0 {
		goto bn
	}
	bf = base.F64_add(I, J)
	if base.F64_le(J, float64(-0.5)) == 0 {
		K = bf
		goto l
	}
	K = base.F64_add(bf, float64(1))
l:
	if c3 < 0 {
		goto bo
	}
	bg = K
bp:
	bh = bg
	goto aR
bm:
	bi = base.F64_mul(H, float64(0))
	goto aS
bn:
	K = base.F64_add(base.F64_add(I, J), float64(-1))
	goto l
bo:
	bg = base.F64_neg(K)
	goto bp
aT:
	bj = base.F64_add(d, L)
	goto aU
aV:
	bk = base.F64_add(ao, float64(-1))
	goto aW
T:
	U = b0
	goto U
V:
	if U != 0 {
		b3 = U
		goto m
	}
	ed = base.B2i32(base.F64_ge(f, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(f, float64(-1.073741824e+09)) == 0 {
		b3 = ed
		goto m
	}
	b1 = 1
	b2 = base.I32_trunc_sat_f64_s(f) << (uint(b1) % 32)
	ce = b2
	aK = b2 | b1
	goto Z
m:
	aH = b3
	goto W
X:
	b4 = 0
	ef = m.G1
	if ef == 2 {
		goto bq
	}
	ap = f
	aI = b4
br:
	el = m.G1
	if el == 2 {
		goto bs
	}
	aJ = b4
bt:
	es = m.G1
	b6 = 0
	if base.B2i32(es == b6)|base.B2i32(aJ == b6) != 0 {
		goto bu
	}
	V = aI
bv:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(aJ == 1) != 0 {
		goto bw
	}
	b8 = V
bx:
	ey = m.G1
	if ey == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eI = m.G1
	if eI == 1 {
		n = aH
		o = aG
		j = f
		k = s
		p = 3
		goto a
	}
	cd = cc
	goto Y
bq:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 12
	ej = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ej)))
	c9 = *(*float64)(unsafe.Add(a, uint32(b5)))
	ek = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	ap = c9
	aI = ek
	goto br
o:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = ca
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*float64)(unsafe.Add(a, uint32(cb))) = ap
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = b9
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 12
	cc = 0
	goto n
bs:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	aJ = er
	goto bt
bu:
	m.StepsLeft = b - 1
	et = Fn4279(m, ap)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		b9 = aI
		ca = 0
		goto o
	}
	V = et
	goto bv
bw:
	m.StepsLeft = b - 1
	ew = Fn4240(m, V)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	ex = m.G1
	if ex == b7 {
		b9 = V
		ca = b7
		goto o
	}
	b8 = ew
	goto bx
by:
	cc = b8
	goto n
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	cf = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cf
	eK = *(*int32)(unsafe.Add(a, _consts[71]))
	W = cf
	X = eK
	goto ab
ac:
	aL = 0
	eM = m.G1
	if eM == 2 {
		goto bz
	}
	aM = W
	Y = X
	Z = 4
	aa = 20
	cg = aL
	ch = aL
bA:
	eX = m.G1
	if eX == 2 {
		goto bB
	}
	aN = aL
bC:
	e4 = m.G1
	if e4 == 0 {
		goto bD
	}
	ab = aM
	ac = cg
	aP = ch
bE:
	e9 = m.G1
	cj = 0
	if base.B2i32(e9 == cj)|base.B2i32(aN == cj) != 0 {
		goto bF
	}
	l = ab
bG:
	fc = m.G1
	fd = m.G1
	if fd != 0 {
		goto bH
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if l&3 != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if ad&31 != 26 {
		goto d
	}
	if ad&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad & -131078
	cn = ad
	co = cl
bI:
	ff = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	cp = cn
	cq = co
	cr = base.B2i32(ff&64 == 0)
bJ:
	if cr != 0 {
		goto bK
	}
	cs = 1
bL:
	if cs != 0 {
		goto bM
	}
bN:
	fi = m.G1
	if fi == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fs = m.G1
	if fs == 1 {
		n = W
		o = X
		j = f
		k = s
		p = 4
		goto a
	}
	g = cy
	goto ad
bz:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 24
	eQ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(w)))
	eS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(w)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(w)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aM = eR
	Y = eW
	Z = eS
	aa = eT
	cg = eU
	ch = eV
	goto bA
q:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = cx
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cu
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aP
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 24
	cy = 0
	goto p
bB:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	aN = e3
	goto bC
bD:
	e5 = m.G0
	aO = e5 - 16
	m.G0 = aO
	ci = 12
	e6 = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+ci)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7+328)))
	ab = e8
	ac = aO
	aP = aO + ci
	goto bE
bF:
	ck = 1
	m.StepsLeft = b - 1
	fa = Fn5646(m, ab, Y, Z, ck, aa, aP)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == ck {
		cu = ab
		cv = Z
		cw = aa
		cx = 0
		goto q
	}
	l = fa
	goto bG
bH:
	cp = Z
	cq = aa
	cr = Y
	goto bJ
d:
	ae = int32(uint32(cl-12) >> 2)
	aQ = 127
	fe = base.B2i32(uint32(ae) < uint32(aQ))
	if uint32(ae) < uint32(aQ) {
		goto bP
	}
	cm = aQ
bQ:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = cm<<19 | 1610612736
	cn = fe
	co = ae
	goto bI
bP:
	cm = ae
	goto bQ
bK:
	cs = fc
	goto bL
bM:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(aN == 1) != 0 {
		goto bR
	}
bS:
	goto bN
bR:
	m.StepsLeft = b - 1
	Fn5647(m, l)
	a = m.M
	b = m.StepsLeft
	ct = 1
	fh = m.G1
	if fh == ct {
		cu = l
		cv = cp
		cw = cq
		cx = ct
		goto q
	}
	goto bS
bO:
	m.G0 = ac + 16
	cy = l
	goto p
ae:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = s
	af = base.B2i32(g == 0)
	goto af
ag:
	if af != 0 {
		ag = af
		goto c
	}
	cz = g & 3
	if cz != 0 {
		ag = cz
		goto c
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aR = fv & 8
	if aR != 0 {
		ag = aR
		goto c
	}
	aS = aR
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn10625(m, g)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		n = aS
		o = g
		j = f
		k = s
		p = 5
		goto a
	}
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	fz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = fz
	goto al
am:
	cA = 0
	fB = m.G1
	if fB == 2 {
		goto bT
	}
	ai = g
	cC = cA
bU:
	fI = m.G1
	if fI == 2 {
		goto bV
	}
	cD = cA
bW:
	fP = m.G1
	if fP == 0 {
		goto bX
	}
	ak = cC
bY:
	fR = m.G1
	cE = 0
	if base.B2i32(fR == cE)|base.B2i32(cD == cE) != 0 {
		goto bZ
	}
	cF = ai
b0:
	fU = m.G1
	if fU == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	f4 = m.G1
	if f4 == 1 {
		n = ah
		o = g
		j = f
		k = s
		p = 6
		goto a
	}
	cI = cH
	goto an
bT:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 8
	fF = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(cB)))
	fH = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	ai = fG
	cC = fH
	goto bU
b2:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = ai
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = ak
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 8
	cH = 0
	goto r
bV:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cD = fO
	goto bW
bX:
	fQ = m.G0
	aj = fQ - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj))) = ah
	ak = aj
	goto bY
bZ:
	m.StepsLeft = b - 1
	fS = Fn4013(m, 2, ak)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto b2
	}
	cF = fS
	goto b0
b1:
	m.G0 = ak + 16
	cH = cF
	goto r
ao:
	m.G0 = c + 16
	m.StepsLeft = b
	return aT
aq:
	cM = 0
	f7 = m.G1
	if f7 == 2 {
		goto b3
	}
	cN = cM
b4:
	ge = m.G1
	if ge == 2 {
		goto b5
	}
	cO = cM
b6:
	gl = m.G1
	if gl == 0 {
		goto b7
	}
	aU = cN
b8:
	gn = m.G1
	cP = 0
	if base.B2i32(gn == cP)|base.B2i32(cO == cP) != 0 {
		goto b9
	}
ca:
	gq = m.G1
	if gq == 0 {
		goto cb
	}
cc:
	gB = m.G1
	if gB == 1 {
		n = cK
		o = cL
		j = bp
		k = bq
		p = 7
		goto a
	}
	goto ar
b3:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	cN = gd
	goto b4
cd:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = cQ
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	cR = 4
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + cR
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = aU
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + cR
	goto cc
b5:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cO = gk
	goto b6
b7:
	gm = *(*int32)(unsafe.Add(a, _consts[73]))
	aU = gm
	goto b8
b9:
	cQ = 0
	m.StepsLeft = b - 1
	Fn5083(m, aU, 25342533, cQ)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		goto cd
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7799(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bG, bH, bI, bJ, bK, aW, bL, bM, aX, ac, bN, bO, bP, bQ, bR int32
	var bS, bT, c, bU, bV, h, bW, aY, bX, bY, j, bZ, b0, b1, b2, b3 int32
	var b4, ad, b5, b6, b7, ae, af, u, b8, b9, ca, cb, cc, cd, ce, ag int32
	var cf, aZ, cg, ch, v, ci, a0, cj, ck, a1, a2, cl, cm, cn, co, cp int32
	var cq, ah, cr, cs, ct, a3, a4, cu, i, cv, cw, cx, cy, k, cz, a5 int32
	var cA, cB, cC, l, cD, cE, cF, n, cG, cH, cI, cJ, o, cK, cL, cM int32
	var p, cN, a6, cO, cP, cQ, q, cR, cS, cT, r, cU, cV, cW, cX, s int32
	var cY, cZ, c0, g, c1, c2, c3, c4, w, c5, a7, c6, c7, c8, c9, da int32
	var x, db, dc, dd, de, ai, y, aj, ak, df, dg, dh, di, dj, dk, dl int32
	var al, dm, a8, dn, do, am, dp, a9, dq, ba, bb, dr, ds, dt, du, dv int32
	var dw, z, dx, dy, dz, dA, dB, dC, A, dD, dE, dF, dG, dH, dI, B int32
	var dJ, dK, dL, dM, an, C, ao, ap, dN, dO, dP, dQ, dR, dS, dT, aq int32
	var dU, bc, dV, dW, ar, dX, bd, dY, be, bf, dZ, d0, d1, d2, d3, d4 int32
	var D, d5, d6, d7, d8, d9, ea, E, eb, ec, ed, ee, ef, eg, F, eh int32
	var ei, ej, ek, as, G, at, au, el, em, en, eo, ep, eq, er, av, es int32
	var bg, et, eu, aw, ev, bh, ew, bi, bj, ex, ey, ez, eA, eB, eC, H int32
	var eD, eE, eF, eG, eH, eI, I, eJ, eK, eL, eM, eN, eO, J, eP, eQ int32
	var eR, eS, ax, K, ay, az, eT, eU, eV, eW, eX, eY, eZ, aA, e0, bk int32
	var e1, e2, aB, e3, bl, e4, bm, bn, e5, e6, e7, e8, e9, fa, L, fb int32
	var fc, fd, fe, ff, fg, N, fh, fi, fj, fk, fl, fm, O, fn, fo, fp int32
	var fq, aC, P, aD, aE, fr, fs, ft, fu, fv, fw, fx, aF, fy, bo, fz int32
	var fA, aG, fB, bp, fC, bq, br, fD, fE, fF, fG, fH, fI, Q, fJ, fK int32
	var fL, fM, fN, fO, R, fP, fQ, fR, fS, fT, fU, S, fV, fW, fX, fY int32
	var aH, T, aI, aJ, fZ, f0, f1, f2, f3, f4, f5, aK, f6, bs, f7, f8 int32
	var aL, f9, bt, ga, bu, bv, gb, gc, gd, ge, gf, gg, U, gh, gi, gj int32
	var gk, gl, gm, V, gn, gp, gq, gr, gs, gt, W, gu, gv, gw, gx, aM int32
	var X, aN, aO, gy, gz, gA, gB, gC, gD, gE, aP, gF, bw, gG, gH, aQ int32
	var gI, bx, gJ, by, bz, gK, gL, gM, gN, gO, gP, Y, gQ, gR, gS, gT int32
	var gU, bA, gV, gW, gX, gY, gZ, bB, g0, g1, t, aR, g2, g3, g4, g5 int32
	var g6, g7, g8, Z, g9, bC, ha, hb, aa, hc, hd, bD, he, aS, hf, hg int32
	var aT, aU, aV, hh, hi, hj, hk, hl, hm, bE, hn, ho, hp, hq, d, e int32
	var f, hr, hs, ht, hu, hv, hw, bF, hx, hy, hz int32
	ab = 0
	bG = m.G1
	if bG == 2 {
		goto t
	}
	aX = ab
	ac = ab
u:
	bN = m.G1
	if bN == 2 {
		goto v
	}
	c = ab
w:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	h = aX
y:
	bW = m.G1
	aY = 0
	if base.B2i32(bW == aY)|base.B2i32(c == aY) != 0 {
		goto z
	}
	j = ac
A:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(c == 1) != 0 {
		goto B
	}
	i = h
C:
	cv = m.G1
	if cv == 0 {
		goto D
	}
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(c == 2) != 0 {
		goto F
	}
	k = j
G:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(c == 3) != 0 {
		goto H
	}
I:
	cB = m.G1
	if cB == 0 {
		goto J
	}
	l = i
K:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(c == 4) != 0 {
		goto L
	}
	n = k
M:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(c == 5) != 0 {
		goto N
	}
O:
	cI = m.G1
	if cI == 0 {
		goto P
	}
	o = l
Q:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(c == 6) != 0 {
		goto R
	}
	p = n
S:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(c == 7) != 0 {
		goto T
	}
U:
	cP = m.G1
	if cP == 0 {
		goto V
	}
	q = o
W:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(c == 8) != 0 {
		goto X
	}
	r = p
Y:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(c == 9) != 0 {
		goto Z
	}
aa:
	cW = m.G1
	if cW == 0 {
		goto ab
	}
	s = q
ac:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(c == 10) != 0 {
		goto ad
	}
	g = r
ae:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(c == 11) != 0 {
		goto af
	}
ag:
	c3 = m.G1
	if c3 == 0 {
		goto ah
	}
	w = s
ai:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(c == 12) != 0 {
		goto aj
	}
ak:
	dB = m.G1
	if dB == 0 {
		goto al
	}
	A = w
am:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(c == 13) != 0 {
		goto an
	}
ao:
	d9 = m.G1
	if d9 == 0 {
		goto ap
	}
	E = A
aq:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(c == 14) != 0 {
		goto ar
	}
as:
	eH = m.G1
	if eH == 0 {
		goto at
	}
	I = E
au:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(c == 15) != 0 {
		goto av
	}
aw:
	ff = m.G1
	if ff == 0 {
		goto ax
	}
	N = I
ay:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(c == 16) != 0 {
		goto az
	}
aA:
	fN = m.G1
	if fN == 0 {
		goto aB
	}
	R = N
aC:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(c == 17) != 0 {
		goto aD
	}
aE:
	gl = m.G1
	if gl == 0 {
		goto aF
	}
	V = R
aG:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(c == 18) != 0 {
		goto aH
	}
aI:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(c == 19) != 0 {
		goto aJ
	}
aK:
	m.StepsLeft = b
	return
t:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 8
	bK = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(aW)))
	bM = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = bL
	ac = bM
	goto u
a:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = f
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = d
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = e
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 8
	m.StepsLeft = b
	return
v:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	c = bT
	goto w
x:
	bV = *(*int32)(unsafe.Add(a, _consts[8]))
	h = bV
	goto y
z:
	m.StepsLeft = b - 1
	bX = Fn10011(m, 25267693, 8)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		d = h
		e = ac
		f = 0
		goto a
	}
	j = bX
	goto A
B:
	b0 = m.G1
	if b0 == 2 {
		goto aL
	}
	ae = h
	af = j
	u = h
aM:
	b8 = m.G1
	if b8 == 2 {
		goto aN
	}
	ag = 0
aO:
	cf = m.G1
	aZ = 0
	if base.B2i32(cf == aZ)|base.B2i32(ag == aZ) != 0 {
		goto aP
	}
	v = u
aQ:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(ag == 1) != 0 {
		goto aR
	}
aS:
	ck = m.G1
	if ck == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a4 = 1
	cu = m.G1
	if cu == a4 {
		d = h
		e = j
		f = a4
		goto a
	}
	i = a3
	goto C
aL:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 12
	b4 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = b5
	af = b6
	u = b7
	goto aM
e:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = a2
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = a1
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 12
	a3 = 0
	goto d
aN:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	ag = ce
	goto aO
aP:
	m.StepsLeft = b - 1
	cg = Fn4438(m, ae, af, u)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		a1 = u
		a2 = 0
		goto e
	}
	v = cg
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn11136(m, v)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cj = m.G1
	if cj == a0 {
		a1 = v
		a2 = a0
		goto e
	}
	goto aS
aT:
	a3 = v
	goto d
D:
	*(*int32)(unsafe.Add(a, _consts[74])) = i
	goto E
F:
	m.StepsLeft = b - 1
	cx = Fn10011(m, 25332442, 3)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		d = i
		e = j
		f = 2
		goto a
	}
	k = cx
	goto G
H:
	a5 = 1
	m.StepsLeft = b - 1
	Fn4485(m, i, k, 3842, a5)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == a5 {
		d = i
		e = k
		f = 3
		goto a
	}
	goto I
J:
	cC = *(*int32)(unsafe.Add(a, _consts[74]))
	l = cC
	goto K
L:
	m.StepsLeft = b - 1
	cE = Fn10011(m, 25300067, 3)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		d = l
		e = k
		f = 4
		goto a
	}
	n = cE
	goto M
N:
	m.StepsLeft = b - 1
	Fn4485(m, l, n, 3843, -1)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		d = l
		e = n
		f = 5
		goto a
	}
	goto O
P:
	cJ = *(*int32)(unsafe.Add(a, _consts[74]))
	o = cJ
	goto Q
R:
	m.StepsLeft = b - 1
	cL = Fn10011(m, 25174423, 7)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		d = o
		e = n
		f = 6
		goto a
	}
	p = cL
	goto S
T:
	a6 = 1
	m.StepsLeft = b - 1
	Fn4485(m, o, p, 3844, a6)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == a6 {
		d = o
		e = p
		f = 7
		goto a
	}
	goto U
V:
	cQ = *(*int32)(unsafe.Add(a, _consts[74]))
	q = cQ
	goto W
X:
	m.StepsLeft = b - 1
	cS = Fn10011(m, 25329247, 5)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		d = q
		e = p
		f = 8
		goto a
	}
	r = cS
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4485(m, q, r, 3845, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		d = q
		e = r
		f = 9
		goto a
	}
	goto aa
ab:
	cX = *(*int32)(unsafe.Add(a, _consts[74]))
	s = cX
	goto ac
ad:
	m.StepsLeft = b - 1
	cZ = Fn10011(m, 25330496, 9)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		d = s
		e = r
		f = 10
		goto a
	}
	g = cZ
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4485(m, s, g, 3846, 0)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		d = s
		e = g
		f = 11
		goto a
	}
	goto ag
ah:
	c4 = *(*int32)(unsafe.Add(a, _consts[74]))
	w = c4
	goto ai
aj:
	a7 = 2
	c6 = m.G1
	if c6 == a7 {
		goto aU
	}
	ai = w
	y = 25329471
	aj = 3847
	ak = a7
aV:
	df = m.G1
	if df == 2 {
		goto aW
	}
	al = 0
aX:
	dm = m.G1
	a8 = 0
	if base.B2i32(dm == a8)|base.B2i32(al == a8) != 0 {
		goto aY
	}
	am = y
aZ:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(al == 1) != 0 {
		goto a0
	}
f:
	dA = m.G1
	if dA == 1 {
		d = w
		e = g
		f = 12
		goto a
	}
	goto ak
aU:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 16
	da = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(x)))
	dc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	de = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ai = db
	y = dc
	aj = dd
	ak = de
	goto aV
g:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bb
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ai
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ak
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	goto f
aW:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	al = dl
	goto aX
aY:
	m.StepsLeft = b - 1
	dn = Fn10012(m, y)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		ba = y
		bb = 0
		goto g
	}
	am = dn
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn10979(m, ai, am, aj, ak, 2)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dq = m.G1
	if dq == a9 {
		ba = am
		bb = a9
		goto g
	}
	goto f
al:
	dC = *(*int32)(unsafe.Add(a, _consts[74]))
	A = dC
	goto am
an:
	dE = m.G1
	if dE == 2 {
		goto a1
	}
	an = A
	C = 25329641
	ao = 3848
	ap = 1
a2:
	dN = m.G1
	if dN == 2 {
		goto a3
	}
	aq = 0
a4:
	dU = m.G1
	bc = 0
	if base.B2i32(dU == bc)|base.B2i32(aq == bc) != 0 {
		goto a5
	}
	ar = C
a6:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(aq == 1) != 0 {
		goto a7
	}
h:
	d8 = m.G1
	if d8 == 1 {
		d = A
		e = g
		f = 13
		goto a
	}
	goto ao
a1:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 16
	dI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(B)))
	dK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	an = dJ
	C = dK
	ao = dL
	ap = dM
	goto a2
i:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bf
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(D))) = an
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ap
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	goto h
a3:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aq = dT
	goto a4
a5:
	m.StepsLeft = b - 1
	dV = Fn10012(m, C)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		be = C
		bf = 0
		goto i
	}
	ar = dV
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn10979(m, an, ar, ao, ap, 2)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dY = m.G1
	if dY == bd {
		be = ar
		bf = bd
		goto i
	}
	goto h
ap:
	ea = *(*int32)(unsafe.Add(a, _consts[74]))
	E = ea
	goto aq
ar:
	ec = m.G1
	if ec == 2 {
		goto a8
	}
	as = E
	G = 25267716
	at = 3849
	au = 1
a9:
	el = m.G1
	if el == 2 {
		goto ba
	}
	av = 0
bb:
	es = m.G1
	bg = 0
	if base.B2i32(es == bg)|base.B2i32(av == bg) != 0 {
		goto bc
	}
	aw = G
bd:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(av == 1) != 0 {
		goto be
	}
j:
	eG = m.G1
	if eG == 1 {
		d = E
		e = g
		f = 14
		goto a
	}
	goto as
a8:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 16
	eg = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(F)))
	ei = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(F)+12))
	as = eh
	G = ei
	at = ej
	au = ek
	goto a9
k:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = bj
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(H))) = as
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = au
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 16
	goto j
ba:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	av = er
	goto bb
bc:
	m.StepsLeft = b - 1
	et = Fn10012(m, G)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		bi = G
		bj = 0
		goto k
	}
	aw = et
	goto bd
be:
	m.StepsLeft = b - 1
	Fn10979(m, as, aw, at, au, 2)
	a = m.M
	b = m.StepsLeft
	bh = 1
	ew = m.G1
	if ew == bh {
		bi = aw
		bj = bh
		goto k
	}
	goto j
at:
	eI = *(*int32)(unsafe.Add(a, _consts[74]))
	I = eI
	goto au
av:
	eK = m.G1
	if eK == 2 {
		goto bf
	}
	ax = I
	K = 25198383
	ay = 3850
	az = 1
bg:
	eT = m.G1
	if eT == 2 {
		goto bh
	}
	aA = 0
bi:
	e0 = m.G1
	bk = 0
	if base.B2i32(e0 == bk)|base.B2i32(aA == bk) != 0 {
		goto bj
	}
	aB = K
bk:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(aA == 1) != 0 {
		goto bl
	}
l:
	fe = m.G1
	if fe == 1 {
		d = I
		e = g
		f = 15
		goto a
	}
	goto aw
bf:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 16
	eO = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(J)))
	eQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ax = eP
	K = eQ
	ay = eR
	az = eS
	goto bg
m:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bn
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ax
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = az
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 16
	goto l
bh:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	aA = eZ
	goto bi
bj:
	m.StepsLeft = b - 1
	e1 = Fn10012(m, K)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		bm = K
		bn = 0
		goto m
	}
	aB = e1
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn10979(m, ax, aB, ay, az, 2)
	a = m.M
	b = m.StepsLeft
	bl = 1
	e4 = m.G1
	if e4 == bl {
		bm = aB
		bn = bl
		goto m
	}
	goto l
ax:
	fg = *(*int32)(unsafe.Add(a, _consts[74]))
	N = fg
	goto ay
az:
	fi = m.G1
	if fi == 2 {
		goto bm
	}
	aC = N
	P = 25329656
	aD = 3851
	aE = 1
bn:
	fr = m.G1
	if fr == 2 {
		goto bo
	}
	aF = 0
bp:
	fy = m.G1
	bo = 0
	if base.B2i32(fy == bo)|base.B2i32(aF == bo) != 0 {
		goto bq
	}
	aG = P
br:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(aF == 1) != 0 {
		goto bs
	}
n:
	fM = m.G1
	if fM == 1 {
		d = N
		e = g
		f = 16
		goto a
	}
	goto aA
bm:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 16
	fm = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(O)))
	fo = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aC = fn
	P = fo
	aD = fp
	aE = fq
	goto bn
o:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = br
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aE
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 16
	goto n
bo:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	aF = fx
	goto bp
bq:
	m.StepsLeft = b - 1
	fz = Fn10012(m, P)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		bq = P
		br = 0
		goto o
	}
	aG = fz
	goto br
bs:
	m.StepsLeft = b - 1
	Fn10979(m, aC, aG, aD, aE, 2)
	a = m.M
	b = m.StepsLeft
	bp = 1
	fC = m.G1
	if fC == bp {
		bq = aG
		br = bp
		goto o
	}
	goto n
aB:
	fO = *(*int32)(unsafe.Add(a, _consts[74]))
	R = fO
	goto aC
aD:
	fQ = m.G1
	if fQ == 2 {
		goto bt
	}
	aH = R
	T = 25213009
	aI = 3852
	aJ = 1
bu:
	fZ = m.G1
	if fZ == 2 {
		goto bv
	}
	aK = 0
bw:
	f6 = m.G1
	bs = 0
	if base.B2i32(f6 == bs)|base.B2i32(aK == bs) != 0 {
		goto bx
	}
	aL = T
by:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(aK == 1) != 0 {
		goto bz
	}
p:
	gk = m.G1
	if gk == 1 {
		d = R
		e = g
		f = 17
		goto a
	}
	goto aE
bt:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 16
	fU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(S)))
	fW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aH = fV
	T = fW
	aI = fX
	aJ = fY
	goto bu
q:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = bv
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aH
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aJ
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 16
	goto p
bv:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	aK = f5
	goto bw
bx:
	m.StepsLeft = b - 1
	f7 = Fn10012(m, T)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		bu = T
		bv = 0
		goto q
	}
	aL = f7
	goto by
bz:
	m.StepsLeft = b - 1
	Fn10979(m, aH, aL, aI, aJ, 2)
	a = m.M
	b = m.StepsLeft
	bt = 1
	ga = m.G1
	if ga == bt {
		bu = aL
		bv = bt
		goto q
	}
	goto p
aF:
	gm = *(*int32)(unsafe.Add(a, _consts[74]))
	V = gm
	goto aG
aH:
	gp = m.G1
	if gp == 2 {
		goto bA
	}
	aM = V
	X = 25212986
	aN = 3853
	aO = 1
bB:
	gy = m.G1
	if gy == 2 {
		goto bC
	}
	aP = 0
bD:
	gF = m.G1
	bw = 0
	if base.B2i32(gF == bw)|base.B2i32(aP == bw) != 0 {
		goto bE
	}
	aQ = X
bF:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(aP == 1) != 0 {
		goto bG
	}
r:
	gT = m.G1
	if gT == 1 {
		d = V
		e = g
		f = 18
		goto a
	}
	goto aI
bA:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 16
	gt = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(W)))
	gv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aM = gu
	X = gv
	aN = gw
	aO = gx
	goto bB
s:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = bz
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aM
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aO
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 16
	goto r
bC:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	aP = gE
	goto bD
bE:
	m.StepsLeft = b - 1
	gG = Fn10012(m, X)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		by = X
		bz = 0
		goto s
	}
	aQ = gG
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn10979(m, aM, aQ, aN, aO, 2)
	a = m.M
	b = m.StepsLeft
	bx = 1
	gJ = m.G1
	if gJ == bx {
		by = aQ
		bz = bx
		goto s
	}
	goto r
aJ:
	bA = 0
	gV = m.G1
	if gV == 2 {
		goto bH
	}
	t = 25225709
	aR = bA
bI:
	g2 = m.G1
	if g2 == 2 {
		goto bJ
	}
	Z = bA
bK:
	g9 = m.G1
	bC = 0
	if base.B2i32(g9 == bC)|base.B2i32(Z == bC) != 0 {
		goto bL
	}
	aa = aR
bM:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(Z == 1) != 0 {
		goto bN
	}
	aS = t
bO:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(Z == 2) != 0 {
		goto bP
	}
b:
	hq = m.G1
	if hq == 1 {
		d = V
		e = g
		f = 19
		goto a
	}
	goto aK
bH:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 8
	gZ = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	g1 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	t = g0
	aR = g1
	goto bI
c:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = aV
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aT
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = aU
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 8
	goto b
bJ:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	Z = g8
	goto bK
bL:
	m.StepsLeft = b - 1
	ha = Fn4348(m)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		aT = t
		aU = aR
		aV = 0
		goto c
	}
	aa = ha
	goto bM
bN:
	m.StepsLeft = b - 1
	hd = Fn9554(m, t)
	a = m.M
	b = m.StepsLeft
	bD = 1
	he = m.G1
	if he == bD {
		aT = t
		aU = aa
		aV = bD
		goto c
	}
	aS = hd
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn7262(m, aa, aS)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		aT = aS
		aU = aa
		aV = 2
		goto c
	}
	goto b
	goto b
}
func Fn7972(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a3, a4, a5, a6, a7, d, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, w, c, aj, ak, al, am, an, ao, ap, aq, ar, as, bk int32
	var bl, bm, bn, bo, bp, bq, N, br, bs, at, au, O, n, x, bt, bu int32
	var av, aw, ax, ay, az, aA, aB, y, j, aC, q, k, o, z, bv, bw int32
	var bx, A, e, by, P, B, bz, aD, Q, aE, l, R, aF, aG, bA, aH int32
	var S, C, bB, D, h, E, aI, bC, aJ, bD, F, r, bE, T, G, bF int32
	var aK, bG, bH, U, bI, bJ, aL, H, bK, bL, s, t, V, bM, bN, bO int32
	var bP, bQ, bR, bS, aM, bT, bU, W, I, bV, bW, bX, bY, bZ, b0, b1 int32
	var aN, b2, b3, aO, b4, aP, b5, b6, b7, b8, b9, ca, cb, cc, aQ, cd int32
	var ce, cf, aR, cg, ch, X, Y, Z, aa, ab, ci, J, u, p, ac, ad int32
	var v, aS, ae, af, ag, aT, ah, aU, aV, K, cj, L, aW, ck, aX, ai int32
	var aY, i, cl, aZ, a0, a1, a2, cm, cn, co, cp, cq, cr, f, cs, ct int32
	var cu int32
	g = 0
	a3 = m.G1
	if a3 == 2 {
		goto k
	}
	w = l0
	c = l1
	aj = g
	ak = g
	al = g
	am = g
	an = g
	ao = g
	ap = g
	aq = g
	ar = g
	as = g
l:
	bk = m.G1
	if bk == 2 {
		goto m
	}
	N = g
n:
	br = m.G1
	if br == 0 {
		goto o
	}
	O = al
	n = ap
	x = ar
p:
	bt = m.G1
	if bt == 0 {
		goto q
	}
	ax = O
	ay = an
	az = ao
	aA = aq
r:
	aB = aj
	y = ak
	j = ax
	aC = am
	q = ay
	k = az
	o = aA
	z = as
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = m.G1
	if bv == 0 {
		goto t
	}
	A = aB
	e = aC
u:
	by = m.G1
	if by == 0 {
		goto v
	}
	T = A
	G = y
w:
	bF = m.G1
	aK = 0
	if base.B2i32(bF == aK)|base.B2i32(N == aK) != 0 {
		goto x
	}
	U = e
y:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	s = T
	t = G
	V = U
d:
	bM = m.G1
	if bM == 0 {
		goto A
	}
B:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(N == 1) != 0 {
		goto C
	}
D:
	ch = m.G1
	if ch == 0 {
		goto E
	}
	X = s
	Y = t
	Z = j
	aa = o
	ab = z
e:
	ci = m.G1
	if ci == 0 {
		goto F
	}
	i = c
a:
	cl = m.G1
	if cl == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 48
	a7 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	be = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = a8
	c = bj
	aj = a9
	ak = ba
	al = bb
	am = bc
	an = bd
	ao = be
	ap = bf
	aq = bg
	ar = bh
	as = bi
	goto l
f:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = a2
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = z
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 48
	m.StepsLeft = b
	return 0
m:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	N = bq
	goto n
o:
	bs = m.G0
	at = bs - 16
	m.G0 = at
	au = *(*int32)(unsafe.Add(a, uint32(w+116)))
	O = base.B2i32(au <= 0)
	n = at
	x = au
	goto p
q:
	if O != 0 {
		i = c
		goto a
	}
	if c == 0 {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu&32512 == 11008 {
		goto I
	}
	aw = c
J:
	ax = c
	ay = aw
	az = c
	aA = 0
	goto r
H:
	i = 0
	goto a
I:
	av = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if av == 0 {
		i = c
		goto a
	}
	aw = av
	goto J
t:
	bw = *(*int32)(unsafe.Add(a, uint32(q+24)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	A = base.B2i32(bx&128 == 0)
	e = bw
	goto u
v:
	if A != 0 {
		F = A
		r = y
		goto b
	}
	P = e + 8
	B = *(*int32)(unsafe.Add(a, uint32(P)))
	bz = base.B2i32(B <= 0)
	if B <= 0 {
		F = bz
		r = y
		goto b
	}
	aD = e + 12
	Q = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = 0
	l = aE
	R = aE
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l+Q))))
	if aF != 9 {
		goto L
	}
	aG = 8
	bA = base.I32_div_s(R, aG)
	aH = bA<<3 + aG
	if x < aH {
		goto g
	}
	S = aH
M:
	C = l + 1
	if B <= C {
		D = C
		goto h
	}
	if S < x {
		l = C
		R = S
		goto K
	}
	D = C
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	h = B - D
	if h != 0 {
		goto N
	}
O:
	E = *(*int32)(unsafe.Add(a, uint32(P)))
	if h < 0 {
		s = E
		t = h
		V = e
		goto d
	}
	if E < h {
		s = E
		t = h
		V = e
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI == 0 {
		goto c
	}
	if E <= h {
		goto c
	}
	if aI == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
c:
	*(*int32)(unsafe.Add(a, uint32(P))) = h
	bC = *(*int32)(unsafe.Add(a, uint32(aD)))
	aJ = h + bC
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bD)
	F = aJ
	r = h
b:
	if o == 0 {
		goto P
	}
	T = F
	G = r
	goto w
g:
	bB = base.B2i32(l == 0)
	if l == 0 {
		F = l
		r = bB
		goto b
	}
	D = l
	goto h
L:
	if aF != 32 {
		goto g
	}
	S = R + 1
	goto M
N:
	base.MemoryCopy(m, Q, D+Q, h)
	goto O
P:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	X = 0
	Y = r
	Z = j
	aa = e
	ab = bE
	goto e
x:
	m.StepsLeft = b - 1
	bG = Fn8013(m, w, o, e)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		aZ = T
		a0 = G
		a1 = e
		a2 = 0
		goto f
	}
	U = bG
	goto y
z:
	if U == 0 {
		goto Q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aL = 32
	H = *(*int32)(unsafe.Add(a, uint32(j+aL)))
	*(*int32)(unsafe.Add(a, uint32(k+aL))) = H
	if H == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H+28))) = bJ
	X = 1
	Y = G
	Z = H
	aa = o
	ab = z
	goto e
Q:
	i = 0
	goto a
R:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if bK&32512 != 16384 {
		i = c
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bL&-32513 | 16128
	i = c
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	goto B
C:
	bO = m.G1
	if bO == 2 {
		goto S
	}
	W = 25284820
	I = n
T:
	bV = m.G1
	if bV == 2 {
		goto U
	}
	aN = 0
V:
	b2 = m.G1
	if b2 == 0 {
		goto W
	}
X:
	b4 = m.G1
	aP = 0
	if base.B2i32(b4 == aP)|base.B2i32(aN == aP) != 0 {
		goto Y
	}
Z:
	b6 = m.G1
	if b6 == 0 {
		goto aa
	}
ab:
	aR = 1
	cg = m.G1
	if cg == aR {
		aZ = s
		a0 = t
		a1 = V
		a2 = aR
		goto f
	}
	goto D
S:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 8
	bS = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(aM)))
	bU = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	W = bT
	I = bU
	goto T
ac:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = W
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = I
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 8
	goto ab
U:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aN = b1
	goto V
W:
	b3 = m.G0
	aO = b3 - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = I
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5111(m, W, I)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ac
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	u = X
	ac = Z
	v = q
	ae = k
	ag = aa
	ah = ab
	J = u
	p = ac
	ad = v
	aS = ae
	af = ag
	aT = ah
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto ad
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	cj = base.B2i32(K&32512 != 11008)
	if K&32512 != 11008 {
		aX = cj
		ai = ad
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(p+24)))
	if L == 0 {
		aY = af
		goto ae
	}
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	ck = base.B2i32(uint32(int32(uint32(aW)>>8)&127-63) <= 1)
	if uint32(int32(uint32(aW)>>8)&127-63) <= 1 {
		aX = ck
		ai = L
		goto j
	}
	aY = 0
ae:
	u = 0
	v = L
	ag = aY
	ah = K
	J = u
	ad = v
	af = ag
	aT = ah
	goto i
af:
	u = 1
	ac = aV
	v = 0
	ae = p
	J = u
	p = ac
	ad = v
	aS = ae
	goto i
ad:
	aU = int32(uint32(aT)>>8) & 127
	if base.B2i32(aU != 64)&base.B2i32(aU != 43) != 0 {
		i = c
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p+32)))
	if aV != 0 {
		goto af
	}
	i = c
	goto a
j:
	if ai != 0 {
		aB = J
		y = Y
		j = p
		aC = aX
		q = ai
		k = aS
		o = af
		z = K
		goto s
	}
	i = c
	goto a
G:
	m.G0 = n + 16
	m.StepsLeft = b
	return i
}
func Fn8680(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, c7, c8, c9, da, db, K, dc, dd, de, df, d, c, bm, L, dg int32
	var dh, di, dj, dk, dl, dm, n, dn, as, do, bn, N, bo, O, P, at int32
	var r, au, bp, bq, br, Q, bs, av, aw, bt, bu, bv, R, bw, o, g int32
	var bx, by, S, ax, ay, az, aA, s, bz, bA, dp, aB, bB, aC, dq, bC int32
	var bD, dr, ds, dt, du, dv, bE, dw, dx, t, bF, dy, dz, dA, dB, dC int32
	var dD, dE, aD, dF, T, dG, bG, bH, bI, bJ, bK, aE, U, dH, bL, dI int32
	var dJ, aF, dK, V, bM, dL, dM, bN, dN, bO, dO, bP, bQ, bR, dP, dQ int32
	var dR, dS, dT, dU, bS, dV, dW, dX, W, dY, bT, e, aG, dZ, aH, d0 int32
	var bU, d1, aI, bV, aJ, d2, bW, d3, d4, d5, d6, d7, bX, d8, d9, u int32
	var bY, ea, eb, ec, ed, ee, ef, eg, aK, eh, X, ei, bZ, b0, b1, b2 int32
	var b3, aL, Y, ej, b4, ek, el, aM, em, Z, b5, en, eo, b6, ep, b7 int32
	var eq, b8, b9, ca, er, es, et, eu, ev, ew, cb, ex, ey, ez, aa, cc int32
	var eA, cd, f, aN, eB, aO, aP, ce, eC, aQ, cf, cg, eD, ch, ci, cj int32
	var aR, aS, ck, eE, cl, v, ab, eF, aT, aU, cm, eG, aV, cn, co, eH int32
	var cp, cq, cr, aW, aX, cs, eI, ct, w, x, eJ, cu, cv, ac, i, cw int32
	var ad, eK, ae, p, eL, eM, cx, cy, cz, af, y, eN, aY, z, aZ, cA int32
	var cB, cC, ag, cD, a0, a1, cE, cF, cG, ah, cH, q, h, cI, ai, a2 int32
	var a3, a4, A, cJ, cK, cL, a5, a6, a7, aj, eO, a8, eP, eQ, eR, eS int32
	var eT, a9, eU, eV, eW, B, cM, cN, eX, eY, eZ, e0, e1, e2, e3, cO int32
	var e4, cP, e5, ak, al, e6, cQ, ba, e7, e8, j, e9, bb, cR, fa, cS int32
	var cT, fb, fc, fd, fe, ff, fg, bc, fh, fi, fj, cU, fk, bd, fl, am int32
	var C, k, D, fm, fn, fo, be, fp, cV, bf, cW, bg, fq, bh, fr, fs int32
	var ft, fu, fv, bi, fw, fx, fy, E, cX, cY, fz, fA, fB, fC, fD, fE int32
	var fF, cZ, fG, c0, fH, an, ao, fI, c1, bj, fJ, fK, l, fL, bk, c2 int32
	var fM, c3, c4, fN, fO, fP, fQ, fR, fS, bl, fT, fU, fV, c5, fW, c6 int32
	var ap, fX, F, G, H, I, J, fY, fZ, f0, f1, f2, f3, aq, f4, f5 int32
	var f6 int32
	ar = 0
	c7 = m.G1
	if c7 == 2 {
		goto y
	}
	d = l0
	c = l1
	bm = ar
	L = ar
z:
	dg = m.G1
	if dg == 2 {
		goto A
	}
	n = ar
B:
	dn = m.G1
	if dn != 0 {
		goto C
	}
	as = base.B2i32(d&1 == 0)
D:
	do = m.G1
	if do == 0 {
		goto E
	}
	aC = as
F:
	dq = m.G1
	bC = 0
	if base.B2i32(dq == bC)|base.B2i32(n == bC) != 0 {
		goto G
	}
	bT = d
H:
	e = bT
	aG = aC
i:
	dZ = m.G1
	if dZ != 0 {
		goto I
	}
	aH = base.B2i32(c&1 == 0)
J:
	d0 = m.G1
	if d0 == 0 {
		goto K
	}
	aJ = aH
L:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(n == 1) != 0 {
		goto M
	}
	cd = c
N:
	f = cd
	aN = aJ
j:
	eB = m.G1
	if eB == 0 {
		goto O
	}
	cv = aN
P:
	ac = e
	i = f
	cw = cv
	ad = L
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = m.G1
	if eK == 0 {
		goto R
	}
	ae = ac
	p = cw
S:
	eL = m.G1
	if eL == 0 {
		goto T
	}
	a5 = ae
	a6 = i
	a7 = p
	aj = ad
U:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(n == 2) != 0 {
		goto V
	}
	bd = a5
W:
	fl = m.G1
	if fl == 0 {
		goto X
	}
	am = bd
	C = a6
	k = a7
	D = aj
k:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(n == 3) != 0 {
		goto Y
	}
	be = am
Z:
	fp = m.G1
	if fp == 0 {
		goto aa
	}
	cV = be
	bf = C
	cW = k
	bg = D
ab:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(n == 4) != 0 {
		goto ac
	}
	c6 = bf
ad:
	ap = c6
f:
	fX = m.G1
	if fX == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(K)))
	dd = *(*int32)(unsafe.Add(a, uint32(K)+8))
	de = *(*int32)(unsafe.Add(a, uint32(K)+12))
	df = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d = dc
	c = df
	bm = dd
	L = de
	goto z
a:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = J
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = I
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 16
	m.StepsLeft = b
	return 0
A:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	n = dm
	goto B
C:
	as = bm
	goto D
E:
	if as == 0 {
		goto af
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aB = dp & 32
	if aB != 0 {
		e = d
		aG = aB
		goto i
	}
	bB = aB
ag:
	aC = bB
	goto F
af:
	if c&1 != 0 {
		goto ah
	}
	bA = base.B2i32(d < 0)
	if d < 0 {
		bB = bA
		goto ag
	}
	e = d
	aG = bA
	goto i
ah:
	bn = 1
	N = c >> (uint(bn) % 32)
	bo = c >> 31
	O = N ^ bo - bo
	P = d >> (uint(bn) % 32)
	if P == 0 {
		ay = d
		az = P
		aA = N
		s = O
		goto l
	}
	at = P >> 31
	r = P ^ at - at
	if N == 0 {
		goto ai
	}
	au = 0
	if (r|O)&1 == au {
		goto aj
	}
	bt = r
	bu = au
	bv = O
ak:
	R = bt
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 1
	if R&bw == 0 {
		R = int32(uint32(R) >> (uint(bw) % 32))
		goto al
	}
	o = R
	g = bv
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 1
	if g&bx == 0 {
		g = int32(uint32(g) >> (uint(bx) % 32))
		goto m
	}
	by = g - o
	if uint32(o) < uint32(g) {
		goto am
	}
	S = g
an:
	if uint32(g) < uint32(o) {
		goto ao
	}
	ax = by
ap:
	if ax != 0 {
		o = S
		g = ax
		goto m
	}
	ay = by
	az = g
	aA = S
	s = S << (uint(bu) % 32)
l:
	if s+1073741824 < 0 {
		cV = ay
		bf = az
		cW = aA
		bg = s
		goto ab
	}
	bz = 1
	m.StepsLeft = b
	return s<<(uint(bz)%32) | bz
ai:
	ay = at
	az = r
	aA = N
	s = r
	goto l
aj:
	bp = r
	bq = au
	br = O
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 1
	bs = bq + Q
	av = int32(uint32(bp) >> (uint(Q) % 32))
	aw = int32(uint32(br) >> (uint(Q) % 32))
	if (av|aw)&Q == 0 {
		bp = av
		bq = bs
		br = aw
		goto aq
	}
	bt = av
	bu = bs
	bv = aw
	goto ak
am:
	S = o
	goto an
ao:
	ax = o - g
	goto ap
G:
	bD = 0
	dr = m.G1
	if dr == 2 {
		goto ar
	}
	t = d
	bF = bD
as:
	dy = m.G1
	if dy == 2 {
		goto at
	}
	aD = bD
au:
	dF = m.G1
	if dF != 0 {
		goto av
	}
	T = base.B2i32(t&1 == 0)
aw:
	dG = m.G1
	if dG == 0 {
		goto ax
	}
	aE = t
	U = T
ay:
	dH = m.G1
	bL = 0
	if base.B2i32(dH == bL)|base.B2i32(aD == bL) != 0 {
		goto az
	}
	aF = aE
aA:
	dK = m.G1
	if dK == 0 {
		goto aB
	}
	V = aF
	bM = U
aC:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(aD == 1) != 0 {
		goto aD
	}
	bO = V
aE:
	dO = m.G1
	if dO == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dY = m.G1
	if dY == 1 {
		F = d
		G = c
		H = aC
		I = L
		J = 0
		goto a
	}
	bT = W
	goto H
ar:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 8
	dv = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(bE)))
	dx = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	t = dw
	bF = dx
	goto as
n:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bR
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bP
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bQ
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 8
	W = 0
	goto d
at:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aD = dE
	goto au
av:
	T = bF
	goto aw
ax:
	if T != 0 {
		V = t
		bM = T
		goto aC
	}
	bG = 0
	bH = t >> 1
	bI = bG - bH
	bJ = base.B2i32(bH == -1073741824)
	if bJ != bG {
		aE = bJ
		U = bI
		goto ay
	}
	bK = 1
	W = bI<<(uint(bK)%32) | bK
	goto d
az:
	m.StepsLeft = b - 1
	dI = Fn4242(m, U)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bP = aE
		bQ = U
		bR = 0
		goto n
	}
	aF = dI
	goto aA
aB:
	W = aF
	goto d
aD:
	m.StepsLeft = b - 1
	dM = Fn4293(m, V)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dN = m.G1
	if dN == bN {
		bP = V
		bQ = bM
		bR = bN
		goto n
	}
	bO = dM
	goto aE
aF:
	W = bO
	goto d
I:
	aH = aG
	goto J
K:
	if aH == 0 {
		goto aG
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aI = d1 & 32
	if aI != 0 {
		f = c
		aN = aI
		goto j
	}
	bV = aI
aH:
	aJ = bV
	goto L
aG:
	bU = base.B2i32(c < 0)
	if c < 0 {
		bV = bU
		goto aH
	}
	f = c
	aN = bU
	goto j
M:
	bW = 0
	d3 = m.G1
	if d3 == 2 {
		goto aI
	}
	u = c
	bY = bW
aJ:
	ea = m.G1
	if ea == 2 {
		goto aK
	}
	aK = bW
aL:
	eh = m.G1
	if eh != 0 {
		goto aM
	}
	X = base.B2i32(u&1 == 0)
aN:
	ei = m.G1
	if ei == 0 {
		goto aO
	}
	aL = u
	Y = X
aP:
	ej = m.G1
	b4 = 0
	if base.B2i32(ej == b4)|base.B2i32(aK == b4) != 0 {
		goto aQ
	}
	aM = aL
aR:
	em = m.G1
	if em == 0 {
		goto aS
	}
	Z = aM
	b5 = Y
aT:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(aK == 1) != 0 {
		goto aU
	}
	b7 = Z
aV:
	eq = m.G1
	if eq == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cc = 1
	eA = m.G1
	if eA == cc {
		F = e
		G = c
		H = aJ
		I = L
		J = cc
		goto a
	}
	cd = aa
	goto N
aI:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 8
	d7 = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bX)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	u = d8
	bY = d9
	goto aJ
o:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = ca
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = b8
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = b9
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 8
	aa = 0
	goto e
aK:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aK = eg
	goto aL
aM:
	X = bY
	goto aN
aO:
	if X != 0 {
		Z = u
		b5 = X
		goto aT
	}
	bZ = 0
	b0 = u >> 1
	b1 = bZ - b0
	b2 = base.B2i32(b0 == -1073741824)
	if b2 != bZ {
		aL = b2
		Y = b1
		goto aP
	}
	b3 = 1
	aa = b1<<(uint(b3)%32) | b3
	goto e
aQ:
	m.StepsLeft = b - 1
	ek = Fn4242(m, Y)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		b8 = aL
		b9 = Y
		ca = 0
		goto o
	}
	aM = ek
	goto aR
aS:
	aa = aM
	goto e
aU:
	m.StepsLeft = b - 1
	eo = Fn4293(m, Z)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	ep = m.G1
	if ep == b6 {
		b8 = Z
		b9 = b5
		ca = b6
		goto o
	}
	b7 = eo
	goto aV
aW:
	aa = b7
	goto e
O:
	if e&1 != 0 {
		goto aX
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if aO&16384 == 0 {
		goto aY
	}
	aQ = 1
	cf = aO & 16744448
	if cf == 0 {
		v = aQ
		goto b
	}
	cg = e + 12
	eD = *(*int32)(unsafe.Add(a, uint32(cg)))
	if eD == 0 {
		goto aZ
	}
	ab = 0
g:
	if ab != 0 {
		ap = f
		goto f
	}
a0:
	if f&1 != 0 {
		goto a1
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if aT&16384 == 0 {
		goto a2
	}
	aV = 1
	cn = aT & 16744448
	if cn == 0 {
		w = aV
		goto c
	}
	co = f + 12
	eH = *(*int32)(unsafe.Add(a, uint32(co)))
	if eH == 0 {
		goto a3
	}
	x = 0
h:
	eJ = base.B2i32(x == 0)
	if x == 0 {
		cu = eJ
		goto p
	}
	m.StepsLeft = b
	return e
aX:
	if e != 1 {
		goto a0
	}
	ap = f
	goto f
b:
	ab = v
	goto g
q:
	v = 1
	goto b
r:
	aS = aR<<2 + cj - 4
	ck = aR
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if eE != 0 {
		goto a5
	}
	cl = ck - 1
	if cl != 0 {
		aS = aS - 4
		ck = cl
		goto a4
	}
	goto q
aZ:
	if cf == 32768 {
		v = aQ
		goto b
	}
	ci = int32(uint32(aO)>>15) & 511
	if ci == 0 {
		v = aQ
		goto b
	}
	cj = cg
	aR = ci
	goto r
a6:
	ch = 1
	if aP != ch {
		cj = ce
		aR = aP
		goto r
	}
	v = ch
	goto b
aY:
	aP = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aP == 0 {
		goto q
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e+16)))
	eC = *(*int32)(unsafe.Add(a, uint32(ce)))
	if eC == 0 {
		goto a6
	}
	ab = 0
	goto g
a5:
	ab = 0
	goto g
p:
	cv = cu
	goto P
a1:
	eF = base.B2i32(f != 1)
	if f != 1 {
		cu = eF
		goto p
	}
	m.StepsLeft = b
	return e
c:
	x = w
	goto h
s:
	w = 1
	goto c
t:
	aX = aW<<2 + cr - 4
	cs = aW
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eI != 0 {
		goto a8
	}
	ct = cs - 1
	if ct != 0 {
		aX = aX - 4
		cs = ct
		goto a7
	}
	goto s
a3:
	if cn == 32768 {
		w = aV
		goto c
	}
	cq = int32(uint32(aT)>>15) & 511
	if cq == 0 {
		w = aV
		goto c
	}
	cr = co
	aW = cq
	goto t
a9:
	cp = 1
	if aU != cp {
		cr = cm
		aW = aU
		goto t
	}
	w = cp
	goto c
a2:
	aU = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aU == 0 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f+16)))
	eG = *(*int32)(unsafe.Add(a, uint32(cm)))
	if eG == 0 {
		goto a9
	}
	x = 0
	goto h
a8:
	x = 0
	goto h
R:
	ae = base.B2i32(ac&1 == 0)
	p = ac
	goto S
T:
	if ae != 0 {
		am = ae
		C = i
		k = p
		D = ad
		goto k
	}
	if p == 1 {
		ap = i
		goto f
	}
	eM = base.B2i32(i&1 == 0)
	if i&1 == 0 {
		am = eM
		C = i
		k = p
		D = ad
		goto k
	}
	cx = 1
	cy = i >> (uint(cx) % 32)
	cz = i >> 31
	af = cy ^ cz - cz
	y = p >> (uint(cx) % 32)
	eN = base.B2i32(y == 0)
	if y == 0 {
		a3 = y
		a4 = eN
		A = af
		goto u
	}
	aY = y >> 31
	z = aY ^ y - aY
	if cy == 0 {
		goto ba
	}
	aZ = 0
	if (z|af)&1 == aZ {
		goto bb
	}
	cE = z
	cF = aZ
	cG = af
bc:
	ah = cE
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = 1
	if ah&cH == 0 {
		ah = int32(uint32(ah) >> (uint(cH) % 32))
		goto bd
	}
	q = ah
	h = cG
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = 1
	if h&cI == 0 {
		h = int32(uint32(h) >> (uint(cI) % 32))
		goto v
	}
	if uint32(q) < uint32(h) {
		goto be
	}
	ai = h
bf:
	if uint32(h) < uint32(q) {
		goto bg
	}
	a2 = h - q
bh:
	if a2 != 0 {
		q = ai
		h = a2
		goto v
	}
	a3 = h
	a4 = ai
	A = ai << (uint(cF) % 32)
u:
	cJ = 0
	cK = base.B2i32(A+1073741824 < cJ)
	if cK == cJ {
		goto bi
	}
	a5 = cK
	a6 = a3
	a7 = a4
	aj = A
	goto U
ba:
	a3 = z
	a4 = aY
	A = z
	goto u
bb:
	cA = z
	cB = aZ
	cC = af
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 1
	cD = cB + ag
	a0 = int32(uint32(cA) >> (uint(ag) % 32))
	a1 = int32(uint32(cC) >> (uint(ag) % 32))
	if (a0|a1)&ag == 0 {
		cA = a0
		cB = cD
		cC = a1
		goto bj
	}
	cE = a0
	cF = cD
	cG = a1
	goto bc
be:
	ai = q
	goto bf
bg:
	a2 = q - h
	goto bh
bi:
	cL = 1
	m.StepsLeft = b
	return A<<(uint(cL)%32) | cL
V:
	a8 = 0
	eP = m.G1
	if eP == 2 {
		goto bk
	}
	B = aj
	cM = a8
	cN = a8
bl:
	eX = m.G1
	if eX == 2 {
		goto bm
	}
	cO = a8
bn:
	e4 = m.G1
	if e4 == 0 {
		goto bo
	}
	ak = cM
	al = cN
bp:
	e6 = m.G1
	cQ = 0
	if base.B2i32(e6 == cQ)|base.B2i32(cO == cQ) != 0 {
		goto bq
	}
	j = ak
br:
	e9 = m.G1
	if e9 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	fk = m.G1
	if fk == 1 {
		F = a5
		G = a6
		H = a7
		I = aj
		J = 2
		goto a
	}
	bd = cU
	goto W
bk:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 12
	eT = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(a9)))
	eV = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	B = eU
	cM = eV
	cN = eW
	goto bl
bt:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = 0
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = B
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = al
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 12
	cU = 0
	goto w
bm:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	cO = e3
	goto bn
bo:
	cP = B >> 31
	e5 = *(*int32)(unsafe.Add(a, _consts[61]))
	ak = e5
	al = cP ^ B - cP
	goto bp
bq:
	ba = 1
	m.StepsLeft = b - 1
	e7 = Fn4221(m, ak, ba, ba)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == ba {
		goto bt
	}
	j = e7
	goto br
bs:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if bb&16384 != 0 {
		goto bu
	}
	fa = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = al
	cS = bb
	cT = 1
bv:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = cT
	if B < 0 {
		goto bw
	}
bx:
	cU = j
	goto w
bu:
	cR = bb&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	cS = cR
	cT = al
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(j))) = cS & -8193
	goto bx
X:
	m.StepsLeft = b
	return bd
Y:
	m.StepsLeft = b - 1
	fn = Fn7484(m, C, k)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		F = am
		G = C
		H = k
		I = D
		J = 3
		goto a
	}
	be = fn
	goto Z
aa:
	ac = be
	i = k
	cw = k
	ad = D
	goto Q
ac:
	bh = 0
	fr = m.G1
	if fr == 2 {
		goto by
	}
	E = bg
	cX = bh
	cY = bh
bz:
	fz = m.G1
	if fz == 2 {
		goto bA
	}
	cZ = bh
bB:
	fG = m.G1
	if fG == 0 {
		goto bC
	}
	an = cX
	ao = cY
bD:
	fI = m.G1
	c1 = 0
	if base.B2i32(fI == c1)|base.B2i32(cZ == c1) != 0 {
		goto bE
	}
	l = an
bF:
	fL = m.G1
	if fL == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fW = m.G1
	if fW == 1 {
		F = cV
		G = bf
		H = cW
		I = bg
		J = 4
		goto a
	}
	c6 = c5
	goto ad
by:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 12
	fv = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(bi)))
	fx = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	E = fw
	cX = fx
	cY = fy
	goto bz
bH:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = 0
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = E
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = ao
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 12
	c5 = 0
	goto x
bA:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	cZ = fF
	goto bB
bC:
	c0 = E >> 31
	fH = *(*int32)(unsafe.Add(a, _consts[61]))
	an = fH
	ao = c0 ^ E - c0
	goto bD
bE:
	bj = 1
	m.StepsLeft = b - 1
	fJ = Fn4221(m, an, bj, bj)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == bj {
		goto bH
	}
	l = fJ
	goto bF
bG:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if bk&16384 != 0 {
		goto bI
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = ao
	c3 = bk
	c4 = 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = c4
	if E < 0 {
		goto bK
	}
bL:
	c5 = l
	goto x
bI:
	c2 = bk&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(l))) = c2
	c3 = c2
	c4 = ao
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(l))) = c3 & -8193
	goto bL
ae:
	m.StepsLeft = b
	return ap
}
func Fn8692(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, ck, cl, cm, cn, co, G, cp, cq, cr, cs, ct, f, c, bi, e int32
	var v, cu, cv, cw, cx, cy, cz, cA, h, cB, aC, cC, cD, bj, bk, cE int32
	var cF, cG, cH, X, Y, cI, bl, cJ, cK, aD, cL, w, bm, x, cM, cN int32
	var y, cO, cP, cQ, bn, cR, Z, cS, bo, cT, cU, cV, cW, cX, aa, cY int32
	var cZ, c0, aE, aF, bp, c1, c2, c3, c4, c5, c6, c7, aG, c8, c9, aH int32
	var bq, br, da, ab, ac, aI, db, bs, dc, dd, i, de, aJ, df, dg, dh int32
	var bt, di, dj, bu, bv, bw, dk, dl, dm, dn, do, dp, ad, dq, dr, ds int32
	var bx, dt, aK, du, d, dv, by, bz, aL, g, dw, j, aM, dx, dy, aN int32
	var dz, bA, aO, aP, dA, H, bB, dB, ae, bC, aQ, aR, aS, I, dC, af int32
	var dD, dE, dF, dG, dH, J, dI, dJ, dK, dL, dM, z, ag, bD, bE, bF int32
	var dN, dO, dP, dQ, dR, dS, dT, aT, dU, dV, r, bG, K, ah, ai, dW int32
	var bH, dX, dY, L, dZ, aU, d0, aV, aj, d1, d2, bI, ak, bJ, d3, aW int32
	var d4, d5, aX, d6, bK, bL, bM, d7, bN, bO, bP, d8, d9, ea, eb, ec int32
	var ed, N, ee, ef, eg, bQ, eh, O, ei, bR, al, ej, bS, ek, bT, bU int32
	var bV, bW, s, el, bX, aY, am, em, bY, bZ, A, B, en, b0, eo, b1 int32
	var ep, eq, er, an, ao, ap, aq, es, et, eu, aZ, ev, C, D, P, Q int32
	var R, ew, b2, ex, ey, ez, eA, eB, ar, eC, eD, eE, eF, a0, a1, a2 int32
	var b3, eG, eH, eI, eJ, eK, eL, eM, a3, eN, eO, E, as, at, t, eP int32
	var b4, b5, eQ, eR, eS, eT, a4, eU, a5, eV, eW, b6, eX, b7, b8, eY int32
	var eZ, e0, e1, e2, e3, au, e4, e5, e6, b9, e7, a6, e8, av, aw, ax int32
	var ay, az, e9, ca, fa, fb, fc, fd, fe, ff, fg, cb, fh, fi, fj, fk int32
	var fl, fm, fn, cc, fo, fp, a7, fq, cd, ce, fr, fs, ft, fu, fv, fw int32
	var fx, cf, fy, fz, fA, fB, fC, fD, fE, a8, a9, ba, bb, aA, cg, fF int32
	var ch, S, u, F, T, U, fG, fH, fI, fJ, aB, bc, bd, fK, fL, fM int32
	var ci, fN, k, l, n, o, p, q, fO, fP, fQ, fR, fS, fT, V, fU int32
	var fV, fW int32
	var fX, cj, be, bf, bg, bh float64
	W = 0
	ck = m.G1
	if ck == 2 {
		goto s
	}
	f = l0
	c = l1
	bi = W
	e = W
	v = W
t:
	cu = m.G1
	if cu == 2 {
		goto u
	}
	h = W
v:
	cB = m.G1
	if cB != 0 {
		goto w
	}
	aC = c & 1
x:
	cC = m.G1
	if cC == 0 {
		goto y
	}
	X = aC
	Y = v
z:
	cI = m.G1
	bl = 0
	if base.B2i32(cI == bl)|base.B2i32(h == bl) != 0 {
		goto A
	}
	aD = f
B:
	cL = m.G1
	if cL == 0 {
		goto C
	}
	w = aD
	bm = X
	x = Y
D:
	cM = m.G1
	if cM == 0 {
		goto E
	}
	y = bm
F:
	cO = m.G1
	if cO == 0 {
		goto G
	}
H:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 1) != 0 {
		goto I
	}
	Z = w
J:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
	aK = Z
L:
	du = m.G1
	if du == 0 {
		goto M
	}
	d = aK
N:
	dv = m.G1
	if dv == 0 {
		goto O
	}
	aL = y
	g = x
P:
	dw = m.G1
	if dw == 0 {
		goto Q
	}
	j = aL
	aM = e
R:
	dx = m.G1
	if dx == 0 {
		goto S
	}
	aS = j
	I = aM
T:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(h == 3) != 0 {
		goto U
	}
	O = aS
V:
	ei = m.G1
	if ei == 0 {
		goto W
	}
	bR = O
	al = I
X:
	ej = m.G1
	if ej == 0 {
		goto Y
	}
	bV = bR
Z:
	bW = bV
	s = al
aa:
	el = m.G1
	if el == 0 {
		goto ab
	}
	aY = bW
	am = s
g:
	em = m.G1
	if em == 0 {
		goto ac
	}
	bZ = aY
ad:
	A = bZ
	B = am
b:
	en = m.G1
	if en == 0 {
		goto ae
	}
	an = c
	ao = A
	ap = B
	aq = g
af:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(h == 4) != 0 {
		goto ag
	}
	aZ = d
ah:
	ev = m.G1
	if ev == 0 {
		goto ai
	}
	C = aZ
	D = an
	P = ao
	Q = ap
	R = aq
f:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(h == 5) != 0 {
		goto aj
	}
	a6 = C
ak:
	e8 = m.G1
	if e8 == 0 {
		goto al
	}
	av = a6
	aw = D
	ax = P
	ay = Q
	az = R
h:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(h == 6) != 0 {
		goto am
	}
an:
	fE = m.G1
	if fE == 0 {
		goto ao
	}
	a8 = av
	a9 = aw
	ba = ax
	bb = ay
	aA = az
i:
	if aA != 0 {
		goto ap
	}
	cg = 28512348
aq:
	fF = m.G1
	if fF != 0 {
		goto ar
	}
	ch = cg
as:
	S = a8
	u = a9
	F = ch
	T = bb
	U = aA
c:
	fG = m.G1
	if fG == 0 {
		goto at
	}
	aB = S
	bc = u
	bd = F
au:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(h == 7) != 0 {
		goto av
	}
	ci = aB
aw:
	fN = m.G1
	if fN == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 20
	co = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(G)))
	cq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f = cp
	c = ct
	bi = cq
	e = cr
	v = cs
	goto t
a:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = q
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(V))) = k
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = p
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 20
	m.StepsLeft = b
	return 0
u:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	h = cA
	goto v
w:
	aC = bi
	goto x
y:
	if aC == 0 {
		goto ay
	}
az:
	cF = base.B2i32(c == 1)
	if c == 1 {
		av = f
		aw = c
		ax = cF
		ay = e
		az = v
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f+16)))
	cH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	X = cH
	Y = cG
	goto z
ay:
	cD = base.B2i32(c == 0)
	if c == 0 {
		C = f
		D = c
		P = cD
		Q = e
		R = v
		goto f
	}
	bj = c & 2
	if bj != 0 {
		C = f
		D = c
		P = bj
		Q = e
		R = v
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	cE = base.B2i32(bk&31 != 10)
	if bk&31 != 10 {
		w = f
		bm = cE
		x = v
		goto D
	}
	goto az
A:
	m.StepsLeft = b - 1
	cJ = Fn8689(m, f, X, Y, c, 3, 47)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		k = f
		l = c
		n = X
		o = e
		p = Y
		q = 0
		goto a
	}
	aD = cJ
	goto B
C:
	m.StepsLeft = b
	return aD
E:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	y = cN&31 - 4
	goto F
G:
	switch y {
	case 0:
	default:
		C = w
		D = c
		P = y
		Q = e
		R = x
		goto f
	case 11:
		d = w
		goto N
	}
	goto H
I:
	m.StepsLeft = b - 1
	cQ = Fn8693(m, w)
	a = m.M
	b = m.StepsLeft
	bn = 1
	cR = m.G1
	if cR == bn {
		k = w
		l = c
		n = y
		o = e
		p = x
		q = bn
		goto a
	}
	Z = cQ
	goto J
K:
	bo = 0
	cT = m.G1
	if cT == 2 {
		goto aA
	}
	aE = Z
	aF = c
	cj = float64(0)
	bp = bo
aB:
	c1 = m.G1
	if c1 == 2 {
		goto aC
	}
	aG = bo
aD:
	c8 = m.G1
	if c8 == 0 {
		goto aE
	}
	ab = aE
	ac = aF
	bh = cj
	aI = bp
aF:
	db = m.G1
	bs = 0
	if base.B2i32(db == bs)|base.B2i32(aG == bs) != 0 {
		goto aG
	}
	i = ac
aH:
	de = m.G1
	if de == 0 {
		goto aI
	}
	aJ = ab
aJ:
	df = m.G1
	if df == 0 {
		goto aK
	}
aL:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(aG == 1) != 0 {
		goto aM
	}
d:
	dj = m.G1
	if dj == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dt = m.G1
	if dt == 1 {
		k = Z
		l = c
		n = y
		o = e
		p = x
		q = 2
		goto a
	}
	aK = bx
	goto L
aA:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 20
	cX = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aa)))
	fX = *(*float64)(unsafe.Add(a, uint32(aa)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aE = cY
	aF = c0
	cj = fX
	bp = cZ
	goto aB
k:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bw
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bu
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bv
	*(*float64)(unsafe.Add(a, uint32(ad)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = aI
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 20
	bx = 0
	goto j
aC:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aG = c7
	goto aD
aE:
	c9 = m.G0
	aH = c9 - 16
	m.G0 = aH
	bq = 12
	be = *(*float64)(unsafe.Add(a, uint32(aE+bq)))
	bf = *(*float64)(unsafe.Add(a, uint32(aF+bq)))
	if base.F64_ne(bf, float64(0)) != 0 {
		goto aO
	}
	if base.F64_eq(be, float64(0)) != 0 {
		bg = math.Float64frombits(uint64(0x7ff8000000000000))
		goto l
	}
	bg = base.F64_mul(base.F64_mul(be, base.F64_copysign(float64(1), bf)), math.Float64frombits(uint64(0x7ff0000000000000)))
l:
	m.StepsLeft = b - 1
	br = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = br
	da = *(*int32)(unsafe.Add(a, _consts[71]))
	ab = br
	ac = da
	bh = bg
	aI = aH
	goto aF
aO:
	bg = base.F64_div(be, bf)
	goto l
aG:
	m.StepsLeft = b - 1
	dc = Fn5648(m, ab, ac, 4, 20)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		bu = ab
		bv = ac
		bw = 0
		goto k
	}
	i = dc
	goto aH
aI:
	*(*float64)(unsafe.Add(a, uint32(i+12))) = bh
	aJ = base.B2i32(i == 0)
	goto aJ
aK:
	if aJ != 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if dg&8 != 0 {
		goto d
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn10625(m, i)
	a = m.M
	b = m.StepsLeft
	bt = 1
	di = m.G1
	if di == bt {
		bu = aJ
		bv = i
		bw = bt
		goto k
	}
	goto d
aN:
	m.G0 = aI + 16
	bx = i
	goto j
M:
	m.StepsLeft = b
	return aK
O:
	by = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bz = base.B2i32(by == 1)
	if by == 1 {
		av = d
		aw = c
		ax = bz
		ay = e
		az = x
		goto h
	}
	aL = bz
	g = d & 1
	goto P
Q:
	if g != 0 {
		aY = aL
		am = e
		goto g
	}
	j = d & 2
	aM = base.B2i32(d == 0)
	goto R
S:
	if aM != 0 {
		goto m
	}
	if j != 0 {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = dy&31 - 10
	switch aN {
	case 0:
		aY = j
		am = aN
		goto g
	default:
	case 5:
		bR = j
		al = aN
		goto X
	}
m:
	dz = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	bA = dz & 32
	if bA != 0 {
		aQ = j
		aR = bA
		goto n
	}
	aO = 0
	aP = base.B2i32(d == aO)
	dA = base.B2i32(aP == base.B2i32(j == aO))
	if aP == base.B2i32(j == aO) {
		A = dA
		B = aP
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bB = *(*int32)(unsafe.Add(a, _consts[16]))
	dB = base.B2i32(H == bB)
	if H == bB {
		aQ = H
		aR = dB
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, _consts[76]))
	bC = base.B2i32(ae == H)
	if ae == H {
		A = bC
		B = ae
		goto b
	}
	aQ = bC
	aR = ae
n:
	aS = aQ
	I = aR
	goto T
U:
	af = 0
	dD = m.G1
	if dD == 2 {
		goto aP
	}
	z = d
	ag = 3
	bD = af
	bE = af
	bF = af
aQ:
	dN = m.G1
	if dN == 2 {
		goto aR
	}
	aT = af
aS:
	dU = m.G1
	if dU == 0 {
		goto aT
	}
	K = bD
	ah = bE
	ai = bF
aU:
	dW = m.G1
	bH = 0
	if base.B2i32(dW == bH)|base.B2i32(aT == bH) != 0 {
		goto aV
	}
	L = ah
aW:
	dZ = m.G1
	if dZ != 0 {
		goto aX
	}
	aU = base.B2i32(L == 0)
aY:
	d0 = m.G1
	if d0 == 0 {
		goto aZ
	}
	bJ = L
a0:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(aT == 1) != 0 {
		goto a1
	}
	aX = z
a2:
	d6 = m.G1
	if d6 != 0 {
		goto a3
	}
	if aX&-3 != 0 {
		goto a4
	}
	bK = 0
a5:
	bL = bK
a6:
	bM = bL
a7:
	d7 = m.G1
	if d7 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eh = m.G1
	if eh == 1 {
		k = d
		l = c
		n = aS
		o = I
		p = g
		q = 3
		goto a
	}
	O = bQ
	goto V
aP:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 20
	dH = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(J)))
	dJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	z = dI
	ag = dM
	bD = dJ
	bE = dK
	bF = dL
	goto aQ
p:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bP
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(N))) = z
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bO
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 20
	bQ = 0
	goto o
aR:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aT = dT
	goto aS
aT:
	dV = m.G0
	r = dV - 32
	m.G0 = r
	bG = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bG
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 303130
	K = r
	ah = bG
	ai = r + 8
	goto aU
aV:
	m.StepsLeft = b - 1
	dX = Fn10898(m, ah, z, 140, ai)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		bN = ah
		bO = ai
		bP = 0
		goto p
	}
	L = dX
	goto aW
aX:
	aU = ai
	goto aY
aZ:
	if aU != 0 {
		ak = L
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if aV == 0 {
		ak = aV
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if d1&15 != 1 {
		ak = aj
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if d2 != 3725 {
		ak = aj
		goto e
	}
	if z == ag {
		goto a9
	}
	bI = 0
ba:
	bM = bI
	goto a7
e:
	*(*int32)(unsafe.Add(a, uint32(K))) = ag
	bJ = ak
	goto a0
a9:
	bI = 6
	goto ba
a1:
	aW = 1
	m.StepsLeft = b - 1
	d4 = Fn10899(m, z, 140, aW, K)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == aW {
		bN = bJ
		bO = aU
		bP = aW
		goto p
	}
	aX = d4
	goto a2
a3:
	bL = aX
	goto a6
a4:
	bK = 6
	goto a5
a8:
	m.G0 = K + 32
	bQ = bM
	goto o
W:
	if O != 0 {
		bW = O
		s = I
		goto aa
	}
	A = O
	B = I
	goto b
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ek = base.B2i32(bS != 3)
	if bS != 3 {
		A = ek
		B = al
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bU = base.B2i32(bT != 3)
	if bT != 3 {
		A = bU
		B = al
		goto b
	}
	bV = bU
	goto Z
ab:
	if d == 0 {
		goto bb
	}
	if d&2 == 0 {
		S = d
		u = c
		F = d + 4
		T = s
		U = g
		goto c
	}
bb:
	bX = 28510868
	switch d {
	case 0:
		S = d
		u = c
		F = bX
		T = s
		U = g
		goto c
	default:
		a8 = d
		a9 = c
		ba = bX
		bb = s
		aA = g
		goto i
	case 2:
		goto bc
	case 6:
	}
	S = d
	u = c
	F = 28510864
	T = s
	U = g
	goto c
bc:
	S = d
	u = c
	F = 28510860
	T = s
	U = g
	goto c
ac:
	bY = base.B2i32(d == 3)
	if d == 3 {
		a8 = d
		a9 = c
		ba = bY
		bb = am
		aA = g
		goto i
	}
	bZ = bY
	goto ad
ae:
	b0 = 12
	eo = *(*int32)(unsafe.Add(a, uint32(d+b0)))
	b1 = 16
	ep = *(*int32)(unsafe.Add(a, uint32(d+b1)))
	eq = *(*int32)(unsafe.Add(a, uint32(c+b0)))
	er = *(*int32)(unsafe.Add(a, uint32(c+b1)))
	an = er
	ao = eo
	ap = eq
	aq = ep
	goto af
ag:
	m.StepsLeft = b - 1
	et = Fn8689(m, d, ao, aq, ap, an, 47)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		k = d
		l = an
		n = ao
		o = ap
		p = aq
		q = 4
		goto a
	}
	aZ = et
	goto ah
ai:
	m.StepsLeft = b
	return aZ
aj:
	b2 = 0
	ex = m.G1
	if ex == 2 {
		goto bd
	}
	a0 = C
	a1 = D
	a2 = 47
	b3 = b2
be:
	eG = m.G1
	if eG == 2 {
		goto bf
	}
	a3 = b2
bg:
	eN = m.G1
	if eN == 0 {
		goto bh
	}
	as = a0
	at = a1
	t = b3
bi:
	eP = m.G1
	b4 = 0
	if base.B2i32(eP == b4)|base.B2i32(a3 == b4) != 0 {
		goto bj
	}
bk:
	eR = m.G1
	if eR == 0 {
		goto bl
	}
	a4 = as
bm:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(a3 == 1) != 0 {
		goto bn
	}
	b6 = at
bo:
	eX = m.G1
	if eX == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	e7 = m.G1
	if e7 == 1 {
		k = C
		l = D
		n = P
		o = Q
		p = R
		q = 5
		goto a
	}
	a6 = b9
	goto ak
bd:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 16
	eB = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(ar)))
	eD = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	a0 = eC
	a1 = eD
	a2 = eE
	b3 = eF
	goto be
r:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = b8
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(au))) = b7
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = t
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 16
	b9 = 0
	goto q
bf:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	a3 = eM
	goto bg
bh:
	eO = m.G0
	E = eO - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = a0
	as = E + 12
	at = E + 8
	t = E
	goto bi
bj:
	b5 = 1
	m.StepsLeft = b - 1
	Fn7447(m, as, at, b5)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == b5 {
		b7 = as
		b8 = 0
		goto r
	}
	goto bk
bl:
	eS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a4 = eT
	goto bm
bn:
	a5 = 1
	m.StepsLeft = b - 1
	eV = Fn10899(m, a4, a2, a5, t)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == a5 {
		b7 = a4
		b8 = a5
		goto r
	}
	b6 = eV
	goto bo
bp:
	m.G0 = t + 16
	b9 = b6
	goto q
al:
	m.StepsLeft = b
	return a6
am:
	ca = 0
	fa = m.G1
	if fa == 2 {
		goto bq
	}
	cb = ca
br:
	fh = m.G1
	if fh == 2 {
		goto bs
	}
	cc = ca
bt:
	fo = m.G1
	if fo == 0 {
		goto bu
	}
	a7 = cb
bv:
	fq = m.G1
	cd = 0
	if base.B2i32(fq == cd)|base.B2i32(cc == cd) != 0 {
		goto bw
	}
bx:
	fs = m.G1
	if fs == 0 {
		goto by
	}
bz:
	fD = m.G1
	if fD == 1 {
		k = av
		l = aw
		n = ax
		o = ay
		p = az
		q = 6
		goto a
	}
	goto an
bq:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	cb = fg
	goto br
bA:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = ce
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + cf
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = a7
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + cf
	goto bz
bs:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	cc = fn
	goto bt
bu:
	fp = *(*int32)(unsafe.Add(a, _consts[73]))
	a7 = fp
	goto bv
bw:
	ce = 0
	m.StepsLeft = b - 1
	Fn5083(m, a7, 25342533, ce)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto bA
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cg = 28510796
	goto aq
ar:
	ch = ba
	goto as
at:
	fH = *(*int32)(unsafe.Add(a, uint32(F)))
	fI = *(*int32)(unsafe.Add(a, uint32(u+16)))
	fJ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	aB = fH
	bc = fJ
	bd = fI
	goto au
av:
	m.StepsLeft = b - 1
	fL = Fn8685(m, aB, bd, bc)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		k = aB
		l = bc
		n = bd
		o = T
		p = U
		q = 7
		goto a
	}
	ci = fL
	goto aw
ax:
	m.StepsLeft = b
	return ci
}
func Fn8910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ca, cb, cc, cd, ce, c, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, d, p, q, aq, bq, br, U, ar, V int32
	var bs, W, X, Y, Z, aa, ab, cv, cw, cx, cy, cz, cA, cB, r, cC int32
	var cD, bt, cE, as, u, ac, cF, bu, aJ, cG, bv, bw, cH, cI, cJ, cK int32
	var cL, bx, cM, cN, at, by, cO, cP, cQ, cR, cS, cT, cU, bz, cV, cW int32
	var aK, cX, bA, cY, cZ, bB, c0, c1, c2, c3, c4, c5, c6, bC, c7, c8 int32
	var c9, bD, da, g, db, ad, dc, aL, aM, au, h, i, dd, s, v, w int32
	var x, y, z, j, bE, bF, av, ae, de, bG, aw, af, df, dg, ax, t int32
	var dh, ay, di, A, dj, aN, dk, az, dl, dm, aO, bH, dn, bI, do, aA int32
	var aP, aB, aC, dp, dq, dr, ds, dt, du, aQ, dv, dw, dx, aD, aR, aE int32
	var dy, dz, dA, dB, dC, dD, dE, aS, dF, bJ, dG, dH, aF, dI, bK, dJ int32
	var dK, bL, bM, dL, dM, dN, dO, dP, dQ, aT, dR, dS, dT, bN, bO, dU int32
	var bP, k, l, n, o, dV, dW, dX, dY, aG, bQ, bR, bS, dZ, bT, B int32
	var aU, ag, ah, ai, aj, ak, al, am, an, ao, d0, d1, ap, bU, d2, C int32
	var d3, aH, aV, aW, d4, d5, d6, bV, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, d7, bW, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, d8, d9, aI, ea, eb, ec, bX, bY, bZ, b0, b1 int32
	var b2, bo, b3, b4, b5, b6, b7, b8, b9, ed, ee, bp, ef, eg, eh, D int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, ei int32
	var ej, ek, el, em, en, e, eo, ep, eq int32
	_ = dW
	f = 0
	ca = m.G1
	if ca == 2 {
		goto g
	}
	d = l0
	p = l1
	q = l2
	aq = l3
	bq = f
	br = f
	U = f
	ar = f
	V = f
	bs = f
	W = f
	X = f
	Y = f
	Z = f
	aa = f
	ab = f
h:
	cv = m.G1
	if cv == 2 {
		goto i
	}
	r = f
j:
	cC = m.G1
	if cC == 0 {
		goto k
	}
	as = bq
	u = br
	ac = bs
l:
	cF = m.G1
	if as != 0 {
		goto m
	}
	bu = 1
n:
	aJ = 0
	cG = m.G1
	if base.B2i32(cG == aJ)|base.B2i32(r == aJ) != 0 {
		goto o
	}
	bv = aJ
p:
	if bv != 0 {
		goto q
	}
	g = aq
r:
	db = m.G1
	if db != 0 {
		goto s
	}
	ad = base.B2i32(q == 0)
t:
	dc = m.G1
	if dc == 0 {
		goto u
	}
	au = q
	h = u
	i = ar
v:
	dd = m.G1
	if dd == 0 {
		goto w
	}
	s = W
	v = X
	w = Y
	x = Z
	y = aa
	z = ab
x:
	j = p
	bE = au
	bF = ad
	av = U
	ae = V
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto z
	}
	aw = bE
	af = bF
A:
	df = m.G1
	if df == 0 {
		goto B
	}
	aA = aw
	aP = af
	aB = av
	aC = ae
C:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(r == 1) != 0 {
		goto D
	}
	bP = aA
E:
	k = bP
	l = aP
	n = aB
	o = aC
b:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(r == 2) != 0 {
		goto F
	}
G:
	dY = m.G1
	if dY == 0 {
		goto H
	}
	bR = j
	bS = k
I:
	dZ = m.G1
	if dZ != 0 {
		goto J
	}
	bT = h
K:
	B = bT
	aU = bS
	ag = l
	ah = n
	ai = o
	aj = s
	ak = v
	al = w
	am = x
	an = y
	ao = z
L:
	d0 = m.G1
	if d0 == 0 {
		goto M
	}
	aH = d
	aV = B
	aW = aU
N:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(r == 3) != 0 {
		goto O
	}
	bV = aH
P:
	aX = bV
	aY = aV
	aZ = aW
	a0 = ag
	a1 = h
	a2 = ah
	a3 = i
	a4 = ai
	a5 = aj
	a6 = ak
	a7 = al
	a8 = am
	a9 = an
	ba = ao
c:
	d7 = m.G1
	if d7 == 0 {
		goto Q
	}
	bW = aX
	bb = aY
	bc = aZ
	bd = a0
	be = a1
	bf = a2
	bg = a3
	bh = a4
	bi = a5
	bj = a6
	bk = a7
	bl = a8
	bm = a9
	bn = ba
R:
	d8 = m.G1
	if d8 == 0 {
		goto S
	}
	aI = bW
T:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(r == 4) != 0 {
		goto U
	}
V:
	ec = m.G1
	if ec == 0 {
		goto W
	}
	bX = aI
	bY = bb
	bZ = bc
	b0 = bd
	b1 = be
	b2 = bf
	bo = bg
	b3 = bh
	b4 = bi
	b5 = bj
	b6 = bk
	b7 = bl
	b8 = bm
	b9 = bn
X:
	ed = m.G1
	if ed == 0 {
		goto Y
	}
	bp = bX
Z:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(r == 5) != 0 {
		goto aa
	}
ab:
	eh = m.G1
	if eh == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + -64
	ce = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	co = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = cf
	p = cu
	q = cg
	aq = ch
	bq = ci
	br = cj
	U = ck
	ar = cl
	V = cm
	bs = cn
	W = co
	X = cp
	Y = cq
	Z = cr
	aa = cs
	ab = ct
	goto h
a:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = T
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = S
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - -64
	m.StepsLeft = b
	return 0
i:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	r = cB
	goto j
k:
	cD = m.G0
	bt = cD - 16
	m.G0 = bt
	cE = *(*int32)(unsafe.Add(a, uint32(d+28)))
	as = base.B2i32(aq != 2)
	u = cE
	ac = bt
	goto l
m:
	bu = cF
	goto n
o:
	bv = bu
	goto p
q:
	bw = 0
	cH = m.G1
	if cH == 2 {
		goto ad
	}
	at = q
	by = bw
ae:
	cO = m.G1
	if cO == 2 {
		goto af
	}
	bz = bw
ag:
	cV = m.G1
	if cV == 0 {
		goto ah
	}
	aK = by
ai:
	cX = m.G1
	bA = 0
	if base.B2i32(cX == bA)|base.B2i32(bz == bA) != 0 {
		goto aj
	}
	bB = at
ak:
	c0 = m.G1
	if c0 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	da = m.G1
	if da == 1 {
		D = d
		E = p
		F = q
		G = aq
		H = as
		I = u
		J = U
		K = ar
		L = V
		N = W
		O = X
		P = Y
		Q = Z
		R = aa
		S = ab
		T = 0
		goto a
	}
	g = bD
	goto r
ad:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(bx)))
	cN = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	at = cM
	by = cN
	goto ae
am:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = at
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aK
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	bD = 0
	goto d
af:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	bz = cU
	goto ag
ah:
	cW = *(*int32)(unsafe.Add(a, _consts[47]))
	aK = cW
	goto ai
aj:
	m.StepsLeft = b - 1
	cY = Fn4011(m, aK, at)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto am
	}
	bB = cY
	goto ak
al:
	bD = bB
	goto d
s:
	ad = as
	goto t
u:
	if ad != 0 {
		aX = d
		aY = p
		aZ = q
		a0 = ad
		a1 = u
		a2 = U
		a3 = ar
		a4 = V
		a5 = W
		a6 = X
		a7 = Y
		a8 = Z
		a9 = aa
		ba = ab
		goto c
	}
	aL = p + q
	if u < aL {
		goto an
	}
	aM = aL
ao:
	au = base.B2i32(aM <= p)
	h = aM
	i = aL
	goto v
an:
	aM = u
	goto ao
w:
	if au != 0 {
		B = p
		aU = au
		ag = ad
		ah = U
		ai = V
		aj = W
		ak = X
		al = Y
		am = Z
		an = aa
		ao = ab
		goto L
	}
	s = d + 36
	v = d + 16
	w = d + 28
	x = d + 12
	y = d + 44
	z = d + 48
	goto x
z:
	bG = 2
	aw = bG
	af = base.B2i32(d == bG)
	goto A
B:
	if af != 0 {
		k = aw
		l = af
		n = av
		o = ae
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if dg == 0 {
		bW = d
		bb = j
		bc = aw
		bd = af
		be = h
		bf = av
		bg = i
		bh = ae
		bi = s
		bj = v
		bk = w
		bl = x
		bm = y
		bn = z
		goto R
	}
	ax = 2
	t = *(*int32)(unsafe.Add(a, uint32(w)))
	dh = base.B2i32(t <= j)
	if t <= j {
		k = ax
		l = dh
		n = t
		o = ae
		goto b
	}
	if j < 0 {
		goto ap
	}
	A = j
aq:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dj&32 == 0 {
		goto ar
	}
	dk = *(*int32)(unsafe.Add(a, uint32(y)))
	az = *(*int32)(unsafe.Add(a, uint32(dk+A<<2)))
	dl = base.B2i32(az == -1)
	if az == -1 {
		k = ax
		l = A
		n = dl
		o = az
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(z)))
	aO = az
	bH = dm
as:
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	bI = A << 2
	do = *(*int32)(unsafe.Add(a, uint32(bI+bH)))
	aA = do - aO
	aP = bI
	aB = dn
	aC = aO
	goto C
ap:
	ay = j + t
	di = base.B2i32(ay <= 0)
	if ay <= 0 {
		k = ax
		l = ay
		n = t
		o = di
		goto b
	}
	A = ay
	goto aq
ar:
	aN = *(*int32)(unsafe.Add(a, uint32(s+A<<2)))
	if aN == -1 {
		k = ax
		l = A
		n = t
		o = aN
		goto b
	}
	aO = aN
	bH = s + t<<2
	goto as
D:
	dq = m.G1
	if dq == 2 {
		goto at
	}
	aD = aB
	aR = aC
	aE = aA
au:
	dy = m.G1
	if dy == 2 {
		goto av
	}
	aS = 0
aw:
	dF = m.G1
	bJ = 0
	if base.B2i32(dF == bJ)|base.B2i32(aS == bJ) != 0 {
		goto ax
	}
	aF = aE
ay:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(aS == 1) != 0 {
		goto az
	}
aA:
	dK = m.G1
	if dK == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bO = 1
	dU = m.G1
	if dU == bO {
		D = d
		E = j
		F = aA
		G = g
		H = aP
		I = h
		J = aB
		K = i
		L = aC
		N = s
		O = v
		P = w
		Q = x
		R = y
		S = z
		T = bO
		goto a
	}
	bP = bN
	goto E
at:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 12
	du = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dw = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aD = dv
	aR = dw
	aE = dx
	goto au
f:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bM
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aD
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bL
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 12
	bN = 0
	goto e
av:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aS = dE
	goto aw
ax:
	m.StepsLeft = b - 1
	dG = Fn9656(m, aD, aR, aE)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		bL = aE
		bM = 0
		goto f
	}
	aF = dG
	goto ay
az:
	m.StepsLeft = b - 1
	Fn9636(m, aF, aD)
	a = m.M
	b = m.StepsLeft
	bK = 1
	dJ = m.G1
	if dJ == bK {
		bL = aF
		bM = bK
		goto f
	}
	goto aA
aB:
	bN = aF
	goto e
F:
	m.StepsLeft = b - 1
	dW = Fn4031(m, g, k)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		D = d
		E = j
		F = k
		G = g
		H = l
		I = h
		J = n
		K = i
		L = o
		N = s
		O = v
		P = w
		Q = x
		R = y
		S = z
		T = 2
		goto a
	}
	goto G
H:
	aG = j + 1
	bQ = base.B2i32(h != aG)
	if h != aG {
		j = aG
		bE = bQ
		bF = l
		av = n
		ae = o
		goto y
	}
	bR = aG
	bS = bQ
	goto I
J:
	bT = bR
	goto K
M:
	d1 = base.B2i32(i <= B)
	if i <= B {
		aX = d1
		aY = B
		aZ = aU
		a0 = ag
		a1 = h
		a2 = ah
		a3 = i
		a4 = ai
		a5 = aj
		a6 = ak
		a7 = al
		a8 = am
		a9 = an
		ba = ao
		goto c
	}
	ap = i - B
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if bU&8192 != 0 {
		goto aC
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	C = d2
aD:
	d3 = base.B2i32(C^2147483647 < ap)
	if C^2147483647 < ap {
		bX = d3
		bY = ap
		bZ = C
		b0 = ag
		b1 = h
		b2 = ah
		bo = i
		b3 = ai
		b4 = aj
		b5 = ak
		b6 = al
		b7 = am
		b8 = an
		b9 = ao
		goto X
	}
	aH = ap + C
	aV = ap
	aW = C
	goto N
aC:
	C = int32(uint32(bU)>>15) & 127
	goto aD
O:
	m.StepsLeft = b - 1
	d5 = Fn4051(m, g, aH)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		D = aH
		E = aV
		F = aW
		G = g
		H = ag
		I = h
		J = ah
		K = i
		L = ai
		N = aj
		O = ak
		P = al
		Q = am
		R = an
		S = ao
		T = 3
		goto a
	}
	bV = d5
	goto P
Q:
	m.G0 = ac + 16
	m.StepsLeft = b
	return g
S:
	d9 = *(*int32)(unsafe.Add(a, _consts[46]))
	aI = d9
	goto T
U:
	m.StepsLeft = b - 1
	Fn5083(m, aI, 25300714, 0)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		D = aI
		E = bb
		F = bc
		G = g
		H = bd
		I = be
		J = bf
		K = bg
		L = bh
		N = bi
		O = bj
		P = bk
		Q = bl
		R = bm
		S = bn
		T = 4
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(ac))) = bo - 1
	ee = *(*int32)(unsafe.Add(a, _consts[77]))
	bp = ee
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5083(m, bp, 25253042, ac)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		D = bp
		E = bY
		F = bZ
		G = g
		H = b0
		I = b1
		J = b2
		K = bo
		L = b3
		N = b4
		O = b5
		P = b6
		Q = b7
		R = b8
		S = b9
		T = 5
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8931(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, ch, ci, cj, ck, cl, r, cm, cn, co, cp, cq, cr, cs, ct, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, cu, cv, cw, cx, cy, cz, cA, a8, cB int32
	var a9, ba, bb, bc, i, b, bd, be, bf, f, j, s, d, cC, cD, t int32
	var u, g, cE, D, bg, am, cF, cG, z, cH, bh, cI, cJ, E, cK, an int32
	var ao, cL, bi, bj, bk, F, bl, ap, cM, cN, A, cO, cP, bm, cQ, G int32
	var cR, aq, ar, cS, e, bn, bo, cT, K, L, cU, cV, cW, bp, bq, X int32
	var br, cX, bs, bt, bu, as, bv, cY, Y, Z, H, B, C, cZ, bw, c0 int32
	var c1, c2, c3, c4, N, c5, c6, c7, c8, c9, at, au, av, O, bx, da int32
	var db, dc, dd, de, df, dg, by, dh, di, aw, dj, P, v, dk, ax, ay int32
	var dl, bz, dm, dn, bA, do, aa, bB, bC, dp, bD, Q, dq, dr, ds, dt int32
	var du, dv, dw, R, dx, dy, dz, bE, dA, I, dB, bF, dC, dD, dE, bG int32
	var bH, bI, bJ, J, bK, bL, S, T, U, dF, V, dG, bM, bN, ab, az int32
	var aA, aB, aC, aD, dH, bO, dI, bP, bQ, bR, w, ac, aE, W, aF, ad int32
	var dJ, aG, ae, aH, bS, bT, bU, dK, dL, aI, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, af, ag, ah, ai, aj, ak, al, dM, b7, k int32
	var l, n, h, o, p, q, dN, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var dO, b8, b9, ca, aS, cb, cc, cd, ce, cf, cg, dP, dQ, aT, aU, aV int32
	var aW, aX, aY, aZ, dR, dS, dT, dU, dV, dW, x, dX, dY, dZ int32
	y = 0
	ch = m.G1
	if ch == 2 {
		goto j
	}
	a0 = l0
	a1 = l1
	a2 = y
	a3 = y
	a4 = y
	a5 = y
	a6 = y
	a7 = y
k:
	cu = m.G1
	if cu == 2 {
		goto l
	}
	a8 = y
m:
	cB = m.G1
	if cB == 0 {
		goto n
	}
	bb = a2
	bc = a6
o:
	i = a0
	b = a1
	bd = bb
	be = a3
	bf = a4
	f = a5
	j = bc
	s = a8
	d = a7
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cC = m.G1
	if cC == 0 {
		goto q
	}
	t = bd
	u = be
	g = bf
r:
	cE = m.G1
	if cE == 0 {
		goto s
	}
t:
	D = i
	bg = t
	am = u
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cF = m.G1
	if cF == 0 {
		goto v
	}
	z = bg
w:
	cH = m.G1
	bh = 0
	if base.B2i32(cH == bh)|base.B2i32(s == bh) != 0 {
		goto x
	}
	E = am
y:
	cK = m.G1
	if cK == 0 {
		goto z
	}
	ao = D
A:
	cL = m.G1
	if cL == 0 {
		af = ao
		ag = b
		ah = z
		ai = E
		aj = g
		ak = f
		al = d
		goto c
	}
	bi = ao
	bj = z
	bk = E
B:
	F = bi
	bl = bj
	ap = bk
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cM = m.G1
	if cM == 0 {
		goto D
	}
	A = bl
E:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(s == 1) != 0 {
		goto F
	}
	G = ap
G:
	cR = m.G1
	if cR == 0 {
		goto H
	}
	ar = F
I:
	cS = m.G1
	if cS == 0 {
		af = ar
		ag = b
		ah = A
		ai = G
		aj = g
		ak = f
		al = d
		goto c
	}
	e = ar
	bn = A
	bo = G
J:
	cT = m.G1
	if cT == 0 {
		goto K
	}
	Y = bn
	Z = bo
	H = g
	B = f
	C = d
L:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(s == 2) != 0 {
		goto M
	}
	I = Y
N:
	dB = m.G1
	if dB == 0 {
		goto O
	}
	J = e
	bK = I
	bL = Z
	S = H
	T = B
	U = C
P:
	dF = m.G1
	if dF == 0 {
		goto Q
	}
	ab = J
	az = bK
	aA = bL
	aB = S
	aC = T
	aD = U
e:
	dH = m.G1
	if dH == 0 {
		goto R
	}
	bQ = az
	bR = aA
S:
	w = ab
	ac = bQ
	aE = bR
	W = aB
	aF = aC
	ad = aD
f:
	dJ = m.G1
	if dJ == 0 {
		goto T
	}
	b1 = w
	b2 = b
	b3 = ac
	b4 = aE
	b5 = W
	b6 = aF
U:
	af = b1
	ag = b2
	ah = b3
	ai = b4
	aj = b5
	ak = b6
	al = ad
c:
	dM = m.G1
	if dM != 0 {
		goto V
	}
	b7 = 0
W:
	k = af
	l = ag
	n = ah
	h = b7
	o = aj
	p = ak
	q = al
a:
	dN = m.G1
	if dN == 0 {
		goto X
	}
	aJ = k
	aK = l
	aL = n
	aM = h
	aN = o
	aO = p
	aP = j
	aQ = s
	aR = q
g:
	dO = m.G1
	if dO != 0 {
		goto Y
	}
	b8 = 8
Z:
	b9 = aJ
	ca = aK
	aS = b8
	cb = aM
	cc = aN
	cd = aO
	ce = aP
	cf = aQ
	cg = aR
aa:
	dP = m.G1
	if dP == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 32
	cl = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	cn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	co = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a0 = cm
	a1 = ct
	a2 = cn
	a3 = co
	a4 = cp
	a5 = cq
	a6 = cr
	a7 = cs
	goto k
d:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = aZ
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = aY
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 32
	m.StepsLeft = c
	return 0
l:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	a8 = cA
	goto m
n:
	a9 = m.G0
	ba = a9 - 16
	m.G0 = ba
	bb = a9
	bc = ba
	goto o
q:
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	t = 24
	u = 0
	g = cD - 5
	goto r
s:
	switch g {
	case 0:
		aJ = i
		aK = b
		aL = t
		aM = u
		aN = g
		aO = f
		aP = j
		aQ = s
		aR = d
		goto g
	case 1:
		b9 = i
		ca = b
		aS = t
		cb = u
		cc = g
		cd = f
		ce = j
		cf = s
		cg = d
		goto aa
	case 2:
		J = i
		bK = t
		bL = u
		S = g
		T = f
		U = d
		goto P
	case 3:
	case 4:
		bi = i
		bj = t
		bk = u
		goto B
	case 5:
		e = i
		bn = t
		bo = u
		goto J
	default:
		k = i
		l = b
		n = t
		h = u
		o = g
		p = f
		q = d
		goto a
	}
	goto t
v:
	cG = *(*int32)(unsafe.Add(a, uint32(D+4)))
	z = cG
	goto w
x:
	m.StepsLeft = c - 1
	cI = Fn8931(m, z, b)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		aT = D
		aU = z
		aV = am
		aW = g
		aX = f
		aY = d
		aZ = 0
		goto d
	}
	E = cI
	goto y
z:
	if E != 0 {
		k = D
		l = b
		n = z
		h = E
		o = g
		p = f
		q = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if an != 0 {
		D = an
		bg = z
		am = E
		goto u
	}
	ao = an
	goto A
D:
	cN = *(*int32)(unsafe.Add(a, uint32(F+4)))
	A = cN
	goto E
F:
	m.StepsLeft = c - 1
	cP = Fn8931(m, A, b)
	a = m.M
	c = m.StepsLeft
	bm = 1
	cQ = m.G1
	if cQ == bm {
		aT = F
		aU = A
		aV = ap
		aW = g
		aX = f
		aY = d
		aZ = bm
		goto d
	}
	G = cP
	goto G
H:
	if G != 0 {
		k = F
		l = b
		n = A
		h = G
		o = g
		p = f
		q = d
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if aq != 0 {
		F = aq
		bl = A
		ap = G
		goto C
	}
	ar = aq
	goto I
K:
	K = *(*int32)(unsafe.Add(a, uint32(b+104)))
	L = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if L != 0 {
		goto ac
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e+12)))
	as = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bv = base.B2i32(bu != as)
	if bv == 0 {
		goto ad
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b+48)))
	Y = bu
	Z = as
	H = K
	B = cY
	C = j + 12
	goto L
ac:
	cU = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	if cU <= 0 {
		X = f
		goto h
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b+12)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV+8))))
	if cW&128 == 0 {
		X = f
		goto h
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bq = base.B2i32(bp&1 == 0)
	if bp&1 == 0 {
		k = e
		l = b
		n = L
		h = -209
		o = K
		p = bq
		q = d
		goto a
	}
	X = bq
h:
	br = *(*int32)(unsafe.Add(a, uint32(b+60)))
	cX = base.B2i32(L <= br)
	if L <= br {
		w = e
		ac = L
		aE = cX
		W = K
		aF = X
		ad = d
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bt = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = bt
	*(*int32)(unsafe.Add(a, uint32(b+40))) = bs
	k = bt
	l = b
	n = bs
	h = -218
	o = K
	p = X
	q = d
	goto a
ad:
	w = e
	ac = 0
	aE = as
	W = K
	aF = bv
	ad = d
	goto f
M:
	bw = 0
	c0 = m.G1
	if c0 == 2 {
		goto ae
	}
	at = B
	au = Y
	av = Z
	O = C
	bx = bw
af:
	da = m.G1
	if da == 2 {
		goto ag
	}
	by = bw
ah:
	dh = m.G1
	if dh == 0 {
		goto ai
	}
	P = at
	v = bx
aj:
	dk = m.G1
	if dk == 0 {
		goto ak
	}
	ax = au
	ay = av
al:
	dl = m.G1
	bz = 0
	if base.B2i32(dl == bz)|base.B2i32(by == bz) != 0 {
		goto am
	}
	bA = P
an:
	do = m.G1
	if do == 0 {
		goto ao
	}
	bD = bA
ap:
	Q = bD
b:
	dq = m.G1
	if dq == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dA = m.G1
	if dA == 1 {
		aT = e
		aU = Y
		aV = Z
		aW = H
		aX = B
		aY = C
		aZ = 2
		goto d
	}
	I = bE
	goto N
ae:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 20
	c4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(N)))
	c6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	at = c5
	au = c6
	av = c7
	O = c8
	bx = c9
	goto af
ar:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(R))) = P
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = v
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 20
	bE = 0
	goto i
ag:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	by = dg
	goto ah
ai:
	di = m.G0
	aw = di - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(at+68)))
	P = dj
	v = aw
	goto aj
ak:
	if P != 0 {
		*(*int32)(unsafe.Add(a, uint32(v)+12)) = av
		*(*int32)(unsafe.Add(a, uint32(v)+8)) = au
		ax = v + 8
		ay = v + 4
		goto al
	}
	Q = -217
	goto b
am:
	m.StepsLeft = c - 1
	dm = Fn9448(m, P, ax, ay)
	a = m.M
	c = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		goto ar
	}
	bA = dm
	goto an
ao:
	aa = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aa == 0 {
		goto as
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	switch bB {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	*(*int32)(unsafe.Add(a, uint32(O))) = dp
	bD = bB
	goto ap
as:
	Q = -217
	goto b
au:
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 16
	Q = 1
	goto b
at:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	Q = bC
	goto b
aq:
	m.G0 = v + 16
	bE = Q
	goto i
O:
	bF = base.B2i32(0 < I)
	if 0 < I {
		goto av
	}
	bH = -217
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bJ = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b+40))) = bI
	k = bJ
	l = b
	n = bI
	h = bH
	o = H
	p = B
	q = C
	goto a
av:
	dC = base.B2i32(I == 1)
	if I == 1 {
		ab = e
		az = dC
		aA = bF
		aB = H
		aC = B
		aD = C
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD+9))))
	bG = dE & 4
	if bG != 0 {
		ab = e
		az = bG
		aA = bF
		aB = H
		aC = B
		aD = C
		goto e
	}
	bH = -220
	goto aw
Q:
	V = *(*int32)(unsafe.Add(a, uint32(J+4)))
	dG = base.B2i32(base.I32_popcnt(V) != 1)
	if base.I32_popcnt(V) != 1 {
		af = J
		ag = b
		ah = V
		ai = dG
		aj = S
		ak = T
		al = U
		goto c
	}
	bM = 0
	bN = base.B2i32(uint32(base.I32_ctz(V)-10) < 4)
	if uint32(base.I32_ctz(V)-10) < 4 {
		aJ = J
		aK = b
		aL = bN
		aM = bM
		aN = S
		aO = T
		aP = j
		aQ = s
		aR = U
		goto g
	}
	k = J
	l = b
	n = bN
	h = bM
	o = S
	p = T
	q = U
	goto a
R:
	bO = ab + 8
	dI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	bQ = bP
	bR = bO
	goto S
T:
	aG = b + 72
	if W != 0 {
		goto ax
	}
	ae = aG
ay:
	aH = *(*int32)(unsafe.Add(a, uint32(ae+ac<<2)))
	*(*int32)(unsafe.Add(a, uint32(w+20))) = aH
	if aH == 0 {
		goto az
	}
	bU = aH + 4
	dK = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dK | 256
	dL = *(*int32)(unsafe.Add(a, uint32(b+52)))
	*(*int32)(unsafe.Add(a, uint32(w+24))) = dL
	aI = b + 20
	bV = *(*int32)(unsafe.Add(a, uint32(aI)))
	bW = 1
	bX = *(*int32)(unsafe.Add(a, uint32(w+8)))
	bY = bW << (uint(bX) % 32)
	if 32 <= bX {
		goto aA
	}
	bZ = bY
aB:
	b0 = bV | bZ
	*(*int32)(unsafe.Add(a, uint32(aI))) = b0
	b1 = b0
	b2 = bV
	b3 = aI
	b4 = bY
	b5 = ae
	b6 = aG
	goto U
ax:
	ae = W
	goto ay
az:
	bS = *(*int32)(unsafe.Add(a, uint32(w+12)))
	bT = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = bT
	*(*int32)(unsafe.Add(a, uint32(b+40))) = bS
	k = bT
	l = b
	n = bS
	h = -217
	o = ae
	p = aG
	q = ad
	goto a
aA:
	bZ = bW
	goto aB
V:
	b7 = ai
	goto W
X:
	m.G0 = j + 16
	m.StepsLeft = c
	return h
Y:
	b8 = aL
	goto Z
ab:
	dQ = *(*int32)(unsafe.Add(a, uint32(b9+aS)))
	i = dQ
	b = ca
	bd = aS
	be = cb
	bf = cc
	f = cd
	j = ce
	s = cf
	d = cg
	goto p
}
func Fn9105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bX, bY, bZ, b0, b1, f, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, q, g, t, h, i, k, J, e, aU, aV, aW, cd, ce, cf int32
	var cg, ch, ci, cj, u, ck, cl, aX, aY, aZ, cm, cn, o, ab, co, cp int32
	var ac, ad, a0, cq, a1, a2, a3, ae, af, cr, ag, a4, K, d, c, w int32
	var x, cs, L, ct, a5, a6, cu, cv, cw, cx, cy, ah, cz, cA, cB, ai int32
	var y, a7, cC, cD, cE, cF, cG, cH, cI, a8, cJ, cK, aj, ak, cL, a9 int32
	var cM, cN, ba, cO, cP, cQ, cR, cS, cT, cU, al, cV, cW, cX, bb, cY int32
	var bc, cZ, N, c0, bd, be, bf, bg, c1, O, P, am, an, c2, bh, c3 int32
	var c4, c5, c6, c7, ao, c8, c9, da, ap, z, bi, db, dc, dd, de, df int32
	var dg, dh, bj, di, dj, aq, ar, dk, bk, dl, dm, bl, dn, do, dp, dq int32
	var dr, ds, dt, as, du, dv, dw, bm, bn, dx, bo, bp, Q, R, dy, S int32
	var dz, bq, dA, dB, dC, dD, dE, at, dF, dG, dH, au, A, br, dI, dJ int32
	var dK, dL, dM, dN, dO, bs, dP, dQ, av, aw, dR, bt, dS, dT, bu, dU int32
	var dV, dW, dX, dY, dZ, d0, ax, d1, d2, d3, bv, d4, ay, d5, v, l int32
	var n, r, d6, bw, T, bx, by, bz, U, az, d7, bA, d8, d9, ea, eb int32
	var ec, aA, ed, ee, ef, aB, V, bB, eg, eh, ei, ej, ek, el, em, bC int32
	var en, eo, aC, aD, ep, bD, eq, er, es, et, eu, ev, ew, ex, ey, aE int32
	var ez, eA, eB, eC, eD, bE, bF, bG, bH, aF, eE, bI, eF, bJ, aG, aH int32
	var bK, eG, s, eH, eI, p, aI, eJ, eK, aJ, aK, bL, eL, bM, bN, bO int32
	var aL, aM, eM, aN, bP, W, bQ, aO, X, eN, bR, eO, eP, eQ, eR, eS int32
	var aP, eT, eU, eV, aQ, Y, bS, eW, eX, eY, eZ, e0, e1, e2, bT, e3 int32
	var e4, aR, aS, e5, bU, e6, e7, e8, e9, fa, fb, fc, fd, fe, aT, ff int32
	var fg, fh, fi, fj, bV, fk, fl, B, C, D, E, F, G, H, fm, fn int32
	var fo, fp, fq, fr, j, fs, ft, fu int32
	var Z, bW, aa int64
	_, _, _, _ = cm, eq, eH, e6
	I = 0
	bX = m.G1
	if bX == 2 {
		goto k
	}
	q = l0
	g = l1
	t = l2
	h = l3
	i = l4
	k = l5
	J = l6
	e = l7
	aU = I
	aV = I
	aW = I
l:
	cd = m.G1
	if cd == 2 {
		goto m
	}
	u = I
n:
	ck = m.G1
	if ck == 0 {
		goto o
	}
	d = J
	c = aU
	w = aV
	x = aW
p:
	cs = m.G1
	if cs == 0 {
		goto q
	}
	L = q
r:
	ct = m.G1
	a5 = 0
	if base.B2i32(ct == a5)|base.B2i32(u == a5) != 0 {
		goto s
	}
	bc = L
t:
	cZ = m.G1
	if cZ != 0 {
		goto u
	}
	N = base.B2i32(h == 0)
v:
	c0 = m.G1
	if c0 == 0 {
		goto w
	}
	P = N
	am = g
	an = k
x:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(u == 1) != 0 {
		goto y
	}
	bo = P
z:
	bp = bo
	Q = am
	R = an
A:
	dy = m.G1
	if dy == 0 {
		goto B
	}
	S = bp
C:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(u == 2) != 0 {
		goto D
	}
	ay = S
E:
	d5 = m.G1
	if d5 == 0 {
		bE = ay
		bF = Q
		bG = h
		bH = R
		aF = d
		goto F
	}
	v = ay
	l = Q
	n = R
	r = d
b:
	d6 = m.G1
	if d6 == 0 {
		goto G
	}
	U = v
	az = h
H:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(u == 3) != 0 {
		goto I
	}
J:
	eD = m.G1
	if eD|n == 0 {
		goto c
	}
	bE = U
	bF = l
	bG = az
	bH = n
	aF = r
F:
	eE = m.G1
	if eE == 0 {
		goto K
	}
	bJ = bH
	aG = e
L:
	aH = bJ
	bK = aF
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = m.G1
	if eG == 0 {
		goto N
	}
	aO = aH
	X = bK
O:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(u == 4) != 0 {
		goto P
	}
Q:
	fj = m.G1
	if fj == 0 {
		goto R
	}
c:
	fl = m.G1
	if fl == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
k:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 44
	b1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+40))
	q = b2
	g = b3
	t = b4
	h = b5
	i = b6
	k = b7
	J = b8
	e = b9
	aU = ca
	aV = cc
	aW = cb
	goto l
a:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = H
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = w
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 44
	m.StepsLeft = b
	return
m:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	u = cj
	goto n
o:
	cl = m.G0
	aX = cl - 112
	m.G0 = aX
	if J != 0 {
		goto U
	}
	aY = 27865893
V:
	if J != 0 {
		goto W
	}
	aZ = 27865893
X:
	cm = 25404826
	cn = m.G0
	o = cn - 32
	m.G0 = o
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if ab != 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	cp = Fn12734(m, i, base.I32_extend8_s(ab))
	a = m.M
	b = m.StepsLeft
	K = cp
d:
	m.G0 = o + 32
	d = K - i
	c = aX
	w = aZ
	x = aY
	goto p
U:
	aY = 27865888
	goto V
W:
	aZ = 27865883
	goto X
aa:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(o))) = Z
	ac = 25404827
	ad = ab
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = o + int32(uint32(ad)>>3)&28
	cq = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = int32(int64(cq) | int64(a1<<(uint(ad)%32)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if a2 != 0 {
		ac = ac + a1
		ad = a2
		goto ab
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a3 == 0 {
		K = i
		goto d
	}
	ae = i
	af = a3
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(o+int32(uint32(af)>>3)&28)))
	if int32(uint32(cr)>>(uint(af)%32))&1 != 0 {
		K = ae
		goto d
	}
	ag = ae + 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a4 != 0 {
		ae = ag
		af = a4
		goto ac
	}
	K = ag
	goto d
Y:
	co = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if co != 0 {
		goto aa
	}
	goto Z
q:
	if k != 0 {
		goto ad
	}
	if d != 0 {
		bW = int64(*(*uint8)(unsafe.Add(a, uint32(i+d-1))))
		v = q
		l = g
		n = k
		r = d - base.B2i32(uint64(bW) < 64)&base.B2i32(int64(1)<<(uint(bW)%64)&864761497199312897 != 0)
		goto b
	}
ad:
	if k == 0 {
		v = q
		l = g
		n = k
		r = d
		goto b
	}
	if uint32(g+1) <= uint32(e) {
		v = q
		l = g
		n = k
		r = d
		goto b
	}
	if g+h+2 < l8 {
		v = q
		l = g
		n = k
		r = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = w
	L = c + 96
	goto r
s:
	a6 = 0
	cu = m.G1
	if cu == 2 {
		goto ae
	}
	ai = 25390791
	y = L
	a7 = a6
af:
	cC = m.G1
	if cC == 2 {
		goto ag
	}
	a8 = a6
ah:
	cJ = m.G1
	if cJ == 0 {
		goto ai
	}
	ak = a7
aj:
	cL = m.G1
	a9 = 0
	if base.B2i32(cL == a9)|base.B2i32(a8 == a9) != 0 {
		goto ak
	}
	ba = y
al:
	cO = m.G1
	if cO == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cY = m.G1
	if cY == 1 {
		B = L
		C = g
		D = h
		E = k
		F = d
		G = e
		H = 0
		goto a
	}
	bc = bb
	goto t
ae:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 12
	cy = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(ah)))
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = cz
	y = cA
	a7 = cB
	goto af
an:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
	bb = 0
	goto f
ag:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	a8 = cI
	goto ah
ai:
	cK = m.G0
	aj = cK - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = y
	ak = aj
	goto aj
ak:
	m.StepsLeft = b - 1
	cM = Fn12460(m, 28479808, ai, y)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto an
	}
	ba = cM
	goto al
am:
	m.G0 = ak + 16
	bb = ba
	goto f
u:
	N = bc
	goto v
w:
	if N != 0 {
		bp = N
		Q = g
		R = k
		goto A
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	be = base.B2i32(bd == 44)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+t))))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = w
	if bd == 44 {
		goto ao
	}
	bg = 1
ap:
	c1 = base.B2i32(bf == 32)
	if bf == 32 {
		goto aq
	}
	O = be
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = O + t
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = h - O
	P = c + 80
	am = c1
	an = O
	goto x
ao:
	bg = 2
	goto ap
aq:
	O = bg
	goto ar
y:
	bh = 0
	c3 = m.G1
	if c3 == 2 {
		goto as
	}
	ap = 25390791
	z = P
	bi = bh
at:
	db = m.G1
	if db == 2 {
		goto au
	}
	bj = bh
av:
	di = m.G1
	if di == 0 {
		goto aw
	}
	ar = bi
ax:
	dk = m.G1
	bk = 0
	if base.B2i32(dk == bk)|base.B2i32(bj == bk) != 0 {
		goto ay
	}
	bl = z
az:
	dn = m.G1
	if dn == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bn = 1
	dx = m.G1
	if dx == bn {
		B = P
		C = am
		D = h
		E = an
		F = d
		G = e
		H = bn
		goto a
	}
	bo = bm
	goto z
as:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 12
	c7 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	da = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ap = c8
	z = c9
	bi = da
	goto at
aB:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	bm = 0
	goto g
au:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	bj = dh
	goto av
aw:
	dj = m.G0
	aq = dj - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = z
	ar = aq
	goto ax
ay:
	m.StepsLeft = b - 1
	dl = Fn12460(m, 28479808, ap, z)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aB
	}
	bl = dl
	goto az
aA:
	m.G0 = ar + 16
	bm = bl
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 25385137
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e + 2
	S = c - -64
	goto C
D:
	bq = 0
	dA = m.G1
	if dA == 2 {
		goto aC
	}
	au = 25390733
	A = S
	br = bq
aD:
	dI = m.G1
	if dI == 2 {
		goto aE
	}
	bs = bq
aF:
	dP = m.G1
	if dP == 0 {
		goto aG
	}
	aw = br
aH:
	dR = m.G1
	bt = 0
	if base.B2i32(dR == bt)|base.B2i32(bs == bt) != 0 {
		goto aI
	}
	bu = A
aJ:
	dU = m.G1
	if dU == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d4 = m.G1
	if d4 == 1 {
		B = S
		C = Q
		D = h
		E = R
		F = d
		G = e
		H = 2
		goto a
	}
	ay = bv
	goto E
aC:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(at)))
	dG = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = dF
	A = dG
	br = dH
	goto aD
aL:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = au
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aw
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 12
	bv = 0
	goto h
aE:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bs = dO
	goto aF
aG:
	dQ = m.G0
	av = dQ - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = A
	aw = av
	goto aH
aI:
	m.StepsLeft = b - 1
	dS = Fn12460(m, 28479808, au, A)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aL
	}
	bu = dS
	goto aJ
aK:
	m.G0 = aw + 16
	bv = bu
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = i
	*(*int32)(unsafe.Add(a, uint32(c+52))) = r
	*(*int32)(unsafe.Add(a, uint32(c+40))) = x
	*(*int32)(unsafe.Add(a, uint32(c+36))) = t
	if n != 0 {
		goto aM
	}
	bw = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	T = base.B2i32(n == 0) | base.B2i32(uint32(l+h) < uint32(e))
	if T != 0 {
		goto aO
	}
	bx = 25385136
aP:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = bx
	if T != 0 {
		goto aQ
	}
	by = e + 3
aR:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = by
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if T != 0 {
		goto aS
	}
	bz = 0
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bz
	U = c + 16
	az = T
	goto H
aM:
	bw = h
	goto aN
aO:
	bx = 27865893
	goto aP
aQ:
	by = 0
	goto aR
aS:
	bz = e - l
	goto aT
I:
	bA = 0
	d8 = m.G1
	if d8 == 2 {
		goto aU
	}
	aB = 25390717
	V = U
	bB = bA
aV:
	eg = m.G1
	if eg == 2 {
		goto aW
	}
	bC = bA
aX:
	en = m.G1
	if en == 0 {
		goto aY
	}
	aD = bB
aZ:
	ep = m.G1
	bD = 0
	if base.B2i32(ep == bD)|base.B2i32(bC == bD) != 0 {
		goto a0
	}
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
		B = U
		C = l
		D = az
		E = n
		F = r
		G = e
		H = 3
		goto a
	}
	goto J
aU:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(aA)))
	ee = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aB = ed
	V = ee
	bB = ef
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
	aE = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	goto i
aW:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	bC = em
	goto aX
aY:
	eo = m.G0
	aC = eo - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = V
	aD = aC
	goto aZ
a0:
	m.StepsLeft = b - 1
	eq = Fn12460(m, 28479808, aB, V)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		goto a3
	}
	goto a1
a2:
	m.G0 = aD + 16
	goto i
K:
	bI = i + aF
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if eF == 0 {
		goto c
	}
	bJ = bI
	aG = e + 2
	goto L
N:
	s = aH + 1
	eH = 25404826
	eI = m.G0
	p = eI - 32
	m.G0 = p
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if aI != 0 {
		goto a4
	}
a5:
	m.StepsLeft = b - 1
	eK = Fn12734(m, s, base.I32_extend8_s(aI))
	a = m.M
	b = m.StepsLeft
	W = eK
e:
	m.G0 = p + 32
	bQ = W - s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25385137
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	aO = s
	X = bQ
	goto O
a6:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(p))) = aa
	aJ = 25404827
	aK = aI
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = p + int32(uint32(aK)>>3)&28
	eL = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = int32(int64(eL) | int64(bM<<(uint(aK)%32)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bN != 0 {
		aJ = aJ + bM
		aK = bN
		goto a7
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bO == 0 {
		W = s
		goto e
	}
	aL = s
	aM = bO
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(p+int32(uint32(aM)>>3)&28)))
	if int32(uint32(eM)>>(uint(aM)%32))&1 != 0 {
		W = aL
		goto e
	}
	aN = aL + 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bP != 0 {
		aL = aN
		aM = bP
		goto a8
	}
	W = aN
	goto e
a4:
	eJ = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if eJ != 0 {
		goto a6
	}
	goto a5
P:
	bR = 0
	eO = m.G1
	if eO == 2 {
		goto a9
	}
	aQ = 25390733
	Y = c
	bS = bR
ba:
	eW = m.G1
	if eW == 2 {
		goto bb
	}
	bT = bR
bc:
	e3 = m.G1
	if e3 == 0 {
		goto bd
	}
	aS = bS
be:
	e5 = m.G1
	bU = 0
	if base.B2i32(e5 == bU)|base.B2i32(bT == bU) != 0 {
		goto bf
	}
bg:
	e8 = m.G1
	if e8 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fi = m.G1
	if fi == 1 {
		B = bE
		C = bF
		D = bG
		E = aO
		F = X
		G = aG
		H = 4
		goto a
	}
	goto Q
a9:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aP)))
	eU = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = eT
	Y = eU
	bS = eV
	goto ba
bi:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aS
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 12
	goto j
bb:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bT = e2
	goto bc
bd:
	e4 = m.G0
	aR = e4 - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = Y
	aS = aR
	goto be
bf:
	m.StepsLeft = b - 1
	e6 = Fn12460(m, 28479808, aQ, Y)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto bi
	}
	goto bg
bh:
	m.G0 = aS + 16
	goto j
R:
	bV = aO + X
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if fk != 0 {
		aH = bV
		bK = X
		goto M
	}
	goto c
S:
	m.G0 = c + 112
	goto T
}
func Fn9378(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ce, cf, cg, ch, ci, w, cj, ck, cl, cm, cn, aW, aX, ac, aY int32
	var aZ, co, cp, cq, cr, cs, ct, cu, c, cv, cw, a0, a1, cx, O, x int32
	var j, P, cy, a2, a3, a4, ad, cz, cA, cB, cC, cD, ae, cE, cF, af int32
	var a5, cG, cH, cI, cJ, cK, cL, cM, ag, cN, cO, a6, k, a7, cP, cQ int32
	var cR, a8, cS, cT, cU, cV, a9, cW, cX, ba, cY, cZ, c0, c1, c2, c3 int32
	var ah, c4, c5, c6, bb, c7, i, c8, c9, bc, da, l, db, Q, dc, bd int32
	var be, ai, dd, aj, de, df, dg, dh, di, dj, dk, bf, dl, dm, dn, do int32
	var dp, dq, dr, ak, ds, dt, al, R, bg, du, dv, bh, dw, dx, dy, bi int32
	var dz, bj, dA, dB, dC, bk, dD, dE, dF, dG, dH, bl, dI, dJ, dK, dL int32
	var dM, bm, dN, n, dO, bn, bo, dP, y, o, dQ, bp, bq, am, dR, dS int32
	var dT, dU, dV, an, dW, dX, ao, br, dY, dZ, d0, d1, d2, d3, d4, ap int32
	var d5, d6, bs, p, bt, d7, d8, d9, bu, ea, eb, ec, ed, bv, ee, ef int32
	var bw, eg, eh, ei, ej, ek, el, aq, em, en, eo, bx, ep, q, eq, z int32
	var er, es, et, eu, ev, ew, ex, r, ey, ez, eA, eB, eC, eD, eE, eF int32
	var by, eG, eH, bz, ar, eI, as, bA, at, au, eJ, bB, eK, bC, A, eL int32
	var eM, eN, eO, eP, bD, eQ, eR, eS, eT, eU, av, eV, s, eW, aw, eX int32
	var ax, S, ay, az, aA, T, bE, B, C, bF, aB, eY, eZ, e0, u, e1 int32
	var bG, bH, aC, aD, e2, bI, bJ, e3, aE, D, e4, e5, e6, U, e7, E int32
	var e8, e9, fa, fb, fc, F, fd, fe, ff, fg, fh, aF, aG, G, bK, bL int32
	var fi, fj, fk, fl, fm, fn, fo, aH, fp, fq, aI, bM, fr, aJ, bN, V int32
	var fs, ft, W, fu, bO, bP, fv, fw, aK, fx, fy, fz, fA, aL, fB, fC int32
	var bQ, fD, bR, fE, bS, bT, bU, fF, fG, fH, fI, fJ, fK, H, fL, fM int32
	var fN, bV, fO, I, fP, fQ, fR, bW, fS, aM, fT, fU, J, fV, bX, X int32
	var bY, bZ, b0, b1, fW, fX, b2, aN, fY, b3, b4, b5, b6, K, fZ, v int32
	var b7, b8, f0, L, f1, Y, aO, f2, f3, Z, aa, aP, ab, f4, b9, f5 int32
	var f6, f7, aQ, aR, aS, aT, f8, f9, ga, d, e, f, g, h, gb, gc int32
	var gd, ge, gf, gg, N, gh, gi, gj int32
	var gk, ca, cb, aU, gl, cc, cd, aV, gm int64
	_, _, _, _ = dt, fQ, fZ, f5
	t = 0
	ce = m.G1
	if ce == 2 {
		goto p
	}
	aW = t
	aX = t
	ac = t
	aY = t
	aZ = t
q:
	co = m.G1
	if co == 2 {
		goto r
	}
	c = t
s:
	cv = m.G1
	if cv == 0 {
		goto t
	}
	O = aW
	x = aX
	j = aY
	P = aZ
u:
	cy = m.G1
	a2 = 0
	if base.B2i32(cy == a2)|base.B2i32(c == a2) != 0 {
		goto v
	}
	i = ac
w:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(c == 1) != 0 {
		goto x
	}
	l = O
y:
	db = m.G1
	if db == 0 {
		goto z
	}
	Q = x
A:
	dc = m.G1
	if dc == 0 {
		goto B
	}
	ai = Q
C:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(c == 2) != 0 {
		goto D
	}
	n = l
E:
	dO = m.G1
	if dO == 0 {
		goto F
	}
	y = ai
	o = j
G:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(c == 3) != 0 {
		goto H
	}
	q = n
I:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(c == 4) != 0 {
		goto J
	}
	s = i
K:
	eW = m.G1
	if eW != 0 {
		goto L
	}
	aw = base.B2i32(s == 0)
M:
	eX = m.G1
	if aw|eX == 0 {
		goto N
	}
	aB = aw
O:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(c == 5) != 0 {
		goto P
	}
	u = s
Q:
	e1 = m.G1
	if e1 == 0 {
		goto R
	}
	bH = aB
S:
	aC = bH
	aD = u
T:
	e2 = m.G1
	if e2 == 0 {
		goto U
	}
	bI = aC
	bJ = aD
V:
	e3 = m.G1
	if e3 != 0 {
	}
	aE = bI
	D = bJ
W:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(c == 6) != 0 {
		goto X
	}
Y:
	e6 = m.G1
	if e6 != 0 {
		goto Z
	}
	U = 0
aa:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(c == 7) != 0 {
		goto ab
	}
	I = q
ac:
	fP = m.G1
	if fP == 0 {
		goto ad
	}
	Z = I
	aa = U
	aP = D
	ab = o
ae:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 8) != 0 {
		goto af
	}
ag:
	f7 = m.G1
	if f7 == 0 {
		goto ah
	}
	aQ = Z
	aR = aa
	aS = aP
	aT = ab
f:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(c == 9) != 0 {
		goto ai
	}
aj:
	ga = m.G1
	if ga == 0 {
		goto ak
	}
	m.StepsLeft = b
	return
p:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 20
	ci = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aW = cj
	aX = cn
	ac = cm
	aY = ck
	aZ = cl
	goto q
a:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = h
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(N))) = d
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = P
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 20
	m.StepsLeft = b
	return
r:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	c = cu
	goto s
t:
	cw = m.G0
	a0 = cw - 16
	m.G0 = a0
	a1 = 381
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(a1)
	cx = *(*int32)(unsafe.Add(a, _consts[81]))
	O = 1524
	x = cx
	j = a1
	P = a0
	goto u
v:
	a3 = 524288
	a4 = 20
	ad = 0
	cz = m.G1
	if cz == 2 {
		goto al
	}
	af = x
	a5 = ad
	ca = 0
am:
	cG = m.G1
	if cG == 2 {
		goto an
	}
	ag = ad
ao:
	cN = m.G1
	if cN == 0 {
		goto ap
	}
	k = a5
	aU = ca
	a7 = ad
aq:
	cP = m.G1
	if cP == 0 {
		goto ar
	}
as:
	cR = m.G1
	a8 = 0
	if base.B2i32(cR == a8)|base.B2i32(ag == a8) != 0 {
		goto at
	}
au:
	cT = m.G1
	if cT == 0 {
		goto av
	}
aw:
	cU = m.G1
	if cU == 0 {
		goto ax
	}
ay:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(ag == 1) != 0 {
		goto az
	}
aA:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c7 = m.G1
	if c7 == 1 {
		d = O
		e = x
		f = ac
		g = j
		h = 0
		goto a
	}
	i = bb
	goto w
al:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 16
	cD = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	gk = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = cE
	a5 = cF
	ca = gk
	goto am
h:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ba
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = k
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = aU
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	bb = 0
	goto g
an:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ag = cM
	goto ao
ap:
	cO = m.G0
	a6 = cO - 16
	m.G0 = a6
	cb = base.I64_extend_i32_u(a3) * base.I64_extend_i32_u(a4)
	k = a6
	aU = cb
	a7 = base.B2i32(int64(uint64(cb)>>32) == 0)
	goto aq
ar:
	if a7 != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	cQ = Fn5632(m)
	a = m.M
	b = m.StepsLeft
	if cQ != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	goto as
at:
	m.StepsLeft = b - 1
	Fn5633(m, af, 25172945, k)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		ba = 0
		goto h
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.G0 = k + 16
	bb = base.I32_wrap_i64(aU)
	goto g
az:
	m.StepsLeft = b - 1
	Fn5634(m)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cW = m.G1
	if cW == a9 {
		ba = a9
		goto h
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	c9 = Fn12444(m, 0, i, 3, 34, -1, 0)
	a = m.M
	b = m.StepsLeft
	bc = 1
	da = m.G1
	if da == bc {
		d = O
		e = x
		f = i
		g = j
		h = bc
		goto a
	}
	l = c9
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[82])) = l
	Q = base.B2i32(l != -1)
	goto A
B:
	if Q == 0 {
		goto aC
	}
	bd = *(*int32)(unsafe.Add(a, _consts[82]))
	be = base.B2i32(bd == 0)
	if bd == 0 {
		aQ = l
		aR = be
		aS = i
		aT = j
		goto f
	}
	ai = be
	goto C
aC:
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	aQ = l
	aR = Q
	aS = i
	aT = j
	goto f
D:
	aj = 0
	de = m.G1
	if de == 2 {
		goto aD
	}
	bf = aj
aE:
	dl = m.G1
	if dl == 2 {
		goto aF
	}
	ak = aj
aG:
	ds = m.G1
	if ds == 0 {
		goto aH
	}
	R = bf
	bg = aj
aI:
	du = m.G1
	if du == 0 {
		goto aJ
	}
aK:
	dv = m.G1
	bh = 0
	if base.B2i32(dv == bh)|base.B2i32(ak == bh) != 0 {
		goto aL
	}
aM:
	dx = m.G1
	if dx == 0 {
		goto aN
	}
aO:
	dy = m.G1
	if R != 0 {
		goto aP
	}
	bi = 1
aQ:
	if bi != 0 {
		goto aR
	}
aS:
	dC = m.G1
	if dC == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dN = m.G1
	if dN == 1 {
		d = l
		e = ai
		f = i
		g = j
		h = 2
		goto a
	}
	n = bm
	goto E
aD:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bf = dk
	goto aE
j:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bk
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bl = 4
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + bl
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = R
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + bl
	bm = 0
	goto i
aF:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ak = dr
	goto aG
aH:
	dt = 28477204
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = al + 1
	R = al
	bg = base.B2i32(uint32(al) < 268435456)
	goto aI
aJ:
	if bg != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 268435456
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn10003(m)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bk = 0
		goto j
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bi = dy
	goto aQ
aR:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(ak == 1) != 0 {
		goto aU
	}
aV:
	dB = m.G1
	if dB == 0 {
		goto aW
	}
	goto aS
aU:
	m.StepsLeft = b - 1
	Fn10003(m)
	a = m.M
	b = m.StepsLeft
	bj = 1
	dA = m.G1
	if dA == bj {
		bk = bj
		goto j
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bm = R<<4 | 15
	goto i
F:
	*(*int32)(unsafe.Add(a, _consts[83])) = n
	bn = int32(uint32(n) >> 4)
	if 174 < uint32(n) {
		goto aX
	}
	bo = n
aY:
	*(*int32)(unsafe.Add(a, _consts[84])) = bo
	dP = *(*int32)(unsafe.Add(a, _consts[81]))
	y = dP
	o = bn
	goto G
aX:
	bo = bn
	goto aY
H:
	bp = 16777216
	bq = 16
	am = 0
	dR = m.G1
	if dR == 2 {
		goto aZ
	}
	ao = y
	br = am
	cc = 0
a0:
	dY = m.G1
	if dY == 2 {
		goto a1
	}
	ap = am
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
	p = br
	aV = cc
	bt = am
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
a6:
	d9 = m.G1
	bu = 0
	if base.B2i32(d9 == bu)|base.B2i32(ap == bu) != 0 {
		goto a7
	}
a8:
	eb = m.G1
	if eb == 0 {
		goto a9
	}
ba:
	ec = m.G1
	if ec == 0 {
		goto bb
	}
bc:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(ap == 1) != 0 {
		goto bd
	}
be:
	ef = m.G1
	if ef == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ep = m.G1
	if ep == 1 {
		d = n
		e = y
		f = i
		g = o
		h = 3
		goto a
	}
	q = bx
	goto I
aZ:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 16
	dV = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(an)))
	gl = *(*int64)(unsafe.Add(a, uint32(an)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = dW
	br = dX
	cc = gl
	goto a0
l:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bw
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = aV
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 16
	bx = 0
	goto k
a1:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	ap = d4
	goto a2
a3:
	d6 = m.G0
	bs = d6 - 16
	m.G0 = bs
	cd = base.I64_extend_i32_u(bp) * base.I64_extend_i32_u(bq)
	p = bs
	aV = cd
	bt = base.B2i32(int64(uint64(cd)>>32) == 0)
	goto a4
a5:
	if bt != 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	d8 = Fn5632(m)
	a = m.M
	b = m.StepsLeft
	if d8 != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5633(m, ao, 25172945, p)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bw = 0
		goto l
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.G0 = p + 16
	bx = base.I32_wrap_i64(aV)
	goto k
bd:
	m.StepsLeft = b - 1
	Fn5634(m)
	a = m.M
	b = m.StepsLeft
	bv = 1
	ee = m.G1
	if ee == bv {
		bw = bv
		goto l
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	z = 0
	er = m.G1
	if er == 2 {
		goto bg
	}
	r = 25321655
bh:
	ey = m.G1
	ez = m.G1
	if ez == 2 {
		goto bi
	}
	by = z
bj:
	if base.B2i32(ey == 0)|base.B2i32(by == 0) != 0 {
		goto bk
	}
bl:
	eH = m.G1
	if eH == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eV = m.G1
	if eV == 1 {
		d = q
		e = y
		f = i
		g = o
		h = 4
		goto a
	}
	s = av
	goto K
bg:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	r = ex
	goto bh
bn:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	bD = 4
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + bD
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = r
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + bD
	av = 0
	goto c
bi:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	by = eF
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn12568(m)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto bn
	}
	goto bl
bm:
	m.StepsLeft = b - 1
	bz = Fn12734(m, r, 61)
	a = m.M
	b = m.StepsLeft
	if r == bz {
		goto bo
	}
	ar = bz - r
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ar+r))))
	if eI != 0 {
		A = z
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[85]))
	if as == 0 {
		A = z
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	if bA == 0 {
		A = z
		goto b
	}
	at = bA
	au = as + 4
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eJ = Fn12744(m, r, at, ar)
	a = m.M
	b = m.StepsLeft
	if eJ == 0 {
		goto bq
	}
br:
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	if bC != 0 {
		at = bC
		au = au + 4
		goto bp
	}
	A = z
b:
	av = A
	goto c
bo:
	av = 0
	goto c
bs:
	A = bB + 1
	goto b
bq:
	bB = at + ar
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if eK == 61 {
		goto bs
	}
	goto br
L:
	aw = y
	goto M
N:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if S == 0 {
		B = ax
		C = S
		goto d
	}
	if ax != S {
		B = ax
		C = S
		goto d
	}
	ay = 25271647
	az = s + 1
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if T == 0 {
		B = aA
		C = T
		goto d
	}
	bE = 1
	if aA == T {
		ay = ay + bE
		az = az + bE
		goto bt
	}
	B = aA
	C = T
d:
	bF = base.B2i32(C-B == 0)
	if C-B == 0 {
		aC = bF
		aD = s
		goto T
	}
	aB = bF
	goto O
P:
	m.StepsLeft = b - 1
	eZ = Fn12444(m, 0, q, 3, 34, -1, 0)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		d = q
		e = aB
		f = s
		g = o
		h = 5
		goto a
	}
	u = eZ
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[87])) = u
	*(*int32)(unsafe.Add(a, _consts[88])) = 0
	bG = base.B2i32(u != -1)
	if u != -1 {
		bI = bG
		bJ = u
		goto V
	}
	bH = bG
	goto S
U:
	*(*int32)(unsafe.Add(a, _consts[88])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[87])) = 0
	aE = aC
	D = aD
	goto W
X:
	m.StepsLeft = b - 1
	Fn5771(m, 28512004)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		d = q
		e = aE
		f = D
		g = o
		h = 6
		goto a
	}
	goto Y
Z:
	U = aE
	goto aa
ab:
	E = 0
	e8 = m.G1
	if e8 == 2 {
		goto bu
	}
	aF = E
	aG = 1
	G = 27866764
	bK = E
	bL = E
bv:
	fi = m.G1
	if fi == 2 {
		goto bw
	}
	aH = E
bx:
	fp = m.G1
	if fp == 0 {
		goto by
	}
	aJ = bK
	bN = E
	V = bL
bz:
	fs = m.G1
	if fs == 0 {
		goto bA
	}
	W = aF
bB:
	fu = m.G1
	bO = 0
	if base.B2i32(fu == bO)|base.B2i32(aH == bO) != 0 {
		goto bC
	}
bD:
	fw = m.G1
	if fw == 0 {
		goto bE
	}
	aK = W
bF:
	fx = m.G1
	if fx == 0 {
		goto bG
	}
	aL = V
bH:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(aH == 1) != 0 {
		goto bI
	}
	bR = G
bJ:
	fE = m.G1
	if fE == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fO = m.G1
	if fO == 1 {
		d = q
		e = U
		f = D
		g = o
		h = 7
		goto a
	}
	I = bV
	goto ac
bu:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 20
	fc = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(F)))
	fe = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aF = fd
	aG = fe
	G = ff
	bK = fh
	bL = fg
	goto bv
n:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = bU
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bS
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aJ
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 20
	bV = 0
	goto m
bw:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	aH = fo
	goto bx
by:
	fq = m.G0
	aI = fq - 16
	m.G0 = aI
	m.StepsLeft = b - 1
	bM = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bM
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(G+60))))
	aJ = aI
	bN = base.B2i32(fr&2 == 0)
	V = bM
	goto bz
bA:
	if bN != 0 {
		aK = aF
		goto bF
	}
	ft = *(*int32)(unsafe.Add(a, _consts[46]))
	W = ft
	goto bB
bC:
	bP = 0
	m.StepsLeft = b - 1
	Fn5083(m, W, 25300738, bP)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		bS = W
		bT = V
		bU = bP
		goto n
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	fy = *(*int32)(unsafe.Add(a, uint32(V+28)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy+12)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz+328)))
	aL = fA
	goto bH
bI:
	m.StepsLeft = b - 1
	fC = Fn5657(m, aL, aK, 0, aG, G, 24)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	fD = m.G1
	if fD == bQ {
		bS = aK
		bT = aL
		bU = bQ
		goto n
	}
	bR = fC
	goto bJ
bK:
	m.G0 = aJ + 16
	bV = bR
	goto m
ad:
	fQ = 28512004
	*(*int32)(unsafe.Add(a, _consts[89])) = I
	fR = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = fR | 256
	bW = *(*int32)(unsafe.Add(a, _consts[89]))
	fS = m.G0
	aM = fS - 16
	m.G0 = aM
	fT = *(*int32)(unsafe.Add(a, _consts[90]))
	if fT == 0 {
		goto bL
	}
bM:
	J = *(*int32)(unsafe.Add(a, uint32(bW&-65536)))
	gm = *(*int64)(unsafe.Add(a, uint32(J+8)))
	fV = *(*int32)(unsafe.Add(a, uint32(J+4)))
	bX = base.I32_wrap_i64(int64(uint64(gm*base.I64_extend_i32_u(bW-fV)) >> 48))
	X = int32(1) << (uint(bX) % 32)
	bY = J + int32(uint32(bX)>>5)<<2
	bZ = bY + 1340
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if X&b0 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = int32(int64(X) | int64(b0))
	b1 = J + 28
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	fX = fW | 16
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(fX)
	b2 = *(*int32)(unsafe.Add(a, uint32(J+36)))
	aN = b2 + 512
	fY = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = fY + 1
	b3 = bY + 1596
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if b4&X == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4 & int32(int64(X)^int64(int32(-1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if b5 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b2+512))) = b5 - 1
e:
	m.G0 = aM + 16
	b6 = D
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, _consts[91]))
	if 524286 < uint32(K) {
		Y = U
		aO = b6
		goto o
	}
	fZ = 28512000
	v = *(*int32)(unsafe.Add(a, _consts[91]))
	if v == K {
		goto bO
	}
	b7 = v
bP:
	*(*int32)(unsafe.Add(a, _consts[91])) = b7
	if K != v {
		b6 = v
		goto bN
	}
	b8 = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[82]))
	L = f0 + K*20
	if L == b8 {
		Y = b8
		aO = v
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(L+16))) = uint8(f1)
	*(*int32)(unsafe.Add(a, uint32(L+12))) = 524287
	Y = L
	aO = v
o:
	f2 = 0
	*(*uint16)(unsafe.Add(a, uint32(Y+17))) = uint16(f2)
	f3 = *(*int32)(unsafe.Add(a, _consts[84]))
	Z = P + 15
	aa = Y
	aP = aO
	ab = f3
	goto ae
bL:
	m.StepsLeft = b - 1
	fU = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = fU
	goto bM
bO:
	b7 = K + 1
	goto bP
af:
	b9 = 1
	m.StepsLeft = b - 1
	f5 = Fn9363(m, aa, ab, 2, Z, b9)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == b9 {
		d = Z
		e = aa
		f = aP
		g = ab
		h = 8
		goto a
	}
	goto ag
ah:
	m.G0 = P + 16
	m.StepsLeft = b
	return
ai:
	m.StepsLeft = b - 1
	Fn5634(m)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		d = aQ
		e = aR
		f = aS
		g = aT
		h = 9
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9881(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bz, bA, bB, bC, bD, s, bE, bF, bG, bH, bI, bJ, bK, bL, c int32
	var q, f, al, am, aM, aN, aO, bM, bN, bO, bP, bQ, bR, bS, d, bT int32
	var bU, aP, aQ, e, E, x, bV, y, F, an, aR, P, bW, ao, Q, G int32
	var bX, bY, aS, aT, g, R, H, r, bZ, aU, b0, b1, S, b2, aV, b3 int32
	var b4, aW, aX, b5, ap, T, t, b6, aY, b7, b8, b9, ca, cb, aZ, cc int32
	var cd, U, a0, ce, aq, cf, cg, ch, ci, cj, ck, cl, cm, a1, cn, co int32
	var ar, cp, a2, cq, cr, as, cs, ct, cu, cv, cw, cx, a3, cy, cz, cA int32
	var a4, a5, cB, I, cC, z, V, cD, cE, cF, J, cG, a6, a7, at, K int32
	var W, A, cH, cI, cJ, X, cK, a8, a9, cL, cM, cN, ba, au, u, B int32
	var C, cO, bb, cP, cQ, cR, cS, cT, bc, cU, cV, Y, bd, cW, av, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, be, c5, c6, aw, c7, bf, c8, c9, ax int32
	var da, db, dc, dd, de, df, bg, dg, dh, di, bh, dj, L, dk, D, Z int32
	var dl, dm, dn, N, do, bi, bj, bk, bl, bm, bn, bo, bp, dp, bq, ay int32
	var az, aA, aB, aC, aa, dq, dr, ab, ds, dt, du, aD, aE, ac, O, ad int32
	var ae, af, dv, dw, ag, ah, dx, dy, dz, br, bs, aF, ai, aG, aH, aI int32
	var dA, dB, aj, ak, dC, dD, dE, bt, bu, bv, bw, bx, by, aJ, dF, dG int32
	var aK, aL, dH, dI, dJ, h, i, j, k, l, n, o, p, dK, dL, dM int32
	var dN, dO, dP, v, dQ, dR, dS int32
	w = 0
	bz = m.G1
	if bz == 2 {
		goto g
	}
	c = l0
	q = l1
	f = l2
	al = w
	am = w
	aM = w
	aN = w
	aO = w
h:
	bM = m.G1
	if bM == 2 {
		goto i
	}
	d = w
j:
	bT = m.G1
	if bT == 0 {
		goto k
	}
	e = aM
	E = aN
	x = aO
l:
	bV = m.G1
	if bV == 0 {
		goto m
	}
	g = al
	R = am
	H = E
	r = x
n:
	bZ = m.G1
	aU = 0
	if base.B2i32(bZ == aU)|base.B2i32(d == aU) != 0 {
		goto o
	}
	S = q
p:
	b2 = m.G1
	if b2 == 0 {
		goto q
	}
	ap = S
	T = f
	t = R
r:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
	I = H
t:
	cC = m.G1
	if cC == 0 {
		goto u
	}
	z = ap
	V = T
v:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
	J = V
x:
	cG = m.G1
	if cG == 0 {
		goto y
	}
	a7 = z
z:
	at = a7
	K = J
	W = t
	A = I
A:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
	X = at
C:
	cK = m.G1
	if cK == 0 {
		goto D
	}
	au = X
	u = g
	B = W
	C = r
E:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(d == 4) != 0 {
		goto F
	}
	L = K
G:
	dk = m.G1
	if dk == 0 {
		goto H
	}
	D = c
	Z = au
I:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
	N = Z
K:
	do = m.G1
	if do == 0 {
		goto L
	}
	bj = D
M:
	bk = bj
	bl = N
	bm = L
	bn = u
	bo = B
	bp = C
N:
	dp = m.G1
	if dp == 0 {
		goto O
	}
	bq = bk
	ay = bl
	az = bm
	aA = bn
	aB = bo
	aC = A
	aa = bp
P:
	dq = m.G1
	if dq == 0 {
		goto Q
	}
	ab = bq
R:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
T:
	du = m.G1
	if du == 0 {
		goto U
	}
	aD = ab
	aE = ay
	ac = az
	O = aA
	ad = aB
	ae = aC
	af = aa
b:
	dv = m.G1
	if dv == 0 {
		goto V
	}
	ag = aD
	ah = aE
W:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(d == 7) != 0 {
		goto X
	}
Y:
	dz = m.G1
	if dz == 0 {
		goto Z
	}
	br = ag
	bs = ah
	aF = ac
	ai = O
	aG = ad
	aH = ae
	aI = af
aa:
	dA = m.G1
	if dA == 0 {
		goto ab
	}
	aj = br
	ak = bs
ac:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(d == 8) != 0 {
		goto ad
	}
ae:
	dE = m.G1
	if dE == 0 {
		goto af
	}
	bt = aj
	bu = ak
	bv = aF
	bw = ai
	bx = aG
	by = aH
	aJ = aI
ag:
	dF = m.G1
	if dF == 0 {
		goto ah
	}
	aK = bt
	aL = bu
ai:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(d == 9) != 0 {
		goto aj
	}
ak:
	dJ = m.G1
	if dJ == 0 {
		goto al
	}
	m.StepsLeft = b
	return
g:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 32
	bD = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bE
	q = bL
	f = bF
	al = bG
	am = bH
	aM = bI
	aN = bK
	aO = bJ
	goto h
a:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = p
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = n
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 32
	m.StepsLeft = b
	return
i:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	d = bS
	goto j
k:
	bU = m.G0
	aP = bU + -64
	m.G0 = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	e = aP
	E = base.B2i32(aQ < 0)
	x = aQ
	goto l
m:
	if E != 0 {
		bq = c
		ay = q
		az = f
		aA = al
		aB = am
		aC = E
		aa = x
		goto P
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	F = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if F < y {
		aD = c
		aE = q
		ac = f
		O = y
		ad = F
		ae = E
		af = x
		goto b
	}
	an = 0
	aR = base.B2i32(an <= y)
	P = y + F
	if base.B2i32(aR == an)&base.B2i32(P < an) != 0 {
		aD = c
		aE = q
		ac = f
		O = y
		ad = F
		ae = P
		af = x
		goto b
	}
	if aR == 0 {
		goto am
	}
	ao = y
	Q = x
an:
	G = F - ao
	bX = base.B2i32(Q <= G)
	if Q <= G {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	aS = G
	aT = bY
ap:
	g = aT
	R = G
	H = bX
	r = aS
	goto n
am:
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = P
	Q = bW
	goto an
ao:
	aS = Q
	aT = ao
	goto ap
o:
	m.StepsLeft = b - 1
	b0 = Fn9629(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		h = c
		i = q
		j = f
		k = g
		l = R
		n = H
		o = r
		p = 0
		goto a
	}
	S = b0
	goto p
q:
	if S != 0 {
		at = S
		K = f
		W = R
		A = H
		goto A
	}
	aV = c + 16
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b3&32 != 0 {
		goto aq
	}
	aW = aV
ar:
	aX = c + 12
	b5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	ap = aX
	T = b5
	t = aW
	goto r
aq:
	b4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = b4
	goto ar
s:
	aY = 0
	b7 = m.G1
	if b7 == 2 {
		goto as
	}
	U = c
	a0 = aY
at:
	ce = m.G1
	if ce != 0 {
		goto au
	}
	aq = 0
av:
	cf = m.G1
	cg = m.G1
	if cg == 2 {
		goto aw
	}
	a1 = aY
ax:
	if base.B2i32(cf == 0)|base.B2i32(a1 == 0) != 0 {
		goto ay
	}
	ar = U
az:
	cp = m.G1
	if cp == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = 1
	cB = m.G1
	if cB == a5 {
		h = c
		i = ap
		j = T
		k = g
		l = t
		n = H
		o = r
		p = a5
		goto a
	}
	I = a4
	goto t
aB:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = U
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = aq
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	a4 = 0
	goto c
as:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 8
	cb = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cd = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	U = cc
	a0 = cd
	goto at
au:
	aq = a0
	goto av
aw:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	a1 = cm
	goto ax
ay:
	m.StepsLeft = b - 1
	cn = Fn4608(m, U)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto aB
	}
	ar = cn
	goto az
aA:
	if ar < 0 {
		as = aq
		goto d
	}
	a2 = ar & 16777215
	cq = *(*int32)(unsafe.Add(a, _consts[50]))
	if cq <= a2 {
		as = 0
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a2<<4)+uint32(_consts[51])))
	as = cr
d:
	a4 = as
	goto c
u:
	z = g + t
	V = T + t
	goto v
w:
	m.StepsLeft = b - 1
	cE = Fn8981(m, I, t, z, V)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		h = c
		i = z
		j = V
		k = g
		l = t
		n = I
		o = r
		p = 2
		goto a
	}
	J = cE
	goto x
y:
	a6 = base.B2i32(z != J)
	if z != J {
		br = c
		bs = a6
		aF = J
		ai = g
		aG = t
		aH = I
		aI = r
		goto aa
	}
	a7 = a6
	goto z
B:
	m.StepsLeft = b - 1
	cI = Fn9629(m, c)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		h = c
		i = at
		j = K
		k = g
		l = W
		n = A
		o = r
		p = 3
		goto a
	}
	X = cI
	goto C
D:
	if X != 0 {
		bk = c
		bl = X
		bm = K
		bn = g
		bo = W
		bp = r
		goto N
	}
	a8 = c + 16
	a9 = c + 12
	cL = *(*int32)(unsafe.Add(a, uint32(a9)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cM&32 != 0 {
		goto aC
	}
	ba = a8
aD:
	au = a9
	u = ba
	B = cL
	C = g + r
	goto E
aC:
	cN = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = cN
	goto aD
F:
	bb = 0
	cP = m.G1
	if cP == 2 {
		goto aE
	}
	Y = c
	bd = bb
aF:
	cW = m.G1
	if cW != 0 {
		goto aG
	}
	av = 0
aH:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto aI
	}
	be = bb
aJ:
	if base.B2i32(cX == 0)|base.B2i32(be == 0) != 0 {
		goto aK
	}
	aw = Y
aL:
	c7 = m.G1
	if c7 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dj = m.G1
	if dj == 1 {
		h = c
		i = au
		j = K
		k = u
		l = B
		n = A
		o = C
		p = 4
		goto a
	}
	L = bh
	goto G
aN:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = Y
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = av
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	bh = 0
	goto e
aE:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 8
	cT = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(bc)))
	cV = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	Y = cU
	bd = cV
	goto aF
aG:
	av = bd
	goto aH
aI:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	be = c4
	goto aJ
aK:
	m.StepsLeft = b - 1
	c5 = Fn4608(m, Y)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto aN
	}
	aw = c5
	goto aL
aM:
	if aw < 0 {
		ax = av
		goto f
	}
	bf = aw & 16777215
	c8 = *(*int32)(unsafe.Add(a, _consts[50]))
	if c8 <= bf {
		ax = 0
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bf<<4)+uint32(_consts[51])))
	ax = c9
f:
	bh = ax
	goto e
H:
	D = u + C
	Z = u + B
	goto I
J:
	m.StepsLeft = b - 1
	dm = Fn8981(m, L, u, D, Z)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		h = D
		i = Z
		j = L
		k = u
		l = B
		n = A
		o = C
		p = 5
		goto a
	}
	N = dm
	goto K
L:
	bi = base.B2i32(D != N)
	if D != N {
		bt = bi
		bu = N
		bv = L
		bw = u
		bx = B
		by = A
		aJ = C
		goto ag
	}
	bj = bi
	goto M
O:
	m.G0 = e - -64
	m.StepsLeft = b
	return
Q:
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	dr = *(*int32)(unsafe.Add(a, _consts[77]))
	ab = dr
	goto R
S:
	m.StepsLeft = b - 1
	Fn5083(m, ab, 25284934, e)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		h = ab
		i = ay
		j = az
		k = aA
		l = aB
		n = aC
		o = aa
		p = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	dw = *(*int32)(unsafe.Add(a, _consts[77]))
	ag = e + 16
	ah = dw
	goto W
X:
	m.StepsLeft = b - 1
	Fn5083(m, ah, 25250335, ag)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		h = ag
		i = ah
		j = ac
		k = O
		l = ad
		n = ae
		o = af
		p = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ai
	dB = *(*int32)(unsafe.Add(a, _consts[77]))
	aj = e + 48
	ak = dB
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5083(m, ak, 25168204, aj)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		h = aj
		i = ak
		j = aF
		k = ai
		l = aG
		n = aH
		o = aI
		p = 8
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aJ
	dG = *(*int32)(unsafe.Add(a, _consts[77]))
	aK = e + 32
	aL = dG
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5083(m, aL, 25168204, aK)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		h = aK
		i = aL
		j = bv
		k = bw
		l = bx
		n = by
		o = aJ
		p = 9
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10892(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aZ, a0, a1, a2, a3, h, a4, a5, a6, a7, a8, a9, ba, bb, e int32
	var ap, aq, C, D, w, ar, x, bc, bd, be, bf, bg, bh, bi, f, bj int32
	var bk, E, bl, F, G, H, bm, as, bn, bo, at, bp, au, I, T, bq int32
	var br, av, bs, bt, J, u, bu, U, bv, bw, c, bx, by, aw, bz, ax int32
	var ay, V, W, bA, X, bB, bC, bD, bE, bF, az, bG, bH, aA, aB, bI int32
	var bJ, bK, bL, bM, bN, bO, aC, bP, bQ, aD, bR, K, L, bS, bT, aE int32
	var N, bU, aF, bV, bW, aG, Y, bX, bY, bZ, b0, b1, b2, b3, aH, b4 int32
	var b5, b6, aI, b7, Z, b8, aJ, b9, ca, cb, aK, aL, cc, aM, aN, aa int32
	var O, P, r, cd, ce, cf, cg, ch, ci, ab, cj, ck, cl, ac, ad, ae int32
	var cm, cn, co, cp, cq, cr, cs, aO, ct, Q, cu, aP, cv, cw, aQ, cx int32
	var cy, cz, cA, cB, cC, cD, af, cE, cF, cG, aR, cH, d, cI, cJ, ag int32
	var cK, cL, aS, aT, ah, s, y, R, cM, ai, aj, cN, cO, cP, aU, cQ int32
	var aV, aW, ak, t, al, cR, cS, cT, cU, am, v, z, cV, cW, cX, cY int32
	var cZ, aX, A, c0, c1, an, B, S, c2, c3, c4, c5, c6, ao, c7, c8 int32
	var c9, da, db, dc, aY, dd, i, j, k, l, n, o, p, de, df, dg int32
	var dh, di, dj, q, dk, dl, dm int32
	_, _ = by, c8
	g = 0
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	e = l0
	ap = g
	aq = g
	C = g
	D = g
	w = g
	ar = g
	x = g
i:
	bc = m.G1
	if bc == 2 {
		goto j
	}
	f = g
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	F = ap
	G = aq
	H = ar
m:
	bm = m.G1
	as = 0
	if base.B2i32(bm == as)|base.B2i32(f == as) != 0 {
		goto n
	}
	at = F
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	I = at
	T = G
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	J = I
	u = T
s:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	c = C
u:
	bx = m.G1
	if bx == 0 {
		goto v
	}
	V = J
	W = D
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	Z = V
y:
	b8 = m.G1
	if b8 == 0 {
		goto z
	}
	aa = Z
	O = W
	P = w
	r = x
A:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	d = aa
C:
	cI = m.G1
	if cI == 0 {
		goto D
	}
	s = u
	y = O
	R = P
E:
	cM = m.G1
	if cM == 0 {
		goto F
	}
	aj = R
G:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	cP = m.G1
	if cP == 0 {
		goto J
	}
	aV = s
	aW = y
K:
	ak = aV
	t = aW
	al = aj
c:
	cR = m.G1
	if cR == 0 {
		goto L
	}
	v = ak
	z = al
M:
	cV = m.G1
	if cV == 0 {
		goto N
	}
O:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	cY = m.G1
	if cY == 0 {
		goto R
	}
	aX = t
S:
	A = aX
d:
	c0 = m.G1
	if c0 == 0 {
		goto T
	}
	B = v
	S = c
U:
	c2 = m.G1
	if c2 == 0 {
		goto V
	}
W:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
b:
	c5 = m.G1
	if c5 == 0 {
		goto Y
	}
	ao = B
Z:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
ab:
	da = m.G1
	if da == 0 {
		goto ac
	}
ad:
	aY = d
ae:
	dd = m.G1
	if dd == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 32
	a3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = a4
	ap = bb
	aq = a5
	C = a6
	D = a7
	w = a8
	ar = a9
	x = ba
	goto i
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = p
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = o
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 32
	m.StepsLeft = b
	return 0
j:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	f = bi
	goto k
l:
	bk = m.G0
	E = bk - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	bl = *(*int32)(unsafe.Add(a, _consts[92]))
	F = bl + 668
	G = E + 12
	H = E
	goto m
n:
	m.StepsLeft = b - 1
	bn = Fn9465(m, F, e, 5020, G)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		i = F
		j = G
		k = C
		l = D
		n = w
		o = x
		p = 0
		goto a
	}
	at = bn
	goto o
p:
	au = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = au
	T = base.B2i32(au == 0)
	goto q
r:
	if T == 0 {
		goto ag
	}
ah:
	av = e + 8
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+32)))
	J = bt
	u = av
	goto s
ag:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	if br&128 == 0 {
		aY = I
		goto ae
	}
	goto ah
t:
	U = 1
	m.StepsLeft = b - 1
	bv = Fn5661(m, U, 48)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == U {
		i = J
		j = u
		k = C
		l = D
		n = w
		o = x
		p = U
		goto a
	}
	c = bv
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	by = 28477228
	aw = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aw
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ax = bz & 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ax)
	ay = aw + 1
	*(*int32)(unsafe.Add(a, _consts[93])) = ay
	V = ay
	W = ax
	goto w
x:
	X = 0
	bB = m.G1
	if bB == 2 {
		goto ai
	}
	aA = X
	aB = X
aj:
	bI = m.G1
	if bI == 2 {
		goto ak
	}
	aC = X
al:
	bP = m.G1
	if bP == 0 {
		goto am
	}
	K = aA
	L = aB
an:
	bS = m.G1
	if bS == 0 {
		goto ao
	}
	N = K
ap:
	bU = m.G1
	aF = 0
	if base.B2i32(bU == aF)|base.B2i32(aC == aF) != 0 {
		goto aq
	}
	aG = N
ar:
	Y = aG
e:
	bX = m.G1
	if bX == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b7 = m.G1
	if b7 == 1 {
		i = V
		j = u
		k = c
		l = W
		n = w
		o = x
		p = 2
		goto a
	}
	Z = aI
	goto y
ai:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 8
	bF = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(az)))
	bH = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = bG
	aB = bH
	goto aj
at:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = N
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = L
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	aI = 0
	goto f
ak:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aC = bO
	goto al
am:
	bQ = m.G0
	aD = bQ - 16
	m.G0 = aD
	bR = *(*int32)(unsafe.Add(a, _consts[94]))
	K = bR
	L = aD
	goto an
ao:
	if K == 0 {
		goto au
	}
	bT = *(*int32)(unsafe.Add(a, _consts[95]))
	if bT == 0 {
		Y = K
		goto e
	}
	m.StepsLeft = b - 1
	aE = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aE
	N = aE
	goto ap
au:
	Y = 28494960
	goto e
aq:
	m.StepsLeft = b - 1
	bV = Fn11212(m, N)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto at
	}
	aG = bV
	goto ar
as:
	m.G0 = L + 16
	aI = Y
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Z
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aJ + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cb = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aK = 0
	aL = base.B2i32(aJ == aK)
	if aL == aK {
		goto av
	}
	aN = aL
aw:
	aa = aN
	O = b9
	P = ca
	r = cb
	goto A
av:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aM = cc | 64
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aM)
	aN = aM
	goto aw
B:
	ce = m.G1
	if ce == 2 {
		goto ax
	}
	ac = 6
	ad = O
	ae = 20
ay:
	cm = m.G1
	if cm == 2 {
		goto az
	}
	aO = 0
aA:
	ct = m.G1
	if ct == 0 {
		goto aB
	}
	Q = ac
aC:
	cu = m.G1
	aP = 0
	if base.B2i32(cu == aP)|base.B2i32(aO == aP) != 0 {
		goto aD
	}
	aQ = Q
aE:
	cx = m.G1
	if cx == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cH = m.G1
	if cH == 1 {
		i = aa
		j = u
		k = c
		l = O
		n = P
		o = r
		p = 3
		goto a
	}
	d = aR
	goto C
ax:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	ck = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = cj
	ad = ck
	ae = cl
	goto ay
aG:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(af))) = Q
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	aR = 0
	goto g
az:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aO = cs
	goto aA
aB:
	Q = ac<<12 | 256 | 26
	goto aC
aD:
	m.StepsLeft = b - 1
	cv = Fn5649(m, ad, Q, ae)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aG
	}
	aQ = cv
	goto aE
aF:
	aR = aQ
	goto g
D:
	cJ = m.G0
	ag = cJ - 16
	m.G0 = ag
	cK = *(*int32)(unsafe.Add(a, _consts[90]))
	if cK == 0 {
		goto aH
	}
aI:
	m.G0 = ag + 16
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	*(*int32)(unsafe.Add(a, uint32(d+16))) = P
	aS = 12
	*(*int32)(unsafe.Add(a, uint32(d+aS))) = r
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(aT+aS)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	s = ah
	y = aT
	R = base.B2i32(ah == 0)
	goto E
aH:
	m.StepsLeft = b - 1
	cL = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cL
	goto aI
F:
	if R != 0 {
		ak = s
		t = y
		al = R
		goto c
	}
	ai = s & 3
	if ai != 0 {
		ak = s
		t = y
		al = ai
		goto c
	}
	aj = ai
	goto G
H:
	m.StepsLeft = b - 1
	Fn5653(m, d, s)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		i = d
		j = s
		k = c
		l = y
		n = aj
		o = r
		p = 4
		goto a
	}
	goto I
J:
	aU = e + 8
	cQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = aU
	aW = cQ
	goto K
L:
	cS = *(*int32)(unsafe.Add(a, uint32(t+8)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+4)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+80)))
	am = *(*int32)(unsafe.Add(a, uint32(cU+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	v = am
	z = base.B2i32(am == 0)
	goto M
N:
	if z != 0 {
		A = t
		goto d
	}
	if v&3 != 0 {
		A = t
		goto d
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn5653(m, d, v)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		i = d
		j = v
		k = c
		l = t
		n = z
		o = r
		p = 5
		goto a
	}
	goto Q
R:
	cZ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aX = cZ
	goto S
T:
	c1 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c1
	an = *(*int32)(unsafe.Add(a, uint32(A+36)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	B = an
	S = base.B2i32(an == 0)
	goto U
V:
	if S != 0 {
		goto b
	}
	if B&3 != 0 {
		goto b
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn5653(m, d, B)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		i = d
		j = B
		k = S
		l = A
		n = z
		o = r
		p = 6
		goto a
	}
	goto b
Y:
	c6 = *(*int32)(unsafe.Add(a, _consts[92]))
	ao = c6 + 668
	goto Z
aa:
	m.StepsLeft = b - 1
	c8 = Fn9451(m, ao, e, d)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		i = d
		j = ao
		k = S
		l = A
		n = z
		o = r
		p = 7
		goto a
	}
	goto ab
ac:
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = db&786432 | dc&-786433
	goto ad
af:
	m.G0 = H + 16
	m.StepsLeft = b
	return aY
}
func Fn11078(m *base.Module, l0 int32, l1 int32) {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	a := m.M
	var p, az, aA, aB, aC, aD, q, aE, aF, aG, aH, aI, aJ, b, u, af int32
	var ag, v, G, aK, aL, aM, aN, aO, aP, aQ, r, aR, aS, ah, w, aT int32
	var V, x, aU, W, ai, aV, aW, X, aj, aX, aY, Y, ak, aZ, a0, al int32
	var H, a1, Z, am, c, d, s, a2, I, f, y, o, aa, a3, a4, J int32
	var K, a5, an, a6, a7, ao, ap, a8, aq, g, h, e, a9, ba, L, N int32
	var bb, ar, bc, bd, as, at, au, be, av, k, l, n, j, bf, bg, O int32
	var P, bh, bi, bj, Q, z, R, S, T, bk, bl, U, bm, bn, bo, ab int32
	var ac, aw, ax, ay, bp, bq, ad, ae, br, bs, bt, A, B, C, D, E int32
	var F, bu, bv, bw, bx, by, bz, t, bA, bB, bC int32
	p = 0
	az = m.G1
	if az == 2 {
		goto g
	}
	b = l0
	u = l1
	af = p
	ag = p
	v = p
	G = p
h:
	aK = m.G1
	if aK == 2 {
		goto i
	}
	r = p
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	c = u
	d = af
	s = ag
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	f = s
	y = v
	o = G
	aa = p
n:
	a3 = m.G1
	if a3 == 0 {
		goto o
	}
	J = b
	K = c
p:
	a5 = m.G1
	an = 0
	if base.B2i32(a5 == an)|base.B2i32(r == an) != 0 {
		goto q
	}
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	ao = J
	ap = K
t:
	a8 = m.G1
	if a8 != 0 {
		goto u
	}
	aq = 25309112
v:
	g = ao
	h = ap
	e = aq
a:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
	L = g
	N = h
x:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(r == 1) != 0 {
		goto y
	}
z:
	bd = m.G1
	if bd == 0 {
		goto A
	}
	as = L
	at = N
	au = e
B:
	be = m.G1
	if be != 0 {
		goto C
	}
	av = 25316777
D:
	k = as
	l = at
	n = au
	j = av
b:
	bf = m.G1
	if bf == 0 {
		goto E
	}
	O = k
	P = l
F:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(r == 2) != 0 {
		goto G
	}
H:
	bj = m.G1
	if bj == 0 {
		goto I
	}
	Q = O
	z = P
	R = n
	S = j
	T = o
d:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	U = Q
K:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(r == 3) != 0 {
		goto L
	}
M:
	bo = m.G1
	if bo == 0 {
		goto N
	}
	ab = U
	ac = z
	aw = R
	ax = S
	ay = T
O:
	bp = m.G1
	if bp == 0 {
		goto P
	}
	ad = ab
	ae = ac
Q:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(r == 4) != 0 {
		goto R
	}
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
	m.StepsLeft = i
	return
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	b = aE
	u = aF
	af = aG
	ag = aH
	v = aI
	G = aJ
	goto h
c:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = F
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(t))) = A
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = E
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 24
	m.StepsLeft = i
	return
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	r = aQ
	goto j
k:
	aS = m.G0
	ah = aS - 80
	m.G0 = ah
	w = 0
	aT = m.G0
	V = aT - 16
	if 174 < uint32(u) {
		goto U
	}
	x = u
V:
	if x == 0 {
		Z = w
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(aU) <= uint32(x) {
		Z = w
		goto e
	}
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = W
	ai = W + 20
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(W+16))))
	if aV&1 == 0 {
		goto W
	}
	X = ai
X:
	aj = int32(uint32(x) >> 9)
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(aX) <= uint32(aj) {
		H = w
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(aY+aj<<2)))
	if Y == 0 {
		H = w
		goto f
	}
	ak = Y + 20
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y+16))))
	if aZ&1 == 0 {
		goto Y
	}
	al = ak
Z:
	H = al + x&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = V + 12
	if H == 0 {
		goto aa
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H+4)))
	Z = a1
e:
	am = Z
ab:
	c = am
	d = ah
	s = base.B2i32(b == w)
	goto l
U:
	x = int32(uint32(u) >> 4)
	goto V
W:
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	X = aW
	goto X
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = a0
	goto Z
aa:
	am = 0
	goto ab
m:
	if s != 0 {
		Q = b
		z = c
		R = s
		S = v
		T = G
		goto d
	}
	if b&3 != 0 {
		Q = b
		z = c
		R = s
		S = v
		T = G
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I == 0 {
		ab = b
		ac = c
		aw = s
		ax = v
		ay = I
		goto O
	}
	f = 25308255
	y = 25320800
	o = I
	aa = I & 31
	goto n
o:
	switch aa {
	case 0:
		k = b
		l = c
		n = f
		j = y
		goto b
	case 1:
		g = b
		h = c
		e = f
		goto a
	case 2:
		ao = b
		ap = c
		goto t
	case 3:
		goto ac
	case 4:
		goto ad
	case 5:
		goto ae
	case 6:
		goto af
	case 7:
		goto ag
	case 8:
		goto ah
	case 9:
		goto ai
	case 10:
		goto aj
	case 11:
		goto ak
	case 12:
		goto al
	case 13:
		goto am
	case 14:
		goto an
	case 15:
		goto ao
	default:
	case 17:
		as = b
		at = c
		au = f
		goto B
	case 18:
		goto ap
	case 19:
		goto aq
	case 20:
		goto ar
	case 21:
		goto as
	case 22:
		goto at
	case 26:
		goto au
	case 27:
		goto av
	case 28:
		goto aw
	case 29:
		goto ax
	case 30:
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = o
	a4 = *(*int32)(unsafe.Add(a, _consts[96]))
	J = a4
	K = d + 32
	goto p
ay:
	k = b
	l = c
	n = f
	j = 25327300
	goto b
ax:
	k = b
	l = c
	n = f
	j = 25321646
	goto b
aw:
	k = b
	l = c
	n = f
	j = 25309168
	goto b
av:
	k = b
	l = c
	n = f
	j = 25322231
	goto b
at:
	k = b
	l = c
	n = f
	j = 25319514
	goto b
au:
	k = b
	l = c
	n = f
	j = 25313656
	goto b
as:
	k = b
	l = c
	n = f
	j = 25316170
	goto b
ar:
	k = b
	l = c
	n = f
	j = 25316400
	goto b
aq:
	k = b
	l = c
	n = f
	j = 25320404
	goto b
ap:
	k = b
	l = c
	n = f
	j = 25320035
	goto b
ao:
	g = b
	h = c
	e = 25317503
	goto a
an:
	g = b
	h = c
	e = 25305155
	goto a
am:
	g = b
	h = c
	e = 25318269
	goto a
al:
	g = b
	h = c
	e = 25328769
	goto a
ak:
	g = b
	h = c
	e = 25321354
	goto a
aj:
	g = b
	h = c
	e = 25316179
	goto a
ai:
	g = b
	h = c
	e = 25308131
	goto a
ah:
	g = b
	h = c
	e = 25318237
	goto a
ag:
	g = b
	h = c
	e = 25304865
	goto a
af:
	g = b
	h = c
	e = 25313339
	goto a
ae:
	g = b
	h = c
	e = 25318649
	goto a
ad:
	g = b
	h = c
	e = 25308271
	goto a
ac:
	g = b
	h = c
	e = 25321277
	goto a
q:
	m.StepsLeft = i - 1
	Fn5083(m, J, 25350356, K)
	a = m.M
	i = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		A = J
		B = K
		C = f
		D = y
		E = o
		F = 0
		goto c
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aq = f
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = o
	ba = *(*int32)(unsafe.Add(a, _consts[96]))
	L = ba
	N = d - -64
	goto x
y:
	m.StepsLeft = i - 1
	Fn5083(m, L, 25350236, N)
	a = m.M
	i = m.StepsLeft
	ar = 1
	bc = m.G1
	if bc == ar {
		A = L
		B = N
		C = e
		D = y
		E = o
		F = ar
		goto c
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	av = y
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = o
	bg = *(*int32)(unsafe.Add(a, _consts[96]))
	O = bg
	P = d + 48
	goto F
G:
	m.StepsLeft = i - 1
	Fn5083(m, O, 25350294, P)
	a = m.M
	i = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		A = O
		B = P
		C = n
		D = j
		E = o
		F = 2
		goto c
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	bl = *(*int32)(unsafe.Add(a, _consts[96]))
	U = bl
	goto K
L:
	m.StepsLeft = i - 1
	Fn5083(m, U, 25355239, d)
	a = m.M
	i = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		A = U
		B = z
		C = R
		D = S
		E = T
		F = 3
		goto c
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab
	bq = *(*int32)(unsafe.Add(a, _consts[96]))
	ad = bq
	ae = d + 16
	goto Q
R:
	m.StepsLeft = i - 1
	Fn5083(m, ad, 25355296, ae)
	a = m.M
	i = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		A = ad
		B = ae
		C = aw
		D = ax
		E = ay
		F = 4
		goto c
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11100(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bB, bC, bD, bE, bF, u, bG, bH, bI, bJ, bK, bL, P, ah, aO int32
	var aP, ai, d, bM, bN, bO, bP, bQ, bR, bS, v, bT, bU, aj, Q, e int32
	var bV, h, bW, C, aQ, l, bX, bY, aR, bZ, ak, aS, R, f, b0, b1 int32
	var S, aT, T, U, V, D, b2, aU, i, b3, b4, al, b5, c, n, W int32
	var am, b6, g, aV, X, aW, E, an, aX, Y, b7, aY, aZ, b8, a0, a1 int32
	var b9, a2, ca, a3, ao, a4, a5, ap, aq, a6, a7, a8, cb, a9, j, cc int32
	var F, ba, G, bb, cd, ar, bc, Z, o, as, aa, at, ab, ac, ce, H int32
	var cf, bd, cg, be, bf, au, bg, bh, bi, ch, p, q, r, s, t, ci int32
	var bj, bk, cj, ck, cl, cm, cn, av, co, cp, cq, ad, aw, ax, cr, cs int32
	var ct, cu, cv, cw, cx, ay, cy, bl, cz, cA, az, cB, bm, cC, cD, bn int32
	var bo, cE, cF, cG, cH, cI, cJ, aA, cK, cL, cM, cN, cO, ae, aB, aC int32
	var aD, aE, cP, bp, cQ, cR, cS, cT, cU, bq, cV, cW, aF, br, cX, cY int32
	var cZ, c0, c1, c2, c3, bs, c4, c5, af, c6, aG, aH, c7, bt, c8, c9 int32
	var da, db, dc, dd, de, df, bu, dg, dh, di, dj, dk, w, x, y, z int32
	var A, dl, bv, bw, dm, dn, do, dp, dq, aI, dr, ds, dt, ag, aJ, aK int32
	var du, dv, dw, dx, dy, dz, dA, aL, dB, bx, dC, dD, aM, dE, by, dF int32
	var dG, bz, bA, dH, dI, dJ, dK, dL, dM, aN, dN, dO, dP, dQ, dR, I int32
	var J, K, L, N, O, dS, dT, dU, dV, dW, dX, B, dY, dZ, d0 int32
	k = 0
	bB = m.G1
	if bB == 2 {
		goto f
	}
	P = l0
	ah = l1
	aO = k
	aP = k
	ai = k
	d = k
g:
	bM = m.G1
	if bM == 2 {
		goto h
	}
	v = k
i:
	bT = m.G1
	if bT == 0 {
		goto j
	}
	Q = aO
	e = aP
k:
	bV = m.G1
	if bV == 0 {
		goto l
	}
	T = P
	U = ah
	V = Q
	D = ai
m:
	b2 = m.G1
	aU = 0
	if base.B2i32(b2 == aU)|base.B2i32(v == aU) != 0 {
		goto n
	}
	al = U
o:
	b5 = m.G1
	if b5 == 0 {
		bf = T
		au = al
		bg = V
		bh = D
		bi = d
		goto p
	}
	c = T
	n = al
	W = V
	am = D
q:
	b6 = m.G1
	if b6 == 0 {
		goto r
	}
	aa = n
	at = W
	ab = am
	ac = d
s:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
	be = aa
u:
	bf = c
	au = be
	bg = at
	bh = ab
	bi = ac
p:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	p = bf
	q = au
	r = bg
	s = bh
	t = bi
a:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(v == 2) != 0 {
		goto w
	}
x:
	cO = m.G1
	if cO == 0 {
		goto y
	}
	ae = p
	aB = q
	aC = r
	aD = s
	aE = t
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(v == 3) != 0 {
		goto A
	}
B:
	dk = m.G1
	if dk == 0 {
		goto C
	}
	w = ae
	x = aB
	y = aC
	z = aD
	A = aE
b:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(v == 4) != 0 {
		goto D
	}
E:
	dR = m.G1
	if dR == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 24
	bF = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	P = bG
	ah = bL
	aO = bH
	aP = bI
	ai = bJ
	d = bK
	goto g
c:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = O
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(B))) = I
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = N
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 24
	m.StepsLeft = b
	return 0
h:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	v = bS
	goto i
j:
	bU = m.G0
	aj = bU - 16
	m.G0 = aj
	Q = aj
	e = aj
	goto k
l:
	if P != 0 {
		c = P
		n = ah
		W = Q
		am = ai
		goto q
	}
	h = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = h
	bW = *(*int32)(unsafe.Add(a, uint32(h+8)))
	C = *(*int32)(unsafe.Add(a, uint32(bW+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	l = aQ & 2147418113
	bX = base.B2i32(l == 858980353)
	if l == 858980353 {
		p = bX
		q = C
		r = l
		s = h
		t = d
		goto a
	}
	bY = base.B2i32(l == 1145307137)
	if l == 1145307137 {
		p = bY
		q = C
		r = l
		s = h
		t = d
		goto a
	}
	if aQ&2 == 0 {
		goto G
	}
	R = C
	f = l
H:
	b0 = base.B2i32(f == 858980353)
	if f == 858980353 {
		p = b0
		q = R
		r = f
		s = h
		t = d
		goto a
	}
	b1 = base.B2i32(f == 1145307137)
	if f == 1145307137 {
		p = b1
		q = R
		r = f
		s = h
		t = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(R-4)))
	aT = base.B2i32(S == 0)
	if S == 0 {
		p = aT
		q = S
		r = f
		s = h
		t = d
		goto a
	}
	T = aT
	U = S
	V = f
	D = h
	goto m
G:
	aR = C
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aR-4)))
	ak = bZ & -4
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aS&2 == 0 {
		aR = ak
		goto I
	}
	R = ak
	f = aS & 2147418113
	goto H
n:
	i = 0
	m.StepsLeft = b - 1
	b3 = Fn11097(m, D, U, i, i, i, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		I = T
		J = U
		K = V
		L = D
		N = d
		O = i
		goto c
	}
	al = b3
	goto o
r:
	if 1073741824 <= uint32(c) {
		ae = c
		aB = n
		aC = W
		aD = am
		aE = d
		goto z
	}
	g = W - (c<<2+15)&-16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	aV = c & 3
	if uint32(c) < 4 {
		goto J
	}
	X = 0
	aW = k
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = n + X
	an = 4
	aX = E + an
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aX
	Y = X + g
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = b7
	aY = 8
	aZ = E + aY
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aZ
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(Y+an))) = b8
	a0 = 12
	a1 = E + a0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a1
	b9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(Y+aY))) = b9
	a2 = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E + a2
	ca = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(Y+a0))) = ca
	a3 = X + a2
	ao = aW + an
	if c&1073741820 != ao {
		X = a3
		aW = ao
		goto K
	}
	if aV == 0 {
		goto L
	}
	a4 = n + a3
	a5 = ao
M:
	ap = a4
	aq = g + a5<<2
	a6 = aV
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 4
	a8 = ap + a7
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a8
	cb = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = cb
	a9 = a6 - 1
	if a9 != 0 {
		ap = a8
		aq = aq + a7
		a6 = a9
		goto N
	}
L:
	j = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	cc = *(*int32)(unsafe.Add(a, uint32(j+8)))
	F = *(*int32)(unsafe.Add(a, uint32(cc+16)))
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ba & 2147418113
	if G == 858980353 {
		w = c
		x = F
		y = G
		z = j
		A = g
		goto b
	}
	if G == 1145307137 {
		w = c
		x = F
		y = G
		z = j
		A = g
		goto b
	}
	if ba&2 == 0 {
		goto O
	}
	Z = F
	o = G
P:
	if o == 858980353 {
		w = c
		x = Z
		y = o
		z = j
		A = g
		goto b
	}
	if o == 1145307137 {
		w = c
		x = Z
		y = o
		z = j
		A = g
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(Z-4)))
	if as == 0 {
		w = c
		x = as
		y = o
		z = j
		A = g
		goto b
	}
	aa = as
	at = o
	ab = j
	ac = g
	goto s
J:
	a4 = n
	a5 = k
	goto M
O:
	bb = F
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(bb-4)))
	ar = cd & -4
	bc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bc&2 == 0 {
		bb = ar
		goto Q
	}
	Z = ar
	o = bc & 2147418113
	goto P
t:
	H = 0
	m.StepsLeft = b - 1
	cf = Fn11097(m, ab, aa, c, ac, H, H, H, H, H)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cg = m.G1
	if cg == bd {
		I = c
		J = aa
		K = at
		L = ab
		N = ac
		O = bd
		goto c
	}
	be = cf
	goto u
v:
	m.G0 = e + 16
	m.StepsLeft = b
	return au
w:
	bj = 2
	bk = 0
	cj = m.G1
	if cj == bj {
		goto R
	}
	ad = 25235675
	aw = bj
	ax = bk
S:
	cr = m.G1
	if cr == 2 {
		goto T
	}
	ay = bk
U:
	cy = m.G1
	bl = 0
	if base.B2i32(cy == bl)|base.B2i32(ay == bl) != 0 {
		goto V
	}
	az = ad
W:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(ay == 1) != 0 {
		goto X
	}
Y:
	cD = m.G1
	if cD == 0 {
		goto Z
	}
aa:
	cN = m.G1
	if cN == 1 {
		I = p
		J = q
		K = r
		L = s
		N = t
		O = 2
		goto c
	}
	goto x
R:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 12
	cn = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(av)))
	cp = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ad = co
	aw = cp
	ax = cq
	goto S
d:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bo
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bn
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ax
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	goto aa
T:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	ay = cx
	goto U
V:
	m.StepsLeft = b - 1
	cz = Fn11197(m, ad, aw, ax)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		bn = ad
		bo = 0
		goto d
	}
	az = cz
	goto W
X:
	m.StepsLeft = b - 1
	Fn5257(m, az)
	a = m.M
	b = m.StepsLeft
	bm = 1
	cC = m.G1
	if cC == bm {
		bn = az
		bo = bm
		goto d
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bp = 0
	cQ = m.G1
	if cQ == 2 {
		goto ab
	}
	aF = 4
	br = bp
ac:
	cX = m.G1
	if cX == 2 {
		goto ad
	}
	bs = bp
ae:
	c4 = m.G1
	if c4 == 0 {
		goto af
	}
	aG = aF
	aH = br
ag:
	c7 = m.G1
	bt = 0
	if base.B2i32(c7 == bt)|base.B2i32(bs == bt) != 0 {
		goto ah
	}
ai:
	c9 = m.G1
	if c9 == 0 {
		goto aj
	}
ak:
	dj = m.G1
	if dj == 1 {
		I = ae
		J = aB
		K = aC
		L = aD
		N = aE
		O = 3
		goto c
	}
	goto B
ab:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(bq)))
	cW = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	aF = cV
	br = cW
	goto ac
al:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aG
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aH
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	goto ak
ad:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	bs = c3
	goto ae
af:
	c5 = m.G0
	af = c5 - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af))) = aF
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae
	c6 = *(*int32)(unsafe.Add(a, _consts[48]))
	aG = c6
	aH = af
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5083(m, aG, 25350601, aH)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto al
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bv = 2
	bw = 0
	dm = m.G1
	if dm == bv {
		goto am
	}
	ag = 25235675
	aJ = bv
	aK = bw
an:
	du = m.G1
	if du == 2 {
		goto ao
	}
	aL = bw
ap:
	dB = m.G1
	bx = 0
	if base.B2i32(dB == bx)|base.B2i32(aL == bx) != 0 {
		goto aq
	}
	aM = ag
ar:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(aL == 1) != 0 {
		goto as
	}
at:
	dG = m.G1
	if dG == 0 {
		goto au
	}
av:
	dQ = m.G1
	if dQ == 1 {
		I = w
		J = x
		K = y
		L = z
		N = A
		O = 4
		goto c
	}
	goto E
am:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 12
	dq = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(aI)))
	ds = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ag = dr
	aJ = ds
	aK = dt
	goto an
e:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = bA
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bz
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aK
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	goto av
ao:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	aL = dA
	goto ap
aq:
	m.StepsLeft = b - 1
	dC = Fn11197(m, ag, aJ, aK)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		bz = ag
		bA = 0
		goto e
	}
	aM = dC
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5257(m, aM)
	a = m.M
	b = m.StepsLeft
	by = 1
	dF = m.G1
	if dF == by {
		bz = aM
		bA = by
		goto e
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, cR, cS, cT, cU, cV, p, cW, cX, cY, cZ, c0, c1, c2, c3, F int32
	var d, y, O, s, bn, bo, n, c4, c5, c6, c7, c8, c9, da, f, db int32
	var dc, aA, dd, bp, aB, bq, de, df, c, e, dg, P, dh, br, bs, di int32
	var dj, aC, dk, t, dl, dm, Q, dn, aD, do, dp, dq, dr, ds, bt, dt int32
	var du, R, bu, dv, dw, dx, dy, dz, dA, dB, bv, dC, bw, u, bx, dD int32
	var dE, dF, by, dG, dH, aE, dI, bz, dJ, dK, dL, dM, dN, dO, dP, bA int32
	var dQ, dR, dS, bB, bC, dT, bD, dU, S, dV, T, bE, aF, G, U, dW int32
	var dX, dY, aG, dZ, V, aH, bF, d0, bG, bH, bI, bJ, aI, z, A, d1 int32
	var aJ, d2, W, d3, aK, d4, d5, d6, d7, d8, bK, d9, ea, X, bL, eb int32
	var ec, ed, ee, ef, eg, eh, bM, ei, bN, v, bO, ej, ek, el, bP, em int32
	var en, aL, eo, bQ, ep, eq, er, es, et, eu, ev, bR, ew, ex, ey, bS int32
	var ez, bT, eA, Y, bU, bV, bW, Z, aa, ab, ac, eB, H, eC, eD, eE int32
	var eF, eG, aM, eH, eI, eJ, bX, bY, bZ, eK, eL, eM, eN, eO, eP, eQ int32
	var ad, eR, eS, aN, ae, eT, eU, b0, b1, af, ag, b2, B, eV, ah, eW int32
	var eX, aO, I, eY, b3, eZ, e0, ai, e1, e2, aj, aP, e3, e4, b4, e5 int32
	var ak, e6, e7, e8, aQ, e9, al, fa, fb, b5, b6, fc, aR, aS, aT, fd int32
	var fe, ff, fg, fh, fi, aU, fj, fk, fl, b7, fm, aV, fn, b8, b9, C int32
	var D, fo, fp, J, aW, ca, fq, cb, cc, q, aX, fr, cd, am, ce, cf int32
	var cg, ch, ci, an, fs, aY, ao, ft, cj, fu, ck, fv, aZ, fw, cl, w int32
	var K, fx, cm, fy, fz, ap, fA, cn, fB, fC, o, aq, ar, as, at, a0 int32
	var a1, E, fD, co, cp, fE, fF, L, fG, au, fH, a2, fI, fJ, fK, fL int32
	var fM, cq, fN, fO, av, cr, fP, fQ, fR, fS, fT, fU, fV, cs, fW, ct int32
	var x, cu, fX, fY, fZ, cv, f0, f1, a3, f2, cw, f3, f4, f5, f6, f7 int32
	var f8, f9, cx, ga, gb, gc, cy, gd, cz, ge, gf, aw, gg, gh, gi, cA int32
	var a4, cB, cC, cD, cE, gj, ax, a5, a6, a7, a8, gk, a9, gl, gm, gn int32
	var gp, gq, ba, gr, gs, gt, ay, bb, bc, gu, gv, gw, gx, gy, gz, gA int32
	var bd, gB, cF, gC, gD, be, gE, cG, gF, gG, cH, cI, gH, gI, gJ, gK int32
	var gL, gM, bf, gN, gO, gP, gQ, gR, bg, cJ, cK, cL, cM, gS, gT, gU int32
	var gV, gW, gX, bh, gY, gZ, g0, az, bi, bj, g1, g2, g3, g4, g5, g6 int32
	var g7, bk, g8, cN, g9, ha, bl, hb, cO, hc, hd, cP, cQ, he, hf, hg int32
	var hh, hi, hj, bm, hk, hl, hm, hn, ho, g, h, i, j, k, l, hp int32
	var hq, hr, hs, ht, hu, r, hv, hw, hx int32
	N = 0
	cR = m.G1
	if cR == 2 {
		goto s
	}
	F = l0
	d = l1
	y = l2
	O = l3
	s = l4
	bn = N
	bo = N
	n = N
t:
	c4 = m.G1
	if c4 == 2 {
		goto u
	}
	f = N
v:
	db = m.G1
	if db == 0 {
		goto w
	}
	c = bn
	e = bo
x:
	dg = m.G1
	if dg == 0 {
		goto y
	}
	P = F
z:
	dh = m.G1
	br = 0
	if base.B2i32(dh == br)|base.B2i32(f == br) != 0 {
		goto A
	}
	aC = P
B:
	dk = m.G1
	if dk == 0 {
		a4 = aC
		cB = d
		cC = s
		cD = e
		cE = n
		goto C
	}
	t = aC
D:
	dl = m.G1
	if dl == 0 {
		goto E
	}
	Q = s
F:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
	bD = Q
H:
	dU = m.G1
	if dU != 0 {
		goto I
	}
	S = base.B2i32(uint32(t) < 3)
J:
	dV = m.G1
	if dV == 0 {
		goto K
	}
	G = t
	U = S
L:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
	aG = n
N:
	dZ = m.G1
	if dZ == 0 {
		aI = G
		z = U
		A = aG
		goto h
	}
	V = G
	aH = U
	bF = aG
O:
	d0 = m.G1
	if d0 == 0 {
		goto P
	}
	bI = V
	bJ = bF
Q:
	aI = bI
	z = aH
	A = bJ
h:
	d1 = m.G1
	if d1 == 0 {
		goto R
	}
	W = aI
S:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 3) != 0 {
		goto T
	}
	bT = W
U:
	eA = m.G1
	if eA == 0 {
		goto V
	}
	bV = bT
	bW = e
W:
	Z = bV
	aa = z
	ab = bW
	ac = A
i:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
	aV = ab
Y:
	fn = m.G1
	if fn == 0 {
		goto Z
	}
aa:
	b8 = Z
	b9 = aa
	C = aV
	D = ac
ab:
	fo = m.G1
	if fo == 0 {
		goto ac
	}
	a0 = b8
	a1 = d
	E = b9
ad:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(f == 5) != 0 {
		goto ae
	}
	L = a0
af:
	fG = m.G1
	if fG != 0 {
		goto ag
	}
	au = c + 24
ah:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
	cz = au
aj:
	ge = m.G1
	if ge == 0 {
		goto ak
	}
	aw = cz
al:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(f == 7) != 0 {
		goto am
	}
	cA = L
an:
	a4 = cA
	cB = aw
	cC = E
	cD = C
	cE = D
C:
	gj = m.G1
	if gj == 0 {
		goto ao
	}
	ax = a4
	a5 = cB
	a6 = cC
	a7 = cD
	a8 = cE
ap:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
ar:
	gR = m.G1
	if gR == 0 {
		goto as
	}
	bg = ax
	cJ = a5
	cK = a6
	cL = a7
	cM = a8
at:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
av:
	ho = m.G1
	if ho == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 32
	cV = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	cX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = cW
	d = c3
	y = cX
	O = cY
	s = cZ
	bn = c0
	bo = c1
	n = c2
	goto t
a:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = l
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = k
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 32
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
	f = da
	goto v
w:
	dc = m.G0
	aA = dc - 32
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = y
	dd = m.G0
	bp = 16
	aB = dd - bp
	m.G0 = aB
	m.StepsLeft = b - 1
	bq = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bq
	de = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	m.StepsLeft = b - 1
	df = Fn10846(m, de)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + bp
	c = aA
	e = base.B2i32(base.B2i32(df != 0) == 0)
	goto x
y:
	if e != 0 {
		t = F
		goto D
	}
	if F != 0 {
		ax = F
		a5 = d
		a6 = s
		a7 = e
		a8 = n
		goto ap
	}
	P = c + 20
	goto z
A:
	bs = 1
	m.StepsLeft = b - 1
	di = Fn11123(m, y, O, bs, P, s)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == bs {
		g = P
		h = d
		i = s
		j = e
		k = n
		l = 0
		goto a
	}
	aC = di
	goto B
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	if uint32(t-4) <= 4294967292 {
		bg = t
		cJ = d
		cK = s
		cL = e
		cM = n
		goto at
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dm
	Q = c + 12
	goto F
G:
	aD = 0
	do = m.G1
	if do == 2 {
		goto ax
	}
	R = Q
	bu = aD
ay:
	dv = m.G1
	if dv == 2 {
		goto az
	}
	bv = aD
aA:
	dC = m.G1
	if dC == 0 {
		goto aB
	}
	u = bu
	bx = aD
aC:
	dD = m.G1
	if dD == 0 {
		goto aD
	}
aE:
	dF = m.G1
	by = 0
	if base.B2i32(dF == by)|base.B2i32(bv == by) != 0 {
		goto aF
	}
	aE = u
aG:
	dI = m.G1
	if dI == 0 {
		goto aH
	}
aI:
	bz = aE
aJ:
	dJ = m.G1
	if dJ == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bC = 1
	dT = m.G1
	if dT == bC {
		g = t
		h = d
		i = Q
		j = e
		k = n
		l = bC
		goto a
	}
	bD = bB
	goto H
ax:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(bt)))
	du = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	R = dt
	bu = du
	goto ay
aL:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = R
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = u
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	bB = 0
	goto j
az:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bv = dB
	goto aA
aB:
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	u = bw
	bx = base.B2i32(bw == 0)
	goto aC
aD:
	if bx != 0 {
		goto k
	}
	if u&3 != 0 {
		goto k
	}
	dE = *(*int32)(unsafe.Add(a, uint32(u)))
	if dE&31 == 5 {
		bz = u
		goto aJ
	}
k:
	goto aE
aF:
	m.StepsLeft = b - 1
	dG = Fn7683(m, u, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto aL
	}
	aE = dG
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(R))) = aE
	goto aI
aK:
	bB = bz
	goto j
I:
	S = bD
	goto J
K:
	if S != 0 {
		V = t
		aH = S
		bF = n
		goto O
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bE = 0
	aF = base.B2i32(T&1 == bE)
	if aF != bE {
		G = T
		U = aF
		goto L
	}
	aI = T
	z = aF
	A = T >> 1
	goto h
M:
	m.StepsLeft = b - 1
	dX = Fn7468(m, G)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		g = G
		h = d
		i = U
		j = e
		k = n
		l = 2
		goto a
	}
	aG = dX
	goto N
P:
	bG = 1
	bH = base.B2i32(V != 2)
	if V != 2 {
		Z = bH
		aa = aH
		ab = e
		ac = bG
		goto i
	}
	bI = bH
	bJ = bG
	goto Q
R:
	aJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aJ
	d2 = base.B2i32(aJ == 2)
	if aJ == 2 {
		Z = d2
		aa = z
		ab = e
		ac = A
		goto i
	}
	W = c + 16
	goto S
T:
	aK = 0
	d4 = m.G1
	if d4 == 2 {
		goto aM
	}
	X = W
	bL = aK
aN:
	eb = m.G1
	if eb == 2 {
		goto aO
	}
	bM = aK
aP:
	ei = m.G1
	if ei == 0 {
		goto aQ
	}
	v = bL
	bO = aK
aR:
	ej = m.G1
	if ej == 0 {
		goto aS
	}
aT:
	el = m.G1
	bP = 0
	if base.B2i32(el == bP)|base.B2i32(bM == bP) != 0 {
		goto aU
	}
	aL = v
aV:
	eo = m.G1
	if eo == 0 {
		goto aW
	}
aX:
	bQ = aL
aY:
	ep = m.G1
	if ep == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ez = m.G1
	if ez == 1 {
		g = W
		h = d
		i = z
		j = e
		k = A
		l = 3
		goto a
	}
	bT = bS
	goto U
aM:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 8
	d8 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	ea = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	X = d9
	bL = ea
	goto aN
a0:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = X
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = v
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 8
	bS = 0
	goto l
aO:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bM = eh
	goto aP
aQ:
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	v = bN
	bO = base.B2i32(bN == 0)
	goto aR
aS:
	if bO != 0 {
		goto m
	}
	if v&3 != 0 {
		goto m
	}
	ek = *(*int32)(unsafe.Add(a, uint32(v)))
	if ek&31 == 5 {
		bQ = v
		goto aY
	}
m:
	goto aT
aU:
	m.StepsLeft = b - 1
	em = Fn7683(m, v, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto a0
	}
	aL = em
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(X))) = aL
	goto aX
aZ:
	bS = bQ
	goto l
V:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bU = base.B2i32(Y != 2)
	if Y != 2 {
		b8 = bU
		b9 = z
		C = Y
		D = A
		goto ab
	}
	bV = bU
	bW = Y
	goto W
X:
	H = 0
	eC = m.G1
	if eC == 2 {
		goto a1
	}
	bX = H
	bY = H
	bZ = H
a2:
	eK = m.G1
	if eK == 2 {
		goto a3
	}
	ad = H
a4:
	eR = m.G1
	if eR == 0 {
		goto a5
	}
	af = bX
	ag = bY
	b2 = H
	B = bZ
a6:
	eV = m.G1
	if eV == 0 {
		goto a7
	}
	I = af
a8:
	eY = m.G1
	b3 = 0
	if base.B2i32(eY == b3)|base.B2i32(ad == b3) != 0 {
		goto a9
	}
	ai = ag
ba:
	e1 = m.G1
	if e1 == 0 {
		goto bb
	}
	aP = I
bc:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(ad == 1) != 0 {
		goto bd
	}
	ak = aP
be:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(ad == 2) != 0 {
		goto bf
	}
	aQ = ak
bg:
	e9 = m.G1
	if e9 == 0 {
		b6 = aQ
		goto bh
	}
	al = aQ
c:
	fa = m.G1
	if fa == 0 {
		goto bi
	}
	b5 = al
bj:
	b6 = b5
bh:
	fc = m.G1
	if fc == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fm = m.G1
	if fm == 1 {
		g = Z
		h = d
		i = aa
		j = ab
		k = ac
		l = 4
		goto a
	}
	aV = b7
	goto Y
a1:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 12
	eG = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(aM)))
	eI = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	bX = eH
	bY = eJ
	bZ = eI
	goto a2
d:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = aT
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aR
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aS
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 12
	b7 = 0
	goto n
a3:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	ad = eQ
	goto a4
a5:
	eS = m.G0
	aN = eS - 16
	m.G0 = aN
	ae = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ae
	eT = *(*int32)(unsafe.Add(a, uint32(ae)))
	eU = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	b0 = eT + eU<<2
	b1 = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	af = b1
	ag = b0
	b2 = base.B2i32(uint32(b0) <= uint32(b1))
	B = aN
	goto a6
a7:
	if b2 != 0 {
		al = af
		goto c
	}
	ah = af
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if eX&128 == 0 {
		goto bm
	}
	aO = ah + 28
	if uint32(aO) < uint32(ag) {
		ah = aO
		goto bl
	}
	al = aO
	goto c
bm:
	I = ah
	goto a8
a9:
	m.StepsLeft = b - 1
	eZ = Fn11441(m, I)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		aR = I
		aS = ag
		aT = 0
		goto d
	}
	ai = eZ
	goto ba
bb:
	e2 = *(*int32)(unsafe.Add(a, uint32(I+8)))
	m.StepsLeft = b - 1
	aj = Fn7170(m, e2)
	a = m.M
	b = m.StepsLeft
	if aj == 2 {
		al = aj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(B))) = aj
	aP = aj
	goto bc
bd:
	m.StepsLeft = b - 1
	e4 = Fn9431(m, 25359888, B)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	e5 = m.G1
	if e5 == b4 {
		aR = aP
		aS = ai
		aT = b4
		goto d
	}
	ak = e4
	goto be
bf:
	m.StepsLeft = b - 1
	e7 = Fn9537(m, ak)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		aR = ak
		aS = ai
		aT = 2
		goto d
	}
	aQ = e7
	goto bg
bi:
	fb = *(*int32)(unsafe.Add(a, _consts[97]))
	b5 = fb
	goto bj
bk:
	m.G0 = B + 16
	b7 = b6
	goto n
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aV
	goto aa
ac:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fp
	J = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	aW = *(*int32)(unsafe.Add(a, uint32(J+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if fq&128 != 0 {
		goto bn
	}
	ch = aW
	ci = J
	an = ca
bo:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if fs&2 == 0 {
		goto bp
	}
	cl = an
bq:
	w = 0
	K = *(*int32)(unsafe.Add(a, uint32(cl-8)))
	if K == w {
		o = w
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(K)))
	switch int32(uint32(fx)>>12)&31 - 1 {
	case 0:
		goto br
	case 1:
		goto bs
	default:
		o = w
	case 5:
		goto bt
	}
b:
	aq = o
e:
	ar = ch
	as = ci
	at = aq
f:
	a0 = ar
	a1 = as
	E = at
	goto ad
bn:
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	cc = *(*int32)(unsafe.Add(a, uint32(J+4)))
	q = aW + 44
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 0
	fr = base.B2i32(uint32(cb+cc<<2) <= uint32(q-16))
	if uint32(cb+cc<<2) <= uint32(q-16) {
		ar = q
		as = fr
		at = aX
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	am = *(*int32)(unsafe.Add(a, uint32(cd)))
	if am&128 != 0 {
		goto bv
	}
	cg = base.B2i32(q == 16)
	if q == 16 {
		ar = cg
		as = am
		at = aX
		goto f
	}
	ch = cg
	ci = am
	an = cd
	goto bo
bv:
	ce = q + 28
	cf = am & 2048
	if cf != 0 {
		q = ce
		goto bu
	}
	ar = ce
	as = cf
	at = aX
	goto f
bp:
	aY = an
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(aY-8)))
	if ao == 0 {
		goto g
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ao)))
	switch int32(uint32(ft)>>12)&31 - 1 {
	case 0:
		o = ao
		goto b
	default:
	case 5:
		goto bx
	}
g:
	fv = *(*int32)(unsafe.Add(a, uint32(aY-4)))
	aZ = fv & -4
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if fw&2 == 0 {
		aY = aZ
		goto bw
	}
	cl = aZ
	goto bq
bx:
	cj = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if fu&15 != 0 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj+12)))
	if ck != 0 {
		o = ck
		goto b
	}
	goto g
bs:
	ap = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if ap == 0 {
		o = w
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ap)))
	switch int32(uint32(fA)>>12)&31 - 1 {
	case 0:
		goto by
	default:
		o = w
		goto b
	case 5:
		goto bz
	}
br:
	aq = K
	goto e
bt:
	cm = *(*int32)(unsafe.Add(a, uint32(K+8)))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if fy&15 != 0 {
		o = w
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(cm+12)))
	aq = fz
	goto e
by:
	o = ap
	goto b
bz:
	cn = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if fB&15 != 0 {
		o = w
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cn+12)))
	aq = fC
	goto e
ae:
	co = 1
	cp = 0
	m.StepsLeft = b - 1
	fE = Fn10848(m, y, co, cp, E, cp, O)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == co {
		g = a0
		h = a1
		i = E
		j = C
		k = D
		l = 5
		goto a
	}
	L = fE
	goto af
ag:
	au = a1
	goto ah
ai:
	a2 = 0
	fI = m.G1
	if fI == 2 {
		goto bA
	}
	av = au
	cr = a2
bB:
	fP = m.G1
	if fP == 2 {
		goto bC
	}
	cs = a2
bD:
	fW = m.G1
	if fW == 0 {
		goto bE
	}
	x = cr
	cu = a2
bF:
	fX = m.G1
	if fX == 0 {
		goto bG
	}
bH:
	fZ = m.G1
	cv = 0
	if base.B2i32(fZ == cv)|base.B2i32(cs == cv) != 0 {
		goto bI
	}
	a3 = x
bJ:
	f2 = m.G1
	if f2 == 0 {
		goto bK
	}
bL:
	cw = a3
bM:
	f3 = m.G1
	if f3 == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gd = m.G1
	if gd == 1 {
		g = L
		h = au
		i = E
		j = C
		k = D
		l = 6
		goto a
	}
	cz = cy
	goto aj
bA:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 8
	fM = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(cq)))
	fO = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	av = fN
	cr = fO
	goto bB
bO:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = av
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = x
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 8
	cy = 0
	goto o
bC:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	cs = fV
	goto bD
bE:
	ct = *(*int32)(unsafe.Add(a, uint32(av)))
	x = ct
	cu = base.B2i32(ct == 0)
	goto bF
bG:
	if cu != 0 {
		goto p
	}
	if x&3 != 0 {
		goto p
	}
	fY = *(*int32)(unsafe.Add(a, uint32(x)))
	if fY&31 == 5 {
		cw = x
		goto bM
	}
p:
	goto bH
bI:
	m.StepsLeft = b - 1
	f0 = Fn7683(m, x, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		goto bO
	}
	a3 = f0
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(av))) = a3
	goto bL
bN:
	cy = cw
	goto o
ak:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aw = gf
	goto al
am:
	m.StepsLeft = b - 1
	gh = Fn11114(m, y, aw, L, C, D)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		g = L
		h = aw
		i = E
		j = C
		k = D
		l = 7
		goto a
	}
	cA = gh
	goto an
ao:
	m.G0 = c + 32
	m.StepsLeft = b
	return a4
aq:
	a9 = 0
	gl = m.G1
	if gl == 2 {
		goto bP
	}
	ay = ax
	bb = a9
	bc = a9
bQ:
	gu = m.G1
	if gu == 2 {
		goto bR
	}
	bd = a9
bS:
	gB = m.G1
	cF = 0
	if base.B2i32(gB == cF)|base.B2i32(bd == cF) != 0 {
		goto bT
	}
	be = ay
bU:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(bd == 1) != 0 {
		goto bV
	}
bW:
	gG = m.G1
	if gG == 0 {
		goto bX
	}
bY:
	gQ = m.G1
	if gQ == 1 {
		g = ax
		h = a5
		i = a6
		j = a7
		k = a8
		l = 8
		goto a
	}
	goto ar
bP:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 12
	gq = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(ba)))
	gs = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	ay = gr
	bb = gs
	bc = gt
	goto bQ
q:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = cI
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cH
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bc
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 12
	goto bY
bR:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	bd = gA
	goto bS
bT:
	m.StepsLeft = b - 1
	gC = Fn10865(m, ay, bb, bc)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		cH = ay
		cI = 0
		goto q
	}
	be = gC
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn5257(m, be)
	a = m.M
	b = m.StepsLeft
	cG = 1
	gF = m.G1
	if gF == cG {
		cH = be
		cI = cG
		goto q
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	gT = m.G1
	if gT == 2 {
		goto bZ
	}
	az = bg
	bi = 1
	bj = 3
b0:
	g1 = m.G1
	if g1 == 2 {
		goto b1
	}
	bk = 0
b2:
	g8 = m.G1
	cN = 0
	if base.B2i32(g8 == cN)|base.B2i32(bk == cN) != 0 {
		goto b3
	}
	bl = az
b4:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(bk == 1) != 0 {
		goto b5
	}
b6:
	hd = m.G1
	if hd == 0 {
		goto b7
	}
b8:
	hn = m.G1
	if hn == 1 {
		g = bg
		h = cJ
		i = cK
		j = cL
		k = cM
		l = 9
		goto a
	}
	goto av
bZ:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 12
	gX = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(bh)))
	gZ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	az = gY
	bi = gZ
	bj = g0
	goto b0
r:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = cQ
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = cP
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = bj
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 12
	goto b8
b1:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	bk = g7
	goto b2
b3:
	m.StepsLeft = b - 1
	g9 = Fn10865(m, az, bi, bj)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		cP = az
		cQ = 0
		goto r
	}
	bl = g9
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn5257(m, bl)
	a = m.M
	b = m.StepsLeft
	cO = 1
	hc = m.G1
	if hc == cO {
		cP = bl
		cQ = cO
		goto r
	}
	goto b6
b7:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11207(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, by, bz, bA, bB, bC, g, bD, bE, bF, bG, bH, bI, bJ, bK, e int32
	var P, Q, ay, C, az, aA, R, bL, bM, bN, bO, bP, bQ, bR, k, bS int32
	var bT, S, aB, bU, bV, D, l, T, bW, bX, aC, bY, bZ, h, U, i int32
	var b0, aD, aE, b1, b2, b3, b4, b5, V, b6, b7, b8, W, X, Y, b9 int32
	var ca, cb, cc, cd, ce, cf, aF, cg, E, ch, aG, ci, cj, aH, ck, cl int32
	var cm, cn, co, cp, cq, Z, cr, cs, ct, aI, cu, d, cv, F, cw, aa int32
	var G, cx, aJ, cy, cz, aK, cA, aL, aM, y, cB, cC, cD, aN, cE, aO int32
	var H, aP, aQ, cF, aR, ab, cG, cH, aS, z, cI, aT, n, aU, ac, ad int32
	var A, ae, o, aV, B, cJ, cK, aW, p, aX, aY, af, aZ, ag, a0, a1 int32
	var ah, ai, a2, a3, aj, ak, al, cL, I, cM, cN, cO, cP, cQ, J, cR int32
	var cS, cT, cU, q, a4, a5, a6, cV, cW, cX, cY, cZ, c0, c1, am, c2 int32
	var c3, r, a7, a8, a9, c4, ba, bb, c5, c6, c7, an, c, ao, K, c8 int32
	var bc, c9, da, ap, db, bd, be, dc, aq, ar, dd, bf, de, df, dg, dh int32
	var di, bg, bh, bi, dj, dk, dl, dm, dn, do, L, dp, dq, dr, bj, ds int32
	var as, dt, bk, at, au, av, aw, du, dv, N, dw, dx, dy, bl, bm, bn int32
	var bo, bp, dz, bq, dA, dB, dC, dD, dE, dF, dG, br, dH, dI, dJ, dK int32
	var dL, dM, dN, bs, dO, dP, bt, bu, ax, dQ, bv, bw, dR, dS, dT, dU int32
	var dV, dW, dX, bx, dY, dZ, d0, d1, d2, d3, d4, s, t, u, v, w int32
	var x, d5, d6, d7, d8, d9, ea, j, eb, ec, ed int32
	var O int64
	f = 0
	by = m.G1
	if by == 2 {
		goto g
	}
	e = l0
	P = l1
	Q = f
	ay = f
	C = f
	az = f
	aA = f
	R = f
h:
	bL = m.G1
	if bL == 2 {
		goto i
	}
	k = f
j:
	bS = m.G1
	if bS == 0 {
		goto k
	}
	D = ay
	l = az
	T = aA
l:
	bW = m.G1
	if bW == 0 {
		goto m
	}
	h = Q
	U = D
	i = R
n:
	b0 = m.G1
	aD = 0
	if base.B2i32(b0 == aD)|base.B2i32(k == aD) != 0 {
		goto o
	}
	d = C
p:
	cv = m.G1
	if cv != 0 {
		goto q
	}
	F = base.B2i32(h == 0)
r:
	cw = m.G1
	if cw == 0 {
		goto s
	}
	G = F
t:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	cz = m.G1
	if cz == 0 {
		y = G
		goto b
	}
	aK = G
w:
	cA = m.G1
	if cA == 0 {
		goto x
	}
	aM = aK
y:
	y = aM
b:
	cB = m.G1
	cC = m.G1
	if cC != 0 {
		goto z
	}
	cD = 2
	*(*uint8)(unsafe.Add(a, uint32(d+16))) = uint8(cD)
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aN
	cE = *(*int32)(unsafe.Add(a, uint32(l+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(cE+156)))
	H = aO
	aP = base.B2i32(aO == aN)
A:
	if aP != 0 {
		goto B
	}
	aQ = 1
C:
	if aQ != 0 {
		goto D
	}
	z = d
E:
	cI = m.G1
	if cI == 0 {
		goto F
	}
	aj = e
	ak = H
	al = y
G:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
	as = ak
I:
	dt = m.G1
	if dt == 0 {
		goto J
	}
	bk = aj
	at = as
	au = al
	av = z
	aw = i
K:
	du = m.G1
	if du == 0 {
		goto L
	}
	N = bk
M:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(k == 4) != 0 {
		goto N
	}
O:
	dy = m.G1
	if dy == 0 {
		goto P
	}
	bl = N
	bm = at
	bn = au
	bo = av
	bp = aw
Q:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(k == 5) != 0 {
		goto R
	}
S:
	d4 = m.G1
	if d4 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 32
	bC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = bD
	P = bK
	Q = bE
	ay = bF
	C = bG
	az = bH
	aA = bI
	R = bJ
	goto h
a:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = x
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = w
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 32
	m.StepsLeft = b
	return 0
i:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	k = bR
	goto j
k:
	bT = m.G0
	S = bT - 16
	m.G0 = S
	aB = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aB
	bU = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU+84))))
	D = bV & 31
	l = aB
	T = S
	goto l
m:
	if D != 0 {
		bk = e
		at = Q
		au = D
		av = C
		aw = R
		goto K
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l+28)))
	aC = bX + 152
	bY = *(*int32)(unsafe.Add(a, uint32(aC)))
	bZ = *(*int32)(unsafe.Add(a, _consts[8]))
	h = bZ
	U = aC
	i = bY
	goto n
o:
	aE = 2
	b1 = m.G1
	if b1 == aE {
		goto U
	}
	W = 1
	X = aE
	Y = 20
V:
	b9 = m.G1
	if b9 == 2 {
		goto W
	}
	aF = 0
X:
	cg = m.G1
	if cg == 0 {
		goto Y
	}
	E = W
Z:
	ch = m.G1
	aG = 0
	if base.B2i32(ch == aG)|base.B2i32(aF == aG) != 0 {
		goto aa
	}
	aH = E
ab:
	ck = m.G1
	if ck == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cu = m.G1
	if cu == 1 {
		s = e
		t = h
		u = U
		v = C
		w = i
		x = 0
		goto a
	}
	d = aI
	goto p
U:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 12
	b5 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(V)))
	b7 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	W = b6
	X = b7
	Y = b8
	goto V
ad:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = E
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 12
	aI = 0
	goto c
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
	E = W<<12 | 0 | 26
	goto Z
aa:
	m.StepsLeft = b - 1
	ci = Fn5649(m, X, E, Y)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto ad
	}
	aH = ci
	goto ab
ac:
	aI = aH
	goto c
q:
	F = U
	goto r
s:
	if F != 0 {
		aK = F
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = h
	aa = h & 3
	if aa != 0 {
		y = aa
		goto b
	}
	G = aa
	goto t
u:
	m.StepsLeft = b - 1
	Fn5653(m, d, h)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cy = m.G1
	if cy == aJ {
		s = e
		t = h
		u = G
		v = d
		w = i
		x = aJ
		goto a
	}
	goto v
x:
	aL = d + 8
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = aL
	goto y
z:
	H = h
	aP = y
	goto A
B:
	aQ = cB
	goto C
D:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 2) != 0 {
		goto ae
	}
	aS = d
af:
	z = aS
	goto E
ae:
	aR = 2
	ab = 0
	m.StepsLeft = b - 1
	cG = Fn10848(m, H, aR, ab, d, ab, ab)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		s = e
		t = H
		u = y
		v = d
		w = i
		x = aR
		goto a
	}
	aS = cG
	goto af
F:
	aT = 8
	n = *(*int32)(unsafe.Add(a, uint32(l+aT)))
	aU = 28
	ac = n - aU
	ad = 4
	A = *(*int32)(unsafe.Add(a, uint32(n+ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e+ad)))
	o = *(*int32)(unsafe.Add(a, uint32(ae+aT)))
	aV = 2
	B = A + o<<(uint(aV)%32)
	cJ = *(*int32)(unsafe.Add(a, uint32(ae+ad)))
	if uint32(ac) <= uint32(B+cJ<<(uint(aV)%32)+aU) {
		bl = e
		bm = o
		bn = A
		bo = z
		bp = i
		goto Q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if o <= 0 {
		goto d
	}
	aW = o & 7
	if 8 <= uint32(o) {
		goto ag
	}
	aZ = f
ah:
	ag = aZ<<2 + A
	a0 = aW
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 2
	a1 = a0 - 1
	if a1 != 0 {
		ag = ag + 4
		a0 = a1
		goto ai
	}
d:
	*(*int32)(unsafe.Add(a, uint32(B))) = z
	ah = 8
	ai = B + ah
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1145307171
	*(*int32)(unsafe.Add(a, uint32(B+4))) = P | 1
	*(*int64)(unsafe.Add(a, uint32(n-ah))) = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	a2 = 12
	*(*int32)(unsafe.Add(a, uint32(n-a2))) = ai
	*(*int32)(unsafe.Add(a, uint32(n-20))) = e
	*(*int32)(unsafe.Add(a, uint32(n-24))) = B + a2
	*(*int32)(unsafe.Add(a, uint32(n-16))) = i
	a3 = l + ah
	*(*int32)(unsafe.Add(a, uint32(a3))) = ac
	aj = a3
	ak = ai
	al = A
	goto G
ag:
	p = A
	aX = f
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 8589934594
	*(*int64)(unsafe.Add(a, uint32(p))) = O
	*(*int64)(unsafe.Add(a, uint32(p+24))) = O
	*(*int64)(unsafe.Add(a, uint32(p+16))) = O
	aY = 8
	*(*int64)(unsafe.Add(a, uint32(p+aY))) = O
	af = aX + aY
	if o&2147483640 != af {
		p = p + 32
		aX = af
		goto aj
	}
	if aW == 0 {
		goto d
	}
	aZ = af
	goto ah
H:
	I = 0
	cM = m.G1
	if cM == 2 {
		goto ak
	}
	q = l
	a4 = I
	a5 = I
	a6 = I
al:
	cV = m.G1
	if cV == 2 {
		goto am
	}
	am = I
an:
	c2 = m.G1
	if c2 == 0 {
		goto ao
	}
	c = a4
	ao = a5
	K = a6
ap:
	c8 = m.G1
	bc = 0
	if base.B2i32(c8 == bc)|base.B2i32(am == bc) != 0 {
		goto aq
	}
	ap = ao
ar:
	db = m.G1
	if db == 0 {
		goto as
	}
	aq = q
	ar = ap
at:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(am == 1) != 0 {
		goto au
	}
av:
	df = m.G1
	if df == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ds = m.G1
	if ds == 1 {
		s = aj
		t = ak
		u = al
		v = z
		w = i
		x = 3
		goto a
	}
	as = bj
	goto I
ak:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 16
	cQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(J)))
	cS = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	q = cR
	a4 = cU
	a5 = cT
	a6 = cS
	goto al
f:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bi
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = K
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	bj = 0
	goto e
am:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	am = c1
	goto an
ao:
	c3 = m.G0
	r = c3 + -64
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = 10
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = a7
	a8 = 12
	a9 = q + a8
	c4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = c4
	ba = *(*int32)(unsafe.Add(a, uint32(q+28)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+16)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bb+44)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ba+a8)))
	if c5 == c6 {
		goto ax
	}
	an = a7
ay:
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = an
	c = r
	ao = an
	K = a9
	goto ap
ax:
	c7 = *(*int32)(unsafe.Add(a, uint32(bb+48)))
	an = c7
	goto ay
aq:
	m.StepsLeft = b - 1
	c9 = Fn5822(m, 98328)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		bg = q
		bh = ao
		bi = 0
		goto f
	}
	ap = c9
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	bd = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bd
	*(*int32)(unsafe.Add(a, uint32(K))) = bd
	be = c + 8
	m.StepsLeft = b - 1
	Fn12425(m, be, 5026, 5027, c+28)
	a = m.M
	b = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aq = be
	ar = dc
	goto at
au:
	m.StepsLeft = b - 1
	Fn12426(m, aq, ar)
	a = m.M
	b = m.StepsLeft
	bf = 1
	de = m.G1
	if de == bf {
		bg = aq
		bh = ar
		bi = bf
		goto f
	}
	goto av
aw:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(K))) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	di = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5750(m, di)
	a = m.M
	b = m.StepsLeft
	m.G0 = c - -64
	bj = dh
	goto e
J:
	m.G0 = T + 16
	m.StepsLeft = b
	return as
L:
	dv = *(*int32)(unsafe.Add(a, _consts[46]))
	N = dv
	goto M
N:
	m.StepsLeft = b - 1
	Fn5083(m, N, 25280042, 0)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		s = N
		t = at
		u = au
		v = av
		w = aw
		x = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bq = 0
	dA = m.G1
	if dA == 2 {
		goto az
	}
	br = bq
aA:
	dH = m.G1
	if dH == 2 {
		goto aB
	}
	bs = bq
aC:
	dO = m.G1
	if dO == 0 {
		goto aD
	}
	ax = br
aE:
	dQ = m.G1
	bv = 0
	if base.B2i32(dQ == bv)|base.B2i32(bs == bv) != 0 {
		goto aF
	}
aG:
	dS = m.G1
	if dS == 0 {
		goto aH
	}
aI:
	d3 = m.G1
	if d3 == 1 {
		s = bl
		t = bm
		u = bn
		v = bo
		w = bp
		x = 5
		goto a
	}
	goto S
az:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	br = dG
	goto aA
aJ:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + bx
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ax
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + bx
	goto aI
aB:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bs = dN
	goto aC
aD:
	dP = m.G0
	bt = dP - 16
	m.G0 = bt
	bu = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = bu
	ax = bu
	goto aE
aF:
	bw = 1
	m.StepsLeft = b - 1
	Fn10857(m, ax, bw)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == bw {
		goto aJ
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11462(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cL, cM, cN, cO, cP, d, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, av, aw, bj, bk, bl, bm, bn, bo, bp, bq, br, c1, c2, c3 int32
	var c4, c5, c6, c7, h, c8, c9, ax, X, da, db, bs, ay, az, c, aA int32
	var dc, bt, aB, bu, dd, de, bv, df, bw, bx, by, bz, bA, bB, bC, Y int32
	var y, aC, aD, Z, aa, dg, bD, i, ab, dh, H, di, dj, z, bE, dk int32
	var bF, dl, bG, bH, dm, bI, A, ac, e, j, k, dn, ad, do, bJ, dp int32
	var dq, dr, ds, dt, bK, du, dv, ae, aE, dw, aF, dx, dy, dz, dA, dB int32
	var dC, dD, dE, bL, dF, dG, bM, dH, dI, dJ, dK, dL, dM, dN, bN, dO int32
	var dP, dQ, bO, dR, aG, dS, aH, dT, dU, bP, dV, bQ, t, dW, af, dX int32
	var ag, dY, dZ, d0, d1, d2, I, d3, d4, d5, d6, d7, aI, ah, bR, aJ int32
	var bS, d8, d9, ea, eb, ec, ed, ee, aK, ef, bT, aL, aM, aN, eg, bU int32
	var eh, ei, B, ej, bV, ek, el, bW, aO, em, bX, en, eo, bY, bZ, b0 int32
	var ep, eq, er, es, et, eu, J, ev, ew, ex, b1, ey, u, ez, eA, K int32
	var b2, eB, eC, eD, aP, eE, b3, eF, ai, eG, b4, eH, eI, eJ, eK, eL int32
	var aj, eM, eN, eO, eP, aQ, aR, L, b5, eQ, eR, eS, eT, eU, eV, eW int32
	var b6, eX, eY, aS, aT, eZ, b7, e0, e1, b8, e2, e3, e4, e5, e6, e7 int32
	var e8, ak, e9, fa, fb, b9, fc, aU, fd, ca, cb, v, aV, w, C, fe int32
	var aW, ff, aX, aY, fg, fh, aZ, fi, cc, al, am, fj, a0, fk, cd, N int32
	var ce, fl, a1, an, fm, a2, O, fn, a3, cf, fo, fp, a4, cg, fq, fr int32
	var a5, ch, fs, ft, ci, ao, fu, a6, cj, ap, D, fv, aq, fw, fx, fy int32
	var fz, fA, P, fB, fC, fD, fE, fF, a7, ar, ck, a8, cl, fG, fH, fI int32
	var fJ, fK, fL, fM, a9, fN, cm, ba, bb, bc, fO, cn, fP, fQ, E, fR int32
	var co, fS, fT, cp, bd, fU, cq, fV, fW, cr, cs, ct, fX, fY, fZ, f0 int32
	var f1, f2, Q, f3, f4, f5, cu, f6, x, f7, f8, F, cv, f9, ga, gb int32
	var be, gc, as, gd, ge, cw, gf, gg, gh, gi, gj, at, gk, gl, gm, gn int32
	var bf, bg, R, cx, gp, gq, gr, gs, gt, gu, gv, cy, gw, gx, bh, bi int32
	var gy, cz, gz, gA, cA, gB, gC, gD, gE, gF, gG, gH, au, gI, gJ, gK int32
	var cB, gL, cC, G, S, T, U, V, W, gM, gN, gO, cD, cE, cF, cG int32
	var cH, cI, cJ, gP, cK, gQ, l, n, o, p, q, r, s, gR, gS, gT int32
	var gU, gV, gW, f, gX, gY, gZ int32
	g = 0
	cL = m.G1
	if cL == 2 {
		goto o
	}
	av = l0
	aw = l1
	bj = g
	bk = g
	bl = g
	bm = g
	bn = g
	bo = g
	bp = g
	bq = g
	br = g
p:
	c1 = m.G1
	if c1 == 2 {
		goto q
	}
	h = g
r:
	c8 = m.G1
	if c8 == 0 {
		goto s
	}
	ay = bj
	az = bl
	c = bm
	aA = bn
t:
	dc = m.G1
	if dc == 0 {
		goto u
	}
	bw = ay
	bx = az
	by = aA
	bz = bp
	bA = bq
v:
	bB = bw
	bC = bk
	Y = bx
	y = by
	aC = bo
	aD = bz
	Z = bA
	aa = br
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = m.G1
	if dg == 0 {
		goto x
	}
	i = bB
	ab = bC
y:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	A = ab
	ac = Y
	e = aC
	j = Z
	k = aa
A:
	dn = m.G1
	if dn == 0 {
		goto B
	}
	ad = ac
C:
	do = m.G1
	bJ = 0
	if base.B2i32(do == bJ)|base.B2i32(h == bJ) != 0 {
		goto D
	}
	aG = ad
E:
	dS = m.G1
	if dS == 0 {
		t = aG
		goto F
	}
	aH = aG
G:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
	bQ = aH
I:
	t = bQ
F:
	dW = m.G1
	if dW == 0 {
		goto J
	}
	af = i
K:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	u = af
M:
	ez = m.G1
	eA = m.G1
	if eA != 0 {
		goto N
	}
	K = base.B2i32(e != 2)
O:
	if K != 0 {
		goto P
	}
	b2 = 1
Q:
	if b2 != 0 {
		goto R
	}
	b3 = K
S:
	eF = m.G1
	if eF == 0 {
		goto T
	}
	ai = b3
U:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(h == 4) != 0 {
		goto V
	}
	aU = ai
W:
	fd = m.G1
	if fd == 0 {
		G = u
		S = aU
		T = t
		U = e
		V = j
		W = k
		goto d
	}
	ca = u
	cb = aU
	v = t
	aV = e
	w = j
	C = k
X:
	fe = m.G1
	if fe == 0 {
		goto Y
	}
	ap = ca
	D = cb
Z:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(h == 5) != 0 {
		goto aa
	}
	x = ap
ab:
	f7 = m.G1
	f8 = m.G1
	if f8 != 0 {
		goto ac
	}
	F = D & -3
ad:
	if F != 0 {
		goto ae
	}
	cv = 1
af:
	if cv != 0 {
		goto ag
	}
	as = D
ah:
	gd = m.G1
	if gd == 0 {
		goto ai
	}
aj:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(h == 7) != 0 {
		goto ak
	}
	cC = as
al:
	G = x
	S = cC
	T = v
	U = F
	V = w
	W = C
d:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(h == 8) != 0 {
		goto am
	}
	cD = G
an:
	cE = cD
	cF = S
	cG = T
	cH = U
	cI = V
	cJ = W
ao:
	gP = m.G1
	if gP == 0 {
		goto ap
	}
b:
	gQ = m.G1
	if gQ == 0 {
		goto aq
	}
ar:
	m.StepsLeft = b
	return
o:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 44
	cP = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = cQ
	aw = c0
	bj = cR
	bk = cS
	bl = cT
	bm = cU
	bn = cV
	bo = cW
	bp = cX
	bq = cY
	br = cZ
	goto p
a:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = s
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = r
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 44
	m.StepsLeft = b
	return
q:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	h = c7
	goto r
s:
	c9 = m.G0
	ax = c9 + -64
	m.G0 = ax
	X = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(ax)+60)) = X
	da = *(*int32)(unsafe.Add(a, uint32(X)))
	db = *(*int32)(unsafe.Add(a, uint32(X+4)))
	bs = da + db<<2
	ay = X
	az = base.B2i32(bs == 0)
	c = ax
	aA = bs
	goto t
u:
	if az != 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	aB = aA - 56
	if uint32(aB) < uint32(bt) {
		goto b
	}
	bu = aB - bt
	dd = base.I32_div_s(bu, int32(28))
	if bu < -27 {
		goto b
	}
	de = *(*int32)(unsafe.Add(a, _consts[92]))
	bv = de + 556
	df = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = bv
	bx = 0
	by = aB
	bz = dd + 1
	bA = df
	goto v
x:
	bD = *(*int32)(unsafe.Add(a, uint32(y+8)))
	i = bD
	ab = base.B2i32(bD == 0)
	goto y
z:
	if ab != 0 {
		ca = i
		cb = ab
		v = Y
		aV = aC
		w = Z
		C = aa
		goto X
	}
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	di = base.B2i32(H == 0)
	if H == 0 {
		cE = i
		cF = H
		cG = Y
		cH = di
		cI = Z
		cJ = aa
		goto ao
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i+4)))
	z = *(*int32)(unsafe.Add(a, uint32(dj+28)))
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	if z == 0 {
		goto e
	}
	if z&3 != 0 {
		goto e
	}
	if bE&31 == 5 {
		bG = z
		goto as
	}
e:
	if bE&8192 != 0 {
		goto at
	}
	dk = *(*int32)(unsafe.Add(a, uint32(z+20)))
	bF = dk
au:
	dl = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = dl
as:
	bH = *(*int32)(unsafe.Add(a, uint32(i+4)))
	dm = *(*int32)(unsafe.Add(a, uint32(bH+32)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	A = H
	ac = bI
	e = dm
	j = bG
	k = base.B2i32(H == bI)
	goto A
at:
	bF = z + 12
	goto au
B:
	if k != 0 {
		aH = ac
		goto G
	}
	ad = (A - ac) >> 2
	goto C
D:
	dp = m.G1
	if dp == 2 {
		goto av
	}
	ae = i
	aE = ad
aw:
	dw = m.G1
	if dw != 0 {
		goto ax
	}
	aF = aE - 1
ay:
	dx = m.G1
	dy = m.G1
	if dy == 2 {
		goto az
	}
	bL = 0
aA:
	if base.B2i32(dx == 0)|base.B2i32(bL == 0) != 0 {
		goto aB
	}
	bM = ae
aC:
	dH = m.G1
	if dH == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dR = m.G1
	if dR == 1 {
		l = i
		n = A
		o = ad
		p = e
		q = j
		r = k
		s = 0
		goto a
	}
	aG = bO
	goto E
aE:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ae
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = aF
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	bO = 0
	goto f
av:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 8
	dt = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(bK)))
	dv = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ae = du
	aE = dv
	goto aw
ax:
	aF = aE
	goto ay
az:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bL = dE
	goto aA
aB:
	m.StepsLeft = b - 1
	dF = Fn7183(m, ae, aF)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aE
	}
	bM = dF
	goto aC
aD:
	bO = bM
	goto f
H:
	m.StepsLeft = b - 1
	dU = Fn7183(m, i, 0)
	a = m.M
	b = m.StepsLeft
	bP = 1
	dV = m.G1
	if dV == bP {
		l = i
		n = A
		o = aH
		p = e
		q = j
		r = k
		s = bP
		goto a
	}
	bQ = dU
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	af = c + 48
	goto K
L:
	ag = 0
	dY = m.G1
	if dY == 2 {
		goto aF
	}
	aI = 25378504
	ah = af
	bR = ag
	aJ = ag
	bS = ag
aG:
	d8 = m.G1
	if d8 == 2 {
		goto aH
	}
	aK = ag
aI:
	ef = m.G1
	if ef == 0 {
		goto aJ
	}
	aM = bR
	aN = bS
aK:
	eg = m.G1
	bU = 0
	if base.B2i32(eg == bU)|base.B2i32(aK == bU) != 0 {
		goto aL
	}
	B = aM
aM:
	ej = m.G1
	if ej == 0 {
		goto aN
	}
	aO = aJ
aO:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(aK == 1) != 0 {
		goto aP
	}
aQ:
	eo = m.G1
	if eo == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ey = m.G1
	if ey == 1 {
		l = af
		n = A
		o = t
		p = e
		q = j
		r = k
		s = 2
		goto a
	}
	u = b1
	goto M
aF:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 20
	d2 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(I)))
	d4 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aI = d3
	ah = d7
	bR = d4
	aJ = d5
	bS = d6
	goto aG
h:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = b0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aI
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aN
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
	b1 = 0
	goto g
aH:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	aK = ee
	goto aI
aJ:
	bT = m.G0
	aL = bT - 16
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = ah
	aM = bT
	aN = aL
	goto aK
aL:
	m.StepsLeft = b - 1
	eh = Fn9576(m, 120)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		bY = aM
		bZ = aJ
		b0 = 0
		goto h
	}
	B = eh
	goto aM
aN:
	bV = B + 16
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if ek&32 != 0 {
		goto aS
	}
	bW = bV
aT:
	aO = bW
	goto aO
aS:
	el = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = el
	goto aT
aP:
	m.StepsLeft = b - 1
	Fn9427(m, B, aO, aI, ah)
	a = m.M
	b = m.StepsLeft
	bX = 1
	en = m.G1
	if en == bX {
		bY = B
		bZ = aO
		b0 = bX
		goto h
	}
	goto aQ
aR:
	m.G0 = aN + 16
	b1 = B
	goto g
N:
	K = A
	goto O
P:
	b2 = ez
	goto Q
R:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(h == 3) != 0 {
		goto aU
	}
	aP = K
aV:
	eE = m.G1
	if eE == 0 {
		G = u
		S = aP
		T = t
		U = e
		V = j
		W = k
		goto d
	}
	b3 = aP
	goto S
aU:
	m.StepsLeft = b - 1
	eC = Fn9583(m, u, 25394935, 15)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		l = u
		n = K
		o = t
		p = e
		q = j
		r = k
		s = 3
		goto a
	}
	aP = eC
	goto aV
T:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	ai = c + 32
	goto U
V:
	b4 = 0
	eH = m.G1
	if eH == 2 {
		goto aW
	}
	aQ = u
	aR = 25404137
	L = ai
	b5 = b4
aX:
	eQ = m.G1
	if eQ == 2 {
		goto aY
	}
	b6 = b4
aZ:
	eX = m.G1
	if eX == 0 {
		goto a0
	}
	aT = b5
a1:
	eZ = m.G1
	b7 = 0
	if base.B2i32(eZ == b7)|base.B2i32(b6 == b7) != 0 {
		goto a2
	}
	b8 = L
a3:
	e2 = m.G1
	if e2 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fc = m.G1
	if fc == 1 {
		l = u
		n = ai
		o = t
		p = e
		q = j
		r = k
		s = 4
		goto a
	}
	aU = b9
	goto W
aW:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(aj)))
	eN = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	aQ = eM
	aR = eN
	L = eO
	b5 = eP
	goto aX
a5:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aT
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	b9 = 0
	goto i
aY:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	b6 = eW
	goto aZ
a0:
	eY = m.G0
	aS = eY - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = L
	aT = aS
	goto a1
a2:
	m.StepsLeft = b - 1
	e0 = Fn9422(m, aQ, aR, L)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto a5
	}
	b8 = e0
	goto a3
a4:
	m.G0 = aT + 16
	b9 = b8
	goto i
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(y+16)))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if ff&2 == 0 {
		goto a6
	}
	cc = aW
a7:
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(cc-8)))
	if am == al {
		N = al
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(am)))
	switch int32(uint32(fj)>>12)&31 - 2 {
	case 0:
		goto a8
	default:
		N = al
	case 4:
		goto a9
	}
c:
	ce = N
ba:
	fl = *(*int32)(unsafe.Add(a, uint32(ce+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(fl+32)))
	an = 0
	fm = m.G0
	a2 = fm - 16
	if 174 < uint32(a1) {
		goto bb
	}
	O = a1
bc:
	if O == 0 {
		a6 = an
		goto j
	}
	fn = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(fn) <= uint32(O) {
		a6 = an
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = a3
	cf = a3 + 20
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(a3+16))))
	if fo&1 == 0 {
		goto bd
	}
	a4 = cf
be:
	cg = int32(uint32(O) >> 9)
	fq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(fq) <= uint32(cg) {
		ao = an
		goto k
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(fr+cg<<2)))
	if a5 == 0 {
		ao = an
		goto k
	}
	ch = a5 + 20
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(a5+16))))
	if fs&1 == 0 {
		goto bf
	}
	ci = ch
bg:
	ao = ci + O&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a2 + 12
	if ao == 0 {
		goto bh
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	a6 = fu
j:
	cj = a6
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	ap = c + 16
	D = cj
	goto Z
a6:
	aX = aW
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX-8)))
	if aY != 0 {
		goto bk
	}
bl:
	fh = *(*int32)(unsafe.Add(a, uint32(aX-4)))
	aZ = fh & -4
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if fi&2 == 0 {
		aX = aZ
		goto bj
	}
	cc = aZ
	goto a7
bk:
	fg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if fg&126976 == 24576 {
		N = aY
		goto c
	}
	goto bl
a8:
	a0 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if a0 == 0 {
		N = al
		goto c
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a0)))
	if fk&126976 == 24576 {
		goto bm
	}
	cd = 0
bn:
	N = cd
	goto c
a9:
	ce = am
	goto ba
bm:
	cd = a0
	goto bn
bb:
	O = int32(uint32(a1) >> 4)
	goto bc
bd:
	fp = *(*int32)(unsafe.Add(a, uint32(cf)))
	a4 = fp
	goto be
bf:
	ft = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = ft
	goto bg
bh:
	cj = 0
	goto bi
aa:
	aq = 0
	fw = m.G1
	if fw == 2 {
		goto bo
	}
	a7 = 25378504
	ar = ap
	ck = aq
	a8 = aq
	cl = aq
bp:
	fG = m.G1
	if fG == 2 {
		goto bq
	}
	a9 = aq
br:
	fN = m.G1
	if fN == 0 {
		goto bs
	}
	bb = ck
	bc = cl
bt:
	fO = m.G1
	cn = 0
	if base.B2i32(fO == cn)|base.B2i32(a9 == cn) != 0 {
		goto bu
	}
	E = bb
bv:
	fR = m.G1
	if fR == 0 {
		goto bw
	}
	bd = a8
bx:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(a9 == 1) != 0 {
		goto by
	}
bz:
	fW = m.G1
	if fW == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f6 = m.G1
	if f6 == 1 {
		l = ap
		n = D
		o = v
		p = aV
		q = w
		r = C
		s = 5
		goto a
	}
	x = cu
	goto ab
bo:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 20
	fA = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(P)))
	fC = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(P)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a7 = fB
	ar = fF
	ck = fC
	a8 = fD
	cl = fE
	goto bp
m:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = ct
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = a7
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bc
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 20
	cu = 0
	goto l
bq:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	a9 = fM
	goto br
bs:
	cm = m.G0
	ba = cm - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = ar
	bb = cm
	bc = ba
	goto bt
bu:
	m.StepsLeft = b - 1
	fP = Fn9576(m, 120)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		cr = bb
		cs = a8
		ct = 0
		goto m
	}
	E = fP
	goto bv
bw:
	co = E + 16
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if fS&32 != 0 {
		goto bB
	}
	cp = co
bC:
	bd = cp
	goto bx
bB:
	fT = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = fT
	goto bC
by:
	m.StepsLeft = b - 1
	Fn9427(m, E, bd, a7, ar)
	a = m.M
	b = m.StepsLeft
	cq = 1
	fV = m.G1
	if fV == cq {
		cr = E
		cs = bd
		ct = cq
		goto m
	}
	goto bz
bA:
	m.G0 = bc + 16
	cu = E
	goto l
ac:
	F = aV
	goto ad
ae:
	cv = f7
	goto af
ag:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(h == 6) != 0 {
		goto bD
	}
	be = D
bE:
	gc = m.G1
	if gc == 0 {
		G = x
		S = be
		T = v
		U = F
		V = w
		W = C
		goto d
	}
	as = be
	goto ah
bD:
	m.StepsLeft = b - 1
	ga = Fn9583(m, x, 25394935, 15)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		l = x
		n = D
		o = v
		p = F
		q = w
		r = C
		s = 6
		goto a
	}
	be = ga
	goto bE
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	goto aj
ak:
	cw = 0
	gf = m.G1
	if gf == 2 {
		goto bF
	}
	bf = x
	bg = 25404137
	R = c
	cx = cw
bG:
	gp = m.G1
	if gp == 2 {
		goto bH
	}
	cy = cw
bI:
	gw = m.G1
	if gw == 0 {
		goto bJ
	}
	bi = cx
bK:
	gy = m.G1
	cz = 0
	if base.B2i32(gy == cz)|base.B2i32(cy == cz) != 0 {
		goto bL
	}
	cA = R
bM:
	gB = m.G1
	if gB == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gL = m.G1
	if gL == 1 {
		l = x
		n = as
		o = v
		p = F
		q = w
		r = C
		s = 7
		goto a
	}
	cC = cB
	goto al
bF:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 16
	gj = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(at)))
	gl = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(at)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bf = gk
	bg = gl
	R = gm
	cx = gn
	goto bG
bO:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = 0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bf
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bi
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 16
	cB = 0
	goto n
bH:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	cy = gv
	goto bI
bJ:
	gx = m.G0
	bh = gx - 16
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = R
	bi = bh
	goto bK
bL:
	m.StepsLeft = b - 1
	gz = Fn9422(m, bf, bg, R)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto bO
	}
	cA = gz
	goto bM
bN:
	m.G0 = bi + 16
	cB = cA
	goto n
am:
	m.StepsLeft = b - 1
	gN = m.T0[av].(func(*base.Module, int32, int32) int32)(m, aw, G)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		l = G
		n = S
		o = T
		p = U
		q = V
		r = W
		s = 8
		goto a
	}
	cD = gN
	goto an
ap:
	cK = aD - 1
	if cK != 0 {
		bB = cE
		bC = cF
		Y = cG
		y = y - 28
		aC = cH
		aD = cK
		Z = cI
		aa = cJ
		goto w
	}
	goto b
aq:
	m.G0 = c - -64
	goto ar
}
func Fn11721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aX, aY, aZ, a0, a1, h, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, e, i, w, B, I, f, am, an, ac, ad, bc, bd, be, bf, bg int32
	var bh, bi, g, bj, ao, O, P, bk, bl, ap, aq, bm, bn, ar, bo, bp int32
	var bq, Q, j, R, C, d, br, as, ae, bs, at, bt, bu, bv, A, D int32
	var bw, au, bx, by, bz, bA, bB, S, bC, av, bD, aw, bE, bF, ax, ay int32
	var T, k, U, bG, V, bH, az, x, E, J, aA, aB, bI, aC, aD, bJ int32
	var W, F, K, bK, bL, bM, bN, bO, bP, af, bQ, bR, bS, ag, ah, ai int32
	var bT, bU, bV, bW, bX, bY, bZ, aE, b0, b1, X, b2, aF, b3, b4, aG int32
	var b5, b6, b7, b8, b9, ca, cb, aj, cc, cd, ce, aH, cf, L, cg, ak int32
	var aI, N, y, z, c, l, ch, ci, Y, aJ, cj, ck, cl, Z, cm, cn int32
	var co, cp, aa, aK, cq, cr, cs, ct, cu, ab, cv, cw, cx, cy, cz, cA int32
	var aL, aM, aN, aO, aP, aQ, aR, cB, aS, cC, cD, cE, cF, cG, cH, cI int32
	var aT, cJ, cK, cL, cM, cN, cO, cP, aU, cQ, cR, G, al, cS, aV, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, aW, c1, c2, c3, c4, c5, c6, c7, n int32
	var o, p, q, r, s, t, u, c8, c9, da, db, dc, dd, v, de, df int32
	var dg int32
	_ = cT
	H = 0
	aX = m.G1
	if aX == 2 {
		goto e
	}
	e = l0
	i = l1
	w = l2
	B = l3
	I = l4
	f = l5
	am = H
	an = H
	ac = H
	ad = H
f:
	bc = m.G1
	if bc == 2 {
		goto g
	}
	g = H
h:
	bj = m.G1
	if bj == 0 {
		goto i
	}
	O = am
	P = an
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	Q = B
	j = O
	R = P
	C = ac
	d = ad
l:
	br = m.G1
	if Q != 0 {
		goto m
	}
	as = 1
n:
	ae = 0
	bs = m.G1
	if base.B2i32(bs == ae)|base.B2i32(g == ae) != 0 {
		goto o
	}
	at = ae
p:
	if at != 0 {
		goto q
	}
r:
	bu = m.G1
	if bu == 0 {
		goto s
	}
	A = Q
	D = R
t:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
v:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	bA = m.G1
	if bA == 0 {
		goto y
	}
	S = w
z:
	bC = m.G1
	if S != 0 {
		goto A
	}
	av = 1
B:
	if av != 0 {
		goto C
	}
D:
	bF = m.G1
	if bF == 0 {
		goto E
	}
	T = S
	k = D
	U = C
F:
	bG = m.G1
	if bG == 0 {
		goto G
	}
	az = T
	x = A
	E = f
H:
	J = az
	aA = j
	aB = U
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if bI == 0 {
		goto J
	}
	W = J
	F = aA
	K = aB
K:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	L = W
M:
	cg = m.G1
	if cg == 0 {
		goto N
	}
	aI = L
O:
	N = aI
	y = x
	z = E
	c = F
	l = K
b:
	ch = m.G1
	ci = m.G1
	if ci != 0 {
		goto P
	}
	Y = base.B2i32(uint32(I) < 30)
Q:
	if Y != 0 {
		goto R
	}
	aJ = 1
S:
	if aJ != 0 {
		goto T
	}
U:
	cl = m.G1
	if cl != 0 {
		goto V
	}
	Z = c - k
W:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 6) != 0 {
		goto X
	}
Y:
	co = m.G1
	cp = m.G1
	if cp != 0 {
		goto Z
	}
	aa = base.B2i32(l == 0)
aa:
	if aa != 0 {
		goto ab
	}
	aK = 1
ac:
	if aK != 0 {
		goto ad
	}
ae:
	ct = m.G1
	if ct == 0 {
		goto af
	}
	ab = aa
ag:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
ai:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 8) != 0 {
		goto aj
	}
c:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
	aL = ab
	aM = y
	aN = z
	aO = c
	aP = k
	aQ = l
	aR = d
al:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 9) != 0 {
		goto am
	}
an:
	c7 = m.G1
	if c7 == 0 {
		goto ao
	}
	m.StepsLeft = b
	return
e:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 40
	a1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = a2
	i = bb
	w = a3
	B = a4
	I = a5
	f = a6
	am = a7
	an = a8
	ac = a9
	ad = ba
	goto f
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = u
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = t
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 40
	m.StepsLeft = b
	return
g:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	g = bi
	goto h
i:
	ao = *(*int32)(unsafe.Add(a, uint32(e+380)))
	O = ao
	P = base.B2i32(uint32(ao) <= uint32(B))
	goto j
k:
	if P != 0 {
		aL = w
		aM = B
		aN = f
		aO = O
		aP = P
		aQ = ac
		aR = ad
		goto al
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e+388)))
	ap = bl + B<<2
	aq = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if uint32(O-1) <= uint32(B) {
		goto ap
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	ar = aq + bn
aq:
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	bp = *(*int32)(unsafe.Add(a, uint32(e+452)))
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(uint32(bq) < 2)
	j = ar
	R = aq
	C = bo
	d = bp + B
	goto l
ap:
	bm = *(*int32)(unsafe.Add(a, uint32(e+176)))
	ar = bm
	goto aq
m:
	as = br
	goto n
o:
	at = as
	goto p
q:
	m.StepsLeft = b - 1
	Fn11642(m, i, 25238817, 4)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		n = w
		o = Q
		p = f
		q = j
		r = R
		s = C
		t = d
		u = 0
		goto a
	}
	goto r
s:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(w+4))))
	A = R + C
	D = bv
	goto t
u:
	m.StepsLeft = b - 1
	Fn11648(m, i, d, D)
	a = m.M
	b = m.StepsLeft
	au = 1
	bx = m.G1
	if bx == au {
		n = w
		o = A
		p = f
		q = j
		r = D
		s = C
		t = d
		u = au
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn11642(m, i, 25377963, 3)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		n = w
		o = A
		p = f
		q = j
		r = D
		s = C
		t = d
		u = 2
		goto a
	}
	goto x
y:
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(uint32(bB) < 2)
	goto z
A:
	av = bC
	goto B
C:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 3) != 0 {
		goto ar
	}
as:
	goto D
ar:
	aw = 3
	m.StepsLeft = b - 1
	Fn11642(m, i, 25238809, aw)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		n = S
		o = A
		p = f
		q = j
		r = D
		s = C
		t = d
		u = aw
		goto a
	}
	goto as
E:
	ax = 0
	if 29 < uint32(I) {
		goto at
	}
	ay = ax
au:
	T = base.B2i32(f == 0)
	k = A + ay
	U = ax
	goto F
at:
	ay = I
	goto au
G:
	if T != 0 {
		N = T
		y = A
		z = f
		c = j
		l = U
		goto b
	}
	V = A + f
	bH = base.B2i32(j-V < 30)
	if j-V < 30 {
		N = bH
		y = V
		z = f
		c = j
		l = U
		goto b
	}
	az = k
	x = V + 30
	E = e + 176
	goto H
J:
	aC = 1
	aD = base.B2i32(uint32(J) < uint32(x))
	if aD != 0 {
		bJ = *(*int32)(unsafe.Add(a, uint32(E)))
		W = bJ - J
		F = J
		K = aC
		goto K
	}
	N = aD
	y = x
	z = E
	c = x
	l = aC
	goto b
L:
	bL = m.G1
	if bL == 2 {
		goto av
	}
	ag = e
	ah = F
	ai = W
aw:
	bT = m.G1
	if bT == 2 {
		goto ax
	}
	aE = 0
ay:
	b0 = m.G1
	if b0 == 0 {
		goto az
	}
	X = ag
aA:
	b2 = m.G1
	aF = 0
	if base.B2i32(b2 == aF)|base.B2i32(aE == aF) != 0 {
		goto aB
	}
	aG = X
aC:
	b5 = m.G1
	if b5 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cf = m.G1
	if cf == 1 {
		n = W
		o = x
		p = E
		q = F
		r = k
		s = K
		t = d
		u = 4
		goto a
	}
	L = aH
	goto M
av:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(af)))
	bR = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ag = bQ
	ah = bR
	ai = bS
	goto aw
aE:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = X
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aH = 0
	goto d
ax:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aE = bZ
	goto ay
az:
	b1 = *(*int32)(unsafe.Add(a, uint32(ag+336)))
	X = b1
	goto aA
aB:
	m.StepsLeft = b - 1
	b3 = Fn11712(m, X, ah, ai)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto aE
	}
	aG = b3
	goto aC
aD:
	aH = aG
	goto d
N:
	if L == 0 {
		goto aF
	}
	ak = L + F
	if uint32(ak) <= uint32(x) {
		J = ak
		aA = F
		aB = K
		goto I
	}
	aI = ak
	goto O
aF:
	N = L
	y = x
	z = E
	c = x
	l = K
	goto b
P:
	Y = N
	goto Q
R:
	aJ = ch
	goto S
T:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 5) != 0 {
		goto aG
	}
aH:
	goto U
aG:
	m.StepsLeft = b - 1
	Fn11642(m, i, 25384909, 4)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		n = Y
		o = y
		p = z
		q = c
		r = k
		s = l
		t = d
		u = 5
		goto a
	}
	goto aH
V:
	Z = Y
	goto W
X:
	m.StepsLeft = b - 1
	Fn11642(m, i, k, Z)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		n = Z
		o = y
		p = z
		q = c
		r = k
		s = l
		t = d
		u = 6
		goto a
	}
	goto Y
Z:
	aa = Z
	goto aa
ab:
	aK = co
	goto ac
ad:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 7) != 0 {
		goto aI
	}
aJ:
	cs = m.G1
	if cs == 0 {
		goto aK
	}
	goto ae
aI:
	m.StepsLeft = b - 1
	Fn11642(m, i, 25400805, 5)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		n = aa
		o = y
		p = z
		q = c
		r = k
		s = l
		t = d
		u = 7
		goto a
	}
	goto aJ
aK:
	m.StepsLeft = b
	return
af:
	cu = *(*int32)(unsafe.Add(a, uint32(e+176)))
	ab = base.B2i32(c != cu)
	goto ag
ah:
	if ab != 0 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if uint32(c) <= uint32(cw) {
		goto c
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	if cx == 10 {
		goto c
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn11650(m, i, 10)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		n = ab
		o = y
		p = z
		q = c
		r = k
		s = l
		t = d
		u = 8
		goto a
	}
	goto c
ak:
	m.StepsLeft = b
	return
am:
	aS = 0
	cC = m.G1
	if cC == 2 {
		goto aL
	}
	aT = aS
aM:
	cJ = m.G1
	if cJ == 2 {
		goto aN
	}
	aU = aS
aO:
	cQ = m.G1
	if cQ == 0 {
		goto aP
	}
	al = aT
aQ:
	cS = m.G1
	aV = 0
	if base.B2i32(cS == aV)|base.B2i32(aU == aV) != 0 {
		goto aR
	}
aS:
	cV = m.G1
	if cV == 0 {
		goto aT
	}
aU:
	c6 = m.G1
	if c6 == 1 {
		n = aL
		o = aM
		p = aN
		q = aO
		r = aP
		s = aQ
		t = aR
		u = 9
		goto a
	}
	goto an
aL:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aT = cI
	goto aM
aV:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + aW
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = al
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + aW
	goto aU
aN:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aU = cP
	goto aO
aP:
	cR = m.G0
	G = cR - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 226
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 25266779
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 25299214
	*(*int32)(unsafe.Add(a, uint32(G))) = 25254667
	al = G
	goto aQ
aR:
	m.StepsLeft = b - 1
	cT = Fn12694(m, 28479568, 25402852, al)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aV
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn12547(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var u, bp, bq, br, bs, bt, e, bu, bv, bw, bx, by, bz, bA, bB, k int32
	var g, v, w, aO, ah, aP, x, bC, bD, bE, bF, bG, bH, bI, N, bJ int32
	var aQ, p, y, bK, ai, aR, bL, aS, aj, ak, bM, h, z, O, P, bN int32
	var bO, Q, q, al, A, aT, aU, aV, aW, aX, aY, aZ, a0, R, S, T int32
	var U, V, bP, a1, a2, bQ, bR, am, bS, a3, i, an, r, B, ao, bT int32
	var bU, W, X, C, bV, a4, a5, a6, a7, a8, D, E, F, G, H, I int32
	var bW, a9, ba, bb, s, J, ap, aq, bc, Y, bX, bd, bY, Z, b, c int32
	var bZ, b0, b1, K, aa, be, l, b2, ar, as, at, au, av, aw, b3, b4 int32
	var bf, b5, ax, b6, ab, j, bg, bh, b7, b8, n, ac, b9, t, ay, ca int32
	var bi, ad, cb, bj, az, bk, cc, cd, ce, bl, ae, cf, o, cg, ch, bm int32
	var aA, aB, aC, aD, aE, aF, aG, aH, ci, cj, ck, cl, cm, cn, f, co int32
	var cp, cq int32
	var bn, cr, cs, aI, aJ, bo, ct, af, ag, L, aK, aL, aM, aN int64
	u = 0
	bn = 0
	bp = m.G1
	if bp == 2 {
		goto h
	}
	k = l0
	g = l1
	v = l2
	w = l3
	aO = u
	ah = u
	aP = u
	x = u
	aI = bn
	aJ = bn
i:
	bC = m.G1
	if bC == 2 {
		goto j
	}
	N = u
k:
	bJ = m.G1
	if bJ == 0 {
		goto l
	}
	p = aO
	y = aP
m:
	bK = m.G1
	if bK == 0 {
		goto n
	}
	h = v
	z = p
	O = ah
	P = y
	ag = aI
	L = aJ
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	R = h
	S = w
	T = z
	U = O
	V = P
q:
	bP = m.G1
	a1 = 0
	if base.B2i32(bP == a1)|base.B2i32(N == a1) != 0 {
		goto r
	}
	am = k
s:
	bS = m.G1
	if bS == 0 {
		D = am
		E = R
		F = S
		G = T
		H = U
		I = V
		goto b
	}
	a3 = am
	i = R
	an = S
	r = T
	B = U
	ao = V
t:
	bT = m.G1
	if bT == 0 {
		goto u
	}
	a5 = a3
	a6 = i
	a7 = an
	a8 = ao
v:
	D = a5
	E = a6
	F = a7
	G = r
	H = B
	I = a8
b:
	bW = m.G1
	if bW == 0 {
		goto w
	}
	s = D
	J = E
	ap = F
	aq = G
	bc = H
	Y = I
	aK = ag
	aL = L
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	Z = ap
	b = aq
	c = bc
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	au = Z
	av = Y
	aw = x
B:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(N == 1) != 0 {
		goto C
	}
	ax = s
D:
	b6 = m.G1
	if b6 == 0 {
		o = ax
		goto a
	}
	ab = ax
	j = au
	bg = av
	bh = aw
E:
	b7 = m.G1
	if b7 == 0 {
		goto F
	}
	n = bg
	ac = bh
G:
	b9 = m.G1
	if b9 == 0 {
		goto H
	}
	bk = ac
I:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(N == 2) != 0 {
		goto J
	}
	bl = ab
K:
	ae = bl
L:
	cf = m.G1
	if cf == 0 {
		goto M
	}
N:
	o = ae
a:
	cg = m.G1
	if cg == 0 {
		goto O
	}
P:
	m.StepsLeft = d
	return
h:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 48
	bt = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	by = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cr = *(*int64)(unsafe.Add(a, uint32(e)+32))
	cs = *(*int64)(unsafe.Add(a, uint32(e)+40))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = bu
	g = bB
	v = bv
	w = bw
	aO = bx
	ah = by
	aP = bz
	x = bA
	aI = cr
	aJ = cs
	goto i
c:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aH
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aG
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aM
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aN
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 48
	m.StepsLeft = d
	return
j:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	N = bI
	goto k
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	p = aQ
	y = base.B2i32(2 < uint32(aQ))
	goto m
n:
	if y != 0 {
		s = k
		J = v
		ap = w
		aq = p
		bc = ah
		Y = y
		aK = aI
		aL = aJ
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bo = 0
	if p == 0 {
		goto Q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	bL = base.B2i32(p != 2)
	if p != 2 {
		aj = aR
		ak = bL
		af = bo
		goto f
	}
	aS = ai + 4
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(aS))))
	aj = aR
	ak = aS
	af = ct << 32
f:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	h = bM
	z = w << 2
	O = ai
	P = ak
	ag = af
	L = base.I64_extend_i32_u(aj) | af
	goto o
Q:
	aj = 0
	ak = y
	af = bo
	goto f
p:
	if z != 0 {
		a3 = k
		i = h
		an = w
		r = z
		B = O
		ao = P
		goto t
	}
	bO = base.B2i32(h == 0)
	if h == 0 {
		aW = h
		aX = bO
		aY = z
		aZ = O
		a0 = P
		goto g
	}
	Q = h + 8
	q = *(*int32)(unsafe.Add(a, uint32(Q)))
	al = -12 - (q + h)
	A = al & 3
	aT = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aU = base.B2i32(uint32(aT-q) < uint32(A))
	if uint32(aT-q) < uint32(A) {
		aW = aU
		aX = Q
		aY = q
		aZ = A
		a0 = al
		goto g
	}
	aV = q + A
	*(*int32)(unsafe.Add(a, uint32(Q))) = aV
	D = aV
	E = aU
	F = Q
	G = q
	H = A
	I = al
	goto b
g:
	R = aW
	S = aX
	T = aY
	U = aZ
	V = a0
	goto q
r:
	a2 = 0
	m.StepsLeft = d - 1
	bQ = Fn11630(m, k, a2, 4)
	a = m.M
	d = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aA = k
		aB = R
		aC = S
		aD = T
		aE = U
		aF = V
		aG = x
		aM = ag
		aN = L
		aH = a2
		goto c
	}
	am = bQ
	goto s
u:
	bU = base.B2i32(i == 0)
	if i == 0 {
		D = bU
		E = i
		F = an
		G = r
		H = B
		I = ao
		goto b
	}
	W = r + B
	X = i + 8
	C = *(*int32)(unsafe.Add(a, uint32(X)))
	bV = base.B2i32(W != C+i+12)
	if W != C+i+12 {
		D = X
		E = bV
		F = C
		G = r
		H = B
		I = W
		goto b
	}
	a4 = C - r
	*(*int32)(unsafe.Add(a, uint32(X))) = a4
	a5 = X
	a6 = a4
	a7 = C
	a8 = W
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = L
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a9
	if ag == 0 {
		goto R
	}
	ba = 2
S:
	if L == 0 {
		goto T
	}
	bb = ba
U:
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	m.StepsLeft = d
	return
R:
	ba = 1
	goto S
T:
	bb = a9
	goto U
y:
	bd = 2
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = ap << (uint(bd) % 32)
	b = bY
	c = aq << (uint(bd) % 32)
	goto z
A:
	if Z != 0 {
		ab = s
		j = Z
		bg = Y
		bh = x
		goto E
	}
	b0 = base.B2i32(b == 0)
	if b == 0 {
		ar = b0
		as = Y
		at = x
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	K = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aa = b1 - K
	be = b + K
	l = (-12 - be) & 3
	if uint32(aa) < uint32(l) {
		ar = l
		as = K
		at = aa
		goto d
	}
	b2 = base.B2i32(uint32(aa-l) < uint32(c))
	if uint32(aa-l) < uint32(c) {
		ar = l
		as = K
		at = b2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c + K + l
	o = l + (be + 12)
	goto a
d:
	au = ar
	av = as
	aw = at
	goto B
C:
	m.StepsLeft = d - 1
	b4 = Fn11630(m, s, c, 4)
	a = m.M
	d = m.StepsLeft
	bf = 1
	b5 = m.G1
	if b5 == bf {
		aA = s
		aB = J
		aC = au
		aD = b
		aE = c
		aF = av
		aG = aw
		aM = aK
		aN = aL
		aH = bf
		goto c
	}
	ax = b4
	goto D
F:
	b8 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	n = b8
	ac = base.B2i32(b == 0)
	goto G
H:
	if ac == 0 {
		goto V
	}
	if uint32(j) < uint32(c) {
		az = ac
		goto e
	}
	o = n
	goto a
e:
	bk = az
	goto I
W:
	ad = (0 - ay) & 3
	cb = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bj = cb - t
	if uint32(bj) < uint32(ad) {
		az = t
		goto e
	}
	if uint32(bj-ad) < uint32(c) {
		az = t
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = ad + (c + t)
	ae = ad + ay
	goto L
V:
	t = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ay = t + b + 12
	if ay != j+n {
		goto X
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bi = t - j
	if !(uint32(ca-bi) < uint32(c)) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = bi + c
		o = n
		goto a
	}
X:
	if uint32(j) < uint32(c) {
		goto W
	}
	o = n
	goto a
J:
	m.StepsLeft = d - 1
	cd = Fn11630(m, ab, c, 4)
	a = m.M
	d = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aA = ab
		aB = J
		aC = j
		aD = b
		aE = c
		aF = n
		aG = bk
		aM = aK
		aN = aL
		aH = 2
		goto c
	}
	bl = cd
	goto K
M:
	if j == 0 {
		o = ae
		goto a
	}
	base.MemoryCopy(m, ae, n, j)
	goto N
O:
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	goto P
}
func Fn12039(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, bo, bp, bq, br, bs, f, bt, bu, bv, bw, bx, by, bz, b, W int32
	var ax, X, Y, ay, Z, bA, bB, bC, bD, bE, bF, bG, g, bH, az, aA int32
	var G, aa, d, bI, aB, bJ, aC, x, y, z, A, H, bK, aD, bL, bM int32
	var aE, aF, ab, ac, ad, bN, ae, aG, bO, aH, bP, aI, I, J, K, L int32
	var af, bQ, aJ, bR, ag, B, C, D, n, bS, bT, N, bU, ah, bV, bW int32
	var bX, E, e, h, ai, bY, bZ, b0, b1, O, aj, b2, aK, ak, b3, b4 int32
	var aL, aM, b5, aN, aO, aP, aQ, aR, b6, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, P, Q, b7, b8, b9, a1, al, R, am, ca, a2, cb, an, cc int32
	var ao, a3, cd, a4, ce, S, T, ap, cf, F, cg, ch, ci, cj, ck, o int32
	var cl, cm, cn, co, cp, cq, U, aq, ar, as, at, a5, cr, cs, ct, cu int32
	var cv, cw, cx, a6, cy, a7, i, a8, cz, cA, au, a9, ba, V, cB, bb int32
	var cC, cD, bc, j, cE, cF, cG, cH, cI, cJ, cK, cL, p, cM, cN, cO int32
	var bd, cP, av, cQ, be, bf, bg, bh, bi, cR, bj, cS, cT, cU, cV, cW int32
	var cX, cY, bk, cZ, c0, c1, c2, c3, c4, c5, bl, c6, c7, q, aw, c8 int32
	var bm, c9, da, db, dc, dd, de, df, dg, bn, dh, di, dj, dk, dl, dm int32
	var dn, r, s, t, u, v, w, do, dp, dq, dr, ds, dt, k, du, dv int32
	var dw int32
	var dx, dy int64
	_ = c9
	l = 0
	bo = m.G1
	if bo == 2 {
		goto g
	}
	b = l0
	W = l1
	ax = l
	X = l
	Y = l
	ay = l
	Z = l
h:
	bA = m.G1
	if bA == 2 {
		goto i
	}
	g = l
j:
	bH = m.G1
	if bH == 0 {
		goto k
	}
	G = W
	aa = ax
	d = ay
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	x = G
	y = aa
	z = X
	A = Y
	H = Z
n:
	bK = m.G1
	aD = 0
	if base.B2i32(bK == aD)|base.B2i32(g == aD) != 0 {
		goto o
	}
p:
	bM = m.G1
	if bM == 0 {
		ag = x
		B = y
		C = z
		D = A
		n = H
		goto b
	}
	aE = x
	aF = y
	ab = z
	ac = A
	ad = H
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	I = aE
	J = aF
	K = ab
	L = ac
	af = ad
s:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	ag = I
	B = J
	C = K
	D = L
	n = af
b:
	bS = m.G1
	if bS == 0 {
		goto v
	}
	N = ag
w:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	E = N
	e = B
	h = C
y:
	ai = D
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
B:
	b0 = m.G1
	if b0 == 0 {
		goto C
	}
	aj = ai
D:
	b2 = m.G1
	if b2 == 0 {
		goto E
	}
	ak = E
F:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
H:
	aL = ak
	aM = aj
I:
	b5 = m.G1
	if b5 == 0 {
		goto J
	}
	aO = aL
	aP = e
	aQ = h
	aR = aM
K:
	b6 = m.G1
	if b6 != 0 {
		goto L
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+192)))
	aT = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aU = aS
	aV = aT
	aW = aS - aT
	aX = 0
M:
	aY = aU
	aZ = aV
	a0 = aQ
	P = aW
	Q = aX
N:
	b7 = m.G1
	if b7 == 0 {
		goto O
	}
	S = aY
	T = aZ
	ap = a0
P:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
	av = S
R:
	cQ = m.G1
	if cQ == 0 {
		goto S
	}
	be = av
	bf = T
	bg = ap
	bh = Q
	bi = P
T:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
V:
	dn = m.G1
	if dn == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 28
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	by = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bt
	W = bz
	ax = bu
	X = bv
	Y = bw
	ay = bx
	Z = by
	goto h
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = w
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = v
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 28
	m.StepsLeft = c
	return 0
i:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	g = bG
	goto j
k:
	az = m.G0
	aA = az - 16
	m.G0 = aA
	G = base.B2i32(uint32(W) < 10000)
	aa = az
	d = aA
	goto l
m:
	if G != 0 {
		aE = G
		aF = aa
		ab = X
		ac = Y
		ad = Z
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+200)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aC = *(*int32)(unsafe.Add(a, uint32(b+204)))
	x = aC - aB
	y = b + 4
	z = b + 276
	A = aB - bJ
	H = aC
	goto n
o:
	m.StepsLeft = c - 1
	Fn11696(m, y, z, A, x, 193)
	a = m.M
	c = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		r = x
		s = y
		t = z
		u = A
		v = H
		w = 0
		goto a
	}
	goto p
r:
	ae = b + 490
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aG != 0 {
		ag = ae
		B = aG
		C = ab
		D = ac
		n = ad
		goto b
	}
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bO)
	aH = *(*int32)(unsafe.Add(a, uint32(b+200)))
	bP = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+204)))
	I = aI - aH
	J = b + 4
	K = b + 276
	L = aH - bP
	af = aI
	goto s
t:
	m.StepsLeft = c - 1
	Fn11696(m, J, K, L, I, 265)
	a = m.M
	c = m.StepsLeft
	aJ = 1
	bR = m.G1
	if bR == aJ {
		r = I
		s = J
		t = K
		u = L
		v = af
		w = aJ
		goto a
	}
	goto u
v:
	bT = *(*int32)(unsafe.Add(a, uint32(b+196)))
	N = base.B2i32(bT != 68)
	goto w
x:
	if N != 0 {
		aO = N
		aP = B
		aQ = C
		aR = D
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+112)))
	bV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bV != 3 {
		be = ah
		bf = B
		bg = C
		bh = D
		bi = n
		goto T
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b+204)))
	bX = *(*int32)(unsafe.Add(a, uint32(b+200)))
	*(*int32)(unsafe.Add(a, uint32(ah+12))) = 39
	E = b + 196
	e = bX
	h = bW
	goto y
A:
	m.StepsLeft = c - 1
	Fn12001(m, b)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		r = E
		s = e
		t = h
		u = ai
		v = n
		w = 2
		goto a
	}
	goto B
C:
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	O = b1 - 1
	switch O {
	case 0:
		aL = E
		aM = O
		goto I
	default:
		ai = O
		goto z
	case 4:
		aj = O
		goto D
	}
E:
	aK = b + 44
	*(*int32)(unsafe.Add(a, uint32(aK))) = 2
	ak = aK
	goto F
G:
	m.StepsLeft = c - 1
	Fn12001(m, b)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		r = ak
		s = e
		t = h
		u = aj
		v = n
		w = 3
		goto a
	}
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = h
	*(*int32)(unsafe.Add(a, uint32(b+188))) = e
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 68
	aN = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aY = aN
	aZ = e
	a0 = h
	P = e - aN
	Q = h - e
	goto N
L:
	aU = aO
	aV = aP
	aW = n
	aX = aR
	goto M
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(b+316)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b+320)))
	a1 = b8 + b9<<3
	al = *(*int32)(unsafe.Add(a, uint32(a1)))
	if al == 0 {
		ao = al
		goto c
	}
	R = a1 + 5
	am = al
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ca != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+196)))
	if 31 < uint32(a2) {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[98])))
	if int32(uint32(cb)>>(uint(a2)%32))&1 != 0 {
		goto Y
	}
d:
	an = *(*int32)(unsafe.Add(a, uint32(R-13)))
	if an != 0 {
		R = R - 8
		am = an
		goto X
	}
	ao = an
c:
	a3 = b + 28
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cd + 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	ce = *(*int32)(unsafe.Add(a, uint32(b)))
	dx = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = dx
	S = a4
	T = ce
	ap = ao
	goto P
Y:
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(b+483))) = uint8(cc)
	ao = am
	goto c
Q:
	F = 0
	cg = m.G1
	if cg == 2 {
		goto Z
	}
	U = T
	aq = S
	ar = F
	as = d
	at = F
	a5 = F
aa:
	cr = m.G1
	if cr == 2 {
		goto ab
	}
	a6 = F
ac:
	cy = m.G1
	if cy == 0 {
		goto ad
	}
	i = a5
	a8 = F
ae:
	cz = m.G1
	if cz == 0 {
		goto af
	}
ag:
	cB = m.G1
	bb = 0
	if base.B2i32(cB == bb)|base.B2i32(a6 == bb) != 0 {
		goto ah
	}
	bc = i
ai:
	j = bc
aj:
	cE = m.G1
	if cE == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		r = S
		s = T
		t = ap
		u = Q
		v = P
		w = 4
		goto a
	}
	av = bd
	goto R
Z:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 24
	ck = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	co = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	U = cl
	aq = cq
	ar = cm
	as = cn
	at = co
	a5 = cp
	goto aa
al:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = i
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 24
	bd = 0
	goto e
ab:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	a6 = cx
	goto ac
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	i = a7
	a8 = base.B2i32(a7 == 0)
	goto ae
af:
	if a8 != 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i+4)))
	au = *(*int32)(unsafe.Add(a, uint32(i+8)))
	a9 = cA - au
	ba = i + au
	V = (-12 - ba) & 3
	if uint32(a9) < uint32(V) {
		goto f
	}
	if !(uint32(a9-V) < 20) {
		*(*int32)(unsafe.Add(a, uint32(i+8))) = V + au + 20
		j = V + (ba + 12)
		goto aj
	}
f:
	goto ag
ah:
	m.StepsLeft = c - 1
	cC = Fn11630(m, U, 20, 4)
	a = m.M
	c = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto al
	}
	bc = cC
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aq
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(ar)
	cF = 51
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cF)
	dy = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dy
	bd = j
	goto e
S:
	m.G0 = d + 16
	m.StepsLeft = c
	return av
U:
	bj = 0
	cS = m.G1
	if cS == 2 {
		goto am
	}
	bk = bj
an:
	cZ = m.G1
	if cZ == 2 {
		goto ao
	}
	bl = bj
ap:
	c6 = m.G1
	if c6 == 0 {
		goto aq
	}
	aw = bk
ar:
	c8 = m.G1
	bm = 0
	if base.B2i32(c8 == bm)|base.B2i32(bl == bm) != 0 {
		goto as
	}
at:
	db = m.G1
	if db == 0 {
		goto au
	}
av:
	dm = m.G1
	if dm == 1 {
		r = be
		s = bf
		t = bg
		u = bh
		v = bi
		w = 5
		goto a
	}
	goto V
am:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	bk = cY
	goto an
aw:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + bn
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aw
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + bn
	goto av
ao:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bl = c5
	goto ap
aq:
	c7 = m.G0
	q = c7 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 13262
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 25167888
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 25299469
	*(*int32)(unsafe.Add(a, uint32(q))) = 25328003
	aw = q
	goto ar
as:
	m.StepsLeft = c - 1
	c9 = Fn12694(m, 28479568, 25402852, aw)
	a = m.M
	c = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aw
	}
	goto at
au:
	m.StepsLeft = c - 1
	Fn12547(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, bm, bn, bo, bp, bq, d, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, g, j, k, o, v, aC, aD, O, P, aE, Q, R int32
	var S, bE, bF, bG, bH, bI, bJ, bK, x, bL, bM, aF, bN, y, b, z int32
	var bO, aG, bP, bQ, bR, aH, T, U, V, q, bS, aI, bT, bU, A, w int32
	var W, r, s, bV, bW, bX, h, aJ, bY, bZ, B, b0, b1, b2, C, aK int32
	var aL, b3, b4, b5, t, aM, X, aN, b6, aO, Y, D, b7, aP, b8, b9 int32
	var aQ, aR, ca, aS, aT, Z, aU, aV, aa, E, F, G, H, I, ab, ac int32
	var J, ad, ae, K, cb, af, cc, cd, ce, cf, cg, l, ch, ci, cj, ck int32
	var cl, cm, cn, co, L, ag, ah, ai, aj, ak, al, aW, cp, cq, cr, cs int32
	var ct, cu, cv, aX, cw, aY, p, aZ, cx, cy, am, a0, a1, N, cz, a2 int32
	var cA, cB, a3, i, cC, cD, cE, cF, cG, cH, cI, cJ, n, cK, cL, cM int32
	var a4, a5, cN, an, cO, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var cP, bh, cQ, cR, cS, cT, cU, cV, cW, bi, cX, cY, cZ, c0, c1, c2 int32
	var c3, bj, c4, c5, u, ao, c6, bk, c7, c8, c9, da, db, dc, dd, de int32
	var bl, df, dg, dh, di, dj, dk, dl, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, dm, dn, do, dp, dq, dr, e, ds, dt, du int32
	var dv, dw, dx, dy, dz, dA, dB, dC int64
	_ = c7
	f = 0
	bm = m.G1
	if bm == 2 {
		goto h
	}
	g = l0
	j = l1
	k = l2
	o = l3
	v = l4
	aC = f
	aD = f
	O = f
	P = f
	aE = f
	Q = f
	R = f
	S = f
i:
	bE = m.G1
	if bE == 2 {
		goto j
	}
	x = f
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	y = aC
	b = aD
	z = aE
m:
	bO = m.G1
	aG = 0
	if base.B2i32(bO == aG)|base.B2i32(x == aG) != 0 {
		goto n
	}
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	T = z
	U = Q
	V = R
	q = S
q:
	bS = m.G1
	if bS == 0 {
		goto r
	}
	E = g
	F = j
	G = k
	H = o
	I = v
	ab = y
	ac = O
	J = P
	ad = T
	ae = U
	K = V
s:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(x == 1) != 0 {
		goto t
	}
	an = ac
u:
	cO = m.G1
	if cO == 0 {
		goto v
	}
	a6 = E
	a7 = F
	a8 = G
	a9 = H
	ba = I
	bb = ab
	bc = an
	bd = J
	be = ad
	bf = ae
	bg = K
w:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(x == 2) != 0 {
		goto x
	}
y:
	dl = m.G1
	if dl == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 52
	bq = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	by = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = br
	j = bD
	k = bs
	o = bt
	v = bu
	aC = bv
	aD = bw
	O = bx
	P = by
	aE = bz
	Q = bA
	R = bB
	S = bC
	goto i
c:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = aB
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aA
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 52
	m.StepsLeft = c
	return 0
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	x = bK
	goto k
l:
	bM = m.G0
	aF = bM + -64
	m.G0 = aF
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	y = bN
	b = aF
	z = g + 156
	goto m
n:
	m.StepsLeft = c - 1
	Fn11739(m, z, y, k)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ap = g
		aq = j
		ar = k
		as = o
		at = v
		au = y
		av = O
		aw = P
		ax = z
		ay = Q
		az = R
		aA = S
		aB = 0
		goto c
	}
	goto o
p:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	T = base.B2i32(aH == 0)
	U = 4
	V = aH
	q = bR
	goto q
r:
	if T == 0 {
		goto A
	}
	X = U
B:
	aN = g + 28
	b6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	Y = *(*int32)(unsafe.Add(a, uint32(g+172)))
	D = *(*int32)(unsafe.Add(a, uint32(j+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == 68 {
		goto C
	}
	aR = 8
	ca = *(*int32)(unsafe.Add(a, uint32(j+aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(o+aR)))
	aT = aS
	Z = ca - D
	aU = aS - D
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aV = D - Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	aa = *(*int32)(unsafe.Add(a, uint32(o+4)))
	dv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT - aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa - Y
	dx = *(*int64)(unsafe.Add(a, uint32(k)))
	dy = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dx
	E = X
	F = b + 32
	G = b + 24
	H = b + 16
	I = b + 8
	ab = Y
	ac = aa
	J = b7
	ad = Z
	ae = X
	K = aO
	goto s
A:
	aI = 4
	bT = *(*int32)(unsafe.Add(a, uint32(k+aI)))
	bU = base.B2i32(q == 68)
	A = bT
	w = aI
	W = V
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = *(*int32)(unsafe.Add(a, uint32(A)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	bV = base.B2i32(s == 142)
	if s == 142 {
		h = w
		goto d
	}
	if s != 86 {
		goto F
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if bX&16 != 0 {
		h = w
		goto d
	}
e:
	h = w & 65531
d:
	if q == 68 {
		t = h
		goto b
	}
	switch s - 48 {
	case 0:
		goto G
	case 1:
		goto a
	default:
	}
	if bV == 0 {
		a6 = g
		a7 = j
		a8 = k
		a9 = o
		ba = v
		bb = s
		bc = A
		bd = r
		be = bU
		bf = h
		bg = W
		goto w
	}
	aJ = r + 2
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	bZ = bY | 18
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(bZ)
	t = h
b:
	aM = W - 1
	if aM != 0 {
		A = A + 4
		w = t
		W = aM
		goto E
	}
	X = t
	goto B
F:
	if s != 48 {
		goto e
	}
	if v == 0 {
		goto e
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if bW&4 == 0 {
		goto e
	}
	h = w
	goto d
a:
	t = h & 65533
	goto b
G:
	B = *(*int32)(unsafe.Add(a, uint32(r+24)))
	if B == 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if b0 != 1 {
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	if b1&8 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(B+20)))
	C = *(*int32)(unsafe.Add(a, uint32(b2)))
	if C == 0 {
		goto a
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aK != 86 {
		goto H
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(C+2))))
	if b5&32 != 0 {
		t = h
		goto b
	}
	goto a
H:
	if aK != 142 {
		goto a
	}
	aL = C + 2
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	b4 = b3 | 18
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(b4)
	t = h
	goto b
C:
	aP = 8
	b8 = *(*int32)(unsafe.Add(a, uint32(o+aP)))
	b9 = *(*int32)(unsafe.Add(a, uint32(j+aP)))
	aQ = b9 - D
	aT = b8
	Z = aQ
	aU = aQ
	goto D
t:
	af = 0
	cc = m.G1
	if cc == 2 {
		goto I
	}
	L = J
	ag = K
	ah = E
	ai = F
	aj = G
	ak = H
	al = I
	aW = af
J:
	cp = m.G1
	if cp == 2 {
		goto K
	}
	aX = af
L:
	cw = m.G1
	if cw == 0 {
		goto M
	}
	p = aW
	aZ = af
N:
	cx = m.G1
	if cx == 0 {
		goto O
	}
P:
	cz = m.G1
	a2 = 0
	if base.B2i32(cz == a2)|base.B2i32(aX == a2) != 0 {
		goto Q
	}
	a3 = p
R:
	i = a3
S:
	cC = m.G1
	if cC == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a5 = 1
	cN = m.G1
	if cN == a5 {
		ap = E
		aq = F
		ar = G
		as = H
		at = I
		au = ab
		av = ac
		aw = J
		ax = ad
		ay = ae
		az = K
		aA = q
		aB = a5
		goto c
	}
	an = a4
	goto u
I:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 32
	cg = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(l)+28))
	co = *(*int32)(unsafe.Add(a, uint32(l)+4))
	L = ch
	ag = co
	ah = ci
	ai = cj
	aj = ck
	ak = cl
	al = cm
	aW = cn
	goto J
U:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = p
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 32
	a4 = 0
	goto f
K:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aX = cv
	goto L
M:
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	p = aY
	aZ = base.B2i32(aY == 0)
	goto N
O:
	if aZ != 0 {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p+4)))
	am = *(*int32)(unsafe.Add(a, uint32(p+8)))
	a0 = cy - am
	a1 = p + am
	N = (-12 - a1) & 3
	if uint32(a0) < uint32(N) {
		goto g
	}
	if !(uint32(a0-N) < 40) {
		*(*int32)(unsafe.Add(a, uint32(p+8))) = N + am + 40
		i = N + (a1 + 12)
		goto S
	}
g:
	goto P
Q:
	m.StepsLeft = c - 1
	cA = Fn11630(m, L, 40, 4)
	a = m.M
	c = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto U
	}
	a3 = cA
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ag
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ah)
	cD = 88
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cD)
	dz = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dC
	a4 = i
	goto f
v:
	m.G0 = b - -64
	m.StepsLeft = c
	return an
x:
	bh = 0
	cQ = m.G1
	if cQ == 2 {
		goto V
	}
	bi = bh
W:
	cX = m.G1
	if cX == 2 {
		goto X
	}
	bj = bh
Y:
	c4 = m.G1
	if c4 == 0 {
		goto Z
	}
	ao = bi
aa:
	c6 = m.G1
	bk = 0
	if base.B2i32(c6 == bk)|base.B2i32(bj == bk) != 0 {
		goto ab
	}
ac:
	c9 = m.G1
	if c9 == 0 {
		goto ad
	}
ae:
	dk = m.G1
	if dk == 1 {
		ap = a6
		aq = a7
		ar = a8
		as = a9
		at = ba
		au = bb
		av = bc
		aw = bd
		ax = be
		ay = bf
		az = bg
		aA = q
		aB = 2
		goto c
	}
	goto y
V:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bi = cW
	goto W
af:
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
	*(*int32)(unsafe.Add(a, uint32(dg))) = ao
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + bl
	goto ae
X:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	bj = c3
	goto Y
Z:
	c5 = m.G0
	u = c5 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 5033
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 25197325
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 25299469
	*(*int32)(unsafe.Add(a, uint32(u))) = 25373872
	ao = u
	goto aa
ab:
	m.StepsLeft = c - 1
	c7 = Fn12694(m, 28479568, 25402852, ao)
	a = m.M
	c = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto af
	}
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn12547(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, cQ, cR, cS, cT, cU, u, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var e, ap, U, I, V, br, bs, W, x, c4, c5, c6, c7, c8, c9, da int32
	var h, db, bt, bu, c, X, dc, bv, dd, de, df, Y, bw, dg, bx, dh int32
	var di, by, bz, bA, bB, dj, bC, bD, dk, aq, ar, aQ, aR, aS, as, dl int32
	var Z, dm, dn, do, dp, dq, J, dr, ds, dt, du, dv, dw, at, aT, aU int32
	var aV, aW, bE, dx, dy, dz, dA, dB, dC, dD, bF, dE, bG, y, bH, dF int32
	var dG, aX, bI, bJ, au, dH, bK, dI, dJ, bL, z, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, K, dS, dT, dU, bM, dV, aY, dW, d, bN, aa, bO, i int32
	var bP, dX, dY, dZ, d0, av, aw, A, j, d1, aZ, d2, d3, d4, d5, d6 int32
	var bQ, d7, d8, L, bR, d9, ea, eb, ec, ed, ee, ef, bS, eg, ab, bT int32
	var eh, bU, ei, a0, ej, bV, ek, el, bW, em, bX, en, eo, bY, a1, ep int32
	var eq, er, es, et, eu, ev, bZ, ew, ex, ey, a2, ez, a3, eA, ax, eB int32
	var ay, az, aA, eC, eD, eE, eF, b0, B, b1, b2, eG, b3, eH, b4, eI int32
	var a4, eJ, b5, eK, eL, b6, b7, aB, C, D, E, eM, aC, eN, eO, eP int32
	var eQ, eR, F, eS, eT, eU, eV, eW, eX, eY, aD, a5, a6, a7, a8, a9 int32
	var b8, eZ, e0, e1, e2, e3, e4, e5, b9, e6, ca, G, cb, e7, e8, ba int32
	var cc, cd, aE, e9, ce, fa, fb, cf, w, fc, fd, fe, ff, fg, fh, fi int32
	var fj, H, fk, fl, fm, cg, fn, ac, fo, fp, aF, fq, ad, fr, fs, ft int32
	var ae, fu, bb, fv, fw, fx, fy, fz, aG, fA, fB, fC, fD, f, af, N int32
	var ch, fE, fF, fG, fH, fI, fJ, fK, bc, fL, fM, fN, ci, fO, fP, O int32
	var cj, fQ, fR, P, fS, fT, fU, ck, fV, cl, cm, aH, ag, cn, co, fW int32
	var cp, fX, fY, fZ, cq, aI, f0, f1, ah, bd, f2, f3, cr, ai, aj, f4 int32
	var f5, f6, be, bf, bg, bh, f7, cs, f8, ct, cu, cv, cw, cx, f9, ga int32
	var gb, gc, gd, ge, aJ, gf, gg, gh, gi, gj, aK, bi, gk, cy, gl, gm int32
	var aL, gn, bj, gp, gq, gr, gs, gt, aM, gu, gv, gw, gx, g, ak, Q int32
	var cz, gy, gz, gA, gB, gC, gD, gE, bk, gF, gG, gH, cA, gI, gJ, R int32
	var cB, gK, gL, S, gM, gN, gO, cC, gP, cD, cE, aN, al, cF, cG, gQ int32
	var cH, gR, gS, gT, cI, aO, gU, gV, am, bl, gW, gX, cJ, an, ao, gY int32
	var gZ, g0, bm, bn, bo, bp, g1, cK, g2, cL, cM, cN, cO, cP, g3, g4 int32
	var g5, g6, g7, g8, aP, g9, ha, hb, hc, bq, hd, k, l, n, o, p int32
	var q, r, s, t, he, hf, hg, hh, hi, hj, v, hk, hl, hm int32
	var hn, ho, hp, hq, hr, hs int64
	T = 0
	cQ = m.G1
	if cQ == 2 {
		goto q
	}
	e = l0
	ap = l1
	U = l2
	I = l3
	V = l4
	br = T
	bs = T
	W = T
	x = T
r:
	c4 = m.G1
	if c4 == 2 {
		goto s
	}
	h = T
t:
	db = m.G1
	if db == 0 {
		goto u
	}
	c = br
	X = bs
v:
	dc = m.G1
	bv = 0
	if base.B2i32(dc == bv)|base.B2i32(h == bv) != 0 {
		goto w
	}
x:
	de = m.G1
	df = m.G1
	if df != 0 {
		goto y
	}
	Y = base.B2i32(ap == 2)
z:
	if Y != 0 {
		goto A
	}
	bw = 1
B:
	if bw != 0 {
		goto C
	}
	d = e
	bN = Y
	aa = U
	bO = I
	i = V
	bP = X
D:
	dX = m.G1
	if dX == 0 {
		goto E
	}
	av = bN
	aw = bO
	A = bP
	j = W
F:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	a3 = aw
H:
	eA = m.G1
	if eA != 0 {
		goto I
	}
	ax = base.B2i32(a3 == 0)
J:
	eB = m.G1
	if eB == 0 {
		goto K
	}
	ay = av
	az = aa
	aA = ax
L:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
N:
	eE = m.G1
	if eE == 0 {
		goto O
	}
	b0 = ay
P:
	B = b0
	b1 = az
	b2 = aA
Q:
	eG = m.G1
	if eG == 0 {
		goto R
	}
	aB = b1
	C = b2
	D = A
	E = x
S:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(h == 5) != 0 {
		goto T
	}
	ac = B
U:
	fo = m.G1
	if fo == 0 {
		goto V
	}
	aF = aB
W:
	fq = m.G1
	if fq == 0 {
		goto X
	}
	ad = aF
Y:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(h == 6) != 0 {
		goto Z
	}
	ae = ac
aa:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(h == 7) != 0 {
		goto ab
	}
ac:
	gj = m.G1
	if gj == 0 {
		bq = ae
		goto i
	}
	aK = ae
	bi = ad
ad:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(h == 8) != 0 {
		goto ae
	}
	aL = aK
af:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(h == 9) != 0 {
		goto ag
	}
ah:
	bq = aL
i:
	hd = m.G1
	if hd == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 36
	cU = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(u)))
	cW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	c1 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	c2 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = cV
	ap = c3
	U = cW
	I = cX
	V = cY
	br = cZ
	bs = c0
	W = c1
	x = c2
	goto r
a:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = t
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = s
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 36
	m.StepsLeft = b
	return 0
s:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	h = da
	goto t
u:
	bt = m.G0
	bu = bt - 48
	m.G0 = bu
	c = bu
	X = bt
	goto v
w:
	m.StepsLeft = b - 1
	Fn12001(m, e)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		k = e
		l = ap
		n = U
		o = I
		p = V
		q = X
		r = W
		s = x
		t = 0
		goto a
	}
	goto x
y:
	Y = ap
	goto z
A:
	bw = de
	goto B
C:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(h == 1) != 0 {
		goto aj
	}
ak:
	di = m.G1
	if di == 0 {
		goto al
	}
	aq = e
	ar = Y
	aQ = U
	aR = I
	aS = V
	as = X
am:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(h == 2) != 0 {
		goto an
	}
	aY = ar
ao:
	dW = m.G1
	if dW == 0 {
		bq = aY
		goto i
	}
	d = aq
	bN = aY
	aa = aQ
	bO = aR
	i = aS
	bP = as
	goto D
aj:
	m.StepsLeft = b - 1
	Fn12131(m, e, I)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dh = m.G1
	if dh == bx {
		k = e
		l = Y
		n = U
		o = I
		p = V
		q = X
		r = W
		s = x
		t = bx
		goto a
	}
	goto ak
al:
	by = *(*int32)(unsafe.Add(a, uint32(e+172)))
	bz = *(*int32)(unsafe.Add(a, uint32(e+192)))
	bA = *(*int32)(unsafe.Add(a, uint32(e+188)))
	bB = e + 28
	dj = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = dj + 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	bD = bz - bA
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bA - by
	dk = *(*int32)(unsafe.Add(a, uint32(e)))
	hn = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hn
	aq = dk
	ar = c + 24
	aQ = bD
	aR = by
	aS = bz
	as = bC
	goto am
an:
	Z = 0
	dm = m.G1
	if dm == 2 {
		goto ap
	}
	at = aq
	aT = as
	aU = Z
	aV = ar
	aW = Z
	bE = Z
aq:
	dx = m.G1
	if dx == 2 {
		goto ar
	}
	bF = Z
as:
	dE = m.G1
	if dE == 0 {
		goto at
	}
	y = bE
	bH = Z
au:
	dF = m.G1
	if dF == 0 {
		goto av
	}
aw:
	dH = m.G1
	bK = 0
	if base.B2i32(dH == bK)|base.B2i32(bF == bK) != 0 {
		goto ax
	}
	bL = y
ay:
	z = bL
az:
	dK = m.G1
	if dK == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dV = m.G1
	if dV == 1 {
		k = aq
		l = ar
		n = aQ
		o = aR
		p = aS
		q = as
		r = W
		s = x
		t = 2
		goto a
	}
	aY = bM
	goto ao
ap:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 24
	dq = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(J)))
	ds = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(J)+12))
	du = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	at = dr
	aT = dw
	aU = ds
	aV = dt
	aW = du
	bE = dv
	goto aq
aB:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(K))) = at
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = y
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 24
	bM = 0
	goto j
ar:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bF = dD
	goto as
at:
	bG = *(*int32)(unsafe.Add(a, uint32(at)))
	y = bG
	bH = base.B2i32(bG == 0)
	goto au
av:
	if bH != 0 {
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bI = dG - aX
	bJ = y + aX
	au = (-12 - bJ) & 3
	if uint32(bI) < uint32(au) {
		goto k
	}
	if !(uint32(bI-au) < 20) {
		*(*int32)(unsafe.Add(a, uint32(y+8))) = au + aX + 20
		z = au + (bJ + 12)
		goto az
	}
k:
	goto aw
ax:
	m.StepsLeft = b - 1
	dI = Fn11630(m, at, 20, 4)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto aB
	}
	bL = dI
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aT
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(aU)
	dL = 51
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(dL)
	ho = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ho
	bM = z
	goto j
E:
	dY = *(*int32)(unsafe.Add(a, uint32(d+192)))
	dZ = *(*int32)(unsafe.Add(a, uint32(d+188)))
	d0 = *(*int32)(unsafe.Add(a, uint32(d+196)))
	av = 0
	aw = d0
	A = dZ
	j = dY
	goto F
G:
	aZ = 0
	d2 = m.G1
	if d2 == 2 {
		goto aC
	}
	L = aw
	bR = aZ
aD:
	d9 = m.G1
	if d9 == 2 {
		goto aE
	}
	bS = aZ
aF:
	eg = m.G1
	if eg == 0 {
		goto aG
	}
	ab = bR
	bT = aZ
aH:
	eh = m.G1
	if eh == 0 {
		goto aI
	}
	a0 = L
aJ:
	ej = m.G1
	bV = 0
	if base.B2i32(ej == bV)|base.B2i32(bS == bV) != 0 {
		goto aK
	}
aL:
	el = m.G1
	if el == 0 {
		goto aM
	}
	bW = a0
aN:
	em = m.G1
	if em == 0 {
		goto aO
	}
	bX = bW
aP:
	en = m.G1
	if en == 0 {
		goto aQ
	}
	bY = ab
aR:
	a1 = bY
l:
	ep = m.G1
	if ep == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ez = m.G1
	if ez == 1 {
		k = d
		l = av
		n = aa
		o = aw
		p = i
		q = A
		r = j
		s = x
		t = 3
		goto a
	}
	a3 = a2
	goto H
aC:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 8
	d6 = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	L = d7
	bR = d8
	goto aD
aT:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = a0
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = ab
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 8
	a2 = 0
	goto f
aE:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bS = ef
	goto aF
aG:
	ab = 0
	bT = L - 1
	goto aH
aI:
	switch bT {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		a1 = ab
		goto l
	default:
		bX = L
		goto aP
	case 26, 156, 158, 159, 160, 161, 162, 163:
		bW = L
		goto aN
	}
	bU = *(*int32)(unsafe.Add(a, uint32(L*12)+uint32(_consts[99])))
	ei = base.B2i32(bU == 0)
	if bU == 0 {
		a1 = ab
		goto l
	}
	a0 = ei
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn12604(m, 25308036, 25299469, 13365, 25223977)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto aT
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	a2 = 1
	goto f
aQ:
	eo = *(*int32)(unsafe.Add(a, uint32(bX*12)+uint32(_consts[99])))
	bY = base.B2i32(eo == 0)
	goto aR
aS:
	a2 = a1
	goto f
I:
	ax = a3
	goto J
K:
	if ax != 0 {
		B = av
		b1 = aa
		b2 = ax
		goto Q
	}
	ay = c + 40
	az = aa & 4
	aA = (i + 1) & 65535
	goto L
M:
	m.StepsLeft = b - 1
	Fn12041(m, ay, d, 48, az, 101, aA)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		k = d
		l = ay
		n = az
		o = aA
		p = i
		q = A
		r = j
		s = x
		t = 4
		goto a
	}
	goto N
O:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b0 = eF
	goto P
R:
	b3 = d + 28
	eH = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = eH + 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	eI = *(*int32)(unsafe.Add(a, uint32(d+172)))
	a4 = A - eI
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if B == 0 {
		goto aU
	}
	eK = *(*int32)(unsafe.Add(a, uint32(B+12)))
	eL = *(*int32)(unsafe.Add(a, uint32(B+8)))
	b6 = j - A
	b7 = eK + (eL - a4)
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a4
	hp = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hq
	aB = b4
	C = c + 16
	D = c + 8
	E = eJ
	goto S
aU:
	b5 = j - A
	b6 = b5
	b7 = b5
	goto aV
T:
	aC = 0
	eN = m.G1
	if eN == 2 {
		goto aW
	}
	aD = E
	a5 = aB
	a6 = aC
	a7 = C
	a8 = D
	a9 = B
	b8 = aC
aX:
	eZ = m.G1
	if eZ == 2 {
		goto aY
	}
	b9 = aC
aZ:
	e6 = m.G1
	if e6 == 0 {
		goto a0
	}
	G = b8
	cb = aC
a1:
	e7 = m.G1
	if e7 == 0 {
		goto a2
	}
a3:
	e9 = m.G1
	ce = 0
	if base.B2i32(e9 == ce)|base.B2i32(b9 == ce) != 0 {
		goto a4
	}
	cf = G
a5:
	w = cf
a6:
	fc = m.G1
	if fc == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fn = m.G1
	if fn == 1 {
		k = d
		l = B
		n = aB
		o = C
		p = i
		q = D
		r = j
		s = E
		t = 5
		goto a
	}
	ac = cg
	goto U
aW:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 28
	eR = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(F)))
	eT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(F)+24))
	eY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aD = eS
	a5 = eY
	a6 = eT
	a7 = eU
	a8 = eV
	a9 = eW
	b8 = eX
	goto aX
a8:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aD
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = G
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 28
	cg = 0
	goto m
aY:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	b9 = e5
	goto aZ
a0:
	ca = *(*int32)(unsafe.Add(a, uint32(aD)))
	G = ca
	cb = base.B2i32(ca == 0)
	goto a1
a2:
	if cb != 0 {
		goto n
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(G+8)))
	cc = e8 - ba
	cd = G + ba
	aE = (-12 - cd) & 3
	if uint32(cc) < uint32(aE) {
		goto n
	}
	if !(uint32(cc-aE) < 28) {
		*(*int32)(unsafe.Add(a, uint32(G+8))) = aE + ba + 28
		w = aE + (cd + 12)
		goto a6
	}
n:
	goto a3
a4:
	m.StepsLeft = b - 1
	fa = Fn11630(m, aD, 28, 4)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		goto a8
	}
	cf = fa
	goto a5
a7:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = a9
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = a5
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(a6)
	fd = 140
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(fd)
	hr = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = hs
	cg = w
	goto m
V:
	fp = *(*int32)(unsafe.Add(a, uint32(d+196)))
	aF = base.B2i32(fp != 3)
	goto W
X:
	if aF != 0 {
		aK = ac
		bi = aF
		goto ad
	}
	ad = (i + 1) & 65535
	goto Y
Z:
	m.StepsLeft = b - 1
	fs = Fn12156(m, d, ac, ad)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		k = d
		l = ac
		n = ad
		o = C
		p = i
		q = D
		r = j
		s = E
		t = 6
		goto a
	}
	ae = fs
	goto aa
ab:
	bb = 0
	fv = m.G1
	if fv == 2 {
		goto a9
	}
	f = d
	af = ae
	N = 1
	ch = bb
ba:
	fE = m.G1
	if fE == 2 {
		goto bb
	}
	bc = bb
bc:
	fL = m.G1
	if fL == 0 {
		goto bd
	}
	O = ch
	cj = bb
be:
	fQ = m.G1
	fR = m.G1
	if fR != 0 {
		goto bf
	}
	switch O {
	case 0:
		goto bg
	default:
		ai = N
		aj = O
	case 8:
		goto bh
	case 9:
		goto bi
	}
d:
	f4 = m.G1
	if f4 == 0 {
		goto bj
	}
	be = f
	bf = af
	bg = ai
	bh = aj
bk:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(bc == 1) != 0 {
		goto bl
	}
b:
	gi = m.G1
	if gi == 1 {
		k = d
		l = ae
		n = ad
		o = C
		p = i
		q = D
		r = j
		s = E
		t = 7
		goto a
	}
	goto ac
a9:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 16
	fz = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(aG)))
	fB = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	f = fA
	af = fB
	N = fC
	ch = fD
	goto ba
o:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = cx
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ct
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = cw
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 16
	goto b
bb:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bc = fK
	goto bc
bd:
	if N != 0 {
		goto bm
	}
bn:
	fN = *(*int32)(unsafe.Add(a, uint32(f+320)))
	ci = fN << 3
	fO = *(*int32)(unsafe.Add(a, uint32(f+316)))
	fP = *(*int32)(unsafe.Add(a, uint32(ci+fO)))
	O = fP - 16
	cj = ci
	goto be
bm:
	fM = *(*int32)(unsafe.Add(a, uint32(f+196)))
	if fM == 54 {
		goto b
	}
	goto bn
g:
	f2 = m.G1
	if f2 == 0 {
		goto bo
	}
	cr = ah
bp:
	ai = cr
	aj = bd
	goto d
bf:
	aH = N
	ag = O
	cn = cj
bq:
	if cn != 0 {
		goto br
	}
	co = 1
bs:
	if co != 0 {
		goto bt
	}
	aI = aH
bu:
	f0 = m.G1
	if f0 == 0 {
		goto bv
	}
	ah = aI
	bd = ag
	goto g
bi:
	fV = base.B2i32(N == 0)
	if N == 0 {
		ai = fV
		aj = O
		goto d
	}
	cl = f + 196
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aH = cm
	ag = cl
	cn = base.B2i32(cm != 15)
	goto bq
bg:
	fU = *(*int32)(unsafe.Add(a, uint32(f+196)))
	ck = fU - 3
	switch ck {
	case 0, 8:
		goto b
	default:
		ai = ck
		aj = O
		goto d
	}
bh:
	P = *(*int32)(unsafe.Add(a, uint32(f+196)))
	fS = base.B2i32(17 < uint32(P))
	if 17 < uint32(P) {
		ah = P
		bd = fS
		goto g
	}
	fT = base.B2i32(int32(1)<<(uint(P)%32)&165896 == 0)
	if int32(1)<<(uint(P)%32)&165896 == 0 {
		ah = P
		bd = fT
		goto g
	}
	goto b
br:
	co = fQ
	goto bs
bt:
	fW = m.G1
	cp = 0
	if base.B2i32(fW == cp)|base.B2i32(bc == cp) != 0 {
		goto bw
	}
bx:
	fY = m.G1
	if fY != 0 {
		goto by
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	cq = fZ
bz:
	aI = cq
	goto bu
bw:
	m.StepsLeft = b - 1
	Fn12001(m, f)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		ct = f
		cu = af
		cv = aH
		cw = ag
		cx = 0
		goto o
	}
	goto bx
by:
	cq = aH
	goto bz
bv:
	f1 = base.B2i32(aI == 17)
	if aI == 17 {
		goto b
	}
	ai = f1
	aj = ag
	goto d
bo:
	f3 = base.B2i32(ah == 54)
	if ah == 54 {
		goto b
	}
	cr = f3
	goto bp
bj:
	f5 = *(*int32)(unsafe.Add(a, uint32(af+8)))
	f6 = *(*int32)(unsafe.Add(a, uint32(af+12)))
	be = f + 276
	bf = f6
	bg = f + 4
	bh = f5
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn11696(m, bg, be, bh, bf, 299)
	a = m.M
	b = m.StepsLeft
	cs = 1
	f8 = m.G1
	if f8 == cs {
		ct = be
		cu = bf
		cv = bg
		cw = bh
		cx = cs
		goto o
	}
	goto b
ae:
	cy = 1
	m.StepsLeft = b - 1
	gl = Fn12188(m, d, aK, cy, 0)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == cy {
		k = d
		l = aK
		n = bi
		o = C
		p = i
		q = D
		r = j
		s = E
		t = 8
		goto a
	}
	aL = gl
	goto af
ag:
	bj = 0
	gp = m.G1
	if gp == 2 {
		goto bA
	}
	g = d
	ak = aL
	Q = 1
	cz = bj
bB:
	gy = m.G1
	if gy == 2 {
		goto bC
	}
	bk = bj
bD:
	gF = m.G1
	if gF == 0 {
		goto bE
	}
	R = cz
	cB = bj
bF:
	gK = m.G1
	gL = m.G1
	if gL != 0 {
		goto bG
	}
	switch R {
	case 0:
		goto bH
	default:
		an = Q
		ao = R
	case 8:
		goto bI
	case 9:
		goto bJ
	}
e:
	gY = m.G1
	if gY == 0 {
		goto bK
	}
	bm = g
	bn = ak
	bo = an
	bp = ao
bL:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(bk == 1) != 0 {
		goto bM
	}
c:
	hc = m.G1
	if hc == 1 {
		k = d
		l = aL
		n = bi
		o = C
		p = i
		q = D
		r = j
		s = E
		t = 9
		goto a
	}
	goto ah
bA:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 16
	gt = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(aM)))
	gv = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	g = gu
	ak = gv
	Q = gw
	cz = gx
	goto bB
p:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = cP
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = cL
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = cO
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 16
	goto c
bC:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	bk = gE
	goto bD
bE:
	if Q != 0 {
		goto bN
	}
bO:
	gH = *(*int32)(unsafe.Add(a, uint32(g+320)))
	cA = gH << 3
	gI = *(*int32)(unsafe.Add(a, uint32(g+316)))
	gJ = *(*int32)(unsafe.Add(a, uint32(cA+gI)))
	R = gJ - 16
	cB = cA
	goto bF
bN:
	gG = *(*int32)(unsafe.Add(a, uint32(g+196)))
	if gG == 54 {
		goto c
	}
	goto bO
h:
	gW = m.G1
	if gW == 0 {
		goto bP
	}
	cJ = am
bQ:
	an = cJ
	ao = bl
	goto e
bG:
	aN = Q
	al = R
	cF = cB
bR:
	if cF != 0 {
		goto bS
	}
	cG = 1
bT:
	if cG != 0 {
		goto bU
	}
	aO = aN
bV:
	gU = m.G1
	if gU == 0 {
		goto bW
	}
	am = aO
	bl = al
	goto h
bJ:
	gP = base.B2i32(Q == 0)
	if Q == 0 {
		an = gP
		ao = R
		goto e
	}
	cD = g + 196
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aN = cE
	al = cD
	cF = base.B2i32(cE != 15)
	goto bR
bH:
	gO = *(*int32)(unsafe.Add(a, uint32(g+196)))
	cC = gO - 3
	switch cC {
	case 0, 8:
		goto c
	default:
		an = cC
		ao = R
		goto e
	}
bI:
	S = *(*int32)(unsafe.Add(a, uint32(g+196)))
	gM = base.B2i32(17 < uint32(S))
	if 17 < uint32(S) {
		am = S
		bl = gM
		goto h
	}
	gN = base.B2i32(int32(1)<<(uint(S)%32)&165896 == 0)
	if int32(1)<<(uint(S)%32)&165896 == 0 {
		am = S
		bl = gN
		goto h
	}
	goto c
bS:
	cG = gK
	goto bT
bU:
	gQ = m.G1
	cH = 0
	if base.B2i32(gQ == cH)|base.B2i32(bk == cH) != 0 {
		goto bX
	}
bY:
	gS = m.G1
	if gS != 0 {
		goto bZ
	}
	gT = *(*int32)(unsafe.Add(a, uint32(al)))
	cI = gT
b0:
	aO = cI
	goto bV
bX:
	m.StepsLeft = b - 1
	Fn12001(m, g)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		cL = g
		cM = ak
		cN = aN
		cO = al
		cP = 0
		goto p
	}
	goto bY
bZ:
	cI = aN
	goto b0
bW:
	gV = base.B2i32(aO == 17)
	if aO == 17 {
		goto c
	}
	an = gV
	ao = al
	goto e
bP:
	gX = base.B2i32(am == 54)
	if am == 54 {
		goto c
	}
	cJ = gX
	goto bQ
bK:
	gZ = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	g0 = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	bm = g + 276
	bn = g0
	bo = g + 4
	bp = gZ
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn11696(m, bo, bm, bp, bn, 299)
	a = m.M
	b = m.StepsLeft
	cK = 1
	g2 = m.G1
	if g2 == cK {
		cL = bm
		cM = bn
		cN = bo
		cO = bp
		cP = cK
		goto p
	}
	goto c
ai:
	m.G0 = c + 48
	m.StepsLeft = b
	return bq
}
func Fn12125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, bd, be, bf, bg, bh, f, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, Q, b, g, A, B, aB, aC, an, ao, ap, aq, bt, bu, bv int32
	var bw, bx, by, bz, i, bA, bB, aD, e, R, bC, bD, bE, bF, bG, G int32
	var S, T, U, V, bH, aE, aF, bI, bJ, bK, bL, bM, aG, bN, bO, W int32
	var X, bP, bQ, bR, bS, bT, bU, bV, aH, bW, bX, aI, aJ, bY, aK, bZ int32
	var b0, b1, aL, b2, aM, b3, b4, b5, b6, b7, b8, aN, b9, ca, cb, cc int32
	var cd, Y, Z, aa, ab, ac, ce, aO, cf, aP, ar, as, at, x, cg, ch int32
	var aQ, y, ci, cj, ck, cl, aR, cm, aS, H, ad, C, D, I, cn, co int32
	var cp, cq, E, cr, cs, ct, ae, cu, aT, cv, cw, J, cx, aU, aV, aW int32
	var cy, F, af, K, ag, au, cz, cA, L, cB, cC, cD, cE, cF, N, ah int32
	var ai, O, aj, cG, aX, cH, cI, cJ, cK, cL, aY, cM, cN, ak, al, cO int32
	var cP, cQ, cR, cS, cT, cU, aZ, cV, cW, a0, a1, cX, a2, cY, cZ, c0 int32
	var a3, c1, a4, c2, c3, c4, c5, c6, c7, a5, c8, c9, da, db, dc, av int32
	var aw, am, ax, dd, de, df, ay, az, dg, d, P, a6, dh, di, a7, a8 int32
	var dj, dk, dl, a9, dm, dn, ba, do, aA, dp, dq, bb, dr, ds, dt, du int32
	var dv, dw, k, j, bc, z, dx, l, n, o, p, q, r, s, t, u int32
	var v, dy, dz, dA, dB, dC, dD, h, dE, dF, dG int32
	var dH, dI, dJ int64
	w = 0
	bd = m.G1
	if bd == 2 {
		goto j
	}
	Q = l0
	b = l1
	g = l2
	A = l3
	B = l4
	aB = w
	aC = w
	an = w
	ao = w
	ap = w
	aq = w
k:
	bt = m.G1
	if bt == 2 {
		goto l
	}
	i = w
m:
	bA = m.G1
	if bA == 0 {
		goto n
	}
	e = aB
	R = aC
o:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	G = R
	S = an
	T = ao
	U = ap
	V = aq
q:
	bH = m.G1
	aE = 0
	if base.B2i32(bH == aE)|base.B2i32(i == aE) != 0 {
		goto r
	}
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	Y = G
	Z = S
	aa = T
	ab = U
	ac = V
u:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
w:
	aP = Y
	ar = Z
	as = aa
	at = ab
	x = ac
x:
	cg = m.G1
	if cg == 0 {
		goto y
	}
	y = aP
z:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	H = A
	ad = B
	C = ar
	D = as
	I = at
D:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	cp = m.G1
	if cp == 0 {
		goto G
	}
	E = ad
H:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
J:
	ct = m.G1
	if ct != 0 {
		goto K
	}
	ae = e + 24
L:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(i == 5) != 0 {
		goto M
	}
	J = ae
N:
	cx = m.G1
	if cx == 0 {
		goto O
	}
	F = E
	af = y
	K = C
	ag = D
	au = I
P:
	cz = m.G1
	if cz == 0 {
		goto Q
	}
	N = g
	ah = F
	ai = af
	O = K
	aj = au
R:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(i == 6) != 0 {
		goto S
	}
T:
	dc = m.G1
	if dc == 0 {
		goto U
	}
	av = b
	aw = N
	am = ah
	ax = ag
V:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(i == 7) != 0 {
		goto W
	}
X:
	df = m.G1
	if df == 0 {
		z = O
		goto d
	}
	ay = am
	az = O
f:
	dg = m.G1
	if dg == 0 {
		goto Y
	}
	bc = az
Z:
	z = bc
d:
	dx = m.G1
	if dx == 0 {
		goto aa
	}
ab:
	m.StepsLeft = c
	return
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 44
	bh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	br = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = bi
	b = bs
	g = bj
	A = bk
	B = bl
	aB = bm
	aC = bn
	an = bo
	ao = bp
	ap = bq
	aq = br
	goto k
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = v
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = u
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 44
	m.StepsLeft = c
	return
l:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	i = bz
	goto m
n:
	bB = m.G0
	aD = bB - 48
	m.G0 = aD
	e = aD
	R = base.B2i32(uint32(g) < 47)
	goto o
p:
	if R != 0 {
		aP = R
		ar = an
		as = ao
		at = ap
		x = aq
		goto x
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bE = *(*int32)(unsafe.Add(a, uint32(b+204)))
	bF = *(*int32)(unsafe.Add(a, uint32(b+196)))
	bG = *(*int32)(unsafe.Add(a, uint32(b+200)))
	G = bG
	S = bD
	T = bE
	U = e + 24
	V = bF
	goto q
r:
	aF = 0
	bI = m.G1
	if bI == 2 {
		goto ac
	}
	W = U
	X = V
ad:
	bP = m.G1
	if bP == 2 {
		goto ae
	}
	aH = aF
af:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto ag
	}
	aI = base.B2i32(4294967125 < uint32(X-171))
ah:
	if aI != 0 {
		goto ai
	}
	aJ = 1
aj:
	if aJ != 0 {
		goto ak
	}
al:
	b1 = m.G1
	if b1 == 0 {
		goto am
	}
g:
	cc = m.G1
	if cc == 1 {
		l = b
		n = g
		o = A
		p = B
		q = G
		r = S
		s = T
		t = U
		u = V
		v = 0
		goto a
	}
	goto s
ac:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 8
	bM = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(aG)))
	bO = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	W = bN
	X = bO
	goto ad
an:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = W
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = X
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	goto g
ae:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aH = bV
	goto af
ag:
	aI = aF
	goto ah
ai:
	aJ = bW
	goto aj
ak:
	bY = m.G1
	aK = 0
	if base.B2i32(bY == aK)|base.B2i32(aH == aK) != 0 {
		goto ao
	}
ap:
	b0 = m.G1
	if b0 == 0 {
		goto aq
	}
	goto al
ao:
	m.StepsLeft = c - 1
	Fn12604(m, 25373955, 25299253, 723, 25249740)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto an
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aL = X << 1
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+uint32(_consts[100]))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+uint32(_consts[101]))))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = b2 - aM
	*(*int32)(unsafe.Add(a, uint32(W))) = aM + 27892976
	goto g
t:
	dH = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dH
	Y = T - G
	Z = G - S
	aa = e + 8
	ab = b + 4
	ac = b + 276
	goto u
v:
	m.StepsLeft = c - 1
	Fn11702(m, ab, ac, Z, Y, 281, aa)
	a = m.M
	c = m.StepsLeft
	aO = 1
	cf = m.G1
	if cf == aO {
		l = b
		n = g
		o = A
		p = B
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = aO
		goto a
	}
	goto w
y:
	ch = *(*int32)(unsafe.Add(a, uint32(b+204)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ch
	aQ = b + 196
	dI = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dI
	y = aQ
	goto z
A:
	m.StepsLeft = c - 1
	Fn12001(m, b)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		l = b
		n = g
		o = A
		p = B
		q = y
		r = ar
		s = as
		t = at
		u = x
		v = 2
		goto a
	}
	goto B
C:
	cl = *(*int32)(unsafe.Add(a, uint32(b+184)))
	aR = 12
	cm = *(*int32)(unsafe.Add(a, uint32(cl*aR)+uint32(_consts[102])))
	aS = base.B2i32(uint32(g) < uint32(aR))
	H = aS | A&4
	ad = (B + 1) & 65535
	C = e + 16
	D = cm
	I = aS
	goto D
E:
	m.StepsLeft = c - 1
	Fn12041(m, C, b, D, H, 282, ad)
	a = m.M
	c = m.StepsLeft
	co = m.G1
	if co == 1 {
		l = b
		n = g
		o = H
		p = ad
		q = y
		r = C
		s = D
		t = I
		u = x
		v = 3
		goto a
	}
	goto F
G:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = cq
	goto H
I:
	m.StepsLeft = c - 1
	Fn12164(m, b, E, 2)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		l = b
		n = g
		o = H
		p = E
		q = y
		r = C
		s = D
		t = I
		u = x
		v = 4
		goto a
	}
	goto J
K:
	ae = H
	goto L
M:
	aT = 1
	m.StepsLeft = c - 1
	cv = Fn12195(m, b, ae, E, 25377961, aT)
	a = m.M
	c = m.StepsLeft
	cw = m.G1
	if cw == aT {
		l = b
		n = g
		o = ae
		p = E
		q = y
		r = C
		s = D
		t = I
		u = x
		v = 5
		goto a
	}
	J = cv
	goto N
O:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	aW = aV * 12
	cy = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[99])))
	F = cy
	af = aW + 28477504
	K = aU
	ag = aV
	au = base.B2i32(7 < uint32(aU))
	goto P
Q:
	if au != 0 {
		ay = F
		az = K
		goto f
	}
	cA = base.B2i32(int32(1)<<(uint(K)%32)&156 == 0)
	if int32(1)<<(uint(K)%32)&156 == 0 {
		ay = F
		az = cA
		goto f
	}
	L = 8
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if cB&1 == 0 {
		z = L
		goto d
	}
	if uint32(F) < 13 {
		z = L
		goto d
	}
	if uint32(F) < uint32(g) {
		z = L
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if cC == 18 {
		z = L
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b+172)))
	cE = *(*int32)(unsafe.Add(a, uint32(b+204)))
	cF = *(*int32)(unsafe.Add(a, uint32(b+200)))
	N = cF
	ah = cD
	ai = cE
	O = L
	aj = e + 40
	goto R
S:
	aX = 0
	cH = m.G1
	if cH == 2 {
		goto ar
	}
	ak = aj
	al = ag
as:
	cO = m.G1
	if cO == 2 {
		goto at
	}
	aZ = aX
au:
	cV = m.G1
	cW = m.G1
	if cW != 0 {
		goto av
	}
	a0 = base.B2i32(4294967125 < uint32(al-171))
aw:
	if a0 != 0 {
		goto ax
	}
	a1 = 1
ay:
	if a1 != 0 {
		goto az
	}
aA:
	c0 = m.G1
	if c0 == 0 {
		goto aB
	}
h:
	db = m.G1
	if db == 1 {
		l = b
		n = N
		o = J
		p = ah
		q = ai
		r = O
		s = ag
		t = aj
		u = x
		v = 6
		goto a
	}
	goto T
ar:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aY)))
	cN = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ak = cM
	al = cN
	goto as
aC:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ak
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = al
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 8
	goto h
at:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aZ = cU
	goto au
av:
	a0 = aX
	goto aw
ax:
	a1 = cV
	goto ay
az:
	cX = m.G1
	a2 = 0
	if base.B2i32(cX == a2)|base.B2i32(aZ == a2) != 0 {
		goto aD
	}
aE:
	cZ = m.G1
	if cZ == 0 {
		goto aF
	}
	goto aA
aD:
	m.StepsLeft = c - 1
	Fn12604(m, 25373955, 25299253, 723, 25249740)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aC
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	a3 = al << 1
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+uint32(_consts[100]))))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+uint32(_consts[101]))))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = c1 - a4
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4 + 27892976
	goto h
U:
	dJ = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e))) = dJ
	av = b + 276
	aw = ai - N
	am = N - ah
	ax = b + 4
	goto V
W:
	m.StepsLeft = c - 1
	Fn11702(m, ax, av, am, aw, 91, e)
	a = m.M
	c = m.StepsLeft
	de = m.G1
	if de == 1 {
		l = av
		n = aw
		o = J
		p = am
		q = ai
		r = O
		s = ax
		t = aj
		u = x
		v = 7
		goto a
	}
	goto X
Y:
	if 9 <= uint32(ay) {
		goto aG
	}
aH:
	bc = 0
	goto Z
aG:
	d = J
	P = 0
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	switch a6 - 107 {
	case 0:
		goto aI
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 37, 38, 39, 40, 41, 42, 43, 44:
		k = P
		goto c
	case 22:
		goto aJ
	case 26:
		goto aK
	case 36:
		goto aL
	case 45:
		goto aM
	default:
	}
	switch a6 - 17 {
	case 0:
		goto aN
	default:
		k = P
	case 2:
		goto aO
	}
c:
	j = k
b:
	if j != 0 {
		z = 2
		goto d
	}
	goto aH
aK:
	dw = *(*int32)(unsafe.Add(a, uint32(d+24)))
	k = base.B2i32(dw != 0)
	goto c
aJ:
	dv = *(*int32)(unsafe.Add(a, uint32(d+16)))
	d = dv
	goto i
aM:
	dt = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if dt != 0 {
		k = P
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(d+32)))
	j = base.B2i32(du != 0)
	goto b
aL:
	dq = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if dq != 0 {
		k = P
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if bb == 0 {
		goto aP
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	j = base.B2i32(ds != 14)
	goto b
aO:
	a7 = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if a7 != 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d+68)))
	if a8 != 0 {
		goto aQ
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if dk == 0 {
		goto e
	}
aR:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if dl&16 != 0 {
		goto e
	}
	a9 = 1
	dm = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if dm == 0 {
		k = a9
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if dn != 0 {
		k = a9
		goto c
	}
e:
	ba = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if ba == 0 {
		goto aS
	}
	if a7 != 0 {
		goto aT
	}
	do = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if do != 0 {
		goto aU
	}
	aA = 0
	dp = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if dp == aA {
		d = ba
		P = aA
		goto i
	}
	k = aA
	goto c
aI:
	di = *(*int32)(unsafe.Add(a, uint32(d+16)))
	j = base.B2i32(di != 0)
	goto b
aN:
	dh = *(*int32)(unsafe.Add(a, uint32(d+16)))
	j = base.B2i32(dh != 0)
	goto b
aQ:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if dj == 12 {
		goto aR
	}
	goto e
aS:
	j = 0
	goto b
aT:
	j = 0
	goto b
aU:
	j = 0
	goto b
aP:
	dr = *(*int32)(unsafe.Add(a, uint32(d+32)))
	j = base.B2i32(dr != 0)
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(Q))) = J
	m.G0 = e + 48
	goto ab
}
func Fn12286(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cd, ce, cf, cg, ch, v, ci, cj, ck, cl, cm, cn, R, o, a7 int32
	var as, a8, d, co, cp, cq, cr, cs, ct, cu, f, cv, cw, a9, H, D int32
	var cx, ba, S, cy, cz, cA, cB, cC, I, cD, cE, cF, cG, cH, J, at int32
	var bb, bc, T, cI, cJ, cK, cL, cM, cN, cO, U, cP, cQ, bd, K, V int32
	var cR, L, cS, be, bf, cT, cU, au, cV, W, bg, cW, cX, X, Y, cY int32
	var cZ, bh, c0, bi, Z, bj, bk, c1, bl, av, aw, c2, c3, aa, c4, c5 int32
	var c6, bm, bn, c7, ax, ay, az, aA, c8, c9, da, db, dc, dd, N, de int32
	var df, dg, bo, dh, p, di, n, dj, dk, dl, bp, dm, aB, dn, do, ab int32
	var bq, dp, dq, dr, ds, dt, du, dv, dw, ac, dx, dy, dz, dA, dB, dC int32
	var dD, aC, dE, br, dF, dG, dH, bs, dI, aD, dJ, bt, dK, dL, dM, dN int32
	var dO, bu, dP, dQ, dR, dS, dT, aE, dU, aF, dV, O, dW, dX, ad, dY int32
	var bv, dZ, d0, d1, d2, d3, d4, d5, d6, ae, d7, d8, d9, ea, eb, ec int32
	var ed, aG, ee, bw, ef, eg, eh, bx, ei, aH, ej, by, ek, el, em, en int32
	var eo, bz, ep, eq, er, es, et, aI, eu, aJ, ev, P, ew, af, ex, bA int32
	var ey, ez, eA, eB, eC, eD, eE, eF, ag, eG, eH, eI, eJ, eK, eL, eM int32
	var aK, eN, bB, eO, eP, eQ, bC, eR, aL, eS, bD, eT, eU, eV, eW, eX int32
	var bE, eY, eZ, e0, e1, e2, aM, e3, aN, e4, E, e5, bF, Q, c, e6 int32
	var bG, e7, e8, e9, fa, fb, fc, fd, fe, ah, ff, fg, fh, fi, fj, fk int32
	var fl, aO, fm, bH, fn, fo, fp, bI, fq, aP, fr, bJ, fs, ft, fu, fv int32
	var fw, bK, fx, fy, fz, fA, fB, aQ, fC, ai, fD, fE, fF, fG, s, fH int32
	var w, aj, fI, fJ, fK, q, fL, bL, fM, fN, fO, fP, fQ, ak, fR, fS int32
	var fT, fU, aR, aS, aT, bM, fV, fW, fX, fY, fZ, f0, f1, bN, f2, f3 int32
	var F, aU, al, am, f4, bO, bP, f5, f6, an, f7, bQ, f8, bR, f9, ga int32
	var gb, gc, gd, ge, ao, gf, gg, gh, bS, gi, x, gj, gk, gl, gm, gn int32
	var gp, gq, gr, ap, gs, gt, gu, gv, gw, gx, gy, aV, gz, bT, gA, gB int32
	var gC, bU, gD, aW, gE, bV, gF, gG, gH, gI, gJ, bW, gK, gL, gM, gN int32
	var gO, aX, gP, bX, gQ, bY, bZ, b0, aY, gR, gS, gT, t, gU, y, u int32
	var z, A, gV, aq, aZ, a0, a1, gW, gX, gY, gZ, g0, g1, g2, g3, ar int32
	var g4, g5, g6, g7, g8, g9, ha, a2, hb, b1, hc, hd, he, b2, hf, a3 int32
	var hg, b3, hh, hi, hj, hk, hl, b4, hm, hn, ho, hp, hq, hr, hs, b5 int32
	var ht, hu, hv, hw, hx, hy, hz, b6, hA, hB, hC, hD, hE, hF, hG, b7 int32
	var hH, hI, a4, hJ, b8, b9, hK, hL, hM, hN, hO, hP, hQ, hR, ca, hS int32
	var hT, hU, hV, hW, hX, hY, g, h, i, j, k, hZ, h0, h1, h2, h3 int32
	var h4, B, h5, h6, h7 int32
	var h8, r, cb, e, a5, cc, C, a6, l int64
	_ = hK
	G = 0
	cd = m.G1
	if cd == 2 {
		goto r
	}
	R = l0
	o = l1
	a7 = G
	as = G
	a8 = G
	d = G
	r = 0
s:
	co = m.G1
	if co == 2 {
		goto t
	}
	f = G
u:
	cv = m.G1
	if cv == 0 {
		goto v
	}
	H = a7
	D = a8
w:
	cx = m.G1
	ba = 0
	if base.B2i32(cx == ba)|base.B2i32(f == ba) != 0 {
		goto x
	}
	p = R
y:
	di = m.G1
	if di != 0 {
		goto z
	}
	n = base.B2i32(p != -1)
A:
	dj = m.G1
	if n|dj == 0 {
		goto B
	}
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	aB = H
D:
	dn = m.G1
	do = m.G1
	if do != 0 {
		goto E
	}
	ab = base.B2i32(aB != -1)
F:
	if ab != 0 {
		goto G
	}
	bq = 1
H:
	if bq != 0 {
		goto I
	}
	O = p
J:
	dW = m.G1
	if dW == 0 {
		goto K
	}
	ad = ab
L:
	dY = m.G1
	if ad != 0 {
		goto M
	}
	bv = 1
N:
	if bv != 0 {
		goto O
	}
	P = O
P:
	ew = m.G1
	if ew == 0 {
		goto Q
	}
	af = ad
	e = r
R:
	ex = m.G1
	if af != 0 {
		goto S
	}
	bA = 1
T:
	if bA != 0 {
		goto U
	}
	E = P
V:
	e5 = m.G1
	if e5 == 0 {
		goto W
	}
	Q = af
	c = n
X:
	e6 = m.G1
	if c != 0 {
		goto Y
	}
	bG = 1
Z:
	if bG != 0 {
		goto aa
	}
	w = E
	aj = Q
ab:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(f == 7) != 0 {
		goto ac
	}
	q = d
ad:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(f == 8) != 0 {
		goto ae
	}
	x = aj
af:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(f == 9) != 0 {
		goto ag
	}
	bX = w
ah:
	gQ = m.G1
	if gQ == 0 {
		goto ai
	}
	aY = bX
aj:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(f == 10) != 0 {
		goto ak
	}
	t = x
al:
	gU = m.G1
	if gU == 0 {
		goto am
	}
an:
	y = aY
	u = t
	z = c
	A = q
	C = e
b:
	gV = m.G1
	if gV == 0 {
		goto ao
	}
	aq = y
	aZ = u
	a0 = z
	a1 = A
	a6 = C
ap:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(f == 11) != 0 {
		goto aq
	}
ar:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(f == 12) != 0 {
		goto as
	}
at:
	hY = m.G1
	if hY == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 32
	ch = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(v)))
	cj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(v)+20))
	h8 = *(*int64)(unsafe.Add(a, uint32(v)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	R = ci
	o = cn
	a7 = cj
	as = ck
	a8 = cl
	d = cm
	r = h8
	goto s
a:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = k
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = l
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 32
	m.StepsLeft = b
	return 0
t:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	f = cu
	goto u
v:
	cw = m.G0
	a9 = cw - 144
	m.G0 = a9
	H = 0
	D = a9
	goto w
x:
	S = 0
	cy = m.G1
	if cy == 2 {
		goto av
	}
	J = R
	at = 67108864
	bb = S
	bc = S
	T = S
aw:
	cI = m.G1
	if cI == 2 {
		goto ax
	}
	U = S
ay:
	cP = m.G1
	if cP == 0 {
		goto az
	}
	K = bb
	V = bc
aA:
	cR = m.G1
	if cR == 0 {
		goto aB
	}
	L = V
aC:
	cS = m.G1
	be = 0
	if base.B2i32(cS == be)|base.B2i32(U == be) != 0 {
		goto aD
	}
	au = J
aE:
	cV = m.G1
	if cV == 0 {
		Z = au
		bj = L
		bk = T
		goto aF
	}
	W = au
	bg = L
aG:
	cW = m.G1
	if cW == 0 {
		goto aH
	}
	X = bg
	Y = T
aI:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(U == 1) != 0 {
		goto aJ
	}
	bi = W
aK:
	Z = bi
	bj = X
	bk = Y
aF:
	c1 = m.G1
	if c1 == 0 {
		goto aL
	}
	av = bj
	aw = bk
aM:
	c2 = m.G1
	if c2 == 0 {
		goto aN
	}
	aa = av
aO:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(U == 2) != 0 {
		goto aP
	}
	bm = aa
aQ:
	bn = bm
aR:
	c7 = m.G1
	if c7 == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dh = m.G1
	if dh == 1 {
		g = R
		h = H
		i = as
		j = d
		l = r
		k = 0
		goto a
	}
	p = bo
	goto y
av:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 20
	cC = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(I)))
	cE = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = cD
	at = cH
	bb = cE
	bc = cF
	T = cG
	goto aw
c:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = aA
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ax
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = az
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	bo = 0
	goto j
ax:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	U = cO
	goto ay
az:
	cQ = m.G0
	bd = cQ - 16
	m.G0 = bd
	K = bd
	V = 0
	goto aA
aB:
	if V != 0 {
		W = J
		bg = V
		goto aG
	}
	L = K + 12
	goto aC
aD:
	bf = 1
	m.StepsLeft = b - 1
	cT = Fn12567(m, J, L, 28749972, 28749976, bf)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == bf {
		ax = J
		ay = L
		az = T
		aA = 0
		goto c
	}
	au = cT
	goto aE
aH:
	cX = *(*int32)(unsafe.Add(a, _consts[6]))
	X = K + 12
	Y = cX
	goto aI
aJ:
	m.StepsLeft = b - 1
	cZ = Fn12594(m, W, X, 28749972, Y)
	a = m.M
	b = m.StepsLeft
	bh = 1
	c0 = m.G1
	if c0 == bh {
		ax = W
		ay = X
		az = Y
		aA = bh
		goto c
	}
	bi = cZ
	goto aK
aL:
	bl = -1
	av = bl
	aw = base.B2i32(Z != bl)
	goto aM
aN:
	if aw != 0 {
		c3 = *(*int32)(unsafe.Add(a, _consts[7]))
		aa = c3
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 44
	bn = av
	goto aR
aP:
	m.StepsLeft = b - 1
	c5 = Fn12548(m, Z, aa, at)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		ax = Z
		ay = aa
		az = aw
		aA = 2
		goto c
	}
	bm = c5
	goto aQ
aS:
	m.G0 = K + 16
	bo = bn
	goto j
z:
	n = as
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	y = p
	u = H
	z = n
	A = d
	C = r
	goto b
C:
	m.StepsLeft = b - 1
	dl = Fn12490(m, p, D)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dm = m.G1
	if dm == bp {
		g = p
		h = H
		i = n
		j = d
		l = r
		k = bp
		goto a
	}
	aB = dl
	goto D
E:
	ab = aB
	goto F
G:
	bq = dn
	goto H
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 2) != 0 {
		goto aT
	}
	aF = p
aU:
	dV = m.G1
	if dV == 0 {
		goto aV
	}
	O = aF
	goto J
aT:
	dq = m.G1
	if dq == 2 {
		goto aW
	}
	ac = p
aX:
	dx = m.G1
	if dx == 2 {
		goto aY
	}
	aC = 0
aZ:
	dE = m.G1
	br = 0
	if base.B2i32(dE == br)|base.B2i32(aC == br) != 0 {
		goto a0
	}
a1:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(aC == 1) != 0 {
		goto a2
	}
	aD = ac
a3:
	dJ = m.G1
	if dJ == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dU = m.G1
	if dU == 1 {
		g = p
		h = ab
		i = n
		j = d
		l = r
		k = 2
		goto a
	}
	aF = aE
	goto aU
aW:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ac = dw
	goto aX
k:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bt
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bu = 4
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + bu
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ac
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bu
	aE = 0
	goto d
aY:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	aC = dD
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn12592(m)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		bt = 0
		goto k
	}
	goto a1
a2:
	m.StepsLeft = b - 1
	dH = Fn12516(m, ac)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dI = m.G1
	if dI == bs {
		bt = bs
		goto k
	}
	aD = dH
	goto a3
a4:
	if aD != 0 {
		*(*int32)(unsafe.Add(a, _consts[5])) = aD
		aE = -1
		goto d
	}
	aE = 0
	goto d
aV:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	y = aF
	u = 0
	z = n
	A = d
	C = r
	goto b
K:
	dX = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ad = base.B2i32(dX&61440 != 16384)
	goto L
M:
	bv = dY
	goto N
O:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(f == 3) != 0 {
		goto a5
	}
	aJ = O
a6:
	ev = m.G1
	if ev == 0 {
		goto a7
	}
	P = aJ
	goto P
a5:
	d0 = m.G1
	if d0 == 2 {
		goto a8
	}
	ae = O
a9:
	d7 = m.G1
	if d7 == 2 {
		goto ba
	}
	aG = 0
bb:
	ee = m.G1
	bw = 0
	if base.B2i32(ee == bw)|base.B2i32(aG == bw) != 0 {
		goto bc
	}
bd:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(aG == 1) != 0 {
		goto be
	}
	aH = ae
bf:
	ej = m.G1
	if ej == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eu = m.G1
	if eu == 1 {
		g = O
		h = ad
		i = n
		j = d
		l = r
		k = 3
		goto a
	}
	aJ = aI
	goto a6
a8:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	ae = d6
	goto a9
l:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = by
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + bz
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = ae
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + bz
	aI = 0
	goto e
ba:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	aG = ed
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn12592(m)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		by = 0
		goto l
	}
	goto bd
be:
	m.StepsLeft = b - 1
	eh = Fn12516(m, ae)
	a = m.M
	b = m.StepsLeft
	bx = 1
	ei = m.G1
	if ei == bx {
		by = bx
		goto l
	}
	aH = eh
	goto bf
bg:
	if aH != 0 {
		*(*int32)(unsafe.Add(a, _consts[5])) = aH
		aI = -1
		goto e
	}
	aI = 0
	goto e
a7:
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
	y = aJ
	u = 0
	z = n
	A = d
	C = r
	goto b
Q:
	cb = *(*int64)(unsafe.Add(a, uint32(D)+48))
	af = base.B2i32(0 <= cb)
	e = cb
	goto R
S:
	bA = ex
	goto T
U:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 4) != 0 {
		goto bh
	}
	aN = P
bi:
	e4 = m.G1
	if e4 == 0 {
		goto bj
	}
	E = aN
	goto V
bh:
	ez = m.G1
	if ez == 2 {
		goto bk
	}
	ag = P
bl:
	eG = m.G1
	if eG == 2 {
		goto bm
	}
	aK = 0
bn:
	eN = m.G1
	bB = 0
	if base.B2i32(eN == bB)|base.B2i32(aK == bB) != 0 {
		goto bo
	}
bp:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(aK == 1) != 0 {
		goto bq
	}
	aL = ag
br:
	eS = m.G1
	if eS == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e3 = m.G1
	if e3 == 1 {
		g = P
		h = af
		i = n
		j = d
		l = e
		k = 4
		goto a
	}
	aN = aM
	goto bi
bk:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	ag = eF
	goto bl
m:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = bD
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + bE
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ag
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + bE
	aM = 0
	goto f
bm:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	aK = eM
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn12592(m)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		bD = 0
		goto m
	}
	goto bp
bq:
	m.StepsLeft = b - 1
	eQ = Fn12516(m, ag)
	a = m.M
	b = m.StepsLeft
	bC = 1
	eR = m.G1
	if eR == bC {
		bD = bC
		goto m
	}
	aL = eQ
	goto br
bs:
	if aL != 0 {
		*(*int32)(unsafe.Add(a, _consts[5])) = aL
		aM = -1
		goto f
	}
	aM = 0
	goto f
bj:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	y = aN
	u = 0
	z = n
	A = d
	C = e
	goto b
W:
	bF = base.B2i32(4294967296 <= uint64(e))
	if 4294967296 <= uint64(e) {
		aq = E
		aZ = bF
		a0 = n
		a1 = d
		a6 = e
		goto ap
	}
	Q = bF
	c = base.I32_wrap_i64(e)
	goto X
Y:
	bG = e6
	goto Z
aa:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(f == 5) != 0 {
		goto bt
	}
	ai = E
bu:
	fD = m.G1
	if fD == 0 {
		goto bv
	}
bw:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 6) != 0 {
		goto bx
	}
	s = Q
by:
	fH = m.G1
	if fH == 0 {
		goto bz
	}
	w = ai
	aj = s
	goto ab
bt:
	e8 = m.G1
	if e8 == 2 {
		goto bA
	}
	ah = E
bB:
	ff = m.G1
	if ff == 2 {
		goto bC
	}
	aO = 0
bD:
	fm = m.G1
	bH = 0
	if base.B2i32(fm == bH)|base.B2i32(aO == bH) != 0 {
		goto bE
	}
bF:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(aO == 1) != 0 {
		goto bG
	}
	aP = ah
bH:
	fr = m.G1
	if fr == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fC = m.G1
	if fC == 1 {
		g = E
		h = Q
		i = c
		j = d
		l = e
		k = 5
		goto a
	}
	ai = aQ
	goto bu
bA:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ah = fe
	goto bB
n:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = bJ
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	bK = 4
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + bK
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = ah
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + bK
	aQ = 0
	goto g
bC:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	aO = fl
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn12592(m)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		bJ = 0
		goto n
	}
	goto bF
bG:
	m.StepsLeft = b - 1
	fp = Fn12516(m, ah)
	a = m.M
	b = m.StepsLeft
	bI = 1
	fq = m.G1
	if fq == bI {
		bJ = bI
		goto n
	}
	aP = fp
	goto bH
bI:
	if aP != 0 {
		*(*int32)(unsafe.Add(a, _consts[5])) = aP
		aQ = -1
		goto g
	}
	aQ = 0
	goto g
bv:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto bw
bx:
	m.StepsLeft = b - 1
	fF = Fn5822(m, 32)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		g = ai
		h = Q
		i = c
		j = d
		l = e
		k = 6
		goto a
	}
	s = fF
	goto by
bz:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(s))) = 27892568
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = a5
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = 0
	y = ai
	u = s
	z = c
	A = d
	C = e
	goto b
ac:
	m.StepsLeft = b - 1
	fJ = Fn5822(m, c)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		g = w
		h = aj
		i = c
		j = d
		l = e
		k = 7
		goto a
	}
	q = fJ
	goto ad
ae:
	bL = 0
	fM = m.G1
	if fM == 2 {
		goto bJ
	}
	aR = w
	aS = q
	aT = c
	bM = bL
bK:
	fV = m.G1
	if fV == 2 {
		goto bL
	}
	bN = bL
bM:
	f2 = m.G1
	if f2 == 0 {
		goto bN
	}
	aU = aS
	al = aT
	am = bM
bO:
	f4 = m.G1
	bO = 0
	if base.B2i32(f4 == bO)|base.B2i32(bN == bO) != 0 {
		goto bP
	}
	an = al
bQ:
	f7 = m.G1
	if f7 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gi = m.G1
	if gi == 1 {
		g = w
		h = aj
		i = c
		j = q
		l = e
		k = 8
		goto a
	}
	x = bS
	goto af
bJ:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 16
	fQ = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(ak)))
	fS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	aR = fR
	aS = fS
	aT = fT
	bM = fU
	goto bK
bS:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = am
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 16
	bS = 0
	goto o
bL:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	bN = f1
	goto bM
bN:
	f3 = m.G0
	F = f3 - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aS
	aU = F + 8
	al = F + 4
	am = F
	goto bO
bP:
	bP = 1
	m.StepsLeft = b - 1
	f5 = Fn12526(m, aR, aU, bP, al)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == bP {
		goto bS
	}
	an = f5
	goto bQ
bR:
	if an != 0 {
		goto bT
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bR = f8
bU:
	m.G0 = am + 16
	bS = bR
	goto o
bT:
	if an == 76 {
		goto bV
	}
	bQ = an
bW:
	*(*int32)(unsafe.Add(a, _consts[5])) = bQ
	bR = -1
	goto bU
bV:
	bQ = 8
	goto bW
ag:
	gk = m.G1
	if gk == 2 {
		goto bX
	}
	ap = w
bY:
	gs = m.G1
	if gs == 2 {
		goto bZ
	}
	aV = 0
b0:
	gz = m.G1
	bT = 0
	if base.B2i32(gz == bT)|base.B2i32(aV == bT) != 0 {
		goto b1
	}
b2:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(aV == 1) != 0 {
		goto b3
	}
	aW = ap
b4:
	gE = m.G1
	if gE == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gP = m.G1
	if gP == 1 {
		g = w
		h = x
		i = c
		j = q
		l = e
		k = 9
		goto a
	}
	bX = aX
	goto ah
bX:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	ap = gr
	goto bY
p:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = bV
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	bW = 4
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + bW
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = ap
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + bW
	aX = 0
	goto h
bZ:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	aV = gy
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn12592(m)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		bV = 0
		goto p
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	gC = Fn12516(m, ap)
	a = m.M
	b = m.StepsLeft
	bU = 1
	gD = m.G1
	if gD == bU {
		bV = bU
		goto p
	}
	aW = gC
	goto b4
b5:
	if aW != 0 {
		*(*int32)(unsafe.Add(a, _consts[5])) = aW
		aX = -1
		goto h
	}
	aX = 0
	goto h
ai:
	bY = base.B2i32(x == -1)
	if bY == 0 {
		goto b6
	}
	b0 = bY
b7:
	m.StepsLeft = b - 1
	Fn5847(m, q, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	y = b0
	u = 0
	z = c
	A = q
	C = e
	goto b
b8:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	aY = bZ
	goto aj
b6:
	bZ = base.B2i32(x == c)
	if x == c {
		goto b8
	}
	b0 = bZ
	goto b7
ak:
	m.StepsLeft = b - 1
	gS = Fn5822(m, 32)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		g = aY
		h = x
		i = c
		j = q
		l = e
		k = 10
		goto a
	}
	t = gS
	goto al
am:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t))) = q
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = cc
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = 0
	goto an
ao:
	m.G0 = D + 144
	m.StepsLeft = b
	return u
aq:
	gX = m.G1
	if gX == 2 {
		goto b9
	}
	ar = aq
ca:
	g4 = m.G1
	if g4 == 2 {
		goto cb
	}
	a2 = 0
cc:
	hb = m.G1
	b1 = 0
	if base.B2i32(hb == b1)|base.B2i32(a2 == b1) != 0 {
		goto cd
	}
ce:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(a2 == 1) != 0 {
		goto cf
	}
	a3 = ar
cg:
	hg = m.G1
	if hg == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hr = m.G1
	if hr == 1 {
		g = aq
		h = aZ
		i = a0
		j = a1
		l = a6
		k = 11
		goto a
	}
	goto ar
b9:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	ar = g3
	goto ca
q:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = b3
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + b4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = ar
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + b4
	goto i
cb:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	a2 = ha
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn12592(m)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		b3 = 0
		goto q
	}
	goto ce
cf:
	m.StepsLeft = b - 1
	he = Fn12516(m, ar)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	hf = m.G1
	if hf == b2 {
		b3 = b2
		goto q
	}
	a3 = he
	goto cg
ch:
	if a3 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = a3
	goto i
as:
	b5 = 0
	ht = m.G1
	if ht == 2 {
		goto ci
	}
	b6 = b5
cj:
	hA = m.G1
	if hA == 2 {
		goto ck
	}
	b7 = b5
cl:
	hH = m.G1
	if hH == 0 {
		goto cm
	}
	a4 = b6
cn:
	hJ = m.G1
	b8 = 0
	if base.B2i32(hJ == b8)|base.B2i32(b7 == b8) != 0 {
		goto co
	}
cp:
	hM = m.G1
	if hM == 0 {
		goto cq
	}
cr:
	hX = m.G1
	if hX == 1 {
		g = aq
		h = aZ
		i = a0
		j = a1
		l = a6
		k = 12
		goto a
	}
	goto at
ci:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	b6 = hz
	goto cj
cs:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = 0
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + ca
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = a4
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + ca
	goto cr
ck:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	b7 = hG
	goto cl
cm:
	hI = *(*int32)(unsafe.Add(a, _consts[103]))
	a4 = hI
	goto cn
co:
	b9 = 1
	m.StepsLeft = b - 1
	hK = Fn12700(m, 25393973, 33, b9, a4)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == b9 {
		goto cs
	}
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn12547(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12761(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dV, l, F, G, H, dW, B, n, ag, aT, aa, dX, j, bF, aK, y int32
	var g, dY, I, aU, dZ, d0, ah, bG, bH, bI, bJ, bK, J, ai, aV, aj int32
	var bL, bM, bN, bO, r, bP, bQ, d1, d2, d3, d4, aW, aX, c, o, ak int32
	var d5, d6, d7, bR, d8, bS, bT, d9, ea, aL, al, K, aY, eb, ec, am int32
	var bU, bV, bW, bX, bY, L, an, aZ, ao, bZ, b0, s, b1, b2, ed, ee int32
	var ef, eg, a0, a1, C, a2, b3, b4, b5, eh, a3, b6, b7, ab, a4, b8 int32
	var b9, ca, ei, a5, N, ej, cb, cc, cd, ek, el, ce, cf, cg, ch, em int32
	var en, ap, aM, ci, cj, a6, eo, ck, cl, ep, cm, cn, co, aN, aq, ar int32
	var O, a7, eq, er, as, cp, cq, cr, cs, ct, P, at, a8, au, cu, cv int32
	var t, cw, cx, es, et, eu, ev, a9, ba, cy, cz, ew, bb, ac, cA, ex int32
	var k, cB, aO, z, h, ey, Q, bc, ez, eA, av, cC, cD, cE, cF, cG int32
	var R, aw, bd, ax, cH, cI, cJ, cK, u, cL, cM, eB, eC, eD, eE, be int32
	var bf, d, p, ay, eF, eG, eH, cN, eI, cO, cP, eJ, eK, aP, az, S int32
	var bg, eL, eM, aA, cQ, cR, cS, cT, cU, T, aB, bh, aC, cV, cW, v int32
	var cX, cY, eN, eO, eP, eQ, bi, bj, D, bk, cZ, c0, c1, eR, bl, c2 int32
	var c3, ad, bm, c4, c5, c6, eS, bn, U, eT, c7, c8, c9, bo, da, db int32
	var dc, bp, aQ, bq, br, i, aR, f, eU, A, eV, V, bs, eW, eX, aD int32
	var dd, de, df, dg, dh, W, aE, bt, aF, di, dj, dk, dl, w, dm, dn int32
	var eY, eZ, e0, e1, bu, bv, q, e, ae, e2, e3, e4, do, e5, dp, dq int32
	var e6, e7, aS, aG, X, bw, e8, e9, aH, dr, ds, dt, du, dv, Y, aI int32
	var bx, aJ, dw, dx, x, dy, dz, fa, fb, fc, fd, by, bz, E, bA, dA int32
	var dB, dC, fe, bB, dD, dE, af, bC, dF, dG, dH, ff, bD, Z, fg, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, fh, fi, dT, dU, bE int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dZ, d2, d6, d9, eb, ee, eq, et, ez, eC, eG, eJ, eL, eO, eW, eZ
	_, _, _, _, _ = e3, e6, e8, fb, fh
	if l0 == 0 {
		goto D
	}
	if 4294967232 <= uint32(l1) {
		goto E
	}
	if uint32(l1) < 11 {
		goto F
	}
	l = (l1 + 19) & -16
G:
	F = l0 - 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = G & -8
	if G&3 == 0 {
		goto H
	}
	B = l0 - 8
	n = B + H
	if uint32(l) <= uint32(H) {
		goto I
	}
	ek = *(*int32)(unsafe.Add(a, _consts[104]))
	if ek == n {
		goto J
	}
	em = *(*int32)(unsafe.Add(a, _consts[105]))
	if em == n {
		goto K
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aN&2 != 0 {
		goto d
	}
	aq = aN&-8 + H
	if uint32(aq) < uint32(l) {
		goto d
	}
	ar = aq - l
	O = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(aN) <= 255 {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if O != n {
		goto M
	}
	cq = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if cq != 0 {
		goto N
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if cr == 0 {
		goto O
	}
	cs = cr
	ct = n + 16
P:
	at = cs
	au = ct
	P = at
	a8 = au
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if cu != 0 {
		at = cu
		au = P + 20
		P = at
		a8 = au
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if cv != 0 {
		at = cv
		au = P + 16
		P = at
		a8 = au
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	t = P
w:
	if as == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cx = cw << 2
	es = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[106])))
	if es == n {
		goto Q
	}
	ev = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if n == ev {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = t
S:
	if t == 0 {
		goto k
	}
T:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = as
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a9 != 0 {
		goto U
	}
V:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ba == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = t
k:
	if uint32(ar) <= 15 {
		goto W
	}
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = l | G&bb | 2
	ac = l + B
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ar | 3
	cA = B + aq
	ex = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = ex | bb
	k = ac + ar
	cB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if cB&bb != 0 {
		d = ac
		p = ar
		goto a
	}
	if cB&2 == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	z = aO + ar
	h = ac - aO
	ey = *(*int32)(unsafe.Add(a, _consts[105]))
	if h != ey {
		goto X
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cK = 3
	if cJ&cK != cK {
		d = h
		p = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cJ & -2
	*(*int32)(unsafe.Add(a, _consts[107])) = z
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z | 1
e:
	m.StepsLeft = b
	return l0
D:
	m.StepsLeft = b - 1
	dV = Fn12756(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return dV
E:
	*(*int32)(unsafe.Add(a, _consts[5])) = 48
	m.StepsLeft = b
	return 0
F:
	l = 16
	goto G
n:
	m.StepsLeft = b
	return bE
d:
	m.StepsLeft = b - 1
	bo = Fn12756(m, l1)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto Y
	}
	da = *(*int32)(unsafe.Add(a, uint32(F)))
	if da&3 != 0 {
		goto Z
	}
	db = -8
aa:
	dc = db + da&-8
	if uint32(dc) < uint32(l1) {
		goto ab
	}
	bp = l1
ac:
	if bp != 0 {
		goto ad
	}
ae:
	if l0 == 0 {
		goto f
	}
	aQ = l0 - 8
	bq = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	br = bq & -8
	i = aQ + br
	if bq&1 != 0 {
		q = br
		e = aQ
		goto b
	}
	if bq&2 == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	f = aQ - aR
	eU = *(*int32)(unsafe.Add(a, _consts[108]))
	if uint32(f) < uint32(eU) {
		goto f
	}
	A = br + aR
	eV = *(*int32)(unsafe.Add(a, _consts[105]))
	if eV != f {
		goto af
	}
	dk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dl = 3
	if dk&dl != dl {
		q = A
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dk & -2
	*(*int32)(unsafe.Add(a, _consts[107])) = A
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A | 1
l:
	bE = bo
	goto n
H:
	if uint32(l) < 256 {
		goto d
	}
	if uint32(H) <= uint32(l) {
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, _consts[109]))
	if uint32(H-l) <= uint32(dW<<1) {
		bE = l0
		goto n
	}
	goto d
I:
	ag = H - l
	if uint32(ag) < 16 {
		bE = l0
		goto n
	}
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = l | G&aT | 2
	aa = l + B
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ag | 3
	dX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = dX | aT
	j = aa + ag
	bF = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if bF&aT != 0 {
		c = aa
		o = ag
		goto c
	}
	if bF&2 == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = aK + ag
	g = aa - aK
	dY = *(*int32)(unsafe.Add(a, _consts[105]))
	if g != dY {
		goto ag
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bO = 3
	if bN&bO != bO {
		c = g
		o = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bN & -2
	*(*int32)(unsafe.Add(a, _consts[107])) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y | 1
g:
	m.StepsLeft = b
	return l0
o:
	goto g
c:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ak&2 == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ak & -2
	*(*int32)(unsafe.Add(a, uint32(c+o))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o | 1
	C = o
ai:
	if uint32(C) <= 255 {
		goto aj
	}
	if uint32(C) <= 16777215 {
		goto ak
	}
	ab = 31
al:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	a4 = ab << 2
	b8 = *(*int32)(unsafe.Add(a, _consts[110]))
	b9 = int32(1) << (uint(ab) % 32)
	if b8&b9 == 0 {
		goto am
	}
	if ab != 31 {
		goto an
	}
	ca = 0
ao:
	ei = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[106])))
	a5 = C << (uint(ca) % 32)
	N = ei
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ej&-8 == C {
		goto aq
	}
	cb = N + int32(uint32(a5)>>29)&4
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	if cc != 0 {
		a5 = a5 << 1
		N = cc
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(cb+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto g
p:
	if ah == 0 {
		c = g
		o = y
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bQ = bP << 2
	d1 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[106])))
	if d1 == g {
		goto ar
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if g == d4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = r
at:
	if r == 0 {
		c = g
		o = y
		goto c
	}
au:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ah
	aW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aW != 0 {
		goto av
	}
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aX == 0 {
		c = g
		o = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+24)) = r
	c = g
	o = y
	goto c
ax:
	r = 0
	goto p
ay:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = I
	c = g
	o = y
	goto c
ag:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(aK) <= 255 {
		goto az
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if g != I {
		goto aA
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bH != 0 {
		goto aB
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bI == 0 {
		goto ax
	}
	bJ = bI
	bK = g + 16
aC:
	ai = bJ
	aj = bK
	J = ai
	aV = aj
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if bL != 0 {
		ai = bL
		aj = J + 20
		J = ai
		aV = aj
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if bM != 0 {
		ai = bM
		aj = J + 16
		J = ai
		aV = aj
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	r = J
	goto p
az:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I != aU {
		goto ay
	}
	dZ = 28752296
	d0 = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = d0 & base.I32_rotl(int32(-2), int32(uint32(aK)>>3))
	c = g
	o = y
	goto c
aA:
	bG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bG
	r = I
	goto p
aB:
	bJ = bH
	bK = g + 20
	goto aC
ar:
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[106]))) = r
	if r != 0 {
		goto au
	}
	d2 = 28752300
	d3 = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = d3 & base.I32_rotl(int32(-2), bP)
	c = g
	o = y
	goto c
as:
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = r
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+24)) = r
	goto aw
h:
	*(*int32)(unsafe.Add(a, uint32(c+al))) = al
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al | 1
	if c != bT {
		C = al
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = al
	goto g
q:
	if am == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	b2 = b1 << 2
	ed = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[106])))
	if ed == j {
		goto aD
	}
	eg = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if j == eg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = s
aF:
	if s == 0 {
		goto h
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = am
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if a0 != 0 {
		goto aH
	}
aI:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if a1 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+24)) = s
	goto h
aJ:
	s = 0
	goto q
ah:
	d5 = *(*int32)(unsafe.Add(a, _consts[104]))
	if d5 == j {
		goto aK
	}
	bT = *(*int32)(unsafe.Add(a, _consts[105]))
	if bT == j {
		goto aL
	}
	al = ak&-8 + o
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(ak) <= 255 {
		goto aM
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if K != j {
		goto aN
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bV != 0 {
		goto aO
	}
	bW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bW == 0 {
		goto aJ
	}
	bX = bW
	bY = j + 16
aP:
	an = bX
	ao = bY
	L = an
	aZ = ao
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if bZ != 0 {
		an = bZ
		ao = L + 20
		L = an
		aZ = ao
		goto y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if b0 != 0 {
		an = b0
		ao = L + 16
		L = an
		aZ = ao
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	s = L
	goto q
aK:
	*(*int32)(unsafe.Add(a, _consts[104])) = c
	d6 = 28752308
	d7 = *(*int32)(unsafe.Add(a, _consts[112]))
	bR = d7 + o
	*(*int32)(unsafe.Add(a, _consts[112])) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bR | 1
	d8 = *(*int32)(unsafe.Add(a, _consts[105]))
	if c != d8 {
		goto o
	}
	bS = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = bS
	*(*int32)(unsafe.Add(a, _consts[105])) = bS
	goto g
aL:
	*(*int32)(unsafe.Add(a, _consts[105])) = c
	d9 = 28752304
	ea = *(*int32)(unsafe.Add(a, _consts[107]))
	aL = ea + o
	*(*int32)(unsafe.Add(a, _consts[107])) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL | 1
	*(*int32)(unsafe.Add(a, uint32(c+aL))) = aL
	goto g
aM:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aY != K {
		*(*int32)(unsafe.Add(a, uint32(K)+8)) = aY
		*(*int32)(unsafe.Add(a, uint32(aY)+12)) = K
		goto h
	}
	eb = 28752296
	ec = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = ec & base.I32_rotl(int32(-2), int32(uint32(ak)>>3))
	goto h
aN:
	bU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bU
	s = K
	goto q
aO:
	bX = bV
	bY = j + 20
	goto aP
aD:
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[106]))) = s
	if s != 0 {
		goto aG
	}
	ee = 28752300
	ef = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = ef & base.I32_rotl(int32(-2), b1)
	goto h
aE:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = s
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+24)) = s
	goto aI
aj:
	a2 = C & 248
	b3 = a2 + 28752336
	b4 = *(*int32)(unsafe.Add(a, _consts[111]))
	b5 = int32(1) << (uint(int32(uint32(C)>>3)) % 32)
	if b4&b5 == 0 {
		goto aQ
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[113])))
	a3 = eh
aR:
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[113]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a3
	goto g
aQ:
	*(*int32)(unsafe.Add(a, _consts[111])) = int32(int64(b5) | int64(b4))
	a3 = b3
	goto aR
ak:
	b6 = base.I32_clz(int32(uint32(C) >> 8))
	b7 = 1
	ab = int32(uint32(C)>>(uint(38-b6)%32))&b7 | b6<<(uint(b7)%32) ^ 62
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[106]))) = c
	*(*int32)(unsafe.Add(a, _consts[110])) = int32(int64(b9) | int64(b8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a4 + 28752600
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto g
an:
	ca = 25 - int32(uint32(ab)>>1)
	goto ao
aq:
	cd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cd
	goto o
J:
	el = *(*int32)(unsafe.Add(a, _consts[112]))
	ce = el + H
	if uint32(ce) <= uint32(l) {
		goto d
	}
	cf = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = l | G&cf | 2
	cg = l + B
	*(*int32)(unsafe.Add(a, _consts[104])) = cg
	ch = ce - l
	*(*int32)(unsafe.Add(a, _consts[112])) = ch
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = ch | cf
	m.StepsLeft = b
	return l0
K:
	en = *(*int32)(unsafe.Add(a, _consts[107]))
	ap = en + H
	if uint32(ap) < uint32(l) {
		goto d
	}
	aM = ap - l
	if 16 <= uint32(aM) {
		goto aS
	}
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G&ck | ap | 2
	cl = ap + B
	ep = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ep | ck
	cm = 0
	cn = cm
	co = cm
aT:
	*(*int32)(unsafe.Add(a, _consts[105])) = co
	*(*int32)(unsafe.Add(a, _consts[107])) = cn
	m.StepsLeft = b
	return l0
aS:
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = l | G&ci | 2
	cj = l + B
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = aM | ci
	a6 = ap + B
	*(*int32)(unsafe.Add(a, uint32(a6))) = aM
	eo = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = eo & -2
	cn = aM
	co = cj
	goto aT
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a7 != O {
		*(*int32)(unsafe.Add(a, uint32(O)+8)) = a7
		*(*int32)(unsafe.Add(a, uint32(a7)+12)) = O
		goto k
	}
	eq = 28752296
	er = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = er & base.I32_rotl(int32(-2), int32(uint32(aN)>>3))
	goto k
M:
	cp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cp
	t = O
	goto w
O:
	t = 0
	goto w
N:
	cs = cq
	ct = n + 20
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[106]))) = t
	if t != 0 {
		goto T
	}
	et = 28752300
	eu = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = eu & base.I32_rotl(int32(-2), cw)
	goto k
R:
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = t
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+24)) = t
	goto V
W:
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G&cy | aq | 2
	cz = B + aq
	ew = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = ew | cy
	m.StepsLeft = b
	return l0
m:
	goto e
a:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ay&2 == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ay & -2
	*(*int32)(unsafe.Add(a, uint32(d+p))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p | 1
	D = p
aV:
	if uint32(D) <= 255 {
		goto aW
	}
	if uint32(D) <= 16777215 {
		goto aX
	}
	ad = 31
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ad
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	bm = ad << 2
	c4 = *(*int32)(unsafe.Add(a, _consts[110]))
	c5 = int32(1) << (uint(ad) % 32)
	if c4&c5 == 0 {
		goto aZ
	}
	if ad != 31 {
		goto a0
	}
	c6 = 0
a1:
	eS = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[106])))
	bn = D << (uint(c6) % 32)
	U = eS
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if eT&-8 == D {
		goto a3
	}
	c7 = U + int32(uint32(bn)>>29)&4
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+16))
	if c8 != 0 {
		bn = bn << 1
		U = c8
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c7+16))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	goto e
r:
	if av == 0 {
		d = h
		p = z
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cM = cL << 2
	eB = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[106])))
	if eB == h {
		goto a4
	}
	eE = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if h == eE {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = u
a6:
	if u == 0 {
		d = h
		p = z
		goto a
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = av
	be = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if be != 0 {
		goto a8
	}
a9:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bf == 0 {
		d = h
		p = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+24)) = u
	d = h
	p = z
	goto a
ba:
	u = 0
	goto r
bb:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = Q
	d = h
	p = z
	goto a
X:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(aO) <= 255 {
		goto bc
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if h != Q {
		goto bd
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cD != 0 {
		goto be
	}
	cE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cE == 0 {
		goto ba
	}
	cF = cE
	cG = h + 16
bf:
	aw = cF
	ax = cG
	R = aw
	bd = ax
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if cH != 0 {
		aw = cH
		ax = R + 20
		R = aw
		bd = ax
		goto z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cI != 0 {
		aw = cI
		ax = R + 16
		R = aw
		bd = ax
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	u = R
	goto r
bc:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Q != bc {
		goto bb
	}
	ez = 28752296
	eA = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = eA & base.I32_rotl(int32(-2), int32(uint32(aO)>>3))
	d = h
	p = z
	goto a
bd:
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cC
	u = Q
	goto r
be:
	cF = cD
	cG = h + 20
	goto bf
a4:
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[106]))) = u
	if u != 0 {
		goto a7
	}
	eC = 28752300
	eD = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = eD & base.I32_rotl(int32(-2), cL)
	d = h
	p = z
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = u
	goto a6
a8:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = u
	goto a9
i:
	*(*int32)(unsafe.Add(a, uint32(d+az))) = az
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az | 1
	if d != cP {
		D = az
		goto aV
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = az
	goto e
s:
	if aA == 0 {
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cY = cX << 2
	eN = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[106])))
	if eN == k {
		goto bg
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if k == eQ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = v
bi:
	if v == 0 {
		goto i
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = aA
	bi = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bi != 0 {
		goto bk
	}
bl:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if bj == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+24)) = v
	goto i
bm:
	v = 0
	goto s
aU:
	eF = *(*int32)(unsafe.Add(a, _consts[104]))
	if eF == k {
		goto bn
	}
	cP = *(*int32)(unsafe.Add(a, _consts[105]))
	if cP == k {
		goto bo
	}
	az = ay&-8 + p
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(ay) <= 255 {
		goto bp
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if S != k {
		goto bq
	}
	cR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cR != 0 {
		goto br
	}
	cS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cS == 0 {
		goto bm
	}
	cT = cS
	cU = k + 16
bs:
	aB = cT
	aC = cU
	T = aB
	bh = aC
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if cV != 0 {
		aB = cV
		aC = T + 20
		T = aB
		bh = aC
		goto A
	}
	cW = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if cW != 0 {
		aB = cW
		aC = T + 16
		T = aB
		bh = aC
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	v = T
	goto s
bn:
	*(*int32)(unsafe.Add(a, _consts[104])) = d
	eG = 28752308
	eH = *(*int32)(unsafe.Add(a, _consts[112]))
	cN = eH + p
	*(*int32)(unsafe.Add(a, _consts[112])) = cN
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cN | 1
	eI = *(*int32)(unsafe.Add(a, _consts[105]))
	if d != eI {
		goto m
	}
	cO = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = cO
	*(*int32)(unsafe.Add(a, _consts[105])) = cO
	goto e
bo:
	*(*int32)(unsafe.Add(a, _consts[105])) = d
	eJ = 28752304
	eK = *(*int32)(unsafe.Add(a, _consts[107]))
	aP = eK + p
	*(*int32)(unsafe.Add(a, _consts[107])) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aP | 1
	*(*int32)(unsafe.Add(a, uint32(d+aP))) = aP
	goto e
bp:
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bg != S {
		*(*int32)(unsafe.Add(a, uint32(S)+8)) = bg
		*(*int32)(unsafe.Add(a, uint32(bg)+12)) = S
		goto i
	}
	eL = 28752296
	eM = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = eM & base.I32_rotl(int32(-2), int32(uint32(ay)>>3))
	goto i
bq:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cQ
	v = S
	goto s
br:
	cT = cR
	cU = k + 20
	goto bs
bg:
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[106]))) = v
	if v != 0 {
		goto bj
	}
	eO = 28752300
	eP = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = eP & base.I32_rotl(int32(-2), cX)
	goto i
bh:
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = v
	goto bi
bk:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+24)) = v
	goto bl
aW:
	bk = D & 248
	cZ = bk + 28752336
	c0 = *(*int32)(unsafe.Add(a, _consts[111]))
	c1 = int32(1) << (uint(int32(uint32(D)>>3)) % 32)
	if c0&c1 == 0 {
		goto bt
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[113])))
	bl = eR
bu:
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[113]))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bl
	goto e
bt:
	*(*int32)(unsafe.Add(a, _consts[111])) = int32(int64(c1) | int64(c0))
	bl = cZ
	goto bu
aX:
	c2 = base.I32_clz(int32(uint32(D) >> 8))
	c3 = 1
	ad = int32(uint32(D)>>(uint(38-c2)%32))&c3 | c2<<(uint(c3)%32) ^ 62
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[106]))) = d
	*(*int32)(unsafe.Add(a, _consts[110])) = int32(int64(c5) | int64(c4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bm + 28752600
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	goto e
a0:
	c6 = 25 - int32(uint32(ad)>>1)
	goto a1
a3:
	c9 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c9
	goto m
Y:
	m.StepsLeft = b
	return 0
Z:
	db = -4
	goto aa
ab:
	bp = dc
	goto ac
ad:
	base.MemoryCopy(m, bo, l0, bp)
	goto ae
f:
	goto l
b:
	if uint32(i) <= uint32(e) {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ae&1 == 0 {
		goto f
	}
	if ae&2 == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ae & -2
	*(*int32)(unsafe.Add(a, uint32(q+e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q | 1
	E = q
bw:
	if uint32(E) <= 255 {
		goto bx
	}
	if uint32(E) <= 16777215 {
		goto by
	}
	af = 31
bz:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = af
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	bC = af << 2
	dF = *(*int32)(unsafe.Add(a, _consts[110]))
	dG = int32(1) << (uint(af) % 32)
	if dF&dG == 0 {
		goto bA
	}
	if af != 31 {
		goto bB
	}
	dH = 0
bC:
	ff = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[106])))
	bD = E << (uint(dH) % 32)
	Z = ff
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if fg&-8 == E {
		goto bE
	}
	dI = Z + int32(uint32(bD)>>29)&4
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	if dJ != 0 {
		bD = bD << 1
		Z = dJ
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(dI+16))) = e
	dK = 24
	dL = Z
	dM = 8
bF:
	dO = dM
	dP = dK
	dQ = e
	dR = dL
	dS = e
bG:
	*(*int32)(unsafe.Add(a, uint32(dP+e))) = dR
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dQ
	*(*int32)(unsafe.Add(a, uint32(dO+e))) = dS
	fh = 28752328
	fi = *(*int32)(unsafe.Add(a, _consts[114]))
	dT = fi - 1
	if dT != 0 {
		goto bH
	}
	dU = -1
bI:
	*(*int32)(unsafe.Add(a, _consts[114])) = dU
	goto f
t:
	if aD == 0 {
		q = A
		e = f
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dn = dm << 2
	eY = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[106])))
	if eY == f {
		goto bJ
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if f == e1 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = w
bL:
	if w == 0 {
		q = A
		e = f
		goto b
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = aD
	bu = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bu != 0 {
		goto bN
	}
bO:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bv == 0 {
		q = A
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+24)) = w
	q = A
	e = f
	goto b
bP:
	w = 0
	goto t
bQ:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = V
	q = A
	e = f
	goto b
af:
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(aR) <= 255 {
		goto bR
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if V != f {
		goto bS
	}
	de = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if de != 0 {
		goto bT
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if df == 0 {
		goto bP
	}
	dg = df
	dh = f + 16
bU:
	aE = dg
	aF = dh
	W = aE
	bt = aF
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if di != 0 {
		aE = di
		aF = W + 20
		W = aE
		bt = aF
		goto B
	}
	dj = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if dj != 0 {
		aE = dj
		aF = W + 16
		W = aE
		bt = aF
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	w = W
	goto t
bR:
	bs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if V != bs {
		goto bQ
	}
	eW = 28752296
	eX = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = eX & base.I32_rotl(int32(-2), int32(uint32(aR)>>3))
	q = A
	e = f
	goto b
bS:
	dd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = dd
	w = V
	goto t
bT:
	dg = de
	dh = f + 20
	goto bU
bJ:
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[106]))) = w
	if w != 0 {
		goto bM
	}
	eZ = 28752300
	e0 = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = e0 & base.I32_rotl(int32(-2), dm)
	q = A
	e = f
	goto b
bK:
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = w
	goto bL
bN:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+24)) = w
	goto bO
j:
	*(*int32)(unsafe.Add(a, uint32(aG+e))) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aG | 1
	if e != dq {
		E = aG
		goto bw
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = aG
	goto l
u:
	if aH == 0 {
		goto j
	}
	dy = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dz = dy << 2
	fa = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[106])))
	if fa == i {
		goto bV
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if i == fd {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = x
bX:
	if x == 0 {
		goto j
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = aH
	by = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if by != 0 {
		goto bZ
	}
b0:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bz == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+24)) = x
	goto j
b1:
	x = 0
	goto u
bv:
	e2 = *(*int32)(unsafe.Add(a, _consts[104]))
	if e2 == i {
		goto b2
	}
	dq = *(*int32)(unsafe.Add(a, _consts[105]))
	if dq == i {
		goto b3
	}
	aG = ae&-8 + q
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(ae) <= 255 {
		goto b4
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if X != i {
		goto b5
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ds != 0 {
		goto b6
	}
	dt = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if dt == 0 {
		goto b1
	}
	du = dt
	dv = i + 16
b7:
	aI = du
	aJ = dv
	Y = aI
	bx = aJ
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if dw != 0 {
		aI = dw
		aJ = Y + 20
		Y = aI
		bx = aJ
		goto C
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if dx != 0 {
		aI = dx
		aJ = Y + 16
		Y = aI
		bx = aJ
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	x = Y
	goto u
b2:
	*(*int32)(unsafe.Add(a, _consts[104])) = e
	e3 = 28752308
	e4 = *(*int32)(unsafe.Add(a, _consts[112]))
	do = e4 + q
	*(*int32)(unsafe.Add(a, _consts[112])) = do
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = do | 1
	e5 = *(*int32)(unsafe.Add(a, _consts[105]))
	if e != e5 {
		goto f
	}
	dp = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = dp
	*(*int32)(unsafe.Add(a, _consts[105])) = dp
	goto l
b3:
	*(*int32)(unsafe.Add(a, _consts[105])) = e
	e6 = 28752304
	e7 = *(*int32)(unsafe.Add(a, _consts[107]))
	aS = e7 + q
	*(*int32)(unsafe.Add(a, _consts[107])) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aS | 1
	*(*int32)(unsafe.Add(a, uint32(aS+e))) = aS
	goto l
b4:
	bw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bw != X {
		*(*int32)(unsafe.Add(a, uint32(X)+8)) = bw
		*(*int32)(unsafe.Add(a, uint32(bw)+12)) = X
		goto j
	}
	e8 = 28752296
	e9 = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = e9 & base.I32_rotl(int32(-2), int32(uint32(ae)>>3))
	goto j
b5:
	dr = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = dr
	x = X
	goto u
b6:
	du = ds
	dv = i + 20
	goto b7
bV:
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[106]))) = x
	if x != 0 {
		goto bY
	}
	fb = 28752300
	fc = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = fc & base.I32_rotl(int32(-2), dy)
	goto j
bW:
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = x
	goto bX
bZ:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(by)+24)) = x
	goto b0
bx:
	bA = E & 248
	dA = bA + 28752336
	dB = *(*int32)(unsafe.Add(a, _consts[111]))
	dC = int32(1) << (uint(int32(uint32(E)>>3)) % 32)
	if dB&dC == 0 {
		goto b8
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[113])))
	bB = fe
b9:
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[113]))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bB
	goto l
b8:
	*(*int32)(unsafe.Add(a, _consts[111])) = int32(int64(dC) | int64(dB))
	bB = dA
	goto b9
by:
	dD = base.I32_clz(int32(uint32(E) >> 8))
	dE = 1
	af = int32(uint32(E)>>(uint(38-dD)%32))&dE | dD<<(uint(dE)%32) ^ 62
	goto bz
bE:
	dN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = e
	dO = 24
	dP = 8
	dQ = Z
	dR = dN
	dS = 0
	goto bG
bA:
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[106]))) = e
	*(*int32)(unsafe.Add(a, _consts[110])) = int32(int64(dF) | int64(dG))
	dK = 24
	dL = bC + 28752600
	dM = 8
	goto bF
bB:
	dH = 25 - int32(uint32(af)>>1)
	goto bC
bH:
	dU = dT
	goto bI
}
