package p114

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p104"
	"math"
	"unsafe"
)

func Fn55(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, cA, cB, cC, cD, cE, w, cF, cG, cH, cI, cJ, bd, K, x, be int32
	var as, cK, cL, cM, cN, cO, cP, cQ, f, cR, cS, bf, cT, L, s, cU int32
	var cV, N, cW, bg, cX, cY, cZ, c0, c1, c2, c3, y, c4, c5, c6, c7 int32
	var c8, c9, da, O, db, dc, bh, at, dd, de, df, dg, dh, au, di, dj int32
	var dk, z, av, bi, dl, dm, dn, do, dp, dq, dr, aw, ds, dt, ax, du int32
	var bj, dv, dw, ay, dx, dy, bk, dz, bl, dA, bm, bn, dB, dC, dD, dE int32
	var dF, dG, az, dH, dI, dJ, bo, dK, P, dL, aA, dM, dN, dO, dP, dQ int32
	var bp, dR, dS, c, bq, dT, dU, dV, dW, dX, dY, dZ, aB, d0, br, bs int32
	var bt, aC, d1, d2, d3, aD, d4, bu, d5, d6, Q, d7, d8, bv, d9, bw int32
	var R, ea, bx, by, eb, ec, ed, ee, ef, eg, bz, eh, ei, ej, bA, bB int32
	var ek, A, el, bC, em, S, en, eo, ep, eq, er, T, es, et, eu, ev int32
	var U, aE, bD, bE, ew, ex, ey, ez, eA, eB, eC, aF, eD, eE, eF, bF int32
	var eG, eH, V, aG, eI, bG, eJ, eK, aH, eL, bH, eM, aI, aJ, eN, bI int32
	var eO, bJ, bK, bL, bM, eP, eQ, eR, eS, eT, eU, W, eV, eW, eX, eY int32
	var aK, aL, eZ, e0, e1, e2, e3, bN, e4, e5, e6, e7, e8, e9, bO, fa int32
	var fb, fc, B, e, fd, bP, fe, ff, bQ, fg, aM, fh, t, fi, fj, X int32
	var fk, Y, fl, fm, fn, fo, fp, Z, fq, fr, fs, ft, aN, bR, bS, aO int32
	var fu, fv, fw, fx, fy, fz, fA, aP, fB, bT, fC, aQ, aa, fD, fE, ab int32
	var fF, bU, bV, fG, fH, C, fI, fJ, fK, aR, aS, fL, fM, bW, fN, bX int32
	var fO, bY, bZ, b0, b1, fP, fQ, fR, fS, fT, fU, ac, fV, fW, fX, b2 int32
	var fY, u, fZ, f0, ad, f1, ae, f2, f3, f4, f5, f6, af, f7, f8, f9 int32
	var ga, aT, b3, b4, aU, gb, gc, gd, ge, gf, gg, gh, aV, gi, b5, gj int32
	var aW, ag, gk, gl, ah, gm, b6, b7, gn, gp, D, gq, gr, gs, aX, aY int32
	var gt, gu, b8, gv, b9, gw, ca, cb, cc, cd, gx, gy, gz, gA, gB, gC int32
	var ai, gD, gE, gF, ce, gG, E, gH, gI, gJ, gK, aj, gL, gM, gN, cf int32
	var cg, gO, aZ, gP, gQ, gR, gS, gT, a0, gU, gV, gW, ak, a1, ch, gX int32
	var gY, gZ, g0, g1, g2, g3, ci, g4, g5, a2, g6, cj, ck, g7, g8, cl int32
	var g9, ha, hb, hc, hd, he, hf, a3, hg, hh, hi, cm, hj, a4, hk, al int32
	var hl, a5, hm, hn, ho, hp, hq, a6, hr, hs, ht, am, an, F, hu, hv int32
	var hw, hx, hy, hz, hA, g, hB, cn, a7, hC, hD, ao, hE, hF, co, hG int32
	var d, hH, hI, G, hJ, cp, hK, hL, hM, cq, v, hN, hO, a8, hP, cr int32
	var cs, ap, hQ, hR, hS, aq, hT, H, a9, hU, hV, hW, I, hX, hY, ba int32
	var hZ, h0, h1, bb, h2, ct, cu, cv, h3, h4, h5, cw, ar, h6, h, i int32
	var j, k, h7, h8, h9, ia, ib, ic, bc, id, ie, ig, cx, ih, cy, cz int32
	var ii, l, n, o, p, q, ij, ik, il, im, in, io, J, ip, iq, ir int32
	r = 0
	cA = m.G1
	if cA == 2 {
		goto t
	}
	bd = l0
	K = r
	x = r
	be = r
	as = r
u:
	cK = m.G1
	if cK == 2 {
		goto v
	}
	f = r
w:
	cR = m.G1
	if cR == 0 {
		goto x
	}
	L = bd
	s = be
y:
	cU = m.G1
	if cU == 0 {
		goto z
	}
	N = L
A:
	cW = m.G1
	bg = 0
	if base.B2i32(cW == bg)|base.B2i32(f == bg) != 0 {
		goto B
	}
C:
	bO = N
D:
	fa = m.G1
	if fa == 0 {
		goto E
	}
	B = bO
	e = as
F:
	fd = m.G1
	if B != 0 {
		goto G
	}
	bP = 1
H:
	if bP != 0 {
		goto I
	}
	t = B
J:
	fi = m.G1
	if fi == 0 {
		goto K
	}
	X = K
L:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
	u = X
N:
	fZ = m.G1
	if fZ == 0 {
		goto O
	}
	ad = x
P:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
	E = ad
R:
	gH = m.G1
	if gH == 0 {
		goto S
	}
T:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
	aj = t
V:
	gL = m.G1
	gM = m.G1
	if gM != 0 {
		goto W
	}
	gN = *(*int32)(unsafe.Add(a, _consts[0]))
	cf = base.B2i32(gN == 0)
X:
	if cf != 0 {
		goto Y
	}
	cg = 1
Z:
	if cg != 0 {
		goto aa
	}
	al = aj
ab:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	cy = al
ad:
	cz = cy
ae:
	ii = m.G1
	if ii == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 20
	cE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bd = cF
	K = cJ
	x = cI
	be = cG
	as = cH
	goto u
a:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = q
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 20
	m.StepsLeft = b
	return 0
v:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	f = cQ
	goto w
x:
	cS = m.G0
	bf = cS - 16
	m.G0 = bf
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	L = base.B2i32(cT == 0)
	s = bf
	goto y
z:
	if L != 0 {
		bO = L
		goto D
	}
	cV = *(*int32)(unsafe.Add(a, _consts[6]))
	N = cV
	goto A
B:
	cX = m.G1
	if cX == 2 {
		goto ag
	}
	y = N
ah:
	c4 = m.G1
	if c4 == 2 {
		goto ai
	}
	O = r
aj:
	db = m.G1
	if db|y != 0 {
		goto ak
	}
g:
	e9 = m.G1
	if e9 == 1 {
		l = N
		n = K
		o = x
		p = as
		q = 0
		goto a
	}
	goto C
ag:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	y = c3
	goto ah
c:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aL
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + bN
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = aK
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + bN
	goto g
ai:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	O = da
	goto aj
ak:
	dc = m.G1
	bh = 0
	if base.B2i32(dc == bh)|base.B2i32(O == bh) != 0 {
		goto al
	}
	P = y
am:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(O == 1) != 0 {
		goto an
	}
	A = P
ao:
	el = m.G1
	if el == 0 {
		goto ap
	}
aq:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(O == 2) != 0 {
		goto ar
	}
as:
	goto g
al:
	at = 0
	dd = m.G1
	if dd == 2 {
		goto at
	}
	z = y
	av = at
	bi = at
au:
	dl = m.G1
	if dl == 2 {
		goto av
	}
	aw = at
aw:
	ds = m.G1
	if ds == 0 {
		goto ax
	}
	ax = bi
ay:
	du = m.G1
	bj = 0
	if base.B2i32(du == bj)|base.B2i32(aw == bj) != 0 {
		goto az
	}
	ay = av
aA:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(aw == 1) != 0 {
		goto aB
	}
	bl = z
aC:
	dA = m.G1
	if dA == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dK = m.G1
	if dK == 1 {
		aK = y
		aL = 0
		goto c
	}
	P = bo
	goto am
at:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 12
	dh = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	dj = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(au)+8))
	z = di
	av = dk
	bi = dj
	goto au
i:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bn
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(az))) = z
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bm
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	bo = 0
	goto h
av:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aw = dr
	goto aw
ax:
	m.StepsLeft = b - 1
	dt = Fn9840(m, z)
	a = m.M
	b = m.StepsLeft
	ax = dt
	goto ay
az:
	m.StepsLeft = b - 1
	dv = Fn3617(m)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bm = av
		bn = 0
		goto i
	}
	ay = dv
	goto aA
aB:
	m.StepsLeft = b - 1
	dy = Fn7567(m, z, ax, ay)
	a = m.M
	b = m.StepsLeft
	bk = 1
	dz = m.G1
	if dz == bk {
		bm = ay
		bn = bk
		goto i
	}
	bl = dy
	goto aC
aD:
	bo = bl
	goto h
an:
	aA = 0
	dM = m.G1
	if dM == 2 {
		goto aE
	}
	c = P
	bq = aA
aF:
	dT = m.G1
	if dT == 2 {
		goto aG
	}
	aB = aA
aH:
	d0 = m.G1
	if d0 == 0 {
		goto aI
	}
	bt = aA
	aC = bq
aJ:
	d1 = m.G1
	if d1 == 0 {
		goto aK
	}
	aD = aC
aL:
	d4 = m.G1
	bu = 0
	if base.B2i32(d4 == bu)|base.B2i32(aB == bu) != 0 {
		goto aM
	}
	Q = c
aN:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(aB == 1) != 0 {
		goto aO
	}
	bw = Q
aP:
	R = bw
d:
	ea = m.G1
	if ea == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bB = 1
	ek = m.G1
	if ek == bB {
		aK = P
		aL = bB
		goto c
	}
	A = bA
	goto ao
aE:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 8
	dQ = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(bp)))
	dS = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	c = dR
	bq = dS
	goto aF
k:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = by
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bx
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = aD
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 8
	bA = 0
	goto j
aG:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	aB = dZ
	goto aH
aI:
	br = c & 3
	if c == 0 {
		goto e
	}
	if br != 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if bs&16415 != 16389 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs & -16411
e:
	bt = base.B2i32(c == 0)
	aC = br
	goto aJ
aK:
	if bt != 0 {
		R = c
		goto d
	}
	if aC != 0 {
		R = c
		goto d
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if d2&8 != 0 {
		R = c
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aD = d3
	goto aL
aM:
	m.StepsLeft = b - 1
	d5 = Fn7528(m, c, aD)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bx = c
		by = 0
		goto k
	}
	Q = d5
	goto aN
aO:
	m.StepsLeft = b - 1
	d8 = Fn6077(m, Q)
	a = m.M
	b = m.StepsLeft
	bv = 1
	d9 = m.G1
	if d9 == bv {
		bx = Q
		by = bv
		goto k
	}
	bw = d8
	goto aP
aQ:
	bA = R
	goto j
ap:
	bC = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(bC+556))) = A
	*(*int32)(unsafe.Add(a, uint32(bC+552))) = A
	goto aq
ar:
	S = 0
	en = m.G1
	if en == 2 {
		goto aR
	}
	U = A
	aE = S
	bD = S
	bE = S
aS:
	ew = m.G1
	if ew == 2 {
		goto aT
	}
	aF = S
aU:
	eD = m.G1
	if eD == 0 {
		goto aV
	}
	V = bD
	aG = bE
aW:
	eI = m.G1
	bG = 0
	if base.B2i32(eI == bG)|base.B2i32(aF == bG) != 0 {
		goto aX
	}
	aH = aE
aY:
	eL = m.G1
	if eL == 0 {
		goto aZ
	}
	aI = U
	aJ = V
a0:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(aF == 1) != 0 {
		goto a1
	}
l:
	eY = m.G1
	if eY == 1 {
		aK = A
		aL = 2
		goto c
	}
	goto as
aR:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 16
	er = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(T)))
	et = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = es
	aE = ev
	bD = et
	bE = eu
	goto aS
m:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bM
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bJ
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bK
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 16
	goto l
aT:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	aF = eC
	goto aU
aV:
	eE = *(*int32)(unsafe.Add(a, _consts[7]))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+36)))
	bF = *(*int32)(unsafe.Add(a, uint32(eF+24)))
	eG = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	eH = *(*int32)(unsafe.Add(a, uint32(bF)))
	V = eH
	aG = eG
	goto aW
aX:
	m.StepsLeft = b - 1
	eJ = Fn7572(m, U)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		bJ = U
		bK = aE
		bL = V
		bM = 0
		goto m
	}
	aH = eJ
	goto aY
aZ:
	bH = *(*int32)(unsafe.Add(a, uint32(V+aG<<2-20)))
	m.StepsLeft = b - 1
	eM = Fn5668(m, bH)
	a = m.M
	b = m.StepsLeft
	aI = bH
	aJ = eM
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5649(m, aI, aH, aJ)
	a = m.M
	b = m.StepsLeft
	bI = 1
	eO = m.G1
	if eO == bI {
		bJ = aI
		bK = aH
		bL = aJ
		bM = bI
		goto m
	}
	goto l
E:
	fb = *(*int32)(unsafe.Add(a, _consts[1]))
	fc = *(*int32)(unsafe.Add(a, _consts[2]))
	B = fc
	e = fb
	goto F
G:
	bP = fd
	goto H
I:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(f == 1) != 0 {
		goto a2
	}
	aM = B
a3:
	fh = m.G1
	if fh == 0 {
		goto a4
	}
a5:
	t = aM
	goto J
a2:
	m.StepsLeft = b - 1
	ff = Fn7939(m, 16850902, 4)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	fg = m.G1
	if fg == bQ {
		l = B
		n = K
		o = x
		p = e
		q = bQ
		goto a
	}
	aM = ff
	goto a3
a4:
	*(*int32)(unsafe.Add(a, _consts[2])) = aM
	goto a5
K:
	fj = *(*int32)(unsafe.Add(a, _consts[3]))
	X = fj
	goto L
M:
	Y = 0
	fl = m.G1
	if fl == 2 {
		goto a6
	}
	aN = X
	bR = Y
	bS = Y
	aO = Y
a7:
	fu = m.G1
	if fu == 2 {
		goto a8
	}
	aP = Y
a9:
	fB = m.G1
	if fB == 0 {
		goto ba
	}
	aQ = bR
	aa = bS
bb:
	fD = m.G1
	if fD == 0 {
		goto bc
	}
	ab = aN
bd:
	fF = m.G1
	bU = 0
	if base.B2i32(fF == bU)|base.B2i32(aP == bU) != 0 {
		goto be
	}
bf:
	fH = m.G1
	if fH == 0 {
		goto bg
	}
	C = ab
bh:
	fI = m.G1
	if fI == 0 {
		goto bi
	}
	aR = aa
	aS = aO
bj:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(aP == 1) != 0 {
		goto bk
	}
	bX = C
bl:
	fO = m.G1
	if fO == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fY = m.G1
	if fY == 1 {
		l = t
		n = X
		o = x
		p = e
		q = 2
		goto a
	}
	u = b2
	goto N
a6:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 16
	fp = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(Z)))
	fr = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aN = fq
	bR = ft
	bS = fr
	aO = fs
	goto a7
o:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = b1
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bY
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aQ
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 16
	b2 = 0
	goto n
a8:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	aP = fA
	goto a9
ba:
	bT = *(*int32)(unsafe.Add(a, _consts[4]))
	fC = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	aQ = bT
	aa = base.B2i32(fC == 1)
	goto bb
bc:
	if aa != 0 {
		C = aN
		goto bh
	}
	fE = *(*int32)(unsafe.Add(a, _consts[8]))
	ab = fE
	goto bd
be:
	bV = 0
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16845613, bV)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		bY = ab
		bZ = aa
		b0 = aO
		b1 = bV
		goto o
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	fJ = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	fK = Fn9840(m, C)
	a = m.M
	b = m.StepsLeft
	aR = fJ
	aS = fK
	goto bj
bk:
	m.StepsLeft = b - 1
	fM = Fn7527(m, aR, C, aS, aQ)
	a = m.M
	b = m.StepsLeft
	bW = 1
	fN = m.G1
	if fN == bW {
		bY = C
		bZ = aR
		b0 = aS
		b1 = bW
		goto o
	}
	bX = fM
	goto bl
bm:
	b2 = bX
	goto n
O:
	f0 = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = f0
	goto P
Q:
	ae = 0
	f2 = m.G1
	if f2 == 2 {
		goto bn
	}
	aT = ad
	b3 = ae
	b4 = ae
	aU = ae
bo:
	gb = m.G1
	if gb == 2 {
		goto bp
	}
	aV = ae
bq:
	gi = m.G1
	if gi == 0 {
		goto br
	}
	aW = b3
	ag = b4
bs:
	gk = m.G1
	if gk == 0 {
		goto bt
	}
	ah = aT
bu:
	gm = m.G1
	b6 = 0
	if base.B2i32(gm == b6)|base.B2i32(aV == b6) != 0 {
		goto bv
	}
bw:
	gp = m.G1
	if gp == 0 {
		goto bx
	}
	D = ah
by:
	gq = m.G1
	if gq == 0 {
		goto bz
	}
	aX = ag
	aY = aU
bA:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(aV == 1) != 0 {
		goto bB
	}
	b9 = D
bC:
	gw = m.G1
	if gw == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gG = m.G1
	if gG == 1 {
		l = t
		n = u
		o = ad
		p = e
		q = 3
		goto a
	}
	E = ce
	goto R
bn:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 16
	f6 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(af)))
	f8 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aT = f7
	b3 = ga
	b4 = f8
	aU = f9
	goto bo
q:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = cd
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ca
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aW
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 16
	ce = 0
	goto p
bp:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	aV = gh
	goto bq
br:
	b5 = *(*int32)(unsafe.Add(a, _consts[4]))
	gj = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	aW = b5
	ag = base.B2i32(gj == 1)
	goto bs
bt:
	if ag != 0 {
		D = aT
		goto by
	}
	gl = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = gl
	goto bu
bv:
	b7 = 0
	m.StepsLeft = b - 1
	Fn3993(m, ah, 16845613, b7)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		ca = ah
		cb = ag
		cc = aU
		cd = b7
		goto q
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	gr = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	gs = Fn9840(m, D)
	a = m.M
	b = m.StepsLeft
	aX = gr
	aY = gs
	goto bA
bB:
	m.StepsLeft = b - 1
	gu = Fn7527(m, aX, D, aY, aW)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	gv = m.G1
	if gv == b8 {
		ca = D
		cb = aX
		cc = aY
		cd = b8
		goto q
	}
	b9 = gu
	goto bC
bD:
	ce = b9
	goto p
S:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(s))) = u
	goto T
U:
	m.StepsLeft = b - 1
	gJ = Fn8625(m, e, t, 2, s)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		l = t
		n = u
		o = E
		p = e
		q = 4
		goto a
	}
	aj = gJ
	goto V
W:
	cf = e
	goto X
Y:
	cg = gL
	goto Z
aa:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 5) != 0 {
		goto bE
	}
	a4 = aj
bF:
	hk = m.G1
	if hk == 0 {
		cz = a4
		goto ae
	}
	al = a4
	goto ab
bE:
	aZ = 0
	gP = m.G1
	if gP == 2 {
		goto bG
	}
	ak = 17013876
	a1 = aZ
	ch = aZ
bH:
	gX = m.G1
	if gX == 2 {
		goto bI
	}
	ci = aZ
bJ:
	g4 = m.G1
	if g4 == 0 {
		goto bK
	}
	a2 = ch
bL:
	g6 = m.G1
	cj = 0
	if base.B2i32(g6 == cj)|base.B2i32(ci == cj) != 0 {
		goto bM
	}
	cl = ak
bN:
	g9 = m.G1
	if g9 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hj = m.G1
	if hj == 1 {
		l = aj
		n = u
		o = E
		p = e
		q = 5
		goto a
	}
	a4 = cm
	goto bF
bG:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 12
	gT = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(a0)))
	gV = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	ak = gU
	a1 = gV
	ch = gW
	goto bH
bP:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = ck
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ak
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a2
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 12
	cm = 0
	goto r
bI:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	ci = g3
	goto bJ
bK:
	g5 = *(*int32)(unsafe.Add(a, _consts[5]))
	a2 = g5
	goto bL
bM:
	ck = 0
	m.StepsLeft = b - 1
	g7 = Fn7552(m, a2, ak, a1, ck)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		goto bP
	}
	cl = g7
	goto bN
bO:
	cm = cl
	goto r
ac:
	a5 = 0
	hm = m.G1
	if hm == 2 {
		goto bQ
	}
	am = al
	an = a5
	F = a5
bR:
	hu = m.G1
	if hu == 2 {
		goto bS
	}
	g = a5
bT:
	hB = m.G1
	cn = 0
	if base.B2i32(hB == cn)|base.B2i32(g == cn) != 0 {
		goto bU
	}
	ao = am
bV:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(g == 1) != 0 {
		goto bW
	}
	d = ao
bX:
	hH = m.G1
	if hH == 0 {
		goto bY
	}
	G = an
bZ:
	hJ = m.G1
	if G != 0 {
		goto b0
	}
	cp = 1
b1:
	if cp != 0 {
		goto b2
	}
	v = G
b3:
	hN = m.G1
	if hN == 0 {
		goto b4
	}
	a8 = F
b5:
	hP = m.G1
	if hP|a8 == 0 {
		goto b6
	}
	ap = a8
b7:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(g == 3) != 0 {
		goto b8
	}
	aq = v
b9:
	hT = m.G1
	if hT == 0 {
		goto ca
	}
	H = aq
	a9 = ap
cb:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(g == 4) != 0 {
		goto cc
	}
	I = a9
cd:
	hX = m.G1
	if hX == 0 {
		goto ce
	}
	ba = H
cf:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(g == 5) != 0 {
		goto cg
	}
	bb = ba
ch:
	h2 = m.G1
	if bb != 0 {
		goto ci
	}
	ct = 1
cj:
	if ct == 0 {
		ar = d
		goto f
	}
	cu = bb
	cv = I
ck:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(g == 6) != 0 {
		goto cl
	}
	cw = d
cm:
	ar = cw
f:
	h6 = m.G1
	if h6 == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ih = m.G1
	if ih == 1 {
		l = al
		n = u
		o = E
		p = e
		q = 6
		goto a
	}
	cy = cx
	goto ad
bQ:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 12
	hq = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(a6)))
	hs = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	am = hr
	an = ht
	F = hs
	goto bR
b:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = k
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = h
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = j
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 12
	cx = 0
	goto s
bS:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	g = hA
	goto bT
bU:
	a7 = 0
	m.StepsLeft = b - 1
	hC = Fn8712(m, am, 2865, a7, a7)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		h = am
		i = an
		j = F
		k = a7
		goto b
	}
	ao = hC
	goto bV
bW:
	m.StepsLeft = b - 1
	hF = Fn7586(m, ao)
	a = m.M
	b = m.StepsLeft
	co = 1
	hG = m.G1
	if hG == co {
		h = ao
		i = an
		j = F
		k = co
		goto b
	}
	d = hF
	goto bX
bY:
	m.StepsLeft = b - 1
	hI = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	G = hI
	goto bZ
b0:
	cp = hJ
	goto b1
b2:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(g == 2) != 0 {
		goto co
	}
	cq = G
cp:
	v = cq
	goto b3
co:
	m.StepsLeft = b - 1
	hL = Fn3617(m)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		h = d
		i = G
		j = F
		k = 2
		goto b
	}
	cq = hL
	goto cp
b4:
	hO = *(*int32)(unsafe.Add(a, uint32(v+12)))
	a8 = base.B2i32(hO != 1)
	goto b5
b6:
	m.StepsLeft = b - 1
	cr = Fn3565(m, v)
	a = m.M
	b = m.StepsLeft
	cs = base.B2i32(cr == 0)
	if cr == 0 {
		H = v
		a9 = cs
		goto cb
	}
	ap = cs
	goto b7
b8:
	m.StepsLeft = b - 1
	hR = Fn7542(m, d)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		h = d
		i = v
		j = ap
		k = 3
		goto b
	}
	aq = hR
	goto b9
ca:
	if aq == 0 {
		cu = aq
		cv = ap
		goto ck
	}
	ar = d
	goto f
cc:
	m.StepsLeft = b - 1
	hV = Fn3570(m, d)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		h = d
		i = H
		j = a9
		k = 4
		goto b
	}
	I = hV
	goto cd
ce:
	hY = base.B2i32(H == I)
	if H == I {
		ar = d
		goto f
	}
	ba = hY
	goto cf
cg:
	m.StepsLeft = b - 1
	h0 = Fn7542(m, d)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		h = d
		i = ba
		j = I
		k = 5
		goto b
	}
	bb = h0
	goto ch
ci:
	ct = h2
	goto cj
cl:
	m.StepsLeft = b - 1
	h4 = Fn7659(m, d)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		h = d
		i = cu
		j = cv
		k = 6
		goto b
	}
	cw = h4
	goto cm
cn:
	cx = ar
	goto s
af:
	m.G0 = s + 16
	m.StepsLeft = b
	return cz
}
func Fn579(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aX, aY, aZ, a0, a1, t, a2, a3, a4, a5, a6, a7, c, d, ax int32
	var x, q, e, a8, a9, ba, bb, bc, bd, be, g, bf, r, bg, Q, R int32
	var h, bh, ay, ab, bi, az, bj, bk, aA, y, S, bl, aB, ac, bm, aC int32
	var aD, T, bn, bo, aE, bp, f, bq, aF, z, U, br, aG, ad, bs, aH int32
	var aI, V, bt, bu, bv, s, bw, bx, aJ, aK, A, ae, B, by, W, af int32
	var ag, bz, bA, bB, ah, bC, aL, bD, ai, bE, aM, aN, C, D, aj, E int32
	var bF, X, ak, al, bG, bH, bI, aO, bJ, aP, bK, Y, Z, aQ, aR, am int32
	var an, ao, ap, aq, bL, F, G, H, I, J, bM, bN, bO, ar, as, at int32
	var au, av, bP, bQ, aa, bR, bS, bT, K, u, L, N, O, P, bU, bV int32
	var bW, aw, aS, aT, aU, aV, aW, bX, bY, bZ, i, j, k, l, n, o int32
	var p, b0, b1, b2, b3, b4, b5, v, b6, b7, b8 int32
	w = 0
	aX = m.G1
	if aX == 2 {
		goto i
	}
	c = l0
	d = l1
	ax = w
	x = w
	q = w
	e = w
j:
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	g = w
l:
	bf = m.G1
	if bf != 0 {
		goto m
	}
	r = base.B2i32(c == d)
n:
	bg = m.G1
	if bg == 0 {
		goto o
	}
	R = r
	h = x
p:
	bh = m.G1
	if R != 0 {
		goto q
	}
	ay = 1
r:
	ab = 0
	bi = m.G1
	if base.B2i32(bi == ab)|base.B2i32(g == ab) != 0 {
		goto s
	}
	az = ab
t:
	if az != 0 {
		goto u
	}
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
	T = R
x:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	f = q
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	V = T
B:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	s = V
D:
	bw = m.G1
	if bw == 0 {
		goto E
	}
	A = s
	ae = h
	B = e
F:
	by = m.G1
	if by == 0 {
		goto G
	}
	ag = ae
H:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
J:
	bB = m.G1
	if bB == 0 {
		goto K
	}
	ah = ag
L:
	bC = m.G1
	if bC == 0 {
		goto M
	}
	C = d
	D = A
	aj = ah
	E = B
N:
	bF = m.G1
	if bF == 0 {
		goto O
	}
	al = aj
P:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
R:
	bI = m.G1
	if bI == 0 {
		goto S
	}
	aO = al
T:
	bJ = m.G1
	if bJ == 0 {
		goto U
	}
	aQ = aO
	aR = f
V:
	am = C
	an = D
	ao = aQ
	ap = aR
	aq = E
f:
	bL = m.G1
	if bL == 0 {
		goto W
	}
	F = am
	G = an
	H = ao
	I = ap
	J = aq
d:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
Y:
	bO = m.G1
	if bO == 0 {
		goto Z
	}
	ar = F
	as = G
	at = H
	au = I
	av = J
aa:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
	aa = c
ac:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 6) != 0 {
		goto ad
	}
ae:
	bT = m.G1
	if bT == 0 {
		goto af
	}
	K = aa
	u = ar
	L = as
	N = at
	O = au
	P = av
e:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
ah:
	bW = m.G1
	if bW == 0 {
		goto ai
	}
	aw = K
	aS = u
	aT = L
	aU = N
	aV = O
	aW = P
aj:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 8) != 0 {
		goto ak
	}
al:
	bZ = m.G1
	if bZ == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 24
	a1 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = a2
	d = a7
	ax = a3
	x = a4
	q = a5
	e = a6
	goto j
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = p
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
	m.StepsLeft = b
	return 0
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	g = be
	goto l
m:
	r = ax
	goto n
o:
	if r != 0 {
		am = d
		an = r
		ao = x
		ap = q
		aq = e
		goto f
	}
	if c == 0 {
		F = d
		G = r
		H = x
		I = q
		J = e
		goto d
	}
	if c&3 != 0 {
		F = d
		G = r
		H = x
		I = q
		J = e
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&2048 != 0 {
		F = d
		G = r
		H = Q
		I = q
		J = e
		goto d
	}
	R = base.B2i32(Q&16415 != 16389)
	h = Q
	goto p
q:
	ay = bh
	goto r
s:
	az = ay
	goto t
u:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		i = c
		j = d
		k = R
		l = h
		n = q
		o = e
		p = 0
		goto a
	}
	goto v
w:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	y = c + 4
b:
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if S == 0 {
		goto an
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if bl&8220 != 0 {
		goto ao
	}
	aC = S
ap:
	aD = aC
aq:
	T = aD
	goto x
g:
	switch c {
	case 0:
		y = 18725124
		goto b
	default:
	case 2:
		goto ar
	case 6:
		goto as
	}
	if c&1 != 0 {
		goto at
	}
	aA = 18726620
au:
	y = aA
	goto b
as:
	y = 18725120
	goto b
ar:
	y = 18725116
	goto b
at:
	aA = 18725052
	goto au
an:
	aD = 0
	goto aq
ao:
	aB = S
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if bm&8220 != 0 {
		aB = ac
		goto av
	}
	aC = ac
	goto ap
y:
	m.StepsLeft = b - 1
	bo = Fn586(m, T)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bp = m.G1
	if bp == aE {
		i = c
		j = d
		k = T
		l = h
		n = q
		o = e
		p = aE
		goto a
	}
	f = bo
	goto z
A:
	if d == 0 {
		goto h
	}
	if d&3 != 0 {
		goto h
	}
	z = d + 4
c:
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if U == 0 {
		goto aw
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if br&8220 != 0 {
		goto ax
	}
	aH = U
ay:
	aI = aH
az:
	V = aI
	goto B
h:
	switch d {
	case 0:
		z = 18725124
		goto c
	default:
	case 2:
		goto aA
	case 6:
		goto aB
	}
	if d&1 != 0 {
		goto aC
	}
	aF = 18726620
aD:
	z = aF
	goto c
aB:
	z = 18725120
	goto c
aA:
	z = 18725116
	goto c
aC:
	aF = 18725052
	goto aD
aw:
	aI = 0
	goto az
ax:
	aG = U
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if bs&8220 != 0 {
		aG = ad
		goto aE
	}
	aH = ad
	goto ay
C:
	m.StepsLeft = b - 1
	bu = Fn586(m, V)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		i = c
		j = d
		k = V
		l = h
		n = f
		o = e
		p = 2
		goto a
	}
	s = bu
	goto D
E:
	if s != f {
		ar = d
		as = s
		at = h
		au = f
		av = e
		goto aa
	}
	if d == 0 {
		K = c
		u = d
		L = s
		N = h
		O = f
		P = e
		goto e
	}
	if d&3 != 0 {
		K = c
		u = d
		L = s
		N = h
		O = f
		P = e
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx&31 != 12 {
		K = c
		u = d
		L = s
		N = h
		O = f
		P = e
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = aJ & -2
	A = aK
	ae = aK
	B = aJ
	goto F
G:
	W = ae
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 17213280 {
		ah = W
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(W)+52))
	if af != 0 {
		W = af
		goto aF
	}
	ag = af
	goto H
I:
	m.StepsLeft = b - 1
	Fn4019(m, A, 17213280)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		i = c
		j = d
		k = A
		l = ag
		n = f
		o = B
		p = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aL = d + 20
	if B&1 == 0 {
		goto aG
	}
	ai = aL
aH:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&31 != 12 {
		aw = c
		aS = ai
		aT = A
		aU = ah
		aV = f
		aW = B
		goto aj
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = aM & -2
	C = ai
	D = aN
	aj = aN
	E = aM
	goto N
aG:
	bD = *(*int32)(unsafe.Add(a, uint32(aL)))
	ai = bD
	goto aH
O:
	X = aj
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 17213280 {
		aO = X
		goto T
	}
	ak = *(*int32)(unsafe.Add(a, uint32(X)+52))
	if ak != 0 {
		X = ak
		goto aI
	}
	al = ak
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4019(m, D, 17213280)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		i = c
		j = C
		k = D
		l = al
		n = f
		o = E
		p = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aP = c + 20
	if E&1 == 0 {
		goto aJ
	}
	Y = aP
aK:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Z == 0 {
		am = C
		an = D
		ao = Y
		ap = Z
		aq = E
		goto f
	}
	base.MemoryCopy(m, Y, C, Z)
	aQ = Y
	aR = Z
	goto V
aJ:
	bK = *(*int32)(unsafe.Add(a, uint32(aP)))
	Y = bK
	goto aK
W:
	m.StepsLeft = b
	return c
X:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		i = c
		j = F
		k = G
		l = H
		n = I
		o = J
		p = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bQ = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = bQ
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3993(m, aa, 16807020, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		i = aa
		j = ar
		k = as
		l = at
		n = au
		o = av
		p = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn4020(m, u, 16787299)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		i = K
		j = u
		k = L
		l = N
		n = O
		o = P
		p = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	Fn4020(m, aw, 16787299)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		i = aw
		j = aS
		k = aT
		l = aU
		n = aV
		o = aW
		p = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn905(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aZ, a0, a1, a2, a3, l, a4, a5, a6, a7, a8, a9, b, y, an int32
	var z, g, h, ba, bb, bc, bd, be, bf, bg, p, bh, bi, q, bj, V int32
	var bk, W, bl, ao, bm, A, bn, bo, bp, B, C, r, bq, ap, br, bs int32
	var e, bt, bu, bv, aq, ar, D, X, as, Y, E, Z, at, aa, au, av int32
	var aw, ab, ax, ay, ac, ad, i, n, bw, F, ae, bx, by, az, bz, j int32
	var bA, aA, bB, G, H, bC, aB, af, bD, ag, aC, aD, aE, bE, I, ah int32
	var ai, bF, bG, bH, f, s, t, u, v, w, bI, bJ, bK, bL, J, aF int32
	var aG, aH, aI, aJ, bM, bN, aK, aL, d, aM, x, aN, aO, aP, bO, bP int32
	var bQ, aj, K, bR, bS, bT, aQ, bU, aR, aS, L, bV, aT, aU, bW, N int32
	var O, P, Q, R, S, T, bX, bY, bZ, b0, b1, b2, o, b3, b4, b5 int32
	var ak, aV, b6, U, b7, b8, b9, al, aW, aX, ca, aY, am int64
	k = 0
	aZ = m.G1
	if aZ == 2 {
		goto d
	}
	b = l0
	y = k
	an = k
	z = k
	g = k
	h = k
e:
	ba = m.G1
	if ba == 2 {
		goto f
	}
	p = k
g:
	bh = m.G1
	if bh == 0 {
		goto h
	}
	q = an
i:
	bj = m.G1
	if bj == 0 {
		goto j
	}
	B = y
	C = q
	r = z
k:
	bq = m.G1
	ap = 0
	if base.B2i32(bq == ap)|base.B2i32(p == ap) != 0 {
		goto l
	}
	e = C
m:
	bt = m.G1
	if bt == 0 {
		goto n
	}
	ac = B
	ad = r
	i = g
	n = h
o:
	bw = m.G1
	if bw == 0 {
		goto p
	}
	F = ac
	ae = ad
q:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
	j = F
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
u:
	G = j
	H = ae
v:
	bC = m.G1
	if bC == 0 {
		goto w
	}
	I = b
	ah = G
	ai = H
x:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(p == 2) != 0 {
		goto y
	}
z:
	bH = m.G1
	if bH == 0 {
		goto A
	}
	f = I
	s = ah
	t = e
	u = ai
	v = i
	w = n
a:
	bI = m.G1
	if bI == 0 {
		goto B
	}
	J = f
	aF = s
	aG = t
	aH = u
	aI = v
	aJ = w
C:
	bM = m.G1
	if bM == 0 {
		goto D
	}
	aL = aF
E:
	d = J
	aM = aL
	x = aG
	aN = aH
	aO = aI
	aP = aJ
F:
	bO = m.G1
	if bO == 0 {
		goto G
	}
	aj = aM
	K = aN
H:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(p == 3) != 0 {
		goto I
	}
J:
	bT = m.G1
	if bT != 0 {
		goto K
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if aQ <= 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 0
	aR = aQ
M:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = aR + 1
	L = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = L
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bV + L
	aT = aS
N:
	aU = aT
O:
	bW = m.G1
	if bW == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = a4
	y = a9
	an = a5
	z = a6
	g = a7
	h = a8
	goto e
b:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = T
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = S
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 24
	m.StepsLeft = c
	return 0
f:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	p = bg
	goto g
h:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	q = bi
	goto i
j:
	switch q {
	case 0:
	case 1:
		f = b
		s = y
		t = q
		u = z
		v = g
		w = h
		goto a
	default:
		d = b
		aM = y
		x = q
		aN = z
		aO = g
		aP = h
		goto F
	}
	V = -1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if bk&64 != 0 {
		aU = V
		goto O
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(bl) < uint32(W) {
		goto Q
	}
R:
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = base.B2i32(A == 0)
	if A == 0 {
		f = b
		s = bn
		t = A
		u = V
		v = g
		w = h
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	B = bp
	C = A
	r = bo
	goto k
Q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(W-1))))
	bm = base.B2i32(ao != 10)
	if ao != 10 {
		f = b
		s = bm
		t = W
		u = V
		v = g
		w = h
		goto a
	}
	goto R
l:
	m.StepsLeft = c - 1
	br = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, b, C, B)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		N = b
		O = B
		P = C
		Q = r
		R = g
		S = h
		T = 0
		goto b
	}
	e = br
	goto m
n:
	bu = base.B2i32(e == 0)
	if e == 0 {
		f = b
		s = bu
		t = e
		u = r
		v = g
		w = h
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv + 1
	aq = b + 248
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = 0
	ak = *(*int64)(unsafe.Add(a, uint32(aq)))
	if D == X {
		am = ak
		goto c
	}
	as = D & 3
	if 4 <= uint32(D) {
		goto S
	}
	aW = ak
	at = X
T:
	aa = ar + at
	aX = aW
	au = as
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aY = (aX ^ ca) * 1099511628211
	av = 1
	aw = au - av
	if aw != 0 {
		aa = aa + av
		aX = aY
		au = aw
		goto U
	}
	am = aY
c:
	*(*int64)(unsafe.Add(a, uint32(aq))) = am
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = ab
	ad = ax
	i = ay
	n = base.B2i32(ax < ay)
	goto o
S:
	aV = ak
	Y = X
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = ar + Y
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(E))))
	U = 1099511628211
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	al = ((((aV^b6)*U^b7)*U^b8)*U ^ b9) * U
	Z = Y + 4
	if D&-4 != Z {
		aV = al
		Y = Z
		goto V
	}
	if as == 0 {
		am = al
		goto c
	}
	aW = al
	at = Z
	goto T
p:
	if n != 0 {
		G = ac
		H = ad
		goto v
	}
	F = i<<3 + 12
	ae = 0
	goto q
r:
	m.StepsLeft = c - 1
	by = Fn4592(m, F)
	a = m.M
	c = m.StepsLeft
	az = 1
	bz = m.G1
	if bz == az {
		N = b
		O = F
		P = e
		Q = ae
		R = i
		S = n
		T = az
		goto b
	}
	j = by
	goto s
t:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	bB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bB))) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i << 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	goto u
w:
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = H + aB
	*(*int32)(unsafe.Add(a, uint32(H<<2+G+12))) = e
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = base.B2i32(bD != aB)
	if ag == 0 {
		goto W
	}
	aE = af
X:
	bE = *(*int32)(unsafe.Add(a, _consts[8]))
	I = bE
	ah = aE
	ai = ag
	goto x
W:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(af+71))))
	aD = base.B2i32(aC&1 == 0)
	if aC&1 == 0 {
		J = b
		aF = aD
		aG = e
		aH = ag
		aI = i
		aJ = n
		goto C
	}
	aE = aD
	goto X
y:
	m.StepsLeft = c - 1
	Fn3993(m, I, 16862129, 0)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		N = I
		O = ah
		P = e
		Q = ai
		R = i
		S = n
		T = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bJ
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+240)))
	bL = bK | 64
	*(*uint16)(unsafe.Add(a, uint32(f)+240)) = uint16(bL)
	m.StepsLeft = c
	return -1
D:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(J)+240)))
	aK = bN & 57343
	*(*uint16)(unsafe.Add(a, uint32(J)+240)) = uint16(aK)
	aL = aK
	goto E
G:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aj = bQ
	K = bP
	goto H
I:
	m.StepsLeft = c - 1
	Fn911(m, d, aj, K, 8001)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		N = d
		O = aj
		P = x
		Q = K
		R = aO
		S = aP
		T = 3
		goto b
	}
	goto J
K:
	aT = K
	goto N
L:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+144))
	aR = bU
	goto M
P:
	m.StepsLeft = c
	return aU
}
func Fn1088(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, b9, ca, cb, cc, cd, k, ce, cf, cg, ch, ci, cj, l, n, aJ int32
	var an, B, aK, ck, cl, cm, cn, co, cp, cq, j, cr, aL, ao, N, C int32
	var cs, aM, O, ct, cu, cv, cw, cx, P, cy, cz, cA, cB, h, o, D int32
	var aN, cC, cD, cE, cF, cG, cH, cI, ap, cJ, p, cK, cL, aO, aP, aQ int32
	var Q, R, cM, aq, aR, cN, aS, cO, cP, cQ, aT, cR, aU, S, T, cS int32
	var cT, ar, cU, aV, cV, cW, aW, aX, aY, aZ, cX, cY, cZ, c0, c1, c2 int32
	var U, c3, c4, c5, a0, c6, d, c7, V, c8, c9, da, db, dc, W, dd int32
	var de, df, dg, i, q, E, a1, dh, di, dj, dk, dl, dm, dn, as, do int32
	var r, dp, dq, a2, a3, a4, X, Y, dr, at, a5, ds, a6, dt, du, dv int32
	var a7, dw, a8, Z, aa, dx, dy, au, dz, a9, dA, dB, ba, bb, bc, bd int32
	var dC, dD, dE, dF, dG, dH, ab, dI, dJ, dK, be, bf, dL, e, dM, ac int32
	var dN, dO, av, F, ad, dP, aw, ax, dQ, dR, ay, dS, az, G, s, dT int32
	var dU, dV, dW, dX, bg, ae, H, dY, dZ, d0, d1, d2, d3, aA, d4, d5 int32
	var d6, f, bh, c, d7, d8, d9, ea, eb, ec, ed, bi, ee, bj, ef, eg int32
	var I, bk, bl, bm, bn, bo, bp, bq, t, br, bs, bt, eh, bu, bv, ei int32
	var af, ej, ek, aB, bw, ag, el, em, en, ah, bx, eo, by, ep, bz, aC int32
	var eq, er, es, et, eu, bA, ev, ew, bB, bC, ex, ey, ez, eA, eB, eC int32
	var eD, bD, eE, eF, bE, eG, aD, ai, eH, bF, aE, aF, bG, eI, J, eJ int32
	var eK, aj, eL, bH, aG, eM, bI, K, bJ, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, bK, eV, eW, eX, eY, eZ, bL, e0, e1, L, bM, bN, bO, bP, bQ int32
	var bR, bS, u, bT, bU, bV, e2, bW, bX, e3, ak, e4, e5, aH, bY, al int32
	var e6, e7, e8, bZ, b0, b1, e9, fa, fb, fc, fd, fe, ff, aI, fg, fh int32
	var fi, b2, fj, am, fk, b3, b4, b5, fl, b6, b7, b8, fm, fn, fo, v int32
	var w, x, y, z, fp, fq, fr, fs, ft, fu, A, fv, fw, fx int32
	var fy int64
	g = 0
	b9 = m.G1
	if b9 == 2 {
		goto r
	}
	l = l0
	n = l1
	aJ = g
	an = g
	B = g
	aK = g
s:
	ck = m.G1
	if ck == 2 {
		goto t
	}
	j = g
u:
	cr = m.G1
	if cr == 0 {
		goto v
	}
	N = aJ
	C = aK
w:
	cs = m.G1
	aM = 0
	if base.B2i32(cs == aM)|base.B2i32(j == aM) != 0 {
		goto x
	}
	d = an
y:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
	e = n
A:
	dM = m.G1
	if dM != 0 {
		goto B
	}
	ac = base.B2i32(e == d)
C:
	dN = m.G1
	if dN == 0 {
		goto D
	}
	F = ac
	ad = B
E:
	dP = m.G1
	if dP == 0 {
		goto F
	}
	ax = ad
G:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(j == 2) != 0 {
		goto H
	}
I:
	ay = ax
f:
	dS = m.G1
	if dS == 0 {
		goto J
	}
	G = F
	s = ay
K:
	dT = m.G1
	if dT == 0 {
		goto L
	}
M:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(j == 3) != 0 {
		goto N
	}
c:
	dW = m.G1
	if dW == 0 {
		goto O
	}
	ae = e
	H = G
P:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(j == 4) != 0 {
		goto Q
	}
	am = ae
R:
	fk = m.G1
	if fk == 0 {
		goto S
	}
T:
	b3 = am
	b4 = H
	b5 = s
U:
	fl = m.G1
	if fl == 0 {
		goto V
	}
	b6 = b3
	b7 = b4
	b8 = b5
W:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(j == 5) != 0 {
		goto X
	}
Y:
	fo = m.G1
	if fo == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 24
	cd = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	cf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = ce
	n = cj
	aJ = cf
	an = cg
	B = ch
	aK = ci
	goto s
a:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = z
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = C
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 24
	m.StepsLeft = b
	return 0
t:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	j = cq
	goto u
v:
	aL = m.G0
	ao = aL - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = n
	N = aL
	C = ao
	goto w
x:
	O = 0
	ct = m.G1
	if ct == 2 {
		goto aa
	}
	h = l
	o = 17317340
	D = O
	aN = O
ab:
	cC = m.G1
	if cC == 2 {
		goto ac
	}
	ap = O
ad:
	cJ = m.G1
	if cJ != 0 {
		goto ae
	}
	p = base.B2i32(h == 0)
af:
	cK = m.G1
	if cK == 0 {
		goto ag
	}
	aQ = O
	Q = D
	R = p
ah:
	cM = m.G1
	if cM == 0 {
		goto ai
	}
aj:
	cN = m.G1
	aS = 0
	if base.B2i32(cN == aS)|base.B2i32(ap == aS) != 0 {
		goto ak
	}
al:
	cP = m.G1
	if cP == 0 {
		goto am
	}
an:
	cQ = m.G1
	if cQ == 0 {
		goto ao
	}
	S = Q
	T = R
d:
	cS = m.G1
	if cS == 0 {
		goto ap
	}
	ar = o
aq:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(ap == 1) != 0 {
		goto ar
	}
as:
	cW = m.G1
	if cW == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c6 = m.G1
	if c6 == 1 {
		v = n
		w = N
		x = an
		y = B
		z = 0
		goto a
	}
	d = a0
	goto y
aa:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 16
	cx = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(P)))
	cz = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	h = cy
	o = cz
	D = cB
	aN = cA
	goto ab
h:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aZ
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(U))) = h
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aX
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	a0 = 0
	goto g
ac:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	ap = cI
	goto ad
ae:
	p = aN
	goto af
ag:
	if p != 0 {
		S = D
		T = p
		goto d
	}
	if h&3 != 0 {
		S = D
		T = p
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if cL&31 != 12 {
		S = D
		T = p
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aP = aO & -2
	aQ = aP
	Q = aO
	R = aP
	goto ah
ai:
	aq = aQ
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == aq {
		goto an
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aq+52)))
	if aR != 0 {
		aq = aR
		goto au
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4019(m, R, o)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		aW = o
		aX = Q
		aY = R
		aZ = 0
		goto h
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aT = h + 20
	if Q&1 != 0 {
		goto av
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cR
aw:
	a0 = aU
	goto g
av:
	aU = aT
	goto aw
ap:
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = cT
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4020(m, h, ar)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cV = m.G1
	if cV == aV {
		aW = ar
		aX = S
		aY = T
		aZ = aV
		goto h
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	V = 0
	c8 = m.G1
	if c8 == 2 {
		goto ax
	}
	i = n
	q = 17317340
	E = V
	a1 = V
ay:
	dh = m.G1
	if dh == 2 {
		goto az
	}
	as = V
aA:
	do = m.G1
	if do != 0 {
		goto aB
	}
	r = base.B2i32(i == 0)
aC:
	dp = m.G1
	if dp == 0 {
		goto aD
	}
	a4 = V
	X = E
	Y = r
aE:
	dr = m.G1
	if dr == 0 {
		goto aF
	}
aG:
	ds = m.G1
	a6 = 0
	if base.B2i32(ds == a6)|base.B2i32(as == a6) != 0 {
		goto aH
	}
aI:
	du = m.G1
	if du == 0 {
		goto aJ
	}
aK:
	dv = m.G1
	if dv == 0 {
		goto aL
	}
	Z = X
	aa = Y
e:
	dx = m.G1
	if dx == 0 {
		goto aM
	}
	au = q
aN:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(as == 1) != 0 {
		goto aO
	}
aP:
	dB = m.G1
	if dB == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bf = 1
	dL = m.G1
	if dL == bf {
		v = n
		w = N
		x = d
		y = B
		z = bf
		goto a
	}
	e = be
	goto A
ax:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 16
	dc = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(W)))
	de = *(*int32)(unsafe.Add(a, uint32(W)+4))
	df = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(W)+12))
	i = dd
	q = de
	E = dg
	a1 = df
	goto ay
j:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bd
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = i
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bb
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 16
	be = 0
	goto i
az:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	as = dn
	goto aA
aB:
	r = a1
	goto aC
aD:
	if r != 0 {
		Z = E
		aa = r
		goto e
	}
	if i&3 != 0 {
		Z = E
		aa = r
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(i)))
	if dq&31 != 12 {
		Z = E
		aa = r
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	a3 = a2 & -2
	a4 = a3
	X = a2
	Y = a3
	goto aE
aF:
	at = a4
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == at {
		goto aK
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if a5 != 0 {
		at = a5
		goto aR
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4019(m, Y, q)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		ba = q
		bb = X
		bc = Y
		bd = 0
		goto j
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	a7 = i + 20
	if X&1 != 0 {
		goto aS
	}
	dw = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = dw
aT:
	be = a8
	goto i
aS:
	a8 = a7
	goto aT
aM:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	au = dy
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4020(m, i, au)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dA = m.G1
	if dA == a9 {
		ba = au
		bb = Z
		bc = aa
		bd = a9
		goto j
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ac = N
	goto C
D:
	if ac != 0 {
		b3 = e
		b4 = ac
		b5 = B
		goto U
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dO
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = av
	F = av
	ad = base.B2i32(av == 0)
	goto E
F:
	if ad != 0 {
		ay = ad
		goto f
	}
	aw = F & 3
	if aw != 0 {
		ay = aw
		goto f
	}
	ax = aw
	goto G
H:
	m.StepsLeft = b - 1
	Fn4467(m, l, F)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		v = e
		w = F
		x = d
		y = ax
		z = 2
		goto a
	}
	goto I
J:
	fy = *(*int64)(unsafe.Add(a, uint32(e)+8))
	az = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fy
	G = az
	s = base.B2i32(az == 0)
	goto K
L:
	if s != 0 {
		goto c
	}
	if G&3 != 0 {
		goto c
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn4467(m, l, G)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		v = e
		w = G
		x = d
		y = s
		z = 3
		goto a
	}
	goto c
O:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(dX)
	bg = 16
	ae = e + bg
	H = d + bg
	goto P
Q:
	dZ = m.G1
	if dZ == 2 {
		goto aU
	}
	f = ae
	bh = g
	c = H
aV:
	d7 = m.G1
	if d7 == 2 {
		goto aW
	}
	bi = g
aX:
	ee = m.G1
	if ee == 0 {
		goto aY
	}
	ah = bh
	bx = g
aZ:
	eo = m.G1
	if bx != 0 {
		goto a0
	}
	by = 1
a1:
	if by != 0 {
		goto a2
	}
	b1 = ah
a3:
	e9 = m.G1
	if e9 == 0 {
		b2 = b1
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fj = m.G1
	if fj == 1 {
		v = ae
		w = H
		x = d
		y = s
		z = 4
		goto a
	}
	am = b2
	goto R
aU:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 12
	d3 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	f = d5
	bh = d6
	c = d4
	goto aV
a4:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = c
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = ah
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 12
	b2 = 0
	goto k
aW:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bi = ed
	goto aX
aY:
	if c == f {
		goto l
	}
	bj = f + 4
	ef = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.StepsLeft = b - 1
	eg = Fn7132(m, c, ef)
	a = m.M
	b = m.StepsLeft
	if eg != 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(bj)))
	if I <= 0 {
		goto m
	}
	bk = 12
	bl = *(*int32)(unsafe.Add(a, uint32(c+bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(f+bk)))
	bn = 8
	bo = *(*int32)(unsafe.Add(a, uint32(c+bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(f+bn)))
	bq = 0
	if I != 1 {
		goto a5
	}
	bw = bq
a6:
	ag = bw << 2
	el = *(*int32)(unsafe.Add(a, uint32(ag+bp)))
	*(*int32)(unsafe.Add(a, uint32(bo+ag))) = el
	em = *(*int32)(unsafe.Add(a, uint32(ag+bm)))
	*(*int32)(unsafe.Add(a, uint32(ag+bl))) = em
m:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = I
l:
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = 0
	bx = en
	goto aZ
a5:
	t = 0
	br = bq
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = t + bo
	bt = t + bp
	eh = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = eh
	bu = t + bl
	bv = t + bm
	ei = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = ei
	af = 4
	ej = *(*int32)(unsafe.Add(a, uint32(bt+af)))
	*(*int32)(unsafe.Add(a, uint32(bs+af))) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(bv+af)))
	*(*int32)(unsafe.Add(a, uint32(bu+af))) = ek
	aB = br + 2
	if I&2147483646 != aB {
		t = t + 8
		br = aB
		goto a7
	}
	if I&1 == 0 {
		goto m
	}
	bw = aB
	goto a6
a0:
	by = eo
	goto a1
a2:
	ep = m.G1
	bz = 0
	if base.B2i32(ep == bz)|base.B2i32(bi == bz) != 0 {
		goto a8
	}
a9:
	eZ = m.G1
	if eZ != 0 {
		goto ba
	}
	if c == f {
		goto n
	}
	bL = f + 4
	e0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	m.StepsLeft = b - 1
	e1 = Fn7132(m, c, e0)
	a = m.M
	b = m.StepsLeft
	if e1 != 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(bL)))
	if L <= 0 {
		goto o
	}
	bM = 12
	bN = *(*int32)(unsafe.Add(a, uint32(c+bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(f+bM)))
	bP = 8
	bQ = *(*int32)(unsafe.Add(a, uint32(c+bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(f+bP)))
	bS = 0
	if L != 1 {
		goto bb
	}
	bY = bS
bc:
	al = bY << 2
	e6 = *(*int32)(unsafe.Add(a, uint32(al+bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ+al))) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(al+bO)))
	*(*int32)(unsafe.Add(a, uint32(al+bN))) = e7
o:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = L
n:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if e8 != 0 {
		goto bd
	}
	bZ = -5
be:
	b0 = bZ
bf:
	b1 = b0
	goto a3
a8:
	aC = 0
	eq = m.G1
	if eq == 2 {
		goto bg
	}
	bB = aC
	bC = aC
bh:
	ex = m.G1
	if ex == 2 {
		goto bi
	}
	bD = aC
bj:
	eE = m.G1
	if eE == 0 {
		goto bk
	}
	aD = bB
	ai = bC
bl:
	eH = m.G1
	if eH == 0 {
		goto bm
	}
	aG = aD
bn:
	eM = m.G1
	bI = 0
	if base.B2i32(eM == bI)|base.B2i32(bD == bI) != 0 {
		goto bo
	}
p:
	eO = m.G1
	if eO == 0 {
		goto bp
	}
q:
	eY = m.G1
	if eY == 1 {
		goto a4
	}
	goto a9
bg:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 8
	eu = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(bA)))
	ew = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	bB = ev
	bC = ew
	goto bh
bq:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bJ
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aG
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ai
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 8
	goto q
bi:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	bD = eD
	goto bj
bk:
	eF = m.G0
	bE = eF - 16
	m.G0 = bE
	eG = *(*int32)(unsafe.Add(a, _consts[7]))
	aD = base.B2i32(eG == 0)
	ai = bE
	goto bl
bm:
	if aD != 0 {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, _consts[10]))
	if bF == 0 {
		goto br
	}
	J = bF
bs:
	if J == 0 {
		aj = J
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[11]))
	if eJ != 0 {
		aj = J
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(J+328)))
	bH = eK
bt:
	aG = bH
	goto bn
b:
	m.StepsLeft = b - 1
	eL = Fn4448(m, aj)
	a = m.M
	b = m.StepsLeft
	bH = eL
	goto bt
br:
	aE = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aE
	aF = 0
	if aE == aF {
		aj = aF
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	if bG == 0 {
		aj = aF
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bG+12)))
	J = eI
	goto bs
bo:
	K = 1
	bJ = 0
	m.StepsLeft = b - 1
	Fn4577(m, aG, K, K, K, bJ, K)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == K {
		goto bq
	}
	goto p
bp:
	m.G0 = ai + 16
	goto q
ba:
	b0 = ah
	goto bf
bb:
	u = 0
	bT = bS
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = u + bQ
	bV = u + bR
	e2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = e2
	bW = u + bN
	bX = u + bO
	e3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = e3
	ak = 4
	e4 = *(*int32)(unsafe.Add(a, uint32(bV+ak)))
	*(*int32)(unsafe.Add(a, uint32(bU+ak))) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(bX+ak)))
	*(*int32)(unsafe.Add(a, uint32(bW+ak))) = e5
	aH = bT + 2
	if L&2147483646 != aH {
		u = u + 8
		bT = aH
		goto bu
	}
	if L&1 == 0 {
		goto o
	}
	bY = aH
	goto bc
bd:
	bZ = 0
	goto be
S:
	if am != 0 {
		b6 = am
		b7 = H
		b8 = s
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = C + 12
	goto T
V:
	m.G0 = C + 16
	m.StepsLeft = b
	return l
X:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		v = b6
		w = b7
		x = d
		y = b8
		z = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1107(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b7, b8, b9, ca, cb, j, cc, cd, ce, cf, cg, ch, D, aj, ak int32
	var E, aP, F, ci, e, cj, ck, cl, cm, cn, co, cp, h, cq, aQ, G int32
	var cr, cs, ct, cu, cv, H, cw, cx, cy, cz, f, k, w, aR, cA, cB int32
	var cC, cD, cE, cF, cG, al, cH, l, cI, cJ, aS, aT, aU, I, J, cK int32
	var am, aV, cL, aW, cM, cN, cO, aX, cP, aY, K, L, cQ, cR, an, cS int32
	var aZ, cT, cU, a0, a1, a2, a3, cV, cW, cX, cY, cZ, c0, N, c1, c2 int32
	var c3, a4, c4, b, c5, a5, d, O, c6, c7, a6, a7, P, Q, n, c8 int32
	var a8, c9, da, ao, x, y, db, a9, dc, dd, de, df, dg, ba, dh, di int32
	var R, bb, dj, ap, dk, dl, dm, dn, do, dp, dq, dr, bc, ds, dt, aq int32
	var du, bd, dv, dw, ar, dx, dy, dz, dA, dB, dC, be, dD, dE, dF, bf int32
	var bg, dG, S, dH, dI, dJ, T, dK, as, dL, dM, dN, bh, bi, at, au int32
	var U, bj, bk, bl, V, bm, W, g, X, av, bn, bo, aw, bp, bq, ax int32
	var ay, br, bs, bt, bu, bv, bw, bx, by, bz, bA, dO, bB, bC, bD, dP int32
	var bE, bF, dQ, dR, bG, dS, bH, dT, dU, bI, dV, dW, dX, dY, bJ, dZ int32
	var d0, bK, d1, d2, d3, d4, bL, bM, d5, d6, z, Y, Z, A, az, bN int32
	var d7, d8, aA, B, aa, C, aB, ab, d9, aC, ea, eb, ec, ed, ee, ac int32
	var ef, eg, eh, ei, ad, aD, bO, bP, ej, ek, el, em, en, eo, ep, bQ int32
	var eq, er, es, aE, aF, et, bR, eu, ev, bS, ew, ex, ey, ez, eA, eB int32
	var eC, ae, eD, eE, eF, bT, eG, af, eH, eI, ag, eJ, eK, eL, eM, eN int32
	var eO, bU, eP, eQ, aG, ah, eR, eS, eT, eU, eV, eW, eX, aH, eY, bV int32
	var eZ, e0, aI, e1, e2, bW, e3, bX, bY, e4, e5, e6, e7, e8, e9, bZ int32
	var fa, fb, fc, fd, aJ, aK, aL, aM, ai, aN, fe, b0, b1, b2, b3, b4 int32
	var b5, ff, fg, aO, fh, fi, fj, o, p, q, r, s, t, u, fk, fl int32
	var fm, fn, fo, fp, v, fq, fr, fs int32
	var b6 int64
	_ = e2
	i = 0
	b7 = m.G1
	if b7 == 2 {
		goto n
	}
	D = l0
	aj = i
	ak = i
	E = i
	aP = i
	F = i
o:
	ci = m.G1
	if ci != 0 {
		goto p
	}
	e = 2
q:
	cj = m.G1
	if cj == 2 {
		goto r
	}
	h = i
s:
	cq = m.G1
	aQ = 0
	if base.B2i32(cq == aQ)|base.B2i32(h == aQ) != 0 {
		goto t
	}
	b = D
u:
	c5 = m.G1
	if c5 == 0 {
		goto v
	}
	d = aj
	O = ak
w:
	c6 = m.G1
	if c6 == 0 {
		goto x
	}
	P = O
	Q = E
	n = F
y:
	c8 = m.G1
	if c8 == 0 {
		goto z
	}
	x = P
	y = Q
A:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	S = d
C:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	T = S
E:
	dK = m.G1
	if dK == 0 {
		goto F
	}
	B = T
	aa = x
	C = y
	aB = e
	ab = n
G:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	af = aB
I:
	eH = m.G1
	if eH == 0 {
		goto J
	}
	ag = b
K:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(h == 4) != 0 {
		goto L
	}
M:
	aJ = ag
	aK = B
	aL = aa
	aM = C
	ai = af
	aN = ab
d:
	fe = m.G1
	if fe == 0 {
		goto N
	}
	b0 = aJ
	b1 = aK
	b2 = aL
	b3 = aM
	b4 = ai
	b5 = aN
O:
	ff = m.G1
	if ff == 0 {
		goto P
	}
	aO = b0
Q:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(h == 5) != 0 {
		goto R
	}
S:
	fj = m.G1
	if fj == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 24
	cb = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = cc
	aj = ch
	ak = cd
	E = ce
	aP = cf
	F = cg
	goto o
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = u
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = t
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 24
	m.StepsLeft = c
	return 0
p:
	e = aP
	goto q
r:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	h = cp
	goto s
t:
	G = 0
	cr = m.G1
	if cr == 2 {
		goto U
	}
	f = D
	k = 17317340
	w = G
	aR = G
V:
	cA = m.G1
	if cA == 2 {
		goto W
	}
	al = G
X:
	cH = m.G1
	if cH != 0 {
		goto Y
	}
	l = base.B2i32(f == 0)
Z:
	cI = m.G1
	if cI == 0 {
		goto aa
	}
	aU = G
	I = w
	J = l
ab:
	cK = m.G1
	if cK == 0 {
		goto ac
	}
ad:
	cL = m.G1
	aW = 0
	if base.B2i32(cL == aW)|base.B2i32(al == aW) != 0 {
		goto ae
	}
af:
	cN = m.G1
	if cN == 0 {
		goto ag
	}
ah:
	cO = m.G1
	if cO == 0 {
		goto ai
	}
	K = I
	L = J
c:
	cQ = m.G1
	if cQ == 0 {
		goto aj
	}
	an = k
ak:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(al == 1) != 0 {
		goto al
	}
am:
	cU = m.G1
	if cU == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c4 = m.G1
	if c4 == 1 {
		o = D
		p = aj
		q = ak
		r = E
		s = e
		t = F
		u = 0
		goto a
	}
	b = a4
	goto u
U:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(H)))
	cx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(H)+12))
	f = cw
	k = cx
	w = cz
	aR = cy
	goto V
f:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = a3
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a1
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	a4 = 0
	goto e
W:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	al = cG
	goto X
Y:
	l = aR
	goto Z
aa:
	if l != 0 {
		K = w
		L = l
		goto c
	}
	if f&3 != 0 {
		K = w
		L = l
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if cJ&31 != 12 {
		K = w
		L = l
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aT = aS & -2
	aU = aT
	I = aS
	J = aT
	goto ab
ac:
	am = aU
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if k == am {
		goto ah
	}
	aV = *(*int32)(unsafe.Add(a, uint32(am+52)))
	if aV != 0 {
		am = aV
		goto ao
	}
	goto ad
ae:
	m.StepsLeft = c - 1
	Fn4019(m, J, k)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		a0 = k
		a1 = I
		a2 = J
		a3 = 0
		goto f
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aX = f + 20
	if I&1 != 0 {
		goto ap
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cP
aq:
	a4 = aY
	goto e
ap:
	aY = aX
	goto aq
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	an = cR
	goto ak
al:
	m.StepsLeft = c - 1
	Fn4020(m, f, an)
	a = m.M
	c = m.StepsLeft
	aZ = 1
	cT = m.G1
	if cT == aZ {
		a0 = an
		a1 = K
		a2 = L
		a3 = aZ
		goto f
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = a5
	O = base.B2i32(a5 == 2)
	goto w
x:
	if O != 0 {
		b0 = b
		b1 = d
		b2 = O
		b3 = E
		b4 = e
		b5 = F
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	c7 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c7 & -2
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = base.B2i32(a7 <= a6)
	Q = a6
	n = a7
	goto y
z:
	if P != 0 {
		aJ = b
		aK = d
		aL = P
		aM = Q
		ai = e
		aN = n
		goto d
	}
	a8 = d + 16
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c9&32 != 0 {
		goto ar
	}
	ao = a8
as:
	x = ao + n
	y = ao + Q
	goto A
ar:
	da = *(*int32)(unsafe.Add(a, uint32(a8)))
	ao = da
	goto as
B:
	a9 = 0
	dc = m.G1
	if dc == 2 {
		goto at
	}
	R = d
	bb = a9
au:
	dj = m.G1
	if dj != 0 {
		goto av
	}
	ap = 0
aw:
	dk = m.G1
	dl = m.G1
	if dl == 2 {
		goto ax
	}
	bc = a9
ay:
	if base.B2i32(dk == 0)|base.B2i32(bc == 0) != 0 {
		goto az
	}
	aq = R
aA:
	du = m.G1
	if du == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bg = 1
	dG = m.G1
	if dG == bg {
		o = b
		p = d
		q = x
		r = y
		s = e
		t = n
		u = bg
		goto a
	}
	S = bf
	goto C
aC:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(be))) = R
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = ap
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 8
	bf = 0
	goto g
at:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 8
	dg = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(ba)))
	di = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	R = dh
	bb = di
	goto au
av:
	ap = bb
	goto aw
ax:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bc = dr
	goto ay
az:
	m.StepsLeft = c - 1
	ds = Fn3568(m, R)
	a = m.M
	c = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aC
	}
	aq = ds
	goto aA
aB:
	if aq < 0 {
		ar = ap
		goto h
	}
	bd = aq & 16777215
	dv = *(*int32)(unsafe.Add(a, _consts[13]))
	if dv <= bd {
		ar = 0
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bd<<4)+uint32(_consts[14])))
	ar = dw
h:
	bf = ar
	goto g
D:
	m.StepsLeft = c - 1
	dI = Fn3608(m, y, x, S)
	a = m.M
	c = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		o = b
		p = S
		q = x
		r = y
		s = e
		t = n
		u = 2
		goto a
	}
	T = dI
	goto E
F:
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	dL = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dL | 1
	dM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	bh = dN - as
	if T < bh {
		goto aD
	}
	bi = bh
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as + bi
	at = b + 16
	au = 0
	U = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if U <= au {
		goto i
	}
	bj = U & 3
	bk = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bl = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if 4 <= uint32(U) {
		goto aF
	}
	bp = au
aG:
	bq = bp << 2
	ax = bl + bq
	ay = bq + bk
	br = bj
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bs = -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bs
	*(*int32)(unsafe.Add(a, uint32(ay))) = bs
	bt = 4
	bu = br - 1
	if bu != 0 {
		ax = ax + bt
		ay = ay + bt
		br = bu
		goto aH
	}
i:
	bv = 4
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	if bw == 0 {
		goto aI
	}
	if bv <= bw {
		goto aJ
	}
	bA = b + 24
	dO = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = 16
	m.StepsLeft = c - 1
	bC = Fn9851(m, dO, bB)
	a = m.M
	c = m.StepsLeft
	if bC == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC
	bD = b + 28
	dP = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.StepsLeft = c - 1
	bE = Fn9851(m, dP, bB)
	a = m.M
	c = m.StepsLeft
	if bE == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
aK:
	*(*int32)(unsafe.Add(a, uint32(at))) = bv
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 1
	bG = 0
aL:
	if bG != 0 {
		goto aM
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if dU != 1 {
		goto aN
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = dY
aO:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	z = bJ
	Y = d0
aP:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if A < z {
		aJ = b
		aK = z
		aL = Y
		aM = Z
		ai = e
		aN = A
		goto d
	}
	if Y < A {
		goto aQ
	}
	az = A
aR:
	bN = Z + 16
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if d7&32 != 0 {
		goto aS
	}
	aA = bN
aT:
	B = az - z
	aa = az
	C = z + aA
	aB = aA
	ab = A
	goto G
aD:
	bi = T
	goto aE
aF:
	V = 0
	bm = au
aU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	W = V + bl
	g = -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g
	X = V + bk
	*(*int32)(unsafe.Add(a, uint32(X))) = g
	av = 4
	*(*int32)(unsafe.Add(a, uint32(W+av))) = g
	*(*int32)(unsafe.Add(a, uint32(X+av))) = g
	bn = 8
	*(*int32)(unsafe.Add(a, uint32(W+bn))) = g
	*(*int32)(unsafe.Add(a, uint32(X+bn))) = g
	bo = 12
	*(*int32)(unsafe.Add(a, uint32(W+bo))) = g
	*(*int32)(unsafe.Add(a, uint32(X+bo))) = g
	aw = bm + av
	if U&2147483644 != aw {
		V = V + 16
		bm = aw
		goto aU
	}
	if bj == 0 {
		goto i
	}
	bp = aw
	goto aG
j:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	z = bM + bL
	Y = d6 + bM
	goto aP
aN:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2 - d3
	d4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = d4
	goto j
b:
	bF = b + 24
	dQ = *(*int32)(unsafe.Add(a, uint32(bF)))
	m.StepsLeft = c - 1
	Fn9849(m, dQ)
	a = m.M
	c = m.StepsLeft
	dR = *(*int32)(unsafe.Add(a, uint32(b+28)))
	m.StepsLeft = c - 1
	Fn9849(m, dR)
	a = m.M
	c = m.StepsLeft
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(bF))) = b6
	*(*int64)(unsafe.Add(a, uint32(at))) = b6
	bG = -5
	goto aL
aI:
	bx = 16
	m.StepsLeft = c - 1
	by = Fn9848(m, bx)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b+24))) = by
	m.StepsLeft = c - 1
	bz = Fn9848(m, bx)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b+28))) = bz
	if by == 0 {
		goto b
	}
	if bz != 0 {
		goto aK
	}
	goto b
aM:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if dT != 0 {
		bJ = bH
		goto aO
	}
	bL = bH
	goto j
aQ:
	az = Y
	goto aR
aS:
	d8 = *(*int32)(unsafe.Add(a, uint32(bN)))
	aA = d8
	goto aT
H:
	aC = 0
	ea = m.G1
	if ea == 2 {
		goto aV
	}
	ad = C
	aD = B
	bO = aC
	bP = aC
aW:
	ej = m.G1
	if ej == 2 {
		goto aX
	}
	bQ = aC
aY:
	eq = m.G1
	if eq == 0 {
		goto aZ
	}
	aE = bO
	aF = bP
a0:
	et = m.G1
	bR = 0
	if base.B2i32(et == bR)|base.B2i32(bQ == bR) != 0 {
		goto a1
	}
	bS = ad
a2:
	ew = m.G1
	if ew == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eG = m.G1
	if eG == 1 {
		o = b
		p = B
		q = aa
		r = C
		s = aB
		t = ab
		u = 3
		goto a
	}
	af = bT
	goto I
aV:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 16
	ee = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ac)))
	eg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = ef
	aD = eg
	bO = ei
	bP = eh
	goto aW
a4:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aE
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 16
	bT = 0
	goto k
aX:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bQ = ep
	goto aY
aZ:
	er = *(*int32)(unsafe.Add(a, _consts[15]))
	es = *(*int32)(unsafe.Add(a, _consts[5]))
	aE = es
	aF = er
	goto a0
a1:
	m.StepsLeft = c - 1
	eu = Fn7527(m, aE, ad, aD, aF)
	a = m.M
	c = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto a4
	}
	bS = eu
	goto a2
a3:
	bT = bS
	goto k
J:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = eI
	goto K
L:
	eK = m.G1
	if eK == 2 {
		goto a5
	}
	aG = af
	ah = ag
a6:
	eR = m.G1
	if eR == 2 {
		goto a7
	}
	aH = 0
a8:
	eY = m.G1
	bV = 0
	if base.B2i32(eY == bV)|base.B2i32(aH == bV) != 0 {
		goto a9
	}
	aI = ah
ba:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aH == 1) != 0 {
		goto bb
	}
l:
	fd = m.G1
	if fd == 1 {
		o = ag
		p = B
		q = aa
		r = C
		s = af
		t = ab
		u = 4
		goto a
	}
	goto M
a5:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 8
	eO = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(bU)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	aG = eP
	ah = eQ
	goto a6
m:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = bY
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aG
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 8
	goto l
a7:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aH = eX
	goto a8
a9:
	m.StepsLeft = c - 1
	eZ = Fn3568(m, ah)
	a = m.M
	c = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		bX = ah
		bY = 0
		goto m
	}
	aI = eZ
	goto ba
bb:
	m.StepsLeft = c - 1
	e2 = Fn3597(m, aG, aI)
	a = m.M
	c = m.StepsLeft
	bW = 1
	e3 = m.G1
	if e3 == bW {
		bX = aI
		bY = bW
		goto m
	}
	goto l
N:
	m.StepsLeft = c
	return ai
P:
	fg = *(*int32)(unsafe.Add(a, _consts[8]))
	aO = fg
	goto Q
R:
	m.StepsLeft = c - 1
	Fn3993(m, aO, 16797766, 0)
	a = m.M
	c = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		o = aO
		p = b1
		q = b2
		r = b3
		s = b4
		t = b5
		u = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1113(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bu, bv, bw, bx, by, j, bz, bA, bB, bC, bD, bE, bF, D, E int32
	var aq, ar, F, t, u, bG, bH, bI, bJ, bK, bL, bM, v, bN, aK, G int32
	var bO, bP, bQ, bR, bS, H, bT, bU, bV, bW, g, n, w, aL, bX, bY int32
	var bZ, b0, b1, b2, b3, as, b4, o, b5, b6, aM, aN, aO, I, J, b7 int32
	var at, aP, b8, aQ, b9, ca, cb, aR, cc, aS, K, L, cd, ce, au, cf int32
	var aT, cg, ch, aU, aV, aW, aX, ci, cj, ck, cl, cm, cn, N, co, cp int32
	var cq, aY, cr, c, cs, aZ, e, O, ct, cu, a0, a1, cv, k, p, h int32
	var cw, cx, a2, a3, av, cy, aw, cz, cA, cB, cC, cD, ax, cE, cF, cG int32
	var P, a4, ay, cH, cI, cJ, cK, cL, cM, cN, Q, cO, cP, a5, x, cQ int32
	var a6, cR, cS, y, cT, R, cU, S, cV, cW, cX, T, cY, a7, cZ, c0 int32
	var U, c1, c2, c3, az, c4, c5, c6, aA, aB, aC, c7, c8, c9, da, db int32
	var dc, aD, dd, de, df, a8, dg, dh, a9, di, ba, bb, q, V, z, dj int32
	var bc, dk, bd, dl, be, bf, W, X, f, r, A, dm, B, dn, bg, s int32
	var bh, bi, do, dp, Y, dq, Z, bj, bk, bl, d, aa, aE, ab, ac, ad int32
	var bm, aF, aG, ae, aH, aI, dr, ds, dt, bn, af, ag, ah, C, du, bo int32
	var bp, bq, br, bs, bt, dv, dw, aJ, dx, dy, dz, ai, aj, ak, al, am int32
	var an, ao, ap, dA, dB, dC, dD, dE, dF, l, dG, dH, dI int32
	i = 0
	bu = m.G1
	if bu == 2 {
		goto n
	}
	D = l0
	E = i
	aq = i
	ar = i
	F = i
	t = i
	u = i
o:
	bG = m.G1
	if bG == 2 {
		goto p
	}
	v = i
q:
	bN = m.G1
	aK = 0
	if base.B2i32(bN == aK)|base.B2i32(v == aK) != 0 {
		goto r
	}
	c = ar
s:
	cs = m.G1
	if cs == 0 {
		goto t
	}
	e = D
	O = aq
u:
	ct = m.G1
	if ct == 0 {
		goto v
	}
	k = E
	p = O
	h = F
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	av = k
y:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(v == 1) != 0 {
		goto z
	}
A:
	dh = m.G1
	if dh == 0 {
		goto B
	}
	ba = e
	bb = p
C:
	q = ba
	V = av
	z = bb
b:
	dj = m.G1
	if dj == 0 {
		goto D
	}
	W = q
	X = V
	f = z
	r = t
	A = u
E:
	dm = m.G1
	if dm == 0 {
		goto F
	}
	ae = W
	aH = X
	aI = h
G:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(v == 2) != 0 {
		goto H
	}
	bn = r
I:
	af = ae
	ag = aH
	ah = aI
	C = bn
c:
	du = m.G1
	if du == 0 {
		goto J
	}
	bo = af
	bp = ag
	bq = f
	br = ah
	bs = C
	bt = A
K:
	dv = m.G1
	if dv == 0 {
		goto L
	}
	aJ = bo
M:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(v == 3) != 0 {
		goto N
	}
O:
	dz = m.G1
	if dz == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	D = bz
	E = bA
	aq = bF
	ar = bB
	F = bC
	t = bD
	u = bE
	goto o
a:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = ap
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ao
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 28
	m.StepsLeft = b
	return 0
p:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	v = bM
	goto q
r:
	G = 0
	bO = m.G1
	if bO == 2 {
		goto Q
	}
	g = D
	n = 17317340
	w = G
	aL = G
R:
	bX = m.G1
	if bX == 2 {
		goto S
	}
	as = G
T:
	b4 = m.G1
	if b4 != 0 {
		goto U
	}
	o = base.B2i32(g == 0)
V:
	b5 = m.G1
	if b5 == 0 {
		goto W
	}
	aO = G
	I = w
	J = o
X:
	b7 = m.G1
	if b7 == 0 {
		goto Y
	}
Z:
	b8 = m.G1
	aQ = 0
	if base.B2i32(b8 == aQ)|base.B2i32(as == aQ) != 0 {
		goto aa
	}
ab:
	ca = m.G1
	if ca == 0 {
		goto ac
	}
ad:
	cb = m.G1
	if cb == 0 {
		goto ae
	}
	K = I
	L = J
d:
	cd = m.G1
	if cd == 0 {
		goto af
	}
	au = n
ag:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(as == 1) != 0 {
		goto ah
	}
ai:
	ch = m.G1
	if ch == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cr = m.G1
	if cr == 1 {
		ai = D
		aj = E
		ak = aq
		al = ar
		am = F
		an = t
		ao = u
		ap = 0
		goto a
	}
	c = aY
	goto s
Q:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(H)+12))
	g = bT
	n = bU
	w = bW
	aL = bV
	goto R
h:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aX
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aV
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	aY = 0
	goto g
S:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	as = b3
	goto T
U:
	o = aL
	goto V
W:
	if o != 0 {
		K = w
		L = o
		goto d
	}
	if g&3 != 0 {
		K = w
		L = o
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b6&31 != 12 {
		K = w
		L = o
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aN = aM & -2
	aO = aN
	I = aM
	J = aN
	goto X
Y:
	at = aO
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == at {
		goto ad
	}
	aP = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if aP != 0 {
		at = aP
		goto ak
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4019(m, J, n)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aU = n
		aV = I
		aW = J
		aX = 0
		goto h
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aR = g + 20
	if I&1 != 0 {
		goto al
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cc
am:
	aY = aS
	goto g
al:
	aS = aR
	goto am
af:
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	au = ce
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4020(m, g, au)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cg = m.G1
	if cg == aT {
		aU = au
		aV = K
		aW = L
		aX = aT
		goto h
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aZ
	O = base.B2i32(aZ == 2)
	goto u
v:
	if O != 0 {
		bo = e
		bp = E
		bq = O
		br = F
		bs = t
		bt = u
		goto K
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cu & -2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = int32(uint32(a0)>>22) & 127
	cv = *(*int32)(unsafe.Add(a, _consts[16]))
	k = a1
	p = a0
	h = base.B2i32(a1 == cv)
	goto w
x:
	if h != 0 {
		q = e
		V = k
		z = p
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, _consts[17]))
	if cx == k {
		q = e
		V = k
		z = p
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[18]))
	a3 = base.B2i32(a2 == k)
	if a2 == k {
		q = e
		V = a3
		z = p
		goto b
	}
	av = a3
	goto y
z:
	aw = 0
	cz = m.G1
	if cz == 2 {
		goto an
	}
	P = e
	a4 = aw
	ay = aw
ao:
	cH = m.G1
	if cH == 2 {
		goto ap
	}
	Q = aw
aq:
	cO = m.G1
	if cO == 0 {
		goto ar
	}
	x = a4
as:
	cQ = m.G1
	a6 = 0
	if base.B2i32(cQ == a6)|base.B2i32(Q == a6) != 0 {
		goto at
	}
	y = P
au:
	cT = m.G1
	if cT != 0 {
		goto av
	}
	R = base.B2i32(y == -1)
aw:
	cU = m.G1
	if cU == 0 {
		goto ax
	}
	T = y
ay:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(Q == 1) != 0 {
		goto az
	}
aA:
	c0 = m.G1
	if c0 == 0 {
		goto aB
	}
	U = T
i:
	c1 = m.G1
	if c1 == 0 {
		goto aC
	}
	az = U
aD:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(Q == 2) != 0 {
		goto aE
	}
aF:
	c6 = m.G1
	if c6 == 0 {
		goto aG
	}
j:
	a8 = 1
	dg = m.G1
	if dg == a8 {
		ai = e
		aj = av
		ak = p
		al = c
		am = h
		an = t
		ao = u
		ap = a8
		goto a
	}
	goto A
an:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ax)))
	cF = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	P = cE
	a4 = cG
	ay = cF
	goto ao
e:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = aC
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aB
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	goto j
ap:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	Q = cN
	goto aq
ar:
	cP = m.G0
	a5 = cP - 16
	m.G0 = a5
	x = a5
	goto as
at:
	m.StepsLeft = b - 1
	cR = Fn3568(m, P)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aA = P
		aB = ay
		aC = 0
		goto e
	}
	y = cR
	goto au
av:
	R = ay
	goto aw
ax:
	if R != 0 {
		cX = *(*int32)(unsafe.Add(a, _consts[9]))
		T = cX
		goto ay
	}
	if 3 <= uint32(y) {
		goto aH
	}
aI:
	m.G0 = x + 16
	goto j
aH:
	m.StepsLeft = b - 1
	S = Fn3575(m, y)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if cV != 1 {
		U = S
		goto i
	}
	m.StepsLeft = b - 1
	cW = Fn3565(m, S)
	a = m.M
	b = m.StepsLeft
	if cW != 0 {
		U = S
		goto i
	}
	goto aI
az:
	m.StepsLeft = b - 1
	Fn3993(m, T, 16798089, 0)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cZ = m.G1
	if cZ == a7 {
		aA = T
		aB = R
		aC = a7
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	c2 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c2
	c3 = *(*int32)(unsafe.Add(a, _consts[19]))
	az = c3
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3993(m, az, 16816984, x)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		aA = az
		aB = R
		aC = 2
		goto e
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = a9
	bb = di
	goto C
D:
	bc = q + 16
	if z&8192 != 0 {
		goto aJ
	}
	bd = bc
aK:
	dl = *(*int32)(unsafe.Add(a, uint32(q)+12))
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = dl - be
	W = base.B2i32(bf <= 0)
	X = bd
	f = bf
	r = 2
	A = be
	goto E
aJ:
	dk = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = dk
	goto aK
F:
	if W != 0 {
		af = W
		ag = X
		ah = h
		C = r
		goto c
	}
	B = X + A
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bg = (dn - 43) & 253
	s = base.B2i32(bg == 0)
	if bg != 0 {
		goto aL
	}
	bh = 4
aM:
	if uint32(f) < uint32(bh) {
		d = s
		aa = h
		goto f
	}
	bi = s + B
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if do != 48 {
		d = s
		aa = h
		goto f
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+1)))
	if dp != 120 {
		d = s
		aa = h
		goto f
	}
	Y = s | 2
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(B+Y))))
	Z = base.I32_extend8_s(dq)
	if uint32(Z-103) < 4294967290 {
		goto aN
	}
	bj = Y
aO:
	if uint32(Z-71) < 4294967290 {
		goto aP
	}
	bk = Y
aQ:
	if uint32(Z-58) < 4294967286 {
		goto aR
	}
	bl = Y
aS:
	d = bl
	aa = Z
f:
	aE = base.B2i32(uint32(f) <= uint32(d))
	if uint32(f) <= uint32(d) {
		af = d
		ag = aE
		ah = aa
		C = r
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d+B))))
	if 4294967285 < uint32(base.I32_extend8_s(ab)-58) {
		goto k
	}
	switch ab&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto k
	default:
		af = d
		ag = aE
		ah = ab
		C = r
		goto c
	}
aL:
	bh = 3
	goto aM
aN:
	bj = s
	goto aO
aP:
	bk = bj
	goto aQ
aR:
	bl = bk
	goto aS
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	if uint32(f) <= uint32(d) {
		aF = d
		aG = aE
		goto l
	}
	ac = d
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+B))))
	if 4294967285 < uint32(base.I32_extend8_s(ad)-58) {
		goto m
	}
	switch ad&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto m
	default:
		aF = ac
		aG = ad
	}
l:
	ae = aF
	aH = aG
	aI = ab
	goto G
aU:
	aF = f
	aG = ad
	goto l
m:
	bm = ac + 1
	if bm < f {
		ac = bm
		goto aT
	}
	goto aU
H:
	m.StepsLeft = b - 1
	ds = Fn1134(m, c, 16, ae)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		ai = ae
		aj = aH
		ak = f
		al = c
		am = aI
		an = r
		ao = A
		ap = 2
		goto a
	}
	bn = ds
	goto I
J:
	m.StepsLeft = b
	return C
L:
	dw = *(*int32)(unsafe.Add(a, _consts[8]))
	aJ = dw
	goto M
N:
	m.StepsLeft = b - 1
	Fn3993(m, aJ, 16797766, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		ai = aJ
		aj = bp
		ak = bq
		al = c
		am = br
		an = bs
		ao = bt
		ap = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bi, bj, bk, bl, bm, q, bn, bo, bp, bq, br, bs, bt, c, X int32
	var e, aE, aF, y, z, bu, bv, bw, bx, by, bz, bA, h, bB, bC, aG int32
	var s, d, bD, bE, aH, aI, Y, i, f, bF, J, Z, aa, bG, aJ, bH int32
	var bI, aK, bJ, aL, bK, A, K, g, t, bL, aM, B, ab, ac, L, aN int32
	var bM, aO, ad, aP, bN, bO, bP, aQ, N, ae, af, O, P, bQ, ag, bR int32
	var bS, bT, bU, bV, u, bW, bX, bY, bZ, b0, b1, ah, ai, aj, Q, aR int32
	var aS, b2, b3, b4, b5, b6, b7, b8, aT, b9, ca, ak, aU, al, am, cb int32
	var aV, cc, cd, aW, ce, cf, cg, ch, ci, cj, ck, v, cl, cm, cn, aX int32
	var aY, co, aZ, cp, an, a0, ao, ap, aq, cq, cr, cs, ar, ct, C, w int32
	var D, E, F, cu, cv, cw, a1, as, at, au, av, cx, cy, R, cz, cA int32
	var cB, G, S, T, U, V, cC, a2, cD, cE, a3, aw, ax, ay, az, cF int32
	var cG, W, cH, cI, cJ, aA, a4, a5, a6, a7, cK, aB, cL, cM, cN, cO int32
	var cP, a8, cQ, cR, H, a9, cS, cT, cU, cV, cW, cX, cY, aC, cZ, c0 int32
	var ba, I, bb, c1, c2, bc, c3, c4, c5, c6, aD, c7, bd, c8, c9, be int32
	var bf, da, db, dc, dd, de, df, bg, dg, dh, di, dj, dk, j, k, l int32
	var n, o, p, dl, dm, dn, do, dp, dq, r, dr, ds, dt int32
	var bh int64
	x = 0
	bi = m.G1
	if bi == 2 {
		goto g
	}
	c = l0
	X = l1
	e = l2
	aE = x
	aF = x
	y = x
	z = x
h:
	bu = m.G1
	if bu == 2 {
		goto i
	}
	h = x
j:
	bB = m.G1
	if bB == 0 {
		goto k
	}
	s = aE
	d = aF
l:
	bD = m.G1
	if bD == 0 {
		goto m
	}
	Y = s
	i = y
	f = z
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	aa = Y
p:
	bG = m.G1
	aJ = 0
	if base.B2i32(bG == aJ)|base.B2i32(h == aJ) != 0 {
		goto q
	}
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
	aK = aa
t:
	bJ = m.G1
	if bJ == 0 {
		goto u
	}
	g = e
	t = aK
v:
	bL = m.G1
	if bL == 0 {
		goto w
	}
	af = c
	O = t
	P = i
x:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	aZ = af
z:
	cp = m.G1
	if cp == 0 {
		goto A
	}
	a0 = aZ
B:
	ao = a0
	ap = O
	aq = P
C:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	ar = g
E:
	ct = m.G1
	if ct == 0 {
		goto F
	}
	C = ao
	w = ar
	D = ap
	E = aq
	F = f
b:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	cw = m.G1
	if cw == 0 {
		goto I
	}
	a1 = C
	as = w
	at = D
	au = E
	av = F
J:
	cx = m.G1
	if cx == 0 {
		goto K
	}
	R = a1
L:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
N:
	cB = m.G1
	if cB == 0 {
		goto O
	}
	G = R
	S = as
	T = at
	U = au
	V = av
c:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 5) != 0 {
		goto P
	}
Q:
	cE = m.G1
	if cE == 0 {
		goto R
	}
	a3 = G
	aw = S
	ax = T
	ay = U
	az = V
S:
	cF = m.G1
	if cF == 0 {
		goto T
	}
	W = a3
U:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(h == 6) != 0 {
		goto V
	}
W:
	cJ = m.G1
	if cJ == 0 {
		goto X
	}
	aA = W
	a4 = aw
	a5 = ax
	a6 = ay
	a7 = az
Y:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 7) != 0 {
		goto Z
	}
aa:
	dk = m.G1
	if dk == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 28
	bm = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(q)+16))
	br = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bn
	X = bt
	e = bo
	aE = bp
	aF = bq
	y = br
	z = bs
	goto h
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = p
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = o
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 28
	m.StepsLeft = b
	return 0
i:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	h = bA
	goto j
k:
	bC = m.G0
	aG = bC - 32
	m.G0 = aG
	s = base.B2i32(e == 0)
	d = aG
	goto l
m:
	if s != 0 {
		C = c
		w = e
		D = s
		E = y
		F = z
		goto b
	}
	if e&3 != 0 {
		C = c
		w = e
		D = s
		E = y
		F = z
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if bE&31 != 12 {
		C = c
		w = e
		D = s
		E = y
		F = z
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = aH & -2
	Y = aI
	i = aH
	f = aI
	goto n
o:
	J = Y
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 17924504 {
		aK = J
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if Z != 0 {
		J = Z
		goto ac
	}
	aa = Z
	goto p
q:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17924504)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		j = c
		k = e
		l = aa
		n = i
		o = f
		p = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aL = e + 20
	if i&1 == 0 {
		goto ad
	}
	A = aL
ae:
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if K&1 == 0 {
		a1 = c
		as = A
		at = K
		au = i
		av = f
		goto J
	}
	if c < 0 {
		G = c
		S = A
		T = K
		U = i
		V = f
		goto c
	}
	g = A
	t = K
	goto v
ad:
	bK = *(*int32)(unsafe.Add(a, uint32(aL)))
	A = bK
	goto ae
w:
	if c == 0 {
		goto af
	}
	if c != 1 {
		G = c
		S = g
		T = t
		U = i
		V = f
		goto c
	}
	aM = 2
	B = *(*int32)(unsafe.Add(a, uint32(X)))
	if B == aM {
		ac = aM
		L = B
		goto d
	}
	ab = B >> 1
	if ab == 0 {
		ao = ab
		ap = t
		aq = B
		goto C
	}
	ac = ab
	L = B
d:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17013876
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	aN = 0
	if t&16 == aN {
		goto ag
	}
	aQ = aN
	N = t
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aQ
	ae = N & 64
	if ae != 0 {
		a3 = ae
		aw = g
		ax = N
		ay = L
		az = f
		goto S
	}
	af = ae
	O = N
	P = L
	goto x
af:
	ac = 2
	L = i
	goto d
ag:
	bM = m.G0
	aO = 16
	ad = bM - aO
	m.G0 = ad
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aP
	bN = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	m.StepsLeft = b - 1
	bO = Fn8588(m, bN)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + aO
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = base.B2i32(base.B2i32(bO != 0) != 0)
	N = bP
	goto ah
y:
	ag = 0
	bR = m.G1
	if bR == 2 {
		goto ai
	}
	ah = 917
	ai = d
	aj = 918
	Q = d
	aR = ag
	aS = ag
aj:
	b2 = m.G1
	if b2 == 2 {
		goto ak
	}
	aT = ag
al:
	b9 = m.G1
	if b9 == 0 {
		goto am
	}
	al = aR
	am = aS
an:
	cb = m.G1
	aV = 0
	if base.B2i32(cb == aV)|base.B2i32(aT == aV) != 0 {
		goto ao
	}
	aW = Q
ap:
	ce = m.G1
	if ce == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aY = 1
	co = m.G1
	if co == aY {
		j = af
		k = g
		l = O
		n = P
		o = f
		p = aY
		goto a
	}
	aZ = aX
	goto z
ai:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 24
	bV = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	bX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ah = bW
	ai = bX
	aj = bY
	Q = bZ
	aR = b1
	aS = b0
	goto aj
ar:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = al
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 24
	aX = 0
	goto e
ak:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aT = b8
	goto al
am:
	ca = m.G0
	ak = ca - 16
	m.G0 = ak
	aU = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aU
	al = aU
	am = ak
	goto an
ao:
	m.StepsLeft = b - 1
	cc = Fn4149(m, al, ah, ai, aj, Q)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto ar
	}
	aW = cc
	goto ap
aq:
	m.G0 = am + 16
	aX = aW
	goto e
A:
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if an != 0 {
		aA = an
		a4 = g
		a5 = O
		a6 = P
		a7 = f
		goto Y
	}
	a0 = an
	goto B
D:
	m.StepsLeft = b - 1
	cr = Fn1353(m, g)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		j = ao
		k = g
		l = ap
		n = aq
		o = f
		p = 2
		goto a
	}
	ar = cr
	goto E
F:
	m.G0 = d + 32
	m.StepsLeft = b
	return ar
G:
	m.StepsLeft = b - 1
	Fn4020(m, w, 16848381)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		j = C
		k = w
		l = D
		n = E
		o = F
		p = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cy = *(*int32)(unsafe.Add(a, _consts[20]))
	R = cy
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		j = R
		k = as
		l = at
		n = au
		o = av
		p = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	a2 = 1
	m.StepsLeft = b - 1
	Fn8601(m, G, 0, a2)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == a2 {
		j = G
		k = S
		l = T
		n = U
		o = V
		p = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cG = *(*int32)(unsafe.Add(a, _consts[21]))
	W = cG
	goto U
V:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16802708, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		j = W
		k = aw
		l = ax
		n = ay
		o = az
		p = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	aB = 0
	cL = m.G1
	if cL == 2 {
		goto as
	}
	H = aA
	a9 = aB
at:
	cS = m.G1
	if cS == 2 {
		goto au
	}
	aC = aB
av:
	cZ = m.G1
	if cZ == 0 {
		goto aw
	}
	I = a9
	bb = aB
ax:
	c1 = m.G1
	if c1 == 0 {
		goto ay
	}
az:
	c2 = m.G1
	bc = 0
	if base.B2i32(c2 == bc)|base.B2i32(aC == bc) != 0 {
		goto aA
	}
aB:
	c4 = m.G1
	if c4 == 0 {
		goto aC
	}
aD:
	c5 = m.G1
	if c5 == 0 {
		goto aE
	}
	aD = I
aF:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(aC == 1) != 0 {
		goto aG
	}
aH:
	c9 = m.G1
	if c9 == 0 {
		goto aI
	}
aJ:
	dj = m.G1
	if dj == 1 {
		j = aA
		k = a4
		l = a5
		n = a6
		o = a7
		p = 7
		goto a
	}
	goto aa
as:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 8
	cP = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	cR = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	H = cQ
	a9 = cR
	goto at
f:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bf
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = H
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = be
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	goto aJ
au:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aC = cY
	goto av
aw:
	c0 = m.G0
	ba = c0 - 16
	m.G0 = ba
	I = ba
	bb = base.B2i32(4294967287 < uint32(H-9))
	goto ax
ay:
	if bb != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4013(m, 16905361, I)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		be = I
		bf = 0
		goto f
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	c6 = Fn4127(m)
	a = m.M
	b = m.StepsLeft
	aD = c6
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn4142(m, aD, H)
	a = m.M
	b = m.StepsLeft
	bd = 1
	c8 = m.G1
	if c8 == bd {
		be = aD
		bf = bd
		goto f
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1443(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bk, bl, bm, bn, bo, u, bp, bq, br, bs, bt, bu, c, g, ay int32
	var U, v, w, bv, bw, bx, by, bz, bA, bB, h, bC, bD, H, bE, az int32
	var bF, bG, bH, bI, bJ, aA, bK, bL, I, V, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, aB, bU, bV, aC, bW, bX, bY, bZ, b0, b1, b2, aD, b3, b4 int32
	var b5, aE, b6, W, b7, aF, x, i, b8, b9, aG, aH, X, y, j, ca int32
	var J, Y, Z, cb, aI, cc, cd, aa, ce, aJ, ab, aK, aL, f, K, d int32
	var cf, cg, ch, aM, L, ac, ci, ad, cj, ck, aN, aO, aP, aQ, N, cl int32
	var cm, aR, z, cn, aS, aT, aU, aV, O, ae, co, cp, cq, af, cr, P int32
	var aW, aX, aY, ag, s, cs, ct, cu, aZ, a0, t, A, a1, a2, cv, cw int32
	var cx, a3, cy, ah, cz, ai, a4, aj, cA, a5, cB, cC, cD, cE, cF, a6 int32
	var cG, cH, e, a7, cI, cJ, cK, cL, cM, cN, cO, a8, cP, cQ, a9, ak int32
	var cR, ba, cS, cT, Q, al, am, bb, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var bc, c2, c3, c4, an, c5, bd, ao, ap, aq, ar, c6, R, E, B, F int32
	var G, c7, c8, S, c9, da, db, as, at, au, av, aw, dc, dd, T, de int32
	var df, dg, be, bf, bg, bh, bi, bj, dh, di, ax, dj, dk, dl, k, l int32
	var n, o, p, q, r, dm, dn, do, dp, dq, dr, C, ds, dt, du int32
	D = 0
	bk = m.G1
	if bk == 2 {
		goto g
	}
	c = l0
	g = l1
	ay = D
	U = D
	v = D
	w = D
h:
	bv = m.G1
	if bv == 2 {
		goto i
	}
	h = D
j:
	bC = m.G1
	if bC == 0 {
		goto k
	}
	H = ay
l:
	bE = m.G1
	az = 0
	if base.B2i32(bE == az)|base.B2i32(h == az) != 0 {
		goto m
	}
	W = H
n:
	b7 = m.G1
	if b7 == 0 {
		goto o
	}
	x = W
	i = U
p:
	b8 = m.G1
	if b8 == 0 {
		goto q
	}
	X = x
	y = v
	j = w
r:
	ca = m.G1
	if ca == 0 {
		goto s
	}
	Z = X
t:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
v:
	cd = m.G1
	if cd == 0 {
		goto w
	}
	aa = Z
x:
	ce = m.G1
	if ce == 0 {
		goto y
	}
	f = g
	K = aa
	d = i
z:
	cf = m.G1
	if cf == 0 {
		goto A
	}
	L = K
	ac = y
B:
	ci = m.G1
	if ci == 0 {
		goto C
	}
	aU = L
	aV = ac
D:
	O = aU
	ae = aV
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	af = ae
G:
	cr = m.G1
	if cr == 0 {
		goto H
	}
	aX = O
	aY = af
I:
	ag = aX
	s = aY
d:
	cs = m.G1
	ct = m.G1
	if ct != 0 {
		goto J
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aZ
	A = a0
	a1 = base.B2i32(uint32(f) <= uint32(aZ-a0))
K:
	if a1 != 0 {
		goto L
	}
	a2 = 1
M:
	if a2 != 0 {
		goto N
	}
	ah = f
O:
	cz = m.G1
	if cz == 0 {
		goto P
	}
	aj = ah
Q:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
	bd = aj
S:
	ao = bd
	ap = t
	aq = s
	ar = A
e:
	c6 = m.G1
	if c6 == 0 {
		goto T
	}
	R = ao
	E = ap
	B = d
	F = aq
	G = ar
b:
	c7 = m.G1
	if c7 == 0 {
		goto U
	}
	S = R
V:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
X:
	db = m.G1
	if db == 0 {
		goto Y
	}
	as = S
	at = E
	au = B
	av = F
	aw = G
Z:
	dc = m.G1
	if dc == 0 {
		goto aa
	}
	T = c
ab:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 6) != 0 {
		goto ac
	}
ad:
	dg = m.G1
	if dg == 0 {
		goto ae
	}
	be = T
	bf = as
	bg = at
	bh = au
	bi = av
	bj = aw
af:
	dh = m.G1
	if dh == 0 {
		goto ag
	}
	ax = be
ah:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 7) != 0 {
		goto ai
	}
aj:
	dl = m.G1
	if dl == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	br = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bp
	g = bu
	ay = bq
	U = br
	v = bs
	w = bt
	goto h
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = r
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = q
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 24
	m.StepsLeft = b
	return 0
i:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	h = bB
	goto j
k:
	bD = *(*int32)(unsafe.Add(a, _consts[22]))
	H = bD
	goto l
m:
	bF = m.G1
	if bF == 2 {
		goto al
	}
	I = c
	V = H
am:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto an
	}
	aB = 0
ao:
	if base.B2i32(bM == 0)|base.B2i32(aB == 0) != 0 {
		goto ap
	}
	aC = I
aq:
	bW = m.G1
	if bW == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b6 = m.G1
	if b6 == 1 {
		k = c
		l = g
		n = H
		o = U
		p = v
		q = w
		r = 0
		goto a
	}
	W = aE
	goto n
al:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(aA)))
	bL = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	I = bK
	V = bL
	goto am
as:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = I
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = V
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	aE = 0
	goto f
an:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aB = bT
	goto ao
ap:
	m.StepsLeft = b - 1
	bU = Fn8485(m, I, V, 2)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto as
	}
	aC = bU
	goto aq
ar:
	aE = aC
	goto f
o:
	if W&-3 != 0 {
		goto at
	}
	aF = 17924788
au:
	x = base.B2i32(c == 0)
	i = aF
	goto p
at:
	aF = 17924724
	goto au
q:
	if x != 0 {
		R = g
		E = x
		B = i
		F = v
		G = w
		goto b
	}
	if c&3 != 0 {
		R = g
		E = x
		B = i
		F = v
		G = w
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b9&31 != 12 {
		R = g
		E = x
		B = i
		F = v
		G = w
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = aG & -2
	X = aH
	y = aH
	j = aG
	goto r
s:
	J = X
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == i {
		aa = J
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if Y != 0 {
		J = Y
		goto av
	}
	Z = Y
	goto t
u:
	m.StepsLeft = b - 1
	Fn4019(m, y, i)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cc = m.G1
	if cc == aI {
		k = c
		l = g
		n = Z
		o = i
		p = y
		q = j
		r = aI
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aJ = c + 20
	if j&1 == 0 {
		goto aw
	}
	aK = aJ
ax:
	aL = g >> 1
	f = aL
	K = base.B2i32(aL == 0)
	d = aK
	goto z
aw:
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if ab == 0 {
		as = g
		at = aa
		au = ab
		av = y
		aw = j
		goto Z
	}
	aK = ab
	goto ax
A:
	if K != 0 {
		ao = f
		ap = K
		aq = y
		ar = j
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	L = base.B2i32(uint32(f) <= uint32(ch-aM))
	ac = aM
	goto B
C:
	if L != 0 {
		ag = L
		s = ac
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = cj - ck
	aO = d + 8
	if aO != ad {
		goto ay
	}
	z = aN
az:
	cn = base.B2i32(uint32(f) <= uint32(z))
	if uint32(f) <= uint32(z) {
		ag = z
		s = cn
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aT = base.B2i32(aS == 2)
	if aS == 2 {
		be = c
		bf = f
		bg = z
		bh = d
		bi = aT
		bj = j
		goto af
	}
	aU = z
	aV = aT
	goto D
ay:
	aP = ad
	aQ = aN
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	aR = cl - cm + aQ
	if aO != N {
		aP = N
		aQ = aR
		goto aA
	}
	z = aR
	goto az
F:
	m.StepsLeft = b - 1
	cp = Fn1425(m, d)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		k = c
		l = f
		n = O
		o = d
		p = ae
		q = j
		r = 2
		goto a
	}
	af = cp
	goto G
H:
	P = O + af
	aW = base.B2i32(uint32(P) < uint32(f))
	if uint32(P) < uint32(f) {
		O = P
		ae = aW
		goto E
	}
	aX = P
	aY = aW
	goto I
J:
	t = ag
	A = j
	a1 = s
	goto K
L:
	a2 = cs
	goto M
N:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 3) != 0 {
		goto aB
	}
	a3 = f
aC:
	cy = m.G1
	if cy == 0 {
		goto aD
	}
	ah = a3
	goto O
aB:
	m.StepsLeft = b - 1
	cw = Fn1422(m, d, 0, f)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		k = c
		l = f
		n = t
		o = d
		p = s
		q = A
		r = 3
		goto a
	}
	a3 = cw
	goto aC
aD:
	m.StepsLeft = b
	return c
P:
	ai = ah + A
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	a4 = base.B2i32(uint32(ai) < uint32(t))
	if uint32(ai) < uint32(t) {
		ao = a4
		ap = t
		aq = s
		ar = A
		goto e
	}
	aj = a4
	goto Q
R:
	a5 = 0
	cB = m.G1
	if cB == 2 {
		goto aE
	}
	e = d
	a7 = a5
aF:
	cI = m.G1
	if cI == 2 {
		goto aG
	}
	a8 = a5
aH:
	cP = m.G1
	if cP == 0 {
		goto aI
	}
	ak = a7
aJ:
	cR = m.G1
	ba = 0
	if base.B2i32(cR == ba)|base.B2i32(a8 == ba) != 0 {
		goto aK
	}
aL:
	cT = m.G1
	if cT == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c5 = m.G1
	if c5 == 1 {
		k = c
		l = aj
		n = t
		o = d
		p = s
		q = A
		r = 4
		goto a
	}
	bd = an
	goto S
aE:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 8
	cF = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(a6)))
	cH = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	e = cG
	a7 = cH
	goto aF
aN:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = e
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ak
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 8
	an = 0
	goto c
aG:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	a8 = cO
	goto aH
aI:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if cQ == a9+8 {
		goto aO
	}
aP:
	ak = a9
	goto aJ
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	goto aP
aK:
	m.StepsLeft = b - 1
	Fn1416(m, ak)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aN
	}
	goto aL
aM:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+32))
	al = base.B2i32(Q != e+8)
	if al != 0 {
		bb = *(*int32)(unsafe.Add(a, uint32(Q)+12))
		cU = *(*int32)(unsafe.Add(a, uint32(e)+36))
		*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cU
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = Q
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = bb
		cV = *(*int32)(unsafe.Add(a, uint32(bb)))
		*(*int32)(unsafe.Add(a, uint32(e))) = cV
		an = al
		goto c
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = am
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	an = al
	goto c
T:
	m.StepsLeft = b
	return c
U:
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	S = c8
	goto V
W:
	m.StepsLeft = b - 1
	Fn4020(m, c, S)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		k = c
		l = S
		n = E
		o = B
		p = F
		q = G
		r = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	dd = *(*int32)(unsafe.Add(a, _consts[8]))
	T = dd
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, T, 16797859, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		k = T
		l = as
		n = at
		o = au
		p = av
		q = aw
		r = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	di = *(*int32)(unsafe.Add(a, _consts[23]))
	ax = di
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3993(m, ax, 16902548, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		k = ax
		l = bf
		n = bg
		o = bh
		p = bi
		q = bj
		r = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1491(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bj, bk, bl, bm, bn, t, bo, bp, bq, br, bs, bt, c, d, aD int32
	var z, aE, A, bu, bv, bw, bx, by, bz, bA, f, bB, bC, aF, u, g int32
	var bD, bE, aG, aH, ab, o, e, bF, L, ac, ad, bG, aI, bH, bI, aJ int32
	var bJ, aK, ae, B, bK, p, bL, aL, bM, bN, bO, bP, bQ, af, bR, bS int32
	var bT, q, ag, aM, bU, bV, bW, bX, bY, bZ, b0, ah, b1, b2, N, O int32
	var P, b3, aN, aO, b4, b5, Q, b6, b7, b8, aP, b9, ca, ai, cb, aQ int32
	var cc, cd, aR, aS, ce, cf, cg, ch, ci, cj, aj, ck, cl, cm, aT, aU int32
	var cn, C, co, ak, v, cp, aV, cq, cr, cs, ct, cu, al, cv, cw, cx int32
	var r, am, aW, cy, cz, cA, cB, cC, cD, cE, an, cF, cG, R, S, T int32
	var cH, aX, aY, cI, cJ, U, cK, cL, cM, aZ, cN, cO, ao, cP, a0, cQ int32
	var cR, a1, a2, cS, cT, cU, cV, cW, cX, ap, cY, cZ, c0, a3, c1, aq int32
	var c2, V, c3, ar, c4, c5, c6, c7, c8, a4, c9, da, W, a5, db, dc int32
	var dd, de, df, dg, dh, a6, di, a7, s, a8, dj, dk, dl, a9, dm, dn int32
	var as, do, ba, dp, dq, dr, ds, dt, du, dv, bb, dw, dx, dy, bc, dz int32
	var bd, dA, dB, X, dC, dD, dE, D, E, F, G, dF, dG, dH, at, au int32
	var av, aw, dI, dJ, Y, dK, dL, dM, H, w, I, J, K, dN, dO, dP int32
	var be, ax, ay, Z, az, dQ, dR, aa, dS, dT, dU, bf, bg, bh, aA, bi int32
	var dV, dW, aB, aC, dX, dY, dZ, h, i, j, k, l, n, d0, d1, d2 int32
	var d3, d4, d5, x, d6, d7, d8 int32
	y = 0
	bj = m.G1
	if bj == 2 {
		goto j
	}
	c = l0
	d = l1
	aD = y
	z = y
	aE = y
	A = y
k:
	bu = m.G1
	if bu == 2 {
		goto l
	}
	f = y
m:
	bB = m.G1
	if bB == 0 {
		goto n
	}
	u = aD
	g = aE
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	ab = u
	o = z
	e = A
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	ad = ab
s:
	bG = m.G1
	aI = 0
	if base.B2i32(bG == aI)|base.B2i32(f == aI) != 0 {
		goto t
	}
u:
	bI = m.G1
	if bI == 0 {
		goto v
	}
	aJ = ad
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	p = aJ
y:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	C = o
A:
	co = m.G1
	if co == 0 {
		goto B
	}
	v = C
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	aq = d
E:
	c2 = m.G1
	if c2 == 0 {
		goto F
	}
	V = aq
G:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	bd = V
I:
	dA = m.G1
	if dA == 0 {
		goto J
	}
	X = bd
K:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	dE = m.G1
	if dE == 0 {
		goto N
	}
	D = X
	E = p
	F = v
	G = e
b:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	dH = m.G1
	if dH == 0 {
		goto Q
	}
	at = D
	au = E
	av = F
	aw = G
R:
	dI = m.G1
	if dI == 0 {
		goto S
	}
	Y = c
T:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	dM = m.G1
	if dM == 0 {
		goto W
	}
	H = Y
	w = at
	I = au
	J = av
	K = aw
c:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
Y:
	dP = m.G1
	if dP == 0 {
		goto Z
	}
	be = H
	ax = w
	ay = I
	Z = J
	az = K
aa:
	dQ = m.G1
	if dQ == 0 {
		goto ab
	}
	aa = be
ac:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 8) != 0 {
		goto ad
	}
ae:
	dU = m.G1
	if dU == 0 {
		goto af
	}
	bf = aa
	bg = ax
	bh = ay
	aA = Z
	bi = az
ag:
	dV = m.G1
	if dV == 0 {
		goto ah
	}
	aB = bf
	aC = bg
ai:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 9) != 0 {
		goto aj
	}
ak:
	dZ = m.G1
	if dZ == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	br = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bo
	d = bt
	aD = bp
	z = br
	aE = bq
	A = bs
	goto k
a:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = n
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = l
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 24
	m.StepsLeft = b
	return 0
l:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	f = bA
	goto m
n:
	bC = m.G0
	aF = bC - 32
	m.G0 = aF
	u = base.B2i32(c == 0)
	g = aF
	goto o
p:
	if u != 0 {
		D = d
		E = u
		F = z
		G = A
		goto b
	}
	if c&3 != 0 {
		D = d
		E = u
		F = z
		G = A
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&31 != 12 {
		D = d
		E = u
		F = z
		G = A
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = aG & -2
	ab = aH
	o = aG
	e = aH
	goto q
r:
	L = ab
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 17924852 {
		aJ = L
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if ac != 0 {
		L = ac
		goto am
	}
	ad = ac
	goto s
t:
	m.StepsLeft = b - 1
	Fn4019(m, e, 17924852)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		h = c
		i = d
		j = ad
		k = o
		l = e
		n = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aK = c + 20
	if o&1 == 0 {
		goto an
	}
	B = aK
ao:
	if d == 0 {
		H = c
		w = d
		I = B
		J = o
		K = e
		goto c
	}
	if d&3 != 0 {
		H = c
		w = d
		I = B
		J = o
		K = e
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if bK&31 != 9 {
		H = c
		w = d
		I = B
		J = o
		K = e
		goto c
	}
	p = B
	goto y
an:
	ae = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ae == 0 {
		at = d
		au = ae
		av = o
		aw = e
		goto R
	}
	B = ae
	goto ao
z:
	aL = 0
	bM = m.G1
	if bM == 2 {
		goto ap
	}
	q = d
	ag = 1
	aM = aL
aq:
	bU = m.G1
	if bU == 2 {
		goto ar
	}
	ah = aL
as:
	b1 = m.G1
	if b1 == 0 {
		goto at
	}
	O = ag
	P = aM
au:
	b3 = m.G1
	aN = 0
	if base.B2i32(b3 == aN)|base.B2i32(ah == aN) != 0 {
		goto av
	}
	Q = O
aw:
	b6 = m.G1
	if b6 == 0 {
		goto ax
	}
	ai = Q
ay:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(ah == 1) != 0 {
		goto az
	}
aA:
	cd = m.G1
	if cd == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = 1
	cn = m.G1
	if cn == aU {
		h = c
		i = d
		j = p
		k = o
		l = e
		n = aU
		goto a
	}
	C = aT
	goto A
ap:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(af)))
	bS = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(af)+4))
	q = bR
	ag = bT
	aM = bS
	goto aq
e:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aS
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = q
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = P
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 12
	aT = 0
	goto d
ar:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ah = b0
	goto as
at:
	b2 = m.G0
	N = b2 - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ag
	O = N + 12
	P = N
	goto au
av:
	aO = 0
	m.StepsLeft = b - 1
	b4 = Fn7892(m, q, O, aO)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aR = O
		aS = aO
		goto e
	}
	Q = b4
	goto aw
ax:
	if !(0 <= Q) {
		ca = *(*int32)(unsafe.Add(a, uint32(P)+12))
		ai = ca
		goto ay
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+1)))
	if b7&4064 != 0 {
		goto aC
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q+20)))
	aP = b8
aD:
	b9 = *(*int32)(unsafe.Add(a, uint32(aP+Q<<2)))
	m.G0 = P + 16
	aT = b9
	goto d
aC:
	aP = q + 16
	goto aD
az:
	m.StepsLeft = b - 1
	Fn7893(m, q, ai)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cc = m.G1
	if cc == aQ {
		aR = ai
		aS = aQ
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if C&1 == 0 {
		be = c
		ax = d
		ay = p
		Z = C
		az = e
		goto aa
	}
	ak = C >> 1
	if uint32(ak-128) <= 4294967039 {
		bf = c
		bg = d
		bh = p
		aA = ak
		bi = e
		goto ag
	}
	v = ak
	goto C
D:
	aV = 0
	cq = m.G1
	if cq == 2 {
		goto aE
	}
	r = d
	am = 3
	aW = aV
aF:
	cy = m.G1
	if cy == 2 {
		goto aG
	}
	an = aV
aH:
	cF = m.G1
	if cF == 0 {
		goto aI
	}
	S = am
	T = aW
aJ:
	cH = m.G1
	aX = 0
	if base.B2i32(cH == aX)|base.B2i32(an == aX) != 0 {
		goto aK
	}
	U = S
aL:
	cK = m.G1
	if cK == 0 {
		goto aM
	}
	ao = U
aN:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(an == 1) != 0 {
		goto aO
	}
aP:
	cR = m.G1
	if cR == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c1 = m.G1
	if c1 == 1 {
		h = c
		i = d
		j = p
		k = v
		l = e
		n = 2
		goto a
	}
	aq = a3
	goto E
aE:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(al)))
	cw = *(*int32)(unsafe.Add(a, uint32(al)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(al)+4))
	r = cv
	am = cx
	aW = cw
	goto aF
g:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = a2
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = r
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = T
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	a3 = 0
	goto f
aG:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	an = cE
	goto aH
aI:
	cG = m.G0
	R = cG - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = am
	S = R + 12
	T = R
	goto aJ
aK:
	aY = 0
	m.StepsLeft = b - 1
	cI = Fn7892(m, r, S, aY)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		a1 = S
		a2 = aY
		goto g
	}
	U = cI
	goto aL
aM:
	if !(0 <= U) {
		cO = *(*int32)(unsafe.Add(a, uint32(T)+12))
		ao = cO
		goto aN
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(r)+1)))
	if cL&4064 != 0 {
		goto aR
	}
	cM = *(*int32)(unsafe.Add(a, uint32(r+20)))
	aZ = cM
aS:
	cN = *(*int32)(unsafe.Add(a, uint32(aZ+U<<2)))
	m.G0 = T + 16
	a3 = cN
	goto f
aR:
	aZ = r + 16
	goto aS
aO:
	m.StepsLeft = b - 1
	Fn7893(m, r, ao)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cQ = m.G1
	if cQ == a0 {
		a1 = ao
		a2 = a0
		goto g
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aq
	V = g + 28
	goto G
H:
	ar = 0
	c4 = m.G1
	if c4 == 2 {
		goto aT
	}
	W = V
	a5 = ar
aU:
	db = m.G1
	if db == 2 {
		goto aV
	}
	a6 = ar
aW:
	di = m.G1
	if di == 0 {
		goto aX
	}
	s = a5
	a8 = ar
aY:
	dj = m.G1
	if dj == 0 {
		goto aZ
	}
a0:
	dl = m.G1
	a9 = 0
	if base.B2i32(dl == a9)|base.B2i32(a6 == a9) != 0 {
		goto a1
	}
	as = s
a2:
	do = m.G1
	if do == 0 {
		goto a3
	}
a4:
	ba = as
a5:
	dp = m.G1
	if dp == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dz = m.G1
	if dz == 1 {
		h = c
		i = V
		j = p
		k = v
		l = e
		n = 3
		goto a
	}
	bd = bc
	goto I
aT:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 8
	c8 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	da = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	W = c9
	a5 = da
	goto aU
a7:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = W
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = s
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 8
	bc = 0
	goto h
aV:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	a6 = dh
	goto aW
aX:
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	s = a7
	a8 = base.B2i32(a7 == 0)
	goto aY
aZ:
	if a8 != 0 {
		goto i
	}
	if s&3 != 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(s)))
	if dk&31 == 5 {
		ba = s
		goto a5
	}
i:
	goto a0
a1:
	m.StepsLeft = b - 1
	dm = Fn6094(m, s, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		goto a7
	}
	as = dm
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(W))) = as
	goto a4
a6:
	bc = ba
	goto h
J:
	dB = *(*int32)(unsafe.Add(a, uint32(g)+28))
	X = dB
	goto K
L:
	m.StepsLeft = b - 1
	Fn1466(m, p, v, X)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		h = c
		i = X
		j = p
		k = v
		l = e
		n = 4
		goto a
	}
	goto M
N:
	m.G0 = g + 32
	m.StepsLeft = b
	return c
O:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16828834)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		h = c
		i = D
		j = E
		k = F
		l = G
		n = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	dJ = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = dJ
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		h = Y
		i = at
		j = au
		k = av
		l = aw
		n = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn3996(m, w, 9)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		h = H
		i = w
		j = I
		k = J
		l = K
		n = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	dR = *(*int32)(unsafe.Add(a, _consts[24]))
	aa = dR
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3993(m, aa, 16978391, g)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = aa
		i = ax
		j = ay
		k = Z
		l = az
		n = 8
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aA
	dW = *(*int32)(unsafe.Add(a, _consts[24]))
	aB = dW
	aC = g + 16
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3993(m, aB, 16978344, aC)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		h = aB
		i = aC
		j = bh
		k = aA
		l = bi
		n = 9
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1492(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, az, aA, aB, aC, aD, r, aE, aF, aG, aH, aI, d, f, s, S int32
	var t, aJ, aK, aL, aM, aN, aO, aP, g, aQ, p, aR, aS, T, U, L int32
	var u, h, aT, B, N, O, aU, V, aV, aW, W, aX, X, P, Y, b int32
	var C, aY, aZ, a0, a1, a2, a3, a4, a5, a6, D, a7, a8, a9, ba, bb int32
	var bc, bd, be, Z, aa, bf, bg, ab, bh, bi, bj, bk, bl, bm, ac, bn int32
	var bo, bp, bq, br, ad, ae, bs, af, e, bt, E, bu, ag, bv, F, G int32
	var bw, ah, bx, Q, by, bz, bA, ai, H, bB, bC, aj, ak, bD, bE, bF int32
	var I, q, bG, J, bH, al, bI, am, an, bJ, bK, ao, bL, bM, ap, bN int32
	var bO, K, bP, bQ, aq, ar, bR, as, bS, bT, at, bU, bV, au, bW, v int32
	var w, x, y, bX, bY, bZ, av, aw, ax, ay, b0, b1, R, b2, b3, b4 int32
	var i, j, k, l, n, o, b5, b6, b7, b8, b9, ca, z, cb, cc, cd int32
	A = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	d = l0
	f = l1
	s = A
	S = A
	t = A
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	g = A
g:
	aQ = m.G1
	if aQ != 0 {
		goto h
	}
	p = base.B2i32(d == 0)
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	L = s
	u = p
	h = t
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	O = L
m:
	aU = m.G1
	V = 0
	if base.B2i32(aU == V)|base.B2i32(g == V) != 0 {
		goto n
	}
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	W = O
q:
	aX = m.G1
	if aX == 0 {
		goto r
	}
	b = W
	C = u
s:
	aY = m.G1
	if aY|C != 0 {
		goto t
	}
	e = f >> 1
u:
	bt = m.G1
	if bt != 0 {
		goto v
	}
	E = base.B2i32(15 < uint32(e))
w:
	bu = m.G1
	if bu == 0 {
		goto x
	}
	F = E
	G = h
y:
	bw = m.G1
	if F != 0 {
		goto z
	}
	ah = 1
A:
	if ah != 0 {
		goto B
	}
	H = G
C:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	aj = F
	ak = H
E:
	bD = m.G1
	if bD == 0 {
		goto F
	}
	I = aj
	q = ak
G:
	bG = m.G1
	if bG == 0 {
		goto H
	}
	J = I
I:
	bH = m.G1
	if J != 0 {
		goto J
	}
	al = 1
K:
	if al != 0 {
		goto L
	}
M:
	bK = m.G1
	if bK == 0 {
		goto N
	}
	K = J
O:
	bP = m.G1
	bQ = m.G1
	if bQ != 0 {
		goto P
	}
	aq = base.B2i32(4 < uint32(q))
Q:
	if aq != 0 {
		goto R
	}
	ar = 1
S:
	if ar != 0 {
		goto T
	}
U:
	bT = m.G1
	if bT == 0 {
		goto V
	}
	v = e
	w = b
	x = K
	y = q
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
X:
	bZ = m.G1
	if bZ == 0 {
		goto Y
	}
	av = v
	aw = w
	ax = x
	ay = y
Z:
	b0 = m.G1
	if b0 == 0 {
		goto aa
	}
	R = d
ab:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
ad:
	b4 = m.G1
	if b4 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = aE
	f = aI
	s = aF
	S = aG
	t = aH
	goto e
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = o
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	m.StepsLeft = c
	return 0
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	g = aP
	goto g
h:
	p = S
	goto i
j:
	if p != 0 {
		v = f
		w = s
		x = p
		y = t
		goto b
	}
	if d&3 != 0 {
		v = f
		w = s
		x = p
		y = t
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&31 != 12 {
		v = f
		w = s
		x = p
		y = t
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = T & -2
	L = U
	u = U
	h = T
	goto k
l:
	B = L
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B == 17924852 {
		W = B
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if N != 0 {
		B = N
		goto af
	}
	O = N
	goto m
n:
	m.StepsLeft = c - 1
	Fn4019(m, u, 17924852)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		i = d
		j = f
		k = O
		l = u
		n = h
		o = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	X = d + 20
	if h&1 == 0 {
		goto ag
	}
	Y = X
ah:
	b = Y
	C = base.B2i32(f&1 == 0)
	goto s
ag:
	P = *(*int32)(unsafe.Add(a, uint32(X)))
	if P == 0 {
		av = f
		aw = P
		ax = u
		ay = h
		goto Z
	}
	Y = P
	goto ah
t:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(g == 1) != 0 {
		goto ai
	}
	af = f
aj:
	e = af
	goto u
ai:
	a0 = m.G1
	if a0 == 2 {
		goto ak
	}
	D = f
al:
	a7 = m.G1
	a8 = m.G1
	if a8 == 2 {
		goto am
	}
	Z = 0
an:
	if base.B2i32(a7 == 0)|base.B2i32(Z == 0) != 0 {
		goto ao
	}
	ab = D
ap:
	bh = m.G1
	if bh == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = 1
	bs = m.G1
	if bs == ae {
		i = d
		j = f
		k = b
		l = C
		n = h
		o = ae
		goto a
	}
	af = ad
	goto aj
ak:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	D = a6
	goto al
ar:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = aa
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + ac
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = D
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + ac
	ad = 0
	goto c
am:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	Z = be
	goto an
ao:
	aa = 0
	m.StepsLeft = c - 1
	bf = Fn5926(m, D, aa)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto ar
	}
	ab = bf
	goto ap
aq:
	ad = ab
	goto c
v:
	E = C
	goto w
x:
	if E != 0 {
		aj = E
		ak = h
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = base.B2i32(ag != bv)
	G = ag
	goto y
z:
	ah = bw
	goto A
B:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 2) != 0 {
		goto as
	}
at:
	bz = m.G1
	if bz != 0 {
		goto au
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = bA
av:
	H = ai
	goto C
as:
	Q = 1
	m.StepsLeft = c - 1
	Fn1428(m, b, 0, Q, Q)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == Q {
		i = d
		j = e
		k = b
		l = F
		n = G
		o = 2
		goto a
	}
	goto at
au:
	ai = G
	goto av
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 1
	bC = e | 144
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bC)
	m.StepsLeft = c
	return d
F:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = base.B2i32(65535 < uint32(e))
	q = bE - bF
	goto G
H:
	if I != 0 {
		K = I
		goto O
	}
	J = base.B2i32(2 < uint32(q))
	goto I
J:
	al = bH
	goto K
L:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 3) != 0 {
		goto aw
	}
ax:
	goto M
aw:
	am = 3
	an = 1
	m.StepsLeft = c - 1
	Fn1428(m, b, 0, am, an)
	a = m.M
	c = m.StepsLeft
	bJ = m.G1
	if bJ == an {
		i = d
		j = e
		k = b
		l = J
		n = q
		o = am
		goto a
	}
	goto ax
N:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 1
	bL = 220
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = 8
	bN = (e<<(uint(ap)%32) | int32(uint32(e)>>(uint(ap)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(bM))) = uint16(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO + 2
	m.StepsLeft = c
	return d
P:
	aq = K
	goto Q
R:
	ar = bP
	goto S
T:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 4) != 0 {
		goto ay
	}
az:
	goto U
ay:
	as = 1
	m.StepsLeft = c - 1
	Fn1428(m, b, 0, 5, as)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == as {
		i = d
		j = e
		k = b
		l = K
		n = q
		o = 4
		goto a
	}
	goto az
V:
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 1
	bU = 221
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = 16711935
	*(*int32)(unsafe.Add(a, uint32(bV))) = base.I32_rotr(e, int32(24))&au | base.I32_rotr(e&au, int32(8))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW + 4
	m.StepsLeft = c
	return d
W:
	m.StepsLeft = c - 1
	Fn4020(m, d, 16828834)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		i = d
		j = v
		k = w
		l = x
		n = y
		o = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	b1 = *(*int32)(unsafe.Add(a, _consts[8]))
	R = b1
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn3993(m, R, 16797831, 0)
	a = m.M
	c = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		i = R
		j = av
		k = aw
		l = ax
		n = ay
		o = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1493(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, az, aA, aB, aC, aD, r, aE, aF, aG, aH, aI, d, f, s, S int32
	var t, aJ, aK, aL, aM, aN, aO, aP, g, aQ, p, aR, aS, T, U, L int32
	var u, h, aT, B, N, O, aU, V, aV, aW, W, aX, X, P, Y, b int32
	var C, aY, aZ, a0, a1, a2, a3, a4, a5, a6, D, a7, a8, a9, ba, bb int32
	var bc, bd, be, Z, aa, bf, bg, ab, bh, bi, bj, bk, bl, bm, ac, bn int32
	var bo, bp, bq, br, ad, ae, bs, af, e, bt, E, bu, ag, bv, F, G int32
	var bw, ah, bx, Q, by, bz, bA, ai, H, bB, bC, aj, ak, bD, bE, bF int32
	var I, q, bG, J, bH, al, bI, am, an, bJ, bK, ao, bL, bM, ap, bN int32
	var bO, K, bP, bQ, aq, ar, bR, as, bS, bT, at, bU, bV, au, bW, v int32
	var w, x, y, bX, bY, bZ, av, aw, ax, ay, b0, b1, R, b2, b3, b4 int32
	var i, j, k, l, n, o, b5, b6, b7, b8, b9, ca, z, cb, cc, cd int32
	A = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	d = l0
	f = l1
	s = A
	S = A
	t = A
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	g = A
g:
	aQ = m.G1
	if aQ != 0 {
		goto h
	}
	p = base.B2i32(d == 0)
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	L = s
	u = p
	h = t
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	O = L
m:
	aU = m.G1
	V = 0
	if base.B2i32(aU == V)|base.B2i32(g == V) != 0 {
		goto n
	}
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	W = O
q:
	aX = m.G1
	if aX == 0 {
		goto r
	}
	b = W
	C = u
s:
	aY = m.G1
	if aY|C != 0 {
		goto t
	}
	e = f >> 1
u:
	bt = m.G1
	if bt != 0 {
		goto v
	}
	E = base.B2i32(15 < uint32(e))
w:
	bu = m.G1
	if bu == 0 {
		goto x
	}
	F = E
	G = h
y:
	bw = m.G1
	if F != 0 {
		goto z
	}
	ah = 1
A:
	if ah != 0 {
		goto B
	}
	H = G
C:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	aj = F
	ak = H
E:
	bD = m.G1
	if bD == 0 {
		goto F
	}
	I = aj
	q = ak
G:
	bG = m.G1
	if bG == 0 {
		goto H
	}
	J = I
I:
	bH = m.G1
	if J != 0 {
		goto J
	}
	al = 1
K:
	if al != 0 {
		goto L
	}
M:
	bK = m.G1
	if bK == 0 {
		goto N
	}
	K = J
O:
	bP = m.G1
	bQ = m.G1
	if bQ != 0 {
		goto P
	}
	aq = base.B2i32(4 < uint32(q))
Q:
	if aq != 0 {
		goto R
	}
	ar = 1
S:
	if ar != 0 {
		goto T
	}
U:
	bT = m.G1
	if bT == 0 {
		goto V
	}
	v = e
	w = b
	x = K
	y = q
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
X:
	bZ = m.G1
	if bZ == 0 {
		goto Y
	}
	av = v
	aw = w
	ax = x
	ay = y
Z:
	b0 = m.G1
	if b0 == 0 {
		goto aa
	}
	R = d
ab:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
ad:
	b4 = m.G1
	if b4 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = aE
	f = aI
	s = aF
	S = aG
	t = aH
	goto e
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = o
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	m.StepsLeft = c
	return 0
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	g = aP
	goto g
h:
	p = S
	goto i
j:
	if p != 0 {
		v = f
		w = s
		x = p
		y = t
		goto b
	}
	if d&3 != 0 {
		v = f
		w = s
		x = p
		y = t
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&31 != 12 {
		v = f
		w = s
		x = p
		y = t
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = T & -2
	L = U
	u = U
	h = T
	goto k
l:
	B = L
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B == 17924852 {
		W = B
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if N != 0 {
		B = N
		goto af
	}
	O = N
	goto m
n:
	m.StepsLeft = c - 1
	Fn4019(m, u, 17924852)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		i = d
		j = f
		k = O
		l = u
		n = h
		o = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	X = d + 20
	if h&1 == 0 {
		goto ag
	}
	Y = X
ah:
	b = Y
	C = base.B2i32(f&1 == 0)
	goto s
ag:
	P = *(*int32)(unsafe.Add(a, uint32(X)))
	if P == 0 {
		av = f
		aw = P
		ax = u
		ay = h
		goto Z
	}
	Y = P
	goto ah
t:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(g == 1) != 0 {
		goto ai
	}
	af = f
aj:
	e = af
	goto u
ai:
	a0 = m.G1
	if a0 == 2 {
		goto ak
	}
	D = f
al:
	a7 = m.G1
	a8 = m.G1
	if a8 == 2 {
		goto am
	}
	Z = 0
an:
	if base.B2i32(a7 == 0)|base.B2i32(Z == 0) != 0 {
		goto ao
	}
	ab = D
ap:
	bh = m.G1
	if bh == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = 1
	bs = m.G1
	if bs == ae {
		i = d
		j = f
		k = b
		l = C
		n = h
		o = ae
		goto a
	}
	af = ad
	goto aj
ak:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	D = a6
	goto al
ar:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = aa
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + ac
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = D
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + ac
	ad = 0
	goto c
am:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	Z = be
	goto an
ao:
	aa = 0
	m.StepsLeft = c - 1
	bf = Fn5926(m, D, aa)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto ar
	}
	ab = bf
	goto ap
aq:
	ad = ab
	goto c
v:
	E = C
	goto w
x:
	if E != 0 {
		aj = E
		ak = h
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = base.B2i32(ag != bv)
	G = ag
	goto y
z:
	ah = bw
	goto A
B:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 2) != 0 {
		goto as
	}
at:
	bz = m.G1
	if bz != 0 {
		goto au
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = bA
av:
	H = ai
	goto C
as:
	Q = 1
	m.StepsLeft = c - 1
	Fn1428(m, b, 0, Q, Q)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == Q {
		i = d
		j = e
		k = b
		l = F
		n = G
		o = 2
		goto a
	}
	goto at
au:
	ai = G
	goto av
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 1
	bC = e | 128
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bC)
	m.StepsLeft = c
	return d
F:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = base.B2i32(65535 < uint32(e))
	q = bE - bF
	goto G
H:
	if I != 0 {
		K = I
		goto O
	}
	J = base.B2i32(2 < uint32(q))
	goto I
J:
	al = bH
	goto K
L:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 3) != 0 {
		goto aw
	}
ax:
	goto M
aw:
	am = 3
	an = 1
	m.StepsLeft = c - 1
	Fn1428(m, b, 0, am, an)
	a = m.M
	c = m.StepsLeft
	bJ = m.G1
	if bJ == an {
		i = d
		j = e
		k = b
		l = J
		n = q
		o = am
		goto a
	}
	goto ax
N:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 1
	bL = 222
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = 8
	bN = (e<<(uint(ap)%32) | int32(uint32(e)>>(uint(ap)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(bM))) = uint16(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO + 2
	m.StepsLeft = c
	return d
P:
	aq = K
	goto Q
R:
	ar = bP
	goto S
T:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 4) != 0 {
		goto ay
	}
az:
	goto U
ay:
	as = 1
	m.StepsLeft = c - 1
	Fn1428(m, b, 0, 5, as)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == as {
		i = d
		j = e
		k = b
		l = K
		n = q
		o = 4
		goto a
	}
	goto az
V:
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 1
	bU = 223
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = 16711935
	*(*int32)(unsafe.Add(a, uint32(bV))) = base.I32_rotr(e, int32(24))&au | base.I32_rotr(e&au, int32(8))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW + 4
	m.StepsLeft = c
	return d
W:
	m.StepsLeft = c - 1
	Fn4020(m, d, 16828834)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		i = d
		j = v
		k = w
		l = x
		n = y
		o = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	b1 = *(*int32)(unsafe.Add(a, _consts[8]))
	R = b1
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn3993(m, R, 16797831, 0)
	a = m.M
	c = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		i = R
		j = av
		k = aw
		l = ax
		n = ay
		o = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aL, aM, aN, aO, aP, s, aQ, aR, aS, aT, aU, aV, h, d, g int32
	var am, x, y, aW, aX, aY, aZ, a0, a1, a2, i, a3, t, a4, a5, an int32
	var ao, aa, O, e, a6, P, ab, ac, a7, ap, a8, a9, j, ba, aq, Q int32
	var bb, ar, bc, R, f, bd, be, bf, bg, bh, bi, bj, bk, S, bl, bm int32
	var bn, bo, bp, bq, br, bs, as, bt, bu, z, bv, at, bw, bx, A, by int32
	var bz, bA, bB, bC, au, bD, bE, bF, bG, bH, av, aw, bI, c, bJ, bK int32
	var bL, ax, bM, bN, ay, az, bO, aA, aB, T, B, ad, bP, U, ae, af int32
	var bQ, bR, bS, aC, bT, aD, V, bU, C, W, bV, bW, bX, bY, bZ, D int32
	var E, u, F, G, H, b0, b1, b2, aE, ag, ah, ai, aj, ak, b3, b4 int32
	var X, b5, b6, b7, Y, I, v, J, K, L, b8, b9, Z, ca, cb, cc int32
	var aF, aG, aH, aI, aJ, aK, cd, ce, al, cf, cg, ch, k, l, n, o int32
	var p, q, r, ci, cj, ck, cl, cm, cn, w, co, cp, cq int32
	N = 0
	aL = m.G1
	if aL == 2 {
		goto e
	}
	h = l0
	d = l1
	g = l2
	am = N
	x = N
	y = N
f:
	aW = m.G1
	if aW == 2 {
		goto g
	}
	i = N
h:
	a3 = m.G1
	if a3 != 0 {
		goto i
	}
	t = base.B2i32(g == 0)
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	aa = t
	O = x
	e = y
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	ac = aa
n:
	a7 = m.G1
	ap = 0
	if base.B2i32(a7 == ap)|base.B2i32(i == ap) != 0 {
		goto o
	}
p:
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
	j = ac
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
	R = g
	f = O
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	c = R
v:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	ax = h
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	T = ax
	B = d
	ad = j
z:
	bP = m.G1
	if bP == 0 {
		goto A
	}
	af = ad
B:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	bS = m.G1
	if bS == 0 {
		goto E
	}
	aC = af
F:
	bT = m.G1
	if bT == 0 {
		goto G
	}
	D = T
	E = B
	u = c
	F = aC
	G = f
	H = e
b:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
I:
	b2 = m.G1
	if b2 == 0 {
		goto J
	}
	aE = D
	ag = E
	ah = u
	ai = F
	aj = G
	ak = H
K:
	b3 = m.G1
	if b3 == 0 {
		goto L
	}
	X = aE
M:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 5) != 0 {
		goto N
	}
O:
	b7 = m.G1
	if b7 == 0 {
		goto P
	}
	Y = X
	I = ag
	v = ah
	J = ai
	K = aj
	L = ak
c:
	b8 = m.G1
	if b8 == 0 {
		goto Q
	}
	Z = Y
R:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(i == 6) != 0 {
		goto S
	}
T:
	cc = m.G1
	if cc == 0 {
		goto U
	}
	aF = Z
	aG = I
	aH = v
	aI = J
	aJ = K
	aK = L
V:
	cd = m.G1
	if cd == 0 {
		goto W
	}
	al = aF
X:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(i == 7) != 0 {
		goto Y
	}
Z:
	ch = m.G1
	if ch == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 24
	aP = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = aQ
	d = aV
	g = aR
	am = aS
	x = aT
	y = aU
	goto f
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = r
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = q
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
	m.StepsLeft = b
	return 0
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	i = a2
	goto h
i:
	t = am
	goto j
k:
	if t != 0 {
		D = h
		E = d
		u = g
		F = t
		G = x
		H = y
		goto b
	}
	if g&3 != 0 {
		D = h
		E = d
		u = g
		F = t
		G = x
		H = y
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a5&31 != 12 {
		D = h
		E = d
		u = g
		F = t
		G = x
		H = y
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ao = an & -2
	aa = ao
	O = ao
	e = an
	goto l
m:
	P = aa
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 17924916 {
		j = P
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(P)+52))
	if ab != 0 {
		P = ab
		goto ab
	}
	ac = ab
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, O, 17924916)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		k = h
		l = d
		n = g
		o = ac
		p = O
		q = e
		r = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aq = g + 20
	if e&1 == 0 {
		goto ac
	}
	ar = aq
ad:
	bc = *(*int32)(unsafe.Add(a, _consts[25]))
	R = bc
	f = ar
	goto t
ac:
	Q = *(*int32)(unsafe.Add(a, uint32(aq)))
	bb = base.B2i32(Q == 0)
	if Q == 0 {
		aE = h
		ag = d
		ah = bb
		ai = j
		aj = Q
		ak = e
		goto K
	}
	ar = Q
	goto ad
u:
	be = m.G1
	if be == 2 {
		goto ae
	}
	S = R
af:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto ag
	}
	as = 0
ah:
	if base.B2i32(bl == 0)|base.B2i32(as == 0) != 0 {
		goto ai
	}
	z = S
aj:
	bv = m.G1
	if bv == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = 1
	bI = m.G1
	if bI == aw {
		k = h
		l = d
		n = R
		o = j
		p = f
		q = e
		r = aw
		goto a
	}
	c = av
	goto v
ae:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	S = bk
	goto af
al:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + au
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = S
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + au
	av = 0
	goto d
ag:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	as = bs
	goto ah
ai:
	m.StepsLeft = b - 1
	bt = Fn4473(m, S, 396, 17924980)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto al
	}
	z = bt
	goto aj
ak:
	at = z + 20
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if bw&1 == 0 {
		goto am
	}
	A = at
an:
	m.StepsLeft = b - 1
	Fn1414(m, A)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(A)+356)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(A)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(A)+352)) = z
	av = z
	goto d
am:
	bx = *(*int32)(unsafe.Add(a, uint32(at)))
	A = bx
	goto an
w:
	m.StepsLeft = b - 1
	bK = Fn1534(m, h, d, c)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		k = h
		l = d
		n = c
		o = j
		p = f
		q = e
		r = 2
		goto a
	}
	ax = bK
	goto x
y:
	bN = base.B2i32(c == 0)
	if c == 0 {
		Y = bN
		I = d
		v = c
		J = j
		K = f
		L = e
		goto c
	}
	ay = c & 3
	if ay != 0 {
		Y = ay
		I = d
		v = c
		J = j
		K = f
		L = e
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = base.B2i32(az&31 != 12)
	if az&31 != 12 {
		Y = bO
		I = d
		v = c
		J = j
		K = f
		L = e
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = aA & -2
	T = aB
	B = aA
	ad = aB
	goto z
A:
	U = ad
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 17924980 {
		aC = U
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(U)+52))
	if ae != 0 {
		U = ae
		goto ao
	}
	af = ae
	goto B
C:
	m.StepsLeft = b - 1
	Fn4019(m, T, 17924980)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		k = T
		l = B
		n = c
		o = af
		p = f
		q = e
		r = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aD = c + 20
	if B&1 == 0 {
		goto ap
	}
	C = aD
aq:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if W != 0 {
		goto ar
	}
as:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(C)+392)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	bY = bW&239 | bX<<4
	*(*uint8)(unsafe.Add(a, uint32(C)+392)) = uint8(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+388)) = bZ
	m.StepsLeft = b
	return c
ap:
	V = *(*int32)(unsafe.Add(a, uint32(aD)))
	bU = base.B2i32(V == 0)
	if V == 0 {
		aF = bU
		aG = B
		aH = c
		aI = V
		aJ = f
		aK = e
		goto V
	}
	C = V
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(C)+372)) = W
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bV + 1
	goto as
H:
	m.StepsLeft = b - 1
	Fn4020(m, u, 16778620)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		k = D
		l = E
		n = u
		o = F
		p = G
		q = H
		r = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	b4 = *(*int32)(unsafe.Add(a, _consts[8]))
	X = b4
	goto M
N:
	m.StepsLeft = b - 1
	Fn3993(m, X, 16797618, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		k = X
		l = ag
		n = ah
		o = ai
		p = aj
		q = ak
		r = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	b9 = *(*int32)(unsafe.Add(a, _consts[26]))
	Z = b9
	goto R
S:
	m.StepsLeft = b - 1
	Fn4020(m, v, Z)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		k = Z
		l = I
		n = v
		o = J
		p = K
		q = L
		r = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ce = *(*int32)(unsafe.Add(a, _consts[8]))
	al = ce
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3993(m, al, 16797801, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		k = al
		l = aG
		n = aH
		o = aI
		p = aJ
		q = aK
		r = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1642(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aL, aM, aN, aO, aP, x, aQ, aR, aS, aT, d, c, p, ac, aU int32
	var aV, aW, aX, aY, aZ, a0, e, a1, n, a2, a3, ad, ae, af, g, f int32
	var a4, L, ag, a5, ah, a6, a7, a8, ai, a9, y, ba, bb, N, q, aj int32
	var bc, bd, be, ak, bf, al, z, bg, bh, bi, bj, bk, bl, am, bm, bn int32
	var A, O, bo, bp, bq, br, bs, bt, bu, bv, an, bw, bx, ao, by, bz int32
	var bA, bB, bC, bD, bE, ap, bF, bG, bH, aq, bI, r, bJ, bK, B, bL int32
	var ar, bM, bN, bO, bP, bQ, P, bR, bS, bT, s, Q, as, bU, bV, bW int32
	var bX, bY, bZ, b0, at, b1, b2, R, b3, au, b4, b5, av, b6, b7, b8 int32
	var b9, ca, cb, cc, S, cd, ce, cf, aw, cg, T, ch, o, t, u, v int32
	var ci, cj, ck, U, C, D, E, cl, cm, cn, co, cp, cq, cr, cs, F int32
	var ct, cu, cv, cw, cx, cy, cz, V, cA, ax, cB, cC, G, cD, cE, ay int32
	var cF, az, cG, aA, aB, cH, cI, cJ, cK, cL, aC, cM, cN, cO, cP, cQ int32
	var aD, cR, H, cS, cT, cU, W, X, Y, Z, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, I, c3, c4, c5, c6, c7, c8, c9, aa, da, aE, db, dc, J int32
	var dd, de, aF, df, aG, dg, aH, aI, dh, di, dj, dk, dl, aJ, dm, dn int32
	var do, dp, dq, aK, dr, ab, ds, dt, du, h, i, j, k, l, dv, dw int32
	var dx, dy, dz, dA, K, dB, dC, dD int32
	w = 0
	aL = m.G1
	if aL == 2 {
		goto i
	}
	d = l0
	c = l1
	p = w
	ac = w
j:
	aU = m.G1
	if aU == 2 {
		goto k
	}
	e = w
l:
	a1 = m.G1
	if a1 != 0 {
		goto m
	}
	n = base.B2i32(d == 0)
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	af = w
	g = p
	f = n
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
r:
	a5 = m.G1
	ah = 0
	if base.B2i32(a5 == ah)|base.B2i32(e == ah) != 0 {
		goto s
	}
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
v:
	a8 = m.G1
	if a8 != 0 {
		goto w
	}
	ai = d + 20
	if g&1 == 0 {
		goto x
	}
	y = ai
y:
	ba = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+52)))
	if bb&2 != 0 {
		U = y
		C = c
		D = g
		E = f
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if N == 0 {
		W = N
		X = c
		Y = g
		Z = f
		goto A
	}
	q = N
	aj = base.B2i32(c&1 == 0)
B:
	bc = m.G1
	if aj|bc != 0 {
		goto C
	}
	z = c >> 1
D:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	r = q
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
	B = z
H:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	T = r
J:
	ch = m.G1
	if ch == 0 {
		goto K
	}
	o = T
	t = B
	u = g
	v = f
b:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
M:
	ck = m.G1
	if ck == 0 {
		goto N
	}
	U = o
	C = t
	D = u
	E = v
z:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
	H = U
P:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	cU = m.G1
	if cU == 0 {
		goto S
	}
	W = H
	X = C
	Y = D
	Z = E
A:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 7) != 0 {
		goto T
	}
	ab = W
U:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 8) != 0 {
		goto V
	}
W:
	du = m.G1
	if du == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d = aQ
	c = aR
	p = aT
	ac = aS
	goto j
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = l
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = j
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 16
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
	e = a0
	goto l
m:
	n = ac
	goto n
o:
	if n != 0 {
		o = d
		t = c
		u = p
		v = n
		goto b
	}
	if d&3 != 0 {
		o = d
		t = c
		u = p
		v = n
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a3&31 != 12 {
		o = d
		t = c
		u = p
		v = n
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = ad & -2
	af = ae
	g = ad
	f = ae
	goto p
q:
	L = af
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 17925240 {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if ag != 0 {
		L = ag
		goto Y
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17925240)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		h = d
		i = c
		j = g
		k = f
		l = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	q = d
	aj = f
	goto B
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	y = a9
	goto y
C:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(e == 1) != 0 {
		goto Z
	}
	al = c
aa:
	z = al
	goto D
Z:
	m.StepsLeft = b - 1
	be = Fn5901(m, c)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bf = m.G1
	if bf == ak {
		h = q
		i = c
		j = g
		k = f
		l = ak
		goto a
	}
	al = be
	goto aa
E:
	bh = m.G1
	if bh == 2 {
		goto ab
	}
	A = q
	O = z
ac:
	bo = m.G1
	bp = m.G1
	if bp == 2 {
		goto ad
	}
	an = 0
ae:
	if base.B2i32(bo == 0)|base.B2i32(an == 0) != 0 {
		goto af
	}
	ao = A
ag:
	by = m.G1
	if by == 0 {
		aq = ao
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bI = m.G1
	if bI == 1 {
		h = q
		i = z
		j = g
		k = f
		l = 2
		goto a
	}
	r = aq
	goto F
ab:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(am)))
	bn = *(*int32)(unsafe.Add(a, uint32(am)+4))
	A = bm
	O = bn
	goto ac
ah:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = A
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = O
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	aq = 0
	goto c
ad:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	an = bv
	goto ae
af:
	m.StepsLeft = b - 1
	bw = Fn1733(m, A, O)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto ah
	}
	ao = bw
	goto ag
G:
	if r != 0 {
		bK = *(*int32)(unsafe.Add(a, _consts[4]))
		B = bK
		goto H
	}
	m.StepsLeft = b
	return 2
I:
	ar = 0
	bM = m.G1
	if bM == 2 {
		goto ai
	}
	s = r
	Q = B
	as = ar
aj:
	bU = m.G1
	if bU == 2 {
		goto ak
	}
	at = ar
al:
	b1 = m.G1
	if b1 == 0 {
		goto am
	}
	R = as
an:
	b3 = m.G1
	au = 0
	if base.B2i32(b3 == au)|base.B2i32(at == au) != 0 {
		goto ao
	}
	av = s
ap:
	b6 = m.G1
	if b6 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cg = m.G1
	if cg == 1 {
		h = r
		i = B
		j = g
		k = f
		l = 3
		goto a
	}
	T = aw
	goto J
ai:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	bS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	s = bR
	Q = bS
	as = bT
	goto aj
ar:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(S))) = s
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	aw = 0
	goto d
ak:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	at = b0
	goto al
am:
	m.StepsLeft = b - 1
	b2 = Fn9840(m, s)
	a = m.M
	b = m.StepsLeft
	R = b2
	goto an
ao:
	m.StepsLeft = b - 1
	b4 = Fn7681(m, s, R, Q)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ar
	}
	av = b4
	goto ap
aq:
	aw = av
	goto d
K:
	m.StepsLeft = b
	return T
L:
	m.StepsLeft = b - 1
	Fn4020(m, o, 16793025)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = o
		i = t
		j = u
		k = v
		l = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cm = m.G1
	if cm == 2 {
		goto as
	}
	F = 16839278
at:
	ct = m.G1
	if ct == 2 {
		goto au
	}
	V = 0
av:
	cA = m.G1
	ax = 0
	if base.B2i32(cA == ax)|base.B2i32(V == ax) != 0 {
		goto aw
	}
	G = F
ax:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(V == 1) != 0 {
		goto ay
	}
	az = G
az:
	cG = m.G1
	if cG == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cR = m.G1
	if cR == 1 {
		h = U
		i = C
		j = D
		k = E
		l = 5
		goto a
	}
	H = aD
	goto P
as:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	F = cs
	goto at
f:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aB
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aC
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aA
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + aC
	aD = 0
	goto e
au:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	V = cz
	goto av
aw:
	m.StepsLeft = b - 1
	cB = Fn7547(m, F)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		aA = F
		aB = 0
		goto f
	}
	G = cB
	goto ax
ay:
	m.StepsLeft = b - 1
	cE = Fn8435(m, G)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cF = m.G1
	if cF == ay {
		aA = G
		aB = ay
		goto f
	}
	az = cE
	goto az
aA:
	aD = az
	goto e
Q:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16873724, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		h = H
		i = C
		j = D
		k = E
		l = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cW = m.G1
	if cW == 2 {
		goto aB
	}
	I = 16839278
aC:
	c3 = m.G1
	if c3 == 2 {
		goto aD
	}
	aa = 0
aE:
	da = m.G1
	aE = 0
	if base.B2i32(da == aE)|base.B2i32(aa == aE) != 0 {
		goto aF
	}
	J = I
aG:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(aa == 1) != 0 {
		goto aH
	}
	aG = J
aI:
	dg = m.G1
	if dg == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dr = m.G1
	if dr == 1 {
		h = W
		i = X
		j = Y
		k = Z
		l = 7
		goto a
	}
	ab = aK
	goto U
aB:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	I = c2
	goto aC
h:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aI
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	aJ = 4
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + aJ
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = aH
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + aJ
	aK = 0
	goto g
aD:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aa = c9
	goto aE
aF:
	m.StepsLeft = b - 1
	db = Fn7547(m, I)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		aH = I
		aI = 0
		goto h
	}
	J = db
	goto aG
aH:
	m.StepsLeft = b - 1
	de = Fn8435(m, J)
	a = m.M
	b = m.StepsLeft
	aF = 1
	df = m.G1
	if df == aF {
		aH = J
		aI = aF
		goto h
	}
	aG = de
	goto aI
aJ:
	aK = aG
	goto g
V:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16792079, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		h = ab
		i = X
		j = Y
		k = Z
		l = 8
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1652(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bC, bD, bE, bF, bG, h, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, L, W, X, Y, Z, aa, ab, ac, av, ad, bR, bS, bT, bU, bV int32
	var bW, bX, e, bY, aR, G, bZ, b0, b1, b2, b3, N, b4, b5, b6, b7 int32
	var b8, aS, aT, aU, aw, ae, b9, ca, cb, cc, cd, ce, cf, af, cg, ch int32
	var aV, ci, cj, O, ag, ah, ck, aW, cl, aX, cm, cn, ax, co, ai, cp int32
	var aY, aj, cq, cr, aZ, cs, P, ct, a0, a1, ay, az, cu, cv, cw, a2 int32
	var cx, a3, cy, aA, aB, aC, aD, cz, cA, cB, cC, cD, cE, Q, cF, cG int32
	var cH, a4, cI, d, cJ, cK, a5, cL, aE, cM, aF, cN, a6, aG, D, ak int32
	var w, x, y, z, aH, cO, a7, cP, cQ, cR, cS, cT, cU, cV, a8, cW int32
	var cX, cY, cZ, c0, c1, c2, a9, c3, c4, al, c5, ba, c6, c7, aI, c8 int32
	var c9, da, db, dc, dd, bb, de, df, dg, dh, di, bc, dj, f, dk, A int32
	var dl, dm, R, dn, bd, do, dp, dq, aJ, dr, E, ds, be, dt, du, B int32
	var dv, bf, bg, bh, bi, i, bj, dw, bk, bl, bm, bn, C, c, bo, bp int32
	var F, v, dx, bq, aK, H, dy, br, dz, dA, bs, bt, bu, I, J, dB int32
	var dC, dD, am, dE, aL, dF, dG, dH, dI, dJ, bv, dK, dL, bw, bx, dM int32
	var dN, dO, dP, dQ, dR, dS, by, dT, dU, aM, bz, aN, aO, dV, bA, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, bB, d4, d5, d6, d7, d8, d9, ea, S int32
	var eb, ec, T, an, aP, K, ed, ee, ef, ao, U, eg, eh, ei, aQ, ej int32
	var ap, V, aq, ar, as, at, au, ek, el, em, en, j, k, l, n, o int32
	var p, q, r, s, t, eo, ep, eq, er, es, et, u, eu, ev, ew int32
	g = 0
	bC = m.G1
	if bC == 2 {
		goto i
	}
	L = l0
	W = g
	X = g
	Y = g
	Z = g
	aa = g
	ab = g
	ac = g
	av = g
	ad = g
j:
	bR = m.G1
	if bR == 2 {
		goto k
	}
	e = g
l:
	bY = m.G1
	aR = 0
	if base.B2i32(bY == aR)|base.B2i32(e == aR) != 0 {
		goto m
	}
	d = av
n:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	aE = ab
p:
	cM = m.G1
	if cM != 0 {
		goto q
	}
	aF = base.B2i32(aE == 2)
r:
	cN = m.G1
	if cN == 0 {
		goto s
	}
	a6 = X
t:
	aG = aF
	D = a6
	ak = Y
	w = Z
	x = aa
	y = aE
	z = ac
	aH = ad
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
	f = aH
w:
	dk = m.G1
	if dk != 0 {
		goto x
	}
	A = base.B2i32(D != 2)
y:
	dl = m.G1
	if dl == 0 {
		goto z
	}
	R = ak
A:
	dn = m.G1
	if R != 0 {
		goto B
	}
	bd = 1
C:
	if bd != 0 {
		goto D
	}
	E = R
E:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	B = D
G:
	dv = m.G1
	if dv == 0 {
		goto H
	}
	bh = A
I:
	bi = bh
	i = B
	bj = E
J:
	dw = m.G1
	if dw == 0 {
		goto K
	}
	bl = bi
	bm = bj
	bn = z
L:
	C = bl
	c = bm
	bo = w
	bp = x
	F = y
	v = bn
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = m.G1
	if dx == 0 {
		goto N
	}
	aK = bo
	H = bp
O:
	dy = m.G1
	if dy == 0 {
		goto P
	}
	I = aK
	J = H
Q:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
	am = C
S:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 7) != 0 {
		goto V
	}
	S = F
W:
	eb = m.G1
	if eb == 0 {
		goto X
	}
	T = am
	an = I
	aP = J
	K = S
d:
	ed = m.G1
	if ed == 0 {
		goto Y
	}
	ao = an
	U = aP
Z:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(e == 8) != 0 {
		goto aa
	}
	aQ = ao
ab:
	ej = m.G1
	if ej == 0 {
		goto ac
	}
	ap = T
	V = i
	aq = c
	ar = aQ
	as = U
	at = K
	au = v
b:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(e == 9) != 0 {
		goto ad
	}
ae:
	em = m.G1
	if em == 0 {
		goto af
	}
e:
	en = m.G1
	if en == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 40
	bG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = bH
	W = bQ
	X = bI
	Y = bJ
	Z = bK
	aa = bL
	ab = bM
	ac = bN
	av = bO
	ad = bP
	goto j
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = t
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = s
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 40
	m.StepsLeft = b
	return 0
k:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	e = bX
	goto l
m:
	G = 0
	bZ = m.G1
	if bZ == 2 {
		goto ah
	}
	aS = G
	aT = G
	aU = G
	aw = G
	ae = G
ai:
	b9 = m.G1
	if b9 == 2 {
		goto aj
	}
	af = G
ak:
	cg = m.G1
	if cg == 0 {
		goto al
	}
	O = aS
	ag = aT
	ah = aU
am:
	ck = m.G1
	if ag != 0 {
		goto an
	}
	aW = 1
ao:
	if aW != 0 {
		goto ap
	}
	ai = O
aq:
	cp = m.G1
	if cp == 0 {
		goto ar
	}
	aj = ag
as:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(af == 1) != 0 {
		goto at
	}
	P = ai
au:
	ct = m.G1
	if ct == 0 {
		goto av
	}
	ay = aj
	az = ae
aw:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(af == 2) != 0 {
		goto ax
	}
	a2 = aw
ay:
	cx = m.G1
	if cx == 0 {
		goto az
	}
aA:
	a3 = P
aB:
	cy = m.G1
	if cy == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cI = m.G1
	if cI == 1 {
		j = W
		k = X
		l = Y
		n = Z
		o = aa
		p = ab
		q = ac
		r = av
		s = ad
		t = 0
		goto a
	}
	d = a4
	goto n
ah:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 20
	b3 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(N)))
	b5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	aS = b4
	aT = b5
	aU = b6
	aw = b8
	ae = b7
	goto ai
c:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aD
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aA
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aw
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	a4 = 0
	goto f
aj:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	af = cf
	goto ak
al:
	ch = m.G0
	aV = ch - 16
	m.G0 = aV
	ci = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	cj = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	O = ci
	ag = base.B2i32(cj == 0)
	ah = aV
	goto am
an:
	aW = ck
	goto ao
ap:
	cl = m.G1
	aX = 0
	if base.B2i32(cl == aX)|base.B2i32(af == aX) != 0 {
		goto aD
	}
	ax = O
aE:
	co = m.G1
	if co == 0 {
		a3 = ax
		goto aB
	}
	ai = ax
	goto aq
aD:
	m.StepsLeft = b - 1
	cm = Fn4463(m, O, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aA = O
		aB = ag
		aC = ae
		aD = 0
		goto c
	}
	ax = cm
	goto aE
ar:
	aY = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aY
	aj = aY
	goto as
at:
	m.StepsLeft = b - 1
	cr = Fn4462(m, aj, ai, 7, 24)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cs = m.G1
	if cs == aZ {
		aA = ai
		aB = aj
		aC = ae
		aD = aZ
		goto c
	}
	P = cr
	goto au
av:
	a0 = P + 20
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = P + 12
	*(*int64)(unsafe.Add(a, uint32(a1))) = 0
	ay = a0
	az = a1
	goto aw
ax:
	m.StepsLeft = b - 1
	cv = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		aA = P
		aB = ay
		aC = az
		aD = 2
		goto c
	}
	a2 = cv
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2
	goto aA
aC:
	m.G0 = ah + 16
	a4 = a3
	goto f
o:
	m.StepsLeft = b - 1
	cK = Fn1638(m, L)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cL = m.G1
	if cL == a5 {
		j = W
		k = X
		l = Y
		n = Z
		o = aa
		p = ab
		q = ac
		r = d
		s = ad
		t = a5
		goto a
	}
	aE = cK
	goto p
q:
	aF = W
	goto r
s:
	if aF != 0 {
		goto e
	}
	a6 = 2
	goto t
v:
	a7 = 0
	cP = m.G1
	if cP == 2 {
		goto aF
	}
	a8 = a7
aG:
	cW = m.G1
	if cW == 2 {
		goto aH
	}
	a9 = a7
aI:
	c3 = m.G1
	if c3 == 0 {
		goto aJ
	}
	al = a8
aK:
	c5 = m.G1
	ba = 0
	if base.B2i32(c5 == ba)|base.B2i32(a9 == ba) != 0 {
		goto aL
	}
	aI = al
aM:
	c8 = m.G1
	if c8 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dj = m.G1
	if dj == 1 {
		j = aG
		k = D
		l = ak
		n = w
		o = x
		p = y
		q = z
		r = d
		s = aH
		t = 2
		goto a
	}
	f = bc
	goto w
aF:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	a8 = cV
	goto aG
aO:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + bb
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = al
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + bb
	bc = 0
	goto g
aH:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a9 = c2
	goto aI
aJ:
	c4 = *(*int32)(unsafe.Add(a, _consts[28]))
	al = c4
	goto aK
aL:
	m.StepsLeft = b - 1
	c6 = Fn4463(m, al, 8, 40)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aO
	}
	aI = c6
	goto aM
aN:
	*(*int64)(unsafe.Add(a, uint32(aI+12))) = 2
	bc = aI
	goto g
x:
	A = aG
	goto y
z:
	if A != 0 {
		bi = A
		i = D
		bj = ak
		goto J
	}
	dm = *(*int32)(unsafe.Add(a, _consts[29]))
	R = dm
	goto A
B:
	bd = dn
	goto C
D:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 3) != 0 {
		goto aP
	}
	aJ = R
aQ:
	dr = m.G1
	if dr == 0 {
		goto aR
	}
aS:
	E = aJ
	goto E
aP:
	m.StepsLeft = b - 1
	dp = Fn7939(m, 16806819, 7)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		j = A
		k = D
		l = R
		n = w
		o = x
		p = y
		q = z
		r = d
		s = f
		t = 3
		goto a
	}
	aJ = dp
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, _consts[29])) = aJ
	goto aS
F:
	be = 0
	m.StepsLeft = b - 1
	dt = Fn8625(m, L, E, be, be)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		j = A
		k = D
		l = E
		n = w
		o = x
		p = y
		q = z
		r = d
		s = f
		t = 4
		goto a
	}
	B = dt
	goto G
H:
	if B == 0 {
		ap = A
		V = B
		aq = E
		ar = w
		as = x
		at = y
		au = z
		goto b
	}
	if B&3 != 0 {
		ap = A
		V = B
		aq = E
		ar = w
		as = x
		at = y
		au = z
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	bg = base.B2i32(bf&31 != 7)
	if bf&31 != 7 {
		ap = bg
		V = B
		aq = E
		ar = w
		as = x
		at = y
		au = z
		goto b
	}
	bh = bg
	goto I
K:
	bk = 0
	bl = i + 12
	bm = bk
	bn = bk
	goto L
N:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = bq & 8192
	H = bq
	goto O
P:
	if aK == 0 {
		goto aT
	}
	bs = base.B2i32(uint32(c) < uint32(int32(uint32(H)>>15)&127))
	if uint32(c) < uint32(int32(uint32(H)>>15)&127) {
		T = C
		an = C
		aP = bs
		K = F
		goto d
	}
	bt = C
	bu = bs
aU:
	I = bt
	J = bu
	goto Q
aT:
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	dz = base.B2i32(br <= c)
	if br <= c {
		bt = dz
		bu = H
		goto aU
	}
	dA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	T = C
	an = dA
	aP = H
	K = F
	goto d
R:
	m.StepsLeft = b - 1
	dC = Fn3077(m, d, f)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		j = C
		k = i
		l = c
		n = I
		o = J
		p = F
		q = v
		r = d
		s = f
		t = 5
		goto a
	}
	am = dC
	goto S
T:
	aL = 0
	dF = m.G1
	if dF == 2 {
		goto aV
	}
	bw = aL
	bx = aL
aW:
	dM = m.G1
	if dM == 2 {
		goto aX
	}
	by = aL
aY:
	dT = m.G1
	if dT == 0 {
		goto aZ
	}
	aN = bw
	aO = bx
a0:
	dV = m.G1
	bA = 0
	if base.B2i32(dV == bA)|base.B2i32(by == bA) != 0 {
		goto a1
	}
a2:
	dX = m.G1
	if dX == 0 {
		goto a3
	}
h:
	d7 = m.G1
	if d7 == 1 {
		j = am
		k = i
		l = c
		n = I
		o = J
		p = F
		q = v
		r = d
		s = f
		t = 6
		goto a
	}
	goto U
aV:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bv)))
	dL = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bw = dL
	bx = dK
	goto aW
a4:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aO
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aN
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 8
	goto h
aX:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	by = dS
	goto aY
aZ:
	dU = m.G0
	aM = dU - 16
	m.G0 = aM
	bz = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bz
	aN = bz
	aO = aM
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn8087(m, aN)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto a4
	}
	goto a2
a3:
	m.G0 = aO + 16
	goto h
V:
	m.StepsLeft = b - 1
	d9 = Fn1638(m, L)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		j = am
		k = i
		l = c
		n = I
		o = J
		p = F
		q = v
		r = d
		s = f
		t = 7
		goto a
	}
	S = d9
	goto W
X:
	ec = base.B2i32(S != 2)
	if S != 2 {
		aG = ec
		D = i
		ak = c
		w = I
		x = J
		y = S
		z = v
		aH = f
		goto u
	}
	goto e
Y:
	ee = *(*int32)(unsafe.Add(a, uint32(an+v)))
	m.StepsLeft = b - 1
	ef = Fn3087(m, K, c)
	a = m.M
	b = m.StepsLeft
	ao = ee
	U = ef
	goto Z
aa:
	m.StepsLeft = b - 1
	eh = Fn4775(m, f, ao, U)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		j = T
		k = i
		l = c
		n = ao
		o = U
		p = K
		q = v
		r = d
		s = f
		t = 8
		goto a
	}
	aQ = eh
	goto ab
ac:
	C = T
	c = c + 1
	bo = aQ
	bp = U
	F = K
	v = v + 4
	goto M
ad:
	m.StepsLeft = b - 1
	Fn3996(m, V, 7)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		j = ap
		k = V
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = d
		s = f
		t = 9
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b
	return d
}
func Fn1853(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, aa, ab, ac, ad, ae, h, af, ag, ah, ai, aj, ak, s, d, e int32
	var F, G, H, al, am, an, ao, ap, aq, ar, i, as, at, I, J, K int32
	var au, b, t, u, L, av, aw, ax, N, ay, az, aA, v, aB, O, aC int32
	var aD, P, aE, B, aF, f, aG, aH, aI, aJ, aK, aL, aM, aN, Q, w int32
	var aO, aP, aQ, aR, aS, aT, aU, x, aV, R, aW, aX, aY, aZ, a0, y int32
	var a1, a2, z, a3, a4, a5, C, a6, a7, S, a8, a9, T, U, V, W int32
	var D, ba, bb, A, bc, bd, be, k, l, bf, X, Y, Z, bg, n, o int32
	var p, bh, bi, bj, bk, bl, bm, j, bn, bo, bp int32
	var bq, E, g, q int64
	_, _ = a7, a8
	r = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	s = l0
	d = l1
	e = l2
	F = r
	G = r
	H = r
	E = 0
g:
	al = m.G1
	if al == 2 {
		goto h
	}
	i = r
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	b = F
	t = G
	u = H
	L = r
k:
	av = m.G1
	if av == 0 {
		goto l
	}
m:
	ax = m.G1
	N = 0
	if base.B2i32(ax == N)|base.B2i32(i == N) != 0 {
		goto n
	}
e:
	az = m.G1
	if az == 0 {
		goto o
	}
	v = s
	g = E
p:
	aB = m.G1
	if v != 0 {
		goto q
	}
	O = 1
r:
	if O != 0 {
		goto s
	}
	f = v
t:
	aG = m.G1
	if aG == 0 {
		goto u
	}
v:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	Q = f
x:
	w = Q
y:
	aO = m.G1
	if aO == 0 {
		goto z
	}
	x = w
A:
	aV = m.G1
	if x != 0 {
		goto B
	}
	R = 1
C:
	if R != 0 {
		goto D
	}
E:
	aZ = m.G1
	if aZ == 0 {
		goto F
	}
	y = x
G:
	a1 = m.G1
	if a1 == 0 {
		goto H
	}
	z = y
I:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(i == 4) != 0 {
		goto J
	}
	C = z
K:
	a6 = m.G1
	if a6 == 0 {
		goto L
	}
	U = C
	V = d
M:
	W = U
	D = V
N:
	ba = m.G1
	if ba == 0 {
		goto O
	}
	A = W
P:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 5) != 0 {
		goto Q
	}
R:
	be = m.G1
	if be == 0 {
		goto a
	}
	k = A
	l = D
c:
	bf = m.G1
	if bf == 0 {
		goto S
	}
a:
	bg = m.G1
	if bg == 0 {
		goto T
	}
U:
	m.StepsLeft = c
	return
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 32
	ae = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bq = *(*int64)(unsafe.Add(a, uint32(h)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = af
	d = ak
	e = ag
	F = ah
	G = ai
	H = aj
	E = bq
	goto g
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = p
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = q
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 32
	m.StepsLeft = c
	return
h:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	i = ar
	goto i
j:
	at = m.G0
	I = at - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+44))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	au = *(*int32)(unsafe.Add(a, uint32(K)+136))
	b = K
	t = J<<2 + 8
	u = I
	L = base.B2i32(J+3 < au)
	goto k
l:
	if L != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	goto m
n:
	m.StepsLeft = c - 1
	Fn1725(m, s, 16813688, u)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		n = s
		o = d
		q = E
		p = 0
		goto b
	}
	goto e
o:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+48))
	v = aA
	g = base.I64_extend_i32_u(t)
	goto p
q:
	O = aB
	goto r
s:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(i == 1) != 0 {
		goto V
	}
	B = v
W:
	aF = m.G1
	if aF == 0 {
		w = B
		goto y
	}
	f = B
	goto t
V:
	m.StepsLeft = c - 1
	aD = Fn1684(m, b, g)
	a = m.M
	c = m.StepsLeft
	P = 1
	aE = m.G1
	if aE == P {
		n = v
		o = d
		q = g
		p = P
		goto b
	}
	B = aD
	goto W
u:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(aH) <= uint32(f) {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(aI) <= uint32(f) {
		goto X
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if uint32(f) < uint32(aJ) {
		goto d
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	if uint32(t) <= uint32(aK) {
		k = f
		l = d
		goto c
	}
d:
	goto v
X:
	if 129 <= uint32(t) {
		goto d
	}
	k = f
	l = d
	goto c
w:
	m.StepsLeft = c - 1
	aM = Fn1685(m, b, f, g)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		n = f
		o = d
		q = g
		p = 2
		goto b
	}
	Q = aM
	goto x
z:
	if w != 0 {
		k = w
		l = d
		goto c
	}
	if e == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(aP) <= uint32(e) {
		goto Y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(aQ) <= uint32(e) {
		goto Z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(e) < uint32(aS)) {
		aT = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = aT
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
		goto a
	}
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+552))
	x = base.B2i32(aU == 0)
	goto A
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e
	goto a
B:
	R = aV
	goto C
D:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(i == 3) != 0 {
		goto aa
	}
ab:
	aY = m.G1
	if aY == 0 {
		goto a
	}
	goto E
aa:
	m.StepsLeft = c - 1
	Fn1663(m, b, e)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		n = x
		o = d
		q = g
		p = 3
		goto b
	}
	goto ab
F:
	a0 = *(*int32)(unsafe.Add(a, _consts[30]))
	y = base.B2i32(a0 == 0)
	goto G
H:
	if y != 0 {
		W = y
		D = d
		goto N
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[31]))
	z = a2
	goto I
J:
	m.StepsLeft = c - 1
	a4 = m.T0[z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		n = z
		o = d
		q = g
		p = 4
		goto b
	}
	C = a4
	goto K
L:
	a7 = 18699368
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = S - C
	a8 = 18699404
	a9 = *(*int32)(unsafe.Add(a, _consts[33]))
	T = a9 - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = T
	U = T
	V = S
	goto M
O:
	bb = *(*int32)(unsafe.Add(a, _consts[34]))
	A = bb
	goto P
Q:
	m.StepsLeft = c - 1
	m.T0[A].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		n = A
		o = D
		q = g
		p = 5
		goto b
	}
	goto R
S:
	X = *(*int32)(unsafe.Add(a, uint32(l)+44))
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = Y
	Z = 2
	*(*int32)(unsafe.Add(a, uint32(X<<(uint(Z)%32)+k))) = e
	*(*int32)(unsafe.Add(a, uint32(Y<<(uint(Z)%32)+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = k
	goto a
T:
	m.G0 = u + 16
	goto U
}
func Fn1992(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var l, R, S, T, U, V, h, W, X, Y, Z, aa, ab, c, o, s int32
	var t, u, v, ac, ad, ae, af, ag, ah, ai, w, aj, ak, d, al, f int32
	var am, b, e, p, an, x, ao, ap, q, r, aq, y, ar, as, n, at int32
	var z, au, av, A, B, aw, ax, C, D, ay, az, E, F, aA, aB, G int32
	var H, aC, aD, aE, I, i, J, j, aF, aG, aH, aI, aJ, aK, k, aL int32
	var aM, aN int32
	var aO, aP, aQ, aR, aS, aT, K, L, N, O, P, Q, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh int64
	l = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	o = l1
	s = l
	t = l
	u = l
	v = l
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	w = l
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	b = s
	e = t
	p = u
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	q = p
	r = v
j:
	aq = m.G1
	y = 0
	if base.B2i32(aq == y)|base.B2i32(w == y) != 0 {
		goto k
	}
b:
	as = m.G1
	if as == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 24
	V = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c = W
	o = X
	s = Y
	t = ab
	u = Z
	v = aa
	goto d
m:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = e
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 24
	m.StepsLeft = g
	return 0
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	w = ai
	goto f
g:
	ak = m.G0
	d = ak - 96
	m.G0 = d
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	aO = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = aT
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	b = d
	e = f
	p = base.B2i32(am == 2)
	goto h
i:
	if p != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	q = x
	r = ap
	goto j
k:
	m.StepsLeft = g - 1
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	g = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto m
	}
	goto b
l:
	K = *(*int64)(unsafe.Add(a, uint32(e)+88))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = K
	L = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = L
	N = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = N
	O = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(b+8))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	n = 1
	aU = *(*int64)(unsafe.Add(a, uint32(b+88)))
	aV = *(*int64)(unsafe.Add(a, uint32(b+80)))
	aW = *(*int64)(unsafe.Add(a, uint32(b+72)))
	aX = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aZ = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if aU^K|(aV^L)|(aW^N|(aX^O)|(aY^Q|(aZ^P))) != 0 {
		j = n
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if at == 0 {
		j = n
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	A = av + z
	B = au + (z + A)
	aw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = B + (ax + A)
	D = aw + (B + C)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	E = D + (az + C)
	F = ay + (D + E)
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = F + (aB + E)
	H = aA + (F + G)
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != aC {
		j = n
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD != H+(aE+G) {
		j = n
		goto a
	}
	I = 0
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	a2 = *(*int64)(unsafe.Add(a, uint32(c+60)))
	a3 = *(*int64)(unsafe.Add(a, uint32(b+56)))
	a4 = *(*int64)(unsafe.Add(a, uint32(c+68)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	a6 = *(*int64)(unsafe.Add(a, uint32(c+76)))
	a7 = *(*int64)(unsafe.Add(a, uint32(b+72)))
	a8 = *(*int64)(unsafe.Add(a, uint32(c+84)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b+80)))
	ba = *(*int64)(unsafe.Add(a, uint32(c+92)))
	bb = *(*int64)(unsafe.Add(a, uint32(b+88)))
	if a0^a1|(a2^a3)|(a4^a5|(a6^a7))|(a8^a9|(ba^bb)) == 0 {
		j = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	i = c + 52
	bc = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(i))) = bh
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+66)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = (J | J<<16) & 130560
	j = I
a:
	m.G0 = b + 96
	m.StepsLeft = g
	return j
}
func Fn2075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, Z, aa, ab, ac, ad, n, ae, af, ag, ah, ai, h, u, v, I int32
	var J, aj, ak, al, am, an, ao, ap, f, aq, K, o, d, ar, L, as int32
	var N, at, au, w, av, O, P, aw, ax, x, ay, az, y, aA, aB, Q int32
	var aC, i, aD, aE, aF, p, aG, aH, aI, e, aJ, aK, z, aL, aM, aN int32
	var E, aO, aP, aQ, F, aR, aS, aT, q, aU, R, A, aV, aW, B, aX int32
	var aY, aZ, C, a0, c, G, a1, S, a2, T, a3, U, H, r, s, a4 int32
	var a5, a6, a7, j, k, l, a8, a9, ba, bb, bc, bd, t, be, bf, bg int32
	var V, W, X, Y, g, bh int64
	_, _ = aP, aS
	D = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	h = l0
	u = l1
	v = l2
	I = D
	J = D
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	f = D
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	o = I
	d = J
j:
	ar = m.G1
	if d != 0 {
		goto k
	}
	L = 1
l:
	if L != 0 {
		goto m
	}
	P = o
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
	x = P
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	y = x
r:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	i = y
t:
	aD = m.G1
	if aD == 0 {
		goto u
	}
	p = d
v:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	e = i
x:
	aJ = m.G1
	if aJ == 0 {
		goto y
	}
	z = p
z:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
	E = z
B:
	aO = m.G1
	if aO == 0 {
		goto C
	}
	R = e
	A = E
D:
	aV = m.G1
	if aV == 0 {
		goto E
	}
	B = R
F:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
	C = B
H:
	a0 = m.G1
	if a0|C == 0 {
		r = C
		s = A
		goto b
	}
	c = C
	G = A
d:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	r = c
	s = G
b:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
K:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	a7 = m.G1
	if a7 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = ae
	u = ai
	v = af
	I = ag
	J = ah
	goto f
a:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = l
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 20
	m.StepsLeft = b
	return 0
g:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	f = ap
	goto h
i:
	K = *(*int32)(unsafe.Add(a, _consts[35]))
	o = K
	d = base.B2i32(K == 0)
	goto j
k:
	L = ar
	goto l
m:
	as = m.G1
	N = 0
	if base.B2i32(as == N)|base.B2i32(f == N) != 0 {
		goto O
	}
	w = o
P:
	av = m.G1
	if w != 0 {
		goto Q
	}
	O = 1
R:
	if O == 0 {
		r = w
		s = d
		goto b
	}
	P = w
	goto n
O:
	m.StepsLeft = b - 1
	at = m.T0[o].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		j = o
		k = d
		l = 0
		goto a
	}
	w = at
	goto P
Q:
	O = av
	goto R
o:
	ax = *(*int32)(unsafe.Add(a, _consts[30]))
	x = base.B2i32(ax == 0)
	goto p
q:
	if x != 0 {
		R = x
		A = d
		goto D
	}
	az = *(*int32)(unsafe.Add(a, _consts[36]))
	y = az
	goto r
s:
	m.StepsLeft = b - 1
	aB = m.T0[y].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aC = m.G1
	if aC == Q {
		j = y
		k = d
		l = Q
		goto a
	}
	i = aB
	goto t
u:
	aE = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(aE) <= 63 {
		goto S
	}
T:
	V = *(*int64)(unsafe.Add(a, _consts[38]))
	if V <= 0 {
		goto c
	}
	W = base.I64_extend_i32_s(i)
	X = int64(*(*uint32)(unsafe.Add(a, _consts[32])))
	if V-W <= X {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
c:
	aF = *(*int32)(unsafe.Add(a, _consts[40]))
	p = aF
	goto v
S:
	*(*int32)(unsafe.Add(a, _consts[37])) = 64
	goto T
U:
	*(*int32)(unsafe.Add(a, _consts[39])) = 1
	Y = *(*int64)(unsafe.Add(a, _consts[41]))
	if Y == 0 {
		goto c
	}
	if X < Y-W {
		goto c
	}
	r = i
	s = d
	goto b
w:
	m.StepsLeft = b - 1
	aH = m.T0[p].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		j = i
		k = p
		l = 2
		goto a
	}
	e = aH
	goto x
y:
	if e == 0 {
		r = e
		s = p
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, _consts[31]))
	z = aK
	goto z
A:
	m.StepsLeft = b - 1
	aM = m.T0[z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		j = e
		k = z
		l = 3
		goto a
	}
	E = aM
	goto B
C:
	aP = 18699368
	aQ = *(*int32)(unsafe.Add(a, _consts[32]))
	F = aQ + E
	*(*int32)(unsafe.Add(a, _consts[32])) = F
	aR = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(aR) < uint32(F) {
		goto V
	}
W:
	aS = 18699404
	aT = *(*int32)(unsafe.Add(a, _consts[33]))
	q = aT + 1
	*(*int32)(unsafe.Add(a, _consts[33])) = q
	aU = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(q) <= uint32(aU) {
		c = e
		G = q
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = q
	c = e
	G = q
	goto d
V:
	*(*int32)(unsafe.Add(a, _consts[42])) = F
	goto W
E:
	aW = *(*int32)(unsafe.Add(a, _consts[40]))
	B = aW
	goto F
G:
	m.StepsLeft = b - 1
	aY = m.T0[B].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		j = B
		k = A
		l = 4
		goto a
	}
	C = aY
	goto H
I:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = a2 + 9
	a3 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	U = base.I32_div_s(a3, int32(2))
	if U < T {
		goto X
	}
	H = U
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	bh = *(*int64)(unsafe.Add(a, uint32(h)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = bh + base.I64_extend_i32_s(H)
	m.StepsLeft = b
	return 0
X:
	H = T
	goto Y
J:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	goto K
L:
	m.StepsLeft = b - 1
	Fn2030(m, u)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		j = r
		k = s
		l = 5
		goto a
	}
	goto M
N:
	m.StepsLeft = b
	return 7
}
func Fn2105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var A, aJ, aK, aL, aM, aN, h, aO, aP, aQ, aR, aS, aT, aU, i, l int32
	var e, f, an, ao, V, aV, aW, aX, aY, aZ, a0, a1, n, a2, a3, b int32
	var W, ap, a4, a5, a6, a7, a8, a9, ba, bb, aq, ar, bc, o, X, c int32
	var B, bd, Y, be, bf, Z, aa, C, D, ab, ac, bg, as, bh, bi, at int32
	var bj, bk, au, j, g, ad, ae, bl, av, aw, E, F, bm, ax, ay, bn int32
	var af, ag, G, ah, ai, bo, bp, az, bq, aA, aB, H, p, br, aj, aC int32
	var ak, q, r, bs, I, aD, bt, J, aE, aF, bu, bv, bw, bx, by, K int32
	var L, N, O, bz, bA, bB, aG, s, al, P, Q, R, S, bC, bD, T int32
	var bE, U, bF, bG, am, bH, bI, bJ, aH, aI, bK, bL, bM, t, u, v int32
	var w, x, y, z, bN, bO, bP, bQ, bR, bS, k, bT, bU, bV int32
	var bW, bX, bY, bZ int64
	A = 0
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	i = l0
	l = l1
	e = l2
	f = l3
	an = A
	ao = A
	V = A
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	n = A
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	o = i
	X = l
	c = an
	B = ao
l:
	bd = m.G1
	if bd == 0 {
		goto m
	}
	C = o
	D = X
	ab = B
	ac = V
n:
	bg = m.G1
	as = 0
	if base.B2i32(bg == as)|base.B2i32(n == as) != 0 {
		goto o
	}
	at = D
p:
	bj = m.G1
	if bj == 0 {
		goto q
	}
	au = C
r:
	j = au
	g = at
	ad = ab
	ae = ac
b:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	E = ad
	F = ae
t:
	bm = m.G1
	if bm == 0 {
		goto u
	}
	G = j
	ah = E
	ai = F
v:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	aA = G
x:
	aB = ah
	H = ai
	p = aA
y:
	br = m.G1
	if br == 0 {
		goto z
	}
	aC = aB
A:
	ak = p
	q = aC
	r = H
c:
	bs = m.G1
	if bs == 0 {
		goto B
	}
	J = ak
	aE = q
	aF = r
C:
	bu = m.G1
	if bu == 0 {
		goto D
	}
	K = e
	L = f
	N = aE
	O = aF
E:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	aG = J
G:
	s = aG
	al = g
	P = K
	Q = L
	R = N
	S = O
d:
	bC = m.G1
	if bC == 0 {
		goto H
	}
	T = al
I:
	bE = m.G1
	if bE == 0 {
		goto J
	}
	U = T
K:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(n == 3) != 0 {
		goto L
	}
M:
	am = U
N:
	bH = m.G1
	bI = m.G1
	if bI != 0 {
		goto O
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = base.B2i32(bJ == 0)
P:
	if aH != 0 {
		goto Q
	}
	aI = 1
R:
	if aI != 0 {
		goto S
	}
T:
	bM = m.G1
	if bM == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 28
	aN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = aO
	l = aU
	e = aP
	f = aQ
	an = aR
	ao = aS
	V = aT
	goto h
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = z
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = y
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 28
	m.StepsLeft = d
	return 0
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	n = a1
	goto j
k:
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	ap = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	bW = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bX
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if a5&32 == W {
		goto V
	}
W:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	bY = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if a9&32 == 0 {
		goto X
	}
Y:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	ar = 514
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	o = bc
	X = base.B2i32(aq&ar != ar)
	c = b
	B = aq
	goto l
V:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	a7 = a6&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(a7)
	goto W
X:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	bb = ba&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bb)
	goto Y
m:
	if X != 0 {
		Z = V
		goto e
	}
	Y = o & 255
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	if Y != be {
		Z = Y
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	j = o
	g = bf
	ad = B
	ae = Y
	goto b
e:
	aa = B & 1
	if aa != 0 {
		j = o
		g = 0
		ad = aa
		ae = Z
		goto b
	}
	C = o & 255
	D = c + 40
	ab = aa
	ac = Z
	goto n
o:
	m.StepsLeft = d - 1
	bh = Fn1677(m, D, C)
	a = m.M
	d = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		t = C
		u = D
		v = e
		w = f
		x = ab
		y = ac
		z = 0
		goto a
	}
	at = bh
	goto p
q:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	au = bk
	goto r
s:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	aw = 514
	E = av
	F = base.B2i32(av&aw != aw)
	goto t
u:
	if F != 0 {
		af = F
		goto f
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ay = base.B2i32(ax != j&255)
	if ax != j&255 {
		af = ay
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = E
	H = ay
	p = bn
	goto y
f:
	ag = E & 1
	if ag != 0 {
		ak = j
		q = ag
		r = af
		goto c
	}
	G = j & 255
	ah = ag
	ai = af
	goto v
w:
	m.StepsLeft = d - 1
	bp = Fn1677(m, c, G)
	a = m.M
	d = m.StepsLeft
	az = 1
	bq = m.G1
	if bq == az {
		t = G
		u = g
		v = e
		w = f
		x = ah
		y = ai
		z = az
		goto a
	}
	aA = bp
	goto x
z:
	aj = base.B2i32(g == 0)
	if g == 0 {
		ak = p
		q = aj
		r = H
		goto c
	}
	if p != 0 {
		J = p
		aE = aj
		aF = H
		goto C
	}
	aC = aj
	goto A
B:
	I = 0
	aD = base.B2i32(f == I)
	if f == I {
		s = I
		al = aD
		P = e
		Q = f
		R = q
		S = r
		goto d
	}
	bt = 7
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bt)
	s = I
	al = aD
	P = e
	Q = f
	R = q
	S = r
	goto d
D:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = by
	L = bv
	N = bw
	O = bx
	goto E
F:
	m.StepsLeft = d - 1
	bA = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, L, N, g, O, J)
	a = m.M
	d = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		t = J
		u = g
		v = K
		w = L
		x = N
		y = O
		z = 2
		goto a
	}
	aG = bA
	goto G
H:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	T = base.B2i32(bD == 0)
	goto I
J:
	if T != 0 {
		am = T
		goto N
	}
	U = c + 40
	goto K
L:
	m.StepsLeft = d - 1
	Fn1789(m, U)
	a = m.M
	d = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		t = s
		u = U
		v = P
		w = Q
		x = R
		y = S
		z = 3
		goto a
	}
	goto M
O:
	aH = am
	goto P
Q:
	aI = bH
	goto R
S:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(n == 4) != 0 {
		goto Z
	}
aa:
	goto T
Z:
	m.StepsLeft = d - 1
	Fn1789(m, c)
	a = m.M
	d = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		t = s
		u = am
		v = P
		w = Q
		x = R
		y = S
		z = 4
		goto a
	}
	goto aa
U:
	m.G0 = c + 80
	m.StepsLeft = d
	return s
}
func Fn2175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ab, ac, ad, ae, l, af, ag, ah, ai, aj, g, z, d, A, r int32
	var ak, al, am, an, ao, ap, aq, e, ar, K, as, at, s, au, n, av int32
	var L, aw, ax, N, ay, B, az, O, aA, aB, t, aC, aD, u, aE, aF int32
	var aG, k, aH, aI, aJ, o, aK, aL, aM, f, aN, aO, v, aP, aQ, aR int32
	var C, aS, aT, aU, D, aV, aW, aX, p, aY, P, E, aZ, a0, w, a1 int32
	var a2, a3, Q, x, F, a4, R, G, H, a5, S, I, T, a6, c, y int32
	var a7, a8, a9, ba, bb, U, bc, J, bd, h, i, j, be, bf, bg, bh int32
	var bi, bj, q, bk, bl, bm int32
	var V, W, X, Y, Z int64
	_, _, _ = aT, aW, a9
	aa = m.G1
	if aa == 2 {
		goto e
	}
	g = l0
	z = l1
	d = l2
	A = l3
	r = l4
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	e = 0
h:
	ar = m.G1
	K = 0
	if base.B2i32(ar == K)|base.B2i32(e == K) != 0 {
		goto i
	}
	s = z
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	n = s
l:
	av = m.G1
	if n != 0 {
		goto m
	}
	L = 1
n:
	if L != 0 {
		goto o
	}
	O = n
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	t = O
r:
	aC = m.G1
	if aC == 0 {
		goto s
	}
	u = t
t:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	k = u
v:
	aH = m.G1
	if aH == 0 {
		goto w
	}
	o = d
x:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
	f = k
z:
	aN = m.G1
	if aN == 0 {
		goto A
	}
	v = o
B:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
	C = v
D:
	aS = m.G1
	if aS == 0 {
		goto E
	}
	P = f
	E = C
F:
	aZ = m.G1
	if aZ == 0 {
		goto G
	}
	w = P
H:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
	Q = w
J:
	x = Q
	F = E
K:
	a4 = m.G1
	if x != 0 {
		goto L
	}
	R = 1
M:
	if R == 0 {
		c = x
		y = F
		goto b
	}
	G = x
	H = F
d:
	a5 = m.G1
	if a5 == 0 {
		goto N
	}
	S = G
O:
	I = S
	T = H
P:
	a6 = m.G1
	if a6 == 0 {
		goto Q
	}
	c = I
	y = T
b:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
S:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	bb = m.G1
	if bb == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	g = af
	z = ag
	d = ah
	A = ai
	r = aj
	goto f
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = j
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = r
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	m.StepsLeft = b
	return 0
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	e = aq
	goto h
i:
	m.StepsLeft = b - 1
	as = Fn1875(m, g, 16971101)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		h = z
		i = d
		j = 0
		goto a
	}
	s = as
	goto j
k:
	if s != 0 {
		I = s
		T = d
		goto P
	}
	n = base.B2i32(g == 0)
	goto l
m:
	L = av
	goto n
o:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(e == 1) != 0 {
		goto W
	}
	B = n
X:
	az = m.G1
	if az == 0 {
		x = B
		F = d
		goto K
	}
	O = B
	goto p
W:
	m.StepsLeft = b - 1
	ax = Fn1684(m, g, 20)
	a = m.M
	b = m.StepsLeft
	N = 1
	ay = m.G1
	if ay == N {
		h = n
		i = d
		j = N
		goto a
	}
	B = ax
	goto X
q:
	aB = *(*int32)(unsafe.Add(a, _consts[30]))
	t = base.B2i32(aB == 0)
	goto r
s:
	if t != 0 {
		P = t
		E = d
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, _consts[36]))
	u = aD
	goto t
u:
	m.StepsLeft = b - 1
	aF = m.T0[u].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		h = u
		i = d
		j = 2
		goto a
	}
	k = aF
	goto v
w:
	aI = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(aI) <= 19 {
		goto Y
	}
Z:
	V = *(*int64)(unsafe.Add(a, _consts[38]))
	if V <= 0 {
		goto c
	}
	W = base.I64_extend_i32_s(k)
	X = int64(*(*uint32)(unsafe.Add(a, _consts[32])))
	if V-W <= X {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
c:
	aJ = *(*int32)(unsafe.Add(a, _consts[40]))
	o = aJ
	goto x
Y:
	*(*int32)(unsafe.Add(a, _consts[37])) = 20
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[39])) = 1
	Y = *(*int64)(unsafe.Add(a, _consts[41]))
	if Y == 0 {
		goto c
	}
	if X < Y-W {
		goto c
	}
	G = k
	H = d
	goto d
y:
	m.StepsLeft = b - 1
	aL = m.T0[o].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		h = k
		i = o
		j = 3
		goto a
	}
	f = aL
	goto z
A:
	if f == 0 {
		G = f
		H = o
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, _consts[31]))
	v = aO
	goto B
C:
	m.StepsLeft = b - 1
	aQ = m.T0[v].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		h = f
		i = v
		j = 4
		goto a
	}
	C = aQ
	goto D
E:
	aT = 18699368
	aU = *(*int32)(unsafe.Add(a, _consts[32]))
	D = aU + C
	*(*int32)(unsafe.Add(a, _consts[32])) = D
	aV = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(aV) < uint32(D) {
		goto ab
	}
ac:
	aW = 18699404
	aX = *(*int32)(unsafe.Add(a, _consts[33]))
	p = aX + 1
	*(*int32)(unsafe.Add(a, _consts[33])) = p
	aY = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(p) <= uint32(aY) {
		c = f
		y = p
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = p
	c = f
	y = p
	goto b
ab:
	*(*int32)(unsafe.Add(a, _consts[42])) = D
	goto ac
G:
	a0 = *(*int32)(unsafe.Add(a, _consts[40]))
	w = a0
	goto H
I:
	m.StepsLeft = b - 1
	a2 = m.T0[w].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		h = w
		i = E
		j = 5
		goto a
	}
	Q = a2
	goto J
L:
	R = a4
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	S = 7
	goto O
Q:
	m.StepsLeft = b
	return I
R:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(c))) = Z
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	goto S
T:
	m.StepsLeft = b - 1
	a9 = Fn1879(m, g, 2, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		h = c
		i = y
		j = 6
		goto a
	}
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if bc == 98 {
		goto ad
	}
	J = 1
ae:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(J)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(U+J)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(base.B2i32(bd == 116))
	m.StepsLeft = b
	return 0
ad:
	J = 2
	goto ae
}
func Fn2364(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var l, R, S, T, U, V, h, W, X, Y, Z, aa, ab, ac, i, d int32
	var E, F, G, H, n, ad, ae, af, ag, ah, ai, aj, o, ak, al, I int32
	var am, t, c, u, an, J, ao, K, ap, L, p, f, q, aq, N, ar int32
	var as, O, at, au, av, aw, ax, ay, r, az, aA, P, aB, b, aC, v int32
	var w, aD, aE, aF, aG, aH, s, x, y, aI, aJ, aK, Q, aL, aM, j int32
	var aN, z, A, B, C, D, aO, aP, aQ, aR, aS, aT, k, aU, aV, aW int32
	var g, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc int64
	l = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	i = l0
	d = l1
	E = l
	F = l
	G = l
	H = l
	n = l
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	o = l
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	t = E
	c = F
	u = G
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	p = t
	f = u
	q = H
j:
	aq = m.G1
	N = 0
	if base.B2i32(aq == N)|base.B2i32(o == N) != 0 {
		goto k
	}
	O = p
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	r = O
n:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
	b = r
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	s = d
	x = f
	y = n
r:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(o == 2) != 0 {
		goto s
	}
	Q = s
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
v:
	j = x
a:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 28
	V = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = W
	d = ac
	E = X
	F = Y
	G = Z
	H = aa
	n = ab
	goto d
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = D
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = C
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 28
	m.StepsLeft = e
	return 0
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	o = aj
	goto f
g:
	al = m.G0
	I = al + -64
	m.G0 = I
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	t = base.B2i32(am == 44)
	c = I
	u = 0
	goto h
i:
	if t != 0 {
		j = u
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = *(*int32)(unsafe.Add(a, uint32(J)+40))
	if ao == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(i)+24))
		ap = *(*int32)(unsafe.Add(a, uint32(K)+32))
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = ap
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1223
		L = 1
		*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(L)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
		p = c + 8
		f = L
		q = K
		goto j
	}
	j = 1
	goto a
k:
	m.StepsLeft = e - 1
	ar = Fn1844(m, p, d)
	a = m.M
	e = m.StepsLeft
	as = m.G1
	if as == 1 {
		z = d
		A = p
		B = f
		C = n
		D = 0
		goto b
	}
	O = ar
	goto l
m:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	if au == 0 {
		j = f
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if av&536870913 == 536870912 {
		j = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aw != 0 {
		j = f
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	r = ay
	goto n
o:
	m.StepsLeft = e - 1
	aA = Fn1684(m, r, 52)
	a = m.M
	e = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		z = d
		A = r
		B = f
		C = n
		D = P
		goto b
	}
	b = aA
	goto p
q:
	if b == 0 {
		j = f
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	w = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	aD = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(aD)
	aE = 156
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 276826112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	aF = *(*int32)(unsafe.Add(a, uint32(q)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	aX = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)))
	a6 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = v
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = bc
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	s = aH
	x = w
	y = aF
	goto r
s:
	m.StepsLeft = e - 1
	aJ = Fn2268(m, s, y, b)
	a = m.M
	e = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		z = s
		A = b
		B = x
		C = y
		D = 2
		goto b
	}
	Q = aJ
	goto t
u:
	aM = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = Q
	goto v
w:
	m.G0 = c - -64
	m.StepsLeft = e
	return j
}
func Fn2583(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aQ, aR, aS, aT, aU, c, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var h, d, af, ag, H, s, ah, ai, t, a4, a5, a6, a7, a8, a9, ba int32
	var u, bb, I, bc, aj, j, v, i, g, bd, w, be, bf, J, ak, bg int32
	var al, am, K, an, ao, ap, bh, L, x, N, bi, aq, k, ar, as, bj int32
	var bk, bl, y, l, bm, at, au, bn, bo, O, bp, P, av, aw, ax, ay int32
	var z, az, A, bq, br, n, bs, bt, aA, bu, B, bv, o, p, q, bw int32
	var bx, Q, by, aB, bz, bA, bB, aC, aD, bC, bD, R, aE, bE, aF, bF int32
	var S, bG, aG, bH, bI, aH, aI, aJ, aK, C, aL, T, D, E, U, aM int32
	var bJ, bK, bL, V, bM, bN, bO, F, bP, bQ, bR, W, bS, bT, aN, G int32
	var bU, X, bV, bW, bX, aO, aP, r, bY, Y, Z, aa, ab, ac, ad, ae int32
	var bZ, b0, b1, b2, b3, b4, e, b5, b6, b7 int32
	f = 0
	aQ = m.G1
	if aQ == 2 {
		goto d
	}
	h = l0
	d = l1
	af = f
	ag = f
	H = f
	s = f
	ah = f
	ai = f
	t = f
e:
	a4 = m.G1
	if a4 == 2 {
		goto f
	}
	u = f
g:
	bb = m.G1
	if bb == 0 {
		goto h
	}
	j = af
	v = ag
	i = ah
	g = ai
i:
	bd = m.G1
	if bd == 0 {
		goto j
	}
	L = j
	x = v
	N = H
k:
	bi = m.G1
	if x != 0 {
		goto l
	}
	aq = 1
m:
	if aq != 0 {
		goto n
	}
	z = L
	az = x
	A = N
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	n = az
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(u == 1) != 0 {
		goto r
	}
	B = z
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	o = B
	p = n
	q = A
a:
	bw = m.G1
	if bw == 0 {
		goto u
	}
	Q = o
v:
	by = m.G1
	if by == 0 {
		goto w
	}
	aI = h
	aJ = Q
	aK = p
	C = q
	aL = s
x:
	T = aI
	D = aJ
	E = aK
	U = aL
	aM = t
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = m.G1
	if bJ == 0 {
		goto z
	}
	V = aM
A:
	bM = m.G1
	if bM == 0 {
		goto B
	}
	F = U
C:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(u == 2) != 0 {
		goto D
	}
	W = F
E:
	bS = m.G1
	if bS == 0 {
		goto F
	}
	aN = W
G:
	G = aN
H:
	bU = m.G1
	if bU == 0 {
		goto I
	}
J:
	bW = m.G1
	if bW == 0 {
		goto K
	}
L:
	bX = m.G1
	if bX == 0 {
		goto M
	}
	aP = C
N:
	r = aP
b:
	bY = m.G1
	if bY == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 36
	aU = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aV
	d = a3
	af = aW
	ag = aX
	H = aY
	s = aZ
	ah = a0
	ai = a1
	t = a2
	goto e
c:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ae
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ad
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 36
	m.StepsLeft = b
	return 0
f:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	u = ba
	goto g
h:
	I = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	j = aj
	v = base.B2i32(aj == 0)
	i = I
	g = bc
	goto i
j:
	if v != 0 {
		o = j
		p = v
		q = H
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = base.B2i32(w <= 0)
	if w <= 0 {
		o = j
		p = w
		q = be
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+24))
	J = bf
	ak = w
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	al = base.B2i32(bg == d)
	if al != 0 {
		ap = *(*int32)(unsafe.Add(a, uint32(g)+36))
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
		L = ap
		x = base.B2i32(bh != 44)
		N = al
		goto k
	}
	am = J + 48
	K = ak - 1
	an = 0
	ao = base.B2i32(K == an)
	if ao == an {
		J = am
		ak = K
		goto P
	}
	o = am
	p = K
	q = ao
	goto a
l:
	aq = bi
	goto m
n:
	k = L
	ar = x
	as = N
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto R
	}
	y = ar
	l = as
S:
	bm = m.G1
	at = 0
	if base.B2i32(bm == at)|base.B2i32(u == at) != 0 {
		goto T
	}
	O = y
U:
	bp = m.G1
	if bp == 0 {
		goto V
	}
	ax = k
	ay = O
W:
	z = ax
	az = ay
	A = l
	goto o
R:
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+16))
	y = bl
	l = bk
	goto S
T:
	au = 0
	m.StepsLeft = b - 1
	bn = Fn2472(m, au, d, y, l)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		Y = h
		Z = k
		aa = y
		ab = l
		ac = s
		ad = t
		ae = au
		goto c
	}
	O = bn
	goto U
V:
	if O == 0 {
		goto X
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aw = base.B2i32(av == 44)
	if av == 44 {
		k = P
		ar = aw
		as = l
		goto Q
	}
	ax = P
	ay = aw
	goto W
X:
	m.StepsLeft = b
	return 1
p:
	br = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = br
	goto q
r:
	m.StepsLeft = b - 1
	bt = Fn2472(m, 0, d, z, n)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bu = m.G1
	if bu == aA {
		Y = h
		Z = z
		aa = n
		ab = A
		ac = s
		ad = t
		ae = aA
		goto c
	}
	B = bt
	goto s
t:
	if B != 0 {
		o = B
		p = n
		q = A
		goto a
	}
	m.StepsLeft = b
	return 1
u:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Q = bx - 168
	goto v
w:
	switch Q {
	case 0, 2:
		goto Y
	default:
	}
	S = 0
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if bG&8 == S {
		r = S
		goto b
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(g)+52)))
	if aG == 0 {
		r = S
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	aH = 0
	aI = aH
	aJ = aH
	aK = 8
	C = bI
	aL = aG
	goto x
Y:
	aB = 0
	bz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bz != bA {
		r = aB
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(bB)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+52)))
	if aD != 0 {
		goto Z
	}
aa:
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(bF)
	m.StepsLeft = b
	return 2
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+32)))
	R = bC
	aE = aD
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if bD == bE {
		r = aB
		goto b
	}
	aF = aE - 1
	if aF != 0 {
		R = R + 2
		aE = aF
		goto ab
	}
	goto aa
z:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bK+D))))
	V = base.B2i32(bL != 65534)
	goto A
B:
	if V != 0 {
		G = U
		goto H
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+E)))
	F = bO
	goto C
D:
	m.StepsLeft = b - 1
	bQ = Fn2472(m, 0, d, F, C)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		Y = T
		Z = D
		aa = E
		ab = C
		ac = F
		ad = V
		ae = 2
		goto c
	}
	W = bQ
	goto E
F:
	if W == 0 {
		goto L
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(g)+52)))
	aN = bT
	goto G
I:
	X = T + 1
	bV = base.B2i32(uint32(X) < uint32(G&65535))
	if uint32(X) < uint32(G&65535) {
		T = X
		D = D + 2
		E = E + 16
		U = G
		aM = bV
		goto y
	}
	goto J
K:
	m.StepsLeft = b
	return 0
M:
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(aO)
	aP = aO
	goto N
O:
	m.StepsLeft = b
	return r
}
func Fn2629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, a3, a4, a5, a6, a7, l, a8, a9, ba, bb, e, al, U, am, bc int32
	var bd, be, bf, bg, bh, bi, n, bj, an, ao, bk, c, d, y, bl, O int32
	var bm, ap, i, aq, ar, bn, as, at, bo, au, z, bp, bq, br, bs, A int32
	var B, bt, av, aw, ax, ay, bu, P, V, W, X, bv, az, aA, bw, bx int32
	var aB, by, aC, aD, aE, aF, bz, o, C, p, q, bA, aG, bB, r, Q int32
	var bC, aH, bD, aI, bE, bF, bG, bH, bI, aJ, bJ, s, bK, bL, bM, bN int32
	var bO, bP, bQ, aK, bR, bS, bT, aL, aM, Y, bU, aN, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, aO, b4, b5, b6, aP, b7, b8, b9, ca, Z, aQ int32
	var aa, ab, cb, aR, cc, D, R, cd, aS, ce, cf, cg, ch, ci, S, j int32
	var t, aT, cj, T, ck, cl, cm, cn, co, aU, cp, u, aV, aW, cq, cr int32
	var cs, ct, cu, cv, cw, E, F, G, H, I, cx, cy, cz, cA, cB, cC int32
	var v, cD, cE, cF int32
	var cG, g, w, J, aX, ac, aY, x, ad, ae, cH, cI, aZ, k, K float64
	var cJ, L, cK, a0, cL, f, a1, af, ag, a2, h, cM, ah, ai, aj, cN int64
	var N int64
	_ = bs
	ak = 0
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	e = l0
	al = l1
	U = l2
	am = ak
	L = 0
	g = float64(0)
h:
	bc = m.G1
	if bc == 2 {
		goto i
	}
	n = ak
j:
	bj = m.G1
	if bj == 0 {
		goto k
	}
	c = al
	d = U
	y = am
l:
	bl = m.G1
	if bl == 0 {
		goto m
	}
	O = y
n:
	bm = m.G1
	if bm == 0 {
		goto o
	}
	P = e
	V = c
	W = d
	X = O
	af = L
	ac = g
p:
	bv = m.G1
	az = 0
	if base.B2i32(bv == az)|base.B2i32(n == az) != 0 {
		goto q
	}
	aB = P
r:
	by = m.G1
	if by == 0 {
		goto s
	}
	aC = aB
	aD = V
	aE = W
	aF = X
	ag = af
	aY = ac
t:
	bz = m.G1
	if bz != 0 {
		goto u
	}
	a2 = 0 - ag
v:
	o = aC
	C = aD
	p = aE
	q = aF
	h = a2
	x = aY
b:
	bA = m.G1
	if bA == 0 {
		goto w
	}
	r = o
	Q = C
x:
	bC = m.G1
	if Q != 0 {
		goto y
	}
	aH = 1
z:
	if aH != 0 {
		goto A
	}
B:
	b9 = m.G1
	if b9 == 0 {
		goto C
	}
	Z = r
	aQ = Q
	aa = p
	ab = q
	ai = h
	ad = x
D:
	cb = m.G1
	if cb == 0 {
		goto E
	}
	D = Z
	R = aQ
F:
	cd = m.G1
	if R != 0 {
		goto G
	}
	aS = 1
H:
	if aS != 0 {
		goto I
	}
J:
	ch = m.G1
	if ch == 0 {
		goto K
	}
	S = D
	j = R
	t = aa
	aT = ab
	aj = ai
	ae = ad
L:
	cj = m.G1
	if cj != 0 {
		goto M
	}
	T = base.B2i32(t&8 == 0)
N:
	ck = m.G1
	if ck == 0 {
		goto O
	}
P:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(n == 3) != 0 {
		goto Q
	}
	aZ = ae
R:
	k = aZ
c:
	cn = m.G1
	co = m.G1
	if co != 0 {
		goto S
	}
	aU = *(*int32)(unsafe.Add(a, uint32(S)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+17)))
	u = aU
	aV = base.B2i32(cp&144 == 0)
T:
	if aV != 0 {
		goto U
	}
	aW = 1
V:
	if aW != 0 {
		goto W
	}
X:
	ct = m.G1
	if ct == 0 {
		goto Y
	}
d:
	cv = m.G1
	if base.B2i32(cv == 0)&base.F64_eq(k, k) != 0 {
		goto Z
	}
aa:
	m.StepsLeft = b
	return
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 32
	a7 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cG = *(*float64)(unsafe.Add(a, uint32(l)+16))
	cJ = *(*int64)(unsafe.Add(a, uint32(l)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = a8
	al = bb
	U = a9
	am = ba
	L = cJ
	g = cG
	goto h
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = I
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(v))) = E
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = H
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = N
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 32
	m.StepsLeft = b
	return
i:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	n = bi
	goto j
k:
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an)+16)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ao&63)+uint32(_consts[44]))))
	c = an
	d = ao
	y = bk - 1
	goto l
m:
	switch y {
	case 0:
	default:
		S = e
		j = c
		t = d
		aT = y
		aj = L
		ae = g
		goto L
	case 4:
		Z = e
		aQ = c
		aa = d
		ab = y
		ai = L
		ad = g
		goto D
	}
	O = base.B2i32(d&36 == 0)
	goto n
o:
	if O == 0 {
		goto ab
	}
	ap = 0
	i = base.B2i32(d&8 == ap)
	if i == ap {
		goto ac
	}
	a0 = 0
	bn = base.B2i32(d&18 == 0)
	if d&18 == 0 {
		o = e
		C = c
		p = bn
		q = i
		h = a0
		x = g
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = base.B2i32(as == 0)
	if as == 0 {
		o = e
		C = c
		p = at
		q = i
		h = a0
		x = g
		goto b
	}
	bo = m.G0
	au = 16
	z = bo - au
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	m.StepsLeft = b - 1
	bs = Fn1838(m, bp, z+8, bq, br)
	a = m.M
	b = m.StepsLeft
	cL = *(*int64)(unsafe.Add(a, uint32(z)+8))
	m.G0 = z + au
	A = at
	B = i
	J = g
	f = cL
e:
	bt = base.B2i32(0 <= f)
	if 0 <= f {
		o = e
		C = bt
		p = A
		q = B
		h = f
		x = J
		goto b
	}
	av = base.B2i32(f != int64(-9223372036854775807-1))
	if f != int64(-9223372036854775807-1) {
		aC = e
		aD = av
		aE = A
		aF = B
		ag = f
		aY = J
		goto t
	}
	aw = av
	ax = A
	ay = B
	a1 = f
	aX = J
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	P = bu
	V = aw
	W = ax
	X = ay
	af = a1
	ac = aX
	goto p
ab:
	cK = *(*int64)(unsafe.Add(a, uint32(c)))
	A = d
	B = O
	J = g
	f = cK
	goto e
ac:
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	aq = base.F64_lt(w, float64(-9.223372036854775e+18))
	if aq != 0 {
		aw = aq
		ax = d
		ay = i
		a1 = L
		aX = w
		goto ad
	}
	ar = base.F64_gt(w, float64(9.223372036854775e+18))
	if ar != 0 {
		o = e
		C = ar
		p = d
		q = i
		h = 9223372036854775807
		x = w
		goto b
	}
	A = d
	B = i
	J = w
	f = base.I64_trunc_sat_f64_s(w)
	goto e
q:
	aA = 1
	m.StepsLeft = b - 1
	bw = Fn1729(m, P, 16783311, -1, aA, -1)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == aA {
		E = P
		F = V
		G = W
		H = X
		N = af
		K = ac
		I = 0
		goto a
	}
	aB = bw
	goto r
s:
	m.StepsLeft = b
	return
u:
	a2 = ag
	goto v
w:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+17)))
	r = aG
	Q = base.B2i32(bB&144 == 0)
	goto x
y:
	aH = bC
	goto z
A:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(n == 1) != 0 {
		goto ae
	}
af:
	b8 = m.G1
	if b8 == 0 {
		goto ag
	}
	goto B
ae:
	aI = 0
	bE = m.G1
	if bE == 2 {
		goto ah
	}
	s = r
	ah = h
ai:
	bK = m.G1
	if bK == 2 {
		goto aj
	}
	aK = aI
ak:
	bR = m.G1
	bS = m.G1
	if bS != 0 {
		goto al
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	aL = base.B2i32(bT&144 == 0)
am:
	if aL != 0 {
		goto an
	}
	aM = 1
ao:
	Y = 0
	bU = m.G1
	if base.B2i32(bU == Y)|base.B2i32(aK == Y) != 0 {
		goto ap
	}
	aN = Y
aq:
	if aN != 0 {
		goto ar
	}
as:
	bW = m.G1
	if bW == 0 {
		goto at
	}
f:
	aP = 1
	b7 = m.G1
	if b7 == aP {
		E = r
		F = Q
		G = p
		H = q
		N = h
		K = x
		I = aP
		goto a
	}
	goto af
ah:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 12
	bI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cM = *(*int64)(unsafe.Add(a, uint32(aJ)+4))
	s = bJ
	ah = cM
	goto ai
au:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = s
	*(*int64)(unsafe.Add(a, uint32(aO)+4)) = ah
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
	goto f
aj:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aK = bQ
	goto ak
al:
	aL = aI
	goto am
an:
	aM = bR
	goto ao
ap:
	aN = aM
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1730(m, s)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto au
	}
	goto as
at:
	bX = 4
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(bX)
	*(*int64)(unsafe.Add(a, uint32(s))) = ah
	goto f
ag:
	m.StepsLeft = b
	return
C:
	ca = 4
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(ca)
	*(*int64)(unsafe.Add(a, uint32(r))) = h
	m.StepsLeft = b
	return
E:
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+17)))
	D = aR
	R = base.B2i32(cc&144 == 0)
	goto F
G:
	aS = cd
	goto H
I:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(n == 2) != 0 {
		goto av
	}
aw:
	cg = m.G1
	if cg == 0 {
		goto ax
	}
	goto J
av:
	m.StepsLeft = b - 1
	Fn1730(m, D)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		E = D
		F = R
		G = aa
		H = ab
		N = ai
		K = ad
		I = 2
		goto a
	}
	goto aw
ax:
	m.StepsLeft = b
	return
K:
	ci = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+16)) = uint16(ci)
	m.StepsLeft = b
	return
M:
	T = aT
	goto N
O:
	if T == 0 {
		goto ay
	}
	if t&36 != 0 {
		goto az
	}
	if t&18 == 0 {
		k = float64(0)
		goto c
	}
	goto P
ay:
	cH = *(*float64)(unsafe.Add(a, uint32(j)))
	k = cH
	goto c
az:
	cN = *(*int64)(unsafe.Add(a, uint32(j)))
	k = base.F64_convert_i64_s(cN)
	goto c
Q:
	m.StepsLeft = b - 1
	cI = Fn1676(m, j)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		E = S
		F = j
		G = t
		H = T
		N = aj
		K = ae
		I = 3
		goto a
	}
	aZ = cI
	goto R
S:
	u = S
	aV = j
	goto T
U:
	aW = cn
	goto V
W:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(n == 4) != 0 {
		goto aA
	}
aB:
	cs = m.G1
	if cs == 0 {
		goto d
	}
	goto X
aA:
	m.StepsLeft = b - 1
	Fn1730(m, u)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		E = u
		F = j
		G = t
		H = T
		N = aj
		K = k
		I = 4
		goto a
	}
	goto aB
Y:
	cu = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(cu)
	goto d
Z:
	cw = 8
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(cw)
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_abs(k)
	goto aa
}
func Fn2633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, bU, bV, bW, bX, bY, l, bZ, b0, b1, b2, b3, b4, i, aM, C int32
	var ah, ai, aj, b5, b6, b7, b8, b9, ca, cb, n, cc, cd, Q, ce, aN int32
	var D, cf, cg, ch, ci, cj, E, ck, cl, cm, cn, co, c, aO, aP, ak int32
	var R, cp, cq, cr, cs, ct, cu, cv, al, cw, aQ, j, S, cx, cy, p int32
	var T, cz, am, cA, aR, aS, aT, U, V, cB, aU, aV, cC, cD, an, cE int32
	var aW, cF, cG, cH, cI, aX, cJ, aY, aZ, W, X, ao, ap, cK, cL, cM int32
	var Y, a0, a1, aq, cN, a2, cO, cP, cQ, ar, cR, cS, a3, a4, cT, a5 int32
	var a6, a7, a8, a9, cU, cV, cW, cX, cY, cZ, F, c0, c1, c2, q, c3 int32
	var h, c4, ba, bb, as, k, e, c5, bc, c6, c7, bd, c8, be, bf, at int32
	var au, av, c9, da, db, dc, dd, de, bg, df, dg, Z, aa, dh, di, dj int32
	var dk, dl, dm, dn, do, bh, dp, dq, bi, dr, ds, dt, du, dv, dw, dx int32
	var dy, bj, dz, dA, dB, aw, bk, dC, bl, G, d, dD, bm, dE, H, I int32
	var dF, dG, bn, dH, dI, bo, dJ, r, dK, dL, dM, dN, g, dO, ab, dP int32
	var dQ, bp, dR, dS, dT, dU, dV, bq, dW, dX, s, ax, dY, dZ, d0, d1 int32
	var d2, d3, d4, ay, d5, d6, br, d7, J, bs, bt, d8, bu, d9, ea, eb int32
	var ec, ed, az, ee, bv, ef, f, aA, eg, eh, ei, ej, bw, ek, bx, aB int32
	var el, by, em, en, bz, bA, K, eo, bB, bC, bD, bE, ep, eq, er, es int32
	var et, eu, bF, ev, ew, ex, ey, ez, bG, eA, t, bH, ac, bI, bJ, bK int32
	var eB, aC, eC, ad, eD, aD, eE, aE, aF, ae, bL, bM, bN, bO, L, bP int32
	var aG, bQ, eF, aH, eG, eH, bR, bS, N, aI, aJ, aK, eI, eJ, eK, eL int32
	var u, v, w, x, y, z, A, eM, eN, eO, eP, eQ, eR, o, eS, eT int32
	var eU int32
	var eV, af, bT, eW, ag, O, aL, B int64
	P = 0
	bU = m.G1
	if bU == 2 {
		goto k
	}
	i = l0
	aM = l1
	C = l2
	ah = P
	ai = P
	aj = P
	af = 0
l:
	b5 = m.G1
	if b5 == 2 {
		goto m
	}
	n = P
n:
	cc = m.G1
	if cc == 0 {
		goto o
	}
	Q = aM
p:
	ce = m.G1
	aN = 0
	if base.B2i32(ce == aN)|base.B2i32(n == aN) != 0 {
		goto q
	}
	h = ai
r:
	c4 = m.G1
	if c4 == 0 {
		goto s
	}
	as = Q
	k = C
	e = aj
t:
	c5 = m.G1
	if c5 == 0 {
		goto u
	}
	au = as
	av = ah
v:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	bl = av
x:
	G = au
	d = bl
d:
	dD = m.G1
	if dD == 0 {
		goto y
	}
	H = G
	I = k
	ag = af
z:
	dF = m.G1
	if dF == 0 {
		goto A
	}
B:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
	bo = i
D:
	dJ = m.G1
	if dJ == 0 {
		goto E
	}
	r = bo
F:
	dK = m.G1
	if dK != 0 {
		goto G
	}
	O = ag | 1
H:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(n == 3) != 0 {
		goto I
	}
	g = H
J:
	dO = m.G1
	if dO != 0 {
		goto K
	}
	ab = base.B2i32(g == 0)
L:
	dP = m.G1
	if ab|dP == 0 {
		goto M
	}
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(n == 4) != 0 {
		goto N
	}
O:
	ez = m.G1
	if ez == 0 {
		goto P
	}
	bG = ab
Q:
	eA = m.G1
	if eA == 0 {
		goto R
	}
	bL = bG
	bM = d
	bN = h
	bO = e
S:
	L = bL
	bP = bM
	aG = bN
	bQ = bO
T:
	eF = m.G1
	if eF == 0 {
		goto U
	}
	bR = L
	bS = aG
V:
	N = bR
	aI = bP
	aJ = bS
	aK = bQ
f:
	eI = m.G1
	if eI == 0 {
		goto W
	}
	aL = O
X:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(n == 5) != 0 {
		goto Y
	}
g:
	m.StepsLeft = b
	return
k:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 32
	bY = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	eV = *(*int64)(unsafe.Add(a, uint32(l)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = bZ
	aM = b4
	C = b0
	ah = b1
	ai = b2
	aj = b3
	af = eV
	goto l
a:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = A
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = z
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = B
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 32
	m.StepsLeft = b
	return
m:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	n = cb
	goto n
o:
	cd = *(*int32)(unsafe.Add(a, uint32(C)))
	Q = cd
	goto p
q:
	D = 0
	cf = m.G1
	if cf == 2 {
		goto Z
	}
	c = Q
	aO = D
	aP = D
	ak = D
	R = D
aa:
	cp = m.G1
	if cp == 2 {
		goto ab
	}
	al = D
ac:
	cw = m.G1
	if cw == 0 {
		goto ad
	}
	j = aO
	S = aP
ae:
	cx = m.G1
	if cx == 0 {
		goto af
	}
	p = S
	T = ak
ag:
	cz = m.G1
	if cz == 0 {
		goto ah
	}
	U = T
	V = R
ai:
	cB = m.G1
	aU = 0
	if base.B2i32(cB == aU)|base.B2i32(al == aU) != 0 {
		goto aj
	}
	an = j
ak:
	cE = m.G1
	if cE == 0 {
		goto al
	}
	aY = an
	aZ = p
am:
	W = aY
	X = aZ
	ao = U
	ap = V
h:
	cK = m.G1
	if cK == 0 {
		goto an
	}
	Y = W
	a0 = X
	a1 = ao
	aq = ap
ao:
	cN = m.G1
	if cN == 0 {
		goto ap
	}
aq:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(al == 1) != 0 {
		goto ar
	}
	a3 = aq
as:
	a4 = a3
at:
	cT = m.G1
	if cT == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c3 = m.G1
	if c3 == 1 {
		u = i
		v = Q
		w = C
		x = ah
		y = ai
		z = aj
		B = af
		A = 0
		goto a
	}
	h = q
	goto r
Z:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 20
	cj = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(E)))
	cl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(E)+16))
	co = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = ck
	aO = co
	aP = cl
	ak = cm
	R = cn
	goto aa
i:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = a9
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = a8
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 20
	q = 0
	goto b
ab:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	al = cv
	goto ac
ad:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	j = aQ
	S = base.B2i32(aQ&18 == 0)
	goto ae
af:
	if S != 0 {
		Y = j
		a0 = S
		a1 = ak
		aq = R
		goto ao
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = cy
	T = base.B2i32(j&1024 == 0)
	goto ag
ah:
	if T != 0 {
		W = j
		X = p
		ao = T
		ap = R
		goto h
	}
	am = 0
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = cA + p
	if aR <= am {
		goto av
	}
	aT = aR
aw:
	U = aT
	V = am
	goto ai
av:
	aS = 1
	if j&16 == 0 {
		W = j
		X = p
		ao = aS
		ap = am
		goto h
	}
	aT = aS
	goto aw
aj:
	aV = 1
	m.StepsLeft = b - 1
	cC = Fn1726(m, c, U, aV)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == aV {
		a5 = j
		a6 = p
		a7 = U
		a8 = V
		a9 = 0
		goto i
	}
	an = cC
	goto ak
al:
	if an != 0 {
		a4 = V
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW != 0 {
		goto ax
	}
ay:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = cH + cI
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	aY = cJ & -1537
	aZ = aX
	goto am
ax:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, cF+cG, int32(0), aW)
	goto ay
an:
	cL = W | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(cL)
	if X != 0 {
		cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
		q = cM
		goto b
	}
	q = 0
	goto b
ap:
	a2 = 514
	if Y&a2 != a2 {
		goto az
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if cO == 1 {
		cP = *(*int32)(unsafe.Add(a, uint32(c)+8))
		q = cP
		goto b
	}
az:
	if Y&1 == 0 {
		goto aq
	}
	q = 0
	goto b
ar:
	ar = 1
	m.StepsLeft = b - 1
	cR = Fn1677(m, c, ar)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == ar {
		a5 = Y
		a6 = a0
		a7 = a1
		a8 = aq
		a9 = ar
		goto i
	}
	a3 = cR
	goto as
au:
	q = a4
	goto b
s:
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba)+16)))
	as = base.B2i32(bb&2 == 0)
	k = ba
	e = bb
	goto t
u:
	if as != 0 {
		goto aA
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	c6 = base.B2i32(bc != 1)
	if bc == 1 {
		c7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
		G = c6
		d = c7
		goto d
	}
aA:
	if e&16 != 0 {
		goto aB
	}
	bf = 0
	at = e & 1
	if at != 0 {
		G = at
		d = bf
		goto d
	}
	au = at
	av = bf
	goto v
aB:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c8 = base.B2i32(e&1024 == 0)
	if e&1024 == 0 {
		G = c8
		d = bd
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	G = be
	d = bd + be
	goto d
w:
	da = m.G1
	if da == 2 {
		goto aC
	}
	Z = k
	aa = 1
aD:
	dh = m.G1
	di = m.G1
	if di == 2 {
		goto aE
	}
	bh = 0
aF:
	if base.B2i32(dh == 0)|base.B2i32(bh == 0) != 0 {
		goto aG
	}
	bi = aa
aH:
	dr = m.G1
	if dr == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bk = 1
	dC = m.G1
	if dC == bk {
		u = i
		v = au
		w = k
		x = av
		y = h
		z = e
		B = af
		A = bk
		goto a
	}
	bl = aw
	goto x
aC:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(bg)))
	dg = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Z = df
	aa = dg
	goto aD
aJ:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = Z
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = aa
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	aw = 0
	goto e
aE:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bh = do
	goto aF
aG:
	m.StepsLeft = b - 1
	dp = Fn1677(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto aJ
	}
	bi = dp
	goto aH
aI:
	if bi != 0 {
		ds = *(*int32)(unsafe.Add(a, uint32(Z)+12))
		aw = ds
		goto e
	}
	aw = 0
	goto e
y:
	bT = base.I64_extend_i32_s(d) << 1
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	dE = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	eW = int64(*(*int32)(unsafe.Add(a, uint32(dE)+128)))
	H = base.B2i32(bT < eW)
	I = bm
	ag = bT
	goto z
A:
	if H != 0 {
		r = i
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 18
	goto B
C:
	bn = 1
	m.StepsLeft = b - 1
	dH = Fn1729(m, I, 16862758, -1, bn, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == bn {
		u = i
		v = H
		w = I
		x = d
		y = h
		z = e
		B = ag
		A = 2
		goto a
	}
	bo = dH
	goto D
E:
	m.StepsLeft = b
	return
G:
	O = ag
	goto H
I:
	m.StepsLeft = b - 1
	dM = Fn1669(m, O)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		u = r
		v = H
		w = I
		x = d
		y = h
		z = e
		B = O
		A = 3
		goto a
	}
	g = dM
	goto J
K:
	ab = I
	goto L
M:
	if d <= 0 {
		N = g
		aI = d
		aJ = h
		aK = e
		goto f
	}
	if d != 1 {
		bG = g
		goto Q
	}
	L = g
	bP = d
	aG = h
	bQ = e
	goto T
N:
	bp = 0
	dR = m.G1
	if dR == 2 {
		goto aK
	}
	s = r
	ax = bp
aL:
	dY = m.G1
	if dY == 2 {
		goto aM
	}
	ay = bp
aN:
	d5 = m.G1
	d6 = m.G1
	if d6 != 0 {
		goto aO
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+17)))
	J = br
	bs = base.B2i32(d7&144 == 0)
aP:
	if bs != 0 {
		goto aQ
	}
	bt = 1
aR:
	if bt != 0 {
		goto aS
	}
aT:
	ec = m.G1
	if ec == 0 {
		goto aU
	}
aV:
	az = J
aW:
	ee = m.G1
	if ee == 0 {
		goto aX
	}
	f = s
	aA = az
aY:
	eg = m.G1
	if eg == 0 {
		goto aZ
	}
	aB = aA
a0:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(ay == 1) != 0 {
		goto a1
	}
a2:
	en = m.G1
	if en == 0 {
		goto a3
	}
c:
	ey = m.G1
	if ey == 1 {
		u = r
		v = g
		w = ab
		x = d
		y = h
		z = e
		B = O
		A = 4
		goto a
	}
	goto O
aK:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 8
	dV = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bq)))
	dX = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	s = dW
	ax = dX
	goto aL
j:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bE
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bC
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bD
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 8
	goto c
aM:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	ay = d4
	goto aN
aO:
	J = ax
	bs = ax
	goto aP
aQ:
	bt = d5
	goto aR
aS:
	d8 = m.G1
	bu = 0
	if base.B2i32(d8 == bu)|base.B2i32(ay == bu) != 0 {
		goto a4
	}
a5:
	ea = m.G1
	if ea == 0 {
		goto a6
	}
	goto aT
a4:
	m.StepsLeft = b - 1
	Fn1730(m, J)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		bC = s
		bD = J
		bE = 0
		goto j
	}
	goto a5
a6:
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	az = eb
	goto aW
aU:
	ed = 1
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(ed)
	goto aV
aX:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 7
	bv = *(*int32)(unsafe.Add(a, uint32(az)+20))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+83)))
	f = bv
	aA = ef
	goto aY
aZ:
	if aA != 0 {
		goto c
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	if eh != 0 {
		goto c
	}
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(ei)
	ej = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if 0 < ej {
		goto a7
	}
a8:
	bw = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(bw)
	ek = *(*int32)(unsafe.Add(a, uint32(f)+328))
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = ek + 1
	bx = *(*int32)(unsafe.Add(a, uint32(f)+288))
	if bx == bw {
		goto c
	}
	aB = bx
	goto a0
a7:
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = 1
	goto a8
a1:
	m.StepsLeft = b - 1
	Fn1725(m, aB, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	by = 1
	em = m.G1
	if em == by {
		bC = f
		bD = aB
		bE = by
		goto j
	}
	goto a2
a3:
	bz = *(*int32)(unsafe.Add(a, uint32(f)+288))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = 7
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+164))
	if bA == 0 {
		goto c
	}
	K = bA
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 7
	eo = *(*int32)(unsafe.Add(a, uint32(K)+40))
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = eo + 1
	bB = *(*int32)(unsafe.Add(a, uint32(K)+164))
	if bB != 0 {
		K = bB
		goto a9
	}
	goto c
P:
	m.StepsLeft = b
	return
R:
	t = g
	bH = d & 2147483646
	ac = h
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bK = 15
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bJ&bK)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(t+bI))) = uint8(eB)
	aC = 4
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(aC)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(eC)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+bI))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ad&bK)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(t+3))) = uint8(eD)
	aD = 2
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(aC)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(t+aD))) = uint8(eE)
	aE = t + aC
	aF = ac + aD
	ae = bH - aD
	if ae != 0 {
		t = aE
		bH = ae
		ac = aF
		goto ba
	}
	if d&1 == 0 {
		N = aE
		aI = ae
		aJ = aF
		aK = ad
		goto f
	}
	bL = aE
	bM = ae
	bN = aF
	bO = ad
	goto S
U:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aH&15)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(L)+1)) = uint8(eG)
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH)>>4))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(eH)
	bR = L + 2
	bS = aH
	goto V
W:
	eJ = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(eJ)
	aL = base.I64_extend_i32_s(N - g)
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1806(m, r, g, aL, 1147, 16)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		u = r
		v = g
		w = N
		x = aI
		y = aJ
		z = aK
		B = aL
		A = 5
		goto a
	}
	goto g
	goto g
}
func Fn2717(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, aB, aC, aD, aE, aF, g, aG, aH, aI, aJ, aK, aL, j, o, p int32
	var O, P, v, aM, aN, aO, aP, aQ, aR, aS, q, aT, aU, w, b, r int32
	var aV, Q, aW, aX, x, aY, c, aZ, a0, a1, R, a2, S, T, a3, U int32
	var y, V, W, X, Y, Z, a4, a5, a6, a7, a8, z, a9, aa, ab, ba int32
	var ac, bb, ad, ae, d, af, bc, f, bd, ag, ah, be, bf, ai, aj, bg int32
	var bh, bi, bj, bk, A, ak, s, al, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, am, an, bu, bv, bw, bx, by, k, t, ao, bz, B, bA, bB, bC int32
	var bD, bE, bF, bG, ap, bH, aq, C, ar, as, at, bI, au, bJ, bK, av int32
	var u, D, E, l, bL, bM, bN, F, bO, bP, bQ, aw, G, H, bR, ax int32
	var bS, bT, I, J, K, L, N, bU, bV, bW, bX, bY, bZ, h, b0, b1 int32
	var b2 int32
	var ay, i, az, b3, b4 int64
	var aA float64
	n = 0
	aB = m.G1
	if aB == 2 {
		goto d
	}
	j = l0
	o = l1
	p = l2
	O = n
	P = n
	v = n
e:
	aM = m.G1
	if aM == 2 {
		goto f
	}
	q = n
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	b = O
	r = P
i:
	aV = m.G1
	Q = 0
	if base.B2i32(aV == Q)|base.B2i32(q == Q) != 0 {
		goto j
	}
	x = o
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	u = x
	D = p
	E = r
	l = v
m:
	bL = m.G1
	if bL == 0 {
		goto n
	}
o:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
q:
	bP = m.G1
	if bP == 0 {
		goto a
	}
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	G = u
	H = D
t:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(q == 2) != 0 {
		goto u
	}
a:
	bT = m.G1
	if bT == 0 {
		goto v
	}
w:
	m.StepsLeft = e
	return
d:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = aG
	o = aL
	p = aH
	O = aI
	P = aJ
	v = aK
	goto e
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = N
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	m.StepsLeft = e
	return
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	q = aS
	goto g
h:
	aU = m.G0
	w = aU - 80
	m.G0 = w
	b = w
	r = w + 32
	goto i
j:
	m.StepsLeft = e - 1
	aW = Fn2712(m, j, o, p, r)
	a = m.M
	e = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		I = o
		J = p
		K = r
		L = v
		N = 0
		goto b
	}
	x = aW
	goto k
l:
	if x != 0 {
		goto a
	}
	c = b + 32
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if aZ != 0 {
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if a0 == 0 {
		goto x
	}
	ay = *(*int64)(unsafe.Add(a, uint32(c)))
	if 464269060800000 <= uint64(ay) {
		goto y
	}
	az = base.I64_div_u_s(ay+43200000, int64(86400000))
	R = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(az), float64(32044.75)), float64(36524.25)))
	a2 = base.I32_div_s(R+48, int32(-4))
	S = base.I32_wrap_i64(az) + R + a2 + 1498
	T = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(S), float64(-122.1)), float64(365.25)))
	a3 = base.I32_div_u_s(T&32767*36525, int32(100))
	U = S - a3
	y = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(U), float64(30.6001)))
	if y < 14 {
		goto z
	}
	V = -13
A:
	W = V + y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(y), float64(30.6001)))
	if 2 < W {
		goto B
	}
	X = -4715
C:
	Y = X + T
	Z = 8
D:
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(c+Z))) = Y
c:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if a5 == 0 {
		goto E
	}
F:
	ac = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ac)
	bb = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bb)
	ad = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = 10
	af = base.I32_div_s(ae, d)
	bc = base.I32_rem_s(af, d)
	f = 48
	bd = bc + f
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bd)
	ag = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ah = base.I32_div_s(ag, d)
	be = base.I32_rem_s(ah, d)
	bf = be + f
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bf)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aj = base.I32_div_s(ai, d)
	bg = base.I32_rem_s(aj, d)
	bh = bg + f
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bh)
	bi = ae - af*d + f
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bi)
	bj = ag - ah*d + f
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bj)
	bk = ai - aj*d + f
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bk)
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = A >> 31
	s = A ^ ak - ak
	al = base.I32_div_u_s(s, d)
	bl = base.I32_rem_u_s(al, d)
	bm = bl | f
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bm)
	bn = base.I32_div_u_s(s, int32(100))
	bo = base.I32_rem_u_s(bn, d)
	bp = bo | f
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bp)
	bq = base.I32_div_u_s(s, int32(1000))
	br = base.I32_rem_u_s(bq, d)
	bs = br | f
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bs)
	bt = s - al*d | f
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bt)
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(ad)
	an = base.I32_div_s(am, d)
	bu = am - an*d + f
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bu)
	bv = base.I32_rem_s(an, d)
	bw = bv + f
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bw)
	aA = *(*float64)(unsafe.Add(a, uint32(b)+64))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if bx&4 != 0 {
		goto G
	}
	ap = base.I32_trunc_sat_f64_s(aA)
	bH = base.I32_div_s(ap, int32(10))
	aq = 0
	C = ap
	ar = 20
	as = bH
H:
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(aq)
	at = 10
	bI = base.I32_rem_s(C, at)
	au = 48
	bJ = bI + au
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(bJ)
	bK = base.I32_rem_s(as, at)
	av = bK + au
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(av)
	u = base.B2i32(0 <= A)
	D = av
	E = C
	l = ar
	goto m
x:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294969296
	Y = 1
	Z = 16
	goto D
y:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	a1 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(a1)
	goto c
z:
	V = -1
	goto A
B:
	X = -4716
	goto C
E:
	m.StepsLeft = e - 1
	Fn2713(m, c)
	a = m.M
	e = m.StepsLeft
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(a6)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	a8 = a7 & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(a8)
	b3 = *(*int64)(unsafe.Add(a, uint32(c)))
	b4 = base.I64_rem_s(b3+43200000, int64(86400000))
	z = base.I32_wrap_i64(b4)
	a9 = base.I32_div_s(z, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a9
	aa = 60000
	ab = base.I32_div_s(z, aa)
	ba = base.I32_rem_s(base.I32_extend16_s(ab), int32(60))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ba
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_div(base.F64_convert_i32_s(z-ab*aa), float64(1000))
	goto F
G:
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(by)
	k = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aA, float64(1000)), float64(0.5)))
	t = 10
	ao = base.I32_div_s(k, t)
	bz = base.I32_rem_s(ao, t)
	B = 48
	bA = bz + B
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(bA)
	bB = base.I32_div_s(k, int32(100))
	bC = base.I32_rem_s(bB, t)
	bD = bC + B
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(bD)
	bE = k - ao*t + B
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(bE)
	bF = base.I32_div_s(k, int32(1000))
	bG = base.I32_div_s(k, int32(10000))
	aq = 46
	C = bF
	ar = 24
	as = bG
	goto H
n:
	if u != 0 {
		goto r
	}
	bM = 45
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bM)
	goto o
p:
	F = 1
	m.StepsLeft = e - 1
	Fn1800(m, j, b, l, F, -1)
	a = m.M
	e = m.StepsLeft
	bO = m.G1
	if bO == F {
		I = u
		J = D
		K = E
		L = l
		N = F
		goto b
	}
	goto q
s:
	aw = 1
	G = b | aw
	H = l - aw
	goto t
u:
	ax = 1
	m.StepsLeft = e - 1
	Fn1800(m, j, G, H, ax, -1)
	a = m.M
	e = m.StepsLeft
	bS = m.G1
	if bS == ax {
		I = G
		J = H
		K = E
		L = l
		N = 2
		goto b
	}
	goto a
v:
	m.G0 = b + 80
	goto w
}
func Fn2785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, aH, aI, aJ, aK, aL, i, aM, aN, aO, aP, aQ, aR, aS, W, e int32
	var f, X, u, an, Y, aT, aU, aV, aW, aX, aY, aZ, h, a0, a1, I int32
	var ao, J, v, a2, a3, K, a4, ap, aq, a5, a6, ar, a7, L, a8, as int32
	var B, w, a9, at, ba, au, bb, bc, bd, N, be, bf, O, bg, av, bh int32
	var bi, aw, bj, C, bk, c, d, bl, bm, D, y, z, bn, bo, x, E int32
	var bp, bq, A, br, g, j, P, bs, bt, Q, bu, bv, bw, R, bx, ax int32
	var ay, Z, by, bz, az, bA, aa, bB, aA, bC, bD, ab, aB, bE, bF, S int32
	var F, G, bG, bH, bI, H, bJ, bK, T, aC, bL, bM, bN, bO, bP, bQ int32
	var ac, ad, bR, aD, bS, bT, k, l, n, o, p, q, bU, bV, bW, bX int32
	var bY, bZ, r, b0, b1, b2 int32
	var b3, ae, b4, aE, U, b5, aF, s, b6, b7, af, b8, b9, ag, ca, cb int64
	var ah, cc, aG, cd, ai, t int64
	var aj, ak, al, am float64
	V = 0
	aH = m.G1
	if aH == 2 {
		goto k
	}
	W = l0
	e = l1
	f = l2
	X = l3
	u = l4
	an = V
	Y = V
	ae = 0
l:
	aT = m.G1
	if aT == 2 {
		goto m
	}
	h = V
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	J = X
	v = an
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	K = W
r:
	a4 = m.G1
	ap = 0
	if base.B2i32(a4 == ap)|base.B2i32(h == ap) != 0 {
		goto s
	}
	ar = K
t:
	a7 = m.G1
	if a7 == 0 {
		goto c
	}
	L = ar
u:
	a8 = m.G1
	if a8 == 0 {
		goto v
	}
	B = J
	w = Y
	U = ae
w:
	a9 = m.G1
	if w != 0 {
		goto x
	}
	at = 1
y:
	if at != 0 {
		goto z
	}
	s = U
A:
	bd = m.G1
	if bd != 0 {
		goto B
	}
	N = base.B2i32(s&1347440720 != 0)
C:
	be = m.G1
	if be == 0 {
		goto D
	}
	O = L
E:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	aw = O
G:
	bj = m.G1
	if bj == 0 {
		goto c
	}
	C = aw
H:
	bk = m.G1
	if bk == 0 {
		goto I
	}
	j = N
	P = u
J:
	bs = m.G1
	if bs == 0 {
		goto K
	}
	Q = P
L:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	R = Q
N:
	bx = m.G1
	if bx == 0 {
		goto O
	}
	ay = R
P:
	Z = ay
Q:
	by = m.G1
	if by == 0 {
		goto R
	}
	aa = C
S:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
U:
	bD = m.G1
	if bD == 0 {
		goto c
	}
	ab = aa
	aB = Z
V:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	S = ab
	F = aB
	G = w
X:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(h == 5) != 0 {
		goto Y
	}
	H = j
Z:
	bJ = m.G1
	bK = m.G1
	if bK != 0 {
		goto aa
	}
	T = base.B2i32(H == 0)
ab:
	if T != 0 {
		goto ac
	}
	aC = 1
ad:
	if aC != 0 {
		goto ae
	}
af:
	bO = m.G1
	if bO == 0 {
		goto ag
	}
	ac = T
	ad = e
ah:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(h == 7) != 0 {
		goto ai
	}
c:
	bT = m.G1
	if bT == 0 {
		goto aj
	}
ak:
	m.StepsLeft = b
	return
k:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 36
	aL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	b3 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = aM
	e = aS
	f = aN
	X = aO
	u = aP
	an = aQ
	Y = aR
	ae = b3
	goto l
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = q
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = v
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = p
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 36
	m.StepsLeft = b
	return
m:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	h = aZ
	goto n
o:
	a1 = m.G0
	I = a1 - 16
	m.G0 = I
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ao
	J = base.B2i32(X == 1)
	v = I
	goto p
q:
	if J != 0 {
		L = W
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	K = a3
	goto r
s:
	aq = 1
	m.StepsLeft = b - 1
	a5 = Fn1729(m, K, 16974551, -1, aq, -1)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == aq {
		k = K
		l = e
		n = J
		o = u
		p = Y
		t = ae
		q = 0
		goto a
	}
	ar = a5
	goto t
v:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	b4 = int64(*(*uint16)(unsafe.Add(a, uint32(as)+16)))
	aE = int64(1) << (uint(b4) % 64)
	B = as
	w = base.B2i32(aE&1125899907104772 == 0)
	U = aE
	goto w
x:
	at = a9
	goto y
z:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(h == 1) != 0 {
		goto al
	}
am:
	bc = m.G1
	if bc != 0 {
		goto an
	}
	b5 = int64(*(*uint16)(unsafe.Add(a, uint32(B)+16)))
	aF = int64(1) << (uint(b5) % 64)
ao:
	s = aF
	goto A
al:
	m.StepsLeft = b - 1
	Fn1836(m, B, 0)
	a = m.M
	b = m.StepsLeft
	au = 1
	bb = m.G1
	if bb == au {
		k = L
		l = e
		n = B
		o = u
		p = w
		t = U
		q = au
		goto a
	}
	goto am
an:
	aF = U
	goto ao
B:
	N = B
	goto C
D:
	if N != 0 {
		C = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 1
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	O = bf
	goto E
F:
	av = 1
	m.StepsLeft = b - 1
	bh = Fn1729(m, O, 16974607, -1, av, -1)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == av {
		k = O
		l = e
		n = N
		o = u
		p = w
		t = s
		q = 2
		goto a
	}
	aw = bh
	goto G
I:
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if d&36 != 0 {
		goto ap
	}
	if d&8 != 0 {
		goto aq
	}
	if d&18 == 0 {
		goto ar
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bl == 0 {
		y = d
		z = d
		goto e
	}
	m.StepsLeft = b - 1
	b7 = Fn1675(m, c)
	a = m.M
	b = m.StepsLeft
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	af = b7
	D = bm
g:
	if af < 0 {
		x = D
		goto d
	}
	y = D & 65535
	z = D
e:
	if y&36 != 0 {
		goto as
	}
	if y&8 != 0 {
		goto at
	}
	if y&18 == 0 {
		x = z
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bn == 0 {
		x = z
		goto d
	}
	m.StepsLeft = b - 1
	b9 = Fn1675(m, c)
	a = m.M
	b = m.StepsLeft
	ag = b9
h:
	if 2147483646 < ag {
		goto au
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	x = bo
d:
	if x&36 != 0 {
		goto av
	}
	E = x & 65535
	if E&8 != 0 {
		goto aw
	}
	if E&18 == 0 {
		A = E
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp == 0 {
		A = E
		goto f
	}
	m.StepsLeft = b - 1
	cb = Fn1675(m, c)
	a = m.M
	b = m.StepsLeft
	ah = cb
i:
	if ah < 0 {
		goto ax
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	A = bq
f:
	if A&36 != 0 {
		goto ay
	}
	if A&8 != 0 {
		goto az
	}
	aG = 0
	if A&18 == 0 {
		ai = aG
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br == 0 {
		ai = aG
		goto j
	}
	m.StepsLeft = b - 1
	cd = Fn1675(m, c)
	a = m.M
	b = m.StepsLeft
	ai = cd
j:
	g = base.I32_wrap_i64(ai)
b:
	j = g
	P = base.B2i32(g < 0)
	goto J
ap:
	b6 = *(*int64)(unsafe.Add(a, uint32(c)))
	af = b6
	D = d
	goto g
aq:
	aj = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(aj, float64(-9.223372036854775e+18)) != 0 {
		goto aA
	}
	if base.F64_gt(aj, float64(9.223372036854775e+18)) != 0 {
		goto aB
	}
	af = base.I64_trunc_sat_f64_s(aj)
	D = d
	goto g
aA:
	x = d
	goto d
aB:
	y = d
	z = d
	goto e
ar:
	y = d
	z = d
	goto e
as:
	b8 = *(*int64)(unsafe.Add(a, uint32(c)))
	ag = b8
	goto h
at:
	ak = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(ak, float64(-9.223372036854775e+18)) != 0 {
		x = z
		goto d
	}
	if base.F64_gt(ak, float64(9.223372036854775e+18)) == 0 {
		ag = base.I64_trunc_sat_f64_s(ak)
		goto h
	}
	g = 2147483647
	goto b
au:
	g = 2147483647
	goto b
av:
	ca = *(*int64)(unsafe.Add(a, uint32(c)))
	ah = ca
	goto i
aw:
	al = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(al, float64(-9.223372036854775e+18)) != 0 {
		goto aC
	}
	if base.F64_gt(al, float64(9.223372036854775e+18)) != 0 {
		A = E
		goto f
	}
	ah = base.I64_trunc_sat_f64_s(al)
	goto i
aC:
	g = -1
	goto b
ax:
	g = -1
	goto b
ay:
	cc = *(*int64)(unsafe.Add(a, uint32(c)))
	g = base.I32_wrap_i64(cc)
	goto b
az:
	am = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(am, float64(-9.223372036854775e+18)) != 0 {
		goto aD
	}
	if base.F64_gt(am, float64(9.223372036854775e+18)) != 0 {
		goto aE
	}
	g = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(am))
	goto b
aD:
	g = 0
	goto b
aE:
	g = -1
	goto b
K:
	if P != 0 {
		Z = P
		goto Q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	Q = bt
	goto L
M:
	m.StepsLeft = b - 1
	bv = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		k = C
		l = e
		n = j
		o = Q
		p = w
		t = s
		q = 3
		goto a
	}
	R = bv
	goto N
O:
	ax = base.B2i32(j < R)
	if j < R {
		ab = C
		aB = ax
		goto V
	}
	ay = ax
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 25
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+16)))
	bA = base.B2i32(az&1 == 0)
	if az&1 == 0 {
		goto c
	}
	aa = bA
	goto S
T:
	aA = 1
	m.StepsLeft = b - 1
	Fn1800(m, f, 16883983, -1, aA, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == aA {
		k = aa
		l = e
		n = j
		o = Z
		p = w
		t = s
		q = 4
		goto a
	}
	goto U
W:
	bF = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	S = bF
	F = v + 12
	G = v + 8
	goto X
Y:
	m.StepsLeft = b - 1
	bH = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, j, F, G)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		k = S
		l = e
		n = j
		o = F
		p = G
		t = s
		q = 5
		goto a
	}
	H = bH
	goto Z
aa:
	T = S
	goto ab
ac:
	aC = bJ
	goto ad
ae:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 6) != 0 {
		goto aF
	}
aG:
	bN = m.G1
	if bN == 0 {
		goto c
	}
	goto af
aF:
	m.StepsLeft = b - 1
	Fn3002(m, f, H)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		k = T
		l = e
		n = H
		o = F
		p = G
		t = s
		q = 6
		goto a
	}
	goto aG
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ac = bQ
	ad = bP
	goto ah
ai:
	aD = 1
	m.StepsLeft = b - 1
	Fn1800(m, f, ac, ad, aD, -1)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aD {
		k = ac
		l = ad
		n = H
		o = F
		p = G
		t = s
		q = 7
		goto a
	}
	goto c
aj:
	m.G0 = v + 16
	goto ak
}
func Fn3151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bj, bk, bl, bm, bn, g, bo, bp, bq, br, bs, bt, bu, bv, c int32
	var p, e, aE, aF, V, aG, G, bw, bx, by, bz, bA, bB, bC, q, bD int32
	var bE, aH, t, H, k, bF, bG, aI, bH, W, X, aJ, bI, bJ, aK, Y int32
	var aL, bK, bL, d, I, J, h, f, bM, aM, Z, bN, aN, u, bO, bP int32
	var bQ, bR, bS, v, bT, bU, bV, bW, bX, w, r, aO, aP, aa, bY, bZ int32
	var b0, b1, b2, b3, b4, K, b5, b6, aQ, b7, b8, ab, i, b9, L, ca int32
	var aR, cb, cc, N, cd, ce, O, cf, cg, aS, ch, ac, ci, cj, ck, ad int32
	var ae, af, cl, aT, cm, cn, co, ag, ah, ai, aj, ak, cp, cq, cr, cs int32
	var ct, cu, x, cv, cw, cx, cy, al, cz, P, cA, cB, cC, aU, cD, aV int32
	var y, cE, am, cF, cG, aW, cH, aX, an, s, Q, cI, cJ, aY, aZ, l int32
	var n, a0, a1, cK, cL, cM, ao, cN, ap, cO, cP, cQ, a2, a3, cR, aq int32
	var a4, cS, R, a5, ar, S, as, cT, cU, cV, a6, a7, a8, a9, ba, cW int32
	var bb, bc, at, bd, be, au, cX, bf, cY, bg, bh, av, aw, ax, ay, T int32
	var cZ, U, az, aA, aB, aC, aD, c0, bi, c1, c2, z, A, B, C, D int32
	var E, F, c3, c4, c5, c6, c7, c8, j, c9, da, db int32
	_ = cm
	o = 0
	bj = m.G1
	if bj == 2 {
		goto j
	}
	c = l0
	p = l1
	e = l2
	aE = o
	aF = o
	V = o
	aG = o
	G = o
k:
	bw = m.G1
	if bw == 2 {
		goto l
	}
	q = o
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	t = aE
	H = aF
	k = aG
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	d = p
	I = t
	J = H
	h = V
	f = G
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	Z = I
s:
	bN = m.G1
	aN = 0
	if base.B2i32(bN == aN)|base.B2i32(q == aN) != 0 {
		goto t
	}
u:
	al = Z
c:
	cz = m.G1
	if cz != 0 {
		goto v
	}
	P = base.B2i32(d&1 == 0)
w:
	cA = m.G1
	if P|cA != 0 {
		goto x
	}
	y = d >> 1
y:
	cE = m.G1
	if cE != 0 {
		goto z
	}
	am = base.B2i32(0 <= y)
A:
	cF = m.G1
	cG = m.G1
	if cG != 0 {
		goto B
	}
	if am != 0 {
		s = y
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if aW&8192 != 0 {
		goto C
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aX = cH
D:
	an = aX + y
	if 0 <= an {
		s = an
		goto d
	}
	aY = an
	aZ = 1
E:
	l = aY
	n = aZ
	a0 = base.B2i32(f == 0)
F:
	if a0 != 0 {
		goto G
	}
	a1 = 1
H:
	if a1 != 0 {
		goto I
	}
	ap = h
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	ar = c
	S = d
	as = ap
L:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(q == 3) != 0 {
		goto M
	}
N:
	cV = m.G1
	if cV == 0 {
		goto O
	}
	a6 = ar
	a7 = S
	a8 = l
	a9 = n
	ba = as
P:
	cW = m.G1
	if cW != 0 {
		goto Q
	}
	bb = e + 12
R:
	bc = a7
	at = a8
	bd = a9
	be = ba
	au = bb
S:
	cX = m.G1
	if cX == 0 {
		goto T
	}
	bg = au
	bh = be
U:
	av = bg
	aw = bc
	ax = at
	ay = bd
	T = bh
e:
	cZ = m.G1
	if cZ == 0 {
		goto V
	}
	U = av
	az = aw
	aA = ax
	aB = ay
	aC = T
	aD = f
f:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(q == 4) != 0 {
		goto W
	}
X:
	c2 = m.G1
	if c2 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 32
	bn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bo
	p = bv
	e = bp
	aE = bq
	aF = br
	V = bs
	aG = bt
	G = bu
	goto k
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = F
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = E
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 32
	m.StepsLeft = b
	return 0
l:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	q = bC
	goto m
n:
	bE = m.G0
	aH = bE - 16
	m.G0 = aH
	t = 1
	H = base.B2i32(c <= 0)
	k = aH
	goto o
p:
	if H != 0 {
		U = c
		az = p
		aA = t
		aB = H
		aC = V
		aD = G
		goto f
	}
	bG = base.B2i32(c == 1)
	if c == 1 {
		goto Z
	}
	aI = p + 4
	bH = *(*int32)(unsafe.Add(a, uint32(aI)))
	W = aI
	X = bH
	aJ = base.B2i32(c == 2)
aa:
	if aJ == 0 {
		U = c
		az = p
		aA = t
		aB = W
		aC = X
		aD = G
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	bJ = m.G0
	aK = 16
	Y = bJ - aK
	m.G0 = Y
	aL = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aL
	bK = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	bL = Fn8588(m, bK)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + aK
	d = bI
	I = base.B2i32(c != 2)
	J = W
	h = X
	f = base.B2i32(bL != 0)
	goto q
Z:
	W = bG
	X = 2
	aJ = t
	goto aa
r:
	if I != 0 {
		al = I
		goto c
	}
	aM = base.B2i32(f == 0)
	if f == 0 {
		al = aM
		goto c
	}
	Z = aM
	goto s
t:
	u = 0
	bO = m.G1
	if bO == 2 {
		goto ab
	}
	w = 16790842
	r = u
	aO = u
	aP = u
	aa = u
ac:
	bY = m.G1
	if bY == 2 {
		goto ad
	}
	K = u
ae:
	b5 = m.G1
	if b5 == 0 {
		goto af
	}
	ab = aO
	i = aP
ag:
	b9 = m.G1
	if b9 == 0 {
		goto ah
	}
	L = ab
ai:
	ca = m.G1
	aR = 0
	if base.B2i32(ca == aR)|base.B2i32(K == aR) != 0 {
		goto aj
	}
	N = L
ak:
	cd = m.G1
	if cd == 0 {
		goto al
	}
	O = aa
am:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(K == 1) != 0 {
		goto an
	}
	ac = r
ao:
	ci = m.G1
	if ci == 0 {
		goto ap
	}
	ad = w
	ae = ac
	af = N
aq:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(K == 2) != 0 {
		goto ar
	}
g:
	co = m.G1
	if co == 0 {
		goto as
	}
h:
	cy = m.G1
	if cy == 1 {
		z = c
		A = d
		B = Z
		C = J
		D = h
		E = f
		F = 0
		goto a
	}
	goto u
ab:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 20
	bS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	bU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = bT
	r = bX
	aO = bU
	aP = bV
	aa = bW
	goto ac
b:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ak
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aj
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 20
	goto h
ad:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	K = b4
	goto ae
af:
	b6 = m.G0
	aQ = b6 - 16
	m.G0 = aQ
	m.StepsLeft = b - 1
	b7 = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	ab = base.B2i32(b8 == 2)
	i = aQ
	goto ag
ah:
	if ab != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	L = i + 8
	goto ai
aj:
	m.StepsLeft = b - 1
	cb = Fn8830(m, L)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		ag = w
		ah = r
		ai = L
		aj = aa
		ak = 0
		goto b
	}
	N = cb
	goto ak
al:
	ce = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = ce
	goto am
an:
	m.StepsLeft = b - 1
	cg = Fn4000(m, 0, N, O, w, r)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ch = m.G1
	if ch == aS {
		ag = w
		ah = r
		ai = N
		aj = O
		ak = aS
		goto b
	}
	ac = cg
	goto ao
ap:
	cj = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	ck = *(*int32)(unsafe.Add(a, _consts[47]))
	ad = cj
	ae = ck
	af = i + 12
	goto aq
ar:
	aT = 1
	m.StepsLeft = b - 1
	cm = Fn8712(m, ad, ae, aT, af)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == aT {
		ag = ad
		ah = ae
		ai = af
		aj = O
		ak = 2
		goto b
	}
	goto g
as:
	m.G0 = i + 16
	goto h
v:
	P = al
	goto w
x:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(q == 1) != 0 {
		goto at
	}
	aV = P
au:
	y = aV
	goto y
at:
	m.StepsLeft = b - 1
	cC = Fn5901(m, d)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cD = m.G1
	if cD == aU {
		z = c
		A = d
		B = P
		C = J
		D = h
		E = f
		F = aU
		goto a
	}
	aV = cC
	goto au
z:
	am = J
	goto A
B:
	l = y
	n = am
	a0 = f
	goto F
d:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&8192 == 0 {
		goto av
	}
	if uint32(s) < uint32(int32(uint32(Q)>>15)&127) {
		a6 = c
		a7 = d
		a8 = s
		a9 = Q
		ba = h
		goto P
	}
aw:
	aY = s
	aZ = 0
	goto E
C:
	aX = int32(uint32(aW)>>15) & 127
	goto D
av:
	cI = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if cI <= s {
		goto aw
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bc = d
	at = s
	bd = Q
	be = h
	au = cJ
	goto S
G:
	a1 = cF
	goto H
I:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(q == 2) != 0 {
		goto ax
	}
	ao = h
ay:
	cN = m.G1
	if cN == 0 {
		av = c
		aw = d
		ax = l
		ay = n
		T = ao
		goto e
	}
	ap = ao
	goto J
ax:
	m.StepsLeft = b - 1
	cL = Fn8777(m, d)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		z = c
		A = d
		B = l
		C = n
		D = h
		E = f
		F = 2
		goto a
	}
	ao = cL
	goto ay
K:
	cP = base.B2i32(c != 1)
	if c != 1 {
		av = cP
		aw = d
		ax = l
		ay = n
		T = ap
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[48]))
	a2 = 0
	if n == a2 {
		aq = a2
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3&8192 != 0 {
		goto az
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aq = cR
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4&8192 != 0 {
		goto aA
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e+12)))
	R = cS
aB:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(k))) = l - aq
	a5 = 0 - R
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a5
	ar = a5
	S = cQ
	as = R
	goto L
az:
	aq = int32(uint32(a3)>>15) & 127
	goto i
aA:
	R = int32(uint32(a4)>>15) & 127
	goto aB
M:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16894019, k)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		z = ar
		A = S
		B = l
		C = n
		D = as
		E = f
		F = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bb = a6
	goto R
T:
	bf = at<<2 + au
	cY = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = bf
	bh = cY
	goto U
V:
	m.G0 = k + 16
	m.StepsLeft = b
	return T
W:
	bi = 1
	m.StepsLeft = b - 1
	Fn8601(m, U, bi, 2)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == bi {
		z = U
		A = az
		B = aA
		C = aB
		D = aC
		E = aD
		F = 4
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var s, c, h, i, j, S, t, u, v, T, w, U, V, W, x, y int32
	var X, Y, Z, aa, ab, z, ac, A, ad, B, k, l, C, ae, af, ag int32
	var ah, ai, D, E, F, aj, ak, e, al, am, d, n, G, an, H, I int32
	var ao, aR, ap, aq, J, ar, K, as, L, o, p, aS, N, aT, at, aU int32
	var au, aV, av, aw, q, ax, f int32
	var O, ay, aW, aX, az, aY, aZ, aA, aB, P, aC, a0, a1, aD, g, aE int64
	var a2, aF, aG, Q, aH, a3, aI, r, a4, aJ, a5, aK, a6, aL, aM, aN int64
	var aO, a7, aP, aQ, R int64
	s = 0
	O = base.I64_extend_i32_s(s - l6)
	if uint32(l3) < uint32(l5) {
		goto f
	}
	c = l5
g:
	if c == 0 {
		g = O
		goto b
	}
	if c != 1 {
		goto h
	}
	aC = O
	T = s
i:
	w = T << 2
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(l2+w))))
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(l4+w))))
	aD = a0 - a1 + aC
	*(*uint32)(unsafe.Add(a, uint32(l0+w))) = uint32(aD)
	g = aD >> 32
b:
	if uint32(l3) < uint32(l5) {
		goto j
	}
	if uint32(l3) <= uint32(l5) {
		R = g
		e = c
		goto c
	}
	ai = c << 2
	D = l2 + ai
	aO = g
	E = c
	F = l0 + ai
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 0 {
		d = E
		goto d
	}
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	aP = a7 - 1
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(aP)
	aj = 4
	aQ = aP >> 32
	ak = E + 1
	if l3 != ak {
		D = D + aj
		aO = aQ
		E = ak
		F = F + aj
		goto k
	}
	R = aQ
	e = l3
c:
	if R == 0 {
		d = e
		goto d
	}
	al = 1
	if uint32(l1) <= uint32(e) {
		f = al
		goto a
	}
	am = (l1 - e) << 2
	if am == 0 {
		f = al
		goto a
	}
	base.MemoryFill(m, l0+e<<2, int32(255), am)
	m.StepsLeft = b
	return 1
f:
	c = l3
	goto g
h:
	h = l0
	ay = O
	i = l4
	j = l2
	S = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	az = aW - aX + ay
	*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(az)
	t = 4
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(j+t))))
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(i+t))))
	aA = 32
	aB = aY - aZ + az>>(uint(aA)%64)
	*(*uint32)(unsafe.Add(a, uint32(h+t))) = uint32(aB)
	P = aB >> (uint(aA) % 64)
	u = 8
	v = S + 2
	if c&-2 != v {
		h = h + u
		ay = P
		i = i + u
		j = j + u
		S = v
		goto l
	}
	if c&1 == 0 {
		g = P
		goto b
	}
	aC = P
	T = v
	goto i
a:
	m.StepsLeft = b
	return f
d:
	n = 0
	if base.B2i32(l0 == l2)&base.B2i32(l1 == l3) != 0 {
		f = n
		goto a
	}
	if uint32(d) < uint32(l3) {
		goto m
	}
	q = d
n:
	if uint32(l1) <= uint32(q) {
		f = n
		goto a
	}
	ax = (l1 - q) << 2
	if ax == 0 {
		f = n
		goto a
	}
	base.MemoryFill(m, l0+q<<2, int32(0), ax)
	f = n
	goto a
j:
	U = (l5 - c) & 3
	if U == 0 {
		goto o
	}
	V = c << 2
	W = c
	aE = g
	x = l4 + V
	y = l0 + V
	X = U
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	aF = aE - a2
	*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(aF)
	Y = 4
	Z = 1
	aa = W + Z
	aG = aF >> 32
	ab = X - Z
	if ab != 0 {
		W = aa
		aE = aG
		x = x + Y
		y = y + Y
		X = ab
		goto p
	}
	z = aa
	Q = aG
q:
	if uint32(c-l5) <= 4294967292 {
		goto r
	}
	aN = Q
s:
	R = aN
	e = l5
	goto c
o:
	z = c
	Q = g
	goto q
r:
	ac = z << 2
	A = l4
	ad = z
	aH = Q
	B = l0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = ac + B
	l = A + ac
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	aI = aH - a3
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(aI)
	C = 4
	r = 32
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(l+C))))
	aJ = aI>>(uint(r)%64) - a4
	*(*uint32)(unsafe.Add(a, uint32(k+C))) = uint32(aJ)
	ae = 8
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(l+ae))))
	aK = aJ>>(uint(r)%64) - a5
	*(*uint32)(unsafe.Add(a, uint32(k+ae))) = uint32(aK)
	af = 12
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(l+af))))
	aL = aK>>(uint(r)%64) - a6
	*(*uint32)(unsafe.Add(a, uint32(k+af))) = uint32(aL)
	aM = aL >> (uint(r) % 64)
	ag = 16
	ah = ad + C
	if l5 != ah {
		A = A + ag
		ad = ah
		aH = aM
		B = B + ag
		goto t
	}
	aN = aM
	goto s
m:
	G = (l3 - d) & 3
	if G != 0 {
		goto u
	}
	J = d
v:
	if uint32(d-l3) <= 4294967292 {
		goto w
	}
e:
	q = l3
	goto n
u:
	an = d << 2
	H = l2 + an
	I = l0 + an
	ao = G
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aR
	ap = 4
	aq = ao - 1
	if aq != 0 {
		H = H + ap
		I = I + ap
		ao = aq
		goto x
	}
	J = d + G
	goto v
w:
	ar = J << 2
	K = l2
	as = J
	L = l0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = L + ar
	p = K + ar
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	N = 4
	aT = *(*int32)(unsafe.Add(a, uint32(p+N)))
	*(*int32)(unsafe.Add(a, uint32(o+N))) = aT
	at = 8
	aU = *(*int32)(unsafe.Add(a, uint32(p+at)))
	*(*int32)(unsafe.Add(a, uint32(o+at))) = aU
	au = 12
	aV = *(*int32)(unsafe.Add(a, uint32(p+au)))
	*(*int32)(unsafe.Add(a, uint32(o+au))) = aV
	av = 16
	aw = as + N
	if l3 != aw {
		K = K + av
		as = aw
		L = L + av
		goto y
	}
	goto e
	goto e
}
func Fn3261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bb, bc, bd, be, bf, q, bg, bh, bi, e, f, U, bj, bk, bl int32
	var bm, bn, bo, bp, V, bq, br, W, X, Y, Z, r, s, t, aa, u int32
	var c, ab, h, ac, ad, i, ae, v, bs, af, j, ag, ah, k, w, ai int32
	var bt, x, aj, ak, y, z, A, al, am, an, B, C, ao, ap, D, E int32
	var aq, ar, F, as, at, au, av, G, H, bu, bv, aw, ax, ay, bw, az int32
	var I, l, bx, aA, by, bz, bA, aB, bB, bC, bD, J, g, aC, aD, aE int32
	var K, aF, aG, aH, n, L, bE, N, aI, aJ, aK, aL, o, aM, p, aN int32
	var aO, aP, aQ, aR, aS, bF, O, P, bG, bH, bI, bJ, bK, bL, bM, Q int32
	var bN, bO, bP int32
	var R, aT, aU, aV, aW, bQ, S, bR, aX, bS, bT, aY, aZ, bU, a0, a1 int64
	var a2, bV, bW, a3, a4, T, bX, bY, a5, a6, a7, a8, a9, ba, bZ int64
	_ = by
	d = 0
	bb = m.G1
	if bb == 2 {
		goto e
	}
	e = l0
	f = l1
	U = d
f:
	bj = m.G1
	if bj == 2 {
		goto g
	}
	V = d
h:
	bq = m.G1
	if bq == 0 {
		goto i
	}
	u = d
	c = U
	ab = d
	h = d
	ac = d
	ad = d
	i = d
	ae = d
	v = d
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	G = e
	H = h
l:
	bu = m.G1
	if bu|G == 0 {
		goto m
	}
	aw = G
n:
	ax = aw
	ay = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto p
	}
	I = ax
	l = ay
q:
	bx = m.G1
	aA = 0
	if base.B2i32(bx == aA)|base.B2i32(V == aA) != 0 {
		goto r
	}
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
u:
	bC = m.G1
	if bC == 0 {
		goto a
	}
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
a:
	bG = m.G1
	if bG == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
e:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 12
	bf = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+8))
	e = bg
	f = bh
	U = bi
	goto f
z:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = I
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = c
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	m.StepsLeft = b
	return
g:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	V = bp
	goto h
i:
	br = m.G0
	W = br - 32
	m.G0 = W
	X = 2
	Y = f << (uint(X) % 32)
	Z = d
	r = d
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = Z + 1
	t = r + 4
	aa = *(*int32)(unsafe.Add(a, uint32(l2+r)))
	if aa == 0 {
		Z = s
		r = t
		goto A
	}
	u = s
	c = W
	ab = t
	h = aa
	ac = base.B2i32(l3 != s)
	ad = Y - 4
	i = t
	ae = l3 << (uint(X) % 32)
	v = Y
	goto j
k:
	if ac != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
		as = 4
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2 + i - as
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = e + i - as
		at = 1
		au = l3 - u + at
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
		av = f - u + at
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
		G = base.B2i32(10000 < uint32(av))
		H = au
		goto l
	}
	af = ab + (v - ae + e) - 8
	j = f - l3
	ag = e + i
	ah = 4
	k = ag - ah
	w = *(*int32)(unsafe.Add(a, uint32(f<<2+e-ah)))
	ai = h - 1
	if h&ai == 0 {
		goto B
	}
	if f == l3 {
		goto C
	}
	aY = base.I64_extend_i32_u(h)
	ap = j
	D = e + ad
	E = af
	aZ = base.I64_extend_i32_u(w)
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	a0 = bU | aZ<<32
	a1 = base.I64_div_u_s(a0, aY)
	*(*uint32)(unsafe.Add(a, uint32(D))) = uint32(a1)
	a2 = a0 - aY*a1
	aq = 4
	ar = ap - 1
	if ar != 0 {
		ap = ar
		D = D - aq
		E = E - aq
		aZ = a2
		goto D
	}
	F = base.I32_wrap_i64(a2)
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	goto a
B:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	x = bt & ai
	if f == l3 {
		F = x
		goto b
	}
	aj = l3<<2 + e
	R = base.I64_extend_i32_u(base.I32_clz(h) ^ 31)
	aT = base.I64_extend_i32_u(w)
	ak = 0
	if f != l3+1 {
		goto E
	}
	C = ak
	aX = aT
F:
	ao = 2
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(i+(e+v-(l3+C)<<(uint(ao)%32))-8))))
	bT = int64(uint64(bS|aX<<32) >> (uint(R) % 64))
	*(*uint32)(unsafe.Add(a, uint32(aj+(j+(C^-1))<<(uint(ao)%32)))) = uint32(bT)
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	goto a
E:
	y = ak
	z = af
	A = f<<2 + e - 4
	aU = aT
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 32
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	bQ = int64(uint64(aU<<(uint(aV)%64)|aW) >> (uint(R) % 64))
	*(*uint32)(unsafe.Add(a, uint32(A))) = uint32(bQ)
	al = 2
	am = (j + (y ^ 1073741822)) << (uint(al) % 32)
	S = int64(*(*uint32)(unsafe.Add(a, uint32(am+ag-4))))
	bR = int64(uint64(aW<<(uint(aV)%64)|S) >> (uint(R) % 64))
	*(*uint32)(unsafe.Add(a, uint32(aj+am))) = uint32(bR)
	an = 8
	B = y + al
	if j&-2 != B {
		y = B
		z = z - an
		A = A - an
		aU = S
		goto G
	}
	if j&1 == 0 {
		F = x
		goto b
	}
	C = B
	aX = S
	goto F
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	goto a
m:
	bv = base.B2i32(uint32(H) < 10001)
	if uint32(H) < 10001 {
		goto v
	}
	aw = bv
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	az = c + 12
	I = az
	l = az
	goto q
r:
	m.StepsLeft = b - 1
	by = Fn8092(m, 1783, I, 1784, l, 6)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto z
	}
	goto s
t:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bB = base.B2i32(aB == 6)
	if aB == 6 {
		ax = bB
		ay = l
		goto o
	}
	goto u
w:
	J = *(*int32)(unsafe.Add(a, uint32(c+20)))
	g = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aC = 2
	aD = g << (uint(aC) % 32)
	aE = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aG = 1
	if uint32(g) <= uint32(aG) {
		goto H
	}
	aH = g
I:
	n = aF
	L = K + (aF<<(uint(aC)%32) - aD) - aE
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bE != 0 {
		goto K
	}
	N = K + n<<2
	aI = N - 4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(J+aD-aE)))
	if aJ == aK {
		o = -1
		goto c
	}
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(N-8))))
	bW = base.I64_div_u_s(bV|base.I64_extend_i32_u(aJ)<<32, base.I64_extend_i32_u(aK))
	aL = base.I32_wrap_i64(bW)
	if aL != 0 {
		o = aL
		goto c
	}
	O = 0
d:
	P = n - 1
	*(*int32)(unsafe.Add(a, uint32(K+P<<2))) = O
	if uint32(g) < uint32(P) {
		n = P
		L = L - 4
		goto J
	}
L:
	goto a
H:
	aH = aG
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = n
	goto L
c:
	aM = N + (g^-1)<<2
	a3 = 0
	p = 0
	aN = aH
	a4 = a3
	T = a3
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = p + L
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(aO))))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(p+J))))
	a5 = bY*base.I64_extend_i32_u(o) + a4
	a6 = a5 & 4294967295
	a7 = bX + (T - a6)
	if T != a6 {
		goto N
	}
O:
	a8 = 32
	a9 = int64(uint64(a5) >> (uint(a8) % 64))
	ba = a7 >> (uint(a8) % 64)
	aP = aN - 1
	if aP != 0 {
		p = p + 4
		aN = aP
		a4 = a9
		T = ba
		goto M
	}
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(aI))))
	if ba-a9 == 0-bZ {
		O = o
		goto d
	}
	aQ = o
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = aQ - 1
	aS = 0
	m.StepsLeft = b - 1
	bF = Fn3256(m, aM, g, aM, g, J, g, aS)
	a = m.M
	b = m.StepsLeft
	if bF == aS {
		aQ = aR
		goto P
	}
	O = aR
	goto d
N:
	*(*uint32)(unsafe.Add(a, uint32(aO))) = uint32(a7)
	goto O
x:
	m.G0 = c + 32
	goto y
}
func Fn3567(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, bd, be, bf, bg, bh, n, bi, bj, bk, bl, f, o, ad, ae, bm int32
	var bn, bo, bp, bq, br, bs, h, bt, bu, af, bv, P, b, bw, bx, by int32
	var p, bz, ag, i, bA, bB, bC, bD, bE, q, bF, bG, bH, bI, r, ah int32
	var ai, aj, bJ, bK, bL, bM, bN, bO, bP, ak, bQ, bR, Q, al, am, an int32
	var ao, ap, bS, s, bT, aq, t, ar, u, bU, as, bV, at, au, av, aw int32
	var ax, bW, R, S, bX, ay, bY, bZ, b0, b1, b2, b3, b4, b5, v, b6 int32
	var b7, b8, b9, ca, cb, az, aA, aB, w, cc, cd, T, ce, aC, cf, aD int32
	var aE, U, d, cg, x, ch, ci, cj, j, ck, aF, cl, cm, aG, cn, y int32
	var co, aH, aI, cp, cq, z, cr, A, cs, k, ct, cu, cv, cw, cx, B int32
	var cy, cz, cA, cB, C, aJ, aK, aL, cC, cD, cE, cF, cG, cH, cI, aM int32
	var cJ, cK, V, aN, aO, aP, aQ, aR, cL, D, cM, aS, E, aT, F, cN int32
	var aU, cO, aV, aW, aX, aY, aZ, cP, W, X, cQ, a0, cR, cS, cT, cU int32
	var cV, cW, cX, cY, G, cZ, c0, c1, c2, a1, c3, c4, Y, Z, c5, a2 int32
	var g, c6, e, c7, c8, a3, c9, da, db, H, dc, dd, aa, de, a4, df int32
	var ab, dg, dh, ac, di, dj, dk, a5, I, dl, J, K, L, N, dm, dn int32
	var do, dp, dq, dr, O, ds, dt, du int32
	var a6, a7, a8, a9, ba, bb, bc int64
	l = 0
	bd = m.G1
	if bd == 2 {
		goto l
	}
	f = l0
	o = l
	ad = l
	ae = l
m:
	bm = m.G1
	if bm == 2 {
		goto n
	}
	h = l
o:
	bt = m.G1
	if bt == 0 {
		goto p
	}
	P = ad
	b = ae
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	p = P
s:
	bz = m.G1
	ag = 0
	if base.B2i32(bz == ag)|base.B2i32(h == ag) != 0 {
		goto t
	}
u:
	ca = m.G1
	if ca == 0 {
		goto v
	}
	aD = o
	aE = p
w:
	U = aD
	d = aE
c:
	cg = m.G1
	if cg != 0 {
		goto x
	}
	x = base.B2i32(d == 0)
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	j = x
A:
	ck = m.G1
	if j != 0 {
		goto B
	}
	aF = 1
C:
	if aF != 0 {
		goto D
	}
	aI = j
E:
	cp = m.G1
	if cp == 0 {
		goto F
	}
	z = aI
G:
	cr = m.G1
	if cr == 0 {
		goto H
	}
	A = z
I:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 2) != 0 {
		goto J
	}
K:
	a1 = A
L:
	c3 = m.G1
	if c3 == 0 {
		goto M
	}
	ab = a1
N:
	dg = m.G1
	if dg == 0 {
		goto O
	}
	ac = f
P:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
	a5 = ab
R:
	I = a5
b:
	dl = m.G1
	if dl == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = bi
	o = bl
	ad = bj
	ae = bk
	goto m
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = N
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(O))) = J
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 16
	m.StepsLeft = c
	return 0
n:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	h = bs
	goto o
p:
	bu = m.G0
	af = bu - 80
	m.G0 = af
	bv = *(*int32)(unsafe.Add(a, _consts[10]))
	P = base.B2i32(bv == 0)
	b = af
	goto q
r:
	if P != 0 {
		p = b + 16
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f+68)))
	by = *(*int32)(unsafe.Add(a, uint32(bx&16777215<<4)+uint32(_consts[49])))
	U = o
	d = by
	goto c
t:
	i = 0
	bA = m.G1
	if bA == 2 {
		goto T
	}
	r = p
	ah = i
	ai = i
	aj = i
U:
	bJ = m.G1
	if bJ == 2 {
		goto V
	}
	ak = i
W:
	bQ = m.G1
	if bQ == 0 {
		goto X
	}
	aq = i
	t = ah
	ar = ai
	u = aj
Y:
	bU = m.G1
	if bU == 0 {
		goto Z
	}
	S = ar
aa:
	bX = m.G1
	ay = 0
	if base.B2i32(bX == ay)|base.B2i32(ak == ay) != 0 {
		goto ab
	}
d:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
e:
	b9 = m.G1
	if b9 == 1 {
		J = f
		K = o
		L = p
		N = 0
		goto a
	}
	goto u
T:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = bF
	ah = bI
	ai = bG
	aj = bH
	goto U
ad:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	goto e
V:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	ak = bP
	goto W
X:
	bR = m.G0
	Q = bR - 16
	m.G0 = Q
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	if am != 0 {
		s = am
		goto f
	}
	an = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = an
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(an+28)))
	if ap == ao {
		s = ao
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	s = bS
f:
	bT = *(*int32)(unsafe.Add(a, uint32(al+44)))
	aq = base.B2i32(s != bT)
	t = Q
	ar = s
	u = al
	goto Y
Z:
	if aq == 0 {
		goto ae
	}
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	if au != 0 {
		R = au
		goto g
	}
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if ax == aw {
		R = aw
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	R = bW
g:
	S = R
	goto aa
ae:
	as = u + 48
	bV = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bV + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	goto d
ab:
	m.StepsLeft = c - 1
	Fn9086(m, S, u, r)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto ad
	}
	goto d
ac:
	m.G0 = t + 16
	goto e
v:
	cb = *(*int32)(unsafe.Add(a, uint32(f+68)))
	az = *(*int32)(unsafe.Add(a, uint32(cb&16777215<<4)+uint32(_consts[49])))
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	if aA != 0 {
		U = aA
		d = az
		goto c
	}
	aB = b + 16
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	cc = *(*int32)(unsafe.Add(a, uint32(w+184)))
	cd = *(*int32)(unsafe.Add(a, uint32(w+44)))
	if cc == cd {
	}
	T = w + 48
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	aC = ce - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aC
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if cf == 0 {
		goto af
	}
ag:
	aD = aB
	aE = az
	goto w
af:
	*(*int32)(unsafe.Add(a, uint32(w+44))) = 0
	goto ag
x:
	x = U
	goto y
z:
	if x != 0 {
		ab = x
		goto N
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d+68)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci&16777215<<4)+uint32(_consts[50])))
	j = cj
	goto A
B:
	aF = ck
	goto C
D:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 1) != 0 {
		goto ah
	}
	y = j
ai:
	co = m.G1
	aH = 0
	if base.B2i32(co == aH)&base.B2i32(y < aH) != 0 {
		I = y
		goto b
	}
	aI = y
	goto E
ah:
	m.StepsLeft = c - 1
	cm = Fn3567(m, d)
	a = m.M
	c = m.StepsLeft
	aG = 1
	cn = m.G1
	if cn == aG {
		J = f
		K = j
		L = d
		N = aG
		goto a
	}
	y = cm
	goto ai
F:
	cq = *(*int32)(unsafe.Add(a, _consts[10]))
	z = cq
	goto G
H:
	if z != 0 {
		a1 = z
		goto L
	}
	A = b + 12
	goto I
J:
	k = 0
	ct = m.G1
	if ct == 2 {
		goto aj
	}
	C = A
	aJ = k
	aK = k
	aL = k
ak:
	cC = m.G1
	if cC == 2 {
		goto al
	}
	aM = k
am:
	cJ = m.G1
	if cJ == 0 {
		goto an
	}
	aS = k
	E = aJ
	aT = aK
	F = aL
ao:
	cN = m.G1
	if cN == 0 {
		goto ap
	}
	X = aT
aq:
	cQ = m.G1
	a0 = 0
	if base.B2i32(cQ == a0)|base.B2i32(aM == a0) != 0 {
		goto ar
	}
h:
	cS = m.G1
	if cS == 0 {
		goto as
	}
i:
	c2 = m.G1
	if c2 == 1 {
		J = f
		K = A
		L = d
		N = 2
		goto a
	}
	goto K
aj:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 16
	cx = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(B)))
	cz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = cy
	aJ = cB
	aK = cz
	aL = cA
	goto ak
at:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 16
	goto i
al:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aM = cI
	goto am
an:
	cK = m.G0
	V = cK - 16
	m.G0 = V
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
	if aO != 0 {
		D = aO
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aP
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	if aR == aQ {
		D = aQ
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	D = cL
j:
	cM = *(*int32)(unsafe.Add(a, uint32(aN+44)))
	aS = base.B2i32(D != cM)
	E = V
	aT = D
	F = aN
	goto ao
ap:
	if aS == 0 {
		goto au
	}
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	if aW != 0 {
		W = aW
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aX
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	if aZ == aY {
		W = aY
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	W = cP
k:
	X = W
	goto aq
au:
	aU = F + 48
	cO = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cO + 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	goto h
ar:
	m.StepsLeft = c - 1
	Fn9086(m, X, F, C)
	a = m.M
	c = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto at
	}
	goto h
as:
	m.G0 = E + 16
	goto i
M:
	c4 = *(*int32)(unsafe.Add(a, uint32(f+68)))
	Y = c4 & 16777215
	Z = Y << 4
	c5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[50])))
	if c5 == 0 {
		goto av
	}
aw:
	db = *(*int32)(unsafe.Add(a, _consts[10]))
	if db != 0 {
		I = Y
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	dc = *(*int32)(unsafe.Add(a, uint32(H+184)))
	dd = *(*int32)(unsafe.Add(a, uint32(H+44)))
	if dc == dd {
	}
	aa = H + 48
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	a4 = de - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a4
	*(*int32)(unsafe.Add(a, uint32(b+12))) = a4
	df = *(*int32)(unsafe.Add(a, uint32(aa)))
	if df == 0 {
		goto ax
	}
ay:
	I = Y
	goto b
av:
	a2 = 8
	g = d + a2
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	a6 = *(*int64)(unsafe.Add(a, uint32(g)))
	a7 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	a9 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	ba = *(*int64)(unsafe.Add(a, uint32(g)+32))
	bb = *(*int64)(unsafe.Add(a, uint32(g)+40))
	bc = *(*int64)(unsafe.Add(a, uint32(g)+48))
	e = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[14])))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(e+56))) = bc
	*(*int64)(unsafe.Add(a, uint32(e+48))) = bb
	*(*int64)(unsafe.Add(a, uint32(e+40))) = ba
	*(*int64)(unsafe.Add(a, uint32(e+32))) = a9
	*(*int64)(unsafe.Add(a, uint32(e+24))) = a8
	*(*int64)(unsafe.Add(a, uint32(e+16))) = a7
	a3 = e + a2
	*(*int64)(unsafe.Add(a, uint32(a3))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c6
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(e - -64))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[50]))) = da
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(H+44))) = 0
	goto ay
O:
	dh = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ac = dh
	goto P
Q:
	m.StepsLeft = c - 1
	dj = Fn3571(m, ac)
	a = m.M
	c = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		J = ac
		K = ab
		L = d
		N = 3
		goto a
	}
	a5 = dj
	goto R
S:
	m.G0 = b + 80
	m.StepsLeft = c
	return I
}
func Fn3758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, bL, bM, bN, bO, bP, v, bQ, bR, bS, bT, bU, t, w, aT, aU int32
	var x, bV, bW, bX, bY, bZ, b0, b1, g, b2, b3, aq, b4, b5, aV, aW int32
	var y, h, I, b6, b7, aX, b8, b9, aY, i, ca, J, cb, K, cc, ar int32
	var aZ, cd, ce, cf, cg, ch, z, ci, cj, ck, cl, cm, L, as, at, au int32
	var av, cn, co, cp, cq, cr, cs, ct, cu, a0, a1, cv, cw, a2, cx, cy int32
	var cz, cA, cB, cC, cD, A, cE, cF, cG, a3, a4, cH, c, cI, j, cJ int32
	var B, N, a5, cK, cL, aw, cM, cN, cO, cP, cQ, ax, cR, cS, cT, C int32
	var a6, a7, cU, cV, cW, cX, cY, cZ, c0, a8, c1, a9, c2, O, P, c3 int32
	var ba, ay, c4, c5, r, c6, az, bb, c7, bc, bd, c8, c9, da, db, dc int32
	var dd, aA, de, df, dg, be, dh, bf, k, di, aB, dj, dk, bg, bh, bi int32
	var Q, dl, aC, dm, dn, do, dp, dq, R, dr, ds, dt, du, u, s, bj int32
	var bk, dv, dw, dx, dy, dz, dA, dB, D, dC, dD, bl, e, S, dE, bm int32
	var dF, bn, dG, dH, aD, dI, f, dJ, E, dK, dL, dM, dN, bo, dO, aE int32
	var dP, F, dQ, T, U, dR, dS, dT, dU, dV, V, dW, bp, dX, dY, bq int32
	var aF, dZ, W, X, Y, Z, d0, d1, d2, d3, d4, d5, aa, d6, d7, d8 int32
	var br, d9, aG, ea, ab, G, eb, ac, ec, ed, ee, ef, eg, eh, ad, ei int32
	var ej, ek, el, ae, aH, aI, aJ, em, en, eo, ep, eq, er, es, et, bs int32
	var bt, eu, ev, bu, ew, ex, ey, ez, eA, eB, eC, af, eD, eE, eF, bv int32
	var eG, bw, d, aK, eH, aL, eI, eJ, ag, eK, bx, ah, eL, eM, eN, eO int32
	var eP, eQ, ai, eR, eS, eT, eU, aj, aM, aN, aO, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, by, bz, e3, e4, bA, e5, e6, e7, e8, e9, fa, fb, ak int32
	var fc, fd, fe, bB, ff, al, fg, fh, am, fi, fj, fk, bC, fl, fm, bD int32
	var an, aP, fn, fo, bE, bF, bG, aQ, ao, aR, fp, bH, bI, bJ, bK, fq int32
	var fr, aS, fs, ft, fu, l, n, o, p, q, fv, fw, fx, fy, fz, fA int32
	var H, fB, fC, fD int32
	ap = 0
	bL = m.G1
	if bL == 2 {
		goto m
	}
	t = l0
	w = l1
	aT = l2
	aU = ap
	x = ap
n:
	bV = m.G1
	if bV == 2 {
		goto o
	}
	g = ap
p:
	b2 = m.G1
	if b2 == 0 {
		goto q
	}
	y = w
	h = aT
	I = aU
r:
	b6 = m.G1
	if b6|I == 0 {
		i = y >> 1
		goto s
	}
	b7 = m.G1
	aX = 0
	if base.B2i32(b7 == aX)|base.B2i32(g == aX) != 0 {
		goto t
	}
	aY = I
u:
	i = aY
s:
	ca = m.G1
	if ca != 0 {
		goto v
	}
	J = base.B2i32(i <= 0)
w:
	cb = m.G1
	if cb == 0 {
		goto x
	}
	K = J
y:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	c = t
A:
	cI = m.G1
	if cI != 0 {
		goto B
	}
	j = base.B2i32(c == 2)
C:
	cJ = m.G1
	if cJ == 0 {
		goto D
	}
	B = K
	N = i
E:
	a5 = 1
	cK = m.G1
	if cK|N == 0 {
		k = B<<(uint(a5)%32) | a5
		goto F
	}
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	bf = B
H:
	k = bf
F:
	di = m.G1
	if di == 0 {
		goto I
	}
	aB = N
J:
	dj = m.G1
	if dj|aB == 0 {
		goto K
	}
	Q = aB
L:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
	aG = k
N:
	ea = m.G1
	if ea == 0 {
		d = aG
		aK = Q
		goto O
	}
	ab = aG
	G = Q
c:
	eb = m.G1
	if eb != 0 {
		goto P
	}
	ac = h + 12
Q:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	bw = ac
S:
	d = bw
	aK = G
O:
	eH = m.G1
	if eH != 0 {
		goto T
	}
	aL = base.B2i32(d&1 == 0)
U:
	eI = m.G1
	if eI == 0 {
		goto V
	}
	ah = aL
W:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
	al = ah
Y:
	fg = m.G1
	if fg == 0 {
		goto Z
	}
	am = aK
aa:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(g == 6) != 0 {
		goto ab
	}
	bC = al
ac:
	fl = m.G1
	if fl == 0 {
		goto ad
	}
	bD = am
ae:
	an = bC
	aP = bD
af:
	fn = m.G1
	if fn == 0 {
		goto ag
	}
	bF = an
	bG = d
ah:
	aQ = bF
	ao = bG
	aR = aP
e:
	fp = m.G1
	if fp == 0 {
		goto ai
	}
	bH = aQ
	bI = ao
	bJ = aR
	bK = j
aj:
	fq = m.G1
	if fq == 0 {
		goto ak
	}
	aS = bH
al:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
an:
	fu = m.G1
	if fu == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	bR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	t = bQ
	w = bU
	aT = bR
	aU = bS
	x = bT
	goto n
a:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = q
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = p
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 20
	m.StepsLeft = b
	return 0
o:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	g = b1
	goto p
q:
	b3 = m.G0
	aq = b3 - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if b4&32 != 0 {
		goto ap
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(w+20)))
	aV = b5
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	y = aW
	h = aq
	I = base.B2i32(aW&1 == 0)
	goto r
ap:
	aV = w + 12
	goto aq
t:
	m.StepsLeft = b - 1
	b8 = Fn5901(m, y)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		l = t
		n = y
		o = I
		p = x
		q = 0
		goto a
	}
	aY = b8
	goto u
v:
	J = y
	goto w
x:
	if J != 0 {
		bH = t
		bI = J
		bJ = i
		bK = x
		goto aj
	}
	K = 2
	goto y
z:
	ar = 0
	aZ = 2
	cd = m.G1
	if cd == aZ {
		goto ar
	}
	L = t
	as = 3121
	at = ar
	au = ar
	av = aZ
as:
	cn = m.G1
	co = m.G1
	if co == 2 {
		goto at
	}
	a0 = ar
au:
	if base.B2i32(cn == 0)|base.B2i32(a0 == 0) != 0 {
		goto av
	}
	a2 = L
aw:
	cx = m.G1
	if cx == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = 1
	cH = m.G1
	if cH == a4 {
		l = t
		n = K
		o = i
		p = x
		q = a4
		goto a
	}
	c = a3
	goto A
ar:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(z)))
	cj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(z)+16))
	L = ci
	as = cj
	at = ck
	au = cl
	av = cm
	goto as
ay:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = a1
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(A))) = L
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = av
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	a3 = 0
	goto f
at:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	a0 = cu
	goto au
av:
	a1 = 0
	m.StepsLeft = b - 1
	cv = Fn8637(m, L, as, at, au, av, a1)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto ay
	}
	a2 = cv
	goto aw
ax:
	a3 = a2
	goto f
B:
	j = x
	goto C
D:
	if j != 0 {
		aQ = c
		ao = K
		aR = i
		goto e
	}
	B = 1 - i
	N = base.B2i32(1073741825 < uint32(i))
	goto E
G:
	aw = 0
	cM = m.G1
	if cM == 2 {
		goto az
	}
	C = B
	a6 = aw
	a7 = aw
aA:
	cU = m.G1
	if cU == 2 {
		goto aB
	}
	a8 = aw
aC:
	c1 = m.G1
	if c1 == 0 {
		goto aD
	}
	O = a6
	P = a7
aE:
	c3 = m.G1
	ba = 0
	if base.B2i32(c3 == ba)|base.B2i32(a8 == ba) != 0 {
		goto aF
	}
	r = O
aG:
	c6 = m.G1
	if c6 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dh = m.G1
	if dh == 1 {
		l = c
		n = B
		o = N
		p = j
		q = 2
		goto a
	}
	bf = be
	goto H
az:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 12
	cQ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(ax)))
	cS = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	C = cR
	a6 = cS
	a7 = cT
	goto aA
aI:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = C
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = P
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 12
	be = 0
	goto g
aB:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a8 = c0
	goto aC
aD:
	a9 = C >> 31
	c2 = *(*int32)(unsafe.Add(a, _consts[51]))
	O = c2
	P = a9 ^ C - a9
	goto aE
aF:
	ay = 1
	m.StepsLeft = b - 1
	c4 = Fn3252(m, O, ay, ay)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == ay {
		goto aI
	}
	r = c4
	goto aG
aH:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if az&16384 != 0 {
		goto aJ
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = P
	bc = az
	bd = 1
aK:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = bd
	if C < 0 {
		goto aL
	}
aM:
	be = r
	goto g
aJ:
	bb = az&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	bc = bb
	bd = P
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(r))) = bc & -8193
	goto aM
I:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	aB = c & 1
	goto J
K:
	dk = base.B2i32(c == 0)
	if c == 0 {
		ab = k
		G = dk
		goto c
	}
	bg = c & 2
	if bg != 0 {
		ab = k
		G = bg
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = base.B2i32(bh&31 != 10)
	if bh&31 != 10 {
		ab = k
		G = bi
		goto c
	}
	Q = bi
	goto L
M:
	aC = 0
	dm = m.G1
	if dm == 2 {
		goto aN
	}
	u = c
	s = k
	bj = aC
	bk = aC
aO:
	dv = m.G1
	if dv == 2 {
		goto aP
	}
	D = aC
aQ:
	dC = m.G1
	if dC == 0 {
		goto aR
	}
	e = bj
	S = bk
aS:
	dE = m.G1
	if S != 0 {
		goto aT
	}
	bm = 1
aU:
	if bm != 0 {
		goto aV
	}
	f = u
aW:
	dJ = m.G1
	if dJ != 0 {
		goto aX
	}
	E = base.B2i32(f == 0)
aY:
	dK = m.G1
	if dK == 0 {
		goto aZ
	}
a0:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(D == 1) != 0 {
		goto a1
	}
	aE = f
a2:
	dP = m.G1
	if dP == 0 {
		aF = aE
		goto h
	}
	F = aE
d:
	dQ = m.G1
	if dQ == 0 {
		goto a3
	}
	T = F
	U = s
a4:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(D == 2) != 0 {
		goto a5
	}
a6:
	dT = m.G1
	if dT == 0 {
		goto a7
	}
	V = T
a8:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(D == 3) != 0 {
		goto a9
	}
	bq = V
ba:
	aF = bq
h:
	dZ = m.G1
	if dZ == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d9 = m.G1
	if d9 == 1 {
		l = c
		n = k
		o = Q
		p = j
		q = 3
		goto a
	}
	aG = br
	goto N
aN:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(R)))
	ds = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(R)+12))
	du = *(*int32)(unsafe.Add(a, uint32(R)+4))
	u = dr
	s = du
	bj = ds
	bk = dt
	goto aO
b:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = Z
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Y
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	br = 0
	goto i
aP:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	D = dB
	goto aQ
aR:
	dD = m.G0
	bl = dD - 16
	m.G0 = bl
	e = bl
	S = base.B2i32(u&1 == 0)
	goto aS
aT:
	bm = dE
	goto aU
aV:
	dF = m.G1
	bn = 0
	if base.B2i32(dF == bn)|base.B2i32(D == bn) != 0 {
		goto bc
	}
	aD = u
bd:
	dI = m.G1
	if dI == 0 {
		aF = aD
		goto h
	}
	f = aD
	goto aW
bc:
	m.StepsLeft = b - 1
	dG = Fn5918(m, u, s)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		W = u
		X = s
		Y = S
		Z = 0
		goto b
	}
	aD = dG
	goto bd
aX:
	E = S
	goto aY
aZ:
	if E != 0 {
		F = f
		goto d
	}
	if f&2 != 0 {
		F = f
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if dL&31 != 10 {
		F = f
		goto d
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	dN = Fn3309(m, f, s)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dO = m.G1
	if dO == bo {
		W = f
		X = s
		Y = E
		Z = bo
		goto b
	}
	aE = dN
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	T = e + 12
	U = e + 8
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5883(m, T, U)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		W = T
		X = U
		Y = E
		Z = 2
		goto b
	}
	goto a6
a7:
	dU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = dV
	goto a8
a9:
	bp = 1
	m.StepsLeft = b - 1
	dX = Fn8625(m, V, 43, bp, e)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == bp {
		W = V
		X = U
		Y = E
		Z = 3
		goto b
	}
	bq = dX
	goto ba
bb:
	m.G0 = e + 16
	br = aF
	goto i
P:
	ac = ab
	goto Q
R:
	ed = m.G1
	if ed == 2 {
		goto be
	}
	ae = c
	aH = 43
	aI = 1
	aJ = ac
bf:
	em = m.G1
	en = m.G1
	if en == 2 {
		goto bg
	}
	bs = 0
bh:
	if base.B2i32(em == 0)|base.B2i32(bs == 0) != 0 {
		goto bi
	}
	bu = ae
bj:
	ew = m.G1
	if ew == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eG = m.G1
	if eG == 1 {
		l = c
		n = ac
		o = G
		p = j
		q = 4
		goto a
	}
	bw = bv
	goto S
be:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 16
	eh = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(ad)))
	ej = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	el = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = ei
	aH = ej
	aI = ek
	aJ = el
	goto bf
bl:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aJ
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 16
	bv = 0
	goto j
bg:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bs = et
	goto bh
bi:
	bt = 1
	m.StepsLeft = b - 1
	eu = Fn8649(m, ae, aH, aI, aJ, bt)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == bt {
		goto bl
	}
	bu = eu
	goto bj
bk:
	bv = bu
	goto j
T:
	aL = c
	goto U
V:
	if aL != 0 {
		goto k
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if eJ&1 != 0 {
		goto k
	}
	ag = 1
	eK = base.B2i32(ag < d)
	if ag < d {
		aQ = eK
		ao = d
		aR = ag
		goto e
	}
	if d != 1 {
		goto bm
	}
	bx = 0
bn:
	an = bx
	aP = ag
	goto af
k:
	ah = h + 8
	goto W
bm:
	bx = -1
	goto bn
X:
	eM = m.G1
	if eM == 2 {
		goto bo
	}
	aj = d
	aM = 135
	aN = 1
	aO = ah
bp:
	eV = m.G1
	eW = m.G1
	if eW == 2 {
		goto bq
	}
	by = 0
br:
	if base.B2i32(eV == 0)|base.B2i32(by == 0) != 0 {
		goto bs
	}
	bA = aj
bt:
	e5 = m.G1
	if e5 == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ff = m.G1
	if ff == 1 {
		l = ah
		n = d
		o = aK
		p = j
		q = 5
		goto a
	}
	al = bB
	goto Y
bo:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 16
	eQ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(ai)))
	eS = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = eR
	aM = eS
	aN = eT
	aO = eU
	goto bp
bv:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aO
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 16
	bB = 0
	goto l
bq:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	by = e2
	goto br
bs:
	bz = 1
	m.StepsLeft = b - 1
	e3 = Fn8649(m, aj, aM, aN, aO, bz)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == bz {
		goto bv
	}
	bA = e3
	goto bt
bu:
	bB = bA
	goto l
Z:
	fh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = fh
	goto aa
ab:
	m.StepsLeft = b - 1
	fj = Fn3263(m, al, d, am)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		l = al
		n = d
		o = am
		p = j
		q = 6
		goto a
	}
	bC = fj
	goto ac
ad:
	fm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bD = fm
	goto ae
ag:
	fo = base.B2i32(an == -1)
	if an == -1 {
		goto bw
	}
	bE = d
bx:
	bF = fo
	bG = bE
	goto ah
bw:
	bE = aP
	goto bx
ai:
	m.G0 = h + 16
	m.StepsLeft = b
	return ao
ak:
	fr = *(*int32)(unsafe.Add(a, _consts[8]))
	aS = fr
	goto al
am:
	m.StepsLeft = b - 1
	Fn3993(m, aS, 16864656, 0)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		l = aS
		n = bI
		o = bJ
		p = bK
		q = 7
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, bp, bq, br, bs, bt, h, bu, bv, bw, bx, by, bz, bA, aG, e int32
	var w, x, aH, aI, aa, bB, bC, bD, bE, bF, bG, bH, i, bI, bJ, aJ int32
	var aK, ab, bK, ac, aL, ad, aM, bL, z, bM, ae, bN, bO, aN, bP, aO int32
	var bQ, aP, o, A, f, bR, bS, bT, aQ, af, bU, bV, bW, bX, bY, B int32
	var bZ, b0, b1, b2, j, C, aR, ag, b3, b4, b5, b6, b7, b8, b9, ah int32
	var ca, cb, D, cc, aS, cd, ce, g, cf, ai, cg, ch, aT, ci, cj, aU int32
	var ck, aV, aW, aX, cl, cm, cn, co, cp, cq, E, cr, cs, ct, aj, cu int32
	var aY, d, cv, aZ, a0, F, k, l, cw, G, cx, ak, cy, cz, al, cA int32
	var am, c, cB, cC, H, I, cD, a1, cE, cF, cG, cH, cI, J, cJ, cK int32
	var cL, cM, K, an, ao, ap, cN, cO, cP, cQ, cR, cS, cT, cU, a2, a3 int32
	var cV, cW, a4, cX, cY, cZ, c0, c1, c2, c3, L, c4, c5, c6, a5, c7 int32
	var aq, c8, a6, ar, c9, as, a7, at, a8, da, N, db, au, dc, dd, a9 int32
	var de, ba, df, av, dg, y, O, dh, di, P, Q, dj, dk, dl, dm, dn int32
	var do, R, dp, dq, dr, ds, S, aw, ax, ay, dt, du, dv, dw, dx, dy int32
	var dz, dA, bb, bc, dB, dC, bd, dD, dE, dF, dG, dH, dI, dJ, T, dK int32
	var dL, dM, be, dN, bf, dO, bg, az, dP, aA, bh, aB, bi, dQ, U, dR int32
	var aC, dS, dT, bj, dU, bk, dV, aD, V, W, X, dW, bl, dX, dY, aE int32
	var dZ, Y, bm, bn, d0, d1, aF, d2, d3, d4, bo, d5, d6, p, q, r int32
	var s, t, u, v, d7, d8, d9, ea, eb, ec, n, ed, ee, ef int32
	_ = d3
	Z = 0
	bp = m.G1
	if bp == 2 {
		goto l
	}
	aG = l0
	e = l1
	w = l2
	x = l3
	aH = l4
	aI = Z
	aa = Z
m:
	bB = m.G1
	if bB == 2 {
		goto n
	}
	i = Z
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	o = aG
	A = aH
	f = aI
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
s:
	bT = m.G1
	aQ = 0
	if base.B2i32(bT == aQ)|base.B2i32(i == aQ) != 0 {
		goto t
	}
	aY = A
u:
	d = aY
d:
	cv = m.G1
	if cv == 0 {
		goto v
	}
	F = w
	k = x
	l = aa
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	G = o
y:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	al = e
A:
	cA = m.G1
	if cA == 0 {
		goto B
	}
	am = G
	c = al
C:
	cB = m.G1
	if cB == 0 {
		goto D
	}
	H = am
	I = F
E:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	aq = I
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	y = H
	O = aq
I:
	dh = m.G1
	if dh == 0 {
		goto J
	}
	P = y
	Q = O
K:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(i == 3) != 0 {
		goto L
	}
	bf = P
M:
	dO = m.G1
	if dO == 0 {
		goto N
	}
	V = bf
	W = c
	X = Q
O:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
	aE = X
Q:
	dZ = m.G1
	if dZ == 0 {
		goto R
	}
	Y = V
	bm = W
	bn = aE
S:
	d0 = m.G1
	if d0 == 0 {
		goto T
	}
	aF = bm
U:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 5) != 0 {
		goto V
	}
W:
	bo = Y
X:
	d5 = m.G1
	if d5 == 0 {
		goto Y
	}
e:
	d6 = m.G1
	if d6 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 28
	bt = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	by = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = bu
	e = bA
	w = bv
	x = bw
	aH = bx
	aI = by
	aa = bz
	goto m
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = v
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = u
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 28
	m.StepsLeft = b
	return 0
n:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	i = bH
	goto o
p:
	bJ = m.G0
	aJ = bJ - 32
	m.G0 = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK&2048 != 0 {
		goto aa
	}
	ab = 0
	bK = m.G0
	ac = bK - 16
	m.G0 = ac
	aL = *(*int32)(unsafe.Add(a, _consts[10]))
	if aL == ab {
		goto ab
	}
	z = aL
ac:
	if z != 0 {
		goto ad
	}
ae:
	ae = z
f:
	m.StepsLeft = b - 1
	bN = Fn4448(m, ae)
	a = m.M
	b = m.StepsLeft
	aN = bN
af:
	m.StepsLeft = b - 1
	Fn4543(m, aN, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + 16
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = bP
ag:
	if aO&8192 != 0 {
		goto ah
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aP = bQ
ai:
	o = aP
	A = 2
	f = aJ
	goto q
aa:
	aO = aK
	goto ag
aj:
	bO = *(*int32)(unsafe.Add(a, uint32(z+328)))
	aN = bO
	goto af
ab:
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ad
	if ad == 0 {
		ae = ab
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	if aM == 0 {
		ae = ab
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	z = bL
	goto ac
ad:
	bM = *(*int32)(unsafe.Add(a, _consts[11]))
	if bM == 0 {
		goto aj
	}
	goto ae
ah:
	aP = e + 12
	goto ai
r:
	switch w {
	case 0:
		d = A
		goto d
	case 1:
		goto ak
	default:
	}
	goto s
ak:
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	d = bS
	goto d
t:
	af = 0
	bU = m.G1
	if bU == 2 {
		goto al
	}
	j = w
	C = x
	aR = af
	ag = af
am:
	b3 = m.G1
	if b3 == 2 {
		goto an
	}
	ah = af
ao:
	ca = m.G1
	if ca == 0 {
		goto ap
	}
	D = aR
aq:
	cc = m.G1
	aS = 0
	if base.B2i32(cc == aS)|base.B2i32(ah == aS) != 0 {
		goto ar
	}
	g = D
as:
	cf = m.G1
	if cf != 0 {
		goto at
	}
	ai = base.B2i32(j <= 0)
au:
	cg = m.G1
	if cg == 0 {
		goto av
	}
aw:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(ah == 1) != 0 {
		goto ax
	}
ay:
	cj = m.G1
	if cj == 0 {
		goto az
	}
b:
	ck = m.G1
	if ck == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cu = m.G1
	if cu == 1 {
		p = o
		q = e
		r = w
		s = x
		t = A
		u = aa
		v = 0
		goto a
	}
	aY = aj
	goto u
al:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	b0 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = bZ
	C = b2
	aR = b0
	ag = b1
	goto am
g:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aX
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aW
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	aj = 0
	goto c
an:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ah = b9
	goto ao
ap:
	cb = *(*int32)(unsafe.Add(a, _consts[27]))
	D = cb
	goto aq
ar:
	m.StepsLeft = b - 1
	cd = Fn3063(m, D, j)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aV = D
		aW = ag
		aX = 0
		goto g
	}
	g = cd
	goto as
at:
	ai = ag
	goto au
av:
	if ai != 0 {
		goto b
	}
	if C == 0 {
		goto b
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3067(m, g, 0, j, C, g)
	a = m.M
	b = m.StepsLeft
	aT = 1
	ci = m.G1
	if ci == aT {
		aV = g
		aW = ai
		aX = aT
		goto g
	}
	goto ay
az:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g+12))) = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aU&-4161537 | j<<15
	aj = g
	goto c
aA:
	aj = g
	goto c
v:
	aZ = o + 4
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	F = aZ
	k = a0
	l = base.B2i32(a0 != 10)
	goto w
x:
	if l != 0 {
		am = o
		c = e
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	G = o + 8
	goto y
z:
	ak = 1
	m.StepsLeft = b - 1
	cy = Fn3065(m, ak, f)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == ak {
		p = G
		q = e
		r = F
		s = k
		t = d
		u = l
		v = ak
		goto a
	}
	al = cy
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(G))) = al
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
	cC = *(*int32)(unsafe.Add(a, uint32(am)))
	H = cC
	I = f + 24
	goto E
F:
	a1 = 2
	cE = m.G1
	if cE == a1 {
		goto aB
	}
	K = H
	an = 3569
	ao = a1
	ap = I
aC:
	cN = m.G1
	cO = m.G1
	if cO == 2 {
		goto aD
	}
	a2 = 0
aE:
	if base.B2i32(cN == 0)|base.B2i32(a2 == 0) != 0 {
		goto aF
	}
	a4 = K
aG:
	cX = m.G1
	if cX == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c7 = m.G1
	if c7 == 1 {
		p = H
		q = c
		r = I
		s = k
		t = d
		u = l
		v = 2
		goto a
	}
	aq = a5
	goto G
aB:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 16
	cI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(J)))
	cK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cJ
	an = cK
	ao = cL
	ap = cM
	goto aC
aI:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ap
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	a5 = 0
	goto h
aD:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	a2 = cU
	goto aE
aF:
	a3 = 1
	m.StepsLeft = b - 1
	cV = Fn8649(m, K, an, ao, ap, a3)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == a3 {
		goto aI
	}
	a4 = cV
	goto aG
aH:
	a5 = a4
	goto h
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&2048 != 0 {
		goto aJ
	}
	ar = 0
	c9 = m.G0
	as = c9 - 16
	m.G0 = as
	a7 = *(*int32)(unsafe.Add(a, _consts[10]))
	if a7 == ar {
		goto aK
	}
	N = a7
aL:
	if N != 0 {
		goto aM
	}
aN:
	au = N
i:
	m.StepsLeft = b - 1
	dc = Fn4448(m, au)
	a = m.M
	b = m.StepsLeft
	a9 = dc
aO:
	m.StepsLeft = b - 1
	Fn4543(m, a9, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + 16
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = de
aP:
	if ba&8192 != 0 {
		goto aQ
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+20)))
	av = df
aR:
	dg = *(*int32)(unsafe.Add(a, uint32(av+16)))
	y = av
	O = base.B2i32(base.B2i32(aq&-3 != 0) == base.B2i32(dg != 0))
	goto I
aJ:
	ba = a6
	goto aP
aS:
	dd = *(*int32)(unsafe.Add(a, uint32(N+328)))
	a9 = dd
	goto aO
aK:
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	if at == 0 {
		au = ar
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if a8 == 0 {
		au = ar
		goto i
	}
	da = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	N = da
	goto aL
aM:
	db = *(*int32)(unsafe.Add(a, _consts[11]))
	if db == 0 {
		goto aS
	}
	goto aN
aQ:
	av = c + 12
	goto aR
J:
	if O != 0 {
		Y = y
		bm = c
		bn = O
		goto S
	}
	di = *(*int32)(unsafe.Add(a, uint32(y+12)))
	P = y + 8
	Q = di
	goto K
L:
	dk = m.G1
	if dk == 2 {
		goto aT
	}
	S = Q
	aw = 136
	ax = 1
	ay = P
aU:
	dt = m.G1
	du = m.G1
	if du == 2 {
		goto aV
	}
	bb = 0
aW:
	if base.B2i32(dt == 0)|base.B2i32(bb == 0) != 0 {
		goto aX
	}
	bd = S
aY:
	dD = m.G1
	if dD == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dN = m.G1
	if dN == 1 {
		p = P
		q = c
		r = Q
		s = k
		t = d
		u = l
		v = 3
		goto a
	}
	bf = be
	goto M
aT:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(R)))
	dq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = dp
	aw = dq
	ax = dr
	ay = ds
	goto aU
a0:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ay
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	be = 0
	goto j
aV:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bb = dA
	goto aW
aX:
	bc = 1
	m.StepsLeft = b - 1
	dB = Fn8649(m, S, aw, ax, ay, bc)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bc {
		goto a0
	}
	bd = dB
	goto aY
aZ:
	be = bd
	goto j
N:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg&2048 != 0 {
		goto a1
	}
	az = 0
	dP = m.G0
	aA = dP - 16
	m.G0 = aA
	bh = *(*int32)(unsafe.Add(a, _consts[10]))
	if bh == az {
		goto a2
	}
	U = bh
a3:
	if U != 0 {
		goto a4
	}
a5:
	aC = U
k:
	m.StepsLeft = b - 1
	dS = Fn4448(m, aC)
	a = m.M
	b = m.StepsLeft
	bj = dS
a6:
	m.StepsLeft = b - 1
	Fn4543(m, bj, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = aA + 16
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = dU
a7:
	if bk&8192 != 0 {
		goto a8
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aD = dV
a9:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	V = aD
	W = aD + 8
	X = f + 16
	goto O
a1:
	bk = bg
	goto a7
ba:
	dT = *(*int32)(unsafe.Add(a, uint32(U+328)))
	bj = dT
	goto a6
a2:
	aB = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aB
	if aB == 0 {
		aC = az
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	if bi == 0 {
		aC = az
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	U = dQ
	goto a3
a4:
	dR = *(*int32)(unsafe.Add(a, _consts[11]))
	if dR == 0 {
		goto ba
	}
	goto a5
a8:
	aD = c + 12
	goto a9
P:
	bl = 1
	m.StepsLeft = b - 1
	dX = Fn3065(m, bl, X)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == bl {
		p = V
		q = W
		r = X
		s = k
		t = d
		u = l
		v = 4
		goto a
	}
	aE = dX
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(W))) = aE
	bo = V
	goto X
T:
	d1 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	aF = d1
	goto U
V:
	m.StepsLeft = b - 1
	d3 = Fn3077(m, aF, d)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		p = Y
		q = aF
		r = bn
		s = k
		t = d
		u = l
		v = 5
		goto a
	}
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(bo+4))) = d
	goto e
Z:
	m.G0 = f + 32
	m.StepsLeft = b
	return 2
}
func Fn3794(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, bY, bZ, b0, b1, b2, i, b3, b4, b5, b6, c, e, aU, aV, b7 int32
	var b8, b9, ca, cb, cc, cd, q, ce, cf, aW, ah, y, cg, ch, aX, aY int32
	var aZ, g, ci, a0, cj, a1, ck, cl, cm, cn, co, a2, cp, N, cq, cr int32
	var cs, ct, cu, cv, cw, ai, cx, a3, cy, cz, cA, a4, a5, cB, a6, cC int32
	var cD, cE, a7, cF, cG, cH, cI, cJ, cK, a8, cL, cM, cN, cO, cP, cQ int32
	var a9, cR, cS, cT, cU, cV, aj, cW, cX, d, ba, cY, cZ, c0, c1, c2 int32
	var c3, c4, r, c5, ak, c6, c7, bb, bc, al, c8, bd, c9, da, be, db int32
	var dc, s, dd, de, bf, df, dg, dh, di, dj, dk, dl, dm, dn, bg, do int32
	var dp, bh, dq, z, A, dr, ds, dt, du, dv, dw, am, dx, dy, dz, bi int32
	var dA, dB, an, dC, bj, ao, dD, O, dE, dF, dG, dH, dI, P, dJ, dK int32
	var dL, bk, bl, bm, dM, dN, dO, dP, dQ, dR, dS, ap, dT, dU, aq, bn int32
	var dV, Q, R, ar, dW, bo, dX, dY, j, dZ, as, d0, d1, d2, bp, d3 int32
	var d4, bq, br, bs, d5, d6, d7, d8, d9, ea, S, eb, ec, ed, bt, ee int32
	var B, ef, T, eg, eh, ei, ej, ek, el, U, em, en, eo, ep, V, at int32
	var au, av, eq, er, es, et, eu, ev, ew, ex, bu, bv, ey, ez, bw, eA int32
	var eB, eC, eD, eE, eF, eG, W, eH, eI, eJ, bx, eK, aw, eL, ax, by int32
	var eM, bz, bA, k, X, eN, ay, eO, az, eP, eQ, Y, eR, eS, eT, eU int32
	var eV, Z, eW, eX, eY, bB, bC, bD, eZ, e0, e1, e2, e3, e4, e5, aA int32
	var e6, e7, aB, bE, e8, aa, ab, aC, e9, bF, fa, fb, l, fc, aD, fd int32
	var fe, ff, bG, fg, fh, bH, bI, bJ, fi, fj, fk, fl, fm, fn, ac, fo int32
	var fp, fq, bK, fr, bL, ad, fs, ft, bM, fu, C, D, E, fv, fw, fx int32
	var fy, fz, fA, n, fB, fC, fD int32
	var aE, fE, fF, fG, o, t, u, fH, aF, fI, v, bN, bO, bP, bQ, bR float64
	var aG, aH, fJ, p, fK, fL, aI, aJ, fM, aK, aL, bS, fN, F, w, aM float64
	var aN, fO, G, fP, aO, bT, fQ, bU, f, aP, h, ae, aQ, fR, aR, H float64
	var af, bV, aS, bW, fS, I, J, K float64
	var fT, x, bX, aT, L int64
	ag = 0
	aE = float64(0)
	bY = m.G1
	if bY == 2 {
		goto r
	}
	c = l0
	e = l1
	aU = ag
	aV = ag
	o = aE
	t = aE
	u = aE
	x = 0
s:
	b7 = m.G1
	if b7 == 2 {
		goto t
	}
	q = ag
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	ah = aU
	y = aV
w:
	cg = m.G1
	if cg == 0 {
		goto x
	}
	g = ah
y:
	ci = m.G1
	if ci == 0 {
		goto z
	}
A:
	cj = m.G1
	a1 = 0
	if base.B2i32(cj == a1)|base.B2i32(q == a1) != 0 {
		goto B
	}
	aG = o
C:
	cP = m.G1
	if cP == 0 {
		k = c
		X = g
		f = aG
		goto g
	}
	aH = aG
D:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(q == 1) != 0 {
		goto E
	}
	aM = aH
F:
	dB = m.G1
	if dB == 0 {
		k = c
		X = g
		f = aM
		goto g
	}
	an = g
	aN = aM
i:
	dC = m.G1
	if dC == 0 {
		goto G
	}
	ao = an
	G = aN
H:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(q == 2) != 0 {
		goto I
	}
	B = ao
J:
	ef = m.G1
	if ef == 0 {
		goto K
	}
	T = c
L:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(q == 3) != 0 {
		goto M
	}
	aw = T
N:
	eL = m.G1
	if eL == 0 {
		goto O
	}
	ax = aw
	by = B
	bT = G
P:
	eM = m.G1
	if eM == 0 {
		goto Q
	}
	bA = by
	bU = bT
R:
	k = ax
	X = bA
	f = bU
g:
	eN = m.G1
	if eN == 0 {
		goto S
	}
	ay = X
	h = t
	ae = u
	aT = x
T:
	eO = m.G1
	if eO == 0 {
		goto U
	}
	az = ay
V:
	eP = m.G1
	if eP == 0 {
		goto W
	}
	aQ = f
X:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(q == 4) != 0 {
		goto Y
	}
	bL = k
Z:
	ad = bL
	H = aQ
h:
	fs = m.G1
	if fs == 0 {
		goto aa
	}
	af = H
ab:
	ft = m.G1
	if ft == 0 {
		goto ac
	}
b:
	fu = m.G1
	if fu == 0 {
		goto ad
	}
ae:
	m.StepsLeft = b
	return
r:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 48
	b2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fE = *(*float64)(unsafe.Add(a, uint32(i)+12))
	fF = *(*float64)(unsafe.Add(a, uint32(i)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fG = *(*float64)(unsafe.Add(a, uint32(i)+32))
	fT = *(*int64)(unsafe.Add(a, uint32(i)+40))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = b3
	e = b6
	aU = b4
	aV = b5
	o = fE
	t = fF
	u = fG
	x = fT
	goto s
c:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = E
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = D
	*(*float64)(unsafe.Add(a, uint32(n)+12)) = I
	*(*float64)(unsafe.Add(a, uint32(n)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = y
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = L
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 48
	m.StepsLeft = b
	return
t:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	q = cd
	goto u
v:
	cf = m.G0
	aW = cf - 16
	m.G0 = aW
	ah = base.B2i32(c == 0)
	y = aW
	goto w
x:
	if ah != 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = ch & 31
af:
	g = aZ - 4
	goto y
j:
	aX = base.I32_rotl(c, int32(31))
	if uint32(aX) <= 5 {
		goto ag
	}
ah:
	aZ = c&1 | 20
	goto af
ag:
	aY = int32(1) << (uint(aX) % 32) & 43
	if aY != 0 {
		an = aY
		aN = o
		goto i
	}
	goto ah
z:
	switch g {
	case 0:
		ax = c
		by = g
		bT = o
		goto P
	default:
		an = g
		aN = o
		goto i
	case 6:
	case 11:
		aH = o
		goto D
	case 17:
		goto ai
	}
	goto A
ai:
	a0 = c >> 1
	k = c
	X = a0
	f = base.F64_convert_i32_s(a0)
	goto g
B:
	ck = m.G1
	if ck == 2 {
		goto aj
	}
	N = c
	aF = float64(0)
ak:
	cq = m.G1
	if cq == 2 {
		goto al
	}
	ai = 0
am:
	cx = m.G1
	a3 = 0
	if base.B2i32(cx == a3)|base.B2i32(ai == a3) != 0 {
		goto an
	}
	v = aF
ao:
	cz = m.G1
	cA = m.G1
	if cA != 0 {
		goto ap
	}
	a4 = base.F64_ne(base.F64_abs(v), math.Float64frombits(uint64(0x7ff0000000000000)))
aq:
	if a4 != 0 {
		goto ar
	}
	a5 = 1
as:
	if a5 != 0 {
		goto at
	}
	bP = v
au:
	cE = m.G1
	if cE == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cO = m.G1
	if cO == 1 {
		C = c
		D = g
		I = o
		J = t
		K = u
		L = x
		E = 0
		goto c
	}
	aG = bR
	goto C
aj:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(a2)))
	fH = *(*float64)(unsafe.Add(a, uint32(a2)+4))
	N = cp
	aF = fH
	goto ak
l:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = a7
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = N
	*(*float64)(unsafe.Add(a, uint32(a8)+4)) = bQ
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	bR = float64(0)
	goto k
al:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ai = cw
	goto am
an:
	m.StepsLeft = b - 1
	fI = Fn3301(m, N)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		bQ = aF
		a7 = 0
		goto l
	}
	v = fI
	goto ao
ap:
	a4 = N
	goto aq
ar:
	a5 = cz
	goto as
at:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(ai == 1) != 0 {
		goto aw
	}
ax:
	cD = m.G1
	if cD != 0 {
		goto ay
	}
	if base.F64_lt(v, float64(0)) != 0 {
		goto az
	}
	bN = math.Float64frombits(uint64(0x7ff0000000000000))
aA:
	bO = bN
aB:
	bP = bO
	goto au
aw:
	m.StepsLeft = b - 1
	Fn4006(m, 16883574, 0)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cC = m.G1
	if cC == a6 {
		bQ = v
		a7 = a6
		goto l
	}
	goto ax
ay:
	bO = v
	goto aB
az:
	bN = math.Float64frombits(uint64(0xfff0000000000000))
	goto aA
av:
	bR = bP
	goto k
E:
	a9 = 0
	cR = m.G1
	if cR == 2 {
		goto aC
	}
	d = c
	ba = a9
	p = float64(0)
aD:
	cY = m.G1
	if cY == 2 {
		goto aE
	}
	r = a9
aF:
	c5 = m.G1
	if c5 != 0 {
		goto aG
	}
	ak = base.B2i32(d == 0)
aH:
	c6 = m.G1
	if c6 == 0 {
		goto aI
	}
	al = ak
aJ:
	c8 = m.G1
	bd = 0
	if base.B2i32(c8 == bd)|base.B2i32(r == bd) != 0 {
		goto aK
	}
aL:
	da = m.G1
	if da == 0 {
		goto aM
	}
	be = al
aN:
	db = m.G1
	if db == 0 {
		goto aO
	}
	s = be
aP:
	dd = m.G1
	if dd == 0 {
		goto aQ
	}
aR:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(r == 1) != 0 {
		goto aS
	}
	aI = p
aT:
	dg = m.G1
	if dg == 0 {
		goto aU
	}
	aJ = aI
aV:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(r == 2) != 0 {
		goto aW
	}
	aK = aJ
aX:
	dj = m.G1
	if dj == 0 {
		goto aY
	}
	aL = aK
aZ:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(r == 3) != 0 {
		goto a0
	}
a1:
	dm = m.G1
	if dm == 0 {
		goto a2
	}
	bS = aL
a3:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(r == 4) != 0 {
		goto a4
	}
	bh = d
a5:
	dq = m.G1
	if dq == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bi = 1
	dA = m.G1
	if dA == bi {
		C = c
		D = g
		I = aH
		J = t
		K = u
		L = x
		E = bi
		goto c
	}
	aM = w
	goto F
aC:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 16
	cV = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aj)))
	cX = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	fJ = *(*float64)(unsafe.Add(a, uint32(aj)+8))
	d = cW
	ba = cX
	p = fJ
	goto aD
d:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = A
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(am))) = d
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = z
	*(*float64)(unsafe.Add(a, uint32(am)+8)) = F
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	w = float64(0)
	goto a
aE:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	r = c4
	goto aF
aG:
	ak = ba
	goto aH
aI:
	if ak == 0 {
		goto a7
	}
a8:
	bb = 0
	bc = base.B2i32(d&1 == bb)
	if bc == bb {
		goto a9
	}
	al = bc
	goto aJ
a7:
	c7 = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		be = c7
		goto aN
	}
	goto a8
a9:
	w = base.F64_convert_i32_s(d >> 1)
	goto a
aK:
	m.StepsLeft = b - 1
	Fn4036(m, d, 16798879)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		z = al
		F = p
		A = 0
		goto d
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	s = dc&31 - 4
	goto aP
aQ:
	switch s {
	case 0:
		goto ba
	case 1:
		aL = p
		goto aZ
	default:
		bS = p
		goto a3
	case 6:
	case 11:
		aJ = p
		goto aV
	}
	goto aR
ba:
	fK = *(*float64)(unsafe.Add(a, uint32(d+12)))
	w = fK
	goto a
aS:
	m.StepsLeft = b - 1
	fL = Fn3300(m, d)
	a = m.M
	b = m.StepsLeft
	bf = 1
	df = m.G1
	if df == bf {
		z = s
		F = p
		A = bf
		goto d
	}
	aI = fL
	goto aT
aU:
	w = aI
	goto a
aW:
	m.StepsLeft = b - 1
	fM = Fn6115(m, d)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		z = s
		F = aJ
		A = 2
		goto d
	}
	aK = fM
	goto aX
aY:
	w = aK
	goto a
a0:
	m.StepsLeft = b - 1
	Fn4036(m, d, 16798879)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		z = s
		F = aL
		A = 3
		goto d
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	bg = 4
	m.StepsLeft = b - 1
	do = Fn6094(m, d, bg, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		z = s
		F = bS
		A = bg
		goto d
	}
	bh = do
	goto a5
a6:
	fN = *(*float64)(unsafe.Add(a, uint32(bh+12)))
	w = fN
	goto a
G:
	bj = e + 16
	fO = *(*float64)(unsafe.Add(a, uint32(bj)))
	ao = bj
	G = fO
	goto H
I:
	O = 0
	dE = m.G1
	if dE == 2 {
		goto bb
	}
	aO = G
	bk = O
	bl = O
	bm = O
bc:
	dM = m.G1
	if dM == 2 {
		goto bd
	}
	ap = O
be:
	dT = m.G1
	if dT == 0 {
		goto bf
	}
	Q = bk
	R = bl
	ar = bm
bg:
	dW = m.G1
	bo = 0
	if base.B2i32(dW == bo)|base.B2i32(ap == bo) != 0 {
		goto bh
	}
	j = Q
bi:
	dZ = m.G1
	if dZ == 0 {
		goto bj
	}
	as = R
bk:
	d0 = m.G1
	if d0 == 0 {
		goto bl
	}
bm:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(ap == 1) != 0 {
		goto bn
	}
e:
	d4 = m.G1
	if d4 == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ee = m.G1
	if ee == 1 {
		C = c
		D = ao
		I = G
		J = t
		K = u
		L = x
		E = 2
		goto c
	}
	B = bt
	goto J
bb:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 20
	dI = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dI)))
	fP = *(*float64)(unsafe.Add(a, uint32(P)))
	dJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aO = fP
	bk = dL
	bl = dJ
	bm = dK
	goto bc
n:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bs
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*float64)(unsafe.Add(a, uint32(S))) = aO
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = ar
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 20
	bt = 0
	goto m
bd:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	ap = dS
	goto be
bf:
	dU = m.G0
	aq = dU - 16
	m.G0 = aq
	bn = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bn
	dV = *(*int32)(unsafe.Add(a, _consts[53]))
	Q = bn
	R = dV
	ar = aq
	goto bg
bh:
	m.StepsLeft = b - 1
	dX = Fn4462(m, Q, R, 4, 20)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		bq = Q
		br = R
		bs = 0
		goto n
	}
	j = dX
	goto bi
bj:
	*(*float64)(unsafe.Add(a, uint32(j+12))) = aO
	as = base.B2i32(j == 0)
	goto bk
bl:
	if as != 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if d1&8 != 0 {
		goto e
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn8431(m, j)
	a = m.M
	b = m.StepsLeft
	bp = 1
	d3 = m.G1
	if d3 == bp {
		bq = j
		br = as
		bs = bp
		goto n
	}
	goto e
bo:
	m.G0 = ar + 16
	bt = j
	goto m
K:
	*(*int32)(unsafe.Add(a, uint32(e+36))) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	T = y + 12
	goto L
M:
	eh = m.G1
	if eh == 2 {
		goto bp
	}
	V = B
	at = 43
	au = 1
	av = T
bq:
	eq = m.G1
	er = m.G1
	if er == 2 {
		goto br
	}
	bu = 0
bs:
	if base.B2i32(eq == 0)|base.B2i32(bu == 0) != 0 {
		goto bt
	}
	bw = V
bu:
	eA = m.G1
	if eA == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eK = m.G1
	if eK == 1 {
		C = T
		D = B
		I = G
		J = t
		K = u
		L = x
		E = 3
		goto c
	}
	aw = bx
	goto N
bp:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 16
	el = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(U)))
	en = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = em
	at = en
	au = eo
	av = ep
	goto bq
bw:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = av
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 16
	bx = 0
	goto o
br:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	bu = ex
	goto bs
bt:
	bv = 1
	m.StepsLeft = b - 1
	ey = Fn8649(m, V, at, au, av, bv)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == bv {
		goto bw
	}
	bw = ey
	goto bu
bv:
	bx = bw
	goto o
O:
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	goto b
Q:
	bz = ax + 12
	fQ = *(*float64)(unsafe.Add(a, uint32(bz)))
	bA = bz
	bU = fQ
	goto R
S:
	aP = *(*float64)(unsafe.Add(a, uint32(e+16)))
	if base.F64_ne(aP, aP) != 0 {
		goto b
	}
	bX = base.I64_reinterpret_f64(f)
	ay = base.B2i32(uint64(bX&9223372036854775807) < 9218868437227405312)
	h = aP
	ae = base.F64_abs(f)
	aT = bX
	goto T
U:
	if ay != 0 {
		af = f
		goto ab
	}
	az = base.F64_ne(ae, math.Float64frombits(uint64(0x7ff0000000000000)))
	goto V
W:
	if az != 0 {
		ad = k
		H = f
		goto h
	}
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		ad = k
		H = f
		goto h
	}
	if 0 <= base.I64_reinterpret_f64(h)^aT {
		ad = k
		H = f
		goto h
	}
	aQ = math.Float64frombits(uint64(0x7ff8000000000000))
	goto X
Y:
	Y = 0
	eR = m.G1
	if eR == 2 {
		goto bx
	}
	aR = h
	bB = Y
	bC = Y
	bD = Y
by:
	eZ = m.G1
	if eZ == 2 {
		goto bz
	}
	aA = Y
bA:
	e6 = m.G1
	if e6 == 0 {
		goto bB
	}
	aa = bB
	ab = bC
	aC = bD
bC:
	e9 = m.G1
	bF = 0
	if base.B2i32(e9 == bF)|base.B2i32(aA == bF) != 0 {
		goto bD
	}
	l = aa
bE:
	fc = m.G1
	if fc == 0 {
		goto bF
	}
	aD = ab
bG:
	fd = m.G1
	if fd == 0 {
		goto bH
	}
bI:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(aA == 1) != 0 {
		goto bJ
	}
f:
	fh = m.G1
	if fh == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fr = m.G1
	if fr == 1 {
		C = k
		D = az
		I = aQ
		J = h
		K = ae
		L = aT
		E = 4
		goto c
	}
	bL = bK
	goto Z
bx:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 20
	eV = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eV)))
	fR = *(*float64)(unsafe.Add(a, uint32(Z)))
	eW = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	eY = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aR = fR
	bB = eY
	bC = eW
	bD = eX
	goto by
q:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = bJ
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*float64)(unsafe.Add(a, uint32(ac))) = aR
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = aC
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 20
	bK = 0
	goto p
bz:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	aA = e5
	goto bA
bB:
	e7 = m.G0
	aB = e7 - 16
	m.G0 = aB
	bE = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bE
	e8 = *(*int32)(unsafe.Add(a, _consts[53]))
	aa = bE
	ab = e8
	aC = aB
	goto bC
bD:
	m.StepsLeft = b - 1
	fa = Fn4462(m, aa, ab, 4, 20)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		bH = aa
		bI = ab
		bJ = 0
		goto q
	}
	l = fa
	goto bE
bF:
	*(*float64)(unsafe.Add(a, uint32(l+12))) = aR
	aD = base.B2i32(l == 0)
	goto bG
bH:
	if aD != 0 {
		goto f
	}
	if l&3 != 0 {
		goto f
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if fe&8 != 0 {
		goto f
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn8431(m, l)
	a = m.M
	b = m.StepsLeft
	bG = 1
	fg = m.G1
	if fg == bG {
		bH = l
		bI = aD
		bJ = bG
		goto q
	}
	goto f
bK:
	m.G0 = aC + 16
	bK = l
	goto p
aa:
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	*(*float64)(unsafe.Add(a, uint32(e+16))) = H
	goto b
ac:
	bV = base.F64_abs(h)
	if base.F64_eq(bV, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
	aS = base.F64_add(af, h)
	*(*float64)(unsafe.Add(a, uint32(e+16))) = aS
	bM = e + 24
	if base.F64_ge(bV, ae) != 0 {
		goto bL
	}
	bW = base.F64_add(h, base.F64_sub(af, aS))
bM:
	fS = *(*float64)(unsafe.Add(a, uint32(bM)))
	*(*float64)(unsafe.Add(a, uint32(bM))) = base.F64_add(bW, fS)
	goto b
bL:
	bW = base.F64_add(af, base.F64_sub(h, aS))
	goto bM
ad:
	m.G0 = y + 16
	goto ae
}
func Fn3830(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cs, ct, cu, cv, cw, y, cx, cy, cz, cA, cB, cC, c, be, G int32
	var bf, H, I, cD, cE, cF, cG, cH, cI, cJ, e, cK, cL, bg, z, f int32
	var cM, cN, bh, bi, J, aB, K, cO, L, bj, aC, aD, aE, cP, bk, cQ int32
	var cR, bl, aF, cS, bm, cT, A, bn, cU, cV, bo, ae, N, s, h, cW int32
	var aG, cX, cY, cZ, c0, c1, B, c2, c3, c4, c5, c6, c7, t, af, aH int32
	var ag, bp, bq, c8, c9, da, db, dc, dd, de, br, df, dg, bs, ah, d int32
	var dh, bt, bu, di, bv, aI, aJ, aK, dj, bw, dk, dl, aL, dm, dn, do int32
	var aM, dp, dq, dr, ds, dt, du, dv, C, dw, dx, dy, bx, by, dz, bz int32
	var dA, ai, dB, dC, aN, bA, bB, O, u, dD, bC, dE, aO, dF, dG, dH int32
	var dI, dJ, aP, dK, dL, dM, g, bD, bE, dN, dO, dP, dQ, dR, dS, dT int32
	var aQ, dU, dV, bF, bG, P, dW, aj, D, dX, bH, dY, dZ, aR, d0, d1 int32
	var d2, bI, d3, bJ, d4, bK, bL, d5, d6, d7, d8, d9, ea, aS, eb, ec int32
	var ed, bM, ee, i, ef, aT, bN, bO, ak, eg, eh, ei, bP, aU, bQ, bR int32
	var aV, ej, j, Q, R, S, bS, aW, al, bT, bU, aX, am, bV, bW, bX int32
	var v, k, w, an, ek, ao, ap, aY, aZ, bY, a0, bZ, b0, a1, T, U int32
	var V, W, X, Y, aq, ar, b1, b2, a2, b3, b4, b5, as, at, el, b6 int32
	var em, en, au, eo, ep, eq, av, er, b7, es, et, eu, ev, ew, a3, ex int32
	var ey, ez, a4, Z, a5, eA, eB, eC, eD, eE, eF, eG, a6, eH, eI, aw int32
	var eJ, b8, b9, eK, eL, ax, eM, eN, a7, eO, eP, ca, eQ, cb, eR, cc int32
	var cd, ce, eS, eT, eU, eV, eW, eX, a8, eY, eZ, e0, cf, e1, a9, e2 int32
	var ay, cg, e3, ba, ch, e4, e5, ci, az, aA, bb, e6, e7, e8, cj, bc int32
	var ck, cl, cm, e9, E, aa, ab, ac, ad, fa, fb, fc, cn, co, cp, cq int32
	var cr, fd, fe, bd, ff, fg, fh, l, n, o, p, q, r, fi, fj, fk int32
	var fl, fm, fn, F, fo, fp, fq int32
	_ = em
	x = 0
	cs = m.G1
	if cs == 2 {
		goto q
	}
	c = l0
	be = x
	G = x
	bf = x
	H = x
	I = x
r:
	cD = m.G1
	if cD == 2 {
		goto s
	}
	e = x
t:
	cK = m.G1
	if cK == 0 {
		goto u
	}
	z = be
	f = bf
v:
	cM = m.G1
	if cM == 0 {
		goto w
	}
	J = z
	aB = G
	K = H
x:
	cO = m.G1
	if cO == 0 {
		goto y
	}
	aD = aB
	aE = I
z:
	cP = m.G1
	bk = 0
	if base.B2i32(cP == bk)|base.B2i32(e == bk) != 0 {
		goto A
	}
B:
	cR = m.G1
	if cR == 0 {
		goto C
	}
	bl = aD
	aF = aE
D:
	cS = m.G1
	if cS == 0 {
		goto E
	}
	ae = J
	N = bl
	s = K
	h = aF
F:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	bz = ae
H:
	dA = m.G1
	if dA == 0 {
		goto I
	}
	O = bz
	u = N
J:
	dD = m.G1
	if O != 0 {
		goto K
	}
	bC = 1
L:
	if bC != 0 {
		goto M
	}
	ay = c
	cg = O
N:
	e3 = m.G1
	if e3 == 0 {
		goto O
	}
	az = cg
	aA = u
	bb = s
P:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
	cj = ay
R:
	bc = cj
	ck = az
	cl = aA
	cm = bb
S:
	e9 = m.G1
	if e9 == 0 {
		goto T
	}
	E = bc
	aa = ck
	ab = cl
	ac = cm
	ad = h
d:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
V:
	fc = m.G1
	if fc == 0 {
		goto W
	}
	cn = E
	co = aa
	cp = ab
	cq = ac
	cr = ad
X:
	fd = m.G1
	if fd == 0 {
		goto Y
	}
	bd = cn
Z:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
ab:
	fh = m.G1
	if fh == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 24
	cw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(y)))
	cy = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(y)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = cx
	be = cC
	G = cy
	bf = cz
	H = cA
	I = cB
	goto r
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = r
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(F))) = l
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = q
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	m.StepsLeft = b
	return 0
s:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	e = cJ
	goto t
u:
	cL = m.G0
	bg = cL - 48
	m.G0 = bg
	z = base.B2i32(c == 0)
	f = bg
	goto v
w:
	if z != 0 {
		E = c
		aa = z
		ab = G
		ac = H
		ad = I
		goto d
	}
	if c&3 != 0 {
		E = c
		aa = z
		ab = G
		ac = H
		ad = I
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if cN&31 != 12 {
		E = c
		aa = z
		ab = G
		ac = H
		ad = I
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bi = bh & -2
	J = bi
	aB = bi
	K = bh
	goto x
y:
	L = aB
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = base.B2i32(L == 17965940)
	if L == 17965940 {
		bl = L
		aF = bj
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if aC != 0 {
		L = aC
		goto ad
	}
	aD = aC
	aE = bj
	goto z
A:
	m.StepsLeft = b - 1
	Fn4019(m, J, 17965940)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		l = c
		n = J
		o = aD
		p = K
		q = aE
		r = 0
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bm = c + 20
	if K&1 == 0 {
		goto ae
	}
	A = bm
af:
	if A == 0 {
		cn = c
		co = J
		cp = A
		cq = K
		cr = aF
		goto X
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[54])))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[55]))))
	cV = *(*int32)(unsafe.Add(a, uint32(cU&3<<2)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(f))) = cV
	if bn != 0 {
		goto ag
	}
	bo = 16963010
ah:
	ae = bo
	N = A
	s = bn
	h = f + 16
	goto F
ae:
	cT = *(*int32)(unsafe.Add(a, uint32(bm)))
	A = cT
	goto af
ag:
	bo = 16966334
	goto ah
G:
	aG = 0
	cX = m.G1
	if cX == 2 {
		goto ai
	}
	t = h
	af = 32
	aH = ae
	ag = f
	bp = aG
	bq = aG
aj:
	c8 = m.G1
	if c8 == 2 {
		goto ak
	}
	br = aG
al:
	df = m.G1
	if df == 0 {
		goto am
	}
	ah = bp
	d = bq
an:
	dh = m.G1
	if dh == 0 {
		goto ao
	}
	aJ = af
	aK = ah
ap:
	dj = m.G1
	bw = 0
	if base.B2i32(dj == bw)|base.B2i32(br == bw) != 0 {
		goto aq
	}
	aL = aK
ar:
	dm = m.G1
	if dm == 0 {
		goto as
	}
at:
	aM = aL
j:
	dp = m.G1
	if dp == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	by = 1
	dz = m.G1
	if dz == by {
		l = c
		n = ae
		o = N
		p = s
		q = h
		r = by
		goto a
	}
	bz = bx
	goto H
ai:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 24
	c1 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(B)))
	c3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	t = c2
	af = c3
	aH = c4
	ag = c5
	bp = c7
	bq = c6
	goto aj
av:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(C))) = t
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aK
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 24
	bx = 0
	goto k
ak:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	br = de
	goto al
am:
	dg = m.G0
	bs = dg - 32
	m.G0 = bs
	ah = base.B2i32(t == 0)
	d = bs
	goto an
ao:
	if ah == 0 {
		goto aw
	}
	bu = ah
ax:
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	di = 520
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(di)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4155
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bv
	if t != 0 {
		goto ay
	}
	aI = bv
az:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aI
	aJ = d + 4
	aK = bu
	goto ap
aw:
	bt = -1
	if af <= 0 {
		aM = bt
		goto j
	}
	bu = bt
	goto ax
ay:
	aI = af - 1
	goto az
aq:
	m.StepsLeft = b - 1
	dk = Fn7443(m, aJ, aH, ag)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto av
	}
	aL = dk
	goto ar
as:
	if t == 0 {
		aM = aL
		goto j
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(do)
	goto at
au:
	m.G0 = d + 32
	bx = aM
	goto k
I:
	ai = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[57])))
	if ai == 0 {
		goto e
	}
	if ai&3 != 0 {
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dB&31 != 12 {
		goto e
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	aN = dC & -2
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 18074496 {
		bB = 6
		goto aB
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aN+52)))
	if bA != 0 {
		aN = bA
		goto aA
	}
e:
	bB = 0
aB:
	O = bB
	u = N + 49368
	goto J
K:
	bC = dD
	goto L
M:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 2) != 0 {
		goto aC
	}
	i = c
aD:
	ef = m.G1
	if ef == 0 {
		goto aE
	}
	au = O
aF:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 3) != 0 {
		goto aG
	}
aH:
	eq = m.G1
	if eq != 0 {
		goto aI
	}
	av = f + 16
aJ:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 4) != 0 {
		goto aK
	}
	a9 = av
aL:
	e2 = m.G1
	if e2 == 0 {
		bc = i
		ck = a9
		cl = u
		cm = s
		goto S
	}
	ay = i
	cg = a9
	goto N
aC:
	aO = 0
	dF = m.G1
	if dF == 2 {
		goto aM
	}
	g = c
	bD = aO
	bE = aO
aN:
	dN = m.G1
	if dN == 2 {
		goto aO
	}
	aQ = aO
aP:
	dU = m.G1
	if dU == 0 {
		goto aQ
	}
	aj = bD
	D = bE
aR:
	dX = m.G1
	bH = 0
	if base.B2i32(dX == bH)|base.B2i32(aQ == bH) != 0 {
		goto aS
	}
	aR = aj
aT:
	d0 = m.G1
	if d0 == 0 {
		goto aU
	}
aV:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(aQ == 1) != 0 {
		goto aW
	}
	bJ = g
aX:
	d4 = m.G1
	if d4 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ee = m.G1
	if ee == 1 {
		l = c
		n = O
		o = u
		p = s
		q = h
		r = 2
		goto a
	}
	i = bM
	goto aD
aM:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 12
	dJ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(aP)))
	dL = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	g = dK
	bD = dM
	bE = dL
	goto aN
m:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bL
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = g
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = D
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 12
	bM = 0
	goto l
aO:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aQ = dT
	goto aP
aQ:
	dV = m.G0
	bF = dV - 16
	m.G0 = bF
	if g == 0 {
		goto n
	}
	if g&3 != 0 {
		goto n
	}
	P = g + 4
b:
	dW = *(*int32)(unsafe.Add(a, uint32(P)))
	aj = dW
	D = bF
	goto aR
n:
	switch g {
	case 0:
		P = 18725124
		goto b
	default:
	case 2:
		goto aZ
	case 6:
		goto a0
	}
	if g&1 != 0 {
		goto a1
	}
	bG = 18726620
a2:
	P = bG
	goto b
a0:
	P = 18725120
	goto b
aZ:
	P = 18725116
	goto b
a1:
	bG = 18725052
	goto a2
aS:
	m.StepsLeft = b - 1
	dY = Fn8438(m, aj)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		bK = aj
		bL = 0
		goto m
	}
	aR = dY
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	goto aV
aW:
	m.StepsLeft = b - 1
	d2 = Fn7449(m, 16941092, D)
	a = m.M
	b = m.StepsLeft
	bI = 1
	d3 = m.G1
	if d3 == bI {
		bK = aR
		bL = bI
		goto m
	}
	bJ = d2
	goto aX
aY:
	m.G0 = D + 16
	bM = bJ
	goto l
aE:
	aT = f + 16
	bN = 32
	m.StepsLeft = b - 1
	bO = Fn9830(m, aT, 0, bN)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		goto a3
	}
	ak = bN
a4:
	if ak == 32 {
		goto a5
	}
	j = aT + ak
	Q = 16942009
	R = 32 - ak
	if R == 0 {
		goto a6
	}
	S = R - 1
	if (j^Q)&3 != 0 {
		goto a7
	}
	if S == 0 {
		goto a8
	}
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bS)
	if bS == 0 {
		goto a9
	}
	aW = j + 1
	al = R - 2
	bT = 16942010
	if al == 0 {
		v = aW
		k = bT
		w = al
		an = base.B2i32(al != 0)
		goto f
	}
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(bU)
	if bU == 0 {
		W = aW
		X = bT
		Y = al
		goto c
	}
	aX = j + 2
	am = R - 3
	bV = 16942011
	if am == 0 {
		v = aX
		k = bV
		w = am
		an = base.B2i32(am != 0)
		goto f
	}
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(bW)
	if bW == 0 {
		W = aX
		X = bV
		Y = am
		goto c
	}
	bX = R - 4
	v = j + 3
	k = 16942012
	w = bX
	an = base.B2i32(bX != 0)
f:
	if an == 0 {
		as = v
		at = k
		goto g
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ek == 0 {
		T = v
		U = k
		V = w
		goto h
	}
	if uint32(w) < 4 {
		T = v
		U = k
		V = w
		goto h
	}
	ao = v
	ap = k
	aY = w
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	bY = -2139062144
	if (16843008-aZ|aZ)&bY != bY {
		W = ao
		X = ap
		Y = aY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aZ
	a0 = 4
	bZ = ao + a0
	b0 = ap + a0
	a1 = aY - a0
	if 3 < uint32(a1) {
		ao = bZ
		ap = b0
		aY = a1
		goto ba
	}
	T = bZ
	U = b0
	V = a1
h:
	if V == 0 {
		as = T
		at = U
		goto g
	}
	W = T
	X = U
	Y = V
c:
	aq = W
	ar = X
	b1 = Y
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(b2)
	if b2 == 0 {
		as = aq
		at = ar
		goto g
	}
	a2 = 1
	b3 = aq + a2
	b4 = ar + a2
	b5 = b1 - a2
	if b5 != 0 {
		aq = b3
		ar = b4
		b1 = b5
		goto bb
	}
	as = b3
	at = b4
g:
	el = 0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(el)
	b6 = at
bc:
	m.StepsLeft = b - 1
	em = Fn9840(m, b6)
	a = m.M
	b = m.StepsLeft
bd:
	en = *(*int32)(unsafe.Add(a, uint32(i+12)))
	au = en - 1
	goto aF
a3:
	ak = bO - aT
	goto a4
a5:
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if eg == 0 {
		goto i
	}
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if eh == 0 {
		goto i
	}
	ei = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if ei == 0 {
		goto i
	}
	bP = 16942008
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = bP + 4
	bQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	bR = -2139062144
	if (16843008-bQ|bQ)&bR == bR {
		bP = aU
		goto be
	}
	aV = aU
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if ej != 0 {
		aV = aV + 1
		goto bf
	}
i:
	goto bd
a6:
	b6 = Q
	goto bc
a7:
	T = j
	U = Q
	V = S
	goto h
a8:
	v = j
	k = Q
	w = S
	an = base.B2i32(S != 0)
	goto f
a9:
	W = j
	X = Q
	Y = S
	goto c
aG:
	m.StepsLeft = b - 1
	Fn7561(m, i, au)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		l = i
		n = au
		o = u
		p = s
		q = h
		r = 3
		goto a
	}
	goto aH
aI:
	av = au
	goto aJ
aK:
	b7 = 0
	es = m.G1
	if es == 2 {
		goto bg
	}
	a4 = i
	Z = av
	a5 = b7
bh:
	eA = m.G1
	if eA == 2 {
		goto bi
	}
	a6 = b7
bj:
	eH = m.G1
	if eH == 0 {
		goto bk
	}
	aw = a4
bl:
	eJ = m.G1
	b8 = 0
	if base.B2i32(eJ == b8)|base.B2i32(a6 == b8) != 0 {
		goto bm
	}
bn:
	eL = m.G1
	if eL == 0 {
		goto bo
	}
	ax = aw
bp:
	eM = m.G1
	if eM == 0 {
		goto bq
	}
	a7 = a5
br:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(a6 == 1) != 0 {
		goto bs
	}
	cb = ax
bt:
	eR = m.G1
	if eR == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e1 = m.G1
	if e1 == 1 {
		l = i
		n = av
		o = u
		p = s
		q = h
		r = 4
		goto a
	}
	a9 = cf
	goto aL
bg:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 12
	ew = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(a3)))
	ey = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	a4 = ex
	Z = ey
	a5 = ez
	goto bh
p:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = ce
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cc
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = cd
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	cf = 0
	goto o
bi:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	a6 = eG
	goto bj
bk:
	if Z != 0 {
		ax = a4
		goto bp
	}
	eI = *(*int32)(unsafe.Add(a, _consts[8]))
	aw = eI
	goto bl
bm:
	b9 = 0
	m.StepsLeft = b - 1
	Fn3993(m, aw, 16845420, b9)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		cc = aw
		cd = a5
		ce = b9
		goto p
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	m.StepsLeft = b - 1
	eN = Fn9840(m, Z)
	a = m.M
	b = m.StepsLeft
	a7 = eN
	goto br
bs:
	m.StepsLeft = b - 1
	eP = Fn7565(m, ax, Z, a7)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eQ = m.G1
	if eQ == ca {
		cc = ax
		cd = a7
		ce = ca
		goto p
	}
	cb = eP
	goto bt
bu:
	cf = cb
	goto o
O:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	ch = ba + 20
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(ba+16))))
	if e4&1 == 0 {
		goto bv
	}
	ci = ch
bw:
	az = f + 16
	aA = ci
	bb = ba
	goto P
bv:
	e5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = e5
	goto bw
Q:
	m.StepsLeft = b - 1
	e7 = Fn6436(m, ay, aA, az)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		l = ay
		n = az
		o = aA
		p = bb
		q = h
		r = 5
		goto a
	}
	cj = e7
	goto R
T:
	m.G0 = f + 48
	m.StepsLeft = b
	return bc
U:
	m.StepsLeft = b - 1
	Fn4020(m, E, 16831287)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		l = E
		n = aa
		o = ab
		p = ac
		q = ad
		r = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	fe = *(*int32)(unsafe.Add(a, _consts[61]))
	bd = fe
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3993(m, bd, 16831196, 0)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		l = bd
		n = co
		o = cp
		p = cq
		q = cr
		r = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ao, ap, aq, ar, as, v, at, au, av, aw, r, w, x, P, ax int32
	var ay, az, aA, aB, aC, aD, Q, aE, aF, R, D, S, aG, aH, y, aI int32
	var T, aJ, aK, aL, aM, aN, i, aO, aP, aQ, aR, aS, aT, c, s, U int32
	var E, F, G, aU, aV, aW, aX, aY, aZ, a0, g, a1, j, a2, a3, V int32
	var W, X, d, e, a4, H, Y, a5, Z, a6, a7, a8, aa, a9, f, ba int32
	var bb, z, bc, ab, bd, ac, be, I, bf, k, t, u, bg, bh, bi, ad int32
	var J, K, bj, bk, A, bl, bm, bn, ae, L, N, bo, bp, B, bq, br int32
	var bs, af, ag, ah, bt, bu, O, bv, bw, bx, l, n, o, p, by, bz int32
	var bA, bB, bC, bD, q, bE, bF, bG, ai, aj, ak, al, am, bH, an, bI int32
	var bJ, bK, bL, bM, bN, bO, C, bP, bQ, bR int32
	h = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	r = l0
	w = l1
	x = l2
	P = h
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	Q = h
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	y = P
i:
	aI = m.G1
	T = 0
	if base.B2i32(aI == T)|base.B2i32(Q == T) != 0 {
		goto j
	}
	an = r
k:
	bI = m.G1
	if bI == 0 {
		goto l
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
	v = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	au = *(*int32)(unsafe.Add(a, uint32(v)+4))
	av = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	r = at
	w = au
	x = av
	P = aw
	goto e
m:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ai
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = al
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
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
	Q = aD
	goto g
h:
	aF = m.G0
	R = 16
	D = aF - R
	m.G0 = D
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = S
	aG = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aH = Fn8587(m, aG)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + R
	y = aH
	goto i
j:
	aJ = m.G1
	if aJ == 2 {
		goto n
	}
	c = x
	s = h
	U = h
	E = r
	F = w
	G = y
o:
	aU = m.G1
	if aU == 2 {
		goto p
	}
	g = h
q:
	a1 = m.G1
	if a1 != 0 {
		goto r
	}
	j = base.B2i32(c == 0)
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	X = h
	d = s
	e = j
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
w:
	a5 = m.G1
	Z = 0
	if base.B2i32(a5 == Z)|base.B2i32(g == Z) != 0 {
		goto x
	}
y:
	a7 = m.G1
	if a7 == 0 {
		goto z
	}
A:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	z = c
C:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	I = z
E:
	bf = m.G1
	if bf == 0 {
		ai = r
		aj = w
		ak = x
		al = y
		am = I
		goto c
	}
	k = I
	t = d
	u = e
b:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	bi = m.G1
	if bi == 0 {
		goto H
	}
	ad = k
	J = t
	K = u
I:
	bj = m.G1
	if bj == 0 {
		goto J
	}
	A = ad
K:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	bn = m.G1
	if bn == 0 {
		goto N
	}
	ae = A
	L = J
	N = K
O:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	B = ae
Q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
S:
	bs = m.G1
	if bs == 0 {
		goto T
	}
	af = B
	ag = L
	ah = N
U:
	bt = m.G1
	if bt == 0 {
		goto V
	}
	O = af
W:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
Y:
	bx = m.G1
	if bx == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bH = m.G1
	if bH == 1 {
		goto m
	}
	an = am
	goto k
n:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	c = aO
	s = aT
	U = aS
	E = aP
	F = aQ
	G = aR
	goto o
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = p
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	ai = r
	aj = w
	ak = x
	al = y
	am = 0
	goto c
p:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	g = a0
	goto q
r:
	j = U
	goto s
t:
	if j != 0 {
		k = c
		t = s
		u = j
		goto b
	}
	if c&3 != 0 {
		k = c
		t = s
		u = j
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&31 != 12 {
		k = c
		t = s
		u = j
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+16)))
	W = V & -2
	X = W
	d = V
	e = W
	goto u
v:
	H = X
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 17965940 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if Y != 0 {
		H = Y
		goto aa
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn4019(m, e, 17965940)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		l = c
		n = d
		o = e
		p = 0
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aa = c + 20
	if d&1 == 0 {
		goto ab
	}
	f = aa
ac:
	if f == 0 {
		ad = f
		J = d
		K = e
		goto I
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	if ba != 0 {
		ae = f
		L = d
		N = e
		goto O
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))))
	if bb&4 != 0 {
		af = f
		ag = d
		ah = e
		goto U
	}
	z = f
	goto C
ab:
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	f = a9
	goto ac
D:
	ab = 0
	m.StepsLeft = b - 1
	bd = Fn3802(m, z, E, F, G, ab, ab)
	a = m.M
	b = m.StepsLeft
	ac = 1
	be = m.G1
	if be == ac {
		l = z
		n = d
		o = e
		p = ac
		goto a
	}
	I = bd
	goto E
F:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16831287)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		l = k
		n = t
		o = u
		p = 2
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bk = *(*int32)(unsafe.Add(a, _consts[61]))
	A = bk
	goto K
L:
	m.StepsLeft = b - 1
	Fn3993(m, A, 16831196, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		l = A
		n = J
		o = K
		p = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bp = *(*int32)(unsafe.Add(a, _consts[61]))
	B = bp
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, B, 16831081, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		l = B
		n = L
		o = N
		p = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bu = *(*int32)(unsafe.Add(a, _consts[61]))
	O = bu
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, O, 16831156, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		l = O
		n = ag
		o = ah
		p = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b
	return an
}
func Fn3949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bh, bi, bj, bk, bl, t, bm, bn, bo, bp, bq, br, bs, H, g int32
	var ag, aB, P, aC, aD, bt, bu, bv, bw, bx, by, bz, h, bA, bB, ah int32
	var bC, Q, ai, u, aE, k, bD, aF, bE, bF, R, aG, bG, d, aj, e int32
	var bH, aH, aI, bI, bJ, aJ, bK, bL, l, bM, aK, aL, S, bN, ak, B int32
	var bO, aM, bP, bQ, bR, I, aN, aO, aP, aQ, aR, C, i, D, f, bS int32
	var aS, v, aT, bT, bU, T, bV, al, bW, bX, bY, bZ, b0, am, b1, b2 int32
	var b3, U, V, J, b4, b5, b6, b7, b8, b9, ca, n, cb, aU, an, cc int32
	var cd, W, ce, cf, aV, cg, c, ch, ci, K, cj, aW, ck, cl, cm, aX int32
	var E, cn, co, ao, cp, aY, aZ, X, cq, cr, cs, Y, ct, L, ap, cu int32
	var cv, cw, N, cx, cy, aq, cz, cA, cB, ar, cC, a0, a1, a2, cD, cE int32
	var cF, a3, Z, cG, w, x, y, z, cH, cI, cJ, cK, cL, cM, as, cN int32
	var cO, cP, a4, cQ, O, cR, at, cS, cT, cU, cV, cW, au, cX, cY, cZ int32
	var av, j, a5, c0, c1, c2, c3, c4, c5, c6, aw, c7, c8, ax, a6, aa int32
	var c9, da, db, a7, dc, dd, ay, de, az, df, dg, a8, dh, di, a9, ba int32
	var dj, dk, dl, dm, dn, do, aA, dp, dq, dr, ds, dt, du, dv, dw, ab int32
	var bb, bc, bd, be, F, ac, ad, dx, dy, ae, bf, dz, dA, dB, dC, af int32
	var dD, dE, dF, bg, dG, dH, dI, o, p, q, r, s, dJ, dK, dL, dM int32
	var dN, dO, A, dP, dQ, dR int32
	_, _, _ = dg, du, dG
	G = 0
	bh = m.G1
	if bh == 2 {
		goto j
	}
	H = l0
	g = l1
	ag = l2
	aB = G
	P = G
	aC = G
	aD = G
k:
	bt = m.G1
	if bt == 2 {
		goto l
	}
	h = G
m:
	bA = m.G1
	if bA == 0 {
		goto n
	}
	ai = H
	u = ag
	aE = aB
	k = aD
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	d = ai
	aj = aE
	e = aC
q:
	bH = m.G1
	aH = 0
	if base.B2i32(bH == aH)|base.B2i32(h == aH) != 0 {
		goto r
	}
	aJ = aj
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	l = aJ
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	B = P
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
y:
	bQ = m.G1
	if bQ == 0 {
		goto z
	}
	aP = d
	aQ = l
	aR = e
A:
	C = aP
	i = aQ
	D = B
	f = aR
c:
	bS = m.G1
	if bS != 0 {
		goto B
	}
	aS = 0
C:
	v = aS
	aT = D
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = m.G1
	if bT == 0 {
		goto E
	}
	T = aT
F:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	O = T
H:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
J:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
L:
	dw = m.G1
	if dw == 0 {
		goto M
	}
	bc = v
	bd = O
N:
	be = bc
	F = i
	ac = bd
	ad = f
O:
	dx = m.G1
	dy = m.G1
	if dy != 0 {
		goto P
	}
	ae = base.B2i32(F == 2)
Q:
	if ae != 0 {
		goto R
	}
	bf = 1
S:
	if bf != 0 {
		goto T
	}
U:
	dB = m.G1
	if dB == 0 {
		goto V
	}
	af = ae
W:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
Y:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(h == 7) != 0 {
		goto Z
	}
d:
	dI = m.G1
	if dI == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 28
	bl = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+20))
	br = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	H = bm
	g = bs
	ag = bn
	aB = bo
	P = bp
	aC = bq
	aD = br
	goto k
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = s
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = k
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 28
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
	h = bz
	goto m
n:
	bB = m.G0
	ah = bB - 16
	m.G0 = ah
	bC = base.B2i32(H == 2)
	if H == 2 {
		goto ab
	}
	Q = H
ac:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = Q
	ai = base.B2i32(Q == 0)
	u = Q
	aE = bC
	k = ah
	goto o
ab:
	Q = ag
	goto ac
p:
	if ai != 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if aF&8192 != 0 {
		goto ad
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u+12)))
	bF = *(*int32)(unsafe.Add(a, uint32(u+20)))
	R = bE
	aG = bF
ae:
	bG = base.B2i32(R <= 0)
	if R <= 0 {
		goto d
	}
	d = aG
	aj = bG
	e = R
	goto q
ad:
	R = int32(uint32(aF)>>15) & 127
	aG = u + 12
	goto ae
r:
	aI = 1
	m.StepsLeft = b - 1
	bI = Fn7565(m, g, 16976911, aI)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == aI {
		o = d
		p = aj
		q = P
		r = e
		s = 0
		goto a
	}
	aJ = bI
	goto s
t:
	bL = *(*int32)(unsafe.Add(a, uint32(e<<2+d-4)))
	l = bL
	goto u
v:
	if l == 0 {
		goto af
	}
	aK = 0
	aL = base.B2i32(l&3 == aK)
	if aL == aK {
		goto ag
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if S&31 != 8 {
		goto ah
	}
	if S&32768 != 0 {
		goto ai
	}
	ak = int32(uint32(S)>>16) & 15
aj:
	if ak == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	B = k + 8
	goto w
af:
	C = d
	i = 2
	D = P
	f = e
	goto c
ag:
	C = d
	i = 2
	D = aL
	f = e
	goto c
ah:
	C = d
	i = 2
	D = S
	f = e
	goto c
ai:
	bN = *(*int32)(unsafe.Add(a, uint32(l+28)))
	ak = bN
	goto aj
ak:
	C = d
	i = 2
	D = ak
	f = e
	goto c
x:
	m.StepsLeft = b - 1
	Fn4734(m, l, 2186, B)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bP = m.G1
	if bP == aM {
		o = d
		p = l
		q = B
		r = e
		s = aM
		goto a
	}
	goto y
z:
	bR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bR == 0 {
		goto al
	}
	I = e - 1
	aN = *(*int32)(unsafe.Add(a, uint32(I<<2+d)))
	aO = base.B2i32(I == 0)
	if I == 0 {
		be = aO
		F = aN
		ac = B
		ad = I
		goto O
	}
	aP = aO
	aQ = aN
	aR = I
	goto A
al:
	C = d
	i = 2
	D = B
	f = e
	goto c
B:
	aS = C
	goto C
E:
	m.StepsLeft = b - 1
	bU = Fn3087(m, u, v)
	a = m.M
	b = m.StepsLeft
	T = bU
	goto F
G:
	al = 0
	bW = m.G1
	if bW == 2 {
		goto am
	}
	U = T
	V = al
	J = al
an:
	b4 = m.G1
	if b4 == 2 {
		goto ao
	}
	n = al
ap:
	cb = m.G1
	aU = 0
	if base.B2i32(cb == aU)|base.B2i32(n == aU) != 0 {
		goto aq
	}
	W = U
ar:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(n == 1) != 0 {
		goto as
	}
	c = W
at:
	ch = m.G1
	if ch == 0 {
		goto au
	}
	K = V
av:
	cj = m.G1
	if K != 0 {
		goto aw
	}
	aW = 1
ax:
	if aW != 0 {
		goto ay
	}
	E = K
az:
	cn = m.G1
	if cn == 0 {
		goto aA
	}
	ao = J
aB:
	cp = m.G1
	if cp|ao == 0 {
		goto aC
	}
	X = ao
aD:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(n == 3) != 0 {
		goto aE
	}
	Y = E
aF:
	ct = m.G1
	if ct == 0 {
		goto aG
	}
	L = Y
	ap = X
aH:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(n == 4) != 0 {
		goto aI
	}
	N = ap
aJ:
	cx = m.G1
	if cx == 0 {
		goto aK
	}
	aq = L
aL:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(n == 5) != 0 {
		goto aM
	}
	ar = aq
aN:
	cC = m.G1
	if ar != 0 {
		goto aO
	}
	a0 = 1
aP:
	if a0 == 0 {
		Z = c
		goto e
	}
	a1 = ar
	a2 = N
aQ:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(n == 6) != 0 {
		goto aR
	}
	a3 = c
aS:
	Z = a3
e:
	cG = m.G1
	if cG == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cQ = m.G1
	if cQ == 1 {
		o = v
		p = i
		q = T
		r = f
		s = 2
		goto a
	}
	O = a4
	goto H
am:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 12
	b0 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(am)))
	b2 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	U = b1
	V = b3
	J = b2
	goto an
b:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = z
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(as))) = w
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = y
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	a4 = 0
	goto f
ao:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	n = ca
	goto ap
aq:
	an = 0
	m.StepsLeft = b - 1
	cc = Fn8712(m, U, 2865, an, an)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		w = U
		x = V
		y = J
		z = an
		goto b
	}
	W = cc
	goto ar
as:
	m.StepsLeft = b - 1
	cf = Fn7586(m, W)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cg = m.G1
	if cg == aV {
		w = W
		x = V
		y = J
		z = aV
		goto b
	}
	c = cf
	goto at
au:
	m.StepsLeft = b - 1
	ci = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	K = ci
	goto av
aw:
	aW = cj
	goto ax
ay:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(n == 2) != 0 {
		goto aU
	}
	aX = K
aV:
	E = aX
	goto az
aU:
	m.StepsLeft = b - 1
	cl = Fn3617(m)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		w = c
		x = K
		y = J
		z = 2
		goto b
	}
	aX = cl
	goto aV
aA:
	co = *(*int32)(unsafe.Add(a, uint32(E+12)))
	ao = base.B2i32(co != 1)
	goto aB
aC:
	m.StepsLeft = b - 1
	aY = Fn3565(m, E)
	a = m.M
	b = m.StepsLeft
	aZ = base.B2i32(aY == 0)
	if aY == 0 {
		L = E
		ap = aZ
		goto aH
	}
	X = aZ
	goto aD
aE:
	m.StepsLeft = b - 1
	cr = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		w = c
		x = E
		y = X
		z = 3
		goto b
	}
	Y = cr
	goto aF
aG:
	if Y == 0 {
		a1 = Y
		a2 = X
		goto aQ
	}
	Z = c
	goto e
aI:
	m.StepsLeft = b - 1
	cv = Fn3570(m, c)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		w = c
		x = L
		y = ap
		z = 4
		goto b
	}
	N = cv
	goto aJ
aK:
	cy = base.B2i32(L == N)
	if L == N {
		Z = c
		goto e
	}
	aq = cy
	goto aL
aM:
	m.StepsLeft = b - 1
	cA = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		w = c
		x = aq
		y = N
		z = 5
		goto b
	}
	ar = cA
	goto aN
aO:
	a0 = cC
	goto aP
aR:
	m.StepsLeft = b - 1
	cE = Fn7659(m, c)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		w = c
		x = a1
		y = a2
		z = 6
		goto b
	}
	a3 = cE
	goto aS
aT:
	a4 = Z
	goto f
I:
	at = 0
	cS = m.G1
	if cS == 2 {
		goto aW
	}
	av = g
	j = O
	a5 = at
aX:
	c0 = m.G1
	if c0 == 2 {
		goto aY
	}
	aw = at
aZ:
	c7 = m.G1
	if c7 == 0 {
		goto a0
	}
	a6 = at
	aa = a5
a1:
	c9 = m.G1
	if c9 == 0 {
		goto a2
	}
a3:
	db = m.G1
	a7 = 0
	if base.B2i32(db == a7)|base.B2i32(aw == a7) != 0 {
		goto a4
	}
	ay = j
a5:
	de = m.G1
	if de == 0 {
		goto a6
	}
a7:
	az = ay
a8:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(aw == 1) != 0 {
		goto a9
	}
ba:
	di = m.G1
	if di == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ds = m.G1
	if ds == 1 {
		o = v
		p = i
		q = O
		r = f
		s = 3
		goto a
	}
	goto J
aW:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(au)))
	cY = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(au)+8))
	av = cX
	j = cY
	a5 = cZ
	goto aX
h:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = ba
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = av
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = aa
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	goto g
aY:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aw = c6
	goto aZ
a0:
	c8 = m.G0
	ax = c8 - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = j
	a6 = base.B2i32(j == 0)
	aa = ax
	goto a1
a2:
	if a6 != 0 {
		goto i
	}
	if j&3 != 0 {
		goto i
	}
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if da&31 == 5 {
		az = j
		goto a8
	}
i:
	goto a3
a4:
	m.StepsLeft = b - 1
	dc = Fn6094(m, j, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		a9 = j
		ba = 0
		goto h
	}
	ay = dc
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ay
	goto a7
a9:
	m.StepsLeft = b - 1
	dg = Fn7633(m, av, az)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dh = m.G1
	if dh == a8 {
		a9 = az
		ba = a8
		goto h
	}
	goto ba
bb:
	m.G0 = aa + 16
	goto g
K:
	m.StepsLeft = b - 1
	du = Fn7565(m, g, 16994187, 2)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		o = v
		p = i
		q = O
		r = f
		s = 4
		goto a
	}
	goto L
M:
	ab = v + 1
	bb = base.B2i32(f != ab)
	if f != ab {
		v = ab
		aT = bb
		goto D
	}
	bc = ab
	bd = bb
	goto N
P:
	ae = be
	goto Q
R:
	bf = dx
	goto S
T:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(h == 5) != 0 {
		goto bc
	}
bd:
	goto U
bc:
	m.StepsLeft = b - 1
	Fn4734(m, F, 2187, g)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		o = ae
		p = F
		q = ac
		r = ad
		s = 5
		goto a
	}
	goto bd
V:
	dC = *(*int32)(unsafe.Add(a, uint32(g+12)))
	af = dC - 2
	goto W
X:
	m.StepsLeft = b - 1
	Fn7561(m, g, af)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		o = af
		p = F
		q = ac
		r = ad
		s = 6
		goto a
	}
	goto Y
Z:
	bg = 1
	m.StepsLeft = b - 1
	dG = Fn7565(m, g, 16976825, bg)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == bg {
		o = af
		p = F
		q = ac
		r = ad
		s = 7
		goto a
	}
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 12
	m.G0 = k + 16
	m.StepsLeft = b
	return g
}
func Fn4047(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dr, ds, dt, du, dv, y, dw, dx, dy, dz, dA, dB, c, o, bV int32
	var bW, bX, z, dC, dD, dE, dF, dG, dH, dI, g, dJ, dK, bY, be, G int32
	var dL, bZ, H, ah, dM, b0, bf, dN, b1, b2, b3, I, ai, dO, b4, bg int32
	var dP, b5, bh, aj, J, dQ, ak, dR, b6, dS, dT, f, dU, dV, bi, dW int32
	var b7, al, dX, b8, bj, dY, dZ, d0, d1, d2, bk, d3, d4, d5, v, b9 int32
	var ca, d6, d7, d8, d9, ea, eb, ec, bl, ed, ee, cb, bm, am, ef, eg int32
	var an, eh, cc, ei, ej, bn, ek, el, ao, em, cd, en, eo, bo, ep, ce int32
	var cf, cg, ch, eq, er, es, et, eu, ev, bp, ew, ex, ey, ci, ez, eA int32
	var cj, eB, ck, K, ap, eC, cl, bq, eD, cm, br, cn, L, aq, eE, co int32
	var bs, eF, cp, bt, eG, eH, w, ar, eI, bu, eJ, eK, eL, eM, eN, as int32
	var eO, eP, eQ, eR, at, bv, bw, bx, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var cq, cr, e0, e1, cs, e2, e3, e4, e5, e6, e7, e8, au, e9, fa, fb int32
	var ct, fc, N, fd, fe, O, ff, by, fg, fh, fi, fj, fk, av, fl, fm int32
	var fn, fo, aw, bz, bA, bB, fp, fq, fr, fs, ft, fu, fv, fw, cu, cv int32
	var fx, fy, cw, fz, fA, fB, fC, fD, fE, fF, ax, fG, fH, fI, cx, fJ int32
	var ay, fK, A, az, bC, B, fL, fM, fN, fO, fP, fQ, cy, fR, fS, aA int32
	var bD, fT, fU, fV, fW, fX, fY, fZ, f0, cz, f1, f2, cA, f3, f4, f5 int32
	var f6, f7, f8, f9, cB, ga, gb, gc, cC, gd, P, ge, gf, gg, gh, gi int32
	var gj, cD, gk, gl, aB, bE, gm, gn, gp, gq, gr, gs, gt, gu, cE, gv int32
	var gw, cF, gx, gy, gz, gA, gB, gC, gD, cG, gE, gF, gG, cH, gH, p int32
	var gI, gJ, gK, bF, cI, bG, cJ, bH, gL, aC, gM, gN, gO, gP, gQ, aD int32
	var gR, gS, gT, gU, d, Q, cK, R, gV, gW, gX, gY, gZ, g0, g1, S int32
	var g2, C, g3, g4, cL, cM, bI, aE, aF, g5, aG, bJ, bK, g6, cN, g7 int32
	var g8, cO, g9, cP, ha, bL, cQ, hb, T, U, V, hc, cR, hd, he, cS int32
	var hf, q, hg, hh, hi, hj, cT, hk, cU, cV, aH, W, hl, X, aI, aJ int32
	var aK, hm, hn, ho, aL, aM, aN, aO, aP, hp, hq, hr, hs, ht, hu, aQ int32
	var hv, hw, hx, cW, hy, cX, aR, t, u, x, hz, hA, hB, hC, hD, hE int32
	var cY, hF, hG, aS, bM, hH, hI, hJ, hK, hL, hM, hN, hO, cZ, hP, hQ int32
	var c0, hR, hS, hT, hU, hV, hW, hX, c1, hY, hZ, h0, c2, h1, aT, h2 int32
	var h3, h4, aU, h5, c3, bN, h6, h7, h8, h9, ia, ib, c4, ic, id, aV int32
	var bO, ie, ig, ih, ii, ij, ik, il, im, c5, in, io, c6, ip, iq, ir int32
	var is, it, iu, iv, c7, iw, ix, iy, c8, iz, r, iA, iB, iC, bP, c9 int32
	var da, aW, iD, db, iE, aX, iF, iG, iH, iI, iJ, aY, iK, iL, iM, iN int32
	var e, Y, dc, Z, iO, iP, iQ, iR, iS, iT, iU, aa, iV, D, iW, iX int32
	var dd, de, bQ, aZ, a0, iY, a1, bR, bS, iZ, df, i0, i1, dg, i2, dh int32
	var i3, bT, di, i4, ab, ac, ad, i5, dj, i6, i7, dk, i8, s, i9, ja int32
	var jb, jc, dl, jd, dm, dn, a2, ae, je, af, a3, a4, a5, jf, jg, jh int32
	var a6, a7, a8, a9, ba, ji, jj, jk, jl, jm, jn, bb, jo, jp, jq, do int32
	var jr, dp, bc, js, jt, ju, bU, jv, ag, jw, dq, bd, jx, h, i, j int32
	var k, l, n, jy, jz, jA, jB, jC, jD, E, jE, jF, jG int32
	F = 0
	dr = m.G1
	if dr == 2 {
		goto F
	}
	c = l0
	o = l1
	bV = F
	bW = F
	bX = F
	z = F
G:
	dC = m.G1
	if dC == 2 {
		goto H
	}
	g = F
I:
	dJ = m.G1
	if dJ == 0 {
		goto J
	}
	be = bV
	G = bX
K:
	dL = m.G1
	if dL == 0 {
		goto L
	}
	aj = be
	J = bW
M:
	dQ = m.G1
	if dQ == 0 {
		goto N
	}
	ak = aj
O:
	dR = m.G1
	b6 = 0
	if base.B2i32(dR == b6)|base.B2i32(g == b6) != 0 {
		goto P
	}
	f = ak
Q:
	dU = m.G1
	if dU == 0 {
		goto R
	}
	bi = o
S:
	dW = m.G1
	if dW|bi == 0 {
		goto T
	}
	al = bi
U:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 1) != 0 {
		goto V
	}
W:
	eA = m.G1
	if eA == 0 {
		ag = al
		goto b
	}
	cj = al
X:
	eB = m.G1
	if eB == 0 {
		goto Y
	}
	w = cj
	ar = J
Z:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 2) != 0 {
		goto aa
	}
	N = ar
ab:
	fd = m.G1
	if fd == 0 {
		goto ac
	}
	O = z
ad:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(g == 3) != 0 {
		goto ae
	}
	ay = f
af:
	fK = m.G1
	if fK == 0 {
		goto ag
	}
	A = w
	az = ay
	bC = N
	B = O
ah:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(g == 4) != 0 {
		goto ai
	}
	P = bC
aj:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(g == 5) != 0 {
		goto ak
	}
	p = az
al:
	gI = m.G1
	if gI == 0 {
		goto am
	}
	bH = A
an:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(g == 6) != 0 {
		goto ao
	}
	cX = p
ap:
	aR = bH
	t = cX
	u = P
	x = B
p:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(g == 7) != 0 {
		goto aq
	}
	aT = aR
ar:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(g == 8) != 0 {
		goto as
	}
	aU = aT
at:
	h5 = m.G1
	if h5 == 0 {
		goto au
	}
	bN = aU
av:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(g == 9) != 0 {
		goto aw
	}
	r = bN
ax:
	iA = m.G1
	if iA == 0 {
		goto ay
	}
	aW = c
az:
	iD = m.G1
	if aW != 0 {
		goto aA
	}
	db = 1
aB:
	if db != 0 {
		goto aC
	}
	bc = r
aD:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(g == 11) != 0 {
		goto aE
	}
	bU = bc
aF:
	jv = m.G1
	if jv == 0 {
		bd = bU
		goto i
	}
	ag = bU
b:
	jw = m.G1
	if jw != 0 {
		goto aG
	}
	dq = 0
aH:
	bd = dq
i:
	jx = m.G1
	if jx == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 24
	dv = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(y)))
	dx = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = dw
	o = dB
	bV = dx
	bW = dy
	bX = dz
	z = dA
	goto G
a:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = n
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 24
	m.StepsLeft = b
	return 0
H:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	g = dI
	goto I
J:
	dK = m.G0
	bY = dK - 16
	m.G0 = bY
	be = base.B2i32(c != o)
	G = bY
	goto K
L:
	if be == 0 {
		goto aJ
	}
	if c == 0 {
		goto q
	}
	if c&3 != 0 {
		goto q
	}
	H = c + 4
c:
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if ah == 0 {
		goto aK
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if dM&8220 != 0 {
		goto aL
	}
	b1 = ah
aM:
	b2 = b1
aN:
	if o == 0 {
		goto r
	}
	if o&3 != 0 {
		goto r
	}
	I = o + 4
d:
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if ai == 0 {
		goto aO
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if dO&8220 != 0 {
		goto aP
	}
	b5 = ai
aQ:
	bh = b5
aR:
	aj = base.B2i32(b2 == bh)
	J = bh
	goto M
aJ:
	bd = 6
	goto i
q:
	switch c {
	case 0:
		H = 18725124
		goto c
	default:
	case 2:
		goto aS
	case 6:
		goto aT
	}
	if c&1 != 0 {
		goto aU
	}
	bZ = 18726620
aV:
	H = bZ
	goto c
aT:
	H = 18725120
	goto c
aS:
	H = 18725116
	goto c
aU:
	bZ = 18725052
	goto aV
aK:
	b2 = 0
	goto aN
aL:
	b0 = ah
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b0+20)))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if dN&8220 != 0 {
		b0 = bf
		goto aW
	}
	b1 = bf
	goto aM
r:
	switch o {
	case 0:
		I = 18725124
		goto d
	default:
	case 2:
		goto aX
	case 6:
		goto aY
	}
	if o&1 != 0 {
		goto aZ
	}
	b3 = 18726620
a0:
	I = b3
	goto d
aY:
	I = 18725120
	goto d
aX:
	I = 18725116
	goto d
aZ:
	b3 = 18725052
	goto a0
aO:
	bh = 0
	goto aR
aP:
	b4 = ai
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b4+20)))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	if dP&8220 != 0 {
		b4 = bg
		goto a1
	}
	b5 = bg
	goto aQ
N:
	if aj != 0 {
		A = o
		az = aj
		bC = J
		B = z
		goto ah
	}
	ak = G + 12
	goto O
P:
	m.StepsLeft = b - 1
	dS = Fn4148(m, 2279, o, ak)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = c
		i = o
		j = ak
		k = J
		l = z
		n = 0
		goto a
	}
	f = dS
	goto Q
R:
	dV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bi = dV
	goto S
T:
	b7 = base.B2i32(f != 10)
	if f != 10 {
		cj = b7
		goto X
	}
	al = b7
	goto U
V:
	b8 = 2
	bj = 0
	dY = m.G1
	if dY == b8 {
		goto a2
	}
	v = b8
	b9 = bj
	ca = bj
a3:
	d6 = m.G1
	if d6 == 2 {
		goto a4
	}
	bl = bj
a5:
	ed = m.G1
	if ed == 0 {
		goto a6
	}
	bm = b9
	am = ca
a7:
	ef = m.G1
	if ef == 0 {
		goto a8
	}
	an = bm
a9:
	eh = m.G1
	cc = 0
	if base.B2i32(eh == cc)|base.B2i32(bl == cc) != 0 {
		goto ba
	}
	bn = an
bb:
	ek = m.G1
	if ek == 0 {
		goto bc
	}
	ao = v
bd:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(bl == 1) != 0 {
		goto be
	}
bf:
	eo = m.G1
	if eo == 0 {
		goto bg
	}
	bo = ao
s:
	ep = m.G1
	if ep == 0 {
		goto bh
	}
t:
	ci = 1
	ez = m.G1
	if ez == ci {
		h = c
		i = al
		j = f
		k = J
		l = z
		n = ci
		goto a
	}
	goto W
a2:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 12
	d2 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bk)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	v = d3
	b9 = d5
	ca = d4
	goto a3
u:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = ch
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = cf
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = am
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 12
	goto t
a4:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bl = ec
	goto a5
a6:
	ee = m.G0
	cb = ee - 16
	m.G0 = cb
	bm = base.B2i32(v == 2)
	am = cb
	goto a7
a8:
	if bm != 0 {
		bo = v
		goto s
	}
	eg = *(*int32)(unsafe.Add(a, _consts[62]))
	an = eg
	goto a9
ba:
	m.StepsLeft = b - 1
	ei = Fn6075(m, v, an)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		cf = v
		cg = an
		ch = 0
		goto u
	}
	bn = ei
	goto bb
bc:
	if bn != 0 {
		bo = v
		goto s
	}
	el = *(*int32)(unsafe.Add(a, _consts[9]))
	ao = el
	goto bd
be:
	m.StepsLeft = b - 1
	Fn3993(m, ao, 16986983, 0)
	a = m.M
	b = m.StepsLeft
	cd = 1
	en = m.G1
	if en == cd {
		cf = ao
		cg = bn
		ch = cd
		goto u
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	ce = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(ce+76))) = bo
	m.G0 = am + 16
	goto t
Y:
	if c == 0 {
		goto v
	}
	if c&3 != 0 {
		goto v
	}
	K = c + 4
e:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if ap == 0 {
		goto bi
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if eC&8220 != 0 {
		goto bj
	}
	cm = ap
bk:
	br = cm
bl:
	if f == 0 {
		goto w
	}
	if f&3 != 0 {
		goto w
	}
	L = f + 4
f:
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if aq == 0 {
		goto bm
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if eE&8220 != 0 {
		goto bn
	}
	cp = aq
bo:
	bt = cp
bp:
	eG = base.B2i32(br != bt)
	if br != bt {
		ag = eG
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, _consts[63]))
	w = 0
	ar = eH
	goto Z
v:
	switch c {
	case 0:
		K = 18725124
		goto e
	default:
	case 2:
		goto bq
	case 6:
		goto br
	}
	if c&1 != 0 {
		goto bs
	}
	ck = 18726620
bt:
	K = ck
	goto e
br:
	K = 18725120
	goto e
bq:
	K = 18725116
	goto e
bs:
	ck = 18725052
	goto bt
bi:
	br = 0
	goto bl
bj:
	cl = ap
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(cl+20)))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if eD&8220 != 0 {
		cl = bq
		goto bu
	}
	cm = bq
	goto bk
w:
	switch f {
	case 0:
		L = 18725124
		goto f
	default:
	case 2:
		goto bv
	case 6:
		goto bw
	}
	if f&1 != 0 {
		goto bx
	}
	cn = 18726620
by:
	L = cn
	goto f
bw:
	L = 18725120
	goto f
bv:
	L = 18725116
	goto f
bx:
	cn = 18725052
	goto by
bm:
	bt = 0
	goto bp
bn:
	co = aq
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(co+20)))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	if eF&8220 != 0 {
		co = bs
		goto bz
	}
	cp = bs
	goto bo
aa:
	bu = 0
	eJ = m.G1
	if eJ == 2 {
		goto bA
	}
	at = f
	bv = ar
	bw = bu
	bx = bu
bB:
	eS = m.G1
	eT = m.G1
	if eT == 2 {
		goto bC
	}
	cq = bu
bD:
	if base.B2i32(eS == 0)|base.B2i32(cq == 0) != 0 {
		goto bE
	}
	cs = at
bF:
	e2 = m.G1
	if e2 == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fc = m.G1
	if fc == 1 {
		h = c
		i = w
		j = f
		k = ar
		l = z
		n = 2
		goto a
	}
	N = ct
	goto ab
bA:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 16
	eN = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(as)))
	eP = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = eO
	bv = eP
	bw = eQ
	bx = eR
	goto bB
bH:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = cr
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bx
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	ct = 0
	goto x
bC:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	cq = eZ
	goto bD
bE:
	cr = 0
	m.StepsLeft = b - 1
	e0 = Fn8637(m, at, bv, bw, bx, 10, cr)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto bH
	}
	cs = e0
	goto bF
bG:
	ct = cs
	goto x
ac:
	if N == 10 {
		ag = w
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, _consts[64]))
	O = fe
	goto ad
ae:
	by = 0
	fg = m.G1
	if fg == 2 {
		goto bI
	}
	aw = f
	bz = O
	bA = by
	bB = by
bJ:
	fp = m.G1
	fq = m.G1
	if fq == 2 {
		goto bK
	}
	cu = by
bL:
	if base.B2i32(fp == 0)|base.B2i32(cu == 0) != 0 {
		goto bM
	}
	cw = aw
bN:
	fz = m.G1
	if fz == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	fJ = m.G1
	if fJ == 1 {
		h = c
		i = w
		j = f
		k = N
		l = O
		n = 3
		goto a
	}
	ay = cx
	goto af
bI:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 16
	fk = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(av)))
	fm = *(*int32)(unsafe.Add(a, uint32(av)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = fl
	bz = fm
	bA = fn
	bB = fo
	goto bJ
bP:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = cv
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bB
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	cx = 0
	goto y
bK:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	cu = fw
	goto bL
bM:
	cv = 0
	m.StepsLeft = b - 1
	fx = Fn8637(m, aw, bz, bA, bB, 10, cv)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto bP
	}
	cw = fx
	goto bN
bO:
	cx = cw
	goto y
ag:
	if ay != 10 {
		aR = w
		t = ay
		u = N
		x = O
		goto p
	}
	bd = w
	goto i
ai:
	fM = m.G1
	if fM == 2 {
		goto bQ
	}
	aA = A
	bD = 3601
bR:
	fT = m.G1
	fU = m.G1
	if fU == 2 {
		goto bS
	}
	cz = 0
bT:
	if base.B2i32(fT == 0)|base.B2i32(cz == 0) != 0 {
		goto bU
	}
	cA = aA
bV:
	f3 = m.G1
	if f3 == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	gd = m.G1
	if gd == 1 {
		h = c
		i = A
		j = az
		k = bC
		l = B
		n = 4
		goto a
	}
	P = cC
	goto aj
bQ:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 8
	fQ = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(cy)))
	fS = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	aA = fR
	bD = fS
	goto bR
bX:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aA
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = bD
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 8
	cC = 0
	goto z
bS:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	cz = f0
	goto bT
bU:
	m.StepsLeft = b - 1
	f1 = Fn8485(m, aA, bD, 2)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto bX
	}
	cA = f1
	goto bV
bW:
	cC = cA
	goto z
ak:
	gf = m.G1
	if gf == 2 {
		goto bY
	}
	aB = A
	bE = 3537
bZ:
	gm = m.G1
	gn = m.G1
	if gn == 2 {
		goto b0
	}
	cE = 0
b1:
	if base.B2i32(gm == 0)|base.B2i32(cE == 0) != 0 {
		goto b2
	}
	cF = aB
b3:
	gx = m.G1
	if gx == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	gH = m.G1
	if gH == 1 {
		h = c
		i = A
		j = az
		k = P
		l = B
		n = 5
		goto a
	}
	p = cH
	goto al
bY:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 8
	gj = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(cD)))
	gl = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	aB = gk
	bE = gl
	goto bZ
b5:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aB
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = bE
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 8
	cH = 0
	goto A
b0:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cE = gu
	goto b1
b2:
	m.StepsLeft = b - 1
	gv = Fn8485(m, aB, bE, 2)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto b5
	}
	cF = gv
	goto b3
b4:
	cH = cF
	goto A
am:
	if p == 0 {
		goto j
	}
	if p&3 != 0 {
		goto j
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if gJ&31 != 12 {
		goto j
	}
	gK = *(*int32)(unsafe.Add(a, uint32(p+16)))
	bF = gK & -2
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF == 18091032 {
		bG = 1
		goto b7
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bF+52)))
	if cI != 0 {
		bF = cI
		goto b6
	}
j:
	bG = 0
b7:
	cJ = base.B2i32(bG == 0)
	if bG == 0 {
		aR = cJ
		t = p
		u = P
		x = B
		goto p
	}
	bH = cJ
	goto an
ao:
	aC = 0
	gM = m.G1
	if gM == 2 {
		goto b8
	}
	d = p
	Q = aC
	cK = aC
	R = aC
b9:
	gV = m.G1
	if gV == 2 {
		goto ca
	}
	S = aC
cb:
	g2 = m.G1
	if g2 != 0 {
		goto cc
	}
	C = base.B2i32(d == 0)
cd:
	g3 = m.G1
	if g3 == 0 {
		goto ce
	}
	bI = Q
	aE = C
	aF = R
cf:
	g5 = m.G1
	if g5 == 0 {
		goto cg
	}
	bK = bI
ch:
	g6 = m.G1
	cN = 0
	if base.B2i32(g6 == cN)|base.B2i32(S == cN) != 0 {
		goto ci
	}
cj:
	g8 = m.G1
	if g8 == 0 {
		goto ck
	}
	cO = bK
cl:
	g9 = m.G1
	if g9 == 0 {
		goto cm
	}
	T = cO
	U = aE
	V = aF
cn:
	hc = m.G1
	if T != 0 {
		goto co
	}
	cR = 1
cp:
	if cR == 0 {
		aH = d
		W = T
		goto k
	}
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(S == 1) != 0 {
		goto cq
	}
	q = T
cr:
	hg = m.G1
	if hg == 0 {
		goto cs
	}
ct:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(S == 2) != 0 {
		goto cu
	}
cv:
	hj = m.G1
	if hj == 0 {
		goto cw
	}
	cU = d
	cV = q
cx:
	aH = cU
	W = cV
k:
	hl = m.G1
	if hl == 0 {
		goto cy
	}
	X = aH
	aI = W
	aJ = U
	aK = V
l:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(S == 3) != 0 {
		goto cz
	}
cA:
	ho = m.G1
	if ho == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	hy = m.G1
	if hy == 1 {
		h = c
		i = bH
		j = p
		k = P
		l = B
		n = 6
		goto a
	}
	cX = cW
	goto ap
b8:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 16
	gQ = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(aD)))
	gS = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	d = gR
	Q = gU
	cK = gS
	R = gT
	goto b9
g:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = aP
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aL
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aO
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 16
	cW = 0
	goto B
ca:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	S = g1
	goto cb
cc:
	C = cK
	goto cd
ce:
	if C != 0 {
		X = d
		aI = Q
		aJ = C
		aK = R
		goto l
	}
	if d&3 != 0 {
		X = d
		aI = Q
		aJ = C
		aK = R
		goto l
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if g4&31 != 12 {
		X = d
		aI = Q
		aJ = C
		aK = R
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cM = cL & -2
	bI = cM
	aE = cM
	aF = cL
	goto cf
cg:
	aG = bI
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 18091032 {
		cO = aG
		goto cl
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aG+52)))
	if bJ != 0 {
		aG = bJ
		goto cC
	}
	bK = bJ
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn4019(m, aE, 18091032)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		aL = d
		aM = bK
		aN = aE
		aO = aF
		aP = 0
		goto g
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	cP = d + 20
	if aF&1 == 0 {
		goto cD
	}
	bL = cP
cE:
	cQ = bL + 4
	hb = *(*int32)(unsafe.Add(a, uint32(cQ)))
	T = hb
	U = bL
	V = cQ
	goto cn
cD:
	ha = *(*int32)(unsafe.Add(a, uint32(cP)))
	bL = ha
	goto cE
co:
	cR = hc
	goto cp
cq:
	m.StepsLeft = b - 1
	he = Fn9054(m, d)
	a = m.M
	b = m.StepsLeft
	cS = 1
	hf = m.G1
	if hf == cS {
		aL = d
		aM = T
		aN = U
		aO = V
		aP = cS
		goto g
	}
	q = he
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	if q == 0 {
		aH = d
		W = q
		goto k
	}
	if q&3 != 0 {
		aH = d
		W = q
		goto k
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn4467(m, d, q)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		aL = d
		aM = q
		aN = U
		aO = V
		aP = 2
		goto g
	}
	goto cv
cw:
	cT = U + 4
	hk = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = cT
	cV = hk
	goto cx
cy:
	cW = W
	goto B
cz:
	m.StepsLeft = b - 1
	Fn4020(m, X, 16890617)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		aL = X
		aM = aI
		aN = aJ
		aO = aK
		aP = 3
		goto g
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	hA = m.G1
	if hA == 2 {
		goto cF
	}
	aS = c
	bM = 3601
cG:
	hH = m.G1
	hI = m.G1
	if hI == 2 {
		goto cH
	}
	cZ = 0
cI:
	if base.B2i32(hH == 0)|base.B2i32(cZ == 0) != 0 {
		goto cJ
	}
	c0 = aS
cK:
	hR = m.G1
	if hR == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	h1 = m.G1
	if h1 == 1 {
		h = c
		i = aR
		j = t
		k = u
		l = x
		n = 7
		goto a
	}
	aT = c2
	goto ar
cF:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 8
	hE = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(cY)))
	hG = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	aS = hF
	bM = hG
	goto cG
cM:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aS
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = bM
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 8
	c2 = 0
	goto C
cH:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 4
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	cZ = hO
	goto cI
cJ:
	m.StepsLeft = b - 1
	hP = Fn8485(m, aS, bM, 2)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		goto cM
	}
	c0 = hP
	goto cK
cL:
	c2 = c0
	goto C
as:
	m.StepsLeft = b - 1
	h3 = Fn3123(m, aT, u)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		h = c
		i = aT
		j = t
		k = u
		l = x
		n = 8
		goto a
	}
	aU = h3
	goto at
au:
	c3 = base.B2i32(aU == 0)
	if aU == 0 {
		ag = c3
		goto b
	}
	bN = c3
	goto av
aw:
	h7 = m.G1
	if h7 == 2 {
		goto cN
	}
	aV = c
	bO = 3537
cO:
	ie = m.G1
	ig = m.G1
	if ig == 2 {
		goto cP
	}
	c5 = 0
cQ:
	if base.B2i32(ie == 0)|base.B2i32(c5 == 0) != 0 {
		goto cR
	}
	c6 = aV
cS:
	ip = m.G1
	if ip == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	iz = m.G1
	if iz == 1 {
		h = c
		i = bN
		j = t
		k = u
		l = x
		n = 9
		goto a
	}
	r = c8
	goto ax
cN:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 8
	ib = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(c4)))
	id = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	aV = ic
	bO = id
	goto cO
cU:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = 0
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aV
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = bO
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 8
	c8 = 0
	goto D
cP:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	c5 = im
	goto cQ
cR:
	m.StepsLeft = b - 1
	in = Fn8485(m, aV, bO, 2)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		goto cU
	}
	c6 = in
	goto cS
cT:
	c8 = c6
	goto D
ay:
	if r == 0 {
		goto m
	}
	if r&3 != 0 {
		goto m
	}
	iB = *(*int32)(unsafe.Add(a, uint32(r)))
	if iB&31 != 12 {
		goto m
	}
	iC = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bP = iC & -2
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bP == 18091032 {
		da = 1
		goto cW
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bP+52)))
	if c9 != 0 {
		bP = c9
		goto cV
	}
m:
	da = 0
cW:
	aW = base.B2i32(da == 0)
	goto az
aA:
	db = iD
	goto aB
aC:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(g == 10) != 0 {
		goto cX
	}
	dp = r
cY:
	bc = dp
	goto aD
cX:
	aX = 0
	iF = m.G1
	if iF == 2 {
		goto cZ
	}
	e = r
	Y = aX
	dc = aX
	Z = aX
c0:
	iO = m.G1
	if iO == 2 {
		goto c1
	}
	aa = aX
c2:
	iV = m.G1
	if iV != 0 {
		goto c3
	}
	D = base.B2i32(e == 0)
c4:
	iW = m.G1
	if iW == 0 {
		goto c5
	}
	bQ = Y
	aZ = D
	a0 = Z
c6:
	iY = m.G1
	if iY == 0 {
		goto c7
	}
	bS = bQ
c8:
	iZ = m.G1
	df = 0
	if base.B2i32(iZ == df)|base.B2i32(aa == df) != 0 {
		goto c9
	}
da:
	i1 = m.G1
	if i1 == 0 {
		goto db
	}
	dg = bS
dc:
	i2 = m.G1
	if i2 == 0 {
		goto dd
	}
	ab = dg
	ac = aZ
	ad = a0
de:
	i5 = m.G1
	if ab != 0 {
		goto df
	}
	dj = 1
dg:
	if dj == 0 {
		a2 = e
		ae = ab
		goto n
	}
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(aa == 1) != 0 {
		goto dh
	}
	s = ab
di:
	i9 = m.G1
	if i9 == 0 {
		goto dj
	}
dk:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(aa == 2) != 0 {
		goto dl
	}
dm:
	jc = m.G1
	if jc == 0 {
		goto dn
	}
	dm = e
	dn = s
do:
	a2 = dm
	ae = dn
n:
	je = m.G1
	if je == 0 {
		goto dp
	}
	af = a2
	a3 = ae
	a4 = ac
	a5 = ad
o:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(aa == 3) != 0 {
		goto dq
	}
dr:
	jh = m.G1
	if jh == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	jr = m.G1
	if jr == 1 {
		h = aW
		i = r
		j = t
		k = u
		l = x
		n = 10
		goto a
	}
	dp = do
	goto cY
cZ:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 16
	iJ = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(aY)))
	iL = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	e = iK
	Y = iN
	dc = iL
	Z = iM
	goto c0
h:
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = ba
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 4
	jn = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a6
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = a9
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 16
	do = 0
	goto E
c1:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	aa = iU
	goto c2
c3:
	D = dc
	goto c4
c5:
	if D != 0 {
		af = e
		a3 = Y
		a4 = D
		a5 = Z
		goto o
	}
	if e&3 != 0 {
		af = e
		a3 = Y
		a4 = D
		a5 = Z
		goto o
	}
	iX = *(*int32)(unsafe.Add(a, uint32(e)))
	if iX&31 != 12 {
		af = e
		a3 = Y
		a4 = D
		a5 = Z
		goto o
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e+16)))
	de = dd & -2
	bQ = de
	aZ = de
	a0 = dd
	goto c6
c7:
	a1 = bQ
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a1 == 18091032 {
		dg = a1
		goto dc
	}
	bR = *(*int32)(unsafe.Add(a, uint32(a1+52)))
	if bR != 0 {
		a1 = bR
		goto dt
	}
	bS = bR
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn4019(m, aZ, 18091032)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		a6 = e
		a7 = bS
		a8 = aZ
		a9 = a0
		ba = 0
		goto h
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	dh = e + 20
	if a0&1 == 0 {
		goto du
	}
	bT = dh
dv:
	di = bT + 4
	i4 = *(*int32)(unsafe.Add(a, uint32(di)))
	ab = i4
	ac = bT
	ad = di
	goto de
du:
	i3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	bT = i3
	goto dv
df:
	dj = i5
	goto dg
dh:
	m.StepsLeft = b - 1
	i7 = Fn9054(m, e)
	a = m.M
	b = m.StepsLeft
	dk = 1
	i8 = m.G1
	if i8 == dk {
		a6 = e
		a7 = ab
		a8 = ac
		a9 = ad
		ba = dk
		goto h
	}
	s = i7
	goto di
dj:
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	if s == 0 {
		a2 = e
		ae = s
		goto n
	}
	if s&3 != 0 {
		a2 = e
		ae = s
		goto n
	}
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn4467(m, e, s)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		a6 = e
		a7 = s
		a8 = ac
		a9 = ad
		ba = 2
		goto h
	}
	goto dm
dn:
	dl = ac + 4
	jd = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = dl
	dn = jd
	goto do
dp:
	do = ae
	goto E
dq:
	m.StepsLeft = b - 1
	Fn4020(m, af, 16890617)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		a6 = af
		a7 = a3
		a8 = a4
		a9 = a5
		ba = 3
		goto h
	}
	goto dr
ds:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	jt = Fn3123(m, bc, t)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		h = aW
		i = bc
		j = t
		k = u
		l = x
		n = 11
		goto a
	}
	bU = jt
	goto aF
aG:
	dq = ag
	goto aH
aI:
	m.G0 = G + 16
	m.StepsLeft = b
	return bd
}
func Fn4128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, c1, c2, c3, c4, c5, o, c6, c7, c8, c9, da, db, I, ap, c int32
	var bs, cd, ce, dc, dd, de, df, dg, dh, di, d, dj, dk, bt, aq, cf int32
	var cg, dl, ch, bu, ci, g, dm, ar, dn, do, cj, dp, dq, J, dr, ds int32
	var dt, du, dv, p, dw, dx, dy, dz, dA, dB, q, h, bv, ck, bw, bx int32
	var dC, dD, dE, dF, dG, dH, dI, K, dJ, dK, cl, L, dL, cm, dM, dN int32
	var as, dO, cn, N, O, dP, dQ, dR, dS, at, dT, by, dU, dV, co, dW int32
	var au, av, dX, dY, dZ, bz, d0, d1, bA, bB, d2, cp, d3, d4, d5, aw int32
	var ax, ay, az, aA, aB, d6, d7, d8, d9, ea, eb, r, ec, ed, ee, cq int32
	var ef, eg, eh, cr, ei, ej, P, ek, el, em, en, eo, s, ep, eq, er int32
	var es, et, eu, t, i, bC, cs, bD, bE, ev, ew, ex, ey, ez, eA, eB int32
	var Q, eC, eD, ct, R, eE, cu, eF, eG, aC, eH, cv, S, T, eI, eJ int32
	var eK, eL, aD, eM, bF, eN, eO, cw, eP, aE, aF, eQ, eR, eS, bG, eT int32
	var eU, bH, bI, eV, cx, eW, eX, eY, aG, aH, aI, aJ, aK, aL, eZ, e0 int32
	var e1, e2, e3, e4, u, e5, e6, e7, e8, e9, fa, fb, fc, U, fd, fe int32
	var ff, fg, fh, v, fi, fj, fk, fl, fm, fn, w, j, bJ, cy, bK, bL int32
	var fo, fp, fq, fr, fs, ft, fu, V, fv, fw, cz, W, fx, cA, fy, fz int32
	var aM, fA, cB, X, Y, fB, fC, fD, fE, aN, fF, bM, fG, fH, cC, fI int32
	var aO, aP, fJ, fK, fL, bN, fM, fN, bO, bP, fO, cD, fP, fQ, fR, aQ int32
	var aR, aS, aT, aU, aV, fS, fT, fU, fV, fW, fX, x, fY, fZ, f0, f1 int32
	var f2, f3, f4, f5, Z, f6, f7, f8, f9, ga, y, gb, gc, gd, ge, gf int32
	var gg, z, k, bQ, cE, bR, bS, gh, gi, gj, gk, gl, gm, gn, aa, gp int32
	var gq, cF, ab, gr, cG, gs, gt, aW, gu, cH, ac, ad, gv, gw, gx, gy int32
	var aX, gz, bT, gA, gB, cI, gC, aY, aZ, gD, gE, gF, bU, gG, gH, bV int32
	var bW, gI, cJ, gJ, gK, gL, a0, a1, a2, a3, a4, a5, gM, gN, gO, gP int32
	var gQ, gR, A, gS, gT, gU, gV, gW, gX, gY, gZ, ae, g0, g1, g2, g3 int32
	var g4, B, g5, g6, g7, g8, g9, ha, C, l, bX, cK, bY, bZ, hb, hc int32
	var hd, he, hf, hg, hh, af, hi, hj, cL, ag, hk, cM, hl, hm, a6, hn int32
	var cN, ah, ai, ho, hp, hq, hr, a7, hs, b0, ht, hu, cO, hv, a8, a9 int32
	var hw, hx, hy, b1, hz, hA, b2, b3, hB, cP, hC, hD, hE, ba, bb, bc int32
	var bd, be, bf, hF, hG, hH, hI, hJ, hK, D, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, aj, hT, hU, hV, hW, hX, E, hY, hZ, h0, h1, h2, h3, F int32
	var n, b4, cQ, b5, b6, h4, h5, h6, h7, h8, h9, ia, ak, ib, ic, cR int32
	var al, id, cS, ie, ig, bg, ih, cT, am, an, ii, ij, ik, il, bh, im int32
	var b7, in, io, cU, ip, bi, bj, iq, ir, is, b8, it, iu, b9, ca, iv int32
	var cV, iw, ix, iy, bk, bl, bm, bn, bo, bp, iz, iA, iB, iC, iD, iE int32
	var G, iF, iG, iH, iI, iJ, iK, bq, iL, iM, iN, br, iO, iP, cW, cb int32
	var iQ, iR, iS, cc, iT, iU, iV, iW, iX, iY, cX, cY, iZ, i0, cZ, c0 int32
	var i1, e, f, i2, i3, i4, i5, i6, i7, H, i8, i9, ja int32
	_, _, _, _, _, _ = d3, eW, fP, gJ, hC, iw
	ao = 0
	c1 = m.G1
	if c1 == 2 {
		goto u
	}
	I = l0
	ap = l1
	c = l2
	bs = l3
	cd = ao
	ce = ao
v:
	dc = m.G1
	if dc == 2 {
		goto w
	}
	d = ao
x:
	dj = m.G1
	if dj == 0 {
		goto y
	}
	bu = cd
	ci = ao
	g = ce
z:
	dm = m.G1
	if dm == 0 {
		goto A
	}
	ar = bu
B:
	dn = m.G1
	if dn == 0 {
		goto C
	}
D:
	do = m.G1
	cj = 0
	if base.B2i32(do == cj)|base.B2i32(d == cj) != 0 {
		goto E
	}
F:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(d == 1) != 0 {
		goto G
	}
H:
	eg = m.G1
	if eg == 0 {
		goto b
	}
I:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
K:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
M:
	e9 = m.G1
	if e9 == 0 {
		goto b
	}
N:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(d == 4) != 0 {
		goto O
	}
P:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	f2 = m.G1
	if f2 == 0 {
		goto b
	}
S:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
U:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 7) != 0 {
		goto V
	}
W:
	gW = m.G1
	if gW == 0 {
		goto b
	}
X:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 8) != 0 {
		goto Y
	}
Z:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(d == 9) != 0 {
		goto aa
	}
ab:
	hP = m.G1
	if hP == 0 {
		goto b
	}
ac:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(d == 10) != 0 {
		goto ad
	}
ae:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(d == 11) != 0 {
		goto af
	}
ag:
	iJ = m.G1
	if iJ == 0 {
		goto b
	}
ah:
	iK = m.G1
	if iK != 0 {
		goto ai
	}
	bq = g + 12
aj:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(d == 12) != 0 {
		goto ak
	}
	br = bq
al:
	iO = m.G1
	if iO == 0 {
		goto am
	}
	cW = br
an:
	cb = cW
ao:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(d == 13) != 0 {
		goto ap
	}
aq:
	iS = m.G1
	if iS == 0 {
		goto b
	}
	cc = cb
ar:
	iT = m.G1
	if iT == 0 {
		goto as
	}
at:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(d == 14) != 0 {
		goto au
	}
av:
	iW = m.G1
	if iW == 0 {
		goto aw
	}
ax:
	iX = m.G1
	if iX == 0 {
		goto ay
	}
b:
	iY = m.G1
	if iY == 0 {
		goto az
	}
	cZ = ar
aA:
	c0 = cZ
aB:
	i1 = m.G1
	if i1 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 24
	c5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	da = *(*int32)(unsafe.Add(a, uint32(o)+16))
	db = *(*int32)(unsafe.Add(a, uint32(o)+20))
	I = c6
	ap = c7
	c = c8
	bs = c9
	cd = db
	ce = da
	goto v
a:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = f
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ar
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 24
	m.StepsLeft = b
	return 0
w:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	d = di
	goto x
y:
	dk = m.G0
	bt = dk - 16
	m.G0 = bt
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = aq
	cf = I + 84
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if cg&aq != 0 {
		goto aD
	}
	dl = cg | 1
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(dl)
	ch = 0
aE:
	bu = aq
	ci = ch
	g = bt
	goto z
aD:
	ch = aq
	goto aE
A:
	if ci != 0 {
		c0 = bu
		goto aB
	}
	ar = c & 15
	goto B
C:
	switch ar {
	case 0:
		goto ax
	case 1:
	case 2:
		goto N
	case 3:
		goto I
	case 4:
		goto X
	case 5:
		goto S
	case 6:
		goto ah
	case 7:
		goto ac
	case 8:
		cb = c
		goto ao
	default:
		cc = c
		goto ar
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn4193(m, 2)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		e = c
		f = 0
		goto a
	}
	goto F
G:
	J = 0
	dr = m.G1
	if dr == 2 {
		goto aF
	}
	q = 17002102
	h = 18
	bv = J
	ck = J
	bw = J
	bx = J
aG:
	dC = m.G1
	if dC == 2 {
		goto aH
	}
	K = J
aI:
	dJ = m.G1
	if dJ == 0 {
		goto aJ
	}
	L = ck
aK:
	dL = m.G1
	cm = 0
	if base.B2i32(dL == cm)|base.B2i32(K == cm) != 0 {
		goto aL
	}
	as = bv
aM:
	dO = m.G1
	if dO == 0 {
		goto aN
	}
	N = bw
	O = bx
aO:
	dP = m.G1
	if dP == 0 {
		goto aP
	}
	at = as
aQ:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(K == 1) != 0 {
		goto aR
	}
	co = q
aS:
	dW = m.G1
	if dW == 0 {
		goto i
	}
	au = co
	av = at
aT:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(K == 2) != 0 {
		goto aU
	}
	bz = au
aV:
	d0 = m.G1
	if d0 == 0 {
		goto aW
	}
	bA = bz
	bB = h
aX:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(K == 3) != 0 {
		goto aY
	}
i:
	d5 = m.G1
	if d5 == 0 {
		goto aZ
	}
j:
	cq = 1
	ef = m.G1
	if ef == cq {
		e = c
		f = cq
		goto a
	}
	goto H
aF:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 24
	dv = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = dw
	h = dB
	bv = dx
	ck = dy
	bw = dz
	bx = dA
	goto aG
c:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = aB
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aA
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 24
	goto j
aH:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	K = dI
	goto aI
aJ:
	dK = m.G0
	cl = dK - 16
	m.G0 = cl
	L = cl
	goto aK
aL:
	m.StepsLeft = b - 1
	dM = Fn6648(m)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		aw = q
		ax = h
		ay = bv
		az = bw
		aA = bx
		aB = 0
		goto c
	}
	as = dM
	goto aM
aN:
	cn = *(*int32)(unsafe.Add(a, _consts[65]))
	N = base.B2i32(as == cn)
	O = cn
	goto aO
aP:
	if N == 0 {
		goto a0
	}
a1:
	dS = *(*int32)(unsafe.Add(a, _consts[66]))
	at = dS
	goto aQ
a0:
	dQ = *(*int32)(unsafe.Add(a, uint32(O+12)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+8)))
	if 0 <= dR {
		au = q
		av = as
		goto aT
	}
	goto a1
aR:
	by = 1
	m.StepsLeft = b - 1
	dU = Fn9814(m, q, by, h, at)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == by {
		aw = q
		ax = h
		ay = at
		az = N
		aA = O
		aB = by
		goto c
	}
	co = dU
	goto aS
aU:
	m.StepsLeft = b - 1
	dY = Fn7543(m, au, h)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		aw = au
		ax = h
		ay = av
		az = N
		aA = O
		aB = 2
		goto c
	}
	bz = dY
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bz
	d1 = *(*int32)(unsafe.Add(a, _consts[67]))
	bA = d1
	bB = L + 12
	goto aX
aY:
	cp = 1
	m.StepsLeft = b - 1
	d3 = Fn8712(m, av, bA, cp, bB)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == cp {
		aw = bA
		ax = bB
		ay = av
		az = N
		aA = O
		aB = 3
		goto c
	}
	goto i
aZ:
	m.G0 = L + 16
	goto j
J:
	cr = 2
	m.StepsLeft = b - 1
	Fn4193(m, cr)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		e = c
		f = cr
		goto a
	}
	goto K
L:
	P = 0
	ek = m.G1
	if ek == 2 {
		goto a2
	}
	t = 16998767
	i = 16
	bC = P
	cs = P
	bD = P
	bE = P
a3:
	ev = m.G1
	if ev == 2 {
		goto a4
	}
	Q = P
a5:
	eC = m.G1
	if eC == 0 {
		goto a6
	}
	R = cs
a7:
	eE = m.G1
	cu = 0
	if base.B2i32(eE == cu)|base.B2i32(Q == cu) != 0 {
		goto a8
	}
	aC = bC
a9:
	eH = m.G1
	if eH == 0 {
		goto ba
	}
	S = bD
	T = bE
bb:
	eI = m.G1
	if eI == 0 {
		goto bc
	}
	aD = aC
bd:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(Q == 1) != 0 {
		goto be
	}
	cw = t
bf:
	eP = m.G1
	if eP == 0 {
		goto k
	}
	aE = cw
	aF = aD
bg:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(Q == 2) != 0 {
		goto bh
	}
	bG = aE
bi:
	eT = m.G1
	if eT == 0 {
		goto bj
	}
	bH = bG
	bI = i
bk:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(Q == 3) != 0 {
		goto bl
	}
k:
	eY = m.G1
	if eY == 0 {
		goto bm
	}
l:
	e8 = m.G1
	if e8 == 1 {
		e = c
		f = 3
		goto a
	}
	goto M
a2:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 24
	eo = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(s)))
	eq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	er = *(*int32)(unsafe.Add(a, uint32(s)+12))
	es = *(*int32)(unsafe.Add(a, uint32(s)+16))
	et = *(*int32)(unsafe.Add(a, uint32(s)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = ep
	i = eu
	bC = eq
	cs = er
	bD = es
	bE = et
	goto a3
d:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aL
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aK
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 24
	goto l
a4:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	Q = eB
	goto a5
a6:
	eD = m.G0
	ct = eD - 16
	m.G0 = ct
	R = ct
	goto a7
a8:
	m.StepsLeft = b - 1
	eF = Fn6648(m)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		aG = t
		aH = i
		aI = bC
		aJ = bD
		aK = bE
		aL = 0
		goto d
	}
	aC = eF
	goto a9
ba:
	cv = *(*int32)(unsafe.Add(a, _consts[65]))
	S = base.B2i32(aC == cv)
	T = cv
	goto bb
bc:
	if S == 0 {
		goto bn
	}
bo:
	eL = *(*int32)(unsafe.Add(a, _consts[66]))
	aD = eL
	goto bd
bn:
	eJ = *(*int32)(unsafe.Add(a, uint32(T+12)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+8)))
	if 0 <= eK {
		aE = t
		aF = aC
		goto bg
	}
	goto bo
be:
	bF = 1
	m.StepsLeft = b - 1
	eN = Fn9814(m, t, bF, i, aD)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == bF {
		aG = t
		aH = i
		aI = aD
		aJ = S
		aK = T
		aL = bF
		goto d
	}
	cw = eN
	goto bf
bh:
	m.StepsLeft = b - 1
	eR = Fn7543(m, aE, i)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		aG = aE
		aH = i
		aI = aF
		aJ = S
		aK = T
		aL = 2
		goto d
	}
	bG = eR
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bG
	eU = *(*int32)(unsafe.Add(a, _consts[67]))
	bH = eU
	bI = R + 12
	goto bk
bl:
	cx = 1
	m.StepsLeft = b - 1
	eW = Fn8712(m, aF, bH, cx, bI)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == cx {
		aG = bH
		aH = bI
		aI = aF
		aJ = S
		aK = T
		aL = 3
		goto d
	}
	goto k
bm:
	m.G0 = R + 16
	goto l
O:
	m.StepsLeft = b - 1
	Fn4193(m, 2)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		e = c
		f = 4
		goto a
	}
	goto P
Q:
	U = 0
	fd = m.G1
	if fd == 2 {
		goto bp
	}
	w = 17003030
	j = 17
	bJ = U
	cy = U
	bK = U
	bL = U
bq:
	fo = m.G1
	if fo == 2 {
		goto br
	}
	V = U
bs:
	fv = m.G1
	if fv == 0 {
		goto bt
	}
	W = cy
bu:
	fx = m.G1
	cA = 0
	if base.B2i32(fx == cA)|base.B2i32(V == cA) != 0 {
		goto bv
	}
	aM = bJ
bw:
	fA = m.G1
	if fA == 0 {
		goto bx
	}
	X = bK
	Y = bL
by:
	fB = m.G1
	if fB == 0 {
		goto bz
	}
	aN = aM
bA:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(V == 1) != 0 {
		goto bB
	}
	cC = w
bC:
	fI = m.G1
	if fI == 0 {
		goto m
	}
	aO = cC
	aP = aN
bD:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(V == 2) != 0 {
		goto bE
	}
	bN = aO
bF:
	fM = m.G1
	if fM == 0 {
		goto bG
	}
	bO = bN
	bP = j
bH:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(V == 3) != 0 {
		goto bI
	}
m:
	fR = m.G1
	if fR == 0 {
		goto bJ
	}
n:
	f1 = m.G1
	if f1 == 1 {
		e = c
		f = 5
		goto a
	}
	goto R
bp:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 24
	fh = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(v)))
	fj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(v)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(v)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = fi
	j = fn
	bJ = fj
	cy = fk
	bK = fl
	bL = fm
	goto bq
e:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = aV
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aU
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 24
	goto n
br:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	V = fu
	goto bs
bt:
	fw = m.G0
	cz = fw - 16
	m.G0 = cz
	W = cz
	goto bu
bv:
	m.StepsLeft = b - 1
	fy = Fn6648(m)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		aQ = w
		aR = j
		aS = bJ
		aT = bK
		aU = bL
		aV = 0
		goto e
	}
	aM = fy
	goto bw
bx:
	cB = *(*int32)(unsafe.Add(a, _consts[65]))
	X = base.B2i32(aM == cB)
	Y = cB
	goto by
bz:
	if X == 0 {
		goto bK
	}
bL:
	fE = *(*int32)(unsafe.Add(a, _consts[66]))
	aN = fE
	goto bA
bK:
	fC = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC+8)))
	if 0 <= fD {
		aO = w
		aP = aM
		goto bD
	}
	goto bL
bB:
	bM = 1
	m.StepsLeft = b - 1
	fG = Fn9814(m, w, bM, j, aN)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == bM {
		aQ = w
		aR = j
		aS = aN
		aT = X
		aU = Y
		aV = bM
		goto e
	}
	cC = fG
	goto bC
bE:
	m.StepsLeft = b - 1
	fK = Fn7543(m, aO, j)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		aQ = aO
		aR = j
		aS = aP
		aT = X
		aU = Y
		aV = 2
		goto e
	}
	bN = fK
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bN
	fN = *(*int32)(unsafe.Add(a, _consts[67]))
	bO = fN
	bP = W + 12
	goto bH
bI:
	cD = 1
	m.StepsLeft = b - 1
	fP = Fn8712(m, aP, bO, cD, bP)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == cD {
		aQ = bO
		aR = bP
		aS = aP
		aT = X
		aU = Y
		aV = 3
		goto e
	}
	goto m
bJ:
	m.G0 = W + 16
	goto n
T:
	m.StepsLeft = b - 1
	Fn4193(m, 2)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		e = c
		f = 6
		goto a
	}
	goto U
V:
	Z = 0
	f6 = m.G1
	if f6 == 2 {
		goto bM
	}
	z = 17002016
	k = 16
	bQ = Z
	cE = Z
	bR = Z
	bS = Z
bN:
	gh = m.G1
	if gh == 2 {
		goto bO
	}
	aa = Z
bP:
	gp = m.G1
	if gp == 0 {
		goto bQ
	}
	ab = cE
bR:
	gr = m.G1
	cG = 0
	if base.B2i32(gr == cG)|base.B2i32(aa == cG) != 0 {
		goto bS
	}
	aW = bQ
bT:
	gu = m.G1
	if gu == 0 {
		goto bU
	}
	ac = bR
	ad = bS
bV:
	gv = m.G1
	if gv == 0 {
		goto bW
	}
	aX = aW
bX:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(aa == 1) != 0 {
		goto bY
	}
	cI = z
bZ:
	gC = m.G1
	if gC == 0 {
		goto o
	}
	aY = cI
	aZ = aX
b0:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(aa == 2) != 0 {
		goto b1
	}
	bU = aY
b2:
	gG = m.G1
	if gG == 0 {
		goto b3
	}
	bV = bU
	bW = k
b4:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(aa == 3) != 0 {
		goto b5
	}
o:
	gL = m.G1
	if gL == 0 {
		goto b6
	}
p:
	gV = m.G1
	if gV == 1 {
		e = c
		f = 7
		goto a
	}
	goto W
bM:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 24
	ga = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(y)))
	gc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(y)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(y)+20))
	gg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = gb
	k = gg
	bQ = gc
	cE = gd
	bR = ge
	bS = gf
	goto bN
f:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = a5
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = a4
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 24
	goto p
bO:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	aa = gn
	goto bP
bQ:
	gq = m.G0
	cF = gq - 16
	m.G0 = cF
	ab = cF
	goto bR
bS:
	m.StepsLeft = b - 1
	gs = Fn6648(m)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		a0 = z
		a1 = k
		a2 = bQ
		a3 = bR
		a4 = bS
		a5 = 0
		goto f
	}
	aW = gs
	goto bT
bU:
	cH = *(*int32)(unsafe.Add(a, _consts[65]))
	ac = base.B2i32(aW == cH)
	ad = cH
	goto bV
bW:
	if ac == 0 {
		goto b7
	}
b8:
	gy = *(*int32)(unsafe.Add(a, _consts[66]))
	aX = gy
	goto bX
b7:
	gw = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw+8)))
	if 0 <= gx {
		aY = z
		aZ = aW
		goto b0
	}
	goto b8
bY:
	bT = 1
	m.StepsLeft = b - 1
	gA = Fn9814(m, z, bT, k, aX)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == bT {
		a0 = z
		a1 = k
		a2 = aX
		a3 = ac
		a4 = ad
		a5 = bT
		goto f
	}
	cI = gA
	goto bZ
b1:
	m.StepsLeft = b - 1
	gE = Fn7543(m, aY, k)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		a0 = aY
		a1 = k
		a2 = aZ
		a3 = ac
		a4 = ad
		a5 = 2
		goto f
	}
	bU = gE
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bU
	gH = *(*int32)(unsafe.Add(a, _consts[67]))
	bV = gH
	bW = ab + 12
	goto b4
b5:
	cJ = 1
	m.StepsLeft = b - 1
	gJ = Fn8712(m, aZ, bV, cJ, bW)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == cJ {
		a0 = bV
		a1 = bW
		a2 = aZ
		a3 = ac
		a4 = ad
		a5 = 3
		goto f
	}
	goto o
b6:
	m.G0 = ab + 16
	goto p
Y:
	m.StepsLeft = b - 1
	Fn4193(m, 2)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		e = c
		f = 8
		goto a
	}
	goto Z
aa:
	ae = 0
	g0 = m.G1
	if g0 == 2 {
		goto b9
	}
	C = 17003278
	l = 31
	bX = ae
	cK = ae
	bY = ae
	bZ = ae
ca:
	hb = m.G1
	if hb == 2 {
		goto cb
	}
	af = ae
cc:
	hi = m.G1
	if hi == 0 {
		goto cd
	}
	ag = cK
ce:
	hk = m.G1
	cM = 0
	if base.B2i32(hk == cM)|base.B2i32(af == cM) != 0 {
		goto cf
	}
	a6 = bX
cg:
	hn = m.G1
	if hn == 0 {
		goto ch
	}
	ah = bY
	ai = bZ
ci:
	ho = m.G1
	if ho == 0 {
		goto cj
	}
	a7 = a6
ck:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(af == 1) != 0 {
		goto cl
	}
	cO = C
cm:
	hv = m.G1
	if hv == 0 {
		goto q
	}
	a8 = cO
	a9 = a7
cn:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(af == 2) != 0 {
		goto co
	}
	b1 = a8
cp:
	hz = m.G1
	if hz == 0 {
		goto cq
	}
	b2 = b1
	b3 = l
cr:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(af == 3) != 0 {
		goto cs
	}
q:
	hE = m.G1
	if hE == 0 {
		goto ct
	}
r:
	hO = m.G1
	if hO == 1 {
		e = c
		f = 9
		goto a
	}
	goto ab
b9:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 24
	g4 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(B)))
	g6 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	g9 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ha = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = g5
	l = ha
	bX = g6
	cK = g7
	bY = g8
	bZ = g9
	goto ca
g:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = bf
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = be
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 24
	goto r
cb:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	af = hh
	goto cc
cd:
	hj = m.G0
	cL = hj - 16
	m.G0 = cL
	ag = cL
	goto ce
cf:
	m.StepsLeft = b - 1
	hl = Fn6648(m)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		ba = C
		bb = l
		bc = bX
		bd = bY
		be = bZ
		bf = 0
		goto g
	}
	a6 = hl
	goto cg
ch:
	cN = *(*int32)(unsafe.Add(a, _consts[65]))
	ah = base.B2i32(a6 == cN)
	ai = cN
	goto ci
cj:
	if ah == 0 {
		goto cu
	}
cv:
	hr = *(*int32)(unsafe.Add(a, _consts[66]))
	a7 = hr
	goto ck
cu:
	hp = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp+8)))
	if 0 <= hq {
		a8 = C
		a9 = a6
		goto cn
	}
	goto cv
cl:
	b0 = 1
	m.StepsLeft = b - 1
	ht = Fn9814(m, C, b0, l, a7)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == b0 {
		ba = C
		bb = l
		bc = a7
		bd = ah
		be = ai
		bf = b0
		goto g
	}
	cO = ht
	goto cm
co:
	m.StepsLeft = b - 1
	hx = Fn7543(m, a8, l)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		ba = a8
		bb = l
		bc = a9
		bd = ah
		be = ai
		bf = 2
		goto g
	}
	b1 = hx
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = b1
	hA = *(*int32)(unsafe.Add(a, _consts[67]))
	b2 = hA
	b3 = ag + 12
	goto cr
cs:
	cP = 1
	m.StepsLeft = b - 1
	hC = Fn8712(m, a9, b2, cP, b3)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == cP {
		ba = b2
		bb = b3
		bc = a9
		bd = ah
		be = ai
		bf = 3
		goto g
	}
	goto q
ct:
	m.G0 = ag + 16
	goto r
ad:
	m.StepsLeft = b - 1
	Fn4193(m, 2)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		e = c
		f = 10
		goto a
	}
	goto ae
af:
	aj = 0
	hT = m.G1
	if hT == 2 {
		goto cw
	}
	F = 16998686
	n = 17
	b4 = aj
	cQ = aj
	b5 = aj
	b6 = aj
cx:
	h4 = m.G1
	if h4 == 2 {
		goto cy
	}
	ak = aj
cz:
	ib = m.G1
	if ib == 0 {
		goto cA
	}
	al = cQ
cB:
	id = m.G1
	cS = 0
	if base.B2i32(id == cS)|base.B2i32(ak == cS) != 0 {
		goto cC
	}
	bg = b4
cD:
	ih = m.G1
	if ih == 0 {
		goto cE
	}
	am = b5
	an = b6
cF:
	ii = m.G1
	if ii == 0 {
		goto cG
	}
	bh = bg
cH:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(ak == 1) != 0 {
		goto cI
	}
	cU = F
cJ:
	ip = m.G1
	if ip == 0 {
		goto s
	}
	bi = cU
	bj = bh
cK:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(ak == 2) != 0 {
		goto cL
	}
	b8 = bi
cM:
	it = m.G1
	if it == 0 {
		goto cN
	}
	b9 = b8
	ca = n
cO:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(ak == 3) != 0 {
		goto cP
	}
s:
	iy = m.G1
	if iy == 0 {
		goto cQ
	}
t:
	iI = m.G1
	if iI == 1 {
		e = c
		f = 11
		goto a
	}
	goto ag
cw:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 24
	hX = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(E)))
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	h2 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	h3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = hY
	n = h3
	b4 = hZ
	cQ = h0
	b5 = h1
	b6 = h2
	goto cx
h:
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = bp
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 4
	iE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bk
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bo
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 24
	goto t
cy:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ak = ia
	goto cz
cA:
	ic = m.G0
	cR = ic - 16
	m.G0 = cR
	al = cR
	goto cB
cC:
	m.StepsLeft = b - 1
	ie = Fn6648(m)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		bk = F
		bl = n
		bm = b4
		bn = b5
		bo = b6
		bp = 0
		goto h
	}
	bg = ie
	goto cD
cE:
	cT = *(*int32)(unsafe.Add(a, _consts[65]))
	am = base.B2i32(bg == cT)
	an = cT
	goto cF
cG:
	if am == 0 {
		goto cR
	}
cS:
	il = *(*int32)(unsafe.Add(a, _consts[66]))
	bh = il
	goto cH
cR:
	ij = *(*int32)(unsafe.Add(a, uint32(an+12)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij+8)))
	if 0 <= ik {
		bi = F
		bj = bg
		goto cK
	}
	goto cS
cI:
	b7 = 1
	m.StepsLeft = b - 1
	in = Fn9814(m, F, b7, n, bh)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == b7 {
		bk = F
		bl = n
		bm = bh
		bn = am
		bo = an
		bp = b7
		goto h
	}
	cU = in
	goto cJ
cL:
	m.StepsLeft = b - 1
	ir = Fn7543(m, bi, n)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		bk = bi
		bl = n
		bm = bj
		bn = am
		bo = an
		bp = 2
		goto h
	}
	b8 = ir
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = b8
	iu = *(*int32)(unsafe.Add(a, _consts[67]))
	b9 = iu
	ca = al + 12
	goto cO
cP:
	cV = 1
	m.StepsLeft = b - 1
	iw = Fn8712(m, bj, b9, cV, ca)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == cV {
		bk = b9
		bl = ca
		bm = bj
		bn = am
		bo = an
		bp = 3
		goto h
	}
	goto s
cQ:
	m.G0 = al + 16
	goto t
ai:
	bq = c
	goto aj
ak:
	m.StepsLeft = b - 1
	iM = Fn4130(m, ap, bq, 0)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		e = bq
		f = 12
		goto a
	}
	br = iM
	goto al
am:
	iP = base.B2i32(br&1 == 0)
	if br&1 == 0 {
		goto b
	}
	cW = iP
	goto an
ap:
	m.StepsLeft = b - 1
	Fn4119(m, I, ap, 2, bs)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		e = cb
		f = 13
		goto a
	}
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	goto at
au:
	m.StepsLeft = b - 1
	Fn4013(m, 16905361, g)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		e = cc
		f = 14
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto b
az:
	cX = I + 84
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if cY&1 != 0 {
		goto cT
	}
cU:
	i0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cZ = i0
	goto aA
cT:
	iZ = cY & 254
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(iZ)
	goto cU
aC:
	m.G0 = g + 16
	m.StepsLeft = b
	return c0
}
func Fn4227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, b3, b4, b5, b6, b7, w, b8, b9, ca, cb, cc, cd, i, e, a9 int32
	var ba, au, av, ce, cf, cg, ch, ci, cj, ck, g, cl, cm, bb, c, O int32
	var cn, co, cp, P, j, h, cq, aw, bc, ax, ay, Q, cr, bd, cs, ct int32
	var be, az, d, cu, R, cv, S, cw, cx, cy, cz, cA, aA, cB, cC, cD int32
	var C, bf, bg, cE, cF, cG, cH, cI, cJ, cK, D, cL, cM, bh, bi, s int32
	var bj, E, cN, cO, cP, bk, cQ, cR, aB, cS, T, cT, F, cU, cV, bl int32
	var cW, U, cX, bm, cY, V, cZ, c0, c1, aC, c2, aD, c3, c4, c5, W int32
	var X, Y, c6, c7, c8, c9, da, db, aE, dc, dd, de, bn, bo, df, aF int32
	var dg, aG, dh, di, dj, dk, dl, aH, dm, dn, do, f, bp, bq, dp, dq int32
	var dr, ds, dt, du, dv, G, dw, dx, br, Z, x, dy, dz, dA, H, dB int32
	var bs, dC, bt, dD, dE, aI, dF, I, dG, bu, dH, bv, dI, aJ, dJ, aa int32
	var dK, dL, dM, bw, dN, dO, bx, ab, by, dP, dQ, dR, bz, dS, ac, ad int32
	var ae, dT, dU, dV, dW, dX, dY, aK, dZ, d0, d1, bA, d2, af, d3, ag int32
	var d4, aL, bB, d5, d6, bC, ah, t, u, d7, bD, d8, d9, ea, eb, ec int32
	var bE, ed, ee, ai, bF, ef, aM, eg, eh, ei, ej, ek, el, em, en, bG int32
	var eo, ep, aN, eq, bH, er, es, aO, et, eu, ev, ew, ex, ey, bI, ez int32
	var eA, eB, bJ, eC, aj, eD, eE, y, eF, eG, eH, ak, eI, bK, v, bL int32
	var al, aP, eJ, eK, J, eL, aQ, eM, eN, eO, eP, eQ, am, eR, eS, eT int32
	var eU, K, an, aR, ao, eV, eW, eX, eY, eZ, e0, e1, ap, e2, bM, e3 int32
	var e4, aq, e5, e6, bN, e7, aS, e8, e9, fa, bO, fb, aT, aU, aV, fc int32
	var fd, fe, ff, fg, fh, ar, fi, fj, fk, bP, fl, k, fm, bQ, bR, fn int32
	var fo, bS, bT, bU, fp, fq, bV, aW, z, A, fr, fs, ft, L, fu, aX int32
	var aY, aZ, a0, fv, bW, fw, bX, bY, bZ, b0, b1, fx, b2, a1, a2, a3 int32
	var a4, as, fy, at, a5, a6, a7, a8, fz, fA, fB, l, n, o, p, q int32
	var r, fC, fD, fE, fF, fG, fH, B, fI, fJ, fK int32
	N = 0
	b3 = m.G1
	if b3 == 2 {
		goto p
	}
	i = l0
	e = l1
	a9 = l2
	ba = N
	au = N
	av = N
q:
	ce = m.G1
	if ce == 2 {
		goto r
	}
	g = N
s:
	cl = m.G1
	if cl == 0 {
		goto t
	}
	c = a9
	O = ba
u:
	cn = m.G1
	if cn == 0 {
		goto v
	}
	P = O
	j = au
	h = av
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	ay = i
	Q = P
y:
	cr = m.G1
	bd = 0
	if base.B2i32(cr == bd)|base.B2i32(g == bd) != 0 {
		goto z
	}
	be = Q
A:
	az = ay
	d = be
e:
	cu = m.G1
	if cu != 0 {
		goto B
	}
	R = c + 28
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	aF = R
E:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	af = aF
G:
	d3 = m.G1
	if d3 != 0 {
		goto H
	}
	ag = base.B2i32(d&16 == 0)
I:
	d4 = m.G1
	if d4 == 0 {
		goto J
	}
	ah = af
	t = ag
	u = j
K:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
	aj = ah
M:
	eD = m.G1
	if eD == 0 {
		goto N
	}
	y = h
O:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
	ak = aj
Q:
	eI = m.G1
	if eI == 0 {
		goto R
	}
	v = ak
	bL = t
	al = u
	aP = y
S:
	eJ = m.G1
	if eJ == 0 {
		goto T
	}
	J = bL
U:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
	k = aP
W:
	fm = m.G1
	if fm == 0 {
		goto X
	}
	aW = v
	z = J
	A = al
Y:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
	L = aW
aa:
	fu = m.G1
	if fu == 0 {
		goto ab
	}
	aX = L
	aY = z
	aZ = A
	a0 = k
f:
	fv = m.G1
	if fv == 0 {
		goto ac
	}
	bX = aX
ad:
	bY = bX
	bZ = aY
	b0 = aZ
	b1 = a0
ae:
	fx = m.G1
	if fx != 0 {
		goto af
	}
	b2 = 0
ag:
	a1 = bY
	a2 = bZ
	a3 = b0
	a4 = b1
	as = b2
g:
	fy = m.G1
	if fy == 0 {
		goto ah
	}
	at = a1
	a5 = a2
	a6 = as
	a7 = a3
	a8 = a4
h:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(g == 7) != 0 {
		goto ai
	}
aj:
	fB = m.G1
	if fB == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 24
	b7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = b8
	e = cd
	a9 = b9
	ba = ca
	au = cb
	av = cc
	goto q
a:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = r
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = q
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 24
	m.StepsLeft = b
	return 0
r:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	g = ck
	goto s
t:
	cm = m.G0
	bb = cm - 32
	m.G0 = bb
	c = bb
	O = base.B2i32(i < 2)
	goto u
v:
	if O != 0 {
		at = i
		a5 = e
		a6 = O
		a7 = au
		a8 = av
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	P = 0
	j = cp
	h = base.B2i32(i == 2)
	goto w
x:
	if h != 0 {
		az = i
		d = P
		goto e
	}
	if i != 3 {
		at = i
		a5 = e
		a6 = P
		a7 = j
		a8 = h
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bc = 0
	ax = base.B2i32(aw&1 == bc)
	if ax != bc {
		ay = ax
		Q = aw
		goto y
	}
	az = ax
	d = aw >> 1
	goto e
z:
	m.StepsLeft = b - 1
	cs = Fn5901(m, Q)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		l = ay
		n = e
		o = Q
		p = j
		q = h
		r = 0
		goto a
	}
	be = cs
	goto A
B:
	R = az
	goto C
D:
	S = 0
	cw = m.G1
	if cw == 2 {
		goto al
	}
	C = R
	bf = S
	bg = S
am:
	cE = m.G1
	if cE == 2 {
		goto an
	}
	D = S
ao:
	cL = m.G1
	if cL == 0 {
		goto ap
	}
	s = bf
	bj = S
	E = bg
aq:
	cN = m.G1
	if cN == 0 {
		goto ar
	}
as:
	cP = m.G1
	bk = 0
	if base.B2i32(cP == bk)|base.B2i32(D == bk) != 0 {
		goto at
	}
	aB = s
au:
	cS = m.G1
	if cS == 0 {
		goto av
	}
aw:
	T = aB
ax:
	cT = m.G1
	if cT != 0 {
		goto ay
	}
	F = E + 12
az:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(D == 1) != 0 {
		goto aA
	}
	U = T
aB:
	cX = m.G1
	if cX == 0 {
		goto aC
	}
	V = U
aD:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(D == 2) != 0 {
		goto aE
	}
aF:
	c1 = m.G1
	if c1 == 0 {
		goto aG
	}
	aC = V
aH:
	c2 = m.G1
	if c2 == 0 {
		goto aI
	}
	aD = aC
aJ:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(D == 3) != 0 {
		goto aK
	}
aL:
	c5 = m.G1
	if c5 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bo = 1
	df = m.G1
	if df == bo {
		l = R
		n = e
		o = d
		p = j
		q = h
		r = bo
		goto a
	}
	aF = bn
	goto E
al:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aA)))
	cC = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	C = cB
	bf = cC
	bg = cD
	goto am
b:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = Y
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = W
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = E
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 12
	bn = 0
	goto i
an:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	D = cK
	goto ao
ap:
	cM = m.G0
	bh = cM - 16
	m.G0 = bh
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	s = bi
	bj = base.B2i32(bi == 0)
	E = bh
	goto aq
ar:
	if bj != 0 {
		goto j
	}
	if s&3 != 0 {
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	if cO&31 == 5 {
		T = s
		goto ax
	}
j:
	goto as
at:
	m.StepsLeft = b - 1
	cQ = Fn6094(m, s, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		W = C
		X = s
		Y = 0
		goto b
	}
	aB = cQ
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	goto aw
ay:
	F = C
	goto az
aA:
	m.StepsLeft = b - 1
	cV = Fn7614(m, T, F)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cW = m.G1
	if cW == bl {
		W = F
		X = T
		Y = bl
		goto b
	}
	U = cV
	goto aB
aC:
	if U != 0 {
		aC = U
		goto aH
	}
	bm = *(*int32)(unsafe.Add(a, _consts[8]))
	cY = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if cY != 0 {
		aD = bm
		goto aJ
	}
	V = bm
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3993(m, V, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		W = F
		X = V
		Y = 2
		goto b
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.G0 = E + 16
	bn = aC
	goto i
aK:
	m.StepsLeft = b - 1
	Fn3993(m, aD, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		W = F
		X = aD
		Y = 3
		goto b
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aG = 0
	dh = m.G1
	if dh == 2 {
		goto aN
	}
	f = j
	bp = aG
	bq = aG
aO:
	dp = m.G1
	if dp == 2 {
		goto aP
	}
	G = aG
aQ:
	dw = m.G1
	if dw == 0 {
		goto aR
	}
	Z = bp
	x = bq
aS:
	dy = m.G1
	if dy == 0 {
		goto aT
	}
	H = Z
aU:
	dB = m.G1
	if H != 0 {
		goto aV
	}
	bs = 1
aW:
	if bs != 0 {
		goto aX
	}
	I = H
aY:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(G == 1) != 0 {
		goto aZ
	}
	aJ = f
a0:
	dJ = m.G1
	if dJ == 0 {
		goto a1
	}
	aa = aJ
a2:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(G == 2) != 0 {
		goto a3
	}
	bw = aa
a4:
	dN = m.G1
	if dN == 0 {
		goto a5
	}
	bx = bw
a6:
	ab = bx
	by = I
a7:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(G == 3) != 0 {
		goto a8
	}
	bz = ab
a9:
	dS = m.G1
	if dS == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d2 = m.G1
	if d2 == 1 {
		l = aF
		n = e
		o = d
		p = j
		q = h
		r = 2
		goto a
	}
	af = bA
	goto G
aN:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(aH)))
	dn = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	do = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	f = dm
	bp = do
	bq = dn
	goto aO
c:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = ae
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ac
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = x
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 12
	bA = 0
	goto k
aP:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	G = dv
	goto aQ
aR:
	dx = m.G0
	br = dx - 16
	m.G0 = br
	Z = base.B2i32(f == 0)
	x = br
	goto aS
aT:
	if Z != 0 {
		goto l
	}
	if f&3 != 0 {
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if dz&31 == 5 {
		ab = f
		by = Z
		goto a7
	}
l:
	dA = *(*int32)(unsafe.Add(a, _consts[68]))
	H = dA
	goto aU
aV:
	bs = dB
	goto aW
aX:
	dC = m.G1
	bt = 0
	if base.B2i32(dC == bt)|base.B2i32(G == bt) != 0 {
		goto bb
	}
	aI = H
bc:
	dF = m.G1
	if dF == 0 {
		goto bd
	}
be:
	I = aI
	goto aY
bb:
	m.StepsLeft = b - 1
	dD = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		ac = f
		ad = H
		ae = 0
		goto c
	}
	aI = dD
	goto bc
bd:
	*(*int32)(unsafe.Add(a, _consts[68])) = aI
	goto be
aZ:
	bu = 0
	m.StepsLeft = b - 1
	dH = Fn8763(m, f, I, bu, bu, f)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dI = m.G1
	if dI == bv {
		ac = f
		ad = I
		ae = bv
		goto c
	}
	aJ = dH
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aJ
	aa = x + 12
	goto a2
a3:
	m.StepsLeft = b - 1
	dL = Fn7606(m, aa)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		ac = aa
		ad = I
		ae = 2
		goto c
	}
	bw = dL
	goto a4
a5:
	dO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bx = dO
	goto a6
a8:
	m.StepsLeft = b - 1
	dQ = Fn4283(m, ab)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		ac = ab
		ad = by
		ae = 3
		goto c
	}
	bz = dQ
	goto a9
ba:
	m.G0 = x + 16
	bA = bz
	goto k
H:
	ag = e
	goto I
J:
	if ag != 0 {
		v = af
		bL = ag
		al = j
		aP = h
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	aL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bB = aL + 16
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	if d5&32 != 0 {
		goto bf
	}
	bC = bB
bg:
	ah = aL
	t = bC
	u = c + 12
	goto K
bf:
	d6 = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = d6
	goto bg
L:
	bD = 0
	d8 = m.G1
	if d8 == 2 {
		goto bh
	}
	ai = ah
	bF = bD
bi:
	ef = m.G1
	if ef != 0 {
		goto bj
	}
	aM = 0
bk:
	eg = m.G1
	eh = m.G1
	if eh == 2 {
		goto bl
	}
	bG = bD
bm:
	if base.B2i32(eg == 0)|base.B2i32(bG == 0) != 0 {
		goto bn
	}
	aN = ai
bo:
	eq = m.G1
	if eq == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eC = m.G1
	if eC == 1 {
		l = ah
		n = t
		o = d
		p = u
		q = h
		r = 3
		goto a
	}
	aj = bJ
	goto M
bq:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ai
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aM
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 8
	bJ = 0
	goto m
bh:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 8
	ec = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(bE)))
	ee = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ai = ed
	bF = ee
	goto bi
bj:
	aM = bF
	goto bk
bl:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bG = en
	goto bm
bn:
	m.StepsLeft = b - 1
	eo = Fn3568(m, ai)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto bq
	}
	aN = eo
	goto bo
bp:
	if aN < 0 {
		aO = aM
		goto n
	}
	bH = aN & 16777215
	er = *(*int32)(unsafe.Add(a, _consts[13]))
	if er <= bH {
		aO = 0
		goto n
	}
	es = *(*int32)(unsafe.Add(a, uint32(bH<<4)+uint32(_consts[14])))
	aO = es
n:
	bJ = aO
	goto m
N:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = eE
	goto O
P:
	m.StepsLeft = b - 1
	eG = Fn4199(m, t, d, 2366, u, aj, y)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		l = aj
		n = t
		o = d
		p = u
		q = y
		r = 4
		goto a
	}
	ak = eG
	goto Q
R:
	bK = base.B2i32(ak <= 0)
	if ak <= 0 {
		aX = bK
		aY = t
		aZ = u
		a0 = y
		goto f
	}
	a1 = bK
	a2 = t
	a3 = u
	a4 = y
	as = 6
	goto g
T:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	J = eK
	goto U
V:
	aQ = 0
	eM = m.G1
	if eM == 2 {
		goto br
	}
	K = J
	an = v
	aR = aQ
	ao = aQ
bs:
	eV = m.G1
	if eV == 2 {
		goto bt
	}
	ap = aQ
bu:
	e2 = m.G1
	bM = 0
	if base.B2i32(e2 == bM)|base.B2i32(ap == bM) != 0 {
		goto bv
	}
	aq = aR
bw:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(ap == 1) != 0 {
		goto bx
	}
	aS = ao
by:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(ap == 2) != 0 {
		goto bz
	}
	bO = K
bA:
	fb = m.G1
	if fb == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fl = m.G1
	if fl == 1 {
		l = v
		n = J
		o = d
		p = al
		q = aP
		r = 5
		goto a
	}
	k = bP
	goto W
br:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 16
	eQ = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(am)))
	eS = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(am)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(am)+4))
	K = eR
	an = eU
	aR = eS
	ao = eT
	goto bs
d:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = aV
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = K
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aU
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 16
	bP = 0
	goto o
bt:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	ap = e1
	goto bu
bv:
	m.StepsLeft = b - 1
	e3 = Fn3568(m, K)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		aT = aR
		aU = ao
		aV = 0
		goto d
	}
	aq = e3
	goto bw
bx:
	m.StepsLeft = b - 1
	e6 = Fn3568(m, an)
	a = m.M
	b = m.StepsLeft
	bN = 1
	e7 = m.G1
	if e7 == bN {
		aT = aq
		aU = ao
		aV = bN
		goto d
	}
	aS = e6
	goto by
bz:
	m.StepsLeft = b - 1
	e9 = Fn3601(m, K, an, aq, aS)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		aT = aq
		aU = aS
		aV = 2
		goto d
	}
	bO = e9
	goto bA
bB:
	bP = bO
	goto o
X:
	if k == 0 {
		bY = v
		bZ = J
		b0 = al
		b1 = k
		goto ae
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bR = bQ + 16
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+1)))
	if fn&32 != 0 {
		goto bC
	}
	bS = bR
bD:
	bT = v + 16
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	fp = base.B2i32(bU&32 == 0)
	if bU&32 == 0 {
		goto bE
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = fq
bF:
	aW = fp
	z = bS
	A = bV
	goto Y
bC:
	fo = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = fo
	goto bD
bE:
	bV = bT
	goto bF
Z:
	m.StepsLeft = b - 1
	fs = Fn4241(m, z, k, A, d)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		l = aW
		n = z
		o = d
		p = A
		q = k
		r = 6
		goto a
	}
	L = fs
	goto aa
ab:
	if L != 0 {
		aX = L
		aY = z
		aZ = A
		a0 = k
		goto f
	}
	a1 = L
	a2 = z
	a3 = A
	a4 = k
	as = 6
	goto g
ac:
	bW = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bW
	fw = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = fw
	goto ad
af:
	b2 = d
	goto ag
ah:
	m.G0 = c + 32
	m.StepsLeft = b
	return as
ai:
	m.StepsLeft = b - 1
	Fn8601(m, at, 2, 3)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		l = at
		n = a5
		o = a6
		p = a7
		q = a8
		r = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4238(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c6, c7, c8, c9, da, F, db, dc, dd, de, df, c, s, bM, bN int32
	var bO, dg, dh, di, dj, dk, dl, dm, d, dn, do, bP, dp, bQ, aN, bR int32
	var dq, dr, ds, p, X, e, dt, du, bS, aO, bT, dv, dw, Y, dx, bU int32
	var Z, dy, dz, dA, dB, dC, aa, dD, dE, dF, dG, l, t, G, bV, dH int32
	var dI, dJ, dK, dL, dM, dN, aP, dO, u, dP, dQ, bW, bX, bY, ab, ac int32
	var dR, aQ, bZ, dS, b0, dT, dU, dV, b1, dW, b2, ad, ae, dX, dY, aR int32
	var dZ, b3, d0, d1, b4, b5, b6, b7, d2, d3, d4, d5, d6, d7, af, d8 int32
	var d9, ea, b8, eb, ag, ec, b9, ah, H, ed, ca, ai, aj, ak, ee, al int32
	var ef, eg, eh, ei, ej, I, ek, el, em, en, eo, J, v, cb, cc, aS int32
	var ep, eq, er, es, et, eu, ev, am, ew, ex, cd, ey, ez, aT, n, eA int32
	var an, eB, ce, eC, eD, ao, eE, eF, ap, eG, eH, cf, eI, aU, eJ, eK int32
	var eL, aV, aW, aX, eM, cg, eN, eO, eP, aY, aZ, a0, a1, a2, eQ, eR int32
	var eS, eT, eU, eV, K, eW, eX, eY, ch, eZ, e0, a3, aq, a4, e1, ci int32
	var cj, w, ck, a5, e2, cl, cm, cn, e3, e4, ar, e5, co, x, e6, e7 int32
	var e8, as, e9, y, fa, fb, fc, fd, fe, z, ff, fg, fh, fi, fj, fk int32
	var q, cp, cq, cr, at, a6, fl, fm, fn, fo, fp, fq, fr, L, fs, ft int32
	var a7, fu, cs, au, av, a8, fv, ct, fw, fx, k, fy, cu, a9, fz, fA int32
	var cv, fB, N, fC, fD, fE, cw, cx, aw, cy, cz, fF, fG, fH, cA, ba int32
	var fI, fJ, fK, fL, fM, ax, ay, az, aA, fN, fO, fP, fQ, fR, fS, A int32
	var fT, fU, fV, cB, fW, B, cC, fX, aB, fY, fZ, f0, aC, f1, cD, O int32
	var P, f2, bb, f3, f4, f5, f6, f7, C, f8, f9, ga, gb, gc, gd, bc int32
	var bd, be, aD, cE, cF, ge, gf, gg, gh, gi, gj, gk, cG, gl, gm, bf int32
	var cH, bg, bh, gn, cI, gp, gq, cJ, gr, gs, gt, gu, gv, gw, gx, D int32
	var gy, gz, gA, cK, gB, bi, gC, bj, bk, bl, bm, gD, Q, gE, gF, gG int32
	var gH, gI, R, gJ, gK, gL, gM, gN, S, E, cL, cM, bn, gO, gP, gQ int32
	var gR, gS, gT, gU, aE, gV, gW, cN, gX, gY, bo, o, gZ, aF, g0, cO int32
	var g1, g2, aG, g3, g4, aH, g5, g6, cP, g7, bp, g8, g9, ha, bq, br int32
	var bs, hb, cQ, hc, hd, he, bt, bu, bv, bw, bx, hf, hg, hh, hi, hj int32
	var hk, T, hl, hm, hn, ho, r, by, bz, U, hp, cR, hq, hr, cS, aI int32
	var aJ, hs, ht, hu, aK, hv, cT, cU, cV, cW, bA, cX, hw, cY, bB, bC int32
	var bD, hx, hy, aL, hz, hA, hB, bE, cZ, c0, c1, hC, hD, bF, hE, hF int32
	var hG, hH, hI, hJ, bG, hK, hL, hM, aM, bH, bI, hN, hO, hP, hQ, hR int32
	var hS, hT, bJ, hU, c2, hV, hW, bK, hX, c3, hY, hZ, c4, c5, h0, h1 int32
	var h2, h3, h4, h5, bL, h6, h7, h8, h9, ia, f, g, h, i, j, ib int32
	var ic, id, ie, ig, ih, V, ii, ij, ik int32
	_, _ = eN, hc
	W = 0
	c6 = m.G1
	if c6 == 2 {
		goto q
	}
	c = l0
	s = l1
	bM = W
	bN = W
	bO = W
r:
	dg = m.G1
	if dg == 2 {
		goto s
	}
	d = W
t:
	dn = m.G1
	if dn == 0 {
		goto u
	}
	p = bM
	X = bN
	e = bO
v:
	dt = m.G1
	if dt == 0 {
		goto w
	}
	Y = X
x:
	dx = m.G1
	bU = 0
	if base.B2i32(dx == bU)|base.B2i32(d == bU) != 0 {
		goto y
	}
	ag = Y
z:
	ec = m.G1
	if ec == 0 {
		goto A
	}
	ai = s
	aj = p
	ak = ag
B:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
D:
	e0 = m.G1
	if e0 == 0 {
		r = c
		by = ai
		bz = aj
		U = ak
		goto f
	}
	a3 = ai
	aq = aj
	a4 = ak
E:
	e1 = m.G1
	if e1 == 0 {
		goto F
	}
	cj = aq
G:
	w = a3
	ck = cj
	a5 = a4
H:
	e2 = m.G1
	if e2 == 0 {
		goto I
	}
	x = ck
J:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(d == 2) != 0 {
		goto K
	}
	as = a5
L:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
	B = as
N:
	if x != 2 {
		goto O
	}
	cC = 0
P:
	fX = m.G1
	if fX != 0 {
		goto Q
	}
	aB = cC
R:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	aC = aB
T:
	f1 = m.G1
	if f1 == 0 {
		goto U
	}
	O = c
	P = w
V:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 5) != 0 {
		goto W
	}
	bi = aC
X:
	gC = m.G1
	if gC == 0 {
		cV = O
		cW = P
		bA = bi
		cX = B
		goto Y
	}
	bj = O
	bk = P
	bl = bi
	bm = B
Z:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
ab:
	r = bj
	by = bk
	bz = bl
	U = bm
f:
	hp = m.G1
	if hp == 0 {
		goto ac
	}
	aI = by
	aJ = bz
ad:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
	aK = aI
af:
	hv = m.G1
	if hv == 0 {
		goto ag
	}
	cU = aK
ah:
	cV = r
	cW = cU
	bA = aJ
	cX = U
Y:
	hw = m.G1
	if hw == 0 {
		goto ai
	}
	cY = cV
	bB = cW
	bC = bA
	bD = cX
aj:
	hx = m.G1
	if hx == 0 {
		goto ak
	}
	aL = cY
al:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(d == 8) != 0 {
		goto am
	}
an:
	hB = m.G1
	if hB == 0 {
		goto ao
	}
	bE = aL
	cZ = bB
	c0 = bC
	c1 = bD
ap:
	hC = m.G1
	if hC == 0 {
		goto aq
	}
	bF = cZ
ar:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(d == 9) != 0 {
		goto as
	}
at:
	ia = m.G1
	if ia == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 20
	da = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	dc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	de = *(*int32)(unsafe.Add(a, uint32(F)+16))
	df = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = db
	s = df
	bM = dc
	bN = dd
	bO = de
	goto r
a:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = j
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(V))) = f
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = e
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 20
	m.StepsLeft = b
	return 0
s:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	d = dm
	goto t
u:
	do = m.G0
	bP = do - 32
	m.G0 = bP
	dp = m.G0
	bQ = 16
	aN = dp - bQ
	m.G0 = aN
	bR = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bR
	dq = *(*int32)(unsafe.Add(a, uint32(bR+8)))
	m.StepsLeft = b - 1
	dr = Fn8588(m, dq)
	a = m.M
	b = m.StepsLeft
	m.G0 = aN + bQ
	ds = *(*int32)(unsafe.Add(a, _consts[69]))
	p = base.B2i32(dr != 0)
	X = base.B2i32(ds <= 0)
	e = bP
	goto v
w:
	if X != 0 {
		a3 = s
		aq = p
		a4 = X
		goto E
	}
	du = m.G0
	bS = 16
	aO = du - bS
	m.G0 = aO
	bT = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bT
	dv = *(*int32)(unsafe.Add(a, uint32(bT+28)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+8)))
	m.G0 = aO + bS
	Y = dw
	goto x
y:
	Z = 0
	dy = m.G1
	if dy == 2 {
		goto av
	}
	l = Y
	t = 18089328
	G = Z
	bV = Z
aw:
	dH = m.G1
	if dH == 2 {
		goto ax
	}
	aP = Z
ay:
	dO = m.G1
	if dO != 0 {
		goto az
	}
	u = base.B2i32(l == 0)
aA:
	dP = m.G1
	if dP == 0 {
		goto aB
	}
	bY = Z
	ab = G
	ac = u
aC:
	dR = m.G1
	if dR == 0 {
		goto aD
	}
aE:
	dS = m.G1
	b0 = 0
	if base.B2i32(dS == b0)|base.B2i32(aP == b0) != 0 {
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
	ad = ab
	ae = ac
c:
	dX = m.G1
	if dX == 0 {
		goto aK
	}
	aR = t
aL:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aP == 1) != 0 {
		goto aM
	}
aN:
	d1 = m.G1
	if d1 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eb = m.G1
	if eb == 1 {
		f = c
		g = s
		h = p
		i = Y
		j = 0
		goto a
	}
	ag = b8
	goto z
av:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(aa)))
	dE = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	l = dD
	t = dE
	G = dG
	bV = dF
	goto aw
h:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = b7
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(af))) = l
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = b5
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 16
	b8 = 0
	goto g
ax:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aP = dN
	goto ay
az:
	u = bV
	goto aA
aB:
	if u != 0 {
		ad = G
		ae = u
		goto c
	}
	if l&3 != 0 {
		ad = G
		ae = u
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if dQ&31 != 12 {
		ad = G
		ae = u
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l+16)))
	bX = bW & -2
	bY = bX
	ab = bW
	ac = bX
	goto aC
aD:
	aQ = bY
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == aQ {
		goto aI
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ+52)))
	if bZ != 0 {
		aQ = bZ
		goto aP
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4019(m, ac, t)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		b4 = t
		b5 = ab
		b6 = ac
		b7 = 0
		goto h
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	b1 = l + 20
	if ab&1 != 0 {
		goto aQ
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = dW
aR:
	b8 = b2
	goto g
aQ:
	b2 = b1
	goto aR
aK:
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	aR = dY
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4020(m, l, aR)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	d0 = m.G1
	if d0 == b3 {
		b4 = aR
		b5 = ad
		b6 = ae
		b7 = b3
		goto h
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	b9 = *(*int32)(unsafe.Add(a, _consts[70]))
	ah = base.B2i32(b9 != ag)
	if b9 != ag {
		cY = c
		bB = s
		bC = p
		bD = ah
		goto aj
	}
	if p != 0 {
		w = s
		ck = p
		a5 = ah
		goto H
	}
	H = *(*int32)(unsafe.Add(a, _consts[71]))
	ed = base.B2i32(H == 2)
	if H == 2 {
		bj = c
		bk = ed
		bl = H
		bm = ah
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	ca = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ca
	ai = ca
	aj = H
	ak = ah
	goto B
C:
	al = 0
	ef = m.G1
	if ef == 2 {
		goto aS
	}
	J = 16874390
	v = e
	cb = al
	cc = al
	aS = al
aT:
	ep = m.G1
	if ep == 2 {
		goto aU
	}
	am = al
aV:
	ew = m.G1
	if ew == 0 {
		goto aW
	}
	aT = cb
	n = cc
aX:
	eA = m.G1
	if eA == 0 {
		goto aY
	}
	an = aT
aZ:
	eB = m.G1
	ce = 0
	if base.B2i32(eB == ce)|base.B2i32(am == ce) != 0 {
		goto a0
	}
	ao = an
a1:
	eE = m.G1
	if eE == 0 {
		goto a2
	}
	ap = aS
a3:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(am == 1) != 0 {
		goto a4
	}
	aU = v
a5:
	eJ = m.G1
	if eJ == 0 {
		goto a6
	}
	aV = J
	aW = aU
	aX = ao
a7:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(am == 2) != 0 {
		goto a8
	}
i:
	eP = m.G1
	if eP == 0 {
		goto a9
	}
j:
	ch = 1
	eZ = m.G1
	if eZ == ch {
		f = c
		g = ai
		h = aj
		i = ak
		j = ch
		goto a
	}
	goto D
aS:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 20
	ej = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(I)))
	el = *(*int32)(unsafe.Add(a, uint32(I)+8))
	em = *(*int32)(unsafe.Add(a, uint32(I)+12))
	en = *(*int32)(unsafe.Add(a, uint32(I)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = ek
	v = eo
	cb = el
	cc = em
	aS = en
	goto aT
d:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = a2
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aY
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = a1
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 20
	goto j
aU:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	am = ev
	goto aV
aW:
	ex = m.G0
	cd = ex - 16
	m.G0 = cd
	m.StepsLeft = b - 1
	ey = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	aT = base.B2i32(ez == 2)
	n = cd
	goto aX
aY:
	if aT != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	an = n + 8
	goto aZ
a0:
	m.StepsLeft = b - 1
	eC = Fn8830(m, an)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		aY = J
		aZ = v
		a0 = an
		a1 = aS
		a2 = 0
		goto d
	}
	ao = eC
	goto a1
a2:
	eF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ap = eF
	goto a3
a4:
	m.StepsLeft = b - 1
	eH = Fn4000(m, 0, ao, ap, J, v)
	a = m.M
	b = m.StepsLeft
	cf = 1
	eI = m.G1
	if eI == cf {
		aY = J
		aZ = v
		a0 = ao
		a1 = ap
		a2 = cf
		goto d
	}
	aU = eH
	goto a5
a6:
	eK = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aU
	eL = *(*int32)(unsafe.Add(a, _consts[47]))
	aV = eK
	aW = eL
	aX = n + 12
	goto a7
a8:
	cg = 1
	m.StepsLeft = b - 1
	eN = Fn8712(m, aV, aW, cg, aX)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == cg {
		aY = aV
		aZ = aW
		a0 = aX
		a1 = ap
		a2 = 2
		goto d
	}
	goto i
a9:
	m.G0 = n + 16
	goto j
F:
	ci = base.B2i32(aq == 0)
	if aq == 0 {
		r = c
		by = a3
		bz = ci
		U = a4
		goto f
	}
	cj = ci
	goto G
I:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[73]))
	if cm < cl {
		ar = cl
		goto k
	}
	cn = cm & 16777215
	e3 = *(*int32)(unsafe.Add(a, _consts[13]))
	if e3 <= cn {
		ar = 0
		goto k
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(cn<<4)+uint32(_consts[14])))
	ar = e4
k:
	if ar == 0 {
		goto ba
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ar+68)))
	co = e5 & 16777215
bb:
	x = co
	goto J
ba:
	co = 0
	goto bb
K:
	m.StepsLeft = b - 1
	e7 = Fn4194(m)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		f = c
		g = w
		h = x
		i = a5
		j = 2
		goto a
	}
	as = e7
	goto L
M:
	y = 0
	fa = m.G1
	if fa == 2 {
		goto bc
	}
	q = as
	cp = y
	cq = y
	cr = y
	at = y
	a6 = y
bd:
	fl = m.G1
	if fl == 2 {
		goto be
	}
	L = y
bf:
	fs = m.G1
	if fs == 0 {
		goto bg
	}
	au = cp
	av = cq
	a8 = cr
bh:
	fv = m.G1
	ct = 0
	if base.B2i32(fv == ct)|base.B2i32(L == ct) != 0 {
		goto bi
	}
	k = au
bj:
	fy = m.G1
	if fy == 0 {
		goto bk
	}
	a9 = av
bl:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(L == 1) != 0 {
		goto bm
	}
	N = at
bn:
	fC = m.G1
	fD = m.G1
	if fD != 0 {
		goto bo
	}
	fE = *(*int32)(unsafe.Add(a, uint32(q)))
	cw = 127
	cx = int32(uint32(fE)>>22) & cw
	aw = cx
	cy = base.B2i32(cx != cw)
bp:
	if cy != 0 {
		goto bq
	}
	cz = 1
br:
	if cz != 0 {
		goto bs
	}
	ba = aw
bt:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(L == 3) != 0 {
		goto bu
	}
bv:
	fK = m.G1
	if fK == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fW = m.G1
	if fW == 1 {
		f = c
		g = w
		h = x
		i = as
		j = 3
		goto a
	}
	B = cB
	goto N
bc:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 24
	fe = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(z)))
	fg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(z)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(z)+4))
	q = ff
	cp = fk
	cq = fg
	cr = fh
	at = fi
	a6 = fj
	goto bd
b:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = aA
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = a6
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 24
	cB = 0
	goto l
be:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	L = fr
	goto bf
bg:
	ft = m.G0
	a7 = ft - 16
	m.G0 = a7
	m.StepsLeft = b - 1
	fu = Fn6057(m, q)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cs
	au = fu
	av = cs
	a8 = a7
	goto bh
bi:
	m.StepsLeft = b - 1
	fw = Fn4462(m, av, au, 8197, 24)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		ax = au
		ay = av
		az = at
		aA = 0
		goto b
	}
	k = fw
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = 0
	cu = k + 12
	*(*int64)(unsafe.Add(a, uint32(cu))) = 0
	a9 = cu
	goto bl
bm:
	m.StepsLeft = b - 1
	fA = Fn7530(m, k, q)
	a = m.M
	b = m.StepsLeft
	cv = 1
	fB = m.G1
	if fB == cv {
		ax = k
		ay = a9
		az = at
		aA = cv
		goto b
	}
	N = fA
	goto bn
bo:
	aw = a9
	cy = a6
	goto bp
bq:
	cz = fC
	goto br
bs:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(L == 2) != 0 {
		goto bx
	}
	cA = aw
by:
	ba = cA
	goto bt
bx:
	m.StepsLeft = b - 1
	fG = Fn3568(m, q)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		ax = k
		ay = aw
		az = N
		aA = 2
		goto b
	}
	cA = fG
	goto by
bu:
	m.StepsLeft = b - 1
	Fn3595(m, N, ba)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		ax = k
		ay = ba
		az = N
		aA = 3
		goto b
	}
	goto bv
bw:
	fL = *(*int32)(unsafe.Add(a, uint32(q)))
	fM = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = fL&3145728 | fM&-3145729
	m.G0 = a8 + 16
	cB = N
	goto l
O:
	cC = x
	goto P
Q:
	aB = x
	goto R
S:
	m.StepsLeft = b - 1
	fZ = Fn3597(m, B, aB)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		f = c
		g = w
		h = aB
		i = B
		j = 4
		goto a
	}
	aC = fZ
	goto T
U:
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aC
	cD = e + 16
	O = cD
	P = cD
	goto V
W:
	bb = 0
	f3 = m.G1
	if f3 == 2 {
		goto bz
	}
	bc = 2369
	bd = O
	be = 2370
	aD = P
	cE = bb
	cF = bb
bA:
	ge = m.G1
	if ge == 2 {
		goto bB
	}
	cG = bb
bC:
	gl = m.G1
	if gl == 0 {
		goto bD
	}
	bg = cE
	bh = cF
bE:
	gn = m.G1
	cI = 0
	if base.B2i32(gn == cI)|base.B2i32(cG == cI) != 0 {
		goto bF
	}
	cJ = aD
bG:
	gr = m.G1
	if gr == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gB = m.G1
	if gB == 1 {
		f = O
		g = P
		h = aC
		i = B
		j = 5
		goto a
	}
	bi = cK
	goto X
bz:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 24
	f7 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(C)))
	f9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(C)+20))
	bc = f8
	bd = f9
	be = ga
	aD = gb
	cE = gd
	cF = gc
	goto bA
bI:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = 0
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bg
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 24
	cK = 0
	goto m
bB:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cG = gk
	goto bC
bD:
	gm = m.G0
	bf = gm - 16
	m.G0 = bf
	cH = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = cH
	bg = cH
	bh = bf
	goto bE
bF:
	m.StepsLeft = b - 1
	gp = Fn4149(m, bg, bc, bd, be, aD)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		goto bI
	}
	cJ = gp
	goto bG
bH:
	m.G0 = bh + 16
	cK = cJ
	goto m
aa:
	Q = 0
	gE = m.G1
	if gE == 2 {
		goto bJ
	}
	S = 16853579
	E = Q
	cL = Q
	cM = Q
	bn = Q
bK:
	gO = m.G1
	if gO == 2 {
		goto bL
	}
	aE = Q
bM:
	gV = m.G1
	if gV == 0 {
		goto bN
	}
	bo = cL
	o = cM
bO:
	gZ = m.G1
	if gZ == 0 {
		goto bP
	}
	aF = bo
bQ:
	g0 = m.G1
	cO = 0
	if base.B2i32(g0 == cO)|base.B2i32(aE == cO) != 0 {
		goto bR
	}
	aG = aF
bS:
	g3 = m.G1
	if g3 == 0 {
		goto bT
	}
	aH = bn
bU:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(aE == 1) != 0 {
		goto bV
	}
	bp = E
bW:
	g8 = m.G1
	if g8 == 0 {
		goto bX
	}
	bq = S
	br = bp
	bs = aG
bY:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(aE == 2) != 0 {
		goto bZ
	}
n:
	he = m.G1
	if he == 0 {
		goto b0
	}
o:
	ho = m.G1
	if ho == 1 {
		f = bj
		g = bk
		h = bl
		i = bm
		j = 6
		goto a
	}
	goto ab
bJ:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 20
	gI = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(R)))
	gK = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(R)+16))
	gN = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = gJ
	E = gN
	cL = gK
	cM = gL
	bn = gM
	goto bK
e:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = bx
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bw
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 20
	goto o
bL:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	aE = gU
	goto bM
bN:
	gW = m.G0
	cN = gW - 16
	m.G0 = cN
	m.StepsLeft = b - 1
	gX = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	bo = base.B2i32(gY == 2)
	o = cN
	goto bO
bP:
	if bo != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	aF = o + 8
	goto bQ
bR:
	m.StepsLeft = b - 1
	g1 = Fn8830(m, aF)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		bt = S
		bu = E
		bv = aF
		bw = bn
		bx = 0
		goto e
	}
	aG = g1
	goto bS
bT:
	g4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aH = g4
	goto bU
bV:
	m.StepsLeft = b - 1
	g6 = Fn4000(m, 0, aG, aH, S, E)
	a = m.M
	b = m.StepsLeft
	cP = 1
	g7 = m.G1
	if g7 == cP {
		bt = S
		bu = E
		bv = aG
		bw = aH
		bx = cP
		goto e
	}
	bp = g6
	goto bW
bX:
	g9 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bp
	ha = *(*int32)(unsafe.Add(a, _consts[47]))
	bq = g9
	br = ha
	bs = o + 12
	goto bY
bZ:
	cQ = 1
	m.StepsLeft = b - 1
	hc = Fn8712(m, bq, br, cQ, bs)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == cQ {
		bt = bq
		bu = br
		bv = bs
		bw = aH
		bx = 2
		goto e
	}
	goto n
b0:
	m.G0 = o + 16
	goto o
ac:
	cR = r + 16
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if hq&32 != 0 {
		goto b1
	}
	cS = cR
b2:
	aI = cS
	aJ = 1
	goto ad
b1:
	hr = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = hr
	goto b2
ae:
	m.StepsLeft = b - 1
	ht = Fn8092(m, 2371, aI, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		f = r
		g = aI
		h = aJ
		i = U
		j = 7
		goto a
	}
	aK = ht
	goto af
ag:
	cT = base.B2i32(aK < 0)
	if aK < 0 {
		bE = r
		cZ = cT
		c0 = aJ
		c1 = U
		goto ap
	}
	cU = cT
	goto ah
ai:
	m.G0 = e + 32
	m.StepsLeft = b
	return bA
ak:
	hy = *(*int32)(unsafe.Add(a, _consts[74]))
	aL = hy
	goto al
am:
	m.StepsLeft = b - 1
	Fn3993(m, aL, 16853579, 0)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		f = aL
		g = bB
		h = bC
		i = bD
		j = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	hD = *(*int32)(unsafe.Add(a, _consts[75]))
	bF = hD
	goto ar
as:
	hF = m.G1
	if hF == 2 {
		goto b3
	}
	aM = 16856605
	bH = bF
	bI = bE
b4:
	hN = m.G1
	if hN == 2 {
		goto b5
	}
	bJ = 0
b6:
	hU = m.G1
	c2 = 0
	if base.B2i32(hU == c2)|base.B2i32(bJ == c2) != 0 {
		goto b7
	}
	bK = aM
b8:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(bJ == 1) != 0 {
		goto b9
	}
ca:
	hZ = m.G1
	if hZ == 0 {
		goto cb
	}
cc:
	h9 = m.G1
	if h9 == 1 {
		f = bE
		g = bF
		h = c0
		i = c1
		j = 9
		goto a
	}
	goto at
b3:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 12
	hJ = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(bG)))
	hL = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	aM = hK
	bH = hL
	bI = hM
	goto b4
p:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = c5
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = c4
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bI
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 12
	goto cc
b5:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	bJ = hT
	goto b6
b7:
	m.StepsLeft = b - 1
	hV = Fn4099(m, aM, bH, bI)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		c4 = aM
		c5 = 0
		goto p
	}
	bK = hV
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn4122(m, bK)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	hY = m.G1
	if hY == c3 {
		c4 = bK
		c5 = c3
		goto p
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, aL, aM, aN, aO, aP, f, aQ, aR, aS, aT, aU, aV, b, y, n int32
	var z, T, U, aW, aX, aY, aZ, a0, a1, a2, A, a3, a4, V, W, a5 int32
	var o, e, a6, X, B, a7, Y, p, a8, a9, ba, bb, bc, q, bd, be int32
	var bf, bg, h, Z, aa, ab, bh, bi, bj, bk, bl, bm, bn, ac, bo, bp int32
	var i, C, bq, br, ad, bs, c, D, E, bt, r, F, bu, ae, bv, bw int32
	var G, H, bx, af, ag, by, bz, bA, bB, bC, bD, bE, bF, bG, s, bH int32
	var bI, bJ, bK, bL, ah, I, j, bM, bN, J, bO, ai, bP, K, bQ, aj int32
	var bR, bS, L, ak, al, am, bT, bU, an, bV, bW, t, bX, u, bY, bZ int32
	var N, b0, ao, b1, b2, v, b3, b4, O, b5, ap, b6, aq, ar, b7, b8 int32
	var b9, w, ca, cb, P, cc, as, cd, ce, x, cf, cg, Q, ch, at, ci int32
	var au, av, aw, cj, ck, cl, cm, cn, co, g, cp, cq, cr int32
	var cs, R, ax, ct, cu, k, ay, cv, az, aA, cw, aB, aC, aD, aE, aF int64
	var cx, aG, aH, aI, aJ, aK, S, cy, cz, cA, cB, cC int64
	l = 0
	aL = m.G1
	if aL == 2 {
		goto g
	}
	b = l0
	y = l1
	n = l2
	z = l
	T = l
	U = l
	R = 0
h:
	aW = m.G1
	if aW == 2 {
		goto i
	}
	A = l
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	o = T
	e = U
l:
	a6 = m.G1
	if o != 0 {
		goto m
	}
	X = 1
n:
	B = 0
	a7 = m.G1
	if base.B2i32(a7 == B)|base.B2i32(A == B) != 0 {
		goto o
	}
	Y = B
p:
	if Y != 0 {
		goto q
	}
r:
	bL = m.G1
	if bL == 0 {
		goto s
	}
	I = z
	j = o
t:
	bM = m.G1
	if bM == 0 {
		goto u
	}
	J = I
v:
	bO = m.G1
	if bO == 0 {
		goto w
	}
	K = J
x:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(A == 1) != 0 {
		goto y
	}
	k = R
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
c:
	bT = m.G1
	if bT == 0 {
		goto B
	}
d:
	bU = m.G1
	if bU == 0 {
		goto C
	}
D:
	m.StepsLeft = d
	return
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 32
	aP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cs = *(*int64)(unsafe.Add(a, uint32(f)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = aQ
	y = aV
	n = aR
	z = aT
	T = aS
	U = aU
	R = cs
	goto h
e:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aw
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = R
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 32
	m.StepsLeft = d
	return
i:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	A = a2
	goto j
k:
	a4 = m.G0
	V = 16
	W = a4 - V
	m.G0 = W
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	o = base.B2i32(a5&V == 0)
	e = W
	goto l
m:
	X = a6
	goto n
o:
	Y = X
	goto p
q:
	p = 0
	a8 = m.G1
	if a8 == 2 {
		goto E
	}
	h = 268435456
	Z = p
	aa = p
	ab = p
F:
	bh = m.G1
	if bh == 2 {
		goto G
	}
	ac = p
H:
	bo = m.G1
	if bo == 0 {
		goto I
	}
	c = Z
	D = aa
	E = ab
J:
	bt = m.G1
	if bt == 0 {
		goto K
	}
	G = h
	H = E
L:
	bx = m.G1
	af = 0
	if base.B2i32(bx == af)|base.B2i32(ac == af) != 0 {
		goto M
	}
b:
	bz = m.G1
	if bz == 0 {
		goto N
	}
f:
	bK = m.G1
	if bK == 1 {
		au = z
		av = o
		aw = 0
		goto e
	}
	goto r
E:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	be = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = bd
	Z = be
	aa = bg
	ab = bf
	goto F
O:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ag
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = D
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	goto f
G:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ac = bn
	goto H
I:
	bp = m.G0
	i = bp - 48
	m.G0 = i
	C = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	bq = *(*int32)(unsafe.Add(a, _consts[10]))
	if bq == C {
		goto P
	}
	ad = C
Q:
	bs = *(*int32)(unsafe.Add(a, _consts[77]))
	c = i
	D = ad
	E = base.B2i32(bs&h == 0)
	goto J
P:
	m.StepsLeft = d - 1
	Fn9087(m, i+4)
	a = m.M
	d = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ad = br
	goto Q
K:
	if E != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	F = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if F == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r+28)))
	ae = *(*int32)(unsafe.Add(a, uint32(bu+16)))
	bv = *(*int32)(unsafe.Add(a, uint32(ae+524)))
	if bv&h == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F+12)))
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	G = c + 4
	H = ae + 520
	goto L
M:
	ag = 0
	m.StepsLeft = d - 1
	Fn9101(m, G, H, ag)
	a = m.M
	d = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto O
	}
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	bA = *(*int32)(unsafe.Add(a, _consts[10]))
	if bA == 0 {
		goto R
	}
S:
	m.G0 = c + 48
	goto f
R:
	m.StepsLeft = d - 1
	Fn9088(m, c+4)
	a = m.M
	d = m.StepsLeft
	goto S
s:
	ah = b + 672
	ct = *(*int64)(unsafe.Add(a, uint32(ah)))
	I = base.B2i32(ct == 0)
	j = ah
	goto t
u:
	if I != 0 {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b+560)))
	J = base.B2i32(bN == 0)
	goto v
w:
	if J != 0 {
		goto c
	}
	ai = b + 572
	bP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bP == 0 {
		goto c
	}
	K = ai
	goto x
y:
	m.StepsLeft = d - 1
	cu = Fn8053(m)
	a = m.M
	d = m.StepsLeft
	aj = 1
	bR = m.G1
	if bR == aj {
		au = K
		av = j
		aw = aj
		goto e
	}
	k = cu
	goto z
A:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	ak = L + 48
	ay = *(*int64)(unsafe.Add(a, uint32(ak)))
	cv = *(*int64)(unsafe.Add(a, uint32(b+688)))
	az = ay + cv
	if uint64(az) < uint64(ay) {
		goto T
	}
	aA = az
U:
	*(*int64)(unsafe.Add(a, uint32(ak))) = aA
	cw = *(*int64)(unsafe.Add(a, uint32(b+672)))
	aB = k - cw
	al = L + 40
	aC = *(*int64)(unsafe.Add(a, uint32(al)))
	if uint64(k) < uint64(aB) {
		goto V
	}
	aD = aB
W:
	aE = aC + aD
	if uint64(aE) < uint64(aC) {
		goto X
	}
	aF = aE
Y:
	*(*int64)(unsafe.Add(a, uint32(al))) = aF
	cx = *(*int64)(unsafe.Add(a, uint32(b+680)))
	aG = k - cx
	am = L + 56
	aH = *(*int64)(unsafe.Add(a, uint32(am)))
	if uint64(k) < uint64(aG) {
		goto Z
	}
	aI = aG
aa:
	aJ = aH + aI
	if uint64(aJ) < uint64(aH) {
		goto ab
	}
	aK = aJ
ac:
	*(*int64)(unsafe.Add(a, uint32(am))) = aK
	goto c
T:
	aA = -1
	goto U
V:
	aD = 0
	goto W
X:
	aF = -1
	goto Y
Z:
	aI = 0
	goto aa
ab:
	aK = -1
	goto ac
B:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(j))) = S
	goto d
C:
	an = b + 16
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	bW = bV & 65471
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(bW)
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(b+616))))
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(b+620))))
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(b+628))))
	cB = *(*int64)(unsafe.Add(a, uint32(b+720)))
	cC = *(*int64)(unsafe.Add(a, uint32(b+744)))
	*(*int64)(unsafe.Add(a, uint32(b+1392))) = cC
	*(*int64)(unsafe.Add(a, uint32(b+1384))) = cB
	*(*int64)(unsafe.Add(a, uint32(b+1376))) = cA
	*(*int64)(unsafe.Add(a, uint32(b+1368))) = cz
	*(*int64)(unsafe.Add(a, uint32(b+1360))) = cy
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	switch y - 3 {
	case 0:
		goto ad
	case 1, 2:
		goto ae
	default:
	}
	if t == 0 {
		goto a
	}
	aq = b + 16
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if ar&512 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	ce = *(*int32)(unsafe.Add(a, _consts[10]))
	if ce != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	cf = *(*int32)(unsafe.Add(a, uint32(x+184)))
	cg = *(*int32)(unsafe.Add(a, uint32(x+44)))
	if cf == cg {
	}
	Q = x + 48
	ch = *(*int32)(unsafe.Add(a, uint32(Q)))
	at = ch - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = at
	*(*int32)(unsafe.Add(a, uint32(e+12))) = at
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ci == 0 {
		goto ag
	}
a:
	m.G0 = e + 16
	goto D
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	b2 = *(*int32)(unsafe.Add(a, _consts[10]))
	if b2 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	b3 = *(*int32)(unsafe.Add(a, uint32(v+184)))
	b4 = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if b3 == b4 {
	}
	O = v + 48
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	ap = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = ap
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ap
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if b6 == 0 {
		goto ah
	}
ai:
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	bX = *(*int32)(unsafe.Add(a, _consts[10]))
	if bX != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	bY = *(*int32)(unsafe.Add(a, uint32(u+184)))
	bZ = *(*int32)(unsafe.Add(a, uint32(u+44)))
	if bY == bZ {
	}
	N = u + 48
	b0 = *(*int32)(unsafe.Add(a, uint32(N)))
	ao = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = ao
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ao
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if b1 == 0 {
		goto aj
	}
ak:
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(u+44))) = 0
	goto ak
ah:
	*(*int32)(unsafe.Add(a, uint32(v+44))) = 0
	goto ai
af:
	b7 = ar & 65023
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b8
	b9 = *(*int32)(unsafe.Add(a, _consts[10]))
	if b9 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	ca = *(*int32)(unsafe.Add(a, uint32(w+184)))
	cb = *(*int32)(unsafe.Add(a, uint32(w+44)))
	if ca == cb {
	}
	P = w + 48
	cc = *(*int32)(unsafe.Add(a, uint32(P)))
	as = cc - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = as
	*(*int32)(unsafe.Add(a, uint32(e+12))) = as
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	if cd == 0 {
		goto al
	}
am:
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(w+44))) = 0
	goto am
ag:
	*(*int32)(unsafe.Add(a, uint32(x+44))) = 0
	goto a
}
func Fn4522(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, u, v, w, x, e, y, z, A, B, i, c, d, l, C int32
	var D, E, F, G, H, I, n, J, K, o, p, f, j, q, L, N int32
	var g, O, r, P, Q, s, R, S, T, U, V, W, h, X, Y, Z int32
	k = 0
	t = m.G1
	if t == 2 {
		goto b
	}
	i = l0
	c = l1
	d = l2
	l = k
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	n = k
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	o = d
	p = l
g:
	f = c
	j = o
	q = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = m.G1
	if L == 0 {
		goto i
	}
	g = q
j:
	O = m.G1
	r = 0
	if base.B2i32(O == r)|base.B2i32(n == r) != 0 {
		goto k
	}
l:
	Q = m.G1
	if Q == 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 16
	x = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = y
	c = z
	d = A
	l = B
	goto c
n:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
	m.StepsLeft = b
	return
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	n = I
	goto e
f:
	K = base.B2i32(uint32(d) <= uint32(c))
	if uint32(d) <= uint32(c) {
		goto a
	}
	o = (d - c) >> 2
	p = K
	goto g
i:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	g = N
	goto j
k:
	m.StepsLeft = b - 1
	Fn4517(m, i, g)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto n
	}
	goto l
m:
	s = j - 1
	if s != 0 {
		f = f + 4
		j = s
		q = g
		goto h
	}
	goto a
	goto a
}
func Fn4766(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bt, bu, bv, bw, bx, w, by, bz, bA, bB, bC, c, e, aI, aJ int32
	var J, bD, bE, bF, bG, bH, bI, bJ, g, bK, bL, aK, x, o, bM, ad int32
	var ae, K, af, bN, aL, ag, bO, aM, bP, bQ, aN, L, f, bR, bS, aO int32
	var bT, ah, bU, bV, bW, bX, bY, q, bZ, b0, b1, b2, b3, b4, N, O int32
	var ai, P, aj, aP, b5, y, b6, b7, b8, b9, ca, cb, cc, ak, cd, aQ int32
	var al, ce, cf, h, cg, ch, aR, z, ci, am, an, aS, cj, ao, aT, ck int32
	var aU, cl, cm, aV, aW, aX, aY, cn, co, cp, cq, cr, cs, r, ct, cu int32
	var cv, aZ, a0, cw, d, cx, cy, cz, ap, a1, a2, aq, Q, cA, a3, cB int32
	var cC, cD, a4, cE, cF, a5, cG, A, cH, a6, cI, ar, cJ, cK, cL, cM int32
	var cN, as, cO, cP, cQ, R, a7, a8, cR, cS, cT, cU, cV, cW, cX, a9 int32
	var cY, cZ, ba, at, bb, c0, c1, bc, S, T, U, c2, bd, c3, c4, B int32
	var c5, be, c6, au, c7, c8, c9, da, db, dc, av, dd, de, df, bf, dg int32
	var s, dh, bg, aw, di, dj, V, dk, ax, ay, dl, dm, az, bh, aA, dn int32
	var t, u, v, do, dp, dq, C, D, E, dr, ds, F, dt, W, du, dv int32
	var dw, dx, dy, X, dz, dA, dB, dC, p, bi, bj, bk, dD, dE, dF, dG int32
	var dH, dI, dJ, bl, dK, dL, aB, bm, G, dM, dN, aC, Y, aD, aE, dO int32
	var bn, dP, dQ, Z, dR, bo, dS, dT, aF, dU, dV, dW, dX, dY, dZ, aa int32
	var d0, d1, d2, bp, d3, ab, d4, d5, d6, d7, bq, ac, br, bs, d8, d9 int32
	var aG, aH, ea, eb, ec, i, j, k, l, n, ed, ee, ef, eg, eh, ei int32
	var H, ej, ek, el int32
	I = 0
	bt = m.G1
	if bt == 2 {
		goto q
	}
	c = l0
	e = l1
	aI = I
	aJ = I
	J = I
r:
	bD = m.G1
	if bD == 2 {
		goto s
	}
	g = I
t:
	bK = m.G1
	if bK == 0 {
		goto u
	}
	x = aI
	o = aJ
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	K = x
	af = J
x:
	bN = m.G1
	if K != 0 {
		goto y
	}
	aL = 1
z:
	ag = 0
	bO = m.G1
	if base.B2i32(bO == ag)|base.B2i32(g == ag) != 0 {
		goto A
	}
	aM = ag
B:
	if aM != 0 {
		goto C
	}
D:
	bQ = m.G1
	if bQ == 0 {
		goto E
	}
	L = K
	f = af
F:
	bR = m.G1
	if bR|f == 0 {
		goto G
	}
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	d = L
I:
	cx = m.G1
	if cx == 0 {
		goto J
	}
	Q = e
K:
	cA = m.G1
	if Q != 0 {
		goto L
	}
	a3 = 1
M:
	if a3 != 0 {
		goto N
	}
O:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	A = Q
Q:
	cH = m.G1
	if A != 0 {
		goto R
	}
	a6 = 1
S:
	if a6 == 0 {
		aw = A
		goto e
	}
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 3) != 0 {
		goto T
	}
	s = A
U:
	dh = m.G1
	if dh == 0 {
		goto V
	}
W:
	aw = s
e:
	di = m.G1
	if di == 0 {
		goto X
	}
	V = aw
Y:
	dk = m.G1
	if dk == 0 {
		goto Z
	}
	ay = V
aa:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
ac:
	az = ay
f:
	bh = az
	aA = d
ad:
	dn = m.G1
	if dn == 0 {
		goto ae
	}
	t = bh
	u = aA
	v = f
b:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
ag:
	dq = m.G1
	if dq == 0 {
		goto ah
	}
	C = t
	D = u
	E = v
g:
	dr = m.G1
	if dr == 0 {
		goto ai
	}
	F = c
aj:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(g == 6) != 0 {
		goto ak
	}
	ab = C
al:
	d4 = m.G1
	if d4 == 0 {
		goto am
	}
an:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 7) != 0 {
		goto ao
	}
ap:
	d7 = m.G1
	if d7 == 0 {
		goto aq
	}
	bq = F
	ac = ab
	br = D
	bs = E
ar:
	d8 = m.G1
	if d8 == 0 {
		goto as
	}
	aG = bq
	aH = ac
at:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(g == 8) != 0 {
		goto au
	}
av:
	ec = m.G1
	if ec == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = by
	e = bC
	aI = bz
	aJ = bA
	J = bB
	goto r
a:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = n
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = l
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 20
	m.StepsLeft = b
	return 0
s:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	g = bJ
	goto t
u:
	bL = m.G0
	aK = bL - 32
	m.G0 = aK
	x = base.B2i32(c == 0)
	o = aK
	goto v
w:
	if x != 0 {
		t = e
		u = x
		v = J
		goto b
	}
	if c&3 != 0 {
		t = e
		u = x
		v = J
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = ad & 2048
	if ae != 0 {
		t = e
		u = ad
		v = ae
		goto b
	}
	K = base.B2i32(ad&16415 != 16389)
	af = ae
	goto x
y:
	aL = bN
	goto z
A:
	aM = aL
	goto B
C:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		i = c
		j = e
		k = K
		l = af
		n = 0
		goto a
	}
	goto D
E:
	aN = 2
	L = aN
	f = base.B2i32(e != aN)
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 2
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = bS & -16385
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	bh = aO
	aA = L
	goto ad
H:
	ah = 0
	bU = m.G1
	if bU == 2 {
		goto ax
	}
	N = e
	O = 12
	ai = 16907774
	P = 3425
	aj = ah
	aP = ah
ay:
	b5 = m.G1
	if b5 != 0 {
		goto az
	}
	y = 2
aA:
	b6 = m.G1
	if b6 == 2 {
		goto aB
	}
	ak = ah
aC:
	cd = m.G1
	aQ = 0
	if base.B2i32(cd == aQ)|base.B2i32(ak == aQ) != 0 {
		goto aD
	}
	h = aj
aE:
	cg = m.G1
	if cg == 0 {
		goto aF
	}
	ao = O
	aT = y
aG:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(ak == 1) != 0 {
		goto aH
	}
aI:
	cm = m.G1
	if cm == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a0 = 1
	cw = m.G1
	if cw == a0 {
		i = c
		j = e
		k = L
		l = f
		n = a0
		goto a
	}
	d = aZ
	goto I
i:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aY
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aW
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 24
	aZ = 0
	goto h
ax:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 24
	bY = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	N = bZ
	O = b0
	ai = b1
	P = b2
	aj = b3
	aP = b4
	goto ay
az:
	y = aP
	goto aA
aB:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ak = cc
	goto aC
aD:
	al = 0
	m.StepsLeft = b - 1
	ce = Fn8762(m, N, P, al, al)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aV = O
		aW = y
		aX = aj
		aY = al
		goto i
	}
	h = ce
	goto aE
aF:
	switch h - 2 {
	case 0, 8:
		aS = y
		goto aK
	default:
	}
	if h == 0 {
		goto j
	}
	if h&3 != 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	am = y
	an = ch & 31
k:
	if an != O {
		goto aL
	}
	aS = h
aK:
	aZ = aS
	goto h
aL:
	m.StepsLeft = b - 1
	cj = Fn7947(m, P)
	a = m.M
	b = m.StepsLeft
	ao = cj
	aT = am
	goto aG
j:
	aR = 1
	z = base.I32_rotl(h, int32(31))
	if base.B2i32(uint32(z) <= 5)&(int32(base.Ui32(int32(43))>>(uint(z)%32))&aR) == 0 {
		am = z
		an = h&aR | 20
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[78])))
	am = z
	an = ci
	goto k
aH:
	m.StepsLeft = b - 1
	Fn4040(m, N, ai, ao, h)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cl = m.G1
	if cl == aU {
		aV = ao
		aW = aT
		aX = h
		aY = aU
		goto i
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if d == 2 {
		C = e
		D = d
		E = f
		goto g
	}
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if cy&31 != 12 {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ap = cz & -2
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 18074496 {
		a2 = 6
		goto aN
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if a1 != 0 {
		ap = a1
		goto aM
	}
d:
	a2 = 0
aN:
	if a2 == 0 {
		C = e
		D = d
		E = f
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&2048 != 0 {
		t = aq
		u = d
		v = f
		goto b
	}
	Q = base.B2i32(aq&16415 != 16389)
	goto K
L:
	a3 = cA
	goto M
N:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 2) != 0 {
		goto aO
	}
aP:
	goto O
aO:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		i = c
		j = Q
		k = d
		l = f
		n = 2
		goto a
	}
	goto aP
P:
	a4 = d + 20
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if cE&1 != 0 {
		goto aQ
	}
	cF = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = cF
aR:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+1)))
	A = base.B2i32(cG<<30>>31&6 == 0)
	goto Q
aQ:
	a5 = a4
	goto aR
R:
	a6 = cH
	goto S
T:
	ar = 0
	cJ = m.G1
	if cJ == 2 {
		goto aS
	}
	R = d
	a7 = ar
	a8 = ar
aT:
	cR = m.G1
	if cR == 2 {
		goto aU
	}
	a9 = ar
aV:
	cY = m.G1
	if cY == 0 {
		goto aW
	}
	S = R
	T = a7
	U = a8
aX:
	c2 = m.G1
	bd = 0
	if base.B2i32(c2 == bd)|base.B2i32(a9 == bd) != 0 {
		goto aY
	}
	B = S
aZ:
	c5 = m.G1
	if c5 == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dg = m.G1
	if dg == 1 {
		i = c
		j = A
		k = d
		l = f
		n = 3
		goto a
	}
	s = bf
	goto U
aS:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 12
	cN = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(as)))
	cP = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	R = cO
	a7 = cQ
	a8 = cP
	goto aT
a1:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(av))) = S
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = T
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	bf = 0
	goto l
aU:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	a9 = cX
	goto aV
aW:
	cZ = m.G0
	ba = 16
	at = cZ - ba
	m.G0 = at
	bb = R + 20
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(R+ba))))
	if c0&1 == 0 {
		goto a2
	}
	bc = bb
a3:
	S = at + 12
	T = at
	U = bc
	goto aX
a2:
	c1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = c1
	goto a3
aY:
	m.StepsLeft = b - 1
	c3 = Fn6424(m, U, S)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto a1
	}
	B = c3
	goto aZ
a0:
	be = *(*int32)(unsafe.Add(a, uint32(T)+12))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if c6&2 != 0 {
		goto a4
	}
	if be != -1 {
		au = B
		goto m
	}
a5:
	au = B ^ -1
m:
	m.G0 = T + 16
	bf = au
	goto l
a4:
	if B != be {
		goto a5
	}
	au = B
	goto m
V:
	bg = 3
	if uint32(s+bg) < uint32(bg) {
		aw = s
		goto e
	}
	if s != 2 {
		bq = c
		ac = s
		br = d
		bs = f
		goto ar
	}
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = d
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dj | 16384
	V = base.B2i32(d == 0)
	goto Y
Z:
	if V != 0 {
		az = V
		goto f
	}
	ax = d & 3
	if ax != 0 {
		az = ax
		goto f
	}
	ay = ax
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4467(m, c, d)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = c
		j = ay
		k = d
		l = f
		n = 4
		goto a
	}
	goto ac
ae:
	m.G0 = o + 32
	m.StepsLeft = b
	return aA
af:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		i = c
		j = t
		k = u
		l = v
		n = 5
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	ds = *(*int32)(unsafe.Add(a, _consts[9]))
	F = ds
	goto aj
ak:
	W = 0
	du = m.G1
	if du == 2 {
		goto a6
	}
	p = C
	bi = W
	bj = W
	bk = W
a7:
	dD = m.G1
	if dD == 2 {
		goto a8
	}
	bl = W
a9:
	dK = m.G1
	if dK == 0 {
		goto ba
	}
	aC = p
	Y = bi
	aD = bj
	aE = bk
bb:
	dO = m.G1
	bn = 0
	if base.B2i32(dO == bn)|base.B2i32(bl == bn) != 0 {
		goto bc
	}
	Z = Y
bd:
	dR = m.G1
	if dR == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d3 = m.G1
	if d3 == 1 {
		i = F
		j = C
		k = D
		l = E
		n = 6
		goto a
	}
	ab = bp
	goto al
a6:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 16
	dy = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(X)))
	dA = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(X)+12))
	p = dz
	bi = dA
	bj = dC
	bk = dB
	goto a7
bf:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aC
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aD
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	bp = 0
	goto n
a8:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bl = dJ
	goto a9
ba:
	dL = m.G0
	aB = dL - 16
	m.G0 = aB
	if p == 0 {
		goto o
	}
	if p&3 != 0 {
		goto o
	}
	G = p + 4
c:
	dM = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	dN = Fn6056(m, dM)
	a = m.M
	b = m.StepsLeft
	aC = 0
	Y = dN
	aD = aB + 15
	aE = aB
	goto bb
o:
	switch p {
	case 0:
		G = 18725124
		goto c
	default:
	case 2:
		goto bg
	case 6:
		goto bh
	}
	if p&1 != 0 {
		goto bi
	}
	bm = 18726620
bj:
	G = bm
	goto c
bh:
	G = 18725120
	goto c
bg:
	G = 18725116
	goto c
bi:
	bm = 18725052
	goto bj
bc:
	m.StepsLeft = b - 1
	dP = Fn8430(m, Y, aD, 4644)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto bf
	}
	Z = dP
	goto bd
be:
	if Z == 2 {
		aF = aC
		goto p
	}
	bo = Z + 16
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if dS&32 == 0 {
		aF = bo
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bo)))
	aF = dT
p:
	m.G0 = aE + 16
	bp = aF
	goto n
am:
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16970301, o)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		i = F
		j = ab
		k = D
		l = E
		n = 7
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ac ^ ac>>31
	d9 = *(*int32)(unsafe.Add(a, _consts[9]))
	aG = d9
	aH = o + 16
	goto at
au:
	m.StepsLeft = b - 1
	Fn3993(m, aG, 16969930, aH)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		i = aG
		j = aH
		k = br
		l = bs
		n = 8
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4811(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, ar, as, at, au, av, v, aw, ax, ay, az, aA, b, f, Z, D int32
	var e, aB, aC, aD, aE, aF, aG, aH, g, aI, w, aJ, J, K, x, E int32
	var aK, aa, L, aL, ab, aM, aN, aO, ac, aP, d, aQ, N, O, F, y int32
	var aR, ad, aS, aT, aU, G, aV, P, ae, aW, af, Q, ag, z, o, p int32
	var aX, aY, aZ, a0, a1, ah, q, a2, ai, aj, a3, a4, R, ak, a5, S int32
	var a6, a7, al, am, A, H, a8, a9, ba, I, bb, bc, T, U, V, W int32
	var bd, r, s, t, u, be, bf, bg, an, ao, ap, aq, bh, bi, X, bj int32
	var bk, bl, h, i, j, k, l, n, bm, bn, bo, bp, bq, br, B, bs int32
	var bt, bu int32
	var Y int64
	C = 0
	ar = m.G1
	if ar == 2 {
		goto f
	}
	b = l0
	f = l1
	Z = C
	D = C
	e = C
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	g = C
i:
	aI = m.G1
	if aI != 0 {
		goto j
	}
	w = base.B2i32(b == 0)
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	x = w
	E = D
m:
	aK = m.G1
	if x != 0 {
		goto n
	}
	aa = 1
o:
	L = 0
	aL = m.G1
	if base.B2i32(aL == L)|base.B2i32(g == L) != 0 {
		goto p
	}
	ab = L
q:
	if ab != 0 {
		goto r
	}
s:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	d = f
u:
	aQ = m.G1
	if aQ == 0 {
		goto v
	}
	F = x
	y = E
w:
	aR = m.G1
	if F != 0 {
		goto x
	}
	ad = 1
y:
	if ad != 0 {
		goto z
	}
A:
	aU = m.G1
	if aU != 0 {
		goto B
	}
	G = base.B2i32(b == d)
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	z = G
	o = y
	p = e
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
G:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
I:
	a0 = m.G1
	if a0 == 0 {
		goto J
	}
	ah = z
K:
	q = ah
c:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	A = q
	H = o
M:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
	I = d
O:
	bb = m.G1
	if bb == 0 {
		goto P
	}
Q:
	T = I
	U = A
	V = H
	W = p
d:
	bd = m.G1
	if bd == 0 {
		goto R
	}
	r = T
	s = U
	t = V
	u = W
b:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
T:
	bg = m.G1
	if bg == 0 {
		goto U
	}
	an = r
	ao = s
	ap = t
	aq = u
V:
	bh = m.G1
	if bh == 0 {
		goto W
	}
	X = b
X:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(g == 6) != 0 {
		goto Y
	}
Z:
	bl = m.G1
	if bl == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = aw
	f = aA
	Z = ax
	D = ay
	e = az
	goto g
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = n
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 20
	m.StepsLeft = c
	return 0
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	g = aH
	goto i
j:
	w = Z
	goto k
l:
	if w != 0 {
		r = f
		s = w
		t = D
		u = e
		goto b
	}
	if b&3 != 0 {
		r = f
		s = w
		t = D
		u = e
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = J & 2048
	if K != 0 {
		r = f
		s = J
		t = K
		u = e
		goto b
	}
	x = base.B2i32(J&16415 != 16389)
	E = K
	goto m
n:
	aa = aK
	goto o
p:
	ab = aa
	goto q
r:
	m.StepsLeft = c - 1
	Fn7564(m, b)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		h = b
		i = f
		j = x
		k = E
		l = e
		n = 0
		goto a
	}
	goto s
t:
	m.StepsLeft = c - 1
	aO = Fn6094(m, f, 8, 16857692, 3409)
	a = m.M
	c = m.StepsLeft
	ac = 1
	aP = m.G1
	if aP == ac {
		h = b
		i = f
		j = x
		k = E
		l = e
		n = ac
		goto a
	}
	d = aO
	goto u
v:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = N & 2048
	if O != 0 {
		r = d
		s = N
		t = O
		u = e
		goto b
	}
	F = base.B2i32(N&16415 != 16389)
	y = O
	goto w
x:
	ad = aR
	goto y
z:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 2) != 0 {
		goto ab
	}
ac:
	goto A
ab:
	m.StepsLeft = c - 1
	Fn7564(m, b)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		h = b
		i = d
		j = F
		k = y
		l = e
		n = 2
		goto a
	}
	goto ac
B:
	G = F
	goto C
D:
	if G != 0 {
		T = d
		U = G
		V = y
		W = e
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 33554432 <= uint32(P) {
		an = d
		ao = P
		ap = y
		aq = e
		goto V
	}
	ae = P & 33538047
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	af = 12
	Q = *(*int32)(unsafe.Add(a, uint32(d+af)))
	*(*int32)(unsafe.Add(a, uint32(b+af))) = Q
	ag = aW&16384 | ae
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	z = ag
	o = Q
	p = base.B2i32(Q == 0)
	goto E
F:
	if p != 0 {
		q = z
		goto c
	}
	if o&3 != 0 {
		q = z
		goto c
	}
	goto G
H:
	m.StepsLeft = c - 1
	Fn4467(m, b, o)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		h = b
		i = d
		j = z
		k = o
		l = p
		n = 3
		goto a
	}
	goto I
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = a1
	goto K
L:
	if q&32768 == 0 {
		goto ad
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+19))))
	S = b + 16
	a6 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if !(5 <= uint32(a7)) {
	}
	m.StepsLeft = c - 1
	Fn4615(m, a6)
	a = m.M
	c = m.StepsLeft
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b+32))) = Y
	*(*int64)(unsafe.Add(a, uint32(b+24))) = Y
	*(*int64)(unsafe.Add(a, uint32(S))) = Y
	al = S
	am = a5 + 1
ae:
	A = am
	H = al
	goto M
ad:
	*(*int32)(unsafe.Add(a, uint32(b))) = q & -16744449
	if q&31 == 26 {
		R = 12
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aj = 66584576
	if ai&aj != aj {
		goto af
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3+16))))
	R = a4
e:
	ak = R - 16
	if ak != 0 {
		goto ag
	}
ah:
	al = o
	am = 1
	goto ae
af:
	R = int32(uint32(ai)>>17)&508 + 12
	goto e
ag:
	base.MemoryFill(m, b+16, int32(0), ak)
	goto ah
N:
	m.StepsLeft = c - 1
	a9 = Fn4746(m, b, d)
	a = m.M
	c = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		h = b
		i = d
		j = A
		k = H
		l = p
		n = 4
		goto a
	}
	I = a9
	goto O
P:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bc&128 == 0 {
		T = I
		U = A
		V = H
		W = p
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(I+19))) = uint8(A)
	goto Q
R:
	m.StepsLeft = c
	return b
S:
	m.StepsLeft = c - 1
	Fn4103(m, b)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		h = b
		i = r
		j = s
		k = t
		l = u
		n = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bi = *(*int32)(unsafe.Add(a, _consts[74]))
	X = bi
	goto X
Y:
	m.StepsLeft = c - 1
	Fn3993(m, X, 16841730, 0)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		h = X
		i = an
		j = ao
		k = ap
		l = aq
		n = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5049(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aC, aD, aE, aF, aG, x, aH, aI, aJ, c, y, k, aK, aL, aM int32
	var aN, aO, aP, aQ, e, aR, Z, aS, aT, aU, l, aV, aa, ab, ac, ad int32
	var z, aW, aX, ae, aY, d, aZ, a0, n, a1, af, a2, a3, ag, A, o int32
	var B, a4, ah, ai, C, a5, a6, a7, aj, j, a8, a9, ba, D, bb, ak int32
	var al, p, am, bc, bd, be, E, F, bf, bg, q, bh, bi, bj, G, r int32
	var s, bk, H, bl, bm, bn, bo, bp, an, bq, br, ao, ap, bs, bt, bu int32
	var bv, bw, bx, by, aq, bz, bA, I, ar, J, K, bB, as, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, at, bK, bL, bM, bN, bO, bP, t, bQ, bR, bS int32
	var L, N, u, bT, bU, bV, au, O, P, bW, bX, v, bY, bZ, b0, Q int32
	var R, S, b1, T, b2, b3, b4, b5, b6, av, b7, b8, aw, ax, b9, ca int32
	var cb, cc, cd, ce, cf, ay, cg, ch, U, az, V, W, ci, aA, cj, ck int32
	var cl, cm, cn, co, cp, cq, aB, cr, cs, ct, cu, cv, cw, X, cx, cy int32
	var cz, f, g, h, i, cA, cB, cC, cD, cE, cF, Y, cG, cH, cI int32
	w = 0
	aC = m.G1
	if aC == 2 {
		goto e
	}
	c = l0
	y = w
	k = w
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	e = w
h:
	aR = m.G1
	Z = 0
	if base.B2i32(aR == Z)|base.B2i32(e == Z) != 0 {
		goto i
	}
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	l = y
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	z = l
n:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	d = k
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
	n = z
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	C = n
t:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	aj = C
v:
	j = aj
b:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 3) != 0 {
		goto w
	}
	D = j
x:
	bb = m.G1
	if bb == 0 {
		goto y
	}
	E = D
	F = d
z:
	bf = m.G1
	if bf == 0 {
		goto A
	}
	q = c
B:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
D:
	bj = m.G1
	if bj == 0 {
		goto E
	}
	G = q
	r = E
	s = F
F:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 5) != 0 {
		goto G
	}
H:
	bO = m.G1
	if bO == 0 {
		goto I
	}
	t = G
J:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 6) != 0 {
		goto K
	}
L:
	bS = m.G1
	if bS == 0 {
		goto M
	}
	L = t
	N = r
	u = s
N:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 7) != 0 {
		goto O
	}
P:
	bV = m.G1
	if bV == 0 {
		goto Q
	}
	au = L
	O = N
	P = u
R:
	bW = m.G1
	if bW == 0 {
		goto S
	}
	v = au
T:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 8) != 0 {
		goto U
	}
V:
	b0 = m.G1
	if b0 == 0 {
		goto W
	}
	Q = v
	R = O
	S = P
X:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 9) != 0 {
		goto Y
	}
Z:
	cv = m.G1
	if cv == 0 {
		goto aa
	}
	X = Q
ab:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 10) != 0 {
		goto ac
	}
ad:
	cz = m.G1
	if cz == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = aH
	y = aJ
	k = aI
	goto f
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = i
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = f
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = h
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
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
	e = aQ
	goto h
i:
	m.StepsLeft = b - 1
	Fn5016(m, c)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		f = c
		g = y
		h = k
		i = 0
		goto a
	}
	goto j
k:
	aU = *(*int32)(unsafe.Add(a, uint32(c+96)))
	l = aU
	goto l
m:
	if l != 0 {
		E = l
		F = k
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if aa == 0 {
		goto af
	}
	ad = aa
ag:
	z = ad
	goto n
af:
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ac = base.B2i32(ab < 0)
	if ab < 0 {
		G = c
		r = ac
		s = k
		goto F
	}
	ad = ac
	goto ag
o:
	m.StepsLeft = b - 1
	aX = Fn6647(m)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aY = m.G1
	if aY == ae {
		f = c
		g = z
		h = k
		i = ae
		goto a
	}
	d = aX
	goto p
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	n = a0
	goto r
s:
	if n != 0 {
		j = n
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	a2 = base.B2i32(af&16 == 0)
	if af&16 == 0 {
		j = a2
		goto b
	}
	a3 = base.B2i32(d == 0)
	if d == 0 {
		j = a3
		goto b
	}
	ag = d & 3
	if ag != 0 {
		j = ag
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.B2i32(A&31 != 11)
	if A&31 != 11 {
		j = o
		goto b
	}
	if A&2048 != 0 {
		L = c
		N = o
		u = d
		goto N
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if B == 0 {
		au = c
		O = o
		P = d
		goto R
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if a4 < 0 {
		Q = c
		R = o
		S = d
		goto X
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(B+12))))
	ai = base.B2i32(ah&16 == 0)
	if ah&16 == 0 {
		j = ai
		goto b
	}
	C = ai
	goto t
u:
	m.StepsLeft = b - 1
	a6 = Fn5031(m, d, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		f = c
		g = C
		h = d
		i = 2
		goto a
	}
	aj = a6
	goto v
w:
	m.StepsLeft = b - 1
	a9 = Fn5034(m, c)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		f = c
		g = j
		h = d
		i = 3
		goto a
	}
	D = a9
	goto x
y:
	if !(D < 0) {
		ak = c + 52
		al = *(*int32)(unsafe.Add(a, uint32(ak)))
		p = 1
		*(*int32)(unsafe.Add(a, uint32(ak))) = al + p
		am = c + 56
		bc = *(*int32)(unsafe.Add(a, uint32(am)))
		*(*int32)(unsafe.Add(a, uint32(am))) = bc - p
		bd = *(*int32)(unsafe.Add(a, uint32(c+48)))
		be = int32(*(*uint8)(unsafe.Add(a, uint32(al+bd))))
		m.StepsLeft = b
		return be<<(uint(p)%32) | p
	}
	m.StepsLeft = b
	return 2
A:
	bg = *(*int32)(unsafe.Add(a, _consts[79]))
	q = bg
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, q, 16923413, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		f = q
		g = E
		h = F
		i = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	H = 0
	bl = m.G1
	if bl == 2 {
		goto ah
	}
	ao = H
	ap = H
ai:
	bs = m.G1
	if bs == 2 {
		goto aj
	}
	aq = H
ak:
	bz = m.G1
	if bz == 0 {
		goto al
	}
	J = ao
	K = ap
am:
	bB = m.G1
	as = 0
	if base.B2i32(bB == as)|base.B2i32(aq == as) != 0 {
		goto an
	}
ao:
	bD = m.G1
	if bD == 0 {
		goto ap
	}
c:
	bN = m.G1
	if bN == 1 {
		f = G
		g = r
		h = s
		i = 5
		goto a
	}
	goto H
ah:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(an)))
	br = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = br
	ap = bq
	goto ai
aq:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(at))) = K
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = J
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 8
	goto c
aj:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	aq = by
	goto ak
al:
	bA = m.G0
	I = bA - 16
	m.G0 = I
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ar
	J = ar
	K = I
	goto am
an:
	m.StepsLeft = b - 1
	Fn8087(m, J)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto aq
	}
	goto ao
ap:
	m.G0 = K + 16
	goto c
I:
	bP = *(*int32)(unsafe.Add(a, _consts[79]))
	t = bP
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, t, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		f = t
		g = r
		h = s
		i = 6
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn4103(m, u)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		f = L
		g = N
		h = u
		i = 7
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bX = *(*int32)(unsafe.Add(a, _consts[79]))
	v = bX
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, v, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		f = v
		g = O
		h = P
		i = 8
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	T = 0
	b2 = m.G1
	if b2 == 2 {
		goto ar
	}
	aw = T
	ax = T
as:
	b9 = m.G1
	if b9 == 2 {
		goto at
	}
	ay = T
au:
	cg = m.G1
	if cg == 0 {
		goto av
	}
	V = aw
	W = ax
aw:
	ci = m.G1
	aA = 0
	if base.B2i32(ci == aA)|base.B2i32(ay == aA) != 0 {
		goto ax
	}
ay:
	ck = m.G1
	if ck == 0 {
		goto az
	}
d:
	cu = m.G1
	if cu == 1 {
		f = Q
		g = R
		h = S
		i = 9
		goto a
	}
	goto Z
ar:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 8
	b6 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(av)))
	b8 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = b8
	ax = b7
	goto as
aA:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = W
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = V
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	goto d
at:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ay = cf
	goto au
av:
	ch = m.G0
	U = ch - 16
	m.G0 = U
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = az
	V = az
	W = U
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn8087(m, V)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto aA
	}
	goto ay
az:
	m.G0 = W + 16
	goto d
aa:
	cw = *(*int32)(unsafe.Add(a, _consts[79]))
	X = cw
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, X, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		f = X
		g = R
		h = S
		i = 10
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, b0, b1, b2, b3, b4, d, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, N, O, u, aY, P, ae, aZ, a0, Q, a1, R, cg, ch, ci int32
	var cj, ck, cl, cm, f, cn, co, a2, a3, cp, a4, cq, S, v, B, af int32
	var cr, a5, w, cs, ct, cu, cv, cw, C, cx, cy, cz, cA, cB, a6, a7 int32
	var a8, ag, T, cC, cD, cE, cF, cG, cH, cI, U, cJ, cK, a9, cL, cM int32
	var D, V, W, cN, ba, cO, bb, cP, cQ, ah, cR, X, cS, bc, Y, cT int32
	var cU, bd, cV, E, cW, be, bf, ai, aj, cX, cY, cZ, bg, c0, bh, c1 int32
	var ak, al, am, an, c2, c3, c4, c5, c6, c7, F, c8, c9, da, bi, db int32
	var c, dc, dd, bj, de, ao, df, ap, dg, h, bk, bl, Z, dh, di, bm int32
	var q, aq, dj, bn, dk, dl, G, dm, bo, dn, do, dp, ar, dq, H, dr int32
	var ds, bp, as, bq, dt, du, I, dv, aa, dw, dx, dy, dz, dA, r, dB int32
	var dC, dD, dE, dF, dG, dH, dI, at, au, av, aw, ax, br, bs, bt, dJ int32
	var dK, dL, dM, dN, dO, dP, bu, dQ, dR, ay, az, dS, dT, bv, ab, aA int32
	var aB, aC, dU, bw, dV, dW, bx, dX, dY, dZ, d0, d1, d2, d3, s, d4 int32
	var d5, d6, by, d7, aD, d8, x, J, K, d9, ea, eb, ec, ed, aE, ee int32
	var ef, ac, bz, aF, eg, eh, bA, ei, aG, ej, L, ek, el, em, en, eo int32
	var y, ep, eq, er, es, et, eu, t, ad, bB, bC, aH, aI, ev, ew, ex int32
	var ey, ez, eA, eB, aJ, eC, bD, bE, aK, z, eD, bF, eE, eF, i, eG int32
	var aL, bG, eH, bH, aM, aN, aO, eI, bI, eJ, bJ, eK, eL, bK, bL, aP int32
	var aQ, aR, aS, eM, bM, eN, eO, eP, bN, bO, bP, bQ, bR, eQ, eR, eS int32
	var eT, eU, eV, A, eW, eX, eY, bS, eZ, bT, e0, bU, bV, bW, e1, bX int32
	var aT, bY, aU, aV, aW, e2, e3, e4, aX, e5, bZ, e6, e7, e8, j, k int32
	var l, n, o, p, e9, fa, fb, fc, fd, fe, e, ff, fg, fh int32
	g = 0
	b0 = m.G1
	if b0 == 2 {
		goto i
	}
	N = l0
	O = l1
	u = l2
	aY = g
	P = g
	ae = g
	aZ = g
	a0 = g
	Q = g
	a1 = g
	R = g
j:
	cg = m.G1
	if cg == 2 {
		goto k
	}
	f = g
l:
	cn = m.G1
	if cn == 0 {
		goto m
	}
	S = aY
	v = aZ
	B = a0
	af = a1
n:
	cr = m.G1
	a5 = 0
	if base.B2i32(cr == a5)|base.B2i32(f == a5) != 0 {
		goto o
	}
	c = ae
p:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	ao = S
r:
	df = m.G1
	if df != 0 {
		goto s
	}
	ap = base.B2i32(ao == 0)
t:
	dg = m.G1
	if dg == 0 {
		goto u
	}
	h = R
v:
	bk = ap
	bl = P
	Z = Q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = m.G1
	if dh == 0 {
		goto x
	}
	q = bk
	aq = bl
y:
	dj = m.G1
	if dj == 0 {
		goto z
	}
	G = aq
A:
	dm = m.G1
	if G != 0 {
		goto B
	}
	bo = 1
C:
	if bo != 0 {
		goto D
	}
	H = G
E:
	dr = m.G1
	if dr == 0 {
		goto F
	}
	I = Z
G:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	aD = q
I:
	d8 = m.G1
	if d8 == 0 {
		ac = aD
		bz = H
		aF = I
		goto J
	}
	x = aD
	J = H
	K = I
K:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
	aE = x
O:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 6) != 0 {
		goto P
	}
Q:
	ac = aE
	bz = J
	aF = K
J:
	eg = m.G1
	if eg == 0 {
		goto R
	}
	aG = bz
S:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 7) != 0 {
		goto T
	}
	bT = ac
U:
	e0 = m.G1
	if e0 == 0 {
		goto V
	}
	aU = bT
	aV = aG
	aW = aF
W:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 8) != 0 {
		goto X
	}
	aX = aU
Y:
	e5 = m.G1
	if aX != 0 {
		goto Z
	}
	bZ = 1
aa:
	if bZ == 0 {
		bk = aX
		bl = aV
		Z = aW
		goto w
	}
ab:
	e6 = m.G1
	if e6 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 44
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
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = b5
	O = cf
	u = b6
	aY = b7
	P = b8
	ae = ca
	aZ = b9
	a0 = cb
	Q = cc
	a1 = cd
	R = ce
	goto j
a:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = p
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = o
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 44
	m.StepsLeft = b
	return 0
k:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	f = cm
	goto l
m:
	co = m.G0
	a2 = co - 16
	m.G0 = a2
	a3 = u + 20
	cp = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cp + 12
	cq = *(*int32)(unsafe.Add(a, uint32(a4)))
	S = a4
	v = a3
	B = a2
	af = cq
	goto n
o:
	w = 0
	cs = m.G1
	if cs == 2 {
		goto ad
	}
	a6 = w
	a7 = w
	a8 = w
	ag = w
	T = w
ae:
	cC = m.G1
	if cC == 2 {
		goto af
	}
	U = w
ag:
	cJ = m.G1
	if cJ == 0 {
		goto ah
	}
	D = a6
	V = a7
	W = a8
ai:
	cN = m.G1
	if V != 0 {
		goto aj
	}
	ba = 1
ak:
	if ba != 0 {
		goto al
	}
	X = D
am:
	cS = m.G1
	if cS == 0 {
		goto an
	}
	Y = V
ao:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(U == 1) != 0 {
		goto ap
	}
	E = X
aq:
	cW = m.G1
	if cW == 0 {
		goto ar
	}
	ai = Y
	aj = T
as:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(U == 2) != 0 {
		goto at
	}
	bg = ag
au:
	c0 = m.G1
	if c0 == 0 {
		goto av
	}
aw:
	bh = E
ax:
	c1 = m.G1
	if c1 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	db = m.G1
	if db == 1 {
		j = S
		k = P
		l = ae
		n = Q
		o = R
		p = 0
		goto a
	}
	c = bi
	goto p
ad:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 20
	cw = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	cy = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(C)+16))
	a6 = cx
	a7 = cy
	a8 = cz
	ag = cB
	T = cA
	goto ae
b:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = an
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ak
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ag
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	bi = 0
	goto c
af:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	U = cI
	goto ag
ah:
	cK = m.G0
	a9 = cK - 16
	m.G0 = a9
	cL = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	cM = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	D = cL
	V = base.B2i32(cM == 0)
	W = a9
	goto ai
aj:
	ba = cN
	goto ak
al:
	cO = m.G1
	bb = 0
	if base.B2i32(cO == bb)|base.B2i32(U == bb) != 0 {
		goto az
	}
	ah = D
aA:
	cR = m.G1
	if cR == 0 {
		bh = ah
		goto ax
	}
	X = ah
	goto am
az:
	m.StepsLeft = b - 1
	cP = Fn4463(m, D, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		ak = D
		al = V
		am = T
		an = 0
		goto b
	}
	ah = cP
	goto aA
an:
	bc = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bc
	Y = bc
	goto ao
ap:
	m.StepsLeft = b - 1
	cU = Fn4462(m, Y, X, 7, 24)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cV = m.G1
	if cV == bd {
		ak = X
		al = Y
		am = T
		an = bd
		goto b
	}
	E = cU
	goto aq
ar:
	be = E + 20
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = E + 12
	*(*int64)(unsafe.Add(a, uint32(bf))) = 0
	ai = be
	aj = bf
	goto as
at:
	m.StepsLeft = b - 1
	cY = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		ak = E
		al = ai
		am = aj
		an = 2
		goto b
	}
	bg = cY
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = bg
	goto aw
ay:
	m.G0 = W + 16
	bi = bh
	goto c
q:
	m.StepsLeft = b - 1
	dd = Fn5093(m, u)
	a = m.M
	b = m.StepsLeft
	bj = 1
	de = m.G1
	if de == bj {
		j = S
		k = P
		l = c
		n = Q
		o = R
		p = bj
		goto a
	}
	ao = dd
	goto r
s:
	ap = ao
	goto t
u:
	if ap != 0 {
		goto ab
	}
	h = c + 12
	goto v
x:
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	bm = *(*int32)(unsafe.Add(a, uint32(di+4)))
	q = bm
	aq = base.B2i32(bm == 0)
	goto y
z:
	if aq != 0 {
		goto d
	}
	if q&3 != 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	dk = base.B2i32(bn&31 == 11)
	if bn&31 == 11 {
		x = q
		J = dk
		K = Z
		goto K
	}
d:
	dl = *(*int32)(unsafe.Add(a, _consts[80]))
	G = dl
	goto A
B:
	bo = dm
	goto C
D:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 2) != 0 {
		goto aB
	}
	ar = G
aC:
	dq = m.G1
	if dq == 0 {
		goto aD
	}
aE:
	H = ar
	goto E
aB:
	m.StepsLeft = b - 1
	do = Fn7939(m, 16809076, 9)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		j = q
		k = G
		l = c
		n = Z
		o = h
		p = 2
		goto a
	}
	ar = do
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[80])) = ar
	goto aE
F:
	ds = m.G0
	bp = 16
	as = ds - bp
	m.G0 = as
	bq = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bq
	dt = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	m.StepsLeft = b - 1
	du = Fn8587(m, dt)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + bp
	I = base.B2i32(du != 0)
	goto G
H:
	aa = 0
	dw = m.G1
	if dw == 2 {
		goto aF
	}
	at = q
	au = H
	av = N
	aw = O
	ax = I
	br = aa
	bs = aa
	bt = aa
aG:
	dJ = m.G1
	if dJ == 2 {
		goto aH
	}
	bu = aa
aI:
	dQ = m.G1
	if dQ == 0 {
		goto aJ
	}
	ab = ax
	aA = br
	aB = bs
	aC = bt
aK:
	dU = m.G1
	bw = 0
	if base.B2i32(dU == bw)|base.B2i32(bu == bw) != 0 {
		goto aL
	}
	bx = ab
aM:
	dX = m.G1
	if dX == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d7 = m.G1
	if d7 == 1 {
		j = q
		k = H
		l = c
		n = I
		o = h
		p = 3
		goto a
	}
	aD = by
	goto I
aF:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 32
	dA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	dC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(r)+28))
	at = dB
	au = dC
	av = dD
	aw = dE
	ax = dF
	br = dI
	bs = dG
	bt = dH
	goto aG
aO:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aA
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 32
	by = 0
	goto e
aH:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bu = dP
	goto aI
aJ:
	dR = m.G0
	ay = dR - 16
	m.G0 = ay
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = az
	dS = *(*int32)(unsafe.Add(a, uint32(az+8)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS+12)))
	if ax != 0 {
		goto aP
	}
	bv = 0
aQ:
	ab = bv
	aA = dT
	aB = ay
	aC = az
	goto aK
aP:
	bv = 3
	goto aQ
aL:
	m.StepsLeft = b - 1
	dV = Fn8768(m, aC, at, au, av, aw, ab, aA)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto aO
	}
	bx = dV
	goto aM
aN:
	m.G0 = aB + 16
	by = bx
	goto e
L:
	m.StepsLeft = b - 1
	Fn5255(m, N, O, B, x)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		j = x
		k = J
		l = c
		n = K
		o = h
		p = 4
		goto a
	}
	goto M
N:
	m.StepsLeft = b - 1
	ec = Fn5263(m, B, x)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = x
		k = J
		l = c
		n = K
		o = h
		p = 5
		goto a
	}
	aE = ec
	goto O
P:
	m.StepsLeft = b - 1
	Fn5096(m, u)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		j = aE
		k = J
		l = c
		n = K
		o = h
		p = 6
		goto a
	}
	goto Q
R:
	eh = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = eh + 41
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(ei)
	aG = bA
	goto S
T:
	L = 0
	ek = m.G1
	if ek == 2 {
		goto aR
	}
	t = c
	ad = ac
	bB = L
	bC = L
	aH = L
	aI = L
aS:
	ev = m.G1
	if ev == 2 {
		goto aT
	}
	aJ = L
aU:
	eC = m.G1
	if eC == 0 {
		goto aV
	}
	aK = bB
	z = bC
aW:
	eD = m.G1
	bF = 0
	if base.B2i32(eD == bF)|base.B2i32(aJ == bF) != 0 {
		goto aX
	}
	i = ad
aY:
	eG = m.G1
	if eG == 0 {
		goto aZ
	}
	aM = aK
	aN = aH
	aO = aI
a0:
	eI = m.G1
	if eI == 0 {
		goto a1
	}
	aP = i
	aQ = aM
	aR = aN
	aS = aO
a2:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(aJ == 1) != 0 {
		goto a3
	}
a4:
	eO = m.G1
	if eO == 0 {
		goto a5
	}
f:
	eP = m.G1
	if eP == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eZ = m.G1
	if eZ == 1 {
		j = ac
		k = aG
		l = c
		n = aF
		o = h
		p = 7
		goto a
	}
	bT = bS
	goto U
aR:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 24
	eo = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(y)))
	eq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	er = *(*int32)(unsafe.Add(a, uint32(y)+12))
	es = *(*int32)(unsafe.Add(a, uint32(y)+16))
	et = *(*int32)(unsafe.Add(a, uint32(y)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	t = ep
	ad = eu
	bB = eq
	bC = er
	aH = es
	aI = et
	goto aS
h:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bR
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(A))) = t
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bQ
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 24
	bS = 0
	goto g
aT:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aJ = eB
	goto aU
aV:
	bD = m.G0
	bE = bD - 16
	m.G0 = bE
	aK = bD
	z = bE
	goto aW
aX:
	m.StepsLeft = b - 1
	eE = Fn6094(m, ad, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		bN = ad
		bO = aK
		bP = aH
		bQ = aI
		bR = 0
		goto h
	}
	i = eE
	goto aY
aZ:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	bG = aL & 8192
	if bG != 0 {
		goto a7
	}
	eH = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bH = eH
a8:
	aM = base.B2i32(bH <= 0)
	aN = aL
	aO = bG
	goto a0
a7:
	bH = int32(uint32(aL)>>15) & 127
	goto a8
a1:
	if aM != 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if bI&8192 != 0 {
		goto a9
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(t+12)))
	bJ = eJ
ba:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	if aO != 0 {
		goto bb
	}
	eK = *(*int32)(unsafe.Add(a, uint32(i+20)))
	eL = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bK = eK
	bL = eL
bc:
	aP = base.B2i32(t == i)
	aQ = bJ
	aR = bL
	aS = bK
	goto a2
a9:
	bJ = int32(uint32(bI)>>15) & 127
	goto ba
bb:
	bK = i + 12
	bL = int32(uint32(aN)>>15) & 127
	goto bc
a3:
	m.StepsLeft = b - 1
	Fn3129(m, t, aQ, 0, aS, aR, aP)
	a = m.M
	b = m.StepsLeft
	bM = 1
	eN = m.G1
	if eN == bM {
		bN = aP
		bO = aQ
		bP = aR
		bQ = aS
		bR = bM
		goto h
	}
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = z + 12
	goto f
a6:
	m.G0 = z + 16
	bS = t
	goto g
V:
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	bV = bU + 12
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if bW&8192 != 0 {
		goto bd
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	bX = e1
be:
	aT = bX + af
	*(*int32)(unsafe.Add(a, uint32(bV))) = aT
	bY = bU + 8
	*(*int32)(unsafe.Add(a, uint32(bY))) = aT
	aU = aT
	aV = bY
	aW = bV
	goto W
bd:
	bX = int32(uint32(bW)>>15) & 127
	goto be
X:
	m.StepsLeft = b - 1
	e3 = Fn5093(m, u)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		j = aU
		k = aV
		l = c
		n = aW
		o = h
		p = 8
		goto a
	}
	aX = e3
	goto Y
Z:
	bZ = e5
	goto aa
ac:
	e7 = *(*int32)(unsafe.Add(a, uint32(v)))
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(e7+40))) = uint8(e8)
	m.G0 = B + 16
	m.StepsLeft = b
	return c
}
func Fn5293(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bh, bi, bj, bk, bl, d, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, k, aw, ax, ay, az, aA, aB, aC, aD, aE, bw, bx, by, bz, bA int32
	var bB, bC, i, bD, aF, bE, V, W, bF, bG, aG, bH, B, aH, aI, aJ int32
	var aK, aL, u, C, X, g, D, E, F, G, H, bI, aM, bJ, bK, j int32
	var bL, v, bM, I, bN, aN, aO, aP, l, bO, w, n, Y, Z, aa, aQ int32
	var aR, aS, bP, bQ, J, K, bR, ab, aT, bS, bT, bU, bV, bW, L, bX int32
	var bY, bZ, b0, h, o, N, ac, b1, b2, b3, b4, b5, b6, b7, p, b8 int32
	var aU, ad, aV, b9, ca, aW, cb, aX, aY, ae, af, cc, aZ, cd, ce, ag int32
	var O, cf, cg, a0, ch, a1, ci, cj, a2, a3, ah, ck, a4, ai, cl, cm int32
	var P, cn, co, cp, aj, ak, cq, cr, cs, ct, al, cu, cv, cw, x, y int32
	var z, cx, cy, cz, cA, cB, cC, Q, cD, cE, cF, am, a5, cG, e, cH int32
	var R, cI, a6, cJ, S, cK, cL, cM, an, ao, cN, cO, cP, a7, A, T int32
	var ap, cQ, a8, a9, aq, cR, ar, cS, cT, cU, cV, cW, ba, cX, cY, bb int32
	var bc, cZ, c0, c1, c2, c3, c4, c5, bd, c6, c7, as, be, at, au, c8 int32
	var bf, c9, da, db, dc, dd, de, df, dg, bg, dh, di, dj, dk, dl, dm int32
	var av, dn, do, dp, U, dq, q, r, s, t, dr, ds, dt, du, dv, dw int32
	var f, dx, dy, dz int32
	c = 0
	bh = m.G1
	if bh == 2 {
		goto h
	}
	k = l0
	aw = c
	ax = c
	ay = c
	az = c
	aA = c
	aB = c
	aC = c
	aD = c
	aE = c
i:
	bw = m.G1
	if bw == 2 {
		goto j
	}
	i = c
k:
	bD = m.G1
	if bD == 0 {
		goto l
	}
	V = aw
	W = aD
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	aH = k
	aI = V
	aJ = ay
	aK = az
	aL = aA
	u = aB
	C = aC
	X = aE
o:
	g = aH
	D = aI
	E = ax
	F = aJ
	G = aK
	H = aL
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	aM = 0
	if base.B2i32(bI == aM)|base.B2i32(i == aM) != 0 {
		goto p
	}
	j = D
q:
	bL = m.G1
	if bL == 0 {
		goto r
	}
	J = j
	K = E
s:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	e = J
u:
	cH = m.G1
	if cH != 0 {
		goto v
	}
	R = base.B2i32(e&-3 == 0)
w:
	cI = m.G1
	if cI == 0 {
		goto x
	}
	S = g
y:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
A:
	cM = m.G1
	if cM == 0 {
		goto B
	}
	an = S
	ao = R
C:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
	a7 = e
E:
	A = an
	T = ao
	ap = a7
F:
	cQ = m.G1
	if cQ == 0 {
		goto G
	}
	aq = ap
H:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
J:
	dl = m.G1
	if dl == 0 {
		goto K
	}
	av = A
L:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 5) != 0 {
		goto M
	}
N:
	dp = m.G1
	if dp == 0 {
		goto O
	}
	U = F
c:
	dq = m.G1
	if dq == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 40
	bl = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	br = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bm
	aw = bv
	ax = bn
	ay = bo
	az = bp
	aA = bq
	aB = br
	aC = bs
	aD = bt
	aE = bu
	goto i
a:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = t
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = X
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 40
	m.StepsLeft = b
	return 0
j:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	i = bC
	goto k
l:
	aF = k + 12
	bE = *(*int32)(unsafe.Add(a, uint32(aF)))
	V = bE
	W = aF
	goto m
n:
	if V != 0 {
		bG = *(*int32)(unsafe.Add(a, uint32(k+4)))
		aG = k + 8
		bH = *(*int32)(unsafe.Add(a, uint32(aG)))
		B = *(*int32)(unsafe.Add(a, uint32(k)))
		aH = B
		aI = aG
		aJ = 0
		aK = bG
		aL = bH
		u = B + 36
		C = B + 40
		X = B + 32
		goto o
	}
	U = 0
	goto c
p:
	m.StepsLeft = b - 1
	bJ = Fn5279(m, g, G, H)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		q = g
		r = D
		s = E
		t = 0
		goto a
	}
	j = bJ
	goto q
r:
	if !(0 <= j) {
		bP = *(*int32)(unsafe.Add(a, uint32(g)))
		bQ = *(*int32)(unsafe.Add(a, _consts[75]))
		J = bQ
		K = bP
		goto s
	}
	v = j + F
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if bM == 0 {
		l = v
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(C)))
	if I == 0 {
		l = v
		goto f
	}
	if uint32(v) < uint32(I) {
		goto Q
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	aO = v - I
	aP = aN
R:
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	l = aO
f:
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if l == bO {
		U = l
		goto c
	}
	w = j
	n = G
	Y = H
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = n + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa <= w {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa - w
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	aS = aR + w
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	D = aS
	E = aR
	F = l
	G = n
	H = Y
	goto e
Q:
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bN + j
	aO = v
	aP = I - j
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aQ = Y - 1
	if aQ != 0 {
		w = w - aa
		n = n + 8
		Y = aQ
		goto S
	}
	U = l
	goto c
t:
	ab = 0
	aT = 2
	bS = m.G1
	if bS == aT {
		goto U
	}
	h = J
	o = K
	N = 5
	ac = aT
V:
	b1 = m.G1
	if b1 == 2 {
		goto W
	}
	p = ab
X:
	b8 = m.G1
	if b8 == 0 {
		goto Y
	}
	ad = ab
	aV = ab
Z:
	b9 = m.G1
	if b9 == 0 {
		goto aa
	}
	aW = ad
ab:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
	ae = h
	af = o
ad:
	cc = m.G1
	aZ = 0
	if base.B2i32(cc == aZ)|base.B2i32(p == aZ) != 0 {
		goto ae
	}
af:
	ce = m.G1
	if ce == 0 {
		goto ag
	}
	ag = ae
	O = af
ah:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(p == 1) != 0 {
		goto ai
	}
	a1 = O
aj:
	ci = m.G1
	if ci == 0 {
		goto ak
	}
	a2 = ag
al:
	a3 = a2
	ah = a1
am:
	ck = m.G1
	if ck == 0 {
		goto an
	}
	a4 = a3
	ai = ah
ao:
	cl = m.G1
	if cl == 0 {
		goto ap
	}
	P = a4
aq:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(p == 2) != 0 {
		goto ar
	}
as:
	cp = m.G1
	if cp == 0 {
		goto at
	}
	aj = P
	ak = ai
au:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(p == 3) != 0 {
		goto av
	}
aw:
	cs = m.G1
	if cs == 0 {
		goto ax
	}
	al = aj
ay:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(p == 4) != 0 {
		goto az
	}
aA:
	cw = m.G1
	if cw == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a5 = 1
	cG = m.G1
	if cG == a5 {
		q = g
		r = J
		s = K
		t = a5
		goto a
	}
	e = am
	goto u
U:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	bY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	h = bX
	o = bY
	N = bZ
	ac = b0
	goto V
b:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = z
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ac
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	am = 0
	goto d
W:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	p = b7
	goto X
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ad = aU
	aV = base.B2i32(aU == 0)
	goto Z
aa:
	if aV != 0 {
		a4 = h
		ai = o
		goto ao
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if ca < 0 {
		aj = h
		ak = o
		goto au
	}
	aW = base.B2i32(h == 6)
	goto ab
ac:
	if aW != 0 {
		ag = h
		O = o
		goto ah
	}
	aX = 2
	aY = base.B2i32(h != 27)
	if h != 27 {
		a3 = aY
		ah = aX
		goto am
	}
	ae = aY
	af = aX
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		x = ae
		y = af
		z = 0
		goto b
	}
	goto af
ag:
	am = N
	goto d
ai:
	m.StepsLeft = b - 1
	cg = Fn5023(m, O, N, ac)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	ch = m.G1
	if ch == a0 {
		x = ag
		y = O
		z = a0
		goto b
	}
	a1 = cg
	goto aj
ak:
	cj = 18890484
	*(*int32)(unsafe.Add(a, _consts[75])) = 6
	a2 = cj
	goto al
an:
	am = ah
	goto d
ap:
	cm = *(*int32)(unsafe.Add(a, _consts[79]))
	P = cm
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		x = P
		y = ai
		z = 2
		goto b
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		x = aj
		y = ak
		z = 3
		goto b
	}
	goto aw
ax:
	ct = *(*int32)(unsafe.Add(a, _consts[79]))
	al = ct
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3993(m, al, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		x = al
		y = ak
		z = 4
		goto b
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	R = K
	goto w
x:
	if R == 0 {
		goto aC
	}
	if e != 0 {
		goto aD
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[81]))
	S = cJ
	goto y
aC:
	a6 = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		an = g
		ao = a6
		goto C
	}
	A = g
	T = a6
	ap = e >> 1
	goto F
aD:
	m.StepsLeft = b
	return -1
z:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16986252, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		q = S
		r = e
		s = R
		t = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	cO = Fn5901(m, e)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		q = an
		r = e
		s = ao
		t = 3
		goto a
	}
	a7 = cO
	goto E
G:
	if ap == 0 {
		goto aE
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	a9 = base.B2i32(0 <= a8)
	if 0 <= a8 {
		g = A
		D = a9
		E = T
		goto e
	}
	aq = a9
	goto H
aE:
	m.StepsLeft = b
	return -1
I:
	ar = 0
	cS = m.G1
	if cS == 2 {
		goto aF
	}
	bb = ar
	bc = ar
aG:
	cZ = m.G1
	if cZ == 2 {
		goto aH
	}
	bd = ar
aI:
	c6 = m.G1
	if c6 == 0 {
		goto aJ
	}
	at = bb
	au = bc
aK:
	c8 = m.G1
	bf = 0
	if base.B2i32(c8 == bf)|base.B2i32(bd == bf) != 0 {
		goto aL
	}
aM:
	da = m.G1
	if da == 0 {
		goto aN
	}
g:
	dk = m.G1
	if dk == 1 {
		q = A
		r = aq
		s = T
		t = 4
		goto a
	}
	goto J
aF:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(ba)))
	cY = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = cY
	bc = cX
	goto aG
aO:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = au
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = at
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	goto g
aH:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bd = c5
	goto aI
aJ:
	c7 = m.G0
	as = c7 - 16
	m.G0 = as
	be = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = be
	at = be
	au = as
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn8087(m, at)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aO
	}
	goto aM
aN:
	m.G0 = au + 16
	goto g
K:
	dm = *(*int32)(unsafe.Add(a, _consts[79]))
	av = dm
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, av, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		q = av
		r = aq
		s = T
		t = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b
	return U
}
func Fn5496(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var aG, c, g, Y, d, j, l, i, Z, aa, v, G, aH, ab, ac, H int32
	var p, I, ad, ae, J, af, aI, ag, ah, ai, aj, K, L, w, ak, al int32
	var am, x, aJ, an, y, N, z, A, aK, B, O, ao, aL, ap, aq, aM int32
	var ar, aN, as, aO, e, q, h, k, n, o, aP, f, at, au, P, Q int32
	var aQ, av, R, r, S, aw, ax, aR, ay, az, aA, aB, T, U, V, aC int32
	var aS, aD, C, W, D, E, aT, F, X, aE, aU, aF, aV, aW, s, t int32
	var u, aX int32
	_, _ = aK, aT
	aG = m.G0
	c = aG - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	Y = 8
	d = *(*int32)(unsafe.Add(a, uint32(l2+Y)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	l = *(*int32)(unsafe.Add(a, uint32(j+Y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	Z = l + i<<2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(aa) <= uint32(d) {
		goto e
	}
	ai = i - 8
	if uint32(ai) <= uint32(i) {
		goto f
	}
	aj = 0
g:
	K = i
	L = Z - 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(K) <= uint32(aj) {
		goto c
	}
	w = K - 1
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(d) < uint32(ak) {
		K = w
		L = L - 4
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d - ak
	al = w + g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	e = w
	q = d
	h = g
	k = al
	n = l
	o = j
a:
	aP = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	f = aP + q
	at = n + e<<2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(au) <= uint32(f) {
		goto i
	}
	aA = e - 8
	if uint32(aA) <= uint32(e) {
		goto j
	}
	aB = 0
k:
	T = e
	U = at - 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T) <= uint32(aB) {
		goto d
	}
	V = T - 1
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(f) < uint32(aC) {
		T = V
		U = U - 4
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = V
	s = V + h
	t = k
	u = f - aC
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	am = 8
	x = c + am
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(j+am)))
	y = 0
	N = aJ - 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(uint32(N-y)>>1) + y
	A = *(*int32)(unsafe.Add(a, uint32(an+z<<2)))
	if d == A {
		goto n
	}
	aK = base.B2i32(uint32(A) < uint32(d))
	if uint32(A) < uint32(d) {
		goto o
	}
	B = y
p:
	if uint32(A) < uint32(d) {
		goto q
	}
	O = z - 1
r:
	if uint32(B) <= uint32(O) {
		y = B
		N = O
		goto m
	}
	ao = B - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + g
	aL = *(*int32)(unsafe.Add(a, uint32(an+ao<<2)))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d - aL
s:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = ap - g
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = aq
	aM = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	ar = 8
	aN = *(*int32)(unsafe.Add(a, uint32(l2+ar)))
	as = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	aO = *(*int32)(unsafe.Add(a, uint32(as+ar)))
	e = aq
	q = aN
	h = aM
	k = ap
	n = aO
	o = as
	goto a
e:
	v = i + 1
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(v) < uint32(G) {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d - aa
	ab = i + g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	e = i
	q = d
	h = g
	k = ab
	n = l
	o = j
	goto a
v:
	ac = i + 9
	if uint32(ac) < uint32(G) {
		goto w
	}
	H = G
x:
	if uint32(H) <= uint32(v) {
		goto c
	}
	p = v
	I = l + i<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = I + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(d) < uint32(ae) {
		goto z
	}
	if ae == d {
		goto A
	}
	ah = p + 1
	if H != ah {
		p = ah
		I = ad
		goto y
	}
	goto c
t:
	aH = *(*int32)(unsafe.Add(a, uint32(l+v<<2)))
	if uint32(aH) <= uint32(d) {
		goto v
	}
	goto u
w:
	H = ac
	goto x
z:
	J = p - 1
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = J
	af = J + g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d - aI
	e = J
	q = d
	h = g
	k = af
	n = l
	o = j
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ag = p + g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	e = p
	q = d
	h = g
	k = ag
	n = l
	o = j
	goto a
f:
	aj = ai
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = g + z
	goto s
o:
	B = z + 1
	goto p
q:
	O = N
	goto r
d:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	aD = *(*int32)(unsafe.Add(a, uint32(o+8)))
	C = 0
	W = aS - 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(uint32(W-C)>>1) + C
	E = *(*int32)(unsafe.Add(a, uint32(aD+D<<2)))
	if f == E {
		goto C
	}
	aT = base.B2i32(uint32(E) < uint32(f))
	if uint32(E) < uint32(f) {
		goto D
	}
	F = C
E:
	if uint32(E) < uint32(f) {
		goto F
	}
	X = D - 1
G:
	if uint32(F) <= uint32(X) {
		C = F
		W = X
		goto B
	}
	aE = F - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + h
	aU = *(*int32)(unsafe.Add(a, uint32(aD+aE<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f - aU
H:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = aF - h
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = aF
	t = aV
	u = aW
	goto b
i:
	P = e + 1
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(P) < uint32(Q) {
		goto I
	}
J:
	s = e + h
	t = k
	u = f - au
	goto b
K:
	av = e + 9
	if uint32(av) < uint32(Q) {
		goto L
	}
	R = Q
M:
	if uint32(R) <= uint32(P) {
		goto d
	}
	r = e
	S = n + e<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = S + 4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(f) < uint32(ax) {
		goto O
	}
	if ax == f {
		goto P
	}
	az = r + 1
	if R-1 != az {
		r = az
		S = aw
		goto N
	}
	goto d
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(n+P<<2)))
	if uint32(aQ) <= uint32(f) {
		goto K
	}
	goto J
L:
	R = av
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = r
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	s = r + h
	t = k
	u = f - aR
	goto b
P:
	ay = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = ay
	s = ay + h
	t = k
	u = 0
	goto b
j:
	aB = aA
	goto k
C:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = h + D
	goto H
D:
	F = D + 1
	goto E
F:
	X = W
	goto G
}
func Fn6083(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, aY, aZ, a0, a1, a2, h, a3, a4, a5, a6, a7, a8, a9, ba, b int32
	var c, ar, B, as, i, at, e, bb, bc, bd, be, bf, bg, bh, n, bi int32
	var bj, au, o, f, C, bk, P, Q, bl, av, p, q, aw, bm, ax, bn int32
	var ay, az, bo, aA, bp, aB, aj, aC, aD, ak, R, D, bq, aE, al, br int32
	var aF, am, bs, bt, bu, bv, bw, aG, bx, by, aH, aI, bz, bA, bB, bC int32
	var bD, bE, bF, aJ, bG, bH, aK, bI, S, T, bJ, bK, aL, U, bL, aM int32
	var bM, bN, aN, an, bO, bP, bQ, bR, bS, bT, bU, aO, bV, bW, bX, aP int32
	var bY, g, bZ, b0, b1, b2, aQ, r, V, b3, ao, b4, W, E, F, b5 int32
	var b6, aR, b7, X, b8, b9, aS, s, Y, Z, aa, aT, ca, aU, t, u int32
	var v, ab, cb, cc, ac, cd, ce, cf, G, cg, aV, ch, ci, cj, ap, aW int32
	var ck, aX, w, x, y, l, z, A, cl, ad, ae, af, ag, ah, ai, cm int32
	var cn, aq, co, cp, cq, H, I, J, K, L, N, O, cr, cs, ct, cu int32
	var cv, cw, j, cx, cy, cz int32
	k = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	b = l0
	c = l1
	ar = k
	B = k
	as = k
	i = k
	at = k
	e = k
k:
	bb = m.G1
	if bb == 2 {
		goto l
	}
	n = k
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	o = ar
	f = as
	C = at
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	ak = o
	R = B
	D = i
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	al = ak
s:
	br = m.G1
	aF = 0
	if base.B2i32(br == aF)|base.B2i32(n == aF) != 0 {
		goto t
	}
	g = R
u:
	bZ = m.G1
	if bZ == 0 {
		goto v
	}
	r = al
	V = D
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	W = g
	E = V
	F = e
y:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	X = W
A:
	b8 = m.G1
	if b8 == 0 {
		goto B
	}
	aS = r
C:
	s = aS
	Y = X
	Z = E
	aa = F
d:
	if s != 0 {
		goto D
	}
	aT = c + 16
E:
	ca = m.G1
	if ca != 0 {
		goto F
	}
	aU = aT
G:
	t = Y
	u = Z
	v = aa
	ab = aU
f:
	cb = m.G1
	if cb == 0 {
		goto H
	}
	ac = ab
I:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(n == 2) != 0 {
		goto J
	}
	G = ac
K:
	cg = m.G1
	if G != 0 {
		goto L
	}
	aV = 1
M:
	if aV == 0 {
		w = b
		x = G
		y = t
		l = f
		z = u
		A = v
		goto a
	}
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(n == 3) != 0 {
		goto N
	}
	ap = b
O:
	if ap != 0 {
		goto P
	}
	aW = 2
Q:
	ck = m.G1
	if ck != 0 {
		goto R
	}
	aX = aW
S:
	w = ap
	x = G
	y = t
	l = aX
	z = u
	A = v
a:
	cl = m.G1
	if cl == 0 {
		goto T
	}
	ad = w
	ae = x
	af = y
	ag = l
	ah = z
	ai = A
e:
	cm = m.G1
	if cm == 0 {
		goto U
	}
	aq = ad
V:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(n == 4) != 0 {
		goto W
	}
X:
	cq = m.G1
	if cq == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 32
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = a3
	c = ba
	ar = a4
	B = a5
	as = a6
	i = a7
	at = a8
	e = a9
	goto k
b:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = O
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = N
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 32
	m.StepsLeft = d
	return 0
l:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	n = bh
	goto m
n:
	bj = m.G0
	au = bj - 16
	m.G0 = au
	o = base.B2i32(b == c)
	f = 6
	C = au
	goto o
p:
	if o != 0 {
		w = b
		x = o
		y = B
		l = f
		z = i
		A = e
		goto a
	}
	if c == 0 {
		ad = b
		ae = o
		af = B
		ag = f
		ah = i
		ai = e
		goto e
	}
	if c&3 != 0 {
		ad = b
		ae = o
		af = B
		ag = f
		ah = i
		ai = e
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = P & 31
	if Q != 2 {
		goto c
	}
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if bl&31 != 2 {
		goto c
	}
	av = 88
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+av))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b+av))))
	if uint32(p) < uint32(q) {
		goto Z
	}
	if uint32(p) <= uint32(q) {
		w = b
		x = p
		y = q
		l = 2
		z = i
		A = e
		goto a
	}
	az = 2
	bo = *(*int32)(unsafe.Add(a, uint32(c+52)))
	aA = *(*int32)(unsafe.Add(a, uint32(bo+q<<(uint(az)%32))))
	bp = base.B2i32(aA == b)
	if aA == b {
		goto aa
	}
	aB = az
ab:
	w = bp
	x = p
	y = q
	l = aB
	z = i
	A = e
	goto a
c:
	aj = base.B2i32(P&30 == 2)
	if aj == 0 {
		goto ac
	}
	aD = Q
ad:
	ak = base.B2i32(P&65536 == 0)
	R = aD
	D = aj
	goto q
Z:
	aw = 2
	bm = *(*int32)(unsafe.Add(a, uint32(b+52)))
	ax = *(*int32)(unsafe.Add(a, uint32(bm+p<<(uint(aw)%32))))
	bn = base.B2i32(c == ax)
	if c == ax {
		goto ae
	}
	ay = aw
af:
	w = bn
	x = p
	y = q
	l = ay
	z = i
	A = e
	goto a
ae:
	ay = 6
	goto af
aa:
	aB = 0
	goto ab
ac:
	aC = base.B2i32(Q != 28)
	if Q != 28 {
		ad = b
		ae = P
		af = aC
		ag = f
		ah = aj
		ai = e
		goto e
	}
	aD = aC
	goto ad
r:
	if ak == 0 {
		goto ag
	}
ah:
	t = R
	u = D
	v = e
	ab = c + 16
	goto f
ai:
	al = aE
	goto s
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aE != 0 {
		goto ai
	}
	goto ah
t:
	am = 0
	bs = m.G1
	if bs == 2 {
		goto aj
	}
	aH = am
	aI = am
ak:
	bz = m.G1
	if bz == 2 {
		goto al
	}
	aJ = am
am:
	bG = m.G1
	if bG == 0 {
		goto an
	}
	S = aH
	T = aI
ao:
	bJ = m.G1
	if bJ == 0 {
		goto ap
	}
	U = S
aq:
	bL = m.G1
	aM = 0
	if base.B2i32(bL == aM)|base.B2i32(aJ == aM) != 0 {
		goto ar
	}
	aN = U
as:
	an = aN
g:
	bO = m.G1
	if bO == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bY = m.G1
	if bY == 1 {
		H = b
		I = al
		J = R
		K = f
		L = D
		N = e
		O = 0
		goto b
	}
	g = aP
	goto u
aj:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(aG)))
	by = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = bx
	aI = by
	goto ak
au:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = U
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = T
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 8
	aP = 0
	goto h
al:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aJ = bF
	goto am
an:
	bH = m.G0
	aK = bH - 16
	m.G0 = aK
	bI = *(*int32)(unsafe.Add(a, _consts[82]))
	S = bI
	T = aK
	goto ao
ap:
	if S == 0 {
		goto av
	}
	bK = *(*int32)(unsafe.Add(a, _consts[83]))
	if bK == 0 {
		an = S
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aL
	U = aL
	goto aq
av:
	an = 18709248
	goto g
ar:
	m.StepsLeft = d - 1
	bM = Fn8865(m, U)
	a = m.M
	d = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto au
	}
	aN = bM
	goto as
at:
	m.G0 = T + 16
	aP = an
	goto h
v:
	if g == 0 {
		goto i
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if b0 != 0 {
		goto i
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if b1 == 0 {
		t = g
		u = D
		v = e
		ab = c + 16
		goto f
	}
i:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aQ = 0
	r = aQ
	V = base.B2i32(b2&1 == aQ)
	goto w
x:
	if V != 0 {
		s = r
		Y = g
		Z = V
		aa = e
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if ao == 0 {
		s = r
		Y = g
		Z = ao
		aa = e
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	W = b4
	E = ao
	F = C + 12
	goto y
z:
	m.StepsLeft = d - 1
	b6 = Fn7464(m, E, W, F)
	a = m.M
	d = m.StepsLeft
	aR = 1
	b7 = m.G1
	if b7 == aR {
		H = b
		I = r
		J = W
		K = f
		L = E
		N = F
		O = aR
		goto b
	}
	X = b6
	goto A
B:
	if X == 0 {
		s = r
		Y = X
		Z = E
		aa = F
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aS = b9
	goto C
D:
	aT = s
	goto E
F:
	aU = s
	goto G
H:
	cc = *(*int32)(unsafe.Add(a, uint32(ab+44)))
	ac = cc
	goto I
J:
	m.StepsLeft = d - 1
	ce = Fn6076(m, b, ac)
	a = m.M
	d = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		H = b
		I = ac
		J = t
		K = f
		L = u
		N = v
		O = 2
		goto b
	}
	G = ce
	goto K
L:
	aV = cg
	goto M
N:
	m.StepsLeft = d - 1
	ci = Fn6076(m, c, b)
	a = m.M
	d = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		H = b
		I = G
		J = t
		K = f
		L = u
		N = v
		O = 3
		goto b
	}
	ap = ci
	goto O
P:
	aW = 0
	goto Q
R:
	aX = f
	goto S
T:
	m.G0 = C + 16
	m.StepsLeft = d
	return l
U:
	cn = *(*int32)(unsafe.Add(a, _consts[9]))
	aq = cn
	goto V
W:
	m.StepsLeft = d - 1
	Fn3993(m, aq, 16878975, 0)
	a = m.M
	d = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		H = aq
		I = ae
		J = af
		K = ag
		L = ah
		N = ai
		O = 4
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a0, a1, a2, a3, a4, d, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, g, L, N, O, j, ah, ai, aj, ak, al, bf, bg, bh, bi, bj int32
	var bk, bl, k, bm, P, am, an, bn, Q, ao, bo, R, ap, q, e, r int32
	var s, l, bp, bq, n, br, aq, ar, bs, bt, bu, bv, bw, S, bx, by int32
	var bz, T, t, as, bA, u, bB, bC, bD, bE, bF, bG, bH, bI, at, bJ int32
	var bK, v, bL, bM, au, bN, av, bO, bP, bQ, bR, bS, bT, U, bU, bV int32
	var bW, aw, bX, i, bY, ax, ay, bZ, b0, b1, az, V, b2, b3, w, W int32
	var aA, aB, aC, b4, X, aD, b5, aE, Y, aF, o, b6, b7, x, y, b8 int32
	var Z, b9, ca, cb, cc, cd, z, ce, cf, cg, ch, A, B, aG, aH, ci int32
	var cj, ck, cl, cm, cn, co, aI, cp, aJ, cq, cr, aa, C, cs, aK, ct int32
	var cu, ab, cv, aL, cw, cx, cy, cz, cA, cB, cC, D, cD, cE, cF, aM int32
	var aN, cG, aO, ac, E, p, cH, cI, F, cJ, cK, cL, c, cM, aP, aQ int32
	var cN, cO, aR, ad, aS, cP, aT, cQ, cR, cS, cT, cU, aU, cV, cW, ae int32
	var aV, cX, cY, cZ, c0, c1, c2, c3, aW, c4, c5, G, c6, af, ag, c7 int32
	var aX, c8, c9, da, db, dc, dd, de, df, aY, dg, dh, di, dj, dk, H int32
	var I, J, K, dl, dm, dn, do, dp, dq, f, dr, ds, dt int32
	var aZ, du, dv int64
	h = 0
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	g = l0
	L = l1
	N = l2
	O = l3
	j = l4
	ah = h
	ai = h
	aj = h
	ak = h
	al = h
h:
	bf = m.G1
	if bf == 2 {
		goto i
	}
	k = h
j:
	bm = m.G1
	if bm == 0 {
		goto k
	}
	q = ah
	e = ai
	r = aj
	s = ak
	l = al
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	n = q
n:
	br = m.G1
	aq = 0
	if base.B2i32(br == aq)|base.B2i32(k == aq) != 0 {
		goto o
	}
	i = r
p:
	bY = m.G1
	if bY == 0 {
		goto q
	}
	x = n
	y = e
r:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	aO = i
t:
	ac = x
	E = y
	p = aO
b:
	cH = m.G1
	if cH == 0 {
		goto u
	}
	F = ac
v:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	c = F
x:
	cM = m.G1
	if cM == 0 {
		goto y
	}
	aR = c
	ad = E
	aS = p
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	dk = m.G1
	if dk == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 40
	a4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = a5
	L = be
	N = a6
	O = a7
	j = a8
	ah = a9
	ai = ba
	aj = bc
	ak = bb
	al = bd
	goto h
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = K
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 40
	m.StepsLeft = b
	return 0
i:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	k = bl
	goto j
k:
	P = 0
	am = *(*int32)(unsafe.Add(a, uint32(g+128)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 2 <= uint32(an) {
		goto D
	}
	Q = P
E:
	ao = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if 2 <= uint32(ao) {
		goto F
	}
	R = P
G:
	ap = Q + R
	q = base.B2i32(ap <= 0)
	e = Q
	r = P
	s = R
	l = ap
	goto l
D:
	bn = *(*int32)(unsafe.Add(a, uint32(an+4)))
	Q = bn
	goto E
F:
	bo = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	R = bo
	goto G
m:
	if q != 0 {
		ac = q
		E = e
		p = r
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g+204)))
	n = bq
	goto n
o:
	ar = 0
	bs = m.G1
	if bs == 2 {
		goto H
	}
	T = n
	t = l
	as = ar
I:
	bA = m.G1
	if bA != 0 {
		goto J
	}
	u = t<<2 + 8
K:
	bB = m.G1
	bC = m.G1
	if bC == 2 {
		goto L
	}
	at = ar
M:
	if base.B2i32(bB == 0)|base.B2i32(at == 0) != 0 {
		goto N
	}
	v = u
O:
	bL = m.G1
	if bL == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bX = m.G1
	if bX == 1 {
		H = n
		I = e
		J = r
		K = 0
		goto a
	}
	i = aw
	goto p
Q:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = u
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	aw = 0
	goto c
H:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 12
	bw = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(S)))
	by = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = bx
	t = by
	as = bz
	goto I
J:
	u = as
	goto K
L:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	at = bI
	goto M
N:
	m.StepsLeft = b - 1
	bJ = Fn4592(m, u)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto Q
	}
	v = bJ
	goto O
P:
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	au = bM + 8
	bN = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	av = v + 4
	*(*int32)(unsafe.Add(a, uint32(av))) = t
	*(*int32)(unsafe.Add(a, uint32(au))) = v
	aw = av
	goto c
q:
	if 1073741824 <= uint32(e) {
		aR = n
		ad = e
		aS = i
		goto z
	}
	ax = i + 4
	if e == 0 {
		goto d
	}
	ay = e << 2
	if ay == 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g+128)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	base.MemoryCopy(m, ax, b1, ay)
d:
	if 0 < s {
		goto R
	}
	o = e
S:
	b6 = base.B2i32(l <= o)
	if l <= o {
		ac = b6
		E = o
		p = i
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g+204)))
	x = b7
	y = o
	goto r
R:
	az = *(*int32)(unsafe.Add(a, uint32(g+128)))
	V = *(*int32)(unsafe.Add(a, uint32(az)))
	b2 = *(*int32)(unsafe.Add(a, uint32(az+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	w = e
	W = h
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 2
	aB = *(*int32)(unsafe.Add(a, uint32(b3+W<<(uint(aA)%32))))
	if uint32(V) < uint32(aA) {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if aC <= 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	X = b4
	aD = aC
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if b5 == aB {
		Y = w
		goto V
	}
	aE = aD - 1
	if aE != 0 {
		X = X + 4
		aD = aE
		goto U
	}
e:
	*(*int32)(unsafe.Add(a, uint32(ax+w<<2))) = aB
	Y = w + 1
V:
	aF = W + 1
	if aF != s {
		w = Y
		W = aF
		goto T
	}
	o = Y
	goto S
s:
	Z = 0
	b9 = m.G1
	if b9 == 2 {
		goto W
	}
	A = x
	B = y
	aG = Z
	aH = Z
X:
	ci = m.G1
	if ci == 2 {
		goto Y
	}
	aI = Z
Z:
	cp = m.G1
	if cp == 0 {
		goto aa
	}
	aa = aG
	C = aH
ab:
	cs = m.G1
	aK = 0
	if base.B2i32(cs == aK)|base.B2i32(aI == aK) != 0 {
		goto ac
	}
	ab = C
ad:
	cv = m.G1
	if cv == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = 1
	cG = m.G1
	if cG == aN {
		H = x
		I = y
		J = i
		K = aN
		goto a
	}
	aO = aM
	goto t
W:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 16
	cd = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	cf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = ce
	B = cf
	aG = ch
	aH = cg
	goto X
af:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(D))) = A
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aa
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	aM = 0
	goto f
Y:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aI = co
	goto Z
aa:
	aJ = 8
	cq = *(*int32)(unsafe.Add(a, uint32(A)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+aJ)))
	aa = B<<2 + aJ
	C = cr
	goto ab
ac:
	m.StepsLeft = b - 1
	ct = Fn4612(m, C, aa)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto af
	}
	ab = ct
	goto ad
ae:
	aL = ab + 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = B
	cw = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(cw+8))) = ab
	aM = aL
	goto f
u:
	cI = *(*int32)(unsafe.Add(a, uint32(g+204)))
	F = cI
	goto v
w:
	m.StepsLeft = b - 1
	cK = Fn5868(m, F, 0, 40)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		H = F
		I = E
		J = p
		K = 2
		goto a
	}
	c = cK
	goto x
y:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aZ
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aZ
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	du = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = du
	dv = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = dv
	*(*int32)(unsafe.Add(a, uint32(c+36))) = L
	*(*int32)(unsafe.Add(a, uint32(c+32))) = O
	*(*int32)(unsafe.Add(a, uint32(c+28))) = N
	*(*int32)(unsafe.Add(a, uint32(c+24))) = p
	aP = g + 208
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ + 1
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cN&32767 | cO<<15
	m.StepsLeft = b
	return c
A:
	aT = 0
	cQ = m.G1
	if cQ == 2 {
		goto ag
	}
	ae = 4
	aV = aT
ah:
	cX = m.G1
	if cX == 2 {
		goto ai
	}
	aW = aT
aj:
	c4 = m.G1
	if c4 == 0 {
		goto ak
	}
	af = ae
	ag = aV
al:
	c7 = m.G1
	aX = 0
	if base.B2i32(c7 == aX)|base.B2i32(aW == aX) != 0 {
		goto am
	}
an:
	c9 = m.G1
	if c9 == 0 {
		goto ao
	}
ap:
	dj = m.G1
	if dj == 1 {
		H = aR
		I = ad
		J = aS
		K = 3
		goto a
	}
	goto B
ag:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aU)))
	cW = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ae = cV
	aV = cW
	goto ah
aq:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = af
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = ag
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	goto ap
ai:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aW = c3
	goto aj
ak:
	c5 = m.G0
	G = c5 - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G))) = ae
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ad
	c6 = *(*int32)(unsafe.Add(a, _consts[8]))
	af = c6
	ag = G
	goto al
am:
	m.StepsLeft = b - 1
	Fn3993(m, af, 16959708, ag)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, as, at, au, av, aw, j, ax, ay, az, aA, aB, aC, aD, h, g int32
	var d, r, Q, R, S, aE, aF, aG, aH, aI, aJ, aK, s, aL, T, U int32
	var V, i, aM, A, W, X, Y, Z, aa, B, C, t, u, v, aN, ab int32
	var ac, ad, aO, w, D, o, aP, ae, af, aQ, aR, b, aS, E, ag, aT int32
	var ah, aU, aV, x, F, p, aW, aX, ai, aY, e, aZ, aj, a0, a1, l int32
	var G, y, H, I, a2, a3, z, a4, a5, a6, f, a7, ak, al, a8, a9 int32
	var am, an, n, ao, ba, J, K, L, N, O, P, bb, bc, bd, be, bf int32
	var bg, k, bh, bi, bj int32
	var ap, bk, bl, aq, bm, bn, ar, bo, bp, bq, br int64
	q = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	h = l0
	g = l1
	d = l2
	r = l3
	Q = q
	R = q
	S = q
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	s = q
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	t = Q
	u = R
	v = S
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	w = t
	D = u
	o = v
l:
	aP = m.G1
	ae = 0
	if base.B2i32(aP == ae)|base.B2i32(s == ae) != 0 {
		goto m
	}
	b = w
n:
	aS = m.G1
	if aS == 0 {
		goto o
	}
	x = h
	F = g
	p = D
p:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(s == 1) != 0 {
		goto q
	}
	e = F
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	l = x
	G = e
	y = b
	H = p
	I = o
b:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	z = G
u:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(s == 2) != 0 {
		goto v
	}
	f = z
w:
	a7 = m.G1
	if a7 == 0 {
		goto x
	}
	am = l
y:
	an = am
	n = f
	ao = y
z:
	ba = m.G1
	if ba == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 28
	aw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = ax
	g = aD
	d = ay
	r = az
	Q = aA
	R = aB
	S = aC
	goto f
a:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = P
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = O
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 28
	m.StepsLeft = c
	return 0
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	s = aK
	goto h
i:
	T = h + 224
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = U & -33
	*(*int32)(unsafe.Add(a, uint32(T))) = V
	if g != 0 {
		goto B
	}
	aa = V
C:
	B = 0
	C = aa
c:
	t = B
	u = base.B2i32(U&32 == 0)
	v = C
	goto j
B:
	i = g
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	A = int32(uint32(aM)>>8)&127 - 1
	switch A {
	case 0:
		goto E
	default:
		B = i
		C = A
		goto c
	case 17:
		Y = A
		goto d
	}
F:
	aa = Y
	goto C
d:
	Z = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if Z != 0 {
		i = Z
		goto D
	}
	goto F
E:
	W = *(*int32)(unsafe.Add(a, uint32(i+28)))
	X = base.B2i32(W != i)
	if W != i {
		B = i
		C = X
		goto c
	}
	Y = X
	goto d
k:
	if u != 0 {
		l = h
		G = g
		y = t
		H = u
		I = v
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = base.B2i32(ab&32512 == 256)
	if ab&32512 == 256 {
		l = h
		G = g
		y = t
		H = ac
		I = v
		goto b
	}
	ad = h + 204
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	w = aO
	D = ac
	o = ad
	goto l
m:
	af = 1
	m.StepsLeft = c - 1
	aQ = Fn5868(m, w, af, 36)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == af {
		J = h
		K = g
		L = w
		N = D
		O = o
		P = 0
		goto a
	}
	b = aQ
	goto n
o:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ap
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ap
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 256
	bk = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = bl
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b
	*(*int32)(unsafe.Add(a, uint32(b+24))) = g
	E = h + 208
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ag
	*(*int32)(unsafe.Add(a, uint32(E))) = ag + 1
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = aT << 15
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah | aU&32767
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	x = aV
	F = ah
	p = E
	goto p
q:
	m.StepsLeft = c - 1
	aX = Fn5868(m, x, 99, 44)
	a = m.M
	c = m.StepsLeft
	ai = 1
	aY = m.G1
	if aY == ai {
		J = x
		K = F
		L = b
		N = p
		O = o
		P = ai
		goto a
	}
	e = aX
	goto r
s:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = aq
	*(*int64)(unsafe.Add(a, uint32(e+12))) = aq
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 25344
	bm = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = bn
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a0&32767 | a1<<15
	an = aj
	n = e
	ao = b
	goto z
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(l+204)))
	z = a3
	goto u
v:
	m.StepsLeft = c - 1
	a5 = Fn5868(m, z, 99, 44)
	a = m.M
	c = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		J = l
		K = z
		L = y
		N = H
		O = I
		P = 2
		goto a
	}
	f = a5
	goto w
x:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = ar
	*(*int64)(unsafe.Add(a, uint32(f+12))) = ar
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 25344
	bo = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f+12))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(f+4))) = bp
	ak = l + 208
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a8&32767 | a9<<15
	am = al
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(n+24))) = ao
	*(*int32)(unsafe.Add(a, uint32(n+20))) = an
	bq = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(n+28))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(n+36))) = br
	m.StepsLeft = c
	return n
}
func Fn6299(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aF, aG, aH, aI, aJ, k, aK, aL, aM, aN, aO, c, l, i, P int32
	var Q, aP, aQ, aR, aS, aT, aU, aV, R, aW, S, T, d, B, aX, U int32
	var V, aY, aZ, j, C, s, D, E, F, t, W, u, v, a0, X, a1 int32
	var a2, a3, Y, n, Z, a4, g, a5, w, o, e, aa, ab, ac, ad, x int32
	var ae, af, ag, ah, ai, aj, ak, al, G, H, a6, a7, a8, a9, ba, bb int32
	var bc, p, bd, be, bf int32
	var I, am, an, bg, bh, f, h, ao, ap, aq, ar, J, K, q, y, as int64
	var at, r, L, au, av, aw, N, ax, ay, az, aA, z, O, aB, aC, aD int64
	var aE, bi, bj, bk int64
	A = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	c = l0
	l = l1
	i = l2
	P = A
	Q = A
f:
	aP = m.G1
	if aP == 2 {
		goto g
	}
	R = A
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	d = P
	B = Q
j:
	aX = m.G1
	U = 0
	if base.B2i32(aX == U)|base.B2i32(R == U) != 0 {
		goto k
	}
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
c:
	m.StepsLeft = b
	return
e:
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
	l = aO
	i = aL
	P = aM
	Q = aN
	goto f
n:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = B
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
	m.StepsLeft = b
	return
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	R = aV
	goto h
i:
	S = c + 160
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T == 0 {
		goto c
	}
	d = T
	B = S
	goto j
k:
	V = 1
	m.StepsLeft = b - 1
	Fn6297(m, c, l, d, V, i)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == V {
		goto n
	}
	goto l
m:
	j = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	if j == 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if s == 0 {
		u = C
		v = s
		goto b
	}
	if C != s {
		u = C
		v = s
		goto b
	}
	D = l + 1
	E = 16893246
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if t == 0 {
		u = F
		v = t
		goto b
	}
	W = 1
	if F == t {
		D = D + W
		E = E + W
		goto o
	}
	u = F
	v = t
b:
	if v-u != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if a0 == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if X == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a1 == a2 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if Y-1 <= a3 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if n == 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(i)))
	if I < 0 {
		goto a
	}
	Z = base.I32_wrap_i64(I)
	a4 = *(*int32)(unsafe.Add(a, uint32(c+144)))
	if Z != a4 {
		goto a
	}
	g = base.I32_wrap_i64(int64(uint64(I) >> 32))
	a5 = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if a5-n < g {
		goto a
	}
	am = 0
	an = 1
	w = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if w <= 0 {
		goto p
	}
	if g < w {
		goto q
	}
	bg = int64(*(*int32)(unsafe.Add(a, uint32(c+60))))
	bh = int64(*(*int32)(unsafe.Add(a, uint32(c+56))))
	o = n + w
	e = w
	f = bg
	h = bh
d:
	if e < g {
		goto r
	}
	z = f
	O = h
	aj = e
s:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = aj
	aB = 2147483647
	if uint64(aB) <= uint64(z) {
		goto t
	}
	aC = z
u:
	*(*uint32)(unsafe.Add(a, uint32(c+60))) = uint32(aC)
	aD = 2147483647
	if uint64(aD) <= uint64(O) {
		goto v
	}
	aE = O
w:
	ak = base.I32_wrap_i64(aE)
	*(*int32)(unsafe.Add(a, uint32(c+56))) = ak
	if z != 0 {
		goto a
	}
	if Y <= ak {
		goto a
	}
	al = 40
	G = j + al
	H = d + al
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a6 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X
	bk = *(*int64)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(j+52))) = Z
	*(*int64)(unsafe.Add(a, uint32(j+44))) = bk
a:
	m.StepsLeft = b - 1
	Fn4615(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
p:
	o = n
	e = 0
	f = am
	h = an
	goto d
q:
	o = n
	e = 0
	f = am
	h = an
	goto d
r:
	if (g-e)&1 != 0 {
		goto y
	}
	ac = o
	J = f
	K = h
	ad = e
z:
	if e != g-1 {
		goto A
	}
	az = J
	aA = K
B:
	z = az
	O = aA
	aj = g
	goto s
y:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aa != 9 {
		goto C
	}
	aq = f
	ar = (h-1)&-8 + 8
D:
	ab = 1
	ac = o + ab
	J = aq
	K = ar + 1
	ad = e + ab
	goto z
C:
	if f != 0 {
		goto E
	}
	ao = h
F:
	if aa == 32 {
		goto G
	}
	ap = ao
H:
	aq = ap
	ar = h
	goto D
E:
	ao = f
	goto F
G:
	ap = f
	goto H
A:
	x = ac
	ae = g - ad
	q = J
	y = K
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if af == 9 {
		goto J
	}
	if q != 0 {
		goto K
	}
	as = y
L:
	if af == 32 {
		goto M
	}
	at = as
N:
	r = at
	L = y
O:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	if ag != 9 {
		goto P
	}
	N = r
	ax = L&-8 + 8
Q:
	ah = 2
	ay = ax + 1
	ai = ae - ah
	if ai != 0 {
		x = x + ah
		ae = ai
		q = N
		y = ay
		goto I
	}
	az = N
	aA = ay
	goto B
J:
	r = q
	L = (y-1)&-8 + 8
	goto O
K:
	as = q
	goto L
M:
	at = q
	goto N
P:
	au = L + 1
	if r != 0 {
		goto R
	}
	av = au
S:
	if ag == 32 {
		goto T
	}
	aw = av
U:
	N = aw
	ax = au
	goto Q
R:
	av = r
	goto S
T:
	aw = r
	goto U
t:
	aC = aB
	goto u
v:
	aE = aD
	goto w
x:
	bi = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(G))) = bj
	goto a
}
func Fn6386(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aO, aP, aQ, aR, aS, d, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, c, z, ar, W, X, Y, Z, aa, ab, ac, ad, a4, A, a5 int32
	var a6, a7, a8, a9, ba, bb, o, bc, as, bd, be, ae, bf, af, bg, h int32
	var k, l, p, q, at, au, B, C, ag, bh, av, bi, D, ah, bj, bk int32
	var aw, bl, E, bm, ai, bn, bo, F, bp, bq, ax, i, ay, br, n, aj int32
	var bs, az, aA, ak, aB, aC, aD, aE, aF, r, g, s, t, bt, bu, G int32
	var bv, aG, bw, bx, aH, by, H, u, v, w, bz, bA, bB, al, bC, I int32
	var aI, bD, am, x, an, bE, bF, bG, J, bH, bI, ao, ap, bJ, y, aJ int32
	var bK, bL, aK, aL, aq, bM, bN, aM, bO, aN, j, bP, K, L, N, O int32
	var P, Q, R, S, T, U, V, bQ, bR, bS, bT, bU, bV, e, bW, bX int32
	var bY int32
	f = 0
	aO = m.G1
	if aO == 2 {
		goto g
	}
	c = l0
	z = l1
	ar = f
	W = f
	X = f
	Y = f
	Z = f
	aa = f
	ab = f
	ac = f
	ad = f
h:
	a4 = m.G1
	if a4 != 0 {
		goto i
	}
	A = -1
j:
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	o = f
l:
	bc = m.G1
	as = 0
	if base.B2i32(bc == as)|base.B2i32(o == as) != 0 {
		goto m
	}
	ae = z
n:
	bf = m.G1
	if bf != 0 {
		goto o
	}
	af = base.B2i32(ae == -1)
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	h = af
	k = Y
	l = aa
	p = ab
	q = ac
r:
	at = A
	au = W
	B = X
	C = Z
	ag = ad
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if bh == 0 {
		goto t
	}
	D = at
	ah = au
u:
	bj = m.G1
	if bj == 0 {
		goto v
	}
	E = ah
w:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	F = D
y:
	bp = m.G1
	if bp == 0 {
		goto z
	}
	ax = F
A:
	i = ax
	ay = E
B:
	br = m.G1
	if br == 0 {
		goto C
	}
	aD = ay
	aE = B
	aF = C
D:
	r = i
	g = aD
	s = aE
	t = aF
b:
	bt = m.G1
	if bt == 0 {
		goto E
	}
	G = r
F:
	bv = m.G1
	if bv == 0 {
		goto G
	}
	H = G
	u = s
	v = t
	w = ag
H:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(o == 2) != 0 {
		goto I
	}
	al = H
J:
	bC = m.G1
	if bC == 0 {
		goto K
	}
	x = al
	an = u
L:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(o == 3) != 0 {
		goto M
	}
	J = g
N:
	bH = m.G1
	if bH == 0 {
		goto O
	}
	ao = x
	ap = J
d:
	bJ = m.G1
	if bJ == 0 {
		goto P
	}
	aN = ao
Q:
	j = aN
a:
	bP = m.G1
	if bP == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 44
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aT
	z = a3
	ar = aU
	W = aV
	X = aW
	Y = aX
	Z = aY
	aa = aZ
	ab = a0
	ac = a1
	ad = a2
	goto h
c:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = V
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = U
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 44
	m.StepsLeft = b
	return 0
i:
	A = ar
	goto j
k:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	o = bb
	goto l
m:
	m.StepsLeft = b - 1
	bd = Fn6380(m, c, z)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		K = z
		L = A
		N = W
		O = X
		P = Y
		Q = Z
		R = aa
		S = ab
		T = ac
		U = ad
		V = 0
		goto c
	}
	ae = bd
	goto n
o:
	af = ae
	goto p
q:
	if af != 0 {
		j = A
		goto a
	}
	h = c + 40
	k = c + 240
	l = c + 44
	p = c + 32
	q = c + 156
	goto r
t:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	D = av
	ah = base.B2i32(uint32(bi) <= uint32(av))
	goto u
v:
	if ah != 0 {
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bk&64 != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	bl = base.B2i32(uint32(aw) < 2)
	if uint32(aw) < 2 {
		i = D
		ay = bl
		goto B
	}
e:
	E = -1
	goto w
x:
	ai = 1
	m.StepsLeft = b - 1
	bn = Fn6365(m, c, ai)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == ai {
		K = h
		L = D
		N = E
		O = B
		P = k
		Q = C
		R = l
		S = p
		T = q
		U = ag
		V = ai
		goto c
	}
	F = bn
	goto y
z:
	if F != 0 {
		r = F
		g = E
		s = B
		t = C
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = bq
	goto A
C:
	n = i + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bs = base.B2i32(aj != 13)
	if aj != 13 {
		r = i
		g = aj
		s = n
		t = bs
		goto b
	}
	az = 13
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = base.B2i32(uint32(aA) <= uint32(n))
	if uint32(aA) <= uint32(n) {
		r = i
		g = az
		s = n
		t = ak
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aC = base.B2i32(aB != 10)
	if aB != 10 {
		r = i
		g = az
		s = aC
		t = ak
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 2
	aD = 10
	aE = aC
	aF = ak
	goto D
E:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = bu & 64
	goto F
G:
	if G != 0 {
		ao = G
		ap = g
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	bw = *(*int32)(unsafe.Add(a, uint32(aG+48)))
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = bx - 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	H = aG
	u = aH
	v = by
	w = bw
	goto H
I:
	m.StepsLeft = b - 1
	bA = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, v, 13, H)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		K = h
		L = H
		N = g
		O = u
		P = k
		Q = v
		R = l
		S = p
		T = q
		U = w
		V = 2
		goto c
	}
	al = bA
	goto J
K:
	if al != 0 {
		am = u
		goto f
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	aI = base.B2i32(I == 95)
	if I == 95 {
		am = aI
		goto f
	}
	bD = base.B2i32(0 <= I)
	if 0 <= I {
		ao = bD
		ap = g
		goto d
	}
	am = aI
f:
	x = -1
	an = am
	goto L
M:
	m.StepsLeft = b - 1
	bF = Fn6380(m, c, g)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		K = h
		L = x
		N = g
		O = an
		P = k
		Q = v
		R = l
		S = p
		T = q
		U = w
		V = 3
		goto c
	}
	J = bF
	goto N
O:
	bI = base.B2i32(J != -1)
	if J != -1 {
		at = x
		au = bI
		B = an
		C = v
		ag = w
		goto s
	}
	j = x
	goto a
P:
	y = 0
	if ap == -1 {
		j = y
		goto a
	}
	aJ = c + 240
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	bL = bK & 65471
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(bL)
	aK = c + 40
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aq = aL - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aq
	bM = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if uint32(aq) <= uint32(bM) {
		j = y
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bN != 10 {
		j = y
		goto a
	}
	aM = aL - 2
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if bO != 13 {
		j = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = aM
	aN = y
	goto Q
R:
	m.StepsLeft = b
	return j
}
func Fn6554(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aU, aV, aW, aX, aY, e, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, c, p, al, am, q, r, i, j, k, l, a9, ba, bb, bc, bd int32
	var be, bf, A, bg, bh, S, g, n, bi, bj, an, ao, ap, B, aq, T int32
	var C, bk, s, bl, ar, U, V, W, bm, as, bn, bo, at, au, bp, av int32
	var aw, bq, ax, t, br, ay, az, u, aA, aB, D, v, E, aC, aD, o int32
	var w, aE, bs, aF, bt, bu, aG, X, bv, bw, aH, F, bx, by, aI, aJ int32
	var h, G, H, bz, x, I, bA, aK, bB, bC, aL, bD, aM, aN, bE, aO int32
	var bF, bG, aP, aQ, aR, bH, aS, aT, Y, Z, aa, bI, y, J, K, L int32
	var N, O, P, z, Q, bJ, bK, bL, R, bM, bN, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, bO, bP, bQ, bR, bS, bT, f, bU, bV, bW int32
	d = 0
	aU = m.G1
	if aU == 2 {
		goto d
	}
	c = l0
	p = d
	al = d
	am = d
	q = d
	r = d
	i = d
	j = d
	k = d
	l = d
e:
	a9 = m.G1
	if a9 == 2 {
		goto f
	}
	A = d
g:
	bg = m.G1
	if bg == 0 {
		goto h
	}
	g = al
	n = am
i:
	bi = m.G1
	if bi == 0 {
		goto j
	}
	B = p
	aq = n
	T = q
	C = r
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	V = aq
	W = T
m:
	bm = m.G1
	as = 0
	if base.B2i32(bm == as)|base.B2i32(A == as) != 0 {
		goto n
	}
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	at = V
	au = W
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	az = c
	u = at
	aA = au
	aB = C
	D = j
	v = k
	E = l
s:
	aC = az
	aD = B
	o = aA
	w = aB
	aE = i
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = m.G1
	if bs == 0 {
		goto u
	}
	h = aC
	G = aD
	H = aE
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	x = G
	I = H
x:
	bA = m.G1
	if I != 0 {
		goto y
	}
	aK = 1
z:
	if aK != 0 {
		goto A
	}
	aN = x
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	aS = h
	aT = aN
D:
	Y = aS
	Z = aT
	aa = I
E:
	bI = m.G1
	if bI == 0 {
		goto F
	}
	y = Y
	J = Z
	K = u
	L = o
	N = w
	O = aa
	P = D
	z = v
	Q = E
a:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(A == 2) != 0 {
		goto G
	}
H:
	bL = m.G1
	if bL == 0 {
		goto I
	}
	R = z
b:
	bM = m.G1
	if bM == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 40
	aY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = aZ
	p = a7
	al = a0
	am = a8
	q = a1
	r = a2
	i = a3
	j = a4
	k = a5
	l = a6
	goto e
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ak
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aj
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 40
	m.StepsLeft = b
	return 0
f:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	A = bf
	goto g
h:
	bh = m.G0
	S = bh - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	g = S
	n = base.B2i32(c == 0)
	goto i
j:
	if n != 0 {
		y = c
		J = p
		K = n
		L = q
		N = r
		O = i
		P = j
		z = k
		Q = l
		goto a
	}
	if c&3 != 0 {
		y = c
		J = p
		K = n
		L = q
		N = r
		O = i
		P = j
		z = k
		Q = l
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj&31 != 12 {
		y = c
		J = p
		K = n
		L = q
		N = r
		O = i
		P = j
		z = k
		Q = l
		goto a
	}
	an = c + 16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = ao & -2
	B = ap
	aq = an
	T = ap
	C = ao
	goto k
l:
	s = T
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = base.B2i32(s == 18074892)
	if s == 18074892 {
		at = bl
		au = s
		goto q
	}
	ar = s + 52
	U = *(*int32)(unsafe.Add(a, uint32(ar)))
	if U != 0 {
		s = U
		goto K
	}
	V = ar
	W = U
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, B, 18074892)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		ab = c
		ac = B
		ad = V
		ae = W
		af = C
		ag = i
		ah = j
		ai = k
		aj = l
		ak = 0
		goto c
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	av = c + 20
	aw = *(*int32)(unsafe.Add(a, _consts[75]))
	if C&1 != 0 {
		goto L
	}
	bq = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = bq
M:
	t = *(*int32)(unsafe.Add(a, uint32(ax+76)))
	br = base.B2i32(t == 0)
	if t == 0 {
		R = aw
		goto b
	}
	ay = 0
	az = br
	u = t + 12
	aA = ay
	aB = ay
	D = t
	v = aw
	E = t + 20
	goto s
L:
	ax = av
	goto M
u:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if aF&8192 == 0 {
		goto N
	}
	if uint32(int32(uint32(aF)>>15)&127) <= uint32(o) {
		R = v
		goto b
	}
	aG = u
O:
	X = *(*int32)(unsafe.Add(a, uint32(aG+w)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if bv&32 != 0 {
		goto P
	}
	bw = *(*int32)(unsafe.Add(a, uint32(X+20)))
	aH = bw
Q:
	F = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if bx&32 != 0 {
		goto R
	}
	by = *(*int32)(unsafe.Add(a, uint32(F+20)))
	aI = by
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	h = F
	G = aJ
	H = base.B2i32(aJ == 2)
	goto v
N:
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	if bt <= o {
		R = v
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	aG = bu
	goto O
P:
	aH = X + 12
	goto Q
R:
	aI = F + 12
	goto S
w:
	if H != 0 {
		Y = h
		Z = G
		aa = H
		goto E
	}
	x = G >> 1
	I = 0
	goto x
y:
	aK = bA
	goto z
A:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(A == 1) != 0 {
		goto T
	}
	aM = x
U:
	aN = aM
	goto B
T:
	m.StepsLeft = b - 1
	bC = Fn9709(m, x)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bD = m.G1
	if bD == aL {
		ab = h
		ac = x
		ad = u
		ae = o
		af = w
		ag = I
		ah = D
		ai = v
		aj = E
		ak = aL
		goto c
	}
	aM = bC
	goto U
C:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	bF = base.B2i32(aO&32 == 0)
	if aO&32 == 0 {
		goto V
	}
	aP = h + 12
W:
	aQ = 12
	*(*int32)(unsafe.Add(a, uint32(aP+aQ))) = 2
	aR = g + aQ
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aR
	bH = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = bH
	aT = bF
	goto D
V:
	bG = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aP = bG
	goto W
F:
	aC = Y
	aD = Z
	o = o + 1
	w = w + 4
	aE = aa
	goto t
G:
	m.StepsLeft = b - 1
	Fn4020(m, y, 16858711)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		ab = y
		ac = J
		ad = K
		ae = L
		af = N
		ag = O
		ah = P
		ai = z
		aj = Q
		ak = 2
		goto c
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, _consts[75])) = R
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g + 4
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.G0 = g + 16
	m.StepsLeft = b
	return bN
}
func Fn6589(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, b6, b7, b8, b9, ca, s, cb, cc, cd, ce, cf, cg, ch, c, bc int32
	var C, bd, D, E, v, ci, cj, ck, cl, cm, cn, co, d, cp, cq, be int32
	var w, l, cr, cs, bf, bg, p, ar, S, ct, F, bh, as, at, au, cu int32
	var bi, cv, cw, bj, av, cx, T, aw, cy, bk, ax, G, ay, n, o, cz int32
	var U, az, aA, cA, bl, cB, cC, t, cD, cE, bm, bn, bo, cF, cG, V int32
	var W, q, cH, X, cI, cJ, cK, cL, cM, Y, cN, cO, cP, cQ, aB, bp int32
	var bq, br, cR, cS, cT, cU, cV, cW, cX, bs, cY, cZ, aC, c0, Z, aD int32
	var aE, aF, c1, bt, c2, c3, aa, c4, bu, c5, c6, aG, c7, c8, c9, da int32
	var db, dc, ab, dd, de, df, bv, dg, aH, dh, ac, di, ad, dj, dk, dl int32
	var dm, dn, H, do, dp, dq, dr, ds, aI, ae, bw, aJ, bx, dt, du, dv int32
	var dw, dx, dy, dz, aK, dA, by, aL, aM, aN, dB, bz, dC, dD, x, dE int32
	var bA, dF, dG, bB, aO, dH, bC, dI, dJ, bD, bE, bF, dK, dL, dM, dN int32
	var dO, dP, I, dQ, dR, dS, bG, dT, y, dU, z, dV, bH, dW, dX, dY int32
	var dZ, d0, af, d1, d2, d3, d4, aP, aQ, ag, bI, d5, d6, d7, d8, d9 int32
	var ea, eb, bJ, ec, ed, aR, aS, ee, bK, ef, eg, eh, ei, ej, ek, el int32
	var em, en, ah, eo, ep, eq, er, es, et, eu, J, ev, bL, ew, ex, ey int32
	var A, K, L, N, O, P, ez, eA, eB, aT, aU, aV, aW, aX, aY, eC int32
	var eD, ai, eE, aj, eF, eG, eH, eI, eJ, ak, eK, eL, eM, eN, aZ, bM int32
	var bN, bO, eO, eP, eQ, eR, eS, eT, eU, bP, eV, eW, a0, eX, al, a1 int32
	var a2, a3, eY, bQ, eZ, e0, am, e1, bR, e2, e3, a4, e4, e5, e6, e7 int32
	var e8, e9, an, fa, fb, fc, bS, fd, ao, fe, ff, ap, fg, fh, fi, fj int32
	var fk, Q, fl, fm, fn, fo, fp, a5, aq, bT, a6, bU, fq, fr, fs, ft int32
	var fu, fv, fw, a7, fx, bV, a8, a9, ba, fy, bW, fz, fA, B, fB, bX int32
	var fC, fD, bY, bb, fE, bZ, fF, fG, b0, b1, b2, fH, fI, fJ, fK, fL int32
	var fM, R, fN, fO, fP, b3, fQ, b4, b5, fR, e, f, g, h, i, j int32
	var k, fS, fT, fU, fV, fW, fX, u, fY, fZ, f0 int32
	_, _ = ef, ew
	r = 0
	b6 = m.G1
	if b6 == 2 {
		goto l
	}
	c = l0
	bc = r
	C = r
	bd = r
	D = r
	E = r
	v = r
m:
	ci = m.G1
	if ci == 2 {
		goto n
	}
	d = r
o:
	cp = m.G1
	if cp == 0 {
		goto p
	}
	w = bc
	l = bd
q:
	cr = m.G1
	if cr == 0 {
		goto r
	}
	p = w
	ar = C
	S = E
s:
	ct = m.G1
	if ct == 0 {
		goto t
	}
	at = ar
	au = D
u:
	cu = m.G1
	bi = 0
	if base.B2i32(cu == bi)|base.B2i32(d == bi) != 0 {
		goto v
	}
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	bj = at
	av = au
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	G = bj
	ay = av
	n = S
	o = v
A:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	aA = ay
C:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 1) != 0 {
		goto D
	}
E:
	cC = m.G1
	if cC == 0 {
		goto F
	}
	t = aA
G:
	cD = m.G1
	if cD == 0 {
		goto H
	}
	V = c
	W = p
	q = G
I:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
	aH = V
K:
	dh = m.G1
	if dh == 0 {
		goto L
	}
	ac = aH
M:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(d == 3) != 0 {
		goto N
	}
	y = ac
O:
	dU = m.G1
	if dU == 0 {
		goto P
	}
	z = W
Q:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(d == 4) != 0 {
		goto R
	}
S:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
	J = y
U:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(d == 6) != 0 {
		goto V
	}
W:
	ey = m.G1
	if ey == 0 {
		b5 = J
		goto X
	}
	A = J
	K = z
	L = q
	N = t
	O = n
	P = o
b:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(d == 7) != 0 {
		goto Y
	}
Z:
	eB = m.G1
	if eB == 0 {
		goto aa
	}
	aT = A
	aU = K
	aV = L
	aW = N
	aX = O
	aY = P
ab:
	eC = m.G1
	if eC == 0 {
		goto ac
	}
	ai = aT
ad:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 8) != 0 {
		goto ae
	}
	ao = ai
af:
	fe = m.G1
	if fe == 0 {
		goto ag
	}
ah:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 9) != 0 {
		goto ai
	}
	b4 = ao
aj:
	b5 = b4
X:
	fR = m.G1
	if fR == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 28
	ca = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = cb
	bc = ch
	C = cc
	bd = cd
	D = ce
	E = cf
	v = cg
	goto m
a:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = k
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 28
	m.StepsLeft = b
	return 0
n:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	d = co
	goto o
p:
	cq = m.G0
	be = cq - 48
	m.G0 = be
	w = base.B2i32(c == 0)
	l = be
	goto q
r:
	if w != 0 {
		A = c
		K = w
		L = C
		N = D
		O = E
		P = v
		goto b
	}
	if c&3 != 0 {
		A = c
		K = w
		L = C
		N = D
		O = E
		P = v
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if cs&31 != 12 {
		A = c
		K = w
		L = C
		N = D
		O = E
		P = v
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bg = bf & -2
	p = bg
	ar = bg
	S = bf
	goto s
t:
	F = ar
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = base.B2i32(F == 18074828)
	if F == 18074828 {
		bj = F
		av = bh
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(F+52)))
	if as != 0 {
		F = as
		goto al
	}
	at = as
	au = bh
	goto u
v:
	m.StepsLeft = b - 1
	Fn4019(m, p, 18074828)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		e = c
		f = p
		g = at
		h = au
		i = S
		j = v
		k = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	T = c + 20
	aw = S & 1
	if aw != 0 {
		goto am
	}
	cy = *(*int32)(unsafe.Add(a, uint32(T)))
	bk = cy
an:
	ax = *(*int32)(unsafe.Add(a, uint32(bk)))
	if ax == 0 {
		aT = c
		aU = p
		aV = T
		aW = av
		aX = aw
		aY = ax
		goto ab
	}
	G = T
	ay = p
	n = aw
	o = ax
	goto A
am:
	bk = T
	goto an
B:
	U = ay
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 18074828 {
		t = U
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if az != 0 {
		U = az
		goto ao
	}
	aA = az
	goto C
D:
	m.StepsLeft = b - 1
	Fn4019(m, p, 18074828)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cB = m.G1
	if cB == bl {
		e = c
		f = p
		g = G
		h = aA
		i = n
		j = o
		k = bl
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if n != 0 {
		goto ap
	}
	cE = *(*int32)(unsafe.Add(a, uint32(G)))
	bm = cE
aq:
	bn = 4
	bo = bm + bn
	cF = *(*int32)(unsafe.Add(a, uint32(bo)))
	cG = *(*int32)(unsafe.Add(a, uint32(c+bn)))
	V = cG
	W = bo
	q = cF
	goto I
ap:
	bm = G
	goto aq
J:
	X = 0
	cI = m.G1
	if cI == 2 {
		goto ar
	}
	aB = V
	bp = X
	bq = X
	br = X
as:
	cR = m.G1
	if cR == 2 {
		goto at
	}
	bs = X
au:
	cY = m.G1
	if cY == 0 {
		goto av
	}
	Z = aB
	aD = bp
	aE = bq
	aF = br
aw:
	c1 = m.G1
	bt = 0
	if base.B2i32(c1 == bt)|base.B2i32(bs == bt) != 0 {
		goto ax
	}
	aa = Z
ay:
	c4 = m.G1
	if c4 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dg = m.G1
	if dg == 1 {
		e = V
		f = W
		g = q
		h = t
		i = n
		j = o
		k = 2
		goto a
	}
	aH = bv
	goto K
ar:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aB = cN
	bp = cQ
	bq = cO
	br = cP
	goto as
aA:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aD
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	bv = 0
	goto c
at:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	bs = cX
	goto au
av:
	cZ = m.G0
	aC = cZ - 16
	m.G0 = aC
	m.StepsLeft = b - 1
	c0 = Fn6056(m, aB)
	a = m.M
	b = m.StepsLeft
	Z = c0
	aD = aC + 15
	aE = 0
	aF = aC
	goto aw
ax:
	m.StepsLeft = b - 1
	c2 = Fn8430(m, Z, aD, 4644)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aA
	}
	aa = c2
	goto ay
az:
	if aa == 2 {
		aG = aE
		goto d
	}
	bu = aa + 16
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if c5&32 == 0 {
		aG = bu
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	aG = c6
d:
	m.G0 = aF + 16
	bv = aG
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aH
	ac = l + 32
	goto M
N:
	ad = 0
	dj = m.G1
	if dj == 2 {
		goto aB
	}
	aI = 16988841
	ae = ac
	bw = ad
	aJ = ad
	bx = ad
aC:
	dt = m.G1
	if dt == 2 {
		goto aD
	}
	aK = ad
aE:
	dA = m.G1
	if dA == 0 {
		goto aF
	}
	aM = bw
	aN = bx
aG:
	dB = m.G1
	bz = 0
	if base.B2i32(dB == bz)|base.B2i32(aK == bz) != 0 {
		goto aH
	}
	x = aM
aI:
	dE = m.G1
	if dE == 0 {
		goto aJ
	}
	aO = aJ
aK:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aK == 1) != 0 {
		goto aL
	}
aM:
	dJ = m.G1
	if dJ == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dT = m.G1
	if dT == 1 {
		e = ac
		f = W
		g = q
		h = t
		i = n
		j = o
		k = 3
		goto a
	}
	y = bG
	goto O
aB:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 20
	dn = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(H)))
	dp = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aI = do
	ae = ds
	bw = dp
	aJ = dq
	bx = dr
	goto aC
f:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bF
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aI
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aN
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 20
	bG = 0
	goto e
aD:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aK = dz
	goto aE
aF:
	by = m.G0
	aL = by - 16
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = ae
	aM = by
	aN = aL
	goto aG
aH:
	m.StepsLeft = b - 1
	dC = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		bD = aM
		bE = aJ
		bF = 0
		goto f
	}
	x = dC
	goto aI
aJ:
	bA = x + 16
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if dF&32 != 0 {
		goto aO
	}
	bB = bA
aP:
	aO = bB
	goto aK
aO:
	dG = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dG
	goto aP
aL:
	m.StepsLeft = b - 1
	Fn7445(m, x, aO, aI, ae)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dI = m.G1
	if dI == bC {
		bD = x
		bE = aO
		bF = bC
		goto f
	}
	goto aM
aN:
	m.G0 = aN + 16
	bG = x
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = o
	z = l + 16
	goto Q
R:
	bH = 0
	dW = m.G1
	if dW == 2 {
		goto aQ
	}
	aP = y
	aQ = 16894542
	ag = z
	bI = bH
aR:
	d5 = m.G1
	if d5 == 2 {
		goto aS
	}
	bJ = bH
aT:
	ec = m.G1
	if ec == 0 {
		goto aU
	}
	aS = bI
aV:
	ee = m.G1
	bK = 0
	if base.B2i32(ee == bK)|base.B2i32(bJ == bK) != 0 {
		goto aW
	}
aX:
	eh = m.G1
	if eh == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	er = m.G1
	if er == 1 {
		e = y
		f = z
		g = q
		h = t
		i = n
		j = o
		k = 4
		goto a
	}
	goto S
aQ:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(af)))
	d2 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aP = d1
	aQ = d2
	ag = d3
	bI = d4
	goto aR
aZ:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aS
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 16
	goto g
aS:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bJ = eb
	goto aT
aU:
	ed = m.G0
	aR = ed - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = ag
	aS = aR
	goto aV
aW:
	m.StepsLeft = b - 1
	ef = Fn7440(m, aP, aQ, ag)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto aZ
	}
	goto aX
aY:
	m.G0 = aS + 16
	goto g
T:
	m.StepsLeft = b - 1
	et = Fn6608(m, y, q)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		e = y
		f = z
		g = q
		h = t
		i = n
		j = o
		k = 5
		goto a
	}
	J = et
	goto U
V:
	bL = 1
	m.StepsLeft = b - 1
	ew = Fn7565(m, J, 16942009, bL)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == bL {
		e = J
		f = z
		g = q
		h = t
		i = n
		j = o
		k = 6
		goto a
	}
	goto W
Y:
	m.StepsLeft = b - 1
	Fn4020(m, A, 16799999)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		e = A
		f = K
		g = L
		h = N
		i = O
		j = P
		k = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	eD = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	ai = eD
	goto ad
ae:
	aj = 0
	eF = m.G1
	if eF == 2 {
		goto a0
	}
	aZ = ai
	bM = aj
	bN = aj
	bO = aj
a1:
	eO = m.G1
	if eO == 2 {
		goto a2
	}
	bP = aj
a3:
	eV = m.G1
	if eV == 0 {
		goto a4
	}
	al = aZ
	a1 = bM
	a2 = bN
	a3 = bO
a5:
	eY = m.G1
	bQ = 0
	if base.B2i32(eY == bQ)|base.B2i32(bP == bQ) != 0 {
		goto a6
	}
	am = al
a7:
	e1 = m.G1
	if e1 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fd = m.G1
	if fd == 1 {
		e = ai
		f = aU
		g = aV
		h = aW
		i = aX
		j = aY
		k = 8
		goto a
	}
	ao = bS
	goto af
a0:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 16
	eJ = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(ak)))
	eL = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	aZ = eK
	bM = eN
	bN = eL
	bO = eM
	goto a1
a9:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(an))) = al
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a1
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
	bS = 0
	goto h
a2:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bP = eU
	goto a3
a4:
	eW = m.G0
	a0 = eW - 16
	m.G0 = a0
	m.StepsLeft = b - 1
	eX = Fn6056(m, aZ)
	a = m.M
	b = m.StepsLeft
	al = eX
	a1 = a0 + 15
	a2 = 0
	a3 = a0
	goto a5
a6:
	m.StepsLeft = b - 1
	eZ = Fn8430(m, al, a1, 4644)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto a9
	}
	am = eZ
	goto a7
a8:
	if am == 2 {
		a4 = a2
		goto i
	}
	bR = am + 16
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if e2&32 == 0 {
		a4 = bR
		goto i
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bR)))
	a4 = e3
i:
	m.G0 = a3 + 16
	bS = a4
	goto h
ag:
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	goto ah
ai:
	ap = 0
	fg = m.G1
	if fg == 2 {
		goto ba
	}
	a5 = 16941261
	aq = l
	bT = ap
	a6 = ap
	bU = ap
bb:
	fq = m.G1
	if fq == 2 {
		goto bc
	}
	a7 = ap
bd:
	fx = m.G1
	if fx == 0 {
		goto be
	}
	a9 = bT
	ba = bU
bf:
	fy = m.G1
	bW = 0
	if base.B2i32(fy == bW)|base.B2i32(a7 == bW) != 0 {
		goto bg
	}
	B = a9
bh:
	fB = m.G1
	if fB == 0 {
		goto bi
	}
	bb = a6
bj:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(a7 == 1) != 0 {
		goto bk
	}
bl:
	fG = m.G1
	if fG == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fQ = m.G1
	if fQ == 1 {
		e = ao
		f = aU
		g = aV
		h = aW
		i = aX
		j = aY
		k = 9
		goto a
	}
	b4 = b3
	goto aj
ba:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 20
	fk = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(Q)))
	fm = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a5 = fl
	aq = fp
	bT = fm
	a6 = fn
	bU = fo
	goto bb
k:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = b2
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = ba
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 20
	b3 = 0
	goto j
bc:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	a7 = fw
	goto bd
be:
	bV = m.G0
	a8 = bV - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = aq
	a9 = bV
	ba = a8
	goto bf
bg:
	m.StepsLeft = b - 1
	fz = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		b0 = a9
		b1 = a6
		b2 = 0
		goto k
	}
	B = fz
	goto bh
bi:
	bX = B + 16
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if fC&32 != 0 {
		goto bn
	}
	bY = bX
bo:
	bb = bY
	goto bj
bn:
	fD = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = fD
	goto bo
bk:
	m.StepsLeft = b - 1
	Fn7445(m, B, bb, a5, aq)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	fF = m.G1
	if fF == bZ {
		b0 = B
		b1 = bb
		b2 = bZ
		goto k
	}
	goto bl
bm:
	m.G0 = ba + 16
	b3 = B
	goto j
ak:
	m.G0 = l + 48
	m.StepsLeft = b
	return b5
}
func Fn6697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aR, aS, aT, aU, aV, s, aW, aX, aY, aZ, a0, a1, t, f, O int32
	var ae, u, v, a2, a3, a4, a5, a6, a7, a8, d, a9, ba, z, bb, af int32
	var bc, ag, P, bd, be, bf, bg, bh, ah, bi, bj, g, ai, bk, bl, bm int32
	var bn, bo, bp, bq, aj, br, ak, bs, al, Q, bt, R, bu, bv, am, bw int32
	var an, ao, bx, by, ap, aq, bz, bA, bB, bC, bD, bE, bF, ar, bG, bH int32
	var bI, as, bJ, D, bK, bL, at, bM, au, w, bN, E, bO, av, aw, bP int32
	var ax, bQ, F, S, bR, bS, bT, G, H, bU, ay, az, p, h, T, bV int32
	var I, bW, bX, bY, bZ, b0, A, b1, b2, b3, b4, b5, U, V, J, aA int32
	var aB, b6, b7, b8, b9, ca, cb, cc, aC, cd, ce, W, aD, cf, cg, ch int32
	var X, Y, ci, aE, cj, ck, aF, cl, cm, cn, co, cp, cq, cr, B, cs int32
	var ct, cu, aG, cv, c, cw, aH, cx, aI, cy, aJ, e, Z, cz, cA, cB int32
	var q, cC, cD, cE, cF, K, cG, aa, ab, cH, cI, ac, cJ, aK, aL, r int32
	var cK, cL, cM, x, cN, cO, cP, L, cQ, cR, cS, N, cT, cU, aM, aN int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, ad, c3, c4, c5, c6, c7, c8, c9 int32
	var da, aO, db, dc, dd, de, df, dg, dh, aP, di, dj, dk, dl, dm, dn int32
	var do, dp, i, j, k, l, n, o, dq, dr, ds, dt, du, dv, y, dw int32
	var dx, dy int32
	var aQ int64
	C = 0
	aR = m.G1
	if aR == 2 {
		goto i
	}
	t = l0
	f = l1
	O = l2
	ae = C
	u = C
	v = C
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	d = C
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	z = ae
n:
	bb = m.G1
	if z != 0 {
		goto o
	}
	af = 1
p:
	if af != 0 {
		goto q
	}
	w = t
r:
	bN = m.G1
	if bN != 0 {
		goto s
	}
	E = base.B2i32(f == 0)
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
	F = w
	S = E
v:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	bT = m.G1
	if bT == 0 {
		goto y
	}
	G = F
	H = S
b:
	bU = m.G1
	if bU == 0 {
		goto z
	}
	az = f
A:
	p = G
	h = az
	T = H
B:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	c = u
D:
	cw = m.G1
	if cw == 0 {
		goto E
	}
	e = T
	Z = v
F:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	cB = m.G1
	if cB == 0 {
		goto I
	}
	q = Z
J:
	cC = m.G1
	if cC == 0 {
		goto K
	}
L:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
c:
	cF = m.G1
	if cF == 0 {
		goto N
	}
	K = p
O:
	cG = m.G1
	if cG == 0 {
		goto P
	}
	ab = K
Q:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 6) != 0 {
		goto R
	}
S:
	ac = ab
e:
	cJ = m.G1
	if cJ == 0 {
		goto T
	}
	r = ac
U:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 7) != 0 {
		goto V
	}
	x = h
W:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(d == 8) != 0 {
		goto X
	}
	L = e
Y:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 9) != 0 {
		goto Z
	}
	N = x
aa:
	cT = m.G1
	cU = m.G1
	if cU != 0 {
		goto ab
	}
	aM = base.B2i32(L&-3 == 0)
ac:
	if aM != 0 {
		goto ad
	}
	aN = 1
ae:
	if aN != 0 {
		goto af
	}
ag:
	dp = m.G1
	if dp == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 24
	aV = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = aW
	f = a1
	O = aX
	ae = aY
	u = aZ
	v = a0
	goto j
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = o
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 24
	m.StepsLeft = b
	return 0
k:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	d = a8
	goto l
m:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	z = ba & 1
	goto n
o:
	af = bb
	goto p
q:
	bc = m.G1
	ag = 0
	if base.B2i32(bc == ag)|base.B2i32(d == ag) != 0 {
		goto ai
	}
	D = t
aj:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(d == 1) != 0 {
		goto ak
	}
	au = D
al:
	w = au
	goto r
ai:
	P = 0
	bd = m.G1
	if bd == 2 {
		goto am
	}
	g = t
	ai = P
an:
	bk = m.G1
	if bk == 2 {
		goto ao
	}
	aj = P
ap:
	br = m.G1
	if br == 0 {
		goto aq
	}
	al = P
	Q = ai
ar:
	bt = m.G1
	if bt == 0 {
		goto as
	}
at:
	bw = m.G1
	an = 0
	if base.B2i32(bw == an)|base.B2i32(aj == an) != 0 {
		goto au
	}
	ap = g
av:
	aq = ap
aw:
	bz = m.G1
	if bz == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = m.G1
	if bJ == 1 {
		i = t
		j = f
		k = z
		l = u
		n = v
		o = 0
		goto a
	}
	D = as
	goto aj
am:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)))
	bj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g = bi
	ai = bj
	goto an
ay:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = g
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = Q
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	as = 0
	goto f
ao:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	aj = bq
	goto ap
aq:
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	bs = *(*int32)(unsafe.Add(a, uint32(g+4)))
	al = base.B2i32(ak != bs)
	Q = ak
	goto ar
as:
	if al != 0 {
		goto g
	}
	if g == 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R&31 != 26 {
		goto d
	}
	if R&127002 != 53274 {
		am = R
		goto az
	}
d:
	bu = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bu&67633150 != 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	am = bv
az:
	if am&2048 != 0 {
		aq = g
		goto aw
	}
g:
	goto at
au:
	ao = 1
	m.StepsLeft = b - 1
	bx = Fn7532(m, Q, g, ao)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == ao {
		goto ay
	}
	ap = bx
	goto av
ax:
	as = aq
	goto f
ak:
	m.StepsLeft = b - 1
	bL = Fn7526(m, D)
	a = m.M
	b = m.StepsLeft
	at = 1
	bM = m.G1
	if bM == at {
		i = D
		j = f
		k = z
		l = u
		n = v
		o = at
		goto a
	}
	au = bL
	goto al
s:
	E = z
	goto t
u:
	if E != 0 {
		G = w
		H = E
		goto b
	}
	av = f & 3
	if av != 0 {
		G = w
		H = av
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	bP = base.B2i32(aw&31 != 3)
	if aw&31 != 3 {
		G = w
		H = bP
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(f+80)))
	ax = base.B2i32(aQ == 0)
	if aQ == 0 {
		p = w
		h = f
		T = ax
		goto B
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[85]))
	F = bQ
	S = ax
	goto v
w:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16821744, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		i = F
		j = f
		k = S
		l = u
		n = v
		o = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if f&-3 != 0 {
		goto aA
	}
	ay = 0
aB:
	az = ay
	goto A
aA:
	ay = 6
	goto aB
C:
	I = 0
	bW = m.G1
	if bW == 2 {
		goto aC
	}
	U = I
	V = 28
	J = 18075296
	aA = I
	aB = I
aD:
	b6 = m.G1
	if b6 == 2 {
		goto aE
	}
	aC = I
aF:
	cd = m.G1
	if cd == 0 {
		goto aG
	}
	X = aA
	Y = aB
aH:
	ci = m.G1
	aE = 0
	if base.B2i32(ci == aE)|base.B2i32(aC == aE) != 0 {
		goto aI
	}
	aF = J
aJ:
	cl = m.G1
	if cl == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cv = m.G1
	if cv == 1 {
		i = p
		j = h
		k = T
		l = u
		n = v
		o = 3
		goto a
	}
	c = aG
	goto D
aC:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	U = b1
	V = b2
	J = b3
	aA = b5
	aB = b4
	goto aD
aL:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(B))) = U
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = X
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	aG = 0
	goto h
aE:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aC = cc
	goto aF
aG:
	ce = m.G0
	W = ce - 16
	m.G0 = W
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aD
	cf = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+12)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+328)))
	X = ch
	Y = W
	goto aH
aI:
	m.StepsLeft = b - 1
	cj = Fn4474(m, X, U, V, J)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto aL
	}
	aF = cj
	goto aJ
aK:
	m.G0 = Y + 16
	aG = aF
	goto h
E:
	aH = c + 20
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	aI = cx & 1
	if aI != 0 {
		goto aM
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = cy
aN:
	e = aJ
	Z = aI
	goto F
aM:
	aJ = aH
	goto aN
G:
	m.StepsLeft = b - 1
	Fn6630(m, c)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		i = p
		j = h
		k = e
		l = c
		n = Z
		o = 4
		goto a
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = p
	q = base.B2i32(p == 0)
	goto J
K:
	if q != 0 {
		goto c
	}
	if p&3 != 0 {
		goto c
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn4467(m, c, p)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		i = p
		j = h
		k = e
		l = c
		n = q
		o = 5
		goto a
	}
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = h
	K = base.B2i32(h == 0)
	goto O
P:
	if K != 0 {
		ac = K
		goto e
	}
	aa = h & 2
	if aa != 0 {
		ac = aa
		goto e
	}
	ab = aa
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4467(m, c, h)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		i = ab
		j = h
		k = e
		l = c
		n = q
		o = 6
		goto a
	}
	goto S
T:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(e+24))) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(e+8))) = uint8(aK)
	if O != 0 {
		goto aO
	}
	aL = 3738
aP:
	r = aL
	goto U
aO:
	aL = 3737
	goto aP
V:
	m.StepsLeft = b - 1
	cL = Fn6692(m, c, e, r)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = r
		j = h
		k = e
		l = c
		n = q
		o = 7
		goto a
	}
	x = cL
	goto W
X:
	m.StepsLeft = b - 1
	cO = Fn3080(m, x)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		i = r
		j = x
		k = e
		l = c
		n = q
		o = 8
		goto a
	}
	L = cO
	goto Y
Z:
	m.StepsLeft = b - 1
	cR = Fn3080(m, x)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		i = r
		j = x
		k = L
		l = c
		n = q
		o = 9
		goto a
	}
	N = cR
	goto aa
ab:
	aM = r
	goto ac
ad:
	aN = cT
	goto ae
af:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(d == 10) != 0 {
		goto aQ
	}
aR:
	do = m.G1
	if do == 0 {
		goto aS
	}
	goto ag
aQ:
	cW = m.G1
	if cW == 2 {
		goto aT
	}
	ad = N
aU:
	c3 = m.G1
	c4 = m.G1
	if c4 == 2 {
		goto aV
	}
	aO = 0
aW:
	if base.B2i32(c3 == 0)|base.B2i32(aO == 0) != 0 {
		goto aX
	}
aY:
	dc = m.G1
	if dc == 0 {
		goto aZ
	}
a0:
	dn = m.G1
	if dn == 1 {
		i = r
		j = N
		k = L
		l = c
		n = q
		o = 10
		goto a
	}
	goto aR
aT:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	ad = c2
	goto aU
a1:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + aP
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = ad
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + aP
	goto a0
aV:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aO = da
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4134(m, ad, 6, 10)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto a1
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b
	return N
}
func Fn7123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a7, a8, a9, ba, bb, d, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, h, q, c, ay, R, S, T, U, az, V, W, X, bo int32
	var bp, bq, br, bs, bt, bu, w, bv, x, Y, bw, aA, aB, i, aC, r int32
	var Z, y, bx, by, z, bz, aD, bA, bB, j, bC, aE, bD, aF, aG, A int32
	var B, aa, C, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, o, bE, aR int32
	var D, E, F, aS, aT, G, H, n, bF, aU, ab, s, bG, ac, bH, aV int32
	var aW, f, aX, aY, k, bI, aZ, bJ, bK, I, J, bL, bM, a0, bN, t int32
	var bO, bP, ad, bQ, ae, bR, a1, bS, af, u, bT, bU, K, bV, bW, bX int32
	var l, bY, a2, a3, a4, a5, v, p, bZ, L, a6, ag, ah, b0, ai, N int32
	var aj, b1, b2, ak, al, am, b3, b4, O, P, Q, b5, an, b6, b7, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, b8, b9, ca, cb, cc, cd, e int32
	var ce, cf, cg int32
	g = 0
	a7 = m.G1
	if a7 == 2 {
		goto f
	}
	h = l0
	q = l1
	c = l2
	ay = g
	R = g
	S = g
	T = g
	U = g
	az = g
	V = g
	W = g
	X = g
g:
	bo = m.G1
	if bo == 2 {
		goto h
	}
	w = g
i:
	bv = m.G1
	if bv == 0 {
		goto j
	}
	x = ay
	Y = az
k:
	bw = m.G1
	if bw == 0 {
		goto l
	}
	aA = x
	aB = Y
m:
	i = aA
	aC = R
	r = S
	Z = T
	y = aB
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = m.G1
	if bx == 0 {
		goto o
	}
	z = aC
p:
	bz = m.G1
	aD = 0
	if base.B2i32(bz == aD)|base.B2i32(w == aD) != 0 {
		goto q
	}
	j = Z
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	aI = i
	aJ = z
	aK = r
	aL = j
	aM = y
t:
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
	o = aM
u:
	bE = m.G1
	if bE == 0 {
		goto v
	}
	aR = U
	D = V
	E = W
	F = X
w:
	aS = aN
	aT = aO
	G = aP
	H = aQ
	n = aR
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = m.G1
	if bF == 0 {
		goto y
	}
	ab = aS
	s = aT
z:
	bG = m.G1
	if bG == 0 {
		goto A
	}
	ac = ab
B:
	bH = m.G1
	if bH == 0 {
		goto C
	}
	aV = ac
	aW = H
D:
	f = aV
	aX = s
	aY = G
	k = aW
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if bI == 0 {
		goto F
	}
	I = aX
	J = aY
G:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(w == 1) != 0 {
		goto H
	}
	t = I
I:
	bO = m.G1
	if bO == 0 {
		goto J
	}
	af = t
	u = J
K:
	bT = m.G1
	if bT == 0 {
		goto L
	}
	K = af
M:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(w == 2) != 0 {
		goto N
	}
	l = u
O:
	bY = m.G1
	if bY == 0 {
		goto P
	}
	a4 = K
	a5 = l
Q:
	v = a4
	p = a5
a:
	bZ = m.G1
	if bZ == 0 {
		goto R
	}
	ag = v
	ah = k
S:
	b0 = m.G1
	if b0 == 0 {
		ak = ag
		al = p
		am = ah
		goto d
	}
	ai = ag
	N = p
	aj = ah
T:
	b1 = m.G1
	if b1 == 0 {
		goto U
	}
V:
	ak = ai
	al = N
	am = aj
d:
	b3 = m.G1
	if b3 == 0 {
		goto W
	}
	O = ak
	P = al
	Q = am
b:
	b5 = m.G1
	if b5 == 0 {
		goto X
	}
Y:
	b7 = m.G1
	if b7 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 48
	bb = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = bc
	q = bn
	c = bd
	ay = be
	R = bf
	S = bg
	T = bh
	U = bi
	az = bj
	V = bk
	W = bl
	X = bm
	goto g
c:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ax
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aw
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 48
	m.StepsLeft = b
	return 0
h:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	w = bu
	goto i
j:
	x = base.B2i32(uint32(c) <= uint32(q))
	Y = 0
	goto k
l:
	if x != 0 {
		aN = x
		aO = R
		aP = S
		aQ = T
		o = Y
		goto u
	}
	aA = q
	aB = 0
	goto m
o:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	z = by
	goto p
q:
	m.StepsLeft = b - 1
	bA = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, i, c, h)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		ao = i
		ap = z
		aq = r
		ar = Z
		as = U
		at = y
		au = V
		av = W
		aw = X
		ax = 0
		goto c
	}
	j = bA
	goto r
s:
	aE = y + 1
	if 0 < j {
		goto aa
	}
	aG = base.B2i32(-2 < j)
	if -2 < j {
		A = r
		B = aG
		aa = 1
		goto e
	}
	A = r
	B = aG
	aa = c - i
e:
	C = aa + i
	aH = base.B2i32(uint32(C) < uint32(c))
	if uint32(C) < uint32(c) {
		i = C
		aC = aH
		r = A
		Z = B
		y = aE
		goto n
	}
	aI = C
	aJ = aH
	aK = A
	aL = B
	aM = aE
	goto t
aa:
	bD = base.B2i32(uint32(c) < uint32(i+j))
	if uint32(c) < uint32(i+j) {
		goto ab
	}
	aF = j
ac:
	A = bD
	B = j
	aa = aF
	goto e
ab:
	aF = c - i
	goto ac
v:
	aR = 18078432
	D = h + 20
	E = h + 12
	F = h + 8
	goto w
y:
	aU = int32(*(*int16)(unsafe.Add(a, uint32(n))))
	ab = aU
	s = base.B2i32(o != aU)
	goto z
A:
	if s != 0 {
		O = s
		P = G
		Q = H
		goto b
	}
	ac = base.B2i32(ab <= 0)
	goto B
C:
	if ac != 0 {
		ak = s
		al = G
		am = H
		goto d
	}
	aV = q
	aW = 0
	goto D
F:
	aZ = k + n
	bJ = base.B2i32(uint32(c) <= uint32(f))
	if uint32(c) <= uint32(f) {
		ai = bJ
		N = aZ
		aj = k
		goto T
	}
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	I = bK
	J = aZ
	goto G
H:
	m.StepsLeft = b - 1
	bM = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, c, h)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bN = m.G1
	if bN == a0 {
		ao = f
		ap = I
		aq = J
		ar = k
		as = n
		at = o
		au = D
		av = E
		aw = F
		ax = a0
		goto c
	}
	t = bM
	goto I
J:
	if uint32(t) <= 127 {
		goto ad
	}
	ad = t
ae:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[86]))))
	bR = base.B2i32(ad != ae)
	if ad != ae {
		O = bR
		P = ae
		Q = k
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	af = a1
	u = base.B2i32(a1 == bS)
	goto K
ad:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[86]))))
	ad = bP
	goto ae
L:
	if u != 0 {
		v = af
		p = u
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	K = bU
	goto M
N:
	m.StepsLeft = b - 1
	bW = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, f, c, h)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		ao = f
		ap = K
		aq = u
		ar = k
		as = n
		at = o
		au = D
		av = E
		aw = F
		ax = 2
		goto c
	}
	l = bW
	goto O
P:
	if 0 < l {
		goto af
	}
	a3 = base.B2i32(-2 < l)
	if -2 < l {
		v = 1
		p = a3
		goto a
	}
	a4 = c - f
	a5 = a3
	goto Q
af:
	if uint32(c) < uint32(f+l) {
		goto ag
	}
	a2 = l
ah:
	v = a2
	p = l
	goto a
ag:
	a2 = c - f
	goto ah
R:
	L = k + 1
	a6 = base.B2i32(o != L)
	if o != L {
		f = f + v
		aX = a6
		aY = p
		k = L
		goto E
	}
	ag = a6
	ah = L
	goto S
U:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	if b2 != 0 {
		O = ai
		P = N
		Q = aj
		goto b
	}
	goto V
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	m.StepsLeft = b
	return b4
X:
	an = n + 12
	b6 = base.B2i32(uint32(an) < 18078600)
	if uint32(an) < 18078600 {
		aS = b6
		aT = O
		G = P
		H = Q
		n = an
		goto x
	}
	goto Y
Z:
	m.StepsLeft = b
	return -223
}
func Fn7359(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cj, ck, cl, cm, cn, y, co, cp, cq, cr, cs, ct, cu, cv, c int32
	var E, ba, F, ax, G, H, z, cw, cx, cy, cz, cA, cB, cC, g, cD int32
	var cE, Z, cF, bb, bc, cG, cH, cI, cJ, cK, bd, cL, cM, L, C, cN int32
	var cO, cP, cQ, cR, cS, cT, ay, cU, cV, cW, be, bf, cX, bg, cY, cZ int32
	var az, c0, aa, c1, bh, bi, bj, bk, aA, c2, c3, bl, c4, bm, c5, bn int32
	var bo, bp, c6, c7, c8, c9, da, db, bq, dc, dd, de, aB, df, d, dg int32
	var I, dh, di, dj, br, bs, aC, ab, N, h, dk, O, bt, aD, aE, aF int32
	var dl, bu, dm, dn, bv, aG, do, ac, dp, bw, bx, dq, by, bz, P, e int32
	var aH, t, u, dr, ad, aI, aJ, ds, dt, du, D, dv, dw, bA, dx, Q int32
	var dy, bB, dz, aK, dA, dB, dC, dD, dE, aL, dF, dG, dH, aM, bC, aN int32
	var dI, dJ, dK, dL, dM, dN, dO, aO, dP, dQ, ae, dR, bD, dS, dT, v int32
	var dU, dV, aP, dW, dX, bE, dY, dZ, d0, bF, bG, bH, d1, d2, d3, d4 int32
	var d5, d6, aQ, d7, d8, d9, bI, ea, aR, eb, aS, ec, af, ed, ee, ef int32
	var eg, eh, ag, ei, ej, ek, el, f, bJ, aT, R, em, en, eo, ep, eq int32
	var er, es, ah, et, ai, eu, ev, bK, aj, ak, ew, bL, ex, ey, w, ez int32
	var al, eA, eB, bM, am, an, eC, eD, bN, eE, bO, eF, eG, bP, bQ, bR int32
	var bS, bT, eH, bU, bV, bW, bX, eI, eJ, aU, eK, eL, eM, aV, aW, aX int32
	var aY, aZ, eN, eO, eP, eQ, eR, eS, ao, eT, eU, eV, bY, eW, bZ, A int32
	var eX, ap, eY, eZ, e0, e1, e2, a0, e3, e4, e5, i, J, b0, e6, e7 int32
	var e8, e9, fa, fb, fc, aq, fd, S, fe, ff, ar, as, b1, b2, fg, b3 int32
	var fh, fi, fj, b4, a1, fk, at, fl, fm, b5, fn, fo, au, fp, fq, fr int32
	var a2, a3, fs, ft, fu, fv, fw, fx, a4, fy, fz, fA, fB, fC, fD, b6 int32
	var b7, fE, fF, fG, fH, fI, fJ, fK, fL, a5, fM, fN, fO, av, a6, aw int32
	var fP, fQ, fR, fS, fT, fU, fV, a7, fW, b8, fX, fY, fZ, b9, f0, f1 int32
	var ca, f2, f3, f4, f5, f6, f7, a8, f8, f9, ga, cb, gb, cc, gc, K int32
	var T, U, V, W, X, Y, gd, ge, gf, a9, cd, ce, cf, cg, ch, ci int32
	var gg, gh, gi, j, k, l, n, o, p, q, r, s, gj, gk, gl, gm int32
	var gn, gp, B, gq, gr, gs int32
	_, _ = dX, fZ
	x = 0
	cj = m.G1
	if cj == 2 {
		goto p
	}
	c = l0
	E = x
	ba = x
	F = x
	ax = x
	G = x
	H = x
	z = x
q:
	cw = m.G1
	if cw == 2 {
		goto r
	}
	g = x
s:
	cD = m.G1
	if cD == 0 {
		goto t
	}
	Z = ba
u:
	cF = m.G1
	bb = 0
	if base.B2i32(cF == bb)|base.B2i32(g == bb) != 0 {
		goto v
	}
	d = ax
w:
	dg = m.G1
	if dg != 0 {
		goto x
	}
	I = base.B2i32(c == 0)
y:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	aC = E
	ab = I
	N = F
	h = H
A:
	dk = m.G1
	if dk == 0 {
		goto B
	}
	aE = aC
	aF = G
C:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	dn = m.G1
	if dn == 0 {
		goto F
	}
	bv = aE
	aG = aF
G:
	do = m.G1
	if do == 0 {
		goto H
	}
	P = bv
	e = ab
	aH = N
	t = aG
	u = z
I:
	dr = m.G1
	if dr == 0 {
		goto J
	}
	aJ = aH
K:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
M:
	du = m.G1
	if du == 0 {
		goto N
	}
	D = aJ
O:
	dv = m.G1
	if dv == 0 {
		goto P
	}
	Q = P
Q:
	dy = m.G1
	if Q != 0 {
		goto R
	}
	bB = 1
S:
	if bB != 0 {
		goto T
	}
	aS = Q
U:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
	bZ = aS
W:
	A = bZ
X:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
Z:
	fC = m.G1
	fD = m.G1
	if fD != 0 {
		goto aa
	}
	b6 = base.B2i32(e == 0)
ab:
	if b6 != 0 {
		goto ac
	}
	b7 = 1
ad:
	if b7 != 0 {
		goto ae
	}
af:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
	cc = c
ah:
	gc = m.G1
	if gc == 0 {
		goto ai
	}
	K = cc
	T = A
	U = e
	V = D
	W = t
	X = h
	Y = u
b:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(g == 8) != 0 {
		goto aj
	}
ak:
	gf = m.G1
	if gf == 0 {
		goto al
	}
	a9 = K
	cd = T
	ce = U
	cf = V
	cg = W
	ch = X
	ci = Y
am:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
ao:
	gi = m.G1
	if gi == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 32
	cn = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	cp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(y)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = co
	E = cv
	ba = cp
	F = cq
	ax = cr
	G = cs
	H = ct
	z = cu
	goto q
a:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = s
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = r
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 32
	m.StepsLeft = b
	return 0
r:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	g = cC
	goto s
t:
	cE = *(*int32)(unsafe.Add(a, _consts[87]))
	Z = cE
	goto u
v:
	bc = 0
	cG = m.G1
	if cG == 2 {
		goto aq
	}
	L = Z
	C = 1
ar:
	cN = m.G1
	if cN == 2 {
		goto as
	}
	ay = bc
at:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto au
	}
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	be = base.B2i32(uint32(C) <= uint32(cW))
av:
	if be != 0 {
		goto aw
	}
	bf = 1
ax:
	if bf != 0 {
		goto ay
	}
	aa = L
az:
	c1 = m.G1
	if c1 == 0 {
		goto aA
	}
	aA = C
aB:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(ay == 1) != 0 {
		goto aC
	}
	bm = aa
aD:
	c5 = m.G1
	if c5 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	df = m.G1
	if df == 1 {
		j = c
		k = E
		l = Z
		n = F
		o = ax
		p = G
		q = H
		r = z
		s = 0
		goto a
	}
	d = aB
	goto w
aq:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 8
	cK = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(bd)))
	cM = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	L = cL
	C = cM
	goto ar
h:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = bp
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bn
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bo
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	aB = 0
	goto c
as:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	ay = cT
	goto at
au:
	be = bc
	goto av
aw:
	bf = cU
	goto ax
ay:
	cX = m.G1
	bg = 0
	if base.B2i32(cX == bg)|base.B2i32(ay == bg) != 0 {
		goto aF
	}
	az = L
aG:
	c0 = m.G1
	if c0 == 0 {
		goto aH
	}
	aa = az
	goto az
aF:
	m.StepsLeft = b - 1
	cY = Fn4465(m, L, C)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		bn = L
		bo = C
		bp = 0
		goto h
	}
	az = cY
	goto aG
aH:
	aB = az
	goto c
aA:
	bh = 4
	bi = C << 2
	if uint32(bi) <= uint32(bh) {
		goto aI
	}
	bj = bi
aJ:
	if 126 <= uint32(C) {
		goto aK
	}
	bk = bj + 12
aL:
	aA = bk
	goto aB
aI:
	bj = bh
	goto aJ
aK:
	bk = 16
	goto aL
aC:
	m.StepsLeft = b - 1
	c3 = Fn4466(m, aa, 0, aA)
	a = m.M
	b = m.StepsLeft
	bl = 1
	c4 = m.G1
	if c4 == bl {
		bn = aa
		bo = aA
		bp = bl
		goto h
	}
	bm = c3
	goto aD
aE:
	aB = bm
	goto c
x:
	I = Z
	goto y
z:
	if I != 0 {
		K = c
		T = E
		U = I
		V = F
		W = G
		X = H
		Y = z
		goto b
	}
	if c&3 != 0 {
		K = c
		T = E
		U = I
		V = F
		W = G
		X = H
		Y = z
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if di&31 != 12 {
		K = c
		T = E
		U = I
		V = F
		W = G
		X = H
		Y = z
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, _consts[89]))
	br = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bs = br & -2
	aC = bs
	ab = bs
	N = br
	h = dj
	goto A
B:
	O = aC
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = base.B2i32(O == 18081180)
	if O == 18081180 {
		bv = O
		aG = bt
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if aD != 0 {
		O = aD
		goto aM
	}
	aE = aD
	aF = bt
	goto C
D:
	m.StepsLeft = b - 1
	Fn4019(m, ab, 18081180)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dm = m.G1
	if dm == bu {
		j = c
		k = aE
		l = ab
		n = N
		o = d
		p = aF
		q = h
		r = z
		s = bu
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ac = c + 20
	if N&1 != 0 {
		goto aN
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ac)))
	bw = dp
aO:
	bx = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if dq&31 != 12 {
		a9 = c
		cd = ac
		ce = bx
		cf = N
		cg = aG
		ch = h
		ci = z
		goto am
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bz = by & -2
	P = ac
	e = bx
	aH = bz
	t = bz
	u = by
	goto I
aN:
	bw = ac
	goto aO
J:
	ad = aH
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 18081180 {
		D = ad
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if aI != 0 {
		ad = aI
		goto aP
	}
	aJ = aI
	goto K
L:
	m.StepsLeft = b - 1
	Fn4019(m, t, 18081180)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = c
		k = P
		l = e
		n = aJ
		o = d
		p = t
		q = h
		r = u
		s = 2
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if u&1 != 0 {
		goto aQ
	}
	dw = *(*int32)(unsafe.Add(a, uint32(P)))
	bA = dw
aR:
	dx = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	Q = base.B2i32(dx != 18081244)
	goto Q
aQ:
	bA = P
	goto aR
R:
	bB = dy
	goto S
T:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(g == 3) != 0 {
		goto aS
	}
	aR = Q
aT:
	eb = m.G1
	if eb == 0 {
		A = aR
		goto X
	}
	aS = aR
	goto U
aS:
	aK = 0
	dA = m.G1
	if dA == 2 {
		goto aU
	}
	aM = e
	bC = aK
	aN = aK
aV:
	dI = m.G1
	if dI == 2 {
		goto aW
	}
	aO = aK
aX:
	dP = m.G1
	if dP == 0 {
		goto aY
	}
	ae = bC
aZ:
	dR = m.G1
	bD = 0
	if base.B2i32(dR == bD)|base.B2i32(aO == bD) != 0 {
		goto a0
	}
	v = ae
a1:
	dU = m.G1
	if dU == 0 {
		goto a2
	}
	aP = aN
a3:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aO == 1) != 0 {
		goto a4
	}
a5:
	dZ = m.G1
	if dZ == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ea = m.G1
	if ea == 1 {
		j = c
		k = Q
		l = e
		n = D
		o = d
		p = t
		q = h
		r = u
		s = 3
		goto a
	}
	aR = bI
	goto aT
aU:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(aL)))
	dG = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aM = dF
	bC = dH
	aN = dG
	goto aV
j:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bH
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aM
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bG
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	bI = 0
	goto i
aW:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aO = dO
	goto aX
aY:
	dQ = *(*int32)(unsafe.Add(a, _consts[28]))
	ae = dQ
	goto aZ
a0:
	m.StepsLeft = b - 1
	dS = Fn4463(m, ae, 8, 40)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bF = ae
		bG = aN
		bH = 0
		goto j
	}
	v = dS
	goto a1
a2:
	*(*int64)(unsafe.Add(a, uint32(v+12))) = 2
	dV = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = dV | 16777216
	aP = v + 16
	goto a3
a4:
	m.StepsLeft = b - 1
	dX = Fn7450(m, aP, 17968592, aM)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dY = m.G1
	if dY == bE {
		bF = v
		bG = aP
		bH = bE
		goto j
	}
	goto a5
a6:
	d0 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d0 | 32768
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	bI = v
	goto i
V:
	af = 0
	ed = m.G1
	if ed == 2 {
		goto a7
	}
	f = e
	bJ = af
	aT = af
	R = af
a8:
	em = m.G1
	if em == 2 {
		goto a9
	}
	ah = af
ba:
	et = m.G1
	if et != 0 {
		goto bb
	}
	ai = base.B2i32(f < 0)
bc:
	eu = m.G1
	if eu == 0 {
		goto bd
	}
	aj = ai
	ak = aT
be:
	ew = m.G1
	bL = 0
	if base.B2i32(ew == bL)|base.B2i32(ah == bL) != 0 {
		goto bf
	}
	w = aj
bg:
	ez = m.G1
	if ez == 0 {
		goto bh
	}
	al = ak
bi:
	eA = m.G1
	if eA == 0 {
		goto bj
	}
	am = al
	an = R
bk:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(ah == 1) != 0 {
		goto bl
	}
	bO = f
bm:
	eF = m.G1
	if eF == 0 {
		goto bn
	}
	bQ = bO
bo:
	bR = bQ
	bS = am
	bT = an
bp:
	eH = m.G1
	if eH == 0 {
		goto bq
	}
	bU = bR
	bV = w
	bW = bS
	bX = bT
br:
	eI = m.G1
	if eI == 0 {
		goto bs
	}
	aU = bU
bt:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(ah == 2) != 0 {
		goto bu
	}
bv:
	eM = m.G1
	if eM == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eW = m.G1
	if eW == 1 {
		j = c
		k = aS
		l = e
		n = D
		o = d
		p = t
		q = h
		r = u
		s = 4
		goto a
	}
	bZ = bY
	goto W
a7:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 16
	eh = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(ag)))
	ej = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	el = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	f = ei
	bJ = el
	aT = ej
	R = ek
	goto a8
d:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = aZ
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aV
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aY
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 16
	bY = 0
	goto k
a9:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	ah = es
	goto ba
bb:
	ai = bJ
	goto bc
bd:
	if ai != 0 {
		bU = f
		bV = ai
		bW = aT
		bX = R
		goto br
	}
	ev = *(*int32)(unsafe.Add(a, _consts[28]))
	if 4 < uint32(f) {
		goto l
	}
	if uint32(f) <= 2 {
		goto l
	}
	bK = f<<3 + 20
bx:
	aj = ev
	ak = bK
	goto be
l:
	bK = 40
	goto bx
bf:
	m.StepsLeft = b - 1
	ex = Fn4463(m, aj, 8, ak)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		aV = f
		aW = aj
		aX = ak
		aY = R
		aZ = 0
		goto d
	}
	w = ex
	goto bg
bh:
	*(*int64)(unsafe.Add(a, uint32(w+12))) = 2
	al = base.B2i32(uint32(f) < 5)
	goto bi
bj:
	if al != 0 {
		bR = f
		bS = al
		bT = R
		goto bp
	}
	eB = *(*int32)(unsafe.Add(a, uint32(w)))
	if eB&16777216 != 0 {
		goto by
	}
	bM = 17968704
bz:
	am = w + 16
	an = bM
	goto bk
by:
	bM = 17968592
	goto bz
bl:
	m.StepsLeft = b - 1
	eD = Fn7450(m, am, an, f)
	a = m.M
	b = m.StepsLeft
	bN = 1
	eE = m.G1
	if eE == bN {
		aV = f
		aW = w
		aX = am
		aY = an
		aZ = bN
		goto d
	}
	bO = eD
	goto bm
bn:
	eG = *(*int32)(unsafe.Add(a, uint32(w)))
	bP = eG | 32768
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	bQ = bP
	goto bo
bq:
	bY = w
	goto k
bs:
	eJ = *(*int32)(unsafe.Add(a, _consts[8]))
	aU = eJ
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn3993(m, aU, 16966559, 0)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		aV = aU
		aW = bV
		aX = bW
		aY = bX
		aZ = 2
		goto d
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ap = 0
	eY = m.G1
	if eY == 2 {
		goto bA
	}
	i = A
	J = ap
	b0 = ap
bB:
	e6 = m.G1
	if e6 == 2 {
		goto bC
	}
	aq = ap
bD:
	fd = m.G1
	if fd != 0 {
		goto bE
	}
	S = base.B2i32(i == 0)
bF:
	fe = m.G1
	ff = m.G1
	if ff != 0 {
		goto bG
	}
	if S != 0 {
		au = S
		goto e
	}
	if i&3 != 0 {
		au = S
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if ar&2048 != 0 {
		au = ar
		goto e
	}
	as = ar
	b1 = base.B2i32(ar&16415 != 16389)
bH:
	if b1 != 0 {
		goto bI
	}
	b2 = 1
bJ:
	if b2 != 0 {
		goto bK
	}
	a1 = as
bL:
	fk = m.G1
	if fk == 0 {
		goto bM
	}
	at = a1
bN:
	fl = m.G1
	if fl == 0 {
		goto bO
	}
bP:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(aq == 1) != 0 {
		goto bQ
	}
f:
	fo = m.G1
	if fo == 0 {
		goto m
	}
	au = at
e:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(aq == 2) != 0 {
		goto bR
	}
bS:
	fr = m.G1
	if fr == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fB = m.G1
	if fB == 1 {
		j = c
		k = A
		l = e
		n = D
		o = d
		p = t
		q = h
		r = u
		s = 5
		goto a
	}
	goto Z
bA:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 12
	e2 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	e4 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	i = e3
	J = e4
	b0 = e5
	goto bB
g:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = a3
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = i
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a2
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 12
	goto m
bC:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	aq = fc
	goto bD
bE:
	S = b0
	goto bF
bG:
	as = S
	b1 = ap
	goto bH
bI:
	b2 = fe
	goto bJ
bK:
	fg = m.G1
	b3 = 0
	if base.B2i32(fg == b3)|base.B2i32(aq == b3) != 0 {
		goto bU
	}
bV:
	fi = m.G1
	if fi != 0 {
		goto bW
	}
	fj = *(*int32)(unsafe.Add(a, uint32(i)))
	b4 = fj
bX:
	a1 = b4
	goto bL
bU:
	m.StepsLeft = b - 1
	Fn7564(m, i)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		a2 = as
		a3 = 0
		goto g
	}
	goto bV
bW:
	b4 = as
	goto bX
bM:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = J
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 & -16385
	at = base.B2i32(J == 0)
	goto bN
bO:
	if at != 0 {
		goto f
	}
	if J&3 != 0 {
		goto f
	}
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn4467(m, i, J)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	fn = m.G1
	if fn == b5 {
		a2 = at
		a3 = b5
		goto g
	}
	goto f
bR:
	m.StepsLeft = b - 1
	Fn4103(m, i)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		a2 = au
		a3 = 2
		goto g
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	b6 = e
	goto ab
ac:
	b7 = fC
	goto ad
ae:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 6) != 0 {
		goto bY
	}
bZ:
	goto af
bY:
	m.StepsLeft = b - 1
	Fn7304(m, c, 4124, A)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		j = c
		k = A
		l = e
		n = D
		o = d
		p = t
		q = h
		r = u
		s = 6
		goto a
	}
	goto bZ
ag:
	fH = m.G1
	if fH == 2 {
		goto b0
	}
	av = d
	a6 = h
	aw = A
b1:
	fP = m.G1
	if fP == 2 {
		goto b2
	}
	a7 = 0
b3:
	fW = m.G1
	b8 = 0
	if base.B2i32(fW == b8)|base.B2i32(a7 == b8) != 0 {
		goto b4
	}
b5:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(a7 == 1) != 0 {
		goto b6
	}
b7:
	f1 = m.G1
	if f1 == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gb = m.G1
	if gb == 1 {
		j = c
		k = A
		l = e
		n = D
		o = d
		p = t
		q = h
		r = u
		s = 7
		goto a
	}
	cc = cb
	goto ah
b0:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 12
	fL = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(a5)))
	fN = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	av = fM
	a6 = fN
	aw = fO
	goto b1
o:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = ca
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = av
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = aw
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 12
	cb = 0
	goto n
b2:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	a7 = fV
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn8498(m, av)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		ca = 0
		goto o
	}
	goto b5
b6:
	m.StepsLeft = b - 1
	fZ = Fn8501(m, av, a6, aw)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	f0 = m.G1
	if f0 == b9 {
		ca = b9
		goto o
	}
	goto b7
b8:
	cb = aw
	goto n
ai:
	m.StepsLeft = b
	return d
aj:
	m.StepsLeft = b - 1
	Fn4020(m, K, 16796388)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		j = K
		k = T
		l = U
		n = V
		o = d
		p = W
		q = X
		r = Y
		s = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn4020(m, a9, 16796388)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		j = a9
		k = cd
		l = ce
		n = cf
		o = d
		p = cg
		q = ch
		r = ci
		s = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aZ, a0, a1, a2, a3, k, a4, a5, a6, a7, a8, a9, ba, c, e int32
	var s, o, aj, ak, al, bb, bc, bd, be, bf, bg, bh, p, bi, bj, am int32
	var an, X, i, G, bk, ao, bl, bm, bn, bo, q, t, bp, ap, bq, br int32
	var j, bs, H, bt, aq, ar, bu, as, bv, u, r, bw, at, bx, by, bz int32
	var bA, bB, bC, bD, bE, I, bF, bG, bH, bI, bJ, bK, bL, bM, au, av int32
	var bN, bO, aw, bP, bQ, bR, bS, bT, bU, ax, bV, bW, bX, bY, bZ, ay int32
	var az, b0, Y, b1, l, b2, aA, v, J, b3, aB, Z, b4, aC, aD, g int32
	var K, b5, aE, w, L, b6, aF, aa, b7, aG, aH, aI, d, ab, b8, b9 int32
	var ca, cb, cc, cd, N, O, P, x, ce, cf, cg, f, ch, aJ, ci, cj int32
	var ck, ac, cl, aK, aL, cm, aM, cn, ad, ae, co, Q, cp, cq, cr, cs int32
	var ct, R, cu, cv, cw, cx, S, aN, aO, aP, cy, cz, cA, cB, cC, cD int32
	var cE, af, cF, cG, ag, T, U, ah, cH, aQ, cI, cJ, V, cK, cL, aR int32
	var aS, cM, cN, aT, cO, aU, aV, cP, aW, aX, cQ, cR, cS, cT, cU, cV int32
	var W, cW, cX, cY, aY, cZ, ai, c0, c1, c2, h, c3, y, z, A, B int32
	var C, D, E, c4, c5, c6, c7, c8, c9, n, da, db, dc int32
	F = 0
	aZ = m.G1
	if aZ == 2 {
		goto n
	}
	c = l0
	e = l1
	s = l2
	o = l3
	aj = F
	ak = F
	al = F
o:
	bb = m.G1
	if bb == 2 {
		goto p
	}
	p = F
q:
	bi = m.G1
	if bi == 0 {
		goto r
	}
	X = aj
	i = ak
	G = al
s:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	q = X
	t = G
u:
	bp = m.G1
	ap = 0
	if base.B2i32(bp == ap)|base.B2i32(p == ap) != 0 {
		goto v
	}
	j = o
w:
	bs = m.G1
	if bs == 0 {
		goto x
	}
	H = s
y:
	bt = m.G1
	if bt == 0 {
		goto z
	}
	u = c
	r = H
A:
	bw = m.G1
	if r != 0 {
		goto B
	}
	at = 1
C:
	if at != 0 {
		goto D
	}
	l = u
E:
	b2 = m.G1
	if b2 == 0 {
		goto F
	}
	g = l
	K = r
e:
	b5 = m.G1
	if b5 == 0 {
		goto G
	}
	aI = g
H:
	d = aI
	ab = K
f:
	b8 = m.G1
	if b8 == 0 {
		goto I
	}
	N = e
	O = ab
	P = q
	x = t
J:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(p == 2) != 0 {
		goto K
	}
	f = P
L:
	ch = m.G1
	if ch == 0 {
		goto M
	}
	ad = N
	ae = O
N:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(p == 3) != 0 {
		goto O
	}
	ai = ad
P:
	c0 = m.G1
	if c0 == 0 {
		goto Q
	}
R:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(p == 4) != 0 {
		goto S
	}
T:
	h = f
a:
	c3 = m.G1
	if c3 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 28
	a3 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = a4
	e = ba
	s = a5
	o = a6
	aj = a7
	ak = a8
	al = a9
	goto o
b:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = E
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = D
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 28
	m.StepsLeft = b
	return 0
p:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	p = bh
	goto q
r:
	bj = m.G0
	am = bj - 16
	m.G0 = am
	an = *(*int32)(unsafe.Add(a, uint32(e+12)))
	X = base.B2i32(an != 524287)
	i = am
	G = an
	goto s
t:
	if X == 0 {
		goto V
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e+18))))
	if bl != 1 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bm != s {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	bn = *(*int32)(unsafe.Add(a, _consts[90]))
	h = bn + G&524287*20
	goto a
V:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	h = ao
	goto a
g:
	bo = *(*int32)(unsafe.Add(a, _consts[90]))
	q = 0
	t = bo + G&524287*20
	goto u
v:
	m.StepsLeft = b - 1
	bq = Fn7404(m, c, t, s, o)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		y = c
		z = e
		A = s
		B = o
		C = q
		D = t
		E = 0
		goto b
	}
	j = bq
	goto w
x:
	if j == 0 {
		h = q
		goto a
	}
	H = base.B2i32(c == 0)
	goto y
z:
	if H != 0 {
		g = c
		K = H
		goto e
	}
	aq = c & 3
	if aq != 0 {
		g = c
		K = aq
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	bu = base.B2i32(ar&127007 != 53274)
	if ar&127007 != 53274 {
		g = c
		K = bu
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	u = as
	r = base.B2i32(bv&30 != 2)
	goto A
B:
	at = bw
	goto C
D:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(p == 1) != 0 {
		goto W
	}
	Y = u
X:
	b1 = m.G1
	if b1 == 0 {
		d = Y
		ab = r
		goto f
	}
	l = Y
	goto E
W:
	by = m.G1
	if by == 2 {
		goto Y
	}
	I = u
Z:
	bF = m.G1
	bG = m.G1
	if bG == 2 {
		goto aa
	}
	au = 0
ab:
	if base.B2i32(bF == 0)|base.B2i32(au == 0) != 0 {
		goto ac
	}
	aw = I
ad:
	bP = m.G1
	if bP == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = 1
	b0 = m.G1
	if b0 == az {
		y = u
		z = e
		A = r
		B = j
		C = q
		D = t
		E = az
		goto b
	}
	Y = ay
	goto X
Y:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	I = bE
	goto Z
af:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + ax
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = I
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + ax
	ay = 0
	goto h
aa:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	au = bM
	goto ab
ac:
	av = 1
	m.StepsLeft = b - 1
	bN = Fn3433(m, I, av, 10)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == av {
		goto af
	}
	aw = bN
	goto ad
ae:
	ay = aw
	goto h
F:
	if l == 0 {
		goto i
	}
	if l&3 != 0 {
		goto i
	}
	v = l + 4
c:
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if J == 0 {
		goto ag
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if b3&8220 != 0 {
		goto ah
	}
	aC = J
ai:
	aD = aC
aj:
	d = aD
	ab = r
	goto f
i:
	switch l {
	case 0:
		v = 18725124
		goto c
	default:
	case 2:
		goto ak
	case 6:
		goto al
	}
	if l&1 != 0 {
		goto am
	}
	aA = 18726620
an:
	v = aA
	goto c
al:
	v = 18725120
	goto c
ak:
	v = 18725116
	goto c
am:
	aA = 18725052
	goto an
ag:
	aD = 0
	goto aj
ah:
	aB = J
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if b4&8220 != 0 {
		aB = Z
		goto ao
	}
	aC = Z
	goto ai
G:
	if g == 0 {
		goto j
	}
	if g&3 != 0 {
		goto j
	}
	w = g + 4
d:
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if L == 0 {
		goto ap
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if b6&8220 != 0 {
		goto aq
	}
	aG = L
ar:
	aH = aG
as:
	aI = aH
	goto H
j:
	switch g {
	case 0:
		w = 18725124
		goto d
	default:
	case 2:
		goto at
	case 6:
		goto au
	}
	if g&1 != 0 {
		goto av
	}
	aE = 18726620
aw:
	w = aE
	goto d
au:
	w = 18725120
	goto d
at:
	w = 18725116
	goto d
av:
	aE = 18725052
	goto aw
ap:
	aH = 0
	goto as
aq:
	aF = L
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aF+20)))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if b7&8220 != 0 {
		aF = aa
		goto ax
	}
	aG = aa
	goto ar
I:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if uint32(ca) <= uint32(b9) {
		h = q
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d+91))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(e+18))))
	N = cd
	O = cb
	P = i + 15
	x = base.B2i32(uint32(cc) < 8)
	goto J
K:
	m.StepsLeft = b - 1
	cf = Fn7401(m, j, O, N, P, x)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		y = d
		z = N
		A = O
		B = j
		C = P
		D = x
		E = 2
		goto b
	}
	f = cf
	goto L
M:
	if f == 0 {
		h = f
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d+90))))
	if uint32(aJ) <= uint32(ci) {
		goto k
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d+94))))
	if cj&16 != 0 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(d+90))) = uint8(aJ)
k:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	if ck != 1 {
		h = f
		goto a
	}
	ac = d + 91
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aK = 1
	aL = cl + aK
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(aL)
	cm = *(*int32)(unsafe.Add(a, _consts[91]))
	if base.B2i32(int32(uint32(cm)>>3)&aK == 0) == 0 {
		h = f
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	cn = base.B2i32(uint32(aM) < 8)
	if uint32(aM) < 8 {
		h = f
		goto a
	}
	ad = cn
	ae = aL
	goto N
O:
	Q = 0
	cp = m.G1
	if cp == 2 {
		goto ay
	}
	S = d
	aN = Q
	aO = Q
	aP = Q
az:
	cy = m.G1
	if cy == 2 {
		goto aA
	}
	af = Q
aB:
	cF = m.G1
	if cF == 0 {
		goto aC
	}
	T = aN
	U = aO
	ah = aP
aD:
	cH = m.G1
	aQ = 0
	if base.B2i32(cH == aQ)|base.B2i32(af == aQ) != 0 {
		goto aE
	}
	V = S
aF:
	cK = m.G1
	cL = m.G1
	if cL != 0 {
		goto aG
	}
	aR = base.B2i32(V == 2)
aH:
	if aR != 0 {
		goto aI
	}
	aS = 1
aJ:
	if aS != 0 {
		goto aK
	}
	aV = T
aL:
	cP = m.G1
	if cP == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cZ = m.G1
	if cZ == 1 {
		y = d
		z = ad
		A = ae
		B = j
		C = f
		D = x
		E = 3
		goto b
	}
	ai = aY
	goto P
ay:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 16
	ct = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	cv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = cu
	aN = cx
	aO = cv
	aP = cw
	goto az
m:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aX
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aW
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = T
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	aY = 0
	goto l
aA:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	af = cE
	goto aB
aC:
	cG = m.G0
	ag = cG - 16
	m.G0 = ag
	T = 2
	U = ag + 15
	ah = ag
	goto aD
aE:
	m.StepsLeft = b - 1
	cI = Fn8430(m, S, U, 4644)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		aW = S
		aX = 0
		goto m
	}
	V = cI
	goto aF
aG:
	aR = U
	goto aH
aI:
	aS = cK
	goto aJ
aK:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(af == 1) != 0 {
		goto aN
	}
	aU = T
aO:
	aV = aU
	goto aL
aN:
	m.StepsLeft = b - 1
	cN = Fn7560(m, V)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cO = m.G1
	if cO == aT {
		aW = V
		aX = aT
		goto m
	}
	aU = cN
	goto aO
aM:
	m.G0 = ah + 16
	aY = aV
	goto l
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	goto R
S:
	m.StepsLeft = b - 1
	Fn4004(m, 3, 16956183, i)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		y = d
		z = ai
		A = ae
		B = j
		C = f
		D = x
		E = 4
		goto b
	}
	goto T
U:
	m.G0 = i + 16
	m.StepsLeft = b
	return h
}
func Fn7405(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ba, bb, bc, bd, be, i, bf, bg, bh, bi, bj, bk, bl, d, j int32
	var ao, ap, U, aq, V, bm, bn, bo, bp, bq, br, bs, p, bt, bu, ar int32
	var W, e, bv, as, bw, q, at, bx, X, by, au, bz, r, o, s, bA int32
	var av, bB, aw, bC, bD, bE, bF, bG, bH, bI, w, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, ax, ay, bR, bS, az, bT, bU, bV, bW, bX, bY, aA, bZ int32
	var b0, b1, b2, b3, aB, b4, Y, b5, k, b6, aC, t, x, b7, aD, Z int32
	var b8, aE, aF, f, aa, ab, b9, aG, u, y, ca, aH, ac, cb, aI, aJ int32
	var aK, c, ad, g, cc, aL, cd, aM, ce, z, ae, aN, cf, cg, aO, A int32
	var B, v, ch, af, ci, cj, h, ck, aP, cl, cm, cn, ag, co, C, cp int32
	var aQ, aR, cq, cr, ah, ai, cs, D, ct, cu, cv, cw, cx, E, cy, cz int32
	var cA, cB, F, aS, aT, aU, cC, cD, cE, cF, cG, cH, cI, aj, cJ, cK int32
	var ak, G, H, al, cL, aV, cM, cN, I, cO, cP, aW, aX, cQ, cR, aY int32
	var cS, aZ, a0, cT, a1, a2, cU, cV, cW, cX, cY, cZ, J, c0, c1, c2 int32
	var a3, c3, K, c4, c5, a4, c6, L, c7, c8, c9, am, an, da, a5, a6 int32
	var a7, a8, a9, db, N, O, P, Q, R, S, T, dc, dd, de, df, dg int32
	var dh, l, di, dj, dk int32
	n = 0
	ba = m.G1
	if ba == 2 {
		goto o
	}
	d = l0
	j = l1
	ao = n
	ap = n
	U = n
	aq = n
	V = n
p:
	bm = m.G1
	if bm == 2 {
		goto q
	}
	p = n
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	W = ao
	e = ap
t:
	bv = m.G1
	if bv == 0 {
		goto u
	}
	r = d
	o = W
	s = aq
v:
	bA = m.G1
	if o != 0 {
		goto w
	}
	av = 1
x:
	if av != 0 {
		goto y
	}
	k = r
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	f = k
	aa = o
	ab = s
e:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	aK = f
C:
	c = aK
	ad = aa
	g = ab
f:
	cc = m.G1
	if cc == 0 {
		goto D
	}
	z = ad
	ae = U
	aN = V
E:
	cf = m.G1
	if cf == 0 {
		goto F
	}
	A = j
	B = ae
	v = aN
G:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(p == 1) != 0 {
		goto H
	}
	h = A
I:
	ck = m.G1
	if ck == 0 {
		goto J
	}
	ag = z
K:
	co = m.G1
	if co == 0 {
		goto L
	}
	ah = ag
	ai = B
M:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(p == 2) != 0 {
		goto N
	}
	K = c
O:
	c4 = m.G1
	if c4 == 0 {
		goto P
	}
Q:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(p == 3) != 0 {
		goto R
	}
S:
	L = K
d:
	c7 = m.G1
	if c7 == 0 {
		goto T
	}
	am = L
	an = h
g:
	da = m.G1
	if da == 0 {
		goto U
	}
	a6 = am
	a7 = an
V:
	a8 = a6
	a9 = a7
W:
	db = m.G1
	if db == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 28
	be = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = bf
	j = bl
	ao = bg
	ap = bh
	U = bi
	aq = bj
	V = bk
	goto p
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = T
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = S
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 28
	m.StepsLeft = b
	return 0
q:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	p = bs
	goto r
s:
	bu = m.G0
	ar = bu - 16
	m.G0 = ar
	W = base.B2i32(d == 0)
	e = ar
	goto t
u:
	if W|d&3 != 0 {
		goto Y
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q&31 != 26 {
		goto h
	}
	if q&127002 == 53274 {
		goto h
	}
	if q&131072 != 0 {
		goto Z
	}
	at = 1610612736
aa:
	X = at
ab:
	by = base.B2i32(q&127007 != 53274)
	if q&127007 != 53274 {
		f = d
		aa = by
		ab = X
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(au)))
	r = au
	o = base.B2i32(bz&30 != 2)
	s = X
	goto v
Y:
	as = d + 8
	bw = *(*int32)(unsafe.Add(a, uint32(as)))
	f = d
	aa = as
	ab = bw
	goto e
h:
	bx = *(*int32)(unsafe.Add(a, uint32(d+8)))
	X = bx
	goto ab
Z:
	at = 1879048193
	goto aa
w:
	av = bA
	goto x
y:
	bB = m.G1
	aw = 0
	if base.B2i32(bB == aw)|base.B2i32(p == aw) != 0 {
		goto ac
	}
	Y = r
ad:
	b5 = m.G1
	if b5 == 0 {
		c = Y
		ad = o
		g = s
		goto f
	}
	k = Y
	goto z
ac:
	bC = m.G1
	if bC == 2 {
		goto ae
	}
	w = r
af:
	bJ = m.G1
	bK = m.G1
	if bK == 2 {
		goto ag
	}
	ax = 0
ah:
	if base.B2i32(bJ == 0)|base.B2i32(ax == 0) != 0 {
		goto ai
	}
	az = w
aj:
	bT = m.G1
	if bT == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b4 = m.G1
	if b4 == 1 {
		N = r
		O = j
		P = o
		Q = U
		R = s
		S = V
		T = 0
		goto a
	}
	Y = aB
	goto ad
ae:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	w = bI
	goto af
al:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + aA
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = w
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + aA
	aB = 0
	goto i
ag:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ax = bQ
	goto ah
ai:
	ay = 1
	m.StepsLeft = b - 1
	bR = Fn3433(m, w, ay, 10)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == ay {
		goto al
	}
	az = bR
	goto aj
ak:
	aB = az
	goto i
A:
	if k == 0 {
		goto j
	}
	if k&3 != 0 {
		goto j
	}
	t = k + 4
b:
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if x == 0 {
		goto am
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if b7&8220 != 0 {
		goto an
	}
	aE = x
ao:
	aF = aE
ap:
	c = aF
	ad = o
	g = s
	goto f
j:
	switch k {
	case 0:
		t = 18725124
		goto b
	default:
	case 2:
		goto aq
	case 6:
		goto ar
	}
	if k&1 != 0 {
		goto as
	}
	aC = 18726620
at:
	t = aC
	goto b
ar:
	t = 18725120
	goto b
aq:
	t = 18725116
	goto b
as:
	aC = 18725052
	goto at
am:
	aF = 0
	goto ap
an:
	aD = x
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(aD+20)))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if b8&8220 != 0 {
		aD = Z
		goto au
	}
	aE = Z
	goto ao
B:
	if f == 0 {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	u = f + 4
c:
	y = *(*int32)(unsafe.Add(a, uint32(u)))
	if y == 0 {
		goto av
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if ca&8220 != 0 {
		goto aw
	}
	aI = y
ax:
	aJ = aI
ay:
	aK = aJ
	goto C
k:
	switch f {
	case 0:
		u = 18725124
		goto c
	default:
	case 2:
		goto az
	case 6:
		goto aA
	}
	if f&1 != 0 {
		goto aB
	}
	aG = 18726620
aC:
	u = aG
	goto c
aA:
	u = 18725120
	goto c
az:
	u = 18725116
	goto c
aB:
	aG = 18725052
	goto aC
av:
	aJ = 0
	goto ay
aw:
	aH = y
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aH+20)))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if cb&8220 != 0 {
		aH = ac
		goto aD
	}
	aI = ac
	goto ax
D:
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	cd = *(*int32)(unsafe.Add(a, _consts[90]))
	aM = cd + g&524287*20
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aM+16))))
	z = aM
	ae = base.B2i32(uint32(aL) <= uint32(ce))
	aN = aL
	goto E
F:
	if ae != 0 {
		am = c
		an = j
		goto g
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c+91))))
	if 174 < uint32(j) {
		goto aE
	}
	aO = j
aF:
	A = aO
	B = e + 15
	v = base.B2i32(uint32(cg) < 8)
	goto G
aE:
	aO = int32(uint32(j) >> 4)
	goto aF
H:
	af = 1
	m.StepsLeft = b - 1
	ci = Fn7401(m, z, A, af, B, v)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == af {
		N = c
		O = A
		P = z
		Q = B
		R = g
		S = v
		T = af
		goto a
	}
	h = ci
	goto I
J:
	if h == 0 {
		am = c
		an = h
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c+90))))
	if uint32(aP) <= uint32(cl) {
		goto l
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	if cm&16 != 0 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(c+90))) = uint8(aP)
l:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	ag = base.B2i32(cn != 1)
	goto K
L:
	if ag != 0 {
		L = c
		goto d
	}
	C = c + 91
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aQ = 1
	aR = cp + aQ
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aR)
	cq = *(*int32)(unsafe.Add(a, _consts[91]))
	if base.B2i32(int32(uint32(cq)>>3)&aQ == 0) == 0 {
		L = c
		goto d
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if uint32(cr) < 8 {
		L = c
		goto d
	}
	ah = C
	ai = aR
	goto M
N:
	D = 0
	ct = m.G1
	if ct == 2 {
		goto aG
	}
	F = c
	aS = D
	aT = D
	aU = D
aH:
	cC = m.G1
	if cC == 2 {
		goto aI
	}
	aj = D
aJ:
	cJ = m.G1
	if cJ == 0 {
		goto aK
	}
	G = aS
	H = aT
	al = aU
aL:
	cL = m.G1
	aV = 0
	if base.B2i32(cL == aV)|base.B2i32(aj == aV) != 0 {
		goto aM
	}
	I = F
aN:
	cO = m.G1
	cP = m.G1
	if cP != 0 {
		goto aO
	}
	aW = base.B2i32(I == 2)
aP:
	if aW != 0 {
		goto aQ
	}
	aX = 1
aR:
	if aX != 0 {
		goto aS
	}
	a0 = G
aT:
	cT = m.G1
	if cT == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c3 = m.G1
	if c3 == 1 {
		N = c
		O = h
		P = ah
		Q = ai
		R = g
		S = v
		T = 2
		goto a
	}
	K = a3
	goto O
aG:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 16
	cx = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	cz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = cy
	aS = cB
	aT = cz
	aU = cA
	goto aH
n:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = a2
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a1
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = G
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 16
	a3 = 0
	goto m
aI:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aj = cI
	goto aJ
aK:
	cK = m.G0
	ak = cK - 16
	m.G0 = ak
	G = 2
	H = ak + 15
	al = ak
	goto aL
aM:
	m.StepsLeft = b - 1
	cM = Fn8430(m, F, H, 4644)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		a1 = F
		a2 = 0
		goto n
	}
	I = cM
	goto aN
aO:
	aW = H
	goto aP
aQ:
	aX = cO
	goto aR
aS:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(aj == 1) != 0 {
		goto aV
	}
	aZ = G
aW:
	a0 = aZ
	goto aT
aV:
	m.StepsLeft = b - 1
	cR = Fn7560(m, I)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cS = m.G1
	if cS == aY {
		a1 = I
		a2 = aY
		goto n
	}
	aZ = cR
	goto aW
aU:
	m.G0 = al + 16
	a3 = a0
	goto m
P:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	goto Q
R:
	a4 = 3
	m.StepsLeft = b - 1
	Fn4004(m, a4, 16956183, e)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		N = K
		O = h
		P = ah
		Q = ai
		R = g
		S = v
		T = a4
		goto a
	}
	goto S
T:
	c8 = *(*int32)(unsafe.Add(a, _consts[90]))
	c9 = base.I32_div_s(h-c8, int32(20))
	a8 = c9
	a9 = 2146959360
	goto W
U:
	if g&268435456 != 0 {
		goto aX
	}
	a5 = 67108864
aY:
	a6 = a5
	a7 = 1677197312
	goto V
aX:
	a5 = 335544321
	goto aY
X:
	m.G0 = e + 16
	m.StepsLeft = b
	return a9&g | a8
}
func Fn7411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ce, cf, cg, ch, ci, d, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, h, e, av, f, aw, bl, bm, bn, bo, ax, ct, cu, cv, cw, cx int32
	var cy, cz, s, cA, cB, ay, bp, az, bq, br, bs, bt, bu, cC, R, aA int32
	var S, t, T, u, cD, aB, U, bv, bw, bx, by, n, bz, v, i, j int32
	var w, cE, cF, V, cG, bA, aC, cH, bB, aD, aE, cI, x, bC, cJ, bD int32
	var bE, cK, k, cL, aF, aG, aH, W, cM, bF, cN, cO, cP, bG, o, X int32
	var Y, y, cQ, aI, aJ, aK, aL, Z, bH, aM, aN, aO, aP, aQ, cR, aa int32
	var z, aR, aS, A, B, cS, aT, aU, ab, bI, bJ, bK, bL, ac, C, bM int32
	var bN, D, ad, cT, bO, E, ae, cU, aV, aW, cV, bP, cW, cX, cY, bQ int32
	var af, p, cZ, bR, ag, bS, bT, bU, bV, F, G, H, I, J, K, L int32
	var N, c0, aX, aY, aZ, ah, a0, a1, a2, a3, c1, a4, c2, c3, c4, c5 int32
	var c6, a5, c7, c8, c9, c, bW, bX, da, db, dc, dd, de, df, dg, bY int32
	var dh, di, bZ, a6, q, dj, dk, a7, dl, a8, b0, dm, dn, a9, b1, b2 int32
	var do, dp, ba, b3, dq, dr, b4, ai, b5, bb, ds, b6, dt, du, bc, dv int32
	var O, dw, b7, bd, dx, dy, dz, dA, dB, dC, dD, be, dE, dF, dG, b8 int32
	var dH, P, dI, aj, dJ, bf, Q, dK, bg, b9, dL, dM, bh, ca, dN, dO int32
	var bi, cb, dP, dQ, cc, ak, bj, bk, cd, dR, dS, r, dT, dU, dV, al int32
	var am, an, ao, ap, aq, ar, as, at, au, dW, dX, dY, dZ, d0, d1, g int32
	var d2, d3, d4 int32
	l = 0
	ce = m.G1
	if ce == 2 {
		goto k
	}
	h = l0
	e = l1
	av = l2
	f = l3
	aw = l4
	bl = l
	bm = l
	bn = l
	bo = l
	ax = l
l:
	ct = m.G1
	if ct == 2 {
		goto m
	}
	s = l
n:
	cA = m.G1
	if cA == 0 {
		goto o
	}
	R = av
	aA = aw
	S = bl
	t = bm
	T = bn
	u = bo
p:
	cD = m.G1
	if cD == 0 {
		goto q
	}
	bw = aA
	bx = T
	by = ax
r:
	n = R
	bz = bw
	v = S
	i = t
	j = bx
	w = by
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = m.G1
	if cE == 0 {
		goto t
	}
	V = bz
u:
	cG = m.G1
	if cG == 0 {
		goto v
	}
	aG = n
	aH = V
	W = v
w:
	cM = m.G1
	bF = 0
	if base.B2i32(cM == bF)|base.B2i32(s == bF) != 0 {
		goto x
	}
y:
	cO = m.G1
	if cO == 0 {
		goto z
	}
	bG = j
A:
	o = aG
	X = aH
	Y = W
	y = bG
d:
	cQ = m.G1
	if cQ == 0 {
		goto B
	}
	aM = X
	aN = Y
	aO = i
	aP = y
	aQ = w
C:
	cR = m.G1
	if cR == 0 {
		F = e
		G = o
		H = f
		I = aM
		J = aN
		K = aO
		L = aP
		N = aQ
		goto b
	}
	aa = o
	z = aM
	aR = aN
	aS = aO
	A = aP
	B = aQ
D:
	cS = m.G1
	if cS == 0 {
		goto E
	}
	bJ = aa
	bK = z
	bL = aR
	ac = aS
F:
	C = e
	bM = bJ
	bN = f
	D = bK
	ad = bL
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = m.G1
	if cT == 0 {
		goto H
	}
	E = bM
	ae = bN
I:
	cU = m.G1
	if cU == 0 {
		goto J
	}
	aW = ae
K:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(s == 1) != 0 {
		goto L
	}
M:
	cX = m.G1
	if cX == 0 {
		goto N
	}
	bQ = D
O:
	af = aW
	p = bQ
f:
	cZ = m.G1
	if cZ == 0 {
		goto P
	}
	bT = C
	bU = E
	bV = ad
Q:
	F = bT
	G = bU
	H = af
	I = p
	J = bV
	K = ac
	L = A
	N = B
b:
	c0 = m.G1
	if c0 == 0 {
		goto R
	}
	aX = F
	aY = G
	aZ = H
	ah = I
	a0 = J
	a1 = K
	a2 = L
	a3 = N
S:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(s == 2) != 0 {
		goto T
	}
	P = h
U:
	dI = m.G1
	if dI == 0 {
		goto V
	}
W:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(s == 3) != 0 {
		goto X
	}
Y:
	dV = m.G1
	if dV == 0 {
		goto Z
	}
	m.StepsLeft = b
	return
k:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 40
	ci = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	co = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = cj
	e = cs
	av = ck
	f = cl
	aw = cm
	bl = cn
	bm = co
	bn = cp
	bo = cq
	ax = cr
	goto l
c:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = au
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = at
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 40
	m.StepsLeft = b
	return
m:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	s = cz
	goto n
o:
	cB = m.G0
	ay = 16
	bp = cB - ay
	m.G0 = bp
	az = *(*int32)(unsafe.Add(a, _consts[90]))
	bq = 524287
	br = 20
	bs = az + aw&bq*br
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+ay))))
	bu = az + av&bq*br
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(bu+ay))))
	R = bu
	aA = bt
	S = az
	t = bs
	T = base.B2i32(bt == cC)
	u = bp
	goto p
q:
	if T != 0 {
		aa = R
		z = aA
		aR = S
		aS = t
		A = T
		B = ax
		goto D
	}
	aB = t + 12
	U = *(*int32)(unsafe.Add(a, uint32(aB)))
	bv = base.B2i32(U == 524287)
	if U == 524287 {
		F = e
		G = R
		H = f
		I = bv
		J = S
		K = t
		L = U
		N = aB
		goto b
	}
	bw = bv
	bx = U
	by = aB
	goto r
t:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(i+18))))
	V = base.B2i32(cF != 1)
	goto u
v:
	if V != 0 {
		o = n
		X = V
		Y = v
		y = j
		goto d
	}
	bA = 4
	aC = *(*int32)(unsafe.Add(a, uint32(i+bA)))
	cH = *(*int32)(unsafe.Add(a, uint32(n+bA)))
	if aC != cH {
		goto aa
	}
	x = n
ab:
	bC = 16
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(x+bC))))
	bD = 2
	bE = 4
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(i+bC))))
	k = *(*int32)(unsafe.Add(a, uint32(cK<<(uint(bD)%32)+f-bE)))
	*(*int32)(unsafe.Add(a, uint32(cJ<<(uint(bD)%32)+e-bE))) = k
	cL = base.B2i32(k == 0)
	if k == 0 {
		o = x
		X = cL
		Y = k
		y = j
		goto d
	}
	aF = k & 3
	if aF != 0 {
		o = x
		X = aF
		Y = k
		y = j
		goto d
	}
	aG = x
	aH = aF
	W = k
	goto w
aa:
	bB = n
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(bB+12)))
	if aD == 524287 {
		aX = e
		aY = aD
		aZ = f
		ah = aC
		a0 = v
		a1 = i
		a2 = j
		a3 = w
		goto S
	}
	aE = v + aD&524287*20
	cI = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if cI != aC {
		bB = aE
		goto ac
	}
	x = aE
	goto ab
x:
	m.StepsLeft = b - 1
	Fn4467(m, h, W)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		al = h
		am = e
		an = aG
		ao = f
		ap = aH
		aq = W
		ar = i
		as = j
		at = w
		au = 0
		goto c
	}
	goto y
z:
	cP = *(*int32)(unsafe.Add(a, uint32(w)))
	bG = cP
	goto A
B:
	aI = *(*int32)(unsafe.Add(a, _consts[90]))
	aJ = 524287
	aK = aI + y&aJ*20
	aL = aK + 12
	Z = *(*int32)(unsafe.Add(a, uint32(aL)))
	bH = base.B2i32(Z != aJ)
	if Z != aJ {
		n = o
		bz = bH
		v = aI
		i = aK
		j = Z
		w = aL
		goto s
	}
	aM = bH
	aN = aI
	aO = aK
	aP = Z
	aQ = aL
	goto C
E:
	if z == 0 {
		F = e
		G = aa
		H = f
		I = z
		J = aR
		K = aS
		L = A
		N = B
		goto b
	}
	aT = z << 2
	if aT != 0 {
		goto ad
	}
ae:
	aU = aa + 16
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	bI = base.B2i32(ab == 0)
	if ab == 0 {
		F = e
		G = bI
		H = f
		I = ab
		J = aT
		K = aU
		L = A
		N = B
		goto b
	}
	bJ = bI
	bK = ab
	bL = 0
	ac = aU
	goto F
ad:
	base.MemoryCopy(m, e, f, aT)
	goto ae
H:
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	E = bO
	ae = base.B2i32(bO == 0)
	goto I
J:
	if ae != 0 {
		af = ae
		p = D
		goto f
	}
	aV = E & 3
	if aV != 0 {
		af = aV
		p = D
		goto f
	}
	aW = aV
	goto K
L:
	m.StepsLeft = b - 1
	Fn4467(m, h, E)
	a = m.M
	b = m.StepsLeft
	bP = 1
	cW = m.G1
	if cW == bP {
		al = h
		am = C
		an = E
		ao = aW
		ap = D
		aq = ad
		ar = ac
		as = A
		at = B
		au = bP
		goto c
	}
	goto M
N:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bQ = cY
	goto O
P:
	bR = C + 4
	ag = ad + 1
	bS = base.B2i32(uint32(ag) < uint32(p&255))
	if uint32(ag) < uint32(p&255) {
		C = bR
		bM = bS
		bN = af
		D = p
		ad = ag
		goto G
	}
	bT = bR
	bU = bS
	bV = ag
	goto Q
R:
	m.G0 = u + 16
	m.StepsLeft = b
	return
T:
	a4 = 0
	c2 = m.G1
	if c2 == 2 {
		goto af
	}
	c = ah
	bW = a4
	bX = a4
ag:
	da = m.G1
	if da == 2 {
		goto ah
	}
	bY = a4
ai:
	dh = m.G1
	if dh == 0 {
		goto aj
	}
	a6 = bW
	q = bX
ak:
	dj = m.G1
	if dj == 0 {
		goto al
	}
	a7 = a6
am:
	dl = m.G1
	if dl == 0 {
		goto an
	}
	bb = a7
ao:
	ds = m.G1
	b6 = 0
	if base.B2i32(ds == b6)|base.B2i32(bY == b6) != 0 {
		goto ap
	}
	bc = c
aq:
	dv = m.G1
	if dv == 0 {
		bd = bc
		goto g
	}
	O = bc
e:
	dw = m.G1
	if dw != 0 {
		goto ar
	}
	b7 = O<<4 | 15
as:
	bd = b7
g:
	dx = m.G1
	if dx == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dH = m.G1
	if dH == 1 {
		al = h
		am = aX
		an = aY
		ao = aZ
		ap = ah
		aq = a0
		ar = a1
		as = a2
		at = a3
		au = 2
		goto c
	}
	P = b8
	goto U
af:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 12
	c6 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	c8 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	c = c7
	bW = c9
	bX = c8
	goto ag
au:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(be))) = c
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = q
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 12
	b8 = 0
	goto h
ah:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bY = dg
	goto ai
aj:
	di = m.G0
	bZ = di - 16
	m.G0 = bZ
	a6 = base.B2i32(uint32(c) < 175)
	q = bZ
	goto ak
al:
	if a6 != 0 {
		bd = c
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, _consts[92]))
	a7 = base.B2i32(uint32(dk) <= uint32(c))
	goto am
an:
	if a7 != 0 {
		O = c
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = a8
	b0 = a8 + 20
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(a8+16))))
	if dm&1 == 0 {
		goto av
	}
	a9 = b0
aw:
	b1 = 0
	b2 = int32(uint32(c) >> 9)
	do = *(*int32)(unsafe.Add(a, uint32(a9)))
	if uint32(do) <= uint32(b2) {
		ai = b1
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(dp+b2<<2)))
	if ba == 0 {
		ai = b1
		goto i
	}
	b3 = ba + 20
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ba+16))))
	if dq&1 != 0 {
		goto ax
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = dr
ay:
	ai = b4 + c&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + 12
	if ai == 0 {
		O = c
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if b5 == 0 {
		O = c
		goto e
	}
	bb = b5
	goto ao
av:
	dn = *(*int32)(unsafe.Add(a, uint32(b0)))
	a9 = dn
	goto aw
ax:
	b4 = b3
	goto ay
ap:
	m.StepsLeft = b - 1
	dt = Fn7932(m, bb)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto au
	}
	bc = dt
	goto aq
ar:
	b7 = O
	goto as
at:
	m.G0 = q + 16
	b8 = bd
	goto h
V:
	aj = 0
	dJ = m.G0
	bf = dJ - 16
	if 174 < uint32(P) {
		goto az
	}
	Q = P
aA:
	if Q == 0 {
		r = aj
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, _consts[92]))
	if uint32(dK) <= uint32(Q) {
		r = aj
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = bg
	b9 = bg + 20
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bg+16))))
	if dL&1 == 0 {
		goto aB
	}
	bh = b9
aC:
	ca = int32(uint32(Q) >> 9)
	dN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if uint32(dN) <= uint32(ca) {
		ak = aj
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(dO+ca<<2)))
	if bi == 0 {
		ak = aj
		goto j
	}
	cb = bi + 20
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bi+16))))
	if dP&1 != 0 {
		goto aD
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = dQ
aE:
	ak = cc + Q&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bf + 12
	bj = 0
	if ak == bj {
		r = bj
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if bk == 0 {
		r = bj
		goto a
	}
	cd = bk + 16
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1)))
	if dR&32 == 0 {
		r = cd
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(cd)))
	r = dS
a:
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	goto W
az:
	Q = int32(uint32(P) >> 4)
	goto aA
aB:
	dM = *(*int32)(unsafe.Add(a, uint32(b9)))
	bh = dM
	goto aC
aD:
	cc = cb
	goto aE
X:
	m.StepsLeft = b - 1
	Fn4013(m, 16814854, u)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		al = P
		am = aX
		an = aY
		ao = aZ
		ap = ah
		aq = a0
		ar = a1
		as = a2
		at = a3
		au = 3
		goto c
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7468(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, bn, bo, bp, bq, br, n, bs, bt, bu, bv, bw, b, ag, ah, ai int32
	var aj, bx, by, bz, bA, bB, bC, bD, y, bE, bF, ak, al, am, bG, k int32
	var g, z, d, bH, bI, an, ao, l, ap, aq, bJ, ar, bK, A, bL, O int32
	var as, at, au, P, av, bM, aw, o, p, Q, q, bN, R, bO, ax, ay int32
	var bP, bQ, az, aA, aB, bR, r, e, bS, bT, bU, bV, B, aC, C, aD int32
	var bW, aE, aF, aG, D, bX, aH, aI, E, aJ, bY, F, G, j, bZ, b0 int32
	var aK, H, h, b1, aL, b2, b3, I, b4, aM, s, S, T, b5, b6, aN int32
	var b7, U, b8, J, K, b9, V, aO, aP, aQ, ca, aR, cb, aS, aT, aU int32
	var t, u, W, v, cc, X, cd, aV, aW, ce, cf, aX, aY, aZ, cg, w int32
	var f, ch, ci, cj, ck, L, a0, N, a1, cl, a2, a3, a4, Y, cm, a5 int32
	var cn, co, cp, a6, a7, a8, a9, ba, bb, cq, cr, Z, cs, bc, bd, be int32
	var bf, bg, bh, bi, ct, bj, bk, bl, bm, cu, cv, aa, cw, cx, cy, ab int32
	var ac, ad, ae, af, cz, cA, cB, cC, cD, cE, x, cF, cG, cH int32
	var cI, cJ int64
	i = 0
	bn = m.G1
	if bn == 2 {
		goto h
	}
	b = l0
	ag = i
	ah = i
	ai = i
	aj = i
i:
	bx = m.G1
	if bx == 2 {
		goto j
	}
	y = i
k:
	bE = m.G1
	if bE == 0 {
		goto l
	}
	k = ag
	g = ah
	z = ai
	d = aj
m:
	bH = m.G1
	if bH == 0 {
		goto n
	}
	l = z
	ap = i
	aq = i
o:
	bJ = m.G1
	if bJ == 0 {
		goto p
	}
	F = k
	G = g
	j = l
q:
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	H = F
	h = G
s:
	b1 = m.G1
	aL = 0
	if base.B2i32(b1 == aL)|base.B2i32(y == aL) != 0 {
		goto t
	}
	I = H
u:
	b4 = m.G1
	if b4 == 0 {
		goto v
	}
	S = I
	T = h
w:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(y == 1) != 0 {
		goto x
	}
	U = S
y:
	b8 = m.G1
	if b8 == 0 {
		goto z
	}
A:
	J = U
	K = T
c:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	a6 = J
	a7 = K
	a8 = j
C:
	a9 = a6
	ba = a7
	bb = a8
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	bd = b
	be = a9
F:
	bf = bd
	bg = be
	bh = ba
	bi = bb
G:
	ct = m.G1
	if ct == 0 {
		goto H
	}
	bj = bf
	bk = bg
	bl = bh
	bm = bi
I:
	cu = m.G1
	if cu == 0 {
		goto J
	}
	aa = bj
K:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(y == 2) != 0 {
		goto L
	}
M:
	cy = m.G1
	if cy == 0 {
		goto N
	}
	m.StepsLeft = c
	return
h:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 20
	br = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b = bs
	ag = bt
	ah = bw
	ai = bu
	aj = bv
	goto i
d:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = af
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ab
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ad
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	m.StepsLeft = c
	return
j:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	y = bD
	goto k
l:
	bF = m.G0
	ak = bF - 32
	m.G0 = ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	am = int32(1) << (uint(al) % 32)
	bG = *(*int32)(unsafe.Add(a, uint32(b+16)))
	k = am
	g = al
	z = base.B2i32(am == bG)
	d = ak
	goto m
n:
	if z == 0 {
		goto O
	}
P:
	an = b + 12
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	l = ao
	ap = an
	aq = base.B2i32(uint32(ao) < 4)
	goto o
O:
	bI = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bI != -1 {
		bf = b
		bg = k
		bh = g
		bi = z
		goto G
	}
	goto P
p:
	if aq == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	if uint32(g) < 5 {
		O = k
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[94])))
	A = bK << 2
	if A == 0 {
		O = A
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+20)))
	base.MemoryFill(m, int32(int64(bL)+int64(int32(12)<<(uint(g)%32))), int32(0), A)
	O = A
g:
	as = *(*int32)(unsafe.Add(a, uint32(b+4)))
	at = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if uint32(as) < uint32(at) {
		goto S
	}
T:
	a9 = O
	ba = g
	bb = l
	goto D
U:
	D = ar - 1
	if 134217728 <= uint32(D) {
		bj = b
		bk = D
		bl = g
		bm = l
		goto I
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bX
	aH = 32 - base.I32_clz(D)
	aI = 2
	if uint32(aI) < uint32(aH) {
		goto V
	}
	E = aI
W:
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(E)
	aJ = E << 3
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+uint32(_consts[95]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(bY)
	F = base.B2i32(uint32(D) < 16)
	G = aJ
	j = int32(12) << (uint(E) % 32)
	goto q
Q:
	ar = l << 1
	if base.B2i32(uint32(ar) <= uint32(k))&base.B2i32(uint32(k) < uint32(l<<2)) == 0 {
		goto U
	}
	goto R
S:
	au = b + 20
	P = *(*int32)(unsafe.Add(a, uint32(au)))
	av = b + 2
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	o = int32(int64(P) + int64(int32(12)<<(uint(aw)%32)))
	p = 0
	Q = as
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	q = P + Q*12
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if bN != -1 {
		goto Y
	}
	aF = p
Z:
	aG = Q + 1
	if aG != at {
		p = aF
		Q = aG
		goto X
	}
	goto T
Y:
	R = P + p*12
	if q != R {
		goto aa
	}
ab:
	if base.B2i32(uint32(aw) < 5)|base.B2i32(o == 0) != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ay = -1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	aA = az
	aB = az
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 5 <= uint32(ax) {
		goto ad
	}
	r = 0
ae:
	e = aA & int32(int64(ay<<(uint(bP)%32))^int64(ay))
	switch bQ {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r+e<<2)))
	B = bV
e:
	if 2 <= uint32(B) {
		goto ai
	}
	C = p + 2
	switch bM {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(o+e<<2))) = C
a:
	aD = b + 12
	bW = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bW + aE
	aF = p + aE
	goto Z
aa:
	bO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bO
	cI = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(R))) = cI
	goto ab
ad:
	bR = *(*int32)(unsafe.Add(a, uint32(au)))
	r = int32(int64(bR) + int64(int32(12)<<(uint(ax)%32)))
	goto ae
ah:
	bU = *(*int32)(unsafe.Add(a, uint32(r+e<<2)))
	B = bU
	goto e
ag:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(r+e<<1))))
	B = bT
	goto e
af:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e+r))))
	B = bS
	goto e
ai:
	aC = int32(uint32(aB) >> 11)
	aA = aC + e*5 + 1
	aB = aC
	goto ac
al:
	*(*int32)(unsafe.Add(a, uint32(o+e<<2))) = C
	goto a
ak:
	*(*uint16)(unsafe.Add(a, uint32(o+e<<1))) = uint16(C)
	goto a
aj:
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(C)
	goto a
V:
	E = aH
	goto W
r:
	if F != 0 {
		S = F
		T = G
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[94])))
	aK = b0 << 2
	H = aK + j
	h = aK
	goto s
t:
	m.StepsLeft = c - 1
	b2 = Fn4592(m, H)
	a = m.M
	c = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		ab = b
		ac = H
		ad = h
		ae = j
		af = 0
		goto d
	}
	I = b2
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = I
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	s = I + j
	if s == aM {
		J = s
		K = h
		goto c
	}
	if h == 0 {
		J = s
		K = h
		goto c
	}
	base.MemoryFill(m, s, int32(0), h)
	J = s
	K = h
	goto c
x:
	m.StepsLeft = c - 1
	b6 = Fn4592(m, j)
	a = m.M
	c = m.StepsLeft
	aN = 1
	b7 = m.G1
	if b7 == aN {
		ab = b
		ac = S
		ad = T
		ae = j
		af = aN
		goto d
	}
	U = b6
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto A
B:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(V)
	aO = d + 8
	aP = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if uint32(aP) < uint32(aQ) {
		goto am
	}
an:
	Y = b + 20
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if !(5 <= uint32(a5)) {
	}
	m.StepsLeft = c - 1
	Fn4615(m, cm)
	a = m.M
	c = m.StepsLeft
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cn)
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d)+9)))
	*(*uint16)(unsafe.Add(a, uint32(b+1))) = uint16(co)
	cp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	a6 = V
	a7 = Y
	a8 = a5
	goto C
am:
	ca = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aR = d + 10
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aT = d + 28
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	t = int32(int64(aU) + int64(int32(12)<<(uint(aS)%32)))
	u = V
	W = aP
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	v = ca + W*12
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	if cc != -1 {
		goto ap
	}
	a3 = u
aq:
	a4 = W + 1
	if a4 != aQ {
		u = a3
		W = a4
		goto ao
	}
	goto an
ap:
	X = aU + u*12
	if v != X {
		goto ar
	}
as:
	if base.B2i32(uint32(aS) < 5)|base.B2i32(t == 0) != 0 {
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aW = -1
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	aY = aX
	aZ = aX
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 5 <= uint32(aV) {
		goto au
	}
	w = 0
av:
	f = aY & int32(int64(aW<<(uint(ce)%32))^int64(aW))
	switch cf {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	default:
	}
	ck = *(*int32)(unsafe.Add(a, uint32(w+f<<2)))
	L = ck
f:
	if 2 <= uint32(L) {
		goto az
	}
	N = u + 2
	switch cb {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2:
		goto aC
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(t+f<<2))) = N
b:
	a1 = d + 20
	cl = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cl + a2
	a3 = u + a2
	goto aq
ar:
	cd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cd
	cJ = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(X))) = cJ
	goto as
au:
	cg = *(*int32)(unsafe.Add(a, uint32(aT)))
	w = int32(int64(cg) + int64(int32(12)<<(uint(aV)%32)))
	goto av
ay:
	cj = *(*int32)(unsafe.Add(a, uint32(w+f<<2)))
	L = cj
	goto f
ax:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(w+f<<1))))
	L = ci
	goto f
aw:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f+w))))
	L = ch
	goto f
az:
	a0 = int32(uint32(aZ) >> 11)
	aY = a0 + f*5 + 1
	aZ = a0
	goto at
aC:
	*(*int32)(unsafe.Add(a, uint32(t+f<<2))) = N
	goto b
aB:
	*(*uint16)(unsafe.Add(a, uint32(t+f<<1))) = uint16(N)
	goto b
aA:
	*(*uint8)(unsafe.Add(a, uint32(f+t))) = uint8(N)
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = cr
	Z = b + 3
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bc = cs + 1
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(bc)
	bd = Z
	be = bc
	goto F
H:
	m.G0 = d + 32
	m.StepsLeft = c
	return
J:
	cv = *(*int32)(unsafe.Add(a, _consts[74]))
	aa = cv
	goto K
L:
	m.StepsLeft = c - 1
	Fn3993(m, aa, 16862684, 0)
	a = m.M
	c = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		ab = aa
		ac = bk
		ad = bl
		ae = bm
		af = 2
		goto d
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, bb, bc, bd, be, bf, b, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, f, k, u, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, bz, bA, bB int32
	var bC, bD, bE, bF, ax, bG, ay, az, aA, aB, aC, aD, aE, aF, aG, v int32
	var w, F, G, H, I, J, aH, aI, g, h, K, L, l, n, N, bH int32
	var bI, x, bJ, bK, bL, bM, bN, o, y, O, bO, aJ, aK, bP, aL, bQ int32
	var P, Q, i, z, bR, aM, aN, aO, bS, bT, bU, bV, A, j, B, p int32
	var bW, aP, bX, bY, q, bZ, aQ, aR, b0, C, aS, aT, aU, aV, r, s int32
	var t, D, b1, aW, aX, aY, aZ, b2, R, S, T, U, V, b3, a0, W int32
	var a1, a2, a3, a4, a5, b4, a6, X, Y, Z, aa, ab, ac, b5, ad, E int32
	var ae, af, ag, b6, a7, a8, a9, ba, b7, b8, b9, ca, cb, cc, c, cd int32
	var ce, cf int32
	d = 0
	bb = m.G1
	if bb == 2 {
		goto e
	}
	f = l0
	k = l1
	u = l2
	ah = d
	ai = d
	aj = d
	ak = d
	al = d
	am = d
	an = d
	ao = d
	ap = d
	aq = d
	ar = d
	as = d
	at = d
	au = d
	av = d
	aw = d
f:
	bz = m.G1
	if bz == 2 {
		goto g
	}
	ax = d
h:
	bG = m.G1
	if bG == 0 {
		goto i
	}
	aD = aj
	aE = ak
	aF = al
	aG = ap
	v = aq
	w = ar
	F = as
	G = at
	H = au
	I = av
	J = aw
j:
	aH = ah
	aI = ai
	g = aD
	h = aE
	K = aF
	L = am
	l = an
	n = ao
	N = aG
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bH = m.G1
	if bH == 0 {
		goto l
	}
	y = aH
	O = aI
m:
	bO = m.G1
	if bO == 0 {
		goto n
	}
	P = y
	Q = O
	i = K
	z = L
o:
	bR = m.G1
	if bR == 0 {
		goto p
	}
	A = P
	j = z
	B = l
	p = n
q:
	bW = m.G1
	aP = 0
	if base.B2i32(bW == aP)|base.B2i32(ax == aP) != 0 {
		goto r
	}
	q = B
s:
	bZ = m.G1
	if bZ != 0 {
		goto t
	}
	aQ = -2
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	b0 = base.B2i32(aR != p&255)
	if aR != p&255 {
		X = aQ
		Y = h
		Z = i
		aa = j
		ab = q
		ac = b0
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	aS = base.B2i32(C != j)
	if C != j {
		X = aQ
		Y = h
		Z = i
		aa = aS
		ab = q
		ac = C
		goto b
	}
	aT = aS
	aU = C
	aV = base.B2i32(q == 0)
u:
	r = aT
	s = q
	t = aU
	D = aV
c:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	R = D
	S = i
	T = r
	U = s
	V = t
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	a0 = R
	W = h
	a1 = S
	a2 = T
	a3 = U
	a4 = V
y:
	if W != 0 {
		goto z
	}
	a5 = g
A:
	b4 = m.G1
	if b4 != 0 {
		goto B
	}
	a6 = a5
C:
	X = a6
	Y = W
	Z = a1
	aa = a2
	ab = a3
	ac = a4
b:
	b5 = m.G1
	if b5 == 0 {
		goto D
	}
	ad = Y
	E = Z
	ae = aa
	af = ab
	ag = ac
d:
	b6 = m.G1
	if b6 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 76
	bf = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	br = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = bg
	k = by
	u = bh
	ah = bi
	ai = bj
	aj = bk
	ak = bm
	al = bl
	am = bn
	an = bo
	ao = bq
	ap = bp
	aq = br
	ar = bs
	as = bt
	at = bu
	au = bv
	av = bw
	aw = bx
	goto f
F:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = J
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 76
	m.StepsLeft = e
	return 0
g:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ax = bF
	goto h
i:
	ay = -1
	az = f + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aB = f + 20
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = int32(int64(ay<<(uint(aA)%32))^int64(ay)) & k
	aE = aC
	aF = aA
	aG = k
	v = f + 16
	w = f + 3
	F = az
	G = f + 2
	H = f + 8
	I = aB
	J = aC
	goto j
l:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	x = int32(int64(h) + int64(int32(12)<<(uint(bI)%32)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch bJ {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g<<2+x)))
	o = bN
a:
	y = o
	O = base.B2i32(uint32(o) < 2)
	goto m
I:
	bM = *(*int32)(unsafe.Add(a, uint32(g<<2+x)))
	o = bM
	goto a
H:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1+x))))
	o = bL
	goto a
G:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(x+g))))
	o = bK
	goto a
n:
	if O != 0 {
		R = y
		S = K
		T = L
		U = l
		V = n
		goto w
	}
	aJ = 12
	aK = J + y*aJ
	bP = *(*int32)(unsafe.Add(a, uint32(aK-24)))
	aL = f + aJ
	bQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	P = aK
	Q = bQ
	i = aL
	z = base.B2i32(bP == k)
	goto o
p:
	aM = 0
	if z == aM {
		r = z
		s = l
		t = n
		D = aM
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(P-20)))
	aO = base.B2i32(aN != u)
	if aO == 0 {
		r = aO
		s = l
		t = n
		D = 1
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	A = aN
	j = bS
	B = bV
	p = bT
	goto q
r:
	m.StepsLeft = e - 1
	bX = m.T0[B].(func(*base.Module, int32, int32) int32)(m, u, A)
	a = m.M
	e = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto F
	}
	q = bX
	goto s
t:
	aT = j
	aU = p
	aV = A
	goto u
v:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q != aW {
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	aY = base.B2i32(h != aX)
	aZ = (aY | D) & 1
	if aZ != 0 {
		a0 = aZ
		W = aY
		a1 = aW
		a2 = r
		a3 = s
		a4 = t
		goto y
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ad = aX
	E = b2
	ae = r
	af = s
	ag = t
	goto d
J:
	m.StepsLeft = e
	return -2
x:
	if R != 0 {
		ad = h
		E = S
		ae = T
		af = U
		ag = V
		goto d
	}
	m.StepsLeft = e
	return -1
z:
	a5 = -2
	goto A
B:
	a6 = a0
	goto C
D:
	m.StepsLeft = e
	return X
E:
	a7 = -1
	a8 = int32(int64(a7<<(uint(E)%32)) ^ int64(a7))
	a9 = int32(uint32(N) >> 11)
	ba = a9 + g*5 + 1
	aH = a8
	aI = ba
	g = a8 & ba
	h = ad
	K = E
	L = ae
	l = af
	n = ag
	N = a9
	goto k
}
func Fn7527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cg, ch, ci, cj, ck, h, cl, cm, cn, co, cp, cq, cr, cs, p int32
	var I, c, y, aU, ap, aV, aq, ct, cu, cv, cw, cx, cy, cz, q, cA int32
	var cB, aW, J, z, cC, cD, ar, aX, aY, aZ, as, f, A, K, d, cE int32
	var a0, r, cF, a1, at, cG, cH, cI, cJ, cK, s, cL, cM, cN, cO, cP int32
	var cQ, au, L, N, O, a2, a3, cR, cS, cT, cU, cV, cW, cX, av, cY int32
	var cZ, aw, a4, c0, c1, c2, P, Q, ax, c3, a5, a6, c4, c5, i, c6 int32
	var c7, a7, R, S, ay, c8, a8, a9, ba, c9, bb, bc, bd, be, da, bf int32
	var db, dc, bg, bh, bi, bj, dd, de, df, dg, dh, di, t, dj, dk, dl int32
	var bk, dm, j, dn, bl, do, dp, bm, bn, dq, T, U, dr, bo, V, ds int32
	var az, dt, du, dv, dw, dx, u, dy, dz, dA, dB, dC, dD, aA, W, X int32
	var Y, bp, bq, dE, dF, dG, dH, dI, dJ, dK, aB, dL, dM, aC, br, dN int32
	var dO, dP, Z, aa, aD, dQ, bs, bt, dR, dS, k, dT, dU, bu, ab, ac int32
	var aE, dV, bv, bw, bx, dW, by, bz, bA, bB, dX, bC, dY, dZ, bD, bE int32
	var bF, bG, d0, d1, d2, d3, d4, d5, v, d6, d7, d8, bH, bI, d9, w int32
	var ea, ad, eb, ae, ec, ed, ee, ef, eg, af, eh, ei, ej, ek, n, bJ int32
	var bK, bL, el, em, en, eo, ep, eq, er, ag, es, et, bM, eu, aF, g int32
	var ev, bN, ah, ew, bO, aG, ex, bP, ey, ez, ai, eA, eB, bQ, eC, aH int32
	var eD, bR, bS, eE, eF, eG, aI, aJ, aK, eH, eI, eJ, eK, eL, eM, aj int32
	var eN, eO, eP, bT, eQ, aL, eR, e, ak, al, eS, bU, eT, eU, eV, eW int32
	var eX, aM, eY, eZ, e0, o, am, bV, e1, e2, e3, e4, e5, e6, e7, aN int32
	var e8, e9, aO, bW, fa, fb, fc, an, B, fd, bX, fe, bY, ff, fg, aP int32
	var fh, aQ, bZ, fi, aR, fj, fk, b0, fl, b1, b2, b3, fm, fn, fo, fp int32
	var fq, fr, aS, fs, ft, fu, fv, fw, ao, fx, b4, fy, b5, fz, b6, b7 int32
	var fA, fB, b8, b9, fC, ca, cb, cc, cd, ce, fD, fE, aT, fF, fG, fH int32
	var C, D, E, F, G, H, fI, fJ, fK, fL, fM, fN, l, fO, fP, fQ int32
	var cf int64
	_ = fk
	x = 0
	cg = m.G1
	if cg == 2 {
		goto o
	}
	p = l0
	I = l1
	c = l2
	y = l3
	aU = x
	ap = x
	aV = x
	aq = x
p:
	ct = m.G1
	if ct == 2 {
		goto q
	}
	q = x
r:
	cA = m.G1
	if cA == 0 {
		goto s
	}
	J = aU
	z = aV
t:
	cC = m.G1
	if cC == 0 {
		goto u
	}
	f = y
	A = J
	K = ap
	d = aq
v:
	cE = m.G1
	if cE == 0 {
		goto w
	}
	r = K
x:
	cF = m.G1
	a1 = 0
	if base.B2i32(cF == a1)|base.B2i32(q == a1) != 0 {
		goto y
	}
	j = p
z:
	dn = m.G1
	if dn == 0 {
		goto A
	}
	T = j
	U = r
B:
	dr = m.G1
	if dr == 0 {
		goto C
	}
	V = A
D:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(q == 1) != 0 {
		goto E
	}
	w = T
F:
	ea = m.G1
	if ea == 0 {
		goto G
	}
	ad = V
H:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(q == 2) != 0 {
		goto I
	}
	aL = U
J:
	eR = m.G1
	if eR == 0 {
		goto K
	}
L:
	e = w
	ak = ad
	al = aL
g:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(q == 3) != 0 {
		goto M
	}
N:
	fw = m.G1
	if fw == 0 {
		goto O
	}
	ca = e
	cb = f
	cc = ak
	cd = al
	ce = d
P:
	fD = m.G1
	if fD == 0 {
		goto Q
	}
	aT = ca
R:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(q == 4) != 0 {
		goto S
	}
T:
	fH = m.G1
	if fH == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 32
	ck = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	co = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = cl
	I = cs
	c = cm
	y = cn
	aU = co
	ap = cp
	aV = cq
	aq = cr
	goto p
a:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = H
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = G
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 32
	m.StepsLeft = b
	return 0
q:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	q = cz
	goto r
s:
	cB = m.G0
	aW = cB - 16
	m.G0 = aW
	J = base.B2i32(c < 0)
	z = aW
	goto t
u:
	if J != 0 {
		ca = p
		cb = y
		cc = J
		cd = ap
		ce = aq
		goto P
	}
	if y == 0 {
		goto V
	}
	ar = y
W:
	aX = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	aY = aX + c + 16
	aZ = 24
	if uint32(aZ) < uint32(aY) {
		goto X
	}
	as = aZ
Y:
	f = ar
	A = as
	K = base.B2i32(base.B2i32(uint32(as) < 513) == 0)
	d = aX
	goto v
V:
	cD = *(*int32)(unsafe.Add(a, _consts[15]))
	ar = cD
	goto W
X:
	as = aY
	goto Y
w:
	if K != 0 {
		T = p
		U = K
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = a0
	r = a0
	goto x
y:
	at = 0
	cG = m.G1
	if cG == 2 {
		goto Z
	}
	au = r
	L = p
	N = 5
	O = A
	a2 = at
	a3 = at
aa:
	cR = m.G1
	if cR == 2 {
		goto ab
	}
	av = at
ac:
	cY = m.G1
	if cY == 0 {
		goto ad
	}
	P = au
	Q = a2
	ax = a3
ae:
	c3 = m.G1
	a5 = 0
	if base.B2i32(c3 == a5)|base.B2i32(av == a5) != 0 {
		goto af
	}
	i = P
ag:
	c6 = m.G1
	c7 = m.G1
	if c7 != 0 {
		goto ah
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if i&3 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R&31 != 26 {
		goto c
	}
	if R&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R & -131078
	a9 = R
	ba = a7
ai:
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	bb = a9
	bc = ba
	bd = base.B2i32(c9&64 == 0)
aj:
	if bd != 0 {
		goto ak
	}
	be = 1
al:
	if be != 0 {
		goto am
	}
an:
	dc = m.G1
	if dc == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dm = m.G1
	if dm == 1 {
		C = p
		D = f
		E = A
		F = r
		G = d
		H = 0
		goto a
	}
	j = bk
	goto z
Z:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 24
	cK = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	cM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	au = cL
	L = cQ
	N = cM
	O = cN
	a2 = cO
	a3 = cP
	goto aa
i:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bj
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bg
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ax
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	bk = 0
	goto h
ab:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	av = cX
	goto ac
ad:
	cZ = m.G0
	aw = cZ - 16
	m.G0 = aw
	a4 = 12
	c0 = *(*int32)(unsafe.Add(a, uint32(au+28)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+a4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+328)))
	P = c2
	Q = aw
	ax = aw + a4
	goto ae
af:
	a6 = 1
	m.StepsLeft = b - 1
	c4 = Fn4460(m, P, L, N, a6, O, ax)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == a6 {
		bg = P
		bh = N
		bi = O
		bj = 0
		goto i
	}
	i = c4
	goto ag
ah:
	bb = N
	bc = O
	bd = L
	goto aj
c:
	S = int32(uint32(a7-12) >> 2)
	ay = 127
	c8 = base.B2i32(uint32(S) < uint32(ay))
	if uint32(S) < uint32(ay) {
		goto ap
	}
	a8 = ay
aq:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = a8<<19 | 1610612736
	a9 = c8
	ba = S
	goto ai
ap:
	a8 = S
	goto aq
ak:
	be = c6
	goto al
am:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(av == 1) != 0 {
		goto ar
	}
as:
	goto an
ar:
	m.StepsLeft = b - 1
	Fn4461(m, i)
	a = m.M
	b = m.StepsLeft
	bf = 1
	db = m.G1
	if db == bf {
		bg = i
		bh = bb
		bi = bc
		bj = bf
		goto i
	}
	goto as
ao:
	m.G0 = Q + 16
	bk = i
	goto h
A:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(j+16))) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(j+12))) = bl
	if c != 0 {
		e = j
		ak = A
		al = r
		goto g
	}
	do = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if do == 1 {
		goto at
	}
	bn = 2097152
au:
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bn | dq&-3145729
	e = j
	ak = 2097152
	al = r
	goto g
at:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(f+71))))
	if dp&1 != 0 {
		goto av
	}
	bm = 1048576
aw:
	bn = bm
	goto au
av:
	bm = 2097152
	goto aw
C:
	bo = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bo
	V = bo
	goto D
E:
	az = 0
	dt = m.G1
	if dt == 2 {
		goto ax
	}
	aA = V
	W = T
	X = 8197
	Y = 24
	bp = az
	bq = az
ay:
	dE = m.G1
	if dE == 2 {
		goto az
	}
	aB = az
aA:
	dL = m.G1
	if dL == 0 {
		goto aB
	}
	Z = aA
	aa = bp
	aD = bq
aC:
	dQ = m.G1
	bs = 0
	if base.B2i32(dQ == bs)|base.B2i32(aB == bs) != 0 {
		goto aD
	}
	k = Z
aE:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto aF
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if k&3 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if ab&31 != 26 {
		goto d
	}
	if ab&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab & -131078
	bw = ab
	bx = bu
aG:
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	by = bw
	bz = bx
	bA = base.B2i32(dW&64 == 0)
aH:
	if bA != 0 {
		goto aI
	}
	bB = 1
aJ:
	if bB != 0 {
		goto aK
	}
aL:
	dZ = m.G1
	if dZ == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bI = 1
	d9 = m.G1
	if d9 == bI {
		C = T
		D = f
		E = V
		F = U
		G = d
		H = bI
		goto a
	}
	w = bH
	goto F
ax:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 24
	dx = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	dz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aA = dy
	W = dD
	X = dz
	Y = dA
	bp = dB
	bq = dC
	goto ay
k:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = bG
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aD
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 24
	bH = 0
	goto j
az:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aB = dK
	goto aA
aB:
	dM = m.G0
	aC = dM - 16
	m.G0 = aC
	br = 12
	dN = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+br)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+328)))
	Z = dP
	aa = aC
	aD = aC + br
	goto aC
aD:
	bt = 1
	m.StepsLeft = b - 1
	dR = Fn4460(m, Z, W, X, bt, Y, aD)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == bt {
		bD = Z
		bE = X
		bF = Y
		bG = 0
		goto k
	}
	k = dR
	goto aE
aF:
	by = X
	bz = Y
	bA = W
	goto aH
d:
	ac = int32(uint32(bu-12) >> 2)
	aE = 127
	dV = base.B2i32(uint32(ac) < uint32(aE))
	if uint32(ac) < uint32(aE) {
		goto aN
	}
	bv = aE
aO:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = bv<<19 | 1610612736
	bw = dV
	bx = ac
	goto aG
aN:
	bv = ac
	goto aO
aI:
	bB = dT
	goto aJ
aK:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(aB == 1) != 0 {
		goto aP
	}
aQ:
	goto aL
aP:
	m.StepsLeft = b - 1
	Fn4461(m, k)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dY = m.G1
	if dY == bC {
		bD = k
		bE = by
		bF = bz
		bG = bC
		goto k
	}
	goto aQ
aM:
	m.G0 = aa + 16
	bH = k
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(w+20))) = c
	*(*int64)(unsafe.Add(a, uint32(w+12))) = 0
	ad = w + 16
	goto H
I:
	ae = 0
	ec = m.G1
	if ec == 2 {
		goto aR
	}
	n = c
	bJ = ae
	bK = ae
	bL = ae
aS:
	el = m.G1
	if el == 2 {
		goto aT
	}
	ag = ae
aU:
	es = m.G1
	if es == 0 {
		goto aV
	}
	aF = bJ
	g = bK
	cf = 0
aW:
	ev = m.G1
	if ev == 0 {
		goto aX
	}
	aG = bL
aY:
	ex = m.G1
	bP = 0
	if base.B2i32(ex == bP)|base.B2i32(ag == bP) != 0 {
		goto aZ
	}
a0:
	ez = m.G1
	if ez == 0 {
		goto a1
	}
	ai = aG
a2:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(ag == 1) != 0 {
		goto a3
	}
	aH = n
a4:
	eD = m.G1
	if eD == 0 {
		goto a5
	}
	bR = aH
	bS = ai
a6:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(ag == 2) != 0 {
		goto a7
	}
a8:
	eG = m.G1
	if eG == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eQ = m.G1
	if eQ == 1 {
		C = w
		D = f
		E = ad
		F = U
		G = d
		H = 2
		goto a
	}
	aL = bT
	goto J
aR:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 16
	eg = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(af)))
	ei = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(af)+12))
	n = eh
	bJ = ek
	bK = ei
	bL = ej
	goto aS
e:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = aK
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aF
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	bT = 0
	goto l
aT:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	ag = er
	goto aU
aV:
	et = m.G0
	bM = et - 32
	m.G0 = bM
	eu = *(*int32)(unsafe.Add(a, _consts[8]))
	aF = eu
	g = bM
	cf = base.I64_extend_i32_u(n)
	goto aW
aX:
	bN = base.I32_wrap_i64(cf)
	ah = d + bN
	if uint32(bN) <= uint32(ah) {
		ai = ah
		goto a2
	}
	m.StepsLeft = b - 1
	ew = Fn4450(m)
	a = m.M
	b = m.StepsLeft
	if ew != 0 {
		bR = n
		bS = ah
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(g+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	aG = ah
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4451(m, aF, 16891142, g)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		aI = n
		aJ = aG
		aK = 0
		goto e
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.StepsLeft = b - 1
	eB = Fn4592(m, ai)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	eC = m.G1
	if eC == bQ {
		aI = n
		aJ = ai
		aK = bQ
		goto e
	}
	aH = eB
	goto a4
a5:
	m.G0 = g + 32
	bT = aH
	goto l
a7:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		aI = bR
		aJ = bS
		aK = 2
		goto e
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL
	goto L
M:
	bU = 0
	eT = m.G1
	if eT == 2 {
		goto ba
	}
	o = e
	am = f
	bV = bU
bb:
	e1 = m.G1
	if e1 == 2 {
		goto bc
	}
	aN = bU
bd:
	e8 = m.G1
	if e8 == 0 {
		goto be
	}
	an = am
	B = bV
bf:
	fd = m.G1
	if B != 0 {
		goto bg
	}
	bX = 1
bh:
	if bX != 0 {
		goto bi
	}
	aQ = B
bj:
	bZ = 1
	fi = m.G1
	if fi != 0 {
		goto bk
	}
	aR = an<<(uint(bZ)%32) | bZ
bl:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(aN == 1) != 0 {
		goto bm
	}
f:
	fv = m.G1
	if fv == 1 {
		C = e
		D = f
		E = ak
		F = al
		G = d
		H = 3
		goto a
	}
	goto N
ba:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 12
	eX = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(aM)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	o = eY
	am = e0
	bV = eZ
	goto bb
m:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = b3
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = o
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = b2
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 12
	goto f
bc:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aN = e7
	goto bd
be:
	if am == 0 {
		goto bn
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(am+68)))
	aO = e9 & 16777215
	if 126 < uint32(aO) {
		goto bo
	}
	bW = aO
bp:
	fa = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = fa&-532676609 | bW<<22
	goto f
bo:
	fb = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = fb | 532676608
	fc = *(*int32)(unsafe.Add(a, _consts[97]))
	an = aO
	B = fc
	goto bf
bn:
	bW = 0
	goto bp
bg:
	bX = fd
	goto bh
bi:
	fe = m.G1
	bY = 0
	if base.B2i32(fe == bY)|base.B2i32(aN == bY) != 0 {
		goto bq
	}
	aP = B
br:
	fh = m.G1
	if fh == 0 {
		goto bs
	}
bt:
	aQ = aP
	goto bj
bq:
	m.StepsLeft = b - 1
	ff = Fn7939(m, 16862160, 8)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		b1 = an
		b2 = B
		b3 = 0
		goto m
	}
	aP = ff
	goto br
bs:
	*(*int32)(unsafe.Add(a, _consts[97])) = aP
	goto bt
bk:
	aR = an
	goto bl
bm:
	m.StepsLeft = b - 1
	fk = Fn8500(m, o, aQ, aR)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	fl = m.G1
	if fl == b0 {
		b1 = aR
		b2 = aQ
		b3 = b0
		goto m
	}
	goto f
O:
	ao = e + 16
	fx = *(*int32)(unsafe.Add(a, uint32(e)))
	b4 = fx & 8192
	if I != 0 {
		goto bu
	}
	if b4 != 0 {
		goto bv
	}
	b6 = ao
bw:
	if c == 0 {
		goto b
	}
	base.MemoryFill(m, b6, int32(0), c)
b:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
	b7 = e + 16
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fA&32 != 0 {
		goto bx
	}
	b8 = b7
by:
	b9 = b8 + c
	fC = 0
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(fC)
	if d < 2 {
		goto n
	}
	if d == 0 {
		goto n
	}
	base.MemoryFill(m, b9, int32(0), d)
n:
	m.G0 = z + 16
	m.StepsLeft = b
	return e
bu:
	if b4 != 0 {
		goto bz
	}
	b5 = ao
bA:
	if c == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, b5, I, c)
	goto b
bz:
	fy = *(*int32)(unsafe.Add(a, uint32(ao)))
	b5 = fy
	goto bA
bv:
	fz = *(*int32)(unsafe.Add(a, uint32(ao)))
	b6 = fz
	goto bw
bx:
	fB = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = fB
	goto by
Q:
	fE = *(*int32)(unsafe.Add(a, _consts[8]))
	aT = fE
	goto R
S:
	m.StepsLeft = b - 1
	Fn3993(m, aT, 16966596, 0)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		C = aT
		D = cb
		E = cc
		F = cd
		G = ce
		H = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7533(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bQ, bR, bS, bT, bU, n, bV, bW, bX, bY, bZ, b0, b1, c, aK int32
	var aL, J, aM, K, o, b2, b3, b4, b5, b6, b7, b8, p, b9, ca, aN int32
	var aO, E, al, q, cb, cc, aP, aQ, L, cd, ce, N, am, cf, aR, an int32
	var cg, ch, ci, cj, ck, O, cl, cm, cn, co, e, F, P, aS, cp, cq int32
	var cr, cs, ct, cu, cv, ao, cw, cx, aT, r, aU, cy, cz, cA, cB, cC int32
	var cD, aV, aW, cE, cF, cG, ap, cH, aq, cI, cJ, aX, aY, cK, cL, cM int32
	var cN, cO, cP, Q, cQ, cR, cS, cT, cU, cV, aZ, u, R, cW, cX, f int32
	var G, ar, cY, a0, a1, S, T, cZ, a2, c0, c1, a3, c2, a4, U, c3 int32
	var a5, a6, c4, c5, as, a7, c6, a8, a9, ba, i, c7, bb, V, c8, W int32
	var c9, da, db, dc, dd, v, de, df, dg, dh, di, dj, at, X, Y, Z int32
	var bc, bd, dk, dl, dm, dn, do, dp, dq, au, dr, ds, av, be, dt, du int32
	var dv, aa, ab, aw, dw, bf, bg, dx, dy, j, dz, dA, bh, ac, ad, ax int32
	var dB, bi, bj, bk, dC, bl, bm, bn, bo, dD, bp, dE, dF, bq, br, bs int32
	var bt, dG, dH, dI, dJ, dK, dL, w, dM, dN, dO, bu, dP, g, dQ, ae int32
	var dR, af, dS, dT, dU, dV, dW, ag, dX, dY, dZ, d0, s, bv, bw, bx int32
	var d1, d2, d3, d4, d5, d6, d7, ah, d8, d9, by, ea, ay, h, eb, bz int32
	var ai, ec, bA, az, ed, bB, ee, ef, aj, eg, eh, bC, ei, aA, ej, bD int32
	var bE, ek, el, em, aB, aC, aD, en, eo, ep, eq, er, es, ak, et, eu int32
	var ev, bF, ew, H, ex, bG, ey, ez, aE, I, aF, aG, aH, aI, aJ, eA int32
	var bH, eB, eC, bI, bJ, d, bK, bL, bM, bN, eD, eE, eF, eG, k, eH int32
	var x, y, z, A, B, C, D, eI, eJ, eK, eL, eM, eN, t, eO, eP int32
	var eQ int32
	var bO, bP int64
	l = 0
	bQ = m.G1
	if bQ == 2 {
		goto p
	}
	c = l0
	aK = l
	aL = l
	J = l
	aM = l
	K = l
	o = l
q:
	b2 = m.G1
	if b2 == 2 {
		goto r
	}
	p = l
s:
	b9 = m.G1
	if b9 == 0 {
		goto t
	}
	E = aK
	al = aL
	q = aM
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	N = E
	am = al
w:
	cf = m.G1
	aR = 0
	if base.B2i32(cf == aR)|base.B2i32(p == aR) != 0 {
		goto x
	}
y:
	cU = m.G1
	if cU == 0 {
		goto z
	}
	u = N
	R = am
A:
	cW = m.G1
	if cW == 0 {
		goto B
	}
	f = R
	G = J
	ar = K
C:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	S = u
	T = ar
E:
	cZ = m.G1
	if T != 0 {
		goto F
	}
	a2 = 1
G:
	if a2 != 0 {
		goto H
	}
	U = S
I:
	c3 = m.G1
	if c3 == 0 {
		goto J
	}
	a8 = U
	a9 = T
K:
	ba = a8
	i = a9
L:
	c7 = m.G1
	if c7 == 0 {
		goto M
	}
	V = ba
N:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(p == 2) != 0 {
		goto O
	}
	g = V
P:
	dQ = m.G1
	if dQ == 0 {
		goto Q
	}
	ae = G
R:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(p == 3) != 0 {
		goto S
	}
	H = o
T:
	ex = m.G1
	if ex == 0 {
		goto U
	}
	aF = g
	aG = f
	aH = ae
	aI = i
	aJ = H
V:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(p == 4) != 0 {
		goto W
	}
	bI = aF
X:
	bJ = c
	d = bI
	bK = aG
	bL = aH
	bM = aI
	bN = aJ
Y:
	eD = m.G1
	if eD == 0 {
		goto Z
	}
aa:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(p == 5) != 0 {
		goto ab
	}
ac:
	k = d
a:
	eH = m.G1
	if eH == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 28
	bU = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	bW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = bV
	aK = b1
	aL = bW
	J = bX
	aM = bY
	K = bZ
	o = b0
	goto q
b:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = D
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(t))) = x
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = C
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 28
	m.StepsLeft = b
	return 0
r:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	p = b8
	goto s
t:
	ca = m.G0
	aN = ca - 16
	m.G0 = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aO
	al = base.B2i32(aO&256 == 0)
	q = aN
	goto u
v:
	if al == 0 {
		goto ae
	}
	cc = base.B2i32(c == 0)
	if c == 0 {
		L = cc
		goto d
	}
	aP = c & 3
	if aP != 0 {
		L = aP
		goto d
	}
	aQ = base.B2i32(E&31 != 26)
	if E&31 != 26 {
		L = aQ
		goto d
	}
	if E&127002 == 53274 {
		L = aQ
		goto d
	}
	k = c
	goto a
ae:
	k = c
	goto a
d:
	cd = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if cd&67633150 != 0 {
		ce = 0
		*(*uint8)(unsafe.Add(a, uint32(q)+11)) = uint8(ce)
		N = q + 11
		am = L
		goto w
	}
	k = c
	goto a
x:
	an = 0
	cg = m.G1
	if cg == 2 {
		goto af
	}
	e = c
	F = 4168
	P = N
	aS = an
ag:
	cp = m.G1
	if cp == 2 {
		goto ah
	}
	ao = an
ai:
	cw = m.G1
	if cw == 0 {
		goto aj
	}
	r = aS
	aU = an
ak:
	cy = m.G1
	if cy == 0 {
		goto al
	}
am:
	cD = m.G1
	aV = 0
	if base.B2i32(cD == aV)|base.B2i32(ao == aV) != 0 {
		goto an
	}
ao:
	cF = m.G1
	if cF == 0 {
		goto g
	}
h:
	cG = m.G1
	if cG == 0 {
		goto ap
	}
	ap = F
aq:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(ao == 1) != 0 {
		goto ar
	}
g:
	cJ = m.G1
	if cJ == 0 {
		goto as
	}
i:
	cT = m.G1
	if cT == 1 {
		x = c
		y = N
		z = am
		A = J
		B = K
		C = o
		D = 0
		goto b
	}
	goto y
af:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(O)))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(O)+8))
	co = *(*int32)(unsafe.Add(a, uint32(O)+12))
	e = cl
	F = cm
	P = cn
	aS = co
	goto ag
j:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aY
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = r
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	goto i
ah:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	ao = cv
	goto ai
aj:
	cx = m.G0
	aT = cx - 16
	m.G0 = aT
	r = aT
	aU = base.B2i32(e == 0)
	goto ak
al:
	if aU != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if cz&30 != 2 {
		goto c
	}
	bO = *(*int64)(unsafe.Add(a, uint32(e+80)))
	if bO == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	cC = Fn3400(m, bO)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		goto h
	}
c:
	goto am
at:
	cA = *(*int32)(unsafe.Add(a, _consts[10]))
	if cA != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	cB = Fn6638(m)
	a = m.M
	b = m.StepsLeft
	if cB != 0 {
		goto c
	}
	goto h
an:
	aW = 1
	m.StepsLeft = b - 1
	Fn8493(m, e, F, P, aW)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == aW {
		aX = F
		aY = 0
		goto j
	}
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	ap = r + 4
	goto aq
ar:
	aq = 1
	m.StepsLeft = b - 1
	Fn8493(m, e, 4672, ap, aq)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == aq {
		aX = ap
		aY = aq
		goto j
	}
	goto g
as:
	m.G0 = r + 16
	goto i
z:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+11)))
	if cV == 1 {
		aZ = *(*int32)(unsafe.Add(a, uint32(c)))
		u = aZ
		R = aZ & 8192
		goto A
	}
	k = c
	goto a
B:
	if R != 0 {
		aF = u
		aG = R
		aH = J
		aI = K
		aJ = o
		goto V
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f = cX
	G = base.B2i32(uint32(u&532676608) < 12582912)
	ar = 1
	goto C
D:
	if G != 0 {
		ba = u
		i = ar
		goto L
	}
	a0 = 127
	a1 = int32(uint32(u)>>22) & a0
	S = a1
	T = base.B2i32(a1 != a0)
	goto E
F:
	a2 = cZ
	goto G
H:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(p == 1) != 0 {
		goto au
	}
	a4 = S
av:
	U = a4
	goto I
au:
	m.StepsLeft = b - 1
	c1 = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	c2 = m.G1
	if c2 == a3 {
		x = c
		y = S
		z = f
		A = G
		B = T
		C = o
		D = a3
		goto b
	}
	a4 = c1
	goto av
J:
	a5 = 0
	if U < a5 {
		as = a5
		goto k
	}
	a6 = U & 16777215
	c4 = *(*int32)(unsafe.Add(a, _consts[13]))
	if c4 <= a6 {
		as = 0
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(a6<<4)+uint32(_consts[14])))
	as = c5
k:
	a7 = as + 12
	c6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = a7
	a9 = c6
	goto K
M:
	bb = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bb
	V = bb
	goto N
O:
	W = 0
	c9 = m.G1
	if c9 == 2 {
		goto aw
	}
	at = V
	X = W
	Y = 8197
	Z = 24
	bc = W
	bd = W
ax:
	dk = m.G1
	if dk == 2 {
		goto ay
	}
	au = W
az:
	dr = m.G1
	if dr == 0 {
		goto aA
	}
	aa = at
	ab = bc
	aw = bd
aB:
	dw = m.G1
	bf = 0
	if base.B2i32(dw == bf)|base.B2i32(au == bf) != 0 {
		goto aC
	}
	j = aa
aD:
	dz = m.G1
	dA = m.G1
	if dA != 0 {
		goto aE
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if j&3 != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if ac&31 != 26 {
		goto e
	}
	if ac&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ac & -131078
	bj = ac
	bk = bh
aF:
	dC = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	bl = bj
	bm = bk
	bn = base.B2i32(dC&64 == 0)
aG:
	if bn != 0 {
		goto aH
	}
	bo = 1
aI:
	if bo != 0 {
		goto aJ
	}
aK:
	dF = m.G1
	if dF == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dP = m.G1
	if dP == 1 {
		x = c
		y = V
		z = f
		A = G
		B = i
		C = o
		D = 2
		goto b
	}
	g = bu
	goto P
aw:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 24
	dd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(v)))
	df = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(v)+16))
	di = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	at = de
	X = dj
	Y = df
	Z = dg
	bc = dh
	bd = di
	goto ax
m:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bt
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aw
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 24
	bu = 0
	goto l
ay:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	au = dq
	goto az
aA:
	ds = m.G0
	av = ds - 16
	m.G0 = av
	be = 12
	dt = *(*int32)(unsafe.Add(a, uint32(at+28)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+be)))
	dv = *(*int32)(unsafe.Add(a, uint32(du+328)))
	aa = dv
	ab = av
	aw = av + be
	goto aB
aC:
	bg = 1
	m.StepsLeft = b - 1
	dx = Fn4460(m, aa, X, Y, bg, Z, aw)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == bg {
		bq = aa
		br = Y
		bs = Z
		bt = 0
		goto m
	}
	j = dx
	goto aD
aE:
	bl = Y
	bm = Z
	bn = X
	goto aG
e:
	ad = int32(uint32(bh-12) >> 2)
	ax = 127
	dB = base.B2i32(uint32(ad) < uint32(ax))
	if uint32(ad) < uint32(ax) {
		goto aM
	}
	bi = ax
aN:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = bi<<19 | 1610612736
	bj = dB
	bk = ad
	goto aF
aM:
	bi = ad
	goto aN
aH:
	bo = dz
	goto aI
aJ:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(au == 1) != 0 {
		goto aO
	}
aP:
	goto aK
aO:
	m.StepsLeft = b - 1
	Fn4461(m, j)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dE = m.G1
	if dE == bp {
		bq = j
		br = bl
		bs = bm
		bt = bp
		goto m
	}
	goto aP
aL:
	m.G0 = ab + 16
	bu = j
	goto l
Q:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+12))) = 0
	ae = g + 16
	goto R
S:
	af = 0
	dS = m.G1
	if dS == 2 {
		goto aQ
	}
	s = f
	bv = af
	bw = af
	bx = af
aR:
	d1 = m.G1
	if d1 == 2 {
		goto aS
	}
	ah = af
aT:
	d8 = m.G1
	if d8 == 0 {
		goto aU
	}
	ay = bv
	h = bw
	bP = 0
aV:
	eb = m.G1
	if eb == 0 {
		goto aW
	}
	az = bx
aX:
	ed = m.G1
	bB = 0
	if base.B2i32(ed == bB)|base.B2i32(ah == bB) != 0 {
		goto aY
	}
aZ:
	ef = m.G1
	if ef == 0 {
		goto a0
	}
	aj = az
a1:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(ah == 1) != 0 {
		goto a2
	}
	aA = s
a3:
	ej = m.G1
	if ej == 0 {
		goto a4
	}
	bD = aA
	bE = aj
a5:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(ah == 2) != 0 {
		goto a6
	}
a7:
	em = m.G1
	if em == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ew = m.G1
	if ew == 1 {
		x = c
		y = g
		z = f
		A = ae
		B = i
		C = o
		D = 3
		goto b
	}
	H = bF
	goto T
aQ:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 16
	dW = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ag)))
	dY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	s = dX
	bv = d0
	bw = dY
	bx = dZ
	goto aR
f:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = aD
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aB
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = ay
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 16
	bF = 0
	goto n
aS:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	ah = d7
	goto aT
aU:
	d9 = m.G0
	by = d9 - 32
	m.G0 = by
	ea = *(*int32)(unsafe.Add(a, _consts[8]))
	ay = ea
	h = by
	bP = base.I64_extend_i32_u(s)
	goto aV
aW:
	bz = base.I32_wrap_i64(bP)
	ai = i + bz
	if uint32(bz) <= uint32(ai) {
		aj = ai
		goto a1
	}
	m.StepsLeft = b - 1
	ec = Fn4450(m)
	a = m.M
	b = m.StepsLeft
	if ec != 0 {
		bD = s
		bE = ai
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(h+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	az = ai
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn4451(m, ay, 16891142, h)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		aB = s
		aC = az
		aD = 0
		goto f
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.StepsLeft = b - 1
	eh = Fn4592(m, aj)
	a = m.M
	b = m.StepsLeft
	bC = 1
	ei = m.G1
	if ei == bC {
		aB = s
		aC = aj
		aD = bC
		goto f
	}
	aA = eh
	goto a3
a4:
	m.G0 = h + 32
	bF = aA
	goto n
a6:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		aB = bD
		aC = bE
		aD = 2
		goto f
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(ae))) = H
	bG = c + 16
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ey&32 != 0 {
		goto a9
	}
	aE = bG
ba:
	I = f + i
	if I == 0 {
		goto o
	}
	if I == 0 {
		goto o
	}
	base.MemoryCopy(m, H, aE, I)
o:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = f
	*(*int32)(unsafe.Add(a, uint32(g+20))) = I - 1
	bJ = I
	d = g
	bK = f
	bL = aE
	bM = i
	bN = H
	goto Y
a9:
	ez = *(*int32)(unsafe.Add(a, uint32(bG)))
	aE = ez
	goto ba
W:
	bH = 1
	m.StepsLeft = b - 1
	eB = Fn7575(m, 0, c, bH)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bH {
		x = c
		y = aF
		z = aG
		A = aH
		B = aI
		C = aJ
		D = 4
		goto b
	}
	bI = eB
	goto X
Z:
	if d == 0 {
		k = d
		goto a
	}
	if d&3 != 0 {
		k = d
		goto a
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eE&8 != 0 {
		k = d
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		x = bJ
		y = d
		z = bK
		A = bL
		B = bM
		C = bN
		D = 5
		goto b
	}
	goto ac
ad:
	m.G0 = q + 16
	m.StepsLeft = b
	return k
}
func Fn7619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aI, aJ, aK, aL, aM, i, aN, aO, aP, aQ, aR, aS, aT, f, c int32
	var j, k, Z, aa, ab, aU, aV, aW, aX, aY, aZ, a0, L, a1, a2, ac int32
	var v, N, d, a3, O, a4, ad, A, p, a5, a6, ae, B, a7, af, ag int32
	var e, ah, ai, q, a8, g, a9, P, C, aj, ba, ak, bb, al, bc, D int32
	var am, E, bd, an, Q, R, ao, be, ap, bf, aq, bg, h, S, ar, as int32
	var T, U, l, n, bh, at, bi, bj, V, bk, w, bl, au, av, aw, x int32
	var F, G, r, bm, ax, s, W, X, H, bn, bo, ay, t, Y, I, bp int32
	var J, bq, br, az, bs, aA, bt, K, bu, aB, u, y, bv, aC, aD, aE int32
	var aF, aG, aH, bw, bx, by, bz, bA, bB, o, bC, bD, bE int32
	z = 0
	aI = m.G1
	if aI == 2 {
		goto k
	}
	f = l0
	c = l1
	j = l2
	k = l3
	Z = z
	aa = z
	ab = z
l:
	aU = m.G1
	if aU == 2 {
		goto m
	}
	L = z
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	v = Z
	N = aa
	d = ab
p:
	a3 = m.G1
	if a3 == 0 {
		goto q
	}
	A = v
	p = N
r:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	B = A
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	ag = B
v:
	e = f
	ah = ag
	ai = p
	q = d
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	T = e
	U = ah
	l = ai
	n = q
y:
	bh = m.G1
	at = 0
	if base.B2i32(bh == at)|base.B2i32(L == at) != 0 {
		goto z
	}
	V = T
A:
	bk = m.G1
	if bk == 0 {
		goto B
	}
	av = V
	aw = U
C:
	x = av
	F = aw
	G = l
	r = n
c:
	bm = m.G1
	if bm == 0 {
		goto D
	}
	s = x
	W = F
	X = G
	H = r
d:
	bn = m.G1
	if bn == 0 {
		goto E
	}
	ay = W
F:
	t = s
	Y = ay
	I = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = m.G1
	if bp == 0 {
		goto H
	}
	J = I
I:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(L == 1) != 0 {
		goto J
	}
	aA = Y
K:
	bt = m.G1
	if bt == 0 {
		goto L
	}
	aB = t
M:
	u = aB
	y = J
b:
	bv = m.G1
	if bv == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = aN
	c = aT
	j = aO
	k = aP
	Z = aQ
	aa = aR
	ab = aS
	goto l
e:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = aH
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aG
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 28
	m.StepsLeft = b
	return 0
m:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	L = a0
	goto n
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(k+8)))
	v = ac
	N = base.B2i32(ac != 1)
	d = a2
	goto p
q:
	if N == 0 {
		goto O
	}
	O = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if v == O {
		goto P
	}
	A = base.B2i32(O != 1)
	p = O
	goto r
O:
	u = f + d
	y = d
	goto b
P:
	a4 = base.I32_div_s(c-f, v)
	if a4 < d {
		goto Q
	}
	ad = v*d + f
R:
	u = ad
	y = d
	goto b
Q:
	ad = c
	goto R
s:
	if A != 0 {
		s = f
		W = A
		X = p
		H = d
		goto d
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k+71))))
	ae = a6 & 1
	if ae != 0 {
		s = f
		W = ae
		X = p
		H = d
		goto d
	}
	B = base.B2i32(uint32(c) <= uint32(f))
	goto t
u:
	if B != 0 {
		x = f
		F = B
		G = p
		r = d
		goto c
	}
	af = base.B2i32(d <= 0)
	if d <= 0 {
		x = f
		F = af
		G = p
		r = d
		goto c
	}
	ag = af
	goto v
x:
	g = e + q
	if uint32(c) < uint32(g) {
		goto S
	}
	if uint32(e) < uint32(g) {
		goto T
	}
U:
	if uint32(q) < 4 {
		R = e
		goto f
	}
	P = e & 3
	if P != 0 {
		goto V
	}
	D = e
W:
	am = g - 3
	if uint32(am) <= uint32(D) {
		R = D
		goto f
	}
	E = D
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	an = bd & -2139062144
	if an != 0 {
		goto Y
	}
	Q = E + 4
	if uint32(Q) < uint32(am) {
		E = Q
		goto X
	}
	R = Q
f:
	switch g - R - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto Z
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	m.StepsLeft = b
	return g
S:
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	m.StepsLeft = b
	return c
j:
	ar = e + q
	as = S ^ -1
	T = ar
	U = as
	l = S
	n = ar + as
	goto y
T:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if a9 < 0 {
		S = e
		goto j
	}
	goto U
a:
	if h != 0 {
		S = h
		goto j
	}
	goto i
V:
	C = e - P + 4
	switch P - 2 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	aj = C - 3
	ba = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if ba < 0 {
		h = aj
		goto a
	}
aa:
	ak = C - 2
	bb = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if bb < 0 {
		h = ak
		goto a
	}
ab:
	al = C - 1
	bc = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	if bc < 0 {
		h = al
		goto a
	}
	D = C
	goto W
Y:
	h = int32(uint32(base.I32_ctz(an))>>3) + E
	goto a
g:
	aq = g - 1
	bg = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	if 0 <= bg {
		goto i
	}
	h = aq
	goto a
h:
	ap = g - 2
	bf = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if bf < 0 {
		h = ap
		goto a
	}
	goto g
Z:
	ao = g - 3
	be = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	if be < 0 {
		h = ao
		goto a
	}
	goto h
z:
	m.StepsLeft = b - 1
	bi = Fn3608(m, l, c, k)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		aD = T
		aE = U
		aF = l
		aG = n
		aH = 0
		goto e
	}
	V = bi
	goto A
B:
	w = V + l
	bl = base.B2i32(uint32(c) <= uint32(w))
	if uint32(c) <= uint32(w) {
		x = w
		F = bl
		G = l
		r = n
		goto c
	}
	au = base.B2i32(0 < n)
	if 0 < n {
		e = w
		ah = au
		ai = l
		q = n
		goto w
	}
	av = w
	aw = au
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	if r != 0 {
		goto ac
	}
	ax = x
ad:
	m.StepsLeft = b
	return ax
ac:
	ax = c
	goto ad
E:
	bo = base.B2i32(uint32(c) <= uint32(s))
	if uint32(c) <= uint32(s) {
		u = s
		y = H
		goto b
	}
	ay = bo
	goto F
H:
	if I != 0 {
		J = I - 1
		goto I
	}
	u = t
	y = -1
	goto b
J:
	m.StepsLeft = b - 1
	br = Fn3608(m, t, c, k)
	a = m.M
	b = m.StepsLeft
	az = 1
	bs = m.G1
	if bs == az {
		aD = t
		aE = Y
		aF = X
		aG = J
		aH = az
		goto e
	}
	aA = br
	goto K
L:
	K = t + aA
	bu = base.B2i32(uint32(K) < uint32(c))
	if uint32(K) < uint32(c) {
		t = K
		Y = bu
		I = J
		goto G
	}
	aB = K
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if uint32(c) < uint32(u) {
		goto ae
	}
	aC = u
af:
	m.StepsLeft = b
	return aC
ae:
	aC = c
	goto af
}
func Fn8075(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aO, aP, aQ, aR, aS, l, aT, aU, aV, aW, aX, aY, c, aj, ak int32
	var f, al, N, aZ, a0, a1, a2, a3, a4, a5, h, a6, a7, am, an, ao int32
	var C, d, i, a8, D, ap, aq, E, n, a9, e, ba, ar, as, bb, at int32
	var au, O, F, j, o, bc, G, P, Q, bd, av, be, bf, aw, bg, ax int32
	var bh, g, ay, az, H, x, aA, aB, R, aC, aD, aE, S, I, T, U int32
	var bi, aF, bj, aG, aH, aI, aJ, aK, bk, aL, V, W, X, Y, bl, bm int32
	var J, bn, bo, bp, Z, K, aa, ab, ac, bq, br, bs, bt, y, z, p int32
	var A, B, bu, bv, bw, ad, ae, L, af, ag, bx, by, ah, ai, bz, bA int32
	var bB, q, r, s, t, u, v, bC, bD, bE, bF, bG, bH, w, bI, bJ int32
	var bK int32
	var bL, bM, aM, aN int64
	k = 0
	aO = m.G1
	if aO == 2 {
		goto e
	}
	c = l0
	aj = k
	ak = k
	f = k
	al = k
	N = k
f:
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	h = k
h:
	a6 = m.G1
	if a6 == 0 {
		goto i
	}
	C = aj
	d = ak
	i = al
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	E = C
	n = N
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	O = E
	F = d
	j = f
	o = n
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
	Q = O
p:
	bd = m.G1
	av = 0
	if base.B2i32(bd == av)|base.B2i32(h == av) != 0 {
		goto q
	}
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	aw = Q
t:
	bg = m.G1
	if bg == 0 {
		goto u
	}
	S = c
	I = aw
	T = F
	U = o
v:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	aG = S
	aH = I
	aI = T
	aJ = j
	aK = U
y:
	bk = m.G1
	if bk == 0 {
		goto z
	}
	aL = aG
	V = aH
	W = aI
	X = aJ
	Y = aK
A:
	bl = m.G1
	if bl == 0 {
		goto B
	}
	J = aL
C:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
E:
	bp = m.G1
	if bp == 0 {
		goto F
	}
	Z = J
	K = V
	aa = W
	ab = X
	ac = Y
G:
	bq = m.G1
	if bq == 0 {
		goto H
	}
I:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
K:
	bt = m.G1
	if bt == 0 {
		goto L
	}
	y = Z
	z = K
	p = aa
	A = ab
	B = ac
b:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	ad = y
	ae = z
	L = p
	af = A
	ag = B
c:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	ah = ad
	ai = ae
Q:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 5) != 0 {
		goto R
	}
S:
	bB = m.G1
	if bB == 0 {
		goto T
	}
	m.StepsLeft = b
	return
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	c = aT
	aj = aU
	ak = aV
	f = aY
	al = aW
	N = aX
	goto f
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = v
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = t
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 24
	m.StepsLeft = b
	return
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	h = a5
	goto h
i:
	a7 = m.G0
	am = a7 - 32
	m.G0 = am
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ao = 8
	bL = *(*int64)(unsafe.Add(a, uint32(an+ao)))
	bM = *(*int64)(unsafe.Add(a, uint32(c+ao)))
	C = base.B2i32(bL != bM)
	d = an
	i = am
	goto j
k:
	if C != 0 {
		aL = c
		V = C
		W = d
		X = f
		Y = N
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = base.B2i32(D <= 0)
	if D <= 0 {
		Z = c
		K = D
		aa = d
		ab = f
		ac = ap
		goto G
	}
	aq = D - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	E = aq
	n = ap
	goto l
m:
	if E != 0 {
		aG = c
		aH = E
		aI = d
		aJ = f
		aK = n
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ba = base.B2i32(e == 0)
	if e == 0 {
		y = c
		z = ba
		p = e
		A = f
		B = n
		goto b
	}
	ar = e & 3
	if ar != 0 {
		y = c
		z = ar
		p = e
		A = f
		B = n
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	bb = base.B2i32(as&31 != 12)
	if as&31 != 12 {
		y = c
		z = bb
		p = e
		A = f
		B = n
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+16)))
	au = at & -2
	O = au
	F = e
	j = au
	o = at
	goto n
o:
	G = O
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 18084512 {
		aw = G
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if P != 0 {
		G = P
		goto U
	}
	Q = P
	goto p
q:
	m.StepsLeft = b - 1
	Fn4019(m, j, 18084512)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		q = c
		r = Q
		s = F
		t = j
		u = o
		v = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ax = F + 20
	if o&1 == 0 {
		goto V
	}
	g = ax
W:
	aM = *(*int64)(unsafe.Add(a, uint32(g)))
	if aM == 0 {
		goto X
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+16)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	aN = *(*int64)(unsafe.Add(a, uint32(ay+32)))
	if aN == 0 {
		goto d
	}
	if aM == aN {
		goto d
	}
	ad = az
	ae = g
	L = 16830901
	af = j
	ag = o
	goto c
V:
	bh = *(*int32)(unsafe.Add(a, uint32(ax)))
	g = bh
	goto W
X:
	ad = c
	ae = g
	L = 16901415
	af = j
	ag = o
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	H = az + 208
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(H)))
	if x == 0 {
		goto Z
	}
	if g != x {
		H = x + 12
		goto Y
	}
Z:
	aA = 0
	aB = base.B2i32(x == aA)
	if aB == aA {
		goto aa
	}
	aD = aB
	aE = x
ab:
	S = aD
	I = g
	T = aE
	U = H
	goto v
aa:
	R = g + 12
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aC
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	aD = aC
	aE = R
	goto ab
w:
	m.StepsLeft = b - 1
	Fn8028(m, I)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bj = m.G1
	if bj == aF {
		q = S
		r = I
		s = T
		t = j
		u = U
		v = aF
		goto a
	}
	goto x
z:
	m.G0 = i + 32
	m.StepsLeft = b
	return
B:
	bm = *(*int32)(unsafe.Add(a, _consts[98]))
	J = bm
	goto C
D:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16828465, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		q = J
		r = V
		s = W
		t = X
		u = Y
		v = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	goto I
J:
	m.StepsLeft = b - 1
	Fn4013(m, 16904647, i)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		q = Z
		r = K
		s = aa
		t = ab
		u = ac
		v = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn4020(m, p, 16782526)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		q = y
		r = z
		s = p
		t = A
		u = B
		v = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = L
	by = *(*int32)(unsafe.Add(a, _consts[98]))
	ah = by
	ai = i + 16
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, ah, 16819710, ai)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		q = ah
		r = ai
		s = L
		t = af
		u = ag
		v = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8212(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, bZ, b0, b1, b2, b3, l, b4, b5, b6, b7, b8, I, ai, B, J int32
	var aM, b9, ca, cb, cc, cd, ce, cf, g, cg, ch, aN, Q, K, ci, R int32
	var cj, aO, aj, ck, aP, aQ, cl, cm, cn, co, cp, ak, cq, aR, cr, cs int32
	var ct, cu, cv, cw, cx, aS, cy, aT, cz, S, cA, aU, aV, cB, cC, d int32
	var cD, aW, aX, aY, cE, aZ, cF, cG, cH, cI, cJ, cK, cL, al, cM, cN int32
	var cO, am, cP, an, cQ, a0, cR, a1, a2, ao, cS, a3, cT, cU, cV, cW int32
	var cX, ap, cY, a4, cZ, c0, c1, c2, c3, c4, c5, a5, c6, a6, c7, T int32
	var c8, a7, a8, c9, da, e, db, a9, ba, bb, dc, bc, dd, de, df, dg int32
	var dh, di, dj, aq, dk, dl, dm, ar, bd, dn, as, do, be, dp, bf, n int32
	var dq, U, dr, bg, bh, at, ds, bi, dt, du, dv, dw, dx, au, dy, bj int32
	var dz, dA, dB, dC, dD, dE, dF, bk, dG, bl, dH, V, dI, bm, bn, dJ int32
	var dK, f, dL, bo, bp, bq, dM, br, dN, dO, dP, dQ, dR, dS, dT, av int32
	var dU, dV, dW, aw, dX, ax, dY, bs, dZ, bt, C, d0, D, d1, bu, ay int32
	var bv, az, bw, W, X, d2, aA, d3, d4, d5, d6, d7, aB, d8, d9, ea int32
	var L, bx, by, eb, ec, ed, ee, ef, eg, eh, bz, ei, bA, ej, Y, Z int32
	var ek, bB, aC, el, em, o, en, aD, bC, eo, bD, bE, ep, eq, er, es int32
	var et, eu, aE, ev, ew, ex, bF, ey, aF, ez, c, p, eA, E, eB, eC int32
	var eD, eE, eF, aG, eG, F, eH, eI, bG, eJ, eK, bH, N, aa, ab, eL int32
	var eM, eN, q, r, s, t, eO, eP, eQ, eR, eS, eT, u, eU, eV, eW int32
	var bI, eX, eY, bJ, bK, bL, bM, aH, ac, bN, bO, ad, ae, aI, bP, bQ int64
	var af, aJ, eZ, e0, v, bR, bS, h, O, i, e1, e2, w, bT, bU, j int64
	var bV, aK, e3, bW, G, x, ag, P, e4, e5, y, bX, bY, k, aL, H int64
	var z, A int64
	ah = 0
	bI = 0
	bZ = m.G1
	if bZ == 2 {
		goto k
	}
	I = l0
	ai = l1
	B = l2
	J = ah
	aM = ah
	bJ = bI
	bK = bI
l:
	b9 = m.G1
	if b9 == 2 {
		goto m
	}
	g = ah
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	Q = ai
	K = aM
	aH = bJ
	ac = bK
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	R = Q
	ad = aH
	ae = ac
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	aj = R
	af = ad
	aJ = ae
t:
	ck = m.G1
	aP = 0
	if base.B2i32(ck == aP)|base.B2i32(g == aP) != 0 {
		goto u
	}
	an = aj
v:
	cQ = m.G1
	if cQ == 0 {
		goto w
	}
	a0 = an
	O = af
	i = aJ
x:
	cR = m.G1
	if cR == 0 {
		goto y
	}
	ao = a0
z:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	as = ao
B:
	do = m.G1
	if do == 0 {
		n = as
		G = O
		x = i
		goto h
	}
	be = as
	bV = O
	aK = i
C:
	dp = m.G1
	if dp == 0 {
		goto D
	}
	bf = be
	bW = bV
E:
	n = bf
	G = bW
	x = aK
h:
	dq = m.G1
	if dq != 0 {
		goto F
	}
	U = base.B2i32(G&1 == 0)
G:
	dr = m.G1
	if dr == 0 {
		goto H
	}
	at = U
	P = G
I:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	ax = at
K:
	dY = m.G1
	if dY == 0 {
		C = ax
		H = P
		goto i
	}
	bs = ax
	aL = P
L:
	dZ = m.G1
	if dZ != 0 {
		goto M
	}
	bt = base.I32_wrap_i64(aL)
N:
	C = bt
	H = aL
i:
	d0 = m.G1
	if d0 != 0 {
		goto O
	}
	D = base.B2i32(n&C&1 == 0)
P:
	d1 = m.G1
	if d1 == 0 {
		goto Q
	}
	W = n
	X = C
R:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	aF = W
T:
	ez = m.G1
	if ez == 0 {
		N = aF
		aa = X
		ab = D
		goto b
	}
	c = aF
	p = X
U:
	eA = m.G1
	if eA != 0 {
		goto V
	}
	E = base.B2i32(c == 0)
W:
	eB = m.G1
	if eB == 0 {
		goto X
	}
Y:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
	aG = c
aa:
	eG = m.G1
	if eG == 0 {
		N = aG
		aa = p
		ab = E
		goto b
	}
	F = aG
c:
	eH = m.G1
	if eH == 0 {
		goto ab
	}
ac:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
	bH = F
ae:
	N = bH
	aa = p
	ab = E
b:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
d:
	eN = m.G1
	if eN == 0 {
		goto ag
	}
ah:
	m.StepsLeft = b
	return
k:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 36
	b3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eX = *(*int64)(unsafe.Add(a, uint32(l)+12))
	eY = *(*int64)(unsafe.Add(a, uint32(l)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = b4
	ai = b8
	B = b5
	J = b6
	aM = b7
	bJ = eX
	bK = eY
	goto l
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = t
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = K
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 36
	m.StepsLeft = b
	return
m:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	g = cf
	goto n
o:
	ch = m.G0
	aN = ch - 16
	m.G0 = aN
	bL = *(*int64)(unsafe.Add(a, uint32(ai)))
	bM = bL & 1
	Q = base.B2i32(bM == 0)
	K = aN
	aH = bM
	ac = bL
	goto p
q:
	if Q != 0 {
		be = Q
		bV = aH
		aK = ac
		goto C
	}
	bN = 1
	bO = *(*int64)(unsafe.Add(a, uint32(B)))
	R = base.B2i32(bO&bN == 0)
	ad = bO
	ae = ac >> (uint(bN) % 64)
	goto r
s:
	if R != 0 {
		a0 = R
		O = ad
		i = ae
		goto x
	}
	aI = ae + ad>>1
	bP = aI - -4611686018427387904
	aO = base.B2i32(bP < 0)
	if aO != 0 {
		aj = aO
		af = aI
		aJ = bP
		goto t
	}
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(I))) = aI<<(uint(bQ)%64) | bQ
	goto d
u:
	aQ = 0
	cl = m.G1
	if cl == 2 {
		goto ai
	}
	v = af
	aR = aQ
	bR = 0
aj:
	cr = m.G1
	if cr == 2 {
		goto ak
	}
	aS = aQ
al:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	S = aR
	h = bR
an:
	cA = m.G1
	aU = 0
	if base.B2i32(cA == aU)|base.B2i32(aS == aU) != 0 {
		goto ao
	}
	d = S
ap:
	cD = m.G1
	if cD == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		q = aj
		r = B
		s = J
		z = af
		A = aJ
		t = 0
		goto a
	}
	an = am
	goto v
ai:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cp)))
	eZ = *(*int64)(unsafe.Add(a, uint32(ak)))
	e0 = *(*int64)(unsafe.Add(a, uint32(ak)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	v = eZ
	aR = cq
	bR = e0
	goto aj
ar:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(al))) = v
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(al)+12)) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	am = 0
	goto e
ak:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aS = cx
	goto al
am:
	if !(uint64(v+1073741824) <= 2147483647) {
		bS = v >> 63
		cz = *(*int32)(unsafe.Add(a, _consts[51]))
		S = cz
		h = bS ^ v - bS
		goto an
	}
	aT = 1
	am = base.I32_wrap_i64(v)<<(uint(aT)%32) | aT
	goto e
ao:
	aV = 1
	m.StepsLeft = b - 1
	cB = Fn3252(m, S, 2, aV)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == aV {
		goto ar
	}
	d = cB
	goto ap
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW&16384 != 0 {
		goto as
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(cE))) = h
	if 4294967296 <= uint64(h) {
		goto at
	}
	aZ = base.B2i32(base.I32_wrap_i64(h) != 0)
au:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aZ
av:
	if v < 0 {
		goto aw
	}
ax:
	am = d
	goto e
as:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = h
	if base.I32_wrap_i64(h) != 0 {
		goto ay
	}
	aX = 0
az:
	if 4294967296 <= uint64(h) {
		goto aA
	}
	aY = aX
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = aW&-16744449 | aY
	goto av
ay:
	aX = 32768
	goto az
aA:
	aY = 65536
	goto aB
at:
	aZ = 2
	goto au
aw:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cF & -8193
	goto ax
w:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(an)
	goto d
y:
	a1 = base.B2i32(2147483647 < uint64(i+1073741824))
	if a1 != 0 {
		ao = a1
		goto z
	}
	a2 = 1
	n = base.I32_wrap_i64(i)<<(uint(a2)%32) | a2
	G = O
	x = i
	goto h
A:
	a3 = 0
	cT = m.G1
	if cT == 2 {
		goto aC
	}
	w = i
	a4 = a3
	bT = 0
aD:
	cZ = m.G1
	if cZ == 2 {
		goto aE
	}
	a5 = a3
aF:
	c6 = m.G1
	if c6 == 0 {
		goto aG
	}
	T = a4
	j = bT
aH:
	c8 = m.G1
	a7 = 0
	if base.B2i32(c8 == a7)|base.B2i32(a5 == a7) != 0 {
		goto aI
	}
	e = T
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bd = 1
	dn = m.G1
	if dn == bd {
		q = ao
		r = B
		s = J
		z = O
		A = i
		t = bd
		goto a
	}
	as = ar
	goto B
aC:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 20
	cX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cX)))
	e1 = *(*int64)(unsafe.Add(a, uint32(ap)))
	e2 = *(*int64)(unsafe.Add(a, uint32(ap)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	w = e1
	a4 = cY
	bT = e2
	goto aD
aL:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(aq)+12)) = j
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	ar = 0
	goto f
aE:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a5 = c5
	goto aF
aG:
	if !(uint64(w+1073741824) <= 2147483647) {
		bU = w >> 63
		c7 = *(*int32)(unsafe.Add(a, _consts[51]))
		T = c7
		j = bU ^ w - bU
		goto aH
	}
	a6 = 1
	ar = base.I32_wrap_i64(w)<<(uint(a6)%32) | a6
	goto f
aI:
	a8 = 1
	m.StepsLeft = b - 1
	c9 = Fn3252(m, T, 2, a8)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == a8 {
		goto aL
	}
	e = c9
	goto aJ
aK:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a9&16384 != 0 {
		goto aM
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(dc))) = j
	if 4294967296 <= uint64(j) {
		goto aN
	}
	bc = base.B2i32(base.I32_wrap_i64(j) != 0)
aO:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bc
aP:
	if w < 0 {
		goto aQ
	}
aR:
	ar = e
	goto f
aM:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = j
	if base.I32_wrap_i64(j) != 0 {
		goto aS
	}
	ba = 0
aT:
	if 4294967296 <= uint64(j) {
		goto aU
	}
	bb = ba
aV:
	*(*int32)(unsafe.Add(a, uint32(e))) = a9&-16744449 | bb
	goto aP
aS:
	ba = 32768
	goto aT
aU:
	bb = 65536
	goto aV
aN:
	bc = 2
	goto aO
aQ:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dd & -8193
	goto aR
D:
	e3 = *(*int64)(unsafe.Add(a, uint32(B)))
	bf = base.I32_wrap_i64(aK)
	bW = e3
	goto E
F:
	U = B
	goto G
H:
	if U != 0 {
		bs = U
		aL = G
		goto L
	}
	ag = G >> 1
	bg = base.B2i32(2147483647 < uint64(ag+1073741824))
	if bg != 0 {
		at = bg
		P = ag
		goto I
	}
	bh = 1
	C = base.I32_wrap_i64(ag)<<(uint(bh)%32) | bh
	H = ag
	goto i
J:
	bi = 0
	dt = m.G1
	if dt == 2 {
		goto aW
	}
	y = P
	bj = bi
	bX = 0
aX:
	dz = m.G1
	if dz == 2 {
		goto aY
	}
	bk = bi
aZ:
	dG = m.G1
	if dG == 0 {
		goto a0
	}
	V = bj
	k = bX
a1:
	dI = m.G1
	bm = 0
	if base.B2i32(dI == bm)|base.B2i32(bk == bm) != 0 {
		goto a2
	}
	f = V
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dX = m.G1
	if dX == 1 {
		q = n
		r = at
		s = J
		z = P
		A = x
		t = 2
		goto a
	}
	ax = aw
	goto K
aW:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 20
	dx = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dx)))
	e4 = *(*int64)(unsafe.Add(a, uint32(au)))
	e5 = *(*int64)(unsafe.Add(a, uint32(au)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(au)+8))
	y = e4
	bj = dy
	bX = e5
	goto aX
a5:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(av))) = y
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = k
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 20
	aw = 0
	goto g
aY:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bk = dF
	goto aZ
a0:
	if !(uint64(y+1073741824) <= 2147483647) {
		bY = y >> 63
		dH = *(*int32)(unsafe.Add(a, _consts[51]))
		V = dH
		k = bY ^ y - bY
		goto a1
	}
	bl = 1
	aw = base.I32_wrap_i64(y)<<(uint(bl)%32) | bl
	goto g
a2:
	bn = 1
	m.StepsLeft = b - 1
	dJ = Fn3252(m, V, 2, bn)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bn {
		goto a5
	}
	f = dJ
	goto a3
a4:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo&16384 != 0 {
		goto a6
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(dM))) = k
	if 4294967296 <= uint64(k) {
		goto a7
	}
	br = base.B2i32(base.I32_wrap_i64(k) != 0)
a8:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = br
a9:
	if y < 0 {
		goto ba
	}
bb:
	aw = f
	goto g
a6:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = k
	if base.I32_wrap_i64(k) != 0 {
		goto bc
	}
	bp = 0
bd:
	if 4294967296 <= uint64(k) {
		goto be
	}
	bq = bp
bf:
	*(*int32)(unsafe.Add(a, uint32(f))) = bo&-16744449 | bq
	goto a9
bc:
	bp = 32768
	goto bd
be:
	bq = 65536
	goto bf
a7:
	br = 2
	goto a8
ba:
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dN & -8193
	goto bb
M:
	bt = bs
	goto N
O:
	D = J
	goto P
Q:
	if D != 0 {
		c = n
		p = C
		goto U
	}
	bu = 1
	ay = n>>(uint(bu)%32) + C>>(uint(bu)%32)
	bv = 0
	az = base.B2i32(ay+1073741824 < bv)
	if az != bv {
		W = ay
		X = az
		goto R
	}
	bw = 1
	N = ay<<(uint(bw)%32) | bw
	aa = az
	ab = D
	goto b
S:
	aA = 0
	d3 = m.G1
	if d3 == 2 {
		goto bg
	}
	L = W
	bx = aA
	by = aA
bh:
	eb = m.G1
	if eb == 2 {
		goto bi
	}
	bz = aA
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	Y = bx
	Z = by
bl:
	ek = m.G1
	bB = 0
	if base.B2i32(ek == bB)|base.B2i32(bz == bB) != 0 {
		goto bm
	}
	o = Y
bn:
	en = m.G1
	if en == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ey = m.G1
	if ey == 1 {
		q = W
		r = X
		s = D
		z = H
		A = x
		t = 3
		goto a
	}
	aF = bF
	goto T
bg:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	L = d8
	bx = d9
	by = ea
	goto bh
bp:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = L
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = Z
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	bF = 0
	goto j
bi:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bz = eh
	goto bj
bk:
	bA = L >> 31
	ej = *(*int32)(unsafe.Add(a, _consts[51]))
	Y = ej
	Z = bA ^ L - bA
	goto bl
bm:
	aC = 1
	m.StepsLeft = b - 1
	el = Fn3252(m, Y, aC, aC)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == aC {
		goto bp
	}
	o = el
	goto bn
bo:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if aD&16384 != 0 {
		goto bq
	}
	eo = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = Z
	bD = aD
	bE = 1
br:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bE
	if L < 0 {
		goto bs
	}
bt:
	bF = o
	goto j
bq:
	bC = aD&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	bD = bC
	bE = Z
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(o))) = bD & -8193
	goto bt
V:
	E = D
	goto W
X:
	if E != 0 {
		F = c
		goto c
	}
	if c&3 != 0 {
		F = c
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if eC&31 != 10 {
		F = c
		goto c
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	eE = Fn3309(m, c, p)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		q = c
		r = p
		s = E
		z = H
		A = x
		t = 4
		goto a
	}
	aG = eE
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	goto ac
ad:
	bG = 1
	m.StepsLeft = b - 1
	eJ = Fn8625(m, F, 43, bG, K)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bG {
		q = F
		r = p
		s = E
		z = H
		A = x
		t = 5
		goto a
	}
	bH = eJ
	goto ae
af:
	m.StepsLeft = b - 1
	Fn8221(m, I, N)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		q = N
		r = aa
		s = ab
		z = H
		A = x
		t = 6
		goto a
	}
	goto d
ag:
	m.G0 = K + 16
	goto ah
}
func Fn8234(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, bZ, b0, b1, b2, b3, l, b4, b5, b6, b7, b8, I, ai, B, J int32
	var aM, b9, ca, cb, cc, cd, ce, cf, g, cg, ch, aN, Q, K, ci, R int32
	var cj, aO, aj, ck, aP, aQ, cl, cm, cn, co, cp, ak, cq, aR, cr, cs int32
	var ct, cu, cv, cw, cx, aS, cy, aT, cz, S, cA, aU, aV, cB, cC, d int32
	var cD, aW, aX, aY, cE, aZ, cF, cG, cH, cI, cJ, cK, cL, al, cM, cN int32
	var cO, am, cP, an, cQ, a0, cR, a1, a2, ao, cS, a3, cT, cU, cV, cW int32
	var cX, ap, cY, a4, cZ, c0, c1, c2, c3, c4, c5, a5, c6, a6, c7, T int32
	var c8, a7, a8, c9, da, e, db, a9, ba, bb, dc, bc, dd, de, df, dg int32
	var dh, di, dj, aq, dk, dl, dm, ar, bd, dn, as, do, be, dp, bf, n int32
	var dq, U, dr, bg, bh, at, ds, bi, dt, du, dv, dw, dx, au, dy, bj int32
	var dz, dA, dB, dC, dD, dE, dF, bk, dG, bl, dH, V, dI, bm, bn, dJ int32
	var dK, f, dL, bo, bp, bq, dM, br, dN, dO, dP, dQ, dR, dS, dT, av int32
	var dU, dV, dW, aw, dX, ax, dY, bs, dZ, bt, C, d0, D, d1, bu, ay int32
	var bv, az, bw, W, X, d2, aA, d3, d4, d5, d6, d7, aB, d8, d9, ea int32
	var L, bx, by, eb, ec, ed, ee, ef, eg, eh, bz, ei, bA, ej, Y, Z int32
	var ek, bB, aC, el, em, o, en, aD, bC, eo, bD, bE, ep, eq, er, es int32
	var et, eu, aE, ev, ew, ex, bF, ey, aF, ez, c, p, eA, E, eB, eC int32
	var eD, eE, eF, aG, eG, F, eH, eI, bG, eJ, eK, bH, N, aa, ab, eL int32
	var eM, eN, q, r, s, t, eO, eP, eQ, eR, eS, eT, u, eU, eV, eW int32
	var bI, eX, eY, bJ, bK, bL, bM, aH, ac, bN, bO, ad, ae, aI, bP, bQ int64
	var af, aJ, eZ, e0, v, bR, bS, h, O, i, e1, e2, w, bT, bU, j int64
	var bV, aK, e3, bW, G, x, ag, P, e4, e5, y, bX, bY, k, aL, H int64
	var z, A int64
	ah = 0
	bI = 0
	bZ = m.G1
	if bZ == 2 {
		goto k
	}
	I = l0
	ai = l1
	B = l2
	J = ah
	aM = ah
	bJ = bI
	bK = bI
l:
	b9 = m.G1
	if b9 == 2 {
		goto m
	}
	g = ah
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	Q = ai
	K = aM
	aH = bJ
	ac = bK
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	R = Q
	ad = aH
	ae = ac
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	aj = R
	af = ad
	aJ = ae
t:
	ck = m.G1
	aP = 0
	if base.B2i32(ck == aP)|base.B2i32(g == aP) != 0 {
		goto u
	}
	an = aj
v:
	cQ = m.G1
	if cQ == 0 {
		goto w
	}
	a0 = an
	O = af
	i = aJ
x:
	cR = m.G1
	if cR == 0 {
		goto y
	}
	ao = a0
z:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	as = ao
B:
	do = m.G1
	if do == 0 {
		n = as
		G = O
		x = i
		goto h
	}
	be = as
	bV = O
	aK = i
C:
	dp = m.G1
	if dp == 0 {
		goto D
	}
	bf = be
	bW = bV
E:
	n = bf
	G = bW
	x = aK
h:
	dq = m.G1
	if dq != 0 {
		goto F
	}
	U = base.B2i32(G&1 == 0)
G:
	dr = m.G1
	if dr == 0 {
		goto H
	}
	at = U
	P = G
I:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	ax = at
K:
	dY = m.G1
	if dY == 0 {
		C = ax
		H = P
		goto i
	}
	bs = ax
	aL = P
L:
	dZ = m.G1
	if dZ != 0 {
		goto M
	}
	bt = base.I32_wrap_i64(aL)
N:
	C = bt
	H = aL
i:
	d0 = m.G1
	if d0 != 0 {
		goto O
	}
	D = base.B2i32(n&C&1 == 0)
P:
	d1 = m.G1
	if d1 == 0 {
		goto Q
	}
	W = n
	X = C
R:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	aF = W
T:
	ez = m.G1
	if ez == 0 {
		N = aF
		aa = X
		ab = D
		goto b
	}
	c = aF
	p = X
U:
	eA = m.G1
	if eA != 0 {
		goto V
	}
	E = base.B2i32(c == 0)
W:
	eB = m.G1
	if eB == 0 {
		goto X
	}
Y:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
	aG = c
aa:
	eG = m.G1
	if eG == 0 {
		N = aG
		aa = p
		ab = E
		goto b
	}
	F = aG
c:
	eH = m.G1
	if eH == 0 {
		goto ab
	}
ac:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
	bH = F
ae:
	N = bH
	aa = p
	ab = E
b:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
d:
	eN = m.G1
	if eN == 0 {
		goto ag
	}
ah:
	m.StepsLeft = b
	return
k:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 36
	b3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eX = *(*int64)(unsafe.Add(a, uint32(l)+12))
	eY = *(*int64)(unsafe.Add(a, uint32(l)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = b4
	ai = b8
	B = b5
	J = b6
	aM = b7
	bJ = eX
	bK = eY
	goto l
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = t
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = K
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 36
	m.StepsLeft = b
	return
m:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	g = cf
	goto n
o:
	ch = m.G0
	aN = ch - 16
	m.G0 = aN
	bL = *(*int64)(unsafe.Add(a, uint32(ai)))
	bM = bL & 1
	Q = base.B2i32(bM == 0)
	K = aN
	aH = bM
	ac = bL
	goto p
q:
	if Q != 0 {
		be = Q
		bV = aH
		aK = ac
		goto C
	}
	bN = 1
	bO = *(*int64)(unsafe.Add(a, uint32(B)))
	R = base.B2i32(bO&bN == 0)
	ad = bO
	ae = ac >> (uint(bN) % 64)
	goto r
s:
	if R != 0 {
		a0 = R
		O = ad
		i = ae
		goto x
	}
	aI = ae - ad>>1
	bP = aI - -4611686018427387904
	aO = base.B2i32(bP < 0)
	if aO != 0 {
		aj = aO
		af = aI
		aJ = bP
		goto t
	}
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(I))) = aI<<(uint(bQ)%64) | bQ
	goto d
u:
	aQ = 0
	cl = m.G1
	if cl == 2 {
		goto ai
	}
	v = af
	aR = aQ
	bR = 0
aj:
	cr = m.G1
	if cr == 2 {
		goto ak
	}
	aS = aQ
al:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	S = aR
	h = bR
an:
	cA = m.G1
	aU = 0
	if base.B2i32(cA == aU)|base.B2i32(aS == aU) != 0 {
		goto ao
	}
	d = S
ap:
	cD = m.G1
	if cD == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		q = aj
		r = B
		s = J
		z = af
		A = aJ
		t = 0
		goto a
	}
	an = am
	goto v
ai:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cp)))
	eZ = *(*int64)(unsafe.Add(a, uint32(ak)))
	e0 = *(*int64)(unsafe.Add(a, uint32(ak)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	v = eZ
	aR = cq
	bR = e0
	goto aj
ar:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(al))) = v
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(al)+12)) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	am = 0
	goto e
ak:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aS = cx
	goto al
am:
	if !(uint64(v+1073741824) <= 2147483647) {
		bS = v >> 63
		cz = *(*int32)(unsafe.Add(a, _consts[51]))
		S = cz
		h = bS ^ v - bS
		goto an
	}
	aT = 1
	am = base.I32_wrap_i64(v)<<(uint(aT)%32) | aT
	goto e
ao:
	aV = 1
	m.StepsLeft = b - 1
	cB = Fn3252(m, S, 2, aV)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == aV {
		goto ar
	}
	d = cB
	goto ap
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW&16384 != 0 {
		goto as
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(cE))) = h
	if 4294967296 <= uint64(h) {
		goto at
	}
	aZ = base.B2i32(base.I32_wrap_i64(h) != 0)
au:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aZ
av:
	if v < 0 {
		goto aw
	}
ax:
	am = d
	goto e
as:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = h
	if base.I32_wrap_i64(h) != 0 {
		goto ay
	}
	aX = 0
az:
	if 4294967296 <= uint64(h) {
		goto aA
	}
	aY = aX
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = aW&-16744449 | aY
	goto av
ay:
	aX = 32768
	goto az
aA:
	aY = 65536
	goto aB
at:
	aZ = 2
	goto au
aw:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cF & -8193
	goto ax
w:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(an)
	goto d
y:
	a1 = base.B2i32(2147483647 < uint64(i+1073741824))
	if a1 != 0 {
		ao = a1
		goto z
	}
	a2 = 1
	n = base.I32_wrap_i64(i)<<(uint(a2)%32) | a2
	G = O
	x = i
	goto h
A:
	a3 = 0
	cT = m.G1
	if cT == 2 {
		goto aC
	}
	w = i
	a4 = a3
	bT = 0
aD:
	cZ = m.G1
	if cZ == 2 {
		goto aE
	}
	a5 = a3
aF:
	c6 = m.G1
	if c6 == 0 {
		goto aG
	}
	T = a4
	j = bT
aH:
	c8 = m.G1
	a7 = 0
	if base.B2i32(c8 == a7)|base.B2i32(a5 == a7) != 0 {
		goto aI
	}
	e = T
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bd = 1
	dn = m.G1
	if dn == bd {
		q = ao
		r = B
		s = J
		z = O
		A = i
		t = bd
		goto a
	}
	as = ar
	goto B
aC:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 20
	cX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cX)))
	e1 = *(*int64)(unsafe.Add(a, uint32(ap)))
	e2 = *(*int64)(unsafe.Add(a, uint32(ap)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	w = e1
	a4 = cY
	bT = e2
	goto aD
aL:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(aq)+12)) = j
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	ar = 0
	goto f
aE:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a5 = c5
	goto aF
aG:
	if !(uint64(w+1073741824) <= 2147483647) {
		bU = w >> 63
		c7 = *(*int32)(unsafe.Add(a, _consts[51]))
		T = c7
		j = bU ^ w - bU
		goto aH
	}
	a6 = 1
	ar = base.I32_wrap_i64(w)<<(uint(a6)%32) | a6
	goto f
aI:
	a8 = 1
	m.StepsLeft = b - 1
	c9 = Fn3252(m, T, 2, a8)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == a8 {
		goto aL
	}
	e = c9
	goto aJ
aK:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a9&16384 != 0 {
		goto aM
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(dc))) = j
	if 4294967296 <= uint64(j) {
		goto aN
	}
	bc = base.B2i32(base.I32_wrap_i64(j) != 0)
aO:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bc
aP:
	if w < 0 {
		goto aQ
	}
aR:
	ar = e
	goto f
aM:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = j
	if base.I32_wrap_i64(j) != 0 {
		goto aS
	}
	ba = 0
aT:
	if 4294967296 <= uint64(j) {
		goto aU
	}
	bb = ba
aV:
	*(*int32)(unsafe.Add(a, uint32(e))) = a9&-16744449 | bb
	goto aP
aS:
	ba = 32768
	goto aT
aU:
	bb = 65536
	goto aV
aN:
	bc = 2
	goto aO
aQ:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dd & -8193
	goto aR
D:
	e3 = *(*int64)(unsafe.Add(a, uint32(B)))
	bf = base.I32_wrap_i64(aK)
	bW = e3
	goto E
F:
	U = B
	goto G
H:
	if U != 0 {
		bs = U
		aL = G
		goto L
	}
	ag = G >> 1
	bg = base.B2i32(2147483647 < uint64(ag+1073741824))
	if bg != 0 {
		at = bg
		P = ag
		goto I
	}
	bh = 1
	C = base.I32_wrap_i64(ag)<<(uint(bh)%32) | bh
	H = ag
	goto i
J:
	bi = 0
	dt = m.G1
	if dt == 2 {
		goto aW
	}
	y = P
	bj = bi
	bX = 0
aX:
	dz = m.G1
	if dz == 2 {
		goto aY
	}
	bk = bi
aZ:
	dG = m.G1
	if dG == 0 {
		goto a0
	}
	V = bj
	k = bX
a1:
	dI = m.G1
	bm = 0
	if base.B2i32(dI == bm)|base.B2i32(bk == bm) != 0 {
		goto a2
	}
	f = V
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dX = m.G1
	if dX == 1 {
		q = n
		r = at
		s = J
		z = P
		A = x
		t = 2
		goto a
	}
	ax = aw
	goto K
aW:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 20
	dx = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dx)))
	e4 = *(*int64)(unsafe.Add(a, uint32(au)))
	e5 = *(*int64)(unsafe.Add(a, uint32(au)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(au)+8))
	y = e4
	bj = dy
	bX = e5
	goto aX
a5:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(av))) = y
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = k
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 20
	aw = 0
	goto g
aY:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bk = dF
	goto aZ
a0:
	if !(uint64(y+1073741824) <= 2147483647) {
		bY = y >> 63
		dH = *(*int32)(unsafe.Add(a, _consts[51]))
		V = dH
		k = bY ^ y - bY
		goto a1
	}
	bl = 1
	aw = base.I32_wrap_i64(y)<<(uint(bl)%32) | bl
	goto g
a2:
	bn = 1
	m.StepsLeft = b - 1
	dJ = Fn3252(m, V, 2, bn)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bn {
		goto a5
	}
	f = dJ
	goto a3
a4:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo&16384 != 0 {
		goto a6
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(dM))) = k
	if 4294967296 <= uint64(k) {
		goto a7
	}
	br = base.B2i32(base.I32_wrap_i64(k) != 0)
a8:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = br
a9:
	if y < 0 {
		goto ba
	}
bb:
	aw = f
	goto g
a6:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = k
	if base.I32_wrap_i64(k) != 0 {
		goto bc
	}
	bp = 0
bd:
	if 4294967296 <= uint64(k) {
		goto be
	}
	bq = bp
bf:
	*(*int32)(unsafe.Add(a, uint32(f))) = bo&-16744449 | bq
	goto a9
bc:
	bp = 32768
	goto bd
be:
	bq = 65536
	goto bf
a7:
	br = 2
	goto a8
ba:
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dN & -8193
	goto bb
M:
	bt = bs
	goto N
O:
	D = J
	goto P
Q:
	if D != 0 {
		c = n
		p = C
		goto U
	}
	bu = 1
	ay = n>>(uint(bu)%32) - C>>(uint(bu)%32)
	bv = 0
	az = base.B2i32(ay+1073741824 < bv)
	if az != bv {
		W = ay
		X = az
		goto R
	}
	bw = 1
	N = ay<<(uint(bw)%32) | bw
	aa = az
	ab = D
	goto b
S:
	aA = 0
	d3 = m.G1
	if d3 == 2 {
		goto bg
	}
	L = W
	bx = aA
	by = aA
bh:
	eb = m.G1
	if eb == 2 {
		goto bi
	}
	bz = aA
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	Y = bx
	Z = by
bl:
	ek = m.G1
	bB = 0
	if base.B2i32(ek == bB)|base.B2i32(bz == bB) != 0 {
		goto bm
	}
	o = Y
bn:
	en = m.G1
	if en == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ey = m.G1
	if ey == 1 {
		q = W
		r = X
		s = D
		z = H
		A = x
		t = 3
		goto a
	}
	aF = bF
	goto T
bg:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	L = d8
	bx = d9
	by = ea
	goto bh
bp:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = L
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = Z
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	bF = 0
	goto j
bi:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bz = eh
	goto bj
bk:
	bA = L >> 31
	ej = *(*int32)(unsafe.Add(a, _consts[51]))
	Y = ej
	Z = bA ^ L - bA
	goto bl
bm:
	aC = 1
	m.StepsLeft = b - 1
	el = Fn3252(m, Y, aC, aC)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == aC {
		goto bp
	}
	o = el
	goto bn
bo:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if aD&16384 != 0 {
		goto bq
	}
	eo = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = Z
	bD = aD
	bE = 1
br:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bE
	if L < 0 {
		goto bs
	}
bt:
	bF = o
	goto j
bq:
	bC = aD&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	bD = bC
	bE = Z
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(o))) = bD & -8193
	goto bt
V:
	E = D
	goto W
X:
	if E != 0 {
		F = c
		goto c
	}
	if c&3 != 0 {
		F = c
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if eC&31 != 10 {
		F = c
		goto c
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	eE = Fn3314(m, c, p)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		q = c
		r = p
		s = E
		z = H
		A = x
		t = 4
		goto a
	}
	aG = eE
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	goto ac
ad:
	bG = 1
	m.StepsLeft = b - 1
	eJ = Fn8625(m, F, 45, bG, K)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bG {
		q = F
		r = p
		s = E
		z = H
		A = x
		t = 5
		goto a
	}
	bH = eJ
	goto ae
af:
	m.StepsLeft = b - 1
	Fn8221(m, I, N)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		q = N
		r = aa
		s = ab
		z = H
		A = x
		t = 6
		goto a
	}
	goto d
ag:
	m.G0 = K + 16
	goto ah
}
func Fn8354(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bh, bi, bj, bk, bl, d, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, g, ap, aq, ac, ar, k, l, n, o, p, q, r, by int32
	var bz, bA, bB, bC, bD, bE, s, bF, bG, as, bH, at, ad, ae, f, bI int32
	var au, av, bJ, bK, z, h, bL, A, bM, aw, t, bN, bO, bP, bQ, bR int32
	var B, bS, bT, bU, bV, C, ax, ay, az, bW, bX, bY, bZ, b0, b1, b2 int32
	var aA, b3, b4, af, aB, aC, aD, aE, aF, b5, D, b6, aG, E, aH, F int32
	var b7, aI, b8, aJ, aK, aL, aM, aN, b9, ag, ah, ca, aO, cb, cc, cd int32
	var ce, cf, cg, ch, ci, G, cj, ck, cl, cm, aP, cn, co, H, u, cp int32
	var cq, aQ, cr, ai, cs, I, ct, cu, v, w, cv, cw, cx, J, cy, aj int32
	var ak, al, cz, cA, K, cB, cC, am, cD, aR, cE, aS, aT, cF, cG, aU int32
	var aV, L, aW, N, an, aX, x, aY, i, ao, aZ, a0, cH, a1, a2, a3 int32
	var cI, O, j, y, P, cJ, a4, cK, cL, cM, cN, a5, a6, cO, cP, a7 int32
	var cQ, a8, Q, a9, ba, bb, bc, bd, be, bf, cR, bg, cS, cT, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, cU, cV, cW, cX, cY, cZ, e int32
	var c0, c1, c2 int32
	var c3, c4, c5 int64
	c = 0
	bh = m.G1
	if bh == 2 {
		goto h
	}
	g = l0
	ap = c
	aq = c
	ac = c
	ar = c
	k = c
	l = c
	n = c
	o = c
	p = c
	q = c
	r = c
i:
	by = m.G1
	if by == 2 {
		goto j
	}
	s = c
k:
	bF = m.G1
	if bF == 0 {
		goto l
	}
	ad = ap
	ae = aq
	f = ar
m:
	bI = m.G1
	if bI == 0 {
		goto n
	}
	z = ad
	h = ae
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	A = z
q:
	bM = m.G1
	aw = 0
	if base.B2i32(bM == aw)|base.B2i32(s == aw) != 0 {
		goto r
	}
s:
	aP = A
t:
	cn = m.G1
	if cn == 0 {
		goto u
	}
	H = aP
	u = ac
v:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(s == 1) != 0 {
		goto w
	}
	ai = H
x:
	cs = m.G1
	if cs != 0 {
		goto y
	}
	I = base.B2i32(ai == 0)
z:
	ct = m.G1
	if ct == 0 {
		goto A
	}
	v = I
	w = u
B:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(s == 2) != 0 {
		goto C
	}
	J = h
D:
	cy = m.G1
	if cy == 0 {
		goto E
	}
F:
	aj = v
	ak = J
	al = w
c:
	cz = m.G1
	if cz == 0 {
		goto G
	}
	aU = ak
	aV = k
	L = l
	aW = n
	N = o
	an = q
H:
	aX = aj
	x = aU
	aY = al
	i = aV
	ao = aW
	aZ = p
	a0 = r
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto J
	}
	O = aX
	j = aY
	y = aZ
	P = a0
K:
	cJ = m.G1
	a4 = 0
	if P&base.B2i32(cJ == a4) == a4 {
		goto L
	}
M:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	a9 = O
	ba = i
	bb = y
O:
	bc = a9
	bd = j
	be = ba
	bf = bb
P:
	cR = m.G1
	if cR == 0 {
		goto Q
	}
a:
	cS = m.G1
	if cS == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
h:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 48
	bl = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	br = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = bm
	ap = bx
	aq = bn
	ac = bo
	ar = bp
	k = bq
	l = br
	n = bs
	o = bt
	p = bu
	q = bv
	r = bw
	goto i
b:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = ab
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aa
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 48
	m.StepsLeft = b
	return
j:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	s = bE
	goto k
l:
	bG = m.G0
	as = bG - 16
	m.G0 = as
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	at = bH & 32512
	ad = base.B2i32(base.I32_popcnt(at) != 1)
	ae = at
	f = as
	goto m
n:
	if ad != 0 {
		goto a
	}
	au = base.I32_ctz(ae)
	if 14 < uint32(au) {
		goto a
	}
	av = au - 8
	if int32(base.Ui32(int32(113))>>(uint(av)%32))&1 == 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bK = *(*int32)(unsafe.Add(a, _consts[10]))
	z = bK
	h = bJ
	goto o
p:
	if z != 0 {
		aP = z
		goto t
	}
	A = f + 8
	goto q
r:
	t = 0
	bN = m.G1
	if bN == 2 {
		goto T
	}
	C = A
	ax = t
	ay = t
	az = t
U:
	bW = m.G1
	if bW == 2 {
		goto V
	}
	aA = t
W:
	b3 = m.G1
	if b3 == 0 {
		goto X
	}
	aG = t
	E = ax
	aH = ay
	F = az
Y:
	b7 = m.G1
	if b7 == 0 {
		goto Z
	}
	ah = aH
aa:
	ca = m.G1
	aO = 0
	if base.B2i32(ca == aO)|base.B2i32(aA == aO) != 0 {
		goto ab
	}
d:
	cc = m.G1
	if cc == 0 {
		goto ac
	}
e:
	cm = m.G1
	if cm == 1 {
		R = A
		S = h
		T = ac
		U = k
		V = l
		W = n
		X = o
		Y = p
		Z = q
		aa = r
		ab = 0
		goto b
	}
	goto s
T:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 16
	bR = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	bT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bS
	ax = bV
	ay = bT
	az = bU
	goto U
ad:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	goto e
V:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aA = b2
	goto W
X:
	b4 = m.G0
	af = b4 - 16
	m.G0 = af
	aB = *(*int32)(unsafe.Add(a, _consts[7]))
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	if aC != 0 {
		D = aC
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aF == aE {
		D = aE
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	D = b5
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(aB+44)))
	aG = base.B2i32(D != b6)
	E = af
	aH = D
	F = aB
	goto Y
Z:
	if aG == 0 {
		goto ae
	}
	aK = *(*int32)(unsafe.Add(a, _consts[10]))
	if aK != 0 {
		ag = aK
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aL
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	if aN == aM {
		ag = aM
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	ag = b9
g:
	ah = ag
	goto aa
ae:
	aI = F + 48
	b8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	goto d
ab:
	m.StepsLeft = b - 1
	Fn9086(m, ah, F, C)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto ad
	}
	goto d
ac:
	m.G0 = E + 16
	goto e
u:
	co = *(*int32)(unsafe.Add(a, _consts[100]))
	H = co
	u = f + 12
	goto v
w:
	m.StepsLeft = b - 1
	cq = Fn7464(m, H, 17013876, u)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cr = m.G1
	if cr == aQ {
		R = H
		S = h
		T = u
		U = k
		V = l
		W = n
		X = o
		Y = p
		Z = q
		aa = r
		ab = aQ
		goto b
	}
	ai = cq
	goto x
y:
	I = ai
	goto z
A:
	if I != 0 {
		aj = I
		ak = h
		al = u
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = cu
	w = f + 12
	goto B
C:
	m.StepsLeft = b - 1
	cw = Fn7464(m, v, h, w)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		R = v
		S = h
		T = w
		U = k
		V = l
		W = n
		X = o
		Y = p
		Z = q
		aa = r
		ab = 2
		goto b
	}
	J = cw
	goto D
E:
	if J != 0 {
		aj = v
		ak = J
		al = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	goto F
G:
	cA = *(*int32)(unsafe.Add(a, _consts[10]))
	if cA == 0 {
		goto af
	}
ag:
	aS = g + 60
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT <= 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(cF+12)))
	aU = 16
	aV = 0
	L = aS
	aW = aT
	N = g + 48
	an = cG
	goto H
af:
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	cB = *(*int32)(unsafe.Add(a, uint32(K+184)))
	cC = *(*int32)(unsafe.Add(a, uint32(K+44)))
	if cB == cC {
	}
	am = K + 48
	cD = *(*int32)(unsafe.Add(a, uint32(am)))
	aR = cD - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = aR
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aR
	cE = *(*int32)(unsafe.Add(a, uint32(am)))
	if cE == 0 {
		goto ah
	}
ai:
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(K+44))) = 0
	goto ai
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	a2 = x + a1 - 16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	cI = *(*int32)(unsafe.Add(a, uint32(a3)))
	O = a1
	j = a2
	y = a3
	P = base.B2i32(an != cI)
	goto K
L:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(s == 3) != 0 {
		goto aj
	}
ak:
	cM = m.G1
	if cM == 0 {
		goto al
	}
	goto M
aj:
	m.StepsLeft = b - 1
	Fn8341(m, y)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		R = O
		S = x
		T = j
		U = i
		V = L
		W = ao
		X = N
		Y = y
		Z = an
		aa = P
		ab = 3
		goto b
	}
	goto ak
al:
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	a5 = x + cN
	a6 = *(*int32)(unsafe.Add(a, uint32(a5-12)))
	cO = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.StepsLeft = b - 1
	Fn4615(m, a6)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	a7 = cP - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	bc = a7
	bd = cO - a6
	be = i
	bf = y
	goto P
N:
	a8 = i * 24
	Q = a8 + O
	c3 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = c5
	a9 = Q
	ba = i + 1
	bb = a8
	goto O
Q:
	bg = ao - 1
	if bg != 0 {
		aX = bc
		x = x + 24
		aY = bd
		i = be
		ao = bg
		aZ = bf
		a0 = P
		goto I
	}
	goto a
R:
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cT & -32513
	m.G0 = f + 16
	goto S
}
func Fn8613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, al, am, an, ao, ap, e, aq, ar, as, at, au, av, aw, ax, c int32
	var t, g, i, H, u, v, w, ay, h, az, aA, aB, aC, aD, aE, aF int32
	var x, aG, I, aH, aI, aJ, aK, aL, aM, aN, n, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, J, aW, aX, K, aY, aZ, a0, a1, a2, a3, L, a4, a5 int32
	var a6, a7, a8, N, a9, b, ba, y, bb, O, P, z, Q, bc, o, R int32
	var A, S, bd, B, be, T, bf, U, V, W, bg, X, Y, p, q, k int32
	var C, D, bh, E, F, bi, Z, bj, G, bk, aa, r, ab, bl, s, ac int32
	var bm, ad, l, bn, ae, af, ag, ah, ai, aj, ak, bo, bp, bq, br, bs int32
	var bt, f, bu, bv, bw int32
	j = 0
	al = m.G1
	if al == 2 {
		goto k
	}
	c = l0
	t = l1
	g = l2
	i = l3
	H = j
	u = j
	v = j
	w = j
l:
	ay = m.G1
	if ay != 0 {
		goto m
	}
	h = 10
n:
	az = m.G1
	if az == 2 {
		goto o
	}
	x = j
p:
	aG = m.G1
	I = 0
	if base.B2i32(aG == I)|base.B2i32(x == I) != 0 {
		goto q
	}
	b = t
r:
	ba = m.G1
	if ba != 0 {
		goto s
	}
	y = base.B2i32(b == 0)
t:
	bb = m.G1
	if bb == 0 {
		goto u
	}
	p = i
	q = h
	k = y
	C = v
	D = w
v:
	bh = m.G1
	if bh == 0 {
		goto w
	}
	F = q
x:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(x == 1) != 0 {
		goto y
	}
z:
	G = F
g:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	ad = G
B:
	l = ad
a:
	bn = m.G1
	if bn == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 32
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	av = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aq
	t = ax
	g = ar
	i = as
	H = at
	u = au
	v = av
	w = aw
	goto l
h:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ak
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aj
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 32
	m.StepsLeft = d
	return 0
m:
	h = H
	goto n
o:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	x = aF
	goto p
q:
	aH = m.G1
	if aH == 2 {
		goto D
	}
	n = c
E:
	aO = m.G1
	aP = m.G1
	if aP == 2 {
		goto F
	}
	J = 0
G:
	if base.B2i32(aO == 0)|base.B2i32(J == 0) != 0 {
		goto H
	}
	K = n
I:
	aY = m.G1
	if aY == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a9 = m.G1
	if a9 == 1 {
		ae = t
		af = i
		ag = h
		ah = u
		ai = v
		aj = w
		ak = 0
		goto h
	}
	b = N
	goto r
D:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	n = aN
	goto E
K:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + L
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = n
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + L
	N = 0
	goto i
F:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	J = aV
	goto G
H:
	m.StepsLeft = d - 1
	aW = Fn8478(m, n)
	a = m.M
	d = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto K
	}
	K = aW
	goto I
J:
	N = K
	goto i
s:
	y = u
	goto t
u:
	if y != 0 {
		l = h
		goto a
	}
	O = 0
	P = base.B2i32(c == O) | base.B2i32(c&3 != O)
	if P != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&31 != 26 {
		goto b
	}
	if z&127002 == 53274 {
		goto b
	}
	if z&131072 != 0 {
		goto L
	}
	Q = 1610612736
M:
	o = Q
N:
	R = b & 3
	if R != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A&31 != 26 {
		goto c
	}
	if A&127002 == 53274 {
		goto c
	}
	if A&131072 != 0 {
		goto O
	}
	S = 1610612736
P:
	B = S
Q:
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if be != o&-1945632769 {
		l = h
		goto a
	}
	T = int32(uint32(B)>>19) & 127
	bf = *(*int32)(unsafe.Add(a, _consts[90]))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(bf+B&524287*20+17))))
	if uint32(U) < uint32(T) {
		goto R
	}
	V = U
S:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(V) <= uint32(W) {
		l = h
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = 524287
	Y = bg&X | o&2146959360
	if Y == X {
		l = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W<<2+b+12))) = g
	p = Y
	q = base.B2i32(g == 0)
	k = o
	C = P
	D = R
	goto v
b:
	bc = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = bc
	goto N
L:
	Q = 1879048193
	goto M
c:
	bd = *(*int32)(unsafe.Add(a, uint32(b+8)))
	B = bd
	goto Q
O:
	S = 1879048193
	goto P
R:
	V = T
	goto S
w:
	if q != 0 {
		G = q
		goto g
	}
	E = g & 3
	if E != 0 {
		G = E
		goto g
	}
	F = E
	goto x
y:
	m.StepsLeft = d - 1
	Fn4467(m, b, g)
	a = m.M
	d = m.StepsLeft
	Z = 1
	bj = m.G1
	if bj == Z {
		ae = b
		af = p
		ag = F
		ah = k
		ai = C
		aj = D
		ak = Z
		goto h
	}
	goto z
A:
	if p == k {
		goto d
	}
	aa = p & 470286335
	if C != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&31 != 26 {
		goto e
	}
	if r&127002 == 53274 {
		goto e
	}
	if k&268435456 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r & -131078
j:
	if D != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s&31 != 26 {
		goto f
	}
	if s&127002 == 53274 {
		goto f
	}
	if k&268435456 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s & -131078
d:
	ad = g
	goto B
e:
	ab = c + 8
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bl&1677197312 | aa
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = r | 131072
	goto j
f:
	ac = b + 8
	bm = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aa | bm&1677197312
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = s | 131072
	goto d
C:
	m.StepsLeft = d
	return l
}
func Fn8794(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bF, bG, bH, bI, bJ, g, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var e, Z, aF, aG, h, aH, aI, aJ, n, bT, bU, bV, bW, bX, bY, bZ int32
	var k, b0, b1, f, z, aa, aK, aL, aM, aN, b2, b3, aO, b4, ab, d int32
	var ac, i, A, J, b5, aP, b6, b7, o, b8, b9, ca, cb, cc, cd, ce int32
	var aQ, cf, cg, c, aR, ch, ci, ad, cj, ck, cl, cm, cn, co, cp, cq int32
	var aS, cr, aT, cs, ae, ct, aU, cu, cv, cw, cx, cy, cz, cA, aV, cB int32
	var cC, cD, aW, aX, cE, p, cF, aY, af, ag, cG, aZ, cH, cI, a0, a1 int32
	var cJ, cK, B, C, D, cL, cM, cN, ah, cO, E, K, L, N, cP, ai int32
	var cQ, cR, cS, cT, cU, a2, cV, cW, a3, a4, cX, cY, cZ, c0, c1, c2 int32
	var c3, a5, c4, c5, a6, c6, O, P, c7, c8, a7, Q, c9, a8, da, db int32
	var a9, aj, dc, dd, de, df, dg, dh, di, ba, dj, dk, dl, bb, dm, ak int32
	var dn, do, R, dp, al, dq, dr, bc, am, bd, be, bf, bg, ds, dt, S int32
	var du, an, dv, bh, ao, ap, bi, dw, F, dx, dy, T, dz, aq, q, ar int32
	var U, as, dA, dB, G, dC, H, dD, dE, dF, dG, dH, V, dI, dJ, dK int32
	var dL, W, bj, bk, bl, dM, dN, dO, dP, dQ, dR, dS, bm, dT, dU, bn int32
	var bo, bp, bq, dV, br, bs, bt, dW, dX, dY, at, bu, au, av, aw, bv int32
	var bw, ax, dZ, bx, d0, d1, d2, d3, d4, d5, d6, d7, X, d8, d9, ea int32
	var by, eb, ay, ec, ed, az, ee, bz, aA, aB, bA, ef, I, eg, eh, Y int32
	var ei, ej, aC, ek, el, em, en, eo, ep, eq, er, aD, es, et, eu, ev int32
	var ew, ex, ey, bB, ez, bC, eA, aE, eB, bD, eC, eD, eE, eF, eG, eH int32
	var eI, bE, eJ, eK, eL, eM, eN, eO, eP, r, s, t, u, v, w, x int32
	var y, eQ, eR, eS, eT, eU, eV, j, eW, eX, eY int32
	l = 0
	bF = m.G1
	if bF == 2 {
		goto l
	}
	e = l0
	Z = l1
	aF = l
	aG = l
	h = 1
	aH = l
	aI = l
	aJ = l
	n = l
m:
	bT = m.G1
	if bT == 2 {
		goto n
	}
	k = l
o:
	b0 = m.G1
	if b0 == 0 {
		goto p
	}
	d = aF
	ac = aG
	i = aH
	A = aI
	J = aJ
q:
	b5 = m.G1
	aP = 0
	if base.B2i32(b5 == aP)|base.B2i32(k == aP) != 0 {
		goto r
	}
	o = ac
s:
	b8 = m.G1
	if b8 == 0 {
		goto t
	}
u:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	p = J
w:
	cF = m.G1
	if cF == 0 {
		goto x
	}
	af = o
	ag = A
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	B = af
	C = ag
	D = n
A:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
	ah = e
C:
	cO = m.G1
	if cO == 0 {
		am = ah
		bd = B
		be = h
		bf = C
		bg = D
		goto D
	}
	E = ah
	K = B
	L = C
	N = D
E:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	ak = h
G:
	dn = m.G1
	if dn == 0 {
		goto H
	}
	R = ak
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 4) != 0 {
		goto J
	}
	bc = E
K:
	am = bc
	bd = K
	be = R
	bf = L
	bg = N
D:
	ds = m.G1
	if ds == 0 {
		goto L
	}
	aq = am
	q = bd
	ar = be
	U = bf
	as = bg
M:
	dA = m.G1
	if dA == 0 {
		goto N
	}
	G = i
O:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(k == 5) != 0 {
		goto P
	}
	ay = aq
Q:
	ec = m.G1
	if ec == 0 {
		goto R
	}
	aC = ar
S:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(k == 6) != 0 {
		goto T
	}
U:
	eP = m.G1
	if eP == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 36
	bJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = bK
	Z = bS
	aF = bM
	aG = bN
	h = bR
	aH = bO
	aI = bP
	aJ = bQ
	n = bL
	goto m
a:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = y
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = w
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 36
	m.StepsLeft = b
	return
n:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	k = bZ
	goto o
p:
	b1 = m.G0
	f = b1 - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 2
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 10
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aa
	aK = 12
	aL = *(*int32)(unsafe.Add(a, uint32(z+aK)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(z+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aN+44)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM+aK)))
	aO = base.B2i32(b2 != b3)
	if aO == aa {
		goto W
	}
	ab = aa
X:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ab
	d = f
	ac = ab
	i = z
	A = aL
	J = aO
	goto q
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(aN+48)))
	ab = b4
	goto X
r:
	m.StepsLeft = b - 1
	b6 = Fn4592(m, 24600)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		r = e
		s = ac
		t = h
		u = i
		v = A
		w = J
		x = n
		y = 0
		goto a
	}
	o = b6
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[101]))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	goto u
v:
	ca = m.G1
	if ca == 2 {
		goto Y
	}
	c = o
	aR = 0
Z:
	ch = m.G0
	ci = m.G1
	if ci != 0 {
		goto aa
	}
	ad = ch
ab:
	cj = m.G1
	ck = m.G1
	if ck == 2 {
		goto ac
	}
	aS = 0
ad:
	if base.B2i32(cj == 0)|base.B2i32(aS == 0) != 0 {
		goto ae
	}
	aU = c
af:
	cu = m.G1
	if cu == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aX = 1
	cE = m.G1
	if cE == aX {
		r = e
		s = o
		t = h
		u = i
		v = A
		w = J
		x = n
		y = aX
		goto a
	}
	p = aW
	goto w
ah:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = c
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ad
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	aW = 0
	goto g
Y:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 8
	ce = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	c = cf
	aR = cg
	goto Z
aa:
	ad = aR
	goto ab
ac:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aS = cq
	goto ad
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	switch cr {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	case 3:
		goto ak
	}
	m.StepsLeft = b - 1
	Fn9753(m, 16982940, 16908789, 108, 16851700)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ct = m.G1
	if ct == 1 {
		goto ah
	}
	aU = ae
	goto af
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = c
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 24584
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[104]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[105])) = c
	m.StepsLeft = b - 1
	Fn9862(m, c)
	a = m.M
	b = m.StepsLeft
	ae = -1
	goto d
ak:
	m.StepsLeft = b - 1
	Fn9863(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))) = 2
	*(*int32)(unsafe.Add(a, _consts[103])) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	ae = cs
	goto d
aj:
	m.StepsLeft = b - 1
	Fn9863(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))) = 2
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = aT
	ae = aT
	goto d
ag:
	m.G0 = ad
	aW = aU
	goto g
x:
	if p != 0 {
		aq = e
		q = o
		ar = h
		U = A
		as = n
		goto M
	}
	aY = d + 8
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aY
	af = base.B2i32(e == 0)
	ag = aY
	goto y
z:
	if af != 0 {
		goto h
	}
	if e&3 != 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	cH = base.B2i32(aZ&31 == 5)
	if aZ&31 == 5 {
		E = e
		K = cH
		L = ag
		N = n
		goto E
	}
h:
	cI = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cI
	if n != 0 {
		goto al
	}
	a0 = 1
am:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cJ = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+12)))
	B = a1
	C = cK
	D = a0
	goto A
al:
	a0 = 4
	goto am
B:
	m.StepsLeft = b - 1
	cM = Fn8768(m, B, e, 3569, h, Z, D, C)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		r = e
		s = B
		t = h
		u = i
		v = C
		w = p
		x = D
		y = 2
		goto a
	}
	ah = cM
	goto C
F:
	ai = 0
	cQ = m.G1
	if cQ == 2 {
		goto an
	}
	a3 = ai
	a4 = ai
ao:
	cX = m.G1
	if cX == 2 {
		goto ap
	}
	a5 = ai
aq:
	c4 = m.G1
	if c4 == 0 {
		goto ar
	}
	O = a3
	P = a4
as:
	c7 = m.G1
	if c7 == 0 {
		goto at
	}
	Q = O
au:
	c9 = m.G1
	a8 = 0
	if base.B2i32(c9 == a8)|base.B2i32(a5 == a8) != 0 {
		goto av
	}
	a9 = Q
aw:
	aj = a9
i:
	dc = m.G1
	if dc == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dm = m.G1
	if dm == 1 {
		r = E
		s = K
		t = h
		u = i
		v = L
		w = p
		x = N
		y = 3
		goto a
	}
	ak = bb
	goto G
an:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(a2)))
	cW = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = cV
	a4 = cW
	goto ao
ay:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Q
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = P
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	bb = 0
	goto j
ap:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a5 = c3
	goto aq
ar:
	c5 = m.G0
	a6 = c5 - 16
	m.G0 = a6
	c6 = *(*int32)(unsafe.Add(a, _consts[82]))
	O = c6
	P = a6
	goto as
at:
	if O == 0 {
		goto az
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[83]))
	if c8 == 0 {
		aj = O
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = a7
	Q = a7
	goto au
az:
	aj = 18709248
	goto i
av:
	m.StepsLeft = b - 1
	da = Fn8865(m, Q)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto ay
	}
	a9 = da
	goto aw
ax:
	m.G0 = P + 16
	bb = aj
	goto j
H:
	do = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	R = do
	goto I
J:
	al = 0
	m.StepsLeft = b - 1
	dq = Fn8790(m, R, E, al, al, al)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		r = E
		s = K
		t = R
		u = i
		v = L
		w = p
		x = N
		y = 4
		goto a
	}
	bc = dq
	goto K
L:
	dt = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = dt
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = am
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	du = m.G0
	an = du - 16
	m.G0 = an
	if S == 0 {
		goto e
	}
	dv = *(*int32)(unsafe.Add(a, _consts[7]))
	if dv != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn9849(m, S)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = an + 16
	m.G0 = d + 48
	m.StepsLeft = b
	return
aA:
	bh = *(*int32)(unsafe.Add(a, _consts[10]))
	if bh == 0 {
		goto aB
	}
	F = bh
aC:
	if F == 0 {
		T = F
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, _consts[11]))
	if dx != 0 {
		T = F
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(F+328)))
	m.StepsLeft = b - 1
	Fn4538(m, dy, S)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	dz = Fn4448(m, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, dz, S)
	a = m.M
	b = m.StepsLeft
	goto e
aB:
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ao
	ap = 0
	if ao == ap {
		T = ap
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	if bi == 0 {
		T = ap
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	F = dw
	goto aC
N:
	dB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	G = dB
	goto O
P:
	H = 0
	dD = m.G1
	if dD == 2 {
		goto aD
	}
	W = G
	bj = H
	bk = H
	bl = H
aE:
	dM = m.G1
	if dM == 2 {
		goto aF
	}
	bm = H
aG:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto aH
	}
	bn = 12
	bo = *(*int32)(unsafe.Add(a, uint32(W+bn)))
	bp = 16
	bq = bo + bp
	dV = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(W+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+bp)))
	dW = *(*int32)(unsafe.Add(a, uint32(bt+44)))
	dX = *(*int32)(unsafe.Add(a, uint32(bs+bn)))
	if dW == dX {
		goto aI
	}
	at = br
aJ:
	bu = *(*int32)(unsafe.Add(a, uint32(bo+20)))
	au = dV
	av = bu
	aw = at
	bv = base.B2i32(at == bu)
aK:
	if bv != 0 {
		goto aL
	}
	bw = 1
aM:
	ax = 0
	dZ = m.G1
	if base.B2i32(dZ == ax)|base.B2i32(bm == ax) != 0 {
		goto aN
	}
	bx = ax
aO:
	if bx != 0 {
		goto aP
	}
aQ:
	d1 = m.G1
	if d1 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eb = m.G1
	if eb == 1 {
		r = aq
		s = q
		t = ar
		u = G
		v = U
		w = p
		x = as
		y = 5
		goto a
	}
	ay = by
	goto Q
aD:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(V)))
	dJ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = dI
	bj = dL
	bk = dJ
	bl = dK
	goto aE
aS:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = au
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 16
	by = 0
	goto k
aF:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bm = dS
	goto aG
aH:
	au = bj
	av = bk
	aw = bl
	bv = H
	goto aK
aI:
	dY = *(*int32)(unsafe.Add(a, uint32(bt+48)))
	at = dY
	goto aJ
aL:
	bw = dT
	goto aM
aN:
	bx = bw
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn9092(m, av, aw)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto aS
	}
	goto aQ
aR:
	by = au
	goto k
R:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = U
	ed = m.G0
	az = ed - 16
	m.G0 = az
	if q == 0 {
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, _consts[7]))
	if ee != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn9849(m, q)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = az + 16
	ej = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aC = ej
	goto S
aT:
	bz = *(*int32)(unsafe.Add(a, _consts[10]))
	if bz == 0 {
		goto aU
	}
	I = bz
aV:
	if I == 0 {
		Y = I
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, _consts[11]))
	if eg != 0 {
		Y = I
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(I+328)))
	m.StepsLeft = b - 1
	Fn4538(m, eh, q)
	a = m.M
	b = m.StepsLeft
	goto f
c:
	m.StepsLeft = b - 1
	ei = Fn4448(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, ei, q)
	a = m.M
	b = m.StepsLeft
	goto f
aU:
	aA = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	aB = 0
	if aA == aB {
		Y = aB
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	if bA == 0 {
		Y = aB
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	I = ef
	goto aV
T:
	el = m.G1
	if el == 2 {
		goto aW
	}
	aD = aC
aX:
	es = m.G1
	if es == 2 {
		goto aY
	}
	bB = 0
aZ:
	ez = m.G1
	if ez == 0 {
		goto a0
	}
	aE = aD
a1:
	eB = m.G1
	bD = 0
	if base.B2i32(eB == bD)|base.B2i32(bB == bD) != 0 {
		goto a2
	}
a3:
	eD = m.G1
	if eD == 0 {
		goto a4
	}
a5:
	eO = m.G1
	if eO == 1 {
		r = ay
		s = q
		t = aC
		u = G
		v = U
		w = p
		x = as
		y = 6
		goto a
	}
	goto U
aW:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	aD = er
	goto aX
a6:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + bE
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = aE
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + bE
	goto a5
aY:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bB = ey
	goto aZ
a0:
	bC = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	*(*int32)(unsafe.Add(a, uint32(bC+16))) = ay
	eA = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	aE = eA
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn9661(m, aE)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto a6
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aO, aP, aQ, aR, aS, h, aT, aU, aV, aW, aX, aY, f, d, i int32
	var D, Y, k, aZ, a0, a1, a2, a3, a4, a5, l, a6, Z, aa, ab, ac int32
	var ad, g, E, F, n, G, a7, ae, af, a8, ag, ah, ai, aj, p, q int32
	var H, a9, ak, o, al, am, ba, I, bb, e, J, bc, K, an, ao, ap int32
	var r, aq, s, t, u, bd, be, ar, bf, bg, as, L, at, au, av, N int32
	var aw, ax, ay, O, bh, az, P, aA, v, w, bi, aB, bj, bk, Q, bl int32
	var x, R, S, bm, bn, aC, bo, T, bp, U, V, W, bq, aD, br, bs int32
	var bt, bu, bv, bw, bx, aE, by, bz, bA, bB, bC, bD, bE, aF, bF, bG int32
	var aG, aH, X, bH, aI, aJ, bI, bJ, bK, bL, bM, bN, bO, aK, bP, bQ int32
	var bR, bS, bT, bU, bV, y, aL, aM, bW, bX, bY, aN, bZ, z, A, B int32
	var C, b0, b1, b2, b3, b4, b5, j, b6, b7, b8 int32
	c = 0
	aO = m.G1
	if aO == 2 {
		goto e
	}
	f = l0
	d = l1
	i = l2
	D = c
	Y = c
	k = c
f:
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	l = c
h:
	a6 = m.G1
	if a6 == 0 {
		goto i
	}
	g = c
	E = c
	F = c
	n = c
	G = Y
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	v = D
	w = k
l:
	bi = m.G1
	aB = 0
	if base.B2i32(bi == aB)|base.B2i32(l == aB) != 0 {
		goto m
	}
	Q = f
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	x = Q
	R = v
	S = w
p:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	T = x
r:
	bp = m.G1
	if bp == 0 {
		goto s
	}
	U = T
	V = R
	W = S
t:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 2) != 0 {
		goto u
	}
v:
	bV = m.G1
	if bV == 0 {
		goto w
	}
	y = U
	aL = V
	aM = W
x:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(l == 3) != 0 {
		goto y
	}
	aN = y
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	f = aT
	d = aY
	i = aU
	D = aV
	Y = aW
	k = aX
	goto f
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = C
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = B
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
	m.StepsLeft = b
	return 0
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	l = a5
	goto h
i:
	Z = 4
	aa = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	ab = aa - Z
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	g = ac
	E = ad & 8192
	F = ad
	n = aa
	G = ab
	goto j
k:
	if E == 0 {
		goto B
	}
	ag = 0
	ah = int32(uint32(F)>>15) & 127
	if ah == ag {
		al = ag
		goto C
	}
	ai = ah
	aj = g + 12
D:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(aj+ai<<2-4)))
	if q == p {
		o = p
		goto b
	}
	if q&3 != 0 {
		o = p
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H&8223 != 8200 {
		o = p
		goto b
	}
	if H&32768 != 0 {
		goto E
	}
	ak = int32(uint32(H)>>16) & 15
F:
	if ak != 0 {
		x = f
		R = D
		S = k
		goto p
	}
	o = 1
b:
	if E == 0 {
		am = o
		goto c
	}
	al = int32(uint32(F)>>15)&127 - o
C:
	e = al
	J = g + 12
G:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(i+20))) = uint8(bc)
	if uint32(d) <= uint32(n+e<<2+28) {
		U = f
		V = e
		W = k
		goto t
	}
	K = n - 8
	if e <= 0 {
		P = K
		goto d
	}
	an = e & 3
	ao = 0
	if 4 <= uint32(e) {
		goto H
	}
	au = K
	av = ao
I:
	N = J + av<<2
	aw = au
	ax = an
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 4
	O = aw + ay
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	az = ax - 1
	if az != 0 {
		N = N + ay
		aw = O
		ax = az
		goto J
	}
	P = O
d:
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(d+aA))) = P + aA
	v = e
	w = K
	goto l
c:
	ba = *(*int32)(unsafe.Add(a, uint32(g+12)))
	I = ba - am
	if 128 < I {
		y = f
		aL = I
		aM = k
		goto x
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g+20)))
	e = I
	J = bb
	goto G
B:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if af <= ae {
		am = ae
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ai = af
	aj = a8
	goto D
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(q+28)))
	ak = a9
	goto F
H:
	ap = 0
	r = ao
	aq = ap
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = r + n
	t = 4
	u = r + J
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(s-t))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(u+t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = be
	ar = 8
	bf = *(*int32)(unsafe.Add(a, uint32(u+ar)))
	*(*int32)(unsafe.Add(a, uint32(s+t))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(s+ar))) = bg
	as = r + 16
	L = aq - t
	if ap-e&2147483644 != L {
		r = as
		aq = L
		goto K
	}
	at = as + n - 8
	if an == 0 {
		P = at
		goto d
	}
	au = at
	av = 0 - L
	goto I
m:
	m.StepsLeft = b - 1
	bj = Fn8967(m, f, d, i, v, G, w)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		z = f
		A = v
		B = w
		C = 0
		goto a
	}
	Q = bj
	goto n
o:
	m.StepsLeft = b
	return Q
q:
	m.StepsLeft = b - 1
	bn = Fn8922(m, x, d, i)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bo = m.G1
	if bo == aC {
		z = x
		A = R
		B = S
		C = aC
		goto a
	}
	T = bn
	goto r
s:
	m.StepsLeft = b
	return T
u:
	aD = 0
	br = m.G1
	if br == 2 {
		goto L
	}
	aE = aD
M:
	by = m.G1
	if by == 2 {
		goto N
	}
	aF = aD
O:
	bF = m.G1
	if bF == 0 {
		goto P
	}
	X = aE
Q:
	bH = m.G1
	aI = 0
	if base.B2i32(bH == aI)|base.B2i32(aF == aI) != 0 {
		goto R
	}
S:
	bJ = m.G1
	if bJ == 0 {
		goto T
	}
U:
	bU = m.G1
	if bU == 1 {
		z = U
		A = V
		B = W
		C = 2
		goto a
	}
	goto v
L:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	aE = bx
	goto M
V:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + aK
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = X
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + aK
	goto U
N:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aF = bE
	goto O
P:
	bG = m.G0
	aG = bG - 16
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aH
	X = aH
	goto Q
R:
	aJ = 1
	m.StepsLeft = b - 1
	Fn8597(m, X, aJ)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == aJ {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	bX = Fn8922(m, y, d, i)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		z = y
		A = aL
		B = aM
		C = 3
		goto a
	}
	aN = bX
	goto z
A:
	m.StepsLeft = b
	return aN
}
func Fn8976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aV, aW, aX, aY, aZ, l, a0, a1, a2, a3, a4, a5, a6, e, k int32
	var d, f, ak, x, al, a7, a8, a9, ba, bb, bc, bd, n, be, bf, H int32
	var am, bg, g, h, an, bh, ao, bi, bj, bk, ap, bl, bm, aq, v, y int32
	var bn, w, bo, I, bp, bq, br, bs, bt, J, bu, bv, bw, c, ar, as int32
	var bx, by, bz, bA, bB, bC, bD, z, bE, at, K, i, bF, au, av, bG int32
	var L, N, aw, ax, O, P, bH, ay, bI, bJ, az, aA, bK, aB, aC, A int32
	var bL, bM, Q, bN, R, bO, bP, aD, aE, S, aF, bQ, B, T, U, bR int32
	var bS, bT, V, W, X, Y, bU, bV, bW, bX, bY, bZ, Z, b0, b1, b2 int32
	var aa, aG, b3, ab, b4, ac, aH, ad, aI, b5, aJ, aK, aL, b6, ae, aM int32
	var C, b7, aN, aO, aP, aQ, D, b8, b9, E, ca, cb, cc, af, cd, o int32
	var j, p, ce, cf, cg, ch, ci, cj, ag, ck, aR, ah, ai, cl, cm, F int32
	var cn, co, cp, aS, aT, aU, cq, cr, aj, cs, ct, cu, r, s, t, u int32
	var cv, cw, cx, cy, cz, cA, q, cB, cC, cD int32
	G = 0
	aV = m.G1
	if aV == 2 {
		goto h
	}
	e = l0
	k = l1
	d = l2
	f = l3
	ak = l4
	x = l5
	al = G
i:
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	n = G
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	g = ak
	h = al
	an = G
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
o:
	bk = m.G1
	ap = 0
	if base.B2i32(bk == ap)|base.B2i32(n == ap) != 0 {
		goto p
	}
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	v = g
	y = h
s:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	w = y
u:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	ab = v
w:
	b4 = m.G1
	if b4 == 0 {
		goto x
	}
	aK = ab
	aL = w
y:
	b6 = m.G1
	if b6 == 0 {
		goto z
	}
	aO = aK
	aP = aL
A:
	aQ = aO
	D = aP
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	E = aQ
D:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(n == 2) != 0 {
		goto E
	}
	af = e
F:
	cd = m.G1
	if cd == 0 {
		goto G
	}
	o = af
	j = E
	p = D
b:
	ce = m.G1
	if ce == 0 {
		goto H
	}
I:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(n == 3) != 0 {
		goto J
	}
	ag = o
K:
	ck = m.G1
	if ck == 0 {
		goto L
	}
	aR = ag
	ah = j
	ai = p
M:
	cl = m.G1
	if cl == 0 {
		goto N
	}
	F = aR
O:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(n == 4) != 0 {
		goto P
	}
Q:
	cp = m.G1
	if cp == 0 {
		goto R
	}
	aS = F
	aT = ah
	aU = ai
S:
	cq = m.G1
	if cq == 0 {
		goto T
	}
	aj = aS
U:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(n == 5) != 0 {
		goto V
	}
W:
	cu = m.G1
	if cu == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 28
	aZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = a0
	k = a6
	d = a1
	f = a2
	ak = a3
	x = a4
	al = a5
	goto i
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = u
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = t
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 28
	m.StepsLeft = b
	return 0
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	n = bd
	goto k
l:
	if f&1 != 0 {
		goto Y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f+12)))
	H = bf
Z:
	am = 16
	bg = *(*int32)(unsafe.Add(a, uint32(d+am)))
	g = bg
	h = H
	an = H & am
	goto m
Y:
	H = int32(uint32(f)>>4) & 8191
	goto Z
n:
	if an != 0 {
		o = e
		j = g
		p = h
		goto b
	}
	switch g {
	case 0:
		goto c
	case 1:
		goto aa
	default:
	}
	ao = 65
	if h&ao != ao {
		goto f
	}
	if g == 2 {
		goto c
	}
f:
	if h&32 == 0 {
		o = e
		j = g
		p = h
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != g {
		o = e
		j = g
		p = h
		goto b
	}
c:
	goto o
aa:
	if h&65 == 0 {
		goto f
	}
	goto c
p:
	m.StepsLeft = b - 1
	Fn8908(m, k, d, f, -2)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		r = e
		s = g
		t = h
		u = 0
		goto a
	}
	goto q
r:
	aq = *(*int32)(unsafe.Add(a, uint32(d+24)))
	v = aq
	y = base.B2i32(aq == 0)
	goto s
t:
	if y != 0 {
		aK = v
		aL = y
		goto y
	}
	w = d + 12
	goto u
v:
	I = 0
	bp = m.G1
	if bp == 2 {
		goto ab
	}
	c = v
	ar = I
	as = I
ac:
	bx = m.G1
	if bx == 2 {
		goto ad
	}
	z = I
ae:
	bE = m.G1
	if bE == 0 {
		goto af
	}
	K = ar
	i = as
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
	O = K
	P = i
ai:
	bH = m.G1
	ay = 0
	if base.B2i32(bH == ay)|base.B2i32(z == ay) != 0 {
		goto aj
	}
ak:
	bJ = m.G1
	if bJ == 0 {
		goto al
	}
	az = O
	aA = P
am:
	bK = m.G1
	if bK != 0 {
		goto an
	}
	aB = c + 12
ao:
	aC = az
	A = aB
ap:
	bL = m.G1
	if bL == 0 {
		goto aq
	}
	Q = aC
ar:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(z == 1) != 0 {
		goto as
	}
	aD = c
at:
	aE = aD
	S = Q
	aF = A
au:
	bQ = m.G1
	if bQ == 0 {
		goto av
	}
	B = aE
	T = S
	U = aF
g:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(z == 2) != 0 {
		goto aw
	}
ax:
	bT = m.G1
	if bT == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aG = 1
	b3 = m.G1
	if b3 == aG {
		r = e
		s = v
		t = w
		u = aG
		goto a
	}
	ab = aa
	goto w
ab:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 12
	bt = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	bv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c = bu
	ar = bv
	as = bw
	goto ac
e:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = Y
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	aa = 0
	goto d
ad:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	z = bD
	goto ae
af:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	K = at & 8192
	i = at
	goto ag
ah:
	if K == 0 {
		goto az
	}
	L = i & 4161536
	if L != 0 {
		az = L
		aA = i
		goto am
	}
	N = L
aA:
	if c == 0 {
		B = c
		T = N
		U = i
		goto g
	}
	if i&2048|c&3 != 0 {
		B = c
		T = N
		U = i
		goto g
	}
	aw = 2
	ax = base.B2i32(i&16415 != 16389)
	if i&16415 != 16389 {
		aE = c
		S = aw
		aF = ax
		goto au
	}
	O = aw
	P = ax
	goto ai
az:
	au = *(*int32)(unsafe.Add(a, uint32(c+12)))
	av = base.B2i32(au == 0)
	if au == 0 {
		N = av
		goto aA
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aC = av
	A = bG
	goto ap
aj:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		V = c
		W = O
		X = P
		Y = 0
		goto e
	}
	goto ak
al:
	aa = 2
	goto d
an:
	aB = aA
	goto ao
aq:
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	Q = bM
	goto ar
as:
	R = 1
	m.StepsLeft = b - 1
	bO = Fn3082(m, c, R)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == R {
		V = c
		W = Q
		X = A
		Y = R
		goto e
	}
	aD = bO
	goto at
av:
	aa = S
	goto d
aw:
	m.StepsLeft = b - 1
	Fn4103(m, B)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		V = B
		W = T
		X = U
		Y = 2
		goto e
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	ac = 4
	aH = k + ac
	ad = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = ad - ac
	b5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5
	*(*int32)(unsafe.Add(a, uint32(aH))) = ad + ac
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	aQ = aJ
	D = 1
	goto B
z:
	ae = 0
	aM = d + 16
	C = *(*int32)(unsafe.Add(a, uint32(aM)))
	if C <= ae {
		aR = e
		ah = C
		ai = ae
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = C - 1
	b7 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(b7+(0-C)<<2)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aN
	aO = aN
	aP = ae
	goto A
C:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+20))))
	E = D | b9<<6&64
	goto D
E:
	m.StepsLeft = b - 1
	cb = Fn8972(m, e, k, d, f, x, E)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		r = e
		s = E
		t = D
		u = 2
		goto a
	}
	af = cb
	goto F
G:
	m.StepsLeft = b
	return af
H:
	if j <= 0 {
		aS = o
		aT = j
		aU = p
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d+16))) = j - 1
	cf = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+(0-j)<<2)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = cg
	goto I
J:
	m.StepsLeft = b - 1
	ci = Fn8972(m, o, k, d, f, x, p)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		r = o
		s = j
		t = p
		u = 3
		goto a
	}
	ag = ci
	goto K
L:
	m.StepsLeft = b
	return ag
N:
	cm = *(*int32)(unsafe.Add(a, _consts[8]))
	F = cm
	goto O
P:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16845402, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		r = F
		s = ah
		t = ai
		u = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cr = *(*int32)(unsafe.Add(a, _consts[8]))
	aj = cr
	goto U
V:
	m.StepsLeft = b - 1
	Fn3993(m, aj, 16845402, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		r = aj
		s = aT
		t = aU
		u = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var h, aJ, aK, aL, aM, aN, c, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, e, k, i, Z, aa, ak, ab, al, o, p, q int32
	var r, s, t, a2, a3, a4, a5, a6, a7, a8, n, a9, am, an, b, ac int32
	var ba, ao, ap, bb, bc, l, bd, u, be, bf, bg, v, w, x, y, bh int32
	var aq, bi, ar, as, at, au, bj, bk, av, bl, aw, bm, ax, ay, z, A int32
	var B, C, D, E, F, G, bn, bo, bp, j, bq, ad, az, ae, br, H int32
	var aA, aB, bs, bt, I, af, ag, aC, aD, aE, bu, bv, bw, bx, by, bz int32
	var J, bA, bB, bC, bD, K, ah, ai, aj, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, aF, bM, bN, aG, bO, bP, bQ, bR, bS, bT, bU, L, bV, bW, bX int32
	var aH, bY, aI, bZ, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var b0, b1, b2, b3, b4, b5, d, b6, b7, b8 int32
	var g int64
	h = 0
	aJ = m.G1
	if aJ == 2 {
		goto c
	}
	e = l0
	k = l1
	i = l2
	Z = l3
	aa = l4
	ak = h
	ab = h
	al = h
	o = h
	p = h
	q = h
	r = h
	s = h
	t = h
d:
	a2 = m.G1
	if a2 == 2 {
		goto e
	}
	n = h
f:
	a9 = m.G1
	if a9 == 0 {
		goto g
	}
	b = ak
	ac = al
h:
	ba = m.G1
	ao = 0
	if base.B2i32(ba == ao)|base.B2i32(n == ao) != 0 {
		goto i
	}
	l = ab
j:
	bd = m.G1
	if bd != 0 {
		goto k
	}
	u = base.B2i32(l == 0)
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	v = l
	w = u
	x = o
	y = p
n:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
p:
	ar = v
	as = w
	at = x
	au = y
q:
	bj = m.G1
	if bj == 0 {
		goto r
	}
	z = ar
	A = as
	B = at
	C = au
	D = q
	E = r
	F = s
	G = t
s:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(n == 2) != 0 {
		goto t
	}
	j = z
u:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	I = e
	af = k
	ag = i
	aC = A
	aD = B
	aE = C
w:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(n == 3) != 0 {
		goto x
	}
	aI = I
y:
	bZ = m.G1
	if bZ == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 56
	aN = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aO
	k = a1
	i = aP
	Z = aQ
	aa = aR
	ak = aS
	ab = aT
	al = aU
	o = aV
	p = aW
	q = aX
	r = aY
	s = aZ
	t = a0
	goto d
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = Y
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = X
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 56
	m.StepsLeft = f
	return 0
e:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	n = a8
	goto f
g:
	am = m.G0
	an = am - 96
	m.G0 = an
	b = an
	ac = am
	goto h
i:
	ap = 1
	m.StepsLeft = f - 1
	bb = Fn9462(m, e, i, ap)
	a = m.M
	f = m.StepsLeft
	bc = m.G1
	if bc == ap {
		N = e
		O = k
		P = i
		Q = ab
		R = ac
		S = o
		T = p
		U = q
		V = r
		W = s
		X = t
		Y = 0
		goto a
	}
	l = bb
	goto j
k:
	u = ac
	goto l
m:
	if u != 0 {
		ar = l
		as = u
		at = o
		au = p
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l+8)))
	bg = *(*int32)(unsafe.Add(a, uint32(l+12)))
	v = bg
	w = e + 4
	x = e + 276
	y = bf
	goto n
o:
	m.StepsLeft = f - 1
	Fn9227(m, w, x, y, v, 295)
	a = m.M
	f = m.StepsLeft
	aq = 1
	bi = m.G1
	if bi == aq {
		N = e
		O = k
		P = i
		Q = v
		R = w
		S = x
		T = y
		U = q
		V = r
		W = s
		X = t
		Y = aq
		goto a
	}
	goto p
r:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	av = e + 28
	bl = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bl + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	ax = 32
	if bk == 134 {
		goto A
	}
	ay = 0
B:
	z = ay
	A = aw
	B = bm
	C = b + 40
	D = b + ax
	E = b + 24
	F = b + 16
	G = b + 8
	goto s
A:
	ay = ax
	goto B
t:
	m.StepsLeft = f - 1
	bo = Fn9267(m, B, A, z, C, D, E, F, G, b)
	a = m.M
	f = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		N = e
		O = k
		P = i
		Q = z
		R = A
		S = B
		T = C
		U = D
		V = E
		W = F
		X = G
		Y = 2
		goto a
	}
	j = bo
	goto u
v:
	ad = 8
	az = 4
	ae = *(*int32)(unsafe.Add(a, uint32(k+az)))
	br = *(*int32)(unsafe.Add(a, uint32(e+172)))
	H = ae - br
	*(*int32)(unsafe.Add(a, uint32(j+ad))) = H
	*(*int32)(unsafe.Add(a, uint32(j+16))) = i
	aA = 12
	aB = *(*int32)(unsafe.Add(a, uint32(i+aA)))
	bs = *(*int32)(unsafe.Add(a, uint32(i+ad)))
	bt = *(*int32)(unsafe.Add(a, uint32(k+ad)))
	*(*int64)(unsafe.Add(a, uint32(j+32))) = base.I64_extend_i32_u(H) | base.I64_extend_i32_u(bt-ae)<<32
	*(*int32)(unsafe.Add(a, uint32(j+aA))) = aB + (bs - H)
	I = e + 364
	af = j + 28
	ag = e + az
	aC = H
	aD = ae
	aE = aB
	goto w
x:
	bv = m.G1
	if bv == 2 {
		goto C
	}
	K = ag
	ah = I
	ai = Z
	aj = aa
D:
	bE = m.G1
	bF = m.G1
	if bF == 2 {
		goto E
	}
	aF = 0
F:
	if base.B2i32(bE == 0)|base.B2i32(aF == 0) != 0 {
		goto G
	}
	aG = K
H:
	bO = m.G1
	if bO == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bY = m.G1
	if bY == 1 {
		N = I
		O = af
		P = ag
		Q = j
		R = aC
		S = aD
		T = aE
		U = D
		V = E
		W = F
		X = G
		Y = 3
		goto a
	}
	aI = aH
	goto y
C:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	bB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = bA
	ah = bB
	ai = bC
	aj = bD
	goto D
J:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aj
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 16
	aH = 0
	goto b
E:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aF = bL
	goto F
G:
	m.StepsLeft = f - 1
	bM = Fn9221(m, K, ah, ai, aj, 2)
	a = m.M
	f = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto J
	}
	aG = bM
	goto H
I:
	aH = aG
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(af))) = aI
	m.G0 = b + 96
	m.StepsLeft = f
	return j
}
func Fn9546(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ca, cb, cc, cd, ce, d, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, c, J, bn, az, aA, aB, bo, aC, y, z, cp, cq, cr, cs, ct int32
	var cu, cv, A, cw, cx, bp, K, h, cy, bq, cz, aD, cA, cB, l, aE int32
	var aF, aG, aH, L, aI, br, aJ, aK, cC, s, aL, bs, cD, cE, N, B int32
	var bt, bu, i, cF, C, aM, O, aN, bv, aO, aP, cG, j, aQ, bw, P int32
	var cH, aR, bx, cI, aS, Q, by, bz, aT, cJ, aU, cK, cL, cM, n, aV int32
	var aW, aX, aY, R, aZ, bA, a0, a1, cN, t, a2, bB, cO, cP, S, D int32
	var bC, bD, o, cQ, T, a3, U, a4, bE, a5, a6, cR, p, a7, cS, cT int32
	var a8, V, bF, bG, bH, bI, bJ, bK, W, k, X, u, a9, E, cU, ba int32
	var Y, Z, aa, bb, cV, bL, cW, cX, bc, bM, ab, ac, cY, cZ, c0, ad int32
	var ae, c1, bN, c2, c3, g, v, bO, bd, af, bP, be, c4, bQ, c5, c6 int32
	var F, G, c7, bR, c8, c9, da, ag, db, dc, bS, bT, dd, ah, bf, bg int32
	var bU, bV, bW, de, ai, aj, df, q, H, dg, bh, bX, ak, I, bY, bi int32
	var bZ, dh, b0, bj, b1, b2, al, am, w, x, an, b3, b4, bk, bl, ao int32
	var di, dj, dk, bm, dl, b5, b6, dm, b7, r, dn, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, do, dp, dq, dr, ds, dt, e, du, dv, dw int32
	var dx, dy, b8, b9 int64
	_, _, _, _ = cC, cG, cN, cR
	f = 0
	ca = m.G1
	if ca == 2 {
		goto l
	}
	c = l0
	J = l1
	bn = f
	az = f
	aA = f
	aB = f
	bo = f
	aC = f
	y = f
	z = f
m:
	cp = m.G1
	if cp == 2 {
		goto n
	}
	A = f
o:
	cw = m.G1
	if cw == 0 {
		goto p
	}
	K = bn
	h = bo
q:
	cy = m.G1
	if cy == 0 {
		goto r
	}
	W = J
	k = K
	X = az
	u = aA
	a9 = aB
	E = aC
s:
	cU = m.G1
	if cU == 0 {
		goto t
	}
	Y = c
	Z = W
	aa = X
	bb = a9
u:
	cV = m.G1
	bL = 0
	if base.B2i32(cV == bL)|base.B2i32(A == bL) != 0 {
		goto v
	}
w:
	cX = m.G1
	if cX == 0 {
		r = u
		goto a
	}
	bc = Y
	bM = Z
	ab = aa
	ac = bb
x:
	cY = m.G1
	if cY == 0 {
		goto y
	}
	ad = bc
	ae = bM
z:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(A == 1) != 0 {
		goto A
	}
B:
	c3 = m.G1
	if c3 == 0 {
		r = u
		goto a
	}
	g = ad
	v = ae
	bO = k
	bd = ab
	af = u
	bP = ac
	be = E
C:
	c4 = m.G1
	if c4 == 0 {
		goto D
	}
	F = bO
	G = bP
E:
	c7 = m.G1
	if F != 0 {
		goto F
	}
	bR = 1
G:
	if bR != 0 {
		goto H
	}
	bT = F
I:
	dd = m.G1
	if dd == 0 {
		goto J
	}
	ah = be
	bf = y
	bg = z
K:
	bU = bT
	bV = bd
	bW = af
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto M
	}
	bk = bU
	bl = bV
	ao = bW
N:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(A == 3) != 0 {
		goto O
	}
	bm = bk
P:
	dl = m.G1
	if bm != 0 {
		goto Q
	}
	b5 = 1
R:
	if b5 == 0 {
		bU = bm
		bV = bl
		bW = ao
		goto L
	}
	b6 = ao
S:
	dm = m.G1
	if dm != 0 {
		goto T
	}
	b7 = 0
U:
	r = b7
a:
	dn = m.G1
	if dn == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 40
	ce = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+36))
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = cf
	J = co
	bn = cg
	az = ch
	aA = ci
	aB = cj
	bo = ck
	aC = cl
	y = cn
	z = cm
	goto m
c:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = ay
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aw
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 40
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
	A = cv
	goto o
p:
	cx = m.G0
	bp = cx - 16
	m.G0 = bp
	K = base.B2i32(uint32(J) < 4096)
	h = bp
	goto q
r:
	if K != 0 {
		g = c
		v = J
		bO = K
		bd = az
		af = aA
		bP = aB
		be = aC
		goto C
	}
	bq = 0
	cz = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aD == bq {
		goto W
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	l = cz - cB
	aE = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aE == 0 {
		i = l
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if aH == aG {
		N = aG
		B = l
		goto e
	}
	L = aG
	aI = aH
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 1
	aJ = int32(uint32(aI-L)>>(uint(br)%32)) + L
	aK = *(*int32)(unsafe.Add(a, uint32(aF+aJ<<3)))
	cC = base.B2i32(uint32(l) < uint32(aK))
	if uint32(l) < uint32(aK) {
		goto Y
	}
	s = aJ + br
Z:
	if uint32(l) < uint32(aK) {
		goto aa
	}
	aL = aI
ab:
	if uint32(s) < uint32(aL) {
		L = s
		aI = aL
		goto X
	}
	if s == 0 {
		goto ac
	}
	bs = aF + s<<3
	cD = *(*int32)(unsafe.Add(a, uint32(bs-8)))
	cE = *(*int32)(unsafe.Add(a, uint32(bs-4)))
	N = s
	B = l - cD + cE
e:
	if uint32(aH) <= uint32(N) {
		i = B
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aF+N<<3+4)))
	if uint32(B) < uint32(bt) {
		goto ad
	}
	bu = bt
ae:
	i = bu
d:
	cF = *(*int32)(unsafe.Add(a, uint32(c+28)))
	C = *(*int32)(unsafe.Add(a, uint32(aD)))
	aM = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	if aM == 0 {
		goto f
	}
	O = 0
	aN = aM
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = 1
	aO = int32(uint32(aN-O)>>(uint(bv)%32)) + O
	aP = *(*int32)(unsafe.Add(a, uint32(C+aO<<3)))
	cG = base.B2i32(uint32(i) < uint32(aP))
	if uint32(i) < uint32(aP) {
		goto ag
	}
	j = aO + bv
ah:
	if uint32(i) < uint32(aP) {
		goto ai
	}
	aQ = aN
aj:
	if uint32(j) < uint32(aQ) {
		O = j
		aN = aQ
		goto af
	}
	if j == 0 {
		P = j
		goto ak
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C+j<<3-8)))
	if bw != i {
		aR = j
		bx = bw
		goto al
	}
	P = j - 1
ak:
	if P == 0 {
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C+P<<3-8)))
	aR = P
	bx = cH
al:
	cI = *(*int32)(unsafe.Add(a, uint32(C+aR<<3-4)))
	aS = aR
	Q = cI + (i - bx)
am:
	if uint32(aM) <= uint32(aS) {
		aT = Q
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(C+aS<<3+4)))
	if uint32(Q) < uint32(by) {
		goto an
	}
	bz = by
ao:
	aT = bz
g:
	cJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aU = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aU == 0 {
		goto ap
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	n = cJ - cM
	aV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aV == 0 {
		o = n
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if aY == aX {
		S = aX
		D = n
		goto i
	}
	R = aX
	aZ = aY
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = 1
	a0 = int32(uint32(aZ-R)>>(uint(bA)%32)) + R
	a1 = *(*int32)(unsafe.Add(a, uint32(aW+a0<<3)))
	cN = base.B2i32(uint32(n) < uint32(a1))
	if uint32(n) < uint32(a1) {
		goto ar
	}
	t = a0 + bA
as:
	if uint32(n) < uint32(a1) {
		goto at
	}
	a2 = aZ
au:
	if uint32(t) < uint32(a2) {
		R = t
		aZ = a2
		goto aq
	}
	if t == 0 {
		goto av
	}
	bB = aW + t<<3
	cO = *(*int32)(unsafe.Add(a, uint32(bB-8)))
	cP = *(*int32)(unsafe.Add(a, uint32(bB-4)))
	S = t
	D = n - cO + cP
i:
	if uint32(aY) <= uint32(S) {
		o = D
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aW+S<<3+4)))
	if uint32(D) < uint32(bC) {
		goto aw
	}
	bD = bC
ax:
	o = bD
h:
	cQ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	T = *(*int32)(unsafe.Add(a, uint32(aU)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if a3 == 0 {
		goto j
	}
	U = 0
	a4 = a3
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = 1
	a5 = int32(uint32(a4-U)>>(uint(bE)%32)) + U
	a6 = *(*int32)(unsafe.Add(a, uint32(T+a5<<3)))
	cR = base.B2i32(uint32(o) < uint32(a6))
	if uint32(o) < uint32(a6) {
		goto az
	}
	p = a5 + bE
aA:
	if uint32(o) < uint32(a6) {
		goto aB
	}
	a7 = a4
aC:
	if uint32(p) < uint32(a7) {
		U = p
		a4 = a7
		goto ay
	}
	if p == 0 {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(T+p<<3-8)))
	cT = *(*int32)(unsafe.Add(a, uint32(T+p<<3-4)))
	a8 = p
	V = cT + (o - cS)
aD:
	if uint32(a3) <= uint32(a8) {
		bH = V
		goto aE
	}
	bF = *(*int32)(unsafe.Add(a, uint32(T+a8<<3+4)))
	if uint32(V) < uint32(bF) {
		goto aF
	}
	bG = bF
aG:
	bH = bG
aE:
	bI = bH
aH:
	bJ = c + 62
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	W = base.B2i32(bK != 8)
	k = aT
	X = bI
	u = bq
	a9 = bJ
	E = bK
	goto s
W:
	cA = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aT = cA
	goto g
Y:
	s = L
	goto Z
aa:
	aL = aJ
	goto ab
ac:
	N = 0
	B = l
	goto e
ad:
	bu = B
	goto ae
f:
	aS = 0
	Q = i + cF
	goto am
ag:
	j = O
	goto ah
ai:
	aQ = aO
	goto aj
an:
	bz = Q
	goto ao
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(c+32)))
	cL = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bI = cL + cK
	goto aH
ar:
	t = R
	goto as
at:
	a2 = a0
	goto au
av:
	S = 0
	D = n
	goto i
aw:
	bD = D
	goto ax
j:
	a8 = 0
	V = o + cQ
	goto aD
az:
	p = U
	goto aA
aB:
	a7 = a5
	goto aC
aF:
	bG = V
	goto aG
t:
	if W != 0 {
		bc = c
		bM = W
		ab = X
		ac = a9
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 22
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16825928
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	dx = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = dx
	Y = ba + 4
	Z = ba + 276
	aa = X - k
	bb = ba
	goto u
v:
	m.StepsLeft = b - 1
	Fn9231(m, Y, Z, k, aa, 253, h)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		ap = Y
		aq = Z
		ar = k
		as = aa
		at = u
		au = bb
		av = E
		aw = y
		ax = z
		ay = 0
		goto c
	}
	goto w
y:
	cZ = E + 1
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(cZ)
	c0 = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	ad = c0
	ae = ab - k
	goto z
A:
	m.StepsLeft = b - 1
	Fn9548(m, ad, k, ae, 16825928, 22)
	a = m.M
	b = m.StepsLeft
	bN = 1
	c2 = m.G1
	if c2 == bN {
		ap = ad
		aq = ae
		ar = k
		as = ab
		at = u
		au = ac
		av = E
		aw = y
		ax = z
		ay = bN
		goto c
	}
	goto B
D:
	bQ = g + 12
	c5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	F = base.B2i32(c6 == 124)
	G = bQ
	goto E
F:
	bR = c7
	goto G
H:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(A == 2) != 0 {
		goto aI
	}
	ag = F
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	bS = ag
aL:
	bT = bS
	goto I
aI:
	m.StepsLeft = b - 1
	c9 = Fn9555(m, g, v)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		ap = g
		aq = v
		ar = F
		as = bd
		at = af
		au = G
		av = be
		aw = y
		ax = z
		ay = 2
		goto c
	}
	ag = c9
	goto aJ
aK:
	dc = base.B2i32(ag == 0)
	if ag == 0 {
		b6 = af
		goto S
	}
	bS = dc
	goto aL
J:
	ah = g + 16
	bf = base.B2i32(v != 0)
	bg = g + 60
	goto K
M:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if df != 1 {
		w = aj
		x = ai
		goto b
	}
	if uint32(ai) <= uint32(aj) {
		w = aj
		x = ai
		goto b
	}
	q = aj
	H = ai
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bh = dg - 9
	if 26 < uint32(bh) {
		w = q
		x = H
		goto b
	}
	if int32(1)<<(uint(bh)%32)&8388635 != 0 {
		b2 = q
		al = H
		goto k
	}
	if bh != 26 {
		w = q
		x = H
		goto b
	}
	bX = 10
	ak = q
	I = H - q
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) < 8 {
		goto aO
	}
	bY = 8
	dy = *(*int64)(unsafe.Add(a, uint32(ak)))
	b8 = dy ^ base.I64_extend_i32_u(bX)*72340172838076673
	b9 = -9187201950435737472
	if (72340172838076672-b8|b8)&b9 == b9 {
		ak = ak + bY
		I = I - bY
		goto aN
	}
aP:
	bi = 0
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = bi + ak
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if dh == bX {
		bj = bZ
		goto aR
	}
	b0 = bi + 1
	if I != b0 {
		bi = b0
		goto aQ
	}
aS:
	bj = 0
aR:
	b1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bj != 0 {
		b2 = bj
		al = b1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = b1
	r = 1
	goto a
b:
	an = 1
	if uint32(x) <= uint32(w) {
		r = an
		goto a
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if b3 == 124 {
		r = an
		goto a
	}
	b4 = bf & base.B2i32(b3 == 41)
	if b4 != 0 {
		r = an
		goto a
	}
	bk = b4
	bl = x
	ao = an
	goto N
aT:
	w = am
	x = al
	goto b
k:
	am = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = am
	if uint32(am) < uint32(al) {
		q = am
		H = al
		goto aM
	}
	goto aT
aO:
	if I == 0 {
		goto aS
	}
	goto aP
O:
	m.StepsLeft = b - 1
	dj = Fn9555(m, g, v)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		ap = g
		aq = v
		ar = bk
		as = bl
		at = ao
		au = G
		av = ah
		aw = bf
		ax = bg
		ay = 3
		goto c
	}
	bm = dj
	goto P
Q:
	b5 = dl
	goto R
T:
	b7 = b6
	goto U
V:
	m.G0 = h + 16
	m.StepsLeft = b
	return r
}
