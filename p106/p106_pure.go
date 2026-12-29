package p106

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p96"
	"math"
	"unsafe"
)

func Fn568(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cG, cH, cI, cJ, cK, x, cL, cM, cN, cO, cP, cQ, n, a7, aq int32
	var a8, o, f, cR, cS, cT, cU, cV, cW, cX, e, cY, a9, ba, ar, r int32
	var cZ, bb, P, c0, c1, c2, c3, c4, Q, c5, c6, c7, c8, t, bc, bd int32
	var be, c9, da, db, dc, dd, de, df, bf, dg, dh, as, bg, C, di, dj int32
	var at, R, au, av, dk, bh, dl, dm, S, dn, bi, do, dp, aw, dq, dr int32
	var ds, dt, du, dv, T, dw, dx, dy, bj, dz, d, dA, dB, U, dC, V int32
	var dD, bk, W, dE, ax, y, bl, bm, bn, bo, ay, bp, bq, br, az, bs int32
	var bt, dF, D, bu, X, dG, E, dH, dI, dJ, dK, dL, F, dM, dN, dO int32
	var dP, dQ, Y, bv, bw, bx, by, dR, dS, dT, dU, dV, dW, dX, Z, dY int32
	var dZ, bz, bA, bB, aA, d0, d1, G, H, I, aa, d2, bC, ab, d3, bD int32
	var d4, d5, J, d6, bE, z, bF, d7, bG, ac, d8, d9, bH, ea, A, eb int32
	var aB, ec, bI, ed, ee, aC, ef, eg, bJ, eh, aD, aE, aF, aG, ei, ej int32
	var ek, el, em, en, K, eo, ep, eq, bK, bL, er, c, es, bM, et, eu int32
	var ev, bN, ew, ex, ey, ez, eA, aH, eB, eC, eD, aI, L, aJ, eE, eF int32
	var eG, eH, eI, eJ, eK, aK, eL, eM, ad, eN, bO, bP, eO, eP, ae, eQ int32
	var eR, aL, eS, eT, bQ, eU, bR, eV, bS, bT, bU, eW, eX, eY, eZ, e0 int32
	var e1, aM, e2, e3, e4, bV, e5, aN, e6, e7, e8, aO, e9, bW, fa, fb int32
	var fc, fd, fe, ff, fg, p, fh, fi, fj, fk, fl, fm, fn, bX, fo, bY int32
	var fp, fq, bZ, b0, fr, b1, fs, ft, b2, af, fu, fv, fw, fx, fy, fz int32
	var b3, fA, fB, fC, fD, fE, b4, fF, ag, fG, fH, N, fI, b5, fJ, fK int32
	var aP, fL, ah, fM, aQ, fN, fO, fP, fQ, fR, b6, fS, fT, ai, b7, fU int32
	var fV, fW, fX, fY, fZ, f0, b8, f1, b9, u, ca, f2, f3, f4, cb, f5 int32
	var f6, aR, f7, cc, f8, f9, ga, gb, gc, gd, ge, cd, gf, gg, gh, ce int32
	var gi, cf, gj, aS, cg, gk, gl, ch, ci, q, aj, v, gm, O, gn, ak int32
	var gp, gq, gr, gs, gt, al, gu, gv, gw, gx, am, aT, cj, ck, gy, gz int32
	var gA, gB, gC, gD, gE, cl, gF, gG, gH, aU, aV, gI, cm, gJ, gK, cn int32
	var gL, gM, gN, gO, gP, gQ, gR, an, gS, gT, gU, co, gV, w, gW, cp int32
	var gX, gY, aW, cq, cr, aX, aY, ao, cs, ct, cu, cv, gZ, aZ, g0, cw int32
	var g1, cx, g2, a0, cy, a1, cz, a2, g3, g4, a3, cA, g5, a4, ap, g6 int32
	var g7, g8, a5, g9, cB, ha, hb, cC, hc, cD, cE, cF, hd, he, a6, hf int32
	var hg, hh, g, h, i, j, k, l, hi, hj, hk, hl, hm, hn, B, ho int32
	var hp, hq int32
	_ = et
	s = 0
	cG = m.G1
	if cG == 2 {
		goto r
	}
	n = l0
	a7 = s
	aq = s
	a8 = s
	o = s
	f = s
s:
	cR = m.G1
	if cR == 2 {
		goto t
	}
	e = s
u:
	cY = m.G1
	if cY == 0 {
		goto v
	}
	ar = a7
	r = a8
w:
	cZ = m.G1
	bb = 0
	if base.B2i32(cZ == bb)|base.B2i32(e == bb) != 0 {
		goto x
	}
	d = ar
y:
	dA = m.G1
	if dA == 0 {
		goto z
	}
	X = aq
A:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	c = X
C:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
E:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	aN = d
G:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	aO = aN
I:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
	ag = n
K:
	fG = m.G1
	if fG == 0 {
		goto L
	}
	N = aO
M:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(e == 6) != 0 {
		goto N
	}
	aP = ag
O:
	fL = m.G1
	if fL == 0 {
		goto P
	}
	ah = aP
Q:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 7) != 0 {
		goto R
	}
	cf = ah
S:
	gj = m.G1
	if gj == 0 {
		goto T
	}
	q = cf
	aj = N
	v = o
U:
	gm = m.G1
	if gm == 0 {
		goto V
	}
	O = aj
W:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 8) != 0 {
		goto X
	}
	w = f
Y:
	gW = m.G1
	if gW == 0 {
		goto Z
	}
	a4 = q
	ap = O
aa:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(e == 9) != 0 {
		goto ab
	}
	a5 = a4
ac:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(e == 10) != 0 {
		goto ad
	}
	cC = a5
ae:
	hc = m.G1
	if hc == 0 {
		goto af
	}
	cD = cC
	cE = ap
	cF = w
ag:
	hd = m.G1
	if hd == 0 {
		goto ah
	}
	a6 = cD
ai:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(e == 11) != 0 {
		goto aj
	}
ak:
	hh = m.G1
	if hh == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 24
	cK = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(x)))
	cM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	n = cL
	a7 = cQ
	aq = cM
	a8 = cN
	o = cO
	f = cP
	goto s
a:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = l
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 24
	m.StepsLeft = b
	return 0
t:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	e = cX
	goto u
v:
	a9 = m.G0
	ba = a9 - 16
	m.G0 = ba
	ar = a9
	r = ba
	goto w
x:
	P = 0
	c0 = m.G1
	if c0 == 2 {
		goto am
	}
	t = n
	bc = P
	bd = P
	be = P
an:
	c9 = m.G1
	if c9 == 2 {
		goto ao
	}
	bf = P
ap:
	dg = m.G1
	if dg == 0 {
		goto aq
	}
	at = t
	R = bc
	au = bd
	av = be
ar:
	dk = m.G1
	bh = 0
	if base.B2i32(dk == bh)|base.B2i32(bf == bh) != 0 {
		goto as
	}
	S = R
at:
	dn = m.G1
	if dn == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dz = m.G1
	if dz == 1 {
		g = n
		h = ar
		i = aq
		j = o
		k = f
		l = 0
		goto a
	}
	d = bj
	goto y
am:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 16
	c4 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	t = c5
	bc = c6
	bd = c8
	be = c7
	goto an
av:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(T))) = at
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = au
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	bj = 0
	goto g
ao:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bf = df
	goto ap
aq:
	dh = m.G0
	as = dh - 16
	m.G0 = as
	if t == 0 {
		goto h
	}
	if t&3 != 0 {
		goto h
	}
	C = t + 4
b:
	di = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	dj = Fn6055(m, di)
	a = m.M
	b = m.StepsLeft
	at = 0
	R = dj
	au = as + 15
	av = as
	goto ar
h:
	switch t {
	case 0:
		C = 18723972
		goto b
	default:
	case 2:
		goto aw
	case 6:
		goto ax
	}
	if t&1 != 0 {
		goto ay
	}
	bg = 18725468
az:
	C = bg
	goto b
ax:
	C = 18723968
	goto b
aw:
	C = 18723964
	goto b
ay:
	bg = 18723900
	goto az
as:
	m.StepsLeft = b - 1
	dl = Fn8429(m, R, au, 4643)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto av
	}
	S = dl
	goto at
au:
	if S == 2 {
		aw = at
		goto i
	}
	bi = S + 16
	do = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if do&32 == 0 {
		aw = bi
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bi)))
	aw = dp
i:
	m.G0 = av + 16
	bj = aw
	goto g
z:
	if d&3 == 0 {
		y = d
		goto c
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dB == 0 {
		goto aA
	}
	U = d + 1
	if U&3 == 0 {
		y = U
		goto c
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if dC == 0 {
		D = U
		goto d
	}
	V = d + 2
	if V&3 == 0 {
		y = V
		goto c
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dD == 0 {
		D = V
		goto d
	}
	bk = 3
	W = d + bk
	if W&bk == 0 {
		y = W
		goto c
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dE == 0 {
		D = W
		goto d
	}
	ax = d + 4
	if ax&3 != 0 {
		D = ax
		goto d
	}
	y = ax
c:
	bl = y - 5
	bm = y - 4
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = 4
	bo = bl + bn
	ay = bm + bn
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	bq = -2139062144
	if (16843008-bp|bp)&bq == bq {
		bl = bo
		bm = ay
		goto aB
	}
	br = bo
	az = ay
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 1
	bt = br + bs
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if dF != 0 {
		br = bt
		az = az + bs
		goto aC
	}
	D = bt
d:
	bu = D - d
aD:
	X = bu + 69
	goto A
aA:
	bu = 0
	goto aD
B:
	E = 0
	dH = m.G1
	if dH == 2 {
		goto aE
	}
	Y = X
	bv = E
	bw = E
	bx = E
	by = E
aF:
	dR = m.G1
	if dR == 2 {
		goto aG
	}
	Z = E
aH:
	dY = m.G1
	if dY == 0 {
		goto aI
	}
	G = bv
	H = bw
	I = bx
	aa = by
aJ:
	d2 = m.G1
	if d2 == 0 {
		goto aK
	}
	ab = Y
aL:
	d3 = m.G1
	bD = 0
	if base.B2i32(d3 == bD)|base.B2i32(Z == bD) != 0 {
		goto aM
	}
	J = G
aN:
	d6 = m.G1
	if d6 == 0 {
		goto aO
	}
	z = ab
	bF = J
aP:
	d7 = m.G1
	if d7 == 0 {
		goto aQ
	}
	ac = bF
aR:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(Z == 1) != 0 {
		goto aS
	}
	A = ac
aT:
	eb = m.G1
	if eb == 0 {
		goto aU
	}
	aB = H
aV:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(Z == 2) != 0 {
		goto aW
	}
	aC = z
aX:
	ef = m.G1
	if ef == 0 {
		goto aY
	}
aZ:
	bJ = A
a0:
	eh = m.G1
	if eh == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bL = 1
	er = m.G1
	if er == bL {
		g = n
		h = d
		i = X
		j = o
		k = f
		l = bL
		goto a
	}
	c = bK
	goto C
aE:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 20
	dL = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(F)))
	dN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Y = dM
	bv = dQ
	bw = dN
	bx = dO
	by = dP
	goto aF
e:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = aG
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aD
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aa
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 20
	bK = 0
	goto j
aG:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	Z = dX
	goto aH
aI:
	dZ = m.G0
	bz = dZ - 16
	m.G0 = bz
	bA = Y + 17
	bB = 24
	if uint32(bB) < uint32(bA) {
		goto a2
	}
	aA = bB
a3:
	m.StepsLeft = b - 1
	d0 = Fn4578(m, aA)
	a = m.M
	b = m.StepsLeft
	d1 = *(*int32)(unsafe.Add(a, _consts[0]))
	G = base.B2i32(d0 == 0)
	H = aA
	I = bz
	aa = d1
	goto aJ
a2:
	aA = bA
	goto a3
aK:
	if G != 0 {
		z = Y
		bF = G
		goto aP
	}
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bC
	ab = bC
	goto aL
aM:
	m.StepsLeft = b - 1
	d4 = Fn4461(m, ab, aa, 5, H)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		aD = ab
		aE = G
		aF = H
		aG = 0
		goto e
	}
	J = d4
	goto aN
aO:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(J+16))) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(J+12))) = bE
	bJ = J
	goto a0
aQ:
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bG
	ac = bG
	goto aR
aS:
	m.StepsLeft = b - 1
	d9 = Fn4461(m, ac, aa, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bH = 1
	ea = m.G1
	if ea == bH {
		aD = z
		aE = ac
		aF = H
		aG = bH
		goto e
	}
	A = d9
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(A+20))) = z
	*(*int64)(unsafe.Add(a, uint32(A+12))) = 0
	aB = A + 16
	goto aV
aW:
	bI = 1
	m.StepsLeft = b - 1
	ed = Fn4616(m, z, bI)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == bI {
		aD = z
		aE = A
		aF = aB
		aG = 2
		goto e
	}
	aC = ed
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	eg = 0
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(eg)
	goto aZ
a1:
	m.G0 = I + 16
	bK = bJ
	goto j
D:
	bM = 2
	m.StepsLeft = b - 1
	et = Fn7564(m, c, 16941830, bM)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		g = n
		h = d
		i = c
		j = o
		k = f
		l = bM
		goto a
	}
	goto E
F:
	bN = 0
	ew = m.G1
	if ew == 2 {
		goto a4
	}
	aI = c
	L = d
	aJ = bN
a5:
	eE = m.G1
	if eE == 2 {
		goto a6
	}
	aK = bN
a7:
	eL = m.G1
	if eL == 0 {
		goto a8
	}
	ad = aI
a9:
	eN = m.G1
	bO = 0
	if base.B2i32(eN == bO)|base.B2i32(aK == bO) != 0 {
		goto ba
	}
bb:
	eP = m.G1
	if eP == 0 {
		goto bc
	}
	ae = ad
bd:
	eQ = m.G1
	if eQ == 0 {
		goto be
	}
	aL = aJ
bf:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(aK == 1) != 0 {
		goto bg
	}
	bR = ae
bh:
	eV = m.G1
	if eV == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e5 = m.G1
	if e5 == 1 {
		g = n
		h = d
		i = c
		j = o
		k = f
		l = 3
		goto a
	}
	aN = bV
	goto G
a4:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 12
	eA = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(aH)))
	eC = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = eB
	L = eC
	aJ = eD
	goto a5
l:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = bU
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bS
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bT
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 12
	bV = 0
	goto k
a6:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aK = eK
	goto a7
a8:
	if L != 0 {
		ae = aI
		goto bd
	}
	eM = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = eM
	goto a9
ba:
	bP = 0
	m.StepsLeft = b - 1
	Fn3992(m, ad, 16845264, bP)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		bS = ad
		bT = aJ
		bU = bP
		goto l
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	eR = Fn9839(m, L)
	a = m.M
	b = m.StepsLeft
	aL = eR
	goto bf
bg:
	m.StepsLeft = b - 1
	eT = Fn7564(m, ae, L, aL)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	eU = m.G1
	if eU == bQ {
		bS = ae
		bT = aL
		bU = bQ
		goto l
	}
	bR = eT
	goto bh
bi:
	bV = bR
	goto k
H:
	m.StepsLeft = b - 1
	e7 = Fn7564(m, c, 16992914, 2)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		g = n
		h = aN
		i = c
		j = o
		k = f
		l = 4
		goto a
	}
	aO = e7
	goto I
J:
	bW = 0
	fa = m.G1
	if fa == 2 {
		goto bj
	}
	p = n
bk:
	fh = m.G1
	if fh == 2 {
		goto bl
	}
	bX = bW
bm:
	fo = m.G1
	if fo != 0 {
		goto bn
	}
	bY = base.B2i32(p == 0)
bo:
	fp = m.G1
	if fp == 0 {
		goto bp
	}
bq:
	fr = m.G1
	b1 = 0
	if base.B2i32(fr == b1)|base.B2i32(bX == b1) != 0 {
		goto br
	}
	b2 = p
bs:
	af = b2
f:
	fu = m.G1
	if fu == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fF = m.G1
	if fF == 1 {
		g = n
		h = aO
		i = c
		j = o
		k = f
		l = 5
		goto a
	}
	ag = b4
	goto K
bj:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	p = fg
	goto bk
bu:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + b3
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = p
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + b3
	b4 = 0
	goto m
bl:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bX = fn
	goto bm
bn:
	bY = bW
	goto bo
bp:
	if bY != 0 {
		af = p
		goto f
	}
	if p&3 != 0 {
		af = p
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, uint32(p)))
	bZ = fq & 31
	if int32(1)<<(uint(bZ)%32)&1098768 != 0 {
		goto bv
	}
	b0 = 0
bw:
	if b0 != 0 {
		af = p
		goto f
	}
	goto bq
bv:
	b0 = base.B2i32(uint32(bZ) <= 20)
	goto bw
br:
	m.StepsLeft = b - 1
	fs = Fn6063(m, p, 2)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		goto bu
	}
	b2 = fs
	goto bs
bt:
	b4 = af
	goto m
L:
	fH = *(*int32)(unsafe.Add(a, _consts[3]))
	N = fH
	goto M
N:
	b5 = 0
	m.StepsLeft = b - 1
	fJ = Fn8624(m, ag, N, b5, b5)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		g = ag
		h = N
		i = c
		j = o
		k = f
		l = 6
		goto a
	}
	aP = fJ
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aP
	ah = r + 12
	goto Q
R:
	aQ = 0
	fN = m.G1
	if fN == 2 {
		goto bx
	}
	ai = ah
	b7 = aQ
by:
	fU = m.G1
	if fU == 2 {
		goto bz
	}
	b8 = aQ
bA:
	f1 = m.G1
	if f1 == 0 {
		goto bB
	}
	u = b7
	ca = aQ
bC:
	f2 = m.G1
	if f2 == 0 {
		goto bD
	}
bE:
	f4 = m.G1
	cb = 0
	if base.B2i32(f4 == cb)|base.B2i32(b8 == cb) != 0 {
		goto bF
	}
	aR = u
bG:
	f7 = m.G1
	if f7 == 0 {
		goto bH
	}
bI:
	cc = aR
bJ:
	f8 = m.G1
	if f8 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gi = m.G1
	if gi == 1 {
		g = ah
		h = N
		i = c
		j = o
		k = f
		l = 7
		goto a
	}
	cf = ce
	goto S
bx:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 8
	fR = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(b6)))
	fT = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	ai = fS
	b7 = fT
	goto by
bL:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ai
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = u
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 8
	ce = 0
	goto n
bz:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	b8 = f0
	goto bA
bB:
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = b9
	ca = base.B2i32(b9 == 0)
	goto bC
bD:
	if ca != 0 {
		goto o
	}
	if u&3 != 0 {
		goto o
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if f3&31 == 5 {
		cc = u
		goto bJ
	}
o:
	goto bE
bF:
	m.StepsLeft = b - 1
	f5 = Fn6093(m, u, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bL
	}
	aR = f5
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR
	goto bI
bK:
	ce = cc
	goto n
T:
	aS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cg = aS + 16
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+1)))
	if gk&32 != 0 {
		goto bM
	}
	ch = cg
bN:
	ci = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	q = ci
	aj = base.B2i32(1073741824 <= uint32(ci))
	v = ch
	goto U
bM:
	gl = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = gl
	goto bN
V:
	if aj != 0 {
		cD = q
		cE = aj
		cF = f
		goto ag
	}
	O = q << 1
	goto W
X:
	ak = 0
	gp = m.G1
	if gp == 2 {
		goto bO
	}
	am = ak
	aT = O
	cj = ak
	ck = ak
bP:
	gy = m.G1
	if gy == 2 {
		goto bQ
	}
	cl = ak
bR:
	gF = m.G1
	if gF == 0 {
		goto bS
	}
	aU = cj
	aV = ck
bT:
	gI = m.G1
	cm = 0
	if base.B2i32(gI == cm)|base.B2i32(cl == cm) != 0 {
		goto bU
	}
	cn = am
bV:
	gL = m.G1
	if gL == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gV = m.G1
	if gV == 1 {
		g = q
		h = O
		i = c
		j = v
		k = f
		l = 8
		goto a
	}
	w = co
	goto Y
bO:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 16
	gt = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(al)))
	gv = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = gu
	aT = gv
	cj = gx
	ck = gw
	goto bP
bX:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aU
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 16
	co = 0
	goto p
bQ:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cl = gE
	goto bR
bS:
	gG = *(*int32)(unsafe.Add(a, _consts[4]))
	gH = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = gH
	aV = gG
	goto bT
bU:
	m.StepsLeft = b - 1
	gJ = Fn7526(m, aU, am, aT, aV)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		goto bX
	}
	cn = gJ
	goto bV
bW:
	co = cn
	goto p
Z:
	cp = w + 16
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if gX&32 != 0 {
		goto bY
	}
	aW = cp
bZ:
	if q == 0 {
		a3 = O
		goto q
	}
	cq = 0
	if q != 1 {
		goto b0
	}
	a1 = cq
b1:
	cz = aW + a1<<1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+v))))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2&15)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(cz)+1)) = uint8(g3)
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a2)>>4))+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(cz))) = uint8(g4)
	a3 = a2
q:
	cA = r + 12
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cA
	g5 = *(*int32)(unsafe.Add(a, uint32(cA)))
	a4 = g5
	ap = a3
	goto aa
bY:
	gY = *(*int32)(unsafe.Add(a, uint32(cp)))
	aW = gY
	goto bZ
b0:
	cr = 1
	aX = cq
	aY = s
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = aW + aY
	cs = 1
	ct = aX + v
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	cv = 15
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(cu&cv)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(ao+cs))) = uint8(gZ)
	aZ = 4
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cu)>>(uint(aZ)%32)))+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(g0)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ct+cs))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(cw&cv)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(ao+3))) = uint8(g1)
	cx = 2
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cw)>>(uint(aZ)%32)))+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(ao+cx))) = uint8(g2)
	a0 = aX + cx
	cy = aY + aZ
	if q<<(uint(cr)%32)&2147483644 != cy {
		aX = a0
		aY = cy
		goto b2
	}
	if q&cr == 0 {
		a3 = a0
		goto q
	}
	a1 = a0
	goto b1
ab:
	m.StepsLeft = b - 1
	g7 = Fn7632(m, c, w)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		g = a4
		h = ap
		i = c
		j = v
		k = w
		l = 9
		goto a
	}
	a5 = g7
	goto ac
ad:
	cB = 1
	m.StepsLeft = b - 1
	ha = Fn7564(m, c, 16940973, cB)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == cB {
		g = a5
		h = ap
		i = c
		j = v
		k = w
		l = 10
		goto a
	}
	cC = ha
	goto ae
af:
	m.G0 = r + 16
	m.StepsLeft = b
	return c
ah:
	he = *(*int32)(unsafe.Add(a, _consts[6]))
	a6 = he
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3992(m, a6, 16858695, 0)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		g = a6
		h = cE
		i = c
		j = v
		k = cF
		l = 11
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn702(m *base.Module, l0 int32, l1 int32) {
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
	bN = Fn7944(m, d)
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
	bR = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(bR) <= uint32(R) {
		an = G
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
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
	if bW&1 != 0 {
		goto au
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = bX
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
	aT = aS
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
	Fn706(m, b, V)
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
	b7 = Fn9813(m, y, aq, h, H)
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
	cc = Fn7564(m, J, K, h)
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
	cS = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(a9)+5)) = cS
	cT = *(*int64)(unsafe.Add(a, _consts[10]))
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
	Fn701(m, b, ab)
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
	co = Fn9813(m, e, bg, k, O)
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
	ct = Fn7564(m, P, e, k)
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
	cA = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = cA
	goto ae
af:
	m.StepsLeft = c - 1
	Fn3992(m, ah, 16829751, 0)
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
	cF = *(*int32)(unsafe.Add(a, _consts[11]))
	aM = cF
	goto ak
al:
	m.StepsLeft = c - 1
	Fn3992(m, aM, 16829751, 0)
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
func Fn1288(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a5, a6, a7, a8, a9, P, ba, bb, bc, ar, Q, n, bd, be, bf int32
	var bg, bh, bi, bj, h, bk, bl, y, c, z, bm, as, R, bn, bo, bp int32
	var bq, br, at, bs, bt, A, au, bu, bv, bw, bx, by, bz, bA, av, bB int32
	var aw, g, ax, bC, bD, bE, ay, bF, bG, S, bH, az, bI, bJ, bK, bL int32
	var bM, bN, bO, aA, bP, bQ, bR, aB, bS, T, bT, bU, U, bV, bW, bX int32
	var bY, bZ, aC, b0, b1, aD, V, b2, b3, b4, b5, b6, b7, b8, aE, b9 int32
	var ca, W, cb, aF, cc, cd, B, ce, aG, cf, cg, X, Y, ch, ci, cj int32
	var ck, cl, cm, aH, cn, co, cp, aI, aJ, cq, Z, cr, C, cs, ct, cu int32
	var cv, cw, cx, o, cy, cz, cA, cB, cC, d, D, aK, aa, aL, cD, cE int32
	var cF, cG, cH, cI, cJ, E, cK, i, p, cL, cM, aM, aN, aO, aP, cN int32
	var cO, F, q, cP, aQ, aR, cQ, cR, f, cS, aS, G, cT, cU, aT, cV int32
	var H, cW, cX, cY, I, ab, cZ, c0, c1, aU, r, c2, ac, ad, ae, af int32
	var ag, c3, c4, c5, c6, c7, c8, s, c9, da, db, J, dc, t, dd, K int32
	var de, df, L, dg, dh, di, e, dj, dk, dl, aV, N, ah, dm, ai, dn int32
	var do, dp, dq, dr, j, ds, dt, du, dv, dw, dx, aj, ak, al, O, aW int32
	var aX, dy, dz, dA, dB, dC, dD, dE, aY, dF, dG, am, aZ, an, ao, dH int32
	var a0, dI, dJ, a1, dK, dL, dM, dN, dO, dP, dQ, k, dR, dS, dT, a2 int32
	var dU, a3, dV, u, v, w, x, dW, dX, dY, dZ, d0, d1, ap, d2, d3 int32
	var d4 int32
	var a4, aq int64
	l = 0
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	ar = l0
	Q = l1
	n = l
j:
	bd = m.G1
	if bd == 2 {
		goto k
	}
	h = l
l:
	bk = m.G1
	if bk == 0 {
		goto m
	}
	c = ar
	z = Q
n:
	bm = m.G1
	as = 0
	if base.B2i32(bm == as)|base.B2i32(h == as) != 0 {
		goto o
	}
	T = z
p:
	bT = m.G1
	if bT == 0 {
		goto q
	}
r:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	Z = T
t:
	cr = m.G1
	if cr == 0 {
		goto u
	}
	C = Z
v:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	t = C
x:
	dd = m.G1
	if dd != 0 {
		goto y
	}
	K = base.B2i32(t == 0)
z:
	de = m.G1
	if de == 0 {
		goto A
	}
	L = c
B:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	di = m.G1
	if di == 0 {
		goto E
	}
	e = L
F:
	dj = m.G1
	if dj == 0 {
		goto G
	}
	N = t
	ah = K
H:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
	a3 = N
J:
	dV = m.G1
	if dV == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	bb = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ar = ba
	Q = bc
	n = bb
	goto j
a:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = x
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = w
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 12
	m.StepsLeft = b
	return 0
k:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	h = bj
	goto l
m:
	bl = m.G0
	y = bl - 96
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+92)) = Q
	c = y
	z = y + 92
	goto n
o:
	R = 0
	bn = m.G1
	if bn == 2 {
		goto L
	}
	A = z
	au = R
M:
	bu = m.G1
	if bu == 2 {
		goto N
	}
	av = R
O:
	bB = m.G1
	if bB == 0 {
		goto P
	}
	g = au
	ax = R
Q:
	bC = m.G1
	if bC == 0 {
		goto R
	}
S:
	bE = m.G1
	ay = 0
	if base.B2i32(bE == ay)|base.B2i32(av == ay) != 0 {
		goto T
	}
	S = g
U:
	bH = m.G1
	if bH == 0 {
		goto V
	}
W:
	az = S
X:
	bI = m.G1
	if bI == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bS = m.G1
	if bS == 1 {
		u = c
		v = z
		w = n
		x = 0
		goto a
	}
	T = aB
	goto p
L:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 8
	br = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(at)))
	bt = *(*int32)(unsafe.Add(a, uint32(at)+4))
	A = bs
	au = bt
	goto M
Z:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = A
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = g
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 8
	aB = 0
	goto e
N:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	av = bA
	goto O
P:
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	g = aw
	ax = base.B2i32(aw == 0)
	goto Q
R:
	if ax != 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if bD&31 == 5 {
		az = g
		goto X
	}
f:
	goto S
T:
	m.StepsLeft = b - 1
	bF = Fn6093(m, g, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto Z
	}
	S = bF
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	goto W
Y:
	aB = az
	goto e
q:
	a4 = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = a4
	goto r
s:
	U = 0
	bV = m.G1
	if bV == 2 {
		goto aa
	}
	aD = U
	V = U
ab:
	b2 = m.G1
	if b2 == 2 {
		goto ac
	}
	aE = U
ad:
	b9 = m.G1
	if b9 == 0 {
		goto ae
	}
	W = aD
af:
	cb = m.G1
	aF = 0
	if base.B2i32(cb == aF)|base.B2i32(aE == aF) != 0 {
		goto ag
	}
	B = V
ah:
	ce = m.G1
	if ce == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aJ = 1
	cq = m.G1
	if cq == aJ {
		u = c
		v = T
		w = n
		x = aJ
		goto a
	}
	Z = aI
	goto t
aa:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = b0
	V = b1
	goto ab
aj:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = W
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = V
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 8
	aI = 0
	goto g
ac:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aE = b8
	goto ad
ae:
	ca = *(*int32)(unsafe.Add(a, _consts[12]))
	W = ca
	goto af
ag:
	m.StepsLeft = b - 1
	cc = Fn4472(m, W, 24, 18083456)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto aj
	}
	B = cc
	goto ah
ai:
	aG = B + 20
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(B+16))))
	if cf&1 == 0 {
		goto ak
	}
	X = aG
al:
	Y = X + 16
	*(*int32)(unsafe.Add(a, uint32(X+20))) = Y
	*(*int32)(unsafe.Add(a, uint32(Y))) = Y
	aI = B
	goto g
ak:
	cg = *(*int32)(unsafe.Add(a, uint32(aG)))
	X = cg
	goto al
u:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 918
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 919
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 17923524
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aq
	C = c + 32
	goto v
w:
	ct = m.G1
	if ct == 2 {
		goto am
	}
	d = C
	D = 16948887
	aK = l
	aa = 56
	aL = l
an:
	cD = m.G1
	if cD == 2 {
		goto ao
	}
	E = l
ap:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
	i = aK
	p = aL
ar:
	cL = m.G1
	if cL == 0 {
		goto as
	}
	F = D
	q = aa
at:
	cP = m.G1
	aQ = 0
	if base.B2i32(cP == aQ)|base.B2i32(E == aQ) != 0 {
		goto au
	}
	f = F
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	G = i
ax:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(E == 1) != 0 {
		goto ay
	}
	H = q
az:
	cW = m.G1
	if cW == 0 {
		goto aA
	}
	I = G
	ab = p
aB:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(E == 2) != 0 {
		goto aC
	}
aD:
	c1 = m.G1
	if c1 == 0 {
		goto aE
	}
	aU = I
aF:
	r = aU
b:
	c2 = m.G1
	if c2 == 0 {
		J = r
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dc = m.G1
	if dc == 1 {
		u = c
		v = C
		w = n
		x = 2
		goto a
	}
	t = J
	goto x
am:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 20
	cx = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	cz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d = cy
	D = cB
	aK = cz
	aa = cC
	aL = cA
	goto an
d:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = ag
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = af
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 20
	J = 0
	goto c
ao:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	E = cJ
	goto ap
aq:
	i = -6
	p = base.B2i32(D == 0)
	goto ar
as:
	if p != 0 {
		r = i
		goto b
	}
	if aa != 56 {
		r = i
		goto b
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cM != 49 {
		r = i
		goto b
	}
	if d == 0 {
		J = -2
		goto c
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aN == aM {
		goto aG
	}
	aP = aN
aH:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cN == 0 {
		goto aI
	}
aJ:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+40))
	F = aP
	q = cO
	goto at
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	aO = 822
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aO
	aP = aO
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 823
	goto aJ
au:
	aR = 1
	m.StepsLeft = b - 1
	cQ = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, q, aR, 7120)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == aR {
		ac = F
		ad = i
		ae = q
		af = p
		ag = 0
		goto d
	}
	f = cQ
	goto av
aw:
	if f == 0 {
		J = -4
		goto c
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aS
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16180
	G = aS
	goto ax
ay:
	m.StepsLeft = b - 1
	cU = Fn1241(m, d, 15)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cV = m.G1
	if cV == aT {
		ac = f
		ad = G
		ae = q
		af = p
		ag = aT
		goto d
	}
	H = cU
	goto az
aA:
	if H == 0 {
		r = G
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	I = cY
	ab = cX
	goto aB
aC:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32, int32))(m, I, f)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		ac = f
		ad = I
		ae = H
		af = ab
		ag = 2
		goto d
	}
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	aU = H
	goto aF
y:
	K = n
	goto z
A:
	if K != 0 {
		e = c
		goto F
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+56))
	L = df
	goto B
C:
	m.StepsLeft = b - 1
	Fn1349(m, t, L)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		u = L
		v = t
		w = K
		x = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	dk = *(*int32)(unsafe.Add(a, uint32(e)+92))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dl | 1
	aV = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aV
	N = e + 4
	ah = aV
	goto H
I:
	ai = 0
	dn = m.G1
	if dn == 2 {
		goto aK
	}
	aj = 923
	ak = N
	al = 921
	O = ah
	aW = ai
	aX = ai
aL:
	dy = m.G1
	if dy == 2 {
		goto aM
	}
	aY = ai
aN:
	dF = m.G1
	if dF == 0 {
		goto aO
	}
	an = aW
	ao = aX
aP:
	dH = m.G1
	a0 = 0
	if base.B2i32(dH == a0)|base.B2i32(aY == a0) != 0 {
		goto aQ
	}
	a1 = O
aR:
	dK = m.G1
	if dK == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dU = m.G1
	if dU == 1 {
		u = e
		v = N
		w = ah
		x = 4
		goto a
	}
	a3 = a2
	goto J
aK:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 24
	dr = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(j)))
	dt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	du = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aj = ds
	ak = dt
	al = du
	O = dv
	aW = dx
	aX = dw
	goto aL
aT:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = an
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 24
	a2 = 0
	goto h
aM:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aY = dE
	goto aN
aO:
	dG = m.G0
	am = dG - 16
	m.G0 = am
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aZ
	an = aZ
	ao = am
	goto aP
aQ:
	m.StepsLeft = b - 1
	dI = Fn4148(m, an, aj, ak, al, O)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto aT
	}
	a1 = dI
	goto aR
aS:
	m.G0 = ao + 16
	a2 = a1
	goto h
K:
	m.G0 = e + 96
	m.StepsLeft = b
	return a3
}
func Fn1379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aL
	bS = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	bT = Fn8587(m, bS)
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
	bZ = Fn7527(m, e, d)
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
	Fn7563(m, e)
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
	Fn7560(m, F, 0)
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
	cy = *(*int32)(unsafe.Add(a, _consts[13]))
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	am = cz
	an = cy
	goto as
at:
	m.StepsLeft = b - 1
	cB = Fn7526(m, am, L, al, an)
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
	cQ = Fn7527(m, j, f)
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
	Fn7563(m, j)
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
	Fn7560(m, S, R)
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
	dy = Fn3567(m, g)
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
	dB = Fn3574(m, ax)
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
	dG = Fn4457(m, g)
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
	dV = Fn1352(m, c)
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
func Fn1429(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, fg, fh, fi, fj, fk, p, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var C, c6, c7, bS, U, u, c8, c9, q, fu, fv, fw, fx, fy, fz, fA int32
	var c, fB, fC, da, db, dc, r, aH, V, aI, fD, dd, de, aJ, W, X int32
	var fE, df, fF, dg, D, fG, fH, fI, fJ, fK, Y, fL, fM, fN, fO, fP int32
	var aK, dh, di, dj, dk, fQ, fR, fS, fT, fU, fV, fW, aL, fX, fY, dl int32
	var dm, dn, bT, fZ, f0, Z, aa, ab, aM, f1, do, aN, f2, dp, f3, f4 int32
	var ac, f5, dq, E, dr, f6, ds, aO, f7, f8, dt, f9, F, ga, bU, gb int32
	var du, gc, gd, bV, ge, gf, dv, gg, bW, bX, bY, bZ, gh, gi, gj, gk int32
	var gl, gm, ad, gn, gp, gq, dw, gr, b0, gs, ae, gt, dx, v, G, H int32
	var gu, dy, aP, aQ, gv, b1, gw, gx, gy, gz, gA, af, gB, gC, gD, gE int32
	var gF, w, aR, b2, dz, b3, gG, gH, gI, gJ, gK, gL, gM, aS, gN, gO int32
	var aT, aU, aV, gP, dA, gQ, gR, aW, gS, dB, gT, gU, gV, b4, aX, b5 int32
	var aY, gW, gX, dC, gY, aZ, gZ, g0, dD, g1, b6, b7, b8, b9, g2, g3 int32
	var g4, g5, g6, g7, ag, g8, g9, ha, dE, dF, hb, ca, hc, a0, cb, hd int32
	var cc, he, hf, hg, hh, hi, a1, hj, hk, hl, hm, a2, cd, dG, dH, hn int32
	var ho, hp, hq, hr, hs, ht, dI, hu, hv, hw, ce, cf, hx, dJ, hy, hz int32
	var dK, hA, hB, hC, hD, hE, hF, hG, a3, hH, hI, hJ, dL, hK, dM, ah int32
	var a4, a5, a6, a7, hL, hM, dN, hN, hO, cg, hP, n, ch, ci, cj, ck int32
	var hQ, I, hR, hS, hT, hU, hV, ai, hW, hX, hY, hZ, h0, dO, dP, dQ int32
	var cl, a8, h1, h2, h3, h4, h5, h6, h7, a9, h8, h9, dR, ia, ib, aj int32
	var ba, bb, ic, dS, id, dT, ie, ig, cm, ih, bc, ii, dU, bd, ij, ik int32
	var dV, il, ak, im, dW, dX, cn, co, in, io, ip, dY, iq, dZ, ir, cp int32
	var cq, cr, cs, is, it, iu, iv, iw, ix, al, iy, iz, iA, d0, iB, l int32
	var iC, d1, d2, d3, be, x, am, an, iD, d4, iE, J, iF, iG, iH, iI int32
	var iJ, ao, iK, iL, iM, iN, iO, bf, d5, d6, d7, d8, iP, iQ, iR, iS int32
	var iT, iU, iV, bg, iW, iX, d9, ea, eb, ct, iY, iZ, ap, aq, ar, bh int32
	var i0, ec, bi, i1, ed, i2, i3, as, i4, ee, K, ef, i5, eg, bj, i6 int32
	var i7, eh, i8, L, i9, cu, ja, ei, jb, jc, cv, jd, je, ej, jf, cw int32
	var cx, cy, cz, jg, jh, ji, jj, jk, jl, at, jm, jn, jo, ek, jp, cA int32
	var jq, au, jr, el, y, N, O, js, em, bk, bl, jt, cB, ju, jv, jw int32
	var jx, jy, av, jz, jA, jB, jC, jD, z, bm, cC, en, cD, jE, jF, jG int32
	var jH, jI, jJ, jK, bn, jL, jM, bo, bp, bq, jN, eo, jO, jP, br, jQ int32
	var ep, jR, jS, jT, cE, bs, cF, bt, jU, jV, eq, jW, bu, jX, jY, er int32
	var jZ, cG, cH, cI, cJ, j0, j1, j2, j3, j4, j5, aw, j6, j7, j8, es int32
	var j9, cK, ka, bv, cL, kb, cM, kc, kd, ke, kf, kg, bw, kh, ki, kj int32
	var kk, bx, cN, et, eu, kl, km, kn, ko, kp, kq, kr, ev, ks, kt, ku int32
	var cO, cP, kv, ew, kw, kx, ex, ky, kz, kA, kB, kC, kD, kE, by, kF int32
	var kG, kH, ey, kI, ez, ax, bz, bA, bB, A, kJ, kK, kL, eA, kM, kN int32
	var eB, cQ, eC, eD, eE, bC, kO, cR, eF, eG, s, bD, B, ay, kP, eH int32
	var kQ, P, kR, kS, kT, kU, kV, az, kW, kX, kY, kZ, k0, bE, eI, eJ int32
	var eK, eL, k1, k2, k3, k4, k5, k6, k7, bF, k8, k9, eM, eN, eO, cS int32
	var la, lb, aA, aB, aC, bG, lc, eP, bH, ld, eQ, le, lf, aD, lg, eR int32
	var Q, eS, lh, eT, bI, li, lj, eU, lk, R, ll, cT, lm, eV, ln, lo int32
	var cU, lp, lq, eW, lr, cV, cW, cX, cY, ls, lt, lu, lv, lw, lx, aE int32
	var ly, lz, lA, eX, lB, cZ, lC, bJ, lD, eY, S, T, lE, eZ, lF, e0 int32
	var lG, lH, lI, lJ, lK, e1, lL, lM, aF, e2, lN, lO, lP, lQ, lR, lS int32
	var lT, e3, lU, lV, c0, lW, e4, lX, lY, e5, lZ, l1, l2, l3, l4, l5 int32
	var l6, e6, l7, l8, l9, e7, ma, c1, mb, aG, mc, bK, md, c2, me, mf int32
	var mg, mh, mi, bL, mj, mk, ml, mm, bM, c3, e8, e9, mn, mo, mp, mq int32
	var mr, ms, mt, fa, mu, mv, mw, c4, c5, mx, fb, my, mz, fc, mA, mB int32
	var mC, mD, mE, mF, mG, bN, mH, mI, mJ, fd, mK, fe, bO, bP, bQ, bR int32
	var mL, mM, mN, mO, mP, ff, mQ, d, e, f, g, h, i, j, k, mR int32
	var mS, mT, mU, mV, mW, t, mX, mY, mZ int32
	_ = mM
	o = 0
	fg = m.G1
	if fg == 2 {
		goto u
	}
	C = l0
	c6 = o
	c7 = o
	bS = o
	U = o
	u = o
	c8 = o
	c9 = o
	q = o
v:
	fu = m.G1
	if fu == 2 {
		goto w
	}
	c = o
x:
	fB = m.G1
	if fB == 0 {
		goto y
	}
	r = c6
	aH = c7
	V = c8
	aI = c9
z:
	fD = m.G1
	if fD == 0 {
		goto A
	}
	aJ = C
	W = aH
	X = bS
B:
	fE = m.G1
	if X != 0 {
		goto C
	}
	df = 1
D:
	if df != 0 {
		goto E
	}
	ae = aJ
F:
	gt = m.G1
	if gt == 0 {
		goto G
	}
	v = W
	G = X
	H = U
H:
	gu = m.G1
	if gu == 0 {
		goto I
	}
	aP = ae
	aQ = r
J:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(c == 1) != 0 {
		goto K
	}
	ca = aP
L:
	hc = m.G1
	if hc == 0 {
		ah = ca
		a4 = aQ
		a5 = v
		a6 = G
		a7 = H
		goto h
	}
	a0 = ca
	cb = aQ
M:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(c == 2) != 0 {
		goto N
	}
	dM = a0
O:
	ah = dM
	a4 = cb
	a5 = v
	a6 = G
	a7 = H
h:
	hL = m.G1
	if hL == 0 {
		goto P
	}
Q:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(c == 3) != 0 {
		goto R
	}
	cg = a7
S:
	hP = m.G1
	if hP == 0 {
		ff = cg
		goto T
	}
	n = ah
	ch = a4
	ci = a5
	cj = a6
	ck = cg
U:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(c == 4) != 0 {
		goto V
	}
	l = ck
W:
	iC = m.G1
	if iC == 0 {
		goto X
	}
	be = ch
	x = ci
	am = cj
	an = u
Y:
	iD = m.G1
	if an != 0 {
		goto Z
	}
	d4 = 1
aa:
	if d4 != 0 {
		goto ab
	}
	au = be
ac:
	jr = m.G1
	if jr == 0 {
		goto ad
	}
	y = am
	N = an
	O = q
ae:
	js = m.G1
	if js == 0 {
		goto af
	}
	bk = au
	bl = x
ag:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(c == 6) != 0 {
		goto ah
	}
	cK = bk
ai:
	ka = m.G1
	if ka == 0 {
		ax = cK
		bz = bl
		bA = y
		bB = N
		A = O
		goto i
	}
	bv = cK
	cL = bl
aj:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(c == 7) != 0 {
		goto ak
	}
	ez = bv
al:
	ax = ez
	bz = cL
	bA = y
	bB = N
	A = O
i:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(c == 8) != 0 {
		goto am
	}
	eA = ax
an:
	kM = m.G1
	if kM == 0 {
		goto ao
	}
	eB = n
ap:
	cQ = eB
	eC = eA
	eD = bz
	eE = bA
	bC = bB
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = m.G1
	if kO == 0 {
		goto ar
	}
	s = cQ
	bD = eC
	B = eD
	ay = eE
as:
	kP = m.G1
	if ay != 0 {
		goto at
	}
	eH = 1
au:
	if eH != 0 {
		goto av
	}
	bJ = bD
aw:
	lD = m.G1
	if lD == 0 {
		goto ax
	}
	S = ay
	T = bC
ay:
	lE = m.G1
	if T != 0 {
		goto az
	}
	eZ = 1
aA:
	if eZ != 0 {
		goto aB
	}
	aG = bJ
aC:
	mc = m.G1
	if mc != 0 {
		goto aD
	}
	bK = B - aG
aE:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(c == 11) != 0 {
		goto aF
	}
	fe = aG
aG:
	bO = fe
	bP = bK
	bQ = S
	bR = T
j:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(c == 12) != 0 {
		goto aH
	}
aI:
	mO = m.G1
	if mO == 0 {
		goto aJ
	}
aK:
	ff = l
T:
	mQ = m.G1
	if mQ == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 36
	fk = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(p)))
	fm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(p)+24))
	fr = *(*int32)(unsafe.Add(a, uint32(p)+28))
	fs = *(*int32)(unsafe.Add(a, uint32(p)+32))
	ft = *(*int32)(unsafe.Add(a, uint32(p)+4))
	C = fl
	c6 = ft
	c7 = fm
	bS = fn
	U = fo
	u = fp
	c8 = fq
	c9 = fr
	q = fs
	goto v
a:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = k
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	mW = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = aI
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = j
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 36
	m.StepsLeft = b
	return 0
w:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	c = fA
	goto x
y:
	fC = m.G0
	da = fC - 16
	m.G0 = da
	db = *(*int32)(unsafe.Add(a, uint32(C)+32))
	dc = C + 8
	r = db
	aH = base.B2i32(db != dc)
	V = da
	aI = dc
	goto z
A:
	if aH != 0 {
		n = C
		ch = r
		ci = aH
		cj = bS
		ck = U
		goto U
	}
	dd = *(*int32)(unsafe.Add(a, uint32(C)))
	de = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aJ = dd
	W = de
	X = base.B2i32(dd != de)
	goto B
C:
	df = fE
	goto D
E:
	fF = m.G1
	dg = 0
	if base.B2i32(fF == dg)|base.B2i32(c == dg) != 0 {
		goto aM
	}
	b0 = aJ
aN:
	gs = m.G1
	if gs == 0 {
		ah = b0
		a4 = r
		a5 = W
		a6 = X
		a7 = U
		goto h
	}
	ae = b0
	goto F
aM:
	D = 0
	fG = m.G1
	if fG == 2 {
		goto aO
	}
	aK = D
	dh = D
	di = D
	dj = D
	dk = D
aP:
	fQ = m.G1
	if fQ == 2 {
		goto aQ
	}
	aL = D
aR:
	fX = m.G1
	if fX == 0 {
		goto aS
	}
	Z = dh
	aa = di
	ab = dj
	aM = dk
aT:
	f1 = m.G1
	if f1 == 0 {
		goto aU
	}
	aN = aK
aV:
	f2 = m.G1
	dp = 0
	if base.B2i32(f2 == dp)|base.B2i32(aL == dp) != 0 {
		goto aW
	}
	ac = Z
aX:
	f5 = m.G1
	if f5 == 0 {
		goto aY
	}
	E = aN
	dr = ac
aZ:
	f6 = m.G1
	if f6 == 0 {
		goto a0
	}
	aO = dr
a1:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(aL == 1) != 0 {
		goto a2
	}
	F = aO
a3:
	ga = m.G1
	if ga == 0 {
		goto a4
	}
	bU = aa
a5:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(aL == 2) != 0 {
		goto a6
	}
	bV = E
a7:
	ge = m.G1
	if ge == 0 {
		goto a8
	}
a9:
	dv = F
ba:
	gg = m.G1
	if gg == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gr = m.G1
	if gr == 1 {
		d = aJ
		e = r
		f = W
		g = X
		h = U
		i = u
		j = q
		k = 0
		goto a
	}
	b0 = dw
	goto aN
aO:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 20
	fK = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(Y)))
	fM = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aK = fL
	dh = fP
	di = fM
	dj = fN
	dk = fO
	goto aP
b:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bZ
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bW
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = aM
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 20
	dw = 0
	goto k
aQ:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	aL = fW
	goto aR
aS:
	fY = m.G0
	dl = fY - 16
	m.G0 = dl
	dm = aK + 17
	dn = 24
	if uint32(dn) < uint32(dm) {
		goto bc
	}
	bT = dn
bd:
	m.StepsLeft = b - 1
	fZ = Fn4578(m, bT)
	a = m.M
	b = m.StepsLeft
	f0 = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = base.B2i32(fZ == 0)
	aa = bT
	ab = dl
	aM = f0
	goto aT
bc:
	bT = dm
	goto bd
aU:
	if Z != 0 {
		E = aK
		dr = Z
		goto aZ
	}
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = do
	aN = do
	goto aV
aW:
	m.StepsLeft = b - 1
	f3 = Fn4461(m, aN, aM, 5, aa)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		bW = aN
		bX = Z
		bY = aa
		bZ = 0
		goto b
	}
	ac = f3
	goto aX
aY:
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+16))) = uint8(dq)
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = dq
	dv = ac
	goto ba
a0:
	ds = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ds
	aO = ds
	goto a1
a2:
	m.StepsLeft = b - 1
	f8 = Fn4461(m, aO, aM, 8197, 24)
	a = m.M
	b = m.StepsLeft
	dt = 1
	f9 = m.G1
	if f9 == dt {
		bW = E
		bX = aO
		bY = aa
		bZ = dt
		goto b
	}
	F = f8
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(F+20))) = E
	*(*int64)(unsafe.Add(a, uint32(F+12))) = 0
	bU = F + 16
	goto a5
a6:
	du = 1
	m.StepsLeft = b - 1
	gc = Fn4616(m, E, du)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == du {
		bW = E
		bX = F
		bY = bU
		bZ = 2
		goto b
	}
	bV = gc
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	gf = 0
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(gf)
	goto a9
bb:
	m.G0 = ab + 16
	dw = dv
	goto k
G:
	dx = *(*int32)(unsafe.Add(a, uint32(r)+16))
	v = W - ae
	G = base.B2i32(dx == 0)
	H = dx
	goto H
I:
	if G != 0 {
		a0 = ae
		cb = r
		goto M
	}
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	aP = ae - dy
	aQ = dy
	goto J
K:
	b1 = 0
	gw = m.G1
	if gw == 2 {
		goto be
	}
	w = H
	aR = aP
	b2 = v
	dz = b1
	b3 = b1
bf:
	gG = m.G1
	if gG == 2 {
		goto bg
	}
	aS = b1
bh:
	gN = m.G1
	if gN == 0 {
		goto bi
	}
	aU = b2
	aV = dz
bj:
	gP = m.G1
	dA = 0
	if base.B2i32(gP == dA)|base.B2i32(aS == dA) != 0 {
		goto bk
	}
	aW = aR
bl:
	gS = m.G1
	if gS == 0 {
		goto bm
	}
	aX = aW
	b5 = aU
	aY = b3
bn:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(aS == 1) != 0 {
		goto bo
	}
	aZ = b5
bp:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(aS == 2) != 0 {
		goto bq
	}
br:
	dD = aZ
bs:
	g1 = m.G1
	if g1 == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dF = 1
	hb = m.G1
	if hb == dF {
		d = aP
		e = aQ
		f = v
		g = G
		h = H
		i = u
		j = q
		k = dF
		goto a
	}
	ca = dE
	goto L
be:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 20
	gA = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(af)))
	gC = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(af)+16))
	gF = *(*int32)(unsafe.Add(a, uint32(af)+4))
	w = gB
	aR = gF
	b2 = gC
	dz = gD
	b3 = gE
	goto bf
c:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = b9
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = w
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = b8
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 20
	dE = 0
	goto l
bg:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 4
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	aS = gM
	goto bh
bi:
	gO = m.G0
	aT = gO - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = b2
	aU = aT + 12
	aV = aT
	goto bj
bk:
	m.StepsLeft = b - 1
	gQ = Fn7622(m, w, aR, aU)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		b6 = aR
		b7 = aU
		b8 = b3
		b9 = 0
		goto c
	}
	aW = gQ
	goto bl
bm:
	if aW == 0 {
		goto bu
	}
	dB = w + 16
	gT = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if gU&32 != 0 {
		goto bv
	}
	b4 = dB
bw:
	aX = aW - b4
	b5 = b4
	aY = gT
	goto bn
bu:
	dD = 2
	goto bs
bv:
	gV = *(*int32)(unsafe.Add(a, uint32(dB)))
	b4 = gV
	goto bw
bo:
	m.StepsLeft = b - 1
	gX = Fn7621(m, w, aX, aY)
	a = m.M
	b = m.StepsLeft
	dC = 1
	gY = m.G1
	if gY == dC {
		b6 = aX
		b7 = b5
		b8 = aY
		b9 = dC
		goto c
	}
	aZ = gX
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn7607(m, aZ, w)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		b6 = aX
		b7 = aZ
		b8 = aY
		b9 = 2
		goto c
	}
	goto br
bt:
	m.G0 = aV + 16
	dE = dD
	goto l
N:
	cc = 0
	he = m.G1
	if he == 2 {
		goto bx
	}
	a2 = a0
	cd = v
	dG = cc
	dH = cc
by:
	hn = m.G1
	if hn == 2 {
		goto bz
	}
	dI = cc
bA:
	hu = m.G1
	if hu == 0 {
		goto bB
	}
	ce = dG
	cf = dH
bC:
	hx = m.G1
	dJ = 0
	if base.B2i32(hx == dJ)|base.B2i32(dI == dJ) != 0 {
		goto bD
	}
	dK = a2
bE:
	hA = m.G1
	if hA == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hK = m.G1
	if hK == 1 {
		d = a0
		e = cb
		f = v
		g = G
		h = H
		i = u
		j = q
		k = 2
		goto a
	}
	dM = dL
	goto O
bx:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 16
	hi = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(a1)))
	hk = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = hj
	cd = hk
	dG = hm
	dH = hl
	goto by
bG:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = 0
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = ce
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 16
	dL = 0
	goto m
bz:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	dI = ht
	goto bA
bB:
	hv = *(*int32)(unsafe.Add(a, _consts[13]))
	hw = *(*int32)(unsafe.Add(a, _consts[0]))
	ce = hw
	cf = hv
	goto bC
bD:
	m.StepsLeft = b - 1
	hy = Fn7526(m, ce, a2, cd, cf)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		goto bG
	}
	dK = hy
	goto bE
bF:
	dL = dK
	goto m
P:
	*(*int32)(unsafe.Add(a, uint32(V))) = ah
	goto Q
R:
	dN = 1
	m.StepsLeft = b - 1
	hN = Fn3064(m, dN, V)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == dN {
		d = ah
		e = a4
		f = a5
		g = a6
		h = a7
		i = u
		j = q
		k = 3
		goto a
	}
	cg = hN
	goto S
V:
	I = 0
	hR = m.G1
	if hR == 2 {
		goto bH
	}
	dO = I
	dP = I
	dQ = I
	cl = I
	a8 = I
bI:
	h1 = m.G1
	if h1 == 2 {
		goto bJ
	}
	a9 = I
bK:
	h8 = m.G1
	if h8 == 0 {
		goto bL
	}
	aj = dO
	ba = dP
	bb = dQ
bM:
	ic = m.G1
	if ba != 0 {
		goto bN
	}
	dS = 1
bO:
	if dS != 0 {
		goto bP
	}
	bc = aj
bQ:
	ii = m.G1
	if ii == 0 {
		goto bR
	}
	bd = ba
bS:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(a9 == 1) != 0 {
		goto bT
	}
	ak = bc
bU:
	im = m.G1
	if im == 0 {
		goto bV
	}
	cn = bd
	co = a8
bW:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(a9 == 2) != 0 {
		goto bX
	}
	dY = cl
bY:
	iq = m.G1
	if iq == 0 {
		goto bZ
	}
b0:
	dZ = ak
b1:
	ir = m.G1
	if ir == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iB = m.G1
	if iB == 1 {
		d = n
		e = ch
		f = ci
		g = cj
		h = ck
		i = u
		j = q
		k = 4
		goto a
	}
	l = d0
	goto W
bH:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 20
	hV = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = *(*int32)(unsafe.Add(a, uint32(ai)))
	hX = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	dO = hW
	dP = hX
	dQ = hY
	cl = h0
	a8 = hZ
	goto bI
d:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = cs
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(al))) = cp
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = cl
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 20
	d0 = 0
	goto n
bJ:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	a9 = h7
	goto bK
bL:
	h9 = m.G0
	dR = h9 - 16
	m.G0 = dR
	ia = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	ib = Fn4578(m, 24)
	a = m.M
	b = m.StepsLeft
	aj = ia
	ba = base.B2i32(ib == 0)
	bb = dR
	goto bM
bN:
	dS = ic
	goto bO
bP:
	id = m.G1
	dT = 0
	if base.B2i32(id == dT)|base.B2i32(a9 == dT) != 0 {
		goto b3
	}
	cm = aj
b4:
	ih = m.G1
	if ih == 0 {
		dZ = cm
		goto b1
	}
	bc = cm
	goto bQ
b3:
	m.StepsLeft = b - 1
	ie = Fn4462(m, aj, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		cp = aj
		cq = ba
		cr = a8
		cs = 0
		goto d
	}
	cm = ie
	goto b4
bR:
	dU = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = dU
	bd = dU
	goto bS
bT:
	m.StepsLeft = b - 1
	ik = Fn4461(m, bd, bc, 7, 24)
	a = m.M
	b = m.StepsLeft
	dV = 1
	il = m.G1
	if il == dV {
		cp = bc
		cq = bd
		cr = a8
		cs = dV
		goto d
	}
	ak = ik
	goto bU
bV:
	dW = ak + 20
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = ak + 12
	*(*int64)(unsafe.Add(a, uint32(dX))) = 0
	cn = dW
	co = dX
	goto bW
bX:
	m.StepsLeft = b - 1
	io = Fn4536(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		cp = ak
		cq = cn
		cr = co
		cs = 2
		goto d
	}
	dY = io
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	*(*int32)(unsafe.Add(a, uint32(cn))) = dY
	goto b0
b2:
	m.G0 = bb + 16
	d0 = dZ
	goto n
X:
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	be = d1
	x = d2
	am = d3
	an = base.B2i32(d1 != d3)
	goto Y
Z:
	d4 = iD
	goto aa
ab:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(c == 5) != 0 {
		goto b5
	}
	cA = be
b6:
	jq = m.G1
	if jq == 0 {
		ax = cA
		bz = x
		bA = am
		bB = an
		A = q
		goto i
	}
	au = cA
	goto ac
b5:
	J = 0
	iF = m.G1
	if iF == 2 {
		goto b7
	}
	bf = J
	d5 = J
	d6 = J
	d7 = J
	d8 = J
b8:
	iP = m.G1
	if iP == 2 {
		goto b9
	}
	bg = J
ca:
	iW = m.G1
	if iW == 0 {
		goto cb
	}
	ap = d5
	aq = d6
	ar = d7
	bh = d8
cc:
	i0 = m.G1
	if i0 == 0 {
		goto cd
	}
	bi = bf
ce:
	i1 = m.G1
	ed = 0
	if base.B2i32(i1 == ed)|base.B2i32(bg == ed) != 0 {
		goto cf
	}
	as = ap
cg:
	i4 = m.G1
	if i4 == 0 {
		goto ch
	}
	K = bi
	ef = as
ci:
	i5 = m.G1
	if i5 == 0 {
		goto cj
	}
	bj = ef
ck:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(bg == 1) != 0 {
		goto cl
	}
	L = bj
cm:
	i9 = m.G1
	if i9 == 0 {
		goto cn
	}
	cu = aq
co:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(bg == 2) != 0 {
		goto cp
	}
	cv = K
cq:
	jd = m.G1
	if jd == 0 {
		goto cr
	}
cs:
	ej = L
ct:
	jf = m.G1
	if jf == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jp = m.G1
	if jp == 1 {
		d = n
		e = be
		f = x
		g = am
		h = l
		i = an
		j = q
		k = 5
		goto a
	}
	cA = ek
	goto b6
b7:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 20
	iJ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(ao)))
	iL = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	iO = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bf = iK
	d5 = iO
	d6 = iL
	d7 = iM
	d8 = iN
	goto b8
e:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = cz
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cw
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = bh
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 20
	ek = 0
	goto o
b9:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	bg = iV
	goto ca
cb:
	iX = m.G0
	d9 = iX - 16
	m.G0 = d9
	ea = bf + 17
	eb = 24
	if uint32(eb) < uint32(ea) {
		goto cv
	}
	ct = eb
cw:
	m.StepsLeft = b - 1
	iY = Fn4578(m, ct)
	a = m.M
	b = m.StepsLeft
	iZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = base.B2i32(iY == 0)
	aq = ct
	ar = d9
	bh = iZ
	goto cc
cv:
	ct = ea
	goto cw
cd:
	if ap != 0 {
		K = bf
		ef = ap
		goto ci
	}
	ec = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ec
	bi = ec
	goto ce
cf:
	m.StepsLeft = b - 1
	i2 = Fn4461(m, bi, bh, 5, aq)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		cw = bi
		cx = ap
		cy = aq
		cz = 0
		goto e
	}
	as = i2
	goto cg
ch:
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(as+16))) = uint8(ee)
	*(*int32)(unsafe.Add(a, uint32(as+12))) = ee
	ej = as
	goto ct
cj:
	eg = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = eg
	bj = eg
	goto ck
cl:
	m.StepsLeft = b - 1
	i7 = Fn4461(m, bj, bh, 8197, 24)
	a = m.M
	b = m.StepsLeft
	eh = 1
	i8 = m.G1
	if i8 == eh {
		cw = K
		cx = bj
		cy = aq
		cz = eh
		goto e
	}
	L = i7
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(L+20))) = K
	*(*int64)(unsafe.Add(a, uint32(L+12))) = 0
	cu = L + 16
	goto co
cp:
	ei = 1
	m.StepsLeft = b - 1
	jb = Fn4616(m, K, ei)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == ei {
		cw = K
		cx = L
		cy = cu
		cz = 2
		goto e
	}
	cv = jb
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	je = 0
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(je)
	goto cs
cu:
	m.G0 = ar + 16
	ek = ej
	goto o
ad:
	el = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = am - au
	N = el
	O = base.B2i32(el == 0)
	goto ae
af:
	if O != 0 {
		bv = au
		cL = x
		goto aj
	}
	em = *(*int32)(unsafe.Add(a, uint32(x)))
	bk = au - em
	bl = em
	goto ag
ah:
	cB = 0
	ju = m.G1
	if ju == 2 {
		goto cx
	}
	z = N
	bm = bk
	cC = y
	en = cB
	cD = cB
cy:
	jE = m.G1
	if jE == 2 {
		goto cz
	}
	bn = cB
cA:
	jL = m.G1
	if jL == 0 {
		goto cB
	}
	bp = cC
	bq = en
cC:
	jN = m.G1
	eo = 0
	if base.B2i32(jN == eo)|base.B2i32(bn == eo) != 0 {
		goto cD
	}
	br = bm
cE:
	jQ = m.G1
	if jQ == 0 {
		goto cF
	}
	bs = br
	cF = bp
	bt = cD
cG:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(bn == 1) != 0 {
		goto cH
	}
	bu = cF
cI:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(bn == 2) != 0 {
		goto cJ
	}
cK:
	er = bu
cL:
	jZ = m.G1
	if jZ == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	j9 = m.G1
	if j9 == 1 {
		d = n
		e = bk
		f = bl
		g = y
		h = l
		i = N
		j = O
		k = 6
		goto a
	}
	cK = es
	goto ai
cx:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 20
	jy = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(jy)))
	jz = *(*int32)(unsafe.Add(a, uint32(av)))
	jA = *(*int32)(unsafe.Add(a, uint32(av)+8))
	jB = *(*int32)(unsafe.Add(a, uint32(av)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(av)+16))
	jD = *(*int32)(unsafe.Add(a, uint32(av)+4))
	z = jz
	bm = jD
	cC = jA
	en = jB
	cD = jC
	goto cy
f:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = cJ
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = z
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = cI
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 20
	es = 0
	goto p
cz:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	bn = jK
	goto cA
cB:
	jM = m.G0
	bo = jM - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = cC
	bp = bo + 12
	bq = bo
	goto cC
cD:
	m.StepsLeft = b - 1
	jO = Fn7622(m, z, bm, bp)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		cG = bm
		cH = bp
		cI = cD
		cJ = 0
		goto f
	}
	br = jO
	goto cE
cF:
	if br == 0 {
		goto cN
	}
	ep = z + 16
	jR = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if jS&32 != 0 {
		goto cO
	}
	cE = ep
cP:
	bs = br - cE
	cF = cE
	bt = jR
	goto cG
cN:
	er = 2
	goto cL
cO:
	jT = *(*int32)(unsafe.Add(a, uint32(ep)))
	cE = jT
	goto cP
cH:
	m.StepsLeft = b - 1
	jV = Fn7621(m, z, bs, bt)
	a = m.M
	b = m.StepsLeft
	eq = 1
	jW = m.G1
	if jW == eq {
		cG = bs
		cH = cF
		cI = bt
		cJ = eq
		goto f
	}
	bu = jV
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn7607(m, bu, z)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		cG = bs
		cH = bu
		cI = bt
		cJ = 2
		goto f
	}
	goto cK
cM:
	m.G0 = bq + 16
	es = er
	goto p
ak:
	cM = 0
	kc = m.G1
	if kc == 2 {
		goto cQ
	}
	bx = bv
	cN = y
	et = cM
	eu = cM
cR:
	kl = m.G1
	if kl == 2 {
		goto cS
	}
	ev = cM
cT:
	ks = m.G1
	if ks == 0 {
		goto cU
	}
	cO = et
	cP = eu
cV:
	kv = m.G1
	ew = 0
	if base.B2i32(kv == ew)|base.B2i32(ev == ew) != 0 {
		goto cW
	}
	ex = bx
cX:
	ky = m.G1
	if ky == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kI = m.G1
	if kI == 1 {
		d = n
		e = bv
		f = cL
		g = y
		h = l
		i = N
		j = O
		k = 7
		goto a
	}
	ez = ey
	goto al
cQ:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 16
	kg = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(bw)))
	ki = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	kk = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	bx = kh
	cN = ki
	et = kk
	eu = kj
	goto cR
cZ:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = 0
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 4
	kE = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bx
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = cO
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 16
	ey = 0
	goto q
cS:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ev = kr
	goto cT
cU:
	kt = *(*int32)(unsafe.Add(a, _consts[13]))
	ku = *(*int32)(unsafe.Add(a, _consts[0]))
	cO = ku
	cP = kt
	goto cV
cW:
	m.StepsLeft = b - 1
	kw = Fn7526(m, cO, bx, cN, cP)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		goto cZ
	}
	ex = kw
	goto cX
cY:
	ey = ex
	goto q
am:
	m.StepsLeft = b - 1
	kK = Fn3076(m, l, ax)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		d = n
		e = ax
		f = bz
		g = bA
		h = l
		i = bB
		j = A
		k = 8
		goto a
	}
	eA = kK
	goto an
ao:
	kN = *(*int32)(unsafe.Add(a, uint32(n)+32))
	eB = kN
	goto ap
ar:
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(cR)))
	s = cR
	bD = eG
	B = eF
	ay = base.B2i32(eF != eG)
	goto as
at:
	eH = kP
	goto au
av:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(c == 9) != 0 {
		goto c0
	}
	cZ = bD
c1:
	lC = m.G1
	if lC == 0 {
		bO = cZ
		bP = B
		bQ = ay
		bR = bC
		goto j
	}
	bJ = cZ
	goto aw
c0:
	P = 0
	kR = m.G1
	if kR == 2 {
		goto c2
	}
	bE = P
	eI = P
	eJ = P
	eK = P
	eL = P
c3:
	k1 = m.G1
	if k1 == 2 {
		goto c4
	}
	bF = P
c5:
	k8 = m.G1
	if k8 == 0 {
		goto c6
	}
	aA = eI
	aB = eJ
	aC = eK
	bG = eL
c7:
	lc = m.G1
	if lc == 0 {
		goto c8
	}
	bH = bE
c9:
	ld = m.G1
	eQ = 0
	if base.B2i32(ld == eQ)|base.B2i32(bF == eQ) != 0 {
		goto da
	}
	aD = aA
db:
	lg = m.G1
	if lg == 0 {
		goto dc
	}
	Q = bH
	eS = aD
dd:
	lh = m.G1
	if lh == 0 {
		goto de
	}
	bI = eS
df:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(bF == 1) != 0 {
		goto dg
	}
	R = bI
dh:
	ll = m.G1
	if ll == 0 {
		goto di
	}
	cT = aB
dj:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(bF == 2) != 0 {
		goto dk
	}
	cU = Q
dl:
	lp = m.G1
	if lp == 0 {
		goto dm
	}
dn:
	eW = R
do:
	lr = m.G1
	if lr == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	lB = m.G1
	if lB == 1 {
		d = s
		e = bD
		f = B
		g = ay
		h = l
		i = bC
		j = A
		k = 9
		goto a
	}
	cZ = eX
	goto c1
c2:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 20
	kV = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(kV)))
	kW = *(*int32)(unsafe.Add(a, uint32(az)))
	kX = *(*int32)(unsafe.Add(a, uint32(az)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(az)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(az)+16))
	k0 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bE = kW
	eI = k0
	eJ = kX
	eK = kY
	eL = kZ
	goto c3
g:
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = cY
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + 4
	lx = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cV
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = bG
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + 20
	eX = 0
	goto r
c4:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 4
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	bF = k7
	goto c5
c6:
	k9 = m.G0
	eM = k9 - 16
	m.G0 = eM
	eN = bE + 17
	eO = 24
	if uint32(eO) < uint32(eN) {
		goto dq
	}
	cS = eO
dr:
	m.StepsLeft = b - 1
	la = Fn4578(m, cS)
	a = m.M
	b = m.StepsLeft
	lb = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = base.B2i32(la == 0)
	aB = cS
	aC = eM
	bG = lb
	goto c7
dq:
	cS = eN
	goto dr
c8:
	if aA != 0 {
		Q = bE
		eS = aA
		goto dd
	}
	eP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = eP
	bH = eP
	goto c9
da:
	m.StepsLeft = b - 1
	le = Fn4461(m, bH, bG, 5, aB)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		cV = bH
		cW = aA
		cX = aB
		cY = 0
		goto g
	}
	aD = le
	goto db
dc:
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+16))) = uint8(eR)
	*(*int32)(unsafe.Add(a, uint32(aD+12))) = eR
	eW = aD
	goto do
de:
	eT = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = eT
	bI = eT
	goto df
dg:
	m.StepsLeft = b - 1
	lj = Fn4461(m, bI, bG, 8197, 24)
	a = m.M
	b = m.StepsLeft
	eU = 1
	lk = m.G1
	if lk == eU {
		cV = Q
		cW = bI
		cX = aB
		cY = eU
		goto g
	}
	R = lj
	goto dh
di:
	*(*int32)(unsafe.Add(a, uint32(R+20))) = Q
	*(*int64)(unsafe.Add(a, uint32(R+12))) = 0
	cT = R + 16
	goto dj
dk:
	eV = 1
	m.StepsLeft = b - 1
	ln = Fn4616(m, Q, eV)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == eV {
		cV = Q
		cW = R
		cX = cT
		cY = 2
		goto g
	}
	cU = ln
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	lq = 0
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(lq)
	goto dn
dp:
	m.G0 = aC + 16
	eX = eW
	goto r
ax:
	eY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	S = eY
	T = base.B2i32(eY == 0)
	goto ay
az:
	eZ = lE
	goto aA
aB:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(c == 10) != 0 {
		goto ds
	}
	c1 = bJ
dt:
	mb = m.G1
	if mb == 0 {
		bO = c1
		bP = B
		bQ = S
		bR = T
		goto j
	}
	aG = c1
	goto aC
ds:
	e0 = 0
	lG = m.G1
	if lG == 2 {
		goto du
	}
	aF = S
	e2 = e0
dv:
	lN = m.G1
	if lN == 2 {
		goto dw
	}
	e3 = e0
dx:
	lU = m.G1
	if lU == 0 {
		goto dy
	}
	c0 = e2
dz:
	lW = m.G1
	e4 = 0
	if base.B2i32(lW == e4)|base.B2i32(e3 == e4) != 0 {
		goto dA
	}
	e5 = aF
dB:
	lZ = m.G1
	if lZ == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ma = m.G1
	if ma == 1 {
		d = s
		e = bJ
		f = B
		g = S
		h = l
		i = T
		j = A
		k = 10
		goto a
	}
	c1 = e7
	goto dt
du:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 8
	lK = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(lK)))
	lL = *(*int32)(unsafe.Add(a, uint32(e1)))
	lM = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	aF = lL
	e2 = lM
	goto dv
dD:
	l1 = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + 4
	l6 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = aF
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = c0
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 8
	e7 = 0
	goto s
dw:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 4
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	e3 = lT
	goto dx
dy:
	m.StepsLeft = b - 1
	lV = Fn6056(m, aF)
	a = m.M
	b = m.StepsLeft
	c0 = lV
	goto dz
dA:
	m.StepsLeft = b - 1
	lX = Fn7556(m, c0, aF)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		goto dD
	}
	e5 = lX
	goto dB
dC:
	e7 = e5
	goto s
aD:
	bK = B
	goto aE
aF:
	c2 = 0
	me = m.G1
	if me == 2 {
		goto dE
	}
	bM = aG
	c3 = bK
	e8 = c2
	e9 = c2
dF:
	mn = m.G1
	if mn == 2 {
		goto dG
	}
	fa = c2
dH:
	mu = m.G1
	if mu == 0 {
		goto dI
	}
	c4 = e8
	c5 = e9
dJ:
	mx = m.G1
	fb = 0
	if base.B2i32(mx == fb)|base.B2i32(fa == fb) != 0 {
		goto dK
	}
	fc = bM
dL:
	mA = m.G1
	if mA == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	mK = m.G1
	if mK == 1 {
		d = s
		e = aG
		f = bK
		g = S
		h = l
		i = T
		j = A
		k = 11
		goto a
	}
	fe = fd
	goto aG
dE:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 16
	mi = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(mi)))
	mj = *(*int32)(unsafe.Add(a, uint32(bL)))
	mk = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	mm = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	bM = mj
	c3 = mk
	e8 = mm
	e9 = ml
	goto dF
dN:
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = 0
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 4
	mG = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = c4
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 16
	fd = 0
	goto t
dG:
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq - 4
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	fa = mt
	goto dH
dI:
	mv = *(*int32)(unsafe.Add(a, _consts[13]))
	mw = *(*int32)(unsafe.Add(a, _consts[0]))
	c4 = mw
	c5 = mv
	goto dJ
dK:
	m.StepsLeft = b - 1
	my = Fn7526(m, c4, bM, c3, c5)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		goto dN
	}
	fc = my
	goto dL
dM:
	fd = fc
	goto t
aH:
	m.StepsLeft = b - 1
	mM = Fn3076(m, l, bO)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		d = s
		e = bO
		f = bP
		g = bQ
		h = l
		i = bR
		j = A
		k = 12
		goto a
	}
	goto aI
aJ:
	mP = base.B2i32(s != aI)
	if s != aI {
		cQ = s
		eC = mP
		eD = bP
		eE = bQ
		bC = bR
		goto aq
	}
	goto aK
aL:
	m.G0 = V + 16
	m.StepsLeft = b
	return ff
}
func Fn1630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aD, aE, aF, aG, aH, r, aI, aJ, aK, aL, aM, l, p, Y, Z int32
	var aa, aN, aO, aP, aQ, aR, aS, aT, d, aU, aV, ab, x, e, y, aW int32
	var aX, I, J, ac, ad, s, z, K, c, aY, aZ, ae, a0, a1, af, A int32
	var a2, ag, q, t, a3, a4, a5, a6, a7, a8, ah, a9, ba, B, ai, bb int32
	var bc, bd, be, bf, bg, bh, aj, bi, bj, ak, n, al, bk, L, bl, am int32
	var N, bm, an, bn, ao, bo, bp, bq, br, bs, bt, bu, ap, bv, bw, bx int32
	var aq, ar, by, O, bz, as, bA, bB, bC, bD, bE, bF, bG, at, bH, bI int32
	var bJ, bK, bL, bM, bN, au, bO, bP, C, bQ, av, bR, bS, P, bT, bU int32
	var bV, bW, bX, bY, aw, bZ, b0, b1, b2, b3, ax, b4, f, b5, b6, u int32
	var b7, ay, b8, b9, ca, Q, cb, R, cc, cd, ce, az, D, E, cf, cg int32
	var ch, S, ci, cj, v, ck, aA, cl, cm, cn, T, co, U, cp, cq, cr int32
	var aB, F, G, cs, ct, cu, cv, H, V, W, X, cw, aC, cx, cy, g int32
	var h, i, j, k, cz, cA, cB, cC, cD, cE, w, cF, cG, cH int32
	_ = ct
	o = 0
	aD = m.G1
	if aD == 2 {
		goto e
	}
	l = l0
	p = l1
	Y = l2
	Z = o
	aa = o
f:
	aN = m.G1
	if aN == 2 {
		goto g
	}
	d = o
h:
	aU = m.G1
	if aU == 0 {
		goto i
	}
	x = Y
	e = Z
	y = aa
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	s = l
	z = p
	K = x
	c = y
l:
	aY = m.G1
	if aY|z == 0 {
		A = s >> 1
		goto m
	}
	aZ = m.G1
	ae = 0
	if base.B2i32(aZ == ae)|base.B2i32(d == ae) != 0 {
		goto n
	}
	af = s
o:
	A = af
m:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	q = z
	t = K
q:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
	O = A
s:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
	f = O
u:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	u = t
w:
	b7 = m.G1
	if u != 0 {
		goto x
	}
	ay = 1
y:
	if ay != 0 {
		goto z
	}
	R = u
A:
	cc = m.G1
	if cc == 0 {
		goto B
	}
	D = q
	E = R
C:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 4) != 0 {
		goto D
	}
	S = D
E:
	ci = m.G1
	if ci == 0 {
		goto F
	}
	v = E
G:
	ck = m.G1
	if v != 0 {
		goto H
	}
	aA = 1
I:
	if aA != 0 {
		goto J
	}
	U = v
K:
	cp = m.G1
	if cp == 0 {
		goto L
	}
	F = S
	G = U
M:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(d == 6) != 0 {
		goto N
	}
O:
	cv = m.G1
	if cv == 0 {
		goto P
	}
	H = f
	V = F
	W = G
	X = c
b:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(d == 7) != 0 {
		goto Q
	}
R:
	cy = m.G1
	if cy == 0 {
		goto S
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
	r = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l = aI
	p = aM
	Y = aJ
	Z = aK
	aa = aL
	goto f
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = k
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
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
	d = aT
	goto h
i:
	aV = m.G0
	ab = aV - 16
	m.G0 = ab
	x = 1
	e = ab
	y = base.B2i32(l <= 0)
	goto j
k:
	if y != 0 {
		H = l
		V = p
		W = x
		X = y
		goto b
	}
	if l != 1 {
		goto T
	}
	I = 0
	J = x
U:
	ac = base.B2i32(J == 0)
	if J == 0 {
		H = l
		V = p
		W = ac
		X = I
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	s = ad
	z = base.B2i32(ad&1 == 0)
	K = ac
	c = I
	goto l
T:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	I = base.B2i32(aX&-3 != 0)
	J = base.B2i32(l == 2)
	goto U
n:
	m.StepsLeft = b - 1
	a0 = Fn5900(m, s)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		g = s
		h = z
		i = K
		j = c
		k = 0
		goto a
	}
	af = a0
	goto o
p:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	q = e + 12
	t = e + 8
	goto q
r:
	a4 = m.G1
	if a4 == 2 {
		goto V
	}
	B = A
	ai = o
W:
	bb = m.G1
	if bb == 2 {
		goto X
	}
	aj = o
Y:
	bi = m.G1
	if bi == 0 {
		goto Z
	}
	n = ai
	al = o
aa:
	bk = m.G1
	if bk == 0 {
		goto ab
	}
	N = B
ac:
	bm = m.G1
	an = 0
	if base.B2i32(bm == an)|base.B2i32(aj == an) != 0 {
		goto ad
	}
ae:
	ao = N
af:
	bo = m.G1
	if bo == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = 1
	by = m.G1
	if by == ar {
		g = A
		h = q
		i = t
		j = c
		k = ar
		goto a
	}
	O = aq
	goto s
V:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ba = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	B = a9
	ai = ba
	goto W
ah:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = N
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = n
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 8
	aq = 0
	goto c
X:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	aj = bh
	goto Y
Z:
	bj = m.G0
	ak = bj - 16
	m.G0 = ak
	n = ak
	al = base.B2i32(9 < uint32(B))
	goto aa
ab:
	if al != 0 {
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16946255
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25656
		*(*int32)(unsafe.Add(a, uint32(n))) = 16871380
		N = 21
		goto ac
	}
	L = B << 2
	bl = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	am = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[16])))
	if c != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	ao = 0
	goto af
ai:
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15]))) = am
	goto aj
ad:
	m.StepsLeft = b - 1
	Fn1657(m, 21, 16912874, n)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto ah
	}
	goto ae
ag:
	m.G0 = n + 16
	aq = ao
	goto c
t:
	as = 0
	bA = m.G1
	if bA == 2 {
		goto ak
	}
	at = as
al:
	bH = m.G1
	if bH == 2 {
		goto am
	}
	au = as
an:
	bO = m.G1
	if bO == 0 {
		goto ao
	}
	C = at
ap:
	bQ = m.G1
	av = 0
	if base.B2i32(bQ == av)|base.B2i32(au == av) != 0 {
		goto aq
	}
	P = C
ar:
	bT = m.G1
	if bT == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b4 = m.G1
	if b4 == 1 {
		g = O
		h = q
		i = t
		j = c
		k = 2
		goto a
	}
	f = ax
	goto u
ak:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	at = bG
	goto al
at:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + aw
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = C
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + aw
	ax = 0
	goto d
am:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	au = bN
	goto an
ao:
	bP = *(*int32)(unsafe.Add(a, _consts[17]))
	C = bP
	goto ap
aq:
	m.StepsLeft = b - 1
	bR = Fn4462(m, C, 8, 40)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto at
	}
	P = bR
	goto ar
as:
	*(*int64)(unsafe.Add(a, uint32(P+12))) = 2
	ax = P
	goto d
v:
	b6 = *(*int32)(unsafe.Add(a, _consts[18]))
	u = b6
	goto w
x:
	ay = b7
	goto y
z:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(d == 3) != 0 {
		goto au
	}
	Q = u
av:
	cb = m.G1
	if cb == 0 {
		goto aw
	}
ax:
	R = Q
	goto A
au:
	m.StepsLeft = b - 1
	b9 = Fn7938(m, 16790046, 7)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		g = f
		h = q
		i = u
		j = c
		k = 3
		goto a
	}
	Q = b9
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[18])) = Q
	goto ax
B:
	m.StepsLeft = b - 1
	cd = Fn7944(m, R)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = 1
	D = cd
	E = ce<<(uint(az)%32) | az
	goto C
D:
	m.StepsLeft = b - 1
	cg = Fn4774(m, f, D, E)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		g = f
		h = D
		i = E
		j = c
		k = 4
		goto a
	}
	S = cg
	goto E
F:
	cj = *(*int32)(unsafe.Add(a, _consts[19]))
	v = cj
	goto G
H:
	aA = ck
	goto I
J:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(d == 5) != 0 {
		goto ay
	}
	T = v
az:
	co = m.G1
	if co == 0 {
		goto aA
	}
aB:
	U = T
	goto K
ay:
	m.StepsLeft = b - 1
	cm = Fn7938(m, 16828065, 9)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		g = f
		h = S
		i = v
		j = c
		k = 5
		goto a
	}
	T = cm
	goto az
aA:
	*(*int32)(unsafe.Add(a, _consts[19])) = T
	goto aB
L:
	m.StepsLeft = b - 1
	cq = Fn7944(m, U)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = 1
	F = cq
	G = cr<<(uint(aB)%32) | aB
	goto M
N:
	m.StepsLeft = b - 1
	ct = Fn4774(m, f, F, G)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		g = f
		h = F
		i = G
		j = c
		k = 6
		goto a
	}
	goto O
P:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
Q:
	aC = 1
	m.StepsLeft = b - 1
	Fn8600(m, H, aC, 2)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == aC {
		g = H
		h = V
		i = W
		j = X
		k = 7
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1636(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, a7, a8, a9, ba, bb, z, bc, bd, be, bf, c, r, al, s, bg int32
	var bh, bi, bj, bk, bl, bm, e, bn, p, bo, bp, am, an, T, i, t int32
	var bq, A, U, V, br, ao, bs, bt, ap, bu, aq, bv, q, bw, bx, W int32
	var B, C, by, bz, bA, bB, bC, bD, f, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, g, ar, as, at, au, av, aw, ax, bM, bN, bO, bP, bQ, bR, bS int32
	var ay, bT, az, X, aA, bU, Y, aB, aC, aD, aE, D, u, v, aF, aG int32
	var E, bV, bW, Z, aH, aI, aJ, aa, F, G, H, ab, bX, aK, aL, ac int32
	var bY, aM, bZ, b0, b1, aN, aO, I, b2, aP, ad, b3, aQ, b4, aR, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, h, cd, ce, cf, aS, cg, ch, w, x int32
	var y, ci, cj, ck, J, K, L, cl, cm, cn, co, cp, cq, cr, cs, N int32
	var ct, cu, cv, cw, cx, cy, cz, ae, cA, aT, cB, cC, O, cD, cE, aU int32
	var cF, aV, cG, aW, aX, cH, cI, cJ, cK, cL, aY, cM, cN, cO, cP, cQ int32
	var aZ, cR, P, cS, cT, cU, af, ag, ah, ai, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, Q, c3, c4, c5, c6, c7, c8, c9, aj, da, a0, db, dc, R int32
	var dd, de, a1, df, a2, dg, a3, a4, dh, di, dj, dk, dl, a5, dm, dn int32
	var do, dp, dq, a6, dr, ak, ds, dt, du, j, k, l, n, o, dv, dw int32
	var dx, dy, dz, dA, S, dB, dC, dD int32
	var dE int64
	d = 0
	a7 = m.G1
	if a7 == 2 {
		goto i
	}
	c = l0
	r = d
	al = d
	s = d
j:
	bg = m.G1
	if bg == 2 {
		goto k
	}
	e = d
l:
	bn = m.G1
	if bn != 0 {
		goto m
	}
	p = base.B2i32(c == 0)
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	T = r
	i = p
	t = s
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	V = T
r:
	br = m.G1
	ao = 0
	if base.B2i32(br == ao)|base.B2i32(e == ao) != 0 {
		goto s
	}
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	ap = V
v:
	bu = m.G1
	if bu == 0 {
		goto w
	}
	B = ap
	C = t
x:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
z:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	w = B
	x = i
	y = C
b:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
C:
	ck = m.G1
	if ck == 0 {
		goto D
	}
	J = w
	K = x
	L = y
E:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	P = c
G:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	cU = m.G1
	if cU == 0 {
		goto J
	}
	af = P
	ag = J
	ah = K
	ai = L
K:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	ak = af
M:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 6) != 0 {
		goto N
	}
O:
	du = m.G1
	if du == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	bd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	be = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c = bc
	r = be
	al = bd
	s = bf
	goto j
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = o
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = n
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 16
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
	e = bm
	goto l
m:
	p = al
	goto n
o:
	if p != 0 {
		w = r
		x = p
		y = s
		goto b
	}
	if c&3 != 0 {
		w = r
		x = p
		y = s
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp&31 != 12 {
		w = r
		x = p
		y = s
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = am & -2
	T = an
	i = an
	t = am
	goto p
q:
	A = T
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17924184 {
		ap = A
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if U != 0 {
		A = U
		goto Q
	}
	V = U
	goto r
s:
	m.StepsLeft = b - 1
	Fn4018(m, i, 17924184)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		j = c
		k = V
		l = i
		n = t
		o = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aq = c + 20
	if t&1 == 0 {
		goto R
	}
	q = aq
S:
	bw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+52)))
	if bx&2 != 0 {
		J = q
		K = i
		L = t
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if W == 0 {
		af = c
		ag = q
		ah = i
		ai = W
		goto K
	}
	B = q
	C = W
	goto x
R:
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	q = bv
	goto S
y:
	bz = m.G1
	if bz == 2 {
		goto T
	}
	g = C
	ar = d
	as = d
	at = d
	au = d
	av = d
	aw = d
	ax = d
U:
	bM = m.G1
	if bM == 2 {
		goto V
	}
	ay = d
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
	X = as
	aA = ax
Y:
	bU = m.G1
	if bU == 0 {
		goto Z
	}
	aB = X
	aC = at
	aD = au
aa:
	aE = ar
	D = aB
	u = aC
	v = aD
	aF = av
	aG = aw
	E = aA
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	F = aE
	G = v
	H = aF
	ab = aG
ad:
	bX = m.G1
	if bX|ab == 0 {
		goto ae
	}
	ac = ab
af:
	bY = m.G1
	aM = 0
	if base.B2i32(bY == aM)|base.B2i32(ay == aM) != 0 {
		goto ag
	}
ah:
	b0 = m.G1
	if b0 == 0 {
		goto ai
	}
	aN = E
aj:
	aO = ac
	I = aN
ak:
	b2 = m.G1
	if b2 == 0 {
		goto al
	}
am:
	aQ = G
an:
	b4 = m.G1
	if b4 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 32
	bD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g = bE
	ar = bL
	as = bF
	at = bG
	au = bH
	av = bI
	aw = bJ
	ax = bK
	goto U
c:
	aS = 1
	cg = m.G1
	if cg == aS {
		j = c
		k = B
		l = i
		n = C
		o = aS
		goto a
	}
	goto z
ap:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = F
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 32
	goto c
V:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ay = bS
	goto W
X:
	az = int32(*(*int16)(unsafe.Add(a, uint32(g)+16)))
	X = base.B2i32(0 < az)
	aA = az
	goto Y
Z:
	if X != 0 {
		Y = 0
		aB = Y
		aC = Y
		aD = Y
		goto aa
	}
	aQ = 0
	goto an
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(g)+100))
	Z = bW + D
	aH = Z + 16
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if aI&4 == 0 {
		aa = v
		goto d
	}
	dE = *(*int64)(unsafe.Add(a, uint32(Z)))
	if 1 < uint64(dE) {
		aa = v
		goto d
	}
	if 30 < uint32(u) {
		goto aq
	}
	aJ = int32(1) << (uint(u) % 32)
ar:
	aa = v | aJ
d:
	F = aH
	G = aa
	H = Z
	ab = aI & 36864
	goto ad
aq:
	aJ = -2147483648
	goto ar
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(H+24)))
	aL = base.B2i32(aK == 0)
	if aK == 0 {
		aO = aL
		I = E
		goto ak
	}
	ac = aL
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1788(m, H)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ap
	}
	goto ah
ai:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	aN = b1
	goto aj
al:
	aP = 1
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(aP)
	ad = u + aP
	b3 = base.B2i32(ad < base.I32_extend16_s(I))
	if ad < base.I32_extend16_s(I) {
		aE = F
		D = D + 40
		u = ad
		v = G
		aF = b3
		aG = aO
		E = I
		goto ab
	}
	goto am
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(g)+220))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+224))
	if b5&(aQ^aR)^aR != 0 {
		goto as
	}
at:
	goto c
as:
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+152)) = uint8(b6)
	goto at
A:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	m.StepsLeft = b
	return c
B:
	m.StepsLeft = b - 1
	Fn4019(m, c, 16793025)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		j = c
		k = w
		l = x
		n = y
		o = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cm = m.G1
	if cm == 2 {
		goto au
	}
	N = 16839122
av:
	ct = m.G1
	if ct == 2 {
		goto aw
	}
	ae = 0
ax:
	cA = m.G1
	aT = 0
	if base.B2i32(cA == aT)|base.B2i32(ae == aT) != 0 {
		goto ay
	}
	O = N
az:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(ae == 1) != 0 {
		goto aA
	}
	aV = O
aB:
	cG = m.G1
	if cG == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cR = m.G1
	if cR == 1 {
		j = c
		k = J
		l = K
		n = L
		o = 3
		goto a
	}
	P = aZ
	goto G
au:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	N = cs
	goto av
f:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aX
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aY
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aW
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + aY
	aZ = 0
	goto e
aw:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	ae = cz
	goto ax
ay:
	m.StepsLeft = b - 1
	cB = Fn7546(m, N)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		aW = N
		aX = 0
		goto f
	}
	O = cB
	goto az
aA:
	m.StepsLeft = b - 1
	cE = Fn8434(m, O)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cF = m.G1
	if cF == aU {
		aW = O
		aX = aU
		goto f
	}
	aV = cE
	goto aB
aC:
	aZ = aV
	goto e
H:
	m.StepsLeft = b - 1
	Fn3992(m, P, 16873559, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		j = P
		k = J
		l = K
		n = L
		o = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cW = m.G1
	if cW == 2 {
		goto aD
	}
	Q = 16839122
aE:
	c3 = m.G1
	if c3 == 2 {
		goto aF
	}
	aj = 0
aG:
	da = m.G1
	a0 = 0
	if base.B2i32(da == a0)|base.B2i32(aj == a0) != 0 {
		goto aH
	}
	R = Q
aI:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(aj == 1) != 0 {
		goto aJ
	}
	a2 = R
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dr = m.G1
	if dr == 1 {
		j = af
		k = ag
		l = ah
		n = ai
		o = 5
		goto a
	}
	ak = a6
	goto M
aD:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	Q = c2
	goto aE
h:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = a4
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + a5
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = a3
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + a5
	a6 = 0
	goto g
aF:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aj = c9
	goto aG
aH:
	m.StepsLeft = b - 1
	db = Fn7546(m, Q)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		a3 = Q
		a4 = 0
		goto h
	}
	R = db
	goto aI
aJ:
	m.StepsLeft = b - 1
	de = Fn8434(m, R)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	df = m.G1
	if df == a1 {
		a3 = R
		a4 = a1
		goto h
	}
	a2 = de
	goto aK
aL:
	a6 = a2
	goto g
N:
	m.StepsLeft = b - 1
	Fn3992(m, ak, 16792079, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = ak
		k = ag
		l = ah
		n = ai
		o = 6
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bn = Fn2009(m, c)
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
	Fn2010(m, c)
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
	bC = *(*int32)(unsafe.Add(a, _consts[20]))
	L = base.B2i32(bC == 0)
	goto I
J:
	if L != 0 {
		aN = L
		ah = z
		goto P
	}
	bE = *(*int32)(unsafe.Add(a, _consts[21]))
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
	bJ = 18698216
	bK = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = bK - ag
	bL = 18698252
	bM = *(*int32)(unsafe.Add(a, _consts[22]))
	aL = bM - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aL
	aM = aL
	goto O
Q:
	bO = *(*int32)(unsafe.Add(a, _consts[23]))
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
	Fn2010(m, d)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[20]))
	S = base.B2i32(bZ == 0)
	goto ae
af:
	if S != 0 {
		aS = S
		goto al
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[21]))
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
	b6 = 18698216
	b7 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = b7 - al
	b8 = 18698252
	b9 = *(*int32)(unsafe.Add(a, _consts[22]))
	aQ = b9 - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aQ
	aR = aQ
	goto ak
am:
	cb = *(*int32)(unsafe.Add(a, _consts[23]))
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
	Fn2010(m, C)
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
func Fn1849(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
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
	Fn1729(m, t)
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
	cr = Fn1730(m, e)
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
	cx = Fn1713(m, J)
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
	al = 16849138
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
	a1 = 16829541
aF:
	if P != 0 {
		goto aG
	}
	a2 = 16849138
aH:
	an = a2
	a3 = am
	goto aD
aE:
	a1 = 16852120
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
	aq = 16814261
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
	cZ = Fn1739(m, ap, aq, x)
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
	df = Fn1719(m, V)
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
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[24]))))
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
	ds = Fn1719(m, B)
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
	av = 16893406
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
	dR = Fn1739(m, au, av, C)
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
	d6 = Fn1734(m, p)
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
	aC = 16819573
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
	et = Fn1739(m, aB, aC, D)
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
func Fn1913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[25]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[25]))))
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
	F = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[26]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l+v))))
	if F == ak {
		goto Q
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[25]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[25]))))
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
	bi = Fn1914(m, d, w, r)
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
	Fn1915(m, x, 0)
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
func Fn2049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = k
	ay = 0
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
	D = ac
	v = aA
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
	W = aO
	ay = bV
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
	D = W
	v = ay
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
	Fn2022(m, j, D)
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
	Fn1662(m, d, b)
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
	bk = *(*int32)(unsafe.Add(a, _consts[20]))
	H = base.B2i32(bk == 0)
	goto A
B:
	if H != 0 {
		aq = H
		goto H
	}
	bm = *(*int32)(unsafe.Add(a, _consts[21]))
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
	br = 18698216
	bs = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = bs - P
	bt = 18698252
	bu = *(*int32)(unsafe.Add(a, _consts[22]))
	ao = bu - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = ao
	ap = ao
	goto G
I:
	bw = *(*int32)(unsafe.Add(a, _consts[23]))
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
	bC = Fn1683(m, z, v)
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
	bG = Fn1668(m, v)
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
func Fn2059(m *base.Module, l0 int32, l1 int32) {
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
	Fn1662(m, b, e)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[20]))
	C = base.B2i32(a1 == 0)
	goto y
z:
	if C != 0 {
		ah = C
		goto F
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[21]))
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
	a8 = 18698216
	a9 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = a9 - O
	ba = 18698252
	bb = *(*int32)(unsafe.Add(a, _consts[22]))
	af = bb - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = af
	ag = af
	goto E
G:
	bd = *(*int32)(unsafe.Add(a, _consts[23]))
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
	Fn1662(m, b, d)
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
	bw = *(*int32)(unsafe.Add(a, _consts[20]))
	G = base.B2i32(bw == 0)
	goto Y
Z:
	if G != 0 {
		at = G
		goto af
	}
	by = *(*int32)(unsafe.Add(a, _consts[21]))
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
	bD = 18698216
	bE = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = bE - P
	bF = 18698252
	bG = *(*int32)(unsafe.Add(a, _consts[22]))
	ar = bG - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = ar
	as = ar
	goto ae
ag:
	bI = *(*int32)(unsafe.Add(a, _consts[23]))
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
	Fn1863(m, b, R)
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
func Fn2197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	w = j
	aM = aL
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
	U = an
	ar = ao
	L = aP
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	o = G
	H = U
	i = L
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
	w = a5
	aM = bX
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
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))))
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
	U = ap
	ar = base.B2i32(aQ <= base.I64_extend_i32_u(aq))
	L = aQ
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
	H = as
	i = aS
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
	bt = Fn1683(m, o, i)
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
	bB = Fn1684(m, o, d, i)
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
func Fn2259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aK = Fn1683(m, f, 48)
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
	aO = *(*int32)(unsafe.Add(a, _consts[20]))
	B = base.B2i32(aO == 0)
	goto p
q:
	if B != 0 {
		R = f
		Z = B
		S = r
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[28]))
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
	aV = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(aV) <= 47 {
		goto at
	}
au:
	aj = *(*int64)(unsafe.Add(a, _consts[30]))
	if aj <= 0 {
		goto c
	}
	ak = base.I64_extend_i32_s(u)
	al = int64(*(*uint32)(unsafe.Add(a, _consts[16])))
	if aj-ak <= al {
		goto av
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 0
c:
	aW = *(*int32)(unsafe.Add(a, _consts[32]))
	v = aW
	goto v
at:
	*(*int32)(unsafe.Add(a, _consts[29])) = 48
	goto au
av:
	*(*int32)(unsafe.Add(a, _consts[31])) = 1
	am = *(*int64)(unsafe.Add(a, _consts[33]))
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
	a1 = *(*int32)(unsafe.Add(a, _consts[21]))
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
	a6 = 18698216
	a7 = *(*int32)(unsafe.Add(a, _consts[16]))
	P = a7 + O
	*(*int32)(unsafe.Add(a, _consts[16])) = P
	a8 = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(a8) < uint32(P) {
		goto aw
	}
ax:
	a9 = 18698252
	ba = *(*int32)(unsafe.Add(a, _consts[22]))
	Q = ba + 1
	*(*int32)(unsafe.Add(a, _consts[22])) = Q
	bb = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(Q) <= uint32(bb) {
		K = d
		c = o
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = Q
	K = d
	c = o
	goto b
aw:
	*(*int32)(unsafe.Add(a, _consts[15])) = P
	goto ax
E:
	bd = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn1863(m, e, d)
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
	Fn1663(m, e, x)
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
	Fn1863(m, e, t)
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
	Fn1663(m, e, y)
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
	Fn2222(m, e, z)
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
func Fn2284(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = 16871808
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
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[25]))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[25]))))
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
	C = 16871883
	goto e
q:
	m.StepsLeft = b - 1
	Fn1724(m, k, 16815115, h)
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
	ay = 16842369
	goto ao
u:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	K = h + 16
	goto v
w:
	m.StepsLeft = b - 1
	Fn1724(m, k, 16815134, K)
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
	bo = Fn2329(m, c, L, 0)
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
	bt = Fn2329(m, c, N, 0)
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
	Fn1662(m, c, d)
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
	bI = *(*int32)(unsafe.Add(a, _consts[20]))
	P = base.B2i32(bI == 0)
	goto S
T:
	if P != 0 {
		aI = P
		aJ = n
		goto Z
	}
	bK = *(*int32)(unsafe.Add(a, _consts[21]))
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
	bP = 18698216
	bQ = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = bQ - ag
	bR = 18698252
	bS = *(*int32)(unsafe.Add(a, _consts[22]))
	aG = bS - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aG
	aH = aG
	goto Y
aa:
	bU = *(*int32)(unsafe.Add(a, _consts[23]))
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
func Fn2332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Y = *(*int32)(unsafe.Add(a, _consts[35]))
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
	Fn1724(m, q, 16779118, 0)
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
	aX = Fn1683(m, w, 12)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[20]))
	D = base.B2i32(a1 == 0)
	goto B
C:
	if D != 0 {
		ah = D
		S = i
		goto P
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[28]))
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
	a8 = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(a8) <= 11 {
		goto ag
	}
ah:
	aj = *(*int64)(unsafe.Add(a, _consts[30]))
	if aj <= 0 {
		goto c
	}
	ak = base.I64_extend_i32_s(r)
	al = int64(*(*uint32)(unsafe.Add(a, _consts[16])))
	if aj-ak <= al {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 0
c:
	a9 = *(*int32)(unsafe.Add(a, _consts[32]))
	x = a9
	goto H
ag:
	*(*int32)(unsafe.Add(a, _consts[29])) = 12
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[31])) = 1
	am = *(*int64)(unsafe.Add(a, _consts[33]))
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
	be = *(*int32)(unsafe.Add(a, _consts[21]))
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
	bj = 18698216
	bk = *(*int32)(unsafe.Add(a, _consts[16]))
	R = bk + Q
	*(*int32)(unsafe.Add(a, _consts[16])) = R
	bl = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(bl) < uint32(R) {
		goto aj
	}
ak:
	bm = 18698252
	bn = *(*int32)(unsafe.Add(a, _consts[22]))
	y = bn + 1
	*(*int32)(unsafe.Add(a, _consts[22])) = y
	bo = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(y) <= uint32(bo) {
		p = j
		U = y
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = y
	p = j
	U = y
	goto e
aj:
	*(*int32)(unsafe.Add(a, _consts[15])) = R
	goto ak
Q:
	bq = *(*int32)(unsafe.Add(a, _consts[32]))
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
func Fn2501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ax, ay, az, aA, aB, i, aC, aD, aE, aF, aG, aH, aI, aJ, o int32
	var L, N, c, f, ad, ae, af, aK, aL, aM, aN, aO, aP, aQ, p, aR int32
	var aS, ag, aT, d, O, aU, aV, aW, ah, s, t, q, P, aX, ai, aY int32
	var aj, Q, aZ, a0, g, a1, a2, C, a3, a4, R, a5, ak, a6, a7, u int32
	var a8, S, T, al, am, a9, ba, an, U, D, ao, bb, E, bc, bd, be int32
	var ap, l, n, F, bf, bg, G, bh, bi, H, bj, bk, bl, aq, e, V int32
	var bm, bn, bo, bp, h, bq, v, br, W, X, ar, as, Y, at, bs, j int32
	var bt, r, bu, Z, aa, bv, bw, au, bx, I, J, by, K, ab, av, aw int32
	var bz, bA, bB, bC, w, x, y, z, A, bD, bE, bF, bG, bH, bI, k int32
	var bJ, bK, bL int32
	var ac, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3 int64
	_ = bA
	B = 0
	ax = m.G1
	if ax == 2 {
		goto k
	}
	o = l0
	L = l1
	N = l2
	c = l3
	f = l4
	ad = B
	ae = B
	af = B
l:
	aK = m.G1
	if aK == 2 {
		goto m
	}
	p = B
n:
	aR = m.G1
	if aR == 0 {
		goto o
	}
	d = ad
	O = ae
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	s = L
	t = N
	q = O
	P = af
r:
	aX = m.G1
	if s != 0 {
		goto s
	}
	ai = 1
t:
	if ai != 0 {
		goto u
	}
	T = o
	al = s
	am = t
v:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
	U = T
	D = al
	ao = am
x:
	bb = m.G1
	if bb != 0 {
		goto y
	}
	E = d - -64
z:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(p == 2) != 0 {
		goto A
	}
	ap = E
B:
	l = U
	n = D
	F = ap
d:
	bf = m.G1
	if bf == 0 {
		goto C
	}
	G = F
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	H = G
F:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(p == 3) != 0 {
		goto G
	}
	aq = n
H:
	e = aq
	V = H
I:
	bm = m.G1
	if bm == 0 {
		goto J
	}
	av = V
	aw = f
K:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(p == 4) != 0 {
		goto L
	}
a:
	bC = m.G1
	if bC == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
k:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 32
	aB = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = aC
	L = aJ
	N = aD
	c = aE
	f = aF
	ad = aG
	ae = aH
	af = aI
	goto l
b:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = A
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = P
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 32
	m.StepsLeft = b
	return
m:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	p = aQ
	goto n
o:
	aS = m.G0
	ag = aS - 96
	m.G0 = ag
	aT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d = ag
	O = aT
	goto p
q:
	if O != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = *(*int32)(unsafe.Add(a, uint32(N<<4+L+8)))
	s = base.B2i32(ah == 0)
	t = ah
	q = aW
	P = aV
	goto r
s:
	ai = aX
	goto t
u:
	aY = m.G1
	aj = 0
	if base.B2i32(aY == aj)|base.B2i32(p == aj) != 0 {
		goto O
	}
	g = s
P:
	a1 = m.G1
	if a1 == 0 {
		goto Q
	}
	C = t
R:
	a3 = m.G1
	if a3 == 0 {
		goto S
	}
	R = o
T:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(p == 1) != 0 {
		goto U
	}
V:
	a7 = m.G1
	if a7 == 0 {
		goto a
	}
	u = R
W:
	a8 = m.G1
	if a8 == 0 {
		goto X
	}
	T = u
	al = g
	am = C
	goto v
O:
	Q = 0
	m.StepsLeft = b - 1
	aZ = Fn2310(m, q, t, Q, Q)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		w = o
		x = s
		y = t
		z = f
		A = Q
		goto b
	}
	g = aZ
	goto P
Q:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+83)))
	C = base.B2i32(a2 == 0)
	goto R
S:
	if C != 0 {
		u = o
		goto W
	}
	a4 = base.B2i32(g == 0)
	if g == 0 {
		goto a
	}
	R = a4
	goto T
U:
	m.StepsLeft = b - 1
	Fn1663(m, q, g)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a6 = m.G1
	if a6 == ak {
		w = R
		x = g
		y = C
		z = f
		A = ak
		goto b
	}
	goto V
X:
	S = base.B2i32(f <= 0)
	if f <= 0 {
		l = u
		n = g
		F = S
		goto d
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1237
	if g != 0 {
		U = u
		D = g
		ao = S
		goto x
	}
	l = u
	n = 0
	F = S
	goto d
w:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(q)+83)))
	if ba != 0 {
		goto a
	}
	an = 0
	l = T
	n = an
	F = base.B2i32(f <= an)
	goto d
y:
	E = ao
	goto z
A:
	m.StepsLeft = b - 1
	bd = Fn1843(m, E, D)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		w = U
		x = D
		y = E
		z = f
		A = 2
		goto b
	}
	ap = bd
	goto B
C:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	G = base.B2i32(bg != 114)
	goto D
E:
	if G != 0 {
		e = n
		V = G
		goto I
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = bi
	goto F
G:
	m.StepsLeft = b - 1
	bk = Fn2503(m, l, n, H)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		w = l
		x = n
		y = H
		z = f
		A = 3
		goto b
	}
	aq = bk
	goto H
J:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bn
	bM = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bR
	bo = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bo
	bS = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bX
	bp = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bp
	bY = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = b3
	if 0 <= P {
		I = V
		J = f
		goto c
	}
	h = c
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bq | -2147483648
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch v - 114 {
	case 0, 59:
		goto Z
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 56, 57:
		I = h
		J = v
		goto c
	case 25:
		goto aa
	case 44, 55, 58:
		W = h
		goto g
	default:
	}
	if v != 36 {
		I = h
		J = v
		goto c
	}
Z:
	bx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	h = bx
	goto Y
c:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if by&1 == 0 {
		ab = I
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if K == 0 {
		ab = K
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(K)+72)) = c
	ab = K
h:
	av = ab
	aw = J
	goto K
g:
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	ar = 1
	if X == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if as <= 0 {
		goto i
	}
	Y = X + 8
	at = as
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Y)))
	j = bs
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bt | -2147483648
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(r) <= 138 {
		goto ad
	}
	switch r - 158 {
	case 0:
		Z = j
		aa = ar
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto e
	case 15:
		goto f
	default:
	}
	if r != 139 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Z = bu
	aa = ar
j:
	bv = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	m.StepsLeft = b - 1
	Fn2496(m, bv, aa)
	a = m.M
	b = m.StepsLeft
ae:
	au = at - 1
	if au != 0 {
		Y = Y + 16
		at = au
		goto ab
	}
i:
	I = W
	J = v
	goto c
aa:
	br = *(*int32)(unsafe.Add(a, uint32(h)+20))
	W = br
	goto g
f:
	bw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	j = bw
	goto ac
e:
	switch r - 169 {
	case 0, 3:
		Z = j
		aa = 1
		goto j
	default:
		goto ae
	}
ad:
	if r == 36 {
		goto f
	}
	if r != 114 {
		goto e
	}
	goto f
L:
	m.StepsLeft = b - 1
	bA = Fn2332(m, l, 1210, e)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		w = l
		x = e
		y = av
		z = aw
		A = 4
		goto b
	}
	goto a
M:
	m.G0 = d + 96
	goto N
}
func Fn2587(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aG, aH, aI, aJ, aK, g, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, s, e, c, T, U, V, z, W, X, Y, aV, aW, aX, aY, aZ int32
	var a0, a1, t, a2, a3, Z, a4, aa, a5, ab, A, d, h, k, p, q int32
	var a6, B, r, a7, a8, a9, ba, bb, ac, C, bc, ad, l, D, bd, be int32
	var ae, bf, af, bg, bh, E, bi, ag, bj, ah, bk, bl, ai, aj, bm, ak int32
	var u, F, bn, bo, al, bp, am, v, bq, w, br, an, n, bs, G, ao int32
	var bt, H, bu, bv, bw, bx, by, ap, aq, ar, I, bz, o, bA, as, at int32
	var J, bB, au, K, L, N, bC, bD, bE, av, aw, ax, bF, ay, az, aA int32
	var bG, bH, bI, O, P, Q, bJ, bK, bL, bM, bN, bO, i, bP, bQ, bR int32
	var bS, aB, R, x, aC, f, aD, y, aE, aF, S int64
	j = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	s = l0
	e = l1
	c = l2
	T = j
	U = j
	V = j
	z = j
	W = j
	X = j
	Y = j
	aB = 0
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	t = j
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	A = T
	d = U
	h = V
	k = W
	p = X
	q = Y
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	l = A
	D = z
	x = aB
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	f = x
q:
	be = m.G1
	if d != 0 {
		goto r
	}
	ae = 1
s:
	if ae != 0 {
		goto t
	}
	ag = l
u:
	bj = m.G1
	if bj == 0 {
		goto v
	}
	F = ag
w:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(t == 1) != 0 {
		goto x
	}
	am = F
y:
	v = am
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	w = v
	y = f
b:
	br = m.G1
	if br != 0 {
		goto B
	}
	an = d
C:
	n = an
	aE = y
D:
	bs = m.G1
	if bs == 0 {
		goto E
	}
	H = d
F:
	bu = m.G1
	if bu == 0 {
		goto G
	}
H:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(t == 2) != 0 {
		goto I
	}
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	ap = n
	aq = h
L:
	ar = ap
	I = aq
M:
	bz = m.G1
	if bz == 0 {
		goto N
	}
	ay = D
O:
	az = I
	aA = ay
P:
	bG = m.G1
	if bG == 0 {
		goto Q
	}
a:
	bI = m.G1
	if bI == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 48
	aK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bS = *(*int64)(unsafe.Add(a, uint32(g)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = aL
	e = aU
	c = aM
	T = aN
	U = aO
	V = aP
	z = aQ
	W = aR
	X = aS
	Y = aT
	aB = bS
	goto i
c:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = Q
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = q
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 48
	m.StepsLeft = b
	return
j:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	t = a1
	goto k
l:
	a3 = m.G0
	Z = a3 - 16
	m.G0 = Z
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+136))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+28))
	A = base.B2i32(ab <= 0)
	d = a4
	h = ab
	k = aa
	p = a5
	q = Z
	goto m
n:
	if A == 0 {
		goto T
	}
	ad = z
U:
	R = base.I64_extend_i32_s(h)
	l = base.B2i32(R&(R-1) != 0)
	D = ad
	x = R
	goto o
T:
	B = 0
	r = d + 12
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if a7 == c {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r-4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a8 != a9 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	bb = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if ba != bb {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac == 179 {
		goto d
	}
	az = B
	aA = ac
	goto P
W:
	ad = bc
	goto U
d:
	C = B + 1
	bc = base.B2i32(h != C)
	if h != C {
		B = C
		r = r + 20
		goto V
	}
	goto W
p:
	if l != 0 {
		w = l
		y = x
		goto b
	}
	if h != 0 {
		goto X
	}
	aC = 20
Y:
	f = aC
	goto q
X:
	aC = x * 40
	goto Y
r:
	ae = be
	goto s
t:
	bf = m.G1
	af = 0
	if base.B2i32(bf == af)|base.B2i32(t == af) != 0 {
		goto Z
	}
	E = l
aa:
	bi = m.G1
	if bi == 0 {
		v = E
		goto z
	}
	ag = E
	goto u
Z:
	m.StepsLeft = b - 1
	bg = Fn1683(m, k, f)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		O = l
		P = d
		S = f
		Q = 0
		goto c
	}
	E = bg
	goto aa
v:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+380))
	bk = base.B2i32(uint32(ah) <= uint32(d))
	if uint32(ah) <= uint32(d) {
		u = bk
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)+372))
	if uint32(bl) <= uint32(d) {
		goto ab
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)+376))
	bm = base.B2i32(uint32(d) < uint32(aj))
	if uint32(d) < uint32(aj) {
		u = bm
		goto e
	}
	aD = int64(*(*uint16)(unsafe.Add(a, uint32(k)+334)))
	ak = base.B2i32(uint64(f) <= uint64(aD))
	if uint64(f) <= uint64(aD) {
		w = ak
		y = f
		goto b
	}
	u = ak
e:
	F = u
	goto w
ab:
	ai = base.B2i32(uint64(f) < 129)
	if uint64(f) < 129 {
		w = ai
		y = f
		goto b
	}
	u = ai
	goto e
x:
	m.StepsLeft = b - 1
	bo = Fn1684(m, k, d, f)
	a = m.M
	b = m.StepsLeft
	al = 1
	bp = m.G1
	if bp == al {
		O = F
		P = d
		S = f
		Q = al
		goto c
	}
	am = bo
	goto y
A:
	if v != 0 {
		n = v
		aE = f
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	goto a
B:
	an = w
	goto C
E:
	G = h*20 + n
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ao
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(G))) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	bt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bt + 1
	if h < ao {
		goto a
	}
	H = base.B2i32(h <= p)
	goto F
G:
	if H != 0 {
		ar = n
		I = h
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	goto H
I:
	m.StepsLeft = b - 1
	Fn1724(m, s, 16806854, q)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		O = n
		P = H
		S = aE
		Q = 2
		goto c
	}
	goto J
K:
	by = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ap = by
	aq = p
	goto L
N:
	o = ar + I*20
	bA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -1
	at = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if J == 0 {
		goto f
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bB == 179 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if au <= 0 {
		goto f
	}
	K = 0
	L = J + 8
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bC != 168 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if as != bD {
		goto g
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(N)+32)))
	if at&65535 == bE {
		ax = K
		goto ad
	}
g:
	av = K + 1
	if av != au {
		K = av
		L = L + 16
		goto ac
	}
f:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aw + 1
	ax = aw
ad:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ax
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ay = bF
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	if aA&255 == 168 {
		goto ae
	}
af:
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(az)
	goto a
ae:
	bH = 170
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bH)
	goto af
R:
	m.G0 = q + 16
	goto S
}
func Fn2608(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ae = ac
	al = E
	am = E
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
	L = ae
	q = al
	r = am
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
	ae = aW
	al = bc
	am = bd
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
	bu = Fn1837(m, br, w+8, bs, bt)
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
	bA = Fn1837(m, bx, x+8, by, bz)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	m.G0 = x + ar
	k = a0
b:
	as = aq<<3 + 48
	y = base.B2i32(ao == 0)
	l = base.I64_extend_i32_u(as)
	L = k
	q = as
	r = ao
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
	bD = Fn1683(m, r, l)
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
	bH = Fn1668(m, l)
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
	Fn1729(m, z)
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
	Fn1724(m, W, 16779118, 0)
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
	cA = Fn1837(m, cx, B+8, cy, cz)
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
	cG = Fn1837(m, cD, C+8, cE, cF)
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
	Fn1799(m, u, c, 48, 0, 1248)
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
func Fn2727(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bE = Fn2728(m, c, aa, Z)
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
	bN = Fn1676(m, H, at)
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
	bT = Fn2185(m, d, aO, ae, aO)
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
	Fn2196(m, c, f, t)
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
	Fn2729(m, c, d)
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
	b4 = Fn1688(m, 16921938, N)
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
	ca = Fn1728(m, aj, i, -1, aT, -1)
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
	cd = *(*int32)(unsafe.Add(a, _consts[20]))
	ak = base.B2i32(cd == 0)
	goto Y
Z:
	if ak != 0 {
		aX = ak
		am = I
		goto af
	}
	cf = *(*int32)(unsafe.Add(a, _consts[21]))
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
	ck = 18698216
	cl = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = cl - av
	cm = 18698252
	cn = *(*int32)(unsafe.Add(a, _consts[22]))
	aV = cn - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aV
	aW = aV
	goto ae
ag:
	cp = *(*int32)(unsafe.Add(a, _consts[23]))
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
	Fn1729(m, V)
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
	Fn1724(m, aB, 16779118, 0)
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
	Fn2221(m, d)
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
func Fn2817(m *base.Module, l0 int32) int32 {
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
	bQ = 17929144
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
	cY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	ge = *(*int64)(unsafe.Add(a, uint32(h)+40))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = cX
	aF = cY
	bh = c6
	E = cZ
	o = c0
	bi = c1
	p = c2
	bj = c3
	K = c5
	bk = c4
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
	di = Fn1713(m, V)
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
	gf = Fn1714(m, X, 0)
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
	ds = Fn1822(m, Y, bp)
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
	c = 17929144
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
	dV = Fn1725(m, c, ad, bA)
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
	ea = Fn1676(m, c, aO)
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
	Fn1731(m, aj, 25)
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
	eQ = Fn1725(m, d, ao, bY)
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
	e5 = Fn1676(m, d, aZ)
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
	Fn1731(m, f, 7)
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
func Fn2832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn2834(m, i, H, q, u)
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
	Fn2941(m, i, I, X)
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
func Fn2875(m *base.Module, l0 int32) {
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
	Fn2876(m, v)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[20]))
	x = base.B2i32(a2 == 0)
	goto v
w:
	if x != 0 {
		ak = x
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[21]))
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
	a9 = 18698216
	ba = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = ba - P
	bb = 18698252
	bc = *(*int32)(unsafe.Add(a, _consts[22]))
	ai = bc - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = ai
	aj = ai
	goto B
D:
	be = *(*int32)(unsafe.Add(a, _consts[23]))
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
	bj = *(*int32)(unsafe.Add(a, _consts[20]))
	B = base.B2i32(bj == 0)
	goto L
M:
	if B != 0 {
		ap = B
		goto S
	}
	bl = *(*int32)(unsafe.Add(a, _consts[21]))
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
	bq = 18698216
	br = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = br - Q
	bs = 18698252
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	an = bt - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = an
	ao = an
	goto R
T:
	bv = *(*int32)(unsafe.Add(a, _consts[23]))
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
	bA = *(*int32)(unsafe.Add(a, _consts[20]))
	F = base.B2i32(bA == 0)
	goto ab
ac:
	if F != 0 {
		au = F
		goto ai
	}
	bC = *(*int32)(unsafe.Add(a, _consts[21]))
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
	bH = 18698216
	bI = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = bI - R
	bJ = 18698252
	bK = *(*int32)(unsafe.Add(a, _consts[22]))
	as = bK - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = as
	at = as
	goto ah
aj:
	bM = *(*int32)(unsafe.Add(a, _consts[23]))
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
	bQ = *(*int32)(unsafe.Add(a, _consts[20]))
	I = base.B2i32(bQ == 0)
	goto ap
aq:
	if I != 0 {
		ax = I
		goto aw
	}
	bS = *(*int32)(unsafe.Add(a, _consts[21]))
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
	bX = 18698216
	bY = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = bY - T
	bZ = 18698252
	b0 = *(*int32)(unsafe.Add(a, _consts[22]))
	av = b0 - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = av
	aw = av
	goto av
ax:
	b2 = *(*int32)(unsafe.Add(a, _consts[23]))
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
func Fn2950(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aO, aP, aQ, aR, aS, r, aT, aU, aV, aW, aX, aY, aZ, f, s int32
	var i, C, ag, ah, ai, a0, a1, a2, a3, a4, a5, a6, g, a7, a8, aj int32
	var a9, V, A, ba, bb, c, D, bc, ak, W, bd, al, be, bf, h, bg int32
	var bh, E, bi, bj, bk, F, bl, am, bm, an, bn, G, bo, X, ao, bp int32
	var bq, ap, aq, br, bs, H, bt, bu, I, bv, bw, bx, Y, by, bz, bA int32
	var bB, bC, ar, as, at, bD, bE, J, bF, bG, bH, au, av, v, aw, bI int32
	var bJ, t, bK, ax, bL, bM, ay, bN, bO, K, bP, bQ, bR, az, bS, bT int32
	var L, bU, bV, bW, aA, bX, N, bY, w, O, d, bZ, aB, b0, b1, b2 int32
	var B, b3, b4, b5, P, b6, Z, b7, b8, b9, ca, aa, cb, cc, cd, ce int32
	var cf, aC, cg, ch, e, Q, ci, cj, ck, cl, cm, cn, co, aD, cp, cq int32
	var R, aE, cr, cs, aF, S, ct, aG, cu, ab, ac, ad, cv, aH, cw, cx int32
	var aI, cy, cz, cA, cB, cC, cD, cE, cF, aJ, cG, cH, cI, ae, cJ, aK int32
	var T, cK, cL, j, k, l, n, o, p, cM, cN, cO, cP, cQ, cR, u int32
	var cS, cT, cU int32
	var cV, af, aL, y, aM, U, x, cW, aN, q int64
	_, _ = bz, bB
	z = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	f = l0
	s = l1
	i = l2
	C = z
	ag = z
	ah = z
	ai = z
	af = 0
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	g = z
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	V = ag
	A = ai
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	c = V
	D = ah
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	W = D
	y = af
o:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(g == al) != 0 {
		goto p
	}
	h = W
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	E = C
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	F = E
u:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	G = F
w:
	bo = m.G1
	if bo == 0 {
		goto x
	}
	ao = G
y:
	bp = m.G1
	if bp == 0 {
		goto z
	}
	ap = ao
A:
	aq = ap
B:
	br = m.G1
	if br == 0 {
		goto C
	}
	H = aq
D:
	bt = m.G1
	if bt == 0 {
		goto E
	}
	I = H
F:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	Y = I
H:
	by = m.G1
	if by == 0 {
		goto I
	}
	as = Y
J:
	at = as
K:
	bD = m.G1
	if bD == 0 {
		goto L
	}
	J = at
M:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
O:
	bH = m.G1
	if bH == 0 {
		goto P
	}
	av = h
Q:
	v = J
	aw = av
	aM = y
R:
	bI = m.G1
	if bI == 0 {
		goto S
	}
	t = aw
	U = aM
T:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
	ay = s
V:
	bN = m.G1
	if bN == 0 {
		goto W
	}
	K = ay
	x = U
X:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
	az = K
Z:
	bS = m.G1
	if bS == 0 {
		goto aa
	}
	L = az
ab:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
	aA = L
ad:
	bX = m.G1
	if bX == 0 {
		goto ae
	}
	w = aA
	O = i
	d = c
af:
	bZ = m.G1
	if O != 0 {
		goto ag
	}
	aB = 1
ah:
	if aB != 0 {
		goto ai
	}
aj:
	b2 = m.G1
	if b2 != 0 {
		goto ak
	}
	B = 0
al:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 8) != 0 {
		goto am
	}
	P = t
an:
	b6 = m.G1
	if b6 == 0 {
		goto ao
	}
ap:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 9) != 0 {
		goto aq
	}
	aK = B
ar:
	T = aK
c:
	cK = m.G1
	if cK == 0 {
		goto as
	}
b:
	cL = m.G1
	if cL == 0 {
		goto at
	}
au:
	m.StepsLeft = b
	return
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 36
	aS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cV = *(*int64)(unsafe.Add(a, uint32(r)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(r)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = aT
	s = aZ
	i = aU
	C = aV
	ag = aW
	ah = aX
	ai = aY
	af = cV
	goto g
a:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = p
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = A
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 36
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
	g = a6
	goto i
j:
	a8 = m.G0
	aj = a8 - 16
	m.G0 = aj
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	V = a9
	A = aj
	goto k
l:
	if V != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+96))
	c = f + 96
	D = bb
	goto m
n:
	if D != 0 {
		v = C
		aw = D
		aM = af
		goto R
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = aL
	W = ak
	y = aL
	goto o
p:
	m.StepsLeft = b - 1
	be = Fn1688(m, 16970660, A)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		j = s
		k = i
		l = C
		n = c
		o = W
		q = y
		p = 0
		goto a
	}
	h = be
	goto q
r:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+44))
	E = bh
	goto s
t:
	if E != 0 {
		ao = E
		goto y
	}
	if h != 0 {
		bj = *(*int32)(unsafe.Add(a, uint32(f)))
		bk = *(*int32)(unsafe.Add(a, uint32(bj)))
		F = bk
		goto u
	}
	T = 7
	goto c
v:
	am = 0
	m.StepsLeft = b - 1
	bm = Fn1712(m, F, h, -1, 165, am, c, am)
	a = m.M
	b = m.StepsLeft
	an = 1
	bn = m.G1
	if bn == an {
		j = s
		k = i
		l = F
		n = c
		o = h
		q = y
		p = an
		goto a
	}
	G = bm
	goto w
x:
	if G == 1 {
		goto av
	}
	X = G
aw:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = X
	aq = X
	goto B
av:
	X = 11
	goto aw
z:
	bq = base.B2i32(h == 0)
	if h == 0 {
		goto b
	}
	ap = bq
	goto A
C:
	bs = *(*int32)(unsafe.Add(a, _consts[20]))
	H = base.B2i32(bs == 0)
	goto D
E:
	if H != 0 {
		at = H
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, _consts[21]))
	I = bu
	goto F
G:
	m.StepsLeft = b - 1
	bw = m.T0[I].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		j = s
		k = i
		l = I
		n = c
		o = h
		q = y
		p = 2
		goto a
	}
	Y = bw
	goto H
I:
	bz = 18698216
	bA = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = bA - Y
	bB = 18698252
	bC = *(*int32)(unsafe.Add(a, _consts[22]))
	ar = bC - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = ar
	as = ar
	goto J
L:
	bE = *(*int32)(unsafe.Add(a, _consts[23]))
	J = bE
	goto M
N:
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		j = s
		k = i
		l = J
		n = c
		o = h
		q = y
		p = 3
		goto a
	}
	goto O
P:
	au = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if au != 0 {
		goto b
	}
	av = au
	goto Q
S:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	t = bJ
	U = base.I64_extend_i32_s(s)
	goto T
U:
	ax = 1
	m.StepsLeft = b - 1
	bL = Fn1826(m, t, ax, U)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == ax {
		j = s
		k = i
		l = v
		n = c
		o = t
		q = U
		p = 4
		goto a
	}
	ay = bL
	goto V
W:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	K = bO
	x = base.I64_extend_i32_s(i)
	goto X
Y:
	m.StepsLeft = b - 1
	bQ = Fn1826(m, K, 2, x)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = K
		k = i
		l = v
		n = c
		o = t
		q = x
		p = 5
		goto a
	}
	az = bQ
	goto Z
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	L = bT
	goto ab
ac:
	m.StepsLeft = b - 1
	bV = Fn1713(m, L)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		j = L
		k = i
		l = v
		n = c
		o = t
		q = x
		p = 6
		goto a
	}
	aA = bV
	goto ad
ae:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N != 0 {
		cW = *(*int64)(unsafe.Add(a, uint32(N)+136))
		bY = *(*int32)(unsafe.Add(a, uint32(N)))
		w = bY
		O = base.B2i32(cW <= 0)
		d = N
		goto af
	}
	T = 0
	goto c
ag:
	aB = bZ
	goto ah
ai:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 7) != 0 {
		goto ax
	}
ay:
	goto aj
ax:
	m.StepsLeft = b - 1
	Fn1721(m, w, d)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		j = w
		k = O
		l = v
		n = d
		o = t
		q = x
		p = 7
		goto a
	}
	goto ay
ak:
	B = O
	goto al
am:
	m.StepsLeft = b - 1
	b4 = Fn1722(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		j = w
		k = B
		l = v
		n = d
		o = t
		q = x
		p = 8
		goto a
	}
	P = b4
	goto an
ao:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Z
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+151)) = uint8(b7)
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aN
	b8 = 65282
	*(*uint16)(unsafe.Add(a, uint32(d)+148)) = uint16(b8)
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Z
	if P == Z {
		goto az
	}
aA:
	goto ap
az:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+83)))
	if b9 == 0 {
		T = B
		goto c
	}
	goto aA
aq:
	aa = 0
	cb = m.G1
	if cb == 2 {
		goto aB
	}
	e = w
	Q = P
aC:
	ci = m.G1
	if ci == 2 {
		goto aD
	}
	aD = aa
aE:
	cp = m.G1
	if cp == 0 {
		goto aF
	}
	R = aa
	aE = aa
aG:
	cr = m.G1
	if cr == 0 {
		goto aH
	}
	ad = Q
aI:
	cv = m.G1
	aH = 0
	if base.B2i32(cv == aH)|base.B2i32(aD == aH) != 0 {
		goto aJ
	}
aK:
	cx = m.G1
	if cx == 0 {
		goto aL
	}
	aI = ad
aM:
	cy = m.G1
	if cy == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cJ = m.G1
	if cJ == 1 {
		j = w
		k = B
		l = v
		n = d
		o = P
		q = x
		p = 9
		goto a
	}
	aK = ae
	goto ar
aB:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aC)))
	ch = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	e = cg
	Q = ch
	goto aC
aO:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ad
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	ae = 0
	goto d
aD:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aD = co
	goto aE
aF:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	R = cq
	aE = base.B2i32(Q == 3082)
	goto aG
aH:
	if aE|R&255 == 0 {
		aI = Q
		goto aM
	}
	cs = base.B2i32(R&255 == 0)
	if R&255 == 0 {
		ac = cs
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if aF != 0 {
		ac = aF
		goto e
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = S
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(S)
	ct = *(*int32)(unsafe.Add(a, uint32(e)+328))
	aG = ct - 1
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = aG
	if aG == S {
		goto aP
	}
	ab = S
aQ:
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(ab)
	ac = ab
e:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 7
	ad = ac
	goto aI
aP:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(e)+334)))
	ab = cu
	goto aQ
aJ:
	m.StepsLeft = b - 1
	Fn1731(m, e, 7)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aO
	}
	goto aK
aL:
	ae = 7
	goto d
aN:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+72))
	ae = aI & cz
	goto d
as:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = T
	goto b
at:
	m.G0 = A + 16
	goto au
}
func Fn2954(m *base.Module, l0 int32, l1 int64, l2 int64) {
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
	a9 = Fn1688(m, 16939725, u)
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
	bh = Fn1712(m, B, h, -1, 165, ak, c, ak)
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
	bo = *(*int32)(unsafe.Add(a, _consts[20]))
	D = base.B2i32(bo == 0)
	goto D
E:
	if D != 0 {
		at = D
		V = C
		goto K
	}
	bq = *(*int32)(unsafe.Add(a, _consts[21]))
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
	bv = 18698216
	ap = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = ap - U
	bw = 18698252
	bx = *(*int32)(unsafe.Add(a, _consts[22]))
	aq = bx - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aq
	ar = aq
	as = ap
	goto J
L:
	bz = *(*int32)(unsafe.Add(a, _consts[23]))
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
	bG = Fn1826(m, G, av, ac)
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
	bL = Fn1826(m, H, 2, ad)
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
	bQ = Fn1713(m, I)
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
	Fn1721(m, r, d)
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
	bZ = Fn1722(m, d)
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
	Fn1731(m, e, 7)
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
func Fn3004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bu = *(*int32)(unsafe.Add(a, uint32(e)+140))
	bv = *(*int32)(unsafe.Add(a, _consts[36]))
	U = bu
	V = bt
	q = bv
	goto r
s:
	aA = bw
	goto t
u:
	m.StepsLeft = b - 1
	by = Fn1667(m)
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
	bD = Fn1671(m, V, al)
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
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[37]))))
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
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+uint32(_consts[38]))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+uint32(_consts[39]))))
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
	I = int32(*(*uint16)(unsafe.Add(a, uint32(aN&-2)+uint32(_consts[40]))))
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
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+uint32(_consts[41]))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+uint32(_consts[40]))))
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
func Fn3020(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bI, bJ, bK, bL, bM, d, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, I, c, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, bZ int32
	var b0, b1, b2, b3, b4, b5, ad, b6, aT, b7, b8, ae, aU, o, b9, af int32
	var aV, aW, aX, aY, aZ, J, g, n, h, i, a0, K, ca, a1, cb, a2 int32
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
	n = aV
	h = aW
	i = aX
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
	j = n
	k = h
	l = i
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
	aO = bV
	aP = bT
	aQ = bU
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
		j = n
		k = h
		l = i
		w = K
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(x)))
	if ce != 0 {
		u = L
		v = J
		j = n
		k = h
		l = i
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
	B = 17927981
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
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+76))
	P = base.B2i32(ch != 177)
	p = ci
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
	cl = Fn1879(m, p, A)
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
	cL = Fn1881(m, C, E)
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
	cS = Fn1881(m, C, X)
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
	cW = Fn1881(m, C, s)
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
		j = n
		k = h
		l = i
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
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[42]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ab+t))))
	if aC == aD {
		goto au
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[25]))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[25]))))
	dd = base.B2i32(aG != bA)
	if aG != bA {
		u = dd
		v = aG
		j = n
		k = h
		l = i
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
		j = aE
		k = h
		l = i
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
	j = aE
	k = bz
	l = by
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
		n = j
		h = k
		i = l
		a0 = x
		K = w
		goto r
	}
	goto J
K:
	if 0 <= j {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4696837146684686336
	if l < 0 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4692333547057315840
	di = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(di+l<<3))) = 1
	aI = o | 512
	bH = float64(250000)
	bC = 2
aI:
	if k < 0 {
		ac = aI
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bH
	dj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(dj+k<<3))) = bC
	bD = aI | 1024
	goto L
aG:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4636737291354636288
	dh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(dh+j<<3))) = 1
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
func Fn3324(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, cZ, c0, c1, c2, c3, A, c4, c5, c6, c7, c8, c, K, bH, bI int32
	var L, c9, da, db, dc, dd, de, df, g, dg, bJ, bK, aM, Z, dh, bL int32
	var di, dj, N, dk, B, bM, dl, al, am, aa, dm, an, dn, do, s, dp int32
	var aN, bN, dq, bO, aO, bP, bQ, bR, bS, aP, aQ, dr, ds, dt, q, bT int32
	var t, du, ab, dv, dw, u, dx, dy, dz, dA, dB, dC, bU, bV, O, bW int32
	var aR, dD, aS, dE, dF, dG, ao, dH, dI, ap, dJ, dK, dL, C, P, dM int32
	var bX, dN, dO, dP, dQ, dR, aq, dS, dT, dU, dV, aT, aU, aV, bY, dW int32
	var dX, dY, dZ, d0, d1, d2, aW, d3, d4, Q, ar, as, D, d5, bZ, d6 int32
	var d7, d8, d9, aX, ea, aY, eb, ec, b0, ed, b1, b2, ee, ef, eg, eh int32
	var ei, ej, at, ek, el, em, b3, en, au, eo, b4, ep, eq, er, es, et int32
	var aZ, eu, ev, d, b5, ew, ex, ey, ez, eA, eB, eC, R, eD, a0, eE int32
	var eF, b6, b7, a1, eG, b8, eH, eI, b9, eJ, eK, S, eL, eM, ca, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, cb, eW, eX, cc, eY, ac, ad, eZ int32
	var e0, e1, e2, e3, e4, a2, e5, e6, e7, e8, e9, T, E, v, w, fa int32
	var av, fb, fc, fd, fe, ff, aw, fg, fh, fi, cd, ce, cf, fj, fk, fl int32
	var fm, fn, fo, fp, a3, fq, fr, a4, cg, fs, ax, ay, a5, ft, ch, fu int32
	var fv, x, fw, a6, fx, fy, fz, ci, fA, fB, cj, ck, cl, fC, fD, fE int32
	var fF, fG, fH, az, fI, fJ, fK, cm, fL, ae, fM, aA, fN, fO, fP, fQ int32
	var fR, aB, fS, fT, fU, cn, co, cp, fV, fW, fX, fY, fZ, f0, f1, a7 int32
	var f2, f3, a8, cq, f4, aC, aD, a9, f5, cr, f6, f7, y, f8, ba, f9 int32
	var ga, gb, cs, gc, gd, ct, cu, cv, ge, gf, gg, gh, gi, gj, aE, gk int32
	var gl, gm, cw, gn, aF, gp, cx, gq, gr, gs, gt, gu, aG, gv, gw, gx int32
	var bb, bc, cy, gy, gz, gA, gB, gC, gD, gE, bd, gF, gG, be, cz, cA int32
	var gH, aH, aI, bf, gI, cB, gJ, gK, z, gL, bg, gM, gN, gO, cC, gP int32
	var gQ, cD, cE, cF, gR, gS, gT, gU, gV, gW, aJ, gX, gY, gZ, cG, g0 int32
	var bh, g1, cH, g2, g3, g4, g5, g6, bi, g7, g8, e, cI, g9, ha, hb int32
	var hc, hd, he, hf, U, hg, bj, hh, hi, cJ, cK, bk, hj, cL, hk, hl int32
	var cM, hm, hn, V, ho, hp, cN, hq, hr, hs, ht, hu, hv, hw, hx, hy int32
	var cO, hz, hA, cP, hB, af, ag, hC, hD, hE, hF, hG, hH, bl, hI, hJ int32
	var hK, hL, hM, i, j, k, l, n, hN, hO, hP, hQ, hR, hS, F, hT int32
	var hU, hV int32
	var cQ, hW, hX, aK, bm, hY, f, bn, aL, hZ, bo, G, h0, bp, cR, h float64
	var cS, h1, cT, bq, ah, h2, br, W, h3, H, h4, h5, bs, bt, h6, bu float64
	var bv, cU, h7, ai, X, bw, r, h8, bx, h9, by, ia, cV, bz, bA, bB float64
	var bC, ib, I, ic, id, bD, bE, ie, bF, bG, cW, ig, aj, Y, cX, J float64
	var o, p float64
	var cY int64
	ak = 0
	cQ = float64(0)
	cZ = m.G1
	if cZ == 2 {
		goto v
	}
	c = l0
	K = l1
	bH = ak
	bI = ak
	L = ak
	aK = cQ
	bm = cQ
w:
	c9 = m.G1
	if c9 == 2 {
		goto x
	}
	g = ak
y:
	dg = m.G1
	if dg == 0 {
		goto z
	}
	aM = bH
	Z = bI
A:
	dh = m.G1
	bL = 0
	if base.B2i32(dh == bL)|base.B2i32(g == bL) != 0 {
		goto B
	}
	f = bm
C:
	dj = m.G1
	if dj != 0 {
		goto D
	}
	N = base.B2i32(K&1 == 0)
E:
	dk = m.G1
	if dk == 0 {
		goto F
	}
	al = K
	am = N
	aa = L
	aL = aK
G:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	s = am
I:
	dp = m.G1
	if dp == 0 {
		goto J
	}
	aP = al
	aQ = aa
K:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	bo = aL
M:
	dt = m.G1
	if dt == 0 {
		J = bo
		goto b
	}
	q = aP
	bT = s
	t = aQ
	G = bo
N:
	du = m.G1
	if du != 0 {
		goto O
	}
	ab = base.B2i32(q == 0)
P:
	dv = m.G1
	if dv == 0 {
		goto Q
	}
	u = ab
R:
	dx = m.G1
	if dx == 0 {
		goto S
	}
T:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(g == 3) != 0 {
		goto U
	}
	bp = G
V:
	dA = m.G1
	if dA == 0 {
		J = bp
		goto b
	}
	cR = bp
W:
	dB = m.G1
	if dB == 0 {
		goto X
	}
	aS = q
	ah = cR
Y:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
	ao = aS
aa:
	dH = m.G1
	if dH == 0 {
		goto ab
	}
	ap = u
ac:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
	br = ah
ae:
	dL = m.G1
	if dL == 0 {
		J = br
		goto b
	}
	C = ao
	P = ap
	W = br
k:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
	au = c
ag:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(g == 7) != 0 {
		goto ah
	}
	bw = W
ai:
	e9 = m.G1
	if e9 == 0 {
		J = bw
		goto b
	}
	T = au
	E = C
	v = P
	w = t
	r = bw
g:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(g == 8) != 0 {
		goto aj
	}
	ae = T
ak:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(g == 9) != 0 {
		goto al
	}
	aF = E
am:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(g == 10) != 0 {
		goto an
	}
	bh = ae
ao:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(g == 11) != 0 {
		goto ap
	}
	cX = r
aq:
	J = cX
b:
	hM = m.G1
	if hM == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 36
	c3 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	c5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	hW = *(*float64)(unsafe.Add(a, uint32(A)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	hX = *(*float64)(unsafe.Add(a, uint32(A)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = c4
	K = c8
	bH = c5
	bI = c6
	L = c7
	aK = hW
	bm = hX
	goto w
a:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = n
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(F)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = Z
	*(*float64)(unsafe.Add(a, uint32(F)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = l
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 36
	m.StepsLeft = b
	return float64(0)
x:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	g = df
	goto y
z:
	bJ = m.G0
	bK = bJ - 16
	m.G0 = bK
	aM = bJ
	Z = bK
	goto A
B:
	m.StepsLeft = b - 1
	hY = Fn3300(m, c)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		i = c
		j = K
		k = aM
		l = L
		o = aK
		p = bm
		n = 0
		goto a
	}
	f = hY
	goto C
D:
	N = aM
	goto E
F:
	if N != 0 {
		q = K
		bT = N
		t = L
		G = aK
		goto N
	}
	B = K >> 1
	bn = base.F64_convert_i32_s(B)
	if B == 0 {
		T = c
		E = B
		v = N
		w = L
		r = bn
		goto g
	}
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		T = c
		E = B
		v = N
		w = L
		r = bn
		goto g
	}
	bM = B >> 31
	dl = *(*int32)(unsafe.Add(a, _consts[43]))
	al = B
	am = dl
	aa = bM ^ B - bM
	aL = bn
	goto G
H:
	an = 1
	m.StepsLeft = b - 1
	dn = Fn3251(m, am, an, an)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == an {
		i = c
		j = al
		k = am
		l = aa
		o = aL
		p = f
		n = an
		goto a
	}
	s = dn
	goto I
J:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if aN&16384 != 0 {
		goto as
	}
	dq = *(*int32)(unsafe.Add(a, uint32(s+16)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = aa
	bO = aN
	aO = 1
at:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = aO
	bP = 0
	bQ = base.B2i32(bP <= al)
	if bQ == bP {
		goto au
	}
	bS = bQ
av:
	aP = bS
	aQ = aO
	goto K
as:
	bN = aN&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	bO = bN
	aO = aa
	goto at
au:
	bR = bO & -8193
	*(*int32)(unsafe.Add(a, uint32(s))) = bR
	bS = bR
	goto av
L:
	m.StepsLeft = b - 1
	hZ = Fn3325(m, c, s)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		i = c
		j = aP
		k = s
		l = aQ
		o = aL
		p = f
		n = 2
		goto a
	}
	bo = hZ
	goto M
O:
	ab = bT
	goto P
Q:
	if ab != 0 {
		C = q
		P = ab
		W = G
		goto k
	}
	if q&2 != 0 {
		C = q
		P = ab
		W = G
		goto k
	}
	dw = *(*int32)(unsafe.Add(a, uint32(q)))
	u = dw&31 - 4
	goto R
S:
	switch u {
	case 0:
		cR = G
		goto W
	default:
		C = q
		P = u
		W = G
		goto k
	case 6:
	}
	goto T
U:
	m.StepsLeft = b - 1
	h0 = Fn3325(m, c, q)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		i = c
		j = q
		k = u
		l = t
		o = G
		p = f
		n = 3
		goto a
	}
	bp = h0
	goto V
X:
	h = *(*float64)(unsafe.Add(a, uint32(q+12)))
	if base.F64_ne(h, h) != 0 {
		J = h
		goto b
	}
	if base.F64_eq(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aw
	}
	bU = base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000)))
	if bU != 0 {
		T = c
		E = bU
		v = u
		w = t
		r = h
		goto g
	}
	bV = base.F64_eq(h, float64(0))
	if bV != 0 {
		T = c
		E = bV
		v = u
		w = t
		r = h
		goto g
	}
	O = Z + 12
	cY = base.I64_reinterpret_f64(h)
	bW = 2047
	aR = base.I32_wrap_i64(int64(uint64(cY)>>52)) & bW
	if aR != bW {
		goto ax
	}
	cT = h
ay:
	bq = cT
l:
	aS = O
	ah = base.F64_mul(bq, base.F64_reinterpret_i64(base.I64_extend_i32_u(int32(1076))<<52))
	goto Y
aw:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dC&32 != 0 {
		goto az
	}
	cS = float64(-1)
aA:
	J = base.F64_div(cS, h)
	goto b
az:
	cS = float64(1)
	goto aA
ax:
	if aR != 0 {
		*(*int32)(unsafe.Add(a, uint32(O))) = aR - 1022
		cT = base.F64_reinterpret_i64(cY&-9218868437227405313 | 4602678819172646912)
		goto ay
	}
	if base.F64_eq(h, float64(0)) == 0 {
		m.StepsLeft = b - 1
		h1 = Fn9779(m, base.F64_mul(h, float64(1.8446744073709552e+19)), O)
		a = m.M
		b = m.StepsLeft
		dD = *(*int32)(unsafe.Add(a, uint32(O)))
		*(*int32)(unsafe.Add(a, uint32(O))) = dD + -64
		bq = h1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	bq = h
	goto l
Z:
	m.StepsLeft = b - 1
	dF = Fn3298(m, ah)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		i = c
		j = aS
		k = u
		l = t
		o = ah
		p = f
		n = 4
		goto a
	}
	ao = dF
	goto aa
ab:
	dI = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ap = dI - 53
	goto ac
ad:
	m.StepsLeft = b - 1
	h2 = Fn3326(m, c, ao, ap)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		i = c
		j = ao
		k = ap
		l = t
		o = ah
		p = f
		n = 5
		goto a
	}
	br = h2
	goto ae
af:
	bX = 0
	dN = m.G1
	if dN == 2 {
		goto aB
	}
	aT = c
	aU = C
	aV = 3729
	bY = bX
aC:
	dW = m.G1
	if dW == 2 {
		goto aD
	}
	aW = bX
aE:
	d3 = m.G1
	if d3 == 0 {
		goto aF
	}
	ar = aT
	as = aU
	D = bY
aG:
	d5 = m.G1
	bZ = 0
	if base.B2i32(d5 == bZ)|base.B2i32(aW == bZ) != 0 {
		goto aH
	}
aI:
	d7 = m.G1
	if d7 == 0 {
		goto aJ
	}
	aX = ar
aK:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aW == 1) != 0 {
		goto aL
	}
	b0 = as
aM:
	ed = m.G1
	if ed == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	en = m.G1
	if en == 1 {
		i = c
		j = C
		k = P
		l = t
		o = W
		p = f
		n = 6
		goto a
	}
	au = b3
	goto ag
aB:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 16
	dR = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aq)))
	dT = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	aT = dS
	aU = dT
	aV = dU
	bY = dV
	goto aC
n:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = b2
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(at))) = b1
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = D
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 16
	b3 = 0
	goto m
aD:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	aW = d2
	goto aE
aF:
	d4 = m.G0
	Q = d4 - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aT
	ar = Q + 12
	as = Q + 8
	D = Q
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5882(m, ar, as)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		b1 = ar
		b2 = 0
		goto n
	}
	goto aI
aJ:
	d8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aX = d9
	goto aK
aL:
	aY = 1
	m.StepsLeft = b - 1
	eb = Fn8624(m, aX, aV, aY, D)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == aY {
		b1 = aX
		b2 = aY
		goto n
	}
	b0 = eb
	goto aM
aN:
	m.G0 = D + 16
	b3 = b0
	goto m
ah:
	b4 = 0
	ep = m.G1
	if ep == 2 {
		goto aO
	}
	d = au
	b5 = b4
	H = float64(0)
aP:
	ew = m.G1
	if ew == 2 {
		goto aQ
	}
	R = b4
aR:
	eD = m.G1
	if eD != 0 {
		goto aS
	}
	a0 = base.B2i32(d == 0)
aT:
	eE = m.G1
	if eE == 0 {
		goto aU
	}
	a1 = a0
aV:
	eG = m.G1
	b8 = 0
	if base.B2i32(eG == b8)|base.B2i32(R == b8) != 0 {
		goto aW
	}
aX:
	eI = m.G1
	if eI == 0 {
		goto aY
	}
	b9 = a1
aZ:
	eJ = m.G1
	if eJ == 0 {
		goto a0
	}
	S = b9
a1:
	eL = m.G1
	if eL == 0 {
		goto a2
	}
a3:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(R == 1) != 0 {
		goto a4
	}
	bs = H
a5:
	eO = m.G1
	if eO == 0 {
		goto a6
	}
	bt = bs
a7:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(R == 2) != 0 {
		goto a8
	}
	bu = bt
a9:
	eR = m.G1
	if eR == 0 {
		goto ba
	}
	bv = bu
bb:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(R == 3) != 0 {
		goto bc
	}
bd:
	eU = m.G1
	if eU == 0 {
		goto be
	}
	cU = bv
bf:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(R == 4) != 0 {
		goto bg
	}
	cc = d
bh:
	eY = m.G1
	if eY == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e8 = m.G1
	if e8 == 1 {
		i = au
		j = C
		k = P
		l = t
		o = W
		p = f
		n = 7
		goto a
	}
	bw = X
	goto ai
aO:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 16
	et = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ev = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	h3 = *(*float64)(unsafe.Add(a, uint32(aZ)+8))
	d = eu
	b5 = ev
	H = h3
	goto aP
e:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = ad
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = d
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ac
	*(*float64)(unsafe.Add(a, uint32(a2)+8)) = ai
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 16
	X = float64(0)
	goto c
aQ:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	R = eC
	goto aR
aS:
	a0 = b5
	goto aT
aU:
	if a0 == 0 {
		goto bj
	}
bk:
	b6 = 0
	b7 = base.B2i32(d&1 == b6)
	if b7 == b6 {
		goto bl
	}
	a1 = b7
	goto aV
bj:
	eF = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		b9 = eF
		goto aZ
	}
	goto bk
bl:
	X = base.F64_convert_i32_s(d >> 1)
	goto c
aW:
	m.StepsLeft = b - 1
	Fn4035(m, d, 16798879)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		ac = a1
		ai = H
		ad = 0
		goto e
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	S = eK&31 - 4
	goto a1
a2:
	switch S {
	case 0:
		goto bm
	case 1:
		bv = H
		goto bb
	default:
		cU = H
		goto bf
	case 6:
	case 11:
		bt = H
		goto a7
	}
	goto a3
bm:
	h4 = *(*float64)(unsafe.Add(a, uint32(d+12)))
	X = h4
	goto c
a4:
	m.StepsLeft = b - 1
	h5 = Fn3299(m, d)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eN = m.G1
	if eN == ca {
		ac = S
		ai = H
		ad = ca
		goto e
	}
	bs = h5
	goto a5
a6:
	X = bs
	goto c
a8:
	m.StepsLeft = b - 1
	h6 = Fn6114(m, d)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		ac = S
		ai = bt
		ad = 2
		goto e
	}
	bu = h6
	goto a9
ba:
	X = bu
	goto c
bc:
	m.StepsLeft = b - 1
	Fn4035(m, d, 16798879)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		ac = S
		ai = bv
		ad = 3
		goto e
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cb = 4
	m.StepsLeft = b - 1
	eW = Fn6093(m, d, cb, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		ac = S
		ai = cU
		ad = cb
		goto e
	}
	cc = eW
	goto bh
bi:
	h7 = *(*float64)(unsafe.Add(a, uint32(cc+12)))
	X = h7
	goto c
aj:
	av = 0
	fb = m.G1
	if fb == 2 {
		goto bn
	}
	bx = f
	cd = av
	ce = av
	cf = av
bo:
	fj = m.G1
	if fj == 2 {
		goto bp
	}
	a3 = av
bq:
	fq = m.G1
	if fq == 0 {
		goto br
	}
	ax = cd
	ay = ce
	a5 = cf
bs:
	ft = m.G1
	ch = 0
	if base.B2i32(ft == ch)|base.B2i32(a3 == ch) != 0 {
		goto bt
	}
	x = ax
bu:
	fw = m.G1
	if fw == 0 {
		goto bv
	}
	a6 = ay
bw:
	fx = m.G1
	if fx == 0 {
		goto bx
	}
by:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(a3 == 1) != 0 {
		goto bz
	}
h:
	fB = m.G1
	if fB == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fL = m.G1
	if fL == 1 {
		i = T
		j = E
		k = v
		l = w
		o = r
		p = f
		n = 8
		goto a
	}
	ae = cm
	goto ak
bn:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 20
	ff = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ff)))
	h8 = *(*float64)(unsafe.Add(a, uint32(aw)))
	fg = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	bx = h8
	cd = fi
	ce = fg
	cf = fh
	goto bo
p:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = cl
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*float64)(unsafe.Add(a, uint32(az))) = bx
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = a5
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 20
	cm = 0
	goto o
bp:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	a3 = fp
	goto bq
br:
	fr = m.G0
	a4 = fr - 16
	m.G0 = a4
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cg
	fs = *(*int32)(unsafe.Add(a, _consts[44]))
	ax = cg
	ay = fs
	a5 = a4
	goto bs
bt:
	m.StepsLeft = b - 1
	fu = Fn4461(m, ax, ay, 4, 20)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		cj = ax
		ck = ay
		cl = 0
		goto p
	}
	x = fu
	goto bu
bv:
	*(*float64)(unsafe.Add(a, uint32(x+12))) = bx
	a6 = base.B2i32(x == 0)
	goto bw
bx:
	if a6 != 0 {
		goto h
	}
	if x&3 != 0 {
		goto h
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if fy&8 != 0 {
		goto h
	}
	goto by
bz:
	m.StepsLeft = b - 1
	Fn8430(m, x)
	a = m.M
	b = m.StepsLeft
	ci = 1
	fA = m.G1
	if fA == ci {
		cj = x
		ck = a6
		cl = ci
		goto p
	}
	goto h
bA:
	m.G0 = a5 + 16
	cm = x
	goto o
al:
	aA = 0
	fN = m.G1
	if fN == 2 {
		goto bB
	}
	by = r
	cn = aA
	co = aA
	cp = aA
bC:
	fV = m.G1
	if fV == 2 {
		goto bD
	}
	a7 = aA
bE:
	f2 = m.G1
	if f2 == 0 {
		goto bF
	}
	aC = cn
	aD = co
	a9 = cp
bG:
	f5 = m.G1
	cr = 0
	if base.B2i32(f5 == cr)|base.B2i32(a7 == cr) != 0 {
		goto bH
	}
	y = aC
bI:
	f8 = m.G1
	if f8 == 0 {
		goto bJ
	}
	ba = aD
bK:
	f9 = m.G1
	if f9 == 0 {
		goto bL
	}
bM:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(a7 == 1) != 0 {
		goto bN
	}
i:
	gd = m.G1
	if gd == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gn = m.G1
	if gn == 1 {
		i = ae
		j = E
		k = v
		l = w
		o = r
		p = f
		n = 9
		goto a
	}
	aF = cw
	goto am
bB:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 20
	fR = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fR)))
	h9 = *(*float64)(unsafe.Add(a, uint32(aB)))
	fS = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	fU = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	by = h9
	cn = fU
	co = fS
	cp = fT
	goto bC
r:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = cv
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*float64)(unsafe.Add(a, uint32(aE))) = by
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = a9
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 20
	cw = 0
	goto q
bD:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	a7 = f1
	goto bE
bF:
	f3 = m.G0
	a8 = f3 - 16
	m.G0 = a8
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = cq
	f4 = *(*int32)(unsafe.Add(a, _consts[44]))
	aC = cq
	aD = f4
	a9 = a8
	goto bG
bH:
	m.StepsLeft = b - 1
	f6 = Fn4461(m, aC, aD, 4, 20)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		ct = aC
		cu = aD
		cv = 0
		goto r
	}
	y = f6
	goto bI
bJ:
	*(*float64)(unsafe.Add(a, uint32(y+12))) = by
	ba = base.B2i32(y == 0)
	goto bK
bL:
	if ba != 0 {
		goto i
	}
	if y&3 != 0 {
		goto i
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if ga&8 != 0 {
		goto i
	}
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn8430(m, y)
	a = m.M
	b = m.StepsLeft
	cs = 1
	gc = m.G1
	if gc == cs {
		ct = y
		cu = ba
		cv = cs
		goto r
	}
	goto i
bO:
	m.G0 = a9 + 16
	cw = y
	goto q
an:
	cx = 0
	gq = m.G1
	if gq == 2 {
		goto bP
	}
	bb = ae
	bc = aF
	cy = cx
	cV = float64(0)
bQ:
	gy = m.G1
	if gy == 2 {
		goto bR
	}
	bd = cx
bS:
	gF = m.G1
	if gF == 0 {
		goto bT
	}
	aH = bb
	aI = bc
	bf = cy
	bC = cV
bU:
	gI = m.G1
	cB = 0
	if base.B2i32(gI == cB)|base.B2i32(bd == cB) != 0 {
		goto bV
	}
	z = aI
bW:
	gL = m.G1
	if gL == 0 {
		goto bX
	}
	bg = aH
bY:
	gM = m.G1
	if gM == 0 {
		goto bZ
	}
b0:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(bd == 1) != 0 {
		goto b1
	}
j:
	gQ = m.G1
	if gQ == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	g0 = m.G1
	if g0 == 1 {
		i = ae
		j = aF
		k = v
		l = w
		o = r
		p = f
		n = 10
		goto a
	}
	bh = cG
	goto ao
bP:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 20
	gu = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(aG)))
	ia = *(*float64)(unsafe.Add(a, uint32(aG)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	gx = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	bb = gv
	bc = gx
	cy = gw
	cV = ia
	goto bQ
t:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = cF
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cD
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = cE
	*(*float64)(unsafe.Add(a, uint32(aJ)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = bf
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 20
	cG = 0
	goto s
bR:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	bd = gE
	goto bS
bT:
	gG = m.G0
	be = gG - 16
	m.G0 = be
	cz = 12
	bz = *(*float64)(unsafe.Add(a, uint32(bb+cz)))
	bA = *(*float64)(unsafe.Add(a, uint32(bc+cz)))
	if base.F64_ne(bA, float64(0)) != 0 {
		goto b3
	}
	if base.F64_eq(bz, float64(0)) != 0 {
		bB = math.Float64frombits(uint64(0x7ff8000000000000))
		goto u
	}
	bB = base.F64_mul(base.F64_mul(bz, base.F64_copysign(float64(1), bA)), math.Float64frombits(uint64(0x7ff0000000000000)))
u:
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cA
	gH = *(*int32)(unsafe.Add(a, _consts[44]))
	aH = cA
	aI = gH
	bf = be
	bC = bB
	goto bU
b3:
	bB = base.F64_div(bz, bA)
	goto u
bV:
	m.StepsLeft = b - 1
	gJ = Fn4461(m, aH, aI, 4, 20)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		cD = aH
		cE = aI
		cF = 0
		goto t
	}
	z = gJ
	goto bW
bX:
	*(*float64)(unsafe.Add(a, uint32(z+12))) = bC
	bg = base.B2i32(z == 0)
	goto bY
bZ:
	if bg != 0 {
		goto j
	}
	if z&3 != 0 {
		goto j
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if gN&8 != 0 {
		goto j
	}
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn8430(m, z)
	a = m.M
	b = m.StepsLeft
	cC = 1
	gP = m.G1
	if gP == cC {
		cD = bg
		cE = z
		cF = cC
		goto t
	}
	goto j
b2:
	m.G0 = bf + 16
	cG = z
	goto s
ap:
	cH = 0
	g2 = m.G1
	if g2 == 2 {
		goto b4
	}
	e = bh
	cI = cH
	I = float64(0)
b5:
	g9 = m.G1
	if g9 == 2 {
		goto b6
	}
	U = cH
b7:
	hg = m.G1
	if hg != 0 {
		goto b8
	}
	bj = base.B2i32(e == 0)
b9:
	hh = m.G1
	if hh == 0 {
		goto ca
	}
	bk = bj
cb:
	hj = m.G1
	cL = 0
	if base.B2i32(hj == cL)|base.B2i32(U == cL) != 0 {
		goto cc
	}
cd:
	hl = m.G1
	if hl == 0 {
		goto ce
	}
	cM = bk
cf:
	hm = m.G1
	if hm == 0 {
		goto cg
	}
	V = cM
ch:
	ho = m.G1
	if ho == 0 {
		goto ci
	}
cj:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(U == 1) != 0 {
		goto ck
	}
	bD = I
cl:
	hr = m.G1
	if hr == 0 {
		goto cm
	}
	bE = bD
cn:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(U == 2) != 0 {
		goto co
	}
	bF = bE
cp:
	hu = m.G1
	if hu == 0 {
		goto cq
	}
	bG = bF
cr:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(U == 3) != 0 {
		goto cs
	}
ct:
	hx = m.G1
	if hx == 0 {
		goto cu
	}
	cW = bG
cv:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(U == 4) != 0 {
		goto cw
	}
	cP = e
cx:
	hB = m.G1
	if hB == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hL = m.G1
	if hL == 1 {
		i = bh
		j = aF
		k = v
		l = w
		o = r
		p = f
		n = 11
		goto a
	}
	cX = Y
	goto aq
b4:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 16
	g6 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	g8 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ib = *(*float64)(unsafe.Add(a, uint32(bi)+8))
	e = g7
	cI = g8
	I = ib
	goto b5
f:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = ag
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = e
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = af
	*(*float64)(unsafe.Add(a, uint32(bl)+8)) = aj
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 16
	Y = float64(0)
	goto d
b6:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	U = hf
	goto b7
b8:
	bj = cI
	goto b9
ca:
	if bj == 0 {
		goto cz
	}
cA:
	cJ = 0
	cK = base.B2i32(e&1 == cJ)
	if cK == cJ {
		goto cB
	}
	bk = cK
	goto cb
cz:
	hi = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		cM = hi
		goto cf
	}
	goto cA
cB:
	Y = base.F64_convert_i32_s(e >> 1)
	goto d
cc:
	m.StepsLeft = b - 1
	Fn4035(m, e, 16798879)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		af = bk
		aj = I
		ag = 0
		goto f
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	hn = *(*int32)(unsafe.Add(a, uint32(e)))
	V = hn&31 - 4
	goto ch
ci:
	switch V {
	case 0:
		goto cC
	case 1:
		bG = I
		goto cr
	default:
		cW = I
		goto cv
	case 6:
	case 11:
		bE = I
		goto cn
	}
	goto cj
cC:
	ic = *(*float64)(unsafe.Add(a, uint32(e+12)))
	Y = ic
	goto d
ck:
	m.StepsLeft = b - 1
	id = Fn3299(m, e)
	a = m.M
	b = m.StepsLeft
	cN = 1
	hq = m.G1
	if hq == cN {
		af = V
		aj = I
		ag = cN
		goto f
	}
	bD = id
	goto cl
cm:
	Y = bD
	goto d
co:
	m.StepsLeft = b - 1
	ie = Fn6114(m, e)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		af = V
		aj = bE
		ag = 2
		goto f
	}
	bF = ie
	goto cp
cq:
	Y = bF
	goto d
cs:
	m.StepsLeft = b - 1
	Fn4035(m, e, 16798879)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		af = V
		aj = bG
		ag = 3
		goto f
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	cO = 4
	m.StepsLeft = b - 1
	hz = Fn6093(m, e, cO, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		af = V
		aj = cW
		ag = cO
		goto f
	}
	cP = hz
	goto cx
cy:
	ig = *(*float64)(unsafe.Add(a, uint32(cP+12)))
	Y = ig
	goto d
ar:
	m.G0 = Z + 16
	m.StepsLeft = b
	return J
}
func Fn3442(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ct, cu, cv, cw, cx, j, cy, cz, cA, cB, cC, cD, cE, cF, e int32
	var be, aF, U, V, bf, aG, aH, cG, cH, cI, cJ, cK, cL, cM, k, cN int32
	var bg, bh, aI, n, cO, bi, z, cP, cQ, cR, cS, cT, G, cU, cV, cW int32
	var cX, cY, bj, bk, bl, aJ, W, cZ, c0, c1, c2, c3, c4, c5, X, c6 int32
	var c7, bm, c8, c9, H, Y, Z, da, bn, db, bo, dc, dd, aK, de, aa int32
	var df, bp, ab, dg, dh, bq, di, I, dj, br, bs, aL, aM, dk, dl, dm int32
	var bt, dn, bu, do, aN, aO, aP, aQ, dp, dq, dr, ds, dt, du, J, dv int32
	var dw, dx, bv, dy, f, dz, bw, o, ac, p, dA, dB, ad, bx, aR, aS int32
	var dC, by, dD, dE, dF, dG, dH, bz, dI, dJ, ae, bA, dK, dL, dM, dN int32
	var dO, dP, dQ, aT, dR, dS, K, dT, bB, dU, bC, dV, dW, aU, dX, aV int32
	var dY, dZ, bD, d0, bE, d1, bF, bG, d2, d3, d4, d5, d6, d7, bH, d8 int32
	var d9, ea, bI, bJ, eb, bK, L, N, d, ec, aW, ed, ee, bL, c, bM int32
	var aX, af, O, ef, eg, aY, eh, aZ, bN, bO, a0, A, ei, a1, ej, ek int32
	var el, em, en, bP, eo, ep, bQ, bR, eq, er, es, et, eu, ev, ew, bS int32
	var ex, ey, bT, ez, ag, ah, eA, eB, bU, ai, eC, bV, eD, eE, bW, a2 int32
	var eF, eG, eH, eI, eJ, eK, eL, bX, eM, eN, eO, bY, eP, g, eQ, eR int32
	var eS, eT, bZ, B, aj, eU, ak, eV, eW, al, P, Q, eX, eY, eZ, am int32
	var e0, b0, e1, b1, b2, C, an, ao, ap, e2, b3, b4, b5, b6, aq, D int32
	var q, ar, e3, e4, as, e5, b7, e6, e7, b8, at, a3, e8, e9, fa, b9 int32
	var ca, a4, fb, fc, a5, fd, a6, cb, cc, a7, E, fe, a8, ff, fg, fh int32
	var fi, fj, cd, fk, fl, ce, cf, fm, fn, fo, fp, fq, fr, fs, cg, ft int32
	var fu, ch, fv, au, av, fw, fx, ci, aw, fy, cj, fz, fA, ck, a9, fB int32
	var fC, fD, fE, fF, fG, fH, cl, fI, fJ, fK, cm, fL, h, fM, fN, fO int32
	var fP, cn, F, ax, fQ, ay, fR, fS, az, R, S, fT, fU, fV, aA, fW int32
	var co, fX, cp, cq, T, aB, aC, aD, cr, fY, cs, ba, bb, bc, bd, fZ int32
	var aE, f0, f1, r, s, t, u, v, w, x, y, f2, f3, f4, f5, f6 int32
	var f7, l, f8, f9, ga int32
	i = 0
	ct = m.G1
	if ct == 2 {
		goto r
	}
	e = l0
	be = i
	aF = i
	U = i
	V = i
	bf = i
	aG = i
	aH = i
s:
	cG = m.G1
	if cG == 2 {
		goto t
	}
	k = i
u:
	cN = m.G1
	if cN == 0 {
		goto v
	}
	aI = be
	n = bf
w:
	cO = m.G1
	bi = 0
	if base.B2i32(cO == bi)|base.B2i32(k == bi) != 0 {
		goto x
	}
	f = aH
y:
	dz = m.G1
	if dz == 0 {
		goto z
	}
	o = aI
	ac = aF
	p = aG
A:
	dA = m.G1
	if dA == 0 {
		goto B
	}
	aR = o
	aS = ac
C:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(k == 1) != 0 {
		goto D
	}
	bK = p
E:
	L = aR
	N = aS
	d = bK
b:
	ec = m.G1
	if ec != 0 {
		goto F
	}
	aW = base.B2i32(e == 0)
G:
	ed = m.G1
	if ed == 0 {
		goto H
	}
	bL = aW
I:
	c = e
	bM = bL
	aX = N
	af = U
	O = V
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = m.G1
	if ef == 0 {
		goto K
	}
	aY = bM
L:
	eh = m.G1
	if eh == 0 {
		goto M
	}
	a0 = aY
	A = aX
N:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(k == 2) != 0 {
		goto O
	}
	g = af
P:
	eQ = m.G1
	if eQ == 0 {
		goto Q
	}
	B = a0
	aj = O
R:
	eU = m.G1
	if eU == 0 {
		goto S
	}
	al = A
	P = g
	Q = aj
T:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(k == 3) != 0 {
		goto U
	}
	am = al
V:
	e0 = m.G1
	if e0 == 0 {
		goto W
	}
	b1 = B
	b2 = am
X:
	C = b1
	an = b2
	ao = P
	ap = Q
d:
	e2 = m.G1
	if e2 != 0 {
		goto Y
	}
	b3 = c + 16
	if C != 0 {
		goto Z
	}
	b4 = b3
aa:
	b5 = b3
	b6 = b4
ab:
	aq = b5
	D = ao
	q = ap
	ar = b6
g:
	e3 = m.G1
	if e3 == 0 {
		goto ac
	}
	as = ar
ad:
	e5 = m.G1
	if e5 == 0 {
		goto ae
	}
	at = as
	a3 = aq
af:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(k == 4) != 0 {
		goto ag
	}
	b9 = at
ah:
	ca = b9
	a4 = a3
ai:
	fb = m.G1
	if fb == 0 {
		goto aj
	}
	a5 = ca
ak:
	fd = m.G1
	if fd == 0 {
		goto al
	}
	a7 = a5
	E = a4
am:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(k == 5) != 0 {
		goto an
	}
	h = D
ao:
	fM = m.G1
	if fM == 0 {
		goto ap
	}
	F = a7
	ax = q
aq:
	fQ = m.G1
	if fQ == 0 {
		goto ar
	}
	az = E
	R = h
	S = ax
as:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(k == 6) != 0 {
		goto at
	}
	aA = az
au:
	fW = m.G1
	if fW == 0 {
		goto av
	}
	cp = F
	cq = aA
aw:
	T = cp
	aB = cq
	aC = R
	aD = S
e:
	if T != 0 {
		goto ax
	}
	cr = c + 16
ay:
	fY = m.G1
	if fY != 0 {
		goto az
	}
	cs = cr
aA:
	ba = aB
	bb = aC
	bc = aD
	bd = cs
h:
	fZ = m.G1
	if fZ == 0 {
		goto aB
	}
c:
	f1 = m.G1
	if f1 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 32
	cx = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	cz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e = cy
	be = cE
	aF = cz
	U = cF
	V = cA
	bf = cB
	aG = cC
	aH = cD
	goto s
a:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = y
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = x
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 32
	m.StepsLeft = b
	return 0
t:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	k = cM
	goto u
v:
	bg = m.G0
	bh = bg - 16
	m.G0 = bh
	aI = bg
	n = bh
	goto w
x:
	z = 0
	cP = m.G1
	if cP == 2 {
		goto aD
	}
	bj = z
	bk = z
	bl = z
	aJ = z
	W = z
aE:
	cZ = m.G1
	if cZ == 2 {
		goto aF
	}
	X = z
aG:
	c6 = m.G1
	if c6 == 0 {
		goto aH
	}
	H = bj
	Y = bk
	Z = bl
aI:
	da = m.G1
	if Y != 0 {
		goto aJ
	}
	bn = 1
aK:
	if bn != 0 {
		goto aL
	}
	aa = H
aM:
	df = m.G1
	if df == 0 {
		goto aN
	}
	ab = Y
aO:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(X == 1) != 0 {
		goto aP
	}
	I = aa
aQ:
	dj = m.G1
	if dj == 0 {
		goto aR
	}
	aL = ab
	aM = W
aS:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(X == 2) != 0 {
		goto aT
	}
	bt = aJ
aU:
	dn = m.G1
	if dn == 0 {
		goto aV
	}
aW:
	bu = I
aX:
	do = m.G1
	if do == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dy = m.G1
	if dy == 1 {
		r = e
		s = aI
		t = aF
		u = U
		v = V
		w = aG
		x = aH
		y = 0
		goto a
	}
	f = bv
	goto y
aD:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 20
	cT = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(G)))
	cV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bj = cU
	bk = cV
	bl = cW
	aJ = cY
	W = cX
	goto aE
f:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = aQ
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aN
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aJ
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 20
	bv = 0
	goto i
aF:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	X = c5
	goto aG
aH:
	c7 = m.G0
	bm = c7 - 16
	m.G0 = bm
	c8 = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	c9 = Fn4578(m, 24)
	a = m.M
	b = m.StepsLeft
	H = c8
	Y = base.B2i32(c9 == 0)
	Z = bm
	goto aI
aJ:
	bn = da
	goto aK
aL:
	db = m.G1
	bo = 0
	if base.B2i32(db == bo)|base.B2i32(X == bo) != 0 {
		goto aZ
	}
	aK = H
a0:
	de = m.G1
	if de == 0 {
		bu = aK
		goto aX
	}
	aa = aK
	goto aM
aZ:
	m.StepsLeft = b - 1
	dc = Fn4462(m, H, 8199, 24)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aN = H
		aO = Y
		aP = W
		aQ = 0
		goto f
	}
	aK = dc
	goto a0
aN:
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bp
	ab = bp
	goto aO
aP:
	m.StepsLeft = b - 1
	dh = Fn4461(m, ab, aa, 7, 24)
	a = m.M
	b = m.StepsLeft
	bq = 1
	di = m.G1
	if di == bq {
		aN = aa
		aO = ab
		aP = W
		aQ = bq
		goto f
	}
	I = dh
	goto aQ
aR:
	br = I + 20
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = I + 12
	*(*int64)(unsafe.Add(a, uint32(bs))) = 0
	aL = br
	aM = bs
	goto aS
aT:
	m.StepsLeft = b - 1
	dl = Fn4536(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		aN = I
		aO = aL
		aP = aM
		aQ = 2
		goto f
	}
	bt = dl
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = bt
	goto aW
aY:
	m.G0 = Z + 16
	bv = bu
	goto i
z:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	o = bw
	ac = base.B2i32(bw&31 != 3)
	p = 2
	goto A
B:
	if ac != 0 {
		L = o
		N = ac
		d = p
		goto b
	}
	dB = base.B2i32(e == 0)
	if e == 0 {
		L = o
		N = dB
		d = p
		goto b
	}
	ad = e & 3
	if ad != 0 {
		L = o
		N = ad
		d = p
		goto b
	}
	bx = base.B2i32(o&8192 == 0)
	if o&8192 == 0 {
		L = bx
		N = ad
		d = p
		goto b
	}
	aR = bx
	aS = ad
	goto C
D:
	by = 0
	dD = m.G1
	if dD == 2 {
		goto a1
	}
	ae = e
	bA = by
a2:
	dK = m.G1
	if dK == 2 {
		goto a3
	}
	aT = by
a4:
	dR = m.G1
	if dR == 0 {
		goto a5
	}
	K = bA
a6:
	dT = m.G1
	if K != 0 {
		goto a7
	}
	bB = 1
a8:
	if bB != 0 {
		goto a9
	}
	aV = K
ba:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aT == 1) != 0 {
		goto bb
	}
	bE = ae
bc:
	d1 = m.G1
	if d1 == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bJ = 1
	eb = m.G1
	if eb == bJ {
		r = e
		s = aR
		t = aS
		u = U
		v = V
		w = p
		x = f
		y = bJ
		goto a
	}
	bK = bI
	goto E
a1:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 8
	dH = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(bz)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	ae = dI
	bA = dJ
	goto a2
k:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bG
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ae
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 8
	bI = 0
	goto j
a3:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	aT = dQ
	goto a4
a5:
	dS = *(*int32)(unsafe.Add(a, _consts[45]))
	K = dS
	goto a6
a7:
	bB = dT
	goto a8
a9:
	dU = m.G1
	bC = 0
	if base.B2i32(dU == bC)|base.B2i32(aT == bC) != 0 {
		goto be
	}
	aU = K
bf:
	dX = m.G1
	if dX == 0 {
		goto bg
	}
bh:
	aV = aU
	goto ba
be:
	m.StepsLeft = b - 1
	dV = Fn7938(m, 16912363, 17)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bF = K
		bG = 0
		goto k
	}
	aU = dV
	goto bf
bg:
	*(*int32)(unsafe.Add(a, _consts[45])) = aU
	goto bh
bb:
	m.StepsLeft = b - 1
	dZ = Fn8486(m, ae, aV)
	a = m.M
	b = m.StepsLeft
	bD = 1
	d0 = m.G1
	if d0 == bD {
		bF = aV
		bG = bD
		goto k
	}
	bE = dZ
	goto bc
bd:
	bI = bE
	goto j
F:
	aW = L
	goto G
H:
	if aW != 0 {
		goto c
	}
	ee = base.B2i32(e == d)
	if e == d {
		goto c
	}
	bL = ee
	goto I
K:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aY = base.B2i32(eg&1 == 0)
	goto L
M:
	if aY == 0 {
		goto bi
	}
	bO = aX
bj:
	aq = bO
	D = af
	q = O
	ar = c + 16
	goto g
bk:
	a0 = bN
	A = aZ
	goto N
bi:
	aZ = c + 96
	bN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if bN != 0 {
		goto bk
	}
	bO = aZ
	goto bj
O:
	a1 = 0
	ej = m.G1
	if ej == 2 {
		goto bl
	}
	bQ = a1
	bR = a1
bm:
	eq = m.G1
	if eq == 2 {
		goto bn
	}
	bS = a1
bo:
	ex = m.G1
	if ex == 0 {
		goto bp
	}
	ag = bQ
	ah = bR
bq:
	eA = m.G1
	if eA == 0 {
		goto br
	}
	ai = ag
bs:
	eC = m.G1
	bV = 0
	if base.B2i32(eC == bV)|base.B2i32(bS == bV) != 0 {
		goto bt
	}
	bW = ai
bu:
	a2 = bW
l:
	eF = m.G1
	if eF == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eP = m.G1
	if eP == 1 {
		r = c
		s = a0
		t = A
		u = af
		v = O
		w = d
		x = f
		y = 2
		goto a
	}
	g = bY
	goto P
bl:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 8
	en = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(bP)))
	ep = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	bQ = eo
	bR = ep
	goto bm
bw:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ai
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = ah
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	bY = 0
	goto m
bn:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	bS = ew
	goto bo
bp:
	ey = m.G0
	bT = ey - 16
	m.G0 = bT
	ez = *(*int32)(unsafe.Add(a, _consts[46]))
	ag = ez
	ah = bT
	goto bq
br:
	if ag == 0 {
		goto bx
	}
	eB = *(*int32)(unsafe.Add(a, _consts[47]))
	if eB == 0 {
		a2 = ag
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bU
	ai = bU
	goto bs
bx:
	a2 = 18708096
	goto l
bt:
	m.StepsLeft = b - 1
	eD = Fn8864(m, ai)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto bw
	}
	bW = eD
	goto bu
bv:
	m.G0 = ah + 16
	bY = a2
	goto m
Q:
	if g == 0 {
		goto n
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if eR != 0 {
		goto n
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if eS == 0 {
		aq = A
		D = g
		q = O
		ar = c + 16
		goto g
	}
n:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bZ = 0
	B = bZ
	aj = base.B2i32(eT&1 == bZ)
	goto R
S:
	if aj != 0 {
		C = B
		an = A
		ao = g
		ap = aj
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	eV = base.B2i32(ak == 0)
	if ak == 0 {
		C = B
		an = ak
		ao = g
		ap = eV
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, uint32(g)))
	al = ak
	P = eW
	Q = n + 8
	goto T
U:
	m.StepsLeft = b - 1
	eY = Fn7463(m, al, P, Q)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		r = c
		s = B
		t = al
		u = P
		v = Q
		w = d
		x = f
		y = 3
		goto a
	}
	am = eY
	goto V
W:
	b0 = base.B2i32(am == 0)
	if am == 0 {
		C = B
		an = b0
		ao = P
		ap = Q
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b1 = e1
	b2 = b0
	goto X
Y:
	b5 = an
	b6 = C
	goto ab
Z:
	b4 = C
	goto aa
ac:
	e4 = *(*int32)(unsafe.Add(a, uint32(ar+44)))
	as = base.B2i32(e4 != c)
	goto ad
ae:
	if as != 0 {
		ca = as
		a4 = aq
		goto ai
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	e6 = base.B2i32(b7&31 != 28)
	if b7&31 != 28 {
		goto by
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b8 = e7
bz:
	at = b8
	a3 = e6
	goto af
by:
	b8 = c
	goto bz
ag:
	m.StepsLeft = b - 1
	e9 = Fn3076(m, f, at)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		r = c
		s = at
		t = a3
		u = D
		v = q
		w = d
		x = f
		y = 4
		goto a
	}
	b9 = e9
	goto ah
aj:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a5 = base.B2i32(fc&1 == 0)
	goto ak
al:
	if a5 == 0 {
		goto bA
	}
	cc = a4
bB:
	ba = cc
	bb = D
	bc = q
	bd = c + 16
	goto h
bC:
	a7 = cb
	E = a6
	goto am
bA:
	a6 = c + 96
	cb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if cb != 0 {
		goto bC
	}
	cc = a6
	goto bB
an:
	a8 = 0
	ff = m.G1
	if ff == 2 {
		goto bD
	}
	ce = a8
	cf = a8
bE:
	fm = m.G1
	if fm == 2 {
		goto bF
	}
	cg = a8
bG:
	ft = m.G1
	if ft == 0 {
		goto bH
	}
	au = ce
	av = cf
bI:
	fw = m.G1
	if fw == 0 {
		goto bJ
	}
	aw = au
bK:
	fy = m.G1
	cj = 0
	if base.B2i32(fy == cj)|base.B2i32(cg == cj) != 0 {
		goto bL
	}
	ck = aw
bM:
	a9 = ck
o:
	fB = m.G1
	if fB == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fL = m.G1
	if fL == 1 {
		r = c
		s = a7
		t = E
		u = D
		v = q
		w = d
		x = f
		y = 5
		goto a
	}
	h = cm
	goto ao
bD:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 8
	fj = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(cd)))
	fl = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ce = fk
	cf = fl
	goto bE
bO:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aw
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = av
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 8
	cm = 0
	goto p
bF:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	cg = fs
	goto bG
bH:
	fu = m.G0
	ch = fu - 16
	m.G0 = ch
	fv = *(*int32)(unsafe.Add(a, _consts[46]))
	au = fv
	av = ch
	goto bI
bJ:
	if au == 0 {
		goto bP
	}
	fx = *(*int32)(unsafe.Add(a, _consts[47]))
	if fx == 0 {
		a9 = au
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ci
	aw = ci
	goto bK
bP:
	a9 = 18708096
	goto o
bL:
	m.StepsLeft = b - 1
	fz = Fn8864(m, aw)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bO
	}
	ck = fz
	goto bM
bN:
	m.G0 = av + 16
	cm = a9
	goto p
ap:
	if h == 0 {
		goto q
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if fN != 0 {
		goto q
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if fO == 0 {
		ba = E
		bb = h
		bc = q
		bd = c + 16
		goto h
	}
q:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cn = 0
	F = cn
	ax = base.B2i32(fP&1 == cn)
	goto aq
ar:
	if ax != 0 {
		T = F
		aB = E
		aC = h
		aD = ax
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	fR = base.B2i32(ay == 0)
	if ay == 0 {
		T = F
		aB = ay
		aC = h
		aD = fR
		goto e
	}
	fS = *(*int32)(unsafe.Add(a, uint32(h)))
	az = ay
	R = fS
	S = n + 12
	goto as
at:
	m.StepsLeft = b - 1
	fU = Fn7463(m, az, R, S)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		r = c
		s = F
		t = az
		u = R
		v = S
		w = d
		x = f
		y = 6
		goto a
	}
	aA = fU
	goto au
av:
	co = base.B2i32(aA == 0)
	if aA == 0 {
		T = F
		aB = co
		aC = R
		aD = S
		goto e
	}
	fX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cp = fX
	cq = co
	goto aw
ax:
	cr = T
	goto ay
az:
	cs = c
	goto aA
aB:
	aE = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	if aE == 0 {
		goto c
	}
	f0 = base.B2i32(aE != d)
	if aE != d {
		c = aE
		bM = f0
		aX = ba
		af = bb
		O = bc
		goto J
	}
	goto c
aC:
	m.G0 = n + 16
	m.StepsLeft = b
	return f
}
func Fn3797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = an
	a3 = *(*int32)(unsafe.Add(a, uint32(an+60)))
	z = a3
	A = t
	B = v
	goto c
l:
	m.StepsLeft = c - 1
	Fn4733(m, e, 2053, 10)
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
	a7 = Fn6066(m, z)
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
	S = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bd = Fn4474(m, as, 114992)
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
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))))
	bh = bg&231 | f<<3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = uint8(bh)
	at = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	W = b + 48
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	base.MemoryCopy(m, W, bi, int32(24712))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	m.StepsLeft = c - 1
	j = Fn9849(m, at, 12)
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
	X = *(*int32)(unsafe.Add(a, _consts[49]))
	if X != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, _consts[49])) = j
	*(*int32)(unsafe.Add(a, uint32(j+8))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = j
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 18716608
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	m.G0 = y + 16
	m.StepsLeft = c
	return d
W:
	*(*int32)(unsafe.Add(a, uint32(X+4))) = j
	goto X
u:
	bl = *(*int32)(unsafe.Add(a, _consts[55]))
	I = bl
	goto v
w:
	m.StepsLeft = c - 1
	Fn3992(m, I, 16857399, 0)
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
	bq = *(*int32)(unsafe.Add(a, _consts[56]))
	J = bq
	goto B
C:
	m.StepsLeft = c - 1
	Fn3992(m, J, 16845094, 0)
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
	bv = *(*int32)(unsafe.Add(a, _consts[6]))
	K = bv
	goto H
I:
	m.StepsLeft = c - 1
	Fn3992(m, K, 16889964, 0)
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
	bA = *(*int32)(unsafe.Add(a, _consts[57]))
	L = bA
	goto N
O:
	m.StepsLeft = c - 1
	Fn3992(m, L, 16903469, 0)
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
	Fn4451(m)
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
func Fn3844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	Fn7563(m, c)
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
	if X == 17964976 {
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
	Fn4018(m, E, 17964976)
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
	Fn4466(m, c, e)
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
	ct = Fn7931(m, g)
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
	cz = Fn6095(m, y, 5, 16860609, 3377)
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
	cD = Fn7940(m, ab)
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
	cH = *(*int32)(unsafe.Add(a, _consts[55]))
	aB = cH
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn3992(m, aB, 16860552, H)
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
	df = *(*int32)(unsafe.Add(a, _consts[14]))
	ah = df
	goto a6
a7:
	m.StepsLeft = b - 1
	dh = Fn3062(m, ah, z)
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
	Fn3066(m, u, 0, z, ag, u)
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
	Fn4466(m, c, l)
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
	Fn4466(m, c, A)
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
	Fn4102(m, c)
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
	Fn4019(m, c, 16823512)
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
	dQ = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = dQ
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3992(m, aO, 16823500, 0)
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
func Fn3910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, cR, cS, cT, cU, cV, B, cW, cX, cY, cZ, c0, o, p, d, bz int32
	var aE, c1, c2, c3, c4, c5, c6, c7, c, c8, V, c9, bA, da, db, bB int32
	var aF, bC, dc, dd, bD, C, W, de, bE, df, bF, aG, dg, dh, di, dj int32
	var dk, bG, dl, dm, t, bH, dn, do, dp, dq, dr, ds, dt, aH, du, bI int32
	var X, bJ, dv, Y, dw, bK, dx, dy, aI, dz, D, bL, dA, dB, aJ, dC int32
	var dD, bM, dE, bN, dF, bO, bP, bQ, dG, dH, dI, dJ, dK, dL, bR, dM int32
	var dN, dO, aK, dP, aL, dQ, Z, bS, bT, bU, E, aa, ab, dR, aM, dS int32
	var dT, dU, dV, dW, ac, dX, dY, dZ, d0, q, ad, bV, aN, d1, d2, d3 int32
	var d4, d5, d6, d7, aO, d8, d9, ae, ea, bW, eb, ec, n, ed, aP, ee int32
	var ef, bX, eg, eh, bY, ei, bZ, b0, b1, ej, ek, el, em, en, eo, af int32
	var ep, eq, er, aQ, b2, es, aR, et, F, b3, aS, b4, eu, b5, b6, b7 int32
	var b8, aT, aU, aV, aW, ev, u, ew, ex, ey, ez, eA, G, eB, eC, eD int32
	var eE, eF, b9, ca, cb, aX, ag, eG, eH, eI, eJ, eK, eL, eM, ah, eN int32
	var eO, cc, eP, eQ, H, ai, aj, eR, cd, eS, ce, eT, eU, aY, eV, ak int32
	var eW, cf, al, eX, eY, cg, eZ, I, e0, ch, ci, aZ, a0, e1, e2, e3 int32
	var cj, e4, ck, e5, a1, a2, a3, a4, e6, e7, e8, e9, fa, fb, J, fc int32
	var fd, fe, cl, ff, cm, cn, j, v, l, fg, co, fh, a5, fi, cp, am int32
	var an, K, fj, cq, fk, fl, fm, fn, cr, ao, fo, fp, cs, ct, a6, r int32
	var w, fq, ap, a7, a8, fr, fs, ft, cu, fu, cv, fv, aq, ar, fw, x int32
	var fx, fy, fz, fA, fB, y, fC, fD, fE, fF, fG, fH, k, cw, cx, as int32
	var a9, at, fI, fJ, fK, fL, fM, fN, fO, ba, fP, bb, fQ, cy, cz, au int32
	var bc, fR, bd, be, bf, cA, fS, L, av, aw, ax, ay, fT, cB, fU, fV int32
	var bg, fW, bh, bi, bj, bk, bl, fX, fY, cC, fZ, cD, az, f0, cE, cF int32
	var cG, cH, cI, cJ, f1, f2, f3, f4, f5, f6, z, f7, f8, f9, cK, ga int32
	var s, gb, aA, gc, bm, bn, gd, ge, bo, gf, aB, bp, bq, br, gg, gh int32
	var gi, bs, N, O, A, gj, gk, gl, aC, gm, gn, gp, aD, gq, gr, gs int32
	var gt, gu, gv, gw, gx, bt, gy, gz, gA, gB, gC, gD, gE, gF, cL, gG int32
	var gH, gI, gJ, gK, gL, gM, cM, gN, gO, gP, gQ, gR, gS, gT, P, Q int32
	var R, S, gU, gV, gW, bu, bv, bw, bx, gX, gY, gZ, cN, cO, cP, cQ int32
	var g0, g1, by, g2, g3, g4, e, f, g, h, i, g5, g6, g7, g8, g9 int32
	var ha, T, hb, hc, hd int32
	U = 0
	cR = m.G1
	if cR == 2 {
		goto o
	}
	o = l0
	p = l1
	d = l2
	bz = U
	aE = U
p:
	c1 = m.G1
	if c1 == 2 {
		goto q
	}
	c = U
r:
	c8 = m.G1
	if c8 != 0 {
		goto s
	}
	V = base.B2i32(o <= 0)
t:
	c9 = m.G1
	if c9 == 0 {
		goto u
	}
	bD = U
	C = V
	W = aE
v:
	de = m.G1
	bE = 0
	if bD&base.B2i32(de == bE) == bE {
		goto w
	}
	E = o
	aa = C
	ab = W
x:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(c == 1) != 0 {
		goto y
	}
	aR = p
z:
	et = m.G1
	if et == 0 {
		cn = E
		j = aR
		v = aa
		l = ab
		goto A
	}
	F = E
	b3 = aR
	aS = aa
	b4 = ab
B:
	eu = m.G1
	if eu == 0 {
		goto C
	}
	b7 = b3
	b8 = b4
D:
	aT = F
	aU = b7
	aV = aS
	aW = b8
E:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(c == 2) != 0 {
		goto F
	}
	cm = aU
G:
	cn = aT
	j = cm
	v = aV
	l = aW
A:
	fg = m.G1
	if fg == 0 {
		goto H
	}
	an = cn
	K = v
I:
	fj = m.G1
	if K != 0 {
		goto J
	}
	cq = 1
K:
	if cq != 0 {
		goto L
	}
	ao = an
M:
	fo = m.G1
	if fo == 0 {
		goto N
	}
	a6 = ao
	r = K
	w = l
O:
	fq = m.G1
	if fq == 0 {
		goto P
	}
	a8 = a6
Q:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(c == 4) != 0 {
		goto R
	}
S:
	ft = m.G1
	if ft == 0 {
		goto T
	}
	cu = a8
U:
	fu = m.G1
	if fu == 0 {
		goto V
	}
	ar = cu
W:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(c == 5) != 0 {
		goto X
	}
	s = w
Y:
	gb = m.G1
	if gb == 0 {
		goto Z
	}
	aA = ar
aa:
	gc = m.G1
	if gc == 0 {
		goto ab
	}
	bn = aA
ac:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(c == 6) != 0 {
		goto ad
	}
ae:
	bo = bn
h:
	gf = m.G1
	if gf == 0 {
		goto af
	}
	aB = bo
	bp = j
	bq = r
	br = s
ag:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(c == 7) != 0 {
		goto ah
	}
ai:
	gi = m.G1
	if gi == 0 {
		goto aj
	}
	bs = aB
	N = bp
	O = bq
	A = br
ak:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(c == 8) != 0 {
		goto al
	}
	aC = bs
am:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(c == 9) != 0 {
		goto an
	}
	aD = aC
ao:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(c == 10) != 0 {
		goto ap
	}
aq:
	gT = m.G1
	if gT == 0 {
		goto ar
	}
	P = aD
	Q = N
	R = O
	S = A
b:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(c == 11) != 0 {
		goto as
	}
at:
	gW = m.G1
	if gW == 0 {
		goto au
	}
	bu = P
	bv = Q
	bw = R
	bx = S
av:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(c == 12) != 0 {
		goto aw
	}
ax:
	gZ = m.G1
	if gZ == 0 {
		goto ay
	}
	cN = bu
	cO = bv
	cP = bw
	cQ = bx
az:
	g0 = m.G1
	if g0 == 0 {
		goto aA
	}
	by = cN
aB:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(c == 13) != 0 {
		goto aC
	}
aD:
	g4 = m.G1
	if g4 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	cX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	o = cW
	p = cX
	d = cY
	bz = c0
	aE = cZ
	goto p
a:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = i
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(T))) = e
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = g
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 20
	m.StepsLeft = b
	return 0
q:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c = c7
	goto r
s:
	V = bz
	goto t
u:
	if V != 0 {
		F = o
		b3 = p
		aS = V
		b4 = aE
		goto B
	}
	bA = 2
	da = *(*int32)(unsafe.Add(a, uint32(o<<(uint(bA)%32)+p-4)))
	db = m.G0
	bB = 16
	aF = db - bB
	m.G0 = aF
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bC
	dc = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	m.StepsLeft = b - 1
	dd = Fn8586(m, dc)
	a = m.M
	b = m.StepsLeft
	m.G0 = aF + bB
	bD = base.B2i32(dd == 0)
	C = da
	W = bA
	goto v
w:
	df = m.G1
	bF = 0
	if base.B2i32(df == bF)|base.B2i32(c == bF) != 0 {
		goto aF
	}
	aL = W
aG:
	dQ = m.G1
	if dQ == 0 {
		goto aH
	}
	bT = o
	bU = C
aI:
	E = bT
	aa = bU
	ab = aL
	goto x
aF:
	aG = 0
	dg = m.G1
	if dg == 2 {
		goto aJ
	}
	t = C
	bH = aG
aK:
	dn = m.G1
	if dn == 2 {
		goto aL
	}
	aH = aG
aM:
	du = m.G1
	if du == 0 {
		goto aN
	}
	X = bH
	bJ = aG
aO:
	dv = m.G1
	if dv == 0 {
		goto aP
	}
	Y = X
aQ:
	dw = m.G1
	bK = 0
	if base.B2i32(dw == bK)|base.B2i32(aH == bK) != 0 {
		goto aR
	}
	aI = t
aS:
	dz = m.G1
	if dz == 0 {
		goto aT
	}
	D = aI
	bL = Y
aU:
	dA = m.G1
	if dA == 0 {
		goto aV
	}
	aJ = bL
aW:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(aH == 1) != 0 {
		goto aX
	}
	bN = D
aY:
	dF = m.G1
	if dF == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dP = m.G1
	if dP == 1 {
		e = o
		f = p
		g = C
		h = W
		i = 0
		goto a
	}
	aL = aK
	goto aG
aJ:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(bG)))
	dm = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	t = dl
	bH = dm
	goto aK
i:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bQ
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bO
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bP
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	aK = 0
	goto c
aL:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aH = dt
	goto aM
aN:
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	X = bI
	bJ = bI & 32768
	goto aO
aP:
	if bJ != 0 {
		D = t
		bL = X
		goto aU
	}
	Y = int32(uint32(X)>>16) & 15
	goto aQ
aR:
	m.StepsLeft = b - 1
	dx = Fn4744(m, t, Y)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		bO = t
		bP = Y
		bQ = 0
		goto i
	}
	aI = dx
	goto aS
aT:
	aK = aI
	goto c
aV:
	dB = *(*int32)(unsafe.Add(a, uint32(D+28)))
	aJ = dB
	goto aW
aX:
	m.StepsLeft = b - 1
	dD = Fn4744(m, D, aJ)
	a = m.M
	b = m.StepsLeft
	bM = 1
	dE = m.G1
	if dE == bM {
		bO = D
		bP = aJ
		bQ = bM
		goto i
	}
	bN = dD
	goto aY
aZ:
	aK = bN
	goto c
aH:
	Z = o - 1
	bS = base.B2i32(Z == 0)
	if Z == 0 {
		aT = Z
		aU = p
		aV = bS
		aW = aL
		goto E
	}
	bT = Z
	bU = bS
	goto aI
y:
	aM = 0
	dS = m.G1
	if dS == 2 {
		goto a0
	}
	q = E
	ad = p
	bV = aM
	aN = aM
a1:
	d1 = m.G1
	if d1 == 2 {
		goto a2
	}
	aO = aM
a3:
	d8 = m.G1
	if d8 == 0 {
		goto a4
	}
	ae = bV
a5:
	ea = m.G1
	bW = 0
	if base.B2i32(ea == bW)|base.B2i32(aO == bW) != 0 {
		goto a6
	}
	n = ae
a7:
	ed = m.G1
	if ed != 0 {
		goto a8
	}
	aP = base.B2i32(q <= 0)
a9:
	ee = m.G1
	if ee == 0 {
		goto ba
	}
bb:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(aO == 1) != 0 {
		goto bc
	}
bd:
	eh = m.G1
	if eh == 0 {
		goto be
	}
d:
	ei = m.G1
	if ei == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b2 = 1
	es = m.G1
	if es == b2 {
		e = E
		f = p
		g = aa
		h = ab
		i = b2
		goto a
	}
	aR = aQ
	goto z
a0:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 16
	dW = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	dY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	q = dX
	ad = d0
	bV = dY
	aN = dZ
	goto a1
j:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = b1
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(af))) = q
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = b0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 16
	aQ = 0
	goto e
a2:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	aO = d7
	goto a3
a4:
	d9 = *(*int32)(unsafe.Add(a, _consts[14]))
	ae = d9
	goto a5
a6:
	m.StepsLeft = b - 1
	eb = Fn3062(m, ae, q)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		bZ = ae
		b0 = aN
		b1 = 0
		goto j
	}
	n = eb
	goto a7
a8:
	aP = aN
	goto a9
ba:
	if aP != 0 {
		goto d
	}
	if ad == 0 {
		goto d
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn3066(m, n, 0, q, ad, n)
	a = m.M
	b = m.StepsLeft
	bX = 1
	eg = m.G1
	if eg == bX {
		bZ = n
		b0 = aP
		b1 = bX
		goto j
	}
	goto bd
be:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if bY&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(n+12))) = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bY&-4161537 | q<<15
	aQ = n
	goto e
bf:
	aQ = n
	goto e
C:
	b5 = 2
	b6 = base.B2i32(F < 0)
	if F < 0 {
		aB = F
		bp = b6
		bq = aS
		br = b5
		goto ag
	}
	b7 = b6
	b8 = b5
	goto D
F:
	u = 0
	ew = m.G1
	if ew == 2 {
		goto bg
	}
	b9 = u
	ca = u
	cb = u
	aX = u
	ag = u
bh:
	eG = m.G1
	if eG == 2 {
		goto bi
	}
	ah = u
bj:
	eN = m.G1
	if eN == 0 {
		goto bk
	}
	H = b9
	ai = ca
	aj = cb
bl:
	eR = m.G1
	if ai != 0 {
		goto bm
	}
	cd = 1
bn:
	if cd != 0 {
		goto bo
	}
	ak = H
bp:
	eW = m.G1
	if eW == 0 {
		goto bq
	}
	al = ai
br:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(ah == 1) != 0 {
		goto bs
	}
	I = ak
bt:
	e0 = m.G1
	if e0 == 0 {
		goto bu
	}
	aZ = al
	a0 = ag
bv:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(ah == 2) != 0 {
		goto bw
	}
	cj = aX
bx:
	e4 = m.G1
	if e4 == 0 {
		goto by
	}
bz:
	ck = I
bA:
	e5 = m.G1
	if e5 == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ff = m.G1
	if ff == 1 {
		e = aT
		f = aU
		g = aV
		h = aW
		i = 2
		goto a
	}
	cm = cl
	goto G
bg:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 20
	eA = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(G)))
	eC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(G)+16))
	b9 = eB
	ca = eC
	cb = eD
	aX = eF
	ag = eE
	goto bh
f:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = a4
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a1
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aX
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 20
	cl = 0
	goto k
bi:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	ah = eM
	goto bj
bk:
	eO = m.G0
	cc = eO - 16
	m.G0 = cc
	eP = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	eQ = Fn4578(m, 24)
	a = m.M
	b = m.StepsLeft
	H = eP
	ai = base.B2i32(eQ == 0)
	aj = cc
	goto bl
bm:
	cd = eR
	goto bn
bo:
	eS = m.G1
	ce = 0
	if base.B2i32(eS == ce)|base.B2i32(ah == ce) != 0 {
		goto bC
	}
	aY = H
bD:
	eV = m.G1
	if eV == 0 {
		ck = aY
		goto bA
	}
	ak = aY
	goto bp
bC:
	m.StepsLeft = b - 1
	eT = Fn4462(m, H, 8199, 24)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		a1 = H
		a2 = ai
		a3 = ag
		a4 = 0
		goto f
	}
	aY = eT
	goto bD
bq:
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cf
	al = cf
	goto br
bs:
	m.StepsLeft = b - 1
	eY = Fn4461(m, al, ak, 7, 24)
	a = m.M
	b = m.StepsLeft
	cg = 1
	eZ = m.G1
	if eZ == cg {
		a1 = ak
		a2 = al
		a3 = ag
		a4 = cg
		goto f
	}
	I = eY
	goto bt
bu:
	ch = I + 20
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = I + 12
	*(*int64)(unsafe.Add(a, uint32(ci))) = 0
	aZ = ch
	a0 = ci
	goto bv
bw:
	m.StepsLeft = b - 1
	e2 = Fn4536(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		a1 = I
		a2 = aZ
		a3 = a0
		a4 = 2
		goto f
	}
	cj = e2
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cj
	goto bz
bB:
	m.G0 = aj + 16
	cl = ck
	goto k
H:
	if l != 2 {
		goto bE
	}
bF:
	fi = base.B2i32(d == 0)
	if d == 0 {
		P = fi
		Q = j
		R = v
		S = l
		goto b
	}
	cp = d & 3
	if cp != 0 {
		P = cp
		Q = j
		R = v
		S = l
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if am&2048 != 0 {
		P = am
		Q = j
		R = v
		S = l
		goto b
	}
	an = am
	K = base.B2i32(am&16415 != 16389)
	goto I
bE:
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if co&32768 == 0 {
		goto bG
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l+28)))
	a5 = fh
bH:
	if a5 != 0 {
		bs = a5
		N = j
		O = v
		A = l
		goto ak
	}
	goto bF
bG:
	a5 = int32(uint32(co)>>16) & 15
	goto bH
J:
	cq = fj
	goto K
L:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(c == 3) != 0 {
		goto bI
	}
bJ:
	fm = m.G1
	if fm != 0 {
		goto bK
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	cr = fn
bL:
	ao = cr
	goto M
bI:
	m.StepsLeft = b - 1
	Fn7563(m, d)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		e = an
		f = j
		g = K
		h = l
		i = 3
		goto a
	}
	goto bJ
bK:
	cr = an
	goto bL
N:
	fp = base.B2i32(ao&31 != 12)
	if ao&31 != 12 {
		bu = fp
		bv = j
		bw = K
		bx = l
		goto av
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ct = cs & -2
	a6 = ct
	r = ct
	w = cs
	goto O
P:
	ap = a6
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 17965780 {
		cu = ap
		goto U
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if a7 != 0 {
		ap = a7
		goto bM
	}
	a8 = a7
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4018(m, r, 17965780)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		e = a8
		f = j
		g = r
		h = w
		i = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cv = d + 20
	if w&1 == 0 {
		goto bN
	}
	aq = cv
bO:
	if aq == 0 {
		cN = aq
		cO = j
		cP = r
		cQ = w
		goto az
	}
	ar = aq
	goto W
bN:
	fv = *(*int32)(unsafe.Add(a, uint32(cv)))
	aq = fv
	goto bO
X:
	x = 0
	fx = m.G1
	if fx == 2 {
		goto bP
	}
	k = j
	cw = x
	cx = x
	as = x
	a9 = x
	at = x
bQ:
	fI = m.G1
	if fI == 2 {
		goto bR
	}
	ba = x
bS:
	fP = m.G1
	if fP != 0 {
		goto bT
	}
	bb = base.B2i32(k == 0)
bU:
	fQ = m.G1
	if fQ == 0 {
		goto bV
	}
	au = bb
	bc = cx
bW:
	fR = m.G1
	if fR == 0 {
		goto bX
	}
	L = au
	av = bc
	aw = as
	ax = a9
	ay = at
bY:
	fT = m.G1
	cB = 0
	if base.B2i32(fT == cB)|base.B2i32(ba == cB) != 0 {
		goto bZ
	}
	bg = av
b0:
	fW = m.G1
	if fW == 0 {
		goto b1
	}
b2:
	bh = L
	bi = bg
	bj = aw
	bk = ax
	bl = ay
l:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(ba == 1) != 0 {
		goto b3
	}
	cD = k
b4:
	az = cD
g:
	f0 = m.G1
	if f0 == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ga = m.G1
	if ga == 1 {
		e = ar
		f = j
		g = r
		h = w
		i = 5
		goto a
	}
	s = cK
	goto Y
bP:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 24
	fB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(y)))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	k = fC
	cw = fD
	cx = fH
	as = fE
	a9 = fF
	at = fG
	goto bQ
n:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = cJ
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = cH
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = cI
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 24
	cK = 0
	goto m
bR:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	ba = fO
	goto bS
bT:
	bb = cw
	goto bU
bV:
	if bb != 0 {
		az = k
		goto g
	}
	if k&3 != 0 {
		az = k
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	cz = cy & 2048
	if cz != 0 {
		az = k
		goto g
	}
	au = cy & 16789504
	bc = cz
	goto bW
bX:
	if au != 0 {
		bh = au
		bi = bc
		bj = as
		bk = a9
		bl = at
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k+12)))
	be = k + 16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf <= bd {
		bh = bd
		bi = bf
		bj = as
		bk = be
		bl = at
		goto l
	}
	cA = k + 20
	fS = *(*int32)(unsafe.Add(a, uint32(cA)))
	L = bd
	av = bf
	aw = fS
	ax = be
	ay = cA
	goto bY
bZ:
	m.StepsLeft = b - 1
	fU = Fn4612(m, aw, L, 4, av)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		cE = L
		cF = av
		cG = aw
		cH = ax
		cI = ay
		cJ = 0
		goto n
	}
	bg = fU
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(ax))) = L
	*(*int32)(unsafe.Add(a, uint32(ay))) = bg
	goto b2
b3:
	m.StepsLeft = b - 1
	fY = Fn6076(m, k)
	a = m.M
	b = m.StepsLeft
	cC = 1
	fZ = m.G1
	if fZ == cC {
		cE = bh
		cF = bi
		cG = bj
		cH = bk
		cI = bl
		cJ = cC
		goto n
	}
	cD = fY
	goto b4
b5:
	cK = az
	goto m
Z:
	*(*int32)(unsafe.Add(a, uint32(ar))) = s
	aA = base.B2i32(s == 0)
	goto aa
ab:
	if aA != 0 {
		bo = aA
		goto h
	}
	bm = s & 3
	if bm != 0 {
		bo = bm
		goto h
	}
	bn = bm
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4466(m, d, s)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		e = bn
		f = j
		g = r
		h = s
		i = 6
		goto a
	}
	goto ae
af:
	m.StepsLeft = b
	return d
ah:
	m.StepsLeft = b - 1
	Fn8600(m, aB, 0, -1)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		e = aB
		f = bp
		g = bq
		h = br
		i = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	gk = Fn4784(m, A)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		e = bs
		f = N
		g = O
		h = A
		i = 8
		goto a
	}
	aC = gk
	goto am
an:
	m.StepsLeft = b - 1
	gn = Fn3475(m, 16837002, aC)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		e = aC
		f = N
		g = O
		h = A
		i = 9
		goto a
	}
	aD = gn
	goto ao
ap:
	gr = m.G1
	if gr == 2 {
		goto b6
	}
	bt = aD
b7:
	gy = m.G1
	gz = m.G1
	if gz == 2 {
		goto b8
	}
	cL = 0
b9:
	if base.B2i32(gy == 0)|base.B2i32(cL == 0) != 0 {
		goto ca
	}
cb:
	gH = m.G1
	if gH == 0 {
		goto cc
	}
cd:
	gS = m.G1
	if gS == 1 {
		e = aD
		f = N
		g = O
		h = A
		i = 10
		goto a
	}
	goto aq
b6:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	bt = gx
	goto b7
ce:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	cM = 4
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + cM
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = bt
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + cM
	goto cd
b8:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	cL = gF
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn4133(m, bt, 6, 10)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto ce
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	Fn4102(m, d)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		e = P
		f = Q
		g = R
		h = S
		i = 11
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn4019(m, d, 16797160)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		e = bu
		f = bv
		g = bw
		h = bx
		i = 12
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	g1 = *(*int32)(unsafe.Add(a, _consts[2]))
	by = g1
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3992(m, by, 16797148, 0)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		e = by
		f = cO
		g = cP
		h = cQ
		i = 13
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, b4, b5, b6, b7, b8, r, b9, ca, cb, cc, cd, ce, cf, v, w int32
	var s, ar, x, y, as, cg, ch, ci, cj, ck, cl, cm, z, cn, a3, A int32
	var co, cp, cq, cr, cs, a4, ct, cu, a5, a6, cv, cw, cx, cy, cz, cA int32
	var cB, a7, cC, cD, at, Y, cE, cF, a8, a9, ba, Z, au, bb, bc, cG int32
	var av, bd, cH, be, aw, ax, cI, bf, bg, cJ, cK, aa, cL, cM, cN, cO int32
	var cP, cQ, cR, bh, cS, cT, cU, bi, cV, B, cW, I, cX, cY, bj, ab int32
	var ay, cZ, bk, bl, bm, bn, h, bo, i, C, c0, bp, bq, c1, c, J int32
	var j, D, c2, br, d, bs, k, c3, f, bt, bu, bv, bw, E, F, t int32
	var G, bx, c4, ac, az, aA, aB, aC, c5, c6, by, c7, bz, K, l, n int32
	var g, o, e, c8, aD, aE, bA, ad, c9, bB, aF, da, db, dc, bC, ae int32
	var af, ag, L, ah, ai, aj, dd, de, df, dg, dh, di, bD, dj, dk, aG int32
	var N, dl, dm, dn, do, dp, dq, dr, ak, ds, bE, dt, bF, aH, du, dv int32
	var dw, dx, dy, bG, dz, dA, al, bH, dB, dC, dD, dE, dF, dG, dH, bI int32
	var dI, dJ, aI, dK, bJ, dL, dM, bK, dN, dO, dP, dQ, dR, dS, dT, bL int32
	var dU, dV, dW, bM, dX, aJ, dY, p, dZ, d0, am, d1, bN, d2, d3, d4 int32
	var d5, d6, bO, d7, d8, an, bP, d9, ea, eb, ec, ed, ee, ef, bQ, eg int32
	var eh, aK, ei, bR, ej, ek, bS, el, em, en, eo, ep, eq, er, bT, es int32
	var et, eu, bU, bV, ev, ao, ew, bW, ex, ey, ez, eA, eB, aL, eC, eD int32
	var eE, O, aM, bX, eF, eG, eH, eI, eJ, eK, eL, aN, eM, eN, H, aO int32
	var aP, eO, bY, eP, eQ, aQ, eR, aR, eS, eT, aS, eU, bZ, eV, eW, eX int32
	var b0, b1, eY, eZ, e0, e1, e2, e3, aT, e4, e5, e6, e7, e8, e9, fa int32
	var aU, aV, aW, fb, fc, fd, fe, ff, fg, b2, fh, fi, fj, aX, fk, aY int32
	var fl, P, ap, aq, aZ, a0, a1, a2, fm, fn, fo, b3, fp, Q, R, S int32
	var T, U, V, W, X, fq, fr, fs, ft, fu, fv, u, fw, fx, fy int32
	q = 0
	b4 = m.G1
	if b4 == 2 {
		goto q
	}
	v = l0
	w = l1
	s = l2
	ar = q
	x = q
	y = q
	as = q
r:
	cg = m.G1
	if cg == 2 {
		goto s
	}
	z = q
t:
	cn = m.G1
	a3 = 0
	if base.B2i32(cn == a3)|base.B2i32(z == a3) != 0 {
		goto u
	}
	B = as
v:
	cW = m.G1
	if cW != 0 {
		goto w
	}
	I = base.B2i32(0 < v)
x:
	cX = m.G1
	if cX == 0 {
		goto y
	}
	ab = v
	ay = I
z:
	cZ = m.G1
	if cZ == 0 {
		goto A
	}
	bk = y
B:
	bl = ab
	bm = w
	bn = s
	h = ay
	bo = x
	i = bk
	C = B
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto D
	}
	c = bl
	J = bm
	j = bn
	D = bo
E:
	c2 = m.G1
	if c2 == 0 {
		goto F
	}
	ac = c
	az = J
	aA = j
	aB = D
	aC = i
G:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(z == 1) != 0 {
		goto H
	}
	bz = h
I:
	K = ac
	l = az
	n = aA
	g = bz
	o = aB
	e = aC
c:
	c8 = m.G1
	if c8 == 0 {
		goto J
	}
	bA = K
	ad = C
K:
	c9 = m.G1
	if c9 == 0 {
		goto L
	}
	aF = bA
M:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(z == 2) != 0 {
		goto N
	}
	bC = g
O:
	ae = aF
	af = l
	ag = n
	L = bC
	ah = o
	ai = e
	aj = ad
h:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(z == 3) != 0 {
		goto P
	}
	aY = ae
Q:
	fl = m.G1
	if fl == 0 {
		goto R
	}
	P = aY
	ap = af
	aq = ag
	aZ = L
	a0 = ah
	a1 = ai
	a2 = aj
i:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(z == 4) != 0 {
		goto S
	}
	b3 = P
T:
	fp = m.G1
	if fp == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 28
	b8 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(r)+4))
	v = b9
	w = cf
	s = ca
	ar = cb
	x = cc
	y = cd
	as = ce
	goto r
b:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = X
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = W
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 28
	m.StepsLeft = b
	return 0
s:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	z = cm
	goto t
u:
	A = 0
	co = m.G1
	if co == 2 {
		goto V
	}
	a5 = A
	a6 = A
W:
	cv = m.G1
	if cv == 2 {
		goto X
	}
	a7 = A
Y:
	cC = m.G1
	if cC == 0 {
		goto Z
	}
	ba = A
	Z = a5
	au = a6
	bb = A
	bc = A
aa:
	cG = m.G1
	if cG == 0 {
		goto ab
	}
	ax = Z
ac:
	cI = m.G1
	bf = 0
	if base.B2i32(cI == bf)|base.B2i32(a7 == bf) != 0 {
		goto ad
	}
ae:
	cK = m.G1
	if cK == 0 {
		goto af
	}
	aa = ax
e:
	cL = m.G1
	if cL == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cV = m.G1
	if cV == 1 {
		Q = v
		R = w
		S = s
		T = ar
		U = x
		V = y
		W = as
		X = 0
		goto b
	}
	B = bi
	goto v
V:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(a4)))
	cu = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	a5 = cu
	a6 = ct
	goto W
ah:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = bg
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = au
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ax
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	bi = 0
	goto j
X:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	a7 = cB
	goto Y
Z:
	cD = m.G0
	at = cD - 16
	m.G0 = at
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = Y
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	cF = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	a8 = cE + cF<<2
	a9 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	ba = a9
	Z = 0
	au = at
	bb = a8
	bc = base.B2i32(uint32(a8) <= uint32(a9))
	goto aa
ab:
	if bc != 0 {
		aa = Z
		goto e
	}
	av = ba
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(av+16)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cH&128 == 0 {
		goto aj
	}
	be = av + 28
	if uint32(be) < uint32(bb) {
		av = be
		goto ai
	}
	aa = Z
	goto e
aj:
	m.StepsLeft = b - 1
	aw = Fn8606(m, bd)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		aa = aw
		goto e
	}
	ax = aw
	goto ac
ad:
	bg = 0
	m.StepsLeft = b - 1
	Fn4012(m, 16882387, bg)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto ah
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.G0 = au + 16
	bi = aa
	goto j
w:
	I = ar
	goto x
y:
	if I != 0 {
		P = v
		ap = w
		aq = s
		aZ = I
		a0 = x
		a1 = y
		a2 = B
		goto i
	}
	cY = *(*int32)(unsafe.Add(a, _consts[58]))
	if cY != s {
		P = v
		ap = w
		aq = s
		aZ = I
		a0 = x
		a1 = y
		a2 = B
		goto i
	}
	bj = 0
	ab = base.B2i32(B == bj)
	ay = bj
	goto z
A:
	if ab != 0 {
		ae = ab
		af = w
		ag = s
		L = ay
		ah = x
		ai = y
		aj = B
		goto h
	}
	bk = 0
	goto B
D:
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	bq = C + 8
	c1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	c = c1
	J = bp
	j = bq
	D = base.B2i32(bp&2097152 == 0)
	goto E
F:
	if D == 0 {
		goto ak
	}
	bt = J & 524288
	if bt != 0 {
		K = c
		l = bt
		n = j
		g = h
		o = D
		e = i
		goto c
	}
	bu = base.B2i32(c != 2)
	if c != 2 {
		E = c
		F = bu
		t = j
		G = D
		goto a
	}
	K = c
	l = bu
	n = j
	g = h
	o = D
	e = i
	goto c
a:
	if i != 0 {
		goto al
	}
	bx = E
am:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	ac = c4
	az = F
	aA = t
	aB = G
	aC = bx
	goto G
k:
	switch f {
	case 0:
		E = k
		F = f
		t = 18723972
		G = d
		goto a
	default:
	case 2:
		goto an
	case 6:
		goto ao
	}
	bv = f & 1
	if bv != 0 {
		goto ap
	}
	bw = 18725468
aq:
	E = k
	F = bv
	t = bw
	G = d
	goto a
ak:
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	d = c + 4
d:
	bs = J & 524288
	if bs != 0 {
		K = bs
		l = J
		n = j
		g = h
		o = d
		e = i
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	c3 = base.B2i32(k == 2)
	if k == 2 {
		K = k
		l = c3
		n = j
		g = h
		o = d
		e = i
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f == 0 {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	E = k
	F = f
	t = f + 4
	G = d
	goto a
l:
	switch c {
	case 0:
		d = 18723972
		goto d
	default:
	case 2:
		goto ar
	case 6:
		goto as
	}
	if c&1 != 0 {
		goto at
	}
	br = 18725468
au:
	d = br
	goto d
as:
	d = 18723968
	goto d
ar:
	d = 18723964
	goto d
at:
	br = 18723900
	goto au
ao:
	E = k
	F = f
	t = 18723968
	G = d
	goto a
an:
	E = k
	F = f
	t = 18723964
	G = d
	goto a
ap:
	bw = 18723900
	goto aq
al:
	bx = i
	goto am
H:
	m.StepsLeft = b - 1
	c6 = Fn8548(m, ac, h)
	a = m.M
	b = m.StepsLeft
	by = 1
	c7 = m.G1
	if c7 == by {
		Q = ac
		R = az
		S = aA
		T = h
		U = aB
		V = aC
		W = C
		X = by
		goto b
	}
	bz = c6
	goto I
J:
	aD = C + 12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != 0 {
		bl = aD
		bm = l
		bn = n
		h = g
		bo = o
		i = e
		C = aE
		goto C
	}
	bA = aD
	ad = aE
	goto K
L:
	bB = base.B2i32(e == 0)
	if e == 0 {
		ae = bB
		af = l
		ag = n
		L = g
		ah = o
		ai = e
		aj = ad
		goto h
	}
	aF = bB
	goto M
N:
	m.StepsLeft = b - 1
	db = Fn8550(m, e, g)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		Q = aF
		R = l
		S = n
		T = g
		U = o
		V = e
		W = ad
		X = 2
		goto b
	}
	bC = db
	goto O
P:
	de = m.G1
	if de == 2 {
		goto av
	}
	aG = q
	N = L
aw:
	dl = m.G1
	if dl == 2 {
		goto ax
	}
	ak = q
ay:
	ds = m.G1
	if N != 0 {
		goto az
	}
	bE = 1
aA:
	if bE != 0 {
		goto aB
	}
	p = N
aC:
	dZ = m.G1
	if dZ == 0 {
		goto aD
	}
	am = aG
aE:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(ak == 1) != 0 {
		goto aF
	}
	ao = am
aG:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(ak == 2) != 0 {
		goto aH
	}
aI:
	e8 = m.G1
	if e8 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fk = m.G1
	if fk == 1 {
		Q = ae
		R = af
		S = ag
		T = L
		U = ah
		V = ai
		W = aj
		X = 3
		goto b
	}
	aY = aX
	goto Q
av:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 8
	di = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(bD)))
	dk = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	aG = dk
	N = dj
	goto aw
g:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = aW
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aV
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = aU
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 8
	aX = 0
	goto f
ax:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ak = dr
	goto ay
az:
	bE = ds
	goto aA
aB:
	dt = m.G1
	bF = 0
	if base.B2i32(dt == bF)|base.B2i32(ak == bF) != 0 {
		goto aK
	}
	aJ = N
aL:
	dY = m.G1
	if dY == 0 {
		aX = aJ
		goto f
	}
	p = aJ
	goto aC
aK:
	aH = 0
	du = m.G1
	if du == 2 {
		goto aM
	}
	al = aH
	bH = aH
aN:
	dB = m.G1
	if dB == 2 {
		goto aO
	}
	bI = aH
aP:
	dI = m.G1
	if dI == 0 {
		goto aQ
	}
	aI = bH
aR:
	dK = m.G1
	bJ = 0
	if base.B2i32(dK == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aS
	}
	bK = al
aT:
	dN = m.G1
	if dN == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dX = m.G1
	if dX == 1 {
		aU = aG
		aV = N
		aW = 0
		goto g
	}
	aJ = bM
	goto aL
aM:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(bG)))
	dA = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	al = dz
	bH = dA
	goto aN
aV:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = al
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aI
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 8
	bM = 0
	goto m
aO:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bI = dH
	goto aP
aQ:
	dJ = *(*int32)(unsafe.Add(a, _consts[14]))
	aI = dJ
	goto aR
aS:
	m.StepsLeft = b - 1
	dL = Fn3062(m, aI, al)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto aV
	}
	bK = dL
	goto aT
aU:
	bM = bK
	goto m
aD:
	d0 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	am = d0
	goto aE
aF:
	bN = 0
	d2 = m.G1
	if d2 == 2 {
		goto aW
	}
	an = am
	bP = bN
aX:
	d9 = m.G1
	if d9 == 2 {
		goto aY
	}
	bQ = bN
aZ:
	eg = m.G1
	if eg == 0 {
		goto a0
	}
	aK = bP
a1:
	ei = m.G1
	bR = 0
	if base.B2i32(ei == bR)|base.B2i32(bQ == bR) != 0 {
		goto a2
	}
	bS = an
a3:
	el = m.G1
	if el == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bV = 1
	ev = m.G1
	if ev == bV {
		aU = am
		aV = p
		aW = bV
		goto g
	}
	ao = bU
	goto aG
aW:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 8
	d6 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bO)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	an = d7
	bP = d8
	goto aX
a5:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = 0
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = an
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = aK
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 8
	bU = 0
	goto n
aY:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bQ = ef
	goto aZ
a0:
	eh = *(*int32)(unsafe.Add(a, _consts[14]))
	aK = eh
	goto a1
a2:
	m.StepsLeft = b - 1
	ej = Fn3062(m, aK, an)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto a5
	}
	bS = ej
	goto a3
a4:
	bU = bS
	goto n
aH:
	bW = 0
	ex = m.G1
	if ex == 2 {
		goto a6
	}
	O = p
	aM = 4679
	bX = bW
a7:
	eF = m.G1
	if eF == 2 {
		goto a8
	}
	aN = bW
a9:
	eM = m.G1
	if eM == 0 {
		goto ba
	}
	aO = aM
	aP = bX
bb:
	eO = m.G1
	bY = 0
	if base.B2i32(eO == bY)|base.B2i32(aN == bY) != 0 {
		goto bc
	}
	aQ = O
bd:
	eR = m.G1
	if eR != 0 {
		goto be
	}
	aR = base.B2i32(aQ == 0)
bf:
	eS = m.G1
	if eS == 0 {
		goto bg
	}
	aS = aR
bh:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aN == 1) != 0 {
		goto bi
	}
bj:
	eW = m.G1
	if eW == 0 {
		goto bk
	}
bl:
	eX = m.G1
	if eX == 0 {
		goto bm
	}
o:
	e7 = m.G1
	if e7 == 1 {
		aU = ao
		aV = p
		aW = 2
		goto g
	}
	goto aI
a6:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 12
	eB = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	eD = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	O = eC
	aM = eD
	bX = eE
	goto a7
p:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = b1
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = b0
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aP
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 12
	goto o
a8:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aN = eL
	goto a9
ba:
	eN = m.G0
	H = eN - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = O
	aO = H + 4
	aP = H
	goto bb
bc:
	m.StepsLeft = b - 1
	eP = Fn7481(m, O, 2615, aO)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		b0 = O
		b1 = 0
		goto p
	}
	aQ = eP
	goto bd
be:
	aR = aQ
	goto bf
bg:
	if aR != 0 {
		goto bl
	}
	eT = *(*int32)(unsafe.Add(a, _consts[6]))
	aS = eT
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn3992(m, aS, 16841690, 0)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	eV = m.G1
	if eV == bZ {
		b0 = aS
		b1 = bZ
		goto p
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	m.G0 = aP + 16
	goto o
aJ:
	e9 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if !(5 <= uint32(fa)) {
	}
	m.StepsLeft = b - 1
	Fn4614(m, e9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4614(m, p)
	a = m.M
	b = m.StepsLeft
	aX = ao
	goto f
R:
	m.StepsLeft = b
	return aY
S:
	m.StepsLeft = b - 1
	fn = Fn8552(m, P, ap, aq)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		Q = P
		R = ap
		S = aq
		T = aZ
		U = a0
		V = a1
		W = a2
		X = 4
		goto b
	}
	b3 = fn
	goto T
U:
	m.StepsLeft = b
	return b3
}
func Fn4220(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ch, ci, cj, ck, cl, u, cm, cn, co, cp, cq, cr, cs, ct, e int32
	var a8, O, at, a9, P, Q, y, cu, cv, cw, cx, cy, cz, cA, i, cB int32
	var ba, bb, au, d, cC, bc, R, cD, cE, cF, cG, cH, S, cI, cJ, cK int32
	var cL, v, A, F, bd, cM, cN, cO, cP, cQ, cR, cS, av, cT, B, cU int32
	var cV, be, bf, bg, T, U, cW, aw, bh, cX, bi, cY, cZ, c0, bj, c1 int32
	var bk, V, W, c2, c3, ax, c4, bl, c5, c6, bm, bn, bo, bp, c7, c8 int32
	var c9, da, db, dc, X, dd, de, df, bq, dg, g, dh, di, Y, dj, dk int32
	var br, ay, bs, dl, bt, az, aA, aB, aC, f, c, G, dm, dn, aD, Z int32
	var do, bu, dp, dq, bv, dr, ds, bw, bx, by, dt, H, C, D, du, aa int32
	var dv, aE, I, dw, aF, bz, dx, dy, aG, bA, dz, dA, aH, bB, dB, dC int32
	var bC, ab, dD, aI, aJ, ac, aK, dE, dF, dG, aL, aM, dH, ad, dI, dJ int32
	var dK, h, J, K, j, dL, bD, bE, dM, aN, bF, dN, bG, dO, dP, bH int32
	var bI, bJ, ae, af, ag, ah, dQ, bK, dR, dS, dT, dU, dV, dW, dX, dY int32
	var E, dZ, d0, d1, d2, d3, d4, d5, bL, d6, d7, d8, d9, ai, ea, bM int32
	var eb, ec, bN, ed, ee, ef, eg, eh, ei, bO, ej, ek, el, em, en, bP int32
	var eo, aO, ep, bQ, z, eq, er, bR, aP, bS, es, L, bT, w, N, bU int32
	var et, eu, aj, ak, al, am, ev, aQ, aR, ew, ex, an, ey, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, ez, aS, aT, aU, aV, aW, aX, aY, eA, eB, ao int32
	var eC, eD, eE, aZ, b3, a0, ap, a1, a2, a3, eF, eG, aq, ar, eH, eI int32
	var eJ, b4, b5, b6, b7, b8, b9, ca, eK, eL, a4, eM, eN, eO, eP, eQ int32
	var eR, cb, eS, eT, as, a5, eU, eV, eW, eX, eY, eZ, e0, a6, e1, cc int32
	var e2, e3, a7, e4, cd, e5, e6, ce, cf, e7, e8, e9, fa, fb, fc, cg int32
	var fd, fe, ff, fg, fh, k, l, n, o, p, q, r, s, fi, fj, fk int32
	var fl, fm, fn, x, fo, fp, fq int32
	t = 0
	ch = m.G1
	if ch == 2 {
		goto k
	}
	e = l0
	a8 = t
	O = t
	at = t
	a9 = t
	P = t
	Q = t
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
	au = a8
	d = a9
p:
	cC = m.G1
	bc = 0
	if base.B2i32(cC == bc)|base.B2i32(i == bc) != 0 {
		goto q
	}
	g = at
r:
	dh = m.G1
	if dh == 0 {
		goto s
	}
	Y = au
t:
	dj = m.G1
	if dj == 0 {
		goto u
	}
	aC = Y
	f = O
	c = P
	G = Q
v:
	dm = m.G1
	if dm == 0 {
		goto w
	}
	Z = aC
x:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
z:
	dq = m.G1
	if dq == 0 {
		h = e
		J = Z
		K = f
		j = g
		goto b
	}
	bv = Z
A:
	dr = m.G1
	if dr == 0 {
		goto B
	}
	H = bv
	C = f
	D = g
C:
	du = m.G1
	if du == 0 {
		goto D
	}
	ac = e
	aK = D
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
	aL = ac
	aM = aK
I:
	dH = m.G1
	if dH == 0 {
		goto J
	}
	ad = aL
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
	h = ad
	J = H
	K = C
	j = aM
b:
	dL = m.G1
	if dL == 0 {
		goto O
	}
	ae = J
	af = K
	ag = G
	ah = y
P:
	dQ = m.G1
	if ae != 0 {
		goto Q
	}
	bK = 1
R:
	if bK != 0 {
		goto S
	}
	z = af
T:
	eq = m.G1
	if eq == 0 {
		goto U
	}
	aj = ae
	ak = j
	al = ag
	am = ah
V:
	ev = m.G1
	if ev == 0 {
		goto W
	}
	aR = aj
X:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(i == 5) != 0 {
		goto Y
	}
Z:
	an = aR
d:
	ey = m.G1
	if z != 0 {
		goto aa
	}
	bV = 1
ab:
	if bV == 0 {
		b4 = h
		b5 = an
		b6 = z
		b7 = ak
		b8 = c
		b9 = al
		ca = am
		goto ac
	}
	bW = h
	bX = an
	bY = z
	bZ = ak
	b0 = c
	b1 = al
	b2 = am
ad:
	ez = m.G1
	if ez == 0 {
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
	eA = m.G1
	if eA == 0 {
		goto ag
	}
	ao = aS
ah:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(i == 6) != 0 {
		goto ai
	}
aj:
	eE = m.G1
	if eE == 0 {
		goto ak
	}
	aZ = ao
	b3 = aT
	a0 = aU
	ap = aV
	a1 = aW
	a2 = aX
	a3 = aY
al:
	eF = m.G1
	if eF == 0 {
		goto am
	}
	aq = aZ
	ar = b3
an:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(i == 7) != 0 {
		goto ao
	}
ap:
	eJ = m.G1
	if eJ == 0 {
		goto aq
	}
	b4 = aq
	b5 = ar
	b6 = a0
	b7 = ap
	b8 = a1
	b9 = a2
	ca = a3
ac:
	eK = m.G1
	if eK == 0 {
		goto ar
	}
	a4 = b4
as:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(i == 8) != 0 {
		goto at
	}
au:
	fh = m.G1
	if fh == 0 {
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
	cn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	co = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e = cm
	a8 = cn
	O = co
	at = ct
	a9 = cp
	P = cq
	Q = cr
	y = cs
	goto l
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = s
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = r
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 32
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
	au = ba
	d = bb
	goto p
q:
	R = 0
	cD = m.G1
	if cD == 2 {
		goto aw
	}
	v = e
	A = 17966800
	F = R
	bd = R
ax:
	cM = m.G1
	if cM == 2 {
		goto ay
	}
	av = R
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
	bg = R
	T = F
	U = B
aD:
	cW = m.G1
	if cW == 0 {
		goto aE
	}
aF:
	cX = m.G1
	bi = 0
	if base.B2i32(cX == bi)|base.B2i32(av == bi) != 0 {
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
	V = T
	W = U
c:
	c2 = m.G1
	if c2 == 0 {
		goto aL
	}
	ax = A
aM:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(av == 1) != 0 {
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
		l = au
		n = O
		o = at
		p = P
		q = Q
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
	S = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(S)))
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(S)+12))
	v = cI
	A = cJ
	F = cL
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
	X = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(X))) = v
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bn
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
	av = cS
	goto az
aA:
	B = bd
	goto aB
aC:
	if B != 0 {
		V = F
		W = B
		goto c
	}
	if v&3 != 0 {
		V = F
		W = B
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	if cV&31 != 12 {
		V = F
		W = B
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bf = be & -2
	bg = bf
	T = be
	U = bf
	goto aD
aE:
	aw = bg
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == aw {
		goto aJ
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aw+52)))
	if bh != 0 {
		aw = bh
		goto aQ
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn4018(m, U, A)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		bm = A
		bn = T
		bo = U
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
	if T&1 != 0 {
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
	ax = c3
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4019(m, v, ax)
	a = m.M
	b = m.StepsLeft
	bl = 1
	c5 = m.G1
	if c5 == bl {
		bm = ax
		bn = V
		bo = W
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
	Y = base.B2i32(di == 0)
	goto t
u:
	if Y != 0 {
		bW = e
		bX = Y
		bY = O
		bZ = g
		b0 = P
		b1 = Q
		b2 = y
		goto ad
	}
	dk = m.G0
	br = 16
	ay = dk - br
	m.G0 = ay
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bs
	dl = *(*int32)(unsafe.Add(a, uint32(bs+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(dl+8)))
	m.G0 = ay + br
	az = g + 8
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA != 0 {
		goto aT
	}
	aB = bt
aU:
	*(*int32)(unsafe.Add(a, uint32(az))) = aB
	aC = az
	f = bt
	c = aA
	G = aB
	goto v
aT:
	aB = aA
	goto aU
w:
	if c != 0 {
		bv = aC
		goto A
	}
	dn = base.B2i32(f == 0)
	if f == 0 {
		h = e
		J = dn
		K = f
		j = g
		goto b
	}
	aD = f & 3
	if aD != 0 {
		h = e
		J = aD
		K = f
		j = g
		goto b
	}
	Z = aD
	goto x
y:
	m.StepsLeft = b - 1
	Fn4466(m, e, f)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dp = m.G1
	if dp == bu {
		k = e
		l = Z
		n = f
		o = g
		p = c
		q = G
		r = y
		s = bu
		goto a
	}
	goto z
B:
	ds = base.B2i32(f == c)
	if f == c {
		h = e
		J = ds
		K = f
		j = g
		goto b
	}
	bw = g + 16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = 0
	*(*int32)(unsafe.Add(a, uint32(bw))) = by
	dt = *(*int32)(unsafe.Add(a, _consts[11]))
	H = base.B2i32(bx == by)
	C = dt
	D = bx
	goto C
D:
	if H != 0 {
		aL = e
		aM = D
		goto I
	}
	aa = 0
	dv = m.G0
	aE = dv - 16
	if 174 < uint32(D) {
		goto aV
	}
	I = D
aW:
	if I == 0 {
		aI = aa
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(dw) <= uint32(I) {
		aI = aa
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aF
	bz = aF + 20
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aF+16))))
	if dx&1 == 0 {
		goto aX
	}
	aG = bz
aY:
	bA = int32(uint32(I) >> 9)
	dz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(dz) <= uint32(bA) {
		ab = aa
		goto h
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(dA+bA<<2)))
	if aH == 0 {
		ab = aa
		goto h
	}
	bB = aH + 20
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aH+16))))
	if dB&1 != 0 {
		goto aZ
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = dC
a0:
	ab = bC + I&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aE + 12
	if ab == 0 {
		goto a1
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	aI = dD
g:
	aJ = aI
a2:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e
	ac = d + 48
	aK = aJ
	goto E
aV:
	I = int32(uint32(D) >> 4)
	goto aW
aX:
	dy = *(*int32)(unsafe.Add(a, uint32(bz)))
	aG = dy
	goto aY
aZ:
	bC = bB
	goto a0
a1:
	aJ = 0
	goto a2
F:
	m.StepsLeft = b - 1
	Fn3992(m, C, 16994175, ac)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		k = ac
		l = H
		n = C
		o = aK
		p = c
		q = G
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
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aL
	ad = d + 32
	goto K
L:
	m.StepsLeft = b - 1
	Fn3992(m, C, 16994027, ad)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		k = ad
		l = H
		n = C
		o = aM
		p = c
		q = G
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
	aN = dM - bD
	m.G0 = aN
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bF
	dN = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	m.StepsLeft = b - 1
	bG = Fn8604(m, dN)
	a = m.M
	b = m.StepsLeft
	if bG != 0 {
		goto a3
	}
	bH = 0
a4:
	m.G0 = aN + 16
	*(*int32)(unsafe.Add(a, uint32(bE))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	bJ = 0
	ae = base.B2i32(bI == bJ)
	af = bJ
	ag = bI
	ah = bE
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
	aO = af
a6:
	ep = m.G1
	if ep != 0 {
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
	E = ag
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
	ai = E
be:
	ea = m.G1
	bM = 0
	if base.B2i32(ea == bM)|base.B2i32(bL == bM) != 0 {
		goto bf
	}
	bN = ai
bg:
	ed = m.G1
	if ed == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eo = m.G1
	if eo == 1 {
		k = h
		l = ae
		n = af
		o = j
		p = c
		q = ag
		r = ah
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
	E = dY
	goto ba
bi:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bO = 4
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + bO
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ai
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + bO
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
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	d8 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	m.StepsLeft = b - 1
	Fn9848(m, d8)
	a = m.M
	b = m.StepsLeft
	d9 = *(*int32)(unsafe.Add(a, uint32(E)+32))
	m.StepsLeft = b - 1
	Fn9848(m, d9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9848(m, E)
	a = m.M
	b = m.StepsLeft
	ai = d7
	goto be
bf:
	m.StepsLeft = b - 1
	eb = Fn9708(m, ai)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto bi
	}
	bN = eb
	goto bg
bh:
	bP = bN
	goto i
a7:
	bQ = aO
	goto a8
U:
	er = m.G0
	bR = 16
	aP = er - bR
	m.G0 = aP
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bS
	es = *(*int32)(unsafe.Add(a, uint32(bS+28)))
	L = *(*int32)(unsafe.Add(a, uint32(es+8)))
	m.G0 = aP + bR
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	bT = j + 8
	w = *(*int32)(unsafe.Add(a, uint32(bT)))
	N = base.B2i32(L == w)
	if L == w {
		goto bj
	}
	bU = w
bk:
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	et = base.B2i32(w == 0)
	if w == 0 {
		aS = h
		aT = et
		aU = z
		aV = w
		aW = c
		aX = L
		aY = N
		goto af
	}
	eu = base.B2i32(N == 0)
	if N == 0 {
		aZ = h
		b3 = eu
		a0 = z
		ap = w
		a1 = c
		a2 = L
		a3 = N
		goto al
	}
	aj = base.B2i32(c == 0)
	ak = w
	al = L
	am = N
	goto V
bj:
	bU = c
	goto bk
W:
	if aj != 0 {
		an = aj
		goto d
	}
	aQ = c & 3
	if aQ != 0 {
		an = aQ
		goto d
	}
	aR = aQ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4466(m, h, c)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		k = h
		l = aR
		n = z
		o = ak
		p = c
		q = al
		r = am
		s = 5
		goto a
	}
	goto Z
aa:
	bV = ey
	goto ab
ae:
	m.G0 = d - -64
	m.StepsLeft = b
	return 2
ag:
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	eB = *(*int32)(unsafe.Add(a, _consts[11]))
	ao = eB
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3992(m, ao, 16872099, d)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		k = ao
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
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ap
	eG = *(*int32)(unsafe.Add(a, _consts[11]))
	aq = d + 16
	ar = eG
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3992(m, ar, 16994059, aq)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		k = aq
		l = ar
		n = a0
		o = ap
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
	eL = *(*int32)(unsafe.Add(a, _consts[59]))
	a4 = eL
	goto as
at:
	eN = m.G1
	if eN == 2 {
		goto bl
	}
	as = a4
	a5 = 16825638
bm:
	eU = m.G1
	if eU == 2 {
		goto bn
	}
	a6 = 0
bo:
	e1 = m.G1
	cc = 0
	if base.B2i32(e1 == cc)|base.B2i32(a6 == cc) != 0 {
		goto bp
	}
	a7 = as
bq:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(a6 == 1) != 0 {
		goto br
	}
bs:
	e6 = m.G1
	if e6 == 0 {
		goto bt
	}
bu:
	fg = m.G1
	if fg == 1 {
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
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 8
	eR = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(cb)))
	eT = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	as = eS
	a5 = eT
	goto bm
j:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = cf
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ce
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = a5
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 8
	goto bu
bn:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	a6 = e0
	goto bo
bp:
	m.StepsLeft = b - 1
	e2 = Fn4091(m, as, a5)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		ce = as
		cf = 0
		goto j
	}
	a7 = e2
	goto bq
br:
	m.StepsLeft = b - 1
	Fn4121(m, a7)
	a = m.M
	b = m.StepsLeft
	cd = 1
	e5 = m.G1
	if e5 == cd {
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
func Fn4253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cb = Fn4250(m, P, Q)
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
	ce = *(*int32)(unsafe.Add(a, _consts[60]))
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
	ch = Fn7938(m, 16800482, 7)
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
	*(*int32)(unsafe.Add(a, _consts[60])) = an
	goto ay
C:
	if B&1 != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	cl = Fn7944(m, B)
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
	cn = *(*int32)(unsafe.Add(a, _consts[2]))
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
	cF = Fn8711(m, T, 2865, ar, ar)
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
	cI = Fn7585(m, V)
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
	cL = Fn3620(m)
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
	cO = Fn3616(m)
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
	a3 = Fn3564(m, x)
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
	cU = Fn7541(m, d)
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
	cY = Fn3569(m, d)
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
	c3 = Fn7541(m, d)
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
	c7 = Fn7658(m, d)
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
	Fn3992(m, C, 16995265, c)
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
	ac = 16800482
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
	Fn4005(m, 17976384, t)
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
	dN = *(*int32)(unsafe.Add(a, _consts[2]))
	az = dN
	aA = t + 16
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn3992(m, az, 17976384, aA)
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
	em = Fn6056(m, J)
	a = m.M
	b = m.StepsLeft
	aC = em
	goto bD
bE:
	m.StepsLeft = b - 1
	eo = Fn7556(m, aC, J)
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
	Fn7563(m, f)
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
	eZ = Fn3567(m, ag)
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
	e2 = *(*int32)(unsafe.Add(a, _consts[61]))
	if e2 <= bB {
		aH = 0
		goto m
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bB<<4)+uint32(_consts[62])))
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
	fg = Fn8091(m, 2375, L, -1, 0, 4)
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
	fn = Fn8091(m, 2376, ai, -1, 0, 4)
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
	aM = *(*int32)(unsafe.Add(a, _consts[59]))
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
	ak = 16825576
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
	fJ = Fn4098(m, ak, aP, aQ)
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
	Fn4121(m, aS)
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
func Fn4516(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var L, bm, bn, bo, bp, bq, u, br, bs, bt, bu, bv, N, b, aF, aG int32
	var l, bw, bx, by, bz, bA, bB, bC, n, bD, bE, aH, bF, O, v, c int32
	var bG, bH, w, bI, aI, bJ, aJ, P, bK, bL, bM, bN, bO, Q, bP, bQ int32
	var bR, bS, g, aK, aL, aM, bT, bU, bV, bW, bX, bY, bZ, aN, b0, af int32
	var x, b1, b2, b3, b4, b5, R, ag, k, b6, aO, b7, b8, ah, b9, S int32
	var aP, ai, ca, aQ, j, cb, cc, cd, ce, cf, cg, ch, T, ci, cj, ck int32
	var aR, cl, U, cm, aS, cn, co, cp, aj, cq, aT, V, W, cr, cs, aU int32
	var ct, X, cu, y, ak, o, aV, cv, cw, aW, aX, aY, aZ, a0, al, cx int32
	var cy, a1, h, cz, Y, cA, a2, a3, cB, am, an, ao, a4, cC, cD, cE int32
	var p, cF, a5, ap, aq, a6, a7, ar, cG, a8, q, r, s, as, at, au int32
	var cH, cI, cJ, t, z, av, cK, Z, cL, cM, cN, cO, cP, A, cQ, cR int32
	var cS, cT, cU, B, e, a9, ba, bb, cV, cW, cX, cY, cZ, c0, c1, bc int32
	var c2, c3, C, aw, c4, c5, aa, bd, c6, be, ax, i, ay, az, c7, bf int32
	var c8, c9, aA, da, D, bg, aB, db, dc, bh, f, dd, de, df, dg, dh int32
	var di, dj, E, dk, dl, dm, bi, dn, aC, do, ab, dp, dq, dr, ds, dt int32
	var ac, du, dv, bj, dw, ad, dx, dy, aD, aE, dz, dA, dB, F, G, H int32
	var I, J, dC, dD, dE, dF, dG, dH, K, dI, dJ, dK int32
	var bk, ae, dL, bl, dM int64
	L = 0
	bm = m.G1
	if bm == 2 {
		goto j
	}
	N = l0
	b = l1
	aF = L
	aG = L
	l = L
k:
	bw = m.G1
	if bw == 2 {
		goto l
	}
	n = L
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	O = N
	v = aF
	c = aG
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	w = O
q:
	bI = m.G1
	if w != 0 {
		goto r
	}
	aI = 1
s:
	if aI != 0 {
		goto t
	}
	aS = w
u:
	cn = m.G1
	if cn == 0 {
		goto v
	}
	V = aS
	W = v
w:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
	X = V
y:
	cu = m.G1
	if cu == 0 {
		goto z
	}
	aW = X
	aX = W
	aY = l
A:
	aZ = aW
	a0 = aX
	al = aY
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	as = aZ
	at = a0
	au = al
D:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(n == 2) != 0 {
		goto E
	}
F:
	cJ = m.G1
	if cJ == 0 {
		goto G
	}
	t = as
	z = at
	av = au
H:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(n == 3) != 0 {
		goto I
	}
	aC = av
J:
	do = m.G1
	if do == 0 {
		goto K
	}
	aD = c
	aE = aC
L:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(n == 4) != 0 {
		goto M
	}
N:
	dB = m.G1
	if dB == 0 {
		goto O
	}
a:
	m.StepsLeft = d
	return
j:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 20
	bq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	N = br
	b = bv
	aF = bs
	aG = bu
	l = bt
	goto k
d:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = J
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(K))) = F
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = H
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 20
	m.StepsLeft = d
	return
l:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	n = bC
	goto m
n:
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	aH = *(*int32)(unsafe.Add(a, uint32(N+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(aH)))
	O = bF
	v = aH
	c = bE
	goto o
p:
	if O != 0 {
		t = O
		z = v
		av = l
		goto H
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	w = base.B2i32(bH&128 == 0)
	goto q
r:
	aI = bI
	goto s
t:
	bJ = m.G1
	aJ = 0
	if base.B2i32(bJ == aJ)|base.B2i32(n == aJ) != 0 {
		goto P
	}
	U = w
Q:
	cm = m.G1
	if cm == 0 {
		goto R
	}
	aS = U
	goto u
P:
	P = 0
	bK = m.G1
	if bK == 2 {
		goto S
	}
	g = b
	aK = P
	aL = P
	aM = P
T:
	bT = m.G1
	if bT == 2 {
		goto U
	}
	aN = P
V:
	b0 = m.G1
	if b0 == 0 {
		goto W
	}
	af = aK
	x = aM
X:
	b1 = m.G1
	if b1 == 0 {
		goto Y
	}
	R = af
	ag = aL
	k = x
Z:
	b6 = m.G1
	aO = 0
	if base.B2i32(b6 == aO)|base.B2i32(aN == aO) != 0 {
		goto aa
	}
	ah = R
ab:
	b9 = m.G1
	if b9 == 0 {
		goto ac
	}
	aQ = k
ad:
	j = aQ
c:
	cb = m.G1
	if cb == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cl = m.G1
	if cl == 1 {
		F = w
		G = v
		H = c
		I = l
		J = 0
		goto d
	}
	U = aR
	goto Q
S:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	g = bP
	aK = bQ
	aL = bS
	aM = bR
	goto T
af:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(T))) = g
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ag
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
	aR = 0
	goto g
U:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aN = bZ
	goto V
W:
	af = g & 3
	x = 0
	goto X
Y:
	if af != 0 {
		j = x
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(g) < uint32(b2) {
		j = x
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(b3) < uint32(g) {
		j = x
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[65]))
	b5 = *(*int32)(unsafe.Add(a, _consts[66]))
	R = b5
	ag = b4
	k = 0
	goto Z
aa:
	m.StepsLeft = d - 1
	b7 = Fn9820(m, g, R, ag, 4, 2527)
	a = m.M
	d = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto af
	}
	ah = b7
	goto ab
ac:
	if ah == 0 {
		j = k
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(ah)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(S+18))))
	if aP == 0 {
		j = k
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if uint32(g) < uint32(ai) {
		j = k
		goto c
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(S+16))))
	if uint32(ca*aP+ai) <= uint32(g) {
		j = k
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(S+8)))
	aQ = base.B2i32(uint64(bk*base.I64_extend_i32_u(g-ai)&281474976710655) < uint64(bk))
	goto ad
ae:
	aR = j
	goto g
R:
	if U != 0 {
		aZ = U
		a0 = v
		al = l
		goto B
	}
	goto a
v:
	co = *(*int32)(unsafe.Add(a, uint32(c+536)))
	if uint32(b) < uint32(co) {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+540)))
	if uint32(cp) < uint32(b) {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+524)))
	if aj != 0 {
		goto ag
	}
	aT = 0
ah:
	V = aT
	W = aj + 8
	goto w
ag:
	cq = *(*int32)(unsafe.Add(a, uint32(aj)))
	aT = cq
	goto ah
x:
	m.StepsLeft = d - 1
	cs = Fn9820(m, b, W, V, 4, 2527)
	a = m.M
	d = m.StepsLeft
	aU = 1
	ct = m.G1
	if ct == aU {
		F = V
		G = W
		H = c
		I = l
		J = aU
		goto d
	}
	X = cs
	goto y
z:
	if X == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(X)))
	if y == 0 {
		goto a
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(y+18))))
	if ak == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if uint32(b) < uint32(o) {
		goto a
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(y+16))))
	cv = base.B2i32(uint32(o+aV*ak) <= uint32(b))
	if uint32(o+aV*ak) <= uint32(b) {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(y+8)))
	cw = base.B2i32(uint64(ae) <= uint64(base.I64_extend_i32_u(b-o)*ae&281474976710655))
	if uint64(ae) <= uint64(base.I64_extend_i32_u(b-o)*ae&281474976710655) {
		goto a
	}
	aW = cw
	aX = cv
	aY = o
	goto A
C:
	cy = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = cy & 31
	if a1 == 0 {
		goto a
	}
	if a1 == 29 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c+16))))
	cz = base.B2i32(h&256 == 0)
	if h&256 == 0 {
		q = h
		r = cz
		s = al
		goto e
	}
	Y = b & -65536
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	a2 = 0
	a3 = base.B2i32(cA == a2)
	if a3 == a2 {
		goto ai
	}
	cD = base.B2i32(h&64 == 0)
	if h&64 == 0 {
		q = cD
		r = Y
		s = a3
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	p = cE
aj:
	dL = *(*int64)(unsafe.Add(a, uint32(p+8)))
	cF = *(*int32)(unsafe.Add(a, uint32(p+4)))
	a5 = base.I32_wrap_i64(int64(uint64(dL*base.I64_extend_i32_u(b-cF)) >> 48))
	ap = int32(1) << (uint(a5) % 32)
	aq = int32(uint32(a5)>>3)&8188 + p + 1852
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ap&a6 != 0 {
		q = p
		r = aq
		s = ap
		goto e
	}
	a7 = int32(int64(a6) | int64(ap))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a7
	ar = p + 24
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	a8 = cG + 1
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(a8)
	q = ar
	r = a8
	s = a7
e:
	as = q
	at = r
	au = s
	goto D
ai:
	cB = base.B2i32(h&64 == 0)
	if h&64 == 0 {
		q = h
		r = Y
		s = cB
		goto e
	}
	am = 0
	an = base.B2i32(h&128 == am)
	ao = *(*int32)(unsafe.Add(a, uint32(Y)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ao+36)))
	cC = base.B2i32(an&base.B2i32(c != a4) == am)
	if an&base.B2i32(c != a4) == am {
		p = ao
		goto aj
	}
	q = ao
	r = cC
	s = an
	goto e
E:
	m.StepsLeft = d - 1
	Fn4511(m, c, b)
	a = m.M
	d = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		F = as
		G = at
		H = c
		I = au
		J = 2
		goto d
	}
	goto F
G:
	m.StepsLeft = d
	return
I:
	Z = 0
	cL = m.G1
	if cL == 2 {
		goto ak
	}
	B = c
	e = b
	a9 = Z
	ba = Z
	bb = Z
al:
	cV = m.G1
	if cV == 2 {
		goto am
	}
	bc = Z
an:
	c2 = m.G1
	if c2 == 0 {
		goto ao
	}
	C = a9
	aw = ba
ap:
	c4 = m.G1
	if c4 == 0 {
		goto aq
	}
	ax = B
	i = C
	ay = aw
	az = bb
ar:
	c7 = m.G1
	bf = 0
	if base.B2i32(c7 == bf)|base.B2i32(bc == bf) != 0 {
		goto as
	}
	aA = ax
at:
	da = m.G1
	if da == 0 {
		goto au
	}
	bh = i
av:
	f = bh
b:
	dd = m.G1
	if dd == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dn = m.G1
	if dn == 1 {
		F = t
		G = z
		H = c
		I = av
		J = 3
		goto d
	}
	aC = bi
	goto J
ak:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 20
	cP = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(A)))
	cR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(A)+16))
	B = cQ
	e = cR
	a9 = cU
	ba = cS
	bb = cT
	goto al
ax:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ax
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = i
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	bi = 0
	goto h
am:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bc = c1
	goto an
ao:
	c3 = *(*int32)(unsafe.Add(a, uint32(B+536)))
	C = 0
	aw = base.B2i32(uint32(e) < uint32(c3))
	goto ap
aq:
	if aw != 0 {
		f = C
		goto b
	}
	if e&3 != 0 {
		f = C
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(B+540)))
	if uint32(c5) < uint32(e) {
		f = C
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(B+524)))
	bd = 0
	if aa != 0 {
		goto ay
	}
	be = bd
az:
	ax = aa
	i = bd
	ay = aa + 8
	az = be
	goto ar
ay:
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	be = c6
	goto az
as:
	m.StepsLeft = d - 1
	c8 = Fn9820(m, e, ay, az, 4, 2527)
	a = m.M
	d = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto ax
	}
	aA = c8
	goto at
au:
	if aA == 0 {
		f = i
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(aA)))
	if D == 0 {
		f = i
		goto b
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(D+18))))
	if bg == 0 {
		f = i
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if uint32(e) < uint32(aB) {
		f = i
		goto b
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(D+16))))
	if uint32(db*bg+aB) <= uint32(e) {
		f = i
		goto b
	}
	bl = *(*int64)(unsafe.Add(a, uint32(D+8)))
	if uint64(bl) <= uint64(bl*base.I64_extend_i32_u(e-aB)&281474976710655) {
		f = i
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = int32(base.Ui32(int32(-1610612738)) >> (uint(dc) % 32))
	goto av
aw:
	bi = f & 1
	goto h
K:
	if aC == 0 {
		goto a
	}
	ab = 0
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if dp == ab {
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+36)))
	if dr == c {
		goto i
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if ds&128 == 0 {
		ad = ab
		goto f
	}
i:
	dt = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if dt == 0 {
		ad = ab
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ac+28))))
	if du&1 == 0 {
		ad = ab
		goto f
	}
	dM = *(*int64)(unsafe.Add(a, uint32(ac+8)))
	dv = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	bj = base.I32_wrap_i64(int64(uint64(dM*base.I64_extend_i32_u(b-dv)) >> 48))
	dw = *(*int32)(unsafe.Add(a, uint32(ac+int32(uint32(bj)>>3)&8188+316)))
	ad = base.B2i32(int32(uint32(dw)>>(uint(bj)%32))&1 == 0)
f:
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(t)))
	dy = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aD = dx
	aE = dy
	goto L
M:
	m.StepsLeft = d - 1
	m.T0[aE].(func(*base.Module, int32, int32))(m, b, aD)
	a = m.M
	d = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		F = t
		G = z
		H = aD
		I = aE
		J = 4
		goto d
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(z))) = t
	goto a
}
func Fn4937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bE = 16992914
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
	cW = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(cW) <= uint32(ay) {
		a2 = ah
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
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
	if c1&1 != 0 {
		goto as
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = c2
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
	bJ = bI
	goto at
au:
	ai = 0
	goto i
z:
	m.StepsLeft = b - 1
	c5 = Fn7671(m, d)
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
	du = Fn3567(m, aE)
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
	dx = *(*int32)(unsafe.Add(a, _consts[61]))
	if dx <= bR {
		a7 = 0
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bR<<4)+uint32(_consts[62])))
	a7 = dy
m:
	bT = a7
	goto l
F:
	aF = aD
	goto G
H:
	m.StepsLeft = b - 1
	dL = Fn7108(m, P, I, A, aF)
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
	bb = 16987649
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
	d7 = Fn8711(m, aI, 2865, be, be)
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
	ea = Fn7585(m, aK)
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
	ed = Fn3620(m)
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
	eg = Fn3616(m)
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
	b0 = Fn3564(m, ac)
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
	em = Fn7541(m, g)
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
	eq = Fn3569(m, g)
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
	ev = Fn7541(m, g)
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
	ez = Fn7658(m, g)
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
	eQ = Fn7631(m, E, 16993136)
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
	e9 = Fn3567(m, aO)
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
	fc = Fn3596(m, bm, bo)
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
	fr = Fn7659(m, h)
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
	fu = Fn7632(m, E, aP)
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
	fx = Fn7631(m, E, f)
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
	fQ = Fn8711(m, aQ, 2865, bt, bt)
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
	fT = Fn7585(m, aS)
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
	fW = Fn3620(m)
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
	fZ = Fn3616(m)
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
	cm = Fn3564(m, ad)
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
	f5 = Fn7541(m, n)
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
	f9 = Fn3569(m, n)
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
	ge = Fn7541(m, n)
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
	gi = Fn7658(m, n)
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
	gx = Fn7632(m, E, bz)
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
func Fn5113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cR, cS, cT, cU, cV, w, cW, cX, cY, cZ, c0, c1, c2, q, E int32
	var bl, bm, aE, aF, aG, c3, c4, c5, c6, c7, c8, c9, f, da, db, bn int32
	var Y, bo, d, dc, aH, bp, dd, F, Z, bq, de, aI, aJ, aK, br, aL int32
	var h, e, g, c, df, bs, aM, dg, dh, di, dj, dk, aN, dl, dm, dn int32
	var r, bt, bu, do, dp, dq, dr, ds, dt, du, L, dv, dw, bv, aa, G int32
	var dx, dy, dz, N, dA, bw, dB, bx, dC, dD, aO, dE, O, dF, by, dG int32
	var bz, dH, aP, dI, ab, dJ, dK, dL, bA, dM, dN, bB, ac, bC, dO, dP int32
	var dQ, bD, dR, ad, ae, af, dS, dT, dU, dV, dW, dX, aQ, dY, dZ, d0 int32
	var bE, d1, aR, d2, bF, ag, P, d3, bG, d4, d5, d6, d7, d8, d9, bH int32
	var ea, eb, s, Q, ec, ed, ee, ef, eg, eh, ei, aS, ej, aT, ek, el int32
	var bI, bJ, bK, em, en, eo, bL, ep, eq, bM, ah, er, bN, es, bO, et int32
	var t, eu, aU, ev, bP, bQ, H, ew, bR, bS, ex, ey, ez, eA, eB, eC int32
	var bT, eD, eE, eF, aV, bU, eG, u, eH, ai, eI, bV, aW, aj, eJ, eK int32
	var eL, aX, eM, bW, R, eN, ak, eO, aY, eP, eQ, eR, eS, eT, bX, eU int32
	var eV, al, bY, eW, eX, eY, eZ, e0, e1, e2, bZ, e3, b0, x, b1, e4 int32
	var e5, e6, b2, e7, e8, aZ, e9, b3, fa, fb, fc, fd, fe, ff, fg, b4 int32
	var fh, fi, fj, b5, fk, b6, fl, am, fm, an, fn, fo, fp, fq, fr, a0 int32
	var fs, ft, fu, S, b7, b8, fv, fw, fx, fy, fz, fA, fB, T, fC, fD int32
	var b9, ca, y, cb, U, fE, fF, fG, cc, fH, fI, a1, fJ, ao, fK, V int32
	var fL, fM, cd, fN, ap, fO, ce, fP, aq, fQ, fR, fS, a2, fT, a3, fU int32
	var fV, fW, ar, as, at, fX, fY, fZ, f0, f1, f2, a4, f3, f4, f5, cf int32
	var f6, au, f7, f8, f9, I, ga, cg, ch, ci, gb, cj, ck, cl, v, av int32
	var aw, gc, ax, ay, gd, cm, a5, a6, ge, gf, gg, gh, gi, gj, gk, gl int32
	var az, gm, gn, gp, gq, gr, gs, gt, gu, cn, co, gv, gw, cp, gx, gy int32
	var gz, gA, gB, gC, cq, gD, gE, gF, gG, gH, cr, gI, cs, a7, z, gJ int32
	var gK, aA, gL, ct, gM, gN, gO, gP, gQ, cu, gR, gS, A, cv, gT, gU int32
	var gV, gW, gX, gY, gZ, cw, g0, g1, a8, g2, g3, a9, g4, cx, cy, g5 int32
	var g6, cz, cA, g7, g8, g9, ha, hb, hc, hd, cB, he, hf, hg, cC, hh int32
	var W, hi, cD, hj, J, hk, hl, hm, K, hn, ho, cE, hp, ba, hq, hr int32
	var hs, ht, hu, bb, hv, hw, hx, X, cF, cG, hy, hz, hA, hB, hC, hD int32
	var hE, cH, hF, cI, hG, aB, aC, hH, cJ, bc, hI, hJ, B, hK, bd, cK int32
	var hL, cL, cM, hM, hN, hO, hP, hQ, hR, be, hS, hT, hU, cN, hV, cO int32
	var cP, bf, hW, aD, bg, bh, bi, bj, bk, hX, cQ, hY, hZ, i, j, k int32
	var l, n, o, p, h0, h1, h2, h3, h4, h5, C, h6, h7, h8 int32
	D = 0
	cR = m.G1
	if cR == 2 {
		goto t
	}
	q = l0
	E = l1
	bl = l2
	bm = D
	aE = D
	aF = D
	aG = D
u:
	c3 = m.G1
	if c3 == 2 {
		goto v
	}
	f = D
w:
	da = m.G1
	if da == 0 {
		goto x
	}
	Y = bl
	bo = D
	d = bm
y:
	dc = m.G1
	if dc == 0 {
		goto z
	}
	aL = E
	h = Y
	e = aE
	g = aF
	c = aG
A:
	df = m.G1
	bs = 0
	if base.B2i32(df == bs)|base.B2i32(f == bs) != 0 {
		goto B
	}
	aR = q
C:
	d2 = m.G1
	if d2 == 0 {
		goto D
	}
	ag = aR
	P = aL
E:
	d3 = m.G1
	if P != 0 {
		goto F
	}
	bG = 1
G:
	if bG == 0 {
		v = ag
		av = P
		aw = h
		goto e
	}
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(f == 1) != 0 {
		goto H
	}
	u = ag
I:
	eH = m.G1
	if eH != 0 {
		goto J
	}
	ai = base.B2i32(u == 2)
K:
	eI = m.G1
	if eI == 0 {
		goto L
	}
	aj = ai
M:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(f == 2) != 0 {
		goto N
	}
	aX = u
O:
	eM = m.G1
	if eM == 0 {
		v = aX
		av = aj
		aw = h
		goto e
	}
	bW = aX
	R = aj
P:
	eN = m.G1
	if eN != 0 {
		goto Q
	}
	ak = d + 8
R:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(f == 3) != 0 {
		goto S
	}
	b6 = ak
T:
	fl = m.G1
	if fl != 0 {
		goto U
	}
	am = d + 8
V:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
	au = am
X:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	I = au
Z:
	ga = m.G1
	if ga == 0 {
		goto aa
	}
	cj = I
	ck = R
	cl = h
ab:
	v = cj
	av = ck
	aw = cl
e:
	gc = m.G1
	if gc == 0 {
		goto ac
	}
	ax = av
	ay = aw
ad:
	gd = m.G1
	if gd == 0 {
		goto ae
	}
	a6 = ax
af:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(f == 6) != 0 {
		goto ag
	}
	cs = ay
ah:
	a7 = a6
	z = cs
g:
	gJ = m.G1
	if gJ == 0 {
		goto ai
	}
	aA = a7
aj:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
	W = g
al:
	hi = m.G1
	if hi == 0 {
		goto am
	}
	J = aA
an:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(f == 8) != 0 {
		goto ao
	}
	K = v
ap:
	hn = m.G1
	ho = m.G1
	if ho != 0 {
		goto aq
	}
	cE = base.B2i32(1073741823 < uint32(K))
ar:
	if hn|cE != 0 {
		goto as
	}
	cP = 1
	bf = K<<(uint(cP)%32) | cP
at:
	hW = m.G1
	if hW == 0 {
		goto au
	}
	aD = bf
	bg = J
	bh = z
	bi = e
	bj = W
	bk = c
h:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(f == 10) != 0 {
		goto av
	}
aw:
	hZ = m.G1
	if hZ == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 28
	cV = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(w)))
	cX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	q = cW
	E = cX
	bl = cY
	bm = cZ
	aE = c2
	aF = c0
	aG = c1
	goto u
a:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = p
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = l
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 28
	m.StepsLeft = b
	return 0
v:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	f = c9
	goto w
x:
	db = m.G0
	bn = db - 16
	m.G0 = bn
	Y = 1
	bo = base.B2i32(q <= 0)
	d = bn
	goto y
z:
	if bo != 0 {
		aD = q
		bg = E
		bh = Y
		bi = aE
		bj = aF
		bk = aG
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	bp = 2
	if q != 1 {
		goto ay
	}
	F = Y
	Z = bp
az:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	if uint32(q) <= uint32(F) {
		goto aA
	}
	bq = F << 2
	de = *(*int32)(unsafe.Add(a, uint32(bq+E)))
	aI = bq
	aJ = F + 1
	aK = de
aB:
	br = base.B2i32(q != aJ)
	if q != aJ {
		aD = q
		bg = br
		bh = aI
		bi = aH
		bj = Z
		bk = aK
		goto h
	}
	aL = br
	h = aI
	e = aH
	g = Z
	c = aK
	goto A
ay:
	dd = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = 2
	Z = dd
	goto az
aA:
	aI = F
	aJ = F
	aK = bp
	goto aB
B:
	aM = 0
	dg = m.G1
	if dg == 2 {
		goto aC
	}
	r = e
	bt = aM
	bu = aM
aD:
	do = m.G1
	if do == 2 {
		goto aE
	}
	L = aM
aF:
	dv = m.G1
	if dv == 0 {
		goto aG
	}
	aa = bt
	G = bu
aH:
	dx = m.G1
	if dx == 0 {
		goto aI
	}
	N = aa
aJ:
	dA = m.G1
	if N != 0 {
		goto aK
	}
	bw = 1
aL:
	if bw != 0 {
		goto aM
	}
	O = N
aN:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(L == 1) != 0 {
		goto aO
	}
	aP = r
aP:
	dI = m.G1
	if dI == 0 {
		goto aQ
	}
	ab = aP
aR:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(L == 2) != 0 {
		goto aS
	}
	bA = ab
aT:
	dM = m.G1
	if dM == 0 {
		goto aU
	}
	bB = bA
aV:
	ac = bB
	bC = O
aW:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(L == 3) != 0 {
		goto aX
	}
	bD = ac
aY:
	dR = m.G1
	if dR == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d1 = m.G1
	if d1 == 1 {
		i = q
		j = aL
		k = h
		l = e
		n = g
		o = c
		p = 0
		goto a
	}
	aR = bE
	goto C
aC:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(aN)))
	dm = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	r = dl
	bt = dn
	bu = dm
	goto aD
c:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = af
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ad
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = G
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 12
	bE = 0
	goto i
aE:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	L = du
	goto aF
aG:
	dw = m.G0
	bv = dw - 16
	m.G0 = bv
	aa = base.B2i32(r == 0)
	G = bv
	goto aH
aI:
	if aa != 0 {
		goto j
	}
	if r&3 != 0 {
		goto j
	}
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	if dy&31 == 5 {
		ac = r
		bC = aa
		goto aW
	}
j:
	dz = *(*int32)(unsafe.Add(a, _consts[68]))
	N = dz
	goto aJ
aK:
	bw = dA
	goto aL
aM:
	dB = m.G1
	bx = 0
	if base.B2i32(dB == bx)|base.B2i32(L == bx) != 0 {
		goto a0
	}
	aO = N
a1:
	dE = m.G1
	if dE == 0 {
		goto a2
	}
a3:
	O = aO
	goto aN
a0:
	m.StepsLeft = b - 1
	dC = Fn7938(m, 16856475, 7)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		ad = r
		ae = N
		af = 0
		goto c
	}
	aO = dC
	goto a1
a2:
	*(*int32)(unsafe.Add(a, _consts[68])) = aO
	goto a3
aO:
	by = 0
	m.StepsLeft = b - 1
	dG = Fn8762(m, r, O, by, by, r)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dH = m.G1
	if dH == bz {
		ad = r
		ae = O
		af = bz
		goto c
	}
	aP = dG
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aP
	ab = G + 12
	goto aR
aS:
	m.StepsLeft = b - 1
	dK = Fn7605(m, ab)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		ad = ab
		ae = O
		af = 2
		goto c
	}
	bA = dK
	goto aT
aU:
	dN = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bB = dN
	goto aV
aX:
	m.StepsLeft = b - 1
	dP = Fn4282(m, ac)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		ad = ac
		ae = bC
		af = 3
		goto c
	}
	bD = dP
	goto aY
aZ:
	m.G0 = G + 16
	bE = bD
	goto i
D:
	bF = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bF))) = aR
	ag = 67108864
	P = base.B2i32(g == 2)
	goto E
F:
	bG = d3
	goto G
H:
	d5 = m.G1
	if d5 == 2 {
		goto a4
	}
	s = g
	Q = 16789382
a5:
	ec = m.G1
	if ec == 2 {
		goto a6
	}
	aS = 0
a7:
	ej = m.G1
	if ej != 0 {
		goto a8
	}
	aT = s & 1
a9:
	ek = m.G1
	if ek != 0 {
		goto ba
	}
	if aT != 0 {
		H = s
		goto b
	}
	if s == 0 {
		goto k
	}
	if s&2 != 0 {
		goto k
	}
	el = *(*int32)(unsafe.Add(a, uint32(s)))
	if el&31 == 10 {
		H = s
		goto b
	}
k:
	m.StepsLeft = b - 1
	bI = Fn6092(m, Q)
	a = m.M
	b = m.StepsLeft
	bJ = bI
	bK = base.B2i32(11 < uint32(bI))
bb:
	em = m.G1
	if bK|em == 0 {
		goto bc
	}
	eo = m.G1
	bL = 0
	if base.B2i32(eo == bL)|base.B2i32(aS == bL) != 0 {
		goto bd
	}
	bM = Q
be:
	ah = bM
bf:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(aS == 1) != 0 {
		goto bg
	}
	t = ah
bh:
	eu = m.G1
	if eu == 0 {
		goto bi
	}
	bQ = s
bj:
	H = bQ
b:
	ew = m.G1
	if ew == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bU = 1
	eG = m.G1
	if eG == bU {
		i = ag
		j = P
		k = h
		l = e
		n = g
		o = c
		p = bU
		goto a
	}
	u = aV
	goto I
a4:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(bH)))
	eb = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	s = ea
	Q = eb
	goto a5
l:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = bS
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = s
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = bR
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 8
	aV = 0
	goto f
a6:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aS = ei
	goto a7
a8:
	aT = 0
	goto a9
ba:
	bJ = aT
	bK = 0
	goto bb
bc:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<3)+uint32(_consts[69]))))
	ah = en
	goto bf
bd:
	m.StepsLeft = b - 1
	ep = Fn7939(m, Q)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		bR = Q
		bS = 0
		goto l
	}
	bM = ep
	goto be
bg:
	bN = 0
	m.StepsLeft = b - 1
	es = Fn8761(m, s, ah, bN, bN)
	a = m.M
	b = m.StepsLeft
	bO = 1
	et = m.G1
	if et == bO {
		bR = ah
		bS = bO
		goto l
	}
	t = es
	goto bh
bi:
	aU = 2
	if t == 10 {
		H = aU
		goto b
	}
	if t&1 != 0 {
		goto bl
	}
	if t == 0 {
		H = aU
		goto b
	}
	if t&2 != 0 {
		H = aU
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(t)))
	if ev&31 != 10 {
		goto bm
	}
	bP = t
bn:
	bQ = bP
	goto bj
bl:
	aV = t
	goto f
bm:
	bP = 2
	goto bn
bk:
	aV = H
	goto f
J:
	ai = P
	goto K
L:
	if ai != 0 {
		bW = u
		R = ai
		goto P
	}
	bV = 0
	aW = base.B2i32(u&1 == bV)
	if aW != bV {
		aj = aW
		goto M
	}
	v = u >> 1
	av = aW
	aw = h
	goto e
N:
	m.StepsLeft = b - 1
	eK = Fn5900(m, u)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		i = u
		j = aj
		k = h
		l = e
		n = g
		o = c
		p = 2
		goto a
	}
	aX = eK
	goto O
Q:
	ak = bW
	goto R
S:
	aY = 0
	eP = m.G1
	if eP == 2 {
		goto bo
	}
	al = ak
	bY = aY
bp:
	eW = m.G1
	if eW == 2 {
		goto bq
	}
	bZ = aY
br:
	e3 = m.G1
	if e3 == 0 {
		goto bs
	}
	x = bY
	b1 = aY
bt:
	e4 = m.G1
	if e4 == 0 {
		goto bu
	}
bv:
	e6 = m.G1
	b2 = 0
	if base.B2i32(e6 == b2)|base.B2i32(bZ == b2) != 0 {
		goto bw
	}
	aZ = x
bx:
	e9 = m.G1
	if e9 == 0 {
		goto by
	}
bz:
	b3 = aZ
bA:
	fa = m.G1
	if fa == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fk = m.G1
	if fk == 1 {
		i = ak
		j = R
		k = h
		l = e
		n = g
		o = c
		p = 3
		goto a
	}
	b6 = b5
	goto T
bo:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 8
	eT = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(bX)))
	eV = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	al = eU
	bY = eV
	goto bp
bC:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = 0
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = al
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = x
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 8
	b5 = 0
	goto m
bq:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bZ = e2
	goto br
bs:
	b0 = *(*int32)(unsafe.Add(a, uint32(al)))
	x = b0
	b1 = base.B2i32(b0 == 0)
	goto bt
bu:
	if b1 != 0 {
		goto n
	}
	if x&3 != 0 {
		goto n
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if e5&31 == 5 {
		b3 = x
		goto bA
	}
n:
	goto bv
bw:
	m.StepsLeft = b - 1
	e7 = Fn6093(m, x, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto bC
	}
	aZ = e7
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(al))) = aZ
	goto bz
bB:
	b5 = b3
	goto m
U:
	am = b6
	goto V
W:
	an = 0
	fn = m.G1
	if fn == 2 {
		goto bD
	}
	S = am
	b7 = an
	b8 = an
bE:
	fv = m.G1
	if fv == 2 {
		goto bF
	}
	T = an
bG:
	fC = m.G1
	if fC == 0 {
		goto bH
	}
	y = b7
	cb = an
	U = b8
bI:
	fE = m.G1
	if fE == 0 {
		goto bJ
	}
bK:
	fG = m.G1
	cc = 0
	if base.B2i32(fG == cc)|base.B2i32(T == cc) != 0 {
		goto bL
	}
	a1 = y
bM:
	fJ = m.G1
	if fJ == 0 {
		goto bN
	}
bO:
	ao = a1
bP:
	fK = m.G1
	if fK != 0 {
		goto bQ
	}
	V = U + 12
bR:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(T == 1) != 0 {
		goto bS
	}
	ap = ao
bT:
	fO = m.G1
	if fO == 0 {
		goto bU
	}
	aq = ap
bV:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(T == 2) != 0 {
		goto bW
	}
bX:
	fS = m.G1
	if fS == 0 {
		goto bY
	}
	a2 = aq
bZ:
	fT = m.G1
	if fT == 0 {
		goto b0
	}
	a3 = a2
b1:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(T == 3) != 0 {
		goto b2
	}
b3:
	fW = m.G1
	if fW == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f6 = m.G1
	if f6 == 1 {
		i = am
		j = R
		k = h
		l = e
		n = g
		o = c
		p = 4
		goto a
	}
	au = cf
	goto X
bD:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 12
	fr = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(a0)))
	ft = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	S = fs
	b7 = ft
	b8 = fu
	goto bE
d:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = at
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ar
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = U
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 12
	cf = 0
	goto o
bF:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	T = fB
	goto bG
bH:
	fD = m.G0
	b9 = fD - 16
	m.G0 = b9
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	y = ca
	cb = base.B2i32(ca == 0)
	U = b9
	goto bI
bJ:
	if cb != 0 {
		goto p
	}
	if y&3 != 0 {
		goto p
	}
	fF = *(*int32)(unsafe.Add(a, uint32(y)))
	if fF&31 == 5 {
		ao = y
		goto bP
	}
p:
	goto bK
bL:
	m.StepsLeft = b - 1
	fH = Fn6093(m, y, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		ar = S
		as = y
		at = 0
		goto d
	}
	a1 = fH
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(S))) = a1
	goto bO
bQ:
	V = S
	goto bR
bS:
	m.StepsLeft = b - 1
	fM = Fn7613(m, ao, V)
	a = m.M
	b = m.StepsLeft
	cd = 1
	fN = m.G1
	if fN == cd {
		ar = V
		as = ao
		at = cd
		goto d
	}
	ap = fM
	goto bT
bU:
	if ap != 0 {
		a2 = ap
		goto bZ
	}
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	fP = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if fP != 0 {
		a3 = ce
		goto b1
	}
	aq = ce
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn3992(m, aq, 16867886, 0)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		ar = V
		as = aq
		at = 2
		goto d
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	m.G0 = U + 16
	cf = a2
	goto o
b2:
	m.StepsLeft = b - 1
	Fn3992(m, a3, 16831842, 0)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		ar = V
		as = a3
		at = 3
		goto d
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	f8 = Fn5062(m, au)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		i = au
		j = R
		k = h
		l = e
		n = g
		o = c
		p = 5
		goto a
	}
	I = f8
	goto Z
aa:
	cg = I << 4
	ch = cg & 16384
	ci = I<<5&4096 | (cg&32768 | int32(uint32(I)>>6)&1) | ch
	gb = *(*int32)(unsafe.Add(a, uint32(I&3<<2)+uint32(_consts[70])))
	cj = ci | gb
	ck = ci
	cl = ch
	goto ab
ac:
	ax = base.B2i32(c == 2)
	ay = 438
	goto ad
ae:
	if ax != 0 {
		a7 = ax
		z = ay
		goto g
	}
	cm = 0
	a5 = base.B2i32(c&1 == cm)
	if a5 != cm {
		a6 = a5
		goto af
	}
	a7 = a5
	z = c >> 1
	goto g
ag:
	gf = m.G1
	if gf == 2 {
		goto b5
	}
	az = c
b6:
	gm = m.G1
	gn = m.G1
	if gn == 2 {
		goto b7
	}
	cn = 0
b8:
	if base.B2i32(gm == 0)|base.B2i32(cn == 0) != 0 {
		goto b9
	}
	cp = az
ca:
	gx = m.G1
	if gx == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gI = m.G1
	if gI == 1 {
		i = v
		j = a6
		k = ay
		l = e
		n = g
		o = c
		p = 6
		goto a
	}
	cs = cr
	goto ah
b5:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	az = gl
	goto b6
cc:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = co
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	cq = 4
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + cq
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = az
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + cq
	cr = 0
	goto q
b7:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cn = gu
	goto b8
b9:
	co = 0
	m.StepsLeft = b - 1
	gv = Fn5925(m, az, co)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto cc
	}
	cp = gv
	goto ca
cb:
	cr = cp
	goto q
ai:
	gK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = gK
	goto aj
ak:
	ct = 0
	gM = m.G1
	if gM == 2 {
		goto cd
	}
	A = aA
	cv = ct
ce:
	gT = m.G1
	if gT == 2 {
		goto cf
	}
	cw = ct
cg:
	g0 = m.G1
	if g0 == 0 {
		goto ch
	}
	a8 = cv
ci:
	g2 = m.G1
	if g2 == 0 {
		goto cj
	}
	a9 = a8
ck:
	g4 = m.G1
	cx = 0
	if base.B2i32(g4 == cx)|base.B2i32(cw == cx) != 0 {
		goto cl
	}
	cz = A
cm:
	cA = cz
cn:
	g7 = m.G1
	if g7 == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hh = m.G1
	if hh == 1 {
		i = v
		j = aA
		k = z
		l = e
		n = g
		o = c
		p = 7
		goto a
	}
	W = cC
	goto al
cd:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 8
	gQ = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(cu)))
	gS = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	A = gR
	cv = gS
	goto ce
cp:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = 0
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = A
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = a9
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 8
	cC = 0
	goto r
cf:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	cw = gZ
	goto cg
ch:
	g1 = *(*int32)(unsafe.Add(a, uint32(A)))
	a8 = base.B2i32(g1&18432 == 2048)
	goto ci
cj:
	if a8 != 0 {
		cA = A
		goto cn
	}
	m.StepsLeft = b - 1
	g3 = Fn6056(m, A)
	a = m.M
	b = m.StepsLeft
	a9 = g3
	goto ck
cl:
	cy = 1
	m.StepsLeft = b - 1
	g5 = Fn7531(m, a9, A, cy)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == cy {
		goto cp
	}
	cz = g5
	goto cm
co:
	cC = cA
	goto r
am:
	cD = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(cD))) = W
	hj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = hj
	goto an
ao:
	m.StepsLeft = b - 1
	hl = Fn5096(m, J, v, z)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		i = v
		j = J
		k = z
		l = e
		n = W
		o = c
		p = 8
		goto a
	}
	K = hl
	goto ap
aq:
	cE = J
	goto ar
as:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(f == 9) != 0 {
		goto cq
	}
	cO = K
cr:
	bf = cO
	goto at
cq:
	ba = 0
	hq = m.G1
	if hq == 2 {
		goto cs
	}
	X = K
	cF = ba
	cG = ba
ct:
	hy = m.G1
	if hy == 2 {
		goto cu
	}
	cH = ba
cv:
	hF = m.G1
	if hF == 0 {
		goto cw
	}
	aB = cF
	aC = cG
cx:
	hH = m.G1
	cJ = 0
	if base.B2i32(hH == cJ)|base.B2i32(cH == cJ) != 0 {
		goto cy
	}
	B = aB
cz:
	hK = m.G1
	if hK == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hV = m.G1
	if hV == 1 {
		i = K
		j = J
		k = z
		l = e
		n = W
		o = c
		p = 9
		goto a
	}
	cO = cN
	goto cr
cs:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 12
	hu = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(bb)))
	hw = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	X = hv
	cF = hw
	cG = hx
	goto ct
cB:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = 0
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(be))) = X
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = aC
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 12
	cN = 0
	goto s
cu:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	cH = hE
	goto cv
cw:
	cI = X >> 31
	hG = *(*int32)(unsafe.Add(a, _consts[43]))
	aB = hG
	aC = cI ^ X - cI
	goto cx
cy:
	bc = 1
	m.StepsLeft = b - 1
	hI = Fn3251(m, aB, bc, bc)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == bc {
		goto cB
	}
	B = hI
	goto cz
cA:
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if bd&16384 != 0 {
		goto cC
	}
	hL = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = aC
	cL = bd
	cM = 1
cD:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = cM
	if X < 0 {
		goto cE
	}
cF:
	cN = B
	goto s
cC:
	cK = bd&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(B))) = cK
	cL = cK
	cM = aC
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(B))) = cL & -8193
	goto cF
au:
	m.G0 = d + 16
	m.StepsLeft = b
	return bf
av:
	cQ = 1
	m.StepsLeft = b - 1
	Fn8600(m, aD, cQ, 3)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == cQ {
		i = aD
		j = bg
		k = bh
		l = bi
		n = bj
		o = bk
		p = 10
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bw = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[71])))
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
	bA = Fn7564(m, w, 17968951, H)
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
	bJ = Fn7564(m, u, J, Z)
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
	bQ = Fn7564(m, K, z, A)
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
	bZ = Fn7564(m, C, E, aU)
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
	b2 = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[72])))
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
	co = *(*int32)(unsafe.Add(a, _consts[43]))
	T = co
	goto ai
aj:
	ah = 1
	m.StepsLeft = c - 1
	cq = Fn3251(m, T, ah, ah)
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
	cF = Fn3076(m, Q, ai)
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
func Fn5515(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bU = Fn7681(m, O, ag, N)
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
	b0 = Fn7540(m, F)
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
	ch = Fn5416(m, B, P, Q, 13, aj, c)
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
	Fn6629(m, T)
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
	Fn4466(m, B, f)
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
	cT = Fn5540(m, U, j)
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
	c0 = Fn7525(m, V)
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
	c7 = Fn5416(m, A, X, W, 7, aY, I)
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
	Fn4466(m, A, y)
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
	dj = Fn5416(m, B, aa, az, 41, a6, ay)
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
func Fn5523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cU = *(*int32)(unsafe.Add(a, _consts[43]))
	X = cU
	goto ag
ah:
	aq = 1
	m.StepsLeft = b - 1
	cW = Fn3251(m, X, aq, aq)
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
	ds = *(*int32)(unsafe.Add(a, _consts[43]))
	aa = ds
	goto as
at:
	ar = 1
	m.StepsLeft = b - 1
	du = Fn3251(m, aa, ar, ar)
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
	d1 = *(*int32)(unsafe.Add(a, _consts[43]))
	ab = d1
	ac = bx ^ O - bx
	goto aG
aH:
	au = 1
	m.StepsLeft = b - 1
	d3 = Fn3251(m, ab, au, au)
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
	ej = Fn3064(m, 4, r)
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
	es = *(*int32)(unsafe.Add(a, uint32(E)+4))
	et = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(E)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c = er
	bF = es
	bG = ew
	ad = et
	ax = eu
	ae = ev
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
	eJ = Fn4612(m, ah, P, 4, ag)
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
	eN = Fn6076(m, c)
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
	e9 = Fn4759(m, v, f)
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
	fe = Fn5545(m, J, an, v, f)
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
	fw = *(*int32)(unsafe.Add(a, _consts[17]))
	al = fw
	goto bn
bo:
	m.StepsLeft = b - 1
	fy = Fn4462(m, al, 8, 40)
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
	fO = Fn3076(m, R, t)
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
func Fn5559(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, bm, bn, bo, bp, bq, K, br, bs, bt, d, f, ao, bu, bv, bw int32
	var bx, by, bz, bA, L, bB, k, bC, N, bD, bE, ap, v, bF, O, aq int32
	var bG, bH, P, ar, bI, bJ, Q, as, bK, bL, at, w, bM, R, x, bN int32
	var c, i, bO, au, bP, bQ, av, aw, bR, bS, ax, bT, ay, bU, az, bV int32
	var bW, S, aA, aB, bX, aC, bY, bZ, aD, b0, b1, T, b2, U, V, W int32
	var aE, b3, b4, b5, b6, y, z, X, b7, aF, Y, b8, b9, ca, cb, cc int32
	var Z, cd, ce, cf, aa, aG, ab, cg, ch, ci, cj, ck, cl, cm, l, cn int32
	var co, n, A, ac, cp, aH, aI, cq, cr, o, cs, p, ct, ad, ae, cu int32
	var aJ, cv, cw, j, cx, cy, cz, cA, cB, q, cC, cD, cE, aK, cF, B int32
	var C, D, cG, cH, cI, cJ, cK, cL, af, cM, cN, cO, aL, cP, E, cQ int32
	var cR, aM, cS, aN, cT, F, r, aO, cU, aP, cV, cW, ag, cX, cY, ah int32
	var cZ, aQ, c0, c1, G, s, aR, c2, aS, c3, c4, H, aT, c5, aU, c6 int32
	var c7, I, t, aV, c8, aW, c9, da, ai, aX, db, aY, dc, dd, g, e int32
	var h, de, aZ, df, a0, dg, dh, a1, aj, ak, a2, di, dj, a3, al, a4 int32
	var a5, a6, dk, a7, dl, dm, a8, u, dn, a9, J, do, ba, bb, dp, dq int32
	var dr, ds, dt, du, am, dv, dw, dx int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	an = 0
	bm = m.G1
	if bm == 2 {
		goto m
	}
	d = l0
	f = l1
	ao = an
n:
	bu = m.G1
	if bu == 2 {
		goto o
	}
	L = an
p:
	bB = m.G1
	if bB == 0 {
		goto q
	}
	c = f
	i = ao
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	y = d
	z = c
	X = i
t:
	b7 = m.G1
	aF = 0
	if base.B2i32(b7 == aF)|base.B2i32(L == aF) != 0 {
		goto u
	}
	E = z
v:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(L == 1) != 0 {
		goto w
	}
	aN = y
x:
	cT = m.G1
	if cT == 0 {
		goto y
	}
	F = aN
	r = E
	aO = X
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	G = F
	s = r
	aR = aO
B:
	c2 = m.G1
	if c2 == 0 {
		goto C
	}
	I = G
	t = s
	aV = aR
D:
	c8 = m.G1
	if c8 == 0 {
		goto E
	}
	g = I
	e = t
	h = aV
a:
	de = m.G1
	if de == 0 {
		goto F
	}
	a8 = h
G:
	u = a8
b:
	dn = m.G1
	if dn != 0 {
		goto H
	}
	a9 = 1
I:
	J = a9
d:
	do = m.G1
	if do == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 12
	bq = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	bs = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d = br
	f = bt
	ao = bs
	goto n
f:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bb
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(am))) = y
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = X
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	m.StepsLeft = b
	return 0
o:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	L = bA
	goto p
q:
	k = 0
	bC = m.G0
	N = bC - 16
	if f == k {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if bD&31 != 20 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f+16)))
	x = bE
g:
	bN = *(*int32)(unsafe.Add(a, uint32(x+12)))
	c = x
	i = bN - 4
	goto r
e:
	if 44799 < uint32(f) {
		goto K
	}
	ap = 8
L:
	v = int32(uint32(f) >> (uint(ap) % 32))
	if v == 0 {
		R = k
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(bF) <= uint32(v) {
		R = k
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = O
	aq = O + 20
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if bG&1 == 0 {
		goto M
	}
	P = aq
N:
	ar = int32(uint32(v) >> 9)
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(bI) <= uint32(ar) {
		w = k
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(bJ+ar<<2)))
	if Q == 0 {
		w = k
		goto i
	}
	as = Q + 20
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(Q+16))))
	if bK&1 != 0 {
		goto O
	}
	bL = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bL
P:
	w = at + v&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = N + 12
	if w == 0 {
		goto Q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(w+4)))
	R = bM
h:
	x = R
	goto g
K:
	ap = 12
	goto L
M:
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	P = bH
	goto N
O:
	at = as
	goto P
Q:
	x = 0
	goto g
s:
	switch i {
	case 0:
		goto R
	default:
		g = d
		e = c
		h = i
		goto a
	case 3:
		F = d
		r = c
		aO = i
		goto z
	case 5:
	case 8:
		goto S
	case 11:
		I = d
		t = c
		aV = i
		goto D
	case 14:
		G = d
		s = c
		aR = i
		goto B
	}
	aD = c + 16
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b0&32 != 0 {
		goto T
	}
	T = aD
U:
	be = *(*int64)(unsafe.Add(a, uint32(T)))
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(T+8))))
	b2 = base.B2i32(be^7165064701932827509|(bf^107) != 0)
	if be^7165064701932827509|(bf^107) != 0 {
		g = d
		e = c
		h = b2
		goto a
	}
	U = 1
	V = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bg = *(*int64)(unsafe.Add(a, uint32(V+16)))
	if bg&1 == 0 {
		goto V
	}
	W = V + 17
W:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if aE&4096 != 0 {
		J = U
		goto d
	}
	b3 = aE | 4096
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(b3)
	b4 = *(*int32)(unsafe.Add(a, _consts[73]))
	b5 = *(*int32)(unsafe.Add(a, _consts[74]))
	if int32(uint32(b5)>>4)&1 == 0 {
		J = U
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(V+32)))
	y = b4 + 692
	z = b6
	X = U
	goto t
S:
	az = c + 16
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bV&32 != 0 {
		goto X
	}
	S = az
Y:
	bc = *(*int64)(unsafe.Add(a, uint32(S)))
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(S+8))))
	aA = base.B2i32(bc^7088495863393971817|(bd^1801678700) != 0)
	if bc^7088495863393971817|(bd^1801678700) != 0 {
		g = d
		e = c
		h = aA
		goto a
	}
	aB = 4
	bX = *(*int32)(unsafe.Add(a, uint32(d+aB)))
	aC = bX + 85
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bZ = bY | aB
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bZ)
	u = aA
	goto b
R:
	au = c + 16
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bP&32 != 0 {
		goto Z
	}
	av = au
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	bR = base.B2i32(aw != 1717658988)
	if aw != 1717658988 {
		g = d
		e = c
		h = bR
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ax = bS + 85
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ay = 1
	bU = bT | ay
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bU)
	m.StepsLeft = b
	return ay
Z:
	bQ = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bQ
	goto aa
X:
	bW = *(*int32)(unsafe.Add(a, uint32(az)))
	S = bW
	goto Y
T:
	b1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	T = b1
	goto U
V:
	W = base.I32_wrap_i64(bg)
	goto W
u:
	Y = 0
	b8 = m.G1
	if b8 == 2 {
		goto ab
	}
	aa = z
	aG = Y
	ab = Y
ac:
	cg = m.G1
	if cg == 2 {
		goto ad
	}
	l = Y
ae:
	cn = m.G1
	if cn == 0 {
		goto af
	}
	A = aa
	ac = aG
ag:
	cp = m.G1
	aH = 0
	if base.B2i32(cp == aH)|base.B2i32(l == aH) != 0 {
		goto ah
	}
	o = A
ai:
	cs = m.G1
	if cs != 0 {
		goto aj
	}
	p = base.B2i32(o&1 == 0)
ak:
	ct = m.G1
	if ct == 0 {
		goto al
	}
	ae = o
am:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(l == 1) != 0 {
		goto an
	}
ao:
	cw = m.G1
	if cw == 0 {
		goto ap
	}
	j = ae
aq:
	cx = m.G1
	if cx == 0 {
		goto ar
	}
as:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(l == 2) != 0 {
		goto at
	}
au:
	cB = m.G1
	if cB == 0 {
		goto av
	}
	q = j
j:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(l == 3) != 0 {
		goto aw
	}
	aK = q
ax:
	cF = m.G1
	if cF == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cP = m.G1
	if cP == 1 {
		ba = z
		bb = 0
		goto f
	}
	E = aL
	goto v
ab:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 12
	cc = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(Z)))
	ce = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = cd
	aG = cf
	ab = ce
	goto ac
c:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = D
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(af))) = B
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = C
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	aL = 0
	goto k
ad:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	l = cm
	goto ae
af:
	co = m.G0
	n = co - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	A = n + 8 | 1
	ac = n
	goto ag
ah:
	aI = 0
	m.StepsLeft = b - 1
	cq = Fn7512(m, 18690632, A, aI)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		B = A
		C = ab
		D = aI
		goto c
	}
	o = cq
	goto ai
aj:
	p = ab
	goto ak
al:
	if p != 0 {
		j = o
		goto aq
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o&-2)))
	if ad&255 == 14 {
		q = ad
		goto j
	}
	ae = ad
	goto am
an:
	m.StepsLeft = b - 1
	Fn4012(m, 16846957, 0)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cv = m.G1
	if cv == aJ {
		B = ae
		C = p
		D = aJ
		goto c
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if j == 0 {
		goto l
	}
	if j&2 != 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if cy&31 == 20 {
		q = j
		goto j
	}
l:
	goto as
at:
	m.StepsLeft = b - 1
	Fn4012(m, 16846957, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		B = j
		C = p
		D = 2
		goto c
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	cD = Fn7931(m, q)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		B = q
		C = p
		D = 3
		goto c
	}
	aK = cD
	goto ax
ay:
	m.G0 = ac + 16
	aL = aK
	goto k
w:
	m.StepsLeft = b - 1
	cR = Fn7499(m, y, E)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cS = m.G1
	if cS == aM {
		ba = E
		bb = aM
		goto f
	}
	aN = cR
	goto x
y:
	m.StepsLeft = b
	return 1
A:
	aP = r + 16
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if cV&32 != 0 {
		goto az
	}
	ag = aP
aA:
	cX = *(*int32)(unsafe.Add(a, uint32(ag+3)))
	cY = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = cX ^ 1701011826 | (cY ^ 1920229219)
	if ah != 0 {
		g = F
		e = r
		h = ah
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aQ = cZ + 85
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	c1 = c0 | 8
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(c1)
	u = ah
	goto b
az:
	cW = *(*int32)(unsafe.Add(a, uint32(aP)))
	ag = cW
	goto aA
C:
	aS = s + 16
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if c3&32 != 0 {
		goto aB
	}
	H = aS
aC:
	bh = *(*int64)(unsafe.Add(a, uint32(H)))
	bi = *(*int64)(unsafe.Add(a, uint32(H+8)))
	bj = int64(*(*uint16)(unsafe.Add(a, uint32(H+16))))
	aT = base.B2i32(bh^6878251652255869303|(bi^8103508940177043049)|(bj^29556) != 0)
	if bh^6878251652255869303|(bi^8103508940177043049)|(bj^29556) != 0 {
		g = G
		e = s
		h = aT
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	aU = c5 + 85
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	c7 = c6 | 16
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(c7)
	u = aT
	goto b
aB:
	c4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	H = c4
	goto aC
E:
	aW = t + 16
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if c9&32 != 0 {
		goto aD
	}
	ai = aW
aE:
	bk = *(*int64)(unsafe.Add(a, uint32(ai)))
	bl = *(*int64)(unsafe.Add(a, uint32(ai+7)))
	aX = base.B2i32(bk^8457604405161386339|(bl^8678263169046901621) != 0)
	if bk^8457604405161386339|(bl^8678263169046901621) != 0 {
		g = I
		e = t
		h = aX
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aY = db + 85
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	dd = dc | 32
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(dd)
	u = aX
	goto b
aD:
	da = *(*int32)(unsafe.Add(a, uint32(aW)))
	ai = da
	goto aE
F:
	aZ = 0
	df = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if df == 13 {
		goto aF
	}
	a6 = 0
aG:
	if a6 == 0 {
		J = aZ
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a7 = dk + 85
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	dm = dl | 64
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(dm)
	a8 = aZ
	goto G
aF:
	a0 = e + 16
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dg&32 != 0 {
		goto aH
	}
	a1 = a0
aI:
	aj = a1
	ak = 16876196
	a2 = 13
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	a3 = di - dj
	if a3 != 0 {
		a5 = a3
		goto aK
	}
	al = 1
	a4 = a2 - al
	if a4 != 0 {
		aj = aj + al
		ak = ak + al
		a2 = a4
		goto aJ
	}
	a5 = 0
aK:
	a6 = base.B2i32(a5 == 0)
	goto aG
aH:
	dh = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = dh
	goto aI
H:
	a9 = u
	goto I
J:
	m.StepsLeft = b
	return J
}
func Fn5827(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, by, bz, bA, bB, bC, j, bD, bE, bF, bG, k, w, aK, aL, bH int32
	var bI, bJ, bK, bL, bM, bN, f, bO, bP, aM, d, F, bQ, ak, aN, al int32
	var bR, aO, aP, bS, bT, e, bU, bV, z, G, bW, aQ, bX, bY, x, bZ int32
	var b0, b1, aR, aS, H, I, aT, J, A, b2, K, b3, b4, b5, b6, B int32
	var aU, b7, L, b8, b9, ca, cb, cc, N, cd, ce, cf, aV, aW, aX, cg int32
	var ch, ci, cj, ck, cl, cm, am, cn, co, an, aY, cp, O, P, ao, cq int32
	var aZ, cr, cs, g, ct, ap, cu, cv, cw, a0, cx, cy, a1, a2, a3, cz int32
	var cA, cB, cC, cD, cE, Q, cF, cG, cH, a4, cI, aq, cJ, a5, cK, a6 int32
	var a7, R, S, T, cL, U, cM, cN, cO, cP, cQ, V, cR, cS, cT, a8 int32
	var a9, ba, cU, cV, cW, cX, cY, cZ, c0, ar, c1, c2, as, bb, c3, W int32
	var X, at, c4, bc, c5, c6, h, c7, au, c8, c9, da, bd, db, dc, be int32
	var bf, bg, dd, de, df, dg, dh, di, Y, dj, dk, dl, bh, dm, av, dn int32
	var Z, aw, ax, do, aa, dp, dq, dr, ds, dt, ab, du, dv, dw, bi, bj int32
	var bk, dx, dy, dz, dA, dB, dC, dD, ay, dE, dF, az, bl, dG, ac, ad int32
	var aA, dH, bm, dI, dJ, i, dK, aB, dL, dM, dN, bn, dO, dP, bo, bp int32
	var bq, dQ, dR, dS, dT, dU, dV, ae, dW, dX, dY, br, dZ, bs, aC, d0 int32
	var l, n, o, p, d1, d2, d3, d4, d5, d6, q, d7, d8, d9 int32
	var aD, ea, eb, ec, C, y, r, ed, s, ee, c, bt, bu, bv, ef, bw float64
	var eg, aE, af, eh, D, ei, aF, ej, bx, ag, ah, E, ek, aG, aH, aI float64
	var ai, el, aJ, t, u, v float64
	aj = 0
	aD = float64(0)
	by = m.G1
	if by == 2 {
		goto n
	}
	k = l0
	w = l1
	aK = aj
	aL = aj
	C = aD
	y = aD
	r = aD
o:
	bH = m.G1
	if bH == 2 {
		goto p
	}
	f = aj
q:
	bO = m.G1
	if bO == 0 {
		goto r
	}
	d = aK
	F = aL
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	al = F
u:
	bR = m.G1
	aO = 0
	if base.B2i32(bR == aO)|base.B2i32(f == aO) != 0 {
		goto v
	}
w:
	bT = m.G1
	if bT == 0 {
		goto x
	}
	e = al
y:
	bU = m.G1
	if bU == 0 {
		goto z
	}
	z = k
	G = w
A:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	s = C
C:
	bY = m.G1
	if bY != 0 {
		goto D
	}
	x = d + 8
E:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	c = y
G:
	b1 = m.G1
	if b1 == 0 {
		goto H
	}
	aT = z
	J = x
	A = e
	aE = s
	af = c
I:
	b2 = m.G1
	if b2 != 0 {
		goto J
	}
	K = d + 12
K:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
	D = aE
M:
	b5 = m.G1
	b6 = m.G1
	if b6 != 0 {
		goto N
	}
	B = base.F64_ne(D, float64(0))
O:
	if B != 0 {
		goto P
	}
	aU = 1
Q:
	if aU != 0 {
		goto R
	}
	a5 = B
S:
	cK = m.G1
	if cK != 0 {
		goto T
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	ej = Fn9783(m, D)
	a = m.M
	b = m.StepsLeft
	a7 = a6
	bx = base.F64_add(base.F64_mul(base.F64_convert_i32_u(a6), float64(0.6931471805599453)), ej)
U:
	R = a7
	S = J
	T = A
	ag = af
	ah = r
	E = bx
e:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
	av = R
W:
	dn = m.G1
	if dn == 0 {
		aC = av
		goto f
	}
	Z = av
	aw = S
	ax = T
	aH = E
	aI = ag
	ai = ah
g:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
	bs = Z
Y:
	aC = bs
f:
	d0 = m.G1
	if d0 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 40
	bC = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	ea = *(*float64)(unsafe.Add(a, uint32(j)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eb = *(*float64)(unsafe.Add(a, uint32(j)+24))
	ec = *(*float64)(unsafe.Add(a, uint32(j)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = bD
	w = bG
	aK = bE
	aL = bF
	C = ea
	y = eb
	r = ec
	goto o
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = p
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = u
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = v
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 40
	m.StepsLeft = b
	return 0
p:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	f = bN
	goto q
r:
	bP = m.G0
	aM = bP - 16
	m.G0 = aM
	d = aM
	F = base.B2i32(k <= 0)
	goto s
t:
	if F != 0 {
		aN = F
		goto aa
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	switch k - 1 {
	case 0:
		aT = k
		J = w
		A = ak
		aE = C
		af = y
		goto I
	case 1:
		e = ak
		goto y
	default:
		aN = ak
	}
aa:
	al = aN
	goto u
v:
	aP = 1
	m.StepsLeft = b - 1
	Fn8600(m, k, aP, 2)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aP {
		l = k
		n = w
		o = al
		t = C
		u = y
		v = r
		p = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bV = *(*int32)(unsafe.Add(a, uint32(w+4)))
	z = bV
	G = d + 12
	goto A
B:
	m.StepsLeft = b - 1
	ed = Fn5828(m, e, G)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	bX = m.G1
	if bX == aQ {
		l = z
		n = G
		o = e
		t = C
		u = y
		v = r
		p = aQ
		goto a
	}
	s = ed
	goto C
D:
	x = G
	goto E
F:
	m.StepsLeft = b - 1
	ee = Fn5828(m, z, x)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		l = z
		n = x
		o = e
		t = s
		u = y
		v = r
		p = 2
		goto a
	}
	c = ee
	goto G
H:
	if base.F64_eq(s, float64(0)) != 0 {
		goto ab
	}
	bu = math.Float64frombits(uint64(0x8000000000000000))
	aS = base.F64_eq(c, float64(0))
	if aS != 0 {
		Z = aS
		aw = x
		ax = e
		aH = s
		aI = c
		ai = bu
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	bv = Fn9786(m, s)
	a = m.M
	b = m.StepsLeft
	if H|I != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	eg = Fn9786(m, c)
	a = m.M
	b = m.StepsLeft
	R = H
	S = I
	T = e
	ag = c
	ah = bu
	E = base.F64_div(bv, eg)
	goto e
ab:
	aR = base.F64_ne(c, float64(0))
	if aR != 0 {
		goto ad
	}
	bt = math.Float64frombits(uint64(0x7ff8000000000000))
ae:
	Z = aR
	aw = x
	ax = e
	aH = s
	aI = c
	ai = bt
	goto g
ad:
	bt = math.Float64frombits(uint64(0xfff0000000000000))
	goto ae
ac:
	m.StepsLeft = b - 1
	ef = Fn9786(m, c)
	a = m.M
	b = m.StepsLeft
	bw = base.F64_convert_i32_u(H)
	R = H
	S = I
	T = e
	ag = c
	ah = bw
	E = base.F64_div(base.F64_add(bv, base.F64_convert_i32_u(I)), base.F64_add(ef, bw))
	goto e
J:
	K = aT
	goto K
L:
	m.StepsLeft = b - 1
	eh = Fn5828(m, A, K)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		l = K
		n = J
		o = A
		t = aE
		u = af
		v = r
		p = 3
		goto a
	}
	D = eh
	goto M
N:
	B = K
	goto O
P:
	aU = b5
	goto Q
R:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 4) != 0 {
		goto af
	}
	aq = B
ag:
	cJ = m.G1
	if cJ == 0 {
		aC = aq
		goto f
	}
	a5 = aq
	goto S
af:
	L = 0
	b8 = m.G1
	if b8 == 2 {
		goto ah
	}
	aF = math.Float64frombits(uint64(0xfff0000000000000))
	aV = L
	aW = L
	aX = L
ai:
	cg = m.G1
	if cg == 2 {
		goto aj
	}
	am = L
ak:
	cn = m.G1
	if cn == 0 {
		goto al
	}
	O = aV
	P = aW
	ao = aX
am:
	cq = m.G1
	aZ = 0
	if base.B2i32(cq == aZ)|base.B2i32(am == aZ) != 0 {
		goto an
	}
	g = O
ao:
	ct = m.G1
	if ct == 0 {
		goto ap
	}
	ap = P
aq:
	cu = m.G1
	if cu == 0 {
		goto ar
	}
as:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(am == 1) != 0 {
		goto at
	}
b:
	cy = m.G1
	if cy == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cI = m.G1
	if cI == 1 {
		l = B
		n = J
		o = A
		t = D
		u = af
		v = r
		p = 4
		goto a
	}
	aq = a4
	goto ag
ah:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 20
	cc = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cc)))
	ei = *(*float64)(unsafe.Add(a, uint32(N)))
	cd = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(N)+8))
	aF = ei
	aV = cf
	aW = cd
	aX = ce
	goto ai
i:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = a3
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*float64)(unsafe.Add(a, uint32(Q))) = aF
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ao
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	a4 = 0
	goto h
aj:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	am = cm
	goto ak
al:
	co = m.G0
	an = co - 16
	m.G0 = an
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aY
	cp = *(*int32)(unsafe.Add(a, _consts[44]))
	O = aY
	P = cp
	ao = an
	goto am
an:
	m.StepsLeft = b - 1
	cr = Fn4461(m, O, P, 4, 20)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		a1 = O
		a2 = P
		a3 = 0
		goto i
	}
	g = cr
	goto ao
ap:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = aF
	ap = base.B2i32(g == 0)
	goto aq
ar:
	if ap != 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cv&8 != 0 {
		goto b
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn8430(m, g)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cx = m.G1
	if cx == a0 {
		a1 = g
		a2 = ap
		a3 = a0
		goto i
	}
	goto b
au:
	m.G0 = ao + 16
	a4 = g
	goto h
T:
	a7 = a5
	bx = D
	goto U
V:
	U = 0
	cM = m.G1
	if cM == 2 {
		goto av
	}
	aG = E
	a8 = U
	a9 = U
	ba = U
aw:
	cU = m.G1
	if cU == 2 {
		goto ax
	}
	ar = U
ay:
	c1 = m.G1
	if c1 == 0 {
		goto az
	}
	W = a8
	X = a9
	at = ba
aA:
	c4 = m.G1
	bc = 0
	if base.B2i32(c4 == bc)|base.B2i32(ar == bc) != 0 {
		goto aB
	}
	h = W
aC:
	c7 = m.G1
	if c7 == 0 {
		goto aD
	}
	au = X
aE:
	c8 = m.G1
	if c8 == 0 {
		goto aF
	}
aG:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ar == 1) != 0 {
		goto aH
	}
c:
	dc = m.G1
	if dc == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dm = m.G1
	if dm == 1 {
		l = R
		n = S
		o = T
		t = E
		u = ag
		v = ah
		p = 5
		goto a
	}
	av = bh
	goto W
av:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cQ)))
	ek = *(*float64)(unsafe.Add(a, uint32(V)))
	cR = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(V)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aG = ek
	a8 = cT
	a9 = cR
	ba = cS
	goto aw
k:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bg
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*float64)(unsafe.Add(a, uint32(Y))) = aG
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = at
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
	bh = 0
	goto j
ax:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ar = c0
	goto ay
az:
	c2 = m.G0
	as = c2 - 16
	m.G0 = as
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bb
	c3 = *(*int32)(unsafe.Add(a, _consts[44]))
	W = bb
	X = c3
	at = as
	goto aA
aB:
	m.StepsLeft = b - 1
	c5 = Fn4461(m, W, X, 4, 20)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		be = W
		bf = X
		bg = 0
		goto k
	}
	h = c5
	goto aC
aD:
	*(*float64)(unsafe.Add(a, uint32(h+12))) = aG
	au = base.B2i32(h == 0)
	goto aE
aF:
	if au != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if c9&8 != 0 {
		goto c
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn8430(m, h)
	a = m.M
	b = m.StepsLeft
	bd = 1
	db = m.G1
	if db == bd {
		be = h
		bf = au
		bg = bd
		goto k
	}
	goto c
aI:
	m.G0 = at + 16
	bh = h
	goto j
X:
	aa = 0
	dp = m.G1
	if dp == 2 {
		goto aJ
	}
	aJ = ai
	bi = aa
	bj = aa
	bk = aa
aK:
	dx = m.G1
	if dx == 2 {
		goto aL
	}
	ay = aa
aM:
	dE = m.G1
	if dE == 0 {
		goto aN
	}
	ac = bi
	ad = bj
	aA = bk
aO:
	dH = m.G1
	bm = 0
	if base.B2i32(dH == bm)|base.B2i32(ay == bm) != 0 {
		goto aP
	}
	i = ac
aQ:
	dK = m.G1
	if dK == 0 {
		goto aR
	}
	aB = ad
aS:
	dL = m.G1
	if dL == 0 {
		goto aT
	}
aU:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(ay == 1) != 0 {
		goto aV
	}
d:
	dP = m.G1
	if dP == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dZ = m.G1
	if dZ == 1 {
		l = Z
		n = aw
		o = ax
		t = aH
		u = aI
		v = ai
		p = 6
		goto a
	}
	bs = br
	goto Y
aJ:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 20
	dt = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dt)))
	el = *(*float64)(unsafe.Add(a, uint32(ab)))
	du = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	aJ = el
	bi = dw
	bj = du
	bk = dv
	goto aK
m:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bq
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*float64)(unsafe.Add(a, uint32(ae))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aA
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 20
	br = 0
	goto l
aL:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	ay = dD
	goto aM
aN:
	dF = m.G0
	az = dF - 16
	m.G0 = az
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bl
	dG = *(*int32)(unsafe.Add(a, _consts[44]))
	ac = bl
	ad = dG
	aA = az
	goto aO
aP:
	m.StepsLeft = b - 1
	dI = Fn4461(m, ac, ad, 4, 20)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bo = ac
		bp = ad
		bq = 0
		goto m
	}
	i = dI
	goto aQ
aR:
	*(*float64)(unsafe.Add(a, uint32(i+12))) = aJ
	aB = base.B2i32(i == 0)
	goto aS
aT:
	if aB != 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if dM&8 != 0 {
		goto d
	}
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn8430(m, i)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dO = m.G1
	if dO == bn {
		bo = i
		bp = aB
		bq = bn
		goto m
	}
	goto d
aW:
	m.G0 = aA + 16
	br = i
	goto l
Z:
	m.G0 = d + 16
	m.StepsLeft = b
	return aC
}
func Fn6008(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, c3, c4, t, q, c5, c6, am, c7, u, a5, a6, a7, a8, a9, ba float64
	var r, bb, d, an, e, bc, bd, be, z, F, G, H, I, J, bf, K float64
	var bg, bh, bi, L, ao, bj, bk, bl, bm, f, s, c8, ap, bn, bo, bp float64
	var bq, j, k float64
	var aq, c9, da, db, dc, dd, A, de, df, dg, v, h, br, dh, di, dj int32
	var dk, dl, dm, dn, i, do, dp, bs, ar, c, dq, bt, bu, dr, ds, bv int32
	var N, B, dt, bw, du, dv, dw, dx, C, dy, as, dz, dA, at, dB, au int32
	var O, dC, dD, dE, dF, dG, dH, bx, dI, P, dJ, dK, dL, dM, dN, dO int32
	var dP, av, dQ, by, dR, dS, dT, bz, bA, dU, bB, dV, dW, dX, bC, dY int32
	var dZ, d0, d1, d2, d3, bD, d4, d5, d6, d7, aw, bE, d8, ax, bF, Q int32
	var ay, d9, bG, bH, az, bI, bJ, bK, bL, aA, R, bM, bN, bO, aB, S int32
	var bP, bQ, aC, bR, bS, T, aD, bT, bU, aE, bV, bW, aF, bX, bY, bZ int32
	var aG, ea, U, eb, ec, b0, b1, b2, aH, ed, b3, ee, ef, eg, eh, ei int32
	var b4, ej, aI, ek, el, em, en, eo, ep, eq, aJ, er, b5, es, et, V int32
	var eu, ev, b6, ew, b7, ex, b8, b9, ey, ez, eA, eB, eC, eD, ca, eE int32
	var eF, eG, cb, eH, cc, cd, aK, eI, ce, eJ, W, X, eK, aL, eL, eM int32
	var eN, eO, eP, w, eQ, eR, eS, eT, eU, eV, aM, Y, Z, aa, cf, cg int32
	var eW, eX, eY, eZ, e0, e1, e2, aN, e3, e4, aO, ch, e5, e6, e7, ab int32
	var ac, aP, e8, ci, cj, e9, fa, l, fb, fc, ck, ad, ae, aQ, fd, cl int32
	var cm, cn, fe, co, cp, cq, cr, ff, cs, fg, fh, ct, cu, cv, cw, fi int32
	var fj, fk, fl, fm, fn, x, fo, fp, fq, cx, fr, g, fs, af, ft, cy int32
	var fu, aR, aS, fv, fw, ag, fx, fy, ah, fz, cz, fA, fB, fC, fD, fE int32
	var cA, fF, fG, ai, cB, fH, fI, fJ, fK, fL, fM, fN, cC, fO, fP, aj int32
	var ak, fQ, cD, fR, fS, cE, fT, fU, fV, fW, fX, fY, fZ, cF, f0, f1 int32
	var f2, cG, f3, cH, cI, aT, f4, cJ, cK, f5, cL, f6, f7, f8, f9, ga int32
	var gb, gc, cM, gd, ge, gf, gg, gh, gi, gj, cN, gk, gl, aU, gm, cO int32
	var cP, gn, gp, gq, gr, gs, gt, gu, cQ, gv, gw, gx, gy, gz, gA, gB int32
	var n, o, p, gC, gD, gE, gF, gG, gH, D, gI, gJ, gK int32
	var E, aV, y, cR, cS, cT, cU, aW, cV, cW, cX, aX, aY, aZ, cY, cZ int64
	var a0, a1, al, a2, c0, a3, c1, c2 int64
	a4 = float64(0)
	aq = 0
	c9 = m.G1
	if c9 == 2 {
		goto s
	}
	v = l0
	h = l1
	t = a4
	q = a4
	br = aq
t:
	dh = m.G1
	if dh == 2 {
		goto u
	}
	i = aq
v:
	do = m.G1
	if do == 0 {
		goto w
	}
	ar = aq
	c = br
x:
	dq = m.G1
	if dq == 0 {
		goto y
	}
	bu = ar
z:
	dr = m.G1
	if dr == 0 {
		goto A
	}
	N = v
	B = h
B:
	dt = m.G1
	bw = 0
	if base.B2i32(dt == bw)|base.B2i32(i == bw) != 0 {
		goto C
	}
D:
	dv = m.G1
	if dv == 0 {
		goto E
	}
	C = N
F:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(i == 1) != 0 {
		goto G
	}
	at = B
H:
	dB = m.G1
	if dB == 0 {
		cI = C
		aT = at
		bn = t
		bo = q
		goto I
	}
	au = C
	O = at
J:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
	ba = t
L:
	aw = au
	bE = O
	r = ba
M:
	d8 = m.G1
	if d8 == 0 {
		goto N
	}
	bF = bE
	bb = q
O:
	Q = aw
	ay = bF
	d = r
	an = bb
P:
	d9 = m.G1
	if d9 == 0 {
		goto Q
	}
	bX = Q
	bY = ay
	bl = d
	bm = an
R:
	bZ = bX
	aG = bY
	f = bl
	s = bm
S:
	ea = m.G1
	if ea != 0 {
		goto T
	}
	U = base.B2i32(base.F64_lt(f, float64(1.073741824e+09)) == 0)
U:
	eb = m.G1
	if eb == 0 {
		goto V
	}
	aH = U
W:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(i == 3) != 0 {
		goto X
	}
	cc = aG
Y:
	cd = aH
	aK = cc
Z:
	eI = m.G1
	if eI == 0 {
		goto aa
	}
	W = cd
	X = aK
ab:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(i == 4) != 0 {
		goto ac
	}
	g = X
ad:
	fs = m.G1
	if fs == 0 {
		goto ae
	}
	af = W
af:
	ft = m.G1
	if ft == 0 {
		goto ag
	}
	aS = af
ah:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(i == 5) != 0 {
		goto ai
	}
aj:
	ag = aS
c:
	fx = m.G1
	if fx == 0 {
		goto ak
	}
	ah = ag
al:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(i == 6) != 0 {
		goto am
	}
	cH = g
an:
	cI = ah
	aT = cH
	bn = f
	bo = s
I:
	f4 = m.G1
	if f4 == 0 {
		goto ao
	}
	cJ = cI
	cK = aT
	bp = bn
	bq = bo
ap:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(i == 7) != 0 {
		goto aq
	}
ar:
	gB = m.G1
	if gB == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 28
	dd = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(A)))
	c3 = *(*float64)(unsafe.Add(a, uint32(A)+8))
	df = *(*int32)(unsafe.Add(a, uint32(A)+16))
	c4 = *(*float64)(unsafe.Add(a, uint32(A)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	v = de
	h = dg
	t = c3
	q = c4
	br = df
	goto t
a:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = p
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = o
	*(*float64)(unsafe.Add(a, uint32(D)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = c
	*(*float64)(unsafe.Add(a, uint32(D)+20)) = k
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 28
	m.StepsLeft = b
	return 0
u:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	i = dn
	goto v
w:
	dp = m.G0
	bs = dp - 16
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
	ds = *(*int32)(unsafe.Add(a, uint32(h)))
	switch ds&31 - 4 {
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
	c5 = *(*float64)(unsafe.Add(a, uint32(bv)))
	aw = v
	bE = bv
	r = c5
	goto M
C:
	m.StepsLeft = b - 1
	Fn5882(m, N, B)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		n = N
		o = B
		j = t
		k = q
		p = 0
		goto a
	}
	goto D
E:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = dx
	goto F
G:
	as = 1
	m.StepsLeft = b - 1
	dz = Fn8624(m, C, 3713, as, c)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == as {
		n = C
		o = B
		j = t
		k = q
		p = as
		goto a
	}
	at = dz
	goto H
K:
	dD = m.G1
	if dD == 2 {
		goto au
	}
	P = O
	am = float64(0)
av:
	dJ = m.G1
	if dJ == 2 {
		goto aw
	}
	av = 0
ax:
	dQ = m.G1
	by = 0
	if base.B2i32(dQ == by)|base.B2i32(av == by) != 0 {
		goto ay
	}
	u = am
az:
	dS = m.G1
	dT = m.G1
	if dT != 0 {
		goto aA
	}
	bz = base.F64_ne(base.F64_abs(u), math.Float64frombits(uint64(0x7ff0000000000000)))
aB:
	if bz != 0 {
		goto aC
	}
	bA = 1
aD:
	if bA != 0 {
		goto aE
	}
	a7 = u
aF:
	dX = m.G1
	if dX == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d7 = m.G1
	if d7 == 1 {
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
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 12
	dH = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(bx)))
	c6 = *(*float64)(unsafe.Add(a, uint32(bx)+4))
	P = dI
	am = c6
	goto av
g:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bC
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = P
	*(*float64)(unsafe.Add(a, uint32(bD)+4)) = a8
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 12
	a9 = float64(0)
	goto f
aw:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	av = dP
	goto ax
ay:
	m.StepsLeft = b - 1
	c7 = Fn3300(m, P)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		a8 = am
		bC = 0
		goto g
	}
	u = c7
	goto az
aA:
	bz = P
	goto aB
aC:
	bA = dS
	goto aD
aE:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(av == 1) != 0 {
		goto aH
	}
aI:
	dW = m.G1
	if dW != 0 {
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
	Fn4005(m, 16883402, 0)
	a = m.M
	b = m.StepsLeft
	bB = 1
	dV = m.G1
	if dV == bB {
		a8 = u
		bC = bB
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
		bZ = aw
		aG = ax
		f = r
		s = r
		goto S
	}
	bF = ax
	bb = r
	goto O
Q:
	if base.F64_eq(d, float64(0)) != 0 {
		cJ = Q
		cK = ay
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
	bT = base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000)))
	if bT != 0 {
		aE = bT
		G = F
		goto h
	}
	bU = base.B2i32(aD == 0)
	if aD == 0 {
		bW = bU
		L = F
		ao = e
		goto aP
	}
	aE = bU
	G = F
h:
	H = base.F64_div(base.F64_sub(e, G), d)
	c2 = base.I64_reinterpret_f64(H)
	bV = base.I32_wrap_i64(int64(uint64(c2)>>52)) & 2047
	if uint32(bV) <= 1074 {
		goto aQ
	}
	bh = H
aR:
	bi = bh
aS:
	bW = aE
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
	bX = bW
	bY = aF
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
	bH = 2047
	az = base.I32_wrap_i64(int64(uint64(y)>>52)) & bH
	if az != bH {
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
	bG = base.F64_ne(bc, math.Float64frombits(uint64(0x7ff0000000000000)))
	if bG != 0 {
		aE = bG
		G = e
		goto h
	}
	goto aY
aZ:
	cR = y << 1
	if uint64(cR) <= uint64(aV) {
		goto a0
	}
	bI = base.I32_wrap_i64(int64(uint64(E)>>52)) & 2047
	if az == 0 {
		goto a1
	}
	R = az
	aW = y&4503599627370495 | 4503599627370496
a2:
	if bI == 0 {
		goto a3
	}
	S = bI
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
	if aV == cR {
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
	bJ = 0
	cS = y << 12
	if 0 <= cS {
		goto a9
	}
	aA = bJ
ba:
	R = aA
	aW = y << (uint(base.I64_extend_i32_u(1-aA)) % 64)
	goto a2
a9:
	cT = cS
	bK = bJ
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = bK - 1
	cU = cT << 1
	if 0 <= cU {
		cT = cU
		bK = bL
		goto bb
	}
	aA = bL
	goto ba
a3:
	bM = 0
	cV = E << 12
	if 0 <= cV {
		goto bc
	}
	aB = bM
bd:
	S = aB
	aX = E << (uint(base.I64_extend_i32_u(1-aB)) % 64)
	goto a4
bc:
	cW = cV
	bN = bM
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = bN - 1
	cX = cW << 1
	if 0 <= cX {
		cW = cX
		bN = bO
		goto be
	}
	aB = bO
	goto bd
a5:
	aY = aW
	bP = R
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY - aX
	if aZ < 0 {
		cY = aY
		goto k
	}
	if aZ != 0 {
		cY = aZ
		goto k
	}
	z = base.F64_mul(e, float64(0))
	goto b
bg:
	a0 = cZ
	aC = S
	goto a6
k:
	cZ = cY << 1
	bQ = bP - 1
	if S < bQ {
		aY = cZ
		bP = bQ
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
	c1 = int64(uint64(a3) >> (uint(base.I64_extend_i32_u(1-T)) % 64))
bk:
	z = base.F64_reinterpret_i64(c1 | y&int64(-9223372036854775807-1))
	goto b
bh:
	a2 = al
	bR = aC
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = bR - 1
	c0 = a2 << 1
	if uint64(a2) < 2251799813685248 {
		a2 = c0
		bR = bS
		goto bl
	}
	a3 = c0
	T = bS
	goto bi
bj:
	c1 = a3 - 4503599627370496 | base.I64_extend_i32_u(T)<<52
	goto bk
aQ:
	if uint32(bV) <= 1021 {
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
	if c2 < 0 {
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
	U = bZ
	goto U
V:
	if U != 0 {
		b2 = U
		goto m
	}
	ec = base.B2i32(base.F64_ge(f, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(f, float64(-1.073741824e+09)) == 0 {
		b2 = ec
		goto m
	}
	b0 = 1
	b1 = base.I32_trunc_sat_f64_s(f) << (uint(b0) % 32)
	cd = b1
	aK = b1 | b0
	goto Z
m:
	aH = b2
	goto W
X:
	b3 = 0
	ee = m.G1
	if ee == 2 {
		goto bq
	}
	ap = f
	aI = b3
br:
	ek = m.G1
	if ek == 2 {
		goto bs
	}
	aJ = b3
bt:
	er = m.G1
	b5 = 0
	if base.B2i32(er == b5)|base.B2i32(aJ == b5) != 0 {
		goto bu
	}
	V = aI
bv:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(aJ == 1) != 0 {
		goto bw
	}
	b7 = V
bx:
	ex = m.G1
	if ex == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eH = m.G1
	if eH == 1 {
		n = aH
		o = aG
		j = f
		k = s
		p = 3
		goto a
	}
	cc = cb
	goto Y
bq:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 12
	ei = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(ei)))
	c8 = *(*float64)(unsafe.Add(a, uint32(b4)))
	ej = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	ap = c8
	aI = ej
	goto br
o:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = b9
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*float64)(unsafe.Add(a, uint32(ca))) = ap
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b8
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 12
	cb = 0
	goto n
bs:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aJ = eq
	goto bt
bu:
	m.StepsLeft = b - 1
	es = Fn3298(m, ap)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		b8 = aI
		b9 = 0
		goto o
	}
	V = es
	goto bv
bw:
	m.StepsLeft = b - 1
	ev = Fn3266(m, V)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	ew = m.G1
	if ew == b6 {
		b8 = V
		b9 = b6
		goto o
	}
	b7 = ev
	goto bx
by:
	cb = b7
	goto n
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ce
	eJ = *(*int32)(unsafe.Add(a, _consts[44]))
	W = ce
	X = eJ
	goto ab
ac:
	aL = 0
	eL = m.G1
	if eL == 2 {
		goto bz
	}
	aM = W
	Y = X
	Z = 4
	aa = 20
	cf = aL
	cg = aL
bA:
	eW = m.G1
	if eW == 2 {
		goto bB
	}
	aN = aL
bC:
	e3 = m.G1
	if e3 == 0 {
		goto bD
	}
	ab = aM
	ac = cf
	aP = cg
bE:
	e8 = m.G1
	ci = 0
	if base.B2i32(e8 == ci)|base.B2i32(aN == ci) != 0 {
		goto bF
	}
	l = ab
bG:
	fb = m.G1
	fc = m.G1
	if fc != 0 {
		goto bH
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ac)+12))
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
	cm = ad
	cn = ck
bI:
	fe = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	co = cm
	cp = cn
	cq = base.B2i32(fe&64 == 0)
bJ:
	if cq != 0 {
		goto bK
	}
	cr = 1
bL:
	if cr != 0 {
		goto bM
	}
bN:
	fh = m.G1
	if fh == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fr = m.G1
	if fr == 1 {
		n = W
		o = X
		j = f
		k = s
		p = 4
		goto a
	}
	g = cx
	goto ad
bz:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 24
	eP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(w)))
	eR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(w)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(w)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aM = eQ
	Y = eV
	Z = eR
	aa = eS
	cf = eT
	cg = eU
	goto bA
q:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = cw
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ct
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aP
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	cx = 0
	goto p
bB:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	aN = e2
	goto bC
bD:
	e4 = m.G0
	aO = e4 - 16
	m.G0 = aO
	ch = 12
	e5 = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5+ch)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+328)))
	ab = e7
	ac = aO
	aP = aO + ch
	goto bE
bF:
	cj = 1
	m.StepsLeft = b - 1
	e9 = Fn4459(m, ab, Y, Z, cj, aa, aP)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == cj {
		ct = ab
		cu = Z
		cv = aa
		cw = 0
		goto q
	}
	l = e9
	goto bG
bH:
	co = Z
	cp = aa
	cq = Y
	goto bJ
d:
	ae = int32(uint32(ck-12) >> 2)
	aQ = 127
	fd = base.B2i32(uint32(ae) < uint32(aQ))
	if uint32(ae) < uint32(aQ) {
		goto bP
	}
	cl = aQ
bQ:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = cl<<19 | 1610612736
	cm = fd
	cn = ae
	goto bI
bP:
	cl = ae
	goto bQ
bK:
	cr = fb
	goto bL
bM:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(aN == 1) != 0 {
		goto bR
	}
bS:
	goto bN
bR:
	m.StepsLeft = b - 1
	Fn4460(m, l)
	a = m.M
	b = m.StepsLeft
	cs = 1
	fg = m.G1
	if fg == cs {
		ct = l
		cu = co
		cv = cp
		cw = cs
		goto q
	}
	goto bS
bO:
	m.G0 = ac + 16
	cx = l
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
	cy = g & 3
	if cy != 0 {
		ag = cy
		goto c
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aR = fu & 8
	if aR != 0 {
		ag = aR
		goto c
	}
	aS = aR
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn8430(m, g)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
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
	fy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = fy
	goto al
am:
	cz = 0
	fA = m.G1
	if fA == 2 {
		goto bT
	}
	ai = g
	cB = cz
bU:
	fH = m.G1
	if fH == 2 {
		goto bV
	}
	cC = cz
bW:
	fO = m.G1
	if fO == 0 {
		goto bX
	}
	ak = cB
bY:
	fQ = m.G1
	cD = 0
	if base.B2i32(fQ == cD)|base.B2i32(cC == cD) != 0 {
		goto bZ
	}
	cE = ai
b0:
	fT = m.G1
	if fT == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	f3 = m.G1
	if f3 == 1 {
		n = ah
		o = g
		j = f
		k = s
		p = 6
		goto a
	}
	cH = cG
	goto an
bT:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 8
	fE = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(cA)))
	fG = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	ai = fF
	cB = fG
	goto bU
b2:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = 0
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = ai
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = ak
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 8
	cG = 0
	goto r
bV:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	cC = fN
	goto bW
bX:
	fP = m.G0
	aj = fP - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj))) = ah
	ak = aj
	goto bY
bZ:
	m.StepsLeft = b - 1
	fR = Fn3064(m, 2, ak)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto b2
	}
	cE = fR
	goto b0
b1:
	m.G0 = ak + 16
	cG = cE
	goto r
ao:
	m.G0 = c + 16
	m.StepsLeft = b
	return aT
aq:
	cL = 0
	f6 = m.G1
	if f6 == 2 {
		goto b3
	}
	cM = cL
b4:
	gd = m.G1
	if gd == 2 {
		goto b5
	}
	cN = cL
b6:
	gk = m.G1
	if gk == 0 {
		goto b7
	}
	aU = cM
b8:
	gm = m.G1
	cO = 0
	if base.B2i32(gm == cO)|base.B2i32(cN == cO) != 0 {
		goto b9
	}
ca:
	gp = m.G1
	if gp == 0 {
		goto cb
	}
cc:
	gA = m.G1
	if gA == 1 {
		n = cJ
		o = cK
		j = bp
		k = bq
		p = 7
		goto a
	}
	goto ar
b3:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	cM = gc
	goto b4
cd:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = cP
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cQ = 4
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + cQ
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = aU
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + cQ
	goto cc
b5:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	cN = gj
	goto b6
b7:
	gl = *(*int32)(unsafe.Add(a, _consts[76]))
	aU = gl
	goto b8
b9:
	cP = 0
	m.StepsLeft = b - 1
	Fn3992(m, aU, 16950635, cP)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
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
func Fn6156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, b2, b3, b4, b5, b6, C, b7, b8, b9, ca, g, i, aj, a0, cb int32
	var cc, cd, ce, cf, cg, ch, h, ci, cj, a1, ck, D, u, cl, a2, a3 int32
	var cm, cn, co, E, cp, a4, cq, cr, cs, ct, cu, ak, cv, cw, cx, d int32
	var a5, a6, cy, cz, cA, cB, cC, cD, cE, F, cF, cG, a7, v, al, cH int32
	var G, a8, a9, cI, cJ, ba, w, H, cK, bb, am, cL, bc, an, ao, I int32
	var cM, bd, cN, cO, be, ap, cP, cQ, J, cR, bf, cS, cT, bg, bh, cU int32
	var cV, aq, cW, cX, cY, ar, as, at, cZ, c0, c1, c2, c3, c4, au, c5 int32
	var c6, c7, c8, e, c9, K, da, db, dc, dd, de, L, df, dg, dh, di int32
	var j, bi, bj, bk, dj, dk, dl, dm, dn, do, dp, x, dq, bl, dr, ds int32
	var N, q, y, dt, bm, bn, du, dv, f, dw, dx, bo, dy, O, dz, dA int32
	var dB, dC, dD, av, dE, dF, bp, dG, bq, P, aw, dH, dI, dJ, Q, R int32
	var S, T, U, dK, dL, dM, dN, dO, dP, V, dQ, dR, dS, br, bs, dT int32
	var c, dU, dV, dW, dX, dY, dZ, bt, d0, d1, W, ax, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, bu, bv, ea, eb, bw, ec, ed, ee, ef, eg, eh, ei int32
	var bx, ej, ek, el, by, em, bz, en, bA, eo, bB, ep, eq, X, er, bC int32
	var es, et, eu, ev, ew, ay, ex, ey, ez, r, bD, az, eA, eB, eC, eD int32
	var eE, eF, eG, Y, eH, eI, z, eJ, bE, eK, bF, eL, eM, aA, eN, s int32
	var eO, Z, eP, eQ, bG, eR, p, eS, aB, eT, eU, eV, eW, aC, aD, aE int32
	var aF, eX, eY, eZ, e0, e1, e2, aG, e3, e4, e5, aH, e6, aI, e7, aJ int32
	var e8, e9, fa, fb, fc, aa, fd, fe, ff, fg, A, aK, bH, bI, fh, fi int32
	var fj, fk, fl, fm, fn, aL, fo, fp, aM, fq, fr, B, ab, ac, fs, bJ int32
	var ft, bK, fu, fv, aN, fw, aO, fx, bL, ad, aP, fy, fz, bM, fA, bN int32
	var fB, bO, bP, bQ, bR, fC, fD, fE, fF, fG, fH, ae, fI, fJ, fK, bS int32
	var fL, bT, fM, fN, bU, aQ, bV, fO, fP, af, fQ, ag, fR, fS, fT, fU int32
	var fV, fW, aR, fX, fY, fZ, aS, aT, aU, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, bW, aV, f8, f9, ga, gb, gc, gd, ge, gf, gg, aW, gh, gi, gj int32
	var gk, bX, gl, bY, aX, aY, gm, gn, ah, gp, gq, gr, aZ, bZ, b0, gs int32
	var b1, gt, gu, k, l, n, o, gv, gw, gx, gy, gz, gA, ai, gB, gC int32
	var gD int32
	_ = f8
	t = 0
	b2 = m.G1
	if b2 == 2 {
		goto q
	}
	g = l0
	i = l1
	aj = l2
	a0 = t
r:
	cb = m.G1
	if cb == 2 {
		goto s
	}
	h = t
t:
	ci = m.G1
	if ci == 0 {
		goto u
	}
	D = aj
	u = a0
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	a3 = D
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	E = a3
z:
	cp = m.G1
	a4 = 0
	if base.B2i32(cp == a4)|base.B2i32(h == a4) != 0 {
		goto A
	}
B:
	e = E
C:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(h == 1) != 0 {
		goto D
	}
	c = g
E:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	bz = i
G:
	en = m.G1
	if en == 0 {
		goto H
	}
	X = bz
I:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	aI = X
K:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(h == 4) != 0 {
		goto L
	}
	bT = aI
M:
	fM = m.G1
	if fM == 0 {
		goto N
	}
	af = bT
O:
	fQ = m.G1
	if fQ == 0 {
		goto P
	}
	ag = af
Q:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(h == 5) != 0 {
		goto R
	}
S:
	bX = ag
T:
	gl = m.G1
	if gl == 0 {
		goto U
	}
	bY = c
	aX = bX
	aY = e
V:
	gm = m.G1
	if gm == 0 {
		goto W
	}
	ah = bY
X:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
Z:
	gr = m.G1
	if gr == 0 {
		goto aa
	}
	aZ = ah
	bZ = aX
	b0 = aY
ab:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(h == 7) != 0 {
		goto ac
	}
ad:
	gu = m.G1
	if gu == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 16
	b6 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g = b7
	i = ca
	aj = b8
	a0 = b9
	goto r
a:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = o
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = k
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = u
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 16
	m.StepsLeft = b
	return 0
s:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	h = ch
	goto t
u:
	cj = m.G0
	a1 = cj - 16
	m.G0 = a1
	ck = *(*int32)(unsafe.Add(a, _consts[77]))
	D = base.B2i32(ck != aj)
	u = a1
	goto v
w:
	if D != 0 {
		bY = g
		aX = i
		aY = D
		goto V
	}
	a2 = base.B2i32(2 <= uint32(g))
	if 2 <= uint32(g) {
		aZ = g
		bZ = i
		b0 = a2
		goto ab
	}
	a3 = a2
	goto x
y:
	if g != 0 {
		co = *(*int32)(unsafe.Add(a, uint32(i)))
		E = co
		goto z
	}
	cn = *(*int32)(unsafe.Add(a, _consts[78]))
	e = cn
	goto C
A:
	cq = m.G1
	if cq == 2 {
		goto af
	}
	d = E
	a5 = t
	a6 = t
ag:
	cy = m.G1
	if cy == 2 {
		goto ah
	}
	F = t
ai:
	cF = m.G1
	if cF == 0 {
		goto aj
	}
	v = a5
	al = a6
ak:
	cH = m.G1
	if cH == 0 {
		goto al
	}
	ao = d
	I = al
am:
	cM = m.G1
	bd = 0
	if base.B2i32(cM == bd)|base.B2i32(F == bd) != 0 {
		goto an
	}
ao:
	cO = m.G1
	if cO == 0 {
		goto ap
	}
	be = ao
	ap = I
aq:
	cP = m.G1
	if cP == 0 {
		goto ar
	}
	J = be
as:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(F == 1) != 0 {
		goto at
	}
au:
	cT = m.G1
	if cT == 0 {
		goto av
	}
	bg = J
	bh = ap
aw:
	cU = m.G1
	if cU == 0 {
		goto ax
	}
	aq = bg
ay:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(F == 2) != 0 {
		goto az
	}
aA:
	cY = m.G1
	if cY == 0 {
		goto aB
	}
j:
	c8 = m.G1
	if c8 == 1 {
		k = g
		l = i
		n = E
		o = 0
		goto a
	}
	goto B
af:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(ak)))
	cw = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	d = cv
	a5 = cx
	a6 = cw
	goto ag
e:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = at
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = v
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 12
	goto j
ah:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	F = cE
	goto ai
aj:
	cG = m.G0
	a7 = cG - 16
	m.G0 = a7
	v = a7
	al = base.B2i32(d == 0)
	goto ak
al:
	if al != 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G&31 != 2 {
		goto f
	}
	a8 = 8194
	if G&a8 == a8 {
		be = d
		ap = G
		goto aq
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[77]))
	cI = base.B2i32(a9 == d)
	if a9 == d {
		bg = cI
		bh = G
		goto aw
	}
	m.G0 = v + 16
	goto j
f:
	cJ = *(*int32)(unsafe.Add(a, _consts[55]))
	if d == 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	w = d + 4
b:
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if H == 0 {
		goto aC
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if cK&8220 != 0 {
		goto aD
	}
	bc = H
aE:
	an = bc
aF:
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	ao = an
	I = cJ
	goto am
k:
	switch d {
	case 0:
		w = 18723972
		goto b
	default:
	case 2:
		goto aG
	case 6:
		goto aH
	}
	if d&1 != 0 {
		goto aI
	}
	ba = 18725468
aJ:
	w = ba
	goto b
aH:
	w = 18723968
	goto b
aG:
	w = 18723964
	goto b
aI:
	ba = 18723900
	goto aJ
aC:
	an = 0
	goto aF
aD:
	bb = H
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(bb+20)))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if cL&8220 != 0 {
		bb = am
		goto aK
	}
	bc = am
	goto aE
an:
	m.StepsLeft = b - 1
	Fn3992(m, I, 16975601, v)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		ar = ao
		as = I
		at = 0
		goto e
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	cQ = *(*int32)(unsafe.Add(a, _consts[55]))
	J = cQ
	goto as
at:
	m.StepsLeft = b - 1
	Fn3992(m, J, 16803550, 0)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cS = m.G1
	if cS == bf {
		ar = J
		as = ap
		at = bf
		goto e
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cV = *(*int32)(unsafe.Add(a, _consts[55]))
	aq = cV
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3992(m, aq, 16803893, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		ar = aq
		as = bh
		at = 2
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	K = 0
	da = m.G1
	if da == 2 {
		goto aL
	}
	j = e
	bi = K
	bj = K
	bk = K
aM:
	dj = m.G1
	if dj == 2 {
		goto aN
	}
	x = K
aO:
	dq = m.G1
	if dq == 0 {
		goto aP
	}
	N = bi
	q = bj
	y = bk
aQ:
	dt = m.G1
	bm = 0
	if base.B2i32(dt == bm)|base.B2i32(x == bm) != 0 {
		goto aR
	}
	f = N
aS:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(x == 1) != 0 {
		goto aT
	}
	O = y
aU:
	dz = m.G1
	if dz == 0 {
		goto aV
	}
aW:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(x == 2) != 0 {
		goto aX
	}
aY:
	dC = m.G1
	if dC == 0 {
		goto aZ
	}
	av = q
a0:
	dE = m.G1
	if dE == 0 {
		goto a1
	}
	aw = j
a2:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(x == 3) != 0 {
		goto a3
	}
c:
	dJ = m.G1
	if dJ == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bs = 1
	dT = m.G1
	if dT == bs {
		k = g
		l = i
		n = e
		o = bs
		goto a
	}
	c = br
	goto E
aL:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 16
	de = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(L)))
	dg = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(L)+12))
	di = *(*int32)(unsafe.Add(a, uint32(L)+4))
	j = df
	bi = di
	bj = dg
	bk = dh
	goto aM
d:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = U
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(V))) = Q
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = T
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 16
	br = 0
	goto l
aN:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	x = dp
	goto aO
aP:
	bl = j + 94
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	ds = *(*int32)(unsafe.Add(a, _consts[77]))
	N = ds
	q = bl
	y = int32(uint32(dr&32) >> 5)
	goto aQ
aR:
	bn = 0
	m.StepsLeft = b - 1
	du = Fn3404(m, 2, N, bn, y)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		Q = j
		R = N
		S = q
		T = y
		U = bn
		goto d
	}
	f = du
	goto aS
aT:
	m.StepsLeft = b - 1
	dx = Fn7968(m, 0)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dy = m.G1
	if dy == bo {
		Q = j
		R = f
		S = q
		T = y
		U = bo
		goto d
	}
	O = dx
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+32))) = O
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3403(m, f)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		Q = j
		R = f
		S = q
		T = O
		U = 2
		goto d
	}
	goto aY
aZ:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	av = base.B2i32(dD&32 == 0)
	goto a0
a1:
	if av != 0 {
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	if dF&65536 != 0 {
		goto a5
	}
	bp = 96
a6:
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if dG&65536 != 0 {
		goto a7
	}
	bq = 96
a8:
	P = *(*int32)(unsafe.Add(a, uint32(bq+j)))
	*(*int32)(unsafe.Add(a, uint32(f+bp))) = P
	if P == 0 {
		goto c
	}
	if P&3 != 0 {
		goto c
	}
	aw = P
	goto a2
a5:
	bp = 104
	goto a6
a7:
	bq = 104
	goto a8
a3:
	m.StepsLeft = b - 1
	Fn4466(m, f, aw)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		Q = aw
		R = f
		S = av
		T = O
		U = 3
		goto d
	}
	goto c
a4:
	br = f
	goto l
F:
	dV = m.G1
	if dV == 2 {
		goto a9
	}
	W = c
	ax = e
ba:
	d2 = m.G1
	d3 = m.G1
	if d3 == 2 {
		goto bb
	}
	bu = 0
bc:
	if base.B2i32(d2 == 0)|base.B2i32(bu == 0) != 0 {
		goto bd
	}
	bw = W
be:
	ec = m.G1
	if ec == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	em = m.G1
	if em == 1 {
		k = c
		l = i
		n = e
		o = 2
		goto a
	}
	bz = by
	goto G
a9:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 8
	dZ = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bt)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	W = d0
	ax = d1
	goto ba
bg:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bv
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = W
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = ax
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 8
	by = 0
	goto m
bb:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bu = d9
	goto bc
bd:
	bv = 0
	m.StepsLeft = b - 1
	ea = Fn3402(m, W, ax, bv)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto bg
	}
	bw = ea
	goto be
bf:
	by = bw
	goto m
H:
	bA = 90
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(e+bA))))
	*(*uint8)(unsafe.Add(a, uint32(c+bA))) = uint8(eo)
	bB = 68
	ep = *(*int32)(unsafe.Add(a, uint32(e+bB)))
	*(*int32)(unsafe.Add(a, uint32(c+bB))) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	X = eq
	goto I
J:
	bC = 0
	es = m.G1
	if es == 2 {
		goto bh
	}
	r = c
	bD = X
	az = bC
bi:
	eA = m.G1
	if eA == 2 {
		goto bj
	}
	Y = bC
bk:
	eH = m.G1
	if eH == 0 {
		goto bl
	}
	z = bD
bm:
	eJ = m.G1
	if z != 0 {
		goto bn
	}
	bE = 1
bo:
	if bE != 0 {
		goto bp
	}
	s = r
bq:
	eO = m.G1
	if eO != 0 {
		goto br
	}
	Z = s + 4
bs:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(Y == 1) != 0 {
		goto bt
	}
	p = z
bu:
	eS = m.G1
	if eS == 0 {
		goto bv
	}
	aB = Z
bw:
	eT = m.G1
	if eT == 0 {
		goto bx
	}
by:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(Y == 2) != 0 {
		goto bz
	}
g:
	eW = m.G1
	if eW == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e6 = m.G1
	if e6 == 1 {
		k = c
		l = X
		n = e
		o = 3
		goto a
	}
	aI = aH
	goto K
bh:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 12
	ew = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(ay)))
	ey = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	r = ex
	bD = ez
	az = ey
	goto bi
i:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = aF
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aC
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aE
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 12
	aH = 0
	goto h
bj:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	Y = eG
	goto bk
bl:
	eI = *(*int32)(unsafe.Add(a, uint32(r)))
	z = base.B2i32(eI&31 != 2)
	goto bm
bn:
	bE = eJ
	goto bo
bp:
	eK = m.G1
	bF = 0
	if base.B2i32(eK == bF)|base.B2i32(Y == bF) != 0 {
		goto bB
	}
	aA = r
bC:
	eN = m.G1
	if eN == 0 {
		goto bD
	}
	s = aA
	goto bq
bB:
	m.StepsLeft = b - 1
	eL = Fn3417(m, r)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		aC = r
		aD = z
		aE = az
		aF = 0
		goto i
	}
	aA = eL
	goto bC
bD:
	aH = aA
	goto h
br:
	Z = az
	goto bs
bt:
	m.StepsLeft = b - 1
	eQ = Fn3419(m, s)
	a = m.M
	b = m.StepsLeft
	bG = 1
	eR = m.G1
	if eR == bG {
		aC = s
		aD = z
		aE = Z
		aF = bG
		goto i
	}
	p = eQ
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(Z))) = p
	aB = base.B2i32(p == 0)
	goto bw
bx:
	if aB != 0 {
		goto g
	}
	if p&3 != 0 {
		goto g
	}
	goto by
bz:
	m.StepsLeft = b - 1
	Fn4466(m, s, p)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		aC = s
		aD = p
		aE = aB
		aF = 2
		goto i
	}
	goto g
bA:
	aH = p
	goto h
L:
	aJ = 0
	e8 = m.G1
	if e8 == 2 {
		goto bE
	}
	A = e
	aK = c
	bH = aJ
	bI = aJ
bF:
	fh = m.G1
	if fh == 2 {
		goto bG
	}
	aL = aJ
bH:
	fo = m.G1
	if fo == 0 {
		goto bI
	}
	B = aK
	ab = bH
	ac = bI
bJ:
	fs = m.G1
	if B != 0 {
		goto bK
	}
	bJ = 1
bL:
	if bJ != 0 {
		goto bM
	}
	aO = B
bN:
	fx = m.G1
	if fx == 0 {
		goto bO
	}
	ad = A
	aP = ab
bP:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(aL == 1) != 0 {
		goto bQ
	}
	bN = ad
bR:
	fB = m.G1
	if fB == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fL = m.G1
	if fL == 1 {
		k = c
		l = aI
		n = e
		o = 4
		goto a
	}
	bT = bS
	goto M
bE:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 16
	fc = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(aa)))
	fe = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	A = fd
	aK = fg
	bH = fe
	bI = ff
	goto bF
o:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = bR
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bO
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ac
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	bS = 0
	goto n
bG:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	aL = fn
	goto bH
bI:
	fp = m.G0
	aM = fp - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aK
	fq = *(*int32)(unsafe.Add(a, _consts[78]))
	fr = *(*int32)(unsafe.Add(a, _consts[79]))
	B = fr
	ab = fq
	ac = aM
	goto bJ
bK:
	bJ = fs
	goto bL
bM:
	ft = m.G1
	bK = 0
	if base.B2i32(ft == bK)|base.B2i32(aL == bK) != 0 {
		goto bT
	}
	aN = B
bU:
	fw = m.G1
	if fw == 0 {
		goto bV
	}
bW:
	aO = aN
	goto bN
bT:
	m.StepsLeft = b - 1
	fu = Fn7938(m, 16897201, 9)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		bO = A
		bP = B
		bQ = ab
		bR = 0
		goto o
	}
	aN = fu
	goto bU
bV:
	*(*int32)(unsafe.Add(a, _consts[79])) = aN
	goto bW
bO:
	if A != 0 {
		goto bX
	}
	bL = ab
bY:
	ad = bL
	aP = ac + 12
	goto bP
bX:
	bL = A
	goto bY
bQ:
	m.StepsLeft = b - 1
	fz = Fn8685(m, ad, aO, aP)
	a = m.M
	b = m.StepsLeft
	bM = 1
	fA = m.G1
	if fA == bM {
		bO = ad
		bP = aO
		bQ = aP
		bR = bM
		goto o
	}
	bN = fz
	goto bR
bS:
	m.G0 = ac + 16
	bS = bN
	goto n
N:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	fN = m.G0
	bU = 16
	aQ = fN - bU
	m.G0 = aQ
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bV
	fO = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	m.StepsLeft = b - 1
	fP = Fn8587(m, fO)
	a = m.M
	b = m.StepsLeft
	m.G0 = aQ + bU
	af = base.B2i32(base.B2i32(fP != 0) == 0)
	goto O
P:
	if af != 0 {
		bX = af
		goto T
	}
	ag = u + 12
	goto Q
R:
	fS = m.G1
	if fS == 2 {
		goto bZ
	}
	aS = ag
	aT = c
	aU = 1
b0:
	f0 = m.G1
	f1 = m.G1
	if f1 == 2 {
		goto b1
	}
	bW = 0
b2:
	if base.B2i32(f0 == 0)|base.B2i32(bW == 0) != 0 {
		goto b3
	}
b4:
	ga = m.G1
	if ga == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gk = m.G1
	if gk == 1 {
		k = c
		l = ag
		n = e
		o = 5
		goto a
	}
	goto S
bZ:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 12
	fW = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(aR)))
	fY = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	aS = fY
	aT = fZ
	aU = fX
	goto b0
b5:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = aV
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aT
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 12
	goto p
b1:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	bW = f7
	goto b2
b3:
	aV = 0
	m.StepsLeft = b - 1
	f8 = Fn8796(m, aT, aV, aU, aS, aV)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		goto b5
	}
	goto b4
U:
	m.G0 = u + 16
	m.StepsLeft = b
	return c
W:
	gn = *(*int32)(unsafe.Add(a, _consts[55]))
	ah = gn
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3992(m, ah, 16803589, 0)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		k = ah
		l = aX
		n = aY
		o = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	b1 = 1
	m.StepsLeft = b - 1
	Fn8600(m, aZ, 0, b1)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == b1 {
		k = aZ
		l = bZ
		n = b0
		o = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6867(m *base.Module, l0 int32, l1 int32) int32 {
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
	dI = Fn3268(m, U)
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
	dM = Fn3307(m, V)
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
	ek = Fn3268(m, Y)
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
	eo = Fn3307(m, Z)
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
	e5 = *(*int32)(unsafe.Add(a, _consts[43]))
	ak = e5
	al = cP ^ B - cP
	goto bp
bq:
	ba = 1
	m.StepsLeft = b - 1
	e7 = Fn3251(m, ak, ba, ba)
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
	fn = Fn5915(m, C, k)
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
	fH = *(*int32)(unsafe.Add(a, _consts[43]))
	an = fH
	ao = c0 ^ E - c0
	goto bD
bE:
	bj = 1
	m.StepsLeft = b - 1
	fJ = Fn3251(m, an, bj, bj)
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
func Fn6878(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, cU, cV, cW, cX, cY, N, cZ, c0, c1, c2, c3, f, c, bK, e int32
	var y, c4, c5, c6, c7, c8, c9, da, h, db, aZ, dc, dd, bL, bM, de int32
	var df, dg, dh, ap, aq, di, bN, dj, dk, a0, dl, z, bO, A, dm, dn int32
	var B, do, dp, a1, dq, dr, ds, dt, du, O, dv, dw, dx, j, bP, bQ int32
	var dy, dz, dA, dB, dC, dD, dE, C, dF, bR, a2, k, dG, dH, bS, bT int32
	var dI, i, dJ, D, P, dK, bU, dL, dM, dN, Q, dO, bV, dP, dQ, dR int32
	var dS, dT, a3, dU, R, S, dV, dW, dX, dY, dZ, bW, d0, T, U, V int32
	var d1, d2, d3, d4, d5, d6, W, d7, d8, d9, a4, bX, ea, ar, eb, bY int32
	var ec, ed, ee, ef, eg, as, eh, ei, ej, a5, a6, bZ, ek, el, em, en int32
	var eo, ep, eq, a7, er, es, a8, b0, b1, et, at, au, a9, eu, b2, ev int32
	var ew, l, ex, ba, ey, ez, eA, b3, eB, eC, b4, b5, b6, eD, eE, eF int32
	var eG, eH, eI, av, eJ, eK, eL, b7, eM, bb, eN, d, eO, b8, b9, bc int32
	var g, eP, n, bd, eQ, eR, be, eS, ca, bf, bg, eT, X, cb, eU, aw int32
	var cc, bh, bi, bj, Y, eV, ax, eW, eX, eY, eZ, e0, Z, e1, e2, e3 int32
	var e4, e5, E, ay, cd, ce, cf, e6, e7, e8, e9, fa, fb, fc, bk, fd int32
	var fe, u, cg, aa, az, aA, ff, ch, fg, fh, ab, fi, bl, fj, bm, aB int32
	var fk, fl, ci, aC, cj, fm, bn, fn, fo, bo, fp, ck, cl, cm, fq, cn int32
	var co, cp, fr, fs, ft, fu, fv, fw, ac, fx, fy, fz, cq, fA, ad, fB int32
	var cr, aD, fC, cs, fD, ct, cu, cv, cw, v, fE, cx, bp, aE, fF, cy int32
	var cz, F, G, fG, cA, fH, cB, fI, fJ, fK, aF, aG, aH, aI, fL, fM int32
	var fN, bq, fO, H, I, ae, af, ag, fP, cC, fQ, fR, fS, fT, fU, aJ int32
	var fV, fW, fX, fY, br, bs, bt, cD, fZ, f0, f1, f2, f3, f4, f5, bu int32
	var f6, f7, J, aK, aL, w, f8, cE, f9, ga, gb, gc, bv, gd, bw, ge int32
	var gf, cF, gg, cG, cH, gh, gi, gj, gk, gl, gm, aM, gn, gp, gq, cI int32
	var gr, bx, gs, aN, aO, aP, aQ, aR, gt, cJ, gu, gv, gw, gx, gy, gz int32
	var gA, cK, gB, gC, gD, gE, gF, gG, gH, cL, gI, gJ, by, gK, cM, cN int32
	var gL, gM, gN, gO, gP, gQ, gR, cO, gS, gT, gU, gV, gW, gX, gY, bz int32
	var bA, bB, bC, aS, cP, gZ, cQ, ah, x, K, ai, aj, g0, g1, g2, g3 int32
	var aT, bD, bE, g4, g5, g6, cR, g7, o, p, q, r, s, t, g8, g9 int32
	var ha, hb, hc, hd, ak, he, hf, hg int32
	var cS, hh, hi, al, L, hj, aU, hk, aV, aW, aX, aY, hl, bF, am, an float64
	var hm, cT, bG, bH, bI, bJ float64
	ao = 0
	cU = m.G1
	if cU == 2 {
		goto w
	}
	f = l0
	c = l1
	bK = ao
	e = ao
	y = ao
x:
	c4 = m.G1
	if c4 == 2 {
		goto y
	}
	h = ao
z:
	db = m.G1
	if db != 0 {
		goto A
	}
	aZ = c & 1
B:
	dc = m.G1
	if dc == 0 {
		goto C
	}
	ap = aZ
	aq = y
D:
	di = m.G1
	bN = 0
	if base.B2i32(di == bN)|base.B2i32(h == bN) != 0 {
		goto E
	}
	a0 = f
F:
	dl = m.G1
	if dl == 0 {
		goto G
	}
	z = a0
	bO = ap
	A = aq
H:
	dm = m.G1
	if dm == 0 {
		goto I
	}
	B = bO
J:
	do = m.G1
	if do == 0 {
		goto K
	}
L:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 1) != 0 {
		goto M
	}
	ar = z
N:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(h == 2) != 0 {
		goto O
	}
	bb = ar
P:
	eN = m.G1
	if eN == 0 {
		goto Q
	}
	d = bb
R:
	eO = m.G1
	if eO == 0 {
		goto S
	}
	bc = B
	g = A
T:
	eP = m.G1
	if eP == 0 {
		goto U
	}
	n = bc
	bd = e
V:
	eQ = m.G1
	if eQ == 0 {
		goto W
	}
	bj = n
	Y = bd
X:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(h == 3) != 0 {
		goto Y
	}
	ad = bj
Z:
	fB = m.G1
	if fB == 0 {
		goto aa
	}
	cr = ad
	aD = Y
ab:
	fC = m.G1
	if fC == 0 {
		goto ac
	}
	cv = cr
ad:
	cw = cv
	v = aD
ae:
	fE = m.G1
	if fE == 0 {
		goto af
	}
	bp = cw
	aE = v
j:
	fF = m.G1
	if fF == 0 {
		goto ag
	}
	cz = bp
ah:
	F = cz
	G = aE
b:
	fG = m.G1
	if fG == 0 {
		goto ai
	}
	aF = c
	aG = F
	aH = G
	aI = g
aj:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(h == 4) != 0 {
		goto ak
	}
	bq = d
al:
	fO = m.G1
	if fO == 0 {
		goto am
	}
	H = bq
	I = aF
	ae = aG
	af = aH
	ag = aI
h:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(h == 5) != 0 {
		goto an
	}
	bx = H
ao:
	gs = m.G1
	if gs == 0 {
		goto ap
	}
	aN = bx
	aO = I
	aP = ae
	aQ = af
	aR = ag
k:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(h == 6) != 0 {
		goto aq
	}
ar:
	gY = m.G1
	if gY == 0 {
		goto as
	}
	bz = aN
	bA = aO
	bB = aP
	bC = aQ
	aS = aR
l:
	if aS != 0 {
		goto at
	}
	cP = 18725468
au:
	gZ = m.G1
	if gZ != 0 {
		goto av
	}
	cQ = cP
aw:
	ah = bz
	x = bA
	K = cQ
	ai = bC
	aj = aS
e:
	g0 = m.G1
	if g0 == 0 {
		goto ax
	}
	aT = ah
	bD = x
	bE = K
ay:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(h == 7) != 0 {
		goto az
	}
	cR = aT
aA:
	g7 = m.G1
	if g7 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 20
	cY = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(N)))
	c0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	f = cZ
	c = c3
	bK = c0
	e = c1
	y = c2
	goto x
a:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = t
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = o
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = s
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 20
	m.StepsLeft = b
	return 0
y:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	h = da
	goto z
A:
	aZ = bK
	goto B
C:
	if aZ == 0 {
		goto aC
	}
aD:
	df = base.B2i32(c == 1)
	if c == 1 {
		aN = f
		aO = c
		aP = df
		aQ = e
		aR = y
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dh = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ap = dh
	aq = dg
	goto D
aC:
	dd = base.B2i32(c == 0)
	if c == 0 {
		H = f
		I = c
		ae = dd
		af = e
		ag = y
		goto h
	}
	bL = c & 2
	if bL != 0 {
		H = f
		I = c
		ae = bL
		af = e
		ag = y
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	de = base.B2i32(bM&31 != 10)
	if bM&31 != 10 {
		z = f
		bO = de
		A = y
		goto H
	}
	goto aD
E:
	m.StepsLeft = b - 1
	dj = Fn6875(m, f, ap, aq, c, 3, 47)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		o = f
		p = c
		q = ap
		r = e
		s = aq
		t = 0
		goto a
	}
	a0 = dj
	goto F
G:
	m.StepsLeft = b
	return a0
I:
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	B = dn&31 - 4
	goto J
K:
	switch B {
	case 0:
	default:
		H = z
		I = c
		ae = B
		af = e
		ag = A
		goto h
	case 11:
		d = z
		goto R
	}
	goto L
M:
	a1 = 0
	cS = float64(0)
	dq = m.G1
	if dq == 2 {
		goto aE
	}
	j = z
	bP = a1
	bQ = a1
	al = cS
	L = cS
aF:
	dy = m.G1
	if dy == 2 {
		goto aG
	}
	C = a1
aH:
	dF = m.G1
	if dF == 0 {
		goto aI
	}
	a2 = bP
	k = bQ
aJ:
	dG = m.G1
	if dG == 0 {
		goto aK
	}
	P = a2
aL:
	dK = m.G1
	bU = 0
	if base.B2i32(dK == bU)|base.B2i32(C == bU) != 0 {
		goto aM
	}
	aU = al
aN:
	dM = m.G1
	if dM == 0 {
		goto aO
	}
	Q = j
aP:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(C == 1) != 0 {
		goto aQ
	}
	aV = L
aR:
	dQ = m.G1
	if dQ != 0 {
		goto aS
	}
	aW = base.F64_div(aU, aV)
aT:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(C == 2) != 0 {
		goto aU
	}
	a3 = Q
aV:
	dU = m.G1
	if dU == 0 {
		goto aW
	}
	R = a3
	S = P
	aX = aW
	aY = aV
m:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(C == 3) != 0 {
		goto aX
	}
	bF = aX
aY:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(C == 4) != 0 {
		goto aZ
	}
	bW = R
a0:
	d0 = m.G1
	if d0 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bX = 1
	ea = m.G1
	if ea == bX {
		o = z
		p = c
		q = B
		r = e
		s = A
		t = bX
		goto a
	}
	ar = a4
	goto N
aE:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 28
	du = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(O)))
	dw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(O)+16))
	hh = *(*float64)(unsafe.Add(a, uint32(O)+20))
	hi = *(*float64)(unsafe.Add(a, uint32(O)+8))
	j = dv
	bP = dw
	bQ = dx
	al = hi
	L = hh
	goto aF
c:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = V
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(W))) = T
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*float64)(unsafe.Add(a, uint32(W)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(W)+20)) = an
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 28
	a4 = 0
	goto i
aG:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	C = dE
	goto aH
aI:
	bR = *(*int32)(unsafe.Add(a, uint32(j+12)))
	a2 = bR & 1
	k = bR
	goto aJ
aK:
	if a2 == 0 {
		goto a2
	}
a3:
	i = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if i&1 != 0 {
		R = j
		S = i
		aX = al
		aY = L
		goto m
	}
	if i == 0 {
		D = i
		goto d
	}
	if i&2 != 0 {
		D = i
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if dJ&31 == 10 {
		R = j
		S = i
		aX = al
		aY = L
		goto m
	}
	D = i
d:
	P = D
	goto aL
a2:
	dH = base.B2i32(k == 0)
	if k == 0 {
		D = dH
		goto d
	}
	bS = k & 2
	if bS != 0 {
		D = bS
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	dI = base.B2i32(bT&31 != 10)
	if bT&31 != 10 {
		D = dI
		goto d
	}
	goto a3
aM:
	m.StepsLeft = b - 1
	hj = Fn6117(m, k)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		T = j
		U = P
		am = al
		an = L
		V = 0
		goto c
	}
	aU = hj
	goto aN
aO:
	dN = *(*int32)(unsafe.Add(a, uint32(j+16)))
	Q = dN
	goto aP
aQ:
	m.StepsLeft = b - 1
	hk = Fn6117(m, Q)
	a = m.M
	b = m.StepsLeft
	bV = 1
	dP = m.G1
	if dP == bV {
		T = Q
		U = P
		am = aU
		an = L
		V = bV
		goto c
	}
	aV = hk
	goto aR
aS:
	aW = aU
	goto aT
aU:
	m.StepsLeft = b - 1
	dS = Fn5887(m, aW)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		T = Q
		U = P
		am = aW
		an = aV
		V = 2
		goto c
	}
	a3 = dS
	goto aV
aW:
	a4 = a3
	goto i
aX:
	m.StepsLeft = b - 1
	hl = Fn5941(m, k, S)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		T = R
		U = S
		am = aX
		an = aY
		V = 3
		goto c
	}
	bF = hl
	goto aY
aZ:
	m.StepsLeft = b - 1
	dY = Fn5887(m, bF)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		T = R
		U = S
		am = bF
		an = aY
		V = 4
		goto c
	}
	bW = dY
	goto a0
a1:
	a4 = bW
	goto i
O:
	bY = 0
	ec = m.G1
	if ec == 2 {
		goto a4
	}
	a5 = ar
	a6 = c
	bZ = bY
	cT = float64(0)
a5:
	ek = m.G1
	if ek == 2 {
		goto a6
	}
	a7 = bY
a7:
	er = m.G1
	if er == 0 {
		goto a8
	}
	at = a5
	au = a6
	a9 = bZ
	bJ = cT
a9:
	eu = m.G1
	b2 = 0
	if base.B2i32(eu == b2)|base.B2i32(a7 == b2) != 0 {
		goto ba
	}
	l = au
bb:
	ex = m.G1
	if ex == 0 {
		goto bc
	}
	ba = at
bd:
	ey = m.G1
	if ey == 0 {
		goto be
	}
bf:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(a7 == 1) != 0 {
		goto bg
	}
f:
	eC = m.G1
	if eC == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eM = m.G1
	if eM == 1 {
		o = ar
		p = c
		q = B
		r = e
		s = A
		t = 2
		goto a
	}
	bb = b7
	goto P
a4:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 20
	eg = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(as)))
	hm = *(*float64)(unsafe.Add(a, uint32(as)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(as)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(as)+4))
	a5 = eh
	a6 = ej
	bZ = ei
	cT = hm
	goto a5
o:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = b6
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(av))) = b4
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = b5
	*(*float64)(unsafe.Add(a, uint32(av)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = a9
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 20
	b7 = 0
	goto n
a6:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	a7 = eq
	goto a7
a8:
	es = m.G0
	a8 = es - 16
	m.G0 = a8
	b0 = 12
	bG = *(*float64)(unsafe.Add(a, uint32(a5+b0)))
	bH = *(*float64)(unsafe.Add(a, uint32(a6+b0)))
	if base.F64_ne(bH, float64(0)) != 0 {
		goto bi
	}
	if base.F64_eq(bG, float64(0)) != 0 {
		bI = math.Float64frombits(uint64(0x7ff8000000000000))
		goto p
	}
	bI = base.F64_mul(base.F64_mul(bG, base.F64_copysign(float64(1), bH)), math.Float64frombits(uint64(0x7ff0000000000000)))
p:
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = b1
	et = *(*int32)(unsafe.Add(a, _consts[44]))
	at = b1
	au = et
	a9 = a8
	bJ = bI
	goto a9
bi:
	bI = base.F64_div(bG, bH)
	goto p
ba:
	m.StepsLeft = b - 1
	ev = Fn4461(m, at, au, 4, 20)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		b4 = at
		b5 = au
		b6 = 0
		goto o
	}
	l = ev
	goto bb
bc:
	*(*float64)(unsafe.Add(a, uint32(l+12))) = bJ
	ba = base.B2i32(l == 0)
	goto bd
be:
	if ba != 0 {
		goto f
	}
	if l&3 != 0 {
		goto f
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if ez&8 != 0 {
		goto f
	}
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn8430(m, l)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	eB = m.G1
	if eB == b3 {
		b4 = ba
		b5 = l
		b6 = b3
		goto o
	}
	goto f
bh:
	m.G0 = a9 + 16
	b7 = l
	goto n
Q:
	m.StepsLeft = b
	return bb
S:
	b8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b9 = base.B2i32(b8 == 1)
	if b8 == 1 {
		aN = d
		aO = c
		aP = b9
		aQ = e
		aR = A
		goto k
	}
	bc = b9
	g = d & 1
	goto T
U:
	if g != 0 {
		bp = bc
		aE = e
		goto j
	}
	n = d & 2
	bd = base.B2i32(d == 0)
	goto V
W:
	if bd != 0 {
		goto q
	}
	if n != 0 {
		goto q
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	be = eR&31 - 10
	switch be {
	case 0:
		bp = n
		aE = be
		goto j
	default:
	case 5:
		cr = n
		aD = be
		goto ab
	}
q:
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	ca = eS & 32
	if ca != 0 {
		bh = n
		bi = ca
		goto r
	}
	bf = 0
	bg = base.B2i32(d == bf)
	eT = base.B2i32(bg == base.B2i32(n == bf))
	if bg == base.B2i32(n == bf) {
		F = eT
		G = bg
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	eU = base.B2i32(X == cb)
	if X == cb {
		bh = X
		bi = eU
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, _consts[81]))
	cc = base.B2i32(aw == X)
	if aw == X {
		F = cc
		G = aw
		goto b
	}
	bh = cc
	bi = aw
r:
	bj = bh
	Y = bi
	goto X
Y:
	ax = 0
	eW = m.G1
	if eW == 2 {
		goto bj
	}
	E = d
	ay = 3
	cd = ax
	ce = ax
	cf = ax
bk:
	e6 = m.G1
	if e6 == 2 {
		goto bl
	}
	bk = ax
bm:
	fd = m.G1
	if fd == 0 {
		goto bn
	}
	aa = cd
	az = ce
	aA = cf
bo:
	ff = m.G1
	ch = 0
	if base.B2i32(ff == ch)|base.B2i32(bk == ch) != 0 {
		goto bp
	}
	ab = az
bq:
	fi = m.G1
	if fi != 0 {
		goto br
	}
	bl = base.B2i32(ab == 0)
bs:
	fj = m.G1
	if fj == 0 {
		goto bt
	}
	cj = ab
bu:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(bk == 1) != 0 {
		goto bv
	}
	bo = E
bw:
	fp = m.G1
	if fp != 0 {
		goto bx
	}
	if bo&-3 != 0 {
		goto by
	}
	ck = 0
bz:
	cl = ck
bA:
	cm = cl
bB:
	fq = m.G1
	if fq == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fA = m.G1
	if fA == 1 {
		o = d
		p = c
		q = bj
		r = Y
		s = g
		t = 3
		goto a
	}
	ad = cq
	goto Z
bj:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 20
	e0 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	e2 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	E = e1
	ay = e5
	cd = e2
	ce = e3
	cf = e4
	goto bk
t:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = cp
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = E
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = co
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 20
	cq = 0
	goto s
bl:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bk = fc
	goto bm
bn:
	fe = m.G0
	u = fe - 32
	m.G0 = u
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = cg
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 303130
	aa = u
	az = cg
	aA = u + 8
	goto bo
bp:
	m.StepsLeft = b - 1
	fg = Fn8623(m, az, E, 140, aA)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		cn = az
		co = aA
		cp = 0
		goto t
	}
	ab = fg
	goto bq
br:
	bl = aA
	goto bs
bt:
	if bl != 0 {
		aC = ab
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if bm == 0 {
		aC = bm
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if fk&15 != 1 {
		aC = aB
		goto g
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	if fl != 3405 {
		aC = aB
		goto g
	}
	if E == ay {
		goto bD
	}
	ci = 0
bE:
	cm = ci
	goto bB
g:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay
	cj = aC
	goto bu
bD:
	ci = 6
	goto bE
bv:
	bn = 1
	m.StepsLeft = b - 1
	fn = Fn8624(m, E, 140, bn, aa)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == bn {
		cn = cj
		co = bl
		cp = bn
		goto t
	}
	bo = fn
	goto bw
bx:
	cl = bo
	goto bA
by:
	ck = 6
	goto bz
bC:
	m.G0 = aa + 32
	cq = cm
	goto s
aa:
	if ad != 0 {
		cw = ad
		v = Y
		goto ae
	}
	F = ad
	G = Y
	goto b
ac:
	cs = *(*int32)(unsafe.Add(a, uint32(d+12)))
	fD = base.B2i32(cs != 3)
	if cs != 3 {
		F = fD
		G = aD
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cu = base.B2i32(ct != 3)
	if ct != 3 {
		F = cu
		G = aD
		goto b
	}
	cv = cu
	goto ad
af:
	if d == 0 {
		goto bF
	}
	if d&2 == 0 {
		ah = d
		x = c
		K = d + 4
		ai = v
		aj = g
		goto e
	}
bF:
	cx = 18723972
	switch d {
	case 0:
		ah = d
		x = c
		K = cx
		ai = v
		aj = g
		goto e
	default:
		bz = d
		bA = c
		bB = cx
		bC = v
		aS = g
		goto l
	case 2:
		goto bG
	case 6:
	}
	ah = d
	x = c
	K = 18723968
	ai = v
	aj = g
	goto e
bG:
	ah = d
	x = c
	K = 18723964
	ai = v
	aj = g
	goto e
ag:
	cy = base.B2i32(d == 3)
	if d == 3 {
		bz = d
		bA = c
		bB = cy
		bC = aE
		aS = g
		goto l
	}
	cz = cy
	goto ah
ai:
	cA = 12
	fH = *(*int32)(unsafe.Add(a, uint32(d+cA)))
	cB = 16
	fI = *(*int32)(unsafe.Add(a, uint32(d+cB)))
	fJ = *(*int32)(unsafe.Add(a, uint32(c+cA)))
	fK = *(*int32)(unsafe.Add(a, uint32(c+cB)))
	aF = fK
	aG = fH
	aH = fJ
	aI = fI
	goto aj
ak:
	m.StepsLeft = b - 1
	fM = Fn6875(m, d, aG, aI, aH, aF, 47)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		o = d
		p = aF
		q = aG
		r = aH
		s = aI
		t = 4
		goto a
	}
	bq = fM
	goto al
am:
	m.StepsLeft = b
	return bq
an:
	cC = 0
	fQ = m.G1
	if fQ == 2 {
		goto bH
	}
	br = H
	bs = I
	bt = 47
	cD = cC
bI:
	fZ = m.G1
	if fZ == 2 {
		goto bJ
	}
	bu = cC
bK:
	f6 = m.G1
	if f6 == 0 {
		goto bL
	}
	aK = br
	aL = bs
	w = cD
bM:
	f8 = m.G1
	cE = 0
	if base.B2i32(f8 == cE)|base.B2i32(bu == cE) != 0 {
		goto bN
	}
bO:
	ga = m.G1
	if ga == 0 {
		goto bP
	}
	bv = aK
bQ:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(bu == 1) != 0 {
		goto bR
	}
	cF = aL
bS:
	gg = m.G1
	if gg == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gr = m.G1
	if gr == 1 {
		o = H
		p = I
		q = ae
		r = af
		s = ag
		t = 5
		goto a
	}
	bx = cI
	goto ao
bH:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 16
	fU = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fW = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	br = fV
	bs = fW
	bt = fX
	cD = fY
	goto bI
v:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = cH
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = cG
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = w
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 16
	cI = 0
	goto u
bJ:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	bu = f5
	goto bK
bL:
	f7 = m.G0
	J = f7 - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = br
	aK = J + 12
	aL = J + 8
	w = J
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn5882(m, aK, aL)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		cG = aK
		cH = 0
		goto v
	}
	goto bO
bP:
	gb = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bv = gc
	goto bQ
bR:
	bw = 1
	m.StepsLeft = b - 1
	ge = Fn8624(m, bv, bt, bw, w)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == bw {
		cG = bv
		cH = bw
		goto v
	}
	cF = ge
	goto bS
bT:
	m.G0 = w + 16
	cI = cF
	goto u
ap:
	m.StepsLeft = b
	return bx
aq:
	cJ = 0
	gu = m.G1
	if gu == 2 {
		goto bU
	}
	cK = cJ
bV:
	gB = m.G1
	if gB == 2 {
		goto bW
	}
	cL = cJ
bX:
	gI = m.G1
	if gI == 0 {
		goto bY
	}
	by = cK
bZ:
	gK = m.G1
	cM = 0
	if base.B2i32(gK == cM)|base.B2i32(cL == cM) != 0 {
		goto b0
	}
b1:
	gM = m.G1
	if gM == 0 {
		goto b2
	}
b3:
	gX = m.G1
	if gX == 1 {
		o = aN
		p = aO
		q = aP
		r = aQ
		s = aR
		t = 6
		goto a
	}
	goto ar
bU:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	cK = gA
	goto bV
b4:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = cN
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	cO = 4
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + cO
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = by
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + cO
	goto b3
bW:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	cL = gH
	goto bX
bY:
	gJ = *(*int32)(unsafe.Add(a, _consts[76]))
	by = gJ
	goto bZ
b0:
	cN = 0
	m.StepsLeft = b - 1
	Fn3992(m, by, 16950635, cN)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		goto b4
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cP = 18723900
	goto au
av:
	cQ = bB
	goto aw
ax:
	g1 = *(*int32)(unsafe.Add(a, uint32(K)))
	g2 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	g3 = *(*int32)(unsafe.Add(a, uint32(x+12)))
	aT = g1
	bD = g3
	bE = g2
	goto ay
az:
	m.StepsLeft = b - 1
	g5 = Fn6871(m, aT, bE, bD)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		o = aT
		p = bD
		q = bE
		r = ai
		s = aj
		t = 7
		goto a
	}
	cR = g5
	goto aA
aB:
	m.StepsLeft = b
	return cR
}
func Fn7050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cW = *(*int32)(unsafe.Add(a, _consts[14]))
	aK = cW
	goto ai
aj:
	m.StepsLeft = b - 1
	cY = Fn3062(m, aK, at)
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
	dG = Fn7621(m, aD, aR, aE)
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
	Fn7607(m, aF, aD)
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
	dW = Fn3076(m, g, k)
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
	d5 = Fn3096(m, g, aH)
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
	d9 = *(*int32)(unsafe.Add(a, _consts[55]))
	aI = d9
	goto T
U:
	m.StepsLeft = b - 1
	Fn3992(m, aI, 16909890, 0)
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
	ee = *(*int32)(unsafe.Add(a, _consts[82]))
	bp = ee
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3992(m, bp, 16862562, ac)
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
func Fn7051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cn, co, cp, cq, cr, c, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, X, aQ, z, aR, aS, g int32
	var bE, aT, Y, bF, Z, aa, ab, ac, ad, ae, af, ag, ah, cL, cM, cN int32
	var cO, cP, cQ, cR, n, cS, cT, cU, cV, A, B, f, ao, cW, bG, bH int32
	var cX, cY, cZ, c0, c1, ap, c2, c3, c4, c5, aq, aU, aV, bI, c6, c7 int32
	var c8, c9, da, db, dc, bJ, dd, de, aW, df, bK, dg, dh, bL, di, dj int32
	var dk, dl, dm, dn, do, ar, dp, dq, dr, bM, ds, ai, dt, du, as, dv int32
	var bN, dw, aX, dx, dy, dz, dA, dB, aY, dC, dD, dE, aZ, bO, a0, dF int32
	var dG, dH, dI, dJ, dK, dL, at, dM, dN, aj, au, a1, dO, bP, bQ, dP int32
	var dQ, ak, dR, av, dS, a2, a3, dT, bR, dU, dV, o, dW, dX, dY, dZ int32
	var d0, a4, d1, a5, a6, a7, d2, d3, d4, d5, d6, d7, a8, d8, d9, ea int32
	var bS, bT, eb, bU, p, ec, aw, ed, bV, bW, h, bX, q, r, s, t int32
	var u, v, a9, bY, bZ, b0, b1, w, b2, ee, b3, b4, b5, C, b6, ax int32
	var x, ay, y, ef, az, eg, b7, eh, D, i, ei, aA, ej, E, ek, aB int32
	var el, em, ba, en, bb, bc, eo, ep, aC, aD, al, am, eq, er, es, et int32
	var eu, ev, bd, ew, ex, ey, aE, be, aF, ez, eA, eB, eC, eD, eE, eF int32
	var bf, eG, b8, eH, eI, aG, eJ, b9, eK, eL, ca, cb, eM, eN, eO, eP int32
	var eQ, eR, bg, eS, eT, eU, cc, eV, aH, eW, cd, F, j, k, l, eX int32
	var ce, aI, cf, bh, bi, bj, eY, cg, bk, bl, bm, bn, bo, eZ, e0, aJ int32
	var e1, e2, e3, an, aK, aL, bp, aM, aN, e4, e5, e6, e7, aO, aP, ch int32
	var ci, cj, ck, cl, cm, e8, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, e9, fa, fb, fc, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, fd, fe, ff, fg, fh, fi, d, fj int32
	var fk, fl int32
	_, _ = e5, fa
	e = 0
	cn = m.G1
	if cn == 2 {
		goto l
	}
	X = l0
	aQ = l1
	z = l2
	aR = l3
	aS = l4
	g = l5
	bE = e
	aT = e
	Y = e
	bF = e
	Z = e
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
	ah = e
m:
	cL = m.G1
	if cL == 2 {
		goto n
	}
	n = e
o:
	cS = m.G1
	if cS == 0 {
		goto p
	}
	A = aQ
	B = aS
	f = bE
	ao = bF
q:
	cW = m.G1
	bG = 0
	if base.B2i32(cW == bG)|base.B2i32(n == bG) != 0 {
		goto r
	}
	ai = aT
s:
	dt = m.G1
	if dt == 0 {
		goto t
	}
	as = X
u:
	dv = m.G1
	if as != 0 {
		goto v
	}
	bN = 1
w:
	if bN != 0 {
		goto x
	}
	p = ai
y:
	ec = m.G1
	if ec != 0 {
		goto z
	}
	aw = base.B2i32(z <= 0)
A:
	ed = m.G1
	if ed == 0 {
		goto B
	}
	bW = aw
	h = Z
	bX = aa
	q = ac
	r = ad
	s = ae
	t = af
	u = ag
	v = ah
C:
	a9 = bW
	bY = A
	bZ = B
	b0 = g
	b1 = Y
	w = bX
	b2 = ab
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = m.G1
	if ee == 0 {
		goto E
	}
	b4 = bY
	b5 = b0
F:
	C = a9
	b6 = b4
	ax = bZ
	x = b5
	ay = b1
	y = b2
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = m.G1
	if ef != 0 {
		goto H
	}
	az = base.B2i32(f == 2)
I:
	eg = m.G1
	if eg == 0 {
		goto J
	}
	aC = az
	aD = ax
	al = ay
	am = y
K:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(n == 2) != 0 {
		goto L
	}
	aH = aC
M:
	eW = m.G1
	if aH&-3 != 0 {
		goto N
	}
	cd = 1
O:
	if cd == 0 {
		an = C
		aK = aH
		aL = aD
		bp = x
		aM = al
		aN = am
		goto P
	}
	F = aH
	j = aD
	k = al
	l = am
b:
	eX = m.G1
	if eX == 0 {
		goto Q
	}
	bh = C
	bi = F
	bj = x
R:
	eY = m.G1
	if eY == 0 {
		goto S
	}
	cg = bh
	bk = bi
	bl = j
	bm = bj
	bn = k
	bo = l
T:
	eZ = m.G1
	if eZ == 0 {
		goto U
	}
	aJ = cg
V:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(n == 3) != 0 {
		goto W
	}
X:
	e3 = m.G1
	if e3 == 0 {
		goto Y
	}
	an = aJ
	aK = bk
	aL = bl
	bp = bm
	aM = bn
	aN = bo
P:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(n == 4) != 0 {
		goto Z
	}
aa:
	e7 = m.G1
	if e7 == 0 {
		goto ab
	}
	cj = an
	ck = aK
	cl = bp
	cm = w
ac:
	e8 = m.G1
	if e8 == 0 {
		goto c
	}
	bq = cj
	br = ck
	bs = aL
	bt = cl
	bu = aM
	bv = h
	bw = cm
	bx = aN
	by = q
	bz = r
	bA = s
	bB = t
	bC = u
	bD = v
e:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(n == 5) != 0 {
		goto ad
	}
c:
	fc = m.G1
	if fc == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 76
	cr = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = cs
	aQ = cK
	z = ct
	aR = cu
	aS = cv
	g = cw
	bE = cx
	aT = cz
	Y = cy
	bF = cA
	Z = cB
	aa = cC
	ab = cD
	ac = cE
	ad = cF
	ae = cG
	af = cH
	ag = cI
	ah = cJ
	goto m
a:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = W
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = V
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 76
	m.StepsLeft = b
	return 0
n:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	n = cR
	goto o
p:
	cT = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	cV = *(*int32)(unsafe.Add(a, uint32(aS+60)))
	A = aQ - X
	B = cV
	f = cT
	ao = cU
	goto q
r:
	bH = 0
	cX = m.G1
	if cX == 2 {
		goto af
	}
	aq = X
	aU = A
	aV = B
	bI = bH
ag:
	c6 = m.G1
	if c6 == 2 {
		goto ah
	}
	bJ = bH
ai:
	dd = m.G1
	if dd == 0 {
		goto aj
	}
	aW = bI
ak:
	df = m.G1
	bK = 0
	if base.B2i32(df == bK)|base.B2i32(bJ == bK) != 0 {
		goto al
	}
	bL = aq
am:
	di = m.G1
	if di == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ds = m.G1
	if ds == 1 {
		G = X
		H = A
		I = B
		J = g
		K = aT
		L = Y
		N = Z
		O = aa
		P = ab
		Q = ac
		R = ad
		S = ae
		T = af
		U = ag
		V = ah
		W = 0
		goto a
	}
	ai = bM
	goto s
af:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 16
	c1 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = c2
	aU = c3
	aV = c4
	bI = c5
	goto ag
ao:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aW
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	bM = 0
	goto f
ah:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bJ = dc
	goto ai
aj:
	de = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = de
	goto ak
al:
	m.StepsLeft = b - 1
	dg = Fn7526(m, aW, aq, aU, aV)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto ao
	}
	bL = dg
	goto am
an:
	bM = bL
	goto f
t:
	du = *(*int32)(unsafe.Add(a, uint32(g+8)))
	as = base.B2i32(du == 0)
	goto u
v:
	bN = dv
	goto w
x:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(n == 1) != 0 {
		goto ap
	}
	bU = ai
aq:
	p = bU
	goto y
ap:
	aX = 0
	dx = m.G1
	if dx == 2 {
		goto ar
	}
	aZ = ai
	bO = aX
	a0 = aX
as:
	dF = m.G1
	if dF == 2 {
		goto at
	}
	at = aX
au:
	dM = m.G1
	if dM == 0 {
		goto av
	}
	au = aZ
	a1 = bO
aw:
	dO = m.G1
	bP = 0
	if base.B2i32(dO == bP)|base.B2i32(at == bP) != 0 {
		goto ax
	}
	ak = au
ay:
	dR = m.G1
	if dR != 0 {
		goto az
	}
	av = base.B2i32(ak&1 == 0)
aA:
	dS = m.G1
	if dS == 0 {
		goto aB
	}
	a3 = ak
aC:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(at == 1) != 0 {
		goto aD
	}
aE:
	dV = m.G1
	if dV == 0 {
		goto aF
	}
	o = a3
aG:
	dW = m.G1
	if dW == 0 {
		goto aH
	}
aI:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(at == 2) != 0 {
		goto aJ
	}
aK:
	d0 = m.G1
	if d0 == 0 {
		goto aL
	}
	a4 = o
g:
	d1 = m.G1
	if d1 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bT = 1
	eb = m.G1
	if eb == bT {
		G = as
		H = A
		I = B
		J = g
		K = ai
		L = Y
		N = Z
		O = aa
		P = ab
		Q = ac
		R = ad
		S = ae
		T = af
		U = ag
		V = ah
		W = bT
		goto a
	}
	bU = bS
	goto aq
ar:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aY)))
	dD = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aZ = dC
	bO = dE
	a0 = dD
	goto as
d:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = a7
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a5
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a6
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	bS = 0
	goto h
at:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	at = dL
	goto au
av:
	dN = m.G0
	aj = dN - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 0
	au = aj + 8 | 1
	a1 = aj
	goto aw
ax:
	bQ = 1
	m.StepsLeft = b - 1
	dP = Fn7512(m, 18690632, au, bQ)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == bQ {
		a5 = au
		a6 = a0
		a7 = 0
		goto d
	}
	ak = dP
	goto ay
az:
	av = a0
	goto aA
aB:
	if av != 0 {
		o = ak
		goto aG
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ak&-2)))
	if a2&255 == 14 {
		a4 = a2
		goto g
	}
	a3 = a2
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4012(m, 16846957, 0)
	a = m.M
	b = m.StepsLeft
	bR = 1
	dU = m.G1
	if dU == bR {
		a5 = a3
		a6 = av
		a7 = bR
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	if o == 0 {
		goto i
	}
	if o&2 != 0 {
		goto i
	}
	dX = *(*int32)(unsafe.Add(a, uint32(o)))
	if dX&31 == 20 {
		a4 = o
		goto g
	}
i:
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4012(m, 16846957, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		a5 = o
		a6 = av
		a7 = 2
		goto d
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.G0 = a1 + 16
	bS = a4
	goto h
z:
	aw = as
	goto A
B:
	if aw != 0 {
		bq = aw
		br = A
		bs = B
		bt = g
		bu = Y
		bv = Z
		bw = aa
		bx = ab
		by = ac
		bz = ad
		bA = ae
		bB = af
		bC = ag
		bD = ah
		goto e
	}
	bV = 1
	bW = 0
	h = f + 36
	bX = bV
	q = z - bV
	r = f + 16
	s = f + 28
	t = f + 12
	u = f + 44
	v = f + 48
	goto C
E:
	b3 = a9 << 2
	b4 = b3
	b5 = aR + b3
	goto F
H:
	az = b6
	goto I
J:
	if az != 0 {
		F = az
		j = ax
		k = ay
		l = y
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	eh = base.B2i32(b7 == 0)
	if b7 == 0 {
		cg = C
		bk = eh
		bl = ax
		bm = x
		bn = ay
		bo = y
		goto T
	}
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	ei = base.B2i32(i <= D)
	if i <= D {
		F = D
		j = i
		k = ei
		l = y
		goto b
	}
	if D < 0 {
		goto aN
	}
	E = D
aO:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ek&32 == 0 {
		goto aP
	}
	em = *(*int32)(unsafe.Add(a, uint32(u)))
	ba = *(*int32)(unsafe.Add(a, uint32(em+E<<2)))
	if ba == -1 {
		F = E
		j = i
		k = ba
		l = y
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(v)))
	bb = ba
	bc = en
aQ:
	eo = *(*int32)(unsafe.Add(a, uint32(t)))
	ep = *(*int32)(unsafe.Add(a, uint32(bc+E<<2)))
	aC = ep - bb
	aD = bc
	al = bb
	am = eo
	goto K
aN:
	aA = D + i
	ej = base.B2i32(aA <= 0)
	if aA <= 0 {
		F = aA
		j = i
		k = ej
		l = y
		goto b
	}
	E = aA
	goto aO
aP:
	aB = *(*int32)(unsafe.Add(a, uint32(h+E<<2)))
	el = base.B2i32(aB == -1)
	if aB == -1 {
		F = E
		j = i
		k = aB
		l = el
		goto b
	}
	bb = aB
	bc = h + i<<2
	goto aQ
L:
	er = m.G1
	if er == 2 {
		goto aR
	}
	aE = am
	be = al
	aF = aC
aS:
	ez = m.G1
	if ez == 2 {
		goto aT
	}
	bf = 0
aU:
	eG = m.G1
	b8 = 0
	if base.B2i32(eG == b8)|base.B2i32(bf == b8) != 0 {
		goto aV
	}
	aG = aF
aW:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(bf == 1) != 0 {
		goto aX
	}
aY:
	eL = m.G1
	if eL == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eV = m.G1
	if eV == 1 {
		G = C
		H = aC
		I = aD
		J = x
		K = p
		L = al
		N = h
		O = w
		P = am
		Q = q
		R = r
		S = s
		T = t
		U = u
		V = v
		W = 2
		goto a
	}
	aH = cc
	goto M
aR:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 12
	ev = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bd)))
	ex = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	aE = ew
	be = ex
	aF = ey
	goto aS
k:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = cb
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aE
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = ca
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 12
	cc = 0
	goto j
aT:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bf = eF
	goto aU
aV:
	m.StepsLeft = b - 1
	eH = Fn7621(m, aE, be, aF)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		ca = aF
		cb = 0
		goto k
	}
	aG = eH
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn7607(m, aG, aE)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	eK = m.G1
	if eK == b9 {
		ca = aG
		cb = b9
		goto k
	}
	goto aY
aZ:
	cc = aG
	goto j
N:
	cd = eW
	goto O
Q:
	ce = x + 4
	aI = C + 1
	cf = base.B2i32(z != aI)
	if z != aI {
		C = aI
		b6 = cf
		ax = j
		x = ce
		ay = k
		y = l
		goto G
	}
	bh = aI
	bi = cf
	bj = ce
	goto R
S:
	if w == 0 {
		goto c
	}
	bq = bh
	br = bi
	bs = j
	bt = bj
	bu = k
	bv = h
	bw = w
	bx = l
	by = q
	bz = r
	bA = s
	bB = t
	bC = u
	bD = v
	goto e
U:
	e0 = *(*int32)(unsafe.Add(a, _consts[55]))
	aJ = e0
	goto V
W:
	m.StepsLeft = b - 1
	Fn3992(m, aJ, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		G = aJ
		H = bk
		I = bl
		J = bm
		K = p
		L = bn
		N = h
		O = w
		P = bo
		Q = q
		R = r
		S = s
		T = t
		U = u
		V = v
		W = 3
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	e5 = Fn4774(m, ao, p, aK)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		G = an
		H = aK
		I = aL
		J = bp
		K = p
		L = aM
		N = h
		O = w
		P = aN
		Q = q
		R = r
		S = s
		T = t
		U = u
		V = v
		W = 4
		goto a
	}
	goto aa
ab:
	aO = base.B2i32(an == q)
	aP = 0
	ch = an + 1
	ci = base.B2i32(aO == aP)
	if aO == aP {
		a9 = ch
		bY = ci
		bZ = aL
		b0 = aO
		b1 = aM
		w = aP
		b2 = aN
		goto D
	}
	cj = ch
	ck = ci
	cl = aO
	cm = aP
	goto ac
ad:
	m.StepsLeft = b - 1
	fa = Fn4774(m, ao, p, 2)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		G = bq
		H = br
		I = bs
		J = bt
		K = p
		L = bu
		N = bv
		O = bw
		P = bx
		Q = by
		R = bz
		S = bA
		T = bB
		U = bC
		V = bD
		W = 5
		goto a
	}
	goto c
ae:
	m.StepsLeft = b
	return 0
}
func Fn7199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	aY = 18079333
V:
	if J != 0 {
		goto W
	}
	aZ = 18079333
X:
	cm = 17012822
	cn = m.G0
	o = cn - 32
	m.G0 = o
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if ab != 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	cp = Fn9833(m, i, base.I32_extend8_s(ab))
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
	aY = 18079328
	goto V
W:
	aZ = 18079323
	goto X
aa:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(o))) = Z
	ac = 17012823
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
	co = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
	ai = 16998832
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
	cM = Fn9676(m, 18693232, ai, y)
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
	ap = 16998832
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
	dl = Fn9676(m, 18693232, ap, z)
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
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 16993178
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e + 2
	S = c - -64
	goto C
D:
	bq = 0
	dA = m.G1
	if dA == 2 {
		goto aC
	}
	au = 16998774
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
	dS = Fn9676(m, 18693232, au, A)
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
	bx = 16993177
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
	bx = 18079333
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
	aB = 16998758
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
	eq = Fn9676(m, 18693232, aB, V)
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
	eH = 17012822
	eI = m.G0
	p = eI - 32
	m.G0 = p
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if aI != 0 {
		goto a4
	}
a5:
	m.StepsLeft = b - 1
	eK = Fn9833(m, s, base.I32_extend8_s(aI))
	a = m.M
	b = m.StepsLeft
	W = eK
e:
	m.G0 = p + 32
	bQ = W - s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16993178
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
	aJ = 17012823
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
	eJ = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
	aQ = 16998774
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
	e6 = Fn9676(m, 18693232, aQ, Y)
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
func Fn7266(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cf, cg, ch, ci, cj, a8, ck, cl, f, a9, cm, cn, co, cp, cq int32
	var cr, cs, ba, ct, cu, ae, cv, bb, cw, cx, cy, cz, cA, E, cB, cC int32
	var cD, cE, bc, bd, c, be, cF, cG, cH, cI, cJ, cK, cL, af, cM, cN int32
	var bf, ag, F, bg, bh, cO, cP, bi, ah, ai, d, o, cQ, bj, aj, cR int32
	var bk, ak, i, j, G, cS, al, cT, bl, am, an, bm, cU, p, cV, cW int32
	var H, cX, cY, ao, cZ, bn, ap, aq, bo, c0, q, c1, c2, I, c3, c4 int32
	var ar, c5, bp, as, at, bq, c6, r, c7, c8, J, c9, br, au, da, bs int32
	var av, k, K, db, aw, dc, bt, ax, ay, bu, dd, s, de, df, L, dg int32
	var dh, az, di, bv, aA, aB, bw, dj, t, dk, dl, N, dm, bx, O, dn int32
	var aC, do, by, aD, aE, bz, dp, u, dq, dr, P, ds, dt, aF, du, bA int32
	var aG, aH, bB, dv, v, dw, dx, Q, dy, bC, bD, aI, R, dz, bE, w int32
	var bF, dA, dB, g, dC, bG, dD, dE, bH, bI, bJ, dF, aJ, bK, l, dG int32
	var dH, aK, dI, bL, aL, aM, bM, dJ, x, dK, dL, S, dM, bN, bO, e int32
	var bP, bQ, bR, aN, bS, bT, n, T, dN, aO, dO, bU, aP, aQ, bV, dP int32
	var y, dQ, dR, U, dS, dT, aR, dU, bW, aS, aT, bX, dV, z, dW, dX int32
	var V, dY, dZ, aU, bY, d0, aV, d1, bZ, aW, aX, b0, d2, A, d3, d4 int32
	var W, d5, X, d6, d7, Y, d8, d9, b1, Z, ea, aY, eb, b2, aZ, a0 int32
	var b3, ec, B, ed, ee, aa, ef, b4, eg, a1, eh, b5, a2, a3, b6, ei int32
	var C, ej, ek, ab, el, a4, b7, em, en, b8, eo, ep, b9, ca, cb, eq int32
	var er, es, et, eu, ev, ac, ew, ex, ey, ez, eA, eB, a5, eC, cc, a6 int32
	var a7, cd, eD, D, eE, eF, ad, eG, eH, eI, eJ, eK, eL, eM, ce, eN int32
	var eO, eP int32
	h = 0
	cf = m.G1
	if cf == 2 {
		goto F
	}
	f = l0
	a9 = h
G:
	cm = m.G1
	if cm == 2 {
		goto H
	}
	ba = h
I:
	ct = m.G1
	if ct == 0 {
		goto J
	}
	ae = a9
K:
	cv = m.G1
	bb = 0
	if base.B2i32(cv == bb)|base.B2i32(ba == bb) != 0 {
		goto L
	}
M:
	eA = m.G1
	if eA == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
F:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(a8)))
	cl = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	f = ck
	a9 = cl
	goto G
P:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = f
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = ae
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 8
	m.StepsLeft = b
	return
H:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ba = cs
	goto I
J:
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = cu
	goto K
L:
	cw = m.G1
	if cw == 2 {
		goto Q
	}
	bc = 0
	bd = h
	c = ae
	be = h
R:
	cF = m.G1
	if cF == 2 {
		goto S
	}
	af = h
T:
	cM = m.G1
	if cM == 0 {
		goto U
	}
	ah = bc
	ai = bd
	d = h
	o = be
V:
	cQ = m.G1
	if cQ == 0 {
		goto W
	}
	aI = ah
	R = ai
X:
	dz = m.G1
	if R != 0 {
		goto Y
	}
	bE = 1
Z:
	if bE != 0 {
		goto aa
	}
	bI = aI
	bJ = R
ab:
	dF = m.G1
	if dF == 0 {
		goto ac
	}
	a4 = bI
	b7 = bJ
ad:
	em = m.G1
	if em == 0 {
		goto ae
	}
af:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(af == 1) != 0 {
		goto ag
	}
ah:
	ep = m.G1
	if ep == 0 {
		goto ai
	}
D:
	ez = m.G1
	if ez == 1 {
		goto P
	}
	goto M
Q:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	cC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bc = cE
	bd = cC
	c = cB
	be = cD
	goto R
E:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = cb
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = c
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = o
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 16
	goto D
S:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	af = cL
	goto T
U:
	cN = m.G0
	bf = cN - 16
	m.G0 = bf
	ag = *(*int32)(unsafe.Add(a, uint32(c+204)))
	if ag != 0 {
		goto aj
	}
ak:
	F = *(*int32)(unsafe.Add(a, uint32(c+212)))
	bg = 0
	bh = base.B2i32(F == bg)
	if bh == bg {
		goto al
	}
am:
	bi = *(*int32)(unsafe.Add(a, uint32(c+276)))
	ah = base.B2i32(bi == 0)
	ai = bh
	d = bi
	o = bf
	goto V
aj:
	m.StepsLeft = b - 1
	Fn5872(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4540(m, ag)
	a = m.M
	b = m.StepsLeft
	goto ak
al:
	cO = *(*int32)(unsafe.Add(a, uint32(F+20)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if !(5 <= uint32(cP)) {
	}
	m.StepsLeft = b - 1
	Fn4614(m, cO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4614(m, F)
	a = m.M
	b = m.StepsLeft
	goto am
W:
	if ah == 0 {
		goto an
	}
ao:
	bC = *(*int32)(unsafe.Add(a, uint32(c+124)))
	if bC != 0 {
		goto ap
	}
aq:
	bD = *(*int32)(unsafe.Add(a, uint32(c+128)))
	aI = bD
	R = base.B2i32(bD == 0)
	goto X
an:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bj - 1 {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
	default:
		a4 = bj
		b7 = ai
		goto ad
	}
a:
	O = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dn = m.G0
	aC = dn - 16
	m.G0 = aC
	if O == 0 {
		goto p
	}
	do = *(*int32)(unsafe.Add(a, _consts[73]))
	if do != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn9848(m, O)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = aC + 16
	dt = m.G0
	aF = dt - 16
	m.G0 = aF
	if d == 0 {
		goto q
	}
	du = *(*int32)(unsafe.Add(a, _consts[73]))
	if du != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn9848(m, d)
	a = m.M
	b = m.StepsLeft
q:
	m.G0 = aF + 16
	goto ao
as:
	au = *(*int32)(unsafe.Add(a, uint32(d+4)))
	da = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bs = au + da<<2
	if uint32(bs) <= uint32(au) {
		goto a
	}
	av = au
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(av)))
	if k != 0 {
		goto aw
	}
ax:
	bx = av + 4
	if uint32(bx) < uint32(bs) {
		av = bx
		goto av
	}
	goto a
ar:
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cR = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bk = aj + cR<<2
	if uint32(bk) <= uint32(aj) {
		goto a
	}
	ak = aj
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(ak)))
	if i != 0 {
		goto az
	}
aA:
	br = ak + 4
	if uint32(br) < uint32(bk) {
		ak = br
		goto ay
	}
	goto a
az:
	j = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if j != 0 {
		goto aB
	}
aC:
	c4 = m.G0
	ar = c4 - 16
	m.G0 = ar
	if i == 0 {
		goto r
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[73]))
	if c5 != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn9848(m, i)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = ar + 16
	goto aA
aB:
	G = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cS = m.G0
	al = cS - 16
	m.G0 = al
	if G == 0 {
		goto s
	}
	cT = *(*int32)(unsafe.Add(a, _consts[73]))
	if cT != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn9848(m, G)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = al + 16
	cY = m.G0
	ao = cY - 16
	m.G0 = ao
	if j == 0 {
		goto t
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[73]))
	if cZ != 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn9848(m, j)
	a = m.M
	b = m.StepsLeft
t:
	m.G0 = ao + 16
	goto aC
aE:
	bl = *(*int32)(unsafe.Add(a, _consts[85]))
	if bl == 0 {
		goto aG
	}
	p = bl
aH:
	if p == 0 {
		H = p
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, _consts[86]))
	if cV != 0 {
		H = p
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(p+328)))
	m.StepsLeft = b - 1
	Fn4537(m, cW, G)
	a = m.M
	b = m.StepsLeft
	goto s
b:
	m.StepsLeft = b - 1
	cX = Fn4447(m, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, cX, G)
	a = m.M
	b = m.StepsLeft
	goto s
aG:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	an = 0
	if am == an {
		H = an
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if bm == 0 {
		H = an
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	p = cU
	goto aH
aF:
	bn = *(*int32)(unsafe.Add(a, _consts[85]))
	if bn == 0 {
		goto aI
	}
	q = bn
aJ:
	if q == 0 {
		I = q
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[86]))
	if c1 != 0 {
		I = q
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(q+328)))
	m.StepsLeft = b - 1
	Fn4537(m, c2, j)
	a = m.M
	b = m.StepsLeft
	goto t
c:
	m.StepsLeft = b - 1
	c3 = Fn4447(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, c3, j)
	a = m.M
	b = m.StepsLeft
	goto t
aI:
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ap
	aq = 0
	if ap == aq {
		I = aq
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	if bo == 0 {
		I = aq
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	q = c0
	goto aJ
aD:
	bp = *(*int32)(unsafe.Add(a, _consts[85]))
	if bp == 0 {
		goto aK
	}
	r = bp
aL:
	if r == 0 {
		J = r
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[86]))
	if c7 != 0 {
		J = r
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(r+328)))
	m.StepsLeft = b - 1
	Fn4537(m, c8, i)
	a = m.M
	b = m.StepsLeft
	goto r
d:
	m.StepsLeft = b - 1
	c9 = Fn4447(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, c9, i)
	a = m.M
	b = m.StepsLeft
	goto r
aK:
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = as
	at = 0
	if as == at {
		J = at
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(as+28)))
	if bq == 0 {
		J = at
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	r = c6
	goto aL
aw:
	K = *(*int32)(unsafe.Add(a, uint32(k+12)))
	db = m.G0
	aw = db - 16
	m.G0 = aw
	if K == 0 {
		goto u
	}
	dc = *(*int32)(unsafe.Add(a, _consts[73]))
	if dc != 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn9848(m, K)
	a = m.M
	b = m.StepsLeft
u:
	m.G0 = aw + 16
	dh = m.G0
	az = dh - 16
	m.G0 = az
	if k == 0 {
		goto v
	}
	di = *(*int32)(unsafe.Add(a, _consts[73]))
	if di != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn9848(m, k)
	a = m.M
	b = m.StepsLeft
v:
	m.G0 = az + 16
	goto ax
aM:
	bt = *(*int32)(unsafe.Add(a, _consts[85]))
	if bt == 0 {
		goto aO
	}
	s = bt
aP:
	if s == 0 {
		L = s
		goto e
	}
	de = *(*int32)(unsafe.Add(a, _consts[86]))
	if de != 0 {
		L = s
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(s+328)))
	m.StepsLeft = b - 1
	Fn4537(m, df, K)
	a = m.M
	b = m.StepsLeft
	goto u
e:
	m.StepsLeft = b - 1
	dg = Fn4447(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, dg, K)
	a = m.M
	b = m.StepsLeft
	goto u
aO:
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = ax
	ay = 0
	if ax == ay {
		L = ay
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	if bu == 0 {
		L = ay
		goto e
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	s = dd
	goto aP
aN:
	bv = *(*int32)(unsafe.Add(a, _consts[85]))
	if bv == 0 {
		goto aQ
	}
	t = bv
aR:
	if t == 0 {
		N = t
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, _consts[86]))
	if dk != 0 {
		N = t
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t+328)))
	m.StepsLeft = b - 1
	Fn4537(m, dl, k)
	a = m.M
	b = m.StepsLeft
	goto v
f:
	m.StepsLeft = b - 1
	dm = Fn4447(m, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, dm, k)
	a = m.M
	b = m.StepsLeft
	goto v
aQ:
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	aB = 0
	if aA == aB {
		N = aB
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	if bw == 0 {
		N = aB
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	t = dj
	goto aR
at:
	by = *(*int32)(unsafe.Add(a, _consts[85]))
	if by == 0 {
		goto aS
	}
	u = by
aT:
	if u == 0 {
		P = u
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, _consts[86]))
	if dq != 0 {
		P = u
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(u+328)))
	m.StepsLeft = b - 1
	Fn4537(m, dr, O)
	a = m.M
	b = m.StepsLeft
	goto p
g:
	m.StepsLeft = b - 1
	ds = Fn4447(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, ds, O)
	a = m.M
	b = m.StepsLeft
	goto p
aS:
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = aD
	aE = 0
	if aD == aE {
		P = aE
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if bz == 0 {
		P = aE
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bz+12)))
	u = dp
	goto aT
au:
	bA = *(*int32)(unsafe.Add(a, _consts[85]))
	if bA == 0 {
		goto aU
	}
	v = bA
aV:
	if v == 0 {
		Q = v
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, _consts[86]))
	if dw != 0 {
		Q = v
		goto h
	}
	dx = *(*int32)(unsafe.Add(a, uint32(v+328)))
	m.StepsLeft = b - 1
	Fn4537(m, dx, d)
	a = m.M
	b = m.StepsLeft
	goto q
h:
	m.StepsLeft = b - 1
	dy = Fn4447(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, dy, d)
	a = m.M
	b = m.StepsLeft
	goto q
aU:
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	aH = 0
	if aG == aH {
		Q = aH
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if bB == 0 {
		Q = aH
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bB+12)))
	v = dv
	goto aV
ap:
	m.StepsLeft = b - 1
	Fn4614(m, bC)
	a = m.M
	b = m.StepsLeft
	goto aq
Y:
	bE = dz
	goto Z
aa:
	w = aI
	bF = R
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = m.G1
	if dA == 0 {
		goto aX
	}
	g = bF
aY:
	dC = m.G1
	bG = 0
	if base.B2i32(dC == bG)|base.B2i32(af == bG) != 0 {
		goto aZ
	}
a0:
	dE = m.G1
	if dE == 0 {
		goto a1
	}
	bH = w
a2:
	bI = bH
	bJ = g
	goto ab
aX:
	dB = *(*int32)(unsafe.Add(a, uint32(w+12)))
	g = dB
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn6332(m, c, w)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		b9 = w
		ca = g
		cb = 0
		goto E
	}
	goto a0
a1:
	if g != 0 {
		w = g
		bF = g
		goto aW
	}
	bH = g
	goto a2
ac:
	aJ = c + 160
	bK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bK != 0 {
		goto a3
	}
a4:
	bO = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if bO != 0 {
		goto a5
	}
a6:
	X = *(*int32)(unsafe.Add(a, uint32(c+132)))
	if X != 0 {
		goto a7
	}
a8:
	Y = *(*int32)(unsafe.Add(a, uint32(c+164)))
	if 2 <= uint32(Y) {
		goto a9
	}
ba:
	b1 = c + 8
	Z = *(*int32)(unsafe.Add(a, uint32(b1)))
	ea = m.G0
	aY = ea - 16
	m.G0 = aY
	if Z == 0 {
		goto w
	}
	eb = *(*int32)(unsafe.Add(a, _consts[73]))
	if eb != 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn9848(m, Z)
	a = m.M
	b = m.StepsLeft
w:
	m.G0 = aY + 16
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b1))) = b4
	eg = m.G0
	a1 = eg - 16
	m.G0 = a1
	if c == b4 {
		goto x
	}
	eh = *(*int32)(unsafe.Add(a, _consts[73]))
	if eh != 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn9848(m, c)
	a = m.M
	b = m.StepsLeft
x:
	m.G0 = a1 + 16
	m.G0 = o + 16
	goto D
a3:
	l = bK
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l+20)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dG
	dH = m.G0
	aK = dH - 16
	m.G0 = aK
	if l == 0 {
		goto y
	}
	dI = *(*int32)(unsafe.Add(a, _consts[73]))
	if dI != 0 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn9848(m, l)
	a = m.M
	b = m.StepsLeft
y:
	m.G0 = aK + 16
	bN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bN != 0 {
		l = bN
		goto bd
	}
	goto a4
be:
	bL = *(*int32)(unsafe.Add(a, _consts[85]))
	if bL == 0 {
		goto bf
	}
	x = bL
bg:
	if x == 0 {
		S = x
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, _consts[86]))
	if dK != 0 {
		S = x
		goto i
	}
	dL = *(*int32)(unsafe.Add(a, uint32(x+328)))
	m.StepsLeft = b - 1
	Fn4537(m, dL, l)
	a = m.M
	b = m.StepsLeft
	goto y
i:
	m.StepsLeft = b - 1
	dM = Fn4447(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, dM, l)
	a = m.M
	b = m.StepsLeft
	goto y
bf:
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = aL
	aM = 0
	if aL == aM {
		S = aM
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	if bM == 0 {
		S = aM
		goto i
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bM+12)))
	x = dJ
	goto bg
a5:
	e = bO
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	bQ = e + 8
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 0 < bR {
		goto bi
	}
bj:
	d0 = m.G0
	aV = d0 - 16
	m.G0 = aV
	if e == 0 {
		goto z
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[73]))
	if d1 != 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn9848(m, e)
	a = m.M
	b = m.StepsLeft
z:
	m.G0 = aV + 16
	if bP != 0 {
		e = bP
		goto bh
	}
	goto a6
bi:
	aN = e + 12
	bS = bR
	bT = 0
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(aN)))
	if n != 0 {
		goto bm
	}
	aU = bS
bn:
	bY = bT + 1
	if bY < aU {
		aN = aN + 4
		bS = aU
		bT = bY
		goto bl
	}
	goto bj
bm:
	T = *(*int32)(unsafe.Add(a, uint32(n+12)))
	dN = m.G0
	aO = dN - 16
	m.G0 = aO
	if T == 0 {
		goto A
	}
	dO = *(*int32)(unsafe.Add(a, _consts[73]))
	if dO != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn9848(m, T)
	a = m.M
	b = m.StepsLeft
A:
	m.G0 = aO + 16
	dT = m.G0
	aR = dT - 16
	m.G0 = aR
	if n == 0 {
		goto B
	}
	dU = *(*int32)(unsafe.Add(a, _consts[73]))
	if dU != 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	Fn9848(m, n)
	a = m.M
	b = m.StepsLeft
B:
	m.G0 = aR + 16
	dZ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aU = dZ
	goto bn
bo:
	bU = *(*int32)(unsafe.Add(a, _consts[85]))
	if bU == 0 {
		goto bq
	}
	y = bU
br:
	if y == 0 {
		U = y
		goto j
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[86]))
	if dQ != 0 {
		U = y
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(y+328)))
	m.StepsLeft = b - 1
	Fn4537(m, dR, T)
	a = m.M
	b = m.StepsLeft
	goto A
j:
	m.StepsLeft = b - 1
	dS = Fn4447(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, dS, T)
	a = m.M
	b = m.StepsLeft
	goto A
bq:
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aP
	aQ = 0
	if aP == aQ {
		U = aQ
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	if bV == 0 {
		U = aQ
		goto j
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	y = dP
	goto br
bp:
	bW = *(*int32)(unsafe.Add(a, _consts[85]))
	if bW == 0 {
		goto bs
	}
	z = bW
bt:
	if z == 0 {
		V = z
		goto k
	}
	dW = *(*int32)(unsafe.Add(a, _consts[86]))
	if dW != 0 {
		V = z
		goto k
	}
	dX = *(*int32)(unsafe.Add(a, uint32(z+328)))
	m.StepsLeft = b - 1
	Fn4537(m, dX, n)
	a = m.M
	b = m.StepsLeft
	goto B
k:
	m.StepsLeft = b - 1
	dY = Fn4447(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, dY, n)
	a = m.M
	b = m.StepsLeft
	goto B
bs:
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aS
	aT = 0
	if aS == aT {
		V = aT
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	if bX == 0 {
		V = aT
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	z = dV
	goto bt
bk:
	bZ = *(*int32)(unsafe.Add(a, _consts[85]))
	if bZ == 0 {
		goto bu
	}
	A = bZ
bv:
	if A == 0 {
		W = A
		goto l
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[86]))
	if d3 != 0 {
		W = A
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(A+328)))
	m.StepsLeft = b - 1
	Fn4537(m, d4, e)
	a = m.M
	b = m.StepsLeft
	goto z
l:
	m.StepsLeft = b - 1
	d5 = Fn4447(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, d5, e)
	a = m.M
	b = m.StepsLeft
	goto z
bu:
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aW
	aX = 0
	if aW == aX {
		W = aX
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	if b0 == 0 {
		W = aX
		goto l
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	A = d2
	goto bv
a7:
	d6 = *(*int32)(unsafe.Add(a, uint32(X+20)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if !(5 <= uint32(d7)) {
	}
	m.StepsLeft = b - 1
	Fn4614(m, d6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4614(m, X)
	a = m.M
	b = m.StepsLeft
	goto a8
a9:
	d8 = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if !(5 <= uint32(d9)) {
	}
	m.StepsLeft = b - 1
	Fn4614(m, d8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4614(m, Y)
	a = m.M
	b = m.StepsLeft
	goto ba
bb:
	b2 = *(*int32)(unsafe.Add(a, _consts[85]))
	if b2 == 0 {
		goto bw
	}
	B = b2
bx:
	if B == 0 {
		aa = B
		goto m
	}
	ed = *(*int32)(unsafe.Add(a, _consts[86]))
	if ed != 0 {
		aa = B
		goto m
	}
	ee = *(*int32)(unsafe.Add(a, uint32(B+328)))
	m.StepsLeft = b - 1
	Fn4537(m, ee, Z)
	a = m.M
	b = m.StepsLeft
	goto w
m:
	m.StepsLeft = b - 1
	ef = Fn4447(m, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, ef, Z)
	a = m.M
	b = m.StepsLeft
	goto w
bw:
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = aZ
	a0 = 0
	if aZ == a0 {
		aa = a0
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	if b3 == 0 {
		aa = a0
		goto m
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	B = ec
	goto bx
bc:
	b5 = *(*int32)(unsafe.Add(a, _consts[85]))
	if b5 == 0 {
		goto by
	}
	C = b5
bz:
	if C == 0 {
		ab = C
		goto n
	}
	ej = *(*int32)(unsafe.Add(a, _consts[86]))
	if ej != 0 {
		ab = C
		goto n
	}
	ek = *(*int32)(unsafe.Add(a, uint32(C+328)))
	m.StepsLeft = b - 1
	Fn4537(m, ek, c)
	a = m.M
	b = m.StepsLeft
	goto x
n:
	m.StepsLeft = b - 1
	el = Fn4447(m, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, el, c)
	a = m.M
	b = m.StepsLeft
	goto x
by:
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = a2
	a3 = 0
	if a2 == a3 {
		ab = a3
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	if b6 == 0 {
		ab = a3
		goto n
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	C = ei
	goto bz
ae:
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4012(m, 16906515, o)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	eo = m.G1
	if eo == b8 {
		b9 = a4
		ca = b7
		cb = b8
		goto E
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	eB = m.G0
	a5 = eB - 16
	m.G0 = a5
	if f == 0 {
		goto C
	}
	eC = *(*int32)(unsafe.Add(a, _consts[73]))
	if eC != 0 {
		goto bA
	}
	m.StepsLeft = b - 1
	Fn9848(m, f)
	a = m.M
	b = m.StepsLeft
C:
	m.G0 = a5 + 16
	goto O
bA:
	cc = *(*int32)(unsafe.Add(a, _consts[85]))
	if cc == 0 {
		goto bB
	}
	D = cc
bC:
	if D == 0 {
		ad = D
		goto o
	}
	eE = *(*int32)(unsafe.Add(a, _consts[86]))
	if eE != 0 {
		ad = D
		goto o
	}
	eF = *(*int32)(unsafe.Add(a, uint32(D+328)))
	m.StepsLeft = b - 1
	Fn4537(m, eF, f)
	a = m.M
	b = m.StepsLeft
	goto C
o:
	m.StepsLeft = b - 1
	eG = Fn4447(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, eG, f)
	a = m.M
	b = m.StepsLeft
	goto C
bB:
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = a6
	a7 = 0
	if a6 == a7 {
		ad = a7
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(a6+28)))
	if cd == 0 {
		ad = a7
		goto o
	}
	eD = *(*int32)(unsafe.Add(a, uint32(cd+12)))
	D = eD
	goto bC
}
func Fn7828(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bz, bA, bB, bC, bD, s, bE, bF, bG, bH, bI, bJ, bK, bL, c int32
	var q, f, al, am, aM, aN, aO, bM, bN, bO, bP, bQ, bR, bS, d, bT int32
	var bU, aP, aQ, x, e, E, bV, y, F, an, aR, P, bW, ao, Q, G int32
	var bX, bY, aS, aT, g, R, r, H, bZ, aU, b0, b1, S, b2, aV, b3 int32
	var b4, aW, aX, b5, ap, T, t, b6, aY, b7, b8, b9, ca, cb, aZ, cc int32
	var cd, U, a0, ce, aq, cf, cg, ch, ci, cj, ck, cl, cm, a1, cn, co int32
	var ar, cp, a2, cq, cr, as, cs, ct, cu, cv, cw, cx, a3, cy, cz, cA int32
	var a4, a5, cB, I, cC, z, V, cD, cE, cF, J, cG, a6, a7, at, K int32
	var W, A, cH, cI, cJ, X, cK, a8, a9, cL, cM, cN, ba, au, u, B int32
	var C, cO, bb, cP, cQ, cR, cS, cT, bc, cU, cV, Y, bd, cW, av, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, be, c5, c6, aw, c7, bf, c8, c9, ax int32
	var da, db, dc, dd, de, df, bg, dg, dh, di, bh, dj, L, dk, D, Z int32
	var dl, dm, dn, N, do, bi, bj, bk, bl, bm, bn, bo, bp, dp, bq, ay int32
	var az, aA, aB, aa, aC, dq, dr, ab, ds, dt, du, aD, aE, ac, O, ad int32
	var ae, af, dv, dw, ag, ah, dx, dy, dz, br, bs, aF, ai, aG, aH, aI int32
	var dA, dB, aj, ak, dC, dD, dE, bt, bu, bv, bw, bx, aJ, by, dF, dG int32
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
	x = aM
	e = aN
	E = aO
l:
	bV = m.G1
	if bV == 0 {
		goto m
	}
	g = al
	R = am
	r = x
	H = E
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
	aa = bp
	aC = A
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
	ae = aa
	af = aC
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
	aJ = aH
	by = aI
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
	aM = bJ
	aN = bI
	aO = bK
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
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = o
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
	x = aQ
	e = aP
	E = base.B2i32(aQ < 0)
	goto l
m:
	if E != 0 {
		bq = c
		ay = q
		az = f
		aA = al
		aB = am
		aa = x
		aC = E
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
		ae = x
		af = E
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
		ae = x
		af = P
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
	aS = bY
	aT = G
ap:
	g = aS
	R = G
	r = aT
	H = bX
	goto n
am:
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = P
	Q = bW
	goto an
ao:
	aS = ao
	aT = Q
	goto ap
o:
	m.StepsLeft = b - 1
	b0 = Fn7601(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		h = c
		i = q
		j = f
		k = g
		l = R
		n = r
		o = H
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
		n = r
		o = H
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
	cn = Fn3567(m, U)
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
	cq = *(*int32)(unsafe.Add(a, _consts[61]))
	if cq <= a2 {
		as = 0
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a2<<4)+uint32(_consts[62])))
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
	cE = Fn7108(m, I, t, z, V)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		h = c
		i = z
		j = V
		k = g
		l = t
		n = r
		o = I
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
		aH = r
		aI = I
		goto aa
	}
	a7 = a6
	goto z
B:
	m.StepsLeft = b - 1
	cI = Fn7601(m, c)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		h = c
		i = at
		j = K
		k = g
		l = W
		n = r
		o = A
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
		n = C
		o = A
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
	c5 = Fn3567(m, Y)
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
	c8 = *(*int32)(unsafe.Add(a, _consts[61]))
	if c8 <= bf {
		ax = 0
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bf<<4)+uint32(_consts[62])))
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
	dm = Fn7108(m, L, u, D, Z)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		h = D
		i = Z
		j = L
		k = u
		l = B
		n = C
		o = A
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
		aJ = C
		by = A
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
	dr = *(*int32)(unsafe.Add(a, _consts[82]))
	ab = dr
	goto R
S:
	m.StepsLeft = b - 1
	Fn3992(m, ab, 16894236, e)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		h = ab
		i = ay
		j = az
		k = aA
		l = aB
		n = aa
		o = aC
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
	dw = *(*int32)(unsafe.Add(a, _consts[82]))
	ag = e + 16
	ah = dw
	goto W
X:
	m.StepsLeft = b - 1
	Fn3992(m, ah, 16859940, ag)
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
	dB = *(*int32)(unsafe.Add(a, _consts[82]))
	aj = e + 48
	ak = dB
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3992(m, ak, 16779521, aj)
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
	dG = *(*int32)(unsafe.Add(a, _consts[82]))
	aK = e + 32
	aL = dG
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3992(m, aL, 16779521, aK)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		h = aK
		i = aL
		j = bv
		k = bw
		l = bx
		n = aJ
		o = by
		p = 9
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7833(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bf, bg, bh, bi, bj, h, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, v, z, R, av, aw, ab, ac, H, ax, I, J, S, bw int32
	var bx, by, bz, bA, bB, bC, f, bD, bE, ay, az, T, ad, F, bF, aA int32
	var K, U, bG, aB, ae, bH, aC, aD, V, bI, aE, aF, bJ, bK, af, bL int32
	var bM, aG, ag, c, bN, aH, bO, aI, aJ, bP, ah, e, d, bQ, aK, bR int32
	var bS, bT, bU, bV, aL, bW, bX, W, aM, bY, ai, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, aN, b7, b8, aj, b9, aO, ca, cb, ak, cc, cd, ce, cf int32
	var cg, ch, aP, ci, cj, ck, aQ, aR, cl, g, cm, aS, aT, al, X, cn int32
	var aU, A, aV, w, am, L, co, N, cp, cq, cr, cs, ct, cu, an, cv int32
	var cw, cx, Y, ao, ap, cy, cz, cA, cB, cC, cD, cE, cF, aW, cG, cH int32
	var aX, cI, cJ, cK, cL, cM, cN, cO, aq, cP, cQ, cR, aY, cS, x, cT int32
	var cU, cV, C, cW, cX, cY, cZ, G, aZ, c0, c1, c2, ar, c3, Z, c4 int32
	var c5, c6, a0, a1, c7, aa, a2, a3, a4, c8, a5, a6, a7, a8, a9, c9 int32
	var ba, D, bb, y, as, O, da, P, db, dc, dd, B, de, df, dg, E int32
	var dh, di, dj, dk, Q, bc, dl, dm, dn, bd, do, at, dp, dq, dr, ds int32
	var au, dt, du, be, i, j, k, l, n, o, p, q, r, s, dv, dw int32
	var dx, dy, dz, dA, t, dB, dC, dD int32
	_ = dq
	u = 0
	bf = m.G1
	if bf == 2 {
		goto i
	}
	v = l0
	z = l1
	R = u
	av = u
	aw = u
	ab = u
	ac = u
	H = u
	ax = u
	I = u
	J = u
	S = u
j:
	bw = m.G1
	if bw == 2 {
		goto k
	}
	f = u
l:
	bD = m.G1
	if bD == 0 {
		goto m
	}
	T = av
	ad = aw
	F = ax
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	V = ad
p:
	bI = m.G1
	aE = 0
	if base.B2i32(bI == aE)|base.B2i32(f == aE) != 0 {
		goto q
	}
	af = V
r:
	bL = m.G1
	if bL == 0 {
		goto s
	}
	aG = T
t:
	ag = aG
	c = af
u:
	bN = m.G1
	if bN == 0 {
		goto v
	}
	ah = ag
	e = ab
	d = ac
w:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	g = S
y:
	cm = m.G1
	if cm == 0 {
		goto z
	}
	al = R
	X = ah
A:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	aU = X
	A = I
C:
	aV = al
	w = aU
	am = H
	L = J
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co != 0 {
		goto E
	}
	N = w + e
F:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	x = am
H:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	C = N
J:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
L:
	cY = m.G1
	cZ = m.G1
	if cZ != 0 {
		goto M
	}
	G = base.B2i32(z == 0)
N:
	if G != 0 {
		goto O
	}
	aZ = 1
P:
	if aZ != 0 {
		goto Q
	}
	Z = C
R:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
	a0 = Z
T:
	a1 = a0
U:
	c7 = m.G1
	if c7 == 0 {
		goto V
	}
	a3 = a1
	a4 = w
W:
	c8 = m.G1
	if c8 == 0 {
		goto b
	}
	a5 = a3
	a6 = a4
	a7 = x
	a8 = A
	a9 = G
X:
	c9 = m.G1
	if c9 == 0 {
		goto Y
	}
	ba = a6
	D = a8
Z:
	bb = a5
	y = ba
	as = a7
	O = a9
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = m.G1
	if da != 0 {
		goto ab
	}
	P = y + e
ac:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 7) != 0 {
		goto ad
	}
	B = as
ae:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 8) != 0 {
		goto af
	}
	E = P
ag:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 9) != 0 {
		goto ah
	}
ai:
	dj = m.G1
	dk = m.G1
	if dk != 0 {
		goto aj
	}
	Q = base.B2i32(z == 0)
ak:
	if Q != 0 {
		goto al
	}
	bc = 1
am:
	if bc != 0 {
		goto an
	}
	at = E
ao:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 11) != 0 {
		goto ap
	}
d:
	ds = m.G1
	if ds == 0 {
		goto aq
	}
b:
	du = m.G1
	if du == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 48
	bj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+28))
	br = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+44))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = bk
	z = bv
	R = bm
	av = bl
	aw = bn
	ab = bo
	ac = bp
	H = br
	ax = bq
	I = bs
	J = bt
	S = bu
	goto j
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = s
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = r
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 48
	m.StepsLeft = b
	return 0
k:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	f = bC
	goto l
m:
	bE = m.G0
	ay = bE - 16
	m.G0 = ay
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	T = az
	ad = base.B2i32(az&18432 != 2048)
	F = ay
	goto n
o:
	if ad == 0 {
		goto as
	}
	if v == 0 {
		goto e
	}
	if v&3 != 0 {
		goto e
	}
	K = v + 4
c:
	U = *(*int32)(unsafe.Add(a, uint32(K)))
	if U == 0 {
		goto at
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if bG&8220 != 0 {
		goto au
	}
	aC = U
av:
	aD = aC
aw:
	V = aD
	goto p
as:
	ag = T
	c = v
	goto u
e:
	switch v {
	case 0:
		K = 18723972
		goto c
	default:
	case 2:
		goto ax
	case 6:
		goto ay
	}
	if v&1 != 0 {
		goto az
	}
	aA = 18725468
aA:
	K = aA
	goto c
ay:
	K = 18723968
	goto c
ax:
	K = 18723964
	goto c
az:
	aA = 18723900
	goto aA
at:
	aD = 0
	goto aw
au:
	aB = U
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if bH&8220 != 0 {
		aB = ae
		goto aB
	}
	aC = ae
	goto av
q:
	aF = 1
	m.StepsLeft = b - 1
	bJ = Fn7531(m, V, v, aF)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == aF {
		i = R
		j = T
		k = V
		l = ab
		n = ac
		o = H
		p = I
		q = J
		r = S
		s = 0
		goto a
	}
	af = bJ
	goto r
s:
	bM = *(*int32)(unsafe.Add(a, uint32(af)))
	aG = bM
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	aH = c + 16
	if ag&8192 != 0 {
		goto aC
	}
	aI = aH
aD:
	aJ = c + 12
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ah = aJ
	e = aI
	d = bP
	goto w
aC:
	bO = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = bO
	goto aD
x:
	aK = 0
	bR = m.G1
	if bR == 2 {
		goto aE
	}
	W = c
	aM = aK
aF:
	bY = m.G1
	if bY != 0 {
		goto aG
	}
	ai = 0
aH:
	bZ = m.G1
	b0 = m.G1
	if b0 == 2 {
		goto aI
	}
	aN = aK
aJ:
	if base.B2i32(bZ == 0)|base.B2i32(aN == 0) != 0 {
		goto aK
	}
	aj = W
aL:
	b9 = m.G1
	if b9 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = 1
	cl = m.G1
	if cl == aR {
		i = R
		j = ah
		k = c
		l = e
		n = d
		o = H
		p = I
		q = J
		r = S
		s = aR
		goto a
	}
	g = aQ
	goto y
aN:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = W
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ai
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 8
	aQ = 0
	goto f
aE:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	bX = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	W = bW
	aM = bX
	goto aF
aG:
	ai = aM
	goto aH
aI:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aN = b6
	goto aJ
aK:
	m.StepsLeft = b - 1
	b7 = Fn3567(m, W)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto aN
	}
	aj = b7
	goto aL
aM:
	if aj < 0 {
		ak = ai
		goto g
	}
	aO = aj & 16777215
	ca = *(*int32)(unsafe.Add(a, _consts[61]))
	if ca <= aO {
		ak = 0
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aO<<4)+uint32(_consts[62])))
	ak = cb
g:
	aQ = ak
	goto f
z:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = int32(uint32(aS) >> 1)
	al = aT
	X = base.B2i32((aT^aS)&1048576 == 0)
	goto A
B:
	if X != 0 {
		a5 = al
		a6 = X
		a7 = H
		a8 = I
		a9 = J
		goto X
	}
	if d <= 0 {
		goto b
	}
	aU = 0
	A = e + d
	goto C
E:
	N = aV
	goto F
G:
	cq = m.G1
	if cq == 2 {
		goto aO
	}
	Y = N
	ao = A
	ap = g
aP:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto aQ
	}
	aW = 0
aR:
	if base.B2i32(cy == 0)|base.B2i32(aW == 0) != 0 {
		goto aS
	}
	aX = Y
aT:
	cI = m.G1
	if cI == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cS = m.G1
	if cS == 1 {
		i = N
		j = w
		k = c
		l = e
		n = d
		o = am
		p = A
		q = L
		r = g
		s = 2
		goto a
	}
	x = aY
	goto H
aO:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(an)))
	cw = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(an)+8))
	Y = cv
	ao = cw
	ap = cx
	goto aP
aV:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = Y
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 12
	aY = 0
	goto h
aQ:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aW = cF
	goto aR
aS:
	m.StepsLeft = b - 1
	cG = Fn7101(m, Y, ao, ap)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aV
	}
	aX = cG
	goto aT
aU:
	aY = aX
	goto h
I:
	m.StepsLeft = b - 1
	cU = Fn7621(m, c, w, x)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = N
		j = w
		k = c
		l = e
		n = d
		o = x
		p = A
		q = L
		r = g
		s = 3
		goto a
	}
	C = cU
	goto J
K:
	m.StepsLeft = b - 1
	Fn7607(m, C, c)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		i = C
		j = w
		k = c
		l = e
		n = d
		o = x
		p = A
		q = L
		r = g
		s = 4
		goto a
	}
	goto L
M:
	G = L
	goto N
O:
	aZ = cY
	goto P
Q:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 5) != 0 {
		goto aW
	}
	ar = C
aX:
	c3 = m.G1
	if c3 == 0 {
		a1 = ar
		goto U
	}
	Z = ar
	goto R
aW:
	m.StepsLeft = b - 1
	c1 = Fn3076(m, z, C)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = C
		j = w
		k = c
		l = e
		n = d
		o = x
		p = A
		q = G
		r = g
		s = 5
		goto a
	}
	ar = c1
	goto aX
S:
	m.StepsLeft = b - 1
	c5 = Fn8776(m, Z)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		i = Z
		j = w
		k = c
		l = e
		n = d
		o = x
		p = A
		q = G
		r = g
		s = 6
		goto a
	}
	a0 = c5
	goto T
V:
	aa = w + x
	a2 = base.B2i32(aa < d)
	if aa < d {
		aV = a2
		w = aa
		am = x
		L = G
		goto D
	}
	a3 = a2
	a4 = aa
	goto W
Y:
	if d <= 0 {
		goto b
	}
	ba = 0
	D = e + d
	goto Z
ab:
	P = bb
	goto ac
ad:
	m.StepsLeft = b - 1
	dc = Fn3607(m, P, D, g)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		i = P
		j = y
		k = c
		l = e
		n = d
		o = as
		p = D
		q = O
		r = g
		s = 7
		goto a
	}
	B = dc
	goto ae
af:
	m.StepsLeft = b - 1
	df = Fn7621(m, c, y, B)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = P
		j = y
		k = c
		l = e
		n = d
		o = B
		p = D
		q = O
		r = g
		s = 8
		goto a
	}
	E = df
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn7607(m, E, c)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		i = E
		j = y
		k = c
		l = e
		n = d
		o = B
		p = D
		q = O
		r = g
		s = 9
		goto a
	}
	goto ai
aj:
	Q = O
	goto ak
al:
	bc = dj
	goto am
an:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(f == 10) != 0 {
		goto aY
	}
	bd = E
aZ:
	do = m.G1
	if do == 0 {
		goto d
	}
	at = bd
	goto ao
aY:
	m.StepsLeft = b - 1
	dm = Fn3076(m, z, E)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		i = E
		j = y
		k = c
		l = e
		n = d
		o = B
		p = D
		q = Q
		r = g
		s = 10
		goto a
	}
	bd = dm
	goto aZ
ap:
	m.StepsLeft = b - 1
	dq = Fn8776(m, at)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		i = at
		j = y
		k = c
		l = e
		n = d
		o = B
		p = D
		q = Q
		r = g
		s = 11
		goto a
	}
	goto d
aq:
	au = y + B
	dt = base.B2i32(au < d)
	if au < d {
		bb = dt
		y = au
		as = B
		O = Q
		goto aa
	}
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = F + 12
	m.G0 = F + 16
	if z != 0 {
		goto a0
	}
	be = v
a1:
	m.StepsLeft = b
	return be
a0:
	be = z
	goto a1
}
func Fn8760(m *base.Module, l0 int32, l1 int32) {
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
	aq = 16917906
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
	av = 16925098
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
	aU = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(aU) <= uint32(x) {
		Z = w
		goto e
	}
	W = *(*int32)(unsafe.Add(a, _consts[8]))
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
	if aZ&1 != 0 {
		goto Y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = a0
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
	al = ak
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
	f = 16917066
	y = 16929022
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
	a4 = *(*int32)(unsafe.Add(a, _consts[87]))
	J = a4
	K = d + 32
	goto p
ay:
	k = b
	l = c
	n = f
	j = 16935485
	goto b
ax:
	k = b
	l = c
	n = f
	j = 16929868
	goto b
aw:
	k = b
	l = c
	n = f
	j = 16917962
	goto b
av:
	k = b
	l = c
	n = f
	j = 16930453
	goto b
at:
	k = b
	l = c
	n = f
	j = 16927736
	goto b
au:
	k = b
	l = c
	n = f
	j = 16922349
	goto b
as:
	k = b
	l = c
	n = f
	j = 16924541
	goto b
ar:
	k = b
	l = c
	n = f
	j = 16924734
	goto b
aq:
	k = b
	l = c
	n = f
	j = 16928626
	goto b
ap:
	k = b
	l = c
	n = f
	j = 16928257
	goto b
ao:
	g = b
	h = c
	e = 16925806
	goto a
an:
	g = b
	h = c
	e = 16914295
	goto a
am:
	g = b
	h = c
	e = 16926566
	goto a
al:
	g = b
	h = c
	e = 16936913
	goto a
ak:
	g = b
	h = c
	e = 16929576
	goto a
aj:
	g = b
	h = c
	e = 16924550
	goto a
ai:
	g = b
	h = c
	e = 16916942
	goto a
ah:
	g = b
	h = c
	e = 16926534
	goto a
ag:
	g = b
	h = c
	e = 16914009
	goto a
af:
	g = b
	h = c
	e = 16922032
	goto a
ae:
	g = b
	h = c
	e = 16926946
	goto a
ad:
	g = b
	h = c
	e = 16917082
	goto a
ac:
	g = b
	h = c
	e = 16929499
	goto a
q:
	m.StepsLeft = i - 1
	Fn3992(m, J, 16958412, K)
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
	ba = *(*int32)(unsafe.Add(a, _consts[87]))
	L = ba
	N = d - -64
	goto x
y:
	m.StepsLeft = i - 1
	Fn3992(m, L, 16958292, N)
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
	bg = *(*int32)(unsafe.Add(a, _consts[87]))
	O = bg
	P = d + 48
	goto F
G:
	m.StepsLeft = i - 1
	Fn3992(m, O, 16958350, P)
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
	bl = *(*int32)(unsafe.Add(a, _consts[87]))
	U = bl
	goto K
L:
	m.StepsLeft = i - 1
	Fn3992(m, U, 16963295, d)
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
	bq = *(*int32)(unsafe.Add(a, _consts[87]))
	ad = bq
	ae = d + 16
	goto Q
R:
	m.StepsLeft = i - 1
	Fn3992(m, ad, 16963352, ae)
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
func Fn8778(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bB, bC, bD, bE, bF, u, bG, bH, bI, bJ, bK, bL, O, ah, aO int32
	var aP, ai, d, bM, bN, bO, bP, bQ, bR, bS, v, bT, bU, aj, P, e int32
	var bV, h, bW, C, aQ, k, bX, bY, aR, bZ, ak, aS, Q, f, b0, b1 int32
	var R, aT, S, T, U, D, b2, aU, l, b3, b4, al, b5, c, n, V int32
	var am, b6, g, aV, W, aW, E, an, aX, X, b7, aY, aZ, b8, a0, a1 int32
	var b9, a2, ca, a3, ao, a4, a5, ap, aq, a6, a7, a8, cb, a9, i, cc int32
	var F, ba, G, bb, cd, ar, bc, Y, o, as, Z, at, aa, ab, ce, ac int32
	var cf, bd, cg, be, bf, au, bg, bh, bi, ch, p, q, r, s, t, ci int32
	var bj, bk, cj, ck, cl, cm, cn, av, co, cp, cq, ad, aw, ax, cr, cs int32
	var ct, cu, cv, cw, cx, ay, cy, bl, cz, cA, az, cB, bm, cC, cD, bn int32
	var bo, cE, cF, cG, cH, cI, cJ, aA, cK, cL, cM, cN, cO, ae, aB, aC int32
	var aD, aE, cP, bp, cQ, cR, cS, cT, cU, bq, cV, cW, aF, br, cX, cY int32
	var cZ, c0, c1, c2, c3, bs, c4, c5, af, c6, aG, aH, c7, bt, c8, c9 int32
	var da, db, dc, dd, de, df, bu, dg, dh, di, dj, dk, w, x, y, z int32
	var A, dl, bv, bw, dm, dn, do, dp, dq, aI, dr, ds, dt, ag, aJ, aK int32
	var du, dv, dw, dx, dy, dz, dA, aL, dB, bx, dC, dD, aM, dE, by, dF int32
	var dG, bz, bA, dH, dI, dJ, dK, dL, dM, aN, dN, dO, dP, dQ, dR, H int32
	var I, J, K, L, N, dS, dT, dU, dV, dW, dX, B, dY, dZ, d0 int32
	j = 0
	bB = m.G1
	if bB == 2 {
		goto f
	}
	O = l0
	ah = l1
	aO = j
	aP = j
	ai = j
	d = j
g:
	bM = m.G1
	if bM == 2 {
		goto h
	}
	v = j
i:
	bT = m.G1
	if bT == 0 {
		goto j
	}
	P = aO
	e = aP
k:
	bV = m.G1
	if bV == 0 {
		goto l
	}
	S = O
	T = ah
	U = P
	D = ai
m:
	b2 = m.G1
	aU = 0
	if base.B2i32(b2 == aU)|base.B2i32(v == aU) != 0 {
		goto n
	}
	al = T
o:
	b5 = m.G1
	if b5 == 0 {
		bf = S
		au = al
		bg = U
		bh = D
		bi = d
		goto p
	}
	c = S
	n = al
	V = U
	am = D
q:
	b6 = m.G1
	if b6 == 0 {
		goto r
	}
	Z = n
	at = V
	aa = am
	ab = d
s:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
	be = Z
u:
	bf = c
	au = be
	bg = at
	bh = aa
	bi = ab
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
	O = bG
	ah = bL
	aO = bH
	aP = bI
	ai = bJ
	d = bK
	goto g
c:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = N
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(B))) = H
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = L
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
	P = aj
	e = aj
	goto k
l:
	if O != 0 {
		c = O
		n = ah
		V = P
		am = ai
		goto q
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = h
	bW = *(*int32)(unsafe.Add(a, uint32(h+8)))
	C = *(*int32)(unsafe.Add(a, uint32(bW+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	k = aQ & 2147418113
	bX = base.B2i32(k == 858980353)
	if k == 858980353 {
		p = bX
		q = C
		r = k
		s = h
		t = d
		goto a
	}
	bY = base.B2i32(k == 1145307137)
	if k == 1145307137 {
		p = bY
		q = C
		r = k
		s = h
		t = d
		goto a
	}
	if aQ&2 == 0 {
		goto G
	}
	Q = C
	f = k
H:
	b0 = base.B2i32(f == 858980353)
	if f == 858980353 {
		p = b0
		q = Q
		r = f
		s = h
		t = d
		goto a
	}
	b1 = base.B2i32(f == 1145307137)
	if f == 1145307137 {
		p = b1
		q = Q
		r = f
		s = h
		t = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q-4)))
	aT = base.B2i32(R == 0)
	if R == 0 {
		p = aT
		q = R
		r = f
		s = h
		t = d
		goto a
	}
	S = aT
	T = R
	U = f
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
	Q = ak
	f = aS & 2147418113
	goto H
n:
	l = 0
	m.StepsLeft = b - 1
	b3 = Fn8775(m, D, T, l, l, l, l, l, l)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		H = S
		I = T
		J = U
		K = D
		L = d
		N = l
		goto c
	}
	al = b3
	goto o
r:
	if 1073741824 <= uint32(c) {
		ae = c
		aB = n
		aC = V
		aD = am
		aE = d
		goto z
	}
	g = V - (c<<2+15)&-16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	aV = c & 3
	if uint32(c) < 4 {
		goto J
	}
	W = 0
	aW = j
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = n + W
	an = 4
	aX = E + an
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aX
	X = W + g
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	aY = 8
	aZ = E + aY
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aZ
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(X+an))) = b8
	a0 = 12
	a1 = E + a0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a1
	b9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(X+aY))) = b9
	a2 = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E + a2
	ca = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(X+a0))) = ca
	a3 = W + a2
	ao = aW + an
	if c&1073741820 != ao {
		W = a3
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	cc = *(*int32)(unsafe.Add(a, uint32(i+8)))
	F = *(*int32)(unsafe.Add(a, uint32(cc+16)))
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ba & 2147418113
	if G == 858980353 {
		w = c
		x = F
		y = G
		z = i
		A = g
		goto b
	}
	if G == 1145307137 {
		w = c
		x = F
		y = G
		z = i
		A = g
		goto b
	}
	if ba&2 == 0 {
		goto O
	}
	Y = F
	o = G
P:
	if o == 858980353 {
		w = c
		x = Y
		y = o
		z = i
		A = g
		goto b
	}
	if o == 1145307137 {
		w = c
		x = Y
		y = o
		z = i
		A = g
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(Y-4)))
	if as == 0 {
		w = c
		x = as
		y = o
		z = i
		A = g
		goto b
	}
	Z = as
	at = o
	aa = i
	ab = g
	goto s
J:
	a4 = n
	a5 = j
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
	Y = ar
	o = bc & 2147418113
	goto P
t:
	ac = 0
	m.StepsLeft = b - 1
	cf = Fn8775(m, aa, Z, c, ab, ac, ac, ac, ac)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cg = m.G1
	if cg == bd {
		H = c
		I = Z
		J = at
		K = aa
		L = ab
		N = bd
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
	ad = 16845341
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
		H = p
		I = q
		J = r
		K = s
		L = t
		N = 2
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
	cz = Fn8853(m, ad, aw, ax)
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
	Fn4121(m, az)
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
		H = ae
		I = aB
		J = aC
		K = aD
		L = aE
		N = 3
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
	c6 = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = c6
	aH = af
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3992(m, aG, 16958657, aH)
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
	ag = 16845341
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
		H = w
		I = x
		J = y
		K = z
		L = A
		N = 4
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
	dC = Fn8853(m, ag, aJ, aK)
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
	Fn4121(m, aM)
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
func Fn8795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, cw, cx, cy, cz, cA, p, cB, cC, cD, cE, cF, cG, cH, cI, F int32
	var d, y, O, s, a8, a9, n, cJ, cK, cL, cM, cN, cO, cP, f, cQ int32
	var cR, ay, cS, ba, az, bb, cT, cU, c, e, cV, P, cW, bc, bd, cX int32
	var cY, aA, cZ, t, c0, c1, Q, c2, aB, c3, c4, c5, c6, c7, be, c8 int32
	var c9, R, bf, da, db, dc, dd, de, df, dg, bg, dh, bh, u, bi, di int32
	var dj, dk, bj, dl, dm, aC, dn, bk, do, dp, dq, dr, ds, dt, du, bl int32
	var dv, dw, dx, bm, bn, dy, bo, dz, S, dA, T, bp, aD, G, U, dB int32
	var dC, dD, aE, dE, V, aF, bq, dF, br, bs, bt, bu, aG, z, A, dG int32
	var aH, dH, W, dI, aI, dJ, dK, dL, dM, dN, bv, dO, dP, X, bw, dQ int32
	var dR, dS, dT, dU, dV, dW, bx, dX, by, v, bz, dY, dZ, d0, bA, d1 int32
	var d2, aJ, d3, bB, d4, d5, d6, d7, d8, d9, ea, bC, eb, ec, ed, bD int32
	var ee, bE, ef, Y, bF, bG, bH, Z, aa, ab, ac, eg, H, eh, ei, ej int32
	var ek, el, aK, em, en, eo, bI, bJ, bK, ep, eq, er, es, et, eu, ev int32
	var ad, ew, ex, aL, ae, ey, ez, bL, bM, af, ag, bN, B, eA, ah, eB int32
	var eC, aM, I, eD, bO, eE, eF, ai, eG, eH, aj, aN, eI, eJ, bP, eK int32
	var ak, eL, eM, eN, aO, eO, al, eP, eQ, bQ, bR, eR, aP, aQ, aR, eS int32
	var eT, eU, eV, eW, eX, aS, eY, eZ, e0, bS, e1, aT, e2, bT, bU, C int32
	var D, e3, e4, J, aU, bV, e5, bW, bX, q, aV, e6, bY, am, bZ, b0 int32
	var b1, b2, b3, an, e7, aW, ao, e8, b4, e9, b5, fa, aX, fb, b6, w int32
	var K, fc, b7, fd, fe, ap, ff, b8, fg, fh, o, aq, ar, as, at, aY int32
	var aZ, E, fi, b9, ca, fj, fk, L, fl, au, fm, a0, fn, fo, fp, fq int32
	var fr, cb, fs, ft, av, cc, fu, fv, fw, fx, fy, fz, fA, cd, fB, ce int32
	var x, cf, fC, fD, fE, cg, fF, fG, a1, fH, ch, fI, fJ, fK, fL, fM int32
	var fN, fO, ci, fP, fQ, fR, cj, fS, ck, fT, fU, aw, fV, fW, fX, cl int32
	var a2, cm, cn, co, cp, fY, ax, a3, a4, a5, a6, fZ, cq, f0, f1, a7 int32
	var cr, cs, ct, cu, f2, cv, f3, f4, g, h, i, j, k, l, f5, f6 int32
	var f7, f8, f9, ga, r, gb, gc, gd int32
	N = 0
	cw = m.G1
	if cw == 2 {
		goto q
	}
	F = l0
	d = l1
	y = l2
	O = l3
	s = l4
	a8 = N
	a9 = N
	n = N
r:
	cJ = m.G1
	if cJ == 2 {
		goto s
	}
	f = N
t:
	cQ = m.G1
	if cQ == 0 {
		goto u
	}
	c = a8
	e = a9
v:
	cV = m.G1
	if cV == 0 {
		goto w
	}
	P = F
x:
	cW = m.G1
	bc = 0
	if base.B2i32(cW == bc)|base.B2i32(f == bc) != 0 {
		goto y
	}
	aA = P
z:
	cZ = m.G1
	if cZ == 0 {
		a2 = aA
		cm = d
		cn = s
		co = e
		cp = n
		goto A
	}
	t = aA
B:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	Q = s
D:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
	bo = Q
F:
	dz = m.G1
	if dz != 0 {
		goto G
	}
	S = base.B2i32(uint32(t) < 3)
H:
	dA = m.G1
	if dA == 0 {
		goto I
	}
	G = t
	U = S
J:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 2) != 0 {
		goto K
	}
	aE = n
L:
	dE = m.G1
	if dE == 0 {
		aG = G
		z = U
		A = aE
		goto h
	}
	V = G
	aF = U
	bq = aE
M:
	dF = m.G1
	if dF == 0 {
		goto N
	}
	bt = V
	bu = bq
O:
	aG = bt
	z = aF
	A = bu
h:
	dG = m.G1
	if dG == 0 {
		goto P
	}
	W = aG
Q:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 3) != 0 {
		goto R
	}
	bE = W
S:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	bG = bE
	bH = e
U:
	Z = bG
	aa = z
	ab = bH
	ac = A
i:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 4) != 0 {
		goto V
	}
	aT = ab
W:
	e2 = m.G1
	if e2 == 0 {
		goto X
	}
Y:
	bT = Z
	bU = aa
	C = aT
	D = ac
Z:
	e3 = m.G1
	if e3 == 0 {
		goto aa
	}
	aY = bT
	aZ = d
	E = bU
ab:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(f == 5) != 0 {
		goto ac
	}
	L = aY
ad:
	fl = m.G1
	if fl != 0 {
		goto ae
	}
	au = c + 24
af:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(f == 6) != 0 {
		goto ag
	}
	ck = au
ah:
	fT = m.G1
	if fT == 0 {
		goto ai
	}
	aw = ck
aj:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
	cl = L
al:
	a2 = cl
	cm = aw
	cn = E
	co = C
	cp = D
A:
	fY = m.G1
	if fY == 0 {
		goto am
	}
	ax = a2
	a3 = cm
	a4 = cn
	a5 = co
	a6 = cp
an:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(f == 8) != 0 {
		goto ao
	}
ap:
	f1 = m.G1
	if f1 == 0 {
		goto aq
	}
	a7 = ax
	cr = a3
	cs = a4
	ct = a5
	cu = a6
ar:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(f == 9) != 0 {
		goto as
	}
at:
	f4 = m.G1
	if f4 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 32
	cA = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	cC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(p)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = cB
	d = cI
	y = cC
	O = cD
	s = cE
	a8 = cF
	a9 = cG
	n = cH
	goto r
a:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = l
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = k
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 32
	m.StepsLeft = b
	return 0
s:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	f = cP
	goto t
u:
	cR = m.G0
	ay = cR - 32
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = y
	cS = m.G0
	ba = 16
	az = cS - ba
	m.G0 = az
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bb
	cT = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	m.StepsLeft = b - 1
	cU = Fn8587(m, cT)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + ba
	c = ay
	e = base.B2i32(base.B2i32(cU != 0) == 0)
	goto v
w:
	if e != 0 {
		t = F
		goto B
	}
	if F != 0 {
		ax = F
		a3 = d
		a4 = s
		a5 = e
		a6 = n
		goto an
	}
	P = c + 20
	goto x
y:
	bd = 1
	m.StepsLeft = b - 1
	cX = Fn8796(m, y, O, bd, P, s)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == bd {
		g = P
		h = d
		i = s
		j = e
		k = n
		l = 0
		goto a
	}
	aA = cX
	goto z
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	if uint32(t-4) <= 4294967292 {
		a7 = t
		cr = d
		cs = s
		ct = e
		cu = n
		goto ar
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c1
	Q = c + 12
	goto D
E:
	aB = 0
	c3 = m.G1
	if c3 == 2 {
		goto av
	}
	R = Q
	bf = aB
aw:
	da = m.G1
	if da == 2 {
		goto ax
	}
	bg = aB
ay:
	dh = m.G1
	if dh == 0 {
		goto az
	}
	u = bf
	bi = aB
aA:
	di = m.G1
	if di == 0 {
		goto aB
	}
aC:
	dk = m.G1
	bj = 0
	if base.B2i32(dk == bj)|base.B2i32(bg == bj) != 0 {
		goto aD
	}
	aC = u
aE:
	dn = m.G1
	if dn == 0 {
		goto aF
	}
aG:
	bk = aC
aH:
	do = m.G1
	if do == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bn = 1
	dy = m.G1
	if dy == bn {
		g = t
		h = d
		i = Q
		j = e
		k = n
		l = bn
		goto a
	}
	bo = bm
	goto F
av:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 8
	c7 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(be)))
	c9 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	R = c8
	bf = c9
	goto aw
aJ:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = R
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = u
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 8
	bm = 0
	goto j
ax:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bg = dg
	goto ay
az:
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	u = bh
	bi = base.B2i32(bh == 0)
	goto aA
aB:
	if bi != 0 {
		goto k
	}
	if u&3 != 0 {
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(u)))
	if dj&31 == 5 {
		bk = u
		goto aH
	}
k:
	goto aC
aD:
	m.StepsLeft = b - 1
	dl = Fn6093(m, u, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aJ
	}
	aC = dl
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(R))) = aC
	goto aG
aI:
	bm = bk
	goto j
G:
	S = bo
	goto H
I:
	if S != 0 {
		V = t
		aF = S
		bq = n
		goto M
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bp = 0
	aD = base.B2i32(T&1 == bp)
	if aD != bp {
		G = T
		U = aD
		goto J
	}
	aG = T
	z = aD
	A = T >> 1
	goto h
K:
	m.StepsLeft = b - 1
	dC = Fn5900(m, G)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		g = G
		h = d
		i = U
		j = e
		k = n
		l = 2
		goto a
	}
	aE = dC
	goto L
N:
	br = 1
	bs = base.B2i32(V != 2)
	if V != 2 {
		Z = bs
		aa = aF
		ab = e
		ac = br
		goto i
	}
	bt = bs
	bu = br
	goto O
P:
	aH = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aH
	dH = base.B2i32(aH == 2)
	if aH == 2 {
		Z = dH
		aa = z
		ab = e
		ac = A
		goto i
	}
	W = c + 16
	goto Q
R:
	aI = 0
	dJ = m.G1
	if dJ == 2 {
		goto aK
	}
	X = W
	bw = aI
aL:
	dQ = m.G1
	if dQ == 2 {
		goto aM
	}
	bx = aI
aN:
	dX = m.G1
	if dX == 0 {
		goto aO
	}
	v = bw
	bz = aI
aP:
	dY = m.G1
	if dY == 0 {
		goto aQ
	}
aR:
	d0 = m.G1
	bA = 0
	if base.B2i32(d0 == bA)|base.B2i32(bx == bA) != 0 {
		goto aS
	}
	aJ = v
aT:
	d3 = m.G1
	if d3 == 0 {
		goto aU
	}
aV:
	bB = aJ
aW:
	d4 = m.G1
	if d4 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ee = m.G1
	if ee == 1 {
		g = W
		h = d
		i = z
		j = e
		k = A
		l = 3
		goto a
	}
	bE = bD
	goto S
aK:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 8
	dN = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(bv)))
	dP = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	X = dO
	bw = dP
	goto aL
aY:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = X
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = v
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	bD = 0
	goto l
aM:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bx = dW
	goto aN
aO:
	by = *(*int32)(unsafe.Add(a, uint32(X)))
	v = by
	bz = base.B2i32(by == 0)
	goto aP
aQ:
	if bz != 0 {
		goto m
	}
	if v&3 != 0 {
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if dZ&31 == 5 {
		bB = v
		goto aW
	}
m:
	goto aR
aS:
	m.StepsLeft = b - 1
	d1 = Fn6093(m, v, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		goto aY
	}
	aJ = d1
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(X))) = aJ
	goto aV
aX:
	bD = bB
	goto l
T:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bF = base.B2i32(Y != 2)
	if Y != 2 {
		bT = bF
		bU = z
		C = Y
		D = A
		goto Z
	}
	bG = bF
	bH = Y
	goto U
V:
	H = 0
	eh = m.G1
	if eh == 2 {
		goto aZ
	}
	bI = H
	bJ = H
	bK = H
a0:
	ep = m.G1
	if ep == 2 {
		goto a1
	}
	ad = H
a2:
	ew = m.G1
	if ew == 0 {
		goto a3
	}
	af = bI
	ag = bJ
	bN = H
	B = bK
a4:
	eA = m.G1
	if eA == 0 {
		goto a5
	}
	I = af
a6:
	eD = m.G1
	bO = 0
	if base.B2i32(eD == bO)|base.B2i32(ad == bO) != 0 {
		goto a7
	}
	ai = ag
a8:
	eG = m.G1
	if eG == 0 {
		goto a9
	}
	aN = I
ba:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(ad == 1) != 0 {
		goto bb
	}
	ak = aN
bc:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(ad == 2) != 0 {
		goto bd
	}
	aO = ak
be:
	eO = m.G1
	if eO == 0 {
		bR = aO
		goto bf
	}
	al = aO
c:
	eP = m.G1
	if eP == 0 {
		goto bg
	}
	bQ = al
bh:
	bR = bQ
bf:
	eR = m.G1
	if eR == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e1 = m.G1
	if e1 == 1 {
		g = Z
		h = d
		i = aa
		j = ab
		k = ac
		l = 4
		goto a
	}
	aT = bS
	goto W
aZ:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 12
	el = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(aK)))
	en = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	bI = em
	bJ = eo
	bK = en
	goto a0
d:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = aR
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aP
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aQ
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	bS = 0
	goto n
a1:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ad = ev
	goto a2
a3:
	ex = m.G0
	aL = ex - 16
	m.G0 = aL
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = ae
	ey = *(*int32)(unsafe.Add(a, uint32(ae)))
	ez = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	bL = ey + ez<<2
	bM = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	af = bM
	ag = bL
	bN = base.B2i32(uint32(bL) <= uint32(bM))
	B = aL
	goto a4
a5:
	if bN != 0 {
		al = af
		goto c
	}
	ah = af
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	if eC&128 == 0 {
		goto bk
	}
	aM = ah + 28
	if uint32(aM) < uint32(ag) {
		ah = aM
		goto bj
	}
	al = aM
	goto c
bk:
	I = ah
	goto a6
a7:
	m.StepsLeft = b - 1
	eE = Fn9044(m, I)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		aP = I
		aQ = ag
		aR = 0
		goto d
	}
	ai = eE
	goto a8
a9:
	eH = *(*int32)(unsafe.Add(a, uint32(I+8)))
	m.StepsLeft = b - 1
	aj = Fn5666(m, eH)
	a = m.M
	b = m.StepsLeft
	if aj == 2 {
		al = aj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(B))) = aj
	aN = aj
	goto ba
bb:
	m.StepsLeft = b - 1
	eJ = Fn7448(m, 16967929, B)
	a = m.M
	b = m.StepsLeft
	bP = 1
	eK = m.G1
	if eK == bP {
		aP = aN
		aQ = ai
		aR = bP
		goto d
	}
	ak = eJ
	goto bc
bd:
	m.StepsLeft = b - 1
	eM = Fn7525(m, ak)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		aP = ak
		aQ = ai
		aR = 2
		goto d
	}
	aO = eM
	goto be
bg:
	eQ = *(*int32)(unsafe.Add(a, _consts[88]))
	bQ = eQ
	goto bh
bi:
	m.G0 = B + 16
	bS = bR
	goto n
X:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aT
	goto Y
aa:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e4
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	aU = *(*int32)(unsafe.Add(a, uint32(J+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(aU+16)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if e5&128 != 0 {
		goto bl
	}
	b2 = aU
	b3 = J
	an = bV
bm:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if e7&2 == 0 {
		goto bn
	}
	b6 = an
bo:
	w = 0
	K = *(*int32)(unsafe.Add(a, uint32(b6-8)))
	if K == w {
		o = w
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(K)))
	switch int32(uint32(fc)>>12)&31 - 1 {
	case 0:
		goto bp
	case 1:
		goto bq
	default:
		o = w
	case 5:
		goto br
	}
b:
	aq = o
e:
	ar = b2
	as = b3
	at = aq
f:
	aY = ar
	aZ = as
	E = at
	goto ab
bl:
	bW = *(*int32)(unsafe.Add(a, uint32(J)))
	bX = *(*int32)(unsafe.Add(a, uint32(J+4)))
	q = aU + 44
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 0
	e6 = base.B2i32(uint32(bW+bX<<2) <= uint32(q-16))
	if uint32(bW+bX<<2) <= uint32(q-16) {
		ar = q
		as = e6
		at = aV
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	am = *(*int32)(unsafe.Add(a, uint32(bY)))
	if am&128 != 0 {
		goto bt
	}
	b1 = base.B2i32(q == 16)
	if q == 16 {
		ar = b1
		as = am
		at = aV
		goto f
	}
	b2 = b1
	b3 = am
	an = bY
	goto bm
bt:
	bZ = q + 28
	b0 = am & 2048
	if b0 != 0 {
		q = bZ
		goto bs
	}
	ar = bZ
	as = b0
	at = aV
	goto f
bn:
	aW = an
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(aW-8)))
	if ao == 0 {
		goto g
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	switch int32(uint32(e8)>>12)&31 - 1 {
	case 0:
		o = ao
		goto b
	default:
	case 5:
		goto bv
	}
g:
	fa = *(*int32)(unsafe.Add(a, uint32(aW-4)))
	aX = fa & -4
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if fb&2 == 0 {
		aW = aX
		goto bu
	}
	b6 = aX
	goto bo
bv:
	b4 = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if e9&15 != 0 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	if b5 != 0 {
		o = b5
		goto b
	}
	goto g
bq:
	ap = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if ap == 0 {
		o = w
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ap)))
	switch int32(uint32(ff)>>12)&31 - 1 {
	case 0:
		goto bw
	default:
		o = w
		goto b
	case 5:
		goto bx
	}
bp:
	aq = K
	goto e
br:
	b7 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if fd&15 != 0 {
		o = w
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	aq = fe
	goto e
bw:
	o = ap
	goto b
bx:
	b8 = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if fg&15 != 0 {
		o = w
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	aq = fh
	goto e
ac:
	b9 = 1
	ca = 0
	m.StepsLeft = b - 1
	fj = Fn8589(m, y, b9, ca, E, ca, O)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == b9 {
		g = aY
		h = aZ
		i = E
		j = C
		k = D
		l = 5
		goto a
	}
	L = fj
	goto ad
ae:
	au = aZ
	goto af
ag:
	a0 = 0
	fn = m.G1
	if fn == 2 {
		goto by
	}
	av = au
	cc = a0
bz:
	fu = m.G1
	if fu == 2 {
		goto bA
	}
	cd = a0
bB:
	fB = m.G1
	if fB == 0 {
		goto bC
	}
	x = cc
	cf = a0
bD:
	fC = m.G1
	if fC == 0 {
		goto bE
	}
bF:
	fE = m.G1
	cg = 0
	if base.B2i32(fE == cg)|base.B2i32(cd == cg) != 0 {
		goto bG
	}
	a1 = x
bH:
	fH = m.G1
	if fH == 0 {
		goto bI
	}
bJ:
	ch = a1
bK:
	fI = m.G1
	if fI == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fS = m.G1
	if fS == 1 {
		g = L
		h = au
		i = E
		j = C
		k = D
		l = 6
		goto a
	}
	ck = cj
	goto ah
by:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 8
	fr = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(cb)))
	ft = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	av = fs
	cc = ft
	goto bz
bM:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = av
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = x
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 8
	cj = 0
	goto o
bA:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cd = fA
	goto bB
bC:
	ce = *(*int32)(unsafe.Add(a, uint32(av)))
	x = ce
	cf = base.B2i32(ce == 0)
	goto bD
bE:
	if cf != 0 {
		goto p
	}
	if x&3 != 0 {
		goto p
	}
	fD = *(*int32)(unsafe.Add(a, uint32(x)))
	if fD&31 == 5 {
		ch = x
		goto bK
	}
p:
	goto bF
bG:
	m.StepsLeft = b - 1
	fF = Fn6093(m, x, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		goto bM
	}
	a1 = fF
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(av))) = a1
	goto bJ
bL:
	cj = ch
	goto o
ai:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aw = fU
	goto aj
ak:
	m.StepsLeft = b - 1
	fW = Fn8789(m, y, aw, L, C, D)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		g = L
		h = aw
		i = E
		j = C
		k = D
		l = 7
		goto a
	}
	cl = fW
	goto al
am:
	m.G0 = c + 32
	m.StepsLeft = b
	return a2
ao:
	cq = 0
	m.StepsLeft = b - 1
	Fn8600(m, ax, cq, cq)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		g = ax
		h = a3
		i = a4
		j = a5
		k = a6
		l = 8
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cv = 1
	m.StepsLeft = b - 1
	Fn8600(m, a7, cv, 3)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == cv {
		g = a7
		h = cr
		i = cs
		j = ct
		k = cu
		l = 9
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bi = Fn8917(m, i, c, n, v, j, o)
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
	Fn8918(m, i, g, c, p, j, o)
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
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aH
	O = aH
	goto J
K:
	aJ = 1
	m.StepsLeft = b - 1
	Fn8596(m, O, aJ)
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
func Fn9244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn9191(m, i, 16848479, 4)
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
	Fn9196(m, i, d, D)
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
	Fn9191(m, i, 16986004, 3)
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
	Fn9191(m, i, 16848471, aw)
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
	b3 = Fn9236(m, X, ah, ai)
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
	Fn9191(m, i, 16992950, 4)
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
	Fn9191(m, i, k, Z)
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
	Fn9191(m, i, 17008801, 5)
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
	Fn9197(m, i, 10)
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
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 16876255
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 16908396
	*(*int32)(unsafe.Add(a, uint32(G))) = 16864182
	al = G
	goto aQ
aR:
	m.StepsLeft = b - 1
	cT = Fn9808(m, 18692992, 17010848, al)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aV
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9403(m *base.Module, l0 int32, l1 int32) int32 {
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
	var cl, cm, cn, co, cp, cq, U, aq, ar, as, a5, at, cr, cs, ct, cu int32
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
	Fn9226(m, y, z, A, x, 193)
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
	Fn9226(m, J, K, L, I, 265)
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
	Fn9370(m, b)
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
	Fn9370(m, b)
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
	cb = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[89])))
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
	ar = d
	as = F
	a5 = F
	at = F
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
	ar = cn
	as = co
	a5 = cp
	at = cm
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
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = as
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
	cC = Fn9181(m, U, 20, 4)
	a = m.M
	c = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto al
	}
	bc = cC
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aq
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(at)
	cF = 51
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cF)
	dy = *(*int64)(unsafe.Add(a, uint32(ar)))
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
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16779205
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16908651
	*(*int32)(unsafe.Add(a, uint32(q))) = 16936164
	aw = q
	goto ar
as:
	m.StepsLeft = c - 1
	c9 = Fn9808(m, 18692992, 17010848, aw)
	a = m.M
	c = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aw
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, ba, bb, bc, bd, be, e, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, b, A, R, B, l, ax, ay, az, aA, ad, n, C, br int32
	var bs, bt, bu, bv, bw, bx, t, by, bz, aB, bA, aC, ae, S, d, bB int32
	var aD, aE, aF, T, u, p, v, bC, aG, U, bD, aH, bE, bF, aI, bG int32
	var aJ, aK, af, w, bH, aL, ag, bI, bJ, aM, bK, D, bL, V, bM, q int32
	var E, bN, aN, aO, aP, bO, aQ, aR, aS, aT, aU, F, G, f, x, y int32
	var bP, bQ, ah, o, bR, bS, aV, ai, aj, ak, bT, aW, bU, bV, al, bW int32
	var bX, bY, bZ, aX, aY, b0, aZ, b1, W, H, X, Y, Z, b2, r, b3 int32
	var b4, b5, b6, b7, i, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var aa, am, an, ao, ap, aq, a0, ar, as, at, au, cj, ck, cl, cm, cn int32
	var co, cp, a1, cq, a2, s, a3, cr, cs, av, a4, a5, ab, ct, a6, cu int32
	var cv, a7, g, cw, cx, cy, cz, cA, cB, cC, cD, j, cE, cF, cG, a8 int32
	var cH, z, cI, aw, cJ, cK, cL, cM, cN, a9, cO, I, J, K, L, N int32
	var O, P, Q, cP, cQ, cR, cS, cT, cU, h, cV, cW, cX int32
	var cY, cZ, c0, ac, c1, c2, c3, c4 int64
	k = 0
	ba = m.G1
	if ba == 2 {
		goto h
	}
	b = l0
	A = l1
	R = l2
	B = l3
	l = l4
	ax = k
	ay = k
	az = k
	aA = k
	ad = k
	n = k
	C = k
i:
	br = m.G1
	if br == 2 {
		goto j
	}
	t = k
k:
	by = m.G1
	if by == 0 {
		goto l
	}
	ae = ax
	S = ay
	d = aA
m:
	bB = m.G1
	if bB == 0 {
		goto n
	}
	T = ae
	u = S
	p = az
	v = ad
o:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	U = T
q:
	bD = m.G1
	aH = 0
	if base.B2i32(bD == aH)|base.B2i32(t == aH) != 0 {
		goto r
	}
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	aJ = U
	aK = v
u:
	af = aJ
	w = aK
c:
	bH = m.G1
	if bH == 0 {
		goto v
	}
	ag = af
w:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(t == 1) != 0 {
		goto x
	}
	D = p
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	aR = ag
	aS = u
	aT = w
	aU = n
A:
	F = aR
	G = aS
	f = D
	x = aT
	y = aU
b:
	bP = m.G1
	if bP == 0 {
		goto B
	}
	ah = F
	o = G
C:
	bR = m.G1
	if bR == 0 {
		goto D
	}
	ak = ah
E:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(t == 2) != 0 {
		goto F
	}
G:
	bV = m.G1
	if bV == 0 {
		a9 = f
		goto H
	}
	al = ak
d:
	bW = m.G1
	if bW == 0 {
		goto I
	}
	W = al
	H = o
	X = x
	Y = y
	Z = C
J:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(t == 3) != 0 {
		goto K
	}
	z = f
L:
	cI = m.G1
	if cI != 0 {
		goto M
	}
	aw = (l + 1) & 65535
N:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(t == 4) != 0 {
		goto O
	}
P:
	cL = m.G1
	if cL == 0 {
		goto Q
	}
R:
	a9 = z
H:
	cO = m.G1
	if cO == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 48
	be = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = bf
	A = bq
	R = bg
	B = bh
	l = bi
	ax = bj
	ay = bk
	az = bl
	aA = bm
	ad = bn
	n = bo
	C = bp
	goto i
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = Q
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = P
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 48
	m.StepsLeft = c
	return 0
j:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	t = bx
	goto k
l:
	bz = m.G0
	aB = bz - 48
	m.G0 = aB
	bA = *(*int32)(unsafe.Add(a, uint32(b+196)))
	aC = bA - 7
	ae = base.B2i32(5 < uint32(aC))
	S = aC
	d = aB
	goto m
n:
	if ae == 0 {
		goto T
	}
U:
	aE = b + 96
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	T = base.B2i32(aF == 0)
	u = aE
	p = b + 88
	v = aF
	goto o
T:
	aD = int32(base.Ui32(int32(45))>>(uint(S)%32)) & 1
	if aD != 0 {
		F = aD
		G = S
		f = 0
		x = ad
		y = n
		goto b
	}
	goto U
p:
	if T != 0 {
		af = T
		w = v
		goto c
	}
	aG = v & 63
	if aG != 0 {
		af = aG
		w = v
		goto c
	}
	U = b + 16
	goto q
r:
	m.StepsLeft = c - 1
	Fn9364(m, U, p)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		I = l
		J = U
		K = u
		L = p
		N = v
		O = n
		P = C
		Q = 0
		goto a
	}
	goto s
t:
	aI = b + 96
	bG = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = aI
	aK = bG
	goto u
v:
	aL = w + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	cY = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = cY << 1
	ag = aL
	goto w
x:
	m.StepsLeft = c - 1
	bJ = Fn9371(m, b, A, l)
	a = m.M
	c = m.StepsLeft
	aM = 1
	bK = m.G1
	if bK == aM {
		I = l
		J = ag
		K = u
		L = p
		N = w
		O = n
		P = C
		Q = aM
		goto a
	}
	D = bJ
	goto y
z:
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	bM = base.B2i32(V == 0)
	if V == 0 {
		F = bM
		G = V
		f = D
		x = w
		y = n
		goto b
	}
	q = V - 1
	*(*int32)(unsafe.Add(a, uint32(b+96))) = q
	E = b + 88
	cZ = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(E))) = int64(uint64(cZ) >> 1)
	bN = base.B2i32(q == 0)
	if q == 0 {
		F = bN
		G = q
		f = D
		x = E
		y = n
		goto b
	}
	aN = q & 63
	if aN != 0 {
		F = aN
		G = q
		f = D
		x = E
		y = n
		goto b
	}
	aO = b + 88
	aP = int32(uint32(q) >> 3)
	bO = *(*int32)(unsafe.Add(a, uint32(b+104)))
	aQ = aP + bO - 8
	c0 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(aO))) = c0
	aR = aO
	aS = aP
	aT = E
	aU = aQ
	goto A
B:
	bQ = *(*int32)(unsafe.Add(a, uint32(b+196)))
	ah = A - 8
	o = bQ
	goto C
D:
	switch ah {
	case 0, 15:
		goto V
	default:
	}
	ai = o - 10
	switch ai {
	case 0, 2:
		al = ai
		goto d
	default:
		aj = ai
	}
e:
	ak = aj
	goto E
V:
	bS = base.B2i32(12 < uint32(o))
	if 12 < uint32(o) {
		aj = bS
		goto e
	}
	aV = base.B2i32(int32(1)<<(uint(o)%32)&5248 == 0)
	if int32(1)<<(uint(o)%32)&5248 == 0 {
		aj = aV
		goto e
	}
	al = aV
	goto d
F:
	aW = 0
	m.StepsLeft = c - 1
	Fn9497(m, b, R, B, aW, aW)
	a = m.M
	c = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		I = l
		J = ak
		K = o
		L = f
		N = x
		O = y
		P = C
		Q = 2
		goto a
	}
	goto G
I:
	bX = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if f != 0 {
		goto W
	}
	aX = 0
X:
	aY = b + 28
	b0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ac
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(d))) = ac
	c1 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c1
	W = aZ
	H = bX
	X = b1
	Y = d + 16
	Z = d + 8
	goto J
W:
	bY = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bZ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aX = bY + bZ
	goto X
K:
	r = 0
	b3 = m.G1
	if b3 == 2 {
		goto Y
	}
	aa = X
	am = W
	an = Y
	ao = Z
	ap = f
	aq = d
	a0 = r
	ar = r
	as = r
	at = r
	au = r
Z:
	cj = m.G1
	if cj == 2 {
		goto aa
	}
	a1 = r
ab:
	cq = m.G1
	if cq == 0 {
		goto ac
	}
	s = a0
	a3 = r
ad:
	cr = m.G1
	if cr == 0 {
		goto ae
	}
af:
	ct = m.G1
	a6 = 0
	if base.B2i32(ct == a6)|base.B2i32(a1 == a6) != 0 {
		goto ag
	}
	a7 = s
ah:
	g = a7
ai:
	cw = m.G1
	if cw == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cH = m.G1
	if cH == 1 {
		I = l
		J = W
		K = H
		L = f
		N = X
		O = Y
		P = Z
		Q = 3
		goto a
	}
	z = a8
	goto L
Y:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 44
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
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = b8
	am = ci
	an = ca
	ao = cb
	ap = cc
	aq = cg
	a0 = ch
	ar = cf
	as = ce
	at = cd
	au = b9
	goto Z
ak:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = s
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 44
	a8 = 0
	goto f
aa:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	a1 = cp
	goto ab
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	s = a2
	a3 = base.B2i32(a2 == 0)
	goto ad
ae:
	if a3 != 0 {
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(s+4)))
	av = *(*int32)(unsafe.Add(a, uint32(s+8)))
	a4 = cs - av
	a5 = s + av
	ab = (-12 - a5) & 3
	if uint32(a4) < uint32(ab) {
		goto g
	}
	if !(uint32(a4-ab) < 48) {
		*(*int32)(unsafe.Add(a, uint32(s+8))) = ab + av + 48
		g = ab + (a5 + 12)
		goto ai
	}
g:
	goto af
ag:
	m.StepsLeft = c - 1
	cu = Fn9181(m, aa, 48, 4)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto ak
	}
	a7 = cu
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = am
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(au)
	cx = 11
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cx)
	c2 = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = c4
	a8 = g
	goto f
M:
	aw = l
	goto N
O:
	m.StepsLeft = c - 1
	Fn9498(m, b, R, B, z, A, aw)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		I = aw
		J = W
		K = H
		L = z
		N = X
		O = Y
		P = Z
		Q = 4
		goto a
	}
	goto P
Q:
	cM = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = H - cM
	cN = *(*int32)(unsafe.Add(a, uint32(b+204)))
	*(*int32)(unsafe.Add(a, uint32(z+12))) = cN - H
	goto R
S:
	m.G0 = d + 48
	m.StepsLeft = c
	return a9
}
func Fn9574(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bs, bt, bu, bv, bw, v, bx, by, bz, bA, bB, bC, R, o, aK int32
	var am, aL, c, bD, bE, bF, bG, bH, bI, bJ, f, bK, bL, aM, H, D int32
	var bM, aN, S, bN, bO, bP, bQ, bR, I, bS, bT, bU, bV, bW, J, an int32
	var aO, aP, T, bX, bY, bZ, b0, b1, b2, b3, U, b4, b5, aQ, K, V int32
	var b6, L, b7, aR, aS, b8, b9, ao, ca, W, aT, cb, cc, X, Y, cd int32
	var ce, aU, cf, aV, Z, aW, aX, cg, aY, ap, aq, ch, ci, aa, cj, ck int32
	var cl, aZ, a0, cm, ar, as, at, au, cn, co, cp, cq, cr, cs, N, ct int32
	var cu, cv, a1, cw, p, cx, n, cy, cz, cA, a2, cB, av, cC, cD, ab int32
	var a3, cE, cF, cG, aw, cH, O, cI, cJ, ac, cK, a4, cL, cM, cN, ax int32
	var cO, P, cP, ad, cQ, a5, cR, cS, cT, ay, cU, E, cV, a6, Q, d int32
	var cW, a7, cX, cY, cZ, ae, c0, c1, c2, c3, s, c4, w, af, c5, c6 int32
	var c7, q, c8, a8, c9, da, db, dc, dd, ag, de, df, dg, dh, az, aA int32
	var aB, a9, di, dj, dk, dl, dm, dn, do, ba, dp, dq, F, aC, ah, ai int32
	var dr, bb, bc, ds, dt, aj, du, bd, dv, be, dw, dx, dy, dz, dA, dB int32
	var ak, dC, dD, dE, bf, dF, x, dG, dH, dI, bg, dJ, bh, bi, bj, aD int32
	var dK, dL, dM, t, dN, y, u, z, A, dO, al, aE, aF, aG, dP, dQ int32
	var dR, dS, bk, dT, dU, dV, dW, dX, dY, dZ, bl, d0, d1, d2, d3, d4 int32
	var d5, d6, bm, d7, d8, aH, d9, bn, bo, ea, eb, ec, ed, ee, ef, eg int32
	var eh, bp, ei, ej, ek, el, em, en, eo, g, h, i, j, k, ep, eq int32
	var er, es, et, eu, B, ev, ew, ex int32
	var ey, r, bq, e, aI, br, C, aJ, l int64
	_, _ = dQ, ea
	G = 0
	bs = m.G1
	if bs == 2 {
		goto f
	}
	R = l0
	o = l1
	aK = G
	am = G
	aL = G
	c = G
	r = 0
g:
	bD = m.G1
	if bD == 2 {
		goto h
	}
	f = G
i:
	bK = m.G1
	if bK == 0 {
		goto j
	}
	H = aK
	D = aL
k:
	bM = m.G1
	aN = 0
	if base.B2i32(bM == aN)|base.B2i32(f == aN) != 0 {
		goto l
	}
	p = R
m:
	cx = m.G1
	if cx != 0 {
		goto n
	}
	n = base.B2i32(p != -1)
o:
	cy = m.G1
	if n|cy == 0 {
		goto p
	}
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	av = H
r:
	cC = m.G1
	cD = m.G1
	if cD != 0 {
		goto s
	}
	ab = base.B2i32(av != -1)
t:
	if ab != 0 {
		goto u
	}
	a3 = 1
v:
	if a3 != 0 {
		goto w
	}
	O = p
x:
	cI = m.G1
	if cI == 0 {
		goto y
	}
	ac = ab
z:
	cK = m.G1
	if ac != 0 {
		goto A
	}
	a4 = 1
B:
	if a4 != 0 {
		goto C
	}
	P = O
D:
	cP = m.G1
	if cP == 0 {
		goto E
	}
	ad = ac
	e = r
F:
	cQ = m.G1
	if ad != 0 {
		goto G
	}
	a5 = 1
H:
	if a5 != 0 {
		goto I
	}
	E = P
J:
	cV = m.G1
	if cV == 0 {
		goto K
	}
	Q = ad
	d = n
L:
	cW = m.G1
	if d != 0 {
		goto M
	}
	a7 = 1
N:
	if a7 != 0 {
		goto O
	}
	w = E
	af = Q
P:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 7) != 0 {
		goto Q
	}
	q = c
R:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 8) != 0 {
		goto S
	}
	x = af
T:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 9) != 0 {
		goto U
	}
	bg = w
V:
	dJ = m.G1
	if dJ == 0 {
		goto W
	}
	aD = bg
X:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 10) != 0 {
		goto Y
	}
	t = x
Z:
	dN = m.G1
	if dN == 0 {
		goto aa
	}
ab:
	y = aD
	u = t
	z = d
	A = q
	C = e
b:
	dO = m.G1
	if dO == 0 {
		goto ac
	}
	al = y
	aE = u
	aF = z
	aG = A
	aJ = C
ad:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 11) != 0 {
		goto ae
	}
af:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 12) != 0 {
		goto ag
	}
ah:
	eo = m.G1
	if eo == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 32
	bw = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	by = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ey = *(*int64)(unsafe.Add(a, uint32(v)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	R = bx
	o = bC
	aK = by
	am = bz
	aL = bA
	c = bB
	r = ey
	goto g
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = k
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = l
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 32
	m.StepsLeft = b
	return 0
h:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	f = bJ
	goto i
j:
	bL = m.G0
	aM = bL - 144
	m.G0 = aM
	H = 0
	D = aM
	goto k
l:
	S = 0
	bN = m.G1
	if bN == 2 {
		goto aj
	}
	J = R
	an = 67108864
	aO = S
	aP = S
	T = S
ak:
	bX = m.G1
	if bX == 2 {
		goto al
	}
	U = S
am:
	b4 = m.G1
	if b4 == 0 {
		goto an
	}
	K = aO
	V = aP
ao:
	b6 = m.G1
	if b6 == 0 {
		goto ap
	}
	L = V
aq:
	b7 = m.G1
	aR = 0
	if base.B2i32(b7 == aR)|base.B2i32(U == aR) != 0 {
		goto ar
	}
	ao = J
as:
	ca = m.G1
	if ca == 0 {
		Z = ao
		aW = L
		aX = T
		goto at
	}
	W = ao
	aT = L
au:
	cb = m.G1
	if cb == 0 {
		goto av
	}
	X = aT
	Y = T
aw:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(U == 1) != 0 {
		goto ax
	}
	aV = W
ay:
	Z = aV
	aW = X
	aX = Y
at:
	cg = m.G1
	if cg == 0 {
		goto az
	}
	ap = aW
	aq = aX
aA:
	ch = m.G1
	if ch == 0 {
		goto aB
	}
	aa = ap
aC:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(U == 2) != 0 {
		goto aD
	}
	aZ = aa
aE:
	a0 = aZ
aF:
	cm = m.G1
	if cm == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cw = m.G1
	if cw == 1 {
		g = R
		h = H
		i = am
		j = c
		l = r
		k = 0
		goto a
	}
	p = a1
	goto m
aj:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	bT = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(I)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = bS
	an = bW
	aO = bT
	aP = bU
	T = bV
	goto ak
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = au
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ar
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = at
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 20
	a1 = 0
	goto d
al:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	U = b3
	goto am
an:
	b5 = m.G0
	aQ = b5 - 16
	m.G0 = aQ
	K = aQ
	V = 0
	goto ao
ap:
	if V != 0 {
		W = J
		aT = V
		goto au
	}
	L = K + 12
	goto aq
ar:
	aS = 1
	m.StepsLeft = b - 1
	b8 = Fn9728(m, J, L, 18889364, 18889368, aS)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == aS {
		ar = J
		as = L
		at = T
		au = 0
		goto c
	}
	ao = b8
	goto as
av:
	cc = *(*int32)(unsafe.Add(a, _consts[90]))
	X = K + 12
	Y = cc
	goto aw
ax:
	m.StepsLeft = b - 1
	ce = Fn9747(m, W, X, 18889364, Y)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cf = m.G1
	if cf == aU {
		ar = W
		as = X
		at = Y
		au = aU
		goto c
	}
	aV = ce
	goto ay
az:
	aY = -1
	ap = aY
	aq = base.B2i32(Z != aY)
	goto aA
aB:
	if aq != 0 {
		ci = *(*int32)(unsafe.Add(a, _consts[91]))
		aa = ci
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 44
	a0 = ap
	goto aF
aD:
	m.StepsLeft = b - 1
	ck = Fn9718(m, Z, aa, an)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		ar = Z
		as = aa
		at = aq
		au = 2
		goto c
	}
	aZ = ck
	goto aE
aG:
	m.G0 = K + 16
	a1 = a0
	goto d
n:
	n = am
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	y = p
	u = H
	z = n
	A = c
	C = r
	goto b
q:
	m.StepsLeft = b - 1
	cA = Fn9691(m, p, D)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cB = m.G1
	if cB == a2 {
		g = p
		h = H
		i = n
		j = c
		l = r
		k = a2
		goto a
	}
	av = cA
	goto r
s:
	ab = av
	goto t
u:
	a3 = cC
	goto v
w:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 2) != 0 {
		goto aH
	}
	aw = p
aI:
	cH = m.G1
	if cH == 0 {
		goto aJ
	}
	O = aw
	goto x
aH:
	m.StepsLeft = b - 1
	cF = Fn9708(m, p)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		g = p
		h = ab
		i = n
		j = c
		l = r
		k = 2
		goto a
	}
	aw = cF
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	y = aw
	u = 0
	z = n
	A = c
	C = r
	goto b
y:
	cJ = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ac = base.B2i32(cJ&61440 != 16384)
	goto z
A:
	a4 = cK
	goto B
C:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 3) != 0 {
		goto aK
	}
	ax = O
aL:
	cO = m.G1
	if cO == 0 {
		goto aM
	}
	P = ax
	goto D
aK:
	m.StepsLeft = b - 1
	cM = Fn9708(m, O)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		g = O
		h = ac
		i = n
		j = c
		l = r
		k = 3
		goto a
	}
	ax = cM
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
	y = ax
	u = 0
	z = n
	A = c
	C = r
	goto b
E:
	bq = *(*int64)(unsafe.Add(a, uint32(D)+48))
	ad = base.B2i32(0 <= bq)
	e = bq
	goto F
G:
	a5 = cQ
	goto H
I:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 4) != 0 {
		goto aN
	}
	ay = P
aO:
	cU = m.G1
	if cU == 0 {
		goto aP
	}
	E = ay
	goto J
aN:
	m.StepsLeft = b - 1
	cS = Fn9708(m, P)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		g = P
		h = ad
		i = n
		j = c
		l = e
		k = 4
		goto a
	}
	ay = cS
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	y = ay
	u = 0
	z = n
	A = c
	C = e
	goto b
K:
	a6 = base.B2i32(4294967296 <= uint64(e))
	if 4294967296 <= uint64(e) {
		al = E
		aE = a6
		aF = n
		aG = c
		aJ = e
		goto ad
	}
	Q = a6
	d = base.I32_wrap_i64(e)
	goto L
M:
	a7 = cW
	goto N
O:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 5) != 0 {
		goto aQ
	}
	ae = E
aR:
	c0 = m.G1
	if c0 == 0 {
		goto aS
	}
aT:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 6) != 0 {
		goto aU
	}
	s = Q
aV:
	c4 = m.G1
	if c4 == 0 {
		goto aW
	}
	w = ae
	af = s
	goto P
aQ:
	m.StepsLeft = b - 1
	cY = Fn9708(m, E)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		g = E
		h = Q
		i = d
		j = c
		l = e
		k = 5
		goto a
	}
	ae = cY
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto aT
aU:
	m.StepsLeft = b - 1
	c2 = Fn4591(m, 32)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		g = ae
		h = Q
		i = d
		j = c
		l = e
		k = 6
		goto a
	}
	s = c2
	goto aV
aW:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(s))) = 18106008
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = aI
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = 0
	y = ae
	u = s
	z = d
	A = c
	C = e
	goto b
Q:
	m.StepsLeft = b - 1
	c6 = Fn4591(m, d)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		g = w
		h = af
		i = d
		j = c
		l = e
		k = 7
		goto a
	}
	q = c6
	goto R
S:
	a8 = 0
	c9 = m.G1
	if c9 == 2 {
		goto aX
	}
	az = w
	aA = q
	aB = d
	a9 = a8
aY:
	di = m.G1
	if di == 2 {
		goto aZ
	}
	ba = a8
a0:
	dp = m.G1
	if dp == 0 {
		goto a1
	}
	aC = aA
	ah = aB
	ai = a9
a2:
	dr = m.G1
	bb = 0
	if base.B2i32(dr == bb)|base.B2i32(ba == bb) != 0 {
		goto a3
	}
	aj = ah
a4:
	du = m.G1
	if du == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dF = m.G1
	if dF == 1 {
		g = w
		h = af
		i = d
		j = q
		l = e
		k = 8
		goto a
	}
	x = bf
	goto T
aX:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(ag)))
	df = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	az = de
	aA = df
	aB = dg
	a9 = dh
	goto aY
a6:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = az
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = ai
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 16
	bf = 0
	goto e
aZ:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	ba = do
	goto a0
a1:
	dq = m.G0
	F = dq - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aA
	aC = F + 8
	ah = F + 4
	ai = F
	goto a2
a3:
	bc = 1
	m.StepsLeft = b - 1
	ds = Fn9712(m, az, aC, bc, ah)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == bc {
		goto a6
	}
	aj = ds
	goto a4
a5:
	if aj != 0 {
		goto a7
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	be = dv
a8:
	m.G0 = ai + 16
	bf = be
	goto e
a7:
	if aj == 76 {
		goto a9
	}
	bd = aj
ba:
	*(*int32)(unsafe.Add(a, _consts[59])) = bd
	be = -1
	goto a8
a9:
	bd = 8
	goto ba
U:
	m.StepsLeft = b - 1
	dH = Fn9708(m, w)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		g = w
		h = x
		i = d
		j = q
		l = e
		k = 9
		goto a
	}
	bg = dH
	goto V
W:
	bh = base.B2i32(x == -1)
	if bh == 0 {
		goto bb
	}
	bj = bh
bc:
	m.StepsLeft = b - 1
	Fn4614(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	y = bj
	u = 0
	z = d
	A = q
	C = e
	goto b
bd:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	aD = bi
	goto X
bb:
	bi = base.B2i32(x == d)
	if x == d {
		goto bd
	}
	bj = bi
	goto bc
Y:
	m.StepsLeft = b - 1
	dL = Fn4591(m, 32)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		g = aD
		h = x
		i = d
		j = q
		l = e
		k = 10
		goto a
	}
	t = dL
	goto Z
aa:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t))) = q
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = 0
	goto ab
ac:
	m.G0 = D + 144
	m.StepsLeft = b
	return u
ae:
	m.StepsLeft = b - 1
	dQ = Fn9708(m, al)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		g = al
		h = aE
		i = aF
		j = aG
		l = aJ
		k = 11
		goto a
	}
	goto af
ag:
	bk = 0
	dT = m.G1
	if dT == 2 {
		goto be
	}
	bl = bk
bf:
	d0 = m.G1
	if d0 == 2 {
		goto bg
	}
	bm = bk
bh:
	d7 = m.G1
	if d7 == 0 {
		goto bi
	}
	aH = bl
bj:
	d9 = m.G1
	bn = 0
	if base.B2i32(d9 == bn)|base.B2i32(bm == bn) != 0 {
		goto bk
	}
bl:
	ec = m.G1
	if ec == 0 {
		goto bm
	}
bn:
	en = m.G1
	if en == 1 {
		g = al
		h = aE
		i = aF
		j = aG
		l = aJ
		k = 12
		goto a
	}
	goto ah
be:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bl = dZ
	goto bf
bo:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + bp
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = aH
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + bp
	goto bn
bg:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bm = d6
	goto bh
bi:
	d8 = *(*int32)(unsafe.Add(a, _consts[92]))
	aH = d8
	goto bj
bk:
	bo = 1
	m.StepsLeft = b - 1
	ea = Fn9813(m, 17002014, 33, bo, aH)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == bo {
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
}
func Fn9755(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, au, av, aw, ax, ay, n, az, aA, aB, b, K, L, aC, aD, aE int32
	var aF, aG, aH, aI, N, aJ, O, P, o, p, Q, aK, R, aL, S, aM int32
	var aN, aO, aP, aQ, g, aR, aS, aT, aU, aV, f, s, T, U, t, aW int32
	var aX, aY, aZ, a0, a1, a2, u, a3, a4, V, h, i, a5, W, a6, a7 int32
	var a8, a9, ba, X, bb, bc, c, Y, bd, be, bf, bg, bh, bi, bj, Z int32
	var bk, aa, bl, bm, v, bn, bo, w, bp, ab, x, bq, br, bs, y, bt int32
	var bu, ac, bv, bw, bx, by, bz, bA, ad, bB, bC, bD, z, bE, A, bF int32
	var bG, B, C, bH, D, bI, bJ, ae, bK, bL, af, E, bM, ag, ah, ai int32
	var bN, bO, bP, bQ, bR, bS, j, bT, bU, bV, aj, bW, q, bX, bY, bZ int32
	var ak, al, F, G, b0, H, b1, k, I, J, am, b2, b3, b4, b5, b6 int32
	var b7, r, b8, b9, ca int32
	var an, cb, ao, cc, ap, l, aq, ar, as, at int64
	_ = bq
	d = 0
	an = 0
	au = m.G1
	if au == 2 {
		goto g
	}
	b = l0
	K = d
	L = d
	ao = an
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	N = d
j:
	aJ = m.G1
	if aJ != 0 {
		goto k
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+88))
	o = P
	p = O
	l = cc + base.I64_extend_i32_s(O-P)
	aq = ap
	Q = base.B2i32(ap == 0)
l:
	aK = m.G1
	R = 0
	if base.B2i32(Q|aK == R)&base.B2i32(aq <= l) == R {
		goto m
	}
	F = o
	G = p
n:
	b0 = m.G1
	if b0 == 0 {
		goto o
	}
	H = F
p:
	b1 = m.G1
	if b1 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 20
	ay = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cb = *(*int64)(unsafe.Add(a, uint32(n)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b = az
	K = aB
	L = aA
	ao = cb
	goto h
r:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = l
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	m.StepsLeft = e
	return 0
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	N = aI
	goto j
k:
	o = K
	p = L
	l = ao
	aq = an
	Q = 0
	goto l
m:
	aL = m.G1
	S = 0
	if base.B2i32(aL == S)|base.B2i32(N == S) != 0 {
		goto s
	}
	q = o
t:
	bX = m.G1
	if bX != 0 {
		goto u
	}
	if 0 <= q {
		H = q
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = bY
	al = bZ
v:
	F = al
	G = ak
	goto n
s:
	aM = m.G1
	if aM == 2 {
		goto w
	}
	f = b
	s = d
	T = d
	U = d
	t = d
x:
	aW = m.G1
	if aW == 2 {
		goto y
	}
	u = d
z:
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	h = T
	i = U
B:
	a5 = m.G1
	W = 0
	if base.B2i32(a5 == W)|base.B2i32(u == W) != 0 {
		goto C
	}
	A = s
D:
	bF = m.G1
	if bF == 0 {
		goto E
	}
	B = A
	C = t
F:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(u == 1) != 0 {
		goto G
	}
	ae = f
H:
	bK = m.G1
	if bK == 0 {
		goto I
	}
	af = h
J:
	E = af
b:
	bM = m.G1
	if bM == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		goto r
	}
	q = aj
	goto t
w:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	f = aR
	s = aV
	T = aS
	U = aT
	t = aU
	goto x
d:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ai
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ah
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	aj = 0
	goto c
y:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	u = a2
	goto z
A:
	a4 = m.G0
	V = a4 - 16
	m.G0 = V
	h = -1
	i = V
	goto B
C:
	a6 = m.G1
	if a6 == 2 {
		goto L
	}
	c = f
	Y = d
M:
	bd = m.G1
	if bd == 2 {
		goto N
	}
	Z = d
O:
	bk = m.G1
	if bk == 0 {
		goto P
	}
	v = Y
Q:
	bn = m.G1
	if bn == 0 {
		goto R
	}
	w = v
S:
	bp = m.G1
	ab = 0
	if base.B2i32(bp == ab)|base.B2i32(Z == ab) != 0 {
		goto T
	}
e:
	bs = m.G1
	if bs == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bE = m.G1
	if bE == 1 {
		ag = s
		ah = t
		ai = 0
		goto d
	}
	A = z
	goto D
L:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(X)))
	bc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c = bb
	Y = bc
	goto M
V:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = x
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = c
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = w
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	z = 0
	goto a
N:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	Z = bj
	goto O
P:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aa | (aa - 1)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = base.B2i32(bl == bm)
	goto Q
R:
	if v != 0 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	w = bo
	goto S
T:
	x = 0
	m.StepsLeft = e - 1
	bq = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, c, x, x)
	a = m.M
	e = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto V
	}
	goto e
U:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&4 == 0 {
		bt = *(*int32)(unsafe.Add(a, uint32(c)+40))
		bu = *(*int32)(unsafe.Add(a, uint32(c)+44))
		ac = bt + bu
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
		z = y << 27 >> 31
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y | 32
	z = -1
	goto a
E:
	if A != 0 {
		E = h
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	B = i + 15
	C = bG
	goto F
G:
	D = 1
	m.StepsLeft = e - 1
	bI = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, f, B, D)
	a = m.M
	e = m.StepsLeft
	bJ = m.G1
	if bJ == D {
		ag = B
		ah = C
		ai = D
		goto d
	}
	ae = bI
	goto H
I:
	if ae != 1 {
		E = h
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	af = bL
	goto J
K:
	m.G0 = i + 16
	aj = E
	goto c
u:
	ak = p
	al = q
	goto v
o:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l + base.I64_extend_i32_s(F-G)
	m.StepsLeft = e
	return -1
q:
	ar = l + 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if as == 0 {
		J = I
		goto f
	}
	at = as - ar
	if base.I64_extend_i32_s(I-k) <= at {
		J = I
		goto f
	}
	J = base.I32_wrap_i64(at) + k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar + base.I64_extend_i32_s(am-k)
	if uint32(k) <= uint32(am) {
		goto W
	}
X:
	m.StepsLeft = e
	return H
W:
	*(*uint8)(unsafe.Add(a, uint32(k-1))) = uint8(H)
	goto X
}
