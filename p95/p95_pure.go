package p95

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p85"
	"math"
	"unsafe"
)

func Fn278(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, dI, dJ, dK, dL, dM, y, dN, dO, dP, dQ, dR, dS, j, P, bs int32
	var Q, bt, u, dT, dU, dV, dW, dX, dY, dZ, i, d0, d1, bu, I, d int32
	var d2, d3, bv, bw, aC, ac, R, d4, ad, aD, aE, d5, bx, d6, d7, aF int32
	var d8, by, bz, d9, bA, b, aG, ea, eb, bB, ec, D, ed, bC, S, v int32
	var ee, bD, ef, aH, eg, aI, z, eh, ei, ej, bE, bF, bG, bH, aJ, bI int32
	var bJ, bK, bL, bM, bN, bO, aK, ek, el, bP, bQ, bR, em, bS, en, eo int32
	var ep, bT, eq, bU, aL, aM, er, ae, es, et, eu, ev, ew, af, ex, ey int32
	var ez, e, bV, bW, eA, eB, eC, eD, eE, eF, eG, bX, eH, eI, bY, bZ int32
	var ag, b0, w, eJ, eK, eL, aN, b1, b2, T, b3, b4, aO, b5, b6, eM int32
	var b7, b8, aP, eN, b9, eO, eP, ca, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, ah, e2, e3, e4, e5, aQ, U, V, e6, E, aR, cb int32
	var e7, e8, cc, cd, W, ai, aj, e9, aS, fa, aT, A, fb, fc, fd, ce int32
	var cf, cg, ch, aU, ci, cj, ck, cl, cm, cn, co, aV, fe, ff, cp, cq int32
	var cr, fg, cs, fh, fi, ct, fj, cu, fk, cv, aW, aX, fl, ak, fm, fn int32
	var fo, fp, fq, al, fr, fs, ft, f, cw, cx, fu, fv, fw, fx, fy, fz int32
	var fA, cy, fB, fC, cz, cA, am, cB, x, fD, fE, fF, aY, cC, cD, X int32
	var cE, cF, aZ, cG, cH, fG, cI, cJ, a0, fH, cK, fI, fJ, cL, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, an, fW, fX, fY, fZ, f0 int32
	var f1, cM, a1, a2, J, F, f2, f3, g, K, f4, cN, f5, f6, f7, f8 int32
	var f9, ga, gb, cO, gc, gd, a3, a4, a5, cP, cQ, ge, gf, a6, a7, ao int32
	var cR, cS, a8, ap, gg, B, aq, ar, cT, cU, gh, gi, gj, gk, gl, gm int32
	var cV, cW, cX, cY, a9, cZ, c0, c1, c2, c3, c4, c5, ba, gn, gp, c6 int32
	var c7, c8, gq, c9, gr, da, db, bb, bc, bd, be, as, gs, Y, at, au int32
	var av, aw, gt, gu, gv, k, l, n, o, p, q, gw, gx, gy, gz, gA int32
	var gB, C, gC, gD, gE int32
	var dc, gF, gG, h, r, gH, L, ax, dd, de, df, dg, dh, di, bf, dj float64
	var dk, bg, gI, bh, gJ, dl, Z, aa, gK, N, ay, dm, dn, do, dp, dq float64
	var dr, bi, ds, dt, bj, gL, bk, gM, du, G, gN, bl, bm, gO, dv, O float64
	var gP, bn, bo, gQ, dw, ab, az, dx, dy, dz, dA, dB, dC, bp, dD, dE float64
	var bq, br, aA, aB, s, t float64
	var dF, dG, dH int64
	H = 0
	dc = float64(0)
	dI = m.G1
	if dI == 2 {
		goto n
	}
	j = l0
	P = H
	bs = H
	Q = H
	bt = H
	u = H
	h = dc
	r = dc
o:
	dT = m.G1
	if dT == 2 {
		goto p
	}
	i = H
q:
	d0 = m.G1
	if d0 == 0 {
		goto r
	}
	I = bs
	d = bt
s:
	d2 = m.G1
	if d2 == 0 {
		goto t
	}
	aC = P
	ac = I
	R = Q
u:
	d4 = m.G1
	if d4 == 0 {
		goto v
	}
	aE = aC
w:
	d5 = m.G1
	bx = 0
	if base.B2i32(d5 == bx)|base.B2i32(i == bx) != 0 {
		goto x
	}
y:
	d7 = m.G1
	if d7 == 0 {
		goto z
	}
	aF = aE
A:
	d8 = m.G1
	if d8 == 0 {
		goto B
	}
	b = j
	aG = ac
C:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	D = aF
E:
	ed = m.G1
	if ed == 0 {
		goto F
	}
	S = aG
	v = R
G:
	ee = m.G1
	if D != 0 {
		goto H
	}
	bD = 1
I:
	if bD != 0 {
		goto J
	}
	W = D
	ai = S
	aj = u
	aa = r
K:
	e9 = m.G1
	if e9 == 0 {
		goto L
	}
	aT = ai
	A = aj
M:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
	N = aa
O:
	fd = m.G1
	if fd == 0 {
		goto P
	}
	aW = aT
	aX = A
	bj = N
Q:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
S:
	f0 = m.G1
	if f0 == 0 {
		goto T
	}
	cM = v
U:
	a1 = W
	a2 = aW
	J = cM
	F = aX
	G = bj
c:
	f2 = m.G1
	if f2 == 0 {
		goto V
	}
	g = a1
	K = a2
W:
	f4 = m.G1
	if K != 0 {
		goto X
	}
	cN = 1
Y:
	if cN != 0 {
		goto Z
	}
	bm = h
aa:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(i == 7) != 0 {
		goto ab
	}
	dv = bm
ac:
	O = dv
ad:
	ga = m.G1
	gb = m.G1
	if gb != 0 {
		goto ae
	}
	if base.F64_eq(O, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto af
	}
	if g < 0 {
		goto ag
	}
	gf = base.I32_div_u_s(g, int32(100))
	a6 = gf
ah:
	a7 = 2
	ao = g * 1461
	if g < 0 {
		goto ai
	}
	cR = int32(uint32(ao) >> (uint(a7) % 32))
aj:
	cS = a6>>(uint(a7)%32) + (cR - a6) + 1721120
	if base.F64_gt(O, base.F64_convert_i32_s(cS)) == 0 {
		a8 = ao
		ap = cS
		goto d
	}
	a8 = ao
	ap = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(g+4716), float64(365.25))), float64(122)), float64(1)), float64(-1524)))
d:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	B = ap - 1
	aq = a8
	ar = ap
	cT = gg & 128
ak:
	if cT != 0 {
		goto al
	}
	cU = 1
am:
	if cU != 0 {
		goto an
	}
	bo = O
ao:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(i == 9) != 0 {
		goto ap
	}
	dw = bo
aq:
	ab = dw
ar:
	gm = m.G1
	if gm != 0 {
		goto as
	}
	cV = d + 12
	cW = d + 8
	cX = d + 4
	az = base.F64_convert_i32_s(B)
	if uint32(B-538000001) < 3392967295 {
		goto e
	}
	if base.B2i32(base.F64_le(ab, az) == 0)&base.F64_ne(ab, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	cY = B << 2
	a9 = cY - 6884477
	if a9 < 0 {
		goto at
	}
	c2 = 146097
	c3 = base.I32_div_u_s(a9, c2)
	c4 = a9 - c3*c2
	c5 = c3
au:
	dH = base.I64_extend_i32_u(c4|3) * 2939745
	ba = base.I32_wrap_i64(dH)
	gn = base.B2i32(3598247879 < uint32(ba))
	*(*int32)(unsafe.Add(a, uint32(cV))) = base.I32_wrap_i64(int64(uint64(dH)>>32)) + c5*100 + gn
	gp = base.I32_div_u_s(ba, int32(11758980))
	c6 = gp*2141 + 197913
	c7 = int32(uint32(c6) >> 16)
	if 3598247879 < uint32(ba) {
		goto av
	}
	c8 = c7
aw:
	*(*int32)(unsafe.Add(a, uint32(cW))) = c8
	gq = base.I32_div_u_s(c6&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(cX))) = gq + 1
ax:
	gr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if gr == 29 {
		goto ay
	}
	da = 0
az:
	db = da
aA:
	bb = B
	bc = aq
	bd = ar
	be = F
	bq = ab
	br = G
	as = db
f:
	gs = m.G1
	if gs == 0 {
		goto aB
	}
	Y = as
	at = bb
	au = bc
	av = bd
	aw = be
	aA = bq
	aB = br
b:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(i == 10) != 0 {
		goto aC
	}
aD:
	gv = m.G1
	if gv == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 40
	dM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(y)))
	dO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(y)+28))
	gF = *(*float64)(unsafe.Add(a, uint32(y)+32))
	gG = *(*float64)(unsafe.Add(a, uint32(y)+20))
	j = dN
	P = dO
	bs = dP
	Q = dQ
	bt = dR
	u = dS
	h = gG
	r = gF
	goto o
a:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = q
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = d
	*(*float64)(unsafe.Add(a, uint32(C)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = p
	*(*float64)(unsafe.Add(a, uint32(C)+32)) = t
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 40
	m.StepsLeft = c
	return 0
p:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	i = dZ
	goto q
r:
	d1 = m.G0
	bu = d1 - 16
	m.G0 = bu
	I = base.B2i32(j == 0)
	d = bu
	goto s
t:
	if I != 0 {
		Y = j
		at = P
		au = I
		av = Q
		aw = u
		aA = h
		aB = r
		goto b
	}
	if j&3 != 0 {
		Y = j
		at = P
		au = I
		av = Q
		aw = u
		aA = h
		aB = r
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d3&31 != 12 {
		Y = j
		at = P
		au = I
		av = Q
		aw = u
		aA = h
		aB = r
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bw = bv & -2
	aC = bw
	ac = bw
	R = bv
	goto u
v:
	ad = aC
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ad == 17201076 {
		aF = ad
		goto A
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if aD != 0 {
		ad = aD
		goto aF
	}
	aE = aD
	goto w
x:
	m.StepsLeft = c - 1
	Fn4019(m, ac, 17201076)
	a = m.M
	c = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		k = j
		l = aE
		n = ac
		o = R
		p = u
		s = h
		t = r
		q = 0
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	by = j + 20
	bz = R & 1
	if bz != 0 {
		goto aG
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = d9
aH:
	b = bA
	aG = bz
	goto C
aG:
	bA = by
	goto aH
D:
	m.StepsLeft = c - 1
	eb = Fn370(m, b)
	a = m.M
	c = m.StepsLeft
	bB = 1
	ec = m.G1
	if ec == bB {
		k = b
		l = aF
		n = aG
		o = R
		p = u
		s = h
		t = r
		q = bB
		goto a
	}
	D = eb
	goto E
F:
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	S = bC & 128
	v = bC
	goto G
H:
	bD = ee
	goto I
J:
	ef = m.G1
	if ef == 0 {
		goto aI
	}
	aI = S
	z = u
aJ:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(i == 2) != 0 {
		goto aK
	}
	L = r
aL:
	ej = m.G1
	if ej == 0 {
		goto aM
	}
	aL = aI
	aM = z
	bg = L
aN:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(i == 3) != 0 {
		goto aO
	}
aP:
	aQ = D
	U = aL
	V = aM
	Z = bg
g:
	e6 = m.G1
	if e6 == 0 {
		goto aQ
	}
	W = aQ
	ai = U
	aj = V
	aa = Z
	goto K
aI:
	if S != 0 {
		aL = S
		aM = u
		bg = r
		goto aN
	}
	aH = v & 4
	if aH != 0 {
		aQ = D
		U = aH
		V = u
		Z = r
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = aH
	z = eg
	goto aJ
aK:
	m.StepsLeft = c - 1
	gH = Fn366(m, b)
	a = m.M
	c = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		k = b
		l = D
		n = aI
		o = v
		p = z
		s = h
		t = r
		q = 2
		goto a
	}
	L = gH
	goto aL
aM:
	bE = d + 12
	bF = d + 8
	bG = d + 4
	ax = base.F64_convert_i32_s(z)
	if uint32(z-538000001) < 3392967295 {
		goto h
	}
	if base.B2i32(base.F64_le(L, ax) == 0)&base.F64_ne(L, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto h
	}
	bH = z << 2
	aJ = bH - 6884477
	if aJ < 0 {
		goto aR
	}
	bL = 146097
	bM = base.I32_div_u_s(aJ, bL)
	bN = aJ - bM*bL
	bO = bM
aS:
	dF = base.I64_extend_i32_u(bN|3) * 2939745
	aK = base.I32_wrap_i64(dF)
	ek = base.B2i32(3598247879 < uint32(aK))
	*(*int32)(unsafe.Add(a, uint32(bE))) = base.I32_wrap_i64(int64(uint64(dF)>>32)) + bO*100 + ek
	el = base.I32_div_u_s(aK, int32(11758980))
	bP = el*2141 + 197913
	bQ = int32(uint32(bP) >> 16)
	if 3598247879 < uint32(aK) {
		goto aT
	}
	bR = bQ
aU:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bR
	em = base.I32_div_u_s(bP&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(bG))) = em + 1
aV:
	en = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = eo | 4
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = ep << 17
	eq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bU = bT | eq<<22
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bU
	aQ = bT
	U = bU
	V = z
	Z = L
	goto g
h:
	if base.F64_gt(L, ax) != 0 {
		goto aW
	}
	dd = base.F64_floor(base.F64_div(base.F64_add(ax, float64(-1.86721625e+06)), float64(36524.25)))
	de = base.F64_sub(base.F64_add(dd, base.F64_convert_i32_s(z+1)), base.F64_floor(base.F64_mul(dd, float64(0.25))))
aX:
	df = base.F64_add(de, float64(1524))
	dg = float64(365.25)
	dh = base.F64_floor(base.F64_div(base.F64_add(df, float64(-122.1)), dg))
	di = base.F64_sub(df, base.F64_floor(base.F64_mul(dh, dg)))
	bf = base.F64_floor(base.F64_div(di, float64(30.6001)))
	bS = base.F64_le(bf, float64(13))
	if bS != 0 {
		goto aY
	}
	dj = float64(-4715)
aZ:
	*(*int32)(unsafe.Add(a, uint32(bE))) = base.I32_trunc_sat_f64_s(base.F64_add(dh, dj))
	if bS != 0 {
		goto a0
	}
	dk = float64(-13)
a1:
	*(*int32)(unsafe.Add(a, uint32(bF))) = base.I32_trunc_sat_f64_s(base.F64_add(bf, dk))
	*(*int32)(unsafe.Add(a, uint32(bG))) = base.I32_trunc_sat_f64_s(base.F64_sub(di, base.F64_floor(base.F64_mul(bf, float64(30.6001)))))
	goto aV
aR:
	bI = 6884476 - bH
	bJ = 146097
	bK = base.I32_div_u_s(bI, bJ)
	bN = bK*bJ - bI + 146096
	bO = bK ^ -1
	goto aS
aT:
	bR = bQ - 12
	goto aU
aW:
	de = ax
	goto aX
aY:
	dj = float64(-4716)
	goto aZ
a0:
	dk = float64(-1)
	goto a1
aO:
	ae = 0
	es = m.G1
	if es == 2 {
		goto a2
	}
	e = b
	bV = ae
	bW = ae
	bh = float64(0)
a3:
	eA = m.G1
	if eA == 2 {
		goto a4
	}
	bX = ae
a5:
	eH = m.G1
	if eH == 0 {
		goto a6
	}
	ag = bV
	b0 = ae
	w = bW
a7:
	eJ = m.G1
	if eJ == 0 {
		goto a8
	}
	aP = ag
a9:
	eN = m.G1
	b9 = 0
	if base.B2i32(eN == b9)|base.B2i32(bX == b9) != 0 {
		goto ba
	}
	dl = bh
bb:
	eP = m.G1
	if eP == 0 {
		goto bc
	}
i:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
j:
	e5 = m.G1
	if e5 == 1 {
		k = b
		l = D
		n = aL
		o = v
		p = aM
		s = h
		t = bg
		q = 3
		goto a
	}
	goto aP
a2:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 20
	ew = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(af)))
	ey = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gI = *(*float64)(unsafe.Add(a, uint32(af)+12))
	e = ex
	bV = ey
	bW = ez
	bh = gI
	goto a3
be:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = e
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(ah)+12)) = bh
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 20
	goto j
a4:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bX = eG
	goto a5
a6:
	eI = m.G0
	bY = eI - 16
	m.G0 = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = bZ
	b0 = bZ & 4
	w = bY
	goto a7
a8:
	if b0 != 0 {
		goto i
	}
	if ag&2 != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag | 2
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b1 = 63
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	T = aN&b1 - b2 + int32(uint32(aN)>>12)&31*3600 + int32(uint32(aN)>>6)&b1*60
	b3 = 86400
	if 86399 < uint32(T) {
		goto bg
	}
	b4 = T
bh:
	if T < 0 {
		goto bi
	}
	aO = b4
bj:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aO
	b5 = aO
	b6 = b2
bk:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = b5 + b6
	if b7 < 0 {
		goto bl
	}
	b8 = base.B2i32(86399 < uint32(b7))
bm:
	aP = eM + b8
	goto a9
bf:
	eK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b5 = eL
	b6 = eK
	goto bk
bg:
	b4 = T - b3
	goto bh
bi:
	aO = T + b3
	goto bj
bl:
	b8 = -1
	goto bm
ba:
	m.StepsLeft = c - 1
	gJ = Fn366(m, e)
	a = m.M
	c = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto be
	}
	dl = gJ
	goto bb
bc:
	ca = 4
	m.StepsLeft = c - 1
	Fn367(m, aP, dl, w+12, w+8, w+ca)
	a = m.M
	c = m.StepsLeft
	eQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = eR | ca
	eS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = eS&131071 | eT<<22 | eU<<17
	goto i
bd:
	m.G0 = w + 16
	goto j
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aR = base.I32_rem_s(E, int32(100))
	if E&3 == 0 {
		goto bn
	}
bo:
	cb = 0
	if E < cb {
		goto bp
	}
	e8 = base.I32_rem_u_s(E, int32(400))
	cc = e8
bq:
	if cc != 0 {
		goto br
	}
	cd = 6
bs:
	bb = E
	bc = U
	bd = aR
	be = V
	bq = h
	br = Z
	as = cd
	goto f
bn:
	if aR != 0 {
		bb = E
		bc = U
		bd = aR
		be = V
		bq = h
		br = Z
		as = 6
		goto f
	}
	goto bo
bp:
	e7 = base.I32_rem_u_s(E^-1, int32(400))
	cc = 399 - e7
	goto bq
br:
	cd = cb
	goto bs
L:
	if ai != 0 {
		aW = ai
		aX = aj
		bj = aa
		goto Q
	}
	aS = v & 4
	if aS != 0 {
		a1 = W
		a2 = aS
		J = v
		F = aj
		G = aa
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = aS
	A = fa
	goto M
N:
	m.StepsLeft = c - 1
	gK = Fn366(m, b)
	a = m.M
	c = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		k = b
		l = W
		n = aT
		o = v
		p = A
		s = h
		t = aa
		q = 4
		goto a
	}
	N = gK
	goto O
P:
	ce = d + 12
	cf = d + 8
	cg = d + 4
	ay = base.F64_convert_i32_s(A)
	if uint32(A-538000001) < 3392967295 {
		goto k
	}
	if base.B2i32(base.F64_le(N, ay) == 0)&base.F64_ne(N, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto k
	}
	ch = A << 2
	aU = ch - 6884477
	if aU < 0 {
		goto bt
	}
	cl = 146097
	cm = base.I32_div_u_s(aU, cl)
	cn = aU - cm*cl
	co = cm
bu:
	dG = base.I64_extend_i32_u(cn|3) * 2939745
	aV = base.I32_wrap_i64(dG)
	fe = base.B2i32(3598247879 < uint32(aV))
	*(*int32)(unsafe.Add(a, uint32(ce))) = base.I32_wrap_i64(int64(uint64(dG)>>32)) + co*100 + fe
	ff = base.I32_div_u_s(aV, int32(11758980))
	cp = ff*2141 + 197913
	cq = int32(uint32(cp) >> 16)
	if 3598247879 < uint32(aV) {
		goto bv
	}
	cr = cq
bw:
	*(*int32)(unsafe.Add(a, uint32(cf))) = cr
	fg = base.I32_div_u_s(cp&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(cg))) = fg + 1
bx:
	fh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(b)))
	ct = fi | 4
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = fj << 17
	fk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cv = cu | fk<<22
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv
	a1 = cu
	a2 = cv
	J = ct
	F = A
	G = N
	goto c
k:
	if base.F64_gt(N, ay) != 0 {
		goto by
	}
	dm = base.F64_floor(base.F64_div(base.F64_add(ay, float64(-1.86721625e+06)), float64(36524.25)))
	dn = base.F64_sub(base.F64_add(dm, base.F64_convert_i32_s(A+1)), base.F64_floor(base.F64_mul(dm, float64(0.25))))
bz:
	do = base.F64_add(dn, float64(1524))
	dp = float64(365.25)
	dq = base.F64_floor(base.F64_div(base.F64_add(do, float64(-122.1)), dp))
	dr = base.F64_sub(do, base.F64_floor(base.F64_mul(dq, dp)))
	bi = base.F64_floor(base.F64_div(dr, float64(30.6001)))
	cs = base.F64_le(bi, float64(13))
	if cs != 0 {
		goto bA
	}
	ds = float64(-4715)
bB:
	*(*int32)(unsafe.Add(a, uint32(ce))) = base.I32_trunc_sat_f64_s(base.F64_add(dq, ds))
	if cs != 0 {
		goto bC
	}
	dt = float64(-13)
bD:
	*(*int32)(unsafe.Add(a, uint32(cf))) = base.I32_trunc_sat_f64_s(base.F64_add(bi, dt))
	*(*int32)(unsafe.Add(a, uint32(cg))) = base.I32_trunc_sat_f64_s(base.F64_sub(dr, base.F64_floor(base.F64_mul(bi, float64(30.6001)))))
	goto bx
bt:
	ci = 6884476 - ch
	cj = 146097
	ck = base.I32_div_u_s(ci, cj)
	cn = ck*cj - ci + 146096
	co = ck ^ -1
	goto bu
bv:
	cr = cq - 12
	goto bw
by:
	dn = ay
	goto bz
bA:
	ds = float64(-4716)
	goto bB
bC:
	dt = float64(-1)
	goto bD
R:
	ak = 0
	fm = m.G1
	if fm == 2 {
		goto bE
	}
	f = b
	cw = ak
	cx = ak
	bk = float64(0)
bF:
	fu = m.G1
	if fu == 2 {
		goto bG
	}
	cy = ak
bH:
	fB = m.G1
	if fB == 0 {
		goto bI
	}
	am = cw
	cB = ak
	x = cx
bJ:
	fD = m.G1
	if fD == 0 {
		goto bK
	}
	a0 = am
bL:
	fH = m.G1
	cK = 0
	if base.B2i32(fH == cK)|base.B2i32(cy == cK) != 0 {
		goto bM
	}
	du = bk
bN:
	fJ = m.G1
	if fJ == 0 {
		goto bO
	}
l:
	fP = m.G1
	if fP == 0 {
		goto bP
	}
m:
	fZ = m.G1
	if fZ == 1 {
		k = b
		l = W
		n = aW
		o = v
		p = aX
		s = h
		t = bj
		q = 5
		goto a
	}
	goto S
bE:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 20
	fq = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(al)))
	fs = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gL = *(*float64)(unsafe.Add(a, uint32(al)+12))
	f = fr
	cw = fs
	cx = ft
	bk = gL
	goto bF
bQ:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(an)+12)) = bk
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 20
	goto m
bG:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cy = fA
	goto bH
bI:
	fC = m.G0
	cz = fC - 16
	m.G0 = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	am = cA
	cB = cA & 4
	x = cz
	goto bJ
bK:
	if cB != 0 {
		goto l
	}
	if am&2 != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am | 2
	aY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cC = 63
	cD = *(*int32)(unsafe.Add(a, uint32(f)+28))
	X = aY&cC - cD + int32(uint32(aY)>>12)&31*3600 + int32(uint32(aY)>>6)&cC*60
	cE = 86400
	if 86399 < uint32(X) {
		goto bS
	}
	cF = X
bT:
	if X < 0 {
		goto bU
	}
	aZ = cF
bV:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aZ
	cG = aZ
	cH = cD
bW:
	fG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cI = cG + cH
	if cI < 0 {
		goto bX
	}
	cJ = base.B2i32(86399 < uint32(cI))
bY:
	a0 = fG + cJ
	goto bL
bR:
	fE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cG = fF
	cH = fE
	goto bW
bS:
	cF = X - cE
	goto bT
bU:
	aZ = X + cE
	goto bV
bX:
	cJ = -1
	goto bY
bM:
	m.StepsLeft = c - 1
	gM = Fn366(m, f)
	a = m.M
	c = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		goto bQ
	}
	du = gM
	goto bN
bO:
	cL = 4
	m.StepsLeft = c - 1
	Fn367(m, a0, du, x+12, x+8, x+cL)
	a = m.M
	c = m.StepsLeft
	fK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = fL | cL
	fM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = fM&131071 | fN<<22 | fO<<17
	goto l
bP:
	m.G0 = x + 16
	goto m
T:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)))
	cM = f1
	goto U
V:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = f3
	K = J & 128
	goto W
X:
	cN = f4
	goto Y
Z:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(i == 6) != 0 {
		goto bZ
	}
	bl = h
b0:
	f7 = m.G1
	if f7 == 0 {
		O = bl
		goto ad
	}
	bm = bl
	goto aa
bZ:
	m.StepsLeft = c - 1
	gN = Fn366(m, b)
	a = m.M
	c = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		k = b
		l = g
		n = K
		o = J
		p = F
		s = h
		t = G
		q = 6
		goto a
	}
	bl = gN
	goto b0
ab:
	m.StepsLeft = c - 1
	gO = Fn366(m, b)
	a = m.M
	c = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		k = b
		l = g
		n = K
		o = J
		p = F
		s = bm
		t = G
		q = 7
		goto a
	}
	dv = gO
	goto ac
ae:
	B = g
	aq = K
	ar = J
	cT = K
	goto ak
af:
	if g < 0 {
		goto b1
	}
	gd = base.I32_div_u_s(g, int32(100))
	a3 = gd
b2:
	a4 = 2
	a5 = g * 1461
	if g < 0 {
		goto b3
	}
	cP = int32(uint32(a5) >> (uint(a4) % 32))
b4:
	a8 = a5
	ap = a3>>(uint(a4)%32) + (cP - a3) + 1721120
	goto d
b1:
	cO = -1
	gc = base.I32_div_u_s(g^cO, int32(100))
	a3 = gc ^ cO
	goto b2
b3:
	cP = a5 >> (uint(a4) % 32)
	goto b4
ag:
	cQ = -1
	ge = base.I32_div_u_s(g^cQ, int32(100))
	a6 = ge ^ cQ
	goto ah
ai:
	cR = ao >> (uint(a7) % 32)
	goto aj
al:
	cU = ga
	goto am
an:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(i == 8) != 0 {
		goto b5
	}
	bn = O
b6:
	gj = m.G1
	if gj == 0 {
		ab = bn
		goto ar
	}
	bo = bn
	goto ao
b5:
	m.StepsLeft = c - 1
	gP = Fn366(m, b)
	a = m.M
	c = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		k = b
		l = B
		n = aq
		o = ar
		p = F
		s = O
		t = G
		q = 8
		goto a
	}
	bn = gP
	goto b6
ap:
	m.StepsLeft = c - 1
	gQ = Fn366(m, b)
	a = m.M
	c = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		k = b
		l = B
		n = aq
		o = ar
		p = F
		s = bo
		t = G
		q = 9
		goto a
	}
	dw = gQ
	goto aq
as:
	db = b
	goto aA
e:
	if base.F64_gt(ab, az) != 0 {
		goto b7
	}
	dx = base.F64_floor(base.F64_div(base.F64_add(az, float64(-1.86721625e+06)), float64(36524.25)))
	dy = base.F64_sub(base.F64_add(dx, base.F64_convert_i32_s(B+1)), base.F64_floor(base.F64_mul(dx, float64(0.25))))
b8:
	dz = base.F64_add(dy, float64(1524))
	dA = float64(365.25)
	dB = base.F64_floor(base.F64_div(base.F64_add(dz, float64(-122.1)), dA))
	dC = base.F64_sub(dz, base.F64_floor(base.F64_mul(dB, dA)))
	bp = base.F64_floor(base.F64_div(dC, float64(30.6001)))
	c9 = base.F64_le(bp, float64(13))
	if c9 != 0 {
		goto b9
	}
	dD = float64(-4715)
ca:
	*(*int32)(unsafe.Add(a, uint32(cV))) = base.I32_trunc_sat_f64_s(base.F64_add(dB, dD))
	if c9 != 0 {
		goto cb
	}
	dE = float64(-13)
cc:
	*(*int32)(unsafe.Add(a, uint32(cW))) = base.I32_trunc_sat_f64_s(base.F64_add(bp, dE))
	*(*int32)(unsafe.Add(a, uint32(cX))) = base.I32_trunc_sat_f64_s(base.F64_sub(dC, base.F64_floor(base.F64_mul(bp, float64(30.6001)))))
	goto ax
at:
	cZ = 6884476 - cY
	c0 = 146097
	c1 = base.I32_div_u_s(cZ, c0)
	c4 = c1*c0 - cZ + 146096
	c5 = c1 ^ -1
	goto au
av:
	c8 = c7 - 12
	goto aw
b7:
	dy = az
	goto b8
b9:
	dD = float64(-4716)
	goto ca
cb:
	dE = float64(-1)
	goto cc
ay:
	da = 6
	goto az
aB:
	m.G0 = d + 16
	m.StepsLeft = c
	return as
aC:
	m.StepsLeft = c - 1
	Fn4020(m, Y, 16871513)
	a = m.M
	c = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		k = Y
		l = at
		n = au
		o = av
		p = aw
		s = aA
		t = aB
		q = 10
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn345(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, de, df, dg, dh, di, x, dj, dk, dl, dm, dn, do, dp, dq, e int32
	var W, bm, bn, X, Y, h, t, dr, ds, dt, du, dv, dw, dx, i, dy int32
	var dz, aN, O, d, dA, dB, bo, bp, aO, an, v, dC, Z, bq, aP, aQ int32
	var aR, dD, br, dE, dF, bs, E, dG, bt, bu, dH, bv, y, aS, dI, dJ int32
	var bw, dK, aT, dL, F, dM, dN, dO, dP, u, dQ, dR, bx, by, aU, ao int32
	var ap, dS, aa, bz, aV, aW, aX, dT, dU, dV, bA, bB, dW, bC, bD, dX int32
	var bE, bF, bG, aq, c, ar, bH, J, dY, dZ, d0, ab, w, d1, bI, d2 int32
	var d3, d4, aY, d5, z, d6, d7, d8, G, d9, bJ, as, P, ea, bK, eb int32
	var K, ec, ed, ee, bL, bM, bN, bO, aZ, bP, bQ, bR, bS, bT, bU, bV int32
	var a0, ef, eg, bW, bX, bY, eh, bZ, ei, ej, ek, el, b0, b1, b2, a1 int32
	var em, at, en, eo, ep, eq, er, au, es, et, eu, f, b3, b4, ev, ew int32
	var ex, ey, ez, eA, eB, b5, eC, eD, b6, b7, av, b8, A, eE, eF, eG int32
	var a2, b9, ca, ac, cb, cc, a3, cd, ce, eH, cf, cg, a4, eI, ch, eJ int32
	var eK, ci, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, aw, eX int32
	var eY, eZ, e0, a5, a6, a7, e1, cj, e2, Q, ax, R, e3, e4, L, e5 int32
	var e6, e7, ck, cl, cm, cn, a8, co, cp, cq, cr, cs, ct, cu, a9, e8 int32
	var e9, cv, cw, cx, fa, cy, fb, fc, cz, fd, cA, ba, fe, ay, ff, fg int32
	var fh, fi, fj, az, fk, fl, fm, g, cB, cC, fn, fo, fp, fq, fr, fs int32
	var ft, cD, fu, fv, cE, cF, aA, cG, B, fw, fx, fy, bb, cH, cI, ad int32
	var cJ, cK, bc, cL, cM, fz, cN, cO, bd, fA, cP, fB, fC, cQ, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, aB, fP, fQ, fR, fS, fT int32
	var fU, cR, ae, aC, fV, cS, cT, be, fW, fX, fY, bf, fZ, S, af, ag int32
	var ah, ai, aj, ak, f0, f1, f2, al, aD, aE, aF, aG, aH, aI, f3, f4 int32
	var f5, j, k, l, n, o, p, q, r, f6, f7, f8, f9, ga, gb, C int32
	var gc, gd, ge int32
	var gf, H, gg, I, N, gh, T, aJ, cU, cV, cW, cX, cY, cZ, bg, c0 float64
	var c1, bh, gi, bi, gj, c2, U, gk, V, aK, c3, c4, c5, c6, c7, c8 float64
	var bj, c9, da, bk, gl, bl, gm, db, aL, am, aM, s float64
	var dc, dd int64
	D = 0
	de = m.G1
	if de == 2 {
		goto l
	}
	e = l0
	W = D
	bm = D
	bn = D
	X = D
	Y = D
	h = D
	t = D
	H = float64(0)
m:
	dr = m.G1
	if dr == 2 {
		goto n
	}
	i = D
o:
	dy = m.G1
	if dy == 0 {
		goto p
	}
	O = bm
	d = bn
q:
	dA = m.G1
	if dA == 0 {
		goto r
	}
	aO = W
	an = O
	v = X
s:
	dC = m.G1
	if dC == 0 {
		goto t
	}
	aQ = aO
	aR = Y
u:
	dD = m.G1
	br = 0
	if base.B2i32(dD == br)|base.B2i32(i == br) != 0 {
		goto v
	}
w:
	dF = m.G1
	if dF == 0 {
		goto x
	}
	bs = aQ
	E = aR
y:
	dG = m.G1
	if dG == 0 {
		goto z
	}
	y = bs
	aS = an
A:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
	aT = aS
C:
	dL = m.G1
	if dL != 0 {
		goto D
	}
	F = base.B2i32(aT == 0)
E:
	dM = m.G1
	if dM == 0 {
		goto F
	}
	I = H
G:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
	u = e
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	aU = y
	ao = F
	ap = v
K:
	dS = m.G1
	if dS == 0 {
		goto L
	}
	aW = aU
	aX = E
M:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
O:
	dV = m.G1
	if dV == 0 {
		goto P
	}
	bA = aW
	bB = aX
Q:
	dW = m.G1
	if dW == 0 {
		goto R
	}
	bF = bA
	bG = ao
S:
	aq = u
	c = bF
	ar = bG
	bH = ap
	J = bB
	N = I
T:
	dY = m.G1
	if dY == 0 {
		goto U
	}
	ab = bH
	w = t
V:
	d1 = m.G1
	if ab != 0 {
		goto W
	}
	bI = 1
X:
	if bI != 0 {
		goto Y
	}
	z = ab
Z:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(i == 5) != 0 {
		goto aa
	}
	G = h
ab:
	d9 = m.G1
	if d9 == 0 {
		goto ac
	}
	as = aq
	P = ar
ad:
	ea = m.G1
	if ea == 0 {
		goto ae
	}
	K = as
af:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
	T = N
ah:
	ee = m.G1
	if ee == 0 {
		goto ai
	}
	a1 = K
	bh = T
aj:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(i == 7) != 0 {
		goto ak
	}
al:
	a5 = a1
	a6 = P
	a7 = J
	U = bh
d:
	e1 = m.G1
	if e1 == 0 {
		goto am
	}
	Q = a5
	ax = a6
	R = a7
an:
	e3 = m.G1
	if e3 == 0 {
		goto ao
	}
	L = ax
ap:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(i == 8) != 0 {
		goto aq
	}
	V = U
ar:
	e7 = m.G1
	if e7 == 0 {
		goto as
	}
	ba = L
	bk = V
at:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(i == 9) != 0 {
		goto au
	}
av:
	fT = m.G1
	if fT == 0 {
		goto aw
	}
	cR = ba
ax:
	ae = cR
	aC = R
	aL = bk
e:
	fV = m.G1
	if fV == 0 {
		goto ay
	}
	be = Q
az:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(i == 10) != 0 {
		goto aA
	}
	bf = c
aB:
	fZ = m.G1
	if fZ == 0 {
		goto aC
	}
	S = be
	af = bf
	ag = ae
	ah = z
	ai = aC
	aj = G
	ak = w
	am = aL
b:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(i == 11) != 0 {
		goto aD
	}
aE:
	f2 = m.G1
	if f2 == 0 {
		goto aF
	}
	al = S
	aD = af
	aE = ag
	aF = ah
	aG = ai
	aH = aj
	aI = ak
	aM = am
c:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(i == 12) != 0 {
		goto aG
	}
aH:
	f5 = m.G1
	if f5 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 40
	di = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(x)))
	dk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(x)+20))
	gf = *(*float64)(unsafe.Add(a, uint32(x)+24))
	do = *(*int32)(unsafe.Add(a, uint32(x)+32))
	dp = *(*int32)(unsafe.Add(a, uint32(x)+36))
	dq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e = dj
	W = dk
	bm = dq
	bn = dl
	X = dm
	Y = dn
	h = dp
	t = do
	H = gf
	goto m
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = r
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = p
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 40
	m.StepsLeft = b
	return 0
n:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	i = dx
	goto o
p:
	dz = m.G0
	aN = dz - 32
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = e
	O = base.B2i32(e == 0)
	d = aN
	goto q
r:
	if O != 0 {
		S = e
		af = W
		ag = O
		ah = X
		ai = Y
		aj = h
		ak = t
		am = H
		goto b
	}
	if e&3 != 0 {
		S = e
		af = W
		ag = O
		ah = X
		ai = Y
		aj = h
		ak = t
		am = H
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if dB&31 != 12 {
		S = e
		af = W
		ag = O
		ah = X
		ai = Y
		aj = h
		ak = t
		am = H
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bp = bo & -2
	aO = bp
	an = bp
	v = bo
	goto s
t:
	Z = aO
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = base.B2i32(Z == 17201076)
	if Z == 17201076 {
		bs = Z
		E = bq
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	if aP != 0 {
		Z = aP
		goto aJ
	}
	aQ = aP
	aR = bq
	goto u
v:
	m.StepsLeft = b - 1
	Fn4019(m, an, 17201076)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		j = e
		k = aQ
		l = an
		n = v
		o = aR
		p = h
		q = t
		s = H
		r = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bt = e + 20
	bu = v & 1
	if bu != 0 {
		goto aK
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = dH
aL:
	y = bv
	aS = bu
	goto A
aK:
	bv = bt
	goto aL
B:
	m.StepsLeft = b - 1
	dJ = Fn370(m, y)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dK = m.G1
	if dK == bw {
		j = e
		k = y
		l = aS
		n = v
		o = E
		p = h
		q = t
		s = H
		r = bw
		goto a
	}
	aT = dJ
	goto C
D:
	F = aT
	goto E
F:
	if F != 0 {
		aq = e
		c = y
		ar = F
		bH = v
		J = E
		N = H
		goto T
	}
	gg = *(*float64)(unsafe.Add(a, _consts[0]))
	I = gg
	goto G
H:
	m.StepsLeft = b - 1
	dO = Fn372(m, e, I)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = e
		k = y
		l = F
		n = v
		o = E
		p = h
		q = t
		s = I
		r = 2
		goto a
	}
	u = dO
	goto I
J:
	if u == 0 {
		al = u
		aD = y
		aE = F
		aF = v
		aG = E
		aH = h
		aI = t
		aM = I
		goto c
	}
	if u&3 != 0 {
		al = u
		aD = y
		aE = F
		aF = v
		aG = E
		aH = h
		aI = t
		aM = I
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if dR&31 != 12 {
		al = u
		aD = y
		aE = F
		aF = v
		aG = E
		aH = h
		aI = t
		aM = I
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(u)+16))
	by = bx & -2
	aU = by
	ao = by
	ap = bx
	goto K
L:
	aa = aU
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = base.B2i32(aa == 17201076)
	if aa == 17201076 {
		bA = aa
		bB = bz
		goto Q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	if aV != 0 {
		aa = aV
		goto aM
	}
	aW = aV
	aX = bz
	goto M
N:
	m.StepsLeft = b - 1
	Fn4019(m, ao, 17201076)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		j = u
		k = aW
		l = ao
		n = ap
		o = aX
		p = h
		q = t
		s = I
		r = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bC = u + 20
	bD = ap & 1
	if bD == 0 {
		goto aN
	}
	bE = bC
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	bF = bE
	bG = bD
	goto S
aN:
	dX = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = dX
	goto aO
U:
	dZ = *(*int32)(unsafe.Add(a, _consts[1]))
	d0 = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = d0
	w = dZ
	goto V
W:
	bI = d1
	goto X
Y:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 4) != 0 {
		goto aP
	}
	aY = ab
aQ:
	d5 = m.G1
	if d5 == 0 {
		goto aR
	}
aS:
	z = aY
	goto Z
aP:
	m.StepsLeft = b - 1
	d3 = Fn7939(m, 16852331, 5)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = aq
		k = c
		l = ar
		n = ab
		o = J
		p = h
		q = w
		s = N
		r = 4
		goto a
	}
	aY = d3
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, _consts[2])) = aY
	goto aS
aa:
	m.StepsLeft = b - 1
	d7 = Fn364(m, c)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		j = aq
		k = c
		l = ar
		n = z
		o = J
		p = h
		q = w
		s = N
		r = 5
		goto a
	}
	G = d7
	goto ab
ac:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bJ
	P = bJ & 128
	goto ad
ae:
	if P != 0 {
		a1 = as
		bh = N
		goto aj
	}
	bK = as & 4
	if bK != 0 {
		a5 = bK
		a6 = P
		a7 = J
		U = N
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = eb
	goto af
ag:
	m.StepsLeft = b - 1
	gh = Fn366(m, c)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = K
		k = c
		l = P
		n = z
		o = J
		p = G
		q = w
		s = N
		r = 6
		goto a
	}
	T = gh
	goto ah
ai:
	bL = d + 28
	bM = d + 24
	bN = d + 20
	aJ = base.F64_convert_i32_s(K)
	if uint32(K-538000001) < 3392967295 {
		goto f
	}
	if base.B2i32(base.F64_le(T, aJ) == 0)&base.F64_ne(T, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	bO = K << 2
	aZ = bO - 6884477
	if aZ < 0 {
		goto aT
	}
	bS = 146097
	bT = base.I32_div_u_s(aZ, bS)
	bU = aZ - bT*bS
	bV = bT
aU:
	dc = base.I64_extend_i32_u(bU|3) * 2939745
	a0 = base.I32_wrap_i64(dc)
	ef = base.B2i32(3598247879 < uint32(a0))
	*(*int32)(unsafe.Add(a, uint32(bL))) = base.I32_wrap_i64(int64(uint64(dc)>>32)) + bV*100 + ef
	eg = base.I32_div_u_s(a0, int32(11758980))
	bW = eg*2141 + 197913
	bX = int32(uint32(bW) >> 16)
	if 3598247879 < uint32(a0) {
		goto aV
	}
	bY = bX
aW:
	*(*int32)(unsafe.Add(a, uint32(bM))) = bY
	eh = base.I32_div_u_s(bW&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(bN))) = eh + 1
aX:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+24))
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	b0 = el | 4
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	b1 = ek << 22
	b2 = b1 | ej<<17
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b2
	a5 = b2
	a6 = b1
	a7 = b0
	U = T
	goto d
f:
	if base.F64_gt(T, aJ) != 0 {
		goto aY
	}
	cU = base.F64_floor(base.F64_div(base.F64_add(aJ, float64(-1.86721625e+06)), float64(36524.25)))
	cV = base.F64_sub(base.F64_add(cU, base.F64_convert_i32_s(K+1)), base.F64_floor(base.F64_mul(cU, float64(0.25))))
aZ:
	cW = base.F64_add(cV, float64(1524))
	cX = float64(365.25)
	cY = base.F64_floor(base.F64_div(base.F64_add(cW, float64(-122.1)), cX))
	cZ = base.F64_sub(cW, base.F64_floor(base.F64_mul(cY, cX)))
	bg = base.F64_floor(base.F64_div(cZ, float64(30.6001)))
	bZ = base.F64_le(bg, float64(13))
	if bZ != 0 {
		goto a0
	}
	c0 = float64(-4715)
a1:
	*(*int32)(unsafe.Add(a, uint32(bL))) = base.I32_trunc_sat_f64_s(base.F64_add(cY, c0))
	if bZ != 0 {
		goto a2
	}
	c1 = float64(-13)
a3:
	*(*int32)(unsafe.Add(a, uint32(bM))) = base.I32_trunc_sat_f64_s(base.F64_add(bg, c1))
	*(*int32)(unsafe.Add(a, uint32(bN))) = base.I32_trunc_sat_f64_s(base.F64_sub(cZ, base.F64_floor(base.F64_mul(bg, float64(30.6001)))))
	goto aX
aT:
	bP = 6884476 - bO
	bQ = 146097
	bR = base.I32_div_u_s(bP, bQ)
	bU = bR*bQ - bP + 146096
	bV = bR ^ -1
	goto aU
aV:
	bY = bX - 12
	goto aW
aY:
	cV = aJ
	goto aZ
a0:
	c0 = float64(-4716)
	goto a1
a2:
	c1 = float64(-1)
	goto a3
ak:
	at = 0
	en = m.G1
	if en == 2 {
		goto a4
	}
	f = c
	b3 = at
	b4 = at
	bi = float64(0)
a5:
	ev = m.G1
	if ev == 2 {
		goto a6
	}
	b5 = at
a7:
	eC = m.G1
	if eC == 0 {
		goto a8
	}
	av = b3
	b8 = at
	A = b4
a9:
	eE = m.G1
	if eE == 0 {
		goto ba
	}
	a4 = av
bb:
	eI = m.G1
	ch = 0
	if base.B2i32(eI == ch)|base.B2i32(b5 == ch) != 0 {
		goto bc
	}
	c2 = bi
bd:
	eK = m.G1
	if eK == 0 {
		goto be
	}
g:
	eQ = m.G1
	if eQ == 0 {
		goto bf
	}
h:
	e0 = m.G1
	if e0 == 1 {
		j = a1
		k = c
		l = P
		n = z
		o = J
		p = G
		q = w
		s = bh
		r = 7
		goto a
	}
	goto al
a4:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 20
	er = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(au)))
	et = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gi = *(*float64)(unsafe.Add(a, uint32(au)+12))
	f = es
	b3 = et
	b4 = eu
	bi = gi
	goto a5
bg:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = f
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(aw)+12)) = bi
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 20
	goto h
a6:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	b5 = eB
	goto a7
a8:
	eD = m.G0
	b6 = eD - 16
	m.G0 = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	av = b7
	b8 = b7 & 4
	A = b6
	goto a9
ba:
	if b8 != 0 {
		goto g
	}
	if av&2 != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = av | 2
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b9 = 63
	ca = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ac = a2&b9 - ca + int32(uint32(a2)>>12)&31*3600 + int32(uint32(a2)>>6)&b9*60
	cb = 86400
	if 86399 < uint32(ac) {
		goto bi
	}
	cc = ac
bj:
	if ac < 0 {
		goto bk
	}
	a3 = cc
bl:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a3
	cd = a3
	ce = ca
bm:
	eH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = cd + ce
	if cf < 0 {
		goto bn
	}
	cg = base.B2i32(86399 < uint32(cf))
bo:
	a4 = eH + cg
	goto bb
bh:
	eF = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cd = eG
	ce = eF
	goto bm
bi:
	cc = ac - cb
	goto bj
bk:
	a3 = ac + cb
	goto bl
bn:
	cg = -1
	goto bo
bc:
	m.StepsLeft = b - 1
	gj = Fn366(m, f)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bg
	}
	c2 = gj
	goto bd
be:
	ci = 4
	m.StepsLeft = b - 1
	Fn367(m, a4, c2, A+12, A+8, A+ci)
	a = m.M
	b = m.StepsLeft
	eL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eM | ci
	eN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = eN&131071 | eO<<22 | eP<<17
	goto g
bf:
	m.G0 = A + 16
	goto h
am:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = e2
	ax = cj & 128
	R = cj
	goto an
ao:
	if ax != 0 {
		ba = ax
		bk = U
		goto at
	}
	if R&4 != 0 {
		ae = Q
		aC = R
		aL = U
		goto e
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = e4
	goto ap
aq:
	m.StepsLeft = b - 1
	gk = Fn366(m, c)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		j = Q
		k = c
		l = L
		n = z
		o = R
		p = G
		q = w
		s = U
		r = 8
		goto a
	}
	V = gk
	goto ar
as:
	ck = d + 28
	cl = d + 24
	cm = d + 20
	aK = base.F64_convert_i32_s(L)
	if uint32(L-538000001) < 3392967295 {
		goto i
	}
	if base.B2i32(base.F64_le(V, aK) == 0)&base.F64_ne(V, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto i
	}
	cn = L << 2
	a8 = cn - 6884477
	if a8 < 0 {
		goto bp
	}
	cr = 146097
	cs = base.I32_div_u_s(a8, cr)
	ct = a8 - cs*cr
	cu = cs
bq:
	dd = base.I64_extend_i32_u(ct|3) * 2939745
	a9 = base.I32_wrap_i64(dd)
	e8 = base.B2i32(3598247879 < uint32(a9))
	*(*int32)(unsafe.Add(a, uint32(ck))) = base.I32_wrap_i64(int64(uint64(dd)>>32)) + cu*100 + e8
	e9 = base.I32_div_u_s(a9, int32(11758980))
	cv = e9*2141 + 197913
	cw = int32(uint32(cv) >> 16)
	if 3598247879 < uint32(a9) {
		goto br
	}
	cx = cw
bs:
	*(*int32)(unsafe.Add(a, uint32(cl))) = cx
	fa = base.I32_div_u_s(cv&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(cm))) = fa + 1
bt:
	fb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fd | 4
	cA = fc<<17 | cz<<22
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cA
	ae = cA
	aC = cz
	aL = V
	goto e
i:
	if base.F64_gt(V, aK) != 0 {
		goto bu
	}
	c3 = base.F64_floor(base.F64_div(base.F64_add(aK, float64(-1.86721625e+06)), float64(36524.25)))
	c4 = base.F64_sub(base.F64_add(c3, base.F64_convert_i32_s(L+1)), base.F64_floor(base.F64_mul(c3, float64(0.25))))
bv:
	c5 = base.F64_add(c4, float64(1524))
	c6 = float64(365.25)
	c7 = base.F64_floor(base.F64_div(base.F64_add(c5, float64(-122.1)), c6))
	c8 = base.F64_sub(c5, base.F64_floor(base.F64_mul(c7, c6)))
	bj = base.F64_floor(base.F64_div(c8, float64(30.6001)))
	cy = base.F64_le(bj, float64(13))
	if cy != 0 {
		goto bw
	}
	c9 = float64(-4715)
bx:
	*(*int32)(unsafe.Add(a, uint32(ck))) = base.I32_trunc_sat_f64_s(base.F64_add(c7, c9))
	if cy != 0 {
		goto by
	}
	da = float64(-13)
bz:
	*(*int32)(unsafe.Add(a, uint32(cl))) = base.I32_trunc_sat_f64_s(base.F64_add(bj, da))
	*(*int32)(unsafe.Add(a, uint32(cm))) = base.I32_trunc_sat_f64_s(base.F64_sub(c8, base.F64_floor(base.F64_mul(bj, float64(30.6001)))))
	goto bt
bp:
	co = 6884476 - cn
	cp = 146097
	cq = base.I32_div_u_s(co, cp)
	ct = cq*cp - co + 146096
	cu = cq ^ -1
	goto bq
br:
	cx = cw - 12
	goto bs
bu:
	c4 = aK
	goto bv
bw:
	c9 = float64(-4716)
	goto bx
by:
	da = float64(-1)
	goto bz
au:
	ay = 0
	ff = m.G1
	if ff == 2 {
		goto bA
	}
	g = c
	cB = ay
	cC = ay
	bl = float64(0)
bB:
	fn = m.G1
	if fn == 2 {
		goto bC
	}
	cD = ay
bD:
	fu = m.G1
	if fu == 0 {
		goto bE
	}
	aA = cB
	cG = ay
	B = cC
bF:
	fw = m.G1
	if fw == 0 {
		goto bG
	}
	bd = aA
bH:
	fA = m.G1
	cP = 0
	if base.B2i32(fA == cP)|base.B2i32(cD == cP) != 0 {
		goto bI
	}
	db = bl
bJ:
	fC = m.G1
	if fC == 0 {
		goto bK
	}
j:
	fI = m.G1
	if fI == 0 {
		goto bL
	}
k:
	fS = m.G1
	if fS == 1 {
		j = Q
		k = c
		l = ba
		n = z
		o = R
		p = G
		q = w
		s = bk
		r = 9
		goto a
	}
	goto av
bA:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 20
	fj = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(az)))
	fl = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(az)+8))
	gl = *(*float64)(unsafe.Add(a, uint32(az)+12))
	g = fk
	cB = fl
	cC = fm
	bl = gl
	goto bB
bM:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = g
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(aB)+12)) = bl
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 20
	goto k
bC:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cD = ft
	goto bD
bE:
	fv = m.G0
	cE = fv - 16
	m.G0 = cE
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = cF
	cG = cF & 4
	B = cE
	goto bF
bG:
	if cG != 0 {
		goto j
	}
	if aA&2 != 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aA | 2
	bb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cH = 63
	cI = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ad = bb&cH - cI + int32(uint32(bb)>>12)&31*3600 + int32(uint32(bb)>>6)&cH*60
	cJ = 86400
	if 86399 < uint32(ad) {
		goto bO
	}
	cK = ad
bP:
	if ad < 0 {
		goto bQ
	}
	bc = cK
bR:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bc
	cL = bc
	cM = cI
bS:
	fz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cN = cL + cM
	if cN < 0 {
		goto bT
	}
	cO = base.B2i32(86399 < uint32(cN))
bU:
	bd = fz + cO
	goto bH
bN:
	fx = *(*int32)(unsafe.Add(a, uint32(g)+28))
	fy = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cL = fy
	cM = fx
	goto bS
bO:
	cK = ad - cJ
	goto bP
bQ:
	bc = ad + cJ
	goto bR
bT:
	cO = -1
	goto bU
bI:
	m.StepsLeft = b - 1
	gm = Fn366(m, g)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		goto bM
	}
	db = gm
	goto bJ
bK:
	cQ = 4
	m.StepsLeft = b - 1
	Fn367(m, bd, db, B+12, B+8, B+cQ)
	a = m.M
	b = m.StepsLeft
	fD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = fE | cQ
	fF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = fF&131071 | fG<<22 | fH<<17
	goto j
bL:
	m.G0 = B + 16
	goto k
aw:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cR = fU
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = int32(uint32(ae)>>16)&62 | cS
	cT = int32(uint32(Q)>>21)&30 | cS
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cT
	be = cT
	goto az
aA:
	m.StepsLeft = b - 1
	fX = Fn8625(m, w, z, 3, d)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		j = be
		k = c
		l = ae
		n = z
		o = aC
		p = G
		q = w
		s = aL
		r = 10
		goto a
	}
	bf = fX
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 16
	m.G0 = d + 32
	m.StepsLeft = b
	return bf
aD:
	m.StepsLeft = b - 1
	Fn4020(m, S, 16871513)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		j = S
		k = af
		l = ag
		n = ah
		o = ai
		p = aj
		q = ak
		s = am
		r = 11
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	Fn4020(m, al, 16871513)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		j = al
		k = aD
		l = aE
		n = aF
		o = aG
		p = aH
		q = aI
		s = aM
		r = 12
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var C, aJ, aK, aL, aM, aN, n, aO, aP, aQ, aR, aS, aT, aU, aV, b int32
	var k, f, z, ac, P, Q, E, aW, aX, aY, aZ, a0, a1, a2, l, a3 int32
	var a4, F, a5, ad, a6, a7, e, a8, ae, a9, af, ba, bb, G, R, bc int32
	var bd, ag, be, g, bf, ah, ai, bg, aj, ak, bh, bi, H, S, bj, bk int32
	var bl, h, bm, al, bn, bo, am, T, bp, bq, br, x, bs, bt, I, bu int32
	var bv, bw, i, bx, an, by, bz, bA, J, bB, bC, bD, c, bE, ao, ap int32
	var bF, bG, bH, bI, D, bJ, aq, bK, bL, bM, U, bN, V, bO, bP, K int32
	var bQ, bR, bS, j, bT, ar, bU, bV, as, at, au, L, bW, bX, av, W int32
	var bY, bZ, b0, X, b1, b2, b3, N, b4, o, p, q, r, s, t, b5 int32
	var b6, b7, b8, b9, ca, u, cb, cc, cd int32
	var aw, ce, cf, Y, y, ax, cg, ay, Z, az, ch, aA, aa, aB, ci, aC int64
	var O, aD, cj, aE, ab, aF, ck, cl, aG, aH, A, B, aI, cm, cn, co int64
	var v, w int64
	C = 0
	aw = 0
	aJ = m.G1
	if aJ == 2 {
		goto b
	}
	b = l0
	k = l1
	f = l2
	z = l3
	ac = C
	P = C
	Q = C
	E = C
	Y = aw
	y = aw
c:
	aW = m.G1
	if aW == 2 {
		goto d
	}
	l = C
e:
	a3 = m.G1
	if a3 == 0 {
		goto f
	}
	F = ac
g:
	a5 = m.G1
	ad = 0
	if base.B2i32(a5 == ad)|base.B2i32(l == ad) != 0 {
		goto h
	}
	e = Q
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	G = F
	R = P
	Z = Y
k:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	g = G
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	H = R
	S = E
	aa = Z
o:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(l == 2) != 0 {
		goto p
	}
	h = H
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	T = S
	O = aa
s:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(l == 3) != 0 {
		goto t
	}
	x = T
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	I = g
w:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(l == 4) != 0 {
		goto x
	}
	i = h
y:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	J = I
	ab = O
A:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 5) != 0 {
		goto B
	}
	c = J
C:
	bE = m.G1
	if bE == 0 {
		goto D
	}
	D = i
	A = ab
	B = y
E:
	bJ = m.G1
	if D != 0 {
		goto F
	}
	aq = 1
G:
	if aq != 0 {
		goto H
	}
	V = D
I:
	bO = m.G1
	if bO == 0 {
		goto J
	}
	K = k
K:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(l == 7) != 0 {
		goto L
	}
	j = V
M:
	bT = m.G1
	if bT == 0 {
		goto N
	}
	at = K
O:
	au = at
	L = j
P:
	bW = m.G1
	if bW == 0 {
		goto Q
	}
	W = au
R:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(l == 8) != 0 {
		goto S
	}
	X = W
T:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(l == 9) != 0 {
		goto U
	}
	N = b
V:
	b4 = m.G1
	if b4 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 48
	aN = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ce = *(*int64)(unsafe.Add(a, uint32(n)+32))
	cf = *(*int64)(unsafe.Add(a, uint32(n)+40))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = aO
	k = aV
	f = aP
	z = aQ
	ac = aR
	P = aS
	Q = aT
	E = aU
	Y = ce
	y = cf
	goto c
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = t
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = w
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 48
	m.StepsLeft = d
	return 0
d:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	l = a2
	goto e
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	F = a4
	goto g
h:
	m.StepsLeft = d - 1
	a6 = Fn5868(m, F, 48, 28)
	a = m.M
	d = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		o = k
		p = F
		q = P
		r = Q
		s = E
		v = Y
		w = y
		t = 0
		goto a
	}
	e = a6
	goto i
j:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = ax
	*(*int64)(unsafe.Add(a, uint32(e+12))) = ax
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 12288
	cg = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = cg
	ay = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 42
	ae = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ae + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	af = a9 << 15
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af | ba&32767
	bb = *(*int32)(unsafe.Add(a, uint32(b)+204))
	G = bb
	R = af
	Z = ay
	goto k
l:
	m.StepsLeft = d - 1
	bd = Fn5868(m, G, 43, 36)
	a = m.M
	d = m.StepsLeft
	ag = 1
	be = m.G1
	if be == ag {
		o = k
		p = G
		q = R
		r = e
		s = E
		v = Z
		w = y
		t = ag
		goto a
	}
	g = bd
	goto m
n:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = az
	*(*int64)(unsafe.Add(a, uint32(g+12))) = az
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 11008
	ch = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = ch
	aA = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = aA
	ah = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ah + ai
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ah
	ak = bg << 15
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ak | bh&32767
	bi = *(*int32)(unsafe.Add(a, uint32(b)+204))
	H = bi
	S = ak
	aa = aA
	goto o
p:
	m.StepsLeft = d - 1
	bk = Fn5868(m, H, 48, 28)
	a = m.M
	d = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		o = k
		p = g
		q = H
		r = e
		s = S
		v = aa
		w = y
		t = 2
		goto a
	}
	h = bk
	goto q
r:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(h+4))) = aB
	*(*int64)(unsafe.Add(a, uint32(h+12))) = aB
	*(*int32)(unsafe.Add(a, uint32(h+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = 12288
	ci = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = ci
	aC = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 134
	al = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = al + 1
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	am = bn&32767 | bo<<15
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	T = am
	O = aC
	goto s
t:
	m.StepsLeft = d - 1
	bq = Fn821(m, b, g, h)
	a = m.M
	d = m.StepsLeft
	br = m.G1
	if br == 1 {
		o = k
		p = g
		q = h
		r = e
		s = T
		v = O
		w = y
		t = 3
		goto a
	}
	x = bq
	goto u
v:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+204))
	I = bt
	goto w
x:
	m.StepsLeft = d - 1
	bv = Fn5868(m, I, 48, 28)
	a = m.M
	d = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		o = k
		p = I
		q = h
		r = e
		s = x
		v = O
		w = y
		t = 4
		goto a
	}
	i = bv
	goto y
z:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = aD
	*(*int64)(unsafe.Add(a, uint32(i+12))) = aD
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 12288
	cj = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = cj
	aE = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 38
	an = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = an + 1
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i))) = by&32767 | bz<<15
	bA = *(*int32)(unsafe.Add(a, uint32(b)+204))
	J = bA
	ab = aE
	goto A
B:
	m.StepsLeft = d - 1
	bC = Fn5868(m, J, 79, 52)
	a = m.M
	d = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		o = k
		p = J
		q = i
		r = e
		s = x
		v = ab
		w = y
		t = 5
		goto a
	}
	c = bC
	goto C
D:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aF
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aF
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 20224
	ck = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cl
	ao = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ao
	bF = *(*int32)(unsafe.Add(a, uint32(z)))
	aG = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aG
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bG&32767 | bF<<15
	aH = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aH
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bI = bH & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bI)
	D = base.B2i32(k == ap)
	A = aG
	B = aH
	goto E
F:
	aq = bJ
	goto G
H:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(l == 6) != 0 {
		goto X
	}
	U = D
Y:
	bN = m.G1
	if bN == 0 {
		au = k
		L = U
		goto P
	}
	V = U
	goto I
X:
	m.StepsLeft = d - 1
	bL = Fn896(m, b, k, e, z)
	a = m.M
	d = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		o = k
		p = c
		q = D
		r = e
		s = x
		v = A
		w = B
		t = 6
		goto a
	}
	U = bL
	goto Y
J:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+204))
	K = bP
	goto K
L:
	m.StepsLeft = d - 1
	bR = Fn5868(m, K, 78, 44)
	a = m.M
	d = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		o = K
		p = c
		q = V
		r = e
		s = x
		v = A
		w = B
		t = 7
		goto a
	}
	j = bR
	goto M
N:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = aI
	*(*int64)(unsafe.Add(a, uint32(j+12))) = aI
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 19968
	cm = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = cn
	ar = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ar
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	as = bU&32767 | bV<<15
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = A
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = B
	at = as
	goto O
Q:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	av = bX | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(av)
	W = av
	goto R
S:
	m.StepsLeft = d - 1
	bZ = Fn834(m, b, x, f)
	a = m.M
	d = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		o = W
		p = c
		q = L
		r = e
		s = x
		v = A
		w = B
		t = 8
		goto a
	}
	X = bZ
	goto T
U:
	m.StepsLeft = d - 1
	b2 = Fn835(m, b, L, X, z)
	a = m.M
	d = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		o = X
		p = c
		q = L
		r = e
		s = x
		v = A
		w = B
		t = 9
		goto a
	}
	N = b2
	goto V
W:
	if N != 0 {
		goto Z
	}
aa:
	m.StepsLeft = d
	return c
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	co = *(*int64)(unsafe.Add(a, uint32(N)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = co
	goto aa
}
func Fn884(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, dz, dA, dB, dC, dD, u, dE, dF, dG, dH, dI, dJ, dK, d, c int32
	var bV, bW, bX, A, bY, dL, dM, dN, dO, dP, dQ, dR, k, dS, dT, bZ int32
	var b0, b1, U, B, l, g, dU, b2, dV, b3, aK, V, dW, aL, dX, dY int32
	var b4, aM, b5, b6, b7, C, b8, b9, ca, dZ, cb, aN, cc, cd, ce, cf int32
	var aO, aP, cg, aQ, d0, W, D, ch, d1, aR, ci, d2, cj, ck, d3, aS int32
	var cl, d4, cm, aT, d5, cn, co, aU, cp, cq, aV, X, d6, cr, cs, d7 int32
	var ct, aW, d8, cu, d9, aX, aY, Y, aZ, a0, ea, cv, cw, a1, a2, a3 int32
	var Z, cx, eb, cy, ec, ed, E, F, cz, ee, a4, cA, ef, cB, cC, cD int32
	var eg, a5, cE, eh, cF, a6, G, cG, cH, a7, ei, cI, aa, ej, a8, H int32
	var ek, a9, cJ, el, em, ba, cK, en, eo, bb, cL, ep, eq, cM, ab, er int32
	var bc, I, es, cN, et, eu, bd, ev, ac, ew, ad, be, bf, bg, ae, ex int32
	var cO, cP, ey, ez, eA, eB, eC, af, eD, eE, eF, eG, ag, bh, bi, cQ int32
	var eH, eI, eJ, eK, eL, eM, eN, cR, eO, eP, bj, eQ, cS, eR, eS, cT int32
	var eT, eU, eV, eW, eX, eY, eZ, ah, e0, e1, e2, cU, e3, bk, e4, e5 int32
	var e6, ai, aj, ak, al, e7, bl, e8, e9, cV, fa, fb, fc, am, bm, bn int32
	var J, K, fd, fe, cW, L, f, ff, N, fg, fh, fi, an, fj, cX, fk int32
	var fl, x, O, ao, fm, cY, ap, fn, fo, fp, bo, fq, fr, cZ, aq, bp int32
	var c0, fs, c1, c2, c3, c4, c5, c6, bq, br, ft, bs, fu, bt, ar, as int32
	var y, fv, at, fw, fx, fy, i, fz, fA, c7, fB, fC, P, z, au, av int32
	var fD, c8, aw, fE, fF, fG, bu, fH, fI, c9, bv, ax, da, fJ, j, e int32
	var bw, bx, ay, az, fK, aA, by, bz, fL, db, dc, bA, bB, bC, aB, dd int32
	var fM, de, fN, fO, Q, R, df, fP, bD, dg, fQ, dh, di, dj, fR, bE int32
	var dk, fS, dl, bF, aC, fT, dm, aD, fU, bG, S, fV, bH, dn, fW, fX int32
	var bI, do, fY, fZ, bJ, dp, f0, f1, dq, aE, f2, bK, T, f3, dr, f4 int32
	var f5, bL, f6, aF, f7, aG, bM, bN, f8, ds, f9, ga, gb, gc, gd, aH int32
	var ge, gf, gg, gh, aI, bO, bP, dt, gi, gj, gk, gl, gm, gn, gp, du int32
	var gq, gr, bQ, gs, dv, gt, gu, dw, gv, gw, gx, gy, gz, gA, gB, aJ int32
	var gC, gD, gE, dx, gF, bR, gG, gH, gI, bS, bT, bU, gJ, dy, gK, gL int32
	var gM, gN, gO, h, gP, n, o, p, q, r, s, t, gQ, gR, gS, gT int32
	var gU, gV, v, gW, gX, gY int32
	_ = gK
	w = 0
	dz = m.G1
	if dz == 2 {
		goto C
	}
	d = l0
	c = l1
	bV = w
	bW = w
	bX = w
	A = w
	bY = w
D:
	dL = m.G1
	if dL == 2 {
		goto E
	}
	k = w
F:
	dS = m.G1
	if dS == 0 {
		goto G
	}
	U = bV
	B = bW
	l = bX
	g = bY
H:
	dU = m.G1
	if dU == 0 {
		goto I
	}
	aK = U
	V = B
J:
	dW = m.G1
	if dW == 0 {
		goto K
	}
	ad = c
	be = aK
	bf = V
	bg = l
	ae = A
L:
	ex = m.G1
	cO = 0
	if base.B2i32(ex == cO)|base.B2i32(k == cO) != 0 {
		goto M
	}
	bk = ad
N:
	e4 = m.G1
	if e4 == 0 {
		goto O
	}
	ai = bk
	aj = be
	ak = bf
	al = bg
P:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(k == 1) != 0 {
		goto Q
	}
	cV = ai
R:
	fa = m.G1
	if fa == 0 {
		goto S
	}
	am = cV
	bm = aj
	bn = ak
	J = al
	K = ae
l:
	fd = m.G1
	if fd == 0 {
		goto T
	}
	L = bm
	f = bn
U:
	ff = m.G1
	if ff == 0 {
		goto V
	}
	N = am
W:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(k == 2) != 0 {
		goto X
	}
Y:
	fi = m.G1
	if fi == 0 {
		c5 = N
		c6 = L
		bq = J
		br = K
		goto Z
	}
	an = N
aa:
	fj = m.G1
	if fj == 0 {
		goto ab
	}
	x = L
	O = J
	ao = K
ac:
	fm = m.G1
	if fm == 0 {
		goto ad
	}
	ap = ao
ae:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(k == 3) != 0 {
		goto af
	}
	bo = O
ag:
	fq = m.G1
	if fq == 0 {
		goto ah
	}
	cZ = x
ai:
	aq = cZ
	bp = bo
	c0 = ap
aj:
	fs = m.G1
	if fs == 0 {
		goto ak
	}
	c3 = aq
	c4 = c0
al:
	c5 = an
	c6 = c3
	bq = bp
	br = c4
Z:
	ft = m.G1
	if ft == 0 {
		goto am
	}
	ar = c5
	as = c6
	y = f
an:
	fv = m.G1
	if fv == 0 {
		goto ao
	}
	at = ar
ap:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(k == 4) != 0 {
		goto aq
	}
ar:
	fy = m.G1
	if fy == 0 {
		h = y
		goto a
	}
	i = at
as:
	fz = m.G1
	if fz == 0 {
		goto at
	}
	P = d
	z = as
	au = bq
	av = br
au:
	fD = m.G1
	if fD == 0 {
		goto av
	}
	aw = av
aw:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(k == 5) != 0 {
		goto ax
	}
	bu = P
ay:
	fH = m.G1
	if fH == 0 {
		goto az
	}
	c9 = z
aA:
	bv = bu
	ax = c9
	da = aw
aB:
	fJ = m.G1
	if fJ == 0 {
		goto aC
	}
	j = bv
	e = i
	bw = ax
	bx = y
	ay = au
	az = da
m:
	fK = m.G1
	if fK == 0 {
		goto aD
	}
	aG = e
	bM = bw
	bN = bx
aE:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(k == 6) != 0 {
		goto aF
	}
	bR = aG
aG:
	gG = m.G1
	if gG == 0 {
		goto aH
	}
	bS = bR
	bT = bM
	bU = bN
aI:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(k == 7) != 0 {
		goto aJ
	}
aK:
	gM = m.G1
	if gM == 0 {
		goto aL
	}
aM:
	h = bU
a:
	gP = m.G1
	if gP == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 28
	dD = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(u)))
	dF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+24))
	dK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = dE
	c = dK
	bV = dF
	bW = dG
	bX = dH
	A = dI
	bY = dJ
	goto D
b:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = t
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = g
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 28
	m.StepsLeft = b
	return 0
E:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	k = dR
	goto F
G:
	dT = m.G0
	bZ = dT + -64
	m.G0 = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	U = base.B2i32(uint32(b1) < 2)
	B = b0
	l = b1
	g = bZ
	goto H
I:
	if U != 0 {
		j = d
		e = c
		bw = U
		bx = B
		ay = l
		az = A
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dV = base.B2i32(b2 == 0)
	if b2 == 0 {
		j = d
		e = c
		bw = dV
		bx = B
		ay = l
		az = A
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	aK = base.B2i32(uint32(b3) < 2)
	V = b3
	goto J
K:
	if aK != 0 {
		C = A
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dX = base.B2i32(aL <= 0)
	if aL <= 0 {
		C = dX
		goto n
	}
	dY = *(*int32)(unsafe.Add(a, uint32(V)))
	b4 = aL
	aM = dY
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	b6 = base.B2i32(b5 == c)
	if b5 == c {
		cG = l
		cH = b6
		goto o
	}
	b7 = b4 - 1
	if b7 != 0 {
		b4 = b7
		aM = aM + 4
		goto aO
	}
	C = b6
n:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b9 = 0
	ca = base.B2i32(b8 <= b9)
	if ca == b9 {
		goto aP
	}
	aO = ca
	aP = l
aQ:
	cg = *(*int32)(unsafe.Add(a, uint32(d+128)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cg+4)))
	if 2 <= uint32(aQ) {
		goto aR
	}
	cn = aQ
aS:
	co = 0
	if cn != 1 {
		aY = co
		goto c
	}
	if uint32(c) < 3904 {
		goto p
	}
	if c&14 != 0 {
		goto p
	}
	if 4294967285 < uint32(int32(uint32(c)>>4)-253) {
		aY = co
		goto c
	}
p:
	aU = 0
	cp = *(*int32)(unsafe.Add(a, uint32(d+236)))
	if cp == aU {
		aX = aU
		goto q
	}
	cq = cp
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 4
	X = *(*int32)(unsafe.Add(a, uint32(cq+aV)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(X+84))))
	cr = d6 & 31
	if base.B2i32(uint32(aV) <= uint32(cr-aV))&base.B2i32(cr != 2) != 0 {
		aX = aU
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if cs == 0 {
		goto r
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(X+24)))
	ct = cs
	aW = d7
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if c != d8 {
		goto aV
	}
	aX = 1
q:
	Y = aX
s:
	if Y != 0 {
		am = c
		bm = Y
		bn = aO
		J = aP
		K = C
		goto l
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	ea = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)))
	cw = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if cw == aZ {
		E = cv
		F = aZ
		goto d
	}
	a1 = cv
	a2 = ea
	a3 = cw
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if 2 <= uint32(Z) {
		goto aX
	}
	if Z != 1 {
		E = a1
		F = a3
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(d)+236))
	m.StepsLeft = b - 1
	ed = Fn5431(m, c, ec)
	a = m.M
	b = m.StepsLeft
	G = ed
e:
	if G != 0 {
		am = c
		bm = G
		bn = aO
		J = aP
		K = C
		goto l
	}
	h = 1
	goto a
o:
	a7 = 1
	if c == 3889 {
		h = a7
		goto a
	}
	ei = base.B2i32(uint32(c) < 175)
	if uint32(c) < 175 {
		ac = ei
		goto f
	}
	cI = c & 14
	if cI != 0 {
		ac = cI
		goto f
	}
	aa = 0
	ej = m.G0
	a8 = ej - 16
	if 174 < uint32(c) {
		goto aY
	}
	H = c
aZ:
	if H == 0 {
		bc = aa
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(ek) <= uint32(H) {
		bc = aa
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = a9
	cJ = a9 + 20
	el = int32(*(*uint8)(unsafe.Add(a, uint32(a9+16))))
	if el&1 == 0 {
		goto a0
	}
	ba = cJ
a1:
	cK = int32(uint32(H) >> 9)
	en = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(en) <= uint32(cK) {
		ab = aa
		goto u
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(eo+cK<<2)))
	if bb == 0 {
		ab = aa
		goto u
	}
	cL = bb + 20
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bb+16))))
	if ep&1 != 0 {
		goto a2
	}
	eq = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = eq
a3:
	ab = cM + H&511<<3 + 8
u:
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a8 + 12
	if ab == 0 {
		goto a4
	}
	er = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	bc = er
t:
	I = bc
a5:
	es = base.B2i32(I == 0)
	if I == 0 {
		ac = es
		goto f
	}
	cN = I + 16
	et = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if et&32 != 0 {
		goto a6
	}
	bd = cN
a7:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if ev == 95 {
		h = a7
		goto a
	}
	ac = bd
f:
	ew = *(*int32)(unsafe.Add(a, uint32(d)+156))
	ad = ew
	be = ac
	bf = a7
	bg = cG
	ae = cH
	goto L
aP:
	dZ = *(*int32)(unsafe.Add(a, uint32(l)))
	cb = b8
	aN = dZ
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aN)))
	cd = base.B2i32(cc == c)
	if cc == c {
		cG = cd
		cH = C
		goto o
	}
	ce = aN + 4
	cf = cb - 1
	if cf != 0 {
		cb = cf
		aN = ce
		goto a8
	}
	aO = ce
	aP = cd
	goto aQ
c:
	Y = aY
	goto s
a9:
	aY = 1
	goto c
aR:
	d0 = *(*int32)(unsafe.Add(a, uint32(cg)))
	W = aQ
	D = d0
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(D) < 2 {
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if ch <= 0 {
		goto v
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	aR = d1
	ci = ch
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if c == d2 {
		goto bc
	}
	cj = ci - 1
	if cj != 0 {
		aR = aR + 4
		ci = cj
		goto bb
	}
v:
	ck = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if 0 < ck {
		goto bd
	}
be:
	aT = *(*int32)(unsafe.Add(a, uint32(W+12)))
	d5 = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if 1 < uint32(aT) {
		W = aT
		D = d5
		goto ba
	}
	cn = aT
	goto aS
bc:
	Y = 1
	goto s
bd:
	d3 = *(*int32)(unsafe.Add(a, uint32(W)))
	aS = 0
	cl = ck
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aS+d3)))
	if d4 == c {
		goto a9
	}
	cm = cl - 1
	if cm != 0 {
		aS = aS + 4
		cl = cm
		goto bf
	}
	goto be
r:
	d9 = *(*int32)(unsafe.Add(a, uint32(X+104)))
	cq = d9
	goto aT
aV:
	cu = ct - 1
	if cu != 0 {
		ct = cu
		aW = aW + 4
		goto aU
	}
	goto r
d:
	if uint32(E) < 2 {
		goto w
	}
	cz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cz <= 0 {
		goto w
	}
	ee = *(*int32)(unsafe.Add(a, uint32(E)))
	a4 = ee
	cA = cz
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(a4)))
	if c == ef {
		goto bh
	}
	cB = cA - 1
	if cB != 0 {
		a4 = a4 + 4
		cA = cB
		goto bg
	}
w:
	cC = 0
	if uint32(F) < 2 {
		a6 = cC
		goto g
	}
	cD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cD <= 0 {
		a6 = cC
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(F)))
	a5 = 0
	cE = cD
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a5+eg)))
	if eh == c {
		goto bj
	}
	cF = cE - 1
	if cF != 0 {
		a5 = a5 + 4
		cE = cF
		goto bi
	}
	G = 0
	goto e
aX:
	cx = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if a2 != 0 {
		goto bk
	}
	cy = 0
bl:
	if Z != 0 {
		a1 = cx
		a2 = cy
		a3 = Z
		goto aW
	}
	E = cx
	F = aZ
	goto d
bk:
	eb = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	cy = eb
	goto bl
bh:
	G = 1
	goto e
g:
	G = a6
	goto e
bj:
	a6 = 1
	goto g
aY:
	H = int32(uint32(c) >> 4)
	goto aZ
a0:
	em = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ba = em
	goto a1
a2:
	cM = cL
	goto a3
a4:
	I = 0
	goto a5
a6:
	eu = *(*int32)(unsafe.Add(a, uint32(cN)))
	bd = eu
	goto a7
M:
	cP = 0
	ey = m.G1
	if ey == 2 {
		goto bm
	}
	ag = 16877774
	bh = 24
	bi = ad
	cQ = cP
bn:
	eH = m.G1
	if eH == 2 {
		goto bo
	}
	cR = cP
bp:
	eO = m.G1
	if eO == 0 {
		goto bq
	}
	bj = cQ
br:
	eQ = m.G1
	cS = 0
	if base.B2i32(eQ == cS)|base.B2i32(cR == cS) != 0 {
		goto bs
	}
	cT = ag
bt:
	eT = m.G1
	if eT == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	e3 = m.G1
	if e3 == 1 {
		n = d
		o = ad
		p = be
		q = bf
		r = bg
		s = ae
		t = 0
		goto b
	}
	bk = cU
	goto N
bm:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 16
	eC = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(af)))
	eE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(af)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = eD
	bh = eE
	bi = eF
	cQ = eG
	goto bn
bv:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bj
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 16
	cU = 0
	goto x
bo:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	cR = eN
	goto bp
bq:
	eP = *(*int32)(unsafe.Add(a, _consts[7]))
	bj = eP
	goto br
bs:
	m.StepsLeft = b - 1
	eR = Fn7527(m, bj, ag, bh, bi)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		goto bv
	}
	cT = eR
	goto bt
bu:
	cU = cT
	goto x
O:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+256))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bk
	e6 = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = e6
	aj = e5
	ak = 1
	al = g + 16
	goto P
Q:
	bl = 1
	m.StepsLeft = b - 1
	e8 = Fn8625(m, aj, ai, bl, al)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == bl {
		n = d
		o = ai
		p = aj
		q = ak
		r = al
		s = ae
		t = bl
		goto b
	}
	cV = e8
	goto R
S:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	fc = fb | 4096
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(fc)
	h = ak
	goto a
T:
	fe = *(*int32)(unsafe.Add(a, uint32(d)+128))
	cW = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	L = base.B2i32(1 < uint32(cW))
	f = cW
	goto U
V:
	if L != 0 {
		an = am
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = f
	N = g + 48
	goto W
X:
	m.StepsLeft = b - 1
	Fn6343(m, d, 16964450, N)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		n = d
		o = N
		p = L
		q = f
		r = J
		s = K
		t = 2
		goto b
	}
	goto Y
ab:
	cX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	x = cX
	O = fl
	ao = base.B2i32(cX != fk)
	goto ac
ad:
	if ao != 0 {
		aq = x
		bp = O
		c0 = ao
		goto aj
	}
	cY = x << 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cY
	ap = cY
	goto ae
af:
	m.StepsLeft = b - 1
	fo = Fn4613(m, O, ap, 4, x)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		n = d
		o = an
		p = x
		q = f
		r = O
		s = ap
		t = 3
		goto b
	}
	bo = fo
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	fr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cZ = fr
	goto ai
ak:
	c1 = aq + 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c1
	c2 = bp + aq<<2
	*(*int32)(unsafe.Add(a, uint32(c2))) = an
	c3 = c2
	c4 = c1
	goto al
am:
	bs = 0
	fu = *(*int32)(unsafe.Add(a, uint32(d)+128))
	bt = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	if bt == bs {
		h = bs
		goto a
	}
	ar = bt
	as = base.B2i32(1 < uint32(bt))
	y = bs
	goto an
ao:
	if as != 0 {
		i = ar
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ar
	at = g + 32
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn6343(m, d, 16964450, at)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		n = d
		o = at
		p = as
		q = y
		r = bq
		s = br
		t = 4
		goto b
	}
	goto ar
at:
	fA = *(*int32)(unsafe.Add(a, uint32(d)+144))
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(i)))
	P = fC
	z = c7
	au = fA | -2147483648
	av = base.B2i32(c7 != fB)
	goto au
av:
	if av != 0 {
		bv = P
		ax = z
		da = av
		goto aB
	}
	c8 = z << 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c8
	aw = c8
	goto aw
ax:
	m.StepsLeft = b - 1
	fF = Fn4613(m, P, aw, 4, z)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		n = P
		o = i
		p = z
		q = y
		r = au
		s = aw
		t = 5
		goto b
	}
	bu = fF
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	fI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c9 = fI
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(ax<<2+bv))) = au
	h = y
	goto a
aD:
	aA = 1
	by = 0
	bz = *(*int32)(unsafe.Add(a, uint32(j)+128))
	fL = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	db = *(*int32)(unsafe.Add(a, uint32(bz)))
	dc = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if dc == by {
		Q = db
		R = by
		goto h
	}
	bA = db
	bB = fL
	bC = dc
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if 2 <= uint32(aB) {
		goto bx
	}
	if aB != 1 {
		Q = bA
		R = bC
		goto h
	}
	fN = *(*int32)(unsafe.Add(a, uint32(j)+236))
	m.StepsLeft = b - 1
	fO = Fn5431(m, e, fN)
	a = m.M
	b = m.StepsLeft
	aC = fO
i:
	if e == 3889 {
		h = aA
		goto a
	}
	if aC == 0 {
		h = aA
		goto a
	}
	fT = base.B2i32(uint32(e) < 175)
	if uint32(e) < 175 {
		aF = fT
		goto j
	}
	dm = e & 14
	if dm != 0 {
		aF = dm
		goto j
	}
	aD = 0
	fU = m.G0
	bG = fU - 16
	if 174 < uint32(e) {
		goto by
	}
	S = e
bz:
	if S == 0 {
		bK = aD
		goto y
	}
	fV = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(fV) <= uint32(S) {
		bK = aD
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = bH
	dn = bH + 20
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(bH+16))))
	if fW&1 == 0 {
		goto bA
	}
	bI = dn
bB:
	do = int32(uint32(S) >> 9)
	fY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(fY) <= uint32(do) {
		aE = aD
		goto z
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(fZ+do<<2)))
	if bJ == 0 {
		aE = aD
		goto z
	}
	dp = bJ + 20
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+16))))
	if f0&1 != 0 {
		goto bC
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = f1
bD:
	aE = dq + S&511<<3 + 8
z:
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = bG + 12
	if aE == 0 {
		goto bE
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	bK = f2
y:
	T = bK
bF:
	f3 = base.B2i32(T == 0)
	if T == 0 {
		aF = f3
		goto j
	}
	dr = T + 16
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if f4&32 != 0 {
		goto bG
	}
	bL = dr
bH:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if f6 == 95 {
		h = aA
		goto a
	}
	aF = bL
j:
	f7 = *(*int32)(unsafe.Add(a, uint32(j)+156))
	aG = f7
	bM = aF
	bN = aA
	goto aE
h:
	if uint32(Q) < 2 {
		goto A
	}
	df = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if df <= 0 {
		goto A
	}
	fP = *(*int32)(unsafe.Add(a, uint32(Q)))
	bD = fP
	dg = df
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if e == fQ {
		goto bJ
	}
	dh = dg - 1
	if dh != 0 {
		bD = bD + 4
		dg = dh
		goto bI
	}
A:
	di = 0
	if uint32(R) < 2 {
		bF = di
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if dj <= 0 {
		bF = di
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(R)))
	bE = 0
	dk = dj
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bE+fR)))
	if fS == e {
		goto bL
	}
	dl = dk - 1
	if dl != 0 {
		bE = bE + 4
		dk = dl
		goto bK
	}
	aC = 0
	goto i
bx:
	dd = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if bB != 0 {
		goto bM
	}
	de = 0
bN:
	if aB != 0 {
		bA = dd
		bB = de
		bC = aB
		goto bw
	}
	Q = dd
	R = by
	goto h
bM:
	fM = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	de = fM
	goto bN
bJ:
	aC = 1
	goto i
k:
	aC = bF
	goto i
bL:
	bF = 1
	goto k
by:
	S = int32(uint32(e) >> 4)
	goto bz
bA:
	fX = *(*int32)(unsafe.Add(a, uint32(dn)))
	bI = fX
	goto bB
bC:
	dq = dp
	goto bD
bE:
	T = 0
	goto bF
bG:
	f5 = *(*int32)(unsafe.Add(a, uint32(dr)))
	bL = f5
	goto bH
aF:
	ds = 0
	f9 = m.G1
	if f9 == 2 {
		goto bO
	}
	aI = 16877774
	bO = 24
	bP = aG
	dt = ds
bP:
	gi = m.G1
	if gi == 2 {
		goto bQ
	}
	du = ds
bR:
	gq = m.G1
	if gq == 0 {
		goto bS
	}
	bQ = dt
bT:
	gs = m.G1
	dv = 0
	if base.B2i32(gs == dv)|base.B2i32(du == dv) != 0 {
		goto bU
	}
	dw = aI
bV:
	gv = m.G1
	if gv == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	gF = m.G1
	if gF == 1 {
		n = j
		o = aG
		p = bM
		q = bN
		r = ay
		s = az
		t = 6
		goto b
	}
	bR = dx
	goto aG
bO:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 16
	gd = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(aH)))
	gf = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = ge
	bO = gf
	bP = gg
	dt = gh
	goto bP
bX:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = 0
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bQ
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 16
	dx = 0
	goto B
bQ:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	du = gp
	goto bR
bS:
	gr = *(*int32)(unsafe.Add(a, _consts[7]))
	bQ = gr
	goto bT
bU:
	m.StepsLeft = b - 1
	gt = Fn7527(m, bQ, aI, bO, bP)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		goto bX
	}
	dw = gt
	goto bV
bW:
	dx = dw
	goto B
aH:
	gH = *(*int32)(unsafe.Add(a, uint32(j)+256))
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	gI = *(*int32)(unsafe.Add(a, _consts[8]))
	bS = gI
	bT = gH
	bU = 1
	goto aI
aJ:
	dy = 1
	m.StepsLeft = b - 1
	gK = Fn8625(m, bT, bS, dy, g)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == dy {
		n = j
		o = bS
		p = bT
		q = bU
		r = ay
		s = az
		t = 7
		goto b
	}
	goto aK
aL:
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(j)+240)))
	gO = gN | 4096
	*(*uint16)(unsafe.Add(a, uint32(j)+240)) = uint16(gO)
	goto aM
aN:
	m.G0 = g - -64
	m.StepsLeft = b
	return h
}
func Fn1081(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, da, db, dc, dd, de, E, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var h, bX, aB, aC, aD, bY, aE, aF, aG, do, dp, dq, dr, ds, dt, du int32
	var o, dv, dw, bZ, aH, C, dx, bp, b0, bq, N, b1, T, O, l, I int32
	var dy, aI, U, aJ, dz, b2, br, dA, b3, dB, dC, aK, dD, dE, dF, dG int32
	var dH, aL, dI, dJ, dK, dL, J, V, al, b4, dM, dN, dO, dP, dQ, dR int32
	var dS, bs, dT, W, dU, dV, b5, b6, b7, aM, aN, dW, bt, b8, dX, b9 int32
	var dY, dZ, d0, ca, d1, cb, aO, aP, d2, d3, bu, d4, cc, d5, d6, cd int32
	var ce, cf, cg, d7, d8, d9, ea, eb, ec, aQ, ed, ee, ef, ch, ci, eg int32
	var am, eh, cj, aR, k, p, ei, ck, ej, ek, aS, aT, el, cl, r, F int32
	var n, g, em, en, cm, cn, bv, co, cp, aU, aV, aW, eo, ep, eq, bw int32
	var er, P, Q, X, Y, es, an, et, cq, bx, cr, cs, aX, aY, ao, aZ int32
	var eu, by, ct, cu, a0, a1, a2, ev, ew, ex, bz, ey, G, R, K, S int32
	var ez, eA, cv, cw, a3, ap, eB, a4, bA, a5, a6, a7, eC, eD, eE, bB int32
	var eF, aq, ar, as, a8, eG, bC, eH, eI, eJ, cx, i, j, c, e, d int32
	var f, eK, bD, bE, at, au, eL, cy, eM, eN, eO, a9, eP, eQ, eR, eS int32
	var eT, ba, eU, eV, eW, eX, L, Z, av, cz, eY, eZ, e0, e1, e2, e3 int32
	var e4, bF, e5, aa, e6, e7, cA, cB, cC, bb, bc, e8, bG, cD, e9, cE int32
	var fa, fb, fc, cF, fd, cG, bd, be, fe, ff, bH, fg, cH, fh, fi, cI int32
	var cJ, cK, cL, fj, fk, fl, fm, fn, fo, bf, fp, fq, fr, cM, fs, q int32
	var ft, cN, cO, cP, fu, cQ, cR, fv, fw, bg, fx, aw, fy, fz, fA, bh int32
	var bi, fB, fC, fD, cS, fE, fF, bj, fG, cT, fH, fI, fJ, fK, fL, bI int32
	var fM, fN, fO, B, ax, ay, fP, fQ, fR, fS, fT, fU, fV, ab, fW, bJ int32
	var fX, fY, cU, cV, cW, bK, fZ, cX, f0, f1, f2, cY, f3, ac, f4, f5 int32
	var bk, f6, f7, cZ, c0, f8, ad, f9, ga, gb, c1, gc, gd, bl, ge, gf int32
	var gg, bm, gh, gi, bL, gj, gk, gl, az, aA, gm, gn, gp, gq, gr, gs int32
	var bM, gt, gu, gv, gw, bn, bN, bO, gx, ae, af, ag, ah, ai, aj, ak int32
	var gy, gz, gA, bP, bQ, bR, bS, bT, bU, bV, gB, gC, bo, gD, gE, gF int32
	var c2, c3, c4, c5, c6, c7, c8, c9, gG, gH, bW, gI, gJ, gK, s, t int32
	var u, v, w, x, y, z, A, gL, gM, gN, gO, gP, gQ, H, gR, gS int32
	var gT int32
	var gU int64
	D = 0
	da = m.G1
	if da == 2 {
		goto r
	}
	h = l0
	bX = D
	aB = D
	aC = D
	aD = D
	bY = D
	aE = D
	aF = D
	aG = D
s:
	do = m.G1
	if do == 2 {
		goto t
	}
	o = D
u:
	dv = m.G1
	if dv == 0 {
		goto v
	}
	aH = bX
	C = bY
w:
	dx = m.G1
	if dx == 0 {
		goto x
	}
	b0 = aH
y:
	bq = b0
	N = aB
	b1 = aC
	T = aD
	O = aE
	l = aF
	I = aG
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = m.G1
	if dy == 0 {
		goto A
	}
	U = bq
	aJ = b1
B:
	dz = m.G1
	if U != 0 {
		goto C
	}
	b2 = 1
D:
	br = 0
	dA = m.G1
	if base.B2i32(dA == br)|base.B2i32(o == br) != 0 {
		goto E
	}
	b3 = br
F:
	if b3 != 0 {
		goto G
	}
H:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(o == 1) != 0 {
		goto I
	}
	am = aJ
J:
	eh = m.G1
	if eh == 0 {
		goto K
	}
	aR = U
	k = am
	p = T
L:
	ei = m.G1
	if ei == 0 {
		goto M
	}
	r = aR
	F = N
	n = O
	g = I
N:
	em = m.G1
	if em == 0 {
		goto O
	}
	aU = r
	aV = F
	aW = l
P:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(o == 2) != 0 {
		goto Q
	}
	bw = p
R:
	er = m.G1
	if er == 0 {
		i = aU
		j = aV
		c = bw
		e = n
		d = aW
		f = g
		goto a
	}
	P = aU
	Q = aV
	X = bw
	Y = aW
S:
	es = m.G1
	if es == 0 {
		goto T
	}
	aX = P
	aY = Q
	ao = X
	aZ = Y
U:
	eu = m.G1
	if eu == 0 {
		goto V
	}
	a0 = aX
	a1 = aY
	a2 = aZ
W:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(o == 3) != 0 {
		goto X
	}
	bz = ao
Y:
	ey = m.G1
	if ey == 0 {
		i = a0
		j = a1
		c = bz
		e = n
		d = a2
		f = g
		goto a
	}
	G = a0
	R = a1
	K = bz
	S = a2
Z:
	ez = m.G1
	if ez == 0 {
		goto aa
	}
	a3 = R
	ap = n
ab:
	eB = m.G1
	if eB == 0 {
		goto ac
	}
	a5 = G
	a6 = a3
	a7 = S
ad:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(o == 4) != 0 {
		goto ae
	}
	bB = K
af:
	eF = m.G1
	if eF == 0 {
		i = a5
		j = a6
		c = bB
		e = ap
		d = a7
		f = g
		goto a
	}
	aq = a5
	ar = a6
	as = bB
	a8 = a7
e:
	eG = m.G1
	if eG != 0 {
		goto ag
	}
	bC = 2
ah:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(o == 5) != 0 {
		goto ai
	}
	cx = as
aj:
	i = aq
	j = ar
	c = cx
	e = ap
	d = bC
	f = g
a:
	eK = m.G1
	if eK == 0 {
		goto ak
	}
	at = i
	au = j
al:
	eL = m.G1
	if at != 0 {
		goto am
	}
	cy = 1
an:
	if cy != 0 {
		goto ao
	}
ap:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(o == 7) != 0 {
		goto aq
	}
	q = at
ar:
	ft = m.G1
	if ft == 0 {
		goto as
	}
	cP = au
at:
	fu = m.G1
	if fu == 0 {
		goto au
	}
	bh = cP
	bi = e
av:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(o == 8) != 0 {
		goto aw
	}
	cS = k
ax:
	fE = m.G1
	if fE == 0 {
		goto ay
	}
	bj = cS
az:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(o == 9) != 0 {
		goto aA
	}
aB:
	bn = bh
	bN = bj
	bO = bi
j:
	gx = m.G1
	if gx == 0 {
		goto aC
	}
	ae = q
	af = bn
	ag = bN
	ah = c
	ai = bO
	aj = d
	ak = f
d:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(o == 10) != 0 {
		goto aD
	}
aE:
	gA = m.G1
	if gA == 0 {
		goto aF
	}
	bP = ae
	bQ = af
	bR = ag
	bS = ah
	bT = ai
	bU = aj
	bV = ak
aG:
	gB = m.G1
	if gB == 0 {
		goto aH
	}
	bo = h
aI:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(o == 11) != 0 {
		goto aJ
	}
aK:
	gF = m.G1
	if gF == 0 {
		goto aL
	}
	c2 = bo
	c3 = bP
	c4 = bQ
	c5 = bR
	c6 = bS
	c7 = bT
	c8 = bU
	c9 = bV
aM:
	gG = m.G1
	if gG == 0 {
		goto aN
	}
	bW = c2
aO:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(o == 12) != 0 {
		goto aP
	}
aQ:
	gK = m.G1
	if gK == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 36
	de = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+8))
	di = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(E)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(E)+32))
	dn = *(*int32)(unsafe.Add(a, uint32(E)+28))
	h = df
	bX = dg
	aB = dh
	aC = di
	aD = dn
	bY = dj
	aE = dk
	aF = dl
	aG = dm
	goto s
b:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = A
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = s
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = z
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 36
	m.StepsLeft = b
	return 0
t:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	o = du
	goto u
v:
	dw = m.G0
	bZ = dw - 32
	m.G0 = bZ
	aH = base.B2i32(h == 0)
	C = bZ
	goto w
x:
	if aH != 0 {
		ae = aH
		af = aB
		ag = aC
		ah = aD
		ai = aE
		aj = aF
		ak = aG
		goto d
	}
	bp = h & 3
	if bp != 0 {
		ae = bp
		af = aB
		ag = aC
		ah = aD
		ai = aE
		aj = aF
		ak = aG
		goto d
	}
	b0 = bp
	goto y
A:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if aI&2048 != 0 {
		ae = bq
		af = N
		ag = aI
		ah = T
		ai = O
		aj = l
		ak = I
		goto d
	}
	U = base.B2i32(aI&16415 != 16389)
	aJ = aI
	goto B
C:
	b2 = dz
	goto D
E:
	b3 = b2
	goto F
G:
	m.StepsLeft = b - 1
	Fn7564(m, h)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		s = h
		t = U
		u = N
		v = aJ
		w = T
		x = O
		y = l
		z = I
		A = 0
		goto b
	}
	goto H
I:
	aK = 0
	dD = m.G1
	if dD == 2 {
		goto aS
	}
	J = h
	V = 17317276
	al = aK
	b4 = aK
aT:
	dM = m.G1
	if dM == 2 {
		goto aU
	}
	bs = aK
aV:
	dT = m.G1
	if dT != 0 {
		goto aW
	}
	W = base.B2i32(J == 0)
aX:
	dU = m.G1
	if dU == 0 {
		goto aY
	}
	b7 = aK
	aM = al
	aN = W
aZ:
	dW = m.G1
	if dW == 0 {
		goto a0
	}
a1:
	dX = m.G1
	b9 = 0
	if base.B2i32(dX == b9)|base.B2i32(bs == b9) != 0 {
		goto a2
	}
a3:
	dZ = m.G1
	if dZ == 0 {
		goto a4
	}
a5:
	d0 = m.G1
	if d0 == 0 {
		goto a6
	}
	aO = aM
	aP = aN
f:
	d2 = m.G1
	if d2 == 0 {
		goto a7
	}
	bu = V
a8:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(bs == 1) != 0 {
		goto a9
	}
ba:
	d6 = m.G1
	if d6 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ci = 1
	eg = m.G1
	if eg == ci {
		s = h
		t = U
		u = N
		v = aJ
		w = T
		x = O
		y = l
		z = I
		A = ci
		goto b
	}
	am = ch
	goto J
aS:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(aL)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	J = dI
	V = dJ
	al = dL
	b4 = dK
	goto aT
l:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = cg
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = J
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = ce
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	ch = 0
	goto k
aU:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bs = dS
	goto aV
aW:
	W = b4
	goto aX
aY:
	if W != 0 {
		aO = al
		aP = W
		goto f
	}
	if J&3 != 0 {
		aO = al
		aP = W
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(J)))
	if dV&31 != 12 {
		aO = al
		aP = W
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(J+16)))
	b6 = b5 & -2
	b7 = b6
	aM = b5
	aN = b6
	goto aZ
a0:
	bt = b7
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == bt {
		goto a5
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(bt+52)))
	if b8 != 0 {
		bt = b8
		goto bc
	}
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn4019(m, aN, V)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		cd = V
		ce = aM
		cf = aN
		cg = 0
		goto l
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	ca = J + 20
	if aM&1 != 0 {
		goto bd
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = d1
be:
	ch = cb
	goto k
bd:
	cb = ca
	goto be
a7:
	d3 = *(*int32)(unsafe.Add(a, uint32(V)))
	bu = d3
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn4020(m, J, bu)
	a = m.M
	b = m.StepsLeft
	cc = 1
	d5 = m.G1
	if d5 == cc {
		cd = bu
		ce = aO
		cf = aP
		cg = cc
		goto l
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if am == 0 {
		bP = U
		bQ = N
		bR = am
		bS = T
		bT = O
		bU = l
		bV = I
		goto aG
	}
	cj = *(*int32)(unsafe.Add(a, uint32(am)))
	aR = base.B2i32(cj == 2)
	k = cj
	p = 0
	goto L
M:
	if aR != 0 {
		i = aR
		j = N
		c = p
		e = O
		d = l
		f = I
		goto a
	}
	ck = k + 16
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ej&32 != 0 {
		goto bf
	}
	aS = ck
bg:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	el = base.B2i32(aT <= 0)
	if aT <= 0 {
		i = aS
		j = aT
		c = p
		e = el
		d = l
		f = I
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	r = aS
	F = aT
	n = cl
	g = cl - 239
	goto N
bf:
	ek = *(*int32)(unsafe.Add(a, uint32(ck)))
	aS = ek
	goto bg
O:
	switch g {
	case 0:
		P = r
		Q = F
		X = p
		Y = l
		goto S
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		i = r
		j = F
		c = p
		e = n
		d = l
		f = g
		goto a
	case 15:
		aX = r
		aY = F
		ao = p
		aZ = l
		goto U
	case 16:
		G = r
		R = F
		K = p
		S = l
		goto Z
	default:
	}
	if n != 0 {
		i = r
		j = F
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	en = base.B2i32(uint32(F) < 4)
	if uint32(F) < 4 {
		i = r
		j = en
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if cm != 0 {
		i = r
		j = cm
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	bv = base.B2i32(cn != 254)
	if cn != 254 {
		i = r
		j = bv
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	cp = base.B2i32(co != 255)
	if co != 255 {
		i = cp
		j = bv
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	aU = cp
	aV = bv
	aW = 4
	goto P
Q:
	m.StepsLeft = b - 1
	ep = Fn3569(m, 16935362)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		s = h
		t = aU
		u = aV
		v = k
		w = p
		x = n
		y = aW
		z = g
		A = 2
		goto b
	}
	bw = ep
	goto R
T:
	an = base.B2i32(Q == 1)
	if Q == 1 {
		i = P
		j = Q
		c = X
		e = an
		d = Y
		f = g
		goto a
	}
	et = base.B2i32(uint32(Q) < 3)
	if uint32(Q) < 3 {
		i = P
		j = et
		c = X
		e = an
		d = Y
		f = g
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	bx = base.B2i32(cq != 187)
	if cq != 187 {
		i = P
		j = bx
		c = X
		e = an
		d = Y
		f = g
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	cs = base.B2i32(cr != 191)
	if cr != 191 {
		i = cs
		j = bx
		c = X
		e = an
		d = Y
		f = g
		goto a
	}
	i = cs
	j = bx
	c = 1
	e = an
	d = 3
	f = g
	goto a
V:
	by = base.B2i32(aY == 1)
	if aY == 1 {
		i = aX
		j = by
		c = ao
		e = n
		d = aZ
		f = g
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	cu = base.B2i32(ct != 255)
	if ct != 255 {
		i = cu
		j = by
		c = ao
		e = n
		d = aZ
		f = g
		goto a
	}
	a0 = cu
	a1 = by
	a2 = 2
	goto W
X:
	m.StepsLeft = b - 1
	ew = Fn3569(m, 16935345)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		s = h
		t = a0
		u = a1
		v = k
		w = ao
		x = n
		y = a2
		z = g
		A = 3
		goto b
	}
	bz = ew
	goto Y
aa:
	eA = base.B2i32(R == 1)
	if R == 1 {
		i = G
		j = R
		c = K
		e = eA
		d = S
		f = g
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	cw = base.B2i32(cv != 254)
	if cv != 254 {
		i = G
		j = R
		c = K
		e = cw
		d = S
		f = g
		goto a
	}
	a3 = base.B2i32(uint32(R) < 4)
	ap = cw
	goto ab
ac:
	if a3 != 0 {
		aq = G
		ar = a3
		as = K
		a8 = S
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if a4 != 0 {
		aq = G
		ar = a4
		as = K
		a8 = S
		goto e
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	if bA != 0 {
		aq = bA
		ar = a4
		as = K
		a8 = S
		goto e
	}
	a5 = bA
	a6 = a4
	a7 = 4
	goto ad
ae:
	m.StepsLeft = b - 1
	eD = Fn3569(m, 16930866)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		s = h
		t = a5
		u = a6
		v = k
		w = K
		x = ap
		y = a7
		z = g
		A = 4
		goto b
	}
	bB = eD
	goto af
ag:
	bC = a8
	goto ah
ai:
	m.StepsLeft = b - 1
	eI = Fn3569(m, 16930849)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		s = h
		t = aq
		u = ar
		v = k
		w = as
		x = ap
		y = bC
		z = g
		A = 5
		goto b
	}
	cx = eI
	goto aj
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	bE = bD & 2048
	if bE != 0 {
		ae = bD
		af = bE
		ag = k
		ah = c
		ai = e
		aj = d
		ak = f
		goto d
	}
	at = base.B2i32(bD&16415 != 16389)
	au = bE
	goto al
am:
	cy = eL
	goto an
ao:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(o == 6) != 0 {
		goto bh
	}
bi:
	goto ap
bh:
	m.StepsLeft = b - 1
	Fn7564(m, h)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		s = h
		t = at
		u = au
		v = k
		w = c
		x = e
		y = d
		z = f
		A = 6
		goto b
	}
	goto bi
aq:
	a9 = 0
	eP = m.G1
	if eP == 2 {
		goto bj
	}
	L = h
	Z = 17317276
	av = a9
	cz = a9
bk:
	eY = m.G1
	if eY == 2 {
		goto bl
	}
	bF = a9
bm:
	e5 = m.G1
	if e5 != 0 {
		goto bn
	}
	aa = base.B2i32(L == 0)
bo:
	e6 = m.G1
	if e6 == 0 {
		goto bp
	}
	cC = a9
	bb = av
	bc = aa
bq:
	e8 = m.G1
	if e8 == 0 {
		goto br
	}
bs:
	e9 = m.G1
	cE = 0
	if base.B2i32(e9 == cE)|base.B2i32(bF == cE) != 0 {
		goto bt
	}
bu:
	fb = m.G1
	if fb == 0 {
		goto bv
	}
bw:
	fc = m.G1
	if fc == 0 {
		goto bx
	}
	bd = bb
	be = bc
g:
	fe = m.G1
	if fe == 0 {
		goto by
	}
	bH = Z
bz:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(bF == 1) != 0 {
		goto bA
	}
bB:
	fi = m.G1
	if fi == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fs = m.G1
	if fs == 1 {
		s = h
		t = at
		u = au
		v = k
		w = c
		x = e
		y = d
		z = f
		A = 7
		goto b
	}
	q = cM
	goto ar
bj:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 16
	eT = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(ba)))
	eV = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	L = eU
	Z = eV
	av = eX
	cz = eW
	goto bk
n:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = cL
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = L
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = cJ
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 16
	cM = 0
	goto m
bl:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bF = e4
	goto bm
bn:
	aa = cz
	goto bo
bp:
	if aa != 0 {
		bd = av
		be = aa
		goto g
	}
	if L&3 != 0 {
		bd = av
		be = aa
		goto g
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if e7&31 != 12 {
		bd = av
		be = aa
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(L+16)))
	cB = cA & -2
	cC = cB
	bb = cA
	bc = cB
	goto bq
br:
	bG = cC
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == bG {
		goto bw
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bG+52)))
	if cD != 0 {
		bG = cD
		goto bD
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn4019(m, bc, Z)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		cI = Z
		cJ = bb
		cK = bc
		cL = 0
		goto n
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	cF = L + 20
	if bb&1 != 0 {
		goto bE
	}
	fd = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = fd
bF:
	cM = cG
	goto m
bE:
	cG = cF
	goto bF
by:
	ff = *(*int32)(unsafe.Add(a, uint32(Z)))
	bH = ff
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn4020(m, L, bH)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fh = m.G1
	if fh == cH {
		cI = bH
		cJ = bd
		cK = be
		cL = cH
		goto n
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if q == 0 {
		c2 = h
		c3 = q
		c4 = au
		c5 = k
		c6 = c
		c7 = e
		c8 = d
		c9 = f
		goto aM
	}
	cN = *(*int32)(unsafe.Add(a, uint32(q)))
	cO = base.B2i32(k != cN)
	if k != cN {
		bq = q
		N = cO
		b1 = k
		T = c
		O = e
		l = d
		I = f
		goto z
	}
	cP = cO
	goto at
au:
	if c == 0 {
		goto bG
	}
	cQ = 0
	if c < cQ {
		bg = cQ
		goto o
	}
	cR = c & 16777215
	fv = *(*int32)(unsafe.Add(a, _consts[9]))
	if fv <= cR {
		bg = 0
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cR<<4)+uint32(_consts[10])))
	bg = fw
o:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if fx&2 == 0 {
		bn = bg
		bN = k
		bO = e
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aw
	if aw != 2 {
		goto bH
	}
bI:
	bh = bg
	bi = aw
	goto av
bG:
	bn = 0
	bN = k
	bO = e
	goto j
bH:
	fy = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(aw)))
	fA = int32(uint32(fz)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(C)+28)) = uint8(fA)
	goto bI
aw:
	m.StepsLeft = b - 1
	fC = Fn3597(m, k, c)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		s = h
		t = q
		u = bh
		v = k
		w = c
		x = bi
		y = d
		z = f
		A = 8
		goto b
	}
	cS = fC
	goto ax
ay:
	fF = *(*int32)(unsafe.Add(a, uint32(C)+28))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = fF
	gU = *(*int64)(unsafe.Add(a, uint32(C)+20))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = gU
	bj = C + 8
	goto az
aA:
	cT = 0
	fH = m.G1
	if fH == 2 {
		goto bJ
	}
	B = h
	ax = q
	ay = bj
bK:
	fP = m.G1
	if fP == 2 {
		goto bL
	}
	ab = cT
bM:
	fW = m.G1
	if fW != 0 {
		goto bN
	}
	bJ = base.B2i32(B == 0)
bO:
	fX = m.G1
	fY = m.G1
	if fY != 0 {
		goto bP
	}
	if bJ != 0 {
		ad = B
		goto h
	}
	if B&3 != 0 {
		ad = B
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(B)))
	if cU&2048 != 0 {
		ad = B
		goto h
	}
	cV = base.B2i32(cU&16415 != 16389)
bQ:
	if cV != 0 {
		goto bR
	}
	cW = 1
bS:
	bK = 0
	fZ = m.G1
	if base.B2i32(fZ == bK)|base.B2i32(ab == bK) != 0 {
		goto bT
	}
	cX = bK
bU:
	if cX != 0 {
		goto bV
	}
bW:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(ab == 1) != 0 {
		goto bX
	}
	ac = B
bY:
	f4 = m.G1
	if f4 == 0 {
		goto bZ
	}
	ad = ac
h:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(ab == 2) != 0 {
		goto b0
	}
b1:
	gb = m.G1
	if gb == 0 {
		goto b2
	}
	c1 = ad
b3:
	gc = m.G1
	if gc == 0 {
		goto b4
	}
	bl = c1
b5:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(ab == 3) != 0 {
		goto b6
	}
b7:
	gg = m.G1
	if gg == 0 {
		goto b8
	}
	bm = bl
i:
	gh = m.G1
	if gh == 0 {
		goto b9
	}
	bL = bm
ca:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(ab == 4) != 0 {
		goto cb
	}
cc:
	gl = m.G1
	if gl == 0 {
		goto cd
	}
p:
	gw = m.G1
	if gw == 1 {
		s = h
		t = q
		u = bh
		v = bj
		w = c
		x = bi
		y = d
		z = f
		A = 9
		goto b
	}
	goto aB
bJ:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 12
	fL = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(bI)))
	fN = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	B = fM
	ax = fN
	ay = fO
	goto bK
c:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = aA
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = az
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = ay
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 12
	goto p
bL:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	ab = fV
	goto bM
bN:
	bJ = cT
	goto bO
bP:
	cV = bJ
	goto bQ
bR:
	cW = fX
	goto bS
bT:
	cX = cW
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn7564(m, B)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		az = B
		aA = 0
		goto c
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	f2 = Fn4021(m, B, 17317276)
	a = m.M
	b = m.StepsLeft
	cY = 1
	f3 = m.G1
	if f3 == cY {
		az = B
		aA = cY
		goto c
	}
	ac = f2
	goto bY
bZ:
	if ac == 0 {
		c1 = ac
		goto b3
	}
	f5 = base.B2i32(ac != ax)
	if ac != ax {
		bm = f5
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bk == 2 {
		goto q
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if f6 != bk {
		bm = bk
		goto i
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if f7 != 1 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	f8 = base.B2i32(cZ != c0)
	if cZ != c0 {
		bm = f8
		goto i
	}
q:
	goto p
b0:
	m.StepsLeft = b - 1
	Fn4103(m, ad)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		az = ad
		aA = 2
		goto c
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	gd = *(*int32)(unsafe.Add(a, _consts[11]))
	bl = gd
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn3993(m, bl, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		az = bl
		aA = 3
		goto c
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	gi = *(*int32)(unsafe.Add(a, _consts[11]))
	bL = gi
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn3993(m, bL, 16901755, 0)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		az = bL
		aA = 4
		goto c
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bn
	m.G0 = C + 32
	m.StepsLeft = b
	return q
aD:
	m.StepsLeft = b - 1
	Fn4103(m, h)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		s = h
		t = ae
		u = af
		v = ag
		w = ah
		x = ai
		y = aj
		z = ak
		A = 10
		goto b
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	gC = *(*int32)(unsafe.Add(a, _consts[11]))
	bo = gC
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3993(m, bo, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		s = bo
		t = bP
		u = bQ
		v = bR
		w = bS
		x = bT
		y = bU
		z = bV
		A = 11
		goto b
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	gH = *(*int32)(unsafe.Add(a, _consts[11]))
	bW = gH
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3993(m, bW, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		s = bW
		t = c3
		u = c4
		v = c5
		w = c6
		x = c7
		y = c8
		z = c9
		A = 12
		goto b
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1743(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aP, aQ, aR, aS, aT, v, aU, aV, aW, aX, aY, f, R, ab, ac int32
	var n, aZ, a0, a1, a2, a3, a4, a5, g, a6, a7, a8, D, b, a9, o int32
	var ba, bb, ad, bc, ae, bd, w, h, be, af, bf, ag, bg, bh, bi, bj int32
	var bk, E, bl, bm, F, bn, bo, ah, bp, S, bq, br, ai, bs, bt, aj int32
	var ak, al, am, T, bu, bv, G, bw, bx, r, s, q, by, an, H, U int32
	var bz, ao, ap, d, aq, bA, bB, bC, bD, I, p, bE, bF, bG, bH, V int32
	var bI, bJ, ar, bK, as, bL, x, bM, at, bN, bO, bP, bQ, bR, J, bS int32
	var bT, K, bU, bV, bW, W, bX, bY, au, bZ, b0, av, aw, ax, ay, X int32
	var b1, b2, L, b3, b4, y, z, b5, Y, az, aA, aB, A, b6, aC, N int32
	var e, b7, b8, b9, aD, ca, aE, cb, B, cc, aF, cd, ce, cf, cg, ch int32
	var O, ci, cj, P, ck, cl, cm, Z, cn, co, cp, cq, cr, aG, aH, aI int32
	var cs, ct, Q, cu, cv, t, cw, cx, aJ, aa, aK, aL, cy, cz, cA, aM int32
	var aN, cB, aO, cC, i, j, k, l, cD, cE, cF, cG, cH, cI, C, cJ int32
	var cK, cL int32
	_, _, _, _, _, _ = br, bs, bY, bZ, co, cq
	u = 0
	aP = m.G1
	if aP == 2 {
		goto e
	}
	f = l0
	R = u
	ab = u
	ac = u
	n = u
f:
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	g = u
h:
	a6 = m.G1
	if a6 == 0 {
		goto i
	}
	D = ab
	b = ac
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	w = R
	h = D
l:
	be = m.G1
	if w != 0 {
		goto m
	}
	af = 1
n:
	if af != 0 {
		goto o
	}
p:
	bi = m.G1
	if bi == 0 {
		goto q
	}
	E = w
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	F = E
t:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	S = F
v:
	bq = m.G1
	if bq == 0 {
		goto w
	}
	ak = S
	al = n
x:
	am = ak
	T = al
y:
	bu = m.G1
	if bu == 0 {
		goto z
	}
	G = am
A:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	r = G
	s = h
	q = T
b:
	by = m.G1
	if by == 0 {
		goto D
	}
	H = r
	U = s
E:
	bz = m.G1
	if H != 0 {
		goto F
	}
	ao = 1
G:
	if ao != 0 {
		goto H
	}
	aA = H
	aB = U
	A = q
I:
	b6 = m.G1
	if b6 == 0 {
		goto J
	}
	N = aA
	e = aB
K:
	b7 = m.G1
	if b7 == 0 {
		goto L
	}
	B = N
M:
	cc = m.G1
	if B != 0 {
		goto N
	}
	aF = 1
O:
	if aF != 0 {
		goto P
	}
Q:
	cg = m.G1
	if cg == 0 {
		goto R
	}
	O = B
S:
	ci = m.G1
	if ci == 0 {
		goto T
	}
	P = O
U:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 8) != 0 {
		goto V
	}
	Z = P
W:
	cn = m.G1
	if cn == 0 {
		goto X
	}
	aH = Z
Y:
	aI = aH
Z:
	cs = m.G1
	if cs == 0 {
		goto aa
	}
	Q = aI
ab:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(g == 9) != 0 {
		goto ac
	}
ad:
	t = Q
c:
	cw = m.G1
	cx = m.G1
	if cx != 0 {
		goto ae
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+76))
	aa = aJ
	aK = base.B2i32(aJ == 0)
af:
	if aK != 0 {
		goto ag
	}
	aL = 1
ah:
	if aL != 0 {
		goto ai
	}
aj:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
al:
	m.StepsLeft = c
	return
e:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = aU
	R = aY
	ab = aV
	ac = aW
	n = aX
	goto f
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = l
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
	m.StepsLeft = c
	return
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	g = a5
	goto h
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	D = base.B2i32(a7 == 0)
	b = a8
	goto j
k:
	if D != 0 {
		r = R
		s = D
		q = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+200))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(ba) <= uint32(o) {
		goto am
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bb) <= uint32(o) {
		goto an
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(o) < uint32(bc)) {
		ae = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(o))) = ae
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = o
		r = ae
		s = o
		q = n
		goto b
	}
am:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+552))
	w = base.B2i32(bd == 0)
	h = o
	goto l
an:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = o
	r = ad
	s = o
	q = n
	goto b
m:
	af = be
	goto n
o:
	bf = m.G1
	ag = 0
	if base.B2i32(bf == ag)|base.B2i32(g == ag) != 0 {
		goto ao
	}
ap:
	bh = m.G1
	if bh == 0 {
		r = w
		s = h
		q = n
		goto b
	}
	goto p
ao:
	m.StepsLeft = c - 1
	Fn1663(m, b, h)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		i = w
		j = h
		k = n
		l = 0
		goto a
	}
	goto ap
q:
	bj = base.B2i32(h == 0)
	if h == 0 {
		r = bj
		s = h
		q = n
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, _consts[12]))
	E = base.B2i32(bk == 0)
	goto r
s:
	if E != 0 {
		am = E
		T = n
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, _consts[13]))
	F = bm
	goto t
u:
	m.StepsLeft = c - 1
	bo = m.T0[F].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	ah = 1
	bp = m.G1
	if bp == ah {
		i = F
		j = h
		k = n
		l = ah
		goto a
	}
	S = bo
	goto v
w:
	br = 18699368
	ai = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = ai - S
	bs = 18699404
	bt = *(*int32)(unsafe.Add(a, _consts[15]))
	aj = bt - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = aj
	ak = aj
	al = ai
	goto x
z:
	bv = *(*int32)(unsafe.Add(a, _consts[16]))
	G = bv
	goto A
B:
	m.StepsLeft = c - 1
	m.T0[G].(func(*base.Module, int32))(m, h)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		i = G
		j = h
		k = T
		l = 2
		goto a
	}
	goto C
D:
	an = *(*int32)(unsafe.Add(a, uint32(f)+124))
	H = base.B2i32(an == 0)
	U = an
	goto E
F:
	ao = bz
	goto G
H:
	ap = H
	d = U
	aq = q
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bA = m.G1
	if bA == 0 {
		goto ar
	}
	I = ap
	p = aq
as:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 3) != 0 {
		goto at
	}
au:
	bG = m.G1
	if bG == 0 {
		goto av
	}
	V = I
aw:
	bI = m.G1
	if bI == 0 {
		goto ax
	}
	x = V
ay:
	bM = m.G1
	if x != 0 {
		goto az
	}
	at = 1
aA:
	if at != 0 {
		goto aB
	}
aC:
	bQ = m.G1
	if bQ == 0 {
		goto aD
	}
	J = x
aE:
	bS = m.G1
	if bS == 0 {
		goto aF
	}
	K = J
aG:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 5) != 0 {
		goto aH
	}
	W = K
aI:
	bX = m.G1
	if bX == 0 {
		goto aJ
	}
	aw = W
	ax = p
aK:
	ay = aw
	X = ax
aL:
	b1 = m.G1
	if b1 == 0 {
		goto aM
	}
	L = ay
aN:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 6) != 0 {
		goto aO
	}
aP:
	y = L
	z = X
d:
	b5 = m.G1
	if b5 == 0 {
		goto aQ
	}
	az = d
aR:
	aA = y
	aB = az
	A = z
	goto I
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = bD
	p = bC
	goto as
at:
	m.StepsLeft = c - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, b, I)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = I
		j = d
		k = p
		l = 3
		goto a
	}
	goto au
av:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+380))
	V = base.B2i32(uint32(bH) <= uint32(d))
	goto aw
ax:
	if V != 0 {
		goto aS
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bJ) <= uint32(d) {
		goto aT
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(bK)) {
		as = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = as
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		y = as
		z = p
		goto d
	}
aS:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+552))
	x = base.B2i32(bL == 0)
	goto ay
aT:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	y = ar
	z = p
	goto d
az:
	at = bM
	goto aA
aB:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 4) != 0 {
		goto aU
	}
aV:
	bP = m.G1
	if bP == 0 {
		y = x
		z = p
		goto d
	}
	goto aC
aU:
	m.StepsLeft = c - 1
	Fn1663(m, b, d)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		i = x
		j = d
		k = p
		l = 4
		goto a
	}
	goto aV
aD:
	bR = *(*int32)(unsafe.Add(a, _consts[12]))
	J = base.B2i32(bR == 0)
	goto aE
aF:
	if J != 0 {
		ay = J
		X = p
		goto aL
	}
	bT = *(*int32)(unsafe.Add(a, _consts[13]))
	K = bT
	goto aG
aH:
	m.StepsLeft = c - 1
	bV = m.T0[K].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		i = K
		j = d
		k = p
		l = 5
		goto a
	}
	W = bV
	goto aI
aJ:
	bY = 18699368
	au = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = au - W
	bZ = 18699404
	b0 = *(*int32)(unsafe.Add(a, _consts[15]))
	av = b0 - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = av
	aw = av
	ax = au
	goto aK
aM:
	b2 = *(*int32)(unsafe.Add(a, _consts[16]))
	L = b2
	goto aN
aO:
	m.StepsLeft = c - 1
	m.T0[L].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = L
		j = d
		k = X
		l = 6
		goto a
	}
	goto aP
aQ:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+124))
	if Y != 0 {
		ap = y
		d = Y
		aq = z
		goto aq
	}
	az = Y
	goto aR
J:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+72))
	N = base.B2i32(aC == 0)
	e = aC
	goto K
L:
	if N != 0 {
		t = N
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(b8) <= uint32(e) {
		goto aW
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(b9) <= uint32(e) {
		goto aX
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(e) < uint32(ca)) {
		aE = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = aE
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
		t = aE
		goto c
	}
aW:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+552))
	B = base.B2i32(cb == 0)
	goto M
aX:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e
	t = aD
	goto c
N:
	aF = cc
	goto O
P:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 7) != 0 {
		goto aY
	}
aZ:
	cf = m.G1
	if cf == 0 {
		t = B
		goto c
	}
	goto Q
aY:
	m.StepsLeft = c - 1
	Fn1663(m, b, e)
	a = m.M
	c = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		i = B
		j = e
		k = A
		l = 7
		goto a
	}
	goto aZ
R:
	ch = *(*int32)(unsafe.Add(a, _consts[12]))
	O = base.B2i32(ch == 0)
	goto S
T:
	if O != 0 {
		aI = O
		goto Z
	}
	cj = *(*int32)(unsafe.Add(a, _consts[13]))
	P = cj
	goto U
V:
	m.StepsLeft = c - 1
	cl = m.T0[P].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		i = P
		j = e
		k = A
		l = 8
		goto a
	}
	Z = cl
	goto W
X:
	co = 18699368
	cp = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = cp - Z
	cq = 18699404
	cr = *(*int32)(unsafe.Add(a, _consts[15]))
	aG = cr - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = aG
	aH = aG
	goto Y
aa:
	ct = *(*int32)(unsafe.Add(a, _consts[16]))
	Q = ct
	goto ab
ac:
	m.StepsLeft = c - 1
	m.T0[Q].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		i = Q
		j = e
		k = A
		l = 9
		goto a
	}
	goto ad
ae:
	aa = e
	aK = t
	goto af
ag:
	aL = cw
	goto ah
ai:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 10) != 0 {
		goto a0
	}
a1:
	goto aj
a0:
	m.StepsLeft = c - 1
	Fn1864(m, b, aa)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		i = t
		j = aa
		k = A
		l = 10
		goto a
	}
	goto a1
ak:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aM - aN
	if aM == aN {
		goto a2
	}
	aO = 0
a3:
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(aO)
	cC = *(*int32)(unsafe.Add(a, uint32(f)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cC
	goto al
a2:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	aO = cB
	goto a3
}
func Fn1784(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aO, aP, aQ, aR, aS, n, aT, aU, aV, aW, i, ai, Q, aj, aX int32
	var aY, aZ, a0, a1, a2, a3, d, a4, ak, al, R, c, a5, am, S, a6 int32
	var a7, a8, T, a9, o, U, ba, an, bb, p, ao, bc, bd, be, q, r int32
	var bf, ap, bg, bh, aq, s, t, bi, V, u, bj, bk, W, bl, ar, v int32
	var k, bm, bn, w, bo, bp, x, bq, br, bs, X, bt, bu, bv, bw, bx int32
	var as, at, au, by, bz, y, bA, bB, av, bC, aw, z, A, bD, Y, bE int32
	var Z, j, bF, bG, bH, bI, bJ, bK, ax, bL, bM, aa, bN, ay, bO, B int32
	var bP, bQ, bR, ab, bS, bT, bU, bV, C, bW, bX, D, bY, bZ, b0, ac int32
	var b1, b2, b3, b4, b5, az, aA, aB, b6, b7, E, b8, b9, aC, aD, ca int32
	var aE, F, cb, cc, G, cd, ce, H, cf, cg, ch, ad, ci, cj, ck, cl int32
	var cm, aF, aG, aH, ae, cn, co, I, cp, cq, aI, aJ, cr, J, K, cs int32
	var L, af, N, ct, cu, O, cv, cw, cx, ag, cy, cz, cA, cB, cC, aK int32
	var aL, aM, aN, cD, cE, ah, cF, cG, e, f, g, h, cH, cI, cJ, cK int32
	var cL, cM, P, cN, cO, cP int32
	_, _, _, _, _, _, _, _, _, _, _, _ = bu, bw, bH, bJ, bL, bT, b2, b4, cj, cl, cz, cB
	l = 0
	aO = m.G1
	if aO == 2 {
		goto e
	}
	i = l0
	ai = l
	Q = l
	aj = l
f:
	aX = m.G1
	if aX == 2 {
		goto g
	}
	d = l
h:
	a4 = m.G1
	if a4 == 0 {
		goto i
	}
	R = ai
	c = aj
j:
	a5 = m.G1
	am = 0
	if base.B2i32(a5 == am)|base.B2i32(d == am) != 0 {
		goto k
	}
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	T = R
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	q = T
	r = Q
p:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	s = q
	t = r
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	u = s
v:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	W = u
c:
	bl = m.G1
	if bl == 0 {
		goto y
	}
	v = W
	k = t
z:
	bm = m.G1
	if bm == 0 {
		goto A
	}
	w = v
B:
	bo = m.G1
	if bo == 0 {
		goto C
	}
	x = w
D:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	X = x
F:
	bt = m.G1
	if bt == 0 {
		goto G
	}
	at = X
H:
	au = at
I:
	by = m.G1
	if by == 0 {
		goto J
	}
	y = au
K:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	av = y
N:
	bC = m.G1
	if bC == 0 {
		goto O
	}
	z = av
	A = k
P:
	bD = m.G1
	if bD == 0 {
		goto Q
	}
	Z = z
	j = A
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	B = Z
T:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
	ab = B
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	C = ab
X:
	bW = m.G1
	if bW == 0 {
		goto Y
	}
	D = C
Z:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
	ac = D
ab:
	b1 = m.G1
	if b1 == 0 {
		goto ac
	}
	aA = ac
ad:
	aB = aA
ae:
	b6 = m.G1
	if b6 == 0 {
		goto af
	}
	E = aB
ag:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(d == 7) != 0 {
		goto ah
	}
ai:
	aC = E
	aD = j
aj:
	ca = m.G1
	if ca == 0 {
		goto ak
	}
al:
	aE = aC
	F = aD
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
	G = aE
ao:
	cd = m.G1
	if cd == 0 {
		goto ap
	}
	H = G
aq:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 8) != 0 {
		goto ar
	}
	ad = F
as:
	ci = m.G1
	if ci == 0 {
		goto at
	}
	aG = H
au:
	aH = aG
	ae = ad
av:
	cn = m.G1
	if cn == 0 {
		goto aw
	}
	I = aH
ax:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(d == 9) != 0 {
		goto ay
	}
az:
	aI = I
	aJ = ae
aA:
	cr = m.G1
	if cr == 0 {
		goto aB
	}
	L = aI
	af = aJ
	N = c
aC:
	ct = m.G1
	if ct == 0 {
		goto aD
	}
	O = L
aE:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(d == 10) != 0 {
		goto aF
	}
	ag = N
aG:
	cy = m.G1
	if cy == 0 {
		goto aH
	}
	aL = O
aI:
	aM = aL
	aN = ag
aJ:
	cD = m.G1
	if cD == 0 {
		goto aK
	}
	ah = aM
aL:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 11) != 0 {
		goto aM
	}
d:
	m.StepsLeft = b
	return
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i = aT
	ai = aW
	Q = aU
	aj = aV
	goto f
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = h
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = g
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 16
	m.StepsLeft = b
	return
g:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	d = a3
	goto h
i:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = al
	R = al
	c = ak
	goto j
k:
	S = 0
	m.StepsLeft = b - 1
	Fn1779(m, i, S, S)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		e = R
		f = Q
		g = c
		h = S
		goto a
	}
	goto l
m:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	T = base.B2i32(a8 == 0)
	goto n
o:
	if T != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+68))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o - U
	ba = base.B2i32(U < o)
	if U < o {
		aI = ba
		aJ = o
		goto aA
	}
	an = *(*int32)(unsafe.Add(a, _consts[17]))
	if an == c {
		goto aN
	}
	p = an
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if c != ao {
		p = ao
		goto aO
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = bc
b:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	q = be
	r = bd
	goto p
aN:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, _consts[17])) = bb
	goto b
q:
	m.StepsLeft = b - 1
	Fn2031(m, r, q)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bg = m.G1
	if bg == ap {
		e = q
		f = r
		g = c
		h = ap
		goto a
	}
	goto r
s:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	s = base.B2i32(aq == 0)
	t = aq
	goto t
u:
	if s != 0 {
		W = s
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if V == 0 {
		W = V
		goto c
	}
	u = V
	goto v
w:
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		e = u
		f = t
		g = c
		h = 2
		goto a
	}
	goto x
y:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+52))
	v = base.B2i32(ar == 0)
	k = ar
	goto z
A:
	if v != 0 {
		av = v
		goto N
	}
	bn = *(*int32)(unsafe.Add(a, _consts[12]))
	w = base.B2i32(bn == 0)
	goto B
C:
	if w != 0 {
		au = w
		goto I
	}
	bp = *(*int32)(unsafe.Add(a, _consts[13]))
	x = bp
	goto D
E:
	m.StepsLeft = b - 1
	br = m.T0[x].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		e = x
		f = k
		g = c
		h = 3
		goto a
	}
	X = br
	goto F
G:
	bu = 18699368
	bv = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = bv - X
	bw = 18699404
	bx = *(*int32)(unsafe.Add(a, _consts[15]))
	as = bx - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = as
	at = as
	goto H
J:
	bz = *(*int32)(unsafe.Add(a, _consts[16]))
	y = bz
	goto K
L:
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		e = y
		f = k
		g = c
		h = 4
		goto a
	}
	goto M
O:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+84))
	z = base.B2i32(aw == 0)
	A = aw
	goto P
Q:
	if z != 0 {
		aE = z
		F = A
		goto am
	}
	Y = A - 4
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Y
	bE = *(*int32)(unsafe.Add(a, _consts[18]))
	Z = base.B2i32(uint32(Y) < uint32(bE))
	j = Y
	goto R
S:
	if Z != 0 {
		goto aP
	}
	bG = *(*int32)(unsafe.Add(a, _consts[19]))
	if !(uint32(bG) <= uint32(j)) {
		bH = 18699736
		bI = *(*int32)(unsafe.Add(a, _consts[20]))
		*(*int32)(unsafe.Add(a, uint32(j))) = bI
		*(*int32)(unsafe.Add(a, _consts[20])) = j
		bJ = 18699372
		bK = *(*int32)(unsafe.Add(a, _consts[21]))
		ax = 1
		*(*int32)(unsafe.Add(a, _consts[21])) = bK - ax
		bL = 18699740
		bM = *(*int32)(unsafe.Add(a, _consts[22]))
		aa = bM + ax
		*(*int32)(unsafe.Add(a, _consts[22])) = aa
		bN = *(*int32)(unsafe.Add(a, _consts[23]))
		ay = base.B2i32(aa < bN)
		*(*int32)(unsafe.Add(a, _consts[24])) = ay
		aC = ay
		aD = aa
		goto aj
	}
aP:
	bO = *(*int32)(unsafe.Add(a, _consts[13]))
	B = bO
	goto T
U:
	m.StepsLeft = b - 1
	bQ = m.T0[B].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		e = B
		f = j
		g = c
		h = 5
		goto a
	}
	ab = bQ
	goto V
W:
	bT = 18699376
	bU = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = bU - ab
	bV = *(*int32)(unsafe.Add(a, _consts[12]))
	C = base.B2i32(bV == 0)
	goto X
Y:
	if C != 0 {
		aB = C
		goto ae
	}
	bX = *(*int32)(unsafe.Add(a, _consts[13]))
	D = bX
	goto Z
aa:
	m.StepsLeft = b - 1
	bZ = m.T0[D].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		e = D
		f = j
		g = c
		h = 6
		goto a
	}
	ac = bZ
	goto ab
ac:
	b2 = 18699368
	b3 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = b3 - ac
	b4 = 18699404
	b5 = *(*int32)(unsafe.Add(a, _consts[15]))
	az = b5 - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = az
	aA = az
	goto ad
af:
	b7 = *(*int32)(unsafe.Add(a, _consts[16]))
	E = b7
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		e = E
		f = j
		g = c
		h = 7
		goto a
	}
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	goto al
an:
	cc = *(*int32)(unsafe.Add(a, _consts[12]))
	G = base.B2i32(cc == 0)
	goto ao
ap:
	if G != 0 {
		aH = G
		ae = F
		goto av
	}
	ce = *(*int32)(unsafe.Add(a, _consts[13]))
	H = ce
	goto aq
ar:
	m.StepsLeft = b - 1
	cg = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		e = H
		f = F
		g = c
		h = 8
		goto a
	}
	ad = cg
	goto as
at:
	cj = 18699368
	ck = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = ck - ad
	cl = 18699404
	cm = *(*int32)(unsafe.Add(a, _consts[15]))
	aF = cm - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = aF
	aG = aF
	goto au
aw:
	co = *(*int32)(unsafe.Add(a, _consts[16]))
	I = co
	goto ax
ay:
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		e = I
		f = ae
		g = c
		h = 9
		goto a
	}
	goto az
aB:
	J = *(*int32)(unsafe.Add(a, uint32(i)+24))
	K = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if K != 0 {
		goto aQ
	}
aR:
	if J != 0 {
		goto aS
	}
aT:
	cs = *(*int32)(unsafe.Add(a, _consts[12]))
	L = base.B2i32(cs == 0)
	af = K
	N = J
	goto aC
aQ:
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = J
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = K
	goto aT
aD:
	if L != 0 {
		aM = L
		aN = N
		goto aJ
	}
	cu = *(*int32)(unsafe.Add(a, _consts[13]))
	O = cu
	goto aE
aF:
	m.StepsLeft = b - 1
	cw = m.T0[O].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		e = O
		f = af
		g = N
		h = 10
		goto a
	}
	ag = cw
	goto aG
aH:
	cz = 18699368
	cA = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = cA - ag
	cB = 18699404
	cC = *(*int32)(unsafe.Add(a, _consts[15]))
	aK = cC - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = aK
	aL = aK
	goto aI
aK:
	cE = *(*int32)(unsafe.Add(a, _consts[16]))
	ah = cE
	goto aL
aM:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		e = ah
		f = af
		g = aN
		h = 11
		goto a
	}
	goto d
	goto d
}
func Fn1801(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, bu, c, I, i int32
	var ag, ah, ai, bv, bw, bx, by, bz, bA, bB, j, bC, bD, J, bE, aA int32
	var bF, aB, bG, bH, bI, bJ, d, bK, bL, K, bM, L, bN, aC, N, bO int32
	var aj, A, aD, aE, aF, aG, ak, aH, aI, aJ, al, aK, aL, bP, B, aM int32
	var aN, aO, e, am, k, bQ, O, bR, h, bS, bT, bU, aP, bV, aQ, bW int32
	var C, bX, aR, bY, aS, bZ, b0, b1, b2, P, b3, b4, Q, b5, b6, b7 int32
	var an, b8, b9, aT, ca, cb, aU, aV, aW, aX, R, cc, cd, D, ce, cf int32
	var cg, S, ao, ch, ci, w, x, y, cj, ck, T, cl, aY, cm, cn, co int32
	var cp, cq, cr, aZ, a0, U, a1, cs, f, V, a2, l, ct, W, cu, a3 int32
	var cv, ap, X, cw, a4, cx, a5, Y, cy, cz, cA, aq, cB, cC, a6, a7 int32
	var ar, cD, Z, cE, cF, E, a8, cG, cH, as, cI, a9, ba, at, cJ, cK int32
	var bb, cL, au, cM, bc, u, aa, cN, bd, cO, cP, be, cQ, cR, av, cS int32
	var ab, aw, cT, cU, cV, bf, ac, ax, cW, F, cX, bg, ad, ae, cY, cZ int32
	var ay, c0, bh, af, c1, n, o, p, q, r, s, c2, c3, c4, c5, c6 int32
	var c7, z, c8, c9, da int32
	var db, G, az, dc, g, bi, bj, t int64
	_, _ = b9, ca
	H = 0
	bk = m.G1
	if bk == 2 {
		goto k
	}
	c = l0
	I = l1
	G = l2
	i = l3
	ag = H
	ah = H
	ai = H
l:
	bv = m.G1
	if bv == 2 {
		goto m
	}
	j = H
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	J = I
p:
	bE = m.G1
	if J != 0 {
		goto q
	}
	aA = 1
r:
	if aA != 0 {
		goto s
	}
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	d = J
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	g = G
	e = ag
	am = ah
	k = ai
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	O = am
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	h = O
B:
	bS = m.G1
	if bS == 0 {
		goto C
	}
	C = i
D:
	bX = m.G1
	if C != 0 {
		goto E
	}
	aR = 1
F:
	if aR != 0 {
		goto G
	}
H:
	b1 = m.G1
	if b1 == 0 {
		goto I
	}
	P = C
J:
	b3 = m.G1
	if b3 == 0 {
		goto K
	}
	Q = P
L:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 2) != 0 {
		goto M
	}
	an = Q
N:
	b8 = m.G1
	if b8 == 0 {
		goto O
	}
	aV = an
	aW = e
P:
	aX = aV
	R = aW
Q:
	cc = m.G1
	if cc == 0 {
		goto R
	}
	D = aX
S:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 3) != 0 {
		goto T
	}
U:
	cg = m.G1
	if cg == 0 {
		w = D
		x = R
		y = h
		goto b
	}
	S = D
	ao = R
V:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 4) != 0 {
		goto W
	}
X:
	w = S
	x = ao
	y = h
b:
	cj = m.G1
	if cj == 0 {
		goto Y
	}
	T = d
Z:
	cl = m.G1
	if T != 0 {
		goto aa
	}
	aY = 1
ab:
	if aY != 0 {
		goto ac
	}
ad:
	cp = m.G1
	if cp == 0 {
		goto ae
	}
h:
	cr = m.G1
	if cr == 0 {
		goto af
	}
	f = T
	V = w
	a2 = x
	l = y
ag:
	ct = m.G1
	if ct != 0 {
		goto ah
	}
	W = base.B2i32(V != -1)
ai:
	cu = m.G1
	if cu == 0 {
		goto aj
	}
	ap = V
	X = W
ak:
	cw = m.G1
	if cw == 0 {
		goto al
	}
	Y = ap
am:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(j == 6) != 0 {
		goto an
	}
	aq = X
ao:
	cB = m.G1
	if cB == 0 {
		goto ap
	}
	a6 = aq
aq:
	a7 = Y
	ar = a6
ar:
	cD = m.G1
	if cD == 0 {
		goto as
	}
	E = a7
	a8 = ar
at:
	cG = m.G1
	if cG == 0 {
		goto au
	}
	as = a8
av:
	cI = m.G1
	if cI|as == 0 {
		goto aw
	}
	at = as
ax:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(j == 7) != 0 {
		goto ay
	}
az:
	bb = at
aA:
	cL = m.G1
	if cL == 0 {
		goto aB
	}
	au = bb
aC:
	cM = m.G1
	if cM == 0 {
		goto aD
	}
	u = E
	aa = au
aE:
	cN = m.G1
	if cN == 0 {
		goto aF
	}
	ab = u
	aw = aa
aG:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(j == 8) != 0 {
		goto aH
	}
	bf = aw
aI:
	ac = ab
	ax = bf
i:
	cW = m.G1
	if cW == 0 {
		goto aJ
	}
	F = ac
aK:
	cX = m.G1
	if cX == 0 {
		goto aL
	}
	bg = l
aM:
	ad = F
	ae = bg
e:
	cY = m.G1
	if cY == 0 {
		goto aN
	}
aO:
	ay = ad
j:
	c0 = m.G1
	if c0 != 0 {
		goto aP
	}
	bh = 0
aQ:
	af = bh
f:
	c1 = m.G1
	if c1 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 32
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	db = *(*int64)(unsafe.Add(a, uint32(v)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	br = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bp
	I = bu
	G = db
	i = bq
	ag = br
	ah = bs
	ai = bt
	goto l
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = s
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = r
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 32
	m.StepsLeft = b
	return 0
m:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	j = bB
	goto n
o:
	if I != 0 {
		d = I
		goto v
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	J = base.B2i32(bD&144 == 0)
	goto p
q:
	aA = bE
	goto r
s:
	bF = m.G1
	aB = 0
	if base.B2i32(bF == aB)|base.B2i32(j == aB) != 0 {
		goto aS
	}
aT:
	bH = m.G1
	if bH == 0 {
		ay = i
		goto j
	}
	goto t
aS:
	m.StepsLeft = b - 1
	Fn1730(m, c)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		n = J
		t = G
		o = i
		p = ag
		q = ah
		r = ai
		s = 0
		goto a
	}
	goto aT
u:
	bJ = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bJ)
	ay = i
	goto j
w:
	if G < 0 {
		goto aU
	}
	az = G
	aN = 2
aV:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dc = int64(*(*int32)(unsafe.Add(a, uint32(aO)+128)))
	g = az
	e = aO
	am = aN
	k = base.B2i32(az <= dc)
	goto x
aU:
	if d&3 == 0 {
		A = d
		goto c
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bL == 0 {
		goto aW
	}
	K = d + 1
	if K&3 == 0 {
		A = K
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bM == 0 {
		B = K
		goto d
	}
	L = d + 2
	if L&3 == 0 {
		A = L
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bN == 0 {
		B = L
		goto d
	}
	aC = 3
	N = d + aC
	if N&aC == 0 {
		A = N
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bO == 0 {
		B = N
		goto d
	}
	aj = d + 4
	if aj&3 != 0 {
		B = aj
		goto d
	}
	A = aj
c:
	aD = A - 5
	aE = A - 4
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 4
	aG = aD + aF
	ak = aE + aF
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	aI = -2139062144
	if (16843008-aH|aH)&aI == aI {
		aD = aG
		aE = ak
		goto aX
	}
	aJ = aG
	al = ak
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 1
	aL = aJ + aK
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bP != 0 {
		aJ = aL
		al = al + aK
		goto aY
	}
	B = aL
d:
	aM = B - d
aZ:
	az = base.I64_extend_i32_u(aM)
	aN = 514
	goto aV
aW:
	aM = 0
	goto aZ
y:
	if k != 0 {
		f = d
		V = i
		a2 = e
		l = am
		goto ag
	}
	O = base.B2i32(4294967293 < uint32(i-1))
	goto z
A:
	if O != 0 {
		w = i
		x = e
		y = O
		goto b
	}
	h = base.B2i32(i != 1149)
	goto B
C:
	if h != 0 {
		S = i
		ao = e
		goto V
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(bT) <= uint32(d) {
		goto a0
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(bU) <= uint32(d) {
		goto a1
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(d) < uint32(bV)) {
		aQ = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aQ
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = d
		w = aQ
		x = e
		y = h
		goto b
	}
a0:
	bW = *(*int32)(unsafe.Add(a, uint32(e)+552))
	C = base.B2i32(bW == 0)
	goto D
a1:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = d
	w = aP
	x = e
	y = h
	goto b
E:
	aR = bX
	goto F
G:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(j == 1) != 0 {
		goto a2
	}
a3:
	b0 = m.G1
	if b0 == 0 {
		w = C
		x = e
		y = h
		goto b
	}
	goto H
a2:
	m.StepsLeft = b - 1
	Fn1663(m, e, d)
	a = m.M
	b = m.StepsLeft
	aS = 1
	bZ = m.G1
	if bZ == aS {
		n = d
		t = g
		o = C
		p = e
		q = h
		r = k
		s = aS
		goto a
	}
	goto a3
I:
	b2 = *(*int32)(unsafe.Add(a, _consts[12]))
	P = base.B2i32(b2 == 0)
	goto J
K:
	if P != 0 {
		aX = P
		R = e
		goto Q
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[13]))
	Q = b4
	goto L
M:
	m.StepsLeft = b - 1
	b6 = m.T0[Q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		n = d
		t = g
		o = Q
		p = e
		q = h
		r = k
		s = 2
		goto a
	}
	an = b6
	goto N
O:
	b9 = 18699368
	aT = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = aT - an
	ca = 18699404
	cb = *(*int32)(unsafe.Add(a, _consts[15]))
	aU = cb - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = aU
	aV = aU
	aW = aT
	goto P
R:
	cd = *(*int32)(unsafe.Add(a, _consts[16]))
	D = cd
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		n = d
		t = g
		o = D
		p = R
		q = h
		r = k
		s = 3
		goto a
	}
	goto U
W:
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		n = d
		t = g
		o = S
		p = ao
		q = h
		r = k
		s = 4
		goto a
	}
	goto X
Y:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	T = base.B2i32(ck&144 == 0)
	goto Z
aa:
	aY = cl
	goto ab
ac:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 5) != 0 {
		goto a4
	}
a5:
	co = m.G1
	if co == 0 {
		goto h
	}
	goto ad
a4:
	m.StepsLeft = b - 1
	Fn1730(m, c)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		n = T
		t = g
		o = w
		p = x
		q = y
		r = k
		s = 5
		goto a
	}
	goto a5
ae:
	cq = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(cq)
	goto h
af:
	aZ = 18
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a0 == 0 {
		af = aZ
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(a0)+288))
	if U == 0 {
		af = aZ
		goto f
	}
	a1 = 18
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = a1
	cs = *(*int32)(unsafe.Add(a, uint32(U)+40))
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = cs + 1
	m.StepsLeft = b
	return a1
ah:
	W = a2
	goto ai
aj:
	if W != 0 {
		E = V
		a8 = W
		goto at
	}
	bi = 31
	if uint64(g) <= uint64(bi) {
		goto a6
	}
	bj = g
a7:
	a3 = base.I32_wrap_i64(bj) + 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = base.B2i32(cv < a3)
	X = a3
	goto ak
a6:
	bj = bi
	goto a7
al:
	if ap != 0 {
		Y = 7
		goto am
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a4
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	a5 = cx & 45
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(a5)
	a7 = a5
	ar = a4
	goto ar
an:
	m.StepsLeft = b - 1
	cz = Fn1726(m, c, X, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		n = f
		t = g
		o = Y
		p = X
		q = l
		r = k
		s = 6
		goto a
	}
	aq = cz
	goto ao
ap:
	if aq != 0 {
		af = Y
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a6 = cC
	goto aq
as:
	Z = base.I32_wrap_i64(g)
	if Z != 0 {
		goto a8
	}
a9:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+cE))) = uint8(cF)
	ad = Z
	ae = l
	goto e
a8:
	base.MemoryCopy(m, ar, f, Z)
	goto a9
au:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	as = cH & 144
	goto av
aw:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ba = base.B2i32(a9 == 0)
	if a9 == 0 {
		bb = ba
		goto aA
	}
	at = ba
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1789(m, c)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		n = f
		t = g
		o = E
		p = at
		q = l
		r = k
		s = 7
		goto a
	}
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	au = base.B2i32(E != 1149)
	goto aC
aD:
	if au != 0 {
		F = E
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = bc
	aa = base.B2i32(bc == 0)
	goto aE
aF:
	if aa != 0 {
		av = aa
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)+384))
	cO = base.B2i32(uint32(bd) <= uint32(f))
	if uint32(bd) <= uint32(f) {
		av = cO
		goto g
	}
	cP = *(*int32)(unsafe.Add(a, uint32(u)+372))
	if uint32(cP) <= uint32(f) {
		ac = u
		ax = 128
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)+376))
	cQ = base.B2i32(uint32(f) < uint32(be))
	if uint32(f) < uint32(be) {
		av = cQ
		goto g
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(u)+334)))
	ac = u
	ax = cR
	goto i
g:
	cS = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = cS
	aw = av
	goto aG
aH:
	m.StepsLeft = b - 1
	cU = m.T0[ab].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		n = f
		t = g
		o = ab
		p = aw
		q = l
		r = k
		s = 8
		goto a
	}
	bf = cU
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ax
	ad = ac
	ae = l
	goto e
aL:
	if F != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = F
		bg = l | 4096
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	ad = F
	ae = l | 8192
	goto e
aN:
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(cZ)
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ae)
	goto aO
aP:
	bh = ay
	goto aQ
aR:
	m.StepsLeft = b
	return af
}
func Fn2072(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, bp, bq, br, bs, bt, s, bu, bv, bw, bx, by, bz, b, ay, az int32
	var C, aA, x, bA, bB, bC, bD, bE, bF, bG, e, bH, bI, aB, aC, D int32
	var n, d, bJ, aD, aE, bK, o, E, bL, y, aF, bM, aG, bN, aH, bO int32
	var bP, bQ, aI, aJ, af, ag, ah, bR, ai, aj, F, bS, G, z, aK, aL int32
	var bT, bU, aM, bV, p, H, bW, A, bX, bY, aN, bZ, aO, b0, b1, b2 int32
	var aP, ak, aQ, al, b3, I, am, aR, aS, aT, an, ao, ap, b4, aU, aV int32
	var aq, aW, J, b5, aX, b6, aY, K, L, N, b7, b8, aZ, t, u, b9 int32
	var ca, O, cb, cc, P, cd, ce, cf, ar, cg, ch, a0, ci, cj, a1, a2 int32
	var a3, a4, as, ck, cl, Q, cm, cn, co, cp, a5, a6, a7, cq, cr, R int32
	var a8, a9, cs, ct, cu, S, T, U, cv, cw, cx, V, cy, cz, cA, ba int32
	var bb, bc, bd, v, be, W, X, cB, cC, bf, bg, cD, Y, cE, cF, cG int32
	var f, at, Z, aa, cH, au, cI, cJ, cK, cL, cM, ab, cN, cO, ac, cP int32
	var ad, ae, cQ, cR, cS, B, bh, cT, cU, cV, bi, cW, bj, bk, av, aw int32
	var cX, cY, cZ, ax, c0, bl, bm, c1, c2, bn, c3, bo, q, c4, g, h int32
	var i, j, k, l, c5, c6, c7, c8, c9, da, w, db, dc, dd int32
	_, _ = ch, ci
	r = 0
	bp = m.G1
	if bp == 2 {
		goto d
	}
	b = l0
	ay = r
	az = r
	C = r
	aA = r
	x = r
e:
	bA = m.G1
	if bA == 2 {
		goto f
	}
	e = r
g:
	bH = m.G1
	if bH == 0 {
		goto h
	}
	D = ay
	n = az
	d = aA
i:
	bJ = m.G1
	if bJ == 0 {
		goto j
	}
	o = D
	E = C
k:
	bL = m.G1
	if bL|E == 0 {
		goto l
	}
	bN = m.G1
	aH = 0
	if base.B2i32(bN == aH)|base.B2i32(e == aH) != 0 {
		goto m
	}
n:
	bP = m.G1
	if bP == 0 {
		goto o
	}
	aI = n
p:
	aJ = o
	af = aI
	ag = E
	ah = x
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	aj = aJ
	F = af
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	G = ah
u:
	z = aj
	aK = F
	aL = ag
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bT = m.G1
	if bT == 0 {
		goto w
	}
	p = aK
	H = aL
x:
	bW = m.G1
	if bW|H == 0 {
		goto y
	}
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
A:
	b1 = m.G1
	if b1 == 0 {
		goto B
	}
	aP = z
C:
	ak = aP
	aQ = p
	al = H
D:
	b3 = m.G1
	if b3 == 0 {
		goto E
	}
	aR = ak
	aS = aQ
F:
	aT = aR
	an = aS
	ao = al
	ap = G
G:
	b4 = m.G1
	if b4 == 0 {
		goto H
	}
	aV = aT
	aq = an
	aW = ao
	J = ap
I:
	b5 = m.G1
	if b5 == 0 {
		goto J
	}
	K = aV
	L = aq
	N = aW
K:
	b7 = m.G1
	if b7 == 0 {
		goto L
	}
	t = L
	u = N
M:
	b9 = m.G1
	if b9 == 0 {
		goto N
	}
	O = K
O:
	cb = m.G1
	if cb == 0 {
		goto P
	}
	P = O
Q:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 2) != 0 {
		goto R
	}
	ar = P
S:
	cg = m.G1
	if cg == 0 {
		goto T
	}
	a2 = ar
	a3 = u
U:
	a4 = a2
	as = a3
V:
	ck = m.G1
	if ck == 0 {
		goto W
	}
	Q = a4
X:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 3) != 0 {
		goto Y
	}
Z:
	co = m.G1
	if co == 0 {
		goto aa
	}
	a5 = Q
ab:
	a6 = a5
	a7 = as
ac:
	cq = m.G1
	if cq == 0 {
		goto ad
	}
ae:
	R = a6
	a8 = t
	a9 = a7
af:
	cs = m.G1
	if cs == 0 {
		goto ag
	}
	S = a8
	T = a9
	U = J
ah:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 4) != 0 {
		goto ai
	}
	V = S
aj:
	cy = m.G1
	if cy == 0 {
		goto ak
	}
	bc = R
	bd = V
al:
	v = bc
	be = bd
	W = T
	X = U
am:
	cB = m.G1
	if cB == 0 {
		goto an
	}
	Y = be
ao:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(e == 5) != 0 {
		goto ap
	}
aq:
	cG = m.G1
	if cG == 0 {
		q = Y
		goto b
	}
	f = v
	at = Y
	Z = W
	aa = X
c:
	cH = m.G1
	if cH == 0 {
		goto ar
	}
	ab = at
as:
	cN = m.G1
	if cN == 0 {
		goto at
	}
	ac = ab
au:
	cP = m.G1
	if cP == 0 {
		goto av
	}
	ad = b
	ae = ac
aw:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 6) != 0 {
		goto ax
	}
ay:
	cS = m.G1
	if cS == 0 {
		q = ae
		goto b
	}
	B = ad
	bh = ae
az:
	cT = m.G1
	if cT == 0 {
		goto aA
	}
	av = f
	aw = bh
aB:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 7) != 0 {
		goto aC
	}
	ax = aw
aD:
	c0 = m.G1
	if c0 == 0 {
		q = ax
		goto b
	}
	bl = B
	bm = ax
aE:
	c1 = m.G1
	if c1 == 0 {
		goto aF
	}
aG:
	bn = bm
aH:
	c3 = m.G1
	if c3 != 0 {
		goto aI
	}
	bo = 16
aJ:
	q = bo
b:
	c4 = m.G1
	if c4 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+16))
	by = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b = bu
	ay = bv
	az = bz
	C = bw
	aA = bx
	x = by
	goto e
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = l
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 24
	m.StepsLeft = c
	return 0
f:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	e = bG
	goto g
h:
	bI = m.G0
	aB = bI - 32
	m.G0 = aB
	aC = int32(*(*int8)(unsafe.Add(a, uint32(b)+68)))
	D = base.B2i32(aC < 0)
	n = aC
	d = aB
	goto i
j:
	if D != 0 {
		aV = D
		aq = n
		aW = C
		J = x
		goto I
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if n == 0 {
		v = aD
		be = n
		W = C
		X = x
		goto am
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+28)))
	o = aE
	E = base.B2i32(bK&32 == 0)
	goto k
l:
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+144))
	*(*int32)(unsafe.Add(a, uint32(y)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aF
	bM = *(*int32)(unsafe.Add(a, uint32(y)+128))
	aG = bM - 1
	*(*int32)(unsafe.Add(a, uint32(y)+128)) = aG
	aJ = aG
	af = n
	ag = y
	ah = aF
	goto q
m:
	m.StepsLeft = c - 1
	Fn1719(m, o)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = b
		h = o
		i = n
		j = E
		k = x
		l = 0
		goto a
	}
	goto n
o:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	aI = bQ
	goto p
r:
	ai = af - 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(ai)
	aj = ai
	F = base.B2i32(ai&255 == 0)
	goto s
t:
	if F != 0 {
		aT = aj
		an = F
		ao = ag
		ap = ah
		goto G
	}
	G = b + 120
	goto u
w:
	bU = *(*int32)(unsafe.Add(a, uint32(G+base.I32_extend8_s(z)<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+28)))
	p = aM
	H = base.B2i32(bV&32 == 0)
	goto x
y:
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(A)+144))
	*(*int32)(unsafe.Add(a, uint32(A)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(A)+128))
	aN = bY - 1
	*(*int32)(unsafe.Add(a, uint32(A)+128)) = aN
	ak = z
	aQ = aN
	al = A
	goto D
z:
	m.StepsLeft = c - 1
	Fn1719(m, p)
	a = m.M
	c = m.StepsLeft
	aO = 1
	b0 = m.G1
	if b0 == aO {
		g = b
		h = z
		i = p
		j = H
		k = G
		l = aO
		goto a
	}
	goto A
B:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	aP = b2
	goto C
E:
	I = ak - 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(I)
	am = I & 255
	if am != 0 {
		z = I
		aK = am
		aL = al
		goto v
	}
	aR = I
	aS = am
	goto F
H:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	f = aU
	at = an
	Z = ao
	aa = ap
	goto c
J:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aX != 0 {
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		K = aX
		L = aY
		N = base.B2i32(uint32(aY) < 3)
		goto K
	}
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b6)
	bn = aq
	goto aH
L:
	if N != 0 {
		R = K
		a8 = L
		a9 = N
		goto af
	}
	if L != 4 {
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
		t = aZ
		u = base.B2i32(aZ == 0)
		goto M
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = b8
	goto b
N:
	if u != 0 {
		a6 = K
		a7 = u
		goto ac
	}
	ca = *(*int32)(unsafe.Add(a, _consts[12]))
	O = base.B2i32(ca == 0)
	goto O
P:
	if O != 0 {
		a4 = O
		as = u
		goto V
	}
	cc = *(*int32)(unsafe.Add(a, _consts[13]))
	P = cc
	goto Q
R:
	m.StepsLeft = c - 1
	ce = m.T0[P].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	c = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		g = b
		h = P
		i = t
		j = u
		k = J
		l = 2
		goto a
	}
	ar = ce
	goto S
T:
	ch = 18699368
	a0 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = a0 - ar
	ci = 18699404
	cj = *(*int32)(unsafe.Add(a, _consts[15]))
	a1 = cj - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = a1
	a2 = a1
	a3 = a0
	goto U
W:
	cl = *(*int32)(unsafe.Add(a, _consts[16]))
	Q = cl
	goto X
Y:
	m.StepsLeft = c - 1
	m.T0[Q].(func(*base.Module, int32))(m, t)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		g = b
		h = Q
		i = t
		j = as
		k = J
		l = 3
		goto a
	}
	goto Z
aa:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a5 = cp
	goto ab
ad:
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cr)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto ae
ag:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = cu
	T = b + 116
	U = ct
	goto ah
ai:
	m.StepsLeft = c - 1
	cw = Fn2095(m, S, R, T, U)
	a = m.M
	c = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		g = b
		h = R
		i = S
		j = T
		k = U
		l = 4
		goto a
	}
	V = cw
	goto aj
ak:
	if V == 0 {
		cA = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(cA)
		ba = *(*int32)(unsafe.Add(a, uint32(b)+116))
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+1)))
		*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(bb)
		bc = ba
		bd = bb
		goto al
	}
	cz = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cz)
	q = V
	goto b
an:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if cC != 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 79781
	*(*int32)(unsafe.Add(a, uint32(d))) = 16838181
	Y = 11
	goto ao
aL:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cD = base.B2i32(bf == base.B2i32(bg == 0))
	if bf == base.B2i32(bg == 0) {
		f = v
		at = cD
		Z = W
		aa = X
		goto c
	}
	goto aM
ap:
	m.StepsLeft = c - 1
	Fn1658(m, 11, 16913046, d)
	a = m.M
	c = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		g = b
		h = v
		i = Y
		j = W
		k = X
		l = 5
		goto a
	}
	goto aq
ar:
	au = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(au)
	*(*uint16)(unsafe.Add(a, uint32(b)+70)) = uint16(au)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	cJ = cI & 241
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cJ)
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	if cK == 0 {
		cM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
		ab = cM
		goto as
	}
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cL)
	q = au
	goto b
at:
	if ab != 0 {
		bl = b
		bm = ab
		goto aE
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = base.B2i32(cO == 1)
	goto au
av:
	if ac != 0 {
		B = b
		bh = ac
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 79793
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16838181
	ad = d + 16
	ae = 11
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn1658(m, 11, 16913046, ad)
	a = m.M
	c = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = ad
		h = f
		i = ae
		j = Z
		k = aa
		l = 6
		goto a
	}
	goto ay
aA:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(cU+cV)+8))
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(cW)
	bj = 16711935
	bk = base.I32_rotr(bi&bj, int32(8))
	av = bk | base.I32_rotr(bi, int32(24))&bj
	aw = bk
	goto aB
aC:
	m.StepsLeft = c - 1
	cY = Fn2088(m, B, av)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		g = B
		h = av
		i = aw
		j = Z
		k = aa
		l = 7
		goto a
	}
	ax = cY
	goto aD
aF:
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(c2)
	goto aG
aI:
	bo = bn
	goto aJ
aK:
	m.G0 = d + 32
	m.StepsLeft = c
	return q
}
func Fn2234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, dj, dk, dl, dm, dn, f, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, dD, e, d, aQ, i, j, bn, cd, v, ce int32
	var aj, cf, ak, w, al, z, x, dE, dF, dG, dH, dI, dJ, dK, A, dL int32
	var dM, cg, ch, aR, c, g, dN, ci, am, at, dO, dP, au, dQ, cj, dR int32
	var dS, s, dT, ck, bo, dU, aS, dV, dW, bp, aT, bq, br, cl, aU, aV int32
	var aW, aX, aY, dX, cm, dY, dZ, bs, cn, bt, bu, bv, d0, aZ, co, cp int32
	var cq, cr, cs, ct, an, a0, cu, cv, cw, av, cx, aw, a1, d1, cy, cz int32
	var a2, d2, cA, ax, cB, bw, B, ay, a3, d3, bx, cC, d4, by, d5, d6 int32
	var bz, az, cD, aA, a4, cE, cF, cG, bA, d7, cH, cI, a5, d8, cJ, cK int32
	var cL, cM, d9, ea, bB, bC, bD, cN, eb, ec, cO, cP, cQ, cR, a6, cS int32
	var ed, ee, bE, bF, bG, cT, ef, eg, cU, cV, O, eh, a7, a8, bH, bI int32
	var bJ, bK, bL, bM, ei, ej, ao, aB, ap, aq, ar, ek, a9, cW, cX, cY int32
	var el, cZ, t, P, o, k, p, u, n, q, r, em, en, eo, c0, ep int32
	var bN, c1, ba, eq, c2, bO, bb, er, bP, aC, es, bQ, bR, Q, aD, R int32
	var bc, et, eu, bd, ev, be, bS, ew, c3, bT, c4, c5, bU, c6, bV, bf int32
	var bg, bh, bi, bj, bk, ex, ey, ez, C, y, D, E, F, G, H, I int32
	var J, K, L, N, eA, eB, eC, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, eD, eE, c7, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, eF, eG, bl, eH, eI, eJ, b8, b9, ca, c8, cb, c9, da, db int32
	var dc, dd, cc, de, df, dg, dh, di, eK, as, eL, bm, eM, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, eN, eO int32
	var eP, eQ, eR, eS, h, eT, eU, eV int32
	l = 0
	dj = m.G1
	if dj == 2 {
		goto p
	}
	e = l0
	d = l1
	aQ = l2
	i = l3
	j = l4
	bn = l
	cd = l
	v = l
	ce = l
	aj = l
	cf = l
	ak = l
	w = l
	al = l
	z = l
	x = l
q:
	dE = m.G1
	if dE == 2 {
		goto r
	}
	A = l
s:
	dL = m.G1
	if dL == 0 {
		goto t
	}
	aR = cd
	c = ce
	g = cf
u:
	dN = m.G1
	if dN == 0 {
		goto v
	}
	am = bn
	at = aR
w:
	dO = m.G1
	if dO == 0 {
		goto x
	}
	au = aQ
y:
	dQ = m.G1
	cj = 0
	if base.B2i32(dQ == cj)|base.B2i32(A == cj) != 0 {
		goto z
	}
A:
	dS = m.G1
	if dS == 0 {
		bW = au
		bX = i
		bY = j
		bZ = am
		b0 = at
		b1 = v
		b2 = aj
		b3 = ak
		b4 = w
		b5 = al
		b6 = z
		b7 = x
		goto h
	}
	s = au
B:
	dT = m.G1
	if dT == 0 {
		goto C
	}
	bo = at
D:
	dU = m.G1
	if dU == 0 {
		goto E
	}
	aU = am
	aV = bo
	aW = aj
	aX = ak
	aY = al
F:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(A == 1) != 0 {
		goto G
	}
H:
	dZ = m.G1
	if dZ == 0 {
		t = aU
		P = aV
		o = v
		k = aW
		p = aX
		u = w
		n = aY
		q = z
		r = x
		goto i
	}
	bs = aU
	cn = aV
	bt = aW
	bu = aX
	bv = aY
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	cq = cn
	cr = bt
	cs = w
	ct = bv
	an = z
	a0 = x
K:
	cu = bs
	cv = cq
	cw = v
	av = cr
	cx = bu
	aw = cs
	a1 = ct
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = m.G1
	if d1 == 0 {
		goto M
	}
	bw = cu
	B = cv
	ay = cw
	a3 = cx
N:
	d3 = m.G1
	if d3 == 0 {
		goto O
	}
	bI = bw
	bJ = B
	bK = av
	bL = a3
	bM = a1
P:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(A == 2) != 0 {
		goto Q
	}
R:
	ao = bI
	aB = bJ
	ap = bK
	aq = bL
	ar = bM
c:
	ek = m.G1
	if ek == 0 {
		goto S
	}
	cX = aB
	cY = aw
T:
	el = m.G1
	if el != 0 {
		goto U
	}
	cZ = base.B2i32(an == 1)
V:
	t = cZ
	P = cX
	o = ay
	k = ap
	p = aq
	u = cY
	n = ar
	q = an
	r = a0
i:
	em = m.G1
	if em == 0 {
		goto W
	}
	bf = s
	bg = i
	bh = j
	bi = t
	bj = P
	bk = u
X:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(A == 3) != 0 {
		goto Y
	}
Z:
	ez = m.G1
	if ez == 0 {
		aE = bf
		aF = bg
		aG = bh
		aH = bi
		aI = bj
		aJ = o
		aK = k
		aL = p
		aM = bk
		aN = n
		aO = q
		aP = r
		goto e
	}
	C = bf
	y = bg
	D = bh
	E = bi
	F = bj
	G = o
	H = k
	I = p
	J = bk
	K = n
	L = q
	N = r
b:
	eA = m.G1
	if eA|y == 0 {
		b8 = e
		b9 = d
		ca = C
		c8 = y
		cb = D
		c9 = E
		da = F
		db = G
		dc = c
		dd = H
		cc = g
		de = I
		df = J
		dg = K
		dh = L
		di = N
		goto aa
	}
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(A == 4) != 0 {
		goto ab
	}
ac:
	bW = C
	bX = y
	bY = D
	bZ = E
	b0 = F
	b1 = G
	b2 = H
	b3 = I
	b4 = J
	b5 = K
	b6 = L
	b7 = N
h:
	eD = m.G1
	if eD == 0 {
		goto ad
	}
	c7 = bW
ae:
	aE = c7
	aF = bX
	aG = bY
	aH = bZ
	aI = b0
	aJ = b1
	aK = b2
	aL = b3
	aM = b4
	aN = b5
	aO = b6
	aP = b7
e:
	eF = m.G1
	if eF == 0 {
		goto af
	}
	bl = e
ag:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(A == 5) != 0 {
		goto ah
	}
ai:
	eJ = m.G1
	if eJ == 0 {
		bm = g
		goto f
	}
	b8 = bl
	b9 = d
	ca = aE
	c8 = aF
	cb = aG
	c9 = aH
	da = aI
	db = aJ
	dc = c
	dd = aK
	cc = g
	de = aL
	df = aM
	dg = aN
	dh = aO
	di = aP
aa:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(A == 6) != 0 {
		goto aj
	}
ak:
	bm = cc
f:
	eM = m.G1
	if eM == 0 {
		goto al
	}
am:
	m.StepsLeft = b
	return
p:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + -64
	dn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	du = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(f)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(f)+44))
	dA = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(f)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(f)+56))
	dD = *(*int32)(unsafe.Add(a, uint32(f)+60))
	e = do
	d = dp
	aQ = dq
	i = dr
	j = ds
	bn = dt
	cd = du
	v = dD
	ce = dv
	aj = dw
	cf = dx
	ak = dy
	w = dz
	al = dA
	z = dB
	x = dC
	goto q
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = ai
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = Z
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - -64
	m.StepsLeft = b
	return
r:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	A = dK
	goto s
t:
	dM = m.G0
	cg = dM - 32
	m.G0 = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+268))
	aR = base.B2i32(ch == 0)
	c = ch
	g = cg
	goto u
v:
	if aR != 0 {
		bW = aQ
		bX = i
		bY = j
		bZ = bn
		b0 = aR
		b1 = v
		b2 = aj
		b3 = ak
		b4 = w
		b5 = al
		b6 = z
		b7 = x
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = ci
	at = base.B2i32(ci&4 == 0)
	goto w
x:
	if at != 0 {
		s = aQ
		goto B
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dP
	au = g + 16
	goto y
z:
	m.StepsLeft = b - 1
	Fn1725(m, e, 16780456, au)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		S = e
		T = d
		U = au
		V = i
		W = j
		X = am
		Y = at
		Z = v
		aa = c
		ab = aj
		ac = g
		ad = ak
		ae = w
		af = al
		ag = z
		ah = x
		ai = 0
		goto a
	}
	goto A
C:
	ck = am | 4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ck
	bo = ck
	goto D
E:
	if d != 0 {
		bs = am
		cn = bo
		bt = aj
		bu = ak
		bv = al
		goto I
	}
	aS = 1
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	bp = dW - aS
	aT = dV + bp*12
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+10)))
	br = bq | aS
	*(*uint16)(unsafe.Add(a, uint32(aT)+10)) = uint16(br)
	cl = base.B2i32(bq&96 == 0)
	if bq&96 == 0 {
		t = aS
		P = cl
		o = v
		k = aT
		p = br
		u = w
		n = bp
		q = z
		r = x
		goto i
	}
	aU = aS
	aV = cl
	aW = aT
	aX = br
	aY = bp
	goto F
G:
	m.StepsLeft = b - 1
	Fn1725(m, e, 16913909, 0)
	a = m.M
	b = m.StepsLeft
	cm = 1
	dY = m.G1
	if dY == cm {
		S = e
		T = d
		U = s
		V = i
		W = j
		X = aU
		Y = aV
		Z = v
		aa = c
		ab = aW
		ac = g
		ad = aX
		ae = w
		af = aY
		ag = z
		ah = x
		ai = cm
		goto a
	}
	goto H
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	co = base.B2i32(aZ <= 0)
	if aZ <= 0 {
		C = s
		y = i
		D = j
		E = bs
		F = co
		G = v
		H = bt
		I = bu
		J = w
		K = bv
		L = aZ
		N = x
		goto b
	}
	cp = 0
	cq = co
	cr = cp
	cs = cp
	ct = -1
	an = aZ
	a0 = d + 8
	goto K
M:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, uint32(a0+aw<<4)))
	if cz == cy {
		ax = cy
		goto j
	}
	a2 = cz
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+5)))
	if d2&32 == 0 {
		ax = a2
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if cA != 0 {
		a2 = cA
		goto an
	}
	ax = 0
j:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bw = cB
	B = ax
	ay = cB - 114
	a3 = ax
	goto N
O:
	switch ay {
	case 0:
		goto ao
	default:
		bz = bw
		az = a3
	case 4:
		by = a3
		goto k
	}
ap:
	cD = base.B2i32(bz&255 != 60)
	if bz&255 != 60 {
		ao = cD
		aB = B
		ap = av
		aq = az
		ar = a1
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a4 = 0
	if aA == a4 {
		a5 = a4
		goto l
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if cE == 0 {
		a5 = a4
		goto l
	}
	cF = cE
	cG = a4
	bA = aA + 1
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(cF&255)+uint32(_consts[26]))))
	cH = d7 + cG
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if cI != 0 {
		cF = cI
		cG = cH
		bA = bA + 1
		goto aq
	}
	a5 = cH
l:
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	cJ = a5 & 255
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c+a5&15)+64)))
	cM = cK + cL*12
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+7)))
	if cJ != d9 {
		goto m
	}
	ea = *(*int32)(unsafe.Add(a, uint32(cM)))
	bB = ea
	bC = aA
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if bD == cN {
		goto as
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[26]))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[26]))))
	if eb != ec {
		goto m
	}
at:
	cO = 1
	bB = bB + cO
	bC = bC + cO
	goto ar
k:
	d5 = 60
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(d5)
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bz = d6
	az = by
	goto ap
ao:
	bx = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	d4 = base.B2i32(cC != 118)
	if cC != 118 {
		ao = d4
		aB = B
		ap = av
		aq = bx
		ar = a1
		goto c
	}
	by = bx
	goto k
au:
	if O < 0 {
		ao = cD
		aB = B
		ap = av
		aq = az
		ar = O
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = eh + O*12
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+10)))
	bH = a8 | 1
	*(*uint16)(unsafe.Add(a, uint32(a7)+10)) = uint16(bH)
	if a8&96 == 0 {
		ao = a8
		aB = bH
		ap = a7
		aq = az
		ar = O
		goto c
	}
	bI = a8
	bJ = bH
	bK = a7
	bL = az
	bM = O
	goto P
g:
	goto au
m:
	cP = 1
	cQ = base.I32_extend16_s(d8)
	if cQ <= cP {
		goto av
	}
	cR = cQ
aw:
	a6 = 0
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = cK + a6*12
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+7)))
	if ed != cJ {
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(cS)))
	bE = ee
	bF = aA
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if bG == cT {
		goto az
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[26]))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[26]))))
	if ef != eg {
		goto n
	}
aA:
	cU = 1
	bE = bE + cU
	bF = bF + cU
	goto ay
as:
	if bD != 0 {
		goto at
	}
	O = cL
	goto g
av:
	cR = cP
	goto aw
aB:
	O = -1
	goto g
n:
	cV = a6 + 1
	if cV != cR {
		a6 = cV
		goto ax
	}
	goto aB
az:
	if bG != 0 {
		goto aA
	}
	O = a6
	goto g
Q:
	m.StepsLeft = b - 1
	Fn1725(m, e, 16913909, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		S = e
		T = d
		U = s
		V = i
		W = j
		X = bI
		Y = bJ
		Z = ay
		aa = c
		ab = bK
		ac = g
		ad = bL
		ae = aw
		af = bM
		ag = an
		ah = a0
		ai = 2
		goto a
	}
	goto R
S:
	a9 = aw + 1
	cW = base.B2i32(an != a9)
	if an != a9 {
		cu = ao
		cv = cW
		cw = ay
		av = ap
		cx = aq
		aw = a9
		a1 = ar
		goto L
	}
	cX = cW
	cY = a9
	goto T
U:
	cZ = ao
	goto V
W:
	if t == 0 {
		C = s
		y = i
		D = j
		E = t
		F = P
		G = o
		H = k
		I = p
		J = u
		K = n
		L = q
		N = r
		goto b
	}
	if k == 0 {
		C = s
		y = i
		D = j
		E = t
		F = P
		G = o
		H = k
		I = p
		J = u
		K = n
		L = q
		N = r
		goto b
	}
	if j == 1 {
		C = s
		y = i
		D = j
		E = t
		F = P
		G = o
		H = k
		I = p
		J = u
		K = n
		L = q
		N = r
		goto b
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if en&-16 != 64 {
		C = s
		y = i
		D = j
		E = t
		F = P
		G = o
		H = k
		I = p
		J = u
		K = n
		L = q
		N = r
		goto b
	}
	eo = base.B2i32(d == 0)
	if d == 0 {
		Q = eo
		aD = t
		R = u
		goto d
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+242)))
	ep = base.B2i32(uint32(c0) < 2)
	if uint32(c0) < 2 {
		Q = ep
		aD = t
		R = u
		goto d
	}
	bN = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c1 == bN {
		bO = bN
		goto o
	}
	ba = c1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+5)))
	if eq&32 == 0 {
		goto aD
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if c2 != 0 {
		ba = c2
		goto aC
	}
	bO = bN
o:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+300))
	er = base.B2i32(bb == 0)
	if bb == 0 {
		Q = er
		aD = bb
		R = u
		goto d
	}
	bP = c + 32
	aC = bb
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(aC)))
	bQ = base.B2i32(bO != es)
	if bQ == 0 {
		goto aF
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if bR != 0 {
		aC = bR
		goto aE
	}
	Q = bQ
	aD = bR
	R = bP
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(n)
	bc = i << 3
	et = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bc | et
	if d == 0 {
		bm = g
		goto f
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*uint8)(unsafe.Add(a, uint32(e)+240)) = uint8(eu)
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	ev = base.B2i32(bd <= 0)
	if bd <= 0 {
		aE = ev
		aF = bc
		aG = Q
		aH = aD
		aI = bd
		aJ = o
		aK = k
		aL = p
		aM = R
		aN = n
		aO = q
		aP = r
		goto e
	}
	be = d + 16
	bS = bd
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(be+1))))
	if ew&32 == 0 {
		goto aH
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if bU == 3 {
		goto aI
	}
	c6 = 16916252
aJ:
	if bU != 0 {
		goto aK
	}
	bV = 16916165
aL:
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	bf = bV
	bg = bc
	bh = Q
	bi = bU
	bj = bS
	bk = R
	goto X
aD:
	bO = ba
	goto o
aF:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bP
	Q = bQ
	aD = aC
	R = bP
	goto d
aH:
	c3 = be + 16
	bT = bS - 1
	c4 = 0
	c5 = base.B2i32(bT == c4)
	if c5 == c4 {
		be = c3
		bS = bT
		goto aG
	}
	aE = c5
	aF = bc
	aG = Q
	aH = c3
	aI = bT
	aJ = o
	aK = k
	aL = p
	aM = R
	aN = n
	aO = q
	aP = r
	goto e
aI:
	c6 = 16916165
	goto aJ
aK:
	bV = c6
	goto aL
Y:
	m.StepsLeft = b - 1
	Fn1725(m, e, 16815042, g)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		S = e
		T = d
		U = bf
		V = bg
		W = bh
		X = bi
		Y = bj
		Z = o
		aa = c
		ab = k
		ac = g
		ad = p
		ae = bk
		af = n
		ag = q
		ah = r
		ai = 3
		goto a
	}
	goto Z
ab:
	m.StepsLeft = b - 1
	Fn1725(m, e, 16913961, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		S = e
		T = d
		U = C
		V = y
		W = D
		X = E
		Y = F
		Z = G
		aa = c
		ab = H
		ac = g
		ad = I
		ae = J
		af = K
		ag = L
		ah = N
		ai = 4
		goto a
	}
	goto ac
ad:
	eE = base.B2i32(d == 0)
	if d == 0 {
		bm = g
		goto f
	}
	c7 = eE
	goto ae
af:
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = eG
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1864(m, bl, d)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		S = bl
		T = d
		U = aE
		V = aF
		W = aG
		X = aH
		Y = aI
		Z = aJ
		aa = c
		ab = aK
		ac = g
		ad = aL
		ae = aM
		af = aN
		ag = aO
		ah = aP
		ai = 5
		goto a
	}
	goto ai
aj:
	as = 0
	m.StepsLeft = b - 1
	Fn2235(m, b8, as, as, as, b9, ca, as, as, cb, as, 2)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		S = b8
		T = b9
		U = ca
		V = c8
		W = cb
		X = c9
		Y = da
		Z = db
		aa = dc
		ab = dd
		ac = cc
		ad = de
		ae = df
		af = dg
		ag = dh
		ah = di
		ai = 6
		goto a
	}
	goto ak
al:
	m.G0 = bm + 32
	goto am
}
func Fn2244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, aZ, a0, a1, a2, a3, f, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, e, E, w, aa, ab, ac, ad, i, ae, az, af, aA int32
	var F, bh, bi, bj, bk, bl, bm, bn, j, bo, bp, aB, bq, N, G, br int32
	var aC, bs, bt, g, aD, bu, b, bv, bw, O, bx, by, aE, bz, d, bA int32
	var aF, bB, bC, bD, P, bE, aG, bF, bG, bH, bI, bJ, ag, bK, bL, bM int32
	var Q, H, ah, bN, bO, bP, bQ, bR, bS, bT, ai, bU, aH, bV, bW, l int32
	var bX, bY, aI, bZ, b0, b1, b2, aJ, aK, b3, b4, b5, b6, b7, b8, aj int32
	var b9, ca, cb, ak, cc, aL, al, x, cd, ce, cf, cg, am, an, ch, aM int32
	var I, J, ci, aN, cj, ck, cl, ao, cm, R, cn, co, S, cp, cq, T int32
	var cr, cs, ct, A, cu, cv, cw, U, y, cx, cy, cz, v, cA, cB, V int32
	var cC, cD, cE, ap, cF, cG, cH, aq, cI, cJ, cK, ar, cL, aO, as, at int32
	var cM, cN, W, cO, cP, cQ, aP, X, Y, Z, cR, au, k, av, cS, K int32
	var B, L, cT, aQ, aR, cU, aw, ax, cV, ay, cW, cX, cY, aS, aT, cZ int32
	var n, o, p, q, r, s, t, u, c0, c1, c2, c3, c4, c5, h, c6 int32
	var c7, c8 int32
	var C, aU, aV, aW, aX, z, aY int64
	_, _ = cG, cJ
	D = 0
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	e = l0
	E = l1
	w = l2
	aa = l3
	ab = l4
	ac = l5
	ad = l6
	i = l7
	ae = l8
	az = D
	af = D
	aA = D
	F = D
i:
	bh = m.G1
	if bh == 2 {
		goto j
	}
	j = D
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	N = az
	G = aA
m:
	br = m.G1
	aC = 0
	if base.B2i32(br == aC)|base.B2i32(j == aC) != 0 {
		goto n
	}
	g = af
o:
	if g != 0 {
		goto p
	}
	aD = G + 12
q:
	bu = m.G1
	if bu != 0 {
		goto r
	}
	b = aD
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	O = E
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	d = O
w:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	P = F
y:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	aL = d
A:
	al = aL
	x = P
B:
	cd = m.G1
	if cd == 0 {
		goto C
	}
	an = al
D:
	ch = m.G1
	if ch == 0 {
		goto E
	}
	I = an
	J = w
F:
	ci = m.G1
	if I != 0 {
		goto G
	}
	aN = 1
H:
	if aN != 0 {
		goto I
	}
	R = J
J:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	S = I
L:
	cp = m.G1
	if cp == 0 {
		goto M
	}
	T = S
N:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(j == 4) != 0 {
		goto O
	}
	A = T
P:
	cu = m.G1
	if cu == 0 {
		goto Q
	}
	U = R
	y = i
R:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
	v = A
T:
	cA = m.G1
	if cA == 0 {
		goto U
	}
	V = U
V:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(j == 6) != 0 {
		goto W
	}
	ap = V
X:
	cF = m.G1
	if cF == 0 {
		goto Y
	}
	aO = v
	as = ap
	at = y
Z:
	cM = m.G1
	if cM == 0 {
		goto aa
	}
	W = aO
ab:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(j == 7) != 0 {
		goto ac
	}
	aP = as
ad:
	X = W
	Y = aP
	Z = at
ae:
	cR = m.G1
	if cR == 0 {
		goto af
	}
	au = X
	k = Y
	av = Z
e:
	cS = m.G1
	if cS == 0 {
		goto ag
	}
ah:
	K = au
	B = k
	L = av
b:
	cT = m.G1
	if cT == 0 {
		goto ai
	}
	aw = e
	ax = K
aj:
	cV = m.G1
	if cV == 0 {
		goto ak
	}
	ay = ax
al:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(j == 8) != 0 {
		goto am
	}
an:
	cY = m.G1
	if cY != 0 {
		goto ao
	}
	aS = 0
ap:
	aT = aS
aq:
	cZ = m.G1
	if cZ == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 52
	a3 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+40))
	be = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = a4
	E = bg
	w = a5
	aa = a6
	ab = a7
	ac = a8
	ad = a9
	i = ba
	ae = bb
	az = bc
	af = bd
	aA = be
	F = bf
	goto i
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = u
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = t
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 52
	m.StepsLeft = c
	return 0
j:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	j = bn
	goto k
l:
	bp = m.G0
	aB = bp - 80
	m.G0 = aB
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	N = bq
	G = aB
	goto m
n:
	m.StepsLeft = c - 1
	bs = Fn1684(m, N, 68)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		n = e
		o = E
		p = w
		q = i
		r = N
		s = af
		t = F
		u = 0
		goto a
	}
	g = bs
	goto o
p:
	aD = g
	goto q
r:
	b = N
	goto s
t:
	if E != 0 {
		al = E
		x = F
		goto B
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	O = bw
	goto u
v:
	m.StepsLeft = c - 1
	by = Fn1684(m, O, 53)
	a = m.M
	c = m.StepsLeft
	aE = 1
	bz = m.G1
	if bz == aE {
		n = e
		o = O
		p = w
		q = i
		r = b
		s = g
		t = F
		u = aE
		goto a
	}
	d = by
	goto w
x:
	if d != 0 {
		goto as
	}
at:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	P = bD
	goto y
as:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(d))) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aF
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(aF)
	bB = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(bB)
	bC = 180
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 52
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	goto at
z:
	aG = 0
	bF = m.G1
	if bF == 2 {
		goto au
	}
	Q = P
	H = d
	ah = aG
av:
	bN = m.G1
	if bN == 2 {
		goto aw
	}
	ai = aG
ax:
	bU = m.G1
	aH = 0
	if base.B2i32(bU == aH)|base.B2i32(ai == aH) != 0 {
		goto ay
	}
	l = ah
az:
	bX = m.G1
	if bX == 0 {
		goto aA
	}
aB:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(ai == 1) != 0 {
		goto aC
	}
aD:
	b0 = m.G1
	if b0 == 0 {
		goto aE
	}
aF:
	b1 = m.G1
	if b1 == 0 {
		goto aG
	}
f:
	b2 = m.G1
	if b2 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cc = m.G1
	if cc == 1 {
		n = e
		o = d
		p = w
		q = i
		r = b
		s = g
		t = P
		u = 2
		goto a
	}
	aL = ak
	goto A
au:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ag)))
	bL = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Q = bK
	H = bM
	ah = bL
	goto av
g:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aK
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = Q
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aJ
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	ak = 0
	goto c
aw:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ai = bT
	goto ax
ay:
	m.StepsLeft = c - 1
	bV = Fn1684(m, Q, 72)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		aJ = ah
		aK = 0
		goto g
	}
	l = bV
	goto az
aA:
	if l != 0 {
		goto aF
	}
	if H == 0 {
		goto f
	}
	goto aB
aC:
	m.StepsLeft = c - 1
	Fn1664(m, Q, H)
	a = m.M
	c = m.StepsLeft
	aI = 1
	bZ = m.G1
	if bZ == aI {
		aJ = l
		aK = aI
		goto g
	}
	goto aD
aE:
	ak = l
	goto c
aG:
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	goto f
aH:
	ak = l
	goto c
C:
	ce = 139
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	cf = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(cf)
	cg = *(*int32)(unsafe.Add(a, uint32(e)+100))
	am = cg + 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	an = am
	goto D
E:
	if w != 0 {
		K = an
		B = w
		L = i
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	I = base.B2i32(aM == 0)
	J = aM
	goto F
G:
	aN = ci
	goto H
I:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(j == 3) != 0 {
		goto aI
	}
	ao = J
aJ:
	cm = m.G1
	if cm == 0 {
		X = I
		Y = ao
		Z = i
		goto ae
	}
	R = ao
	goto J
aI:
	m.StepsLeft = c - 1
	ck = Fn1684(m, J, 56)
	a = m.M
	c = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		n = e
		o = I
		p = J
		q = i
		r = b
		s = g
		t = x
		u = 3
		goto a
	}
	ao = ck
	goto aJ
K:
	co = *(*int32)(unsafe.Add(a, _consts[12]))
	S = base.B2i32(co == 0)
	goto L
M:
	if S != 0 {
		aO = S
		as = R
		at = i
		goto Z
	}
	cq = *(*int32)(unsafe.Add(a, _consts[27]))
	T = cq
	goto N
O:
	m.StepsLeft = c - 1
	cs = m.T0[T].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		n = e
		o = T
		p = R
		q = i
		r = b
		s = g
		t = x
		u = 4
		goto a
	}
	A = cs
	goto P
Q:
	cv = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(cv) <= 55 {
		goto aK
	}
aL:
	aU = *(*int64)(unsafe.Add(a, _consts[29]))
	if aU <= 0 {
		goto d
	}
	aV = base.I64_extend_i32_s(A)
	aW = int64(*(*uint32)(unsafe.Add(a, _consts[14])))
	if aU-aV <= aW {
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
d:
	cw = *(*int32)(unsafe.Add(a, _consts[31]))
	U = 0
	y = cw
	goto R
aK:
	*(*int32)(unsafe.Add(a, _consts[28])) = 56
	goto aL
aM:
	*(*int32)(unsafe.Add(a, _consts[30])) = 1
	aX = *(*int64)(unsafe.Add(a, _consts[32]))
	if aX == 0 {
		goto d
	}
	if aW < aX-aV {
		goto d
	}
	K = A
	B = 0
	L = i
	goto b
S:
	m.StepsLeft = c - 1
	cy = m.T0[y].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		n = e
		o = A
		p = U
		q = y
		r = b
		s = g
		t = x
		u = 5
		goto a
	}
	v = cy
	goto T
U:
	if v == 0 {
		K = v
		B = U
		L = y
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, _consts[13]))
	V = cB
	goto V
W:
	m.StepsLeft = c - 1
	cD = m.T0[V].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	c = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		n = e
		o = v
		p = V
		q = y
		r = b
		s = g
		t = x
		u = 6
		goto a
	}
	ap = cD
	goto X
Y:
	cG = 18699368
	cH = *(*int32)(unsafe.Add(a, _consts[14]))
	aq = cH + ap
	*(*int32)(unsafe.Add(a, _consts[14])) = aq
	cI = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(cI) < uint32(aq) {
		goto aN
	}
aO:
	cJ = 18699404
	cK = *(*int32)(unsafe.Add(a, _consts[15]))
	ar = cK + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = ar
	cL = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(cL) < uint32(ar) {
		goto aP
	}
aQ:
	au = v
	k = v
	av = y
	goto e
aN:
	*(*int32)(unsafe.Add(a, _consts[33])) = aq
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[34])) = ar
	goto aQ
aa:
	cN = *(*int32)(unsafe.Add(a, _consts[31]))
	W = cN
	goto ab
ac:
	m.StepsLeft = c - 1
	cP = m.T0[W].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	c = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		n = e
		o = W
		p = as
		q = at
		r = b
		s = g
		t = x
		u = 7
		goto a
	}
	aP = cP
	goto ad
af:
	if Y != 0 {
		au = X
		k = Y
		av = Z
		goto e
	}
	K = X
	B = 0
	L = Z
	goto b
ag:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(k))) = z
	goto ah
ai:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+83)))
	aw = aR
	ax = base.B2i32(cU == aQ)
	goto aj
ak:
	if ax != 0 {
		aT = g
		goto aq
	}
	ay = base.B2i32(b != G+12)
	goto al
am:
	m.StepsLeft = c - 1
	Fn2120(m, aw, b, ay)
	a = m.M
	c = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		n = aw
		o = ay
		p = B
		q = L
		r = b
		s = g
		t = x
		u = 8
		goto a
	}
	goto an
ao:
	aS = g
	goto ap
ar:
	m.G0 = G + 80
	m.StepsLeft = c
	return aT
}
func Fn2636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c0, c1, c2, c3, c4, c, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, dg, K, f, l, L, aN, bn, aO, aP, aQ, aR, aS, bo, dh int32
	var di, dj, dk, dl, dm, dn, n, do, dp, dq, ap, aT, dr, bp, bq, br int32
	var ad, bs, aq, bt, bu, ae, ds, bv, bw, o, ar, k, dt, aU, du, dv int32
	var dw, bx, dx, by, bz, aV, aW, aX, dy, bA, dz, dA, dB, dC, dD, bB int32
	var dE, dF, as, at, dG, dH, dI, dJ, dK, dL, dM, dN, bC, dO, dP, bD int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, bE, dY, dZ, d0, aY, d1, bF, af int32
	var S, d2, bG, au, av, N, d3, bH, aZ, bI, a0, d4, d5, bJ, bK, a1 int32
	var t, u, v, O, w, d6, aw, d7, d8, ax, d9, a2, ea, eb, bL, ec int32
	var p, ed, ee, ag, ef, bM, eg, eh, ei, ay, ej, bN, a3, ek, el, em int32
	var en, P, eo, ep, bO, az, aA, eq, bP, er, es, et, eu, ev, bQ, ew int32
	var ex, T, a4, ey, ez, eA, eB, eC, eD, eE, a5, eF, eG, bR, eH, ah int32
	var bS, bT, eI, bU, eJ, eK, eL, eM, eN, a6, eO, bV, eP, h, a7, eQ int32
	var eR, eS, eT, bW, eU, bX, a8, eV, bY, eW, eX, bZ, b0, ai, eY, b1 int32
	var b2, b3, b4, eZ, e0, e1, e2, e3, e4, b5, e5, e6, e7, e8, e9, b6 int32
	var U, fa, b7, aj, Q, b8, b9, ca, q, ak, fb, cb, cc, e, aB, r int32
	var fc, a9, fd, fe, ff, cd, fg, ce, cf, ba, bb, bc, fh, fi, fj, fk int32
	var fl, fm, cg, fn, fo, aC, aD, fp, fq, fr, fs, ft, fu, fv, fw, ch int32
	var fx, fy, ci, fz, fA, fB, fC, fD, fE, fF, fG, cj, fH, fI, fJ, bd int32
	var fK, be, fL, aE, ck, cl, cm, i, j, al, fM, cn, co, aF, aG, fN int32
	var cp, cq, fO, bf, bg, bh, bi, fP, cr, fQ, fR, cs, ct, bj, V, fS int32
	var fT, cu, cv, cw, cx, cy, cz, W, X, Y, Z, aa, fU, cA, bk, cB int32
	var cC, cD, cE, cF, cG, cH, cI, aH, cJ, fV, fW, fX, fY, x, y, z int32
	var A, B, C, D, E, F, G, fZ, f0, f1, f2, f3, f4, d, f5, f6 int32
	var f7 int32
	var cK, f8, f9, cL, bl, cM, am, cN, cO, aI, cP, cQ, cR, an, aJ, cS int64
	var cT, cU, H, bm, cV, R, ab, aK, cW, cX, ao, g, aL, cY, ac, aM int64
	var cZ, I, J int64
	s = 0
	cK = 0
	c0 = m.G1
	if c0 == 2 {
		goto n
	}
	K = l0
	f = l1
	l = l2
	L = l3
	aN = l4
	bn = s
	aO = s
	aP = s
	aQ = s
	aR = s
	aS = s
	bo = s
	cL = cK
	bl = cK
o:
	dh = m.G1
	if dh == 2 {
		goto p
	}
	n = s
q:
	do = m.G1
	if do == 0 {
		goto r
	}
	ap = bn
	aT = bo
s:
	dr = m.G1
	if dr == 0 {
		goto t
	}
	bp = ap
	bq = aP
	br = aS
	cM = cL
u:
	ad = bp
	bs = aO
	aq = bq
	bt = aQ
	bu = aR
	ae = br
	am = cM
	cN = bl
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = m.G1
	if ds == 0 {
		goto w
	}
	o = bs
	ar = bt
	k = bu
	aI = cN
x:
	dt = m.G1
	if dt == 0 {
		goto y
	}
	aU = ar
z:
	du = m.G1
	if du == 0 {
		goto A
	}
	aW = o
	aX = aU
B:
	dy = m.G1
	bA = 0
	if base.B2i32(dy == bA)|base.B2i32(n == bA) != 0 {
		goto C
	}
	bF = aX
D:
	af = aW
	S = bF
c:
	d2 = m.G1
	if d2 == 0 {
		goto E
	}
	bG = ae
	cQ = am
	cR = aI
F:
	au = af
	av = S
	N = bG
	an = cQ
	aJ = cR
G:
	d3 = m.G1
	if d3 == 0 {
		goto H
	}
	bI = ad
	a0 = aq
I:
	d4 = m.G1
	if d4 == 0 {
		goto J
	}
	bK = bI
	cT = an
	cU = aJ
K:
	a1 = bK
	t = au
	u = a0
	v = av
	O = k
	w = N
	H = cT
	bm = cU
h:
	d6 = m.G1
	if d6 == 0 {
		goto L
	}
	aw = a1
	R = bm
M:
	d7 = m.G1
	if d7 == 0 {
		goto N
	}
	ax = K
O:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(n == 1) != 0 {
		goto P
	}
	bL = ax
Q:
	ec = m.G1
	if ec == 0 {
		goto R
	}
	p = bL
S:
	ed = m.G1
	if ed == 0 {
		goto T
	}
	ag = aw
U:
	ef = m.G1
	if ag != 0 {
		goto V
	}
	bM = 1
W:
	if bM != 0 {
		goto X
	}
	a3 = ag
Y:
	ek = m.G1
	if ek != 0 {
		goto Z
	}
	ab = H + 1
aa:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(n == 3) != 0 {
		goto ab
	}
	P = O
ac:
	eo = m.G1
	if eo == 0 {
		goto ad
	}
	az = a3
	aA = P
	aK = ab
i:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(n == 4) != 0 {
		goto ae
	}
af:
	e9 = m.G1
	if e9 == 0 {
		goto ag
	}
	b6 = az
	U = aA
	cW = aK
ah:
	fa = m.G1
	if fa == 0 {
		goto ai
	}
	b7 = v
	cX = cW
	ao = R
aj:
	aj = f
	Q = l
	b8 = b6
	b9 = t
	ca = u
	q = b7
	ak = w
	g = cX
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = m.G1
	if fb == 0 {
		goto al
	}
	e = b8
	aB = b9
	r = ca
am:
	fc = m.G1
	if fc == 0 {
		goto an
	}
	a9 = aB
ao:
	fd = m.G1
	if fd == 0 {
		goto ap
	}
	bb = a9
	bc = r
aq:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(n == 5) != 0 {
		goto ar
	}
	be = bb
as:
	fL = m.G1
	if fL == 0 {
		goto at
	}
	cl = e
	cm = bc
au:
	i = cl
	j = be
	al = cm
d:
	fM = m.G1
	if fM == 0 {
		goto av
	}
	aF = al
	aG = ak
aw:
	fN = m.G1
	if fN == 0 {
		goto ax
	}
	bh = aF
	bi = aG
ay:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(n == 6) != 0 {
		goto az
	}
	cs = i
aA:
	ct = bh
	bj = bi
	V = cs
aB:
	fS = m.G1
	if fS == 0 {
		goto aC
	}
	cy = ct
	cz = q
	cY = g
aD:
	W = V
	X = j
	Y = cy
	Z = cz
	aa = bj
	ac = cY
e:
	fU = m.G1
	if fU == 0 {
		goto aE
	}
	cB = aj
	cC = Q
aF:
	cD = cB
	cE = cC
	cF = W
	cG = X
	cH = Y
	cI = Z
	aH = U
	cJ = aa
	aM = ac
	cZ = ao
aG:
	fV = m.G1
	if fV == 0 {
		goto aH
	}
aI:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(n == 7) != 0 {
		goto aJ
	}
j:
	m.StepsLeft = b
	return
n:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + -64
	c4 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	da = *(*int32)(unsafe.Add(a, uint32(c)+32))
	db = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	de = *(*int32)(unsafe.Add(a, uint32(c)+48))
	f9 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	df = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = c5
	f = dg
	l = c6
	L = c7
	aN = c8
	bn = c9
	aO = da
	aP = db
	aQ = dc
	aR = dd
	aS = de
	bo = df
	cL = f8
	bl = f9
	goto o
a:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = G
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aT
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - -64
	m.StepsLeft = b
	return
p:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	n = dn
	goto q
r:
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+20))
	ap = base.B2i32(0 < f)
	aT = dq
	goto s
t:
	if ap != 0 {
		bp = l
		bq = f
		br = 0
		cM = 0
		goto u
	}
	a1 = ap
	t = aO
	u = aP
	v = aQ
	O = aR
	w = aS
	H = 0
	bm = bl
	goto h
w:
	bv = *(*int32)(unsafe.Add(a, uint32(ad)))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+16)))
	cO = int64(1) << (uint(base.I64_extend_i32_u(bw)) % 64) & -6148914691236517206
	o = bw
	ar = base.B2i32(cO != 0)
	k = bv
	aI = cO
	goto x
y:
	if ar != 0 {
		au = o
		av = ar
		N = ae
		an = am
		aJ = aI
		goto G
	}
	aU = base.B2i32(o&2 == 0)
	goto z
A:
	if aU != 0 {
		goto aK
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if dv == 1 {
		dw = *(*int32)(unsafe.Add(a, uint32(k)+12))
		af = o
		S = dw
		goto c
	}
aK:
	if o&16 != 0 {
		goto aL
	}
	bz = 0
	aV = o & 1
	if aV != 0 {
		af = aV
		S = bz
		goto c
	}
	aW = aV
	aX = bz
	goto B
aL:
	bx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dx = base.B2i32(o&1024 == 0)
	if o&1024 == 0 {
		af = dx
		S = bx
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	af = by
	S = bx + by
	goto c
C:
	dz = m.G1
	if dz == 2 {
		goto aM
	}
	as = k
	at = 1
aN:
	dG = m.G1
	dH = m.G1
	if dH == 2 {
		goto aO
	}
	bC = 0
aP:
	if base.B2i32(dG == 0)|base.B2i32(bC == 0) != 0 {
		goto aQ
	}
	bD = at
aR:
	dQ = m.G1
	if dQ == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d1 = m.G1
	if d1 == 1 {
		x = K
		y = f
		z = l
		A = ad
		B = aW
		C = aq
		D = aX
		E = k
		F = ae
		I = am
		J = aI
		G = 0
		goto a
	}
	bF = aY
	goto D
aM:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 8
	dD = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(bB)))
	dF = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	as = dE
	at = dF
	goto aN
aT:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = as
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = at
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 8
	aY = 0
	goto f
aO:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bC = dN
	goto aP
aQ:
	m.StepsLeft = b - 1
	dO = Fn1677(m, as, at)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto aT
	}
	bD = dO
	goto aR
aS:
	if bD != 0 {
		dR = *(*int32)(unsafe.Add(a, uint32(as)+12))
		aY = dR
		goto f
	}
	aY = 0
	goto f
E:
	cP = base.I64_extend_i32_s(S)
	bG = ae + 1
	cQ = cP + am
	cR = cP
	goto F
H:
	bH = ad + 4
	aZ = aq - 1
	if aZ != 0 {
		ad = bH
		bs = au
		aq = aZ
		bt = av
		bu = k
		ae = N
		am = an
		cN = aJ
		goto v
	}
	bI = bH
	a0 = aZ
	goto I
J:
	d5 = base.B2i32(N < 2)
	if N < 2 {
		a1 = d5
		t = au
		u = a0
		v = av
		O = k
		w = N
		H = an
		bm = aJ
		goto h
	}
	bJ = N - 1
	cS = base.I64_extend_i32_s(L) * base.I64_extend_i32_u(bJ)
	bK = bJ
	cT = cS + an
	cU = cS
	goto K
L:
	cV = int64(*(*int32)(unsafe.Add(a, uint32(aT)+128)))
	aw = base.B2i32(H <= cV)
	R = cV
	goto M
N:
	if aw != 0 {
		p = K
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 18
	d8 = *(*int32)(unsafe.Add(a, uint32(K)))
	ax = d8
	goto O
P:
	a2 = 1
	m.StepsLeft = b - 1
	ea = Fn1729(m, ax, 16862758, -1, a2, 0)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == a2 {
		x = ax
		y = f
		z = l
		A = aw
		B = t
		C = u
		D = v
		E = O
		F = w
		I = H
		J = R
		G = a2
		goto a
	}
	bL = ea
	goto Q
R:
	m.StepsLeft = b
	return
T:
	ee = *(*int32)(unsafe.Add(a, _consts[35]))
	ag = ee
	goto U
V:
	bM = ef
	goto W
X:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(n == 2) != 0 {
		goto aU
	}
	ay = ag
aV:
	ej = m.G1
	if ay != 0 {
		goto aW
	}
	bN = 1
aX:
	if bN == 0 {
		az = ay
		aA = O
		aK = H
		goto i
	}
	a3 = ay
	goto Y
aU:
	m.StepsLeft = b - 1
	eh = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		x = p
		y = f
		z = l
		A = ag
		B = t
		C = u
		D = v
		E = O
		F = w
		I = H
		J = R
		G = 2
		goto a
	}
	ay = eh
	goto aV
aW:
	bN = ej
	goto aX
Z:
	ab = H
	goto aa
ab:
	m.StepsLeft = b - 1
	em = Fn1669(m, ab)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		x = p
		y = f
		z = l
		A = a3
		B = t
		C = u
		D = v
		E = O
		F = w
		I = ab
		J = R
		G = 3
		goto a
	}
	P = em
	goto ac
ad:
	ep = base.B2i32(P == 0)
	if P == 0 {
		az = ep
		aA = P
		aK = ab
		goto i
	}
	bO = base.B2i32(0 < f)
	if 0 < f {
		b6 = bO
		U = P
		cW = ab
		goto ah
	}
	cD = f
	cE = l
	cF = bO
	cG = t
	cH = u
	cI = v
	aH = P
	cJ = w
	aM = 0
	cZ = R
	goto aG
ae:
	bP = 0
	er = m.G1
	if er == 2 {
		goto aY
	}
	T = p
	a4 = bP
aZ:
	ey = m.G1
	if ey == 2 {
		goto a0
	}
	a5 = bP
a1:
	eF = m.G1
	eG = m.G1
	if eG != 0 {
		goto a2
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+17)))
	ah = bR
	bS = base.B2i32(eH&144 == 0)
a3:
	if bS != 0 {
		goto a4
	}
	bT = 1
a5:
	if bT != 0 {
		goto a6
	}
a7:
	eM = m.G1
	if eM == 0 {
		goto a8
	}
a9:
	a6 = ah
ba:
	eO = m.G1
	if eO == 0 {
		goto bb
	}
	h = T
	a7 = a6
bc:
	eQ = m.G1
	if eQ == 0 {
		goto bd
	}
	a8 = a7
be:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(a5 == 1) != 0 {
		goto bf
	}
bg:
	eX = m.G1
	if eX == 0 {
		goto bh
	}
b:
	e8 = m.G1
	if e8 == 1 {
		x = p
		y = f
		z = l
		A = az
		B = t
		C = u
		D = v
		E = aA
		F = w
		I = aK
		J = R
		G = 4
		goto a
	}
	goto af
aY:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 8
	ev = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ex = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	T = ew
	a4 = ex
	goto aZ
k:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = b4
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b2
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b3
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 8
	goto b
a0:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	a5 = eE
	goto a1
a2:
	ah = a4
	bS = a4
	goto a3
a4:
	bT = eF
	goto a5
a6:
	eI = m.G1
	bU = 0
	if base.B2i32(eI == bU)|base.B2i32(a5 == bU) != 0 {
		goto bi
	}
bj:
	eK = m.G1
	if eK == 0 {
		goto bk
	}
	goto a7
bi:
	m.StepsLeft = b - 1
	Fn1730(m, ah)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		b2 = T
		b3 = ah
		b4 = 0
		goto k
	}
	goto bj
bk:
	eL = *(*int32)(unsafe.Add(a, uint32(T)))
	a6 = eL
	goto ba
a8:
	eN = 1
	*(*uint16)(unsafe.Add(a, uint32(ah)+16)) = uint16(eN)
	goto a9
bb:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = 7
	bV = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+83)))
	h = bV
	a7 = eP
	goto bc
bd:
	if a7 != 0 {
		goto b
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+84)))
	if eR != 0 {
		goto b
	}
	eS = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+83)) = uint8(eS)
	eT = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if 0 < eT {
		goto bl
	}
bm:
	bW = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+332)) = uint16(bW)
	eU = *(*int32)(unsafe.Add(a, uint32(h)+328))
	*(*int32)(unsafe.Add(a, uint32(h)+328)) = eU + 1
	bX = *(*int32)(unsafe.Add(a, uint32(h)+288))
	if bX == bW {
		goto b
	}
	a8 = bX
	goto be
bl:
	*(*int32)(unsafe.Add(a, uint32(h)+320)) = 1
	goto bm
bf:
	m.StepsLeft = b - 1
	Fn1725(m, a8, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	bY = 1
	eW = m.G1
	if eW == bY {
		b2 = h
		b3 = a8
		b4 = bY
		goto k
	}
	goto bg
bh:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+288))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = 7
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+164))
	if b0 == 0 {
		goto b
	}
	ai = b0
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = 7
	eY = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = eY + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)+164))
	if b1 != 0 {
		ai = b1
		goto bn
	}
	goto b
ag:
	m.StepsLeft = b
	return
ai:
	b7 = 0
	cX = 0
	ao = base.I64_extend_i32_u(L)
	goto aj
al:
	cb = *(*int32)(unsafe.Add(a, uint32(Q)))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb)+16)))
	e = cb
	aB = base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(cc))%64)&-6148914691236517206 != 0)
	r = cc
	goto am
an:
	if aB != 0 {
		W = e
		X = aB
		Y = r
		Z = q
		aa = ak
		ac = g
		goto e
	}
	a9 = base.B2i32(r&2 == 0)
	goto ao
ap:
	if a9 != 0 {
		goto bo
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if fe == 1 {
		ff = *(*int32)(unsafe.Add(a, uint32(e)+12))
		i = e
		j = ff
		al = r
		goto d
	}
bo:
	if r&16 != 0 {
		goto bp
	}
	cf = 0
	ba = r & 1
	if ba != 0 {
		i = e
		j = cf
		al = ba
		goto d
	}
	bb = cf
	bc = ba
	goto aq
bp:
	cd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fg = base.B2i32(r&1024 == 0)
	if r&1024 == 0 {
		i = e
		j = cd
		al = fg
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	i = e
	j = cd + ce
	al = ce
	goto d
ar:
	fi = m.G1
	if fi == 2 {
		goto bq
	}
	aC = e
	aD = 1
br:
	fp = m.G1
	fq = m.G1
	if fq == 2 {
		goto bs
	}
	ch = 0
bt:
	if base.B2i32(fp == 0)|base.B2i32(ch == 0) != 0 {
		goto bu
	}
	ci = aD
bv:
	fz = m.G1
	if fz == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fK = m.G1
	if fK == 1 {
		x = p
		y = aj
		z = Q
		A = e
		B = bb
		C = bc
		D = q
		E = U
		F = ak
		I = g
		J = ao
		G = 5
		goto a
	}
	be = bd
	goto as
bq:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 8
	fm = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(cg)))
	fo = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	aC = fn
	aD = fo
	goto br
bx:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aC
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = aD
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 8
	bd = 0
	goto g
bs:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	ch = fw
	goto bt
bu:
	m.StepsLeft = b - 1
	fx = Fn1677(m, aC, aD)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto bx
	}
	ci = fx
	goto bv
bw:
	if ci != 0 {
		fA = *(*int32)(unsafe.Add(a, uint32(aC)+12))
		bd = fA
		goto g
	}
	bd = 0
	goto g
at:
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	ck = base.B2i32(aE == 0)
	if aE == 0 {
		W = aE
		X = be
		Y = ck
		Z = q
		aa = ak
		ac = g
		goto e
	}
	cl = aE
	cm = ck
	goto au
av:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	co = 514
	aF = cn
	aG = base.B2i32(cn&co != co)
	goto aw
ax:
	if aG != 0 {
		bf = aG
		goto l
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	cq = base.B2i32(cp != 1)
	if cp != 1 {
		bf = cq
		goto l
	}
	fO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ct = aF
	bj = cq
	V = fO
	goto aB
l:
	bg = aF & 1
	if bg != 0 {
		W = i
		X = j
		Y = bg
		Z = q
		aa = bf
		ac = g
		goto e
	}
	bh = bg
	bi = bf
	goto ay
az:
	cr = 1
	m.StepsLeft = b - 1
	fQ = Fn1677(m, i, cr)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == cr {
		x = p
		y = aj
		z = Q
		A = i
		B = j
		C = bh
		D = q
		E = U
		F = bi
		I = g
		J = ao
		G = 6
		goto a
	}
	cs = fQ
	goto aA
aC:
	fT = base.B2i32(V == 0)
	if V == 0 {
		W = V
		X = j
		Y = fT
		Z = q
		aa = bj
		ac = g
		goto e
	}
	if L <= 0 {
		aL = g
		goto m
	}
	if q == 0 {
		aL = g
		goto m
	}
	if L != 0 {
		goto by
	}
bz:
	aL = g + ao
m:
	cu = 0
	cv = base.B2i32(j == cu)
	if cv == cu {
		goto bA
	}
	cx = cv
bB:
	cy = cx
	cz = 1
	cY = base.I64_extend_i32_s(j) + aL
	goto aD
by:
	base.MemoryCopy(m, U+base.I32_wrap_i64(g), aN, L)
	goto bz
bA:
	cw = U + base.I32_wrap_i64(aL)
	base.MemoryCopy(m, cw, V, j)
	cx = cw
	goto bB
aE:
	cA = Q + 4
	bk = aj - 1
	if bk != 0 {
		aj = bk
		Q = cA
		b8 = W
		b9 = X
		ca = Y
		q = Z
		ak = aa
		g = ac
		goto ak
	}
	cB = bk
	cC = cA
	goto aF
aH:
	fW = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+base.I32_wrap_i64(aM)))) = uint8(fW)
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn1806(m, p, aH, aM, 1147, 16)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		x = p
		y = cD
		z = cE
		A = cF
		B = cG
		C = cH
		D = cI
		E = aH
		F = cJ
		I = aM
		J = cZ
		G = 7
		goto a
	}
	goto j
	goto j
}
func Fn2644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, dc, dd, de, df, dg, u, dh, di, dj, dk, dl, dm, af, bS, a6 int32
	var bT, bU, j, dn, do, dp, dq, dr, ds, dt, f, du, dv, A, bV, dw int32
	var bW, dx, bX, bY, dy, k, g, B, c, dz, ay, dA, bZ, az, a7, a8 int32
	var a9, dB, b0, dC, L, N, dD, ag, dE, b1, dF, dG, dH, dI, dJ, aA int32
	var dK, dL, dM, dN, ba, bb, aB, b2, dO, dP, dQ, dR, dS, dT, dU, b3 int32
	var dV, dW, bc, bd, dX, b4, dY, dZ, d0, d1, d2, d3, d4, d5, aC, d6 int32
	var d7, d8, b5, d9, ea, x, ah, b6, eb, b7, b8, b9, C, ec, ed, ca int32
	var ai, ee, ef, eg, eh, D, aj, ak, aD, ei, cb, ej, ek, el, em, en int32
	var aE, eo, ep, eq, er, be, bf, aF, cc, es, et, eu, ev, ew, ex, ey int32
	var cd, ez, eA, bg, bh, eB, ce, eC, eD, eE, eF, eG, eH, eI, eJ, aG int32
	var eK, eL, eM, eN, eO, e, bi, bj, eP, al, eQ, eR, eS, eT, eU, am int32
	var eV, eW, eX, eY, eZ, d, cf, cg, bk, aH, e0, e1, e2, e3, e4, e5 int32
	var e6, bl, e7, ch, y, aI, e8, e9, O, aJ, fa, bm, fb, ci, cj, ck int32
	var aK, aL, fc, cl, cm, fd, fe, bn, ff, cn, fg, fh, fi, fj, co, fk int32
	var cp, cq, aM, aN, bo, bp, fl, fm, fn, aO, cr, cs, bq, fo, ct, fp int32
	var fq, fr, br, fs, ft, cu, cv, fu, cw, cx, cy, cz, cA, fv, fw, fx int32
	var fy, fz, fA, an, fB, fC, fD, P, fE, Q, fF, cB, bs, E, fG, fH int32
	var fI, cC, cD, cE, cF, bt, bu, bv, fJ, fK, fL, fM, fN, fO, cG, fP int32
	var fQ, aP, aQ, fR, fS, fT, fU, fV, fW, fX, fY, cH, fZ, f0, cI, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, cJ, f9, ga, gb, bw, gc, cK, ao, F int32
	var h, gd, aR, ge, gf, gg, cL, gh, cM, aS, aT, aU, cN, bx, gi, gj int32
	var gk, gl, by, cO, bz, gm, gn, cP, R, ap, cQ, cR, gp, gq, gr, cS int32
	var bA, S, gs, gt, gu, cT, bB, bC, bD, gv, cU, gw, gx, cV, bE, aV int32
	var gy, cW, aq, ar, as, gz, cX, gA, gB, gC, gD, gE, aW, gF, gG, gH int32
	var gI, bF, bG, aX, cY, gJ, gK, gL, gM, gN, gO, gP, cZ, gQ, gR, bH int32
	var bI, gS, c0, gT, gU, gV, gW, gX, gY, gZ, g0, aY, g1, g2, g3, g4 int32
	var g5, c1, bJ, bK, bL, g6, aZ, g7, g8, g9, ha, hb, hc, a0, hd, he int32
	var hf, G, bM, a1, hg, hh, hi, hj, hk, hl, hm, hn, ho, c2, hp, hq int32
	var at, hr, c3, hs, ht, hu, hv, hw, hx, hy, hz, hA, a2, hB, hC, hD int32
	var hE, T, U, V, W, hF, bN, hG, c4, hH, hI, l, n, o, p, q int32
	var hJ, hK, hL, hM, hN, hO, v, hP, hQ, hR int32
	var c5, hS, hT, w, i, c6, X, c7, hU, c8, hV, z, a3, a4, c9, Y int64
	var Z, au, av, bO, bP, hW, da, bQ, aa, ab, r, s int64
	var hX, H, hY, hZ, db, I, ac, ad, J, a5, K, aw, bR, ae, t float64
	_ = eh
	ax = 0
	c5 = 0
	dc = m.G1
	if dc == 2 {
		goto o
	}
	af = l0
	bS = l1
	a6 = l2
	bT = ax
	bU = ax
	j = ax
	w = c5
	i = c5
	H = float64(0)
p:
	dn = m.G1
	if dn == 2 {
		goto q
	}
	f = ax
r:
	du = m.G1
	if du == 0 {
		goto s
	}
	k = bS
	g = a6
	B = bT
	c = bU
t:
	dz = m.G1
	if dz == 0 {
		goto u
	}
	ay = B
v:
	dA = m.G1
	if dA == 0 {
		goto w
	}
	a8 = g
	a9 = ay
x:
	dB = m.G1
	b0 = 0
	if base.B2i32(dB == b0)|base.B2i32(f == b0) != 0 {
		goto y
	}
	db = H
z:
	L = a8
	N = a9
	X = w
	I = db
f:
	dD = m.G1
	if dD == 0 {
		goto A
	}
	ag = k
B:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
D:
	ea = m.G1
	if ea == 0 {
		T = ag
		U = L
		V = N
		W = j
		aa = X
		ab = i
		ae = I
		goto d
	}
	x = ag
	ah = L
	b6 = N
	c7 = X
	ac = I
E:
	eb = m.G1
	if eb == 0 {
		goto F
	}
	aj = x
	ak = ah
	aD = b6
	a3 = c7
	a5 = ac
G:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
I:
	eO = m.G1
	if eO == 0 {
		T = aj
		U = ak
		V = aD
		W = j
		aa = a3
		ab = i
		ae = a5
		goto d
	}
	e = aj
	bi = ak
	bj = aD
	a4 = a3
	K = a5
J:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	Q = bi
L:
	fF = m.G1
	if fF == 0 {
		goto M
	}
	bs = bj
	E = j
N:
	fG = m.G1
	if fG == 0 {
		goto O
	}
	bu = bs
	bv = E
P:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	cK = bu
R:
	ao = e
	F = bv
	h = cK
e:
	gd = m.G1
	if gd == 0 {
		goto S
	}
	aR = ao
	Y = a4
	Z = i
T:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
	cL = aR
V:
	gh = m.G1
	if gh == 0 {
		goto W
	}
	R = cL
	ap = Q
	cQ = h
	cR = F
	au = Y
	av = Z
	aw = K
X:
	gp = m.G1
	if gp == 0 {
		goto Y
	}
	bA = cQ
	S = cR
Z:
	gs = m.G1
	if gs == 0 {
		goto aa
	}
	bC = ap
	bD = bA
ab:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	cV = bD
ad:
	bE = bC
	aV = cV
h:
	gy = m.G1
	if gy == 0 {
		goto ae
	}
	aq = R
	ar = bE
	as = aV
af:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
ah:
	g5 = m.G1
	if g5 == 0 {
		T = aq
		U = ar
		V = as
		W = S
		aa = au
		ab = av
		ae = aw
		goto d
	}
	c1 = aq
	bJ = ar
	bK = as
	bL = S
	bO = au
	bP = av
	bR = aw
ai:
	g6 = m.G1
	if g6 != 0 {
		goto aj
	}
	aZ = c + 40
ak:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 8) != 0 {
		goto al
	}
am:
	T = aZ
	U = bJ
	V = bK
	W = bL
	aa = bO
	ab = bP
	ae = bR
d:
	hF = m.G1
	if hF != 0 {
		goto an
	}
	bN = c + 40
ao:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(f == 9) != 0 {
		goto ap
	}
aq:
	hI = m.G1
	if hI == 0 {
		goto ar
	}
as:
	m.StepsLeft = b
	return
o:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 48
	dg = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(u)))
	di = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(u)+20))
	hS = *(*int64)(unsafe.Add(a, uint32(u)+24))
	hX = *(*float64)(unsafe.Add(a, uint32(u)+32))
	hT = *(*int64)(unsafe.Add(a, uint32(u)+40))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	af = dh
	bS = dm
	a6 = di
	bT = dj
	bU = dk
	j = dl
	w = hS
	i = hT
	H = hX
	goto p
a:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = q
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(v))) = af
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = s
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 48
	m.StepsLeft = b
	return
q:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	f = dt
	goto r
s:
	dv = m.G0
	A = dv + -64
	m.G0 = A
	bV = 0
	*(*uint16)(unsafe.Add(a, uint32(A)+60)) = uint16(bV)
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = bV
	*(*int64)(unsafe.Add(a, uint32(A)+44)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	bW = *(*int32)(unsafe.Add(a, uint32(dw)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = bW
	dx = *(*int32)(unsafe.Add(a, uint32(bW)+128))
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = dx
	bX = *(*int32)(unsafe.Add(a, uint32(a6)))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bX)+16)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bY&63)+uint32(_consts[36]))))
	k = bX
	g = bY
	B = dy - 1
	c = A
	goto t
u:
	switch B {
	case 0:
		x = k
		ah = g
		b6 = B
		c7 = w
		ac = H
		goto E
	case 1:
	case 2:
		R = k
		ap = g
		cQ = B
		cR = j
		au = w
		av = i
		aw = H
		goto X
	case 3:
		e = k
		bi = g
		bj = B
		a4 = w
		K = H
		goto J
	default:
		c1 = k
		bJ = g
		bK = B
		bL = j
		bO = w
		bP = i
		bR = H
		goto ai
	}
	ay = base.B2i32(g&8 == 0)
	goto v
w:
	if ay == 0 {
		goto at
	}
	bZ = 0
	az = base.B2i32(g&36 == bZ)
	if az == bZ {
		goto au
	}
	a7 = g & 18
	if a7 == 0 {
		L = a7
		N = az
		X = w
		I = float64(0)
		goto f
	}
	a8 = a7
	a9 = az
	goto x
at:
	hY = *(*float64)(unsafe.Add(a, uint32(k)))
	L = g
	N = ay
	X = w
	I = hY
	goto f
au:
	c6 = *(*int64)(unsafe.Add(a, uint32(k)))
	L = g
	N = az
	X = c6
	I = base.F64_convert_i64_s(c6)
	goto f
y:
	m.StepsLeft = b - 1
	hZ = Fn1676(m, k)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		l = k
		n = a8
		o = a9
		p = j
		r = w
		s = i
		t = H
		q = 0
		goto a
	}
	db = hZ
	goto z
A:
	*(*float64)(unsafe.Add(a, uint32(c))) = I
	ag = c + 40
	goto B
C:
	b1 = 0
	dF = m.G1
	if dF == 2 {
		goto av
	}
	ba = ag
	bb = 16863035
	aB = c
	b2 = b1
aw:
	dO = m.G1
	if dO == 2 {
		goto ax
	}
	b3 = b1
ay:
	dV = m.G1
	if dV == 0 {
		goto az
	}
	bd = b2
aA:
	dX = m.G1
	b4 = 0
	if base.B2i32(dX == b4)|base.B2i32(b3 == b4) != 0 {
		goto aB
	}
aC:
	dZ = m.G1
	if dZ == 0 {
		goto aD
	}
i:
	b5 = 1
	d9 = m.G1
	if d9 == b5 {
		l = ag
		n = L
		o = N
		p = j
		r = X
		s = i
		t = I
		q = b5
		goto a
	}
	goto D
av:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 16
	dJ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(aA)))
	dL = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	ba = dK
	bb = dL
	aB = dM
	b2 = dN
	goto aw
aE:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ba
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bd
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	goto i
ax:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	b3 = dU
	goto ay
az:
	dW = m.G0
	bc = dW - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = aB
	bd = bc
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn1673(m, ba, bb, aB)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aE
	}
	goto aC
aD:
	m.G0 = bd + 16
	goto i
F:
	b7 = 0
	b8 = base.B2i32(ah&36 == b7)
	if b8 == b7 {
		goto aF
	}
	b9 = 0
	C = base.B2i32(ah&8 == b9)
	if C == b9 {
		goto aG
	}
	c8 = 0
	if ah&18 == 0 {
		D = C
		z = c8
		J = ac
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ec == 0 {
		D = C
		z = c8
		J = ac
		goto b
	}
	ed = m.G0
	ca = 16
	ai = ed - ca
	m.G0 = ai
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(x)+18)))
	m.StepsLeft = b - 1
	eh = Fn1838(m, ee, ai+8, ef, eg)
	a = m.M
	b = m.StepsLeft
	hV = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	m.G0 = ai + ca
	D = C
	z = hV
	J = ac
b:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	aj = c + 40
	ak = c + 16
	aD = D
	a3 = z
	a5 = J
	goto G
aF:
	hU = *(*int64)(unsafe.Add(a, uint32(x)))
	D = b8
	z = hU
	J = ac
	goto b
aG:
	ad = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(ad, float64(-9.223372036854775e+18)) != 0 {
		goto aH
	}
	if base.F64_gt(ad, float64(9.223372036854775e+18)) != 0 {
		goto aI
	}
	D = C
	z = base.I64_trunc_sat_f64_s(ad)
	J = ad
	goto b
aH:
	D = C
	z = int64(-9223372036854775807 - 1)
	J = ad
	goto b
aI:
	D = C
	z = 9223372036854775807
	J = ad
	goto b
H:
	cb = 0
	ej = m.G1
	if ej == 2 {
		goto aJ
	}
	be = aj
	bf = 16893593
	aF = ak
	cc = cb
aK:
	es = m.G1
	if es == 2 {
		goto aL
	}
	cd = cb
aM:
	ez = m.G1
	if ez == 0 {
		goto aN
	}
	bh = cc
aO:
	eB = m.G1
	ce = 0
	if base.B2i32(eB == ce)|base.B2i32(cd == ce) != 0 {
		goto aP
	}
aQ:
	eD = m.G1
	if eD == 0 {
		goto aR
	}
j:
	eN = m.G1
	if eN == 1 {
		l = aj
		n = ak
		o = aD
		p = j
		r = a3
		s = i
		t = a5
		q = 2
		goto a
	}
	goto I
aJ:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 16
	en = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(aE)))
	ep = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	er = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	be = eo
	bf = ep
	aF = eq
	cc = er
	goto aK
aS:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = be
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bh
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 16
	goto j
aL:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	cd = ey
	goto aM
aN:
	eA = m.G0
	bg = eA - 16
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = aF
	bh = bg
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1673(m, be, bf, aF)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto aS
	}
	goto aQ
aR:
	m.G0 = bh + 16
	goto j
K:
	al = 0
	eQ = m.G1
	if eQ == 2 {
		goto aT
	}
	d = e
	cf = al
	cg = al
	bk = al
	aH = al
aU:
	e0 = m.G1
	if e0 == 2 {
		goto aV
	}
	bl = al
aW:
	e7 = m.G1
	if e7 == 0 {
		goto aX
	}
	y = cf
	aI = cg
aY:
	e8 = m.G1
	if e8 == 0 {
		goto aZ
	}
	O = aI
	aJ = bk
a0:
	fa = m.G1
	if fa == 0 {
		goto a1
	}
	aK = aJ
	aL = aH
a2:
	fc = m.G1
	cl = 0
	if base.B2i32(fc == cl)|base.B2i32(bl == cl) != 0 {
		goto a3
	}
	bn = y
a4:
	ff = m.G1
	if ff == 0 {
		goto a5
	}
	cp = bn
	cq = O
a6:
	aM = cp
	aN = cq
	bo = aK
	bp = aL
k:
	fl = m.G1
	if fl == 0 {
		goto a7
	}
	aO = aM
	cr = aN
	cs = bo
	bq = bp
a8:
	fo = m.G1
	if fo == 0 {
		goto a9
	}
ba:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(bl == 1) != 0 {
		goto bb
	}
	cu = bq
bc:
	cv = cu
bd:
	fu = m.G1
	if fu == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fE = m.G1
	if fE == 1 {
		l = e
		n = bi
		o = bj
		p = j
		r = a4
		s = i
		t = K
		q = 3
		goto a
	}
	Q = P
	goto L
aT:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 20
	eU = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(am)))
	eW = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(am)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(am)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	d = eV
	cf = eZ
	cg = eW
	bk = eX
	aH = eY
	goto aU
l:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = cA
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(an))) = d
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = cz
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 20
	P = 0
	goto c
aV:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bl = e6
	goto aW
aX:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	y = ch
	aI = base.B2i32(ch&18 == 0)
	goto aY
aZ:
	if aI != 0 {
		aO = y
		cr = aI
		cs = bk
		bq = aH
		goto a8
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = e9
	aJ = base.B2i32(y&1024 == 0)
	goto a0
a1:
	if aJ != 0 {
		aM = y
		aN = O
		bo = aJ
		bp = aH
		goto k
	}
	bm = 0
	fb = *(*int32)(unsafe.Add(a, uint32(d)))
	ci = fb + O
	if ci <= bm {
		goto bf
	}
	ck = ci
bg:
	aK = ck
	aL = bm
	goto a2
bf:
	cj = 1
	if y&16 == 0 {
		aM = y
		aN = O
		bo = cj
		bp = bm
		goto k
	}
	ck = cj
	goto bg
a3:
	cm = 1
	m.StepsLeft = b - 1
	fd = Fn1726(m, d, aK, cm)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == cm {
		cw = y
		cx = O
		cy = aK
		cz = aL
		cA = 0
		goto l
	}
	bn = fd
	goto a4
a5:
	if bn != 0 {
		cv = aL
		goto bd
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if cn != 0 {
		goto bh
	}
bi:
	fi = *(*int32)(unsafe.Add(a, uint32(d)))
	fj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	co = fi + fj
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = co
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	cp = fk & -1537
	cq = co
	goto a6
bh:
	fg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryFill(m, fg+fh, int32(0), cn)
	goto bi
a7:
	fm = aM | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(fm)
	if aN != 0 {
		fn = *(*int32)(unsafe.Add(a, uint32(d)+8))
		P = fn
		goto c
	}
	P = 0
	goto c
a9:
	ct = 514
	if aO&ct != ct {
		goto bj
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if fp == 1 {
		fq = *(*int32)(unsafe.Add(a, uint32(d)+8))
		P = fq
		goto c
	}
bj:
	if aO&1 == 0 {
		goto ba
	}
	P = 0
	goto c
bb:
	br = 1
	m.StepsLeft = b - 1
	fs = Fn1677(m, d, br)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == br {
		cw = aO
		cx = cr
		cy = cs
		cz = bq
		cA = br
		goto l
	}
	cu = fs
	goto bc
be:
	P = cv
	goto c
M:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	bs = base.B2i32(cB&2 == 0)
	E = cB
	goto N
O:
	if bs != 0 {
		goto bk
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if fH == 1 {
		fI = *(*int32)(unsafe.Add(a, uint32(e)+12))
		ao = e
		F = E
		h = fI
		goto e
	}
bk:
	if E&16 != 0 {
		goto bl
	}
	cF = 0
	bt = E & 1
	if bt != 0 {
		ao = e
		F = bt
		h = cF
		goto e
	}
	bu = cF
	bv = bt
	goto P
bl:
	cC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cD = base.B2i32(E&1024 == 0)
	if E&1024 == 0 {
		ao = e
		F = cD
		h = cC
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = cE
	F = cD
	h = cC + cE
	goto e
Q:
	fK = m.G1
	if fK == 2 {
		goto bm
	}
	aP = e
	aQ = 1
bn:
	fR = m.G1
	fS = m.G1
	if fS == 2 {
		goto bo
	}
	cH = 0
bp:
	if base.B2i32(fR == 0)|base.B2i32(cH == 0) != 0 {
		goto bq
	}
	cI = aQ
br:
	f1 = m.G1
	if f1 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gc = m.G1
	if gc == 1 {
		l = e
		n = Q
		o = bu
		p = bv
		r = a4
		s = i
		t = K
		q = 4
		goto a
	}
	cK = bw
	goto R
bm:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 8
	fO = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(cG)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	aP = fP
	aQ = fQ
	goto bn
bt:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aP
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = aQ
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 8
	bw = 0
	goto g
bo:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	cH = fY
	goto bp
bq:
	m.StepsLeft = b - 1
	fZ = Fn1677(m, aP, aQ)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto bt
	}
	cI = fZ
	goto br
bs:
	if cI != 0 {
		f2 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
		bw = f2
		goto g
	}
	bw = 0
	goto g
S:
	c9 = base.I64_extend_i32_s(h) << 1
	aR = c + 40
	Y = c9
	Z = c9 + 4
	goto T
U:
	m.StepsLeft = b - 1
	gf = Fn1678(m, aR, Z)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		l = aR
		n = Q
		o = h
		p = F
		r = Y
		s = Z
		t = K
		q = 5
		goto a
	}
	cL = gf
	goto V
W:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if cM != 0 {
		T = cM
		U = Q
		V = h
		W = F
		aa = Y
		ab = Z
		ae = K
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 < h {
		goto bu
	}
	cO = h
bv:
	bz = base.I32_wrap_i64(Y)
	gm = 39
	*(*uint16)(unsafe.Add(a, uint32(aS+bz+2))) = uint16(gm)
	gn = 10072
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(gn)
	cP = bz + 3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cP
	T = cP
	U = bz
	V = cO
	W = aS
	aa = Y
	ab = Z
	ae = K
	goto d
bu:
	aT = aS + 3
	aU = Q
	cN = h
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 1
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(gi)>>4))+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(aT-bx))) = uint8(gj)
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk&15)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(gl)
	by = cN - bx
	if by != 0 {
		aT = aT + 2
		aU = aU + bx
		cN = by
		goto bw
	}
	cO = by
	goto bv
Y:
	gq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+8))
	cS = 514
	bA = base.B2i32(ap&cS != cS)
	S = gr
	goto Z
aa:
	if bA != 0 {
		goto bx
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(R)+18)))
	if gt == 1 {
		gu = *(*int32)(unsafe.Add(a, uint32(R)+8))
		bE = ap
		aV = gu
		goto h
	}
bx:
	cT = 0
	bB = ap & 1
	if bB != 0 {
		bE = bB
		aV = cT
		goto h
	}
	bC = bB
	bD = cT
	goto ab
ac:
	cU = 1
	m.StepsLeft = b - 1
	gw = Fn1677(m, R, cU)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == cU {
		l = R
		n = bC
		o = bD
		p = S
		r = au
		s = av
		t = aw
		q = 6
		goto a
	}
	cV = gw
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aV
	if S != 0 {
		goto by
	}
	cW = 16922510
bz:
	aq = c + 40
	ar = cW
	as = c + 32
	goto af
by:
	cW = 16922513
	goto bz
ag:
	cX = 0
	gA = m.G1
	if gA == 2 {
		goto bA
	}
	bF = aq
	bG = ar
	aX = as
	cY = cX
bB:
	gJ = m.G1
	if gJ == 2 {
		goto bC
	}
	cZ = cX
bD:
	gQ = m.G1
	if gQ == 0 {
		goto bE
	}
	bI = cY
bF:
	gS = m.G1
	c0 = 0
	if base.B2i32(gS == c0)|base.B2i32(cZ == c0) != 0 {
		goto bG
	}
bH:
	gU = m.G1
	if gU == 0 {
		goto bI
	}
m:
	g4 = m.G1
	if g4 == 1 {
		l = aq
		n = ar
		o = as
		p = S
		r = au
		s = av
		t = aw
		q = 7
		goto a
	}
	goto ah
bA:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 16
	gE = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(aW)))
	gG = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	bF = gF
	bG = gG
	aX = gH
	cY = gI
	goto bB
bJ:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bF
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bI
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 16
	goto m
bC:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	cZ = gP
	goto bD
bE:
	gR = m.G0
	bH = gR - 16
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = aX
	bI = bH
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn1673(m, bF, bG, aX)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		goto bJ
	}
	goto bH
bI:
	m.G0 = bI + 16
	goto m
aj:
	aZ = c1
	goto ak
al:
	g8 = m.G1
	if g8 == 2 {
		goto bK
	}
	G = aZ
	bM = 16925867
	a1 = 4
	da = 0
bL:
	hg = m.G1
	if hg != 0 {
		goto bM
	}
	bQ = base.I64_extend_i32_s(a1)
bN:
	hh = m.G1
	hi = m.G1
	if hi == 2 {
		goto bO
	}
	c2 = 0
bP:
	if base.B2i32(hh == 0)|base.B2i32(c2 == 0) != 0 {
		goto bQ
	}
	at = a1
bR:
	hr = m.G1
	c3 = 0
	if base.B2i32(hr == c3)&base.B2i32(c3 < at) != 0 {
		goto bS
	}
n:
	hE = m.G1
	if hE == 1 {
		l = aZ
		n = bJ
		o = bK
		p = bL
		r = bO
		s = bP
		t = bR
		q = 8
		goto a
	}
	goto am
bK:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 20
	hc = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(a0)))
	he = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	hW = *(*int64)(unsafe.Add(a, uint32(a0)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	G = hd
	bM = hf
	a1 = he
	da = hW
	goto bL
bT:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = 0
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = G
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(a2)+12)) = bQ
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 20
	goto n
bM:
	bQ = da
	goto bN
bO:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	c2 = ho
	goto bP
bQ:
	m.StepsLeft = b - 1
	hp = Fn1678(m, G, bQ)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		goto bT
	}
	at = hp
	goto bR
bS:
	if at != 0 {
		goto bU
	}
bV:
	hu = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = at + hu
	goto n
bU:
	hs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(G)+16))
	base.MemoryCopy(m, hs+ht, bM, at)
	goto bV
an:
	bN = T
	goto ao
ap:
	c4 = 1
	m.StepsLeft = b - 1
	Fn1810(m, af, bN, c4)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == c4 {
		l = bN
		n = U
		o = V
		p = W
		r = aa
		s = ab
		t = ae
		q = 9
		goto a
	}
	goto aq
ar:
	m.G0 = c - -64
	goto as
}
func Fn2810(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bi, bj, bk, bl, bm, h, bn, bo, bp, bq, br, bs, bt, bu, G int32
	var c, aE, aF, aG, aH, aI, A, bv, bw, bx, by, bz, bA, bB, e, bC int32
	var bD, B, ao, Q, ap, C, bE, R, bF, bG, bH, bI, y, S, f, H int32
	var g, bJ, aJ, aK, bK, bL, aq, bM, bN, T, bO, bP, bQ, I, J, bR int32
	var aL, bS, bT, aM, bU, U, bV, aN, V, bW, aO, aP, W, K, bX, bY int32
	var bZ, i, b0, b1, aQ, b2, L, b3, ar, aR, aS, aT, X, Y, Z, b4 int32
	var as, b5, aU, b6, aV, aW, at, b7, aX, aY, au, av, aZ, a0, a1, a2 int32
	var a3, aw, ax, a4, a5, a6, aa, d, j, z, k, b8, a7, D, ab, b9 int32
	var ca, ac, cb, cc, ad, cd, ce, cf, ay, cg, ch, ci, cj, ck, a8, a9 int32
	var ba, az, cl, cm, ae, cn, co, N, O, cp, cq, af, cr, cs, ag, ct int32
	var cu, cv, aA, cw, cx, cy, cz, cA, bb, bc, bd, cB, cC, ah, cD, cE int32
	var cF, be, cG, ai, E, cH, cI, aj, cJ, cK, cL, aB, cM, cN, cO, cP int32
	var cQ, bf, bg, bh, cR, cS, ak, cT, cU, cV, aC, al, am, cW, an, cX int32
	var l, n, o, p, q, r, s, t, cY, cZ, c0, c1, c2, c3, u, c4 int32
	var c5, c6 int32
	var c7, F, aD, P, v, w int64
	_, _, _, _, _, _ = ch, cj, cx, cz, cN, cP
	x = 0
	bi = m.G1
	if bi == 2 {
		goto g
	}
	G = l0
	c = l1
	aE = x
	aF = x
	aG = x
	aH = x
	aI = x
	A = x
	F = 0
h:
	bv = m.G1
	if bv == 2 {
		goto i
	}
	e = x
j:
	bC = m.G1
	if bC == 0 {
		goto k
	}
	Q = aE
	ap = aF
	C = aI
l:
	bE = m.G1
	if bE == 0 {
		goto m
	}
	y = G
	S = Q
	f = ap
	H = aG
	g = aH
n:
	bJ = m.G1
	aJ = 0
	if base.B2i32(bJ == aJ)|base.B2i32(e == aJ) != 0 {
		goto o
	}
	aq = S
p:
	bM = m.G1
	if bM == 0 {
		goto q
	}
	T = aq
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	I = T
	J = H
t:
	bR = m.G1
	if J != 0 {
		goto u
	}
	aL = 1
v:
	if aL == 0 {
		V = J
		goto d
	}
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	U = J
x:
	bV = m.G1
	if bV == 0 {
		goto y
	}
	V = U
d:
	bW = m.G1
	if bW == 0 {
		goto z
	}
	W = y
	K = A
	P = F
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = V
C:
	b0 = m.G1
	if b0 == 0 {
		goto D
	}
	a4 = W
	a5 = I
	a6 = g
E:
	aa = a4
	d = a5
	j = i
	z = a6
	k = K
	v = P
b:
	b8 = m.G1
	if b8 == 0 {
		goto F
	}
	D = aa
	ab = f
G:
	b9 = m.G1
	if b9 == 0 {
		goto H
	}
	ac = ab
I:
	cb = m.G1
	if cb == 0 {
		goto J
	}
	ad = ac
K:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
	ay = z
M:
	cg = m.G1
	if cg == 0 {
		goto N
	}
	a9 = ad
O:
	ba = a9
	az = ay
P:
	cl = m.G1
	if cl == 0 {
		goto Q
	}
	ae = ba
R:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
T:
	N = ae
	O = az
U:
	cp = m.G1
	if cp == 0 {
		goto V
	}
	af = D
W:
	cr = m.G1
	if cr == 0 {
		goto X
	}
	ag = af
Y:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
	aA = ag
aa:
	cw = m.G1
	if cw == 0 {
		goto ab
	}
	bc = aA
ac:
	bd = bc
ad:
	cB = m.G1
	if cB == 0 {
		goto ae
	}
	ah = bd
af:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
ah:
	cF = m.G1
	if cF == 0 {
		goto ai
	}
	ai = ah
	E = c
aj:
	cH = m.G1
	if cH == 0 {
		goto ak
	}
	aj = ai
al:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
	aB = aj
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	bg = aB
ap:
	bh = bg
aq:
	cR = m.G1
	if cR == 0 {
		goto ar
	}
	ak = bh
as:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 8) != 0 {
		goto at
	}
au:
	cV = m.G1
	if cV == 0 {
		an = d
		goto c
	}
	aC = ak
	al = E
	am = d
e:
	cW = m.G1
	if cW == 0 {
		goto av
	}
aw:
	an = am
c:
	cX = m.G1
	if cX == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 40
	bm = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	br = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c7 = *(*int64)(unsafe.Add(a, uint32(h)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = bn
	c = bu
	aE = bo
	aF = bp
	aG = bq
	aH = br
	aI = bs
	A = bt
	F = c7
	goto h
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = t
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = s
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 40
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
	e = bB
	goto j
k:
	bD = m.G0
	B = bD - 32
	m.G0 = B
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = ao
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(B))) = aD
	Q = ao
	ap = base.B2i32(c == ao)
	C = B
	goto l
m:
	if ap != 0 {
		aC = G
		al = c
		am = Q
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if R == 0 {
		aC = G
		al = c
		am = Q
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = bI
	S = bG
	f = R
	H = bH
	g = bF
	goto n
o:
	aK = 0
	m.StepsLeft = b - 1
	bK = Fn2882(m, C, 2, S, H, aK)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		l = y
		n = c
		o = S
		p = f
		q = H
		r = g
		s = A
		w = F
		t = aK
		goto a
	}
	aq = bK
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(C)+8))
	T = bN
	goto r
s:
	if T != 0 {
		aa = y
		d = T
		j = H
		z = g
		k = A
		v = F
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bQ = *(*int32)(unsafe.Add(a, _consts[35]))
	I = bP
	J = bQ
	goto t
u:
	aL = bR
	goto v
w:
	m.StepsLeft = b - 1
	bT = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bU = m.G1
	if bU == aM {
		l = y
		n = c
		o = I
		p = f
		q = J
		r = g
		s = A
		w = F
		t = aM
		goto a
	}
	U = bT
	goto x
y:
	aN = base.B2i32(U == 0)
	if U == 0 {
		V = aN
		goto d
	}
	aa = y
	d = 7
	j = aN
	z = g
	k = A
	v = F
	goto b
z:
	aO = y + g
	aP = aO << 2
	W = aP
	K = aO
	P = base.I64_extend_i32_u(aP)
	goto A
B:
	m.StepsLeft = b - 1
	bY = Fn1672(m, I, P)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		l = W
		n = c
		o = I
		p = f
		q = V
		r = g
		s = K
		w = P
		t = 2
		goto a
	}
	i = bY
	goto C
D:
	if i == 0 {
		goto ay
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = b1 << 2
	if aQ != 0 {
		goto az
	}
aA:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b3 = base.B2i32(L <= 0)
	if L <= 0 {
		aw = b3
		ax = g
		goto f
	}
	ar = L & 3
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = 0
	if 4 <= uint32(L) {
		goto aB
	}
	aX = aS
aC:
	aY = aX << 2
	au = aY + i
	av = aR + aY
	aZ = ar
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a0
	a1 = 4
	a2 = au + a1
	a3 = aZ - 1
	if a3 != 0 {
		au = a2
		av = av + a1
		aZ = a3
		goto aD
	}
	aw = a2
	ax = a0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = K
	a4 = aw
	a5 = 0
	a6 = ax
	goto E
ay:
	aa = W
	d = 7
	j = i
	z = g
	k = K
	v = P
	goto b
az:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, i+b2<<2, i, aQ)
	goto aA
aB:
	aT = aS
	X = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = X + i
	Z = X + aR
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	as = 4
	b5 = *(*int32)(unsafe.Add(a, uint32(Z+as)))
	*(*int32)(unsafe.Add(a, uint32(Y+as))) = b5
	aU = 8
	b6 = *(*int32)(unsafe.Add(a, uint32(Z+aU)))
	*(*int32)(unsafe.Add(a, uint32(Y+aU))) = b6
	aV = 12
	aW = *(*int32)(unsafe.Add(a, uint32(Z+aV)))
	*(*int32)(unsafe.Add(a, uint32(Y+aV))) = aW
	at = aT + as
	if L&2147483644 != at {
		aT = at
		X = X + 16
		goto aE
	}
	b7 = base.B2i32(ar == 0)
	if ar == 0 {
		aw = b7
		ax = aW
		goto f
	}
	aX = at
	goto aC
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = a7
	ab = base.B2i32(a7 == 0)
	goto G
H:
	if ab != 0 {
		N = ab
		O = z
		goto U
	}
	ca = *(*int32)(unsafe.Add(a, _consts[12]))
	ac = base.B2i32(ca == 0)
	goto I
J:
	if ac != 0 {
		ba = ac
		az = z
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, _consts[13]))
	ad = cc
	goto K
L:
	m.StepsLeft = b - 1
	ce = m.T0[ad].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		l = D
		n = c
		o = d
		p = ad
		q = j
		r = z
		s = k
		w = v
		t = 3
		goto a
	}
	ay = ce
	goto M
N:
	ch = 18699368
	ci = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = ci - ay
	cj = 18699404
	ck = *(*int32)(unsafe.Add(a, _consts[15]))
	a8 = ck - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = a8
	a9 = a8
	goto O
Q:
	cm = *(*int32)(unsafe.Add(a, _consts[16]))
	ae = cm
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		l = D
		n = c
		o = d
		p = ae
		q = j
		r = az
		s = k
		w = v
		t = 4
		goto a
	}
	goto T
V:
	cq = *(*int32)(unsafe.Add(a, _consts[12]))
	af = base.B2i32(cq == 0)
	goto W
X:
	if af != 0 {
		bd = af
		goto ad
	}
	cs = *(*int32)(unsafe.Add(a, _consts[13]))
	ag = cs
	goto Y
Z:
	m.StepsLeft = b - 1
	cu = m.T0[ag].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		l = ag
		n = c
		o = d
		p = N
		q = j
		r = O
		s = k
		w = v
		t = 5
		goto a
	}
	aA = cu
	goto aa
ab:
	cx = 18699368
	cy = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = cy - aA
	cz = 18699404
	cA = *(*int32)(unsafe.Add(a, _consts[15]))
	bb = cA - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = bb
	bc = bb
	goto ac
ae:
	cC = *(*int32)(unsafe.Add(a, _consts[16]))
	ah = cC
	goto af
ag:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		l = ah
		n = c
		o = d
		p = N
		q = j
		r = O
		s = k
		w = v
		t = 6
		goto a
	}
	goto ah
ai:
	be = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if be == 0 {
		an = d
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = base.B2i32(cG == 0)
	E = be
	goto aj
ak:
	if ai != 0 {
		bh = ai
		goto aq
	}
	cI = *(*int32)(unsafe.Add(a, _consts[13]))
	aj = cI
	goto al
am:
	m.StepsLeft = b - 1
	cK = m.T0[aj].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		l = aj
		n = E
		o = d
		p = N
		q = j
		r = O
		s = k
		w = v
		t = 7
		goto a
	}
	aB = cK
	goto an
ao:
	cN = 18699368
	cO = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = cO - aB
	cP = 18699404
	cQ = *(*int32)(unsafe.Add(a, _consts[15]))
	bf = cQ - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = bf
	bg = bf
	goto ap
ar:
	cS = *(*int32)(unsafe.Add(a, _consts[16]))
	ak = cS
	goto as
at:
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		l = ak
		n = E
		o = d
		p = N
		q = j
		r = O
		s = k
		w = v
		t = 8
		goto a
	}
	goto au
av:
	if al == 0 {
		an = am
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = al
	goto aw
ax:
	m.G0 = C + 32
	m.StepsLeft = b
	return an
}
func Fn2933(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, a8, a9, ba, bb, bc, p, bd, be, bf, bg, bh, bi, c, d, ac int32
	var ay, w, az, bj, bk, bl, bm, bn, bo, bp, e, bq, br, aA, bs, bt int32
	var bu, f, I, A, bv, bw, B, bx, aB, by, aC, bz, bA, J, bB, aD int32
	var ad, bC, bD, aE, bE, K, bF, aF, ae, bG, L, bH, bI, af, aG, aH int32
	var aI, aJ, ag, ah, bJ, ai, aK, C, N, bK, aL, bL, bM, x, D, bN int32
	var aM, bO, bP, bQ, O, bR, aN, aj, bS, bT, bU, q, bV, aO, ak, al int32
	var bW, am, an, bX, aP, E, r, bY, aQ, bZ, b0, y, F, b1, aR, b2 int32
	var b3, b4, P, b5, aS, ao, b6, b7, b8, s, b9, aT, ap, aq, ca, ar int32
	var as, cb, cc, o, Q, cd, aU, at, ce, cf, cg, g, ch, ci, R, cj int32
	var S, ck, cl, cm, T, cn, aV, co, cp, U, cq, au, aW, cr, aX, cs int32
	var ct, aY, aZ, cu, cv, V, cw, cx, W, cy, cz, cA, av, cB, cC, cD int32
	var cE, cF, a0, a1, a2, cG, cH, X, cI, cJ, a3, a4, cK, cL, cM, cN int32
	var aw, cO, a5, cP, cQ, cR, h, i, j, k, l, cS, cT, cU, cV, cW int32
	var cX, t, cY, cZ, c0 int32
	var c1, G, Y, u, Z, aa, v, ab, a6, z, a7, c2, ax, n int64
	_, _, _ = cC, cE, cP
	H = 0
	a8 = m.G1
	if a8 == 2 {
		goto h
	}
	c = l0
	d = l1
	ac = l2
	ay = H
	w = H
	az = H
	G = 0
i:
	bj = m.G1
	if bj == 2 {
		goto j
	}
	e = H
k:
	bq = m.G1
	if bq == 0 {
		goto l
	}
	f = ac
	I = ay
	A = az
m:
	bv = m.G1
	if bv == 0 {
		goto n
	}
	B = I
o:
	bx = m.G1
	if B != 0 {
		goto p
	}
	aB = 1
q:
	if aB != 0 {
		goto r
	}
	ad = B
s:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	K = ad
u:
	bF = m.G1
	if K != 0 {
		goto v
	}
	aF = 1
w:
	if aF == 0 {
		L = K
		goto x
	}
	ae = K
y:
	bG = m.G1
	if bG == 0 {
		goto z
	}
	L = ae
x:
	bH = m.G1
	if bH == 0 {
		goto A
	}
	aJ = w
B:
	ag = L
	ah = aJ
c:
	bJ = m.G1
	if bJ == 0 {
		goto C
	}
	C = ag
	N = ah
D:
	bK = m.G1
	if bK == 0 {
		goto E
	}
	x = C
	D = N
	u = G
F:
	bN = m.G1
	if D != 0 {
		goto G
	}
	aM = 1
H:
	if aM != 0 {
		goto I
	}
	aj = D
J:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	q = x
L:
	bV = m.G1
	if bV == 0 {
		goto M
	}
	ak = q
	al = aj
d:
	bW = m.G1
	if bW == 0 {
		goto N
	}
O:
	am = ak
	an = al
	Z = u
e:
	bX = m.G1
	if bX == 0 {
		goto P
	}
	E = am
	r = an
Q:
	bY = m.G1
	if bY == 0 {
		goto R
	}
	y = f
	F = E
	v = Z
S:
	b1 = m.G1
	if F != 0 {
		goto T
	}
	aR = 1
U:
	if aR != 0 {
		goto V
	}
	ao = F
W:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
	s = y
Y:
	b9 = m.G1
	if b9 == 0 {
		goto Z
	}
	ap = s
	aq = ao
f:
	ca = m.G1
	if ca == 0 {
		goto aa
	}
ab:
	ar = ap
	as = aq
	ab = v
g:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
	o = ar
	Q = as
ad:
	cd = m.G1
	if cd == 0 {
		goto ae
	}
	at = Q
	z = ab
af:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
	g = at
ah:
	ch = m.G1
	if ch == 0 {
		goto ai
	}
	R = r
aj:
	cj = m.G1
	if cj == 0 {
		goto ak
	}
	S = R
al:
	ck = m.G1
	if ck == 0 {
		goto am
	}
	T = S
an:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 7) != 0 {
		goto ao
	}
	U = T
ap:
	cq = m.G1
	if cq == 0 {
		goto aq
	}
	aW = U
ar:
	cr = m.G1
	if cr == 0 {
		goto as
	}
	aX = aW
at:
	cs = m.G1
	if cs == 0 {
		goto au
	}
	aY = aX
av:
	aZ = aY
aw:
	cu = m.G1
	if cu == 0 {
		goto ax
	}
	V = aZ
ay:
	cw = m.G1
	if cw == 0 {
		goto az
	}
	W = V
aA:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 8) != 0 {
		goto aB
	}
	av = W
aC:
	cB = m.G1
	if cB == 0 {
		goto aD
	}
	a1 = av
aE:
	a2 = a1
aF:
	cG = m.G1
	if cG == 0 {
		goto aG
	}
	X = a2
aH:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 9) != 0 {
		goto aI
	}
aJ:
	a3 = g
	a4 = X
	a7 = z
aK:
	cK = m.G1
	if cK == 0 {
		goto aL
	}
	aw = c
	ax = a7
aM:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 10) != 0 {
		goto aN
	}
b:
	cR = m.G1
	if cR == 0 {
		goto aO
	}
aP:
	m.StepsLeft = b
	return
h:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 32
	bc = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	be = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c1 = *(*int64)(unsafe.Add(a, uint32(p)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = bd
	d = bi
	ac = be
	ay = bg
	w = bf
	az = bh
	G = c1
	goto i
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = l
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = A
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 32
	m.StepsLeft = b
	return
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	e = bp
	goto k
l:
	br = m.G0
	aA = br - 16
	m.G0 = aA
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+124))
	base.MemoryFill(m, d, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	bu = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f = bt + 20
	I = bu
	A = aA
	goto m
n:
	if I != 0 {
		ag = I
		ah = w
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, _consts[35]))
	B = bw
	goto o
p:
	aB = bx
	goto q
r:
	by = m.G1
	aC = 0
	if base.B2i32(by == aC)|base.B2i32(e == aC) != 0 {
		goto aQ
	}
	J = B
aR:
	bB = m.G1
	if J != 0 {
		goto aS
	}
	aD = 1
aT:
	if aD == 0 {
		ae = J
		goto y
	}
	ad = J
	goto s
aQ:
	m.StepsLeft = b - 1
	bz = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		h = c
		i = f
		j = B
		k = w
		n = G
		l = 0
		goto a
	}
	J = bz
	goto aR
aS:
	aD = bB
	goto aT
t:
	m.StepsLeft = b - 1
	bD = Fn1672(m, 0, 32)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bE = m.G1
	if bE == aE {
		h = c
		i = f
		j = ad
		k = w
		n = G
		l = aE
		goto a
	}
	K = bD
	goto u
v:
	aF = bF
	goto w
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 7
	ag = ae
	ah = w
	goto c
A:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+68))
	af = bI << 5
	aG = 32 - af
	if aG != 0 {
		goto aU
	}
	aI = af
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = L
	aJ = aI
	goto B
aU:
	aH = L + af
	base.MemoryFill(m, aH, int32(0), aG)
	aI = aH
	goto aV
C:
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ai
	*(*uint8)(unsafe.Add(a, uint32(d)+58)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
	aK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	C = aK
	N = base.B2i32(uint32(f) <= uint32(aK))
	goto D
E:
	if N != 0 {
		am = C
		an = N
		Z = G
		goto e
	}
	if C != 0 {
		goto aW
	}
	aL = 64
aX:
	Y = base.I64_extend_i32_s(aL)
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(Y) < uint64(base.I64_extend_i32_u(f)) {
		Y = Y << 1
		goto aY
	}
	bL = *(*int32)(unsafe.Add(a, _consts[35]))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	x = bM
	D = bL
	u = Y
	goto F
aW:
	aL = C
	goto aX
G:
	aM = bN
	goto H
I:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 2) != 0 {
		goto aZ
	}
	O = D
a0:
	bR = m.G1
	if O != 0 {
		goto a1
	}
	aN = 1
a2:
	if aN == 0 {
		ak = x
		al = O
		goto d
	}
	aj = O
	goto J
aZ:
	m.StepsLeft = b - 1
	bP = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		h = c
		i = f
		j = x
		k = D
		n = u
		l = 2
		goto a
	}
	O = bP
	goto a0
a1:
	aN = bR
	goto a2
K:
	m.StepsLeft = b - 1
	bT = Fn1672(m, x, u)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		h = c
		i = f
		j = x
		k = aj
		n = u
		l = 3
		goto a
	}
	q = bT
	goto L
M:
	aO = base.B2i32(q == 0)
	if q == 0 {
		ak = q
		al = aO
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*uint32)(unsafe.Add(a, uint32(d)+32)) = uint32(u)
	am = q
	an = aO
	Z = u
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 7
	goto O
P:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	E = aP
	r = base.B2i32(uint32(f) <= uint32(aP))
	goto Q
R:
	if r != 0 {
		ar = f
		as = E
		ab = Z
		goto g
	}
	if E != 0 {
		goto a3
	}
	aQ = 64
a4:
	aa = base.I64_extend_i32_s(aQ)
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(aa) < uint64(base.I64_extend_i32_u(f)) {
		aa = aa << 1
		goto a5
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[35]))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = b0
	F = bZ
	v = aa
	goto S
a3:
	aQ = E
	goto a4
T:
	aR = b1
	goto U
V:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 4) != 0 {
		goto a6
	}
	P = F
a7:
	b5 = m.G1
	if P != 0 {
		goto a8
	}
	aS = 1
a9:
	if aS == 0 {
		ap = y
		aq = P
		goto f
	}
	ao = P
	goto W
a6:
	m.StepsLeft = b - 1
	b3 = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		h = c
		i = y
		j = F
		k = r
		n = v
		l = 4
		goto a
	}
	P = b3
	goto a7
a8:
	aS = b5
	goto a9
X:
	m.StepsLeft = b - 1
	b7 = Fn1672(m, y, v)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		h = c
		i = y
		j = ao
		k = r
		n = v
		l = 5
		goto a
	}
	s = b7
	goto Y
Z:
	aT = base.B2i32(s == 0)
	if s == 0 {
		ap = s
		aq = aT
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*uint32)(unsafe.Add(a, uint32(d)+20)) = uint32(v)
	ar = s
	as = aT
	ab = v
	goto g
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 7
	goto ab
ac:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+68))
	o = c + 68
	Q = cc
	goto ad
ae:
	if Q != 0 {
		a3 = Q
		a4 = r
		a7 = ab
		goto aK
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = a6
	at = aU
	z = a6
	goto af
ag:
	m.StepsLeft = b - 1
	cf = Fn1689(m, 16971392, A)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		h = c
		i = o
		j = at
		k = r
		n = z
		l = 6
		goto a
	}
	g = cf
	goto ah
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+44))
	R = ci
	goto aj
ak:
	if R != 0 {
		aX = R
		goto at
	}
	S = base.B2i32(g == 0)
	goto al
am:
	if S != 0 {
		aW = S
		goto ar
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	T = cm
	goto an
ao:
	aV = 0
	m.StepsLeft = b - 1
	co = Fn1713(m, T, g, -1, 165, aV, o, aV)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		h = c
		i = o
		j = g
		k = T
		n = z
		l = 7
		goto a
	}
	U = co
	goto ap
aq:
	if U == 1 {
		goto ba
	}
	au = U
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = au
	aZ = au
	goto aw
ba:
	au = 11
	goto bb
as:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 7
	goto b
au:
	ct = base.B2i32(g == 0)
	if g == 0 {
		goto b
	}
	aY = ct
	goto av
ax:
	cv = *(*int32)(unsafe.Add(a, _consts[12]))
	V = base.B2i32(cv == 0)
	goto ay
az:
	if V != 0 {
		a2 = V
		goto aF
	}
	cx = *(*int32)(unsafe.Add(a, _consts[13]))
	W = cx
	goto aA
aB:
	m.StepsLeft = b - 1
	cz = m.T0[W].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = c
		i = o
		j = g
		k = W
		n = z
		l = 8
		goto a
	}
	av = cz
	goto aC
aD:
	cC = 18699368
	cD = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = cD - av
	cE = 18699404
	cF = *(*int32)(unsafe.Add(a, _consts[15]))
	a0 = cF - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = a0
	a1 = a0
	goto aE
aG:
	cH = *(*int32)(unsafe.Add(a, _consts[16]))
	X = cH
	goto aH
aI:
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		h = c
		i = o
		j = g
		k = X
		n = z
		l = 9
		goto a
	}
	goto aJ
aL:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cL != 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4
	c2 = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	cN = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = cN
	ax = c2
	goto aM
aN:
	a5 = 1
	m.StepsLeft = b - 1
	cP = Fn1827(m, aw, a5, ax)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == a5 {
		h = aw
		i = o
		j = a3
		k = a4
		n = ax
		l = 10
		goto a
	}
	goto b
aO:
	m.G0 = A + 16
	goto aP
}
func Fn2974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bC, bD, bE, bF, bG, e, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, d, G, H, aR, aS, aT, aU, I, J, aV, K int32
	var L, N, O, bV, bW, bX, bY, bZ, b0, b1, n, b2, b3, aW, aX, b4 int32
	var b5, aY, az, c, P, ag, j, b6, b7, ah, b8, aZ, ai, Q, b9, ca int32
	var aj, cb, cc, R, cd, a0, a1, ce, cf, a2, cg, ch, a3, a4, aA, ci int32
	var cj, ck, ak, al, cl, cm, a5, cn, aB, co, a6, aC, aD, cp, cq, a7 int32
	var cr, a8, cs, a9, ba, aE, aF, ct, cu, cv, aG, bb, aH, cw, cx, cy int32
	var am, cz, bc, bd, be, bf, k, o, aI, bg, p, B, h, i, cA, cB int32
	var cC, cD, aJ, aK, cE, aL, cF, cG, an, C, ao, cH, cI, cJ, ap, cK int32
	var bh, cL, cM, cN, S, T, D, l, cO, bi, cP, cQ, cR, aq, cS, bj int32
	var bk, cT, bl, U, ar, as, cU, cV, cW, V, W, cX, cY, cZ, aM, c0 int32
	var at, bm, bn, c1, c2, c3, c4, c5, c6, au, av, aw, ax, c7, c8, c9 int32
	var bo, X, Y, Z, aa, ab, ac, da, ad, bp, bq, br, bs, bt, db, dc int32
	var E, dd, de, ay, df, aN, dg, dh, bu, aO, bv, di, bw, bx, dj, dk int32
	var dl, dm, by, bz, aP, q, r, s, t, u, v, w, x, y, z, dn int32
	var do, dp, dq, dr, ds, f, dt, du, dv int32
	var dw, ae, dx, dy, aQ, bA, dz, bB, af, F, A int64
	g = 0
	bC = m.G1
	if bC == 2 {
		goto f
	}
	d = l0
	G = l1
	H = l2
	aR = g
	aS = g
	aT = g
	aU = g
	I = g
	J = g
	aV = g
	K = g
	L = g
	N = g
	O = g
	ae = 0
g:
	bV = m.G1
	if bV == 2 {
		goto h
	}
	n = g
i:
	b2 = m.G1
	if b2 == 0 {
		goto j
	}
	az = aR
	c = aS
	P = aT
	ag = aU
	j = aV
k:
	b6 = m.G1
	if b6 == 0 {
		goto l
	}
	ah = az
m:
	b8 = m.G1
	if b8 == 0 {
		goto n
	}
	ai = ah
	Q = ag
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	aj = ai
q:
	cb = m.G1
	if cb == 0 {
		goto r
	}
	R = aj
s:
	cd = m.G1
	a0 = 0
	if base.B2i32(cd == a0)|base.B2i32(n == a0) != 0 {
		goto t
	}
	aQ = ae
u:
	cf = m.G1
	if cf == 0 {
		aA = R
		af = aQ
		goto d
	}
	a2 = R
	bA = aQ
v:
	cg = m.G1
	if cg == 0 {
		goto w
	}
	a4 = a2
	bB = bA
x:
	aA = a4
	af = bB
d:
	ci = m.G1
	if ci == 0 {
		goto y
	}
	ak = aA
	al = P
z:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(n == 1) != 0 {
		goto A
	}
	aB = ak
B:
	co = m.G1
	if co == 0 {
		E = aB
		goto b
	}
	a6 = aB
	aC = al
	aD = Q
	F = af
C:
	cp = m.G1
	if cp == 0 {
		goto D
	}
	aH = a6
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	am = aH
G:
	cz = m.G1
	if cz == 0 {
		goto H
	}
	bd = aC
	be = aD
I:
	bf = am
	k = bd
	o = be
	aI = I
	bg = J
	p = K
	B = L
	h = N
	i = O
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = m.G1
	if cA == 0 {
		goto K
	}
	aJ = bf
	aK = bg
L:
	cE = m.G1
	if cE == 0 {
		goto M
	}
	an = aJ
	C = aI
	ao = aK
N:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(n == 3) != 0 {
		goto O
	}
	ap = an
P:
	cK = m.G1
	if cK == 0 {
		goto Q
	}
	S = ap
	T = C
	D = ao
	l = B
R:
	cO = m.G1
	if S != 0 {
		goto S
	}
	bi = 1
T:
	if bi != 0 {
		goto U
	}
	bk = S
V:
	cT = m.G1
	if cT == 0 {
		goto W
	}
	U = bk
	ar = T
	as = p
X:
	cU = m.G1
	if cU == 0 {
		goto Y
	}
	V = ar
	W = as
Z:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(n == 5) != 0 {
		goto aa
	}
	aM = U
ab:
	c0 = m.G1
	if c0 == 0 {
		X = aM
		Y = V
		Z = W
		aa = l
		ab = h
		ac = i
		goto c
	}
	at = aM
	bm = V
	bn = W
ac:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	au = bm
	av = bn
	aw = h
	ax = i
ae:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(n == 6) != 0 {
		goto af
	}
	bo = at
ag:
	X = bo
	Y = au
	Z = av
	aa = l
	ab = aw
	ac = ax
c:
	da = m.G1
	if da == 0 {
		goto ah
	}
ai:
	ad = X
	bp = Y
	bq = Z
	br = aa
	bs = ab
	bt = ac
aj:
	db = m.G1
	if db == 0 {
		goto ak
	}
al:
	E = ad
b:
	dd = m.G1
	if dd == 0 {
		goto am
	}
an:
	ay = E
ao:
	df = m.G1
	if df == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + -64
	bG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dw = *(*int64)(unsafe.Add(a, uint32(e)+44))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+60))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = bH
	G = bU
	H = bI
	aR = bJ
	aS = bK
	aT = bL
	aU = bM
	I = bN
	J = bO
	aV = bP
	K = bQ
	L = bR
	N = bT
	O = bS
	ae = dw
	goto g
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = z
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = x
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - -64
	m.StepsLeft = b
	return 0
h:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	n = b1
	goto i
j:
	b3 = m.G0
	aW = b3 - 16
	m.G0 = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	aY = 0
	az = aY
	c = b4
	P = aX
	ag = base.B2i32(b5&4 == aY)
	j = aW
	goto k
l:
	if ag != 0 {
		ay = az
		goto ao
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ah = base.B2i32(b7 == 0)
	goto m
n:
	if ah != 0 {
		a6 = ah
		aC = P
		aD = ag
		F = ae
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ai = base.B2i32(aZ == 0)
	Q = aZ
	goto o
p:
	if ai != 0 {
		ca = *(*int32)(unsafe.Add(a, uint32(d)+24))
		aj = base.B2i32(ca < 5)
		goto q
	}
	dx = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	aA = ai
	af = dx
	goto d
r:
	if aj != 0 {
		a2 = aj
		bA = ae
		goto v
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	R = cc
	goto s
t:
	a1 = 0
	m.StepsLeft = b - 1
	dy = Fn1715(m, R, a1)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		q = R
		r = P
		s = Q
		t = I
		u = J
		v = K
		w = L
		x = N
		y = O
		A = ae
		z = a1
		goto a
	}
	aQ = dy
	goto u
w:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+52))
	a3 = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	dz = *(*int64)(unsafe.Add(a, uint32(a3)+24))
	a4 = a3
	bB = dz
	goto x
y:
	cj = *(*int32)(unsafe.Add(a, uint32(P)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = cj
	al = ck
	goto z
A:
	m.StepsLeft = b - 1
	cm = Fn2975(m, ak, af, al)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cn = m.G1
	if cn == a5 {
		q = ak
		r = al
		s = Q
		t = I
		u = J
		v = K
		w = L
		x = N
		y = O
		A = af
		z = a5
		goto a
	}
	aB = cm
	goto B
D:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cq != 0 {
		goto aq
	}
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a8 <= 0 {
		goto as
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = 0
	ba = a8
	aE = a9
	aF = a9
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aE+cs))))
	if ct == 0 {
		goto au
	}
	aG = ba
av:
	bb = aE + 1
	if bb < aG {
		ba = aG
		aE = bb
		aF = aF + 4
		goto at
	}
	E = 0
	goto b
aw:
	aH = cr
	goto E
aq:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cr = base.B2i32(a7 != 3)
	if a7 != 3 {
		goto aw
	}
	goto ar
as:
	E = 0
	goto b
au:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aF+cu))) = -1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = cv
	goto av
F:
	m.StepsLeft = b - 1
	cx = Fn2823(m, d, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		q = aH
		r = aC
		s = aD
		t = I
		u = J
		v = K
		w = L
		x = N
		y = O
		A = F
		z = 2
		goto a
	}
	am = cx
	goto G
H:
	if am != 0 {
		E = am
		goto b
	}
	bc = 0
	bd = bc
	be = bc
	goto I
K:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if !(cB <= k) {
		cC = *(*int32)(unsafe.Add(a, uint32(c)+24))
		cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC+k))))
		aJ = 0
		aK = cD
		goto L
	}
	E = 0
	goto b
M:
	if aK != 0 {
		ad = aJ
		bp = aI
		bq = p
		br = B
		bs = h
		bt = i
		goto aj
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aL
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(o+cF))) = aL
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aL
	cG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	an = cG
	C = j + 8
	ao = j + 12
	goto N
O:
	m.StepsLeft = b - 1
	cI = Fn2824(m, c, an, k, ao, C)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		q = an
		r = k
		s = o
		t = C
		u = ao
		v = p
		w = B
		x = h
		y = i
		A = F
		z = 3
		goto a
	}
	ap = cI
	goto P
Q:
	if ap != 0 {
		X = ap
		Y = C
		Z = p
		aa = B
		ab = h
		ac = i
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bh != 0 {
		cL = *(*int32)(unsafe.Add(a, uint32(d)+8))
		cM = *(*int32)(unsafe.Add(a, uint32(j)+8))
		cN = *(*int32)(unsafe.Add(a, uint32(c)+76))
		S = cN
		T = cL
		D = bh
		l = cM
		goto R
	}
	X = 0
	Y = C
	Z = p
	aa = B
	ab = h
	ac = i
	goto c
S:
	bi = cO
	goto T
U:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(n == 4) != 0 {
		goto ax
	}
	aq = S
ay:
	cS = m.G1
	if aq != 0 {
		goto az
	}
	bj = 1
aA:
	if bj == 0 {
		X = aq
		Y = T
		Z = p
		aa = l
		ab = h
		ac = i
		goto c
	}
	bk = aq
	goto V
ax:
	m.StepsLeft = b - 1
	cQ = Fn2840(m, c)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		q = S
		r = k
		s = o
		t = T
		u = D
		v = p
		w = l
		x = h
		y = i
		A = F
		z = 4
		goto a
	}
	aq = cQ
	goto ay
az:
	bj = cS
	goto aA
W:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+84))
	U = o + T
	ar = bl
	as = base.B2i32(bl == 0)
	goto X
Y:
	if as != 0 {
		at = U
		bm = ar
		bn = as
		goto ac
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+76))
	V = cV
	W = cW
	goto Z
aa:
	m.StepsLeft = b - 1
	cY = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, W, U, 8, D, l, 1307)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		q = U
		r = k
		s = o
		t = V
		u = D
		v = W
		w = l
		x = h
		y = i
		A = F
		z = 5
		goto a
	}
	aM = cY
	goto ab
ad:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	au = c4
	av = c2
	aw = c6
	ax = c3
	goto ae
af:
	m.StepsLeft = b - 1
	c8 = m.T0[aw].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, au, at, 8, D, l, av, ax, 1307)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		q = at
		r = k
		s = o
		t = au
		u = D
		v = av
		w = l
		x = aw
		y = ax
		A = F
		z = 6
		goto a
	}
	bo = c8
	goto ag
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	goto ai
ak:
	dc = base.B2i32(ad == 0)
	if ad == 0 {
		bf = ad
		k = k + 1
		o = o + 4
		aI = bp
		bg = dc
		p = bq
		B = br
		h = bs
		i = bt
		goto J
	}
	goto al
am:
	de = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = de & -5
	goto an
ap:
	if G < 0 {
		goto aB
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dk <= G {
		goto aC
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+G<<2)))
	by = ay
	bz = dm
aD:
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	aP = by
e:
	m.G0 = j + 16
	m.StepsLeft = b
	return aP
aB:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = aN
	dg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dg <= aN {
		aP = ay
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = 0
	aO = dh
	bv = aN
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(aO)))
	bw = bv + di
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	bx = bu + 1
	dj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bx < dj {
		bu = bx
		aO = aO + 4
		bv = bw
		goto aE
	}
	aP = ay
	goto e
aC:
	by = 25
	bz = 0
	goto aD
}
func Fn3011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bz, bA, bB, bC, bD, d, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, k, al, aJ, G, g, am, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, bS, bT, bU, bV, bW, bX, bY, o, bZ, b0, aS, an, C int32
	var b1, aT, aU, aV, aW, ao, aX, N, aY, h, ap, aZ, l, b2, a0, O int32
	var H, aq, a1, a2, b3, a3, a4, ar, b4, P, as, e, Q, a5, at, b5 int32
	var au, I, a6, b6, a7, R, av, a8, S, n, c, i, b7, T, b8, b9 int32
	var U, ca, cb, V, cc, a9, cd, ce, aw, cf, cg, ch, ci, cj, ba, bb int32
	var bc, ck, cl, W, cm, bd, cn, be, co, cp, J, cq, bf, cr, cs, ct int32
	var X, cu, cv, Y, cw, cx, cy, cz, ax, cA, bg, bh, p, K, cB, cC int32
	var bi, bj, Z, bk, bl, ay, bm, bn, az, bo, aa, aA, aB, aC, aD, aE int32
	var cD, cE, cF, D, cG, ab, bp, bq, br, ac, E, F, q, ad, ae, af int32
	var cH, aF, cI, cJ, ag, cK, cL, ah, cM, cN, cO, aG, cP, cQ, cR, cS int32
	var cT, bs, bt, bu, aH, cU, cV, aI, cW, cX, bv, bw, cY, bx, ai, cZ int32
	var r, s, t, u, v, w, x, y, z, c0, c1, c2, c3, c4, c5, f int32
	var c6, c7, c8 int32
	var c9, by, A, aj, L, ak, B int64
	_, _, _, _ = cg, ci, cQ, cS
	j = 0
	bz = m.G1
	if bz == 2 {
		goto h
	}
	k = l0
	al = l1
	aJ = l2
	G = l3
	g = l4
	am = l5
	aK = j
	aL = j
	aM = j
	aN = j
	aO = j
	aP = j
	aQ = j
	aR = j
	by = 0
i:
	bS = m.G1
	if bS == 2 {
		goto j
	}
	o = j
k:
	bZ = m.G1
	if bZ == 0 {
		goto l
	}
	an = aJ
	C = aO
m:
	b1 = m.G1
	if b1 == 0 {
		goto n
	}
	aU = aK
	aV = aM
	aW = aQ
	ao = aR
o:
	aX = an
	N = aU
	aY = aL
	h = aV
	ap = aN
	aZ = aP
	l = aW
	A = by
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = m.G1
	if b2 == 0 {
		goto q
	}
	e = aX
	Q = N
	a5 = aY
	at = aZ
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	S = Q
	n = a5
	c = ap
	i = at
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
	T = S
v:
	b8 = m.G1
	if b8 == 0 {
		goto w
	}
	U = T
x:
	ca = m.G1
	if ca == 0 {
		goto y
	}
	V = U
z:
	cc = m.G1
	a9 = 0
	if base.B2i32(cc == a9)|base.B2i32(o == a9) != 0 {
		goto A
	}
	aw = V
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	bb = aw
D:
	bc = bb
E:
	ck = m.G1
	if ck == 0 {
		goto F
	}
	W = bc
G:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(o == 1) != 0 {
		goto H
	}
I:
	be = W
J:
	co = m.G1
	if co == 0 {
		goto K
	}
	J = be
L:
	cq = m.G1
	if J != 0 {
		goto M
	}
	bf = 1
N:
	if bf == 0 {
		Y = J
		goto c
	}
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(o == 2) != 0 {
		goto O
	}
	X = J
P:
	cu = m.G1
	if cu == 0 {
		goto Q
	}
	Y = X
c:
	cw = m.G1
	if cw != 0 {
		goto R
	}
	aj = base.I64_extend_i32_u(c) << 1
S:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(o == 3) != 0 {
		goto T
	}
	ax = h
U:
	cA = m.G1
	if cA == 0 {
		goto V
	}
	bg = l
W:
	bh = Y
	p = ax
	K = bg
	L = aj
X:
	cB = m.G1
	if cB == 0 {
		goto Y
	}
	aE = bh
Z:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(o == 4) != 0 {
		goto aa
	}
	D = n
ab:
	cG = m.G1
	if cG == 0 {
		goto ac
	}
	bq = e
	br = aE
ad:
	ac = bq
	E = br
	F = D
	q = p
	ad = c
	ae = i
	af = K
	ak = L
d:
	cH = m.G1
	if cH != 0 {
		goto ae
	}
	aF = base.B2i32(q == C)
af:
	cI = m.G1
	if cI == 0 {
		goto ag
	}
	ag = aF
ah:
	cK = m.G1
	if cK == 0 {
		goto ai
	}
	ah = ag
aj:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(o == 5) != 0 {
		goto ak
	}
	aG = E
al:
	cP = m.G1
	if cP == 0 {
		goto am
	}
	bt = ah
an:
	bu = bt
	aH = aG
ao:
	cU = m.G1
	if cU == 0 {
		goto ap
	}
	aI = bu
aq:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(o == 6) != 0 {
		goto ar
	}
as:
	bv = aH
at:
	if F != 101 {
		goto au
	}
	bw = 0
av:
	cY = m.G1
	if cY != 0 {
		goto aw
	}
	bx = bw
ax:
	ai = bx
b:
	cZ = m.G1
	if cZ == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + -64
	bD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+48))
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+52))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bE
	al = bR
	aJ = bF
	G = bG
	g = bH
	am = bI
	aK = bJ
	aL = bK
	aM = bL
	aN = bM
	aO = bN
	aP = bO
	aQ = bP
	aR = bQ
	by = c9
	goto i
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = z
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ao
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - -64
	m.StepsLeft = b
	return 0
j:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	o = bY
	goto k
l:
	b0 = m.G0
	aS = b0 + -64
	m.G0 = aS
	an = base.B2i32(0 < g)
	C = aS
	goto m
n:
	aT = 0
	if an == aT {
		ai = aT
		goto b
	}
	aU = 0
	aV = C
	aW = 64
	ao = g - 1
	goto o
q:
	a0 = N + 1
	if a0 < g {
		goto az
	}
	O = a0
aA:
	H = N
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(G+H))))
	a1 = 0
	a2 = base.B2i32(a1 <= aq)
	if a2 == a1 {
		goto aC
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(k+aq))))
	a3 = 0
	a4 = base.B2i32(b3 == a3)
	if a4 == a3 {
		goto aD
	}
	ar = H + 1
	b4 = base.B2i32(ar != O)
	if ar != O {
		H = ar
		goto aB
	}
	P = O
	as = b4
e:
	e = P
	Q = base.B2i32(P != g)
	a5 = aq
	at = as
	goto r
az:
	O = g
	goto aA
aC:
	P = H
	as = a2
	goto e
aD:
	P = H
	as = a4
	goto e
s:
	if Q == 0 {
		goto aE
	}
	au = e + 1
	if g <= au {
		R = au
		av = e
		goto f
	}
	I = au
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(G+I))))
	if 0 <= a6 {
		goto aG
	}
aH:
	a7 = I + 1
	if a7 != g {
		I = a7
		goto aF
	}
	R = g
	av = ao
f:
	a8 = R - e
	S = base.B2i32(a8 <= l)
	n = R
	c = a8
	i = av
	goto t
aE:
	ac = e
	E = Q
	F = 0
	q = h
	ad = ap
	ae = at
	af = l
	ak = A
	goto d
aI:
	R = I
	av = I - 1
	goto f
aG:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(k+a6))))
	if b6 == 0 {
		goto aI
	}
	goto aH
u:
	if S != 0 {
		bh = S
		p = h
		K = l
		L = A
		goto X
	}
	T = base.B2i32(h == C)
	goto v
w:
	if T != 0 {
		be = T
		goto J
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[12]))
	U = base.B2i32(b9 == 0)
	goto x
y:
	if U != 0 {
		bc = U
		goto E
	}
	cb = *(*int32)(unsafe.Add(a, _consts[13]))
	V = cb
	goto z
A:
	m.StepsLeft = b - 1
	cd = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		r = k
		s = e
		t = V
		u = n
		v = h
		w = c
		x = i
		y = l
		B = A
		z = 0
		goto a
	}
	aw = cd
	goto B
C:
	cg = 18699368
	ch = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = ch - aw
	ci = 18699404
	cj = *(*int32)(unsafe.Add(a, _consts[15]))
	ba = cj - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = ba
	bb = ba
	goto D
F:
	cl = *(*int32)(unsafe.Add(a, _consts[16]))
	W = cl
	goto G
H:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cn = m.G1
	if cn == bd {
		r = k
		s = e
		t = W
		u = n
		v = h
		w = c
		x = i
		y = l
		B = A
		z = bd
		goto a
	}
	goto I
K:
	cp = *(*int32)(unsafe.Add(a, _consts[35]))
	J = cp
	goto L
M:
	bf = cq
	goto N
O:
	m.StepsLeft = b - 1
	cs = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		r = k
		s = e
		t = J
		u = n
		v = h
		w = c
		x = i
		y = l
		B = A
		z = 2
		goto a
	}
	X = cs
	goto P
Q:
	cv = base.B2i32(X == 0)
	if X == 0 {
		Y = cv
		goto c
	}
	ai = 7
	goto b
R:
	aj = A
	goto S
T:
	m.StepsLeft = b - 1
	cy = Fn1669(m, aj)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		r = k
		s = e
		t = Y
		u = n
		v = h
		w = c
		x = i
		y = l
		B = aj
		z = 3
		goto a
	}
	ax = cy
	goto U
V:
	if ax == 0 {
		ai = 7
		goto b
	}
	bg = c << 1
	goto W
Y:
	cC = base.B2i32(c <= 0)
	if c <= 0 {
		aD = cC
		goto g
	}
	bi = e + G
	bj = 0
	if e+1 != n {
		goto aJ
	}
	aA = bj
aK:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+bi))))
	if uint32((aB-65)&255) < 26 {
		goto aL
	}
	aC = aB
aM:
	*(*uint8)(unsafe.Add(a, uint32(aA+p))) = uint8(aC)
	aD = aC
g:
	aE = aD
	goto Z
aJ:
	Z = bj
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = Z + p
	bl = Z + bi
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if uint32((ay-65)&255) < 26 {
		goto aO
	}
	bm = ay
aP:
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(bm)
	bn = 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bl+bn))))
	if uint32((az-65)&255) < 26 {
		goto aQ
	}
	bo = az
aR:
	*(*uint8)(unsafe.Add(a, uint32(bk+bn))) = uint8(bo)
	aa = Z + 2
	if c&2147483646 != aa {
		Z = aa
		goto aN
	}
	if c&1 == 0 {
		aD = aa
		goto g
	}
	aA = aa
	goto aK
aO:
	bm = ay | 32
	goto aP
aQ:
	bo = az | 32
	goto aR
aL:
	aC = aB | 32
	goto aM
aa:
	m.StepsLeft = b - 1
	cE = m.T0[am].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, al, 0, p, c, e, n)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		r = k
		s = e
		t = aE
		u = n
		v = p
		w = c
		x = i
		y = K
		B = L
		z = 4
		goto a
	}
	D = cE
	goto ab
ac:
	ab = i + 2
	if g <= ab {
		ac = e
		E = ab
		F = D
		q = p
		ad = c
		ae = i
		af = K
		ak = L
		goto d
	}
	bp = base.B2i32(D == 0)
	if D == 0 {
		aX = bp
		N = ab
		aY = D
		h = p
		ap = c
		aZ = i
		l = K
		A = L
		goto p
	}
	bq = bp
	br = ab
	goto ad
ae:
	aF = k
	goto af
ag:
	if aF != 0 {
		bv = E
		goto at
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[12]))
	ag = base.B2i32(cJ == 0)
	goto ah
ai:
	if ag != 0 {
		bu = ag
		aH = E
		goto ao
	}
	cL = *(*int32)(unsafe.Add(a, _consts[13]))
	ah = cL
	goto aj
ak:
	m.StepsLeft = b - 1
	cN = m.T0[ah].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		r = ah
		s = ac
		t = E
		u = F
		v = q
		w = ad
		x = ae
		y = af
		B = ak
		z = 5
		goto a
	}
	aG = cN
	goto al
am:
	cQ = 18699368
	cR = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = cR - aG
	cS = 18699404
	cT = *(*int32)(unsafe.Add(a, _consts[15]))
	bs = cT - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = bs
	bt = bs
	goto an
ap:
	cV = *(*int32)(unsafe.Add(a, _consts[16]))
	aI = cV
	goto aq
ar:
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		r = aI
		s = ac
		t = aH
		u = F
		v = q
		w = ad
		x = ae
		y = af
		B = ak
		z = 6
		goto a
	}
	goto as
au:
	bw = F
	goto av
aw:
	bx = bv
	goto ax
ay:
	m.G0 = C - -64
	m.StepsLeft = b
	return ai
}
func Fn3075(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, a0, a1, a2, a3, a4, j, a5, a6, a7, a8, a9, ba, bb, t, f int32
	var u, ao, ap, aq, ar, bc, bd, be, bf, bg, bh, bi, h, bj, bk, as int32
	var K, bl, at, g, i, e, A, bm, L, bn, B, N, bo, au, bp, bq int32
	var O, P, br, av, b, d, bs, x, bt, aw, bu, ax, bv, bw, bx, by int32
	var k, ay, bz, Q, az, bA, bB, bC, aA, aB, bD, bE, R, S, l, C int32
	var bF, aC, bG, T, aD, bH, bI, aE, bJ, bK, U, aF, aG, V, W, bL int32
	var aH, D, X, bM, bN, bO, bP, aI, E, Y, bQ, aJ, y, bR, aK, aL int32
	var aM, Z, aN, aO, aP, aQ, aR, aS, aT, aa, v, aU, aV, ab, ac, bS int32
	var z, aW, aX, ad, bT, aY, F, ae, bU, af, ag, bV, bW, ah, bX, aZ int32
	var ai, aj, ak, bY, bZ, G, H, b0, b1, b2, I, al, am, an, b3, b4 int32
	var b5, n, o, p, q, r, b6, b7, b8, b9, ca, cb, s, cc, cd, ce int32
	var J int64
	w = 0
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	t = l0
	f = l1
	u = l2
	ao = w
	ap = w
	aq = w
	ar = w
i:
	bc = m.G1
	if bc == 2 {
		goto j
	}
	h = w
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	g = ao
	i = ap
	e = aq
	A = ar
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	B = t
	N = A
o:
	bo = m.G1
	au = 0
	if base.B2i32(bo == au)|base.B2i32(h == au) != 0 {
		goto p
	}
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	O = B
	P = N
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	av = P
u:
	b = O
	d = av
v:
	bs = m.G1
	if bs == 0 {
		goto w
	}
	x = f
x:
	bt = m.G1
	if x != 0 {
		goto y
	}
	aw = 1
z:
	if aw != 0 {
		goto A
	}
B:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
D:
	by = m.G1
	if by == 0 {
		goto E
	}
	l = x
	C = g
F:
	bF = m.G1
	if bF == 0 {
		goto G
	}
	D = l
	X = C
H:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
J:
	bO = m.G1
	if bO == 0 {
		goto K
	}
	aI = D
L:
	E = aI
	Y = X
M:
	bQ = m.G1
	if bQ == 0 {
		goto N
	}
	F = E
	ae = Y
O:
	bU = m.G1
	if bU == 0 {
		goto P
	}
	ag = F
Q:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
S:
	ah = ag
b:
	bX = m.G1
	if bX == 0 {
		goto T
	}
	aZ = b
	ai = ah
	aj = ae
	ak = d
U:
	bY = m.G1
	if bY == 0 {
		goto V
	}
	G = aZ
	H = ai
W:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
Y:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	I = G
	al = H
	am = aj
	an = ak
c:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	m.StepsLeft = c
	return
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 28
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+24))
	t = a5
	f = a6
	u = a7
	ao = a8
	ap = bb
	aq = a9
	ar = ba
	goto i
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = r
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = i
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 28
	m.StepsLeft = c
	return
j:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	h = bi
	goto k
l:
	bk = m.G0
	as = bk - 32
	m.G0 = as
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K&8192 != 0 {
		goto ad
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t+12)))
	at = bl
ae:
	g = K
	i = at
	e = as
	A = base.B2i32(0 <= f)
	goto m
ad:
	at = int32(uint32(K)>>15) & 127
	goto ae
n:
	if A != 0 {
		O = t
		P = A
		goto s
	}
	L = f + i
	if 0 <= L {
		b = t
		d = L
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0 - i
	bn = *(*int32)(unsafe.Add(a, _consts[38]))
	B = bn
	N = L
	goto o
p:
	m.StepsLeft = c - 1
	Fn3993(m, B, 16894625, e)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		n = B
		o = f
		p = g
		q = N
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if 536870911 <= uint32(f) {
		aZ = O
		ai = f
		aj = g
		ak = P
		goto U
	}
	av = f
	goto u
w:
	if b == 0 {
		I = b
		al = f
		am = g
		an = d
		goto c
	}
	if g&2048|b&3 != 0 {
		I = b
		al = f
		am = g
		an = d
		goto c
	}
	x = base.B2i32(g&16415 != 16389)
	goto x
y:
	aw = bt
	goto z
A:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 1) != 0 {
		goto af
	}
ag:
	goto B
af:
	m.StepsLeft = c - 1
	Fn7564(m, b)
	a = m.M
	c = m.StepsLeft
	ax = 1
	bv = m.G1
	if bv == ax {
		n = b
		o = x
		p = g
		q = d
		r = ax
		goto a
	}
	goto ag
C:
	m.StepsLeft = c - 1
	Fn3058(m, b)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		n = b
		o = x
		p = g
		q = d
		r = 2
		goto a
	}
	goto D
E:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k&8192 != 0 {
		goto ah
	}
	if k&16777216 != 0 {
		goto ai
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+16)))
	R = k
	S = bE
d:
	l = R
	C = base.B2i32(d < S)
	goto F
ah:
	if k&31 == 26 {
		goto aj
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Q = bz
ak:
	az = 66584576
	if Q&az != az {
		goto al
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA+16))))
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = bC
	aB = bB - 12
am:
	R = aA
	S = int32(uint32(aB) >> 2)
	goto d
aj:
	if k&131072 != 0 {
		goto an
	}
	ay = 1610612736
ao:
	Q = ay
	goto ak
an:
	ay = 1879048193
	goto ao
al:
	aA = k
	aB = int32(uint32(Q)>>17) & 508
	goto am
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	R = k
	S = bD
	goto d
G:
	if C != 0 {
		E = l
		Y = C
		goto M
	}
	if l&8192 != 0 {
		goto ap
	}
	if l&16777216 != 0 {
		goto aq
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	U = bK
e:
	aF = base.I32_div_s(U, int32(2))
	aG = 16
	if aG < aF {
		goto ar
	}
	V = aG
as:
	W = 536870911 - d
	bL = base.I32_div_s(W, int32(2))
	if V < W {
		goto at
	}
	aH = bL
au:
	D = d + aH
	X = W
	goto H
ap:
	if l&31 == 26 {
		goto av
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+8)))
	T = bG
aw:
	aD = 66584576
	if T&aD != aD {
		goto ax
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH+16))))
	aE = bI - 12
ay:
	U = int32(uint32(aE) >> 2)
	goto e
av:
	if l&131072 != 0 {
		goto az
	}
	aC = 1610612736
aA:
	T = aC
	goto aw
az:
	aC = 1879048193
	goto aA
ax:
	aE = int32(uint32(T)>>17) & 508
	goto ay
aq:
	bJ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	U = bJ
	goto e
ar:
	V = aF
	goto as
at:
	aH = V
	goto au
I:
	m.StepsLeft = c - 1
	Fn3076(m, b, D)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		n = b
		o = D
		p = X
		q = d
		r = 3
		goto a
	}
	goto J
K:
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = bP
	goto L
N:
	if i < d {
		goto aB
	}
	z = E
	aW = Y
aC:
	if d < i {
		ad = z
		goto f
	}
	if z&8192 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d + 1
	ad = z
f:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b
	if ad&8192 != 0 {
		goto aE
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aY = bT
aF:
	*(*int32)(unsafe.Add(a, uint32(aY+d<<2))) = u
	F = base.B2i32(u == 0)
	ae = aW
	goto O
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b
	aJ = d - i
	y = aJ + 1
	if E&8192 != 0 {
		goto aG
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aK = bR
aH:
	if y == 0 {
		ac = y
		goto g
	}
	aL = i<<2 + aK
	aM = y & 7
	if aM != 0 {
		goto aI
	}
	aT = aL
	aa = y
aJ:
	if uint32(aJ) < 7 {
		ac = aa
		goto g
	}
	v = aT
	aU = aa
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	J = 8589934594
	*(*int64)(unsafe.Add(a, uint32(v))) = J
	*(*int64)(unsafe.Add(a, uint32(v+24))) = J
	*(*int64)(unsafe.Add(a, uint32(v+16))) = J
	aV = 8
	*(*int64)(unsafe.Add(a, uint32(v+aV))) = J
	ab = aU - aV
	if ab != 0 {
		v = v + 32
		aU = ab
		goto aK
	}
	ac = ab
g:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 28
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	z = bS
	aW = ac
	goto aC
aG:
	aK = b + 12
	goto aH
aI:
	Z = aL
	aN = y
	aO = aM
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 2
	aP = Z + 4
	aQ = 1
	aR = aN - aQ
	aS = aO - aQ
	if aS != 0 {
		Z = aP
		aN = aR
		aO = aS
		goto aL
	}
	aT = aP
	aa = aR
	goto aJ
aD:
	aX = d<<15 + 32768 | z&-4161537
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	ad = aX
	goto f
aE:
	aY = b + 12
	goto aF
P:
	if F != 0 {
		ah = F
		goto b
	}
	af = u & 3
	if af != 0 {
		ah = af
		goto b
	}
	ag = af
	goto Q
R:
	m.StepsLeft = c - 1
	Fn4467(m, b, u)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		n = b
		o = ag
		p = ae
		q = d
		r = 4
		goto a
	}
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 28
	m.G0 = e + 32
	m.StepsLeft = c
	return
V:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	bZ = *(*int32)(unsafe.Add(a, _consts[38]))
	G = bZ
	H = e + 16
	goto W
X:
	m.StepsLeft = c - 1
	Fn3993(m, G, 16862727, H)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		n = G
		o = H
		p = aj
		q = ak
		r = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = c - 1
	Fn4103(m, I)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		n = I
		o = al
		p = am
		q = an
		r = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3651(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, cc, cd, ce, cf, cg, d, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, f, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, cB int32
	var cC, cD, cE, cF, cG, cH, F, cI, cJ, a1, a2, a3, a4, cK, V, a5 int32
	var k, r, cL, cM, w, a6, a7, W, cN, X, a8, Y, a9, cO, G, cP int32
	var Z, cQ, cR, ba, cS, bb, cT, bc, bd, cU, aa, be, bf, bg, bh, bi int32
	var bj, g, l, n, bk, bl, ab, ac, ad, ae, bm, bn, af, bo, ag, o int32
	var p, bp, bq, br, cV, bs, cW, bt, bu, H, bv, ah, bw, bx, I, h int32
	var by, s, ai, aj, cX, bz, bA, bB, t, bC, q, bD, v, x, cY, cZ int32
	var J, j, c0, bE, c1, c2, y, c3, c4, c5, ak, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, z, al, am, K, L, bN, c6, bO, c7, c8, c9, da, db int32
	var bP, dc, dd, an, bQ, de, df, dg, dh, di, dj, dk, bR, dl, dm, N int32
	var bS, bT, bU, dn, ao, ap, do, bV, dp, dq, dr, ds, dt, du, dv, dw int32
	var bW, dx, dy, dz, bX, dA, dB, aq, O, i, P, A, u, dC, dD, ar int32
	var Q, bY, R, B, dE, S, dF, T, C, D, E, as, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, dG, U, dH, dI, b9, dJ, at, au, dK, av int32
	var ca, aw, cb, dL, dM, dN, dO, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, dP, dQ, dR, dS, dT, dU, e, dV, dW, dX int32
	_ = dM
	c = 0
	cc = m.G1
	if cc == 2 {
		goto f
	}
	f = l0
	aI = c
	aJ = c
	aK = c
	aL = c
	aM = c
	aN = c
	aO = c
	aP = c
	aQ = c
	aR = c
	aS = c
	aT = c
	aU = c
	aV = c
	aW = c
	aX = c
	aY = c
	aZ = c
	a0 = c
g:
	cB = m.G1
	if cB == 2 {
		goto h
	}
	F = c
i:
	cI = m.G1
	if cI == 0 {
		goto j
	}
	V = aI
	a5 = aL
	k = aO
	r = aW
k:
	cL = m.G1
	if cL == 0 {
		goto l
	}
	bh = V
	bi = aJ
	bj = a5
	g = aM
	l = aP
	n = aQ
	bk = aR
	bl = aS
	ab = aX
	ac = aY
	ad = aZ
	ae = a0
m:
	bm = bh
	bn = bi
	af = aK
	bo = bj
	ag = aN
	o = bk
	p = bl
	bp = aT
	bq = aU
	br = aV
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto o
	}
	I = bm
	h = bn
	by = bo
	s = bp
	ai = bq
	aj = br
p:
	cX = m.G1
	if cX == 0 {
		goto q
	}
	bz = I
	bA = by
	bB = ai
r:
	t = bz
	bC = af
	q = bA
	bD = ag
	v = bB
	x = aj
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = m.G1
	if cY == 0 {
		goto t
	}
	J = bC
	j = bD
u:
	c0 = m.G1
	bE = 0
	if base.B2i32(c0 == bE)|base.B2i32(F == bE) != 0 {
		goto v
	}
	y = J
w:
	c3 = m.G1
	if c3 == 0 {
		goto x
	}
y:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(F == 1) != 0 {
		goto z
	}
A:
	dB = m.G1
	if dB == 0 {
		goto B
	}
	aq = t
	O = y
	i = q
	P = j
	A = v
	u = x
c:
	dC = m.G1
	if dC == 0 {
		goto C
	}
	b4 = aq
	b5 = h
	b6 = O
	b7 = P
	b8 = s
D:
	dG = m.G1
	if dG == 0 {
		goto E
	}
	av = f
	ca = b4
	aw = b5
	cb = l
F:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(F == 2) != 0 {
		goto G
	}
d:
	dO = m.G1
	if dO == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
f:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 80
	cg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	co = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = ch
	aI = cA
	aJ = ci
	aK = cj
	aL = ck
	aM = cl
	aN = cm
	aO = cn
	aP = co
	aQ = cp
	aR = cq
	aS = cr
	aT = cs
	aU = ct
	aV = cu
	aW = cv
	aX = cw
	aY = cx
	aZ = cy
	a0 = cz
	goto g
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aH
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = ae
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 80
	m.StepsLeft = b
	return
h:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	F = cH
	goto i
j:
	cJ = m.G0
	a1 = 16
	a2 = cJ - a1
	m.G0 = a2
	a3 = f + 8
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	cK = *(*int32)(unsafe.Add(a, uint32(f+a1)))
	V = base.B2i32(cK <= a4)
	a5 = a3
	k = a2
	r = a4
	goto k
l:
	if V != 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f+20)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	a7 = a6 & 2048
	if a7 != 0 {
		goto J
	}
	W = 0
	cN = m.G0
	X = cN - 16
	m.G0 = X
	a8 = *(*int32)(unsafe.Add(a, _consts[39]))
	if a8 == W {
		goto K
	}
	G = a8
L:
	if G != 0 {
		goto M
	}
N:
	Z = G
e:
	m.StepsLeft = b - 1
	cQ = Fn4448(m, Z)
	a = m.M
	b = m.StepsLeft
	ba = cQ
O:
	m.StepsLeft = b - 1
	Fn4543(m, ba, w)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + 16
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	bb = cS
P:
	if bb&8192 != 0 {
		goto Q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(w+20)))
	bc = cT
R:
	bd = f + 28
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	aa = cU & 2
	if aa != 0 {
		goto S
	}
	be = 4
T:
	bf = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bg = 1
	bh = bf
	bi = aa
	bj = a7
	g = be
	l = bc
	n = int32(uint32(aa) >> (uint(bg) % 32))
	bk = bf - bg
	bl = 0
	ab = cM
	ac = bd
	ad = f + 20
	ae = f + 24
	goto m
J:
	bb = a6
	goto P
U:
	cR = *(*int32)(unsafe.Add(a, uint32(G+328)))
	ba = cR
	goto O
K:
	Y = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = Y
	if Y == 0 {
		Z = W
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	if a9 == 0 {
		Z = W
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	G = cO
	goto L
M:
	cP = *(*int32)(unsafe.Add(a, _consts[41]))
	if cP == 0 {
		goto U
	}
	goto N
Q:
	bc = w + 12
	goto R
S:
	be = 8
	goto T
o:
	bs = 2
	cW = base.I32_div_s(o-p, bs)
	bt = l + (p+cW)<<(uint(n)%32)<<(uint(bs)%32)
	bu = 0
	H = base.B2i32(g == bu)
	if H == bu {
		goto V
	}
W:
	bv = o << (uint(n) % 32) << 2
	ah = l + bv
	if H == 0 {
		goto X
	}
Y:
	if H == 0 {
		goto Z
	}
aa:
	bw = 1
	bx = o - bw
	I = base.B2i32(p <= bx)
	h = H
	by = bv
	s = ah
	ai = bw
	aj = bx
	goto p
V:
	base.MemoryCopy(m, k+8, bt, g)
	goto W
X:
	base.MemoryCopy(m, bt, ah, g)
	goto Y
Z:
	base.MemoryCopy(m, ah, k+8, g)
	goto aa
q:
	if I != 0 {
		bz = p
		bA = p
		bB = 1
		goto r
	}
	aq = I
	O = af
	i = p
	P = ag
	A = ai
	u = aj
	goto c
t:
	cZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	J = cZ
	j = l + t<<(uint(n)%32)<<2
	goto u
v:
	m.StepsLeft = b - 1
	c1 = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, j, s, f)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ax = f
		ay = t
		az = h
		aA = J
		aB = q
		aC = j
		aD = l
		aE = s
		aF = v
		aG = x
		aH = 0
		goto a
	}
	y = c1
	goto w
x:
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ab != c4 {
		goto y
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c5&1 != 0 {
		goto ab
	}
	ak = y
ac:
	if ak == 0 {
		goto ad
	}
	if ak < 0 {
		goto ae
	}
	bL = q
	bM = j
af:
	z = t + 1
	al = bL
	am = bM
	K = v
ag:
	L = o - K
	bN = base.B2i32(L < z)
	if L < z {
		aq = z
		O = bN
		i = al
		P = am
		A = K
		u = L
		goto c
	}
	t = z
	bC = bN
	q = al
	bD = am
	v = K
	x = L
	goto s
ab:
	ak = 0 - y
	goto ac
ad:
	if h == 0 {
		goto ah
	}
ai:
	bF = l + x<<(uint(n)%32)<<2
	if h == 0 {
		goto aj
	}
ak:
	if h == 0 {
		goto al
	}
	bH = j
am:
	z = t
	al = q
	am = bH
	K = v + 1
	goto ag
ah:
	base.MemoryCopy(m, k+8, j, g)
	goto ai
aj:
	base.MemoryCopy(m, j, bF, g)
	goto ak
al:
	bG = k + 8
	base.MemoryCopy(m, bF, bG, g)
	bH = bG
	goto am
ae:
	if h == 0 {
		goto an
	}
ao:
	bI = l + q<<(uint(n)%32)<<2
	if h == 0 {
		goto ap
	}
aq:
	if h == 0 {
		goto ar
	}
	bK = j
as:
	bL = q + 1
	bM = bK
	goto af
an:
	base.MemoryCopy(m, k+8, j, g)
	goto ao
ap:
	base.MemoryCopy(m, j, bI, g)
	goto aq
ar:
	bJ = k + 8
	base.MemoryCopy(m, bI, bJ, g)
	bK = bJ
	goto as
z:
	bO = 0
	c7 = m.G1
	if c7 == 2 {
		goto at
	}
	an = f
	bQ = bO
au:
	de = m.G1
	if de == 2 {
		goto av
	}
	bR = bO
aw:
	dl = m.G1
	if dl == 0 {
		goto ax
	}
	ao = an
	ap = bQ
ay:
	do = m.G1
	bV = 0
	if base.B2i32(do == bV)|base.B2i32(bR == bV) != 0 {
		goto az
	}
aA:
	dq = m.G1
	if dq == 0 {
		goto aB
	}
aC:
	bX = 1
	dA = m.G1
	if dA == bX {
		ax = f
		ay = t
		az = h
		aA = y
		aB = q
		aC = j
		aD = l
		aE = s
		aF = v
		aG = x
		aH = bX
		goto a
	}
	goto A
at:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 8
	db = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bP)))
	dd = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	an = dc
	bQ = dd
	goto au
aD:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ao
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = ap
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 8
	goto aC
av:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bR = dk
	goto aw
ax:
	dm = m.G0
	N = dm - 16
	m.G0 = N
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(an+28))))
	if bS&1 != 0 {
		goto aE
	}
	bT = 16844650
aF:
	*(*int32)(unsafe.Add(a, uint32(N))) = bT
	if bS&2 != 0 {
		goto aG
	}
	bU = 17013876
aH:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bU
	dn = *(*int32)(unsafe.Add(a, _consts[42]))
	ao = dn
	ap = N
	goto ay
aE:
	bT = 16782965
	goto aF
aG:
	bU = 16781083
	goto aH
az:
	m.StepsLeft = b - 1
	Fn3993(m, ao, 16899838, ap)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto aD
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if o <= u {
		T = O
		C = P
		D = s
		goto b
	}
	dD = base.B2i32(o <= i)
	if o <= i {
		T = i
		C = dD
		D = s
		goto b
	}
	ar = o
	Q = i
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = l + Q<<(uint(n)%32)<<2
	if h == 0 {
		goto aJ
	}
aK:
	R = ar<<(uint(n)%32)<<2 + l
	if h == 0 {
		goto aL
	}
aM:
	if h == 0 {
		goto aN
	}
aO:
	B = ar - 1
	dE = base.B2i32(B <= u)
	if B <= u {
		T = Q
		C = dE
		D = R
		goto b
	}
	S = Q + 1
	dF = base.B2i32(S < B)
	if S < B {
		ar = B
		Q = S
		goto aI
	}
	T = S
	C = dF
	D = R
b:
	E = i + A
	as = base.B2i32(r < i)
	if as == 0 {
		goto aP
	}
	b0 = T
aQ:
	b1 = i - 1
	if r < i {
		goto aR
	}
	b2 = o
aS:
	if r < i {
		goto aT
	}
	b3 = E
aU:
	bm = E
	bn = as
	af = b0
	bo = b1
	ag = C
	o = b2
	p = b3
	bp = D
	bq = A
	br = u
	goto n
aJ:
	base.MemoryCopy(m, k+8, bY, g)
	goto aK
aL:
	base.MemoryCopy(m, bY, R, g)
	goto aM
aN:
	base.MemoryCopy(m, R, k+8, g)
	goto aO
aV:
	b4 = E
	b5 = as
	b6 = bZ
	b7 = C
	b8 = D
	goto D
aP:
	bZ = base.B2i32(r <= E)
	if r <= E {
		goto aV
	}
	b0 = bZ
	goto aQ
aR:
	b2 = b1
	goto aS
aT:
	b3 = p
	goto aU
E:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if dH&32 != 0 {
		goto aW
	}
	dI = *(*int32)(unsafe.Add(a, uint32(U+20)))
	b9 = dI
aX:
	dJ = *(*int32)(unsafe.Add(a, uint32(b9+i<<(uint(n)%32)<<2)))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = dJ
	at = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = at
	au = f + 20
	dK = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = dK + 1
	av = at << (uint(n) % 32)
	ca = at
	aw = U
	cb = au
	goto F
aW:
	b9 = U + 12
	goto aX
G:
	m.StepsLeft = b - 1
	dM = Fn3097(m, aw, av)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		ax = av
		ay = ca
		az = aw
		aA = b6
		aB = i
		aC = b7
		aD = cb
		aE = b8
		aF = A
		aG = u
		aH = 2
		goto a
	}
	goto d
H:
	m.G0 = k + 16
	goto I
}
func Fn3665(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bN, bO, bP, bQ, bR, o, bS, bT, bU, bV, bW, z, aS, X, aT int32
	var p, bX, bY, bZ, b0, b1, b2, b3, q, b4, b5, Y, aU, b6, Z, aV int32
	var b7, b8, A, r, b9, ca, aa, aW, cb, aX, cc, cd, B, aY, aZ, ce int32
	var a0, C, ab, cf, a1, D, cg, ch, ci, cj, ck, i, cl, cm, cn, co int32
	var cp, cq, E, ac, ad, ae, af, a2, cr, cs, ct, cu, cv, cw, cx, a3 int32
	var cy, cz, ag, cA, a4, cB, cC, a5, cD, cE, cF, cG, cH, cI, cJ, j int32
	var cK, cL, cM, a6, cN, ah, cO, ai, aj, cP, k, cQ, cR, cS, cT, cU int32
	var s, cV, cW, cX, cY, cZ, a7, a8, a9, ak, F, c0, c1, c2, c3, c4 int32
	var c5, c6, G, c7, c8, ba, c9, da, t, H, I, db, bb, dc, bc, dd int32
	var de, al, df, J, dg, bd, K, dh, di, be, dj, u, dk, bf, bg, am int32
	var an, dl, dm, dn, bh, do, bi, dp, ao, ap, aq, ar, dq, dr, ds, dt int32
	var du, dv, v, dw, dx, dy, bj, bk, dz, w, dA, L, dB, dC, dD, dE int32
	var dF, dG, as, dH, dI, dJ, bl, bm, N, dK, dL, dM, dN, dO, dP, dQ int32
	var at, dR, dS, bn, au, bo, dT, O, av, bp, aw, bq, dU, ax, br, bs int32
	var ay, dV, l, d, c, bt, dW, bu, dX, dY, dZ, bv, bw, d0, bx, by int32
	var d1, P, az, d2, bz, d3, d4, aA, d5, bA, d6, d7, aB, d8, bB, d9 int32
	var ea, bC, bD, bE, eb, ec, ed, ee, ef, eg, aC, eh, ei, ej, bF, ek int32
	var aD, el, em, aE, en, eo, ep, eq, er, es, g, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, aF, aG, bG, n, aH, aI, x, aJ, aK, eC, eD, eE int32
	var eF, eG, eH, eI, Q, eJ, eK, bH, f, eL, eM, R, eN, bI, bJ, eO int32
	var eP, S, eQ, eR, eS, bK, eT, aL, eU, bL, aM, aN, eV, eW, eX, eY int32
	var aO, aP, aQ, aR, eZ, e0, e1, e2, e3, e4, h, e5, e6, e7, e8, bM int32
	var e9, T, U, V, W, fa, fb, fc, fd, fe, ff, y, fg, fh, fi int32
	var fj, fk int64
	_ = eW
	e = 0
	bN = m.G1
	if bN == 2 {
		goto l
	}
	z = l0
	aS = e
	X = e
	aT = e
	p = e
m:
	bX = m.G1
	if bX == 2 {
		goto n
	}
	q = e
o:
	b4 = m.G1
	if b4 == 0 {
		goto p
	}
	A = aS
	r = aT
q:
	b9 = m.G1
	if b9 == 0 {
		goto r
	}
	C = A
	ab = X
s:
	cf = m.G1
	a1 = 0
	if base.B2i32(cf == a1)|base.B2i32(q == a1) != 0 {
		goto t
	}
	ah = C
u:
	cO = m.G1
	if cO == 0 {
		bM = ah
		goto v
	}
	ai = ah
	aj = ab
w:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
	w = ai
y:
	dA = m.G1
	if dA != 0 {
		goto z
	}
	L = r + 12
A:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(q == 2) != 0 {
		goto B
	}
	aD = L
C:
	el = m.G1
	if el == 0 {
		goto D
	}
	aE = p
E:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(q == 3) != 0 {
		goto F
	}
G:
	bM = w
v:
	e9 = m.G1
	if e9 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	bT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	z = bS
	aS = bV
	X = bW
	aT = bT
	p = bU
	goto m
a:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = W
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = V
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 20
	m.StepsLeft = b
	return 0
n:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	q = b3
	goto o
p:
	b5 = m.G0
	Y = 16
	aU = b5 - Y
	m.G0 = aU
	b6 = m.G0
	Z = b6 - Y
	m.G0 = Z
	aV = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aV
	b7 = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	m.StepsLeft = b - 1
	b8 = Fn8588(m, b7)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + Y
	A = base.B2i32(b8 != 0)
	r = aU
	goto q
r:
	if A != 0 {
		ai = A
		aj = X
		goto w
	}
	ca = m.G0
	aa = ca - 16
	m.G0 = aa
	aW = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aW
	cb = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	m.StepsLeft = b - 1
	aX = Fn8605(m, cb)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		goto I
	}
	B = 0
J:
	m.G0 = aa + 16
	aY = 0
	aZ = base.B2i32(B&1 == aY)
	if aZ == aY {
		goto K
	}
	m.StepsLeft = b - 1
	ce = Fn7945(m, B)
	a = m.M
	b = m.StepsLeft
	a0 = ce
L:
	C = a0
	ab = aZ
	goto s
I:
	cc = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+32)))
	B = cd
	goto J
K:
	a0 = B<<8 | 14
	goto L
t:
	D = 0
	cg = m.G1
	if cg == 2 {
		goto M
	}
	E = z
	ac = C
	ad = D
	ae = D
	af = 1976
	a2 = D
N:
	cr = m.G1
	if cr == 2 {
		goto O
	}
	a3 = D
P:
	cy = m.G1
	if cy == 0 {
		goto Q
	}
	ag = a2
R:
	cA = m.G1
	a4 = 0
	if base.B2i32(cA == a4)|base.B2i32(a3 == a4) != 0 {
		goto S
	}
	a5 = E
T:
	cD = m.G1
	if cD == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cN = m.G1
	if cN == 1 {
		T = C
		U = ab
		V = p
		W = 0
		goto a
	}
	ah = a6
	goto u
M:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 24
	ck = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	co = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	E = cl
	ac = cm
	ad = cn
	ae = co
	af = cp
	a2 = cq
	goto N
V:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ag
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 24
	a6 = 0
	goto f
O:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	a3 = cx
	goto P
Q:
	m.StepsLeft = b - 1
	cz = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	ag = cz
	goto R
S:
	m.StepsLeft = b - 1
	cB = Fn3843(m, E, ac, ad, ae, af, ag)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto V
	}
	a5 = cB
	goto T
U:
	a6 = a5
	goto f
x:
	k = 0
	cQ = m.G1
	if cQ == 2 {
		goto W
	}
	a7 = k
	a8 = k
	a9 = k
	ak = k
	F = k
X:
	c0 = m.G1
	if c0 == 2 {
		goto Y
	}
	G = k
Z:
	c7 = m.G1
	if c7 == 0 {
		goto aa
	}
	t = a7
	H = a8
	I = a9
ab:
	db = m.G1
	if H != 0 {
		goto ac
	}
	bb = 1
ad:
	if bb != 0 {
		goto ae
	}
	J = t
af:
	dg = m.G1
	if dg == 0 {
		goto ag
	}
	K = H
ah:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(G == 1) != 0 {
		goto ai
	}
	u = J
aj:
	dk = m.G1
	if dk == 0 {
		goto ak
	}
	am = K
	an = F
al:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(G == 2) != 0 {
		goto am
	}
	bh = ak
an:
	do = m.G1
	if do == 0 {
		goto ao
	}
ap:
	bi = u
aq:
	dp = m.G1
	if dp == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bk = 1
	dz = m.G1
	if dz == bk {
		T = ai
		U = aj
		V = p
		W = bk
		goto a
	}
	w = bj
	goto y
W:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 20
	cU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	cW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	a7 = cV
	a8 = cW
	a9 = cX
	ak = cZ
	F = cY
	goto X
c:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ar
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ak
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 20
	bj = 0
	goto g
Y:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	G = c6
	goto Z
aa:
	c8 = m.G0
	ba = c8 - 16
	m.G0 = ba
	c9 = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	da = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	t = c9
	H = base.B2i32(da == 0)
	I = ba
	goto ab
ac:
	bb = db
	goto ad
ae:
	dc = m.G1
	bc = 0
	if base.B2i32(dc == bc)|base.B2i32(G == bc) != 0 {
		goto as
	}
	al = t
at:
	df = m.G1
	if df == 0 {
		bi = al
		goto aq
	}
	J = al
	goto af
as:
	m.StepsLeft = b - 1
	dd = Fn4463(m, t, 8199, 24)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		ao = t
		ap = H
		aq = F
		ar = 0
		goto c
	}
	al = dd
	goto at
ag:
	bd = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bd
	K = bd
	goto ah
ai:
	m.StepsLeft = b - 1
	di = Fn4462(m, K, J, 7, 24)
	a = m.M
	b = m.StepsLeft
	be = 1
	dj = m.G1
	if dj == be {
		ao = J
		ap = K
		aq = F
		ar = be
		goto c
	}
	u = di
	goto aj
ak:
	bf = u + 20
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = u + 12
	*(*int64)(unsafe.Add(a, uint32(bg))) = 0
	am = bf
	an = bg
	goto al
am:
	m.StepsLeft = b - 1
	dm = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		ao = u
		ap = am
		aq = an
		ar = 2
		goto c
	}
	bh = dm
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = bh
	goto ap
ar:
	m.G0 = I + 16
	bj = bi
	goto g
z:
	L = aj
	goto A
B:
	dC = m.G1
	if dC == 2 {
		goto au
	}
	bl = 0
	bm = e
	N = L
av:
	dK = m.G1
	if dK == 2 {
		goto aw
	}
	at = e
ax:
	dR = m.G1
	if dR == 0 {
		goto ay
	}
	d = bl
	c = bm
	bt = e
az:
	dW = m.G1
	if dW == 0 {
		goto aA
	}
	az = d
aB:
	d2 = m.G1
	bz = 0
	if base.B2i32(d2 == bz)|base.B2i32(at == bz) != 0 {
		goto aC
	}
	aA = az
aD:
	d5 = m.G1
	if d5 == 0 {
		goto aE
	}
	bA = aA
aF:
	d6 = m.G1
	if d6 == 0 {
		goto aG
	}
	aB = N
aH:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(at == 1) != 0 {
		goto aI
	}
aJ:
	ea = m.G1
	if ea == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ek = m.G1
	if ek == 1 {
		T = w
		U = L
		V = p
		W = 2
		goto a
	}
	aD = bF
	goto C
au:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 12
	dG = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(as)))
	dI = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bl = dJ
	bm = dI
	N = dH
	goto av
i:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = bE
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bD
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = c
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 12
	bF = 0
	goto h
aw:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	at = dQ
	goto ax
ay:
	dS = m.G0
	bn = 16
	au = dS - bn
	m.G0 = au
	bo = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(au))) = bo
	dT = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	O = 0
	av = *(*int32)(unsafe.Add(a, uint32(dT+bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bp & 2147418113
	if aw == 858980353 {
		l = O
		goto b
	}
	if aw == 1145307137 {
		l = O
		goto b
	}
	if bp&2 == 0 {
		goto aL
	}
	bs = av
	ay = aw
aM:
	if ay == 858980353 {
		l = O
		goto b
	}
	if ay == 1145307137 {
		l = O
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bs-4)))
	l = dV
b:
	d = l
	c = au
	bt = base.B2i32(l == 0)
	goto az
aL:
	bq = av
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bq-4)))
	ax = dU & -4
	br = *(*int32)(unsafe.Add(a, uint32(ax)))
	if br&2 == 0 {
		bq = ax
		goto aN
	}
	bs = ax
	ay = br & 2147418113
	goto aM
aA:
	if bt != 0 {
		bA = d
		goto aF
	}
	bu = d & 3
	switch bu - 1 {
	case 0:
		goto aO
	default:
	case 2:
		goto aP
	}
	if d&255 != 14 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	dY = 2
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dY)
	P = d
d:
	az = P
	goto aB
j:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	d1 = 3
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d1)
	P = d
	goto d
aP:
	d0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d0)
	bx = d & -4
	fk = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = fk
	by = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = by
	P = by
	goto d
aO:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dZ)
	bv = d & -4
	fj = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = fj
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bw
	P = bw
	goto d
aQ:
	if bu != 0 {
		goto j
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d)))
	if dX&31 != 20 {
		goto j
	}
	goto aR
aC:
	m.StepsLeft = b - 1
	d3 = Fn6424(m, c, N)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		bC = az
		bD = N
		bE = 0
		goto i
	}
	aA = d3
	goto aD
aE:
	m.G0 = c + 16
	bF = aA
	goto h
aG:
	d7 = *(*int32)(unsafe.Add(a, _consts[44]))
	aB = d7
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn3993(m, aB, 16845497, 0)
	a = m.M
	b = m.StepsLeft
	bB = 1
	d9 = m.G1
	if d9 == bB {
		bC = bA
		bD = aB
		bE = bB
		goto i
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	em = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aE = em
	goto E
F:
	eo = m.G1
	if eo == 2 {
		goto aS
	}
	aF = aD
	aG = z
	bG = 0
	n = 1990
	aH = aE
	aI = w
	x = 3169
	aJ = e
	aK = e
aT:
	eC = m.G1
	if eC == 2 {
		goto aU
	}
	Q = e
aV:
	eJ = m.G1
	if eJ == 0 {
		goto aW
	}
	f = bG
aX:
	eL = m.G1
	if eL == 0 {
		goto aY
	}
	R = aG
aZ:
	eN = m.G1
	bI = 0
	if base.B2i32(eN == bI)|base.B2i32(Q == bI) != 0 {
		goto a0
	}
a1:
	eP = m.G1
	if eP == 0 {
		goto a2
	}
	S = R
a3:
	eQ = m.G1
	if eQ == 0 {
		goto a4
	}
a5:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(Q == 1) != 0 {
		goto a6
	}
	aL = n
a7:
	eU = m.G1
	if eU == 0 {
		goto a8
	}
	aM = S
	aN = x
a9:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(Q == 2) != 0 {
		goto ba
	}
bb:
	eY = m.G1
	if eY == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 36
	es = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(g)))
	eu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ex = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ey = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ez = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aF = eA
	aG = et
	bG = ey
	n = eB
	aH = ew
	aI = ex
	x = ez
	aJ = eu
	aK = ev
	goto aT
k:
	e8 = m.G1
	if e8 == 1 {
		T = w
		U = aD
		V = aE
		W = 3
		goto a
	}
	goto G
e:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aR
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = f
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 36
	goto k
aU:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	Q = eI
	goto aV
aW:
	eK = m.G0
	bH = eK - 32
	m.G0 = bH
	f = bH
	goto aX
aY:
	if n != 0 {
		S = aG
		goto a3
	}
	eM = *(*int32)(unsafe.Add(a, _consts[44]))
	R = eM
	goto aZ
a0:
	bJ = 0
	m.StepsLeft = b - 1
	Fn3993(m, R, 16840403, bJ)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		aO = R
		aP = n
		aQ = x
		aR = bJ
		goto e
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	goto a5
a6:
	m.StepsLeft = b - 1
	eS = Fn6413(m, n, aI, aF, aH)
	a = m.M
	b = m.StepsLeft
	bK = 1
	eT = m.G1
	if eT == bK {
		aO = S
		aP = n
		aQ = x
		aR = bK
		goto e
	}
	aL = eS
	goto a7
a8:
	bL = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bL
	aM = f + 8
	aN = bL
	goto a9
ba:
	m.StepsLeft = b - 1
	eW = Fn8784(m, 4743, aM, aL, aN)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		aO = aM
		aP = aL
		aQ = aN
		aR = 2
		goto e
	}
	goto bb
bc:
	m.G0 = f + 32
	goto k
H:
	m.G0 = r + 16
	m.StepsLeft = b
	return bM
}
func Fn4243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, cp, cq, cr, cs, ct, u, cu, cv, cw, cx, cy, cz, cA, a9, d int32
	var C, v, av, ba, q, cB, cC, cD, cE, cF, cG, cH, e, cI, cJ, aw int32
	var I, n, cK, bb, bc, bd, cL, cM, ax, cN, be, cO, cP, bf, l, cQ int32
	var ay, cR, cS, cT, cU, cV, az, cW, cX, cY, r, bg, bh, cZ, c0, c1 int32
	var c2, c3, c4, c5, J, c6, c7, bi, Z, D, c8, c9, da, K, db, bj int32
	var dc, bk, dd, de, aA, df, L, dg, bl, dh, bm, di, aB, dj, aa, dk int32
	var dl, dm, bn, dn, do, bo, ab, bp, dp, dq, dr, bq, ds, ac, ad, ae int32
	var dt, du, dv, dw, dx, dy, aC, dz, dA, dB, br, bs, dC, af, dD, bt int32
	var dE, ag, dF, bu, dG, dH, dI, dJ, dK, bv, dL, dM, w, bw, dN, dO int32
	var dP, dQ, dR, dS, dT, bx, dU, dV, aD, dW, dX, aE, dY, by, bz, dZ int32
	var d0, bA, bB, d1, d2, d3, d4, d5, d6, d7, bC, d8, d9, ea, bD, eb int32
	var c, ec, aF, aG, E, ed, bE, ee, ef, eg, eh, ei, bF, ej, ek, x int32
	var bG, el, em, en, eo, ep, eq, er, bH, es, et, aH, eu, ev, aI, ew int32
	var bI, bJ, ex, ey, bK, bL, ez, eA, eB, eC, eD, eE, eF, bM, eG, eH int32
	var eI, bN, eJ, aJ, eK, F, eL, ah, N, ai, eM, bO, eN, eO, eP, eQ int32
	var bP, aj, eR, bQ, bR, y, aK, z, eS, ak, aL, aM, eT, eU, eV, bS int32
	var eW, bT, eX, s, eY, eZ, e0, aN, bU, e1, e2, bV, e3, G, o, p int32
	var al, e4, bW, e5, e6, e7, aO, e8, aP, e9, fa, fb, bX, O, fc, fd int32
	var fe, ff, aQ, t, fg, aR, fh, fi, fj, fk, fl, fm, fn, bY, fo, fp int32
	var fq, fr, fs, ft, fu, bZ, fv, b0, b1, P, b2, fw, fx, b3, fy, fz int32
	var b4, aS, fA, fB, fC, fD, fE, fF, b5, fG, fH, fI, fJ, fK, b6, fL int32
	var aT, fM, am, fN, fO, A, fP, b7, fQ, fR, fS, an, fT, ao, fU, fV int32
	var fW, ap, fX, b8, b9, fY, fZ, ca, aU, H, f0, cb, cc, cd, aV, aW int32
	var f1, aq, f2, f3, f4, f5, Q, R, S, T, f6, f7, f8, aX, aY, aZ int32
	var a0, f9, ga, gb, U, ar, V, W, gc, gd, ce, X, as, ge, cf, a1 int32
	var gf, cg, ch, at, gg, gh, gi, ci, cj, ck, a2, gj, gk, gl, gm, gn int32
	var gp, gq, a3, gr, gs, gt, au, a4, a5, gu, gv, gw, gx, gy, gz, gA int32
	var a6, gB, cl, gC, gD, a7, gE, cm, gF, gG, cn, co, gH, gI, gJ, gK int32
	var gL, gM, a8, gN, gO, gP, gQ, gR, f, g, h, i, j, k, gS, gT int32
	var gU, gV, gW, gX, B, gY, gZ, g0 int32
	Y = 0
	cp = m.G1
	if cp == 2 {
		goto q
	}
	a9 = l0
	d = l1
	C = l2
	v = l3
	av = Y
	ba = Y
	q = Y
r:
	cB = m.G1
	if cB == 2 {
		goto s
	}
	e = Y
t:
	cI = m.G1
	if cI == 0 {
		goto u
	}
	I = a9
	n = ba
v:
	cK = m.G1
	if cK|I == 0 {
		goto w
	}
	cN = m.G1
	be = 0
	if base.B2i32(cN == be)|base.B2i32(e == be) != 0 {
		goto x
	}
	bf = av
y:
	l = bf
z:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	af = C
B:
	dD = m.G1
	if dD == 0 {
		goto C
	}
	ag = I
D:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	c = v
F:
	ec = m.G1
	if ec == 0 {
		goto G
	}
	aG = ag
	E = af
H:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	aJ = aG
J:
	eK = m.G1
	if eK == 0 {
		goto K
	}
	F = aJ
L:
	eL = m.G1
	if eL == 0 {
		goto M
	}
	N = F
	ai = E
N:
	eM = m.G1
	if N != 0 {
		goto O
	}
	bO = 1
P:
	if bO != 0 {
		goto Q
	}
	aj = ai
R:
	eR = m.G1
	if eR == 0 {
		goto S
	}
	y = N
	aK = aj
	z = q
T:
	eS = m.G1
	if eS == 0 {
		goto U
	}
	aM = aK
V:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
X:
	eV = m.G1
	if eV == 0 {
		goto Y
	}
	bS = aM
Z:
	eW = m.G1
	if eW == 0 {
		goto aa
	}
	G = y
	o = bS
	p = l
	al = z
ab:
	e4 = m.G1
	if G != 0 {
		goto ac
	}
	bW = 1
ad:
	if bW != 0 {
		goto ae
	}
	aP = al
af:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
	bX = aP
ah:
	O = bX
ai:
	fc = m.G1
	if fc == 0 {
		goto aj
	}
ak:
	fd = m.G1
	if fd == 0 {
		goto al
	}
	aQ = G
	t = O
am:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
	aT = aQ
ao:
	fM = m.G1
	if fM != 0 {
		goto ap
	}
	am = base.B2i32(aT == 0)
aq:
	fN = m.G1
	if fN == 0 {
		goto ar
	}
	A = am
as:
	fP = m.G1
	if A != 0 {
		goto at
	}
	b7 = 1
au:
	if b7 != 0 {
		goto av
	}
	ao = p
aw:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
	ap = ao
ay:
	fX = m.G1
	if fX == 0 {
		goto az
	}
	b8 = A
	b9 = ap
aA:
	fY = m.G1
	if fY == 0 {
		goto aB
	}
	ca = b9
aC:
	aU = b8
	H = ca
g:
	f0 = m.G1
	if f0 == 0 {
		goto aD
	}
	cc = aU
aE:
	cd = cc
	aV = H
	aW = t
aF:
	f1 = m.G1
	if f1 == 0 {
		goto aG
	}
	aq = cd
aH:
	f2 = m.G1
	if f2 == 0 {
		goto aI
	}
aJ:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(e == 11) != 0 {
		goto aK
	}
d:
	f5 = m.G1
	if f5 == 0 {
		goto aL
	}
	Q = aq
	R = o
	S = aV
	T = aW
e:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(e == 12) != 0 {
		goto aM
	}
aN:
	f8 = m.G1
	if f8 == 0 {
		goto aO
	}
	aX = Q
	aY = R
	aZ = S
	a0 = T
aP:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(e == 13) != 0 {
		goto aQ
	}
aR:
	gb = m.G1
	if gb == 0 {
		goto aS
	}
	U = aX
	ar = aY
	V = aZ
	W = a0
f:
	gc = m.G1
	if gc == 0 {
		goto aT
	}
	at = ar
aU:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(e == 14) != 0 {
		goto aV
	}
aW:
	gi = m.G1
	if gi == 0 {
		goto aX
	}
	ci = U
	cj = at
	ck = V
	a2 = W
aY:
	gj = m.G1
	if gj == 0 {
		goto aZ
	}
a0:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 15) != 0 {
		goto a1
	}
a2:
	gR = m.G1
	if gR == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 28
	ct = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	cv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a9 = cu
	d = cA
	C = cv
	v = cw
	av = cx
	ba = cy
	q = cz
	goto r
a:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = k
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = j
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 28
	m.StepsLeft = b
	return 0
s:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	e = cH
	goto t
u:
	cJ = m.G0
	aw = cJ - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = C
	I = base.B2i32(v != 2)
	n = aw
	goto v
w:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[45]))
	if bc < bb {
		ax = bb
		goto h
	}
	bd = bc & 16777215
	cL = *(*int32)(unsafe.Add(a, _consts[9]))
	if cL <= bd {
		ax = 0
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bd<<4)+uint32(_consts[10])))
	ax = cM
h:
	l = ax
	goto z
x:
	m.StepsLeft = b - 1
	cO = Fn3572(m, v)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		f = I
		g = C
		h = v
		i = av
		j = q
		k = 0
		goto a
	}
	bf = cO
	goto y
A:
	ay = 0
	cR = m.G1
	if cR == 2 {
		goto a4
	}
	r = C
	bg = ay
	bh = ay
a5:
	cZ = m.G1
	if cZ == 2 {
		goto a6
	}
	J = ay
a7:
	c6 = m.G1
	if c6 == 0 {
		goto a8
	}
	Z = bg
	D = bh
a9:
	c8 = m.G1
	if c8 == 0 {
		goto ba
	}
	K = Z
bb:
	db = m.G1
	if K != 0 {
		goto bc
	}
	bj = 1
bd:
	if bj != 0 {
		goto be
	}
	L = K
bf:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(J == 1) != 0 {
		goto bg
	}
	aB = r
bh:
	dj = m.G1
	if dj == 0 {
		goto bi
	}
	aa = aB
bj:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(J == 2) != 0 {
		goto bk
	}
	bn = aa
bl:
	dn = m.G1
	if dn == 0 {
		goto bm
	}
	bo = bn
bn:
	ab = bo
	bp = L
bo:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(J == 3) != 0 {
		goto bp
	}
	bq = ab
bq:
	ds = m.G1
	if ds == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bs = 1
	dC = m.G1
	if dC == bs {
		f = I
		g = C
		h = v
		i = l
		j = q
		k = bs
		goto a
	}
	af = br
	goto B
a4:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(az)))
	cX = *(*int32)(unsafe.Add(a, uint32(az)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(az)+4))
	r = cW
	bg = cY
	bh = cX
	goto a5
b:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = ae
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ac
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = D
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 12
	br = 0
	goto i
a6:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	J = c5
	goto a7
a8:
	c7 = m.G0
	bi = c7 - 16
	m.G0 = bi
	Z = base.B2i32(r == 0)
	D = bi
	goto a9
ba:
	if Z != 0 {
		goto j
	}
	if r&3 != 0 {
		goto j
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c9&31 == 5 {
		ab = r
		bp = Z
		goto bo
	}
j:
	da = *(*int32)(unsafe.Add(a, _consts[46]))
	K = da
	goto bb
bc:
	bj = db
	goto bd
be:
	dc = m.G1
	bk = 0
	if base.B2i32(dc == bk)|base.B2i32(J == bk) != 0 {
		goto bs
	}
	aA = K
bt:
	df = m.G1
	if df == 0 {
		goto bu
	}
bv:
	L = aA
	goto bf
bs:
	m.StepsLeft = b - 1
	dd = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		ac = r
		ad = K
		ae = 0
		goto b
	}
	aA = dd
	goto bt
bu:
	*(*int32)(unsafe.Add(a, _consts[46])) = aA
	goto bv
bg:
	bl = 0
	m.StepsLeft = b - 1
	dh = Fn8763(m, r, L, bl, bl, r)
	a = m.M
	b = m.StepsLeft
	bm = 1
	di = m.G1
	if di == bm {
		ac = r
		ad = L
		ae = bm
		goto b
	}
	aB = dh
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aB
	aa = D + 12
	goto bj
bk:
	m.StepsLeft = b - 1
	dl = Fn7606(m, aa)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		ac = aa
		ad = L
		ae = 2
		goto b
	}
	bn = dl
	goto bl
bm:
	do = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bo = do
	goto bn
bp:
	m.StepsLeft = b - 1
	dq = Fn4283(m, ab)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		ac = ab
		ad = bp
		ae = 3
		goto b
	}
	bq = dq
	goto bq
br:
	m.G0 = D + 16
	br = bq
	goto i
C:
	bt = n + 12
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(bt))) = af
	dE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ag = dE
	goto D
E:
	bu = 0
	dG = m.G1
	if dG == 2 {
		goto bw
	}
	w = ag
	bw = bu
bx:
	dN = m.G1
	if dN == 2 {
		goto by
	}
	bx = bu
bz:
	dU = m.G1
	if dU == 0 {
		goto bA
	}
	aD = bw
bB:
	dW = m.G1
	if dW == 0 {
		goto bC
	}
	aE = aD
bD:
	dY = m.G1
	by = 0
	if base.B2i32(dY == by)|base.B2i32(bx == by) != 0 {
		goto bE
	}
	bA = w
bF:
	bB = bA
bG:
	d1 = m.G1
	if d1 == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eb = m.G1
	if eb == 1 {
		f = ag
		g = af
		h = v
		i = l
		j = q
		k = 2
		goto a
	}
	c = bD
	goto F
bw:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 8
	dK = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(bv)))
	dM = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	w = dL
	bw = dM
	goto bx
bI:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = w
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aE
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 8
	bD = 0
	goto k
by:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bx = dT
	goto bz
bA:
	dV = *(*int32)(unsafe.Add(a, uint32(w)))
	aD = base.B2i32(dV&18432 == 2048)
	goto bB
bC:
	if aD != 0 {
		bB = w
		goto bG
	}
	m.StepsLeft = b - 1
	dX = Fn6057(m, w)
	a = m.M
	b = m.StepsLeft
	aE = dX
	goto bD
bE:
	bz = 1
	m.StepsLeft = b - 1
	dZ = Fn7532(m, aE, w, bz)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == bz {
		goto bI
	}
	bA = dZ
	goto bF
bH:
	bD = bB
	goto k
G:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aF
	aG = aF
	E = aF
	goto H
I:
	bE = 0
	ee = m.G1
	if ee == 2 {
		goto bJ
	}
	x = E
	bG = bE
bK:
	el = m.G1
	if el == 2 {
		goto bL
	}
	bH = bE
bM:
	es = m.G1
	if es == 0 {
		goto bN
	}
	aH = bG
bO:
	eu = m.G1
	if eu == 0 {
		goto bP
	}
	aI = aH
bQ:
	ew = m.G1
	bI = 0
	if base.B2i32(ew == bI)|base.B2i32(bH == bI) != 0 {
		goto bR
	}
	bK = x
bS:
	bL = bK
bT:
	ez = m.G1
	if ez == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eJ = m.G1
	if eJ == 1 {
		f = aG
		g = E
		h = c
		i = l
		j = q
		k = 3
		goto a
	}
	aJ = bN
	goto J
bJ:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 8
	ei = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(bF)))
	ek = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	x = ej
	bG = ek
	goto bK
bV:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = x
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aI
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 8
	bN = 0
	goto l
bL:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bH = er
	goto bM
bN:
	et = *(*int32)(unsafe.Add(a, uint32(x)))
	aH = base.B2i32(et&18432 == 2048)
	goto bO
bP:
	if aH != 0 {
		bL = x
		goto bT
	}
	m.StepsLeft = b - 1
	ev = Fn6057(m, x)
	a = m.M
	b = m.StepsLeft
	aI = ev
	goto bQ
bR:
	bJ = 1
	m.StepsLeft = b - 1
	ex = Fn7532(m, aI, x, bJ)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == bJ {
		goto bV
	}
	bK = ex
	goto bS
bU:
	bN = bL
	goto l
K:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aJ
	F = base.B2i32(d == 0)
	goto L
M:
	if F != 0 {
		Q = F
		R = E
		S = l
		T = q
		goto e
	}
	if d&3 != 0 {
		Q = F
		R = E
		S = l
		T = q
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah&2048 != 0 {
		Q = F
		R = ah
		S = l
		T = q
		goto e
	}
	N = base.B2i32(ah&16415 != 16389)
	ai = ah
	goto N
O:
	bO = eM
	goto P
Q:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 4) != 0 {
		goto bW
	}
bX:
	eP = m.G1
	if eP != 0 {
		goto bY
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bP = eQ
bZ:
	aj = bP
	goto R
bW:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		f = N
		g = ai
		h = c
		i = l
		j = q
		k = 4
		goto a
	}
	goto bX
bY:
	bP = ai
	goto bZ
S:
	if aj&31 != 12 {
		aX = N
		aY = aj
		aZ = l
		a0 = q
		goto aP
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bR = bQ & -2
	y = bR
	aK = bR
	z = bQ
	goto T
U:
	ak = aK
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 17967856 {
		bS = ak
		goto Z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if aL != 0 {
		ak = aL
		goto b0
	}
	aM = aL
	goto V
W:
	m.StepsLeft = b - 1
	Fn4019(m, y, 17967856)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		f = y
		g = aM
		h = c
		i = l
		j = z
		k = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bT = d + 20
	if z&1 == 0 {
		goto b1
	}
	s = bT
b2:
	eY = *(*int32)(unsafe.Add(a, uint32(s)))
	if eY != 0 {
		U = y
		ar = s
		V = l
		W = z
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if eZ&-3 != 0 {
		U = y
		ar = s
		V = l
		W = z
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if e0 != 0 {
		U = y
		ar = s
		V = l
		W = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s+12))) = l
	aN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bU = aN + 16
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	if e1&32 != 0 {
		goto b3
	}
	bV = bU
b4:
	e3 = *(*int32)(unsafe.Add(a, _consts[47]))
	G = base.B2i32(e3 == 0)
	o = s
	p = bV
	al = aN
	goto ab
b1:
	eX = *(*int32)(unsafe.Add(a, uint32(bT)))
	s = eX
	goto b2
b3:
	e2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = e2
	goto b4
ac:
	bW = e4
	goto ad
ae:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(e == 6) != 0 {
		goto b5
	}
	aO = al
b6:
	e8 = m.G1
	if e8 == 0 {
		O = aO
		goto ai
	}
	aP = aO
	goto af
b5:
	m.StepsLeft = b - 1
	e6 = Fn8092(m, 2373, p, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		f = G
		g = o
		h = c
		i = p
		j = al
		k = 6
		goto a
	}
	aO = e6
	goto b6
ag:
	m.StepsLeft = b - 1
	fa = Fn9744(m, p)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		f = G
		g = o
		h = c
		i = p
		j = aP
		k = 7
		goto a
	}
	bX = fa
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	goto ak
al:
	if O != 0 {
		cd = G
		aV = p
		aW = O
		goto aF
	}
	fe = 18890484
	ff = *(*int32)(unsafe.Add(a, _consts[48]))
	aQ = fe
	t = ff
	goto am
an:
	aR = 0
	fh = m.G1
	if fh == 2 {
		goto b7
	}
	bY = aR
b8:
	fo = m.G1
	if fo == 2 {
		goto b9
	}
	bZ = aR
ca:
	fv = m.G1
	if fv == 0 {
		goto cb
	}
	b1 = t
	P = bY
	b2 = aR
cc:
	fw = m.G1
	if fw == 0 {
		goto cd
	}
ce:
	fx = m.G1
	b3 = 0
	if base.B2i32(fx == b3)|base.B2i32(bZ == b3) != 0 {
		goto cf
	}
cg:
	fz = m.G1
	if fz != 0 {
		goto ch
	}
	b4 = 1
ci:
	aS = b4
m:
	fA = m.G1
	if fA == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fL = m.G1
	if fL == 1 {
		f = aQ
		g = o
		h = c
		i = p
		j = t
		k = 8
		goto a
	}
	aT = b6
	goto ao
b7:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bY = fn
	goto b8
ck:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	b5 = 4
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + b5
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = P
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + b5
	b6 = 0
	goto n
b9:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	bZ = fu
	goto ca
cb:
	b0 = t - 33
	b1 = b0
	P = 0
	b2 = base.B2i32(15 < uint32(b0))
	goto cc
cd:
	if b2 != 0 {
		aS = P
		goto m
	}
	if int32(1)<<(uint(b1)%32)&33025 == 0 {
		aS = P
		goto m
	}
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn4580(m)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto ck
	}
	goto cg
ch:
	b4 = P
	goto ci
cj:
	b6 = aS
	goto n
ap:
	am = aT
	goto aq
ar:
	if am != 0 {
		b8 = am
		b9 = p
		goto aA
	}
	fO = *(*int32)(unsafe.Add(a, _consts[47]))
	A = base.B2i32(fO == 0)
	goto as
at:
	b7 = fP
	goto au
av:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(e == 9) != 0 {
		goto cl
	}
	an = p
cm:
	fT = m.G1
	if fT == 0 {
		goto cn
	}
	ao = an
	goto aw
cl:
	m.StepsLeft = b - 1
	fR = Fn8092(m, 2373, p, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		f = A
		g = o
		h = c
		i = p
		j = t
		k = 9
		goto a
	}
	an = fR
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	aU = A
	H = an
	goto g
ax:
	m.StepsLeft = b - 1
	fV = Fn9744(m, ao)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		f = A
		g = o
		h = c
		i = ao
		j = t
		k = 10
		goto a
	}
	ap = fV
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	aU = A
	H = ap
	goto g
aB:
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	ca = fZ
	goto aC
aD:
	cb = base.B2i32(H == 0)
	if H == 0 {
		ci = cb
		cj = o
		ck = H
		a2 = t
		goto aY
	}
	cc = cb
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = c
	aq = base.B2i32(c == 0)
	goto aH
aI:
	if aq != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4467(m, d, c)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		f = aq
		g = o
		h = c
		i = aV
		j = aW
		k = 11
		goto a
	}
	goto d
aL:
	m.G0 = n + 16
	m.StepsLeft = b
	return d
aM:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		f = Q
		g = R
		h = c
		i = S
		j = T
		k = 12
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16825788)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		f = aX
		g = aY
		h = c
		i = aZ
		j = a0
		k = 13
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	gd = *(*int32)(unsafe.Add(a, _consts[49]))
	if d == 0 {
		goto o
	}
	if d&3 != 0 {
		goto o
	}
	X = d + 4
c:
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if as == 0 {
		goto co
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if ge&8220 != 0 {
		goto cp
	}
	cg = as
cq:
	ch = cg
cr:
	*(*int32)(unsafe.Add(a, uint32(n))) = ch
	at = gd
	goto aU
o:
	switch d {
	case 0:
		X = 18725124
		goto c
	default:
	case 2:
		goto cs
	case 6:
		goto ct
	}
	if d&1 != 0 {
		goto cu
	}
	ce = 18726620
cv:
	X = ce
	goto c
ct:
	X = 18725120
	goto c
cs:
	X = 18725116
	goto c
cu:
	ce = 18725052
	goto cv
co:
	ch = 0
	goto cr
cp:
	cf = as
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(cf+20)))
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if gf&8220 != 0 {
		cf = a1
		goto cw
	}
	cg = a1
	goto cq
aV:
	m.StepsLeft = b - 1
	Fn3993(m, at, 16996195, n)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		f = U
		g = at
		h = c
		i = V
		j = W
		k = 14
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	goto a0
a1:
	gl = m.G1
	if gl == 2 {
		goto cx
	}
	au = 16865143
	a4 = a2
	a5 = c
cy:
	gu = m.G1
	if gu == 2 {
		goto cz
	}
	a6 = 0
cA:
	gB = m.G1
	cl = 0
	if base.B2i32(gB == cl)|base.B2i32(a6 == cl) != 0 {
		goto cB
	}
	a7 = au
cC:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(a6 == 1) != 0 {
		goto cD
	}
cE:
	gG = m.G1
	if gG == 0 {
		goto cF
	}
cG:
	gQ = m.G1
	if gQ == 1 {
		f = ci
		g = cj
		h = c
		i = ck
		j = a2
		k = 15
		goto a
	}
	goto a2
cx:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 12
	gq = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(a3)))
	gs = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	au = gr
	a4 = gs
	a5 = gt
	goto cy
p:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = co
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cn
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a5
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 12
	goto cG
cz:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	a6 = gA
	goto cA
cB:
	m.StepsLeft = b - 1
	gC = Fn4099(m, au, a4, a5)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		cn = au
		co = 0
		goto p
	}
	a7 = gC
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn4122(m, a7)
	a = m.M
	b = m.StepsLeft
	cm = 1
	gF = m.G1
	if gF == cm {
		cn = a7
		co = cm
		goto p
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, be, bf, bg, bh, bi, w, bj, bk, bl, bm, bn, bo, bp, d, aS int32
	var aT, aL, J, ah, K, bq, br, bs, bt, bu, bv, bw, e, bx, by, aU int32
	var x, ai, c, bz, aV, aW, bA, aj, y, bB, bC, V, bD, aX, bE, bF int32
	var L, bG, bH, bI, ak, al, bJ, aY, bK, bL, W, o, z, p, bM, bN int32
	var am, bO, an, aZ, ao, aM, bP, bQ, aN, aO, bR, a0, A, ap, bS, a1 int32
	var a2, bT, aq, B, bU, bV, X, bW, bX, bY, N, bZ, b0, b1, ar, as int32
	var b2, b3, b4, at, q, O, r, b5, a3, C, au, b6, a4, a5, b7, av int32
	var D, b8, b9, Y, ca, cb, cc, P, cd, ce, cf, aw, ax, cg, ch, ci int32
	var ay, s, Q, t, cj, a6, E, az, ck, a7, a8, cl, aA, F, cm, cn int32
	var Z, co, cp, cq, R, cr, cs, ct, aB, aC, cu, cv, cw, aD, u, S int32
	var v, cx, a9, G, aE, cy, ba, bb, cz, aF, H, cA, cB, aa, cC, cD int32
	var cE, T, cF, cG, cH, aG, aH, cI, cJ, cK, aI, ab, ac, ad, cL, bc int32
	var U, aP, cM, bd, cN, aJ, ae, cO, cP, aK, cQ, cR, cS, af, cT, cU int32
	var cV, aQ, aR, cW, cX, cY, f, g, h, i, j, k, l, n, cZ, c0 int32
	var c1, c2, c3, c4, I, c5, c6, c7 int32
	ag = 0
	be = m.G1
	if be == 2 {
		goto i
	}
	d = l0
	aS = l1
	aT = l2
	aL = l3
	J = ag
	ah = ag
	K = ag
j:
	bq = m.G1
	if bq == 2 {
		goto k
	}
	e = ag
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	x = aS
	ai = aT
	c = aL
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	aj = ai
	y = ah
p:
	bB = m.G1
	if bB == 0 {
		goto q
	}
	V = aj
r:
	bD = m.G1
	aX = 0
	if base.B2i32(bD == aX)|base.B2i32(e == aX) != 0 {
		goto s
	}
t:
	bF = m.G1
	if bF == 0 {
		W = V
		o = J
		z = y
		p = K
		goto b
	}
	L = V
u:
	bG = m.G1
	if bG == 0 {
		goto v
	}
	ak = J
	al = K
w:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
A:
	W = L
	o = ak
	z = y
	p = al
b:
	bM = m.G1
	if bM == 0 {
		goto B
	}
	am = x
C:
	bO = m.G1
	if bO == 0 {
		goto D
	}
	ao = am
	aM = W
E:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
G:
	aN = ao
	aO = aM
h:
	bR = m.G1
	if bR == 0 {
		goto H
	}
	A = aN
	ap = aO
I:
	bS = m.G1
	if bS == 0 {
		goto J
	}
	aq = ap
	B = z
K:
	bU = m.G1
	if bU == 0 {
		goto L
	}
	X = aq
M:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
O:
	bY = m.G1
	if bY == 0 {
		at = X
		q = o
		O = B
		r = p
		goto c
	}
	N = X
P:
	bZ = m.G1
	if bZ == 0 {
		goto Q
	}
	ar = o
	as = p
R:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
T:
	b4 = m.G1
	if b4 == 0 {
		goto U
	}
V:
	at = N
	q = ar
	O = B
	r = as
c:
	b5 = m.G1
	if b5 == 0 {
		goto W
	}
	C = A
	au = at
X:
	b6 = m.G1
	if b6 == 0 {
		goto Y
	}
	av = au
	D = O
Z:
	b8 = m.G1
	if b8 == 0 {
		goto aa
	}
	Y = av
ab:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
ad:
	cc = m.G1
	if cc == 0 {
		ay = Y
		s = q
		Q = D
		t = r
		goto d
	}
	P = Y
ae:
	cd = m.G1
	if cd == 0 {
		goto af
	}
	aw = q
	ax = r
ag:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
ai:
	ci = m.G1
	if ci == 0 {
		goto aj
	}
ak:
	ay = P
	s = aw
	Q = D
	t = ax
d:
	cj = m.G1
	if cj == 0 {
		goto al
	}
	E = C
	az = ay
am:
	ck = m.G1
	if ck == 0 {
		goto an
	}
	aA = az
	F = Q
ao:
	cm = m.G1
	if cm == 0 {
		goto ap
	}
	Z = aA
aq:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 7) != 0 {
		goto ar
	}
as:
	cq = m.G1
	if cq == 0 {
		aD = Z
		u = s
		S = F
		v = t
		goto e
	}
	R = Z
at:
	cr = m.G1
	if cr == 0 {
		goto au
	}
	aB = s
	aC = t
av:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 8) != 0 {
		goto aw
	}
ax:
	cw = m.G1
	if cw == 0 {
		goto ay
	}
az:
	aD = R
	u = aB
	S = F
	v = aC
e:
	cx = m.G1
	if cx == 0 {
		goto aA
	}
	G = E
	aE = aD
aB:
	cy = m.G1
	if cy == 0 {
		goto aC
	}
	aF = aE
	H = S
aD:
	cA = m.G1
	if cA == 0 {
		goto aE
	}
	aa = aF
aF:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 9) != 0 {
		goto aG
	}
aH:
	cE = m.G1
	if cE == 0 {
		aI = aa
		ab = u
		ac = H
		ad = v
		goto f
	}
	T = aa
aI:
	cF = m.G1
	if cF == 0 {
		goto aJ
	}
	aG = u
	aH = v
aK:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 10) != 0 {
		goto aL
	}
aM:
	cK = m.G1
	if cK == 0 {
		goto aN
	}
aO:
	aI = T
	ab = aG
	ac = H
	ad = aH
f:
	cL = m.G1
	if cL == 0 {
		goto aP
	}
	U = d
	aP = G
aQ:
	cM = m.G1
	if cM == 0 {
		goto aR
	}
	aJ = aP
	ae = aI
aS:
	cO = m.G1
	if cO == 0 {
		goto aT
	}
	aK = aJ
aU:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 11) != 0 {
		goto aV
	}
aW:
	cS = m.G1
	if cS == 0 {
		goto aX
	}
	af = aK
aY:
	cT = m.G1
	if cT == 0 {
		goto aZ
	}
	aQ = c
	aR = ac
a0:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 12) != 0 {
		goto a1
	}
a2:
	cY = m.G1
	if cY == 0 {
		goto a3
	}
g:
	m.StepsLeft = b
	return
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 28
	bi = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+24))
	d = bj
	aS = bk
	aT = bl
	aL = bm
	J = bp
	ah = bn
	K = bo
	goto j
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = n
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = j
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 28
	m.StepsLeft = b
	return
k:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	e = bw
	goto l
m:
	by = *(*int32)(unsafe.Add(a, uint32(aL)))
	aU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	x = aU
	ai = base.B2i32(aU == 0)
	c = by
	goto n
o:
	if ai != 0 {
		W = ai
		o = J
		z = ah
		p = K
		goto b
	}
	aV = x & 3
	if aV != 0 {
		W = aV
		o = J
		z = ah
		p = K
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	aj = bA
	y = aW
	goto p
q:
	if aj != 0 {
		L = aj
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	V = bC
	goto r
s:
	m.StepsLeft = b - 1
	Fn4512(m, V, x)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		f = d
		g = x
		h = V
		i = c
		j = J
		k = y
		l = K
		n = 0
		goto a
	}
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(L+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	ak = bI
	al = bH
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, x, ak)
	a = m.M
	b = m.StepsLeft
	aY = 1
	bK = m.G1
	if bK == aY {
		f = d
		g = x
		h = L
		i = c
		j = ak
		k = y
		l = al
		n = aY
		goto a
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	goto A
B:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+78))))
	am = base.B2i32(bN&12 != 4)
	goto C
D:
	if am != 0 {
		aN = am
		aO = W
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aZ = base.B2i32(an == 0)
	if an == 0 {
		aN = an
		aO = aZ
		goto h
	}
	ao = an
	aM = aZ
	goto E
F:
	m.StepsLeft = b - 1
	Fn7979(m, ao, 2561, c)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		f = d
		g = ao
		h = aM
		i = c
		j = o
		k = z
		l = p
		n = 2
		goto a
	}
	goto G
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(d+52)))
	A = a0
	ap = base.B2i32(a0 == 0)
	goto I
J:
	if ap != 0 {
		at = ap
		q = o
		O = z
		r = p
		goto c
	}
	a1 = A & 3
	if a1 != 0 {
		at = a1
		q = o
		O = z
		r = p
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(a2)))
	aq = bT
	B = a2
	goto K
L:
	if aq != 0 {
		N = aq
		goto P
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	X = bV
	goto M
N:
	m.StepsLeft = b - 1
	Fn4512(m, X, A)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		f = d
		g = A
		h = X
		i = c
		j = o
		k = B
		l = p
		n = 3
		goto a
	}
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = b1
	as = b0
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32, int32))(m, A, ar)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		f = d
		g = A
		h = N
		i = c
		j = ar
		k = B
		l = as
		n = 4
		goto a
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(B))) = N
	goto V
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(d+56)))
	C = a3
	au = base.B2i32(a3 == 0)
	goto X
Y:
	if au != 0 {
		ay = au
		s = q
		Q = O
		t = r
		goto d
	}
	a4 = C & 3
	if a4 != 0 {
		ay = a4
		s = q
		Q = O
		t = r
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	av = b7
	D = a5
	goto Z
aa:
	if av != 0 {
		P = av
		goto ae
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = b9
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4512(m, Y, C)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		f = d
		g = C
		h = Y
		i = c
		j = q
		k = D
		l = r
		n = 5
		goto a
	}
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(P+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	aw = cf
	ax = ce
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, C, aw)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		f = d
		g = C
		h = P
		i = c
		j = aw
		k = D
		l = ax
		n = 6
		goto a
	}
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(D))) = P
	goto ak
al:
	a6 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	E = a6
	az = base.B2i32(a6 == 0)
	goto am
an:
	if az != 0 {
		aD = az
		u = s
		S = Q
		v = t
		goto e
	}
	a7 = E & 3
	if a7 != 0 {
		aD = a7
		u = s
		S = Q
		v = t
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(a8)))
	aA = cl
	F = a8
	goto ao
ap:
	if aA != 0 {
		R = aA
		goto at
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = cn
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4512(m, Z, E)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		f = d
		g = E
		h = Z
		i = c
		j = s
		k = F
		l = t
		n = 7
		goto a
	}
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(R+4)))
	ct = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = ct
	aC = cs
	goto av
aw:
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32))(m, E, aB)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		f = d
		g = E
		h = R
		i = c
		j = aB
		k = F
		l = aC
		n = 8
		goto a
	}
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(F))) = R
	goto az
aA:
	a9 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	G = a9
	aE = base.B2i32(a9 == 0)
	goto aB
aC:
	if aE != 0 {
		aI = aE
		ab = u
		ac = S
		ad = v
		goto f
	}
	ba = G & 3
	if ba != 0 {
		aI = ba
		ab = u
		ac = S
		ad = v
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(bb)))
	aF = cz
	H = bb
	goto aD
aE:
	if aF != 0 {
		T = aF
		goto aI
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = cB
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn4512(m, aa, G)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		f = d
		g = G
		h = aa
		i = c
		j = u
		k = H
		l = v
		n = 9
		goto a
	}
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(T+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(T)))
	aG = cH
	aH = cG
	goto aK
aL:
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32, int32))(m, G, aG)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		f = d
		g = G
		h = T
		i = c
		j = aG
		k = H
		l = aH
		n = 10
		goto a
	}
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(H))) = T
	goto aO
aP:
	bc = *(*int32)(unsafe.Add(a, uint32(d+40)))
	U = bc
	aP = base.B2i32(bc == 0)
	goto aQ
aR:
	if aP != 0 {
		goto g
	}
	if U&3 != 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cN = *(*int32)(unsafe.Add(a, uint32(bd)))
	aJ = cN
	ae = bd
	goto aS
aT:
	if aJ != 0 {
		af = aJ
		goto aY
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = cP
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn4512(m, aK, U)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		f = U
		g = aK
		h = ae
		i = c
		j = ab
		k = ac
		l = ad
		n = 11
		goto a
	}
	goto aW
aX:
	m.StepsLeft = b
	return
aZ:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(af+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(af)))
	aQ = cV
	aR = cU
	goto a0
a1:
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32, int32))(m, U, aQ)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		f = U
		g = af
		h = ae
		i = aQ
		j = ab
		k = aR
		l = ad
		n = 12
		goto a
	}
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	goto g
}
func Fn4705(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cL, cM, cN, cO, cP, f, cQ, cR, cS, cT, cU, cV, cW, c, h int32
	var aE, W, bm, aF, bn, cX, cY, cZ, c0, c1, c2, c3, q, c4, c5, bo int32
	var bp, c6, X, d, c7, bq, c8, aG, Y, c9, br, Z, bs, bt, bu, da int32
	var bv, bw, aH, aa, aI, u, r, i, bx, db, by, aJ, dc, aK, dd, bz int32
	var aL, bA, de, ab, df, aM, dg, dh, bB, di, ac, ad, aN, dj, bC, bD int32
	var dk, dl, dm, dn, do, ae, dp, dq, dr, ds, aO, af, ag, bE, dt, du int32
	var dv, dw, dx, dy, dz, ah, dA, dB, j, dC, v, ai, dD, bF, dE, bG int32
	var dF, dG, bH, dH, aP, dI, dJ, w, dK, aQ, dL, dM, bI, dN, dO, aR int32
	var dP, dQ, dR, dS, aS, aT, aU, dT, dU, dV, dW, dX, dY, aj, dZ, d0 int32
	var d1, d2, d3, x, ak, d4, al, k, y, bJ, bK, l, d5, bL, z, aV int32
	var d6, bM, d7, A, d8, bN, aW, d9, aX, ea, bO, aY, bP, eb, am, ec int32
	var aZ, ed, ee, bQ, ef, bR, an, ao, eg, bS, eh, ei, ej, ek, el, ap int32
	var em, en, eo, ep, a0, aq, ar, bT, eq, er, es, et, eu, ev, ew, as int32
	var ex, ey, n, ez, B, at, eA, bU, eB, bV, eC, eD, bW, eE, a1, eF int32
	var eG, C, eH, a2, eI, eJ, bX, eK, eL, a3, eM, eN, eO, eP, a4, a5 int32
	var a6, eQ, eR, eS, eT, eU, eV, au, eW, eX, eY, bY, eZ, e0, a7, bZ int32
	var e1, b0, b1, b2, b3, D, a8, a9, b4, av, e2, b5, ba, e3, b6, aw int32
	var b7, b8, ax, ay, E, az, aA, e4, s, bb, bc, bd, b9, e5, ca, t int32
	var be, bf, e6, aB, bg, bh, bi, e7, e8, e9, fa, cb, e, cc, cd, ce int32
	var cf, fb, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, fc, cs int32
	var fd, ct, cu, cv, fe, cw, ff, cx, cy, cz, F, G, H, I, J, fg int32
	var fh, fi, cA, cB, cC, cD, cE, fj, fk, fl, K, L, N, O, P, Q int32
	var fm, fn, fo, fp, fq, fr, g, fs, ft, fu int32
	var fv, R, cF, o, bj, cG, S, bk, aC, bl, fw, T, fx, aD, cH, cI int64
	var cJ, U, cK, V int64
	var fy, fz, fA float64
	_, _ = dQ, eN
	p = 0
	cL = m.G1
	if cL == 2 {
		goto i
	}
	c = l0
	h = l1
	aE = l2
	W = p
	bm = p
	aF = p
	bn = p
	R = 0
j:
	cX = m.G1
	if cX == 2 {
		goto k
	}
	q = p
l:
	c4 = m.G1
	if c4 == 0 {
		goto m
	}
	X = bm
	d = bn
n:
	c7 = m.G1
	if c7 == 0 {
		goto o
	}
	aG = X
	Y = aF
p:
	c9 = m.G1
	if c9 == 0 {
		goto q
	}
	u = W
	r = aG
	i = Y
	bx = p
	o = R
r:
	db = m.G1
	if db == 0 {
		goto s
	}
	ad = c
	aN = h
t:
	dj = m.G1
	bC = 0
	if base.B2i32(dj == bC)|base.B2i32(q == bC) != 0 {
		goto u
	}
v:
	d3 = m.G1
	if d3 == 0 {
		goto w
	}
	x = ad
	ak = aN
x:
	d4 = m.G1
	if d4 == 0 {
		goto y
	}
	k = x
	y = ak
	bJ = u
	bK = r
	l = i
	bj = o
z:
	d5 = m.G1
	if d5 == 0 {
		goto A
	}
	z = bJ
	aV = bK
B:
	d6 = m.G1
	if d6 == 0 {
		goto C
	}
	A = aV
	S = bj
D:
	d8 = m.G1
	if d8 == 0 {
		goto E
	}
	an = k
	ao = y
F:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(q == 1) != 0 {
		goto G
	}
H:
	e0 = m.G1
	if e0 == 0 {
		goto I
	}
	a7 = an
	bZ = ao
J:
	e1 = m.G1
	if e1 == 0 {
		goto K
	}
	b2 = z
	b3 = A
L:
	D = a7
	a8 = bZ
	a9 = b2
	b4 = b3
	av = l
	bk = S
M:
	e2 = m.G1
	if e2 == 0 {
		goto N
	}
	b7 = b4
	b8 = av
O:
	ax = D
	ay = a8
	E = a9
	az = b7
	aA = b8
	aC = bk
f:
	e4 = m.G1
	if e4|E == 0 {
		cA = ax
		cB = ay
		cC = E
		cD = az
		cE = aA
		cK = aC
		goto P
	}
	s = ax
	bb = ay
	bc = E
	bd = az
	b9 = aA
	bl = aC
Q:
	e5 = m.G1
	if e5 == 0 {
		goto R
	}
	aB = bb
	bg = bc
	bh = bd
	bi = b9
S:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(q == 2) != 0 {
		goto T
	}
	T = bl
U:
	e9 = m.G1
	if e9 == 0 {
		goto V
	}
	cb = bh
	cI = T
W:
	e = s
	cc = aB
	cd = bg
	ce = cb
	cf = bi
	cJ = cI
X:
	fb = m.G1
	if fb == 0 {
		goto Y
	}
	F = e
	G = cc
	H = cd
	I = ce
	J = cf
	U = cJ
b:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(q == 3) != 0 {
		goto Z
	}
aa:
	fi = m.G1
	if fi == 0 {
		goto ab
	}
	cA = F
	cB = G
	cC = H
	cD = I
	cE = J
	cK = U
P:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(q == 4) != 0 {
		goto ac
	}
ad:
	fl = m.G1
	if fl == 0 {
		goto ae
	}
	m.StepsLeft = b
	return
i:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 36
	cP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fv = *(*int64)(unsafe.Add(a, uint32(f)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = cQ
	h = cW
	aE = cR
	W = cS
	bm = cT
	aF = cU
	bn = cV
	R = fv
	goto j
a:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = Q
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = V
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 36
	m.StepsLeft = b
	return
k:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	q = c3
	goto l
m:
	c5 = m.G0
	bo = c5 - 32
	m.G0 = bo
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(c+768))) = bp
	*(*int32)(unsafe.Add(a, uint32(c+564))) = h
	c6 = *(*int32)(unsafe.Add(a, uint32(c+560)))
	X = base.B2i32(c6 == bp)
	d = bo
	goto n
o:
	if X != 0 {
		e = c
		cc = h
		cd = W
		ce = X
		cf = aF
		cJ = R
		goto X
	}
	bq = c + 588
	c8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	aG = bq
	Y = c8
	goto p
q:
	if Y != 0 {
		k = c
		y = h
		bJ = W
		bK = aG
		l = Y
		bj = R
		goto z
	}
	br = c + 584
	Z = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c+576))) = bs
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	bt = c + 568
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if bu != 0 {
		goto af
	}
	bv = 100
	*(*int32)(unsafe.Add(a, uint32(c+580))) = bv
	m.StepsLeft = b - 1
	bw = Fn9848(m, 10400)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bt))) = bw
	aH = bw
	aa = bv
ag:
	if uint32(Z) < uint32(aa) {
		ax = c
		ay = h
		E = aH
		az = Z
		aA = aa
		aC = R
		goto f
	}
	aI = aa + 1000
	*(*int32)(unsafe.Add(a, uint32(c+580))) = aI
	cF = base.I64_extend_i32_u(aI) * 104
	u = aH
	r = Z
	i = aI
	bx = base.B2i32(int64(uint64(cF)>>32) == 0)
	o = cF
	goto r
af:
	da = *(*int32)(unsafe.Add(a, uint32(c+580)))
	aH = bu
	aa = da
	goto ag
s:
	if bx != 0 {
		x = c
		ak = h
		goto x
	}
	by = *(*int32)(unsafe.Add(a, _consts[44]))
	aJ = 0
	dc = m.G0
	aK = dc - 16
	m.G0 = aK
	dd = *(*int32)(unsafe.Add(a, _consts[56]))
	if dd != 0 {
		goto ah
	}
	ac = aJ
ai:
	m.G0 = aK + 16
	if ac != 0 {
		F = by
		G = ac
		H = u
		I = r
		J = i
		U = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	ad = by
	aN = ac
	goto t
ah:
	bz = *(*int32)(unsafe.Add(a, _consts[39]))
	if bz == 0 {
		goto aj
	}
	ab = bz
ak:
	if ab != 0 {
		goto al
	}
am:
	aM = ab
g:
	m.StepsLeft = b - 1
	dg = Fn4448(m, aM)
	a = m.M
	b = m.StepsLeft
	bB = dg
an:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(bB+16))))
	ac = int32(uint32(di)>>6) & 1
	goto ai
ao:
	dh = *(*int32)(unsafe.Add(a, uint32(ab+328)))
	bB = dh
	goto an
aj:
	aL = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = aL
	if aL == 0 {
		aM = aJ
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	if bA == 0 {
		aM = aJ
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	ab = de
	goto ak
al:
	df = *(*int32)(unsafe.Add(a, _consts[41]))
	if df == 0 {
		goto ao
	}
	goto am
u:
	bD = 0
	dk = m.G1
	if dk == 2 {
		goto ap
	}
	aO = ad
	af = 16784172
	ag = d
	bE = bD
aq:
	dt = m.G1
	if dt == 2 {
		goto ar
	}
	ah = bD
as:
	dA = m.G1
	if dA == 0 {
		goto at
	}
	v = aO
	ai = bE
au:
	dD = m.G1
	if v != 0 {
		goto av
	}
	bF = 1
aw:
	if bF != 0 {
		goto ax
	}
	aP = v
ay:
	dI = m.G1
	if dI == 0 {
		goto az
	}
	w = ag
aA:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(ah == 1) != 0 {
		goto aB
	}
	bI = aP
aC:
	dN = m.G1
	if dN == 0 {
		goto aD
	}
	aR = bI
aE:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(ah == 2) != 0 {
		goto aF
	}
aG:
	dS = m.G1
	if dS == 0 {
		goto aH
	}
aI:
	d2 = m.G1
	if d2 == 1 {
		K = ad
		L = aN
		N = u
		O = r
		P = i
		V = o
		Q = 0
		goto a
	}
	goto v
ap:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(ae)))
	dq = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aO = dp
	af = ds
	ag = dq
	bE = dr
	goto aq
c:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = aU
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ai
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 16
	goto aI
ar:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	ah = dz
	goto as
at:
	dB = m.G0
	j = dB - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	m.StepsLeft = b - 1
	dC = Fn8190(m)
	a = m.M
	b = m.StepsLeft
	v = base.B2i32(dC == 0)
	ai = j
	goto au
av:
	bF = dD
	goto aw
ax:
	dE = m.G1
	bG = 0
	if base.B2i32(dE == bG)|base.B2i32(ah == bG) != 0 {
		goto aJ
	}
	bH = v
aK:
	dH = m.G1
	if dH == 0 {
		goto aL
	}
	aP = bH
	goto ay
aJ:
	m.StepsLeft = b - 1
	dF = Fn8105(m, 2521, ai)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		aS = v
		aT = ag
		aU = 0
		goto c
	}
	bH = dF
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dJ = *(*int32)(unsafe.Add(a, _consts[57]))
	w = dJ
	goto aA
aB:
	aQ = 1
	m.StepsLeft = b - 1
	dL = Fn9814(m, 16988211, 8, aQ, w)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == aQ {
		aS = aP
		aT = w
		aU = aQ
		goto c
	}
	bI = dL
	goto aC
aD:
	dO = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aR = dO
	goto aE
aF:
	m.StepsLeft = b - 1
	dQ = Fn9677(m, w, af, aR)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		aS = aR
		aT = w
		aU = 2
		goto c
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	al = Fn9851(m, u, base.I32_wrap_i64(o))
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		F = x
		G = ak
		H = al
		I = r
		J = i
		U = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x+568))) = al
	s = x
	bb = ak
	bc = al
	bd = r
	b9 = i
	bl = o
	goto Q
A:
	bL = *(*int32)(unsafe.Add(a, uint32(k+568)))
	z = bL
	aV = base.B2i32(bL == 0)
	goto B
C:
	if aV != 0 {
		*(*int32)(unsafe.Add(a, uint32(k+580))) = l
		cG = base.I64_extend_i32_u(l) * 104
		A = base.B2i32(int64(uint64(cG)>>32) == 0)
		S = cG
		goto D
	}
	bM = k + 580
	d7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	D = k
	a8 = y
	a9 = z
	b4 = bM
	av = d7
	bk = bj
	goto M
E:
	if A != 0 {
		a7 = k
		bZ = y
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, _consts[44]))
	aW = 0
	d9 = m.G0
	aX = d9 - 16
	m.G0 = aX
	ea = *(*int32)(unsafe.Add(a, _consts[56]))
	if ea != 0 {
		goto aM
	}
	bR = aW
aN:
	m.G0 = aX + 16
	if bR != 0 {
		F = bN
		G = y
		H = z
		I = A
		J = l
		U = S
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 104
	an = bN
	ao = d + 16
	goto F
aM:
	bO = *(*int32)(unsafe.Add(a, _consts[39]))
	if bO == 0 {
		goto aO
	}
	am = bO
aP:
	if am != 0 {
		goto aQ
	}
aR:
	aZ = am
h:
	m.StepsLeft = b - 1
	ed = Fn4448(m, aZ)
	a = m.M
	b = m.StepsLeft
	bQ = ed
aS:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+16))))
	bR = int32(uint32(ef)>>6) & 1
	goto aN
aT:
	ee = *(*int32)(unsafe.Add(a, uint32(am+328)))
	bQ = ee
	goto aS
aO:
	aY = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = aY
	if aY == 0 {
		aZ = aW
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	if bP == 0 {
		aZ = aW
		goto h
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	am = eb
	goto aP
aQ:
	ec = *(*int32)(unsafe.Add(a, _consts[41]))
	if ec == 0 {
		goto aT
	}
	goto aR
G:
	bS = 0
	eh = m.G1
	if eh == 2 {
		goto aU
	}
	a0 = an
	aq = 16784172
	ar = ao
	bT = bS
aV:
	eq = m.G1
	if eq == 2 {
		goto aW
	}
	as = bS
aX:
	ex = m.G1
	if ex == 0 {
		goto aY
	}
	B = a0
	at = bT
aZ:
	eA = m.G1
	if B != 0 {
		goto a0
	}
	bU = 1
a1:
	if bU != 0 {
		goto a2
	}
	a1 = B
a3:
	eF = m.G1
	if eF == 0 {
		goto a4
	}
	C = ar
a5:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(as == 1) != 0 {
		goto a6
	}
	bX = a1
a7:
	eK = m.G1
	if eK == 0 {
		goto a8
	}
	a3 = bX
a9:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(as == 2) != 0 {
		goto ba
	}
bb:
	eP = m.G1
	if eP == 0 {
		goto bc
	}
bd:
	bY = 1
	eZ = m.G1
	if eZ == bY {
		K = an
		L = ao
		N = z
		O = A
		P = l
		V = S
		Q = bY
		goto a
	}
	goto H
aU:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 16
	el = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(ap)))
	en = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	a0 = em
	aq = ep
	ar = en
	bT = eo
	goto aV
d:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = a6
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a4
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = at
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	goto bd
aW:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	as = ew
	goto aX
aY:
	ey = m.G0
	n = ey - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	m.StepsLeft = b - 1
	ez = Fn8190(m)
	a = m.M
	b = m.StepsLeft
	B = base.B2i32(ez == 0)
	at = n
	goto aZ
a0:
	bU = eA
	goto a1
a2:
	eB = m.G1
	bV = 0
	if base.B2i32(eB == bV)|base.B2i32(as == bV) != 0 {
		goto be
	}
	bW = B
bf:
	eE = m.G1
	if eE == 0 {
		goto bg
	}
	a1 = bW
	goto a3
be:
	m.StepsLeft = b - 1
	eC = Fn8105(m, 2521, at)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		a4 = B
		a5 = ar
		a6 = 0
		goto d
	}
	bW = eC
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	eG = *(*int32)(unsafe.Add(a, _consts[57]))
	C = eG
	goto a5
a6:
	a2 = 1
	m.StepsLeft = b - 1
	eI = Fn9814(m, 16988211, 8, a2, C)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == a2 {
		a4 = a1
		a5 = C
		a6 = a2
		goto d
	}
	bX = eI
	goto a7
a8:
	eL = *(*int32)(unsafe.Add(a, uint32(at)+12))
	a3 = eL
	goto a9
ba:
	m.StepsLeft = b - 1
	eN = Fn9677(m, C, aq, a3)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		a4 = a3
		a5 = C
		a6 = 2
		goto d
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	b0 = a7 + 568
	m.StepsLeft = b - 1
	b1 = Fn9848(m, base.I32_wrap_i64(S))
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	b2 = b1
	b3 = b0
	goto L
N:
	b5 = D + 576
	ba = *(*int32)(unsafe.Add(a, uint32(b5)))
	e3 = base.I32_rem_u_s(ba+1, av)
	*(*int32)(unsafe.Add(a, uint32(b5))) = e3
	b6 = D + 584
	aw = *(*int32)(unsafe.Add(a, uint32(b6)))
	if uint32(av) <= uint32(aw) {
		ax = D
		ay = a8
		E = a9
		az = ba
		aA = aw
		aC = bk
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = aw + 1
	b7 = ba
	b8 = aw
	goto O
R:
	ca = 104
	t = bc + bd*ca
	*(*int32)(unsafe.Add(a, uint32(s+572))) = t
	base.MemoryFill(m, t, int32(0), ca)
	be = s + 592
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(t+4))) = bf
	*(*int32)(unsafe.Add(a, uint32(be))) = bf + 1
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	*(*int32)(unsafe.Add(a, uint32(t))) = e6<<12 | bb
	aB = t + 32
	bg = t
	bh = bf
	bi = be
	goto S
T:
	m.StepsLeft = b - 1
	fw = Fn8053(m)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		K = s
		L = aB
		N = bg
		O = bh
		P = bi
		V = bl
		Q = 2
		goto a
	}
	T = fw
	goto U
V:
	fx = *(*int64)(unsafe.Add(a, uint32(s+608)))
	aD = T - fx
	fa = base.B2i32(uint64(T) < uint64(aD))
	if uint64(T) < uint64(aD) {
		goto bh
	}
	cH = aD
bi:
	*(*int64)(unsafe.Add(a, uint32(aB))) = cH
	cb = fa
	cI = aD
	goto W
bh:
	cH = 0
	goto bi
Y:
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	ch = e + 8
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if uint32(ci) < uint32(cg) {
		goto bj
	}
	cm = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(ci), float64(0.98)))
	cn = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(cm) < uint32(cn) {
		goto bk
	}
	co = cm
bl:
	cp = co
bm:
	*(*int32)(unsafe.Add(a, uint32(ch))) = cp
	if aE == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(e+564))))
	if fe&32 != 0 {
		goto e
	}
	cw = e + 812
	ff = *(*int32)(unsafe.Add(a, uint32(cw)))
	fA = *(*float64)(unsafe.Add(a, _consts[54]))
	cx = base.I32_trunc_sat_f64_u(base.F64_div(base.F64_convert_i32_u(ff), base.F64_add(base.F64_div(base.F64_add(fA, float64(-1)), float64(10)), float64(1))))
	cy = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(cx) < uint32(cy) {
		goto bo
	}
	cz = cx
bp:
	*(*int32)(unsafe.Add(a, uint32(cw))) = cz
e:
	m.G0 = d + 32
	m.StepsLeft = b
	return
bj:
	cj = *(*int32)(unsafe.Add(a, _consts[50]))
	fy = *(*float64)(unsafe.Add(a, _consts[51]))
	ck = base.I32_trunc_sat_f64_u(base.F64_mul(fy, base.F64_convert_i32_u(cg)))
	if uint32(cj) < uint32(ck) {
		goto bq
	}
	cl = ck
br:
	cp = cl
	goto bm
bq:
	cl = cj
	goto br
bk:
	co = cn
	goto bl
bn:
	cq = e + 812
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	fc = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(fc) <= uint32(cr) {
		goto e
	}
	cs = e + 784
	fd = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = fd | 32
	ct = *(*int32)(unsafe.Add(a, _consts[53]))
	fz = *(*float64)(unsafe.Add(a, _consts[54]))
	cu = base.I32_trunc_sat_f64_u(base.F64_mul(fz, base.F64_convert_i32_u(cr)))
	if uint32(ct) < uint32(cu) {
		goto bs
	}
	cv = cu
bt:
	*(*int32)(unsafe.Add(a, uint32(cq))) = cv
	goto e
bs:
	cv = ct
	goto bt
bo:
	cz = cy
	goto bp
Z:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		K = F
		L = G
		N = H
		O = I
		P = J
		V = U
		Q = 3
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn4013(m, 16802464, 0)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		K = cA
		L = cB
		N = cC
		O = cD
		P = cE
		V = cK
		Q = 4
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5382(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bI, bJ, bK, bL, bM, y, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var s, e, bf, bg, O, P, d, Q, g, bW, bX, bY, bZ, b0, b1, b2 int32
	var f, b3, b4, bh, H, c, b5, b6, bi, bj, az, E, F, b7, R, bk int32
	var aA, aB, aC, b8, bl, b9, ca, S, T, cb, bm, cc, U, cd, bn, bo int32
	var V, aD, z, am, ce, W, bp, aE, aF, aG, cf, bq, cg, ch, br, w int32
	var ci, bs, cj, bt, G, X, t, ck, cl, cm, an, cn, co, cp, ao, I int32
	var u, cq, cr, cs, ap, ct, cu, aq, cv, cw, bu, cx, bv, J, A, B int32
	var v, cy, cz, cA, x, cB, cC, bw, bx, aH, ar, as, cD, at, aI, aJ int32
	var cE, cF, cG, by, cH, bz, cI, bA, bB, bC, K, bD, cJ, cK, bE, cL int32
	var cM, aK, cN, cO, cP, cQ, aL, au, cR, cS, cT, cU, L, Y, Z, aa int32
	var ab, ac, ad, ae, cV, cW, cX, af, N, ag, ah, ai, aj, ak, al, cY int32
	var cZ, c0, bF, aM, aN, aO, aP, aQ, aR, aS, c1, c2, av, c3, c4, c5 int32
	var bG, aT, aU, aV, aW, aX, aY, aZ, c6, c7, aw, c8, c9, da, bH, a0 int32
	var a1, a2, a3, a4, a5, a6, db, dc, ax, dd, de, df, a7, a8, a9, ba int32
	var bb, bc, ay, bd, be, dg, dh, di, h, i, j, k, l, n, o, p int32
	var q, r, dj, dk, dl, dm, dn, do, C, dp, dq, dr int32
	D = 0
	bI = m.G1
	if bI == 2 {
		goto f
	}
	s = l0
	e = l1
	bf = D
	bg = D
	O = D
	P = D
	d = D
	Q = D
	g = D
g:
	bW = m.G1
	if bW == 2 {
		goto h
	}
	f = D
i:
	b3 = m.G1
	if b3 == 0 {
		goto j
	}
	H = bf
	c = bg
k:
	b5 = m.G1
	if b5 == 0 {
		goto l
	}
	az = H
	E = O
	F = P
m:
	b7 = m.G1
	if b7 == 0 {
		goto n
	}
	aB = az
	aC = Q
o:
	b8 = m.G1
	bl = 0
	if base.B2i32(b8 == bl)|base.B2i32(f == bl) != 0 {
		goto p
	}
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	S = aB
	T = aC
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	V = s
	aD = S
	z = E
	am = F
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	aF = aD
	aG = T
w:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	br = aF
	w = aG
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	G = e
	X = br
	t = am
C:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	an = V
E:
	cn = m.G1
	if cn == 0 {
		goto F
	}
	ao = an
	I = X
	u = g
G:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	ap = ao
I:
	ct = m.G1
	if ct == 0 {
		goto J
	}
	J = ap
	A = G
	B = I
	v = z
K:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	x = d
M:
	cB = m.G1
	if cB == 0 {
		goto N
	}
	aH = J
	ar = t
	as = w
O:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	aJ = aH
Q:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	cG = m.G1
	if cG == 0 {
		goto T
	}
	by = aJ
U:
	cH = m.G1
	if cH == 0 {
		goto V
	}
	L = by
	Y = A
	Z = B
	aa = v
	ab = ar
	ac = x
	ad = as
	ae = u
b:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	cX = m.G1
	if cX == 0 {
		goto Y
	}
	af = L
	N = Y
	ag = Z
	ah = aa
	ai = ab
	aj = ac
	ak = ad
	al = ae
c:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 7) != 0 {
		goto Z
	}
aa:
	c0 = m.G1
	if c0 == 0 {
		goto ab
	}
	bF = af
	aM = N
	aN = ag
	aO = ah
	aP = ai
	aQ = aj
	aR = ak
	aS = al
ac:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	av = bF
ae:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 8) != 0 {
		goto af
	}
ag:
	c5 = m.G1
	if c5 == 0 {
		goto ah
	}
	bG = av
	aT = aM
	aU = aN
	aV = aO
	aW = aP
	aX = aQ
	aY = aR
	aZ = aS
ai:
	c6 = m.G1
	if c6 == 0 {
		goto aj
	}
	aw = bG
ak:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
am:
	da = m.G1
	if da == 0 {
		goto an
	}
	bH = aw
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	a6 = aZ
ao:
	db = m.G1
	if db == 0 {
		goto ap
	}
	ax = bH
aq:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 10) != 0 {
		goto ar
	}
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	a7 = ax
	a8 = a0
	a9 = a1
	ba = c
	bb = a2
	bc = a3
	ay = a4
	bd = a5
	be = a6
d:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 11) != 0 {
		goto au
	}
av:
	di = m.G1
	if di == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 36
	bM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = bN
	e = bV
	bf = bO
	bg = bP
	O = bQ
	P = bR
	d = bT
	Q = bS
	g = bU
	goto g
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = r
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 36
	m.StepsLeft = b
	return 0
h:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	f = b2
	goto i
j:
	b4 = m.G0
	bh = b4 - 16
	m.G0 = bh
	H = base.B2i32(s == 0)
	c = bh
	goto k
l:
	if H != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	if s&3 != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if b6&31 != 12 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bj = bi & -2
	az = bj
	E = bi
	F = bj
	goto m
n:
	R = az
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = base.B2i32(R == 17969552)
	if R == 17969552 {
		S = R
		T = bk
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if aA != 0 {
		R = aA
		goto ax
	}
	aB = aA
	aC = bk
	goto o
p:
	m.StepsLeft = b - 1
	Fn4019(m, F, 17969552)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		h = s
		i = e
		j = aB
		k = c
		l = E
		n = F
		o = d
		p = aC
		q = g
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bm = s + 20
	if E&1 == 0 {
		goto ay
	}
	U = bm
az:
	if e == 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	if e&3 != 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if cd&31 != 12 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bo = bn & -2
	V = U
	aD = bo
	z = bn
	am = bo
	goto u
ay:
	cc = *(*int32)(unsafe.Add(a, uint32(bm)))
	U = cc
	goto az
v:
	W = aD
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = base.B2i32(W == 17969552)
	if W == 17969552 {
		br = W
		w = bp
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if aE != 0 {
		W = aE
		goto aA
	}
	aF = aE
	aG = bp
	goto w
x:
	m.StepsLeft = b - 1
	Fn4019(m, am, 17969552)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cg = m.G1
	if cg == bq {
		h = V
		i = e
		j = aF
		k = c
		l = z
		n = am
		o = d
		p = aG
		q = g
		r = bq
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bs = e + 20
	if z&1 == 0 {
		goto aB
	}
	bt = bs
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	G = bt
	X = c + 12
	t = c + 8
	goto C
aB:
	cj = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = cj
	goto aC
D:
	m.StepsLeft = b - 1
	cl = Fn5324(m, V, X, t)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = V
		i = G
		j = X
		k = c
		l = z
		n = t
		o = d
		p = w
		q = g
		r = 2
		goto a
	}
	an = cl
	goto E
F:
	co = base.B2i32(an == 0)
	if an == 0 {
		bF = co
		aM = G
		aN = X
		aO = z
		aP = t
		aQ = d
		aR = w
		aS = g
		goto ac
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ao = c + 12
	I = c + 4
	u = cp
	goto G
H:
	m.StepsLeft = b - 1
	cr = Fn5324(m, G, ao, I)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		h = ao
		i = G
		j = I
		k = c
		l = z
		n = t
		o = d
		p = w
		q = u
		r = 3
		goto a
	}
	ap = cr
	goto I
J:
	cu = base.B2i32(ap == 0)
	if ap == 0 {
		bG = cu
		aT = G
		aU = I
		aV = z
		aW = t
		aX = d
		aY = w
		aZ = u
		goto ai
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = base.B2i32(aq == 0)
	if aq == 0 {
		bH = cv
		a0 = aq
		a1 = I
		a2 = z
		a3 = t
		a4 = d
		a5 = w
		a6 = u
		goto ao
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(bu) < uint32(cx) {
		goto aD
	}
	bv = 4
aE:
	J = bv
	A = aq
	B = cw
	v = bu
	goto K
aD:
	bv = 2
	goto aE
L:
	m.StepsLeft = b - 1
	cz = Fn5319(m, 0, v, J)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = J
		i = A
		j = B
		k = c
		l = v
		n = t
		o = d
		p = w
		q = u
		r = 4
		goto a
	}
	x = cz
	goto M
N:
	if x&3 != 0 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if cC&31 != 12 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bx = bw & -2
	aH = bx
	ar = bw
	as = bx
	goto O
P:
	at = aH
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 17969552 {
		by = at
		goto U
	}
	aI = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if aI != 0 {
		at = aI
		goto aF
	}
	aJ = aI
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4019(m, as, 17969552)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		h = aJ
		i = A
		j = B
		k = c
		l = v
		n = ar
		o = x
		p = as
		q = u
		r = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bz = x + 20
	if ar&1 == 0 {
		goto aG
	}
	bA = bz
aH:
	if v == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = 0
	if v != 1 {
		goto aI
	}
	au = bC
aJ:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(au+u))))
	cS = base.I32_rem_u_s(au, A)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(B+cS))))
	cU = cR & cT
	*(*uint8)(unsafe.Add(a, uint32(au+bB))) = uint8(cU)
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = cI
	goto aH
aI:
	K = bC
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = K + bB
	cJ = base.I32_rem_u_s(K, A)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+B))))
	bE = K + u
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	cM = cK & cL
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(cM)
	aK = 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bE+aK))))
	cO = base.I32_rem_u_s(K+aK, A)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO+B))))
	cQ = cN & cP
	*(*uint8)(unsafe.Add(a, uint32(bD+aK))) = uint8(cQ)
	aL = K + 2
	if v&-2 != aL {
		K = aL
		goto aK
	}
	if v&1 == 0 {
		goto e
	}
	au = aL
	goto aJ
W:
	m.StepsLeft = b - 1
	Fn4020(m, L, 16829911)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		h = L
		i = Y
		j = Z
		k = c
		l = aa
		n = ab
		o = ac
		p = ad
		q = ae
		r = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn4020(m, N, 16829911)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = af
		i = N
		j = ag
		k = c
		l = ah
		n = ai
		o = aj
		p = ak
		q = al
		r = 7
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	c2 = *(*int32)(unsafe.Add(a, _consts[60]))
	av = c2
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3993(m, av, 16986619, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		h = av
		i = aM
		j = aN
		k = c
		l = aO
		n = aP
		o = aQ
		p = aR
		q = aS
		r = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	c7 = *(*int32)(unsafe.Add(a, _consts[60]))
	aw = c7
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3993(m, aw, 16986619, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		h = aw
		i = aT
		j = aU
		k = c
		l = aV
		n = aW
		o = aX
		p = aY
		q = aZ
		r = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dc = *(*int32)(unsafe.Add(a, _consts[61]))
	ax = dc
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3993(m, ax, 16985404, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		h = ax
		i = a0
		j = a1
		k = c
		l = a2
		n = a3
		o = a4
		p = a5
		q = a6
		r = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn4020(m, ay, 16829911)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		h = a7
		i = a8
		j = a9
		k = ba
		l = bb
		n = bc
		o = ay
		p = bd
		q = be
		r = 11
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5386(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bX, bY, bZ, b0, b1, v, b2, b3, b4, b5, b6, b7, b8, e, r int32
	var ba, bb, ar, B, C, b9, ca, cb, cc, cd, ce, cf, f, cg, bc, bd int32
	var as, c, ch, be, ci, cj, d, ck, D, cl, cm, bf, bg, at, H, s int32
	var cn, S, au, av, co, bh, cp, cq, aw, cr, bi, cs, T, ct, U, q int32
	var V, w, cu, cv, cw, ax, cx, W, cy, X, cz, cA, cB, Y, cC, cD int32
	var x, cE, ay, cF, E, y, az, aA, bj, bk, bl, bm, u, t, g, cG int32
	var Z, cH, cI, cJ, cK, cL, aa, cM, cN, cO, cP, aB, bn, bo, bp, cQ int32
	var cR, cS, cT, cU, cV, cW, aC, cX, cY, aD, aE, cZ, bq, aF, br, bs int32
	var bt, c0, bu, I, aG, J, ab, aH, ac, c1, c2, bv, c3, c4, c5, bw int32
	var bx, aI, ad, aJ, c6, ae, aK, aL, c7, by, c8, c9, bz, da, bA, aM int32
	var db, aN, bB, dc, bC, af, dd, bD, bE, bF, bG, de, df, dg, dh, di int32
	var dj, ag, dk, dl, dm, K, dn, ah, do, ai, L, dp, dq, dr, aj, ds int32
	var ak, F, dt, du, dv, bH, dw, N, dx, dy, dz, al, dA, am, aO, aP int32
	var bI, bJ, O, dB, dC, aQ, dD, dE, bK, dF, dG, bL, dH, dI, aR, aS int32
	var bM, dJ, dK, dL, dM, G, P, Q, R, dN, dO, dP, aT, aU, aV, aW int32
	var dQ, dR, an, dS, dT, dU, bN, aX, aY, aZ, a0, dV, dW, ao, dX, dY int32
	var dZ, bO, a1, a2, a3, a4, d0, d1, ap, d2, d3, d4, bP, a5, a6, a7 int32
	var a8, d5, d6, aq, d7, d8, d9, bQ, bR, bS, bT, bU, bV, bW, ea, eb int32
	var a9, ec, ed, ee, h, i, j, k, l, n, o, p, ef, eg, eh, ei int32
	var ej, ek, z, el, em, en int32
	A = 0
	bX = m.G1
	if bX == 2 {
		goto h
	}
	e = l0
	r = l1
	ba = A
	bb = A
	ar = A
	B = A
	C = A
i:
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	f = A
k:
	cg = m.G1
	if cg == 0 {
		goto l
	}
	as = ba
	c = bb
m:
	ch = m.G1
	be = 0
	if base.B2i32(ch == be)|base.B2i32(f == be) != 0 {
		goto n
	}
	d = ar
o:
	ck = m.G1
	if ck != 0 {
		goto p
	}
	D = base.B2i32(r == 0)
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	at = D
	H = B
	s = C
s:
	cn = m.G1
	if cn == 0 {
		goto t
	}
	av = at
u:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	aw = av
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	q = r
	V = aw
	w = H
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	ax = V
C:
	cx = m.G1
	if cx != 0 {
		goto D
	}
	W = base.B2i32(ax == 0)
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	X = W
G:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	Y = X
I:
	cC = m.G1
	if cC == 0 {
		goto J
	}
	bk = Y
	bl = w
	bm = s
K:
	u = bk
	t = bl
	g = bm
b:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	ah = u
M:
	do = m.G1
	if do == 0 {
		goto N
	}
	ai = ah
	L = t
O:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	aj = ai
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	ak = aj
	F = L
S:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
	bH = ak
U:
	dw = m.G1
	if dw == 0 {
		goto V
	}
	N = bH
W:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	al = q
Y:
	dA = m.G1
	if dA == 0 {
		goto Z
	}
	G = al
	P = N
	Q = F
	R = g
d:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 8) != 0 {
		goto aa
	}
ab:
	dP = m.G1
	if dP == 0 {
		goto ac
	}
	aT = G
	aU = P
	aV = Q
	aW = R
ad:
	dQ = m.G1
	if dQ == 0 {
		goto ae
	}
	an = e
af:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 9) != 0 {
		goto ag
	}
ah:
	dU = m.G1
	if dU == 0 {
		goto ai
	}
	bN = an
	aX = aT
	aY = aU
	aZ = aV
	a0 = aW
aj:
	dV = m.G1
	if dV == 0 {
		goto ak
	}
	ao = bN
al:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 10) != 0 {
		goto am
	}
an:
	dZ = m.G1
	if dZ == 0 {
		goto ao
	}
	bO = ao
	a1 = aX
	a2 = aY
	a3 = aZ
	a4 = a0
ap:
	d0 = m.G1
	if d0 == 0 {
		goto aq
	}
	ap = bO
ar:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 11) != 0 {
		goto as
	}
at:
	d4 = m.G1
	if d4 == 0 {
		goto au
	}
	bP = ap
	a5 = a1
	a6 = a2
	a7 = a3
	a8 = a4
av:
	d5 = m.G1
	if d5 == 0 {
		goto aw
	}
	aq = bP
ax:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 12) != 0 {
		goto ay
	}
az:
	d9 = m.G1
	if d9 == 0 {
		goto aA
	}
	bQ = aq
	bR = a5
	bS = a6
	bT = c
	bU = d
	bV = a7
	bW = a8
aB:
	ea = m.G1
	if ea == 0 {
		goto aC
	}
	a9 = bQ
aD:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 13) != 0 {
		goto aE
	}
aF:
	ee = m.G1
	if ee == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 28
	b1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = b2
	r = b8
	ba = b3
	bb = b4
	ar = b5
	B = b6
	C = b7
	goto i
a:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = p
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 28
	m.StepsLeft = b
	return 0
j:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	f = cf
	goto k
l:
	bc = m.G0
	bd = bc - 16
	m.G0 = bd
	as = bc
	c = bd
	goto m
n:
	m.StepsLeft = b - 1
	ci = Fn5333(m, e)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = e
		i = r
		j = as
		k = c
		l = ar
		n = B
		o = C
		p = 0
		goto a
	}
	d = ci
	goto o
p:
	D = as
	goto q
r:
	if D != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	if r&3 != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if cm&31 != 12 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bg = bf & -2
	at = bg
	H = bg
	s = bf
	goto s
t:
	S = at
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 17969552 {
		aw = S
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if au != 0 {
		S = au
		goto aH
	}
	av = au
	goto u
v:
	m.StepsLeft = b - 1
	Fn4019(m, H, 17969552)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cp = m.G1
	if cp == bh {
		h = e
		i = r
		j = av
		k = c
		l = d
		n = H
		o = s
		p = bh
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bi = r + 20
	if s&1 == 0 {
		goto aI
	}
	T = bi
aJ:
	ct = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if ct == 0 {
		aT = T
		aU = aw
		aV = H
		aW = s
		goto ad
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	q = T
	V = c + 12
	w = c + 4
	goto A
aI:
	cs = *(*int32)(unsafe.Add(a, uint32(bi)))
	T = cs
	goto aJ
B:
	m.StepsLeft = b - 1
	cv = Fn5324(m, d, V, w)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		h = e
		i = q
		j = V
		k = c
		l = d
		n = w
		o = s
		p = 2
		goto a
	}
	ax = cv
	goto C
D:
	W = ax
	goto E
F:
	if W != 0 {
		u = W
		t = w
		g = s
		goto b
	}
	X = c + 8
	goto G
H:
	m.StepsLeft = b - 1
	cA = Fn5324(m, q, X, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		h = e
		i = q
		j = X
		k = c
		l = d
		n = w
		o = s
		p = 3
		goto a
	}
	Y = cA
	goto I
J:
	cD = base.B2i32(Y == 0)
	if Y == 0 {
		u = cD
		t = w
		g = s
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = base.B2i32(x == 0)
	if x == 0 {
		u = cE
		t = x
		g = s
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = base.B2i32(ay == 0)
	if ay == 0 {
		u = cF
		t = x
		g = s
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 0 {
		u = E
		t = x
		g = s
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		u = E
		t = x
		g = y
		goto b
	}
	az = base.B2i32(uint32(x) <= uint32(y-E))
	if uint32(y) < uint32(E) {
		goto aK
	}
	aA = az
aL:
	bj = base.B2i32(aA == 0)
	if aA == 0 {
		bN = e
		aX = q
		aY = bj
		aZ = az
		a0 = y
		goto aj
	}
	bk = bj
	bl = az
	bm = y
	goto K
aK:
	aA = base.B2i32(uint32(ay) <= uint32(E-y))
	goto aL
L:
	Z = 0
	cH = m.G1
	if cH == 2 {
		goto aM
	}
	aB = d
	bn = Z
	bo = Z
	bp = Z
aN:
	cQ = m.G1
	if cQ == 2 {
		goto aO
	}
	aC = Z
aP:
	cX = m.G1
	if cX == 0 {
		goto aQ
	}
	aD = bn
	aE = bp
aR:
	cZ = m.G1
	if aE != 0 {
		goto aS
	}
	bq = 1
aT:
	if bq == 0 {
		af = aD
		goto e
	}
	aF = aB
	br = aD
	bs = bo
	bt = aE
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto aV
	}
	J = aF
	ab = br
	aH = bs
	ac = bt
aW:
	c1 = m.G1
	if c1 == 0 {
		goto aX
	}
aY:
	c2 = m.G1
	bv = 0
	if base.B2i32(c2 == bv)|base.B2i32(aC == bv) != 0 {
		goto aZ
	}
a0:
	c4 = m.G1
	if c4 == 0 {
		goto a1
	}
a2:
	c5 = m.G1
	if c5 == 0 {
		goto a3
	}
	aI = ab
	ad = aH
	aJ = ac
a4:
	c6 = m.G1
	if c6 == 0 {
		goto a5
	}
	aL = aI
a6:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(aC == 1) != 0 {
		goto a7
	}
a8:
	c9 = m.G1
	if c9 == 0 {
		goto a9
	}
	bz = aL
ba:
	da = m.G1
	if da == 0 {
		goto bb
	}
	bC = bz
bc:
	af = bC
e:
	dd = m.G1
	if dd == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dn = m.G1
	if dn == 1 {
		h = e
		i = q
		j = u
		k = c
		l = d
		n = t
		o = g
		p = 4
		goto a
	}
	ah = K
	goto M
aM:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aB = cM
	bn = cN
	bo = cP
	bp = cO
	goto aN
f:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bG
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = J
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bE
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	K = 0
	goto c
aO:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aC = cW
	goto aP
aQ:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aB+8))))
	aD = 1
	aE = cY & 128
	goto aR
aS:
	bq = cZ
	goto aT
aV:
	bu = 0
	I = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if I == 2 {
		af = bu
		goto e
	}
	if I == 0 {
		goto be
	}
	if I&3 != 0 {
		goto bf
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if aG&2048 != 0 {
		goto bg
	}
	J = I
	ab = bu
	aH = aG
	ac = aG&31 - 5
	goto aW
be:
	K = 1
	goto c
bf:
	K = 1
	goto c
bg:
	K = 1
	goto c
aX:
	switch ac {
	case 0:
		af = ab
		goto e
	default:
	case 7:
		goto a2
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4020(m, J, 16829911)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		bD = ab
		bE = aH
		bF = ac
		bG = 0
		goto f
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bw = *(*int32)(unsafe.Add(a, uint32(J+16)))
	bx = bw & -2
	aI = bx
	ad = bw
	aJ = bx
	goto a4
a5:
	ae = aI
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 17969552 {
		bz = ae
		goto ba
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if aK != 0 {
		ae = aK
		goto bh
	}
	aL = aK
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn4019(m, aJ, 17969552)
	a = m.M
	b = m.StepsLeft
	by = 1
	c8 = m.G1
	if c8 == by {
		bD = aL
		bE = ad
		bF = aJ
		bG = by
		goto f
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	bA = J + 20
	aM = 1
	if ad&aM == 0 {
		goto bi
	}
	aN = bA
bj:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aN+8))))
	dc = base.B2i32(bB&128 == 0)
	if bB&128 == 0 {
		aF = aN
		br = aM
		bs = ad
		bt = dc
		goto aU
	}
	bC = aM
	goto bc
bi:
	db = *(*int32)(unsafe.Add(a, uint32(bA)))
	aN = db
	goto bj
bd:
	K = af
	goto c
N:
	if ah != 0 {
		bO = e
		a1 = q
		a2 = ah
		a3 = t
		a4 = g
		goto ap
	}
	ai = c + 12
	L = c + 8
	goto O
P:
	m.StepsLeft = b - 1
	dq = Fn5324(m, d, ai, L)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		h = e
		i = q
		j = ai
		k = c
		l = d
		n = L
		o = g
		p = 5
		goto a
	}
	aj = dq
	goto Q
R:
	if aj == 0 {
		bP = e
		a5 = q
		a6 = aj
		a7 = L
		a8 = g
		goto av
	}
	ak = c + 8
	F = c + 4
	goto S
T:
	m.StepsLeft = b - 1
	du = Fn5324(m, d, ak, F)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		h = e
		i = q
		j = ak
		k = c
		l = d
		n = F
		o = g
		p = 6
		goto a
	}
	bH = du
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	N = c + 12
	goto W
X:
	m.StepsLeft = b - 1
	dy = Fn5324(m, q, N, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = e
		i = q
		j = N
		k = c
		l = d
		n = F
		o = g
		p = 7
		goto a
	}
	al = dy
	goto Y
Z:
	if al == 0 {
		bQ = e
		bR = al
		bS = N
		bT = c
		bU = d
		bV = F
		bW = g
		goto aB
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = 0
	if am != 1 {
		goto bk
	}
	aS = bJ
bl:
	bM = aS + bI
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	dK = base.I32_rem_u_s(aS, aP)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aO+dK))))
	dM = dJ & dL
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dM)
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
bk:
	O = bJ
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = base.I32_rem_u_s(O, aP)
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+aO))))
	aQ = O + bI
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	dE = dC & dD
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dE)
	bK = 1
	dF = base.I32_rem_u_s(O+bK, aP)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+aO))))
	bL = aQ + bK
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dI = dG & dH
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(dI)
	aR = O + 2
	if am&-2 != aR {
		O = aR
		goto bm
	}
	if am&1 == 0 {
		goto g
	}
	aS = aR
	goto bl
aa:
	m.StepsLeft = b - 1
	Fn4020(m, G, 16829911)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		h = e
		i = G
		j = P
		k = c
		l = d
		n = Q
		o = R
		p = 8
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dR = *(*int32)(unsafe.Add(a, _consts[61]))
	an = dR
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3993(m, an, 16985404, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = an
		i = aT
		j = aU
		k = c
		l = d
		n = aV
		o = aW
		p = 9
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dW = *(*int32)(unsafe.Add(a, _consts[61]))
	ao = dW
	goto al
am:
	m.StepsLeft = b - 1
	Fn3993(m, ao, 16984971, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		h = ao
		i = aX
		j = aY
		k = c
		l = d
		n = aZ
		o = a0
		p = 10
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	d1 = *(*int32)(unsafe.Add(a, _consts[62]))
	ap = d1
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3993(m, ap, 16986228, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		h = ap
		i = a1
		j = a2
		k = c
		l = d
		n = a3
		o = a4
		p = 11
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	d6 = *(*int32)(unsafe.Add(a, _consts[60]))
	aq = d6
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3993(m, aq, 16986524, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		h = aq
		i = a5
		j = a6
		k = c
		l = d
		n = a7
		o = a8
		p = 12
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	eb = *(*int32)(unsafe.Add(a, _consts[60]))
	a9 = eb
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3993(m, a9, 16986619, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		h = a9
		i = bR
		j = bS
		k = bT
		l = bU
		n = bV
		o = bW
		p = 13
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5387(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bX, bY, bZ, b0, b1, v, b2, b3, b4, b5, b6, b7, b8, e, r int32
	var ba, bb, ar, B, C, b9, ca, cb, cc, cd, ce, cf, f, cg, bc, bd int32
	var as, c, ch, be, ci, cj, d, ck, D, cl, cm, bf, bg, at, H, s int32
	var cn, S, au, av, co, bh, cp, cq, aw, cr, bi, cs, T, ct, U, q int32
	var V, w, cu, cv, cw, ax, cx, W, cy, X, cz, cA, cB, Y, cC, cD int32
	var x, cE, ay, cF, E, y, az, aA, bj, bk, bl, bm, u, t, g, cG int32
	var Z, cH, cI, cJ, cK, cL, aa, cM, cN, cO, cP, aB, bn, bo, bp, cQ int32
	var cR, cS, cT, cU, cV, cW, aC, cX, cY, aD, aE, cZ, bq, aF, br, bs int32
	var bt, c0, bu, I, aG, J, ab, aH, ac, c1, c2, bv, c3, c4, c5, bw int32
	var bx, aI, ad, aJ, c6, ae, aK, aL, c7, by, c8, c9, bz, da, bA, aM int32
	var db, aN, bB, dc, bC, af, dd, bD, bE, bF, bG, de, df, dg, dh, di int32
	var dj, ag, dk, dl, dm, K, dn, ah, do, ai, L, dp, dq, dr, aj, ds int32
	var ak, F, dt, du, dv, bH, dw, N, dx, dy, dz, al, dA, am, aO, aP int32
	var bI, bJ, O, dB, dC, aQ, dD, dE, bK, dF, dG, bL, dH, dI, aR, aS int32
	var bM, dJ, dK, dL, dM, G, P, Q, R, dN, dO, dP, aT, aU, aV, aW int32
	var dQ, dR, an, dS, dT, dU, bN, aX, aY, aZ, a0, dV, dW, ao, dX, dY int32
	var dZ, bO, a1, a2, a3, a4, d0, d1, ap, d2, d3, d4, bP, a5, a6, a7 int32
	var a8, d5, d6, aq, d7, d8, d9, bQ, bR, bS, bT, bU, bV, bW, ea, eb int32
	var a9, ec, ed, ee, h, i, j, k, l, n, o, p, ef, eg, eh, ei int32
	var ej, ek, z, el, em, en int32
	A = 0
	bX = m.G1
	if bX == 2 {
		goto h
	}
	e = l0
	r = l1
	ba = A
	bb = A
	ar = A
	B = A
	C = A
i:
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	f = A
k:
	cg = m.G1
	if cg == 0 {
		goto l
	}
	as = ba
	c = bb
m:
	ch = m.G1
	be = 0
	if base.B2i32(ch == be)|base.B2i32(f == be) != 0 {
		goto n
	}
	d = ar
o:
	ck = m.G1
	if ck != 0 {
		goto p
	}
	D = base.B2i32(r == 0)
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	at = D
	H = B
	s = C
s:
	cn = m.G1
	if cn == 0 {
		goto t
	}
	av = at
u:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	aw = av
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	q = r
	V = aw
	w = H
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	ax = V
C:
	cx = m.G1
	if cx != 0 {
		goto D
	}
	W = base.B2i32(ax == 0)
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	X = W
G:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	Y = X
I:
	cC = m.G1
	if cC == 0 {
		goto J
	}
	bk = Y
	bl = w
	bm = s
K:
	u = bk
	t = bl
	g = bm
b:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	ah = u
M:
	do = m.G1
	if do == 0 {
		goto N
	}
	ai = ah
	L = t
O:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	aj = ai
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	ak = aj
	F = L
S:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
	bH = ak
U:
	dw = m.G1
	if dw == 0 {
		goto V
	}
	N = bH
W:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	al = q
Y:
	dA = m.G1
	if dA == 0 {
		goto Z
	}
	G = al
	P = N
	Q = F
	R = g
d:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 8) != 0 {
		goto aa
	}
ab:
	dP = m.G1
	if dP == 0 {
		goto ac
	}
	aT = G
	aU = P
	aV = Q
	aW = R
ad:
	dQ = m.G1
	if dQ == 0 {
		goto ae
	}
	an = e
af:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 9) != 0 {
		goto ag
	}
ah:
	dU = m.G1
	if dU == 0 {
		goto ai
	}
	bN = an
	aX = aT
	aY = aU
	aZ = aV
	a0 = aW
aj:
	dV = m.G1
	if dV == 0 {
		goto ak
	}
	ao = bN
al:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 10) != 0 {
		goto am
	}
an:
	dZ = m.G1
	if dZ == 0 {
		goto ao
	}
	bO = ao
	a1 = aX
	a2 = aY
	a3 = aZ
	a4 = a0
ap:
	d0 = m.G1
	if d0 == 0 {
		goto aq
	}
	ap = bO
ar:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 11) != 0 {
		goto as
	}
at:
	d4 = m.G1
	if d4 == 0 {
		goto au
	}
	bP = ap
	a5 = a1
	a6 = a2
	a7 = a3
	a8 = a4
av:
	d5 = m.G1
	if d5 == 0 {
		goto aw
	}
	aq = bP
ax:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 12) != 0 {
		goto ay
	}
az:
	d9 = m.G1
	if d9 == 0 {
		goto aA
	}
	bQ = aq
	bR = a5
	bS = a6
	bT = c
	bU = d
	bV = a7
	bW = a8
aB:
	ea = m.G1
	if ea == 0 {
		goto aC
	}
	a9 = bQ
aD:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 13) != 0 {
		goto aE
	}
aF:
	ee = m.G1
	if ee == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 28
	b1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = b2
	r = b8
	ba = b3
	bb = b4
	ar = b5
	B = b6
	C = b7
	goto i
a:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = p
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 28
	m.StepsLeft = b
	return 0
j:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	f = cf
	goto k
l:
	bc = m.G0
	bd = bc - 16
	m.G0 = bd
	as = bc
	c = bd
	goto m
n:
	m.StepsLeft = b - 1
	ci = Fn5333(m, e)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = e
		i = r
		j = as
		k = c
		l = ar
		n = B
		o = C
		p = 0
		goto a
	}
	d = ci
	goto o
p:
	D = as
	goto q
r:
	if D != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	if r&3 != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if cm&31 != 12 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bg = bf & -2
	at = bg
	H = bg
	s = bf
	goto s
t:
	S = at
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 17969552 {
		aw = S
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if au != 0 {
		S = au
		goto aH
	}
	av = au
	goto u
v:
	m.StepsLeft = b - 1
	Fn4019(m, H, 17969552)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cp = m.G1
	if cp == bh {
		h = e
		i = r
		j = av
		k = c
		l = d
		n = H
		o = s
		p = bh
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bi = r + 20
	if s&1 == 0 {
		goto aI
	}
	T = bi
aJ:
	ct = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if ct == 0 {
		aT = T
		aU = aw
		aV = H
		aW = s
		goto ad
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	q = T
	V = c + 12
	w = c + 4
	goto A
aI:
	cs = *(*int32)(unsafe.Add(a, uint32(bi)))
	T = cs
	goto aJ
B:
	m.StepsLeft = b - 1
	cv = Fn5324(m, d, V, w)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		h = e
		i = q
		j = V
		k = c
		l = d
		n = w
		o = s
		p = 2
		goto a
	}
	ax = cv
	goto C
D:
	W = ax
	goto E
F:
	if W != 0 {
		u = W
		t = w
		g = s
		goto b
	}
	X = c + 8
	goto G
H:
	m.StepsLeft = b - 1
	cA = Fn5324(m, q, X, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		h = e
		i = q
		j = X
		k = c
		l = d
		n = w
		o = s
		p = 3
		goto a
	}
	Y = cA
	goto I
J:
	cD = base.B2i32(Y == 0)
	if Y == 0 {
		u = cD
		t = w
		g = s
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = base.B2i32(x == 0)
	if x == 0 {
		u = cE
		t = x
		g = s
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = base.B2i32(ay == 0)
	if ay == 0 {
		u = cF
		t = x
		g = s
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 0 {
		u = E
		t = x
		g = s
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		u = E
		t = x
		g = y
		goto b
	}
	az = base.B2i32(uint32(x) <= uint32(y-E))
	if uint32(y) < uint32(E) {
		goto aK
	}
	aA = az
aL:
	bj = base.B2i32(aA == 0)
	if aA == 0 {
		bN = e
		aX = q
		aY = bj
		aZ = az
		a0 = y
		goto aj
	}
	bk = bj
	bl = az
	bm = y
	goto K
aK:
	aA = base.B2i32(uint32(ay) <= uint32(E-y))
	goto aL
L:
	Z = 0
	cH = m.G1
	if cH == 2 {
		goto aM
	}
	aB = d
	bn = Z
	bo = Z
	bp = Z
aN:
	cQ = m.G1
	if cQ == 2 {
		goto aO
	}
	aC = Z
aP:
	cX = m.G1
	if cX == 0 {
		goto aQ
	}
	aD = bn
	aE = bp
aR:
	cZ = m.G1
	if aE != 0 {
		goto aS
	}
	bq = 1
aT:
	if bq == 0 {
		af = aD
		goto e
	}
	aF = aB
	br = aD
	bs = bo
	bt = aE
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto aV
	}
	J = aF
	ab = br
	aH = bs
	ac = bt
aW:
	c1 = m.G1
	if c1 == 0 {
		goto aX
	}
aY:
	c2 = m.G1
	bv = 0
	if base.B2i32(c2 == bv)|base.B2i32(aC == bv) != 0 {
		goto aZ
	}
a0:
	c4 = m.G1
	if c4 == 0 {
		goto a1
	}
a2:
	c5 = m.G1
	if c5 == 0 {
		goto a3
	}
	aI = ab
	ad = aH
	aJ = ac
a4:
	c6 = m.G1
	if c6 == 0 {
		goto a5
	}
	aL = aI
a6:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(aC == 1) != 0 {
		goto a7
	}
a8:
	c9 = m.G1
	if c9 == 0 {
		goto a9
	}
	bz = aL
ba:
	da = m.G1
	if da == 0 {
		goto bb
	}
	bC = bz
bc:
	af = bC
e:
	dd = m.G1
	if dd == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dn = m.G1
	if dn == 1 {
		h = e
		i = q
		j = u
		k = c
		l = d
		n = t
		o = g
		p = 4
		goto a
	}
	ah = K
	goto M
aM:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aB = cM
	bn = cN
	bo = cP
	bp = cO
	goto aN
f:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bG
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = J
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bE
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	K = 0
	goto c
aO:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aC = cW
	goto aP
aQ:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aB+8))))
	aD = 1
	aE = cY & 128
	goto aR
aS:
	bq = cZ
	goto aT
aV:
	bu = 0
	I = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if I == 2 {
		af = bu
		goto e
	}
	if I == 0 {
		goto be
	}
	if I&3 != 0 {
		goto bf
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if aG&2048 != 0 {
		goto bg
	}
	J = I
	ab = bu
	aH = aG
	ac = aG&31 - 5
	goto aW
be:
	K = 1
	goto c
bf:
	K = 1
	goto c
bg:
	K = 1
	goto c
aX:
	switch ac {
	case 0:
		af = ab
		goto e
	default:
	case 7:
		goto a2
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4020(m, J, 16829911)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		bD = ab
		bE = aH
		bF = ac
		bG = 0
		goto f
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bw = *(*int32)(unsafe.Add(a, uint32(J+16)))
	bx = bw & -2
	aI = bx
	ad = bw
	aJ = bx
	goto a4
a5:
	ae = aI
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 17969552 {
		bz = ae
		goto ba
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if aK != 0 {
		ae = aK
		goto bh
	}
	aL = aK
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn4019(m, aJ, 17969552)
	a = m.M
	b = m.StepsLeft
	by = 1
	c8 = m.G1
	if c8 == by {
		bD = aL
		bE = ad
		bF = aJ
		bG = by
		goto f
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	bA = J + 20
	aM = 1
	if ad&aM == 0 {
		goto bi
	}
	aN = bA
bj:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aN+8))))
	dc = base.B2i32(bB&128 == 0)
	if bB&128 == 0 {
		aF = aN
		br = aM
		bs = ad
		bt = dc
		goto aU
	}
	bC = aM
	goto bc
bi:
	db = *(*int32)(unsafe.Add(a, uint32(bA)))
	aN = db
	goto bj
bd:
	K = af
	goto c
N:
	if ah != 0 {
		bO = e
		a1 = q
		a2 = ah
		a3 = t
		a4 = g
		goto ap
	}
	ai = c + 12
	L = c + 8
	goto O
P:
	m.StepsLeft = b - 1
	dq = Fn5324(m, d, ai, L)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		h = e
		i = q
		j = ai
		k = c
		l = d
		n = L
		o = g
		p = 5
		goto a
	}
	aj = dq
	goto Q
R:
	if aj == 0 {
		bP = e
		a5 = q
		a6 = aj
		a7 = L
		a8 = g
		goto av
	}
	ak = c + 8
	F = c + 4
	goto S
T:
	m.StepsLeft = b - 1
	du = Fn5324(m, d, ak, F)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		h = e
		i = q
		j = ak
		k = c
		l = d
		n = F
		o = g
		p = 6
		goto a
	}
	bH = du
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	N = c + 12
	goto W
X:
	m.StepsLeft = b - 1
	dy = Fn5324(m, q, N, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = e
		i = q
		j = N
		k = c
		l = d
		n = F
		o = g
		p = 7
		goto a
	}
	al = dy
	goto Y
Z:
	if al == 0 {
		bQ = e
		bR = al
		bS = N
		bT = c
		bU = d
		bV = F
		bW = g
		goto aB
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = 0
	if am != 1 {
		goto bk
	}
	aS = bJ
bl:
	bM = aS + bI
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	dK = base.I32_rem_u_s(aS, aP)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aO+dK))))
	dM = dJ | dL
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dM)
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
bk:
	O = bJ
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = base.I32_rem_u_s(O, aP)
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+aO))))
	aQ = O + bI
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	dE = dC | dD
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dE)
	bK = 1
	dF = base.I32_rem_u_s(O+bK, aP)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+aO))))
	bL = aQ + bK
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dI = dG | dH
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(dI)
	aR = O + 2
	if am&-2 != aR {
		O = aR
		goto bm
	}
	if am&1 == 0 {
		goto g
	}
	aS = aR
	goto bl
aa:
	m.StepsLeft = b - 1
	Fn4020(m, G, 16829911)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		h = e
		i = G
		j = P
		k = c
		l = d
		n = Q
		o = R
		p = 8
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dR = *(*int32)(unsafe.Add(a, _consts[61]))
	an = dR
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3993(m, an, 16985404, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = an
		i = aT
		j = aU
		k = c
		l = d
		n = aV
		o = aW
		p = 9
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dW = *(*int32)(unsafe.Add(a, _consts[61]))
	ao = dW
	goto al
am:
	m.StepsLeft = b - 1
	Fn3993(m, ao, 16984971, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		h = ao
		i = aX
		j = aY
		k = c
		l = d
		n = aZ
		o = a0
		p = 10
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	d1 = *(*int32)(unsafe.Add(a, _consts[62]))
	ap = d1
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3993(m, ap, 16986228, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		h = ap
		i = a1
		j = a2
		k = c
		l = d
		n = a3
		o = a4
		p = 11
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	d6 = *(*int32)(unsafe.Add(a, _consts[60]))
	aq = d6
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3993(m, aq, 16986524, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		h = aq
		i = a5
		j = a6
		k = c
		l = d
		n = a7
		o = a8
		p = 12
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	eb = *(*int32)(unsafe.Add(a, _consts[60]))
	a9 = eb
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3993(m, a9, 16986619, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		h = a9
		i = bR
		j = bS
		k = bT
		l = bU
		n = bV
		o = bW
		p = 13
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5388(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bX, bY, bZ, b0, b1, v, b2, b3, b4, b5, b6, b7, b8, e, r int32
	var ba, bb, ar, B, C, b9, ca, cb, cc, cd, ce, cf, f, cg, bc, bd int32
	var as, c, ch, be, ci, cj, d, ck, D, cl, cm, bf, bg, at, H, s int32
	var cn, S, au, av, co, bh, cp, cq, aw, cr, bi, cs, T, ct, U, q int32
	var V, w, cu, cv, cw, ax, cx, W, cy, X, cz, cA, cB, Y, cC, cD int32
	var x, cE, ay, cF, E, y, az, aA, bj, bk, bl, bm, u, t, g, cG int32
	var Z, cH, cI, cJ, cK, cL, aa, cM, cN, cO, cP, aB, bn, bo, bp, cQ int32
	var cR, cS, cT, cU, cV, cW, aC, cX, cY, aD, aE, cZ, bq, aF, br, bs int32
	var bt, c0, bu, I, aG, J, ab, aH, ac, c1, c2, bv, c3, c4, c5, bw int32
	var bx, aI, ad, aJ, c6, ae, aK, aL, c7, by, c8, c9, bz, da, bA, aM int32
	var db, aN, bB, dc, bC, af, dd, bD, bE, bF, bG, de, df, dg, dh, di int32
	var dj, ag, dk, dl, dm, K, dn, ah, do, ai, L, dp, dq, dr, aj, ds int32
	var ak, F, dt, du, dv, bH, dw, N, dx, dy, dz, al, dA, am, aO, aP int32
	var bI, bJ, O, dB, dC, aQ, dD, dE, bK, dF, dG, bL, dH, dI, aR, aS int32
	var bM, dJ, dK, dL, dM, G, P, Q, R, dN, dO, dP, aT, aU, aV, aW int32
	var dQ, dR, an, dS, dT, dU, bN, aX, aY, aZ, a0, dV, dW, ao, dX, dY int32
	var dZ, bO, a1, a2, a3, a4, d0, d1, ap, d2, d3, d4, bP, a5, a6, a7 int32
	var a8, d5, d6, aq, d7, d8, d9, bQ, bR, bS, bT, bU, bV, bW, ea, eb int32
	var a9, ec, ed, ee, h, i, j, k, l, n, o, p, ef, eg, eh, ei int32
	var ej, ek, z, el, em, en int32
	A = 0
	bX = m.G1
	if bX == 2 {
		goto h
	}
	e = l0
	r = l1
	ba = A
	bb = A
	ar = A
	B = A
	C = A
i:
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	f = A
k:
	cg = m.G1
	if cg == 0 {
		goto l
	}
	as = ba
	c = bb
m:
	ch = m.G1
	be = 0
	if base.B2i32(ch == be)|base.B2i32(f == be) != 0 {
		goto n
	}
	d = ar
o:
	ck = m.G1
	if ck != 0 {
		goto p
	}
	D = base.B2i32(r == 0)
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	at = D
	H = B
	s = C
s:
	cn = m.G1
	if cn == 0 {
		goto t
	}
	av = at
u:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	aw = av
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	q = r
	V = aw
	w = H
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	ax = V
C:
	cx = m.G1
	if cx != 0 {
		goto D
	}
	W = base.B2i32(ax == 0)
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	X = W
G:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	Y = X
I:
	cC = m.G1
	if cC == 0 {
		goto J
	}
	bk = Y
	bl = w
	bm = s
K:
	u = bk
	t = bl
	g = bm
b:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	ah = u
M:
	do = m.G1
	if do == 0 {
		goto N
	}
	ai = ah
	L = t
O:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	aj = ai
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	ak = aj
	F = L
S:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
	bH = ak
U:
	dw = m.G1
	if dw == 0 {
		goto V
	}
	N = bH
W:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	al = q
Y:
	dA = m.G1
	if dA == 0 {
		goto Z
	}
	G = al
	P = N
	Q = F
	R = g
d:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 8) != 0 {
		goto aa
	}
ab:
	dP = m.G1
	if dP == 0 {
		goto ac
	}
	aT = G
	aU = P
	aV = Q
	aW = R
ad:
	dQ = m.G1
	if dQ == 0 {
		goto ae
	}
	an = e
af:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 9) != 0 {
		goto ag
	}
ah:
	dU = m.G1
	if dU == 0 {
		goto ai
	}
	bN = an
	aX = aT
	aY = aU
	aZ = aV
	a0 = aW
aj:
	dV = m.G1
	if dV == 0 {
		goto ak
	}
	ao = bN
al:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 10) != 0 {
		goto am
	}
an:
	dZ = m.G1
	if dZ == 0 {
		goto ao
	}
	bO = ao
	a1 = aX
	a2 = aY
	a3 = aZ
	a4 = a0
ap:
	d0 = m.G1
	if d0 == 0 {
		goto aq
	}
	ap = bO
ar:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 11) != 0 {
		goto as
	}
at:
	d4 = m.G1
	if d4 == 0 {
		goto au
	}
	bP = ap
	a5 = a1
	a6 = a2
	a7 = a3
	a8 = a4
av:
	d5 = m.G1
	if d5 == 0 {
		goto aw
	}
	aq = bP
ax:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 12) != 0 {
		goto ay
	}
az:
	d9 = m.G1
	if d9 == 0 {
		goto aA
	}
	bQ = aq
	bR = a5
	bS = a6
	bT = c
	bU = d
	bV = a7
	bW = a8
aB:
	ea = m.G1
	if ea == 0 {
		goto aC
	}
	a9 = bQ
aD:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 13) != 0 {
		goto aE
	}
aF:
	ee = m.G1
	if ee == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 28
	b1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = b2
	r = b8
	ba = b3
	bb = b4
	ar = b5
	B = b6
	C = b7
	goto i
a:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = p
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 28
	m.StepsLeft = b
	return 0
j:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	f = cf
	goto k
l:
	bc = m.G0
	bd = bc - 16
	m.G0 = bd
	as = bc
	c = bd
	goto m
n:
	m.StepsLeft = b - 1
	ci = Fn5333(m, e)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = e
		i = r
		j = as
		k = c
		l = ar
		n = B
		o = C
		p = 0
		goto a
	}
	d = ci
	goto o
p:
	D = as
	goto q
r:
	if D != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	if r&3 != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if cm&31 != 12 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bg = bf & -2
	at = bg
	H = bg
	s = bf
	goto s
t:
	S = at
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 17969552 {
		aw = S
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if au != 0 {
		S = au
		goto aH
	}
	av = au
	goto u
v:
	m.StepsLeft = b - 1
	Fn4019(m, H, 17969552)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cp = m.G1
	if cp == bh {
		h = e
		i = r
		j = av
		k = c
		l = d
		n = H
		o = s
		p = bh
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bi = r + 20
	if s&1 == 0 {
		goto aI
	}
	T = bi
aJ:
	ct = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if ct == 0 {
		aT = T
		aU = aw
		aV = H
		aW = s
		goto ad
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	q = T
	V = c + 12
	w = c + 4
	goto A
aI:
	cs = *(*int32)(unsafe.Add(a, uint32(bi)))
	T = cs
	goto aJ
B:
	m.StepsLeft = b - 1
	cv = Fn5324(m, d, V, w)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		h = e
		i = q
		j = V
		k = c
		l = d
		n = w
		o = s
		p = 2
		goto a
	}
	ax = cv
	goto C
D:
	W = ax
	goto E
F:
	if W != 0 {
		u = W
		t = w
		g = s
		goto b
	}
	X = c + 8
	goto G
H:
	m.StepsLeft = b - 1
	cA = Fn5324(m, q, X, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		h = e
		i = q
		j = X
		k = c
		l = d
		n = w
		o = s
		p = 3
		goto a
	}
	Y = cA
	goto I
J:
	cD = base.B2i32(Y == 0)
	if Y == 0 {
		u = cD
		t = w
		g = s
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = base.B2i32(x == 0)
	if x == 0 {
		u = cE
		t = x
		g = s
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = base.B2i32(ay == 0)
	if ay == 0 {
		u = cF
		t = x
		g = s
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 0 {
		u = E
		t = x
		g = s
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		u = E
		t = x
		g = y
		goto b
	}
	az = base.B2i32(uint32(x) <= uint32(y-E))
	if uint32(y) < uint32(E) {
		goto aK
	}
	aA = az
aL:
	bj = base.B2i32(aA == 0)
	if aA == 0 {
		bN = e
		aX = q
		aY = bj
		aZ = az
		a0 = y
		goto aj
	}
	bk = bj
	bl = az
	bm = y
	goto K
aK:
	aA = base.B2i32(uint32(ay) <= uint32(E-y))
	goto aL
L:
	Z = 0
	cH = m.G1
	if cH == 2 {
		goto aM
	}
	aB = d
	bn = Z
	bo = Z
	bp = Z
aN:
	cQ = m.G1
	if cQ == 2 {
		goto aO
	}
	aC = Z
aP:
	cX = m.G1
	if cX == 0 {
		goto aQ
	}
	aD = bn
	aE = bp
aR:
	cZ = m.G1
	if aE != 0 {
		goto aS
	}
	bq = 1
aT:
	if bq == 0 {
		af = aD
		goto e
	}
	aF = aB
	br = aD
	bs = bo
	bt = aE
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto aV
	}
	J = aF
	ab = br
	aH = bs
	ac = bt
aW:
	c1 = m.G1
	if c1 == 0 {
		goto aX
	}
aY:
	c2 = m.G1
	bv = 0
	if base.B2i32(c2 == bv)|base.B2i32(aC == bv) != 0 {
		goto aZ
	}
a0:
	c4 = m.G1
	if c4 == 0 {
		goto a1
	}
a2:
	c5 = m.G1
	if c5 == 0 {
		goto a3
	}
	aI = ab
	ad = aH
	aJ = ac
a4:
	c6 = m.G1
	if c6 == 0 {
		goto a5
	}
	aL = aI
a6:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(aC == 1) != 0 {
		goto a7
	}
a8:
	c9 = m.G1
	if c9 == 0 {
		goto a9
	}
	bz = aL
ba:
	da = m.G1
	if da == 0 {
		goto bb
	}
	bC = bz
bc:
	af = bC
e:
	dd = m.G1
	if dd == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dn = m.G1
	if dn == 1 {
		h = e
		i = q
		j = u
		k = c
		l = d
		n = t
		o = g
		p = 4
		goto a
	}
	ah = K
	goto M
aM:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aB = cM
	bn = cN
	bo = cP
	bp = cO
	goto aN
f:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bG
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = J
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bE
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	K = 0
	goto c
aO:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aC = cW
	goto aP
aQ:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aB+8))))
	aD = 1
	aE = cY & 128
	goto aR
aS:
	bq = cZ
	goto aT
aV:
	bu = 0
	I = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if I == 2 {
		af = bu
		goto e
	}
	if I == 0 {
		goto be
	}
	if I&3 != 0 {
		goto bf
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if aG&2048 != 0 {
		goto bg
	}
	J = I
	ab = bu
	aH = aG
	ac = aG&31 - 5
	goto aW
be:
	K = 1
	goto c
bf:
	K = 1
	goto c
bg:
	K = 1
	goto c
aX:
	switch ac {
	case 0:
		af = ab
		goto e
	default:
	case 7:
		goto a2
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4020(m, J, 16829911)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		bD = ab
		bE = aH
		bF = ac
		bG = 0
		goto f
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bw = *(*int32)(unsafe.Add(a, uint32(J+16)))
	bx = bw & -2
	aI = bx
	ad = bw
	aJ = bx
	goto a4
a5:
	ae = aI
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 17969552 {
		bz = ae
		goto ba
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if aK != 0 {
		ae = aK
		goto bh
	}
	aL = aK
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn4019(m, aJ, 17969552)
	a = m.M
	b = m.StepsLeft
	by = 1
	c8 = m.G1
	if c8 == by {
		bD = aL
		bE = ad
		bF = aJ
		bG = by
		goto f
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	bA = J + 20
	aM = 1
	if ad&aM == 0 {
		goto bi
	}
	aN = bA
bj:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aN+8))))
	dc = base.B2i32(bB&128 == 0)
	if bB&128 == 0 {
		aF = aN
		br = aM
		bs = ad
		bt = dc
		goto aU
	}
	bC = aM
	goto bc
bi:
	db = *(*int32)(unsafe.Add(a, uint32(bA)))
	aN = db
	goto bj
bd:
	K = af
	goto c
N:
	if ah != 0 {
		bO = e
		a1 = q
		a2 = ah
		a3 = t
		a4 = g
		goto ap
	}
	ai = c + 12
	L = c + 8
	goto O
P:
	m.StepsLeft = b - 1
	dq = Fn5324(m, d, ai, L)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		h = e
		i = q
		j = ai
		k = c
		l = d
		n = L
		o = g
		p = 5
		goto a
	}
	aj = dq
	goto Q
R:
	if aj == 0 {
		bP = e
		a5 = q
		a6 = aj
		a7 = L
		a8 = g
		goto av
	}
	ak = c + 8
	F = c + 4
	goto S
T:
	m.StepsLeft = b - 1
	du = Fn5324(m, d, ak, F)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		h = e
		i = q
		j = ak
		k = c
		l = d
		n = F
		o = g
		p = 6
		goto a
	}
	bH = du
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	N = c + 12
	goto W
X:
	m.StepsLeft = b - 1
	dy = Fn5324(m, q, N, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = e
		i = q
		j = N
		k = c
		l = d
		n = F
		o = g
		p = 7
		goto a
	}
	al = dy
	goto Y
Z:
	if al == 0 {
		bQ = e
		bR = al
		bS = N
		bT = c
		bU = d
		bV = F
		bW = g
		goto aB
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = 0
	if am != 1 {
		goto bk
	}
	aS = bJ
bl:
	bM = aS + bI
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	dK = base.I32_rem_u_s(aS, aP)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aO+dK))))
	dM = dJ ^ dL
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dM)
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
bk:
	O = bJ
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = base.I32_rem_u_s(O, aP)
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+aO))))
	aQ = O + bI
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	dE = dC ^ dD
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dE)
	bK = 1
	dF = base.I32_rem_u_s(O+bK, aP)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+aO))))
	bL = aQ + bK
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dI = dG ^ dH
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(dI)
	aR = O + 2
	if am&-2 != aR {
		O = aR
		goto bm
	}
	if am&1 == 0 {
		goto g
	}
	aS = aR
	goto bl
aa:
	m.StepsLeft = b - 1
	Fn4020(m, G, 16829911)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		h = e
		i = G
		j = P
		k = c
		l = d
		n = Q
		o = R
		p = 8
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dR = *(*int32)(unsafe.Add(a, _consts[61]))
	an = dR
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3993(m, an, 16985404, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = an
		i = aT
		j = aU
		k = c
		l = d
		n = aV
		o = aW
		p = 9
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dW = *(*int32)(unsafe.Add(a, _consts[61]))
	ao = dW
	goto al
am:
	m.StepsLeft = b - 1
	Fn3993(m, ao, 16984971, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		h = ao
		i = aX
		j = aY
		k = c
		l = d
		n = aZ
		o = a0
		p = 10
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	d1 = *(*int32)(unsafe.Add(a, _consts[62]))
	ap = d1
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3993(m, ap, 16986228, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		h = ap
		i = a1
		j = a2
		k = c
		l = d
		n = a3
		o = a4
		p = 11
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	d6 = *(*int32)(unsafe.Add(a, _consts[60]))
	aq = d6
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3993(m, aq, 16986524, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		h = aq
		i = a5
		j = a6
		k = c
		l = d
		n = a7
		o = a8
		p = 12
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	eb = *(*int32)(unsafe.Add(a, _consts[60]))
	a9 = eb
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3993(m, a9, 16986619, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		h = a9
		i = bR
		j = bS
		k = bT
		l = bU
		n = bV
		o = bW
		p = 13
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bI, bJ, bK, bL, bM, w, bN, bO, bP, bQ, bR, bS, bT, bU, f int32
	var d, c, t, g, a0, a1, a2, bV, bW, bX, bY, bZ, b0, b1, h, b2 int32
	var b3, a3, a4, b4, i, e, D, a5, b5, b6, a6, b7, a7, a8, a9, aB int32
	var b8, ba, b9, ca, K, cb, cc, bb, cd, Z, ce, bc, cf, cg, ch, ci int32
	var cj, aa, ck, cl, cm, cn, aC, aD, ab, bd, co, cp, cq, cr, cs, ct int32
	var cu, aE, cv, cw, ac, cx, be, cy, cz, ad, bf, cA, aF, cB, bg, cC int32
	var cD, bh, bi, bj, cE, cF, cG, cH, cI, cJ, ae, cK, cL, cM, bk, cN int32
	var r, cO, cP, cQ, af, cR, cS, cT, bl, cU, cV, cW, ag, E, ah, ai int32
	var cX, bm, cY, cZ, L, c0, bn, bo, aG, bp, aH, aI, aJ, c1, c2, c3 int32
	var F, N, aj, O, G, aK, c4, c5, bq, c6, c7, br, T, ak, c8, bs int32
	var c9, da, H, db, bt, bu, u, x, v, y, z, A, dc, dd, de, al int32
	var df, I, P, B, Q, J, R, dg, dh, di, dj, am, dk, dl, U, an int32
	var V, ao, ap, aq, dm, dn, do, ar, dp, dq, aL, aM, as, aN, aO, aP int32
	var dr, ds, W, at, aQ, au, aR, av, dt, du, bv, bw, dv, bx, dw, by int32
	var bz, aS, aw, dx, bA, dy, dz, X, dA, bB, aT, bC, bD, bE, ax, Y int32
	var aU, ay, aV, aW, dB, dC, dD, aX, az, aY, aZ, dE, bF, dF, dG, aA int32
	var dH, bG, bH, s, dI, j, k, l, n, o, p, q, dJ, dK, dL, dM int32
	var dN, dO, C, dP, dQ, dR int32
	S = 0
	bI = m.G1
	if bI == 2 {
		goto i
	}
	f = l0
	d = l1
	c = l2
	t = l3
	g = l4
	a0 = S
	a1 = S
	a2 = S
j:
	bV = m.G1
	if bV == 2 {
		goto k
	}
	h = S
l:
	b2 = m.G1
	if b2 == 0 {
		goto m
	}
	i = a0
	e = a1
	D = a2
	a5 = S
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	aB = t
p:
	b8 = m.G1
	ba = 0
	if base.B2i32(b8 == ba)|base.B2i32(h == ba) != 0 {
		goto q
	}
	K = aB
r:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	Z = i
t:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
	r = Z
v:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 3) != 0 {
		goto w
	}
	af = K
x:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 4) != 0 {
		goto y
	}
	bl = af
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	ag = c
	E = bl
	ah = g
	ai = e
B:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 5) != 0 {
		goto C
	}
	L = ag
D:
	c0 = m.G1
	if c0 == 0 {
		goto E
	}
	aH = d
	aI = ah
	aJ = ai
F:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(h == 6) != 0 {
		goto G
	}
H:
	c3 = m.G1
	if c3 == 0 {
		s = E
		goto b
	}
	F = aH
	N = L
	aj = E
	O = aI
	G = r
	aK = aJ
I:
	c4 = m.G1
	if c4 == 0 {
		goto J
	}
	T = aj
	ak = aK
K:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 7) != 0 {
		goto L
	}
	H = ak
M:
	db = m.G1
	if db == 0 {
		goto N
	}
	u = F
	x = N
	v = T
	y = O
	z = G
	A = H
c:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(h == 8) != 0 {
		goto O
	}
	al = A
P:
	df = m.G1
	if df == 0 {
		goto Q
	}
	I = u
	P = x
	B = v
	Q = y
	J = z
	R = al
d:
	dg = m.G1
	if dg|J == 0 {
		aL = I
		aM = P
		as = B
		aN = Q
		aO = J
		aP = R
		goto R
	}
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(h == 9) != 0 {
		goto S
	}
	am = J
T:
	dk = m.G1
	if dk == 0 {
		goto U
	}
	U = I
	an = P
	V = B
	ao = Q
	ap = am
	aq = R
V:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 10) != 0 {
		goto W
	}
	ar = ap
X:
	dp = m.G1
	if dp == 0 {
		goto Y
	}
	aL = U
	aM = an
	as = V
	aN = ao
	aO = ar
	aP = aq
R:
	dr = m.G1
	if dr == 0 {
		goto Z
	}
	W = aL
	at = aM
	aQ = as
	au = aN
	aR = aO
	av = aP
e:
	dt = m.G1
	if dt == 0 {
		goto aa
	}
	aS = aQ
	aw = aR
ab:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(h == 11) != 0 {
		goto ac
	}
	X = aw
ad:
	dA = m.G1
	if dA == 0 {
		goto ae
	}
	bD = aS
	bE = av
af:
	ax = W
	Y = at
	aU = bD
	ay = au
	aV = X
	aW = bE
f:
	dB = m.G1
	if dB == 0 {
		goto ag
	}
	az = Y
	aY = aU
	aZ = aV
ah:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(h == 12) != 0 {
		goto ai
	}
	aA = az
aj:
	dH = m.G1
	if dH == 0 {
		goto ak
	}
al:
	s = aY
b:
	dI = m.G1
	if dI == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 32
	bM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(w)))
	bO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = bN
	d = bU
	c = bO
	t = bP
	g = bQ
	a0 = bR
	a1 = bS
	a2 = bT
	goto j
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = q
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = D
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 32
	m.StepsLeft = b
	return 0
k:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	h = b1
	goto l
m:
	b3 = m.G0
	a3 = b3 - 32
	m.G0 = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	b4 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	i = b4
	e = a4
	D = a3
	a5 = base.B2i32(a4 == 0)
	goto n
o:
	if a5 != 0 {
		F = d
		N = c
		aj = t
		O = g
		G = i
		aK = e
		goto I
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = int32(uint32(b6)>>8) & 127
	switch a6 - 95 {
	case 0, 14:
		goto an
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	default:
	}
	if a6 != 59 {
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	}
an:
	if i == 0 {
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = int32(uint32(b7)>>8) & 127
	switch a7 - 95 {
	case 0, 14:
		goto ao
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	default:
	}
	if a7 != 59 {
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	}
ao:
	a8 = 0
	a9 = base.B2i32(t == a8)
	if a9 != a8 {
		aB = a9
		goto p
	}
	s = 1
	goto b
q:
	m.StepsLeft = b - 1
	b9 = Fn5544(m, e)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		j = d
		k = c
		l = aB
		n = g
		o = i
		p = e
		q = 0
		goto a
	}
	K = b9
	goto r
s:
	m.StepsLeft = b - 1
	cc = Fn5544(m, i)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cd = m.G1
	if cd == bb {
		j = d
		k = c
		l = K
		n = g
		o = i
		p = e
		q = bb
		goto a
	}
	Z = cc
	goto t
u:
	bc = 0
	cf = m.G1
	if cf == 2 {
		goto ap
	}
	aC = K
	aD = Z
	ab = g
	bd = bc
aq:
	co = m.G1
	if co == 2 {
		goto ar
	}
	aE = bc
as:
	cv = m.G1
	if cv == 0 {
		goto at
	}
	ac = bd
au:
	cx = m.G1
	be = 0
	if base.B2i32(cx == be)|base.B2i32(aE == be) != 0 {
		goto av
	}
	ad = ac
aw:
	if ab != 0 {
		goto ax
	}
	bf = 0
ay:
	cA = m.G1
	if cA != 0 {
		goto az
	}
	aF = bf
aA:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(aE == 1) != 0 {
		goto aB
	}
aC:
	cD = m.G1
	if cD == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cN = m.G1
	if cN == 1 {
		j = d
		k = c
		l = K
		n = g
		o = Z
		p = e
		q = 2
		goto a
	}
	r = bk
	goto v
ap:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	cl = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aC = ck
	aD = cn
	ab = cl
	bd = cm
	goto aq
h:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bj
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bi
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	bk = 0
	goto g
ar:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aE = cu
	goto as
at:
	cw = *(*int32)(unsafe.Add(a, _consts[63]))
	ac = cw
	goto au
av:
	m.StepsLeft = b - 1
	cy = Fn6068(m, ac)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		bh = ab
		bi = ac
		bj = 0
		goto h
	}
	ad = cy
	goto aw
ax:
	bf = 6
	goto ay
az:
	aF = ab
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn6816(m, ad, aC, aD, aF)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cC = m.G1
	if cC == bg {
		bh = aF
		bi = ad
		bj = bg
		goto h
	}
	goto aC
aD:
	bk = ad
	goto g
w:
	m.StepsLeft = b - 1
	cP = Fn6077(m, r)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		j = d
		k = c
		l = K
		n = g
		o = r
		p = e
		q = 3
		goto a
	}
	af = cP
	goto x
y:
	m.StepsLeft = b - 1
	cS = Fn6658(m, af)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		j = d
		k = c
		l = af
		n = g
		o = r
		p = e
		q = 4
		goto a
	}
	bl = cS
	goto z
A:
	cV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = r
	ag = cW >> 15
	E = 1
	ah = D + 16
	ai = cV
	goto B
C:
	bm = 1
	m.StepsLeft = b - 1
	cY = Fn5417(m, f, ag, ai, 7, bm, ah)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == bm {
		j = d
		k = ag
		l = E
		n = ah
		o = r
		p = ai
		q = 5
		goto a
	}
	L = cY
	goto D
E:
	bn = L + 8
	bo = d + 12
	aG = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = aG
	*(*int32)(unsafe.Add(a, uint32(bo))) = L
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = L
	if r == 0 {
		s = E
		goto b
	}
	bp = r & 3
	if bp != 0 {
		s = E
		goto b
	}
	aH = bp
	aI = bn
	aJ = aG
	goto F
G:
	m.StepsLeft = b - 1
	Fn4467(m, f, r)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		j = aH
		k = L
		l = E
		n = aI
		o = r
		p = aJ
		q = 6
		goto a
	}
	goto H
J:
	if aj != 0 {
		I = F
		P = N
		B = aj
		Q = O
		J = G
		R = aK
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bq = *(*int32)(unsafe.Add(a, uint32(c5 - -64)))
	if bq == 0 {
		goto aE
	}
	br = bq
aF:
	T = 0
	ak = br
	goto K
aE:
	c6 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+36)))
	br = c7
	goto aF
L:
	bs = 0
	m.StepsLeft = b - 1
	c9 = Fn5414(m, f, ak, -1, 14, bs, bs)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		j = F
		k = N
		l = T
		n = O
		o = G
		p = ak
		q = 7
		goto a
	}
	H = c9
	goto M
N:
	bt = F + 12
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = bu
	*(*int32)(unsafe.Add(a, uint32(bt))) = H
	*(*int32)(unsafe.Add(a, uint32(bu+4))) = H
	if G != 0 {
		U = F
		an = N
		V = T
		ao = O
		ap = G
		aq = H
		goto V
	}
	W = F
	at = N
	aQ = T
	au = O
	aR = G
	av = H
	goto e
O:
	m.StepsLeft = b - 1
	dd = Fn5421(m, f, u, A, v)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		j = u
		k = x
		l = v
		n = y
		o = z
		p = A
		q = 8
		goto a
	}
	al = dd
	goto P
Q:
	if al != 0 {
		I = u
		P = x
		B = v
		Q = y
		J = z
		R = al
		goto d
	}
	s = 0
	goto b
S:
	m.StepsLeft = b - 1
	di = Fn5421(m, f, I, J, B)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		j = I
		k = P
		l = B
		n = Q
		o = J
		p = R
		q = 9
		goto a
	}
	am = di
	goto T
U:
	if am == 0 {
		goto aG
	}
	dl = base.B2i32(B == 0)
	if B == 0 {
		ax = I
		Y = P
		aU = dl
		ay = Q
		aV = am
		aW = R
		goto f
	}
	s = 1
	goto b
aG:
	s = 0
	goto b
W:
	m.StepsLeft = b - 1
	dn = Fn5421(m, f, U, ap, 0)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		j = U
		k = an
		l = V
		n = ao
		o = ap
		p = aq
		q = 10
		goto a
	}
	ar = dn
	goto X
Y:
	dq = base.B2i32(ar == 0)
	if ar == 0 {
		s = V
		goto b
	}
	ax = U
	Y = an
	aU = V
	ay = ao
	aV = dq
	aW = aq
	goto f
Z:
	ds = base.B2i32(as == 0)
	if as == 0 {
		W = aL
		at = aM
		aQ = ds
		au = aN
		aR = aO
		av = aP
		goto e
	}
	s = 1
	goto b
aa:
	du = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bv = du - -64
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw == 0 {
		goto aH
	}
	by = bv
	bz = bw
aI:
	aS = by
	aw = bz
	goto ab
aH:
	dv = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bx = dv + 36
	dw = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = bx
	bz = dw
	goto aI
ac:
	bA = 0
	m.StepsLeft = b - 1
	dy = Fn5414(m, f, aw, -1, 14, bA, bA)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		j = W
		k = at
		l = aS
		n = au
		o = aw
		p = av
		q = 11
		goto a
	}
	X = dy
	goto ad
ae:
	bB = W + 12
	aT = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(X+8))) = aT
	*(*int32)(unsafe.Add(a, uint32(bB))) = X
	bC = aT + 4
	*(*int32)(unsafe.Add(a, uint32(bC))) = X
	bD = bC
	bE = aT
	goto af
ag:
	dC = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	dD = *(*int32)(unsafe.Add(a, uint32(Y)))
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ay<<(uint(aX)%32) | aX
	az = dD >> 15
	aY = aX
	aZ = dC
	goto ah
ai:
	bF = 1
	m.StepsLeft = b - 1
	dF = Fn5417(m, f, az, aZ, 55, bF, D)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == bF {
		j = ax
		k = az
		l = aY
		n = ay
		o = aZ
		p = aW
		q = 12
		goto a
	}
	aA = dF
	goto aj
ak:
	bG = ax + 12
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(aA+8))) = bH
	*(*int32)(unsafe.Add(a, uint32(bG))) = aA
	*(*int32)(unsafe.Add(a, uint32(bH+4))) = aA
	goto al
am:
	m.G0 = D + 32
	m.StepsLeft = b
	return s
}
func Fn5683(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, by, bz, bA, bB, bC, c, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, h, i, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, bY, bZ, b0, b1, b2, b3, b4, j, b5, b6, aP, aQ, aR, b7, b8 int32
	var aS, b9, aT, I, ca, aU, aV, g, aW, B, V, J, K, W, X, Y int32
	var Z, aa, ab, ac, aX, f, ad, ae, af, ag, C, cb, cc, cd, ce, cf int32
	var aY, L, cg, ch, D, aZ, ci, a0, a1, a2, ah, a3, a4, ai, a5, a6 int32
	var cj, a7, aj, ck, a8, cl, cm, N, E, F, y, G, cn, a9, co, cp int32
	var O, cq, ba, P, bb, ak, bc, al, cr, bd, be, bf, bg, am, k, l int32
	var n, o, cs, Q, ct, z, R, cu, cv, bh, cw, an, cx, S, cy, cz int32
	var cA, bi, cB, cC, H, cD, T, cE, cF, cG, ao, U, cH, cI, cJ, ap int32
	var cK, bj, bk, bl, bm, bn, cL, aq, cM, bo, ar, as, cN, cO, cP, bp int32
	var bq, at, br, bs, bt, cQ, cR, cS, cT, cU, p, q, r, s, t, u int32
	var v, cV, cW, cX, cY, cZ, c0, d, c1, c2, c3 int32
	var c4, bu, au, bv, c5, c6, c7, c8, av, A, bw, w, bx, x int64
	_ = cF
	e = 0
	by = m.G1
	if by == 2 {
		goto c
	}
	h = l0
	i = l1
	aw = e
	ax = e
	ay = e
	az = e
	aA = e
	aB = e
	aC = e
	aD = e
	aE = e
	aF = e
	aG = e
	aH = e
	aI = e
	aJ = e
	aK = e
	aL = e
	aM = e
	aN = e
	aO = e
	bu = 0
d:
	bY = m.G1
	if bY == 2 {
		goto e
	}
	j = e
f:
	b5 = m.G1
	if b5 == 0 {
		goto g
	}
	aV = ax
	g = aB
	aW = aD
	B = aE
	V = aF
	J = aG
	K = aH
	W = aI
	X = aJ
	Y = aK
	Z = aL
	aa = aM
	ab = aN
	ac = aO
h:
	aX = aw
	f = aV
	ad = ay
	ae = az
	af = aA
	ag = aC
	C = aW
	au = bu
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = m.G1
	if cb == 0 {
		goto j
	}
	L = aX
k:
	cg = m.G1
	if cg == 0 {
		goto l
	}
	N = L
	E = ad
	F = ae
	y = af
	G = ag
	A = au
m:
	cn = m.G1
	a9 = 0
	if base.B2i32(cn == a9)|base.B2i32(j == a9) != 0 {
		goto n
	}
	O = N
o:
	cq = m.G1
	if cq == 0 {
		goto p
	}
	am = O
	k = E
	l = F
	n = y
	o = G
	w = A
q:
	cs = m.G1
	if cs != 0 {
		goto r
	}
	Q = base.B2i32(C <= 0)
s:
	ct = m.G1
	if ct == 0 {
		goto t
	}
	z = am
	R = Q
u:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	an = R
w:
	cx = m.G1
	if cx != 0 {
		goto x
	}
	S = base.B2i32(an == 0)
y:
	cy = m.G1
	if S|cy == 0 {
		goto z
	}
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	H = S
B:
	cD = m.G1
	if cD == 0 {
		goto C
	}
	T = z
D:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	ao = T
	U = H
G:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
I:
	cJ = m.G1
	if cJ == 0 {
		goto J
	}
	bk = ao
	bl = U
K:
	bm = bk
	bn = bl
L:
	cL = m.G1
	if cL == 0 {
		goto M
	}
	ar = bm
	as = bn
N:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(j == 5) != 0 {
		goto O
	}
P:
	cP = m.G1
	if cP == 0 {
		goto Q
	}
	bp = ar
	bq = as
	at = k
	br = l
	bs = n
	bt = o
	bx = w
R:
	cQ = m.G1
	if cQ == 0 {
		goto S
	}
T:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 6) != 0 {
		goto U
	}
V:
	cU = m.G1
	if cU == 0 {
		goto W
	}
	m.StepsLeft = b
	return
c:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 92
	bC = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = bD
	i = bX
	aw = bE
	ax = bF
	ay = bG
	az = bH
	aA = bI
	aB = bJ
	aC = bK
	aD = bL
	aE = bM
	aF = bN
	aG = bO
	aH = bP
	aI = bQ
	aJ = bR
	aK = bS
	aL = bT
	aM = bU
	aN = bV
	aO = bW
	bu = c4
	goto d
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = v
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ac
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 92
	m.StepsLeft = b
	return
e:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	j = b4
	goto f
g:
	b6 = m.G0
	aP = 16
	aQ = b6 - aP
	m.G0 = aQ
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	b7 = *(*int32)(unsafe.Add(a, uint32(i+aP)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aS = 4
	b9 = *(*int32)(unsafe.Add(a, uint32(i+aS)))
	aT = h + aS
	I = *(*int32)(unsafe.Add(a, uint32(aT)))
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	aU = 0
	aV = aU
	g = aQ
	aW = aU
	B = b8
	V = I
	J = aR
	K = b7
	W = aR & -2
	X = b9
	Y = aT
	Z = ca
	aa = I + 86
	ab = I + 88
	ac = h + 12
	goto h
j:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cc&128 == 0 {
		goto X
	}
	ce = *(*int32)(unsafe.Add(a, uint32(V+80)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+24)))
	aY = cf
Y:
	L = base.B2i32(uint32(aY) <= uint32(f))
	goto k
X:
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	aY = cd & 8191
	goto Y
l:
	if L != 0 {
		am = L
		k = ad
		l = ae
		n = af
		o = ag
		w = au
		goto q
	}
	bv = 0
	ch = *(*int32)(unsafe.Add(a, uint32(Y)))
	D = *(*int32)(unsafe.Add(a, uint32(ch+60)))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	switch aZ {
	case 0:
		av = bv
		goto b
	case 1:
		goto Z
	default:
	}
	ci = *(*int32)(unsafe.Add(a, uint32(D+4)))
	a0 = (ci+aZ<<3+15)&-8 + D
	if f <= 53 {
		goto aa
	}
	ah = f - 54
	a3 = int32(uint32(ah)>>9)*80 + a0
	a4 = a3 + 48
	ai = int32(uint32(ah)>>6) & 7
	if ai != 0 {
		goto ab
	}
	a6 = 0
ac:
	c7 = *(*int64)(unsafe.Add(a, uint32(ai<<3+a4+16)))
	cj = *(*int32)(unsafe.Add(a, uint32(a4)))
	a7 = base.I32_wrap_i64(base.I64_popcnt(c7<<(uint(base.I64_extend_i32_u(ah^-1))%64))) + (cj + a6)
ad:
	aj = a7<<3 + D
ae:
	if aj == 0 {
		av = bv
		goto b
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(aj)))
	av = c8
b:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	a8 = Z + f<<2
	cl = *(*int32)(unsafe.Add(a, uint32(a8)))
	cm = *(*int32)(unsafe.Add(a, _consts[64]))
	N = cm
	E = a8
	F = ck
	y = cl
	G = g + 8
	A = av
	goto m
Z:
	aj = D + 8
	goto ae
aa:
	a1 = 9
	a2 = base.I32_div_s(f, a1)
	c5 = *(*int64)(unsafe.Add(a, uint32(a2<<3+a0)))
	a7 = base.I32_wrap_i64(int64(uint64(c5)>>(uint(base.I64_extend_i32_u((f-a2*a1)*7))%64))) & 127
	goto ad
ab:
	c6 = *(*int64)(unsafe.Add(a, uint32(a3+56)))
	a5 = 9
	a6 = base.I32_wrap_i64(int64(uint64(c6)>>(uint(base.I64_extend_i32_u(ai*a5-a5))%64))) & 511
	goto ac
n:
	m.StepsLeft = b - 1
	co = Fn7464(m, N, y, G)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		p = N
		q = f
		r = E
		s = F
		t = y
		u = G
		x = A
		v = 0
		goto a
	}
	O = co
	goto o
p:
	if O == 0 {
		bp = O
		bq = f
		at = E
		br = F
		bs = y
		bt = G
		bx = A
		goto R
	}
	if B == base.I32_wrap_i64(A) {
		goto af
	}
	ba = W
ag:
	if B != 0 {
		goto ah
	}
	P = J
ai:
	bb = 12
	bw = int64(uint64(A) >> 32)
	ak = base.I32_wrap_i64(bw)
	if (F|P)&ak&65535 != 0 {
		goto aj
	}
	bc = 8
ak:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if cr == y {
		goto al
	}
	bd = bc
am:
	be = *(*int32)(unsafe.Add(a, uint32(al+bd)))
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	bf = base.B2i32(ak&P&65535 != 0)
	bg = *(*int32)(unsafe.Add(a, uint32(al+4)))
	aX = bg
	f = f + bg
	ad = bf
	ae = ak
	af = be
	ag = P
	C = C + bf
	au = bw
	goto i
af:
	ba = J
	goto ag
ah:
	P = ba
	goto ai
aj:
	bc = bb
	goto ak
al:
	bd = bb
	goto am
r:
	Q = f
	goto s
t:
	if Q != 0 {
		bm = am
		bn = Q
		goto L
	}
	z = g + 12
	R = K + 36
	goto u
v:
	m.StepsLeft = b - 1
	cv = Fn7464(m, R, h, z)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cw = m.G1
	if cw == bh {
		p = z
		q = R
		r = k
		s = l
		t = n
		u = o
		x = w
		v = bh
		goto a
	}
	an = cv
	goto w
x:
	S = an
	goto y
z:
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = z
	U = cz
	goto G
A:
	bi = 1
	m.StepsLeft = b - 1
	cB = Fn4475(m, bi, 20)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == bi {
		p = z
		q = S
		r = k
		s = l
		t = n
		u = o
		x = w
		v = 2
		goto a
	}
	H = cB
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 1
	T = K + 36
	goto D
E:
	m.StepsLeft = b - 1
	cF = Fn7467(m, T, h, H)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		p = T
		q = H
		r = k
		s = l
		t = n
		u = o
		x = w
		v = 3
		goto a
	}
	goto F
H:
	m.StepsLeft = b - 1
	Fn9109(m, U, X, B)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		p = ao
		q = U
		r = k
		s = l
		t = n
		u = o
		x = w
		v = 4
		goto a
	}
	goto I
J:
	ap = h + 8
	cK = *(*int32)(unsafe.Add(a, uint32(ap)))
	bj = cK + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bj
	bk = bj
	bl = ap
	goto K
M:
	aq = i + 12
	cM = *(*int32)(unsafe.Add(a, uint32(aq)))
	bo = C + cM
	*(*int32)(unsafe.Add(a, uint32(aq))) = bo
	ar = bo
	as = aq
	goto N
O:
	m.StepsLeft = b - 1
	Fn5684(m, h, 3166, i)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		p = ar
		q = as
		r = k
		s = l
		t = n
		u = o
		x = w
		v = 5
		goto a
	}
	goto P
Q:
	m.G0 = g + 16
	m.StepsLeft = b
	return
S:
	cR = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cR
	goto T
U:
	m.StepsLeft = b - 1
	Fn4013(m, 16835207, g)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		p = bp
		q = bq
		r = at
		s = br
		t = bs
		u = bt
		x = bx
		v = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5917(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, b7, b8, b9, ca, cb, G, cc, cd, ce, cf, h, c, aW, aX, cg int32
	var ch, ci, cj, ck, cl, cm, l, cn, co, aY, R, d, cp, ao, S, z int32
	var H, ap, aZ, T, cq, a0, cr, s, cs, U, ct, a1, aq, cu, cv, cw int32
	var cx, cy, ar, cz, cA, cB, I, a2, a3, cC, cD, cE, cF, cG, cH, cI int32
	var a4, cJ, a5, cK, V, W, cL, a6, as, cM, cN, t, cO, at, a7, cP int32
	var a8, a9, cQ, cR, cS, cT, cU, cV, au, cW, cX, cY, ba, cZ, J, c0 int32
	var c1, bb, c2, av, c3, X, Y, c4, bc, bd, aw, be, bf, bg, bh, ax int32
	var Z, bi, bj, bk, ay, aa, bl, bm, az, bn, bo, ab, bp, c5, A, i int32
	var c6, aA, c7, c8, c9, da, db, B, dc, dd, de, df, dg, dh, aB, ac int32
	var ad, ae, bq, br, di, dj, dk, dl, dm, dn, do, aC, dp, dq, aD, bs int32
	var dr, ds, dt, af, ag, aE, du, bt, bu, dv, dw, n, dx, dy, bv, ah int32
	var ai, aF, dz, bw, bx, by, dA, bz, bA, bB, bC, dB, bD, dC, dD, bE int32
	var bF, bG, bH, dE, dF, dG, dH, dI, dJ, C, dK, dL, dM, bI, dN, e int32
	var dO, dP, aG, aj, dQ, dR, dS, K, L, D, dT, ak, N, dU, dV, dW int32
	var dX, dY, al, dZ, bJ, d0, d1, bK, o, p, j, d2, aH, aI, aJ, d3 int32
	var bL, d4, d5, d6, d7, d8, d9, ea, bM, eb, ec, ed, ee, ef, eg, eh int32
	var bN, ei, ej, aK, ek, bO, bP, el, em, en, eo, ep, eq, er, bQ, es int32
	var et, eu, ev, ew, ex, ey, u, v, w, x, ez, eA, eB, eC, eD, eE int32
	var O, eF, eG, eH int32
	var eI, g, f, q, bR, bS, P, bT, aL, bU, bV, k, E, r, aM, y float64
	var Q, aN, F, bW, bX, bY, bZ, aO, b0, b1, b2, aP, aQ, aR, b3, b4 int64
	var aS, aT, am, aU, b5, aV, b6 int64
	an = 0
	b7 = m.G1
	if b7 == 2 {
		goto n
	}
	h = l0
	c = l1
	aW = an
	aX = an
	g = float64(0)
o:
	cg = m.G1
	if cg == 2 {
		goto p
	}
	l = an
q:
	cn = m.G1
	if cn == 0 {
		goto r
	}
	R = aW
	d = aX
s:
	cp = m.G1
	if cp == 0 {
		goto t
	}
	T = R
u:
	cq = m.G1
	if cq == 0 {
		goto v
	}
	s = T
w:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	U = h
y:
	ct = m.G1
	a1 = 0
	if base.B2i32(ct == a1)|base.B2i32(l == a1) != 0 {
		goto z
	}
	J = U
A:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
	av = s
C:
	c3 = m.G1
	if c3 == 0 {
		o = J
		p = c
		j = av
		r = g
		goto a
	}
	X = J
	Y = av
D:
	c4 = m.G1
	if c4 == 0 {
		goto E
	}
	A = X
	i = c
	k = g
F:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(l == 2) != 0 {
		goto G
	}
	e = Y
H:
	dO = m.G1
	if dO == 0 {
		goto I
	}
	aj = A
J:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(l == 3) != 0 {
		goto K
	}
L:
	dS = m.G1
	if dS == 0 {
		o = aj
		p = i
		j = e
		r = k
		goto a
	}
	K = aj
	L = i
	D = e
	E = k
d:
	dT = m.G1
	if dT == 0 {
		goto M
	}
	ak = K
	N = L
N:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(l == 4) != 0 {
		goto O
	}
P:
	dW = m.G1
	if dW == 0 {
		goto Q
	}
	al = ak
R:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(l == 5) != 0 {
		goto S
	}
	bK = D
T:
	o = al
	p = N
	j = bK
	r = E
a:
	d2 = m.G1
	if d2 == 0 {
		goto U
	}
	aH = o
	aI = p
	aJ = j
	aM = r
f:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(l == 6) != 0 {
		goto V
	}
W:
	ey = m.G1
	if ey == 0 {
		goto X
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
	G = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(G)))
	cd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eI = *(*float64)(unsafe.Add(a, uint32(G)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	h = cc
	c = cf
	aW = cd
	aX = ce
	g = eI
	goto o
b:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = x
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = d
	*(*float64)(unsafe.Add(a, uint32(O)+16)) = y
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 24
	m.StepsLeft = b
	return 0
p:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	l = cm
	goto q
r:
	co = m.G0
	aY = co - 16
	m.G0 = aY
	R = base.B2i32(c&1 == 0)
	d = aY
	goto s
t:
	if R != 0 {
		T = base.B2i32(c == 0)
		goto u
	}
	if c == 1 {
		aH = h
		aI = c
		aJ = R
		aM = g
		goto f
	}
	ao = 1
	S = h >> (uint(ao) % 32)
	z = c >> (uint(ao) % 32)
	if base.B2i32(S == -1073741824)&base.B2i32(z == -1) != 0 {
		o = S
		p = z
		j = ao
		r = g
		goto a
	}
	H = base.I32_rem_s(S, z)
	if 0 < z {
		goto Y
	}
	if H <= 0 {
		ap = H
		goto g
	}
Z:
	ap = z + H
g:
	aZ = 1
	o = S
	p = z
	j = ap<<(uint(aZ)%32) | aZ
	r = g
	goto a
Y:
	if H < 0 {
		goto Z
	}
	ap = H
	goto g
v:
	if T != 0 {
		K = h
		L = c
		D = T
		E = g
		goto d
	}
	a0 = c & 2
	if a0 != 0 {
		K = h
		L = c
		D = a0
		E = g
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	s = cr&31 - 4
	goto w
x:
	switch s {
	case 0:
		X = h
		Y = s
		goto D
	default:
		K = h
		L = c
		D = s
		E = g
		goto d
	case 6:
	}
	U = h >> 1
	goto y
z:
	aq = 0
	cu = m.G1
	if cu == 2 {
		goto aa
	}
	I = U
	a2 = aq
	a3 = aq
ab:
	cC = m.G1
	if cC == 2 {
		goto ac
	}
	a4 = aq
ad:
	cJ = m.G1
	if cJ == 0 {
		goto ae
	}
	V = a2
	W = a3
af:
	cL = m.G1
	a6 = 0
	if base.B2i32(cL == a6)|base.B2i32(a4 == a6) != 0 {
		goto ag
	}
	t = V
ah:
	cO = m.G1
	if cO == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cZ = m.G1
	if cZ == 1 {
		u = U
		v = c
		w = s
		y = g
		x = 0
		goto b
	}
	J = ba
	goto A
aa:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 12
	cy = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(ar)))
	cA = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	I = cz
	a2 = cA
	a3 = cB
	goto ab
aj:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(au))) = I
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = W
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 12
	ba = 0
	goto h
ac:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	a4 = cI
	goto ad
ae:
	a5 = I >> 31
	cK = *(*int32)(unsafe.Add(a, _consts[65]))
	V = cK
	W = a5 ^ I - a5
	goto af
ag:
	as = 1
	m.StepsLeft = b - 1
	cM = Fn3252(m, V, as, as)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == as {
		goto aj
	}
	t = cM
	goto ah
ai:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if at&16384 != 0 {
		goto ak
	}
	cP = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = W
	a8 = at
	a9 = 1
al:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = a9
	if I < 0 {
		goto am
	}
an:
	ba = t
	goto h
ak:
	a7 = at&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	a8 = a7
	a9 = W
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(t))) = a8 & -8193
	goto an
B:
	m.StepsLeft = b - 1
	c1 = Fn3322(m, J, c)
	a = m.M
	b = m.StepsLeft
	bb = 1
	c2 = m.G1
	if c2 == bb {
		u = J
		v = c
		w = s
		y = g
		x = bb
		goto b
	}
	av = c1
	goto C
E:
	f = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_eq(f, f) != 0 {
		goto ao
	}
	bV = f
ap:
	bp = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bp
	c5 = *(*int32)(unsafe.Add(a, _consts[66]))
	A = bp
	i = c5
	k = bV
	goto F
ao:
	if base.F64_eq(f, float64(0)) != 0 {
		aH = X
		aI = c
		aJ = Y
		aM = f
		goto f
	}
	bc = X >> 1
	q = base.F64_convert_i32_s(bc)
	Q = base.I64_reinterpret_f64(f)
	aN = Q << 1
	if aN == 0 {
		goto i
	}
	if base.F64_ne(f, f) != 0 {
		goto i
	}
	F = base.I64_reinterpret_f64(q)
	bd = 2047
	aw = base.I32_wrap_i64(int64(uint64(F)>>52)) & bd
	if aw != bd {
		goto aq
	}
i:
	bR = base.F64_mul(q, f)
	P = base.F64_div(bR, bR)
c:
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ar
	}
	bT = q
as:
	if bc != 0 {
		goto at
	}
	aL = q
au:
	if base.F64_lt(base.F64_mul(f, aL), float64(0)) != 0 {
		goto av
	}
	bU = math.Float64frombits(uint64(0x8000000000000000))
aw:
	bV = base.F64_add(aL, bU)
	goto ap
aq:
	bW = F << 1
	if uint64(bW) <= uint64(aN) {
		goto ax
	}
	be = base.I32_wrap_i64(int64(uint64(Q)>>52)) & 2047
	if aw == 0 {
		goto ay
	}
	Z = aw
	aO = F&4503599627370495 | 4503599627370496
az:
	if be == 0 {
		goto aA
	}
	aa = be
	aP = Q&4503599627370495 | 4503599627370496
aB:
	if aa < Z {
		goto aC
	}
	aS = aO
	az = Z
aD:
	aT = aS - aP
	if aT < 0 {
		am = aS
		goto j
	}
	if aT != 0 {
		am = aT
		goto j
	}
	P = base.F64_mul(q, float64(0))
	goto c
ax:
	if aN == bW {
		goto aE
	}
	bS = q
aF:
	P = bS
	goto c
aE:
	bS = base.F64_mul(q, float64(0))
	goto aF
ay:
	bf = 0
	bX = F << 12
	if 0 <= bX {
		goto aG
	}
	ax = bf
aH:
	Z = ax
	aO = F << (uint(base.I64_extend_i32_u(1-ax)) % 64)
	goto az
aG:
	bY = bX
	bg = bf
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = bg - 1
	bZ = bY << 1
	if 0 <= bZ {
		bY = bZ
		bg = bh
		goto aI
	}
	ax = bh
	goto aH
aA:
	bi = 0
	b0 = Q << 12
	if 0 <= b0 {
		goto aJ
	}
	ay = bi
aK:
	aa = ay
	aP = Q << (uint(base.I64_extend_i32_u(1-ay)) % 64)
	goto aB
aJ:
	b1 = b0
	bj = bi
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = bj - 1
	b2 = b1 << 1
	if 0 <= b2 {
		b1 = b2
		bj = bk
		goto aL
	}
	ay = bk
	goto aK
aC:
	aQ = aO
	bl = Z
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = aQ - aP
	if aR < 0 {
		b3 = aQ
		goto k
	}
	if aR != 0 {
		b3 = aR
		goto k
	}
	P = base.F64_mul(q, float64(0))
	goto c
aN:
	aS = b4
	az = aa
	goto aD
k:
	b4 = b3 << 1
	bm = bl - 1
	if aa < bm {
		aQ = b4
		bl = bm
		goto aM
	}
	goto aN
j:
	if uint64(am) <= 4503599627370495 {
		goto aO
	}
	aV = am
	ab = az
aP:
	if 0 < ab {
		goto aQ
	}
	b6 = int64(uint64(aV) >> (uint(base.I64_extend_i32_u(1-ab)) % 64))
aR:
	P = base.F64_reinterpret_i64(b6 | F&int64(-9223372036854775807-1))
	goto c
aO:
	aU = am
	bn = az
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = bn - 1
	b5 = aU << 1
	if uint64(aU) < 2251799813685248 {
		aU = b5
		bn = bo
		goto aS
	}
	aV = b5
	ab = bo
	goto aP
aQ:
	b6 = aV - 4503599627370496 | base.I64_extend_i32_u(ab)<<52
	goto aR
ar:
	bT = P
	goto as
at:
	aL = bT
	goto au
av:
	bU = f
	goto aw
G:
	aA = 0
	c7 = m.G1
	if c7 == 2 {
		goto aT
	}
	aB = A
	ac = i
	ad = 4
	ae = 20
	bq = aA
	br = aA
aU:
	di = m.G1
	if di == 2 {
		goto aV
	}
	aC = aA
aW:
	dp = m.G1
	if dp == 0 {
		goto aX
	}
	af = aB
	ag = bq
	aE = br
aY:
	du = m.G1
	bt = 0
	if base.B2i32(du == bt)|base.B2i32(aC == bt) != 0 {
		goto aZ
	}
	n = af
a0:
	dx = m.G1
	dy = m.G1
	if dy != 0 {
		goto a1
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if n&3 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if ah&31 != 26 {
		goto e
	}
	if ah&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah & -131078
	bx = ah
	by = bv
a2:
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	bz = bx
	bA = by
	bB = base.B2i32(dA&64 == 0)
a3:
	if bB != 0 {
		goto a4
	}
	bC = 1
a5:
	if bC != 0 {
		goto a6
	}
a7:
	dD = m.G1
	if dD == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dN = m.G1
	if dN == 1 {
		u = A
		v = i
		w = Y
		y = k
		x = 2
		goto b
	}
	e = bI
	goto H
aT:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 24
	db = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(B)))
	dd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	de = *(*int32)(unsafe.Add(a, uint32(B)+12))
	df = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(B)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aB = dc
	ac = dh
	ad = dd
	ae = de
	bq = df
	br = dg
	goto aU
m:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bH
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aE
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 24
	bI = 0
	goto l
aV:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aC = do
	goto aW
aX:
	dq = m.G0
	aD = dq - 16
	m.G0 = aD
	bs = 12
	dr = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+bs)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+328)))
	af = dt
	ag = aD
	aE = aD + bs
	goto aY
aZ:
	bu = 1
	m.StepsLeft = b - 1
	dv = Fn4460(m, af, ac, ad, bu, ae, aE)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == bu {
		bE = af
		bF = ad
		bG = ae
		bH = 0
		goto m
	}
	n = dv
	goto a0
a1:
	bz = ad
	bA = ae
	bB = ac
	goto a3
e:
	ai = int32(uint32(bv-12) >> 2)
	aF = 127
	dz = base.B2i32(uint32(ai) < uint32(aF))
	if uint32(ai) < uint32(aF) {
		goto a9
	}
	bw = aF
ba:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = bw<<19 | 1610612736
	bx = dz
	by = ai
	goto a2
a9:
	bw = ai
	goto ba
a4:
	bC = dx
	goto a5
a6:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(aC == 1) != 0 {
		goto bb
	}
bc:
	goto a7
bb:
	m.StepsLeft = b - 1
	Fn4461(m, n)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dC = m.G1
	if dC == bD {
		bE = n
		bF = bz
		bG = bA
		bH = bD
		goto m
	}
	goto bc
a8:
	m.G0 = ag + 16
	bI = n
	goto l
I:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = k
	if e == 0 {
		o = A
		p = i
		j = e
		r = k
		goto a
	}
	if e&3 != 0 {
		o = A
		p = i
		j = e
		r = k
		goto a
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aG = dP & 8
	if aG != 0 {
		o = aG
		p = i
		j = e
		r = k
		goto a
	}
	aj = aG
	goto J
K:
	m.StepsLeft = b - 1
	Fn8431(m, e)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		u = aj
		v = i
		w = e
		y = k
		x = 3
		goto b
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	ak = d + 12
	N = d + 8
	goto N
O:
	m.StepsLeft = b - 1
	Fn5883(m, ak, N)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		u = ak
		v = N
		w = D
		y = E
		x = 4
		goto b
	}
	goto P
Q:
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = dY
	goto R
S:
	bJ = 1
	m.StepsLeft = b - 1
	d0 = Fn8625(m, al, 37, bJ, d)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == bJ {
		u = al
		v = N
		w = D
		y = E
		x = 5
		goto b
	}
	bK = d0
	goto T
U:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
V:
	bL = 0
	d4 = m.G1
	if d4 == 2 {
		goto bd
	}
	bM = bL
be:
	eb = m.G1
	if eb == 2 {
		goto bf
	}
	bN = bL
bg:
	ei = m.G1
	if ei == 0 {
		goto bh
	}
	aK = bM
bi:
	ek = m.G1
	bO = 0
	if base.B2i32(ek == bO)|base.B2i32(bN == bO) != 0 {
		goto bj
	}
bk:
	em = m.G1
	if em == 0 {
		goto bl
	}
bm:
	ex = m.G1
	if ex == 1 {
		u = aH
		v = aI
		w = aJ
		y = aM
		x = 6
		goto b
	}
	goto W
bd:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bM = ea
	goto be
bn:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bP
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bQ = 4
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + bQ
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = aK
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + bQ
	goto bm
bf:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bN = eh
	goto bg
bh:
	ej = *(*int32)(unsafe.Add(a, _consts[68]))
	aK = ej
	goto bi
bj:
	bP = 0
	m.StepsLeft = b - 1
	Fn3993(m, aK, 16951680, bP)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto bn
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cy, cz, cA, cB, cC, w, cD, cE, cF, cG, cH, cI, cJ, cK, ab int32
	var ac, P, bA, bB, d, h, e, cL, cM, cN, cO, cP, cQ, cR, g, cS int32
	var cT, bC, ad, f, cU, Q, bD, cV, ae, af, aK, aL, cW, bE, cX, cY int32
	var x, y, s, ag, cZ, bF, bG, aM, c0, aN, c1, c2, c3, c4, c5, aO int32
	var c6, c7, c8, ah, F, bH, c9, da, db, dc, dd, de, df, bI, dg, dh int32
	var bJ, G, di, bK, dj, dk, z, dl, bL, bM, dm, dn, aP, bN, ai, aQ int32
	var R, aR, bO, bP, do, aS, dp, bQ, aT, dq, dr, ds, dt, du, dv, aU int32
	var dw, dx, dy, bR, bS, dz, aj, dA, bT, aV, dB, bU, dC, dD, dE, dF int32
	var dG, bV, dH, dI, S, aW, dJ, dK, dL, dM, dN, dO, dP, aX, dQ, bW int32
	var dR, dS, T, dT, dU, bX, dV, aY, dW, bY, dX, dY, bZ, b0, b1, dZ int32
	var d0, d1, d2, d3, d4, b2, d5, d6, d7, b3, d8, b4, U, A, c, t int32
	var d9, ak, ea, aZ, b5, b6, eb, ec, a0, al, ed, am, ee, ef, eg, b7 int32
	var eh, ei, V, ej, a1, ek, el, em, en, eo, an, ep, eq, er, es, ao int32
	var a2, b8, b9, et, eu, ev, ew, ex, ey, ez, ca, eA, eB, eC, a3, a4 int32
	var eD, cb, eE, eF, cc, eG, eH, eI, eJ, eK, eL, eM, ap, eN, eO, eP int32
	var cd, eQ, a5, eR, aq, a6, eS, ce, eT, eU, cf, W, eV, eW, ar, eX int32
	var eY, eZ, as, e0, e1, cg, B, at, e2, e3, e4, r, e5, X, e6, e7 int32
	var e8, au, av, e9, fa, fb, u, ch, fc, ci, a7, fd, a8, fe, ff, fg int32
	var fh, fi, aw, fj, fk, fl, fm, ax, a9, ba, cj, fn, fo, fp, fq, fr int32
	var fs, ft, ck, fu, fv, bb, fw, cl, fx, fy, cm, fz, fA, fB, fC, fD int32
	var fE, fF, ay, fG, fH, fI, cn, fJ, v, fK, bc, fL, fM, fN, co, Y int32
	var az, D, fO, fP, fQ, cp, fR, fS, fT, bd, fU, aA, H, fV, fW, fX int32
	var Z, fY, fZ, f0, aB, aC, f1, f2, f3, cq, be, bf, bg, bh, bi, f4 int32
	var aD, f5, bj, f6, f7, f8, f9, ga, aE, gb, gc, gd, ge, aF, bk, cr int32
	var cs, gf, gg, gh, gi, gj, gk, gl, ct, gm, gn, gp, bl, bm, gq, cu int32
	var gr, gs, cv, gt, gu, gv, gw, gx, gy, gz, aG, gA, gB, gC, cw, gD int32
	var cx, bn, aH, bo, bp, bq, br, gE, aa, I, J, K, L, N, O, gF int32
	var gG, aI, gH, gI, gJ, bs, bt, aJ, bu, bv, bw, bx, gK, gL, by, bz int32
	var gM, gN, gO, i, j, k, l, n, o, p, q, gP, gQ, gR, gS, gT int32
	var gU, C, gV, gW, gX int32
	E = 0
	cy = m.G1
	if cy == 2 {
		goto n
	}
	ab = l0
	ac = l1
	P = l2
	bA = E
	bB = E
	d = E
	h = E
	e = E
o:
	cL = m.G1
	if cL == 2 {
		goto p
	}
	g = E
q:
	cS = m.G1
	if cS == 0 {
		goto r
	}
	ad = bA
	f = bB
s:
	cU = m.G1
	if cU == 0 {
		goto t
	}
	ae = ab
	af = ac
	aK = P
	aL = ad
u:
	cW = m.G1
	bE = 0
	if base.B2i32(cW == bE)|base.B2i32(g == bE) != 0 {
		goto v
	}
w:
	cY = m.G1
	if cY == 0 {
		goto x
	}
	x = ae
	y = af
	s = aK
	ag = aL
y:
	cZ = m.G1
	if cZ == 0 {
		goto z
	}
	aM = ag
A:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	aj = aM
C:
	dA = m.G1
	if dA == 0 {
		goto D
	}
	aV = aj
E:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	b4 = s
G:
	U = x
	A = y
	c = b4
	t = aV
H:
	d9 = m.G1
	if d9 == 0 {
		goto I
	}
	ak = U
J:
	ea = m.G1
	if ea == 0 {
		goto K
	}
	am = ak
L:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
N:
	eg = m.G1
	if eg == 0 {
		goto O
	}
	b7 = am
P:
	eh = m.G1
	if eh == 0 {
		goto Q
	}
	V = b7
R:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	a5 = A
T:
	eR = m.G1
	if eR == 0 {
		bn = V
		aH = a5
		bo = t
		bp = d
		bq = h
		br = e
		goto c
	}
	aq = V
	a6 = a5
U:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
W:
	eU = m.G1
	if eU == 0 {
		goto X
	}
	cf = aq
	W = a6
Y:
	eV = m.G1
	if eV == 0 {
		goto Z
	}
	ar = cf
aa:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 6) != 0 {
		goto ab
	}
	as = ar
ac:
	e0 = m.G1
	if e0 == 0 {
		goto ad
	}
	cg = as
ae:
	B = cg
	at = W
d:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(g == 7) != 0 {
		goto af
	}
	r = h
ag:
	e5 = m.G1
	if e5 != 0 {
		goto ah
	}
	X = r + 401
ai:
	e6 = m.G1
	if e6 == 0 {
		goto aj
	}
	au = B
	av = X
ak:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(g == 8) != 0 {
		goto al
	}
am:
	fb = m.G1
	if fb == 0 {
		goto an
	}
	u = au
	ch = av
ao:
	fc = m.G1
	if fc == 0 {
		goto ap
	}
	a7 = ch
aq:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(g == 9) != 0 {
		goto ar
	}
	v = a7
as:
	fK = m.G1
	if fK == 0 {
		goto at
	}
	Y = t
	az = d
	D = e
au:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 10) != 0 {
		goto av
	}
	cp = az
aw:
	fR = m.G1
	if fR == 0 {
		goto ax
	}
	aA = Y
	H = cp
ay:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(g == 11) != 0 {
		goto az
	}
	Z = aA
aA:
	fY = m.G1
	if fY == 0 {
		goto aB
	}
	aB = u
	aC = v
aC:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(g == 12) != 0 {
		goto aD
	}
aE:
	f3 = m.G1
	if f3 == 0 {
		goto aF
	}
	cq = aB
	be = aC
	bf = Z
	bg = H
	bh = r
	bi = D
aG:
	f4 = m.G1
	if f4 != 0 {
		goto aH
	}
	aD = f + 79
aI:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(g == 13) != 0 {
		goto aJ
	}
	cx = be
aK:
	bn = aD
	aH = cx
	bo = bf
	bp = bg
	bq = bh
	br = bi
c:
	gE = m.G1
	if gE == 0 {
		goto aL
	}
	aa = bn
	I = aH
	J = c
	K = bo
	L = bp
	N = bq
	O = br
b:
	gF = m.G1
	if gF == 0 {
		goto aM
	}
	aI = aa
aN:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(g == 14) != 0 {
		goto aO
	}
aP:
	gJ = m.G1
	if gJ == 0 {
		goto aQ
	}
	bs = aI
	bt = I
	aJ = J
	bu = K
	bv = L
	bw = N
	bx = O
e:
	gK = m.G1
	if gK == 0 {
		goto aR
	}
	by = bs
	bz = bt
aS:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(g == 15) != 0 {
		goto aT
	}
aU:
	gO = m.G1
	if gO == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 32
	cC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	cE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ab = cD
	ac = cK
	P = cE
	bA = cG
	bB = cF
	d = cH
	h = cI
	e = cJ
	goto o
a:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = q
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = p
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 32
	m.StepsLeft = b
	return 0
p:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	g = cR
	goto q
r:
	cT = m.G0
	bC = cT - 80
	m.G0 = bC
	ad = base.B2i32(P&1 == 0)
	f = bC
	goto s
t:
	if ad != 0 {
		x = ab
		y = ac
		s = P
		ag = ad
		goto y
	}
	Q = P >> 1
	bD = base.B2i32(0 <= Q)
	if 0 <= Q {
		U = ab
		A = ac
		c = Q
		t = bD
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = Q
	cV = *(*int32)(unsafe.Add(a, _consts[69]))
	ae = cV
	af = f - -64
	aK = Q
	aL = bD
	goto u
v:
	m.StepsLeft = b - 1
	Fn3993(m, ae, 16883918, af)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		i = ae
		j = af
		k = aK
		l = aL
		n = d
		o = h
		p = e
		q = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if s == 0 {
		aa = x
		I = y
		J = s
		K = ag
		L = d
		N = h
		O = e
		goto b
	}
	if s&2 != 0 {
		aa = x
		I = y
		J = s
		K = ag
		L = d
		N = h
		O = e
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	bG = base.B2i32(bF&8223 != 8202)
	if bF&8223 != 8202 {
		aa = x
		I = y
		J = s
		K = bG
		L = d
		N = h
		O = e
		goto b
	}
	aM = bG
	goto A
B:
	aN = 0
	c1 = m.G1
	if c1 == 2 {
		goto aW
	}
	ah = s
	F = aN
	bH = aN
aX:
	c9 = m.G1
	if c9 == 2 {
		goto aY
	}
	bI = aN
aZ:
	dg = m.G1
	if dg == 0 {
		goto a0
	}
	G = bH
a1:
	di = m.G1
	bK = 0
	if base.B2i32(di == bK)|base.B2i32(bI == bK) != 0 {
		goto a2
	}
	z = ah
a3:
	dl = m.G1
	if dl == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bS = 1
	dz = m.G1
	if dz == bS {
		i = x
		j = y
		k = s
		l = aM
		n = d
		o = h
		p = e
		q = bS
		goto a
	}
	aj = bR
	goto C
aW:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ah = c6
	F = c8
	bH = c7
	goto aX
a5:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ah
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = G
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	bR = 0
	goto f
aY:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bI = df
	goto aZ
a0:
	dh = m.G0
	bJ = dh - 16
	m.G0 = bJ
	G = bJ
	goto a1
a2:
	m.StepsLeft = b - 1
	dj = Fn6098(m, ah)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto a5
	}
	z = dj
	goto a3
a4:
	if z&1 != 0 {
		goto a6
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if bM&16384 == 0 {
		goto a7
	}
	aP = z + 12
	bN = int32(uint32(bM)>>15) & 511
a8:
	ai = aP
	aQ = bN<<2 + aP
a9:
	R = aQ
	aR = ai - aQ
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) <= uint32(ai) {
		goto bb
	}
	bO = 4
	bP = R - bO
	do = *(*int32)(unsafe.Add(a, uint32(bP)))
	if do == 0 {
		R = bP
		aR = aR + bO
		goto ba
	}
bb:
	if R == ai {
		goto bc
	}
	dp = *(*int32)(unsafe.Add(a, uint32(R-4)))
	bQ = base.I32_clz(dp)
	if F != 0 {
		goto bd
	}
be:
	aT = 0 - (aR + int32(uint32(bQ)>>3))
g:
	m.G0 = G + 16
	bR = aT
	goto f
a6:
	bL = z >> 31
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = z>>1 ^ bL - bL
	ai = G + 12
	aQ = G + 16
	goto a9
a7:
	dm = *(*int32)(unsafe.Add(a, uint32(z+16)))
	dn = *(*int32)(unsafe.Add(a, uint32(z+12)))
	aP = dm
	bN = dn
	goto a8
bc:
	aS = 0
	if F == aS {
		aT = aS
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	aT = aS
	goto g
bd:
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ & 7
	goto be
D:
	bT = base.B2i32(4 < uint32(aj))
	if 4 < uint32(aj) {
		aa = x
		I = y
		J = s
		K = bT
		L = d
		N = h
		O = e
		goto b
	}
	aV = bT
	goto E
F:
	bU = 0
	dC = m.G1
	if dC == 2 {
		goto bf
	}
	S = s
	aW = bU
bg:
	dJ = m.G1
	if dJ == 2 {
		goto bh
	}
	aX = bU
bi:
	dQ = m.G1
	bW = 0
	if base.B2i32(dQ == bW)|base.B2i32(aX == bW) != 0 {
		goto bj
	}
	T = aW
bk:
	dT = m.G1
	if dT == 0 {
		goto bl
	}
	aY = S
bm:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aX == 1) != 0 {
		goto bn
	}
bo:
	dY = m.G1
	if dY == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d8 = m.G1
	if d8 == 1 {
		i = x
		j = y
		k = s
		l = aV
		n = d
		o = h
		p = e
		q = 2
		goto a
	}
	b4 = b3
	goto G
bf:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 8
	dG = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(bV)))
	dI = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	S = dH
	aW = dI
	goto bg
i:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = b1
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 8
	b3 = 0
	goto h
bh:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aX = dP
	goto bi
bj:
	m.StepsLeft = b - 1
	dR = Fn3294(m, S, 16859018)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bZ = S
		b0 = aW
		b1 = 0
		goto i
	}
	T = dR
	goto bk
bl:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if dU&32 != 0 {
		goto bq
	}
	if 2147483648 < uint32(T) {
		goto br
	}
	bX = 0 - T
bs:
	b3 = bX
	goto h
br:
	dV = *(*int32)(unsafe.Add(a, _consts[69]))
	aY = dV
	goto bm
bq:
	bX = T
	goto bs
bn:
	m.StepsLeft = b - 1
	Fn3993(m, aY, 16858995, 0)
	a = m.M
	b = m.StepsLeft
	bY = 1
	dX = m.G1
	if dX == bY {
		bZ = aY
		b0 = T
		b1 = bY
		goto i
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	switch U {
	case 0:
	case 1:
		cf = U
		W = A
		goto Y
	default:
		aq = U
		a6 = A
		goto U
	}
	ak = base.B2i32(uint32(c) < 256)
	goto J
K:
	if ak != 0 {
		b7 = ak
		goto P
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[70]))
	if aZ != 0 {
		al = aZ
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[71]))
	if b5 < 0 {
		al = aZ
		goto j
	}
	b6 = b5 & 16777215
	eb = *(*int32)(unsafe.Add(a, _consts[9]))
	if b6 < eb {
		goto bt
	}
	a0 = 0
bu:
	*(*int32)(unsafe.Add(a, _consts[70])) = a0
	al = a0
j:
	if al != 0 {
		B = al
		at = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	ed = *(*int32)(unsafe.Add(a, _consts[69]))
	am = ed
	goto L
bt:
	ec = *(*int32)(unsafe.Add(a, uint32(b6<<4)+uint32(_consts[10])))
	a0 = ec
	goto bu
M:
	m.StepsLeft = b - 1
	Fn3993(m, am, 16883872, f)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		i = am
		j = A
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*uint8)(unsafe.Add(a, uint32(f)+79)) = uint8(c)
	ei = base.B2i32(127 < uint32(c))
	if 127 < uint32(c) {
		cq = ei
		be = A
		bf = t
		bg = d
		bh = h
		bi = e
		goto aG
	}
	V = f + 79
	goto R
S:
	a1 = 0
	ek = m.G1
	if ek == 2 {
		goto bv
	}
	ao = V
	a2 = 1
	b8 = a1
	b9 = a1
bw:
	et = m.G1
	if et == 2 {
		goto bx
	}
	ca = a1
by:
	eA = m.G1
	if eA == 0 {
		goto bz
	}
	a3 = b8
	a4 = b9
bA:
	eD = m.G1
	cb = 0
	if base.B2i32(eD == cb)|base.B2i32(ca == cb) != 0 {
		goto bB
	}
	cc = ao
bC:
	eG = m.G1
	if eG == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eQ = m.G1
	if eQ == 1 {
		i = V
		j = A
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 4
		goto a
	}
	a5 = cd
	goto T
bv:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 16
	eo = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(an)))
	eq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	er = *(*int32)(unsafe.Add(a, uint32(an)+8))
	es = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = ep
	a2 = eq
	b8 = es
	b9 = er
	goto bw
bE:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a3
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	cd = 0
	goto k
bx:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	ca = ez
	goto by
bz:
	eB = *(*int32)(unsafe.Add(a, _consts[72]))
	eC = *(*int32)(unsafe.Add(a, _consts[7]))
	a3 = eC
	a4 = eB
	goto bA
bB:
	m.StepsLeft = b - 1
	eE = Fn7527(m, a3, ao, a2, a4)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto bE
	}
	cc = eE
	goto bC
bD:
	cd = cc
	goto k
V:
	ce = 1
	m.StepsLeft = b - 1
	Fn8601(m, aq, 0, ce)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == ce {
		i = aq
		j = a6
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	eW = *(*int32)(unsafe.Add(a, uint32(W)))
	ar = eW
	goto aa
ab:
	m.StepsLeft = b - 1
	eY = Fn3572(m, ar)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		i = ar
		j = W
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 6
		goto a
	}
	as = eY
	goto ac
ad:
	if as != 0 {
		B = as
		at = W
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[73]))
	cg = e1
	goto ae
af:
	m.StepsLeft = b - 1
	e3 = Fn3612(m, c, B)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		i = B
		j = at
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 7
		goto a
	}
	r = e3
	goto ag
ah:
	X = at
	goto ai
aj:
	switch X {
	case 0:
		bs = B
		bt = X
		aJ = c
		bu = t
		bv = d
		bw = r
		bx = e
		goto e
	case 1:
	default:
		u = B
		ch = X
		goto ao
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = e7
	e8 = *(*int32)(unsafe.Add(a, _consts[69]))
	au = e8
	av = f + 32
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3993(m, au, 16813909, av)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		i = au
		j = av
		k = c
		l = t
		n = d
		o = r
		p = e
		q = 8
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	ci = base.B2i32(r == 0)
	if r == 0 {
		bs = u
		bt = ci
		aJ = c
		bu = t
		bv = d
		bw = r
		bx = e
		goto e
	}
	a7 = ci
	goto aq
ar:
	a8 = 0
	fe = m.G1
	if fe == 2 {
		goto bF
	}
	ax = a8
	a9 = r
	ba = u
	cj = a8
bG:
	fn = m.G1
	if fn == 2 {
		goto bH
	}
	ck = a8
bI:
	fu = m.G1
	if fu == 0 {
		goto bJ
	}
	bb = cj
bK:
	fw = m.G1
	cl = 0
	if base.B2i32(fw == cl)|base.B2i32(ck == cl) != 0 {
		goto bL
	}
	cm = ax
bM:
	fz = m.G1
	if fz == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fJ = m.G1
	if fJ == 1 {
		i = u
		j = a7
		k = c
		l = t
		n = d
		o = r
		p = e
		q = 9
		goto a
	}
	v = cn
	goto as
bF:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 16
	fi = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(aw)))
	fk = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = fj
	a9 = fk
	ba = fl
	cj = fm
	goto bG
bO:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bb
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	cn = 0
	goto l
bH:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	ck = ft
	goto bI
bJ:
	fv = *(*int32)(unsafe.Add(a, _consts[7]))
	bb = fv
	goto bK
bL:
	m.StepsLeft = b - 1
	fx = Fn7527(m, bb, ax, a9, ba)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto bO
	}
	cm = fx
	goto bM
bN:
	cn = cm
	goto l
at:
	bc = v + 16
	fL = *(*int32)(unsafe.Add(a, uint32(u+28)))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if fM&32 != 0 {
		goto bP
	}
	co = bc
bQ:
	Y = bc
	az = co
	D = fL
	goto au
bP:
	fN = *(*int32)(unsafe.Add(a, uint32(bc)))
	co = fN
	goto bQ
av:
	m.StepsLeft = b - 1
	fP = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, az, u)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		i = u
		j = v
		k = c
		l = Y
		n = az
		o = r
		p = D
		q = 10
		goto a
	}
	cp = fP
	goto aw
ax:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if fS&32 != 0 {
		goto bR
	}
	bd = Y
bS:
	fU = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aA = bd
	H = fU + bd
	goto ay
bR:
	fT = *(*int32)(unsafe.Add(a, uint32(Y)))
	bd = fT
	goto bS
az:
	m.StepsLeft = b - 1
	fW = Fn3609(m, aA, H, u)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		i = u
		j = v
		k = c
		l = aA
		n = H
		o = r
		p = D
		q = 11
		goto a
	}
	Z = fW
	goto aA
aB:
	if Z == r {
		bn = u
		aH = v
		bo = Z
		bp = H
		bq = r
		br = D
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = fZ
	f0 = *(*int32)(unsafe.Add(a, _consts[69]))
	aB = f0
	aC = f + 16
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn3993(m, aB, 16813909, aC)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		i = aB
		j = aC
		k = c
		l = Z
		n = H
		o = r
		p = D
		q = 12
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	aD = cq
	goto aI
aJ:
	bj = 0
	f6 = m.G1
	if f6 == 2 {
		goto bT
	}
	aF = aD
	bk = 1
	cr = bj
	cs = bj
bU:
	gf = m.G1
	if gf == 2 {
		goto bV
	}
	ct = bj
bW:
	gm = m.G1
	if gm == 0 {
		goto bX
	}
	bl = cr
	bm = cs
bY:
	gq = m.G1
	cu = 0
	if base.B2i32(gq == cu)|base.B2i32(ct == cu) != 0 {
		goto bZ
	}
	cv = aF
b0:
	gt = m.G1
	if gt == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gD = m.G1
	if gD == 1 {
		i = aD
		j = be
		k = c
		l = bf
		n = bg
		o = bh
		p = bi
		q = 13
		goto a
	}
	cx = cw
	goto aK
bT:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 16
	ga = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(aE)))
	gc = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = gb
	bk = gc
	cr = ge
	cs = gd
	goto bU
b2:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = 0
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bl
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 16
	cw = 0
	goto m
bV:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	ct = gl
	goto bW
bX:
	gn = *(*int32)(unsafe.Add(a, _consts[73]))
	gp = *(*int32)(unsafe.Add(a, _consts[7]))
	bl = gp
	bm = gn
	goto bY
bZ:
	m.StepsLeft = b - 1
	gr = Fn7527(m, bl, aF, bk, bm)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		goto b2
	}
	cv = gr
	goto b0
b1:
	cw = cv
	goto m
aL:
	m.G0 = f + 80
	m.StepsLeft = b
	return aH
aM:
	gG = *(*int32)(unsafe.Add(a, _consts[69]))
	aI = gG
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3993(m, aI, 16883893, 0)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		i = aI
		j = I
		k = J
		l = K
		n = L
		o = N
		p = O
		q = 14
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aJ
	gL = *(*int32)(unsafe.Add(a, _consts[69]))
	by = gL
	bz = f + 48
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn3993(m, by, 16883872, bz)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		i = by
		j = bz
		k = aJ
		l = bu
		n = bv
		o = bw
		p = bx
		q = 15
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, a3, a4, a5, a6, a7, k, a8, a9, ba, bb, bc, bd, be, h, E int32
	var f, l, X, n, o, bf, bg, bh, bi, bj, bk, bl, j, bm, bn, F int32
	var bo, ak, bp, bq, g, br, al, am, an, ao, ap, aq, bs, bt, b, bu int32
	var bv, p, bw, ar, as, bx, at, au, by, av, bz, G, H, Y, I, bA int32
	var bB, aw, bC, d, bD, Z, ax, ay, az, aA, aB, aC, aD, bE, aE, bF int32
	var bG, J, aF, aG, aa, bH, aH, bI, K, L, bJ, bK, bL, N, bM, aI int32
	var A, aJ, aK, ab, aL, bN, aM, bO, bP, O, y, B, bQ, bR, bS, e int32
	var bT, aN, aO, aP, aQ, ac, aR, bU, bV, aS, ad, ae, bW, bX, bY, P int32
	var bZ, aT, b0, C, Q, aU, R, aV, b1, af, ag, b2, S, T, b3, b4 int32
	var b5, U, b6, aW, V, z, ah, ai, aj, b7, b8, W, b9, ca, cb, i int32
	var cc, aX, aY, cd, ce, q, r, s, t, u, v, w, cf, cg, ch, ci int32
	var cj, ck, x, cl, cm, cn int32
	var aZ, co, cp, a0, cq, cr, cs, ct, a1, cu, cv, cw, cx, a2, cy, cz int64
	D = 0
	a3 = m.G1
	if a3 == 2 {
		goto c
	}
	h = l0
	E = l1
	f = l2
	l = l3
	X = D
	n = D
	o = D
d:
	bf = m.G1
	if bf == 2 {
		goto e
	}
	j = D
f:
	bm = m.G1
	if bm == 0 {
		goto g
	}
	F = E
h:
	bo = m.G1
	ak = 0
	if base.B2i32(bo == ak)|base.B2i32(j == ak) != 0 {
		goto i
	}
	g = F
j:
	br = m.G1
	if br == 0 {
		goto k
	}
	b = g
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	p = X
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	G = l
	H = p
	Y = n
	I = o
p:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	d = G
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	J = d
	aF = H
	aG = Y
	aa = I
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	K = aF
	L = aG
v:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	N = f
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	A = N
	aJ = J
	aK = K
	ab = L
	aL = aa
z:
	bN = m.G1
	if bN == 0 {
		goto A
	}
	O = aJ
	y = aK
	B = aL
B:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	e = O
D:
	bT = m.G1
	if bT == 0 {
		goto E
	}
	ad = y
	ae = ab
F:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
	P = A
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	C = P
	Q = e
	aU = ad
	R = ae
	aV = B
J:
	b1 = m.G1
	if b1 == 0 {
		goto K
	}
	S = aU
	T = aV
L:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(j == 5) != 0 {
		goto M
	}
	U = C
N:
	b6 = m.G1
	if b6 == 0 {
		goto O
	}
	V = U
	z = Q
	ah = S
	ai = R
	aj = T
b:
	b7 = m.G1
	if b7 == 0 {
		goto P
	}
	W = ah
Q:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
	i = W
S:
	cc = m.G1
	if cc == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 28
	a7 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+24))
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = a8
	E = be
	f = a9
	l = ba
	X = bb
	n = bc
	o = bd
	goto d
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = w
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = v
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 28
	m.StepsLeft = c
	return 0
e:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	j = bl
	goto f
g:
	if E != 0 {
		b = E
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h+204)))
	F = bn
	goto h
i:
	m.StepsLeft = c - 1
	bp = Fn5868(m, F, 43, 36)
	a = m.M
	c = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		q = F
		r = f
		s = l
		t = X
		u = n
		v = o
		w = 0
		goto a
	}
	g = bp
	goto j
k:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = aZ
	*(*int64)(unsafe.Add(a, uint32(g+12))) = aZ
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 11008
	al = 12
	co = *(*int64)(unsafe.Add(a, uint32(f+al)))
	*(*int64)(unsafe.Add(a, uint32(g+al))) = co
	am = 4
	an = f + am
	cp = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(g+am))) = cp
	ao = h + 208
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + aq
	*(*int32)(unsafe.Add(a, uint32(g+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+24))) = f
	*(*int32)(unsafe.Add(a, uint32(g+20))) = ap
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	bt = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bs&32767 | bt<<15
	*(*int32)(unsafe.Add(a, uint32(g+28))) = aq
	m.StepsLeft = c
	return g
m:
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	p = int32(uint32(bv)>>8)&127 - 43
	goto n
o:
	switch p {
	case 0:
	default:
		V = f
		z = l
		ah = p
		ai = n
		aj = o
		goto b
	case 33:
		C = f
		Q = l
		aU = p
		R = n
		aV = o
		goto J
	case 34:
		A = f
		aJ = l
		aK = p
		ab = n
		aL = o
		goto z
	case 36:
		J = l
		aF = p
		aG = n
		aa = o
		goto t
	}
	ar = b + 32
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		goto U
	}
	at = b
V:
	au = b + 28
	by = *(*int32)(unsafe.Add(a, uint32(au)))
	av = by + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	bz = *(*int32)(unsafe.Add(a, uint32(h+204)))
	G = bz
	H = at
	Y = av
	I = ar
	goto p
U:
	bx = *(*int32)(unsafe.Add(a, uint32(as+28)))
	at = bx
	goto V
q:
	m.StepsLeft = c - 1
	bB = Fn5868(m, G, 43, 36)
	a = m.M
	c = m.StepsLeft
	aw = 1
	bC = m.G1
	if bC == aw {
		q = b
		r = f
		s = G
		t = H
		u = Y
		v = I
		w = aw
		goto a
	}
	d = bB
	goto r
s:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = a0
	*(*int64)(unsafe.Add(a, uint32(d+12))) = a0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	Z = 12
	ax = f + Z
	cq = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(d+Z))) = cq
	ay = 4
	az = f + ay
	cr = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(d+ay))) = cr
	aA = h + 208
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB + aC
	aD = 32
	*(*int32)(unsafe.Add(a, uint32(d+aD))) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	aE = 28
	*(*int32)(unsafe.Add(a, uint32(d+aE))) = aC
	*(*int32)(unsafe.Add(a, uint32(H+aD))) = d
	*(*int32)(unsafe.Add(a, uint32(d+24))) = f
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aB
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bF&32767 | bE<<15
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(bG+aE))) = d
	cs = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(b+Z))) = cs
	m.StepsLeft = c
	return b
u:
	aH = b + 24
	bI = *(*int32)(unsafe.Add(a, uint32(aH)))
	K = aH
	L = bI
	goto v
w:
	m.StepsLeft = c - 1
	bK = Fn6276(m, h, L, f, J)
	a = m.M
	c = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		q = b
		r = f
		s = J
		t = K
		u = L
		v = aa
		w = 2
		goto a
	}
	N = bK
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	aI = 12
	ct = *(*int64)(unsafe.Add(a, uint32(N+aI)))
	*(*int64)(unsafe.Add(a, uint32(b+aI))) = ct
	m.StepsLeft = c
	return b
A:
	aM = b + 28
	bO = *(*int32)(unsafe.Add(a, uint32(aM)))
	bP = *(*int32)(unsafe.Add(a, uint32(h+204)))
	O = bP
	y = bO
	B = aM
	goto B
C:
	m.StepsLeft = c - 1
	bR = Fn5868(m, O, 43, 36)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		q = b
		r = A
		s = O
		t = y
		u = ab
		v = B
		w = 3
		goto a
	}
	e = bR
	goto D
E:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = a1
	*(*int64)(unsafe.Add(a, uint32(e+12))) = a1
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11008
	aN = 12
	cu = *(*int64)(unsafe.Add(a, uint32(y+aN)))
	*(*int64)(unsafe.Add(a, uint32(e+aN))) = cu
	aO = 4
	aP = y + aO
	cv = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(e+aO))) = cv
	aQ = h + 208
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ac + aR
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = y
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ac
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	bV = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bU&32767 | bV<<15
	aS = e + 28
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR
	ad = aS
	ae = ac
	goto F
G:
	m.StepsLeft = c - 1
	bX = Fn6263(m, h, e, A)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		q = b
		r = A
		s = e
		t = ad
		u = ae
		v = B
		w = 4
		goto a
	}
	P = bX
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(B))) = P
	aT = 12
	cw = *(*int64)(unsafe.Add(a, uint32(P+aT)))
	*(*int64)(unsafe.Add(a, uint32(b+aT))) = cw
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0&-32513 | 19456
	m.StepsLeft = c
	return b
K:
	af = b + 28
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b2&32512 != 11008 {
		V = C
		z = Q
		ah = af
		ai = R
		aj = ag
		goto b
	}
	S = af
	T = ag
	goto L
M:
	m.StepsLeft = c - 1
	b4 = Fn6263(m, h, T, C)
	a = m.M
	c = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		q = b
		r = C
		s = Q
		t = S
		u = R
		v = T
		w = 5
		goto a
	}
	U = b4
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(S))) = U
	aW = 12
	cx = *(*int64)(unsafe.Add(a, uint32(U+aW)))
	*(*int64)(unsafe.Add(a, uint32(b+aW))) = cx
	m.StepsLeft = c
	return b
P:
	b8 = *(*int32)(unsafe.Add(a, uint32(h+204)))
	W = b8
	goto Q
R:
	m.StepsLeft = c - 1
	ca = Fn5868(m, W, 77, 32)
	a = m.M
	c = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		q = b
		r = V
		s = z
		t = W
		u = ai
		v = aj
		w = 6
		goto a
	}
	i = ca
	goto S
T:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = a2
	*(*int64)(unsafe.Add(a, uint32(i+12))) = a2
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 19712
	cy = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(i+12))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(i+4))) = cz
	*(*int32)(unsafe.Add(a, uint32(i+28))) = V
	*(*int32)(unsafe.Add(a, uint32(i+24))) = b
	aX = h + 208
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = aY
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY + 1
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cd&32767 | ce<<15
	m.StepsLeft = c
	return i
}
func Fn6738(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cN, cO, cP, cQ, cR, o, cS, cT, cU, cV, cW, cX, ai, G, bj int32
	var bk, bl, bm, cY, cZ, c0, c1, c2, c3, c4, d, c5, c6, bn, bo, c7 int32
	var aj, bp, H, bq, br, ak, al, I, J, c, j, l, c8, bs, bt, c9 int32
	var t, K, da, bu, am, db, bv, L, dc, dd, de, df, dg, an, dh, di int32
	var dj, ao, ap, bw, dk, dl, dm, dn, do, dp, dq, aq, dr, ds, bx, N int32
	var dt, by, p, du, dv, dw, dx, dy, u, dz, dA, dB, dC, dD, ar, bz int32
	var as, bA, at, dE, dF, dG, dH, dI, dJ, dK, bB, dL, dM, au, bC, bD int32
	var av, v, bE, dN, aw, ax, ay, dO, az, bF, O, bG, dP, bH, aA, bI int32
	var dQ, bJ, bK, w, aB, aC, aD, dR, bL, dS, dT, dU, dV, bM, bN, dW int32
	var dX, dY, bO, dZ, d0, d1, d2, d3, d4, d5, d6, x, d7, d8, d9, ea int32
	var eb, P, ec, ed, aE, aF, ee, ef, aG, eg, eh, bP, ei, ej, bQ, bR int32
	var bS, ek, el, em, en, eo, ep, aH, eq, er, es, et, eu, bT, bU, aI int32
	var ev, bV, bW, bX, bY, aJ, ew, bZ, b0, aK, y, b1, ex, aL, aM, aN int32
	var e, z, k, ey, aO, ez, eA, eB, eC, eD, eE, eF, b2, eG, eH, eI int32
	var eJ, eK, eL, eM, aP, eN, b3, Q, b4, eO, aQ, b5, aR, eP, b6, q int32
	var b7, eQ, aS, b8, eR, eS, A, b9, ca, cb, eT, cc, aT, eU, cd, ce int32
	var eV, eW, aU, eX, cf, eY, eZ, cg, ch, e0, e1, e2, e3, e4, ci, e5 int32
	var e6, e7, e8, e9, cj, fa, fb, ck, cl, cm, fc, aV, R, fd, fe, ff int32
	var S, fg, fh, fi, fj, fk, cn, co, B, C, cp, cq, fl, aW, fm, fn int32
	var fo, fp, fq, T, fr, fs, ft, fu, aX, aY, U, cr, fv, fw, fx, fy int32
	var fz, fA, fB, cs, fC, fD, D, aZ, a0, fE, ct, a1, fF, fG, cu, fH int32
	var fI, fJ, fK, fL, fM, fN, V, fO, fP, fQ, cv, fR, cw, fS, W, fT int32
	var fU, cx, cy, cz, fV, a2, fW, a3, cA, cB, cC, fX, cD, a4, a5, fY int32
	var fZ, X, f0, f1, f2, cE, a6, a7, f3, f4, Y, f5, f6, f7, cF, a8 int32
	var a9, f8, f9, Z, ga, gb, gc, ba, aa, bb, gd, bc, ge, gf, gg, gh int32
	var gi, ab, gj, gk, gl, gm, bd, be, cG, bf, gn, gp, gq, gr, gs, gt int32
	var gu, E, gv, gw, ac, gx, cH, gy, gz, n, gA, gB, F, gC, cI, gD int32
	var gE, cJ, gF, bg, gG, ad, gH, gI, gJ, gK, gL, gM, ae, af, ag, gN int32
	var gO, gP, gQ, gR, gS, ah, gT, gU, gV, cK, gW, bh, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, bi, g5, g6, g7, g8, g9, ha, hb, hc, cL, hd, he int32
	var hf, hg, hh, hi, hj, cM, hk, hl, hm, hn, ho, hp, hq, f, g, h int32
	var i, hr, hs, ht, hu, hv, hw, r, hx, hy, hz int32
	_, _, _ = dS, eh, gI
	s = 0
	cN = m.G1
	if cN == 2 {
		goto p
	}
	ai = l0
	G = l1
	bj = s
	bk = s
	bl = s
	bm = s
q:
	cY = m.G1
	if cY == 2 {
		goto r
	}
	d = s
s:
	c5 = m.G1
	if c5 == 0 {
		goto t
	}
	I = ai
	J = bj
	c = bk
	j = bl
	l = bm
u:
	c8 = m.G1
	if c8 == 0 {
		goto v
	}
	t = I
	K = J
w:
	da = m.G1
	if K != 0 {
		goto x
	}
	bu = 1
y:
	if bu != 0 {
		goto z
	}
	bY = t
	aJ = K
A:
	ew = m.G1
	if ew == 0 {
		goto B
	}
	e = bY
	z = aJ
	k = l
C:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(d == 1) != 0 {
		goto D
	}
E:
	fb = m.G1
	if fb == 0 {
		goto F
	}
	R = e
G:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
I:
	ff = m.G1
	if ff != 0 {
		goto J
	}
	S = c + 328
K:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
M:
	fi = m.G1
	fj = m.G1
	if fj != 0 {
		goto N
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c+120)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = fk
	cn = c + 288
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	B = cn
	C = co
	cp = base.B2i32(co == 0)
O:
	if cp != 0 {
		goto P
	}
	cq = 1
Q:
	if cq != 0 {
		goto R
	}
	cy = B
	cz = C
S:
	fV = m.G1
	if fV == 0 {
		goto T
	}
	cD = cy
	a4 = cz
	a5 = k
U:
	fY = m.G1
	if fY == 0 {
		goto V
	}
	X = cD
W:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(d == 5) != 0 {
		goto X
	}
Y:
	f2 = m.G1
	if f2 == 0 {
		goto Z
	}
	cE = X
	a6 = a4
	a7 = a5
aa:
	f3 = m.G1
	if f3 == 0 {
		goto ab
	}
	Y = cE
ac:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 6) != 0 {
		goto ad
	}
ae:
	f7 = m.G1
	if f7 == 0 {
		goto af
	}
	cF = Y
	a8 = a6
	a9 = a7
ag:
	f8 = m.G1
	if f8 == 0 {
		goto ah
	}
	Z = cF
ai:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
ak:
	gc = m.G1
	if gc == 0 {
		goto al
	}
	ba = Z
	aa = a8
	bb = a9
am:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(d == 8) != 0 {
		goto an
	}
	bh = ba
ao:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 9) != 0 {
		goto ap
	}
aq:
	hq = m.G1
	if hq == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 24
	cR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	cT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ai = cS
	G = cX
	bj = cT
	bk = cU
	bl = cV
	bm = cW
	goto q
a:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = i
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = h
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 24
	m.StepsLeft = b
	return 0
r:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	d = c4
	goto s
t:
	c6 = m.G0
	bn = c6 - 16
	m.G0 = bn
	bo = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	if bo != 0 {
		goto as
	}
	aj = 0
at:
	bp = *(*int32)(unsafe.Add(a, uint32(G+20)))
	H = bp + 116
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if bq == 0 {
		goto au
	}
	al = bq
av:
	I = base.B2i32(aj != al)
	J = al
	c = bp
	j = bn
	l = H
	goto u
as:
	c7 = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	aj = c7
	goto at
au:
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if br != 0 {
		goto aw
	}
	ak = aj
ax:
	*(*int32)(unsafe.Add(a, uint32(H))) = ak
	al = ak
	goto av
aw:
	ak = br
	goto ax
v:
	if I != 0 {
		cD = I
		a4 = J
		a5 = l
		goto U
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c+125))))
	if bs != 0 {
		cE = bs
		a6 = J
		a7 = l
		goto aa
	}
	bt = c + 264
	c9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	t = bt
	K = base.B2i32(c9 == 3)
	goto w
x:
	bu = da
	goto y
z:
	am = K
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = m.G1
	bv = 0
	if base.B2i32(db == bv)|base.B2i32(d == bv) != 0 {
		goto az
	}
aA:
	eu = m.G1
	if eu == 0 {
		goto aB
	}
	aI = am
aC:
	ev = m.G1
	if ev == 0 {
		goto aD
	}
	bX = t
aE:
	bY = bX
	aJ = aI
	goto A
az:
	L = 0
	dc = m.G1
	if dc == 2 {
		goto aF
	}
	ao = L
	ap = L
	bw = L
aG:
	dk = m.G1
	if dk == 2 {
		goto aH
	}
	aq = L
aI:
	dr = m.G1
	if dr == 0 {
		goto aJ
	}
	N = bw
aK:
	dt = m.G1
	by = 0
	if base.B2i32(dt == by)|base.B2i32(aq == by) != 0 {
		goto aL
	}
aM:
	eb = m.G1
	if eb == 0 {
		goto aN
	}
	aE = ao
	aF = ap
aO:
	ee = m.G1
	if ee == 0 {
		goto aP
	}
	aG = aF
aQ:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(aq == 1) != 0 {
		goto aR
	}
d:
	ej = m.G1
	if ej == 0 {
		goto aS
	}
e:
	et = m.G1
	if et == 1 {
		f = t
		g = am
		h = l
		i = 0
		goto a
	}
	goto aA
aF:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(an)))
	di = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = dj
	ap = dh
	bw = di
	goto aG
f:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = bS
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bR
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bQ
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	goto e
aH:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aq = dq
	goto aI
aJ:
	ds = m.G0
	bx = ds - 16
	m.G0 = bx
	N = bx
	goto aK
aL:
	p = 0
	du = m.G1
	if du == 2 {
		goto aT
	}
	ar = p
	bz = p
	as = p
	bA = p
	at = p
aU:
	dE = m.G1
	if dE == 2 {
		goto aV
	}
	bB = p
aW:
	dL = m.G1
	if dL == 0 {
		goto aX
	}
	az = bz
	bF = as
	O = bA
	bG = at
aY:
	dP = m.G1
	if dP == 0 {
		goto aZ
	}
	w = ar
	aB = az
	aC = bF
	aD = bG
a0:
	dR = m.G1
	bL = 0
	if base.B2i32(dR == bL)|base.B2i32(bB == bL) != 0 {
		goto a1
	}
a2:
	dU = m.G1
	if dU == 0 {
		goto a3
	}
b:
	d0 = m.G1
	if d0 == 0 {
		goto a4
	}
g:
	ea = m.G1
	if ea == 1 {
		bQ = ao
		bR = ap
		bS = 0
		goto f
	}
	goto aM
aT:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 20
	dy = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(u)))
	dA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ar = dz
	bz = dA
	as = dD
	bA = dB
	at = dC
	goto aU
a5:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aC
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 20
	goto g
aV:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bB = dK
	goto aW
aX:
	dM = m.G0
	au = dM - 16
	m.G0 = au
	bC = *(*int32)(unsafe.Add(a, _consts[39]))
	if bC != 0 {
		aw = bC
		ax = as
		ay = at
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bD
	av = 0
	v = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	bE = base.B2i32(v == av)
	if v == av {
		aw = av
		ax = v
		ay = bE
		goto h
	}
	dN = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aw = dN
	ax = v
	ay = bE
h:
	m.StepsLeft = b - 1
	dO = Fn6639(m, aw)
	a = m.M
	b = m.StepsLeft
	az = base.B2i32(dO == 1)
	bF = ax
	O = au
	bG = ay
	goto aY
aZ:
	if az != 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bH
	aA = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	bI = aA + 164
	dQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(dQ) < uint32(ar) {
		goto b
	}
	bJ = aA + 24
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[74]))) = 0
	w = bJ
	aB = aA
	aC = bI
	aD = bK + 112
	goto a0
a1:
	m.StepsLeft = b - 1
	dS = Fn9662(m, aD)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto a5
	}
	goto a2
a3:
	dV = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn8091(m, dV+104)
	a = m.M
	b = m.StepsLeft
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	dW = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(bN+228))) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(bN+244)))
	if dX == bM {
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(w)))
	bO = dY + 16
	dZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = dZ | 4
	goto b
a4:
	m.G0 = O + 16
	goto g
aN:
	P = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = P
	ec = *(*int32)(unsafe.Add(a, uint32(P+20)))
	ed = *(*int32)(unsafe.Add(a, uint32(P+16)))
	aE = base.B2i32((ec^-1)&ed == 0)
	aF = P
	goto aO
aP:
	if aE != 0 {
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	aG = ef
	goto aQ
aR:
	m.StepsLeft = b - 1
	eh = Fn8013(m, aG, 0)
	a = m.M
	b = m.StepsLeft
	bP = 1
	ei = m.G1
	if ei == bP {
		bQ = aE
		bR = aG
		bS = bP
		goto f
	}
	goto d
aS:
	m.G0 = N + 16
	goto e
aB:
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	bU = base.B2i32(bT != 3)
	if bT != 3 {
		am = bU
		goto ay
	}
	aI = bU
	goto aC
aD:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c+125))))
	bW = base.B2i32(bV == 1)
	if bV == 1 {
		cF = bW
		a8 = aI
		a9 = l
		goto ag
	}
	bX = bW
	goto aE
B:
	bZ = *(*int32)(unsafe.Add(a, _consts[39]))
	if bZ != 0 {
		aL = bZ
		aM = aJ
		aN = l
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b0
	aK = 0
	y = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	b1 = base.B2i32(y == aK)
	if y == aK {
		aL = aK
		aM = y
		aN = b1
		goto i
	}
	ex = *(*int32)(unsafe.Add(a, uint32(y+12)))
	aL = ex
	aM = y
	aN = b1
i:
	e = aL
	z = aM
	k = aN
	goto C
D:
	aO = 0
	ez = m.G1
	if ez == 2 {
		goto a6
	}
	b2 = aO
a7:
	eG = m.G1
	if eG == 2 {
		goto a8
	}
	aP = aO
a9:
	eN = m.G1
	if eN == 0 {
		goto ba
	}
	Q = b2
	b4 = aO
bb:
	eO = m.G1
	if eO == 0 {
		goto bc
	}
	aT = Q
bd:
	eU = m.G1
	cd = 0
	if base.B2i32(eU == cd)|base.B2i32(aP == cd) != 0 {
		goto be
	}
bf:
	eW = m.G1
	if eW == 0 {
		goto bg
	}
	aU = aT
bh:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(aP == 1) != 0 {
		goto bi
	}
bj:
	eZ = m.G1
	if eZ == 0 {
		goto bk
	}
j:
	cj = 1
	fa = m.G1
	if fa == cj {
		f = e
		g = z
		h = k
		i = cj
		goto a
	}
	goto E
a6:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	b2 = eF
	goto a7
k:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = ch
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	ci = 4
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + ci
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = cg
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + ci
	goto j
a8:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	aP = eM
	goto a9
ba:
	b3 = *(*int32)(unsafe.Add(a, uint32(c+132)))
	Q = b3
	b4 = base.B2i32(b3 == 0)
	goto bb
bc:
	if b4 == 0 {
		goto bl
	}
bm:
	goto j
bn:
	aT = q
	goto bd
bl:
	aQ = *(*int32)(unsafe.Add(a, uint32(e+136)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e+132)))
	aR = b5 + Q
	if uint32(aR) <= uint32(aQ) {
		goto bo
	}
	if aQ != 0 {
		goto bp
	}
	b6 = 64
bq:
	q = b6
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) < uint32(aR) {
		q = q << 1
		goto br
	}
	b7 = e + 128
	eQ = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.StepsLeft = b - 1
	aS = Fn9851(m, eQ, q<<2)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e+136))) = q
	*(*int32)(unsafe.Add(a, uint32(b7))) = aS
	b8 = 132
	eR = *(*int32)(unsafe.Add(a, uint32(c+b8)))
	eS = *(*int32)(unsafe.Add(a, uint32(e+b8)))
	A = eR
	b9 = aS
	ca = eS
bs:
	if 1073741824 <= uint32(A) {
		aU = A
		goto bh
	}
	if A == 0 {
		goto l
	}
	cb = A << 2
	if cb == 0 {
		goto l
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c+128)))
	base.MemoryCopy(m, ca<<2+b9, eT, cb)
l:
	cc = 132
	*(*int32)(unsafe.Add(a, uint32(e+cc))) = aR
	*(*int32)(unsafe.Add(a, uint32(c+cc))) = 0
	goto bm
bo:
	eP = *(*int32)(unsafe.Add(a, uint32(e+128)))
	A = Q
	b9 = eP
	ca = b5
	goto bs
bp:
	b6 = aQ
	goto bq
be:
	ce = 0
	m.StepsLeft = b - 1
	Fn4013(m, 16778882, ce)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		cg = aT
		ch = ce
		goto k
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	m.StepsLeft = b - 1
	Fn4546(m, 4, aU)
	a = m.M
	b = m.StepsLeft
	cf = 1
	eY = m.G1
	if eY == cf {
		cg = aU
		ch = cf
		goto k
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ck = *(*int32)(unsafe.Add(a, _consts[39]))
	if ck != 0 {
		aV = ck
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(cl+28)))
	if cm == 0 {
		goto bt
	}
	fc = *(*int32)(unsafe.Add(a, uint32(cm+12)))
	aV = fc
m:
	R = aV
	goto G
bt:
	aV = 0
	goto m
H:
	m.StepsLeft = b - 1
	Fn6624(m, R, c)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		f = R
		g = z
		h = k
		i = 2
		goto a
	}
	goto I
J:
	S = R
	goto K
L:
	m.StepsLeft = b - 1
	Fn4566(m, S)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		f = S
		g = z
		h = k
		i = 3
		goto a
	}
	goto M
N:
	B = S
	C = z
	cp = k
	goto O
P:
	cq = fi
	goto Q
R:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 4) != 0 {
		goto bu
	}
	cw = C
bv:
	fS = m.G1
	if fS == 0 {
		goto bw
	}
	cx = B
bx:
	cy = cx
	cz = cw
	goto S
bu:
	aW = 0
	fm = m.G1
	if fm == 2 {
		goto by
	}
	aX = C
	aY = 3749
	U = aW
	cr = aW
bz:
	fv = m.G1
	if fv == 2 {
		goto bA
	}
	cs = aW
bB:
	fC = m.G1
	if fC == 0 {
		goto bC
	}
	aZ = aY
	a0 = cr
bD:
	fE = m.G1
	ct = 0
	if base.B2i32(fE == ct)|base.B2i32(cs == ct) != 0 {
		goto bE
	}
	cu = U
bF:
	fH = m.G1
	if fH == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fR = m.G1
	if fR == 1 {
		f = B
		g = C
		h = k
		i = 4
		goto a
	}
	cw = cv
	goto bv
by:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 16
	fq = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	fs = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aX = fr
	aY = fs
	U = ft
	cr = fu
	goto bz
bH:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = a1
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aX
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = a0
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 16
	cv = 0
	goto n
bA:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cs = fB
	goto bB
bC:
	fD = m.G0
	D = fD - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aY
	aZ = D + 8
	a0 = D
	goto bD
bE:
	a1 = 0
	m.StepsLeft = b - 1
	fF = Fn7479(m, aX, 4158, a1, aZ, a1)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		goto bH
	}
	cu = fF
	goto bF
bG:
	m.G0 = a0 + 16
	cv = cu
	goto n
bw:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	fT = *(*int32)(unsafe.Add(a, uint32(W+20)))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if !(5 <= uint32(fU)) {
	}
	m.StepsLeft = b - 1
	Fn4615(m, fT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, W)
	a = m.M
	b = m.StepsLeft
	cx = W
	goto bx
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+292)))
	if a2 != 0 {
		goto bI
	}
bJ:
	*(*int64)(unsafe.Add(a, uint32(c+288))) = 0
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c+125))) = uint8(a3)
	cA = c + 120
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c+124))))
	fX = base.B2i32(cC == a3)
	if cC == a3 {
		ba = fX
		aa = cB
		bb = k
		goto am
	}
	m.G0 = j + 16
	m.StepsLeft = b
	return cB
bI:
	fW = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	m.StepsLeft = b - 1
	Fn4541(m, fW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4541(m, a2)
	a = m.M
	b = m.StepsLeft
	goto bJ
V:
	fZ = *(*int32)(unsafe.Add(a, _consts[75]))
	X = fZ
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, X, 16867701, 0)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		f = X
		g = a4
		h = a5
		i = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	f4 = *(*int32)(unsafe.Add(a, _consts[75]))
	Y = f4
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16846810, 0)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		f = Y
		g = a6
		h = a7
		i = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	f9 = *(*int32)(unsafe.Add(a, _consts[75]))
	Z = f9
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3993(m, Z, 16846810, 0)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		f = Z
		g = a8
		h = a9
		i = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bc = 0
	ge = m.G1
	if ge == 2 {
		goto bK
	}
	bd = aa
	be = G
	cG = bc
	bf = bc
bL:
	gn = m.G1
	if gn == 2 {
		goto bM
	}
	E = bc
bN:
	gv = m.G1
	if gv == 0 {
		goto bO
	}
	ac = cG
bP:
	gx = m.G1
	cH = 0
	if base.B2i32(gx == cH)|base.B2i32(E == cH) != 0 {
		goto bQ
	}
	n = bf
bR:
	gA = m.G1
	if gA == 0 {
		goto bS
	}
	F = ac
bT:
	gC = m.G1
	if F != 0 {
		goto bU
	}
	cI = 1
bV:
	if cI != 0 {
		goto bW
	}
	ad = F
bX:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(E == 2) != 0 {
		goto bY
	}
bZ:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(E == 3) != 0 {
		goto b0
	}
b1:
	gM = m.G1
	if gM == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gW = m.G1
	if gW == 1 {
		f = ba
		g = aa
		h = bb
		i = 8
		goto a
	}
	bh = cK
	goto ao
bK:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 16
	gi = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(ab)))
	gk = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bd = gj
	be = gm
	cG = gk
	bf = gl
	goto bL
c:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = ag
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = af
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 16
	cK = 0
	goto o
bM:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	E = gu
	goto bN
bO:
	gw = *(*int32)(unsafe.Add(a, _consts[76]))
	ac = gw
	goto bP
bQ:
	m.StepsLeft = b - 1
	gy = Fn4022(m, ac, 16954585, 24)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		ae = ac
		af = bf
		ag = 0
		goto c
	}
	n = gy
	goto bR
bS:
	gB = *(*int32)(unsafe.Add(a, _consts[77]))
	F = gB
	goto bT
bU:
	cI = gC
	goto bV
bW:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(E == 1) != 0 {
		goto b3
	}
	bg = F
b4:
	gG = m.G1
	if gG == 0 {
		goto b5
	}
b6:
	ad = bg
	goto bX
b3:
	m.StepsLeft = b - 1
	gE = Fn7939(m, 16820757, 7)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	gF = m.G1
	if gF == cJ {
		ae = F
		af = n
		ag = cJ
		goto c
	}
	bg = gE
	goto b4
b5:
	*(*int32)(unsafe.Add(a, _consts[77])) = bg
	goto b6
bY:
	m.StepsLeft = b - 1
	gI = Fn8500(m, n, ad, be)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		ae = ad
		af = n
		ag = 2
		goto c
	}
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn4133(m, 0, n, bd)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		ae = ad
		af = n
		ag = 3
		goto c
	}
	goto b1
b2:
	cK = n
	goto o
ap:
	gY = m.G1
	if gY == 2 {
		goto b7
	}
	bi = bh
b8:
	g5 = m.G1
	g6 = m.G1
	if g6 == 2 {
		goto b9
	}
	cL = 0
ca:
	if base.B2i32(g5 == 0)|base.B2i32(cL == 0) != 0 {
		goto cb
	}
cc:
	he = m.G1
	if he == 0 {
		goto cd
	}
ce:
	hp = m.G1
	if hp == 1 {
		f = bh
		g = aa
		h = bb
		i = 9
		goto a
	}
	goto aq
b7:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	bi = g4
	goto b8
cf:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = 0
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	cM = 4
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + cM
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = bi
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + cM
	goto ce
b9:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	cL = hc
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn4134(m, bi, 6, 10)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		goto cf
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, cI, cJ, cK, cL, cM, h, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, ae, as, g, e, c, f, l, bo, bp, d, cX, cY, cZ, c0, c1 int32
	var c2, c3, q, c4, bq, at, C, c5, br, c6, bs, au, aP, c7, bt, bu int32
	var c8, c9, aQ, da, af, r, db, av, dc, bv, bw, W, dd, de, bx, aw int32
	var df, aR, dg, dh, aS, di, ag, dj, s, by, n, ax, bz, bA, aT, bB int32
	var aU, dk, dl, aV, ay, bC, bD, dm, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var D, bM, X, ah, dn, do, dp, bN, ai, E, t, dq, bO, dr, bP, ds int32
	var dt, az, du, bQ, bR, dv, aW, bS, bT, bU, aX, aY, aZ, a0, a1, dw int32
	var aA, aj, a2, i, a3, bV, dx, bW, aB, aC, j, aD, bX, bY, a4, bZ int32
	var Y, dy, b0, b1, a5, b2, b3, a6, b4, b5, dz, b6, b7, b8, aE, a7 int32
	var F, aF, a8, a9, G, dA, b9, ca, cb, u, Z, aa, cc, dB, dC, cd int32
	var dD, ak, o, H, dE, ce, dF, cf, dG, dH, aG, dI, cg, ba, dJ, bb int32
	var ch, ci, cj, bc, ck, cl, cm, cn, aH, aI, aJ, aK, aL, aM, dK, co int32
	var dL, dM, aN, dN, cp, al, am, an, I, J, ao, ab, K, dO, cq, cr int32
	var L, bd, ap, dP, dQ, dR, ac, ad, dS, cs, dT, dU, aq, dV, ct, be int32
	var cu, cv, dW, v, w, x, y, z, p, A, B, dX, aO, bf, bg, bh int32
	var bi, bj, bk, bl, dY, cw, dZ, cx, cy, cz, bm, cA, cB, cC, cD, bn int32
	var cE, cF, d0, cG, d1, d2, cH, d3, N, O, P, Q, R, S, T, U int32
	var V, d4, d5, d6, d7, d8, d9, k, ea, eb, ec int32
	ar = 0
	cI = m.G1
	if cI == 2 {
		goto g
	}
	ae = l0
	as = l1
	g = l2
	e = l3
	c = l4
	f = l5
	l = l6
	bo = ar
	bp = ar
	d = ar
h:
	cX = m.G1
	if cX == 2 {
		goto i
	}
	q = ar
j:
	c4 = m.G1
	if c4 == 0 {
		goto k
	}
	at = bo
	C = bp
l:
	c5 = m.G1
	if c5 == 0 {
		goto m
	}
	au = ae
	aP = as
n:
	c7 = m.G1
	bt = 0
	if base.B2i32(c7 == bt)|base.B2i32(q == bt) != 0 {
		goto o
	}
	aQ = au
p:
	da = m.G1
	if da == 0 {
		goto q
	}
	af = aQ
	r = aP
r:
	db = m.G1
	if db != 0 {
		goto s
	}
	av = base.B2i32(e == 0)
t:
	dc = m.G1
	if dc == 0 {
		goto u
	}
	W = av
v:
	dd = m.G1
	if dd == 0 {
		goto w
	}
	aw = af
x:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(q == 1) != 0 {
		goto y
	}
	aS = aw
z:
	di = m.G1
	if di == 0 {
		goto A
	}
	ag = aS
B:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	bF = ag
	bG = r
	bH = g
	bI = W
	bJ = C
D:
	bK = bF
	bL = bG
	D = bH
	bM = e
	X = bI
	ah = bJ
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = m.G1
	if dn == 0 {
		goto F
	}
	ai = bK
	E = bL
	t = bM
G:
	dq = m.G1
	if ai != 0 {
		goto H
	}
	bO = 1
I:
	if bO != 0 {
		goto J
	}
	bR = X
K:
	dv = m.G1
	if dv == 0 {
		goto L
	}
	aY = ai
	aZ = D
	a0 = bR
	a1 = ah
M:
	dw = m.G1
	if dw == 0 {
		bm = aY
		cA = E
		cB = aZ
		cC = t
		cD = c
		bn = a0
		cE = a1
		cF = d
		goto N
	}
	aA = aY
	aj = E
	a2 = aZ
	i = t
	a3 = a0
	bV = a1
O:
	dx = m.G1
	if dx == 0 {
		goto P
	}
	aE = aA
	a7 = aj
	F = a2
	aF = i
	a8 = c
	a9 = a3
	G = bV
Q:
	dA = m.G1
	if dA == 0 {
		goto R
	}
	b9 = aF
S:
	ca = aE
	cb = a7
	u = b9
	Z = a8
	aa = a9
	cc = d
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = m.G1
	if dB == 0 {
		goto U
	}
	ak = ca
	o = cb
	H = cc
V:
	dE = m.G1
	ce = 0
	if H&base.B2i32(dE == ce) == ce {
		goto W
	}
	ba = aa
X:
	dJ = m.G1
	if dJ == 0 {
		goto Y
	}
	ck = ak
	cl = u
	cm = Z
	cn = ba
Z:
	aH = ck
	aI = o
	aJ = cl
	aK = cm
	aL = cn
	aM = H
aa:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(q == 4) != 0 {
		goto ab
	}
	aN = aL
ac:
	dN = m.G1
	if aN != 0 {
		goto ad
	}
	cp = 1
ae:
	if cp == 0 {
		v = aH
		w = aI
		x = F
		y = aJ
		z = aK
		p = aN
		A = G
		B = aM
		goto a
	}
	al = aH
	am = aI
	an = F
	I = aJ
	J = aK
	ao = aN
	ab = G
	K = aM
c:
	dO = m.G1
	if dO|ab == 0 {
		goto af
	}
	cq = al
	cr = am
	L = an
	bd = ao
	ap = ab
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	if dP == 0 {
		goto ah
	}
	ac = cq
	ad = cr
ai:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(q == 5) != 0 {
		goto aj
	}
	aq = bd
ak:
	dV = m.G1
	if dV == 0 {
		goto al
	}
	cu = L
	cv = ap
am:
	dW = m.G1
	if dW == 0 {
		goto an
	}
	v = ac
	w = ad
	x = cu
	y = I
	z = J
	p = aq
	A = cv
	B = K
a:
	dX = m.G1
	if dX == 0 {
		goto ao
	}
	aO = v
	bf = w
	bg = x
	bh = y
	bi = z
	bj = p
	bk = A
	bl = B
d:
	dY = m.G1
	if dY == 0 {
		goto ap
	}
	cy = aO
	cz = bj
aq:
	bm = cy
	cA = bf
	cB = bg
	cC = bh
	cD = bi
	bn = cz
	cE = bk
	cF = bl
N:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(q == 6) != 0 {
		goto ar
	}
	cH = bm
as:
	d3 = m.G1
	if d3 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 40
	cM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = cN
	as = cW
	g = cO
	e = cP
	c = cQ
	f = cR
	l = cS
	bo = cT
	bp = cU
	d = cV
	goto h
b:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = V
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = U
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 40
	m.StepsLeft = b
	return 0
i:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	q = c3
	goto j
k:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	at = bq
	C = as | e
	goto l
m:
	if C != 0 {
		af = ae
		r = as
		goto r
	}
	br = base.B2i32(g|c == 0)
	if g|c == 0 {
		v = ae
		w = br
		x = g
		y = e
		z = c
		p = at
		A = C
		B = d
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if c6 <= 1 {
		goto au
	}
	bs = 0
av:
	au = bs
	aP = br
	goto n
au:
	bs = 128
	goto av
o:
	bu = 1
	m.StepsLeft = b - 1
	c8 = Fn7187(m, f, l, au, -1, bu)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == bu {
		N = au
		O = aP
		P = g
		Q = e
		R = c
		S = at
		T = C
		U = d
		V = 0
		goto b
	}
	aQ = c8
	goto p
q:
	m.StepsLeft = b
	return aQ
s:
	av = at
	goto t
u:
	if r != 0 {
		goto aw
	}
	bv = 1
ax:
	if bv == 0 {
		aA = af
		aj = r
		a2 = g
		i = e
		a3 = av
		bV = C
		goto O
	}
	if e != 0 {
		goto ay
	}
	bw = c
az:
	W = base.B2i32(bw == 0)
	goto v
aw:
	bv = av
	goto ax
ay:
	bw = g
	goto az
w:
	if W != 0 {
		ag = af
		goto B
	}
	de = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if de <= 1 {
		goto aA
	}
	bx = 0
aB:
	aw = bx
	goto x
aA:
	bx = 128
	goto aB
y:
	aR = 1
	m.StepsLeft = b - 1
	dg = Fn7187(m, f, l, aw, -1, aR)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == aR {
		N = aw
		O = r
		P = g
		Q = e
		R = c
		S = W
		T = C
		U = d
		V = aR
		goto b
	}
	aS = dg
	goto z
A:
	m.StepsLeft = b
	return aS
C:
	if e != 0 {
		goto aC
	}
	s = r
aD:
	if e != 0 {
		goto aE
	}
	by = g
aF:
	if by == 0 {
		goto aG
	}
	if s == 0 {
		aO = ag
		bf = r
		bg = g
		bh = e
		bi = c
		bj = W
		bk = s
		bl = d
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	ay = *(*int32)(unsafe.Add(a, uint32(aV)))
	bC = base.B2i32(ay <= 0)
	if ay <= 0 {
		aO = ag
		bf = bC
		bg = aV
		bh = e
		bi = c
		bj = W
		bk = ay
		bl = d
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	dm = base.B2i32(1 < bD)
	if 1 < bD {
		goto aH
	}
	bE = 128
aI:
	bF = dm
	bG = bC
	bH = aV + 8
	bI = bE
	bJ = ay
	goto D
aC:
	s = e
	goto aD
aE:
	by = c
	goto aF
aG:
	m.StepsLeft = b - 1
	n = Fn9848(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n == 0 {
		goto aJ
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ax == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	bz = Fn9848(m, ax)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto e
	}
	aT = -5
aL:
	if aT != 0 {
		v = ax
		w = r
		x = n
		y = e
		z = c
		p = aT
		A = s
		B = d
		goto a
	}
	bB = 4
	aU = *(*int32)(unsafe.Add(a, uint32(s+bB)))
	*(*int32)(unsafe.Add(a, uint32(n+bB))) = aU
	if aU != 0 {
		goto aM
	}
aN:
	m.StepsLeft = b
	return 0
aJ:
	m.StepsLeft = b
	return -5
e:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(n+4))) = bA
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ax
	aT = bA
	goto aL
aK:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto e
aM:
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	base.MemoryCopy(m, dk, dl, aU)
	goto aN
aH:
	bE = 0
	goto aI
F:
	do = *(*int32)(unsafe.Add(a, uint32(D)))
	dp = *(*int32)(unsafe.Add(a, uint32(D-4)))
	bN = dp - 1
	ai = base.B2i32(uint32(bN) < uint32(X))
	E = bN
	t = do
	goto G
H:
	bO = dq
	goto I
J:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(q == 2) != 0 {
		goto aO
	}
	az = X
aP:
	du = m.G1
	if az != 0 {
		goto aQ
	}
	bQ = 1
aR:
	if bQ == 0 {
		v = ai
		w = E
		x = D
		y = t
		z = c
		p = az
		A = ah
		B = d
		goto a
	}
	bR = az
	goto K
aO:
	bP = 1
	m.StepsLeft = b - 1
	ds = Fn7187(m, f, l, X, E, bP)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == bP {
		N = ai
		O = E
		P = D
		Q = t
		R = c
		S = X
		T = ah
		U = d
		V = 2
		goto b
	}
	az = ds
	goto aP
aQ:
	bQ = du
	goto aR
L:
	aW = base.B2i32(t != -1)
	if aW == 0 {
		goto aS
	}
	bS = D + 8
	bT = 1
	bU = t + bT
	aX = ah - bT
	if aX != 0 {
		bK = aW
		bL = E
		D = bS
		bM = t
		X = bU
		ah = aX
		goto E
	}
	aY = aW
	aZ = bS
	a0 = bU
	a1 = aX
	goto M
aS:
	m.StepsLeft = b
	return 0
P:
	if a2 == 0 {
		goto aT
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	b2 = a5 + 4
	b3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if c != 0 {
		al = aA
		am = aj
		an = b2
		I = a5
		J = c
		ao = a3
		ab = b3
		K = d
		goto c
	}
	a6 = aj
	b4 = b2
	b5 = b3
aU:
	dz = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	if dz <= 1 {
		goto aV
	}
	b6 = 0
aW:
	b7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aE = base.B2i32(b8 <= 0)
	a7 = a6
	F = b4
	aF = b7
	a8 = b8
	a9 = b6
	G = b5
	goto Q
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(aj)))
	aB = bW + 4
	aC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if c != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	j = Fn9848(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if j == 0 {
		goto aY
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aD == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	bX = Fn9848(m, aD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		goto f
	}
	a4 = -5
a0:
	if a4 != 0 {
		v = aD
		w = j
		x = aB
		y = i
		z = c
		p = a4
		A = aC
		B = d
		goto a
	}
	bZ = 4
	Y = *(*int32)(unsafe.Add(a, uint32(i+bZ)))
	*(*int32)(unsafe.Add(a, uint32(j+bZ))) = Y
	dy = base.B2i32(Y == 0)
	if Y == 0 {
		al = dy
		am = j
		an = aB
		I = i
		J = c
		ao = Y
		ab = aC
		K = d
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, b0, b1, Y)
	al = b0
	am = b1
	an = aB
	I = i
	J = c
	ao = Y
	ab = aC
	K = d
	goto c
aX:
	a6 = i
	b4 = aB
	b5 = aC
	goto aU
aY:
	m.StepsLeft = b
	return -5
f:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(j+4))) = bY
	*(*int32)(unsafe.Add(a, uint32(j+8))) = aD
	a4 = bY
	goto a0
aZ:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto f
aV:
	b6 = 128
	goto aW
R:
	if aE != 0 {
		aH = aE
		aI = a7
		aJ = aF
		aK = a8
		aL = a9
		aM = d
		goto aa
	}
	b9 = aF + 8
	goto S
U:
	dC = *(*int32)(unsafe.Add(a, uint32(u-4)))
	cd = dC - 1
	dD = *(*int32)(unsafe.Add(a, uint32(u)))
	ak = cd
	o = dD
	H = base.B2i32(uint32(cd) < uint32(aa))
	goto V
W:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(q == 3) != 0 {
		goto a1
	}
	aG = aa
a2:
	dI = m.G1
	if aG != 0 {
		goto a3
	}
	cg = 1
a4:
	if cg == 0 {
		v = ak
		w = o
		x = F
		y = u
		z = Z
		p = aG
		A = G
		B = H
		goto a
	}
	ba = aG
	goto X
a1:
	cf = 1
	m.StepsLeft = b - 1
	dG = Fn7187(m, f, l, aa, ak, cf)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == cf {
		N = ak
		O = o
		P = F
		Q = u
		R = Z
		S = aa
		T = G
		U = H
		V = 3
		goto b
	}
	aG = dG
	goto a2
a3:
	cg = dI
	goto a4
Y:
	bb = base.B2i32(o == -1)
	if o == -1 {
		al = bb
		am = o
		an = F
		I = u
		J = Z
		ao = ba
		ab = G
		K = H
		goto c
	}
	ch = u + 8
	ci = 1
	cj = o + ci
	bc = Z - ci
	if bc != 0 {
		ca = bb
		cb = o
		u = ch
		Z = bc
		aa = cj
		cc = H
		goto T
	}
	ck = bb
	cl = ch
	cm = bc
	cn = cj
	goto Z
ab:
	co = 1
	m.StepsLeft = b - 1
	dL = Fn7187(m, f, l, aL, -1, co)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == co {
		N = aH
		O = aI
		P = F
		Q = aJ
		R = aK
		S = aL
		T = G
		U = aM
		V = 4
		goto b
	}
	aN = dL
	goto ac
ad:
	cp = dN
	goto ae
af:
	m.StepsLeft = b
	return 0
ah:
	dQ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	dR = *(*int32)(unsafe.Add(a, uint32(L)))
	ac = dR
	ad = dQ
	goto ai
aj:
	cs = 1
	m.StepsLeft = b - 1
	dT = Fn7187(m, f, l, ac, ad, cs)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == cs {
		N = ac
		O = ad
		P = L
		Q = I
		R = J
		S = bd
		T = ap
		U = K
		V = 5
		goto b
	}
	aq = dT
	goto ak
al:
	if aq != 0 {
		v = ac
		w = ad
		x = L
		y = I
		z = J
		p = aq
		A = ap
		B = K
		goto a
	}
	ct = L + 8
	be = ap - 1
	if be != 0 {
		cq = ac
		cr = ad
		L = ct
		bd = aq
		ap = be
		goto ag
	}
	cu = ct
	cv = be
	goto am
an:
	m.StepsLeft = b
	return 0
ao:
	m.StepsLeft = b
	return p
ap:
	cw = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	dZ = base.B2i32(1 < cw)
	if 1 < cw {
		goto a5
	}
	cx = 128
a6:
	cy = dZ
	cz = cx
	goto aq
a5:
	cx = 0
	goto a6
ar:
	cG = 1
	m.StepsLeft = b - 1
	d1 = Fn7187(m, f, l, bn, -1, cG)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == cG {
		N = bm
		O = cA
		P = cB
		Q = cC
		R = cD
		S = bn
		T = cE
		U = cF
		V = 6
		goto b
	}
	cH = d1
	goto as
at:
	m.StepsLeft = b
	return cH
}
func Fn7526(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bt, bu, bv, bw, bx, F, by, bz, bA, bB, bC, bD, c, aN, G int32
	var O, B, aO, bE, bF, bG, bH, bI, bJ, bK, e, bL, bM, aP, P, Q int32
	var bN, Y, u, Z, bO, aQ, bP, aa, v, bQ, bR, R, S, bS, aR, bT int32
	var aS, bU, bV, ab, w, x, bW, aT, bX, bY, f, bZ, b0, b1, b2, b3 int32
	var b4, aU, b5, b6, ay, ac, b7, b8, b9, ca, cb, cc, cd, az, ce, aV int32
	var cf, cg, aA, ch, ci, aW, cj, aX, aY, ck, cl, cm, cn, co, cp, aZ int32
	var cq, cr, cs, a0, ct, cu, cv, a1, cw, a2, ad, T, cx, cy, cz, cA int32
	var cB, cC, cD, cE, H, cF, cG, cH, cI, cJ, cK, cL, a3, cM, cN, cO int32
	var a4, cP, cQ, cR, cS, cT, cU, a5, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, ae, c7, c8, c9, da, C, aB, U, a6, db, dc, dd int32
	var de, df, dg, dh, aC, di, dj, af, dk, ag, ah, dl, ai, dm, a7, dn int32
	var do, aD, dp, a8, a9, dq, aE, dr, ds, ba, dt, bb, du, bc, bd, be int32
	var dv, dw, dx, dy, dz, dA, aj, dB, dC, dD, bf, dE, aF, dF, ak, al int32
	var V, aG, am, dG, aH, an, aI, bg, aJ, dH, aK, bh, D, y, bi, bj int32
	var I, dI, E, z, dJ, dK, dL, dM, dN, bk, d, ao, bl, A, p, dO int32
	var J, dP, dQ, ap, dR, dS, dT, bm, dU, dV, bn, aL, dW, bo, aq, dX int32
	var ar, dY, dZ, d0, aM, d1, bp, K, d2, as, d3, d4, d5, L, d6, bq int32
	var d7, d8, d9, W, ea, eb, at, ec, br, ed, ee, ef, bs, o, q, r int32
	var s, t, eg, X, au, av, aw, ax, eh, ei, ej, g, h, i, j, k int32
	var l, ek, el, em, en, eo, ep, N, eq, er, es int32
	_ = ci
	n = 0
	bt = m.G1
	if bt == 2 {
		goto i
	}
	c = l0
	aN = n
	G = n
	O = n
	B = n
	aO = n
j:
	bE = m.G1
	if bE == 2 {
		goto k
	}
	e = n
l:
	bL = m.G1
	if bL == 0 {
		goto m
	}
	P = aN
	Q = aO
n:
	bN = m.G1
	if bN == 0 {
		goto o
	}
	u = P
	Z = O
p:
	bO = m.G1
	if bO == 0 {
		goto q
	}
	aa = G
	v = Z
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	R = aa
	S = B
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	ab = u
	w = R
	x = S
v:
	bW = m.G1
	aT = 0
	if base.B2i32(bW == aT)|base.B2i32(e == aT) != 0 {
		goto w
	}
	f = ab
x:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
z:
	cu = m.G1
	if cu == 0 {
		goto A
	}
	ad = c
	T = v
B:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
D:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	aF = ad
F:
	dF = m.G1
	if dF == 0 {
		o = aF
		q = f
		r = w
		s = T
		t = x
		goto b
	}
	ak = aF
	al = f
	V = w
	aG = T
	am = x
G:
	dG = m.G1
	if dG == 0 {
		goto H
	}
	aH = ak
	an = al
	aI = V
	bg = aG
	aJ = am
I:
	dH = m.G1
	if dH == 0 {
		goto J
	}
	bh = bg
K:
	D = aH
	y = an
	bi = aI
	bj = bh
	I = aJ
L:
	dI = m.G1
	if dI == 0 {
		goto M
	}
	E = bi
	z = bj
N:
	dJ = m.G1
	if dJ == 0 {
		goto O
	}
P:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
R:
	dM = m.G1
	if dM == 0 {
		o = D
		q = y
		r = E
		s = z
		t = I
		goto b
	}
S:
	dN = m.G1
	if dN != 0 {
		goto T
	}
	if z != 0 {
		o = D
		q = y
		r = E
		s = z
		t = I
		goto b
	}
	bk = 0
U:
	d = D
	ao = y
	bl = E
	A = I
	p = bk
V:
	dO = m.G1
	if dO != 0 {
		goto W
	}
	J = ao & 1073760256
X:
	dP = m.G1
	if dP == 0 {
		goto Y
	}
	ap = ao
Z:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	bm = ap
ab:
	dU = m.G1
	if dU == 0 {
		goto ac
	}
	bn = bm
ad:
	aL = bn
ae:
	dW = m.G1
	if dW == 0 {
		goto af
	}
	aq = aL
ag:
	dX = m.G1
	if dX == 0 {
		goto ah
	}
	ar = aq
ai:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(e == 6) != 0 {
		goto aj
	}
	aM = J
ak:
	d1 = m.G1
	if d1 == 0 {
		goto al
	}
am:
	bp = ar
	K = aM
an:
	d2 = m.G1
	if d2 != 0 {
		goto ao
	}
	as = Q + 14
ap:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	L = as
ar:
	d6 = m.G1
	if p != 0 {
		goto as
	}
	bq = 1
at:
	if bq == 0 {
		goto au
	}
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 8) != 0 {
		goto av
	}
	W = L
aw:
	ea = m.G1
	if ea == 0 {
		goto ax
	}
	at = d
ay:
	ec = m.G1
	if at != 0 {
		goto az
	}
	br = 1
aA:
	if br != 0 {
		goto aB
	}
aC:
	ef = m.G1
	if ef != 0 {
		goto aD
	}
	bs = W
aE:
	o = bs
	q = W
	r = K
	s = p
	t = A
b:
	eg = m.G1
	if eg == 0 {
		goto aF
	}
	X = o
	au = q
	av = r
	aw = s
	ax = t
d:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(e == 10) != 0 {
		goto aG
	}
aH:
	ej = m.G1
	if ej == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 24
	bx = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	bz = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(F)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = by
	aN = bD
	G = bz
	O = bA
	B = bB
	aO = bC
	goto j
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = l
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = Q
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 24
	m.StepsLeft = b
	return 0
k:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	e = bK
	goto l
m:
	bM = m.G0
	aP = bM - 16
	m.G0 = aP
	P = base.B2i32(c == 0)
	Q = aP
	goto n
o:
	if P != 0 {
		X = c
		au = P
		av = G
		aw = O
		ax = B
		goto d
	}
	if c&3 != 0 {
		X = c
		au = P
		av = G
		aw = O
		ax = B
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 5 {
		X = c
		au = Y
		av = G
		aw = O
		ax = B
		goto d
	}
	u = Y
	Z = Y & 536870912
	goto p
q:
	if Z != 0 {
		o = c
		q = u
		r = G
		s = Z
		t = B
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bP = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = base.B2i32(aQ != bP)
	v = aQ
	goto r
s:
	if aa != 0 {
		aH = c
		an = u
		aI = aa
		bg = v
		aJ = B
		goto I
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	R = bR & 67633150
	S = base.B2i32(u&256 == 0)
	goto t
u:
	if S != 0 {
		ak = c
		al = u
		V = R
		aG = v
		am = S
		goto G
	}
	if R != 0 {
		o = c
		q = u
		r = R
		s = v
		t = S
		goto b
	}
	aR = c + 16
	if u&8192 != 0 {
		goto aJ
	}
	aS = aR
aK:
	bU = *(*int32)(unsafe.Add(a, _consts[73]))
	bV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ab = bV
	w = aS
	x = bU
	goto v
aJ:
	bT = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = bT
	goto aK
w:
	m.StepsLeft = b - 1
	bX = Fn7527(m, v, w, ab, x)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = c
		h = ab
		i = w
		j = v
		k = x
		l = 0
		goto a
	}
	f = bX
	goto x
y:
	b0 = m.G1
	if b0 == 2 {
		goto aL
	}
	ay = f
	ac = c
aM:
	b7 = m.G1
	if b7 == 2 {
		goto aN
	}
	az = 0
aO:
	ce = m.G1
	aV = 0
	if base.B2i32(ce == aV)|base.B2i32(az == aV) != 0 {
		goto aP
	}
	aA = ac
aQ:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(az == 1) != 0 {
		goto aR
	}
e:
	a0 = 1
	ct = m.G1
	if ct == a0 {
		g = c
		h = f
		i = w
		j = v
		k = x
		l = a0
		goto a
	}
	goto z
aL:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ay = b5
	ac = b6
	goto aM
f:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aY
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ay
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 8
	goto e
aN:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	az = cd
	goto aO
aP:
	m.StepsLeft = b - 1
	cf = Fn3568(m, ac)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aX = ac
		aY = 0
		goto f
	}
	aA = cf
	goto aQ
aR:
	m.StepsLeft = b - 1
	ci = Fn3597(m, ay, aA)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cj = m.G1
	if cj == aW {
		aX = aA
		aY = aW
		goto f
	}
	goto e
A:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = cv & -3145729
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = a1 | cw&3145728
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	ad = a2
	T = a1
	goto B
C:
	cy = m.G1
	if cy == 2 {
		goto aS
	}
	H = f
aT:
	cF = m.G1
	if cF == 2 {
		goto aU
	}
	a3 = 0
aV:
	cM = m.G1
	if cM == 0 {
		goto aW
	}
aX:
	cO = m.G1
	a4 = 0
	if base.B2i32(cO == a4)|base.B2i32(a3 == a4) != 0 {
		goto aY
	}
c:
	c0 = m.G1
	if c0 == 1 {
		g = ad
		h = f
		i = w
		j = T
		k = x
		l = 2
		goto a
	}
	goto D
aS:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	H = cE
	goto aT
aZ:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + a5
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = H
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + a5
	goto c
aU:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	a3 = cL
	goto aV
aW:
	if H == 0 {
		goto c
	}
	if H&3 != 0 {
		goto c
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if cN&8 != 0 {
		goto c
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn8431(m, H)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto aZ
	}
	goto c
E:
	c2 = m.G1
	if c2 == 2 {
		goto a0
	}
	C = f
	aB = n
	U = n
	a6 = n
a1:
	db = m.G1
	if db == 2 {
		goto a2
	}
	aC = n
a3:
	di = m.G1
	if di == 0 {
		goto a4
	}
	ag = aB
	ah = a6
a5:
	dl = m.G1
	if dl == 0 {
		goto a6
	}
	ai = ag
a7:
	dm = m.G1
	a7 = 0
	if base.B2i32(dm == a7)|base.B2i32(aC == a7) != 0 {
		goto a8
	}
	aD = U
a9:
	dp = m.G1
	if dp == 0 {
		goto ba
	}
bb:
	a8 = ai
	a9 = aD
bc:
	dq = m.G1
	if dq != 0 {
		goto bd
	}
	aE = ah + 14
be:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(aC == 1) != 0 {
		goto bf
	}
	bb = C
bg:
	du = m.G1
	if du == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dE = m.G1
	if dE == 1 {
		g = ad
		h = f
		i = w
		j = T
		k = x
		l = 3
		goto a
	}
	aF = bf
	goto F
a0:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 16
	c6 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	da = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	C = c7
	aB = c9
	U = da
	a6 = c8
	goto a1
h:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = be
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = C
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ah
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 16
	bf = 0
	goto g
a2:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aC = dh
	goto a3
a4:
	dj = m.G0
	af = dj - 16
	m.G0 = af
	*(*uint8)(unsafe.Add(a, uint32(af)+15)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(af)+14)) = uint8(aB)
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	ag = base.B2i32(0 <= dk)
	ah = af
	goto a5
a6:
	if ag != 0 {
		a8 = ag
		a9 = U
		goto bc
	}
	ai = C + 20
	goto a7
a8:
	m.StepsLeft = b - 1
	dn = Fn7529(m, C)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		bc = ai
		bd = U
		be = 0
		goto h
	}
	aD = dn
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD
	goto bb
bd:
	aE = a8
	goto be
bf:
	m.StepsLeft = b - 1
	ds = Fn7513(m, 18726576, C, aE)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dt = m.G1
	if dt == ba {
		bc = aE
		bd = a9
		be = ba
		goto h
	}
	bb = ds
	goto bg
bh:
	m.G0 = ah + 16
	bf = bb
	goto g
H:
	if V != 0 {
		D = ak
		y = al
		bi = V
		bj = aG
		I = am
		goto L
	}
	d = ak
	ao = al
	bl = V
	A = am
	p = 1
	goto V
J:
	aK = an & 256
	if aK != 0 {
		o = aH
		q = an
		r = aI
		s = aK
		t = aJ
		goto b
	}
	bh = aK
	goto K
M:
	E = y & 8192
	z = y & 2048
	goto N
O:
	if E != 0 {
		goto S
	}
	if z != 0 {
		o = D
		q = y
		r = E
		s = z
		t = I
		goto b
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn8431(m, D)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		g = D
		h = y
		i = E
		j = z
		k = I
		l = 4
		goto a
	}
	goto R
T:
	bk = z
	goto U
W:
	J = bl
	goto X
Y:
	if J != 0 {
		aL = ao
		goto ae
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ap = dQ
	goto Z
aa:
	m.StepsLeft = b - 1
	dS = Fn7528(m, d, ap)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		g = d
		h = ap
		i = J
		j = p
		k = A
		l = 5
		goto a
	}
	bm = dS
	goto ab
ac:
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = dV
	goto ad
af:
	bo = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+14)) = uint16(bo)
	aq = base.B2i32(bo <= aL)
	goto ag
ah:
	if aq != 0 {
		bp = aq
		K = J
		goto an
	}
	ar = d + 20
	goto ai
aj:
	m.StepsLeft = b - 1
	dZ = Fn7529(m, d)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		g = d
		h = ar
		i = J
		j = p
		k = A
		l = 6
		goto a
	}
	aM = dZ
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(ar))) = aM
	goto am
ao:
	as = bp
	goto ap
aq:
	m.StepsLeft = b - 1
	d4 = Fn7513(m, 18726576, d, as)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		g = d
		h = as
		i = K
		j = p
		k = A
		l = 7
		goto a
	}
	L = d4
	goto ar
as:
	bq = d6
	goto at
au:
	o = L
	q = L
	r = K
	s = p
	t = A
	goto b
av:
	m.StepsLeft = b - 1
	d8 = Fn7530(m, d, L)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		g = d
		h = L
		i = K
		j = p
		k = A
		l = 8
		goto a
	}
	W = d8
	goto aw
ax:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	at = eb & 8
	goto ay
az:
	br = ec
	goto aA
aB:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 9) != 0 {
		goto bi
	}
bj:
	goto aC
bi:
	m.StepsLeft = b - 1
	Fn8431(m, W)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		g = at
		h = W
		i = K
		j = p
		k = A
		l = 9
		goto a
	}
	goto bj
aD:
	bs = at
	goto aE
aF:
	m.G0 = Q + 16
	m.StepsLeft = b
	return o
aG:
	m.StepsLeft = b - 1
	Fn3996(m, X, 5)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		g = X
		h = au
		i = av
		j = aw
		k = ax
		l = 10
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, bn, bo, bp, bq, br, v, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, b, K, aa, aM, S, r, s, L, aN, t, u, bD, bE, bF int32
	var bG, bH, bI, bJ, f, bK, bL, aO, T, U, bM, bN, aP, bO, bP, aQ int32
	var e, bQ, bR, aR, bS, ab, bT, bU, bV, N, aS, bW, O, bX, bY, bZ int32
	var b0, aT, d, b1, b2, V, b3, aU, b4, at, b5, b6, b7, b8, b9, ca int32
	var cb, A, cc, cd, ce, cf, cg, ch, ci, ac, cj, aV, au, aW, ck, cl int32
	var aX, cm, cn, aY, co, cp, cq, av, cr, cs, ct, cu, cv, aZ, cw, cx int32
	var cy, cz, cA, cB, cC, x, cD, cE, a0, cF, cG, ad, W, aw, X, cH int32
	var a1, a2, ae, af, cI, a3, cJ, cK, cL, a4, ag, cM, a5, a6, cN, cO int32
	var ax, a7, cP, a8, a9, ay, ah, cQ, cR, P, Q, C, D, cS, ba, B int32
	var Y, cT, cU, bb, bc, ai, aj, ak, cV, bd, cW, cX, cY, be, al, cZ int32
	var bf, bg, bh, bi, c0, c1, az, am, bj, bk, G, E, an, y, H, I int32
	var c2, c3, ao, aA, c4, c5, c6, aB, c7, bl, J, aC, aD, c8, F, c9 int32
	var da, db, R, dc, dd, de, ap, df, dg, dh, di, aq, dj, dk, bm, dl int32
	var Z, aE, aF, ar, aG, aH, aI, dm, dn, as, do, dp, dq, aJ, aK, aL int32
	var dr, ds, g, h, i, j, k, l, n, o, p, q, dt, du, dv, dw int32
	var dx, dy, w, dz, dA, dB int32
	z = 0
	bn = m.G1
	if bn == 2 {
		goto k
	}
	b = l0
	K = l1
	aa = l2
	aM = z
	S = z
	r = z
	s = z
	L = z
	aN = z
	t = z
	u = z
l:
	bD = m.G1
	if bD == 2 {
		goto m
	}
	f = z
n:
	bK = m.G1
	if bK == 0 {
		goto o
	}
	T = aM
	U = aN
p:
	bM = m.G1
	if bM|T != 0 {
		goto q
	}
	e = K >> 1
r:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	ab = T
t:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	N = ab
v:
	aS = 1
	bW = m.G1
	if bW != 0 {
		goto w
	}
	O = base.B2i32(N&aS == 0)
x:
	bX = m.G1
	if O|bX == 0 {
		d = N >> (uint(aS) % 32)
		goto y
	}
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
	aT = L
A:
	d = aT
y:
	b1 = m.G1
	if b1 == 0 {
		goto B
	}
	V = N
C:
	b3 = m.G1
	if V != 0 {
		goto D
	}
	aU = 1
E:
	if aU == 0 {
		P = V
		Q = O
		C = r
		D = s
		goto c
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	cC = m.G1
	if cC == 0 {
		goto H
	}
	ad = V
	W = O
	aw = r
	X = s
I:
	cH = m.G1
	if cH == 0 {
		goto J
	}
	ae = ad
	af = aw
K:
	cI = m.G1
	if af != 0 {
		goto L
	}
	a3 = 1
M:
	if a3 != 0 {
		goto N
	}
	ag = ae
O:
	cM = m.G1
	if cM == 0 {
		goto P
	}
	a8 = ag
	a9 = af
Q:
	ay = a8
	ah = a9
R:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	P = ay
	Q = W
	C = ah
	D = X
c:
	cS = m.G1
	if cS == 0 {
		goto U
	}
	B = P
	Y = Q
V:
	cT = m.G1
	if cT == 0 {
		goto W
	}
	ai = Y
	aj = C
	ak = D
X:
	cV = m.G1
	if ak != 0 {
		goto Y
	}
	bd = 1
Z:
	if bd != 0 {
		goto aa
	}
	al = aj
ab:
	cZ = m.G1
	if cZ == 0 {
		goto ac
	}
	G = e
	E = ai
	an = al
	y = ak
	H = t
	I = u
ad:
	c2 = m.G1
	if c2 == 0 {
		goto ae
	}
	ao = B
	aA = an
af:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
	aB = G
ah:
	c7 = m.G1
	if c7 == 0 {
		goto ai
	}
	J = aB
	aC = ao
	aD = aA
aj:
	c8 = m.G1
	if c8 != 0 {
		goto ak
	}
	F = aC + E
al:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 9) != 0 {
		goto am
	}
	R = aD
an:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 10) != 0 {
		goto ao
	}
	ap = E
ap:
	df = m.G1
	if df == 0 {
		goto aq
	}
ar:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 11) != 0 {
		goto as
	}
	aq = J
at:
	dj = m.G1
	if dj == 0 {
		goto au
	}
	Z = aq
	aE = F
	aF = ap
	ar = R
	aG = y
	aH = H
	aI = I
g:
	dm = m.G1
	if dm == 0 {
		goto av
	}
	as = b
aw:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 12) != 0 {
		goto ax
	}
ay:
	dq = m.G1
	if dq == 0 {
		goto az
	}
	aJ = as
	aK = Z
	aL = ar
h:
	dr = m.G1
	if dr == 0 {
		goto aA
	}
b:
	ds = m.G1
	if ds == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 44
	br = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+24))
	by = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = bs
	K = bC
	aa = bt
	aM = bu
	S = bv
	r = bw
	s = bx
	L = by
	aN = bz
	t = bA
	u = bB
	goto l
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = q
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = p
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 44
	m.StepsLeft = c
	return 0
m:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	f = bJ
	goto n
o:
	bL = m.G0
	aO = bL - 16
	m.G0 = aO
	T = base.B2i32(K&1 == 0)
	U = aO
	goto p
q:
	bN = m.G1
	aP = 0
	if base.B2i32(bN == aP)|base.B2i32(f == aP) != 0 {
		goto aC
	}
	aQ = K
aD:
	e = aQ
	goto r
aC:
	m.StepsLeft = c - 1
	bO = Fn5901(m, K)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		g = b
		h = K
		i = T
		j = S
		k = r
		l = s
		n = L
		o = t
		p = u
		q = 0
		goto a
	}
	aQ = bO
	goto aD
s:
	m.StepsLeft = c - 1
	bR = Fn6098(m, aa)
	a = m.M
	c = m.StepsLeft
	aR = 1
	bS = m.G1
	if bS == aR {
		g = b
		h = e
		i = T
		j = S
		k = r
		l = s
		n = L
		o = t
		p = u
		q = aR
		goto a
	}
	ab = bR
	goto t
u:
	m.StepsLeft = c - 1
	bU = Fn5960(m, ab, 511)
	a = m.M
	c = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = b
		h = e
		i = ab
		j = S
		k = r
		l = s
		n = L
		o = t
		p = u
		q = 2
		goto a
	}
	N = bU
	goto v
w:
	O = S
	goto x
z:
	m.StepsLeft = c - 1
	bZ = Fn5901(m, N)
	a = m.M
	c = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		g = b
		h = e
		i = N
		j = O
		k = r
		l = s
		n = L
		o = t
		p = u
		q = 3
		goto a
	}
	aT = bZ
	goto A
B:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	V = base.B2i32(b2&1074288640 == 0)
	goto C
D:
	aU = b3
	goto E
F:
	at = 0
	b5 = m.G1
	if b5 == 2 {
		goto aE
	}
	A = b
aF:
	cc = m.G1
	if cc == 2 {
		goto aG
	}
	ac = at
aH:
	cj = m.G1
	if cj == 0 {
		goto aI
	}
	au = at
	aW = at
aJ:
	ck = m.G1
	if ck == 0 {
		goto aK
	}
aL:
	cl = m.G1
	aX = 0
	if base.B2i32(cl == aX)|base.B2i32(ac == aX) != 0 {
		goto aM
	}
d:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(ac == 1) != 0 {
		goto aN
	}
aO:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(ac == 2) != 0 {
		goto aP
	}
e:
	cB = m.G1
	if cB == 1 {
		g = b
		h = e
		i = V
		j = O
		k = r
		l = s
		n = d
		o = t
		p = u
		q = 4
		goto a
	}
	goto G
aE:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	A = cb
	goto aF
f:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = av
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + aZ
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = A
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + aZ
	goto e
aG:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ac = ci
	goto aH
aI:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if aV&542720 == 0 {
		goto e
	}
	au = aV
	aW = base.B2i32(A == 0)
	goto aJ
aK:
	if aW != 0 {
		goto d
	}
	if A&3 != 0 {
		goto d
	}
	if au&16415 != 16389 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au & -16411
	goto aL
aM:
	m.StepsLeft = c - 1
	Fn4105(m, A)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		av = 0
		goto f
	}
	goto d
aN:
	m.StepsLeft = c - 1
	Fn7596(m, A)
	a = m.M
	c = m.StepsLeft
	aY = 1
	co = m.G1
	if co == aY {
		av = aY
		goto f
	}
	goto aO
aP:
	m.StepsLeft = c - 1
	Fn7597(m, A)
	a = m.M
	c = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		av = 2
		goto f
	}
	goto e
H:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	cD = base.B2i32(x&8192 == 0)
	if x&8192 == 0 {
		P = x
		Q = cD
		C = r
		D = s
		goto c
	}
	cE = base.B2i32(b == 0)
	if b == 0 {
		P = x
		Q = cE
		C = r
		D = s
		goto c
	}
	a0 = b & 3
	if a0 != 0 {
		P = x
		Q = a0
		C = r
		D = s
		goto c
	}
	cF = base.B2i32(x&1073745920 == 0)
	if x&1073745920 == 0 {
		P = x
		Q = cF
		C = r
		D = s
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ad = x
	W = cG
	aw = 1
	X = base.B2i32(uint32(x&532676608) < 12582912)
	goto I
J:
	if X != 0 {
		ay = ad
		ah = aw
		goto R
	}
	a1 = 127
	a2 = int32(uint32(ad)>>22) & a1
	ae = a2
	af = base.B2i32(a2 != a1)
	goto K
L:
	a3 = cI
	goto M
N:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(f == 5) != 0 {
		goto aQ
	}
	a4 = ae
aR:
	ag = a4
	goto O
aQ:
	m.StepsLeft = c - 1
	cK = Fn3568(m, b)
	a = m.M
	c = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		g = b
		h = e
		i = ae
		j = W
		k = af
		l = X
		n = d
		o = t
		p = u
		q = 5
		goto a
	}
	a4 = cK
	goto aR
P:
	a5 = 0
	if ag < a5 {
		ax = a5
		goto i
	}
	a6 = ag & 16777215
	cN = *(*int32)(unsafe.Add(a, _consts[9]))
	if cN <= a6 {
		ax = 0
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a6<<4)+uint32(_consts[10])))
	ax = cO
i:
	a7 = ax + 12
	cP = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = a7
	a9 = cP
	goto Q
S:
	m.StepsLeft = c - 1
	Fn7521(m, b, W, 0, ah)
	a = m.M
	c = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = b
		h = e
		i = ay
		j = W
		k = ah
		l = X
		n = d
		o = t
		p = u
		q = 6
		goto a
	}
	goto T
U:
	ba = *(*int32)(unsafe.Add(a, uint32(b+12)))
	B = ba
	Y = base.B2i32(e < 0-ba)
	goto V
W:
	if Y != 0 {
		Z = e
		aE = B
		aF = Y
		ar = C
		aG = D
		aH = t
		aI = u
		goto g
	}
	if B <= e {
		Z = e
		aE = B
		aF = Y
		ar = C
		aG = D
		aH = t
		aI = u
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = 127
	bc = int32(uint32(cU)>>22) & bb
	ai = e >> 31 & B
	aj = bc
	ak = base.B2i32(bc != bb)
	goto X
Y:
	bd = cV
	goto Z
aa:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 7) != 0 {
		goto aS
	}
	be = aj
aT:
	al = be
	goto ab
aS:
	m.StepsLeft = c - 1
	cX = Fn3568(m, b)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		g = b
		h = e
		i = B
		j = ai
		k = aj
		l = ak
		n = d
		o = t
		p = u
		q = 7
		goto a
	}
	be = cX
	goto aT
ac:
	bf = e + ai
	bg = b + 16
	bh = 0
	if al < bh {
		az = bh
		goto j
	}
	bi = al & 16777215
	c0 = *(*int32)(unsafe.Add(a, _consts[9]))
	if c0 <= bi {
		az = 0
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bi<<4)+uint32(_consts[10])))
	az = c1
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am&8192 != 0 {
		bj = am & 3145728
		bk = *(*int32)(unsafe.Add(a, uint32(bg)))
		G = bk + bf
		E = bk
		an = am
		y = az
		H = bj
		I = base.B2i32(bj == 2097152)
		goto ad
	}
	aJ = b
	aK = bf + bg
	aL = am
	goto h
ae:
	if I != 0 {
		J = G
		aC = B
		aD = an
		goto aj
	}
	if H != 1048576 {
		aJ = b
		aK = G
		aL = an
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(d)
	c3 = base.B2i32(d&128 == 0)
	if d&128 == 0 {
		goto b
	}
	ao = B + E
	aA = c3
	goto af
ag:
	m.StepsLeft = c - 1
	c5 = Fn3609(m, G, ao, y)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		g = b
		h = G
		i = ao
		j = E
		k = aA
		l = y
		n = d
		o = H
		p = I
		q = 8
		goto a
	}
	aB = c5
	goto ah
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(aB <= 0) {
		*(*int32)(unsafe.Add(a, uint32(b))) = bl&-3145729 | 2097152
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bl | 3145728
	goto b
ak:
	F = aC
	goto al
am:
	m.StepsLeft = c - 1
	da = Fn7109(m, y, E, J, F)
	a = m.M
	c = m.StepsLeft
	db = m.G1
	if db == 1 {
		g = b
		h = J
		i = F
		j = E
		k = aD
		l = y
		n = d
		o = H
		p = I
		q = 9
		goto a
	}
	R = da
	goto an
ao:
	m.StepsLeft = c - 1
	dd = Fn3609(m, R, F, y)
	a = m.M
	c = m.StepsLeft
	de = m.G1
	if de == 1 {
		g = b
		h = J
		i = F
		j = E
		k = R
		l = y
		n = d
		o = H
		p = I
		q = 10
		goto a
	}
	ap = dd
	goto ap
aq:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(d)
	goto ar
as:
	m.StepsLeft = c - 1
	dh = Fn3609(m, R, F, y)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == 1 {
		g = b
		h = J
		i = F
		j = ap
		k = R
		l = y
		n = d
		o = H
		p = I
		q = 11
		goto a
	}
	aq = dh
	goto at
au:
	if aq <= 0 {
		goto aU
	}
	if d&128 != 0 {
		goto aV
	}
	bm = 0
aW:
	if bm != 0 {
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dl & -3145729
	goto b
aU:
	dk = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dk | 3145728
	goto b
aV:
	bm = base.B2i32(aq == ap)
	goto aW
av:
	*(*int32)(unsafe.Add(a, uint32(U))) = Z
	dn = *(*int32)(unsafe.Add(a, _consts[38]))
	as = dn
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn3993(m, as, 16860096, U)
	a = m.M
	c = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		g = as
		h = Z
		i = aE
		j = aF
		k = ar
		l = aG
		n = d
		o = aH
		p = aI
		q = 12
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL & -3145729
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(d)
	goto b
aB:
	m.G0 = U + 16
	m.StepsLeft = c
	return aa
}
func Fn7887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c5, c6, c7, c8, c9, k, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, d, g, c, bw, bx, aE, by, V, u, h, i, dl, dm, dn int32
	var do, dp, dq, dr, p, ds, dt, bz, bA, ah, aF, du, bB, a3, dv, bC int32
	var bD, W, l, e, dw, aG, aH, aI, dx, bE, dy, bF, dz, dA, dB, bG int32
	var q, dC, ai, dD, Q, a4, bH, a5, bI, bJ, bK, bL, bM, X, bN, bO int32
	var bP, R, a6, bQ, a7, bR, bS, bT, bU, bV, Y, bW, bX, bY, bZ, dE int32
	var a8, f, dF, S, b0, dG, dH, b1, a9, dI, b2, aJ, dJ, aK, dK, b3 int32
	var aj, Z, b4, dL, dM, K, dN, ba, dO, L, dP, b5, b6, b7, aL, aM int32
	var bb, bc, bd, dQ, b8, b9, dR, dS, ak, r, s, dT, dU, N, dV, ca int32
	var cb, dW, dX, cc, be, cd, dY, ce, cf, dZ, cg, ch, T, aN, bf, U int32
	var d0, d1, aO, ci, bg, cj, ck, cl, cm, cn, aa, co, cp, cq, d2, aP int32
	var O, bh, d3, d4, d5, aQ, cr, d6, bi, ab, ac, d7, cs, d8, d9, ea int32
	var eb, ec, ct, ed, ee, al, cu, ef, eg, eh, ei, ej, ek, el, cv, em int32
	var en, bj, eo, cw, ep, eq, cx, er, es, et, eu, ev, ew, ex, cy, ey int32
	var ez, eA, cz, eB, aR, eC, eD, eE, aS, eF, eG, eH, eI, j, n, P int32
	var v, w, x, eJ, aT, eK, cA, cB, aU, aV, cC, ad, cD, aW, eL, bk int32
	var eM, eN, cE, aX, ae, eO, bl, bm, eP, eQ, aY, eR, cF, bn, cG, cH int32
	var bo, bp, bq, br, bs, bt, eS, eT, eU, cI, cJ, af, cK, bu, cL, cM int32
	var cN, cO, cP, ag, cQ, cR, cS, cT, am, an, ao, ap, aq, ar, as, at int32
	var au, eV, av, aw, ax, ay, az, aA, aB, aC, aD, eW, eX, eY, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, eZ, e0, bv, e1, e2, e3, y int32
	var z, A, B, C, D, E, F, G, H, I, J, e4, e5, e6, e7, e8 int32
	var e9, o, fa, fb, fc int32
	var aZ, a0, a1, a2 int64
	t = 0
	c5 = m.G1
	if c5 == 2 {
		goto p
	}
	d = l0
	g = l1
	c = l2
	bw = t
	bx = t
	aE = t
	by = t
	V = t
	u = t
	h = t
	i = t
q:
	dl = m.G1
	if dl == 2 {
		goto r
	}
	p = t
s:
	ds = m.G1
	if ds == 0 {
		goto t
	}
	W = bw
	l = bx
	e = by
u:
	dw = m.G1
	if dw == 0 {
		goto v
	}
	aH = W
	aI = aE
w:
	dx = m.G1
	if aH != 0 {
		goto x
	}
	bE = 1
y:
	if bE != 0 {
		goto z
	}
	q = aI
A:
	dC = m.G1
	if dC != 0 {
		goto B
	}
	ai = q & 1040384
C:
	dD = m.G1
	if dD == 0 {
		goto D
	}
	a8 = ai
	f = V
E:
	dF = m.G1
	if dF == 0 {
		goto F
	}
	bb = a8
	bc = l
	bd = u
G:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(p == 1) != 0 {
		goto H
	}
I:
	dS = m.G1
	if dS == 0 {
		goto J
	}
	ak = bb
	r = bc
	s = bd
c:
	dT = m.G1
	if dT == 0 {
		goto K
	}
	cg = ak
	ch = q
L:
	T = cg
	aN = r
	bf = ch
	U = s
M:
	d0 = m.G1
	if d0 == 0 {
		goto N
	}
	aP = d
	O = g
	bh = bf
O:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(p == 2) != 0 {
		goto P
	}
Q:
	d5 = m.G1
	if d5 == 0 {
		goto R
	}
	bi = aP
	ab = aN
	ac = bh
S:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
	aR = bi
U:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(p == 4) != 0 {
		goto V
	}
	aS = aR
W:
	eF = m.G1
	if eF == 0 {
		goto X
	}
Y:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(p == 5) != 0 {
		goto Z
	}
aa:
	eI = m.G1
	if eI == 0 {
		goto ab
	}
	j = aS
	n = O
	P = T
	v = ab
	w = ac
	x = U
b:
	eJ = m.G1
	if eJ == 0 {
		goto ac
	}
	aT = P
ad:
	eK = m.G1
	if eK == 0 {
		goto ae
	}
	cA = v
	cB = x
	aU = h
	aV = i
af:
	cC = aT
	ad = cA
	cD = w
	aW = cB
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = m.G1
	if eL == 0 {
		goto ah
	}
	aX = cC
	ae = cD
ai:
	eO = m.G1
	if eO == 0 {
		goto aj
	}
	bm = aX
ak:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(p == 6) != 0 {
		goto al
	}
am:
	aY = bm
h:
	eR = m.G1
	if eR == 0 {
		goto an
	}
	cG = ad
	cH = aW
ao:
	bo = aY
	bp = cG
	bq = ae
	br = cH
	bs = aU
	bt = aV
ap:
	eS = m.G1
	if eS == 0 {
		goto aq
	}
	cT = j
ar:
	am = cT
	an = n
	ao = bo
	ap = bp
	aq = bq
	ar = f
	as = br
	at = bs
	au = bt
d:
	eV = m.G1
	if eV == 0 {
		goto as
	}
	av = am
	aw = an
	ax = ao
	ay = ap
	az = aq
	aA = ar
	aB = as
	aC = at
	aD = au
f:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(p == 7) != 0 {
		goto at
	}
au:
	eY = m.G1
	if eY == 0 {
		goto av
	}
	cU = av
	cV = aw
	cW = c
	cX = ax
	cY = ay
	cZ = az
	c0 = e
	c1 = aA
	c2 = aB
	c3 = aC
	c4 = aD
aw:
	eZ = m.G1
	if eZ == 0 {
		goto ax
	}
	bv = cU
ay:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(p == 8) != 0 {
		goto az
	}
aA:
	e3 = m.G1
	if e3 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 44
	c9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	db = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	de = *(*int32)(unsafe.Add(a, uint32(k)+20))
	df = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dh = *(*int32)(unsafe.Add(a, uint32(k)+32))
	di = *(*int32)(unsafe.Add(a, uint32(k)+36))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+40))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = da
	g = dk
	c = db
	bw = dc
	bx = dd
	aE = de
	by = df
	V = dg
	u = dh
	h = di
	i = dj
	goto q
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = J
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = I
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 44
	m.StepsLeft = b
	return 0
r:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	p = dr
	goto s
t:
	dt = m.G0
	bz = dt - 32
	m.G0 = bz
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	ah = c + 4
e:
	aF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aF == 0 {
		goto aC
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if du&8220 != 0 {
		goto aD
	}
	bC = aF
aE:
	bD = bC
aF:
	W = base.B2i32(c == 0)
	l = bD
	e = bz
	goto u
i:
	switch c {
	case 0:
		ah = 18725124
		goto e
	default:
	case 2:
		goto aG
	case 6:
		goto aH
	}
	if c&1 != 0 {
		goto aI
	}
	bA = 18726620
aJ:
	ah = bA
	goto e
aH:
	ah = 18725120
	goto e
aG:
	ah = 18725116
	goto e
aI:
	bA = 18725052
	goto aJ
aC:
	bD = 0
	goto aF
aD:
	bB = aF
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(bB+20)))
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if dv&8220 != 0 {
		bB = a3
		goto aK
	}
	bC = a3
	goto aE
v:
	if W != 0 {
		av = d
		aw = g
		ax = W
		ay = l
		az = aE
		aA = V
		aB = u
		aC = h
		aD = i
		goto f
	}
	if c&3 != 0 {
		av = d
		aw = g
		ax = W
		ay = l
		az = aE
		aA = V
		aB = u
		aC = h
		aD = i
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&2048 != 0 {
		av = d
		aw = g
		ax = W
		ay = l
		az = aG
		aA = V
		aB = u
		aC = h
		aD = i
		goto f
	}
	aH = base.B2i32(aG&16415 != 16389)
	aI = aG
	goto w
x:
	bE = dx
	goto y
z:
	dy = m.G1
	bF = 0
	if base.B2i32(dy == bF)|base.B2i32(p == bF) != 0 {
		goto aL
	}
aM:
	dA = m.G1
	if dA != 0 {
		goto aN
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = dB
aO:
	q = bG
	goto A
aL:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		y = d
		z = g
		A = c
		B = aH
		C = l
		D = aI
		E = e
		F = V
		G = u
		H = h
		I = i
		J = 0
		goto a
	}
	goto aM
aN:
	bG = aI
	goto aO
B:
	ai = aH
	goto C
D:
	if ai == 0 {
		goto aP
	}
	R = int32(uint32(q)>>13) & 127
	if d != 0 {
		bZ = R
		goto j
	}
	a6 = c + 16
	if R == 0 {
		goto k
	}
	bQ = R & 7
	if bQ == 0 {
		goto aQ
	}
	a7 = a6
	bR = bQ
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = 2
	bS = a7 + 4
	bT = bR - 1
	if bT != 0 {
		a7 = bS
		bR = bT
		goto aR
	}
	bU = bS
	bV = R & -8
aS:
	if uint32(R) < 8 {
		goto k
	}
	Y = bU
	bW = bV
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(Y))) = a0
	*(*int64)(unsafe.Add(a, uint32(Y+24))) = a0
	*(*int64)(unsafe.Add(a, uint32(Y+16))) = a0
	bX = 8
	*(*int64)(unsafe.Add(a, uint32(Y+bX))) = a0
	bY = bW - bX
	if bY != 0 {
		Y = Y + 32
		bW = bY
		goto aT
	}
k:
	am = a6
	an = g
	ao = ai
	ap = l
	aq = q
	ar = R
	as = u
	at = h
	au = i
	goto d
j:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l+94))))
	a8 = dE & 32
	f = bZ
	goto E
aP:
	Q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if d != 0 {
		bZ = Q
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if Q == 0 {
		goto l
	}
	bH = Q & 7
	if bH == 0 {
		goto aU
	}
	a5 = a4
	bI = bH
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = 2
	bJ = a5 + 4
	bK = bI - 1
	if bK != 0 {
		a5 = bJ
		bI = bK
		goto aV
	}
	bL = bJ
	bM = Q & -8
aW:
	if uint32(Q) < 8 {
		goto l
	}
	X = bL
	bN = bM
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 8589934594
	*(*int64)(unsafe.Add(a, uint32(X))) = aZ
	*(*int64)(unsafe.Add(a, uint32(X+24))) = aZ
	*(*int64)(unsafe.Add(a, uint32(X+16))) = aZ
	bO = 8
	*(*int64)(unsafe.Add(a, uint32(X+bO))) = aZ
	bP = bN - bO
	if bP != 0 {
		X = X + 32
		bN = bP
		goto aX
	}
l:
	am = a4
	an = g
	ao = ai
	ap = l
	aq = q
	ar = Q
	as = u
	at = h
	au = i
	goto d
aU:
	bL = a4
	bM = Q
	goto aW
aQ:
	bU = a6
	bV = R
	goto aS
F:
	if a8 == 0 {
		goto aY
	}
	aK = l
aZ:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+2)))
	if dK&1 != 0 {
		goto a0
	}
	b3 = 96
a1:
	aj = *(*int32)(unsafe.Add(a, uint32(aK+b3)))
	Z = base.B2i32(aj == 2)
	if aj == 2 {
		ak = aj
		r = aK
		s = Z
		goto c
	}
	b4 = aj + 20
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aj+16))))
	if dL&1 == 0 {
		goto a2
	}
	K = b4
a3:
	dN = base.B2i32(K == 0)
	if K == 0 {
		ak = dN
		r = K
		s = Z
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K+8)))
	switch ba {
	case 0:
		j = d
		n = g
		P = ba
		v = K
		w = q
		x = Z
		goto b
	default:
	case 2:
		ak = ba
		r = K
		s = Z
		goto c
	}
	dO = base.B2i32(1 < d)
	if 1 < d {
		aL = dO
		aM = K
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	dP = base.B2i32(L == 0)
	if L == 0 {
		aL = dP
		aM = L
		goto g
	}
	b5 = L & 3
	if b5 != 0 {
		aL = b5
		aM = L
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(L)))
	b7 = base.B2i32(b6&31 == 8)
	if b6&31 == 8 {
		T = b7
		aN = L
		bf = q
		U = Z
		goto M
	}
	aL = b7
	aM = L
g:
	bb = aL
	bc = aM
	bd = Z
	goto G
aY:
	S = l
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	dG = base.B2i32(b0&8223 != 8194)
	if b0&8223 != 8194 {
		ak = dG
		r = S
		s = u
		goto c
	}
	if S == 0 {
		goto a5
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if dH&8220 != 0 {
		goto a6
	}
	b2 = S
a7:
	aJ = b2
a8:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+94))))
	if dJ&32 == 0 {
		S = aJ
		goto a4
	}
	aK = aJ
	goto aZ
a5:
	aJ = 0
	goto a8
a6:
	b1 = S
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b1+20)))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if dI&8220 != 0 {
		b1 = a9
		goto a9
	}
	b2 = a9
	goto a7
a0:
	b3 = 104
	goto a1
a2:
	dM = *(*int32)(unsafe.Add(a, uint32(b4)))
	K = dM
	goto a3
H:
	b8 = 0
	m.StepsLeft = b - 1
	Fn8601(m, d, b8, b8)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	dR = m.G1
	if dR == b9 {
		y = d
		z = g
		A = c
		B = bb
		C = bc
		D = q
		E = e
		F = f
		G = bd
		H = h
		I = i
		J = b9
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	dU = base.B2i32(1 < d)
	if 1 < d {
		j = d
		n = g
		P = dU
		v = r
		w = q
		x = s
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	dV = base.B2i32(N == 0)
	if N == 0 {
		j = d
		n = g
		P = dV
		v = r
		w = N
		x = s
		goto b
	}
	ca = N & 3
	if ca != 0 {
		j = d
		n = g
		P = ca
		v = r
		w = N
		x = s
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(N)))
	dW = base.B2i32(cb&31 != 8)
	if cb&31 != 8 {
		j = d
		n = g
		P = dW
		v = r
		w = N
		x = s
		goto b
	}
	dX = m.G0
	cc = 16
	be = dX - cc
	m.G0 = be
	cd = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cd
	dY = *(*int32)(unsafe.Add(a, uint32(cd+8)))
	m.StepsLeft = b - 1
	ce = Fn8587(m, dY)
	a = m.M
	b = m.StepsLeft
	m.G0 = be + cc
	cf = base.B2i32(ce == 0)
	if ce == 0 {
		j = d
		n = g
		P = cf
		v = r
		w = N
		x = s
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	cg = cf
	ch = dZ
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	if bf&1040384 != 0 {
		goto ba
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aO = d1
bb:
	if f == 0 {
		goto m
	}
	ci = f & 7
	if ci == 0 {
		goto bc
	}
	bg = aO
	cj = ci
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = 2
	ck = bg + 4
	cl = cj - 1
	if cl != 0 {
		bg = ck
		cj = cl
		goto bd
	}
	cm = ck
	cn = f & -8
be:
	if uint32(f) < 8 {
		goto m
	}
	aa = cm
	co = cn
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aa))) = a1
	*(*int64)(unsafe.Add(a, uint32(aa+24))) = a1
	*(*int64)(unsafe.Add(a, uint32(aa+16))) = a1
	cp = 8
	*(*int64)(unsafe.Add(a, uint32(aa+cp))) = a1
	cq = co - cp
	if cq != 0 {
		aa = aa + 32
		co = cq
		goto bf
	}
m:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = d2
	O = e + 16
	bh = aO
	goto O
ba:
	aO = c + 16
	goto bb
bc:
	cm = aO
	cn = f
	goto be
P:
	m.StepsLeft = b - 1
	Fn4734(m, aP, 4346, O)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		y = aP
		z = O
		A = c
		B = T
		C = aN
		D = bh
		E = e
		F = f
		G = U
		H = h
		I = i
		J = 2
		goto a
	}
	goto Q
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cr = base.B2i32(aQ == 0)
	if aQ == 0 {
		am = cr
		an = O
		ao = T
		ap = aN
		aq = aQ
		ar = f
		as = U
		at = h
		au = i
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[44]))
	bi = cr
	ab = d6
	ac = aQ
	goto S
T:
	cs = 0
	d8 = m.G1
	if d8 == 2 {
		goto bg
	}
	al = 16994187
	cu = cs
bh:
	ef = m.G1
	if ef == 2 {
		goto bi
	}
	cv = cs
bj:
	em = m.G1
	if em == 0 {
		goto bk
	}
	bj = cu
bl:
	eo = m.G1
	cw = 0
	if base.B2i32(eo == cw)|base.B2i32(cv == cw) != 0 {
		goto bm
	}
	cx = al
bn:
	er = m.G1
	if er == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eB = m.G1
	if eB == 1 {
		y = bi
		z = O
		A = c
		B = T
		C = ab
		D = ac
		E = e
		F = f
		G = U
		H = h
		I = i
		J = 3
		goto a
	}
	aR = cz
	goto U
bg:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 8
	ec = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(ct)))
	ee = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	al = ed
	cu = ee
	goto bh
bp:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = al
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = bj
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 8
	cz = 0
	goto n
bi:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	cv = el
	goto bj
bk:
	m.StepsLeft = b - 1
	en = Fn9840(m, al)
	a = m.M
	b = m.StepsLeft
	bj = en
	goto bl
bm:
	m.StepsLeft = b - 1
	ep = Fn7551(m, al, bj)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto bp
	}
	cx = ep
	goto bn
bo:
	cz = cx
	goto n
V:
	m.StepsLeft = b - 1
	eD = Fn3107(m, ac, aR)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		y = aR
		z = O
		A = c
		B = T
		C = ab
		D = ac
		E = e
		F = f
		G = U
		H = h
		I = i
		J = 4
		goto a
	}
	aS = eD
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16996615, e)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		y = aS
		z = O
		A = c
		B = T
		C = ab
		D = ac
		E = e
		F = f
		G = U
		H = h
		I = i
		J = 5
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if f < j {
		cU = j
		cV = n
		cW = c
		cX = P
		cY = v
		cZ = w
		c0 = e
		c1 = f
		c2 = x
		c3 = h
		c4 = i
		goto aw
	}
	aT = base.B2i32(j <= 0)
	goto ad
ae:
	if aT != 0 {
		bo = aT
		bp = v
		bq = w
		br = x
		bs = h
		bt = i
		goto ap
	}
	cA = 0
	cB = j
	aU = c + 16
	aV = c + 20
	goto af
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(n+ad)))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if eM&4064 != 0 {
		goto bq
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aV)))
	cE = eN
br:
	*(*int32)(unsafe.Add(a, uint32(cE+ad))) = bk
	aX = base.B2i32(bk == 0)
	ae = bk
	goto ai
bq:
	cE = aU
	goto br
aj:
	if aX != 0 {
		aY = aX
		goto h
	}
	bl = ae & 3
	if bl != 0 {
		aY = bl
		goto h
	}
	bm = bl
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4467(m, c, ae)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		y = j
		z = n
		A = c
		B = bm
		C = ad
		D = ae
		E = e
		F = f
		G = aW
		H = aU
		I = aV
		J = 6
		goto a
	}
	goto am
an:
	cF = ad + 4
	bn = aW - 1
	if bn != 0 {
		cC = aY
		ad = cF
		cD = ae
		aW = bn
		goto ag
	}
	cG = cF
	cH = bn
	goto ao
aq:
	if f <= j {
		am = j
		an = n
		ao = bo
		ap = bp
		aq = bq
		ar = f
		as = br
		at = bs
		au = bt
		goto d
	}
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if eT&4064 != 0 {
		goto bs
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cI = eU
bt:
	cJ = cI + j<<2
	af = f - j
	if af == 0 {
		goto o
	}
	cK = af & 7
	if cK == 0 {
		goto bu
	}
	bu = cJ
	cL = cK
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = 2
	cM = bu + 4
	cN = cL - 1
	if cN != 0 {
		bu = cM
		cL = cN
		goto bv
	}
	cO = cM
	cP = af & -8
bw:
	if uint32(af) < 8 {
		goto o
	}
	ag = cO
	cQ = cP
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(ag))) = a2
	*(*int64)(unsafe.Add(a, uint32(ag+24))) = a2
	*(*int64)(unsafe.Add(a, uint32(ag+16))) = a2
	cR = 8
	*(*int64)(unsafe.Add(a, uint32(ag+cR))) = a2
	cS = cQ - cR
	if cS != 0 {
		ag = ag + 32
		cQ = cS
		goto bx
	}
o:
	cT = af
	goto ar
bs:
	cI = c + 16
	goto bt
bu:
	cO = cJ
	cP = af
	goto bw
as:
	m.G0 = e + 32
	m.StepsLeft = b
	return 2
at:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		y = av
		z = aw
		A = c
		B = ax
		C = ay
		D = az
		E = e
		F = aA
		G = aB
		H = aC
		I = aD
		J = 7
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	e0 = *(*int32)(unsafe.Add(a, _consts[44]))
	bv = e0
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3993(m, bv, 16805349, 0)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		y = bv
		z = cV
		A = cW
		B = cX
		C = cY
		D = cZ
		E = c0
		F = c1
		G = c2
		H = c3
		I = c4
		J = 8
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, by, bz, bA, bB, bC, V, bD, bE, bF, bG, D, W, x, aI, bH int32
	var bI, bJ, bK, bL, bM, bN, aJ, bO, aK, bP, aL, X, bQ, aM, bR, bS int32
	var bT, bU, bV, f, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, aN, Y, Z, aO, aa, au, d, aP, E, y, ab, F, av, b9, ca int32
	var cb, cc, cd, ce, cf, i, cg, ch, aQ, ci, ac, k, ad, cj, aR, ck int32
	var cl, c, cm, ae, cn, g, aS, aT, aU, G, e, co, aV, aW, aw, w int32
	var z, cp, af, cq, cr, aX, cs, ag, ct, cu, cv, ax, cw, ah, cx, H int32
	var I, cy, aY, cz, cA, ay, cB, ai, cC, az, cD, aA, aB, A, aj, ak int32
	var J, cE, B, aC, cF, cG, cH, al, cI, cJ, cK, aZ, cL, am, a0, a1 int32
	var a2, cM, a3, a4, a5, a6, a7, C, a8, aD, v, cN, cO, K, a9, cP int32
	var L, ba, an, ao, ap, cQ, cR, cS, aE, cT, aF, bb, N, O, cU, bc int32
	var P, Q, cV, cW, cX, cY, bd, R, cZ, c0, c1, aq, c2, c3, c4, ar int32
	var S, T, U, c5, as, be, bf, bg, bh, bi, bj, bk, bl, bm, c6, bn int32
	var bo, bp, aG, bq, br, c7, c8, aH, c9, da, db, l, n, o, p, q int32
	var r, s, t, u, dc, dd, de, df, dg, dh, h, di, dj, dk, bs, bt int32
	var bu, bv, bw, dl, bx, dm, dn, do, dp, dq, dr, ds, at, dt, du, dv int32
	_ = c3
	j = 0
	by = m.G1
	if by == 2 {
		goto d
	}
	D = l0
	W = l1
	x = l2
	aI = j
e:
	bH = m.G1
	if bH == 2 {
		goto f
	}
	aJ = j
g:
	bO = m.G1
	if bO == 0 {
		goto h
	}
	X = aI
i:
	bQ = m.G1
	aM = 0
	if base.B2i32(bQ == aM)|base.B2i32(aJ == aM) != 0 {
		goto j
	}
	bx = D
k:
	dm = m.G1
	if dm == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	bE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	D = bD
	W = bE
	x = bF
	aI = bG
	goto e
m:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bs
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bv
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 16
	m.StepsLeft = b
	return 0
f:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aJ = bN
	goto g
h:
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if aK&1040384 != 0 {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x+16)))
	aL = bP
o:
	X = aL
	goto i
n:
	aL = int32(uint32(aK)>>13) & 127
	goto o
j:
	bR = m.G1
	if bR == 2 {
		goto p
	}
	aN = j
	Y = j
	Z = j
	aO = j
	aa = j
	au = j
	d = x
	aP = j
	E = X
	y = D
	ab = j
	F = 4377
	av = W
q:
	b9 = m.G1
	if b9 == 2 {
		goto r
	}
	i = j
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	ac = aN
	k = aO
	ad = aP
u:
	cj = m.G1
	aR = 0
	if base.B2i32(cj == aR)|base.B2i32(i == aR) != 0 {
		goto v
	}
	c = au
w:
	cm = m.G1
	if cm != 0 {
		goto x
	}
	ae = base.B2i32(y <= 0)
y:
	cn = m.G1
	if cn == 0 {
		goto z
	}
	g = ab
A:
	aS = ae
	aT = Y
	aU = Z
	G = aa
	e = ad
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto C
	}
	aw = aS
	w = aT
	z = aU
D:
	cp = m.G1
	if cp == 0 {
		goto E
	}
	af = aw
F:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 1) != 0 {
		goto G
	}
	ag = af
H:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
	ax = ag
J:
	cw = m.G1
	if cw == 0 {
		ar = ax
		S = w
		T = z
		U = G
		goto b
	}
	ah = ax
K:
	cx = m.G1
	if cx == 0 {
		goto L
	}
	H = z
	I = G
M:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	ay = w
O:
	cB = m.G1
	if cB != 0 {
		goto P
	}
	ai = base.B2i32(ay == 0)
Q:
	cC = m.G1
	if cC == 0 {
		goto R
	}
	A = ah
	aj = ai
	ak = H
	J = I
S:
	cE = m.G1
	if cE|ak == 0 {
		goto T
	}
	B = aj
	aC = ak
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(i == 4) != 0 {
		goto V
	}
	al = aC
W:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(i == 5) != 0 {
		goto X
	}
	aZ = al
Y:
	cL = m.G1
	if cL == 0 {
		goto Z
	}
	a1 = B
	a2 = aZ
aa:
	cM = m.G1
	if cM == 0 {
		goto ab
	}
	a5 = a1
	a6 = a2
	a7 = J
ac:
	C = A
	a8 = a5
	aD = a6
	v = a7
ad:
	cN = m.G1
	if cN == 0 {
		goto ae
	}
	an = C
	ao = a8
	ap = aD
af:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
	aE = an
ah:
	cT = m.G1
	if cT == 0 {
		ar = aE
		S = ao
		T = ap
		U = v
		goto b
	}
	aF = aE
	bb = ao
	N = ap
	O = v
ai:
	cU = m.G1
	if cU == 0 {
		goto aj
	}
	P = aF
	Q = bb
ak:
	cV = m.G1
	if cV|P == 0 {
		R = Q >> 1
		goto al
	}
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 7) != 0 {
		goto am
	}
	bd = Q
an:
	R = bd
al:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(i == 8) != 0 {
		goto ao
	}
	aq = P
ap:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 9) != 0 {
		goto aq
	}
ar:
	ar = aq
	S = R
	T = N
	U = O
b:
	c5 = m.G1
	if c5 == 0 {
		goto as
	}
	bf = ar
	bg = e
at:
	bh = bf
	bi = S
	bj = T
	bk = U
	bl = bg
	bm = g
au:
	c6 = m.G1
	if c6 == 0 {
		goto av
	}
	bn = bh
	bo = bi
	bp = bj
	aG = bk
	bq = bl
	br = bm
aw:
	c7 = m.G1
	if c7 == 0 {
		goto ax
	}
	aH = d
ay:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(i == 10) != 0 {
		goto az
	}
aA:
	db = m.G1
	if db == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dl = m.G1
	if dl == 1 {
		goto m
	}
	bx = bw
	goto k
p:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 52
	bV = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aN = b8
	Y = b0
	Z = b1
	aO = b2
	aa = b3
	au = b4
	d = bW
	aP = b5
	E = b7
	y = bX
	ab = b6
	F = bZ
	av = bY
	goto q
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = u
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = t
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 52
	bs = D
	bt = W
	bu = x
	bv = X
	bw = 0
	goto c
r:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	i = cf
	goto s
t:
	ch = m.G0
	aQ = ch - 16
	m.G0 = aQ
	ci = *(*int32)(unsafe.Add(a, _consts[43]))
	ac = ci
	k = aQ
	ad = 0
	goto u
v:
	m.StepsLeft = b - 1
	ck = Fn3063(m, ac, y)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		l = ac
		n = Y
		o = Z
		p = aa
		q = au
		r = d
		s = ad
		t = ab
		u = 0
		goto a
	}
	c = ck
	goto w
x:
	ae = ac
	goto y
z:
	if ae != 0 {
		bh = ae
		bi = Y
		bj = Z
		bk = aa
		bl = ad
		bm = ab
		goto au
	}
	g = c + 12
	goto A
C:
	aV = e<<2 + av
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aw = aV
	w = aW
	z = base.B2i32(aW&1 == 0)
	goto D
E:
	if z != 0 {
		ah = aw
		goto K
	}
	af = w >> 1
	goto F
G:
	m.StepsLeft = b - 1
	cr = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, af)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cs = m.G1
	if cs == aX {
		l = af
		n = w
		o = z
		p = G
		q = c
		r = d
		s = e
		t = g
		u = aX
		goto a
	}
	ag = cr
	goto H
I:
	m.StepsLeft = b - 1
	cu = Fn3077(m, c, ag)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		l = ag
		n = w
		o = z
		p = G
		q = c
		r = d
		s = e
		t = g
		u = 2
		goto a
	}
	ax = cu
	goto J
L:
	H = k + 8
	I = k + 12
	goto M
N:
	aY = 1
	m.StepsLeft = b - 1
	cz = Fn6819(m, w, I, H, E, aY)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == aY {
		l = ah
		n = w
		o = H
		p = I
		q = c
		r = d
		s = e
		t = g
		u = 3
		goto a
	}
	ay = cz
	goto O
P:
	ai = ay
	goto Q
R:
	if ai != 0 {
		aF = ah
		bb = ai
		N = H
		O = I
		goto ai
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aA = az + cD
	if E < aA {
		goto aC
	}
	aB = aA
aD:
	A = aB
	aj = az
	ak = base.B2i32(az < aB)
	J = aA
	goto S
aC:
	aB = E
	goto aD
T:
	C = aj
	a8 = aj
	aD = ak
	v = J
	goto ad
V:
	m.StepsLeft = b - 1
	cG = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		l = A
		n = B
		o = aC
		p = J
		q = c
		r = d
		s = e
		t = g
		u = 4
		goto a
	}
	al = cG
	goto W
X:
	m.StepsLeft = b - 1
	cJ = Fn3077(m, c, al)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		l = A
		n = B
		o = al
		p = J
		q = c
		r = d
		s = e
		t = g
		u = 5
		goto a
	}
	aZ = cJ
	goto Y
Z:
	am = B + 1
	a0 = base.B2i32(am != A)
	if am != A {
		B = am
		aC = a0
		goto U
	}
	a1 = am
	a2 = a0
	goto aa
ab:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a5 = a3
	a6 = a4
	a7 = a3 + a4
	goto ac
ae:
	cO = base.B2i32(v <= C)
	if v <= C {
		ar = C
		S = cO
		T = aD
		U = v
		goto b
	}
	K = v - C
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9&8192 != 0 {
		goto aE
	}
	cP = *(*int32)(unsafe.Add(a, uint32(g)))
	L = cP
aF:
	ba = base.B2i32(536870911-L < K)
	if 536870911-L < K {
		bn = L
		bo = K
		bp = ba
		aG = v
		bq = e
		br = g
		goto aw
	}
	an = L + K
	ao = K
	ap = ba
	goto af
aE:
	L = int32(uint32(a9)>>15) & 127
	goto aF
ag:
	m.StepsLeft = b - 1
	cR = Fn3097(m, c, an)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		l = an
		n = ao
		o = ap
		p = v
		q = c
		r = d
		s = e
		t = g
		u = 6
		goto a
	}
	aE = cR
	goto ah
aj:
	bc = *(*int32)(unsafe.Add(a, uint32(aF)))
	P = base.B2i32(bc&1 == 0)
	Q = bc
	goto ak
am:
	m.StepsLeft = b - 1
	cX = Fn5901(m, Q)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		l = P
		n = Q
		o = N
		p = O
		q = c
		r = d
		s = e
		t = g
		u = 7
		goto a
	}
	bd = cX
	goto an
ao:
	m.StepsLeft = b - 1
	c0 = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, R)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		l = P
		n = R
		o = N
		p = O
		q = c
		r = d
		s = e
		t = g
		u = 8
		goto a
	}
	aq = c0
	goto ap
aq:
	m.StepsLeft = b - 1
	c3 = Fn3077(m, c, aq)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		l = aq
		n = R
		o = N
		p = O
		q = c
		r = d
		s = e
		t = g
		u = 9
		goto a
	}
	goto ar
as:
	as = e + 1
	be = base.B2i32(as != y)
	if as != y {
		aS = be
		aT = S
		aU = T
		G = U
		e = as
		goto B
	}
	bf = be
	bg = as
	goto at
av:
	m.G0 = k + 16
	bs = D
	bt = W
	bu = x
	bv = X
	bw = c
	goto c
ax:
	*(*int32)(unsafe.Add(a, uint32(k))) = aG - 1
	c8 = *(*int32)(unsafe.Add(a, _consts[38]))
	aH = c8
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3993(m, aH, 16862727, k)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		l = bn
		n = bo
		o = bp
		p = aG
		q = c
		r = aH
		s = bq
		t = br
		u = 10
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b
	return bx
}
func Fn7913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dq, dr, ds, dt, du, x, dv, dw, dx, dy, dz, dA, dB, dC, y int32
	var f, c, b6, b7, V, b8, t, dD, dE, dF, dG, dH, dI, dJ, h, dK int32
	var dL, a7, W, e, g, dM, am, an, ao, dN, b9, dO, ca, dP, dQ, dR int32
	var cb, i, dS, dT, cc, d, dU, dV, a8, ap, dW, cd, dX, dY, C, dZ int32
	var X, ce, cf, cg, a9, z, d0, ba, d1, ch, aq, d2, I, d3, d4, d5 int32
	var d6, d7, D, d8, d9, ea, eb, ec, ed, ee, bb, Y, bc, ci, cj, ar int32
	var as, ef, eg, eh, ei, ej, ek, el, at, em, en, ck, au, av, eo, ep int32
	var aw, eq, cl, cm, er, es, Z, et, cn, ax, eu, co, ev, cp, ew, J int32
	var ex, cq, ey, cr, bd, be, ez, eA, eB, bf, eC, bg, bh, bi, bj, bk int32
	var eD, eE, eF, eG, eH, eI, E, eJ, eK, eL, cs, eM, ct, eN, eO, cu int32
	var ay, bl, eP, cv, cw, u, az, bm, eQ, eR, aA, cx, bn, cy, cz, cA int32
	var cB, cC, K, cD, cE, cF, eS, aB, L, A, eT, eU, eV, eW, aC, eX int32
	var cG, eY, eZ, e0, e1, aD, e2, cH, aa, aE, e3, cI, bo, e4, cJ, aF int32
	var e5, bp, e6, bq, e7, br, cK, e8, cL, bs, cM, e9, fa, bt, fb, bu int32
	var cN, fc, v, aG, fd, cO, fe, ff, fg, fh, fi, cP, fj, fk, aH, cQ int32
	var fl, fm, fn, fo, fp, fq, fr, cR, fs, ft, bv, fu, cS, fv, fw, cT int32
	var fx, fy, fz, fA, fB, fC, fD, cU, fE, fF, fG, cV, fH, F, fI, aI int32
	var fJ, cW, aJ, aK, ab, cX, ac, aL, fK, fL, aM, fM, fN, fO, cY, fP int32
	var aN, fQ, fR, fS, cZ, bw, fT, c0, c1, c2, bx, c3, c4, c5, by, aO int32
	var aP, aQ, aR, aS, fU, fV, fW, aT, fX, fY, fZ, f0, f1, f2, f3, f4 int32
	var bz, f5, f6, f7, f8, f9, ga, gb, gc, c6, gd, ge, gf, gg, gh, gi int32
	var gj, c7, gk, gl, gm, gn, gp, gq, gr, c8, bA, bB, bC, ad, bD, bE int32
	var bF, gs, bG, gt, c9, da, db, gu, bH, dc, bI, bJ, bK, bL, aU, bM int32
	var bN, bO, gv, ae, af, N, ag, ah, ai, aj, ak, gw, gx, gy, dd, aV int32
	var w, aW, aX, aY, aZ, a0, gz, de, al, a1, gA, df, bP, gB, dg, a2 int32
	var gC, bQ, gD, bR, gE, bS, dh, gF, di, bT, dj, gG, gH, bU, gI, bV int32
	var dk, a3, gJ, gK, gL, a4, gM, gN, gO, gP, gQ, gR, gS, gT, bW, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, dl, g2, g3, g4, g5, g6, g7, g8, dm int32
	var g9, ha, hb, hc, hd, he, hf, G, O, P, Q, R, S, T, U, hg int32
	var dn, hh, hi, a5, bX, bY, bZ, b0, b1, b2, b3, hj, hk, hl, b4, hm int32
	var hn, ho, hp, hq, hr, hs, ht, b5, hu, hv, hw, hx, hy, hz, hA, hB int32
	var do, hC, hD, hE, hF, hG, hH, hI, dp, hJ, hK, hL, hM, hN, hO, hP int32
	var j, k, l, n, o, p, q, r, s, hQ, hR, hS, hT, hU, hV, B int32
	var hW, hX, hY int32
	var a6 int64
	H = 0
	dq = m.G1
	if dq == 2 {
		goto q
	}
	y = l0
	f = l1
	c = l2
	b6 = H
	b7 = H
	V = H
	b8 = H
	t = H
r:
	dD = m.G1
	if dD == 2 {
		goto s
	}
	h = H
t:
	dK = m.G1
	if dK == 0 {
		goto u
	}
	W = b6
	e = b7
	g = b8
v:
	dM = m.G1
	if dM == 0 {
		goto w
	}
	an = W
	ao = V
x:
	dN = m.G1
	if ao != 0 {
		goto y
	}
	b9 = 1
z:
	if b9 != 0 {
		goto A
	}
	i = an
B:
	dS = m.G1
	if dS == 0 {
		goto C
	}
	d = ao
D:
	dU = m.G1
	if dU == 0 {
		goto E
	}
	ap = y
F:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
H:
	dY = m.G1
	if dY == 0 {
		bI = ap
		bJ = f
		bK = c
		bL = i
		aU = e
		bM = d
		bN = g
		bO = t
		goto g
	}
	C = ap
I:
	dZ = m.G1
	if dZ == 0 {
		goto J
	}
	a9 = C
	z = t
K:
	d0 = m.G1
	if d0 == 0 {
		goto L
	}
	ba = a9
M:
	d1 = m.G1
	if d1 == 0 {
		goto N
	}
	aq = ba
O:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 2) != 0 {
		goto P
	}
	ct = aq
Q:
	eN = m.G1
	if eN == 0 {
		goto R
	}
	cu = i
S:
	ay = ct
	bl = cu
T:
	eP = m.G1
	if eP == 0 {
		goto U
	}
	cw = g
V:
	u = ay
	az = bl
	bm = cw
h:
	eQ = m.G1
	if eQ == 0 {
		goto W
	}
	aB = f
	L = az
	A = bm
X:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(h == 3) != 0 {
		goto Y
	}
Z:
	eV = m.G1
	if eV == 0 {
		goto aa
	}
	aC = aB
ab:
	eX = m.G1
	if aC != 0 {
		goto ac
	}
	cG = 1
ad:
	if cG != 0 {
		goto ae
	}
af:
	e0 = m.G1
	if e0 == 0 {
		goto ag
	}
	aD = aC
ah:
	e2 = m.G1
	if e2 == 0 {
		goto ai
	}
	v = aD
	aG = c
aj:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(h == 5) != 0 {
		goto ak
	}
	F = L
al:
	fI = m.G1
	if fI != 0 {
		goto am
	}
	aI = base.B2i32(d <= 0)
an:
	fJ = m.G1
	if fJ == 0 {
		goto ao
	}
	cW = e
	aJ = A
	aK = z
ap:
	ab = u
	cX = aI
	ac = cW
	aL = d
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = m.G1
	if fK == 0 {
		goto ar
	}
	aM = cX
as:
	fM = m.G1
	if fM == 0 {
		goto at
	}
	aN = aM
au:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(h == 6) != 0 {
		goto av
	}
	cZ = aN
aw:
	bw = cZ
ax:
	fT = m.G1
	if fT == 0 {
		goto ay
	}
	c3 = ab
	c4 = ac
	c5 = aL
az:
	by = c3
	aO = bw
	aP = c4
	aQ = c5
	aR = aJ
	aS = aK
aA:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(h == 7) != 0 {
		goto aB
	}
	aT = by
aC:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(h == 8) != 0 {
		goto aD
	}
aE:
	gr = m.G1
	if gr == 0 {
		goto aF
	}
	c8 = aT
	bA = v
	bB = aO
	bC = F
	ad = aP
	bD = aQ
	bE = aR
	bF = aS
aG:
	gs = m.G1
	if gs == 0 {
		goto aH
	}
	dc = c8
aI:
	bI = dc
	bJ = bA
	bK = bB
	bL = bC
	aU = ad
	bM = bD
	bN = bE
	bO = bF
g:
	gv = m.G1
	if gv == 0 {
		goto aJ
	}
	ae = bI
	af = bJ
	N = bK
	ag = bL
	ah = aU
	ai = bM
	aj = bN
	ak = bO
e:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(h == 9) != 0 {
		goto aK
	}
aL:
	gy = m.G1
	if gy == 0 {
		goto aM
	}
	dd = ae
	aV = af
	w = N
	aW = ag
	aX = ah
	aY = ai
	aZ = aj
	a0 = ak
aN:
	gz = m.G1
	if gz == 0 {
		goto aO
	}
	a3 = dd
aP:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 10) != 0 {
		goto aQ
	}
	a4 = a3
aR:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(h == 11) != 0 {
		goto aS
	}
aT:
	hf = m.G1
	if hf == 0 {
		goto aU
	}
	G = a4
	O = aV
	P = w
	Q = aW
	R = aX
	S = aY
	T = aZ
	U = a0
b:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(h == 12) != 0 {
		goto aV
	}
aW:
	hi = m.G1
	if hi == 0 {
		goto aX
	}
	a5 = G
	bX = O
	bY = P
	bZ = Q
	b0 = R
	b1 = S
	b2 = T
	b3 = U
aY:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(h == 13) != 0 {
		goto aZ
	}
	b4 = a5
a0:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(h == 14) != 0 {
		goto a1
	}
a2:
	hP = m.G1
	if hP == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 32
	du = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	dw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(x)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = dv
	f = dC
	c = dw
	b6 = dx
	b7 = dy
	V = dz
	b8 = dA
	t = dB
	goto r
a:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = s
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = r
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 32
	m.StepsLeft = b
	return 0
s:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	h = dJ
	goto t
u:
	dL = m.G0
	a7 = dL - 32
	m.G0 = a7
	W = base.B2i32(c == 0)
	e = a7
	g = a7
	goto v
w:
	if W != 0 {
		ae = y
		af = f
		N = c
		ag = W
		ah = e
		ai = V
		aj = g
		ak = t
		goto e
	}
	if c&3 != 0 {
		ae = y
		af = f
		N = c
		ag = W
		ah = e
		ai = V
		aj = g
		ak = t
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&2048 != 0 {
		ae = y
		af = f
		N = c
		ag = am
		ah = e
		ai = V
		aj = g
		ak = t
		goto e
	}
	an = am
	ao = base.B2i32(am&16415 != 16389)
	goto x
y:
	b9 = dN
	goto z
A:
	dO = m.G1
	ca = 0
	if base.B2i32(dO == ca)|base.B2i32(h == ca) != 0 {
		goto a4
	}
a5:
	dQ = m.G1
	if dQ != 0 {
		goto a6
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = dR
a7:
	i = cb
	goto B
a4:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = y
		k = f
		l = c
		n = an
		o = e
		p = ao
		q = g
		r = t
		s = 0
		goto a
	}
	goto a5
a6:
	cb = an
	goto a7
C:
	if i&1040384 != 0 {
		goto a8
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cc = dT
a9:
	d = cc
	goto D
a8:
	cc = int32(uint32(i)>>13) & 127
	goto a9
E:
	if y != 0 {
		C = y
		goto I
	}
	dV = base.B2i32(0 < d)
	if 0 < d {
		dd = dV
		aV = f
		w = c
		aW = i
		aX = e
		aY = d
		aZ = g
		a0 = t
		goto aN
	}
	a8 = i & 2048
	if a8 != 0 {
		bI = a8
		bJ = f
		bK = c
		bL = i
		aU = e
		bM = d
		bN = g
		bO = t
		goto g
	}
	ap = a8
	goto F
G:
	m.StepsLeft = b - 1
	Fn8431(m, c)
	a = m.M
	b = m.StepsLeft
	cd = 1
	dX = m.G1
	if dX == cd {
		j = ap
		k = f
		l = c
		n = i
		o = e
		p = d
		q = g
		r = t
		s = cd
		goto a
	}
	goto H
J:
	if 1 < C {
		G = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = t
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if X == 0 {
		G = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = X
		goto b
	}
	if X&3 != 0 {
		G = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = X
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(X)))
	cf = base.B2i32(ce&31 != 8)
	if ce&31 != 8 {
		G = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = cf
		goto b
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cg
	a9 = base.B2i32(cg < d)
	z = cf
	goto K
L:
	if a9 != 0 {
		ba = base.B2i32(1023 < uint32(d))
		goto M
	}
	u = 0
	az = i
	bm = g
	goto h
N:
	if ba != 0 {
		aq = e + 28
		goto O
	}
	ch = g - (d+15)&-16
	m.G0 = ch
	ay = ch
	bl = i
	goto T
P:
	I = 0
	d3 = m.G1
	if d3 == 2 {
		goto ba
	}
	bb = aq
	Y = d
	bc = I
	ci = I
	cj = I
	ar = I
	as = I
bb:
	ef = m.G1
	if ef == 2 {
		goto bc
	}
	at = I
bd:
	em = m.G1
	if em == 0 {
		goto be
	}
	au = ci
	av = cj
bf:
	eo = m.G1
	if eo == 0 {
		goto bg
	}
	aw = bb
bh:
	eq = m.G1
	cl = 0
	if base.B2i32(eq == cl)|base.B2i32(at == cl) != 0 {
		goto bi
	}
bj:
	es = m.G1
	if es == 0 {
		goto bk
	}
	Z = aw
bl:
	et = m.G1
	if et == 0 {
		goto bm
	}
	ax = au
bn:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(at == 1) != 0 {
		goto bo
	}
	J = ax
bp:
	ex = m.G1
	if ex == 0 {
		goto bq
	}
	bd = ar
	be = as
br:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(at == 2) != 0 {
		goto bs
	}
	bf = Z
bt:
	eC = m.G1
	if eC == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eM = m.G1
	if eM == 1 {
		j = aq
		k = f
		l = c
		n = i
		o = e
		p = d
		q = g
		r = z
		s = 2
		goto a
	}
	ct = cs
	goto Q
ba:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 28
	d7 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(D)))
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ed = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ee = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bb = d8
	Y = ee
	bc = d9
	ci = ea
	cj = eb
	ar = ec
	as = ed
	goto bb
f:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = bk
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = bi
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = bj
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 28
	cs = 0
	goto i
bc:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	at = el
	goto bd
be:
	en = m.G0
	ck = en - 16
	m.G0 = ck
	au = base.B2i32(0 <= Y)
	av = ck
	goto bf
bg:
	if au != 0 {
		Z = bb
		goto bl
	}
	ep = *(*int32)(unsafe.Add(a, _consts[44]))
	aw = ep
	goto bh
bi:
	cm = 0
	m.StepsLeft = b - 1
	Fn3993(m, aw, 16966520, cm)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		bg = aw
		bh = au
		bi = ar
		bj = as
		bk = cm
		goto f
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	cn = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cn
	ax = cn
	goto bn
bo:
	co = 0
	m.StepsLeft = b - 1
	ev = Fn4459(m, ax, co, 32794, 1610612736, co, 16)
	a = m.M
	b = m.StepsLeft
	cp = 1
	ew = m.G1
	if ew == cp {
		bg = Z
		bh = ax
		bi = ar
		bj = as
		bk = cp
		goto f
	}
	J = ev
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	cq = J + 12
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(ey)
	cr = J + 4
	*(*int64)(unsafe.Add(a, uint32(cr))) = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = J
	bd = cq
	be = cr
	goto br
bs:
	m.StepsLeft = b - 1
	eA = Fn4592(m, Y)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bg = Z
		bh = J
		bi = bd
		bj = be
		bk = 2
		goto f
	}
	bf = eA
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = Y
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(bc)
	m.G0 = av + 16
	cs = bf
	goto i
R:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = eO
	goto S
U:
	cv = base.B2i32(d == 0)
	if d == 0 {
		u = ay
		az = bl
		bm = cv
		goto h
	}
	base.MemoryFill(m, ay, int32(0), d)
	cw = cv
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	if az&1040384 != 0 {
		goto bv
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aA = eR
bw:
	if d == 0 {
		goto j
	}
	cx = d & 7
	if cx == 0 {
		goto bx
	}
	bn = aA
	cy = cx
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = 2
	cz = bn + 4
	cA = cy - 1
	if cA != 0 {
		bn = cz
		cy = cA
		goto by
	}
	cB = cz
	cC = d & -8
bz:
	if uint32(d) < 8 {
		goto j
	}
	K = cB
	cD = cC
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(K))) = a6
	*(*int64)(unsafe.Add(a, uint32(K+24))) = a6
	*(*int64)(unsafe.Add(a, uint32(K+16))) = a6
	cE = 8
	*(*int64)(unsafe.Add(a, uint32(K+cE))) = a6
	cF = cD - cE
	if cF != 0 {
		K = K + 32
		cD = cF
		goto bA
	}
j:
	eS = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = eS
	L = aA
	A = e + 12
	goto X
bv:
	aA = c + 16
	goto bw
bx:
	cB = aA
	cC = d
	goto bz
Y:
	m.StepsLeft = b - 1
	Fn4734(m, aB, 4378, A)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		j = u
		k = aB
		l = c
		n = L
		o = e
		p = d
		q = A
		r = z
		s = 3
		goto a
	}
	goto Z
aa:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aC = eW & 8
	goto ab
ac:
	cG = eX
	goto ad
ae:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(h == 4) != 0 {
		goto bB
	}
bC:
	goto af
bB:
	m.StepsLeft = b - 1
	Fn8431(m, c)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		j = u
		k = aC
		l = c
		n = L
		o = e
		p = d
		q = A
		r = z
		s = 4
		goto a
	}
	goto bC
ag:
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aD = base.B2i32(e1 <= 0)
	goto ah
ai:
	if aD != 0 {
		c8 = u
		bA = aD
		bB = c
		bC = L
		ad = e
		bD = d
		bE = A
		bF = z
		goto aG
	}
	if c == 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	aa = c + 4
c:
	aE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aE == 0 {
		goto bD
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if e3&8220 != 0 {
		goto bE
	}
	cJ = aE
bF:
	aF = cJ
bG:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+94))))
	if e5&32 == 0 {
		goto bH
	}
	br = aF
bI:
	cK = 2
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+2)))
	if e8&1 != 0 {
		goto bJ
	}
	cL = 96
bK:
	bs = *(*int32)(unsafe.Add(a, uint32(br+cL)))
	if bs == 2 {
		bu = cK
		goto l
	}
	cM = bs + 20
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bs+16))))
	if e9&1 == 0 {
		goto bL
	}
	bt = cM
bM:
	if bt == 0 {
		bu = cK
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = fb
l:
	cN = bu
bN:
	fc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	v = cN
	aG = fc
	goto aj
k:
	switch c {
	case 0:
		aa = 18725124
		goto c
	default:
	case 2:
		goto bO
	case 6:
		goto bP
	}
	if c&1 != 0 {
		goto bQ
	}
	cH = 18726620
bR:
	aa = cH
	goto c
bP:
	aa = 18725120
	goto c
bO:
	aa = 18725116
	goto c
bQ:
	cH = 18725052
	goto bR
bD:
	aF = 0
	goto bG
bE:
	cI = aE
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(cI+20)))
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	if e4&8220 != 0 {
		cI = bo
		goto bS
	}
	cJ = bo
	goto bF
bH:
	bp = aF
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if e6&8223 != 8194 {
		goto bU
	}
	m.StepsLeft = b - 1
	bq = Fn6056(m, bp)
	a = m.M
	b = m.StepsLeft
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bq+94))))
	if e7&32 == 0 {
		bp = bq
		goto bT
	}
	br = bq
	goto bI
bU:
	cN = 2
	goto bN
bJ:
	cL = 104
	goto bK
bL:
	fa = *(*int32)(unsafe.Add(a, uint32(cM)))
	bt = fa
	goto bM
ak:
	cO = 0
	fe = m.G1
	if fe == 2 {
		goto bV
	}
	aH = aG
	cQ = cO
bW:
	fl = m.G1
	if fl == 2 {
		goto bX
	}
	cR = cO
bY:
	fs = m.G1
	if fs == 0 {
		goto bZ
	}
	bv = cQ
b0:
	fu = m.G1
	cS = 0
	if base.B2i32(fu == cS)|base.B2i32(cR == cS) != 0 {
		goto b1
	}
	cT = aH
b2:
	fx = m.G1
	if fx == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fH = m.G1
	if fH == 1 {
		j = u
		k = v
		l = aG
		n = L
		o = e
		p = d
		q = A
		r = z
		s = 5
		goto a
	}
	F = cV
	goto al
bV:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 8
	fi = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(cP)))
	fk = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	aH = fj
	cQ = fk
	goto bW
b4:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aH
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = bv
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 8
	cV = 0
	goto m
bX:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	cR = fr
	goto bY
bZ:
	ft = *(*int32)(unsafe.Add(a, _consts[43]))
	bv = ft
	goto b0
b1:
	m.StepsLeft = b - 1
	fv = Fn3063(m, bv, aH)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		goto b4
	}
	cT = fv
	goto b2
b3:
	cV = cT
	goto m
am:
	aI = aG
	goto an
ao:
	if aI != 0 {
		by = u
		aO = aI
		aP = e
		aQ = d
		aR = A
		aS = z
		goto aA
	}
	cW = 0
	aJ = v + 12
	aK = v + 20
	goto ap
ar:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aM = fL
	goto as
at:
	if aM != 0 {
		bw = aM
		goto ax
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if fN&32 != 0 {
		goto b5
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aK)))
	cY = fO
b6:
	fP = *(*int32)(unsafe.Add(a, uint32(cY+ac)))
	aN = fP
	goto au
b5:
	cY = aJ
	goto b6
av:
	m.StepsLeft = b - 1
	fR = Fn3077(m, F, aN)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		j = ab
		k = v
		l = aN
		n = F
		o = ac
		p = aL
		q = aJ
		r = aK
		s = 6
		goto a
	}
	cZ = fR
	goto aw
ay:
	c0 = ac + 4
	c1 = 1
	c2 = ab + c1
	bx = aL - c1
	if bx != 0 {
		ab = c2
		cX = bw
		ac = c0
		aL = bx
		goto aq
	}
	c3 = c2
	c4 = c0
	c5 = bx
	goto az
aB:
	m.StepsLeft = b - 1
	fV = Fn3476(m, 16859325, F)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		j = by
		k = v
		l = aO
		n = F
		o = aP
		p = aQ
		q = aR
		r = aS
		s = 7
		goto a
	}
	aT = fV
	goto aC
aD:
	fY = m.G1
	if fY == 2 {
		goto b7
	}
	bz = aT
b8:
	f5 = m.G1
	f6 = m.G1
	if f6 == 2 {
		goto b9
	}
	c6 = 0
ca:
	if base.B2i32(f5 == 0)|base.B2i32(c6 == 0) != 0 {
		goto cb
	}
cc:
	ge = m.G1
	if ge == 0 {
		goto cd
	}
ce:
	gq = m.G1
	if gq == 1 {
		j = aT
		k = v
		l = aO
		n = F
		o = aP
		p = aQ
		q = aR
		r = aS
		s = 8
		goto a
	}
	goto aE
b7:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	bz = f4
	goto b8
cf:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = 0
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	c7 = 4
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + c7
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = bz
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + c7
	goto ce
b9:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	c6 = gc
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn4134(m, bz, 6, 10)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		goto cf
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	bG = ad + 28
	gt = *(*int32)(unsafe.Add(a, uint32(bG)))
	if gt == 0 {
		goto n
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	da = 0
	*(*int32)(unsafe.Add(a, uint32(bG))) = da
	if c9 == da {
		goto n
	}
	db = c9 + 4
	gu = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(db))) = 0
	m.StepsLeft = b - 1
	Fn4615(m, gu)
	a = m.M
	b = m.StepsLeft
n:
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if bH != 0 {
		a5 = bH
		bX = bA
		bY = bB
		bZ = bC
		b0 = ad
		b1 = bD
		b2 = bE
		b3 = bF
		goto aY
	}
	dc = bH
	goto aI
aJ:
	m.G0 = aU + 32
	m.StepsLeft = b
	return 2
aK:
	m.StepsLeft = b - 1
	Fn4103(m, N)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		j = ae
		k = af
		l = N
		n = ag
		o = ah
		p = ai
		q = aj
		r = ak
		s = 9
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if w == 0 {
		goto o
	}
	if w&3 != 0 {
		goto o
	}
	al = w + 4
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a1 == 0 {
		goto cg
	}
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if gA&8220 != 0 {
		goto ch
	}
	dg = a1
ci:
	a2 = dg
cj:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(a2+94))))
	if gC&32 == 0 {
		goto ck
	}
	bS = a2
cl:
	dh = 2
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+2)))
	if gF&1 != 0 {
		goto cm
	}
	di = 96
cn:
	bT = *(*int32)(unsafe.Add(a, uint32(bS+di)))
	if bT == 2 {
		bV = dh
		goto p
	}
	dj = bT + 20
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(bT+16))))
	if gG&1 == 0 {
		goto co
	}
	bU = dj
cp:
	if bU == 0 {
		bV = dh
		goto p
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = gI
p:
	dk = bV
cq:
	a3 = dk
	goto aP
o:
	switch w {
	case 0:
		al = 18725124
		goto d
	default:
	case 2:
		goto cr
	case 6:
		goto cs
	}
	if w&1 != 0 {
		goto ct
	}
	de = 18726620
cu:
	al = de
	goto d
cs:
	al = 18725120
	goto d
cr:
	al = 18725116
	goto d
ct:
	de = 18725052
	goto cu
cg:
	a2 = 0
	goto cj
ch:
	df = a1
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(df+20)))
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	if gB&8220 != 0 {
		df = bP
		goto cv
	}
	dg = bP
	goto ci
ck:
	bQ = a2
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if gD&8223 != 8194 {
		goto cx
	}
	m.StepsLeft = b - 1
	bR = Fn6056(m, bQ)
	a = m.M
	b = m.StepsLeft
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(bR+94))))
	if gE&32 == 0 {
		bQ = bR
		goto cw
	}
	bS = bR
	goto cl
cx:
	dk = 2
	goto cq
cm:
	di = 104
	goto cn
co:
	gH = *(*int32)(unsafe.Add(a, uint32(dj)))
	bU = gH
	goto cp
aQ:
	m.StepsLeft = b - 1
	gK = Fn3476(m, 16859325, a3)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		j = a3
		k = aV
		l = w
		n = aW
		o = aX
		p = aY
		q = aZ
		r = a0
		s = 10
		goto a
	}
	a4 = gK
	goto aR
aS:
	gN = m.G1
	if gN == 2 {
		goto cy
	}
	bW = a4
cz:
	gU = m.G1
	gV = m.G1
	if gV == 2 {
		goto cA
	}
	dl = 0
cB:
	if base.B2i32(gU == 0)|base.B2i32(dl == 0) != 0 {
		goto cC
	}
cD:
	g3 = m.G1
	if g3 == 0 {
		goto cE
	}
cF:
	he = m.G1
	if he == 1 {
		j = a4
		k = aV
		l = w
		n = aW
		o = aX
		p = aY
		q = aZ
		r = a0
		s = 11
		goto a
	}
	goto aT
cy:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	bW = gT
	goto cz
cG:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = 0
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	dm = 4
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + dm
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = bW
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + dm
	goto cF
cA:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	dl = g1
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn4134(m, bW, 6, 10)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		goto cG
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	dn = 0
	m.StepsLeft = b - 1
	Fn8601(m, G, dn, dn)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		j = G
		k = O
		l = P
		n = Q
		o = R
		p = S
		q = T
		r = U
		s = 12
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	m.StepsLeft = b - 1
	hk = Fn3476(m, 16837158, a5)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		j = a5
		k = bX
		l = bY
		n = bZ
		o = b0
		p = b1
		q = b2
		r = b3
		s = 13
		goto a
	}
	b4 = hk
	goto a0
a1:
	hn = m.G1
	if hn == 2 {
		goto cH
	}
	b5 = b4
cI:
	hu = m.G1
	hv = m.G1
	if hv == 2 {
		goto cJ
	}
	do = 0
cK:
	if base.B2i32(hu == 0)|base.B2i32(do == 0) != 0 {
		goto cL
	}
cM:
	hD = m.G1
	if hD == 0 {
		goto cN
	}
cO:
	hO = m.G1
	if hO == 1 {
		j = b4
		k = bX
		l = bY
		n = bZ
		o = b0
		p = b1
		q = b2
		r = b3
		s = 14
		goto a
	}
	goto a2
cH:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	b5 = ht
	goto cI
cP:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = 0
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	dp = 4
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + dp
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = b5
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + dp
	goto cO
cJ:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	do = hB
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn4134(m, b5, 6, 10)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		goto cP
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8279(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c8, c9, da, db, dc, w, dd, de, df, dg, dh, di, dj, dk, dl int32
	var c, an, bJ, aV, bK, q, x, p, r, dm, dn, do, dp, dq, dr, ds int32
	var e, dt, bL, aW, aX, t, du, bM, U, dv, dw, dx, dy, dz, V, dA int32
	var dB, dC, dD, dE, y, W, X, bN, bO, dF, dG, dH, dI, dJ, dK, dL int32
	var ao, dM, dN, bP, N, Y, dO, dP, bQ, bR, aY, Z, aa, dQ, ap, aZ int32
	var a0, dR, bS, dS, dT, bT, dU, bU, dV, aq, dW, ab, ac, ad, dX, bV int32
	var dY, dZ, bW, bX, bY, d0, d1, d2, a1, d3, d4, d5, a2, a3, a4, a5 int32
	var d6, d7, d8, d9, ea, eb, ae, ec, ed, ee, bZ, ef, d, eg, b0, ar int32
	var F, eh, O, ei, ej, ek, b1, el, a6, em, a7, en, eo, ep, a8, eq int32
	var a9, er, es, et, b2, as, eu, ev, at, ew, b3, au, z, ex, b4, ey int32
	var b5, b6, ba, ez, eA, eB, av, eC, b7, aw, eD, b8, bb, b9, P, G int32
	var H, eE, eF, eG, eH, bc, eI, bd, eJ, eK, eL, be, eM, bf, eN, eO int32
	var eP, ca, af, I, s, eQ, ax, eR, bg, eS, eT, eU, eV, eW, cb, eX int32
	var eY, ay, cc, eZ, e0, e1, e2, e3, e4, e5, cd, e6, ce, J, cf, e7 int32
	var e8, e9, cg, fa, fb, bh, fc, ch, fd, fe, ff, fg, fh, fi, fj, ci int32
	var fk, fl, fm, cj, fn, ck, fo, fp, az, fq, cl, fr, fs, ft, fu, fv int32
	var cm, fw, fx, aA, cn, fy, bi, fz, fA, fB, fC, fD, fE, fF, fG, co int32
	var fH, fI, bj, fJ, cp, fK, fL, bk, fM, fN, fO, fP, fQ, fR, cq, fS int32
	var fT, fU, cr, fV, K, fW, fX, ag, fY, fZ, f0, aB, f1, cs, f2, f3 int32
	var f4, f5, f6, f7, f8, ah, f9, ga, gb, gc, gd, ge, gf, ct, gg, gh int32
	var gi, cu, cv, bl, gj, cw, bm, gk, gl, cx, gm, gn, gp, gq, gr, gs int32
	var cy, gt, gu, gv, gw, gx, cz, gy, u, gz, cA, gA, gB, cB, gC, gD int32
	var L, A, v, gE, cC, gF, gG, gH, gI, gJ, cD, gK, gL, aC, cE, gM int32
	var bn, gN, gO, gP, gQ, gR, gS, gT, gU, cF, gV, gW, bo, gX, cG, gY int32
	var gZ, bp, g0, g1, g2, g3, g4, g5, cH, g6, g7, g8, cI, g9, B, ha int32
	var cJ, hb, ai, hc, hd, he, hf, hg, aj, hh, hi, hj, hk, hl, ak, Q int32
	var cK, cL, bq, hm, hn, ho, hp, hq, hr, hs, aD, ht, hu, cM, hv, hw int32
	var br, E, hx, aE, hy, cN, hz, hA, aF, hB, hC, aG, hD, hE, cO, hF int32
	var bs, hG, hH, hI, bt, bu, bv, hJ, cP, hK, hL, hM, bw, bx, by, bz int32
	var bA, hN, hO, hP, hQ, hR, hS, al, hT, hU, hV, hW, hX, aH, hY, hZ int32
	var h0, h1, h2, aI, h3, h4, h5, h6, aJ, bB, bC, cQ, h7, h8, h9, ia int32
	var ib, ic, id, cR, ie, ig, ih, bD, bE, ii, cS, ij, ik, cT, il, im int32
	var in, io, ip, iq, ir, aK, is, it, iu, cU, iv, bF, iw, am, ix, iy int32
	var aL, R, S, iz, iA, iB, T, iC, iD, aM, iE, iF, iG, cV, cW, cX int32
	var bG, cY, cZ, iH, bH, aN, aO, aP, aQ, aR, aS, aT, iI, iJ, aU, iK int32
	var iL, iM, c0, c1, c2, c3, c4, c5, c6, c7, iN, iO, iP, bI, iQ, iR int32
	var iS, f, g, h, i, j, k, l, n, o, iT, iU, iV, iW, iX, iY int32
	var C, iZ, i0, i1 int32
	var i2 int64
	_ = hK
	D = 0
	c8 = m.G1
	if c8 == 2 {
		goto t
	}
	c = l0
	an = l1
	bJ = D
	aV = D
	bK = D
	q = D
	x = D
	p = D
	r = D
u:
	dm = m.G1
	if dm == 2 {
		goto v
	}
	e = D
w:
	dt = m.G1
	if dt == 0 {
		goto x
	}
	aX = bJ
	t = bK
y:
	du = m.G1
	bM = 0
	if base.B2i32(du == bM)|base.B2i32(e == bM) != 0 {
		goto z
	}
	d = an
A:
	eg = m.G1
	if eg == 0 {
		goto B
	}
	ar = aX
	F = aV
C:
	eh = m.G1
	if eh == 0 {
		goto D
	}
	O = ar
E:
	ei = m.G1
	if ei == 0 {
		goto F
	}
G:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 1) != 0 {
		goto H
	}
	a6 = O
I:
	em = m.G1
	if em == 0 {
		as = a6
		goto c
	}
	a7 = a6
J:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 2) != 0 {
		goto K
	}
	a8 = a7
L:
	eq = m.G1
	if eq == 0 {
		as = a8
		goto c
	}
	a9 = a8
M:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
	b2 = a9
O:
	as = b2
c:
	eu = m.G1
	if eu == 0 {
		goto P
	}
	at = as
Q:
	ew = m.G1
	if ew == 0 {
		goto R
	}
	au = at
	z = F
S:
	ex = m.G1
	if ex == 0 {
		goto T
	}
	ba = au
U:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	av = ba
W:
	eC = m.G1
	if av != 0 {
		goto X
	}
	b7 = 1
Y:
	if b7 == 0 {
		af = av
		I = z
		s = x
		goto b
	}
	aw = av
d:
	eD = m.G1
	if eD == 0 {
		goto Z
	}
	P = aw
	G = z
	H = x
aa:
	eE = m.G1
	if eE == 0 {
		goto ab
	}
ac:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(e == 5) != 0 {
		goto ad
	}
	bc = P
ae:
	eI = m.G1
	if eI == 0 {
		af = bc
		I = G
		s = H
		goto b
	}
	bd = bc
af:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
	be = bd
ah:
	eM = m.G1
	if eM == 0 {
		af = be
		I = G
		s = H
		goto b
	}
	bf = be
ai:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
	ca = bf
ak:
	af = ca
	I = G
	s = H
b:
	eQ = m.G1
	if eQ != 0 {
		goto al
	}
	ax = t + 28
am:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
	ck = ax
ao:
	fo = m.G1
	if fo == 0 {
		goto ap
	}
	az = ck
aq:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 9) != 0 {
		goto ar
	}
	K = I
as:
	fW = m.G1
	if fW == 0 {
		goto at
	}
	ag = az
au:
	fY = m.G1
	if fY == 0 {
		goto av
	}
	aB = ag
aw:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
	u = K
ay:
	gz = m.G1
	if gz == 0 {
		goto az
	}
	L = aB
	A = q
	v = r
aA:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
	B = p
aC:
	ha = m.G1
	if v != 0 {
		goto aD
	}
	cJ = 1
aE:
	if cJ != 0 {
		goto aF
	}
	am = d
aG:
	ix = m.G1
	if ix == 0 {
		goto aH
	}
	aL = am
	R = L
	S = s
aI:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(e == 14) != 0 {
		goto aJ
	}
	T = aL
aK:
	iC = m.G1
	if iC == 0 {
		goto aL
	}
	aM = c
aM:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(e == 15) != 0 {
		goto aN
	}
aO:
	iG = m.G1
	if iG == 0 {
		goto aP
	}
	cW = aM
aQ:
	cX = cW
	bG = T
	cY = R
	cZ = S
aR:
	iH = m.G1
	if iH == 0 {
		goto aS
	}
	bH = cX
	aN = bG
	aO = cY
	aP = u
	aQ = A
	aR = cZ
	aS = B
	aT = v
h:
	iI = m.G1
	if iI == 0 {
		goto aT
	}
	aU = bH
aU:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(e == 16) != 0 {
		goto aV
	}
aW:
	iM = m.G1
	if iM == 0 {
		goto aX
	}
	c0 = aU
	c1 = aN
	c2 = aO
	c3 = aP
	c4 = aQ
	c5 = aR
	c6 = aS
	c7 = aT
aY:
	iN = m.G1
	if iN == 0 {
		goto aZ
	}
	bI = c0
a0:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(e == 17) != 0 {
		goto a1
	}
a2:
	iS = m.G1
	if iS == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 36
	dc = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(w)))
	de = *(*int32)(unsafe.Add(a, uint32(w)+8))
	df = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(w)+20))
	di = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(w)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = dd
	an = dl
	bJ = de
	aV = df
	bK = dg
	q = dh
	x = di
	p = dk
	r = dj
	goto u
a:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = o
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = l
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 36
	m.StepsLeft = b
	return 0
v:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	e = ds
	goto w
x:
	bL = m.G0
	aW = bL - 32
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+28)) = an
	aX = bL
	t = aW
	goto y
z:
	U = 0
	dv = m.G1
	if dv == 2 {
		goto a4
	}
	y = c
	W = U
	X = U
	bN = U
	bO = U
a5:
	dF = m.G1
	if dF == 2 {
		goto a6
	}
	ao = U
a7:
	dM = m.G1
	if dM == 0 {
		goto a8
	}
	N = bN
	Y = bO
a9:
	dO = m.G1
	if dO == 0 {
		goto ba
	}
	aY = W
	Z = X
	aa = N
bb:
	dQ = m.G1
	if dQ == 0 {
		goto bc
	}
	a0 = aY
bd:
	dR = m.G1
	bS = 0
	if base.B2i32(dR == bS)|base.B2i32(ao == bS) != 0 {
		goto be
	}
bf:
	dT = m.G1
	if dT == 0 {
		goto bg
	}
	bT = a0
bh:
	dU = m.G1
	if dU == 0 {
		goto bi
	}
	ab = bT
	ac = Z
	ad = aa
e:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(ao == 1) != 0 {
		goto bj
	}
bk:
	dZ = m.G1
	if dZ == 0 {
		goto bl
	}
	bW = ab
	bX = ac
	bY = ad
bm:
	d0 = m.G1
	if d0 == 0 {
		goto bn
	}
	a1 = bW
bo:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(ao == 2) != 0 {
		goto bp
	}
bq:
	d5 = m.G1
	if d5 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ef = m.G1
	if ef == 1 {
		f = c
		g = an
		h = aX
		i = aV
		j = q
		k = x
		l = p
		n = r
		o = 0
		goto a
	}
	d = bZ
	goto A
a4:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 20
	dz = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(V)))
	dB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(V)+16))
	y = dA
	W = dB
	X = dE
	bN = dC
	bO = dD
	goto a5
f:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = a5
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = a3
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	bZ = 0
	goto i
a6:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	ao = dL
	goto a7
a8:
	dN = m.G0
	bP = dN - 16
	m.G0 = bP
	N = base.B2i32(y == 0)
	Y = bP
	goto a9
ba:
	if N != 0 {
		ab = W
		ac = X
		ad = N
		goto e
	}
	if y&3 != 0 {
		ab = W
		ac = X
		ad = N
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(y)))
	if dP&31 != 12 {
		ab = W
		ac = X
		ad = N
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(y+16)))
	bR = bQ & -2
	aY = bR
	Z = bQ
	aa = bR
	goto bb
bc:
	ap = aY
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 18085776 {
		bT = ap
		goto bh
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if aZ != 0 {
		ap = aZ
		goto bs
	}
	a0 = aZ
	goto bd
be:
	m.StepsLeft = b - 1
	Fn4019(m, aa, 18085776)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		a2 = a0
		a3 = Z
		a4 = aa
		a5 = 0
		goto f
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	bU = y + 20
	if Z&1 == 0 {
		goto bt
	}
	aq = bU
bu:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(aq+28))))
	if dW&14336 == 6144 {
		bW = aq
		bX = Z
		bY = aa
		goto bm
	}
	m.G0 = Y + 16
	bZ = aq
	goto i
bt:
	dV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aq = dV
	goto bu
bj:
	m.StepsLeft = b - 1
	Fn4020(m, y, 16877298)
	a = m.M
	b = m.StepsLeft
	bV = 1
	dY = m.G1
	if dY == bV {
		a2 = ab
		a3 = ac
		a4 = ad
		a5 = bV
		goto f
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	d1 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	d2 = Fn6057(m, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y))) = d2
	a1 = d1
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn3993(m, a1, 16996176, Y)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		a2 = a1
		a3 = bX
		a4 = bY
		a5 = 2
		goto f
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	ar = b0 & 16384
	F = b0
	goto C
D:
	if ar != 0 {
		as = ar
		goto c
	}
	O = int32(uint32(F)>>11)&7 - 1
	goto E
F:
	switch O {
	case 0:
	case 1:
		a7 = O
		goto J
	default:
		a9 = O
		goto M
	}
	goto G
H:
	m.StepsLeft = b - 1
	ek = Fn8215(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	el = m.G1
	if el == b1 {
		f = c
		g = d
		h = O
		i = F
		j = q
		k = x
		l = p
		n = r
		o = b1
		goto a
	}
	a6 = ek
	goto I
K:
	m.StepsLeft = b - 1
	eo = Fn8232(m, c)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		f = c
		g = d
		h = a7
		i = F
		j = q
		k = x
		l = p
		n = r
		o = 2
		goto a
	}
	a8 = eo
	goto L
N:
	m.StepsLeft = b - 1
	es = Fn8233(m, c)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		f = c
		g = d
		h = a9
		i = F
		j = q
		k = x
		l = p
		n = r
		o = 3
		goto a
	}
	b2 = es
	goto O
P:
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(d+24))))
	at = ev & 511
	goto Q
R:
	if at != 0 {
		af = at
		I = F
		s = x
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	au = base.B2i32(b3 == 2)
	z = b3
	goto S
T:
	if au != 0 {
		aw = au
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[78]))
	ey = base.B2i32(z == b4)
	if z == b4 {
		aw = ey
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[79]))
	b6 = base.B2i32(z == b5)
	if z == b5 {
		aw = b6
		goto d
	}
	ba = b6
	goto U
V:
	m.StepsLeft = b - 1
	eA = Fn8294(m, z, c)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		f = c
		g = d
		h = ba
		i = z
		j = q
		k = x
		l = p
		n = r
		o = 4
		goto a
	}
	av = eA
	goto W
X:
	b7 = eC
	goto Y
Z:
	b8 = d + 28
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	b9 = bb & 49151
	*(*uint16)(unsafe.Add(a, uint32(b8))) = uint16(b9)
	P = int32(uint32(bb)>>11)&7 - 1
	G = bb
	H = b9
	goto aa
ab:
	switch P {
	case 0:
	case 1:
		bd = P
		goto af
	default:
		bf = P
		goto ai
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	eG = Fn8215(m, c)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = c
		g = d
		h = P
		i = G
		j = q
		k = H
		l = p
		n = r
		o = 5
		goto a
	}
	bc = eG
	goto ae
ag:
	m.StepsLeft = b - 1
	eK = Fn8232(m, c)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		f = c
		g = d
		h = bd
		i = G
		j = q
		k = H
		l = p
		n = r
		o = 6
		goto a
	}
	be = eK
	goto ah
aj:
	m.StepsLeft = b - 1
	eO = Fn8233(m, c)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = c
		g = d
		h = bf
		i = G
		j = q
		k = H
		l = p
		n = r
		o = 7
		goto a
	}
	ca = eO
	goto ak
al:
	ax = af
	goto am
an:
	bg = 0
	eS = m.G1
	if eS == 2 {
		goto bv
	}
	ay = ax
	cc = bg
bw:
	eZ = m.G1
	if eZ == 2 {
		goto bx
	}
	cd = bg
by:
	e6 = m.G1
	if e6 == 0 {
		goto bz
	}
	J = cc
	cf = bg
bA:
	e7 = m.G1
	if e7 == 0 {
		goto bB
	}
bC:
	e9 = m.G1
	cg = 0
	if base.B2i32(e9 == cg)|base.B2i32(cd == cg) != 0 {
		goto bD
	}
	bh = J
bE:
	fc = m.G1
	if fc == 0 {
		goto bF
	}
bG:
	ch = bh
bH:
	fd = m.G1
	if fd == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fn = m.G1
	if fn == 1 {
		f = c
		g = d
		h = ax
		i = I
		j = q
		k = s
		l = p
		n = r
		o = 8
		goto a
	}
	ck = cj
	goto ao
bv:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 8
	eW = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(cb)))
	eY = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	ay = eX
	cc = eY
	goto bw
bJ:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ay
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = J
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 8
	cj = 0
	goto j
bx:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	cd = e5
	goto by
bz:
	ce = *(*int32)(unsafe.Add(a, uint32(ay)))
	J = ce
	cf = base.B2i32(ce == 0)
	goto bA
bB:
	if cf != 0 {
		goto k
	}
	if J&3 != 0 {
		goto k
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if e8&31 == 5 {
		ch = J
		goto bH
	}
k:
	goto bC
bD:
	m.StepsLeft = b - 1
	fa = Fn6094(m, J, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		goto bJ
	}
	bh = fa
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bh
	goto bG
bI:
	cj = ch
	goto j
ap:
	fp = *(*int32)(unsafe.Add(a, uint32(t)+28))
	az = fp
	goto aq
ar:
	cl = 0
	fr = m.G1
	if fr == 2 {
		goto bK
	}
	aA = az
	cn = cl
bL:
	fy = m.G1
	if fy != 0 {
		goto bM
	}
	bi = 0
bN:
	fz = m.G1
	fA = m.G1
	if fA == 2 {
		goto bO
	}
	co = cl
bP:
	if base.B2i32(fz == 0)|base.B2i32(co == 0) != 0 {
		goto bQ
	}
	bj = aA
bR:
	fJ = m.G1
	if fJ == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fV = m.G1
	if fV == 1 {
		f = c
		g = d
		h = az
		i = I
		j = q
		k = s
		l = p
		n = r
		o = 9
		goto a
	}
	K = cr
	goto as
bT:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aA
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = bi
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 8
	cr = 0
	goto l
bK:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 8
	fv = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(cm)))
	fx = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	aA = fw
	cn = fx
	goto bL
bM:
	bi = cn
	goto bN
bO:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	co = fG
	goto bP
bQ:
	m.StepsLeft = b - 1
	fH = Fn3568(m, aA)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		goto bT
	}
	bj = fH
	goto bR
bS:
	if bj < 0 {
		bk = bi
		goto m
	}
	cp = bj & 16777215
	fK = *(*int32)(unsafe.Add(a, _consts[9]))
	if fK <= cp {
		bk = 0
		goto m
	}
	fL = *(*int32)(unsafe.Add(a, uint32(cp<<4)+uint32(_consts[10])))
	bk = fL
m:
	cr = bk
	goto l
at:
	fX = *(*int32)(unsafe.Add(a, uint32(K+12)))
	ag = base.B2i32(fX != 1)
	goto au
av:
	if ag != 0 {
		bH = c
		aN = d
		aO = ag
		aP = K
		aQ = q
		aR = s
		aS = p
		aT = r
		goto h
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(K+71))))
	if fZ&1 != 0 {
		bH = c
		aN = d
		aO = ag
		aP = K
		aQ = q
		aR = s
		aS = p
		aT = r
		goto h
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aB = f0
	goto aw
ax:
	cs = 0
	f2 = m.G1
	if f2 == 2 {
		goto bU
	}
	ah = aB
bV:
	f9 = m.G1
	if f9 == 2 {
		goto bW
	}
	ct = cs
bX:
	gg = m.G1
	gh = m.G1
	if gh != 0 {
		goto bY
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	cu = gi & 8
bZ:
	if cu != 0 {
		goto b0
	}
	cv = 1
b1:
	bl = 0
	gj = m.G1
	if base.B2i32(gj == bl)|base.B2i32(ct == bl) != 0 {
		goto b2
	}
	cw = bl
b3:
	if cw != 0 {
		goto b4
	}
	cx = ah
b5:
	gm = m.G1
	if gm == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gy = m.G1
	if gy == 1 {
		f = c
		g = d
		h = aB
		i = K
		j = q
		k = s
		l = p
		n = r
		o = 10
		goto a
	}
	u = cz
	goto ay
bU:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	ah = f8
	goto bV
b7:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = bm
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + cy
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = ah
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + cy
	cz = 0
	goto n
bW:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	ct = gf
	goto bX
bY:
	cu = cs
	goto bZ
b0:
	cv = gg
	goto b1
b2:
	cw = cv
	goto b3
b4:
	bm = 0
	m.StepsLeft = b - 1
	gk = Fn7532(m, bm, ah, bm)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto b7
	}
	cx = gk
	goto b5
b6:
	cz = cx
	goto n
az:
	cA = u + 16
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if gA&32 != 0 {
		goto b8
	}
	cB = cA
b9:
	gC = *(*int32)(unsafe.Add(a, uint32(u+12)))
	gD = *(*int32)(unsafe.Add(a, uint32(t)+28))
	L = gD
	A = cB
	v = gC
	goto aA
b8:
	gB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = gB
	goto b9
aB:
	cC = 0
	gF = m.G1
	if gF == 2 {
		goto ca
	}
	aC = L
	cE = cC
cb:
	gM = m.G1
	if gM != 0 {
		goto cc
	}
	bn = 0
cd:
	gN = m.G1
	gO = m.G1
	if gO == 2 {
		goto ce
	}
	cF = cC
cf:
	if base.B2i32(gN == 0)|base.B2i32(cF == 0) != 0 {
		goto cg
	}
	bo = aC
ch:
	gX = m.G1
	if gX == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g9 = m.G1
	if g9 == 1 {
		f = c
		g = d
		h = L
		i = u
		j = A
		k = s
		l = p
		n = v
		o = 11
		goto a
	}
	B = cI
	goto aC
cj:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = 0
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aC
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = bn
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 8
	cI = 0
	goto o
ca:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 8
	gJ = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(cD)))
	gL = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	aC = gK
	cE = gL
	goto cb
cc:
	bn = cE
	goto cd
ce:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	cF = gU
	goto cf
cg:
	m.StepsLeft = b - 1
	gV = Fn3568(m, aC)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		goto cj
	}
	bo = gV
	goto ch
ci:
	if bo < 0 {
		bp = bn
		goto p
	}
	cG = bo & 16777215
	gY = *(*int32)(unsafe.Add(a, _consts[9]))
	if gY <= cG {
		bp = 0
		goto p
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(cG<<4)+uint32(_consts[10])))
	bp = gZ
p:
	cI = bp
	goto o
aD:
	cJ = ha
	goto aE
aF:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(e == 12) != 0 {
		goto ck
	}
cl:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 13) != 0 {
		goto cm
	}
	bF = d
cn:
	iw = m.G1
	if iw == 0 {
		cX = c
		bG = bF
		cY = L
		cZ = s
		goto aR
	}
	am = bF
	goto aG
ck:
	ai = 0
	hc = m.G1
	if hc == 2 {
		goto co
	}
	ak = 16859634
	Q = ai
	cK = ai
	cL = ai
	bq = ai
cp:
	hm = m.G1
	if hm == 2 {
		goto cq
	}
	aD = ai
cr:
	ht = m.G1
	if ht == 0 {
		goto cs
	}
	br = cK
	E = cL
ct:
	hx = m.G1
	if hx == 0 {
		goto cu
	}
	aE = br
cv:
	hy = m.G1
	cN = 0
	if base.B2i32(hy == cN)|base.B2i32(aD == cN) != 0 {
		goto cw
	}
	aF = aE
cx:
	hB = m.G1
	if hB == 0 {
		goto cy
	}
	aG = bq
cz:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(aD == 1) != 0 {
		goto cA
	}
	bs = Q
cB:
	hG = m.G1
	if hG == 0 {
		goto cC
	}
	bt = ak
	bu = bs
	bv = aF
cD:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(aD == 2) != 0 {
		goto cE
	}
q:
	hM = m.G1
	if hM == 0 {
		goto cF
	}
r:
	hW = m.G1
	if hW == 1 {
		f = c
		g = d
		h = L
		i = u
		j = A
		k = s
		l = B
		n = v
		o = 12
		goto a
	}
	goto cl
co:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 20
	hg = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(aj)))
	hi = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = hh
	Q = hl
	cK = hi
	cL = hj
	bq = hk
	goto cp
g:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = bA
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bw
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = bz
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 20
	goto r
cq:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	aD = hs
	goto cr
cs:
	hu = m.G0
	cM = hu - 16
	m.G0 = cM
	m.StepsLeft = b - 1
	hv = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	br = base.B2i32(hw&-3 == 0)
	E = cM
	goto ct
cu:
	if br != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Q
	aE = E + 8
	goto cv
cw:
	m.StepsLeft = b - 1
	hz = Fn8830(m, aE)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		bw = ak
		bx = Q
		by = aE
		bz = bq
		bA = 0
		goto g
	}
	aF = hz
	goto cx
cy:
	hC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aG = hC
	goto cz
cA:
	m.StepsLeft = b - 1
	hE = Fn4000(m, 0, aF, aG, ak, Q)
	a = m.M
	b = m.StepsLeft
	cO = 1
	hF = m.G1
	if hF == cO {
		bw = ak
		bx = Q
		by = aF
		bz = aG
		bA = cO
		goto g
	}
	bs = hE
	goto cB
cC:
	hH = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bs
	hI = *(*int32)(unsafe.Add(a, _consts[81]))
	bt = hH
	bu = hI
	bv = E + 12
	goto cD
cE:
	cP = 1
	m.StepsLeft = b - 1
	hK = Fn8712(m, bt, bu, cP, bv)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == cP {
		bw = bt
		bx = bu
		by = bv
		bz = aG
		bA = 2
		goto g
	}
	goto q
cF:
	m.G0 = E + 16
	goto r
cm:
	aH = 0
	hY = m.G1
	if hY == 2 {
		goto cG
	}
	aJ = aH
	bB = aH
	bC = B
	cQ = aH
cH:
	h7 = m.G1
	if h7 == 2 {
		goto cI
	}
	cR = aH
cJ:
	ie = m.G1
	if ie == 0 {
		goto cK
	}
	bD = bC
	bE = cQ
cL:
	ii = m.G1
	cS = 0
	if base.B2i32(ii == cS)|base.B2i32(cR == cS) != 0 {
		goto cM
	}
	cT = aJ
cN:
	il = m.G1
	if il == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iv = m.G1
	if iv == 1 {
		f = c
		g = d
		h = L
		i = u
		j = A
		k = s
		l = B
		n = v
		o = 13
		goto a
	}
	bF = cU
	goto cn
cG:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 16
	h2 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	h4 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = h3
	bB = h4
	bC = h5
	cQ = h6
	goto cH
cP:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = 0
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bE
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 16
	cU = 0
	goto s
cI:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	cR = id
	goto cJ
cK:
	ig = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	ih = Fn3564(m, bC)
	a = m.M
	b = m.StepsLeft
	bD = ih
	bE = ig
	goto cL
cM:
	m.StepsLeft = b - 1
	ij = Fn7552(m, bE, aJ, bB, bD)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		goto cP
	}
	cT = ij
	goto cN
cO:
	cU = cT
	goto s
aH:
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(am+28))))
	i2 = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = i2
	aL = base.B2i32(iy&14336 == 2048)
	R = t + 16
	S = am + 8
	goto aI
aJ:
	m.StepsLeft = b - 1
	iA = Fn8299(m, A, v, B, c, S, R, aL)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		f = c
		g = aL
		h = R
		i = u
		j = A
		k = S
		l = B
		n = v
		o = 14
		goto a
	}
	T = iA
	goto aK
aL:
	iD = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aM = iD
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn7578(m, aM, u)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		f = aM
		g = T
		h = R
		i = u
		j = A
		k = S
		l = B
		n = v
		o = 15
		goto a
	}
	goto aO
aP:
	cV = base.B2i32(T == 0)
	if T == 0 {
		c0 = cV
		c1 = T
		c2 = R
		c3 = u
		c4 = A
		c5 = S
		c6 = B
		c7 = v
		goto aY
	}
	cW = cV
	goto aQ
aS:
	m.G0 = t + 32
	m.StepsLeft = b
	return bG
aT:
	iJ = *(*int32)(unsafe.Add(a, _consts[44]))
	aU = iJ
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn3993(m, aU, 16862034, 0)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		f = aU
		g = aN
		h = aO
		i = aP
		j = aQ
		k = aR
		l = aS
		n = aT
		o = 16
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	iO = *(*int32)(unsafe.Add(a, uint32(t)+28))
	*(*int32)(unsafe.Add(a, uint32(t))) = iO
	iP = *(*int32)(unsafe.Add(a, _consts[44]))
	bI = iP
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn3993(m, bI, 16996594, t)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		f = bI
		g = c1
		h = c2
		i = c3
		j = c4
		k = c5
		l = c6
		n = c7
		o = 17
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, bE, bF, bG, bH, bI, u, bJ, bK, bL, bM, bN, d, n, o, p int32
	var aX, bO, bP, bQ, bR, bS, bT, bU, e, bV, bW, aY, b, ai, bX, aZ int32
	var a0, a1, bY, G, a2, aj, H, q, bZ, I, b0, a3, a4, b1, b2, b3 int32
	var b4, b5, J, b6, b7, b8, b9, ak, al, K, a5, ca, cb, cc, cd, ce int32
	var cf, cg, a6, ch, ci, v, am, an, cj, a7, ao, ck, cl, a8, cm, cn int32
	var co, cp, cq, cr, cs, L, ct, cu, cv, a9, cw, ba, cx, w, cy, N int32
	var cz, cA, bb, cB, bc, cC, l, ap, aq, cD, ar, cE, cF, as, bd, be int32
	var at, O, r, cG, P, cH, bf, cI, cJ, cK, cL, cM, au, cN, cO, cP int32
	var x, av, bg, cQ, cR, cS, cT, cU, cV, cW, aw, cX, cY, s, ax, ay int32
	var cZ, bh, c0, c1, az, c2, aA, c3, c4, aB, c5, bi, c6, c7, c8, bj int32
	var bk, c9, da, db, dc, dd, de, aC, df, dg, dh, di, dj, y, dk, Q int32
	var dl, dm, dn, bl, do, R, S, T, dp, dq, dr, j, ds, aD, aE, bm int32
	var dt, aF, z, U, t, du, V, dv, bn, dw, dx, dy, dz, dA, W, dB int32
	var dC, dD, dE, aG, aH, X, bo, dF, dG, dH, dI, dJ, dK, dL, bp, dM int32
	var dN, A, aI, aJ, dO, bq, aK, dP, dQ, br, dR, dS, dT, dU, dV, dW int32
	var dX, Y, dY, dZ, d0, bs, d1, bt, d2, aL, aM, d3, Z, d4, d5, d6 int32
	var bu, d7, aa, ab, ac, d8, d9, ea, k, eb, aN, aO, bv, ec, aP, B int32
	var ad, C, ed, ae, ee, bw, ef, eg, eh, ei, ej, af, ek, el, em, en int32
	var aQ, aR, ag, bx, eo, ep, eq, er, es, et, eu, by, ev, ew, D, aS int32
	var aT, ex, bz, aU, ey, ez, bA, eA, eB, eC, eD, eE, eF, eG, ah, eH int32
	var eI, eJ, bB, eK, bC, eL, aV, bD, eM, aW, eN, eO, eP, eQ, f, g int32
	var h, i, eR, eS, eT, eU, eV, eW, E, eX, eY, eZ int32
	_ = eO
	F = 0
	bE = m.G1
	if bE == 2 {
		goto j
	}
	d = l0
	n = l1
	o = l2
	p = l3
	aX = F
k:
	bO = m.G1
	if bO == 2 {
		goto l
	}
	e = F
m:
	bV = m.G1
	if bV == 0 {
		goto n
	}
	b = aX
	ai = F
o:
	bX = m.G1
	if bX == 0 {
		goto p
	}
	a0 = F
	a1 = ai
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
	aj = d
	H = n
	q = p
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	I = aj
u:
	b0 = m.G1
	a3 = 0
	if base.B2i32(b0 == a3)|base.B2i32(e == a3) != 0 {
		goto v
	}
	ba = I
w:
	cx = m.G1
	if cx == 0 {
		goto a
	}
	w = ba
x:
	cy = m.G1
	if cy == 0 {
		goto y
	}
	N = H
z:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	bc = w
B:
	cC = m.G1
	if cC == 0 {
		goto a
	}
	l = bc
	ap = N
	aq = q
C:
	cD = m.G1
	if cD == 0 {
		goto D
	}
	at = l
	O = ap
	r = aq
E:
	cG = m.G1
	if cG == 0 {
		goto F
	}
	P = at
G:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
I:
	dj = m.G1
	if dj == 0 {
		goto a
	}
	y = P
J:
	dk = m.G1
	if dk == 0 {
		goto K
	}
	Q = O
L:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	bl = y
N:
	do = m.G1
	if do == 0 {
		goto a
	}
	R = bl
	S = Q
	T = r
O:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	j = R
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	z = j
	U = S
	t = T
S:
	du = m.G1
	if du == 0 {
		goto T
	}
	V = U
U:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
	bt = z
W:
	d2 = m.G1
	if d2 == 0 {
		goto a
	}
	aL = bt
	aM = V
X:
	d3 = m.G1
	if d3 == 0 {
		goto Y
	}
	Z = aL
Z:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
	bu = Z
ab:
	d7 = m.G1
	if d7 == 0 {
		goto a
	}
	aa = bu
	ab = aM
	ac = t
ac:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
	k = aa
ae:
	eb = m.G1
	if eb == 0 {
		goto af
	}
	B = k
	ad = ab
	C = ac
ag:
	ed = m.G1
	if ed == 0 {
		goto ah
	}
	ae = ad
ai:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
	bC = B
ak:
	eL = m.G1
	if eL == 0 {
		goto a
	}
	aV = bC
	bD = ae
al:
	eM = m.G1
	if eM == 0 {
		goto am
	}
	aW = aV
an:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 9) != 0 {
		goto ao
	}
a:
	eQ = m.G1
	if eQ == 0 {
		goto ap
	}
aq:
	m.StepsLeft = c
	return
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 20
	bI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = bJ
	n = bK
	o = bL
	p = bM
	aX = bN
	goto k
b:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = i
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = b
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 20
	m.StepsLeft = c
	return
l:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	e = bU
	goto m
n:
	bW = m.G0
	aY = bW - 32
	m.G0 = aY
	b = aY
	ai = base.B2i32(d == 0)
	goto o
p:
	if ai != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = aZ&31 - 1
	a1 = aZ
	goto q
r:
	switch a0 {
	case 0:
		l = d
		ap = n
		aq = p
		goto C
	case 1, 2:
		R = d
		S = n
		T = p
		goto O
	default:
		aa = d
		ab = n
		ac = p
		goto ac
	case 25:
	}
	if a1&127007 != 53274 {
		goto a
	}
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(G)
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	a2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aj = a2
	H = base.B2i32(a2&67108864 == G)
	q = d + 12
	goto s
t:
	if H != 0 {
		w = aj
		goto x
	}
	I = b + 4
	goto u
v:
	a4 = 0
	b1 = m.G1
	if b1 == 2 {
		goto ar
	}
	ak = q
	al = 4670
	K = I
	a5 = a4
as:
	ca = m.G1
	if ca == 2 {
		goto at
	}
	a6 = a4
au:
	ch = m.G1
	if ch == 0 {
		goto av
	}
	am = al
	an = a5
aw:
	cj = m.G1
	a7 = 0
	if base.B2i32(cj == a7)|base.B2i32(a6 == a7) != 0 {
		goto ax
	}
	a8 = K
ay:
	cm = m.G1
	if cm == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cw = m.G1
	if cw == 1 {
		f = I
		g = H
		h = q
		i = 0
		goto b
	}
	ba = a9
	goto w
ar:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 16
	b5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	b7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ak = b6
	al = b7
	K = b8
	a5 = b9
	goto as
aA:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ao
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = an
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	a9 = 0
	goto e
at:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	a6 = cg
	goto au
av:
	ci = m.G0
	v = ci - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = al
	am = v + 8
	an = v
	goto aw
ax:
	ao = 0
	m.StepsLeft = c - 1
	ck = Fn7479(m, ak, 4158, ao, am, ao)
	a = m.M
	c = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto aA
	}
	a8 = ck
	goto ay
az:
	m.G0 = an + 16
	a9 = a8
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	N = b + 4
	goto z
A:
	m.StepsLeft = c - 1
	cA = Fn7412(m, w, 4671, N)
	a = m.M
	c = m.StepsLeft
	bb = 1
	cB = m.G1
	if cB == bb {
		f = w
		g = N
		h = q
		i = bb
		goto b
	}
	bc = cA
	goto B
D:
	ar = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(ar)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l+11))))
	if cE&96 != 0 {
		goto aB
	}
	as = l
aC:
	if as != 0 {
		goto aD
	}
	bd = 0
aE:
	be = *(*int32)(unsafe.Add(a, uint32(l+8)))
	at = be
	O = base.B2i32(be&67108864 == 0)
	r = bd
	goto E
aB:
	cF = *(*int32)(unsafe.Add(a, uint32(l+12)))
	as = cF
	goto aC
aD:
	bd = as + 12
	goto aE
F:
	if O != 0 {
		y = at
		goto J
	}
	P = b + 4
	goto G
H:
	bf = 0
	cI = m.G1
	if cI == 2 {
		goto aF
	}
	x = r
	av = 4670
	bg = bf
aG:
	cQ = m.G1
	if cQ == 2 {
		goto aH
	}
	aw = bf
aI:
	cX = m.G1
	if cX == 0 {
		goto aJ
	}
	ax = av
	ay = bg
aK:
	cZ = m.G1
	bh = 0
	if base.B2i32(cZ == bh)|base.B2i32(aw == bh) != 0 {
		goto aL
	}
	az = x
aM:
	c2 = m.G1
	if c2 != 0 {
		goto aN
	}
	aA = base.B2i32(az == 0)
aO:
	c3 = m.G1
	if c3 == 0 {
		goto aP
	}
	aB = aA
aQ:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(aw == 1) != 0 {
		goto aR
	}
aS:
	c7 = m.G1
	if c7 == 0 {
		goto aT
	}
aU:
	c8 = m.G1
	if c8 == 0 {
		goto aV
	}
f:
	di = m.G1
	if di == 1 {
		f = P
		g = O
		h = r
		i = 2
		goto b
	}
	goto I
aF:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(au)))
	cO = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(au)+8))
	x = cN
	av = cO
	bg = cP
	goto aG
g:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = bk
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bj
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ay
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	goto f
aH:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aw = cW
	goto aI
aJ:
	cY = m.G0
	s = cY - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = x
	ax = s + 4
	ay = s
	goto aK
aL:
	m.StepsLeft = c - 1
	c0 = Fn7482(m, x, 2616, ax)
	a = m.M
	c = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		bj = x
		bk = 0
		goto g
	}
	az = c0
	goto aM
aN:
	aA = az
	goto aO
aP:
	if aA != 0 {
		goto aU
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[42]))
	aB = c4
	goto aQ
aR:
	m.StepsLeft = c - 1
	Fn3993(m, aB, 16841846, 0)
	a = m.M
	c = m.StepsLeft
	bi = 1
	c6 = m.G1
	if c6 == bi {
		bj = aB
		bk = bi
		goto g
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.G0 = ay + 16
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	Q = b + 4
	goto L
M:
	m.StepsLeft = c - 1
	dm = Fn7412(m, y, 4671, Q)
	a = m.M
	c = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		f = y
		g = Q
		h = r
		i = 3
		goto b
	}
	bl = dm
	goto N
P:
	m.StepsLeft = c - 1
	dq = Fn8478(m, R)
	a = m.M
	c = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		f = R
		g = S
		h = T
		i = 4
		goto b
	}
	j = dq
	goto Q
R:
	if j == 0 {
		goto a
	}
	aD = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(aD)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j&3 != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if aE&31 != 26 {
		goto c
	}
	if aE&127002 == 53274 {
		goto c
	}
	if aE&131072 != 0 {
		goto aW
	}
	bm = 1610612736
aX:
	aF = bm
aY:
	z = j + 12
	U = base.B2i32(aF&67108864 == 0)
	t = aF
	goto S
c:
	dt = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aF = dt
	goto aY
aW:
	bm = 1879048193
	goto aX
T:
	if U != 0 {
		aL = z
		aM = U
		goto X
	}
	V = b + 4
	goto U
V:
	bn = 0
	dw = m.G1
	if dw == 2 {
		goto aZ
	}
	aG = z
	aH = 4670
	X = V
	bo = bn
a0:
	dF = m.G1
	if dF == 2 {
		goto a1
	}
	bp = bn
a2:
	dM = m.G1
	if dM == 0 {
		goto a3
	}
	aI = aH
	aJ = bo
a4:
	dO = m.G1
	bq = 0
	if base.B2i32(dO == bq)|base.B2i32(bp == bq) != 0 {
		goto a5
	}
	br = X
a6:
	dR = m.G1
	if dR == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d1 = m.G1
	if d1 == 1 {
		f = z
		g = V
		h = t
		i = 5
		goto b
	}
	bt = bs
	goto W
aZ:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 16
	dA = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(W)))
	dC = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aG = dB
	aH = dC
	X = dD
	bo = dE
	goto a0
a8:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = aK
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aJ
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	bs = 0
	goto h
a1:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bp = dL
	goto a2
a3:
	dN = m.G0
	A = dN - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aH
	aI = A + 8
	aJ = A
	goto a4
a5:
	aK = 0
	m.StepsLeft = c - 1
	dP = Fn7479(m, aG, 4158, aK, aI, aK)
	a = m.M
	c = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto a8
	}
	br = dP
	goto a6
a7:
	m.G0 = aJ + 16
	bs = br
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	Z = b + 4
	goto Z
aa:
	m.StepsLeft = c - 1
	d5 = Fn7412(m, t, 4671, Z)
	a = m.M
	c = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		f = Z
		g = aM
		h = t
		i = 6
		goto b
	}
	bu = d5
	goto ab
ad:
	m.StepsLeft = c - 1
	d9 = Fn8478(m, aa)
	a = m.M
	c = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		f = aa
		g = ab
		h = ac
		i = 7
		goto b
	}
	k = d9
	goto ae
af:
	if k == 0 {
		goto a
	}
	aN = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(aN)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if k&3 != 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if aO&31 != 26 {
		goto d
	}
	if aO&127002 == 53274 {
		goto d
	}
	if aO&131072 != 0 {
		goto a9
	}
	bv = 1610612736
ba:
	aP = bv
bb:
	B = k + 12
	ad = base.B2i32(aP&67108864 == 0)
	C = aP
	goto ag
d:
	ec = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aP = ec
	goto bb
a9:
	bv = 1879048193
	goto ba
ah:
	if ad != 0 {
		aV = B
		bD = ad
		goto al
	}
	ae = b + 4
	goto ai
aj:
	bw = 0
	ef = m.G1
	if ef == 2 {
		goto bc
	}
	aQ = B
	aR = 4670
	ag = ae
	bx = bw
bd:
	eo = m.G1
	if eo == 2 {
		goto be
	}
	by = bw
bf:
	ev = m.G1
	if ev == 0 {
		goto bg
	}
	aS = aR
	aT = bx
bh:
	ex = m.G1
	bz = 0
	if base.B2i32(ex == bz)|base.B2i32(by == bz) != 0 {
		goto bi
	}
	bA = ag
bj:
	eA = m.G1
	if eA == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eK = m.G1
	if eK == 1 {
		f = B
		g = ae
		h = C
		i = 8
		goto b
	}
	bC = bB
	goto ak
bc:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 16
	ej = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(af)))
	el = *(*int32)(unsafe.Add(a, uint32(af)+4))
	em = *(*int32)(unsafe.Add(a, uint32(af)+8))
	en = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aQ = ek
	aR = el
	ag = em
	bx = en
	goto bd
bl:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = aU
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aT
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 16
	bB = 0
	goto i
be:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	by = eu
	goto bf
bg:
	ew = m.G0
	D = ew - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aR
	aS = D + 8
	aT = D
	goto bh
bi:
	aU = 0
	m.StepsLeft = c - 1
	ey = Fn7479(m, aQ, 4158, aU, aS, aU)
	a = m.M
	c = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto bl
	}
	bA = ey
	goto bj
bk:
	m.G0 = aT + 16
	bB = bA
	goto i
am:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	aW = b + 4
	goto an
ao:
	m.StepsLeft = c - 1
	eO = Fn7412(m, C, 4671, aW)
	a = m.M
	c = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = aW
		g = bD
		h = C
		i = 9
		goto b
	}
	goto a
ap:
	m.G0 = b + 32
	goto aq
}
func Fn8543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, eX, eY, eZ, e0, e1, w, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var as, cq, cr, cs, ct, cu, cv, cw, cx, fb, fc, fd, fe, ff, fg, fh int32
	var e, fi, fj, cy, bD, z, fk, cz, u, G, Z, at, cA, f, d, c int32
	var fl, au, fm, cB, fn, fo, bE, fp, g, fq, cC, cD, cE, fr, cF, fs int32
	var A, r, ft, fu, cG, fv, H, fw, av, fx, cH, fy, aw, cI, ax, bF int32
	var fz, ay, fA, fB, fC, fD, fE, az, fF, fG, fH, fI, B, N, aa, cJ int32
	var fJ, fK, fL, fM, fN, fO, fP, bG, fQ, O, fR, fS, cK, cL, cM, aA int32
	var aB, fT, bH, cN, fU, cO, fV, fW, fX, cP, fY, cQ, aC, aD, fZ, f0 int32
	var bI, f1, cR, f2, f3, cS, cT, cU, cV, f4, f5, f6, f7, f8, f9, aE int32
	var ga, gb, gc, cW, gd, v, ge, gf, aF, gg, aG, gh, gi, gj, gk, gl int32
	var aH, gm, gn, gp, gq, C, P, ab, cX, gr, gs, gt, gu, gv, gw, gx int32
	var bJ, gy, Q, gz, gA, cY, cZ, c0, aI, aJ, gB, bK, c1, gC, c2, gD int32
	var gE, gF, c3, gG, c4, aK, aL, gH, gI, bL, gJ, c5, gK, gL, c6, c7 int32
	var c8, c9, gM, gN, gO, gP, gQ, gR, aM, gS, gT, gU, da, gV, D, gW int32
	var gX, gY, R, gZ, g0, aN, g1, ac, g2, g3, g4, g5, g6, ad, g7, g8 int32
	var g9, ha, E, ae, db, dc, hb, hc, hd, he, hf, hg, hh, bM, hi, hj int32
	var bN, dd, bO, S, bP, hk, hl, de, df, dg, aO, aP, hm, bQ, dh, hn int32
	var di, ho, hp, hq, dj, hr, dk, dl, aQ, aR, hs, dm, ht, hu, dn, do int32
	var dp, hv, hw, hx, hy, hz, hA, af, hB, hC, hD, dq, hE, aS, hF, hG int32
	var hH, dr, aT, I, T, hI, ds, aU, hJ, dt, hK, hL, hM, hN, hO, du int32
	var hP, hQ, aV, dv, hR, hS, hT, hU, hV, hW, hX, dw, hY, hZ, aW, aX int32
	var h0, dx, h1, h2, dy, h3, h4, h5, h6, h7, h8, h9, dz, ia, ib, ic int32
	var dA, id, bR, ie, aY, ig, bS, ih, ii, ij, ik, il, bT, im, in, io int32
	var ag, dB, dC, ip, iq, ir, is, it, iu, iv, dD, iw, dE, ix, aZ, a0 int32
	var iy, dF, bU, iz, iA, J, iB, bV, dG, iC, dH, dI, iD, iE, iF, iG int32
	var iH, iI, bW, iJ, iK, iL, dJ, iM, a1, iN, dK, iO, iP, iQ, iR, iS int32
	var dL, iT, iU, a2, dM, iV, iW, iX, iY, iZ, i0, i1, dN, i2, i3, a3 int32
	var a4, i4, dO, i5, i6, dP, i7, i8, i9, ja, jb, jc, jd, dQ, je, jf int32
	var jg, dR, jh, bX, ji, a5, bY, bZ, jj, dS, jk, dT, dU, a6, ah, F int32
	var s, jl, jm, ai, dV, jn, U, jo, jp, jq, jr, js, aj, jt, ju, jv int32
	var jw, jx, dW, dX, dY, b0, a7, jy, jz, jA, jB, jC, jD, jE, a8, jF int32
	var jG, dZ, jH, jI, ak, a9, ba, jJ, d0, jK, d1, jL, jM, b1, jN, bb int32
	var jO, d2, bc, jP, jQ, d3, jR, al, jS, d4, d5, b2, b3, jT, jU, jV int32
	var d6, jW, d7, jX, b4, b5, b6, b7, jY, jZ, j0, j1, j2, j3, am, j4 int32
	var j5, j6, d8, j7, b8, j8, d9, j9, ea, bd, V, ka, eb, be, kb, ec int32
	var kc, kd, ke, kf, kg, ed, kh, ki, bf, ee, kj, kk, kl, km, kn, ko int32
	var kp, ef, kq, kr, bg, bh, ks, eg, kt, ku, eh, kv, kw, kx, ky, kz int32
	var kA, kB, ei, kC, kD, kE, ej, kF, b9, kG, bi, kH, ca, kI, kJ, kK int32
	var kL, kM, cb, kN, kO, kP, an, ek, el, kQ, kR, kS, kT, kU, kV, kW int32
	var em, kX, en, kY, bj, bk, kZ, eo, cc, k0, k1, K, k2, cd, ep, k3 int32
	var eq, er, k4, k5, k6, k7, k8, k9, ce, la, lb, lc, es, ld, bl, le int32
	var et, lf, lg, lh, li, lj, eu, lk, ll, bm, ev, lm, ln, lo, lp, lq int32
	var lr, ls, ew, lt, lu, bn, bo, lv, ex, lw, lx, ey, ly, lz, lA, lB int32
	var lC, lD, lE, ez, lF, lG, lH, eA, lI, cf, lJ, t, bp, bq, ao, lK int32
	var lL, cg, lM, eB, ch, eC, br, ci, lN, cj, lO, lP, lQ, lR, lS, eD int32
	var lT, lU, eE, eF, lV, lW, lX, lY, lZ, l4, l5, eG, l6, l7, eH, l8 int32
	var bs, bt, l9, ma, eI, bu, mb, eJ, mc, md, eK, ck, me, mf, mg, mh int32
	var mi, mj, mk, eL, ml, mm, mn, eM, mo, x, mp, mq, eN, mr, eO, W int32
	var bv, ms, cl, mt, mu, bw, ap, aq, mv, mw, mx, eP, my, mz, eQ, bx int32
	var X, by, eR, mA, eS, cm, cn, co, bz, mB, cp, eT, eU, bA, mC, eV int32
	var Y, mD, h, i, j, k, l, n, o, p, q, mE, mF, mG, mH, mI int32
	var mJ, y, mK, mL, mM int32
	var mN, mO, mP, ar, mQ, bB, mR, bC, eW int64
	L = 0
	eX = m.G1
	if eX == 2 {
		goto C
	}
	as = l0
	cq = l1
	cr = l2
	cs = l3
	ct = L
	cu = L
	cv = L
	cw = L
	cx = L
D:
	fb = m.G1
	if fb == 2 {
		goto E
	}
	e = L
F:
	fi = m.G1
	if fi == 0 {
		goto G
	}
	bD = ct
	z = cv
H:
	fk = m.G1
	if bD != 0 {
		goto I
	}
	cz = 1
J:
	if cz == 0 {
		bA = as
		goto c
	}
	u = as
	G = cq
	Z = cr
	at = cs
	cA = bD
	f = cu
	d = cw
	c = cx
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = m.G1
	if fl != 0 {
		goto L
	}
	au = z + 12
M:
	fm = m.G1
	cB = 0
	if base.B2i32(fm == cB)|base.B2i32(e == cB) != 0 {
		goto N
	}
	bE = au
O:
	fp = m.G1
	if fp != 0 {
		goto P
	}
	g = base.B2i32(bE == 0)
Q:
	fq = m.G1
	if fq == 0 {
		goto R
	}
	A = Z
	r = at
S:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(e == 1) != 0 {
		goto T
	}
	H = u
U:
	fw = m.G1
	if fw != 0 {
		goto V
	}
	av = base.B2i32(H == 0)
W:
	fx = m.G1
	if fx == 0 {
		goto X
	}
	ax = H
	bF = av
Y:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 2) != 0 {
		goto Z
	}
	v = ax
aa:
	ge = m.G1
	if ge == 0 {
		goto ab
	}
	aF = bF
ac:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(e == 3) != 0 {
		goto ad
	}
	D = aF
ae:
	gW = m.G1
	if gW == 0 {
		goto af
	}
	R = A
ag:
	gZ = m.G1
	if gZ == 0 {
		goto ah
	}
	aN = D
ai:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(e == 4) != 0 {
		goto aj
	}
	aS = aN
ak:
	hF = m.G1
	if hF == 0 {
		goto al
	}
	aT = v
	I = aS
	T = R
am:
	hI = m.G1
	if hI == 0 {
		goto an
	}
	aU = aT
ao:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(e == 5) != 0 {
		goto ap
	}
	bR = aU
aq:
	ie = m.G1
	if ie == 0 {
		Y = bR
		goto b
	}
	aY = bR
ar:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 6) != 0 {
		goto as
	}
	a1 = aY
at:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(e == 7) != 0 {
		goto au
	}
	bX = a1
av:
	ji = m.G1
	if ji == 0 {
		Y = bX
		goto b
	}
	a5 = bX
	bY = I
	bZ = T
j:
	jj = m.G1
	if jj == 0 {
		goto aw
	}
	dT = a5
	dU = r
ax:
	a6 = dT
	ah = bY
	F = bZ
	s = dU
d:
	jl = m.G1
	jm = m.G1
	if jm != 0 {
		goto ay
	}
	ai = base.B2i32(s != 2)
az:
	if ai != 0 {
		goto aA
	}
	dV = 1
aB:
	if dV != 0 {
		goto aC
	}
	d9 = ai
aD:
	j9 = m.G1
	if j9 == 0 {
		goto aE
	}
	bd = d9
	V = ah
aF:
	ka = m.G1
	if ka == 0 {
		goto aG
	}
	be = bd
aH:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(e == 9) != 0 {
		goto aI
	}
	b9 = be
aJ:
	kG = m.G1
	if kG == 0 {
		Y = b9
		goto b
	}
	bi = b9
aK:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(e == 10) != 0 {
		goto aL
	}
	bl = bi
aM:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(e == 11) != 0 {
		goto aN
	}
	cf = bl
aO:
	lJ = m.G1
	if lJ == 0 {
		Y = cf
		goto b
	}
	t = cf
	bp = V
	bq = F
	ao = s
aP:
	lK = m.G1
	if lK == 0 {
		goto aQ
	}
	cg = g
aR:
	lM = m.G1
	if lM == 0 {
		goto aS
	}
	br = cg
	ci = f
aT:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(e == 12) != 0 {
		goto aU
	}
	x = ci
aV:
	mp = m.G1
	if mp == 0 {
		goto aW
	}
	W = d
	bv = c
aX:
	ms = m.G1
	if ms == 0 {
		goto aY
	}
	bw = br
	ap = x
	aq = bv
aZ:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(e == 13) != 0 {
		goto a0
	}
	eP = bw
a1:
	my = m.G1
	if my == 0 {
		goto a2
	}
	eQ = W
a3:
	bx = ap
	X = eQ
	by = aq
e:
	if X != 0 {
		goto a4
	}
	eR = t + 16
a5:
	mA = m.G1
	if mA != 0 {
		goto a6
	}
	eS = eR
a7:
	cm = bx
	cn = X
	co = by
	bz = eS
k:
	mB = m.G1
	if mB == 0 {
		goto a8
	}
	eU = bz
a9:
	bA = eU
c:
	mC = m.G1
	if mC != 0 {
		goto ba
	}
	eV = 2
bb:
	Y = eV
b:
	mD = m.G1
	if mD == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 36
	e1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	e3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	e7 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	e8 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	e9 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	fa = *(*int32)(unsafe.Add(a, uint32(w)+4))
	as = e2
	cq = fa
	cr = e3
	cs = e4
	ct = e5
	cu = e6
	cv = e7
	cw = e8
	cx = e9
	goto D
a:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = q
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = p
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 36
	m.StepsLeft = b
	return 0
E:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	e = fh
	goto F
G:
	fj = m.G0
	cy = fj - 32
	m.G0 = cy
	bD = base.B2i32(as&-3 == 0)
	z = cy
	goto H
I:
	cz = fk
	goto J
L:
	au = cA
	goto M
N:
	m.StepsLeft = b - 1
	fn = Fn8548(m, u, G, au)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		h = u
		i = G
		j = Z
		k = at
		l = au
		n = f
		o = d
		p = c
		q = 0
		goto a
	}
	bE = fn
	goto O
P:
	g = bE
	goto Q
R:
	if g != 0 {
		t = u
		bp = G
		bq = Z
		ao = at
		goto aP
	}
	cC = 0
	cD = base.B2i32(Z == cC)
	if cD == cC {
		goto bd
	}
	cF = cD
be:
	fs = *(*int32)(unsafe.Add(a, uint32(z)+24))
	A = cF
	r = fs
	goto S
bd:
	cE = *(*int32)(unsafe.Add(a, _consts[82]))
	fr = base.B2i32(cE == u)
	if cE == u {
		bA = u
		goto c
	}
	cF = fr
	goto be
T:
	m.StepsLeft = b - 1
	fu = Fn8522(m, u, G)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fv = m.G1
	if fv == cG {
		h = u
		i = G
		j = A
		k = r
		l = g
		n = f
		o = d
		p = c
		q = cG
		goto a
	}
	H = fu
	goto U
V:
	av = G
	goto W
X:
	if av != 0 {
		a6 = H
		ah = av
		F = A
		s = r
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(H+8)))
	fy = base.B2i32(cH != 10)
	if cH != 10 {
		a6 = H
		ah = fy
		F = A
		s = r
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(H+12)))
	cI = base.B2i32(aw == 0)
	if aw == 0 {
		a6 = aw
		ah = cI
		F = A
		s = r
		goto d
	}
	ax = aw
	bF = cI
	goto Y
Z:
	ay = 0
	fA = m.G1
	if fA == 2 {
		goto bf
	}
	B = ax
	N = 18088648
	aa = ay
	cJ = ay
bg:
	fJ = m.G1
	if fJ == 2 {
		goto bh
	}
	bG = ay
bi:
	fQ = m.G1
	if fQ != 0 {
		goto bj
	}
	O = base.B2i32(B == 0)
bk:
	fR = m.G1
	if fR == 0 {
		goto bl
	}
	cM = ay
	aA = aa
	aB = O
bm:
	fT = m.G1
	if fT == 0 {
		goto bn
	}
bo:
	fU = m.G1
	cO = 0
	if base.B2i32(fU == cO)|base.B2i32(bG == cO) != 0 {
		goto bp
	}
bq:
	fW = m.G1
	if fW == 0 {
		goto br
	}
bs:
	fX = m.G1
	if fX == 0 {
		goto bt
	}
	aC = aA
	aD = aB
f:
	fZ = m.G1
	if fZ == 0 {
		goto bu
	}
	bI = N
bv:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(bG == 1) != 0 {
		goto bw
	}
bx:
	f3 = m.G1
	if f3 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gd = m.G1
	if gd == 1 {
		h = ax
		i = bF
		j = A
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 2
		goto a
	}
	v = cW
	goto aa
bf:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 16
	fE = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(az)))
	fG = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(az)+12))
	B = fF
	N = fG
	aa = fI
	cJ = fH
	goto bg
m:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = cV
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = B
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cT
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	cW = 0
	goto l
bh:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	bG = fP
	goto bi
bj:
	O = cJ
	goto bk
bl:
	if O != 0 {
		aC = aa
		aD = O
		goto f
	}
	if B&3 != 0 {
		aC = aa
		aD = O
		goto f
	}
	fS = *(*int32)(unsafe.Add(a, uint32(B)))
	if fS&31 != 12 {
		aC = aa
		aD = O
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(B+16)))
	cL = cK & -2
	cM = cL
	aA = cK
	aB = cL
	goto bm
bn:
	bH = cM
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == bH {
		goto bs
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bH+52)))
	if cN != 0 {
		bH = cN
		goto bz
	}
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn4019(m, aB, N)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		cS = N
		cT = aA
		cU = aB
		cV = 0
		goto m
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	cP = B + 20
	if aA&1 != 0 {
		goto bA
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = fY
bB:
	cW = cQ
	goto l
bA:
	cQ = cP
	goto bB
bu:
	f0 = *(*int32)(unsafe.Add(a, uint32(N)))
	bI = f0
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn4020(m, B, bI)
	a = m.M
	b = m.StepsLeft
	cR = 1
	f2 = m.G1
	if f2 == cR {
		cS = bI
		cT = aC
		cU = aD
		cV = cR
		goto m
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	gf = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aF = gf
	goto ac
ad:
	aG = 0
	gh = m.G1
	if gh == 2 {
		goto bC
	}
	C = aF
	P = 18088712
	ab = aG
	cX = aG
bD:
	gr = m.G1
	if gr == 2 {
		goto bE
	}
	bJ = aG
bF:
	gy = m.G1
	if gy != 0 {
		goto bG
	}
	Q = base.B2i32(C == 0)
bH:
	gz = m.G1
	if gz == 0 {
		goto bI
	}
	c0 = aG
	aI = ab
	aJ = Q
bJ:
	gB = m.G1
	if gB == 0 {
		goto bK
	}
bL:
	gC = m.G1
	c2 = 0
	if base.B2i32(gC == c2)|base.B2i32(bJ == c2) != 0 {
		goto bM
	}
bN:
	gE = m.G1
	if gE == 0 {
		goto bO
	}
bP:
	gF = m.G1
	if gF == 0 {
		goto bQ
	}
	aK = aI
	aL = aJ
g:
	gH = m.G1
	if gH == 0 {
		goto bR
	}
	bL = P
bS:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(bJ == 1) != 0 {
		goto bT
	}
bU:
	gL = m.G1
	if gL == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gV = m.G1
	if gV == 1 {
		h = v
		i = aF
		j = A
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 3
		goto a
	}
	D = da
	goto ae
bC:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 16
	gl = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(aH)))
	gn = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	C = gm
	P = gn
	ab = gq
	cX = gp
	goto bD
o:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = c9
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = C
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = c7
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 16
	da = 0
	goto n
bE:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	bJ = gx
	goto bF
bG:
	Q = cX
	goto bH
bI:
	if Q != 0 {
		aK = ab
		aL = Q
		goto g
	}
	if C&3 != 0 {
		aK = ab
		aL = Q
		goto g
	}
	gA = *(*int32)(unsafe.Add(a, uint32(C)))
	if gA&31 != 12 {
		aK = ab
		aL = Q
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(C+16)))
	cZ = cY & -2
	c0 = cZ
	aI = cY
	aJ = cZ
	goto bJ
bK:
	bK = c0
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == bK {
		goto bP
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bK+52)))
	if c1 != 0 {
		bK = c1
		goto bW
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn4019(m, aJ, P)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		c6 = P
		c7 = aI
		c8 = aJ
		c9 = 0
		goto o
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	c3 = C + 20
	if aI&1 != 0 {
		goto bX
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = gG
bY:
	da = c4
	goto n
bX:
	c4 = c3
	goto bY
bR:
	gI = *(*int32)(unsafe.Add(a, uint32(P)))
	bL = gI
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn4020(m, C, bL)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	gK = m.G1
	if gK == c5 {
		c6 = bL
		c7 = aK
		c8 = aL
		c9 = c5
		goto o
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if D == 0 {
		goto p
	}
	mN = *(*int64)(unsafe.Add(a, uint32(D+8)))
	gX = *(*int32)(unsafe.Add(a, _consts[56]))
	mO = *(*int64)(unsafe.Add(a, uint32(gX+192)))
	if mN == mO {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(D+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 2
p:
	gY = *(*int32)(unsafe.Add(a, uint32(v+28)))
	R = base.B2i32(gY == 10)
	goto ag
ah:
	if R != 0 {
		a5 = v
		bY = D
		bZ = R
		goto j
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aN = g0
	goto ai
aj:
	ac = 0
	g2 = m.G1
	if g2 == 2 {
		goto bZ
	}
	E = aN
	ae = ac
	db = ac
	dc = ac
	ar = 0
b0:
	hb = m.G1
	if hb == 2 {
		goto b1
	}
	bM = ac
b2:
	hi = m.G1
	if hi == 0 {
		goto b3
	}
	bO = ac
	S = db
	bP = dc
b4:
	hk = m.G1
	if hk == 0 {
		goto b5
	}
	dg = bO
	aO = ae
	aP = S
	bB = ar
b6:
	hm = m.G1
	if hm == 0 {
		goto b7
	}
b8:
	hn = m.G1
	di = 0
	if base.B2i32(hn == di)|base.B2i32(bM == di) != 0 {
		goto b9
	}
ca:
	hp = m.G1
	if hp == 0 {
		goto cb
	}
cc:
	hq = m.G1
	if hq == 0 {
		goto cd
	}
	aQ = aO
	aR = aP
	bC = bB
h:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(bM == 1) != 0 {
		goto ce
	}
cf:
	hu = m.G1
	if hu == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hE = m.G1
	if hE == 1 {
		h = v
		i = aN
		j = R
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 4
		goto a
	}
	aS = dq
	goto ak
bZ:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 24
	g6 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	g8 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	mP = *(*int64)(unsafe.Add(a, uint32(ad)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	E = g7
	ae = ha
	db = g8
	dc = g9
	ar = mP
	goto b0
r:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = dp
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(af)+12)) = eW
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = dn
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 24
	dq = 0
	goto q
b1:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	bM = hh
	goto b2
b3:
	hj = m.G0
	bN = hj - 16
	m.G0 = bN
	dd = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dd
	bO = dd
	S = base.B2i32(E == 0)
	bP = bN
	goto b4
b5:
	if S != 0 {
		aQ = ae
		aR = S
		bC = ar
		goto h
	}
	if E&3 != 0 {
		aQ = ae
		aR = S
		bC = ar
		goto h
	}
	hl = *(*int32)(unsafe.Add(a, uint32(E)))
	if hl&31 != 12 {
		aQ = ae
		aR = S
		bC = ar
		goto h
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(bO+32)))
	de = *(*int32)(unsafe.Add(a, uint32(E+16)))
	df = de & -2
	dg = df
	aO = de
	aP = df
	bB = mQ
	goto b6
b7:
	bQ = dg
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bQ == 18084512 {
		goto cc
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bQ+52)))
	if dh != 0 {
		bQ = dh
		goto ch
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn4019(m, aP, 18084512)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		dn = aO
		do = aP
		eW = bB
		dp = 0
		goto r
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	dj = E + 20
	if aO&1 != 0 {
		goto ci
	}
	hr = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = hr
cj:
	mR = *(*int64)(unsafe.Add(a, uint32(dk)))
	m.G0 = bP + 16
	if bB == mR {
		goto ck
	}
	dl = 0
cl:
	dq = dl
	goto q
ci:
	dk = dj
	goto cj
ck:
	dl = 6
	goto cl
ce:
	m.StepsLeft = b - 1
	Fn4020(m, E, 16782526)
	a = m.M
	b = m.StepsLeft
	dm = 1
	ht = m.G1
	if ht == dm {
		dn = aQ
		do = aR
		eW = bC
		dp = dm
		goto r
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	hG = base.B2i32(aS&-3 == 0)
	if aS&-3 == 0 {
		a5 = v
		bY = hG
		bZ = R
		goto j
	}
	hH = *(*int32)(unsafe.Add(a, uint32(v+36)))
	dr = *(*int32)(unsafe.Add(a, uint32(v+40)))
	aT = dr
	I = hH
	T = base.B2i32(dr+1073741824 < 0)
	goto am
an:
	if T != 0 {
		aY = aT
		goto ar
	}
	ds = 1
	aU = aT<<(uint(ds)%32) | ds
	goto ao
ap:
	dt = 0
	hK = m.G1
	if hK == 2 {
		goto cm
	}
	aV = aU
	dv = dt
cn:
	hR = m.G1
	if hR == 2 {
		goto co
	}
	dw = dt
cp:
	hY = m.G1
	if hY == 0 {
		goto cq
	}
	aX = dv
cr:
	h0 = m.G1
	dx = 0
	if base.B2i32(h0 == dx)|base.B2i32(dw == dx) != 0 {
		goto cs
	}
	dy = aV
ct:
	h3 = m.G1
	if h3 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	id = m.G1
	if id == 1 {
		h = aU
		i = I
		j = T
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 5
		goto a
	}
	bR = dA
	goto aq
cm:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 8
	hO = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(du)))
	hQ = *(*int32)(unsafe.Add(a, uint32(du)+4))
	aV = hP
	dv = hQ
	goto cn
cv:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = 0
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aV
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = aX
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 8
	dA = 0
	goto s
co:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	dw = hX
	goto cp
cq:
	hZ = m.G0
	aW = hZ - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = I
	aX = aW
	goto cr
cs:
	m.StepsLeft = b - 1
	h1 = Fn3065(m, 2, aX)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto cv
	}
	dy = h1
	goto ct
cu:
	m.G0 = aX + 16
	dA = dy
	goto s
as:
	bS = 0
	ih = m.G1
	if ih == 2 {
		goto cw
	}
	ag = aY
	dB = bS
	dC = bS
cx:
	ip = m.G1
	if ip == 2 {
		goto cy
	}
	dD = bS
cz:
	iw = m.G1
	if iw == 0 {
		goto cA
	}
	aZ = dB
	a0 = dC
cB:
	iy = m.G1
	dF = 0
	if base.B2i32(iy == dF)|base.B2i32(dD == dF) != 0 {
		goto cC
	}
	J = aZ
cD:
	iB = m.G1
	if iB == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iM = m.G1
	if iM == 1 {
		h = aY
		i = I
		j = T
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 6
		goto a
	}
	a1 = dJ
	goto at
cw:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 12
	il = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(bT)))
	in = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	io = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	ag = im
	dB = in
	dC = io
	goto cx
cF:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = 0
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ag
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = a0
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 12
	dJ = 0
	goto t
cy:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	dD = iv
	goto cz
cA:
	dE = ag >> 31
	ix = *(*int32)(unsafe.Add(a, _consts[65]))
	aZ = ix
	a0 = dE ^ ag - dE
	goto cB
cC:
	bU = 1
	m.StepsLeft = b - 1
	iz = Fn3252(m, aZ, bU, bU)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == bU {
		goto cF
	}
	J = iz
	goto cD
cE:
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if bV&16384 != 0 {
		goto cG
	}
	iC = *(*int32)(unsafe.Add(a, uint32(J+16)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = a0
	dH = bV
	dI = 1
cH:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = dI
	if ag < 0 {
		goto cI
	}
cJ:
	dJ = J
	goto t
cG:
	dG = bV&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(J))) = dG
	dH = dG
	dI = a0
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(J))) = dH & -8193
	goto cJ
au:
	dK = 0
	iO = m.G1
	if iO == 2 {
		goto cK
	}
	a2 = a1
	dM = dK
cL:
	iV = m.G1
	if iV == 2 {
		goto cM
	}
	dN = dK
cN:
	i2 = m.G1
	if i2 == 0 {
		goto cO
	}
	a4 = dM
cP:
	i4 = m.G1
	dO = 0
	if base.B2i32(i4 == dO)|base.B2i32(dN == dO) != 0 {
		goto cQ
	}
	dP = a2
cR:
	i7 = m.G1
	if i7 == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jh = m.G1
	if jh == 1 {
		h = a1
		i = I
		j = T
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 7
		goto a
	}
	bX = dR
	goto av
cK:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 8
	iS = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(dL)))
	iU = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	a2 = iT
	dM = iU
	goto cL
cT:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = 0
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 4
	jd = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = a2
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = a4
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 8
	dR = 0
	goto u
cM:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 4
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	dN = i1
	goto cN
cO:
	i3 = m.G0
	a3 = i3 - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a3))) = I
	a4 = a3
	goto cP
cQ:
	m.StepsLeft = b - 1
	i5 = Fn3065(m, 2, a4)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		goto cT
	}
	dP = i5
	goto cR
cS:
	m.G0 = a4 + 16
	dR = dP
	goto u
aw:
	dS = a5 + 20
	jk = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = dS
	dU = jk
	goto ax
ay:
	ai = a6
	goto az
aA:
	dV = jl
	goto aB
aC:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(e == 8) != 0 {
		goto cU
	}
	b8 = ai
cV:
	j8 = m.G1
	if j8 == 0 {
		Y = b8
		goto b
	}
	d9 = b8
	goto aD
cU:
	U = 0
	jo = m.G1
	if jo == 2 {
		goto cW
	}
	dW = U
	dX = U
	dY = U
	b0 = U
	a7 = U
cX:
	jy = m.G1
	if jy == 2 {
		goto cY
	}
	a8 = U
cZ:
	jF = m.G1
	if jF == 0 {
		goto c0
	}
	ak = dW
	a9 = dX
	ba = dY
c1:
	jJ = m.G1
	if a9 != 0 {
		goto c2
	}
	d0 = 1
c3:
	if d0 != 0 {
		goto c4
	}
	bb = ak
c5:
	jO = m.G1
	if jO == 0 {
		goto c6
	}
	bc = a9
c7:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(a8 == 1) != 0 {
		goto c8
	}
	al = bb
c9:
	jS = m.G1
	if jS == 0 {
		goto da
	}
	b2 = bc
	b3 = a7
db:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(a8 == 2) != 0 {
		goto dc
	}
	d6 = b0
dd:
	jW = m.G1
	if jW == 0 {
		goto de
	}
df:
	d7 = al
dg:
	jX = m.G1
	if jX == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	j7 = m.G1
	if j7 == 1 {
		h = ai
		i = ah
		j = F
		k = s
		l = g
		n = f
		o = d
		p = c
		q = 8
		goto a
	}
	b8 = d8
	goto cV
cW:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 20
	js = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(aj)))
	ju = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jx = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	dW = jt
	dX = ju
	dY = jv
	b0 = jx
	a7 = jw
	goto cX
i:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = b7
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(am))) = b4
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = b0
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 20
	d8 = 0
	goto v
cY:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 4
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	a8 = jE
	goto cZ
c0:
	jG = m.G0
	dZ = jG - 16
	m.G0 = dZ
	jH = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	jI = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	ak = jH
	a9 = base.B2i32(jI == 0)
	ba = dZ
	goto c1
c2:
	d0 = jJ
	goto c3
c4:
	jK = m.G1
	d1 = 0
	if base.B2i32(jK == d1)|base.B2i32(a8 == d1) != 0 {
		goto di
	}
	b1 = ak
dj:
	jN = m.G1
	if jN == 0 {
		d7 = b1
		goto dg
	}
	bb = b1
	goto c5
di:
	m.StepsLeft = b - 1
	jL = Fn4463(m, ak, 8199, 24)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		b4 = ak
		b5 = a9
		b6 = a7
		b7 = 0
		goto i
	}
	b1 = jL
	goto dj
c6:
	d2 = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = d2
	bc = d2
	goto c7
c8:
	m.StepsLeft = b - 1
	jQ = Fn4462(m, bc, bb, 7, 24)
	a = m.M
	b = m.StepsLeft
	d3 = 1
	jR = m.G1
	if jR == d3 {
		b4 = bb
		b5 = bc
		b6 = a7
		b7 = d3
		goto i
	}
	al = jQ
	goto c9
da:
	d4 = al + 20
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = al + 12
	*(*int64)(unsafe.Add(a, uint32(d5))) = 0
	b2 = d4
	b3 = d5
	goto db
dc:
	m.StepsLeft = b - 1
	jU = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		b4 = al
		b5 = b2
		b6 = b3
		b7 = 2
		goto i
	}
	d6 = jU
	goto dd
de:
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	*(*int32)(unsafe.Add(a, uint32(b2))) = d6
	goto df
dh:
	m.G0 = ba + 16
	d8 = d7
	goto v
aE:
	ea = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bd = ea
	V = base.B2i32(ea+1073741824 < 0)
	goto aF
aG:
	if V != 0 {
		bi = bd
		goto aK
	}
	eb = 1
	be = bd<<(uint(eb)%32) | eb
	goto aH
aI:
	ec = 0
	kc = m.G1
	if kc == 2 {
		goto dk
	}
	bf = be
	ee = ec
dl:
	kj = m.G1
	if kj == 2 {
		goto dm
	}
	ef = ec
dn:
	kq = m.G1
	if kq == 0 {
		goto do
	}
	bh = ee
dp:
	ks = m.G1
	eg = 0
	if base.B2i32(ks == eg)|base.B2i32(ef == eg) != 0 {
		goto dq
	}
	eh = bf
dr:
	kv = m.G1
	if kv == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kF = m.G1
	if kF == 1 {
		h = be
		i = V
		j = F
		k = s
		l = g
		n = f
		o = d
		p = c
		q = 9
		goto a
	}
	b9 = ej
	goto aJ
dk:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 8
	kg = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(ed)))
	ki = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	bf = kh
	ee = ki
	goto dl
dt:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = 0
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 4
	kB = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bf
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = bh
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 8
	ej = 0
	goto w
dm:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 4
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	ef = kp
	goto dn
do:
	kr = m.G0
	bg = kr - 16
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bg))) = s
	bh = bg
	goto dp
dq:
	m.StepsLeft = b - 1
	kt = Fn3065(m, 2, bh)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		goto dt
	}
	eh = kt
	goto dr
ds:
	m.G0 = bh + 16
	ej = eh
	goto w
aL:
	ca = 0
	kI = m.G1
	if kI == 2 {
		goto du
	}
	an = bi
	ek = ca
	el = ca
dv:
	kQ = m.G1
	if kQ == 2 {
		goto dw
	}
	em = ca
dx:
	kX = m.G1
	if kX == 0 {
		goto dy
	}
	bj = ek
	bk = el
dz:
	kZ = m.G1
	eo = 0
	if base.B2i32(kZ == eo)|base.B2i32(em == eo) != 0 {
		goto dA
	}
	K = bj
dB:
	k2 = m.G1
	if k2 == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ld = m.G1
	if ld == 1 {
		h = bi
		i = V
		j = F
		k = s
		l = g
		n = f
		o = d
		p = c
		q = 10
		goto a
	}
	bl = es
	goto aM
du:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 12
	kM = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(kM)))
	kN = *(*int32)(unsafe.Add(a, uint32(cb)))
	kO = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	an = kN
	ek = kO
	el = kP
	goto dv
dD:
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = 0
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 4
	k9 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = an
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = bk
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 12
	es = 0
	goto x
dw:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 4
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	em = kW
	goto dx
dy:
	en = an >> 31
	kY = *(*int32)(unsafe.Add(a, _consts[65]))
	bj = kY
	bk = en ^ an - en
	goto dz
dA:
	cc = 1
	m.StepsLeft = b - 1
	k0 = Fn3252(m, bj, cc, cc)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == cc {
		goto dD
	}
	K = k0
	goto dB
dC:
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	if cd&16384 != 0 {
		goto dE
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = bk
	eq = cd
	er = 1
dF:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = er
	if an < 0 {
		goto dG
	}
dH:
	es = K
	goto x
dE:
	ep = cd&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(K))) = ep
	eq = ep
	er = bk
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(K))) = eq & -8193
	goto dH
aN:
	et = 0
	lf = m.G1
	if lf == 2 {
		goto dI
	}
	bm = bl
	ev = et
dJ:
	lm = m.G1
	if lm == 2 {
		goto dK
	}
	ew = et
dL:
	lt = m.G1
	if lt == 0 {
		goto dM
	}
	bo = ev
dN:
	lv = m.G1
	ex = 0
	if base.B2i32(lv == ex)|base.B2i32(ew == ex) != 0 {
		goto dO
	}
	ey = bm
dP:
	ly = m.G1
	if ly == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lI = m.G1
	if lI == 1 {
		h = bl
		i = V
		j = F
		k = s
		l = g
		n = f
		o = d
		p = c
		q = 11
		goto a
	}
	cf = eA
	goto aO
dI:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 8
	lj = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(lj)))
	lk = *(*int32)(unsafe.Add(a, uint32(eu)))
	ll = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	bm = lk
	ev = ll
	goto dJ
dR:
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = 0
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 4
	lE = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bm
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = bo
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 8
	eA = 0
	goto y
dK:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	ew = ls
	goto dL
dM:
	lu = m.G0
	bn = lu - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bn))) = s
	bo = bn
	goto dN
dO:
	m.StepsLeft = b - 1
	lw = Fn3065(m, 2, bo)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		goto dR
	}
	ey = lw
	goto dP
dQ:
	m.G0 = bo + 16
	eA = ey
	goto y
aQ:
	if ao == 0 {
		bA = t
		goto c
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	cg = base.B2i32(lL&1 == 0)
	goto aR
aS:
	if cg == 0 {
		goto dS
	}
	eC = f
dT:
	cm = eC
	cn = d
	co = c
	bz = t + 16
	goto k
dU:
	br = eB
	ci = ch
	goto aT
dS:
	eB = t + 96
	ch = *(*int32)(unsafe.Add(a, uint32(eB)))
	if ch != 0 {
		goto dU
	}
	eC = ch
	goto dT
aU:
	cj = 0
	lO = m.G1
	if lO == 2 {
		goto dV
	}
	eE = cj
	eF = cj
dW:
	lV = m.G1
	if lV == 2 {
		goto dX
	}
	eG = cj
dY:
	l6 = m.G1
	if l6 == 0 {
		goto dZ
	}
	bs = eE
	bt = eF
d0:
	l9 = m.G1
	if l9 == 0 {
		goto d1
	}
	bu = bs
d2:
	mb = m.G1
	eJ = 0
	if base.B2i32(mb == eJ)|base.B2i32(eG == eJ) != 0 {
		goto d3
	}
	eK = bu
d4:
	ck = eK
z:
	me = m.G1
	if me == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	mo = m.G1
	if mo == 1 {
		h = t
		i = bp
		j = bq
		k = ao
		l = br
		n = ci
		o = d
		p = c
		q = 12
		goto a
	}
	x = eM
	goto aV
dV:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 8
	lS = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = *(*int32)(unsafe.Add(a, uint32(eD)))
	lU = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	eE = lT
	eF = lU
	goto dW
d6:
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = 0
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	mk = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = bu
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = bt
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 8
	eM = 0
	goto A
dX:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 4
	lZ = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	eG = l5
	goto dY
dZ:
	l7 = m.G0
	eH = l7 - 16
	m.G0 = eH
	l8 = *(*int32)(unsafe.Add(a, _consts[83]))
	bs = l8
	bt = eH
	goto d0
d1:
	if bs == 0 {
		goto d7
	}
	ma = *(*int32)(unsafe.Add(a, _consts[84]))
	if ma == 0 {
		ck = bs
		goto z
	}
	eI = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = eI
	bu = eI
	goto d2
d7:
	ck = 18709248
	goto z
d3:
	m.StepsLeft = b - 1
	mc = Fn8865(m, bu)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		goto d6
	}
	eK = mc
	goto d4
d5:
	m.G0 = bt + 16
	eM = ck
	goto A
aW:
	if x == 0 {
		goto B
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(x+72))))
	if mq != 0 {
		goto B
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(x+73))))
	if eN == 0 {
		cm = x
		cn = eN
		co = c
		bz = t + 16
		goto k
	}
B:
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	eO = 0
	W = eO
	bv = base.B2i32(mr&1 == eO)
	goto aX
aY:
	if bv != 0 {
		bx = x
		X = W
		by = bv
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(br)))
	mt = base.B2i32(cl == 0)
	if cl == 0 {
		bx = x
		X = W
		by = mt
		goto e
	}
	mu = *(*int32)(unsafe.Add(a, uint32(x)))
	bw = cl
	ap = mu
	aq = z + 28
	goto aZ
a0:
	m.StepsLeft = b - 1
	mw = Fn7464(m, bw, ap, aq)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		h = t
		i = bp
		j = bq
		k = ao
		l = bw
		n = ap
		o = W
		p = aq
		q = 13
		goto a
	}
	eP = mw
	goto a1
a2:
	if eP == 0 {
		bx = ap
		X = W
		by = aq
		goto e
	}
	mz = *(*int32)(unsafe.Add(a, uint32(z)+28))
	eQ = mz
	goto a3
a4:
	eR = X
	goto a5
a6:
	eS = t
	goto a7
a8:
	cp = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	eT = cp & -3
	if eT != 0 {
		u = cp
		G = bp
		Z = bq
		at = ao
		cA = eT
		f = cm
		d = cn
		c = co
		goto K
	}
	eU = cp
	goto a9
ba:
	eV = bA
	goto bb
bc:
	m.G0 = z + 32
	m.StepsLeft = b
	return Y
}
func Fn8913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bU, bV, bW, bX, bY, c, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, d, j, k, a3, a4, a5, ap, aq, ar, as, at int32
	var au, a6, av, cd, ce, cf, cg, ch, ci, cj, t, ck, cl, aw, a7, a8 int32
	var a9, cm, N, O, x, ax, cn, ba, co, cp, P, cq, bb, cr, ay, cs int32
	var az, bc, bd, be, bf, bg, aA, ct, bh, bi, cu, Q, cv, aB, l, q int32
	var e, r, R, S, T, h, i, n, o, cw, bj, cx, bk, cy, bl, U int32
	var bm, bn, cz, cA, bo, p, u, aC, cB, bp, cC, cD, bq, aD, V, aE int32
	var cE, br, cF, cG, y, aF, aG, aH, cH, cI, bs, cJ, bt, aI, W, aJ int32
	var aK, cK, cL, cM, bu, bv, bw, bx, X, cN, Y, by, s, bz, aL, Z int32
	var aa, bA, v, cO, cP, cQ, cR, aM, bB, bC, w, bD, bE, aN, bF, bG int32
	var bH, aO, bI, aP, bJ, bK, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var cS, cT, ab, cU, cV, cW, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, cX, bL, cY, cZ, c0, c1, c2, c3, c4, bM, c5, c6, c7, c8 int32
	var c9, da, db, bN, dc, dd, bO, bP, a0, de, bQ, bR, df, dg, dh, di int32
	var dj, dk, dl, bS, dm, dn, do, dp, dq, dr, ds, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, dt, du, dv, dw, dx, dy, f, dz int32
	var dA, dB int32
	var dC, dD, a1, bT, a2, ao int64
	g = 0
	bU = m.G1
	if bU == 2 {
		goto d
	}
	d = l0
	j = l1
	k = l2
	a3 = g
	a4 = g
	a5 = g
	ap = g
	aq = g
	ar = g
	as = g
	at = g
	au = g
	a6 = g
	av = g
e:
	cd = m.G1
	if cd == 2 {
		goto f
	}
	t = g
g:
	ck = m.G1
	if ck == 0 {
		goto h
	}
	N = a3
	O = a4
	x = a5
	ax = a6
i:
	cn = m.G1
	if cn == 0 {
		goto j
	}
	l = N
	q = O
	e = x
	r = ap
	R = aq
	S = ar
	T = g
	h = as
	i = at
	n = au
	o = av
	bT = 0
k:
	cw = m.G1
	if cw == 0 {
		goto l
	}
	p = q
	u = R
	aC = S
m:
	cB = m.G1
	bp = 0
	if base.B2i32(cB == bp)|base.B2i32(t == bp) != 0 {
		goto n
	}
o:
	cD = m.G1
	if cD == 0 {
		goto p
	}
	V = r
	aE = aC
q:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	y = p
	aF = V
	aG = u
	aH = aE
u:
	cH = m.G1
	if cH == 0 {
		goto v
	}
w:
	aI = y
	W = aF
	aJ = aG
	aK = aH
x:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(t == 2) != 0 {
		goto y
	}
	bu = aK
z:
	bv = aI
	bw = W
	bx = aJ
	X = bu
A:
	cN = m.G1
	if cN == 0 {
		goto B
	}
	aQ = l
	aR = bv
	aS = e
	aT = bw
	aU = bx
	aV = X
	aW = h
	aX = i
	aY = n
	aZ = o
C:
	cS = m.G1
	if cS == 0 {
		goto D
	}
	ab = d
E:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(t == 3) != 0 {
		goto F
	}
G:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	ac = ab
	ad = j
	ae = aQ
	af = aR
	ag = aS
	ah = aT
	ai = aU
	aj = aV
	ak = aW
	al = aX
	am = aY
	an = aZ
b:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(t == 4) != 0 {
		goto I
	}
J:
	ds = m.G1
	if ds == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 56
	bY = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = bZ
	j = cc
	k = b0
	a3 = b1
	a4 = b2
	a5 = b3
	ap = b4
	aq = b5
	ar = b8
	as = b6
	at = b7
	au = b9
	a6 = ca
	av = cb
	goto e
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = L
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = K
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 56
	m.StepsLeft = b
	return 0
f:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	t = cj
	goto g
h:
	cl = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aw = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(cl+aw)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+aw)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+aw)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	N = a8
	O = cm & 1
	x = a9
	ax = a7
	goto i
j:
	if O == 0 {
		goto L
	}
M:
	ba = x + 20
	co = int32(*(*uint8)(unsafe.Add(a, uint32(x+16))))
	if co&1 == 0 {
		goto N
	}
	P = ba
O:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cq == 3 {
		goto P
	}
	az = P
Q:
	bc = 16
	bd = *(*int32)(unsafe.Add(a, uint32(k+bc)))
	be = 4
	bf = *(*int32)(unsafe.Add(a, uint32(az+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+be)))
	a1 = *(*int64)(unsafe.Add(a, uint32(bg+bc)))
	aA = base.I32_wrap_i64(a1)
	if aA&1 == 0 {
		goto R
	}
	bh = base.I32_wrap_i64(int64(uint64(a1)>>40)) & 255
S:
	bi = *(*int32)(unsafe.Add(a, uint32(j+be)))
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(cu)))
	if Q&1 != 0 {
		goto T
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	aB = cv
U:
	l = az
	q = bg
	e = bi - bd<<2
	r = Q
	R = base.B2i32(aB&16 == 0)
	S = aB
	T = aA
	h = bf
	i = bh
	n = bd
	o = bi
	bT = a1
	goto k
L:
	dC = *(*int64)(unsafe.Add(a, uint32(N+16)))
	dD = *(*int64)(unsafe.Add(a, uint32(d+40)))
	if dC != dD {
		aQ = N
		aR = O
		aS = x
		aT = ap
		aU = aq
		aV = ar
		aW = as
		aX = at
		aY = au
		aZ = av
		goto C
	}
	goto M
N:
	cp = *(*int32)(unsafe.Add(a, uint32(ba)))
	P = cp
	goto O
P:
	bb = P
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(cr+20)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if cs == 3 {
		bb = ay
		goto V
	}
	az = ay
	goto Q
R:
	ct = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	bh = ct
	goto S
T:
	aB = int32(uint32(Q) >> 4)
	goto U
l:
	if R != 0 {
		y = q
		aF = r
		aG = R
		aH = S
		goto u
	}
	bj = 8
	cx = *(*int32)(unsafe.Add(a, uint32(q+bj)))
	bk = 2
	cy = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bl = 28
	U = *(*int32)(unsafe.Add(a, uint32(d+bj)))
	if uint32(U-bl) <= uint32(cx<<(uint(bk)%32)+e+cy<<(uint(bk)%32)+bl) {
		ac = d
		ad = j
		ae = l
		af = q
		ag = e
		ah = r
		ai = U
		aj = S
		ak = h
		al = i
		am = n
		an = o
		goto b
	}
	a2 = bT & 1
	bm = base.B2i32(a2 == 0)
	if a2 == 0 {
		goto W
	}
	bn = q + 17
X:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if cz&24958 != 0 {
		aI = q
		W = r
		aJ = U
		aK = bm
		goto x
	}
	if base.I32_wrap_i64(a2) == 0 {
		goto Y
	}
	bo = int32(uint32(T) >> 24)
Z:
	p = bo
	u = U
	aC = bm
	goto m
W:
	bn = T
	goto X
Y:
	cA = *(*int32)(unsafe.Add(a, uint32(T+8)))
	bo = cA
	goto Z
n:
	m.StepsLeft = b - 1
	Fn8908(m, u, k, r, p)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		z = d
		A = j
		B = l
		C = p
		D = e
		E = r
		F = u
		G = aC
		H = h
		I = i
		J = n
		K = o
		L = 0
		goto a
	}
	goto o
p:
	bq = 0
	aD = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if aD == p {
		bv = p
		bw = aD
		bx = u
		X = bq
		goto A
	}
	V = aD
	aE = bq
	goto q
r:
	m.StepsLeft = b - 1
	Fn8938(m, d, h, 0, V, p, p)
	a = m.M
	b = m.StepsLeft
	br = 1
	cF = m.G1
	if cF == br {
		z = d
		A = j
		B = l
		C = p
		D = e
		E = V
		F = u
		G = aE
		H = h
		I = i
		J = n
		K = o
		L = br
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cI = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bs = 2
	cJ = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bt = 28
	if uint32(j-bt) <= uint32(e+cI<<(uint(bs)%32)+cJ<<(uint(bs)%32)+bt) {
		ac = d
		ad = j
		ae = l
		af = y
		ag = e
		ah = aF
		ai = aG
		aj = aH
		ak = h
		al = i
		am = n
		an = o
		goto b
	}
	goto w
y:
	m.StepsLeft = b - 1
	cL = Fn8942(m, d, h, k, W, e, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		z = d
		A = j
		B = l
		C = aI
		D = e
		E = W
		F = aJ
		G = aK
		H = h
		I = i
		J = n
		K = o
		L = 2
		goto a
	}
	bu = cL
	goto z
B:
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(j+Y))) = e - Y
	by = 8
	s = *(*int32)(unsafe.Add(a, uint32(d+by)))
	bz = 28
	aL = s - bz
	Z = *(*int32)(unsafe.Add(a, uint32(h+Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+by)))
	bA = 2
	v = e + aa<<(uint(bA)%32)
	cO = *(*int32)(unsafe.Add(a, uint32(Z+Y)))
	if uint32(aL) <= uint32(v+cO<<(uint(bA)%32)+bz) {
		ac = d
		ad = s
		ae = l
		af = Z
		ag = e
		ah = v
		ai = aa
		aj = X
		ak = h
		al = i
		am = n
		an = o
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l+8)))
	cQ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cR = *(*int32)(unsafe.Add(a, uint32(Z)))
	aM = aa - i
	if aM <= 0 {
		goto c
	}
	bB = aM & 7
	if uint32(i-aa) <= 4294967288 {
		goto aa
	}
	bF = 0
ab:
	bG = 2
	bH = bB
	aO = o + (i<<2 + bF<<(uint(bG)%32) - n<<(uint(bG)%32))
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 2
	bI = bH - 1
	if bI != 0 {
		bH = bI
		aO = aO + 4
		goto ac
	}
c:
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	aP = 8
	bJ = v + aP
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 572653889
	*(*int32)(unsafe.Add(a, uint32(v+4))) = cP | 1
	*(*int64)(unsafe.Add(a, uint32(s-aP))) = 0
	bK = 12
	*(*int32)(unsafe.Add(a, uint32(s-bK))) = bJ
	*(*int32)(unsafe.Add(a, uint32(s-20))) = h
	*(*int32)(unsafe.Add(a, uint32(s-24))) = v + bK
	*(*int32)(unsafe.Add(a, uint32(aL))) = cR + X<<2
	*(*int32)(unsafe.Add(a, uint32(s-16))) = cQ
	*(*int32)(unsafe.Add(a, uint32(d+aP))) = aL
	m.StepsLeft = b
	return 10
aa:
	bC = 0
	w = e + i<<2
	bD = bC
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 8589934594
	*(*int64)(unsafe.Add(a, uint32(w))) = ao
	*(*int64)(unsafe.Add(a, uint32(w+24))) = ao
	*(*int64)(unsafe.Add(a, uint32(w+16))) = ao
	bE = 8
	*(*int64)(unsafe.Add(a, uint32(w+bE))) = ao
	aN = bD - bE
	if aN != bC-aM&2147483640 {
		w = w + 32
		bD = aN
		goto ad
	}
	if bB == 0 {
		goto c
	}
	bF = 0 - aN
	goto ab
D:
	cT = *(*int32)(unsafe.Add(a, _consts[42]))
	ab = cT
	goto E
F:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16820852, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		z = ab
		A = j
		B = aQ
		C = aR
		D = aS
		E = aT
		F = aU
		G = aV
		H = aW
		I = aX
		J = aY
		K = aZ
		L = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bL = 0
	cY = m.G1
	if cY == 2 {
		goto ae
	}
	bM = bL
af:
	c5 = m.G1
	if c5 == 2 {
		goto ag
	}
	bN = bL
ah:
	dc = m.G1
	if dc == 0 {
		goto ai
	}
	a0 = bM
aj:
	de = m.G1
	bQ = 0
	if base.B2i32(de == bQ)|base.B2i32(bN == bQ) != 0 {
		goto ak
	}
al:
	dg = m.G1
	if dg == 0 {
		goto am
	}
an:
	dr = m.G1
	if dr == 1 {
		z = ac
		A = ad
		B = ae
		C = af
		D = ag
		E = ah
		F = ai
		G = aj
		H = ak
		I = al
		J = am
		K = an
		L = 4
		goto a
	}
	goto J
ae:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bM = c4
	goto af
ao:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bS = 4
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + bS
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = a0
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + bS
	goto an
ag:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bN = db
	goto ah
ai:
	dd = m.G0
	bO = dd - 16
	m.G0 = bO
	bP = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = bP
	a0 = bP
	goto aj
ak:
	bR = 1
	m.StepsLeft = b - 1
	Fn8597(m, a0, bR)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == bR {
		goto ao
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, bQ, bR, bS, bT, bU, e, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, c, j, q, k, ad, F, aR, aS int32
	var aT, aU, aV, aW, aX, aY, ae, aZ, a0, cc, cd, ce, cf, cg, ch, ci int32
	var l, cj, ck, a1, cl, a2, af, cm, a3, cn, co, a4, a5, cp, a6, cq int32
	var cr, a7, cs, L, b, N, h, ag, n, ah, G, H, ai, aj, ct, cu int32
	var cv, ak, a8, cw, O, P, al, am, cx, a9, ba, cy, bb, bc, bd, be int32
	var cz, bf, an, bg, bh, bi, o, r, i, p, Q, cA, bj, R, S, bk int32
	var bl, T, bm, ao, bn, cB, cC, U, s, ap, I, cD, cE, bo, cF, t int32
	var cG, cH, aq, ar, as, cI, bp, bq, cJ, V, W, J, at, cK, cL, X int32
	var cM, cN, cO, br, bs, cP, cQ, bt, cR, Y, Z, cS, cT, bu, cU, au int32
	var bv, aa, av, aw, ab, ax, cV, cW, bw, bx, by, bz, bA, cX, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, cY, bB, cZ, c0, c1, c2, c3, c4, c5 int32
	var bC, c6, c7, c8, c9, da, db, dc, bD, dd, de, bE, bF, aH, df, bG int32
	var bH, dg, dh, di, dj, dk, dl, dm, bI, dn, do, dp, dq, dr, ds, dt int32
	var aI, aJ, K, ac, aK, aL, aM, aN, aO, du, dv, dw, bJ, aP, bK, bL int32
	var bM, aQ, bN, bO, bP, dx, dy, dz, dA, u, v, w, x, y, z, A int32
	var B, C, D, E, dB, dC, dD, dE, dF, dG, f, dH, dI, dJ int32
	g = 0
	bQ = m.G1
	if bQ == 2 {
		goto b
	}
	c = l0
	j = l1
	q = l2
	k = l3
	ad = l4
	F = l5
	aR = g
	aS = g
	aT = g
	aU = g
	aV = g
	aW = g
	aX = g
	aY = g
	ae = g
	aZ = g
	a0 = g
c:
	cc = m.G1
	if cc == 2 {
		goto d
	}
	l = g
e:
	cj = m.G1
	if cj == 0 {
		goto f
	}
	L = q
	b = aR
	N = aS
	h = aT
	ag = aU
	n = aV
	ah = aW
	G = aX
	H = aY
	ai = aZ
	aj = a0
g:
	ct = m.G1
	if ct == 0 {
		goto h
	}
	O = L
	P = N
	al = ag
	am = ah
i:
	cx = m.G1
	a9 = 0
	if base.B2i32(cx == a9)|base.B2i32(l == a9) != 0 {
		goto j
	}
k:
	bb = O
	bc = P
	bd = al
	be = am
l:
	cz = m.G1
	if cz == 0 {
		goto m
	}
	o = bb
	r = bc
	i = bd
	p = be
	Q = ae
n:
	cA = m.G1
	if cA == 0 {
		goto o
	}
	U = o
	s = F
	ap = r
	I = Q
p:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	t = U
r:
	cG = m.G1
	if cG == 0 {
		goto s
	}
	V = j
	W = k
	J = ap
	at = h
t:
	cK = m.G1
	if cK == 0 {
		goto u
	}
	X = V
v:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
	br = X
x:
	bs = br
y:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	Y = bs
	Z = at
A:
	cS = m.G1
	if cS == 0 {
		goto B
	}
	aa = c
	av = Y
	aw = W
	ab = Z
	ax = i
C:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
E:
	bw = aa
	bx = av
	by = aw
	bz = ab
	bA = ax
F:
	cX = m.G1
	if cX == 0 {
		goto G
	}
	ay = bw
	az = bx
	aA = t
	aB = by
	aC = s
	aD = J
	aE = bz
	aF = bA
	aG = I
H:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(l == 4) != 0 {
		goto I
	}
J:
	dt = m.G1
	if dt == 0 {
		goto K
	}
	aI = ay
	aJ = az
	K = aA
	ac = aB
	aK = aC
	aL = aD
	aM = aE
	aN = aF
	aO = aG
L:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(l == 5) != 0 {
		goto M
	}
N:
	dw = m.G1
	if dw == 0 {
		goto O
	}
	bJ = aI
	aP = aJ
	bK = K
	bL = ac
	bM = aK
	aQ = aL
	bN = aM
	bO = aN
	bP = aO
P:
	dx = m.G1
	if dx == 0 {
		goto Q
	}
R:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(l == 6) != 0 {
		goto S
	}
T:
	dA = m.G1
	if dA == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 68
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
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bV
	j = cb
	q = bW
	k = bX
	ad = bY
	F = bZ
	aR = b0
	aS = b1
	aT = b2
	aU = b3
	aV = b4
	aW = b5
	aX = b6
	aY = b7
	ae = b8
	aZ = b9
	a0 = ca
	goto c
a:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = E
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aj
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 68
	m.StepsLeft = d
	return 0
d:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	l = ci
	goto e
f:
	ck = m.G0
	a1 = ck + -64
	m.G0 = a1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(q+20))))
	if cl == 1 {
		goto V
	}
	a2 = 1431634051
W:
	af = 8
	cm = *(*int32)(unsafe.Add(a, uint32(q+af)))
	a3 = 12
	cn = *(*int32)(unsafe.Add(a, uint32(q+a3)))
	co = *(*int32)(unsafe.Add(a, uint32(q+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(co+af)))
	a5 = a4 + af
	cp = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	cq = *(*int32)(unsafe.Add(a, uint32(a6)))
	cr = *(*int32)(unsafe.Add(a, uint32(c+28)))
	a7 = *(*int32)(unsafe.Add(a, uint32(cr+a3)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a7+20))))
	L = a7
	b = a1
	N = base.B2i32(cs&32 == 0)
	h = cp
	ag = a5
	n = cq
	ah = a6
	G = a4
	H = cn
	ai = a2
	aj = cm
	goto g
V:
	a2 = 1431635075
	goto W
h:
	if N != 0 {
		bb = L
		bc = N
		bd = ag
		be = ah
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if n&1 != 0 {
		goto X
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ak = cv
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	cw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cw
	O = L + 16
	P = b + 20
	al = ak
	am = a8
	goto i
X:
	ak = int32(uint32(n) >> 17)
	goto Y
j:
	ba = 0
	m.StepsLeft = d - 1
	Fn9101(m, P, O, ba)
	a = m.M
	d = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		u = c
		v = j
		w = O
		x = k
		y = F
		z = P
		A = h
		B = al
		C = am
		D = ae
		E = ba
		goto a
	}
	goto k
m:
	bf = c + 8
	an = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = 28
	bh = an - bg
	bi = *(*int32)(unsafe.Add(a, uint32(an+4)))
	o = an
	r = bi
	i = bh
	p = bf
	Q = base.B2i32(uint32(bh) <= uint32(bi+bg))
	goto n
o:
	if Q != 0 {
		ay = c
		az = j
		aA = o
		aB = k
		aC = F
		aD = r
		aE = h
		aF = i
		aG = Q
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	bj = 8
	R = r + bj
	*(*int32)(unsafe.Add(a, uint32(R))) = ai
	*(*int32)(unsafe.Add(a, uint32(r+4))) = aj
	*(*int64)(unsafe.Add(a, uint32(o-bj))) = 0
	S = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	bk = 12
	*(*int32)(unsafe.Add(a, uint32(o-bk))) = R
	*(*int32)(unsafe.Add(a, uint32(o-20))) = S
	*(*int32)(unsafe.Add(a, uint32(o-24))) = r + bk
	bl = 16
	*(*int32)(unsafe.Add(a, uint32(o-bl))) = H
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	T = *(*int32)(unsafe.Add(a, uint32(h+bl)))
	bm = base.B2i32(T < S)
	if bm == S {
		goto Z
	}
	bn = bm
aa:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = F
	cB = *(*int32)(unsafe.Add(a, uint32(h+12)))
	cC = *(*int32)(unsafe.Add(a, uint32(h+8)))
	U = cC
	s = cB
	ap = bn
	I = R
	goto p
Z:
	ao = base.B2i32(uint32(T) < uint32(k)) | base.B2i32(k < T)
	if ao != 0 {
		aI = c
		aJ = j
		K = T
		ac = k
		aK = F
		aL = ao
		aM = h
		aN = i
		aO = R
		goto L
	}
	bn = ao
	goto aa
q:
	m.StepsLeft = d - 1
	cE = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, k, ad, U)
	a = m.M
	d = m.StepsLeft
	bo = 1
	cF = m.G1
	if cF == bo {
		u = c
		v = j
		w = U
		x = k
		y = s
		z = ap
		A = h
		B = i
		C = p
		D = I
		E = bo
		goto a
	}
	t = cE
	goto r
s:
	cH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aq = cH + 28
	if j != aq {
		goto ab
	}
ac:
	bp = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bq = bp ^ -1
	cJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = base.B2i32(bq&cJ == 0)
	W = bq
	J = aq
	at = bp
	goto t
ab:
	ar = c + 84
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as&2 == 0 {
		bJ = c
		aP = j
		bK = t
		bL = as
		bM = s
		aQ = aq
		bN = ar
		bO = i
		bP = I
		goto P
	}
	cI = as & 253
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(cI)
	goto ac
u:
	if V != 0 {
		bs = V
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+28)))
	X = cL
	goto v
w:
	m.StepsLeft = d - 1
	cN = Fn8013(m, X, 0)
	a = m.M
	d = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		u = c
		v = X
		w = t
		x = W
		y = s
		z = J
		A = at
		B = i
		C = p
		D = I
		E = 2
		goto a
	}
	br = cN
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = J
	cQ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bt+20))))
	Y = base.B2i32(cR&64 == 0)
	Z = bt
	goto A
B:
	if Y != 0 {
		bw = c
		bx = Y
		by = W
		bz = Z
		bA = i
		goto F
	}
	cT = *(*int32)(unsafe.Add(a, uint32(G+8)))
	bu = *(*int32)(unsafe.Add(a, uint32(cT+32)))
	if n&1 != 0 {
		goto ad
	}
	cU = *(*int32)(unsafe.Add(a, uint32(n+8)))
	au = cU
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 64
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aa = b + 20
	av = bv
	aw = bu
	ab = Z + 16
	ax = au
	goto C
ad:
	au = int32(uint32(n) >> 17)
	goto ae
D:
	m.StepsLeft = d - 1
	Fn9101(m, aa, ab, 0)
	a = m.M
	d = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		u = aa
		v = av
		w = t
		x = aw
		y = s
		z = J
		A = ab
		B = ax
		C = p
		D = I
		E = 3
		goto a
	}
	goto E
G:
	m.G0 = b - -64
	m.StepsLeft = d
	return t
I:
	bB = 0
	cZ = m.G1
	if cZ == 2 {
		goto af
	}
	bC = bB
ag:
	c6 = m.G1
	if c6 == 2 {
		goto ah
	}
	bD = bB
ai:
	dd = m.G1
	if dd == 0 {
		goto aj
	}
	aH = bC
ak:
	df = m.G1
	bG = 0
	if base.B2i32(df == bG)|base.B2i32(bD == bG) != 0 {
		goto al
	}
am:
	dh = m.G1
	if dh == 0 {
		goto an
	}
ao:
	ds = m.G1
	if ds == 1 {
		u = ay
		v = az
		w = aA
		x = aB
		y = aC
		z = aD
		A = aE
		B = aF
		C = p
		D = aG
		E = 4
		goto a
	}
	goto J
af:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bC = c5
	goto ag
ap:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bI = 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + bI
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = aH
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + bI
	goto ao
ah:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bD = dc
	goto ai
aj:
	de = m.G0
	bE = de - 16
	m.G0 = bE
	bF = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = bF
	aH = bF
	goto ak
al:
	bH = 1
	m.StepsLeft = d - 1
	Fn8597(m, aH, bH)
	a = m.M
	d = m.StepsLeft
	dg = m.G1
	if dg == bH {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = d - 1
	Fn8601(m, ac, K, K)
	a = m.M
	d = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		u = aI
		v = aJ
		w = K
		x = ac
		y = aK
		z = aL
		A = aM
		B = aN
		C = p
		D = aO
		E = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	goto R
S:
	m.StepsLeft = d - 1
	Fn4013(m, 16964592, b)
	a = m.M
	d = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		u = bJ
		v = aP
		w = bK
		x = bL
		y = bM
		z = aQ
		A = bN
		B = bO
		C = p
		D = bP
		E = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	p := m.StepsLeft
	if p < 0 {
		p = base.StepsOut(m, p)
	}
	a := m.M
	var g, ar, as, at, au, av, k, aw, ax, ay, az, aA, aB, aC, l, b int32
	var d, I, J, K, L, aD, aE, aF, aG, aH, aI, aJ, N, aK, aL, e int32
	var O, aM, P, aN, Q, aO, aP, aQ, aR, aS, aT, v, q, R, aU, S int32
	var aV, T, aW, U, V, r, W, f, X, aX, Y, Z, w, aY, aZ, c int32
	var aa, a0, ab, ac, a1, a2, ad, a3, ae, af, x, y, z, s, A, a4 int32
	var ag, a5, a6, a7, a8, a9, i, ba, bb, bc, bd, be, bf, bg, bh, B int32
	var ah, C, D, E, t, F, G, bi, bj, bk, bl, bm, bn, bo, ai, bp int32
	var aj, n, ak, bq, br, H, al, am, u, bs, an, bt, bu, ao, h, bv int32
	var bw, bx, by, bz, bA, bB, bC, j, bD, bE, bF, ap, bG, aq, bH, bI int32
	var bJ, bK, bL, bM, bN, o, bO, bP, bQ int32
	var bR, bS, bT, bU int64
	g = 0
	ar = m.G1
	if ar == 2 {
		goto h
	}
	l = l0
	b = l1
	d = l3
	I = g
	J = g
	K = g
	L = g
i:
	aD = m.G1
	if aD == 2 {
		goto j
	}
	N = g
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	x = l
	y = I
	z = J
	s = K
	A = L
m:
	a4 = m.G1
	ag = 0
	if base.B2i32(a4 == ag)|base.B2i32(N == ag) != 0 {
		goto n
	}
	aq = b
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 28
	av = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+24))
	l = aw
	b = ax
	d = ay
	I = az
	J = aC
	K = aB
	L = aA
	goto i
q:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = z
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 28
	m.StepsLeft = p
	return 0
j:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	N = aJ
	goto k
l:
	aL = m.G0
	e = aL - 32
	m.G0 = e
	if d != 0 {
		goto r
	}
s:
	if l2 != 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(b+12)))
	v = aS + aT
c:
	q = 0
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	switch R - 54 {
	case 0, 12, 30, 46, 69:
		c = q
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87:
		goto u
	case 31:
		goto v
	case 32:
		goto w
	case 33:
		goto x
	case 88:
		goto y
	default:
	}
	switch R - 6 {
	case 0, 2:
		c = q
		goto a
	default:
	}
u:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	r = aU
b:
	W = r & 2
z:
	f = 0
	if d == f {
		c = f
		goto a
	}
	if W == 0 {
		c = f
		goto a
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	switch X - 54 {
	case 0, 12, 30, 46, 69:
		c = f
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68:
		goto A
	case 31:
		goto B
	case 32:
		goto C
	case 33:
		goto D
	default:
	}
	switch X - 6 {
	case 0, 2:
		c = f
		goto a
	default:
	}
A:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	w = aX
d:
	if w&2 != 0 {
		goto e
	}
	c = f
a:
	aa = l + 28
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = v - ac
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if l2 != 0 {
		goto E
	}
	ae = 0
	af = g
F:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = af
	bR = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bS
	x = e + 8
	y = ab
	z = a1
	s = e
	A = c
	goto m
r:
	O = 8
	aM = *(*int32)(unsafe.Add(a, uint32(d+O)))
	P = 12
	aN = *(*int32)(unsafe.Add(a, uint32(d+P)))
	Q = aM + aN
	aO = *(*int32)(unsafe.Add(a, uint32(b+O)))
	aP = *(*int32)(unsafe.Add(a, uint32(b+P)))
	if uint32(aO+aP) < uint32(Q) {
		v = Q
		goto c
	}
	goto s
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(l+172)))
	v = aQ - aR
	goto c
v:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	if V&8192 != 0 {
		c = q
		goto a
	}
	r = V
	goto b
x:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	if U&4 == 0 {
		r = U
		goto b
	}
	c = q
	goto a
w:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	W = aW & 16
	goto z
y:
	S = b + 2
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	T = aV | 18
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(T)
	r = T
	goto b
e:
	c = 2
	goto a
C:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aY&16 == 0 {
		c = f
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l+477))))
	if aZ != 1 {
		c = f
		goto a
	}
	goto e
B:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if Z&8192 != 0 {
		c = f
		goto a
	}
	w = Z
	goto d
D:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if Y&4 == 0 {
		w = Y
		goto d
	}
	c = f
	goto a
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l+172)))
	ae = a2 - ad
	af = ad - a3
	goto F
n:
	a5 = m.G1
	if a5 == 2 {
		goto G
	}
	B = s
	ah = g
	C = x
	D = b
	E = d
	t = z
	F = y
	G = A
H:
	bi = m.G1
	if bi == 2 {
		goto I
	}
	ai = g
J:
	bp = m.G1
	if bp == 0 {
		goto K
	}
	n = ah
	ak = g
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
N:
	bs = m.G1
	an = 0
	if base.B2i32(bs == an)|base.B2i32(ai == an) != 0 {
		goto O
	}
	ao = n
P:
	h = ao
Q:
	bv = m.G1
	if bv == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bG = m.G1
	if bG == 1 {
		goto q
	}
	aq = ap
	goto o
G:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 32
	a9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	be = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+24))
	B = bh
	ah = bf
	C = bc
	D = bd
	E = be
	t = ba
	F = bg
	G = bb
	goto H
S:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = n
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 32
	ap = 0
	goto f
I:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ai = bo
	goto J
K:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	n = aj
	ak = base.B2i32(aj == 0)
	goto L
M:
	if ak != 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(n+4)))
	H = *(*int32)(unsafe.Add(a, uint32(n+8)))
	al = br - H
	am = n + H
	u = (-12 - am) & 3
	if uint32(al) < uint32(u) {
		goto g
	}
	if !(uint32(al-u) < 32) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = u + H + 32
		h = u + (am + 12)
		goto Q
	}
g:
	goto N
O:
	m.StepsLeft = p - 1
	bt = Fn9182(m, t, 32, 4)
	a = m.M
	p = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto S
	}
	ao = bt
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(G)
	bw = 8
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bw)
	bT = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bU
	ap = h
	goto f
p:
	m.G0 = s + 32
	m.StepsLeft = p
	return aq
}
func Fn9458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, a9, ba, bb, bc, bd, g, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, F, d, z, e, I, K, aF, aG, aH, aI, aJ, aK int32
	var T, br, bs, bt, bu, bv, bw, bx, j, by, bz, ax, bA, aL, aM, aN int32
	var c, U, L, N, n, O, bB, aO, bC, bD, bE, h, bF, bG, bH, V int32
	var W, X, Y, bI, aP, bJ, P, G, H, y, bK, bL, bM, Z, bN, bO int32
	var aa, bP, Q, aQ, bQ, aR, bR, bS, ab, ac, ad, ae, bT, bU, af, D int32
	var k, l, bV, aS, bW, bX, aT, bY, ag, bZ, b0, b1, aU, b2, ah, A int32
	var b3, E, ay, ai, b4, b5, b6, aj, b7, b8, b9, ca, B, ak, cb, cc int32
	var cd, ce, aV, aW, aX, aY, al, cf, cg, ch, aZ, a0, a1, az, R, S int32
	var ci, am, cj, a2, ck, cl, an, cm, ao, ap, cn, a3, co, cp, aq, J int32
	var ar, as, at, au, av, cq, aA, aB, cr, cs, ct, cu, cv, cw, o, p int32
	var q, r, s, t, u, v, w, cx, cy, cz, cA, cB, cC, i, cD, cE int32
	var cF int32
	var cG, f, a4, aC, cH, aw, a5, aD, a6, a7, aE, a8, x int64
	C = 0
	a9 = m.G1
	if a9 == 2 {
		goto f
	}
	F = l0
	d = l1
	z = l2
	e = l3
	I = l4
	K = l5
	aF = C
	aG = C
	aH = C
	aI = C
	aJ = C
	aK = C
	T = C
	f = 0
g:
	br = m.G1
	if br == 2 {
		goto h
	}
	j = C
i:
	by = m.G1
	if by == 0 {
		goto j
	}
	c = aF
	U = aG
	L = aH
	N = aI
	n = aJ
	O = aK
k:
	bB = m.G1
	aO = 0
	if base.B2i32(bB == aO)|base.B2i32(j == aO) != 0 {
		goto l
	}
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	h = U
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	V = L
	W = N
	X = O
	Y = T
q:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
s:
	P = V
	G = W
	H = X
	y = Y
t:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
v:
	bM = m.G1
	if bM != 0 {
		goto w
	}
	Z = base.B2i32(z != 2)
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	aa = Z
z:
	bP = m.G1
	if bP == 0 {
		goto A
	}
	ab = aa
	ac = P
	ad = G
	ae = H
B:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	af = ab
	D = ac
	k = ad
	l = ae
b:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	ag = af
F:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
H:
	b1 = m.G1
	if b1 == 0 {
		goto I
	}
	ah = ag
	A = h
J:
	b3 = m.G1
	if b3 == 0 {
		goto K
	}
	E = D
L:
	ay = ah
	ai = n
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
O:
	b6 = m.G1
	if b6 != 0 {
		goto P
	}
	aj = c + 16
Q:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
S:
	b9 = m.G1
	if b9 == 0 {
		goto T
	}
	B = aj
	ak = ai
U:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(j == 7) != 0 {
		goto V
	}
W:
	cd = m.G1
	if cd == 0 {
		goto X
	}
	al = ak
Y:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(j == 8) != 0 {
		goto Z
	}
aa:
	ch = m.G1
	if ch == 0 {
		goto ab
	}
	a1 = B
ac:
	az = a1
	R = E
	S = al
e:
	ci = m.G1
	if ci != 0 {
		goto ad
	}
	am = c + 24
ae:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(j == 9) != 0 {
		goto af
	}
	an = am
ag:
	cm = m.G1
	if cm == 0 {
		goto ah
	}
	ao = an
	ap = e
	aC = f
ai:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(j == 10) != 0 {
		goto aj
	}
ak:
	cp = m.G1
	if cp == 0 {
		goto al
	}
	aq = ao
	J = ap
	ar = A
	as = R
	at = k
	au = S
	av = l
	aw = aC
c:
	cq = m.G1
	if cq == 0 {
		goto am
	}
	aA = aq
	aB = ar
	aD = aw
an:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(j == 11) != 0 {
		goto ao
	}
ap:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
	a7 = aD
ar:
	aE = a7
as:
	cu = m.G1
	if cu == 0 {
		goto at
	}
	a8 = aE
au:
	cv = m.G1
	if cv == 0 {
		goto av
	}
d:
	cw = m.G1
	if cw == 0 {
		goto aw
	}
ax:
	m.StepsLeft = b
	return
f:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 60
	bd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cG = *(*int64)(unsafe.Add(a, uint32(g)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = be
	d = bq
	z = bf
	e = bg
	I = bh
	K = bi
	aF = bj
	aG = bk
	aH = bl
	aI = bm
	aJ = bn
	aK = bo
	T = bp
	f = cG
	goto g
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = w
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = v
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 60
	m.StepsLeft = b
	return
h:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	j = bx
	goto i
j:
	bz = m.G0
	ax = bz - 48
	m.G0 = ax
	if z != 2 {
		goto ay
	}
	aL = 1
az:
	if z == 18 {
		goto aA
	}
	aM = base.B2i32(uint32(z) < 6)
aB:
	aN = K + 1
	c = ax
	U = ax + 40
	L = aL
	N = I&4 | aM
	n = aN
	O = aN & 65535
	goto k
ay:
	bA = *(*int32)(unsafe.Add(a, uint32(d+196)))
	aL = base.B2i32(bA != 165)
	goto az
aA:
	aM = I & 1
	goto aB
l:
	m.StepsLeft = b - 1
	Fn9526(m, U, d, e, N, 94, O)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = z
		p = e
		q = U
		r = L
		s = N
		t = n
		u = O
		v = T
		x = f
		w = 0
		goto a
	}
	goto m
n:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = bE
	goto o
p:
	if L != 0 {
		P = L
		G = N
		H = O
		y = T
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	V = d + 4
	W = d + 276
	X = bG
	Y = bH
	goto q
r:
	m.StepsLeft = b - 1
	Fn9227(m, V, W, X, Y, 288)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bJ = m.G1
	if bJ == aP {
		o = z
		p = e
		q = h
		r = V
		s = W
		t = n
		u = X
		v = Y
		x = f
		w = aP
		goto a
	}
	goto s
u:
	m.StepsLeft = b - 1
	Fn9538(m, d, h)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		o = z
		p = e
		q = h
		r = P
		s = G
		t = n
		u = H
		v = y
		x = f
		w = 2
		goto a
	}
	goto v
w:
	Z = z
	goto x
y:
	if Z != 0 {
		aq = Z
		J = e
		ar = h
		as = P
		at = G
		au = n
		av = H
		aw = f
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d+196)))
	aa = base.B2i32(bO != 3)
	goto z
A:
	if aa != 0 {
		af = aa
		D = P
		k = G
		l = H
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aQ = base.B2i32(6 < uint32(Q))
	if 6 < uint32(Q) {
		af = Q
		D = aQ
		k = G
		l = H
		goto b
	}
	bQ = base.B2i32(int32(1)<<(uint(Q)%32)&88 == 0)
	if int32(1)<<(uint(Q)%32)&88 == 0 {
		af = bQ
		D = aQ
		k = G
		l = H
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+200)))
	bR = *(*int32)(unsafe.Add(a, uint32(d+172)))
	bS = *(*int32)(unsafe.Add(a, uint32(d+204)))
	ab = bS - aR
	ac = d + 4
	ad = d + 276
	ae = aR - bR
	goto B
C:
	m.StepsLeft = b - 1
	Fn9227(m, ac, ad, ae, ab, 146)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		o = ab
		p = e
		q = h
		r = ac
		s = ad
		t = n
		u = ae
		v = y
		x = f
		w = 3
		goto a
	}
	goto D
E:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bW = base.B2i32(aS == 4)
	if aS == 4 {
		aq = bW
		J = e
		ar = h
		as = D
		at = k
		au = n
		av = l
		aw = f
		goto c
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if bX != 140 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	ag = c + 24
	goto F
aC:
	aT = *(*int32)(unsafe.Add(a, uint32(d+196)))
	bY = base.B2i32(aT != 3)
	if aT != 3 {
		aq = bY
		J = e
		ar = h
		as = D
		at = k
		au = n
		av = l
		aw = f
		goto c
	}
	goto aD
G:
	m.StepsLeft = b - 1
	Fn9489(m, d, ag, h)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		o = ag
		p = e
		q = h
		r = D
		s = k
		t = n
		u = l
		v = y
		x = f
		w = 4
		goto a
	}
	goto H
I:
	aU = d + 196
	b2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	ah = base.B2i32(b2 != 3)
	A = aU
	goto J
K:
	if ah != 0 {
		az = ah
		R = D
		S = n
		goto e
	}
	E = n & 65535
	goto L
N:
	m.StepsLeft = b - 1
	Fn9371(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		o = ay
		p = e
		q = A
		r = E
		s = k
		t = ai
		u = l
		v = y
		x = f
		w = 5
		goto a
	}
	goto O
P:
	aj = ay
	goto Q
R:
	m.StepsLeft = b - 1
	Fn9526(m, aj, d, e, 0, 25, E)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		o = aj
		p = e
		q = A
		r = E
		s = k
		t = ai
		u = l
		v = y
		x = f
		w = 6
		goto a
	}
	goto S
T:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = ca
	ak = c + 24
	goto U
V:
	m.StepsLeft = b - 1
	Fn9489(m, d, ak, B)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		o = B
		p = e
		q = A
		r = E
		s = k
		t = ak
		u = l
		v = y
		x = f
		w = 7
		goto a
	}
	goto W
X:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aV = base.B2i32(ce != 51)
	if aV == 0 {
		goto aE
	}
	aY = aV
aF:
	al = aY
	goto Y
aE:
	aW = *(*int32)(unsafe.Add(a, uint32(B+16)))
	aX = base.B2i32(aW == 0)
	if aW == 0 {
		az = B
		R = E
		S = aX
		goto e
	}
	aY = aX
	goto aF
Z:
	m.StepsLeft = b - 1
	Fn9538(m, d, B)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		o = B
		p = e
		q = A
		r = E
		s = k
		t = al
		u = l
		v = y
		x = f
		w = 8
		goto a
	}
	goto aa
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	a0 = base.B2i32(aZ == 3)
	if aZ == 3 {
		ay = a0
		ai = al
		goto M
	}
	a1 = a0
	goto ac
ad:
	am = az
	goto ae
af:
	a2 = 0
	m.StepsLeft = b - 1
	ck = Fn9490(m, d, a2, am, a2)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		o = am
		p = e
		q = A
		r = R
		s = k
		t = S
		u = l
		v = y
		x = f
		w = 9
		goto a
	}
	an = ck
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = an
	if e == 17 {
		a4 = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = a4
		ao = c + 24
		ap = c + 8
		aC = a4
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(F))) = an
	goto d
aj:
	a3 = 1
	m.StepsLeft = b - 1
	Fn9463(m, ao, d, ap, a3, I, K)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == a3 {
		o = ao
		p = ap
		q = A
		r = R
		s = k
		t = S
		u = l
		v = y
		x = aC
		w = 10
		goto a
	}
	goto ak
al:
	cH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aE = cH
	goto as
am:
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c))) = a5
	aA = c + 24
	aB = base.B2i32(J == 17)
	aD = a5
	goto an
ao:
	m.StepsLeft = b - 1
	Fn9463(m, aA, d, c, aB, I, K)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		o = aA
		p = J
		q = aB
		r = as
		s = at
		t = au
		u = av
		v = y
		x = aD
		w = 11
		goto a
	}
	goto ap
aq:
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if J != 17 {
		a8 = a6
		goto au
	}
	a7 = a6
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 9
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(aE)
	goto d
av:
	*(*int64)(unsafe.Add(a, uint32(F))) = a8
	goto d
aw:
	m.G0 = c + 48
	goto ax
}
func Fn9470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b0, b1, b2, b3, b4, e, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, d, h, l, f, C, bf, aM, aN, ab, ac int32
	var G, H, I, J, K, ck, cl, cm, cn, co, cp, cq, n, cr, cs, bg int32
	var b, ct, bh, bi, cu, cv, L, cw, ad, cx, cy, cz, ae, af, ag, ah int32
	var cA, bj, cB, aO, aP, ai, aj, cC, bk, cD, cE, N, cF, ak, cG, cH int32
	var cI, al, am, an, ao, cJ, cK, bl, bm, bn, bo, cL, cM, aQ, cN, bp int32
	var cO, bq, ap, aq, U, ar, as, at, au, O, P, Q, cP, cQ, cR, k int32
	var cS, aR, br, cT, aS, cU, bs, bt, cV, bu, cW, cX, cY, aT, bv, cZ int32
	var bw, c0, bx, c1, by, aU, c2, c3, bz, c4, c5, V, W, av, aw, R int32
	var X, Y, ax, c6, aV, c7, c8, c9, da, db, ay, dc, dd, de, df, az int32
	var aA, aW, bA, dg, dh, di, dj, dk, dl, dm, bB, dn, bC, D, bD, do int32
	var dp, aX, bE, bF, aB, dq, bG, bH, dr, ds, bI, aY, dt, du, dv, dw int32
	var dx, dy, dz, aC, dA, dB, dC, dD, dE, bJ, aD, aE, aF, dF, aZ, dG int32
	var dH, dI, dJ, dK, S, dL, dM, dN, dO, dP, dQ, aG, a0, a1, a2, a3 int32
	var bK, dR, dS, dT, dU, dV, dW, dX, bL, dY, bM, E, bN, dZ, d0, a4 int32
	var bO, bP, aH, d1, bQ, d2, d3, bR, F, d4, d5, d6, d7, d8, d9, ea int32
	var eb, T, ec, ed, ee, bS, ef, a5, eg, bT, bU, eh, ei, Z, a6, aa int32
	var a7, ej, ek, el, a8, aI, a9, ba, em, en, eo, ep, eq, er, aJ, es int32
	var et, eu, ev, aK, bb, bc, bd, ew, ex, ey, ez, eA, eB, eC, eD, bV int32
	var bW, eE, eF, bX, eG, eH, eI, eJ, eK, eL, eM, aL, eN, eO, eP, bY int32
	var eQ, be, eR, bZ, eS, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, eT, eU, eV, eW, eX, eY, g, eZ, e0, e1 int32
	var i, e2, e3, e4, e5 int64
	j = 0
	b0 = m.G1
	if b0 == 2 {
		goto g
	}
	d = l0
	h = l1
	l = l2
	f = l3
	C = l4
	bf = j
	aM = j
	aN = j
	ab = j
	ac = j
	G = j
	H = j
	I = j
	J = j
	K = j
h:
	ck = m.G1
	if ck == 2 {
		goto i
	}
	n = j
j:
	cr = m.G1
	if cr == 0 {
		goto k
	}
	b = bf
l:
	ct = m.G1
	bh = 0
	if base.B2i32(ct == bh)|base.B2i32(n == bh) != 0 {
		goto m
	}
	L = aM
n:
	cw = m.G1
	if cw != 0 {
		goto o
	}
	ad = base.B2i32(L == 0)
p:
	cx = m.G1
	if cx == 0 {
		goto q
	}
	ae = L
	af = ad
	ag = ab
	ah = ac
r:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	aO = ae
	aP = af
	ai = ag
	aj = ah
u:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
	N = aO
w:
	cF = m.G1
	if cF != 0 {
		goto x
	}
	ak = base.B2i32(N == 0)
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	al = N
	am = ak
	an = ai
	ao = aj
A:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(n == 3) != 0 {
		goto B
	}
C:
	bl = al
	bm = am
	bn = an
	bo = ao
D:
	cL = m.G1
	if cL == 0 {
		goto E
	}
	ap = C
	aq = bl
	U = bm
	ar = bn
	as = bo
	at = G
	au = H
	O = I
	P = J
	Q = K
F:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(n == 4) != 0 {
		goto G
	}
	k = aq
H:
	cS = m.G1
	if cS == 0 {
		goto I
	}
	V = h
	W = l
	av = ap
	aw = U
	R = ar
	X = as
	Y = at
	ax = au
J:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(n == 5) != 0 {
		goto K
	}
L:
	dE = m.G1
	if dE == 0 {
		goto M
	}
	aD = f
	aE = av
	aF = aw
N:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(n == 6) != 0 {
		goto O
	}
	a5 = V
P:
	eg = m.G1
	if eg == 0 {
		goto Q
	}
	Z = a5
	a6 = W
	aa = aD
	a7 = aE
R:
	ej = m.G1
	if ej == 0 {
		goto S
	}
	a8 = a7
	aI = aF
	a9 = R
	ba = X
T:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(n == 7) != 0 {
		goto U
	}
	be = aI
V:
	eR = m.G1
	if eR == 0 {
		goto W
	}
X:
	bZ = be
Y:
	eS = m.G1
	if eS == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 60
	b4 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = b5
	h = cj
	l = b6
	f = b7
	C = b8
	bf = b9
	aM = ca
	aN = cb
	ab = cc
	ac = cd
	G = ce
	H = cf
	I = cg
	J = ch
	K = ci
	goto h
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = B
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = A
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 60
	m.StepsLeft = c
	return 0
i:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	n = cq
	goto j
k:
	cs = m.G0
	bg = cs - 112
	m.G0 = bg
	b = bg
	goto l
m:
	bi = 1
	m.StepsLeft = c - 1
	cu = Fn9462(m, d, h, bi)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == bi {
		o = h
		p = l
		q = f
		r = C
		s = aM
		t = aN
		u = ab
		v = ac
		w = G
		x = H
		y = I
		z = J
		A = K
		B = 0
		goto a
	}
	L = cu
	goto n
o:
	ad = aN
	goto p
q:
	if ad != 0 {
		aO = L
		aP = ad
		ai = ab
		aj = ac
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(L+8)))
	cz = *(*int32)(unsafe.Add(a, uint32(L+12)))
	ae = cz
	af = d + 4
	ag = d + 276
	ah = cy
	goto r
s:
	m.StepsLeft = c - 1
	Fn9227(m, af, ag, ah, ae, 295)
	a = m.M
	c = m.StepsLeft
	bj = 1
	cB = m.G1
	if cB == bj {
		o = h
		p = l
		q = f
		r = C
		s = ae
		t = af
		u = ag
		v = ah
		w = G
		x = H
		y = I
		z = J
		A = K
		B = bj
		goto a
	}
	goto t
v:
	bk = 1
	m.StepsLeft = c - 1
	cD = Fn9462(m, d, f, bk)
	a = m.M
	c = m.StepsLeft
	cE = m.G1
	if cE == bk {
		o = h
		p = l
		q = f
		r = C
		s = aO
		t = aP
		u = ai
		v = aj
		w = G
		x = H
		y = I
		z = J
		A = K
		B = 2
		goto a
	}
	N = cD
	goto w
x:
	ak = aP
	goto y
z:
	if ak != 0 {
		bl = N
		bm = ak
		bn = ai
		bo = aj
		goto D
	}
	cH = *(*int32)(unsafe.Add(a, uint32(N+8)))
	cI = *(*int32)(unsafe.Add(a, uint32(N+12)))
	al = cI
	am = d + 4
	an = d + 276
	ao = cH
	goto A
B:
	m.StepsLeft = c - 1
	Fn9227(m, am, an, ao, al, 295)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		o = h
		p = l
		q = f
		r = C
		s = al
		t = am
		u = an
		v = ao
		w = G
		x = H
		y = I
		z = J
		A = K
		B = 3
		goto a
	}
	goto C
E:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aQ = d + 28
	cN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bp = cN + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bp
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	if cM == 134 {
		goto aa
	}
	bq = 0
ab:
	ap = bq | C
	aq = b + 56
	U = aQ
	ar = bp
	as = cO
	at = b + 48
	au = b + 40
	O = b + 32
	P = b + 24
	Q = b + 16
	goto F
aa:
	bq = 32
	goto ab
G:
	m.StepsLeft = c - 1
	cQ = Fn9267(m, as, ar, ap, aq, at, au, O, P, Q)
	a = m.M
	c = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		o = h
		p = l
		q = f
		r = ap
		s = aq
		t = U
		u = ar
		v = as
		w = at
		x = au
		y = O
		z = P
		A = Q
		B = 4
		goto a
	}
	k = cQ
	goto H
I:
	aR = 8
	br = h + aR
	cT = *(*int32)(unsafe.Add(a, uint32(br)))
	aS = f + aR
	cU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(cT) < uint32(cU) {
		goto ac
	}
	bs = f
ad:
	bt = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	*(*int32)(unsafe.Add(a, uint32(k+aR))) = bt
	*(*int32)(unsafe.Add(a, uint32(k+16))) = h
	cV = *(*int32)(unsafe.Add(a, uint32(br)))
	bu = 12
	cW = *(*int32)(unsafe.Add(a, uint32(h+bu)))
	cX = *(*int32)(unsafe.Add(a, uint32(f+bu)))
	cY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(cX+cY) < uint32(cV+cW) {
		goto ae
	}
	aT = f
af:
	bv = 12
	cZ = *(*int32)(unsafe.Add(a, uint32(aT+bv)))
	bw = 8
	c0 = *(*int32)(unsafe.Add(a, uint32(aT+bw)))
	bx = l + bw
	c1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = l + 4
	aU = *(*int32)(unsafe.Add(a, uint32(by)))
	c2 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = base.I64_extend_i32_u(c1-aU)<<32 | base.I64_extend_i32_u(aU-c2)
	*(*int32)(unsafe.Add(a, uint32(k+bv))) = cZ + (c0 - bt)
	c3 = *(*int32)(unsafe.Add(a, uint32(U)))
	bz = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	V = bz
	W = by
	av = aS
	aw = c5
	R = c4
	X = b + 104
	Y = bx
	ax = aU
	goto J
ac:
	bs = h
	goto ad
ae:
	aT = h
	goto af
K:
	aV = 0
	c7 = m.G1
	if c7 == 2 {
		goto ag
	}
	az = X
	aA = R
	aW = f
	bA = aV
ah:
	dg = m.G1
	if dg == 2 {
		goto ai
	}
	bB = aV
aj:
	dn = m.G1
	if dn == 0 {
		goto ak
	}
	D = bA
	bD = aV
al:
	do = m.G1
	if do == 0 {
		goto am
	}
an:
	dq = m.G1
	bG = 0
	if base.B2i32(dq == bG)|base.B2i32(bB == bG) != 0 {
		goto ao
	}
	bI = D
ap:
	aY = bI
aq:
	dt = m.G1
	if dt == 0 {
		goto ar
	}
b:
	dD = m.G1
	if dD == 1 {
		o = V
		p = W
		q = f
		r = av
		s = k
		t = aw
		u = R
		v = X
		w = Y
		x = ax
		y = O
		z = P
		A = Q
		B = 5
		goto a
	}
	goto L
ag:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(ay)))
	dd = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	de = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	df = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = dc
	aA = df
	aW = dd
	bA = de
	goto ah
as:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = az
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = D
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 16
	goto b
ai:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bB = dm
	goto aj
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	D = bC
	bD = base.B2i32(bC == 0)
	goto al
am:
	if bD != 0 {
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bE = dp - aX
	bF = D + aX
	aB = (-12 - bF) & 3
	if uint32(bE) < uint32(aB) {
		goto c
	}
	if !(uint32(bE-aB) < 4) {
		*(*int32)(unsafe.Add(a, uint32(D+8))) = aB + aX + 4
		aY = aB + (bF + 12)
		goto aq
	}
c:
	goto an
ao:
	bH = 4
	m.StepsLeft = c - 1
	dr = Fn9182(m, aA, bH, bH)
	a = m.M
	c = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto as
	}
	bI = dr
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aW
	goto b
M:
	e2 = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b))) = e3
	if aw == 140 {
		goto at
	}
	bJ = 0
au:
	aD = k + 48
	aE = bJ
	aF = b + 8
	goto N
at:
	bJ = 32
	goto au
O:
	aZ = 0
	dG = m.G1
	if dG == 2 {
		goto av
	}
	aG = R
	a0 = V
	a1 = aE
	a2 = aF
	a3 = b
	bK = aZ
aw:
	dR = m.G1
	if dR == 2 {
		goto ax
	}
	bL = aZ
ay:
	dY = m.G1
	if dY == 0 {
		goto az
	}
	E = bK
	bN = aZ
aA:
	dZ = m.G1
	if dZ == 0 {
		goto aB
	}
aC:
	d1 = m.G1
	bQ = 0
	if base.B2i32(d1 == bQ)|base.B2i32(bL == bQ) != 0 {
		goto aD
	}
	bR = E
aE:
	F = bR
aF:
	d4 = m.G1
	if d4 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ef = m.G1
	if ef == 1 {
		o = V
		p = W
		q = aD
		r = aE
		s = k
		t = aF
		u = R
		v = X
		w = Y
		x = ax
		y = O
		z = P
		A = Q
		B = 6
		goto a
	}
	a5 = bS
	goto P
av:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 24
	dK = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(S)))
	dM = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(S)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aG = dL
	a0 = dQ
	a1 = dM
	a2 = dN
	a3 = dO
	bK = dP
	goto aw
aH:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aG
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = E
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 24
	bS = 0
	goto d
ax:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bL = dX
	goto ay
az:
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	E = bM
	bN = base.B2i32(bM == 0)
	goto aA
aB:
	if bN != 0 {
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	bO = d0 - a4
	bP = E + a4
	aH = (-12 - bP) & 3
	if uint32(bO) < uint32(aH) {
		goto e
	}
	if !(uint32(bO-aH) < 24) {
		*(*int32)(unsafe.Add(a, uint32(E+8))) = aH + a4 + 24
		F = aH + (bP + 12)
		goto aF
	}
e:
	goto aC
aD:
	m.StepsLeft = c - 1
	d2 = Fn9182(m, aG, 24, 4)
	a = m.M
	c = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto aH
	}
	bR = d2
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a0
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(a1)
	d5 = 5
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(d5)
	e4 = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = e5
	bS = F
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(aD))) = a5
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	bU = d + 32
	eh = *(*int32)(unsafe.Add(a, uint32(bU)))
	ei = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = ei
	a6 = bU
	aa = bT
	a7 = base.B2i32(bT != eh)
	goto R
S:
	if a7 != 0 {
		goto aI
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if ek == Z {
		el = *(*int32)(unsafe.Add(a, uint32(d+40)))
		bZ = el
		goto Y
	}
aI:
	a8 = d + 40
	aI = d + 4
	a9 = d + 364
	ba = Z - aa
	goto T
U:
	en = m.G1
	if en == 2 {
		goto aJ
	}
	aK = aI
	bb = a9
	bc = aa
	bd = ba
aK:
	ew = m.G1
	ex = m.G1
	if ex == 2 {
		goto aL
	}
	bV = 0
aM:
	if base.B2i32(ew == 0)|base.B2i32(bV == 0) != 0 {
		goto aN
	}
	bX = aK
aO:
	eG = m.G1
	if eG == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eQ = m.G1
	if eQ == 1 {
		o = Z
		p = a6
		q = aa
		r = a8
		s = k
		t = aI
		u = a9
		v = ba
		w = Y
		x = ax
		y = O
		z = P
		A = Q
		B = 7
		goto a
	}
	be = bY
	goto V
aJ:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 16
	er = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(aJ)))
	et = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = es
	bb = et
	bc = eu
	bd = ev
	goto aK
aQ:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bW
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bd
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	bY = 0
	goto f
aL:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	bV = eD
	goto aM
aN:
	bW = 0
	m.StepsLeft = c - 1
	eE = Fn9221(m, aK, bb, bc, bd, bW)
	a = m.M
	c = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto aQ
	}
	bX = eE
	goto aO
aP:
	bY = bX
	goto f
W:
	*(*int32)(unsafe.Add(a, uint32(a8))) = be
	*(*int32)(unsafe.Add(a, uint32(d+36))) = Z
	*(*int32)(unsafe.Add(a, uint32(a6))) = aa
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(k+28))) = bZ
	m.G0 = b + 112
	m.StepsLeft = c
	return k
}
